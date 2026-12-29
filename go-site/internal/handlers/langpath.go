package handlers

import "strings"

// LangPath returns the path of this page's hand-written version in lang ("en",
// "zh-CN" or "ms"), or "" when there is none and the language button has to fall
// back to Google Translate. A path, not the absolute Alt* URL, so the button
// stays on the host the visitor is on.
func (p BasePage) LangPath(lang string) string {
	u := map[string]string{"en": p.AltEN, "zh-CN": p.AltZH, "ms": p.AltMS}[lang]
	if u == "" {
		return ""
	}
	if path := strings.TrimPrefix(u, baseURL); path != "" {
		return path
	}
	return "/"
}
