package db

import (
	"context"
	"errors"

	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

// VerifyUserCredentials checks email/password and returns the user if valid.
func (d *Driver) VerifyUserCredentials(ctx context.Context, email, password string) (*s.User, error) {
	user, err := d.getUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	if !verifyPasswordHash(user.HashedPassword, password) {
		return nil, errors.New("incorrect password")
	}

	return user, nil
}

// EmailExists returns true if the email is already registered.
func (d *Driver) EmailExists(ctx context.Context, email string) (bool, error) {
	var count int64
	err := d.db.WithContext(ctx).Model(&s.User{}).Where("email = ?", email).Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}
