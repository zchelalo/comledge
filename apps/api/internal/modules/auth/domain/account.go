package domain

import "time"

type Account struct {
	id                AccountID
	email             Email
	passwordHash      PasswordHash
	credentialVersion int64
	createdAt         time.Time
	updatedAt         time.Time
	deletedAt         *time.Time
}

func NewAccount(id AccountID, email Email, passwordHash PasswordHash, now time.Time) Account {
	return Account{id: id, email: email, passwordHash: passwordHash, createdAt: now, updatedAt: now}
}

func RehydrateAccount(
	id AccountID,
	email Email,
	passwordHash PasswordHash,
	credentialVersion int64,
	createdAt, updatedAt time.Time,
	deletedAt *time.Time,
) Account {
	return Account{
		id:                id,
		email:             email,
		passwordHash:      passwordHash,
		credentialVersion: credentialVersion,
		createdAt:         createdAt,
		updatedAt:         updatedAt,
		deletedAt:         deletedAt,
	}
}

func (account Account) ID() AccountID              { return account.id }
func (account Account) Email() Email               { return account.email }
func (account Account) PasswordHash() PasswordHash { return account.passwordHash }
func (account Account) CredentialVersion() int64   { return account.credentialVersion }
func (account Account) CreatedAt() time.Time       { return account.createdAt }
func (account Account) UpdatedAt() time.Time       { return account.updatedAt }
func (account Account) DeletedAt() *time.Time      { return account.deletedAt }
func (account Account) CanAuthenticate() bool      { return account.deletedAt == nil }

func (account *Account) SoftDelete(now time.Time) {
	account.deletedAt = &now
	account.updatedAt = now
}
