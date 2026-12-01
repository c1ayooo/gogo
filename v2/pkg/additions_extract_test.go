package pkg

import (
	"testing"

	"github.com/chainreactors/utils/parsers"
)

func firstRegexp(extracts []*parsers.Extractor) string {
	if len(extracts) == 0 || len(extracts[0].Regexps) == 0 {
		return ""
	}
	return extracts[0].Regexps[0]
}

// The extract instance layer survives the rebuild, overrides a built-in of the
// same name, restores it on removal, replaces the whole layer, and refuses a
// pattern that does not compile.
func TestInstanceExtractLayer(t *testing.T) {
	if err := LoadExtractor(); err != nil {
		t.Fatalf("LoadExtractor: %v", err)
	}
	builtin := ExtractRegexps["mail"]
	if len(builtin) == 0 {
		t.Fatal("the built-in mail preset is missing")
	}
	builtinRegexp := firstRegexp(builtin)

	if err := AddInstanceExtract(&parsers.Extractor{Name: "brick-extract", Regexps: []string{"brick[0-9]{4}"}, Tags: []string{"brick-tag"}}); err != nil {
		t.Fatalf("AddInstanceExtract: %v", err)
	}
	if got := firstRegexp(ExtractRegexps["brick-extract"]); got != "brick[0-9]{4}" {
		t.Fatalf("the added preset resolves to %q", got)
	}
	if got := ExtractRegexps["brick-tag"]; len(got) != 1 || got[0].Name != "brick-extract" {
		t.Fatalf("the tag index = %v", got)
	}

	// A preset reload keeps the instance entry.
	if err := LoadExtractor(); err != nil {
		t.Fatalf("LoadExtractor: %v", err)
	}
	if got := firstRegexp(ExtractRegexps["brick-extract"]); got != "brick[0-9]{4}" {
		t.Fatalf("the added preset after a rebuild resolves to %q, want it to stay", got)
	}

	// A same-name instance entry replaces a built-in and removal restores it.
	if err := AddInstanceExtract(&parsers.Extractor{Name: "mail", Regexps: []string{"brick@[a-z]+"}}); err != nil {
		t.Fatalf("AddInstanceExtract: %v", err)
	}
	if err := LoadExtractor(); err != nil {
		t.Fatalf("LoadExtractor: %v", err)
	}
	if got := firstRegexp(ExtractRegexps["mail"]); got != "brick@[a-z]+" {
		t.Fatalf("the overridden mail preset after a rebuild resolves to %q", got)
	}
	RemoveInstanceExtract("mail")
	if got := firstRegexp(ExtractRegexps["mail"]); got != builtinRegexp {
		t.Fatalf("the mail preset after removing the override resolves to %q, want the built-in", got)
	}

	RemoveInstanceExtract("brick-extract")
	if _, ok := ExtractRegexps["brick-extract"]; ok {
		t.Fatal("the removed preset is still in the index")
	}

	// Second change: adding the same name again replaces the entry.
	if err := AddInstanceExtract(&parsers.Extractor{Name: "brick-extract", Regexps: []string{"brick[0-9]{3}"}}); err != nil {
		t.Fatalf("AddInstanceExtract: %v", err)
	}
	if err := AddInstanceExtract(&parsers.Extractor{Name: "brick-extract", Regexps: []string{"brick[0-9]{5}"}}); err != nil {
		t.Fatalf("AddInstanceExtract: %v", err)
	}
	if got := firstRegexp(ExtractRegexps["brick-extract"]); got != "brick[0-9]{5}" {
		t.Fatalf("the rewritten preset resolves to %q", got)
	}
	if got := InstanceExtracts(); len(got) != 1 {
		t.Fatalf("the instance layer = %v, want one entry", got)
	}

	// Whole-layer replace drops the old entries and survives a rebuild.
	if err := SetInstanceExtracts([]*parsers.Extractor{{Name: "brick-whole", Regexps: []string{"w[0-9]+"}}}); err != nil {
		t.Fatalf("SetInstanceExtracts: %v", err)
	}
	if err := LoadExtractor(); err != nil {
		t.Fatalf("LoadExtractor: %v", err)
	}
	if got := firstRegexp(ExtractRegexps["brick-whole"]); got != "w[0-9]+" {
		t.Fatalf("the replaced layer preset resolves to %q", got)
	}
	if _, ok := ExtractRegexps["brick-extract"]; ok {
		t.Fatal("the replaced preset is still in the index")
	}
	if err := SetInstanceExtracts(nil); err != nil {
		t.Fatalf("SetInstanceExtracts(nil): %v", err)
	}

	// A pattern that does not compile is refused and leaves the layer alone.
	if err := AddInstanceExtract(&parsers.Extractor{Name: "brick-bad", Regexps: []string{"("}}); err == nil {
		t.Fatal("a pattern that does not compile was accepted")
	}
	if _, ok := ExtractRegexps["brick-bad"]; ok {
		t.Fatal("the refused preset is in the index")
	}
}
