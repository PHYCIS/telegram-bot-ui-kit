<div align="center">

<img src="assets/banner.svg" alt="Telegram Bot UI Kit" width="100%"/>

# Telegram Bot UI Kit

*Creative Telegram screens, one visual language on every menu.*

[![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue?style=flat-square)](LICENSE)
[![Tests](https://img.shields.io/badge/tests-passing-brightgreen?style=flat-square)](tgkit_test.go)
[![Dependencies](https://img.shields.io/badge/dependencies-zero-success?style=flat-square)](go.mod)

</div>

Most Telegram bots look plain because they send plain text. Telegram itself offers much more: blockquotes, expandable blockquotes, spoilers, animated custom emoji, colored inline buttons, and a built in Menu button. This kit turns those special characters into a tidy design system, so every screen of your bot looks like it belongs to the same product. Clean, light, professional, never tacky.

```text
🔴 🟡 🟢  Tech Market
──────────────────
┃ Produk digital pilihan, bayar QRIS, terkirim otomatis
┃ begitu lunas. Tidak perlu menunggu admin online.

📦 Produk: 12
⚡ Stok siap: 340
──────────────────
Pilih menu di bawah.
```

The `┃` lines are a real Telegram blockquote. Prices, stock, and status stand out. Long terms hide inside an expandable quote.

## Features

- **Window header.** Red, yellow, green dots, bold screen name, thin divider. One identity on every screen.
- **Blockquotes done right.** Regular quotes for important info such as invoices and prices, expandable quotes for terms and long steps.
- **Animated custom emoji.** `tg-emoji` in text and animated icons on buttons, with a regular emoji fallback.
- **Plain fallback built in.** When Telegram rejects an entity or an icon id, resend `Screen.Plain()` and `Keyboard.WithoutIcons()`. A screen never fails to appear because of decoration.
- **Colored buttons with meaning.** Green for the main action, red for cancel and destructive actions, blue for navigation. Cancel buttons stay plain, without icons.
- **Precise formatting helpers.** Bold, italic, underline, strikethrough, spoiler, code, pre, and links, plus escaping for untrusted text.
- **Menu button respected.** A tidy command list builder for Telegram's built in Menu button, not a web dashboard in disguise.
- **Transport agnostic.** Pure Go structs and strings in Bot API shape. Use any Bot API client, or raw HTTP.

## Quick start

```bash
go get github.com/PHYCIS/telegram-bot-ui-kit
```

```go
package main

import tgkit "github.com/PHYCIS/telegram-bot-ui-kit"

func homeScreen() (string, tgkit.Keyboard) {
	screen := tgkit.NewScreen("Tech Market").
		Quote("Produk digital pilihan, bayar QRIS, terkirim otomatis begitu lunas.").
		Blank().
		Field("📦", "Produk", "12").
		Field("⚡", "Stok siap", "340").
		DividerLine().
		Line("Pilih menu di bawah.")

	keyboard := tgkit.Rows(
		[]tgkit.Button{tgkit.Primary("Beli", "buy"), tgkit.Nav("Katalog", "catalog")},
		[]tgkit.Button{tgkit.Nav("Pesanan saya", "orders"), tgkit.Danger("Batal", "cancel")},
	)
	return screen.Text(), keyboard
}
```

Send the text with `parse_mode: "HTML"` and the keyboard as `reply_markup`. If Telegram answers with an entity error, send `screen.Plain()` with no parse mode and `keyboard.WithoutIcons()` instead. Same screen, zero decoration risk.

Animated emoji on text and buttons:

```go
fire := tgkit.Emoji("5368324170671202286", "🔥")
button := tgkit.Primary("Beli sekarang", "buy").WithIcon("5368324170671202286")
```

Use ids from verified official sets, and give each bot a different set so your bots do not all look the same.

Command list for the Menu button:

```go
commands := tgkit.Commands(
	"start", "Mulai",
	"menu", "Menu utama",
	"bantuan", "Bantuan",
)
```

## Design rules baked in

- One visual language on every screen: header, divider, quote, fields, footer line.
- Important info lives in a blockquote. Long detail lives in an expandable quote.
- Prices, stock, status, and deadlines are bold and labelled with consistent icons.
- Buttons are short, symmetric, two columns where it fits, back and home on the last row.
- Callback data is never empty. Build the whole keyboard once, send it once.
- Answer callbacks immediately, then do heavy work, so buttons never feel dead.
- Escape every untrusted string with `tgkit.Escape` before it enters a screen.

## Proven in production

This design system runs live on several production bots: a digital goods store bot with QRIS payment and automatic delivery, an AI token store bot, and a Telegram account maintenance bot. The same header, quotes, colored buttons, animated emoji, and plain fallback appear on every screen, in Indonesian and English.

## Notes

- Screens render in Telegram HTML parse mode. MarkdownV2 escaping is a different beast and intentionally out of scope.
- Button colors use the Bot API `style` field. Older clients simply show default buttons.
- The kit builds screens and keyboards only. Polling, webhooks, payments, and storage stay in your bot where they belong.

## License

MIT. See [LICENSE](LICENSE).
