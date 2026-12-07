package gogenfilter

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
)

func assertBrandedErrorMessage(t *testing.T, msg, errorCode, path, message string) {
	t.Helper()

	if !strings.HasPrefix(msg, "[gogenfilter:") {
		t.Errorf("Error() missing branded prefix: %q", msg)
	}

	if !strings.Contains(msg, errorCode) {
		t.Errorf("Error() missing error code: %q", msg)
	}

	if path != "" && !strings.Contains(msg, path) {
		t.Errorf("Error() missing path: %q", msg)
	}

	if message != "" && !strings.Contains(msg, message) {
		t.Errorf("Error() missing message: %q", msg)
	}
}

func assertErrorType[T error](t *testing.T, err error) T {
	t.Helper()

	result, ok := errors.AsType[T](err)
	if !ok {
		t.Fatalf("errors.AsType failed to extract %T", result)
	}

	return result
}

func testErrorCodeReturnsCode[T ErrorCoder](t *testing.T, err T, expectedCode ErrorCode) {
	t.Helper()

	if err.ErrorCode() != expectedCode {
		t.Errorf("ErrorCode() = %q, want %q", err.ErrorCode(), expectedCode)
	}
}

func sqlcConfigUnwrapTestSetup() (*SQLCConfigError, *SQLCConfigError) {
	innerErr := newSQLCConfigError(
		CodeSQLCConfigParse,
		"sqlc.yaml",
		"parse",
		"invalid YAML",
		os.ErrInvalid,
	)

	collectErr := newSQLCConfigError(
		CodeSQLCConfigCollect,
		"",
		"collect",
		"collecting output dirs",
		innerErr,
	)

	return innerErr, collectErr
}

func newSQLCConfigErrorParse(configPath, msg string) *SQLCConfigError {
	return newSQLCConfigError(
		CodeSQLCConfigParse,
		configPath,
		"parse",
		msg,
		os.ErrInvalid,
	)
}

func newSQLCConfigErrorRead(configPath, msg string) *SQLCConfigError {
	return newSQLCConfigError(
		CodeSQLCConfigRead,
		configPath,
		"read",
		msg,
		os.ErrPermission,
	)
}

func TestErrorCode(t *testing.T) {
	t.Parallel()

	t.Run("string representation", func(t *testing.T) {
		t.Parallel()

		cases := []struct {
			code     ErrorCode
			expected string
		}{
			{CodeProjectRootNotFound, "project_root_not_found"},
			{CodeProjectRootInvalidPath, "project_root_invalid_path"},
			{CodeInvalidFilterOption, "invalid_filter_option"},
			{CodeFileRead, "file_read"},
			{CodeSQLCConfigRead, "sqlc_config_read"},
			{CodeSQLCConfigParse, "sqlc_config_parse"},
			{CodeSQLCConfigWalk, "sqlc_config_walk"},
			{CodeSQLCConfigCollect, "sqlc_config_collect"},
			{CodeSQLCConfigFind, "sqlc_config_find"},
			{CodeScanConfig, "scan_config"},
			{CodeScanWalk, "scan_walk"},
		}

		for _, testCase := range cases {
			t.Run(testCase.expected, func(t *testing.T) {
				t.Parallel()

				if testCase.code.String() != testCase.expected {
					t.Errorf(
						"ErrorCode(%q).String() = %q, want %q",
						testCase.code,
						testCase.code.String(),
						testCase.expected,
					)
				}
			})
		}
	})
}

func TestProjectRootErrorMessaging(t *testing.T) {
	t.Parallel()

	t.Run("branded error message with cause", func(t *testing.T) {
		t.Parallel()

		err := &ProjectRootError{
			Code:      CodeProjectRootInvalidPath,
			StartPath: testSomePath,
			Markers:   []string{testMarkerGoMod},
			Err:       fmt.Errorf("inner error: %w", os.ErrInvalid),
		}

		msg := err.Error()

		assertBrandedErrorMessage(t, msg, "project_root_invalid_path", "/some/path", "")
	})

	t.Run("branded error message without cause", func(t *testing.T) {
		t.Parallel()

		err := &ProjectRootError{
			Code:      CodeProjectRootNotFound,
			StartPath: testSomePath,
			Markers:   []string{testMarkerGoMod, "go.sum"},
			Err:       nil,
		}

		msg := err.Error()

		assertErrorHasBrandedPrefix(t, err)

		if !strings.Contains(msg, "go.mod, go.sum") {
			t.Errorf("Error() missing markers: %q", msg)
		}
	})
}

func TestSQLCConfigErrorMessaging(t *testing.T) {
	t.Parallel()

	t.Run("branded error message with config path", func(t *testing.T) {
		t.Parallel()

		err := newSQLCConfigErrorRead("/path/to/sqlc.yaml", "reading sqlc config")

		msg := err.Error()

		assertBrandedErrorMessage(
			t,
			msg,
			"sqlc_config_read",
			"/path/to/sqlc.yaml",
			"reading sqlc config",
		)
	})

	t.Run("branded error message without config path", func(t *testing.T) {
		t.Parallel()

		err := newSQLCConfigError(
			CodeSQLCConfigFind,
			"",
			"find",
			"finding sqlc configs",
			os.ErrNotExist,
		)

		msg := err.Error()

		assertBrandedErrorMessage(t, msg, "sqlc_config_find", "", "finding sqlc configs")
	})
}

func TestTryAddSQLCConfig(t *testing.T) {
	t.Parallel()

	t.Run("adds existing config", func(t *testing.T) {
		t.Parallel()

		tmpDir := t.TempDir()
		writeSQLCConfigFile(t, tmpDir, "sqlc.yaml")

		configs := make(map[string]string)
		tryAddSQLCConfig(tmpDir, "sqlc.yaml", configs)

		assertEqual(t, "len(configs)", len(configs), 1)
	})

	t.Run("skips non-existent config", func(t *testing.T) {
		t.Parallel()

		tmpDir := t.TempDir()
		configs := make(map[string]string)
		tryAddSQLCConfig(tmpDir, "sqlc.yaml", configs)

		assertEqual(t, "len(configs)", len(configs), 0)
	})
}

func TestProjectRootError_Unwrap(t *testing.T) {
	t.Parallel()

	innerErr := fmt.Errorf("inner: %w", os.ErrPermission)
	err := &ProjectRootError{
		Code:      CodeProjectRootInvalidPath,
		StartPath: "/bad/path",
		Markers:   []string{testMarkerGoMod},
		Err:       innerErr,
	}

	assertUnwrapSentinel(t, err)
}

func TestFilterConfigError_Unwrap(t *testing.T) {
	t.Parallel()

	err := &FilterConfigError{
		Code:   CodeInvalidFilterOption,
		Option: FilterSQLC,
		Err:    os.ErrPermission,
	}

	assertUnwrapSentinel(t, err)
}

func TestSQLCConfigError_Unwrap(t *testing.T) {
	t.Parallel()

	err := &SQLCConfigError{
		Code:       CodeSQLCConfigParse,
		ConfigPath: testFileSQLCConfig,
		Operation:  OpSQLCParse,
		Message:    "bad yaml",
		Err:        os.ErrPermission,
	}

	assertUnwrapSentinel(t, err)
}

func TestFilterConfigErrorMessaging_EmptyOption(t *testing.T) {
	t.Parallel()

	t.Run("with cause and no option", func(t *testing.T) {
		t.Parallel()

		err := &FilterConfigError{ //nolint:exhaustruct
			Code: CodeInvalidFilterOption,
			Err:  errors.New("multiple config errors"), //nolint:err113
		}

		msg := err.Error()

		assertBrandedErrorMessage(
			t,
			msg,
			"invalid_filter_option",
			"",
			"invalid filter configuration",
		)
	})

	t.Run("without cause or option", func(t *testing.T) {
		t.Parallel()

		err := &FilterConfigError{ //nolint:exhaustruct
			Code: CodeInvalidFilterOption,
		}

		msg := err.Error()

		assertBrandedErrorMessage(
			t,
			msg,
			"invalid_filter_option",
			"",
			"invalid filter configuration",
		)
	})
}

func TestNewFilterBrandsJoinedErrors(t *testing.T) {
	t.Parallel()

	t.Run("multiple failing configs return branded FilterConfigError", func(t *testing.T) {
		t.Parallel()

		errCfg1 := func(_ *Filter) error {
			return &FilterConfigError{ //nolint:exhaustruct
				Code: CodeInvalidFilterOption, Option: FilterOption("bad1"),
			}
		}
		errCfg2 := func(_ *Filter) error {
			return &FilterConfigError{ //nolint:exhaustruct
				Code: CodeInvalidFilterOption, Option: FilterOption("bad2"),
			}
		}

		_, err := NewFilter(errCfg1, errCfg2)
		if err == nil {
			t.Fatal("expected error for failing configs")
		}

		assertErrorHasBrandedPrefix(t, err)

		if !errors.Is(err, ErrInvalidFilterOption) {
			t.Error("errors.Is should match ErrInvalidFilterOption through branded wrapper")
		}

		configErr := assertErrorType[*FilterConfigError](t, err)

		testErrorCodeReturnsCode(t, configErr, CodeInvalidFilterOption)
	})

	t.Run("single failing config returns branded FilterConfigError", func(t *testing.T) {
		t.Parallel()

		errCfg := func(_ *Filter) error {
			return &FilterConfigError{ //nolint:exhaustruct
				Code: CodeInvalidFilterOption, Option: FilterOption("terrible"),
			}
		}

		_, err := NewFilter(errCfg)
		if err == nil {
			t.Fatal("expected error for failing config")
		}

		configErr := assertErrorType[*FilterConfigError](t, err)

		testErrorCodeReturnsCode(t, configErr, CodeInvalidFilterOption)
	})
}
