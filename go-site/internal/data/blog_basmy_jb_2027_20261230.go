package data

// Daily blog 2026-12-30: the new BAS.MY Johor Bahru bus contract that starts on 1 January 2027.
// Sources fetched 2026-12-30: Bernama (21 Nov, MOT/APAD statement), The Edge (23 Nov), The Star (8 Dec,
// ministry reply), The Star business (25 Nov, analyst view), CJ.MY, Land Transport Guru (unofficial:
// routes and payment methods). Not stated in the sources: dates for each phase, adult cash fares.
func init() {
	const (
		en   = "bas-my-johor-bahru-bus-2027-what-visitors-should-know"
		zh   = "xinshan-bas-my-bashi-2027-xin-heyue-youke-xuzhi"
		ms   = "bas-my-johor-bahru-2027-apa-pelawat-perlu-tahu"
		img  = "/images/blog/bas-my-johor-bahru-2027-bus-cover.webp"
		link = `" target="_blank" rel="noopener">`
		cr   = `<a href="https://commons.wikimedia.org/wiki/File:Causeway_Link_MyBAS_T14_(JVT_1254)_(240630).jpg` + link + `*angys* / Wikimedia Commons</a> (<a href="https://creativecommons.org/licenses/by-sa/4.0/` + link + `CC BY-SA 4.0</a>)`
		src  = `<ul>
  <li><a href="https://bernama.com/en/news.php?id=2637594` + link + `Bernama, 21 November 2026: Transport Ministry statement on the new contract</a></li>
  <li><a href="https://theedgemalaysia.com/node/826800` + link + `The Edge Malaysia, 23 November 2026: contract award</a></li>
  <li><a href="https://thestar.com.my/news/nation/2026/12/08/traffic-dispersal-public-transport-systems-in-jb-to-be-rolled-out-before-rts-link-starts-says-transport-ministry` + link + `The Star, 8 December 2026: Transport Ministry reply on JB public transport</a></li>
  <li><a href="https://www.thestar.com.my/business/business-news/2026/11/25/hi-mobilitys-johor-bus-deal-lifts-earnings-outlook` + link + `The Star, 25 November 2026: analyst view on the rollout</a></li>
  <li><a href="https://cj.my/163967/bas-my-johor-bahru-grows-to-235-buses-under-a-rm665m-contract` + link + `CJ.MY: BAS.MY Johor Bahru grows to 235 buses</a></li>
  <li><a href="https://landtransportguru.net/basmy-johor-bahru/` + link + `Land Transport Guru (independent site): routes and payment methods</a></li>
</ul>`
	)
	posts := []BlogPost{
		{
			Slug:        en,
			Title:       "Johor Bahru's BAS.MY Buses in 2027: What Changes for Visitors",
			Excerpt:     "A new five-year contract starts on 1 January, with more buses promised in phases. What that means if you are getting around JB without a car.",
			InLanguage:  "en",
			AlternateZH: zh,
			AlternateMS: ms,
			ImageAlt:    "An electric myBAS bus to JB Sentral waiting at a stop in Johor Bahru",
			Tags:        []string{"johor bahru", "bus", "public transport", "bas.my", "2027"},
			Content: `
<p>Johor Bahru's BAS.MY stage bus service starts a new five-year contract on <strong>1 January 2027</strong>. It promises more buses and shorter waits, but <strong>in phases</strong>, so do not expect a different network on New Year's Day. Checked on <strong>30 December 2026</strong>.</p>

<figure class="blog-figure"><img src="` + img + `" alt="An electric myBAS bus to JB Sentral waiting at a stop in Johor Bahru" loading="lazy" width="1200" height="675"><figcaption>A myBAS electric bus in Johor, June 2024, under the earlier branding (file photo). Photo: ` + cr + `, cropped and resized.</figcaption></figure>

<h2>What the New Contract Promises</h2>
<ul>
  <li><strong>Operator:</strong> Handal Indah (Causeway Link), 1 January 2027 to 31 December 2031, worth about RM665 million.</li>
  <li><strong>Buses:</strong> from 162 to 235, added in phases. Electric buses from 8 to 102.</li>
  <li><strong>Waiting time:</strong> major routes from every 20 to 30 minutes down to every 15 to 20 minutes.</li>
  <li><strong>Capacity:</strong> up 24%.</li>
  <li><strong>Routes:</strong> the November statement says 21 routes become 23. A ministry reply reported on 8 December says 24.</li>
</ul>

<h2>When Will You Notice?</h2>
<p>We found no date for each phase. The Transport Ministry's reply, reported by The Star, speaks of 235 buses before the RTS Link opens in early 2027. Analysts at CIMB, quoted separately, expect the extra buses over the first three years of the contract. Plan your first trips of 2027 as you would now.</p>

<h2>Also Coming With the RTS Link</h2>
<p>An RTS shuttle and an on-demand feeder service are still being planned and are expected to start when the RTS Link does, currently expected in February 2027.</p>

<h2>Fares: the RM30 Pass Is for Malaysians Only</h2>
<p>The 30-day unlimited pass costs <strong>RM30</strong> and is for Malaysian citizens. Students, senior citizens and people with disabilities travel free with the BAS.MY Concession Card. Foreign visitors should expect to pay per ride. We did not find an official fare table.</p>
<p>Land Transport Guru, an independent site, lists cash, the ManjaLink card, Visa, Mastercard and DuitNow QR as payment methods. Carry some small ringgit notes and coins as a backup.</p>

<h2>Routes a Visitor May Use</h2>
<p>These are current routes as listed by Land Transport Guru, not an official timetable:</p>
<ul>
  <li><strong>J21:</strong> JB Sentral to Permas Jaya via Stulang and Taman Pelangi.</li>
  <li><strong>J15:</strong> JB Sentral to Mid Valley Southkey.</li>
  <li><strong>J100:</strong> loop between JB Sentral and KSL City.</li>
  <li><strong>J34:</strong> JB Sentral to Sutera Mall.</li>
  <li><strong>J10:</strong> JB Sentral to Kota Tinggi.</li>
  <li><strong>J13:</strong> JB Sentral to Larkin Sentral.</li>
</ul>
<p>Route changes were previewed in October but had no official alignments or dates. Check the BAS.MY app and the bus front before you board.</p>

<h2>Staying in Taman Pelangi</h2>
<p>Pelangi Capsule Hostel is at 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru. A capsule is <strong>RM35 per night</strong>, and a first-time guest booking direct on our website pays <strong>RM30 for the first night</strong>. Check-in is from <strong>2:00 PM</strong>. Payment is in MYR or SGD. <a href="/book">Book direct</a>, see <a href="/rooms">our rooms</a> or <a href="/contact">contact us</a>.</p>

<h2>Sources (checked 30 December 2026)</h2>
` + src + `
`,
		},
		{
			Slug:        zh,
			Title:       "2027 年新山 BAS.MY 巴士新合约：游客要知道什么",
			Excerpt:     "新的五年合约 1 月 1 日开始，承诺分阶段增加巴士。不开车游新山，这对您有什么影响。",
			InLanguage:  "zh-CN",
			AlternateEN: en,
			AlternateMS: ms,
			ImageAlt:    "一辆开往 JB Sentral 的 myBAS 电动巴士在新山车站候车",
			Tags:        []string{"新山", "巴士", "公共交通", "BAS.MY", "2027"},
			Content: `
<p>新山 BAS.MY 路线巴士的新五年合约于 <strong>2027 年 1 月 1 日</strong>开始，承诺增加班车、缩短候车时间，但属于<strong>分阶段</strong>落实，元旦当天不会立刻焕然一新。资料核对日期：<strong>2026 年 12 月 30 日</strong>。</p>

<figure class="blog-figure"><img src="` + img + `" alt="一辆开往 JB Sentral 的 myBAS 电动巴士在新山车站候车" loading="lazy" width="1200" height="675"><figcaption>柔佛的 myBAS 电动巴士（旧品牌），2024 年 6 月（资料照片）。摄影：` + cr + `，经裁剪及缩放。</figcaption></figure>

<h2>新合约承诺了什么</h2>
<ul>
  <li><strong>营运商：</strong>Handal Indah（Causeway Link），2027 年 1 月 1 日至 2031 年 12 月 31 日，合约值约 RM6.65 亿。</li>
  <li><strong>巴士数量：</strong>由 162 辆分阶段增至 235 辆；电动巴士由 8 辆增至 102 辆。</li>
  <li><strong>班次：</strong>主要路线由每 20 至 30 分钟缩短至每 15 至 20 分钟。</li>
  <li><strong>载客量：</strong>提高 24%。</li>
  <li><strong>路线：</strong>11 月的声明称由 21 条增至 23 条；12 月 8 日报道的部长书面回复则称 24 条。</li>
</ul>

<h2>什么时候感受得到？</h2>
<p>我们没有查到各阶段的日期。据《星报》报道，交通部回复称 235 辆巴士将在 2027 年初 RTS 通车前到位；另有 CIMB 分析员预期增车会在合约首三年内分批进行。2027 年初出行请照现在的方式安排。</p>

<h2>配合 RTS 的新服务</h2>
<p>RTS 接驳巴士和按需接驳服务仍在规划中，预计与 RTS 同步启用（目前预计 2027 年 2 月）。</p>

<h2>车资：RM30 月票只限马来西亚公民</h2>
<p>30 天无限搭乘票价 <strong>RM30</strong>，只限马来西亚公民。学生、乐龄人士和残障人士凭 BAS.MY 优惠卡免费。外国游客应预期按趟付费；我们没有查到官方车资表。</p>
<p>独立网站 Land Transport Guru 列出的付款方式包括现金、ManjaLink 卡、Visa、Mastercard 和 DuitNow QR。建议备些零钱。</p>

<h2>游客可能用到的路线</h2>
<p>以下是 Land Transport Guru 列出的现有路线，并非官方时刻表：</p>
<ul>
  <li><strong>J21：</strong>JB Sentral 经 Stulang、Taman Pelangi 往 Permas Jaya。</li>
  <li><strong>J15：</strong>JB Sentral 往 Mid Valley Southkey。</li>
  <li><strong>J100：</strong>JB Sentral 与 KSL City 之间的环线。</li>
  <li><strong>J34：</strong>JB Sentral 往 Sutera Mall。</li>
  <li><strong>J10：</strong>JB Sentral 往哥打丁宜。</li>
  <li><strong>J13：</strong>JB Sentral 往 Larkin Sentral。</li>
</ul>
<p>10 月曾预告路线调整，但尚无官方走线和日期。上车前请查看 BAS.MY 应用和车头路线号。</p>

<h2>住在 Taman Pelangi</h2>
<p>Pelangi 胶囊旅舍位于 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru。胶囊床位<strong>每晚 RM35</strong>，首次通过官网直订的客人<strong>首晚 RM30</strong>。<strong>下午 2 点</strong>起入住，接受马币和新币。<a href="/book">官网直订</a>、<a href="/rooms">查看房型</a>或<a href="/contact">联系我们</a>。</p>

<h2>资料来源（2026 年 12 月 30 日核对）</h2>
` + src + `
`,
		},
		{
			Slug:        ms,
			Title:       "BAS.MY Johor Bahru 2027: Apa Berubah untuk Pelawat",
			Excerpt:     "Kontrak lima tahun baharu bermula 1 Januari dengan tambahan bas secara berperingkat. Apa maksudnya jika anda bergerak di JB tanpa kereta.",
			InLanguage:  "ms",
			AlternateEN: en,
			AlternateZH: zh,
			ImageAlt:    "Bas elektrik myBAS ke JB Sentral menunggu di perhentian di Johor Bahru",
			Tags:        []string{"johor bahru", "bas", "pengangkutan awam", "bas.my", "2027"},
			Content: `
<p>Perkhidmatan bas BAS.MY Johor Bahru memulakan kontrak lima tahun baharu pada <strong>1 Januari 2027</strong>. Lebih banyak bas dan masa menunggu lebih singkat dijanjikan, tetapi <strong>secara berperingkat</strong>, jadi jangan jangka perubahan besar pada Hari Tahun Baharu. Disemak pada <strong>30 Disember 2026</strong>.</p>

<figure class="blog-figure"><img src="` + img + `" alt="Bas elektrik myBAS ke JB Sentral menunggu di perhentian di Johor Bahru" loading="lazy" width="1200" height="675"><figcaption>Bas elektrik myBAS di Johor, Jun 2024, dengan jenama lama (gambar fail). Foto: ` + cr + `, dipotong dan diubah saiz.</figcaption></figure>

<h2>Janji Kontrak Baharu</h2>
<ul>
  <li><strong>Pengendali:</strong> Handal Indah (Causeway Link), 1 Januari 2027 hingga 31 Disember 2031, bernilai kira-kira RM665 juta.</li>
  <li><strong>Bas:</strong> daripada 162 kepada 235 secara berperingkat; bas elektrik daripada 8 kepada 102.</li>
  <li><strong>Kekerapan:</strong> laluan utama daripada setiap 20 hingga 30 minit kepada 15 hingga 20 minit.</li>
  <li><strong>Kapasiti:</strong> naik 24%.</li>
  <li><strong>Laluan:</strong> kenyataan November menyebut 21 menjadi 23; jawapan kementerian yang dilaporkan pada 8 Disember menyebut 24.</li>
</ul>

<h2>Bila Kesannya Terasa?</h2>
<p>Kami tidak menemui tarikh bagi setiap fasa. Menurut The Star, Kementerian Pengangkutan menyebut 235 bas sebelum RTS Link beroperasi awal 2027. Penganalisis CIMB pula menjangkakan tambahan bas dalam tempoh tiga tahun pertama kontrak. Rancang perjalanan awal 2027 seperti biasa.</p>

<h2>Bersama RTS Link</h2>
<p>Bas ulang-alik RTS dan perkhidmatan pengantara atas permintaan masih dirancang dan dijangka bermula serentak dengan RTS Link, yang kini dijangka pada Februari 2027.</p>

<h2>Tambang: Pas RM30 untuk Rakyat Malaysia Sahaja</h2>
<p>Pas 30 hari tanpa had berharga <strong>RM30</strong> untuk warganegara Malaysia. Pelajar, warga emas dan OKU naik percuma dengan Kad Konsesi BAS.MY. Pelawat asing perlu membayar setiap perjalanan; kami tidak menemui jadual tambang rasmi.</p>
<p>Land Transport Guru, laman bebas, menyenaraikan tunai, kad ManjaLink, Visa, Mastercard dan DuitNow QR. Bawa wang kecil sebagai sandaran.</p>

<h2>Laluan Berguna untuk Pelawat</h2>
<p>Laluan semasa menurut Land Transport Guru, bukan jadual rasmi:</p>
<ul>
  <li><strong>J21:</strong> JB Sentral ke Permas Jaya melalui Stulang dan Taman Pelangi.</li>
  <li><strong>J15:</strong> JB Sentral ke Mid Valley Southkey.</li>
  <li><strong>J100:</strong> gelung JB Sentral dan KSL City.</li>
  <li><strong>J34:</strong> JB Sentral ke Sutera Mall.</li>
  <li><strong>J10:</strong> JB Sentral ke Kota Tinggi.</li>
  <li><strong>J13:</strong> JB Sentral ke Larkin Sentral.</li>
</ul>
<p>Perubahan laluan telah dipratonton pada Oktober tetapi belum ada jajaran dan tarikh rasmi. Semak aplikasi BAS.MY dan nombor laluan pada bas sebelum naik.</p>

<h2>Menginap di Taman Pelangi</h2>
<p>Pelangi Capsule Hostel terletak di 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru. Kapsul <strong>RM35 semalam</strong>; tetamu kali pertama yang menempah terus di laman web kami membayar <strong>RM30 untuk malam pertama</strong>. Daftar masuk dari <strong>2:00 petang</strong>. Bayaran dalam MYR atau SGD. <a href="/book">Tempah terus</a>, lihat <a href="/rooms">bilik kami</a> atau <a href="/contact">hubungi kami</a>.</p>

<h2>Sumber (disemak 30 Disember 2026)</h2>
` + src + `
`,
		},
	}
	for i := range posts {
		p := &posts[i]
		p.Date, p.LastModified = "2026-12-30", "2026-12-30"
		p.Category, p.Author, p.ReadTime = "Travel Tips", "Pelangi Capsule Hostel", "4 min read"
		p.FeaturedImage = img
		p.ReadingTimeMinutes = _blogComputeReadingTime(p.Content)
	}
	BlogPosts = append(BlogPosts, posts...)
}
