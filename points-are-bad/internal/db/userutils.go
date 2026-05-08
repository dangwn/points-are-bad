package db

import (
	"context"
	"errors"
	"regexp"

	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"gorm.io/gorm"
)

var emailRegex = regexp.MustCompile(`[^@]+@[^@]+\.[^@]+`)

func emailIsValidFormat(email string) bool {
	return emailRegex.MatchString(email)
}

func (d *Driver) emailIsUnique(ctx context.Context, email string) (bool, error) {
	err := d.db.WithContext(ctx).First(&s.User{}, "email = ?", email).Error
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

func (d *Driver) verifyNewUser(ctx context.Context, username, email string) error {
	if !emailIsValidFormat(email) {
		return errors.New("email not in valid format")
	}

	emailIsUnique, err := d.emailIsUnique(ctx, email)
	if err != nil {
		return err
	}
	if !emailIsUnique {
		return errors.New("email already exists in db")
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
