// Package render compiles the embedded html/template files into one template set
// per page. Each page is parsed together with the shared base layout and all
// partials, so {{define "content"}} / {{define "head"}} blocks in a page file
// override the empty defaults in base.html without colliding across pages.
package render

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"path"
	"strings"

	"pelangi-website/internal/data"
)

// Renderer holds one fully-parsed template set per page file.
type Renderer struct {
	sets map[string]*template.Template
}

var funcs = template.FuncMap{
	// safeHTML injects pre-trusted markup (e.g. JSON-LD) without escaping.
	"safeHTML": func(s string) template.HTML { return template.HTML(s) },
	// safeJS injects pre-trusted inline script bodies (consent mode, GTM).
	"safeJS": func(s string) template.JS { return template.JS(s) },
	"safeURL": func(s string) template.URL { return template.URL(s) },
	// Primary contact: Rainbot AI WhatsApp assistant (see data/contact.go).
	"rainbotPhone":   func() string { return data.RainbotPhone },
	"rainbotDisplay": func() string { return data.RainbotPhoneDisplay },
	// asset returns a content-hashed URL for an embedded static file, e.g.
	// {{asset "css/app.css"}} → /static/css/app.css?v=1a2b3c4d5e. The hash
	// changes whenever the file changes, so the 1-year immutable cache on
	// /static/ can never serve a stale copy (Cloudflare served a 3-month-old
	// app.css under a hand-bumped ?v= before this, 2026-12-20).
	"asset": AssetURL,
}

// assetHashes maps a static path (relative to static/) to a short content hash.
var assetHashes = map[string]string{}

// AssetURL returns /static/<p>?v=<content hash>. Unknown paths get no ?v= so
// they fall back to the short cache lifetime instead of an immutable one.
func AssetURL(p string) string {
	p = strings.TrimPrefix(p, "/")
	if h, ok := assetHashes[p]; ok {
		return "/static/" + p + "?v=" + h
	}
	return "/static/" + p
}

// hashAssets fingerprints every file under static/ in fsys.
func hashAssets(fsys fs.FS) error {
	return fs.WalkDir(fsys, "static", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(b)
		assetHashes[strings.TrimPrefix(p, "static/")] = hex.EncodeToString(sum[:])[:10]
		return nil
	})
}

// New parses every templates/pages/*.html file against base.html + partials.
func New(fsys fs.FS) (*Renderer, error) {
	if err := hashAssets(fsys); err != nil {
		return nil, fmt.Errorf("render: hash static assets: %w", err)
	}
	pages, err := fs.Glob(fsys, "templates/pages/*.html")
	if err != nil {
		return nil, err
	}
	if len(pages) == 0 {
		return nil, fmt.Errorf("render: no page templates found under templates/pages")
	}

	r := &Renderer{sets: make(map[string]*template.Template, len(pages))}
	for _, p := range pages {
		name := path.Base(p)
		t := template.New("base.html").Funcs(funcs)
		t, err = t.ParseFS(fsys, "templates/base.html", "templates/partials/*.html", p)
		if err != nil {
			return nil, fmt.Errorf("render: parse %s: %w", name, err)
		}
		r.sets[name] = t
	}
	return r, nil
}

// Render executes the named page (e.g. "home.html") into w.
func (r *Renderer) Render(w io.Writer, page string, data any) error {
	t, ok := r.sets[page]
	if !ok {
		return fmt.Errorf("render: unknown page template %q", page)
	}
	return t.ExecuteTemplate(w, "base.html", data)
}

// Partial renders a shared partial template (e.g. "widgetsA") to a string.
// Any page set works because they all include templates/partials/*.html.
// Used to inject the chat widget into the proxied /book SPA response.
func (r *Renderer) Partial(name string, data any) (string, error) {
	for _, t := range r.sets {
		var b strings.Builder
		if err := t.ExecuteTemplate(&b, name, data); err != nil {
			return "", err
		}
		return b.String(), nil
	}
	return "", fmt.Errorf("render: no template sets available")
}
