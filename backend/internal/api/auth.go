package api

import (
	"net/http"
	"strings"
	"time"

	"exobrain/backend/internal/auth"
	"exobrain/backend/internal/db"
	"exobrain/backend/internal/errors"
	"exobrain/backend/internal/logger"
	"exobrain/backend/internal/models"
	"exobrain/backend/internal/resp"
	"exobrain/backend/internal/util"

	"github.com/gin-gonic/gin"
)

// LoginReq 登录请求
type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// RegisterReq 注册请求
type RegisterReq struct {
	Username string `json:"username" binding:"required,min=3,max=64"`
	Email    string `json:"email" binding:"omitempty,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// AuthResp 认证响应
type AuthResp struct {
	Token    string      `json:"token"`
	User     interface{} `json:"user"`
	ExpiresAt time.Time  `json:"expires_at"`
}

func mountAuth(g *gin.RouterGroup) {
	// 注册（无需认证）
	g.POST("/auth/register", handleRegister)
	// 登录（无需认证）
	g.POST("/auth/login", handleLogin)
	// 获取当前用户信息（需要认证）
	g.GET("/auth/me", AuthMiddleware(), handleMe)
	// 刷新 Token（需要认证）
	g.POST("/auth/refresh", AuthMiddleware(), handleRefresh)
	// 登出（需要认证，但实际由前端删除 Token）
	g.POST("/auth/logout", AuthMiddleware(), handleLogout)
}

// handleRegister 处理注册
func handleRegister(c *gin.Context) {
	var req RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}

	// 验证用户名
	username := strings.TrimSpace(req.Username)
	if len(username) < 3 || len(username) > 64 {
		c.JSON(400, resp.ERR("用户名长度必须在3-64个字符之间"))
		return
	}

	// 检查用户名是否已存在（使用 Count 避免 record not found 日志）
	var count int64
		if err := db.DB().Model(&models.User{}).Where("username = ?", username).Count(&count).Error; err != nil {
			logger.LogDBError("check username exists", err, "SELECT COUNT FROM users", username)
			c.JSON(500, resp.ERR("检查用户名失败"))
			return
		}
	if count > 0 {
		c.JSON(400, resp.ERR("用户名已存在"))
		return
	}

	// 检查邮箱是否已存在（如果提供了邮箱）
	if req.Email != "" {
		email := strings.TrimSpace(strings.ToLower(req.Email))
		// 验证邮箱格式
		if !util.ValidateEmail(email) {
			c.JSON(400, resp.ERR("邮箱格式不正确"))
			return
		}
		count = 0
		if err := db.DB().Model(&models.User{}).Where("email = ?", email).Count(&count).Error; err != nil {
			logger.LogDBError("check email exists", err, "SELECT COUNT FROM users", email)
			c.JSON(500, resp.ERR("检查邮箱失败"))
			return
		}
		if count > 0 {
			c.JSON(400, resp.ERR("邮箱已被注册"))
			return
		}
	}

	// 加密密码
	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		logger.LogError("hash password", err, nil)
		c.JSON(500, resp.ERR("密码加密失败"))
		return
	}

	// 创建用户
	user := models.User{
		Username: username,
		Email:    strings.TrimSpace(strings.ToLower(req.Email)),
		Password: hashedPassword,
		IsActive: true,
	}

	if err := db.DB().Create(&user).Error; err != nil {
		logger.LogDBError("create user", err, "INSERT INTO users", username)
		// 检查是否是唯一约束冲突
		if strings.Contains(err.Error(), "UNIQUE constraint") || 
		   strings.Contains(err.Error(), "Duplicate entry") ||
		   strings.Contains(err.Error(), "UNIQUE") {
			c.JSON(400, resp.ERR("用户名或邮箱已被注册"))
		} else {
			c.JSON(500, resp.ERR("注册失败，请稍后重试"))
		}
		return
	}

	// 生成 Token
	token, err := auth.GenerateToken(user.ID, user.Username)
	if err != nil {
			logger.LogError("generate token", err, nil)
		c.JSON(500, resp.ERR("生成 Token 失败"))
		return
	}

	// 更新最后登录时间
	now := time.Now()
	db.DB().Model(&user).Update("last_login", now)

	c.JSON(200, resp.OK(AuthResp{
		Token:     token,
		User:      map[string]interface{}{"id": user.ID, "username": user.Username, "email": user.Email},
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	}))
}

// handleLogin 处理登录
func handleLogin(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, resp.ERR(err.Error()))
		return
	}

	username := strings.TrimSpace(req.Username)
	password := req.Password

	// 查找用户
	var user models.User
	if err := db.DB().Where("username = ?", username).First(&user).Error; err != nil {
		c.JSON(401, resp.ERR("用户名或密码错误"))
		return
	}

	// 检查用户是否激活
	if !user.IsActive {
		c.JSON(403, resp.ERR("账户已被禁用"))
		return
	}

	// 验证密码
	if !auth.CheckPassword(password, user.Password) {
		c.JSON(401, resp.ERR("用户名或密码错误"))
		return
	}

	// 生成 Token
	token, err := auth.GenerateToken(user.ID, user.Username)
	if err != nil {
			logger.LogError("generate token", err, nil)
		c.JSON(500, resp.ERR("生成 Token 失败"))
		return
	}

	// 更新最后登录时间
	now := time.Now()
	db.DB().Model(&user).Update("last_login", now)

	c.JSON(200, resp.OK(AuthResp{
		Token:     token,
		User:      map[string]interface{}{"id": user.ID, "username": user.Username, "email": user.Email},
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	}))
}

// handleMe 获取当前用户信息
func handleMe(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(401, resp.ERR("未认证"))
		return
	}

	var user models.User
	if err := db.DB().First(&user, userID).Error; err != nil {
		c.JSON(404, resp.ERR("用户不存在"))
		return
	}

	c.JSON(200, resp.OK(map[string]interface{}{
		"id":        user.ID,
		"username":  user.Username,
		"email":     user.Email,
		"is_active": user.IsActive,
		"last_login": user.LastLogin,
		"created_at": user.CreatedAt,
	}))
}

// handleRefresh 刷新 Token
func handleRefresh(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, resp.ERR("未认证"))
		return
	}

	username, _ := c.Get("username")
	usernameStr, ok := username.(string)
	if !ok {
		c.JSON(http.StatusUnauthorized, resp.ERR("无效的用户信息"))
		return
	}

	userIDUint, ok := userID.(uint)
	if !ok {
		c.JSON(http.StatusUnauthorized, resp.ERR("无效的用户ID"))
		return
	}

	// 生成新 Token
	token, err := auth.GenerateToken(userIDUint, usernameStr)
	if err != nil {
			logger.LogError("generate token", err, nil)
		c.JSON(http.StatusInternalServerError, resp.ERR("生成 Token 失败"))
		return
	}

	c.JSON(http.StatusOK, resp.OK(AuthResp{
		Token:     token,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	}))
}

// handleLogout 处理登出
func handleLogout(c *gin.Context) {
	// 获取Token并加入黑名单
	authHeader := c.GetHeader("Authorization")
	if authHeader != "" {
		tokenString := strings.TrimSpace(authHeader)
		if strings.HasPrefix(tokenString, "Bearer ") {
			tokenString = strings.TrimPrefix(tokenString, "Bearer ")
		}
		
		// 解析Token获取过期时间
		if claims, err := auth.ParseToken(tokenString); err == nil {
			// 将Token加入黑名单，有效期到Token过期时间
			expiresAt := claims.ExpiresAt.Time
			auth.AddToBlacklist(tokenString, expiresAt)
		}
	}
	
	c.JSON(http.StatusOK, resp.OK(map[string]interface{}{"message": "登出成功"}))
}

// AuthMiddleware 认证中间件
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从 Header 获取 Token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, resp.ERR("缺少认证 Token"))
			c.Abort()
			return
		}

		// 提取 Token（支持 "Bearer <token>" 格式）
		tokenString := strings.TrimSpace(authHeader)
		if strings.HasPrefix(tokenString, "Bearer ") {
			tokenString = strings.TrimPrefix(tokenString, "Bearer ")
		}

		// 检查Token是否在黑名单中
		if auth.IsBlacklisted(tokenString) {
			c.JSON(http.StatusUnauthorized, resp.Error(errors.ErrTokenBlacklisted))
			c.Abort()
			return
		}

		// 解析 Token
		claims, err := auth.ParseToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, resp.Error(errors.ErrTokenInvalid))
			c.Abort()
			return
		}

		// 验证用户是否存在且激活
		var user models.User
		if err := db.DB().First(&user, claims.UserID).Error; err != nil {
			c.JSON(http.StatusUnauthorized, resp.Error(errors.ErrUserNotFound))
			c.Abort()
			return
		}

		if !user.IsActive {
			c.JSON(http.StatusForbidden, resp.Error(errors.ErrForbidden))
			c.Abort()
			return
		}

		// 将用户信息存储到上下文
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("user", user)

		c.Next()
	}
}

// OptionalAuthMiddleware 可选认证中间件（有 Token 则验证，无 Token 则继续）
func OptionalAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Next()
			return
		}

		tokenString := strings.TrimSpace(authHeader)
		if strings.HasPrefix(tokenString, "Bearer ") {
			tokenString = strings.TrimPrefix(tokenString, "Bearer ")
		}

		claims, err := auth.ParseToken(tokenString)
		if err != nil {
			c.Next()
			return
		}

		var user models.User
		if err := db.DB().First(&user, claims.UserID).Error; err == nil && user.IsActive {
			c.Set("user_id", claims.UserID)
			c.Set("username", claims.Username)
			c.Set("user", user)
		}

		c.Next()
	}
}

