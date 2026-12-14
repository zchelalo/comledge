package middleware

import (
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"go.uber.org/zap"
)

// LogFailure reports an application failure with one message and field set:
// expected conditions (invalid input, denial, not found, conflict) are warnings,
// while unexpected port, transaction, and infrastructure failures are errors.
func LogFailure(log *zap.Logger, err error, message string, fields ...zap.Field) {
	fields = append(fields, zap.Error(err))
	if apperror.IsExpected(err) {
		log.Warn(message, fields...)
		return
	}
	log.Error(message, fields...)
}
