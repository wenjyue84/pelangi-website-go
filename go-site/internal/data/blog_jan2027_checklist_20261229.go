package data

// Daily blog 2026-12-29: one checklist of the JB-Singapore changes dated 1 January 2027 (and 4 January).
// Sources fetched 2026-12-29: CJ.MY and Goody Feed (MDAC, Singaporeans), The Star (MDAC via MyNIISe,
// 16 December), VisasNews (Indian visa), Free Malaysia Today and Mothership (Singapore VEP/ERP), The Star
// (taxi fee, 25 June), The Star and Mothership (JPJ summonses, 11 December), The Vibes (digital clearance, July).
// Not stated in the sources: MyVISA fee, taxi fare effect, a launch date for digital clearance.
func init() {
	const (
		en   = "1-january-2027-changes-johor-singapore-travellers-checklist"
		zh   = "2027-nian-1-yue-1-ri-xinshan-xinjiapo-guoguan-xingui-qingdan"
		ms   = "perubahan-1-januari-2027-johor-singapura-senarai-semak"
		img  = "/images/blog/causeway-1-january-2027-changes-checklist-cover.webp"
		link = `" target="_blank" rel="noopener">`
		cr   = `<a href="https://commons.wikimedia.org/wiki/File:Johor-Singapore_Causeway_20240816_163357.jpg` + link + `ZKang123 / Wikimedia Commons</a> (<a href="https://creativecommons.org/licenses/by-sa/4.0/` + link + `CC BY-SA 4.0</a>)`
		src  = `<ul>
  <li><a href="https://cj.my/165182/singaporeans-must-file-the-malaysia-arrival-card-from-1-january` + link + `CJ.MY: Singaporeans must file the Malaysia arrival card from 1 January</a></li>
  <li><a href="https://goodyfeed.com/singapore-passport-holders-must-submit-malaysia-digital-arrival-card-from-1-january-2027/` + link + `Goody Feed, 24 December 2026</a></li>
  <li><a href="https://thestar.com.my/news/nation/2026/12/16/digital-arrival-card-submission-via-myniise-20-to-be-introduced-in-stage-from-jan-1` + link + `The Star, 16 December 2026: arrival card via MyNIISe</a></li>
  <li><a href="https://visasnews.com/en/malaysia-to-end-visa-free-entry-for-indian-travelers-on-january-1-2027/` + link + `VisasNews, 19 November 2026: Indian visa requirement</a></li>
  <li><a href="https://www.freemalaysiatoday.com/category/nation/2026/02/06/singapore-to-hike-vep-gvp-fees-for-foreign-vehicles-in-2027` + link + `Free Malaysia Today (Bernama), 6 February 2026: VEP and GVP fees</a></li>
  <li><a href="https://mothership.sg/2026/04/singapore-vep-hike-malaysians/` + link + `Mothership, 10 April 2026: Singapore VEP and ERP</a></li>
  <li><a href="https://www.thestar.com.my/aseanplus/aseanplus-news/2026/06/25/malaysian-cross-border-taxis-to-pay-s15-per-singapore-trip-from-2027-up-from-s2-a-month` + link + `The Star, 25 June 2026: cross-border taxi fee</a></li>
  <li><a href="https://thestar.com.my/news/nation/2026/12/11/jpj-to-bar-singapore-vehicles-with-unpaid-summonses-from-leaving-malaysia` + link + `The Star, 11 December 2026: JPJ summonses</a></li>
  <li><a href="https://mothership.sg/2026/12/malaysia-deny-exit/` + link + `Mothership, 11 December 2026: JPJ summonses</a></li>
  <li><a href="https://www.thevibes.com/index.php/articles/news/124689/malaysia-singapore-to-roll-out-digital-border-clearance-system-by-january-2027` + link + `The Vibes, 5 July 2026: digital border clearance</a></li>
</ul>`
	)
	posts := []BlogPost{
		{
			Slug:        en,
			Title:       "What Changes on 1 January 2027: A Johor–Singapore Traveller's Checklist",
			Excerpt:     "Arrival card for Singaporeans, visas for Indian nationals, a S$50 Singapore VEP, a S$15 taxi fee and JPJ summonses from 4 January: find the ones that apply to you.",
			InLanguage:  "en",
			AlternateZH: zh,
			AlternateMS: ms,
			ImageAlt:    "The Johor-Singapore Causeway full of traffic, seen from Johor Bahru looking towards Woodlands",
			Tags:        []string{"causeway", "immigration", "mdac", "vep", "2027"},
			Content: `
<p>Several rules for crossing between Johor and Singapore change at the start of 2027. Find your group below. Checked on <strong>29 December 2026</strong>.</p>

<figure class="blog-figure"><img src="` + img + `" alt="The Johor-Singapore Causeway full of traffic, seen from Johor Bahru looking towards Woodlands" loading="lazy" width="1200" height="675"><figcaption>The Causeway, August 2024 (file photo). Photo: ` + cr + `, cropped and resized.</figcaption></figure>

<h2>Quick Checklist</h2>
<ul>
  <li><strong>Singapore passport holder:</strong> file the Malaysia Digital Arrival Card (MDAC) before you enter.</li>
  <li><strong>Indian national:</strong> get a visa before you arrive.</li>
  <li><strong>Driving a Malaysian car into Singapore:</strong> budget for the new VEP fee.</li>
  <li><strong>Driving a Singapore car into Malaysia:</strong> clear any JPJ summonses before 4 January.</li>
</ul>

<h2>Singaporeans: Arrival Card Now Required</h2>
<p>From 1 January 2027, being a Singapore citizen no longer exempts you from the MDAC, including at the land checkpoints. File it <strong>within three days before you arrive</strong>. CJ.MY reports that it is free. Malaysians returning home do not need one. Our <a href="/blog/singapore-passport-holders-mdac-from-1-january-2027-johor-causeway">arrival card guide</a> has more.</p>

<h2>Other Foreign Visitors: Health Declaration Added</h2>
<p>The Star reports that from 1 January, non-Malaysians who need the MDAC can submit it through the MyNIISe app or the NIISe portal, introduced in stages, with a <strong>health declaration</strong> added. Both parts must be completed before arrival. Diplomatic and official passport holders, permanent residents and long-term pass holders skip the travel declaration but still complete the health one. Some groups are fully exempt, including Thai and Indonesian border pass holders.</p>

<h2>Indian Nationals: Visa Before Arrival</h2>
<p>VisasNews reports that the visa exemption ends and Indian nationals need a visa to enter Malaysia from 1 January 2027. Online applications opened on 1 December 2026. See our <a href="/blog/malaysia-ends-visa-free-entry-indian-nationals-1-january-2027-jb-travellers">Indian visa update</a>.</p>

<h2>Malaysian Drivers Going to Singapore: VEP and ERP</h2>
<ul>
  <li>The daily Vehicle Entry Permit (VEP) fee rises from S$35 to <strong>S$50 for cars</strong> and from S$4 to <strong>S$7 for motorcycles</strong>.</li>
  <li>It applies every day except weekends and Singapore public holidays. The 10 free days a year and the weekday free hours are removed.</li>
  <li>Without an on-board unit, a flat ERP fee of <strong>S$10</strong> (S$3 for motorcycles) applies.</li>
  <li>The Goods Vehicle Permit goes from S$40 to <strong>S$70 a month</strong>.</li>
</ul>
<p>1 January is a Singapore public holiday and 2 to 3 January is a weekend, so CJ.MY notes that the first S$50 weekday is <strong>Monday, 4 January</strong>.</p>

<h2>Taking a Cross-Border Taxi</h2>
<p>Malaysian taxis entering Singapore will pay <strong>S$15 per trip</strong>, instead of S$2 a month. This is a charge on the taxi. The report we read does not say whether passenger fares will change, so agree the fare before you get in.</p>

<h2>Singapore Cars Leaving Malaysia: From 4 January</h2>
<p>Singapore vehicles with <strong>unpaid JPJ summonses</strong> will be barred from leaving Malaysia from Monday, 4 January 2027. They can still enter. JPJ says it will not stop vehicles at the Bangunan Sultan Iskandar or Sultan Abu Bakar complexes, to avoid congestion, so check and pay early. Options reported are JPJ counters, mobile units and a MyJPJ guest mode from January. Details in our <a href="/blog/jpj-bar-singapore-cars-unpaid-summonses-leaving-malaysia-4-january-2027-jb-drivers">JPJ summons guide</a>.</p>

<h2>Not Confirmed Yet: New Digital Clearance</h2>
<p>In July 2026, The Vibes reported that both governments expected to launch a new digital immigration system and more clearance lanes by January 2027. We did not find a confirmed launch date, so bring your passport and plan as usual.</p>

<h2>Staying Over in Johor Bahru</h2>
<p>Pelangi Capsule Hostel is at 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru. A capsule is <strong>RM35 per night</strong>, and a first-time guest booking direct on our website pays <strong>RM30 for the first night</strong>. Check-in is from <strong>2:00 PM</strong>. Payment is in MYR or SGD. <a href="/book">Book direct</a>, see <a href="/rooms">our rooms</a> or <a href="/contact">contact us</a>.</p>

<h2>Sources (checked 29 December 2026)</h2>
` + src + `
`,
		},
		{
			Slug:        zh,
			Title:       "2027 年 1 月 1 日起新规：新山往返新加坡过关清单",
			Excerpt:     "新加坡人要填入境卡、印度公民需签证、新加坡 VEP 涨到 S$50、德士费 S$15、1 月 4 日起 JPJ 罚单限制出境。看看哪些与您有关。",
			InLanguage:  "zh-CN",
			AlternateEN: en,
			AlternateMS: ms,
			ImageAlt:    "从新山望向兀兰，车辆排满新柔长堤",
			Tags:        []string{"长堤", "新山", "过关", "VEP", "2027"},
			Content: `
<p>2027 年开年，往返柔佛与新加坡的多项规定将改变。按您的身份查看。资料核对日期：<strong>2026 年 12 月 29 日</strong>。</p>

<figure class="blog-figure"><img src="` + img + `" alt="从新山望向兀兰，车辆排满新柔长堤" loading="lazy" width="1200" height="675"><figcaption>新柔长堤，2024 年 8 月（资料照片）。摄影：` + cr + `，经裁剪及缩放。</figcaption></figure>

<h2>新加坡护照持有人</h2>
<p>自 2027 年 1 月 1 日起，新加坡公民入境马来西亚（包括陆路关卡）须提交数码入境卡（MDAC），应在<strong>抵达前三天内</strong>填写。CJ.MY 报道该卡免费。返国的马来西亚公民无需填写。</p>

<h2>其他外国访客</h2>
<p>据《星报》报道，自 1 月 1 日起，需要填写 MDAC 的非马来西亚人可通过 MyNIISe 应用或 NIISe 网站提交（分阶段推行），并新增<strong>健康申报</strong>，两部分都须在抵达前完成。部分人士获豁免，例如持泰国或印尼边境通行证者。</p>

<h2>印度公民</h2>
<p>据 VisasNews 报道，免签措施结束，自 2027 年 1 月 1 日起印度公民须持签证入境。网上申请已于 2026 年 12 月 1 日开放。</p>

<h2>驾车进入新加坡的马来西亚车主</h2>
<ul>
  <li>车辆入境准证（VEP）每日费用：汽车由 S$35 涨至 <strong>S$50</strong>，摩托车由 S$4 涨至 <strong>S$7</strong>。</li>
  <li>除周末和新加坡公共假期外每天收费；每年 10 天免费及工作日免费时段取消。</li>
  <li>没有车载器的车辆须缴固定 ERP 费 <strong>S$10</strong>（摩托车 S$3）。</li>
  <li>货车准证由每月 S$40 涨至 <strong>S$70</strong>。</li>
</ul>
<p>1 月 1 日是新加坡公共假期，2 至 3 日是周末，因此第一个收取 S$50 的工作日是 <strong>1 月 4 日（星期一）</strong>。</p>

<h2>跨境德士</h2>
<p>马来西亚德士进入新加坡将按<strong>每趟 S$15</strong> 收费，取代原本每月 S$2。这是向德士收取的费用；我们读到的报道没有说明车资是否调整，上车前请先谈好价钱。</p>

<h2>新加坡车辆：1 月 4 日起</h2>
<p>有<strong>未缴 JPJ 罚单</strong>的新加坡车辆，自 2027 年 1 月 4 日起不得离开马来西亚（仍可入境）。JPJ 表示不会在两个关卡大厦拦车，以免堵塞，请提早查询并缴清。</p>

<h2>尚未确认</h2>
<p>2026 年 7 月的报道称两国预计在 2027 年 1 月前推出新的数码通关系统和更多通道。我们未查到确定的启用日期，请照常携带护照。</p>

<h2>在新山住一晚</h2>
<p>Pelangi 胶囊旅舍位于 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru。胶囊床位<strong>每晚 RM35</strong>，首次通过官网直订的客人<strong>首晚 RM30</strong>。<strong>下午 2 点</strong>起入住，接受马币和新币。<a href="/book">官网直订</a>、<a href="/rooms">查看房型</a>或<a href="/contact">联系我们</a>。</p>

<h2>资料来源（2026 年 12 月 29 日核对）</h2>
` + src + `
`,
		},
		{
			Slug:        ms,
			Title:       "Apa Berubah pada 1 Januari 2027: Senarai Semak Perjalanan Johor–Singapura",
			Excerpt:     "Kad ketibaan untuk warga Singapura, visa untuk warga India, VEP Singapura S$50, caj teksi S$15 dan saman JPJ mulai 4 Januari: semak yang berkaitan dengan anda.",
			InLanguage:  "ms",
			AlternateEN: en,
			AlternateZH: zh,
			ImageAlt:    "Tambak Johor dipenuhi kenderaan, dilihat dari Johor Bahru ke arah Woodlands",
			Tags:        []string{"tambak", "imigresen", "johor bahru", "vep", "2027"},
			Content: `
<p>Beberapa peraturan lintasan Johor–Singapura berubah pada awal 2027. Semak kumpulan anda. Disemak pada <strong>29 Disember 2026</strong>.</p>

<figure class="blog-figure"><img src="` + img + `" alt="Tambak Johor dipenuhi kenderaan, dilihat dari Johor Bahru ke arah Woodlands" loading="lazy" width="1200" height="675"><figcaption>Tambak Johor, Ogos 2024 (gambar fail). Foto: ` + cr + `, dipotong dan diubah saiz.</figcaption></figure>

<h2>Pemegang Pasport Singapura</h2>
<p>Mulai 1 Januari 2027, warga Singapura perlu mengisi Kad Ketibaan Digital Malaysia (MDAC), termasuk melalui pintu masuk darat, <strong>dalam tempoh tiga hari sebelum tiba</strong>. Menurut CJ.MY, ia percuma. Rakyat Malaysia yang pulang tidak perlu mengisinya.</p>

<h2>Pelawat Asing Lain</h2>
<p>The Star melaporkan bahawa mulai 1 Januari, bukan warganegara yang memerlukan MDAC boleh menghantarnya melalui aplikasi MyNIISe atau portal NIISe secara berperingkat, dengan tambahan <strong>perisytiharan kesihatan</strong>. Kedua-duanya perlu dilengkapkan sebelum tiba. Sesetengah kumpulan dikecualikan, termasuk pemegang pas sempadan Thailand dan Indonesia.</p>

<h2>Warga India</h2>
<p>VisasNews melaporkan pengecualian visa ditamatkan dan warga India memerlukan visa mulai 1 Januari 2027. Permohonan dalam talian dibuka sejak 1 Disember 2026.</p>

<h2>Pemandu Malaysia ke Singapura</h2>
<ul>
  <li>Fi harian VEP naik daripada S$35 kepada <strong>S$50 untuk kereta</strong> dan daripada S$4 kepada <strong>S$7 untuk motosikal</strong>.</li>
  <li>Dikenakan setiap hari kecuali hujung minggu dan cuti umum Singapura. 10 hari percuma setahun dan waktu percuma hari bekerja dimansuhkan.</li>
  <li>Tanpa unit on-board, fi ERP tetap <strong>S$10</strong> (S$3 untuk motosikal) dikenakan.</li>
  <li>Permit kenderaan barang naik daripada S$40 kepada <strong>S$70 sebulan</strong>.</li>
</ul>
<p>1 Januari ialah cuti umum Singapura dan 2 hingga 3 Januari hujung minggu, jadi hari bekerja pertama dengan fi S$50 ialah <strong>Isnin, 4 Januari</strong>.</p>

<h2>Teksi Rentas Sempadan</h2>
<p>Teksi Malaysia yang masuk ke Singapura akan membayar <strong>S$15 setiap perjalanan</strong>, menggantikan S$2 sebulan. Laporan yang kami baca tidak menyatakan sama ada tambang berubah, jadi tetapkan harga sebelum naik.</p>

<h2>Kenderaan Singapura Mulai 4 Januari</h2>
<p>Kenderaan Singapura dengan <strong>saman JPJ belum dijelaskan</strong> akan dihalang keluar dari Malaysia mulai 4 Januari 2027, walaupun masih boleh masuk. JPJ berkata kenderaan tidak akan ditahan di kompleks BSI atau KSAB bagi mengelakkan kesesakan. Semak dan bayar awal.</p>

<h2>Belum Disahkan</h2>
<p>Laporan Julai 2026 menyatakan kedua-dua kerajaan menjangkakan sistem imigresen digital baharu menjelang Januari 2027. Kami tidak menemui tarikh pelancaran yang disahkan, jadi bawa pasport seperti biasa.</p>

<h2>Bermalam di Johor Bahru</h2>
<p>Pelangi Capsule Hostel terletak di 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru. Kapsul <strong>RM35 semalam</strong>; tetamu kali pertama yang menempah terus di laman web kami membayar <strong>RM30 untuk malam pertama</strong>. Daftar masuk dari <strong>2:00 petang</strong>. Bayaran dalam MYR atau SGD. <a href="/book">Tempah terus</a>, lihat <a href="/rooms">bilik kami</a> atau <a href="/contact">hubungi kami</a>.</p>

<h2>Sumber (disemak 29 Disember 2026)</h2>
` + src + `
`,
		},
	}
	for i := range posts {
		p := &posts[i]
		p.Date, p.LastModified = "2026-12-29", "2026-12-29"
		p.Category, p.Author, p.ReadTime = "Travel Tips", "Pelangi Capsule Hostel", "4 min read"
		p.FeaturedImage = img
		p.ReadingTimeMinutes = _blogComputeReadingTime(p.Content)
	}
	BlogPosts = append(BlogPosts, posts...)
}
