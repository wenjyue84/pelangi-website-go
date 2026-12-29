package handlers

import "net/http"

func init() {
	registerPage(func(h *Handler, mux *http.ServeMux) {
		mux.HandleFunc("GET /pay", h.payPage("en"))
		mux.HandleFunc("GET /ms/pay", h.payPage("ms"))
		mux.HandleFunc("GET /zh/pay", h.payPage("zh-CN"))
	})
}

// PayPage is pay.html's data: one template, three languages.
type PayPage struct {
	BasePage
	T map[string]string
}

func (h *Handler) payPage(lang string) http.HandlerFunc {
	nav, prefix := enNav, ""
	switch lang {
	case "ms":
		nav, prefix = msNav, "/ms"
	case "zh-CN":
		nav, prefix = zhNav, "/zh"
	}
	t := map[string]string{}
	for k, v := range payText[lang] {
		t[k] = v
	}
	// Same DuitNow wording as the contact page.
	for _, k := range []string{"duitHeading", "duitAlt", "duitText"} {
		t[k] = contactText[lang][k]
	}
	return func(w http.ResponseWriter, r *http.Request) {
		p := PayPage{
			BasePage: h.base(t["title"], t["description"], baseURL+prefix+"/pay", lang, nav),
			T:        t,
		}
		p.AltEN = baseURL + "/pay"
		p.AltZH = baseURL + "/zh/pay"
		p.AltMS = baseURL + "/ms/pay"
		p.NoIndex = true // matches metadata.robots.index = false
		h.renderPage(w, "pay.html", p)
	}
}
