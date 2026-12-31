package controllers

import (
	"crypto/sha256"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/my-companies-be/mailer"
	"github.com/my-companies-be/models"
	"github.com/my-companies-be/utils"
	"github.com/spf13/viper"
)

type forgotPasswordReq struct {
	Email string `json:"email"`
}

type resetPasswordReq struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

// ForgotPassword send password reset email
// POST /users/forgotPassword
func ForgotPassword(c *gin.Context) {
	var req forgotPasswordReq
	if err := c.BindJSON(&req); err != nil || strings.TrimSpace(req.Email) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "请输入有效的邮箱地址"})
		return
	}

	// Always return a generic message to avoid leaking registered emails.
	genericResp := gin.H{
		"code":    200,
		"message": "如果该邮箱已注册，重置密码邮件已发送，请在 1 小时内完成重置",
	}

	var user models.User
	if err := db.Where("email = ?", strings.TrimSpace(req.Email)).First(&user).Error; err != nil {
		c.JSON(http.StatusOK, genericResp)
		return
	}

	token, err := utils.GenerateRandomString(32)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "生成重置令牌失败，请稍后重试"})
		return
	}
	expiresAt := time.Now().Add(time.Hour)
	if err := db.Model(&user).Updates(map[string]interface{}{
		"password_reset_token":      token,
		"password_reset_expires_at": expiresAt,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "保存重置令牌失败，请稍后重试"})
		return
	}

	frontendHost := viper.GetString("frontendHost")
	if frontendHost == "" {
		frontendHost = "http://localhost:3000"
	}
	resetLink := strings.TrimRight(frontendHost, "/") + "/forgot-password?token=" + url.QueryEscape(token)
	log.Printf("password reset link for %s: %s", user.Email, resetLink)

	go func(u models.User, link string) {
		if err := mailer.SendResetPassword(&u, link); err != nil {
			log.Printf("send reset password email to %s failed: %v", u.Email, err)
		}
	}(user, resetLink)

	c.JSON(http.StatusOK, genericResp)
}

// ResetPassword reset user password with token
// POST /users/resetPassword
func ResetPassword(c *gin.Context) {
	var req resetPasswordReq
	if err := c.BindJSON(&req); err != nil || req.Token == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "缺少重置令牌"})
		return
	}
	if len(req.Password) < 6 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "密码长度至少为 6 位"})
		return
	}

	var user models.User
	if err := db.Where("password_reset_token = ?", req.Token).First(&user).Error; err != nil || user.ID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "重置链接无效或已过期，请重新申请"})
		return
	}
	if user.PasswordResetExpiresAt.Before(time.Now()) {
		c.JSON(http.StatusBadRequest, gin.H{"message": "重置链接无效或已过期，请重新申请"})
		return
	}

	sum := sha256.Sum256([]byte(req.Password + user.PasswordSalt))
	hash := fmt.Sprintf("%x", sum)
	if err := db.Model(&user).Updates(map[string]interface{}{
		"password_hash":             hash,
		"password_reset_token":      "",
		"password_reset_expires_at": time.Now(),
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "密码重置失败，请稍后重试"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "密码重置成功，请使用新密码登录",
	})
}
