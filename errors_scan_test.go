package gogenfilter

import (
	"errors"
	"io/fs"
	"os"
	"testing"
)

func TestScanErrorMessaging(t *testing.T) {
	t.Parallel()

	t.Run("branded error message with phase and cause", func(t *testing.T) {
		t.Parallel()

		err := &ScanError{
			Code:  CodeScanWalk,
			Phase: "collect",
			Err:   os.ErrPermission,
		}

		msg := err.Error()

		assertBrandedErrorMessage(t, msg, "scan_walk", "", "")
	})

	t.Run("branded error message with phase without cause", func(t *testing.T) {
		t.Parallel()

		err := &ScanError{ //nolint:exhaustruct
			Code:  CodeScanConfig,
			Phase: "configure",
		}

		msg := err.Error()

		assertBrandedErrorMessage(t, msg, "scan_config", "", "")
	})

	t.Run("branded error message without phase or cause", func(t *testing.T) {
		t.Parallel()

		err := &ScanError{ //nolint:exhaustruct
			Code: CodeScanWalk,
		}

		msg := err.Error()

		assertBrandedErrorMessage(t, msg, "scan_walk", "", "")
	})
}

func TestScanError_Unwrap(t *testing.T) {
	t.Parallel()

	err := &ScanError{
		Code:  CodeScanWalk,
		Phase: "walk",
		Err:   os.ErrPermission,
	}

	assertUnwrapSentinel(t, err)
}

func TestScanError_ErrorCode(t *testing.T) {
	t.Parallel()

	err := &ScanError{ //nolint:exhaustruct
		Code:  CodeScanConfig,
		Phase: "configure",
	}

	testErrorCodeReturnsCode(t, err, CodeScanConfig)
}

func TestScanProject_ReturnsBrandedScanError(t *testing.T) {
	t.Parallel()

	fsys := &errorFS{}

	_, err := ScanProject(fsys)
	if err == nil {
		t.Fatal("expected error from ScanProject with failing filesystem")
	}

	scanErr := assertErrorType[*ScanError](t, err)

	testErrorCodeReturnsCode(t, scanErr, CodeScanWalk)

	if !errors.Is(err, ErrScanWalk) {
		t.Error("errors.Is should match ErrScanWalk sentinel")
	}

	assertErrorHasBrandedPrefix(t, err)
}

// errorFS is a test fs.FS that always returns an error.
type errorFS struct{}

func (errorFS) Open(_ string) (fs.File, error) {
	return nil, fs.ErrNotExist
}
