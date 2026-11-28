package mail

import (
	"strings"
	"testing"
)

// A plain-text quote in an HTML mail reads as a quote: the "> " lines become a
// blockquote (one per level), the signs gone; a lone ">" line stays text.
func TestTextQuotes(t *testing.T) {
	src := `<p>Hi,<br>see below.</p><p>On Tue, Rafael wrote:<br>&gt; First line<br>&gt; <br>&gt; Second line<br>&gt; &gt; Older line<br>&gt; &gt; Older two</p><p>&gt; not a quote alone</p>`
	got, _, _ := Sanitize(src, nil, false)
	if strings.Contains(got, "&gt; First") || strings.Contains(got, "&gt; Older") {
		t.Fatalf("the > signs stay: %s", got)
	}
	if strings.Count(got, "<blockquote>") != 2 {
		t.Fatalf("want a quote and the quote in it: %s", got)
	}
	if !strings.Contains(got, "&gt; not a quote alone") {
		t.Fatalf("a lone > line was taken for a quote: %s", got)
	}
	if !strings.Contains(got, "On Tue, Rafael wrote:") {
		t.Fatalf("the lead line is gone: %s", got)
	}
}
