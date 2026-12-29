package handlers

import (
	"strings"
	"unicode/utf8"
)

// Bing Webmaster Tools (2026-11-25) flagged 15 titles > 70 chars and 23 meta
// descriptions that were too short. Every page funnels through Handler.base,
// so the clamps live in one place instead of in each post's front matter.
const (
	maxTitleRunes   = 70
	minDescRunes    = 110 // CJK counts per rune, so zh pads to a lower floor via descPad
	maxDescRunes    = 160
	descPadEN       = " Pelangi Capsule Hostel, Johor Bahru: RM35/night, free Wi-Fi, 24-hour self check-in."
	descPadZH       = " 新山彩虹胶囊旅舍：每晚 RM35，免费 WiFi，24小时自助入住。"
	descPadMS       = " Pelangi Capsule Hostel, Johor Bahru: RM35 semalam, Wi-Fi percuma, daftar masuk sendiri 24 jam."
	titleEllipsisSz = 1
)

// seoTitle trims an over-long <title> at a word boundary (or rune boundary for
// CJK text with no spaces) so it fits within maxTitleRunes.
func seoTitle(t string) string {
	t = strings.TrimSpace(t)
	if utf8.RuneCountInString(t) <= maxTitleRunes {
		return t
	}
	r := []rune(t)
	cut := string(r[:maxTitleRunes-titleEllipsisSz])
	if i := strings.LastIndexAny(cut, " -:|–—,"); i > maxTitleRunes/2 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " -:|–—,") + "…"
}

func hasCJK(s string) bool {
	for _, r := range s {
		if r >= 0x4E00 && r <= 0x9FFF {
			return true
		}
	}
	return false
}

// seoDescription pads a too-short meta description with a site tagline, then
// caps it at maxDescRunes.
func seoDescription(d, lang string) string {
	d = strings.TrimSpace(d)
	if d == "" {
		return d // leave empty; callers that omit it are deliberate
	}
	if utf8.RuneCountInString(d) < minDescRunes {
		pad := descPadEN
		switch {
		case hasCJK(d):
			pad = descPadZH
		case strings.HasPrefix(lang, "ms"):
			pad = descPadMS
		}
		if !strings.HasSuffix(d, ".") && !strings.HasSuffix(d, "。") && !strings.HasSuffix(d, "!") && !strings.HasSuffix(d, "?") {
			if hasCJK(d) {
				d += "。"
			} else {
				d += "."
			}
		}
		d += pad
	}
	if r := []rune(d); len(r) > maxDescRunes {
		cut := string(r[:maxDescRunes-1])
		if i := strings.LastIndexAny(cut, " ,;，；"); i > maxDescRunes*2/3 {
			cut = cut[:i]
		}
		d = strings.TrimRight(cut, " ,;，；.") + "…"
	}
	return d
}
