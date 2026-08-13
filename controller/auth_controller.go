package controller

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"visha/models"
	"visha/module"
	"visha/repository"
)

type AuthController struct {
	BaseController
	users *repository.UserRepo
	auth  *module.AuthModule
}

func NewAuthController(users *repository.UserRepo, auth *module.AuthModule) *AuthController {
	return &AuthController{users: users, auth: auth}
}

type loginRequest struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

func (a *AuthController) PostLogin(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Name == "" || req.Password == "" {
		a.fail(c, http.StatusBadRequest, "name と password を指定してください")
		return
	}
	user, err := a.users.ByName(req.Name)
	if err != nil {
		a.fail(c, http.StatusUnauthorized, "名前またはパスワードが違います")
		return
	}
	ok, err := module.VerifyPassword(user.PasswordHash, req.Password)
	if err != nil || !ok {
		a.fail(c, http.StatusUnauthorized, "名前またはパスワードが違います")
		return
	}
	// 旧bcryptハッシュはログイン成功時にArgon2idへ自動移行
	if module.NeedsRehash(user.PasswordHash) {
		if newHash, err := module.HashPassword(req.Password); err == nil {
			user.PasswordHash = newHash
			_ = a.users.Update(user)
		}
	}
	token, err := a.auth.Issue(user.ID, user.Role, user.DisplayName, user.Name)
	if err != nil {
		a.fail(c, http.StatusInternalServerError, "トークン生成に失敗しました")
		return
	}
	a.ok(c, gin.H{"token": token, "user": user})
}

func (a *AuthController) GetAuth(c *gin.Context) {
	claims := c.MustGet("claims").(*module.Claims)
	user, err := a.users.ByID(claims.UserID)
	if err != nil {
		a.fail(c, http.StatusUnauthorized, "unknown user")
		return
	}
	a.okData(c, user)
}

// RequireAuth is a gin middleware that authenticates requests.
// Accepted credentials:
//   - JWT via X-Access-Token (or Authorization: Bearer)
//   - API key via X-API-Key (or X-Access-Token when it is not a JWT)
// API key authentication records the last use time.
func RequireAuth(auth *module.AuthModule, users *repository.UserRepo, apiKeys *repository.APIKeyRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("X-Access-Token")
		if token == "" {
			token = c.GetHeader("Authorization")
			if len(token) > 7 && token[:7] == "Bearer " {
				token = token[7:]
			} else {
				token = ""
			}
		}
		if token == "" {
			token = c.GetHeader("X-API-Key")
		}
		if token == "" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"success": false, "message": "unknown token"})
			return
		}
		claims, err := auth.Verify(token)
		if err == nil {
			c.Set("claims", claims)
			c.Next()
			return
		}
		// JWTとして有効でない場合はAPIキーとして検証する
		key, err := apiKeys.ByHash(module.HashAPIKey(token))
		if err != nil || !key.Enabled {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"success": false, "message": "invalid token"})
			return
		}
		user, err := users.ByID(key.UserID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"success": false, "message": "invalid token"})
			return
		}
		// 最終利用時刻を記録する (秒単位の変化があるときだけ書き込む)
		if key.LastUsedAt == nil || time.Since(*key.LastUsedAt) >= time.Second {
			_ = apiKeys.UpdateLastUsed(key.ID, time.Now())
		}
		c.Set("claims", &module.Claims{
			UserID:   user.ID,
			Role:     user.Role,
			Name:     user.DisplayName,
			Username: user.Name,
		})
		c.Set("viaApiKey", true)
		c.Next()
	}
}

// RequireAdmin is a gin middleware for admin-only endpoints.
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := c.MustGet("claims").(*module.Claims)
		if claims.Role != models.RoleAdmin {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"success": false, "message": "admin only"})
			return
		}
		c.Next()
	}
}
