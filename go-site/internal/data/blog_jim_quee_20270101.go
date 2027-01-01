package data

// Daily blog 2027-01-01: private cars and pick-ups on Jalan Jim Quee beside the JB checkpoint.
// Sources fetched 2027-01-01: Media Digital Johor 7 Dec 2026 (private cars allowed until 31 Dec 2026,
// e-hailing on Jalan Tun Abdul Razak), The Star 19 Sep 2026 (closure to private vehicles next year),
// The Star 15 Dec 2026 (free shuttle for Malaysians), The Star/Bernama 24 Dec 2026 (police enforcement
// near Bukit Chagar), StayWoke Property updated 17 Dec 2026 (third party: shuttle hours).
// Not found: an official notice that enforcement started on 1 January, or an official fine amount.
func init() {
	const (
		en   = "jalan-jim-quee-private-cars-2027-jb-checkpoint-pick-up-guide"
		zh   = "xinshan-guanka-jim-quee-lu-2027-sijiache-jiesong-zhinan"
		ms   = "jalan-jim-quee-2027-kenderaan-persendirian-jb-sentral-panduan"
		img  = "/images/blog/jb-ciq-jalan-jim-quee-taxi-stand-cover.webp"
		link = `" target="_blank" rel="noopener">`
		cr   = `<a href="https://commons.wikimedia.org/wiki/File:(MYS-Johor)_CIQ_Jalan_Jim_Quee_Taxi_Stand_2026-09-24_-_1.jpg` + link + `S5A-0043 / Wikimedia Commons</a> (<a href="https://creativecommons.org/licenses/by/4.0/` + link + `CC BY 4.0</a>)`
		src  = `<ul>
  <li><a href="https://mediadigitaljohor.gov.my/penyusunan-semula-laluan-e-hailing-di-jb-sentral-bagi-lancarkan-pergerakan-trafik/` + link + `Media Digital Johor (state government), 7 December 2026: e-hailing and private car arrangements</a></li>
  <li><a href="https://www.thestar.com.my/metro/metro-news/2026/09/19/jb-road-will-close-to-private-vehicles` + link + `The Star, 19 September 2026: road to close to private vehicles</a></li>
  <li><a href="https://www.thestar.com.my/news/nation/2026/12/15/a-free-ride-to-beat-jb-traffic` + link + `The Star, 15 December 2026: free shuttle</a></li>
  <li><a href="https://www.thestar.com.my/news/nation/2026/12/24/stern-action-on-traffic-obstruction-around-rts-link-say-cops` + link + `The Star, 24 December 2026: police on obstruction around the RTS Link station</a></li>
  <li><a href="https://staywokeproperty.com/explainers/jb-sentral-free-shuttle-rts-link` + link + `StayWoke Property (independent site), updated 17 December 2026: shuttle hours</a></li>
</ul>`
	)
	posts := []BlogPost{
		{
			Slug:        en,
			Title:       "Jalan Jim Quee 2027: Where to Get Picked Up at the JB Checkpoint",
			Excerpt:     "Private cars had until 31 December 2026 to drop off and pick up on Jalan Jim Quee. What to tell your driver now, and what is still unconfirmed.",
			InLanguage:  "en",
			AlternateZH: zh,
			AlternateMS: ms,
			ImageAlt:    "Red taxis queueing on Jalan Jim Quee beside the Johor Bahru checkpoint complex",
			Tags:        []string{"johor bahru", "jb ciq", "jalan jim quee", "e-hailing", "causeway", "2027"},
			Content: `
<p><strong>Do not ask a friend or family member to drive onto Jalan Jim Quee to collect you at the Johor Bahru checkpoint.</strong> The state government's news site said private cars could use the road for drop-off and pick-up <strong>until 31 December 2026</strong>. From 2027 it is planned for buses, taxis and checkpoint officers. Checked on <strong>1 January 2027</strong>.</p>

<figure class="blog-figure"><img src="` + img + `" alt="Red taxis queueing on Jalan Jim Quee beside the Johor Bahru checkpoint complex" loading="lazy" width="1200" height="675"><figcaption>Taxi stand on Jalan Jim Quee, 24 September 2026. Photo: ` + cr + `, resized.</figcaption></figure>

<h2>Who Can Use the Road</h2>
<ul>
  <li><strong>Private cars:</strong> allowed only until 31 December 2026. The Star reported in September that private vehicles will not be allowed to enter from this year.</li>
  <li><strong>Buses and taxis:</strong> continue to use it.</li>
  <li><strong>Grab and other e-hailing:</strong> not on Jalan Jim Quee. The pick-up lane was moved to Jalan Tun Abdul Razak.</li>
</ul>

<h2>What We Could Not Confirm</h2>
<p>On 1 January we found no official notice saying enforcement has started, and no official fine amount. Some online posts mention a figure; we have not used it. Follow the signs and officers on the spot. Separately, police said on 24 December that they will issue summonses and tow vehicles that obstruct traffic around the Bukit Chagar RTS Link station, and listed Jalan Jim Quee among roads at risk of congestion once the RTS Link starts.</p>

<h2>What to Do Instead</h2>
<ul>
  <li>Coming from Singapore: book your Grab after you clear immigration, then follow the app to the pick-up point on Jalan Tun Abdul Razak.</li>
  <li>Or take a taxi. Agree the fare or ask for the meter before you get in.</li>
  <li>Being met by a driver: agree a meeting point away from Jalan Jim Quee before you cross.</li>
  <li>With heavy bags or elderly travellers, allow extra walking time.</li>
</ul>

<h2>The Free Shuttle</h2>
<p>The Star reported on 15 December that a free shuttle for Malaysians will pick up and drop off passengers at JB Sentral via Jalan Jim Quee. An independent site lists hours of 6am to 10pm daily. We did not find a rule for foreigners, so do not count on it if you hold a foreign passport.</p>

<h2>Staying in Taman Pelangi</h2>
<p>Pelangi Capsule Hostel is at 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru. Give your driver that address. A capsule is <strong>RM35 per night</strong>, and a first-time guest booking direct on our website pays <strong>RM30 for the first night</strong>. Check-in is from <strong>2:00 PM</strong>. Payment is in MYR or SGD. <a href="/book">Book direct</a>, see <a href="/rooms">our rooms</a> or <a href="/contact">contact us</a>. Crossing today? See <a href="/blog/1-january-2027-changes-johor-singapore-travellers-checklist">what else changed on 1 January</a>.</p>

<h2>Sources (checked 1 January 2027)</h2>
` + src + `
`,
		},
		{
			Slug:        zh,
			Title:       "2027 年 Jalan Jim Quee：在新山关卡应在哪里上车",
			Excerpt:     "私家车在 Jalan Jim Quee 接送只到 2026 年 12 月 31 日。现在该怎么叫车、哪些消息尚未证实。",
			InLanguage:  "zh-CN",
			AlternateEN: en,
			AlternateMS: ms,
			ImageAlt:    "红色德士在新山关卡旁的 Jalan Jim Quee 排队",
			Tags:        []string{"新山", "新山关卡", "Jalan Jim Quee", "网约车", "长堤", "2027"},
			Content: `
<p><strong>请勿让亲友把车开进 Jalan Jim Quee 到新山关卡接你。</strong>柔佛州政府新闻网指出，私家车在这条路上下客的安排只到 <strong>2026 年 12 月 31 日</strong>。2027 年起，该路计划只供巴士、德士和关卡执勤人员使用。资料核对日期：<strong>2027 年 1 月 1 日</strong>。</p>

<figure class="blog-figure"><img src="` + img + `" alt="红色德士在新山关卡旁的 Jalan Jim Quee 排队" loading="lazy" width="1200" height="675"><figcaption>Jalan Jim Quee 德士站，2026 年 9 月 24 日。摄影：` + cr + `，经缩放。</figcaption></figure>

<h2>谁可以使用</h2>
<ul>
  <li><strong>私家车：</strong>只准到 2026 年 12 月 31 日。《星报》9 月报道，今年起私家车不得进入。</li>
  <li><strong>巴士与德士：</strong>照常使用。</li>
  <li><strong>Grab 等网约车：</strong>不在 Jalan Jim Quee 载客，上客道已移至 Jalan Tun Abdul Razak。</li>
</ul>

<h2>尚未证实的部分</h2>
<p>截至 1 月 1 日，我们没有查到官方宣布执法已经开始，也没有官方公布的罚款金额。网上有帖子提到数字，本文不采用。请以现场指示牌和执法人员为准。另外，警方 12 月 24 日表示，会对阻碍武吉查卡 RTS Link 车站周边交通的车辆发传票和拖车，并把 Jalan Jim Quee 列为 RTS Link 通车后可能拥堵的道路之一。</p>

<h2>可以怎么做</h2>
<ul>
  <li>从新加坡过来：过完移民关卡后再叫 Grab，按应用指示到 Jalan Tun Abdul Razak 上车。</li>
  <li>或搭德士。上车前先谈好车费或要求按表。</li>
  <li>有人开车接：过关前先约好 Jalan Jim Quee 以外的集合点。</li>
  <li>行李多或带长者，请预留步行时间。</li>
</ul>

<h2>免费接驳车</h2>
<p>《星报》12 月 15 日报道，为大马公民提供的免费接驳车将经 Jalan Jim Quee 在 JB Sentral 上下客。一家独立网站列出服务时间为每天早上 6 点至晚上 10 点。我们没有查到外国人能否乘搭，持外国护照者请勿指望。</p>

<h2>住在 Taman Pelangi</h2>
<p>Pelangi 胶囊旅舍位于 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru，把这个地址给司机即可。胶囊床位<strong>每晚 RM35</strong>，首次通过官网直订的客人<strong>首晚 RM30</strong>。<strong>下午 2 点</strong>起入住，接受马币和新币。<a href="/book">官网直订</a>、<a href="/rooms">查看房型</a>或<a href="/contact">联系我们</a>。</p>

<h2>资料来源（2027 年 1 月 1 日核对）</h2>
` + src + `
`,
		},
		{
			Slug:        ms,
			Title:       "Jalan Jim Quee 2027: Di Mana Nak Naik Kereta di Kompleks CIQ JB",
			Excerpt:     "Kereta persendirian hanya dibenarkan di Jalan Jim Quee hingga 31 Disember 2026. Apa perlu dibuat sekarang dan apa yang belum disahkan.",
			InLanguage:  "ms",
			AlternateEN: en,
			AlternateZH: zh,
			ImageAlt:    "Teksi merah beratur di Jalan Jim Quee di sebelah kompleks CIQ Johor Bahru",
			Tags:        []string{"johor bahru", "ciq", "jalan jim quee", "e-hailing", "tambak johor", "2027"},
			Content: `
<p><strong>Jangan minta keluarga atau rakan memandu masuk ke Jalan Jim Quee untuk menjemput anda di CIQ Johor Bahru.</strong> Portal berita kerajaan negeri menyatakan kenderaan persendirian dibenarkan menurunkan dan mengambil penumpang di situ <strong>hingga 31 Disember 2026</strong>. Mulai 2027, jalan itu dirancang untuk bas, teksi dan pegawai bertugas. Disemak pada <strong>1 Januari 2027</strong>.</p>

<figure class="blog-figure"><img src="` + img + `" alt="Teksi merah beratur di Jalan Jim Quee di sebelah kompleks CIQ Johor Bahru" loading="lazy" width="1200" height="675"><figcaption>Perhentian teksi Jalan Jim Quee, 24 September 2026. Foto: ` + cr + `, diubah saiz.</figcaption></figure>

<h2>Siapa Boleh Guna</h2>
<ul>
  <li><strong>Kereta persendirian:</strong> hanya hingga 31 Disember 2026. The Star melaporkan pada September bahawa ia tidak dibenarkan masuk mulai tahun ini.</li>
  <li><strong>Bas dan teksi:</strong> terus menggunakannya.</li>
  <li><strong>Grab dan e-hailing lain:</strong> bukan di Jalan Jim Quee. Laluan ambil penumpang dipindahkan ke Jalan Tun Abdul Razak.</li>
</ul>

<h2>Belum Disahkan</h2>
<p>Pada 1 Januari, kami tidak menemui notis rasmi bahawa penguatkuasaan telah bermula, atau jumlah saman rasmi. Ikut papan tanda dan arahan pegawai. Secara berasingan, polis berkata pada 24 Disember bahawa kenderaan yang menghalang trafik sekitar stesen RTS Link Bukit Chagar akan disaman dan ditunda, dan menyenaraikan Jalan Jim Quee antara jalan yang berisiko sesak apabila RTS Link beroperasi.</p>

<h2>Apa Perlu Dibuat</h2>
<ul>
  <li>Dari Singapura: tempah Grab selepas melepasi imigresen, kemudian ikut aplikasi ke Jalan Tun Abdul Razak.</li>
  <li>Atau naik teksi. Setuju tambang atau minta meter sebelum naik.</li>
  <li>Jika dijemput: tetapkan tempat pertemuan di luar Jalan Jim Quee sebelum menyeberang.</li>
  <li>Jika bawa beg berat atau warga emas, sediakan masa berjalan tambahan.</li>
</ul>

<h2>Van Ulang-alik Percuma</h2>
<p>The Star melaporkan pada 15 Disember bahawa perkhidmatan ulang-alik percuma untuk rakyat Malaysia akan mengambil dan menurunkan penumpang di JB Sentral melalui Jalan Jim Quee. Sebuah laman bebas menyenaraikan waktu 6 pagi hingga 10 malam setiap hari.</p>

<h2>Menginap di Taman Pelangi</h2>
<p>Pelangi Capsule Hostel terletak di 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru. Beri alamat ini kepada pemandu. Kapsul <strong>RM35 semalam</strong>; tetamu kali pertama yang menempah terus di laman web kami membayar <strong>RM30 untuk malam pertama</strong>. Daftar masuk dari <strong>2:00 petang</strong>. Bayaran dalam MYR atau SGD. <a href="/book">Tempah terus</a>, lihat <a href="/rooms">bilik kami</a> atau <a href="/contact">hubungi kami</a>.</p>

<h2>Sumber (disemak 1 Januari 2027)</h2>
` + src + `
`,
		},
	}
	for i := range posts {
		p := &posts[i]
		p.Date, p.LastModified = "2027-01-01", "2027-01-01"
		p.Category, p.Author, p.ReadTime = "Travel Tips", "Pelangi Capsule Hostel", "3 min read"
		p.FeaturedImage = img
		p.ReadingTimeMinutes = _blogComputeReadingTime(p.Content)
	}
	BlogPosts = append(BlogPosts, posts...)
}
