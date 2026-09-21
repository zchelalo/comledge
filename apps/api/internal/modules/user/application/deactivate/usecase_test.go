package deactivate

import (
	"context"
	"testing"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
)

func TestExecuteRejectsSelfDeactivation(t *testing.T) {
	userID := uuid.NewV7()
	useCase := &UseCase{}

	err := useCase.Execute(
		context.Background(),
		Command{ActorID: userID, UserID: userID},
	)
	if err != ports.ErrCannotDeactivateSelf {
		t.Fatalf("Execute() error = %v, want %v", err, ports.ErrCannotDeactivateSelf)
	}
}
