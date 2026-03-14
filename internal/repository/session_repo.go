package repository

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	"mug-shop/internal/models"
)

type SessionRepository struct {
	db *sql.DB
}

func NewSessionRepository(db *sql.DB) *SessionRepository {
	return &SessionRepository{
		db: db,
	}
}

func hashToken(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(sum[:])
}

func (r *SessionRepository) Create(userID uint64, rawToken string, expiresAt time.Time) error {
	_, err := r.db.Exec(
		`INSERT INTO sessions (user_id, token_hash, expires_at) VALUES (?, ?, ?)`,
		userID,
		hashToken(rawToken),
		expiresAt,
	)
	return err
}

func (r *SessionRepository) GetUserByToken(rawToken string) (*models.User, error) {
	row := r.db.QueryRow(
		`SELECT u.id, u.login, u.password_hash, u.role, u.created_at, u.last_activity_at
		 FROM sessions s
		 JOIN users u ON u.id = s.user_id
		 WHERE s.token_hash = ? AND s.expires_at > NOW()
		 ORDER BY s.id DESC
		 LIMIT 1`,
		hashToken(rawToken),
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

	_, err = r.db.Exec(`
		UPDATE users
		SET last_activity_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, user.ID)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *SessionRepository) DeleteByToken(rawToken string) error {
	_, err := r.db.Exec(
		`DELETE FROM sessions WHERE token_hash = ?`,
		hashToken(rawToken),
	)
	return err
}
