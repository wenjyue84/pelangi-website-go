// Runs the contact page's own inline script against a small fake DOM and a fake
// fetch (no browser, no network). Run: node --test scripts/contact-form.test.mjs
import test from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import vm from "node:vm";

const html = fs.readFileSync(new URL("../templates/pages/contact.html", import.meta.url), "utf8");
// The page script reads its texts from the template value {{.T}}; give it the ones of the asked language.
const texts = fs.readFileSync(new URL("../internal/handlers/contact_text.go", import.meta.url), "utf8");
const textOf = (lang) => JSON.parse(texts.slice(texts.indexOf(`"${lang}": {`) + lang.length + 4).split("\n\t},")[0].replace(/,\s*$/, "") + "}");
const source = [...html.matchAll(/<script>([\s\S]*?)<\/script>/g)].map((m) => m[1]).find((s) => s.includes('fetch("/api/contact"'));
const scriptFor = (lang) => source.replace("{{.T}}", () => JSON.stringify(textOf(lang)));

async function submit(fetchImpl, { now = "2027-01-05T04:00:00Z", checkIn = "", lang = "en" } = {}) {
  const els = {};
  const el = (id) => (els[id] ??= {
    id, style: {}, handlers: {}, textContent: "", innerHTML: "", className: "", hidden: true,
    classList: { add: () => { els[id].hidden = true; }, remove: () => { els[id].hidden = false; } },
    addEventListener(type, fn) { this.handlers[type] = fn; },
    parentNode: { insertBefore() {} }, remove() {},
  });
  const fields = { name: "A", email: "a@example.test", message: "hi", checkIn, "cf-turnstile-response": "tok" };
  let resets = 0, sent = 0;
  const RealDate = Date;
  class FakeDate extends RealDate {
    constructor(...a) { super(...(a.length ? a : [RealDate.parse(now)])); }
    static now() { return RealDate.parse(now); }
  }
  const window = { turnstile: { reset() { resets++; } } };
  vm.runInNewContext(scriptFor(lang), {
    window, turnstile: window.turnstile, Date: FakeDate,
    document: { getElementById: el, createElement: () => ({ remove() {} }), documentElement: { lang }, querySelector: () => ({}) },
    FormData: class { get(k) { return fields[k] ?? null; } },
    fetch: (...a) => { sent++; return fetchImpl(...a); },
  });
  el("contact-form").handlers.submit({ preventDefault() {} });
  el("contact-confirm-btn").handlers.click?.();
  await new Promise((r) => setTimeout(r, 20));
  return { status: el("contact-status"), els, resets, sent, form: el("contact-form") };
}
const reply = (status, body) => async () => new Response(body, { status });

test("200 with success:false shows the server's message, not the success banner", async () => {
  const r = await submit(reply(200, '{"success":false,"message":"Please WhatsApp us","fieldErrors":{"checkIn":"Bad date"}}'));
  assert.doesNotMatch(r.status.innerHTML, /Inquiry Sent/);
  assert.equal(r.status.textContent, "Please WhatsApp us");
  assert.equal(r.els["contact-checkin-error"].textContent, "Bad date");
  assert.equal(r.form.style.display, "");
  assert.equal(r.resets, 1, "the one-time security token must be renewed for a retry");
});
test("a reply that is not JSON is not a success", async () => {
  const r = await submit(reply(200, "<html>"));
  assert.doesNotMatch(r.status.innerHTML, /Inquiry Sent/);
  assert.match(r.status.textContent, /Something went wrong/);
});
test("success:true shows the success banner", async () => {
  const r = await submit(reply(200, '{"success":true,"message":"ok"}'));
  assert.match(r.status.innerHTML, /Inquiry Sent/);
});
test("the earliest check-in is today in Malaysia, not the UTC day", async () => {
  const now = "2027-01-05T16:30:00Z"; // 6 Jan 00:30 in Malaysia
  const late = await submit(reply(200, '{"success":true}'), { now, checkIn: "2027-01-05" });
  assert.equal(late.els["contact-checkin"].min, "2027-01-06");
  assert.equal(late.sent, 0);
  const ok = await submit(reply(200, '{"success":true}'), { now, checkIn: "2027-01-06" });
  assert.equal(ok.sent, 1);
});
test("the Malay page shows its own text, not the server's English message", async () => {
  const r = await submit(reply(200, '{"success":false,"message":"Please WhatsApp us","fieldErrors":{"checkIn":"Bad date"}}'), { lang: "ms" });
  assert.equal(r.status.textContent, textOf("ms").errSend);
  assert.equal(r.els["contact-checkin-error"].textContent, "");
  assert.equal(r.resets, 1);
});
