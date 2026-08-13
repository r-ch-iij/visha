package controller

import (
	"strings"

	"github.com/gin-gonic/gin"
	"visha/models"
	"visha/repository"
)

type TemplateController struct {
	BaseController
	templates *repository.TemplateRepo
}

func NewTemplateController(templates *repository.TemplateRepo) *TemplateController {
	return &TemplateController{templates: templates}
}

type templatePayload struct {
	Name  string   `json:"name"`
	Title string   `json:"title"`
	Body  string   `json:"body"`
	Tags  []string `json:"tags"`
}

func (t *TemplateController) GetList(c *gin.Context) {
	templates, err := t.templates.List()
	if err != nil {
		t.fail(c, 500, "テンプレートの取得に失敗しました")
		return
	}
	out := make([]templateJSON, 0, len(templates))
	for _, tm := range templates {
		out = append(out, templateJSON{TicketTemplate: tm, Tags: models.SplitTags(tm.Tags)})
	}
	t.okData(c, out)
}

func (t *TemplateController) PostCreate(c *gin.Context) {
	var req templatePayload
	if err := c.ShouldBindJSON(&req); err != nil {
		t.fail(c, 400, "invalid request")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		t.fail(c, 400, "テンプレート名を指定してください")
		return
	}
	template := &models.TicketTemplate{
		Name:    req.Name,
		Title:   strings.TrimSpace(req.Title),
		Body:    req.Body,
		Tags:    models.JoinTags(req.Tags),
		Version: 1,
	}
	if err := t.templates.Create(template); err != nil {
		t.fail(c, 500, "テンプレートの作成に失敗しました")
		return
	}
	created, _ := t.templates.ByID(template.ID)
	t.okData(c, templateJSON{TicketTemplate: *created, Tags: models.SplitTags(created.Tags)})
}

func (t *TemplateController) PatchUpdate(c *gin.Context) {
	id := parseID(c.Param("id"))
	if id == 0 {
		t.fail(c, 400, "invalid id")
		return
	}
	template, err := t.templates.ByID(id)
	if err != nil {
		t.fail(c, 404, "テンプレートが見つかりません")
		return
	}
	var req templatePayload
	if err := c.ShouldBindJSON(&req); err != nil {
		t.fail(c, 400, "invalid request")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		t.fail(c, 400, "テンプレート名を指定してください")
		return
	}
	// 変更前の状態をバージョン履歴として保存し、バージョンをインクリメントする
	if err := t.templates.SaveVersionSnapshot(template); err != nil {
		t.fail(c, 500, "バージョン履歴の保存に失敗しました")
		return
	}
	template.Name = req.Name
	template.Title = strings.TrimSpace(req.Title)
	template.Body = req.Body
	template.Tags = models.JoinTags(req.Tags)
	template.Version++
	if err := t.templates.Update(template); err != nil {
		t.fail(c, 500, "更新に失敗しました")
		return
	}
	updated, _ := t.templates.ByID(id)
	t.okData(c, templateJSON{TicketTemplate: *updated, Tags: models.SplitTags(updated.Tags)})
}

// GetVersions returns the version history of a template (newest first).
func (t *TemplateController) GetVersions(c *gin.Context) {
	id := parseID(c.Param("id"))
	if id == 0 {
		t.fail(c, 400, "invalid id")
		return
	}
	if _, err := t.templates.ByID(id); err != nil {
		t.fail(c, 404, "テンプレートが見つかりません")
		return
	}
	versions, err := t.templates.Versions(id)
	if err != nil {
		t.fail(c, 500, "バージョン履歴の取得に失敗しました")
		return
	}
	type versionJSON struct {
		models.TemplateVersion
		Tags []string `json:"tags"`
	}
	out := make([]versionJSON, 0, len(versions))
	for _, v := range versions {
		out = append(out, versionJSON{TemplateVersion: v, Tags: models.SplitTags(v.Tags)})
	}
	t.okData(c, out)
}

func (t *TemplateController) Delete(c *gin.Context) {
	id := parseID(c.Param("id"))
	if id == 0 {
		t.fail(c, 400, "invalid id")
		return
	}
	if _, err := t.templates.ByID(id); err != nil {
		t.fail(c, 404, "テンプレートが見つかりません")
		return
	}
	if err := t.templates.Delete(id); err != nil {
		t.fail(c, 500, "削除に失敗しました")
		return
	}
	t.ok(c, gin.H{})
}

type templateJSON struct {
	models.TicketTemplate
	Tags []string `json:"tags"`
}
