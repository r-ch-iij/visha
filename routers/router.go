package routers

import (
	"database/sql"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"visha/controller"
	"visha/module"
	"visha/repository"
)

type Dependencies struct {
	DB     *sql.DB
	Auth   *module.AuthModule
	Meili  *module.MeiliModule
	Static string
}

func Init(deps Dependencies) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	// XSS対策: スクリプト実行を抑止するCSPヘッダ
	r.Use(func(c *gin.Context) {
		c.Header("Content-Security-Policy",
			"default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; connect-src 'self'; frame-ancestors 'none'")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Next()
	})

	users := repository.NewUserRepo(deps.DB)
	apiKeys := repository.NewAPIKeyRepo(deps.DB)
	tickets := repository.NewTicketRepo(deps.DB)
	articles := repository.NewKnowledgeRepo(deps.DB)
	templates := repository.NewTemplateRepo(deps.DB)

	authCtrl := controller.NewAuthController(users, deps.Auth)
	userCtrl := controller.NewUserController(users, apiKeys)
	ticketCtrl := controller.NewTicketController(tickets, users, templates, deps.Meili)
	timerCtrl := controller.NewTimerController(tickets, users)
	knowledgeCtrl := controller.NewKnowledgeController(articles, users, deps.Meili)
	templateCtrl := controller.NewTemplateController(templates)

	api := r.Group("/api")
	{
		api.POST("/login", authCtrl.PostLogin)

		authed := api.Group("")
		authed.Use(controller.RequireAuth(deps.Auth, users, apiKeys))
		{
			authed.GET("/auth", authCtrl.GetAuth)

			// self profile
			authed.GET("/me", userCtrl.GetMe)
			authed.PATCH("/me", userCtrl.PatchMe)
			authed.POST("/me/password", userCtrl.PostMePassword)
			authed.POST("/me/icon", userCtrl.PostIcon)
			authed.DELETE("/me/icon", userCtrl.DeleteIcon)

			// api key (名前付き・複数管理)
			authed.GET("/me/api-keys", userCtrl.GetApiKeys)
			authed.POST("/me/api-keys", userCtrl.PostCreateApiKey)
			authed.PATCH("/me/api-keys/:id", userCtrl.PatchApiKey)
			authed.POST("/me/api-keys/:id/regenerate", userCtrl.PostRegenerateApiKey)
			authed.POST("/me/api-keys/:id/toggle", userCtrl.PostToggleApiKey)
			authed.DELETE("/me/api-keys/:id", userCtrl.DeleteApiKey)

			// tickets
			authed.GET("/tickets", ticketCtrl.GetList)
			authed.POST("/tickets", ticketCtrl.PostCreate)
			authed.GET("/tickets/:id", ticketCtrl.GetView)
			authed.PATCH("/tickets/:id", ticketCtrl.PatchUpdate)
			authed.DELETE("/tickets/:id", ticketCtrl.Delete)
			authed.GET("/tickets/:id/history", ticketCtrl.GetHistory)
			authed.POST("/tickets/:id/history/:historyId/apply", ticketCtrl.PostApplyHistory)
			authed.POST("/tickets/:id/comments", ticketCtrl.PostComment)
			authed.DELETE("/comments/:commentId", ticketCtrl.DeleteComment)
			authed.POST("/comments/search", ticketCtrl.PostCommentSearch)

			// timers
			authed.POST("/tickets/:id/timer/toggle", timerCtrl.Toggle)
			authed.GET("/tickets/:id/timer", timerCtrl.GetByTicket)
			authed.GET("/tickets/:id/timer/status", timerCtrl.GetStatus)
			authed.GET("/me/timers", timerCtrl.GetMyList)
			authed.GET("/me/doing", timerCtrl.GetMyDoing)
			authed.PATCH("/timers/:timerId", timerCtrl.Update)
			authed.DELETE("/timers/:timerId", timerCtrl.Delete)

			// knowledge
			authed.GET("/knowledge", knowledgeCtrl.GetList)
			authed.POST("/knowledge", knowledgeCtrl.PostCreate)
			authed.GET("/knowledge/:id", knowledgeCtrl.GetView)
			authed.PATCH("/knowledge/:id", knowledgeCtrl.PatchUpdate)
			authed.DELETE("/knowledge/:id", knowledgeCtrl.Delete)
			authed.POST("/knowledge/search", knowledgeCtrl.PostSearch)

			// templates (list/use for all authenticated, manage for admin)
			authed.GET("/templates", templateCtrl.GetList)

			// dashboard
			authed.GET("/dashboard", ticketCtrl.GetDashboard)

			// admin
			admin := authed.Group("")
			admin.Use(controller.RequireAdmin())
			{
				admin.GET("/users", userCtrl.GetList)
				admin.POST("/users", userCtrl.PostAdd)
				admin.PATCH("/users/:id", userCtrl.PatchUser)
				admin.POST("/users/:id/password", userCtrl.PostResetPassword)

				admin.POST("/templates", templateCtrl.PostCreate)
				admin.PATCH("/templates/:id", templateCtrl.PatchUpdate)
				admin.DELETE("/templates/:id", templateCtrl.Delete)
				admin.GET("/templates/:id/versions", templateCtrl.GetVersions)
			}
		}
	}

	// static files (Vue build output)
	if deps.Static != "" {
		// user icons — <img>タグはカスタムヘッダを送れないため認証不要で配信する
		// (IDから固定パスを引くだけで、機密情報は含まない)
		r.GET("/api/icon/:id", userCtrl.GetIcon)
		r.NoRoute(func(c *gin.Context) {
			if c.Request.Method != http.MethodGet {
				c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "not found"})
				return
			}
			path := filepath.Join(deps.Static, c.Request.URL.Path)
			if fileExists(path) {
				c.File(path)
				return
			}
			// SPA fallback
			c.File(filepath.Join(deps.Static, "index.html"))
		})
	}
	return r
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
