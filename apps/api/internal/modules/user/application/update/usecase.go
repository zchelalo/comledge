package update

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

var (
	ErrInvalidProfileName = apperror.New(
		apperror.InvalidArgument,
		"invalid_profile_name",
		"first_name and first_last_name are required and name parts must be valid",
	)
	ErrEmailRequired = apperror.New(
		apperror.InvalidArgument,
		"email_required",
		"email is required when updating another user",
	)
)

type UseCase struct {
	users        ports.UserStore
	authorizer   *authorize.Checker
	audit        ports.AuditAppender
	transactions tx.Manager
	clock        clock.Clock
}

func New(
	users ports.UserStore,
	authorizer *authorize.Checker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		users:        users,
		authorizer:   authorizer,
		audit:        audit,
		transactions: transactions,
		clock:        clock,
	}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) error {
	log := middleware.LoggerFrom(ctx)
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return err
	}
	target, err := domain.NewUserID(cmd.UserID)
	if err != nil {
		return err
	}
	name, err := domain.NewPersonName(
		cmd.FirstName,
		cmd.SecondName,
		cmd.FirstLastName,
		cmd.SecondLastName,
	)
	if err != nil || !name.HasName() {
		return ErrInvalidProfileName.Because(err)
	}
	var email *domain.Email
	if cmd.Email != nil {
		parsed, parseErr := domain.NewEmail(*cmd.Email)
		if parseErr != nil {
			return apperror.New(
				apperror.InvalidArgument,
				"invalid_user_email",
				"email is invalid",
			).Because(parseErr)
		}
		email = &parsed
	}
	self := actor == target
	if !self {
		if email == nil {
			return ErrEmailRequired
		}
		if err = uc.authorizer.Check(ctx, actor, permissions.UserManage); err != nil {
			return err
		}
	}
	now := uc.clock.Now()
	mutated := false

	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		var user domain.User
		if self {
			// ByIDForUpdate excludes soft-deleted accounts, so a deactivated
			// actor cannot keep editing a profile with a still-valid access token.
			user, err = uc.users.ByIDForUpdate(ctx, target)
		} else {
			user, err = uc.users.ByIDForUpdateIncludingDeleted(ctx, target)
		}
		if err != nil {
			return err
		}
		if self {
			// The email gate uses the locked row so a concurrent email change
			// cannot be bypassed by a stale pre-transaction read.
			if email != nil && user.Email() != *email {
				if err = uc.authorizer.Check(ctx, actor, permissions.UserManage); err != nil {
					if errors.Is(err, authorize.ErrForbidden) {
						return authorize.ErrForbidden
					}
					return err
				}
			}
		}
		before, err := json.Marshal(profileSnapshot(user))
		if err != nil {
			return err
		}
		changed := !user.Name().Equal(name)
		if email != nil && user.Email() != *email {
			existing, loadErr := uc.users.ByEmailIncludingDeleted(ctx, *email)
			if loadErr == nil && existing.ID() != target {
				if existing.IsDeleted() {
					return ports.ErrEmailBelongsToDeactivatedUser
				}
				return ports.ErrEmailTaken
			}
			if loadErr != nil && !errors.Is(loadErr, ports.ErrUserNotFound) {
				return loadErr
			}
			user.ChangeEmail(*email, now)
			changed = true
		}
		if !user.Name().Equal(name) {
			user.ChangeName(name, now)
		}
		if !changed {
			return nil
		}
		if err := uc.users.Update(ctx, user); err != nil {
			return err
		}
		mutated = true
		after, err := json.Marshal(profileSnapshot(user))
		if err != nil {
			return err
		}
		metadata, err := json.Marshal(map[string]json.RawMessage{"before": before, "after": after})
		if err != nil {
			return err
		}
		id := target.UUID()
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor.UUID(),
			Action:     "user.updated",
			EntityType: "user",
			EntityID:   &id,
			Metadata:   metadata,
			CreatedAt:  now,
		})
	})
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to update user",
			zap.String("stage", "update_user"),
			zap.String("user_id", target.String()),
		)
		return err
	}
	if !mutated {
		log.Debug(
			"user update was a no-op",
			zap.String("stage", "update_user_noop"),
			zap.String("user_id", target.String()),
		)
		return nil
	}
	log.Info(
		"user updated",
		zap.String("stage", "update_user_complete"),
		zap.String("actor_id", actor.String()),
		zap.String("user_id", target.String()),
	)
	return nil
}

func profileSnapshot(user domain.User) map[string]string {
	return map[string]string{
		"email":            user.Email().String(),
		"first_name":       user.Name().FirstName(),
		"second_name":      user.Name().SecondName(),
		"first_last_name":  user.Name().FirstLastName(),
		"second_last_name": user.Name().SecondLastName(),
	}
}
