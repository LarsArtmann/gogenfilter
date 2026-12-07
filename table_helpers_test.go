package gogenfilter

import (
	"fmt"
	"testing"
)

type boolTestCase[T any] struct {
	name     string
	input    T
	expected bool
}

func runBoolTableTest[T any](
	t *testing.T,
	tests []boolTestCase[T],
	predicate func(T) bool,
	fnName string,
) {
	t.Helper()

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := predicate(testCase.input)

			assertEqual(t, fnName+"()", got, testCase.expected)
		})
	}
}

func addBoolTestCase(
	tests []boolTestCase[string],
	name, code string,
	expected bool,
) []boolTestCase[string] {
	return append(tests, boolTestCase[string]{
		name,
		code,
		expected,
	})
}

type generatedFileTest struct {
	name     string
	filePath string
	content  string
	expected bool
}

func simpleGeneratedFileTests(
	generatorName, generatedFilePath, generatedContent, regularFilePath, regularContent string,
) []generatedFileTest {
	return []generatedFileTest{
		{
			name:     generatorName + " generated file",
			filePath: generatedFilePath,
			content:  generatedContent,
			expected: true,
		},
		{
			name:     "not " + generatorName + " - regular file",
			filePath: regularFilePath,
			content:  regularContent,
			expected: false,
		},
	}
}

func generatedFileTests4(
	name string,
	mainPath, mainContent string,
	altPath, altContent string,
	noCommentPath, noCommentContent string,
	wrongExtPath, wrongExtContent string,
) []generatedFileTest {
	return []generatedFileTest{
		{
			name:     name + " " + mainPath,
			filePath: mainPath,
			content:  mainContent,
			expected: true,
		},
		{
			name:     name + " " + altPath,
			filePath: altPath,
			content:  altContent,
			expected: true,
		},
		{
			name:     name + " without comment",
			filePath: noCommentPath,
			content:  noCommentContent,
			expected: false,
		},
		{
			name:     "not " + name + " - wrong extension",
			filePath: wrongExtPath,
			content:  wrongExtContent,
			expected: false,
		},
	}
}

func runGeneratedFileTest(
	t *testing.T,
	tests []generatedFileTest,
	matchFn func(string, string) bool,
	fnName string,
) {
	t.Helper()

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := matchFn(testCase.filePath, testCase.content)

			assertEqual(t, fmt.Sprintf("%s(%q)", fnName, testCase.filePath), got, testCase.expected)
		})
	}
}

func testStringer[T any](t *testing.T, name string, cases []struct {
	value    T
	expected string
},
) {
	t.Helper()

	for _, testCase := range cases {
		t.Run(fmt.Sprintf("%s/%v", name, testCase.value), func(t *testing.T) {
			t.Parallel()

			var got string

			if s, ok := any(testCase.value).(interface{ String() string }); ok {
				got = s.String()
			} else {
				t.Skip("type does not implement String()")

				return
			}

			if got != testCase.expected {
				t.Errorf(
					"%s(%v).String() = %q, want %q",
					name, testCase.value, got, testCase.expected,
				)
			}
		})
	}
}

type filenameTestCase struct {
	name     string
	filename string
	options  map[FilterOption]struct{}
	expected FilterReason
}

type generatorTestCase struct {
	name  string
	fn    func(string, string) bool
	tests []generatedFileTest
}

type matchPatternTestCase struct {
	name     string
	path     string
	pattern  string
	expected bool
}

type shouldFilterTestCase struct {
	name         string
	fileName     string
	content      string
	opts         []FilterOption
	shouldFilter bool
}

func newFilterTest(
	name, fileName, content string,
	opts ...FilterOption,
) shouldFilterTestCase {
	return shouldFilterTestCase{
		name:         name,
		fileName:     fileName,
		content:      content,
		opts:         opts,
		shouldFilter: true,
	}
}
