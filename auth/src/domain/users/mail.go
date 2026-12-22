package users

import (
	"amarolio-auth/src/customerrors"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"

	"gopkg.in/gomail.v2"
)

type MailUtil struct{}

func CreateMailUtil() *MailUtil {
	return &MailUtil{}
}

func (gu MailUtil) useGomail(email SendEmailParams) error {
	m := gomail.NewMessage()
	m.SetHeader("From", os.Getenv("SENDER"))
	m.SetHeader("To", email.Receiver)
	m.SetHeader("Subject", email.Subject)
	m.SetBody("text/html", email.EmailBody)

	port, err := strconv.Atoi(os.Getenv("SMTP_PORT"))
	if err != nil {
		return err
	}
	d := gomail.NewDialer(os.Getenv("SMTP_SERVER"), port, os.Getenv("SENDER"), os.Getenv("SENDER_PASSWORD"))
	if err := d.DialAndSend(m); err != nil {
		return err
	}
	return nil
}

func (gu MailUtil) useAPI(email SendEmailParams) error {
	r := SendEmailRequest{
		Messages: []EmailMessage{
			EmailMessage{
				From: EmailAddress{
					Email: os.Getenv("SENDER"),
					Name:  "Info",
				},
				To: []EmailAddress{
					EmailAddress{
						Email: email.Receiver,
						Name:  strings.Split(email.Receiver, "@")[0],
					},
				},
				Subject:  email.Subject,
				HTMLPart: email.EmailBody,
			},
		},
	}
	b, err := json.Marshal(r)
	if err != nil {
		return customerrors.NewError(
			"something went wrong",
			err,
			customerrors.CommonErr,
		)
	}

	req, err := http.NewRequest(
		http.MethodPost,
		os.Getenv("MAIL_URL_PROVIDER"),
		bytes.NewReader(b),
	)
	if err != nil {
		return customerrors.NewError(
			"something went wrong",
			err,
			customerrors.CommonErr,
		)
	}
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth(os.Getenv("MAIL_API_KEY"), os.Getenv("MAIL_SECRET_KEY"))

	c := &http.Client{}
	res, err := c.Do(req)
	if err != nil {
		return customerrors.NewError(
			"something went wrong",
			err,
			customerrors.CommonErr,
		)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return customerrors.NewError(
			"something went wrong",
			fmt.Errorf("Email Service return %d Code", res.StatusCode),
			customerrors.CommonErr,
		)
	}

	return nil
}

func (gu MailUtil) SendEmail(email SendEmailParams) error {
	if err := gu.useAPI(email); err != nil {
		return gu.useGomail(email)
	}
	return nil
}
