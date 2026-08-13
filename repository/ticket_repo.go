package repository

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"visha/models"
)

type TicketRepo struct{ db *sql.DB }

func NewTicketRepo(db *sql.DB) *TicketRepo { return &TicketRepo{db: db} }

const ticketCols = `id, title, customer, source, status, priority, deadline,
	assignee_id, creator_id, description, tags, template_id, template_ver,
	created_at, updated_at, closed_at`

func scanTicket(s interface{ Scan(...any) error }) (*models.Ticket, error) {
	var t models.Ticket
	var assigneeID, templateID sql.NullInt64
	var closedAt sql.NullTime
	err := s.Scan(&t.ID, &t.Title, &t.Customer, &t.Source, &t.Status, &t.Priority,
		&t.Deadline, &assigneeID, &t.CreatorID, &t.Description, &t.Tags,
		&templateID, &t.TemplateVer, &t.CreatedAt, &t.UpdatedAt, &closedAt)
	if err != nil {
		return nil, err
	}
	if assigneeID.Valid {
		id := uint(assigneeID.Int64)
		t.AssigneeID = &id
	}
	if templateID.Valid {
		id := uint(templateID.Int64)
		t.TemplateID = &id
	}
	if closedAt.Valid {
		t.ClosedAt = &closedAt.Time
	}
	return &t, nil
}

func (r *TicketRepo) Create(t *models.Ticket) error {
	ctx := context.Background()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	id, err := nextID(ctx, tx, "tickets")
	if err != nil {
		return err
	}
	t.ID = id
	now := time.Now().UTC()
	t.CreatedAt = now
	t.UpdatedAt = now
	_, err = tx.ExecContext(ctx,
		`INSERT INTO tickets (`+ticketCols+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL)`,
		t.ID, t.Title, t.Customer, t.Source, t.Status, t.Priority, t.Deadline,
		t.AssigneeID, t.CreatorID, t.Description, t.Tags, t.TemplateID, t.TemplateVer,
		now, now)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (r *TicketRepo) ByID(id uint, preload bool) (*models.Ticket, error) {
	t, err := scanTicket(r.db.QueryRow("SELECT "+ticketCols+" FROM tickets WHERE id = ?", id))
	if err != nil {
		return nil, err
	}
	if preload {
		if err := r.attachUsers([]models.Ticket{*t}); err != nil {
			return nil, err
		}
		if err := r.attachStakeholders([]models.Ticket{*t}); err != nil {
			return nil, err
		}
	}
	return t, nil
}

func (r *TicketRepo) Update(t *models.Ticket) error {
	t.UpdatedAt = time.Now().UTC()
	_, err := r.db.Exec(
		`UPDATE tickets SET title = ?, customer = ?, source = ?, status = ?, priority = ?,
		 deadline = ?, assignee_id = ?, description = ?, tags = ?, template_id = ?,
		 template_ver = ?, updated_at = ?, closed_at = ?
		 WHERE id = ?`,
		t.Title, t.Customer, t.Source, t.Status, t.Priority, t.Deadline,
		t.AssigneeID, t.Description, t.Tags, t.TemplateID, t.TemplateVer,
		t.UpdatedAt, t.ClosedAt, t.ID)
	return err
}

func (r *TicketRepo) Delete(id uint) error {
	ctx := context.Background()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, stmt := range []string{
		"DELETE FROM ticket_comments WHERE ticket_id = ?",
		"DELETE FROM ticket_histories WHERE ticket_id = ?",
		"DELETE FROM ticket_timers WHERE ticket_id = ?",
		"DELETE FROM ticket_stakeholders WHERE ticket_id = ?",
		"DELETE FROM tickets WHERE id = ?",
	} {
		if _, err := tx.ExecContext(ctx, stmt, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ---- users / stakeholders preload ----

func (r *TicketRepo) attachUsers(ts []models.Ticket) error {
	ids := map[uint]bool{}
	for i := range ts {
		if ts[i].AssigneeID != nil {
			ids[*ts[i].AssigneeID] = true
		}
		ids[ts[i].CreatorID] = true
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
	for i := range ts {
		if ts[i].AssigneeID != nil {
			ts[i].Assignee = byID[*ts[i].AssigneeID]
		}
		ts[i].Creator = byID[ts[i].CreatorID]
	}
	return nil
}

func (r *TicketRepo) attachStakeholders(ts []models.Ticket) error {
	if len(ts) == 0 {
		return nil
	}
	placeholders := make([]string, len(ts))
	args := make([]any, len(ts))
	for i := range ts {
		placeholders[i] = "?"
		args[i] = ts[i].ID
	}
	rows, err := r.db.Query(
		"SELECT ticket_id, user_id FROM ticket_stakeholders WHERE ticket_id IN ("+
			strings.Join(placeholders, ",")+") ORDER BY ticket_id, user_id", args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	ticketUsers := map[uint][]uint{}
	allIDs := map[uint]bool{}
	for rows.Next() {
		var tid, uid uint
		if err := rows.Scan(&tid, &uid); err != nil {
			return err
		}
		ticketUsers[tid] = append(ticketUsers[tid], uid)
		allIDs[uid] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(allIDs) == 0 {
		return nil
	}
	users, err := usersByIDs(r.db, allIDs)
	if err != nil {
		return err
	}
	byID := map[uint]models.User{}
	for _, u := range users {
		byID[u.ID] = u
	}
	for i := range ts {
		sts := []models.User{}
		for _, uid := range ticketUsers[ts[i].ID] {
			if u, ok := byID[uid]; ok {
				sts = append(sts, u)
			}
		}
		ts[i].Stakeholders = sts
	}
	return nil
}

func usersByIDs(db *sql.DB, ids map[uint]bool) ([]models.User, error) {
	placeholders := make([]string, 0, len(ids))
	args := make([]any, 0, len(ids))
	for id := range ids {
		placeholders = append(placeholders, "?")
		args = append(args, id)
	}
	rows, err := db.Query("SELECT "+userCols+" FROM users WHERE id IN ("+
		strings.Join(placeholders, ",")+")", args...)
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

// ---- list / search ----

type TicketFilter struct {
	Status        string
	Priority      string
	Assignee      *uint
	Mine          bool
	CurrentUserID uint
	Tag           string
	Keyword       string
	Page          int
	PerPage       int
}

func (r *TicketRepo) List(f TicketFilter) ([]models.Ticket, int64, error) {
	where := []string{}
	args := []any{}
	switch f.Status {
	case "done": // 完了と同等のステータスのみ
		where = append(where, "status IN (?, ?)")
		args = append(args, models.StatusClosed, models.StatusInvalid)
	case "active": // 完了以外
		where = append(where, "status NOT IN (?, ?)")
		args = append(args, models.StatusClosed, models.StatusInvalid)
	case "":
	default:
		where = append(where, "status = ?")
		args = append(args, f.Status)
	}
	if f.Priority != "" {
		where = append(where, "priority = ?")
		args = append(args, f.Priority)
	}
	if f.Assignee != nil {
		where = append(where, "assignee_id = ?")
		args = append(args, *f.Assignee)
	}
	if f.Mine {
		where = append(where, "assignee_id = ?")
		args = append(args, f.CurrentUserID)
	}
	if f.Tag != "" {
		where = append(where, "tags LIKE ?")
		args = append(args, "%"+f.Tag+"%")
	}
	if f.Keyword != "" {
		kw := "%" + strings.ToLower(f.Keyword) + "%"
		where = append(where, "(LOWER(title) LIKE ? OR LOWER(customer) LIKE ? OR LOWER(description) LIKE ?)")
		args = append(args, kw, kw, kw)
	}
	whereSQL := ""
	if len(where) > 0 {
		whereSQL = " WHERE " + strings.Join(where, " AND ")
	}

	var total int64
	if err := r.db.QueryRow("SELECT COUNT(*) FROM tickets"+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	page, perPage := f.Page, f.PerPage
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 50
	}
	if perPage > 200 {
		perPage = 200
	}
	limit := append([]any{}, args...)
	limit = append(limit, perPage, (page-1)*perPage)
	rows, err := r.db.Query(
		`SELECT `+ticketCols+` FROM tickets`+whereSQL+`
		 ORDER BY CASE status WHEN 'new' THEN 0 WHEN 'in_progress' THEN 1 WHEN 'waiting' THEN 2 WHEN 'resolved' THEN 3 ELSE 4 END, updated_at DESC
		 LIMIT ? OFFSET ?`, limit...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []models.Ticket{}
	for rows.Next() {
		t, err := scanTicket(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *t)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if err := r.attachUsers(out); err != nil {
		return nil, 0, err
	}
	if err := r.attachStakeholders(out); err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

func (r *TicketRepo) StatusCounts() (map[string]int64, error) {
	rows, err := r.db.Query(
		`SELECT status, COUNT(*) FROM tickets
		 WHERE status != ? AND status != ? GROUP BY status`,
		models.StatusClosed, models.StatusInvalid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := map[string]int64{}
	for rows.Next() {
		var st string
		var n int64
		if err := rows.Scan(&st, &n); err != nil {
			return nil, err
		}
		m[st] = n
	}
	return m, rows.Err()
}

func (r *TicketRepo) Overdue() ([]models.Ticket, error) {
	rows, err := r.db.Query(
		`SELECT `+ticketCols+` FROM tickets
		 WHERE deadline != '' AND deadline < ? AND status NOT IN (?, ?, ?)
		 ORDER BY deadline ASC`,
		todayStr(), models.StatusResolved, models.StatusClosed, models.StatusInvalid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Ticket{}
	for rows.Next() {
		t, err := scanTicket(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := r.attachUsers(out); err != nil {
		return nil, err
	}
	return out, nil
}

// ---- history ----

func (r *TicketRepo) CreateHistory(h *models.TicketHistory) error {
	ctx := context.Background()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	id, err := nextID(ctx, tx, "ticket_histories")
	if err != nil {
		return err
	}
	h.ID = id
	h.CreatedAt = time.Now().UTC()
	_, err = tx.ExecContext(ctx,
		`INSERT INTO ticket_histories
		 (id, ticket_id, title, customer, source, status, priority, deadline, assignee_id,
		  description, tags, stakeholder_ids, editor_id, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		h.ID, h.TicketID, h.Title, h.Customer, h.Source, h.Status, h.Priority,
		h.Deadline, h.AssigneeID, h.Description, h.Tags, h.StakeholderIDs,
		h.EditorID, h.CreatedAt)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func scanHistory(s interface{ Scan(...any) error }) (*models.TicketHistory, error) {
	var h models.TicketHistory
	var assigneeID sql.NullInt64
	err := s.Scan(&h.ID, &h.TicketID, &h.Title, &h.Customer, &h.Source, &h.Status,
		&h.Priority, &h.Deadline, &assigneeID, &h.Description, &h.Tags,
		&h.StakeholderIDs, &h.EditorID, &h.CreatedAt)
	if err != nil {
		return nil, err
	}
	if assigneeID.Valid {
		id := uint(assigneeID.Int64)
		h.AssigneeID = &id
	}
	return &h, nil
}

const historyCols = `id, ticket_id, title, customer, source, status, priority, deadline,
	assignee_id, description, tags, stakeholder_ids, editor_id, created_at`

func (r *TicketRepo) History(ticketID uint) ([]models.TicketHistory, error) {
	rows, err := r.db.Query(
		"SELECT "+historyCols+" FROM ticket_histories WHERE ticket_id = ? ORDER BY id DESC", ticketID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.TicketHistory{}
	editorIDs := map[uint]bool{}
	for rows.Next() {
		h, err := scanHistory(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *h)
		editorIDs[h.EditorID] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(editorIDs) > 0 {
		users, err := usersByIDs(r.db, editorIDs)
		if err != nil {
			return nil, err
		}
		byID := map[uint]*models.User{}
		for i := range users {
			byID[users[i].ID] = &users[i]
		}
		for i := range out {
			out[i].Editor = byID[out[i].EditorID]
		}
	}
	return out, nil
}

func (r *TicketRepo) HistoryByID(id uint) (*models.TicketHistory, error) {
	return scanHistory(r.db.QueryRow("SELECT "+historyCols+" FROM ticket_histories WHERE id = ?", id))
}

// ---- comments ----

func (r *TicketRepo) AddComment(c *models.TicketComment) error {
	ctx := context.Background()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	id, err := nextID(ctx, tx, "ticket_comments")
	if err != nil {
		return err
	}
	c.ID = id
	c.CreatedAt = time.Now().UTC()
	_, err = tx.ExecContext(ctx,
		`INSERT INTO ticket_comments (id, ticket_id, author_id, body, created_at) VALUES (?, ?, ?, ?, ?)`,
		c.ID, c.TicketID, c.AuthorID, c.Body, c.CreatedAt)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func scanComment(s interface{ Scan(...any) error }) (*models.TicketComment, error) {
	var c models.TicketComment
	err := s.Scan(&c.ID, &c.TicketID, &c.AuthorID, &c.Body, &c.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

const commentCols = "id, ticket_id, author_id, body, created_at"

func (r *TicketRepo) Comments(ticketID uint) ([]models.TicketComment, error) {
	rows, err := r.db.Query(
		"SELECT "+commentCols+" FROM ticket_comments WHERE ticket_id = ? ORDER BY id ASC", ticketID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.TicketComment{}
	authorIDs := map[uint]bool{}
	for rows.Next() {
		c, err := scanComment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
		authorIDs[c.AuthorID] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(authorIDs) > 0 {
		users, err := usersByIDs(r.db, authorIDs)
		if err != nil {
			return nil, err
		}
		byID := map[uint]*models.User{}
		for i := range users {
			byID[users[i].ID] = &users[i]
		}
		for i := range out {
			out[i].Author = byID[out[i].AuthorID]
		}
	}
	return out, nil
}

func (r *TicketRepo) CommentByID(id uint) (*models.TicketComment, error) {
	c, err := scanComment(r.db.QueryRow("SELECT "+commentCols+" FROM ticket_comments WHERE id = ?", id))
	if err != nil {
		return nil, err
	}
	users, err := usersByIDs(r.db, map[uint]bool{c.AuthorID: true})
	if err != nil {
		return nil, err
	}
	if len(users) > 0 {
		c.Author = &users[0]
	}
	return c, nil
}

func (r *TicketRepo) DeleteComment(id uint) error {
	_, err := r.db.Exec("DELETE FROM ticket_comments WHERE id = ?", id)
	return err
}

// ---- stakeholders ----

func (r *TicketRepo) StakeholderIDs(ticketID uint) ([]uint, error) {
	rows, err := r.db.Query(
		"SELECT user_id FROM ticket_stakeholders WHERE ticket_id = ? ORDER BY user_id", ticketID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []uint{}
	for rows.Next() {
		var id uint
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func (r *TicketRepo) ReplaceStakeholders(ticketID uint, userIDs []uint) error {
	ctx := context.Background()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx,
		"DELETE FROM ticket_stakeholders WHERE ticket_id = ?", ticketID); err != nil {
		return err
	}
	for _, uid := range userIDs {
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO ticket_stakeholders (ticket_id, user_id) VALUES (?, ?)",
			ticketID, uid); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ---- timers ----

func scanTimer(s interface{ Scan(...any) error }) (*models.TicketTimer, error) {
	var t models.TicketTimer
	var endAt sql.NullTime
	err := s.Scan(&t.ID, &t.TicketID, &t.AssigneeID, &t.StartAt, &endAt, &t.Note)
	if err != nil {
		return nil, err
	}
	if endAt.Valid {
		t.EndAt = &endAt.Time
	}
	return &t, nil
}

const timerCols = "id, ticket_id, assignee_id, start_at, end_at, note"

func (r *TicketRepo) CreateTimer(t *models.TicketTimer) error {
	ctx := context.Background()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	id, err := nextID(ctx, tx, "ticket_timers")
	if err != nil {
		return err
	}
	t.ID = id
	t.StartAt = t.StartAt.UTC()
	_, err = tx.ExecContext(ctx,
		`INSERT INTO ticket_timers (id, ticket_id, assignee_id, start_at, end_at, note) VALUES (?, ?, ?, ?, NULL, ?)`,
		t.ID, t.TicketID, t.AssigneeID, t.StartAt, t.Note)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (r *TicketRepo) TimerByID(id uint) (*models.TicketTimer, error) {
	return scanTimer(r.db.QueryRow("SELECT "+timerCols+" FROM ticket_timers WHERE id = ?", id))
}

func (r *TicketRepo) TimersByTicket(ticketID uint) ([]models.TicketTimer, error) {
	rows, err := r.db.Query(
		"SELECT "+timerCols+" FROM ticket_timers WHERE ticket_id = ? ORDER BY start_at DESC", ticketID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.TicketTimer{}
	assigneeIDs := map[uint]bool{}
	for rows.Next() {
		t, err := scanTimer(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *t)
		assigneeIDs[t.AssigneeID] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(assigneeIDs) > 0 {
		users, err := usersByIDs(r.db, assigneeIDs)
		if err != nil {
			return nil, err
		}
		byID := map[uint]*models.User{}
		for i := range users {
			byID[users[i].ID] = &users[i]
		}
		for i := range out {
			out[i].Assignee = byID[out[i].AssigneeID]
		}
	}
	return out, nil
}

func (r *TicketRepo) ActiveTimersByUser(userID uint) ([]models.TicketTimer, error) {
	rows, err := r.db.Query(
		"SELECT "+timerCols+" FROM ticket_timers WHERE assignee_id = ? AND end_at IS NULL",
		userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.TicketTimer{}
	ticketIDs := map[uint]bool{}
	for rows.Next() {
		t, err := scanTimer(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *t)
		ticketIDs[t.TicketID] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	tickets, err := r.ticketsByIDs(ticketIDs)
	if err != nil {
		return nil, err
	}
	byID := map[uint]*models.Ticket{}
	for i := range tickets {
		byID[tickets[i].ID] = &tickets[i]
	}
	for i := range out {
		out[i].Ticket = byID[out[i].TicketID]
	}
	return out, nil
}

func (r *TicketRepo) ticketsByIDs(ids map[uint]bool) ([]models.Ticket, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	placeholders := make([]string, 0, len(ids))
	args := make([]any, 0, len(ids))
	for id := range ids {
		placeholders = append(placeholders, "?")
		args = append(args, id)
	}
	rows, err := r.db.Query("SELECT "+ticketCols+" FROM tickets WHERE id IN ("+
		strings.Join(placeholders, ",")+")", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Ticket{}
	for rows.Next() {
		t, err := scanTicket(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *t)
	}
	return out, rows.Err()
}

// TimersByUser returns the user's timers whose start time falls within [from, to).
// The stored timestamps are UTC instants; comparisons are instant-based.
func (r *TicketRepo) TimersByUser(userID uint, from, to time.Time) ([]models.TicketTimer, error) {
	rows, err := r.db.Query(
		"SELECT "+timerCols+" FROM ticket_timers WHERE assignee_id = ? ORDER BY start_at DESC",
		userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.TicketTimer{}
	ticketIDs := map[uint]bool{}
	for rows.Next() {
		t, err := scanTimer(rows)
		if err != nil {
			return nil, err
		}
		if !from.IsZero() && t.StartAt.Before(from) {
			continue
		}
		if !to.IsZero() && t.StartAt.After(to) {
			continue
		}
		out = append(out, *t)
		ticketIDs[t.TicketID] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(ticketIDs) > 0 {
		tickets, err := r.ticketsByIDs(ticketIDs)
		if err != nil {
			return nil, err
		}
		byID := map[uint]*models.Ticket{}
		for i := range tickets {
			byID[tickets[i].ID] = &tickets[i]
		}
		for i := range out {
			out[i].Ticket = byID[out[i].TicketID]
		}
	}
	return out, nil
}

func (r *TicketRepo) UpdateTimer(t *models.TicketTimer) error {
	_, err := r.db.Exec(
		"UPDATE ticket_timers SET start_at = ?, end_at = ?, note = ? WHERE id = ?",
		t.StartAt.UTC(), t.EndAt, t.Note, t.ID)
	return err
}

func (r *TicketRepo) DeleteTimer(id uint) error {
	_, err := r.db.Exec("DELETE FROM ticket_timers WHERE id = ?", id)
	return err
}

func (r *TicketRepo) StaleTimers(limitHours int) ([]models.TicketTimer, error) {
	rows, err := r.db.Query("SELECT " + timerCols + " FROM ticket_timers WHERE end_at IS NULL")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cutoff := time.Now().UTC().Add(-time.Duration(limitHours) * time.Hour)
	out := []models.TicketTimer{}
	for rows.Next() {
		t, err := scanTimer(rows)
		if err != nil {
			return nil, err
		}
		if t.StartAt.Before(cutoff) {
			out = append(out, *t)
		}
	}
	return out, rows.Err()
}
