# Mimari — Smart Campaign Composer

**Belge durumu:** Kabul edildi (Faz 2, 2026-11-28; D0). 2026-11-29'da §10 (teslim garantileri) eklendi.

- Kararların gerekçesi ve alternatifleri: [DECISIONS.md](../DECISIONS.md) (D0–D15).
- Gereksinimler: [requirements.md](requirements.md) (R1–R61, Y1–Y25).

## 1. Özet

İki seçenek değerlendirildi:

- **A — Postgres merkezli:** Veri, kuyruk, hız sınırı durumu ve koordinasyon tek kalıcı depoda.
- **B — Postgres + Redis:** Kuyruk, hız sınırı ve canlı bildirim Redis'te.

Seçilen: **A** (D0). API ve worker aynı Go binary'sinden ayrı konteynerler olarak çalışır.

## 2. Bileşenler

| Bileşen | Sorumluluk |
|---|---|
| `web` (nginx + Vue SPA) | Arayüzü sunar; `/api` isteklerini aynı origin'den, SSE'yi tamponlamadan API'ye iletir. |
| `api` (Go, durumsuz) | Kampanya yaşam döngüsünü yönetir: brief, LLM orkestrasyonu, segment doğrulama/derleme, içerik doğrulama, sürümlü düzenleme, onay, kuyruğa alma, canlı durum. |
| `worker` (Go, aynı imaj, N replika) | Mesajı kiralar, izni yeniden kontrol eder, hız slotu alır, sağlayıcıyı çağırır, sonucu kira token'ıyla korunan bir yazımla kaydeder; kampanyaları tamamlayan süpürmeyi (finalizer) yürütür. |
| `postgres` | Tek kalıcı durum: kullanıcılar, kampanyalar ve sürümleri, mesajlar (aynı zamanda kuyruk), hız sınırı satırları, idempotency kayıtları, LLM kayıtları. |
| `mock-provider` (Go) | SMS/e-posta sağlayıcısını taklit eder: tohumlu 5xx, 429, kabulden sonra zaman aşımı ve gecikme üretir. Anahtarla tekilleştirir, 30 sn içinde tamamlanmayan rezervasyonu düşürür; kendi hız sınırı ve inceleme API'si var; kayıtları yeniden başlatmada kaybolmaz. |
| `mock-llm` (Go) | Anthropic Messages API'nin istek ve SSE biçimini birebir taklit eder; kural tabanlı bir brief yorumlayıcısı içerir. Key yokken aynı Claude istemcisi buna bağlanır. |
| `migrate-seed` (tek seferlik iş) | Şemayı kurar, deterministik seed'i yükler ve her açılışta zaman damgalarını bugüne kaydırır. api ve worker bunun bitmesini bekler. |
| Claude API (dış) | Key varsa segment ve içerik üretir. |

```mermaid
flowchart LR
  browser["Tarayıcı"] -->|"HTTP ve SSE"| web["web: nginx + Vue SPA"]
  web -->|"/api"| api["api: Go"]
  api --> pg[("postgres")]
  worker["worker: Go, N replika"] --> pg
  worker -->|"HTTP + Idempotency-Key"| mp["mock-provider"]
  mp --> pg
  api -->|"Messages API"| sel{"LLM_PROVIDER"}
  sel -->|"key var"| claude["Claude API"]
  sel -->|"key yok"| mockllm["mock-llm"]
  seed["migrate-seed"] --> pg
```

## 3. Çekirdek akış

1. **Brief:** `POST /api/campaigns` (`Idempotency-Key` ile) → API doğrular, kampanyayı `draft` olarak kaydeder.
2. **Segment:** `POST /api/campaigns/{id}/segment` → API, LLM'den stream'siz yapılandırılmış çıktı ister. Çıktı şu sırayla işlenir:
   - Ham bayt JSON şemaya göre, ardından anlamsal olarak doğrulanır; gerekirse onarılır.
   - Değerler kanonikleştirilir, kural derlenir.
   - Kanal bazında sayılır; yeni bir segment sürümü yazılır.
3. **İçerik:** `POST /api/campaigns/{id}/content` (yanıt SSE, `fetch` ile okunur). Kampanya başına üretim kirası alınır; ardından:
   - LLM stream ile çağrılır. Akan JSON artımlı ayrıştırılır ve alan parçaları `field_delta` olayı olarak iletilir.
   - Stream bitince doğrulama yapılır: render edilmiş limitler, değişkenler, doğruluk uyarıları. Gerekirse en fazla 2 onarım.
   - Sonuç `result` ya da `error` olarak gönderilir; geçerliyse yeni bir içerik sürümü yazılır.
4. **Düzenleme:** `PUT /api/campaigns/{id}/content` (`If-Match: <sürüm>`) → aynı doğrulayıcılar → yeni ve değişmez bir sürüm.
5. **Onay:** `POST /api/campaigns/{id}/approve {segment_version, content_version, acks}` → istek, kullanıcının gördüğü sürümleri taşır.
   - Koşullar: sürümler güncel ve geçerli, kitle > 0, yumuşak uyarılar kabul edilmiş.
   - Koşullar sağlanırsa durum CAS ile (yalnızca beklenen durumdaysa) `draft → approved` olur; sürümler ve özetleri kilitlenir.
6. **Gönder:** `POST /api/campaigns/{id}/send` → tek bir transaction iki işi yapar, ardından 202 döner:
   - CAS ile `approved → sending`;
   - `INSERT … SELECT` ile mesaj satırları. Sayımla aynı koşul üreticisi kullanılır; izin filtrelenir, adres tekilleştirilir, kişiselleştirme değerlerinin anlık görüntüsü alınır, çakışmada `ON CONFLICT DO NOTHING`.
7. **Dağıtım:** Her worker döngüsü sırayla:
   - zamanı gelen mesajları tek bir `UPDATE … SKIP LOCKED` ile kiralar ve commit eder;
   - kanalın hız sınırı satırından aynı sayıda slot alır;
   - her mesaj için: izni yeniden kontrol eder, mesajı bir kez render edip saklar, slotunu bekler, `Idempotency-Key` ile mock-provider'a gönderir;
   - sonucu kira token'ıyla korunan bir yazımla kaydeder (`sent` / `retry` / `failed` / `skipped`).
8. **Tamamlama:** Finalizer her saniye, bitmemiş mesajı kalmayan `sending` kampanyalarını CAS ile `completed` ya da `completed_with_failures` yapar.
9. **Canlı durum:** `GET /api/campaigns/{id}/events` (EventSource + yeniden bağlanma sarmalayıcısı) → kampanya başına tek bir toplu sorgu her 500 ms'de çalışır; sıra numaralı tam anlık görüntü yalnızca değiştiyse gönderilir.
10. **Gözlem:** api ve worker'da `/metrics`, `/healthz`, `/readyz`.

```mermaid
sequenceDiagram
  autonumber
  actor P as Pazarlamacı
  participant W as web
  participant A as api
  participant L as LLM (Claude ya da mock-llm)
  participant D as postgres
  participant K as worker
  participant S as mock-provider
  P->>W: Brief yazar
  W->>A: POST /api/campaigns
  A->>D: draft kampanya
  W->>A: POST /segment
  A->>L: Segment isteği (JSON şema)
  L-->>A: segment.v1 JSON
  A->>A: Doğrula, kanonikleştir, derle
  A->>D: Segment sürümü ve kanal bazında sayım
  W->>A: POST /content
  A->>L: İçerik isteği (stream)
  L-->>A: Metin parçaları
  A-->>W: field_delta olayları
  A->>A: Doğrula (limit, değişken, uyarı)
  A->>D: İçerik sürümü
  A-->>W: result
  P->>W: Önizler, düzenler, onaylar
  W->>A: POST /approve (sürümler ve kabuller)
  A->>D: CAS draft → approved
  W->>A: POST /send
  A->>D: CAS approved → sending ve mesaj satırları
  A-->>W: 202
  loop Zamanı gelen mesajlar
    K->>D: Kirala ve slot ayırt
    K->>S: POST mesaj (Idempotency-Key)
    S-->>K: 200, 429 ya da 5xx
    K->>D: Kira token'ıyla korunan sonuç
  end
  W->>A: GET /events (EventSource)
  A-->>W: Anlık görüntü (500 ms)
```

## 4. Veri modeli taslağı

- **Seed tabloları:** `users`, `user_events`, `cities` ve `seed_meta` (D11).
- **`campaigns`:**
  - brief, durum ve `version`; kanallar;
  - onaylanan segment/içerik sürümleri, özetleri ve kabul edilen uyarılar;
  - onaylayan ve onay zamanı;
  - üretim kirası (token + bitiş zamanı).
- **`segment_versions`, `content_versions`:** Değişmez sürümler; kaynak `llm` ya da `human`; uyarılar.
- **`messages`:**
  - Kimlik ve sahiplik: id ((kampanya, kanal, alıcı) üzerinden UUIDv5; aynı zamanda idempotency anahtarı), kampanya, alıcı, kanal, normalize adres.
  - Gönderim içeriği: değişken anlık görüntüsü, render edilmiş içerik.
  - Kuyruk alanları: durum, kiralama sayısı (`claim_count`), sağlayıcı deneme sayısı (`attempts`), `next_attempt_at` (kiralanan mesajda kiranın bitişi), `lease_token`.
  - Sonuç: sağlayıcı mesaj kimliği, son hata, neden kodu, abonelikten çıkma token'ı.
  - Tekil kısıtlar: (kampanya, kanal, alıcı) ve (kampanya, kanal, normalize adres).
  - Kısmi indeks: bitmemiş durumlar için (kanal, `next_attempt_at`).
- **Diğer tablolar:**
  - `rate_limits`: kanal başına GCRA, yani TAT (teorik varış zamanı) tutan satır.
  - `idempotency_keys`: (kapsam, anahtar) birincil anahtar; istek özeti, yanıt.
  - `llm_calls`: adım, prompt sürümü, model, gecikme, token, deneme, sonuç sınıfı, ham çıktı.
- **mock-provider'ın kendi kayıtları:** Aynı Postgres'te ayrı bir şemada (`mock_provider`).

## 5. Durum makineleri

Ayrıntılar: D8.

**Kampanya**

```mermaid
stateDiagram-v2
  [*] --> draft
  draft --> approved: onayla
  approved --> draft: düzenle
  approved --> sending: gönder
  sending --> completed: tüm mesajlar sent ya da skipped
  sending --> completed_with_failures: en az bir failed
  completed --> [*]
  completed_with_failures --> [*]
```

**Mesaj**

```mermaid
stateDiagram-v2
  [*] --> pending
  pending --> in_flight: kirala
  retry --> in_flight: zamanı geldi
  in_flight --> in_flight: kira doldu, yeni token
  in_flight --> sent: kabul ya da tekrar
  in_flight --> retry: geçici hata
  in_flight --> failed: kalıcı hata, azami deneme, render_limit
  in_flight --> skipped: izin yok, iletişim geçersiz
  sent --> [*]
  failed --> [*]
  skipped --> [*]
```

## 6. Hata noktaları

| Nokta | Olası hata | Nasıl ele alınır |
|---|---|---|
| LLM | Zaman aşımı, 429/529, `refusal`, geçersiz ya da kesik JSON | Zaman aşımları; kendi retry'ımız ≤ 2 (`retry-after`'a uyar); onarım ≤ 2; `max_tokens` geçersiz sayılır, `refusal` durdurur. Kampanya önceki tutarlı durumunda kalır (R24–R26). |
| İçerik stream'i | Sekme kapanır; proxy tamponlar; düşünme ilk metni geciktirir | İstek bağlamı iptali LLM çağrısını durdurur, hiçbir şey kaydedilmez. nginx tamponlaması kapalı. İlk parça zamanlayıcısı metni değil, herhangi bir SSE olayını sayar (R7e, Y13). |
| Postgres | Erişilemez | `/readyz` 503; worker'lar bekler. Sonuç yazımı kira bitene kadar yeniden denenir; bitince mesaj geri alınıp idempotent biçimde yeniden gönderilir (R35e). |
| Takılan (zombi) worker | Kirası dolan worker uyanıp daha yeni bir sonucu ezer | Her sonuç yazımı `WHERE lease_token = $t AND status = 'in_flight'` koşuluyla yapılır; 0 satır etkilenirse sonuç atılır. Metrikler commit'ten sonra artar. |
| Worker çökmesi | Kiralı mesajlar sahipsiz kalır | Kira 30 sn'de dolar ve mesaj yeniden "zamanı gelmiş" sayılır. Kiralama sayısı ayrı tutulur: sürekli çökerten bir mesaj en fazla 10 kiralamada `failed` olur; sağlayıcı deneme hakkı yalnızca istek gönderilince azalır (R35b–c). |
| Hız sınırı ile hat | Slotlar düzgün aralıklı ama gönderimler kümelenir (GC, yeni bağlantı) | Slot zamanı DB saatinden ve göreli; slotunu 5 ms'den fazla kaçıran gönderim yeni slot alır. Retry'lar da slot alır. Hız 95/sn'ye ayarlanır. Bağlantı havuzu kanal başına 64 eşzamanlı istek kaldıracak boyutta. |
| Sayı ile oluşan mesaj farkı | Sayım ve kuyruğa alma farklı SQL kullanır; NULL adres ve izinler farklı işlenir; zaman penceresi kayar | Sayım ve kuyruğa alma tek koşul üreticisinden çıkar. NULL adres tekilleştirmeden önce elenir. İzin koşulu `IS TRUE`; ayrı bir "izin bilinmiyor" sepeti tutulur. Test: eşleşen = erişilebilir + Σ hariç. |
| Kampanyanın bitmemesi | Son iki mesaj aynı anda biter, iki worker da diğerini bitmemiş görür | Ayrı, idempotent finalizer süpürmesi (CAS); kitle `sending` transaction'ı içinde oluşturulur. |
| Limitin hatta aşılması | NFD karakterler, altbilgi ya da uzun ad doğrulamadan sonra eklenir | Girdi NFC'ye normalize edilir; kod noktası sayılır. Ortak test vektörleri kullanılır. Kitledeki en uzun değerler ve altbilgiyle render edilmiş hâl doğrulanır. Mesaj başına son kontrol yapılır, aşarsa `failed(render_limit)`. |
| Sağlayıcı | 5xx, gecikme, 429, kabulden sonra zaman aşımı | Hata sınıfları ayrılır. Backoff + jitter; 429'da max(`Retry-After`, backoff), toplam bekleme en fazla 5 dk. Retry'larda aynı anahtar ve aynı baytlar gönderilir (R17, Y9). |
| Sağlayıcı tamamen kapalı | Uzun kesinti | Yaklaşık 1 dk'lık retry ufku; sonra `failed`, kampanya `completed_with_failures` (R35d, R35f). |
| Canlı akış kopması | Backend yeniden başlarken proxy 502 döner; tarayıcının EventSource'u 200 dışı yanıtta yeniden bağlanmayı bırakır | Küçük bir sarmalayıcı backoff ile yeniden bağlanır; ilk olay tam anlık görüntüdür (R20d). |
| Başlatma sırası | Şema yokken servis başlar | compose'ta `service_completed_successfully` bağımlılığı. |

## 7. Güvenlik sınırları

- **Tarayıcı ↔ web/api:** Güvenilmeyen girdi; doğrulanır. Uygulama girişi yok (Y1).
  - Sınır yerel demo: portlar yalnızca `127.0.0.1`'e açılır.
  - Veri değiştiren isteklerde `application/json` ve `Idempotency-Key` başlığı zorunlu. Bu, başka sitelerden gelecek istekleri CORS ön kontrolüne (preflight) zorlar ve reddedilmelerini sağlar.
  - Host başlığı izin listesiyle DNS rebinding engellenir.
- **Brief → LLM:** Prompt injection'a açıktır, bu yüzden hiçbir garanti prompt'a dayanmaz.
  - İzin ve iletişim koşulları kanal katmanından gelir, LLM'in kuralından değil.
  - LLM'e kişisel veri gitmez.
- **LLM → sistem:** Çıktı yalnızca veridir; hiçbir zaman SQL ya da şablon olarak çalıştırılmaz.
- **Alıcı verisi → render:** Tek geçişli render; arayüzde yalnızca metin olarak gösterilir.
- **worker ↔ sağlayıcı:** Yalnızca yapılandırılmış adres; yanıtlar boyutu sınırlı ve katı ayrıştırılır.
- **Key ve dahili uçlar:** Key yalnızca `api` ortamında ve loglarda maskeli. Mock'ların yönetim uçları iç ağda kalır.
- **api/worker ↔ Postgres:** Yalnızca iç ağ; tüm SQL parametreli; alan adları kayıt defterinden gelir.

## 8. Seçenek B ve karşılaştırma

**B — Postgres (durum) + Redis (taşıma)**

| Bileşen | Sorumluluk |
|---|---|
| `postgres` | Kayıtlar, mesaj durumları, idempotency ve outbox. |
| `redis` (AOF açık) | Kanal başına Stream ve consumer group; retry'lar için sorted set; Lua ile GCRA limitleyici; pub/sub. |
| aktarıcı (worker içinde, lider) | Outbox satırlarını ve zamanı gelen retry'ları Stream'e taşır. |
| `worker` | Stream'den okur, durumu Postgres'te CAS ile kilitler, Lua'dan slot alır, sağlayıcıyı çağırır, sonucu Postgres'e yazar, mesajı onaylar (`XACK`); 30 sn sonra sahipsiz mesajları geri alır. |
| `api`, `web`, mock'lar | A'daki gibi; SSE pub/sub ve Postgres anlık görüntüsünden beslenir. |

- **Veri akışı:** Onaya kadar A ile aynı. Gönder transaction'ı mesajları ve outbox'ı yazar. Sonra sırayla: aktarıcı → Stream → worker'lar → Postgres'te durum → pub/sub → SSE.
- **Hata noktaları:**
  - Çift yazma: aktarıcı çökerse kayıtları iki kez yayımlar; bunu Postgres'teki CAS emer.
  - Redis çökerse yaklaşık 1 sn'lik veri kaybolur; takılı kalan kayıtları yeniden yayımlayan bir mutabakat işi gerekir.
  - pub/sub yeniden bağlanmada olay kaçırır.
  - Aktarıcı için lider seçimi gerekir; hazır olma kontrolü iki bağımlılığa bakar.
- **Güvenlik:** A ile aynı; ek olarak iç ağda, erişim kontrollü (ACL) ve yalnızca kimlik taşıyan bir Redis.

**Karşılaştırma**

| Ölçüt | A: Postgres merkezli | B: Postgres + Redis |
|---|---|---|
| Kalıcı bağımlılık | 1 | 2 |
| Kuyruğa alma ile durum geçişi | Aynı transaction | Outbox + aktarıcı + mutabakat |
| Dashboard tutarlılığı (R20c) | Kuyruk durumu = dashboard durumu; tek sorgu | Redis ile Postgres arasında fark olabilir |
| Global 100/sn | Postgres'te GCRA satırı | Redis'te Lua ile GCRA |
| Garantilerin testi | Her biri gerçek Postgres'te test edilen bir SQL ifadesi | Redis ve aktarıcı da testlere girer |
| Kurulum riski (R42) | Düşük | Orta (Redis kalıcılığı) |
| Büyük ölçeğe geçiş | Kuyruğun Kafka'ya taşınması gerekir | Daha yakın |

## 9. Insider ölçeğine büyüme

**Bugünkü tavan:** Kanal başına 100/sn, kanal başına günde yaklaşık 8,6 milyon mesaj eder. Tek kiracı için "günde milyonlarca mesaj" bu tasarımla gönderilebilir. 1 milyon alıcılık bir kampanya 100/sn'de yaklaşık 2,8 saat sürer; hızlanmak için daha fazla sağlayıcı hesabı/rotası gerekir.

**Büyüme adımları** (ihtiyaç doğdukça):

1. **Büyük kampanyalar:** Kitle, devam ettirilebilir parçalarla oluşturulur (`user_id` üzerinden imleç, kampanyada saklanır). Kiralar ve slotlar partilenir; sayılar `campaign_stats` sayaçlarından gelir.
2. **Günde milyonlarca mesaj:** `messages` günlük bölümlenir; temizlik `DELETE` yerine bölüm düşürülerek yapılır. Sayımlar replikadan okunur; worker'lar LISTEN/NOTIFY ile uyandırılır.
3. **Çok kiracı:**
   - Her tabloda `tenant_id` ve satır düzeyinde güvenlik.
   - İç içe limitler: sağlayıcı tavanı içinde kiracı kotası; kiralama kiracılar arasında adil sırayla yapılır.
   - Kiracı başına LLM kotası.
4. **Tek Postgres'in ötesi:**
   - Outbox'tan (kiracı, kanal) anahtarlı Kafka'ya; durumsuz göndericiler; Redis GCRA.
   - Kitleler CDP'nin sütun tabanlı deposundan gelir.
   - Teslim raporları webhook ile alınır.

**Hep aynı kalanlar:** idempotency anahtarı, korunan (fenced) geçişler, DSL derleyicisi, LLM doğrulaması, anlık görüntü tabanlı durum. Bugün yalnızca dağıtıcı arayüzü ve limitleyici anahtarı bu geçişi engellemeyecek biçimde tutulur.

## 10. Teslim garantileri: kayıp ve çift gönderim senaryoları

Bir kampanya içinde mesajın kaybolmasına ya da iki kez gitmesine karşı dört katman var:

1. Veritabanındaki tekil kısıtlar.
2. Durum geçişlerinin yalnızca beklenen durumdan yapılması (CAS).
3. Worker'ın sonucu yalnızca kirası hâlâ kendisindeyse yazabilmesi (kira token'ı).
4. Sağlayıcının aynı anahtar ve aynı içerikle gelen mesajı ikinci kez kabul etmemesi.

Her senaryo R45 kapsamında en az bir testle doğrulanır; test adları S kimliğini taşır.

**Onay ve gönderim**

| ID | Senaryo | Risk | Neyle karşılanıyor | Sonuç |
|---|---|---|---|---|
| S1 | "Gönder" çift tıklanır ya da istek ağda tekrarlanır (aynı `Idempotency-Key`) | Çift | İkinci istek ilkinin commit'ini bekler, aynı 202'yi döner (D13) | Tek gönderim |
| S2 | Gönder farklı anahtarla ya da iki sekmeden aynı anda gelir | Çift | `approved → sending` geçişi yalnızca bir kez başarılı olur, diğeri 409 alır (D8) | Tek gönderim |
| S3 | Kitle oluşturma iki kez çalışır (varsayımsal) | Çift | Tekil kısıtlar + `ON CONFLICT DO NOTHING` (D3) | Satır çoğalmaz |
| S4 | Aynı kampanya iki kez ya da aynı anda onaylanır | — (onay mesaj göndermez) | `draft → approved` bir kez olur; ikinci istek 409 alır ya da ilk yanıt tekrarlanır | Tek onay |
| S5 | A sekmesi onaylar, B sekmesi düzenler, A gönderir | Onaylanmamış içerik gider | Düzenleme kampanyayı `draft`'a döndürür; A'nın gönder isteği 409 alır (D8) | Gönderim olmaz, yeniden onay gerekir |
| S6 | B düzenlerken A eski sürümü onaylar | Onaylanmamış içerik gider | Onay isteği görülen sürümleri taşır; uyuşmazsa 409 (D13) | Onay olmaz |
| S7 | İki sekmede aynı içerik düzenlenir | Bir düzenleme sessizce ezilir | `If-Match`: eski sürümle kayıt 409 alır (D13) | Ezilme olmaz |
| S8 | Gönderim başladıktan sonra düzenleme | Mesajlarda karışık içerik | Düzenleme 409 alır; mesajlar değişmez sürümden render edilir (R13b) | İçerik sabit |
| S9 | API gönder transaction'ının ortasında çöker | Kayıp / çift | Durum geçişi, mesaj satırları ve idempotency kaydı aynı transaction'da; istemci aynı anahtarla tekrar dener | Tutarlı |
| S10 | Tamamlanmış kampanya yeniden gönderilmek istenir | Çift | `completed` durumundan çıkış yok; 409 | Gönderim olmaz |
| S11 | İki kullanıcı kaydı aynı telefonu ya da e-postayı paylaşır | Çift | (kampanya, kanal, normalize adres) tekil kısıtı (D3, Y8) | Adrese tek mesaj |

**Worker ve dağıtım**

| ID | Senaryo | Risk | Neyle karşılanıyor | Sonuç |
|---|---|---|---|---|
| S12 | Worker mesajı kiralar, HTTP isteğini göndermeden ölür | Kayıp | Kira 30 sn'de dolar, mesaj yeniden kiralanır (D1) | Gecikmeyle gider |
| S13 | Worker isteği gönderir, yanıt gelmeden ölür | Çift | Mesaj yeniden kiralanır; aynı anahtar ve aynı baytlarla gönderilir; mock ilk kabulü tekrarlar (D3) | Tek kabul, `sent` |
| S14 | Worker yanıtı alır, sonucu yazmadan ölür | Çift | S13 ile aynı | Tek kabul |
| S15 | Takılan ("zombi") worker uyanıp eski sonucu yazar | Yanlış durum / çift sayım | Yazım kira token'ına bağlı: eski token hiçbir satırı güncellemez, sonuç atılır; metrik commit'ten sonra artar (D1, D12) | Durum bozulmaz |
| S16 | Zombi worker ile yeni worker aynı mesajı aynı anda gönderir | Çift | Mock anahtarı alır almaz ayırtır; ikinci istek 409 ("işleniyor") ya da ilk kabulün tekrarını alır (D3) | Tek kabul |
| S17 | İki worker aynı mesajı kiralamaya çalışır | Çift | Tek `UPDATE … FOR UPDATE SKIP LOCKED` (D1) | Yalnızca biri alır |
| S18 | Sağlayıcı 30 sn'lik kiradan uzun süre yanıt vermez | Çift | HTTP zaman aşımı (5 sn) kiradan kısa; kira dolup başka bir worker mesajı alsa bile aynı anahtarı kullanır | Tek kabul |
| S19 | SIGTERM (deploy, `docker compose restart`) | Kayıp | Yeni kiralama durur, gönderilmemiş kiralar bırakılır, uçuştaki istekler en fazla 10 sn içinde biter; bitmezse kira dolar (R35a) | Kayıp olmaz |
| S20 | Kiralama transaction'ı commit'ten önce ölür | Kayıp | Transaction geri alınır, mesaj `pending` kalır | Kayıp olmaz |
| S21 | Retry'da içerik farklı render edilir (ör. abonelikten çıkma token'ı yeniden üretilir) | Kayıp (mock 422 döner) | Render değişmez sürüm ve anlık görüntüden yapılır; token kitle oluşturulurken satıra yazılır (D3, D15) | Aynı baytlar |
| S22 | Worker slot ayırtıp çöker | — | Slot boşa gider; mesaj kira dolunca yeniden kiralanır (D2) | Yalnızca verim düşer |
| S37 | Slot beklemesi kiradan uzun sürer (çok worker, büyük parti) | Çift | Slotun zamanı kiranın bitişinden sonraysa worker mesajı bırakır (D2) | Mesaj tek worker'da işlenir |
| S38 | Mesajla ilgisiz bir çökme döngüsü (OOM, yanlış ayar) | Kayıp | Kiralama sayısı ayrı tutulur; sağlayıcı deneme sayısı yalnızca istek gönderilince artar (D1) | Retry hakkı korunur |
| S39 | Mesaj satırı yeniden oluşturulur (ör. ileride eklenecek bir "yeniden gönder" özelliği) | Çift | Mesaj kimliği (kampanya, kanal, alıcı) üzerinden UUIDv5; anahtar değişmez (D3) | Sağlayıcı tekilleştirir |

**Sağlayıcı ve 429**

| ID | Senaryo | Risk | Neyle karşılanıyor | Sonuç |
|---|---|---|---|---|
| S23 | Sağlayıcı mesajı kabul eder ama yanıt zaman aşımına uğrar | Çift | Aynı anahtarla retry → ilk kabulün tekrarı → `sent` (D3) | Tek kabul |
| S24 | Kabulden önce 5xx | Kayıp | Geçici hata sayılır, backoff ile yeniden denenir (D4) | Gider |
| S25 | 429 | Kayıp | `Retry-After`'a uyulur, retry de slot alır; toplam bekleme en fazla 5 dk. Kendi hızımız 95/sn olduğu için sağlayıcının 100/sn sınırından gelen 429 beklenmez (D2, D4). | Gider |
| S26 | Bağlantı reddedilir (sağlayıcı kapalı) | Kayıp | İstek hiç gitmediği için güvenle tekrar denenir; retry süresi toplamda yaklaşık 1 dk (D4) | 30 sn'lik kesintide gider |
| S27 | 400/422 kalıcı hata | — | `failed(rejected)`; tekrar denenmez | Gönderilmez, dashboard'da görünür |
| S28 | Denemeler belirsiz hatalarla tükenir | Kayıp / çift | Anahtar sağlayıcıda sorgulanır: bulunursa `sent`; bulunmazsa `failed(exhausted)`; sorgu da başarısızsa `failed(outcome_unknown)` (D4) | Belirsizlik görünür |
| S29 | mock-provider yeniden başlar | Çift | Anahtar deposu Postgres'te, kalıcı (D3) | Tekilleştirme sürer |
| S30 | mock-provider anahtarı ayırttıktan sonra, kabulü yazmadan çöker | Kayıp | "İşleniyor" rezervasyonu 30 sn'de düşer; mesaj kabul edilmemiş sayılır ve aynı anahtarla yeniden denenir (D3) | Gider |

**Servisler, veritabanı ve izin**

| ID | Senaryo | Risk | Neyle karşılanıyor | Sonuç |
|---|---|---|---|---|
| S31 | Postgres kısa süre erişilemez | Kayıp / çift | API `/readyz`'de 503 döner; worker sonucu kira bitene kadar yazmayı dener; olmazsa mesaj yeniden kiralanır ve aynı anahtarla gönderilir (R35e) | Tutarlı |
| S32 | API, gönderim sürerken yeniden başlar | — | Dağıtım worker'da yapılır, API'ye bağlı değil | Etkisiz |
| S33 | `migrate-seed` her `up`'ta yeniden çalışır | Çift | Seed idempotent; zaman kaydırma yalnızca olay tablosunu değiştirir, mesajlara dokunmaz (D11) | Etkisiz |
| S34 | Host saatleri birbirinden farklı | Kayıp / çift | Zamanlama, kira ve slotlar DB saatiyle hesaplanır | Etkisiz |
| S35 | Tarayıcı yenilenir ya da SSE bağlantısı kopar | — | Gönderim sunucu tarafında sürer; SSE yeniden bağlanır (D7) | Etkisiz |
| S36 | İzin onaydan sonra kaldırılır | Yanlış alıcı | İzin gönderim anında yeniden kontrol edilir → `skipped(no_consent)` (R6c) | Gitmez |

### Karşılanmayan ve açık noktalar

| ID | Nokta | Etki | Durum |
|---|---|---|---|
| K1 | Sağlayıcı 429'da çok büyük bir `Retry-After` dönerse mesaj sınırsız bekler | Kampanya saatlerce bitmez | Düzeltildi (D4): `Retry-After`'a uyulur; ilk denemeden itibaren toplam bekleme 5 dk'yı aşacaksa mesaj `failed(exhausted)` olur |
| K2 | mock-provider anahtarı ayırtıp kabulü yazmadan çökerse anahtar her denemede 409 alır | Mesaj önce `exhausted`, sorgudan sonra `outcome_unknown` olur | Düzeltildi (D3): rezervasyon 30 sn'de düşer (S30) |
| K3 | Slot beklemesi kiradan uzun sürerse mesaj iki worker'da işlenir | Çift gönderimi yalnızca sağlayıcının tekilleştirmesi önler | Düzeltildi (D2): slot kiranın bitişinden sonraya düşerse mesaj bırakılır (S37) |
| K4 | Deneme sayısı kiralamada artıyor; mesajla ilgisiz bir çökme döngüsü masum mesajları `failed` yapar | Görünür kayıp | Düzeltildi (D1): kiralama sayısı ile sağlayıcı deneme sayısı ayrı (S38) |
| K5 | Mesaj UUID'si rastgele; satır yeniden oluşturulursa yeni anahtar doğar | İleride eklenecek bir "yeniden gönder" özelliğinde çift gönderim | Düzeltildi (D3): mesaj kimliği deterministik, UUIDv5 (S39) |
| K6 | Kampanyalar arası tekrar yok (Y8); farklı anahtarla iki kez oluşturulan kampanya da buna dahil | Aynı içerik aynı kişiye iki kez gidebilir | Bilinçli kapsam; README'ye |
| K7 | Yaklaşık 1 dakikayı aşan sağlayıcı kesintisi | Mesajlar `failed(exhausted)` olur, kendiliğinden yeniden kuyruğa girmez | Bilinçli sınır; README'ye |
| K8 | Gerçek sağlayıcı idempotency desteklemezse | Zaman aşımından sonra yapılan retry çift gönderebilir | Bilinçli kapsam (gerçek sağlayıcı yok; yol D3/D4'te yazılı); README'ye |
| K9 | Ortam varsayımları: izin kontrolü ile gönderim arasındaki milisaniyelik yarış; Postgres'te `fsync` ve `synchronous_commit` açık; operatör tarafında çift teslim; aynı kişinin farklı adresleri | Kontrol dışı ya da varsayıma bağlı | README'ye |

K6–K9, README yazıldığında "Bilinen sınırlamalar" bölümüne taşınacak; README henüz yok.
