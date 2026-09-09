package ports

import "github.com/zchelalo/comledge/apps/api/pkg/apperror"

var (
	ErrArticleNotFound      = apperror.New(apperror.NotFound, "article_not_found", "article not found")
	ErrVersionNotFound      = apperror.New(apperror.NotFound, "version_not_found", "article version not found")
	ErrSectionNotFound      = apperror.New(apperror.NotFound, "section_not_found", "section not found")
	ErrArticleTypeNotFound  = apperror.New(apperror.NotFound, "article_type_not_found", "article type not found")
	ErrArticleLevelNotFound = apperror.New(apperror.NotFound, "article_level_not_found", "article level not found")
)
