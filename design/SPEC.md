# Phygital Mail design spec: Aurora

Source of truth: `design/html/aurora-*.html` (CSS inside each file) and `design/src/gen.py`. Pictures: `design/png/aurora-*.png`. If this file and the HTML differ, the HTML wins. Tell the design session.

Mood: soft, airy, calm greys, one blue accent, gentle pastel glow behind frosted glass. Dark is the default. Light has a switch (sun/moon button at the bottom of the rail).

Contrast checked: Muted and Faint text pass 4.5:1 on the window colour in dark and on white in light (Faint on the tinted hover row is about 3.9:1, fine for dates).

## Font
- System font only: `-apple-system`, "SF Pro Text", "Helvetica Neue", sans-serif.
- Base size 14px. Weight 500 for UI text.
- Title "Inbox": 22px, weight 600, letter spacing -0.02em.
- Row sender: 14px, 600 if unread, 500 if read. Row subject: 500 if unread, 400 if read. Preview: 14px, muted colour. Date: 12.5px, faint colour.
- Search, buttons, chips: 13.5px (chips 13px). Button weight 600.
- Mail title (open mail): 28px, 600, line height 1.2, spacing -0.025em.
- Mail body: 15.5px, line height 1.65, 92% opacity. Paragraph gap 16px.
- Compose subject: 19px, 600. Compose fields: 14px, label 13px faint.

## Colours (hex or rgba)
| Token | Dark | Light |
|---|---|---|
| Window | rgba(16,19,28,.86) | rgba(255,255,255,.82) |
| Rail | rgba(255,255,255,.04) | rgba(11,13,18,.035) |
| Text | #E4EEF7 | #141824 |
| Muted | #9BA7BB | #5C657C |
| Faint | #7C889C | #68718A |
| Line | rgba(228,238,247,.07) | rgba(20,24,36,.07) |
| Hover | rgba(228,238,247,.05) | rgba(45,124,255,.06) |
| Selected | rgba(45,124,255,.14) | rgba(45,124,255,.10) |
| Field (search, ghost buttons) | rgba(255,255,255,.05) | rgba(20,24,36,.04) |
| Accent | #2D7CFF | #2D7CFF |
| On accent | #FFFFFF | #FFFFFF |
| Assistant box / chip tint | rgba(45,124,255,.10) box, .12 chip | same |

Backdrop glow (behind the window):
- Dark: base #0B0D12. Blue glow #2A3F86 at bottom left (900x600, fades out at 60%). Violet glow #4A2F80 at top right (800x500, 60%).
- Light: base #EEF2FB. Blue glow #BCD6FF at bottom left. Pink glow #F0C9EE at top right.
- Window blur: 30px (macOS vibrancy is fine instead).

## Shape and size
- Mockup window: 1224 x 764 inside a 1280 x 820 page (28px margin). The real app window fills the screen. Window radius 26px.
- Window shadow: dark 0 30px 80px rgba(0,0,0,.45); light 0 30px 80px rgba(0,0,0,.14). Plus a 1px ring in the Line colour.
- Control radius 14px. Round things (avatar, chips, dots) 999px.
- Rail: 72px wide, floating. 14px margin on top, left and bottom. Radius 22px. Top padding 22px, bottom 18px. Gap between buttons 6px.
- Rail button: 40 x 40, radius 12px, icon 21px, line 1.6px. Active button: Selected colour behind, Text colour icon. Others: Muted colour. Logo mark 30px at top, 18px gap below.
- Rail order: Mail, Sent, Starred, Calendar, Assistant. Bottom: theme switch, settings.
- Main area: left padding 18px, right padding 28px. Top bar 76px high. Search 250 x 38, radius 14px, 14px side padding. "New mail" button 38px high, radius 14px, 18px side padding, Accent fill, soft shadow 0 6px 16px rgba(45,124,255,.28) in light only (none in dark).
- Menu icon and chevron around "Inbox": 20px and 18px. Folder and account menu opens under "Inbox" (not drawn in the mockups). Suggested: 250px wide, radius 14px, 8px padding, items 9px 12px padding, selected item uses Selected colour.

## Mail list
- Row height 60px. Columns: 20px dot, 190px sender, flexible subject and preview, 92px date. Row padding 0 16px 0 8px. Row radius 14px. No divider lines between rows (air only).
- Unread dot: 8px, Accent. Read rows keep an empty dot space.
- Hover: row fills with Hover colour. Date fades out. Three buttons appear on the right: archive, delete, snooze. Each 34 x 34, radius 14px, Field fill, icon 18px, 4px gap, 14px from the edge. Icon turns Text colour on hover.
- Selected row: Selected colour fill.
- Subject then preview on one line, cut with an ellipsis. Subject and preview gap 12px.

## Open mail (replaces the list)
- Top bar 76px: back button 40 x 40 (Field fill, Text colour icon), then right side archive, delete, snooze (40 x 40, Muted).
- Content column max 860px, centred.
- Sender row: avatar 44px circle, gradient #2D7CFF to #7AA8FF, white initials 15px/600. Name 14.5px/600. Email 13px Muted. Date 13px Faint, right side. 26px gap below.
- Action chips under the body, 26px gap above: height 36px, radius 999px, 16px side padding, Field fill, 13px. Assistant chip: Accent text on rgba(45,124,255,.12).

## Write (reply or new mail, same window)
- Top bar: back button, title "Reply" or "New mail" (15px/600), "Saved to drafts" chip, close button.
- Content column max 860px. Fields 50px high, 1px bottom line, label column 56px.
- Recipient pill: 28px high, radius 999px, Field fill, 8px dot.
- Assistant box: radius 14px, 14px 16px padding, tint rgba(45,124,255,.10), sparkle icon 18px in Accent, name in Accent 600.
- Cursor: 2px wide, Accent.
- Bottom bar: Send button (same style as New mail, with send icon), attach and schedule buttons 38 x 38 (radius 14px, Field fill), Assistant chip on the right.

## Icons
Line icons, 1.6px stroke, round caps. Sizes 17 to 21px. Source shapes are in `design/src/gen.py` (ICON list). Logo mark: `brand/logo/phygital-mail-logo-white.svg`, drawn in Text colour with the two azure dots.

## Extra states (designed, files `aurora-{dark,light}-{menu,empty,loading}`)
- **Folder and account menu:** opens under "Inbox", 250px wide, see-through with a soft blur (the owner chose this over a solid fill), radius 14px, 8px padding, shadow 0 20px 50px rgba(0,0,0,.28) plus 1px Line ring. Two groups: Accounts (9px colour dot, name, count) and Folders (18px icon, name, count). Group labels 11px, uppercase, letter spacing .08em, Faint colour. Items 9px 12px padding, radius 10px, gap 10px, 13.5px. Selected item: Selected colour fill, Text colour. Counts 12px Faint.
- **Empty (inbox zero):** centred. 84px circle in rgba(45,124,255,.10) with a 34px Accent mail icon, title 20px/600 "Inbox zero", line 14px Muted "Nothing new. Enjoy the quiet." Header count reads "all read".
- **Loading:** same rows with grey pills instead of text. Pill height 12px, fully round, gradient rgba(128,140,170,.14) to .26. Animate as a slow shimmer, left to right, 1.6s, ease-in-out. Respect reduced motion (static).
- **Focus ring:** 2px ring rgba(45,124,255,.4) outside the control, same radius. Shown on the search field in the empty and loading files. Use it on every keyboard focus.

## Not decided yet
Error state (no network, sign-in failed), multi-select, and the Assistant panel beyond the draft box.
