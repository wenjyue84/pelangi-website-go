package data

// Daily blog 2026-12-14: JPJ to bar Singapore-registered vehicles with unpaid JPJ summonses from leaving Malaysia.
// Every fact traces to pages fetched on 2026-12-14: The Star (JPJ to bar Singapore vehicles with unpaid summonses
// from leaving Malaysia, 11 Dec 2026) and Mothership (M'sia to stop foreign vehicles that didn't pay fines from
// leaving, 11 Dec 2026). Mothership is internally inconsistent about whether vehicles are stopped at the two
// checkpoints; the post follows The Star and says so. No per-summons fine amounts were printed; none are quoted.
func init() {
	posts := []BlogPost{
		{
			Slug:          "jpj-bar-singapore-cars-unpaid-summonses-leaving-malaysia-4-january-2027-jb-drivers",
			Title:         "Driving Out of JB After 4 January 2027? Unpaid JPJ Summonses Can Now Stop You",
			Excerpt:       "From 4 January 2027, Malaysia's JPJ says Singapore-registered vehicles with unpaid JPJ summonses must settle before returning home. What The Star and Mothership reported on 11 December 2026, what they disagree on, and what to do before you drive. Sources checked 14 December 2026.",
			Date:          "2026-12-14",
			LastModified:  "2026-12-14",
			Category:      "Travel Tips",
			Author:        "Pelangi Capsule Hostel",
			ReadTime:      "4 min read",
			Tags:          []string{"johor-bahru", "jpj", "summons", "driving", "singapore-vehicles", "causeway", "2026"},
			FeaturedImage: "/images/blog/jpj-unpaid-summonses-exit-bar-jan-2027-cover.webp",
			ImageAlt:      "Text cover: JPJ to bar Singapore cars with unpaid summonses from leaving Malaysia, 4 January 2027",
			InLanguage:    "en",
			Content: `
<h2>The Short Version</h2>
<p>On 11 December 2026, The Star reported that Malaysia's Road Transport Department (JPJ) will start stopping foreign-registered vehicles with unpaid JPJ summonses from leaving the country, <strong>from Monday, 4 January 2027</strong>. The first phase targets Singapore-registered vehicles with outstanding JPJ summonses; police summonses are to follow later. Drivers can still enter Malaysia for business or tourism, but JPJ's Director-General Datuk Aedy Fadly Ramli said they must settle before returning home.</p>

<figure class="blog-figure"><img src="/images/blog/jpj-unpaid-summonses-exit-bar-jan-2027-cover.webp" alt="Text cover: JPJ to bar Singapore cars with unpaid summonses from leaving Malaysia, 4 January 2027" loading="lazy" width="1200" height="630"></figure>

<h2>The Numbers JPJ Gave</h2>
<ul>
  <li><strong>14,280</strong> outstanding summonses involving Singapore-registered vehicles, covering 2014 to September 2026.</li>
  <li><strong>RM4.28 million</strong> in unpaid compounds (about S$1.3 million, per Mothership), excluding police summonses.</li>
</ul>
<p>Neither article printed the amount of an individual summons, so we do not quote one.</p>

<h2>What Happens at the Border</h2>
<p>The Star says vehicles will <em>not</em> be stopped at the Sultan Iskandar Building (Causeway) or the Sultan Abu Bakar Complex (Second Link) in order to avoid congestion. Enforcement happens inside Malaysia, and vehicles with outstanding summonses are notified through the Vehicle Entry Permit (VEP) system when they enter. Officers are also reported to be planning large-scale checks from 4 January.</p>
<p><strong>The two reports do not fully agree.</strong> Mothership first says the restriction will be enforced at the two border exit points, then later says JPJ will not stop vehicles there. We follow The Star's clearer version, but exactly where and how a vehicle is stopped on 4 January is something we could not confirm. Check the latest JPJ notice before you drive.</p>

<h2>How to Settle a Summons</h2>
<p>Both outlets say you can pay at any JPJ counter in Malaysia or at JPJ mobile units now. A guest mode in the MyJPJ app for foreigners and non-registered users is planned for the January update; we could not confirm its release date, so do not rely on it for a trip in the first week of January.</p>

<h2>Do Not Mix This Up With the Singapore-Side Rule</h2>
<p>Singapore has a separate rule: foreign vehicles with unpaid Singapore fines cannot renew their VEP from 2 November 2026. We cover that in <a href="/blog/singapore-vep-unpaid-fines-blocked-from-2-november-2026-driving-from-jb">our VEP fines guide</a>. The rule above is Malaysia's, and it is about unpaid <em>Malaysian</em> JPJ summonses.</p>

<h2>What We Suggest Before You Drive In</h2>
<p>These are our own suggestions, not claims from the articles.</p>
<ul>
  <li>If you have driven in Malaysia before, check for old summonses (speeding cameras and parking compounds are common) before you plan a return trip.</li>
  <li>Allow time at a JPJ counter on your way back rather than discovering a summons at the last minute.</li>
  <li>Keep your VEP RFID working and your vehicle documents on you.</li>
</ul>
<p>Sources: <a href="https://thestar.com.my/news/nation/2026/12/11/jpj-to-bar-singapore-vehicles-with-unpaid-summonses-from-leaving-malaysia" rel="noopener">The Star, 11 Dec 2026</a> and <a href="https://mothership.sg/2026/12/malaysia-deny-exit/" rel="noopener">Mothership, 11 Dec 2026</a>, both read on 14 December 2026.</p>

<h2>Stay at Pelangi Capsule Hostel</h2>
<p>Pelangi Capsule Hostel is at 26A Jalan Perang, Taman Pelangi, Johor Bahru. A capsule is <strong>RM35 per night</strong>, and <strong>RM30 for the first night</strong> if you are a first-time guest booking direct on our website. Check-in is from 2:00 PM. We accept payment in MYR and SGD. <a href="/book">Check dates and book direct</a>, see <a href="/rooms">rooms</a>, or <a href="/contact">contact us</a>.</p>

<h2>FAQ</h2>
<h3>When does the rule start?</h3>
<p>Monday, 4 January 2027, according to The Star and Mothership.</p>
<h3>Who is affected first?</h3>
<p>Foreign-registered vehicles with unpaid JPJ summonses, with Singapore-registered vehicles the focus. Police summonses are to be added later.</p>
<h3>Can I still enter Malaysia with an unpaid summons?</h3>
<p>The Star reports you can still enter for business or tourism, but you must settle before returning to Singapore.</p>
`,
		},
	}

	for i := range posts {
		posts[i].ReadingTimeMinutes = _blogComputeReadingTime(posts[i].Content)
	}
	BlogPosts = append(BlogPosts, posts...)
}
