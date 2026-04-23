package output

import "github.com/jiangliuhong/db-query-cli/internal/apperr"

const FormatVersion = "v1"

type Envelope struct {
	OK       bool           `json:"ok"`
	Data     any            `json:"data"`
	Meta     map[string]any `json:"meta"`
	Warnings []string       `json:"warnings"`
	Error    *ErrorPayload  `json:"error"`
}

type ErrorPayload struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]string `json:"details"`
}

func Success(data any, meta map[string]any, warnings []string) Envelope {
	return Envelope{
		OK:       true,
		Data:     data,
		Meta:     withFormatVersion(meta),
		Warnings: normalizeWarnings(warnings),
		Error:    nil,
	}
}

func Failure(err error, meta map[string]any, warnings []string) Envelope {
	appErr := apperr.FromError(err)
	return Envelope{
		OK:       false,
		Data:     nil,
		Meta:     withFormatVersion(meta),
		Warnings: normalizeWarnings(warnings),
		Error: &ErrorPayload{
			Code:    string(appErr.Code),
			Message: appErr.Message,
			Details: appErr.Details,
		},
	}
}

func withFormatVersion(meta map[string]any) map[string]any {
	out := map[string]any{"format_version": FormatVersion}
	for key, value := range meta {
		out[key] = value
	}
	return out
}

func normalizeWarnings(warnings []string) []string {
	if warnings == nil {
		return []string{}
	}
	return warnings
}
