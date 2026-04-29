package db

import (
	"errors"
	"regexp"

	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

// Verifies a string is of email format
func emailIsInValidFormat(email string) bool {
	emailReg := regexp.MustCompile(`[^@]+@[^@]+\.[^@]+`)
	return emailReg.MatchString(email)
}

// Returns whether a given email exists in the db or not
func (d *Driver) emailIslUnique(email string) bool {
	return d.db.First(&s.User{}, "email = ?", email).Error != nil
}

// Returns whether a given username exists in the db or not
func (d *Driver) usernameIsUnique(username string) bool {
	return d.db.First(&s.User{}, "username = ?", username).Error != nil
}

func (d *Driver) verifyNewUser(username, email string) error {
	if !emailIsInValidFormat(email) {
		return errors.New("email not in valid format")
	}
	if !d.emailIslUnique(email) {
		return errors.New("email already exists in db")
	}
	if !d.usernameIsUnique(username) {
		return errors.New("username already exists in db")
	}
	return nil
}
