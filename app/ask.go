package app

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/core/events"
	"github.com/Phygital-Brain/phygital-mail/internal/i18n"
	"github.com/Phygital-Brain/phygital-mail/internal/kit"
	"github.com/Phygital-Brain/phygital-mail/internal/theme"
	"github.com/egoist/mygo/ui"
)

// askPage is the Assistant section: the conversations in the sidebar and, in the
// content, the Assistant page (an embedded web page) showing the route's one (0:
// a new one).
type askPage struct {
	a       *App
	convs   []core.Conversation
	list    latest                 // the conversations; only the newest read applies
	version int64                  // the Assistant page's snapshot as of the last navigation here
	origin  atomic.Pointer[[2]int] // where the Assistant page's view is in the window, as last laid out
	// bar and field are the Assistant page's composer and its input, in the page's
	// coordinates: the toasts it asks for (App.AssistantToast) rise above them.
	bar, field ui.Rect
}

func newAskPage(a *App) *askPage { return &askPage{a: a} }

// convKey is the write-queue key of a conversation's writes.
func convKey(id int64) string { return "conv:" + strconv.FormatInt(id, 10) }

// refresh reads the conversations; navigated to, it tells the Assistant page the
// route's one.
func (p *askPage) refresh(hints []events.Event) {
	p.load()
	if hints == nil && p.a.assistantOpen != nil {
		p.version = p.a.assistantOpen(p.a.route.ConversationID)
	}
}

func (p *askPage) load() {
	a := p.a
	var cs []core.Conversation
	p.list.Run(a, func(ctx context.Context) (err error) {
		cs, err = a.svc.ListConversations(ctx, "ask")
		return err
	}, func(err error) {
		if err != nil {
			a.toastErr(err)
			return
		}
		p.convs = cs
	})
}

func (p *askPage) title(id int64) string {
	if i := slices.IndexFunc(p.convs, func(c core.Conversation) bool { return c.ID == id }); i >= 0 && p.convs[i].Title != "" {
		return p.convs[i].Title
	}
	return i18n.T("ask.untitled")
}

func (p *askPage) Title() (string, string) {
	conv := p.a.route.ConversationID
	if conv == 0 {
		return "", ""
	}
	return p.title(conv), i18n.T("ask.permissions")
}

// Sidebar: the page switch, New conversation, then the recent ones; a right click deletes one.
func (p *askPage) Sidebar(c *ui.Context) {
	a := p.a
	t, th := theme.Of(c), c.Theme()
	a.sidebarHead(c)
	newChat := kit.SidebarItem(c, kit.SidebarItemOpts{OnClick: func() { a.navigate(Route{Page: PageAssistant}) }}).Gap(th.Space(2.5)).Margin(0, sidebarInset(c), 0, 0)
	newChat.Children(func() {
		kit.SidebarIcon(c, newChat, "square-pen", false)
		ui.Text(c, i18n.T("ask.new"))
	})
	if len(p.convs) == 0 {
		return
	}
	kit.Text(c, i18n.T("ask.recent"), t.Text.Xs).TextColor(t.Muted).Padding(th.Space(3.5), th.Space(2)+sidebarInset(c), th.Space(1.5), th.Space(2))
	sidebarScroll(c, func() {
		for _, conv := range p.convs {
			id := conv.ID
			on := id == a.route.ConversationID
			kit.SidebarItem(c, kit.SidebarItemOpts{Selected: on, OnClick: func() { a.navigate(Route{Page: PageAssistant, ConversationID: id}) }}).
				Children(func() {
					ui.Text(c, p.title(id)).SingleLine().Grow(1).Shrink(1)
					// seen from another conversation: one answering, one waiting on the user
					switch {
					case conv.Answering:
						kit.Spinner(c).Size(th.Space(3.5), th.Space(3.5)).Shrink(0).Label(i18n.T("assistant.thinking"))
					case conv.Awaiting:
						kit.BadgeWith(c, i18n.T("assistant.approval.pending"), kit.BadgeOpts{Tone: kit.BadgeWarning}).Shrink(0)
					}
				}).
				ContextMenu(func(m *ui.Menu) {
					if m.Item(i18n.T("ask.delete")).Chosen() {
						p.a.deleteConversation(id)
					}
				})
		}
	})
}

// deleteConversation deletes a conversation; shown, a new one takes its
// place, and it leaves the history.
func (a *App) deleteConversation(id int64) {
	a.writes.Chain(convKey(id), func(ctx context.Context) error { return a.svc.DeleteConversation(ctx, id) }, func(err error) {
		if err != nil {
			a.toastErr(err)
			return
		}
		gone := func(r Route) bool { return r.Page == PageAssistant && r.ConversationID == id }
		a.history, a.ahead = slices.DeleteFunc(a.history, gone), slices.DeleteFunc(a.ahead, gone)
		if gone(a.route) {
			a.setRoute(Route{Page: PageAssistant})
			return
		}
		a.pages[PageAssistant].(*askPage).load()
	})
}

// Content is the Assistant page; without a model, how to add one, on a panel.
func (p *askPage) Content(c *ui.Context) {
	if p.a.settings.DefaultModel == "" {
		kit.Panel(c, panelRadius(c)).Grow(1).Children(func() { p.noModel(c) })
		return
	}
	p.a.makeAssistantView()
	if v := p.a.assistantView; v != nil {
		view := kit.WebView(c, v).Grow(1) // transparent: the page draws its own panels
		if b := view.Bounds(); b.W > 0 {
			p.origin.Store(&[2]int{int(b.X), int(b.Y)})
			if p.bar.W > 0 && p.field.W > 0 {
				kit.ToastBarRect(c, ui.Rect{X: b.X + p.bar.X, Y: b.Y + p.bar.Y, W: p.bar.W, H: p.bar.H},
					ui.Rect{X: b.X + p.field.X, Y: b.Y + p.field.Y, W: p.field.W, H: p.field.H})
			}
		}
	}
}

// AssistantToast shows text, which the Assistant page asks for, as a toast of kind
// (kit.ToastSuccess, ToastWarning, ToastError or "") over the page (UI thread).
func (a *App) AssistantToast(kind, text string) { a.toastAs(kind, text) }

// AssistantToastBar is where the Assistant page's composer and its input are, in the
// page's coordinates (UI thread): its toasts rise above them. Empty ones put
// them back in the panel's corner.
func (a *App) AssistantToastBar(bar, field ui.Rect) {
	p := a.pages[PageAssistant].(*askPage)
	p.bar, p.field = bar, field
}

func (p *askPage) noModel(c *ui.Context) {
	t, th := theme.Of(c), c.Theme()
	ui.Column(c).Grow(1).Center().Gap(th.Space(3)).Padding(th.Space(6)).Children(func() {
		ui.Text(c, i18n.T("ask.no_model")).TextColor(t.Muted).MaxWidth(theme.FormMaxWidth)
		kit.Button(c, i18n.T("ask.add_model"), kit.ButtonOpts{}).OnClick(p.a.OpenModels)
	})
}

// AssistantOrigin is where the Assistant page's view is in the window, in DIPs from its
// top-left: the page's menus pop up at their own position plus it. Safe off
// the UI thread; zero before the view has been laid out.
func (a *App) AssistantOrigin() (x, y int) {
	if p, ok := a.pages[PageAssistant].(*askPage); ok {
		if o := p.origin.Load(); o != nil {
			return o[0], o[1]
		}
	}
	return 0, 0
}

// OpenMessage opens message id in the reader (a mail the Assistant page cites).
func (a *App) OpenMessage(id int64) {
	var m core.MessageText
	a.query(func(ctx context.Context) (err error) {
		m, err = a.svc.GetMessageText(ctx, id) // no inline image is downloaded for a route
		return err
	}, func(err error) {
		if err != nil {
			a.toastErr(err)
			return
		}
		a.navigate(Route{Page: PageMail, View: core.View{Unified: "inbox"}, ThreadID: m.ThreadID, MessageID: id})
	})
}

// OpenSettings opens the settings, as the app menu's Settings… does.
func (a *App) OpenSettings() { a.navigate(Route{Page: PageSettings}) }

// OpenModels opens the model settings (the Assistant page's model chip).
func (a *App) OpenModels() { a.navigate(Route{Page: PageSettings, Settings: "models"}) }

// EditRule opens the rules editor on r, a rule Assistant proposed in conversation
// conv as approval when the user asked ask (Edit in the Editor): nothing is
// saved until the user saves it there, which ends the proposal as saved.
func (a *App) EditRule(r core.Rule, conv, approval int64, ask string) {
	p, ok := a.pages[PageSettings].(*settingsPage)
	if !ok {
		return
	}
	p.rules.assistantRule = &assistantProposal{rule: r, conv: conv, approval: approval, ask: ask}
	a.navigate(Route{Page: PageSettings, Settings: "rules"})
}

// NewConversation shows a new conversation, as the sidebar's New conversation does.
func (a *App) NewConversation() { a.navigate(Route{Page: PageAssistant}) }

// Search puts the cursor in the mail page's search field, as ⌘K and ⌘F do: the
// Assistant page forwards them, as native shortcuts miss keys it has.
func (a *App) Search() { a.openSearch() }

// Navigate goes back (dir < 0) or forward (dir > 0), as ⌘[ and ⌘] do: the
// Assistant page forwards them, as native shortcuts miss keys it has.
func (a *App) Navigate(dir int) {
	switch {
	case dir < 0:
		a.back()
	case dir > 0:
		a.forward()
	}
}

// ConversationCreated is told the Assistant page's first question made
// conversation id, under snapshot version: while the route still shows
// that version's new conversation it takes id in place (back and forward
// keep it), and the page is told it as a new version, so a page that
// reloaded meanwhile shows it too; the sidebar reads the conversations
// again either way.
func (a *App) ConversationCreated(id, version int64) {
	p := a.pages[PageAssistant].(*askPage)
	if r := &a.route; r.Page == PageAssistant && r.ConversationID == 0 && version == p.version {
		r.ConversationID = id
		if a.assistantCreated != nil {
			p.version = a.assistantCreated(id)
		}
	}
	p.load()
}

// SetAssistantPage gives the App the Assistant page's web view and open, which tells
// the page the route's conversation and returns its snapshot version;
// created does the same for a conversation the page's first question made.
// Call it before Start.
func (a *App) SetAssistantPage(view ui.NativeWebView, open, created func(conv int64) (version int64)) {
	a.assistantView, a.assistantOpen, a.assistantCreated = view, open, created
}

// SetAssistantMaker is SetAssistantPage made on first use: the page (a web
// process of its own) starts the first time the Assistant page shows, not
// with the app, so a session that never opens it never pays its memory.
// make returns nil when the page could not be made.
func (a *App) SetAssistantMaker(make func() ui.NativeWebView, open, created func(conv int64) (version int64)) {
	a.assistantMake, a.assistantOpen, a.assistantCreated = make, open, created
}

// makeAssistantView starts the Assistant page once, posted: making a web
// view may run the event loop, which a frame being built must not.
func (a *App) makeAssistantView() {
	if a.assistantView != nil || a.assistantMake == nil {
		return
	}
	make := a.assistantMake
	a.assistantMake = nil
	a.OnUI(func() {
		if v := make(); v != nil {
			a.assistantView = v
		}
	})
}

// SetAssistantAsk gives the App the hand-off of a question, quoting mail, to the
// Assistant page (the page starts the run itself, so it follows it and Stop
// works). Call it before Start.
func (a *App) SetAssistantAsk(ask func(query string, quoted ...core.MessageSummary)) {
	a.assistantAsk = ask
}

// askAssistant shows the Assistant page with query asked in a new conversation, quoting
// quoted. Without a default model it only navigates: the page says how to
// add one.
func (a *App) askAssistant(query string, quoted ...core.MessageSummary) {
	a.navigate(Route{Page: PageAssistant})
	if a.settings.DefaultModel != "" && a.assistantAsk != nil && strings.TrimSpace(query) != "" {
		a.assistantAsk(query, quoted...)
	}
}
