package postgres

import (
	"fmt"
	"github.com/DeMarDeXis/VProj/internal/model"
	"github.com/jmoiron/sqlx"
)

type Auth struct {
	db *sqlx.DB
}

// NewAuth create methods for working with auth
func NewAuth(db *sqlx.DB) *Auth {
	return &Auth{db: db}
}

// CreateUser create user in db
func (r *Auth) CreateUser(user model.User) (int, error) {
	const op = "storage.auth.CreateUser"

	var id int
	q := `INSERT INTO users (name, username, password_hash) values ($1, $2, $3) RETURNING id`
	row := r.db.QueryRow(q, user.Name, user.Username, user.Password)
	if err := row.Scan(&id); err != nil {
		return 0, fmt.Errorf("operation: %s, error: %v", op, err)
	}
	return id, nil
}

// GetUser get user from db by username and password
func (r *Auth) GetUser(username, password string) (model.User, error) {
	const op = "storage.auth.GetUser"

	var user model.User
	q := `SELECT id, role FROM users WHERE username=$1 AND password_hash=$2`
	err := r.db.Get(&user, q, username, password)
	if err != nil {
		return model.User{}, fmt.Errorf("operation: %s, error: %v", op, err)
	}

	return user, nil
}

// CreateRequestToAdminQueue create request to admin queue
func (r *Auth) CreateRequestToAdminQueue(id int, admin model.Admin) (int, error) {
	const op = "storage.auth.CreateRequestToAdmin"

	q := `INSERT INTO admins_queue(user_id, lastname, email, phone_number, tg_username, tg_chat_id) 
			VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`

	var idQueue int

	row := r.db.QueryRow(q, id, admin.LastName, admin.Email, admin.PhoneNumber, admin.TgUsername, admin.TgID)
	if err := row.Scan(&idQueue); err != nil {
		return 0, fmt.Errorf("operation: %s, error: %v", op, err)
	}

	return idQueue, nil
}

// GetAllAdminRequests get all admin requests
func (r *Auth) GetAllAdminRequests() ([]model.UserAdminData, error) {
	const op = "storage.auth.GetAllAdminRequests"

	var userAdminData []model.UserAdminData

	q1 := `SELECT aq.id, us.username, us.role, us.name, aq.lastname, 
       aq.email, aq.phone_number, aq.tg_username, aq.tg_chat_id, aq.created_at  
			FROM users us 
    		JOIN 
			    admins_queue aq ON us.id = aq.user_id
			    ORDER BY aq.created_at DESC`

	err := r.db.Select(&userAdminData, q1)
	if err != nil {
		return nil, fmt.Errorf("operation: %s, error: %v", op, err)
	}

	return userAdminData, nil
}
