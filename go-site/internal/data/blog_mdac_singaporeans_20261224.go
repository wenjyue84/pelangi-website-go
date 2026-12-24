package data

// Daily blog 2026-12-24: Singapore passport holders must submit the MDAC from 1 January 2027.
// Sources fetched 2026-12-24: Straits Times report (Daniel Lai) as republished by Asia News Network
// and Yahoo News Singapore (one source, not two), and Goody Feed relaying the same report.
// The AKPS Facebook post of 23 December was not read. BusinessToday returned 403 (unused).
func init() {
	const (
		en  = "singapore-passport-holders-mdac-from-1-january-2027-johor-causeway"
		zh  = "xinjiapo-huzhao-ruma-xu-tian-mdac-2027"
		ms  = "pemegang-pasport-singapura-wajib-isi-mdac-mulai-1-januari-2027"
		img = "/images/blog/singapore-passport-mdac-causeway-january-2027-cover.webp"
		ann = `<a href="https://asianews.network/singapore-passport-holders-must-submit-malaysia-digital-arrival-card-from-jan-1/" target="_blank" rel="noopener">Asia News Network (The Straits Times), 24 December 2026</a>`
		yh  = `<a href="https://sg.news.yahoo.com/singapore-passport-holders-must-submit-123227405.html" target="_blank" rel="noopener">Yahoo News Singapore (The Straits Times), 23 December 2026</a>`
		imi = `<a href="https://www.imi.gov.my/" target="_blank" rel="noopener">Malaysian Immigration Department</a>`
		cr  = `<a href="https://commons.wikimedia.org/wiki/File:Causeway_11.jpg" target="_blank" rel="noopener">Slleong / Wikimedia Commons (CC0)</a>`
	)
	posts := []BlogPost{
		{
			Slug:        en,
			Title:       "Singaporeans Need the Malaysia Arrival Card (MDAC) From 1 January 2027",
			Excerpt:     "Singapore passport holders must submit the MDAC before entering Malaysia from 1 January 2027, including at the Causeway. When to submit, how, and who is exempt. Checked 24 December 2026.",
			InLanguage:  "en",
			AlternateZH: zh,
			AlternateMS: ms,
			ImageAlt:    "The Johor–Singapore Causeway seen across the Johor Strait",
			Tags:        []string{"mdac", "singapore-to-johor-bahru", "causeway", "immigration", "myniise", "2027"},
			Content: `
<p>If you hold a Singapore passport, your trips to Johor Bahru get one extra step from <strong>1 January 2027</strong>. Until now you did not need the Malaysia Digital Arrival Card (MDAC). From New Year's Day you do.</p>

<figure class="blog-figure"><img src="` + img + `" alt="The Johor–Singapore Causeway seen across the Johor Strait" loading="lazy" width="1200" height="632"><figcaption>The Causeway across the Johor Strait (file photo, 2020). Photo: ` + cr + `.</figcaption></figure>

<h2>What Was Announced</h2>
<p>The Malaysia Border Control and Protection Agency at Bangunan Sultan Iskandar (the Johor end of the Causeway) posted the notice on 23 December 2026. As reported by The Straits Times: "With effect from Jan 1, 2027, all Singapore passport holders entering Malaysia through Bangunan Sultan Iskandar or any other designated checkpoint must complete and submit the MDAC prior to arrival."</p>

<h2>When and How to Submit</h2>
<ul>
  <li><strong>When:</strong> within three days before you arrive in Malaysia.</li>
  <li><strong>How:</strong> the <strong>MyNIISe</strong> app (Apple App Store, Google Play or Huawei AppGallery) if your passport has a chip, or the NIISe portal through the ` + imi + ` website, which also takes passports without a chip.</li>
  <li><strong>What is in it:</strong> the updated card has a travel information declaration and a new health declaration.</li>
</ul>
<p>Use the official app or website only. The reports we read do not mention any fee.</p>

<h2>Who Is Exempt</h2>
<ul>
  <li><strong>Malaysian citizens</strong> returning home do not submit it.</li>
  <li><strong>Malaysian permanent residents, long-term pass holders and diplomatic or official passport holders</strong> skip the travel information part but still complete the health declaration.</li>
  <li><strong>Holders of certain border passes</strong> (the Brunei, Thailand and Indonesia arrangements listed in the report) are fully exempt.</li>
</ul>
<p>The reports do not mention any exemption for Singaporeans who cross often, so do not assume day trips are excluded.</p>

<h2>Before Your New Year Trip</h2>
<ul>
  <li>Install the app or open the portal at home, not in the queue.</li>
  <li>Submit for everyone travelling with you, including children. Goody Feed, relaying the same report, says group submission is available.</li>
  <li>Allow extra time in the first days. ICA has also warned of heavy year-end traffic: see our <a href="/blog/christmas-new-year-2026-causeway-woodlands-tuas-ica-advisory-jb-long-weekends">Christmas and New Year Causeway guide</a>.</li>
  <li>Driving a Singapore car? Check the <a href="/blog/jpj-bar-singapore-cars-unpaid-summonses-leaving-malaysia-4-january-2027-jb-drivers">unpaid summons exit rule from 4 January</a>.</li>
  <li>Want the app for autogates and the RTS Link later? Read our <a href="/blog/myniise-register-before-rts-link-opens-bukit-chagar-egates-jb-guide">MyNIISe registration guide</a>.</li>
</ul>

<h2>Still Unclear</h2>
<p>The Home Ministry said on 16 December that the enhanced MDAC would be introduced in phases from 1 January. We have not read the agency's original post or a detailed rollout timetable. Check the ` + imi + ` website again before you set off.</p>

<h2>Staying in Johor Bahru</h2>
<p>Pelangi Capsule Hostel is at 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru. A capsule is <strong>RM35 per night</strong>, and a first-time guest booking direct on our website pays <strong>RM30 for the first night</strong>. Check-in is from <strong>2:00 PM</strong>. Payment is in MYR or SGD. <a href="/book">Book direct</a>, see <a href="/rooms">our rooms</a> or <a href="/contact">contact us</a>.</p>

<h2>Sources (checked 24 December 2026)</h2>
<ul><li>` + ann + `</li><li>` + yh + ` (the same Straits Times report)</li><li><a href="https://goodyfeed.com/singapore-passport-holders-must-submit-malaysia-digital-arrival-card-from-1-january-2027/" target="_blank" rel="noopener">Goody Feed, 24 December 2026</a></li></ul>
<p><small>Entry rules change. This is general information, not immigration advice.</small></p>
`,
		},
		{
			Slug:        zh,
			Title:       "2027 年 1 月 1 日起，新加坡护照持有人入境马来西亚须填 MDAC",
			Excerpt:     "2027 年 1 月 1 日起，持新加坡护照经长堤等关卡入境马来西亚，须事先提交数码入境卡（MDAC）。何时填、怎么填、谁可豁免。查证日期：2026 年 12 月 24 日。",
			InLanguage:  "zh-CN",
			AlternateEN: en,
			AlternateMS: ms,
			ImageAlt:    "隔着柔佛海峡看新柔长堤",
			Tags:        []string{"mdac", "新加坡", "新山", "长堤", "关卡"},
			Content: `
<p>持新加坡护照的朋友注意：<strong>2027 年 1 月 1 日</strong>起，到新山要多做一步。以前不必填马来西亚数码入境卡（MDAC），元旦起必须填。</p>

<figure class="blog-figure"><img src="` + img + `" alt="隔着柔佛海峡看新柔长堤" loading="lazy" width="1200" height="632"><figcaption>柔佛海峡上的新柔长堤（资料照片，2020 年）。摄影：` + cr + `。</figcaption></figure>

<h2>公布内容</h2>
<p>《海峡时报》报道，马来西亚边境管制与保护局（Bangunan Sultan Iskandar，长堤新山端关卡）在 2026 年 12 月 23 日发布通告：2027 年 1 月 1 日起，所有经该关卡或其他指定关卡入境的新加坡护照持有人，抵达前必须填妥并提交 MDAC。</p>

<h2>何时填、怎么填</h2>
<ul>
  <li><strong>时间：</strong>抵达马来西亚前三天内。</li>
  <li><strong>方式：</strong>芯片护照可用 <strong>MyNIISe</strong> 手机应用（Apple App Store、Google Play、Huawei AppGallery）；也可经 ` + imi + ` 网站使用 NIISe 门户，没有芯片的护照也适用。</li>
  <li><strong>内容：</strong>新版包含行程资料申报和新增的健康申报。</li>
</ul>
<p>请只使用官方应用或网站。我们读到的报道没有提到任何收费。</p>

<h2>豁免对象</h2>
<ul>
  <li>回国的<strong>马来西亚公民</strong>不必提交。</li>
  <li><strong>马来西亚永久居民、长期准证持有人、外交或公务护照持有人</strong>免填行程资料，但仍须健康申报。</li>
  <li>报道列出的汶莱、泰国、印尼特定过境证件持有人完全豁免。</li>
</ul>
<p>报道没有提到经常往返的新加坡人可以豁免，别以为当天来回就不用填。</p>

<h2>尚待确认</h2>
<p>内政部 12 月 16 日表示，新版 MDAC 从 1 月 1 日起分阶段推行。我们没有读到关卡机构的原始贴文或详细时间表，出发前请再到官方网站确认。年底长堤车流大，请多预留时间。</p>

<h2>在新山住宿</h2>
<p>Pelangi Capsule Hostel 位于 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru。胶囊床位<strong>每晚 RM35</strong>；首次入住并在本站直接预订的客人，<strong>首晚 RM30</strong>。<strong>下午 2 点</strong>起办理入住，接受马币和新币。<a href="/book">直接预订</a>、<a href="/rooms">查看房型</a>或<a href="/contact">联络我们</a>。</p>

<h2>资料来源（2026 年 12 月 24 日查证）</h2>
<ul><li>` + ann + `</li><li>` + yh + `（同一篇《海峡时报》报道）</li></ul>
<p><small>入境规定可能更改，本文仅供参考。</small></p>
`,
		},
		{
			Slug:        ms,
			Title:       "Pemegang Pasport Singapura Wajib Isi MDAC Mulai 1 Januari 2027",
			Excerpt:     "Mulai 1 Januari 2027, pemegang pasport Singapura mesti menghantar MDAC sebelum masuk ke Malaysia, termasuk melalui Tambak Johor. Bila, cara dan siapa dikecualikan. Disemak 24 Disember 2026.",
			InLanguage:  "ms",
			AlternateEN: en,
			AlternateZH: zh,
			ImageAlt:    "Tambak Johor dilihat merentasi Selat Johor",
			Tags:        []string{"mdac", "singapura", "johor-bahru", "tambak-johor", "imigresen"},
			Content: `
<p>Jika anda memegang pasport Singapura, perjalanan ke Johor Bahru ada satu langkah tambahan mulai <strong>1 Januari 2027</strong>. Sebelum ini anda tidak perlu mengisi Kad Ketibaan Digital Malaysia (MDAC). Mulai Tahun Baharu, anda perlu.</p>

<figure class="blog-figure"><img src="` + img + `" alt="Tambak Johor dilihat merentasi Selat Johor" loading="lazy" width="1200" height="632"><figcaption>Tambak Johor merentasi Selat Johor (gambar fail, 2020). Foto: ` + cr + `.</figcaption></figure>

<h2>Apa yang Diumumkan</h2>
<p>Menurut The Straits Times, Agensi Kawalan dan Perlindungan Sempadan Malaysia di Bangunan Sultan Iskandar memaklumkan pada 23 Disember 2026 bahawa mulai 1 Januari 2027, semua pemegang pasport Singapura yang masuk melalui BSI atau mana-mana pintu masuk yang ditetapkan mesti mengisi dan menghantar MDAC sebelum tiba.</p>

<h2>Bila dan Cara Menghantar</h2>
<ul>
  <li><strong>Bila:</strong> dalam tempoh tiga hari sebelum tiba di Malaysia.</li>
  <li><strong>Cara:</strong> aplikasi <strong>MyNIISe</strong> (Apple App Store, Google Play, Huawei AppGallery) untuk pasport bercip, atau portal NIISe melalui laman web ` + imi + `, termasuk untuk pasport tanpa cip.</li>
  <li><strong>Kandungan:</strong> pengisytiharan maklumat perjalanan dan pengisytiharan kesihatan yang baharu.</li>
</ul>
<p>Gunakan aplikasi atau laman rasmi sahaja. Laporan yang kami baca tidak menyebut sebarang bayaran.</p>

<h2>Siapa Dikecualikan</h2>
<ul>
  <li><strong>Warganegara Malaysia</strong> yang pulang tidak perlu menghantarnya.</li>
  <li><strong>Penduduk tetap Malaysia, pemegang pas jangka panjang serta pemegang pasport diplomatik atau rasmi</strong> tidak perlu bahagian maklumat perjalanan, tetapi tetap perlu pengisytiharan kesihatan.</li>
  <li>Pemegang pas sempadan tertentu (Brunei, Thailand dan Indonesia) seperti dalam laporan dikecualikan sepenuhnya.</li>
</ul>
<p>Laporan tidak menyebut pengecualian bagi warga Singapura yang kerap berulang-alik.</p>

<h2>Belum Jelas</h2>
<p>Kementerian Dalam Negeri menyatakan pada 16 Disember bahawa MDAC yang dipertingkatkan akan dilaksanakan secara berfasa mulai 1 Januari. Kami belum membaca hantaran asal agensi atau jadual terperinci. Semak laman rasmi sebelum bertolak.</p>

<h2>Menginap di Johor Bahru</h2>
<p>Pelangi Capsule Hostel terletak di 26A Jalan Perang, Taman Pelangi, 80400 Johor Bahru. Kapsul berharga <strong>RM35 semalam</strong>, dan tetamu kali pertama yang menempah terus di laman web kami membayar <strong>RM30 untuk malam pertama</strong>. Daftar masuk dari <strong>2:00 petang</strong>. Bayaran dalam MYR atau SGD. <a href="/book">Tempah terus</a>, lihat <a href="/rooms">bilik kami</a> atau <a href="/contact">hubungi kami</a>.</p>

<h2>Sumber (disemak 24 Disember 2026)</h2>
<ul><li>` + ann + `</li><li>` + yh + ` (laporan The Straits Times yang sama)</li></ul>
<p><small>Peraturan kemasukan boleh berubah. Maklumat umum sahaja.</small></p>
`,
		},
	}
	for i := range posts {
		p := &posts[i]
		p.Date, p.LastModified = "2026-12-24", "2026-12-24"
		p.Category, p.Author, p.ReadTime = "Travel Tips", "Pelangi Capsule Hostel", "3 min read"
		p.FeaturedImage = img
		p.ReadingTimeMinutes = _blogComputeReadingTime(p.Content)
	}
	BlogPosts = append(BlogPosts, posts...)
}
