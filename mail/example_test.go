package mail_test

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os"

	"github.com/cuonggt/tug/mail"
)

// Log writes mail out rather than send it, for development, where there's
// no server to send to: FromEnv gives an app one with no MAIL_HOST, or
// under tug dev the Mailbox, which keeps it for the browser.
func ExampleLog() {
	var out bytes.Buffer
	mailer := &mail.Log{W: &out, From: "Blog <hello@example.com>"}
	err := mailer.Send(context.Background(), mail.Message{
		To:      []string{"ann@example.com"},
		Subject: "Welcome",
		Text:    "Thanks for signing up.",
	})
	if err != nil {
		panic(err)
	}
	fmt.Print(out.String())
	// Output:
	// mail, not sent (MAIL_HOST isn't set):
	//   From: Blog <hello@example.com>
	//   To: ann@example.com
	//   Subject: Welcome
	//
	//   Thanks for signing up.
}

// SMTP sends mail through a server, encrypted by STARTTLS, or by TLS on
// port 465, as FromEnv sets one up from MAIL_HOST and the rest.
func ExampleSMTP() {
	mailer := &mail.SMTP{
		Host:     "smtp.example.com",
		Username: "hello@example.com",
		Password: os.Getenv("MAIL_PASSWORD"),
		From:     "Blog <hello@example.com>",
	}
	err := mailer.Send(context.Background(), mail.Message{
		To:      []string{"ann@example.com"},
		Subject: "Welcome",
		Text:    "Thanks for signing up.",
		HTML:    "<p>Thanks for signing up.</p>",
	})
	if err != nil {
		log.Fatal(err)
	}
}
