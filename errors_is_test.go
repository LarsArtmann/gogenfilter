package gogenfilter

import (
	"errors"
	"testing"
)

func testCrossTypeMismatch(
	t *testing.T,
	errType string,
	code ErrorCode,
	sentinelName string,
	sentinel error,
) {
	t.Helper()

	var err error

	switch errType {
	case "ProjectRoot":
		err = &ProjectRootError{ //nolint:exhaustruct // testing Is() across types, Code is the only field that matters
			Code: code,
		}
	case "SQLCConfig":
		err = &SQLCConfigError{ //nolint:exhaustruct // testing Is() across types, Code is the only field that matters
			Code: code,
		}
	default:
		t.Fatalf("unknown error type: %s", errType)
	}

	if errors.Is(err, sentinel) {
		t.Errorf(
			"errors.Is should not match across different error types: %s vs %s",
			errType, sentinelName,
		)
	}
}

func TestFilterConfigErrorIs_CrossType(t *testing.T) {
	t.Parallel()

	err := &FilterConfigError{ //nolint:exhaustruct // cross-type Is() test, only Code matters
		Code: CodeInvalidFilterOption,
	}

	target := &ProjectRootError{ //nolint:exhaustruct // cross-type Is() test, only Code matters
		Code: CodeProjectRootNotFound,
	}

	if errors.Is(err, target) {
		t.Error(
			"errors.Is should not match across different error types (FilterConfigError vs ProjectRootError)",
		)
	}
}

func TestFilterConfigErrorIs_NilTarget(t *testing.T) {
	t.Parallel()

	err := &FilterConfigError{ //nolint:exhaustruct // nil target test
		Code: CodeInvalidFilterOption,
	}

	if errors.Is(err, nil) {
		t.Error("errors.Is should not match nil target")
	}
}

func TestFilterConfigErrorIs_Sentinel(t *testing.T) {
	t.Parallel()

	err := &FilterConfigError{ //nolint:exhaustruct // sentinel matching test
		Code: CodeInvalidFilterOption,
	}

	if !errors.Is(err, ErrInvalidFilterOption) {
		t.Error("errors.Is should match sentinel with same code")
	}
}

func TestFilterConfigErrorIs_WrongSentinel(t *testing.T) {
	t.Parallel()

	err := &FilterConfigError{ //nolint:exhaustruct // wrong sentinel test
		Code: CodeInvalidFilterOption,
	}

	if errors.Is(err, ErrSQLCConfigRead) {
		t.Error("errors.Is should not match sentinel with different type")
	}
}

func TestFileReadErrorIs_Sentinel(t *testing.T) {
	t.Parallel()

	err := &FileReadError{ //nolint:exhaustruct
		Code: CodeFileRead,
		Path: dbModelsGo,
	}

	if !errors.Is(err, ErrFileRead) {
		t.Error("errors.Is should match sentinel with same code")
	}
}

func TestFileReadErrorIs_WrongSentinel(t *testing.T) {
	t.Parallel()

	err := &FileReadError{ //nolint:exhaustruct
		Code: CodeFileRead,
		Path: dbModelsGo,
	}

	if errors.Is(err, ErrInvalidFilterOption) {
		t.Error("errors.Is should not match sentinel with different type")
	}
}

func TestFileReadErrorIs_CrossType(t *testing.T) {
	t.Parallel()

	err := &FileReadError{ //nolint:exhaustruct
		Code: CodeFileRead,
		Path: dbModelsGo,
	}

	target := &ProjectRootError{ //nolint:exhaustruct
		Code: CodeProjectRootNotFound,
	}

	if errors.Is(err, target) {
		t.Error("errors.Is should not match across different error types")
	}
}

func TestScanErrorIs_Sentinel(t *testing.T) {
	t.Parallel()

	err := &ScanError{ //nolint:exhaustruct
		Code:  CodeScanWalk,
		Phase: "walk",
	}

	if !errors.Is(err, ErrScanWalk) {
		t.Error("errors.Is should match sentinel with same code")
	}
}

func TestScanErrorIs_WrongSentinel(t *testing.T) {
	t.Parallel()

	err := &ScanError{ //nolint:exhaustruct
		Code: CodeScanWalk,
	}

	if errors.Is(err, ErrScanConfig) {
		t.Error("errors.Is should not match sentinel with different code")
	}
}

func TestScanErrorIs_CrossType(t *testing.T) {
	t.Parallel()

	err := &ScanError{ //nolint:exhaustruct
		Code: CodeScanWalk,
	}

	target := &FileReadError{ //nolint:exhaustruct
		Code: CodeFileRead,
	}

	if errors.Is(err, target) {
		t.Error("errors.Is should not match across different error types")
	}
}
