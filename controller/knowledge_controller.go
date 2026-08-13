package controller

import (
	"strings"

	"github.com/gin-gonic/gin"
	"visha/models"
	"visha/module"
	"visha/repository"
)

type KnowledgeController struct {
	BaseController
	articles *repository.KnowledgeRepo
	users    *repository.UserRepo
	meili    *module.MeiliModule
}

func NewKnowledgeController(articles *repository.KnowledgeRepo, users *repository.UserRepo, meili *module.MeiliModule) *KnowledgeController {
	return &KnowledgeController{articles: articles, users: users, meili: meili}
}

func (k *KnowledgeController) currentUser(c *gin.Context) (*models.User, error) {
	claims := c.MustGet("claims").(*module.Claims)
	return k.users.ByID(claims.UserID)
}

type articlePayload struct {
	Title string   `json:"title"`
	Body  string   `json:"body"`
	Tags  []string `json:"tags"`
}

func (k *KnowledgeController) PostCreate(c *gin.Context) {
	var req articlePayload
	if err := c.ShouldBindJSON(&req); err != nil {
		k.fail(c, 400, "invalid request")
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		k.fail(c, 400, "タイトルを指定してください")
		return
	}
	user, _ := k.currentUser(c)
	article := &models.KnowledgeArticle{
		Title:    req.Title,
		Body:     req.Body,
		Tags:     models.JoinTags(req.Tags),
		AuthorID: user.ID,
	}
	if err := k.articles.Create(article); err != nil {
		k.fail(c, 500, "記事の作成に失敗しました")
		return
	}
	_ = k.meili.IndexArticle(article.ID, article.Title, article.Body, models.SplitTags(article.Tags))
	created, _ := k.articles.ByID(article.ID, true)
	k.okData(c, created)
}

func (k *KnowledgeController) GetList(c *gin.Context) {
	f := repository.KnowledgeFilter{
		Keyword: c.Query("q"),
		Tag:     c.Query("tag"),
		Page:    atoi(c.Query("page")),
		PerPage: atoi(c.Query("perPage")),
	}
	articles, total, err := k.articles.List(f)
	if err != nil {
		k.fail(c, 500, "記事の一覧を取得できませんでした")
		return
	}
	type articleJSON struct {
		models.KnowledgeArticle
		Tags []string `json:"tags"`
	}
	out := make([]articleJSON, 0, len(articles))
	for _, a := range articles {
		out = append(out, articleJSON{KnowledgeArticle: a, Tags: models.SplitTags(a.Tags)})
	}
	k.okData(c, gin.H{"articles": out, "total": total})
}

func (k *KnowledgeController) GetView(c *gin.Context) {
	id := parseID(c.Param("id"))
	if id == 0 {
		k.fail(c, 400, "invalid id")
		return
	}
	article, err := k.articles.ByID(id, true)
	if err != nil {
		k.fail(c, 404, "記事が見つかりません")
		return
	}
	k.okData(c, gin.H{"article": article, "tags": models.SplitTags(article.Tags)})
}

func (k *KnowledgeController) PatchUpdate(c *gin.Context) {
	id := parseID(c.Param("id"))
	if id == 0 {
		k.fail(c, 400, "invalid id")
		return
	}
	article, err := k.articles.ByID(id, false)
	if err != nil {
		k.fail(c, 404, "記事が見つかりません")
		return
	}
	var req articlePayload
	if err := c.ShouldBindJSON(&req); err != nil {
		k.fail(c, 400, "invalid request")
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		k.fail(c, 400, "タイトルを指定してください")
		return
	}
	article.Title = req.Title
	article.Body = req.Body
	article.Tags = models.JoinTags(req.Tags)
	if err := k.articles.Update(article); err != nil {
		k.fail(c, 500, "更新に失敗しました")
		return
	}
	_ = k.meili.IndexArticle(article.ID, article.Title, article.Body, models.SplitTags(article.Tags))
	updated, _ := k.articles.ByID(id, true)
	k.okData(c, updated)
}

func (k *KnowledgeController) Delete(c *gin.Context) {
	id := parseID(c.Param("id"))
	if id == 0 {
		k.fail(c, 400, "invalid id")
		return
	}
	if _, err := k.articles.ByID(id, false); err != nil {
		k.fail(c, 404, "記事が見つかりません")
		return
	}
	if err := k.articles.Delete(id); err != nil {
		k.fail(c, 500, "削除に失敗しました")
		return
	}
	_ = k.meili.DeleteArticle(id)
	k.ok(c, gin.H{})
}

type searchRequest struct {
	Query string `json:"q"`
	Limit int    `json:"limit"`
}

func (k *KnowledgeController) PostSearch(c *gin.Context) {
	var req searchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		k.fail(c, 400, "invalid request")
		return
	}
	req.Query = strings.TrimSpace(req.Query)
	if req.Query == "" {
		k.okData(c, gin.H{"hits": []module.SearchHit{}, "enabled": k.meili.Enabled()})
		return
	}
	if !k.meili.Enabled() {
		k.okData(c, gin.H{"hits": []module.SearchHit{}, "enabled": false, "message": "Meilisearchが起動していません"})
		return
	}
	result, err := k.meili.Search(req.Query, req.Limit)
	if err != nil {
		k.fail(c, 500, "検索に失敗しました: "+err.Error())
		return
	}
	k.okData(c, gin.H{"hits": result.Hits, "enabled": true})
}
