package mailer

import (
	"bytes"
	"crypto/tls"
	_ "embed"
	"fmt"
	"html/template"
	"log"
	"mime"
	"net"
	"net/smtp"
	"time"

	"github.com/my-companies-be/models"
	"github.com/spf13/viper"
)

//go:embed reset_password.html
var resetPasswordTmplText string

// SendResetPassword send mail with password reset link
func SendResetPassword(u *models.User, resetLink string) error {
	from := viper.GetString("from")
	password := viper.GetString("password")
	smtpHost := viper.GetString("smtpHost")
	smtpAddress := smtpHost + ":" + viper.GetString("smtpPort")

	t, err := template.New("reset_password.html").Parse(resetPasswordTmplText)
	if err != nil {
		return err
	}

	var body bytes.Buffer
	mimeHeaders := "MIME-Version: 1.0\r\nContent-Type: text/html; charset=\"UTF-8\"\r\n"
	subject := mime.BEncoding.Encode("UTF-8", "重置密码邮件")
	body.Write([]byte(fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n%s\r\n", from, u.Email, subject, mimeHeaders)))
	if err := t.Execute(&body, struct{ ResetLink string }{ResetLink: resetLink}); err != nil {
		return err
	}

	conn, err := net.DialTimeout("tcp", smtpAddress, 10*time.Second)
	if err != nil {
		log.Println("reset password mail dial error:", err)
		return err
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, smtpHost)
	if err != nil {
		log.Println("reset password smtp client error:", err)
		return err
	}
	defer client.Close()

	if ok, _ := client.Extension("STARTTLS"); ok {
		if err = client.StartTLS(&tls.Config{ServerName: smtpHost, MinVersion: tls.VersionTLS12}); err != nil {
			log.Println("reset password STARTTLS error:", err)
			return err
		}
	}
	if err = client.Auth(smtp.PlainAuth("", from, password, smtpHost)); err != nil {
		log.Println("reset password smtp auth error:", err)
		return err
	}
	if err = client.Mail(from); err != nil {
		return err
	}
	if err = client.Rcpt(u.Email); err != nil {
		return err
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	if _, err = w.Write(body.Bytes()); err != nil {
		w.Close()
		return err
	}
	if err = w.Close(); err != nil {
		return err
	}
	if err = client.Quit(); err != nil {
		log.Println(err)
	}
	log.Println("Reset password email sent to", u.Email)
	return nil
}
