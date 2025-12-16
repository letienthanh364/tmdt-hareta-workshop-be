package main

import (
	"bytes"
	"fmt"
	"github.com/jordan-wright/email"
	"html/template"
	"net/smtp"
)

func parseTemplate(filepath string, data interface{}) (string, error) {
	t, err := template.ParseFiles(filepath)
	if err != nil {
		return "", err
	}
	buffer := new(bytes.Buffer)
	if err = t.Execute(buffer, data); err != nil {
		return "", err
	}
	return buffer.String(), nil
}

func main() {
	e := email.NewEmail()
	e.From = "Example Sender <noreply@example.com>"
	e.To = []string{"user@example.com"}
	e.Subject = "Your subject"
	html, err := parseTemplate("example/mail/test.html", map[string]string{
		"ahihi": "chothanh",
	})
	if err != nil {
		panic(err)
	}
	e.HTML = []byte(html)
	fmt.Println(e.Send(
		"smtp.gmail.com:587",
		smtp.PlainAuth("", "noreply@example.com", "app-specific-password", "smtp.gmail.com"),
	))
}
