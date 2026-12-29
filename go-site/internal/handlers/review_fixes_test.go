package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"pelangi-website/internal/data"
	"pelangi-website/internal/render"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// fakeNet replaces all outgoing HTTP for the test, so nothing reaches a live service.
func fakeNet(t *testing.T, f roundTrip) {
	t.Helper()
	old := http.DefaultTransport
	http.DefaultTransport = f
	t.Cleanup(func() { http.DefaultTransport = old })
}

func fakeResp(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body))}
}

func contactReq(ip string, fields map[string]string) *http.Request {
	v := url.Values{"cf-turnstile-response": {"tok"}}
	for k, s := range fields {
		v.Set(k, s)
	}
	r := httptest.NewRequest("POST", "/api/contact", strings.NewReader(v.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("CF-Connecting-IP", ip)
	r.Header.Set("X-Forwarded-For", ip)
	return r
}

func TestContactSendFailureIsLoggedWithoutGuestData(t *testing.T) {
	t.Setenv("TURNSTILE_SECRET_KEY", "")
	t.Setenv("RESEND_API_KEY", "test-key")
	t.Setenv("ADMIN_EMAIL", "staff@example.test")
	fakeNet(t, func(*http.Request) (*http.Response, error) { return fakeResp(500, "{}"), nil })
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	w := httptest.NewRecorder()
	(&Handler{}).contactSubmit(w, contactReq("192.0.2.1", map[string]string{
		"name": "Guest Secret", "email": "guest@example.test", "phone": "+60123456789", "message": "private words",
	}))
	if !strings.Contains(w.Body.String(), `"success":false`) {
		t.Fatalf("body = %s", w.Body)
	}
	out := buf.String()
	if !strings.Contains(out, "contact:") || !strings.Contains(out, "Internal Server Error") {
		t.Fatalf("send failure not logged with its reason: %q", out)
	}
	for _, private := range []string{"Guest Secret", "guest@example.test", "60123456789", "private words"} {
		if strings.Contains(out, private) {
			t.Fatalf("log contains guest data %q", private)
		}
	}
}

// syncLog is a log target that the background auto-reply can write to safely.
type syncLog struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *syncLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *syncLog) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

// Admin mail goes out one recipient at a time: one refusal must not lose it for
// the others, and a refused guest auto-reply must not change the guest's result.
func TestContactMailPerRecipient(t *testing.T) {
	t.Setenv("TURNSTILE_SECRET_KEY", "")
	t.Setenv("FACEBOOK_PIXEL_ID", "")
	t.Setenv("RESEND_API_KEY", "test-key")
	t.Setenv("ADMIN_EMAIL", "first@example.test, second@example.test")

	for i, c := range []struct {
		name, from, wantFrom, accepts string
		wantOK                        bool
		wantLogs                      []string
	}{
		{"one admin refused", "Test <onboarding@example.test>", "Test <onboarding@example.test>", "second@example.test", true,
			[]string{"recipient 1 of 2", "guest auto-reply"}},
		{"all admins refused", "", "Pelangi Capsule Hostel <noreply@pelangicapsulehostel.com>", "nobody", false,
			[]string{"recipient 1 of 2", "recipient 2 of 2"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("RESEND_FROM", c.from)
			fakeNet(t, func(r *http.Request) (*http.Response, error) {
				var m resendEmail
				_ = json.NewDecoder(r.Body).Decode(&m)
				if m.From != c.wantFrom {
					t.Errorf("From = %q, want %q", m.From, c.wantFrom)
				}
				if len(m.To) == 1 && m.To[0] == c.accepts {
					return fakeResp(200, "{}"), nil
				}
				return fakeResp(403, "{}"), nil
			})
			out := &syncLog{}
			log.SetOutput(out)
			defer log.SetOutput(os.Stderr)

			w := httptest.NewRecorder()
			(&Handler{}).contactSubmit(w, contactReq("192.0.2.1"+string(rune('0'+i)), map[string]string{
				"name": "A", "email": "guest@example.test", "message": "hi",
			}))
			if got := strings.Contains(w.Body.String(), `"success":true`); got != c.wantOK {
				t.Errorf("success = %v, want %v: %s", got, c.wantOK, w.Body)
			}
			if strings.Contains(strings.ToLower(w.Body.String()), "confirmation") {
				t.Errorf("reply promises a confirmation e-mail: %s", w.Body)
			}
			for _, want := range c.wantLogs {
				for end := time.Now().Add(2 * time.Second); !strings.Contains(out.String(), want) && time.Now().Before(end); {
					time.Sleep(5 * time.Millisecond)
				}
				if !strings.Contains(out.String(), want) {
					t.Errorf("log lacks %q: %q", want, out.String())
				}
			}
			if strings.Contains(out.String(), "@example.test") {
				t.Errorf("log contains an address: %q", out.String())
			}
		})
	}
}

func TestContactRejectsYesterdayInMalaysia(t *testing.T) {
	t.Setenv("TURNSTILE_SECRET_KEY", "")
	t.Setenv("RESEND_API_KEY", "")
	synctest.Test(t, func(t *testing.T) {
		// The bubble starts 2000-01-01 00:00 UTC; +16h30m is 2 Jan 00:30 in Malaysia.
		time.Sleep(16*time.Hour + 30*time.Minute)
		submit := func(checkIn string) string {
			w := httptest.NewRecorder()
			(&Handler{}).contactSubmit(w, contactReq("192.0.2.2", map[string]string{
				"name": "A", "email": "a@example.test", "message": "hi", "checkIn": checkIn,
			}))
			return w.Body.String()
		}
		if got := submit("2000-01-01"); !strings.Contains(got, "cannot be in the past") {
			t.Errorf("yesterday (Malaysia) accepted: %s", got)
		}
		if got := submit("2000-01-02"); strings.Contains(got, "cannot be in the past") {
			t.Errorf("today (Malaysia) rejected: %s", got)
		}
	})
}

func TestTurnstileCallHasTimeout(t *testing.T) {
	t.Setenv("TURNSTILE_SECRET_KEY", "test-secret")
	var hasDeadline bool
	fakeNet(t, func(r *http.Request) (*http.Response, error) {
		_, hasDeadline = r.Context().Deadline()
		return fakeResp(200, `{"success":true}`), nil
	})
	if !verifyTurnstile("tok") {
		t.Fatal("valid token rejected")
	}
	if !hasDeadline {
		t.Fatal("Turnstile request has no timeout")
	}
}

func ariGet() *httptest.ResponseRecorder {
	ci, _ := time.Parse("2006-01-02", data.TodayMYT())
	w := httptest.NewRecorder()
	(&Handler{}).ari(w, httptest.NewRequest("GET", "/api/ari?checkin="+ci.AddDate(0, 0, 1).Format("2006-01-02")+
		"&checkout="+ci.AddDate(0, 0, 2).Format("2006-01-02"), nil))
	return w
}

func TestAriWhenPMSFails(t *testing.T) {
	t.Setenv("ARI_API_KEY", "")
	t.Setenv("PMS2_API_URL", "http://pms.test")
	status, body := 500, "{}"
	fakeNet(t, func(*http.Request) (*http.Response, error) { return fakeResp(status, body), nil })

	w := ariGet()
	if w.Code != http.StatusServiceUnavailable || w.Header().Get("Cache-Control") != "no-store" ||
		strings.Contains(w.Body.String(), "available_units") {
		t.Fatalf("PMS down: status=%d cache=%q body=%.120s", w.Code, w.Header().Get("Cache-Control"), w.Body)
	}

	status, body = 200, `{"data":{"availableCount":0}}`
	if w = ariGet(); w.Code != 200 || strings.Count(w.Body.String(), `"available_units":0`) != len(data.RoomTypes) {
		t.Fatalf("PMS says full: status=%d body=%.200s", w.Code, w.Body)
	}
}

func TestBookingsSyncDoesNotInventAvailability(t *testing.T) {
	const q = "/api/bookings/sync?action=check&checkin=2027-01-10&checkout=2027-01-11&roomId=standard-capsule"
	fakeNet(t, func(r *http.Request) (*http.Response, error) {
		switch r.URL.Host {
		case "garbage.test":
			return fakeResp(500, "oops"), nil
		case "good.test":
			return fakeResp(200, `{"roomtypes":[{"id":"standard-capsule","available":4,"totalInventory":24,"rate":35}]}`), nil
		}
		return nil, io.ErrUnexpectedEOF
	})
	get := func(key, base string) *httptest.ResponseRecorder {
		t.Setenv("BEDS24_API_KEY", key)
		t.Setenv("BEDS24_PROPERTY_ID", key)
		t.Setenv("BEDS24_API_BASE_URL", base)
		w := httptest.NewRecorder()
		(&Handler{}).bookingsSyncGet(w, httptest.NewRequest("GET", q, nil))
		return w
	}
	for name, c := range map[string][2]string{
		"unconfigured": {"", ""}, "unreachable": {"k", "http://down.test"}, "bad answer": {"k", "http://garbage.test"},
	} {
		if w := get(c[0], c[1]); w.Code != http.StatusServiceUnavailable || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s: status=%d body=%s", name, w.Code, w.Body)
		}
	}
	if w := get("k", "http://good.test"); w.Code != 200 || !strings.Contains(w.Body.String(), `"availableUnits":4`) {
		t.Errorf("live answer: status=%d body=%s", w.Code, w.Body)
	}
}

func TestMCPInquiryKeepsDates(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://unused.test/none")
	old := insertInquiry
	defer func() { insertInquiry = old }()
	var got string
	insertInquiry = func(_ context.Context, _, _, _, _, checkIn, checkOut string, _ int, sessionID, _ string) (int, error) {
		got = checkIn + "|" + checkOut + "|" + sessionID
		return 1, nil
	}
	const want = "2027-01-10|2027-01-12|s1"
	for name, args := range map[string]map[string]any{
		"published schema": {"message": "hi", "check_in": "2027-01-10", "check_out": "2027-01-12", "session_id": "s1"},
		"old spelling":     {"message": "hi", "checkIn": "2027-01-10", "checkOut": "2027-01-12", "sessionId": "s1"},
	} {
		got = ""
		if mcpCreateInquiry(args); got != want {
			t.Errorf("%s: stored %q, want %q", name, got, want)
		}
	}
}

func TestCommentUnknownSlugIs404(t *testing.T) {
	// Port 1 on loopback refuses connections: a request that passes the slug check gets 500.
	t.Setenv("DATABASE_URL", "postgres://u:p@127.0.0.1:1/none?connect_timeout=1")
	post := func(slug string) int {
		w := httptest.NewRecorder()
		(&Handler{}).createComment(w, httptest.NewRequest("POST", "/api/comments",
			strings.NewReader(`{"slug":"`+slug+`","author_name":"A","comment_text":"hello there"}`)))
		return w.Code
	}
	if c := post("no-such-post"); c != http.StatusNotFound {
		t.Errorf("unknown slug: status=%d, want 404", c)
	}
	if c := post(data.PublishedPosts()[0].Slug); c != http.StatusInternalServerError {
		t.Errorf("real slug must pass the slug check: status=%d", c)
	}
}

func TestClientIPIgnoresClientSentForwardedFor(t *testing.T) {
	for name, c := range map[string]struct {
		h    map[string]string
		want string
	}{
		"cloudflare":         {map[string]string{"X-Forwarded-For": "6.6.6.6, 198.51.100.7", "X-Real-IP": "172.64.0.1", "CF-Connecting-IP": "198.51.100.7"}, "198.51.100.7"},
		"nginx only":         {map[string]string{"X-Forwarded-For": "6.6.6.6, 198.51.100.7", "X-Real-IP": "198.51.100.7"}, "198.51.100.7"},
		"forwarded-for only": {map[string]string{"X-Forwarded-For": "6.6.6.6, 198.51.100.7"}, "198.51.100.7"},
		"no proxy headers":   {nil, "unknown"},
	} {
		r := httptest.NewRequest("GET", "/", nil)
		for k, v := range c.h {
			r.Header.Set(k, v)
		}
		if got := clientIP(r); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

func TestDeleteCommentTokenOnlyInHeader(t *testing.T) {
	t.Setenv("COMMENT_ADMIN_TOKEN", "test-token")
	del := func(target, auth string) int {
		r := httptest.NewRequest("DELETE", target, nil)
		r.SetPathValue("id", "0") // invalid id: 400 proves the token check passed
		if auth != "" {
			r.Header.Set("Authorization", auth)
		}
		w := httptest.NewRecorder()
		(&Handler{}).deleteComment(w, r)
		return w.Code
	}
	if c := del("/api/comments/0", "Bearer test-token"); c != http.StatusBadRequest {
		t.Errorf("header token: status=%d, want 400", c)
	}
	if c := del("/api/comments/0", "Bearer wrong"); c != http.StatusForbidden {
		t.Errorf("wrong token: status=%d, want 403", c)
	}
	if c := del("/api/comments/0?token=test-token", ""); c != http.StatusForbidden {
		t.Errorf("token in URL: status=%d, want 403", c)
	}
}

func TestSafetyGuidelinesLinks(t *testing.T) {
	r, err := render.New(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	New(r, "", nil).Register(mux)
	get := func(p string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", p, nil))
		return w
	}
	if w := get("/safety-guidelines"); w.Code != http.StatusFound || w.Header().Get("Location") != "/terms#online-safety" {
		t.Errorf("/safety-guidelines: status=%d location=%q", w.Code, w.Header().Get("Location"))
	}
	if w := get("/terms"); w.Code != 200 || !strings.Contains(w.Body.String(), `id="online-safety"`) {
		t.Errorf("/terms: status=%d or section anchor missing", w.Code)
	}
	for _, p := range []string{"/terms", "/ms/terma", "/llms.txt", "/llms-full.txt"} {
		if w := get(p); w.Code != 200 || strings.Contains(w.Body.String(), "/safety-guidelines") {
			t.Errorf("%s: status=%d or still links to the missing page", p, w.Code)
		}
	}
}
