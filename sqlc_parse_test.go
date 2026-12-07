package gogenfilter

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestParseSQLCConfig_Valid(t *testing.T) {
	t.Parallel()

	content := `version: "2"
sql:
  - schema: "schema.sql"
    engine: "postgresql"
    gen:
      go:
        package: "db"
        out: "internal/db"
`
	config := parseSQLCConfigFromYAML(t, content)

	if config.Version != "2" {
		t.Errorf("Version = %q, want %q", config.Version, "2")
	}

	assertLen(t, "SQL entries", len(config.SQL), 1)

	assertStringField(t, "Schema", config.SQL[0].Schema, "schema.sql")
	assertStringField(t, "Engine", config.SQL[0].Engine, "postgresql")
	assertStringField(t, "Package", config.SQL[0].Gen.Go.Package, "db")
	assertSQLGoOut(t, config, "internal/db")
}

func TestParseSQLCConfig_NonExistent(t *testing.T) {
	t.Parallel()

	_, err := parseSQLCConfig("/nonexistent/sqlc.yaml")
	if err == nil {
		t.Error("parseSQLCConfig() expected error for non-existent file")
	}
}

func TestParseSQLCConfig_InvalidYAML(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "sqlc.yaml")

	content := `version: "2"
sql:
  - [invalid yaml structure
`
	writeFile(t, configPath, content)

	_, err := parseSQLCConfig(configPath)
	if err == nil {
		t.Error("parseSQLCConfig() expected error for invalid yaml")
	}
}

func TestParseSQLCConfig_NonExistent_ErrorCode(t *testing.T) {
	t.Parallel()

	_, err := parseSQLCConfig("/nonexistent/sqlc.yaml")
	if err == nil {
		t.Fatal("parseSQLCConfig() expected error for non-existent file")
	}

	assertEqual(t, "ErrorCode", err.ErrorCode(), CodeSQLCConfigRead)

	assertErrorsIs(t, err, ErrSQLCConfigRead)

	assertErrorHasBrandedPrefix(t, err)
}

func TestParseSQLCConfig_InvalidYAML_ErrorCode(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "sqlc.yaml")
	writeFile(t, configPath, "version: \"2\"\nsql:\n  - [invalid yaml structure\n")

	_, err := parseSQLCConfig(configPath)
	if err == nil {
		t.Fatal("parseSQLCConfig() expected error for invalid YAML")
	}

	assertEqual(t, "ErrorCode", err.ErrorCode(), CodeSQLCConfigParse)

	assertErrorsIs(t, err, ErrSQLCConfigParse)

	assertErrorHasBrandedPrefix(t, err)
}

func TestParseSQLCConfigFS_NonExistent_ErrorCode(t *testing.T) {
	t.Parallel()

	fsys := createFSWithFile(t, "sqlc.yaml", "version: \"2\"")

	_, err := parseSQLCConfigFS(fsys, "nonexistent/sqlc.yaml")
	if err == nil {
		t.Fatal("parseSQLCConfigFS() expected error for non-existent file")
	}

	assertEqual(t, "ErrorCode", err.ErrorCode(), CodeSQLCConfigRead)

	assertErrorsIs(t, err, ErrSQLCConfigRead)
}

func TestParseSQLCConfig_V1Format(t *testing.T) {
	t.Parallel()

	content := `version: "1"
packages:
  - name: "db"
    path: "internal/db"
    queries: "./sql/query/"
    schema: "./sql/schema/"
    engine: "postgresql"
`
	config := parseSQLCConfigFromYAML(t, content)

	assertStringField(t, "Version", config.Version, "1")

	assertLen(t, "SQL entries", len(config.SQL), 1)

	if config.SQL[0].Gen.Go == nil {
		t.Fatal("v1 SQL entry should have non-nil Go config")
	}

	assertSQLGoOut(t, config, "internal/db")
}

func TestParseSQLCConfig_V2CodegenOutput(t *testing.T) {
	t.Parallel()

	content := `version: "2"
sql:
  - schema: "schema/"
    engine: "postgresql"
    gen:
      go:
        package: "db"
        out: "gen/db"
    codegen:
      - plugin: "go-structs"
        out: "gen/structs"
      - plugin: "go-embed"
        out: "gen/embed"
`
	config := parseSQLCConfigFromYAML(t, content)

	assertLen(t, "SQL entries", len(config.SQL), 1)
	assertCodegenLen(t, config, 2)

	assertCodegenEntry(t, config, 0, "gen/structs", "go-structs")
	assertStringField(t, "Codegen[1].Out", config.SQL[0].Codegen[1].Out, "gen/embed")
}

func TestParseSQLCConfig_V2JSONOutput(t *testing.T) {
	t.Parallel()

	content := `version: "2"
sql:
  - schema: "schema/"
    engine: "postgresql"
    gen:
      go:
        package: "db"
        out: "gen/db"
      json:
        out: "gen/json"
`
	config := parseSQLCConfigFromYAML(t, content)

	if config.SQL[0].Gen.JSON == nil {
		t.Fatal("Gen.JSON should not be nil")
	}

	assertStringField(t, "Gen.JSON.Out", config.SQL[0].Gen.JSON.Out, "gen/json")
}

func TestParseSQLCConfig_UnsupportedVersion(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "sqlc.yaml")
	writeFile(t, configPath, "version: \"3\"\n")

	_, err := parseSQLCConfig(configPath)
	if err == nil {
		t.Fatal("expected error for unsupported version")
	}

	assertEqual(t, "ErrorCode", err.ErrorCode(), CodeSQLCConfigParse)
}

func TestParseSQLCConfig_V2GoNil(t *testing.T) {
	t.Parallel()

	content := `version: "2"
sql:
  - schema: "schema/"
    engine: "postgresql"
    codegen:
      - plugin: "custom"
        out: "gen/custom"
`
	config := parseSQLCConfigFromYAML(t, content)

	if config.SQL[0].Gen.Go != nil {
		t.Error("Gen.Go should be nil when not specified")
	}

	assertCodegenLen(t, config, 1)
}

func TestUnmarshalSQLCConfig_V2ParseError(t *testing.T) {
	t.Parallel()

	data := []byte("version: \"2\"\nsql: not_a_list\n")

	_, err := unmarshalSQLCConfig(data, "sqlc.yaml")
	if err == nil {
		t.Fatal("unmarshalSQLCConfig should return error for invalid v2 config")
	}

	assertEqual(t, "ErrorCode", err.ErrorCode(), CodeSQLCConfigParse)
}

func TestUnmarshalSQLCConfig_UnsupportedVersion(t *testing.T) {
	t.Parallel()

	data := []byte("version: \"3\"\n")

	_, err := unmarshalSQLCConfig(data, "sqlc.yaml")
	if err == nil {
		t.Fatal("unmarshalSQLCConfig should return error for unsupported version")
	}

	assertEqual(t, "ErrorCode", err.ErrorCode(), CodeSQLCConfigParse)

	if !strings.Contains(err.Error(), "unsupported") {
		t.Errorf("error should mention unsupported version, got: %s", err.Error())
	}
}

func TestParseV1AsV2_ParseError(t *testing.T) {
	t.Parallel()

	data := []byte("version: \"1\"\npackages: [invalid\n")

	_, err := parseV1AsV2(data, "sqlc.yaml")
	if err == nil {
		t.Fatal("parseV1AsV2 should return error for invalid v1 YAML")
	}

	assertEqual(t, "ErrorCode", err.ErrorCode(), CodeSQLCConfigParse)
}

func TestParseV1AsV2_EmptyPackagePath(t *testing.T) {
	t.Parallel()

	data := []byte(`version: "1"
packages:
  - name: "db"
    path: ""
    engine: "postgresql"
  - name: "models"
    path: "gen/models"
    engine: "mysql"
`)

	config, err := parseV1AsV2(data, "sqlc.yaml")
	if err != nil {
		t.Fatalf("parseV1AsV2 error: %v", err)
	}

	assertLen(t, "SQL entries", len(config.SQL), 1)
	assertSQLGoOut(t, config, "gen/models")
}
