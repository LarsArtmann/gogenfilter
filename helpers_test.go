package gogenfilter

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func assertFieldEqual[T comparable](t *testing.T, name string, got, want T, format string) {
	t.Helper()

	if got != want {
		t.Errorf("%s = "+format+", want "+format, name, got, want)
	}
}

func assertStringField(t *testing.T, fieldName, actual, expected string) {
	t.Helper()

	assertFieldEqual(t, fieldName, actual, expected, "%q")
}

func assertEqual[T comparable](t *testing.T, name string, got, want T) {
	t.Helper()

	assertFieldEqual(t, name, got, want, "%v")
}

func assertCallResult[T comparable](t *testing.T, fnName string, arg any, got, want T) {
	t.Helper()

	if got != want {
		if arg == nil {
			t.Errorf("%s() = %v, want %v", fnName, got, want)
		} else {
			t.Errorf("%s(%v) = %v, want %v", fnName, arg, got, want)
		}
	}
}

func assertContains(t *testing.T, got, substr string) {
	t.Helper()

	if !strings.Contains(got, substr) {
		t.Errorf("String() = %q, want to contain %s", got, substr)
	}
}

func assertNotContains(t *testing.T, got, substr, msg string) {
	t.Helper()

	if strings.Contains(got, substr) {
		t.Errorf("%s, got: %s", msg, got)
	}
}

func assertLen(t *testing.T, name string, got, want int) {
	t.Helper()

	if got != want {
		t.Errorf("expected %d %s, got %d", want, name, got)
	}
}

func assertMapLen[K, V comparable](t *testing.T, name string, got map[K]V, want int) {
	t.Helper()

	assertLen(t, name, len(got), want)
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()

	err := os.WriteFile(path, []byte(content), 0o600)
	if err != nil {
		t.Fatal(err)
	}
}

func mkdirAll(t *testing.T, dir string) {
	t.Helper()

	err := os.MkdirAll(dir, 0o750)
	if err != nil {
		t.Fatal(err)
	}
}

func createTempFile(t *testing.T, name, content string) string {
	t.Helper()

	tmpDir := t.TempDir()

	filePath := filepath.Join(tmpDir, name)

	err := os.WriteFile(filePath, []byte(content), 0o600)
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	return filePath
}

func newMapFile(content string) *fstest.MapFile {
	return &fstest.MapFile{
		Data: []byte(content),
	}
}

func createFSWithFile(t *testing.T, filename, content string) fstest.MapFS {
	t.Helper()

	return fstest.MapFS{
		filename: newMapFile(content),
	}
}

func createFSWithPath(t *testing.T, relPath, content string) fstest.MapFS {
	t.Helper()

	return fstest.MapFS{
		relPath: newMapFile(content),
	}
}

func assertErrorsIs(t *testing.T, err, sentinel error) {
	t.Helper()

	if !errors.Is(err, sentinel) {
		t.Errorf("expected %v, got: %v", sentinel, err)
	}
}

func assertUnwrapSentinel(t *testing.T, err error) {
	t.Helper()

	if !errors.Is(err, os.ErrPermission) {
		t.Error("Unwrap should expose inner error")
	}
}

func assertErrorHasBrandedPrefix(t *testing.T, err error) {
	t.Helper()

	if !strings.HasPrefix(err.Error(), "[gogenfilter:") {
		t.Errorf("Error() missing branded prefix: %q", err.Error())
	}
}
