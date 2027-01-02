# Weekly content ledger — pelangicapsulehostel.com

Process: `~/.claude/skills/pelangi-weekly/SKILL.md` (modelled on senaibilik-weekly). Blog = Go source; a change ships by rebuild + binary swap.

## Run 1 — 2026-10-30 (first run; Jay asked 2026-10-30)

**Shipped:** 4 new English posts + corrections to 8 older posts. Build + ACI 110/110, deployed to Hetzner (backup `pelangi-go.bak.20261030-043700`), live-verified, IndexNow 200 (4 new URLs).

### Fact-checked (8 of a planned 10; stopped on cost)
| slug | verdict | old → new, source |
|---|---|---|
| rts-link-january-2027-jb-travel-guide | corrected | "January 2027 target / fares unpublished" → opening expected around Feb 2027 subject to certification; fares to be announced by end-2026. malaymail.com 2026-10-20 |
| rts-link-johor-bahru-singapore-traveler-guide | corrected | opening table/FAQ Dec 2026–Jan 2027 → Feb 2027; Woodlands North "North-South Line" → Thomson-East Coast Line (taken from the other RTS post, not fetched) |
| malaysia-tourism-tax-jb-hostel-walk-in-guide | corrected/softened | check-in time fixed; RM10/room/night only confirmed by 2017-era news, customs.gov.my pages 404 → "check with Customs" link |
| singapore-expat-visa-run-johor-bahru-guide-2026 | corrected/softened | CW1 payment options per causewaylink.com.my (ManjaLink / contactless card / LUGO, not EZ-Link); CW1 fare softened; Singapore-citizen MDAC exemption cites thestar.com.my 2023-12-05 |
| ktm-ets-train-kuala-lumpur-johor-bahru-tourists | corrected | journey "4.5–5.5 h" → "about 4.5 h"; fare "RM90–115" → "from RM82 at launch, typical Platinum ~RM100" (paultan.org 2025-12-08); timetable line with specific departures removed (conflicting 07:55 seen) |
| zhongguo-huhao-malaxi-a-mianshen-gonglue-2026 | corrected | "no e-form needed" → MDAC required (secondary sources only); visa-free for Chinese citizens stated to end 31 Dec 2026 (agbrief.com) |
| lalamove-driver-malaysia-jb-guide | softened | unsourced "15–20% fee"/"3–5 days approval" removed; per-job pay labelled estimate; table aligned with the Foodpanda/Grab guides; official link added |
| foodpanda-rider-jb-guide-2026 | softened | requirements match rider.foodpanda.my; shift-allocation claim softened |
| grab-driver-jb-guide-2026 | ok | matches grab.com/my/driver |

Follow-up by me after the agent: CW1 "RM2.60 (~SGD0.80)" fare removed from the visa-run post (3 spots) and the ETS timetable line — both unverified.

### New posts (EN)
- `mdac-and-sg-arrival-card-jb-trip-checklist-2026` — kln.gov.my, thestar.com.my 2023-12-05, imigresen-online.imi.gov.my, ica.gov.sg. MDAC fee / one-submission-for-return not confirmed (worded as such).
- `causeway-year-end-school-holidays-2026-jb-crossing-tips` — moe.gov.sg/calendar, ica.gov.sg 2025 media release, thestar 2025-11-17. No 2026 ICA advisory found (stated); bus timetables not verified (stated).
- `jb-christmas-new-year-2026-27-school-holidays-guide` — moe.gov.sg, mom.gov.sg, malaysiapublicholiday.my, ecentral.my, legoland.com.my, johormalls.com. Johor school dates from calendar sites not the ministry circular (stated); no NYE events found.
- `money-in-jb-changing-sgd-qr-payments-guide-2026` — bnm.gov.my, mas.gov.sg. No rates quoted; QR limits/fees "not stated"; "shops give worse rates" rests on search snippets (worded as tendency).

### Open for Jay
- **Check-in time conflict:** owner-confirmed truth is **2:00 PM** (`rainbow-pms-pelangi-site/wiki/loop-ai-support-findings-2026-07-18.md`). The site `CLAUDE.md` says 3:00 PM — stale. This run briefly wrote 3 PM into 4 posts (instruction error), all reverted to 2:00 PM before build; also fixed one older post (`<strong>Check-in:</strong> 3:00 PM`). `blog.go` line ~5162 "Hours: Daily 3:00 PM – 12:00 AM" is a different thing (left).
- Site `CLAUDE.md` pricing line (RM30/35 weekday/weekend, monthly RM594) is stale vs Jay's truth (RM35 flat, RM30 first night direct, RM600/650).
- Unfixed from fact-check: CW1 fare still "RM2.60" in several other posts (secondary source says S$2.00 cashless / S$2.60 cash from Woodlands); MDAC rules from secondary sources only; Chinese ETS post (`ktm-ets-train-johor-bahru-chinese-guide`) mirrors the English one but was not edited; Chinese post says passport validity 6 months without a source; Lalamove/Grab/Foodpanda earnings bands unverifiable; "end-February" wording across some RTS posts rests on Mothership (Malay Mail says "February 2027").
- Not done: the other ~2 of 10 planned fact-checks; BM/ZH sibling versions of the 4 new posts (optional).
- Build shipped the whole `go-site` working tree incl. other uncommitted edits; nothing committed.

### Daily 2026-11-04
- `singapore-vep-fee-s50-january-2027-driving-from-jb` (EN). Sources: freemalaysiatoday.com 2026-02-06, mothership.sg 2026-04-10; LTA notice not read (stated). Cover: ZKang123, Commons, CC BY-SA 4.0.

### Daily 2026-11-05
- `deepavali-long-weekend-2026-causeway-delays-woodlands-outage` (EN). Sources: ica.gov.sg Deepavali advisory, thestar.com.my 2026-11-04. Malay Mail 403 (unread). Cover: generated (gen_blog_cover.py), no third-party licence.

### Daily 2026-11-06
- `northeast-monsoon-2026-27-johor-bahru-travel-tips` (EN). Sources: says.com 2026-10-27, thevibes.com 2026-10-27; no Johor-specific warning (stated). Cover: generated (gen_blog_cover.py), no third-party licence.

### Daily 2026-11-07
- `malaysia-multiple-entry-visa-31-nationalities-visa-run-jb` (EN). Sources: ivisa.com, visasnews.com, curlytales.com (Sept 2026), imi.gov.my title only; nationality list/existing-MEV validity unconfirmed (stated). Cover: generated (gen_blog_cover.py), no third-party licence.

### Daily 2026-11-08
- `malaysia-visa-free-india-china-ends-31-december-2026-jb-visa-run` (EN). Sources: thestar.com.my 2024-12-20, outlooktraveller.com 2025-08-13; no extension found (stated); MDAC timing not quoted. Cover: generated (gen_blog_cover.py), no third-party licence.

- Daily 2026-11-09: `singapore-vep-unpaid-fines-blocked-from-2-november-2026-driving-from-jb` (EN). Sources: LTA + MHA releases (2026-05-15), NST 2026-10-11. Cover: generated text cover, own work, no third-party licence.

- Daily 2026-11-10: `larkin-sentral-rm2-boarding-fee-singapore-bound-buses-jb` (EN). Sources: landtransportguru.net (2026-06-26), mothership.sg (2023-01-02), thestar.com.my (2026-06-25); no official notice found (stated). Cover: generated text cover, own work, no third-party licence.

- Daily 2026-11-11: `visit-johor-year-extended-2027-travel-charge-rm3-what-visitors-know` (EN). Sources: The Star 2026-10-27, NST 2026-10-26, Malay Mail 2025-11-22, Iskandarian + VnExpress 2025-11-25; charge rules unconfirmed (stated). Cover: generated text cover, own work, no third-party licence.

- Daily 2026-11-13: `cross-border-taxi-quota-500-cdg-zig-kumpool-16-november-2026-jb` (EN). Sources: thestar.com.my (2026-11-06, ST/ANN), nst.com.my (2026-11-06), littlebigreddot.com (2026-11-08); no official LTA/APAD page fetched, Malay Mail 403 (stated). Cover: generated text cover, own work, no third-party licence.

- Daily 2026-11-14: `causeway-4-november-2026-jam-no-power-outage-ica-says-jb` (EN). Sources: mothership.sg (2026-11-05), thestar.com.my (2026-11-04); ICA Facebook and Star 5 Nov clarification unread (stated). Also corrected the 2026-11-05 post that had stated a Woodlands power outage as fact. Cover: generated text cover, own work, no third-party licence.

- Daily 2026-11-15: `digital-border-clearance-january-2027-tuas-woodlands-apcs-jb-travellers` (EN). Sources: thevibes.com (2026-07-05), ica.gov.sg release (2026-05-08, via summariser); MyNIISe date unconfirmed, Malay Mail 403 (stated). Cover: generated text cover, own work, no third-party licence.

- Daily 2026-11-16: no post (no verifiable fresh topic; see log.md).

- Daily 2026-11-17: `festival-orkid-johor-bahru-2026-hutan-bandar-19-23-november` (EN). Sources: visitjohor2026.my event page p=12132, thesmartlocal.com Hutan Bandar guide (2026-05-20); fee/hours/programme not published (stated). Cover: generated text cover, own work, no third-party licence.

- Daily 2026-11-18: no post (GEGO Music Festival 25-27 Dec seen only as search snippet, event page 404, no second source; see log.md).

- Daily 2026-11-19: `year-end-school-holidays-2026-woodlands-tuas-heavy-traffic-20-nov-3-jan-jb-guide` (EN). Sources: ICA release 2026-11-16, says.com (MOE holidays), mothership.sg 2025-11 (context); The Star/Malay Mail unread (stated). Cover: generated text cover, own work, no third-party licence.

- Daily 2026-11-21: `rts-link-body-scanners-bukit-chagar-checkpoint-what-to-expect-2026` (EN). Sources: Malay Mail 2026-10-28, The Star 2026-10-29, Bernama 2026-05-08, The Star 2026-05-08; sources conflict on counts/opening month (stated in post). Cover: generated text cover (own work, no licence issue).

- Daily 2026-11-22: no post (no verifiable fresh topic; see log.md).

- Daily 2026-11-23: no post (no verifiable fresh topic; see log.md).

- Daily 2026-11-24: `malaysia-ends-visa-free-entry-indian-nationals-1-january-2027-jb-travellers` (EN). Sources: dtnext.in, deccanchronicle.com, dailypioneer.com (PTI), visasnews.com, all 2026-11-19 citing JIM notice 2026-11-17; official page unread, fee/China status unconfirmed (stated). Cover: generated text cover, own work, no third-party licence.

- Daily 2026-11-25: `malaysian-10-year-passport-online-renewal-2-november-2026-jb-border-commuters` (EN). Sources: nst.com.my 2026-11-01, ringgitplus.com 2026-11-03, imi.gov.my fee page; Malay Mail 403 unread. Cover: generated text cover (own work, no licence issue).

- Daily 2026-11-26: `suresh-peters-legends-vibe-live-in-jb-5-december-2026-paradigm-mall` (EN). Sources: bernama.com 2026-10-13, thesun.my (same Bernama wire, so effectively one source); ticket status/showtime unconfirmed (stated). Cover: generated text cover, own work, no licence issue.

- Daily 2026-11-27: no post (no verifiable fresh topic; see log.md).

- Daily 2026-11-28: no post (no verifiable fresh topic; see log.md).

- Daily 2026-11-29: `rts-link-fares-january-2027-bukit-chagar-shuttle-what-we-know` (EN). Sources: cj.my, urgent.news 2026-11-27 (both secondary; fare estimate S$5-7 flagged unconfirmed). Cover: generated text cover, own work.

- Daily 2026-11-30: `visit-johor-extended-2027-what-it-means-for-visitors` (EN). Sources: NST 26 Oct, The Star 26+27 Oct 2026 (Nov 19 announcement itself unread; end date unconfirmed, flagged). Cover: generated text cover, own work.

- Daily 2026-12-05: `causeway-tidal-flow-lorries-1-december-2026-what-it-means-for-jb-travellers` (EN). Sources: The Star 2026-11-30, Mothership 2026-11-27 (actual opening on 1 Dec unconfirmed, stated). Cover: generated text cover, own work.

- Daily 2026-12-06: `rts-link-woodlands-north-one-stop-immigration-what-travellers-need-to-know` (EN). Sources: The Star 2+3 Dec 2026 (ST/ANN), Mothership 2026-09-05 (opening date Jan vs Feb conflict, stated). Cover: generated text cover, own work.

- Daily 2026-12-07: `illegal-cross-border-rides-singapore-s10000-fine-december-2026-jb-travellers` (EN). Sources: NST 2026-12-04, Mothership 2026-10-08 (commencement date unconfirmed officially, stated). Cover: generated text cover, own work.

- Daily 2026-12-08: `toppen-foodland-johor-bahru-opens-15-december-2026-what-we-know` (EN). Sources: Seth Lui (upd. 2 Dec 2026), PR Newswire APAC 2026-08-17, EdgeProp 2026-04-01 (date/hours single-source, floor conflict; stated). Cover: generated text cover, own work.
- Daily 2026-12-09: `malaysian-taxis-s15-per-trip-singapore-from-1-january-2027-jb-travellers`. Sources: The Star ASEAN+ (25 Jun 2026), The Star (23 Nov 2026). Cover: generated text cover, own work (no licence).
- Daily 2026-12-10: `johor-budget-hotels-90-percent-weekends-year-end-2026-book-early-jb` (EN). Sources: The Star 2026-12-07, The Star 2026-11-16 (ICA advisory); 90% is one association chairman's figure for member hotels (stated). Cover: generated text cover, own work.
- Daily 2026-12-11: `myniise-register-before-rts-link-opens-bukit-chagar-egates-jb-guide` (EN). Sources: Bernama 2026-12-03, The Sun Malaysia, Lowyat.NET 2026-10-28, Malay Mail 2026-05-08; RTS opening month conflict stated. Cover: generated text cover, own work.
- Daily 2026-12-13: `jb-day-trip-worth-three-hour-causeway-jam-price-check-december-2026` (EN). Sources: NST 2026-12-02, The Star 2026-03-05, The Star/ST-ANN 2026-11-16; NST prices are social-media based and indicative (stated). Cover: generated text cover, own work.
- Daily 2026-12-14: `jpj-bar-singapore-cars-unpaid-summonses-leaving-malaysia-4-january-2027-jb-drivers` (EN). Sources: The Star 2026-12-11, Mothership 2026-12-11; Mothership inconsistent on checkpoint stops (stated). Cover: generated text cover, own work.
- Daily 2026-12-15: `legoland-malaysia-brick-tacular-holidays-new-years-eve-drone-show-2026-jb-guide` (EN). Sources: legoland.com.my press release 2026-11-13 + event page, Alvinology 2026-11-23; drone count/dates differ across sources and show time/price unpublished (stated). Cover: generated text cover, own work.

- Daily 2026-12-16: no post (no verifiable fresh topic; see log.md).
- Daily 2026-12-17: `causeway-second-link-queues-december-2026-what-happened-so-far-jb` (EN). Sources: AsiaOne 2026-12-10 and 2026-12-16 (same outlet relaying ICA; Malay Mail 403, unused; stated). Cover: generated text cover, own work.
- Daily 2026-12-18: `changi-airport-coach-to-johor-bahru-ts1-wts9-fares-times-2026-guide` (EN). Sources: changiairport.com coach page, wtstravel.com.sg, Little Big Red Dot 2026-12-12 (secondary); Transtar site unread, stated. Cover: generated text cover, own work.

- Daily 2026-12-19: `mdac-via-myniise-app-1-january-2027-health-declaration-jb-visitors` (EN). Sources: The Star 16 Dec 2026, Lowyat 28 Oct 2026, TheSmartLocal, NST 2 Jul 2026. Cover: generated text cover, own work.
- Daily 2026-12-20: `new-places-to-eat-and-stay-johor-bahru-december-2026-toppen-foodland-jw-marriott` (EN). Sources: Seth Lui 1-2 Dec, CJ.my, Rus Tourism News 2 Dec, Daniel's Food Diary, Mid Valley Southkey tenant page; Toppen opening not confirmed post-event, stated. Cover: generated text cover, own work.
- Daily 2026-12-21: `wrong-passport-or-qr-code-singapore-checkpoints-year-end-2026-check-before-you-leave` (EN). Sources: ICA media release 16 Nov 2026 (full), ICA QR page (partial load, stated); scope of the 46/74 cases not stated by ICA (stated). Cover: generated text cover, own work.
- Daily 2026-12-22: `christmas-new-year-2026-causeway-woodlands-tuas-ica-advisory-jb-long-weekends` (EN). Sources: Malay Mail/AsiaOne 2026-12-18 + 2026-12-08 (ICA release itself unread, stated). Cover: generated text cover, own work.
- Daily 2026-12-23: `rts-link-fare-rm9-from-jb-s9-from-singapore-announced-december-2026` (EN, +ZH, +MS). Sources: The Star 2026-12-22, Mothership 2026-12-22 (opening date unconfirmed, stated). Cover: generated text cover, own work.
- Daily 2026-12-24: `singapore-passport-holders-mdac-from-1-january-2027-johor-causeway` (EN, +ZH, +MS). Sources: The Straits Times via Asia News Network 24 Dec + Yahoo SG 23 Dec (one report), Goody Feed 24 Dec; AKPS Facebook post unread (stated); BusinessToday 403, unused. Corrected older "Singaporeans exempt" text (weekly 30 Oct, two blog.go posts, 19 Dec MyNIISe post, /visa-run). Cover: real photo, Commons File:Causeway_11.jpg (Slleong, CC0).
- Daily 2026-12-25: `ktmb-extra-cny-2027-trains-jb-sentral-ipoh-tickets-29-december` (EN, +ZH, +MS). Sources: Malay Mail/Bernama 2026-12-24, MissLobang 2026-11-23 (JB-Penang change, secondary). Fares, times and per-route dates not published (stated). Cover: Commons photo by *angys*, CC BY-SA 4.0 (credited in caption).
- Daily 2026-12-28: `malaysia-immigration-system-outage-26-december-2026-johor-checkpoints` (EN, +ZH, +MS). Sources: AsiaOne x2 and Mothership, 26 Dec 2026 (cause unconfirmed, stated). Cover: Commons Bangunan_Sultan_Iskandar_2.jpg, Slleong, CC0. Also shipped the unpublished 26 Dec `new-year-eve-2026-johor-bahru-countdown-fireworks-drone-show` (EN, +ZH, +MS); cover Commons Puteri_Harbour_Marina.jpg, Chongkian, CC BY-SA 4.0.
- Daily 2026-12-29: `1-january-2027-changes-johor-singapore-travellers-checklist` (EN, +ZH, +MS). Sources: CJ.MY, Goody Feed, The Star, VisasNews, FMT, Mothership, The Vibes (all fetched 29 Dec; details in log.md). Cover: Commons photo by ZKang123, CC BY-SA 4.0.
- Daily 2026-12-30: `bas-my-johor-bahru-bus-2027-what-visitors-should-know` (EN, +ZH, +MS). Sources: Bernama, The Edge, The Star x2, CJ.MY, Land Transport Guru (details in log.md). Cover: Commons photo by *angys*, CC BY-SA 4.0.
- Daily 2026-12-31: `thaipusam-2027-johor-bahru-visitor-guide` (EN, +ZH, +MS). Sources: PublicHolidays.com.my, 24local, malaysiaproperty1.com, The Star x2, MyTrip.my (details in log.md). Cover: Commons photo by *angys*, CC BY-SA 4.0.
- Daily 2027-01-01: `jalan-jim-quee-private-cars-2027-jb-checkpoint-pick-up-guide` (EN, +ZH, +MS). Sources: Media Digital Johor, The Star x3, StayWoke Property (details in log.md). Cover: Commons photo by S5A-0043, CC BY 4.0.
- Daily 2027-01-02: `jb-sentral-ets-2027-change-at-kl-sentral-penang-padang-besar` (EN, +ZH, +MS). Sources: The Star, Citizens Journal x2, MissLobang (details in log.md). Cover: Commons photo by Warikowit, CC BY 4.0.
