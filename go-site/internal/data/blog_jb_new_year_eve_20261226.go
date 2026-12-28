package data

// Daily blog 2026-12-26: New Year's Eve 2026 countdowns in Johor Bahru and Iskandar Puteri.
// Sources fetched 2026-12-26: Sunway's NYE page (sunway.city/nye27), SAYS 23 December (sponsored by
// Sunway), LEGOLAND Malaysia press release 13 November, MIRS Drone Show 30 November, Sutera Mall's own
// listing, Pamper.My 26 December, CJ.MY, and Malay Mail 25 December (traffic).
// Not stated in the sources: admission prices for the countdowns, Sunway's fireworks launch time.
// The NST article returned no body; everythingboleh (Puteri Harbour, Sutera hours) was not read directly.
func init() {
	const (
		en  = "new-year-eve-2026-johor-bahru-countdown-fireworks-drone-show"
		zh  = "xinshan-2027-kuanian-daoshu-yanhua-wurenji-gonglue"
		ms  = "malam-tahun-baharu-2027-johor-bahru-countdown-bunga-api"
		img = "/images/blog/puteri-harbour-new-year-eve-2027-johor-cover.webp"
		sw  = `<a href="https://sunway.city/nye27/bigbox-next-chapter-festival.html" target="_blank" rel="noopener">Sunway City, NYE 2027 event page</a>`
		sy  = `<a href="https://says.com/my/lifestyle/sunway-is-welcoming-2027-with-a-concert-fireworks-late-night-shopping-more" target="_blank" rel="noopener">SAYS, 23 December 2026 (sponsored by Sunway)</a>`
		lg  = `<a href="https://www.legoland.com.my/our-company/press-centre/press-releases/2026-bricktacular-holiday/" target="_blank" rel="noopener">LEGOLAND Malaysia press release, 13 November 2026</a>`
		md  = `<a href="https://mirsdroneshow.com/legoland-malaysia-new-year-drone-show-2026-2027/" target="_blank" rel="noopener">MIRS Drone Show, 30 November 2026</a>`
		su  = `<a href="https://www.suteramall.com/usr/gallery.aspx?pgid=9&amp;eid=307" target="_blank" rel="noopener">Sutera Mall event listing</a>`
		cj  = `<a href="https://cj.my/165114/new-years-eve-in-johor-bahru-has-a-500-drone-show-at-8-45pm" target="_blank" rel="noopener">CJ.MY</a>`
		pm  = `<a href="https://www.pamper.my/news/lifestyle/where-to-celebrate-new-years-eve-2027-in-malaysia-16-biggest-free-countdown-parties-fireworks-festivals/" target="_blank" rel="noopener">Pamper.My, 26 December 2026</a>`
		mm  = `<a href="https://www.malaymail.com/news/singapore/2026/12/25/christmas-day-congestion-heavy-departure-traffic-at-woodlands-checkpoint-on-malaysia-singapore-border-says-ica/248436" target="_blank" rel="noopener">Malay Mail, 25 December 2026</a>`
		cr  = `<a href="https://commons.wikimedia.org/wiki/File:Puteri_Harbour_Marina.jpg" target="_blank" rel="noopener">Chongkian / Wikimedia Commons</a> (<a href="https://creativecommons.org/licenses/by-sa/4.0/" target="_blank" rel="noopener">CC BY-SA 4.0</a>, cropped and resized)`
		src = `<ul><li>` + sw + `</li><li>` + sy + `</li><li>` + lg + `</li><li>` + md + `</li><li>` + su + `</li><li>` + cj + `</li><li>` + pm + `</li><li>` + mm + `</li></ul>`
	)
	posts := []BlogPost{
		{
			Slug:        en,
			Title:       "New Year's Eve 2026 in Johor Bahru: Countdowns, Fireworks and LEGOLAND's Drone Show",
			Excerpt:     "Where to see in 2027 around Johor Bahru on 31 December: Sunway Big Box, R&F Princess Cove, Sutera Mall and a 500-drone show at LEGOLAND. Checked 26 December 2026.",
			InLanguage:  "en",
			AlternateZH: zh,
			AlternateMS: ms,
			ImageAlt:    "Boats moored at Puteri Harbour marina in Iskandar Puteri, Johor, in the evening",
			Tags:        []string{"new-year", "countdown", "fireworks", "events", "iskandar-puteri", "2027"},
			Content: `
<p>Spending 31 December in Johor? Here are the New Year's Eve 2027 countdowns we could trace to a listing, what each one says, and what is still unpublished. Everything was checked on <strong>26 December 2026</strong>.</p>

<figure class="blog-figure"><img src="` + img + `" alt="Boats moored at Puteri Harbour marina in Iskandar Puteri, Johor, in the evening" loading="lazy" width="1200" height="675"><figcaption>Puteri Harbour marina, Iskandar Puteri (file photo, 2020). Photo: ` + cr + `.</figcaption></figure>

<h2>Sunway Big Box Retail Park, Iskandar Puteri</h2>
<ul>
  <li><strong>"The Next Chapter: A New Year Festival"</strong>, 31 December from <strong>3 PM to 12 AM</strong>, according to Sunway's event page, which lists a countdown and fireworks.</li>
  <li>A Sunway-sponsored SAYS article names performers including Yuna, MASDO, Aizat Amdan and FUGO, plus two markets.</li>
  <li>It also says a <strong>five-minute fireworks display</strong> launches from the Wisma Sunway Big Box rooftop and Sunway Puteri Hills. No launch time is given.</li>
  <li>We saw no admission price or free-entry statement on the official page.</li>
</ul>

<h2>LEGOLAND Malaysia: 500-Drone Show</h2>
<ul>
  <li>LEGOLAND announced its first large-scale <strong>500-drone show</strong> for New Year's Eve, about 15 minutes, ending in a countdown to 2027, plus live music and LEGO characters.</li>
  <li>The drone show company lists it at <strong>8:45 PM</strong> on 31 December, subject to change by the organiser.</li>
  <li>The resort says the theme park is open until 9 PM from 25 December, so treat this as an early countdown, not a midnight one.</li>
  <li>Check ticket conditions with LEGOLAND before you go.</li>
</ul>

<h2>R&amp;F Princess Cove, Johor Bahru</h2>
<p>Pamper.My lists a countdown concert from "evening onwards" at the waterfront beside the Causeway, with live music, DJs, a food bazaar and <strong>midnight fireworks</strong>. It presents its list as free events. No performers or exact start time are named, and this is the only source we read for it.</p>

<h2>Sutera Mall, Skudai</h2>
<p>The mall lists <strong>"Sutera Together Musichella 2027"</strong> on 31 December. CJ.MY, quoting another event listing, says it runs from 7 PM to 1 AM at Car Park A with fireworks at midnight. We could not confirm those times on the mall's own page.</p>

<h2>Plan Your Way Back</h2>
<ul>
  <li>Singapore's checkpoint authority expects <strong>heavy traffic at Woodlands and Tuas from 24 December to 4 January</strong>, so leave plenty of time if you are crossing for the countdown.</li>
  <li>Iskandar Puteri and Skudai are outside the city centre. Decide how you will get back before you go, and expect ride-hailing to be busy after midnight.</li>
  <li>Keep your phone charged, agree on a meeting point, and carry your passport securely.</li>
  <li>Crossing from Singapore? Read our <a href="/blog/christmas-new-year-2026-causeway-woodlands-tuas-ica-advisory-jb-long-weekends">Christmas and New Year Causeway guide</a>.</li>
</ul>

<h2>Staying in Johor Bahru</h2>
<p>Pelangi Capsule Hostel is at 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru. A capsule is <strong>RM35 per night</strong>, and a first-time guest booking direct on our website pays <strong>RM30 for the first night</strong>. Check-in is from <strong>2:00 PM</strong>. Payment is in MYR or SGD. Year-end dates can fill up, so <a href="/book">book direct</a> early, see <a href="/rooms">our rooms</a> or <a href="/contact">contact us</a>.</p>

<h2>Sources (checked 26 December 2026)</h2>
` + src + `
<p><small>Times, line-ups and fireworks can change. Confirm with each organiser on the day.</small></p>
`,
		},
		{
			Slug:        zh,
			Title:       "2027 新山跨年攻略：倒数、烟花与 LEGOLAND 无人机秀",
			Excerpt:     "12 月 31 日在新山哪里倒数：Sunway Big Box、R&F Princess Cove、Sutera Mall，以及 LEGOLAND 的 500 架无人机秀。查证日期：2026 年 12 月 26 日。",
			InLanguage:  "zh-CN",
			AlternateEN: en,
			AlternateMS: ms,
			ImageAlt:    "柔佛 Iskandar Puteri 的 Puteri Harbour 码头傍晚停泊的船只",
			Tags:        []string{"跨年", "倒数", "烟花", "新山", "2027"},
			Content: `
<p>12 月 31 日打算在柔佛跨年？以下是我们查得到出处的倒数活动，以及尚未公布的资料。查证日期：<strong>2026 年 12 月 26 日</strong>。</p>

<figure class="blog-figure"><img src="` + img + `" alt="柔佛 Iskandar Puteri 的 Puteri Harbour 码头傍晚停泊的船只" loading="lazy" width="1200" height="675"><figcaption>Iskandar Puteri 的 Puteri Harbour 码头（资料照片，2020 年）。摄影：` + cr + `。</figcaption></figure>

<h2>Sunway Big Box Retail Park（Iskandar Puteri）</h2>
<ul>
  <li>Sunway 活动页：<strong>"The Next Chapter" 新年庆典</strong>，12 月 31 日<strong>下午 3 点至午夜 12 点</strong>，设倒数和烟花。</li>
  <li>SAYS（Sunway 赞助文章）列出的表演者包括 Yuna、MASDO、Aizat Amdan 和 FUGO。</li>
  <li>约 <strong>5 分钟烟花</strong>将从 Wisma Sunway Big Box 屋顶和 Sunway Puteri Hills 施放，未公布施放时间。</li>
  <li>官方页面上未见票价或免费入场说明。</li>
</ul>

<h2>LEGOLAND Malaysia：500 架无人机秀</h2>
<ul>
  <li>LEGOLAND 宣布首次大型 <strong>500 架无人机秀</strong>，约 15 分钟，以迎接 2027 年的倒数作结。</li>
  <li>无人机公司列出的时间是 12 月 31 日<strong>晚上 8 点 45 分</strong>，主办方可能更改。</li>
  <li>乐园自 12 月 25 日起开放至晚上 9 点，所以这是提早倒数，而不是午夜倒数。门票条件请向 LEGOLAND 确认。</li>
</ul>

<h2>R&amp;F Princess Cove（新山）</h2>
<p>据 Pamper.My，长堤旁的水岸区从傍晚起举行倒数音乐会，有现场演出、DJ、美食市集和<strong>午夜烟花</strong>，该文把所列活动介绍为免费活动。没有公布表演者和确切开始时间，我们只读到这一个来源。</p>

<h2>Sutera Mall（Skudai）</h2>
<p>商场列出 12 月 31 日的 <strong>"Sutera Together Musichella 2027"</strong>。CJ.MY 引述另一活动列表称，晚上 7 点至凌晨 1 点在 A 停车场举行，午夜放烟花；商场自己的页面上我们无法确认这些时间。</p>

<h2>回程提醒</h2>
<ul>
  <li>新加坡移民与关卡局预计 <strong>12 月 24 日至 1 月 4 日</strong>兀兰和大士关卡交通繁忙，过关请预留充足时间。</li>
  <li>Iskandar Puteri 和 Skudai 不在市中心，出发前先想好怎么回来，午夜后叫车可能很难。</li>
  <li>手机充饱电、约好集合点、护照妥善保管。</li>
</ul>

<h2>在新山住宿</h2>
<p>Pelangi Capsule Hostel 位于 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru。胶囊床位<strong>每晚 RM35</strong>；首次入住并在本站直接预订的客人，<strong>首晚 RM30</strong>。<strong>下午 2 点</strong>起办理入住，接受马币和新币。<a href="/book">直接预订</a>、<a href="/rooms">查看房型</a>或<a href="/contact">联络我们</a>。</p>

<h2>资料来源（2026 年 12 月 26 日查证）</h2>
` + src + `
<p><small>时间、阵容和烟花安排可能变动，请在当天向主办方确认。</small></p>
`,
		},
		{
			Slug:        ms,
			Title:       "Malam Tahun Baharu 2027 di Johor Bahru: Countdown, Bunga Api dan Pertunjukan Dron LEGOLAND",
			Excerpt:     "Tempat menyambut 2027 pada 31 Disember: Sunway Big Box, R&F Princess Cove, Sutera Mall dan pertunjukan 500 dron di LEGOLAND. Disemak 26 Disember 2026.",
			InLanguage:  "ms",
			AlternateEN: en,
			AlternateZH: zh,
			ImageAlt:    "Bot berlabuh di marina Puteri Harbour, Iskandar Puteri, pada waktu petang",
			Tags:        []string{"tahun-baharu", "countdown", "bunga-api", "johor-bahru", "2027"},
			Content: `
<p>Menyambut tahun baharu di Johor? Ini acara countdown 31 Disember yang kami dapat jejaki sumbernya, serta maklumat yang belum diumumkan. Disemak pada <strong>26 Disember 2026</strong>.</p>

<figure class="blog-figure"><img src="` + img + `" alt="Bot berlabuh di marina Puteri Harbour, Iskandar Puteri, pada waktu petang" loading="lazy" width="1200" height="675"><figcaption>Marina Puteri Harbour, Iskandar Puteri (gambar fail, 2020). Foto: ` + cr + `.</figcaption></figure>

<h2>Sunway Big Box Retail Park, Iskandar Puteri</h2>
<ul>
  <li><strong>"The Next Chapter: A New Year Festival"</strong>, 31 Disember, <strong>3 petang hingga 12 tengah malam</strong>, dengan countdown dan bunga api (laman acara Sunway).</li>
  <li>Artikel SAYS tajaan Sunway menyenaraikan Yuna, MASDO, Aizat Amdan dan FUGO antara penghibur.</li>
  <li><strong>Bunga api selama lima minit</strong> dari bumbung Wisma Sunway Big Box dan Sunway Puteri Hills. Masa pelancaran tidak dinyatakan.</li>
  <li>Harga masuk tidak dinyatakan di laman rasmi.</li>
</ul>

<h2>LEGOLAND Malaysia: 500 Dron</h2>
<p>LEGOLAND mengumumkan pertunjukan <strong>500 dron</strong> selama kira-kira 15 minit yang ditutup dengan countdown ke 2027. Syarikat dron menyenaraikan masa <strong>8.45 malam</strong>, tertakluk kepada perubahan. Taman tema dibuka hingga 9 malam mulai 25 Disember, jadi ini countdown awal, bukan tengah malam. Semak syarat tiket dengan LEGOLAND.</p>

<h2>R&amp;F Princess Cove</h2>
<p>Menurut Pamper.My, konsert countdown bermula "petang" di tepi air bersebelahan Tambak Johor, dengan persembahan langsung, DJ, bazar makanan dan <strong>bunga api tengah malam</strong>. Senarai itu disifatkan sebagai acara percuma. Penghibur dan masa tepat tidak dinyatakan.</p>

<h2>Sutera Mall, Skudai</h2>
<p>Pusat beli-belah ini menyenaraikan <strong>"Sutera Together Musichella 2027"</strong> pada 31 Disember. CJ.MY, memetik senarai acara lain, menyatakan 7 malam hingga 1 pagi di Car Park A dengan bunga api tengah malam. Masa tersebut belum dapat kami sahkan di laman pusat beli-belah itu.</p>

<h2>Rancang Perjalanan Pulang</h2>
<ul>
  <li>Pihak berkuasa pusat pemeriksaan Singapura menjangkakan <strong>trafik sesak di Woodlands dan Tuas dari 24 Disember hingga 4 Januari</strong>.</li>
  <li>Iskandar Puteri dan Skudai di luar pusat bandar. Tentukan cara pulang awal-awal; e-hailing mungkin sibuk selepas tengah malam.</li>
  <li>Cas telefon, tetapkan tempat berkumpul dan simpan pasport dengan selamat.</li>
</ul>

<h2>Penginapan di Johor Bahru</h2>
<p>Pelangi Capsule Hostel di 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru. Kapsul <strong>RM35 semalam</strong>, dan tetamu kali pertama yang menempah terus di laman web kami membayar <strong>RM30 untuk malam pertama</strong>. Daftar masuk mulai <strong>2:00 petang</strong>. Bayaran dalam MYR atau SGD. <a href="/book">Tempah terus</a>, lihat <a href="/rooms">bilik kami</a> atau <a href="/contact">hubungi kami</a>.</p>

<h2>Sumber (disemak 26 Disember 2026)</h2>
` + src + `
<p><small>Masa, barisan artis dan bunga api boleh berubah. Sahkan dengan penganjur pada hari acara.</small></p>
`,
		},
	}
	for i := range posts {
		p := &posts[i]
		p.Date, p.LastModified = "2026-12-26", "2026-12-26"
		p.Category, p.Author, p.ReadTime = "Events", "Pelangi Capsule Hostel", "3 min read"
		p.FeaturedImage = img
		p.ReadingTimeMinutes = _blogComputeReadingTime(p.Content)
	}
	BlogPosts = append(BlogPosts, posts...)
}
