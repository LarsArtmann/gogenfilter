package gogenfilter

import (
	"testing"
)

func TestGeneratedFileString(t *testing.T) {
	t.Parallel()

	f := GeneratedFile{Path: "db/models.go", Reason: ReasonSQLC}
	got := f.String()
	assertContains(t, got, "db/models.go")
	assertContains(t, got, "sqlc")
}

func TestScanResultString(t *testing.T) {
	t.Parallel()

	result := &ScanResult{
		ScannedFiles: 42,
		Files:        []GeneratedFile{{Path: "a.go", Reason: ReasonTempl}},
		Generators:   []string{string(FilterTempl)},
		ByGenerator:  map[string][]string{"templ": {"a.go"}},
		Exclusions: []Exclusion{
			{Pattern: `_templ\.go$`, Reason: "templ generated HTML components"},
		},
	}
	got := result.String()
	assertContains(t, got, "scanned=42")
	assertContains(t, got, "generated=1")
	assertContains(t, got, "templ")
}
