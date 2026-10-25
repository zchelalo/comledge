package domain

import "uuid"

type (
	ArticleID      struct{ value uuid.UUID }
	VersionID      struct{ value uuid.UUID }
	SectionID      struct{ value uuid.UUID }
	ArticleTypeID  struct{ value uuid.UUID }
	ArticleLevelID struct{ value uuid.UUID }
	PermissionID   struct{ value uuid.UUID }
	UserID         struct{ value uuid.UUID }
	RoleID         struct{ value uuid.UUID }
	ArticleFileID  struct{ value uuid.UUID }

	ArticleExternalLinkID struct{ value uuid.UUID }
)

func newID(value uuid.UUID, invalid error) (uuid.UUID, error) {
	if value == uuid.Nil() {
		return uuid.Nil(), invalid
	}
	return value, nil
}

func NewArticleID(value uuid.UUID) (ArticleID, error) {
	value, err := newID(value, ErrInvalidArticleID)
	return ArticleID{value}, err
}

func NewVersionID(value uuid.UUID) (VersionID, error) {
	value, err := newID(value, ErrInvalidVersionID)
	return VersionID{value}, err
}

func NewSectionID(value uuid.UUID) (SectionID, error) {
	value, err := newID(value, ErrInvalidSectionID)
	return SectionID{value}, err
}

func NewArticleTypeID(value uuid.UUID) (ArticleTypeID, error) {
	value, err := newID(value, ErrInvalidArticleTypeID)
	return ArticleTypeID{value}, err
}

func NewArticleLevelID(value uuid.UUID) (ArticleLevelID, error) {
	value, err := newID(value, ErrInvalidArticleLevelID)
	return ArticleLevelID{value}, err
}

func NewPermissionID(value uuid.UUID) (PermissionID, error) {
	value, err := newID(value, ErrInvalidPermissionID)
	return PermissionID{value}, err
}

func NewUserID(value uuid.UUID) (UserID, error) {
	value, err := newID(value, ErrInvalidUserID)
	return UserID{value}, err
}

func NewRoleID(value uuid.UUID) (RoleID, error) {
	value, err := newID(value, ErrInvalidRoleID)
	return RoleID{value}, err
}

func NewArticleFileID(value uuid.UUID) (ArticleFileID, error) {
	value, err := newID(value, ErrInvalidArticleFileID)
	return ArticleFileID{value}, err
}

func NewArticleExternalLinkID(value uuid.UUID) (ArticleExternalLinkID, error) {
	value, err := newID(value, ErrInvalidArticleExternalLinkID)
	return ArticleExternalLinkID{value}, err
}

func (id ArticleID) UUID() uuid.UUID             { return id.value }
func (id ArticleID) String() string              { return id.value.String() }
func (id VersionID) UUID() uuid.UUID             { return id.value }
func (id VersionID) String() string              { return id.value.String() }
func (id SectionID) UUID() uuid.UUID             { return id.value }
func (id SectionID) String() string              { return id.value.String() }
func (id ArticleTypeID) UUID() uuid.UUID         { return id.value }
func (id ArticleTypeID) String() string          { return id.value.String() }
func (id ArticleLevelID) UUID() uuid.UUID        { return id.value }
func (id ArticleLevelID) String() string         { return id.value.String() }
func (id PermissionID) UUID() uuid.UUID          { return id.value }
func (id PermissionID) String() string           { return id.value.String() }
func (id UserID) UUID() uuid.UUID                { return id.value }
func (id UserID) String() string                 { return id.value.String() }
func (id RoleID) UUID() uuid.UUID                { return id.value }
func (id RoleID) String() string                 { return id.value.String() }
func (id ArticleFileID) UUID() uuid.UUID         { return id.value }
func (id ArticleFileID) String() string          { return id.value.String() }
func (id ArticleExternalLinkID) UUID() uuid.UUID { return id.value }
func (id ArticleExternalLinkID) String() string  { return id.value.String() }
