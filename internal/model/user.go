package model

import (
	"errors"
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

type UserAdminData struct {
	User  `json:"user_info"`
	Admin `json:"admin_info"`
}
