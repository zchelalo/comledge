package response

import (
	"errors"
	"net/http"

	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

func WriteAppError(w http.ResponseWriter, err error, requestID string) {
	var appErr *apperror.Error
	if !errors.As(err, &appErr) {
		WriteError(
			w,
			http.StatusInternalServerError,
			APIError{Code: "internal_error", Message: "an internal error occurred"},
			requestID,
		)
		return
	}
	status := http.StatusInternalServerError
	switch appErr.Kind {
	case apperror.InvalidArgument:
		status = http.StatusBadRequest
	case apperror.NotFound:
		status = http.StatusNotFound
	case apperror.Forbidden:
		status = http.StatusForbidden
	case apperror.Conflict:
		status = http.StatusConflict
	case apperror.Unavailable:
		status = http.StatusServiceUnavailable
	}
	WriteError(w, status, APIError{Code: appErr.Code, Message: appErr.Message}, requestID)
}
