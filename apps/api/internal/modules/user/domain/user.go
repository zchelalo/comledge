package domain

import "time"

type User struct {
	id        UserID
	email     Email
	createdAt time.Time
	updatedAt time.Time
	deletedAt *time.Time
}

func NewUser(id UserID, email Email, now time.Time) User {
	return User{id: id, email: email, createdAt: now, updatedAt: now}
}

func RehydrateUser(id UserID, email Email, createdAt, updatedAt time.Time, deletedAt *time.Time) User {
	return User{id: id, email: email, createdAt: createdAt, updatedAt: updatedAt, deletedAt: deletedAt}
}

func (user User) ID() UserID            { return user.id }
func (user User) Email() Email          { return user.email }
func (user User) CreatedAt() time.Time  { return user.createdAt }
func (user User) UpdatedAt() time.Time  { return user.updatedAt }
func (user User) DeletedAt() *time.Time { return user.deletedAt }
func (user User) IsDeleted() bool       { return user.deletedAt != nil }

func (user *User) ChangeEmail(email Email, now time.Time) {
	user.email = email
	user.updatedAt = now
}

func (user *User) SoftDelete(now time.Time) {
	user.deletedAt = &now
	user.updatedAt = now
}
