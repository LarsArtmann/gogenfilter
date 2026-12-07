package gogenfilter

import (
	"errors"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestGetSQLOutputDirs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		yaml     string
		wantDirs int
	}{
		{
			name: "extracts output directories",
			yaml: `version: "2"
sql:
  - schema: "schema.sql"
    engine: "postgresql"
    gen:
      go:
        package: "db"
        out: "internal/db"
  - schema: "schema2.sql"
    engine: "mysql"
    gen:
      go:
        package: "models"
        out: "pkg/models"
`,
			wantDirs: 2,
		},
		{
			name: "handles empty out field",
			yaml: `version: "2"
sql:
  - schema: "schema.sql"
    engine: "postgresql"
    gen:
      go:
        package: "db"
`,
			wantDirs: 0,
		},
		{
			name: "v2 codegen and json",
			yaml: `version: "2"
sql:
  - schema: "schema/"
    engine: "postgresql"
    gen:
      go:
        package: "db"
        out: "gen/db"
      json:
        out: "gen/json"
    codegen:
      - plugin: "go-structs"
        out: "gen/structs"
`,
			wantDirs: 3,
		},
		{
			name: "v1 multiple packages",
			yaml: `version: "1"
packages:
  - name: "db"
    path: "gen/db"
    engine: "postgresql"
  - name: "models"
    path: "gen/models"
    engine: "mysql"
`,
			wantDirs: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			testSQLOutputDirs(t, tt.yaml, tt.wantDirs)
		})
	}

	t.Run("no config files", func(t *testing.T) {
		t.Parallel()

		tmpDir := t.TempDir()

		dirs, err := GetSQLOutputDirs([]string{tmpDir})
		if err != nil {
			t.Fatalf("GetSQLOutputDirs() error = %v", err)
		}

		assertEqual(t, "len(dirs)", len(dirs), 0)
	})
}

func TestGetSQLOutputDirsMultipleConfigsWarning(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	dir1 := filepath.Join(tmpDir, "svc1")
	dir2 := filepath.Join(tmpDir, "svc2")

	mkdirAll(t, dir1)
	mkdirAll(t, dir2)
	writeSQLCConfigFile(t, dir1, "sqlc.yaml")
	writeSQLCConfigFile(t, dir2, "sqlc.yaml")

	dirs, err := GetSQLOutputDirs([]string{tmpDir})
	if err != nil {
		t.Fatalf("GetSQLOutputDirs() error = %v", err)
	}

	assertEqual(t, "len(dirs)", len(dirs), 0)
}

func TestGetSQLOutputDirsFS_InvalidYAML_ErrorCode(t *testing.T) {
	t.Parallel()

	fsys := createFSWithFile(t, "sqlc.yaml", "version: \"2\"\nsql:\n  - [invalid\n")

	_, err := GetSQLOutputDirsFS(fsys, []string{"."})
	if err == nil {
		t.Fatal("GetSQLOutputDirsFS() expected error for invalid YAML")
	}

	assertEqual(t, "ErrorCode", err.ErrorCode(), CodeSQLCConfigCollect)

	assertErrorsIs(t, err, ErrSQLCConfigCollect)

	inner, ok := errors.AsType[*SQLCConfigError](err.Unwrap())
	if !ok {
		t.Fatal("unwrap should expose inner SQLCConfigError")
	}

	assertEqual(t, "inner ErrorCode", inner.ErrorCode(), CodeSQLCConfigParse)
}

func TestGetSQLOutputDirs_V1Format_ReturnsOutputDirs(t *testing.T) {
	t.Parallel()

	v1YAML := `version: "1"
packages:
  - name: "db"
    path: "internal/db"
    queries: "./sql/query/"
    schema: "./sql/schema/"
    engine: "postgresql"
`
	testSQLOutputDirs(t, v1YAML, 1)
}

func TestGetSQLOutputDirs_FindError(t *testing.T) {
	t.Parallel()

	_, err := GetSQLOutputDirs([]string{"/nonexistent/path/that/does/not/exist"})
	if err == nil {
		t.Fatal("GetSQLOutputDirs should return error for nonexistent path")
	}

	assertEqual(t, "ErrorCode", err.ErrorCode(), CodeSQLCConfigFind)
}

func TestGetSQLOutputDirs_ParseError(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "sqlc.yaml")

	writeFile(t, configPath, "version: \"3\"\n")

	_, err := GetSQLOutputDirs([]string{tmpDir})
	if err == nil {
		t.Fatal("GetSQLOutputDirs should return error for unsupported version")
	}

	assertEqual(t, "ErrorCode", err.ErrorCode(), CodeSQLCConfigCollect)
}

func TestGetSQLOutputDirsFS_ParseError(t *testing.T) {
	t.Parallel()

	fsys := fstest.MapFS{
		testFileSQLCConfig: {
			Data: []byte("version: \"3\"\n"),
		},
	}

	_, err := GetSQLOutputDirsFS(fsys, []string{"."})
	if err == nil {
		t.Fatal("GetSQLOutputDirsFS should return error for unsupported version")
	}

	assertEqual(t, "ErrorCode", err.ErrorCode(), CodeSQLCConfigCollect)
}

func TestGetSQLOutputDirsFS_FindError(t *testing.T) {
	t.Parallel()

	fsys := fstest.MapFS{}

	_, err := GetSQLOutputDirsFS(fsys, []string{"nonexistent_dir"})
	if err == nil {
		t.Fatal("GetSQLOutputDirsFS should return error for nonexistent dir")
	}

	assertEqual(t, "ErrorCode", err.ErrorCode(), CodeSQLCConfigWalk)
}

func TestGetSQLOutputDirsFS_Success(t *testing.T) {
	t.Parallel()

	fsys := createFSWithFile(t, "sqlc.yaml", `version: "2"
sql:
  - schema: "schema/"
    engine: "postgresql"
    gen:
      go:
        package: "db"
        out: "gen/db"
`)

	dirs, err := GetSQLOutputDirsFS(fsys, []string{"."})
	if err != nil {
		t.Fatalf("GetSQLOutputDirsFS error: %v", err)
	}

	assertLen(t, "output dirs", len(dirs), 1)
}

func TestGetSQLOutputDirsFS_ConfigReadError(t *testing.T) {
	t.Parallel()

	fsys := createFSWithPath(t, "project/sqlc.yaml", "version: \"2\"\nsql:\n  - [invalid\n")

	_, err := GetSQLOutputDirsFS(fsys, []string{"project"})
	if err == nil {
		t.Fatal("GetSQLOutputDirsFS should return error for invalid YAML")
	}

	assertErrorsIs(t, err, ErrSQLCConfigCollect)
}
