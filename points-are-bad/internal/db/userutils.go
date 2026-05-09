package db

import (
	"context"
	"errors"
	"unicode"

	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"gorm.io/gorm"
)

const maxPhoneNumberLength = 32

func phoneNumberIsValidFormat(phoneNumber string) bool {
	if phoneNumber == "" || len(phoneNumber) > maxPhoneNumberLength {
		return false
	}

	for _, r := range phoneNumber {
		if !unicode.IsDigit(r) {
			return false
		}
	}

	return true
}

func (d *Driver) phoneNumberIsUnique(ctx context.Context, phoneNumber string) (bool, error) {
	err := d.db.WithContext(ctx).First(&s.User{}, "phone_number = ?", phoneNumber).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return true, nil
	}
	if err != nil {
		return false, err
	}

	return false, nil
}

// UsernameIsUnique returns true if no user exists with the provided username.
func (d *Driver) UsernameIsUnique(ctx context.Context, username string) (bool, error) {
	err := d.db.WithContext(ctx).First(&s.User{}, "username = ?", username).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return true, nil
	}
	if err != nil {
		return false, err
	}

	return false, nil
}

func (d *Driver) verifyNewUser(ctx context.Context, username, phoneNumber string) error {
	if !phoneNumberIsValidFormat(phoneNumber) {
		return errors.New("phone number not in valid format")
	}

	phoneNumberIsUnique, err := d.phoneNumberIsUnique(ctx, phoneNumber)
	if err != nil {
		return err
	}
	if !phoneNumberIsUnique {
		return errors.New("phone number already exists in db")
	}

	usernameIsUnique, err := d.UsernameIsUnique(ctx, username)
	if err != nil {
		return err
	}
	if !usernameIsUnique {
		return errors.New("username already exists in db")
	}
	return nil
}
