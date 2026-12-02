# Teknik Kararlar

**Belge durumu:** Kabul edildi (Faz 2, 2026-11-28). D0–D15'in hepsi kabul edildi. D2'de veritabanı satırı bilinçli olarak tutuldu; review notu D2'de. 2026-11-29: D1–D4 revize edildi (kayıp ve çift gönderim senaryoları: architecture.md §10). Aynı gün bağımsız tasarım incelemesinin bulgularıyla D1–D6, D8–D10, D12, D13 ve D15 revize edildi (bölüm: [Bağımsız tasarım incelemesi](#bağımsız-tasarım-incelemesi-2026-11-29)). Mimari genişletmenin ardından D16 (çalışma zamanı sınırları) eklendi ve D13 revize edildi. Faz 3'te D17 (iskelet) ve D18 (gizli bilgi korumaları ve CI) eklendi; D16 uygulamadaki ölçümlerle düzeltildi. Faz 4'te D19 (API sözleşmesi), D20 (LLM istemcisi ve çalıştırma döngüsü), D21 (mock-llm ve api-smoke), D22 (içerik ve doğruluk kontrolleri), D23 (akışlı içerik üretimi) ve D24 (gönderim hattı, iki kontrol, asenkron genişletme) eklendi; D0–D8, D10 ve D13–D16 revize edildi (D21, D22 ve D24 aynı gün M4'te). Faz 5'te D25 (gözlem), D26 (dayanıklılık testleri), D27 (tarayıcı testi), D28 (zamanlanmış gönderim), D29 (arayüz düzeni ve görsel sistem), D30 (metin setleri: kullanıcının diline göre içerik) ve D31 (akış denetimi) eklendi; D2, D5, D7, D8, D9, D11, D13, D18, D19, D20 ve D24 revize edildi (D25, D26 ve D29 aynı gün). Faz 6'da (2026-12-01) D32 (tekrar eden bulgulara kalıcı önlemler) eklendi; belge koda karşı denetlendi, bayat ifadeler düzeltildi.

- Mimari: [docs/architecture.md](docs/architecture.md)
- Gereksinimler: [docs/requirements.md](docs/requirements.md) (R1–R61, Y1–Y25)

Her karar şu başlıklarla yazılır: bağlam, seçenekler, karar, gerekçe, bedel, ilgili gereksinimler, durum. Durum değerleri: Önerildi / Kabul / Değiştirildi.

## Özet

| ID | Konu | Karar | Durum |
|---|---|---|---|
| D0 | Mimari | Seçenek A: Postgres merkezli | Kabul |
| D1 | Kuyruk | `messages` tablosu; `SKIP LOCKED` ile kiralama; deneme sayısı ve çökme sayısı ayrı | Kabul |
| D2 | Global 100/sn | Postgres'te kanal başına GCRA satırı, 90/sn | Kabul |
| D3 | Çift gönderim | Tekil kısıtlar + korunan yazımlar + deterministik idempotency anahtarı | Kabul |
| D4 | Retry | Bekleme satırda (`next_attempt_at`); hata sınıfları; toplam bekleme ≤ 5 dk | Kabul |
| D5 | Segment kuralı | Düz, sürümlü, beyaz listeli JSON DSL; "yorumlanamadı" sonucu | Kabul |
| D6 | LLM akışı | Resmî Go SDK + wire uyumlu mock-llm; base URL ile geçiş | Kabul |
| D7 | Canlı güncelleme | SSE, 500 ms'lik tam anlık görüntüler | Kabul |
| D8 | Durum makineleri | Az durumlu kampanya ve mesaj makinesi; CAS geçişleri | Kabul |
| D9 | `make test` | Docker içinde, internetsiz ağda; zaman `app_now()` ile ileri sarılır | Kabul |
| D10 | Yetki kapsamı | Giriş yok; localhost sınırı; CSRF ve DNS rebinding koruması | Kabul |
| D11 | Seed alanları | Kullanıcı + olay tablosu; deterministik; açılışta kaydırma | Kabul |
| D12 | "Gönderildi"nin anlamı | Sağlayıcının kabulü; teslim değil | Kabul |
| D13 | Tekrarlanan istek ve eşzamanlı düzenleme | `Idempotency-Key`, kampanya sürümüyle CAS, `If-Match`, üretim kirası | Kabul |
| D14 | Teknoloji yığını | PostgreSQL 16, `net/http`, pgx, goose, `jsonschema/v6`, Vue 3 + Vite, nginx | Kabul |
| D15 | Faz 1'den kalan noktalar | Abonelikten çıkma bağlantısı, CTA bağlantısı, NFC, eşikler | Kabul |
| D16 | Çalışma zamanı sınırları | Host'a tek açık port; worker, mock'lar ve postgres internetsiz; bileşen başına DB rolü; servis başına secret | Kabul |
| D17 | Faz 3 iskeleti | Tek backend Dockerfile, distroless + probe, digest'le sabit imajlar, deterministik seed, politika testleri | Kabul |
| D18 | Gizli bilgi korumaları ve CI | `.env` deny kuralları, bash-guard hook'u, gitleaks pre-commit, GitHub Actions CI | Kabul |
| D19 | API sözleşmesi ve istek kapısı | ETag/If-Match, hata kodu kayıt defteri, alan bazlı hatalar, aynı origin, 405; LLM üretimine istemci başına hız sınırı | Kabul |
| D20 | LLM istemcisi ve çalıştırma döngüsü | SDK v2 beta, ortamdan okumayan istemci; retry ≤ 2, onarım ≤ 2, ≤ 5 çağrı; refusal fallback varsayılan kapalı (Faz 5); kira + CAS | Kabul |
| D21 | mock-llm ve api-smoke | Wire uyumlu mock, gerçek API'nin 400'leri, Türkçe beyin, `[mock:<senaryo>]` yönergesi | Kabul |
| D22 | İçerik ve doğruluk kontrolleri | Kitlenin en kötü durumunda sınırlar, tek geçişli render, normalleştirilmiş olgularla R12 uyarıları | Kabul |
| D23 | Akışlı içerik üretimi | POST + SSE olay kataloğu, artımlı alan ayrıştırıcı, bayt sayan zamanlayıcılar | Kabul |
| D24 | Gönderim hattı ve iki kontrol | Deneme kaydı, dashboard'da istek/sn ve gönderildi/sn, demo brief, send-check; gönderde dondurulan kitle ve worker'da genişletme (R14a) | Kabul |
| D25 | Gözlem: metrics ve loglar | api ve worker'da iç ağdan `/metrics`; olay sayaçları korunan yazımdan sonra, kuyruk gauge'ları DB'den; LLM serileri api'de; `make metrics` | Kabul |
| D26 | Dayanıklılık testleri | `make test`'te kesilebilir TCP proxy ve kill -9 benzeri worker çökmesi; S1–S39'un her biri etiketli bir testle | Kabul |
| D27 | Tarayıcıda uçtan uca test | Playwright, web konteynerinin ağında; örnek brief'ten `Tamamlandı`'ya tek senaryo, gönderim sırasında api yeniden başlatma; CI işi ve verify'ın 5. adımı | Kabul |
| D28 | Zamanlanmış gönderim | Yeni durum `scheduled` ve `send_at`; worker her saniye zamanı geleni Gönder gibi başlatır (o anın kitlesi), iptal ve iki worker arasında tek kazanan; İstanbul saati | Kabul |
| D29 | Arayüz düzeni ve görsel sistem | Adım çubuğu, iki sütun (iş ve özet), kitle hunisi, yazarken önizleme; gönderim başlayınca dashboard üstte, kurulum katlanır; renk belirteçleri, açık ve koyu tema; liste sunucuda duruma göre süzülür | Kabul |
| D30 | Metin setleri: kullanıcının diline göre içerik ve A/B varyantları | Kampanya Türkçenin yanında İngilizce de yazılabilir; model iki seti tek çağrıda yazar, her set ayrı doğrulanır; dili İngilizce olan alıcıya İngilizce set, geri dönüş metinleri ve sistem satırları gider | Kabul |
| D31 | Akış denetimi: takılma, veri kaybı ve canlı durum | Worker döngüleri panikte ölmez; başarısız kampanya ve plan geri çekilir; dispatcher'da DB süre sınırı; bayat kural kimseyi seçmez; arayüz kaydedilmemiş düzenlemeyi ve yanlış kampanyayı korur; canlı durum veritabanına ulaşamayınca bunu söyler; kapanış kitle üretimini de keser; tekrar edilen yanıt işaretlenir | Kabul |
| D32 | Tekrar eden bulgulara kalıcı önlemler | `time.Sleep` ve karar paketlerinde `time.Now` lint hatası (gerekçeli istisna); panik loglama, Retry-After, doküman atıfları ve kanıt için policy testleri; ErrorBanner'da 409 ve tek anahtar yardımcısı; her Vitest testinde doğrulama | Kabul |

---

## D0 — Mimari seçeneği

- **Bağlam:** Sistem, brief'ten kitle ve içerik üretir; onaydan sonra kanal başına en fazla 100/sn ile gönderir ve durumu canlı gösterir. Bunu tekrarsız, çökmeye dayanıklı ve tek komutla kurulabilir biçimde yapmalı. Bugünkü yük:
  - sağlayıcıya saniyede en fazla 200 çağrı;
  - saniyede 1.000'in altında yazma;
  - en fazla 100 bin alıcı.
- **Seçenekler:**
  - **A — Postgres merkezli:** Veri, kuyruk, hız sınırı ve koordinasyon Postgres'te.
  - **B — Postgres + Redis:** Kuyruk (Stream), hız sınırı (Lua GCRA) ve pub/sub Redis'te; Postgres'ten Redis'e outbox ve aktarıcı.
- **Karar:** A.
- **Gerekçe:**
  - Tek kalıcı bağımlılık var.
  - Kuyruğa alma, durum geçişiyle aynı transaction'da yapılır; outbox, aktarıcı ve mutabakat gerekmez.
  - Kuyruk durumu dashboard durumuyla aynı olduğu için R20c tek sorguyla tutar.
  - Her garanti bir SQL ifadesidir ve gerçek Postgres'te test edilir.
  - B'nin avantajı (serbest yatay ölçek) yalnızca ölçek yolunda işe yarıyor. Mesaj başına durum güncellemesi B'de de Postgres'e gittiği için DB yükünü de azaltmıyor.
- **Bedel:** Büyük ölçekte kuyruğun Kafka'ya taşınması gerekir (architecture.md §9).
- **Revizyon (2026-11-30, asenkron genişletme):** Gönder transaction'ı durum geçişini ve dondurulan kitle listesini yazar; mesajları worker aynı Postgres'te bu listeden oluşturur (D1, D24). Liste bir tür outbox'tır, ama aynı veritabanında, tek transaction'la işlenir; aktarıcı ve mutabakat yine gerekmez.
- **İlgili:** R14, R15, R16, R20, R35, R37, R42.
- **Durum:** Kabul (2026-11-28; 2026-11-30'da Faz 4'te revize edildi).

## D1 — Kuyruk

- **Bağlam:** Gönderim asenkron olmalı (R14); API ya da worker yeniden başlasa da bekleyen mesaj kaybolmamalı (R14c, R35).
- **Seçenekler:**
  - (a) `messages` tablosu kuyruk olarak (`FOR UPDATE SKIP LOCKED`);
  - (b) River (Postgres tabanlı iş kütüphanesi);
  - (c) Redis Streams + outbox;
  - (d) RabbitMQ;
  - (e) süreç içi kanal (kalıcı değil, R14c'yi karşılamaz).
- **Karar:** (a).
  - Kiralama tek bir ifadedir: `UPDATE … WHERE id IN (SELECT … ORDER BY next_attempt_at LIMIT n FOR UPDATE SKIP LOCKED)`. İfade durumu `in_flight` yapar, yeni bir `lease_token` verir ve `next_attempt_at = app_now() + 30 sn` yazar (`app_now()`: D9).
  - Böylece kirası dolan mesaj yeniden "zamanı gelmiş" olur: tek koşul, tek kısmi indeks.
  - Kiralama, HTTP çağrısından önce commit edilir.
  - **İki sayaç:**
    - `attempts` (sağlayıcı deneme sayısı) her sınıflandırılmış sağlayıcı sonucunda artar; bağlantı reddi ve DNS hatası da buna dahildir. Backoff ve 6 deneme sınırı bu sayıya bağlıdır (D4).
    - `crash_count` yalnızca kirası dolmuş bir mesaj yeniden kiralanırken, kiralama ifadesinin içinde artar. `pending` ya da `retry`'dan yapılan normal kiralama ve temiz bırakma bu sayacı artırmaz.
    - `crash_count` 5'e ulaşınca worker mesajı göndermez; belirsiz sonuç kuralı uygulanır (D4).
  - SIGTERM'de yeni kiralama yapılmaz ve gönderilmemiş kiralar bırakılır (temiz bırakma). Bırakılan mesaj kiralanmadan önceki durumuna döner: `attempts = 0` ise `pending`, değilse `retry`. Entrypoint exec biçiminde olduğu için sinyal binary'ye ulaşır.
- **Gerekçe:** Kuyruğa alma durum geçişiyle aynı transaction'da yapılır; ayrı bir kuyruk sistemi ve çift yazma yoktur.
  - Worker'ı sürekli çökerten ("zehirli") bir mesaj en fazla 5 çökmeden sonra sonuca bağlanır.
  - Sağlayıcı kesintisi `crash_count`'u değil `attempts`'ı artırır. Backoff büyür ve 30 sn'lik kesinti retry ufku içinde kalır (R35d).
  - Mesajla ilgisiz bir çökme döngüsünde yalnızca o an kiralı olan mesajlar sayaç alır (S38).
  - Çökme sayacı için bir "gönderim başladı" işareti de düşünüldü. HTTP çağrısından hemen önce yazılırsa slot ile HTTP arasına DB işi girer (D2). Toplu render adımında yazılırsa kiralamayla neredeyse aynı ana denk gelir ve render sırasında çöken mesajı hiç saymaz.
- **Bedel:** Verim tavanı Postgres'e bağlı; saniyede 200 mesajda önemsiz. Büyük ölçekte Kafka'ya geçiş gerekir.
- **Revizyon (2026-11-29):** Kiralama sayısı ile sağlayıcı deneme sayısı ayrıldı (K4; senaryo S38, architecture.md §10).
- **Revizyon (2026-11-29, bağımsız inceleme):** İlk revizyonda bağlantı hataları deneme sayılmıyor, her retry ise kiralama sayacını artırıyordu; 30 sn'lik kesintide mesajlar yaklaşık 20 sn'de `failed` oluyordu (B1). Kiralama sayacının yerini `crash_count` aldı. Zaman `app_now()`'dan okunur (B2).
- **Revizyon (2026-11-30, asenkron genişletme; kullanıcı kararları):** Mesajlar artık gönder transaction'ında değil, worker'ın genişletme transaction'ında oluşturulur (D24). Gönder transaction'ı durum geçişini, kanal başına dondurulan kitle listesini (`send_audiences`) ve idempotency kaydını yazar. Kampanya satırı (`sending`, `expanded_at` boş) ve liste genişletilecek işin kaydıdır, aynı veritabanında; aktarıcı ve mutabakat gerekmez. Genişletme idempotenttir: satır kilidi `SKIP LOCKED`, kimlik `message_id()`, çakışmada `ON CONFLICT DO NOTHING`. Yarıda kalan bir genişletme geri alınır. Hata veren kampanya o geçişte atlanır, sonrakileri bekletmez; bir sonraki geçişte yeniden denenir. Kuyruk durumu yine dashboard durumuyla aynıdır (R20c).
- **İlgili:** R14, R16, R17, R35.
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).

## D2 — Kanal başına global 100/sn (birden çok worker olsa bile)

- **Bağlam:** Kanal başına sağlayıcı çağrıları (retry'lar dahil) herhangi bir kayan 1 sn'lik pencerede 100'ü aşmamalı; sınır tüm kampanyalar ve worker'lar için ortak olmalı. Hata enjeksiyonu kapalıyken ortalama ≥ 80/sn verim sağlanmalı (R15, Y10).
- **Seçenekler:**
  - (a) Postgres'te kanal başına patlamasız GCRA satırı;
  - (b) kanal başına lider (advisory lock) + yerel limitleyici;
  - (c) Redis'te GCRA;
  - (d) worker başına 100/N;
  - (e) `golang.org/x/time/rate` + "tek worker" kuralı.
- **Karar:** (a).
  - Ayırtma tek bir ifadedir: `UPDATE rate_limits SET tat = greatest(tat, app_now()) + n·I RETURNING …`. Her worker n slotluk bir parti ayırtır ve ilk slota kalan *göreli* süreyi bekler; host saatleri farklı olsa da sonuç değişmez. Faz 5'te değişti (aşağıdaki 2026-12-01 revizyonu): slot zamanları ortak DB saatinden worker'ın saatine eşlenir, ifade `greatest(tat, app_now() + lead)` ile başlar, lead 25 ms (`dispatch/ratelimit.go`, `dispatch/clock.go`).
  - **Dağıtım sırası:** Kiralamadan hemen sonra izin kontrolü ve render/saklama tek bir toplu yazımla yapılır. Slotlar ondan sonra ayırtılır. Slot ile HTTP çağrısı arasında DB işi yoktur; sonuç HTTP'den sonra yazılır.
  - Slotunu 5 ms'den fazla kaçıran gönderim yeni slot ayırtır. Retry'lar da slot alır.
  - Hız 90/sn'ye ayarlanır (I ≈ 11,1 ms).
    - Gönderimler slotlarından en fazla D kadar geç kalırsa herhangi bir 1 sn'lik pencerede en fazla ⌊90 × (1 + D)⌋ + 1 gönderim olur: D = 0 iken 91, D = 100 ms iken 100.
    - D, DB tur süresindeki dalgalanma ile 5 ms'lik geç kalma payının toplamıdır. Gönderim slotundan erken çıkamaz, çünkü bekleme yanıt geldikten sonra başlar.
    - 90/sn, R15c'nin ≥ 80/sn alt sınırını da korur.
  - Kanal başına 64 gönderici ve `MaxIdleConnsPerHost ≥ 64` kullanılır. Little yasasına göre 90/sn × 0,5 sn gecikme ≈ 45 eşzamanlı istek gerekir. Go'nun varsayılanı 2'dir; değiştirilmezse R15c tutmaz.
  - pgx havuzu kanal başına gönderici sayısından büyük tutulur; sonuç yazımları kiralamayı ve slot ayırtmayı bekletmez. Slot kaçırma sayısı bir metrikle izlenir.
- **Gerekçe:** Worker sayısından bağımsız olarak doğru; lider seçimi yok; durum yeniden başlatmada kaybolmaz.
  - (b) lider değişiminde bekleme ve "zombi lider" sorunları getirir.
  - (c) ek bir bileşen ister.
  - (d) worker sayısı değişince bozulur.
  - (e) sayacı süreç belleğinde tutar; iki replikada kanal toplamı 200/sn olur.
- **Bedel:** Her partide bir DB turu. Slot ayırtıp çöken bir worker yalnızca verimi biraz düşürür, sınırı aşmaz.
- **Review notu (2026-11-28):** Tek worker'da `x/time/rate` yeter miydi diye soruldu.
  - Yeterdi, ama yalnızca tek worker garanti edilebilirse. Bu garanti kırılgan: `docker compose up --scale worker=2` (R37c), ikinci bir compose projesi ya da eskisi kapanmadan başlayan yeni konteyner sınırı sessizce ikiye katlar. Yerel sayaç da yeniden başlatmada sıfırlanır.
  - Kullanılsaydı burst 1 olmak zorundaydı (`rate.NewLimiter(90, 1)`). Burst 100 ile sistem boşta kaldıktan sonra 100 mesajı birden gönderir; bir saniyelik pencerede yaklaşık 200 mesaj olur ve R15a bozulur.
  - Sonuç: "birden çok worker olsa bile" koşulu için veritabanı satırı tutuldu.
- **Revizyon (2026-11-29):** Ayırtılan slotun zamanı kiranın bitişinden sonraysa worker mesajı bırakır; slot boşa gider ama mesaj iki worker'da işlenmez (K3; senaryo S37).
- **Revizyon (2026-11-29, bağımsız inceleme):** Önceki metinde slotlar ayırtıldıktan sonra mesaj başına DB işi yapılıyor, havuz boyutu tanımsız kalıyordu. "En fazla 96" sınırı da sıfır gecikme dalgalanması varsayıyordu (B4). Dağıtım sırası değişti, hız 95/sn'den 90/sn'ye indi ve sınırın dayandığı varsayım açık yazıldı. Zaman `app_now()`'dan okunur (B2).
- **Revizyon (2026-11-30, Faz 4 M4):** Uygulamada kesinleşenler. Slot aralığı mikrosaniyeye yukarı yuvarlanır (90/sn'de 11.112 µs). Slot ayırma ifadesi kendi süresini (`clock_timestamp() - now()`) döndürür ve worker bunu beklemeden düşer: satır kilidinde bekleyen bir ifade bütün partiyi geç göndermez. Worker son slot 250 ms'ye yaklaşınca yeniden kiralar, kanal başına en fazla 128 mesaj tutar ve en fazla 64 HTTP isteği açar; gecikme kontrolü bu sınır alındıktan sonra, istekten hemen önce yapılır. İki havuz: kontrol 4 (kiralama, slot, finalizer), sonuç 16. Sağlayıcı istemcisi bağlantı sınırı koymaz ve `net/http`'nin isteği kendiliğinden yeniden göndermesini kapatır (`GetBody` boş): sağlayıcıya her varış, worker'ın kaydettiği bir denemedir.
- **Revizyon (2026-11-30, M4 kod incelemesi):** Parti boyu, bir kiraya sığan slot sayısıyla sınırlanır (en az 1, en fazla 64): 30 sn'lik kirada 1/sn'de 23, 2/sn'de 47. Yoksa düşük hızda ayrılan slotların bir kısmı geri verilir ve gerçek hız sınırın çok altında kalırdı (R15d). Kira sonu kontrolü (S37) geç kalıp yeni slot alan istek için de yapılır. Kiralama ifadesi kapanışta da sonuna kadar koşar; kapanış sırasında alınan mesajlar hemen bırakılır. İptal edilen bir ifade yine de commit olmuş olabilirdi; o zaman mesajlar kira dolana kadar bekler ve çökme sayacı artardı (D1).
- **İlgili:** R15, R37, Y10.
- **Revizyon (2026-12-01, Faz 4 kapanış incelemesinin bulgusu):** Bir slot, istek ve ardından gelebilecek durum sorgusu (son belirsiz denemede, D4) kiranın içinde bitecekse kullanılır: iki zaman aşımı ve yazım için 1 sn. Önceden tek zaman aşımı sayılıyordu; durum sorgusu kiradan taşabilirdi. Parti boyu da buna göre: 30 sn'lik kirada 3/sn'de 56, 2/sn'de 37, 1/sn'de 18 (`TestBatchFitsTheLease`, `TestASlotLeavesRoomForTheStatusQuery`).
- **Revizyon (2026-12-01, Faz 5, M4 CI koşuları ve kullanıcı kararı): slotlar veritabanı saatinde, her worker'da aynı anda.**
  - **Bulgu:** M4'ün CI koşusunda (ce6d5c1) demo gönderiminde sağlayıcı bir saniyede 104 SMS isteği kaydetti ve kendi sınırlayıcısı 5'ini 429'la geri çevirdi. send-check'e bizim tarafın tepe değeri eklendikten sonraki koşuda (a1bf432) örnek brief'in SMS'inde bizim taraf bir saniyede 106 istek gönderdi, sağlayıcıya 106 vardı ve 6'sı 429 aldı; tüm seed'in SMS'i 100/100'de, chaos adımları 91–94'te kaldı. İki taraf her satırda eşitti: fazlalık gönderdiğimiz anda oluşuyordu, varışta değil. Kayıp ve çift 0.
  - **Neden:** Bir partinin zamanları, slot ayırtma ifadesinin yanıtının geldiği andan sayılıyordu. Yanıt geç gelirse (meşgul makinede commit ya da ağ) parti slotlarından geç çıkar; hemen yanıtlanan sonraki parti onun üstüne biner. Bu, yukarıdaki sınırın kendisidir: ⌊90 × (1 + D)⌋ + 1, D ≈ 170 ms iken 106. CI'da DB tur süresinin dalgalanması varsayılan 100 ms'yi aştı. Yerelde 16 meşgul döngüyle CPU aç bırakıldığında tepe 91'den 94'e çıktı, sınıra yaklaşmadı.
  - **İlk düzeltme (a9108fb):** Her worker kendi gönderimlerini kanal başına yerel bir GCRA ile aralar. Bu bir worker'ın kendi partilerinin örtüşmesini önler, ama iki worker'da partiler paylaşılan satırda sırayla dizilir (A1, B1, A2, B2): A2'nin yavaş yanıtı B2'nin başına biner ve iki yerel kontrol de bunu görmez.
  - **Karar (kullanıcı):** Ortak zaman referansı. Saniyede 100 sınırı case'in kesin kuralıdır ve bütün worker'lar için ortaktır; yalnızca tek worker'da sağlamak yetmez.
    - Slot zamanları veritabanı saatindedir (`clock.app_now`). Ayırtma ifadesi, saati okuduğu anı da döndürür; worker isteğin çıktığı ve yanıtın geldiği anları kendi saatinde ölçer. Her ayırtma bir örnektir: ifade saati bu iki anın arasında bir yerde okudu, orta nokta en fazla tur süresinin yarısı kadar yanılır.
    - Worker slotları kendi saatine, son 30 sn'deki en kısa tur süreli örnekle çevirir. Yavaş yanıt eşlemeyi oynatmaz; parti slotlarının anında çıkar. Yanıt geldiğinde geçmiş olan slot, geç kalan gönderim gibi yeni slot alır. Bu yüzden bir worker ne kendi önceki partisine ne başka bir worker'ın partisine biner.
    - Saat sıçraması (testlerin DB saatini ileri alması, makinenin uyuması): yeni örnek eşlemeden, iki örneğin tur süreleri ve 20 ms'lik payın izin verdiğinden fazla ayrışırsa eski örnekler atılır.
    - Boştaki kanalda ilk slot şimdiden 25 ms sonradır, olağan yanıt ilk slotu kaçırmasın. Faz 4 M4 revizyonundaki "ifade kendi süresini döndürür" yöntemi bununla değişti.
    - Yerel GCRA ikinci güvence olarak kalır: eşleme bir an yanlışsa (ilk örnek yavaş bir yanıttan geldiyse) worker'ın kendi gönderimleri yine aralıklı çıkar. Teorik sonraki gönderim anı her kabulde bir aralık ilerler; 5 ms'lik pay birikmez. Erken kalan gönderim, geç kalan partinin kuyruğu da olabilir, sonraki partinin başı da; yeni slot alır.
    - Yeni slot alan gönderimler `scc_send_slot_misses_total`'a sayılır.
  - **Ölçüm (20/sn, sınır 21; tek worker'da ilk, iki worker'da üçüncü partinin ayırtma yanıtı 400 ms bekletilir):**

    | Kod | Tek worker | İki worker |
    |---|---|---|
    | Eski eşleme, yerel GCRA yok | 26–28 | 28–29 |
    | Yalnızca yerel GCRA (a9108fb) | 21 | 28 |
    | Ortak zaman referansı | 21 | 21 |

    Gönderilen ve varan tepe her koşuda eşitti. `TestASlowReservationReplyDoesNotStackBatches`, `TestASlowReservationReplyKeepsTwoWorkersApart` (ikisi de bekletilen partiden hemen sonra slot alınmış olduğunu, yani örtüşmenin kurulduğunu doğrular), `TestClockMappingIgnoresSlowReplies`, `TestClockMappingFollowsAJump`, `TestClockMappingForgetsOldSamples`. Önceki 50/sn'lik test 51'lik sınırda gönderim anlarındaki oynamaya yalnızca 15–20 ms pay bırakıyordu; 20/sn'de pay yaklaşık 45 ms.
  - **Alternatifler (seçilmedi):** Sonraki partiyi öncekinin bitişine kaydırmak (tek worker'da yeter, ama worker'ı paylaşılan takvimin gerisinde bırakır; iki worker'da onun geç gönderimleri her parti sınırında öbür worker'ın slotlarına biner). Yalnızca yerel GCRA (tek worker'ı kapsar). Hızı düşürmek (kullanıcı istemedi).
  - **Bedel:** Yanıtı geç gelen partinin geçmişte kalan slotları boşa gider ve tek tek yeniden ayırtılır (tek worker testinde 8 slot); verim o an düşer. Eşlemenin hatası en kısa tur süresinin yarısı kadardır; iki worker arasında kalabilecek örtüşme bu hatalar kadardır (yerelde birkaç ms).
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).

## D3 — Çift gönderimin önlenmesi

- **Bağlam:** Aynı kişiye aynı mesaj iki kez gitmemeli (R16); retry de var. İki gereksinim, sağlayıcının mesajı kabul edip yanıtın kaybolduğu anda çatışır (Y9).
- **Seçenekler:**
  - (a) at-least-once + idempotent alıcı;
  - (b) at-most-once: zaman aşımında retry yok, `unknown` + mutabakat;
  - (c) yalnızca sağlayıcı tarafında tekilleştirme.
- **Karar:** (a). Koruma katmanları:
  - **DB:** Tekil kısıtlar (kampanya, kanal, alıcı) ve (kampanya, kanal, normalize adres). Gönder CAS'ı ve `INSERT … ON CONFLICT DO NOTHING` aynı transaction'da.
  - **Worker:** Sonuç yazımları kira token'ıyla korunur. Mesaj kimliği (kampanya, kanal, alıcı) üzerinden UUIDv5 ile deterministik üretilir ve `Idempotency-Key` olarak kullanılır; satır yeniden oluşturulsa da anahtar aynı kalır. İçerik bir kez render edilip saklanır; her denemede bayt olarak aynı içerik gönderilir. Abonelikten çıkma token'ı da mesaj kimliğinden türetilir (D15); yeniden oluşturulan satır aynı baytları üretir.
  - **mock-provider:** Anahtarı alır almaz atomik olarak ayırtır ve kalıcı saklar (Postgres'te `mock_provider` şeması). Yanıtları:
    - önceden kabul edilmişse ilk kimlikle 200 (tekrar);
    - hâlâ işleniyorsa 409 (retry edilebilir);
    - içerik farklıysa 422; yanıttaki hata kodu bunu alıcının reddinden ayırır;
    - 30 sn içinde tamamlanmayan "işleniyor" rezervasyonu düşer (`app_now()` ile); mesaj kabul edilmemiş sayılır ve aynı anahtarla yeniden denenebilir (K2).
  - **Korumalı kabul (mock):** Rezervasyon bir token taşır; kabul `UPDATE … WHERE key = $k AND reservation_token = $t` ile yazılır. Süresi dolup başka bir isteğe geçen rezervasyonun geç kabulü atılır ve o isteğe 409 döner (S30).
  - **Belirsiz sonuç** (kabul edildi, yanıt kayboldu): retry → tekrar yanıtı → `sent`. Denemeler tükenirse belirsiz sonuç kuralı uygulanır (D4).
- **Gerekçe:** Retry ile "iki kez gitmez" kuralını birlikte sağlayan yol budur: at-least-once teslim + idempotent alıcı = etkin olarak bir kez. (b) mesaj kaybettirir; (c) tek başına kırılgandır.
- **Bedel:** Sağlayıcının idempotency desteğine dayanır. Desteklemeyen sağlayıcıda retry'dan önce istemci referansıyla durum sorgulanır; mock bunun için anahtarla bir durum endpoint'i sunar. Testler yinelenenleri anahtarla değil (kampanya, kanal, adres) ile sayar.
  - S13, S14, S16, S18, S23, S31 ve S39'da çift gönderimi yalnızca bu katman önler. Bu katman, bizim yazdığımız ve sistemle aynı Postgres'i paylaşan mock'tur. Bu yüzden o satırlar "yalnızca idempotent sağlayıcıyla" notunu taşır (K8).
- **Revizyon (2026-11-29):** Rezervasyon zaman aşımı (K2) ve deterministik mesaj kimliği (K5) eklendi; senaryolar architecture.md §10'da (S30, S39).
- **Revizyon (2026-11-29, bağımsız inceleme):** Süresi dolan rezervasyonun geç kabulü iki kabul üretebiliyordu; kabul yazımı rezervasyon token'ıyla korundu (B6). Rastgele abonelikten çıkma token'ı yeniden oluşturulan satırda farklı bayt üretiyordu; token deterministik oldu (B7). Yalnızca sağlayıcıya dayanan senaryolar işaretlendi (B13).
- **Revizyon (2026-11-30, Faz 4):** Mesaj kimliği SQL'de üretilir: `message_id(kampanya, kanal, alıcı)`, `uuid-ossp` uzantısının `uuid_generate_v5`'iyle, sabit bir ad alanı üzerinden `kampanya/kanal/alıcı` metninden. Gönder transaction'ındaki `INSERT … SELECT` kimliği veritabanında üretmek zorunda (aynı günkü asenkron revizyonla bu `INSERT` worker'ın genişletmesine taşındı).
  - Alternatif: kimliği Go'da üretmek. Alıcıların uygulama belleğine yüklenmesini gerektirir (R37a).
  - Alternatif: `pgcrypto` ile v5'i elle kurmak. Daha çok kod, aynı sonuç.
  - `TestMessageIDIsDeterministic` aynı girdinin aynı kimliği, farklı kanalın farklı kimliği verdiğini sınar.
- **Revizyon (2026-11-30, asenkron genişletme):** Mesajların `INSERT … SELECT`'i artık worker'ın genişletme transaction'ındadır ve gönderde dondurulan listeden okur (D24). Kimlik yine SQL'de üretilir, yeniden denenen bir genişletme aynı kimlikleri verir.
- **İlgili:** R16, R18, R33, Y8, Y9.
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4 uygulamasıyla).

## D4 — Retry'ın uygulanması

- **Bağlam:** Geçici hatalar backoff ile yeniden denenmeli. 429'da `Retry-After`'a uyulmalı. Bekleyen bir mesaj diğerlerini durdurmamalı (R17).
- **Seçenekler:**
  - (a) bekleme mesaj satırında (`next_attempt_at`);
  - (b) worker belleğinde uyuma ya da zamanlayıcı;
  - (c) RabbitMQ DLX ya da Redis ZSET ile gecikme kuyruğu.
- **Karar:** (a).
  - Geçici hatada durum `retry` olur: `next_attempt_at = app_now() + backoff`.
    - Backoff 2 sn × 2ⁿ; n = `attempts` − 1 ve bağlantı hataları da sayılır (D1). Tavan 60 sn, ±%20 jitter, en fazla 6 deneme; ilk hatadan son denemeye kadar 50–75 sn.
    - 429'da max(`Retry-After`, backoff). `Retry-After`'a her zaman uyulur; ama ilk denemeden itibaren toplam bekleme 5 dk'yı aşacaksa mesaj beklemez, `failed(exhausted)` olur (K1).
  - Kiralama sorgusu, zamanı gelen mesajı yeniden alır.
  - Hata sınıfları:

    | Durum | Sınıf | Davranış |
    |---|---|---|
    | Bağlantı reddedildi, DNS hatası | İstek hiç gitmedi | Güvenle retry; deneme sayılır |
    | İstek gittikten sonra zaman aşımı ya da bağlantı kopması | Belirsiz | Retry (idempotency sayesinde güvenli) |
    | 5xx, 429, 409 ("işleniyor") | Geçici | Retry |
    | 400, 422 (alıcı ya da içerik geçersiz) | Kalıcı | `failed(rejected)` |
    | 422 (aynı anahtar, farklı içerik) | Bizim hatamız | `failed(payload_mismatch)` + metrik; retry yok |

  - **Belirsiz sonuç kuralı:** Denemelerden biri belirsizse ya da mesaj kiradayken çökme yaşadıysa (`crash_count` > 0), denemeler bitince anahtar sağlayıcıda sorgulanır:
    - kabul edilmişse `sent`;
    - kayıt yoksa `failed(exhausted)`;
    - sorgu başarısızsa ya da sonuç belirlenemiyorsa (hâlâ "işleniyor") `failed(outcome_unknown)`.

    Belirsiz deneme yoksa sorgu yapılmaz; denemeler tükenince mesaj `failed(exhausted)` olur. Aynı kural, `crash_count` sınırına ulaşan mesaja da uygulanır (D1).
- **Gerekçe:** Kimse uyumaz, yeniden başlatmada bir şey kaybolmaz, bekleyen mesaj arkadakileri durdurmaz (head-of-line blocking yok). Ek bileşen gerekmez. (b) çökmede kaybolur ve kuyruğu tıkar; (c) yeni bir bileşen getirir.
- **Bedel:** Yaklaşık 250 ms'lik yoklama ayrıntısı. Zamanı gelenleri seçen sorgu için kısmi indeks şart.
- **Revizyon (2026-11-29):** Toplam bekleme sınırı eklendi (K1); önceki metinde büyük bir `Retry-After` mesajı sınırsız bekletebiliyordu. `Retry-After`'ı 60 sn'ye kırpmak da düşünüldü, ama R17b'yle (`Retry-After` dolmadan retry yok) çeliştiği için alınmadı.
- **Revizyon (2026-11-29, bağımsız inceleme):** Bağlantı hataları deneme sayılır (B1). Aynı anahtara farklı içerik için gelen 422 artık `failed(rejected)` değil `failed(payload_mismatch)` olur (B7). Belirsiz sonuç için tek kural yazıldı (B11). Zaman `app_now()`'dan okunur (B2).
- **Revizyon (2026-11-30, Faz 4 M4):** `Retry-After` saniye ya da HTTP tarihidir; tarih yanıtın `Date` başlığına göre okunur, negatif, kesirli ya da okunamayan değer yok sayılır. 409 (aynı anahtar işleniyor) belirsiz sayılır. Denemeler ya da 5 dakika bitince belirsiz bir deneme olmuşsa sağlayıcıya anahtar sorulur; bu durum sorgusu slot almaz (yalnızca tükenen ya da çok çöken mesajda). Jitter mesaj kimliği ve deneme numarasından gelir, aynı karar aynı beklemeyi verir. Her deneme sonuç yazımıyla aynı ifadede `send_attempts`'e kaydedilir (D24).
- **Revizyon (2026-11-30, M4 kod incelemesi):** Belirsiz denemesi olan (ya da çökmüş) bir mesajın alıcısı izni kaldırırsa ya da adresi değişirse mesaj yeniden gönderilmez. Ama doğrudan "atlandı" da olmaz: sağlayıcıya anahtarı sorulur. Kabul edilmişse `sent`, kaydı yoksa `skipped` (`no_consent` ya da `invalid_contact`), hâlâ işleniyorsa `failed(outcome_unknown)`. Yoksa sağlayıcının kabul ettiği mesaj dashboard'da "atlandı" görünür, send-check tutmazdı (D24). Durum sorgusunda yalnızca sağlayıcının kendi `{"status":"not_found"}` yanıtı "kayıt yok" sayılır; başka her 404 belirsizdir.
- **Revizyon (2026-11-30, Faz 4 kapanışı):** Sağlayıcının 408'i (istek zaman aşımı) geçicidir ve yeniden denenir; kapanış incelemesine kadar kalıcı sayılıyordu (`TestClassifyFollowsD4`).
- **İlgili:** R16, R17, R35.
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).

## D5 — Segment kuralının temsili

- **Bağlam:** LLM'in ürettiği kural backend'de doğrulanmalı; LLM asla SQL üretmemeli (R3). Kural insan-okunur gösterilebilmeli (R5) ve kanonik değerlere eşlenmeli (R31).
- **Seçenekler:**
  - (a) düz, sürümlü, beyaz listeli JSON DSL;
  - (b) LLM'e ayrıştırıcı izin listesiyle SQL yazdırmak;
  - (c) özyinelemeli AST (JSONLogic benzeri);
  - (d) bellekte değerlendirilen CEL ifadeleri.
- **Karar:** (a) `segment.v1`: `status` (`ok` ya da `uninterpretable`), `reason`, `conditions[{field, op, value / values, window_days}]`, `unmapped[]`, `channel_hint`.
  - **Yorumlanamayan brief:** Model brief'i kurala dökemiyorsa `status = uninterpretable` ve kısa bir `reason` döner; `conditions` boş kalır.
    - Bu nihai bir sonuçtur: onarım denenmez, segment sürümü yazılmaz.
    - Arayüz nedeni düz metin olarak gösterir ve brief'in düzeltilmesini ister (R2d).
    - mock-llm tanımadığı brief'te bu sonucu döner (R29e).
  - **Şema:** `field` ve `op`, alan tipi başına bir `anyOf` dalında `enum`/`const` olarak tanımlanır (structured outputs bunu destekler). Sayı aralıkları sunucuda kontrol edilir; structured outputs `minimum`/`maximum` desteklemez.
  - **Ham bayt doğrulaması:** Önce ham bayt JSON şemaya göre doğrulanır. Nedeni Go'nun JSON çözücüsü: eksik alanı sıfır değerle doldurur, bilinmeyen anahtarı yok sayar, yinelenen anahtarda sonuncuyu tutar.
  - **Alan kayıt defteri:** tip, operatör, 1–365 gün, ≤ 20 koşul; `status = ok` iken en az bir koşul.
  - **Kanonikleştirme:** Değerler açıkça İ/I/ı/i katlanarak kanonik koda çevrilir; `lower()` ya da `toLowerCase()` kullanılmaz.
  - **Derleyici:** Yalnızca kayıt defterindeki SQL parçalarını ve bağlı parametreleri üretir; `as_of` da parametredir (sabit saatli testler için). Sayım ve kuyruğa alma aynı koşul üreticisini kullanır.
  - **İzin ve iletişim koşulları** kanal katmanından gelir, kuraldan değil.
  - **Arayüz metni** kuraldan üretilir, LLM'in açıklamasından değil.
- **Gerekçe:** Doğrulanabilirlik ifade gücünden önce gelir; DSL'e sığmayan kriter `unmapped`'e gider. "İzni yok say, herkese gönder" gibi brief'ler etkisiz kalır. Açık bir "yorumlanamadı" çıkışı olmasaydı, boş olmama kuralı ve onarım döngüsü modeli koşul uydurmaya iterdi.
  - (b) salt-okunur replikada bile kişisel verileri açar ve izin filtresini atlatabilir.
  - (c) structured outputs ile uyumsuz, doğrulaması zor.
  - (d) LLM çıktısını kısıtlamak zor.
- **Bedel:** "Son sepete eklemeden sonra satın alma yok" gibi sıralı olay koşulları ifade edilemez (Y2 ve Y3'te kabul edildi).
- **Revizyon (2026-11-29, bağımsız inceleme):** `status` ve `reason` alanları eklendi; boş olmama kuralı yalnızca `ok` için geçerli (B3).
- **Revizyon (2026-11-30, Faz 4):** Alan kayıt defterinin ilk sürümü ve doğrulamanın sırası kesinleşti.
  - **Alanlar:**
    - `city`: `in`, `not_in`; `not_in` şehri boş kullanıcıyı kapsamaz.
    - `language`: `in`; değerler `tr`, `en`.
    - `cart_add_count`, `purchase_count`: `gte`, `lte`, `eq`; `value` 0–1.000; `window_days` 1–365. Pencere "şimdi − gün × 24 saat"tir (Y23).
  - **Kurallar:** Her alan bir kez kullanılır; `gte 0` gibi her zaman doğru koşul reddedilir (R3d).
  - **Şehir:** Şehirler şemada kod listesi (enum) olarak durur. Yazım ve harf varyantları şemadan önce `textx.FoldKey` ile koda çevrilir. Eşleşmeyen şehir, yoluyla birlikte `UNKNOWN_CITY` olur.
  - **`anyOf` hataları:** Tek bir `NO_MATCHING_SHAPE` bulgusuna indirilir; her dalın hatasını ayrı ayrı göstermek arayüzü ve onarım isteğini yanıltırdı.
  - **Hariç önceliği:** izin yok → iletişim geçersiz → aynı adres. Her kanalda eşleşen = erişilebilir + hariç toplamı.
  - **`as_of`:** Parametre olarak yalnızca zaman penceresi olan kuralda bağlanır; kullanılmayan parametrenin tipini Postgres çıkaramaz.
  - **Testler:** `TestCountMatchesTheReferenceQuery` (SMS 192, e-posta 215; elle yazılmış referans SQL), `TestCompiledSQLHoldsNoValues`, `TestInjectionValueStaysLiteral`, `TestCanonicalization`.
  - **Alternatif:** Şehri serbest metin bırakıp yalnızca Go'da eşlemek. Model listedeki kodları göremez, yanlış yazımlar onarıma düşerdi.
- **Revizyon (2026-12-01, Faz 5, M4, R3c):** Değer listesinin uzunluğu, şehir yazımları koda çevrilip tekrarlar katlanmadan önce, gönderildiği hâliyle sınanır: şehir listesi en fazla 50, dil listesi en fazla dil sayısı (2) değer alır; aşan liste `OUT_OF_RANGE` olur (`{max, length}`). Önceden 51 kez "istanbul" tek koda katlanıp kabul ediliyordu; sınır, girdinin kendisine konmuş bir karmaşıklık sınırıdır. Rapor şemanınki gibi en fazla 20 sorun taşır (`jsonx.MaxIssues`): hata gövdesine, çağrı kaydına ve onarım istemine girer. Testler: `TestListLengthsAreCountedAsSent` (tam 50 geçer, 51 ve üç dil reddedilir, 30 uzun liste 20 sorun verir), `TestInvalidRulesAreRejectedWithPaths` ("too many values").
- **İlgili:** R2, R3, R4, R5, R29, R31, Y2, Y3.
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).

## D6 — LLM çağrı akışı, streaming ve mock/Claude geçişi

- **Bağlam:**
  - Çıktı yapılandırılmış olmalı ve backend'de doğrulanmalı (R24).
  - İçerik stream edilmeli (R7).
  - Testler key olmadan koşmalı (R27).
  - Key olmadığı için gerçek yol canlı doğrulanamıyor (Risk 1).
- **Seçenekler:**
  - (a) resmî Go SDK üzerinde tek adaptör + Messages API'yi wire düzeyinde taklit eden `mock-llm`; base URL ile geçiş;
  - (b) süreç içi sahte istemci (gerçek istemci yalnızca sözleşme testinde koşar);
  - (c) serbest metin stream'i + ikinci bir yapılandırma çağrısı;
  - (d) zorunlu `tool_choice` ile JSON (güncel modellerde 400).
- **Karar:** (a).
  - **İki çağrı:** segment (stream'siz) ve içerik (stream'li).
  - **Retry:** SDK retry'ları kapalı. Kendi retry'ımız (≤ 2) `retry-after`'a uyar ve her denemeyi `llm_calls`'a yazar.
  - **Çağrı bütçesi:** Adım başına (segment ya da içerik) en fazla 5 LLM çağrısı yapılır; retry'lar ve onarımlar aynı bütçeden düşer (R26b). Bütçe biterse adım Türkçe bir hatayla biter ve kampanya önceki tutarlı durumunda kalır. `uninterpretable` sonucu onarılmaz (D5).
  - **Model ve effort** env'den gelir; varsayılan model `claude-opus-5-5`. Bu modelde düşünme kapatılamadığı için effort açıkça verilir.
  - **mock-llm:**
    - Wire biçimini konuşur; akış ortası `error`, `max_tokens` ve `refusal` dahil.
    - Gerçek API'nin 400'lerini de döndürür: sampling parametreleri, prefill, zorunlu `tool_choice`, kapatılmış thinking, desteklenmeyen şema anahtarları.
    - Sonuç: her test aynı zamanda istek biçimini denetler; mock'taki bir sapmayı da SDK'nın kendi ayrıştırıcısı yakalar.
  - **Sağlayıcı seçimi:** `LLM_PROVIDER=auto` açılışta bir kez çözülür ve arayüzde gösterilir; mock'a sessiz geçiş yok.
  - **İçerik akışı:**
    - Stream'li yapılandırılmış çıktı istenir.
    - Metin parçaları artımlı bir JSON ayrıştırıcıdan geçer (parçalar arasında bölünen kaçış dizileri dahil) ve `field_delta` olayı olur.
    - Stream `end_turn` ile bitince doğrulanır; `max_tokens` geçersiz sayılır, `refusal` durdurur.
    - İlk parça zamanlayıcısı herhangi bir SSE olayını sayar, çünkü şema derlemesi ve düşünme ilk metni geciktirir.
  - **Prompt:** Kanalın karakter bütçesi (160 − altbilgi − en uzun değişken payı) hesaplanarak verilir. Şablonlar sürümlüdür; her çağrı `llm_calls`'a yazılır.
- **Gerekçe:** Mock ve gerçek için tek kod yolu; canlı doğrulama olmayan yerde riski en çok azaltan seçim budur. Sözleşme testi (R28e) için gereken sahte sunucu da zaten bu mock.
  - (b) gerçek istemciyi demoda ve E2E'de çalıştırmaz.
  - (c) maliyeti ve gecikmeyi ikiye katlar.
  - (d) güncel modellerde 400 döner.
- **Bedel:** mock-llm'in wire biçimini birebir taklit etmesi gerekir. Go SDK'nın structured outputs desteği kod fazında SDK deposundan doğrulanacak; desteklenmezse JSON şema prompt'ta verilir. Backend doğrulaması her durumda zaten zorunlu. Sunucu tarafı `fallbacks` (beta) key olmadan doğrulanamadığı için ertelendi.
- **Revizyon (2026-11-29, bağımsız inceleme):** Adım başına çağrı bütçesi eklendi; önceki hâliyle retry'lar ve onarımlar çarpılınca en kötü durumda 9 çağrı yapılabiliyordu (B14).
- **Revizyon (2026-11-30, Faz 4):** Uygulamada kesinleşenler; ayrıntı D20 ve D21'de.
  - Go SDK v2 structured outputs'u destekliyor (M0'daki sözleşme testi, `TestClientWireContract`); şemayı prompt'a koyma yedeğine gerek kalmadı.
  - Sunucu tarafı refusal fallback'i ertelenmedi: Faz 4 planının 3. kararıyla açıktı (`LLM_REFUSAL_FALLBACK=on`, beta `server-side-fallback-2026-07-01`); Faz 5'te varsayılanı kapalı oldu (D20 revizyonu). Çağrılar SDK'nın beta ad alanından yapılır; fallback kapalıyken beta alanı ve başlığı gönderilmez.
  - Zaman aşımları: çağrı 30 sn, adım 100 sn; üretim kirası 120 sn.
- **İlgili:** R7, R24, R25, R26, R27, R28, R29, R30, R32, Y12, Y13, Y21.
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).

## D7 — Canlı güncelleme

- **Bağlam:** Dashboard sayfa yenilenmeden ≤ 2 sn içinde güncellenmeli. Bağlantı koparsa kendiliğinden toparlanmalı; sayılar her an tutarlı olmalı (R20). İçerik de akarak gelmeli (R7).
- **Seçenekler:**
  - (a) SSE;
  - (b) WebSocket;
  - (c) istemcinin 1–2 sn'de bir yoklaması;
  - (d) NOTIFY ile delta olayları.
- **Karar:** (a).
  - Kampanya başına bir hub her 500 ms'de tek bir toplu sorgu çalıştırır. Tek sorgu tek bir MVCC anlık görüntüsü gördüğü için R20c toplamı her zaman tutar.
  - Sıra numaralı tam anlık görüntüler gönderilir; yeniden bağlanma yeniden eşitlemedir.
  - 15 sn'de bir heartbeat; `X-Accel-Buffering: no`.
  - İçerik üretimi EventSource ile değil POST + `fetch` ile yapılır, çünkü EventSource'un otomatik yeniden bağlanması ücretli bir LLM çağrısını yeniden başlatırdı.
  - Backend yeniden başlarken proxy 502 döner ve tarayıcının EventSource'u 200 dışı yanıtta yeniden bağlanmayı bırakır. Bu yüzden küçük bir sarmalayıcı backoff ile yeniden bağlanır.
- **Gerekçe:** Tek yönlü akış için en sade standart. Anlık görüntü olayları tutarlılığı ve yeniden bağlanmayı kendiliğinden sağlar.
  - (b) çift yön gerektirmeyen bir iş için proxy ve yeniden bağlanma zahmeti getirir.
  - (c) LLM akışı için yine stream gerektirir.
  - (d) kopma sonrası olay kaçırabilir.
- **Bedel:** En fazla 500 ms gecikme; HTTP/1.1'de tarayıcı başına 6 bağlantı sınırı.
- **Revizyon (2026-11-30, Faz 4):** Akışın ayrıntıları.
  - Olay adı `snapshot`, olay kimliği akışın sıra numarasıdır. Bağlanınca güncel anlık görüntü hemen, sonra yalnızca değişince gelir.
  - `retry: 1000`; 15 sn'de bir `: ping`.
  - Sunucu kapanırken açık akışları hemen kapatır (`httpx.StreamContext`). Yoksa açık bir akış kapanışı 10 sn tutuyor, süreç 1 koduyla çıkıyordu (`TestShutdownEndsOpenStreams`).
- **Revizyon (2026-11-30, Faz 4 M4):** Anlık görüntü kanal başına iki hız taşır: `sent_per_s` (son 5 sn'deki kabuller / 5) ve `requests_per_s` (`send_attempts`'ten sağlayıcı istekleri, tekrarlar dahil; deneme yanıt gelince kaydedildiği için pencere 1 sn geriden biter). Ayrıca `attempts` ve `throttled` (429 sayısı); hepsi tek ifadede okunur (R20c). Tarayıcı istemcisi her hatada kaynağı kapatıp 0,5, 1, en fazla 2 sn sonra yeniden açar ve son gördüğü sırayı unutur: sıra, kampanyanın paylaşılan akışına aittir; akış kapanıp yeniden açılınca baştan başlayabilir, ilk olay her zaman tam anlık görüntüdür.
- **İlgili:** R7, R20, R21, R39.
- **Durum:** Kabul (2026-11-28; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).
- **Revizyon (2026-12-01, Faz 5, D31):** Hub veritabanını okuyamazsa son anlık görüntüyü bir kez `stale: true` ile yayınlar; ilk başarılı okuma işareti kaldırır. Biten gönderimin dashboard'u akışı kapatır.

## D8 — Kampanya ve mesaj durum makineleri

- **Bağlam:**
  - Onaysız gönderim olmamalı (R13).
  - Geçişler tek yerde tanımlanmalı; geçersiz geçiş 409 dönmeli (R34).
  - Eşzamanlı istekler tek bir geçiş üretmeli (R33).
- **Seçenekler:**
  - (a) az durumlu, tek geçiş tablosu ve CAS'lı açık makine;
  - (b) handler'lara dağılmış durum metinleri;
  - (c) event sourcing;
  - (d) iş akışı motoru (Temporal).
- **Karar:** (a).
  - **Kampanya:** `draft → approved → sending → completed / completed_with_failures`.
    - Brief, kanal seti, segment ya da içerik değişikliği `campaigns.version`'ı aynı transaction'da artırır. Onaylıyken yapılan değişiklik kampanyayı `draft`'a döndürür.
    - Hazır olma veriden türetilir: geçerli segment ve içerik sürümü, kitle > 0, kitlenin en uzun değerleri ve altbilgiyle render limiti aşmıyor (Y4).
    - Onay; segment ve içerik sürümlerini, kanal setini ve kabul edilen uyarıları kilitler. Gönder, onaylanan sürümle CAS yapar. Arada yapılan düzenleme ve yeniden onay da eski gönder isteğini geçersiz kılar (S5).
    - Üretim bir durum değil, kira sütunudur.
  - **Mesaj:** `pending → in_flight → sent / retry / failed(neden) / skipped(neden)`.
    - `retry → in_flight`.
    - Kira dolunca geri alma `in_flight → in_flight` olur (yeni token; `crash_count` artar, D1).
    - Temiz bırakma (SIGTERM, S37) mesajı kiralanmadan önceki durumuna döndürür: `in_flight → pending` ya da `in_flight → retry`.
    - Zehirli mesaj: `crash_count` 5'e ulaşınca belirsiz sonuç kuralıyla `sent` ya da `failed` olur (D4).
  - **Mekanizma:**
    - Tek bir Go geçiş tablosu; her geçiş `UPDATE … WHERE status = $from AND version = $v` ile yapılır.
    - Kullanıcı eylemlerinde sürüm koşulu zorunludur; `$v` istemcinin gördüğü kampanya sürümüdür. Sistem geçişleri (worker, finalizer) sürüm yerine kira token'ı ya da durum koşulu kullanır.
    - 0 satır etkilenirse güncel durumla birlikte 409 döner.
    - Tablo testi her (durum, eylem) çiftini kapsar.
    - Bonus durumlardan `scheduled` eklendi (D28); `cancelled` yok.
  - **Diyagramlar:** architecture.md §5.
- **Gerekçe:** Durum az, geçiş tablosu sıkı. Üretim sırasında API çökerse kira dolar. Tamamlanma yarışını (son iki mesaj aynı anda biter) ayrı bir finalizer çözer.
  - (b) geçişleri denetlenemez kılar.
  - (c) ve (d) bu ölçek için gereksiz karmaşıklık.
- **Bedel:** Yeni bir durum (iptal, zamanlama) eklemek geçiş tablosunu ve testlerini genişletir.
- **Revizyon (2026-11-29, bağımsız inceleme):**
  - Sürüm koşulu zorunlu oldu; brief ve kanal seti de sürümü artırır. Onay kanal setini ve güncel kitleye karşı render kontrolünü kapsar (B5, B8).
  - Mesaj makinesine temiz bırakma ve zehirli mesaj geçişleri eklendi (B1, B12).
- **Revizyon (2026-11-30, Faz 4 M4):** Hazır olma ayrıntıda `readiness` olarak verilir ve onayda yeniden ölçülür: üretim sürmüyor; kitle ve içerik var; ulaşılabilir kişi var; içerik güncel en uzun değerlerle sınırlara sığıyor. Uyarılar kimlikleriyle kabul edilir, uyarı varsa gerekçe zorunludur. Onay ve gönder sürümü artırmaz (architecture §4.4); üretim kirası tutulurken ikisi de reddedilir, yoksa biten üretim onayı sessizce düşürürdü. Mesaj durum makinesi `internal/dispatch/state.go`'da tek tablodur; kuyruğa alma da `dispatch.Enqueue`'dadır.
- **Revizyon (2026-11-30, M4 kod incelemesi):** Mesaj yazımları kaynak ve hedef durumlarını `internal/dispatch/state.go`'daki geçiş tablosundan alır. Sonuç yazımı (`Apply`) yalnızca bir sonuç eyleminin hedefini (gönderildi, tekrar, başarısız, atlandı) yazar, başka bir durumu reddeder. Kiralama ifadesinin durum listesi kısmi indeks için sabit metindir, o da tablodan üretilir. `TestMessageWritesFollowTheTable` her yazımı veritabanında dener.
- **Revizyon (2026-11-30, asenkron genişletme; kullanıcı kararları):** Gönder mesaj oluşturmaz. `approved → sending` CAS'ı ile aynı transaction'da onaylanan her kanalın kitlesi liste olarak dondurulur (`send_audiences`; Y5): kuralın `send_started_at` anındaki ulaşılabilir kişileri, adres başına en küçük kimlikli kişi, o anki adresiyle. Liste boyu 202'nin `queued` değeridir; listeler boşsa geri alınır, 409 `AUDIENCE_EMPTY` (R4e). Mesajları worker'ın genişletme döngüsü (`campaign.Expand`, 200 ms'de bir) bu listeden oluşturur, sonra `expanded_at`'i yazar. Kural yeniden çalışmaz: yeniden başlatmadaki seed kayması ya da arada değişen izin kuyruğa alınan kitleyi değiştirmez. Arada izni kalkan kişi, worker'ın gönderim öncesi kontrolünde `skipped(no_consent)` olur (R6c). Finalizer yalnızca genişletilmiş kampanyayı tamamlar; veritabanı kısıtı da bunu ister. Alternatif (seçilmedi): kuralı genişletmede yeniden çalıştırıp R6c ve Y5 metnini revize etmek.
- **İlgili:** R4, R5, R13, R33, R34, R56, Y4, Y6.
- **Revizyon (2026-12-01, Faz 5, D28):** Kampanyaya `scheduled` durumu eklendi: `approved → scheduled` (planla), `scheduled → approved` (iptal ya da başlarken kitle boş), `scheduled → sending` (worker). Planlanmış kampanyada tablo dışı her eylem 409 `CAMPAIGN_SCHEDULED` alır.
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).

## D9 — `make test` nerede koşar

- **Bağlam:**
  - Testler tek komutla koşmalı (R43); ön koşul yalnızca Docker + make (Y22).
  - Testlerde Anthropic'e ağ çağrısı olmamalı (R27b).
  - Olumsuz senaryolar tekrarlanabilir olmalı (R45).
- **Seçenekler:**
  - (a) yalnızca konteynerlerde;
  - (b) ana makinede Go/Node;
  - (c) testcontainers.
- **Karar:** (a). Testler portu dışarı açılmayan ayrı bir compose projesinde koşar.
  - **Altyapı:** Postgres tmpfs'te. Go modülleri imaja gömülür. `internal: true` ağ Anthropic'i erişilemez kılar.
  - **Backend:** `go test -race ./...` gerçek Postgres'e karşı koşar.
    - api, worker ve iki mock süreç içinde başlatılır (httptest).
    - "Çökme", kirası olan bir worker'ı bırakmak demektir.
    - Paralel paketlerin her biri, migration'ları uygulanmış bir şablondan kopyalanan kendi DB'sini alır.
  - **Zaman kaynağı:** Zamana bağlı her karar (kira, backoff, `Retry-After`, GCRA, mock rezervasyonu) tek bir SQL fonksiyonundan okunur: `app_now()`.
    - Fonksiyon `now()` artı bir ofset döner. Üretimde ofset 0'dır; testler ofset satırını güncelleyerek zamanı ileri sarar. Kira dolumu, backoff ve kesinti testleri gerçek süreyi beklemez (R43f).
    - Fonksiyon `STABLE`'dır, bu yüzden zamanı gelen mesaj sorgusunda indeks koşulu olarak kullanılabilir. `VOLATILE` olan `clock_timestamp()` indeks koşulunda kullanılamaz. Kiralama ve slot ayırtma tek ifadelik transaction'lar olduğu için `now()` ifadenin başlangıç zamanıdır. Satır kilidi beklemesi gönderimi yalnızca geciktirir, öne almaz.
    - Gerçek zamanda yalnızca hız testleri (R15) koşar. Go tarafındaki süreler (HTTP zaman aşımı, kapanma süresi) testte yapılandırmayla kısaltılır.
    - Alternatif: süreleri env ile 1/30 ölçeklemek. Daha basittir, ama testler yine gerçek zamanda bekler ve zamanlamaya duyarlı kalır.
  - **Frontend:** Vitest + `vue-tsc`.
  - **Ortak test vektörleri:** Karakter sayımı ve render için tek bir JSON dosyasını Go ve Vitest birlikte kullanır.
  - **Deterministik hatalar:** Mock hataları paylaşılan bir rastgele akıştan değil `H(seed, anahtar, deneme)`'den türetilir; goroutine sırası sonucu değiştirmez.
  - **Bonus:** Playwright, compose yığınına karşı tarayıcı E2E koşar (R57); hedefi `make e2e` (D27).
- **Gerekçe:** Değerlendiricide yalnızca Docker ve make yeter; dış ağ yasağı ağ düzeyinde garanti edilir; sonuçlar tekrarlanabilir.
  - (b) değerlendiriciye ek kurulum yükler.
  - (c) konteyner içinden Docker soketi ister.
- **Bedel:** İlk koşuda imaj build süresi (önbellek volume'leri yardımcı olur).
- **Revizyon (2026-11-29, bağımsız inceleme):** Önceki metindeki "sahte saat" Go'daydı; ama zaman kararları SQL'de verildiği için Postgres'in saatini ilerletemezdi (B2). Tek zaman kaynağı `app_now()` oldu.
- **İlgili:** R27, R43, R44, R45, R57, Y22.
- **Revizyon (2026-12-01, Faz 5): istisna.** LLM üretimine istemci başına hız sınırı (D19) api sürecinin kendi saatiyle çalışır. Sınır veritabanında saklanmaz ve testleri saati dışarıdan verir; zaman sıçraması ancak bir istemcinin birkaç saniyelik hakkını değiştirir. Bunun dışındaki her zaman kararı `app_now()` ile verilir.
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-12-01'de Faz 5'te revize edildi).

## D10 — Uygulama içi yetki kapsamı

- **Bağlam:** "Kullanıcı izinleri" alıcıların kanal izni olarak yorumlandı; uygulama girişi MVP dışı (Y1). Yine de yerel servis kötüye kullanılmamalı (R36).
- **Seçenekler:**
  - (a) giriş yok + localhost sınırı + CSRF ve DNS rebinding koruması;
  - (b) statik API token;
  - (c) roller ve dört göz onayı olan giriş (R60);
  - (d) OIDC.
- **Karar:** (a).
  - Bir middleware sabit bir aktör (`demo-operator`) ekler ve onaylara yazar; R60 için kanca burasıdır.
  - Portlar yalnızca `127.0.0.1`'e açılır, SPA aynı origin'de, CORS izin listesiyle. Hangi portun açıldığı, ağ ayrımı ve veritabanı rolleri D16'da.
  - Kimlik doğrulama olmadığı için herhangi bir web sayfası localhost'a POST atabilir (drive-by CSRF). Bu yüzden veri değiştiren her istek `application/json` ve `Idempotency-Key` başlığını zorunlu tutar. Bu, CORS ön kontrolünü (preflight) zorlar; yabancı origin'ler reddedilir. Kayıtlı yanıtın tekrarı oluşturma, onay, gönder, planlama ve plan iptalinde yapılır (D13, D28, D31); tekrar edilen yanıt `Idempotent-Replayed` başlığını taşır.
  - Host başlığı izin listesi DNS rebinding'i engeller.
- **Gerekçe:** Yerel demoda güvenlik kazandırmayan karmaşıklıktan kaçınılır; gerçek bir saldırı yolu (CSRF) yine de kapanır.
  - (b) frontend'e gömülmek zorunda olduğu için sahte güvenlik.
  - (c) bonus olarak kalır (R60).
  - (d) bu kapsam için gereksiz.
- **Bedel:** Gerçek hesap verebilirlik yok; dışa açık bir ortamda bu hâliyle kullanılamaz. README'de açıkça yazılır.
- **Revizyon (2026-11-29, bağımsız inceleme):** `Idempotency-Key` D10'da tüm veri değiştiren isteklerde, D13'te yalnızca üç istekte zorunluydu; iki karar aynı tanıma bağlandı (B11).
- **Revizyon (2026-11-30, Faz 4):** CSRF korumasına `Origin` ve `Sec-Fetch-Site` eklendi. Veri değiştiren bir istekte `Origin` varsa isteğin kendi origin'iyle, port dahil, aynı olmalı; `Sec-Fetch-Site` varsa `same-origin` (ya da `none`) olmalı.
  - nginx `Host`'u portuyla iletir (`$http_host`); aksi hâlde başka bir porttaki yerel bir uygulama da istek atabilirdi.
  - Host izin listesi ad düzeyindedir (port hariç): `localhost`, `127.0.0.1`, `::1`.
  - Alternatif: yalnızca ad düzeyinde `Origin` kontrolü. Aynı makinedeki başka porttan gelen istekleri ayıramazdı.
- **İlgili:** R36, R60, Y1.
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).

## D11 — Seed'deki kullanıcı alanları

- **Bağlam:**
  - Birkaç bin sahte kullanıcı gerekiyor; seed deterministik ve idempotent olmalı.
  - Örnek brief, projenin hangi gün açıldığından bağımsız olarak sonuç vermeli.
  - Uç durumlar içermeli (R19).
- **Seçenekler:**
  - (a) kullanıcı tablosu + olay tablosu;
  - (b) önceden hesaplanmış sayaçlar (`cart_adds_30d` gibi);
  - (c) JSONB öznitelikler.
- **Karar:** (a).
  - **Tablolar:**
    - `users`: first_name, last_name, email, email_norm, phone_raw, phone_e164, city_code (→ `cities(code, display, aliases)`), language (tr/en), sms_consent, email_consent, created_at. Normalize sütunlar geçersiz değerde NULL'dır; NULL izin "hayır" demektir.
    - `user_events`: user_id, `cart_add` / `purchase`, occurred_at.
    - `seed_meta`: version, seed, anchor_at.
  - **Yükleme:** 5.000 kullanıcı; deterministik üreteç; advisory lock altında COPY ile bir kez yüklenir.
  - **Uç durumlar** sabit ID'lerde:
    - NULL dahil izin varyantları;
    - boş, 40 karakterlik, Türkçe ve emoji içeren adlar;
    - ad olarak `<img onerror>` ve `{{last_name}}`;
    - bozuk telefonlar;
    - yalnızca büyük/küçük harfi farklı e-postalar;
    - paylaşılan telefonlar.
  - **Zaman:** Olay zamanları 7/14/30/60/90 gün sınırlarının ±1 gün yakınına düşmez. Her `up`, olayları `now − anchor_at` kadar ileri kaydırır.
  - **Dağılım:** Örnek brief için kanal başına yaklaşık 150–400 erişilebilir kişi.
- **Gerekçe:** Olay tablosu "son N gün" koşulunu genel tutar ve örnek brief'in olay ve zaman penceresi koşullarını doğal ifade eder.
  - (b) yalnızca önceden seçilmiş pencereleri destekler.
  - (c) tip ve indeks avantajını kaybettirir.
- **Bedel:** Olay tablosu ve indeksi.
- **İlgili:** R6, R8, R10, R19, R30, R54.
- **Revizyon (2026-12-01, Faz 5, R19f):** Seed telefonları `+90 500 0xx xx xx` bloğundadır; bunun hiçbir aboneye ait olmadığı Faz 3'te bir varsayımdı. Şimdi kaynakla doğrulandı: BTK'nın kamuya açık numaralandırma raporunda ("Numara Yönetim Sistemi Numaralandırma Raporu", rapor tarihi 30/11/2026, https://www.btk.gov.tr/s3/web-btk-site/uploads/ntsfiles/NPR.pdf; bağlantı https://btk.gov.tr/en/numbers-allocated-to-operators sayfasında) 311 mobil numara bloğu var. Önekleri 501, 505–507, 530–549, 551–555, 559, 572, 574, 575 ve 582; 500 ile başlayan blok yok, yani 500 hiçbir işletmeciye tahsis edilmemiş. Seed'in telefonları gerçek bir aboneye ulaşamaz; zaten hiçbir mesaj gerçek bir sağlayıcıya gitmez (R14d). Blok ileride tahsis edilirse bu kontrol yeniden yapılmalı.
- **Durum:** Kabul (2026-11-28; 2026-12-01'de Faz 5'te revize edildi).

## D12 — Gönderim durumunun anlamı

- **Bağlam:** Dashboard "gönderildi" diyorsa bunun doğrulanabilir bir karşılığı olmalı; teslim takibi kapsam dışı (Y19).
- **Seçenekler:**
  - (a) `sent` = sağlayıcının kabulü;
  - (b) `sent` = istek bizden çıktı;
  - (c) `sent` = teslim edildi (teslim raporu, R58).
- **Karar:** (a).
  - `sent`: sağlayıcı bu anahtarın sorumluluğunu aldı; 2xx ya da önceki kabulün tekrarı. Sağlayıcı kimliği saklanır.
  - Belirsiz sonuç, bir tekrar ya da anahtar sorgusu çözene kadar bitmemiş sayılır (D4).
  - Başarısızlık nedenleri: `rejected`, `exhausted`, `outcome_unknown` (arayüzde "belirsiz"), `render_limit`, `payload_mismatch` (aynı anahtara farklı içerik; alıcının değil bizim hatamız, metrikle izlenir).
  - Atlanma nedenleri: `no_consent`, `invalid_contact`.
  - Metrikler yalnızca korunan yazım başarılı olunca artar.
  - Arayüzde her durum Türkçe etiket ve açıklamayla gösterilir.
- **Gerekçe:** Doğrulanabilen tek gerçek sağlayıcının kabulüdür.
  - (b) zaman aşımında belirsiz kalır.
  - (c) teslim raporu gerektirir (bonus).
- **Bedel:** Sayılar kısa süre geride kalabilir; teslim edilmeyen mesajlar görünmez.
- **Revizyon (2026-11-29, bağımsız inceleme):** `payload_mismatch` nedeni eklendi (B7); belirsiz sonuç D4'teki tek kurala bağlandı (B11).
- **İlgili:** R20, R22, R58, Y19.
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi).

## D13 — Tekrarlanan istekler ve eşzamanlı düzenleme

- **Bağlam:**
  - Ağ tekrarları ve çift tıklama tek bir etki üretmeli.
  - İki sekmeden yapılan düzenlemeler birbirini sessizce ezmemeli.
  - Aynı anda tek üretim olmalı (R33).
- **Seçenekler:**
  - (a) DB'de idempotency kaydı + CAS + `If-Match` + üretim kirası;
  - (b) bellek içi mutex;
  - (c) Redis SETNX;
  - (d) son yazan kazanır.
- **Karar:** (a).
  - **Idempotency kaydı:**
    - `Idempotency-Key` veri değiştiren her istekte zorunludur; CSRF koruması da buna dayanır (D10). Kayıtlı yanıtın tekrarı oluşturma, onay, gönder, planlama ve plan iptalinde yapılır (`api/schedule.go`'da `withReplay`; D28, D31); tekrar edilen yanıt `Idempotent-Replayed: true` başlığını taşır (D31). Düzenlemelerde tekrarlanan istek eski `If-Match` ile gelir ve 409 alır; ikinci bir etki oluşmaz.
    - (kapsam, anahtar) birincil anahtarlı satır, istek özeti ve yanıtla birlikte, etkiyle aynı transaction'da yazılır.
    - Aynı anahtarla eşzamanlı gelen ikinci istek, ilki commit edene kadar bekler ve onun yanıtını tekrarlar; ilki geri alındıysa kendisi devam eder.
    - Aynı anahtar, farklı gövde → 422.
  - **Geçişler** her durumda CAS ile yapılır: 20 paralel gönder → bir 202, on dokuz 409.
  - **Düzenleme ve onay:**
    - Segment ve içerik düzenlemeleri değişmez sürüm oluşturur; brief ve kanal seti kampanya satırındadır. Hepsi `If-Match: <kampanya sürümü>` ister ve `campaigns.version`'ı artırır (D8).
    - LLM üretim istekleri (`POST …/segment`, `POST …/content`) de birer değişikliktir ve `If-Match` taşır. Sürüm, üretim kirası alınırken ve sonuç yazılırken kontrol edilir; arada değişiklik olduysa sonuç atılır ve 409 döner.
    - Segment koşullarının değerleri `PUT /api/campaigns/{id}/segment` ile düzeltilir; sonuç aynı doğrulayıcılardan geçer (R5c).
    - Onay ve gönder, kullanıcının gördüğü kampanya sürümünü taşır ve CAS bu sürümle yapılır. B sekmesinde düzenleme ya da yeniden onay yapılmışsa A sekmesinin eski onay ya da gönder isteği 409 alır (S5, S6).
    - Gönderde kitle oluşturma 0 satır üretirse transaction geri alınır ve 409 döner (R4e).
  - **Üretim:** Kira doluysa ikinci üretim isteği 409 alır.
  - **Arayüz:** Butonlar istek süresince pasif kalır.
- **Gerekçe:** Etkiyle anahtar kaydı arasında çökme olsa da anlam kesin kalır.
  - (b) birden çok API örneğinde çalışmaz.
  - (c) DB etkisiyle atomik değil.
  - (d) veri kaybettirir.
- **Bedel:** İstek başına bir satır ve 24 saatlik temizlik. Tek kampanya sürümü kullanıldığı için farklı bölümlerdeki eşzamanlı düzenlemeler de çakışır; bu bilinçli, çünkü onay tutarlı bir bütünü kilitler. Uzun bir üretimin sonucu, arada yapılan bir düzenleme yüzünden atılabilir; o çağrının LLM maliyeti boşa gider.
- **Revizyon (2026-11-29, bağımsız inceleme):**
  - `Idempotency-Key` tanımı D10 ile birleştirildi (B11).
  - Onay ve gönder kampanya sürümüyle CAS yapar; S5'teki ABA durumu kapandı (B5).
  - Segment düzenleme ucu ve boş kitle reddi eklendi (B9, B10).
- **Revizyon (2026-11-29, mimari genişletme):** LLM üretim istekleri de `If-Match` taşır; üretim sürerken yapılan bir değişiklik sonucu geçersiz kılar.
- **Revizyon (2026-11-30, Faz 4):**
  - Yalnızca 2xx yanıtlar saklanır. Hata etkiyle birlikte geri alınır ve anahtarı serbest bırakır; aynı anahtarla yeniden deneme başarılı olabilir.
  - Kapsam: yöntem ve yol (oluşturmada `POST /api/campaigns`).
  - Yanıt bayt olarak saklanır ve tekrarda bayt bayt döner.
  - Eşzamanlı aynı anahtarlı on istekten yalnızca biri etki üretir (`TestConcurrentDuplicatesProduceOneEffect`). Aynı sürümle gelen sekiz eşzamanlı düzenlemeden yalnızca biri geçer (`TestConcurrentEditsOneWins`).
- **Revizyon (2026-11-30, Faz 4 M4):** Onay ve gönder de kayıtlı yanıtı tekrar eder. Kapsam kampanya kimliğini içerir (`POST /api/campaigns/{id}/approve`); özet `If-Match`'i ve gövdeyi kapsar, aynı anahtarla başka sürüm ya da gövde 422 alır. Gönderin 202'si küçüktür (durum, sürüm, kanal başına kuyruğa alınan); arayüz ardından kampanyayı okur. Arayüz eylem başına bir anahtarı başarıya kadar tutar ve ağ hatasından sonra aynı anahtarla dener (R39b).
- **Revizyon (2026-12-01, Faz 5, M4 kod incelemesi): Arayüz aynı ilkelere uyar.**
  - **Sürüm çakışması:** "Tekrar dene" kampanyayı yeniden okur ve eski değerleri tutan düzeltme formunu kapatır; form segment kimliğine bağlıdır. Önceden form açık kalıyordu; sonraki kayıt yeni sürümle gidip öbür sekmenin kuralını, kullanıcı onu görmeden eziyordu (S7).
  - **Başarısız değer kaydı:** "Tekrar dene", formun o anki değerlerini kaydeder (önceden hatadan önceki kopyayı). Formdan vazgeçmek başarısız kaydı da bırakır. Kayıt sürerken ikinci tıklama bir şey yapmaz.
  - **Kampanya değişimi:** Bir kampanyanın işi sürerken (kitle üretimi, içerik akışı, kayıtlar) başka bir kampanya açılırsa, geç gelen yanıt yeni sayfaya yazılmaz ve yeni sayfa o işle meşgul görünmez. Sayfa yüklemeleri de sıralıdır: önce açılanın geç yanıtı sonrakinin yerini almaz.
  - **Onaylı kampanyada kaydedilmemiş içerik:** "Gönder" bekler ve nedenini söyler. Giden onaylanan metindir; ekranda başka bir metin dururken gönderilmemeli (R13).
  - **Testler:** `segment-generate.spec.ts` (çakışmada form kapanır, vazgeçince hata kalkar, güncel değerler gider, çift tıklamada tek PUT), `ui-gaps.spec.ts` (geç kitle yanıtı ve eski içerik akışı yeni sayfaya yazılmaz, onaylı kampanyada gönder bekler).
- **İlgili:** R4, R5, R33, R39.
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).
- **Revizyon (2026-12-01, Faz 5, D31):** Tekrar edilen yanıt `Idempotent-Replayed: true` başlığını taşır; gövde değişmez. Arayüz bu başlıkta kampanyayı yeniden okur.

## D14 — Teknoloji yığını

| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| Veritabanı | PostgreSQL 16 | MySQL 8; SQLite | SKIP LOCKED, advisory lock, jsonb, şablon DB |
| Go HTTP | Standart kütüphane `net/http` (Go 1.22+ yönlendirme) | chi; Gin; Echo | Ek bağımlılık yok |
| DB erişimi | `pgx/v5` + elle yazılmış SQL; segment için küçük derleyici | sqlc; GORM | Dinamik SQL şeffaf kalır |
| Migration | goose (gömülü), `migrate-seed` işinde | golang-migrate | |
| JSON doğrulaması | Üç katman (aşağıda): ham bayt kontrolleri, `santhosh-tekuri/jsonschema/v6`, Go'da anlamsal kurallar | `xeipuuv/gojsonschema`; `google/jsonschema-go`; yalnızca Go struct doğrulaması | Tek şema dosyası; Claude'a giden sürümden desteklenmeyen anahtarlar çıkarılır |
| LLM istemcisi | Resmî `anthropic-sdk-go`; model ve effort env'den | — | R61 |
| Gözlem | `log/slog` (JSON), `prometheus/client_golang` | zap; zerolog | |
| Frontend | Vue 3 + TypeScript + Vite + Vue Router + Pinia; Vitest + Vue Test Utils + `vue-tsc`; ağır UI kütüphanesi yok | Vuetify; PrimeVue | Hafif kalır |
| Sunum | nginx (SPA + `/api` proxy; SSE tamponlaması kapalı) | Caddy | |
| İmajlar | Çok aşamalı build; sürümü sabit, çok mimarili temel imajlar; root olmayan kullanıcı; exec biçiminde entrypoint | — | R35a, R36g, R42a |

**JSON doğrulaması** (LLM çıktısı ve API girdileri):

1. **Ham baytlar:** Boyut sınırı ve yinelenen anahtar kontrolü. Go'nun `encoding/json` paketi yinelenen anahtarda sonuncuyu sessizce tutar; `Decoder.Token()` ile anahtarları gezen kısa bir kontrol bunu yakalar. Ek bağımlılık gerekmez.
2. **JSON Schema:** `github.com/santhosh-tekuri/jsonschema/v6` (JSON Schema 2020-12).
   - Yakaladıkları: eksik zorunlu alan, bilinmeyen alan (`additionalProperties: false`), yanlış tip, enum, `anyOf` dalları.
   - Hata çıktısı her ihlalin JSON yolunu verir (ör. `/conditions/0/op`). Bu yollar, onarım denemesinde modele geri gönderilen hata listesini ve arayüzdeki alan bazlı hataları üretir.
3. **Go'da anlamsal kurallar:** Şemadan geçen çıktı tipli bir struct'a çözülür (`DisallowUnknownFields` ile). Ardından alan kayıt defteri, 1–365 gün aralığı, kanonikleştirme, render edilmiş metinde 160/80 limitleri, değişkenler ve doğruluk uyarıları kontrol edilir (D5, D6). Bunlar JSON Schema'nın işi değil; örneğin 160 sınırı ancak kişiselleştirmeden sonra kontrol edilebilir.

- **Tek şema, iki kullanım:** Şema tek dosyada durur.
  - Backend tam şemayla doğrular.
  - Claude'a giden sürümden structured outputs'un desteklemediği anahtarlar (`minLength`, `maxLength`, `minimum`, `maximum` vb.) çıkarılır.
  - mock-llm bu anahtarlarda gerçek API gibi 400 döndürdüğü için (D6), çıkarma unutulursa testler kırılır.
- **Alternatifler:**
  - `xeipuuv/gojsonschema`: en fazla draft-07; bakımı yavaşladı.
  - `google/jsonschema-go`: Go tiplerinden şema çıkarabiliyor ama daha yeni.
  - Yalnızca Go struct doğrulaması: bağımlılık yok, ama Claude'a giden şema ayrıca elle yazılır ve iki kaynak zamanla birbirinden kayar.
- Kütüphanenin güncel sürümü ve API'si kod fazında kontrol edilecek.

- **Revizyon (2026-11-30, Faz 4):** Sürümler ve uygulamada netleşenler:
  - `anthropic-sdk-go/v2` v2.15.0 (API sürümü `2026-10-21`). Key'i `Authorization: Bearer` başlığıyla gönderir. İstemci `option.WithoutEnvironmentDefaults()` ile kurulur: SDK ortamdan hiçbir şey okumaz (`ANTHROPIC_*`, profil dosyası); ayarlar yalnızca `internal/config`'ten gelir. Testi: `TestClientWireContract`.
  - `golang.org/x/text` v0.44.0 (NFC). Türkçe harf katlama `internal/textx`'te açık kurallarla yapılır.
  - Pinia 4.1.0.
  - Lint: `strings.ToLower`/`ToUpper`/`EqualFold` `textx` dışında, SQL kuran paketlerde `fmt.Sprint*`, web'de `toLowerCase`/`toUpperCase` yasak. Standart kurallar Türkçe değil: Go'da `ToUpper("i")` "I", `EqualFold("İ", "i")` false; JS'te `"İ".toLowerCase()` iki kod noktası.
- **İlgili:** R24, R36, R40, R42, R61.
- **Durum:** Kabul (2026-11-28; 2026-11-30'da Faz 4 uygulamasıyla revize edildi).

## D15 — Faz 1'den kalan noktalar

| Nokta | Karar | Alternatif |
|---|---|---|
| Abonelikten çıkma bağlantısı (R9e) | Mesaj başına `{PUBLIC_BASE_URL}/abonelik-iptal/{token}`; token = HMAC(gizli anahtar, mesaj kimliği), anahtar env'den gelir. Yeniden oluşturulan satır aynı baytları üretir (D3, S39). Bağlantının izni kapatan bir endpoint'e gitmesi bonus. | Rastgele token (satır yeniden oluşturulunca içerik değişir); sabit bağlantı |
| CTA bağlantısı (Y16) | İsteğe bağlı `campaigns.cta_url`; yalnızca `https` kabul edilir. Yalnızca e-postada kullanılır: sistem bağlantıyı abonelikten çıkma satırından önce ekler. Bu adres R12b'de uyarı üretmez. SMS'te bağlantı yoktur, karakter bütçesi değişmez. | Bağlantıyı LLM'e yazdırmak (uydurma URL riski, R12b) |
| Seed zamanı (R19c) | Her açılışta `now − anchor_at` kadar kaydırma (D11) | Her açılışta yeniden seed (kampanyaları siler) |
| Canlı akış biçimi (R21b) | SSE (D7) | WebSocket |
| Model (R28c) | Varsayılan `claude-opus-5-5`, env ile değiştirilebilir (D6) | — |
| Metin normalleştirme | Tüm metin girdileri NFC'ye; sayım kod noktasıyla (R8b) | Normalleştirmesiz (NFD'de "ş" iki karakter sayılır) |
| Eşikler | R satırlarındaki öneriler aynen kabul (zaman aşımları, retry, kira, limitler); hız sınırı 90/sn (D2); adım başına ≤ 5 LLM çağrısı (D6); çökme sınırı 5 (D1) | — |

- **Revizyon (2026-11-29, bağımsız inceleme):** Abonelikten çıkma token'ı deterministik oldu (B7); hız 90/sn'ye indi (B4); CTA bağlantısı eklendi (B15).
- **Revizyon (2026-11-30, Faz 4 M3):** Uygulamada kesinleşenler:
  - Bağlantı `{PUBLIC_BASE_URL}/abonelik-iptal/{token}`, token HMAC-SHA256(`UNSUBSCRIBE_HMAC_KEY`, `message_id(kampanya, 'email', alıcı)`) base64url; önizleme gönderimdeki bağlantının aynısını gösterir. `/abonelik-iptal/:token` şimdilik bilgi sayfasıdır.
  - Satırın metni sabit: "Bu e-postaları almak istemiyorsanız aboneliğinizden çıkabilirsiniz: <bağlantı>". Kampanya bağlantısı "Kampanya sayfası: <bağlantı>" olarak ondan önce gelir; ikisi de gövde sınırına sayılmaz.
  - Geri dönüş metinleri: `first_name` → "Değerli Müşterimiz", `last_name` → boş, `city` → "şehriniz". Süslü parantez içeren bir değer de geri dönüş metnini alır: tek geçişli render onu yorumlamaz, ama mesajda `{{` görünmemeli ve değer yanındaki parantezle de `{{` oluşturamaz (R10g).
  - SMS altbilgisi (`SMS_FOOTER`) kendi satırında eklenir ve 160'a sayılır.
- **Revizyon (2026-11-30, Faz 4 kapanışı):** Kampanya bağlantısının şeması büyük harfle yazılmışsa (`HTTPS://`) küçük harfle saklanır; önceden doğrulamayı geçip veritabanı kısıtına takılıyor ve 500 dönüyordu. Süslü parantez içeren bağlantı reddedilir (`CTA_URL_INVALID`), çünkü e-postaya `{{` olarak giderdi (R10g). Test: `TestCTALinkForms`.
- **İlgili:** R8, R9, R12, R15, R19, R21, R28, Y16.
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).

## D16 — Çalışma zamanı sınırları: portlar, ağlar, veritabanı rolleri ve secret'lar

- **Bağlam:**
  - Uygulama girişi yok ve sınır yerel demo (D10). Yine de bir servisin yanlış yapılandırılması ya da ele geçirilmesi etkisini dar tutmalı.
  - Gerçek kimseye mesaj gitmemeli (R14d); key loglara, hata yanıtlarına ve frontend'e çıkmamalı (R28d).
  - Sistem `.env` olmadan da ayağa kalkmalı (R42a); gizli bilgi yalnızca env'den gelmeli (R36a).
- **Seçenekler:**
  - (a) katmanlı sınırlar: host'a tek açık port, internetsiz iç ağ, bileşen başına veritabanı rolü, servis başına secret;
  - (b) düz yapı: tek ağ, tek veritabanı rolü, tüm servislere ortak `env_file`, servis portlarının hepsi `127.0.0.1`'de açık;
  - (c) (a) ile aynı, ama `.env`'siz açılışta secret'lar ilk açılışta rastgele üretilip bir volume'de saklanır.
- **Karar:** (a).
  - **Portlar:** Host'a yalnızca `web` yayınlanır, yalnızca `127.0.0.1`'e; port env ile değişir (R42f). `api`, `worker`, mock'lar ve `postgres` yayınlanmaz. `/metrics`, `/healthz` ve mock inceleme uçlarına iç ağdan erişilir: testlerden ve `docker compose exec` ile.
  - **Ağlar:**
    - `core` (`internal: true`): bütün servisler; internete çıkış yok.
    - `edge`: yalnızca `web` ve `api`. `web` host portunu bu ağ üzerinden yayınlar; `api` Claude API'ye bu ağdan çıkar. İkisinin de internete çıkışı var; dışarıya istek atan kod yolu ise yalnızca `api`'de (Claude). nginx yalnızca `api`'ye proxy yapar.
    - Worker'ın ağında internet olmadığı için yanlış girilmiş bir sağlayıcı adresi bile gerçek bir servise ulaşamaz (R14d).
  - **Veritabanı rolleri:**
    - Migration rolü (`scc_migrator`): Postgres imajının kurduğu yönetici rol; DDL ve rol yönetimi. Yalnızca postgres ve migrate-seed bilir.
    - Uygulama rolü (`scc_app`; api, worker): `public` şemasında DML; `segment_versions`, `content_versions` ve `llm_calls`'ta yalnızca INSERT. Seed tablolarını yalnızca okur.
    - Mock rolü (`scc_mock`): yalnızca `mock_provider` şeması; uygulama tablolarının verisini okuyamaz ve yazamaz. Tablo adları `pg_catalog`'da her role açıktır.
    - İki rol de `clock.app_now()`'ı kullanır (`clock` şeması, D9).
  - **Secret'lar:** Her servise yalnızca gereken secret verilir; compose'ta servis başına `environment` kullanılır, ortak `env_file` kullanılmaz.
    - `ANTHROPIC_API_KEY` yalnızca `api`'de.
    - Abonelikten çıkma HMAC anahtarı (D15) `api` ve `worker`'da.
    - DB parolaları yalnızca o rolü kullanan serviste. Tek istisna migrate-seed: rolleri kurup parolalarını her çalışmada yeniden uyguladığı için uygulama ve mock parolalarını da bilir.
  - **`.env`'siz açılış (R42a):** Key yoksa mock-llm kullanılır. HMAC anahtarı ve DB parolaları için compose'ta açıkça "yalnızca yerel demo" diye adlandırılmış varsayılanlar bulunur. DB portu yayınlanmadığı ve tek açık port `127.0.0.1`'e bağlı olduğu için bu değerler host dışından kullanılamaz.
  - **Loglar ve imajlar:**
    - slog işleyicisi adında `authorization`, `password`, `secret`, `token` ya da API, HMAC, imzalama veya özel anahtar (`api_key`, `hmac_key` …) geçen alanları tümüyle gizler.
    - Adında `email`, `phone`, `msisdn`, `e164` ya da `recipient` geçen alanları, bu adı taşıyan grupların içindekiler dahil, maskeler: e-posta ilk harfini ve alan adını, telefon son iki hanesini korur (R36e).
    - Backend ve web build bağlamlarının ikisi de `.env` dosyalarını dışarıda bırakır; build argümanlarında secret yoktur.
- **Gerekçe:** Her sınır, bir yanlış yapılandırmanın ya da hatanın etkisini daraltır.
  - Worker'a gerçek bir adres girilse bile ağ çıkışı yoktur; mock-provider uygulama verisine erişemez; uygulama rolü değişmez sürümleri değiştiremez.
  - Tek açık port, kurulumdaki port çakışması riskini de (requirements.md §6) azaltır.
  - (b) daha basittir, ama bu korumaları yalnızca kod disiplinine bırakır.
  - (c) repoda hiç varsayılan bırakmaz; ama ilk açılışa bir adım ekler ve volume silinince abonelikten çıkma token'ları değişir.
- **Bedel:**
  - Compose dosyası iki ağ ve servis başına ortam değişkenleriyle uzar; migration'lar rolleri ve yetkileri de kurar.
  - Değerlendirici iç uçlara `docker compose exec` ile ulaşır; bu komutlar README'de yazılır.
  - Compose'taki demo varsayılanları gizli değildir; gizli bilgi taramasında (R36a) bilinçli istisna olarak kaydedilir.
- **Revizyon (2026-11-29, Faz 3 uygulaması):** Bağımsız plan incelemesi dört noktayı düzeltti; çıkış durumu ölçüldü.
  - "İnternete yalnızca api çıkar" yanlıştı: `web` de NAT'lı `edge` ağında. Ölçüm: worker ve mock-provider'dan çıkış yok; api ve web'den var. Web için masquerade'i kapalı ayrı bir ağ denendi; Docker Desktop'ta çıkışı engellemedi, bu yüzden alınmadı.
  - migrate-seed'in uygulama ve mock parolalarını bilmesi açık istisna olarak yazıldı.
  - Migration rolü adlandırıldı: `scc_migrator`, imajın yönetici rolü. Alternatif: init betiğiyle süper kullanıcı olmayan bir sahip rol.
  - Mock rolü için "göremez" yerine "verisini okuyamaz ve yazamaz" yazıldı.
- **Revizyon (2026-11-29, Faz 3 kapanış denetimi):** Maskeleme ve `.dockerignore` iddialarının kodda tam karşılığı yoktu.
  - `logx` telefon ve e-postayı maskelemiyordu; "adında `key` geçen" kuralı yalnızca API key'i kapsıyordu.
  - `web/.dockerignore` env dosyalarını dışarıda bırakmıyordu.
  - Kod karara uyduruldu ve testlendi (`TestPersonalDataIsMasked`, `TestMaskPersonal`, `TestDockerignoresKeepEnvFilesOut`).
- **Revizyon (2026-11-30, Faz 4 M4):** Worker `PUBLIC_BASE_URL` ve `UNSUBSCRIBE_HMAC_KEY`'i de okur: abonelik bağlantısı gönderimde render edilir; api ile worker'da farklı olurlarsa önizlemedeki bağlantı gidenden farklı olur. `SEND_RATE_PER_SECOND` worker ve api'de okunur (dashboard sınırı gösterir); 1–100 dışı değer başlangıç hatasıdır. Yeni tablolar `send_attempts` ve `send_audiences`: `scc_app` yalnızca SELECT ve INSERT.
- **İlgili:** R14, R28, R36, R42, Y1.
- **Durum:** Kabul (2026-11-29; aynı gün Faz 3 uygulaması ve kapanış denetimiyle revize edildi; 2026-11-30'da Faz 4'te revize edildi).

## D17 — Faz 3 iskeleti: imajlar, araçlar, seed ve test düzeni

- **Bağlam:** Faz 3'ün hedefi iş mantığı olmadan çalışan bir iskelet ve geliştirme araçları.
  - `docker compose up` `.env` olmadan çalışmalı (R42a); servisler healthcheck'lerle doğru sırada kalkmalı.
  - Seed tekrar çalıştırılabilir olmalı (R19b); Postgres host'ta 5432'yi işgal etmemeli.
  - İmajlar arm64 ve amd64'te çalışmalı; `make test` container içinde koşmalı (R43).
  - Plan, bu sohbeti görmeyen bir plan ajanının tasarımıyla karşılaştırılarak hazırlandı; uygulamada her madde ölçüldü.
- **Karar ve alternatifler:**

| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| Backend imajları | Tek Dockerfile, birden çok hedef: `app` (`scc api`, `worker`, `migrate-seed`), `mock-provider`, `mock-llm`, `tools`, `test`, `lint` | Her servise ayrı Dockerfile | Tek Go derlemesi; mock kodu uygulama imajına girmez |
| Runtime imajı | distroless static, uid 65532; healthcheck'ler exec biçiminde `probe` binary'siyle | alpine + wget | Kabuk yok, saldırı yüzeyi küçük; `probe` iç kontroller için de kullanılır |
| Taban imajlar | Index digest'iyle sabit: golang 1.27.4-trixie, postgres 16.16-alpine3.24, node 26.13.1 (LTS), nginx 1.30.8-alpine3.24, golangci-lint v2.15.0 (binary'si kopyalanır) | Etiketle sabitleme | Index digest iki mimariyi de kapsar; `platform:` yok |
| Race testleri | Test aşaması glibc'li trixie üzerinde, hedef platformda; std ve bağımlılıklar `-race` ile imaja önceden derlenir | alpine (musl) | musl'de race detector sorunlu; bağımlılık katmanı yalnızca go.mod ile değişir, her kod değişikliğinde disk dolmaz |
| Çapraz derleme | Build aşaması `$BUILDPLATFORM`'da, CGO kapalı | Emülasyonla derleme | amd64 imajı arm64'te yerel hızla derlenir |
| TypeScript | 6.0.3 | 7.0 (Go ile yazılan yeni derleyici) | typescript-eslint yalnızca `< 6.1` destekliyor |
| nginx | Resmî imaj + kendi non-root yapılandırması; `resolver 127.0.0.11` ve değişkenli `proxy_pass` | `nginx-unprivileged` imajı; sabit upstream | unprivileged imaj geride (1.30.6). Ölçüm: api'nin IP'si değişince web yeniden başlatılmadan 1 sn içinde yeni api'ye ulaştı |
| Postgres yerel ayarı | `--locale=C` | Varsayılan | musl ile glibc arasında collation farkı olmaz; Türkçe harf katlama zaten Go'da (D5) |
| Zaman | `clock` şeması: `clock.app_clock` ve `clock.app_now()` | `public` şeması | Mock rolü `public`'e erişmeden saati kullanabilir |
| Seed kapsamı | Tam R19: 5.000 kullanıcı, 20 sabit uç durum, örnek brief kitlesi kanal başına 150–400 (ölçüm: SMS 192, e-posta 215) | Temel veri şimdi, uç durumlar Faz 4'te | Sonradan değişiklik seed sürümünü ve `make reset`'i gerektirir |
| Seed üreteci | Repodaki splitmix64; yalnızca tamsayı aritmetiği (olasılıklar tamsayı yüzde); altın SHA-256 testi; deterministik birincil anahtarlar | `math/rand`, kayan nokta | Kayan nokta arm64'te farklı yuvarlanabilir (FMA); veri iki mimaride aynı olmalı |
| Seed uyuşmazlığı | Sürüm, tohum ya da kullanıcı sayısı değişirse migrate-seed "`make reset`" hatasıyla durur | Otomatik yeniden yükleme | Kampanya verisini sessizce silmemek |
| Zaman kaydırma | Olaylar, `users.created_at` ve `anchor_at` birlikte kaydırılır; 1 sn altı fark yok sayılır | Yalnızca olaylar (D11) | Her satırın çapaya uzaklığı korunur |
| Seed telefonları | `+90 500 0xx xx xx` bloğu | Gerçek operatör blokları | Resmî kurgusal blok bulunamadı. Abone kısmı 0 ile başladığı için kullanımda olmadığı varsayılmıştı; D11'in 2026-12-01 revizyonu bunu BTK raporuyla doğruladı (500 bloğu tahsis edilmemiş). Hiçbir mesaj gerçek numaraya gitmez |
| Env değişkenleri | Tek kayıt defteri (`internal/config`); başka paketlerde `os.Getenv` lint ile yasak | Her pakette doğrudan okuma | R49d makineyle denetlenir |
| R49d yorumu | `.env.example` = compose'un `${…}` ile okuduğu kullanıcı değişkenleri = kayıt defteri. Her Go servisinin `environment:` anahtarları = kayıt defterinde o servise ait olanlar | Kodun okuduğu her değişkeni `.env.example`'a yazmak | Compose'un kurduğu iç değerleri `.env`'de ayarlamak etkisiz olurdu |
| Test düzeni | Ayrı compose projesi, internetsiz `sandbox` ağı, tmpfs Postgres, testlere özel sabit parolalar; paket başına şablon veritabanı; rol yarışları için kısa yeniden deneme | Host'ta Go, testcontainers | Değerlendiricide yalnızca Docker ve make gerekir (Y22) |
| Politika testleri | compose, Dockerfile, Makefile, `.env.example`, dokümanlar ve `ai-sessions/` testle denetlenir | Yalnızca inceleme | D16 kuralları (tek port, ağlar, servis başına secret) kod incelemesine kalmaz |
| docs-check kapsamı | README, CLAUDE.md, DECISIONS.md, `ai-sessions/README.md`, `docs/` ve `.claude/`; gereksinim matrisi ve case metni hariç. Zorunlu bir doküman eksikse kontrol hata verir | Bütün markdown | Gereksinim matrisi ileri faz hedeflerini (ör. bonus E2E) planlar; talimat değildir |
| Web portu | `WEB_PORT` varsayılanı 8088 | 8080 | 8080, 3000 ve 5173 geliştirme makinelerinde sık dolu |
| Proxy kanıtı | `/api/` altındaki her bilinmeyen yol Go'dan JSON 404 döner; ek uç yok | `/api/status` | "Yalnızca health endpoint" kapsamı korunur |

- **Bedel:**
  - Test imajı ilk derlemede büyüktür; Docker diski dar makinelerde temizlik gerekebilir.
  - Kendi paketlerimiz her `make test`'te yeniden derlenir.
  - Seed değişikliği `make reset` ister.
- **İlgili:** R19, R23, R27, R36, R42, R43, R49, R50, Y22; D9, D11, D14, D16.
- **Revizyon (2026-11-29, Faz 3 denetimi):** `requirements-auditor`'ın ilk koşusu kodun bu karardan saptığı yerleri buldu; kod karara uyduruldu.
  - Seed olasılıkları kayan noktalıydı; tamsayı yüzdeye çevrildi (seed sürümü 2). Altın digest darwin/arm64, linux/arm64 ve emülasyonlu linux/amd64'te aynı çıktı.
  - docs-check, `make test` içinde DECISIONS.md'yi görmüyordu: dosya test imajında yoktu ve eksik dosya sessizce atlanıyordu. Artık imajda; zorunlu doküman eksikse kontrol hata verir. Çok hedefli `make` satırlarında her hedef denetlenir.
  - commit-gate, zaman aşımında ve JSON ayrıştırıcı yokken commit'i geçiriyordu. Artık yavaş adımlar 1.100 sn'lik tek bir bütçeyi paylaşır; süre dolarsa ya da girdi okunamazsa commit engellenir. Karar yolları `TestCommitGate` ile sınanır.
  - pgx, URL'de olmayan ayarları `PG*` ortam değişkenlerinden okuyordu; bu ayarlar artık sıfırlanır (`TestConfigIgnoresPGEnvironment`).
  - Yeni testler: R19c (kaydırmadan sonra örnek brief aynı kitleyi bulur), R23b (DB geri gelince readiness kendiliğinden 200'e döner), `.gitignore`'un `.env` dosyalarını dışarıda tutması.
- **Durum:** Kabul (2026-11-29; Faz 3 planıyla onaylandı; aynı gün denetim bulgularıyla kod karara uyduruldu).

## D18 — Gizli bilgi korumaları ve CI

- **Bağlam:** `ai-sessions/` altındaki oturum kayıtları paylaşılacak (R50). Claude'un okuduğu ya da ekrana bastığı her şey bu kayıtlara girer; API key ne kayıtlara ne repoya girmeli (R51b). CI her push ve PR'da lint, test ve smoke testi koşmalı (R55). Kullanıcı isteği (2026-11-29): `.env` için Read/Edit deny kuralı; `.env` okuyan ya da `git commit --no-verify` ile pre-commit taramasını atlayan Bash komutlarını durduran bir PreToolUse hook'u; gitleaks pre-commit taraması (`ai-sessions/` dahil); GitHub Actions CI. Sözdizimi Claude Code dokümanından ve yayımlanmış ayar şemasından doğrulandı.
- **Seçenekler:**
  - (a) Katmanlı koruma: izin kuralları + bash-guard hook'u + commit-gate + git pre-commit hook'unda gitleaks (sabit Docker imajı) + CI.
  - (b) İzin kuralları ve pre-commit framework'ünün (pre-commit.com) gitleaks hook'u.
  - (c) Claude Code sandbox'ı: Bash komutlarında işletim sistemi düzeyinde okuma yasağı.
- **Karar:** (a).
  - İzin kuralları `Read(//**/.env)` ve `Edit(//**/.env)`. Dokümana göre `./path` oturumun o anki dizinine göre çözülür; bu oturumda dizin `backend/`'e kaydığında `./.env` kökü kapsamazdı. `Write(path)` kuralları eşleşmez; `Read` deny kuralı Write'ı da kapsar.
  - Hook'lar exec biçiminde (`command` + `args`) ve `onFailure: block`. Hook çökerse ya da zaman aşımına uğrarsa komut engellenir (Claude Code 2.1.295+; ortamdaki sürüm 2.1.330).
  - bash-guard her Bash komutunda çalışır; komutu kabuk gibi ayrıştırır (tırnaklar, `;`, `&&`, `$(...)`, `sh -c`) ve dört grup komutu engeller: `.env` okuma, kökten özyinelemeli arama, `.env` değerlerini basma, pre-commit taramasını atlama ya da kapatma.
  - gitleaks v8.30.1, index digest'iyle sabit; container `--network none` koşar, bulgular maskelenir. Pre-commit staged hâlleri ve her commit'te `ai-sessions/`'ın tamamını tarar. `make secrets-scan` git geçmişini ve commit'lenebilecek bütün dosyaları tarar.
  - CI: GitHub Actions, `ubuntu-24.04` (amd64). `actions/checkout` commit SHA'sıyla sabit, token salt okunur, gizli bilgi kullanılmaz. Yedi iş: lint (actionlint dahil), `make test`, compose smoke, tarayıcı testi, chaos, imaj taraması ve `make secrets-scan` (`.github/workflows/ci.yml`).
- **Gerekçe:**
  - Doküman, deny kurallarının dosyayı adlandırmadan okuyan komutları (`grep -r pattern .`) ve dosyayı kendisi açan betikleri kapsamadığını yazıyor; bash-guard bu boşluğu daraltır.
  - (b)'deki pre-commit framework'ü host'ta Python ister (Y22) ve `SKIP=gitleaks` ile atlanabilir.
  - (c) en güçlü korumadır, ama her komutun çalışma biçimini değiştirir (Docker soketi, ağ izinleri). Ayrı bir karar olarak öneriliyor.
  - CI, GitHub runner'ları amd64 olduğu için native amd64 koşusunu da sağlar (R42a).
- **Bedel:**
  - bash-guard metinde `.env` geçen her komutu engeller; bunların bir kısmı yanlış alarmdır. `.env.example` ve kaçışlı `\.env` serbesttir.
  - Her commit Docker ister; Docker kapalıyken commit reddedilir.
  - CI imajları her koşuda sıfırdan derler (birkaç dakika).
- **Açık:** (c) sandbox önerisi kullanıcının kararını bekliyordu; Faz 5'te kapalı kalmasına karar verildi (aşağıdaki revizyon).
- **İlgili:** R27, R28, R41, R48, R50, R51, R55, Y22; D16, D17.
- **Revizyon (2026-12-01, Faz 5): imaj taraması (R36a) ve sandbox kararı.**
  - **Tarama:** `make image-scan` ve CI'daki `image scan` işi, yığının imajlarını Trivy 0.76.2 (digest'le sabit) ile tarar: compose'un derlediği backend ve web imajları ile sabitlenmiş postgres. İmaj tar'a kaydedilip salt okunur bağlanır; tarayıcıya Docker soketi verilmez. Düzeltmesi olan CRITICAL bulgu kırmızıdır, HIGH bulgular listelenir. Düzeltmesi olmayanlar atlanır, çünkü taban imaj güncellenene kadar yapılacak bir şey yoktur.
  - **İlk koşunun bulguları (2026-12-01):** Kendi Go imajlarımızda (distroless) HIGH ya da CRITICAL yok. web (nginx Alpine) 6 HIGH. postgres 7 HIGH (Alpine paketleri, örneğin libxml2) ve gosu'nun Go kütüphanesinde 25 HIGH ile 1 CRITICAL (CVE-2025-68121, crypto/tls).
  - **Kabul edilen istisna:** CVE-2025-68121 `scripts/image-scan/postgres.ignore`'da gerekçesiyle durur. gosu yalnızca kullanıcı değiştirip sunucuyu başlatır, TLS bağlantısı açmaz. Sabitlenmiş digest `postgres:16-alpine`'ın en yenisidir (2026-11-18); daha yeni bir imaj bu gosu'yu yeniden derlemedi. İmaj güncellenince istisna yeniden değerlendirilir.
  - **Alternatif (seçilmedi):** Yalnızca rapor; hiç kırmızı olmazdı.
  - **(c) Claude Code sandbox'ı (kullanıcı kararı, Faz 5 planının 12. kararı):** Kapalı kalır. Faz 5'in Docker ağırlıklı işiyle (Docker soketi, ağ) çakışır. Katman 1 ve 2'nin metin eşleştirmesi olması aşağıdaki bilinen sınırlarda yazılı.
- **Bilinen sınırlar (2026-12-01, Faz 6; önceden CLAUDE.md'deydi):**
  - İzin kuralları ve bash-guard metin ve yol eşleştirmesidir, işletim sistemi düzeyinde değildir. bash-guard dosya adını kendisi kuran bir betiği göremez. Tam kapsama Claude Code sandbox'ıyla olur (yukarıda (c): kapalı).
  - `.githooks/pre-commit` dosya araçlarıyla değiştirilebilir. Bunu `Edit(/.githooks/**)` deny kuralı engellerdi; bakım kolaylığı için eklenmedi.
  - Git takma adları ve betik içinden yapılan commit'ler commit-gate'i atlar; pre-commit hook'u ve CI yine çalışır.
  - Subagent'lar yalnızca Read, Grep ve Glob kullanır (`TestAgentFrontmatter`). requirements-auditor komut çalıştıramaz, oturumda yapılıp kayda geçmemiş ölçümleri göremez; bu yüzden kanıtlar faz kaydına (requirements.md §8) yazılır.
  - Subagent'lar CLAUDE.md'yi oturumun başındaki hâliyle görür; oturum içinde değişen bir kural görev mesajında tekrar yazılır.
- **Durum:** Kabul (2026-11-29; kullanıcı isteğiyle, Faz 3 içinde; 2026-12-01'de Faz 5'te revize edildi).

## D19 — API sözleşmesi ve istek kapısı

- **Bağlam:** Faz 4'te uçlar, başlıklar, hata zarfı ve canlı akış koda döküldü. Ayrıntılı sözleşme [docs/api.md](docs/api.md)'de.
- **Karar ve alternatifler:**

| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| Sürüm | Yanıtlarda `ETag: "<version>"`; düzenlemeler `If-Match` ister (yoksa 428), eski sürüm 409 ve `current_version` | Sürümü gövdede taşımak | Standart HTTP başlıkları; istemci ve testler sürümü tek yerden okur |
| Hata zarfı | `code`, `message`, `params`, `errors[]` (JSON pointer, alan kodu, parametreler) | Yalnızca kod ve mesaj | Arayüz hatayı alanın yanında gösterir; aynı liste onarım isteğine de gider |
| Kod kayıt defteri | `internal/apperr` kodları ve HTTP durumlarını tutar; `docs/api.md` ve `web/src/i18n/errors.ts` aynı kodları listeler; `TestErrorCodesDocumented` üçünü karşılaştırır | Kodları handler'larda serbest metin olarak yazmak | Belge, arayüz ve kod birbirinden kaymaz |
| İstek doğrulaması | Ham bayt (64 KiB, UTF-8, tek değer, yinelenen anahtar yok, metinlerde U+0000 yok) → JSON Schema → katı çözüm → alan kuralları | Yalnızca Go struct'ına çözmek | Go'nun çözücüsü eksik alanı sıfırlar, yinelenen anahtarda sonuncuyu tutar (D14) |
| Yol ve yöntem | Bilinen yolda yanlış yöntem 405 ve `Allow`; bilinmeyen yol JSON 404 | Her ikisine 404 | İstemci hatası ayırt edilir; smoke testi 404'ün Go'dan geldiğini görür |
| Liste | Yeniden eskiye, `(created_at, id)` üzerinden opak imleç | Sayfa numarası | Eşzamanlı eklemelerde kayma olmaz |
| Kimlikler | Kampanya, sürüm ve çağrı kimlikleri Go'da UUIDv4; mesaj kimliği SQL'de UUIDv5 (D3) | Sequence | Uygulama rolüne sequence yetkisi gerekmez; kimlik istemciye sızdırılabilir bir sıra taşımaz |
| Elle kural | `PUT /segment` her geçerli kuralı kabul eder; arayüz yalnızca değer düzeltmeye izin verir (Y7) | Sunucuda da yapısal değişikliği reddetmek | Koruma doğrulayıcıdadır; kısıt arayüzün sadeliği için |

- **Revizyon (2026-11-30, M2):** Ham bayt kontrolü metinlerde U+0000'ı da reddeder (`NUL_CHARACTER`); önceden böyle bir brief veritabanında hata verip 500 dönüyordu. Aynı kontrol LLM çıktısına da uygulanır. Brief'in kırpılması iki tarafta aynı kümeyle yapılır (`textx.TrimSpace`, `trimSpace`; ortak vektörler).
- **İlgili:** R1, R4, R5, R21, R33, R36, R39, Y7, Y24; D7, D10, D13.
- **Revizyon (2026-12-01, Faz 5, R36g, planın 11. kararı ve M3 incelemesi): LLM üretimine istemci başına hız sınırı.**
  - **Ne:** `POST /segment` ve `POST /content`, istemci başına ortalama dakikada `LLM_RATE_PER_MINUTE` (10) üretim ve art arda en fazla aynı sayı. Aşan istek 429 `RATE_LIMITED` alır, `Retry-After` başlığı ve `params.retry_after` (sn) beklemeyi söyler; arayüz Türkçe bekleme mesajı gösterir ve bekleme süresini saniye saniye geri sayar. Beklerken "Tekrar dene" göstermez (yine reddedilirdi); süre bitince mesajı kutusuyla birlikte kaldırır. Ekran okuyucu mesajı ilk hâliyle bir kez duyar, saniyeler yalnızca görünür. Yanıtta bekleme yoksa "biraz sonra" der (M4: ekranda kalan sabit "4 sn sonra" kısa sürede yanlış olur).
  - **Nasıl:** api sürecinin belleğinde, istemci başına GCRA: her dakika/N'de bir hak, N'lik kova. İlk dakikada en fazla 2N−1 istek geçebilir; ortalama N'dir. Modele hiç ulaşmayan istek (eski sürüm, süren üretim, olmayan kampanya) hakkını geri alır: runner'ın çağrı sayacı istek bağlamında tutulur. Boştaki istemciler dakikada bir temizlenir.
  - **İstemci kimliği:** nginx'in `X-Real-IP`'si, yalnızca istek nginx'ten (compose'da `web` adının çözüldüğü adres) geldiyse kullanılır. nginx başlığı tarayıcının gönderdiğiyle ezer; başka bir eşten gelen başlık yok sayılır, sınır eşin adresiyle sayılır.
  - **Saat:** Sürecin kendi saati (`time.Now`); sınır saklanmadığı için D9'un veritabanı saati burada rol oynamaz (D9'daki istisna).
  - **Alternatifler (seçilmedi):** Kampanya başına sınır (üretim kirası zaten aynı anda tek üretim sağlar, ama çok kampanyayla döngüyü durdurmaz); veritabanında paylaşılan sınırlayıcı (birden çok api replikasında doğru olur, ama her üretime bir yazım ekler); nginx `limit_req` (yapılandırmada kalır ve Türkçe hata zarfıyla yanıt veremez).
  - **Bedel:** Docker NAT'ının arkasında bütün tarayıcılar tek istemci sayılır; api-smoke (7 üretim) ve smoke-live (2) aynı kovayı paylaşır. Birden çok api replikasında her biri ayrı N verir.
  - **Testler:** `TestClientLimiterArithmetic` (tam 30 sn bekleme, yeniden dolum, iade, temizlik), `TestClientKeyTrustsOnlyTheProxy`, `TestLLMRequestsAreLimitedPerClient` (kitle ve içerik ucu), `TestARequestThatNeverReachedTheModelIsNotCharged`.
- **Durum:** Kabul (2026-11-30; Faz 4 planıyla onaylandı; 2026-12-01'de Faz 5'te revize edildi).

## D20 — LLM istemcisi ve çalıştırma döngüsü

- **Bağlam:** Faz 4 M2'de brief'ten kitle kuralını LLM üretir (key yoksa mock-llm, varsa Claude). Key olmadığı için gerçek API canlı doğrulanamıyor (Risk 1). Bu yüzden istek biçimi testle sabitlenir, mock gerçek API'nin kurallarını uygular (D21) ve her çıktı backend'de doğrulanır (D5).
- **Karar ve alternatifler:**

| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| İstemci | `option.WithoutEnvironmentDefaults()`: base URL ve key yalnızca `internal/config`'ten gelir. SDK retry'ı kapalı (`WithMaxRetries(0)`); istek ve yanıt dökümleri kullanılmaz | SDK varsayılanları | `ANTHROPIC_*` değişkenleri ve profil dosyaları isteği sessizce değiştiremez. Retry'lar çarpılmaz. Dökümler key başlığını içerir |
| İstek | SDK'nın beta ad alanı (`client.Beta.Messages.New`): `output_config.format` ile JSON Schema, `output_config.effort`; refusal fallback açıksa `fallbacks: "default"` ve beta başlığı. `thinking`, sampling parametreleri, prefill ve `tool_choice` gönderilmez | Kararlı ad alanı ve JSON'u prompt'ta istemek | Fallback yalnızca beta'da. Şema uyumunu API zorlar; backend yine de doğrular. claude-opus-5-5'te bu parametreler 400 döner |
| Effort ve `max_tokens` | `LLM_EFFORT=low`; segment için `max_tokens` 16.000 (düşünme de bu bütçeden düşer) | `medium` (modelin varsayılanı) | İş basit; gecikme önemli. Gerçek modelde ölçülemedi |
| Refusal fallback | Kapalı: ret `LLM_REFUSED` ile biter (varsayılan; `LLM_REFUSAL_FALLBACK=on` açar; revizyon 2026-12-01). Açılırsa yedek modelin çıktısı da aynı doğrulayıcıdan geçer. Yanıtı veren model `llm_calls.served_model`'e, kullanıldığı da `fallback_used`'a yazılır ve arayüzde gösterilir | Açık (Faz 4'teki varsayılan) | Açık olsaydı: gerçek modeldeki ret kullanıcıya hata yerine yanıt olarak döner. API alanı reddederse her çağrı 400 alır; o zaman değişkenle kapatılır (README) |
| Hata sınıfları | 408, 409, 429, 5xx (529 dahil) ve bağlantı hataları geçicidir: en fazla 2 retry. Bekleme max(`retry-after`, 1 sn·2ⁿ⁻¹ ±%20), istek içinde bir zamanlayıcıyla. `retry-after` kırpılmaz: tamsayı saniye, HTTP tarihi (yanıtın `Date` başlığına göre; yoksa şimdiye göre) ya da `retry-after-ms` okunur; geçersiz değer (kesirli, negatif, `inf`) yok sayılır ve geri çekilme uygulanır. Adımın kalan süresine sığmayan `retry-after` adımı bitirir; erken denenmez. 400, 401, 402, 403, 404 ve diğer kalıcı durumlar kesindir, retry yoktur. `refusal` durdurur. `max_tokens` geçersizdir; çıktı tam görünse bile kullanılmaz (`OUTPUT_TRUNCATED`). Doğrulama hatası en fazla 2 onarım alır. `uninterpretable` nihaidir, onarılmaz | SDK'nın retry'ı | Her deneme kaydedilir; bütçe tek yerde tutulur (D6) |
| Bütçe | Adım başına en fazla 5 çağrı (1 + 2 retry + 2 onarım) | Ayrı bütçeler | D6; `TestCallBudgetIsFive` |
| Zaman aşımları | Çağrı 30 sn, adım 100 sn; istemci giderse çağrı iptal edilir | Tek zaman aşımı | Üretim kirası (120 sn) adımdan uzundur: çalışan adım kirasını kaybetmez. Çöken api kampanyayı en geç 120 sn sonra bırakır |
| Onarım | Tek turluk yeni istek: zarfta brief, önceki çıktı ve JSON yollu hatalar; asistan turu geri gönderilmez | Çok turlu konuşma | Prefill yasağı ve düşünme blokları yüzünden çok turlu yapı kırılgan |
| Zarf | Kullanıcı mesajı tek JSON nesnesi: `brief`, onarımda `repair` | Serbest metin, etiketler | Brief'teki metin (`</brief>` gibi) prompt'un yapısını bozamaz; alıcı verisi gitmez (R30d) |
| Kayıt | Her deneme `llm_calls`'a yazılır, istemci gitse de (`context.WithoutCancel`, 5 sn süre sınırıyla): `run_id`, tür (`initial`, `retry`, `repair`), sonuç, HTTP durumu, yanıtı veren model, doğrulama hataları, ham çıktı (en fazla 64 KiB). U+0000, Postgres saklayamadığı için U+FFFD olarak yazılır. İstek başlıkları ve key kaydedilmez | Yalnız başarılı çağrıyı kaydetmek | R32 denetimi; arayüz deneme sayısını buradan gösterir |
| Prompt | `internal/llm/prompts/segment.v1.txt` gömülüdür. Yeni metin yeni dosya ve yeni sürüm demektir; yayımlanmış her prompt'un özeti testte sabittir (`TestPublishedPromptsDoNotChange`) | Kodda sabit metin | Her `llm_calls` satırı gönderildiği metni sürümüyle anar |
| Kira ve yazım | Kira tek UPDATE'le alınır (sürüm, düzenlenebilir durum, boş kira). LLM çağrısı transaction dışında yapılır. Sonuç sürüm ve kira token'ıyla tek CAS'la yazılır; başarısızlıkta ya da istemci gidince kira bırakılır (5 sn süre sınırıyla). Kirası dolup başkasına geçen üretim yazamaz | Çağrı boyunca `SELECT … FOR UPDATE` | LLM süresince satır kilidi tutulmaz. Arada yapılan düzenleme kazanır, sonuç atılır (D13) |

- **Bedel:** Fallback alanı, yanıtı veren modelin bildirimi ve `usage` ayrıntıları gerçek API'de doğrulanamadı; mock'un `fallback` senaryosu SDK'nın ayrıştırmasını sınar. `retry-after` testi gerçek zamanda en az 1 sn bekler.
- **Revizyon (2026-11-30, M3):** Akışlı çağrılar (D23) aynı döngüden geçer: retry, onarım ve beş çağrılık bütçe ortaktır; bir `Observer` metni geldikçe alır. Akışa özgü sonuçlar: akış ortasındaki hata olayı türüne göre sınıflanır (200 durumundan sonra gelir); `message_stop` olmadan kopan akış `stream_incomplete` olur ve yeniden denenir, metni doğrulanmaz; zamanlayıcıların kestiği çağrı `first_event_timeout`, `idle_timeout` ya da `total_timeout` kaydıyla zaman aşımıdır. Akış çağrılarında SDK'ya istek süresi verilmez: gövdenin okunmasını da kısıtlardı.
- **İlgili:** R2, R24–R26, R28, R30, R32, R33d; D5, D6, D13, D21, D23.
- **Revizyon (2026-12-01, Faz 5, kullanıcı kararı):** Refusal fallback'in varsayılanı `off`. Geliştirme ortamında API key yoktu ve beta alanı gerçek API'yle hiç denenmedi. Değerlendirici kendi key'iyle çalıştırırsa ve API alanı reddederse her LLM çağrısı 400 alır, bütün LLM akışı kırılırdı; bu risk alınmadı. Kapalıyken model reddederse adım `LLM_REFUSED` ile biter (önceki alternatif). Key'i olan `LLM_REFUSAL_FALLBACK=on` ile açar ve `make smoke-live` ile dener; API alanı reddederse çıktı `LLM_REQUEST_REJECTED` gösterir ve ayarı geri almayı söyler. `TestRefusalFallbackIsOffByDefault`. Fallback kodu ve testleri (mock'un `fallback` senaryoları) yerinde kalır.
- **Durum:** Kabul (2026-11-30; Faz 4 planının 3. ve 6. kararları; 2026-12-01'de Faz 5'te revize edildi).

## D21 — mock-llm ve api-smoke

- **Bağlam:** Key yokken akış mock-llm ile çalışır (R29), testler ağa çıkmaz (R27b). Mock'un gevşek olması, üretimde 400 alacak bir isteğin testlerde geçmesi demektir.
- **Karar ve alternatifler:**

| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| Wire | Gerçek API'nin yanıt ve hata biçimi (`request-id` dahil); boş düşünme bloğu; yalnızca sabit mock anahtarı kabul edilir, başka her anahtar 401 alır | Süreç içi sahte istemci | Her testte SDK'nın kendi ayrıştırıcısı koşar; gerçek key'in mock'a gitmediği kanıtlanır |
| İstek denetimi | Gerçek API'nin 400'leri: sampling parametreleri, prefill, zorunlu `tool_choice`, kapalı ya da bütçeli thinking, desteklenmeyen şema anahtarları, `additionalProperties: false` eksikliği, `type` ya da `properties` yanında `anyOf`, isteğe bağlı ve birleşim tipli parametre sınırları, beta başlığı olmadan `fallbacks`, bilinmeyen alan, eksik `anthropic-version` | Denetimsiz mock | Üretimde reddedilecek istek testte de kırılır (`TestRequestChecksMatchTheRealAPI`) |
| Beyin | Brief `textx.FoldKey` ile katlanır; birkaç Türkçe kalıp tanınır: şehir (şemadaki listeden, "dışında" ile `not_in`), "son N gün/hafta/ay", sepet, alışveriş yapan ya da yapmayan, dil, kanal. İfade edilemeyen ölçütler (yaş, cinsiyet, sadakat, doğum günü) `unmapped`'e alıntılanır. Hiçbir ölçüt yoksa `uninterpretable`: "Mock bu brief'i yorumlayamadı" | Sabit yanıt | Örnek brief Y2'deki kuralı birebir verir (R2b); tanımadığı brief'te kural uydurmaz (R29e) |
| Senaryolar | Brief'teki `[mock:<ad>]` ya da `MOCK_LLM_SCENARIO`. `_once` senaryoları her üretimin ilk çağrısını bozar, onarımı ya da retry'ı başarılı olur: onarım senaryoları istekteki onarım alanına bakar; retry aynı gövdeyi tekrarladığı için `rate_limited_once` bir gövdenin tek sayılı görülmelerini 429'la yanıtlar. `rate_limited_long` iki dakika sonrasını HTTP tarihiyle bildirir (adıma sığmayan bekleme). Bilinmeyen ad 400 döner | Yalnız env | Değerlendirici onarımı ve hata durumlarını yeniden başlatmadan canlı görür (R29d); yazım hatası sessizce `ok` olmaz |
| SQL injection | `sql_injection` şehir değerini `İstanbul'; DROP TABLE users;--` yapar. Doğrulayıcı onu `UNKNOWN_CITY` ile yoluyla reddeder; onarımlar da reddedilir; 422 `LLM_OUTPUT_INVALID`. `sql_injection_once` onarımın çalıştığını gösterir | — | Model çıktısının yalnızca veri olduğunun kanıtı (R30a): `users` sayısı değişmez, sürüm yazılmaz |
| Test kancası | `Deps.OnRequest` gelen gövdeleri testlere verir | — | Golden request (R28e) ve kişisel veri kontrolü (R30d) |
| api-smoke | v2: kural üretimi; birebir kural (jsonb eşitliği) ve sayılar = referans SQL; elle düzeltme; injection → 422, `users` sayısı aynı, sürüm yok. Değerler psql'e değişken olarak bağlanır, SQL metnine girmez. LLM çağrılarına adım bütçesine uyan 110 sn verilir. Sağlayıcı `claude` ise birebir kontroller ve mock senaryoları atlanır | Go istemcisi | Faz 4 planının 4. kararı: host'ta yalnızca sh, curl ve psql (container'da) |

- **Revizyon (2026-11-30, M3):**
  - Mock `stream: true` isteklerini gerçek olay dizisiyle yanıtlar: `message_start`, `ping`, boş düşünme bloğu ve `signature_delta`, rastgele kod noktası sınırlarında (JSON kaçışlarının içinden de) bölünmüş `text_delta`'lar, araya `ping`'ler, `message_delta`, `message_stop`; parçalar arası gecikme `MOCK_LLM_CHUNK_DELAY_MS` (80).
  - Her senaryo önce bir yanıt planına dönüşür; plan JSON ya da SSE olarak yazılır. Akıştan önceki hatalar (429, 529, 5xx) iki biçimde de HTTP hatasıdır.
  - İçerik beyni: brief'in tonu ("samimi" → sen, "resmi" ya da hiçbiri → siz), sepet ifadesi ve indirimi; SMS ve konu, zarftaki en uzun değerlerle sınıra sığan ilk şablon. İndirimi SMS'te "%30", gövdede "yüzde 30" diye yazar.
  - Yeni senaryolar: `wrong_discount` ve `invented_link` (R12 uyarılarını canlı göstermek için, kullanıcı isteği), `sms_too_long`, `sms_too_long_once`, `unknown_variable`, `stream_error`, `stream_error_once`, `cut`, `slow_stream`, `slow_thinking`, `stall`, `ping_gap`.
  - Akış senaryoları yalnızca akışlı çağrıyı etkiler; stream'siz kitle adımı normal yanıt alır. Böylece senaryo, arayüzde içerik adımına kadar gelinip görülebilir.
  - api-smoke v3: nginx üzerinden içerik akışı (en az 5 `field_delta`, ilk ve son bayt arasında ≥ 1 sn), örnek brief'te uyarı 0, en kötü durumda SMS ≤ 160 ve konu ≤ 80, iki R12 senaryosunun uyarıları.
- **Bedel:** Beyin bir model değildir; README sınırlarını yazar. Mock'un kuralları gerçek API'den ayrışabilir; ayrışma ancak key'le koşan canlı smoke testinde (`make smoke-live`, R28f) görülür. Hedef Faz 5'ten beri var; key olmadığı için gerçek key'le hiç koşmadı.
- **Revizyon (2026-11-30, Faz 4 M4):** mock-provider tamamlandı: anahtar başına rezervasyon (30 sn'de devralma, token'la kabul); `H(tohum, anahtar, deneme)` ile deterministik hatalar (%5 503, %3 429 ve `Retry-After: 1–3`, %1 kabulden sonra geç yanıt); 50–500 ms gecikme; kendi sınırı (kanal başına herhangi bir 1 sn'de 100; aşan istek 429, gövde kodu `rate_limited`, enjekte 429'un kodu `injected_429`, `request_log`'da ayrı sonuçlar); durum ucu (`GET /v1/messages/{key}`) ve inceleme ucu (`GET /v1/inspect`). Kayıtlar varış zamanıyla yazılır. api-smoke v4: örnek brief onay, gönder ve `completed`'a gider; demo brief binlerce mesajla gönderilir ve dashboard'un istek/sn'si örneklenir; sonda bütün seed'e gönderin süresi ölçülür (R14a); üçünde de send-check koşar (D24).
- **Revizyon (2026-11-30, M4 kod incelemesi):** Senaryolu testler için mock-provider'a bir ret hatası eklendi (`FaultReject`: 422 `invalid_recipient`). Yalnızca test planıyla seçilir, yüzdelerle hiç üretilmez.
- **İlgili:** R2b, R24b, R27, R28e, R29, R30, R42c; D6, D9, D20.
- **Durum:** Kabul (2026-11-30; Faz 4 planının 4. ve 7. kararları; aynı gün M4'te revize edildi).

## D22 — İçerik ve doğruluk kontrolleri

- **Bağlam:** SMS 160, konu 80, gövde 5.000 karakteri aşmamalı (R8, R9). Sınır render edilmiş metne uygulanır (Y4), ama içerik yazılırken alıcı belli değildir. LLM içeriğinde uydurma oran, bağlantı ya da tarih olabilir (R12). Faz 4 M3 planının kararları geçerli: içerik kitle ister (1), ton brief'le gider (2), geçersiz içerik `CONTENT_INVALID` (3), yazıyla sayı tanınmaz (4), önizlemede gerçek abonelik bağlantısı (5).
- **Karar ve alternatifler:**

| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| En kötü durum | Şablonun düz kod noktaları ve her değişken için kitlenin kanal bazında erişilebilir kişileri içindeki en uzun değer ya da daha uzunsa geri dönüş metni; SMS'e altbilgi ve satır sonu eklenir. Gövde yazıldığı hâliyle de sınıra sığmalı. Arayüzün sayacı aynı ölçümü yapar (`FieldLength` ve `fieldLength`, ortak test vektörleri) | Yer tutucuyu sabit bir uzunlukla saymak | Seed'deki 40 kod noktalı ad gerçekten kitlede; sınır gerçek alıcıya göre tutar (R10e) |
| Kitle şartı | İçerik üretimi ve elle kayıt kitle ister (409 `SEGMENT_REQUIRED`) | Bütün kullanıcıların en uzun değerleri | En kötü durum kitleye bağlı; kitle değişirse onay (M4) yeniden ölçer |
| Değişkenler | Beyaz liste `first_name`, `last_name`, `city`; `{{ ad }}` kanonik `{{ad}}` olur; liste dışı `UNKNOWN_VARIABLE`, eşleşmeyen süslü parantez `BROKEN_VARIABLE` | Serbest değişken | Y15 |
| Render | Tek geçiş; boş ya da süslü parantez içeren değer geri dönüş metnini alır, böylece değer yanındaki parantezle de `{{` oluşturamaz | Değeri aynen yazmak | R10c ve R10g birlikte: değer yorumlanmaz ve mesajda `{{` görünmez |
| Normalleştirme | NFC, kenar boşlukları (`textx.TrimSpace`), konu tek satır. Boşluk kuralı render sonrası da: yalnızca soyadından oluşan metin boş sayılır, çünkü soyadının geri dönüş metni boş | — | Sayım ve kırpma iki tarafta aynı; soyadı olmayan alıcıya boş metin gitmez (R9a, R9b) |
| Uyarıların tespiti | Metin NFKC'ye çevrilir; rune rune hizalı, Türkçe katlanmış bir kopyada aranır, değer özgün metinden gösterilir. Sıra: bağlantı, tutar, yüzde, kupon, tarih, son gün, abonelik ifadesi; her çıkarıcı bulduğunu maskeler ("%12.5" tarih, "99.90 TL" yüzde sayılmaz) | Tek bir düzenli ifade | Biçimler birbirine karışmaz; her biçim fikstürle sınanır |
| Eşdeğerlik | Yüzde ve tutar sayıya (binlik nokta düşer, ondalık virgül nokta olur), tarih (gün, ay)'a, son gün ifadeleri kanonik Türkçe ifadeye, bağlantılar şemasız ana makine ve yola çevrilip karşılaştırılır. `%30`, `% 30`, `30%`, `30 %`, `yüzde 30` aynı değer (kullanıcı isteği) | Metin eşitliği | Brief'te "%30", içerikte "yüzde 30" uyarı vermez; "%50" verir |
| Teklif | Brief'teki her yüzde ve tutar açık her kanalın metninde aranır; yoksa `OFFER_MISSING` | Yalnızca fazlasını aramak | R12d |
| Güncellik | Uyarılar her okumada güncel brief ve bağlantıyla yeniden hesaplanır; sürüm satırı yazıldığı anınkileri denetim için saklar | Yalnızca saklananı göstermek | Brief değişince ekran bayat uyarı göstermez; onay da güncelini kabul eder |
| Kimlik | `kod:alan:tür:değer` (`OFFER_MISSING`'de alan yerine kanal; uzun değer özetle kısalır, revizyona bakın) | Sıra numarası | Onay uyarıyı kimliğiyle kabul eder; yeniden hesaplamada değişmez |

- **Bedel:** Yanlış alarm ve kaçırma riskleri:
  - Yazıyla sayı ("yüzde otuz") ve çıplak sayılar ("2 al 1 öde") denetlenmez.
  - "18.12" gibi bir ondalık tarih sanılabilir; tamamı büyük harfli bir model adı ("IPHONE15") kupon sanılabilir.
  - Brief'teki kitle penceresi ("son 30 gün") içerikte tekrarlanırsa son gün ifadesi olarak susar.
- **Revizyon (2026-11-30, M4 kod incelemesi):** Uyarı kimliğinin değer kısmı en fazla 64 kod noktasıdır (`kod:alan:tür:değer`). Daha uzun bir değer (izleme parametreli bir bağlantı gibi) ilk 47 kod noktası, `~` ve tamamının SHA-256 özetinin 16 hanesiyle yazılır. Kimlik kararlı ve değere özgü kalır; uyarıda bağlantının tamamı gösterilir. Önceden 200 karakteri aşan kimlik onay isteğinin şemasına takılıyor, kampanya onaylanamıyordu.
- **İlgili:** R7–R12, R13g, Y4, Y14–Y16, Y25; D5, D15, D23.
- **Durum:** Kabul (2026-11-30; Faz 4 M3 planı; aynı gün M4'te revize edildi).

## D23 — Akışlı içerik üretimi

- **Bağlam:** İçerik ekrana akarak gelmeli (R7b), ama yalnızca doğrulanmış sonuç kaydedilir (R7c). Akış yarıda kesilirse hiçbir şey kaydedilmez (R7d). İstemci giderse çağrı iptal edilir (R26e, Y13). Key olmadığı için gerçek akışın zamanlaması ölçülemiyor.
- **Karar ve alternatifler:**

| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| Taşıma | `POST /content` yanıtı SSE; tarayıcı `fetch` ve `ReadableStream` ile okur. Akıştan önceki hatalar normal JSON zarfı; sonrakiler `error` olayı. `retry:` satırı yok | EventSource ile GET | EventSource'un kendiliğinden yeniden bağlanması ücretli çağrıyı yeniden başlatır (D7) |
| Olaylar | `started`, `attempt`, `field_delta`, `fallback`, `draft_discarded`, sonda tam bir `result` ya da `error`; 15 sn'de bir `: ping`. Hatalarda alan yolu, kod ve parametreler gider; ayrıştırıcının serbest metinli açıklaması (`detail`) gitmez, `llm_calls`'ta kalır. Kapanış ya da yazma hatası akışı `UNAVAILABLE` ile bitirir | Yalnızca metin parçaları | Arayüz taslağın atıldığını, retry'ı ve onarımı bilir; ham çıktı hiç gitmez |
| Yeniden deneme | Arayüzün "Tekrar dene"si önce kampanyayı okur. Sürüm çakışmasında ya da kopan akışın sonucu kaydedilmiş çıkarsa yeni üretim başlatmaz; yoksa okunan sürümle üretir | Aynı sürümle yeniden POST | Eski sürüm 409 döngüsüne girer; kaydedilmiş bir sonuç için ücretli çağrı boşuna tekrarlanır |
| Alan ayrıştırıcı | `jsonx.FieldStream`: üst düzey metin alanlarının çözülmüş parçaları; bölünmüş kaçışlar, `\uXXXX` ve vekil çiftleri tamamlanana kadar tutulur; eşi olmayan vekil U+FFFD (`encoding/json` gibi); bozuk girdi, akışı "bozuk" yapar | Taslakta ham JSON göstermek | Her bölünme noktasında `json.Unmarshal` ile aynı sonuç (test) |
| Zamanlayıcılar | İlk bayt 20 sn; ilk metin parçasından sonra iki bayt arası 15 sn; çağrı başına toplam 90 sn ve adımın kalanı. Bayt, istek bağlamıyla taşınan bir SDK ara katmanında sayılır (SDK `ping`'i olay olarak vermez) | Boşta kalmayı ilk bayttan saymak | Gerçek modelin düşünürken ping gönderip göndermediği key olmadan doğrulanamadı; sessiz düşünmeyi kesmemek için boşta kalma ilk metinle başlar. Mantık `testing/synctest` ile sahte saatte sınanır |
| Yazma | Yalnızca istek goroutine'i yanıta yazar; üretim kendi goroutine'inde, olaylar tamponlu kanaldan gelir; her yazmaya 10 sn süre sınırı | Üretim goroutine'inin yazması | Takılan tarayıcı akışı kilitlemez ve modelin susması gibi görünmez |
| Kira | Kitle üretimindeki kira ve CAS; kitle yoksa akış başlamadan 409 | — | D13, R33d |

- **Bedel:** Gerçek API'de yedek modelin metni nasıl sürdürdüğü ve sessiz düşünmede ping gelip gelmediği doğrulanamadı; mock iki durumu da taklit eder. Taslak kullanıcıya gösterildikten sonra atılabilir; arayüz bunu açıkça söyler.
- **İlgili:** R7, R26, R39; D6, D7, D13, D20, D21, D22.
- **Durum:** Kabul (2026-11-30; Faz 4 M3 planı).

## D24 — Gönderim hattı, dashboard'daki iki hız ve iki kontrol

- **Bağlam:** Kullanıcı isteği: hız sınırı arayüzde görünsün; gönderim bitince dashboard'daki "gönderildi" sayısı mock sağlayıcının kabul ettikleriyle aynı olsun; sağlayıcının kendi "çok hızlı" 429'u hiç gelmesin ve bilerek ürettiği rastgele 429'lar bu sayıya karışmasın. Örnek brief yaklaşık 400 mesajla birkaç saniyede bittiği için hız sınırı onunla görünmez.
- **Karar ve alternatifler:**

| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| Deneme kaydı | `send_attempts` (00005): mesaj, deneme no, kampanya, kanal, isteğin çıktığı an (uygulama saatinde; `provider/client.go` `WroteHeaders`, D24 revizyonu), süre, HTTP durumu, sonuç, sağlayıcı kodu. Sonuç yazımıyla aynı ifadede, yalnızca token'lı yazım bir satır değiştirirse eklenir | Mesaja `last_attempt_at` sütunu | Bir mesajın birkaç denemesi aynı pencereye düşebilir; sütun onları tek sayar. Kayıt ayrıca R17d'yi ve sağlayıcı günlüğüyle "istek = deneme" karşılaştırmasını verir |
| Dashboard'daki hız | Kanal başına iki sayı: istek/sn (tekrarlar dahil, sınırın saydığı; ≈ 90) ve gönderildi/sn (kabuller; %9 hata enjeksiyonuyla ≈ 82) | Yalnızca gönderildi/sn | Sınır istekleri sayar; yalnızca kabuller gösterilseydi 90 hiç görünmezdi |
| Demo brief | "Türkçe konuşan ve son 6 ayda alışveriş yapan kullanıcılara SMS ve e-posta ile %10 indirim duyurusu gönder." 2.405 kişi; SMS 1.607 ve e-posta 1.788 mesaj; uyarı yok. Hız sınırında yaklaşık 22 sn, son tekrarlarla birlikte yaklaşık 35 sn | "Türkçe konuşan kullanıcılara …": yaklaşık 6.300 mesaj, hız sınırında yaklaşık 37 sn, geniş kitle uyarısı | Uyarısız akış ve kısa koşu; 22 sn hız sınırını görmeye yeter |
| İki kontrol | Tek dosya `testkit/send_check.sql`: `make send-check` (dashboard sayısı `/stats`'tan, sağlayıcının sayıları psql'den), api-smoke v4 ve R44 aynı sorguyu koşar. Sağlayıcının kendi 429'u `request_log`'da `rate_limited`, enjekte 429 `fault_429` | Sonucu dashboard'da göstermek | api mock şemasını okuyamaz (D16); denetim aracı ürün arayüzüne karışmaz |
| Uç kontrolü | En yoğun 1 sn, sağlayıcının varış kayıtlarından, bütün kampanyalar birlikte (sınır globaldir) | Worker'ın kendi sayımı | Sınırın ölçüldüğü yer sağlayıcının gördüğüdür |

- **Bedel:** api-smoke ve CI üç gönderimle (örnek brief, demo brief ve 7.035 mesajlık bütün seed) yaklaşık 2 dk uzar (verify'da api-smoke yaklaşık 145 sn). Gerçek zamanlı hız `make test`'te (dispatch'in tempo ve worker testleri) ve `make chaos`'un hız adımında ölçülür; api-smoke'ta da dashboard'un istek/sn'si ve sağlayıcının en yoğun 1 sn'siyle görülür. Durum sorgusu slot almaz (D4).
- **Revizyon (2026-11-30, CI ve kullanıcı kararları):** Bütün seed'e (5.000 kişi, 7.035 mesaj) gönder, mesaj satırlarını isteğin içinde yazıyordu. Süre kitleyle doğrusal büyüyordu: yerel üretim derlemesinde 343–368 ms, CI'da `-race` altında 851 ms, CI'ın üretim derlemesinde 1.148 ms. Kullanıcı kararıyla asenkron genişletme seçildi (D1, D8): gönder durumu değiştirir ve kitleyi kimlik ve adres listesi olarak dondurur, mesajları worker bu listeden ekler. Gönderin işi artık kanal başına bir sorgu ve tek satırlık bir yazım; R14a'nın 500 ms'si hem `make test`'te hem api-smoke'ta (üretim derlemesi, nginx üzerinden) ölçülür. Dashboard, mesajlar oluşana kadar sayaçlar yerine "Mesajlar kuyruğa alınıyor…" der (`expanding`). Alternatif (seçilmedi): ölçümü yalnızca üretim derlemesine taşıyıp CI'da raporlamak; R14a yavaş makinede sağlanmazdı.
- **Revizyon (2026-11-30, Faz 4 kapanışı):** send-check, sağlayıcının istek sayısını yalnızca ona ulaşan denemelerle karşılaştırır: HTTP yanıtı alan ya da yazılıp yanıtsız kalan denemeler. Reddedilen bağlantı da bir denemedir (D4) ama sağlayıcı onu hiç görmez; eşitlik önceden sağlayıcı kapalıyken doğru bir gönderimi FAIL sayardı (`TestSendCheckCountsOnlyAttemptsThatReachedTheProvider`). Demo brief'in sayıları (2.405 kişi, SMS 1.607, e-posta 1.788) artık testle sabit (`TestDemoBriefAudience`).
- **Revizyon (2026-12-01, Faz 5, kullanıcı kararı): zaman damgaları kesin anlardan.** CI'da tüm seed'e gönderimde send-check sağlayıcının kaydında bir saniyede 105 (SMS) ve 101 (e-posta) istek gördü. Sağlayıcının bellekteki kendi sınırlayıcısı ise (gerçek varış anıyla çalışır) hiçbir isteği reddetmedi. Önce ölçüldü, sonra karar verildi.
  - **Ölçüm:** Geçici debug loglarıyla bizim gönderim anımız ve sağlayıcıya varış anı Go'da kesin olarak alındı ve aynı koşudaki veritabanı damgalarıyla karşılaştırıldı (iki worker, iki kampanya, varsayılan hatalar, kanal başına en yoğun 1 sn):

| Ölçüm | SMS | E-posta |
|---|---|---|
| Gerçek gönderim anı (geçici log) | 93 | 94 |
| Gerçek varış anı (geçici log) | 93 | 94 |
| Eski damga: `send_attempts.started_at` | 93 | 94 |
| Eski damga: `request_log.received_at` | 98 | 94 |

  - **Neden:** Bizim gönderimimiz ve gerçek varış sınırın altındaydı; 100'ü yalnızca kaydın damgası aşıyordu. Eski damga "ifadenin başladığı an eksi Go'da önceden ölçülen süre" idi. İfade bir veritabanı bağlantısı beklediyse bu bekleme varış anına ekleniyor, yük altında damgalar kayıyordu. Yavaş CI'da kayma 100'ü geçirdi. Aynı yöntem `started_at`'te de vardı.
  - **Karar:** Damgalar kesin anlardan yazılır. `received_at`, isteğin mock'a vardığı Go anıdır. `started_at` (ve `first_attempt_at`), isteğin başlıklarının yazıldığı Go anıdır (`httptrace.WroteHeaders`; istek hiç çıkmadıysa çağrının başı). İkisine de test saatinin kayması eklenir (D9). Kontrol aynı kalır: herhangi 1 sn'de en fazla 100 istek, sağlayıcının kendi 429'u 0. Testler: `TestArrivalTimeIgnoresTheWaitForTheDatabase` (eski damga 491 ms kayıyordu), `TestAttemptStartIsTheMomentTheRequestLeft` (tek bağlantılı sonuç havuzunda 407 denemenin 185'i 50 ms'den fazla kayıyordu).
  - **Düzeltmeden sonra aynı koşul (iki worker, varsayılan hatalar, 7.006 SMS ve 7.683 e-posta isteği):** gerçek gönderim ve varış 91/91, yeni `started_at` ve `received_at` damgaları 91/91, sağlayıcının kendi 429'u 0.
  - **Alternatif (seçilmedi):** Kesin anlar için yeni sütunlar; eski damgalar karşılaştırma için kalırdı. Yalnızca test için şemayı büyütür.
  - **Gözlem:** Ölçümlerden birinde Mac uykuya geçti (9 dk 45 sn). Uyanınca veritabanı saati ileri atladı, Go'nun monoton saati atlamadı; o an kanal başına 181 istek gitti. Normal çalışmada olmayan bir saat sıçraması; kullanıcı kararıyla düzeltilmedi, faz kaydına gözlem olarak yazılır.
- **Revizyon (2026-12-01, Faz 5):** `make chaos`'un hız adımı, sağlayıcının hata oranlarını adım boyunca dışa aktarır. Önceden worker'ı yeniden başlatan komut, bağımlılığı olan mock-provider'ı varsayılan hatalarla yeniden oluşturuyordu ve "hatalar kapalı" ölçümü hatalarla yapılıyordu; adım artık enjekte edilen hata sayısının 0 olduğunu da doğrular. Sağlayıcı ya da veritabanı kesintisinden sonra send-check `OUTAGE=1` ile koşar: sağlayıcının kendi kaydı kesintide eksik kalabildiği için istek ve deneme farkı nedeniyle yazılır; "gönderildi = kabul" ve çift kontrolleri kesin kalır.
- **Revizyon (2026-12-01, Faz 5, M4 CI koşusu): send-check iki tarafın tepe değerini yazar.** M4'ün CI koşusunda (ce6d5c1) demo gönderiminde sağlayıcı bir saniyede 104 SMS isteği kaydetti ve kendi sınırlayıcısı 5'ini 429'la geri çevirdi (kayıp ve çift 0). Damga düzeltmesinden sonra sağlayıcının kendi 429'u ilk kez görüldü; send-check bizim tarafın tepe değerini yazmadığı için fazlalığın gönderdiğimiz anda mı yoksa yalnızca varışta mı oluştuğu o koşuda ölçülemedi. send-check artık kanal başına iki tepe yazar: `sent_1s` (isteğin worker'dan çıktığı an, `send_attempts.started_at`) ve `peak_1s` (sağlayıcıya varış); ikisi de ≤ 100 olmalı. Reddedilen bağlantı da `sent_1s`'e sayılır, yani değer yukarı doğru yanılır.
- **İlgili:** R15, R16, R17d, R18, R20, R44; D2, D4, D7, D16, D21.
- **Durum:** Kabul (2026-11-30; Faz 4 M4 planının 1–3. kararları; aynı gün M4'te, 2026-12-01'de Faz 5'te revize edildi).

---

## D25 — Gözlem: metrics ve loglar

- **Bağlam:** R22 ve R32b `/metrics`'i ister. Kullanıcı isteği (Faz 5): metrics'te gönderimin yanında LLM tarafı da görünsün. Y20 Prometheus/Grafana konteyneri dışarıda bırakır. D12 "metrikler yalnızca korunan yazım başarılı olunca artar" der.
- **Karar ve alternatifler:**

| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| Kütüphane | `prometheus/client_golang` (D14); her süreç kendi registry'si, Go çalışma zamanı ve süreç serileri dahil | Elle yazılmış metin formatı | Standart biçim, histogram ve test ayrıştırıcısı hazır |
| Olaylar | Worker: deneme (kanal × sonuç), sağlayıcı yanıt kodu (`none`: yanıt yok), retry, bitiş (kanal × durum × neden), slot kaçırma (D2), kira geri alma (S12–S14), deneme süresi. api: LLM çağrısı (adım × tür × sonuç), süre ve ilk olay histogramları, token, doğrulama hatası, fallback, çalıştırma sonucu (`ok` ya da hata kodu), HTTP isteği (rota × kod). Hepsi yazımı commit olduktan sonra artar | Bütün sayılar scrape anında DB'den | Olay sayacı, olayların sayıldığını kanıtlar (R22c testi); DB'den okumak her scrape'te sorgu çalıştırır |
| Durum | Worker scrape anında tek sorguyla okur: kanal × durum mesaj sayısı, kuyruk derinliği, en eski bekleyen mesajın yaşı; sorgu başarısızsa `scc_queue_scrape_ok 0` | Süreç içi gauge | Yeniden başlatmadan sonra da doğru; iki worker'da aynı değeri verir (toplanırken `max`) |
| Erişim | `GET /metrics` iç ağda, kapının dışında, nginx'te yok; `make metrics` iki servisin `scc_` satırlarını `probe` ile basar | nginx'te `/metrics` | Gözlem ucu ürün kapısından geçmez (D16) |
| Loglar (R38b) | api'de istek sırasında yazılan her satırda `request_id` (nginx'in `X-Request-ID`'si ya da yenisi). Worker satırları kanal ve ilgili `campaign_id`/`message_id` taşır; worker'da istek olmadığı için `request_id` yoktur | Worker'da yapay bir istek kimliği | Kimlik bir isteği izlemek içindir; worker'daki iş kampanya ve mesajla izlenir |
| `first_event_ms` (R32a) | Akışlı çağrının ilk baytına kadarki süre yazılır; akışsız çağrıda NULL | — | Sütun vardı ama hiç yazılmıyordu (Faz 5 keşfi) |

- **Bedel:** Süreç sayaçları yeniden başlatmada sıfırlanır (Prometheus bunu `rate()` ile karşılar); süreç ölünce sayaçları görünmez, durum gauge'ları kalan worker'dan okunur.
- **Doğrulama:** `TestWorkerMetricsMatchTheDatabase`, `TestLLMMetricsMatchTheCallRecords`, `TestFailedRunsAreCountedByCode`, `TestEveryRequestLogLineCarriesTheRequestID`, `TestTheAPIKeyNeverLeaves`. Web derlemesi çıktıda key deseni bulursa başarısız olur (R28d).
- **İlgili:** R22, R28d, R32, R38; D12, D14, D16, Y20.
- **Revizyon (2026-12-01, Faz 5, R32d, planın 1. kararı):** Kampanya sayfasında "AI kayıtları" bölümü. `GET /api/campaigns/{id}/llm-calls` kampanyanın kayıtlı model çağrılarını verir: adım, deneme, tür, sonuç, model (yedek modelle yanıtlandıysa ikisi), süre, ilk veri, token'lar, doğrulama hataları ve ham çıktı. Bölüm açılınca yüklenir. Doğrulama hataları Türkçe alan metinleriyle, ham çıktı yalnızca metin olarak gösterilir (R30b). Alternatif (seçilmedi): yalnızca "N denemede üretildi" satırı; onarımda neyin düzeltildiği görünmezdi. Testler: `TestTheCampaignListsItsLLMCalls`, `llm-calls.spec`.
- **Durum:** Kabul (2026-12-01; Faz 5 planının 5. kararı; aynı gün revize edildi).

---

## D26 — Dayanıklılık testleri: çökme ve kesinti

- **Bağlam:** R35, R45, R14c, R16c, R17f–g. Faz 4'te testlerdeki her "çökme" ya SQL'le kuruluyordu ya da düzgün kapanıştı; hiçbir test bir süreci öldürmüyor ya da bağlantı kesmiyordu. architecture §10 "test adları S kimliğini taşır" diyordu, ama hiçbiri taşımıyordu.
- **Karar ve alternatifler:**

| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| Kesinti | testkit'te kesilebilir TCP proxy: `Cut` dinleyiciyi ve açık bağlantıları kapatır (yeni bağlantı reddedilir), `Restore` aynı adreste yeniden açar. `FullOptions.Proxied` api'nin veritabanını, her worker'ın veritabanını ve sağlayıcı bağlantısını ayrı proxy'lerden geçirir | Postgres'i ya da mock'u durdurmak | Test veritabanı paylaşılır; proxy kesintiyi tek bir sürece ve tek bir teste sınırlar |
| Çökme | `Worker.Crash`: proxy'ler kalıcı olarak kapanır, ardından bağlam iptal edilir; kiralar bırakılmaz. O andan sonra worker'ın hiçbir yazımı ya da isteği yerine ulaşmaz (kill -9'un sınırlardaki etkisi). Yeni worker `StartWorker` ile başlar; api `RestartAPI` ile yeniden başlar | Worker'ı alt süreç olarak çalıştırıp öldürmek | Alt süreç test veritabanına ve süreç içi mock'a bağlanamaz; gerçek kill -9 `make chaos`'ta (compose) gösterilir |
| Süreler | Kira 4 sn, sağlayıcı zaman aşımı 1 sn, backoff tabanı 100 ms; oranlar compose'unkiyle aynı. Saat kararları DB saatinde, testler saati ileri alabilir | Gerçek 30 sn'lik kira | `make test` 5 dk sınırında kalır |
| S kimlikleri | Test fonksiyonunun yorumunun ilk etiketi (`// S13, R16c: …`, aralıklar dahil); `TestEveryScenarioHasATest` §10'daki her kimliği arar | Test adında S kimliği | Ad senaryoyu sözle anlatır (R45); etiket kimliği taşır |
| DB kesintisinde API | Kurulamayan ya da sorgu sırasında kopan bağlantı 503 `UNAVAILABLE` olur; önceden kopan bağlantı 500 dönüyordu | — | R35e |

- **Kanıt:** `TestWorkerDiesBeforeTheRequest` (S12, S22), `TestWorkerDiesBeforeTheResponse` (S13), `TestWorkerDiesBeforeWritingTheResult` (S14, R38b), `TestCrashAndRestartInTheMiddleOfALargeSend` (R35c, 3.000'i aşkın mesaj), `TestProviderOutageIsRetried` (R35d, R17f, S26), `TestWorkerSurvivesADatabaseOutage` ve `TestDatabaseOutageIsUnavailableNotInternal` (R35e, S31), `TestABackingOffMessageDoesNotBlockTheOthers` (R17g), `TestProviderSilentLongerThanTheLease` (S18), `TestDecisionsFollowTheDatabaseClock` (S34), `TestAPIRestartDuringASend` (S10, S32, S35), `TestConcurrentApprovalsApproveOnce` (S4), `TestSendFromAStaleTabIsRefused` (S5), `TestQueuingTwiceAddsNothing` (S3), `TestRestartedProviderKeepsItsKeys` (S29).
- **Bedel:** Süreç içi çökme gerçek bir süreç ölümü değildir; ölen worker'ın goroutine'leri kira bitene kadar kapalı proxy'ye yazmayı dener ve başaramaz. `make test` yaklaşık 30 sn uzar.
- **İlgili:** R14c, R16c, R17f, R17g, R35, R45; D1, D3, D4, D9, D25.
- **Revizyon (2026-12-01, Faz 5, M4, CI bulgusu): provider-down adımında enjekte hatalar kapalı.**
  - **Bulgu:** CI'da (e1df6e0) adım bir kez kırmızı oldu: bir SMS mesajı `failed` oldu, kampanya `completed_with_failures` bitti; kayıp ve çift 0.
  - **Ölçüm (yerel, aynı adım):** Worker kesintiyi 34,06 sn gördü. SMS'te 2.079 mesaj bir, 490 mesaj iki denemesini kesintiye harcadı; e-postada 2.760 ve 149. Üç ve daha fazla deneme kaybeden mesaj yok. Sağlayıcıya ulaşan isteklerin %7,4–8,7'si varsayılan enjekte hataydı (503 ve 429).
  - **Neden:** İki denemesi kesintiye giden bir mesaj, kalan dört denemesinde art arda dört enjekte hata alırsa 6. denemede tükenir. Ölçülen sayılarla bu, koşu başına yaklaşık 0,04 mesaj eder (koşuların yaklaşık %4'ü kırmızı). Davranış D4'ün kendisi; kesintiden gelen bir hata değil.
  - **Karar (kullanıcı):** Adım, rate adımı gibi enjekte hataları kapatır; tek arıza kesintidir ve "completed" kontrolü kesin kalır. Backoff ±%20 sapmayla 2, 4, 8, 16 ve 32 sn olduğu için 6. deneme ilkinden en az 49,6 sn sonra gelir; 30 sn'lik kesinti tek başına bir mesajı tüketemez. Adım, kesintiye giden en fazla deneme sayısını da yazar. Denemelerin tükenmesini all-fail adımı sınar.
  - **Alternatif (seçilmedi):** Hatalar açık kalır; `completed_with_failures` yalnızca her başarısız mesaj 6 denemede tükendiyse ve denemelerinden en az biri enjekte hataysa kabul edilir. Daha gerçekçi, ama kontrol karmaşıklaşır ve "tamamlanır" iddiası zayıflar.
- **Durum:** Kabul (2026-12-01; Faz 5 planının 6. ve 9. kararları; aynı gün M4'te revize edildi).

## D27 — Tarayıcıda uçtan uca test (R57)

- **Bağlam:** R57 bonusu: örnek brief'ten `completed`'a, tarayıcıda tek senaryo. Kullanıcı: tek senaryo, CI'da rastgele kırmızıya düşmesin, ekran görüntüleri sahte modelle alındığı README'de yazsın.
- **Karar ve alternatifler:**

| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| Araç | Playwright 1.65.1, Chromium; resmi `mcr.microsoft.com/playwright:v1.65.1-noble` imajı index digest'iyle sabit (amd64 + arm64). `web/e2e/` kendi `package.json` ve kilidini taşır; `make web-lock` ikisini de üretir | Cypress; Vitest'in tarayıcı modu | Playwright imajı tarayıcılarıyla gelir, host'ta kurulum gerekmez; Cypress'in imajı daha büyük, tarayıcı modu tam bir sayfa akışı için değil |
| Uygulamaya erişim | Test konteyneri web konteynerinin ağ ad alanını paylaşır ve `http://127.0.0.1:8080`'i açar; istek kapısı değişmez | Host'taki yayınlanan port; compose'a test servisi | Mac'te konteynerden host portuna erişim platforma bağlı; compose'a test servisi koymak yığını büyütür |
| Senaryo | Yeni kampanya, kitle (192/215), akan içerik (en az 5 farklı taslak), onay, gönder; gönderim sürerken api yeniden başlatılır, dashboard kendiliğinden yeniden bağlanır ve toplam satırı tutar (R20c, R20d); sonda `Tamamlandı` ve 407 gönderildi; ardından send-check | Bağlantıyı tarayıcının çevrimdışı moduyla kesmek | Çevrimdışı mod açık bir SSE akışını kesmedi (ilk koşuda ölçüldü); R20d'nin örneği zaten "backend yeniden başlatma". Test yeniden başlatmayı ortak sonuç dizinine bir işaret dosyası bırakarak ister; `scripts/e2e.sh` api'yi bir kez durdurur, o anki kampanya durumunu yazar ve api sağlıklı olunca yanıtlar. Test, durumun `sending` olduğunu doğrular (yeniden başlatma gönderimin ortasına denk geldi). Akan taslakları sayfanın içindeki bir MutationObserver sayar; sayım testin hızına bağlı değildir |
| Zamanlama | Bütün beklemeler geniş sınırlı (test 240 sn, beklenti 30 sn, yeniden bağlanma 15 sn, bitiş 180 sn); ölçülen süreler çıktıya yazılır; tekrar deneme yok | Sıkı sınırlar (R20d'nin 5 sn'si) | CI makinesi yerelden yaklaşık 3 kat yavaş; testin rastgele kırmızı olmaması istendi. 5 sn sınırını Vitest'teki sahte saatli test sınar |
| Kullanıcı | Konteyner host kullanıcısıyla koşar (`--user uid:gid`); imajın kendi kullanıcısı `pwuser` | root | Sonuçlar ve ekran görüntüleri host kullanıcısına ait olur |
| Ekran görüntüleri | `make screenshots` aynı akışı koşar ve `docs/img/`'e 1280 ve 390 px görüntü yazar. Yığın sahte modelle çalışmıyorsa (`/api/meta`'da sağlayıcı `mock` değilse) betik baştan durur | Elle alınan görüntüler | Arayüz değiştikçe aynı komutla yenilenir. Görüntüler ve kesin sayılar sahte modelindir; README bunu söyler. Key'le gerçek model ücretli çağrı yapardı |
| Tip kontrolü | Test kodu imaj derlenirken `tsc --noEmit` ile denetlenir; ESLint web'in lint'inde | Denetimsiz | Playwright yalnızca tipleri siler |
| CI | Ayrı `e2e` işi (`make up`, `make e2e`); başarısızlıkta trace artifact olarak 7 gün saklanır. `make verify`'ın 5. adımı | Yalnızca yerelde | Akış her push'ta tarayıcıda sınanır |

- **Kanıt:** Yerelde art arda koşular geçti (her biri 15–25 sn; içerik akışında 14 farklı taslak; yeniden başlatma her seferinde gönderim sürerken oldu; send-check temiz, tepe 91/91). CI'daki göreli sonuç dizini mutlak yola çevrilir; yoksa Docker onu bir named volume sayıyordu (M5 incelemesi).
- **Açık kalanlar (M5 incelemesi, kullanıcı seçmedi):** test konteynerinin `--ipc=host` yerine `--shm-size` ve yetki düşürmeyle koşması; başarılı koşuda geçici dizinin silinmesi ve Ctrl-C'de arka plandaki konteynerin durdurulması.
- **Bedel:** Playwright imajı yaklaşık 2 GB; CI'da işe birkaç dakika ekler. Senaryo bilinçli olarak tektir; hata yolları birim ve bileşen testlerinde kalır.
- **İlgili:** R7b, R20c, R20d, R44, R57; D21, D24.
- **Durum:** Kabul (2026-12-01; Faz 5 planının 7. kararı).

## D28 — Zamanlanmış gönderim (bonus)

- **Bağlam:** Kullanıcının seçtiği tek bonus: pazarlamacı onaylı bir kampanyayı hemen göndermek yerine ileri bir tarih ve saate planlar, saat gelene kadar iptal edebilir. Beklentiler: kitle gönderim başladığı anda belirlenir (örnek brief'teki "son 30 gün" arada alışveriş yapana hatırlatma göndermemeli); plan veritabanında durur ve sistem kapalıyken saat geçerse açılınca başlar, gecikme ekranda görünür; iki worker'la yalnızca bir kez başlar, iptal ile başlama aynı ana denk gelirse yalnızca biri olur; hız sınırı, çift gönderim yasağı ve gönderim anındaki izin kontrolü aynen geçerlidir; planlanmış kampanya düzenlenemez; geçmiş saat seçilemez; saatler İstanbul saatiyle gösterilir.
- **Karar ve alternatifler:**

| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| Model | Yeni durum `scheduled` ve `campaigns`'te `send_at`, `schedule_estimate`, `schedule_failure` (00008). Geçişler durum tablosunda: `approved → scheduled` (planla), `scheduled → approved` (iptal ya da başlarken kitle boş), `scheduled → sending` (worker) | Ayrı bir `schedules` tablosu; harici zamanlayıcı (cron, kuyruk) | Plan kampanyanın bir hâlidir: durum makinesi ve CAS onu da korur (D8); ayrı tablo ya da zamanlayıcı ikinci bir doğruluk kaynağı olurdu |
| Kitle | Planlarken o anki ulaşılabilir kitle yalnızca tahmin olarak saklanır ve gösterilir; başlarken Gönder'in aynısı yapılır: o anın kitlesi dondurulur (`as_of` = başlama anı) | Planlarken dondurmak | "Son 30 günde satın alma yok" kuralı başlama anında ölçülmeli; arada satın alan ya da izni kalkan kişiye gitmez (Y5, R6c) |
| Başlatma | Worker her saniye, zamanı gelmiş planları tek tek ve her birini tek transaction'da başlatır: satır `SELECT … WHERE status = 'scheduled' AND send_at <= app_now() FOR UPDATE SKIP LOCKED` ile kilitlenir (geri çekilmedeki planlar atlanır; D31), kitle `as_of` = başlama anıyla dondurulur, ardından durum CAS'ı (`sending` ya da kitle boşsa `approved`) aynı transaction'da yazılır. Bir planın hatası diğerlerini bekletmez; hata kampanya kimliğiyle loglanır | api'de zamanlayıcı | api'ler yatayda çoğalabilir, istek dışında iş yapmaz; worker zaten finalizer'ı aynı döngüde koşar. Satır kilidi ve durum koşulu sayesinde iki worker ve iptal arasında yalnızca biri geçer |
| Gecikme | `send_at` başladıktan sonra da durur; gecikme `send_started_at − send_at`'tir ve dashboard gösterir | Ayrı "gecikti" alanı | İki zaman damgası yeter; sistem kapalıyken geçen plan açılınca başlar |
| Boş kitle | Başlama anında ulaşılabilir kimse yoksa gönderim başlamaz; kampanya `approved`'a döner ve `schedule_failure = audience_empty` | Boş gönderim | R4e: kimsesiz gönderim olmaz; aynı plan her saniye yeniden denenmez |
| Düzenleme | `scheduled`'da düzenleme, üretim, onay ve gönder 409 `CAMPAIGN_SCHEDULED`; önce plan iptal edilir | Planı otomatik iptal eden düzenleme | Plan, onaylanan içeriğe ve kitle kuralına dayanır; sessizce değişmemeli |
| Zaman | `send_at` RFC 3339, saat farkıyla; en az 1 dk, en fazla 30 gün ileride (DB saatine göre: `SEND_AT_IN_PAST`, `SEND_AT_TOO_FAR`). Arayüz İstanbul saatini gösterir ve alır (UTC+3; 2016'dan beri yaz saati yok) | Tarayıcının saat dilimi | Pazarlamacı nerede olursa olsun gönderim İstanbul saatine göre planlanır |
| Sürüm | Planlama ve iptal sürümü artırmaz; durumu CAS'la değiştirir. İptal, görülen planın anını da taşır (`DELETE` gövdesinde `send_at`; CAS'ta `send_at = $`): başka sekmede sonradan yapılan plan eski sekmeden iptal edilemez (`VERSION_CONFLICT`). An bu yüzden saniyeye kırpılarak saklanır | Sürümü artırmak (onayı ve `approved_version`'ı da kaydırırdı) | Onay bir sürümü kilitler; plan içeriği değiştirmez. Eski sekmenin isteği durum koşulunda, `If-Match`'te ya da anda reddedilir |
| Üretim | Üretim kirası varken planlama 409 `GENERATION_IN_PROGRESS`; arayüz planlamayı kapatır | Planlayıp üretimi beklemek | Üretimin sonucu onayı kaldırır; plan ona dayanamaz (Gönder'deki kuralın aynısı) |
| İz | Başlayamayan planın `send_at` ve `schedule_failure`'ı, düzenleme ve hemen gönderimde silinir | Kalması | Dashboard'da sahte gecikme ve eski bir "başlayamadı" notu görünmez |

- **Kanıt:** API testleri (`internal/api/schedule_test.go`): planlama, tahmin ve listedeki an; geçmiş ve uzak an; planlıyken düzenleme ve gönder reddi, iptalden sonra düzenleme; arada satın alanın başlarken kitleden çıkması; kapalıyken geçen planın gecikmeyle başlaması; sekiz eşzamanlı başlatmada tek başlama; iptal ile başlamanın yarışında tek kazanan (6 tur); kimse kalmayınca başlamama ve dondurulmuş liste kalmaması; başlayamayan planın izinin silinmesi; eski sekmeden iptalin yeni planı silmemesi; üretim sürerken planlamanın reddi; bozuk bir planın diğerini bekletmemesi; aynı isteğin tekrarı ve planlıyken bütün değişikliklerin `CAMPAIGN_SCHEDULED` alması. Worker testi (`TestWorkersStartAScheduledCampaignOnce`): iki worker, tek başlama, send-check temiz. Arayüz testleri (`schedule.spec.ts`): İstanbul saati, geçmiş saatin reddi, tahmin, iptal, düzenleme kilidi, başlayamama nedeni, dashboard'daki gecikme, listedeki durum ve an; iptalin anı ve aynı anahtarla tekrarı, çakışmada planın yeniden okunması, zamanı gelen planın sayfada gönderime geçmesi, formun en erken anının güncel kalması, üretim sürerken planlamanın kapalı olması, onay zamanının İstanbul saatiyle gösterimi.
- **Bedel:** Plan saniyelik çözünürlükle başlar (worker döngüsü 1 sn). Plan sırasında kampanya düzenlenemez. Tahmin planlandığı anın sayısıdır; gerçek kitle başlarken değişebilir.
- **İlgili:** R4e, R6c, R14a, R15, R16, Y5; D8, D13, D24.
- **Durum:** Kabul (2026-12-01; kullanıcının seçtiği bonus).

---

## D29 — Arayüz düzeni ve görsel sistem

- **Bağlam:** Faz 5'in sonunda arayüz işlevsel ama zayıftı: tek uzun sayfa, adım duygusu yok, bütün düğmeler aynı koyu gri, kitle ve gönderim sayıları madde listelerinde kayboluyor, gönderimden sonra gri düzenleyiciler dashboard'un üstünde kalıyor, dashboard on sütunlu bir tablo. Kullanıcı önce tıklanabilir bir taslak (mockup) gördü ve yönü onayladı.
- **Karar ve alternatifler:**

| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| Kapsam | Akış ve görsel sistem birlikte: adım çubuğu, iki sütunlu kampanya sayfası, kitle hunisi, yazarken önizleme, yeni dashboard, liste süzgeci, örnek brief'ler | Yalnızca cila (renk, düğme hiyerarşisi, dashboard'u üste almak) | Sorun görünüşten çok akıştı: pazarlamacı nerede olduğunu ve ne gideceğini görmüyordu. Kullanıcının seçimi |
| Adımlar | Brief → Kitle → İçerik → Onay → Gönderim; her adımın durumu (bitti, sıradaki, açık, kilitli) yalnızca kampanyadan türetilir, panele bağlantıdır | Sihirbaz (adım adım ayrı ekranlar) | Sihirbaz geri dönüp düzeltmeyi zorlaştırır; tek sayfa her şeyi gösterir, çubuk yeri söyler |
| Başlık | Kampanyanın adı yok; sayfa brief'in ilk cümlesiyle, en çok 80 kod noktası, kelimede kesilerek başlar (`campaignTitle`) | Ad alanı eklemek | Veri modeli ve API değişmez; ad ileride eklenebilir |
| Özet sütunu | Sağda yapışkan: gidecek kişi sayıları, toplam mesaj ve sunucunun hazır olma (readiness) engelleri; 960 px altında gizlenir, yerine adım çubuğunun altında tek satırlık "Sıradaki adım" çıkar (kişi sayıları hunide) | Özeti üstte tekrar etmek | Ne gideceği her an görünür; eylemler kendi adımında kalır |
| Önizleme | Düzenleyicinin yanında yazarken güncellenen SMS balonu ve e-posta kartı; değişkenler adlarıyla çip olarak (Ad, Soyad, Şehir). Gerçek alıcıyla render sunucunun önizlemesinde kalır | Değişkenleri örnek bir adla doldurmak | Örnek ad, uydurma bir alıcı gösterir; sayaçlar zaten en uzun değeri ölçer. Hepsi metin olarak basılır (R30b) |
| Gönderimden sonra | Dashboard sayfanın başına geçer; brief, kitle ve içerik katlanmış bir "Kurulum" bölümüne girer | Sırayı korumak | Gönderim başladıktan sonra düzenlenemeyen şeyler ekranın çoğunu kaplıyordu |
| Dashboard | Toplam gönderilen ve ilerleme, durum çubuğu (gönderildi, atlandı, tekrar, başarısız), kanal başına kart ve sınır çizgisiyle saniyelik istek grafiği, sorunlar çip olarak; ayrıntılı tablo katlanmış olarak kalır | Yalnızca tablo | Hız sınırı case'in kesin kuralı; grafik onu sınırla yan yana gösterir. Tablo R20c'nin toplam tutarlılığı ve testler için durur |
| Görsel sistem | `web/src/styles/base.css`: renk belirteçleri (açık ve koyu tema, `prefers-color-scheme`), anlamlı renkler (iyi, uyarı, hata) vurgu renginden ayrı, kanal renkleri; düğmeler varsayılan ikincil, adımın ana eylemi `primary`. Bileşenlerde sabit renk yok | Bir bileşen kütüphanesi (Vuetify, PrimeVue) | Bağımlılık ve imaj büyümez; mevcut testlerin `data-test` kancaları değişmez |
| Liste | Durum süzgeci sunucuda (`GET /api/campaigns?status=`); arama yok | İstemcide süzmek; brief içinde arama | İstemcide süzmek yalnızca yüklenen sayfayı süzer. Arama SQL'de Türkçe büyük/küçük harf katlama gerektirir (`ILIKE` İ/ı'yı yanlış katlar); kapsam dışı bırakıldı |

| Yazı tipi | Inter, `latin-ext` alt kümesiyle paket olarak (`@fontsource/inter`) ve yığının başında | Sistem yazı tipi | Sistem yazı tipinde ş, ğ, ı, İ yoksa bu harfler başka bir yazı tipinden çizilip kalın ve kayık görünüyordu (Linux'ta, README ekran görüntülerinde görüldü). Dosyalar derlemeye girer; çalışırken dışarıya istek yok |
| Sıradaki adım | Özet sütunu adımları bir yapılacaklar listesi olarak gösterir ve tek bir "Sıradaki adım" bağlantısı verir (Kitleyi çıkar, İçeriği üret, Onayla: önce N uyarıyı kabul edin, Gönderin ya da planlayın). Model çalışırken "bekleyin" der | Sunucunun engel metinlerini olduğu gibi göstermek | İlk kez gelen biri ne yapacağını tek yerden görür; engel metinleri onay paneli için yazılmıştı |
| Dil | Kullanıcıya teknik terim gösterilmez: "UCS-2, 2 parça" yerine "Türkçe harf içerdiği için operatörde 2 parça olarak gider"; `{{first_name}}` yazmak yerine "+ Ad" düğmesi; "Mock LLM" yerine "Deneme modeli"; modelin açıklaması "Modelin açıklaması:" diye ayrılır | Terimleri bırakmak | Pazarlamacı için yazıldı; teknik ayrıntı "Model kayıtları" panelinde kalır |
| Bekleme ve hata | Model beklenirken dönen simge ve süre; içerik akarken taslak, düzenleyiciyle aynı SMS balonu ve e-posta kartında yazılır (sonuç gelince yerleşim kaymaz); "yorumlanamadı" hatası brief'i açan bir düğme verir; içerik hatasında elle yazma yolu söylenir; onay engelleri hata kırmızısıyla değil yapılacaklar listesi olarak | Yalnızca hata kutusu | Kullanıcı ne olduğunu ve ne yapacağını görür |
| Plan | Planlanmış kampanyanın üst şeridi gönderim saatini ve "Planı iptal et" düğmesini taşır; adım çubuğu da saati gösterir | Saati yalnızca onay panelinde göstermek | Kilit, nedeni ve çıkış yolu aynı yerde |
| Liste | Satırlar sütunlara hizalı (başlık, durum, kanal, zaman); başlığın altında brief'in kalanı (aynı başlıklı kampanyalar ayırt edilir); zaman oluşturulma anı, kısa biçimde ("Bugün 14:08"), sıralamayla aynı; süzgeç değişince yalnızca son isteğin yanıtı yazılır | Güncelleme anı | Sıra oluşturulma anına göre; güncelleme anı listeyi karışık gösteriyordu |

- **Revizyon (2026-12-01, ikinci geçiş):** Ana akış tarayıcıda baştan sona ve hata senaryolarıyla (`[mock:uninterpretable]`, `rate_limited`, `stream_error`, `slow_stream`, `wrong_discount`) dolaşıldı. Yukarıdaki son altı satır bu geçişin kararlarıdır. code-reviewer'ın D29 bulgularından kullanıcının seçtikleri de düzeltildi: süzgeç yarışı, işaret kutularında klavye odağı, hedefi olmayan adım bağlantıları, kanal kartında "Atlandı", sınırı aşan değerin grafikte kırpılmaması, ayrı test kancası, önizlemede sunucunun değişken deseni, "1." ile başlayan brief'in başlığı, liste rolleri ve okunmayan etiketler.
- **Kanıt:** `redesign.spec.ts` (başlık ve kod noktası vektörleri, adım çubuğu, özet ve sıradaki adım, huni, yazarken önizleme, liste süzgeci ve yarışı, liste satırı, plan şeridi, yorumlanamayan brief, örnek brief), `content-stream.spec.ts` (akan taslağın önizleme biçiminde gösterilmesi, SMS notunun sade Türkçesi, kişisel alan düğmesi), `send-flow.spec.ts` (kanal kartı, grafik noktaları, atlananlar, dashboard'un üstte ve kurulumun katlı olması), `font.spec.ts`, `TestListFiltersByStatus` (süzgeç ve imleç birlikte); tarayıcıda 1280 ve 375 px, açık ve koyu tema; `make e2e` yeni arayüzde geçti; README ekran görüntüleri yeniden alındı.
- **Bedel:** Hız grafiği yalnızca sayfa açıkken gelen anlık görüntülerden çizilir; yenileyince baştan başlar. Özet sütunu dar ekranda gösterilmez. Arama yok.
- **İlgili:** R4a, R8d, R10f, R20, R30b, R39; D7, D28.
- **Durum:** Kabul (2026-12-01; kullanıcı taslağı onayladı; aynı gün revize edildi).

---

## D30 — Metin setleri: kullanıcının diline göre içerik ve A/B varyantları (bonus, R54, R53)

- **Bağlam:** Case'in bonuslarından "Kullanıcının diline göre içerik". Seed'de kullanıcıların yaklaşık %10'unun dili İngilizce (`users.language`; örnek brief'in 291 kişilik kitlesinde 29 kişi). Bugüne kadar herkese tek bir Türkçe metin gidiyordu. Kullanıcı A/B varyantlarını da istedi; ikisi aynı altyapıyı ister: bir kampanyada birden fazla metin seti. Bu karar o altyapıyı ve dili kapsar; A/B ayrı bir taş olarak bunun üstüne gelir.
- **Karar ve alternatifler:**

| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| Seçenek | `campaigns.content_languages` (`{tr}` ya da `{tr,en}`; Türkçe her zaman var). Oluştururken ya da PATCH ile; değişiklik düzenlemedir, onayı kaldırır (D8) | Dil başına ayrı kampanya | Tek kampanya, tek onay, tek dashboard; kitle aynı kalır |
| Veri | `content_versions.variants jsonb`: Türkçe dışındaki setler (`{"en": {sms_text, email_subject, email_body}}`); Türkçe set eski sütunlarda. `messages.variant`: mesajın aldığı set. Migration 00009 | Ayrı `content_texts` tablosu | Sürüm satırı bütün setleri birlikte dondurur: onaylanan sürüm onaylanan bütün metinlerdir; eski kampanyalar ve tek setli akış hiç değişmez |
| Kime hangi set | Genişletmede SQL'de: dili `en` olan alıcı, kampanya İngilizce yazılıyor ve onaylı sürümde `en` seti varsa `en`, yoksa `tr` (`dispatch.Enqueue`); önizleme aynı kuralı Go'da uygular (`campaign.variantFor`). Seçim `messages.variant`'a yazılır, `Prepare` o seti render eder | Gönderim anında seçmek | Seçim mesajla birlikte sabitlenir: yeniden deneme aynı metni gönderir, `rendered` ilk denemede donar, D3'ün `payload_mismatch` güvencesi değişmez |
| Dil | Geri dönüş metinleri dile göre ("Valued customer", "your city"); e-postanın sistem satırları (kampanya bağlantısı, abonelikten çıkma) alıcının dilinde, bağlantılar aynı. En kötü durum ölçümü setin diliyle (`content.Env.Lang`) | Türkçe geri dönüş ve sistem satırı | İngilizce bir e-postanın Türkçe "Değerli Müşterimiz" ya da Türkçe abonelik satırıyla gitmesi yarım iş olurdu |
| LLM | Prompt `content.v2` (v1 değişmedi): zarfta `sets`; şema istek başına üretilir ve düzdür: Türkçe alanlar eski adlarıyla, diğerleri önekli (`en__sms_text`), böylece akış (D23) değişmeden her alanı izler. Bütün setler tek çağrıda yazılır; her set kendi diliyle ayrı doğrulanır, eksik ya da fazla set şema hatasıdır ve onarıma gider (R25) | Dil başına ayrı çağrı | Tek çağrıda setler aynı teklifi taşır; maliyet ve süre tek üretim kadar. Bedel: bir setin hatası bütün cevabı onarıma gönderir |
| Doğrulama ve onay | Her set aynı kurallardan geçer; hata yolu seti adlandırır (`/en/email_body`). Kampanyanın yazıldığı bir dilin seti yoksa onay engeli `CONTENT_SETS_INCOMPLETE`. Onay özeti bütün setlerin özetini içerir; yalnızca Türkçe yazılan kampanyanın özeti eskisiyle aynıdır (`content.DigestSet`) | Eksik seti Türkçeyle doldurmak | Sessiz yedek, İngilizce okuyucuya beklenmedik Türkçe metin demektir; kararı pazarlamacı verir |
| Uyarılar (R12) | Her set brief'le ayrı karşılaştırılır; İngilizce setin uyarı kimliği seti taşır (`PERCENT_NOT_IN_BRIEF:en/sms_text:…`) ve ayrıca kabul edilir. `30%` brief'teki `%30`'la aynı sayılır | Yalnızca Türkçeyi denetlemek | Uydurma oran İngilizce metinde de yakalanır |
| Arayüz | Brief kartında ve yeni kampanya formunda "İngilizce konuşanlara İngilizce metin gönder". İçerik adımında set sekmeleri (Türkçe, İngilizce); akış sırasında sekme yazılan seti izler; kayıt bütün setleri tek PUT'la gönderir; eksik set sekmede "eksik" ve özet sütununda yapılacak olarak görünür; önizleme alıcının hangi seti aldığını söyler | Ayrı sayfa | Aynı düzenleyici, sayaçlar ve önizleme her sette çalışır |

- **A/B varyantları (R53, ikinci taş):**

| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| Kapsam | `campaigns.ab_test` (migration 00010) her dilde ikinci bir set ister: `tr_b`, `en_b`; en fazla dört set (kullanıcı kararı: her dilde A/B) | A/B yalnızca Türkçede | İngilizce alıcılar da test edilir; kollar küçük kalır, sayılar dashboard'da görünür |
| Bölme | Kişi başına `md5("<kampanya id>:<kullanıcı id>")`'nin ilk baytı tek ise B (`dispatch.Enqueue` SQL'de, `campaign.abBucket` önizlemede, aynı hesap). Seçim `messages.variant`'a yazılır | Kanal başına tam yarı yarıya bölme (`row_number`) | Kişi iki kanalda da aynı kolu alır ve yeniden genişletme aynı sonucu verir; test kirlenmez. Bedel: bölme rastgeledir, küçük kitlede kollar %50'den birkaç puan sapabilir (bölme yaklaşık yarı yarıyadır; R53 buna göre revize edildi); dashboard payı gösterir |
| İçerik | Model B'yi aynı teklifle, başka bir açıdan yazar (prompt `content.v2`'nin kuralı); B de aynı doğrulayıcılardan ve doğruluk uyarılarından geçer | B'yi pazarlamacının yazması | İki metin de üretilir, ikisi de düzenlenebilir |
| Ölçüm | Canlı durumda set başına sayaçlar (`variants`); dashboard'da "Metin setleri" kartı, her kolun kendi dilindeki payıyla. Kazanan seçilmez | Açılma ve tıklamaya göre kazanan | Sahte sağlayıcı açılma ya da tıklama üretmiyor; uydurma bir kazanan yanıltıcı olurdu. Kartta ve README'de açıkça yazılı |

- **Bedel:**
  - Tarih ve son gün kontrolleri Türkçe ifadelere dayanır (D22); İngilizce sette çalışmaz. Oran, tutar, bağlantı, kupon ve modelin yazdığı abonelik satırı ("unsubscribe", "opt out") kontrolleri çalışır.
  - Alıcının dili genişletme anında okunur; gönder ile genişletme arasındaki saniyelerde dil değişirse yeni dil geçerlidir.
  - Seed'deki adlar Türkçe; İngilizce alıcılar da Türkçe adlarla gelir.
- **Kanıt:**
  - `content/sets_test.go`: set anahtarları; İngilizce geri dönüş ve sistem satırları; set doğrulaması ve hata yolu; eksik ya da fazla set; tek setli özetin eskisiyle aynı olması; set başına uyarılar.
  - `api/languages_test.go`: seçenek; İngilizce setin denetimi ve onay engeli; alıcının diliyle önizleme; modelin iki seti yazıp akıtması.
  - `worker/languages_test.go`: tam yığında gönderim; her mesajın setinin alıcının diline uyması; İngilizce e-postaların İngilizce sistem satırı; send-check temiz. A/B: her mesajın setinin bağımsız hesaplanan kola uyması, kimsenin iki set almaması, iki kolun da mesaj alması, canlı sayaçların DB'yle eşitliği, B metninin yalnızca B koluna gitmesi.
  - `TestGoldenContentRequest` (v2), `TestPublishedPromptsDoNotChange`.
  - Arayüz: `languages.spec.ts`.
- **İnceleme düzeltmeleri (2026-12-01, kullanıcının seçtikleri):**
  - Dil seçeneği, kaydedilmemiş düzenleme varken ve model çalışırken kapalı.
  - Elle yazma düzenleyicisi setler değişince yeniden kurulur.
  - Alan hatası setin adını söyler ("İngilizce: …").
  - Model her dilin en uzun geri dönüş metnini bilir.
  - Önizleme her setin en kötü durumunu verir (`worst_cases`).
  - Veritabanı yalnızca `{tr}` ve `{tr,en}` dil listelerini ve üç metni tam setleri kabul eder.
  - Seti eksik bir mesaj başka dilde gitmez, açıkça başarısız olur (`render_limit`).
  - Gönderim testi İngilizce mesajların metnini de doğrular.
  - İki setli istek için ayrı test.
- **A/B inceleme düzeltmeleri (2026-12-01, kullanıcının seçtikleri):**
  - Kullanıcı kararı: md5 bölmesi kalır, R53'ün "≤ %2" ölçütü D30'a göre revize edildi (requirements.md).
  - Önizlemenin kolu SQL'deki hesapla karşılaştırılarak sınanır (`TestPreviewTellsTheABArm`).
  - Hash girdisi açıkça `$1::uuid::text`.
  - Dashboard'daki pay dil içindedir; A/B notu yalnızca B kolu varken görünür.
  - Önizleme setleri sekmelerdeki adlarıyla gösterir ("Türkçe A").
  - Testler sıkılaştırıldı: dört kol, set toplamı = genel toplam, tek setli kampanyada `variants` yok, A/B'nin düzenleme sayılması, kullanılmayan B setinin reddi, arayüzde seçeneğin kapalı durumları ve gönder notu.
- **İlgili:** R53, R54, R10, R12, R13, R25; D3, D5, D8, D22, D23.
- **Durum:** Kabul (2026-12-01; kullanıcının seçtiği bonus).

---

## D31 — Akış denetimi: takılma, veri kaybı ve canlı durum

**Bağlam:** Faz 5'in sonunda kullanıcı akışın "patlayabileceği" yerleri sordu. Dört salt okunur denetim (arayüz, canlı durum ve API, gönderim hattı ve worker, LLM ve içerik) bulgu çıkardı; kullanıcı dört gruptan üçünü seçti: takılma ve çökme, kullanıcı veri kaybı, canlı durum ve kapanış. Dördüncü grup (sınırlar, İngilizce, metinler) seçilmedi. Her düzeltme önce kırmızı bir testle yapıldı.

**Takılma ve çökme (D1, D2, D5, D24, D28):**

| Bulgu | Karar | Alternatif | Test |
|---|---|---|---|
| Worker döngüsündeki bir panik süreci düşürüyordu | Her döngü turu `recover` ile korunur. Bir kampanyanın genişletmesindeki ya da planlı başlangıcındaki panik o kampanyanın hatasıdır (`campaign.PanicError`): kampanya geri çekilir, arkasındakiler aynı turda işlenir. Kanal turundaki panik, turun elinde kalan mesajları hemen bırakır; gönderim ve sonuçlandırma goroutine'lerindeki panik süreci düşürmez, mesaj kirasıyla kalır | Panikte süreci bitirip compose'un yeniden başlatmasına bırakmak: genişletme ve finalizer da dururdu | `TestALoopSurvivesAPanic`, `TestAPanickingExpansionHoldsBackOnlyItsCampaign`, `TestAPanickingPlanHoldsBackOnlyItself`, `TestAPanickingRoundGivesItsBatchBack` |
| Genişletilemeyen ya da başlatılamayan bir kampanya her turda yeniden deneniyor, arkasındakileri bekletiyordu | Kampanya başına üstel geri çekilme (1 sn'den 5 dk'ya, `campaign.Backoff`); bekleyenler sorgudan çıkarılır. `startScheduled` `FOR UPDATE SKIP LOCKED` kullanır | Bozuk kampanyayı kalıcı olarak işaretlemek: geçici bir DB hatası kampanyayı kalıcı olarak durdururdu | `TestFailingPlansDoNotStarveTheOthers` |
| Hazırlık ya da slot ayırma hata verince kanal döngüsü hiç beklemeden tekrar deniyordu; takılan bir sorgu kanalı kilitliyordu | Prepare, Reserve ve her sonuç yazımı denemesi `DBTimeout` (10 sn) içinde koşar; başarısız tur partiyi bırakır ve kanal bir sonraki yoklamayı bekler | Süre sınırı olmadan yalnızca geri çekilme: takılan bağlantı yine kanalı kilitlerdi | `TestAFailingReservationDoesNotSpin`, `TestAHangingReservationIsGivenUp` |
| Tek bir mesajın render hatası bütün partiyi düşürüyordu | Render, kodlama ya da gövde hatası yalnızca o mesajı `failed(render_limit)` yapar | — | `hardening_test.go` |
| Kayıt defterinde olmayan alan, alanın sahip olmadığı operatör ya da boş değerli koşul derleyicide panik veriyor ya da daha geniş bir kitle seçiyordu | Böyle bir koşul `FALSE` derlenir: bayat kural kimseyi seçmez (gönder `AUDIENCE_EMPTY` alır) | Hata döndürmek: sayım ucunda 500 olurdu; kural doğrulayıcıdan zaten geçmiş olmalı | `TestAStaleRuleSelectsNobody` |

**Kullanıcı veri kaybı ve yanlış kampanya (D13, D29):**

- Başka bir kampanya açılınca bir öncekinin bilgisi yüklenene kadar ekranda kalmaz; eski kampanyada eylem yapılamaz.
- Kaydedilmemiş metin düzenlemesi varken "İçeriği yeniden üret" kapalıdır; sayfadan çıkarken (uygulama içi ya da sekmeyi kapatma) onay sorulur.
- Onay, gönder ve planlamada 409 `VERSION_CONFLICT` "Tekrar dene" değil "Güncel hâlini yükle" sunar: aynı isteği eski sürümle tekrarlamak yine 409 alırdı.
- Bu sekme içerik yazarken gönder, planla ve kitle üretimi kapalıdır.
- Kitle oluşturulduktan sonra brief değişirse "bu kitle önceki brief'ten çıkarıldı" notu görünür. Alternatif (seçilmedi): brief değişince kitleyi silmek; pazarlamacının düzelttiği değerler kaybolurdu.
- Kitle üretiminin hatası kampanyadan ayrılıp dönünce de görünür.
- Sayfa bir sonraki kampanya için yeniden kullanılır: yazılmakta olan brief taslağı ve kayıt hatası kampanya değişince silinir, A'nın taslağı B'ye kaydedilemez. Brief kaydındaki çakışma da "Güncel hâlini yükle" sunar; 409 gösterilirken gönder düğmesi kapalıdır.
- Testler: `audit.spec.ts`.

**Canlı durum ve kapanış (D7, D13, D23):**

| Bulgu | Karar | Alternatif | Test |
|---|---|---|---|
| Veritabanına ulaşılamayınca dashboard donmuş sayılarla "Canlı" diyordu | Hub'ın bir okuması en fazla beş yoklama aralığı (2,5 sn) sürer; yanıt vermeyen veritabanı da okunamaz sayılır. Okuma hatasında hub son anlık görüntüyü bir kez `stale: true` ile yayınlar; ilk başarılı okuma işareti kaldırır. Arayüz "Sayılar şu an güncellenemiyor" der, hızları "—" gösterir ve grafiğe eklemez | Akışı kapatmak: istemci yeniden bağlanır ve aynı hatayı alır, son sayılar da kaybolur | `TestAnUnreadableDatabaseMarksTheSnapshotStale`, `send-flow.spec` |
| Kapanış kitle üretimini kesmiyordu: süren model çağrısı boşaltma süresini dolduruyordu | `POST /segment` akışlar gibi `httpx.StreamContext` kullanır: kapanışta model çağrısı iptal edilir, kira bırakılır, istemci 503 `UNAVAILABLE` alır ve yeniden deneyebilir | — | `TestShutdownEndsTheAudienceGeneration` |
| Yanıtı kaybolan bir onay ya da planlama tekrarlanınca saklı yanıt, o arada değişmiş kampanyanın eski hâlini ekrana basıyordu | Tekrar edilen yanıt `Idempotent-Replayed: true` başlığını taşır; gövde ilk yanıtın aynısıdır (D13). Arayüz bu başlıkta gövdeyi değil kampanyanın güncel hâlini okur | Planlama ve iptali kayıtlı yanıt yerine duruma göre idempotent yapmak: D13'ün "aynı anahtar, aynı yanıt" güvencesi bu iki uçta bozulurdu | `TestScheduleReplaysTheSameRequest`, `audit.spec` |
| Biten gönderimin dashboard'u akışı açık tutuyordu | Bitmiş (bayat olmayan) anlık görüntüden sonra EventSource kapanır; bitmiş gönderimde hızlar "—" gösterilir (son pencerenin hızı "şu an" değildir) | — | `send-flow.spec` |

**Bedel:**

- Geri çekilmedeki kampanya 5 dakikaya kadar bekleyebilir; geri çekilme bellekte ve süreç saatiyle tutulur (D9'un istisnası: yalnızca yeniden deneme temposudur, gönderim kararı değil), worker yeniden başlayınca sıfırlanır.
- Her seferinde panik veren bir kanal turu partisini bırakır ve bir sonraki yoklamada yeniden dener: kanal ilerlemez ve her yoklamada loglanır, ama hiçbir mesaj suçsuz yere `failed` olmaz. Tek bir mesajın gönderimindeki panik ise o mesajın kirasını bırakmaz; kira dolunca çökme sayılır ve beş çökmede mesaj sonuçlanır (S38), döngü olmaz.
- Panik değeri loglara yalnızca türüyle yazılır (çalışma zamanı hatasının kendi mesajı hariç; `logx.PanicValue`): serbest metin kişisel veri taşıyabilir. Yer, yığından okunur.
- Bayat işareti yalnızca hub'ın okuyamadığını söyler; api'nin kendisine ulaşılamıyorsa arayüz zaten "yeniden bağlanıyor" der.
- Dördüncü grubun bulguları (İngilizce binlik ayırıcı, içerik sorunlarının sınırı vb.) açık kaldı.

**Kod incelemesi (2026-12-01):** code-reviewer denetim değişikliklerinde kritik ve yüksek bulgu bulmadı; 7 orta, 10 düşük. Kullanıcı üç grubu seçti, her biri önce kırmızı testle düzeltildi: worker paniği (#1, #5, #8, #11, #17), arayüz (#2, #4, #12, #13, #16), kural operatörü ve canlı okumanın süresi (#3, #6). Seçilmeyenler (faz kaydına açık): #7'nin bu düzeltmelere düşmeyen eksik testleri (geri çekilmenin ikiye katlanması ve tavanı, Prepare ve Apply zaman sınırı, kodlama hatasının tek mesajı düşürmesi, onay ve plan panellerinde 409), #10 başarısız kampanyanın geri çekilme kaydı haritadan silinmiyor, #14 hardening testinde sabit bekleme ve gevşek sınır, #15 belirsiz mesajın bozuk saklı gövdesi sağlayıcıya sorulmadan `failed(render_limit)`. #8'in gönderim ve sonuçlandırma goroutine'leri için ayrı test yok (panik enjekte edecek bir kanca yok).

**Faz 5 kapanış incelemesi (2026-12-01):** Fazın 178 kod dosyasında kritik ve yüksek bulgu yok; 3 orta, 3 düşük yeni bulgu. Kullanıcı üç ortayı seçti, önce kırmızı testle düzeltildi (`audit.spec`):
- Planla ve iptal sürümü değiştirmediği için yanıtı kaybolan isteğin anahtarı, kampanya değiştikten sonra aynı an yeniden seçilince de kullanılıyordu; sunucu saklı yanıtı dönüyor, istek sessizce hiçbir şey yapmıyordu. Eylemin anahtarı artık kampanyanın son değişikliğini (`updated_at`) de içerir: kaybolan yanıtın tekrarı aynı anahtarla gider, değişmiş kampanyada yeni istek yeni anahtarla.
- İçerik kaydı 409 alınca düzenleyici "Güncel hâlini yükle" sunar; yazılan metin kalır, sonraki kayıt yeni sürümle gider.
- Gönder diyaloğu ya da plan formu açıkken içerik düzenlenirse "Gönderimi başlat" ve "Planla" kapanır.

Seçilmeyen düşükler (faz kaydına açık): api istek kapısı panik değerini serbest metin olarak logluyor (`gate.go`; worker'daki `logx.PanicValue` kuralına uymuyor); plan formunun en erken anı dakikaya kırpıldığı için sunucunun reddettiği bir an olabiliyor; DNS hatasında `ProxyTrust` her LLM isteğinde kilit altında 1 sn'lik arama yapıyor.

**Durum:** Kabul (2026-12-01).

**İlgili:** R14, R20, R33, R35, R39, D1, D2, D5, D7, D13, D24, D28, D29.

---

## D32 — Tekrar eden bulgulara kalıcı önlemler

**Bağlam:** Faz 6'da (2026-12-01) case boyunca code-reviewer ve requirements-auditor raporları tarandı: Faz 3–5 kayıtları, DECISIONS revizyonları ve oturum kaydındaki yaklaşık 270 bulgu satırı. Bazı bulgu türleri birden fazla kez çıktı. Kod incelemesi listesinin 7. maddesi (zayıflatılmış ya da eksik test) varken bile zamanlama testleri, zayıf doğrulamalar ve eksik testler 20'den fazla kez geldi; düzyazı kural tekrarı önlemedi. Kullanıcı, mekanik önlemleri olan üç grubu seçti.

**Karar:**

| Tür (kaç kez) | Önlem | Nerede |
|---|---|---|
| Sabit beklemeli testler: `time.Sleep`, gevşek ya da sıkı sınır (8+) | `time.Sleep` lint hatasıdır; sabit sürenin kendisi gerekiyorsa gerekçe zorunlu: `//nolint:forbidigo // <neden>`. Var olan 29 kullanım gerekçelendirildi (çoğu koşul beklemesinin aralığı) | `.golangci.yml` forbidigo ve nolintlint (`require-explanation`, `require-specific`) |
| Karar için Go saati (`time.Now`) (5) | `campaign`, `live`, `idem`, `segment` ve `content`'te `time.Now`, `time.Since` ve `time.Until` lint hatasıdır; kararlar `clock.app_now()` ile verilir (D9). İstisna gerekçeli `nolint` ister (`campaign.Backoff`: yeniden deneme temposu). `dispatch` kural dışındadır: Go tarafı tempo ve DB saatinden eşleme bilinçli (D2) | `.golangci.yml` |
| Serbest metin panik değeri loglarda (4) | Panik değeri yalnızca `logx.PanicValue` ile loglanır (türü ya da çalışma zamanı hatasının kendi mesajı). api'nin istek kapısı da buna geçti (Faz 5 kapanışının açık düşük bulgusu) | `TestPanicsAreLoggedByType` |
| İki ayrı Retry-After okuyucusu (5) | Retry-After ve Retry-After-Ms yalnızca `httpx.RetryAfter` ile okunur; LLM istemcisinin kendi okuyucusu kaldırıldı | `TestRetryAfterIsReadInOnePlace`, `httpx` testleri |
| 409'da işe yaramayan "Tekrar dene" (7) | `ErrorBanner` `VERSION_CONFLICT`'te "Tekrar dene" göstermez; ebeveyn dinliyorsa "Güncel hâlini yükle"yi kendisi gösterir. Kampanyayı değiştiren sayfalardaki her "Tekrar dene"li banner `@reload` da dinler | `guards.spec.ts` |
| Idempotency-Key'in yanlış yeniden kullanımı ya da yenilenmesi (6) | Anahtarlar yalnızca `src/api/keys.ts`'te yapılır: eylem başına anahtar, eylem dizesi aynı isteği tanımlar (kampanya, sürüm, son değişiklik, gövde). Yeni kampanya formu da buna geçti: aynı içerik aynı anahtar | ESLint `no-restricted-imports`, `guards.spec.ts` |
| Hiçbir şeyi doğrulamayan test (8+) | Her Vitest testi en az bir doğrulama yapar (`expect.hasAssertions`) | `src/__tests__/setup.ts` |
| Koddan sapan doküman ve tanımsız atıf (15+) | Dokümanlarda ve Go yorumlarında anılan her D, R, S ve Y kimliği tanımlı; her API rotası ve mock senaryosu `docs/api.md`'de | `TestEveryReferenceIsDefined`, `TestRoutesAndScenariosAreDocumented` |
| Kanıtsız "tamam" (6+) | requirements.md §8'de "tamam" olan her satır bir kanıt anar (test, spec, komut, CI koşusu ya da "elle"); dokümanlarda anılan her Go testi gerçekten vardır. İlk koşu kanıtsız iki satır buldu (R19, R43), düzeltildi | `TestStatusEvidenceExists` |

- **Alternatif (seçilmedi):** Yalnızca code-reviewer listesine madde eklemek. Ucuz, ama geçmiş düzyazı maddenin tekrarı önlemediğini gösterdi.
- **Seçilmeyenler (ileride):**
  - Her `go` ifadesinin recover'lı bir sarmalayıcıdan geçmesi ve `scc_app` rolüne `statement_timeout` (dayanıklılık altyapısı).
  - Kaydedilmemiş düzenlemede bütün mutasyon düğmelerinin kilidi.
  - Bayat istek yanıtı için ortak bir yardımcı.
  - Türkçe uzunluk kenarları: HTML `maxlength`, regex `\s`.
  - "Testsiz değişiklik" commit kuralı.
- **Bedel:**
  - Meşru sabit beklemeler ve Go saati kullanımları her seferinde gerekçe ister.
  - Doküman testleri anlamsal kaymayı (yanlış bir cümleyi) yakalamaz, yalnızca adları ve atıfları denetler.
  - Kanıt testi kanıtın iddiayı gerçekten sınadığını bilemez.
- **Faz 6 kapanış incelemesi (2026-12-01):** code-reviewer D32 değişikliklerinde kritik ve yüksek bulgu bulmadı; 4 orta, 9 düşük. Kullanıcının seçtikleri önce testle düzeltildi:
  - `request()` anahtar verilmezse kendisi yeni bir anahtar üretiyordu; "anahtarlar yalnızca keys.ts'te" kuralı bu yolu görmüyordu. Veri değiştiren istek artık anahtarsız gönderilmez; kampanya düzenleme, kitle üretimi, kural ve içerik kaydı da eylem anahtarı taşır.
  - Yeni kampanya formunun anahtar davranışının testleri eklendi: aynı içeriğe dönüşte aynı anahtar, başarıdan sonra yeni anahtar.
  - Açık kalan düşükler:
    - kanıt deseninin gevşekliği ve tanınmayan durum değerlerinin atlanması;
    - panik testinin yalnızca `"panic"` anahtarına bakması;
    - Retry-After deseninin küçük harfi ve `Values`'u görmemesi;
    - ErrorBanner'ın `@reload.once` dinleyicisini görmemesi;
    - banner etiket deseninin `>` içeren öznitelikte kesilmesi;
    - sağlayıcı testindeki 100 ms'lik sıra beklemesi;
  - Orta önemdeki iki bulgu önceden vardı ve açık kaldı: api'nin kesinti testindeki 50 denemeli toparlanma döngüsü ve kapının panik yolunun davranış testi.
  - `expect.hasAssertions` "en az bir doğrulama" ister: boş bir `findAll`, testte başka bir doğrulama varsa yine geçer.
  - **Temiz klon kontrolünde bulunan:** Oturum dökümü (34 MB) eklendikten sonra `TestAISessionsAreClean` `-race` altında 250 sn sürdü. Temiz klonda policy paketini 5 dakikalık sınırda düşürdü; aynı koşuda CPU'yu paylaşan iki zamanlama testi de süresini kaçırdı. scrub'a kural başına ucuz bir ön koşul eklendi (örüntünün her eşleşmesinin içerdiği bir alt dize; bulgular değişmez): tarama 22 sn. `TestEveryRuleHasAHint` yeni kuralın ön koşulsuz kalmasını engeller.
- **Revizyon (2026-12-02, kapanış incelemesinin açık bulgusu):** LLM istemcisi HTTP tarihi biçimindeki Retry-After'ı yerel saate göre okuyordu; sunucunun saati farklıysa bekleme kısalıyor ya da uzuyordu. Referans an artık tek yerde: `httpx.ResponseRef` (yanıtın `Date`'i, yoksa şimdi). LLM ve sağlayıcı istemcisi bunu kullanır. Testler: `TestRetryAfterForms` (sunucunun saati 1 dk geride: 30 sn beklenir), `TestResponseRef`.
- **Durum:** Kabul (2026-12-01; 2026-12-02'de revize edildi).
- **İlgili:** R17, R33, R36e, R40, R43, R45, R47, R49, D9, D13, D17, D20, D31.

---

## Review soruları (requirements.md Ek B)

1. **Neden Claude'a salt-okunur bir replikada SQL yazdırmadık?** (D5)
   - Salt-okunur SQL bile her sütunu okuyabilir; kişisel veriye erişim açılır.
   - İzin filtresi sorgudan çıkarılabilir; pahalı sorgular servis dışı bırakmaya yol açabilir.
   - Üretilen SQL'in anlamı doğrulanamaz ve kullanıcıya insan-okunur gösterilemez.
   - DSL ise beyaz liste, kanonikleştirme, açıklanabilirlik ve zorunlu izin filtresi sağlar.
2. **Gönderim "exactly-once" mı?** (D3) Ağ üzerinden kesin "bir kez" garanti edilemez.
   - Teslim at-least-once'tır; idempotent alıcıyla birlikte etkin olarak bir kez olur.
   - Belirsiz sonuçlar anahtar tekrarıyla çözülür; tekrarlar DB kısıtları ve korunan yazımlarla emilir.
3. **Hız sınırlayıcı worker'lar arasında nasıl paylaşılıyor; retry'lar dahil mi?** (D2) Kanal başına tek bir Postgres satırı tüm worker'ların slotlarını dağıtır. Retry'lar da slot alır. Slot zamanları ortak DB saatinden gelir; her worker bunları kendi saatine eşleyerek bekler (D2'nin 2026-12-01 revizyonu).
4. **1 milyon alıcıda ne olur?** (D1, D2, architecture.md §9)
   - Kitle partilerle oluşturulur.
   - 100/sn'de kanal başına yaklaşık 2,8 saat sürer.
   - Sayılar indeksli toplu sorgudan, büyüdükçe sayaç tablolarından gelir.
   - Hızlanmak için limitleyici anahtarı (sağlayıcı hesabı, kanal) olur ve rota sayısı artırılır.
5. **Key olmadan prompt'ların çalıştığını nereden biliyorsunuz?** (D6) Prompt kalitesini bilmiyoruz; bunu açıkça sınırlama olarak yazıyoruz.
   - Bildiklerimiz:
     - istek biçiminin geçerli olduğu (mock gerçek API'nin 400'lerini döndürür);
     - yanıtın doğru ayrıştırıldığı (wire uyumlu mock, SDK'nın kendi ayrıştırıcısı);
     - geçersiz çıktının yakalandığı (doğrulama katmanı).
   - Kalite için: key ile tek komutluk smoke test (R28f) ve golden brief değerlendirme seti (R59, bonus).
6. **İYS / "RET" ret metni 160 karakter sınırına nasıl sığar?** (D15, Y25)
   - Yapılandırılabilir SMS altbilgisi 160 sayımına dahildir.
   - Prompt'a verilen karakter bütçesi altbilgi kadar düşer.
   - Yasal süreç kapsam dışı.
7. **Claude ile insan ayrıştığında ne olur?** (D8, D13, R13g)
   - Son karar insanındır. İnsanın her düzenlemesi yeni bir sürüm olur ve aynı doğrulayıcılardan geçer.
   - Yumuşak uyarılar gerekçeyle kabul edilebilir.
   - Sert kurallar (160/80, izin, şema) hiçbir koşulda geçilemez.
8. **Gerçek sağlayıcı idempotency desteklemiyorsa tekillik nasıl korunur?** (D3, D4)
   - Retry'dan önce istemci referansıyla durum sorgulanır.
   - Bu da yoksa belirsiz sonuçlarda retry yapılmaz (at-most-once): mesaj `failed(outcome_unknown)` olur ve mutabakata bırakılır.
   - Bu, bir mesajı kaybetme riskini iki kez göndermeye tercih etmektir; izin ve itibar açısından doğru taraf budur.

---

## Bağımsız tasarım incelemesi (2026-11-29)

- **Nasıl yapıldı:** Bu sohbeti görmeyen bir ajan yalnızca `docs/requirements.md`, `DECISIONS.md` ve `docs/architecture.md`'yi okudu. Görevi, tasarımın karşılamadığı gereksinimleri ve en zayıf noktasını bulmaktı.
- **İzolasyon kontrolü:** Ajanın kayıtlarında yalnızca bu üç dosyaya `Read` var; başka dosya, kabuk komutu ya da web erişimi yok.
- **Sonuç:** 15 bulgunun hepsi geçerli bulundu ve düzeltildi. En ciddisi (B1), bir önceki revizyonda (K4) eklenen bir hataydı. Ajanın "uygulamaya bırakılabilir" dediği noktalar (R1, R3c, R19, R22, R23, R46–R51, bonuslar) kod fazına kaldı.

| ID | Bulgu | Ciddiyet | Düzeltme | Nerede |
|---|---|---|---|---|
| B1 | Bağlantı reddi ve DNS hatası deneme sayılmıyordu, her retry ise kiralama sayacını artırıyordu. Sağlayıcı 30 sn kapalıyken backoff 2 sn'de kalıyor, mesajlar yaklaşık 20 sn'de `failed` oluyordu (R35d, R17f). Temiz bırakmalar da sayaca ekleniyordu (S38). | Yüksek (en zayıf nokta) | `attempts` her sınıflandırılmış sonuçta artar. Kiralama sayacının yerini `crash_count` aldı: yalnızca kirası dolan mesaj yeniden kiralanınca artar, sınır 5. | D1, D4, D8; mimari §4–§6, §10 (S26, S38, K4, K7); R17f |
| B2 | Zaman kararları SQL'deydi; Go'daki sahte saat Postgres'in saatini ilerletemezdi. Kira, backoff ve kesinti testleri gerçek zamanda koşar, R43e–f risk altında kalırdı. | Orta-yüksek | Tek zaman kaynağı `app_now()` (`now()` + test ofseti); testler zamanı ileri sarar | D9; D1–D4; mimari §4, §10 (S34) |
| B3 | Yorumlanamayan brief için çıktı yoktu. Boş olmama kuralı ve onarım döngüsü modeli koşul uydurmaya itiyordu; mock "yorumlayamadım" diyemiyordu (R2d, R29e). | Orta-yüksek | `segment.v1`'e `status` ve `reason`; `uninterpretable` nihai sonuçtur, onarılmaz | D5, D6; mimari §3 |
| B4 | Slotlar ayırtıldıktan sonra mesaj başına DB işi yapılıyordu; havuz boyutu tanımsızdı. "En fazla 96" sınırı sıfır gecikme dalgalanması varsayıyordu (R15a, R15c). | Orta | İzin ve render slottan önce ve toplu; slot ile HTTP arasında DB işi yok. Hız 90/sn; sınırın formülü ve varsayımı açık. Havuz boyutu ve slot kaçırma metriği | D2, D15; mimari §2, §3, §6, §10 (S25) |
| B5 | Onay; kanal setini, brief'i ve güncel kitleye karşı render'ı kilitlemiyordu. S5'te ABA vardı: B düzenleyip yeniden onaylarsa A'nın eski "Gönder"i geçiyordu. S6 isteğe bağlı sürüm CAS'ına dayanıyordu (R4c, R4f, Y6). | Orta | Her değişiklik `campaigns.version`'ı artırır; onay ve gönder bu sürümle CAS yapar; kanal seti onaya yazılır | D8, D13; mimari §3, §4, §10 (S5, S6) |
| B6 | Süresi dolan rezervasyonun geç kabulü mock'ta korunmuyordu. Takılan ilk istek, retry anahtarı yeniden ayırttıktan sonra kabul yazabilir ve iki kabul oluşurdu (S30, R16c). | Orta | Kabul yazımı rezervasyon token'ıyla korunur; geç kabul atılır ve 409 döner | D3; mimari §2, §4, §10 (S30, K2) |
| B7 | Abonelikten çıkma token'ı rastgeleydi. Yeniden oluşturulan satır farklı bayt üretiyor, mock 422 dönüyor ve bu bizim hatamız alıcının reddiyle (`failed(rejected)`) karışıyordu (S39). | Düşük-orta | Token = HMAC(gizli anahtar, mesaj kimliği); aynı anahtara farklı içerik `failed(payload_mismatch)` olur ve metrikle izlenir | D3, D4, D12, D15; mimari §4, §10 (S21, S39) |
| B8 | Y4'teki render geri dönüş adımı (önce değişkenin geri dönüş metni) §6'da yoktu. Kitlenin en uzun değerleriyle render kontrolü onay koşullarında yazmıyordu. | Orta | Geri dönüş sırası §6'da; render kontrolü onay koşulunda | D8; mimari §3, §6 |
| B9 | Gönderimde kitle oluşturma 0 satır üretirse istek reddedilmiyor, kampanya mesajsız `completed` oluyordu (R4e). | Düşük | Transaction geri alınır ve 409 döner | D13; mimari §3 |
| B10 | Segment değerlerini düzenleme akışı (uç, `If-Match`) yoktu; brief sürümlenmiyor ve onaya bağlı değildi (R5b, R5c). | Düşük | `PUT /api/campaigns/{id}/segment` (`If-Match`); brief değişikliği kampanya sürümünü artırır | D8, D13; mimari §3 |
| B11 | `Idempotency-Key` D10'da tüm veri değiştiren isteklerde, D13'te yalnızca üç istekte zorunluydu. Belirsiz sonucun son durumu D4, S28 ve K2'de üç farklı biçimde yazılmıştı. | Düşük | Tek tanım (D10 ve D13); tek belirsiz sonuç kuralı (D4) | D4, D10, D12, D13; mimari §10 (S28, K2) |
| B12 | §5 mesaj diyagramında temiz bırakma (SIGTERM, S37) ve zehirli mesaj geçişleri yoktu (R34a). | Düşük | Geçişler diyagrama ve D8'e eklendi | D8; mimari §5 |
| B13 | S13, S14, S16, S18, S23 ve S31'de çift gönderimi yalnızca sağlayıcının idempotency'si önlüyordu. Bu sağlayıcı bizim yazdığımız ve sistemle aynı Postgres'i paylaşan mock; satırlar bunu söylemiyordu (K8). | Düşük | Satırlara "yalnızca idempotent sağlayıcıyla" notu; aynı durumdaki S39 da işaretlendi | D3; mimari §10 |
| B14 | Adım başına toplam LLM çağrısı için üst sınır yoktu; en kötü durumda 9 çağrı yapılabiliyordu (R26b). | Düşük | Adım başına en fazla 5 çağrı; retry ve onarım aynı bütçeden | D6, D15; mimari §3, §6 |
| B15 | CTA bağlantısı için alan yoktu; R12b'deki URL uyarısına ve SMS bütçesine etkisi tanımsızdı (Y16). | Düşük | `campaigns.cta_url`: isteğe bağlı, yalnızca `https`, yalnızca e-postada; R12b uyarısı üretmez | D15; mimari §4 |

**Düzeltme sırasında netleşenler:**

- **Çökme sayacı:** İlk düşünülen "gönderim başladı" işareti yerine kira dolumu sayılır. İşaret ya slot ile HTTP arasına DB işi sokuyor ya da render sırasında çöken mesajı kaçırıyordu (gerekçe D1).
- **Zaman kaynağı:** `app_now()`, `clock_timestamp()` yerine `now()` üzerine kurulur. `VOLATILE` bir fonksiyon indeks koşulunda kullanılamaz (D9).
- **Hız payı:** 90/sn'de "en fazla 91" yalnızca gecikme dalgalanması yokken geçerlidir; 100 ms dalgalanmada sınır tam 100'dür (D2).
