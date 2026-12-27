package diff

import "testing"

func TestNoisePathsIgnoreVolatileJSONFields(t *testing.T) {
	first := Snapshot{Status: 200, Body: `{"id":1,"now":"a","nested":{"value":1}}`}
	second := Snapshot{Status: 200, Body: `{"id":1,"now":"b","nested":{"value":2}}`}
	paths := NoisePaths(first, second)
	if len(paths) != 2 || paths[0] != "$.nested.value" || paths[1] != "$.now" {
		t.Fatalf("unexpected noise paths: %#v", paths)
	}
	candidate := Snapshot{Status: 200, Body: `{"id":2,"now":"c","nested":{"value":9}}`}
	differences := Compare(first, candidate, paths, 0)
	if len(differences) != 1 || differences[0].Path != "$.id" {
		t.Fatalf("unexpected stable differences: %#v", differences)
	}
}

func TestJSONDiffReportsStructureAndLatency(t *testing.T) {
	first := Snapshot{Status: 200, Body: `{"active":true,"items":[1,2]}`, DurationMS: 10}
	second := Snapshot{Status: 500, Body: `{"items":[1,3,4]}`, DurationMS: 30}
	differences := Compare(first, second, nil, 5)
	if len(differences) != 5 {
		t.Fatalf("expected status, active, two array, and latency differences: %#v", differences)
	}
}

func TestNonJSONDiffIsReportedAsBodyChange(t *testing.T) {
	differences := Compare(Snapshot{Body: "old"}, Snapshot{Body: "new"}, nil, 0)
	if len(differences) != 1 || differences[0].Path != "$body" {
		t.Fatalf("unexpected body difference: %#v", differences)
	}
}
