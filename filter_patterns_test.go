package gogenfilter

import (
	"testing"
	"testing/fstest"
)

func TestFilterWithIncludes(t *testing.T) {
	t.Parallel()

	t.Run("matching include pattern still detects generated code", func(t *testing.T) {
		t.Parallel()

		opts, err := WithFilterOptions(FilterSQLC)
		if err != nil {
			t.Fatal(err)
		}

		filter, err := NewFilter(
			opts,
			WithIncludePatterns("*.sql.go"),
		)
		if err != nil {
			t.Fatal(err)
		}

		if !mustFilter(t, filter, "query.sql.go") {
			t.Error("expected generated file matching include pattern to still be filtered")
		}
	})

	t.Run("matching include pattern for non-generated file is not filtered", func(t *testing.T) {
		t.Parallel()

		mapFS := fstest.MapFS{
			mainGo: newMapFile("package main\nfunc main() {}"),
		}

		opts, err := WithFilterOptions(FilterSQLC)
		if err != nil {
			t.Fatal(err)
		}

		filter, err := NewFilter(
			opts,
			WithIncludePatterns("main.go"),
			WithFS(mapFS),
		)
		if err != nil {
			t.Fatal(err)
		}

		if mustFilter(t, filter, "main.go") {
			t.Error("expected non-generated file matching include pattern to not be filtered")
		}
	})

	t.Run("non-matching path is filtered with include reason", func(t *testing.T) {
		t.Parallel()

		filter, err := NewFilter(
			WithIncludePatterns("pkg/*.go"),
		)
		if err != nil {
			t.Fatal(err)
		}

		if !mustFilter(t, filter, "other/file.go") {
			t.Error("expected non-matching path to be filtered")
		}
	})

	t.Run("include pattern with wildcard", func(t *testing.T) {
		t.Parallel()

		filter, err := NewFilter(
			WithIncludePatterns("*.go"),
		)
		if err != nil {
			t.Fatal(err)
		}

		if mustFilter(t, filter, "main.go") {
			t.Error("expected *.go to match main.go")
		}
	})
}

func TestFilterWithIncludesMultiple(t *testing.T) {
	t.Parallel()

	filter, err := NewFilter(
		WithIncludePatterns("keep.go", "safe.go"),
	)
	if err != nil {
		t.Fatal(err)
	}

	if mustFilter(t, filter, "keep.go") {
		t.Error("expected keep.go to match")
	}

	if mustFilter(t, filter, "safe.go") {
		t.Error("expected safe.go to match")
	}

	if !mustFilter(t, filter, "remove.go") {
		t.Error("expected remove.go to be filtered")
	}
}

func TestFilterIntegration(t *testing.T) {
	t.Parallel()

	for _, tt := range shouldFilterTestCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assertFilterBehavior(t, tt.fileName, tt.content, tt.opts, tt.shouldFilter)
		})
	}
}

func TestFilterString(t *testing.T) {
	t.Parallel()

	t.Run("disabled filter", func(t *testing.T) {
		t.Parallel()

		filter, err := NewFilter()
		if err != nil {
			t.Fatal(err)
		}

		assertContains(t, filter.String(), "disabled")
	})

	t.Run("enabled with options", func(t *testing.T) {
		t.Parallel()

		opts, err := WithFilterOptions(FilterSQLC, FilterTempl)
		if err != nil {
			t.Fatal(err)
		}

		filter, err := NewFilter(opts)
		if err != nil {
			t.Fatal(err)
		}

		str := filter.String()

		assertContains(t, str, "sqlc")
		assertContains(t, str, "templ")
		assertContains(t, str, "options=")
	})

	t.Run("enabled with include patterns", func(t *testing.T) {
		t.Parallel()

		filter, err := NewFilter(WithIncludePatterns("pkg/*.go"))
		if err != nil {
			t.Fatal(err)
		}

		str := filter.String()
		assertContains(t, str, "includes=")
		assertContains(t, str, "Filter(")
		assertNotContains(t, str, "options=", "pattern-only filter should not show options")
	})

	t.Run("enabled with exclude patterns", func(t *testing.T) {
		t.Parallel()

		filter, err := NewFilter(WithExcludePatterns("vendor/**"))
		if err != nil {
			t.Fatal(err)
		}

		str := filter.String()
		assertContains(t, str, "excludes=")
		assertNotContains(t, str, "options=", "pattern-only filter should not show options")
	})

	t.Run("enabled with all options and patterns", func(t *testing.T) {
		t.Parallel()

		opts, err := WithFilterOptions(FilterAll)
		if err != nil {
			t.Fatal(err)
		}

		filter, err := NewFilter(
			opts,
			WithIncludePatterns("pkg/*.go"),
			WithExcludePatterns("vendor/**"),
		)
		if err != nil {
			t.Fatal(err)
		}

		str := filter.String()

		assertContains(t, str, "options=")
		assertContains(t, str, "includes=")
		assertContains(t, str, "excludes=")
	})
}
