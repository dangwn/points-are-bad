package db

import (
	"errors"
	"regexp"

	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

var emailRegex = regexp.MustCompile(`[^@]+@[^@]+\.[^@]+`)

func emailIsValidFormat(email string) bool {
	return emailRegex.MatchString(email)
}

func (d *Driver) emailIsUnique(email string) bool {
	return d.db.First(&s.User{}, "email = ?", email).Error != nil
}

func (d *Driver) usernameIsUnique(username string) bool {
	return d.db.First(&s.User{}, "username = ?", username).Error != nil
}

func (d *Driver) verifyNewUser(username, email string) error {
	if !emailIsValidFormat(email) {
		return errors.New("email not in valid format")
	}
	if !d.emailIsUnique(email) {
		return errors.New("email already exists in db")
	}
	if !d.usernameIsUnique(username) {
		return errors.New("username already exists in db")
	}
	return nil
}
