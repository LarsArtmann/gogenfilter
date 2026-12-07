package gogenfilter

import (
	"errors"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

func TestFileReadErrorMessaging(t *testing.T) {
	t.Parallel()

	t.Run("branded error message with cause", func(t *testing.T) {
		t.Parallel()

		err := &FileReadError{
			Code: CodeFileRead,
			Path: dbModelsGo,
			Err:  os.ErrNotExist,
		}

		msg := err.Error()

		assertBrandedErrorMessage(t, msg, "file_read", dbModelsGo, "")
	})

	t.Run("branded error message without cause", func(t *testing.T) {
		t.Parallel()

		err := &FileReadError{ //nolint:exhaustruct
			Code: CodeFileRead,
			Path: mainGo,
		}

		msg := err.Error()

		assertBrandedErrorMessage(t, msg, "file_read", mainGo, "")
	})
}

func TestFileReadError_Unwrap(t *testing.T) {
	t.Parallel()

	err := &FileReadError{
		Code: CodeFileRead,
		Path: dbModelsGo,
		Err:  os.ErrPermission,
	}

	assertUnwrapSentinel(t, err)
}

func TestFileReadError_ErrorCode(t *testing.T) {
	t.Parallel()

	err := &FileReadError{ //nolint:exhaustruct
		Code: CodeFileRead,
		Path: dbModelsGo,
	}

	testErrorCodeReturnsCode(t, err, CodeFileRead)
}

func TestDetectReasonFileFS_ReturnsBrandedFileReadError(t *testing.T) {
	t.Parallel()

	fsys := fstest.MapFS{}

	reason, err := DetectReasonFileFS(fsys, "nonexistent.go", FilterAll)

	if reason != ReasonNotFiltered {
		t.Errorf("reason = %q, want %q", reason, ReasonNotFiltered)
	}

	if err == nil {
		t.Fatal("expected error for non-existent file")
	}

	readErr := assertErrorType[*FileReadError](t, err)

	testErrorCodeReturnsCode(t, readErr, CodeFileRead)

	if readErr.Path != "nonexistent.go" {
		t.Errorf("Path = %q, want %q", readErr.Path, "nonexistent.go")
	}

	if !errors.Is(err, ErrFileRead) {
		t.Error("errors.Is should match ErrFileRead sentinel")
	}

	assertErrorHasBrandedPrefix(t, err)
}

func TestFilterDetailedAndContent_ReturnsBrandedFileReadError(t *testing.T) {
	t.Parallel()

	fsys := fstest.MapFS{}

	opts, _ := WithFilterOptions(FilterSQLC)

	filter, filterErr := NewFilter(opts, WithFS(fsys))
	if filterErr != nil {
		t.Fatalf("NewFilter failed: %v", filterErr)
	}

	_, _, err := filter.FilterDetailedAndContent("nonexistent.go")
	if err == nil {
		t.Fatal("expected error for non-existent file")
	}

	readErr := assertErrorType[*FileReadError](t, err)

	testErrorCodeReturnsCode(t, readErr, CodeFileRead)

	if readErr.Path != "nonexistent.go" {
		t.Errorf("Path = %q, want %q", readErr.Path, "nonexistent.go")
	}

	if !errors.Is(err, ErrFileRead) {
		t.Error("errors.Is should match ErrFileRead sentinel")
	}

	assertErrorHasBrandedPrefix(t, err)
}

func TestDetectReasonReader_ReturnsBrandedFileReadError(t *testing.T) {
	t.Parallel()

	reader := &failingReader{err: os.ErrPermission}

	_, err := DetectReasonReader("stream.go", reader, FilterSQLC)
	if err == nil {
		t.Fatal("expected error from failing reader")
	}

	readErr := assertErrorType[*FileReadError](t, err)

	testErrorCodeReturnsCode(t, readErr, CodeFileRead)

	if readErr.Path != "stream.go" {
		t.Errorf("Path = %q, want %q", readErr.Path, "stream.go")
	}

	if !errors.Is(err, os.ErrPermission) {
		t.Error("Unwrap should expose inner os.ErrPermission")
	}

	assertErrorHasBrandedPrefix(t, err)
}

type failingReader struct{ err error }

func (r *failingReader) Read(_ []byte) (int, error) { return 0, r.err }

func TestErrorCodeIncludesFileRead(t *testing.T) {
	t.Parallel()

	if CodeFileRead.String() != "file_read" {
		t.Errorf("CodeFileRead.String() = %q, want %q", CodeFileRead.String(), "file_read")
	}
}

func TestFileReadErrorFsPathError(t *testing.T) {
	t.Parallel()

	fsys := fstest.MapFS{}

	_, err := readFile(fsys, "missing.go")
	if err == nil {
		t.Fatal("expected error from readFile with missing file")
	}

	readErr := assertErrorType[*FileReadError](t, err)

	testErrorCodeReturnsCode(t, readErr, CodeFileRead)

	if !strings.Contains(readErr.Error(), "missing.go") {
		t.Errorf("Error() should contain path: %q", readErr.Error())
	}
}
