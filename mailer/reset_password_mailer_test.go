package mailer

import (
	"testing"

	"github.com/my-companies-be/models"
)

func TestSendResetPassword(t *testing.T) {
	var u models.User
	u.Email = "577292164@qq.com"
	resetLink := "http://127.0.0.1:8081/reset-password?token=test-reset-token"
	if err := SendResetPassword(&u, resetLink); err != nil {
		t.Fatalf("SendResetPassword failed: %v", err)
	}
}
