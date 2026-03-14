package repository

import (
	"database/sql"

	"mug-shop/internal/models"
)

type CartRepository struct {
	db *sql.DB
}

func NewCartRepository(db *sql.DB) *CartRepository {
	return &CartRepository{
		db: db,
	}
}

func (r *CartRepository) Add(userID, mugID uint64) error {
	_, err := r.db.Exec(`
		INSERT INTO cart_items (user_id, mug_id, quantity)
		VALUES (?, ?, 1)
		ON DUPLICATE KEY UPDATE
			quantity = quantity + 1,
			updated_at = CURRENT_TIMESTAMP
	`, userID, mugID)

	return err
}

func (r *CartRepository) ListByUserID(userID uint64) ([]models.CartItem, error) {
	rows, err := r.db.Query(`
		SELECT
			c.id,
			c.user_id,
			c.mug_id,
			c.quantity,
			m.title,
			m.price,
			COALESCE(m.description, ''),
			COALESCE(m.image_path, ''),
			c.created_at,
			c.updated_at
		FROM cart_items c
		JOIN mugs m ON m.id = c.mug_id
		WHERE c.user_id = ?
		ORDER BY c.id DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.CartItem

	for rows.Next() {
		var item models.CartItem

		err := rows.Scan(
			&item.ID,
			&item.UserID,
			&item.MugID,
			&item.Quantity,
			&item.MugTitle,
			&item.MugPrice,
			&item.MugDescription,
			&item.MugImagePath,
			&item.CreatedAt,
			&item.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

func (r *CartRepository) RemoveByIDAndUserID(itemID, userID uint64) error {
	_, err := r.db.Exec(`
		DELETE FROM cart_items
		WHERE id = ? AND user_id = ?
	`, itemID, userID)

	return err
}
