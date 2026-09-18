package domain

import "time"

type Contributor struct {
	userID             UserID
	firstContributedAt time.Time
	lastContributedAt  time.Time
}

func NewContributor(userID UserID, firstContributedAt, lastContributedAt time.Time) Contributor {
	return Contributor{
		userID:             userID,
		firstContributedAt: firstContributedAt,
		lastContributedAt:  lastContributedAt,
	}
}

func (contributor Contributor) UserID() UserID { return contributor.userID }

func (contributor Contributor) FirstContributedAt() time.Time { return contributor.firstContributedAt }

func (contributor Contributor) LastContributedAt() time.Time { return contributor.lastContributedAt }
