package handlers

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"pelangi-website/internal/render"
)

func TestPayPagesListEveryWayToPay(t *testing.T) {
	for lang, table := range payText {
		for key := range payText["en"] {
			if table[key] == "" {
				t.Errorf("%s: no text for %q", lang, key)
			}
		}
	}

	rd, err := render.New(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	h := &Handler{r: rd}
	for lang, page := range map[string]struct {
		path  string
		wants []string
	}{
		"en":    {"/pay", []string{"Bank transfer", ">Cash<", "Pay via DuitNow QR"}},
		"ms":    {"/ms/pay", []string{"Pindahan bank", ">Tunai<", "Bayar melalui DuitNow QR"}},
		"zh-CN": {"/zh/pay", []string{"银行转账", ">现金<", "使用 DuitNow QR 付款"}},
	} {
		rec := httptest.NewRecorder()
		h.payPage(lang)(rec, httptest.NewRequest("GET", page.path, nil))
		body := rec.Body.String()
		if rec.Code != http.StatusOK || strings.Contains(body, "<no value>") {
			t.Fatalf("%s: status %d, or a missing text key", page.path, rec.Code)
		}
		for _, want := range append(page.wants,
			`lang="`+lang+`"`, "/images/duitnow-qr.png", "Maybank 551128652007", "paypal.com/ncp/payment/", "RM35", "RM30", "noindex",
			`hreflang="ms" href="https://pelangicapsulehostel.com/ms/pay"`,
		) {
			if !strings.Contains(body, want) {
				t.Errorf("%s: missing %q", page.path, want)
			}
		}
	}
}
