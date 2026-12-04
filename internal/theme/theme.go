// Package theme turns Phygital Mail's settings into semantic colors and sizes drawn
// from internal/palette, and installs them as the mygo theme.
package theme

import (
	"sync"
	"time"

	"github.com/Phygital-Brain/phygital-mail/core"
	p "github.com/Phygital-Brain/phygital-mail/internal/palette"
	"github.com/egoist/mygo/ui"
)

// Tokens are Phygital Mail's semantic colors and sizes, shadcn's neutral ones:
// Border outlines panels and cards, Input the controls (a step stronger in
// the dark), Ring the keyboard focus (at half opacity) and a hovered divider.
// Attention is the amber of
// status dots for a trouble that clears by itself, as a sync being retried
// (amber-500); Danger's red marks one that needs the user. Unread, the blue
// of the dot beside unread mail (blue-500).
type Tokens struct {
	Dark                                                            bool
	Window, Sidebar, Background, Foreground, Muted, Border, Primary ui.Color
	PrimaryText, Hover, Success                                     ui.Color
	// GlassBg, GlassBorder and GlassHover are the semantic tokens for frosted liquid glass surfaces
	// (popovers, dropdowns, and floating menus).
	GlassBg, GlassBorder, GlassHover ui.Color
	// MaterialPopover, MaterialDialog and MaterialBar are the tints of the
	// design's frosted materials over a backdrop blurred by MaterialBlur:
	// popovers, menus and toasts (macOS's menu gray at 84%, 80% in the
	// dark); dialogs (Raised at 80%); a bar the
	// content scrolls under (Background at 85%). GlassBorder edges them.
	MaterialPopover, MaterialDialog, MaterialBar ui.Color
	// HoverTint is a tint of the foreground for what sits on the window's
	// material (the page switch's track, the top bar's ghost buttons), which
	// a solid gray would cover; over white it is Hover's gray.
	HoverTint                                                       ui.Color
	WarningBg, WarningBorder, WarningText, Danger, DangerBg         ui.Color
	SuccessBg, SuccessBorder, SuccessText, DangerBorder, DangerText ui.Color
	// InfoBg, InfoBorder and InfoText are the blue of an informational
	// notice: blue-100 halfway to Background behind, -200 around, -700 text
	// (-950 halfway, -800, -300 in the dark).
	InfoBg, InfoBorder, InfoText   ui.Color
	InsBg, InsText, DelBg, DelText ui.Color
	Attention, Unread, Input, Ring ui.Color
	// Idle is the grey of a status dot with nothing to report (neutral-400).
	Idle ui.Color
	// Subdued is text a step under Foreground and over Muted, for what has
	// been seen: a read mail's lines in a list (neutral-700; neutral-300 in
	// the dark).
	Subdued ui.Color
	// Outline is the faint edge of a mark's tile: the foreground at 5%,
	// lighter than Border.
	Outline ui.Color
	// FloatInset is the color of a floating input's inner edge in the dark
	// appearance: white at 20%, drawn inset with no offset or spread and a
	// 1 px blur (FloatInsetBlur), rgba(255 255 255 / 0.2) 0 0 1px 0 inset.
	FloatInset ui.Color
	// DividerHover is a draggable divider hovered or dragged: a step darker
	// than Border.
	DividerHover ui.Color
	// Raised is a dialog's panel: Background in the light, a step up
	// (neutral-900) in the dark, so it stands off the window behind.
	Raised ui.Color
	// Scrim is a dialog's backdrop: black at 20% in either appearance, as
	// macOS dims a window under a sheet. AlertScrim is an alert's: macOS's
	// gray at 60% (neutral-900 in the dark).
	Scrim, AlertScrim ui.Color
	// Card is a settings section's fill: a borderless block of rows a step
	// off Background (neutral-50; neutral-900 in the dark).
	Card ui.Color
	// MarkTile is the tile under a provider's logo: white in either
	// appearance, as logos are drawn for white.
	MarkTile ui.Color
	// OnSolid is text on a solid status fill (the web pages' --destructive-foreground): white in either appearance.
	OnSolid ui.Color
	// Highlight marks matched text (search hits) in either appearance, with
	// HighlightText on it.
	Highlight, HighlightText ui.Color
	// Labels are the mail labels' colors in LabelNames' order; Label looks
	// one up by name. An array keeps Tokens comparable.
	Labels [len(LabelNames)]LabelColor
	// The Aurora design's own tokens (design/SPEC.md). Accent is the one blue,
	// Selected the fill of a chosen row or rail button, Field the fill of the
	// search box and ghost buttons, Faint dates and counts, Line the hairlines.
	// Base is the backdrop's colour under its two glows (GlowA at the bottom
	// left, GlowB at the top right); WindowGlass is the window over them.
	Accent, Selected, Field, Faint, Line, Base, GlowA, GlowB, WindowGlass ui.Color
	// Rail is the rail's tint; SkeletonA and SkeletonB the ends of a loading
	// pill's gradient.
	Rail, SkeletonA, SkeletonB ui.Color
	// Scale is the density (1.25 comfortable); outside this package sizes
	// come from c.Theme().Space(n), which it scales.
	FontSize, BodyFontSize, Scale float32
	Radius                        RadiusScale
	Text                          TextScale
}

// RadiusScale are corner radii, Tailwind v4's rounded-* steps (xs 2 … 4xl 32);
// they do not follow the density. Full rounds a box's short sides into half
// circles (renderers fit radii as CSS does).
type RadiusScale struct{ Xs, Sm, Md, Lg, Xl, X2l, X3l, X4l, Full float32 }

// TextScale are the interface's text sizes: Tailwind's steps and names (xs
// 12, sm 14, base 16, xl 20, 3xl 30), as the app's web pages have them, at
// the default font size. Sm is FontSize itself (the user's setting), the
// interface's text, and the others keep their distance from it; Xs is
// secondary text, hints and badges, and never under MinText. Base is dialog,
// card and section titles, Xl page headings, brand text and figures, X3l the
// onboarding headline. Mail bodies use BodyFontSize.
type TextScale struct{ Xs, Sm, Base, Xl, X3l float32 }

// LineUI is the line height of the interface's text, a multiple of its
// size, the same at every step: the CJK fallback font's own line (1.448),
// so that a line is as tall with CJK in it as without, and a row of a list
// is one height whatever its text. Apply sets it on the window's root, which
// every text inherits, overlays too; a text names a line height only to
// differ from it. Reading is mail bodies, translations and the drafts pane;
// Prose onboarding's and empty states' paragraphs; Lede onboarding's lede;
// Tight text in a box of fixed height.
const (
	LineUI                 = 1.45
	LineReading, LineProse = 1.75, 1.6
	LineLede, LineTight    = 1.7, 1
)

// Layout sizes that do not follow the density.
const (
	// Stroke is a control's border (inputs, buttons, checks), which their
	// heights count, and the room of one: a separator's, a row gap.
	Stroke       = 1
	MaterialTint = 0.6 // the light Window's opacity over the window material: lighter, as the design, yet still see-through (its 95% is over a bare wallpaper, not a material)
	// Hairline is a border one device pixel wide at any scale, for cards,
	// panels and dividers: MyGo rounds border widths to whole device pixels,
	// at least one. Borders only; a box or line this thin rounds away.
	Hairline        = 0.01
	SidebarWidth    = 248 // the page sidebars, until the user drags them
	SidebarMinWidth = 240 // the narrowest and widest a drag makes them
	SidebarMaxWidth = 480
	// SidebarCollapsePull is how far past SidebarMinWidth a drag goes on
	// before it folds the sidebar away.
	SidebarCollapsePull   = 80
	ListWidth             = 340 // the mail list column, until the user drags it
	ListMinWidth          = 280 // the narrowest and widest a drag makes it
	ListMaxWidth          = 560
	TopBarHeight          = 44  // the top bar's least height
	ContextBarHeight      = 40  // the non-macOS Mica context bar below the title bar
	TitleSearchWidth      = 360 // the top bar's search field, which shrinks in a narrow window
	SplitTitleSearchWidth = 400 // the centered search field in the split Windows/Linux title bar
	TitleNameMax          = 200 // the top bar's title, then its subtitle: longer ones end in …
	TitleSubMax           = 112
	SyncAccountMax        = 80   // the account's name in the sync status row
	DialogSmWidth         = 440  // confirmations
	BackdropBlur          = 4    // a frosted panel blurs what is behind it 4× this much
	MaterialBlur          = 25   // DIPs of Gaussian blur behind the design's materials (its blur/material 50 is a CSS blur radius twice this); shortcut: matched by eye on macOS only, recheck on Windows
	DialogLift            = 0.2  // a dialog's backdrop pads its bottom by this share of its height: the panel centred at 40%
	DialogMinTop          = 32   // yet a dialog stays at least this far below the window's top
	DialogTop             = 64   // a Top dialog's distance from the window's top
	SheetWidth            = 560  // DialogMd: forms, the add-account dialog
	DialogWideWidth       = 640  // DialogLg
	DialogWideMax         = 788  // DialogLg's tallest
	SheetMaxHeight        = 760  // DialogSm's and DialogMd's tallest
	AsideWidth            = 520  // onboarding's left panel, the brand's
	FormMaxWidth          = 520  // onboarding's form column
	DisplaySize           = 72   // the setup window's title, in the display face
	DisplayLineHeight     = 0.9  // its lines, set tight as the brand sets them
	PickMaxWidth          = 640  // onboarding's first step: three provider tiles a row
	ReaderNamedActions    = 640  // an open mail's top bar this wide shows Reply, Reply all and Forward by name
	SplitListPad          = 8    // the list's left inset beside an open mail
	RowAvatar             = 28   // a list row's sender picture
	ReplyShare            = 1.2  // a reply in the mail's pane takes this to the mail's 1 of the pane's height, until its page says how tall it is
	ReplyMailMin          = 160  // under a reply that grows with its text, the mail it answers keeps at least this
	ContentMaxWidth       = 1040 // settings pages
	RuleAsideWidth        = 340  // the rule editor's side panel
	RuleFieldWidth        = 108  // a rule condition's field select
	RuleOpWidth           = 96   // a rule condition's comparison select
	RuleActionWidth       = 200  // a rule action's kind select
	SettingsMaxWidth      = 880  // a settings page's column, beside the settings list
	SettingsControlWidth  = 240  // a settings row's input or select (a select may grow to SettingsSelectMax)
	SettingsSelectMax     = 280
	ViewGroupNameWidth    = 200 // a view group's name in the view editor
	// SignatureEditorHeight is a signature's editor, the same in both modes so
	// switching keeps the card's size: the page's toolbar over its editor, or
	// the native toolbar over MyGo's code editor; either scrolls inside.
	SignatureEditorHeight = 257
	HeadingGap            = 6  // a page heading to its subtitle
	SectionGap            = 10 // a section's title to its card
	PortWidth             = 90 // port fields
	ServerPortWidth       = 72 // the port field of an account's servers dialog, over its Port column
	SelectMinWidth        = 120
	FilterMenuMin         = 200 // a search filter chip's menu
	CiteCardWidth         = 320 // the mail a summary's cite shows on hover, as Assistant's
	CiteChip              = 16  // a summary's cite: its height, and least width
	DetailsWidth          = 400 // a message's details popover: who it went to, its date
	DetailsLabel          = 72  // its labels' column
	SyncMenuWidth         = 320 // the top bar's sync status list: compact, fitted popover
	SecurityCardWidth     = 320 // the reader's security explanation card
	LabelStrip            = 28  // the label color strip's height
	LabelThumb            = 35  // its thumb's height; it is as much wider than a cell
	LabelThumbRing        = 2   // the ring of the background the thumb sits on
	LabelIconCell         = 36  // a cell of the label icon grid
	ToastWidth            = 360 // a toast's width, the design's fixed one
	ToastStackInset       = 9   // each toast behind the front one is this much narrower on either side: 95%, then 90% of ToastWidth
	ToastMax              = 3   // toasts shown at once
	TitleButtonHeight     = 24  // buttons in the top bar
	PopupOffset           = 4   // room between a popup and its anchor
	SelectedBorder        = 2   // the border of a chosen tile
	GripWidth             = 3   // a resize grip's line, down the middle of the panels' gap
	GripHeight            = 56
	RingWidth             = 3    // shadcn's focused box ring, outside its border
	QuoteBar              = 2    // the bar left of a quote in a mail body
	ImagePlaceholder      = 64   // an image not loaded, when its size is unknown
	ReaderMaxWidth        = 4096 // the open mail's column: beside the list it follows the pane, whatever its width
	ReaderWideMaxWidth    = 4096 // the same, as the "wide" reading width has it: every choice follows the pane now
	ReaderFullMaxWidth    = 4096 // and with no practical limit: the pane's own width
	AttachmentWidth       = 282  // an attachment in the reading pane, with its download button
	DraftAttachmentWidth  = 286  // an attachment in the drafts pane
)

// Aurora's sizes and type (design/SPEC.md), in DIPs; they do not follow the
// density. Semibold is the weight of titles, buttons and an unread sender.
const (
	RailMargin, RailTop, RailBottom, RailGap, RailLogo = 14, 22, 18, 6, 30
	TileSize, TileRadius, TileIcon                     = 40, 12, 21 // a rail button
	TopBar, MainPadLeft, MainPadRight                  = 76, 18, 28
	MenuWidth, MenuIcon, MenuDot                       = 250, 18, 9
	SearchWidth, SearchHeight, SearchPad, SearchMin    = 250, 38, 14, 120
	SearchIcon, BarIcon, ChevronIcon                   = 17, 20, 18
	SearchRing                                         = 2 // the focus ring around the search field
	ButtonHeight, ButtonPadX                           = 38, 18
	RowHeight, RowDot, RowWho, RowDate                 = 60, 20, 226, 92 // the sender column holds a 28 picture and its gap before the name
	RowPadLeft, RowPadRight, RowDotSize                = 8, 16, 8
	RowAction, RowActionIcon, RowActionGap             = 34, 18, 4
	RowActionInset                                     = 14
	FilterHeight                                       = 28
	LabelDot                                           = 7      // a list row's label dot
	HitHeight, HitAvatar                               = 44, 24 // a search's section line (contact, attachment, command) and its avatar
	EmptyDisc, EmptyDiscIcon                           = 84, 34
	PillHeight, PillWho, PillSubject, PillDate         = 12, 96, 200, 40
	TextTitle, TextRow, TextDate, TextControl          = 22, 14, 12.5, 13.5
	TextCaption, TextGroup, TextEmpty, TextCount       = 12, 11, 20, 12
	TitleTracking, GroupTracking                       = -0.44, 0.88
	Semibold                                           = 600
	MenuTint                                           = 0.92 // the folder menu's tint over its blurred backdrop: see-through, text first
)

// MinText is the smallest text the interface draws, at any font-size setting.
const MinText = 12

// BoldWeight is the font weight of bold text in mail bodies and the editor.
const BoldWeight = 600

// HeadingScale is the size of mail body headings h1–h6 in body font sizes.
var HeadingScale = [6]float32{1.6, 1.4, 1.2, 1.1, 1, 1}

// Sizes of glyphs and small parts; they do not follow the density.
const (
	IconXs, IconSm, Icon, IconMd, IconLg, IconXl     = 12, 14, 16, 18, 20, 28
	ControlRadius, RailRadius, RailWidth             = 14, 22, 72     // Aurora: controls, the rail, its width
	Logo                                             = 64             // the About page's logo
	BrandLogo                                        = 48             // onboarding's brand mark, beside the name
	MarkSm, MarkMd, MarkLg, MarkXl                   = 16, 28, 40, 48 // provider marks
	ServiceMarkOffset                                = 4              // optical alignment with a service name's first line
	LabelChip, LabelChipX, LabelChipXIcon            = 20, 16, 10     // a mail label chip, its × and the ×'s glyph
	Control                                          = 16             // check boxes and radio buttons
	RadioDot, StatusDot, ThinkingDot                 = 8, 6, 5        // a chosen radio's dot; status dots; AI thinking pulse dots
	StatusBadge, StatusBadgeRing                     = 9, 1.5         // a status dot on a mark's corner: the 6 dot in a ring of the background
	SwitchWidth, SwitchHeight, SwitchThumb           = 32, 18, 14     // a switch's track and thumb
	SwitchInset                                      = (SwitchHeight - SwitchThumb) / 2
	StepDot, DoneBadge                               = 20, 36         // onboarding's check steps, done mark
	ThemeTileWidth, ThemeTileHeight, ThemeTileGap    = 76, 48, 10     // settings' theme pictures and the space between them
	TileRail, TileSide, TileInset, TileGap, TileLine = 8, 18, 6, 4, 3 // the parts of a theme picture
	SkeletonShort                                    = 160            // a placeholder row's shorter line
	OlderRowHeight                                   = 36             // the list's row while older mail loads from the server
	EmptyIcon, EmptyDescMax                          = 40, 400        // an empty state's icon tile; its text's widest
	TabUnderline                                     = 2              // the selected underline tab's bottom border
	Watermark                                        = 96             // the empty reader pane's bird
	FormLabelWidth, ModelIDInputWidth                = 96, 132        // a dialog form's label column; the add-model-ID field
	CardTracking                                     = 3              // a card value's letter spacing
	ReaderTitle, ReaderTitleLine                     = 28, 1.2        // the open mail's title: 28 at 600, line 1.2
)

// ShadowLayer is one layer of a drop shadow: its offset down, blur and
// spread (negative tucks it under the box), and its opacity of the ink.
type ShadowLayer struct{ Y, Blur, Spread, Alpha float32 }

// Elevation is a drop shadow of one or more layers, drawn in order.
type Elevation []ShadowLayer

// Shadows, Tailwind v4's as shadcn uses them: Xs under inputs, selects,
// checkboxes, outline buttons and the page panel; Sm under cards and the selected tab; Md
// under popovers and select lists; Lg under toasts and floating cards; Xl
// for anything above those; X2l under dialogs.
var (
	ShadowXs  = Elevation{{1, 2, 0, 0.05}}
	ShadowSm  = Elevation{{1, 3, 0, 0.1}, {1, 2, -1, 0.1}}
	ShadowMd  = Elevation{{4, 6, -1, 0.1}, {2, 4, -2, 0.1}}
	ShadowLg  = Elevation{{10, 15, -3, 0.1}, {4, 6, -4, 0.1}}
	ShadowXl  = Elevation{{20, 25, -5, 0.1}, {8, 10, -6, 0.1}}
	ShadowX2l = Elevation{{25, 50, -12, 0.25}}
)

// FloatInsetBlur is the blur of FloatInset's inner edge, in DIPs.
const FloatInsetBlur = 1

// ShadowFloat is a floating input's edge and lift in the light appearance: a
// 1 px ring of the ink at 4% (its outline), then two soft drops,
// 0 0 0 1px #0000000a, 0 2px 8px #0000000a, 0 4px 80px 8px #00000006. The dark
// appearance's is an inner edge, FloatInset.
var ShadowFloat = Elevation{{0, 0, 1, 0x0a / 255.0}, {2, 8, 0, 0x0a / 255.0}, {4, 80, 8, 0x06 / 255.0}}

// ShadowPopover is the drop of the design's popover material: popovers, menus
// and toasts, 0 8px 40px of the ink at 16% over 0 1px 3px at 8%.
var ShadowPopover = Elevation{{8, 40, 0, 0.16}, {1, 3, 0, 0.08}}

// sized fills the size tokens from the font size.
func sized(t Tokens) Tokens {
	f := t.FontSize
	t.Radius = RadiusScale{Xs: 2, Sm: 4, Md: 6, Lg: 8, Xl: 12, X2l: 16, X3l: 24, X4l: 32, Full: 9999} // Tailwind v4's
	t.Text = TextScale{Xs: max(MinText, f-2), Sm: f, Base: f + 2, Xl: f + 6, X3l: f + 16}
	return t
}

// LabelColor is one label color: Dot on the color picker, Fill under a label
// set by hand, Edge around one the model set, Text for its name and icon.
type LabelColor struct{ Dot, Fill, Edge, Text ui.Color }

// labelSteps are the label colors' Tailwind steps: 500, 100, 200, 700, 950, 800, 300.
var labelSteps = map[string][7]p.OKLCH{
	"red":     {p.Red500, p.Red100, p.Red200, p.Red700, p.Red950, p.Red800, p.Red300},
	"orange":  {p.Orange500, p.Orange100, p.Orange200, p.Orange700, p.Orange950, p.Orange800, p.Orange300},
	"amber":   {p.Amber500, p.Amber100, p.Amber200, p.Amber700, p.Amber950, p.Amber800, p.Amber300},
	"yellow":  {p.Yellow500, p.Yellow100, p.Yellow200, p.Yellow700, p.Yellow950, p.Yellow800, p.Yellow300},
	"lime":    {p.Lime500, p.Lime100, p.Lime200, p.Lime700, p.Lime950, p.Lime800, p.Lime300},
	"green":   {p.Green500, p.Green100, p.Green200, p.Green700, p.Green950, p.Green800, p.Green300},
	"emerald": {p.Emerald500, p.Emerald100, p.Emerald200, p.Emerald700, p.Emerald950, p.Emerald800, p.Emerald300},
	"teal":    {p.Teal500, p.Teal100, p.Teal200, p.Teal700, p.Teal950, p.Teal800, p.Teal300},
	"cyan":    {p.Cyan500, p.Cyan100, p.Cyan200, p.Cyan700, p.Cyan950, p.Cyan800, p.Cyan300},
	"sky":     {p.Sky500, p.Sky100, p.Sky200, p.Sky700, p.Sky950, p.Sky800, p.Sky300},
	"blue":    {p.Blue500, p.Blue100, p.Blue200, p.Blue700, p.Blue950, p.Blue800, p.Blue300},
	"indigo":  {p.Indigo500, p.Indigo100, p.Indigo200, p.Indigo700, p.Indigo950, p.Indigo800, p.Indigo300},
	"violet":  {p.Violet500, p.Violet100, p.Violet200, p.Violet700, p.Violet950, p.Violet800, p.Violet300},
	"fuchsia": {p.Fuchsia500, p.Fuchsia100, p.Fuchsia200, p.Fuchsia700, p.Fuchsia950, p.Fuchsia800, p.Fuchsia300},
	"pink":    {p.Pink500, p.Pink100, p.Pink200, p.Pink700, p.Pink950, p.Pink800, p.Pink300},
}

// LabelNames are the label colors' names, in the picker's order.
var LabelNames = [...]string{"gray", "red", "orange", "amber", "yellow", "lime", "green", "emerald", "teal", "cyan", "sky", "blue", "indigo", "violet", "fuchsia", "pink"}

// ShadowInk is the color of shadows: dark in either appearance, the
// foreground in the light and the background in the dark. Native (kit.Elevate)
// and the web (webui's --shadow-*) draw theirs with it.
func (t Tokens) ShadowInk() ui.Color {
	if t.Dark {
		return t.Background
	}
	return t.Foreground
}

// Label is the label color of a name; an unknown name is gray.
func (t Tokens) Label(name string) LabelColor {
	for i, n := range LabelNames {
		if n == name {
			return t.Labels[i]
		}
	}
	return t.Labels[0]
}

// labels: light -100 fill, -200 edge, -700 text; dark -950, -800, -300.
// Gray is neutral, its dot the primary.
func labels(t Tokens) (out [len(LabelNames)]LabelColor) {
	for i, name := range LabelNames {
		switch s, ok := labelSteps[name]; {
		case !ok && t.Dark:
			out[i] = LabelColor{t.Primary, p.Neutral800.Color(), p.Neutral700.Color(), p.Neutral300.Color()}
		case !ok:
			out[i] = LabelColor{t.Primary, p.Neutral100.Color(), p.Neutral200.Color(), p.Neutral700.Color()}
		case t.Dark:
			out[i] = LabelColor{s[0].Color(), s[4].Color(), s[5].Color(), s[6].Color()}
		default:
			out[i] = LabelColor{s[0].Color(), s[1].Color(), s[2].Color(), s[3].Color()}
		}
	}
	return out
}

// status are the colors both appearances share.
func status(t Tokens) Tokens {
	t.Success = p.Green600.Color()
	t.WarningBg, t.WarningBorder, t.WarningText = p.Amber50.Color(), p.Amber300.Color(), p.Amber800.Color()
	t.Danger, t.DangerBg, t.Attention, t.Unread = p.Red600.Color(), p.Red50.Color(), p.Amber500.Color(), p.Blue500.Color()
	t.SuccessBg, t.SuccessBorder, t.SuccessText = p.Green50.Color(), p.Green200.Color(), p.Green700.Color()
	t.DangerBorder, t.DangerText = p.Red200.Color(), p.Red700.Color()
	t.InsBg, t.InsText, t.DelBg, t.DelText = p.Green100.Color(), p.Green800.Color(), p.Red50.Color(), p.Red700.Color()
	t.Highlight, t.HighlightText = p.Yellow200.Color(), p.Neutral950.Color()
	if t.Dark { // Tailwind's dark pairing: -950 fill, -800 edge, -300 text
		t.WarningBg, t.WarningBorder, t.WarningText = p.Amber950.Color(), p.Amber800.Color(), p.Amber300.Color()
		t.DangerBg, t.DangerBorder, t.DangerText = p.Red950.Color(), p.Red800.Color(), p.Red300.Color()
		t.SuccessBg, t.SuccessBorder, t.SuccessText = p.Green950.Color(), p.Green800.Color(), p.Green300.Color()
		t.InsBg, t.InsText, t.DelBg, t.DelText = p.Green950.Color(), p.Green300.Color(), p.Red950.Color(), p.Red300.Color()
		t.Highlight, t.HighlightText = p.Yellow900.Color(), p.Yellow100.Color()
	}
	t.Labels = labels(t)
	blue := t.Label("blue")
	t.InfoBg, t.InfoBorder, t.InfoText = blue.Fill.Mix(t.Background, 0.5), blue.Edge, blue.Text
	t.FontSize, t.BodyFontSize, t.Scale = 14, 14, 1
	return sized(t)
}

// Light is the light appearance: Aurora's light colours.
func Light() Tokens {
	ink := ui.Hex("#141824")
	return aurora(status(Tokens{
		Window: ui.Hex("#FCFDFE"), Sidebar: ui.Hex("#FCFDFE"),
		Background: p.White.Color(), Foreground: ink, Subdued: ui.Hex("#3B4256"), Muted: ui.Hex("#5C657C"),
		Border: ink.Alpha(0.07), Input: ink.Alpha(0.12), Ring: ui.Hex("#2D7CFF"), Idle: p.Neutral400.Color(), Outline: ink.Alpha(0.05), DividerHover: ink.Alpha(0.14), MarkTile: p.White.Color(), OnSolid: p.White.Color(), Raised: p.White.Color(), Card: ui.Hex("#F6F8FC"), Scrim: p.Black.Color().Alpha(0.2), AlertScrim: p.MacAlertGray.Color().Alpha(0.6),
		Primary: ui.Hex("#2D7CFF"), PrimaryText: p.White.Color(),
		HoverTint: ui.Hex("#2D7CFF").Alpha(0.06),
		Hover:     ui.Hex("#2D7CFF").Alpha(0.06),
		GlassBg:   p.White.Color().Alpha(0.70), GlassBorder: ink.Alpha(0.12), GlassHover: ui.Hex("#2D7CFF").Alpha(0.06),
		MaterialPopover: p.White.Color().Alpha(0.9), MaterialDialog: p.White.Color().Alpha(0.8), MaterialBar: p.White.Color().Alpha(0.85),
	}), auroraLight)
}

// Dark is the dark appearance: Aurora's dark colours.
func Dark() Tokens {
	ink := ui.Hex("#E4EEF7")
	return aurora(status(Tokens{
		Dark:   true,
		Window: ui.Hex("#0C0F16"), Sidebar: ui.Hex("#0C0F16"),
		Background: ui.Hex("#0F121B"), Foreground: ink, Subdued: ui.Hex("#C3CEDC"), Muted: ui.Hex("#9BA7BB"),
		Border: ink.Alpha(0.07), Input: ink.Alpha(0.12), Ring: ui.Hex("#2D7CFF"), Idle: ui.Hex("#7C889C"), Outline: ink.Alpha(0.05), DividerHover: ink.Alpha(0.16), MarkTile: p.White.Color(), OnSolid: p.White.Color(), FloatInset: p.White.Color().Alpha(0.2), Raised: ui.Hex("#1B1F2A"), Card: ui.Hex("#161A25"), Scrim: p.Black.Color().Alpha(0.2), AlertScrim: ui.Hex("#1B1F2A").Alpha(0.6),
		Primary: ui.Hex("#2D7CFF"), PrimaryText: p.White.Color(),
		HoverTint: ink.Alpha(0.05),
		Hover:     ink.Alpha(0.05),
		GlassBg:   ui.Hex("#1B1F2A").Alpha(0.80), GlassBorder: ink.Alpha(0.1), GlassHover: ink.Alpha(0.06),
		MaterialPopover: ui.Hex("#1B1F2A").Alpha(0.9), MaterialDialog: ui.Hex("#1B1F2A").Alpha(0.8), MaterialBar: ui.Hex("#0F121B").Alpha(0.85),
	}), auroraDark)
}

// AccountDot is the colour of the i'th account's dot in the folder menu.
func AccountDot(i int) ui.Color {
	dots := [...]string{"#2D7CFF", "#A78BFA", "#34D399", "#F59E0B", "#F472B6", "#22D3EE"}
	return ui.Hex(dots[i%len(dots)])
}

// The brand's own colours (brand/src), the same in every theme: the setup
// window's brand panel keeps its night whatever the theme is.
var (
	BrandNight = ui.Hex("#0B0D12")
	BrandPaper = ui.Hex("#F1EDE4")
	BrandBlue  = ui.Hex("#2D7CFF")
	BrandLine  = ui.Hex("#1C212B")
)

// auroraSet is the Aurora-only part of a palette.
type auroraSet struct{ selected, field, faint, base, glowA, glowB, glass, rail ui.Color }

var (
	auroraDark  = auroraSet{ui.Hex("#2D7CFF").Alpha(0.14), ui.RGBA(255, 255, 255, 0.05), ui.Hex("#7C889C"), ui.Hex("#0B0D12"), ui.Hex("#2A3F86"), ui.Hex("#4A2F80"), ui.RGBA(16, 19, 28, 0.86), ui.RGBA(255, 255, 255, 0.04)}
	auroraLight = auroraSet{ui.Hex("#2D7CFF").Alpha(0.10), ui.RGBA(20, 24, 36, 0.04), ui.Hex("#68718A"), ui.Hex("#EEF2FB"), ui.Hex("#BCD6FF"), ui.Hex("#F0C9EE"), ui.RGBA(255, 255, 255, 0.82), ui.RGBA(11, 13, 18, 0.035)}
)

func aurora(t Tokens, a auroraSet) Tokens {
	t.Accent, t.Selected, t.Field, t.Faint, t.Line = ui.Hex("#2D7CFF"), a.selected, a.field, a.faint, t.Border
	t.Base, t.GlowA, t.GlowB, t.WindowGlass, t.Rail = a.base, a.glowA, a.glowB, a.glass, a.rail
	t.SkeletonA, t.SkeletonB = ui.RGBA(128, 140, 170, 0.14), ui.RGBA(128, 140, 170, 0.26)
	t.Unread = t.Accent
	return t
}

// FromSettings picks the appearance (Theme "system" follows systemDark), the
// font sizes, and the density: comfortable rows and paddings are 1.25×.
func FromSettings(st core.Settings, systemDark bool) Tokens {
	t := Light()
	if st.Theme == "dark" || (st.Theme == "system" || st.Theme == "") && systemDark {
		t = Dark()
	}
	if st.FontSize > 0 {
		t.FontSize = float32(st.FontSize)
	}
	t.BodyFontSize = t.FontSize // 0 follows the interface
	if st.BodyFontSize > 0 {
		t.BodyFontSize = float32(st.BodyFontSize)
	}
	if st.Density == "comfortable" {
		t.Scale = 1.25
	}
	return sized(t)
}

var (
	mu     sync.Mutex
	themes = map[Tokens]*ui.Theme{} // one per Tokens, so a frame's theme leads back to them
	tokens = map[*ui.Theme]Tokens{}
)

// Mono is the font for code-like text: the system's monospace font.
const Mono = "monospace"

// Apply makes the frame draw with t: mygo's theme for the appearance with
// t's colors, the system's font and t's font size, and LineUI for every
// text's lines. Of(c) returns t afterwards.
func Apply(c *ui.Context, t Tokens) {
	mu.Lock()
	th, ok := themes[t]
	if !ok {
		th = mygoTheme(t)
		themes[t], tokens[th] = th, t
	}
	mu.Unlock()
	c.SetTheme(th)
	c.Root().LineHeight(LineUI)
}

func mygoTheme(t Tokens) *ui.Theme {
	th := *ui.LightTheme()
	if t.Dark {
		th = *ui.DarkTheme()
	}
	th.Background, th.Surface, th.SurfaceHover, th.SurfacePressed = t.Background, t.Background, t.Hover, t.Border
	th.Border, th.Text, th.TextMuted = t.Border, t.Foreground, t.Muted
	th.Accent, th.AccentText = t.Primary, t.PrimaryText
	th.AccentHover, th.AccentPressed = t.Primary.Mix(t.Background, 0.1), t.Primary.Mix(t.Background, 0.2)
	th.Danger, th.Warning, th.Success = t.Danger, t.Attention, t.Success
	th.Selection, th.Focus, th.Scrollbar = t.Primary.Alpha(0.15), t.Ring.Alpha(0.5), t.Muted.Alpha(0.5)
	th.Inverse, th.InverseText = t.Foreground, t.Background
	th.Radius, th.Spacing = t.Radius.Lg, 4*t.Scale // Space(n) is n Tailwind units
	th.Font, th.FontSize = "", t.Text.Sm
	return &th
}

// Of returns the tokens Apply gave this frame, or, without Apply, the
// default ones for the window's appearance.
func Of(c *ui.Context) Tokens {
	th := c.Theme()
	mu.Lock()
	t, ok := tokens[th]
	mu.Unlock()
	if ok {
		return t
	}
	if th.Dark {
		return Dark()
	}
	return Light()
}

// Component transitions: MotionFast for hover and selection, MotionBase for moves.
const (
	MotionFast = 120 * time.Millisecond
	MotionBase = 200 * time.Millisecond
	// MotionOffset is how far, in DIPs, an overlay rises as it comes in.
	MotionOffset = 4

	SkeletonPulse = 1500 * time.Millisecond // one dim-and-return of a Skeleton
	ThinkingPulse = 1200 * time.Millisecond // one wave cycle across AI thinking dots and sparkles
	CursorBlink   = 900 * time.Millisecond  // one dim-and-return of the streaming AI typing cursor
)
