package apperr

import "fmt"

type Code string

const (
	CodeGenericError Code = "GENERIC_ERROR"
	CodeUsageError   Code = "USAGE_ERROR"
	CodeConfigError  Code = "CONFIG_ERROR"
	CodeSourceError  Code = "SOURCE_ERROR"
	CodeSecretError  Code = "SECRET_ERROR"
	CodeOutputError  Code = "OUTPUT_ERROR"

	CodeConfigNotFound Code = "CONFIG_NOT_FOUND"
	CodeSourceNotFound Code = "SOURCE_NOT_FOUND"
	CodeSecretMissing  Code = "SECRET_MISSING"
)

const (
	ExitSuccess = 0
	ExitGeneric = 1
	ExitUsage   = 2
	ExitConfig  = 3
	ExitSource  = 4
	ExitSecret  = 5
	ExitOutput  = 6
)

type AppError struct {
	Code     Code
	Message  string
	Details  map[string]string
	ExitCode int
}

func (e *AppError) Error() string {
	if e == nil {
		return ""
	}
	if e.Message == "" {
		return string(e.Code)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func New(code Code, message string, exitCode int, details map[string]string) *AppError {
	if details == nil {
		details = map[string]string{}
	}
	return &AppError{
		Code:     code,
		Message:  message,
		Details:  details,
		ExitCode: exitCode,
	}
}

func Generic(message string) *AppError {
	return New(CodeGenericError, message, ExitGeneric, nil)
}

func Usage(message string) *AppError {
	return New(CodeUsageError, message, ExitUsage, nil)
}

func Config(code Code, message string, details map[string]string) *AppError {
	return New(code, message, ExitConfig, details)
}

func Source(code Code, message string, details map[string]string) *AppError {
	return New(code, message, ExitSource, details)
}

func Secret(code Code, message string, details map[string]string) *AppError {
	return New(code, message, ExitSecret, details)
}

func Output(message string) *AppError {
	return New(CodeOutputError, message, ExitOutput, nil)
}

func FromError(err error) *AppError {
	if err == nil {
		return nil
	}
	if app, ok := err.(*AppError); ok {
		return app
	}
	return Generic(err.Error())
}

func ExitCodeFor(err error) int {
	if err == nil {
		return ExitSuccess
	}
	return FromError(err).ExitCode
}
