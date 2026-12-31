package data

// Daily blog 2026-12-31: Thaipusam 2027 (Friday 22 January) for visitors to Johor Bahru.
// Sources fetched 2026-12-31: publicholidays.com.my (date, Johor holiday), 24local.com.my (same, cites
// the Prime Minister's Department schedule), malaysiaproperty1.com (Johor Saturday-Sunday weekend),
// The Star 2 Feb 2026 (Wadi Hana temple), The Star 5 Feb 2023 (old road closure), mytrip.my (temple
// address and etiquette, third party). Not published: 2027 JB procession route, times, road closures.
func init() {
	const (
		en   = "thaipusam-2027-johor-bahru-visitor-guide"
		zh   = "2027-nian-xinshan-dabaosenjie-youke-zhinan"
		ms   = "thaipusam-2027-johor-bahru-panduan-pelawat"
		img  = "/images/blog/thaipusam-2027-kavadi-procession-cover.webp"
		link = `" target="_blank" rel="noopener">`
		cr   = `<a href="https://commons.wikimedia.org/wiki/File:Thaipusam_2025_Devotees_and_Musicians_with_Decorated_Kavadis_on_Procession_Street_at_Batu_Caves_(250211).jpg` + link + `*angys* / Wikimedia Commons</a> (<a href="https://creativecommons.org/licenses/by-sa/4.0/` + link + `CC BY-SA 4.0</a>)`
		src  = `<ul>
  <li><a href="https://publicholidays.com.my/thaipusam/` + link + `PublicHolidays.com.my (independent site): Thaipusam 2027</a></li>
  <li><a href="https://www.24local.com.my/thaipusam-2027-malaysia/` + link + `24local, updated 23 December 2026: states with the 2027 holiday</a></li>
  <li><a href="https://malaysiaproperty1.com/johor-bahru-festivals-calendar/` + link + `Johor Bahru festivals calendar 2027 (independent site), checked 16 November 2026</a></li>
  <li><a href="https://www.thestar.com.my/news/nation/2026/02/02/thousands-throng-109-year-old-jb-temple` + link + `The Star, 2 February 2026: Thaipusam at the Wadi Hana temple</a></li>
  <li><a href="https://www.thestar.com.my/news/nation/2023/02/05/johor-baru-police-announce-road-closures-for-thaipusam` + link + `The Star, 5 February 2023: road closures that year</a></li>
  <li><a href="https://mytrip.my/arulmigu-thendayuthapani-temple-johor-bahru/` + link + `MyTrip.my (independent site): temple address and etiquette</a></li>
</ul>`
	)
	posts := []BlogPost{
		{
			Slug:        en,
			Title:       "Thaipusam 2027 in Johor Bahru: Date, Temple and Visitor Tips",
			Excerpt:     "Friday 22 January is a Johor public holiday. Where Johor Bahru marked Thaipusam in earlier years, how to watch respectfully, and what is not announced yet.",
			InLanguage:  "en",
			AlternateZH: zh,
			AlternateMS: ms,
			ImageAlt:    "Devotees, drummers and decorated kavadi in a Thaipusam procession at Batu Caves",
			Tags:        []string{"thaipusam", "johor bahru", "festival", "public holiday", "2027"},
			Content: `
<p><strong>Thaipusam 2027 is on Friday 22 January</strong>, and it is a public holiday in Johor. With the Saturday and Sunday after it, that makes a three-day weekend in Johor Bahru, 22 to 24 January. Checked on <strong>31 December 2026</strong>.</p>

<figure class="blog-figure"><img src="` + img + `" alt="Devotees, drummers and decorated kavadi in a Thaipusam procession at Batu Caves" loading="lazy" width="1200" height="675"><figcaption>Thaipusam at Batu Caves, Selangor, February 2025. This is not Johor Bahru. Photo: ` + cr + `, cropped and resized.</figcaption></figure>

<h2>Where Johor Bahru Marks It</h2>
<p>The <strong>Arulmigu Thendayuthapani Temple</strong> in Wadi Hana is a main local gathering point. The Star reported that thousands of devotees came in February 2026, including visitors from Kluang, Muar, Batu Pahat and Singapore. Devotees fulfil vows by carrying milk offerings and <em>kavadi</em>, and one man the paper spoke to had walked about 7km with milk.</p>
<p>An independent travel site lists the address as <strong>No. 16, Jalan Kuil, Wadi Hana, 80300 Johor Bahru</strong>. Opening hours on festival day may differ from normal days.</p>

<h2>Not Announced Yet</h2>
<p>We found no 2027 procession route, timetable or road closure notice for Johor Bahru. Police have closed city roads before: in 2023 this included part of Jalan Ungku Puan up to the Arulmigu Rajamariamman temple. That is an old notice, so do not plan around it. Check local news and police updates in the days before 22 January.</p>

<h2>Watching Respectfully</h2>
<ul>
  <li>Dress modestly and cover your shoulders.</li>
  <li>Do not bring meat or alcohol onto temple grounds, and do not smoke there.</li>
  <li>Keep your voice down inside, and do not enter the inner sanctum without permission.</li>
  <li>Give kavadi bearers and their helpers room. Ask before taking close-up photos.</li>
  <li>Expect crowds and limited parking near the temple. Allow extra time.</li>
</ul>

<h2>Coming From Singapore</h2>
<p>From 1 January 2027, Singapore passport holders also need the Malaysia Digital Arrival Card. See our <a href="/blog/singapore-passport-holders-mdac-from-1-january-2027-johor-causeway">MDAC guide for Singaporeans</a> before you cross. Two weeks after Thaipusam comes <a href="/blog/cny-2027-jb-long-weekend-singapore-guide">Chinese New Year</a>.</p>

<h2>Staying in Taman Pelangi</h2>
<p>Pelangi Capsule Hostel is at 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru. A capsule is <strong>RM35 per night</strong>, and a first-time guest booking direct on our website pays <strong>RM30 for the first night</strong>. Check-in is from <strong>2:00 PM</strong>. Payment is in MYR or SGD. <a href="/book">Book direct</a>, see <a href="/rooms">our rooms</a> or <a href="/contact">contact us</a>.</p>

<h2>Sources (checked 31 December 2026)</h2>
` + src + `
`,
		},
		{
			Slug:        zh,
			Title:       "2027 年新山大宝森节：日期、庙宇与游客须知",
			Excerpt:     "1 月 22 日星期五是柔佛公共假期。新山往年在哪里庆祝、如何礼貌观礼，以及哪些资料尚未公布。",
			InLanguage:  "zh-CN",
			AlternateEN: en,
			AlternateMS: ms,
			ImageAlt:    "黑风洞大宝森节游行中的信徒、鼓手与装饰华丽的 kavadi",
			Tags:        []string{"大宝森节", "新山", "节庆", "公共假期", "2027"},
			Content: `
<p><strong>2027 年大宝森节（Thaipusam）在 1 月 22 日星期五</strong>，是柔佛州公共假期。连同随后的周六和周日，新山有 1 月 22 至 24 日的三天连假。资料核对日期：<strong>2026 年 12 月 31 日</strong>。</p>

<figure class="blog-figure"><img src="` + img + `" alt="黑风洞大宝森节游行中的信徒、鼓手与装饰华丽的 kavadi" loading="lazy" width="1200" height="675"><figcaption>雪兰莪黑风洞的大宝森节，2025 年 2 月（并非新山）。摄影：` + cr + `，经裁剪及缩放。</figcaption></figure>

<h2>新山在哪里庆祝</h2>
<p>Wadi Hana 的 <strong>Arulmigu Thendayuthapani Temple</strong> 是本地主要聚集点之一。《星报》报道，2026 年 2 月有数千名信徒到场，包括来自居銮、麻坡、峇株巴辖和新加坡的访客。信徒以携带鲜奶供品和背负 <em>kavadi</em> 的方式还愿，受访的一名男子带着鲜奶步行了约 7 公里。</p>
<p>独立旅游网站列出的地址是 <strong>No. 16, Jalan Kuil, Wadi Hana, 80300 Johor Bahru</strong>。节庆当天的开放时间可能与平日不同。</p>

<h2>尚未公布的资料</h2>
<p>我们没有查到新山 2027 年的游行路线、时间表或封路通告。警方往年曾封闭市区道路：2023 年包括 Jalan Ungku Puan 通往 Arulmigu Rajamariamman 庙的一段。那是旧通告，请勿据此安排行程，1 月 22 日前几天请留意本地新闻和警方公告。</p>

<h2>礼貌观礼</h2>
<ul>
  <li>衣着端庄，遮盖肩膀。</li>
  <li>勿携带肉类或酒类进入庙宇范围，也不可在范围内吸烟。</li>
  <li>庙内保持安静，未经允许勿进入内殿。</li>
  <li>给背负 kavadi 的信徒和协助者让出空间，近距离拍照前先询问。</li>
  <li>庙宇附近预计人多、停车位有限，请预留时间。</li>
</ul>

<h2>从新加坡过来</h2>
<p>2027 年 1 月 1 日起，持新加坡护照者也须填写马来西亚数字入境卡。过关前请看<a href="/blog/singapore-passport-holders-mdac-from-1-january-2027-johor-causeway">新加坡人 MDAC 指南（英文）</a>。大宝森节两周后就是<a href="/blog/cny-2027-jb-long-weekend-singapore-guide">农历新年（英文指南）</a>。</p>

<h2>住在 Taman Pelangi</h2>
<p>Pelangi 胶囊旅舍位于 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru。胶囊床位<strong>每晚 RM35</strong>，首次通过官网直订的客人<strong>首晚 RM30</strong>。<strong>下午 2 点</strong>起入住，接受马币和新币。<a href="/book">官网直订</a>、<a href="/rooms">查看房型</a>或<a href="/contact">联系我们</a>。</p>

<h2>资料来源（2026 年 12 月 31 日核对）</h2>
` + src + `
`,
		},
		{
			Slug:        ms,
			Title:       "Thaipusam 2027 di Johor Bahru: Tarikh, Kuil dan Panduan Pelawat",
			Excerpt:     "Jumaat 22 Januari ialah cuti umum Johor. Tempat sambutan pada tahun lalu, cara menonton dengan hormat, dan maklumat yang belum diumumkan.",
			InLanguage:  "ms",
			AlternateEN: en,
			AlternateZH: zh,
			ImageAlt:    "Penganut, pemain gendang dan kavadi berhias dalam perarakan Thaipusam di Batu Caves",
			Tags:        []string{"thaipusam", "johor bahru", "perayaan", "cuti umum", "2027"},
			Content: `
<p><strong>Thaipusam 2027 jatuh pada Jumaat 22 Januari</strong> dan merupakan cuti umum di Johor. Bersama Sabtu dan Ahad selepasnya, Johor Bahru mendapat hujung minggu tiga hari, 22 hingga 24 Januari. Disemak pada <strong>31 Disember 2026</strong>.</p>

<figure class="blog-figure"><img src="` + img + `" alt="Penganut, pemain gendang dan kavadi berhias dalam perarakan Thaipusam di Batu Caves" loading="lazy" width="1200" height="675"><figcaption>Thaipusam di Batu Caves, Selangor, Februari 2025 (bukan Johor Bahru). Foto: ` + cr + `, dipotong dan diubah saiz.</figcaption></figure>

<h2>Tempat Sambutan di Johor Bahru</h2>
<p><strong>Kuil Arulmigu Thendayuthapani</strong> di Wadi Hana ialah antara tumpuan utama. The Star melaporkan ribuan penganut hadir pada Februari 2026, termasuk dari Kluang, Muar, Batu Pahat dan Singapura. Penganut menunaikan nazar dengan membawa persembahan susu dan <em>kavadi</em>; seorang lelaki yang ditemu bual berjalan kira-kira 7km membawa susu.</p>
<p>Laman pelancongan bebas menyenaraikan alamatnya sebagai <strong>No. 16, Jalan Kuil, Wadi Hana, 80300 Johor Bahru</strong>. Waktu buka pada hari perayaan mungkin berbeza daripada hari biasa.</p>

<h2>Belum Diumumkan</h2>
<p>Kami tidak menemui laluan perarakan, jadual atau notis penutupan jalan 2027 untuk Johor Bahru. Polis pernah menutup jalan di pusat bandar: pada 2023 termasuk sebahagian Jalan Ungku Puan ke Kuil Arulmigu Rajamariamman. Itu notis lama, jadi jangan rancang berdasarkannya. Semak berita tempatan dan makluman polis beberapa hari sebelum 22 Januari.</p>

<h2>Menonton dengan Hormat</h2>
<ul>
  <li>Berpakaian sopan dan tutup bahu.</li>
  <li>Jangan bawa daging atau alkohol ke kawasan kuil, dan jangan merokok di situ.</li>
  <li>Kekalkan suara perlahan, dan jangan masuk ruang suci dalaman tanpa kebenaran.</li>
  <li>Beri ruang kepada pembawa kavadi. Minta izin sebelum mengambil gambar dekat.</li>
  <li>Jangka orang ramai dan tempat letak kereta terhad berhampiran kuil.</li>
</ul>

<h2>Datang dari Singapura</h2>
<p>Mulai 1 Januari 2027, pemegang pasport Singapura juga perlu mengisi Malaysia Digital Arrival Card. Baca <a href="/blog/singapore-passport-holders-mdac-from-1-january-2027-johor-causeway">panduan MDAC (bahasa Inggeris)</a> sebelum menyeberang. Dua minggu selepas Thaipusam ialah <a href="/blog/cny-2027-jb-long-weekend-singapore-guide">Tahun Baru Cina (panduan bahasa Inggeris)</a>.</p>

<h2>Menginap di Taman Pelangi</h2>
<p>Pelangi Capsule Hostel terletak di 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru. Kapsul <strong>RM35 semalam</strong>; tetamu kali pertama yang menempah terus di laman web kami membayar <strong>RM30 untuk malam pertama</strong>. Daftar masuk dari <strong>2:00 petang</strong>. Bayaran dalam MYR atau SGD. <a href="/book">Tempah terus</a>, lihat <a href="/rooms">bilik kami</a> atau <a href="/contact">hubungi kami</a>.</p>

<h2>Sumber (disemak 31 Disember 2026)</h2>
` + src + `
`,
		},
	}
	for i := range posts {
		p := &posts[i]
		p.Date, p.LastModified = "2026-12-31", "2026-12-31"
		p.Category, p.Author, p.ReadTime = "Travel Tips", "Pelangi Capsule Hostel", "3 min read"
		p.FeaturedImage = img
		p.ReadingTimeMinutes = _blogComputeReadingTime(p.Content)
	}
	BlogPosts = append(BlogPosts, posts...)
}
