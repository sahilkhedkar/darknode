package diff

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"
)

type Snapshot struct {
	Status     int
	Body       string
	DurationMS float64
}

type Difference struct {
	Path string `json:"path"`
	Kind string `json:"kind"`
	Old  any    `json:"old,omitempty"`
	New  any    `json:"new,omitempty"`
}

func NoisePaths(first, second Snapshot) []string {
	paths := make(map[string]struct{})
	if first.Status != second.Status {
		paths["$status"] = struct{}{}
	}
	for _, difference := range bodyDifferences(first.Body, second.Body) {
		paths[difference.Path] = struct{}{}
	}
	result := make([]string, 0, len(paths))
	for path := range paths {
		result = append(result, path)
	}
	sort.Strings(result)
	return result
}

func Compare(baseline, candidate Snapshot, noisePaths []string, latencyThresholdMS float64) []Difference {
	noise := make(map[string]struct{}, len(noisePaths))
	for _, path := range noisePaths {
		noise[path] = struct{}{}
	}
	differences := make([]Difference, 0)
	if baseline.Status != candidate.Status && !isNoisy("$status", noise) {
		differences = append(differences, Difference{Path: "$status", Kind: "status", Old: baseline.Status, New: candidate.Status})
	}
	for _, difference := range bodyDifferences(baseline.Body, candidate.Body) {
		if !isNoisy(difference.Path, noise) {
			differences = append(differences, difference)
		}
	}
	if latencyThresholdMS > 0 && candidate.DurationMS-baseline.DurationMS > latencyThresholdMS {
		differences = append(differences, Difference{
			Path: "$latency_ms",
			Kind: "latency",
			Old:  baseline.DurationMS,
			New:  candidate.DurationMS,
		})
	}
	return differences
}

func bodyDifferences(firstBody, secondBody string) []Difference {
	var first, second any
	if json.Unmarshal([]byte(firstBody), &first) != nil || json.Unmarshal([]byte(secondBody), &second) != nil {
		if firstBody != secondBody {
			return []Difference{{Path: "$body", Kind: "body", Old: firstBody, New: secondBody}}
		}
		return nil
	}
	differences := make([]Difference, 0)
	compareValues("$", first, second, &differences)
	return differences
}

func compareValues(path string, first, second any, differences *[]Difference) {
	if reflect.DeepEqual(first, second) {
		return
	}
	firstObject, firstOK := first.(map[string]any)
	secondObject, secondOK := second.(map[string]any)
	if firstOK && secondOK {
		keys := make(map[string]struct{}, len(firstObject)+len(secondObject))
		for key := range firstObject {
			keys[key] = struct{}{}
		}
		for key := range secondObject {
			keys[key] = struct{}{}
		}
		ordered := make([]string, 0, len(keys))
		for key := range keys {
			ordered = append(ordered, key)
		}
		sort.Strings(ordered)
		for _, key := range ordered {
			left, leftExists := firstObject[key]
			right, rightExists := secondObject[key]
			keyPath := path + "." + key
			if !leftExists {
				*differences = append(*differences, Difference{Path: keyPath, Kind: "added", New: right})
			} else if !rightExists {
				*differences = append(*differences, Difference{Path: keyPath, Kind: "removed", Old: left})
			} else {
				compareValues(keyPath, left, right, differences)
			}
		}
		return
	}
	firstArray, firstArrayOK := first.([]any)
	secondArray, secondArrayOK := second.([]any)
	if firstArrayOK && secondArrayOK {
		length := len(firstArray)
		if len(secondArray) > length {
			length = len(secondArray)
		}
		for index := 0; index < length; index++ {
			itemPath := fmt.Sprintf("%s[%d]", path, index)
			if index >= len(firstArray) {
				*differences = append(*differences, Difference{Path: itemPath, Kind: "added", New: secondArray[index]})
			} else if index >= len(secondArray) {
				*differences = append(*differences, Difference{Path: itemPath, Kind: "removed", Old: firstArray[index]})
			} else {
				compareValues(itemPath, firstArray[index], secondArray[index], differences)
			}
		}
		return
	}
	*differences = append(*differences, Difference{Path: path, Kind: "changed", Old: first, New: second})
}

func isNoisy(path string, noise map[string]struct{}) bool {
	for noisyPath := range noise {
		if path == noisyPath || strings.HasPrefix(path, noisyPath+".") || strings.HasPrefix(path, noisyPath+"[") {
			return true
		}
	}
	return false
}
