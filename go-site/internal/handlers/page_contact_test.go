package handlers

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"pelangi-website/internal/render"
)

func TestContactPagesAreTranslated(t *testing.T) {
	for lang, table := range contactText {
		for key, en := range contactText["en"] {
			if en != "" && table[key] == "" {
				t.Errorf("%s: no text for %q", lang, key)
			}
		}
	}

	rd, err := render.New(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	h := &Handler{r: rd}
	mux.HandleFunc("GET /contact", h.contactPage("en"))
	mux.HandleFunc("GET /ms/contact", h.contactPage("ms"))
	mux.HandleFunc("GET /zh/contact", h.contactPage("zh-CN"))

	for path, wants := range map[string][]string{
		"/contact":    {`lang="en"`, "Send Us an Inquiry", `href="/terms"`},
		"/ms/contact": {`lang="ms"`, "Hantar Pertanyaan", "Semakan keselamatan tidak dapat dimuatkan.", `href="/ms/terma"`},
		"/zh/contact": {`lang="zh-CN"`, "发送咨询", "安全验证无法加载。", "条款与细则"},
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		body := rec.Body.String()
		if rec.Code != http.StatusOK || strings.Contains(body, "<no value>") {
			t.Fatalf("%s: status %d, or a missing text key", path, rec.Code)
		}
		wants = append(wants,
			`rel="canonical" href="https://pelangicapsulehostel.com`+path+`"`,
			`hreflang="ms" href="https://pelangicapsulehostel.com/ms/contact"`,
			`hreflang="zh-CN" href="https://pelangicapsulehostel.com/zh/contact"`,
			`id="contact-turnstile-failed"`,
		)
		for _, want := range wants {
			if !strings.Contains(body, want) {
				t.Errorf("%s: missing %q", path, want)
			}
		}
	}
}
