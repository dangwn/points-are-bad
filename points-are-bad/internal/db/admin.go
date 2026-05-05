package db

import (
	"errors"

	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

// GetAdminUsers returns paginated users for admin views with optional regex search.
func (d *Driver) GetAdminUsers(limit, offset int, search string) ([]s.AdminUser, error) {
	users := []s.AdminUser{}
	query := d.db.Model(&s.User{}).Select("username", "email", "points").Order("username")

	if search != "" {
		query = query.Where("username ~* ? OR email ~* ?", search, search)
	}

	err := query.Limit(limit).Offset(offset).Find(&users).Error
	return users, err
}

// UpdatePasswordByEmail updates a user's password using their email address.
func (d *Driver) UpdatePasswordByEmail(email, new string) error {
	newHash, err := hashPassword(new)
	if err != nil {
		return err
	}

	result := d.db.Model(&s.User{}).Where("email = ?", email).Update("hashed_password", newHash)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected < 1 {
		return errors.New("no rows affected when updating user password by email")
	}

	return nil
}
