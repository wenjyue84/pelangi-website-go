package data

// Recurring series: "Johor Bahru mall events" (published every Wednesday and Friday).
// Edition 2026-12-09 covers 10 to 23 Dec 2026. Appended via init() like
// blog_jb_mall_events_20261127.go so blog.go is not touched.
//
// Every date below traces to a page fetched on 2026-12-09: midvalleysouthkey.com What's On
// (this-week, upcoming-week and the Christmas 2026 event page), suteramall.com Happenings list and
// its two Christmas detail pages (poster images only), johormalls.com LEGOLAND article. Where a source
// did not state a date, time, venue or price, the post says so. A web search found no confirmed
// listings for City Square, Paradigm, Komtar JBCC or AEON Tebrau / Bukit Indah; the Paradigm and
// City Square websites failed to load (certificate errors) when fetched.
func init() {
	posts := []BlogPost{
		{
			Slug:          "johor-bahru-mall-events-10-dec-23-dec-2026",
			Title:         "Johor Bahru Mall Events 10 – 23 Dec 2026: HOMElove Expo, Christmas at Southkey &amp; Sutera",
			Excerpt:       "What is on at the big JB malls over the next two weeks: the HOMElove Home &amp; Living Exhibition at Mid Valley Southkey on 11–13 Dec, a Getha roadshow on 14–20 Dec, and Christmas programmes at Mid Valley Southkey, Sutera Mall and LEGOLAND Malaysia. Dates checked 9 December 2026.",
			Date:          "2026-12-09",
			LastModified:  "2026-12-09",
			Category:      "Travel Tips",
			Author:        "Pelangi Capsule Hostel",
			ReadTime:      "3 min read",
			Tags:          []string{"johor-bahru-events", "mid-valley-southkey", "sutera-mall", "christmas", "shopping", "things-to-do-johor-bahru"},
			FeaturedImage: "/images/blog/johor-bahru-mall-events-10-dec-23-dec-2026.webp",
			ImageAlt:      "Card reading Johor Bahru mall events 10 to 23 December 2026 with a RM35 capsule from Pelangi Capsule Hostel",
			InLanguage:    "en",
			Content: `
<h2>The Short Version</h2>
<p>The one dated weekend event we found is the <strong>HOMElove Home &amp; Living Exhibition</strong> at Mid Valley Southkey on <strong>11–13 December</strong>. After that, a <strong>Getha roadshow</strong> runs <strong>14–20 December</strong> at the mall. The rest of the window is Christmas season: <strong>Christmas 2026</strong> at Mid Valley Southkey, the <strong>Jingle &amp; Joy Christmas Carnival</strong> and <strong>Icy Pixie Christmas Playground</strong> at Sutera Mall, and <strong>LEGOLAND Malaysia Brick-Tacular Holiday</strong>. We checked each listing on 9 December 2026.</p>

<figure class="blog-figure"><img src="/images/blog/johor-bahru-mall-events-10-dec-23-dec-2026.webp" alt="Card reading Johor Bahru mall events 10 to 23 December 2026 with a RM35 capsule from Pelangi Capsule Hostel" loading="lazy" width="1200" height="630"><figcaption>JB mall events, 10 – 23 Dec 2026.</figcaption></figure>

<h2>Mid Valley Southkey</h2>
<p>The What's On listing gives dates and locations but <em>no hours and no admission details</em> for the items below.</p>
<ul>
  <li><strong>HOMElove Home &amp; Living Exhibition, 11–13 Dec, South Court – Hall 1 &amp; Hall 2, Third Floor (MVEC).</strong></li>
  <li><strong>Getha Roadshow, 14–20 Dec, Village Grocer storefront (LVGS), Lower Ground Floor.</strong></li>
  <li><strong>YSL Holiday 2026, 7 Dec 2026 – 3 Jan 2027, North Court (GNC), Ground Floor.</strong></li>
  <li><strong>Christmas 2026, 20 Nov 2026 – 3 Jan 2027, mall-wide, Ground Floor.</strong> The page mentions a gift with purchase, but its terms are only in images. The mall's own hours are listed as 10 am – 10 pm daily.</li>
  <li><strong>Maybank Singapore Tourist Privileges Programme, until 31 Dec, and Maybank Singapore Dining Privileges Programme, until 31 Dec, both mall-wide.</strong> We did not read the terms, so none are stated here.</li>
</ul>

<h2>Sutera Mall</h2>
<p>Sutera Mall's Happenings page lists these two Christmas events. Their detail pages are poster images only, so <em>no venue within the mall, no times and no admission details</em> are stated.</p>
<ul>
  <li><strong>Jingle &amp; Joy Christmas Carnival, 27 Nov – 25 Dec 2026.</strong></li>
  <li><strong>Icy Pixie Christmas Playground, 21 Nov – 26 Dec 2026.</strong></li>
</ul>

<h2>Beyond the Malls</h2>
<ul>
  <li><strong>LEGOLAND Malaysia Brick-Tacular Holiday, 13 Nov 2026 – 3 Jan 2027.</strong> A holiday-season programme at the theme park in Iskandar Puteri. Park admission is required; the page does not state ticket prices. An Advent Calendar lucky draw runs 1–31 Dec (enter with RM199 spend in the park).</li>
</ul>

<h2>What About City Square, Paradigm, KSL, Komtar JBCC and AEON Tebrau / Bukit Indah?</h2>
<p>We found no confirmed event dates for these malls for 10–23 December, so we are not listing any. Some of their own websites would not load for us, so check each mall's social pages before you go; Christmas displays are often announced there first.</p>

<h2>Staying Near the Action</h2>
<p>A capsule at Pelangi Capsule Hostel is <strong>RM35 per night</strong>, and a new guest booking direct on our website pays <strong>RM30 for the first night</strong>. Check-in starts from <strong>2:00 PM</strong>. Bring your passport (or IC if Malaysian) because we need a photo of it to check you in. Year-end weekends fill rooms across Johor Bahru, so if your dates are fixed, <a href="/book">book direct here</a>. For the border crossing from Singapore, see <a href="/getting-here">Getting Here</a> and our <a href="/visa-run">visa run guide</a>.</p>

<h2>Sources (checked 9 December 2026)</h2>
<ul>
  <li><a href="https://www.midvalleysouthkey.com/whats-on/upcoming-week/" target="_blank" rel="noopener">Mid Valley Southkey — What's On</a></li>
  <li><a href="https://midvalleysouthkey.com/event/Christmas_2026/fa243669-b21e-4796-87b0-93de33ee3e61" target="_blank" rel="noopener">Mid Valley Southkey — Christmas 2026</a></li>
  <li><a href="https://www.suteramall.com/usr/gallery.aspx?pgid=9" target="_blank" rel="noopener">Sutera Mall — Happenings</a></li>
  <li><a href="https://johormalls.com/news/legoland-malaysia-brick-tacular-holiday-2026" target="_blank" rel="noopener">JohorMalls — LEGOLAND Malaysia Brick-Tacular Holiday</a></li>
</ul>
<p><small>Event dates, programmes and prices are as published by the organisers on the date checked and can change. This list is general information, not an endorsement of any event. We publish a refreshed JB mall events post every Wednesday and Friday.</small></p>
`,
		},
	}

	for i := range posts {
		posts[i].ReadingTimeMinutes = _blogComputeReadingTime(posts[i].Content)
	}
	BlogPosts = append(BlogPosts, posts...)
}
