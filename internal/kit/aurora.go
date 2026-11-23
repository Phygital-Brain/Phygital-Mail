package kit

import (
	"github.com/Phygital-Brain/phygital-mail/internal/icons"
	"github.com/Phygital-Brain/phygital-mail/internal/theme"
	"github.com/egoist/mygo/ui"
)

// TileOpts style a TileButton, the Aurora design's square icon button: the
// rail's (40, radius 12), the top bar's and the list row's (34 or 40, radius
// 14). Active is a chosen rail button (the Selected fill); Field gives it the
// Field fill (the back button, a row's hover buttons).
type TileOpts struct {
	Size, Radius, Icon float32
	Active, Field      bool
	Disabled           bool
	Danger             bool
	// Content, when set, draws the tile's inside in place of the icon (the
	// rail's brand mark, which is two layers). It takes the tile's colour.
	Content func()
}

// TileButton is a square icon button named label for assistive technology,
// tests and its tooltip.
func TileButton(c *ui.Context, icon, label string, o TileOpts) ui.Element {
	t := theme.Of(c)
	b := ui.ButtonBase(c).Disabled(o.Disabled).DimDisabled(false).Label(label)
	b.Width(o.Size).Height(o.Size).Radius(o.Radius).Shrink(0).Justify(ui.Center).Transition(colors(theme.MotionFast))
	fg, bg := t.Muted, ui.Transparent
	if o.Field {
		fg, bg = t.Foreground, t.Field
	}
	hover := b.Hovered() && !o.Disabled
	switch {
	case o.Active:
		fg, bg = t.Foreground, t.Selected
	case hover:
		fg = t.Foreground
		if !o.Field {
			bg = t.Hover
		}
	}
	if hover && o.Danger {
		fg = t.Danger
	}
	if o.Disabled {
		fg = t.Idle
	}
	b.Background(bg).TextColor(fg)
	tooltip(c, b, label, false)
	size := o.Icon
	if size == 0 {
		size = theme.BarIcon
	}
	if o.Content != nil {
		return b.Children(o.Content)
	}
	return b.Children(func() { ui.Icon(c, icons.Get(icon)).Size(size, size) })
}

// Dot is a filled circle d across: an unread dot, an account's colour.
func Dot(c *ui.Context, d float32, fill ui.Color) ui.Element {
	return ui.Box(c).Size(d, d).Radius(theme.Of(c).Radius.Full).Background(fill).Shrink(0)
}

// MenuCardAt is PopoverAt in Aurora's menu look: a card 14 round with 8 of
// padding, a hairline ring and a soft shadow, as the folder and account menu
// has it. By the owner's choice it is see-through, not the spec's solid fill:
// what is behind it is blurred and tinted with Raised at theme.MenuTint, dense
// enough that the menu's own text wins over the list's.
func MenuCardAt(c *ui.Context, anchor ui.Element, open *bool, at, self ui.Anchor, topOffset float32, body func()) {
	t, th := theme.Of(c), c.Theme()
	k := enter(c, open, theme.MotionFast)
	ui.PopoverBase(c, anchor, open, func(panel ui.Element) {
		panel.AttachTo(anchor, at, self).Opacity(k).Margin(topOffset+rise(k), 0, 0, 0).Transition(leave(c))
		panel.Radius(theme.ControlRadius).Clip().Material(frostedMaterial(c, t.Raised.Alpha(theme.MenuTint))).Border(theme.Hairline, t.Line).Padding(th.Space(2))
		Elevate(c, panel, theme.ShadowPopover)
		body()
	})
}
