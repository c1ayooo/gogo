package pkg

import (
	"fmt"
	"strings"
	"sync"

	"github.com/chainreactors/utils/parsers"
)

// The extract presets are rebuilt from the resource bytes by LoadExtractor. The
// instance layer holds presets that are not in those bytes — an operator's or a
// generated extract rule — and is merged over them on every rebuild: a
// same-name instance entry replaces the built-in, a new name is appended, and
// removing an instance entry puts the built-in of that name back. The lookup
// index (`ExtractRegexps`, by name and by tag) is rebuilt from the merged list;
// `Extractors` stays the per-call selection of --extract values.
//
// The identity is the entry's `name` (the same identity extract.yaml uses),
// trimmed; tags are indexed exactly as written.

type extractLayer struct {
	sync.RWMutex
	builtin  []*parsers.Extractor
	instance []*parsers.Extractor
}

var extractInstances = &extractLayer{}

func cloneExtracts(extracts []*parsers.Extractor) []*parsers.Extractor {
	out := make([]*parsers.Extractor, 0, len(extracts))
	for _, extract := range extracts {
		if extract == nil {
			continue
		}
		out = append(out, &parsers.Extractor{
			Name:            extract.Name,
			Regexps:         append([]string(nil), extract.Regexps...),
			Tags:            append([]string(nil), extract.Tags...),
			CompiledRegexps: nil,
			Cases:           append([]string(nil), extract.Cases...),
		})
	}
	return out
}

func extractName(name string) string {
	return strings.TrimSpace(name)
}

// compileExtracts compiles every entry, turning a bad pattern into an error
// instead of the panic parsers.Extractor.Compile would raise.
func compileExtracts(extracts []*parsers.Extractor) (err error) {
	for _, extract := range extracts {
		if compileErr := compileExtract(extract); compileErr != nil {
			return compileErr
		}
	}
	return nil
}

func compileExtract(extract *parsers.Extractor) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("extract %q: %v", extract.Name, recovered)
		}
	}()
	extract.Compile()
	return nil
}

// mergeInstanceExtracts records the built-in presets of a load and returns the
// built-in set with the instance layer applied. LoadExtractor calls it with the
// bytes it just parsed.
func mergeInstanceExtracts(builtin []*parsers.Extractor) []*parsers.Extractor {
	extractInstances.Lock()
	defer extractInstances.Unlock()
	extractInstances.builtin = cloneExtracts(builtin)
	return mergedExtractsLocked()
}

func mergedExtractsLocked() []*parsers.Extractor {
	replacements := make(map[string]*parsers.Extractor, len(extractInstances.instance))
	for _, extract := range extractInstances.instance {
		replacements[extractName(extract.Name)] = extract
	}
	merged := make([]*parsers.Extractor, 0, len(extractInstances.builtin)+len(extractInstances.instance))
	for _, extract := range extractInstances.builtin {
		if replacement, ok := replacements[extractName(extract.Name)]; ok {
			merged = append(merged, replacement)
			delete(replacements, extractName(extract.Name))
			continue
		}
		merged = append(merged, extract)
	}
	for _, extract := range extractInstances.instance {
		if _, ok := replacements[extractName(extract.Name)]; ok {
			merged = append(merged, extract)
			delete(replacements, extractName(extract.Name))
		}
	}
	return merged
}

// rebuildExtractIndexes fills the lookup index from a merged list: by name and
// by tag, exactly as the resource loader used to inline it. A tag that equals
// a name appends to that name's slice, as upstream does.
func rebuildExtractIndexes(extracts []*parsers.Extractor) {
	ExtractRegexps = make(map[string][]*parsers.Extractor)
	for _, extract := range extracts {
		if err := compileExtract(extract); err != nil {
			continue
		}

		ExtractRegexps[extract.Name] = []*parsers.Extractor{extract}
		for _, tag := range extract.Tags {
			if _, ok := ExtractRegexps[tag]; !ok {
				ExtractRegexps[tag] = []*parsers.Extractor{extract}
			} else {
				ExtractRegexps[tag] = append(ExtractRegexps[tag], extract)
			}
		}
	}
}

// rebuildExtractIndexesLocked puts the merged set into the lookup index.
func rebuildExtractIndexesLocked() {
	rebuildExtractIndexes(mergedExtractsLocked())
}

// SetInstanceExtracts replaces the whole instance extract layer.
func SetInstanceExtracts(extracts []*parsers.Extractor) error {
	instance := cloneExtracts(extracts)
	if err := compileExtracts(instance); err != nil {
		return err
	}
	extractInstances.Lock()
	defer extractInstances.Unlock()
	extractInstances.instance = instance
	rebuildExtractIndexesLocked()
	return nil
}

// AddInstanceExtract adds or replaces one extract preset of the instance layer.
func AddInstanceExtract(extract *parsers.Extractor) error {
	if extract == nil || extractName(extract.Name) == "" {
		return fmt.Errorf("extract has no name")
	}
	instance := cloneExtracts([]*parsers.Extractor{extract})[0]
	if err := compileExtracts([]*parsers.Extractor{instance}); err != nil {
		return err
	}
	extractInstances.Lock()
	defer extractInstances.Unlock()
	replaced := false
	for i, existing := range extractInstances.instance {
		if extractName(existing.Name) == extractName(instance.Name) {
			extractInstances.instance[i] = instance
			replaced = true
			break
		}
	}
	if !replaced {
		extractInstances.instance = append(extractInstances.instance, instance)
	}
	rebuildExtractIndexesLocked()
	return nil
}

// RemoveInstanceExtract drops one preset of the instance layer and restores the
// built-in of the same name, if there is one.
func RemoveInstanceExtract(name string) {
	name = extractName(name)
	if name == "" {
		return
	}
	extractInstances.Lock()
	defer extractInstances.Unlock()
	kept := extractInstances.instance[:0]
	for _, extract := range extractInstances.instance {
		if extractName(extract.Name) != name {
			kept = append(kept, extract)
		}
	}
	extractInstances.instance = kept
	rebuildExtractIndexesLocked()
}

// InstanceExtracts returns a copy of the instance extract layer.
func InstanceExtracts() []*parsers.Extractor {
	extractInstances.RLock()
	defer extractInstances.RUnlock()
	return cloneExtracts(extractInstances.instance)
}
