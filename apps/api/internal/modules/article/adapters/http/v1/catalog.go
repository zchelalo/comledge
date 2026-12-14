package v1

type typeBody struct {
	Key                       string `json:"key"`
	Name                      string `json:"name"`
	Description               string `json:"description"`
	OwnerCanEdit              bool   `json:"owner_can_edit"`
	OwnerCanManagePermissions bool   `json:"owner_can_manage_permissions"`
	RequiresPublication       bool   `json:"requires_publication"`
}

type levelBody struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Description string `json:"description"`
	SortOrder   int    `json:"sort_order"`
}
