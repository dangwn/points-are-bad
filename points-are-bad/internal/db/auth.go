package db

import (
	"errors"

	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

func (d *Driver) VerifyUserCredentials(email, password string) (*s.User, error) {
	user, err := d.getUserByEmail(email)
	if err != nil {
		return nil, err
	}

	if !verifyPasswordHash(user.HashedPassword, password) {
		return nil, errors.New("incorrect password")
	}

	return user, nil
}

func (d *Driver) EmailExists(email string) bool {
	result := d.db.Where("email = ?", email).Limit(1).Find(&s.User{})
	if result.Error != nil {
		return true
	} else if result.RowsAffected > 0 {
		return true
	}
	return false
}
