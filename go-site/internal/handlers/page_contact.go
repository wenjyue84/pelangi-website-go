package handlers

import "net/http"

func init() {
	registerPage(func(h *Handler, mux *http.ServeMux) {
		mux.HandleFunc("GET /contact", h.contactPage("en"))
		mux.HandleFunc("GET /ms/contact", h.contactPage("ms"))
		mux.HandleFunc("GET /zh/contact", h.contactPage("zh-CN"))
	})
}

// ContactPage is contact.html's data: one template, three languages.
type ContactPage struct {
	BasePage
	T map[string]string
}

func (h *Handler) contactPage(lang string) http.HandlerFunc {
	nav, prefix := enNav, ""
	switch lang {
	case "ms":
		nav, prefix = msNav, "/ms"
	case "zh-CN":
		nav, prefix = zhNav, "/zh"
	}
	t := contactText[lang]
	return func(w http.ResponseWriter, r *http.Request) {
		p := ContactPage{
			BasePage: h.base(t["title"], t["description"], baseURL+prefix+"/contact", lang, nav),
			T:        t,
		}
		p.AltEN = baseURL + "/contact"
		p.AltZH = baseURL + "/zh/contact"
		p.AltMS = baseURL + "/ms/contact"
		h.renderPage(w, "contact.html", p)
	}
}
