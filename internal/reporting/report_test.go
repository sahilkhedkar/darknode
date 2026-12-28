package reporting

import (
	"strings"
	"testing"

	"github.com/sahilkhedkar/darknode/internal/diff"
	"github.com/sahilkhedkar/darknode/internal/replay"
)

func TestGroupCollapsesManyRequestsIntoOneFinding(t *testing.T) {
	results := make([]replay.Result, 100)
	for index := range results {
		results[index] = replay.Result{ID: string(rune(index + 1000)), Path: "/users/1", Differences: []diff.Difference{{Path: "$.active", Kind: "removed", Old: true}}}
	}
	findings := Group(results)
	if len(findings) != 1 || findings[0].Count != 100 || len(findings[0].RequestIDs) != 5 {
		t.Fatalf("expected one grouped finding: %#v", findings)
	}
	if !strings.Contains(Markdown(100, 0, 100, 0, findings), "100 request(s)") {
		t.Fatal("markdown omitted grouped count")
	}
}
