package email

import (
	"fmt"
	"mime"
	"net/http"
	"net/smtp"
	"path/filepath"
	"strings"

	"github.com/MexChina/arch/config"

	"github.com/jordan-wright/email"
)

// 邮件发送
func SendMail(to, subject, content string, attachs []map[string]string) error {
	cfg := config.GetGlobal().Email
	em := email.NewEmail()
	em.From = fmt.Sprintf("%s<%s>", cfg.Name, cfg.Email)
	em.To = strings.Split(to, ";")
	em.Subject = subject
	em.HTML = []byte(content)

	for _, attach := range attachs {
		if rst, err := http.Get(fmt.Sprintf("%v", attach["filepath"])); err == nil {
			defer rst.Body.Close()
			em.Attach(rst.Body, attach["filename"], mime.TypeByExtension(filepath.Ext(attach["filename"])))
		}
	}

	return em.Send(fmt.Sprintf("%s:%s", cfg.Smtp, cfg.Port), smtp.PlainAuth("", cfg.Email, cfg.Password, cfg.Smtp))
}
