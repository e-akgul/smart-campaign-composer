# Smart Campaign Composer

[![ci](https://github.com/e-akgul/smart-campaign-composer/actions/workflows/ci.yml/badge.svg)](https://github.com/e-akgul/smart-campaign-composer/actions/workflows/ci.yml)

Pazarlamacının doğal dille yazdığı kampanya isteğini (brief) Claude ile hedef kitleye ve SMS/e-posta metnine çeviren, pazarlamacının onayına sunan, gönderimi kanal başına saniyede 100 mesaj sınırının altında yapan ve canlı izleten sistem (Insider One case çalışması).

**Değerlendiren için kısa yol:**
1. [Hızlı başlangıç](#hızlı-başlangıç): `docker compose up`, sonra örnek brief.
2. [Mimari özet](#mimari-özet) ve [Health check ve metrics](#health-check-ve-metrics).
3. [Bilinen sınırlamalar](#bilinen-sınırlamalar) ve [Geliştirme fırsatları](#geliştirme-fırsatları).

Ayrıntılı belgeler:
- [docs/architecture.md](docs/architecture.md): mimari, veri modeli, durum makineleri, kayıp ve çift gönderim senaryoları.
- [DECISIONS.md](DECISIONS.md): D0–D32 kararları, alternatifleriyle.
- [docs/api.md](docs/api.md): API sözleşmesi, hata kodları, metrikler.
- [docs/requirements.md](docs/requirements.md): gereksinimler ve faz kayıtları, kanıtlarıyla.

## Hızlı başlangıç

**Ön koşullar:** Docker Engine 25+ ve Docker Compose v2.24+; GNU Make 3.81+ (yalnızca `make` komutları için). Host'ta Go ya da Node gerekmez: derleme ve testler container içinde koşar.

```bash
docker compose up
```

- `.env` dosyası gerekmez. `ANTHROPIC_API_KEY` tanımlı değilse sahte model (mock-llm) kullanılır.
- İlk açılışta imajlar derlenir ve 5.000 kullanıcılık deterministik seed yüklenir.
- Arayüz: <http://127.0.0.1:8088> (port `WEB_PORT` ile değişir; yalnızca 127.0.0.1'e açılır). Veritabanı ve diğer servisler host'a açılmaz.

Arka planda başlatıp bütün servisler sağlıklı olana kadar beklemek için `make up`.

**Örnek brief'le deneme:**
1. "Yeni kampanya"ya şu brief'i yazın, SMS ve e-postayı seçin:
   > Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.
2. **Kitleyi çıkar:** model brief'i kurala çevirir (şehir İstanbul, son 30 günde sepete ekleme var, satın alma yok). 291 kişi eşleşir; izin ve geçerli adres sonrası SMS 192, e-posta 215 kişi.
3. **İçeriği üret:** metin ekrana akarak gelir. Karakter sayaçları ve en uzun adla önizleme görünür; brief'te olmayan bir oran ya da bağlantı varsa uyarı çıkar.
4. **Onayla**, sonra **Gönder.** Dashboard kanal başına sayıları, iki hızı ve ilerlemeyi canlı gösterir; gönderim birkaç saniyede `Tamamlandı` olur.
5. **Kontrol:** `make send-check CAMPAIGN=<kampanya-id>` dashboard'daki "gönderildi"nin sağlayıcının kabulüne eşit olduğunu, çift mesaj olmadığını ve 1 sn'de 100 sınırının aşılmadığını gösterir.

## Mimari özet

```mermaid
flowchart LR
  B[Tarayıcı] -->|HTTP + SSE, 127.0.0.1| W[web: nginx + Vue]
  W -->|/api| A[api: Go]
  A -->|Messages API| L[Claude API ya da mock-llm]
  A --> P[(PostgreSQL)]
  K[worker: Go] --> P
  K -->|SMS / e-posta| M[mock-provider]
  M --> P
```

| Servis | İşi |
|---|---|
| `web` | Vue 3 arayüzünü sunar; `/api`'yi aynı origin'den, canlı akışı tamponlamadan api'ye iletir. Host'a açık tek servis |
| `api` | Kampanya yaşam döngüsü: brief, LLM ile kitle ve içerik, doğrulama, sürümlü düzenleme, onay, gönder, zamanlanmış gönderim, canlı durum (SSE). Sağlayıcıyı çağırmaz |
| `worker` | Gönderimi yapar: dondurulan kitleden mesajları oluşturur, kiralar, hız sınırına göre slot ayırır, sağlayıcıya gönderir, sonucu sınıflar ve tekrar dener; zamanı gelen planları başlatır, biten kampanyaları kapatır |
| `postgres` | Tek durum kaynağı: kampanyalar, sürümler, mesaj kuyruğu, hız sınırı satırları, LLM kayıtları, seed |
| `mock-llm` | Anthropic Messages API'nin istek ve akış biçimini taklit eder; key yokken aynı Claude istemcisi buna bağlanır |
| `mock-provider` | SMS/e-posta sağlayıcısı taklidi: idempotency anahtarı, bilerek üretilen hatalar, kendi 100/sn sınırı, inceleme ucu |
| `migrate-seed` | Tek seferlik iş: migration'lar, roller ve seed |

**Akış:**
1. **Brief'ten kural:** Brief, model tarafından bir segment kuralına (`segment.v1` JSON) çevrilir. Kural şemadan ve beyaz listeden geçer; derleyici onu parametreli SQL'e çevirir ve kanal başına ulaşılabilir kişi sayılır.
2. **İçerik:** Model SMS'i, e-posta konusunu ve gövdesini akışla yazar. Çıktı şemadan, karakter sınırlarından (kitledeki en uzun adla) ve brief'le doğruluk karşılaştırmasından geçer.
3. **Onay:** İçeriği ve kitleyi kilitler.
4. **Gönder:** Kitleyi kanal başına bir listeye dondurur ve hemen döner.
5. **Gönderim:** Worker mesajları oluşturur ve gönderir. Dashboard 500 ms'lik anlık görüntülerle güncellenir.

**Ana kararlar:**
- **Kuyruk, broker yok (D0, D1):** Postgres merkezli. Kuyruk `messages` tablosu; worker'lar `FOR UPDATE SKIP LOCKED` ile kiralar; çöken worker'ın mesajları kira dolunca yeniden alınır.
- **Hız sınırı (D2):** Kanal başına veritabanında bir GCRA satırı, 90/sn (100'ün altında pay). Slotlar veritabanı saatinde verilir, her worker kendi saatine çevirir; birden çok worker birlikte sınırı aşmaz.
- **Çift gönderim yok (D3, D4):**
  - Mesaj başına deterministik idempotency anahtarı.
  - Sağlayıcı aynı anahtara ilk kabulünü tekrar eder; her sonuç yazımı kira token'ına bağlıdır.
  - Hatalar sınıflanır; en fazla 6 deneme ve 5 dk.
- **LLM çıktısı (D5, D6, D20, D23):**
  - Yalnızca veridir: şemadan ve doğrulayıcılardan geçmeyen çıktı onarıma ya da "yorumlanamadı"ya gider; SQL'e ya da şablona çalıştırılarak girmez.
  - Resmî Go SDK kullanılır. İçerik akışlı üretilir.
- **Tutarlılık (D7, D8, D13):**
  - Kampanya ve mesaj durumları yalnızca durum makinesiyle, koşullu (CAS) `UPDATE`'le değişir.
  - Kullanıcı eylemleri `If-Match` (sürüm) ve `Idempotency-Key` taşır.
  - Canlı durum SSE'dir.
- **Diğer:** Zamanlanmış gönderim (D28), dile göre içerik ve A/B (D30), akış denetiminin dayanıklılık önlemleri (D31).

Bileşen sınırları, veri modeli, durum tabloları, hata noktaları ve 39 kayıp/çift gönderim senaryosu [docs/architecture.md](docs/architecture.md)'de.

## Health check ve metrics

Go servislerinde iki sağlık ucu var; web'de yalnızca `/healthz`, postgres'te `pg_isready`. compose bunları healthcheck olarak kullanır; `docker compose ps` her servisin durumunu gösterir.

| Adres | Nerede | Ne döner |
|---|---|---|
| `GET /healthz` | web (host'tan: <http://127.0.0.1:8088/healthz>) | `200 ok`; nginx ayakta |
| `GET /healthz` | api, worker, mock-provider, mock-llm (iç ağ, port 8080) | `200 {"status":"ok","service":"<ad>"}`: süreç ayakta |
| `GET /readyz` | api, worker, mock-provider (iç ağ) | Veritabanına ulaşılıyorsa `200 {"status":"ok","service":"<ad>","checks":{"database":"ok"}}`, değilse `503`, `"status":"unavailable"` ve başarısız kontrol `"fail"`. mock-llm'in `/readyz`'si `/healthz` ile aynıdır |
| `GET /metrics` | api ve worker (iç ağ) | Prometheus metin biçimi: `scc_*` serileri ve Go çalışma zamanı serileri |

İç uçlar host'a açık değildir: nginx `/readyz` ve `/metrics`'i api'ye iletmez, host'tan istenirse arayüz sayfası döner. Bakmak için:

```bash
make smoke
```

`make smoke` her servisin sağlıklı olduğunu, migrate-seed'in 0 ile bittiğini, postgres'in host portu olmadığını ve hiçbir sürecin root olmadığını kontrol eder.

```bash
make metrics
```

`make metrics` api ve worker'ın `scc_` satırlarını basar. Başlıca seriler:
- **Gönderim (worker):**
  - `scc_send_attempts_total{channel,outcome}`, `scc_provider_responses_total{channel,code}`, `scc_send_retries_total`, `scc_messages_finished_total{channel,status,reason}`;
  - kuyruk: `scc_queue_depth{channel}`, `scc_queue_oldest_seconds{channel}`, `scc_messages{channel,status}`;
  - kira ve slot: `scc_lease_reclaims_total`, `scc_send_slot_misses_total`.
- **LLM (api):** `scc_llm_calls_total{step,kind,outcome}`, `scc_llm_call_duration_seconds`, `scc_llm_first_event_seconds`, `scc_llm_tokens_total{step,direction}`, `scc_llm_validation_failures_total`, `scc_llm_runs_total`.
- **HTTP (api):** `scc_http_requests_total{route,code}`, `scc_http_request_duration_seconds`.

Tam liste ve etiketler [docs/api.md](docs/api.md#metrics)'de. Olay sayaçları yalnızca veritabanı yazımı commit olduktan sonra artar; testler sayaçları veritabanıyla karşılaştırır (D25). Kampanya başına canlı durum ayrıca `GET /api/campaigns/{id}/stats` ve SSE akışı `GET /api/campaigns/{id}/events` ile alınır.

## LLM: gerçek model ve sahte model

- **Sağlayıcı seçimi:**
  - `ANTHROPIC_API_KEY` yoksa sahte model (mock-llm) kullanılır; arayüzdeki rozet etkin sağlayıcıyı gösterir.
  - `LLM_PROVIDER=auto` (varsayılan): key varsa Claude, yoksa mock. `mock`: her zaman mock. `claude`: key ister; key yoksa api açılmaz, mock'a sessiz geçiş yoktur.
- **Ayarlar:**
  - `LLM_MODEL` (varsayılan `claude-opus-5-5`), `LLM_EFFORT` (`low`).
  - `LLM_REFUSAL_FALLBACK` (varsayılan `off`): model reddederse adım `LLM_REFUSED` ile biter. `on` reddedilen isteği sunucu tarafında yedek modelle yanıtlatır. Beta bir alandır, gerçek API'yle denenmedi.
- **Key ile deneme:** Key'i `.env`'e yazın, `make up`, ardından `make smoke-live`. Örnek brief'in kitle ve içerik adımları gerçek Claude API'siyle koşar. Her çağrının modeli, sonucu, süresi ve token'ları yazılır; kimseye mesaj gönderilmez ve key çıktıda görünmez.
- **Üretim sınırı:** Aynı istemci kitle ve içerik üretimini ortalama dakikada 10, art arda en fazla 10 kez başlatabilir (`LLM_RATE_PER_MINUTE`, 0: sınır yok). Fazlası 429 alır ve arayüz kaç saniye beklemek gerektiğini söyler.
- **Model kayıtları:** Kampanya sayfasındaki "Model kayıtları" bölümü her model çağrısının deneme sayısını, sonucunu, süresini, token'larını, doğrulama hatalarını ve ham çıktısını (yalnızca metin olarak) gösterir.
- **Sahte modelin senaryoları:** Brief'in sonuna `[mock:<senaryo>]` eklenir (varsayılanı `MOCK_LLM_SCENARIO` belirler); senaryo o kampanyanın her üretiminde tekrarlanır. Tam liste [docs/api.md](docs/api.md)'de.
  - **Kitle:**
    - `[mock:invalid_json_once]`: onarım.
    - `[mock:rate_limited_once]`: `retry-after`'a uyan retry.
    - `[mock:sql_injection]`: şehir değerine SQL koyan çıktının reddi.
    - `[mock:uninterpretable]`: "yorumlanamadı" yanıtı.
  - **Doğruluk uyarıları (R12):**
    - `[mock:wrong_discount]`: brief'te olmayan bir oran (%50) yazar.
    - `[mock:invented_link]`: brief'te olmayan bir bağlantı koyar.

    Uyarılar kaydı engellemez; onaydan önce tek tek kabul edilir. `%30`, `% 30`, `30%` ve `yüzde 30` aynı değer sayılır. Yazıyla yazılmış sayılar ("yüzde otuz") tanınmaz.
  - **İçerik akışı:**
    - `[mock:sms_too_long_once]`: sınırı aşan ilk taslak atılır ve onarılır.
    - `[mock:stream_error_once]`: akış ortasında hata, yeniden deneme.
    - `[mock:cut]`: akış kopar; denemeler bitince "Tekrar dene".
    - `[mock:slow_thinking]`: yaklaşık 100 sn sonra zaman aşımı.
- **Sahte modelin sınırları:** Bir model değildir; birkaç Türkçe kalıp tanır (şehir, "son N gün/hafta/ay", sepet, alışveriş yapan ya da yapmayan, dil, kanal). Yaş, cinsiyet gibi ifade edilemeyen ölçütleri uyarı olarak listeler; ölçüt bulamadığı brief'te kural uydurmaz.

## Gönderim ve hız sınırı

- **Onay:** Varsa her uyarı tek tek işaretlenir ve kısa bir gerekçe yazılır. Onay kitleyi, içeriği, kanalları ve SMS altbilgisini kilitler; sonraki bir düzenleme onayı kaldırır.
- **Gönder:** Kanal başına kişi sayılarıyla bir kez daha sorulur. İstek hemen döner (bütün seed'e gönder 20 ms civarında, R14a); mesajları worker ardından oluşturur, dashboard o anda "Mesajlar kuyruğa alınıyor…" der. Gönderim başlayınca kampanya düzenlenemez.
- **İzin:** Kitle sayılırken ve her mesaj gönderilmeden hemen önce kanal izni kontrol edilir; arada izni kalkan kişi `atlandı` olur.
- **Dashboard:** Her kanalda kuyrukta, işleniyor, tekrar denenecek, gönderildi, başarısız ve atlandı sayıları, ilerleme ve iki hız:
  - **İstek/sn:** Sağlayıcıya giden her istek, tekrar denemeler dahil. Hız sınırının saydığı budur: kanal başına saniyede 90 (`SEND_RATE_PER_SECOND`, 1–100).
  - **Gönderildi/sn:** Sağlayıcının kabul ettiği mesajlar. Sahte sağlayıcı bilerek hata ürettiği için (%5 5xx, %3 429, %1 kabulden sonra zaman aşımı) yaklaşık 82 görünür.

  Bağlantı koparsa "yeniden bağlanıyor" der ve kendiliğinden döner. Sunucu veritabanını okuyamazsa son sayıları "güncellenemiyor" diye gösterir, "Canlı" demez.

**Hız sınırını görmek:** Örnek brief yaklaşık 400 mesajla birkaç saniyede biter. Binlerce kişiyi seçen şu brief'i kullanın:

> Türkçe konuşan ve son 6 ayda alışveriş yapan kullanıcılara SMS ve e-posta ile %10 indirim duyurusu gönder.

Kitle 2.405 kişi: SMS 1.607 ve e-posta 1.788 mesaj. Gönderim yaklaşık 35 sn sürer. İlk 20 sn'de dashboard her kanalda saniyede yaklaşık 90 istek gösterir; kalan süre son tekrar denemelerin beklemesidir.

**Gönderim bitince kontrol:**

```bash
make send-check CAMPAIGN=<kampanya-id>
```

Kampanya kimliği sayfanın adresindedir (`/kampanyalar/<kampanya-id>`). Komut kanal başına şunları yazar:
- **Kayıp ya da çift yok:** dashboard'daki "gönderildi" = sağlayıcının kabulü; hiçbir adres ve anahtar iki kez kabul edilmemiş.
- **Sağlayıcının kendi 429'u 0:** bilerek üretilen 429'lar ayrı sütunda gösterilir.
- **1 sn tepe değeri ≤ 100:** hem isteğin worker'dan çıktığı anda hem sağlayıcıya varışta.

Bir kontrol tutmazsa komut 1 ile çıkar.

**Sahte sağlayıcının ayarları:**
- `MOCK_PROVIDER_5XX_PERCENT`, `MOCK_PROVIDER_429_PERCENT`, `MOCK_PROVIDER_TIMEOUT_PERCENT`: hata oranları (5, 3, 1).
- `MOCK_PROVIDER_LATENCY_MS` (`50-500`): gecikme aralığı.
- `MOCK_PROVIDER_RATE_LIMIT` (100/sn): kendi sınırı.
- `MOCK_PROVIDER_SEED`: aynı tohumla aynı istek aynı hatayı alır.
- Çalışırken değiştirmek için `make provider-faults P5XX=40`; değersiz çağrı varsayılanlara döner.

## Zamanlanmış gönderim

Onaylanmış bir kampanya ileri bir tarih ve saate planlanabilir (D28):
- Saatler İstanbul saatiyle seçilir ve gösterilir. En erken bir dakika, en geç 30 gün sonrası seçilebilir.
- Planlarken o anki tahmini kitle görünür. Kitle gönderim başladığı anda yeniden belirlenir: "son 30 günde satın alma yok" kuralında arada alışveriş yapan kişiye hatırlatma gitmez.
- Planlanmış kampanya düzenlenemez; saat gelene kadar "Planı iptal et" ile iptal edilir.
- Plan veritabanında durur. Sistem kapalıyken saat geçerse worker açılınca gönderimi başlatır; dashboard planlanan saati, başlama saatini ve gecikmeyi gösterir.
- İki worker olsa da gönderim bir kez başlar; iptal ile başlama aynı ana denk gelirse yalnızca biri olur.

**Nasıl denenir:**
1. Onaylı bir kampanyada "İleri bir zamana planla" ile 2–3 dakika sonrasını seçin. Liste ve sayfa "Planlandı" ve saati gösterir.
2. Saat gelince sayfa kendiliğinden gönderime geçer.
3. Gecikmeyi görmek için saat gelmeden `docker compose stop worker`, saat geçince `docker compose start worker`.

## Kullanıcının diline göre içerik ve A/B

**İngilizce metin (D30):**
- Brief kartında ya da yeni kampanya formunda "İngilizce konuşanlara İngilizce metin gönder" açılır. Seed'deki kullanıcıların yaklaşık %10'unun dili İngilizce; örnek brief'in kitlesinde 291 kişiden 29'u.
- Model iki metni tek seferde yazar; içerik adımında "Türkçe" ve "İngilizce" sekmeleri görünür. Her metin aynı sınırlardan ve doğruluk kontrollerinden ayrı geçer (tarih ve son gün kontrolleri yalnızca Türkçede).
- Dili İngilizce olan alıcıya İngilizce metin gider (ad yoksa "Valued customer"; abonelikten çıkma satırı da İngilizce). Diğer herkes Türkçesini alır. İngilizce açık ama İngilizce metin yoksa onay beklenir.

**A/B varyantları:**
- "A/B testi: her dilde iki metin" açılırsa model her dilde aynı teklifi iki farklı biçimde yazar.
- Her dilin alıcıları kişiye göre sabit biçimde ikiye bölünür: aynı kişi SMS'te ve e-postada aynı metni alır.
- Dashboard'daki "Metin setleri" kartı her kolu ayrı sayar. Küçük kitlede kollar tam yarı yarıya olmayabilir; pay kartta görünür.
- Kazanan seçilmez (bkz. [Bilinen sınırlamalar](#bilinen-sınırlamalar)).

**Nasıl denenir:** İngilizce seçeneğini (ve isterseniz A/B'yi) açın, kitleyi ve içeriği üretin, "Önizle"de dili İngilizce olan bir alıcı seçin. Gönderimden sonra:

```bash
make psql
```

Açılan psql'de `SELECT variant, count(*) FROM messages WHERE campaign_id = '<id>' GROUP BY 1;` her setin mesajlarını sayar.

## Testler ve doğrulama

| Komut | Ne yapar |
|---|---|
| `make test` | Backend (gerçek Postgres, `-race`) ve frontend (Vitest) testleri; internetsiz bir Docker ağında, API key'siz. Yaklaşık 2–3 dk |
| `make lint` | golangci-lint, ESLint, vue-tsc, actionlint |
| `make smoke` | Çalışan yığının sağlığı (yukarıda) |
| `make api-smoke` | Örnek ve demo brief'i çalışan yığında nginx üzerinden API'ye koşar: sayılar referans SQL'le, onay, gönder, `completed`, send-check; sonda bütün seed'e gönderin ≤ 500 ms olduğu |
| `make e2e` | Tarayıcı testi (Playwright): örnek brief'i yeni kampanya sayfasından `Tamamlandı`'ya götürür; gönderim sırasında api yeniden başlatılır, dashboard kendiliğinden döner; sonra send-check |
| `make chaos` | Çalışan yığını bilerek bozar, her adımı send-check'le bitirir (aşağıda) |
| `make scale-check` | 100.000 kullanıcıyla ayrı bir yığında sayım ve kuyruğa alma süresi |
| `make verify` | Sırayla lint, test, yığın sağlığı, api-smoke ve tarayıcı testi; ilk hatada durur |

Test kapsamı:
- **Senaryolar:** architecture.md'deki 39 kayıp ve çift gönderim senaryosunun her birinin etiketli bir testi var. Worker'ı kill -9 gibi durduran ve bağlantıları kesen test altyapısı kullanılır (D26).
- **Uçtan uca:** örnek brief'in tam yığında uçtan uca testi var (R44).
- **Ortak vektörler:** Go ve Vitest aynı Türkçe metin vektörlerini kullanır.

**`make chaos` adımları:**
- **rate:** hatalar kapalı, iki worker, aynı anda iki kampanya. Kanal başına hiçbir 1 sn'de 100'den fazla istek yok; ortalama ≥ 80/sn.
- **kill-worker:** gönderimin yaklaşık %30'unda worker `kill -9` ile durdurulur ve yeniden başlar; uçuştaki mesajlar kira dolunca yeniden alınır.
- **provider-down:** sağlayıcı 30 sn durur; mesajlar tekrar denenerek tamamlanır.
- **db-down:** Postgres 20 sn durur; o sırada API 503 döner, sonra kendiliğinden toparlanır.
- **all-fail:** sağlayıcı her isteği reddeder; her mesaj 6. denemede `failed`, kampanya `completed_with_failures`, sonsuz tekrar yok.

**Son ölçümler** (2026-12-01; ayrıntı ve koşu numaraları [requirements.md §8](docs/requirements.md)'de):
- `make verify` 5/5 geçti; `make test` üç ardışık koşuda yeşil (30 Go paketi, 217 web testi).
- CI'da chaos: iki worker ve iki kampanyada kanal başına tepe 91/sn, ortalama 89,4/sn, sağlayıcının kendi 429'u 0. Kesinti ve çökme adımlarında kayıp ve çift 0.
- `make scale-check` (yerel arm64, 100.000 kullanıcı): bütün tabanın sayımı 0,96 sn (sınır 2 sn); 139.454 mesaj gönderden 0,36 sn sonra kuyruktaydı (sınır 30 sn).

**CI:** Her push ve PR'da yedi iş koşar: `make lint`, `make test`, compose smoke (`.env`'siz up, smoke, api-smoke ve sahte modele karşı smoke-live), tarayıcı testi, `make chaos`, `make image-scan` ve `make secrets-scan`.

## Ekran görüntüleri

Sayfa düzeni (D29):
- Üstte adım çubuğu (Brief → Kitle → İçerik → Onay → Gönderim).
- Solda üzerinde çalışılan adım, sağda gidecek kişi sayıları ve onayı bekleten engeller.
- İçerik yazılırken yanında SMS balonu ve e-posta kartı olarak görünür.
- Gönderim başlayınca dashboard sayfanın başına geçer.
- Arayüz sistemin açık ya da koyu temasını izler.

> **Ekran görüntüleri sahte modelle alınmıştır.** Kitle kuralı ve metinler mock-llm'in ürettiğidir; gerçek Claude'un çıktısı farklı olabilir.

| Kitle | İçerik |
|---|---|
| ![Kitle: kural ve kanal başına erişim](docs/img/02-kitle.png) | ![İçerik: akarak gelen ve doğrulanan metin](docs/img/03-icerik.png) |

| Onay | Gönderim |
|---|---|
| ![Onay](docs/img/04-onay.png) | ![Dashboard: tamamlanan gönderim](docs/img/05-gonderim.png) |

Telefon genişliğinde: [kampanya sayfası](docs/img/06-telefon-kampanya.png), [kampanya listesi](docs/img/07-telefon-liste.png). Yeni kampanya sayfası: [docs/img/01-yeni-kampanya.png](docs/img/01-yeni-kampanya.png). Görüntüler `make screenshots` ile aynı tarayıcı akışından üretilir.

## Bilinen sınırlamalar

- **Gerçek Claude API'siyle hiç denenmedi.** Geliştirme ortamında API key yoktu. Bütün testler, ekran görüntüleri ve ölçümler sahte modelle (mock-llm) alındı.
  - **Doğrulananlar:**
    - Giden istekler Messages API'nin dokümante biçimine uyuyor: golden request testleri ve mock-llm'in taklit ettiği 400 kuralları.
    - Akış olay dizisi, akış ortasında hata, `max_tokens` ve `refusal` ele alınıyor.
    - Retry, onarım ve zaman aşımları her hata sınıfında çalışıyor.
    - Çıktı ne olursa olsun doğrulayıcılardan geçiyor.
  - **Doğrulanamayanlar:**
    - gerçek modelin bu prompt'larla ürettiği kuralların ve metinlerin kalitesi;
    - gecikme ve token sayıları;
    - refusal fallback'in beta alanının API'de kabul edilip edilmediği (bu yüzden varsayılan kapalı).
  - Key'i olan [yukarıdaki](#llm-gerçek-model-ve-sahte-model) `make smoke-live` ile dener.
- **A/B'de kazanan seçilmiyor.** Sahte sağlayıcı açılma ve tıklama verisi üretmiyor; kollar yalnızca gönderildi, başarısız ve atlandı olarak sayılır. Kitle kişiye göre md5 ile bölünür. Küçük kitlede kollar birkaç puan sapabilir; bu sapma dashboard'da görünür.
- **"Gönderildi", sağlayıcının kabulüdür, teslim değil (D12).** Teslim raporu (webhook) yok.
- **Giriş ve rol yetkisi yok (D10).** Uygulama yalnızca 127.0.0.1'e açılır; CSRF ve DNS rebinding'e karşı Origin, Host ve `Idempotency-Key` kontrolleri var. Hazırlayan ve onaylayan ayrımı (dört göz) yok.
- **Sağlayıcı sahte; test ortamında veritabanımızı paylaşır.** Sahte sağlayıcı anahtar deposunu ve istek kaydını aynı Postgres'te, ayrı şemada tutar. `make chaos`'un db-down adımında sağlayıcı da kayıt yazamaz; o adımda istek sayısı karşılaştırılmaz.
- **Doğruluk kontrollerinin dil sınırı.** Tarih ve "son gün" kontrolleri yalnızca Türkçe ifadeleri tanır. Oran, tutar, bağlantı ve kupon kontrolleri iki dilde de çalışır. Yazıyla yazılmış sayılar tanınmaz.
- **Zamanlanmış gönderimin dakikliği ölçülmedi.** Worker saniyede bir kontrol eder. Testler saati ileri alarak çalışır; gerçek başlama sapması (hedef ±5 sn) ayrıca ölçülmedi.
- **Uyku ve saat sıçraması.** Docker'ın sanal makinesi askıya alınıp uyandığında (ör. dizüstünün kapağı kapanınca) veritabanı saati ileri atlar. O anda süren bir gönderimde hız sınırı aşılabilir ve bazı mesajlar 5 dk sınırını geçip başarısız olabilir. Bir kez gözlendi; normal çalışmada olmayan bir durum olduğu için düzeltilmedi.
- **Uzun sağlayıcı kesintisi:** Yaklaşık 50 sn'yi aşan bir kesintide (retry ufku 50–75 sn) mesajlar `failed(exhausted)` olur ve kendiliğinden yeniden kuyruğa girmez. Tekrar gönderim özelliği yok (architecture.md §10, K7).
- **Gerçek sağlayıcının idempotency'si:** Çift gönderimi önleyen son halka, sağlayıcının aynı anahtara ilk kabulünü tekrar etmesidir; sahte sağlayıcı bunu yapar. Bunu desteklemeyen gerçek bir sağlayıcıda zaman aşımından sonraki retry çift gönderebilir (D3, D4; K8).
- **Ortam varsayımları:**
  - İzin kontrolü ile gönderim arasında kısa bir yarış var (slot beklemesi kadar; normalde 1 sn'nin altında).
  - Postgres'te `fsync` ve `synchronous_commit` açık varsayılır.
  - Operatör tarafındaki çift teslim kontrol dışıdır.
  - Aynı kişinin farklı adresleri ayrı alıcı sayılır (K9).
- **İmaj taraması yalnızca zafiyetlere bakar.** Git geçmişi ve dosyalar gitleaks ile gizli bilgi için taranır; imajların içi gizli bilgi için taranmaz.
- **Çekirdek paketlerin test kapsamı:** segment %80, content %91, dispatch %80, llm %90; `jsonx` %69 (hedef %70).

## Geliştirme fırsatları

**Sektörde olup kapsam dışı bırakılanlar:**
- **Kendine test gönderimi:** Onaydan önce metnin pazarlamacının kendi telefonuna ve adresine gönderilmesi. Bugün yalnızca ekranda önizleme var.
- **Kişi başına sıklık sınırı:** Aynı kişiye belirli bir sürede en fazla N mesaj. Bugün iki ayrı kampanya aynı kişiye arka arkaya gidebilir.
- **Sessiz saatler:** Gece saatlerinde gönderimin ertelenmesi. Bugün gönderim, ya da planlanan an, saate bakmaz.
- **İYS ve SMS'teki ret talimatı:**
  - Türkiye'de ticari ileti için İleti Yönetim Sistemi'ne (İYS) kayıtlı izin ve SMS'te ücretsiz ret yolu gerekir.
  - Bugün izin seed'deki bir alandır; İYS sorgusu yok.
  - SMS'teki ret metni yalnızca isteğe bağlı sabit altbilgiyle (`SMS_FOOTER`) eklenebilir. E-postada abonelikten çıkma bağlantısı var; sayfa bir demo.
- **Türkçe karakterlerin SMS uzunluğuna etkisi:**
  - ş, ğ, ı gibi harfler içeren bir SMS gerçek operatörde UCS-2'ye düşer: parça başına 70 karakter (birleşik mesajda 67).
  - Bugün sınır 160 kod noktasıdır ve parça sayısı arayüzde yalnızca bilgi olarak gösterilir.
  - Maliyet hesabı, GSM-7'ye uygun yazım önerisi ya da parça sınırı yok.

**Yapılmayan bonuslar ve sonraki adımlar:**
- Gönderim sürerken kampanya iptali.
- Teslim raporu simülasyonu (webhook ile delivered/undelivered).
- LLM değerlendirme seti (golden brief'lerle doğruluk oranı).
- Rol bazlı yetki.
- A/B için açılma ve tıklama verisiyle kazanan seçimi.
- Gerçek bir sağlayıcı adaptörü.
- Akış denetiminin dördüncü grubundan kalanlar (D31): İngilizce binlik ayırıcı, içerik sorunlarının sayısına sınır ve benzerleri.
- **Ölçek:** Bugünkü tasarım tek Postgres ile kanal başına 100/sn hedefini karşılıyor. Milyonlarca kişi için kuyruğun bölümlenmesi ve hız sınırının dağıtık bir sayaca taşınması [architecture.md §9](docs/architecture.md)'da tartışılıyor.

## Ortam değişkenleri

Hepsi isteğe bağlıdır; boş değer compose'taki varsayılana düşer. Tam liste ve açıklamalar `.env.example`'da; kod bu listeyle birebir eşleşir (test).

| Değişken | Varsayılan | İş |
|---|---|---|
| `ANTHROPIC_API_KEY` | boş | Claude API key; boşsa sahte model |
| `LLM_PROVIDER` | `auto` | `auto`, `mock` ya da `claude` |
| `LLM_MODEL`, `LLM_EFFORT` | `claude-opus-5-5`, `low` | Model ve effort |
| `LLM_REFUSAL_FALLBACK` | `off` | Reddedilen isteği yedek modele verme (beta) |
| `LLM_RATE_PER_MINUTE` | `10` | İstemci başına dakikada LLM üretimi (0: sınırsız) |
| `MOCK_LLM_SCENARIO`, `MOCK_LLM_CHUNK_DELAY_MS` | `ok`, `80` | Sahte modelin varsayılan senaryosu ve akış hızı |
| `SEND_RATE_PER_SECOND` | `90` | Kanal başına saniyede en fazla gönderim (1–100) |
| `SMS_FOOTER` | boş | SMS'e eklenen sabit satır; 160'a sayılır |
| `PUBLIC_BASE_URL` | `http://127.0.0.1:8088` | Mesajlardaki bağlantıların adresi |
| `UNSUBSCRIBE_HMAC_KEY` | demo değeri | Abonelikten çıkma token'ının anahtarı |
| `MOCK_PROVIDER_*` | 5, 3, 1, `50-500`, 100, sabit tohum | Sahte sağlayıcının hataları, gecikmesi, sınırı ve tohumu |
| `WEB_PORT` | `8088` | Arayüzün host portu (yalnızca 127.0.0.1) |
| `MIGRATOR_DB_PASSWORD`, `APP_DB_PASSWORD`, `MOCK_DB_PASSWORD` | demo değerleri | Veritabanı rolleri (yalnızca iç ağ) |
| `SEED_USERS` | `5000` | Seed kullanıcı sayısı; değişince `make reset` |
| `LOG_LEVEL` | `info` | Log seviyesi |

## Komutlar

`make help` bütün hedefleri listeler.

| Komut | İş |
|---|---|
| `make up` / `make down` | Yığını başlatır (sağlıklı olana kadar bekler) / durdurur |
| `make ps` | Servislerin durumu |
| `make reset` | Yığını durdurur ve veritabanını siler |
| `make logs SERVICE=api` | Logları izler |
| `make psql` | Yönetici rolüyle psql |
| `make metrics` | api ve worker'ın `scc_` metrikleri |
| `make send-check CAMPAIGN=<id>` | Biten gönderimi sağlayıcının kayıtlarıyla karşılaştırır |
| `make provider-faults P5XX=40` | Sahte sağlayıcının hata oranlarını değiştirir |
| `make smoke-live` | Key varsa örnek brief'in kitle ve içerik adımlarını gerçek API'yle koşar |
| `make screenshots` | README ekran görüntülerini üretir |
| `make image-scan` | İmajları Trivy ile zafiyetlere karşı tarar |
| `make secrets-scan` | gitleaks: git geçmişi ve commit'lenebilecek dosyalar |

Test ve doğrulama komutları [yukarıda](#testler-ve-doğrulama).

## Repo düzeni

```
backend/   Go modülü: api, worker, migrate-seed (cmd/scc), mock-llm, mock-provider; internal/ paketleri
web/       Vue 3 + TypeScript arayüzü, nginx yapılandırması, e2e/ (Playwright)
scripts/   smoke, api-smoke, e2e, send-check, chaos, scale-check, smoke-live, image-scan, secrets-scan, verify, temiz klon kontrolü
docs/      mimari, API, gereksinimler, ekran görüntüleri
.claude/   Claude Code izin kuralları, hook'lar, skill'ler ve subagent'lar
ai-sessions/  Claude oturumlarının temizlenmiş dışa aktarımları
```

**Bağımlılık yönü** (backend/internal, test dışı kod; döngü yok):

```
api, worker  →  campaign  →  dispatch, llm  →  content, segment  →  jsonx, textx
api → llm, live, idem, llmprovider;  worker → idem;  llm → httpx;  dispatch, worker → provider → httpx;  her yerden → apperr, logx, metrics, ids
mockllm → llm, content, segment (yalnızca sahte modelin süreci)
```

Giriş noktaları (`cmd/scc`: api, worker, migrate-seed) yalnızca `config` üzerinden ortamı okur ve paketleri birbirine bağlar. Paketlerin sorumlulukları [CLAUDE.md](CLAUDE.md#dizin-haritası)'de.

## Claude ile geliştirme

Proje baştan sona Claude Code ile, fazlara bölünerek geliştirildi. Her fazın hedefini ve her kararı geliştirici verdi; faz kayıtları [requirements.md §8](docs/requirements.md)'de.
- **CLAUDE.md:** Projeye özgü kurallar, değişmez kurallar ve değişiklik tarifleri.
- **`.claude/`:**
  - **İzin kuralları:** `.env` okunamaz.
  - **Hook'lar:** `bash-guard` gizli bilgiyi basan komutları engeller; `commit-gate` commit'ten önce mesajı, taramayı, lint'i ve testi denetler.
  - **Skill'ler:** `verify`, `phase-close`, `ai-session-export`.
  - **Subagent'lar:** `code-reviewer`, `requirements-auditor`.
- **Oturum kayıtları:** [ai-sessions/](ai-sessions/README.md). Dışa aktarımlar commit'ten önce temizlenir; `make scrub-check` 0 bulgu ister.

## Geliştirme

Klonladıktan sonra bir kez:

```bash
make hooks
```

Bu komut git pre-commit hook'unu kurar: her commit'te staged dosyalar ve `ai-sessions/` gitleaks ile taranır (Docker'da). `make go-tidy` ve `make web-lock` bağımlılık kilit dosyalarını container içinde üretir.

Benim gözümden akış
Bir mesaj onaylandıktan sonra sırayla şu adımlardan geçiyor:

Önce kuyrukta sırasını bekliyor. Worker sırası gelen mesajları alıyor ve veritabanına "bunlar artık bende" diye not düşüyor. Bu notun bir süresi var: worker yolda çökerse süre doluyor ve mesajı başka bir worker devralıyor. Böylece hiçbir mesaj ortada kalmıyor.

Göndermeden hemen önce kullanıcının iznine bir kez daha bakılıyor. Kampanya onaylandıktan sonra biri abonelikten çıkmış olabilir; o kişiye mesaj gitmiyor.

Sonra mesaj gönderim sırasını alıyor. Kanal başına saniyede en fazla 90 mesaj gidebiliyor. Bu sıra, bütün worker'ların ortak kullandığı veritabanındaki bir sayaçtan veriliyor. Worker sayısını iki, üç ya da daha fazla yapsanız da sınır aşılmıyor.

Sırası gelince mesaj sağlayıcıya gönderiliyor. Her mesaj kendi kimliğini de yanında götürüyor. Aynı mesaj ikinci kez gelirse sağlayıcı bu kimlikten tanıyıp tekrar göndermiyor.

Bir şey ters giderse, örneğin sağlayıcı geçici bir hata verirse ya da "yavaşla" derse, mesaj biraz bekleyip yeniden deneniyor. Her denemede bekleme süresi uzuyor. Birkaç denemeden sonra hâlâ olmuyorsa mesaj başarısız sayılıyor.

*En riskli gördüğüm nokta:* Mesajı gönderdik, sağlayıcı da aldı, ama "aldım" cevabı bize hiç ulaşmadı. Örneğin bağlantı tam o anda koptu. Bizim taraf mesajın gidip gitmediğini bilemiyor ve tekrar deniyor. Kişiye mesajın iki kez gitmesini engelleyen tek şey, sağlayıcının o kimliği hatırlaması.

Bizim sahte sağlayıcımız kimliği hatırlıyor. Gerçek SMS sağlayıcılarının çoğu ise hatırlamıyor. Gerçek bir sağlayıcıya geçildiğinde müşteriye aynı mesaj iki kez gidebilir ve biz bunu kendi tarafımızda fark etmeyiz; ancak şikâyet gelince öğreniriz. O yüzden gerçek bir sağlayıcıya geçerken ilk bakacağım şey bu olurdu.
