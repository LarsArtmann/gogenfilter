package gogenfilter

import (
	"embed"
	"io/fs"
	"testing"
	"testing/fstest"
)

//go:embed testdata
var testdataFS embed.FS

type integrationFixture struct {
	path           string
	expectedReason FilterReason
}

func integrationFixtures() []integrationFixture {
	return []integrationFixture{
		{testdataSQLCModelsGo, ReasonSQLC},
		{"testdata/sqlc/query.sql.go", ReasonSQLC},
		{testdataTemplPageTemplGo, ReasonTempl},
		{testdataProtobufUserPbGo, ReasonProtobuf},
		{"testdata/protobuf/user_grpc.pb.go", ReasonProtobuf},
		{"testdata/go-enum/status_enum.go", ReasonGoEnum},
		{"testdata/wire/wire_gen.go", ReasonWire},
		{"testdata/moq/service_moq.go", ReasonMoq},
		{"testdata/mockgen/service_mock.go", ReasonMockgen},
		{"testdata/stringer/priority_string.go", ReasonStringer},
		{"testdata/oapi/petstore.gen.go", ReasonOapi},
		{"testdata/deepcopy/zz_generated.deepcopy.go", ReasonDeepcopy},
		{"testdata/deepcopy/deepcopy.go", ReasonDeepcopy},
		{"testdata/swagger/types_swagger_doc_generated.go", ReasonSwaggerDoc},
		{"testdata/handwritten/main.go", ReasonNotFiltered},
		{"testdata/handwritten/types.go", ReasonNotFiltered},
		{"testdata/handwritten/deepcopy.go", ReasonNotFiltered},
		{"testdata/deepcopy/types.go", ReasonNotFiltered},
	}
}

func assertFilterResult(t *testing.T, path string, got bool, expectedReason FilterReason) {
	t.Helper()

	expected := expectedReason != ReasonNotFiltered
	if got != expected {
		t.Errorf("Filter(%q) = %v, want %v", path, got, expected)
	}
}

func filterFromFS(t *testing.T, f *Filter, path string) bool {
	t.Helper()

	got, err := f.Filter(path)
	if err != nil {
		t.Fatalf("Filter(%q) error: %v", path, err)
	}

	return got
}

func TestIntegrationDetectReasonFromEmbedFS(t *testing.T) {
	t.Parallel()

	for _, fixture := range integrationFixtures() {
		t.Run(fixture.path, func(t *testing.T) {
			t.Parallel()

			reason := DetectReason(
				fixture.path,
				mustReadFile(t, testdataFS, fixture.path),
				FilterAll,
			)

			if reason != fixture.expectedReason {
				t.Errorf(
					"DetectReason(%q) = %v, want %v",
					fixture.path, reason, fixture.expectedReason,
				)
			}
		})
	}
}

func TestIntegrationFilterWithEmbedFS(t *testing.T) {
	t.Parallel()

	for _, fixture := range integrationFixtures() {
		t.Run(fixture.path, func(t *testing.T) {
			t.Parallel()

			configOpts, err := WithFilterOptions(FilterAll)
			if err != nil {
				t.Fatal(err)
			}

			f, err := NewFilter(configOpts, WithFS(testdataFS))
			if err != nil {
				t.Fatal(err)
			}

			got := filterFromFS(t, f, fixture.path)

			assertFilterResult(t, fixture.path, got, fixture.expectedReason)
		})
	}
}

func TestIntegrationFilterWithMapFS(t *testing.T) {
	t.Parallel()

	mapFS := fstest.MapFS{}

	for _, fixture := range integrationFixtures() {
		content := mustReadFile(t, testdataFS, fixture.path)
		mapFS[fixture.path] = &fstest.MapFile{Data: []byte(content)}
	}

	for _, fixture := range integrationFixtures() {
		t.Run(fixture.path, func(t *testing.T) {
			t.Parallel()

			configOpts, err := WithFilterOptions(FilterAll)
			if err != nil {
				t.Fatal(err)
			}

			f, err := NewFilter(configOpts, WithFS(mapFS))
			if err != nil {
				t.Fatal(err)
			}

			got := filterFromFS(t, f, fixture.path)

			assertFilterResult(t, fixture.path, got, fixture.expectedReason)
		})
	}
}

func TestIntegrationSpecificFilterOnlyMatchesOwnGenerator(t *testing.T) {
	t.Parallel()

	cases := []struct {
		path   string
		option FilterOption
		want   bool
	}{
		{testdataSQLCModelsGo, FilterSQLC, true},
		{testdataSQLCModelsGo, FilterTempl, false},
		{testdataTemplPageTemplGo, FilterTempl, true},
		{testdataTemplPageTemplGo, FilterSQLC, false},
		{testdataProtobufUserPbGo, FilterProtobuf, true},
		{testdataProtobufUserPbGo, FilterSQLC, false},
		{"testdata/handwritten/main.go", FilterGeneric, false},
		{testdataGoEnumStatusEnumGo, FilterGoEnum, true},
		{testdataGoEnumStatusEnumGo, FilterGeneric, true},
		{"testdata/deepcopy/deepcopy.go", FilterDeepcopy, true},
		{"testdata/deepcopy/deepcopy.go", FilterSQLC, false},
		{"testdata/handwritten/deepcopy.go", FilterDeepcopy, false},
		{"testdata/swagger/types_swagger_doc_generated.go", FilterSwaggerDoc, true},
		{"testdata/swagger/types_swagger_doc_generated.go", FilterDeepcopy, false},
	}

	mapFS := fstest.MapFS{}
	for _, tc := range cases {
		if _, exists := mapFS[tc.path]; !exists {
			content := mustReadFile(t, testdataFS, tc.path)
			mapFS[tc.path] = &fstest.MapFile{Data: []byte(content)}
		}
	}

	for _, tc := range cases {
		t.Run(tc.path+"/"+string(tc.option), func(t *testing.T) {
			t.Parallel()

			configOpts, err := WithFilterOptions(tc.option)
			if err != nil {
				t.Fatal(err)
			}

			f, err := NewFilter(configOpts, WithFS(mapFS))
			if err != nil {
				t.Fatal(err)
			}

			got, err := f.Filter(tc.path)
			if err != nil {
				t.Fatalf("Filter(%q) error: %v", tc.path, err)
			}

			if got != tc.want {
				t.Errorf("Filter(%q) with %v = %v, want %v", tc.path, tc.option, got, tc.want)
			}
		})
	}
}

func mustReadFile(t *testing.T, fsys fs.FS, path string) string {
	t.Helper()

	data, err := fs.ReadFile(fsys, path)
	if err != nil {
		t.Fatalf("read %q: %v", path, err)
	}

	return string(data)
}
