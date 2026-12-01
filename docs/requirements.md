# Gereksinim Matrisi — Smart Campaign Composer

**Belge durumu:** Faz 6 kapandı (2026-12-01, tag `faz-6`). Faz 1–6 kapanış kayıtları §8'de. **Kararlar:** Y1–Y25 önerilen varsayımlarla kabul edildi (§4, "Karar" sütunu); bu kararlara bağlı R satırları güncellendi. §5'teki kapsam ayrımı (MVP / Bonus / Kapsam dışı) ve bonus sırası da kabul edildi. Faz 1 kapanış notları (ton, tarih/son gün, abonelikten çıkma satırı, R48b, Durum sütunu) işlendi. İkinci bağımsız kontrolün bulguları (A61 ve A63 hariç) eklendi (§7).

**Kaynaklar:** [case-brief.md](case-brief.md). **C** = §1 case dokümanı; **B** = §2 aday beklentileri, §3 proje kısıtları ve §4 Faz 1 kapanış notları.

**Nasıl doğrulandı:**

- Case metni, artifact sayfasından çıkarılan metinle kelime kelime karşılaştırıldı; yalnızca biçim farkı var.
- Aynı kaynaklardan iki kez bağımsız gereksinim çıkarımı yaptırılıp bu matrisle karşılaştırıldı (§7). İkincisinde ajan yalnızca case-brief §1–§3'ü gördü ve hiç araç kullanmadı.
- Claude API ile ilgili olgular (structured outputs kısıtları, 400 döndüren parametreler, `refusal`) güncel claude-api referansından (2026-11) alındı.
- ID kontrolü: R1–R61 ve Y1–Y25 boşluksuz ve tekil; tablo sütunları tutarlı.

Bu belge kod ya da mimari seçimi içermez. Mimari ve teknik kararlar Faz 2'de başladı; D17–D31 Faz 3–5'te eklendi: [architecture.md](architecture.md), [DECISIONS.md](../DECISIONS.md). Burada "Faz 2'de" diye bırakılan dört nokta (R9e, R19c, R21b, R28c) ilgili kararlara bağlandı.

## Gösterim

- ID'ler süreklidir (R1–R61). Yeni ID'ler sona eklenir, numaralar kaydırılmaz; bu yüzden R61 1.6'da durur. Alan başlıkları yalnızca okunabilirlik için var. Tür: F = fonksiyonel, NF = fonksiyonel olmayan.
- Kaynak: `C §bölüm`, `B §bölüm`, `T` (dayanağı parantezde).
- Bayrak: ◆ = yalnızca B'de var, C'de açıkça yok. ◐ = C'de var, B kabul kriterini genişletiyor (genişleyen alt madde ◆ ile işaretli).
- **Kalın** sayılar case'ten birebir. Diğer eşikler önerimdi ve Faz 2'de aynen kabul edildi (D15); değişirse DECISIONS.md'de gerekçesiyle yazılır.
- Öncelik: MVP / Bonus / Kapsam dışı (§5'te kabul edildi, 2026-11-28).
- Durum: başlangıçta hep "açık"; faz kapanışlarında güncellenir. "yapılmadı": bilinçli olarak kapsam dışı bırakıldı; README'de geliştirme fırsatı. "kısmi": alt maddelerin bir kısmı bir test ya da komutla doğrulandı (hangileri olduğu §8'deki kapanış kaydında). "tamam" yalnızca kabul kriterlerinin tamamı bir test ya da komutla doğrulandığında yazılır.

## 1. Gereksinim matrisi

### 1.1 Kampanya ve kitle

| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
|---|---|---|---|---|---|---|---|
| R1 | F | Pazarlamacı doğal dille brief yazıp kampanya taslağı oluşturur; kampanyalar listelenir | 10–2.000 karakterlik brief kabul edilir; boş, yalnız boşluk ya da 2.000'i aşan brief → 422 ve alanın altında Türkçe hata; geçerli brief ile `draft` kampanya oluşur ve listede durumuyla görünür; sayfa yenilenince kampanya URL'den geri yüklenir | C §İş bağlamı, §Kullanıcı akışı | | MVP | tamam |
| R2 | F | Claude, brief'ten yapılandırılmış (JSON) segment kuralı üretir | (a) Çıktı sürümlü segment şemasına uyar (R24); (b) örnek brief → `şehir = İstanbul` ∧ son **30** günde sepete ekleme ≥ 1 ∧ son 30 günde satın alma = 0 (Y2); mock ile otomatik test, gerçek modelle R59; (c) brief'in kurala dökülemeyen kısımları ayrı bir `unmapped` listesinde döner, sessizce düşürülmez (düşürmek kitleyi genişletir); liste boş değilse UI uyarır ve onaydan önce açık kabul ister (fikstür testi); (d) anlamsız ya da yalnız emojiden oluşan brief'te kural üretilmez, kullanıcıya açıklama döner; (e) segment adımı stream gerektirmez | C §Akış-1, §AI; (c) T (B §Güvenilirlik: "AI çıktılarının doğruluğu") | ◐ | MVP | tamam |
| R3 | F | Segment kuralı backend'de doğrulanır; LLM çıktısı SQL olarak çalıştırılmaz | (a) Beyaz liste dışı alan/operatör, tip uyuşmazlığı ya da aralık dışı değer (ör. gün 1–365 dışı) → `SEGMENT_INVALID` + alan bazlı hata listesi; sorgu hiç çalışmaz; (b) SQL yalnızca doğrulanmış kuraldan, parametreli sorguyla kurulur: `'; DROP TABLE users;--` gibi değerler literal işlenir, test sonrası şema ve satır sayıları değişmez; (c) karmaşıklık sınırı: ≤ 20 koşul, ≤ 50 değerli listeler, iç içe yapı Y3'e göre; (d) koşulsuz (boş) kural reddedilir; (e) tüm tabanın %50'sinden fazlasını kapsayan kural UI'da uyarı üretir; (f) kural, zaman için yalnızca göreli süre (gün) kabul eder; mutlak tarih içeren kural reddedilir (model bugünün tarihini bilmez); zaman pencereleri testlerde sabit saatle doğrulanır | C §Kitle, §AI; (f) T (§7) | | MVP | tamam |
| R4 | F | Arayüz kaç kişiye gideceğini gösterir | (a) Segment eşleşmesi, kanal bazında erişilebilir sayı (izinli + geçerli iletişim bilgisi, adres tekilleştirmesi sonrası) ve hariç tutulanlar (neden kırılımıyla) gösterilir; (b) gösterilen sayılar aynı kural için doğrudan SQL COUNT ile birebir eşit (entegrasyon testi); ayrıca örnek brief'in sayısı elle yazılmış bir referans SQL sorgusuyla karşılaştırılır (golden test; çevirici kendi kendini doğrulamasın); (c) veri değişmediyse gönderimde oluşan mesaj sayısı = onayda gösterilen erişilebilir sayı (Y5); (d) 5.000 kullanıcıda sayım ≤ 1 sn; (e) erişilebilir kitle 0 ise onay ve gönderim engellenir (API 4xx), UI nedenini açıklar; (f) kanal seçimi: varsayılan iki kanal, LLM brief'ten kanal tercihi önerebilir, pazarlamacı kanalları açıp kapatır; kapalı kanalda mesaj oluşmaz, sayılar buna göre güncellenir (Y6) | C §Akış-1, §Kitle; (b) golden test ve (e) onay engeli: T (§7) | | MVP | tamam |
| R5 | F | Segment insan-okunur gösterilir ve düzeltilebilir | (a) Kural Türkçe koşul listesi olarak gösterilir (ör. "Şehir: İstanbul", "Son 30 günde sepete ekleme: en az 1", "Son 30 günde satın alma: yok"); bu metin LLM'in serbest açıklamasından değil, doğrulanmış kuraldan üretilir (test: mock kuralda `Ankara`, açıklamada "İstanbul" → UI "Ankara" gösterir); (b) brief düzenlenip kural yeniden üretilebilir, sayı kendiliğinden güncellenir; (c) mevcut koşulların değerleri (ör. şehir, gün sayısı) formla düzeltilebilir, sonuç aynı backend doğrulayıcısından geçer (Y7) | C §İş bağlamı ("son kararı insanın verdiği"), §Akış-3; T | | MVP | tamam |
| R6 | F | İzni olmayan kullanıcıya o kanaldan mesaj gönderilmez | (a) Kanal izni ya da o kanal için geçerli iletişim bilgisi olmayan alıcıya o kanalda mesaj oluşmaz; sayımda "hariç" görünür; (b) izin filtresi LLM'den bağımsızdır: kural izin alanlarına referans veremez, filtreyi sunucu her sorguya zorunlu ekler; (c) izin gönderim anında yeniden kontrol edilir; arada izni kalkan alıcı `skipped` (neden: izin) olur; (d) test: seed'de izinsiz olduğu bilinen alıcılara mock provider kaydında 0 mesaj; (e) izin değeri boş ya da bilinmiyorsa alıcı izinsiz sayılır (varsayılan ret); seed'de böyle kayıtlar var ve test bunu doğrular | C §Kitle; (b, c) T; (e) T (§7) | | MVP | tamam |

### 1.2 İçerik

| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
|---|---|---|---|---|---|---|---|
| R7 | F | SMS ve e-posta içeriği Claude ile üretilir ve ekrana stream edilir | (a) Brief ve segment özetinden SMS metni, e-posta konusu ve gövdesi üretilir; (b) içerik parça parça akar: mock ile ilk parça ≤ 1 sn ve ≥ 5 ara güncelleme (bileşen testi); ilk parça gelene kadar UI "hazırlanıyor" durumunu gösterir, askıda görünmez; gerçek modelde zaman aşımları R26a'ya göre; (c) akış bitince tam çıktı doğrulanır (R24, Y12); akan metin yalnızca önizlemedir, kaydedilen ve onaylanabilen yalnızca doğrulanmış sonuçtur; doğrulama başarısızsa akan taslak görünür biçimde hata durumuyla değiştirilir; (d) akış ortasında hata ya da kopma → yarım içerik kaydedilmez, UI hata ve "Tekrar dene" gösterir, kampanya önceki tutarlı durumunda kalır (Y13); (e) stream, tarayıcının kullandığı adres üzerinden (compose'taki ters proxy dahil) tamponlanmadan akar: `curl -N` ile olaylar tek tek gelir; (f) ◆ brief'teki ton talimatı (örnek brief'te "Samimi ama kısa olsun") içerik prompt'una açık bir talimat olarak taşınır; test: mock LLM'e giden istekte ton ifadesi yer alır; ton otomatik ölçülmez, onay ekranında brief içerikle birlikte görünür ve son kontrol insan onayındadır (R13) | C §Akış-2, §AI; (f) C §Kullanıcı akışı (örnek brief), ◆ B §Faz 1 kapanış notları | ◐ | MVP | tamam |
| R8 | F | SMS en fazla **160** karakter | (a) Render edilmiş SMS ≤ 160 karakter (kişiselleştirme dahil, Y4); aşan içerik kaydedilemez ve onaylanamaz (422 `SMS_TOO_LONG`); (b) sayım birimi Y4'e göre; frontend sayacı ile backend doğrulayıcı ortak test vektörlerinde (Türkçe karakter, emoji, GSM genişletilmiş karakterler) aynı sonucu verir; ör. 160 × "ş" geçer, 161 × "ş" kalır (Go `len()` bayt, JS `.length` UTF-16 birimi saydığı için ikisi de doğrudan kullanılmaz); (c) LLM limiti aşarsa onarım döngüsü çalışır (R25); (d) UI kalan karakteri gösterir, aşımda uyarır ve onayı pasif yapar; (e) GSM-7/UCS-2 kodlaması ve SMS parça sayısı bilgi olarak gösterilir; (f) yapılandırılabilir sabit SMS altbilgisi (ör. ret metni; varsayılan boş) 160 sayımına dahildir (Y25) | C §İçerik; (b, e, f) T | | MVP (e: Bonus) | tamam |
| R9 | F | E-posta konusu en fazla **80** karakter; gövde sınırlı | (a) Konu 1–80 karakter (aynı sayım kuralı, render sonrası); (b) gövde boş olamaz ve ≤ 5.000 karakter; (c) gövde biçimi Y14'e göre; (d) ihlalde 422 + alan bazlı hata; (e) ◆ abonelikten çıkma satırını LLM üretmez: sistem, render sırasında gövdenin sonuna alıcının dilindeki sabit şablonla (D30) ekler (bağlantı biçimi D15); satır düzenlenebilir gövdeye ve 5.000 karakter sınırına dahil değildir, önizlemede salt-okunur görünür; test: render edilen her e-postada satır tam bir kez ve en sonda yer alır; LLM çıktısı benzer bir ifade içerirse uyarı | C §İçerik; (b, c) T; (e) B §Faz 1 kapanış notları | ◐ | MVP | tamam |
| R10 | F | `{{first_name}}` gibi kişiselleştirme değişkenleri desteklenir | (a) Beyaz listedeki değişkenler desteklenir (Y15); (b) liste dışı (`{{phone}}`) ya da bozuk sözdizimli (`{{first_name}`) değişken doğrulamada hata verir; (c) render tek geçişlidir: alıcı verisindeki `{{…}}` yeniden yorumlanmaz; (d) boş değerde tanımlı geri dönüş metni kullanılır; (e) render sonrası kanal limitleri korunur (Y4): 40 karakterlik bir `first_name` ile bile SMS 160'ı, konu 80'i aşmaz; (f) önizleme, seçilen bir seed alıcısıyla render edilmiş hali gösterir; (g) gönderilen hiçbir mesajda `{{`, `<no value>` (Go şablon varsayılanı) ya da `null` geçmez | C §İçerik; (b–f) T | | MVP | tamam |
| R11 | F | Pazarlamacı önizler ve gerekirse düzenler | (a) SMS, konu ve gövde düzenlenebilir; (b) her kayıtta R8–R10 doğrulayıcıları sunucuda çalışır, geçersizse 422 + alan bazlı Türkçe hata; UI atlanıp doğrudan API'ye gönderilen 161 karakterlik SMS de 422 alır; (c) her düzenleme yeni içerik sürümü oluşturur; LLM'in ürettiği ilk sürüm saklanır | C §Akış-3; (c) T | | MVP | tamam |
| R12 | F | AI içeriğinin doğruluk kontrolleri | (a) Brief'te geçmeyen yüzde ya da tutar içerikte geçerse uyarı (ör. brief %30, içerik %50); mock fikstürüyle test; (b) brief'te olmayan kupon kodu, URL, tarih ya da son gün ifadesi uydurulmaz (ör. "31 Aralık'a kadar", "31.12", "son 3 gün", "bu hafta sonuna kadar"); tespit edilirse uyarı, brief'te aynı ifade geçiyorsa uyarı yok; her biçim için fikstür testi (Y16); (c) uyarılar onayı engellemez ama onaydan önce açıkça kabul edilmeleri gerekir ("Uyarıları gördüm"); kabul, onay kaydında saklanır (son karar insanda); (d) brief'teki teklif (ör. %30 indirim) içerikte geçmiyorsa uyarı (mock fikstürüyle test) | B §Güvenilirlik ("AI çıktılarının doğruluğu"); (b) tarih/son gün: B §Faz 1 kapanış notları; (d) T (§7) | ◆ | MVP | tamam |
| R13 | F | İnsan onayı olmadan gönderim yok; onay sürümü kilitler | (a) Yalnızca geçerli segment ve geçerli içerikle `approved` durumuna geçilir; (b) onay, kural ve içerik sürümünü kilitler (içerik özeti/hash saklanır); onaydan sonra düzenleme onayı düşürür (yeniden onay gerekir), gönderim başladıktan sonra düzenleme 409; (c) onaysız kampanyada gönderim isteği 409; (d) gönderilen her mesaj onaylanan sürümden render edilir (test: hash eşitliği); (e) onay kaydı: zaman ve onaylayan (Y1); (f) onay ve gönderim iki ayrı eylemdir: "Onayla" kilitler, "Gönder" kuyruğa alır (Y17); (g) yumuşak uyarılar (R2c, R3e, R12) gerekçeli kabulle geçilebilir ve kaydedilir; sert kurallar (160/80, izin, şema, boş kural) hiçbir koşulda geçilemez | C §İş bağlamı, §Akış-3 | | MVP | tamam |

### 1.3 Gönderim

| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
|---|---|---|---|---|---|---|---|
| R14 | F | Gönderim asenkron kuyrukla yapılır | (a) Gönderim isteği 5.000 alıcıda ≤ 500 ms içinde 202 döner; (b) mesajlar kalıcı kuyruktan arka plan worker'larıyla işlenir; (c) ◆ API ya da worker yeniden başlasa da bekleyen mesaj kaybolmaz (R35); (d) gönderim yalnızca yapılandırılmış mock provider adresine yapılır; kodda gerçek bir SMS/e-posta sağlayıcı istemcisi yoktur | C §Gönderim, §Akış-4; (c) B §Güvenilirlik; (d) C §Kullanıcı akışı ("Gerçek kimseye mesaj gitmez"), T (§7) | ◐ | MVP | tamam |
| R15 | F | Kanal başına saniyede en fazla **100** mesaj | (a) Kanal başına sağlayıcı çağrısı (retry'lar dahil) herhangi bir kayan 1 sn pencerede ≤ 100; gönderici zaman damgalarıyla ölçülür, mock provider kaydıyla çapraz kontrol edilir; hata enjeksiyonu kapalıyken mock'un kendi hız sınırından gelen 429 sayısı 0; (b) limit tüm kampanyalar ve worker örnekleri için ortak (Y10): aynı anda 2 kampanya çalışırken de kanal toplamı ≤ 100/sn; (c) hata enjeksiyonu kapalıyken 2.000 mesajlık kanal ortalama ≥ 80 msg/sn ile tamamlanır (limitleyici gereksiz tutucu değil); (d) limit env ile yapılandırılır, testler düşük limitle de koşabilir | C §Gönderim; (b–d) T | | MVP | tamam |
| R16 | F | Aynı kişiye aynı mesaj iki kez gitmez | (a) (kampanya, alıcı, kanal) için DB tekil kısıtı; aynı kampanya ve kanalda aynı normalize adrese tek mesaj (Y8); (b) her mesaj sabit bir idempotency anahtarıyla gönderilir; aynı iş N kez yeniden işlense de sağlayıcı kabul kaydında 1 kez görünür (Y9); (c) hata enjeksiyonlu (5xx, 429, kabul-sonrası zaman aşımı) ve çökme testlerinde sağlayıcıdaki yinelenen mesaj sayısı 0; (d) ◆ aynı kampanyaya 10 paralel "gönder" isteği → tek gönderim çalışması | C §Gönderim; (d) B §Güvenilirlik | ◐ | MVP | tamam |
| R17 | F | Retry stratejisi | (a) Geçici hatalar (5xx, 429, zaman aşımı, bağlantı hatası) üstel geri çekilme + ±%20 jitter ile yeniden denenir (öneri: taban 2 sn, ×2, tavan 60 sn, en fazla 6 deneme → yaklaşık 50–75 sn'lik ufuk); (b) 429'da `Retry-After` dolmadan yeniden denenmez (Y11); ilk denemeden itibaren toplam bekleme 5 dk'yı aşacaksa mesaj `failed(exhausted)` olur (D4); (c) kalıcı hatalar (400/422, ör. geçersiz numara) denenmez → `failed` + neden kodu; (d) deneme sayısı ve son hata mesaj bazında saklanır; (e) azami denemeden sonra `failed` (dead-letter) ve dashboard'da görünür; (f) test: "N kez hata (bağlantı hataları dahil), sonra başarı" → `sent` ve deneme = N+1; "sürekli hata" → 6 denemede `failed`; (g) geri çekilmede bekleyen mesaj diğer mesajları bekletmez (head-of-line blocking yok) | C §Gönderim ("Retry stratejisini sen tasarla"), §Kaynaklar | | MVP | tamam |
| R18 | F | Mock SMS/e-posta provider gerçek bir servisi taklit eder; hata, gecikme ve 429 döndürür | (a) Compose'ta ayrı servis; (b) env ile yapılandırılır: 5xx oranı, gecikme aralığı, 429 oranı (`Retry-After` ile), kabul-sonrası zaman aşımı oranı, kendi hız sınırı; (c) sabit tohumla deterministik mod: testler tekrarlanabilir; (d) idempotency anahtarına göre tekilleştirir; 30 sn içinde tamamlanmayan rezervasyonu düşürür (D3); (e) inceleme endpoint'i: alınan mesajlar, kanal bazında saniyelik histogram, yineleme sayısı; (f) varsayılan compose ayarı "zaman zaman" hata üretir (öneri: %5 5xx, %3 429, %1 kabul-sonrası zaman aşımı, 50–500 ms gecikme) | C §Kaynaklar; (c–f) T | | MVP | tamam |
| R19 | F | Birkaç bin kullanıcılık sahte seed | (a) ≥ 5.000 kullanıcı; alanlar: ad, soyad, e-posta, telefon (E.164), şehir, dil, kanal izinleri (SMS/e-posta), zaman damgalı alışveriş geçmişi (sepete ekleme ve satın alma olayları); (b) deterministik (sabit tohum) ve idempotent (ikinci `up` kopya üretmez); (c) zaman damgaları seed anına göre göreli: proje hangi gün çalıştırılırsa çalıştırılsın, kalıcı volume ile seed'den haftalar sonra açıldığında da örnek brief sonuç verir (mekanizma D11: her açılışta zaman damgaları kaydırılır); (d) örnek brief'in erişilebilir kitlesi 100–1.000 kişi; (e) uç durumlar: yalnız SMS izni, yalnız e-posta izni, hiç izin yok, izin değeri boş kayıtlar (R6e), boş ad, uzun ad, Türkçe karakterli adlar, eksik ya da geçersiz telefon, iletişim adresini paylaşan kayıtlar; (f) gerçek kişi verisi yok: e-postalar ayrılmış alan adlarında (`example.com`), telefonlar kurgusal | C §Kaynaklar; (b–f) T | | MVP | tamam |

### 1.4 Takip

| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
|---|---|---|---|---|---|---|---|
| R20 | F | Dashboard gönderim durumunu canlı gösterir | (a) Kampanya ve kanal bazında: toplam, kuyrukta, gönderiliyor, gönderildi, başarısız, atlandı, yeniden denenecek; ilerleme ve anlık hız (msg/sn); (b) sayfa yenilemeden güncellenir, durum değişikliği UI'a ≤ 2 sn içinde yansır; (c) her an gönderildi + başarısız + atlandı + bekleyen = toplam; (d) ◆ bağlantı koparsa (ör. backend yeniden başlatma) UI kendiliğinden yeniden bağlanır ve backend döndükten sonra ≤ 5 sn içinde doğru sayılara döner; (e) bitişte `completed` / `completed_with_failures` ve başarısızlık nedenlerinin kırılımı görünür | C §Akış-5, §Takip; (d) B §Güvenilirlik | ◐ | MVP | tamam |
| R21 | F | Canlı gönderim durumu endpoint'i | (a) Kampanya durum/istatistik JSON endpoint'i; (b) canlı akış endpoint'i (SSE, D7): bağlanan istemci önce güncel anlık görüntüyü, sonra değişiklikleri alır; (c) olmayan kampanya → 404; (d) endpoint'ler örnek istek/yanıtla dokümante (`docs/api.md` ya da OpenAPI) | C §Takip; (b–d) T | | MVP | tamam |
| R22 | F | Metrics endpoint'i | (a) `GET /metrics` Prometheus metin formatında 200 (API ve worker için); (b) en az: kanal × durum gönderim sayaçları, sağlayıcı yanıt kodu sayaçları, retry sayacı, kuyruk derinliği, LLM çağrı sayısı / gecikme / doğrulama hatası; (c) test kampanyası sonrası sayaçlar DB sayılarıyla eşleşir (Y20) | C §Takip; (b, c) T | | MVP | tamam |
| R23 | F | Health check endpoint'leri | (a) Liveness: süreç ayaktaysa 200; (b) readiness: DB (ve kuyruk) erişilemezken ≤ 5 sn içinde 503, erişilince 200; (c) compose healthcheck'leri bu endpoint'leri kullanır; worker ve mock provider dahil her serviste healthcheck var | C §Takip; (a–c) T | | MVP | tamam |

### 1.5 LLM entegrasyonu

| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
|---|---|---|---|---|---|---|---|
| R24 | F | Claude çıktısı yapılandırılmış JSON'dur ve backend'de kontrol edilir | (a) Segment ve içerik çıktıları sürümlü JSON şemasıyla doğrulanır: zorunlu alanlar, tipler, enum'lar, bilinmeyen alan yok; (b) şu sınıfların her biri için tanımlı davranış ve mock fikstürlü test: bozuk JSON, kesilmiş çıktı (`stop_reason: max_tokens`), reddetme (`stop_reason: refusal`), markdown çitli JSON, JSON dışı ek metin, boş yanıt, şemaya uyan ama iş kuralını ihlal eden çıktı; (c) doğrulanmamış çıktı asla "geçerli" kaydedilmez; ham çıktı denetim için saklanır (R32) | C §AI ("Doğrulama") | | MVP | tamam |
| R25 | F | Geçersiz çıktıda kontrollü onarım | (a) Doğrulama hatasında hatalar modele geri beslenerek en fazla 2 yeniden deneme; (b) mock "önce geçersiz, sonra geçerli" → başarı, deneme sayısı kayıtlı; (c) "hep geçersiz" → 3. denemeden sonra `LLM_OUTPUT_INVALID`; kampanya tutarlı durumda, UI'da Türkçe hata, "Tekrar dene" ve içeriği elle yazma yolu | C §AI ("çıktısını güvenilir hale getirmeni bekliyoruz"); mekanizma T | | MVP | tamam |
| R26 | NF | LLM API hatalarına dayanıklılık | (a) Zaman aşımları tanımlı (öneri: segment 30 sn; içerik ilk parça 20 sn, parçalar arası boşta kalma 15 sn, toplam 90 sn); (b) 429 / 529 (overloaded) / 5xx / bağlantı hatasında sınırlı yeniden deneme (≤ 2, üstel + jitter, `retry-after`'a uyar); SDK'nın kendi yeniden denemeleriyle çarpılmaz, toplam deneme üst sınırı tanımlı; (c) `refusal` yeniden denenmez; `max_tokens` geçersiz çıktı sayılır, kısmi çıktı kullanılmaz; (d) 400/401/402/403 denenmez → Türkçe hata; mock'a sessizce geçilmez; (e) istemci bağlantıyı keserse üst akış çağrısı iptal edilir; (f) her hata sınıfı mock ile test edilir; kullanıcıya teknik ayrıntı sızdırmayan Türkçe mesaj gösterilir | B §Güvenilirlik ("hata durumları, retry mekanizmaları") | ◆ | MVP | tamam |
| R27 | F | Testler gerçek API key olmadan mock LLM ile çalışır | (a) `ANTHROPIC_API_KEY` tanımsızken `make test` geçer; (b) testler Anthropic API'ye ağ çağrısı yapmaz (dış ağ çağrısı testi başarısız kılar); (c) mock senaryoları: geçerli, bozuk JSON, şema ihlali, limit aşımı, bilinmeyen değişken, enjeksiyon denemesi, yavaş stream, stream ortasında hata, 429/529, `refusal`, `max_tokens` | C §AI ("Test edilebilirlik"); B §Test | | MVP | tamam |
| R28 | NF | Gerçek Claude yapılandırması ve canlı doğrulanamayan yolun güvenceye alınması | (a) Key `.env` → `ANTHROPIC_API_KEY`; `.env.example` repoda, `.env` git dışında; (b) sağlayıcı seçimi Y21'e göre; (c) model kimliği env ile yapılandırılır (varsayılan `claude-opus-5-5`, env ile değiştirilebilir; D6); (d) key loglara, hata yanıtlarına ve frontend'e asla çıkmaz (log redaksiyon testi; frontend derleme çıktısında key deseni taraması 0 eşleşme); (e) gerçek istemci, Messages API'nin dokümante istek biçimini ve SSE olay dizisini (message_start → content_block_delta … → message_stop; akış ortası `error`, `max_tokens`, `refusal` dahil) üreten yerel sahte sunucuya karşı sözleşme testinden geçer; golden request testi, istekte güncel modellerde 400 döndüren alanların (sampling parametreleri, assistant prefill, zorunlu `tool_choice`, kapatılmış thinking) ve şemada desteklenmeyen kısıtların (`maxLength`, `minimum`, özyineleme) olmadığını doğrular; (f) key varsa koşan tek komutluk canlı smoke test hazır (ör. `make smoke-live`; bizde koşulamaz, README'de belirtilir); (g) UI aktif sağlayıcıyı (Mock / Claude) gösterir | C §Kaynaklar; (b–g) T (B §Kısıtlar: key yok) | ◐ | MVP | tamam |
| R29 | F | Key yokken anlamlı demo (mock LLM davranışı) | (a) Key yokken compose'ta uçtan uca akış çalışır; (b) demo mock'u brief'ten şehir / gün / indirim / kanal ipuçlarını çıkarıp R24 şemasına uyan kural ve içerik üretir; örnek brief için beklenen kural birebir; (c) içerik ≥ 5 parçada, yapılandırılabilir gecikmeyle akar; (d) hata senaryoları (geçersiz JSON, limit aşımı, `refusal` vb.) env ya da geliştirici ayarıyla seçilebilir; değerlendirici doğrulamayı ve onarımı canlı görebilir (fikstürler testlerde zaten var); (e) demo mock'u tanımadığı brief'te kural uydurmaz, "mock bu brief'i yorumlayamadı" uyarısı döner; README mock'un sınırlarını yazar | C §Kaynaklar ("mock bir LLM ile çalışabilir"); B §Kısıtlar; T; (e) T (§7) | ◐ | MVP | tamam |
| R30 | NF | AI çıktısının güvenli işlenmesi | (a) LLM çıktısı yalnızca şema üzerinden yorumlanır; hiçbir alanı kod, SQL ya da şablon ifadesi olarak çalıştırılmaz; (b) LLM içeriği ve alıcı verileri UI'da metin olarak render edilir (`v-html` yok): `<script>` ya da `<img onerror>` içeren içerik veya alıcı adı metin olarak görünür, çalışmaz (frontend testi); (c) brief'teki "izinsizlere de gönder", "herkese gönder" gibi talimatlar izin filtresini ve boş kural yasağını aşamaz (test); (d) LLM'e alıcı kişisel verisi gitmez: istek yalnızca brief, şema ve izinli değer listelerini içerir (test: mock'a giden istekte seed e-posta/telefonları yok) | B §Güvenilirlik ("güvenli işlenmesi"); (c) C §Kitle; (d) T | ◆ | MVP | tamam |
| R31 | F | Segment değerleri kanonik listeye eşlenir (Türkçe büyük/küçük harf) | "istanbul", "İstanbul", "ISTANBUL" aynı kanonik değere eşlenir; listede olmayan değer ("Istanbull") doğrulama hatası ya da uyarısı verir; karşılaştırmalar dilden bağımsız büyük/küçük harf dönüşümüne dayanmaz (İ/ı sorunu) | T (R3 + B "AI çıktılarının doğruluğu") | ◆ | MVP | tamam |
| R32 | NF | LLM çağrılarının izlenebilirliği, prompt sürümleme | (a) Her çağrı için kayıt: kampanya, adım, prompt sürümü, model, gecikme, token kullanımı, deneme sayısı, sonuç sınıfı, ham çıktı; (b) R22'deki LLM metrikleri; (c) kayıtlarda key yok; (d) kampanya detayında "AI ne üretti / ne doğrulandı" görünümü | T (C §Değerlendirme: LLM %25; B §Mimari: sürdürülebilirlik) | | MVP (d: Bonus) | tamam |

### 1.6 Fonksiyonel olmayan

| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
|---|---|---|---|---|---|---|---|
| R33 | NF | Eşzamanlı işlemler ve tekrar eden istekler | (a) Yan etkili POST'lar (oluştur, onayla, gönder) `Idempotency-Key` destekler: aynı anahtar + aynı gövde → aynı yanıt, yeni yan etki yok; aynı anahtar + farklı gövde → 422; (b) durum geçişleri atomik: aynı kampanyaya 20 paralel "gönder" → 1 geçiş, diğerleri 409 ya da aynı idempotent yanıt; (c) içerik düzenlemede iyimser kilit (sürüm/ETag): eski sürümle kayıt → 409; (d) kampanya başına aynı anda tek üretim, ikinci istek 409; (e) eşzamanlılık testleri race detector ile koşar | B §Güvenilirlik ("eşzamanlı işlemler ve tekrar eden istekler") | ◆ | MVP | tamam |
| R34 | NF | Açık durum makinesi | (a) Kampanya ve mesaj durumları ile izinli geçişler tek yerde tanımlı ve dokümante; (b) geçersiz geçiş → 409, durum değişmez; (c) tablo tabanlı test her (durum, eylem) çiftini doğrular | T (R13, R14, R33) | | MVP | tamam |
| R35 | NF | Çökme, yeniden başlatma ve graceful shutdown | (a) SIGTERM'de worker yeni iş almaz, uçuştaki işleri ≤ 10 sn içinde bitirir ya da serbest bırakır; (b) `kill -9` sonrası "gönderiliyor"da takılan mesajlar lease süresi (öneri 30 sn) dolunca geri alınır; (c) 2.000 mesajlık gönderimin ortasında worker öldürülüp yeniden başlatılır → kayıp 0, yineleme 0; (d) mock provider 30 sn tamamen kapalı kalırsa sistem kilitlenmez ve mesajlar retry ile tamamlanır (R17a ufku içinde, kayıp 0); (e) DB ≤ 30 sn erişilemezse API 503 döner, worker'lar bekler; DB dönünce müdahalesiz toparlanır; (f) sağlayıcı %100 hata verirse kampanya döngüye girmez: azami denemeden sonra mesajlar `failed`, kampanya `completed_with_failures` | B §Güvenilirlik ("sistemin dayanıklılığı", "gönderim sürecinin güvenilirliği") | ◆ | MVP | tamam |
| R36 | NF | Güvenlik temelleri | (a) Gizli bilgi yalnızca env'den; repo ve imajlarda key yok (gizli bilgi taraması 0 bulgu); (b) tüm API girdileri doğrulanır, her endpoint için en az bir olumsuz test; (c) tüm SQL parametreli; (d) CORS yalnızca frontend origin'i; (e) loglarda telefon/e-posta maskeli; (f) uygulama girişi ve rol yetkisi MVP'de yok (Y1), README'de sınırlama olarak yazılır; (g) LLM endpoint'lerinde istemci başı hız sınırı (öneri 10/dk) ve root olmayan kullanıcıyla çalışan konteynerler | B §Mimari ("güvenlik"); (a) C §Kaynaklar | ◆ | MVP (g: Bonus) | kısmi |
| R37 | NF | Ölçeklenebilirlik | (a) Kitle sayımı ve kuyruğa alma DB içinde toplu yapılır (alıcılar uygulama belleğine tek tek yüklenmez); çoklu worker davranışı DECISIONS.md'de açıklanır; (b) `SEED_USERS=100000` ile sayım ≤ 2 sn, kuyruğa alma ≤ 30 sn; ölçülüp README'ye yazılır; (c) 2 worker replikasıyla R15 ve R16 testleri geçer | B §Mimari ("ölçeklenebilirlik"); C §İş bağlamı ("milyonlarca kişiye") | ◆ | MVP (a); Bonus (b, c) | tamam |
| R38 | NF | Yapılandırılmış loglar | (a) JSON log, İngilizce; (b) her satırda `request_id`, ilgili satırlarda `campaign_id` / `message_id`; (c) PII maskeli (R36e); (d) log seviyesi env ile | T (C §Takip; B §Kısıtlar: log İngilizce) | | MVP | tamam |
| R39 | NF | Frontend dayanıklılığı ve FE–BE bütünlüğü | (a) Her asenkron eylemde yükleniyor / hata / boş durumu tanımlı; (b) yan etkili butonlar istek süresince pasif ve `Idempotency-Key` gönderir (çift tıklama tek etki); (c) ağ hatasında Türkçe mesaj + yeniden dene; (d) canlı akış kopunca otomatik yeniden bağlanma (R20d); (e) frontend birim testleri: karakter sayacı, değişken önizlemesi, stream birleştirme, dashboard sayaç hesabı; (f) ◆ arayüzde çalışmayan kontrol ya da yarım bonus yok ("geliştirilen her özellik uçtan uca tamamlanmalı") | C §Değerlendirme (Frontend %20); B §Test ("FE–BE akışı bütünlüklü"); (f) B §Kapsam | ◐ | MVP | kısmi |
| R40 | NF | Modüler yapı ve kod kalitesi | (a) Backend paketleri sorumluluğa göre ayrık, bağımlılık yönü README'de; (b) `make lint` 0 hata (Go ve frontend lint/tip kontrolü); (c) çekirdek paketlerde (segment, şablon/limit, gönderim, LLM ayrıştırma) satır kapsamı ≥ %70 | B §Proje yapısı; C §Değerlendirme (Test ve kod kalitesi %15) | ◐ | MVP | kısmi |
| R41 | NF | Dil kuralları | README, DECISIONS.md, docs/ ve arayüz metinleri Türkçe; kod, kod yorumları, loglar ve commit mesajları İngilizce; API hata yanıtı biçimi Y24'e göre | B §Kısıtlar | ◆ | MVP | kısmi |
| R61 | NF | Teknoloji kısıtları | Frontend Vue.js, backend Go, LLM Claude API; başka backend dili ya da LLM sağlayıcısı yok (doğrulama: backend kodu Go modülünde, frontend Vue projesinde; bağımlılık listelerinde Anthropic SDK'sı dışında LLM SDK'sı yok) | C §Teknoloji, başlık ("LLM Claude API"); ◆ Go seçimi: B §Kısıtlar; §7 | ◐ | MVP | tamam |

### 1.7 Teslimat ve süreç

| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
|---|---|---|---|---|---|---|---|
| R42 | NF | `docker compose up` ile tek komut kurulum, ek müdahale yok | (a) Temiz klonda, `.env` oluşturmadan, yalnızca `docker compose up` ile DB, migration, seed, API, worker, mock provider ve frontend ayağa kalkar; arm64 ve amd64'te; (b) uzun ömürlü servislerin hepsi healthy, migration/seed işi 0 koduyla biter; (c) frontend README'deki adreste açılır, örnek brief ile akış tamamlanır; (d) ikinci `up` seed'i çoğaltmaz; (e) ön koşullar ve asgari sürümler README'de; (f) portlar env ile değiştirilebilir | C §Teslim; ◆ "ek müdahale olmadan" ve `.env`'siz çalışma: B §Test | ◐ | MVP | tamam |
| R43 | NF | `make test` | (a) Tek komut: backend birim ve entegrasyon, frontend birim, API düzeyi uçtan uca testler; (b) ön koşul Y22'ye göre; (c) key tanımsızken geçer; (d) başarı = exit 0, başarısızlık ≠ 0; (e) ardışık 3 koşuda aynı sonuç (kararsız test yok); (f) imajlar hazırken ≤ 5 dk | C §Teslim; B §Test | ◐ | MVP | tamam |
| R44 | NF | Temel akış uçtan uca çalışır ve otomatik test edilir | ◆ Otomatik test: gerçek DB + kuyruk + mock LLM + mock provider ile brief → segment → içerik → onay → gönderim → `completed`; mesaj sayısı = erişilebilir kitle; yinelenen 0; izinsizlere 0; provider kaydındaki her SMS ≤ 160, her konu ≤ 80 karakter. Tarayıcı tabanlı E2E: R57 | C §Giriş ("uçtan uca bir sistem"); ◆ otomatik test: B §Güvenilirlik, §Test | ◐ | MVP | tamam |
| R45 | NF | Olumsuz senaryo testleri | En az: geçersiz LLM çıktısı sınıfları (R24), segment enjeksiyonu (R3), limit aşımı (R8, R9), bilinmeyen değişken (R10), izinsiz alıcı (R6), sağlayıcı 5xx/429/zaman aşımı (R17), çökme (R35), eşzamanlı istek (R33), geçersiz durum geçişi (R34); ayrıca architecture.md §10'daki kayıp ve çift gönderim senaryolarının (S1–S39) her biri en az bir testle karşılanır; test adları senaryoyu anlatır | B §Test ("olumlu ve olumsuz senaryolar birlikte") | ◆ | MVP | tamam |
| R46 | NF | README.md | Kurulum ve ön koşullar, kısa mimari özeti (bileşen şeması), kullanım akışı, test komutları, env tablosu, mock ve gerçek LLM modunun nasıl seçildiği, bilinen sınırlamalar (ör. "gerçek modelle canlı doğrulanmadı"), kapsam dışı bırakılanlar, geliştirme fırsatları; Türkçe; içindeki her komut R49'a göre doğrulanmış; README'de adı geçen her bileşen kodda var | C §Teslim, §Kapsam notu; ◆ sınırlamalar ve geliştirme fırsatları: B §Kapsam | ◐ | MVP | tamam |
| R47 | NF | DECISIONS.md | Her önemli karar (teknoloji seçimleri dahil) için bağlam, ≥ 2 alternatif, seçim, gerekçe, trade-off; en az: diller/çatılar, DB, kuyruk, hız sınırlayıcı, tekillik + retry, LLM çıktı stratejisi (yapılandırılmış çıktı + stream), segment DSL, canlı iletim (SSE/WS/polling), mock tasarımı, test stratejisi; Ek B'deki review sorularının her biri yanıtlanmış | C §Teslim; ◆ alternatifler ve trade-off: B §Mimari | ◐ | MVP | tamam |
| R48 | NF | AI araç yönergeleri projeye özgü | (a) CLAUDE.md: dizin haritası, çalışan komutlar, dil kuralları, mimari sınırlar, değişiklik tarifleri (ör. yeni segment alanı ya da yeni prompt sürümü ekleme); (b) Faz 3'te kurulacak her hook, skill ve subagent (ve rule) somut bir işi otomatikleştirir (ör. ai-sessions gizli bilgi taraması, commit öncesi lint/test); amacı, tetiklenme koşulu ve nasıl doğrulandığı CLAUDE.md'de yazılı; her biri en az bir kez çalıştırılır ve sonucu kaydedilir | B §Proje yapısı; (b) MVP ve Faz 3: B §Faz 1 kapanış notları | ◆ | MVP ((b): Faz 3) | tamam |
| R49 | NF | Dokümandaki komutlar gerçekten çalışır | (a) README ve CLAUDE.md'deki komutlar Makefile hedefleri ya da compose komutlarıdır; (b) bir kontrol (ör. `make docs-check` ya da CI adımı) dokümanlarda geçen `make <hedef>` adlarının Makefile'da var olduğunu doğrular; (c) teslimden önce temiz klonda README adımları baştan sona uygulanır, sonuç kaydedilir; (d) `.env.example`, kodun okuduğu env değişkenleriyle birebir eşleşir (test) | B §Proje yapısı | ◆ | MVP | tamam |
| R50 | NF | ai-sessions/ | (a) Tüm Claude oturumlarının export'ları (Claude Code export'u, claude.ai paylaşım linkleri) `ai-sessions/` altında; (b) `ai-sessions/README.md`: oturum listesi (faz, tarih, araç); (c) ◆ kullanılan diğer AI araçları ve kayıtları belirtilir; (d) ◆ temizlik taraması (ör. `make scrub-check`): API key desenleri, şifre, e-posta, telefon, yerel kullanıcı yolları için 0 eşleşme | C §AI araçları, §Teslim; (c, d) B §AI oturum kayıtları | ◐ | MVP | tamam |
| R51 | NF | Repo teslimi ve süre | (a) GitHub/GitLab'da değerlendiricinin erişebildiği repo; (b) git geçmişinde gizli bilgi yok (tarama 0 bulgu), `.env` hiç commit edilmemiş; (c) teslim **7 gün** içinde | C §Teslim, başlık | | MVP | kısmi |

### 1.8 Bonus (case'te listelenenler)

| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
|---|---|---|---|---|---|---|---|
| R52 | F | Zamanlanmış gönderim | İleri tarihli gönderim planlanır; zamanı gelince tam bir kez başlar (çoklu replika dahil); zamanı gelmeden iptal edilebilir; saatler Europe/Istanbul gösterilir; planlanan zamandan en fazla ±5 sn sapmayla başlar, yeniden başlatmada kaybolmaz, geçmiş tarih reddedilir | C §Bonus | | Bonus | kısmi |
| R53 | F | A/B varyantları | Kanal başına 2 varyant üretilir, her biri ayrı doğrulanır; kitle deterministik bölünür (aynı alıcı hep aynı varyant, iki kanalda da; bölme kişiye göre md5 ile, yaklaşık yarı yarıya, kolların payı dashboard'da görünür. 2026-12-01'de kullanıcı kararıyla D30'a göre revize edildi; önceki ölçüt "varyant büyüklükleri farkı ≤ %2" idi); dashboard varyant bazında gösterir | C §Bonus | | Bonus | tamam |
| R54 | F | Kullanıcının diline göre içerik | Seed'de dil alanı (tr/en); her dil için varyant üretilir ve ayrı doğrulanır; alıcı kendi dilindeki varyantı alır; desteklenmeyen dil → tr | C §Bonus | | Bonus | tamam |
| R55 | NF | CI pipeline | Her push/PR'da lint + `make test` + compose smoke test (`up` → healthcheck → örnek akış); kırmızı test pipeline'ı kırar; README'de durum rozeti | C §Bonus; B §Test | | Bonus | tamam |

### 1.9 Ek bonus adayları (kaynaklarda yok, önerim)

| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
|---|---|---|---|---|---|---|---|
| R56 | F | Kampanya iptali | `sending` durumundaki kampanya iptal edilince ≤ 2 sn içinde yeni gönderim başlamaz; uçuştakiler tamamlanır, kalanlar `cancelled` | B ("gönderim sürecini yöneten"), Y18 | ◆ | Bonus | yapılmadı |
| R57 | NF | Tarayıcı tabanlı E2E | Playwright ile örnek brief'ten `completed`'a tek senaryo (ör. `make e2e`) | B §Test ("FE–BE akışı") | ◆ | Bonus | tamam |
| R58 | F | Teslim raporu simülasyonu | Mock provider webhook ile `delivered/undelivered` bildirir; dashboard "teslim edildi" sayısını gösterir | B ("sonuçların canlı takibi"), Y19 | ◆ | Bonus | yapılmadı |
| R59 | NF | LLM değerlendirme seti | 15–20 golden brief + beklenen kural; mock ile CI'da koşar, key varsa gerçek modelle doğruluk oranı raporlanır (ör. `make eval`) | T (C §Değerlendirme: LLM %25; B §Kısıtlar) | | Bonus | yapılmadı |
| R60 | F | Rol bazlı yetki | Giriş + hazırlayan/onaylayan rolleri; oluşturan kendi kampanyasını onaylayamaz (dört göz) | B ("kullanıcı izinleri"nin alternatif okuması), Y1 | ◆ | Bonus | yapılmadı |

## 2. Yalnızca beklentilerde olanlar

- **◆ Tamamen B'den gelenler:** R12 (AI içerik doğruluğu), R26 (LLM API hatalarına dayanıklılık), R30 (AI çıktısının güvenli işlenmesi), R31 (kanonik değerler), R33 (eşzamanlılık ve tekrar eden istekler), R35 (çökme/yeniden başlatma), R36 (güvenlik; C yalnızca key'in `.env`'de tutulmasını söylüyor), R37 (ölçeklenebilirlik), R41 (dil kuralları), R45 (olumsuz senaryo testleri), R48 (AI araç yönergeleri), R49 (dokümandaki komutların çalışması); bonus adayları R56–R58, R60.
- **◐ C'de var, B genişletiyor:** R2c (`unmapped`), R7f (ton talimatının prompt'a taşınması), R9e (abonelikten çıkma satırını sistem ekler), R14c (kuyruk kalıcılığı), R16d (çift gönder isteği), R20d (yeniden bağlanma), R28b–g (key yokluğu kısıtından), R29 (key'siz demo), R39 (FE dayanıklılığı, yarım özellik yok), R40 (modülerlik), R42 (ek müdahalesiz ve `.env`'siz kurulum), R43, R44 (uçtan uca akışın otomatik testi), R46 (bilinen sınırlamalar, geliştirme fırsatları), R47 (alternatifler ve trade-off), R50c–d (diğer AI araçları, şifre temizliği), R61 (Go seçimi).
- Örnek verdiğiniz başlıkların karşılıkları: tekrar eden istekler → R33, R16d, R39b; eşzamanlılık → R33; olumsuz senaryo testleri → R45; ek müdahalesiz kurulum → R42; dokümandaki komutların çalışması → R49.

## 3. Çelişki kontrolü

**Sonuç: C ile B arasında doğrudan çelişki yok.** B, C'nin hiçbir maddesini geçersiz kılmıyor; yalnızca genişletiyor ya da kısıt ekliyor. Bu yüzden soru sormadım. Bilinçli yönetilmesi gereken gerilimler:

1. **C ↔ B kısıtı:** C, gerçek Claude ile çalışan bir uygulama bekliyor (`ANTHROPIC_API_KEY`); key olmadığından gerçek yol canlı doğrulanamaz. Yönetim: R28e–f, README'de açık sınırlama, Risk 1.
2. **C ↔ B:** "Tek komutla kurulum" ve key'in `.env`'den okunması, "ek müdahale olmadan kurulum" ile birlikte, `.env` yokken de çalışmayı gerektirir (mock'a düşer); key isteyen değerlendirici yalnızca `.env` ekler. (R42a, Y21)
3. **C'nin kendi içinde:** "Retry" ile "aynı mesaj iki kez gitmez", sağlayıcının mesajı kabul edip yanıtın kaybolduğu (zaman aşımı) anda çatışır. (Y9, Risk 2)
4. **C'nin kendi içinde:** "stream edilerek akar" ile "çıktı JSON olmalı ve backend'de kontrol edilmeli": akan metin henüz doğrulanmamıştır. (Y12)
5. **Terim çakışması:** B'deki "kullanıcı izinleri" C'deki "izni olmayan kullanıcı" ile aynı şey mi (alıcı izni), yoksa uygulama yetkilendirmesi mi? (Y1)
6. **C'nin kendi içinde:** "Son kararı insan verir" ile sert kurallar (160/80, izin) çatışabilir: insan yumuşak uyarıları gerekçeyle geçebilir, sert kuralları geçemez (R13g).
7. Çelişki değil, notlar: B'nin "arayüz metinleri Türkçe" kuralı C'nin "kullanıcının diline göre içerik" bonusuyla çatışmaz (biri arayüz, diğeri mesaj içeriği). C claude.ai oturumları için paylaşım linkini kabul ediyor, B export'ları klasörde istiyor: ikisi birlikte (R50a).

## 4. Yoruma açık noktalar

| ID | Nokta | Önerilen varsayım | Alternatif | Etkilenen | Karar |
|---|---|---|---|---|---|
| Y1 | "Kullanıcı izinleri"nin kapsamı | Alıcıların kanal bazlı iletişim izni. C'nin dilinde "kullanıcı" alıcıdır ("izni olmayan kullanıcı", "birkaç bin kullanıcılık seed"), uygulamayı kullanan "pazarlamacı"dır. Uygulama girişi/RBAC MVP dışı, README'de sınırlama; onay kaydında sabit demo kullanıcı | Giriş + hazırlayan/onaylayan rolleri + dört göz kuralı MVP'de (R60) | R6, R13, R36, R60 | Kabul (öneri) |
| Y2 | Örnek brief: "son 30 günde sepetine ürün ekleyip alışveriş yapmayan" | Son 30 günde ≥ 1 sepete ekleme VE son 30 günde 0 satın alma (iki koşul aynı pencerede; en düz okuma) | Terk edilmiş sepet: son sepete eklemeden *sonra* satın alma yok (olay sırası gerekir, DSL karmaşıklaşır) | R2, R3, R19 | Kabul (öneri) |
| Y3 | Segment kuralının ifade gücü | Düz VE listesi; alan içi VEYA `in` operatörüyle; özyinelemeli VE/VEYA ağacı yok. Gerekçe: Claude structured outputs özyinelemeli şemayı desteklemiyor; doğrulama ve insan-okunur gösterim basitleşir | Sabit derinlikte (en fazla 2 seviye) VE/VEYA grupları, özyinelemesiz şemayla | R2, R3, R5 | Kabul (öneri) |
| Y4 | Karakter limiti nasıl sayılır, kişiselleştirmeye nasıl uygulanır | Birim: Unicode karakter (kod noktası), case'teki "karakter"in birebir karşılığı; GSM-7/UCS-2 ve parça sayısı yalnızca bilgi (Türkçe ş/ğ/ı içeren SMS gerçek operatörde UCS-2'ye düşer → parça başına 70 karakter; README'de not). Kişiselleştirme: limit render edilmiş metne uygulanır; onayda şablon hedef kitledeki en uzun değerle render edilerek kontrol edilir; gönderimde yine aşan alıcı için değişkenin geri dönüş metni kullanılır, o da aşarsa mesaj `failed` (neden: limit) | Birim: GSM-7'de 160 / UCS-2'de 70 (gerçekçi ama case metninden sapar). Kişiselleştirme: yalnızca şablon üzerinde, yer tutucular hariç sayım | R8, R9, R10 | Kabul (öneri) |
| Y5 | "Kaç kişiye gideceği" ve kitlenin dondurulma anı | Segment eşleşmesi, kanal bazında erişilebilir sayı ve hariç tutulanlar gösterilir; kitle gönderim başlarken anlık görüntüye alınır; onay ile gönderim arasında değişirse dashboard gerçek sayıyı gösterir | Tek toplam sayı; ya da kitleyi onay anında dondurmak | R4, R14 | Kabul (öneri) |
| Y6 | Kanal seçimi | Varsayılan iki kanal; LLM brief'ten kanal tercihini çıkarabilir ("SMS ile…"), pazarlamacı kanalları açıp kapatabilir; iki kanala da izinli alıcı her kanaldan birer mesaj alır | Kişi başına tek mesaj, kanal önceliğiyle (ör. SMS izni yoksa e-posta) | R4, R6, R16 | Kabul (öneri) |
| Y7 | "Gerekirse düzenler"in kapsamı | İçerik serbestçe düzenlenir; segmentte brief'i düzenleyip yeniden üretme + mevcut koşulların değerlerini (şehir, gün sayısı vb.) formla düzeltme; koşul ekleme/silme yok. Gerekçe: "son karar insanın" kitleyi de kapsar; düz DSL (Y3) ile ucuz | Yalnızca yeniden üretme (daha ucuz) ya da koşul ekleme/silme dahil tam form (daha pahalı) | R5, R11 | Kabul (öneri) |
| Y8 | Tekilliğin kapsamı ("aynı mesaj") | (kampanya, alıcı, kanal) başına en fazla bir mesaj + aynı kampanya ve kanalda aynı normalize adrese tek mesaj; kampanyalar arası tekillik ya da frekans sınırı yok | İçerik özetine göre tekillik (aynı metin başka kampanyada da gitmez) ya da kampanyalar arası frekans sınırı | R16, R19 | Kabul (öneri) |
| Y9 | Belirsiz sonuç (zaman aşımı) ve retry | Her mesaja sabit idempotency anahtarı; mock provider bu anahtara göre tekilleştirir → zaman aşımından sonra güvenli retry. Idempotency desteklemeyen sağlayıcı için davranış DECISIONS.md'de | At-most-once: zaman aşımında retry yok; mesaj `unknown` olur, mutabakatla netleşir | R16, R17, R18 | Kabul (öneri) |
| Y10 | 100 msg/sn nasıl ölçülür, kapsamı ne | Kayan 1 sn pencere; retry'lar dahil tüm sağlayıcı çağrıları; tüm kampanyalar ve worker örnekleri için ortak (kanal = sağlayıcı hesabı); kampanyalar arası sıra FIFO | Takvim saniyesi kovaları; kampanya başına ya da worker başına limit | R15, R37 | Kabul (öneri) |
| Y11 | 429 davranışı | 429 alan mesaj `Retry-After` sonrasına ertelenir (mesaj bazlı); kanal hızı 100/sn'de kalır; uyarlamalı yavaşlama Bonus | 429'da tüm kanalı `Retry-After` süresince durdurmak (rastgele 429'larda verimi çökertebilir) | R15, R17 | Kabul (öneri) |
| Y12 | Stream ile JSON doğrulama birlikte nasıl | İçerik üretimi de JSON döner; backend akan JSON'u artımlı ayrıştırıp alan bazlı parçaları (SMS, konu, gövde) UI'a akıtır; akış bitince tam nesne doğrulanır; yalnızca doğrulanmış sonuç kaydedilir. Segment adımı stream'siz | Önce serbest metin stream, ardından ayrı bir yapılandırma çağrısı (2 çağrı; maliyet ve gecikme ×2) | R7, R24 | Kabul (öneri) |
| Y13 | Üretim sürerken istemci ayrılırsa | Üretim isteğe bağlıdır: istemci koparsa çağrı iptal edilir, kampanya önceki tutarlı durumunda kalır, kullanıcı yeniden üretir | Üretim arka plan işi olarak sürer, sonuç kaydedilir, UI dönünce gösterilir | R7, R26 | Kabul (öneri) |
| Y14 | E-posta gövdesinin biçimi | Düz metin (paragraflar) + isteğe bağlı CTA metni; UI'da metin olarak gösterilir → XSS yüzeyi yok | Sınırlı HTML: sunucuda sanitize edilir, sandbox iframe'de önizlenir | R9, R30 | Kabul (öneri) |
| Y15 | Kişiselleştirme değişken seti, yazımı ve boş değer | `first_name`, `last_name`, `city`; boşluklu yazım (`{{ first_name }}`) kabul edilip kanonik biçime çevrilir, yakın ama yanlış ad (`{{firstname}}`) hata verir; boş değerde değişken başına sabit geri dönüş metni (ör. `first_name` → "Değerli Müşterimiz"); şablonda satır içi varsayılan sözdizimi yok. D30'dan beri geri dönüş metni dile göredir (İngilizcede "Valued customer") | Yalnızca birebir yazım; şablonda satır içi varsayılan değer sözdizimi | R10 | Kabul (öneri) |
| Y16 | Brief'te olmayan kupon kodu, bağlantı, rakam, tarih ya da son gün | LLM uydurmaz (prompt talimatı + R12 kontrolleri); CTA bağlantısı pazarlamacının gireceği isteğe bağlı kampanya alanıdır | LLM önerebilir, pazarlamacı onayda karar verir | R12 | Kabul (öneri) |
| Y17 | Onay ve gönderim: tek adım mı, iki adım mı | İki eylem: "Onayla" (kilitler) → "Gönder" (onay penceresinde kanal bazında alıcı sayısı); zamanlanmış gönderim bonusuna doğal oturur | Tek "Onayla ve gönder" + onay diyaloğu | R13, R14, R52 | Kabul (öneri) |
| Y18 | "Gönderim sürecini yöneten": iptal/duraklatma gerekli mi | MVP'de yok (C'de geçmiyor); veri modeli izin verecek şekilde tasarlanır; iptal Bonus | İptal MVP'de | R56 | Kabul (öneri) |
| Y19 | "Sonuçların canlı takibi": hangi sonuçlar | Gönderim durumları (kuyrukta / gönderildi / başarısız / atlandı / retry) ve sağlayıcı kabulü; teslim (delivered) ve etkileşim (açılma/tıklama) yok | Mock provider'dan teslim raporu webhook'u | R20, R58 | Kabul (öneri) |
| Y20 | "Metrics" ne demek | Prometheus formatında `/metrics` (operasyonel) + dashboard'da kampanya istatistikleri (iş); Prometheus/Grafana konteyneri yok | Yalnızca JSON istatistik endpoint'i; ya da Grafana dahil gözlem yığını | R22 | Kabul (öneri) |
| Y21 | Key varken hangi LLM kullanılır | `LLM_PROVIDER=auto`: key varsa Claude, yoksa mock; `mock` ile zorlanabilir; testler her zaman mock | Key olsa bile varsayılan mock, Claude için açık bayrak | R27, R28 | Kabul (öneri) |
| Y22 | `make test`'in ön koşulu | Yalnızca Docker + make: testler konteynerde, geçici DB ile koşar; tarayıcı E2E ayrı hedef (R57) | Ana makinede Go/Node kurulu varsayımı (hızlı geliştirme döngüsü, değerlendiriciye ek kurulum) | R43, R57 | Kabul (öneri) |
| Y23 | Zaman penceresi ve saat dilimi | "Son N gün" = şimdi − N × 24 saat (UTC zaman damgaları), kitlenin dondurulduğu anda hesaplanır; arayüzde Europe/Istanbul | Europe/Istanbul takvim günü sınırları | R2, R3, R19 | Kabul (öneri) |
| Y24 | Hata mesajlarının dili ve üretildiği yer | API: sabit makine kodu (`SMS_TOO_LONG`) + parametreler + İngilizce geliştirici mesajı; Türkçe metni frontend üretir → "kod/log İngilizce, arayüz Türkçe" kuralı korunur | Backend doğrudan Türkçe kullanıcı mesajı döner | R41 | Kabul (öneri) |
| Y25 | Ticari SMS ret metni (İYS, "RET yazıp gönderin") 160'a dahil mi | Yasal süreç kapsam dışı; ama yapılandırılabilir sabit SMS altbilgisi (varsayılan boş) desteklenir ve 160 sayımına dahil edilir. Review'da beklenen bir soru | Hiç ele alınmaz, yalnızca README'de not | R8, R46 | Kabul (öneri) |

## 5. Kapsam (kabul edildi)

Ağırlıklara göre MVP eşlemesi:

| Kriter | Ağırlık | MVP'de karşılayan | Yorum |
|---|---|---|---|
| LLM entegrasyonu | %25 | R2, R3, R7–R10, R12, R24–R32 | En yüksek ağırlık; doğrulama katmanı derin tutulmalı. Canlı doğrulama olmadığı için sözleşme testi (R28e) şart |
| Mimari ve kararlar | %20 | R34, R37a, R40, R47, R61 | Gereksiz bileşen yok; her kararın gerekçesi DECISIONS.md'de |
| Backend güvenilirliği | %20 | R6, R14–R18, R33, R35, R36 | Değerlendiricinin ilk kurcalayacağı yer: çift tıklama, sağlayıcı hataları, çökme |
| Frontend | %20 | R1, R4, R5, R7, R8d, R11, R13, R20, R39 | Stream deneyimi, sayaçlar, canlı dashboard, hata durumları |
| Test ve kod kalitesi | %15 | R27, R40, R43–R45, R49 | Olumsuz senaryolar; "çalıştığı nasıl doğrulandı" |

- **MVP:** R1–R51 ve R61 (satırlarda "Bonus" diye ayrılan alt maddeler hariç).
- **Bonus sırası:**
  1. R55 CI: düşük maliyetli; "testler çalıştırılabilir" ve "dokümandaki komutlar çalışır" (R49) beklentilerini otomatik kanıtlar.
  2. R54 Dil bazlı içerik: LLM ağırlıklı (%25); varyant altyapısı R53'ü de ucuzlatır; mock ile uçtan uca gösterilebilir.
  3. R56 İptal ve R52 Zamanlanmış gönderim: backend güvenilirliği; durum makinesine doğal eklemeler.
  4. R59 Değerlendirme seti: key'i olan değerlendirici için LLM doğruluğunu ölçülebilir kılar.
  5. R53 A/B: etkileşim verisi olmadan kazanan seçilemez; yarım kalma riski yüksek.
  6. Diğerleri: R57, R58, R60, R37b–c, R32d, R36g, R8e.
- **Bonus kuralı:** Bir bonus ancak uçtan uca tamamlanıp testleriyle birlikte eklenir; yarım kalan bonus arayüzde görünmez (R39f).
- **Kapsam dışı (README'de: Bilinen sınırlamalar ve Geliştirme fırsatları):** gerçek SMS/e-posta sağlayıcı entegrasyonu; teslim ve etkileşim takibi (açılma, tıklama, dönüşüm; R58 hariç); tam kimlik doğrulama, SSO, çok kiracılık (Y1); yasal uyum süreçleri (İYS kaydı, KVKK süreçleri, ticari SMS ret metni, sessiz saatler); kampanyalar arası frekans sınırı; zengin HTML e-posta editörü ve şablon kütüphanesi; çok parçalı SMS; gerçek modelle canlı doğrulama ve ton/kalite değerlendirmesi (R28f ve R59 ile key'i olan değerlendiriciye bırakılır); üretim dağıtımı (Kubernetes, TLS, gizli bilgi yöneticisi) ve Prometheus/Grafana yığını; arayüzün çok dilli olması; Windows'ta yerel `make` (WSL2 önerilir).

## 6. En riskli üç gereksinim

1. **Canlı doğrulanamayan gerçek Claude entegrasyonu; stream ve yapılandırılmış çıktı birlikte (R7, R24–R28).**
   - Neden: En yüksek ağırlık (%25) ve en yüksek belirsizlik: diğer riskler yerelde test edilebilir, bu yol edilemez. Değerlendirici kendi key'iyle deneyebilir; mock'ta geçen yol gerçek API'de kırılabilir. Güncel claude-api referansından somut örnekler (2026-11): structured outputs `minLength`/`maxLength`, `minimum`/`maximum` ve özyinelemeli şemaları desteklemiyor, yani 160/80 sınırları API şemasına konamaz; Python/TS SDK'ları desteklenmeyen kısıtları şemadan kendiliğinden ayıklıyor, Go için böyle bir davranış belgelenmemişti; referansın Go bölümünde structured outputs örneği de yoktu. Çözüldü: desteklenmeyen anahtar kelimeleri `jsonx.StripForAPI` ayıkladı; TestStripForAPIRemovesUnsupportedKeywords ve TestGoldenSegmentRequest doğruladı (D6). Güncel modellerde zorunlu `tool_choice` (`any`/`tool`), `budget_tokens`, assistant prefill ve sampling parametreleri (`temperature` vb.) 400 döndürüyor. `refusal` HTTP 200 ile gelir ve şemaya uymayabilir. Referansın varsayılan modeli `claude-opus-5-5`'te düşünme kapatılamıyor (yalnızca effort ile ayarlanıyor), bu yüzden ilk metin parçası gecikebilir; yeni şemanın ilk derlemesi de ek gecikme getirir. Akan JSON'un artımlı ayrıştırılması hataya açık; prompt kalitesi mock ile ölçülemiyor.
   - Azaltma: Resmî Go SDK; mock'un gerçek API'nin wire format'ını (SSE olayları dahil) üretmesi; sözleşme ve golden request testleri (R28e); uzunluk ve iş kuralı kontrollerinin her zaman backend'de olması; `refusal` / `max_tokens` dallarının test edilmesi; model ve parametrelerin env'de olması; key ile tek komutluk smoke test (R28f) ve README'de açık sınırlama. Düşük bakiyeli bir key ile tek seferlik canlı deneme yapılmadı: geliştirme ortamında key yoktu; README'de sınırlama olarak yazılı, `make smoke-live` ile key'i olan dener.
2. **Gönderim garantileri: tekillik + retry + hız sınırı + çökme (R14–R17, R33, R35).**
   - Neden: C'nin iki isteği ("retry" ve "iki kez gitmez") sağlayıcının kabul edip yanıtın kaybolduğu anda doğrudan çatışır (Y9). Retry'lar 100/sn bütçesini yeni gönderimlerle paylaşır. Çoklu worker'da hem limit hem tekillik dağıtık probleme dönüşür. Bu hatalar ancak hata enjeksiyonu ve zaman kontrolüyle deterministik test edilebilir. Backend güvenilirliği %20; değerlendiricinin yeniden başlatarak, ölçekleyerek ya da çift tıklayarak en kolay kırabileceği alan.
   - Azaltma: DB tekil kısıtları + sabit idempotency anahtarı + sağlayıcıda tekilleştirme; lease ile iş alma; tohumlu deterministik mock; sahte saatli limitleyici testleri + gerçek zamanlı bir entegrasyon testi; çökme testi (R35c).
3. **Doğal dilden doğru ve güvenli segment, izin dahil (R2–R6, R19, R31).**
   - Neden: Brief'in anlamı yoruma açık (Y2); örnek brief bile zaman pencereli, olumsuzlanmış olay koşulları gerektiriyor. LLM makul görünen ama yanlış kural üretebilir: yanlış alan, yanlış pencere, şehir yazımı; eşlenemeyen bir kriterin sessizce düşmesi kitleyi genişletir. Türkçe İ/ı büyük/küçük harf dönüşümü dile bağlıdır; seed tarihleri pencerenin dışına kayarsa kitle boşalır. DSL'in ifade gücü ile güvenlik ve structured outputs uyumu arasında denge gerekir (Y3). Gösterilen sayı ile gönderilen sayının tutarlılığı ve izin filtresinin LLM'den bağımsız uygulanması zorunlu; izin ihlali gerçek dünyada en ağır zarardır (İYS).
   - Azaltma: Küçük, tipli, beyaz listeli, özyinelemesiz DSL; kanonik değer listeleri; boş kural yasağı + kapsama uyarısı; `unmapped` alanı; insan-okunur gösterim; golden brief testleri; parametreli SQL.

**Kapı riski** (ilk üçün dışında ama hepsini etkiler): R42 tek komut kurulum. Değerlendiricinin makinesinde başarısız olursa geri kalan hiçbir şey görülmez (port çakışması, ARM/x86 imajları, Compose sürümü, `.env` yokluğu, servis başlatma sırası). Azaltma: sabitlenmiş imaj sürümleri, çok mimarili imajlar, healthcheck'e bağlı başlatma sırası, env ile port değiştirme, CI'da temiz ortam smoke test'i (R55).

**Yakın aday:** SSE'nin compose'taki ters proxy tarafından tamponlanması (R7e). Doğrudan backend'e bağlanınca akan stream, değerlendiricinin açtığı adreste tek parça gelebilir (Frontend %20).

## 7. Bağımsız çapraz kontrolün sonucu

**Birinci kontrol (matris yazılırken).** Ayrı bir ajan aynı kaynaklardan, bu matrisi görmeden gereksinim çıkardı. Karşılaştırma:
- **Örtüşen:** C ile B arasında doğrudan çelişki olmadığı; en riskli üç alan (sıralama farklıydı); yoruma açık noktaların çoğu ve önerilen varsayımlar.
- **Ajandan alınıp eklenenler:** R5a (insan-okunur metin LLM açıklamasından değil, doğrulanmış kuraldan üretilir), R7e (SSE'nin ters proxy'de tamponlanmaması), R8b (somut test vektörleri), R10e/g (40 karakterlik ad; mesajda `{{`, `<no value>`, `null` olmaması), R11b (UI atlanarak API'ye gönderim), R12c ve R13g (yumuşak uyarılar açık kabul ister, sert kurallar geçilemez), R15b (eşzamanlı 2 kampanya), R17g (head-of-line blocking yok), R19c (seed'den haftalar sonra), R26a–d (boşta kalma zaman aşımı, `refusal`/`max_tokens` politikası, mock'a sessizce geçmeme, SDK retry'larıyla çarpılmama), R28e (golden request testi), R35e–f (DB kesintisinden toparlanma, %100 sağlayıcı hatasında döngüye girmeme), R39f (yarım özellik yok), R42a (arm64/amd64), R49d (`.env.example` ile kodun eşleşmesi), Y25 (SMS ret metni), Ek B (review soruları).
- **Benim değerlendirmemle değişenler:** Risk sıralaması (canlı doğrulanamayan LLM yolu 1. sıraya alındı: diğer riskler yerelde test edilebilir, bu edilemez); R29d (demo için seçilebilir hata senaryoları) Bonus'tan MVP'ye alındı.
- **Kısmen alınan:** Ajan "düzenler" kapsamında kitlenin tam düzenlenmesini önerdi; ben mevcut koşul değerlerini formla düzeltmeyle sınırladım (Y7). Ajan uyarılarda onayın engellenmesini önerdi; ben açık kabul şartıyla sınırladım (R12c).
- **Alınmayan:** 20 ardışık `make test` koşusu (süre maliyeti yüksek; 3 koşu + tohumlu hata enjeksiyonu yeterli).

**İkinci kontrol (2026-11-28).** Ajana yalnızca case-brief §1–§3 verildi; matrise atıf içeren üst not ve §4 verilmedi. Ajan hiç araç kullanmadı. 72 gereksinim (A1–A72) ve 10 yorum noktası çıkardı: 56 + 7 tam, 11 + 1 kısmen, 2 yok, 3 + 2 bilinçli farklı karar.
- **Eklenenler:** R61 (teknoloji kısıtları; A66), R3f (yalnızca göreli süre, sabit saatli test; A6), R4b (elle yazılmış referans SQL ile golden test; A5), R4e (kitle 0 iken onay da engelli; A11), R6e ve R19e (boş ya da bilinmeyen izin = izinsiz; A9), R12d (brief'teki teklif içerikte yoksa uyarı; A14), R14d (yalnızca mock provider'a gönderim; A34), R28d (frontend derleme çıktısında key taraması; A47), R29e (mock tanımadığı brief'i açıkça söyler; ajanın 1. yorum noktası), R44 (provider kaydında limit kontrolü; A18), R46 (mock/gerçek mod seçimi, adı geçen bileşenler kodda; A57), R52 (±5 sn, yeniden başlatma, geçmiş tarih; A69).
- **Kullanıcı kararıyla eklenmeyenler:** A61 (başka AI aracı kullanılmadıysa bunun da yazılması), A63 (AI çıktısının nasıl doğrulandığının faz başına kayda geçirilmesi).
- **Bilinçli farklı kalanlar:** A12 (eşlenemeyen kriterde hata yerine uyarı + açık kabul; R2c, R13g), A33 (429'da kanalı yavaşlatmak yerine mesaj bazlı erteleme; Y11), A55 (arayüz üzerinden uçtan uca test MVP değil, R57 bonus; Y22), ajanın 5. yorum noktası (kitleyi onayda dondurmak; bizde gönderim başında, Y5) ve 6. yorum noktası (sepet terki okuması; düz DSL, Y3).

## 8. Faz kapanışları

Her faz kapanışında Durum sütunu güncellenir; değişikliklerin kanıtı burada yazılır.

### Faz 1 — Gereksinim analizi (2026-11-28, tag `faz-1`)

**Yapılanlar**

- `docs/case-brief.md`: case metni (yayımlanan sayfayla kelime kelime karşılaştırıldı), aday beklentileri, proje kısıtları ve Faz 1 kapanış notları.
- `docs/requirements.md`: R1–R61 gereksinim matrisi (ölçülebilir kabul kriteri, kaynak, bayrak, öncelik, durum); çelişki kontrolü; Y1–Y25 yorum noktaları ve kararları; kapsam ayrımı; en riskli üç gereksinim; iki bağımsız çapraz kontrol; izlenebilirlik; beklenen review soruları.
- `.gitignore` ve private GitHub reposu (`smart-campaign-composer`).

**Kararlar ve kayıt yerleri**

| Karar | Kayıt yeri |
|---|---|
| Y1–Y25 önerilen varsayımlarla kabul edildi | §4, "Karar" sütunu |
| MVP / Bonus / Kapsam dışı ayrımı ve bonus sırası kabul edildi | §5; Gösterim |
| Ton prompt'a taşınır; otomatik ölçülmez, son kontrol insan onayında | R7f; case-brief §4 |
| Brief'te olmayan tarih ve son gün ifadeleri uyarı verir | R12b, Y16; case-brief §4 |
| Abonelikten çıkma satırını LLM değil sistem ekler | R9e; case-brief §4 |
| R48b MVP'ye alındı, Faz 3'te kurulacak | R48; §5; case-brief §4 |
| R tablolarına Durum sütunu eklendi; "tamam" kanıt ister | Gösterim; case-brief §4 |
| İkinci kontrolün bulguları eklendi; A61 ve A63 eklenmedi | §7 |
| A12, A33, A55 ve ajanın 5. ve 6. yorum noktaları bilinçli olarak farklı bırakıldı | §7 |
| Repo private; varsayılan dal `master` | Bu kayıt |

**Durum güncellemesi**

| ID | Yeni durum | Kanıt |
|---|---|---|
| **R41** | kısmi | Commit mesajları İngilizce: `git log --format=%B` çıktısında Türkçe karakter 0. `docs/` Türkçe. Kod, arayüz ve loglar henüz yok. |
| **R51** | kısmi | (b) doğrulandı: tüm geçmişte (`git log --all -p`) gizli bilgi taraması 0 bulgu; hiçbir `.env` dosyası commit edilmemiş. (a) eksik: repo private, değerlendiriciye erişim verilmedi. (c) eksik: teslim yapılmadı. |
| Diğerleri | açık | Faz 1 analiz fazıydı; ürün kodu yok. |

**Açık kalanlar**

- Case'te sayısı verilmeyen eşikler (zaman aşımları, retry ayarları vb.) hâlâ öneri; Faz 2'de tasarımla netleşecek.
- Teknoloji kararları (veritabanı, kuyruk, kütüphaneler, model) Faz 2'de DECISIONS.md'ye yazılacak.
- A55: Tarayıcı tabanlı E2E (R57) bonusta. Bu, B'deki "frontend ile backend arasındaki akış bütünlüklü çalışmalı" beklentisini yalnızca dolaylı kanıtlıyor; yeniden değerlendirilebilir.
- R51a: Repo private olduğu için teslimde değerlendiriciye erişim verilmeli.
- R50: Faz 1 oturumunun export'u henüz `ai-sessions/`'a eklenmedi.
- R48b: Hook, skill ve subagent'lar Faz 3'te kurulacak.

### Faz 2 — Mimari ve teknik kararlar (2026-11-28 – 2026-11-29, tag `faz-2`)

Bu kayıt Faz 3 kapanışında geriye dönük yazıldı; `faz-2` tag'i de o sırada Faz 2'nin son commit'ine (`c088473`) atıldı.

**Yapılanlar**

- `docs/architecture.md`: bileşenler ve sınırları, sequence diyagramları, ER modeli ve indeksler, durum makineleri ve geçiş tabloları, güvenlik sınırları ve secret'lar, kayıp ve çift gönderim senaryoları (§10).
- `DECISIONS.md`: D0–D16, her biri seçenekleri, gerekçesi ve bedeliyle.
- Bağımsız tasarım incelemesi (B1–B15) ve bulgularıyla yapılan revizyonlar.

**Kararlar ve kayıt yerleri**

| Karar | Kayıt yeri |
|---|---|
| D0–D15 kabul edildi (2026-11-28) | DECISIONS.md, Özet |
| D1–D4 kayıp ve çift gönderim senaryolarıyla revize edildi | D1–D4; architecture.md §10 |
| Bağımsız incelemenin bulgularıyla D1–D6, D8–D10, D12, D13 ve D15 revize edildi | DECISIONS.md, "Bağımsız tasarım incelemesi" |
| D16 (çalışma zamanı sınırları) eklendi; D13'e üretimde `If-Match` eklendi | D16, D13 |

**Durum güncellemesi:** Faz 2 tasarım fazıydı; ürün kodu yoktu, R durumları değişmedi.

**Kanıt:** Commit'ler `ad1cb55`–`c088473`; tag `faz-2` → `c088473`.

### Faz 3 — İskelet ve geliştirme araçları (2026-11-29, tag `faz-3`)

**Yapılanlar**

- **İskelet (D17):** Go servisleri (api, worker, migrate-seed, mock-provider, mock-llm) ve health uçları; goose migration'ları ve bileşen başına DB rolleri; deterministik seed (5.000 kullanıcı, 20 uç durum, zaman kaydırma, yalnızca tamsayı aritmetiği); `.env`'siz açılan compose yığını; Vue iskeleti ve nginx proxy.
- **Testler:** internetsiz test projesi, race detector, gerçek Postgres; politika testleri (compose, Dockerfile, env eşleşmesi, dokümanlar, hook'lar, CI, skill ve agent frontmatter'ı).
- **AI araçları (R48b):** `.env` izin kuralları; bash-guard ve commit-gate hook'ları; ai-session-export, phase-close ve verify skill'leri; requirements-auditor ve code-reviewer subagent'ları.
- **Gizli bilgi korumaları ve CI (D18):** gitleaks pre-commit hook'u, `make secrets-scan`, GitHub Actions (lint, `make test`, compose smoke, secret scan).
- **CLAUDE.md:** değişmez kurallar, bitti tanımı, faz kapanışı kuralı.
- **Kapanış denetiminin bulgularıyla:** loglarda telefon ve e-posta maskeleme (R36e), web build bağlamında env dosyası dışlama, `make lint`'te vue-tsc (R40b), scrub'da Türkçe şifre sözcükleri.

**Kararlar ve kayıt yerleri**

| Karar | Kayıt yeri |
|---|---|
| İskelet: tek backend Dockerfile, distroless ve probe, digest'le sabit imajlar, deterministik seed, test düzeni | D17 |
| İlk denetimin bulgularıyla kod karara uyduruldu (seed tamsayı, docs-check, commit-gate fail-closed, PG* ortamı) | D17, revizyon |
| Çalışma zamanı sınırları ölçümle düzeltildi; kapanış denetimiyle maskeleme ve `.dockerignore` kodla uyumlu hâle geldi | D16, revizyonlar |
| Gizli bilgi katmanları ve CI; Claude Code sandbox'ı öneri olarak açık | D18 |
| Proje skill'lerini yalnızca kullanıcı başlatır; proje `/verify`'ı yerleşik olanın yerine geçer | CLAUDE.md, AI araçları |
| Faz ancak `/phase-close` ile kapanır; bitti tanımı | CLAUDE.md |
| Faz 2 kaydı geriye dönük yazıldı; `faz-2` tag'i `c088473`'e atıldı | Bu kayıt |
| Çalışma `ci/faz-3` dalında yapıldı; master'a alınışı kapanışın son adımı | Bu kayıt |

**Kanıtlar** (`6f0b356`, temiz çalışma ağacı; aksi yazılmadıkça)

| Kanıt | Sonuç |
|---|---|
| `make verify` | exit 0, 68 sn: lint 38 sn (golangci-lint, ESLint, vue-tsc, actionlint), test 13 sn, stack 17 sn (6/6 healthy, migrate-seed 0, smoke 12/12), api-smoke yok |
| `make test`, üç ardışık koşu | 13, 12, 12 sn; üçü de exit 0, her birinde 14 Go paketi ve 3 web testi (R43e, R43f) |
| Kasıtlı kırık testle `make test` (geçici klon, `4099ae3`) | exit 2; geride container yok (R43d) |
| `scripts/clean-clone-check.sh` (arm64) | exit 0, 29 sn: `.env`'siz up, port 8099 (`WEB_PORT`), smoke 12/12, yeniden başlatmada seed aynı (5.000 kullanıcı, 10.790 olay), klonda `make test` 14 paket (R42a, R42d, R42f, R49c) |
| `make docs-check`, `make scrub-check` | exit 0; 0 bulgu |
| `make secrets-scan` | git geçmişi 13 commit ve 104 dosya: sızıntı yok |
| GitHub Actions (ubuntu-24.04, amd64) | 46257073107, 46261172796, 46264755584: dört iş de success |
| Seed altın digest | darwin/arm64, linux/arm64 ve linux/amd64 (emülasyon ve CI) aynı |
| Commit mesajları | 13 commit'in mesajlarında ASCII dışı karakter 0 (R41) |
| Git geçmişinde env dosyası | yalnızca `.env.example` (R51b) |
| Sürümler | yerel Docker Engine 29.9.3 (linux/arm64) ve Compose v5.7.1; CI ubuntu-24.04 runner (20261111.635) |
| Canlı denemeler | `.env` için Read, Write ve Edit reddedildi. bash-guard `cat .env`, kökten `grep -r`, `docker compose config`, `--no-verify`, `-n` ve `core.hooksPath` denemelerini engelledi. gitleaks pre-commit anahtarlı oturum kaydını reddetti, temizini kabul etti |
| Bağımsız denetim | requirements-auditor iki kez koştu (iskelet sonrası ve kapanış); bulgular D17 revizyonunda ve bu kayıtta |

**Durum güncellemesi**

| ID | Yeni durum | Kanıt |
|---|---|---|
| **R19** | kısmi | (a)–(e): TestShapeOfTheData, TestGenerateIsDeterministicAndPinned, TestRunIsIdempotent, TestConcurrentRunsLoadOnce, TestTimeShiftKeepsTheSampleBriefWorking, TestSampleBriefAudience (SMS 192, e-posta 215), TestEdgeCasesAreAtFixedIDs. (f): +90 500 0xx bloğunun kullanılmadığı bir varsayım (D17). |
| **R23** | tamam | TestSkeletonServices, TestReadinessFailsFastWithoutDatabase, TestReadinessFollowsTheDatabase, TestComposeRules, TestProbeExitCodes; smoke 12/12. |
| **R27** | kısmi | (b): TestSandboxHasNoEgress; test projesinde key yok. (a), (c) sonraki faz. |
| **R28** | kısmi | (a): TestEnvParity, TestGitignoreKeepsEnvFilesOut, TestSandboxHasNoDotEnv, TestResolve. Diğerleri sonraki faz. |
| **R36** | kısmi | (a): secrets-scan ve CI 0 bulgu, TestDockerignoresKeepEnvFilesOut. (e): TestPersonalDataIsMasked, TestMaskPersonal. İmaj taraması ve diğer alt kriterler sonraki faz. |
| **R40** | kısmi | (b): `make lint` 0 hata (golangci-lint, ESLint, vue-tsc). (a), (c) sonraki faz. |
| **R41** | kısmi | Arayüz Türkçe (app.spec.ts, smoke); API hataları İngilizce zarfla (TestUnknownAPIRouteIsJSON404); commit mesajları ASCII (13 commit, 0) ve commit-gate. Kod ve log dili yalnızca incelemeyle. |
| **R42** | kısmi | (a) arm64 temiz klon ve amd64 CI; (b) 6/6 healthy, migrate-seed 0; (c1) smoke; (d) temiz klonda yeniden başlatma; (e) README; (f) `WEB_PORT=8099` ile temiz klon. (c2) örnek akış sonraki faz. |
| **R43** | kısmi | (a1) 14 Go paketi ve web testleri; (b) yalnızca Docker ve make; (c) key'siz; (d) kırık testte exit 2; (e) üç ardışık koşu; (f) 12–13 sn. (a2) API uçtan uca sonraki faz. |
| **R48** | kısmi | (a): CLAUDE.md, docs-check. (b): hook'lar canlı denendi ve testli; requirements-auditor iki koşu; `/verify` ilk koşu (lint 17 sn, test 14 sn, stack 3 sn); phase-close ilk koşu (bu kayıt). ai-session-export koşmadı; code-reviewer'ın ilk koşusu Faz 4 kapanışında. |
| **R49** | kısmi | (a) README ve CLAUDE.md'de yalnızca make ve compose komutları; (b) docscheck testleri; (d) TestEnvParity. (c) iskelet README'siyle temiz klon geçti; tam README'yle teslimde tekrarlanacak. |
| **R50** | kısmi | (d): scrub kuralları ve testleri (TestDetects, Türkçe şifre sözcükleri dahil), `make scrub-check`. (a)–(c): dışa aktarım yok. |
| **R51** | kısmi | (b): gitleaks git geçmişi 0 bulgu; geçmişte env dosyası yalnızca `.env.example`. (a), (c) teslimde. |
| **R55** | kısmi | push ve PR tetikleyicisi, lint, `make test`, compose smoke, rozet (TestCIWorkflow, üç yeşil koşu). Kırmızı pipeline koşusu yok; örnek akış sonraki faz. |

**Açık kalanlar**

- R50: Faz 1–3 oturum kayıtları `ai-sessions/`'a eklenmedi; ai-session-export hiç koşmadı.
- R55: kırmızı bir CI koşusunun kaydı yok.
- R19f: seed telefon bloğu bir varsayım.
- R36a: imajlar taranmadı.
- D18: Claude Code sandbox'ı önerisi kullanıcı kararını bekliyor.
- Faz 4: örnek brief akışı (`scripts/api-smoke.sh`; R42c, R43a, R55) ve code-reviewer'ın ilk koşusu.
- R51a: repo erişimi teslimde verilecek.

### Faz 4 — Uçtan uca akış (2026-11-30, tag `faz-4`)

**Yapılanlar**

- **M0, temeller:** `textx` (NFC, rune sayımı ve kırpma, Türkçe harf katlama, GSM-7/UCS-2) ve Go ile Vitest'in ortak test vektörleri; migration 00003–00004 (kampanya, sürümler, mesaj kuyruğu, hız sınırı, idempotency, LLM kayıtları, mock şeması), yetki matrisi ve rol sınırları; seed'li test şablonu ve saat yardımcıları; Go SDK v2 istemcisi ve sözleşme testi; Türkçe harf ve SQL'de `fmt.Sprint*` lint kuralları; Pinia.
- **M1, istek kapısı ve kampanya:** Host, Origin, JSON, Idempotency-Key ve gövde sınırı; hata kayıt defteri; kampanya durum makinesi ve CAS'lı depo; elle kural (doğrulama, kanonikleştirme, parametreli derleme, sayım); canlı hub, `/stats`, `/events`; arayüzde liste, yeni kampanya ve kampanya sayfası; api-smoke v1.
- **M2, LLM ile kitle:** `segment.v1` prompt'u; retry ve onarım döngüsü (adım başına ≤ 5 çağrı) ve `llm_calls`; üretim kirası; mock-llm (gerçek API'nin istek denetimleri, Türkçe kitle beyni, `[mock:…]` senaryoları, SQL enjeksiyonu senaryosu); arayüzde kitle bölümü; R44 testi doğdu.
- **M3, içerik:** `content` paketi (şablon, tek geçişli render, en kötü durum, sınırlar, R12 doğruluk uyarıları, abonelik bağlantısı); `jsonx.FieldStream`; akışlı çağrı ve zamanlayıcılar; `POST /content` (SSE), `PUT /content`, önizleme; mock-llm stream'i, `wrong_discount` ve `invented_link`; arayüzde içerik bölümü.
- **M4, onay, gönderim, dashboard:** onay (hazır olma, uyarıların tek tek kabulü, gerekçe); gönder (kitle `send_audiences`'e dondurulur, mesajları worker'ın genişletmesi oluşturur); `dispatch` (kiralama, hazırlık, GCRA, D4 sınıflandırması, token'lı yazım, belirsiz sonuç sorgusu); mock-provider'ın tamamı; `send_attempts`; dashboard'da istek/sn ve gönderildi/sn; demo brief; `make send-check`; api-smoke v4.
- **M5, toparlama:** belgeler bağımsız bir okumayla koda karşı denetlendi, yaklaşık 35 kayma düzeltildi; CLAUDE.md'ye M4'ün tarifleri.
- **Kapanış düzeltmeleri** (kullanıcının seçimiyle, önce kırmızı testle):
  - İçerik üretilemezse arayüzde elle yazma yolu (R25c).
  - Büyük harfli şemalı ya da süslü parantezli CTA (D15).
  - send-check'in yalnızca sağlayıcıya ulaşan denemeleri sayması (D24).
  - 408'in geçici sayılması (D4).
  - Testler: limit ve değişken senaryoları, demo sayıları, dondurulmuş SMS altbilgisi, sayım = dondurulan kitle.

**Kararlar ve kayıt yerleri**

| Karar | Kayıt yeri |
|---|---|
| API sözleşmesi ve istek kapısı | D19 |
| LLM istemcisi; effort `low`; sunucu tarafı refusal fallback açık | D20, D6 revizyonu |
| mock-llm ve api-smoke; brief içinde `[mock:…]` yönergesi | D21 |
| İçerik ve doğruluk kontrolleri; `%30`, `% 30`, `30%` ve `yüzde 30` aynı değer | D22 |
| Akışlı içerik üretimi | D23 |
| Gönderim hattı; dashboard'da iki hız; iki kontrol; demo brief | D24 |
| R14a: ölçüm önce üretim derlemesine taşındı, CI'da tutmadı; ardından asenkron genişletme ve gönderde dondurulan kitle | D24, D8, D1, D0 revizyonları |
| Kod incelemesi bulgularının düzeltilmesi: M2, M3 ve M4'te (14) hepsi; genişletmede (8) hepsi; kapanışta seçilenler | D2, D4, D8, D15, D21, D22, D24 revizyonları |
| Kapanışta kalan bulgular Faz 5'e | Bu kayıt |
| Çalışma `faz-4` dalında; master'a alınış kullanıcı kararı | Bu kayıt |

**Kanıtlar** (kapanış düzeltmeleriyle aynı kod, `f7dcfd7`; aksi yazılmadıkça)

| Kanıt | Sonuç |
|---|---|
| `make verify` | exit 0, 296 sn: lint 64 sn (golangci-lint, ESLint, vue-tsc, actionlint), test 85 sn, stack 8 sn (6/6 healthy, migrate-seed 0, smoke 12/12), api-smoke 139 sn |
| api-smoke v4 (verify içinde) | 41 kontrol, 0 FAIL. Örnek brief: kural ve sayılar referans SQL'le aynı (SMS 192, e-posta 215), içerik akışı tamponsuz (ilk bayt 0,009 sn, son 4,35 sn), R12 senaryoları, onay, gönder, `completed`. Demo brief: dashboard kanal başına en çok 89 istek/sn gösterdi (sınır 90). Bütün seed'e gönder 15 ms (R14a). Üç kampanyada send-check: gönderildi = sağlayıcının kabulü, çift 0, sağlayıcının kendi 429'u 0 |
| `make test`, üç ardışık koşu | 85, 83, 88 sn; üçü de exit 0, her birinde 30 Go paketi ve 109 web testi (R43e, R43f) |
| `make docs-check`, `make scrub-check` | exit 0; 0 bulgu |
| `make secrets-scan` | git geçmişi 23 commit: sızıntı yok |
| GitHub Actions (ubuntu-24.04, amd64) | 46390430250, 46410089334, 46469769205, 46476395565: dört iş success. Kırmızı koşular ve nedenleri: 46449519746 (R14a, `-race` altında 851 ms), 46453504963 (R14a, CI'ın üretim derlemesinde 1.148 ms), 46466650813 (worker testlerinde 300 ms'lik sağlayıcı zaman aşımı); düzeltmeleri D24 ve `c0e1a98` |
| R14a ölçümleri | Senkron gönder: yerel 343–368 ms, CI'da `-race` 851 ms, CI üretim derlemesi 1.148 ms. Asenkron gönder: yerel 13–15 ms, CI üretim derlemesi 21 ms |
| Tarayıcı | M2: örnek brief'in kuralı ve sayıları, SQL enjeksiyonu hata ekranı. M3: canlı akış, R12 uyarıları, 40 karakterlik adla önizleme. M4: uyarıların kabulü ve gerekçe, gönder diyaloğu, demo brief'te kanal başına 89,8 ve 89,4 istek/sn, `completed` |
| Elle denemeler | `[mock:invalid_json_once]` → arayüzde "2 denemede üretildi" (`llm_calls`: initial/invalid, repair/valid). 7.035 mesajlık gönderim sürerken `docker compose restart api`: dashboard 0,5 sn'de "yeniden bağlanıyor", 1 sn'de yeniden "Canlı"; gönderim tamamlandı, send-check gönderildi = kabul (SMS 3.353, e-posta 3.682), çift 0, kendi 429'u 0, tepe 93/92 |
| Commit mesajları | Faz 4'ün commit'lerinde ASCII dışı karakter 0 (R41) |
| Git geçmişinde env dosyası | yalnızca `.env.example` (R51b) |
| Sürümler | yerel Docker Engine 29.9.3 (linux/arm64) ve Compose v5.7.1; CI ubuntu-24.04 runner |
| Bağımsız denetim | requirements-auditor: Faz 4'ün R kimlikleri, alt madde düzeyinde. code-reviewer: M2, M3, M4 ve genişletmede birer koşu; kapanışta fazın 181 kod dosyası (kritik ve yüksek yok; 2 orta, 8 düşük) |
| `scripts/clean-clone-check.sh` (arm64, `f7dcfd7`) | exit 0, 97 sn: `.env`'siz up, port 8099 (`WEB_PORT`), smoke 12/12 (6/6 healthy, migrate-seed 0, postgres'in host portu yok), yeniden başlatmada seed aynı (5.000 kullanıcı, 10.790 olay), klonda `make test`: 30 Go paketi ve 109 web testi (R42a, R42d, R42f, R49c) |

**Durum güncellemesi**

| ID | Yeni durum | Kanıt |
|---|---|---|
| **R1** | kısmi | (a) TestBriefRules; (c) TestCreateIsIdempotent, TestListPagesNewestFirst, campaign-list.spec; (d) kampanya sayfası URL'den yüklenir. (b) hata alanın altında değil, formun altındaki uyarıda; NewCampaignView testi yok. |
| **R2** | tamam | (a) TestValidRuleIsAccepted, TestInvalidRulesAreRejectedWithPaths; (b) TestBrainSampleBrief, TestSampleBriefRule, e2e, api-smoke; (c) TestBrainPatterns, TestWarnings, segment-generate.spec, onayda kabul (send-flow.spec); (d) TestUninterpretableBriefChangesNothing; (e) TestGoldenSegmentRequest. |
| **R3** | kısmi | (a) TestInvalidRulesAreRejectedWithPaths; (b) TestCompiledSQLHoldsNoValues, TestInjectionValueStaysLiteral, api-smoke; (d), (e), (f) testli. (c)'nin ≤50 değer sınırı testsiz. |
| **R4** | kısmi | (b) TestCountMatchesTheReferenceQuery; (c) TestSendQueuesTheReachableAudience, TestFrozenAudienceMatchesTheCount; (d) 5.000 kullanıcıda ≤1 sn testi; (e) TestApproveRefusesAnEmptyAudience, TestSendRollsBackAnEmptyAudience. (a) ve (f)'nin arayüz kısmı testsiz. |
| **R5** | tamam | rule-list.spec, TestRegenerateAfterEditingTheBrief, segment-generate.spec, TestPutSegmentCountsTheAudience. |
| **R6** | tamam | TestCountMatchesTheReferenceQuery, TestBriefCannotBypassConsent, TestPrepareSkipsAndRendersOnce, TestFrozenAudienceIsWhatIsQueued, e2e (izinsize 0), api-smoke, TestEdgeCasesAreAtFixedIDs. |
| **R7** | tamam | (a) TestGenerateContentForTheSampleBrief; (b) TestStreamDeliversEarlyAndOften, content-stream.spec; (c) TestDiscardedDraftCarriesNoRawOutput; (d) TestMidStreamErrorSavesNothing, TestContentClientDisconnect; (e) api-smoke (ilk bayt 0,009 sn, son 4,35 sn); (f) TestContentRequestCarriesToneAndNoPersonalData. |
| **R8** | kısmi | (a) TestLimitsInTheWorstCase, TestPutContentChecks; (b) ortak vektörler; (c) TestContentScenariosForLimitsAndVariables; (e) content-stream.spec; (f) TestTheApprovedFooterGoesOut. (d)'nin düzenleyicide "aşımda kaydet pasif" kısmı testsiz. |
| **R9**–**R13** | tamam | requirements-auditor'ün alt madde tabloları; e2e'de her içerik onaylanan sürümün yeniden render'ına bayt bayt eşit (R13d). |
| **R14** | kısmi | (a) TestSendOfTheWholeSeedIsQuick, api-smoke 15 ms, CI 21 ms; (b) TestExpandCreatesTheMessagesOnce, worker testleri, e2e; (d) yalnızca mock sağlayıcı adresi, TestComposeRules. (c) Faz 5. |
| **R15** | kısmi | Mekanizma ve (d): TestSlotsAreSpaced, TestBatchFitsTheLease, TestTwoWorkersShareTheLimit, send-check'te tepe ≤ 100. (a)–(c) Faz 5. |
| **R16** | kısmi | (a), (b), (d) ve (c)'nin hata enjeksiyonu kısmı: TestSendQueuesTheReachableAudience, TestAcceptOnceThenReplay, TestParallelSendsMakeOneRun, e2e. Çökme kısmı Faz 5. |
| **R17** | kısmi | (a)–(e) testli (TestClassifyFollowsD4, TestBackoffIsDeterministicAndBounded, TestRetryAfterIsHonored, TestRejectionIsNotRetried, TestPermanentFailureStopsAtSix). (f)'nin bağlantı hatası kısmı ve (g) Faz 5. |
| **R18** | tamam | TestFaultRollIsDeterministic, TestAcceptOnceThenReplay, TestSameKeyWhileProcessingIs409, TestStaleReservationTakeover, TestLateAcceptAfterTakeoverIsRejected, TestStatusAndInspection, TestEnvParity. |
| **R20** | kısmi | (a)–(c), (e) testli; (d) Vitest ve elle deneme (api yeniden başlarken 1 sn'de "Canlı"). Yığın testi Faz 5. |
| **R21** | tamam | TestStatsAndEvents, TestGateRefusesForeignAndMalformedRequests, docs/api.md. |
| **R24** | tamam | TestInvalidRulesAreRejectedWithPaths, TestBrokenOutputIsRepairedThenRejected, TestRefusalIsNotRetried, TestMidStreamErrorSavesNothing. |
| **R25** | tamam | (a) TestBrokenOutputIsRepairedThenRejected; (b) TestInvalidOnceIsRepaired, TestGenerateShowsTheRepair ve elle deneme; (c) TestSQLInjectionInAGeneratedRuleIsRefused (3 deneme, kampanya değişmez) ve content-stream.spec'te elle yazma yolu. |
| **R26** | kısmi | (a)–(e): TestSlowAnswerTimesOut, TestStreamTimers, TestRateLimitHonoursRetryAfter, TestSDKRetriesAreOff, TestRefusalIsNotRetried, TestAuthAndRejectedRequestsAreNotRetried, TestContentClientDisconnect. (f) Faz 5. |
| **R27** | tamam | (a) `make test` key'siz üç koşu; (b) TestSandboxHasNoEgress; (c) bütün senaryolar testli, TestContentScenariosForLimitsAndVariables dahil. |
| **R28** | kısmi | (b), (c), (e), (g) eklendi: TestResolve, TestClientWireContract, TestGoldenSegmentRequest, TestGoldenContentRequest, app.spec. (d) Faz 5, (f) Faz 6. |
| **R29** | tamam | (a) CI'ın compose smoke işi ve yerel api-smoke, key'siz; (b) TestBrainSampleBrief, TestContentBrain; (c) TestStreamWireFormat; (d) `[mock:…]` testleri; (e) TestBrainDoesNotInvent. |
| **R30**, **R31** | tamam | TestSQLInjectionInAGeneratedRuleIsRefused, "as text" bileşen testleri, TestBriefCannotBypassConsent, TestNoPersonalDataReachesTheLLM; TestCanonicalization, TestStdlibCaseRulesAreNotTurkish. |
| **R32** | kısmi | (a) çağrı kaydı testli; gecikme ve token alanları testte okunmuyor. (c) kayıtta key yok (yapısal). (b) Faz 5, (d) bonus. |
| **R33** | tamam | TestCreateIsIdempotent, TestApproveReplayNeedsTheSameVersion, TestParallelSendsMakeOneRun, TestConcurrentEditsOneWins, TestConcurrentGenerationIsRefused; `-race` ile üç koşu. |
| **R34** | tamam | TestTransitionTable, TestMessageTransitionTable, TestMessageWritesFollowTheTable, TestStatusWritesOnlyInStateMachines. |
| **R36** | kısmi | (b) her uç için olumsuz test; (c) lint ve TestCompiledSQLHoldsNoValues; (d) TestGateRefusesForeignAndMalformedRequests; (e) TestPersonalDataIsMasked. (a) imaj taraması, (f), (g) sonra. |
| **R38** | kısmi | (b) kodda; log alanları ve `X-Request-ID` testsiz. |
| **R39** | kısmi | (b) onay, gönder ve üretim düğmeleri testli; oluştur ve kaydet testsiz. Diğer alt maddeler sonra. |
| **R42** | tamam | (a) arm64 temiz klon (`f7dcfd7`) ve amd64 CI; (b) 6/6 healthy, migrate-seed 0; (c) örnek akış (api-smoke ve tarayıcı); (d) temiz klonda yeniden başlatma, seed aynı; (e) README; (f) temiz klonda `WEB_PORT=8099`. |
| **R43** | tamam | (a) backend, frontend ve API düzeyi uçtan uca test (R44, TestSampleBriefEndToEnd) tek komutta (`make test`); (b), (c), (d) Faz 3'teki kanıtlar; (e) üç ardışık koşu; (f) 83–88 sn. |
| **R44** | tamam | TestSampleBriefEndToEnd: varsayılan hata enjeksiyonu altında `completed`, mesaj = kitle, çift 0, izinsize 0, SMS ≤ 160, konu ≤ 80, bayt bayt yeniden render, send-check. |
| **R48** | kısmi | (a) M4 tarifleri ve docs-check. (b) ai-session-export hiç koşmadı. |
| **R55** | tamam | Push ve PR'da lint, `make test`, compose smoke ve örnek akış (api-smoke); kırmızı koşular pipeline'ı kırdı (üç koşu, nedenleriyle); rozet. |

**Açık kalanlar**

- **Faz 5:**
  - Gereksinimler: R14c, R15a–c, R16c (çökme), R17f (worker düzeyinde bağlantı hatası), R17g (head-of-line testi), R20d (yığın testi), R22 (`/metrics`), R26f, R28d, R32a (gecikme ve token testi), R35, R37, R38b (log alanları testi), R40c, R45.
  - Arayüz testleri: R1b (hata alanın altında), R3c, R4a ve R4f, R8d, R39b.
  - Kapanış incelemesinin düşük bulguları:
    - `raw_output`'ta NUL değişimi ile kırpmanın sırası.
    - Son belirsiz denemenin durum sorgusu için kira payı.
    - Retry-After'ın `Date`'e göre okunmasının istemci testi.
    - Brief sayacının kırpılmış metni sayması.
    - Sonuç yazımı tekrarında `time.Sleep`.
- **Faz 6:** R28f, R46–R51; oturum kayıtlarının dışa aktarımı (R50, ai-session-export).
- **Diğer:** R19f (seed telefon bloğu varsayımı), R36a (imaj taraması), D18'deki Claude Code sandbox önerisi, R51a (repo erişimi).
- `faz-4` dalının master'a alınışı.

**Dışa aktarılacak oturumlar** (`ai-session-export`, kullanıcı başlatır): Faz 4'ün bu oturumu (M0–M5 ve kapanış) ve Faz 1–3 oturumları.

### Faz 5 — Dayanıklılık, gözlem, arayüz ve bonuslar (2026-11-30 – 2026-12-01, tag `faz-5`)

**Hedef (kullanıcı):** Kalan bütün geliştirme işi bu fazda biter; sonrasında yalnızca bağımsız inceleme ve teslim (Faz 6) kalır.

**Yapılanlar**

- **M0–M1, gözlem ve test altyapısı:**
  - api ve worker'da `/metrics` (D25): gönderim sayaçları korunan yazımdan sonra, kuyruk gauge'ları DB'den, LLM ve HTTP serileri api'de; `make metrics`.
  - Loglarda `request_id`, `campaign_id` ve `message_id`.
  - `llm_calls.first_event_ms`.
  - testkit'te kesilebilir TCP proxy ve kill -9 gibi worker çökmesi; S1–S39'un her biri etiketli bir testle (`TestEveryScenarioHasATest`).
- **M2, dayanıklılık (D26):**
  - Çökme, sağlayıcı ve veritabanı kesintisi, %100 hata ve SIGTERM testleri; DB kopukluğunda 503 `UNAVAILABLE`.
  - `make chaos` (beş adım, her biri send-check'le) ve `make scale-check`.
  - Gönderim ve varış damgaları gerçek anlardan; send-check iki tarafın 1 sn tepesini yazar.
- **M3, LLM ve güvenlik:**
  - Refusal fallback varsayılan kapalı (D20).
  - LLM uçlarına istemci başına hız sınırı (R36g, D19).
  - LLM hata matrisi, AI kayıtları paneli (R32d).
  - `make image-scan` (Trivy, R36a), `make smoke-live` (R28f), tek LLM SDK politikası (R61), seed telefon bloğu kaynakla (R19f, D11).
- **M4, arayüz boşlukları:** R1b, R3c, R4a, R4f, R8d, R39a–f testleri; tarayıcıda 375 ve 320 px keşfi ve bulguların düzeltilmesi.
- **Hız sınırı düzeltmesi (D2):**
  - CI'da bir saniyede 104–106 istek görüldü.
  - Önce worker'ın kendi temposu eklendi (yerel GCRA).
  - Sonra slotlar DB saatinden worker saatine eşlendi (ortak zaman referansı, kullanıcı kararı).
- **M5, tarayıcı E2E (R57, D27):** Playwright ile örnek brief'ten `Tamamlandı`'ya; gönderim sırasında api yeniden başlatma; `make e2e`, `make screenshots`, CI işi ve verify'ın 5. adımı.
- **Bonuslar:**
  - Zamanlanmış gönderim (R52, D28).
  - Arayüzün yeniden tasarımı (D29).
  - Kullanıcının diline göre içerik (R54) ve her dilde A/B (R53): metin setleri (D30). Ayrı dalda (`dev/faz-5-bonus`) yapıldı, kullanıcı kararıyla `dev/faz-5`'e birleştirildi.
- **Akış denetimi (D31):**
  - Dört salt okunur denetim yapıldı; kullanıcı üç grubu seçti (takılma ve çökme, kullanıcı veri kaybı, canlı durum ve kapanış).
  - İncelemesinin seçilen bulguları düzeltildi.
- **Kapanış düzeltmeleri** (kullanıcının seçimiyle, önce kırmızı testle; D31):
  - Kaybolan plan ya da iptal yanıtının anahtarı değişmiş kampanyada yeniden kullanılmıyor.
  - İçerik kaydının 409'unda "Güncel hâlini yükle".
  - Açık gönder diyaloğu ve plan formu kaydedilmemiş içerikte kapalı.

**Kararlar ve kayıt yerleri**

| Karar | Kayıt yeri |
|---|---|
| Gözlem: metrics ve loglar | D25 |
| Dayanıklılık testleri ve `make chaos`; provider-down adımında enjekte hatalar kapalı | D26 ve revizyonu |
| Tarayıcı E2E | D27 |
| Zamanlanmış gönderim | D28, D8 revizyonu |
| Arayüz düzeni ve görsel sistem | D29 |
| Metin setleri, dil ve A/B; md5 bölmesi kalır, R53'ün "≤ %2" ölçütü D30'a göre revize | D30, R53 |
| Akış denetimi ve kod incelemeleri | D31; D7 ve D13 revizyonları |
| Hız sınırı: kesin damgalar, iki tarafın tepesi, worker temposu, ortak zaman referansı | D2, D24 revizyonları |
| Refusal fallback varsayılan kapalı | D20 revizyonu |
| LLM'e istemci başına hız sınırı (api'nin saatiyle, D9 istisnası) | D19, D9 revizyonları |
| D18 sandbox kapalı kalır; imaj taraması | D18 revizyonu |
| Mac uykusundaki saat sıçraması düzeltilmeyecek, yalnızca gözlem | Bu kayıt |

**Kanıtlar** (kapanış kodu `db1edd7`; aksi yazılmadıkça)

| Kanıt | Sonuç |
|---|---|
| `make verify` | exit 0, 383 sn: lint 46 sn (golangci-lint, ESLint, vue-tsc, actionlint), test 127 sn, stack 9 sn (6/6 healthy, migrate-seed 0, smoke 13/13), api-smoke 135 sn (43 kontrol, 0 FAIL; örnek, demo ve bütün seed kampanyasında send-check; bütün seed'e gönder 18 ms), e2e 65 sn (1 passed, 16,8 sn) |
| `make test`, üç ardışık koşu | 127 (verify içinde), 158, 147 sn; üçü de exit 0, her birinde 30 Go paketi ve 210 web testi (R43e, R43f) |
| `make docs-check`, `make scrub-check` | exit 0; 0 bulgu |
| `make secrets-scan` | git geçmişi 39 commit ve commit'lenebilir dosyalar: sızıntı yok |
| GitHub Actions 46667217020 (`7ebdeb5`, ubuntu-24.04) | Yedi iş success: lint, make test, compose smoke, browser test, chaos, image scan, secret scan |
| chaos `rate` (CI, aynı koşu) | İki worker, iki kampanya aynı anda, hatalar kapalı (0 enjekte): kanal başına tepe gönderilen/varan 91/91; 2.000'i aşan kanalların ortalaması 89,4/sn (e-posta 6.987, SMS 6.356 mesaj); kendi 429'u 0; çift 0 (R15a–c, R37c) |
| chaos `kill-worker` (CI) | %30 civarında kill -9, 161 mesaj uçuşta; kira dolunca 161 mesaj yeniden alındı; `completed`, gönderildi = kabul, çift 0 (R35b, R35c, R16c) |
| chaos `provider-down` (CI) | Sağlayıcı 30 sn kapalı: `completed`, bir mesajın en çok 2 denemesi kesintiye düştü, kayıp 0, çift 0, tepe 95/94 (R35d) |
| chaos `db-down` (CI) | Postgres 20 sn kapalı: api 503, 1 sn'de kendiliğinden toparlandı, `completed`, çift 0 (R35e) |
| chaos `all-fail` (CI) | `completed_with_failures`, her mesaj 6. denemede `failed(exhausted)`, başka sonuç 0 (R35f) |
| api-smoke (CI, aynı koşu) | Örnek, demo ve bütün seed kampanyalarında send-check geçti; bütün seed'e (7.035 mesaj) gönder 17 ms (R14a); smoke-live mock'a karşı geçti (R28f) |
| Tarayıcı testi (CI, aynı koşu) | Örnek brief yeni kampanya sayfasından `Tamamlandı`'ya, gönderim sırasında api yeniden başlatıldı; 1 passed (16,3 sn) (R57, R20d) |
| `make scale-check` (yerel arm64) | 100.000 kullanıcı: bütün tabanın sayımı 0,96 sn (sınır 2 sn); gönder 0,22 sn, 139.454 mesaj gönderden 0,36 sn sonra kuyrukta (sınır 30 sn) (R37b; README'de) |
| Kapsam, `go test -cover` (yerel) | segment %80,3; content %90,7; dispatch %80,4; llm %89,6; jsonx %69,0 (R40c: jsonx eşiğin 1 puan altında) |
| Hız sınırının geçmişi (CI) | Düzeltmeden önce: ce6d5c1 demo SMS varış 104 (+5 sağlayıcı 429'u); a1bf432 örnek SMS 106/106 (+6). Sonra 7de2ef4 (46605299710): api-smoke ve chaos'ta 91–95, kendi 429'u 0 |
| Kırmızı CI koşuları | e1df6e0 (46581906202): chaos provider-down'da 1 SMS `failed` (enjekte hatalar açıktı; D26 revizyonu). ce6d5c1 ve a1bf432: yukarıdaki hız ihlalleri (D2) |
| Commit mesajları | Faz 5'in 14 commit'inde ASCII dışı karakter 0 (R41) |
| Git geçmişinde env dosyası | yalnızca `.env.example` (R51b) |
| Bağımsız denetim | requirements-auditor: fazın R kimlikleri alt madde düzeyinde (aşağıdaki tablo). code-reviewer: her kilometre taşında, denetim düzeltmelerinde (0 kritik, 0 yüksek, 7 orta, 10 düşük) ve kapanışta fazın 178 kod dosyasında (0 kritik, 0 yüksek, 3 orta, 3 düşük; ortalar düzeltildi) |
| `scripts/clean-clone-check.sh` (arm64, `db1edd7`) | exit 0, 144 sn: `.env`'siz up, smoke 13/13 (6/6 healthy, migrate-seed 0, postgres'in host portu yok, root süreç yok), ikinci up'ta seed yeniden yüklenmedi, klonda `make test`: 30 Go paketi ve 210 web testi (R42a, R42d, R49c) |

**Durum güncellemesi**

| ID | Eski → yeni | Kanıt |
|---|---|---|
| R1 | kısmi → tamam | (b) ui-gaps.spec: hata alanın altında, sayaç kırpılmış metni sayar |
| R3 | kısmi → tamam | (c) TestListLengthsAreCountedAsSent (50 geçer, 51 kalır) |
| R4 | kısmi → tamam | (a), (f) ui-gaps.spec; TestSendSkipsAClosedChannel |
| R8 | kısmi → tamam | (d) ui-gaps.spec: kalan karakter, aşımda kaydet ve onay pasif |
| R14 | kısmi → tamam | (c) TestCrashAndRestartInTheMiddleOfALargeSend, TestAPIRestartDuringASend |
| R15 | kısmi → tamam | (a)–(c) chaos rate (CI): 91/91, ortalama 89,4/sn, iki worker iki kampanya; TestTwoWorkersShareTheLimit, pacing testleri |
| R16 | kısmi → tamam | (c) TestWorkerDiesBeforeTheResponse, chaos kill-worker |
| R17 | kısmi → tamam | (f) TestProviderOutageIsRetried; (g) TestABackingOffMessageDoesNotBlockTheOthers |
| R19 | kısmi → tamam | (f) D11 revizyonu (BTK raporu); TestShapeOfTheData, TestEdgeCasesAreAtFixedIDs |
| R20 | kısmi → tamam | (d) send-flow.spec, tarayıcı testi, TestAPIRestartDuringASend |
| R22 | açık → tamam | TestWorkerMetricsMatchTheDatabase, api metrics testleri, TestMetricsAreDocumented |
| R26 | kısmi → tamam | (f) errors.spec, LLM hata matrisi testleri |
| R28 | kısmi → tamam | (d) TestTheAPIKeyNeverLeaves, web derlemesinde key deseni; (f) smoke-live (key yoksa 2; CI'da mock'a karşı) |
| R32 | kısmi → tamam | (a) gecikme, token ve first_event testli; (d) TestTheCampaignListsItsLLMCalls, llm-calls.spec |
| R35 | açık → tamam | (a) TestShutdownReleasesWaitingMessages; (b)–(f) crash, outage testleri ve chaos'un beş adımı (CI) |
| R36 | kısmi → kısmi | (g) tamam: ratelimit testleri, root olmayan konteynerler. (a) imajlar zafiyet için taranıyor, gizli bilgi için taranmıyor (repoda secrets-scan 0). (f) README'de giriş ve yetki yokluğu sınırlaması yok: Faz 6 |
| R37 | açık → tamam | (a) enqueue tek INSERT…SELECT; (b) scale-check 0,96 sn / 0,36 sn, README; (c) chaos rate iki worker, TestTwoWorkersShareTheLimit |
| R38 | kısmi → tamam | (b) TestEveryRequestLogLineCarriesTheRequestID; TestWorkerDiesBeforeWritingTheResult (worker satırında campaign_id ve message_id) |
| R39 | kısmi → kısmi | (c), (d), (e) tamam. (a) kampanya sayfasının yükleme ve hata durumu testsiz; (b) içerik kaydında çift tıklama testsiz; (f) yokluk kanıtlanamaz, D31'in 4. grubu açık |
| R40 | kısmi → kısmi | (c) dört paket ≥ %80, jsonx %69,0 |
| R45 | açık → tamam | TestEveryScenarioHasATest (S1–S39) ve olumsuz sınıfların testleri |
| R52 | açık → kısmi | Planlama, iptal, geçmiş ve uzak an, tek başlatma (8 eşzamanlı), kapalıyken geçen plan, İstanbul saati testli. ±5 sn sapma ölçülmüyor (testler saati ileri alır) |
| R53 | açık → tamam | TestABSplitsEachLanguage, api languages testleri, send-flow.spec (kol payları) |
| R54 | açık → tamam | TestEnglishRecipientsGetTheEnglishSet, sets_test, api languages testleri. "Desteklenmeyen dil → tr" yapısal (seed'de üçüncü dil yok) |
| R57 | açık → tamam | sample-brief.e2e.ts; CI'ın browser test işi (46667217020) |
| R61 | açık → tamam | TestOnlyTheAnthropicSDKIsAnLLMClient |

**Açık kalanlar**

- **Faz 6 (teslim):**
  - R46 README'nin tamamı: mimari özeti, yapılmayanlar listesi, 5. satırdaki "iskelet", terim birliği, R36f sınırlaması, CI iş listesinde e2e.
  - R47 DECISIONS gözden geçirmesi: auditor'ün bulduğu kaymalar (architecture'da R28d ve S15 cümleleri ile README bölümü; D30'daki eski "%2"; D24'teki "R15a–c Faz 5").
  - R48b ve R50: oturum kayıtlarının dışa aktarımı.
  - R49c, R51.
- **Gereksinim boşlukları:** R36a (imajlarda gizli bilgi taraması), R39a ve R39b'nin iki testi, R40c (jsonx kapsamı), R52 (±5 sn ölçümü).
- **Bilerek açık bırakılan inceleme bulguları:**
  - D31: denetimin 4. grubu, denetim incelemesinin düşükleri, kapanış incelemesinin üç düşüğü.
  - D29 ve D30'un seçilmeyen maddeleri.
  - M3 ve M4 incelemelerinin seçilmeyen düşükleri:
    - /llm-calls sınırsız;
    - smoke-live'ın JSON hata kodu ve portu;
    - en az yetki (smoke-live'da migrator, Trivy root);
    - AI kayıtları panelinin kendini yenilememesi;
    - image-scan'in SIGINT temizliği;
    - Idempotency-Key'in eski brief'e dönüşte yenilenmesi;
    - kampanya sayfasında BRIEF_* hatasının yeri;
    - discardText'in sonuç adlarına testsiz bağlı olması.
- **Gözlemler:**
  - 2026-12-01 01:25–01:35'te Mac kapağı kapandı, 9 dk 45 sn uyudu. Uyanınca DB saati ileri atladı, Go'nun monoton saati atlamadı. Kanal başına 1 sn'de 181 istek gitti ve 67 mesaj `failed(exhausted)` oldu. Kullanıcı kararı: düzeltilmeyecek.
  - 2026-12-01 07:24'te disk doldu ve Docker VM çöktü. Kullanıcı onayıyla önbellekler temizlendi.
- **Dallar:** `dev/faz-5`'in master'a alınışı kullanıcı kararı. `faz-4` adında hem dal hem tag var (komutlarda tam ref).

**Dışa aktarılacak oturumlar** (`ai-session-export`, kullanıcı başlatır): Faz 5'in bu oturumu (M0–M5, bonuslar, denetim ve kapanış), önceki fazların oturumları.

### Faz 6 — Teslim (2026-12-01, tag `faz-6`)

**Hedef (kullanıcı):**
- README'yi bitir.
- Dokümanları kodla karşılaştırıp düzelt; requirements.md'yi son hâline getir.
- Tekrar eden inceleme bulgularına kalıcı önlem al.
- CLAUDE.md'yi sadeleştir.
- `dev/faz-5`'i master'a al.
- Teslim çıktılarını (repo, `docker compose up`, `make test`, README, DECISIONS, `ai-sessions/`) hazırla.

**Yapılanlar**

- **README:**
  - "İskelet" notu kaldırıldı.
  - Eklenenler: değerlendiren için kısa yol, örnek brief'le deneme, mimari özeti (şema, servisler, akış, ana kararlar), health check ve metrics uçları, env tablosu, bağımlılık yönü, son ölçümler.
  - "Bilinen sınırlamalar" ve "Geliştirme fırsatları": gerçek Claude API'siyle denenmedi; A/B'de kazanan yok; kendine test gönderimi, sıklık sınırı, sessiz saatler, İYS ve SMS ret talimatı, UCS-2.
- **Doküman–kod denetimi:**
  - Dört ajan README, api.md, DECISIONS, architecture ve requirements.md'yi kodla karşılaştırdı; 60'tan fazla sapma düzeltildi.
  - Hiçbiri bir kararın özünü değiştirmedi. Hepsi alınmış kararların (D25–D31, D20 ve R53 revizyonları) eski metinlere işlenmemiş hâliydi.
  - Yapılmayan bonuslar (R56, R58–R60) için durum değeri "yapılmadı".
- **D32 (kullanıcının seçtiği üç grup):**
  - Lint: `time.Sleep` ve karar paketlerinde `time.Now` lint hatası; gerekçeli istisna zorunlu (nolintlint). Var olan 29 bekleme gerekçelendirildi.
  - Tek okuyucular: panik logu yalnızca `logx.PanicValue` ile; Retry-After'ın tek okuyucusu `httpx.RetryAfter`.
  - Arayüz:
    - ErrorBanner 409'da "Tekrar dene" göstermez.
    - Idempotency-Key yalnızca `src/api/keys.ts`'ten gelir.
    - Her Vitest testi en az bir doğrulama yapar.
  - Doküman policy testleri: tanımlı atıflar, var olan test adları, §8'de kanıt, belgelenmiş rotalar ve mock senaryoları.
- **CLAUDE.md:** Yinelenen bölümler (komutlar, D18, NFC açıklamaları, "Son doğrulama" sütunu) bağlantıya çevrildi. CLAUDE.md'den düşen bilinen sınırlar D18'e taşındı.
- **Master ve repo:**
  - `dev/faz-5` master'a fast-forward ile alındı.
  - Repo public yapıldı (kullanıcı kararı; commit'lerdeki e-posta adresinin görüneceği bilerek).
- **Oturum dökümü:** Tek oturum (Faz 1–6) tam metin Markdown olarak `ai-sessions/`'ta (kullanıcı teyidi: case boyunca başka oturum ya da AI aracı yok):
  - ana döküm ve 55 ajan dökümü;
  - 118 görüntü;
  - yerel yol, kullanıcı adı, git kimliği, ad ve soyad temizlendi; scrub ve gitleaks bulgusu olan örnek değerler `<redacted>`.
- **Kapanış düzeltmeleri** (kullanıcının seçimiyle, önce testle):
  - Veri değiştiren istek artık anahtarsız gönderilmez (`request()` reddeder); kampanya düzenleme, kitle üretimi, kural ve içerik kaydı da eylem anahtarı taşır.
  - Yeni kampanya formunun anahtar testleri eklendi.

**Kararlar ve kayıt yerleri**

| Karar | Kayıt yeri |
|---|---|
| Tekrar eden bulgulara kalıcı önlemler; kapanış incelemesi | D32 |
| CLAUDE.md sadeleştirmesi; bilinen sınırlar D18'de | D18 revizyonu |
| Repo public; master fast-forward; tek oturumun tam metin dökümü, ad ve soyad `<redacted>` | Bu kayıt |
| Doküman sapmaları kararın özünü değiştirmediği için sorulmadan düzeltildi | Bu kayıt |

**Kanıtlar** (kapanış kodu `6ccd1f7`; `make verify` ve üç `make test` koşusu scrub düzeltmesinden önceki `d296487` koduyla; aksi yazılmadıkça)

| Kanıt | Sonuç |
|---|---|
| `make verify` | exit 0, 524 sn: lint 40 sn, test 246 sn, stack 9 sn (6/6 healthy, migrate-seed 0, smoke 13/13), api-smoke 137 sn (43 kontrol, 0 FAIL; bütün seed'e gönder 16 ms; üç kampanyada send-check), e2e 92 sn (1 passed, 19,4 sn) |
| `make test`, üç ardışık koşu | 246, 256, 254 sn; üçü de exit 0; her birinde 30 Go paketi ve 217 web testi (R43e, R43f). Faz 5'e göre uzun: disk için Docker build cache'i silinmişti, imajlar baştan derlendi (muhtemel neden, ölçülmedi) |
| `make docs-check`, `make scrub-check`, `make secrets-scan` | exit 0; 0 bulgu; gitleaks git geçmişinde ve dosyalarda sızıntı bulmadı |
| GitHub Actions | 46693025424 (`2973c4c`) ve 46721880657 (`d54789e`), master: yedi iş success |
| Temiz klon (R49c), elle | GitHub'daki master (`2973c4c`) boş klasöre klonlandı, `.env` yok. Proje adı yerel volume'a dokunmamak için `-p scc-fresh`. `docker compose up`: altı servis healthy, `/healthz` 200. Klonda `make test` exit 0, 150 sn |
| `scripts/clean-clone-check.sh` | İlk koşu (`d296487`) exit 2: policy paketi 5 dk'yı aştı (`TestAISessionsAreClean` 34 MB'lık oturum dökümünde 250 sn), iki zamanlama testi CPU yükünde süresini kaçırdı. scrub'a kural başına ön koşul eklendi (22 sn; D32). Yeniden koşu (arm64, `6ccd1f7`): exit 0, 198 sn; `.env`'siz up, smoke 13/13 (6/6 healthy, migrate-seed 0, postgres'in host portu yok, root süreç yok), ikinci up'ta seed yeniden yüklenmedi, klonda `make test` 30 Go paketi ve 217 web testi (R42a, R42d, R49c) |
| Repo erişimi (R51a) | `gh repo view`: PUBLIC; giriş yapmadan repo sayfası ve README 200 |
| Git geçmişinde env dosyası (R51b) | yalnızca `.env.example`; gitleaks geçmişte sızıntı yok |
| Commit mesajları | Faz 6'nın commit'lerinde ASCII dışı karakter 0 (R41) |
| Bağımsız denetim | requirements-auditor: R46–R51, R40a, R36f ve D32 önlemlerinin varlığı. code-reviewer: D32 değişikliklerinde 0 kritik, 0 yüksek, 4 orta, 9 düşük; iki orta düzeltildi, açık kalanlar D32'de |
| D32'nin ilk koşuları | Kanıt testi kanıtsız iki §8 satırı buldu (R19, R43); bulgu türünü yakalayan iki eski test kırıldı ve düzeltildi; lint ve ESLint kuralları deneme dosyalarıyla doğrulandı |

**Durum güncellemesi**

| ID | Eski → yeni | Kanıt |
|---|---|---|
| R40 | kısmi → kısmi | (a) README'de bağımlılık yönü (koddan çıkarıldı, döngü yok). (c) jsonx %69,0 |
| R46 | açık → tamam | README (kurulum, mimari şeması, akış, test komutları, env tablosu, LLM seçimi, sınırlamalar, kapsam dışı, fırsatlar); TestDocsMentionOnlyExistingMakeTargets; TestEnvParity |
| R47 | açık → tamam | DECISIONS D0–D32, Ek B'nin 8 sorusu; TestEveryReferenceIsDefined; doküman denetimi |
| R48 | kısmi → tamam | (a) CLAUDE.md; (b) her araç koştu: ai-session-export bu fazda (`d54789e`), diğerleri önceki kayıtlarda; TestAgentFrontmatter, TestSkillFrontmatter |
| R49 | kısmi → tamam | (a), (b) `make docs-check`; (c) temiz klon (elle, `2973c4c`) ve clean-clone-check.sh; (d) TestEnvParity |
| R50 | kısmi → tamam | (a) `ai-sessions/` tam döküm ve 55 ajan; (b) ai-sessions/README.md; (c) başka AI aracı yok; (d) `make scrub-check` 0, TestAISessionsAreClean |
| R51 | kısmi → kısmi | (a) repo public (`gh repo view`); (b) gitleaks ve geçmişte yalnızca `.env.example`. (c) teslim anı kullanıcının mailiyle |

**Açık kalanlar**

- **Gereksinimler:**
  - R51c: teslim, kullanıcı maili gönderince.
  - R36a: imajlarda gizli bilgi taraması.
  - R39a ve R39b'nin iki testi.
  - R40c: jsonx %69.
  - R52: ±5 sn ölçülmedi.
- **D32'deki açık düşükler ve önceden var olan iki orta bulgu.**
- **Seçilmeyen önlemler:**
  - recover'lı goroutine sarmalayıcısı, `statement_timeout`;
  - mutasyon düğmelerinin dirty kilidi;
  - bayat yanıt yardımcısı;
  - Türkçe uzunluk kenarları;
  - testsiz değişiklik kuralı.

**Dışa aktarılan oturumlar:** Tek oturum (Faz 1–6) ve 55 ajanı, `ai-sessions/2026-11-28-faz-1-6-teslim.md`. Export bu kapanıştan önce alındı; kapanışın kendi adımları dökümde yok.

## Ek A — İzlenebilirlik

**C → R**

| Case ifadesi | R |
|---|---|
| Uçtan uca: hedef kitle + SMS/e-posta, onay, gönderim, canlı durum | R1, R2, R7, R13, R14, R20, R44 |
| Kitleyi tanımlama, kanal metni, karakter limitleri | R2, R7, R8, R9 |
| "Gerisini Claude önerir, son kararı insan verir" | R5, R13 |
| Akış 1: segment kuralı + kaç kişiye gideceği | R2, R4 |
| Akış 2: SMS/e-posta stream | R7 |
| Örnek brief'teki ton ("Samimi ama kısa olsun") | R7f |
| Akış 3: önizleme, düzenleme, onay | R5, R11, R13 |
| Akış 4: kuyruk → mock provider | R14, R18 |
| Akış 5: dashboard | R20 |
| Gerçek kimseye mesaj yok; sahte alıcılar | R14d, R18, R19 |
| Kitle: backend doğrulaması, SQL değil | R3 |
| Kitle: kanal izni | R6 |
| İçerik: 160 / 80 | R8, R9 |
| İçerik: `{{first_name}}` | R10 |
| Gönderim: asenkron, 100/sn/kanal | R14, R15 |
| Gönderim: iki kez yok, retry | R16, R17 |
| Takip: canlı durum, metrics, health | R20, R21, R22, R23 |
| AI: yapılandırılmış JSON + backend kontrolü | R24, R25 |
| AI: mock LLM ile test | R27 |
| AI: "çıktısını güvenilir hale getir" | R24–R26, R30, R31 |
| Kaynaklar: `.env`, `.env.example` | R28 |
| Kaynaklar: seed | R19 |
| Kaynaklar: mock provider (hata, gecikme, 429) | R18 |
| Teknoloji: Vue, Go/PHP, serbest DB/kuyruk | R61, R47 |
| Teslim: repo, compose, make test, README, DECISIONS, ai-sessions | R51, R42, R43, R46, R47, R50 |
| Kapsam notu | §5, R46 |
| Bonus | R52–R55 |
| AI araçları kullanımı | R50 |
| Değerlendirme ağırlıkları | §5 |
| Teslim süresi 7 gün | R51 |

**B → R**

| Beklenti | R |
|---|---|
| Beklenen sistem (uçtan uca, gönderim yönetimi, canlı takip) | R1–R23 (R56, R58) |
| Teslim edilecekler | R42, R43, R46, R47, R50, R51 |
| Mimari: uyum, sorumluluk ayrımı, güvenlik, ölçeklenebilirlik, sürdürülebilirlik, sadelik, alternatifler | R36, R37, R40, R47 |
| AI çıktılarının doğruluğu ve güvenli işlenmesi | R12, R24, R25, R30, R31 |
| Veri doğrulama ve kullanıcı izinleri | R1, R3, R6, R11, R36b, Y1 |
| Eşzamanlı işlemler ve tekrar eden istekler | R16d, R33, R39b |
| Hata durumları, retry, dayanıklılık | R17, R26, R35 |
| Mesaj gönderim güvenilirliği | R14–R18 |
| Temel akışın uçtan uca çalışması | R44 |
| Olumlu + olumsuz testler | R45 |
| Çalıştırılabilir, doğrulanabilir testler | R43 |
| README ile ek müdahalesiz kurulum | R42, R49 |
| Mock servislerle key'siz test | R18, R27, R29 |
| FE–BE bütünlüğü | R39, R44 (R57) |
| Modülerlik, güncel dokümantasyon, AI yönergeleri, çalışan komutlar | R40, R46, R48, R49 |
| Önce core; uçtan uca özellik; README'de sınırlamalar | §5, R39f, R46 |
| AI oturum kayıtları | R50 |
| Kısıtlar: key yok, Go/Vue, dil | R27–R29, R41, R61 |
| Faz 1 kapanış notları | R7f, R9e, R12b, R48b; R tablolarındaki Durum sütunu |

## Ek B — Review görüşmesinde beklenen sorular (yanıtları DECISIONS.md'de)

- Neden Claude'a salt-okunur bir replikada SQL yazdırmadık?
- Gönderim "exactly-once" mı? Değilse nasıl "etkin olarak bir kez"?
- Hız sınırlayıcı worker'lar arasında nasıl paylaşılıyor; retry'lar bütçeye dahil mi?
- 1 milyon alıcıda ne olur (kitle çıkarımı, kuyruğa alma, 100/sn ile toplam süre)?
- Key olmadan prompt'ların çalıştığını nereden biliyorsunuz?
- İYS / "RET" ret metni 160 karakter sınırına nasıl sığar (Y25)?
- Claude ile insan ayrıştığında ne olur (yumuşak/sert kurallar, R13g)?
- Gerçek sağlayıcı idempotency desteklemiyorsa tekillik nasıl korunur (Y9)?
