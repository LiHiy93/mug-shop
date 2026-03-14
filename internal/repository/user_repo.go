package repository

import (
	"database/sql"
	"errors"
	"strings"

	"mug-shop/internal/models"
)

var ErrLoginAlreadyExists = errors.New("login already exists")

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) Create(login, passwordHash, role string) error {
	_, err := r.db.Exec(
		`INSERT INTO users (login, password_hash, role, last_activity_at) VALUES (?, ?, ?, CURRENT_TIMESTAMP)`,
		login,
		passwordHash,
		role,
	)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") || strings.Contains(err.Error(), "uq_users_login") {
			return ErrLoginAlreadyExists
		}
		return err
	}

	return nil
}

func (r *UserRepository) GetByLogin(login string) (*models.User, error) {
	row := r.db.QueryRow(
		`SELECT id, login, password_hash, role, created_at, last_activity_at
		 FROM users
		 WHERE login = ?`,
		login,
	)

	var user models.User
	var lastActivity sql.NullTime

	err := row.Scan(
		&user.ID,
		&user.Login,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
		&lastActivity,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	if lastActivity.Valid {
		user.LastActivityAt = &lastActivity.Time
	}

	return &user, nil
}

func (r *UserRepository) GetByID(id uint64) (*models.User, error) {
	row := r.db.QueryRow(
		`SELECT id, login, password_hash, role, created_at, last_activity_at
		 FROM users
		 WHERE id = ?`,
		id,
	)

	var user models.User
	var lastActivity sql.NullTime

	err := row.Scan(
		&user.ID,
		&user.Login,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
		&lastActivity,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	if lastActivity.Valid {
		user.LastActivityAt = &lastActivity.Time
	}

	return &user, nil
}

func (r *UserRepository) ListForAdmin() ([]models.AdminUserSummary, error) {
	rows, err := r.db.Query(`
		SELECT
			u.id,
			u.login,
			u.role,
			u.created_at,
			u.last_activity_at,
			(SELECT COUNT(*) FROM cart_items c WHERE c.user_id = u.id) AS cart_count,
			(SELECT COUNT(*) FROM orders o WHERE o.user_id = u.id) AS orders_count,
			(SELECT MAX(o.confirmed_at) FROM orders o WHERE o.user_id = u.id) AS last_order_at
		FROM users u
		ORDER BY COALESCE(
			(SELECT MAX(o2.confirmed_at) FROM orders o2 WHERE o2.user_id = u.id),
			u.last_activity_at,
			u.created_at
		) DESC, u.id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.AdminUserSummary

	for rows.Next() {
		var user models.AdminUserSummary
		var lastActivity sql.NullTime
		var lastOrder sql.NullTime

		err := rows.Scan(
			&user.ID,
			&user.Login,
			&user.Role,
			&user.CreatedAt,
			&lastActivity,
			&user.CartCount,
			&user.OrdersCount,
			&lastOrder,
		)
		if err != nil {
			return nil, err
		}

		if lastActivity.Valid {
			user.LastActivityAt = &lastActivity.Time
		}

		if lastOrder.Valid {
			user.LastOrderAt = &lastOrder.Time
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}
