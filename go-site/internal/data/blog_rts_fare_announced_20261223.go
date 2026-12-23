package data

// Daily blog 2026-12-23: RTS Link standard fares announced by RTS Operations on 22 December 2026.
// Sources fetched 2026-12-23: mothership.sg/2026/12/rts-link-train-ride-fares/ and
// thestar.com.my/news/nation/2026/12/22/rts-fares-set-at-rm9-from-jb-s9-from-woodlands-north (both read).
// Operator's own release not read. Exact opening date, concession fares and frequency not stated by either page.
func init() {
	const (
		en    = "rts-link-fare-rm9-from-jb-s9-from-singapore-announced-december-2026"
		zh    = "xinshan-rts-jieyun-piaojia-rm9-s9-gongbu"
		ms    = "tambang-rts-link-rm9-dari-jb-s9-dari-singapura"
		img   = "/images/blog/rts-link-fare-rm9-s9-announced-cover.webp"
		star  = `<a href="https://www.thestar.com.my/news/nation/2026/12/22/rts-fares-set-at-rm9-from-jb-s9-from-woodlands-north" target="_blank" rel="noopener">The Star, 22 December 2026</a>`
		mship = `<a href="https://mothership.sg/2026/12/rts-link-train-ride-fares/" target="_blank" rel="noopener">Mothership, 22 December 2026</a>`
	)
	posts := []BlogPost{
		{
			Slug:        en,
			Title:       "RTS Link Fare Announced: RM9 From JB, S$9 From Singapore",
			Excerpt:     "The RTS Link operator has set the one-way standard fare at RM9 from Johor Bahru and S$9 from Singapore. Hours, ticket options and what is still not announced. Checked 23 December 2026.",
			InLanguage:  "en",
			AlternateZH: zh,
			AlternateMS: ms,
			ImageAlt:    "Card reading RTS Link fare announced, RM9 from JB and S$9 from Singapore",
			Tags:        []string{"rts-link", "fares", "bukit-chagar", "johor-bahru", "singapore-to-jb"},
			Content: `
<h2>The Fare</h2>
<p>RTS Operations, the company that will run the Johor Bahru–Singapore RTS Link, announced the standard one-way fare on <strong>22 December 2026</strong>:</p>
<ul>
  <li><strong>RM9</strong> from Johor Bahru (Bukit Chagar) to Singapore (Woodlands North)</li>
  <li><strong>S$9</strong> from Singapore (Woodlands North) to Johor Bahru (Bukit Chagar)</li>
</ul>
<p>You pay in the currency of the country you leave from. So a return trip that starts in JB costs RM9 going and S$9 coming back.</p>

<figure class="blog-figure"><img src="` + img + `" alt="Card reading RTS Link fare announced, RM9 from JB and S$9 from Singapore" loading="lazy" width="1200" height="630"><figcaption>RTS Link standard one-way fare, announced 22 December 2026.</figcaption></figure>

<h2>Hours and Journey Time</h2>
<ul>
  <li>Daily, <strong>6am to midnight</strong>.</li>
  <li>The ride takes about <strong>five minutes</strong>. That is train time only, so allow extra for immigration and waiting.</li>
</ul>

<h2>How to Pay</h2>
<p>No advance booking or seat reservation is needed. The reports list three options:</p>
<ul>
  <li>Tap-and-go at the automated fare gates</li>
  <li>Digital tickets on the RTS Link app or website</li>
  <li>Physical tickets from vending machines. Bukit Chagar machines take ringgit notes and coins; Woodlands North machines take Singapore dollar notes and coins.</li>
</ul>

<h2>Not Yet Announced</h2>
<p>The Star says service is expected to begin in February, while Mothership says the start date has not been announced. Neither report we read mentions concession fares, promotions or train frequency. Do not book a trip around an exact opening day yet.</p>
<p>This replaces the earlier S$5 to S$7 estimates we reported in <a href="/blog/rts-link-fares-january-2027-bukit-chagar-shuttle-what-we-know">our November post</a>. For the clearance setup, see <a href="/blog/rts-link-woodlands-north-one-stop-immigration-what-travellers-need-to-know">one-stop immigration at Woodlands North</a>.</p>

<h2>Staying in Johor Bahru</h2>
<p>A capsule at Pelangi Capsule Hostel is <strong>RM35 per night</strong>, and a first-time guest booking direct on our website pays <strong>RM30 for the first night</strong>. Check-in is from <strong>2:00 PM</strong>. Payment is in MYR or SGD. <a href="/book">Book direct</a>, see <a href="/rooms">our rooms</a>, or <a href="/contact">contact us</a>.</p>

<h2>Sources (checked 23 December 2026)</h2>
<ul><li>` + star + `</li><li>` + mship + `</li></ul>
<p><small>We have not read the operator's own release. Confirm fares and dates with official sources before you travel.</small></p>
`,
		},
		{
			Slug:        zh,
			Title:       "新山－新加坡 RTS 捷运票价公布：新山出发 RM9，新加坡出发 S$9",
			Excerpt:     "RTS Link 营运公司公布单程标准票价：新山出发 RM9，新加坡出发 S$9。营运时间、购票方式，以及尚未公布的事项。查证日期：2026 年 12 月 23 日。",
			InLanguage:  "zh-CN",
			AlternateEN: en,
			AlternateMS: ms,
			ImageAlt:    "RTS 捷运票价公布卡片：新山出发 RM9，新加坡出发 S$9",
			Tags:        []string{"rts-link", "票价", "新山", "新加坡", "关卡"},
			Content: `
<h2>票价</h2>
<p>营运公司 RTS Operations 在 <strong>2026 年 12 月 22 日</strong>公布单程标准票价：</p>
<ul>
  <li>新山（Bukit Chagar）到新加坡（Woodlands North）：<strong>RM9</strong></li>
  <li>新加坡（Woodlands North）到新山（Bukit Chagar）：<strong>S$9</strong></li>
</ul>
<p>票价以出发国的货币收取。从新山往返一趟，去程 RM9，回程 S$9。</p>

<figure class="blog-figure"><img src="` + img + `" alt="RTS 捷运票价公布卡片：新山出发 RM9，新加坡出发 S$9" loading="lazy" width="1200" height="630"><figcaption>RTS Link 单程标准票价（2026 年 12 月 22 日公布）。</figcaption></figure>

<h2>营运时间与车程</h2>
<ul>
  <li>每天<strong>早上 6 点至午夜 12 点</strong>。</li>
  <li>车程约 <strong>5 分钟</strong>，不包括过关和候车时间。</li>
</ul>

<h2>购票方式</h2>
<p>不需要预订或划位，有三种方式：</p>
<ul>
  <li>在自动闸门直接感应付款进站</li>
  <li>通过 RTS Link 手机应用或网站购买电子票</li>
  <li>在售票机购买实体票：Bukit Chagar 站收马币纸钞和硬币，Woodlands North 站收新币纸钞和硬币。</li>
</ul>

<h2>尚未公布</h2>
<p>The Star 报道预计 2 月开始营运，Mothership 则说启用日期还没公布。我们读到的两篇报道都没有提到优惠票、促销或班次频率。现在还不要按某一天通车来订行程。</p>

<h2>在新山住宿</h2>
<p>Pelangi Capsule Hostel 胶囊床位<strong>每晚 RM35</strong>；首次入住并在本站直接预订的客人，<strong>首晚 RM30</strong>。<strong>下午 2 点</strong>起办理入住，接受马币和新币。<a href="/book">直接预订</a>、<a href="/rooms">查看房型</a>或<a href="/contact">联系我们</a>。</p>

<h2>资料来源（2026 年 12 月 23 日查证）</h2>
<ul><li>` + star + `</li><li>` + mship + `</li></ul>
<p><small>我们未读到营运公司的原始公告。出发前请以官方资料为准。</small></p>
`,
		},
		{
			Slug:        ms,
			Title:       "Tambang RTS Link Diumumkan: RM9 dari JB, S$9 dari Singapura",
			Excerpt:     "Operator RTS Link menetapkan tambang standard sehala RM9 dari Johor Bahru dan S$9 dari Singapura. Waktu operasi, cara beli tiket dan perkara yang belum diumumkan. Disemak 23 Disember 2026.",
			InLanguage:  "ms",
			AlternateEN: en,
			AlternateZH: zh,
			ImageAlt:    "Kad bertulis tambang RTS Link diumumkan, RM9 dari JB dan S$9 dari Singapura",
			Tags:        []string{"rts-link", "tambang", "bukit-chagar", "johor-bahru", "singapura"},
			Content: `
<h2>Tambang</h2>
<p>RTS Operations, syarikat yang akan mengendalikan RTS Link, mengumumkan tambang standard sehala pada <strong>22 Disember 2026</strong>:</p>
<ul>
  <li><strong>RM9</strong> dari Johor Bahru (Bukit Chagar) ke Singapura (Woodlands North)</li>
  <li><strong>S$9</strong> dari Singapura (Woodlands North) ke Johor Bahru (Bukit Chagar)</li>
</ul>
<p>Tambang dikenakan dalam mata wang negara tempat anda bertolak. Perjalanan pergi balik yang bermula di JB berharga RM9 pergi dan S$9 balik.</p>

<figure class="blog-figure"><img src="` + img + `" alt="Kad bertulis tambang RTS Link diumumkan, RM9 dari JB dan S$9 dari Singapura" loading="lazy" width="1200" height="630"><figcaption>Tambang standard sehala RTS Link, diumumkan 22 Disember 2026.</figcaption></figure>

<h2>Waktu Operasi dan Tempoh Perjalanan</h2>
<ul>
  <li>Setiap hari, <strong>6 pagi hingga 12 tengah malam</strong>.</li>
  <li>Perjalanan kira-kira <strong>lima minit</strong>, tidak termasuk imigresen dan masa menunggu.</li>
</ul>

<h2>Cara Bayar</h2>
<p>Tidak perlu tempahan awal atau tempahan tempat duduk. Tiga pilihan:</p>
<ul>
  <li>Sentuh dan masuk di pintu tambang automatik</li>
  <li>Tiket digital melalui aplikasi atau laman web RTS Link</li>
  <li>Tiket fizikal dari mesin layan diri. Mesin di Bukit Chagar menerima wang kertas dan syiling ringgit; mesin di Woodlands North menerima wang kertas dan syiling dolar Singapura.</li>
</ul>

<h2>Belum Diumumkan</h2>
<p>The Star melaporkan operasi dijangka bermula pada Februari, manakala Mothership melaporkan tarikh mula belum diumumkan. Kedua-dua laporan yang kami baca tidak menyebut tambang konsesi, promosi atau kekerapan tren.</p>

<h2>Menginap di Johor Bahru</h2>
<p>Kapsul di Pelangi Capsule Hostel berharga <strong>RM35 semalam</strong>, dan tetamu kali pertama yang menempah terus di laman web kami membayar <strong>RM30 untuk malam pertama</strong>. Daftar masuk dari <strong>2:00 petang</strong>. Bayaran dalam MYR atau SGD. <a href="/book">Tempah terus</a>, lihat <a href="/rooms">bilik kami</a>, atau <a href="/contact">hubungi kami</a>.</p>

<h2>Sumber (disemak 23 Disember 2026)</h2>
<ul><li>` + star + `</li><li>` + mship + `</li></ul>
<p><small>Kami belum membaca kenyataan asal operator. Sahkan tambang dan tarikh dengan sumber rasmi sebelum bertolak.</small></p>
`,
		},
	}

	for i := range posts {
		p := &posts[i]
		p.Date, p.LastModified = "2026-12-23", "2026-12-23"
		p.Category, p.Author, p.ReadTime = "Travel Tips", "Pelangi Capsule Hostel", "3 min read"
		p.FeaturedImage = img
		p.ReadingTimeMinutes = _blogComputeReadingTime(p.Content)
	}
	BlogPosts = append(BlogPosts, posts...)
}
