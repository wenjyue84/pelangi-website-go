package data

// Daily blog 2026-12-28: the 26 December 2026 Malaysian immigration system outage and what to take
// from it before the New Year crossing.
// Sources fetched 2026-12-28: AsiaOne (auto-gates restored, 26 December), AsiaOne (manual clearance,
// 26 December) and Mothership (26 December). NST answered 403, so NST is only quoted as relayed by AsiaOne.
// Not stated in the sources: a clock time for restoration, a confirmed cause, the number of travellers affected.
func init() {
	const (
		en  = "malaysia-immigration-system-outage-26-december-2026-johor-checkpoints"
		zh  = "malaixiya-yiminju-xitong-guzhang-2026-12-26-xinshan-guanka"
		ms  = "gangguan-sistem-imigresen-26-disember-2026-pusat-pemeriksaan-johor"
		img = "/images/blog/bsi-johor-immigration-outage-26-dec-2026-cover.webp"
		a1  = `<a href="https://www.asiaone.com/malaysia/malaysia-auto-gates-immigration-system-restored" target="_blank" rel="noopener">AsiaOne, "Malaysia immigration auto-gates restored after two-hour glitch", 26 December 2026</a>`
		a2  = `<a href="https://www.asiaone.com/malaysia/malaysia-immigration-system-outage-manual-clearance" target="_blank" rel="noopener">AsiaOne, "Massive queues hit Johor-Singapore checkpoints", 26 December 2026</a>`
		mo  = `<a href="https://mothership.sg/2026/12/tens-of-thousands-of-people-stranded-at-checkpoints-after-msia-immigration-system-failure/" target="_blank" rel="noopener">Mothership, 26 December 2026</a>`
		cr  = `<a href="https://commons.wikimedia.org/wiki/File:Bangunan_Sultan_Iskandar_2.jpg" target="_blank" rel="noopener">Slleong / Wikimedia Commons</a> (CC0)`
		src = `<ul><li>` + a1 + `</li><li>` + a2 + `</li><li>` + mo + `</li></ul>`
	)
	posts := []BlogPost{
		{
			Slug:        en,
			Title:       "Malaysia Immigration System Outage on 26 December: What Johor Crossers Should Take From It",
			Excerpt:     "Auto-gates went down for about two hours on 26 December 2026 and officers cleared travellers by hand. What was reported, and how to prepare for your New Year crossing.",
			InLanguage:  "en",
			AlternateZH: zh,
			AlternateMS: ms,
			ImageAlt:    "Aerial view of the Bangunan Sultan Iskandar checkpoint complex in Johor Bahru with the Causeway behind it",
			Tags:        []string{"immigration", "causeway", "bsi", "woodlands", "new-year", "2027"},
			Content: `
<p>On Saturday, <strong>26 December 2026</strong>, Malaysia's immigration system failed and long queues built up at both Johor–Singapore land crossings. The system has since been restored. If you are crossing over the New Year, it is a good reminder not to plan a tight connection around the auto-gates.</p>

<figure class="blog-figure"><img src="` + img + `" alt="Aerial view of the Bangunan Sultan Iskandar checkpoint complex in Johor Bahru with the Causeway behind it" loading="lazy" width="1200" height="675"><figcaption>Bangunan Sultan Iskandar, Johor Bahru (file photo, 2020). Photo: ` + cr + `.</figcaption></figure>

<h2>What Happened</h2>
<ul>
  <li><strong>Start:</strong> the Immigration director-general told Bernama the glitch occurred at about <strong>9.40am</strong>; reports citing The Star put it at around 9.30am.</li>
  <li><strong>How long:</strong> the auto-gate system was restored after a <strong>two-hour disruption</strong>.</li>
  <li><strong>Where:</strong> checkpoints nationwide, by land, sea and air, including Bangunan Sultan Iskandar (BSI) at the Causeway and Sultan Abu Bakar CIQ at the Second Link. Reports differ on whether all 114 checkpoints or almost all were hit.</li>
  <li><strong>Systems:</strong> MyBorderPass, the National Integrated Immigration System (NIISe) and myIMMs, according to Mothership and AsiaOne, so QR code clearance was affected.</li>
  <li><strong>At the counters:</strong> officers processed travellers by hand, Malaysians and foreigners alike.</li>
</ul>
<p>Singapore's Immigration and Checkpoints Authority warned at 11.30am of heavy departure traffic at Woodlands, with vehicles backed up from the Malaysian side. Mothership cited an estimate of <strong>80 to 120 minutes</strong> from Woodlands towards Johor Bahru and about 60 to 90 minutes via Tuas that afternoon. These were live estimates for that day, not a guide to today's traffic.</p>

<h2>What Is Not Yet Known</h2>
<p>The cause had not been confirmed in the reports we read. One Johor official said it could have been a breakdown at the immigration data centre in Putrajaya, but that was not confirmed. We also found no official count of affected travellers.</p>

<h2>Before Your Next Crossing: Our Advice</h2>
<ul>
  <li><strong>Carry your physical passport</strong>, even if you normally clear with a QR code or auto-gate.</li>
  <li><strong>Leave a wide buffer</strong> before flights, trains and long-distance buses.</li>
  <li>Bring water, a charged phone and any medicine you may need while queuing.</li>
  <li>Check official channels and live checkpoint cameras just before you set off.</li>
  <li>Arriving from 1 January 2027? Read our note on the <a href="/blog/singapore-passport-holders-mdac-from-1-january-2027-johor-causeway">arrival card change for Singapore passport holders</a>.</li>
  <li>For holiday traffic, see our <a href="/blog/christmas-new-year-2026-causeway-woodlands-tuas-ica-advisory-jb-long-weekends">Christmas and New Year Causeway guide</a>.</li>
</ul>

<h2>Need a Night in Johor Bahru?</h2>
<p>If you would rather cross the day before than race a queue, Pelangi Capsule Hostel is at 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru. A capsule is <strong>RM35 per night</strong>, and a first-time guest booking direct on our website pays <strong>RM30 for the first night</strong>. Check-in is from <strong>2:00 PM</strong>. Payment is in MYR or SGD. <a href="/book">Book direct</a>, see <a href="/rooms">our rooms</a> or <a href="/contact">contact us</a>.</p>

<h2>Sources (checked 28 December 2026)</h2>
` + src + `
`,
		},
		{
			Slug:        zh,
			Title:       "12 月 26 日马来西亚移民局系统故障：往返新山过关要注意什么",
			Excerpt:     "2026 年 12 月 26 日自动通关闸故障约两小时，移民官员改为人工办理。整理已报道的情况，以及元旦过关前的准备。",
			InLanguage:  "zh-CN",
			AlternateEN: en,
			AlternateMS: ms,
			ImageAlt:    "新山苏丹依斯干达大厦关卡鸟瞰，后方为长堤",
			Tags:        []string{"移民局", "长堤", "新山", "过关", "2027"},
			Content: `
<p>2026 年 <strong>12 月 26 日</strong>（星期六），马来西亚移民系统故障，新山往返新加坡的两个陆路关卡大排长龙。系统其后已恢复。如果您打算在元旦期间过关，行程就不要卡得太紧。</p>

<figure class="blog-figure"><img src="` + img + `" alt="新山苏丹依斯干达大厦关卡鸟瞰，后方为长堤" loading="lazy" width="1200" height="675"><figcaption>新山苏丹依斯干达大厦（资料照片，2020 年）。摄影：` + cr + `。</figcaption></figure>

<h2>发生了什么</h2>
<ul>
  <li><strong>开始时间：</strong>移民局总监向马新社表示故障约发生于上午 <strong>9 点 40 分</strong>；引述《星报》的报道则说约 9 点 30 分。</li>
  <li><strong>持续时间：</strong>自动通关闸在<strong>中断两小时</strong>后恢复。</li>
  <li><strong>范围：</strong>全国海陆空关卡，包括长堤的苏丹依斯干达大厦（BSI）和第二通道的苏丹阿布峇卡关卡。各报道对全部 114 个关卡还是几乎全部受影响说法不一。</li>
  <li><strong>受影响系统：</strong>据 Mothership 与 AsiaOne，包括 MyBorderPass、NIISe 和 myIMMs，因此二维码通关受影响。</li>
  <li>移民官员改为人工办理本地和外国旅客。</li>
</ul>
<p>新加坡移民与关卡局在上午 11 点 30 分提醒，兀兰出境车流繁忙，车龙从马来西亚一侧排过来。Mothership 引述当天下午的估计：兀兰往新山需 <strong>80 至 120 分钟</strong>，经大士约 60 至 90 分钟。这只是当天的实时估计，不代表现在的路况。</p>

<h2>尚未确认的事项</h2>
<p>我们读到的报道中，故障原因尚未获得确认。一名柔佛官员称可能是布城移民数据中心出问题，但未经证实。受影响人数也未见官方数字。</p>

<h2>下次过关前：我们的建议</h2>
<ul>
  <li>即使平时用二维码或自动通关闸，也要<strong>带实体护照</strong>。</li>
  <li>赶飞机、火车或长途巴士要<strong>预留充裕时间</strong>。</li>
  <li>带水、手机充饱电、随身带药。</li>
  <li>出发前查看官方消息和关卡实时镜头。</li>
</ul>

<h2>需要在新山过一晚？</h2>
<p>Pelangi Capsule Hostel 位于 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru。胶囊床位<strong>每晚 RM35</strong>；首次入住并在本站直接预订的客人，<strong>首晚 RM30</strong>。<strong>下午 2 点</strong>起办理入住，接受马币和新币。<a href="/book">直接预订</a>、<a href="/rooms">查看房型</a>或<a href="/contact">联络我们</a>。</p>

<h2>资料来源（2026 年 12 月 28 日查证）</h2>
` + src + `
`,
		},
		{
			Slug:        ms,
			Title:       "Gangguan Sistem Imigresen 26 Disember: Apa Pengajaran untuk Pengguna Pusat Pemeriksaan Johor",
			Excerpt:     "Autogate terganggu kira-kira dua jam pada 26 Disember 2026 dan pegawai memproses secara manual. Apa yang dilaporkan dan cara bersedia untuk lintasan Tahun Baharu.",
			InLanguage:  "ms",
			AlternateEN: en,
			AlternateZH: zh,
			ImageAlt:    "Pandangan udara Bangunan Sultan Iskandar di Johor Bahru dengan Tambak Johor di belakang",
			Tags:        []string{"imigresen", "tambak-johor", "bsi", "tahun-baharu", "2027"},
			Content: `
<p>Pada Sabtu, <strong>26 Disember 2026</strong>, sistem imigresen Malaysia terganggu dan barisan panjang terbentuk di kedua-dua laluan darat Johor–Singapura. Sistem telah dipulihkan. Jika anda melintas sempena Tahun Baharu, jangan rancang jadual terlalu rapat.</p>

<figure class="blog-figure"><img src="` + img + `" alt="Pandangan udara Bangunan Sultan Iskandar di Johor Bahru dengan Tambak Johor di belakang" loading="lazy" width="1200" height="675"><figcaption>Bangunan Sultan Iskandar, Johor Bahru (gambar fail, 2020). Foto: ` + cr + `.</figcaption></figure>

<h2>Apa yang Berlaku</h2>
<ul>
  <li><strong>Mula:</strong> Ketua Pengarah Imigresen memberitahu Bernama gangguan berlaku kira-kira <strong>9.40 pagi</strong>; laporan yang memetik The Star menyebut sekitar 9.30 pagi.</li>
  <li><strong>Tempoh:</strong> sistem autogate dipulihkan selepas <strong>gangguan dua jam</strong>.</li>
  <li><strong>Lokasi:</strong> pusat pemeriksaan darat, laut dan udara di seluruh negara, termasuk BSI dan CIQ Sultan Abu Bakar. Laporan berbeza sama ada semua 114 atau hampir semua terjejas.</li>
  <li><strong>Sistem:</strong> MyBorderPass, NIISe dan myIMMs, menurut Mothership dan AsiaOne, lalu pelepasan kod QR terjejas.</li>
  <li>Pegawai memproses pengembara Malaysia dan warga asing secara manual.</li>
</ul>
<p>Punca gangguan belum disahkan dalam laporan yang kami baca.</p>

<h2>Sebelum Melintas: Nasihat Kami</h2>
<ul>
  <li><strong>Bawa pasport fizikal</strong> walaupun biasanya guna kod QR atau autogate.</li>
  <li><strong>Peruntukkan masa lebih</strong> sebelum penerbangan, kereta api atau bas jarak jauh.</li>
  <li>Bawa air, ubat dan cas telefon.</li>
  <li>Semak saluran rasmi dan kamera langsung pusat pemeriksaan sebelum bertolak.</li>
</ul>

<h2>Perlu Bermalam di Johor Bahru?</h2>
<p>Pelangi Capsule Hostel di 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru. Kapsul <strong>RM35 semalam</strong>, dan tetamu kali pertama yang menempah terus di laman web kami membayar <strong>RM30 untuk malam pertama</strong>. Daftar masuk mulai <strong>2:00 petang</strong>. Bayaran dalam MYR atau SGD. <a href="/book">Tempah terus</a>, lihat <a href="/rooms">bilik kami</a> atau <a href="/contact">hubungi kami</a>.</p>

<h2>Sumber (disemak 28 Disember 2026)</h2>
` + src + `
`,
		},
	}
	for i := range posts {
		p := &posts[i]
		p.Date, p.LastModified = "2026-12-28", "2026-12-28"
		p.Category, p.Author, p.ReadTime = "Travel Tips", "Pelangi Capsule Hostel", "3 min read"
		p.FeaturedImage = img
		p.ReadingTimeMinutes = _blogComputeReadingTime(p.Content)
	}
	BlogPosts = append(BlogPosts, posts...)
}
