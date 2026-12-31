package mailer

import (
	"bytes"
	"fmt"
	"log"
	"mime"
	"net/smtp"
	"text/template"

	"github.com/my-companies-be/models"
	"github.com/spf13/viper"
)

func init() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("$HOME/.my-companies")
	viper.AddConfigPath(".")
	err := viper.ReadInConfig()
	if err != nil { // Handle errors reading the config file
		log.Fatal(err)
	}
}

// SendActiveAccount send mail to active account by link
func SendActiveAccount(u *models.User) error {
	from := viper.GetString("from")
	password := viper.GetString("password")
	host := viper.GetString("host")

	// Receiver email address.
	to := []string{
		u.Email,
	}

	// smtp server configuration.
	smtpHost := viper.GetString("smtpHost")
	smtpPort := viper.GetString("smtpPort")
	smtpAddress := smtpHost + ":" + smtpPort

	// Authentication.
	auth := smtp.PlainAuth(from, from, password, smtpHost)
	path := viper.GetString("tmplates") + "register.html"

	t, err := template.ParseFiles(path)

	if err != nil {
		return err
	}

	var body bytes.Buffer

	mimeHeaders := "MIME-Version: 1.0\r\nContent-Type: text/html; charset=\"UTF-8\"\r\n"
	subject := mime.BEncoding.Encode("UTF-8", "账号激活邮件")
	body.Write([]byte(fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n%s\r\n", from, u.Email, subject, mimeHeaders)))

	if err := t.Execute(&body, struct {
		Token string
		Host  string
	}{
		Token: u.RegisterToken,
		Host:  host,
	}); err != nil {
		return err
	}

	// Sending email.
	auth = smtp.PlainAuth("", from, password, smtpHost)
	err = smtp.SendMail(smtpAddress, auth, from, to, body.Bytes())
	if err != nil {
		log.Println(err)
		return err
	}
	log.Println("Email Sent!")
	return nil
}
