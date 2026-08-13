package repository

import (
	"context"
	"database/sql"
	"time"

	"visha/models"
)

type APIKeyRepo struct{ db *sql.DB }

func NewAPIKeyRepo(db *sql.DB) *APIKeyRepo { return &APIKeyRepo{db: db} }

func scanAPIKey(s interface{ Scan(...any) error }) (*models.APIKey, error) {
	var k models.APIKey
	var createdAt time.Time
	var lastUsed sql.NullTime
	err := s.Scan(&k.ID, &k.UserID, &k.Name, &k.KeyHash, &k.Enabled, &createdAt, &lastUsed)
	if err != nil {
		return nil, err
	}
	k.CreatedAt = createdAt
	if lastUsed.Valid {
		k.LastUsedAt = &lastUsed.Time
	}
	return &k, nil
}

const apiKeyCols = "id, user_id, name, key_hash, enabled, created_at, last_used_at"

func (r *APIKeyRepo) Create(k *models.APIKey) error {
	ctx := context.Background()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	id, err := nextID(ctx, tx, "api_keys")
	if err != nil {
		return err
	}
	k.ID = id
	k.CreatedAt = time.Now().UTC()
	_, err = tx.ExecContext(ctx,
		`INSERT INTO api_keys (`+apiKeyCols+`) VALUES (?, ?, ?, ?, ?, ?, NULL)`,
		k.ID, k.UserID, k.Name, k.KeyHash, k.Enabled, k.CreatedAt)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (r *APIKeyRepo) ByID(id uint) (*models.APIKey, error) {
	return scanAPIKey(r.db.QueryRow("SELECT "+apiKeyCols+" FROM api_keys WHERE id = ?", id))
}

func (r *APIKeyRepo) ByHash(hash string) (*models.APIKey, error) {
	return scanAPIKey(r.db.QueryRow("SELECT "+apiKeyCols+" FROM api_keys WHERE key_hash = ?", hash))
}

func (r *APIKeyRepo) ListByUser(userID uint) ([]models.APIKey, error) {
	rows, err := r.db.Query("SELECT "+apiKeyCols+" FROM api_keys WHERE user_id = ? ORDER BY id ASC", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.APIKey{}
	for rows.Next() {
		k, err := scanAPIKey(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *k)
	}
	return out, rows.Err()
}

func (r *APIKeyRepo) Update(k *models.APIKey) error {
	var lastUsed any
	if k.LastUsedAt != nil {
		lastUsed = *k.LastUsedAt
	}
	_, err := r.db.Exec(
		`UPDATE api_keys SET name = ?, key_hash = ?, enabled = ?, last_used_at = ? WHERE id = ?`,
		k.Name, k.KeyHash, k.Enabled, lastUsed, k.ID)
	return err
}

func (r *APIKeyRepo) Delete(id uint) error {
	_, err := r.db.Exec("DELETE FROM api_keys WHERE id = ?", id)
	return err
}

func (r *APIKeyRepo) UpdateLastUsed(id uint, t time.Time) error {
	_, err := r.db.Exec("UPDATE api_keys SET last_used_at = ? WHERE id = ?", t.UTC(), id)
	return err
}
