package domain

import (
	"time"

	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

type ArticleFile struct {
	id              ArticleFileID
	articleID       ArticleID
	originalName    string
	storagePath     string
	mimeType        string
	sizeBytes       int64
	status          enums.ArticleFileStatus
	storageProvider string
	uploadedBy      UserID
	uploadedAt      *time.Time
	createdAt       time.Time
	updatedAt       time.Time
	deletedAt       *time.Time
	inlineImage     bool
	// storageDeleteAfter schedules the object deletion (or records the claim
	// deadline) performed by the cleanup worker. storageDeletedAt records a
	// completed object removal.
	storageDeleteAfter *time.Time
	storageDeletedAt   *time.Time
}

// StorageDeletionCandidate is a pending object deletion awaiting the cleanup
// worker.
type StorageDeletionCandidate struct {
	ID          ArticleFileID
	StoragePath string
	DeleteAfter time.Time
}

func NewArticleFile(
	id ArticleFileID,
	articleID ArticleID,
	originalName string,
	storagePath string,
	mimeType string,
	sizeBytes int64,
	provider string,
	uploadedBy UserID,
	inlineImage bool,
	now time.Time,
) ArticleFile {
	return ArticleFile{
		id:              id,
		articleID:       articleID,
		originalName:    originalName,
		storagePath:     storagePath,
		mimeType:        mimeType,
		sizeBytes:       sizeBytes,
		status:          enums.ArticleFileStatusUploading,
		storageProvider: provider,
		uploadedBy:      uploadedBy,
		inlineImage:     inlineImage,
		createdAt:       now,
		updatedAt:       now,
	}
}

func RehydrateArticleFile(
	id ArticleFileID,
	articleID ArticleID,
	originalName string,
	storagePath string,
	mimeType string,
	sizeBytes int64,
	status enums.ArticleFileStatus,
	provider string,
	uploadedBy UserID,
	uploadedAt *time.Time,
	createdAt time.Time,
	updatedAt time.Time,
	deletedAt *time.Time,
	inlineImage bool,
	storageDeleteAfter *time.Time,
	storageDeletedAt *time.Time,
) ArticleFile {
	return ArticleFile{
		id:              id,
		articleID:       articleID,
		originalName:    originalName,
		storagePath:     storagePath,
		mimeType:        mimeType,
		sizeBytes:       sizeBytes,
		status:          status,
		storageProvider: provider,
		uploadedBy:      uploadedBy,
		uploadedAt:      uploadedAt,
		createdAt:       createdAt,
		updatedAt:       updatedAt,
		deletedAt:       deletedAt,
		inlineImage:     inlineImage,

		storageDeleteAfter: storageDeleteAfter,
		storageDeletedAt:   storageDeletedAt,
	}
}

func (file ArticleFile) ID() ArticleFileID { return file.id }

func (file ArticleFile) ArticleID() ArticleID { return file.articleID }

func (file ArticleFile) OriginalName() string { return file.originalName }

func (file ArticleFile) StoragePath() string { return file.storagePath }

func (file ArticleFile) MimeType() string { return file.mimeType }

func (file ArticleFile) SizeBytes() int64 { return file.sizeBytes }

func (file ArticleFile) Status() enums.ArticleFileStatus { return file.status }

func (file ArticleFile) StorageProvider() string { return file.storageProvider }

func (file ArticleFile) UploadedBy() UserID { return file.uploadedBy }

func (file ArticleFile) UploadedAt() *time.Time { return file.uploadedAt }

func (file ArticleFile) CreatedAt() time.Time { return file.createdAt }

func (file ArticleFile) UpdatedAt() time.Time { return file.updatedAt }

func (file ArticleFile) DeletedAt() *time.Time { return file.deletedAt }

// InlineImage reports whether the file was uploaded for insertion into article
// content rather than as a normal attachment.
func (file ArticleFile) InlineImage() bool { return file.inlineImage }

func (file *ArticleFile) SetSizeBytes(sizeBytes int64) bool {
	if sizeBytes <= 0 || file.sizeBytes == sizeBytes {
		return false
	}
	file.sizeBytes = sizeBytes
	return true
}

func (file *ArticleFile) MarkAvailable(now time.Time) bool {
	if file.status != enums.ArticleFileStatusUploading {
		return false
	}
	file.status, file.uploadedAt, file.updatedAt = enums.ArticleFileStatusAvailable, &now, now
	return true
}

func (file *ArticleFile) MarkError(now time.Time) bool {
	if file.status == enums.ArticleFileStatusError {
		return false
	}
	file.status, file.updatedAt = enums.ArticleFileStatusError, now
	return true
}

// MarkCleanupRetried records a failed cleanup attempt so an errored file is not
// selected again until the retry cooldown elapses.
func (file *ArticleFile) MarkCleanupRetried(now time.Time) bool {
	if file.status != enums.ArticleFileStatusError {
		return false
	}
	file.updatedAt = now
	return true
}

func (file *ArticleFile) SoftDelete(now time.Time) bool {
	if file.status == enums.ArticleFileStatusDeleted || file.deletedAt != nil {
		return false
	}
	file.status, file.deletedAt, file.updatedAt = enums.ArticleFileStatusDeleted, &now, now
	return true
}

func (file ArticleFile) StorageDeleteAfter() *time.Time { return file.storageDeleteAfter }

func (file ArticleFile) StorageDeletedAt() *time.Time { return file.storageDeletedAt }

// ScheduleStorageDeletion queues the object removal of an already soft-deleted
// file. The object is deleted only after deleteAfter so a signed upload URL that
// was already issued cannot recreate the object after the removal.
func (file *ArticleFile) ScheduleStorageDeletion(deleteAfter, now time.Time) bool {
	if file.deletedAt == nil || file.storageDeleteAfter != nil || file.storageDeletedAt != nil {
		return false
	}
	at := deleteAfter.UTC()
	file.storageDeleteAfter, file.updatedAt = &at, now
	return true
}
