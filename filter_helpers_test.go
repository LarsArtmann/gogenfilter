package gogenfilter

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func assertFilterBehavior(
	t *testing.T,
	name, content string,
	opts []FilterOption,
	shouldFilter bool,
) {
	t.Helper()

	tmpFile := createTempFile(t, name, content)

	configOpts, err := WithFilterOptions(opts...)
	if err != nil {
		t.Fatalf("WithFilterOptions error: %v", err)
	}

	f, err := NewFilter(configOpts, WithFS(os.DirFS(filepath.Dir(tmpFile))))
	if err != nil {
		t.Fatalf("NewFilter error: %v", err)
	}

	got, err := f.Filter(filepath.Base(tmpFile))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertCallResult(t, "Filter", nil, got, shouldFilter)
}

func mustFilter(t *testing.T, f *Filter, filePath string) bool {
	t.Helper()

	got, err := f.Filter(filePath)
	if err != nil {
		t.Fatalf("Filter(%q) error: %v", filePath, err)
	}

	return got
}

func assertFilter(t *testing.T, mapFS fstest.MapFS, filePath string, expected bool) {
	t.Helper()

	configOpts, err := WithFilterOptions(FilterAll)
	if err != nil {
		t.Fatal(err)
	}

	filter, err := NewFilter(configOpts, WithFS(mapFS))
	if err != nil {
		t.Fatal(err)
	}

	got := mustFilter(t, filter, filePath)
	if got != expected {
		t.Errorf("Filter(%q) = %v, want %v", filePath, got, expected)
	}
}

func failingFilterConfig(msg string) FilterConfig {
	return FilterConfig(func(f *Filter) error {
		return errors.New(msg) //nolint:err113
	})
}
