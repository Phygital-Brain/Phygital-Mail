package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"path"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Phygital-Brain/phygital-mail/app"
	"github.com/Phygital-Brain/phygital-mail/core"
	"github.com/Phygital-Brain/phygital-mail/core/events"
	gomail "github.com/Phygital-Brain/phygital-mail/core/mail"
	"github.com/Phygital-Brain/phygital-mail/internal/i18n"
	"github.com/Phygital-Brain/phygital-mail/internal/syslang"
	"github.com/Phygital-Brain/phygital-mail/ownerlock"
	"github.com/Phygital-Brain/phygital-mail/rpc"
	"github.com/Phygital-Brain/phygital-mail/rpcbind"
	"github.com/egoist/mygo"
)

// inMain is true only when main() entered on the process's main OS thread;
// in-process tests calling run on spawned goroutines stay off mygo.App.Run.
var inMain bool

type headlessPlatform interface {
	app.NotificationSink
	BindTray(trayActions)
	SetTrayVisible(visible bool)
	SetTrayQuitStop(on bool)
	SetTrayUnread(n int)
	SetSignInCodes(codes []core.SignInCode)
	ShowSignInCode(code *core.SignInCode)
	SetThemeSource(theme string)
	SetLanguage(uiLang, sysLang string)
}

type headlessDesktop struct {
	translator  func() core.SystemTranslator
	openURL     func(string) error
	printPDF    func(context.Context, string) ([]byte, error)
	post        func(func())
	clock       app.Clock
	newPlatform func(dataDir string, svc *core.Service) headlessPlatform
	run         func(ctx context.Context, ready func(stop func())) (started bool, err error)
}

var chooseHeadlessDesktop = defaultHeadlessDesktop

func defaultHeadlessDesktop() *headlessDesktop {
	if !inMain || os.Getenv("PHYGITAL_MAIL_HEADLESS_DESKTOP") == "0" || !hasGraphicalSession() {
		return nil
	}
	return mygoHeadlessDesktop()
}

func linuxHasDisplay(getenv func(string) string) bool {
	return getenv("DISPLAY") != "" || getenv("WAYLAND_DISPLAY") != ""
}

// mygoHeadlessDesktop runs the native event loop as an accessory process (no
// Dock or switcher entry, no single-instance lock, no persistent window) so
// the tray, notifications, system translation, link opening and temporary
// hidden PDF pages work as they do in the interface.
func mygoHeadlessDesktop() *headlessDesktop {
	var plat *platform
	var svc *core.Service // main thread, as the clicks
	var dataDir string
	return &headlessDesktop{
		translator: systemTranslator,
		openURL:    mygo.Shell.OpenExternal,
		printPDF:   printPDF,
		post:       mygo.RunOnMain,
		newPlatform: func(dir string, s *core.Service) headlessPlatform {
			svc, dataDir = s, dir
			plat = &platform{dataDir: dir, svc: s}
			return plat
		},
		run: func(ctx context.Context, ready func(stop func())) (bool, error) {
			mygo.App.SetName("Phygital Mail")
			mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
			disableAutomaticTermination()
			offClosed := mygo.App.OnWindowAllClosed(func() {}) // temporary PDF or banner windows close without quitting
			defer offClosed()
			offLocale := mygo.App.OnLocaleChanged(func(locale string) {
				i18n.SetLanguage(locale)
				if plat != nil && plat.updateTray != nil {
					plat.updateTray()
				}
			})
			defer offLocale()
			offClick := mygo.App.OnNotificationClick(func(id string) {
				if svc != nil {
					showUI(svc, dataDir, id)
				}
			})
			defer offClick()
			// Phygital Mail opened again (Dock, Finder) while only this backend runs:
			// the system may hand the reopen to it, the same bundle.
			offActivate := mygo.App.OnActivate(func(visible bool) {
				backendReopened(visible, func() {
					mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
				}, func() {
					if svc != nil {
						showUI(svc, dataDir, app.OpenWindow)
					}
				})
			})
			defer offActivate()
			defer context.AfterFunc(ctx, mygo.App.Quit)()
			started := false
			mygo.App.WhenReady(func() {
				started = true
				if ctx.Err() != nil {
					mygo.App.Quit()
					return
				}
				ready(mygo.App.Quit)
			})
			err := mygo.App.Run()
			return started, err
		},
	}
}

// backendReopened handles Phygital Mail opened again while only the backend runs.
// macOS brings the running process to the front for the open, and on
// current versions makes it a regular app with its own Dock tile and menu
// bar, the accessory policy set at start notwithstanding: the backend leaves
// the Dock again (accessory) before it hands the open to an interface, which
// would otherwise show a second Phygital Mail in the Dock (#793). show starts or
// shows the interface, when no window of the backend shows.
func backendReopened(visible bool, accessory, show func()) {
	accessory()
	if !visible {
		show()
	}
}

// headless owns dataDir and serves the Local API until ctx ends, then closes
// the server, the notifier, the Service and the lock, in that order. Logs go
// to stderr through Service.Redact. uiStarted: the interface started it, so
// external access follows Settings.LocalAPI and the interface's quit stops it
// (StopUIBackend), and under mygo dev its going in any way (StopWithUI); a
// user's --headless serves external clients always and outlives any
// interface. A failed start exits with the code the interface
// tells the user by (exitAnotherOwner, exitLockFailed, exitOpenDenied, else 1).
func headless(ctx context.Context, dataDir string, stderr io.Writer, uiStarted bool) int {
	ignoreSIGPIPE()
	detect := sync.OnceValue(syslang.Detect) // macOS asks a subprocess: meanwhile the lock is taken
	go detect()
	release, err := ownerlock.Acquire(dataDir)
	// The interface's backend waits a little for one still quitting (a
	// version replacement, a quit just before) before it exits for the
	// interface to start another (connectBackend, up to ownerWait).
	for wait := time.Now().Add(ownerRetry); uiStarted && errors.Is(err, ownerlock.ErrAnotherOwner) && time.Now().Before(wait) && ctx.Err() == nil; {
		time.Sleep(100 * time.Millisecond)
		release, err = ownerlock.Acquire(dataDir)
	}
	lang := detect()
	if errors.Is(err, ownerlock.ErrAnotherOwner) {
		i18n.SetLanguage(lang)
		fmt.Fprintln(stderr, i18n.T("app.another_owner"))
		return exitAnotherOwner
	}
	if err != nil {
		fmt.Fprintln(stderr, "phygital-mail:", err)
		return exitLockFailed
	}
	defer release()
	reg, err := registrySource()
	if err != nil {
		fmt.Fprintln(stderr, "phygital-mail:", err)
		return 1
	}
	if d := chooseHeadlessDesktop(); d != nil && d.run != nil {
		// The Service and the Local API start now, beside AppKit's launch. The
		// quit the launch hands over comes later: a stop asked before it waits.
		var stopMu sync.Mutex
		var quit func()
		stopAsked := false
		lazyStop := func() {
			stopMu.Lock()
			q := quit
			stopAsked = q == nil
			stopMu.Unlock()
			if q != nil {
				q()
			}
		}
		type coreResult struct {
			hs   *headlessServer
			code int
		}
		coreCh := make(chan coreResult, 1)
		go func() {
			hs, code := startHeadlessCore(ctx, dataDir, stderr, lang, reg, d, lazyStop, uiStarted)
			coreCh <- coreResult{hs, code}
		}()
		coreDone := sync.OnceValue(func() coreResult { return <-coreCh })
		var shutdown func() int
		code := 0
		started, err := d.run(ctx, func(stop func()) {
			stopMu.Lock()
			quit = stop
			asked := stopAsked
			stopMu.Unlock()
			r := coreDone()
			code = r.code
			if r.hs == nil {
				stop()
				return
			}
			shutdown = r.hs.shutdown
			r.hs.attach()
			if asked {
				stop()
			}
		})
		if !started {
			// AppKit never became ready: stop what started early, then serve without a desktop.
			if r := coreDone(); r.hs != nil {
				r.hs.shutdown()
			}
		}
		if started {
			if shutdown == nil { // ready was skipped (ctx ended first): the early core still runs
				r := coreDone()
				code = r.code
				if r.hs != nil {
					shutdown = r.hs.shutdown
				}
			}
			if shutdown != nil {
				code = shutdown()
			}
			if err != nil && code == 0 {
				fmt.Fprintln(stderr, "phygital-mail:", err)
				return 1
			}
			return code
		}
		if ctx.Err() != nil {
			return 0
		}
	}
	waitCtx, stopWait := context.WithCancel(ctx)
	defer stopWait()
	shutdown, code := startHeadlessServer(ctx, dataDir, stderr, lang, reg, nil, stopWait, uiStarted)
	if shutdown == nil {
		return code
	}
	<-waitCtx.Done()
	return shutdown()
}

// attachWait bounds how long a Local API call waits for the desktop to attach.
const attachWait = 5 * time.Second

func startHeadlessServer(ctx context.Context, dataDir string, stderr io.Writer, lang string, reg *core.RegistrySource, d *headlessDesktop, onStop func(), uiStarted bool) (func() int, int) {
	hs, code := startHeadlessCore(ctx, dataDir, stderr, lang, reg, d, onStop, uiStarted)
	if hs == nil {
		return nil, code
	}
	hs.attach()
	return hs.shutdown, 0
}

// headlessServer is a started Service and Local API whose desktop parts (the
// platform, tray and notifier) wait for attach.
type headlessServer struct {
	attach   func() // builds the platform, tray and notifier; call once, on the main thread
	shutdown func() int
}

// startHeadlessCore starts the Service and serves the Local API without any
// AppKit call, so it can run while the application launches. The desktop parts
// follow in attach. Until then the two hooks the platform answers (TrayShown,
// NotifyMCPSend) wait for it, and the event pump holds events back (the bus
// queues them), so no call or event sees a half-built desktop.
func startHeadlessCore(ctx context.Context, dataDir string, stderr io.Writer, lang string, reg *core.RegistrySource, d *headlessDesktop, onStop func(), uiStarted bool) (*headlessServer, int) {
	opts := core.Options{
		DataDir:           dataDir,
		AutoSync:          true,
		LabelMail:         true,
		SecurityMail:      true,
		SystemLanguage:    lang,
		Registry:          reg,
		ModelsDev:         "", // Phygital Mail: no call to models.dev; model names come from the provider
		AppVersion:        app.Version,
		AppleIntelligence: appleIntelligence(),
		GuardCoreML:       guardCoreML(),
		ExternalDir:       externalDir(dataDir),
	}
	if d != nil {
		if d.translator != nil {
			// Safe before AppKit is ready: it loads the bridge dylib (Dlopen) and
			// asks an OS version; translating runs later, once the main queue drains.
			opts.SystemTranslator = d.translator()
		}
		opts.OpenURL = d.openURL
		opts.PrintPDF = d.printPDF
	}
	attached := make(chan struct{}) // closed once the platform is set or will never be
	var trayShown func() bool       // set with the platform, before attached closes
	// waitAttached reports whether the platform is settled. It reads nothing
	// the attach step writes unless attached is closed (that close orders the
	// writes first), and gives up after attachWait or when ctx ends.
	waitAttached := func() bool {
		t := time.NewTimer(attachWait)
		defer t.Stop()
		select {
		case <-attached:
		case <-ctx.Done():
		case <-t.C:
		}
		select {
		case <-attached:
			return true
		default:
			return false
		}
	}
	if uiStarted {
		opts.StopUIBackend = onStop
		opts.StopWithUI = os.Getenv("MYGO_ENV") == "development" // mygo dev runs the interface so; we inherit it
	}
	opts.TrayShown = func() bool { return waitAttached() && trayShown != nil && trayShown() }
	var notifyMCP func(id int64) bool // set with the platform, before attached closes
	if d != nil && d.newPlatform != nil {
		opts.NotifyMCPSend = func(id int64) bool { return waitAttached() && notifyMCP != nil && notifyMCP(id) }
	}
	kr, err := keyringFromEnv()
	if err != nil {
		fmt.Fprintln(stderr, "phygital-mail:", err)
		return nil, 1
	}
	opts.Keyring = kr
	svc, err := core.New(ctx, opts)
	if err != nil {
		fmt.Fprintln(stderr, "phygital-mail:", err)
		if errors.Is(err, fs.ErrPermission) {
			return nil, exitOpenDenied
		}
		return nil, 1
	}
	old := slog.Default() // the log package follows slog's default
	slog.SetDefault(slog.New(newLogHandler(logOutput(stderr), svc.Redact)))
	closeSvc := func() {
		svc.Close() // still logging through Redact
		slog.SetDefault(old)
	}

	// No interface is in front yet: a backend the interface started follows
	// Background sync until one reports foreground (a login start under Always keep receiving may
	// never get one). The user's --headless has no window to be behind.
	st, stErr := svc.GetSettings(ctx)
	if stErr == nil && uiStarted {
		svc.SetInboxOnly(st.BackgroundSync != core.BackgroundSyncAll)
	}
	external := true
	if uiStarted {
		external = stErr == nil && st.LocalAPI
	}
	srv, err := rpcbind.ListenWith(dataDir, svc, rpcbind.ListenOptions{Version: app.Version, External: external, UIStarted: uiStarted})
	if err != nil {
		slog.Error("listen", "err", err)
		closeSvc()
		return nil, 1
	}

	var notifier *app.MailNotifier
	var tray *backendTray
	var attachOnce sync.Once
	closeAttached := func() { attachOnce.Do(func() { close(attached) }) }
	// attach runs on the main thread once AppKit is ready; it is the only part
	// that needs the platform, so the Local API already serves before it.
	attach := func() {
		defer closeAttached()
		var sink app.NotificationSink = noNotifySink{}
		var post func(func())
		var clock app.Clock
		logWarn := func(format string, args ...any) { slog.Warn(fmt.Sprintf(format, args...)) }
		if d != nil {
			clock = d.clock
			post = d.post
			if post == nil {
				var postMu sync.Mutex
				post = func(fn func()) {
					postMu.Lock()
					defer postMu.Unlock()
					fn()
				}
			}
			if d.newPlatform != nil {
				if plat := d.newPlatform(dataDir, svc); plat != nil {
					sink = plat
					notifyMCP = func(id int64) bool { return notifyMCPSend(plat, id) }
					if ts, ok := plat.(interface{ TrayShown() bool }); ok {
						trayShown = ts.TrayShown
					}
					tray = newBackendTray(svc, plat, lang, post, clock, logWarn, func(what string) { showUI(svc, dataDir, what) },
						func() { quitFromTray(svc, onStop) })
				}
			}
		}
		notifier = app.NewMailNotifier(app.MailNotifierDeps{
			Svc:        svc,
			Sink:       sink,
			Clock:      clock,
			Foreground: svc.UIForeground,
			Language:   func() string { return lang },
			Post:       post,
			Logf:       logWarn,
		})
		if tray != nil {
			post(tray.Start)
		}
	}
	// Subscribed now: the bus queues what arrives before attach, in order.
	ch, unsub := svc.Subscribe()
	pumpDone := make(chan struct{})
	go func() {
		defer close(pumpDone)
		for ev := range ch {
			if uiStarted && ev.Type == events.SettingsChanged {
				go followLocalAPI(ctx, svc, srv) // it may wait for dropped clients' calls: not on the pump
			}
			<-attached // the notifier and tray exist (or never will)
			if notifier != nil {
				notifier.HandleEvent(ev)
			}
			if tray != nil {
				tray.HandleEvent(ev)
			}
		}
	}()

	slog.Info("serving the Local API", "socket", srv.Path())
	serveCtx, stopServe := context.WithCancel(ctx)
	serveDone := make(chan error, 1)
	go func() {
		err := srv.Serve(serveCtx) // Serve closes srv once serveCtx ends
		if err != nil {
			srv.Close()
		}
		serveDone <- err
		if onStop != nil {
			onStop()
		}
	}()

	return &headlessServer{attach: attach, shutdown: func() int {
		closeAttached() // first: frees hooks and the pump waiting for a desktop, which would hold Serve's Close
		stopServe()
		err := <-serveDone
		unsub()
		<-pumpDone
		if notifier != nil {
			notifier.Close()
		}
		if tray != nil {
			tray.Close()
		}
		if err != nil {
			slog.Error("serve", "err", err)
		}
		closeSvc()
		if err != nil {
			return 1
		}
		return 0
	}}, 0
}

// notifyMCPSend posts send request id's notification on sink, naming no mail
// content; its click opens the request's confirmation (app.App.Open).
func notifyMCPSend(sink app.NotificationSink, id int64) bool {
	if !sink.NotificationsSupported() {
		return false
	}
	err := sink.Notify(app.Notification{ID: "mcp_send:" + strconv.FormatInt(id, 10), Title: "Phygital Mail", Body: i18n.McpSendWaiting()})
	if err != nil {
		slog.Warn("notify: MCP send", "err", err)
	}
	return err == nil
}

// followMu keeps followLocalAPI's turns in order.
var followMu sync.Mutex

// followLocalAPI turns external access on srv on or off as Settings.LocalAPI
// now says (AI apps), for a backend the interface started.
func followLocalAPI(ctx context.Context, svc *core.Service, srv *rpc.Server) {
	followMu.Lock()
	defer followMu.Unlock()
	st, err := svc.GetSettings(ctx)
	if err == nil {
		err = srv.SetExternal(st.LocalAPI)
		if err != nil && st.LocalAPI { // say so where it was asked for: the switch goes back off
			st.LocalAPI = false
			if _, serr := svc.SetSettings(ctx, st); serr != nil {
				err = errors.Join(err, serr)
			}
		}
	}
	if err != nil && ctx.Err() == nil {
		slog.Warn("local API: following the setting", "err", err)
	}
}

// quitFromTray is the tray's Quit and Stop Receiving: with an interface connected, it
// asks it to quit first (QuitRequested), so it saves what it holds, and the
// backend stops once it has quit (Service.StopWhenUIQuits); stop is the
// backend's usual close path. An interface that cancels its quit (unsaved
// edits kept) comes back to the front and the backend keeps running:
// stopping it would end that interface and lose the edits.
func quitFromTray(svc *core.Service, stop func()) {
	if stop == nil {
		return
	}
	if !svc.UIConnected() {
		stop()
		return
	}
	svc.StopWhenUIQuits(stop)
	svc.Publish(events.Event{Type: events.QuitRequested})
}

// uiCmd is the interface the backend starts on dataDir to open what: this
// executable, not headless, outliving the backend (detachBackend). Tests swap it.
var uiCmd = func(dataDir, what string) (*exec.Cmd, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	argv := uiArgv(runtime.GOOS, exe, "--data-dir", dataDir, "--open", what)
	cmd := exec.Command(argv[0], argv[1:]...)
	detachBackend(cmd)
	return cmd, nil
}

// uiArgv runs exe with args: on macOS, from inside a .app, through
// LaunchServices (open -n -a), so the interface's window comes to the front.
func uiArgv(goos, exe string, args ...string) []string {
	macOS := path.Dir(exe) // a darwin path: slash-separated whatever OS the test runs on
	if bundle := path.Dir(path.Dir(macOS)); goos == "darwin" && path.Base(macOS) == "MacOS" && strings.HasSuffix(bundle, ".app") {
		return append([]string{"/usr/bin/open", "-n", "-a", bundle, "--args"}, args...)
	}
	return append([]string{exe}, args...)
}

// showUI opens what in the interface (app.App.Open: app.OpenWindow,
// app.OpenCompose or a notification id), for the tray's Open and Compose and
// a click on one of the backend's notifications: a connected interface is asked on its events, else
// one is started (uiCmd). The interface dedupes clicks, as macOS may hand one
// to it as well; a second interface started meanwhile hands its --open to the
// first (OnSecondInstance).
func showUI(svc *core.Service, dataDir, what string) {
	if svc.UIReady() { // one starting or quitting would drop the request: another is started, and hands it on
		ev := events.Event{Type: events.NotificationClicked, Notification: what}
		switch what {
		case app.OpenWindow:
			ev = events.Event{Type: events.OpenRequested}
		case app.OpenCompose:
			ev = events.Event{Type: events.ComposeRequested}
		}
		svc.Publish(ev)
		return
	}
	cmd, err := uiCmd(dataDir, what)
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		slog.Warn("starting the interface", "err", err)
		return
	}
	go func() { _ = cmd.Wait() }() // reaps it; its exit is its own
}

type systemClock struct{}

func (systemClock) Now() time.Time                                  { return time.Now() }
func (systemClock) AfterFunc(d time.Duration, f func()) func() bool { return time.AfterFunc(d, f).Stop }

type traySnapshot struct {
	st          core.Settings
	inboxUnread int
	codes       []core.SignInCode
}

type backendTray struct {
	svc     *core.Service
	plat    headlessPlatform
	sysLang string
	post    func(func())
	clock   app.Clock
	logf    func(string, ...any)
	show    func(what string) // showUI
	onQuit  func()

	ctx    context.Context
	cancel context.CancelFunc

	syncMu     sync.Mutex
	syncingAll bool

	timerMu   sync.Mutex
	codesStop func() bool

	loadPosted atomic.Bool // a requestLoad is posted and has not run yet

	settings     core.Settings
	trayUnread   int
	codesStarted time.Time
	codes        []core.SignInCode
	codesReady   bool
	loading      bool
	again        bool
	closed       bool
}

func newBackendTray(svc *core.Service, plat headlessPlatform, sysLang string, post func(func()), clock app.Clock, logf func(string, ...any), show func(string), onQuit func()) *backendTray {
	if clock == nil {
		clock = systemClock{}
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &backendTray{
		svc:        svc,
		plat:       plat,
		sysLang:    sysLang,
		post:       post,
		clock:      clock,
		logf:       logf,
		show:       show,
		onQuit:     onQuit,
		ctx:        ctx,
		cancel:     cancel,
		trayUnread: -1,
	}
}

func (t *backendTray) Start() {
	t.codesStarted = t.clock.Now().Truncate(time.Second)
	t.plat.BindTray(trayActions{
		open:     func() { t.show(app.OpenWindow) },
		compose:  func() { t.show(app.OpenCompose) },
		syncAll:  t.syncAll,
		hide:     t.hideTrayIcon,
		quit:     t.quit,
		quitStop: t.onQuit,
	})
	snap, err := t.readSnapshot(t.ctx, t.clock.Now())
	if err != nil {
		t.logf("tray: reading initial state: %v", err)
		snap.st.ShowTrayIcon = true
	}
	t.settings = snap.st
	t.plat.SetThemeSource(snap.st.Theme)
	t.plat.SetLanguage(snap.st.UILanguage, t.sysLang)
	t.plat.SetTrayVisible(snap.st.ShowTrayIcon)
	t.plat.SetTrayQuitStop(snap.st.BackgroundReceive == core.BackgroundReceiveAlways)
	t.updateUnread(snap.inboxUnread)
	if err == nil {
		t.applyCodes(snap.codes)
	}
	t.scheduleCodesTimer()
}

// quit is the tray's Quit: under Always keep receiving (BackgroundReceiveAlways) with an
// interface connected it only asks the interface to quit, receiving going on;
// otherwise (nothing else to quit) it is onQuit, as Quit and Stop Receiving is.
func (t *backendTray) quit() {
	go func() {
		st, err := t.svc.GetSettings(t.ctx)
		if err == nil && st.BackgroundReceive == core.BackgroundReceiveAlways && t.svc.UIConnected() {
			t.svc.Publish(events.Event{Type: events.QuitRequested})
			return
		}
		t.onQuit()
	}()
}

func (t *backendTray) syncAll() {
	t.syncMu.Lock()
	if t.syncingAll || t.ctx.Err() != nil {
		t.syncMu.Unlock()
		return
	}
	t.syncingAll = true
	ctx := t.ctx
	t.syncMu.Unlock()
	go func() {
		defer func() {
			t.syncMu.Lock()
			t.syncingAll = false
			t.syncMu.Unlock()
		}()
		accs, err := t.svc.ListAccounts(ctx)
		if err != nil {
			if ctx.Err() == nil {
				t.logf("tray: listing accounts: %v", err)
			}
			return
		}
		var wg sync.WaitGroup
		for _, acc := range accs {
			if acc.Kind == core.KindLocalArchive {
				continue
			}
			id := acc.ID
			wg.Go(func() {
				if err := t.svc.SyncNow(ctx, id); err != nil && !errors.Is(err, context.Canceled) && ctx.Err() == nil {
					t.logf("tray: syncing account %d: %v", id, err)
				}
			})
		}
		wg.Wait()
	}()
}

func (t *backendTray) hideTrayIcon() {
	ctx := t.ctx
	go func() {
		st, err := t.svc.GetSettings(ctx)
		if err != nil {
			if ctx.Err() == nil {
				t.logf("tray: reading settings: %v", err)
			}
			return
		}
		if !st.ShowTrayIcon {
			return
		}
		st.ShowTrayIcon = false
		if _, err := t.svc.SetSettings(ctx, st); err != nil {
			if ctx.Err() == nil {
				t.logf("tray: hiding tray icon: %v", err)
			}
			return
		}
		t.post(t.requestLoad)
	}()
}

func (t *backendTray) HandleEvent(ev events.Event) {
	switch ev.Type {
	case events.SignInCodePreview:
		if mygo.IsDev() && len(ev.MessageIDs) == 1 {
			go t.previewCode(ev.MessageIDs[0], ev.Kind == "link")
		}
		return
	case events.RunsChanged, events.ApprovalsChanged, events.MCPSendsChanged,
		events.ImportProgress, events.SkillsChanged, events.SyncStarted,
		events.SyncFailed, events.MCPChanged, events.ModelsChanged,
		events.OutboxChanged, events.SignaturesChanged:
		return
	}
	// Coalesced, and off the pump: post waits for the main thread, and the
	// pump's subscription drops what waits too long.
	if t.loadPosted.CompareAndSwap(false, true) {
		go t.post(func() { t.loadPosted.Store(false); t.requestLoad() })
	}
}

// previewCode shows messageID's sign-in code card (link: its sign-in link
// card) for a development build's interface (SignInCodePreview), with a
// made-up code or link when the message has none. Off the main thread.
func (t *backendTray) previewCode(messageID int64, link bool) {
	m, err := t.svc.GetMessage(t.ctx, messageID, false)
	if err != nil {
		t.logf("preview sign-in code: %v", err)
		return
	}
	code := core.SignInCode{MessageID: messageID, From: m.From, ReceivedAt: t.clock.Now()}
	if link {
		code.Link, code.LinkKind = gomail.ActionLink(m.Subject, m.Text, m.HTML)
		if code.Link == "" {
			code.Link, code.LinkKind = "https://example.com/magic-link", gomail.LinkSignIn
		}
	} else {
		code.Code = cmp.Or(gomail.SignInCode(m.Subject, m.Text, m.HTML), "482913")
	}
	t.post(func() { t.plat.ShowSignInCode(&code) })
}

func (t *backendTray) Close() {
	t.cancel()
	t.stopCodesTimer()
	t.post(func() {
		t.closed = true
		t.plat.ShowSignInCode(nil)
	})
}

func (t *backendTray) stopCodesTimer() {
	t.timerMu.Lock()
	stop := t.codesStop
	t.codesStop = nil
	t.timerMu.Unlock()
	if stop != nil {
		stop()
	}
}

func (t *backendTray) scheduleCodesTimer() {
	t.stopCodesTimer()
	if t.closed || t.ctx.Err() != nil {
		return
	}
	if len(t.codes) == 0 {
		return // new codes come with new mail, an event; the timer only ages shown ones out
	}
	wait := 30 * time.Second
	now := t.clock.Now()
	for _, code := range t.codes {
		wait = min(wait, max(time.Second, code.ReceivedAt.Add(15*time.Minute).Sub(now)))
	}
	t.timerMu.Lock()
	if t.ctx.Err() == nil {
		t.codesStop = t.clock.AfterFunc(wait, func() {
			t.post(t.requestLoad)
		})
	}
	t.timerMu.Unlock()
}

func (t *backendTray) requestLoad() {
	if t.closed || t.ctx.Err() != nil {
		return
	}
	if t.loading {
		t.again = true
		return
	}
	t.stopCodesTimer()
	t.loading = true
	ctx := t.ctx
	now := t.clock.Now()
	go func() {
		snap, err := t.readSnapshot(ctx, now)
		t.post(func() { t.applySnapshot(snap, err) })
	}()
}

func (t *backendTray) readSnapshot(ctx context.Context, now time.Time) (traySnapshot, error) {
	st, err := t.svc.GetSettings(ctx)
	if err != nil {
		return traySnapshot{}, err
	}
	accs, err := t.svc.ListAccounts(ctx)
	if err != nil {
		return traySnapshot{}, err
	}
	inbox := 0
	for _, acc := range accs {
		fs, err := t.svc.ListFolders(ctx, acc.ID)
		if err != nil {
			return traySnapshot{}, err
		}
		for _, f := range fs {
			if f.Role == "inbox" {
				inbox += f.Unread
			}
		}
	}
	codes, err := t.svc.RecentSignInCodes(ctx, now)
	if err != nil {
		return traySnapshot{}, err
	}
	return traySnapshot{st: st, inboxUnread: inbox, codes: codes}, nil
}

func (t *backendTray) applySnapshot(snap traySnapshot, err error) {
	t.loading = false
	if t.closed || t.ctx.Err() != nil {
		return
	}
	if err != nil {
		t.logf("tray: refreshing state: %v", err)
	} else {
		if snap.st.Theme != t.settings.Theme {
			t.plat.SetThemeSource(snap.st.Theme)
		}
		if snap.st.UILanguage != t.settings.UILanguage {
			t.plat.SetLanguage(snap.st.UILanguage, t.sysLang)
		}
		if snap.st.ShowTrayIcon != t.settings.ShowTrayIcon {
			t.plat.SetTrayVisible(snap.st.ShowTrayIcon)
		}
		if snap.st.BackgroundReceive != t.settings.BackgroundReceive {
			t.plat.SetTrayQuitStop(snap.st.BackgroundReceive == core.BackgroundReceiveAlways)
		}
		t.settings = snap.st
		t.updateUnread(snap.inboxUnread)
		t.applyCodes(snap.codes)
	}
	if t.again {
		t.again = false
		t.requestLoad()
		return
	}
	t.scheduleCodesTimer()
}

func (t *backendTray) applyCodes(codes []core.SignInCode) {
	fg := t.svc.UIForeground()
	if len(codes) > 0 && (t.codesReady || !codes[0].ReceivedAt.Before(t.codesStarted)) && !fg &&
		t.settings.NotifyNewMail && t.settings.NotifyPreview && t.plat.SignInCodeBannerSupported() &&
		!slices.ContainsFunc(t.codes, func(old core.SignInCode) bool { return old.MessageID == codes[0].MessageID }) {
		t.plat.ShowSignInCode(&codes[0])
	}
	t.codes, t.codesReady = codes, true
	t.plat.SetSignInCodes(codes)
	if !t.settings.NotifyNewMail || !t.settings.NotifyPreview || len(codes) == 0 || fg {
		t.plat.ShowSignInCode(nil)
	}
}

func (t *backendTray) updateUnread(inbox int) {
	badge := inbox
	if !t.settings.UnreadInMenuBar || !t.settings.ShowTrayIcon {
		badge = 0
	}
	if badge != t.trayUnread {
		t.trayUnread = badge
		t.plat.SetTrayUnread(badge)
	}
}

// newLogHandler is a text handler on w that redacts the message and every
// attribute (keys, string and other values, groups) before it formats them,
// so escaping cannot hide a secret from redact.
func newLogHandler(w io.Writer, redact func(string) string) slog.Handler {
	return redactHandler{slog.NewTextHandler(w, nil), redact}
}

type redactHandler struct {
	slog.Handler
	redact func(string) string
}

func (h redactHandler) Handle(ctx context.Context, r slog.Record) error {
	out := slog.NewRecord(r.Time, r.Level, h.redact(r.Message), r.PC)
	r.Attrs(func(a slog.Attr) bool { out.AddAttrs(h.attr(a)); return true })
	return h.Handler.Handle(ctx, out)
}

func (h redactHandler) WithAttrs(as []slog.Attr) slog.Handler {
	clean := make([]slog.Attr, len(as))
	for i, a := range as {
		clean[i] = h.attr(a)
	}
	return redactHandler{h.Handler.WithAttrs(clean), h.redact}
}

func (h redactHandler) WithGroup(name string) slog.Handler {
	return redactHandler{h.Handler.WithGroup(h.redact(name)), h.redact}
}

func (h redactHandler) attr(a slog.Attr) slog.Attr {
	v := a.Value.Resolve()
	switch v.Kind() {
	case slog.KindGroup:
		g := v.Group()
		clean := make([]slog.Attr, len(g))
		for i, ga := range g {
			clean[i] = h.attr(ga)
		}
		v = slog.GroupValue(clean...)
	case slog.KindString, slog.KindAny:
		v = slog.StringValue(h.redact(v.String()))
	}
	return slog.Attr{Key: h.redact(a.Key), Value: v}
}
