package handlers

import (
	"net/http"
	stdpath "path"
	"strings"
)

// The website host forwards only the upstream paths its own pages need. A new
// route on the booking gateway stays private until it is named here.
//
// Who calls what:
//   - /book SPA shell on load: auth/me, settings, business-config, csrf-token
//   - /book page: public/availability (also the home booking widget), public/booking
//   - /accommodation-proof: public/accommodation/lookup
//   - signed guest document links: public/docs/{accomm,receipt,statement}/{id}
var gatewayGet = map[string]bool{
	"/api/auth/me":             true,
	"/api/settings":            true,
	"/api/business-config":     true,
	"/api/csrf-token":          true,
	"/api/public/availability": true,
}

var gatewayPost = map[string]bool{
	"/api/public/booking":              true,
	"/api/public/accommodation/lookup": true,
}

var gatewayDocPrefixes = []string{
	"/api/public/docs/accomm/",
	"/api/public/docs/receipt/",
	"/api/public/docs/statement/",
}

// cleanRequestPath reports whether the path can be read only one way: no
// percent-encoding (so no %2F or %2e), no backslash or ";", no "..", "." or
// "//". An upstream that decodes or normalises it sees what we checked.
func cleanRequestPath(r *http.Request) bool {
	p := r.URL.Path
	if r.URL.EscapedPath() != p || strings.ContainsAny(p, `\;%`) {
		return false
	}
	c := stdpath.Clean(p)
	return p == c || p == c+"/"
}

func isRead(method string) bool { return method == http.MethodGet || method == http.MethodHead }

func gatewayAllowed(r *http.Request) bool {
	p := r.URL.Path
	if !cleanRequestPath(r) {
		return false
	}
	if isRead(r.Method) {
		if gatewayGet[p] {
			return true
		}
		for _, prefix := range gatewayDocPrefixes {
			id, ok := strings.CutPrefix(p, prefix)
			if ok && id != "" && !strings.Contains(id, "/") {
				return true
			}
		}
		return false
	}
	return r.Method == http.MethodPost && gatewayPost[p]
}

// only forwards requests that pass allowed; everything else is a JSON 404 that
// never reaches the upstream.
func only(allowed func(*http.Request) bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !allowed(r) {
			writeJSON(w, http.StatusNotFound, map[string]any{"success": false, "error": "Not found"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// registerUpstreams attaches the /assets/ and /api/ forwarding rules.
func registerUpstreams(mux *http.ServeMux, admin, rainbow http.Handler) {
	mux.Handle("/assets/", only(func(r *http.Request) bool {
		return isRead(r.Method) && cleanRequestPath(r)
	}, admin))
	// Webchat goes to Rainbow AI (a different upstream than the booking gateway).
	// More specific than the /api/ rule below, so it wins for /api/chat/*.
	mux.Handle("/api/chat/", only(func(r *http.Request) bool {
		return (isRead(r.Method) || r.Method == http.MethodPost || r.Method == http.MethodOptions) && cleanRequestPath(r)
	}, rainbow))
	// The marketing site's own /api/* handlers (method+exact patterns) are more
	// specific and take precedence over this.
	mux.Handle("/api/", only(gatewayAllowed, admin))
}
