package gogenfilter

import (
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestShouldSkipDirectory(t *testing.T) {
	t.Parallel()

	tests := []boolTestCase[string]{
		{name: "root dot", input: ".", expected: false},
		{name: "empty name", input: "", expected: false},
		{name: "regular directory", input: "src", expected: false},
		{name: "hidden directory", input: ".git", expected: true},
		{name: "hidden directory with dot", input: ".cache", expected: true},
		{name: "node_modules", input: nodeModulesDir, expected: true},
		{name: "vendor", input: vendorDir, expected: true},
	}

	runBoolTableTest(t, tests, shouldSkipDirectory, "shouldSkipDirectory")
}

func TestRecordSQLCConfig(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		filePath string
		wantLen  int
	}{
		{name: "sqlc.yaml file", filePath: "/project/sqlc.yaml", wantLen: 1},
		{name: "sqlc.yml file", filePath: "/project/config/sqlc.yml", wantLen: 1},
		{name: "other yaml file", filePath: "/project/config.yaml", wantLen: 0},
		{name: "go file", filePath: "/project/main.go", wantLen: 0},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			configs := make(map[string]string)
			recordSQLCConfig(testCase.filePath, configs)

			assertEqual(t, "len(configs)", len(configs), testCase.wantLen)

			if testCase.wantLen > 0 {
				dir := filepath.Dir(testCase.filePath)

				if configs[testCase.filePath] != dir {
					t.Errorf("config dir = %q, want %q", configs[testCase.filePath], dir)
				}
			}
		})
	}
}

func TestFindSQLCConfigs_FindsInDirectory(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	writeSQLCConfigFile(t, tmpDir, "sqlc.yaml")

	configs, err := FindSQLCConfigs([]string{tmpDir})
	if err != nil {
		t.Fatalf("FindSQLCConfigs() error = %v", err)
	}

	assertEqual(t, "len(configs)", len(configs), 1)
}

func TestFindSQLCConfigs_FindsBothYamlAndYml(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	writeSQLCConfigFile(t, tmpDir, "sqlc.yaml")
	writeSQLCConfigFile(t, tmpDir, "sqlc.yml")

	configs, err := FindSQLCConfigs([]string{tmpDir})
	if err != nil {
		t.Fatalf("FindSQLCConfigs() error = %v", err)
	}

	assertEqual(t, "len(configs)", len(configs), 2)
}

func TestFindSQLCConfigs_FindsInNestedDirectory(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	nestedDir := filepath.Join(tmpDir, "internal", "db")
	mkdirAll(t, nestedDir)

	writeSQLCConfigFile(t, nestedDir, "sqlc.yaml")

	configs, err := FindSQLCConfigs([]string{tmpDir})
	if err != nil {
		t.Fatalf("FindSQLCConfigs() error = %v", err)
	}

	assertEqual(t, "len(configs)", len(configs), 1)
}

func TestFindSQLCConfigs_SkipsDirectories(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		dir  string
	}{
		{"Git", ".git"},
		{"Vendor", vendorDir},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tmpDir := t.TempDir()
			testSQLCConfigInSkippedDir(t, tmpDir, filepath.Join(tmpDir, tt.dir))
		})
	}
}

func TestFindSQLCConfigs_EmptyPaths(t *testing.T) {
	t.Parallel()

	configs, err := FindSQLCConfigs([]string{})
	if err != nil {
		t.Fatalf("FindSQLCConfigs() error = %v", err)
	}

	assertEqual(t, "len(configs)", len(configs), 0)
}

func TestFindSQLCConfigs_NonExistentPath(t *testing.T) {
	t.Parallel()

	configs, err := FindSQLCConfigs([]string{"/nonexistent/path"})
	if err == nil {
		t.Error("FindSQLCConfigs() expected error for non-existent path, got nil")
	}

	assertEqual(t, "len(configs)", len(configs), 0)
}

func TestFindSQLCConfigs_NonExistentPath_ErrorCode(t *testing.T) {
	t.Parallel()

	_, err := FindSQLCConfigs([]string{"/nonexistent/path"})
	if err == nil {
		t.Fatal("FindSQLCConfigs() expected error for non-existent path")
	}

	assertErrorHasBrandedPrefix(t, err)

	assertErrorsIs(t, err, ErrSQLCConfigFind)

	assertErrorHasBrandedPrefix(t, err)
}

func TestFindSQLCConfigsFS_WalkError(t *testing.T) {
	t.Parallel()

	fsys := fstest.MapFS{}

	_, err := FindSQLCConfigsFS(fsys, []string{"nonexistent_dir"})
	if err == nil {
		t.Fatal("FindSQLCConfigsFS should return error for nonexistent dir")
	}

	assertEqual(t, "ErrorCode", err.ErrorCode(), CodeSQLCConfigWalk)
}
