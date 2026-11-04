package ports

import "github.com/zchelalo/comledge/apps/api/pkg/apperror"

var (
	ErrArticleNotFound             = apperror.New(apperror.NotFound, "article_not_found", "article not found")
	ErrVersionNotFound             = apperror.New(apperror.NotFound, "version_not_found", "article version not found")
	ErrSectionNotFound             = apperror.New(apperror.NotFound, "section_not_found", "section not found")
	ErrArticleTypeNotFound         = apperror.New(apperror.NotFound, "article_type_not_found", "article type not found")
	ErrArticleLevelNotFound        = apperror.New(apperror.NotFound, "article_level_not_found", "article level not found")
	ErrPermissionNotFound          = apperror.New(apperror.NotFound, "permission_not_found", "permission not found")
	ErrUserNotFound                = apperror.New(apperror.NotFound, "user_not_found", "user not found")
	ErrRoleNotFound                = apperror.New(apperror.NotFound, "role_not_found", "role not found")
	ErrArticleFileNotFound         = apperror.New(apperror.NotFound, "article_file_not_found", "article file not found")
	ErrArticleExternalLinkNotFound = apperror.New(
		apperror.NotFound,
		"article_external_link_not_found",
		"article external link not found",
	)
	ErrArticleFileNotReady = apperror.New(apperror.Conflict, "article_file_not_ready", "article file is not available")
	ErrSlugTaken           = apperror.New(apperror.Conflict, "slug_conflict", "that slug is already in use")
	ErrSectionCycle        = apperror.New(
		apperror.InvalidArgument,
		"section_cycle",
		"section hierarchy cannot contain cycles",
	)
	ErrSectionSelfParent = apperror.New(
		apperror.InvalidArgument,
		"section_self_parent",
		"a section cannot be its own parent",
	)
)
