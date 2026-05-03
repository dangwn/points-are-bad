package db

import (
	"errors"

	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/google/uuid"
)

var userPlaceholder s.User

func (d *Driver) userExists() bool {
	var count int64
	d.db.Model(userPlaceholder).Count(&count)
	return count != 0
}

// CreateUser registers a new user, making the first user an admin.
func (d *Driver) CreateUser(username, email, password string) (*s.User, error) {
	if err := d.verifyNewUser(username, email); err != nil {
		return nil, err
	}

	hashedPassword, err := hashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &s.User{
		Id:             uuid.NewString(),
		Username:       username,
		Email:          email,
		HashedPassword: hashedPassword,
		IsAdmin:        !d.userExists(),
	}

	if result := d.db.Create(user); result.Error != nil {
		return nil, result.Error
	} else if result.RowsAffected < 1 {
		return nil, errors.New("no rows affected when creating new user")
	}

	return user, nil
}

// DeleteUserById removes a user, ensuring at least one admin remains.
func (d *Driver) DeleteUserById(id string) error {
	userID := &s.UserId{}
	d.db.Model(&s.User{}).First(userID, "user_id != ? AND is_admin = ?", id, true)

	if userID.Id == "" {
		return errors.New("there must be at least one admin in the db")
	}

	result := d.db.Delete(&s.User{Id: id})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected < 1 {
		return errors.New("no rows affected when deleting user")
	}

	return nil
}

// GetUserById returns a user by their ID.
func (d *Driver) GetUserById(id string) (*s.User, error) {
	var user s.User
	if err := d.db.First(&user, "user_id = ?", id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (d *Driver) getUserByEmail(email string) (*s.User, error) {
	var user s.User
	if err := d.db.First(&user, "email = ?", email).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (d *Driver) getPasswordHashByUserId(id string) (string, error) {
	var password s.Password
	if err := d.db.Model(&s.User{}).First(&password, "user_id = ?", id).Error; err != nil {
		return "", err
	}
	return password.HashedPassword, nil
}

// UpdateUsernameByUserId changes the username for a user.
func (d *Driver) UpdateUsernameByUserId(id, username string) error {
	return d.db.Model(&s.User{}).Where("user_id = ?", id).Update("username", username).Error
}

// UpdatePasswordByUserId verifies the current password then updates to the new one.
func (d *Driver) UpdatePasswordByUserId(id, current, new string) error {
	currentHash, err := d.getPasswordHashByUserId(id)
	if err != nil {
		return err
	}

	if !verifyPasswordHash(currentHash, current) {
		return errors.New("current password does not match db")
	}

	newHash, err := hashPassword(new)
	if err != nil {
		return err
	}

	return d.db.Model(&s.User{}).Where("user_id = ?", id).Update("hashed_password", newHash).Error
}
