package tgkit

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestScreen(t *testing.T) {
	screen := NewScreen("Tech Market").
		Quote("Produk digital pilihan, bayar QRIS, terkirim otomatis begitu lunas.").
		Blank().
		Field("📦", "Produk", "12").
		Field("⚡", "Stok siap", "340").
		Expandable("Syarat: saldo tidak hangus.", "Refund mengikuti status pesanan.").
		DividerLine().
		Line("Pilih menu di bawah.")
	text := screen.Text()
	for _, want := range []string{"🔴 🟡 🟢", "<b>Tech Market</b>", Divider, "<blockquote>", "<blockquote expandable>", "<b>12</b>"} {
		if !strings.Contains(text, want) {
			t.Errorf("screen missing %q:\n%s", want, text)
		}
	}
	plain := screen.Plain()
	if strings.Contains(plain, "<") || !strings.Contains(plain, "Tech Market") {
		t.Errorf("plain fallback wrong:\n%s", plain)
	}
}

func TestEscapeAndEmoji(t *testing.T) {
	if got := Escape(`<b>A & B</b>`); got != "&lt;b&gt;A &amp; B&lt;/b&gt;" {
		t.Errorf("escape = %q", got)
	}
	if got := Emoji("5368324170671202286", "🔥"); !strings.Contains(got, "tg-emoji") {
		t.Errorf("emoji = %q", got)
	}
	if got := Emoji("", "🔥"); got != "🔥" {
		t.Errorf("emoji fallback = %q", got)
	}
	if got := Plain(Emoji("123", "🔥") + " " + Bold("Halo")); got != "🔥 Halo" {
		t.Errorf("plain = %q", got)
	}
}

func TestKeyboard(t *testing.T) {
	kb := Rows(
		[]Button{Primary("Beli", "buy").WithIcon("123"), Nav("Katalog", "catalog")},
		[]Button{Danger("Batal", "cancel")},
	)
	raw, err := json.Marshal(kb)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"style":"success"`, `"style":"primary"`, `"style":"danger"`, `"icon_custom_emoji_id":"123"`, `"callback_data":"cancel"`} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("keyboard missing %q: %s", want, raw)
		}
	}
	plain := kb.WithoutIcons()
	if plain.InlineKeyboard[0][0].IconCustomEmojiID != "" {
		t.Error("WithoutIcons kept an icon")
	}
	if kb.InlineKeyboard[0][0].IconCustomEmojiID != "123" {
		t.Error("WithoutIcons mutated the original")
	}
}

func TestCommands(t *testing.T) {
	cmds := Commands("start", "Mulai", "menu", "Menu utama", "bantuan", "Bantuan")
	if len(cmds) != 3 || cmds[1].Command != "menu" {
		t.Errorf("commands = %+v", cmds)
	}
}
