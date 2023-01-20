package mailer

import (
	"demo/common"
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
	msg := []byte("Subject:" + mail.Subject + "\n" + mail.Body)
	err := smtp.SendMail(u.Address, auth, mail.Username, []string{mail.Receiver}, msg)
	if err != nil {
		return common.NewCustomError(err, "cannot send mail", "cannot send mail")
	}
	return nil
}
