package db

import (
	"context"
	"errors"

	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/google/uuid"
)

// GetAdminUsers returns paginated users for admin views with optional regex search.
func (d *Driver) GetAdminUsers(ctx context.Context, limit, offset int, search string) ([]s.AdminUser, error) {
	users := []s.AdminUser{}
	query := d.db.WithContext(ctx).Model(&s.User{}).Select("username", "phone_number", "points").Order("username")

	if search != "" {
		query = query.Where("username ~* ? OR phone_number ~* ?", search, search)
	}

	err := query.Limit(limit).Offset(offset).Find(&users).Error
	return users, err
}

// UpdatePasswordByPhoneNumber updates a user's password using their phone number.
func (d *Driver) UpdatePasswordByPhoneNumber(ctx context.Context, phoneNumber, new string) error {
	newHash, err := hashPassword(new)
	if err != nil {
		return err
	}

	result := d.db.WithContext(ctx).Model(&s.User{}).Where("phone_number = ?", phoneNumber).Update("hashed_password", newHash)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected < 1 {
		return errors.New("no rows affected when updating user password by phone number")
	}

	return nil
}

// CreateAdminUser creates a new user with a caller-supplied admin flag.
func (d *Driver) CreateAdminUser(ctx context.Context, username, phoneNumber, password string, isAdmin bool) (*s.User, error) {
	if err := d.verifyNewUser(ctx, username, phoneNumber); err != nil {
		return nil, err
	}

	hashedPassword, err := hashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &s.User{
		Id:             uuid.NewString(),
		Username:       username,
		PhoneNumber:    phoneNumber,
		HashedPassword: hashedPassword,
		IsAdmin:        isAdmin,
	}

	if result := d.db.WithContext(ctx).Create(user); result.Error != nil {
		return nil, result.Error
	} else if result.RowsAffected < 1 {
		return nil, errors.New("no rows affected when creating admin user")
	}

	return user, nil
}
