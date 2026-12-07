package gogenfilter

import (
	"errors"
	"strings"
	"testing"
)

func TestNewFilter(t *testing.T) {
	t.Parallel()

	t.Run("creates disabled filter", func(t *testing.T) {
		t.Parallel()

		filter, err := NewFilter()
		if err != nil {
			t.Fatal(err)
		}

		if filter.IsEnabled() {
			t.Error("Expected disabled filter")
		}

		if len(filter.options) != 0 {
			t.Errorf("Expected empty options, got %v", filter.options)
		}
	})

	t.Run("creates enabled filter with options", func(t *testing.T) {
		t.Parallel()

		opts, err := WithFilterOptions(FilterSQLC, FilterTempl)
		if err != nil {
			t.Fatal(err)
		}

		filter, err := NewFilter(opts)
		if err != nil {
			t.Fatal(err)
		}

		if !filter.IsEnabled() {
			t.Error("Expected enabled filter")
		}

		if _, ok := filter.options[FilterSQLC]; !ok {
			t.Error("Expected SQLC option enabled")
		}

		if _, ok := filter.options[FilterTempl]; !ok {
			t.Error("Expected Templ option enabled")
		}
	})

	t.Run("creates enabled filter with FilterAll", func(t *testing.T) {
		t.Parallel()

		opts, err := WithFilterOptions(FilterAll)
		if err != nil {
			t.Fatal(err)
		}

		filter, err := NewFilter(opts)
		if err != nil {
			t.Fatal(err)
		}

		if !filter.IsEnabled() {
			t.Error("Expected enabled filter")
		}

		for _, opt := range detectorOptions(false) {
			if _, ok := filter.options[opt]; !ok {
				t.Errorf("Expected %s option enabled for FilterAll", opt)
			}
		}

		if _, ok := filter.options[FilterGeneric]; !ok {
			t.Error("Expected Generic option enabled for FilterAll")
		}
	})

	t.Run("include patterns alone enable the filter", func(t *testing.T) {
		t.Parallel()

		filter, err := NewFilter(WithIncludePatterns("pkg/*.go"))
		if err != nil {
			t.Fatal(err)
		}

		if !filter.IsEnabled() {
			t.Error("Expected filter with include patterns to be enabled")
		}
	})

	t.Run("exclude patterns alone enable the filter", func(t *testing.T) {
		t.Parallel()

		filter, err := NewFilter(WithExcludePatterns("vendor/**"))
		if err != nil {
			t.Fatal(err)
		}

		if !filter.IsEnabled() {
			t.Error("Expected filter with exclude patterns to be enabled")
		}
	})
}

func TestFilterReasons(t *testing.T) {
	t.Parallel()

	t.Run("returns reasons for enabled options", func(t *testing.T) {
		t.Parallel()

		opts, err := WithFilterOptions(FilterSQLC, FilterTempl)
		if err != nil {
			t.Fatal(err)
		}

		filter, err := NewFilter(opts)
		if err != nil {
			t.Fatal(err)
		}

		reasons := filter.FilterReasons()

		if len(reasons) != 2 {
			t.Fatalf("expected 2 reasons, got %d: %v", len(reasons), reasons)
		}

		got := make(map[FilterReason]bool, len(reasons))
		for _, r := range reasons {
			got[r] = true
		}

		if !got[ReasonSQLC] {
			t.Error("expected ReasonSQLC in FilterReasons()")
		}

		if !got[ReasonTempl] {
			t.Error("expected ReasonTempl in FilterReasons()")
		}
	})

	t.Run("returns all reasons for FilterAll", func(t *testing.T) {
		t.Parallel()

		opts, err := WithFilterOptions(FilterAll)
		if err != nil {
			t.Fatal(err)
		}

		filter, err := NewFilter(opts)
		if err != nil {
			t.Fatal(err)
		}

		reasons := filter.FilterReasons()

		expected := len(detectorOptions(false)) + 1 // +1 for FilterGeneric
		if len(reasons) != expected {
			t.Errorf("expected %d reasons for FilterAll, got %d", expected, len(reasons))
		}
	})

	t.Run("returns empty for no options", func(t *testing.T) {
		t.Parallel()

		filter, err := NewFilter()
		if err != nil {
			t.Fatal(err)
		}

		reasons := filter.FilterReasons()

		if len(reasons) != 0 {
			t.Errorf("expected 0 reasons, got %d", len(reasons))
		}
	})
}

func TestWithFilterOptionsReturnsError(t *testing.T) {
	t.Parallel()

	t.Run("returns error on invalid option", func(t *testing.T) {
		t.Parallel()

		_, err := WithFilterOptions(FilterOption("nonexistent"))
		if err == nil {
			t.Fatal("expected error from WithFilterOptions for invalid FilterOption")
		}

		cfgErr, ok := errors.AsType[*FilterConfigError](err)
		if !ok {
			t.Fatalf("expected FilterConfigError, got %T", err)
		}

		if cfgErr.Code != CodeInvalidFilterOption {
			t.Errorf("expected CodeInvalidFilterOption, got %q", cfgErr.Code)
		}
	})
}

func TestFilter(t *testing.T) {
	t.Parallel()

	t.Run("disabled filter never filters", func(t *testing.T) {
		t.Parallel()

		f, err := NewFilter()
		if err != nil {
			t.Fatal(err)
		}

		if mustFilter(t, f, "any/file.go") {
			t.Error("Disabled filter should not filter")
		}
	})
}

func TestNewFilter_MultiErrorAggregation(t *testing.T) {
	t.Parallel()

	cfg1 := failingFilterConfig("config error 1")
	cfg2 := failingFilterConfig("config error 2")

	_, err := NewFilter(cfg1, cfg2)
	if err == nil {
		t.Fatal("NewFilter should return error when multiple configs fail")
	}

	errMsg := err.Error()

	if !strings.Contains(errMsg, "config error 1") {
		t.Errorf("multi-error should mention first error, got: %s", errMsg)
	}

	if !strings.Contains(errMsg, "config error 2") {
		t.Errorf("multi-error should mention second error, got: %s", errMsg)
	}
}
