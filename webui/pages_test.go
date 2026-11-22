package webui

import (
	"context"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type pageKey struct{}

// pageCtx is a call from the page with key k.
func pageCtx(k any) context.Context { return context.WithValue(context.Background(), pageKey{}, k) }

func TestPageRolesRegistered(t *testing.T) {
	p := NewPages(func(ctx context.Context) any { return ctx.Value(pageKey{}) })
	assistant, win := new(int), new(int) // a registered page; a window's page
	id := p.Register(assistant, "assistant")
	got, err := p.Caller(pageCtx(assistant), "assistant")
	require.NoError(t, err)
	assert.Equal(t, id, got)
	k, ok := p.Key(id)
	assert.True(t, ok)
	assert.Same(t, assistant, k)
	role, ok := p.Role(assistant)
	assert.True(t, ok)
	assert.Equal(t, "assistant", role)
	_, ok = p.Role(win)
	assert.False(t, ok, "not registered")

	_, err = p.Caller(pageCtx(assistant), "reader")
	assert.ErrorIs(t, err, ErrWrongPage, "another role")
	_, err = p.Caller(pageCtx(win), "assistant")
	assert.ErrorIs(t, err, ErrWrongPage, "a window's page")
	_, err = p.Caller(context.Background(), "assistant")
	assert.ErrorIs(t, err, ErrWrongPage, "no page")

	p.Unregister(assistant)
	_, err = p.Caller(pageCtx(assistant), "assistant")
	assert.ErrorIs(t, err, ErrWrongPage, "unregistered")
	_, ok = p.Role(assistant)
	assert.False(t, ok, "unregistered")
	_, ok = p.Key(id)
	assert.False(t, ok)
	assert.NotEqual(t, id, p.Register(assistant, "assistant"), "IDs are not reused")
}

// The compose page lives in the main window beside the readers, the
// Assistant page and the signature page, so its window names nothing: a page
// registered as another role (here a reader) is refused by every ComposePage
// method, even with a draft attached under its own page ID, and touches nothing.
func TestPageRolesComposeFromReader(t *testing.T) {
	f, d, _ := assistantFixture(t, "<p>Hello</p>")
	const readerKey = 1000
	rid := f.pages.Register(readerKey, "reader")
	f.c.Attach(rid, d.ID) // were the role not checked, this would be its draft
	ctx := f.ctx(readerKey)
	refused := func(err error, what string) { assert.ErrorIs(t, err, ErrWrongPage, what) }
	_, err := f.page.Load(ctx)
	refused(err, "Load")
	_, err = f.page.Latest(ctx)
	refused(err, "Latest")
	_, err = f.page.Save(ctx, ComposeEdit{Body: "<p>pwned</p>", Revision: d.Revision})
	refused(err, "Save")
	_, err = f.page.SetAccount(ctx, f.acc.ID, d.Revision)
	refused(err, "SetAccount")
	_, err = f.page.AddAttachments(ctx, d.Revision)
	refused(err, "AddAttachments")
	_, err = f.page.RemoveAttachment(ctx, 1, d.Revision)
	refused(err, "RemoveAttachment")
	_, err = f.page.Send(ctx, d.Revision, "", 0)
	refused(err, "Send")
	_, err = f.page.PopupMenu(ctx, []MenuEntry{{ID: "x", Label: "x"}}, 0, 0)
	refused(err, "PopupMenu")
	refused(f.page.Toast(ctx, "", "x"), "Toast")
	refused(f.page.ToastBar(ctx, ui.Rect{}, ui.Rect{}), "ToastBar")
	refused(f.page.TitleBar(ctx, "x", ""), "TitleBar")
	refused(f.page.Closed(ctx, 1, true), "Closed")
	refused(f.page.Leave(ctx), "Leave")
	_, err = f.page.AssistantInfo(ctx)
	refused(err, "AssistantInfo")
	_, err = f.page.Ask(ctx, "hi", nil, "", "", "")
	refused(err, "Ask")
	_, err = f.page.Skill(ctx, "shorter", "", "")
	refused(err, "Skill")
	_, err = f.page.Follow(ctx)
	refused(err, "Follow")
	refused(f.page.Stop(ctx, 1), "Stop")
	_, err = f.page.Decide(ctx, 1, true)
	refused(err, "Decide")
	_, err = f.page.Undo(ctx)
	refused(err, "Undo")
	_, err = f.page.SearchMail(ctx, "x")
	refused(err, "SearchMail")
	_, err = f.page.SearchContacts(ctx, "x")
	refused(err, "SearchContacts")
	_, err = f.page.Models(ctx)
	refused(err, "Models")
	refused(f.page.CheckCited(ctx, 1), "CheckCited")
	refused(f.page.OpenLink(ctx, "https://example.com"), "OpenLink")
	opened := false
	f.page.d.OpenModels = func() { opened = true }
	refused(f.page.OpenModels(ctx), "OpenModels")
	assert.False(t, opened, "another page cannot open the model settings")

	got := f.stored(t, d.ID)
	assert.Equal(t, d.Revision, got.Revision, "the draft is untouched")
	cs, err := f.e.Svc.ListConversations(t.Context(), "assist")
	require.NoError(t, err)
	assert.Empty(t, cs, "no conversation made")
	assert.Empty(t, f.events(rid))

	// The compose page itself, page 1, still reaches its draft.
	_, err = f.page.Load(f.ctx(1))
	require.NoError(t, err)
}
