package db

import (
	"context"
	"errors"

	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

// VerifyUserCredentials checks username/password and returns the user if valid.
func (d *Driver) VerifyUserCredentials(ctx context.Context, username, password string) (*s.User, error) {
	user, err := d.getUserByUsername(ctx, username)
	if err != nil {
		return nil, err
	}

	if !verifyPasswordHash(user.HashedPassword, password) {
		return nil, errors.New("incorrect password")
	}

	return user, nil
}

// PhoneNumberExists returns true if the phone number is already registered.
func (d *Driver) PhoneNumberExists(ctx context.Context, phoneNumber string) (bool, error) {
	var count int64
	err := d.db.WithContext(ctx).Model(&s.User{}).Where("phone_number = ?", phoneNumber).Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}
