// Command demoseed runs a made-up mailbox on this computer for docs
// screenshots: an in-memory IMAP server and an SMTP sink on 127.0.0.1, and a
// data directory with one account on them. Every name and address is invented.
// It keeps the servers up until Ctrl-C.
//
//	go run ./scripts/demoseed -data-dir /tmp/pm-demo
//	"Phygital Mail.app/Contents/MacOS/Phygital Mail" --data-dir /tmp/pm-demo
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"time"

	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"
	"github.com/emersion/go-sasl"
	"github.com/emersion/go-smtp"
)

const (
	email    = "sam@example.com"
	password = "demo-password-not-secret"
)

type msg struct {
	folder, fromName, from, subject, body string
	ago                                   time.Duration
	seen, flagged                         bool
	reply                                 string // subject of the thread it answers
}

var mails = []msg{
	{"INBOX", "Alex Kim", "alex@studio.example", "Proofs for the autumn zine", "Hi Sam,\n\nThe proofs are attached. I like the grey pages next to the harbour essay. Can you check spread six today?\n\nAlex", 25 * time.Minute, false, true, ""},
	{"INBOX", "Maya Chen", "maya@example.org", "Dinner on Friday?", "Are you free on Friday at eight? The new place on the corner has a table for four.\n\nMaya", 2 * time.Hour, false, false, ""},
	{"INBOX", "Northwind Air", "bookings@northwind.example", "Your flight to Oslo is confirmed", "Booking ABC123. Departure 14 March, 09:40. Seat 12A. Check-in opens 24 hours before departure.", 5 * time.Hour, true, false, ""},
	{"INBOX", "Acme Cloud", "billing@acme.example", "Invoice #1042 for November", "Your invoice for November is ready. Total: 24.00 EUR. Thank you for being a customer.", 9 * time.Hour, true, false, ""},
	{"INBOX", "Jordan Lee", "jordan@example.net", "Re: Photos from the workshop", "Here are the best ten. The light in the last three is lovely.\n\nJordan", 26 * time.Hour, false, false, "Photos from the workshop"},
	{"INBOX", "The Weekly Letter", "news@letter.example", "Five ideas for a quieter inbox", "This week: rules that file mail for you, views that answer one question, and why fewer folders help.", 30 * time.Hour, true, false, ""},
	{"INBOX", "Priya Nair", "priya@example.com", "Contract draft v3", "I added the changes we talked about. The payment terms are now 30 days. Let me know if this works.\n\nPriya", 50 * time.Hour, true, true, ""},
	{"INBOX", "Bank of Example", "alerts@bank.example", "Your sign-in code", "Your code is 381920. It expires in 10 minutes. Never share it.", 52 * time.Hour, true, false, ""},
	{"INBOX", "Leo Martin", "leo@example.org", "Studio visit next week", "Would Tuesday afternoon work for a studio visit? I can bring the samples.\n\nLeo", 75 * time.Hour, true, false, ""},
	{"INBOX", "Riverside Library", "events@library.example", "Book club: December pick", "Our December book is chosen. We meet on the 12th at seven. Tea is on us.", 100 * time.Hour, true, false, ""},
	{"Sent", "Sam Rivera", email, "Photos from the workshop", "Hi Jordan, could you send your favourite shots from Saturday?\n\nSam", 28 * time.Hour, true, false, ""},
	{"Sent", "Sam Rivera", email, "Re: Studio visit next week", "Tuesday works. See you at three.\n\nSam", 70 * time.Hour, true, false, "Studio visit next week"},
	{"Drafts", "Sam Rivera", email, "Re: Proofs for the autumn zine", "Hi Alex,\n\nThank you, the proofs look lovely. I agree about the grey pages next to the harbour essay.\n\nI will check spread six today and send the back cover line by this evening.\n\nSam", 10 * time.Minute, true, false, ""},
	{"Archive", "Acme Cloud", "billing@acme.example", "Invoice #1031 for October", "Your invoice for October is ready. Total: 24.00 EUR.", 720 * time.Hour, true, false, ""},
}

func main() {
	dataDir := flag.String("data-dir", "", "data directory to create (must not exist)")
	flag.Parse()
	if *dataDir == "" {
		log.Fatal("give -data-dir")
	}
	if _, err := os.Stat(*dataDir); err == nil {
		log.Fatalf("%s exists; give a new folder", *dataDir)
	}

	mem := imapmemserver.New()
	u := imapmemserver.NewUser(email, password)
	for _, f := range []string{"INBOX", "Sent", "Drafts", "Junk", "Trash", "Archive"} {
		if err := u.Create(f, &imap.CreateOptions{}); err != nil {
			log.Fatal(err)
		}
	}
	now := time.Now()
	for i := len(mails) - 1; i >= 0; i-- {
		m := mails[i]
		ts := now.Add(-m.ago)
		to := email
		if m.from == email {
			to = "Jordan Lee <jordan@example.net>"
			if m.folder == "Drafts" {
				to = "Alex Kim <alex@studio.example>"
			}
		}
		extra := ""
		if m.reply != "" {
			id := "<" + strconv.Itoa(len(m.reply)) + "-root@demo.example>"
			extra = "In-Reply-To: " + id + "\r\nReferences: " + id + "\r\n"
		}
		raw := fmt.Sprintf("From: %s <%s>\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMessage-ID: <demo-%d@demo.example>\r\n%sMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n%s\r\n",
			m.fromName, m.from, to, m.subject, ts.Format(time.RFC1123Z), i, extra, m.body)
		var flags []imap.Flag
		if m.seen {
			flags = append(flags, imap.FlagSeen)
		}
		if m.flagged {
			flags = append(flags, imap.FlagFlagged)
		}
		if m.folder == "Drafts" {
			flags = append(flags, imap.FlagDraft)
		}
		if _, err := u.Append(m.folder, bytes.NewReader([]byte(raw)), &imap.AppendOptions{Time: ts, Flags: flags}); err != nil {
			log.Fatal(err)
		}
	}
	mem.AddUser(u)

	imapSrv := imapserver.New(&imapserver.Options{
		NewSession:   func(*imapserver.Conn) (imapserver.Session, *imapserver.GreetingData, error) { return mem.NewSession(), nil, nil },
		Caps:         imap.CapSet{imap.CapIMAP4rev1: {}, imap.CapIdle: {}, imap.CapMove: {}, imap.CapUIDPlus: {}},
		InsecureAuth: true,
		Logger:       log.New(io.Discard, "", 0),
	})
	imapLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	go func() { _ = imapSrv.Serve(imapLn) }()
	smtpSrv := smtp.NewServer(sink{})
	smtpSrv.AllowInsecureAuth = true
	smtpLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	go func() { _ = smtpSrv.Serve(smtpLn) }()

	ctx := context.Background()
	svc, err := core.New(ctx, core.Options{DataDir: *dataDir, AutoSync: false})
	if err != nil {
		log.Fatal(err)
	}
	port := func(l net.Listener) int { return l.Addr().(*net.TCPAddr).Port }
	acc, err := svc.AddAccount(ctx, core.AccountInput{
		Email: email, Name: "Sam Rivera", Username: email, Password: password, IsDefault: true,
		Sync:      &core.SyncRange{},
		Receiving: core.Server{Protocol: "imap", Host: "127.0.0.1", Port: port(imapLn), Security: core.SecurityNone},
		Sending:   core.Server{Protocol: "smtp", Host: "127.0.0.1", Port: port(smtpLn), Security: core.SecurityNone},
	})
	if err != nil {
		log.Fatal(err)
	}
	if err := svc.SyncNow(ctx, acc.ID); err != nil {
		log.Fatal(err)
	}
	svc.Close()
	fmt.Printf("demo mailbox ready: %s on 127.0.0.1:%d (IMAP) and :%d (SMTP)\n", email, port(imapLn), port(smtpLn))

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	<-stop
}

type sink struct{}

func (sink) NewSession(*smtp.Conn) (smtp.Session, error) { return &sinkSession{}, nil }

type sinkSession struct{}

func (*sinkSession) AuthMechanisms() []string { return []string{sasl.Plain} }
func (*sinkSession) Auth(string) (sasl.Server, error) {
	return sasl.NewPlainServer(func(_, _, _ string) error { return nil }), nil
}
func (*sinkSession) Mail(string, *smtp.MailOptions) error { return nil }
func (*sinkSession) Rcpt(string, *smtp.RcptOptions) error { return nil }
func (*sinkSession) Data(r io.Reader) error              { _, err := io.Copy(io.Discard, r); return err }
func (*sinkSession) Reset()                               {}
func (*sinkSession) Logout() error                        { return nil }
