package reporting

import (
	"fmt"
	"sort"
	"strings"

	"github.com/sahilkhedkar/darknode/internal/replay"
)

type Finding struct {
	ID         string   `json:"id"`
	Key        string   `json:"key"`
	Path       string   `json:"path"`
	Kind       string   `json:"kind"`
	Count      int      `json:"count"`
	RequestIDs []string `json:"request_ids"`
	Old        any      `json:"old,omitempty"`
	New        any      `json:"new,omitempty"`
}

func Group(results []replay.Result) []Finding {
	byKey := make(map[string]*Finding)
	for _, result := range results {
		for _, difference := range result.Differences {
			key := result.Path + "|" + difference.Path + "|" + difference.Kind
			finding, exists := byKey[key]
			if !exists {
				finding = &Finding{Key: key, Path: result.Path, Kind: difference.Kind, Old: difference.Old, New: difference.New}
				byKey[key] = finding
			}
			finding.Count++
			if len(finding.RequestIDs) < 5 {
				finding.RequestIDs = append(finding.RequestIDs, result.ID)
			}
		}
	}
	findings := make([]Finding, 0, len(byKey))
	for _, finding := range byKey {
		findings = append(findings, *finding)
	}
	sort.Slice(findings, func(i, j int) bool {
		if findings[i].Count != findings[j].Count {
			return findings[i].Count > findings[j].Count
		}
		return findings[i].Key < findings[j].Key
	})
	for index := range findings {
		findings[index].ID = fmt.Sprintf("finding-%03d", index+1)
	}
	return findings
}

func Markdown(total, same, different, errors int, findings []Finding) string {
	var builder strings.Builder
	fmt.Fprint(&builder, "# Traffic Replay Report\n\n")
	fmt.Fprintf(&builder, "- Requests replayed: **%d**\n- Unchanged: **%d**\n- Regressions: **%d**\n- Replay errors: **%d**\n\n", total, same, different, errors)
	if len(findings) == 0 {
		builder.WriteString("## Findings\n\nNo actionable differences found.\n")
		return builder.String()
	}
	builder.WriteString("## Findings\n\n")
	for index, finding := range findings {
		parts := strings.Split(finding.Key, "|")
		differencePath := ""
		if len(parts) > 1 {
			differencePath = parts[1]
		}
		fmt.Fprintf(&builder, "%d. **%s** — `%s` at `%s` (%d request(s))\n", index+1, finding.Kind, finding.Path, differencePath, finding.Count)
		fmt.Fprintf(&builder, "   - Examples: `%s`\n", strings.Join(finding.RequestIDs, "`, `"))
		if finding.Old != nil || finding.New != nil {
			fmt.Fprintf(&builder, "   - Old: `%v`; New: `%v`\n", finding.Old, finding.New)
		}
	}
	return builder.String()
}
