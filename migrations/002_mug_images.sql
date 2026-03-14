USE mug_shop;

CREATE TABLE IF NOT EXISTS mug_images (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    mug_id BIGINT UNSIGNED NOT NULL,
    image_path VARCHAR(500) NOT NULL,
    sort_order INT UNSIGNED NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_mug_images_mug_id (mug_id),
    CONSTRAINT fk_mug_images_mug
        FOREIGN KEY (mug_id) REFERENCES mugs(id)
        ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;