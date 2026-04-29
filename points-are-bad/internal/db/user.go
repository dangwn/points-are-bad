package db

import (
	"errors"

	"github.com/google/uuid"
	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

var userPlaceholder s.User
var count int64

func (d *Driver) userInDb() bool {
	d.db.Model(userPlaceholder).Count(&count)
	return count != 0
}

func (d *Driver) CreateUser(username, email, password string) (*s.User, error) {
	if err := d.verifyNewUser(username, email); err != nil {
		return nil, err
	}

	hashedPassword, err := hashPassword(password)
	if err != nil {
		return nil, err
	}

	// First user is an admin - otherwise default is not admin
	isAdmin := !d.userInDb()
	user := &s.User{
		Id:             uuid.NewString(),
		Username:       username,
		Email:          email,
		HashedPassword: hashedPassword,
		IsAdmin:        isAdmin,
	}

	if result := d.db.Create(user); result.Error != nil {
		return nil, result.Error
	} else if result.RowsAffected < 1 {
		return nil, errors.New("no rows affected when creating new user")
	}

	return user, nil
}

func (d *Driver) DeleteUserById(id string) error {
	// There needs to be at least one admin in the db, so if there
	// are no other admins, return an error
	userId := &s.UserId{}
	d.db.Model(&s.User{}).First(userId, "user_id != ? AND is_admin = ?", id, true)

	if userId.Id == "" {
		return errors.New("there must be at least one admin in the db")
	}

	result := d.db.Delete(&s.User{Id: id})
	if result.Error != nil {
		return result.Error
	} else if result.RowsAffected < 1 {
		return errors.New("no rows affected when deleting user")
	}

	return nil
}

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

	result := d.db.Model(&s.User{}).First(&password, "user_id = ?", id)
	if result.Error != nil {
		return "", result.Error
	}
	return password.HashedPassword, nil
}

func (d *Driver) UpdateUsernameByUserId(id, username string) error {
	return d.db.Model(&s.User{}).Where("user_id = ?", id).Update("username", username).Error
}

func (d *Driver) UpdatePasswordByUserId(id, current, new string) error {
	if currentHash, err := d.getPasswordHashByUserId(id); err != nil {
		return err
	} else {
		if !verifyPasswordHash(currentHash, current) {
			return errors.New("current password does not match db")
		}
	}

	newHash, err := hashPassword(new)
	if err != nil {
		return err
	}

	return d.db.Model(&s.User{}).Where("user_id = ?", id).Update("hashed_password", newHash).Error
}
