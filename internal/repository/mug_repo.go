package repository

import (
	"database/sql"

	"mug-shop/internal/models"
)

type MugRepository struct {
	db *sql.DB
}

func NewMugRepository(db *sql.DB) *MugRepository {
	return &MugRepository{
		db: db,
	}
}

func (r *MugRepository) ListActive() ([]models.Mug, error) {
	rows, err := r.db.Query(`
		SELECT id, title, price, COALESCE(description, ''), COALESCE(image_path, ''), is_active, created_at, updated_at
		FROM mugs
		WHERE is_active = TRUE
		ORDER BY id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var mugs []models.Mug

	for rows.Next() {
		var mug models.Mug

		err := rows.Scan(
			&mug.ID,
			&mug.Title,
			&mug.Price,
			&mug.Description,
			&mug.ImagePath,
			&mug.IsActive,
			&mug.CreatedAt,
			&mug.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		mugs = append(mugs, mug)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return mugs, nil
}

func (r *MugRepository) ListAll() ([]models.Mug, error) {
	rows, err := r.db.Query(`
		SELECT id, title, price, COALESCE(description, ''), COALESCE(image_path, ''), is_active, created_at, updated_at
		FROM mugs
		ORDER BY id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var mugs []models.Mug

	for rows.Next() {
		var mug models.Mug

		err := rows.Scan(
			&mug.ID,
			&mug.Title,
			&mug.Price,
			&mug.Description,
			&mug.ImagePath,
			&mug.IsActive,
			&mug.CreatedAt,
			&mug.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		mugs = append(mugs, mug)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return mugs, nil
}

func (r *MugRepository) GetByID(id uint64) (*models.Mug, error) {
	row := r.db.QueryRow(`
		SELECT id, title, price, COALESCE(description, ''), COALESCE(image_path, ''), is_active, created_at, updated_at
		FROM mugs
		WHERE id = ?
		LIMIT 1
	`, id)

	var mug models.Mug

	err := row.Scan(
		&mug.ID,
		&mug.Title,
		&mug.Price,
		&mug.Description,
		&mug.ImagePath,
		&mug.IsActive,
		&mug.CreatedAt,
		&mug.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	images, err := r.getImagesByMugID(mug.ID)
	if err != nil {
		return nil, err
	}

	if len(images) == 0 && mug.ImagePath != "" {
		images = []models.MugImage{
			{
				MugID:     mug.ID,
				ImagePath: mug.ImagePath,
				SortOrder: 0,
			},
		}
	}

	mug.Images = images

	return &mug, nil
}

func (r *MugRepository) Create(title string, price float64, description, imagePath string) (uint64, error) {
	result, err := r.db.Exec(`
		INSERT INTO mugs (title, price, description, image_path, is_active)
		VALUES (?, ?, ?, ?, TRUE)
	`, title, price, description, imagePath)
	if err != nil {
		return 0, err
	}

	lastID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return uint64(lastID), nil
}

func (r *MugRepository) AddImages(mugID uint64, paths []string) error {
	if len(paths) == 0 {
		return nil
	}

	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	var maxSort sql.NullInt64
	err = tx.QueryRow(`
		SELECT MAX(sort_order)
		FROM mug_images
		WHERE mug_id = ?
	`, mugID).Scan(&maxSort)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	startSort := int64(0)
	if maxSort.Valid {
		startSort = maxSort.Int64 + 1
	}

	for i, path := range paths {
		_, err = tx.Exec(`
			INSERT INTO mug_images (mug_id, image_path, sort_order)
			VALUES (?, ?, ?)
		`, mugID, path, startSort+int64(i))
		if err != nil {
			_ = tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

func (r *MugRepository) Update(id uint64, title string, price float64, description string, imagePath string, replaceImage bool) error {
	if replaceImage {
		_, err := r.db.Exec(`
			UPDATE mugs
			SET title = ?, price = ?, description = ?, image_path = ?, updated_at = CURRENT_TIMESTAMP
			WHERE id = ?
		`, title, price, description, imagePath, id)
		return err
	}

	_, err := r.db.Exec(`
		UPDATE mugs
		SET title = ?, price = ?, description = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, title, price, description, id)

	return err
}

func (r *MugRepository) SetActive(id uint64, active bool) error {
	_, err := r.db.Exec(`
		UPDATE mugs
		SET is_active = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, active, id)

	return err
}

func (r *MugRepository) getImagesByMugID(mugID uint64) ([]models.MugImage, error) {
	rows, err := r.db.Query(`
		SELECT id, mug_id, image_path, sort_order, created_at
		FROM mug_images
		WHERE mug_id = ?
		ORDER BY sort_order ASC, id ASC
	`, mugID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var images []models.MugImage

	for rows.Next() {
		var image models.MugImage

		err := rows.Scan(
			&image.ID,
			&image.MugID,
			&image.ImagePath,
			&image.SortOrder,
			&image.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		images = append(images, image)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return images, nil
}
