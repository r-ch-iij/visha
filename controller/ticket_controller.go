package controller

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"visha/models"
	"visha/module"
	"visha/repository"
)

type TicketController struct {
	BaseController
	tickets   *repository.TicketRepo
	users     *repository.UserRepo
	templates *repository.TemplateRepo
	meili     *module.MeiliModule
}

func NewTicketController(tickets *repository.TicketRepo, users *repository.UserRepo, templates *repository.TemplateRepo, meili *module.MeiliModule) *TicketController {
	return &TicketController{tickets: tickets, users: users, templates: templates, meili: meili}
}

type ticketPayload struct {
	Title           string   `json:"title"`
	Customer        string   `json:"customer"`
	Source          string   `json:"source"`
	Status          string   `json:"status"`
	Priority        string   `json:"priority"`
	Deadline        string   `json:"deadline"`
	AssigneeID      *uint    `json:"assigneeId"`
	Description     string   `json:"description"`
	Tags            []string `json:"tags"`
	StakeholderIDs  []uint   `json:"stakeholderIds"`
	TemplateID      *uint    `json:"templateId"`
	TemplateVersion int      `json:"templateVersion"`
}

func (t *TicketController) currentUser(c *gin.Context) (*models.User, error) {
	claims := c.MustGet("claims").(*module.Claims)
	return t.users.ByID(claims.UserID)
}

func normalizePayload(p *ticketPayload) bool {
	p.Title = strings.TrimSpace(p.Title)
	if p.Status == "" {
		p.Status = models.StatusNew
	}
	if p.Priority == "" {
		p.Priority = models.PriorityNormal
	}
	if !models.IsValidStatus(p.Status) || !models.IsValidPriority(p.Priority) {
		return false
	}
	if p.Deadline != "" {
		if _, err := time.Parse("2006-01-02", p.Deadline); err != nil {
			return false
		}
	}
	return true
}

func (t *TicketController) PostCreate(c *gin.Context) {
	var req ticketPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		t.fail(c, 400, "invalid request")
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		t.fail(c, 400, "件名を設定してください")
		return
	}
	if !normalizePayload(&req) {
		t.fail(c, 400, "ステータス・優先度・期限の形式が不正です")
		return
	}
	user, _ := t.currentUser(c)
	ticket := &models.Ticket{
		Title:          req.Title,
		Customer:       strings.TrimSpace(req.Customer),
		Source:         strings.TrimSpace(req.Source),
		Status:         req.Status,
		Priority:       req.Priority,
		Deadline:       req.Deadline,
		AssigneeID:     req.AssigneeID,
		CreatorID:      user.ID,
		Description:    req.Description,
		Tags:           models.JoinTags(req.Tags),
		TemplateID:     req.TemplateID,
		TemplateVer:    req.TemplateVersion,
	}
	if err := t.tickets.Create(ticket); err != nil {
		t.fail(c, 500, "チケットの作成に失敗しました")
		return
	}
	if models.IsClosedStatus(ticket.Status) {
		now := time.Now()
		ticket.ClosedAt = &now
		if err := t.tickets.Update(ticket); err != nil {
			t.fail(c, 500, "チケットの作成に失敗しました")
			return
		}
	}
	if err := t.tickets.ReplaceStakeholders(ticket.ID, req.StakeholderIDs); err != nil {
		t.fail(c, 500, "関係者の保存に失敗しました")
		return
	}
	// initial history snapshot (the state at creation)
	if err := t.snapshot(ticket, user); err != nil {
		t.fail(c, 500, "履歴の保存に失敗しました")
		return
	}
	created, _ := t.tickets.ByID(ticket.ID, true)
	t.okData(c, ticketJSONOf(*created))
}

func (t *TicketController) GetView(c *gin.Context) {
	id := parseID(c.Param("id"))
	if id == 0 {
		t.fail(c, 400, "invalid id")
		return
	}
	ticket, err := t.tickets.ByID(id, true)
	if err != nil {
		t.fail(c, 404, "チケットが見つかりません")
		return
	}
	comments, _ := t.tickets.Comments(id)
	timers, _ := t.tickets.TimersByTicket(id)
	template := t.templateInfo(ticket)
	t.okData(c, gin.H{"ticket": ticketJSONOf(*ticket), "comments": comments, "timers": timers, "template": template})
}

// templateInfo resolves the template name for the ticket's recorded
// (templateId, version) reference. Falls back to the current template name
// if the version snapshot no longer exists (e.g. template deleted).
func (t *TicketController) templateInfo(ticket *models.Ticket) *gin.H {
	if ticket.TemplateID == nil {
		return nil
	}
	id, ver := *ticket.TemplateID, ticket.TemplateVer
	if name := t.templateName(id, ver); name != "" {
		return &gin.H{"id": id, "version": ver, "name": name}
	}
	return &gin.H{"id": id, "version": ver, "name": ""}
}

func (t *TicketController) templateName(templateID uint, version int) string {
	if v, err := t.templates.VersionBy(templateID, version); err == nil {
		return v.Name
	}
	if tmpl, err := t.templates.ByID(templateID); err == nil && tmpl.Version == version {
		return tmpl.Name
	}
	if tmpl, err := t.templates.ByID(templateID); err == nil {
		return tmpl.Name
	}
	return ""
}

func (t *TicketController) PatchUpdate(c *gin.Context) {
	id := parseID(c.Param("id"))
	if id == 0 {
		t.fail(c, 400, "invalid id")
		return
	}
	ticket, err := t.tickets.ByID(id, false)
	if err != nil {
		t.fail(c, 404, "チケットが見つかりません")
		return
	}
	var req ticketPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		t.fail(c, 400, "invalid request")
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		t.fail(c, 400, "件名を設定してください")
		return
	}
	if !normalizePayload(&req) {
		t.fail(c, 400, "ステータス・優先度・期限の形式が不正です")
		return
	}
	user, _ := t.currentUser(c)

	// record the state before the change
	if err := t.snapshot(ticket, user); err != nil {
		t.fail(c, 500, "履歴の保存に失敗しました")
		return
	}

	ticket.Title = req.Title
	ticket.Customer = strings.TrimSpace(req.Customer)
	ticket.Source = strings.TrimSpace(req.Source)
	ticket.Status = req.Status
	ticket.Priority = req.Priority
	ticket.Deadline = req.Deadline
	ticket.AssigneeID = req.AssigneeID
	ticket.Description = req.Description
	ticket.Tags = models.JoinTags(req.Tags)
	if req.TemplateID != nil {
		ticket.TemplateID = req.TemplateID
		ticket.TemplateVer = req.TemplateVersion
	}
	if models.IsClosedStatus(req.Status) && ticket.ClosedAt == nil {
		now := time.Now()
		ticket.ClosedAt = &now
	}
	if !models.IsClosedStatus(req.Status) {
		ticket.ClosedAt = nil
	}
	if err := t.tickets.Update(ticket); err != nil {
		t.fail(c, 500, "更新に失敗しました")
		return
	}
	if err := t.tickets.ReplaceStakeholders(id, req.StakeholderIDs); err != nil {
		t.fail(c, 500, "関係者の保存に失敗しました")
		return
	}
	updated, _ := t.tickets.ByID(id, true)
	t.okData(c, ticketJSONOf(*updated))
}

func (t *TicketController) Delete(c *gin.Context) {
	id := parseID(c.Param("id"))
	if id == 0 {
		t.fail(c, 400, "invalid id")
		return
	}
	if err := t.tickets.Delete(id); err != nil {
		t.fail(c, 500, "削除に失敗しました")
		return
	}
	// 検索インデックスから対応ログを削除する
	_ = t.meili.DeleteCommentsByTicket(id)
	t.ok(c, gin.H{})
}

// snapshot stores the current ticket state as a history row.
func (t *TicketController) snapshot(ticket *models.Ticket, editor *models.User) error {
	ids, err := t.tickets.StakeholderIDs(ticket.ID)
	if err != nil {
		return err
	}
	h := &models.TicketHistory{
		TicketID:       ticket.ID,
		Title:          ticket.Title,
		Customer:       ticket.Customer,
		Source:         ticket.Source,
		Status:         ticket.Status,
		Priority:       ticket.Priority,
		Deadline:       ticket.Deadline,
		AssigneeID:     ticket.AssigneeID,
		Description:    ticket.Description,
		Tags:           ticket.Tags,
		StakeholderIDs: models.IDsToCSV(ids),
		EditorID:       editor.ID,
	}
	return t.tickets.CreateHistory(h)
}

// ---- history & restore ----

func (t *TicketController) GetHistory(c *gin.Context) {
	id := parseID(c.Param("id"))
	if id == 0 {
		t.fail(c, 400, "invalid id")
		return
	}
	hs, err := t.tickets.History(id)
	if err != nil {
		t.fail(c, 500, "履歴の取得に失敗しました")
		return
	}
	// expose tags and stakeholder ids as arrays
	type historyJSON struct {
		models.TicketHistory
		Tags           []string `json:"tags"`
		StakeholderIDs []uint   `json:"stakeholderIds"`
	}
	out := make([]historyJSON, 0, len(hs))
	for _, h := range hs {
		out = append(out, historyJSON{
			TicketHistory:  h,
			Tags:           models.SplitTags(h.Tags),
			StakeholderIDs: models.CSVToIDs(h.StakeholderIDs),
		})
	}
	t.okData(c, out)
}

func (t *TicketController) PostApplyHistory(c *gin.Context) {
	id := parseID(c.Param("id"))
	hid := parseID(c.Param("historyId"))
	if id == 0 || hid == 0 {
		t.fail(c, 400, "invalid id")
		return
	}
	ticket, err := t.tickets.ByID(id, false)
	if err != nil {
		t.fail(c, 404, "チケットが見つかりません")
		return
	}
	h, err := t.tickets.HistoryByID(hid)
	if err != nil || h.TicketID != id {
		t.fail(c, 404, "履歴が見つかりません")
		return
	}
	user, _ := t.currentUser(c)
	if err := t.snapshot(ticket, user); err != nil {
		t.fail(c, 500, "履歴の保存に失敗しました")
		return
	}
	ticket.Title = h.Title
	ticket.Customer = h.Customer
	ticket.Source = h.Source
	ticket.Status = h.Status
	ticket.Priority = h.Priority
	ticket.Deadline = h.Deadline
	ticket.AssigneeID = h.AssigneeID
	ticket.Description = h.Description
	ticket.Tags = h.Tags
	if err := t.tickets.Update(ticket); err != nil {
		t.fail(c, 500, "復元に失敗しました")
		return
	}
	if err := t.tickets.ReplaceStakeholders(id, models.CSVToIDs(h.StakeholderIDs)); err != nil {
		t.fail(c, 500, "関係者の復元に失敗しました")
		return
	}
	updated, _ := t.tickets.ByID(id, true)
	t.okData(c, ticketJSONOf(*updated))
}

// ---- comments ----

type commentRequest struct {
	Body string `json:"body"`
}

func (t *TicketController) PostComment(c *gin.Context) {
	id := parseID(c.Param("id"))
	if id == 0 {
		t.fail(c, 400, "invalid id")
		return
	}
	var req commentRequest
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Body) == "" {
		t.fail(c, 400, "コメントを入力してください")
		return
	}
	user, _ := t.currentUser(c)
	comment := &models.TicketComment{
		TicketID: id,
		AuthorID: user.ID,
		Body:     strings.TrimSpace(req.Body),
	}
	if err := t.tickets.AddComment(comment); err != nil {
		t.fail(c, 500, "コメントの追加に失敗しました")
		return
	}
	created, _ := t.tickets.CommentByID(comment.ID)
	// 対応ログを検索インデックスへ同期する
	if ticket, err := t.tickets.ByID(id, false); err == nil {
		_ = t.meili.IndexComment(module.CommentDoc{
			ID:          created.ID,
			TicketID:    id,
			TicketTitle: ticket.Title,
			Body:        created.Body,
			AuthorName:  created.Author.DisplayName,
			CreatedAt:   created.CreatedAt.Unix(),
		})
	}
	t.okData(c, created)
}

func (t *TicketController) DeleteComment(c *gin.Context) {
	cid := parseID(c.Param("commentId"))
	if cid == 0 {
		t.fail(c, 400, "invalid id")
		return
	}
	comment, err := t.tickets.CommentByID(cid)
	if err != nil {
		t.fail(c, 404, "コメントが見つかりません")
		return
	}
	user, _ := t.currentUser(c)
	if comment.AuthorID != user.ID && user.Role != models.RoleAdmin {
		t.fail(c, 403, "権限がありません")
		return
	}
	if err := t.tickets.DeleteComment(cid); err != nil {
		t.fail(c, 500, "削除に失敗しました")
		return
	}
	_ = t.meili.DeleteCommentDoc(cid)
	t.ok(c, gin.H{})
}

// PostCommentSearch fuzzy-searches ticket comments (対応ログ).
func (t *TicketController) PostCommentSearch(c *gin.Context) {
	var req struct {
		Query string `json:"q"`
		Limit int    `json:"limit"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		t.fail(c, 400, "invalid request")
		return
	}
	req.Query = strings.TrimSpace(req.Query)
	if req.Query == "" {
		t.okData(c, gin.H{"hits": []module.CommentSearchHit{}, "enabled": t.meili.Enabled()})
		return
	}
	if !t.meili.Enabled() {
		t.okData(c, gin.H{"hits": []module.CommentSearchHit{}, "enabled": false, "message": "Meilisearchが起動していません"})
		return
	}
	hits, err := t.meili.SearchComments(req.Query, req.Limit)
	if err != nil {
		t.fail(c, 500, "検索に失敗しました: "+err.Error())
		return
	}
	t.okData(c, gin.H{"hits": hits, "enabled": true})
}

// ticketJSON wraps a ticket with its tags exposed as an array.
type ticketJSON struct {
	models.Ticket
	Tags []string `json:"tags"`
}

func ticketJSONOf(t models.Ticket) ticketJSON {
	return ticketJSON{Ticket: t, Tags: models.SplitTags(t.Tags)}
}

// ---- search / list ----

func (t *TicketController) GetList(c *gin.Context) {
	q := c.Query("q")
	f := repository.TicketFilter{
		Status:        c.Query("status"),
		Priority:      c.Query("priority"),
		Tag:           c.Query("tag"),
		Keyword:       q,
		Page:          atoi(c.Query("page")),
		PerPage:       atoi(c.Query("perPage")),
	}
	if assignee := c.Query("assignee"); assignee != "" && assignee != "all" {
		if aid := parseID(assignee); aid != 0 {
			f.Assignee = &aid
		}
	}
	if c.Query("mine") == "1" {
		user, _ := t.currentUser(c)
		f.Mine = true
		f.CurrentUserID = user.ID
	}
	tickets, total, err := t.tickets.List(f)
	if err != nil {
		t.fail(c, 500, "一覧の取得に失敗しました")
		return
	}
	out := make([]ticketJSON, 0, len(tickets))
	for _, tk := range tickets {
		out = append(out, ticketJSONOf(tk))
	}
	t.okData(c, gin.H{"tickets": out, "total": total})
}

// ---- dashboard ----

func (t *TicketController) GetDashboard(c *gin.Context) {
	user, _ := t.currentUser(c)

	myOpen := []models.Ticket{}
	tickets2, _, err2 := t.tickets.List(repository.TicketFilter{
		Assignee: &user.ID,
		Page:     1,
		PerPage:  100,
	})
	if err2 == nil {
		for _, tk := range tickets2 {
			if !models.IsClosedStatus(tk.Status) && tk.Status != models.StatusResolved {
				myOpen = append(myOpen, tk)
			}
		}
	}
	overdue, _ := t.tickets.Overdue()
	if overdue == nil {
		overdue = []models.Ticket{}
	}
	counts, _ := t.tickets.StatusCounts()
	active, _ := t.tickets.ActiveTimersByUser(user.ID)
	if active == nil {
		active = []models.TicketTimer{}
	}

	from := time.Now().Truncate(24 * time.Hour)
	to := from.Add(24 * time.Hour)
	timers, _ := t.tickets.TimersByUser(user.ID, from, to)
	var todaySeconds int64
	for _, tm := range timers {
		end := tm.EndAt
		if end == nil {
			now := time.Now()
			end = &now
		}
		todaySeconds += int64(end.Sub(tm.StartAt).Seconds())
	}

	t.okData(c, gin.H{
		"myOpen":        myOpen,
		"overdue":       overdue,
		"statusCounts":  counts,
		"todaySeconds":  todaySeconds,
		"activeTimers":  active,
	})
}

func atoi(s string) int {
	n := parseID(s)
	return int(n)
}
