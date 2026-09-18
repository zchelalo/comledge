package v1

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

func TestWriteACLGroupsGrantsByPrincipal(t *testing.T) {
	userID, roleID := uuid.NewV7(), uuid.NewV7()
	now := time.Now().UTC()
	users := []ports.ACLGrant{
		{
			PrincipalID:   userID,
			PermissionID:  uuid.NewV7(),
			PermissionKey: "article.view",
			Effect:        enums.PermissionEffectAllow,
			CreatedAt:     now,
			UpdatedAt:     now,
		},
		{
			PrincipalID:   userID,
			PermissionID:  uuid.NewV7(),
			PermissionKey: "article.edit",
			Effect:        enums.PermissionEffectDeny,
			CreatedAt:     now,
			UpdatedAt:     now,
		},
	}
	roles := []ports.ACLGrant{
		{
			PrincipalID:   roleID,
			PermissionID:  uuid.NewV7(),
			PermissionKey: "article.view",
			Effect:        enums.PermissionEffectAllow,
			CreatedAt:     now,
			UpdatedAt:     now,
		},
	}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("GET", "/", nil)

	writeACL(recorder, request, users, roles)

	var body struct {
		Data struct {
			Users []userACLResponse `json:"users"`
			Roles []roleACLResponse `json:"roles"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Data.Users) != 1 || len(body.Data.Users[0].Grants) != 2 {
		t.Fatalf("users = %#v", body.Data.Users)
	}
	if len(body.Data.Roles) != 1 || len(body.Data.Roles[0].Grants) != 1 {
		t.Fatalf("roles = %#v", body.Data.Roles)
	}
}
