package controller

import (
	"time"

	"github.com/gin-gonic/gin"
	"visha/models"
	"visha/module"
	"visha/repository"
)

type TimerController struct {
	BaseController
	tickets *repository.TicketRepo
	users   *repository.UserRepo
}

func NewTimerController(tickets *repository.TicketRepo, users *repository.UserRepo) *TimerController {
	return &TimerController{tickets: tickets, users: users}
}

func (t *TimerController) currentUser(c *gin.Context) (*models.User, error) {
	claims := c.MustGet("claims").(*module.Claims)
	return t.users.ByID(claims.UserID)
}

// Toggle starts a new timer if none is running for the ticket, otherwise stops the running one.
func (t *TimerController) Toggle(c *gin.Context) {
	id := parseID(c.Param("id"))
	if id == 0 {
		t.fail(c, 400, "invalid id")
		return
	}
	if _, err := t.tickets.ByID(id, false); err != nil {
		t.fail(c, 404, "チケットが見つかりません")
		return
	}
	user, _ := t.currentUser(c)
	active, err := t.tickets.ActiveTimersByUser(user.ID)
	if err != nil {
		t.fail(c, 500, "タイマーの取得に失敗しました")
		return
	}
	// stop the running timer on this ticket (or any active timer if it's the same ticket)
	for i := range active {
		if active[i].TicketID == id {
			now := time.Now()
			active[i].EndAt = &now
			if err := t.tickets.UpdateTimer(&active[i]); err != nil {
				t.fail(c, 500, "タイマーの停止に失敗しました")
				return
			}
			t.okData(c, gin.H{"running": false, "timer": active[i]})
			return
		}
	}
	timer := &models.TicketTimer{
		TicketID:   id,
		AssigneeID: user.ID,
		StartAt:    time.Now(),
	}
	if err := t.tickets.CreateTimer(timer); err != nil {
		t.fail(c, 500, "タイマーの開始に失敗しました")
		return
	}
	t.okData(c, gin.H{"running": true, "timer": timer})
}

func (t *TimerController) GetByTicket(c *gin.Context) {
	id := parseID(c.Param("id"))
	if id == 0 {
		t.fail(c, 400, "invalid id")
		return
	}
	timers, err := t.tickets.TimersByTicket(id)
	if err != nil {
		t.fail(c, 500, "タイマーの取得に失敗しました")
		return
	}
	t.okData(c, timers)
}

func (t *TimerController) GetStatus(c *gin.Context) {
	id := parseID(c.Param("id"))
	if id == 0 {
		t.fail(c, 400, "invalid id")
		return
	}
	user, _ := t.currentUser(c)
	active, _ := t.tickets.ActiveTimersByUser(user.ID)
	for i := range active {
		if active[i].TicketID == id {
			t.okData(c, gin.H{"running": true, "timer": active[i]})
			return
		}
	}
	t.okData(c, gin.H{"running": false, "timer": nil})
}

func (t *TimerController) GetMyDoing(c *gin.Context) {
	user, _ := t.currentUser(c)
	active, err := t.tickets.ActiveTimersByUser(user.ID)
	if err != nil {
		t.fail(c, 500, "タイマーの取得に失敗しました")
		return
	}
	t.okData(c, active)
}

func (t *TimerController) GetMyList(c *gin.Context) {
	user, _ := t.currentUser(c)
	fromStr := c.Query("from")
	toStr := c.Query("to")
	var from, to time.Time
	if fromStr != "" {
		d, err := time.ParseInLocation("2006-01-02", fromStr, time.Local)
		if err != nil {
			t.fail(c, 400, "from は YYYY-MM-DD 形式で指定してください")
			return
		}
		from = d
	}
	if toStr != "" {
		d, err := time.ParseInLocation("2006-01-02", toStr, time.Local)
		if err != nil {
			t.fail(c, 400, "to は YYYY-MM-DD 形式で指定してください")
			return
		}
		to = d.Add(24*time.Hour - time.Second)
	}
	if to.IsZero() {
		to = time.Now()
	}
	timers, err := t.tickets.TimersByUser(user.ID, from, to)
	if err != nil {
		t.fail(c, 500, "タイマーの取得に失敗しました")
		return
	}
	t.okData(c, timers)
}

type timerUpdateRequest struct {
	EndAt *time.Time `json:"endAt"`
	Note  string     `json:"note"`
}

func (t *TimerController) Update(c *gin.Context) {
	id := parseID(c.Param("timerId"))
	if id == 0 {
		t.fail(c, 400, "invalid id")
		return
	}
	timer, err := t.tickets.TimerByID(id)
	if err != nil {
		t.fail(c, 404, "タイマーが見つかりません")
		return
	}
	user, _ := t.currentUser(c)
	if timer.AssigneeID != user.ID && user.Role != models.RoleAdmin {
		t.fail(c, 403, "権限がありません")
		return
	}
	var req timerUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		t.fail(c, 400, "invalid request")
		return
	}
	if req.EndAt != nil {
		timer.EndAt = req.EndAt
	}
	if req.Note != "" {
		timer.Note = req.Note
	}
	if err := t.tickets.UpdateTimer(timer); err != nil {
		t.fail(c, 500, "更新に失敗しました")
		return
	}
	t.okData(c, timer)
}

func (t *TimerController) Delete(c *gin.Context) {
	id := parseID(c.Param("timerId"))
	if id == 0 {
		t.fail(c, 400, "invalid id")
		return
	}
	timer, err := t.tickets.TimerByID(id)
	if err != nil {
		t.fail(c, 404, "タイマーが見つかりません")
		return
	}
	user, _ := t.currentUser(c)
	if timer.AssigneeID != user.ID && user.Role != models.RoleAdmin {
		t.fail(c, 403, "権限がありません")
		return
	}
	if err := t.tickets.DeleteTimer(id); err != nil {
		t.fail(c, 500, "削除に失敗しました")
		return
	}
	t.ok(c, gin.H{})
}
