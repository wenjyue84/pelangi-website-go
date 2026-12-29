package handlers

import (
	"os"
	"strings"
	"testing"

	"pelangi-website/internal/render"
)

func TestLangPath(t *testing.T) {
	p := BasePage{AltEN: baseURL, AltZH: baseURL + "/zh"}
	for lang, want := range map[string]string{"en": "/", "zh-CN": "/zh", "ms": "", "ja": ""} {
		if got := p.LangPath(lang); got != want {
			t.Errorf("LangPath(%q) = %q, want %q", lang, got, want)
		}
	}
}

func TestHeaderLanguageButtonsUseWrittenPages(t *testing.T) {
	rd, err := render.New(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	out, err := rd.Partial("header", struct{ BasePage }{BasePage{AltEN: baseURL + "/check-in", AltZH: baseURL + "/zh/check-in"}})
	if err != nil {
		t.Fatal(err)
	}
	html := strings.ReplaceAll(string(out), `\/`, "/")
	for _, want := range []string{
		`pickLang('zh-CN', '/zh/check-in')`,
		`pickLang('en', '/check-in')`,
		`pickLang('ms', '')`, // no written Malay page: machine translation
	} {
		if strings.Count(html, want) != 2 { // desktop menu and mobile menu
			t.Errorf("header: want %s twice, got %d", want, strings.Count(html, want))
		}
	}
}

func TestMobileBarPricesFollowPageLanguage(t *testing.T) {
	rd, err := render.New(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		data  any
		wants []string
	}{
		{nil, []string{"RM30 1st night (direct)", "RM35 a night after"}},
		{struct{ BasePage }{BasePage{Lang: "en"}}, []string{"RM30 1st night (direct)", "RM35 a night after"}},
		{struct{ BasePage }{BasePage{Lang: "ms"}}, []string{"RM30 malam pertama", "RM35 malam seterusnya"}},
		{struct{ BasePage }{BasePage{Lang: "zh-CN"}}, []string{"首晚 RM30", "之后每晚 RM35"}},
	} {
		out, err := rd.Partial("widgetsA", c.data)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range c.wants {
			if !strings.Contains(string(out), want) {
				t.Errorf("%v: missing %q", c.data, want)
			}
		}
	}
}
