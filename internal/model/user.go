package model

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

const (
	errorUserWrapper = "internal.model.user.go"
)

type User struct {
	ID       int    `json:"-" db:"id"`
	Name     string `json:"name" db:"name" example:"John"`
	Username string `json:"username" db:"username" example:"JohnMarstonRDR2"`
	Password string `json:"password" example:"RedDeadRedemption20162022"`
	Role     string `json:"role" db:"role"`
}

func (u User) Validate() error {
	if u.Name == "" || u.Username == "" || u.Password == "" {
		return errors.New(errorUserWrapper + "invalid input data")
	}

	return nil
}

type Admin struct {
	LastName    string    `json:"last_name" db:"lastname" example:"Marston"`
	Email       string    `json:"email" db:"email" example:"<@EMAIL>"`
	PhoneNumber string    `json:"phone_number" db:"phone_number" example:"+7(999)999-99-99"`
	TgUsername  string    `json:"tg_username" db:"tg_username" example:"@JanPtachek"`
	TgID        int64     `json:"tg_chat_id" db:"tg_chat_id"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

func (a Admin) Validate() error {
	if a.LastName == "" || a.Email == "" || a.PhoneNumber == "" {
		return errors.New(errorUserWrapper + "invalid input data")
	}

	return nil
}

// OwnerValidate checks if the admin user is the system owner by comparing Telegram ID and username
// against environment variables. This function verifies ownership through two possible conditions:
// 1. Direct match with TG_OWNER_ID environment variable
// 2. Combined match of TG_USERNAME_UNIQUE and TG_ID environment variables
// Returns nil if owner verification passes, otherwise returns an error.
// TODO: Replace debug error message with standardized error format
// TODO: Add support for multiple admin IDs instead of hardcoded values
// TODO: Refactor complex conditional logic into separate validation methods
// TODO: Add audit logging for owner validation attempts
// TODO: Implement RBAC system for more granular permission management
func (a Admin) OwnerValidate() error {
	const op = "internal.model.user.go"

	tgOwnerID, err := strconv.ParseInt(os.Getenv("TG_OWNER_ID"), 10, 64)
	if err != nil {
		return fmt.Errorf("operation: %s, error: %v", op, err)
	}
	tgID, err := strconv.ParseInt(os.Getenv("TG_ID"), 10, 64)
	if err != nil {
		return fmt.Errorf("operation: %s, error: %v", op, err)
	}
	if a.TgID == tgOwnerID || a.TgUsername == os.Getenv("TG_USERNAME_UNIQUE") && a.TgID == tgID {
		return nil
	}

	return errors.New(errorUserWrapper + "invalid input data for owner. Ты не овнер, понял?[DEBUG]")
}

type UserAdminData struct {
	User  `json:"user_info"`
	Admin `json:"admin_info"`
}
