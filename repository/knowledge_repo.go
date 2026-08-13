package repository

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"visha/models"
)

type KnowledgeRepo struct{ db *sql.DB }

func NewKnowledgeRepo(db *sql.DB) *KnowledgeRepo { return &KnowledgeRepo{db: db} }

func scanArticle(s interface{ Scan(...any) error }) (*models.KnowledgeArticle, error) {
	var a models.KnowledgeArticle
	err := s.Scan(&a.ID, &a.Title, &a.Body, &a.Tags, &a.AuthorID, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

const articleCols = "id, title, body, tags, author_id, created_at, updated_at"

func (r *KnowledgeRepo) Create(a *models.KnowledgeArticle) error {
	ctx := context.Background()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	id, err := nextID(ctx, tx, "knowledge_articles")
	if err != nil {
		return err
	}
	a.ID = id
	now := time.Now().UTC()
	a.CreatedAt = now
	a.UpdatedAt = now
	_, err = tx.ExecContext(ctx,
		`INSERT INTO knowledge_articles (`+articleCols+`) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		a.ID, a.Title, a.Body, a.Tags, a.AuthorID, now, now)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (r *KnowledgeRepo) ByID(id uint, preload bool) (*models.KnowledgeArticle, error) {
	a, err := scanArticle(r.db.QueryRow(
		"SELECT "+articleCols+" FROM knowledge_articles WHERE id = ?", id))
	if err != nil {
		return nil, err
	}
	if preload {
		if err := r.attachAuthor([]models.KnowledgeArticle{*a}); err != nil {
			return nil, err
		}
	}
	return a, nil
}

func (r *KnowledgeRepo) Update(a *models.KnowledgeArticle) error {
	a.UpdatedAt = time.Now().UTC()
	_, err := r.db.Exec(
		`UPDATE knowledge_articles SET title = ?, body = ?, tags = ?, updated_at = ? WHERE id = ?`,
		a.Title, a.Body, a.Tags, a.UpdatedAt, a.ID)
	return err
}

func (r *KnowledgeRepo) Delete(id uint) error {
	_, err := r.db.Exec("DELETE FROM knowledge_articles WHERE id = ?", id)
	return err
}

func (r *KnowledgeRepo) attachAuthor(as []models.KnowledgeArticle) error {
	ids := map[uint]bool{}
	for i := range as {
		ids[as[i].AuthorID] = true
	}
	if len(ids) == 0 {
		return nil
	}
	users, err := usersByIDs(r.db, ids)
	if err != nil {
		return err
	}
	byID := map[uint]*models.User{}
	for i := range users {
		byID[users[i].ID] = &users[i]
	}
	for i := range as {
		as[i].Author = byID[as[i].AuthorID]
	}
	return nil
}

type KnowledgeFilter struct {
	Keyword string
	Tag     string
	Page    int
	PerPage int
}

func (r *KnowledgeRepo) List(f KnowledgeFilter) ([]models.KnowledgeArticle, int64, error) {
	where := []string{}
	args := []any{}
	if f.Keyword != "" {
		kw := "%" + strings.ToLower(f.Keyword) + "%"
		where = append(where, "(LOWER(title) LIKE ? OR LOWER(body) LIKE ?)")
		args = append(args, kw, kw)
	}
	if f.Tag != "" {
		where = append(where, "tags LIKE ?")
		args = append(args, "%"+f.Tag+"%")
	}
	whereSQL := ""
	if len(where) > 0 {
		whereSQL = " WHERE " + strings.Join(where, " AND ")
	}
	var total int64
	if err := r.db.QueryRow("SELECT COUNT(*) FROM knowledge_articles"+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	page, perPage := f.Page, f.PerPage
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 50
	}
	rows, err := r.db.Query(
		"SELECT "+articleCols+" FROM knowledge_articles"+whereSQL+
			" ORDER BY updated_at DESC LIMIT ? OFFSET ?",
		append(args, perPage, (page-1)*perPage)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []models.KnowledgeArticle{}
	for rows.Next() {
		a, err := scanArticle(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *a)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if err := r.attachAuthor(out); err != nil {
		return nil, 0, err
	}
	return out, total, nil
}
