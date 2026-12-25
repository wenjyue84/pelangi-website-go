package data

// Daily blog 2026-12-25: KTMB adds 12 Chinese New Year 2027 train services, on sale 29 December.
// Sources fetched 2026-12-25: Malay Mail (Bernama) 24 December 2026, and MissLobang 23 November 2026
// (JB to Penang change from 1 January 2027, secondary, citing Bernama 29 October).
// The NST article returned no body and KTMB's own statement was not read.
// Not stated in the sources: fares, departure times or per-route dates for the extra services.
func init() {
	const (
		en  = "ktmb-extra-cny-2027-trains-jb-sentral-ipoh-tickets-29-december"
		zh  = "ktmb-nongli-xinnian-2027-jiaban-huoche-jb-sentral-yibao-kaishou"
		ms  = "ktmb-tambah-tren-tahun-baharu-cina-2027-jb-sentral-ipoh-tiket-29-disember"
		img = "/images/blog/ktm-ets-kempas-baru-cny-2027-extra-trains-cover.webp"
		mm  = `<a href="https://www.malaymail.com/news/malaysia/2026/12/24/heading-home-for-chinese-new-year-ktmb-adds-12-train-services-tickets-go-on-sale-dec-29/248390" target="_blank" rel="noopener">Malay Mail (Bernama), 24 December 2026</a>`
		ml  = `<a href="https://www.misslobang.my/article/ktm-ets-jb-penang-change-at-kl-sentral-2027" target="_blank" rel="noopener">MissLobang, 23 November 2026</a>`
		kit = `<a href="https://online.ktmb.com.my/" target="_blank" rel="noopener">KTMB's KITS booking site</a>`
		cr  = `<a href="https://commons.wikimedia.org/wiki/File:Class_94_ETS_306_at_Kempas_Baru_KTM_Station_platform_(260705)_01.jpg" target="_blank" rel="noopener">*angys* / Wikimedia Commons</a> (<a href="https://creativecommons.org/licenses/by-sa/4.0/" target="_blank" rel="noopener">CC BY-SA 4.0</a>, cropped and resized)`
	)
	posts := []BlogPost{
		{
			Slug:        en,
			Title:       "KTMB Adds CNY 2027 Trains, Including JB Sentral–Ipoh: Tickets Open 29 December",
			Excerpt:     "KTMB will run 12 extra services from 2 to 14 February 2027, with a new JB Sentral–Ipoh route. Tickets go on sale at noon on 29 December. Checked 25 December 2026.",
			InLanguage:  "en",
			AlternateZH: zh,
			AlternateMS: ms,
			ImageAlt:    "A KTM ETS train at the Kempas Baru station platform in Johor Bahru",
			Tags:        []string{"ktm", "ets", "jb-sentral", "chinese-new-year", "train", "2027"},
			Content: `
<p>If you plan to travel by train to or from Johor Bahru over Chinese New Year, note this date: <strong>Tuesday, 29 December 2026, at noon</strong>. That is when tickets for KTMB's extra festive services go on sale.</p>

<figure class="blog-figure"><img src="` + img + `" alt="A KTM ETS train at the Kempas Baru station platform in Johor Bahru" loading="lazy" width="1200" height="675"><figcaption>A KTM ETS train at Kempas Baru station, Johor Bahru (file photo, July 2026). Photo: ` + cr + `.</figcaption></figure>

<h2>What KTMB Announced</h2>
<ul>
  <li><strong>12 additional train services</strong> from <strong>2 to 14 February 2027</strong>, covering ETS and EMUPlus.</li>
  <li>They include a <strong>new JB Sentral–Ipoh–JB Sentral route</strong>.</li>
  <li><strong>272,232 seats</strong> over the 13 days, which KTMB says is 43% more than in the same period of 2026.</li>
  <li>Tickets for the additional services open <strong>29 December at 12 noon</strong>.</li>
</ul>
<p>Chinese New Year falls on 6 and 7 February 2027, so the 13-day window covers the days before and after it. The report does not give fares, departure times or the dates each route runs, so check these when the tickets appear on ` + kit + ` or in the KITS Style app.</p>

<h2>Already Booking January or February?</h2>
<p>Regular ETS tickets for January and February 2027 have been on sale since 2 November, according to ` + ml + `. If your date is already open, you do not have to wait for the extra services.</p>

<h2>JB to Penang: One Change From 1 January</h2>
<p>MissLobang, citing a KTMB announcement reported by Bernama, says direct ETS between JB Sentral and Butterworth, and between JB Sentral and Padang Besar, ends on <strong>1 January 2027</strong>. You change trains at KL Sentral. When the article was written, this meant booking two separate tickets and no official answer on missed connections, so leave a generous gap at KL Sentral.</p>

<h2>Tips Before 29 December</h2>
<ul>
  <li>Create or check your KITS account before the sale opens.</li>
  <li>Keep the passport or IC details of everyone travelling at hand.</li>
  <li>Decide on a backup date and train in case your first choice sells out.</li>
  <li>Coming from Singapore? You board at JB Sentral after clearing immigration, so allow plenty of time for Causeway queues. See our <a href="/blog/cny-2027-jb-long-weekend-singapore-guide">Chinese New Year 2027 JB guide</a>.</li>
  <li>First time on this line? Read our <a href="/blog/ktm-ets-train-kuala-lumpur-johor-bahru-tourists">Kuala Lumpur to JB ETS guide</a>.</li>
</ul>

<h2>Staying in Johor Bahru</h2>
<p>Catching an early train, or arriving late? Pelangi Capsule Hostel is at 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru. A capsule is <strong>RM35 per night</strong>, and a first-time guest booking direct on our website pays <strong>RM30 for the first night</strong>. Check-in is from <strong>2:00 PM</strong>. Payment is in MYR or SGD. <a href="/book">Book direct</a>, see <a href="/rooms">our rooms</a> or <a href="/contact">contact us</a>.</p>

<h2>Sources (checked 25 December 2026)</h2>
<ul><li>` + mm + `</li><li>` + ml + `</li></ul>
<p><small>Train plans and ticket availability can change. Confirm on KTMB's own channels before you travel.</small></p>
`,
		},
		{
			Slug:        zh,
			Title:       "KTMB 农历新年加开列车，新增 JB Sentral–怡保线：12 月 29 日中午开售",
			Excerpt:     "KTMB 将于 2027 年 2 月 2 日至 14 日加开 12 趟列车，包括新的 JB Sentral–怡保路线。车票 12 月 29 日中午 12 时开售。查证日期：2026 年 12 月 25 日。",
			InLanguage:  "zh-CN",
			AlternateEN: en,
			AlternateMS: ms,
			ImageAlt:    "停靠在新山 Kempas Baru 车站的 KTM ETS 列车",
			Tags:        []string{"ktm", "ets", "新山", "农历新年", "火车"},
			Content: `
<p>打算农历新年搭火车进出新山的朋友，请记下这个时间：<strong>2026 年 12 月 29 日（星期二）中午 12 时</strong>，KTMB 加开列车的车票开售。</p>

<figure class="blog-figure"><img src="` + img + `" alt="停靠在新山 Kempas Baru 车站的 KTM ETS 列车" loading="lazy" width="1200" height="675"><figcaption>新山 Kempas Baru 车站的 KTM ETS 列车（资料照片，2026 年 7 月）。摄影：` + cr + `。</figcaption></figure>

<h2>KTMB 公布内容</h2>
<ul>
  <li><strong>2027 年 2 月 2 日至 14 日</strong>加开 <strong>12 趟列车服务</strong>，涵盖 ETS 和 EMUPlus。</li>
  <li>包括<strong>新的 JB Sentral–怡保–JB Sentral 路线</strong>。</li>
  <li>这 13 天共提供 <strong>272,232 个座位</strong>，比 2026 年同期多 43%。</li>
  <li>加开班次车票于 <strong>12 月 29 日中午 12 时</strong>开售。</li>
</ul>
<p>报道没有列出票价、开车时间或各路线的行驶日期，开售时请在 ` + kit + ` 或 KITS Style 应用上确认。</p>

<h2>1 月和 2 月的车票</h2>
<p>据 ` + ml + `，2027 年 1 月和 2 月的常规 ETS 车票已在 11 月 2 日开售。如果你的日期已开放，不必等加开班次。</p>

<h2>新山往槟城：1 月 1 日起须转车</h2>
<p>MissLobang 引述马新社报道的 KTMB 公告：JB Sentral 往返北海（Butterworth）及巴东勿刹（Padang Besar）的直达 ETS 从 <strong>2027 年 1 月 1 日</strong>起取消，须在 KL Sentral 转车。该文撰写时需分开订两张票，误点接驳如何处理也没有官方说明，转车时间请留宽一些。</p>

<h2>在新山住宿</h2>
<p>Pelangi Capsule Hostel 位于 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru。胶囊床位<strong>每晚 RM35</strong>；首次入住并在本站直接预订的客人，<strong>首晚 RM30</strong>。<strong>下午 2 点</strong>起办理入住，接受马币和新币。<a href="/book">直接预订</a>、<a href="/rooms">查看房型</a>或<a href="/contact">联络我们</a>。</p>

<h2>资料来源（2026 年 12 月 25 日查证）</h2>
<ul><li>` + mm + `</li><li>` + ml + `</li></ul>
<p><small>列车安排和票务可能变动，出发前请以 KTMB 官方渠道为准。</small></p>
`,
		},
		{
			Slug:        ms,
			Title:       "KTMB Tambah Tren Tahun Baharu Cina 2027, Termasuk JB Sentral–Ipoh: Tiket Dijual 29 Disember",
			Excerpt:     "KTMB menambah 12 perkhidmatan tren dari 2 hingga 14 Februari 2027, termasuk laluan baharu JB Sentral–Ipoh. Tiket dijual mulai 12 tengah hari, 29 Disember. Disemak 25 Disember 2026.",
			InLanguage:  "ms",
			AlternateEN: en,
			AlternateZH: zh,
			ImageAlt:    "Tren ETS KTM di platform stesen Kempas Baru, Johor Bahru",
			Tags:        []string{"ktm", "ets", "jb-sentral", "tahun-baharu-cina", "tren"},
			Content: `
<p>Merancang naik tren ke atau dari Johor Bahru sempena Tahun Baharu Cina? Catat masa ini: <strong>Selasa, 29 Disember 2026, jam 12 tengah hari</strong>, apabila tiket perkhidmatan tambahan KTMB mula dijual.</p>

<figure class="blog-figure"><img src="` + img + `" alt="Tren ETS KTM di platform stesen Kempas Baru, Johor Bahru" loading="lazy" width="1200" height="675"><figcaption>Tren ETS KTM di stesen Kempas Baru, Johor Bahru (gambar fail, Julai 2026). Foto: ` + cr + `.</figcaption></figure>

<h2>Apa yang Diumumkan</h2>
<ul>
  <li><strong>12 perkhidmatan tren tambahan</strong> dari <strong>2 hingga 14 Februari 2027</strong>, meliputi ETS dan EMUPlus.</li>
  <li>Termasuk <strong>laluan baharu JB Sentral–Ipoh–JB Sentral</strong>.</li>
  <li><strong>272,232 tempat duduk</strong> sepanjang 13 hari itu, 43% lebih banyak daripada tempoh sama pada 2026.</li>
  <li>Tiket perkhidmatan tambahan dijual mulai <strong>12 tengah hari, 29 Disember</strong>.</li>
</ul>
<p>Laporan tidak menyatakan tambang, waktu bertolak atau tarikh bagi setiap laluan. Semak di ` + kit + ` atau aplikasi KITS Style.</p>

<h2>Tiket Januari dan Februari</h2>
<p>Menurut ` + ml + `, tiket ETS biasa untuk Januari dan Februari 2027 telah dijual sejak 2 November.</p>

<h2>JB ke Pulau Pinang: Perlu Tukar Tren Mulai 1 Januari</h2>
<p>MissLobang, memetik pengumuman KTMB yang dilaporkan Bernama, menyatakan ETS terus antara JB Sentral dengan Butterworth dan Padang Besar tamat pada <strong>1 Januari 2027</strong>. Penumpang perlu bertukar di KL Sentral. Semasa artikel itu ditulis, dua tiket berasingan diperlukan, jadi beri masa yang cukup untuk pertukaran.</p>

<h2>Menginap di Johor Bahru</h2>
<p>Pelangi Capsule Hostel terletak di 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru. Kapsul berharga <strong>RM35 semalam</strong>, dan tetamu kali pertama yang menempah terus di laman web kami membayar <strong>RM30 untuk malam pertama</strong>. Daftar masuk dari <strong>2:00 petang</strong>. Bayaran dalam MYR atau SGD. <a href="/book">Tempah terus</a>, lihat <a href="/rooms">bilik kami</a> atau <a href="/contact">hubungi kami</a>.</p>

<h2>Sumber (disemak 25 Disember 2026)</h2>
<ul><li>` + mm + `</li><li>` + ml + `</li></ul>
<p><small>Jadual dan tiket boleh berubah. Sahkan dengan saluran rasmi KTMB sebelum bertolak.</small></p>
`,
		},
	}
	for i := range posts {
		p := &posts[i]
		p.Date, p.LastModified = "2026-12-25", "2026-12-25"
		p.Category, p.Author, p.ReadTime = "Travel Tips", "Pelangi Capsule Hostel", "3 min read"
		p.FeaturedImage = img
		p.ReadingTimeMinutes = _blogComputeReadingTime(p.Content)
	}
	BlogPosts = append(BlogPosts, posts...)
}
