package data

// Daily blog 2026-11-29: RTS Link fare timing and Bukit Chagar shuttle plans (Johor state assembly, 25/26 Nov 2026).
// Sources fetched 2026-11-29: cj.my (undated page, "15 hours ago"), urgent.news 2026-11-27 (brief citing mothership.sg).
// Malay Mail, paultan, theindependent.sg and newsy-today returned 403 and were not used for facts.
// The two sources disagree on the assembly date (25 vs 26 Nov); the post says so. Tidal-flow details not used (unclear).
func init() {
	posts := []BlogPost{
		{
			Slug:          "rts-link-fares-january-2027-bukit-chagar-shuttle-what-we-know",
			Title:         "RTS Link Fares Expected in January 2027, Plus a Bukit Chagar Shuttle: What We Know",
			Excerpt:       "A Johor state committee chairman said RTS Link fares should be announced in January 2027, about a month before opening. Also: a four-bus shuttle plan to Bukit Chagar station, and what is still unconfirmed. Checked 29 November 2026.",
			Date:          "2026-11-29",
			LastModified:  "2026-12-23",
			Category:      "Travel Tips",
			Author:        "Pelangi Capsule Hostel",
			ReadTime:      "4 min read",
			Tags:          []string{"rts-link", "bukit-chagar", "fares", "johor-bahru", "singapore-to-jb", "border-crossing"},
			FeaturedImage: "/images/blog/rts-link-fares-january-2027-shuttle-cover.webp",
			ImageAlt:      "Card reading RTS Link fares expected January 2027, Bukit Chagar shuttle plan, with a RM35 capsule from Pelangi Capsule Hostel",
			InLanguage:    "en",
			Content: `
<p><strong>Update, 23 December 2026:</strong> the fare has now been announced: <a href="/blog/rts-link-fare-rm9-from-jb-s9-from-singapore-announced-december-2026">RM9 from JB, S$9 from Singapore</a>. The estimates below are out of date.</p>

<h2>The Short Version</h2>
<p>Johor state official <strong>Mohamad Fazli Mohamad Salleh</strong>, chairman of the State Public Works, Transport, Infrastructure and Communications Committee, said in the state assembly that <strong>RTS Link fares are expected to be announced in January 2027</strong>, about a month before passenger service starts. The fare structure is <strong>not final</strong>. We read two reports on 29 November 2026.</p>

<figure class="blog-figure"><img src="/images/blog/rts-link-fares-january-2027-shuttle-cover.webp" alt="Card reading RTS Link fares expected January 2027, Bukit Chagar shuttle plan, with a RM35 capsule from Pelangi Capsule Hostel" loading="lazy" width="1200" height="630"><figcaption>RTS Link: fares due January 2027, shuttle planned for Bukit Chagar.</figcaption></figure>

<h2>What Was Said</h2>
<ul>
  <li><strong>Fares:</strong> the announcement is expected in January 2027, a month before opening. The two reports say the official prices will come from Malaysia's Transport Ministry. Earlier estimates of <strong>S$5 to S$7 per trip</strong> are only estimates; no official confirmation yet.</li>
  <li><strong>Opening:</strong> cj.my says the RTS Link is due to open in <strong>February 2027</strong>. Our earlier post on the delay: <a href="/blog/rts-link-delayed-february-2027-visa-run-jb">RTS Link delayed to February 2027</a>.</li>
  <li><strong>Shuttle:</strong> cj.my reports a shuttle of <strong>four buses every 15 minutes</strong> linking the Kota Jail area, SKS Mall, R&amp;F Mall and a Kota Jail park-and-ride with Bukit Chagar station, run by the Johor Public Transport Corporation. The report says <strong>no start date has been given</strong>, and gives no shuttle fare or operating hours.</li>
  <li><strong>Feeder bus and walkway:</strong> cj.my also reports a feeder bus from JB Sentral to Bukit Chagar funded with RM1.5 million from the 2027 Johor Budget, and a RM60 million link from the KTM Komuter line to the station that may not be ready by February.</li>
</ul>

<h2>What Does Not Match</h2>
<p>The two pages give different dates for the assembly session: urgent.news says 25 November, cj.my says Thursday 26 November. We could not tell which is correct, and it does not change the content. We could not open several other reports (403 errors), so we have not used them.</p>

<h2>What This Means for You</h2>
<p>Do not plan a budget around S$5 to S$7 yet. Wait for the January announcement. Until the train opens, most people still cross by the Causeway or Second Link; see our <a href="/blog/singapore-to-jb-day-trip-causeway-guide">Singapore to JB day trip guide</a>. If you want to be near the future Bukit Chagar station, remember the shuttle and feeder plans have no start dates, so check again nearer the opening. Our <a href="/blog/rts-link-johor-bahru-singapore-traveler-guide">RTS Link traveller guide</a> covers the basics.</p>

<h2>Staying in Johor Bahru</h2>
<p>A capsule at Pelangi Capsule Hostel is <strong>RM35 per night</strong>, and a new guest booking direct on our website pays <strong>RM30 for the first night</strong>. Check-in starts from <strong>2:00 PM</strong>. Payment is in MYR or SGD. <a href="/book">Book direct here</a>, see <a href="/rooms">our rooms</a>, or <a href="/contact">contact us</a>.</p>

<h2>Sources (checked 29 November 2026)</h2>
<ul>
  <li><a href="https://cj.my/162615/rts-link-shuttle-to-run-four-buses-every-15-minutes-in-jb" target="_blank" rel="noopener">cj.my, RTS Link shuttle report (page shows no absolute date)</a></li>
  <li><a href="https://urgent.news/2026/11/27/jb-spore-rts-link-fare-announcement-expected-in-january-says-johor" target="_blank" rel="noopener">urgent.news, 27 November 2026</a></li>
</ul>
<p><small>Plans can change before opening; confirm with official sources before you travel.</small></p>
`,
		},
	}

	for i := range posts {
		posts[i].ReadingTimeMinutes = _blogComputeReadingTime(posts[i].Content)
	}
	BlogPosts = append(BlogPosts, posts...)
}
