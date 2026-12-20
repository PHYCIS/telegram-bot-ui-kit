// Package tgkit builds polished Telegram bot screens with one visual
// language: macOS style window header, thin dividers, blockquotes for
// important info, animated custom emoji, precise formatting, and colored
// inline buttons with a plain text fallback.
//
// Screens render in Telegram HTML parse mode, which supports blockquote,
// expandable blockquote, spoiler, and tg-emoji entities. The package is
// transport agnostic: send Screen.Text with parse_mode HTML through any
// Bot API client, and Screen.Plain() when Telegram rejects the entities.
package tgkit

import (
	"html"
	"regexp"
	"strings"
)

// Divider is the thin separator line used between screen sections.
const Divider = "──────────────────"

// Escape escapes user supplied text for Telegram HTML parse mode.
// Always run names, product titles, and other untrusted strings through
// it before placing them in a screen.
func Escape(s string) string {
	return html.EscapeString(s)
}

// Bold, Italic, Underline, Strike, Spoiler, and Code wrap already
// escaped text in Telegram HTML formatting tags.
func Bold(s string) string      { return "<b>" + s + "</b>" }
func Italic(s string) string    { return "<i>" + s + "</i>" }
func Underline(s string) string { return "<u>" + s + "</u>" }
func Strike(s string) string    { return "<s>" + s + "</s>" }
func Spoiler(s string) string   { return "<tg-spoiler>" + s + "</tg-spoiler>" }
func Code(s string) string      { return "<code>" + s + "</code>" }

// Pre renders a copyable block, with an optional language for syntax
// highlighting.
func Pre(s, language string) string {
	if language == "" {
		return "<pre>" + s + "</pre>"
	}
	return `<pre><code class="language-` + Escape(language) + `">` + s + "</code></pre>"
}

// Link renders a text link. The URL must be one you trust.
func Link(text, url string) string {
	return `<a href="` + html.EscapeString(url) + `">` + text + "</a>"
}

// Emoji renders an animated custom emoji. The fallback is the regular
// emoji shown where custom emoji cannot render. Use ids from verified
// official sets, and a different set per bot so screens do not repeat.
func Emoji(id, fallback string) string {
	if id == "" {
		return fallback
	}
	return `<tg-emoji emoji-id="` + Escape(id) + `">` + fallback + "</tg-emoji>"
}

// Quote wraps lines in a blockquote, the home for important info such as
// prices, invoices, and status summaries.
func Quote(lines ...string) string {
	return "<blockquote>" + strings.Join(lines, "\n") + "</blockquote>"
}

// ExpandableQuote wraps long detail, terms, or steps in a blockquote the
// user can expand, so the screen stays clean.
func ExpandableQuote(lines ...string) string {
	return "<blockquote expandable>" + strings.Join(lines, "\n") + "</blockquote>"
}

// Screen is one bot screen built section by section.
type Screen struct {
	parts []string
}

// NewScreen starts a screen with the macOS window header: red, yellow,
// and green dots, then the bot or screen name in bold, then a divider.
func NewScreen(title string) *Screen {
	return &Screen{parts: []string{
		"🔴 🟡 🟢  " + Bold(Escape(title)),
		Divider,
	}}
}

// Line appends a line of already formatted text.
func (s *Screen) Line(text string) *Screen {
	s.parts = append(s.parts, text)
	return s
}

// Blank appends an empty line.
func (s *Screen) Blank() *Screen {
	s.parts = append(s.parts, "")
	return s
}

// DividerLine appends the thin separator.
func (s *Screen) DividerLine() *Screen {
	s.parts = append(s.parts, Divider)
	return s
}

// Quote appends a blockquote section.
func (s *Screen) Quote(lines ...string) *Screen {
	s.parts = append(s.parts, Quote(lines...))
	return s
}

// Expandable appends an expandable blockquote section.
func (s *Screen) Expandable(lines ...string) *Screen {
	s.parts = append(s.parts, ExpandableQuote(lines...))
	return s
}

// Field appends a labelled value line, for example a price or a status.
// The value is made bold so it stands out.
func (s *Screen) Field(icon, label, value string) *Screen {
	s.parts = append(s.parts, icon+" "+Escape(label)+": "+Bold(Escape(value)))
	return s
}

// Text renders the screen for Telegram HTML parse mode.
func (s *Screen) Text() string {
	return strings.Join(s.parts, "\n")
}

// Plain renders the same screen as plain text: formatting tags removed,
// custom emoji replaced by their fallback, entities unescaped. Send this
// when Telegram rejects the HTML entities, so a screen never fails to
// appear because of decoration.
func (s *Screen) Plain() string {
	return Plain(s.Text())
}

var tagPattern = regexp.MustCompile(`<[^>]+>`)

// Plain strips Telegram HTML formatting from any screen text.
func Plain(text string) string {
	return html.UnescapeString(tagPattern.ReplaceAllString(text, ""))
}

// ButtonStyle is the inline button color convention: green for the main
// action, red for cancel or destructive actions, blue for navigation.
type ButtonStyle string

const (
	StylePrimary ButtonStyle = "primary"
	StyleSuccess ButtonStyle = "success"
	StyleDanger  ButtonStyle = "danger"
)

// Button is one inline keyboard button in Bot API shape. Exactly one of
// CallbackData or URL should be set. IconCustomEmojiID puts an animated
// emoji icon on the button. Keep cancel buttons plain, without an icon.
type Button struct {
	Text              string      `json:"text"`
	CallbackData      string      `json:"callback_data,omitempty"`
	URL               string      `json:"url,omitempty"`
	Style             ButtonStyle `json:"style,omitempty"`
	IconCustomEmojiID string      `json:"icon_custom_emoji_id,omitempty"`
}

// Primary builds a green main action button, for buy, pay, or confirm.
func Primary(text, callbackData string) Button {
	return Button{Text: text, CallbackData: callbackData, Style: StyleSuccess}
}

// Danger builds a red cancel or destructive button.
func Danger(text, callbackData string) Button {
	return Button{Text: text, CallbackData: callbackData, Style: StyleDanger}
}

// Nav builds a blue navigation button.
func Nav(text, callbackData string) Button {
	return Button{Text: text, CallbackData: callbackData, Style: StylePrimary}
}

// LinkButton builds a blue button that opens a URL.
func LinkButton(text, url string) Button {
	return Button{Text: text, URL: url, Style: StylePrimary}
}

// WithIcon returns the button with an animated emoji icon attached.
func (b Button) WithIcon(customEmojiID string) Button {
	b.IconCustomEmojiID = customEmojiID
	return b
}

// Keyboard is an inline keyboard in Bot API shape. Build the whole
// keyboard as one structure and send it once.
type Keyboard struct {
	InlineKeyboard [][]Button `json:"inline_keyboard"`
}

// Rows builds a keyboard from button rows. Keep labels short, two
// columns where it fits, and back or home buttons on the last row.
func Rows(rows ...[]Button) Keyboard {
	return Keyboard{InlineKeyboard: rows}
}

// WithoutIcons returns a copy of the keyboard with animated icons
// removed, the button level plain fallback when Telegram rejects an
// icon id.
func (k Keyboard) WithoutIcons() Keyboard {
	out := Keyboard{InlineKeyboard: make([][]Button, len(k.InlineKeyboard))}
	for i, row := range k.InlineKeyboard {
		out.InlineKeyboard[i] = make([]Button, len(row))
		for j, b := range row {
			b.IconCustomEmojiID = ""
			out.InlineKeyboard[i][j] = b
		}
	}
	return out
}

// Command is one entry in the bot command list behind the Menu button.
// The Menu button is Telegram's built in button opening this list. Do
// not replace it with a web dashboard unless the user asks for one.
type Command struct {
	Command     string `json:"command"`
	Description string `json:"description"`
}

// Commands builds a tidy command list in menu order.
func Commands(pairs ...string) []Command {
	var out []Command
	for i := 0; i+1 < len(pairs); i += 2 {
		out = append(out, Command{Command: pairs[i], Description: pairs[i+1]})
	}
	return out
}
