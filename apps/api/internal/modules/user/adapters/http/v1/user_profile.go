package v1

import (
	"net/http"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/get"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/listselfcapabilities"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/update"
	"github.com/zchelalo/comledge/apps/api/pkg/response"
)

func (handler *Handler) GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	result, err := handler.getUserUC.Execute(
		r.Context(),
		get.Command{ActorID: actorID, UserID: actorID},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	response.WriteJSON(
		w,
		http.StatusOK,
		map[string]any{"user": toUser(result)},
		nil,
		middleware.RequestIDFrom(r.Context()),
	)
}

func (handler *Handler) ListCurrentUserCapabilities(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	capabilities, err := handler.listSelfCapabilitiesUC.Execute(
		r.Context(),
		listselfcapabilities.Command{ActorID: actorID},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	response.WriteJSON(
		w,
		http.StatusOK,
		map[string]any{"capabilities": capabilities},
		nil,
		middleware.RequestIDFrom(r.Context()),
	)
}

type updateUserBody struct {
	Email          *string `json:"email"`
	FirstName      string  `json:"first_name"`
	SecondName     string  `json:"second_name"`
	FirstLastName  string  `json:"first_last_name"`
	SecondLastName string  `json:"second_last_name"`
}

func (handler *Handler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	userID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var body updateUserBody
	if !decode(w, r, &body) {
		return
	}
	err := handler.updateUserUC.Execute(
		r.Context(),
		updateUserCommand(actorID, userID, body),
	)
	writeNoContent(w, r, err)
}

func (handler *Handler) UpdateCurrentUser(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	var body updateUserBody
	if !decode(w, r, &body) {
		return
	}
	err := handler.updateUserUC.Execute(
		r.Context(),
		updateUserCommand(actorID, actorID, body),
	)
	writeNoContent(w, r, err)
}

func updateUserCommand(actorID, userID uuid.UUID, body updateUserBody) update.Command {
	return update.Command{
		ActorID:        actorID,
		UserID:         userID,
		Email:          body.Email,
		FirstName:      body.FirstName,
		SecondName:     body.SecondName,
		FirstLastName:  body.FirstLastName,
		SecondLastName: body.SecondLastName,
	}
}
