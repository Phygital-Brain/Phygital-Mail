package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Phygital Mail's search: words in any order, parts of words, no accent
// difference, quoted phrases, and the best match first.
func TestSearchWordsInAnyOrderRanked(t *testing.T) {
	e := newSyncEnv(t)
	e.put(t, "INBOX", eml("old@x", "billing@namecheap.example", "alice@example.com", "Your invoice from Namecheap", "Mon, 05 Oct 2026 09:00:00 +0000", "Thank you for the payment."))
	e.put(t, "INBOX", eml("body@x", "news@x", "alice@example.com", "Weekly news", "Tue, 06 Oct 2026 09:00:00 +0000", "A long story. It names namecheap once, far from the word invoice, among many other words about other things."))
	e.put(t, "INBOX", eml("pt@x", "joao@x", "alice@example.com", "Reunião em São Paulo", "Wed, 07 Oct 2026 09:00:00 +0000", "Até amanhã."))
	e.put(t, "INBOX", eml("none@x", "bob@x", "alice@example.com", "Lunch", "Thu, 08 Oct 2026 09:00:00 +0000", "See you at noon."))
	e.sync(t)
	subjects := func(q string) []string {
		got, err := e.s.Search(bg, e.acc.ID, q, 10)
		require.NoError(t, err, q)
		out := []string{}
		for _, m := range got {
			out = append(out, m.Subject)
		}
		return out
	}
	assert.Equal(t, []string{"Your invoice from Namecheap", "Weekly news"}, subjects("namecheap invoice"),
		"both words, any order; the subject match ranks over the newer body match")
	assert.Equal(t, []string{"Your invoice from Namecheap"}, subjects(`"invoice from namecheap"`), "a quoted phrase stays together")
	assert.Equal(t, []string{"Your invoice from Namecheap", "Weekly news"}, subjects("invoic"), "a part of a word")
	assert.Equal(t, []string{"Reunião em São Paulo"}, subjects("sao paulo reuniao"), "accents do not matter")
	assert.Equal(t, []string{"Reunião em São Paulo"}, subjects("reunião em"), "a short word joins the others")
	assert.Empty(t, subjects("namecheap lunch"), "every word must be in the mail")
}
