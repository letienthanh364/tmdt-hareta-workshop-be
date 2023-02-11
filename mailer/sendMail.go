package mailer

import (
	"context"
	"demo/common"
	"demo/components/asyncjob"
	"net/smtp"
)

type Mail struct {
	Subject  string `json:"subject"`
	Body     string `json:"body"`
	Receiver string `json:"receiver"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type MailSender struct {
	Host    string `json:"host"`
	Port    string `json:"port"`
	Address string `json:"address"`
}

func NewMailSender(Host, Port string) *MailSender {
	return &MailSender{
		Host:    Host,
		Port:    Port,
		Address: Host + ":" + Port,
	}
}

func (u *MailSender) SendMail(mail Mail) error {
	auth := smtp.PlainAuth("", mail.Username, mail.Password, u.Host)
	mime := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n\n"
	msg := []byte("Subject:" + mail.Subject + "\n" + mime + mail.Body)

	job := asyncjob.NewJob(func(ctx context.Context) error {
		return smtp.SendMail(u.Address, auth, mail.Username, []string{mail.Receiver}, msg)
	})
	err := job.ExecuteWithRetry(context.Background())
	if err != nil {
		return common.NewCustomError(err, "cannot send mail", "cannot send mail")
	}
	return nil
}
