package repository

import (
	"database/sql"
	"errors"

	"mug-shop/internal/models"
)

var ErrCartEmpty = errors.New("cart is empty")

type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{
		db: db,
	}
}

func (r *OrderRepository) CreateFromCart(userID uint64) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	rows, err := tx.Query(`
		SELECT
			c.mug_id,
			c.quantity,
			m.title,
			m.price
		FROM cart_items c
		JOIN mugs m ON m.id = c.mug_id
		WHERE c.user_id = ?
		ORDER BY c.id ASC
	`, userID)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	var items []models.OrderItem

	for rows.Next() {
		var item models.OrderItem

		err := rows.Scan(
			&item.MugID,
			&item.Quantity,
			&item.TitleSnapshot,
			&item.PriceSnapshot,
		)
		if err != nil {
			rows.Close()
			_ = tx.Rollback()
			return err
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		_ = tx.Rollback()
		return err
	}

	rows.Close()

	if len(items) == 0 {
		_ = tx.Rollback()
		return ErrCartEmpty
	}

	result, err := tx.Exec(`
		INSERT INTO orders (user_id, status, comment)
		VALUES (?, 'new', NULL)
	`, userID)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	orderID, err := result.LastInsertId()
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	for _, item := range items {
		_, err = tx.Exec(`
			INSERT INTO order_items (order_id, mug_id, title_snapshot, price_snapshot, quantity)
			VALUES (?, ?, ?, ?, ?)
		`, orderID, item.MugID, item.TitleSnapshot, item.PriceSnapshot, item.Quantity)
		if err != nil {
			_ = tx.Rollback()
			return err
		}
	}

	_, err = tx.Exec(`
		DELETE FROM cart_items
		WHERE user_id = ?
	`, userID)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	err = tx.Commit()
	if err != nil {
		return err
	}

	return nil
}

func (r *OrderRepository) ListByUserID(userID uint64) ([]models.Order, error) {
	rows, err := r.db.Query(`
		SELECT id, user_id, status, COALESCE(comment, ''), created_at, updated_at, confirmed_at
		FROM orders
		WHERE user_id = ?
		ORDER BY confirmed_at DESC, id DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []models.Order

	for rows.Next() {
		var order models.Order

		err := rows.Scan(
			&order.ID,
			&order.UserID,
			&order.Status,
			&order.Comment,
			&order.CreatedAt,
			&order.UpdatedAt,
			&order.ConfirmedAt,
		)
		if err != nil {
			return nil, err
		}

		itemRows, err := r.db.Query(`
			SELECT id, order_id, mug_id, title_snapshot, price_snapshot, quantity
			FROM order_items
			WHERE order_id = ?
			ORDER BY id ASC
		`, order.ID)
		if err != nil {
			return nil, err
		}

		var items []models.OrderItem

		for itemRows.Next() {
			var item models.OrderItem

			err := itemRows.Scan(
				&item.ID,
				&item.OrderID,
				&item.MugID,
				&item.TitleSnapshot,
				&item.PriceSnapshot,
				&item.Quantity,
			)
			if err != nil {
				itemRows.Close()
				return nil, err
			}

			items = append(items, item)
		}

		if err := itemRows.Err(); err != nil {
			itemRows.Close()
			return nil, err
		}

		itemRows.Close()

		order.Items = items
		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return orders, nil
}

func (r *OrderRepository) UpdateStatus(orderID uint64, status string) error {
	_, err := r.db.Exec(`
		UPDATE orders
		SET status = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, status, orderID)

	return err
}
