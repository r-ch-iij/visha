package controller

import (
	"strings"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"visha/models"
	"visha/module"
	"visha/repository"
)

func osStat(path string) (os.FileInfo, error) {
	return os.Stat(path)
}

type UserController struct {
	BaseController
	users   *repository.UserRepo
	apiKeys *repository.APIKeyRepo
}

func NewUserController(users *repository.UserRepo, apiKeys *repository.APIKeyRepo) *UserController {
	return &UserController{users: users, apiKeys: apiKeys}
}

func (u *UserController) GetMe(c *gin.Context) {
	user, err := u.currentUser(c)
	if err != nil {
		u.fail(c, 401, "unknown user")
		return
	}
	u.okData(c, user)
}

type updateMeRequest struct {
	DisplayName string `json:"displayName"`
}

func (u *UserController) PatchMe(c *gin.Context) {
	user, err := u.currentUser(c)
	if err != nil {
		u.fail(c, 401, "unknown user")
		return
	}
	var req updateMeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		u.fail(c, 400, "invalid request")
		return
	}
	if req.DisplayName == "" {
		u.fail(c, 400, "表示名を指定してください")
		return
	}
	user.DisplayName = req.DisplayName
	if err := u.users.Update(user); err != nil {
		u.fail(c, 500, "更新に失敗しました")
		return
	}
	u.okData(c, user)
}

type changePasswordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

func (u *UserController) PostMePassword(c *gin.Context) {
	user, err := u.currentUser(c)
	if err != nil {
		u.fail(c, 401, "unknown user")
		return
	}
	var req changePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		u.fail(c, 400, "invalid request")
		return
	}
	if len(req.NewPassword) < 16 {
		u.fail(c, 400, "新しいパスワードは16文字以上で指定してください")
		return
	}
	ok, _ := module.VerifyPassword(user.PasswordHash, req.CurrentPassword)
	if !ok {
		u.fail(c, 400, "現在のパスワードが違います")
		return
	}
	hash, err := module.HashPassword(req.NewPassword)
	if err != nil {
		u.fail(c, 500, "パスワードの保存に失敗しました")
		return
	}
	user.PasswordHash = string(hash)
	if err := u.users.Update(user); err != nil {
		u.fail(c, 500, "更新に失敗しました")
		return
	}
	u.ok(c, gin.H{})
}

// ---- admin only ----

func (u *UserController) GetList(c *gin.Context) {
	users, err := u.users.List()
	if err != nil {
		u.fail(c, 500, "一覧の取得に失敗しました")
		return
	}
	public := make([]models.UserPublic, 0, len(users))
	for _, us := range users {
		public = append(public, models.UserPublic{ID: us.ID, Name: us.Name, DisplayName: us.DisplayName, Role: us.Role, IconPath: us.IconPath})
	}
	u.okData(c, public)
}

type addUserRequest struct {
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	Password    string `json:"password"`
	Role        string `json:"role"`
}

func (u *UserController) PostAdd(c *gin.Context) {
	var req addUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		u.fail(c, 400, "invalid request")
		return
	}
	if req.Name == "" || req.DisplayName == "" || len(req.Password) < 4 {
		u.fail(c, 400, "name / displayName / password(4文字以上) を指定してください")
		return
	}
	role := req.Role
	if role != models.RoleAdmin {
		role = models.RoleUser
	}
	if _, err := u.users.ByName(req.Name); err == nil {
		u.fail(c, 400, "その名前は既に使われています")
		return
	}
	hash, err := module.HashPassword(req.Password)
	if err != nil {
		u.fail(c, 500, "パスワードの保存に失敗しました")
		return
	}
	user := &models.User{
		Name:         req.Name,
		DisplayName:  req.DisplayName,
		PasswordHash: string(hash),
		Role:         role,
	}
	if err := u.users.Create(user); err != nil {
		u.fail(c, 500, "ユーザーの作成に失敗しました")
		return
	}
	u.okData(c, user)
}

type updateUserRequest struct {
	DisplayName string `json:"displayName"`
	Role        string `json:"role"`
}

func (u *UserController) PatchUser(c *gin.Context) {
	id := parseID(c.Param("id"))
	if id == 0 {
		u.fail(c, 400, "invalid id")
		return
	}
	user, err := u.users.ByID(id)
	if err != nil {
		u.fail(c, 404, "ユーザーが見つかりません")
		return
	}
	var req updateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		u.fail(c, 400, "invalid request")
		return
	}
	if req.DisplayName != "" {
		user.DisplayName = req.DisplayName
	}
	if req.Role == models.RoleAdmin || req.Role == models.RoleUser {
		user.Role = req.Role
	}
	if err := u.users.Update(user); err != nil {
		u.fail(c, 500, "更新に失敗しました")
		return
	}
	u.okData(c, user)
}

type resetPasswordRequest struct {
	Password string `json:"password"`
}

func (u *UserController) PostResetPassword(c *gin.Context) {
	id := parseID(c.Param("id"))
	if id == 0 {
		u.fail(c, 400, "invalid id")
		return
	}
	user, err := u.users.ByID(id)
	if err != nil {
		u.fail(c, 404, "ユーザーが見つかりません")
		return
	}
	var req resetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil || len(req.Password) < 16 {
		u.fail(c, 400, "パスワードは16文字以上で指定してください")
		return
	}
	hash, err := module.HashPassword(req.Password)
	if err != nil {
		u.fail(c, 500, "パスワードの保存に失敗しました")
		return
	}
	user.PasswordHash = string(hash)
	if err := u.users.Update(user); err != nil {
		u.fail(c, 500, "更新に失敗しました")
		return
	}
	u.ok(c, gin.H{})
}

func (u *UserController) currentUser(c *gin.Context) (*models.User, error) {
	claims := c.MustGet("claims").(*module.Claims)
	return u.users.ByID(claims.UserID)
}

// ---- icon ----

// PostIcon uploads the current user's avatar image.
// Accepts webp/png/jpg up to 8MB; images larger than 400x400 are resized down.
func (u *UserController) PostIcon(c *gin.Context) {
	user, err := u.currentUser(c)
	if err != nil {
		u.fail(c, 401, "unknown user")
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, module.MaxIconBytes)
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		u.fail(c, 400, "ファイルを選択してください")
		return
	}
	defer file.Close()

	data, err := module.ProcessIcon(file, header.Size)
	if err != nil {
		u.fail(c, 400, err.Error())
		return
	}
	if _, err := module.SaveIcon(user.ID, data); err != nil {
		u.fail(c, 500, "アイコンの保存に失敗しました")
		return
	}
	// ブラウザキャッシュ対策: 更新時刻をURLに埋め込む (同じURLだと
	// 古い画像がキャッシュされ続けるため)
	now := time.Now()
	user.UpdatedAt = now
	user.IconPath = fmt.Sprintf("/api/icon/%d?v=%d", user.ID, now.Unix())
	if err := u.users.Update(user); err != nil {
		u.fail(c, 500, "アイコンの更新に失敗しました")
		return
	}
	u.okData(c, user)
}

// GetIcon serves a user's avatar image.
func (u *UserController) GetIcon(c *gin.Context) {
	id := parseID(c.Param("id"))
	if id == 0 {
		u.fail(c, 400, "invalid id")
		return
	}
	user, err := u.users.ByID(id)
	if err != nil {
		u.fail(c, 404, "ユーザーが見つかりません")
		return
	}
	path := module.IconFilePath(id)
	if _, err := osStat(path); err != nil {
		// ファイルが存在しないのにパスが残っている場合は孤児状態を自動修復する
		if user.IconPath != "" {
			user.IconPath = ""
			_ = u.users.Update(user)
		}
		u.fail(c, 404, "アイコンが登録されていません")
		return
	}
	// URLは更新時刻付きでユニークになるため長時間キャッシュ可能だが、
	// 旧形式URL(v無し)でも必ず再検証するよう no-cache を付与する
	c.Header("Cache-Control", "private, no-cache, must-revalidate")
	c.File(path)
}

// DeleteIcon removes the current user's avatar.
func (u *UserController) DeleteIcon(c *gin.Context) {
	user, err := u.currentUser(c)
	if err != nil {
		u.fail(c, 401, "unknown user")
		return
	}
	if user.IconPath != "" {
		_ = module.ClearIcon(user.ID)
		user.IconPath = ""
		if err := u.users.Update(user); err != nil {
			u.fail(c, 500, "アイコンの削除に失敗しました")
			return
		}
	}
	u.ok(c, gin.H{})
}

// ---- APIキー ----

// GetApiKeys returns the current user's API keys (raw keys are never returned).
func (u *UserController) GetApiKeys(c *gin.Context) {
	user, err := u.currentUser(c)
	if err != nil {
		u.fail(c, 401, "unknown user")
		return
	}
	keys, err := u.apiKeys.ListByUser(user.ID)
	if err != nil {
		u.fail(c, 500, "APIキーの取得に失敗しました")
		return
	}
	u.okData(c, keys)
}

type apiKeyPayload struct {
	Name string `json:"name"`
}

// PostCreateApiKey creates a named API key. The raw key is returned only once.
func (u *UserController) PostCreateApiKey(c *gin.Context) {
	user, err := u.currentUser(c)
	if err != nil {
		u.fail(c, 401, "unknown user")
		return
	}
	var req apiKeyPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		u.fail(c, 400, "invalid request")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		u.fail(c, 400, "APIキー名を指定してください")
		return
	}
	key, err := module.GenerateAPIKey()
	if err != nil {
		u.fail(c, 500, "APIキーの生成に失敗しました")
		return
	}
	now := time.Now()
	k := &models.APIKey{
		UserID:    user.ID,
		Name:      req.Name,
		KeyHash:   module.HashAPIKey(key),
		Enabled:   true,
		CreatedAt: now,
	}
	if err := u.apiKeys.Create(k); err != nil {
		u.fail(c, 500, "APIキーの保存に失敗しました")
		return
	}
	u.okData(c, gin.H{"key": key, "id": k.ID, "name": k.Name, "enabled": true, "createdAt": now})
}

// PatchApiKey renames an API key (owner only).
func (u *UserController) PatchApiKey(c *gin.Context) {
	user, err := u.currentUser(c)
	if err != nil {
		u.fail(c, 401, "unknown user")
		return
	}
	id := parseID(c.Param("id"))
	if id == 0 {
		u.fail(c, 400, "invalid id")
		return
	}
	key, err := u.apiKeys.ByID(id)
	if err != nil || key.UserID != user.ID {
		u.fail(c, 404, "APIキーが見つかりません")
		return
	}
	var req apiKeyPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		u.fail(c, 400, "invalid request")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		u.fail(c, 400, "APIキー名を指定してください")
		return
	}
	key.Name = req.Name
	if err := u.apiKeys.Update(key); err != nil {
		u.fail(c, 500, "APIキーの更新に失敗しました")
		return
	}
	u.okData(c, key)
}

// PostRegenerateApiKey invalidates the current key and issues a new one (owner only).
func (u *UserController) PostRegenerateApiKey(c *gin.Context) {
	user, err := u.currentUser(c)
	if err != nil {
		u.fail(c, 401, "unknown user")
		return
	}
	id := parseID(c.Param("id"))
	if id == 0 {
		u.fail(c, 400, "invalid id")
		return
	}
	key, err := u.apiKeys.ByID(id)
	if err != nil || key.UserID != user.ID {
		u.fail(c, 404, "APIキーが見つかりません")
		return
	}
	newKey, err := module.GenerateAPIKey()
	if err != nil {
		u.fail(c, 500, "APIキーの生成に失敗しました")
		return
	}
	now := time.Now()
	key.KeyHash = module.HashAPIKey(newKey)
	key.Enabled = true
	key.LastUsedAt = nil
	if err := u.apiKeys.Update(key); err != nil {
		u.fail(c, 500, "APIキーの保存に失敗しました")
		return
	}
	u.okData(c, gin.H{"key": newKey, "id": key.ID, "name": key.Name, "enabled": true, "createdAt": now})
}

// PostToggleApiKey enables/disables an API key (owner only).
func (u *UserController) PostToggleApiKey(c *gin.Context) {
	user, err := u.currentUser(c)
	if err != nil {
		u.fail(c, 401, "unknown user")
		return
	}
	id := parseID(c.Param("id"))
	if id == 0 {
		u.fail(c, 400, "invalid id")
		return
	}
	key, err := u.apiKeys.ByID(id)
	if err != nil || key.UserID != user.ID {
		u.fail(c, 404, "APIキーが見つかりません")
		return
	}
	key.Enabled = !key.Enabled
	if err := u.apiKeys.Update(key); err != nil {
		u.fail(c, 500, "APIキーの更新に失敗しました")
		return
	}
	u.okData(c, key)
}

// DeleteApiKey deletes an API key (owner only).
func (u *UserController) DeleteApiKey(c *gin.Context) {
	user, err := u.currentUser(c)
	if err != nil {
		u.fail(c, 401, "unknown user")
		return
	}
	id := parseID(c.Param("id"))
	if id == 0 {
		u.fail(c, 400, "invalid id")
		return
	}
	key, err := u.apiKeys.ByID(id)
	if err != nil || key.UserID != user.ID {
		u.fail(c, 404, "APIキーが見つかりません")
		return
	}
	if err := u.apiKeys.Delete(id); err != nil {
		u.fail(c, 500, "APIキーの削除に失敗しました")
		return
	}
	u.ok(c, gin.H{})
}
