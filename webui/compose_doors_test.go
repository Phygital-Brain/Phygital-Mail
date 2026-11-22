package webui

import (
	"testing"

	"github.com/Phygital-Brain/phygital-mail/core/coretest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Without a model set up the Assistant is off, and the compose page cannot
// search the mailbox: it has its own draft and the address completion only.
func TestComposeSearchMailNeedsTheAssistant(t *testing.T) {
	f := newFixture(t, coretest.WithoutAutoSync())
	d := f.draft(t, "new", 0)
	f.c.Attach(1, d.ID)
	f.e.Deliver(t, f.acc.ID, "INBOX", coretest.Msg("lena@partner.example", f.acc.Email, "Q4 partnership", "November works"))

	hits, err := f.page.SearchMail(f.ctx(1), "partnership")
	assert.ErrorIs(t, err, ErrAssistantOff)
	assert.Empty(t, hits, "no mail leaves through the compose page while the Assistant is off")

	// The address completion still works: writing a mail needs it.
	_, err = f.page.SearchContacts(f.ctx(1), "lena")
	require.NoError(t, err)

	// With a model set up, the quote picker finds the mail.
	llm := f.e.LLM(t)
	t.Cleanup(llm.Release)
	hits, err = f.page.SearchMail(f.ctx(1), "partnership")
	require.NoError(t, err)
	assert.Len(t, hits, 1)
}
