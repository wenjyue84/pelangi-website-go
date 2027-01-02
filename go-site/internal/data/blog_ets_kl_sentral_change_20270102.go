package data

// Daily blog 2027-01-02: KTMB ETS from JB Sentral after the 1 January 2027 restructuring.
// Sources fetched 2027-01-02: The Star 2 November 2026, Citizens Journal 3 November 2026,
// Citizens Journal (Subang Jaya service, late December 2026), MissLobang 12 December 2026 (updated 24 December).
// Not stated in the sources: departure times, fares for the new pattern, Subang Jaya operating days,
// what happens on a missed connection. Single-transaction booking was planned for December; no page confirms it went live.
func init() {
	const (
		en  = "jb-sentral-ets-2027-change-at-kl-sentral-penang-padang-besar"
		zh  = "xinshan-ets-2027-jilongpo-zhongyang-zhan-huancheng-bincheng-bashahai"
		ms  = "ets-jb-sentral-2027-tukar-di-kl-sentral-pulau-pinang-padang-besar"
		img = "/images/blog/ktm-ets-class-93-kl-station-change-at-kl-sentral-2027.webp"
		st  = `<a href="https://www.thestar.com.my/news/nation/2026/11/02/ktmb-restructures-ets-routes-to-boost-frequency-seat-capacity" target="_blank" rel="noopener">The Star, 2 November 2026</a>`
		cj  = `<a href="https://cj.my/160418/ktmb-explains-why-direct-ets-trips-from-jb-end-on-1-january/" target="_blank" rel="noopener">Citizens Journal, 3 November 2026</a>`
		sj  = `<a href="https://cj.my/165355/ktmb-will-run-ets-from-subang-jaya-to-jb-sentral-from-1-january" target="_blank" rel="noopener">Citizens Journal</a>`
		mis = `<a href="https://www.misslobang.my/article/what-changes-malaysia-1-january-2027" target="_blank" rel="noopener">MissLobang (updated 24 December 2026)</a>`
		kit = `<a href="https://online.ktmb.com.my/" target="_blank" rel="noopener">KTMB's KITS booking site</a>`
		cr  = `<a href="https://commons.wikimedia.org/wiki/File:KTM_ETS_Class_93_at_Kuala_Lumpur_Station.jpg" target="_blank" rel="noopener">Warikowit / Wikimedia Commons</a> (<a href="https://creativecommons.org/licenses/by/4.0/" target="_blank" rel="noopener">CC BY 4.0</a>, cropped and resized)`
	)
	posts := []BlogPost{
		{
			Slug:        en,
			Title:       "JB to Penang by ETS in 2027: Change at KL Sentral, Book Two Tickets",
			Excerpt:     "From 1 January 2027 there is no direct ETS from JB Sentral to Butterworth or Padang Besar. JB to KL trips rise from 8 to 12 a day. Checked 2 January 2027.",
			InLanguage:  "en",
			AlternateZH: zh,
			AlternateMS: ms,
			ImageAlt:    "A KTM ETS Class 93 train at a platform in Kuala Lumpur station",
			Tags:        []string{"ktm", "ets", "jb-sentral", "kl-sentral", "penang", "train", "2027"},
			Content: `
<p>Heading north from Johor Bahru by train this year? The ETS pattern changed on <strong>1 January 2027</strong>. You can still get from JB Sentral to Penang or the Thai border by ETS, but no longer on one through train.</p>

<figure class="blog-figure"><img src="` + img + `" alt="A KTM ETS Class 93 train at a platform in Kuala Lumpur station" loading="lazy" width="1200" height="675"><figcaption>A KTM ETS train at Kuala Lumpur station (file photo). Photo: ` + cr + `.</figcaption></figure>

<h2>What Stopped</h2>
<p>According to ` + st + ` and ` + cj + `, these direct services end from 1 January 2027, in both directions:</p>
<ul>
  <li><strong>JB Sentral to Butterworth</strong> (the station for Penang)</li>
  <li><strong>JB Sentral to Padang Besar</strong> (on the Thai border)</li>
  <li><strong>Butterworth to Segamat</strong></li>
</ul>
<p>Passengers change trains at <strong>KL Sentral</strong> instead.</p>

<h2>What You Get in Return</h2>
<ul>
  <li>JB Sentral to KL Sentral goes from <strong>8 to 12 trips a day</strong>.</li>
  <li>Across the ETS network, daily services rise from 44 to <strong>50 from Monday to Thursday</strong> and <strong>58 from Friday to Sunday</strong>.</li>
</ul>
<p>KTMB's chief executive told reporters that demand is greater than its current capacity, and that shorter runs let one train set make more trips.</p>

<h2>Booking a Trip With a Change</h2>
<ul>
  <li>Book the two legs as <strong>two separate tickets</strong>. KTMB planned a single-purchase option from December, but ` + mis + ` gave no date for it and we could not confirm it is live. Check what ` + kit + ` or the KITS Style app offers when you book.</li>
  <li>Leave a generous gap at KL Sentral. The pages we read do not say what happens if a late first train makes you miss the second.</li>
  <li>Sales for January and February 2027 opened on 2 November, and March on 1 December.</li>
  <li>Departure times and fares were not given in these reports, so check them on the booking page.</li>
</ul>

<h2>Also New: Subang Jaya</h2>
<p>` + sj + ` reports that ETS services between Subang Jaya and JB Sentral, and between Subang Jaya and Butterworth, start from 1 January, with January and February tickets on sale. Times, fares and operating days had not been announced in that report.</p>

<h2>Coming From Singapore?</h2>
<p>ETS leaves from JB Sentral, so you clear both sets of immigration first. Foreign visitors, Singapore passport holders included, should check the <a href="/blog/singapore-passport-holders-mdac-from-1-january-2027-johor-causeway">arrival card rule</a> before crossing, and allow time for Causeway queues. Travelling around Chinese New Year? KTMB has <a href="/blog/ktmb-extra-cny-2027-trains-jb-sentral-ipoh-tickets-29-december">extra trains from 2 to 14 February</a>.</p>

<h2>Break the Journey in Johor Bahru</h2>
<p>Early train or late arrival? Pelangi Capsule Hostel is at 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru. A capsule is <strong>RM35 per night</strong>, and a first-time guest booking direct on our website pays <strong>RM30 for the first night</strong>. Check-in is from <strong>2:00 PM</strong>. Payment is in MYR or SGD. <a href="/book">Book direct</a>, see <a href="/rooms">our rooms</a> or <a href="/contact">contact us</a>.</p>

<p><em>Checked 2 January 2027. Train services can change, so confirm on KTMB's booking page before you travel.</em></p>
`,
		},
		{
			Slug:        zh,
			Title:       "2027 年新山搭 ETS 去槟城：需在 KL Sentral 换车，分两张票买",
			Excerpt:     "2027 年 1 月 1 日起，JB Sentral 不再有直达 Butterworth 或 Padang Besar 的 ETS。新山往吉隆坡班次由每天 8 班增至 12 班。查证日期：2027 年 1 月 2 日。",
			InLanguage:  "zh-CN",
			AlternateEN: en,
			AlternateMS: ms,
			ImageAlt:    "停靠在吉隆坡车站月台的 KTM ETS Class 93 列车",
			Tags:        []string{"ktm", "ets", "新山", "槟城", "火车"},
			Content: `
<p>今年想从新山搭火车北上？ETS 班次安排从 <strong>2027 年 1 月 1 日</strong>起改了。从 JB Sentral 仍可搭 ETS 到槟城或泰国边境，但不再是一趟车直达。</p>

<figure class="blog-figure"><img src="` + img + `" alt="停靠在吉隆坡车站月台的 KTM ETS Class 93 列车" loading="lazy" width="1200" height="675"><figcaption>吉隆坡车站的 KTM ETS 列车（资料照片）。图片：` + cr + `。</figcaption></figure>

<h2>取消了哪些直达车</h2>
<p>据 ` + st + ` 和 ` + cj + ` 报道，以下直达服务（双向）从 2027 年 1 月 1 日起取消：</p>
<ul>
  <li><strong>JB Sentral 至 Butterworth</strong>（前往槟城的车站）</li>
  <li><strong>JB Sentral 至 Padang Besar</strong>（泰国边境）</li>
  <li><strong>Butterworth 至 Segamat</strong></li>
</ul>
<p>乘客需在 <strong>KL Sentral</strong> 换车。</p>

<h2>班次增加</h2>
<ul>
  <li>JB Sentral 至 KL Sentral 由每天 <strong>8 班增至 12 班</strong>。</li>
  <li>整个 ETS 网络每天班次由 44 班增至周一至周四 <strong>50 班</strong>、周五至周日 <strong>58 班</strong>。</li>
</ul>

<h2>需要换车时怎么订票</h2>
<ul>
  <li>两段行程要<strong>分两张票</strong>购买。KTMB 原计划 12 月起可一次购买，但 ` + mis + ` 没有给出日期，我们也无法确认是否已启用。订票时请查看 ` + kit + ` 或 KITS Style 应用。</li>
  <li>在 KL Sentral 预留充足的换车时间。我们查阅的页面没有说明第一趟车延误导致错过第二趟时如何处理。</li>
  <li>2027 年 1 月和 2 月的车票已于 11 月 2 日开售，3 月车票于 12 月 1 日开售。</li>
  <li>报道没有列出发车时间和票价，请以订票页面为准。</li>
</ul>

<h2>另外：Subang Jaya 新班次</h2>
<p>` + sj + ` 报道，Subang Jaya 往返 JB Sentral 及 Butterworth 的 ETS 从 1 月 1 日起运行，1 月和 2 月车票已开售。该报道中尚未公布时间、票价和运行日。</p>

<h2>在新山歇一晚</h2>
<p>赶早班车或深夜抵达？Pelangi Capsule Hostel 位于 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru。胶囊床位每晚 <strong>RM35</strong>，首次入住并在官网直订的客人首晚 <strong>RM30</strong>。入住时间 <strong>下午 2:00</strong> 起，接受 MYR 和 SGD。<a href="/book">直接订房</a>、<a href="/rooms">查看房型</a>或<a href="/contact">联系我们</a>。</p>

<p><em>查证日期：2027 年 1 月 2 日。列车安排可能变动，出行前请在 KTMB 订票页面确认。</em></p>
`,
		},
		{
			Slug:        ms,
			Title:       "ETS JB ke Pulau Pinang 2027: Tukar Tren di KL Sentral, Beli Dua Tiket",
			Excerpt:     "Mulai 1 Januari 2027 tiada lagi ETS terus dari JB Sentral ke Butterworth atau Padang Besar. Perjalanan JB ke KL bertambah daripada 8 kepada 12 sehari. Disemak 2 Januari 2027.",
			InLanguage:  "ms",
			AlternateEN: en,
			AlternateZH: zh,
			ImageAlt:    "Tren ETS KTM Class 93 di platform stesen Kuala Lumpur",
			Tags:        []string{"ktm", "ets", "jb-sentral", "pulau-pinang", "tren"},
			Content: `
<p>Nak naik tren ke utara dari Johor Bahru tahun ini? Susunan ETS berubah mulai <strong>1 Januari 2027</strong>. Anda masih boleh ke Pulau Pinang atau sempadan Thai dengan ETS dari JB Sentral, tetapi bukan lagi dengan satu tren terus.</p>

<figure class="blog-figure"><img src="` + img + `" alt="Tren ETS KTM Class 93 di platform stesen Kuala Lumpur" loading="lazy" width="1200" height="675"><figcaption>Tren ETS KTM di stesen Kuala Lumpur (gambar fail). Foto: ` + cr + `.</figcaption></figure>

<h2>Perkhidmatan Terus Yang Dihentikan</h2>
<p>Menurut ` + st + ` dan ` + cj + `, laluan terus berikut (dua hala) dihentikan mulai 1 Januari 2027:</p>
<ul>
  <li><strong>JB Sentral ke Butterworth</strong> (stesen untuk ke Pulau Pinang)</li>
  <li><strong>JB Sentral ke Padang Besar</strong> (sempadan Thai)</li>
  <li><strong>Butterworth ke Segamat</strong></li>
</ul>
<p>Penumpang perlu bertukar tren di <strong>KL Sentral</strong>.</p>

<h2>Lebih Banyak Perjalanan</h2>
<ul>
  <li>JB Sentral ke KL Sentral bertambah daripada <strong>8 kepada 12 perjalanan sehari</strong>.</li>
  <li>Seluruh rangkaian ETS: daripada 44 kepada <strong>50 (Isnin hingga Khamis)</strong> dan <strong>58 (Jumaat hingga Ahad)</strong> sehari.</li>
</ul>

<h2>Cara Membeli Tiket</h2>
<ul>
  <li>Beli <strong>dua tiket berasingan</strong> untuk dua bahagian perjalanan. KTMB merancang pembelian sekali gus mulai Disember, tetapi ` + mis + ` tidak memberi tarikh dan kami tidak dapat mengesahkan ia sudah aktif. Semak di ` + kit + ` atau aplikasi KITS Style.</li>
  <li>Beri masa yang cukup di KL Sentral. Halaman yang kami baca tidak menyatakan apa berlaku jika tren pertama lewat.</li>
  <li>Tiket Januari dan Februari 2027 dijual sejak 2 November, dan Mac sejak 1 Disember.</li>
  <li>Waktu bertolak dan tambang tidak dinyatakan dalam laporan; semak di halaman tempahan.</li>
</ul>

<h2>Baharu Juga: Subang Jaya</h2>
<p>` + sj + ` melaporkan ETS Subang Jaya ke JB Sentral dan ke Butterworth bermula 1 Januari, dengan tiket Januari dan Februari sudah dijual. Waktu, tambang dan hari operasi belum diumumkan dalam laporan itu.</p>

<h2>Singgah Semalam di Johor Bahru</h2>
<p>Tren awal pagi atau sampai lewat? Pelangi Capsule Hostel terletak di 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru. Kapsul <strong>RM35 semalam</strong>; tetamu kali pertama yang menempah terus di laman web kami membayar <strong>RM30 untuk malam pertama</strong>. Daftar masuk dari <strong>2:00 petang</strong>. Bayaran dalam MYR atau SGD. <a href="/book">Tempah terus</a>, lihat <a href="/rooms">bilik kami</a> atau <a href="/contact">hubungi kami</a>.</p>

<p><em>Disemak 2 Januari 2027. Perkhidmatan tren boleh berubah; sahkan di halaman tempahan KTMB sebelum bergerak.</em></p>
`,
		},
	}
	for i := range posts {
		p := &posts[i]
		p.Date, p.LastModified = "2027-01-02", "2027-01-02"
		p.Category, p.Author, p.ReadTime = "Travel Tips", "Pelangi Capsule Hostel", "3 min read"
		p.FeaturedImage = img
		p.ReadingTimeMinutes = _blogComputeReadingTime(p.Content)
	}
	BlogPosts = append(BlogPosts, posts...)
}
