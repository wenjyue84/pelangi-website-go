package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUpstreamAllowList(t *testing.T) {
	var hit string
	upstream := func(name string) http.Handler {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hit = name
		}))
		t.Cleanup(s.Close)
		p, err := newProxy(s.URL)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	mux := http.NewServeMux()
	registerUpstreams(mux, upstream("admin"), upstream("rainbow"))
	site := (&Handler{}).Middleware(mux)

	cases := []struct {
		method, path, want string // want: upstream reached, "" = none
	}{
		{"GET", "/api/auth/me", "admin"},
		{"HEAD", "/api/settings", "admin"},
		{"GET", "/api/settings", "admin"},
		{"GET", "/api/business-config", "admin"},
		{"GET", "/api/csrf-token", "admin"},
		{"GET", "/api/public/availability?checkIn=2030-01-01&checkOut=2030-01-02", "admin"},
		{"POST", "/api/public/booking", "admin"},
		{"POST", "/api/public/accommodation/lookup", "admin"},
		{"GET", "/api/public/docs/accomm/abc-123?sig=x", "admin"},
		{"GET", "/api/public/docs/receipt/abc?sig=x", "admin"},
		{"GET", "/api/public/docs/statement/abc?months=3&sig=x", "admin"},
		{"GET", "/assets/index-AbC_12.js", "admin"},
		{"POST", "/api/chat/message", "rainbow"},

		{"GET", "/api/guest-tokens/active", ""},
		{"GET", "/api/finance/revenue", ""},
		{"GET", "/api/admin/audit-logs", ""},
		{"GET", "/api/guests", ""},
		{"GET", "/api/guests/checked-in", ""},
		{"GET", "/api/unknown", ""},
		{"GET", "/api/", ""},
		{"POST", "/api/auth/login", ""},
		{"PATCH", "/api/settings", ""},
		{"POST", "/api/settings", ""},
		{"DELETE", "/api/public/booking", ""},
		{"GET", "/api/public/booking", ""},
		{"GET", "/api/public/guest-profile/abc", ""},
		{"GET", "/api/public/docs/receipt/", ""},
		{"GET", "/api/public/docs/receipt/a/b", ""},
		{"GET", "/api/public/availability/", ""},
		{"GET", "/api/public/../finance/revenue", ""},
		{"GET", "/api//finance/revenue", ""},
		{"GET", "/api/public/docs/receipt/..%2F..%2F..%2Ffinance", ""},
		{"GET", "/api/public/docs/receipt/%2e%2e", ""},
		{"GET", "/api/public/docs/receipt/..%5Cfinance", ""},
		{"GET", "/api/public/%2e%2e/finance/revenue", ""},
		{"GET", "/api%2Ffinance/revenue", ""},
		{"GET", "/api/settings;/../finance", ""},
		{"GET", "/assets/..%2Fapi%2Ffinance%2Frevenue", ""},
		{"GET", "/assets/%2e%2e/api/finance/revenue", ""},
		{"POST", "/assets/index.js", ""},
		{"GET", "/api/chat/..%2Ffinance", ""},
		{"DELETE", "/api/chat/message", ""},
	}
	for i, c := range cases {
		hit = ""
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(c.method, c.path, nil)
		req.Header.Set("X-Forwarded-For", "10.0.0."+string(rune('a'+i))) // own rate-limit bucket
		site.ServeHTTP(rec, req)
		if hit != c.want {
			t.Errorf("%s %s: reached %q, want %q (status %d)", c.method, c.path, hit, c.want, rec.Code)
			continue
		}
		// A refused request is a 404, or the mux's redirect to the clean path.
		if c.want == "" && rec.Code != http.StatusNotFound && rec.Code/100 != 3 {
			t.Errorf("%s %s: status %d, want 404", c.method, c.path, rec.Code)
		}
	}
}
