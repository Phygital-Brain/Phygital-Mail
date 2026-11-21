package kit

import (
	"github.com/Phygital-Brain/phygital-mail/internal/theme"
	"github.com/egoist/mygo/ui"
)

// Elevate gives e the shadow s, each layer in the ink: dark in either
// appearance, as shadcn's black shadows are.
func Elevate(c *ui.Context, e ui.Element, s theme.Elevation) ui.Element {
	ink := theme.Of(c).ShadowInk()
	for _, l := range s {
		e.Shadow(0, l.Y, l.Blur, l.Spread, ink.Alpha(l.Alpha))
	}
	return e
}
