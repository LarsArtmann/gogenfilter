package gogenfilter

import (
	"fmt"
	"path/filepath"
	"testing"
)

func writeSQLCConfigFile(t *testing.T, dir, filename string) {
	t.Helper()

	writeFile(t, filepath.Join(dir, filename), "version: \"2\"")
}

type sqlcFilenameTestCase struct {
	name     string
	path     string
	expected bool
}

func runSQLCFilenameTests(t *testing.T, tests []sqlcFilenameTestCase) {
	t.Helper()

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := matchesSQLCFilename(testCase.path)

			assertCallResult(t, "matchesSQLCFilename", testCase.path, got, testCase.expected)
		})
	}
}

func testSQLCConfigInSkippedDir(t *testing.T, tmpDir, dir string) {
	t.Helper()

	mkdirAll(t, dir)

	writeSQLCConfigFile(t, dir, "sqlc.yaml")

	configs, err := FindSQLCConfigs([]string{tmpDir})
	if err != nil {
		t.Fatalf("FindSQLCConfigs() error = %v", err)
	}

	assertEqual(t, "len(configs)", len(configs), 0)
}

func testSQLOutputDirs(t *testing.T, yamlContent string, wantDirs int) {
	t.Helper()

	tmpDir := t.TempDir()

	writeFile(t, filepath.Join(tmpDir, "sqlc.yaml"), yamlContent)

	dirs, err := GetSQLOutputDirs([]string{tmpDir})
	if err != nil {
		t.Fatalf("GetSQLOutputDirs() error = %v", err)
	}

	assertEqual(t, "len(dirs)", len(dirs), wantDirs)
}

func ValidSQLCConfig(engine string) string {
	return "version: \"2\"\n" +
		"sql:\n" +
		"  - engine: \"" + engine + "\"\n" +
		"    schema: \"schema/\"\n" +
		"    gen:\n" +
		"      go:\n" +
		"        package: \"db\"\n" +
		"        out: \"db\"\n"
}

func assertSQLGoOut(t *testing.T, config *sqlcConfig, expectedOut string) {
	t.Helper()

	assertStringField(t, "Out", config.SQL[0].Gen.Go.Out, expectedOut)
}

func assertCodegenLen(t *testing.T, config *sqlcConfig, want int) {
	t.Helper()

	assertLen(t, "Codegen entries", len(config.SQL[0].Codegen), want)
}

func assertCodegenEntry(
	t *testing.T,
	config *sqlcConfig,
	index int,
	expectedOut, expectedPlugin string,
) {
	t.Helper()

	prefix := fmt.Sprintf("Codegen[%d]", index)

	assertStringField(t, prefix+".Out", config.SQL[0].Codegen[index].Out, expectedOut)
	assertStringField(t, prefix+".Plugin", config.SQL[0].Codegen[index].Plugin, expectedPlugin)
}

func parseSQLCConfigFromYAML(t *testing.T, yamlContent string) *sqlcConfig {
	t.Helper()

	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "sqlc.yaml")

	writeFile(t, configPath, yamlContent)

	config, err := parseSQLCConfig(configPath)
	if err != nil {
		t.Fatalf("parseSQLCConfig() error = %v", err)
	}

	return config
}
