package testmail

import (
	"bytes"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
)

// TestServeFakeMailbox is a tool, not a test: with PM_FAKE_SERVER=1 it runs
// a fake IMAP and SMTP server on this computer with seeded mail, prints
// where they listen, and stays up until the process is stopped. Use it to
// try Phygital Mail without a real mail account:
//
//	PM_FAKE_SERVER=1 go test -count=1 -timeout 0 -run TestServeFakeMailbox -v ./core/internal/testmail/
func TestServeFakeMailbox(t *testing.T) {
	if os.Getenv("PM_FAKE_SERVER") == "" {
		t.Skip("set PM_FAKE_SERVER=1 to run the fake mail server")
	}
	mb := StartMailboxes(t, ScaleSmall, DefaultSeed)[0]
	now := time.Now()
	for i, m := range []struct{ from, subject, body string }{
		{"Namecheap Billing <billing@namecheap.example>", "Your invoice from Namecheap", "Thank you for the payment. Order 99887766."},
		{"João Silva <joao@example.org>", "Reunião em São Paulo", "Até amanhã, às 10h."},
		{"Weekly News <news@example.net>", "Weekly news", "A long story. It names namecheap once, far from the word invoice."},
	} {
		raw := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMessage-ID: <fake-%d@phygital.test>\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n%s\r\n",
			m.from, mb.Email, m.subject, now.Add(-time.Duration(i)*time.Hour).Format(time.RFC1123Z), i, m.body)
		if _, err := mb.IMAP.User.Append("INBOX", bytes.NewReader([]byte(raw)), &imap.AppendOptions{Time: now.Add(-time.Duration(i) * time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	fmt.Printf("FAKE-MAIL email=%s user=alice password=secret imap=%s smtp=%s\n", mb.Email, mb.IMAP.Addr, mb.SMTPAddr)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	fmt.Printf("FAKE-MAIL sent=%d\n", len(mb.SMTP.Messages()))
}
