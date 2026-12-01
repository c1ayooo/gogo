package pkg

import (
	"testing"

	"github.com/chainreactors/utils"
	"github.com/chainreactors/utils/parsers"
)

func mustNotPanic(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if recovered := recover(); recovered != nil {
			t.Fatalf("panic: %v", recovered)
		}
	}()
	fn()
}

// Before the first Load there is no built-in snapshot; an instance write must
// not publish an instance-only table into utils.PrePort.
func TestPortLayerBeforeFirstLoadDoesNotPublish(t *testing.T) {
	oldLayer := portInstances
	oldPreset := utils.PrePort
	portInstances = &portLayer{}
	utils.PrePort = nil
	t.Cleanup(func() {
		portInstances = oldLayer
		utils.PrePort = oldPreset
		if err := LoadPortConfig(""); err != nil {
			t.Fatalf("LoadPortConfig: %v", err)
		}
	})

	AddInstancePortPreset(&utils.PortConfig{Name: "hot-before-load", Ports: []string{"1"}})
	if utils.PrePort != nil {
		t.Fatalf("an instance write before the first Load published a table without built-ins: %v", utils.PrePort.NameMap)
	}

	if err := LoadPortConfig(""); err != nil {
		t.Fatalf("LoadPortConfig: %v", err)
	}
	if got := choicePorts(utils.PrePort, "hot-before-load"); !samePorts(got, []string{"1"}) {
		t.Fatalf("the instance preset after the first Load = %v", got)
	}
	if len(utils.PrePort.NameMap) == 0 {
		t.Fatal("the first Load published no built-in presets")
	}
}

// rebuildExtractIndexes rebuilds the lookup index from a merged list; a bad
// regexp in that list is skipped instead of panicking the scan node.
func TestRebuildExtractIndexesSkipsBadRegex(t *testing.T) {
	old := ExtractRegexps
	t.Cleanup(func() { ExtractRegexps = old })

	mustNotPanic(t, func() {
		rebuildExtractIndexes([]*parsers.Extractor{
			{Name: "bad", Regexps: []string{"("}},
			{Name: "good", Regexps: []string{`good-[a-z]+`}},
		})
	})
	if _, ok := ExtractRegexps["bad"]; ok {
		t.Fatal("a malformed extract was indexed")
	}
	if _, ok := ExtractRegexps["good"]; !ok {
		t.Fatal("the valid extract was dropped with the malformed one")
	}
}
