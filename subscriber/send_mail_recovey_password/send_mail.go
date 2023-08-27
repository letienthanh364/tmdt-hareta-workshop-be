package passwordrecoverysub

import (
	"context"
	"fmt"
	goservice "github.com/leductoan3082004/go-sdk"
	mailplugin "github.com/leductoan3082004/go-sdk/plugin/mailer"
	mailengine "github.com/leductoan3082004/go-sdk/plugin/mailer/mail"
	"github.com/mitchellh/mapstructure"
	"hareta/appCommon"
	passwordrecoverymodel "hareta/modules/password_recovery/model"
	"hareta/plugin/pubsub"
)

func SendMailRecoveryPassword(sc goservice.ServiceContext, topic string, numWorkers int) appCommon.SubJob {
	return appCommon.SubJob{
		Title:     "send mail recovery password",
		NumWorker: numWorkers,
		Topic:     topic,
		Hld: func(ctx context.Context, message *pubsub.Message, workerId int) error {
			var data passwordrecoverymodel.RecoveryPasswordRabbitMQ
			if err := mapstructure.Decode(message.Data(), &data); err != nil {
				return appCommon.ErrInternal(err)
			}
			mail := sc.MustGet(appCommon.PluginMailer).(mailplugin.MailEngine)
			mailContent := mailengine.Mail{
				Subject:  "Recovery password for hareta",
				Body:     fmt.Sprintf("Click this link to recover your password: <a href='https://hareta.me/passwordRecovery/%s'>Link</a>", data.Slug),
				Receiver: data.Email,
			}
			if err := mail.SendMail(mailContent); err != nil {
				return appCommon.ErrInternal(err)
			}
			return nil
		},
	}
}
