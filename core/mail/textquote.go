package mail

import (
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// textQuotes turns a plain-text quote written into an HTML mail ("> " lines
// joined by <br>, as a text reply or a model's draft leaves it) into the
// <blockquote> the reader folds, one level per ">": the quoted mail reads as a
// quote, not as lines of ">" signs. Only a run of two or more lines that each
// start with ">" in the same parent counts, so a lone line opening with ">"
// stays text.
func textQuotes(root *html.Node) {
	var parents []*html.Node
	walkNodes(root, func(n *html.Node) {
		if n.Type == html.ElementNode && n.DataAtom != atom.Blockquote && n.DataAtom != atom.Pre && n.DataAtom != atom.Code {
			parents = append(parents, n)
		}
	})
	for _, p := range parents {
		quoteRuns(p)
	}
}

// quoteRuns wraps each run of ">" lines among p's children: a line is the
// nodes between two <br>; it is quoted when its first text starts with ">".
func quoteRuns(p *html.Node) {
	type line struct{ nodes []*html.Node } // its nodes, with the <br> that ends it
	var lines []line
	var cur line
	for c := p.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.DataAtom != atom.Br && c.DataAtom != atom.Span && c.DataAtom != atom.A &&
			c.DataAtom != atom.B && c.DataAtom != atom.I && c.DataAtom != atom.Strong && c.DataAtom != atom.Em && c.DataAtom != atom.Font {
			return // a block child: the lines are not this parent's alone
		}
		cur.nodes = append(cur.nodes, c)
		if c.Type == html.ElementNode && c.DataAtom == atom.Br {
			lines, cur = append(lines, cur), line{}
		}
	}
	if len(cur.nodes) > 0 {
		lines = append(lines, cur)
	}
	quoted := func(l line) bool {
		for _, n := range l.nodes {
			t := n.Data // a text node's own text
			if n.Type != html.TextNode {
				t = nodeText(n)
			}
			t = strings.TrimLeft(t, " \t\u00a0")
			if t == "" {
				continue
			}
			return strings.HasPrefix(t, ">")
		}
		return false
	}
	for i := 0; i < len(lines); {
		if !quoted(lines[i]) {
			i++
			continue
		}
		j := i
		for j < len(lines) && quoted(lines[j]) {
			j++
		}
		if j-i >= 2 {
			bq := &html.Node{Type: html.ElementNode, Data: "blockquote", DataAtom: atom.Blockquote}
			p.InsertBefore(bq, lines[i].nodes[0])
			for _, l := range lines[i:j] {
				for k, n := range l.nodes {
					p.RemoveChild(n)
					if k == 0 || n.Type == html.TextNode {
						unquote(n)
					}
					bq.AppendChild(n)
				}
			}
			// The last <br> of the run is the quote's end, not a line in it.
			if last := bq.LastChild; last != nil && last.Type == html.ElementNode && last.DataAtom == atom.Br {
				bq.RemoveChild(last)
			}
			quoteRuns(bq) // the next level: lines that still start with ">"
		}
		i = j
	}
}

// unquote takes one ">" (and the space after it) off the start of n's text.
func unquote(n *html.Node) {
	if n.Type != html.TextNode {
		if n.FirstChild != nil {
			unquote(n.FirstChild)
		}
		return
	}
	t := n.Data
	trimmed := strings.TrimLeft(t, " \t\u00a0")
	if !strings.HasPrefix(trimmed, ">") {
		return
	}
	trimmed = strings.TrimPrefix(trimmed, ">")
	n.Data = strings.TrimPrefix(trimmed, " ")
}
