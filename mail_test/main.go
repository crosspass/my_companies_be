package main

import (
  "crypto/tls"

  "gopkg.in/gomail.v2"
)

func main() {
  m := gomail.NewMessage()
  m.SetHeader("From", "FVCS@meizu.com")
  m.SetHeader("To", "wuyingchao@meizu.com")
  m.SetHeader("Subject", "Hello!")
  m.SetBody("text/html", "Hello <b>Bob</b> and <i>Cora</i>!")

  d := gomail.NewDialer("mail.meizu.com", 25, "FVCS@meizu.com", "admin@2017")

  d.TLSConfig = &tls.Config{InsecureSkipVerify: true}

  // Send the email to Bob, Cora and Dan.
  if err := d.DialAndSend(m); err != nil {
    panic(err)
  }
}
