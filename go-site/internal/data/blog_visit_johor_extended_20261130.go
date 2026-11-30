package data

// Daily blog 2026-11-30: Visit Johor campaign extended into 2027.
// Sources fetched 2026-11-30: NST 26 Oct 2026 (page lists a related headline dated 19 Nov 2026), The Star 26 Oct and 27 Oct 2026.
// Berita Harian (the only report of the 31 Dec 2027 end date and the 12-point plan) returned 403: the end date is flagged unconfirmed.
// The 19 Nov NST article itself was not opened; only its headline is quoted.
func init() {
	posts := []BlogPost{
		{
			Slug:          "visit-johor-extended-2027-what-it-means-for-visitors",
			Title:         "Visit Johor Campaign Extended Into 2027: What It Means for Visitors",
			Excerpt:       "Johor will keep its Visit Johor tourism campaign running into 2027, with RM24.75 million in headline funding. What was announced, what is still unconfirmed, and what it means if you are planning a trip. Checked 30 November 2026.",
			Date:          "2026-11-30",
			LastModified:  "2026-11-30",
			Category:      "Travel Tips",
			Author:        "Pelangi Capsule Hostel",
			ReadTime:      "3 min read",
			Tags:          []string{"visit-johor", "johor-bahru", "tourism", "2027", "rts-link", "travel-news"},
			FeaturedImage: "/images/blog/visit-johor-extended-2027-cover.webp",
			ImageAlt:      "Card reading Visit Johor extended into 2027, with a RM35 capsule from Pelangi Capsule Hostel",
			InLanguage:    "en",
			Content: `
<h2>The Short Version</h2>
<p>The Johor government is extending the <strong>Visit Johor 2026</strong> tourism campaign into 2027. The plan was announced in late October 2026, with details promised for the Johor Budget presentation on <strong>19 November</strong>. A headline on the New Straits Times page, dated 19 November 2026, reads <em>"Johor extends Visit Johor Year to 2027 with RM24.75mil boost"</em>. We read the October reports in full; we could not open the 19 November article itself, so treat the RM24.75 million figure as a headline we saw, not a breakdown we checked.</p>

<figure class="blog-figure"><img src="/images/blog/visit-johor-extended-2027-cover.webp" alt="Card reading Visit Johor extended into 2027, with a RM35 capsule from Pelangi Capsule Hostel" loading="lazy" width="1200" height="630"><figcaption>Visit Johor is not ending on 31 December 2026.</figcaption></figure>

<h2>What the Reports Say</h2>
<ul>
  <li><strong>Extension:</strong> The Star (26 October 2026) reports that the campaign "will be extended to next year", with details to be announced in the state budget presentation the following month. Mentri Besar Onn Hafiz Ghazi is quoted saying the state wants to extend it.</li>
  <li><strong>Why:</strong> The Star (27 October) says industry players asked for more time because of global economic pressure and the Middle East conflict, which raised airfares and disrupted travel. The extension also lines up with Visit Malaysia 2026, extended to the end of next year.</li>
  <li><strong>Numbers:</strong> NST (26 October) reports a target of <strong>12 million tourists</strong> staying in Johor this year, 4.7 million arrivals from January to June, RM187 million spent on tourism products from 2022 to this year, and at least another RM50 million expected next year.</li>
  <li><strong>RTS Link:</strong> The Star (27 October) says the RTS Link is expected to start operating in <strong>February 2027</strong>. See our post on <a href="/blog/rts-link-delayed-february-2027-visa-run-jb">the RTS Link delay</a>.</li>
</ul>

<h2>What We Could Not Confirm</h2>
<p>A search summary of a Berita Harian report mentioned a new end date of 31 December 2027 and a 12-point plan. That page returned an access error (403) when we tried to open it, so we have <strong>not</strong> verified the end date, the list of initiatives or any visitor-facing perks such as discounts or free transport. Check the official Johor tourism channels before you plan around any of them.</p>

<h2>What This Means for You</h2>
<p>For a traveller, an extended campaign mainly means more state-backed events and promotion through 2027, not a change in border rules or prices. Entry rules, the VEP for cars and Causeway queues are separate matters; our <a href="/blog/singapore-to-jb-day-trip-causeway-guide">Singapore to JB day trip guide</a> and <a href="/blog/rts-link-johor-bahru-singapore-traveler-guide">RTS Link traveller guide</a> cover the practical side.</p>

<h2>Staying in Johor Bahru</h2>
<p>A capsule at Pelangi Capsule Hostel is <strong>RM35 per night</strong>, and a new guest booking direct on our website pays <strong>RM30 for the first night</strong>. Check-in starts from <strong>2:00 PM</strong>. Payment is in MYR or SGD. <a href="/book">Book direct here</a>, see <a href="/rooms">our rooms</a>, or <a href="/contact">contact us</a>.</p>

<h2>Sources (checked 30 November 2026)</h2>
<ul>
  <li><a href="https://www.nst.com.my/amp/news/regional/2026/10/1563919/johor-track-12mil-tourists-plans-extend-tourism-drive" target="_blank" rel="noopener">New Straits Times, 26 October 2026</a></li>
  <li><a href="https://www.thestar.com.my/news/nation/2026/10/26/visit-johor-2026-campaign-to-be-extended-into-2027" target="_blank" rel="noopener">The Star, 26 October 2026</a></li>
  <li><a href="https://www.thestar.com.my/news/nation/2026/10/27/visit-johor-2026-campaign-set-to-be-extended-to-next-year" target="_blank" rel="noopener">The Star, 27 October 2026</a></li>
</ul>
<p><small>Plans can change; confirm with official sources before you travel.</small></p>
`,
		},
	}

	for i := range posts {
		posts[i].ReadingTimeMinutes = _blogComputeReadingTime(posts[i].Content)
	}
	BlogPosts = append(BlogPosts, posts...)
}
