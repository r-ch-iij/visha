package repository

import (
	"context"
	"database/sql"
	"time"

	"visha/models"
)

type TemplateRepo struct{ db *sql.DB }

func NewTemplateRepo(db *sql.DB) *TemplateRepo { return &TemplateRepo{db: db} }

func scanTemplate(s interface{ Scan(...any) error }) (*models.TicketTemplate, error) {
	var t models.TicketTemplate
	err := s.Scan(&t.ID, &t.Name, &t.Title, &t.Body, &t.Tags, &t.Version, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

const templateCols = "id, name, title, body, tags, version, created_at, updated_at"

func (r *TemplateRepo) Create(t *models.TicketTemplate) error {
	ctx := context.Background()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	id, err := nextID(ctx, tx, "ticket_templates")
	if err != nil {
		return err
	}
	t.ID = id
	now := time.Now().UTC()
	t.CreatedAt = now
	t.UpdatedAt = now
	_, err = tx.ExecContext(ctx,
		`INSERT INTO ticket_templates (`+templateCols+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		t.ID, t.Name, t.Title, t.Body, t.Tags, t.Version, now, now)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (r *TemplateRepo) ByID(id uint) (*models.TicketTemplate, error) {
	return scanTemplate(r.db.QueryRow(
		"SELECT "+templateCols+" FROM ticket_templates WHERE id = ?", id))
}

func (r *TemplateRepo) List() ([]models.TicketTemplate, error) {
	rows, err := r.db.Query("SELECT " + templateCols + " FROM ticket_templates ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.TicketTemplate{}
	for rows.Next() {
		t, err := scanTemplate(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *t)
	}
	return out, rows.Err()
}

func (r *TemplateRepo) Update(t *models.TicketTemplate) error {
	t.UpdatedAt = time.Now().UTC()
	_, err := r.db.Exec(
		`UPDATE ticket_templates SET name = ?, title = ?, body = ?, tags = ?, version = ?, updated_at = ? WHERE id = ?`,
		t.Name, t.Title, t.Body, t.Tags, t.Version, t.UpdatedAt, t.ID)
	return err
}

// Delete removes a template and all of its version history.
func (r *TemplateRepo) Delete(id uint) error {
	ctx := context.Background()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx,
		"DELETE FROM template_versions WHERE template_id = ?", id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		"DELETE FROM ticket_templates WHERE id = ?", id); err != nil {
		return err
	}
	return tx.Commit()
}

// SaveVersionSnapshot stores the given state as an immutable version row.
func (r *TemplateRepo) SaveVersionSnapshot(t *models.TicketTemplate) error {
	ctx := context.Background()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	id, err := nextID(ctx, tx, "template_versions")
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx,
		`INSERT INTO template_versions (id, template_id, version, name, title, body, tags, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		id, t.ID, t.Version, t.Name, t.Title, t.Body, t.Tags, t.UpdatedAt)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func scanTemplateVersion(s interface{ Scan(...any) error }) (*models.TemplateVersion, error) {
	var v models.TemplateVersion
	err := s.Scan(&v.ID, &v.TemplateID, &v.Version, &v.Name, &v.Title, &v.Body, &v.Tags, &v.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

const templateVersionCols = "id, template_id, version, name, title, body, tags, created_at"

func (r *TemplateRepo) Versions(templateID uint) ([]models.TemplateVersion, error) {
	rows, err := r.db.Query(
		"SELECT "+templateVersionCols+" FROM template_versions WHERE template_id = ? ORDER BY version DESC",
		templateID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.TemplateVersion{}
	for rows.Next() {
		v, err := scanTemplateVersion(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *v)
	}
	return out, rows.Err()
}

// VersionBy returns a specific version snapshot of a template.
func (r *TemplateRepo) VersionBy(templateID uint, version int) (*models.TemplateVersion, error) {
	return scanTemplateVersion(r.db.QueryRow(
		"SELECT "+templateVersionCols+" FROM template_versions WHERE template_id = ? AND version = ?",
		templateID, version))
}
