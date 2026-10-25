package domain

import "errors"

var (
	ErrInvalidArticleID             = errors.New("invalid article id")
	ErrInvalidVersionID             = errors.New("invalid version id")
	ErrInvalidSectionID             = errors.New("invalid section id")
	ErrInvalidArticleTypeID         = errors.New("invalid article type id")
	ErrInvalidArticleLevelID        = errors.New("invalid article level id")
	ErrInvalidCatalogKey            = errors.New("invalid catalog key")
	ErrInvalidCatalogName           = errors.New("invalid catalog name")
	ErrInvalidPermissionID          = errors.New("invalid permission id")
	ErrInvalidUserID                = errors.New("invalid user id")
	ErrInvalidRoleID                = errors.New("invalid role id")
	ErrInvalidSlug                  = errors.New("invalid slug")
	ErrInvalidTitle                 = errors.New("invalid title")
	ErrInvalidArticleStatus         = errors.New("invalid article version status")
	ErrInvalidPermissionEffect      = errors.New("invalid permission effect")
	ErrInvalidVersionNumber         = errors.New("invalid version number")
	ErrInvalidArticleFileID         = errors.New("invalid article file id")
	ErrInvalidArticleExternalLinkID = errors.New("invalid article external link id")
	ErrVersionNotPublishable        = errors.New("version is not publishable")
	ErrVersionConflict              = errors.New("article version changed since it was loaded")
	ErrArticleArchived              = errors.New("article is archived")
)
