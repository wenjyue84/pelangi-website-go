package data

// Daily blog 2026-12-05: Causeway tidal flow (contra-lane) for commercial vehicles from 1 Dec 2026.
// Every fact traces to pages fetched on 2026-12-05: The Star (Venesa Devi, 2026-11-30) and
// Mothership (Nadya Pang, 2026-11-27). Neither page confirms the system actually opened on 1 Dec,
// which lane or direction is used, or any effect on private cars; the post says so.
func init() {
	posts := []BlogPost{
		{
			Slug:          "causeway-tidal-flow-lorries-1-december-2026-what-it-means-for-jb-travellers",
			Title:         "Causeway Tidal Flow for Lorries From 1 December 2026: What It Means for JB Travellers",
			Excerpt:       "Johor announced a tidal flow (contra-lane) system on the Causeway for commercial vehicles, Monday to Friday, 5.30am to 9am, from 1 December 2026. What the reports say, what they do not say, and how to plan a weekday morning crossing. Sources checked 5 December 2026.",
			Date:          "2026-12-05",
			LastModified:  "2026-12-05",
			Category:      "Travel Tips",
			Author:        "Pelangi Capsule Hostel",
			ReadTime:      "4 min read",
			Tags:          []string{"causeway", "tidal-flow", "contra-lane", "woodlands-checkpoint", "johor-bahru-to-singapore", "morning-commute", "2026"},
			FeaturedImage: "/images/blog/causeway-tidal-flow-lorries-1-dec-2026-cover.webp",
			ImageAlt:      "Text cover: Causeway tidal flow for commercial vehicles from 1 December 2026",
			InLanguage:    "en",
			Content: `
<h2>The Short Version</h2>
<p>Johor's state government said a <strong>tidal flow system for commercial vehicles</strong> would be implemented on the <strong>Johor-Singapore Causeway from 1 December 2026</strong>. It is to run <strong>Monday to Friday, 5.30am to 9am</strong>, with Malaysian and Singapore authorities, including the police and Singapore's Immigration and Checkpoints Authority (ICA), coordinating. It is aimed at lorries and freight, not at ordinary travellers. We read two news reports on 5 December 2026. Neither confirms how it has run since it was due to start.</p>

<figure class="blog-figure"><img src="/images/blog/causeway-tidal-flow-lorries-1-dec-2026-cover.webp" alt="Text cover: Causeway tidal flow for commercial vehicles from 1 December 2026" loading="lazy" width="1200" height="630"></figure>

<h2>What the Reports Say</h2>
<ul>
  <li><strong>Who announced it:</strong> Mohamad Fazli Mohamad Salleh, chairman of the Johor state works, transport, infrastructure and communications committee, in the state assembly.</li>
  <li><strong>When:</strong> from 1 December 2026, Monday to Friday, 5.30am to 9am.</li>
  <li><strong>What it is:</strong> The Star describes tidal flow as traffic management that temporarily reverses the direction of traffic on existing lanes. Mothership quotes it as aiming "to improve commercial vehicles' movement, especially for lorries".</li>
  <li><strong>Preparation:</strong> Mothership reports four simulations before full implementation, with ground deployment exercises starting on 9 September.</li>
  <li><strong>Industry reaction:</strong> The Star quotes the Johor Trucking Association president saying 5.30am to 9am is "a good starting point", but whether it is enough can only be known after actual implementation and monitoring. A small-business association leader suggested dedicated lanes for perishable goods; that was a suggestion, not an announced plan.</li>
</ul>
<p>Sources: <a href="https://www.thestar.com.my/news/nation/2026/11/30/contra-lane-flow-to-begin" rel="noopener">The Star, 30 Nov 2026</a> and <a href="https://mothership.sg/2026/11/rts-fare-prices/" rel="noopener">Mothership, 27 Nov 2026</a>, both checked 5 December 2026.</p>

<h2>What We Could Not Confirm</h2>
<ul>
  <li>Neither page says the system actually opened on 1 December. Both describe it as planned or starting "from tomorrow".</li>
  <li>Neither names the lane or the direction of travel.</li>
  <li>Neither says anything about private cars, motorcycles or buses. Do not assume your own crossing is affected, or improved.</li>
  <li>We found no report on its effect on congestion yet.</li>
</ul>

<h2>Planning a Weekday Morning Crossing</h2>
<p>Weekday 5.30am to 9am is also the busiest commuter window at the Causeway, and ICA has already warned of continuous heavy traffic at Woodlands and Tuas during the year-end school holidays. See <a href="/blog/year-end-school-holidays-2026-woodlands-tuas-heavy-traffic-20-nov-3-jan-jb-guide">our year-end holiday guide</a>. A few practical points that do not depend on the new system:</p>
<ul>
  <li>Expect temporary lane changes and marshals on the roads leading to the Causeway during that window, and follow their signs over your map app.</li>
  <li>If you are on foot or on a bus, allow extra time; vehicle queues affect buses too. Our <a href="/blog/causeway-crossing-guide-backpackers">Causeway crossing guide for backpackers</a> and <a href="/blog/jb-singapore-commuter-guide-2026">JB-Singapore commuting guide</a> cover the options.</li>
  <li>The RTS Link is not yet open; see <a href="/blog/rts-link-delayed-february-2027-visa-run-jb">the RTS Link timeline</a> before planning around it.</li>
</ul>

<h2>Stay Near the Border at Pelangi Capsule Hostel</h2>
<p>Pelangi Capsule Hostel is at 26A Jalan Perang, Taman Pelangi, Johor Bahru. A capsule is <strong>RM35 per night</strong>, and <strong>RM30 for the first night</strong> if you are a first-time guest booking direct on our website. Check-in is from 2:00 PM. We accept payment in MYR and SGD. <a href="/book">Book direct</a>, see <a href="/rooms">rooms</a>, or <a href="/contact">contact us</a>.</p>

<h2>FAQ</h2>
<h3>When does the Causeway tidal flow start?</h3>
<p>The reports we read say 1 December 2026, Monday to Friday, 5.30am to 9am. We could not confirm that it opened on schedule.</p>
<h3>Is it for private cars?</h3>
<p>The reports describe it as a system for commercial vehicles, especially lorries. They do not say anything about private cars.</p>
<h3>Which lane is reversed?</h3>
<p>Neither report says.</p>
`,
		},
	}

	for i := range posts {
		posts[i].ReadingTimeMinutes = _blogComputeReadingTime(posts[i].Content)
	}
	BlogPosts = append(BlogPosts, posts...)
}
