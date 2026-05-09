package db

import (
	"context"
	"errors"

	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/google/uuid"
)

var userModel s.User

func (d *Driver) userExists(ctx context.Context) (bool, error) {
	var count int64
	err := d.db.WithContext(ctx).Model(userModel).Count(&count).Error
	if err != nil {
		return false, err
	}

	return count != 0, nil
}

// CreateUser registers a new user, making the first user an admin.
func (d *Driver) CreateUser(ctx context.Context, username, phoneNumber, password string) (*s.User, error) {
	if err := d.verifyNewUser(ctx, username, phoneNumber); err != nil {
		return nil, err
	}

	hashedPassword, err := hashPassword(password)
	if err != nil {
		return nil, err
	}

	usersExist, err := d.userExists(ctx)
	if err != nil {
		return nil, err
	}

	user := &s.User{
		Id:             uuid.NewString(),
		Username:       username,
		PhoneNumber:    phoneNumber,
		HashedPassword: hashedPassword,
		IsAdmin:        !usersExist,
	}

	if result := d.db.WithContext(ctx).Create(user); result.Error != nil {
		return nil, result.Error
	} else if result.RowsAffected < 1 {
		return nil, errors.New("no rows affected when creating new user")
	}

	return user, nil
}

// DeleteUserByID removes a user, ensuring at least one admin remains.
func (d *Driver) DeleteUserByID(ctx context.Context, id string) error {
	userID := &s.UserId{}
	d.db.WithContext(ctx).Model(&s.User{}).First(userID, "user_id != ? AND is_admin = ?", id, true)

	if userID.Id == "" {
		return errors.New("there must be at least one admin in the db")
	}

	result := d.db.WithContext(ctx).Delete(&s.User{Id: id})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected < 1 {
		return errors.New("no rows affected when deleting user")
	}

	return nil
}

// GetUserByID returns a user by their ID.
func (d *Driver) GetUserByID(ctx context.Context, id string) (*s.User, error) {
	var user s.User
	if err := d.db.WithContext(ctx).First(&user, "user_id = ?", id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (d *Driver) getUserByPhoneNumber(ctx context.Context, phoneNumber string) (*s.User, error) {
	var user s.User
	if err := d.db.WithContext(ctx).First(&user, "phone_number = ?", phoneNumber).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (d *Driver) getUserByUsername(ctx context.Context, username string) (*s.User, error) {
	var user s.User
	if err := d.db.WithContext(ctx).First(&user, "username = ?", username).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (d *Driver) getPasswordHashByUserID(ctx context.Context, id string) (string, error) {
	var password s.Password
	if err := d.db.WithContext(ctx).Model(&s.User{}).First(&password, "user_id = ?", id).Error; err != nil {
		return "", err
	}
	return password.HashedPassword, nil
}

// UpdateUsernameByUserId changes the username for a user.
func (d *Driver) UpdateUsernameByUserID(ctx context.Context, id, username string) error {
	return d.db.WithContext(ctx).Model(&s.User{}).Where("user_id = ?", id).Update("username", username).Error
}

// UpdatePasswordByUserId verifies the current password then updates to the new one.
func (d *Driver) UpdatePasswordByUserID(ctx context.Context, id, current, new string) error {
	currentHash, err := d.getPasswordHashByUserID(ctx, id)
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

	return d.db.WithContext(ctx).Model(&s.User{}).Where("user_id = ?", id).Update("hashed_password", newHash).Error
}
