package repository

import (
	"context"
	"database/sql"
	"time"

	"visha/models"
)

type UserRepo struct{ db *sql.DB }

func NewUserRepo(db *sql.DB) *UserRepo { return &UserRepo{db: db} }

func scanUser(s interface{ Scan(...any) error }) (*models.User, error) {
	var u models.User
	var createdAt, updatedAt time.Time
	err := s.Scan(&u.ID, &u.Name, &u.DisplayName, &u.PasswordHash, &u.Role, &u.IconPath, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}
	u.CreatedAt = createdAt
	u.UpdatedAt = updatedAt
	return &u, nil
}

const userCols = "id, name, display_name, password_hash, role, icon_path, created_at, updated_at"

func (r *UserRepo) Create(u *models.User) error {
	ctx := context.Background()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	id, err := nextID(ctx, tx, "users")
	if err != nil {
		return err
	}
	u.ID = id
	now := time.Now().UTC()
	u.CreatedAt = now
	u.UpdatedAt = now
	_, err = tx.ExecContext(ctx,
		`INSERT INTO users (`+userCols+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		u.ID, u.Name, u.DisplayName, u.PasswordHash, u.Role, u.IconPath, now, now)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (r *UserRepo) ByID(id uint) (*models.User, error) {
	row := r.db.QueryRow("SELECT "+userCols+" FROM users WHERE id = ?", id)
	return scanUser(row)
}

func (r *UserRepo) ByName(name string) (*models.User, error) {
	row := r.db.QueryRow("SELECT "+userCols+" FROM users WHERE name = ?", name)
	return scanUser(row)
}

func (r *UserRepo) List() ([]models.User, error) {
	rows, err := r.db.Query("SELECT " + userCols + " FROM users ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *u)
	}
	return out, rows.Err()
}

func (r *UserRepo) Update(u *models.User) error {
	u.UpdatedAt = time.Now().UTC()
	_, err := r.db.Exec(
		`UPDATE users SET name = ?, display_name = ?, password_hash = ?, role = ?, icon_path = ?, updated_at = ?
		 WHERE id = ?`,
		u.Name, u.DisplayName, u.PasswordHash, u.Role, u.IconPath, u.UpdatedAt, u.ID)
	return err
}

func (r *UserRepo) Count() (int64, error) {
	var n int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM users").Scan(&n)
	return n, err
}
