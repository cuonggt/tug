package mailtest_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/cuonggt/tug/mail"
	"github.com/cuonggt/tug/mail/mailtest"
)

// An Outbox is a mailer for tests: it keeps what the app sends, for a test
// to read, as Sent does.
func ExampleOutbox() {
	var outbox mailtest.Outbox
	outbox.Send(context.Background(), mail.Message{From: "hello@example.com", To: []string{"ann@example.com"}, Subject: "Welcome"})
	for _, m := range outbox.Sent() {
		fmt.Println(m.To, m.Subject)
	}
	// Output:
	// [ann@example.com] Welcome
}

// In a test, Next waits for the next mail, as a job sends it a moment
// after the request that pushed it, and fails the test when none comes.
func ExampleOutbox_Next() {
	// The test's own, as in func TestRegisteringMailsAWelcome(t *testing.T).
	var t *testing.T

	var outbox mailtest.Outbox
	// The app is made with &outbox as its mailer, and asked to send.
	m := outbox.Next(t)
	if m.Subject != "Welcome" {
		t.Errorf("mailed %q", m.Subject)
	}
}
