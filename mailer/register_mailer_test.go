package mailer

import (
	"testing"

	"github.com/my-companies-be/models"
)

func TestSendActiveAccount(t *testing.T) {
	var u models.User
	u.RegisterToken = "ihPVUFsZU4-cRQF-nPpQ"
	u.Email = "577292164@qq.com"
	if err := SendActiveAccount(&u); err != nil {
		t.Fatalf("SendActiveAccount failed: %v", err)
	}
}
