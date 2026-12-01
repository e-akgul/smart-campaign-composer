# Ajan 45: general-purpose — Audit API and runtime risks

Başlangıç 2026-12-01 13:27:12 · model claude-opus-5-5 · ana oturumdaki çağrı `toolu_01FXLbuqpzsR4NxW4z3t4qSD`

## Görev · 2026-12-01 13:27:12

Read-only audit of the HTTP API and the runtime of the Smart Campaign Composer repo at ~/Desktop/case_study_claude. Do NOT edit any file and do NOT run make, docker or tests; reading files and grep are fine. Read CLAUDE.md, then DECISIONS.md D7, D9, D10, D13, D16–D19, D25 and docs/api.md to learn what is intended and what is an accepted cost ("Bedel").

Area: backend/internal/api (gate.go request gate, respond/error mapping, campaigns.go incl. the list status filter, schedule.go, approve/send, stats/events SSE, llm-calls, preview), backend/internal/idem (keys, replay, cleanup), backend/internal/httpx (server, shutdown, health), backend/internal/config, backend/internal/db, backend/internal/metrics, backend/internal/live hub as used by the api, cmd/scc main and graceful shutdown, compose.yaml, web/nginx config, scripts that users run (send-check, chaos, smoke).

Look for, with a concrete scenario each: requests that can crash a handler or return 500 for a user error; error envelopes that leak internals; idempotency gaps (replay with different body, key reuse across routes, cleanup deleting a key still in use, DELETE /schedule replay); If-Match/version races; SSE connections that never close, pile up, or keep DB connections (pool exhaustion), and what happens behind nginx timeouts; memory growth (unbounded lists such as /llm-calls with raw outputs, metrics label cardinality, idempotency table growth, hub maps); shutdown that drops in-flight work or hangs; health/readiness that lies; config defaults that conflict with docs; nginx buffering/timeouts vs the SSE content stream; anything a user would hit as an absurd or confusing response. Separate documented costs from new problems.

Report: a table ranked by severity (critical/high/medium/low) with file:line, the defect, a concrete scenario, your confidence (confirmed by reading / likely / possible), and whether it is new or a documented cost. Then short details for medium and above. Write the report in Turkish, plain and concise.

## Görev · 2026-12-01 13:27:12

<system-reminder>
Your final report is delivered through SubagentHandback: when your work is complete, call SubagentHandback({message: <your full report>}). The call ends your run, so make it your last step. Only a SubagentHandback call reaches your caller as your result; plain text you write at the end is not delivered. Do not also send the report with SendMessage: your caller would get it twice.
</system-reminder>

#### Yüklenen talimat: CLAUDE.md

````
# CLAUDE.md — Smart Campaign Composer

Pazarlamacının doğal dille yazdığı kampanya isteğini Claude ile hedef kitleye ve SMS/e-posta içeriğine çeviren, onaya sunan ve gönderimi canlı izleten sistem (Insider One case çalışması). Kaynaklar: [docs/case-brief.md](docs/case-brief.md) (case metni), [docs/requirements.md](docs/requirements.md) (R1–R61, Y1–Y25), [DECISIONS.md](DECISIONS.md) (D0–D26), [docs/architecture.md](docs/architecture.md).

## Çalışma kuralları

- İş fazlara bölünür; her fazın hedefini kullanıcı yazar. Fazın dışına çıkma.
- Bir faz ancak kullanıcı `/phase-close` çalıştırınca biter. Fazı kendiliğinden bitmiş ilan etme: "Faz N tamamlandı" deme, faz tag'i atma, faz kaydını kapatma. Kalanları ve durumu söyle; kapanışı kullanıcıya bırak.
- Kararları kullanıcı verir. Açık noktalarda bir öneri ve bir alternatif sun; yalnızca case metni ile kullanıcının beklentileri çeliştiğinde soru sor.
- Commit ve push yalnızca kullanıcı isteyince. Commit mesajı İngilizce ve yalnızca ASCII (R41); `commit-gate` hook'u bunu denetler.
- Gizli bilgi yazma: gerçek `.env` okunmaz (izin kuralı), log ve dışa aktarımlarda key, şifre, e-posta, telefon ve yerel yol bulunmaz (R50).
- Bir şeyin çalıştığını varsayma; komutla ya da testle göster.

## Bitti tanımı

Bir değişiklik ancak ikisi birden sağlanınca bitti sayılır:

1. **`/verify` yeşil:** lint, test, yığının sağlığı, API smoke testi ve tarayıcı testi geçer. Testi henüz yazılmamış bir adım "yok" görünebilir. Claude aynı betiği `make verify` ile çalıştırır; `/verify` skill'ini kullanıcı başlatır.
2. **Dokümanlar ve kararlar güncel:** değişikliğin dokunduğu her yer aynı değişiklikte güncellenir.
   - Davranış ya da tasarım değiştiyse: ilgili karar `DECISIONS.md`'de (yeni karar ya da revizyon, alternatifiyle) ve `docs/architecture.md`'de.
   - Komut, dizin ya da araç değiştiyse: README ve CLAUDE.md.
   - Gereksinim durumları (`docs/requirements.md`): faz kapanışında, kanıtla.

Biri eksikse "bitti" denmez; eksik olan açıkça söylenir.

## Dil kuralları (R41)

- Türkçe: README, DECISIONS.md, `docs/`, CLAUDE.md, skill ve subagent dosyaları, arayüz metinleri.
- İngilizce: kod, kod yorumları, loglar, commit mesajları, Makefile help, `.env.example` yorumları.
- API hataları makine kodu + İngilizce geliştirici mesajı döner; Türkçe metni arayüz üretir (Y24).

## Dizin haritası

```
backend/                 Go modülü (scc); Dockerfile bağlamı repo köküdür
  cmd/scc                api | worker | migrate-seed
  cmd/mock-provider      SMS/e-posta sağlayıcı taklidi
  cmd/mock-llm           Anthropic Messages API taklidi
  cmd/probe              distroless healthcheck istemcisi
  cmd/scrub, cmd/docscheck  geliştirici araçları (R50d, R49b)
  internal/config        env kayıt defteri: env'i okuyan tek yer
  internal/db            bağlantı bilgisi ve havuz; PG* ortam ayarları sıfırlanır
  internal/httpx         sunucu, health, graceful shutdown, hata zarfı, Retry-After okuma
  internal/logx          slog kurulumu; kimlik bilgisi ve kişisel veri maskeleme (R36e)
  internal/api           istek kapısı (Host, Origin, JSON, Idempotency-Key, gövde sınırı), kampanya uçları, SSE
  internal/worker        worker: genişletme (200 ms), dağıtım döngüleri, planlanan gönderimleri başlatma ve finalizer (1 sn), idempotency temizliği (60 sn), HTTP yüzeyi
  internal/apperr        hata kodu kayıt defteri ve HTTP durumları (Y24)
  internal/jsonx         ham bayt kontrolleri, JSON Schema doğrulaması, Claude'a giden şemanın ayıklanması, akan JSON'dan metin alanları (FieldStream)
  internal/segment       segment.v1: alan kayıt defteri, doğrulayıcı, derleyici (parametreli SQL), sayım
  internal/content       içerik: şablon ve değişkenler, tek geçişli render, en kötü durum ve sınırlar, R12 doğruluk uyarıları, abonelik bağlantısı, gönderilecek mesajın render'ı (Message)
  internal/campaign      kampanya durum makinesi, CAS'lı depo, servis; kitle ve içerik üretimi, önizleme, hazır olma, onay, gönder, zamanlanmış gönderim (Schedule, StartDue; D28), genişletme (Expand), finalizer
  internal/dispatch      gönderim hattı: kitleyi dondurma (Freeze) ve kuyruğa alma (Enqueue), mesaj durum makinesi, kiralama, hazırlık, GCRA slotları ve slot zamanlarının DB saatinden worker saatine eşlenmesi (clock.go), worker'ın yerel temposu, D4 sınıflandırma ve backoff, token'lı sonuç ve deneme yazımı, belirsiz sonuç sorgusu
  internal/provider      worker'ın sağlayıcı istemcisi (yalnızca mock-provider adresi; yanıt sınırı, kendiliğinden yeniden gönderim kapalı)
  internal/metrics       Prometheus serileri: worker'ın gönderim sayaçları ve kuyruk gauge'ları, api'nin LLM ve HTTP serileri (D25)
  internal/idem, live, ids  Idempotency-Key kayıtları ve temizliği; durum anlık görüntüleri (kanal hızları dahil) ve SSE hub'ı; UUID üretimi
  internal/mockprovider  mock sağlayıcı: rezervasyon, deterministik hatalar, kendi hız sınırı, durum ve inceleme uçları
  internal/mockllm       mock-llm: gerçek API'nin istek denetimleri, JSON ve SSE yanıtları, Türkçe kitle ve içerik beyni, `[mock:<senaryo>]` senaryoları
  internal/llmprovider   LLM sağlayıcı seçimi (auto | mock | claude)
  internal/llm           Messages API istemcisi (Go SDK v2; ortamdan okumaz), adım döngüsü (retry, onarım, ≤ 5 çağrı), akışlı çağrı ve zamanlayıcıları (stream.go), prompts/
  internal/textx         NFC, rune sayımı, Türkçe harf katlama (FoldKey), SMS kodlama bilgisi
  internal/dbadmin       advisory lock, roller, DB yetkileri
  internal/migrations    goose SQL migration'ları (embed)
  internal/seed          deterministik seed (yalnızca tamsayı) ve zaman kaydırma
  internal/migrateseed   tek seferlik kurulum işi
  internal/devtools      scrub ve docscheck paketleri
  internal/testdb        test başına şablondan klon veritabanı; seed'li şablon (Seeded), saat ileri sarma (Advance, FastForward)
  internal/testkit       yalnızca testler: örnek ve demo brief'leri, referans SQL'i, süreç içi yığın (StartStack; worker ve mock-provider'la StartFullStack; `Proxied` ile kesilebilir TCP proxy ve worker'ı kill -9 gibi durduran `Crash`), `/metrics` okuyucu (Scrape), send-check sorgusu (send_check.sql), ortak yardımcılar
  internal/policy        repo politika testleri (compose, Dockerfile, env, dokümanlar, hook'lar, CI)
  internal/skeleton      süreç içi uçtan uca iskelet testi
  internal/e2e           R44: örnek brief'in uçtan uca testi (StartFullStack): kitle, içerik, onay, gönderim, send-check
web/                     Vue 3 + TS + Vite + Pinia; nginx yapılandırması web/nginx/
  src/text               karakter sayacı, en kötü durum uzunluğu ve SMS bilgisi (backend'deki textx ve content ile aynı kurallar)
  src/api                HTTP istemcisi (Idempotency-Key, If-Match, hata zarfı), yanıt tipleri, POST yanıtı SSE okuyucusu (sse.ts), yeniden bağlanan canlı durum akışı (live.ts)
  src/i18n               Türkçe hata ve uyarı metinleri, etiketler; kural metni kuraldan üretilir
  src/router             rotalar: liste, yeni kampanya, kampanya sayfası, abonelikten çıkma demo sayfası
  src/stores, src/views, src/components  Pinia store'ları, ekranlar, bileşenler
  src/shared             Go ve Vitest'in ortak test vektörleri (text-vectors.json)
  e2e/                   tarayıcı testi (Playwright; kendi package.json'ı ve imajı): örnek brief'ten Tamamlandı'ya tek senaryo; `make e2e`, `make screenshots` (D27)
scripts/                 smoke.sh, api-smoke.sh, e2e.sh, send-check.sh, chaos.sh, scale-check.sh, smoke-live.sh, image-scan.sh (+ image-scan/ istisnaları), verify.sh, clean-clone-check.sh, secrets-scan.sh
compose.yaml             yığın (proje scc); compose.test.yaml testler (proje scc-test)
.claude/                 izin kuralları, hook, skill ve subagent tanımları
.githooks/               git pre-commit: gitleaks taraması (make hooks ile kurulur)
.github/workflows/       CI: lint, make test, compose smoke, gizli bilgi taraması
ai-sessions/             temizlenmiş oturum kayıtları; .raw/ git dışı
```

## Komutlar

Host'ta yalnızca Docker ve make gerekir; Go ve Node gerekmez.

| Komut | İş |
|---|---|
| `make help` | Hedefleri listeler |
| `make ps` | Servislerin durumunu gösterir |
| `make up` / `make down` | Yığını başlatır (healthy olana kadar bekler) / durdurur |
| `make reset` | Yığını durdurur ve veritabanını siler; seed sürümü değişince gerekir |
| `make logs SERVICE=api` | Logları izler |
| `make test` | Backend (race, gerçek Postgres) ve frontend testleri; internetsiz test projesi |
| `make lint` | golangci-lint, ESLint, vue-tsc ve workflow'lar için actionlint (`make actionlint`) |
| `make smoke` | Çalışan yığını host'tan kontrol eder |
| `make api-smoke` | Örnek brief'i çalışan yığında nginx üzerinden API'ye koşar: sayılar referans SQL'le, onay, gönderim ve `completed`; ardından demo brief'le hız sınırı; sonda bütün seed'e gönderin ≤ 500 ms olduğu (R14a); hepsinde send-check |
| `make send-check CAMPAIGN=<id>` | Biten gönderimi sağlayıcının kayıtlarıyla karşılaştırır: dashboard'daki gönderildi = sağlayıcının kabulü, çift yok, sağlayıcının kendi 429'u yok. Kanal başına 1 sn'lik tepe değeri iki taraftan yazılır ve ikisi de ≤ 100 olmalı: isteğin worker'dan çıktığı an (`sent_1s`) ve sağlayıcıya varış (`peak_1s`). Bir çökmeden sonra `CRASH=1`, sağlayıcı ya da veritabanı kesintisinden sonra `OUTAGE=1`: istek ile deneme farkı nedeniyle bilgi olarak yazılır, kayıp ve çift kontrolleri kesin kalır |
| `make metrics` | Çalışan api ve worker'ın `scc_` metriklerini basar (iç ağ; seri listesi `docs/api.md`) |
| `make chaos [STEP=...]` | Çalışan yığını bilerek bozar: hız ölçümü (iki worker, iki kampanya), worker'ı öldürme, sağlayıcı ve veritabanı kesintisi, %100 hata; her adım send-check'le biter (D26) |
| `make provider-faults P5XX=40` | mock-provider'ı verilen hata yüzdeleriyle yeniden oluşturur (P5XX, P429, PTIMEOUT); verilmeyen varsayılana döner |
| `make scale-check` | 100.000 kullanıcılık ayrı bir compose projesinde sayım ve kuyruğa alma sürelerini ölçer (R37b) |
| `make image-scan` | Yığının imajlarını Trivy ile tarar (ağ gerekir): düzeltmesi olan CRITICAL bulguda kırmızı, HIGH'lar listelenir; kabul edilen istisnalar gerekçeleriyle `scripts/image-scan/<servis>.ignore`'da (R36a) |
| `make smoke-live` | Key varsa örnek brief'in kitle ve içerik adımlarını gerçek Claude API'siyle koşar, her çağrıyı raporlar (R28f); key yoksa 2 ile çıkar. Mock'a karşı kuru koşu: `SMOKE_LIVE_DRY_RUN=1` |
| `make e2e` | Tarayıcı testi (Playwright) çalışan yığında: örnek brief'i yeni kampanya sayfasından Tamamlandı'ya götürür, gönderim sırasında api'yi yeniden başlatır, sonra send-check |
| `make screenshots` | Aynı akıştan README ekran görüntülerini `docs/img/`'e yazar (1280 ve 390 px; sahte modelle) |
| `make verify` | Faz sonu doğrulaması (`/verify`): lint, test, yığın sağlığı, API smoke, tarayıcı testi; ilk hatada durur |
| `make docs-check` / `make scrub-check` | Dokümandaki make hedefleri / ai-sessions taraması |
| `make hooks` | Klona git pre-commit hook'unu kurar (gitleaks, Docker'da) |
| `make secrets-scan` | gitleaks: git geçmişi ve commit'lenebilecek bütün dosyalar, `ai-sessions/` dahil |
| `make go-tidy` / `make web-lock` | `go.sum` / `package-lock.json`'ları (web ve web/e2e) container içinde üretir |
| `make psql` | Yönetici rolüyle psql |

## Değişmez kurallar

Her değişiklikte geçerlidir; bir kuralı bozan değişiklik bitmiş sayılmaz. Faz kapanışında code-reviewer bunları denetler.

**Veri ve akış**

- **LLM çıktısı doğrulanmadan kullanılmaz (R30, D5, D6).** Her yanıt önce şema doğrulamasından, sonra içerik doğrulayıcılarından geçer. Geçemeyen çıktı onarım döngüsüne (R25) ya da "yorumlanamadı" sonucuna gider; tahminle tamamlanmaz. Çıktı yalnızca veridir: hiçbir alanı SQL, şablon ya da kod olarak çalıştırılmaz. Kullanıcının elle yaptığı düzenlemeler de aynı doğrulayıcılardan geçer.
- **Segment yalnızca derleyiciyle SQL'e çevrilir (D5, R36c).** Derleyici kayıt defterindeki SQL parçalarını üretir; her değer bağlı parametredir (`$1`, `$2`; `as_of` dahil). LLM'den ya da kullanıcıdan gelen bir değer SQL metnine `fmt.Sprintf` ya da birleştirmeyle girmez (SQL kuran paketlerde `fmt.Sprint*` lint hatasıdır); tablo ve sütun adları beyaz listeden gelir. Sayım ve kuyruğa alma aynı koşul üreticisini kullanır. Bunun dışındaki bütün SQL de parametrelidir.
- **Gönder kitleyle büyümez (R14a, D24).** Gönder isteği durumu değiştirir ve kitleyi kanal başına tek satırlık bir listeye dondurur (`send_audiences`). Mesaj satırlarını worker'ın genişletmesi oluşturur. İstek yolunda kişi başına satır yazılmaz.
- **Kampanya ve mesaj durumları yalnızca durum makinesiyle değişir (D8).** Her geçiş, geçiş tablosundaki bir satıra karşılık gelir ve tek bir koşullu (CAS) `UPDATE` ile yapılır. Kullanıcı eylemlerinde koşul kampanya sürümüdür (`If-Match`); sistem geçişlerinde kira token'ı ya da durum koşuludur. `status` sütununa makinenin dışından `UPDATE` yazılmaz (`TestStatusWritesOnlyInStateMachines`: yalnızca `internal/campaign` ve `internal/dispatch`). Önce okuyup sonra ayrı bir sorguyla yazmak yarış koşuludur.
- **LLM metni ve alıcı verisi arayüzde escape edilmeden basılmaz (R30b).** Vue'da yalnızca metin interpolasyonu kullanılır; `v-html`, `innerHTML` ya da `insertAdjacentHTML` yoktur. ESLint'in `vue/no-v-html` kuralı hata verir.

**Karakter limitleri ve Türkçe metin (R8, R9, Y4, D5, D15)**

- **Birim:** NFC'ye normalleştirilmiş, render edilmiş metnin Unicode kod noktası (rune) sayısı. Sınırlar: SMS ≤ 160, e-posta konusu 1–80, gövde ≤ 5.000. Kişiselleştirmede sınır render edilmiş metne uygulanır; onayda şablon, hedef kitledeki en uzun değerle render edilerek kontrol edilir.
- **Neden NFC:** "ş" NFC'de tek kod noktasıdır (U+015F), NFD'de iki (`s` + U+0327). Normalleştirilmeden sayılırsa aynı metin farklı uzunluk verir. Bu yüzden bütün metin girdileri girişte NFC'ye çevrilir.
- **Neden rune:** Go'da `len("ş")` 2 döner (bayt), JS'te `"🌸".length` 2 döner (UTF-16 birimi); ikisi de sayım için kullanılmaz. Go'da `utf8.RuneCountInString`, JS'te `[...s].length` kullanılır; kırpma da rune sınırında yapılır. Frontend sayacı ile backend doğrulayıcı aynı test vektörlerini kullanır.
- **Kod noktası her zaman ekranda görülen tek "harf" değildir:** 🇹🇷 iki kod noktası, birleşik emojiler (ZWJ dizileri) daha fazlası sayılır. Bu bilinçli: case'teki "karakter"in karşılığı kod noktasıdır (Y4).
- **Büyük/küçük harf:** Dönüşüm Türkçe kurallarla, açık eşlemeyle yapılır (İ↔i, I↔ı); eşleştirme anahtarı `textx.FoldKey`'dir. Go'da `strings.ToLower`, `ToUpper` ve `EqualFold`, JS'te `toLowerCase()` ve `toUpperCase()` kullanılmaz; ikisi de lint hatasıdır. Nedeni: standart kurallar Türkçe değil.
  - Go'da `strings.ToUpper("i")` "İ" yerine "I", `strings.ToLower("I")` "ı" yerine "i" üretir.
  - Go'da `strings.EqualFold("İ", "i")` false döner.
  - JS'te `"İ".toLowerCase()` "i̇" üretir (`i` + birleşik nokta, iki kod noktası).

  Bunlar hem eşleşmeyi hem sayımı bozar.
- **Kırpma:** Boşluk kümesi iki tarafta aynıdır: Go'da `textx.TrimSpace` (`unicode.IsSpace`), JS'te `trimSpace` (`src/text/count`); ortak vektörler sınar. JS'in `trim()`'i U+FEFF'yi kırpar, U+0085'i kırpmaz; ESLint hatasıdır.
- **GSM-7/UCS-2:** Kodlama ve SMS parça sayısı yalnızca bilgidir. ş, ğ ya da ı içeren bir SMS gerçek operatörde UCS-2'ye düşer (parça başına 70 karakter). Bu, 160 sınırını değiştirmez; arayüzde parça sayısı olarak gösterilir (R8e).

**Testler**

- **Testler gerçek ağa çıkmaz (R27b, D9).** `make test` internetsiz `sandbox` ağında koşar. LLM ve sağlayıcı yerine mock'lar kullanılır; test projesinde API key yoktur. `TestSandboxHasNoEgress` bunu doğrular. Gerçek Claude'a giden bir deneme `make test`'in parçası olamaz.

**Çalışma ortamı (D16, D17)**

- Host'a yalnızca `web` yayınlanır, yalnızca `127.0.0.1`'e. Postgres ve diğer servislerin portu yok.
- Ağlar: `core` internetsiz (bütün servisler); `edge` yalnızca web ve api. Worker gerçek bir sağlayıcıya ulaşamaz.
- DB rolleri: `scc_migrator` (DDL, yalnızca migrate-seed), `scc_app` (api, worker), `scc_mock` (yalnızca `mock_provider` şeması). Zaman kararları `clock.app_now()` ile verilir (D9).
- Env yalnızca `internal/config` üzerinden okunur; `os.Getenv` başka yerde lint hatasıdır.
- Her harici imaj index digest'iyle sabittir; `platform:` kullanılmaz.

## Değişiklik tarifleri

**Yeni ortam değişkeni**
1. `backend/internal/config/config.go` kayıt defterine ekle: ad, varsayılan, secret mi, okuyan servisler, açıklama.
2. compose.yaml'da yalnızca okuyan servislerin `environment:` bölümüne `${AD:-varsayılan}` olarak ekle.
3. `.env.example`'a boş değerle ve İngilizce yorumla ekle.
4. `make test`: `internal/policy` eşleşme testleri üçünü karşılaştırır.

**Yeni migration**
1. `backend/internal/migrations/0000N_ad.sql`, `-- +goose Up` ile; yalnızca ileri. Fonksiyon gövdelerini `StatementBegin/End` ile sar.
2. Yetkileri açıkça ver (varsayılan yetki yok). `backend/internal/dbadmin/dbadmin_test.go` içindeki yetki matrisine yeni tabloyu ekle; eklenmezse test kırılır.
3. Seed verisini değiştiriyorsan `seed.Version`'ı artır, altın digest'i güncelle; mevcut volume için `make reset` gerekir.

**Yeni segment alanı**
1. `backend/internal/segment/registry.go`'ya alanı, tipini ve operatörlerini ekle; `schema.go`'ya şema dalını, `compile.go`'ya SQL parçasını (değerler yalnızca `b.Arg`) yaz.
2. Doğrulama, derleme ("SQL'de değer yok") ve gerekiyorsa referans sayım testlerini genişlet.
3. Arayüzde `web/src/i18n/tr.ts`'teki `conditionText`'e Türkçe satırı ekle.
4. `docs/api.md` (PUT /segment) ve DECISIONS D5'i güncelle.

**Yeni API hata kodu**
1. `backend/internal/apperr` kayıt defterine kodu ve HTTP durumunu ekle (alan kodu ise `FieldCodes`'a).
2. `docs/api.md` hata tablosuna ve `web/src/i18n/errors.ts`'e Türkçe metni ekle; `TestErrorCodesDocumented` üçünü karşılaştırır.

**Yeni prompt sürümü**
1. `backend/internal/llm/prompts/<adım>.vN.txt` yeni dosya olarak eklenir; eski sürüm değişmez (`llm_calls` her çağrıyı sürümüyle anar).
2. `llm` paketine sürüm sabitini ekle, adımı (`campaign.SegmentStep` ya da `campaign.ContentStep`) ona geçir. Giden isteği segmentte golden request testi (`TestGoldenSegmentRequest`), içerikte `TestContentRequestCarriesToneAndNoPersonalData` doğrular. Yayımlarken özetini `TestPublishedPromptsDoNotChange`'e ekle.

**Yeni mock-llm senaryosu**
1. `backend/internal/mockllm/mockllm.go`: `Scenarios` listesine ve `plan`'a ekle (içerik metni `content.go`'daki beyinde); plan hem JSON hem SSE olarak yazılır, yanıt ve hata gerçek API'nin biçiminde olur.
2. Döngü davranışını `internal/llm/runner_test.go`'da (akışlıysa `stream_test.go`), uç davranışını `internal/api/segment_test.go`'da ya da `content_test.go`'da sına; `docs/api.md` ve README'deki listeyi güncelle.

**Yeni doğruluk kontrolü (R12)**
1. `backend/internal/content/facts.go`: çıkarıcıyı Türkçe katlanmış metinde çalışan bir düzenli ifadeyle ve normalleştirilmiş anahtarla ekle; aynı değerin her yazımı aynı anahtarı vermeli. Sıra önemli: önce gelen çıkarıcı bulduğunu maskeler ("%12.5" tarih sayılmaz).
2. `warnings.go`: türü bir uyarı koduna bağla (`codeOf`, `WarningCodes`).
3. `web/src/i18n/tr.ts`'teki `contentWarningText`'e Türkçe satırı, `docs/api.md`'deki "İçerik uyarıları" tablosuna kodu ekle; `TestContentWarningsDocumented` üçünü karşılaştırır.
4. Her yazım için brief'te var ve yok fikstürü (`TestFactsNotInTheBrief`); örnek brief'te uyarı 0 kalmalı (`TestSampleBriefHasNoFalseAlarm`). Yeni yanlış alarm riskini D22'nin "Bedel" maddesine yaz.

**Yeni mesaj durumu, eylemi ya da nedeni**
1. `backend/internal/dispatch/state.go`: geçiş tablosuna satırı ekle. SQL kaynak ve hedef durumları tablodan alır (`sources`, `Target`); sonuç yazımı (`Apply`) yalnızca `resultAction`'daki hedefleri yazar.
2. Durum ya da neden veritabanının listesinde yoksa (`messages` tablosunun `status` ve `reason` CHECK'leri, 00003) yeni bir migration'la genişlet.
3. `TestMessageWritesFollowTheTable`'ı genişlet. Yeni neden arayüzde görünecekse `web/src/i18n/tr.ts`'teki `failureLabels` ya da `excludedLabels`'a Türkçe etiketini, `docs/api.md`'deki `/stats` neden listesine kodu ekle.
4. architecture §5 mesaj tablosunu ve D8'i güncelle.

**Yeni mock-provider hatası**
1. `backend/internal/mockprovider/mockprovider.go`: `Fault` sabiti; yüzdeyle mi üretilecek (`Roll`) yoksa yalnızca senaryolu testlerde mi (`Plan`), karar ver. Handler'da yanıtını ve `request_log` sonucunu yaz. Sonuç yeni bir değerse `request_log.outcome` CHECK'ini (00004) migration'la genişlet.
2. Ayarlanabilir olacaksa "Yeni ortam değişkeni" tarifini uygula ve README'deki mock ayarlarına ekle.
3. Hatanın kendisini `provider_test.go`'da, worker'ın onu nasıl sınıfladığını (D4) `worker_test.go`'da sına; D21'e yaz. Yeni bir 429 türü send-check'in "kendi 429'u" sayısına (`rate_limited`) karışmamalı (D24).

**Yeni metrik**
1. `backend/internal/metrics/metrics.go`'a seriyi ekle; olay sayacını yalnızca yazım commit olduktan sonra artır (D12, D25), etiketleri sınırlı kümelerden al (kanal, durum, kod; kimlik ya da metin değil).
2. `docs/api.md`'deki "Metrics" tablosuna satırı ekle; `TestMetricsAreDocumented` ikisini karşılaştırır.
3. Sayacı DB'yle karşılaştıran testi genişlet (`TestWorkerMetricsMatchTheDatabase` ya da `TestLLMMetricsMatchTheCallRecords`).

**Yeni kayıp ya da çift gönderim senaryosu**
1. `docs/architecture.md` §10'a `| Snn |` satırını ekle.
2. Senaryoyu sınayan testi yaz; yorumunun ilk etiketine kimliği koy (`// Snn, R..: …`). Çökme ve kesinti için `testkit.FullOptions.Proxied`, `Worker.Crash`, `StartWorker`, `RestartAPI` ve `Proxy.Cut/Restore` (D26).
3. `TestEveryScenarioHasATest` etiketsiz kimliği listeler.

**Yeni make hedefi**
1. Makefile'a `hedef: ## İngilizce açıklama` biçiminde ekle (GNU Make 3.81 uyumlu: `.ONESHELL`, `$(file)`, `!=` yok).
2. Dokümanda geçiyorsa `make docs-check` doğrular.

## Testler

- Ağ kuralı için: Değişmez kurallar → Testler. Testlere özel parolalar sabit metindir. DB testleri sandbox dışında atlanır, içinde zorunludur.
- Sahte key ve kişisel veriler testlerde çalışma anında üretilir; literal yazma (commit-gate taraması ve GitHub push koruması). Kod yorumlarındaki örneklerde yer tutucu kullan (`<value>`, `/Users/<name>`).

## AI araçları (R48)

| Araç | Tür ve tetiklenme | Amaç | Nasıl doğrulanır | Son doğrulama |
|---|---|---|---|---|
| `.env` izin kuralları | `permissions.deny`: `Read(//**/.env)`, `Edit(//**/.env)` | Claude'un dosya araçları `.env`'i okuyamaz, yazamaz, düzenleyemez; key oturum kayıtlarına girmez | `.env` için Read, Write ve Edit reddedilir | 2026-11-29: canlı oturumda kökte ve `backend/`'de Read, Write ve Edit reddedildi |
| `bash-guard` | PreToolUse hook (Bash), her komutta; `onFailure: block` | `.env`'i adıyla ya da nokta globuyla okuyan, kökten `grep -r`/`rg -uu` yapan, `.env` değerlerini basan (`docker compose config`, `docker inspect`, `env`, `printenv`) ve pre-commit taramasını atlayan (`--no-verify`, `-n`, `core.hooksPath`, `.githooks/` silme) komutları engeller | `TestBashGuard` (`make test`): 77 alt test, engellenen ve izin verilen komutlar | 2026-11-29: test host'ta (BWK awk 20200816) ve sandbox'ta (mawk) geçti; canlı oturumda `cat .env`, `grep -r … .`, `docker compose config`, `--no-verify`, `-n` ve `core.hooksPath` denemeleri engellendi |
| `commit-gate` | PreToolUse hook (Bash); betik yalnızca `git commit` içeren komutlarda çalışır; `onFailure: block` | Commit'i engeller: ASCII olmayan mesaj (R41), `.env` (R51b), scrub bulgusu (R50d), docs-check hatası (R49b); kod değiştiyse kırmızı `make lint test`. bash-guard'ın engellediği komutta yavaş kontrollere girmez. Fail-closed: girdi okunamazsa ya da 1.100 sn'lik bütçe dolarsa engeller | `TestCommitGate` (`make test`): 15 örnek girdi | 2026-11-29: test sandbox'ta (perl) ve host'ta (jq) geçti; canlı oturumda Türkçe mesajlı ve `--no-verify`'lı dry-run engellendi |
| `ai-session-export` | Skill; `/ai-session-export <faz> <konu>` ile kullanıcı çağırır | Ham dışa aktarımı temizler, `ai-sessions/`'a ekler, listeyi günceller | `make scrub-check` 0 bulgu | Bekliyor: henüz koşmadı; oturum kayıtları teslimden önce (Faz 6) dışa aktarılacak |
| `phase-close` | Skill; `/phase-close <faz>` ile kullanıcı çağırır | Kanıt toplar (`make verify` dahil), denetim çalıştırır, §8 kaydı ve Durum taslağı; commit, temiz klon kontrolü, tag ve push onayla | Kayıt ve tag oluşur; temiz klon kontrolü tag'lenen commit'te geçer | 2026-11-30: ikinci koşu Faz 4 kapanışı (ilki Faz 3, 2026-11-29); temiz klon kontrolü kapanış commit'inde (`f7dcfd7`) geçti; kanıtlar ve durumlar requirements.md §8'de |
| `verify` | Skill; `/verify` ile kullanıcı çağırır; Claude Code'un yerleşik `/verify`'ının yerine geçer | Faz sonu doğrulaması: `make lint`, `make test`, yığın (`make up`, her servisin health durumu, `make smoke`), örnek brief'le API smoke (`scripts/api-smoke.sh`; yoksa "yok"), tarayıcı testi (`scripts/e2e.sh`; yoksa "yok"). İlk hatada durur, hatayı gösterir; sonucu kısa tabloyla raporlar | `TestVerifyScript` (sahte make ve docker ile 6 senaryo), `TestSkillFrontmatter`, `TestVerifySkill` | 2026-11-30: Faz 4 kapanışında `make verify` 4/4: lint 64 sn, test 85 sn, yığın 8 sn, api-smoke 139 sn (örnek brief, demo brief ve bütün seed, üçünde send-check) |
| `requirements-auditor` | Subagent; yalnızca Read, Grep, Glob | Fazın R satırlarını sohbet bağlamı olmadan kanıtla denetler | Çıktı tablosu; kaydında komut yok | 2026-11-30: üç koşu. İskelet sonrası 37 alt kriter (bulgular D17 revizyonunda); Faz 3 kapanışında 13 gereksinim (bulgular D16 revizyonunda ve §8 kaydında); Faz 4 kapanışında fazın R kimlikleri, alt madde düzeyinde (sonuçlar §8'in Durum tablosunda) |
| `code-reviewer` | Subagent; yalnızca Read, Grep, Glob; Faz 4'ten itibaren `phase-close` içinde çağrılır | Fazın değişen kodunu yedi maddelik listeyle inceler: rune ile sayım (R8, Y4), parametreli segment SQL'i (R36c, D5), LLM çıktısının doğrulanması ve escape'i (R30), idempotency ve sürüm kontrolleri (R33, D13), Retry-After (R17, Y11), loglarda kişisel veri (R36e), zayıflatılmış testler (R43e). Bulguları önem sırasıyla dosya:satır vererek raporlar; düzeltme yapmaz | `TestAgentFrontmatter` (alanlar ve salt okunur araçlar), `TestCodeReviewerChecklist` | 2026-11-30: Faz 4'te her kilometre taşının commit'inden önce koştu (M2, M3, M4). M4'te 62 dosyada 14 bulgu; asenkron genişletmede ayrı bir koşuda 8 bulgu; kapanışta fazın 181 kod dosyasında kritik ve yüksek bulgu yok: 2 orta, 8 düşük. Bulgular doğrulanıp kullanıcıya sunuldu; seçilenler önce kırmızı testle düzeltildi, kalan düşükler Faz 5'te |

## Gizli bilgi katmanları (D18)

Amaç: API key ne oturum kayıtlarına (`ai-sessions/`) ne repoya girer. Her katman bir öncekinin kaçırdığını yakalar:

1. **İzin kuralları** (`.claude/settings.json`): dosya araçları `.env`'e erişemez. `./.env` yerine `//**/.env` kullanılır: `./` oturumun o anki dizinine göre çözülür ve `cd backend` sonrası kökteki `.env`'i kapsamaz. `Write(...)` kuralı yazılmaz; doküman gereği eşleşmez, `Read` ve `Edit` kuralları Write'ı da kapsar.
2. **bash-guard**: izin kurallarının göremediği Bash yollarını keser (`grep -r pattern .`, betikler, `docker compose config`). Metin kontrolüdür; dosya adını kendisi kuran bir betiği göremez.
3. **commit-gate**: Claude'un commit'lerinde scrub, docs-check, lint ve test.
4. **git pre-commit** (`.githooks/pre-commit`, `make hooks`): bütün commit'lerde gitleaks; staged dosyalar ve her seferinde `ai-sessions/`'ın tamamı. Docker yoksa commit'i reddeder.
5. **CI** (`.github/workflows/ci.yml`): her push ve PR'da `make secrets-scan` (git geçmişi dahil), lint, test ve smoke. Yerel hook'lar atlansa bile kırmızı olur.

Bilinen sınırlar:
- Katman 1 ve 2 metin ve yol eşleştirmesidir; işletim sistemi düzeyinde değildir. Tam kapsama için Claude Code sandbox'ı açılmalıdır (D18'de öneri; karar kullanıcının).
- bash-guard, metinde `.env` geçen her komutu engeller. Kodda `.env` aramak için noktayı kaçır (`grep -n '\.env' dosya`); `.env.example` serbesttir.
- Git takma adlarını (alias) ve betik içinden yapılan commit'leri commit-gate tanımaz; pre-commit hook'u yine çalışır.
- `.githooks/pre-commit` dosya araçlarıyla değiştirilebilir; bunu engellemek için `Edit(/.githooks/**)` deny kuralı eklenebilir (şu an yok, bakım için).
- requirements-auditor komut çalıştıramaz; bu oturumda yapılıp repoda kaydı olmayan ölçümleri göremez. Kanıtlar bu yüzden faz kaydına (requirements.md §8) yazılır.
- Projedeki her subagent yalnızca Read, Grep ve Glob kullanır (`TestAgentFrontmatter`); Bash verilmez, çünkü Bash ile dosya değiştirilebilir. Bu yüzden değişen dosyaların listesi görev mesajıyla verilir.
- Subagent'lar CLAUDE.md'yi oturumun başındaki hâliyle görür. Oturum içinde değişen bir kural geçerli olacaksa görev mesajında tekrar yazılır.
- Projedeki her skill `disable-model-invocation: true` taşır (`TestSkillFrontmatter`). Claude Code, Claude'un çağırabildiği `verify` adlı bir skill bulursa Claude'a her commit'ten önce onu çalıştırmasını söyler. Burada bu davranış bilerek kapalıdır: doğrulama yığını başlatır ve dakikalar sürer; commit'lerde lint ve testi commit-gate koşar.
````

#### Yüklenen talimat: MEMORY.md

```
- [User decides, phased work](user-decides-phased-analysis.md) — recommend + give an alternative, ask only on case-vs-expectation contradictions, stay in the phase
- [Dev environment quirks](dev-env-quirks.md) — Docker DNS needs --dns 8.8.8.8 for go mod tidy; bash-guard blocks dot-glob/env-name/API-key-variable text; hidden browser pane needs resize_window; browser tool misnames labelled checkboxes; Vitest unhandled errors fail make test; CI runner ~3x slower than the Mac; faz-4 branch and tag share a name (use full refs)
- [Milestone workflow](milestone-workflow.md) — tests red first, code-reviewer before commit, user picks fixes, push the phase branch (dev/faz-5), report CI
```

### Araç çağrısı: Bash

```
{
 "command": "ls backend/internal/api backend/internal/idem backend/internal/httpx backend/internal/live backend/internal/db backend/internal/config backend/internal/metrics backend/cmd/scc web/nginx scripts && wc -l backend/internal/api/*.go backend/internal/idem/*.go backend/internal/httpx/*.go backend/internal/live/*.go backend/cmd/scc/*.go | sort -n | tail -40 && grep -n '^## D\\|^### D' DECISIONS.md | head -60",
 "description": "List audit area files and decision headings"
}
```

#### Araç sonucu

```
backend/cmd/scc:
main.go

backend/internal/api:
api.go
api_test.go
approve_test.go
campaigns.go
content.go
content_test.go
gate.go
languages_test.go
llm_calls_test.go
llm_errors_test.go
logs_test.go
metrics_test.go
outage_test.go
ratelimit.go
ratelimit_internal_test.go
ratelimit_test.go
respond.go
scenarios_test.go
schedule.go
schedule_test.go
segment_test.go

backend/internal/config:
config.go
config_test.go

backend/internal/db:
db.go
db_test.go

backend/internal/httpx:
httpx.go
httpx_test.go
retryafter.go
retryafter_test.go

backend/internal/idem:
idem.go
idem_test.go

backend/internal/live:
live.go
live_test.go
rates_test.go

backend/internal/metrics:
metrics.go

scripts:
api-smoke.sh
chaos.sh
clean-clone-check.sh
e2e.sh
image-scan
image-scan.sh
scale-check.sh
secrets-scan.sh
send-check.sh
smoke-live.sh
smoke.sh
verify.sh

web/nginx:
nginx.conf
      35 backend/internal/httpx/retryafter.go
      39 backend/internal/httpx/retryafter_test.go
      52 backend/internal/live/rates_test.go
      58 backend/internal/api/llm_calls_test.go
      60 backend/internal/live/live_test.go
      61 backend/internal/api/outage_test.go
      67 backend/internal/api/ratelimit_internal_test.go
      71 backend/internal/api/ratelimit_test.go
      92 backend/internal/api/schedule.go
      99 backend/internal/api/metrics_test.go
     107 backend/internal/api/llm_errors_test.go
     119 backend/internal/idem/idem.go
     120 backend/internal/api/respond.go
     122 backend/internal/api/logs_test.go
     124 backend/internal/idem/idem_test.go
     144 backend/internal/api/scenarios_test.go
     161 backend/internal/api/gate.go
     161 backend/internal/api/ratelimit.go
     176 backend/internal/api/api.go
     181 backend/internal/httpx/httpx.go
     183 backend/internal/httpx/httpx_test.go
     214 backend/cmd/scc/main.go
     255 backend/internal/api/content.go
     282 backend/internal/live/live.go
     284 backend/internal/api/languages_test.go
     424 backend/internal/api/campaigns.go
     447 backend/internal/api/api_test.go
     451 backend/internal/api/schedule_test.go
     532 backend/internal/api/approve_test.go
     579 backend/internal/api/content_test.go
     580 backend/internal/api/segment_test.go
    6280 total
48:## D0 — Mimari seçeneği
69:## D1 — Kuyruk
99:## D2 — Kanal başına global 100/sn (birden çok worker olsa bile)
158:## D3 — Çift gönderimin önlenmesi
188:## D4 — Retry'ın uygulanması
226:## D5 — Segment kuralının temsili
268:## D6 — LLM çağrı akışı, streaming ve mock/Claude geçişi
309:## D7 — Canlı güncelleme
336:## D8 — Kampanya ve mesaj durum makineleri
379:## D9 — `make test` nerede koşar
413:## D10 — Uygulama içi yetki kapsamı
439:## D11 — Seed'deki kullanıcı alanları
472:## D12 — Gönderim durumunun anlamı
494:## D13 — Tekrarlanan istekler ve eşzamanlı düzenleme
545:## D14 — Teknoloji yığını
586:## D15 — Faz 1'den kalan noktalar
608:## D16 — Çalışma zamanı sınırları: portlar, ağlar, veritabanı rolleri ve secret'lar
660:## D17 — Faz 3 iskeleti: imajlar, araçlar, seed ve test düzeni
706:## D18 — Gizli bilgi korumaları ve CI
738:## D19 — API sözleşmesi ve istek kapısı
766:## D20 — LLM istemcisi ve çalıştırma döngüsü
792:## D21 — mock-llm ve api-smoke
820:## D22 — İçerik ve doğruluk kontrolleri
846:## D23 — Akışlı içerik üretimi
865:## D24 — Gönderim hattı, dashboard'daki iki hız ve iki kontrol
903:## D25 — Gözlem: metrics ve loglar
925:## D26 — Dayanıklılık testleri: çökme ve kesinti
949:## D27 — Tarayıcıda uçtan uca test (R57)
971:## D28 — Zamanlanmış gönderim (bonus)
996:## D29 — Arayüz düzeni ve görsel sistem
1028:## D30 — Metin setleri: kullanıcının diline göre içerik ve A/B varyantları (bonus, R54, R53)
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 309,336p DECISIONS.md && sed -n 379,438p DECISIONS.md && sed -n 494,545p DECISIONS.md && sed -n 608,766p DECISIONS.md && sed -n 903,925p DECISIONS.md",
 "description": "Read relevant decisions"
}
```

#### Araç sonucu

```
<persisted-output>
Output too large (40.3KB). Full output saved to: ~/.claude/projects/-Users-<kullanici>-Desktop-case-study-claude/5e0b3c44-c337-419f-84a1-1c1c5db697b2/tool-results/byjzdatk1.txt

Preview (first 2KB):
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
...
</persisted-output>

[Tam çıktı, byjzdatk1.txt:]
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
- **Durum:** Kabul (2026-11-28; 2026-11-30'da Faz 4'te revize edildi).

## D8 — Kampanya ve mesaj durum makineleri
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
  - **Bonus:** Playwright, compose yığınına karşı tarayıcı E2E koşar (R57); hedefi eklendiğinde Makefile'a `e2e` adıyla girer.
- **Gerekçe:** Değerlendiricide yalnızca Docker ve make yeter; dış ağ yasağı ağ düzeyinde garanti edilir; sonuçlar tekrarlanabilir.
  - (b) değerlendiriciye ek kurulum yükler.
  - (c) konteyner içinden Docker soketi ister.
- **Bedel:** İlk koşuda imaj build süresi (önbellek volume'leri yardımcı olur).
- **Revizyon (2026-11-29, bağımsız inceleme):** Önceki metindeki "sahte saat" Go'daydı; ama zaman kararları SQL'de verildiği için Postgres'in saatini ilerletemezdi (B2). Tek zaman kaynağı `app_now()` oldu.
- **İlgili:** R27, R43, R44, R45, R57, Y22.
- **Revizyon (2026-12-01, Faz 5): istisna.** LLM üretimine istemci başına hız sınırı (D19) api sürecinin kendi saatiyle çalışır. Sınır veritabanında saklanmaz ve testleri saati dışarıdan verir; zaman sıçraması ancak bir istemcinin birkaç saniyelik hakkını değiştirir. Bunun dışındaki her zaman kararı `app_now()` ile verilir.
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi).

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
  - Kimlik doğrulama olmadığı için herhangi bir web sayfası localhost'a POST atabilir (drive-by CSRF). Bu yüzden veri değiştiren her istek `application/json` ve `Idempotency-Key` başlığını zorunlu tutar. Bu, CORS ön kontrolünü (preflight) zorlar; yabancı origin'ler reddedilir. Kayıtlı yanıtın tekrarı yalnızca oluşturma, onay ve gönderde yapılır (D13).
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
    - `Idempotency-Key` veri değiştiren her istekte zorunludur; CSRF koruması da buna dayanır (D10). Kayıtlı yanıtın tekrarı yalnızca oluşturma, onay ve gönderde yapılır. Düzenlemelerde tekrarlanan istek eski `If-Match` ile gelir ve 409 alır; ikinci bir etki oluşmaz.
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

## D14 — Teknoloji yığını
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
| Seed telefonları | `+90 500 0xx xx xx` bloğu | Gerçek operatör blokları | Resmî kurgusal blok bulunamadı. Abone kısmı 0 ile başladığı için kullanımda olmadığı varsayılır; bu bir varsayım, doğrulama değil. Hiçbir mesaj gerçek numaraya gitmez |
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
  - CI: GitHub Actions, `ubuntu-24.04` (amd64). `actions/checkout` commit SHA'sıyla sabit, token salt okunur, gizli bilgi kullanılmaz. Dört iş: lint (actionlint dahil), `make test`, `make up` + `make smoke`, `make secrets-scan`.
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
  - **(c) Claude Code sandbox'ı (kullanıcı kararı, Faz 5 planının 12. kararı):** Kapalı kalır. Faz 5'in Docker ağırlıklı işiyle (Docker soketi, ağ) çakışır. Katman 1 ve 2'nin metin eşleştirmesi olması bilinen sınır olarak CLAUDE.md'de yazılı.
- **Durum:** Kabul (2026-11-29; kullanıcı isteğiyle, Faz 3 içinde).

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
- **Durum:** Kabul (2026-11-30; Faz 4 planıyla onaylandı).

## D20 — LLM istemcisi ve çalıştırma döngüsü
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
- **Durum:** Kabul (2026-12-01; Faz 5 planının 5. kararı).

---

## D26 — Dayanıklılık testleri: çökme ve kesinti

```

### Araç çağrısı: Read

```
{
 "file_path": "~/.claude/projects/-Users-<kullanici>-Desktop-case-study-claude/5e0b3c44-c337-419f-84a1-1c1c5db697b2/tool-results/byjzdatk1.txt"
}
```

#### Araç sonucu

```
1	## D7 — Canlı güncelleme
2	
3	- **Bağlam:** Dashboard sayfa yenilenmeden ≤ 2 sn içinde güncellenmeli. Bağlantı koparsa kendiliğinden toparlanmalı; sayılar her an tutarlı olmalı (R20). İçerik de akarak gelmeli (R7).
4	- **Seçenekler:**
5	  - (a) SSE;
6	  - (b) WebSocket;
7	  - (c) istemcinin 1–2 sn'de bir yoklaması;
8	  - (d) NOTIFY ile delta olayları.
9	- **Karar:** (a).
10	  - Kampanya başına bir hub her 500 ms'de tek bir toplu sorgu çalıştırır. Tek sorgu tek bir MVCC anlık görüntüsü gördüğü için R20c toplamı her zaman tutar.
11	  - Sıra numaralı tam anlık görüntüler gönderilir; yeniden bağlanma yeniden eşitlemedir.
12	  - 15 sn'de bir heartbeat; `X-Accel-Buffering: no`.
13	  - İçerik üretimi EventSource ile değil POST + `fetch` ile yapılır, çünkü EventSource'un otomatik yeniden bağlanması ücretli bir LLM çağrısını yeniden başlatırdı.
14	  - Backend yeniden başlarken proxy 502 döner ve tarayıcının EventSource'u 200 dışı yanıtta yeniden bağlanmayı bırakır. Bu yüzden küçük bir sarmalayıcı backoff ile yeniden bağlanır.
15	- **Gerekçe:** Tek yönlü akış için en sade standart. Anlık görüntü olayları tutarlılığı ve yeniden bağlanmayı kendiliğinden sağlar.
16	  - (b) çift yön gerektirmeyen bir iş için proxy ve yeniden bağlanma zahmeti getirir.
17	  - (c) LLM akışı için yine stream gerektirir.
18	  - (d) kopma sonrası olay kaçırabilir.
19	- **Bedel:** En fazla 500 ms gecikme; HTTP/1.1'de tarayıcı başına 6 bağlantı sınırı.
20	- **Revizyon (2026-11-30, Faz 4):** Akışın ayrıntıları.
21	  - Olay adı `snapshot`, olay kimliği akışın sıra numarasıdır. Bağlanınca güncel anlık görüntü hemen, sonra yalnızca değişince gelir.
22	  - `retry: 1000`; 15 sn'de bir `: ping`.
23	  - Sunucu kapanırken açık akışları hemen kapatır (`httpx.StreamContext`). Yoksa açık bir akış kapanışı 10 sn tutuyor, süreç 1 koduyla çıkıyordu (`TestShutdownEndsOpenStreams`).
24	- **Revizyon (2026-11-30, Faz 4 M4):** Anlık görüntü kanal başına iki hız taşır: `sent_per_s` (son 5 sn'deki kabuller / 5) ve `requests_per_s` (`send_attempts`'ten sağlayıcı istekleri, tekrarlar dahil; deneme yanıt gelince kaydedildiği için pencere 1 sn geriden biter). Ayrıca `attempts` ve `throttled` (429 sayısı); hepsi tek ifadede okunur (R20c). Tarayıcı istemcisi her hatada kaynağı kapatıp 0,5, 1, en fazla 2 sn sonra yeniden açar ve son gördüğü sırayı unutur: sıra, kampanyanın paylaşılan akışına aittir; akış kapanıp yeniden açılınca baştan başlayabilir, ilk olay her zaman tam anlık görüntüdür.
25	- **İlgili:** R7, R20, R21, R39.
26	- **Durum:** Kabul (2026-11-28; 2026-11-30'da Faz 4'te revize edildi).
27	
28	## D8 — Kampanya ve mesaj durum makineleri
29	## D9 — `make test` nerede koşar
30	
31	- **Bağlam:**
32	  - Testler tek komutla koşmalı (R43); ön koşul yalnızca Docker + make (Y22).
33	  - Testlerde Anthropic'e ağ çağrısı olmamalı (R27b).
34	  - Olumsuz senaryolar tekrarlanabilir olmalı (R45).
35	- **Seçenekler:**
36	  - (a) yalnızca konteynerlerde;
37	  - (b) ana makinede Go/Node;
38	  - (c) testcontainers.
39	- **Karar:** (a). Testler portu dışarı açılmayan ayrı bir compose projesinde koşar.
40	  - **Altyapı:** Postgres tmpfs'te. Go modülleri imaja gömülür. `internal: true` ağ Anthropic'i erişilemez kılar.
41	  - **Backend:** `go test -race ./...` gerçek Postgres'e karşı koşar.
42	    - api, worker ve iki mock süreç içinde başlatılır (httptest).
43	    - "Çökme", kirası olan bir worker'ı bırakmak demektir.
44	    - Paralel paketlerin her biri, migration'ları uygulanmış bir şablondan kopyalanan kendi DB'sini alır.
45	  - **Zaman kaynağı:** Zamana bağlı her karar (kira, backoff, `Retry-After`, GCRA, mock rezervasyonu) tek bir SQL fonksiyonundan okunur: `app_now()`.
46	    - Fonksiyon `now()` artı bir ofset döner. Üretimde ofset 0'dır; testler ofset satırını güncelleyerek zamanı ileri sarar. Kira dolumu, backoff ve kesinti testleri gerçek süreyi beklemez (R43f).
47	    - Fonksiyon `STABLE`'dır, bu yüzden zamanı gelen mesaj sorgusunda indeks koşulu olarak kullanılabilir. `VOLATILE` olan `clock_timestamp()` indeks koşulunda kullanılamaz. Kiralama ve slot ayırtma tek ifadelik transaction'lar olduğu için `now()` ifadenin başlangıç zamanıdır. Satır kilidi beklemesi gönderimi yalnızca geciktirir, öne almaz.
48	    - Gerçek zamanda yalnızca hız testleri (R15) koşar. Go tarafındaki süreler (HTTP zaman aşımı, kapanma süresi) testte yapılandırmayla kısaltılır.
49	    - Alternatif: süreleri env ile 1/30 ölçeklemek. Daha basittir, ama testler yine gerçek zamanda bekler ve zamanlamaya duyarlı kalır.
50	  - **Frontend:** Vitest + `vue-tsc`.
51	  - **Ortak test vektörleri:** Karakter sayımı ve render için tek bir JSON dosyasını Go ve Vitest birlikte kullanır.
52	  - **Deterministik hatalar:** Mock hataları paylaşılan bir rastgele akıştan değil `H(seed, anahtar, deneme)`'den türetilir; goroutine sırası sonucu değiştirmez.
53	  - **Bonus:** Playwright, compose yığınına karşı tarayıcı E2E koşar (R57); hedefi eklendiğinde Makefile'a `e2e` adıyla girer.
54	- **Gerekçe:** Değerlendiricide yalnızca Docker ve make yeter; dış ağ yasağı ağ düzeyinde garanti edilir; sonuçlar tekrarlanabilir.
55	  - (b) değerlendiriciye ek kurulum yükler.
56	  - (c) konteyner içinden Docker soketi ister.
57	- **Bedel:** İlk koşuda imaj build süresi (önbellek volume'leri yardımcı olur).
58	- **Revizyon (2026-11-29, bağımsız inceleme):** Önceki metindeki "sahte saat" Go'daydı; ama zaman kararları SQL'de verildiği için Postgres'in saatini ilerletemezdi (B2). Tek zaman kaynağı `app_now()` oldu.
59	- **İlgili:** R27, R43, R44, R45, R57, Y22.
60	- **Revizyon (2026-12-01, Faz 5): istisna.** LLM üretimine istemci başına hız sınırı (D19) api sürecinin kendi saatiyle çalışır. Sınır veritabanında saklanmaz ve testleri saati dışarıdan verir; zaman sıçraması ancak bir istemcinin birkaç saniyelik hakkını değiştirir. Bunun dışındaki her zaman kararı `app_now()` ile verilir.
61	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi).
62	
63	## D10 — Uygulama içi yetki kapsamı
64	
65	- **Bağlam:** "Kullanıcı izinleri" alıcıların kanal izni olarak yorumlandı; uygulama girişi MVP dışı (Y1). Yine de yerel servis kötüye kullanılmamalı (R36).
66	- **Seçenekler:**
67	  - (a) giriş yok + localhost sınırı + CSRF ve DNS rebinding koruması;
68	  - (b) statik API token;
69	  - (c) roller ve dört göz onayı olan giriş (R60);
70	  - (d) OIDC.
71	- **Karar:** (a).
72	  - Bir middleware sabit bir aktör (`demo-operator`) ekler ve onaylara yazar; R60 için kanca burasıdır.
73	  - Portlar yalnızca `127.0.0.1`'e açılır, SPA aynı origin'de, CORS izin listesiyle. Hangi portun açıldığı, ağ ayrımı ve veritabanı rolleri D16'da.
74	  - Kimlik doğrulama olmadığı için herhangi bir web sayfası localhost'a POST atabilir (drive-by CSRF). Bu yüzden veri değiştiren her istek `application/json` ve `Idempotency-Key` başlığını zorunlu tutar. Bu, CORS ön kontrolünü (preflight) zorlar; yabancı origin'ler reddedilir. Kayıtlı yanıtın tekrarı yalnızca oluşturma, onay ve gönderde yapılır (D13).
75	  - Host başlığı izin listesi DNS rebinding'i engeller.
76	- **Gerekçe:** Yerel demoda güvenlik kazandırmayan karmaşıklıktan kaçınılır; gerçek bir saldırı yolu (CSRF) yine de kapanır.
77	  - (b) frontend'e gömülmek zorunda olduğu için sahte güvenlik.
78	  - (c) bonus olarak kalır (R60).
79	  - (d) bu kapsam için gereksiz.
80	- **Bedel:** Gerçek hesap verebilirlik yok; dışa açık bir ortamda bu hâliyle kullanılamaz. README'de açıkça yazılır.
81	- **Revizyon (2026-11-29, bağımsız inceleme):** `Idempotency-Key` D10'da tüm veri değiştiren isteklerde, D13'te yalnızca üç istekte zorunluydu; iki karar aynı tanıma bağlandı (B11).
82	- **Revizyon (2026-11-30, Faz 4):** CSRF korumasına `Origin` ve `Sec-Fetch-Site` eklendi. Veri değiştiren bir istekte `Origin` varsa isteğin kendi origin'iyle, port dahil, aynı olmalı; `Sec-Fetch-Site` varsa `same-origin` (ya da `none`) olmalı.
83	  - nginx `Host`'u portuyla iletir (`$http_host`); aksi hâlde başka bir porttaki yerel bir uygulama da istek atabilirdi.
84	  - Host izin listesi ad düzeyindedir (port hariç): `localhost`, `127.0.0.1`, `::1`.
85	  - Alternatif: yalnızca ad düzeyinde `Origin` kontrolü. Aynı makinedeki başka porttan gelen istekleri ayıramazdı.
86	- **İlgili:** R36, R60, Y1.
87	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).
88	
89	## D13 — Tekrarlanan istekler ve eşzamanlı düzenleme
90	
91	- **Bağlam:**
92	  - Ağ tekrarları ve çift tıklama tek bir etki üretmeli.
93	  - İki sekmeden yapılan düzenlemeler birbirini sessizce ezmemeli.
94	  - Aynı anda tek üretim olmalı (R33).
95	- **Seçenekler:**
96	  - (a) DB'de idempotency kaydı + CAS + `If-Match` + üretim kirası;
97	  - (b) bellek içi mutex;
98	  - (c) Redis SETNX;
99	  - (d) son yazan kazanır.
100	- **Karar:** (a).
101	  - **Idempotency kaydı:**
102	    - `Idempotency-Key` veri değiştiren her istekte zorunludur; CSRF koruması da buna dayanır (D10). Kayıtlı yanıtın tekrarı yalnızca oluşturma, onay ve gönderde yapılır. Düzenlemelerde tekrarlanan istek eski `If-Match` ile gelir ve 409 alır; ikinci bir etki oluşmaz.
103	    - (kapsam, anahtar) birincil anahtarlı satır, istek özeti ve yanıtla birlikte, etkiyle aynı transaction'da yazılır.
104	    - Aynı anahtarla eşzamanlı gelen ikinci istek, ilki commit edene kadar bekler ve onun yanıtını tekrarlar; ilki geri alındıysa kendisi devam eder.
105	    - Aynı anahtar, farklı gövde → 422.
106	  - **Geçişler** her durumda CAS ile yapılır: 20 paralel gönder → bir 202, on dokuz 409.
107	  - **Düzenleme ve onay:**
108	    - Segment ve içerik düzenlemeleri değişmez sürüm oluşturur; brief ve kanal seti kampanya satırındadır. Hepsi `If-Match: <kampanya sürümü>` ister ve `campaigns.version`'ı artırır (D8).
109	    - LLM üretim istekleri (`POST …/segment`, `POST …/content`) de birer değişikliktir ve `If-Match` taşır. Sürüm, üretim kirası alınırken ve sonuç yazılırken kontrol edilir; arada değişiklik olduysa sonuç atılır ve 409 döner.
110	    - Segment koşullarının değerleri `PUT /api/campaigns/{id}/segment` ile düzeltilir; sonuç aynı doğrulayıcılardan geçer (R5c).
111	    - Onay ve gönder, kullanıcının gördüğü kampanya sürümünü taşır ve CAS bu sürümle yapılır. B sekmesinde düzenleme ya da yeniden onay yapılmışsa A sekmesinin eski onay ya da gönder isteği 409 alır (S5, S6).
112	    - Gönderde kitle oluşturma 0 satır üretirse transaction geri alınır ve 409 döner (R4e).
113	  - **Üretim:** Kira doluysa ikinci üretim isteği 409 alır.
114	  - **Arayüz:** Butonlar istek süresince pasif kalır.
115	- **Gerekçe:** Etkiyle anahtar kaydı arasında çökme olsa da anlam kesin kalır.
116	  - (b) birden çok API örneğinde çalışmaz.
117	  - (c) DB etkisiyle atomik değil.
118	  - (d) veri kaybettirir.
119	- **Bedel:** İstek başına bir satır ve 24 saatlik temizlik. Tek kampanya sürümü kullanıldığı için farklı bölümlerdeki eşzamanlı düzenlemeler de çakışır; bu bilinçli, çünkü onay tutarlı bir bütünü kilitler. Uzun bir üretimin sonucu, arada yapılan bir düzenleme yüzünden atılabilir; o çağrının LLM maliyeti boşa gider.
120	- **Revizyon (2026-11-29, bağımsız inceleme):**
121	  - `Idempotency-Key` tanımı D10 ile birleştirildi (B11).
122	  - Onay ve gönder kampanya sürümüyle CAS yapar; S5'teki ABA durumu kapandı (B5).
123	  - Segment düzenleme ucu ve boş kitle reddi eklendi (B9, B10).
124	- **Revizyon (2026-11-29, mimari genişletme):** LLM üretim istekleri de `If-Match` taşır; üretim sürerken yapılan bir değişiklik sonucu geçersiz kılar.
125	- **Revizyon (2026-11-30, Faz 4):**
126	  - Yalnızca 2xx yanıtlar saklanır. Hata etkiyle birlikte geri alınır ve anahtarı serbest bırakır; aynı anahtarla yeniden deneme başarılı olabilir.
127	  - Kapsam: yöntem ve yol (oluşturmada `POST /api/campaigns`).
128	  - Yanıt bayt olarak saklanır ve tekrarda bayt bayt döner.
129	  - Eşzamanlı aynı anahtarlı on istekten yalnızca biri etki üretir (`TestConcurrentDuplicatesProduceOneEffect`). Aynı sürümle gelen sekiz eşzamanlı düzenlemeden yalnızca biri geçer (`TestConcurrentEditsOneWins`).
130	- **Revizyon (2026-11-30, Faz 4 M4):** Onay ve gönder de kayıtlı yanıtı tekrar eder. Kapsam kampanya kimliğini içerir (`POST /api/campaigns/{id}/approve`); özet `If-Match`'i ve gövdeyi kapsar, aynı anahtarla başka sürüm ya da gövde 422 alır. Gönderin 202'si küçüktür (durum, sürüm, kanal başına kuyruğa alınan); arayüz ardından kampanyayı okur. Arayüz eylem başına bir anahtarı başarıya kadar tutar ve ağ hatasından sonra aynı anahtarla dener (R39b).
131	- **Revizyon (2026-12-01, Faz 5, M4 kod incelemesi): Arayüz aynı ilkelere uyar.**
132	  - **Sürüm çakışması:** "Tekrar dene" kampanyayı yeniden okur ve eski değerleri tutan düzeltme formunu kapatır; form segment kimliğine bağlıdır. Önceden form açık kalıyordu; sonraki kayıt yeni sürümle gidip öbür sekmenin kuralını, kullanıcı onu görmeden eziyordu (S7).
133	  - **Başarısız değer kaydı:** "Tekrar dene", formun o anki değerlerini kaydeder (önceden hatadan önceki kopyayı). Formdan vazgeçmek başarısız kaydı da bırakır. Kayıt sürerken ikinci tıklama bir şey yapmaz.
134	  - **Kampanya değişimi:** Bir kampanyanın işi sürerken (kitle üretimi, içerik akışı, kayıtlar) başka bir kampanya açılırsa, geç gelen yanıt yeni sayfaya yazılmaz ve yeni sayfa o işle meşgul görünmez. Sayfa yüklemeleri de sıralıdır: önce açılanın geç yanıtı sonrakinin yerini almaz.
135	  - **Onaylı kampanyada kaydedilmemiş içerik:** "Gönder" bekler ve nedenini söyler. Giden onaylanan metindir; ekranda başka bir metin dururken gönderilmemeli (R13).
136	  - **Testler:** `segment-generate.spec.ts` (çakışmada form kapanır, vazgeçince hata kalkar, güncel değerler gider, çift tıklamada tek PUT), `ui-gaps.spec.ts` (geç kitle yanıtı ve eski içerik akışı yeni sayfaya yazılmaz, onaylı kampanyada gönder bekler).
137	- **İlgili:** R4, R5, R33, R39.
138	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).
139	
140	## D14 — Teknoloji yığını
141	## D16 — Çalışma zamanı sınırları: portlar, ağlar, veritabanı rolleri ve secret'lar
142	
143	- **Bağlam:**
144	  - Uygulama girişi yok ve sınır yerel demo (D10). Yine de bir servisin yanlış yapılandırılması ya da ele geçirilmesi etkisini dar tutmalı.
145	  - Gerçek kimseye mesaj gitmemeli (R14d); key loglara, hata yanıtlarına ve frontend'e çıkmamalı (R28d).
146	  - Sistem `.env` olmadan da ayağa kalkmalı (R42a); gizli bilgi yalnızca env'den gelmeli (R36a).
147	- **Seçenekler:**
148	  - (a) katmanlı sınırlar: host'a tek açık port, internetsiz iç ağ, bileşen başına veritabanı rolü, servis başına secret;
149	  - (b) düz yapı: tek ağ, tek veritabanı rolü, tüm servislere ortak `env_file`, servis portlarının hepsi `127.0.0.1`'de açık;
150	  - (c) (a) ile aynı, ama `.env`'siz açılışta secret'lar ilk açılışta rastgele üretilip bir volume'de saklanır.
151	- **Karar:** (a).
152	  - **Portlar:** Host'a yalnızca `web` yayınlanır, yalnızca `127.0.0.1`'e; port env ile değişir (R42f). `api`, `worker`, mock'lar ve `postgres` yayınlanmaz. `/metrics`, `/healthz` ve mock inceleme uçlarına iç ağdan erişilir: testlerden ve `docker compose exec` ile.
153	  - **Ağlar:**
154	    - `core` (`internal: true`): bütün servisler; internete çıkış yok.
155	    - `edge`: yalnızca `web` ve `api`. `web` host portunu bu ağ üzerinden yayınlar; `api` Claude API'ye bu ağdan çıkar. İkisinin de internete çıkışı var; dışarıya istek atan kod yolu ise yalnızca `api`'de (Claude). nginx yalnızca `api`'ye proxy yapar.
156	    - Worker'ın ağında internet olmadığı için yanlış girilmiş bir sağlayıcı adresi bile gerçek bir servise ulaşamaz (R14d).
157	  - **Veritabanı rolleri:**
158	    - Migration rolü (`scc_migrator`): Postgres imajının kurduğu yönetici rol; DDL ve rol yönetimi. Yalnızca postgres ve migrate-seed bilir.
159	    - Uygulama rolü (`scc_app`; api, worker): `public` şemasında DML; `segment_versions`, `content_versions` ve `llm_calls`'ta yalnızca INSERT. Seed tablolarını yalnızca okur.
160	    - Mock rolü (`scc_mock`): yalnızca `mock_provider` şeması; uygulama tablolarının verisini okuyamaz ve yazamaz. Tablo adları `pg_catalog`'da her role açıktır.
161	    - İki rol de `clock.app_now()`'ı kullanır (`clock` şeması, D9).
162	  - **Secret'lar:** Her servise yalnızca gereken secret verilir; compose'ta servis başına `environment` kullanılır, ortak `env_file` kullanılmaz.
163	    - `ANTHROPIC_API_KEY` yalnızca `api`'de.
164	    - Abonelikten çıkma HMAC anahtarı (D15) `api` ve `worker`'da.
165	    - DB parolaları yalnızca o rolü kullanan serviste. Tek istisna migrate-seed: rolleri kurup parolalarını her çalışmada yeniden uyguladığı için uygulama ve mock parolalarını da bilir.
166	  - **`.env`'siz açılış (R42a):** Key yoksa mock-llm kullanılır. HMAC anahtarı ve DB parolaları için compose'ta açıkça "yalnızca yerel demo" diye adlandırılmış varsayılanlar bulunur. DB portu yayınlanmadığı ve tek açık port `127.0.0.1`'e bağlı olduğu için bu değerler host dışından kullanılamaz.
167	  - **Loglar ve imajlar:**
168	    - slog işleyicisi adında `authorization`, `password`, `secret`, `token` ya da API, HMAC, imzalama veya özel anahtar (`api_key`, `hmac_key` …) geçen alanları tümüyle gizler.
169	    - Adında `email`, `phone`, `msisdn`, `e164` ya da `recipient` geçen alanları, bu adı taşıyan grupların içindekiler dahil, maskeler: e-posta ilk harfini ve alan adını, telefon son iki hanesini korur (R36e).
170	    - Backend ve web build bağlamlarının ikisi de `.env` dosyalarını dışarıda bırakır; build argümanlarında secret yoktur.
171	- **Gerekçe:** Her sınır, bir yanlış yapılandırmanın ya da hatanın etkisini daraltır.
172	  - Worker'a gerçek bir adres girilse bile ağ çıkışı yoktur; mock-provider uygulama verisine erişemez; uygulama rolü değişmez sürümleri değiştiremez.
173	  - Tek açık port, kurulumdaki port çakışması riskini de (requirements.md §6) azaltır.
174	  - (b) daha basittir, ama bu korumaları yalnızca kod disiplinine bırakır.
175	  - (c) repoda hiç varsayılan bırakmaz; ama ilk açılışa bir adım ekler ve volume silinince abonelikten çıkma token'ları değişir.
176	- **Bedel:**
177	  - Compose dosyası iki ağ ve servis başına ortam değişkenleriyle uzar; migration'lar rolleri ve yetkileri de kurar.
178	  - Değerlendirici iç uçlara `docker compose exec` ile ulaşır; bu komutlar README'de yazılır.
179	  - Compose'taki demo varsayılanları gizli değildir; gizli bilgi taramasında (R36a) bilinçli istisna olarak kaydedilir.
180	- **Revizyon (2026-11-29, Faz 3 uygulaması):** Bağımsız plan incelemesi dört noktayı düzeltti; çıkış durumu ölçüldü.
181	  - "İnternete yalnızca api çıkar" yanlıştı: `web` de NAT'lı `edge` ağında. Ölçüm: worker ve mock-provider'dan çıkış yok; api ve web'den var. Web için masquerade'i kapalı ayrı bir ağ denendi; Docker Desktop'ta çıkışı engellemedi, bu yüzden alınmadı.
182	  - migrate-seed'in uygulama ve mock parolalarını bilmesi açık istisna olarak yazıldı.
183	  - Migration rolü adlandırıldı: `scc_migrator`, imajın yönetici rolü. Alternatif: init betiğiyle süper kullanıcı olmayan bir sahip rol.
184	  - Mock rolü için "göremez" yerine "verisini okuyamaz ve yazamaz" yazıldı.
185	- **Revizyon (2026-11-29, Faz 3 kapanış denetimi):** Maskeleme ve `.dockerignore` iddialarının kodda tam karşılığı yoktu.
186	  - `logx` telefon ve e-postayı maskelemiyordu; "adında `key` geçen" kuralı yalnızca API key'i kapsıyordu.
187	  - `web/.dockerignore` env dosyalarını dışarıda bırakmıyordu.
188	  - Kod karara uyduruldu ve testlendi (`TestPersonalDataIsMasked`, `TestMaskPersonal`, `TestDockerignoresKeepEnvFilesOut`).
189	- **Revizyon (2026-11-30, Faz 4 M4):** Worker `PUBLIC_BASE_URL` ve `UNSUBSCRIBE_HMAC_KEY`'i de okur: abonelik bağlantısı gönderimde render edilir; api ile worker'da farklı olurlarsa önizlemedeki bağlantı gidenden farklı olur. `SEND_RATE_PER_SECOND` worker ve api'de okunur (dashboard sınırı gösterir); 1–100 dışı değer başlangıç hatasıdır. Yeni tablolar `send_attempts` ve `send_audiences`: `scc_app` yalnızca SELECT ve INSERT.
190	- **İlgili:** R14, R28, R36, R42, Y1.
191	- **Durum:** Kabul (2026-11-29; aynı gün Faz 3 uygulaması ve kapanış denetimiyle revize edildi; 2026-11-30'da Faz 4'te revize edildi).
192	
193	## D17 — Faz 3 iskeleti: imajlar, araçlar, seed ve test düzeni
194	
195	- **Bağlam:** Faz 3'ün hedefi iş mantığı olmadan çalışan bir iskelet ve geliştirme araçları.
196	  - `docker compose up` `.env` olmadan çalışmalı (R42a); servisler healthcheck'lerle doğru sırada kalkmalı.
197	  - Seed tekrar çalıştırılabilir olmalı (R19b); Postgres host'ta 5432'yi işgal etmemeli.
198	  - İmajlar arm64 ve amd64'te çalışmalı; `make test` container içinde koşmalı (R43).
199	  - Plan, bu sohbeti görmeyen bir plan ajanının tasarımıyla karşılaştırılarak hazırlandı; uygulamada her madde ölçüldü.
200	- **Karar ve alternatifler:**
201	
202	| Konu | Karar | Alternatif | Neden |
203	|---|---|---|---|
204	| Backend imajları | Tek Dockerfile, birden çok hedef: `app` (`scc api`, `worker`, `migrate-seed`), `mock-provider`, `mock-llm`, `tools`, `test`, `lint` | Her servise ayrı Dockerfile | Tek Go derlemesi; mock kodu uygulama imajına girmez |
205	| Runtime imajı | distroless static, uid 65532; healthcheck'ler exec biçiminde `probe` binary'siyle | alpine + wget | Kabuk yok, saldırı yüzeyi küçük; `probe` iç kontroller için de kullanılır |
206	| Taban imajlar | Index digest'iyle sabit: golang 1.27.4-trixie, postgres 16.16-alpine3.24, node 26.13.1 (LTS), nginx 1.30.8-alpine3.24, golangci-lint v2.15.0 (binary'si kopyalanır) | Etiketle sabitleme | Index digest iki mimariyi de kapsar; `platform:` yok |
207	| Race testleri | Test aşaması glibc'li trixie üzerinde, hedef platformda; std ve bağımlılıklar `-race` ile imaja önceden derlenir | alpine (musl) | musl'de race detector sorunlu; bağımlılık katmanı yalnızca go.mod ile değişir, her kod değişikliğinde disk dolmaz |
208	| Çapraz derleme | Build aşaması `$BUILDPLATFORM`'da, CGO kapalı | Emülasyonla derleme | amd64 imajı arm64'te yerel hızla derlenir |
209	| TypeScript | 6.0.3 | 7.0 (Go ile yazılan yeni derleyici) | typescript-eslint yalnızca `< 6.1` destekliyor |
210	| nginx | Resmî imaj + kendi non-root yapılandırması; `resolver 127.0.0.11` ve değişkenli `proxy_pass` | `nginx-unprivileged` imajı; sabit upstream | unprivileged imaj geride (1.30.6). Ölçüm: api'nin IP'si değişince web yeniden başlatılmadan 1 sn içinde yeni api'ye ulaştı |
211	| Postgres yerel ayarı | `--locale=C` | Varsayılan | musl ile glibc arasında collation farkı olmaz; Türkçe harf katlama zaten Go'da (D5) |
212	| Zaman | `clock` şeması: `clock.app_clock` ve `clock.app_now()` | `public` şeması | Mock rolü `public`'e erişmeden saati kullanabilir |
213	| Seed kapsamı | Tam R19: 5.000 kullanıcı, 20 sabit uç durum, örnek brief kitlesi kanal başına 150–400 (ölçüm: SMS 192, e-posta 215) | Temel veri şimdi, uç durumlar Faz 4'te | Sonradan değişiklik seed sürümünü ve `make reset`'i gerektirir |
214	| Seed üreteci | Repodaki splitmix64; yalnızca tamsayı aritmetiği (olasılıklar tamsayı yüzde); altın SHA-256 testi; deterministik birincil anahtarlar | `math/rand`, kayan nokta | Kayan nokta arm64'te farklı yuvarlanabilir (FMA); veri iki mimaride aynı olmalı |
215	| Seed uyuşmazlığı | Sürüm, tohum ya da kullanıcı sayısı değişirse migrate-seed "`make reset`" hatasıyla durur | Otomatik yeniden yükleme | Kampanya verisini sessizce silmemek |
216	| Zaman kaydırma | Olaylar, `users.created_at` ve `anchor_at` birlikte kaydırılır; 1 sn altı fark yok sayılır | Yalnızca olaylar (D11) | Her satırın çapaya uzaklığı korunur |
217	| Seed telefonları | `+90 500 0xx xx xx` bloğu | Gerçek operatör blokları | Resmî kurgusal blok bulunamadı. Abone kısmı 0 ile başladığı için kullanımda olmadığı varsayılır; bu bir varsayım, doğrulama değil. Hiçbir mesaj gerçek numaraya gitmez |
218	| Env değişkenleri | Tek kayıt defteri (`internal/config`); başka paketlerde `os.Getenv` lint ile yasak | Her pakette doğrudan okuma | R49d makineyle denetlenir |
219	| R49d yorumu | `.env.example` = compose'un `${…}` ile okuduğu kullanıcı değişkenleri = kayıt defteri. Her Go servisinin `environment:` anahtarları = kayıt defterinde o servise ait olanlar | Kodun okuduğu her değişkeni `.env.example`'a yazmak | Compose'un kurduğu iç değerleri `.env`'de ayarlamak etkisiz olurdu |
220	| Test düzeni | Ayrı compose projesi, internetsiz `sandbox` ağı, tmpfs Postgres, testlere özel sabit parolalar; paket başına şablon veritabanı; rol yarışları için kısa yeniden deneme | Host'ta Go, testcontainers | Değerlendiricide yalnızca Docker ve make gerekir (Y22) |
221	| Politika testleri | compose, Dockerfile, Makefile, `.env.example`, dokümanlar ve `ai-sessions/` testle denetlenir | Yalnızca inceleme | D16 kuralları (tek port, ağlar, servis başına secret) kod incelemesine kalmaz |
222	| docs-check kapsamı | README, CLAUDE.md, DECISIONS.md, `ai-sessions/README.md`, `docs/` ve `.claude/`; gereksinim matrisi ve case metni hariç. Zorunlu bir doküman eksikse kontrol hata verir | Bütün markdown | Gereksinim matrisi ileri faz hedeflerini (ör. bonus E2E) planlar; talimat değildir |
223	| Web portu | `WEB_PORT` varsayılanı 8088 | 8080 | 8080, 3000 ve 5173 geliştirme makinelerinde sık dolu |
224	| Proxy kanıtı | `/api/` altındaki her bilinmeyen yol Go'dan JSON 404 döner; ek uç yok | `/api/status` | "Yalnızca health endpoint" kapsamı korunur |
225	
226	- **Bedel:**
227	  - Test imajı ilk derlemede büyüktür; Docker diski dar makinelerde temizlik gerekebilir.
228	  - Kendi paketlerimiz her `make test`'te yeniden derlenir.
229	  - Seed değişikliği `make reset` ister.
230	- **İlgili:** R19, R23, R27, R36, R42, R43, R49, R50, Y22; D9, D11, D14, D16.
231	- **Revizyon (2026-11-29, Faz 3 denetimi):** `requirements-auditor`'ın ilk koşusu kodun bu karardan saptığı yerleri buldu; kod karara uyduruldu.
232	  - Seed olasılıkları kayan noktalıydı; tamsayı yüzdeye çevrildi (seed sürümü 2). Altın digest darwin/arm64, linux/arm64 ve emülasyonlu linux/amd64'te aynı çıktı.
233	  - docs-check, `make test` içinde DECISIONS.md'yi görmüyordu: dosya test imajında yoktu ve eksik dosya sessizce atlanıyordu. Artık imajda; zorunlu doküman eksikse kontrol hata verir. Çok hedefli `make` satırlarında her hedef denetlenir.
234	  - commit-gate, zaman aşımında ve JSON ayrıştırıcı yokken commit'i geçiriyordu. Artık yavaş adımlar 1.100 sn'lik tek bir bütçeyi paylaşır; süre dolarsa ya da girdi okunamazsa commit engellenir. Karar yolları `TestCommitGate` ile sınanır.
235	  - pgx, URL'de olmayan ayarları `PG*` ortam değişkenlerinden okuyordu; bu ayarlar artık sıfırlanır (`TestConfigIgnoresPGEnvironment`).
236	  - Yeni testler: R19c (kaydırmadan sonra örnek brief aynı kitleyi bulur), R23b (DB geri gelince readiness kendiliğinden 200'e döner), `.gitignore`'un `.env` dosyalarını dışarıda tutması.
237	- **Durum:** Kabul (2026-11-29; Faz 3 planıyla onaylandı; aynı gün denetim bulgularıyla kod karara uyduruldu).
238	
239	## D18 — Gizli bilgi korumaları ve CI
240	
241	- **Bağlam:** `ai-sessions/` altındaki oturum kayıtları paylaşılacak (R50). Claude'un okuduğu ya da ekrana bastığı her şey bu kayıtlara girer; API key ne kayıtlara ne repoya girmeli (R51b). CI her push ve PR'da lint, test ve smoke testi koşmalı (R55). Kullanıcı isteği (2026-11-29): `.env` için Read/Edit deny kuralı; `.env` okuyan ya da `git commit --no-verify` ile pre-commit taramasını atlayan Bash komutlarını durduran bir PreToolUse hook'u; gitleaks pre-commit taraması (`ai-sessions/` dahil); GitHub Actions CI. Sözdizimi Claude Code dokümanından ve yayımlanmış ayar şemasından doğrulandı.
242	- **Seçenekler:**
243	  - (a) Katmanlı koruma: izin kuralları + bash-guard hook'u + commit-gate + git pre-commit hook'unda gitleaks (sabit Docker imajı) + CI.
244	  - (b) İzin kuralları ve pre-commit framework'ünün (pre-commit.com) gitleaks hook'u.
245	  - (c) Claude Code sandbox'ı: Bash komutlarında işletim sistemi düzeyinde okuma yasağı.
246	- **Karar:** (a).
247	  - İzin kuralları `Read(//**/.env)` ve `Edit(//**/.env)`. Dokümana göre `./path` oturumun o anki dizinine göre çözülür; bu oturumda dizin `backend/`'e kaydığında `./.env` kökü kapsamazdı. `Write(path)` kuralları eşleşmez; `Read` deny kuralı Write'ı da kapsar.
248	  - Hook'lar exec biçiminde (`command` + `args`) ve `onFailure: block`. Hook çökerse ya da zaman aşımına uğrarsa komut engellenir (Claude Code 2.1.295+; ortamdaki sürüm 2.1.330).
249	  - bash-guard her Bash komutunda çalışır; komutu kabuk gibi ayrıştırır (tırnaklar, `;`, `&&`, `$(...)`, `sh -c`) ve dört grup komutu engeller: `.env` okuma, kökten özyinelemeli arama, `.env` değerlerini basma, pre-commit taramasını atlama ya da kapatma.
250	  - gitleaks v8.30.1, index digest'iyle sabit; container `--network none` koşar, bulgular maskelenir. Pre-commit staged hâlleri ve her commit'te `ai-sessions/`'ın tamamını tarar. `make secrets-scan` git geçmişini ve commit'lenebilecek bütün dosyaları tarar.
251	  - CI: GitHub Actions, `ubuntu-24.04` (amd64). `actions/checkout` commit SHA'sıyla sabit, token salt okunur, gizli bilgi kullanılmaz. Dört iş: lint (actionlint dahil), `make test`, `make up` + `make smoke`, `make secrets-scan`.
252	- **Gerekçe:**
253	  - Doküman, deny kurallarının dosyayı adlandırmadan okuyan komutları (`grep -r pattern .`) ve dosyayı kendisi açan betikleri kapsamadığını yazıyor; bash-guard bu boşluğu daraltır.
254	  - (b)'deki pre-commit framework'ü host'ta Python ister (Y22) ve `SKIP=gitleaks` ile atlanabilir.
255	  - (c) en güçlü korumadır, ama her komutun çalışma biçimini değiştirir (Docker soketi, ağ izinleri). Ayrı bir karar olarak öneriliyor.
256	  - CI, GitHub runner'ları amd64 olduğu için native amd64 koşusunu da sağlar (R42a).
257	- **Bedel:**
258	  - bash-guard metinde `.env` geçen her komutu engeller; bunların bir kısmı yanlış alarmdır. `.env.example` ve kaçışlı `\.env` serbesttir.
259	  - Her commit Docker ister; Docker kapalıyken commit reddedilir.
260	  - CI imajları her koşuda sıfırdan derler (birkaç dakika).
261	- **Açık:** (c) sandbox önerisi kullanıcının kararını bekliyordu; Faz 5'te kapalı kalmasına karar verildi (aşağıdaki revizyon).
262	- **İlgili:** R27, R28, R41, R48, R50, R51, R55, Y22; D16, D17.
263	- **Revizyon (2026-12-01, Faz 5): imaj taraması (R36a) ve sandbox kararı.**
264	  - **Tarama:** `make image-scan` ve CI'daki `image scan` işi, yığının imajlarını Trivy 0.76.2 (digest'le sabit) ile tarar: compose'un derlediği backend ve web imajları ile sabitlenmiş postgres. İmaj tar'a kaydedilip salt okunur bağlanır; tarayıcıya Docker soketi verilmez. Düzeltmesi olan CRITICAL bulgu kırmızıdır, HIGH bulgular listelenir. Düzeltmesi olmayanlar atlanır, çünkü taban imaj güncellenene kadar yapılacak bir şey yoktur.
265	  - **İlk koşunun bulguları (2026-12-01):** Kendi Go imajlarımızda (distroless) HIGH ya da CRITICAL yok. web (nginx Alpine) 6 HIGH. postgres 7 HIGH (Alpine paketleri, örneğin libxml2) ve gosu'nun Go kütüphanesinde 25 HIGH ile 1 CRITICAL (CVE-2025-68121, crypto/tls).
266	  - **Kabul edilen istisna:** CVE-2025-68121 `scripts/image-scan/postgres.ignore`'da gerekçesiyle durur. gosu yalnızca kullanıcı değiştirip sunucuyu başlatır, TLS bağlantısı açmaz. Sabitlenmiş digest `postgres:16-alpine`'ın en yenisidir (2026-11-18); daha yeni bir imaj bu gosu'yu yeniden derlemedi. İmaj güncellenince istisna yeniden değerlendirilir.
267	  - **Alternatif (seçilmedi):** Yalnızca rapor; hiç kırmızı olmazdı.
268	  - **(c) Claude Code sandbox'ı (kullanıcı kararı, Faz 5 planının 12. kararı):** Kapalı kalır. Faz 5'in Docker ağırlıklı işiyle (Docker soketi, ağ) çakışır. Katman 1 ve 2'nin metin eşleştirmesi olması bilinen sınır olarak CLAUDE.md'de yazılı.
269	- **Durum:** Kabul (2026-11-29; kullanıcı isteğiyle, Faz 3 içinde).
270	
271	## D19 — API sözleşmesi ve istek kapısı
272	
273	- **Bağlam:** Faz 4'te uçlar, başlıklar, hata zarfı ve canlı akış koda döküldü. Ayrıntılı sözleşme [docs/api.md](docs/api.md)'de.
274	- **Karar ve alternatifler:**
275	
276	| Konu | Karar | Alternatif | Neden |
277	|---|---|---|---|
278	| Sürüm | Yanıtlarda `ETag: "<version>"`; düzenlemeler `If-Match` ister (yoksa 428), eski sürüm 409 ve `current_version` | Sürümü gövdede taşımak | Standart HTTP başlıkları; istemci ve testler sürümü tek yerden okur |
279	| Hata zarfı | `code`, `message`, `params`, `errors[]` (JSON pointer, alan kodu, parametreler) | Yalnızca kod ve mesaj | Arayüz hatayı alanın yanında gösterir; aynı liste onarım isteğine de gider |
280	| Kod kayıt defteri | `internal/apperr` kodları ve HTTP durumlarını tutar; `docs/api.md` ve `web/src/i18n/errors.ts` aynı kodları listeler; `TestErrorCodesDocumented` üçünü karşılaştırır | Kodları handler'larda serbest metin olarak yazmak | Belge, arayüz ve kod birbirinden kaymaz |
281	| İstek doğrulaması | Ham bayt (64 KiB, UTF-8, tek değer, yinelenen anahtar yok, metinlerde U+0000 yok) → JSON Schema → katı çözüm → alan kuralları | Yalnızca Go struct'ına çözmek | Go'nun çözücüsü eksik alanı sıfırlar, yinelenen anahtarda sonuncuyu tutar (D14) |
282	| Yol ve yöntem | Bilinen yolda yanlış yöntem 405 ve `Allow`; bilinmeyen yol JSON 404 | Her ikisine 404 | İstemci hatası ayırt edilir; smoke testi 404'ün Go'dan geldiğini görür |
283	| Liste | Yeniden eskiye, `(created_at, id)` üzerinden opak imleç | Sayfa numarası | Eşzamanlı eklemelerde kayma olmaz |
284	| Kimlikler | Kampanya, sürüm ve çağrı kimlikleri Go'da UUIDv4; mesaj kimliği SQL'de UUIDv5 (D3) | Sequence | Uygulama rolüne sequence yetkisi gerekmez; kimlik istemciye sızdırılabilir bir sıra taşımaz |
285	| Elle kural | `PUT /segment` her geçerli kuralı kabul eder; arayüz yalnızca değer düzeltmeye izin verir (Y7) | Sunucuda da yapısal değişikliği reddetmek | Koruma doğrulayıcıdadır; kısıt arayüzün sadeliği için |
286	
287	- **Revizyon (2026-11-30, M2):** Ham bayt kontrolü metinlerde U+0000'ı da reddeder (`NUL_CHARACTER`); önceden böyle bir brief veritabanında hata verip 500 dönüyordu. Aynı kontrol LLM çıktısına da uygulanır. Brief'in kırpılması iki tarafta aynı kümeyle yapılır (`textx.TrimSpace`, `trimSpace`; ortak vektörler).
288	- **İlgili:** R1, R4, R5, R21, R33, R36, R39, Y7, Y24; D7, D10, D13.
289	- **Revizyon (2026-12-01, Faz 5, R36g, planın 11. kararı ve M3 incelemesi): LLM üretimine istemci başına hız sınırı.**
290	  - **Ne:** `POST /segment` ve `POST /content`, istemci başına ortalama dakikada `LLM_RATE_PER_MINUTE` (10) üretim ve art arda en fazla aynı sayı. Aşan istek 429 `RATE_LIMITED` alır, `Retry-After` başlığı ve `params.retry_after` (sn) beklemeyi söyler; arayüz Türkçe bekleme mesajı gösterir ve bekleme süresini saniye saniye geri sayar. Beklerken "Tekrar dene" göstermez (yine reddedilirdi); süre bitince mesajı kutusuyla birlikte kaldırır. Ekran okuyucu mesajı ilk hâliyle bir kez duyar, saniyeler yalnızca görünür. Yanıtta bekleme yoksa "biraz sonra" der (M4: ekranda kalan sabit "4 sn sonra" kısa sürede yanlış olur).
291	  - **Nasıl:** api sürecinin belleğinde, istemci başına GCRA: her dakika/N'de bir hak, N'lik kova. İlk dakikada en fazla 2N−1 istek geçebilir; ortalama N'dir. Modele hiç ulaşmayan istek (eski sürüm, süren üretim, olmayan kampanya) hakkını geri alır: runner'ın çağrı sayacı istek bağlamında tutulur. Boştaki istemciler dakikada bir temizlenir.
292	  - **İstemci kimliği:** nginx'in `X-Real-IP`'si, yalnızca istek nginx'ten (compose'da `web` adının çözüldüğü adres) geldiyse kullanılır. nginx başlığı tarayıcının gönderdiğiyle ezer; başka bir eşten gelen başlık yok sayılır, sınır eşin adresiyle sayılır.
293	  - **Saat:** Sürecin kendi saati (`time.Now`); sınır saklanmadığı için D9'un veritabanı saati burada rol oynamaz (D9'daki istisna).
294	  - **Alternatifler (seçilmedi):** Kampanya başına sınır (üretim kirası zaten aynı anda tek üretim sağlar, ama çok kampanyayla döngüyü durdurmaz); veritabanında paylaşılan sınırlayıcı (birden çok api replikasında doğru olur, ama her üretime bir yazım ekler); nginx `limit_req` (yapılandırmada kalır ve Türkçe hata zarfıyla yanıt veremez).
295	  - **Bedel:** Docker NAT'ının arkasında bütün tarayıcılar tek istemci sayılır; api-smoke (7 üretim) ve smoke-live (2) aynı kovayı paylaşır. Birden çok api replikasında her biri ayrı N verir.
296	  - **Testler:** `TestClientLimiterArithmetic` (tam 30 sn bekleme, yeniden dolum, iade, temizlik), `TestClientKeyTrustsOnlyTheProxy`, `TestLLMRequestsAreLimitedPerClient` (kitle ve içerik ucu), `TestARequestThatNeverReachedTheModelIsNotCharged`.
297	- **Durum:** Kabul (2026-11-30; Faz 4 planıyla onaylandı).
298	
299	## D20 — LLM istemcisi ve çalıştırma döngüsü
300	## D25 — Gözlem: metrics ve loglar
301	
302	- **Bağlam:** R22 ve R32b `/metrics`'i ister. Kullanıcı isteği (Faz 5): metrics'te gönderimin yanında LLM tarafı da görünsün. Y20 Prometheus/Grafana konteyneri dışarıda bırakır. D12 "metrikler yalnızca korunan yazım başarılı olunca artar" der.
303	- **Karar ve alternatifler:**
304	
305	| Konu | Karar | Alternatif | Neden |
306	|---|---|---|---|
307	| Kütüphane | `prometheus/client_golang` (D14); her süreç kendi registry'si, Go çalışma zamanı ve süreç serileri dahil | Elle yazılmış metin formatı | Standart biçim, histogram ve test ayrıştırıcısı hazır |
308	| Olaylar | Worker: deneme (kanal × sonuç), sağlayıcı yanıt kodu (`none`: yanıt yok), retry, bitiş (kanal × durum × neden), slot kaçırma (D2), kira geri alma (S12–S14), deneme süresi. api: LLM çağrısı (adım × tür × sonuç), süre ve ilk olay histogramları, token, doğrulama hatası, fallback, çalıştırma sonucu (`ok` ya da hata kodu), HTTP isteği (rota × kod). Hepsi yazımı commit olduktan sonra artar | Bütün sayılar scrape anında DB'den | Olay sayacı, olayların sayıldığını kanıtlar (R22c testi); DB'den okumak her scrape'te sorgu çalıştırır |
309	| Durum | Worker scrape anında tek sorguyla okur: kanal × durum mesaj sayısı, kuyruk derinliği, en eski bekleyen mesajın yaşı; sorgu başarısızsa `scc_queue_scrape_ok 0` | Süreç içi gauge | Yeniden başlatmadan sonra da doğru; iki worker'da aynı değeri verir (toplanırken `max`) |
310	| Erişim | `GET /metrics` iç ağda, kapının dışında, nginx'te yok; `make metrics` iki servisin `scc_` satırlarını `probe` ile basar | nginx'te `/metrics` | Gözlem ucu ürün kapısından geçmez (D16) |
311	| Loglar (R38b) | api'de istek sırasında yazılan her satırda `request_id` (nginx'in `X-Request-ID`'si ya da yenisi). Worker satırları kanal ve ilgili `campaign_id`/`message_id` taşır; worker'da istek olmadığı için `request_id` yoktur | Worker'da yapay bir istek kimliği | Kimlik bir isteği izlemek içindir; worker'daki iş kampanya ve mesajla izlenir |
312	| `first_event_ms` (R32a) | Akışlı çağrının ilk baytına kadarki süre yazılır; akışsız çağrıda NULL | — | Sütun vardı ama hiç yazılmıyordu (Faz 5 keşfi) |
313	
314	- **Bedel:** Süreç sayaçları yeniden başlatmada sıfırlanır (Prometheus bunu `rate()` ile karşılar); süreç ölünce sayaçları görünmez, durum gauge'ları kalan worker'dan okunur.
315	- **Doğrulama:** `TestWorkerMetricsMatchTheDatabase`, `TestLLMMetricsMatchTheCallRecords`, `TestFailedRunsAreCountedByCode`, `TestEveryRequestLogLineCarriesTheRequestID`, `TestTheAPIKeyNeverLeaves`. Web derlemesi çıktıda key deseni bulursa başarısız olur (R28d).
316	- **İlgili:** R22, R28d, R32, R38; D12, D14, D16, Y20.
317	- **Revizyon (2026-12-01, Faz 5, R32d, planın 1. kararı):** Kampanya sayfasında "AI kayıtları" bölümü. `GET /api/campaigns/{id}/llm-calls` kampanyanın kayıtlı model çağrılarını verir: adım, deneme, tür, sonuç, model (yedek modelle yanıtlandıysa ikisi), süre, ilk veri, token'lar, doğrulama hataları ve ham çıktı. Bölüm açılınca yüklenir. Doğrulama hataları Türkçe alan metinleriyle, ham çıktı yalnızca metin olarak gösterilir (R30b). Alternatif (seçilmedi): yalnızca "N denemede üretildi" satırı; onarımda neyin düzeltildiği görünmezdi. Testler: `TestTheCampaignListsItsLLMCalls`, `llm-calls.spec`.
318	- **Durum:** Kabul (2026-12-01; Faz 5 planının 5. kararı).
319	
320	---
321	
322	## D26 — Dayanıklılık testleri: çökme ve kesinti
323	
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && cat -n api/api.go api/gate.go api/respond.go",
 "description": "Read api router, gate and respond"
}
```

#### Araç sonucu

```
     1	// Package api is the HTTP surface of the api service (docs/api.md): the
     2	// request gate, the campaign endpoints and the live status streams.
     3	package api
     4	
     5	import (
     6		"log/slog"
     7		"net"
     8		"net/http"
     9		"strings"
    10		"time"
    11	
    12		"github.com/jackc/pgx/v5/pgxpool"
    13		"github.com/prometheus/client_golang/prometheus"
    14	
    15		"scc/internal/apperr"
    16		"scc/internal/campaign"
    17		"scc/internal/httpx"
    18		"scc/internal/live"
    19		"scc/internal/llm"
    20		"scc/internal/llmprovider"
    21		"scc/internal/metrics"
    22		"scc/internal/segment"
    23	)
    24	
    25	// Deps are the api's dependencies.
    26	type Deps struct {
    27		Log *slog.Logger
    28		DB  *pgxpool.Pool
    29		LLM llmprovider.Resolution
    30		// Runner calls the resolved LLM (mock-llm or Claude).
    31		Runner *llm.Runner
    32		// Messages configures rendering: SMS footer and unsubscribe links.
    33		Messages campaign.MessageConfig
    34		// LiveInterval is the dashboard poll interval; 500 ms when zero (D7).
    35		LiveInterval time.Duration
    36		// SendRate is the worker's limit per channel (SEND_RATE_PER_SECOND),
    37		// shown next to the dashboard's rates.
    38		SendRate float64
    39		// Registry receives the api's metrics and is served at /metrics; a new
    40		// one when nil (R22).
    41		Registry *prometheus.Registry
    42		// LLMRatePerMinute limits each client's LLM generations (R36g,
    43		// LLM_RATE_PER_MINUTE); 0: no limit.
    44		LLMRatePerMinute int
    45		// TrustProxy reports whether a peer is the proxy whose X-Real-IP names
    46		// the client (ProxyTrust("web") in compose); nil: never.
    47		TrustProxy func(net.IP) bool
    48	}
    49	
    50	// API holds the handlers' shared state.
    51	type API struct {
    52		log        *slog.Logger
    53		http       *metrics.HTTP
    54		llmLimit   *clientLimiter
    55		trustProxy func(net.IP) bool
    56		db         *pgxpool.Pool
    57		llm        llmprovider.Resolution
    58		runner     *llm.Runner
    59		catalog    *segment.Catalog
    60		campaigns  *campaign.Service
    61		hub        *live.Hub
    62		sendRate   float64
    63	}
    64	
    65	type route struct {
    66		method  string
    67		pattern string
    68		handler http.HandlerFunc
    69	}
    70	
    71	// NewHandler returns the api router.
    72	func NewHandler(d Deps) http.Handler {
    73		interval := d.LiveInterval
    74		if interval == 0 {
    75			interval = 500 * time.Millisecond
    76		}
    77		catalog := segment.NewCatalog(d.DB)
    78		reg := d.Registry
    79		if reg == nil {
    80			reg = metrics.NewRegistry()
    81		}
    82		a := &API{
    83			llmLimit:   newClientLimiter(d.LLMRatePerMinute),
    84			trustProxy: d.TrustProxy,
    85			http:       metrics.NewHTTP(reg),
    86			log:        d.Log,
    87			db:         d.DB,
    88			llm:        d.LLM,
    89			runner:     d.Runner,
    90			catalog:    catalog,
    91			campaigns:  campaign.NewService(d.DB, catalog, d.Runner, d.Messages).WithMetrics(metrics.NewLLM(reg)),
    92			hub:        live.NewHub(d.DB, interval, d.Log),
    93			sendRate:   d.SendRate,
    94		}
    95	
    96		mux := http.NewServeMux()
    97		mux.HandleFunc("GET /healthz", httpx.Liveness("api"))
    98		mux.HandleFunc("GET /readyz", httpx.Readiness("api", httpx.ReadyTimeout, map[string]httpx.Check{"database": d.DB.Ping}, d.Log))
    99		// Inside the network only: nginx proxies /api/ alone (D16, D25).
   100		mux.Handle("GET /metrics", metrics.Handler(reg))
   101		routes := a.routes()
   102		for _, rt := range routes {
   103			mux.Handle(rt.method+" "+rt.pattern, a.gate(rt.method+" "+rt.pattern, rt.handler))
   104		}
   105		// Every other /api/ path: 405 on a known path, JSON 404 otherwise. The
   106		// 404 also proves the web proxy reaches Go (smoke test).
   107		mux.Handle("/api/", a.gate("unmatched", a.unmatched(routes)))
   108		return mux
   109	}
   110	
   111	func (a *API) routes() []route {
   112		return []route{
   113			{http.MethodGet, "/api/meta", a.meta},
   114			{http.MethodGet, "/api/campaigns", a.listCampaigns},
   115			{http.MethodPost, "/api/campaigns", a.createCampaign},
   116			{http.MethodGet, "/api/campaigns/{id}", a.getCampaign},
   117			{http.MethodPatch, "/api/campaigns/{id}", a.patchCampaign},
   118			{http.MethodPost, "/api/campaigns/{id}/segment", a.llmLimited(a.generateSegment)},
   119			{http.MethodPut, "/api/campaigns/{id}/segment", a.putSegment},
   120			{http.MethodPost, "/api/campaigns/{id}/content", a.llmLimited(a.generateContent)},
   121			{http.MethodPut, "/api/campaigns/{id}/content", a.putContent},
   122			{http.MethodGet, "/api/campaigns/{id}/preview", a.preview},
   123			{http.MethodGet, "/api/campaigns/{id}/llm-calls", a.llmCalls},
   124			{http.MethodPost, "/api/campaigns/{id}/approve", a.approveCampaign},
   125			{http.MethodPost, "/api/campaigns/{id}/send", a.sendCampaign},
   126			{http.MethodPost, "/api/campaigns/{id}/schedule", a.scheduleCampaign},
   127			{http.MethodDelete, "/api/campaigns/{id}/schedule", a.unscheduleCampaign},
   128			{http.MethodGet, "/api/campaigns/{id}/stats", a.stats},
   129			{http.MethodGet, "/api/campaigns/{id}/events", a.events},
   130		}
   131	}
   132	
   133	func (a *API) unmatched(routes []route) http.HandlerFunc {
   134		return func(w http.ResponseWriter, r *http.Request) {
   135			var allow []string
   136			for _, rt := range routes {
   137				if pathMatches(rt.pattern, r.URL.Path) {
   138					allow = append(allow, rt.method)
   139				}
   140			}
   141			if len(allow) > 0 {
   142				w.Header().Set("Allow", strings.Join(allow, ", "))
   143				a.fail(w, r, apperr.New(apperr.MethodNotAllowed, "method not allowed on this route"))
   144				return
   145			}
   146			a.fail(w, r, apperr.New(apperr.NotFound, "route not found"))
   147		}
   148	}
   149	
   150	// pathMatches compares a mux pattern ("/api/campaigns/{id}") with a path.
   151	func pathMatches(pattern, path string) bool {
   152		ps, xs := strings.Split(pattern, "/"), strings.Split(path, "/")
   153		if len(ps) != len(xs) {
   154			return false
   155		}
   156		for i := range ps {
   157			if strings.HasPrefix(ps[i], "{") {
   158				if xs[i] == "" {
   159					return false
   160				}
   161				continue
   162			}
   163			if ps[i] != xs[i] {
   164				return false
   165			}
   166		}
   167		return true
   168	}
   169	
   170	// model is the requested LLM model, shown next to the provider (R28g).
   171	func (a *API) model() string {
   172		if a.runner == nil {
   173			return ""
   174		}
   175		return a.runner.Model()
   176	}
     1	package api
     2	
     3	import (
     4		"context"
     5		"crypto/rand"
     6		"encoding/hex"
     7		"mime"
     8		"net"
     9		"net/http"
    10		"regexp"
    11		"slices"
    12		"strings"
    13		"time"
    14	
    15		"scc/internal/apperr"
    16		"scc/internal/textx"
    17	)
    18	
    19	// maxBody bounds every request body (R36b).
    20	const maxBody = 64 << 10
    21	
    22	var (
    23		idempotencyKeyFormat = regexp.MustCompile(`^[A-Za-z0-9_-]{8,64}$`)
    24		requestIDFormat      = regexp.MustCompile(`^[A-Za-z0-9-]{8,64}$`)
    25		// allowedHosts guards against DNS rebinding (D10): a page on evil.example
    26		// that rebinds its name to 127.0.0.1 still sends Host: evil.example.
    27		allowedHosts = []string{"localhost", "127.0.0.1", "::1"}
    28	)
    29	
    30	type ctxKey int
    31	
    32	const requestIDKey ctxKey = 0
    33	
    34	// RequestID returns the request id of a request context.
    35	func RequestID(ctx context.Context) string {
    36		id, _ := ctx.Value(requestIDKey).(string)
    37		return id
    38	}
    39	
    40	// gate is the request gate in front of every /api/ route (D10, architecture
    41	// §7.1): request id, panic recovery, access log, Host allowlist and, for
    42	// requests that change data, same-origin, JSON content type, an
    43	// Idempotency-Key and a body limit. A foreign page cannot send JSON with a
    44	// custom header without a CORS preflight, and the API answers no preflight.
    45	func (a *API) gate(route string, next http.Handler) http.Handler {
    46		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    47			rid := r.Header.Get("X-Request-ID")
    48			if !requestIDFormat.MatchString(rid) {
    49				rid = newRequestID()
    50			}
    51			r = r.WithContext(context.WithValue(r.Context(), requestIDKey, rid))
    52			w.Header().Set("X-Request-ID", rid)
    53			rec := &recorder{ResponseWriter: w, status: http.StatusOK}
    54			start := time.Now()
    55			defer func() {
    56				if p := recover(); p != nil {
    57					a.log.Error("panic in handler", "request_id", rid, "panic", textx.Truncate(stringify(p), 300))
    58					if !rec.wrote {
    59						a.fail(rec, r, apperr.New(apperr.Internal, "internal error"))
    60					}
    61				}
    62				a.log.Info("request", "request_id", rid, "method", r.Method, "path", r.URL.Path,
    63					"status", rec.status, "duration_ms", time.Since(start).Milliseconds())
    64				a.http.Observe(route, rec.status, time.Since(start))
    65			}()
    66	
    67			if !hostAllowed(r.Host) {
    68				a.fail(rec, r, apperr.New(apperr.HostNotAllowed, "host not allowed"))
    69				return
    70			}
    71			if unsafeMethod(r.Method) {
    72				if !sameOrigin(r) {
    73					a.fail(rec, r, apperr.New(apperr.OriginNotAllowed, "cross-origin requests are not allowed"))
    74					return
    75				}
    76				if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
    77					a.fail(rec, r, apperr.New(apperr.UnsupportedMediaType, "Content-Type must be application/json"))
    78					return
    79				}
    80				key := r.Header.Get("Idempotency-Key")
    81				if key == "" {
    82					a.fail(rec, r, apperr.New(apperr.IdempotencyKeyRequired, "Idempotency-Key header is required"))
    83					return
    84				}
    85				if !idempotencyKeyFormat.MatchString(key) {
    86					a.fail(rec, r, apperr.New(apperr.IdempotencyKeyInvalid, "Idempotency-Key must be 8-64 characters of [A-Za-z0-9_-]"))
    87					return
    88				}
    89				r.Body = http.MaxBytesReader(rec, r.Body, maxBody)
    90			}
    91			next.ServeHTTP(rec, r)
    92		})
    93	}
    94	
    95	func unsafeMethod(m string) bool {
    96		return m != http.MethodGet && m != http.MethodHead && m != http.MethodOptions
    97	}
    98	
    99	func hostname(hostport string) string {
   100		if h, _, err := net.SplitHostPort(hostport); err == nil {
   101			return h
   102		}
   103		return strings.Trim(hostport, "[]")
   104	}
   105	
   106	func hostAllowed(host string) bool {
   107		return slices.Contains(allowedHosts, textx.LowerASCII(hostname(host)))
   108	}
   109	
   110	// sameOrigin rejects browser requests from another origin: Sec-Fetch-Site
   111	// must be same-origin (or none: typed URL), and an Origin header must equal
   112	// this request's own origin, port included, so another local web app on a
   113	// different port cannot post either. Non-browser clients send neither.
   114	func sameOrigin(r *http.Request) bool {
   115		if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
   116			return false
   117		}
   118		origin := r.Header.Get("Origin")
   119		if origin == "" {
   120			return true
   121		}
   122		return textx.EqualASCIIFold(origin, "http://"+r.Host) || textx.EqualASCIIFold(origin, "https://"+r.Host)
   123	}
   124	
   125	func newRequestID() string {
   126		b := make([]byte, 16)
   127		_, _ = rand.Read(b)
   128		return hex.EncodeToString(b)
   129	}
   130	
   131	// recorder captures the status for the access log; Unwrap lets
   132	// http.ResponseController reach Flush for SSE.
   133	type recorder struct {
   134		http.ResponseWriter
   135		status int
   136		wrote  bool
   137	}
   138	
   139	func (r *recorder) WriteHeader(code int) {
   140		if !r.wrote {
   141			r.status, r.wrote = code, true
   142		}
   143		r.ResponseWriter.WriteHeader(code)
   144	}
   145	
   146	func (r *recorder) Write(b []byte) (int, error) {
   147		r.wrote = true
   148		return r.ResponseWriter.Write(b)
   149	}
   150	
   151	func (r *recorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }
   152	
   153	func stringify(v any) string {
   154		if err, ok := v.(error); ok {
   155			return err.Error()
   156		}
   157		if s, ok := v.(string); ok {
   158			return s
   159		}
   160		return "non-string panic value"
   161	}
     1	package api
     2	
     3	import (
     4		"bytes"
     5		"context"
     6		"encoding/json"
     7		"errors"
     8		"io"
     9		"net"
    10		"net/http"
    11		"regexp"
    12		"strconv"
    13		"syscall"
    14	
    15		"github.com/jackc/pgx/v5/pgconn"
    16	
    17		"scc/internal/apperr"
    18		"scc/internal/httpx"
    19		"scc/internal/jsonx"
    20	)
    21	
    22	// fail writes the error envelope (Y24). Unknown errors are logged with the
    23	// request id and reported as INTERNAL without detail; an unreachable
    24	// database is UNAVAILABLE (R35e).
    25	func (a *API) fail(w http.ResponseWriter, r *http.Request, err error) {
    26		status, detail := a.errorDetail(r, err)
    27		httpx.WriteJSON(w, status, httpx.ErrorBody{Error: detail})
    28	}
    29	
    30	// errorDetail maps an error to its status and envelope; a stream sends the
    31	// same envelope as its last event.
    32	func (a *API) errorDetail(r *http.Request, err error) (int, httpx.ErrorDetail) {
    33		var ae *apperr.Error
    34		if !errors.As(err, &ae) {
    35			if errors.Is(err, context.Canceled) && r.Context().Err() != nil {
    36				// The client went away; nobody reads this answer.
    37				ae = apperr.New(apperr.Unavailable, "the request was canceled")
    38			} else if dbUnreachable(err) {
    39				ae = apperr.New(apperr.Unavailable, "the database is unavailable")
    40			} else {
    41				a.log.Error("request failed", "request_id", RequestID(r.Context()), "error", err.Error())
    42				ae = apperr.New(apperr.Internal, "internal error")
    43			}
    44		}
    45		detail := httpx.ErrorDetail{Code: ae.Code, Message: ae.Message, Params: ae.Params}
    46		for _, f := range ae.Fields {
    47			detail.Errors = append(detail.Errors, httpx.FieldError{Path: f.Path, Code: f.Code, Params: f.Params})
    48		}
    49		return apperr.Status(ae.Code), detail
    50	}
    51	
    52	func etag(version int) string { return `"` + strconv.Itoa(version) + `"` }
    53	
    54	// writeVersioned writes a JSON body with the campaign version as ETag.
    55	func writeVersioned(w http.ResponseWriter, status, version int, v any) {
    56		w.Header().Set("ETag", etag(version))
    57		httpx.WriteJSON(w, status, v)
    58	}
    59	
    60	var ifMatchFormat = regexp.MustCompile(`^"([1-9][0-9]{0,8})"$`)
    61	
    62	// ifMatch reads the campaign version the client saw (D13). Edits without it
    63	// are refused, so two tabs cannot silently overwrite each other (S7).
    64	func ifMatch(r *http.Request) (int, error) {
    65		h := r.Header.Get("If-Match")
    66		if h == "" {
    67			return 0, apperr.New(apperr.IfMatchRequired, `If-Match: "<version>" is required`)
    68		}
    69		m := ifMatchFormat.FindStringSubmatch(h)
    70		if m == nil {
    71			return 0, apperr.New(apperr.IfMatchInvalid, `If-Match must be "<version>"`)
    72		}
    73		v, _ := strconv.Atoi(m[1])
    74		return v, nil
    75	}
    76	
    77	// readBody reads a request body and runs the raw-byte checks (D14).
    78	func readBody(r *http.Request) ([]byte, error) {
    79		b, err := io.ReadAll(r.Body)
    80		if err != nil {
    81			var tooLarge *http.MaxBytesError
    82			if errors.As(err, &tooLarge) {
    83				return nil, apperr.New(apperr.BodyTooLarge, "request body too large").With("max_bytes", maxBody)
    84			}
    85			return nil, apperr.New(apperr.InvalidJSON, "could not read the request body")
    86		}
    87		if is := jsonx.CheckRaw(b, maxBody); is != nil {
    88			return nil, apperr.New(apperr.InvalidJSON, "the body is not a valid JSON document").
    89				WithFields([]apperr.Field{{Path: is.Path, Code: is.Code, Params: is.Params}})
    90		}
    91		return b, nil
    92	}
    93	
    94	// decodeBody validates the body against schema, then decodes it strictly.
    95	func decodeBody(body []byte, schema *jsonx.Schema, dst any) error {
    96		if issues := schema.Validate(body); len(issues) > 0 {
    97			fields := make([]apperr.Field, len(issues))
    98			for i, is := range issues {
    99				fields[i] = apperr.Field{Path: is.Path, Code: is.Code, Params: is.Params}
   100			}
   101			return apperr.New(apperr.ValidationFailed, "the request body is invalid").WithFields(fields)
   102		}
   103		dec := json.NewDecoder(bytes.NewReader(body))
   104		dec.DisallowUnknownFields()
   105		if err := dec.Decode(dst); err != nil {
   106			return apperr.New(apperr.ValidationFailed, "the request body is invalid")
   107		}
   108		return nil
   109	}
   110	
   111	// dbUnreachable reports a database that cannot be reached: a refused or
   112	// failed connection, or one of the pool's connections broken under a query
   113	// (R35e). These are 503, not 500.
   114	func dbUnreachable(err error) bool {
   115		var connErr *pgconn.ConnectError
   116		var netErr *net.OpError
   117		return errors.As(err, &connErr) || errors.As(err, &netErr) ||
   118			errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, syscall.ECONNRESET) ||
   119			errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, syscall.EPIPE)
   120	}
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && cat -n api/campaigns.go",
 "description": "Read campaigns handlers"
}
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && cat -n api/schedule.go api/content.go api/ratelimit.go",
 "description": "Read schedule, content, ratelimit"
}
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && cat -n idem/idem.go httpx/httpx.go live/live.go",
 "description": "Read idem, httpx and live hub"
}
```

#### Araç sonucu

```
     1	package api
     2	
     3	import (
     4		"encoding/json"
     5		"fmt"
     6		"io"
     7		"net/http"
     8		"strconv"
     9		"time"
    10	
    11		"github.com/jackc/pgx/v5"
    12	
    13		"scc/internal/apperr"
    14		"scc/internal/campaign"
    15		"scc/internal/httpx"
    16		"scc/internal/idem"
    17		"scc/internal/ids"
    18		"scc/internal/jsonx"
    19		"scc/internal/live"
    20		"scc/internal/segment"
    21	)
    22	
    23	func mustSchema(doc map[string]any) *jsonx.Schema {
    24		s, err := jsonx.Compile(doc)
    25		if err != nil {
    26			panic(err)
    27		}
    28		return s
    29	}
    30	
    31	func campaignProperties() map[string]any {
    32		return map[string]any{
    33			"brief":    map[string]any{"type": "string"},
    34			"channels": map[string]any{"type": "array", "minItems": 1, "maxItems": 2, "items": map[string]any{"type": "string", "enum": []any{"sms", "email"}}},
    35			"cta_url":  map[string]any{"type": []any{"string", "null"}},
    36			// D30: the languages the campaign writes for; Turkish is always one.
    37			"content_languages": map[string]any{"type": "array", "maxItems": 2, "items": map[string]any{"type": "string", "enum": []any{"tr", "en"}}},
    38			// D30, R53: a second text set per language, each language split in two.
    39			"ab_test": map[string]any{"type": "boolean"},
    40		}
    41	}
    42	
    43	var (
    44		createSchema = mustSchema(map[string]any{
    45			"type": "object", "additionalProperties": false, "required": []any{"brief"},
    46			"properties": campaignProperties(),
    47		})
    48		patchSchema = mustSchema(map[string]any{
    49			"type": "object", "additionalProperties": false, "minProperties": 1,
    50			"properties": campaignProperties(),
    51		})
    52		// generateSchema: POST /segment takes no options yet; the body is {}.
    53		generateSchema = mustSchema(map[string]any{
    54			"type": "object", "additionalProperties": false, "properties": map[string]any{},
    55		})
    56	)
    57	
    58	func (a *API) meta(w http.ResponseWriter, r *http.Request) {
    59		cities, err := a.catalog.Cities(r.Context())
    60		if err != nil {
    61			a.fail(w, r, err)
    62			return
    63		}
    64		httpx.WriteJSON(w, http.StatusOK, map[string]any{
    65			"llm": map[string]any{"provider": string(a.llm.Provider), "reason": a.llm.Reason, "model": a.model()},
    66			"limits": map[string]any{
    67				"brief_min": campaign.BriefMin, "brief_max": campaign.BriefMax,
    68				"sms": 160, "email_subject": 80, "email_body": 5000,
    69			},
    70			"cities":         cities,
    71			"languages":      segment.Languages,
    72			"segment_fields": segment.Fields,
    73			"segment_limits": map[string]any{
    74				"conditions": segment.MaxConditions, "window_days_min": segment.MinWindowDays,
    75				"window_days_max": segment.MaxWindowDays, "count_max": segment.MaxCount,
    76			},
    77			"send_rate_per_second": a.sendRate,
    78		})
    79	}
    80	
    81	const createScope = "POST /api/campaigns"
    82	
    83	// approveSchema: the accepted warning ids and the reason (R13g).
    84	var approveSchema = mustSchema(map[string]any{
    85		"type": "object", "additionalProperties": false,
    86		"properties": map[string]any{
    87			"acks": map[string]any{"type": "array", "maxItems": 500, "items": map[string]any{"type": "string", "maxLength": 200}},
    88			"note": map[string]any{"type": "string", "maxLength": campaign.MaxApprovalNote},
    89		},
    90	})
    91	
    92	// withReplay runs a side effect and its idempotency record in one
    93	// transaction (D13): a repeated request with the same key gets the stored
    94	// response again, the same key with another request is refused. The version
    95	// the client sent is part of the request.
    96	func (a *API) withReplay(w http.ResponseWriter, r *http.Request, scope string, body []byte, run func(tx pgx.Tx) (idem.Stored, error)) {
    97		key := r.Header.Get("Idempotency-Key")
    98		hash := idem.Hash(scope, append([]byte(r.Header.Get("If-Match")+"\n"), body...))
    99		var resp idem.Stored
   100		err := pgx.BeginFunc(r.Context(), a.db, func(tx pgx.Tx) error {
   101			outcome, stored, err := idem.Begin(r.Context(), tx, scope, key, hash)
   102			if err != nil {
   103				return err
   104			}
   105			switch outcome {
   106			case idem.Replay:
   107				resp = *stored
   108				return nil
   109			case idem.Mismatch:
   110				return apperr.New(apperr.IdempotencyKeyReused, "this Idempotency-Key was used with a different request")
   111			}
   112			if resp, err = run(tx); err != nil {
   113				return err
   114			}
   115			return idem.Complete(r.Context(), tx, scope, key, resp)
   116		})
   117		if err != nil {
   118			a.fail(w, r, err)
   119			return
   120		}
   121		for k, v := range resp.Headers {
   122			w.Header().Set(k, v)
   123		}
   124		w.Header().Set("Content-Type", "application/json; charset=utf-8")
   125		w.Header().Set("X-Content-Type-Options", "nosniff")
   126		w.WriteHeader(resp.Status)
   127		_, _ = w.Write(resp.Body)
   128	}
   129	
   130	// storedJSON is a response to record: status, ETag and the JSON body.
   131	func storedJSON(status, version int, v any) (idem.Stored, error) {
   132		b, err := json.Marshal(v)
   133		if err != nil {
   134			return idem.Stored{}, err
   135		}
   136		return idem.Stored{Status: status, Headers: map[string]string{"ETag": etag(version)}, Body: append(b, '\n')}, nil
   137	}
   138	
   139	// approveCampaign locks the campaign for sending (R13). The version the
   140	// person saw goes in If-Match; a repeated request gets the same answer.
   141	func (a *API) approveCampaign(w http.ResponseWriter, r *http.Request) {
   142		version, err := ifMatch(r)
   143		if err != nil {
   144			a.fail(w, r, err)
   145			return
   146		}
   147		body, err := readBody(r)
   148		if err != nil {
   149			a.fail(w, r, err)
   150			return
   151		}
   152		var in campaign.ApproveInput
   153		if err := decodeBody(body, approveSchema, &in); err != nil {
   154			a.fail(w, r, err)
   155			return
   156		}
   157		id := r.PathValue("id")
   158		a.withReplay(w, r, "POST /api/campaigns/"+id+"/approve", body, func(tx pgx.Tx) (idem.Stored, error) {
   159			d, err := a.campaigns.Approve(r.Context(), tx, id, version, in)
   160			if err != nil {
   161				return idem.Stored{}, err
   162			}
   163			return storedJSON(http.StatusOK, d.Version, d)
   164		})
   165	}
   166	
   167	// sendCampaign starts an approved campaign and answers 202 with the frozen
   168	// audience per channel; the worker queues the messages (R14a, D13, D24).
   169	func (a *API) sendCampaign(w http.ResponseWriter, r *http.Request) {
   170		version, err := ifMatch(r)
   171		if err != nil {
   172			a.fail(w, r, err)
   173			return
   174		}
   175		body, err := readBody(r)
   176		if err != nil {
   177			a.fail(w, r, err)
   178			return
   179		}
   180		if err := decodeBody(body, generateSchema, &struct{}{}); err != nil {
   181			a.fail(w, r, err)
   182			return
   183		}
   184		id := r.PathValue("id")
   185		a.withReplay(w, r, "POST /api/campaigns/"+id+"/send", body, func(tx pgx.Tx) (idem.Stored, error) {
   186			res, err := a.campaigns.Send(r.Context(), tx, id, version)
   187			if err != nil {
   188				return idem.Stored{}, err
   189			}
   190			return storedJSON(http.StatusAccepted, res.Version, res)
   191		})
   192	}
   193	
   194	// createCampaign stores a draft. A repeated request with the same
   195	// Idempotency-Key gets the first response again (D13, S1).
   196	func (a *API) createCampaign(w http.ResponseWriter, r *http.Request) {
   197		body, err := readBody(r)
   198		if err != nil {
   199			a.fail(w, r, err)
   200			return
   201		}
   202		var in campaign.CreateInput
   203		if err := decodeBody(body, createSchema, &in); err != nil {
   204			a.fail(w, r, err)
   205			return
   206		}
   207		key := r.Header.Get("Idempotency-Key")
   208		hash := idem.Hash(createScope, body)
   209		var resp idem.Stored
   210		err = pgx.BeginFunc(r.Context(), a.db, func(tx pgx.Tx) error {
   211			outcome, stored, err := idem.Begin(r.Context(), tx, createScope, key, hash)
   212			if err != nil {
   213				return err
   214			}
   215			switch outcome {
   216			case idem.Replay:
   217				resp = *stored
   218				return nil
   219			case idem.Mismatch:
   220				return apperr.New(apperr.IdempotencyKeyReused, "this Idempotency-Key was used with a different request")
   221			}
   222			d, err := a.campaigns.Create(r.Context(), tx, in)
   223			if err != nil {
   224				return err
   225			}
   226			b, err := json.Marshal(d)
   227			if err != nil {
   228				return err
   229			}
   230			resp = idem.Stored{
   231				Status:  http.StatusCreated,
   232				Headers: map[string]string{"Location": "/api/campaigns/" + d.ID, "ETag": etag(d.Version)},
   233				Body:    append(b, '\n'),
   234			}
   235			return idem.Complete(r.Context(), tx, createScope, key, resp)
   236		})
   237		if err != nil {
   238			a.fail(w, r, err)
   239			return
   240		}
   241		for k, v := range resp.Headers {
   242			w.Header().Set(k, v)
   243		}
   244		w.Header().Set("Content-Type", "application/json; charset=utf-8")
   245		w.Header().Set("X-Content-Type-Options", "nosniff")
   246		w.WriteHeader(resp.Status)
   247		_, _ = w.Write(resp.Body)
   248	}
   249	
   250	func (a *API) listCampaigns(w http.ResponseWriter, r *http.Request) {
   251		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
   252		items, next, err := a.campaigns.List(r.Context(), limit, r.URL.Query().Get("cursor"), r.URL.Query().Get("status"))
   253		if err != nil {
   254			a.fail(w, r, err)
   255			return
   256		}
   257		httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "next_cursor": next})
   258	}
   259	
   260	func (a *API) getCampaign(w http.ResponseWriter, r *http.Request) {
   261		d, err := a.campaigns.Get(r.Context(), r.PathValue("id"))
   262		if err != nil {
   263			a.fail(w, r, err)
   264			return
   265		}
   266		writeVersioned(w, http.StatusOK, d.Version, d)
   267	}
   268	
   269	func (a *API) patchCampaign(w http.ResponseWriter, r *http.Request) {
   270		version, err := ifMatch(r)
   271		if err != nil {
   272			a.fail(w, r, err)
   273			return
   274		}
   275		body, err := readBody(r)
   276		if err != nil {
   277			a.fail(w, r, err)
   278			return
   279		}
   280		var in campaign.PatchInput
   281		if err := decodeBody(body, patchSchema, &in); err != nil {
   282			a.fail(w, r, err)
   283			return
   284		}
   285		d, err := a.campaigns.Patch(r.Context(), r.PathValue("id"), version, in)
   286		if err != nil {
   287			a.fail(w, r, err)
   288			return
   289		}
   290		writeVersioned(w, http.StatusOK, d.Version, d)
   291	}
   292	
   293	// generateSegment asks the LLM for the rule of the campaign's brief (R2). The
   294	// version the client saw is required: a stale version is refused before any
   295	// LLM call (D13).
   296	func (a *API) generateSegment(w http.ResponseWriter, r *http.Request) {
   297		version, err := ifMatch(r)
   298		if err != nil {
   299			a.fail(w, r, err)
   300			return
   301		}
   302		body, err := readBody(r)
   303		if err != nil {
   304			a.fail(w, r, err)
   305			return
   306		}
   307		if err := decodeBody(body, generateSchema, &struct{}{}); err != nil {
   308			a.fail(w, r, err)
   309			return
   310		}
   311		d, err := a.campaigns.GenerateSegment(r.Context(), r.PathValue("id"), version)
   312		if err != nil {
   313			a.fail(w, r, err)
   314			return
   315		}
   316		writeVersioned(w, http.StatusOK, d.Version, d)
   317	}
   318	
   319	// putSegment stores a rule written or corrected by a person (R5c).
   320	func (a *API) putSegment(w http.ResponseWriter, r *http.Request) {
   321		version, err := ifMatch(r)
   322		if err != nil {
   323			a.fail(w, r, err)
   324			return
   325		}
   326		body, err := readBody(r)
   327		if err != nil {
   328			a.fail(w, r, err)
   329			return
   330		}
   331		d, err := a.campaigns.PutSegment(r.Context(), r.PathValue("id"), version, body)
   332		if err != nil {
   333			a.fail(w, r, err)
   334			return
   335		}
   336		writeVersioned(w, http.StatusOK, d.Version, d)
   337	}
   338	
   339	func (a *API) stats(w http.ResponseWriter, r *http.Request) {
   340		id := r.PathValue("id")
   341		if !ids.Valid(id) {
   342			a.fail(w, r, apperr.New(apperr.NotFound, "campaign not found"))
   343			return
   344		}
   345		s, err := live.Read(r.Context(), a.db, id)
   346		if err != nil {
   347			a.fail(w, r, err)
   348			return
   349		}
   350		httpx.WriteJSON(w, http.StatusOK, s)
   351	}
   352	
   353	// llmCalls lists the campaign's recorded model calls (R32d).
   354	func (a *API) llmCalls(w http.ResponseWriter, r *http.Request) {
   355		id := r.PathValue("id")
   356		if !ids.Valid(id) {
   357			a.fail(w, r, apperr.New(apperr.NotFound, "campaign not found"))
   358			return
   359		}
   360		calls, err := a.campaigns.LLMCalls(r.Context(), id)
   361		if err != nil {
   362			a.fail(w, r, err)
   363			return
   364		}
   365		httpx.WriteJSON(w, http.StatusOK, map[string]any{"calls": calls})
   366	}
   367	
   368	// heartbeat keeps idle proxies from closing the stream (D7).
   369	const heartbeat = 15 * time.Second
   370	
   371	// events streams the campaign snapshots (R21b): the current one at once, then
   372	// each change; a reconnect starts with a full snapshot again (D7).
   373	func (a *API) events(w http.ResponseWriter, r *http.Request) {
   374		id := r.PathValue("id")
   375		if !ids.Valid(id) {
   376			a.fail(w, r, apperr.New(apperr.NotFound, "campaign not found"))
   377			return
   378		}
   379		if _, err := live.Read(r.Context(), a.db, id); err != nil {
   380			a.fail(w, r, err)
   381			return
   382		}
   383		ctx, cancel := httpx.StreamContext(r)
   384		defer cancel()
   385		rc := http.NewResponseController(w)
   386		h := w.Header()
   387		h.Set("Content-Type", "text/event-stream")
   388		h.Set("Cache-Control", "no-cache")
   389		h.Set("X-Accel-Buffering", "no")
   390		w.WriteHeader(http.StatusOK)
   391		_, _ = io.WriteString(w, "retry: 1000\n\n")
   392		_ = rc.Flush()
   393	
   394		snaps, stop := a.hub.Subscribe(id)
   395		defer stop()
   396		ping := time.NewTicker(heartbeat)
   397		defer ping.Stop()
   398		for {
   399			select {
   400			case <-ctx.Done():
   401				return
   402			case s := <-snaps:
   403				if err := writeEvent(w, "snapshot", s.Seq, s); err != nil {
   404					return
   405				}
   406			case <-ping.C:
   407				if _, err := io.WriteString(w, ": ping\n\n"); err != nil {
   408					return
   409				}
   410			}
   411			if err := rc.Flush(); err != nil {
   412				return
   413			}
   414		}
   415	}
   416	
   417	func writeEvent(w io.Writer, event string, id int64, data any) error {
   418		b, err := json.Marshal(data)
   419		if err != nil {
   420			return err
   421		}
   422		_, err = fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", id, event, b)
   423		return err
   424	}
```

#### Araç sonucu

```
     1	package api
     2	
     3	import (
     4		"net/http"
     5		"time"
     6	
     7		"github.com/jackc/pgx/v5"
     8	
     9		"scc/internal/apperr"
    10		"scc/internal/idem"
    11		"scc/internal/jsonx"
    12	)
    13	
    14	// scheduleSchema: the planned moment, RFC 3339 with its offset (D28).
    15	var scheduleSchema = mustSchema(map[string]any{
    16		"type": "object", "additionalProperties": false, "required": []any{"send_at"},
    17		"properties": map[string]any{"send_at": map[string]any{"type": "string", "maxLength": 40}},
    18	})
    19	
    20	// scheduleCampaign plans an approved campaign for a later moment (D28). The
    21	// version the person saw goes in If-Match; a repeated request gets the same
    22	// answer.
    23	func (a *API) scheduleCampaign(w http.ResponseWriter, r *http.Request) {
    24		version, err := ifMatch(r)
    25		if err != nil {
    26			a.fail(w, r, err)
    27			return
    28		}
    29		body, err := readBody(r)
    30		if err != nil {
    31			a.fail(w, r, err)
    32			return
    33		}
    34		at, err := sendAtOf(body)
    35		if err != nil {
    36			a.fail(w, r, err)
    37			return
    38		}
    39		id := r.PathValue("id")
    40		a.withReplay(w, r, "POST /api/campaigns/"+id+"/schedule", body, func(tx pgx.Tx) (idem.Stored, error) {
    41			d, err := a.campaigns.Schedule(r.Context(), tx, id, version, at)
    42			if err != nil {
    43				return idem.Stored{}, err
    44			}
    45			return storedJSON(http.StatusOK, d.Version, d)
    46		})
    47	}
    48	
    49	// sendAtOf reads the body's send_at: RFC 3339 with its offset.
    50	func sendAtOf(body []byte) (time.Time, error) {
    51		var in struct {
    52			SendAt string `json:"send_at"`
    53		}
    54		if err := decodeBody(body, scheduleSchema, &in); err != nil {
    55			return time.Time{}, err
    56		}
    57		at, err := time.Parse(time.RFC3339, in.SendAt)
    58		if err != nil {
    59			return time.Time{}, apperr.New(apperr.ValidationFailed, "the request body is invalid").WithFields([]apperr.Field{
    60				{Path: "/send_at", Code: jsonx.CodeSchemaViolation, Params: map[string]any{"format": "date-time"}}})
    61		}
    62		return at, nil
    63	}
    64	
    65	// unscheduleCampaign cancels the plan the person saw: the version in
    66	// If-Match, the planned moment in the body (a plan made since in another tab
    67	// is not cancelled). The campaign is approved again.
    68	func (a *API) unscheduleCampaign(w http.ResponseWriter, r *http.Request) {
    69		version, err := ifMatch(r)
    70		if err != nil {
    71			a.fail(w, r, err)
    72			return
    73		}
    74		body, err := readBody(r)
    75		if err != nil {
    76			a.fail(w, r, err)
    77			return
    78		}
    79		seen, err := sendAtOf(body)
    80		if err != nil {
    81			a.fail(w, r, err)
    82			return
    83		}
    84		id := r.PathValue("id")
    85		a.withReplay(w, r, "DELETE /api/campaigns/"+id+"/schedule", body, func(tx pgx.Tx) (idem.Stored, error) {
    86			d, err := a.campaigns.Unschedule(r.Context(), tx, id, version, seen)
    87			if err != nil {
    88				return idem.Stored{}, err
    89			}
    90			return storedJSON(http.StatusOK, d.Version, d)
    91		})
    92	}
     1	package api
     2	
     3	import (
     4		"context"
     5		"encoding/json"
     6		"errors"
     7		"fmt"
     8		"io"
     9		"net/http"
    10		"strconv"
    11		"time"
    12	
    13		"scc/internal/apperr"
    14		"scc/internal/campaign"
    15		"scc/internal/httpx"
    16		"scc/internal/jsonx"
    17		"scc/internal/llm"
    18	)
    19	
    20	// textsSchema is one text set: the three texts, all required.
    21	func textsSchema() map[string]any {
    22		return map[string]any{
    23			"type": "object", "additionalProperties": false,
    24			"required": []any{"sms_text", "email_subject", "email_body"},
    25			"properties": map[string]any{
    26				"sms_text":      map[string]any{"type": "string"},
    27				"email_subject": map[string]any{"type": "string"},
    28				"email_body":    map[string]any{"type": "string"},
    29			},
    30		}
    31	}
    32	
    33	// contentSchema: the Turkish texts and, for a campaign with more sets, the
    34	// others under "variants" (D30); the service refuses a set the campaign
    35	// does not use.
    36	var contentSchema = mustSchema(func() map[string]any {
    37		s := textsSchema()
    38		s["properties"].(map[string]any)["variants"] = map[string]any{
    39			"type": "object", "maxProperties": 3, "additionalProperties": textsSchema(),
    40		}
    41		return s
    42	}())
    43	
    44	// writeTimeout bounds one write to the browser, below the stream's idle
    45	// limit: a stuck browser must not look like a stalled model.
    46	const writeTimeout = 10 * time.Second
    47	
    48	type sseEvent struct {
    49		name string
    50		data any
    51	}
    52	
    53	// streamObserver turns the step's progress into events (D23). It runs on the
    54	// job's goroutine; the handler alone writes to the response.
    55	type streamObserver struct {
    56		events  chan<- sseEvent
    57		parsers map[int]*jsonx.FieldStream
    58		// fields are the flat answer fields the draft shows as they stream:
    59		// every text of every set the campaign asks for (D30).
    60		fields []string
    61	}
    62	
    63	func (o *streamObserver) Call(n int, kind string, wait time.Duration) {
    64		o.parsers[n] = jsonx.NewFieldStream(o.fields...)
    65		o.events <- sseEvent{"attempt", map[string]any{"n": n, "kind": kind, "wait_ms": wait.Milliseconds()}}
    66	}
    67	
    68	func (o *streamObserver) Text(n int, delta string) {
    69		fs := o.parsers[n]
    70		if fs == nil {
    71			return
    72		}
    73		for _, f := range fs.Write(delta) {
    74			o.events <- sseEvent{"field_delta", map[string]any{"n": n, "field": f.Field, "text": f.Text}}
    75		}
    76	}
    77	
    78	func (o *streamObserver) Fallback(n int, servedModel string) {
    79		o.events <- sseEvent{"fallback", map[string]any{"n": n, "served_model": servedModel}}
    80	}
    81	
    82	// Done reports a draft the user saw but that will not be kept: codes,
    83	// pointers and the public parameters of the issues, never the raw output
    84	// (R7c; campaign.Fields).
    85	func (o *streamObserver) Done(n int, a llm.Attempt) {
    86		if a.Outcome == llm.OutcomeValid {
    87			return
    88		}
    89		fields := campaign.Fields(a.Issues)
    90		errs := make([]httpx.FieldError, len(fields))
    91		for i, f := range fields {
    92			errs[i] = httpx.FieldError{Path: f.Path, Code: f.Code, Params: f.Params}
    93		}
    94		o.events <- sseEvent{"draft_discarded", map[string]any{"n": n, "reason": a.Outcome, "errors": errs}}
    95	}
    96	
    97	func writeNamed(w io.Writer, event string, data any) error {
    98		b, err := json.Marshal(data)
    99		if err != nil {
   100			return err
   101		}
   102		_, err = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b)
   103		return err
   104	}
   105	
   106	// generateContent streams the content generation as server-sent events (R7,
   107	// D23): started, then per call attempt, field_delta, fallback and
   108	// draft_discarded, and last result or error. Errors found before the stream
   109	// starts are plain JSON errors with their status. There is no retry line: a
   110	// reconnect would start a new, paid call (D7).
   111	func (a *API) generateContent(w http.ResponseWriter, r *http.Request) {
   112		version, err := ifMatch(r)
   113		if err != nil {
   114			a.fail(w, r, err)
   115			return
   116		}
   117		body, err := readBody(r)
   118		if err != nil {
   119			a.fail(w, r, err)
   120			return
   121		}
   122		if err := decodeBody(body, generateSchema, &struct{}{}); err != nil {
   123			a.fail(w, r, err)
   124			return
   125		}
   126		id := r.PathValue("id")
   127		job, err := a.campaigns.StartContent(r.Context(), id, version)
   128		if err != nil {
   129			a.fail(w, r, err)
   130			return
   131		}
   132		defer job.Close()
   133	
   134		ctx, cancel := httpx.StreamContext(r)
   135		defer cancel()
   136		rc := http.NewResponseController(w)
   137		h := w.Header()
   138		h.Set("Content-Type", "text/event-stream")
   139		h.Set("Cache-Control", "no-cache")
   140		h.Set("X-Accel-Buffering", "no")
   141		w.WriteHeader(http.StatusOK)
   142	
   143		alive := true
   144		send := func(event string, data any) {
   145			if !alive {
   146				return
   147			}
   148			_ = rc.SetWriteDeadline(time.Now().Add(writeTimeout))
   149			if writeNamed(w, event, data) != nil || rc.Flush() != nil {
   150				alive = false
   151				cancel() // the client is gone: stop the model (Y13)
   152			}
   153		}
   154		send("started", map[string]any{"campaign_id": id})
   155	
   156		events := make(chan sseEvent, 256)
   157		type outcome struct {
   158			d   campaign.Detail
   159			err error
   160		}
   161		done := make(chan outcome, 1)
   162		go func() {
   163			defer func() {
   164				if p := recover(); p != nil {
   165					a.log.Error("panic in content generation", "request_id", RequestID(r.Context()))
   166					done <- outcome{err: apperr.New(apperr.Internal, "internal error")}
   167				}
   168			}()
   169			d, err := job.Run(ctx, &streamObserver{events: events, parsers: map[int]*jsonx.FieldStream{}, fields: job.Fields()})
   170			done <- outcome{d, err}
   171		}()
   172	
   173		ping := time.NewTicker(heartbeat)
   174		defer ping.Stop()
   175		for {
   176			select {
   177			case ev := <-events:
   178				send(ev.name, ev.data)
   179			case <-ping.C:
   180				if alive {
   181					_ = rc.SetWriteDeadline(time.Now().Add(writeTimeout))
   182					if _, err := io.WriteString(w, ": ping\n\n"); err != nil || rc.Flush() != nil {
   183						alive = false
   184						cancel()
   185					}
   186				}
   187			case out := <-done:
   188				for drained := false; !drained; {
   189					select {
   190					case ev := <-events:
   191						send(ev.name, ev.data)
   192					default:
   193						drained = true
   194					}
   195				}
   196				if out.err != nil {
   197					err := out.err
   198					if errors.Is(err, context.Canceled) && ctx.Err() != nil {
   199						// The shutdown or a failed write cut the stream, not a
   200						// fault: the client may try again (Y24).
   201						err = apperr.New(apperr.Unavailable, "the stream was interrupted")
   202					}
   203					_, detail := a.errorDetail(r, err)
   204					send("error", detail)
   205					return
   206				}
   207				send("result", out.d)
   208				return
   209			}
   210		}
   211	}
   212	
   213	// putContent stores texts written or edited by a person (R11).
   214	func (a *API) putContent(w http.ResponseWriter, r *http.Request) {
   215		version, err := ifMatch(r)
   216		if err != nil {
   217			a.fail(w, r, err)
   218			return
   219		}
   220		body, err := readBody(r)
   221		if err != nil {
   222			a.fail(w, r, err)
   223			return
   224		}
   225		var in campaign.ContentInput
   226		if err := decodeBody(body, contentSchema, &in); err != nil {
   227			a.fail(w, r, err)
   228			return
   229		}
   230		d, err := a.campaigns.PutContent(r.Context(), r.PathValue("id"), version, in)
   231		if err != nil {
   232			a.fail(w, r, err)
   233			return
   234		}
   235		writeVersioned(w, http.StatusOK, d.Version, d)
   236	}
   237	
   238	// preview renders the content for a recipient and in the worst case (R10f).
   239	func (a *API) preview(w http.ResponseWriter, r *http.Request) {
   240		var userID int64
   241		if raw := r.URL.Query().Get("user_id"); raw != "" {
   242			v, err := strconv.ParseInt(raw, 10, 64)
   243			if err != nil || v <= 0 {
   244				a.fail(w, r, apperr.New(apperr.ValidationFailed, "user_id must be a positive integer"))
   245				return
   246			}
   247			userID = v
   248		}
   249		p, err := a.campaigns.Preview(r.Context(), r.PathValue("id"), userID)
   250		if err != nil {
   251			a.fail(w, r, err)
   252			return
   253		}
   254		httpx.WriteJSON(w, http.StatusOK, p)
   255	}
     1	package api
     2	
     3	import (
     4		"context"
     5		"math"
     6		"net"
     7		"net/http"
     8		"strconv"
     9		"sync"
    10		"time"
    11	
    12		"scc/internal/apperr"
    13		"scc/internal/llm"
    14	)
    15	
    16	// clientLimiter allows each client n LLM generations per minute on average
    17	// and at most n in a row (R36g): GCRA per client in memory, one emission
    18	// every minute/n with a burst of n. A generation costs model time and money;
    19	// a page or a script that keeps asking is told to wait instead. The limit
    20	// lives in this api process; one api replica is the compose setup (several
    21	// would each allow n). Its clock is the process's own (time.Now): the limit
    22	// is not stored, so the database clock of D9 has no part in it.
    23	type clientLimiter struct {
    24		mu        sync.Mutex
    25		interval  time.Duration
    26		burst     int
    27		tat       map[string]time.Time
    28		lastSweep time.Time
    29	}
    30	
    31	func newClientLimiter(perMinute int) *clientLimiter {
    32		if perMinute <= 0 {
    33			return nil
    34		}
    35		return &clientLimiter{interval: time.Minute / time.Duration(perMinute), burst: perMinute, tat: map[string]time.Time{}}
    36	}
    37	
    38	// allow reports whether key may start a generation at now, else how long to
    39	// wait.
    40	func (l *clientLimiter) allow(key string, now time.Time) (bool, time.Duration) {
    41		l.mu.Lock()
    42		defer l.mu.Unlock()
    43		l.sweep(now)
    44		t := l.tat[key]
    45		if t.Before(now) {
    46			t = now
    47		}
    48		if ahead, slack := t.Sub(now), time.Duration(l.burst-1)*l.interval; ahead > slack {
    49			return false, ahead - slack
    50		}
    51		l.tat[key] = t.Add(l.interval)
    52		return true, 0
    53	}
    54	
    55	// refund gives back the turn of a request that never reached the model.
    56	func (l *clientLimiter) refund(key string, now time.Time) {
    57		l.mu.Lock()
    58		defer l.mu.Unlock()
    59		t, ok := l.tat[key]
    60		if !ok {
    61			return
    62		}
    63		if t = t.Add(-l.interval); t.After(now) {
    64			l.tat[key] = t
    65		} else {
    66			delete(l.tat, key)
    67		}
    68	}
    69	
    70	// sweep forgets idle clients, at most once a minute: a client whose turns
    71	// are all back holds no state.
    72	func (l *clientLimiter) sweep(now time.Time) {
    73		if now.Sub(l.lastSweep) < time.Minute {
    74			return
    75		}
    76		l.lastSweep = now
    77		for k, t := range l.tat {
    78			if !t.After(now) {
    79				delete(l.tat, k)
    80			}
    81		}
    82	}
    83	
    84	// size is the number of clients the limiter holds (tests).
    85	func (l *clientLimiter) size() int {
    86		l.mu.Lock()
    87		defer l.mu.Unlock()
    88		return len(l.tat)
    89	}
    90	
    91	// clientKey is the client the request came from. X-Real-IP is believed only
    92	// from the proxy (trusted): nginx sets it to the real peer and overwrites what
    93	// a browser sent; anyone else could choose it freely and dodge the limit.
    94	func clientKey(r *http.Request, trusted func(net.IP) bool) string {
    95		host, _, err := net.SplitHostPort(r.RemoteAddr)
    96		if err != nil {
    97			host = r.RemoteAddr
    98		}
    99		if peer := net.ParseIP(host); peer != nil && trusted != nil && trusted(peer) {
   100			if ip := net.ParseIP(r.Header.Get("X-Real-IP")); ip != nil {
   101				return ip.String()
   102			}
   103		}
   104		return host
   105	}
   106	
   107	// ProxyTrust trusts the addresses the proxy's host name resolves to (the web
   108	// service, D16), looked up at most every 30 s.
   109	func ProxyTrust(host string) func(net.IP) bool {
   110		var (
   111			mu      sync.Mutex
   112			addrs   []net.IP
   113			fetched time.Time
   114		)
   115		return func(ip net.IP) bool {
   116			mu.Lock()
   117			defer mu.Unlock()
   118			if time.Since(fetched) > 30*time.Second {
   119				ctx, cancel := context.WithTimeout(context.Background(), time.Second)
   120				found, err := net.DefaultResolver.LookupIPAddr(ctx, host)
   121				cancel()
   122				if err == nil {
   123					addrs = addrs[:0]
   124					for _, a := range found {
   125						addrs = append(addrs, a.IP)
   126					}
   127					fetched = time.Now()
   128				}
   129			}
   130			for _, a := range addrs {
   131				if a.Equal(ip) {
   132					return true
   133				}
   134			}
   135			return false
   136		}
   137	}
   138	
   139	// llmLimited wraps an LLM generation route with the client limit: over it,
   140	// 429 RATE_LIMITED with Retry-After and the wait in whole seconds. A request
   141	// that ends before any model call gives its turn back.
   142	func (a *API) llmLimited(next http.HandlerFunc) http.HandlerFunc {
   143		if a.llmLimit == nil {
   144			return next
   145		}
   146		return func(w http.ResponseWriter, r *http.Request) {
   147			key := clientKey(r, a.trustProxy)
   148			ok, wait := a.llmLimit.allow(key, time.Now())
   149			if !ok {
   150				secs := int(math.Ceil(wait.Seconds()))
   151				w.Header().Set("Retry-After", strconv.Itoa(secs))
   152				a.fail(w, r, apperr.New(apperr.RateLimited, "too many LLM requests from this client").With("retry_after", secs))
   153				return
   154			}
   155			ctx, calls := llm.WithCallCounter(r.Context())
   156			next(w, r.WithContext(ctx))
   157			if calls.Load() == 0 {
   158				a.llmLimit.refund(key, time.Now())
   159			}
   160		}
   161	}
```

#### Araç sonucu

```
     1	// Package idem stores the responses of repeated requests (D13, R33a).
     2	//
     3	// The record is written in the same transaction as the request's effect. A
     4	// concurrent request with the same key blocks on the uncommitted row until
     5	// the first commits (then it replays the stored response) or rolls back (then
     6	// it proceeds itself). Only 2xx responses are stored: an error rolls the
     7	// effect back together with the key.
     8	package idem
     9	
    10	import (
    11		"context"
    12		"crypto/sha256"
    13		"errors"
    14		"fmt"
    15		"time"
    16	
    17		"github.com/jackc/pgx/v5"
    18		"github.com/jackc/pgx/v5/pgconn"
    19	)
    20	
    21	// Outcome of Begin.
    22	type Outcome int
    23	
    24	// Outcomes.
    25	const (
    26		// Fresh: the key is new; run the effect and call Complete.
    27		Fresh Outcome = iota
    28		// Replay: the key was used with the same request; return Stored.
    29		Replay
    30		// Mismatch: the key was used with a different request (422).
    31		Mismatch
    32	)
    33	
    34	// Stored is a recorded response.
    35	type Stored struct {
    36		Status  int               `json:"-"`
    37		Headers map[string]string `json:"-"`
    38		Body    []byte            `json:"-"`
    39	}
    40	
    41	// Hash identifies a request: its scope and its exact body bytes.
    42	func Hash(scope string, body []byte) [32]byte {
    43		h := sha256.New()
    44		h.Write([]byte(scope))
    45		h.Write([]byte{0})
    46		h.Write(body)
    47		var out [32]byte
    48		copy(out[:], h.Sum(nil))
    49		return out
    50	}
    51	
    52	// Begin claims (scope, key) inside tx.
    53	func Begin(ctx context.Context, tx pgx.Tx, scope, key string, hash [32]byte) (Outcome, *Stored, error) {
    54		var inserted int
    55		err := tx.QueryRow(ctx,
    56			`INSERT INTO idempotency_keys (scope, key, request_hash) VALUES ($1, $2, $3)
    57			 ON CONFLICT (scope, key) DO NOTHING RETURNING 1`, scope, key, hash[:]).Scan(&inserted)
    58		switch {
    59		case err == nil:
    60			return Fresh, nil, nil
    61		case !errors.Is(err, pgx.ErrNoRows):
    62			return 0, nil, fmt.Errorf("claim idempotency key: %w", err)
    63		}
    64	
    65		var (
    66			stored  Stored
    67			reqHash []byte
    68			status  *int16
    69		)
    70		err = tx.QueryRow(ctx,
    71			`SELECT request_hash, response_status, response_headers, response_body
    72			 FROM idempotency_keys WHERE scope = $1 AND key = $2`, scope, key).
    73			Scan(&reqHash, &status, &stored.Headers, &stored.Body)
    74		if err != nil {
    75			return 0, nil, fmt.Errorf("read idempotency key: %w", err)
    76		}
    77		if string(reqHash) != string(hash[:]) {
    78			return Mismatch, nil, nil
    79		}
    80		if status == nil {
    81			// Committed rows always carry a response; this means a stored row
    82			// from a bug or a manual edit. Refuse instead of guessing.
    83			return 0, nil, errors.New("idempotency key has no stored response")
    84		}
    85		stored.Status = int(*status)
    86		return Replay, &stored, nil
    87	}
    88	
    89	// Complete records the 2xx response of a Fresh key, in the same transaction.
    90	func Complete(ctx context.Context, tx pgx.Tx, scope, key string, st Stored) error {
    91		if st.Status < 200 || st.Status > 299 {
    92			return fmt.Errorf("idempotency: only 2xx responses are stored, got %d", st.Status)
    93		}
    94		if st.Headers == nil {
    95			st.Headers = map[string]string{}
    96		}
    97		tag, err := tx.Exec(ctx,
    98			`UPDATE idempotency_keys SET response_status = $3, response_headers = $4, response_body = $5
    99			 WHERE scope = $1 AND key = $2 AND response_status IS NULL`, scope, key, st.Status, st.Headers, st.Body)
   100		if err != nil {
   101			return fmt.Errorf("store idempotent response: %w", err)
   102		}
   103		if tag.RowsAffected() != 1 {
   104			return errors.New("idempotency key was not claimed in this transaction")
   105		}
   106		return nil
   107	}
   108	
   109	// Sweep deletes the records older than olderThan (D13: 24 h).
   110	func Sweep(ctx context.Context, db interface {
   111		Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
   112	}, olderThan time.Duration) (int64, error) {
   113		tag, err := db.Exec(ctx, `DELETE FROM idempotency_keys
   114			WHERE created_at < clock.app_now() - $1::bigint * interval '1 microsecond'`, olderThan.Microseconds())
   115		if err != nil {
   116			return 0, fmt.Errorf("sweep idempotency keys: %w", err)
   117		}
   118		return tag.RowsAffected(), nil
   119	}
     1	// Package httpx holds the HTTP plumbing shared by every service: server
     2	// timeouts, graceful shutdown, health endpoints and the JSON error envelope.
     3	package httpx
     4	
     5	import (
     6		"context"
     7		"encoding/json"
     8		"errors"
     9		"fmt"
    10		"log/slog"
    11		"net"
    12		"net/http"
    13		"slices"
    14		"time"
    15	)
    16	
    17	// ShutdownGrace is how long in-flight requests get after SIGTERM (R35a: <= 10 s).
    18	const ShutdownGrace = 10 * time.Second
    19	
    20	// ReadyTimeout bounds every readiness probe (R23b: unhealthy within 5 s).
    21	const ReadyTimeout = 2 * time.Second
    22	
    23	// NewServer returns a server with conservative timeouts. WriteTimeout is left
    24	// unset on purpose: SSE responses will stream for minutes.
    25	func NewServer(h http.Handler) *http.Server {
    26		return &http.Server{
    27			Handler:           h,
    28			ReadHeaderTimeout: 5 * time.Second,
    29			IdleTimeout:       120 * time.Second,
    30		}
    31	}
    32	
    33	type shutdownKey struct{}
    34	
    35	// Serve accepts connections on ln until ctx is done, then drains in-flight
    36	// requests for at most grace. Long-lived responses (SSE) end as soon as the
    37	// shutdown starts (StreamContext), so they do not hold the drain for the whole
    38	// grace period.
    39	func Serve(ctx context.Context, srv *http.Server, ln net.Listener, log *slog.Logger, grace time.Duration) error {
    40		streams, stopStreams := context.WithCancel(context.Background())
    41		defer stopStreams()
    42		srv.BaseContext = func(net.Listener) context.Context {
    43			return context.WithValue(context.Background(), shutdownKey{}, streams)
    44		}
    45		srv.RegisterOnShutdown(stopStreams)
    46	
    47		errCh := make(chan error, 1)
    48		go func() { errCh <- srv.Serve(ln) }()
    49		log.Info("http server started", "addr", ln.Addr().String())
    50	
    51		select {
    52		case err := <-errCh:
    53			if errors.Is(err, http.ErrServerClosed) {
    54				return nil
    55			}
    56			return err
    57		case <-ctx.Done():
    58		}
    59	
    60		log.Info("shutting down", "grace", grace.String())
    61		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), grace)
    62		defer cancel()
    63		if err := srv.Shutdown(shutdownCtx); err != nil {
    64			return fmt.Errorf("graceful shutdown: %w", err)
    65		}
    66		if err := <-errCh; err != nil && !errors.Is(err, http.ErrServerClosed) {
    67			return err
    68		}
    69		log.Info("stopped")
    70		return nil
    71	}
    72	
    73	// ListenAndServe listens on addr and calls Serve.
    74	func ListenAndServe(ctx context.Context, addr string, h http.Handler, log *slog.Logger) error {
    75		ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
    76		if err != nil {
    77			return fmt.Errorf("listen %s: %w", addr, err)
    78		}
    79		return Serve(ctx, NewServer(h), ln, log, ShutdownGrace)
    80	}
    81	
    82	// StreamContext returns a context that ends when the request ends or when the
    83	// server starts shutting down. Streaming handlers use it; ordinary requests
    84	// keep r.Context() and finish normally during the drain.
    85	func StreamContext(r *http.Request) (context.Context, context.CancelFunc) {
    86		ctx, cancel := context.WithCancel(r.Context())
    87		streams, ok := r.Context().Value(shutdownKey{}).(context.Context)
    88		if !ok {
    89			return ctx, cancel
    90		}
    91		stop := context.AfterFunc(streams, cancel)
    92		return ctx, func() {
    93			stop()
    94			cancel()
    95		}
    96	}
    97	
    98	// Check reports whether a dependency is usable.
    99	type Check func(ctx context.Context) error
   100	
   101	// Liveness answers 200 while the process is up.
   102	func Liveness(service string) http.HandlerFunc {
   103		return func(w http.ResponseWriter, _ *http.Request) {
   104			WriteJSON(w, http.StatusOK, map[string]any{"status": "ok", "service": service})
   105		}
   106	}
   107	
   108	// Readiness runs every check within timeout and answers 200 when all pass,
   109	// 503 otherwise. Check names are reported; error details are only logged.
   110	func Readiness(service string, timeout time.Duration, checks map[string]Check, log *slog.Logger) http.HandlerFunc {
   111		names := make([]string, 0, len(checks))
   112		for name := range checks {
   113			names = append(names, name)
   114		}
   115		slices.Sort(names)
   116	
   117		return func(w http.ResponseWriter, r *http.Request) {
   118			ctx, cancel := context.WithTimeout(r.Context(), timeout)
   119			defer cancel()
   120	
   121			results := make(map[string]string, len(names))
   122			ready := true
   123			for _, name := range names {
   124				if err := checks[name](ctx); err != nil {
   125					ready = false
   126					results[name] = "fail"
   127					log.Warn("readiness check failed", "check", name, "error", err.Error())
   128					continue
   129				}
   130				results[name] = "ok"
   131			}
   132	
   133			status, state := http.StatusOK, "ok"
   134			if !ready {
   135				status, state = http.StatusServiceUnavailable, "unavailable"
   136			}
   137			WriteJSON(w, status, map[string]any{"status": state, "service": service, "checks": results})
   138		}
   139	}
   140	
   141	// ErrorBody is the API error envelope (Y24): a stable machine code, optional
   142	// parameters and an English developer message. The UI renders Turkish text
   143	// from the code.
   144	type ErrorBody struct {
   145		Error ErrorDetail `json:"error"`
   146	}
   147	
   148	// ErrorDetail is the content of ErrorBody. Errors lists field-level problems
   149	// (JSON pointer path, machine code, parameters) when there are any.
   150	type ErrorDetail struct {
   151		Code    string         `json:"code"`
   152		Message string         `json:"message"`
   153		Params  map[string]any `json:"params,omitempty"`
   154		Errors  []FieldError   `json:"errors,omitempty"`
   155	}
   156	
   157	// FieldError is one field-level validation problem.
   158	type FieldError struct {
   159		Path   string         `json:"path"`
   160		Code   string         `json:"code"`
   161		Params map[string]any `json:"params,omitempty"`
   162	}
   163	
   164	// WriteError writes the error envelope.
   165	func WriteError(w http.ResponseWriter, status int, code, message string) {
   166		WriteJSON(w, status, ErrorBody{Error: ErrorDetail{Code: code, Message: message}})
   167	}
   168	
   169	// NotFound answers every unknown /api/ path with a JSON 404, which also proves
   170	// that the web proxy reaches the Go service rather than serving its own page.
   171	func NotFound(w http.ResponseWriter, _ *http.Request) {
   172		WriteError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
   173	}
   174	
   175	// WriteJSON encodes v as the response body.
   176	func WriteJSON(w http.ResponseWriter, status int, v any) {
   177		w.Header().Set("Content-Type", "application/json; charset=utf-8")
   178		w.Header().Set("X-Content-Type-Options", "nosniff")
   179		w.WriteHeader(status)
   180		_ = json.NewEncoder(w).Encode(v)
   181	}
     1	// Package live produces the campaign status snapshots behind /stats and the
     2	// SSE dashboard (D7, R20, R21). A snapshot comes from one statement, so it is
     3	// one MVCC view: sent + failed + skipped + unfinished = total, always (R20c).
     4	package live
     5	
     6	import (
     7		"context"
     8		"encoding/json"
     9		"errors"
    10		"fmt"
    11		"log/slog"
    12		"sync"
    13		"time"
    14	
    15		"github.com/jackc/pgx/v5"
    16	
    17		"scc/internal/apperr"
    18	)
    19	
    20	// Counters are message counts by status.
    21	type Counters struct {
    22		Total    int `json:"total"`
    23		Pending  int `json:"pending"`
    24		InFlight int `json:"in_flight"`
    25		Retry    int `json:"retry"`
    26		Sent     int `json:"sent"`
    27		Failed   int `json:"failed"`
    28		Skipped  int `json:"skipped"`
    29	}
    30	
    31	func (c *Counters) add(status string, n int) {
    32		c.Total += n
    33		switch status {
    34		case "pending":
    35			c.Pending += n
    36		case "in_flight":
    37			c.InFlight += n
    38		case "retry":
    39			c.Retry += n
    40		case "sent":
    41			c.Sent += n
    42		case "failed":
    43			c.Failed += n
    44		case "skipped":
    45			c.Skipped += n
    46		}
    47	}
    48	
    49	// Channel is one channel's counters and its rates (R20a, D24): sent per
    50	// second, provider requests per second (retries included: what the rate
    51	// limit counts), the attempts and the 429s so far.
    52	type Channel struct {
    53		Counters
    54		SentPerSecond     float64 `json:"sent_per_s"`
    55		RequestsPerSecond float64 `json:"requests_per_s"`
    56		Attempts          int     `json:"attempts"`
    57		Throttled         int     `json:"throttled"`
    58	}
    59	
    60	// Snapshot is the full campaign status. Seq numbers the distinct snapshots
    61	// of one stream; a reconnect starts with a full snapshot (D7).
    62	type Snapshot struct {
    63		Seq            int64              `json:"seq"`
    64		CampaignID     string             `json:"campaign_id"`
    65		Status         string             `json:"status"`
    66		Version        int                `json:"version"`
    67		Expanding      bool               `json:"expanding"` // sending, messages not created yet (R14a)
    68		Totals         Counters           `json:"totals"`
    69		Channels       map[string]Channel `json:"channels"`
    70		FailureReasons map[string]int     `json:"failure_reasons"`
    71		SkipReasons    map[string]int     `json:"skip_reasons"`
    72		// Variants are the counters per text set (D30) when a campaign sends
    73		// more than one: the arms of an A/B test, the languages.
    74		Variants map[string]Counters `json:"variants,omitempty"`
    75		Progress float64             `json:"progress"`
    76		AsOf     time.Time           `json:"as_of"`
    77	}
    78	
    79	// key identifies the content of a snapshot apart from Seq and AsOf, which
    80	// change on every poll.
    81	func (s Snapshot) key() string {
    82		s.Seq, s.AsOf = 0, time.Time{}
    83		b, _ := json.Marshal(s)
    84		return string(b)
    85	}
    86	
    87	// Querier is satisfied by pgxpool.Pool and pgx.Tx.
    88	type Querier interface {
    89		Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
    90	}
    91	
    92	// rateWindow is the window of the per-channel rates; requestLag ends the
    93	// request window a second ago, because an attempt is recorded only once its
    94	// answer is in (D24).
    95	const (
    96		rateWindow = 5
    97		requestLag = 1
    98	)
    99	
   100	// snapshotSQL is one statement, so every number comes from one MVCC snapshot
   101	// and the counters always add up (R20c): the messages by channel, status and
   102	// reason, and the attempts by channel.
   103	const snapshotSQL = `SELECT c.status, c.version, c.status = 'sending' AND c.expanded_at IS NULL, clock.app_now(), g.kind, g.channel, g.status, g.reason, g.n, g.recent, g.throttled, g.variant
   104	FROM campaigns c
   105	LEFT JOIN LATERAL (
   106	    SELECT 'm' AS kind, m.channel, m.status, m.reason, count(*) AS n,
   107	           count(*) FILTER (WHERE m.sent_at > clock.app_now() - make_interval(secs => $2)) AS recent,
   108	           0::bigint AS throttled, m.variant
   109	    FROM messages m WHERE m.campaign_id = c.id GROUP BY m.channel, m.status, m.reason, m.variant
   110	    UNION ALL
   111	    SELECT 'a', a.channel, NULL, NULL, count(*),
   112	           count(*) FILTER (WHERE a.started_at > clock.app_now() - make_interval(secs => $2 + $3)
   113	                              AND a.started_at <= clock.app_now() - make_interval(secs => $3)),
   114	           count(*) FILTER (WHERE a.http_status = 429), NULL
   115	    FROM send_attempts a WHERE a.campaign_id = c.id GROUP BY a.channel
   116	) g ON true
   117	WHERE c.id = $1`
   118	
   119	// Read returns the current snapshot of a campaign (Seq 0).
   120	func Read(ctx context.Context, q Querier, campaignID string) (Snapshot, error) {
   121		rows, err := q.Query(ctx, snapshotSQL, campaignID, float64(rateWindow), float64(requestLag))
   122		if err != nil {
   123			return Snapshot{}, fmt.Errorf("read snapshot: %w", err)
   124		}
   125		defer rows.Close()
   126		s := Snapshot{
   127			CampaignID:     campaignID,
   128			Channels:       map[string]Channel{},
   129			FailureReasons: map[string]int{},
   130			SkipReasons:    map[string]int{},
   131		}
   132		found := false
   133		for rows.Next() {
   134			var (
   135				kind, channel, mstatus, reason, variant *string
   136				n, recent, throttled                    *int
   137			)
   138			if err := rows.Scan(&s.Status, &s.Version, &s.Expanding, &s.AsOf, &kind, &channel, &mstatus, &reason, &n, &recent, &throttled, &variant); err != nil {
   139				return Snapshot{}, fmt.Errorf("scan snapshot: %w", err)
   140			}
   141			found = true
   142			if channel == nil {
   143				continue
   144			}
   145			ch := s.Channels[*channel]
   146			if *kind == "a" {
   147				ch.Attempts += *n
   148				ch.RequestsPerSecond += float64(*recent) / rateWindow
   149				ch.Throttled += *throttled
   150				s.Channels[*channel] = ch
   151				continue
   152			}
   153			ch.add(*mstatus, *n)
   154			ch.SentPerSecond += float64(*recent) / rateWindow
   155			s.Channels[*channel] = ch
   156			s.Totals.add(*mstatus, *n)
   157			if variant != nil {
   158				if s.Variants == nil {
   159					s.Variants = map[string]Counters{}
   160				}
   161				v := s.Variants[*variant]
   162				v.add(*mstatus, *n)
   163				s.Variants[*variant] = v
   164			}
   165			if reason != nil {
   166				switch *mstatus {
   167				case "failed":
   168					s.FailureReasons[*reason] += *n
   169				case "skipped":
   170					s.SkipReasons[*reason] += *n
   171				}
   172			}
   173		}
   174		if err := rows.Err(); err != nil {
   175			return Snapshot{}, fmt.Errorf("read snapshot: %w", err)
   176		}
   177		if !found {
   178			return Snapshot{}, apperr.New(apperr.NotFound, "campaign not found")
   179		}
   180		if s.Totals.Total > 0 {
   181			done := s.Totals.Sent + s.Totals.Failed + s.Totals.Skipped
   182			s.Progress = float64(done) / float64(s.Totals.Total)
   183		}
   184		// One set is the campaign's only text: no per-variant counters.
   185		if len(s.Variants) < 2 {
   186			s.Variants = nil
   187		}
   188		return s, nil
   189	}
   190	
   191	// Hub runs one poller per watched campaign and fans its snapshots out to the
   192	// subscribers (D7): N viewers cost one query per interval, not N.
   193	type Hub struct {
   194		db       Querier
   195		interval time.Duration
   196		log      *slog.Logger
   197	
   198		mu    sync.Mutex
   199		feeds map[string]*feed
   200	}
   201	
   202	type feed struct {
   203		subs map[chan Snapshot]struct{}
   204		last *Snapshot
   205		key  string
   206		seq  int64
   207		stop context.CancelFunc
   208	}
   209	
   210	// NewHub returns a hub polling every interval (500 ms in production).
   211	func NewHub(db Querier, interval time.Duration, log *slog.Logger) *Hub {
   212		return &Hub{db: db, interval: interval, log: log, feeds: map[string]*feed{}}
   213	}
   214	
   215	// Subscribe returns a channel that receives the campaign's snapshots: the
   216	// latest one at once (if known), then each change. A slow subscriber only
   217	// ever misses intermediate snapshots, never the latest. Call cancel to stop.
   218	func (h *Hub) Subscribe(campaignID string) (<-chan Snapshot, func()) {
   219		ch := make(chan Snapshot, 1)
   220		h.mu.Lock()
   221		f, ok := h.feeds[campaignID]
   222		if !ok {
   223			ctx, stop := context.WithCancel(context.Background())
   224			f = &feed{subs: map[chan Snapshot]struct{}{}, stop: stop}
   225			h.feeds[campaignID] = f
   226			go h.poll(ctx, campaignID, f)
   227		}
   228		f.subs[ch] = struct{}{}
   229		if f.last != nil {
   230			ch <- *f.last
   231		}
   232		h.mu.Unlock()
   233	
   234		return ch, func() {
   235			h.mu.Lock()
   236			defer h.mu.Unlock()
   237			delete(f.subs, ch)
   238			if len(f.subs) == 0 && h.feeds[campaignID] == f {
   239				f.stop()
   240				delete(h.feeds, campaignID)
   241			}
   242		}
   243	}
   244	
   245	func (h *Hub) poll(ctx context.Context, campaignID string, f *feed) {
   246		t := time.NewTicker(h.interval)
   247		defer t.Stop()
   248		for {
   249			h.once(ctx, campaignID, f)
   250			select {
   251			case <-ctx.Done():
   252				return
   253			case <-t.C:
   254			}
   255		}
   256	}
   257	
   258	func (h *Hub) once(ctx context.Context, campaignID string, f *feed) {
   259		s, err := Read(ctx, h.db, campaignID)
   260		if err != nil {
   261			var ae *apperr.Error
   262			if !errors.As(err, &ae) && ctx.Err() == nil {
   263				h.log.Warn("snapshot poll failed", "campaign_id", campaignID, "error", err.Error())
   264			}
   265			return
   266		}
   267		h.mu.Lock()
   268		defer h.mu.Unlock()
   269		if k := s.key(); k != f.key {
   270			f.seq++
   271			s.Seq = f.seq
   272			f.key = k
   273			f.last = &s
   274			for sub := range f.subs {
   275				select { // keep only the latest snapshot in the buffer
   276				case <-sub:
   277				default:
   278				}
   279				sub <- s
   280			}
   281		}
   282	}
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -n \"ids.Valid\\|func (s \\*Service) \\(List\\|Get\\|LLMCalls\\|Preview\\|Schedule\\|Unschedule\\)\\b\" -r campaign/*.go | grep -v _test | head -40; grep -rn \"func (s \\*Service) List\" campaign/",
 "description": "Find id validation and List in campaign service"
}
```

#### Araç sonucu

```
campaign/approve.go:201:	if !ids.Valid(id) {
campaign/approve.go:314:	if !ids.Valid(id) {
campaign/content.go:133:	if !ids.Valid(id) {
campaign/content.go:248:	if !ids.Valid(id) {
campaign/content.go:331:func (s *Service) Preview(ctx context.Context, id string, userID int64) (Preview, error) {
campaign/content.go:332:	if !ids.Valid(id) {
campaign/llmcalls.go:45:func (s *Service) LLMCalls(ctx context.Context, id string) ([]LLMCall, error) {
campaign/generate.go:48:	if !ids.Valid(id) {
campaign/schedule.go:36:func (s *Service) Schedule(ctx context.Context, tx pgx.Tx, id string, version int, sendAt time.Time) (Detail, error) {
campaign/schedule.go:37:	if !ids.Valid(id) {
campaign/schedule.go:93:func (s *Service) Unschedule(ctx context.Context, tx pgx.Tx, id string, version int, seen time.Time) (Detail, error) {
campaign/schedule.go:94:	if !ids.Valid(id) {
campaign/service.go:111:func (s *Service) Get(ctx context.Context, id string) (Detail, error) {
campaign/service.go:112:	if !ids.Valid(id) {
campaign/service.go:193:	if !ids.Valid(id) {
campaign/service.go:247:	if !ids.Valid(id) {
campaign/service.go:346:func (s *Service) List(ctx context.Context, limit int, rawCursor, status string) ([]Summary, string, error) {
campaign/service.go:398:	if !ids.Valid(c.ID) {
campaign/service.go:346:func (s *Service) List(ctx context.Context, limit int, rawCursor, status string) ([]Summary, string, error) {
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && sed -n 330,430p campaign/service.go; cat -n campaign/llmcalls.go; cat -n campaign/schedule.go",
 "description": "Read List, LLMCalls, schedule service"
}
```

#### Araç sonucu

```
	if _, ok := p["detail"]; !ok {
		return p
	}
	out := make(map[string]any, len(p))
	for k, v := range p {
		if k != "detail" {
			out[k] = v
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// List returns campaigns newest first. The cursor is opaque to clients.
func (s *Service) List(ctx context.Context, limit int, rawCursor, status string) ([]Summary, string, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	// D29: an optional status filter, one of the state machine's statuses.
	if status != "" && !slices.Contains(Statuses, Status(status)) {
		return nil, "", apperr.New(apperr.ValidationFailed, "unknown status").WithFields([]apperr.Field{
			{Path: "/status", Code: jsonx.CodeSchemaViolation, Params: map[string]any{"enum": Statuses}}})
	}
	var after *cursor
	if rawCursor != "" {
		c, err := decodeCursor(rawCursor)
		if err != nil {
			return nil, "", apperr.New(apperr.ValidationFailed, "invalid cursor")
		}
		after = &c
	}
	items, err := list(ctx, s.db, limit+1, after, status)
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(items) > limit {
		items = items[:limit]
		last := items[len(items)-1]
		next = encodeCursor(cursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}
	for i := range items {
		items[i].Brief = textx.Truncate(items[i].Brief, 140)
	}
	return items, next, nil
}

type cursor struct {
	CreatedAt time.Time `json:"t"`
	ID        string    `json:"id"`
}

func encodeCursor(c cursor) string {
	b, _ := json.Marshal(c)
	return base64.RawURLEncoding.EncodeToString(b)
}

func decodeCursor(s string) (cursor, error) {
	var c cursor
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return c, err
	}
	if !ids.Valid(c.ID) {
		return c, errors.New("invalid cursor id")
	}
	return c, nil
}

// checkBrief normalizes (NFC, trimmed) and checks the length in code points
// (R1, Y4).
func checkBrief(s string) (string, error) {
	brief := textx.TrimSpace(textx.NFC(s))
	n := textx.Len(brief)
	switch {
	case n == 0:
		return "", apperr.New(apperr.BriefEmpty, "the brief is empty")
	case n < BriefMin:
		return "", apperr.New(apperr.BriefTooShort, "the brief is too short").With("min", BriefMin).With("length", n)
	case n > BriefMax:
		return "", apperr.New(apperr.BriefTooLong, "the brief is too long").With("max", BriefMax).With("length", n)
	}
	return brief, nil
}

// checkChannels accepts a non-empty subset of sms and email and returns it in
// canonical order.
func checkChannels(in []string) ([]string, error) {
	var out []string
	for _, ch := range segment.Channels {
		if slices.Contains(in, ch.Name) {
			out = append(out, ch.Name)
		}
	}
	for _, c := range in {
		if _, ok := segment.ChannelByName(c); !ok {
     1	package campaign
     2	
     3	import (
     4		"context"
     5		"encoding/json"
     6		"fmt"
     7		"time"
     8	
     9		"github.com/jackc/pgx/v5"
    10	
    11		"scc/internal/apperr"
    12	)
    13	
    14	// LLMCall is one recorded model call as the campaign page shows it (R32d):
    15	// what the model produced and what the validators said about it. The raw
    16	// output is data: the page prints it as text (R30b).
    17	type LLMCall struct {
    18		ID               string          `json:"id"`
    19		Step             string          `json:"step"`
    20		RunID            string          `json:"run_id"`
    21		Attempt          int             `json:"attempt"`
    22		Kind             string          `json:"kind"`
    23		Outcome          string          `json:"outcome"`
    24		Provider         string          `json:"provider"`
    25		PromptVersion    string          `json:"prompt_version"`
    26		Model            string          `json:"model"`
    27		ServedModel      *string         `json:"served_model"`
    28		FallbackUsed     bool            `json:"fallback_used"`
    29		Effort           string          `json:"effort"`
    30		Stream           bool            `json:"stream"`
    31		LatencyMS        int64           `json:"latency_ms"`
    32		FirstEventMS     *int64          `json:"first_event_ms"`
    33		HTTPStatus       *int            `json:"http_status"`
    34		InputTokens      *int64          `json:"input_tokens"`
    35		OutputTokens     *int64          `json:"output_tokens"`
    36		StopReason       *string         `json:"stop_reason"`
    37		RefusalCategory  *string         `json:"refusal_category"`
    38		ErrorCode        *string         `json:"error_code"`
    39		ValidationErrors json.RawMessage `json:"validation_errors"`
    40		RawOutput        *string         `json:"raw_output"`
    41		CreatedAt        time.Time       `json:"created_at"`
    42	}
    43	
    44	// LLMCalls lists every recorded model call of a campaign, oldest first.
    45	func (s *Service) LLMCalls(ctx context.Context, id string) ([]LLMCall, error) {
    46		var exists bool
    47		if err := s.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM campaigns WHERE id = $1)`, id).Scan(&exists); err != nil {
    48			return nil, fmt.Errorf("llm calls: %w", err)
    49		}
    50		if !exists {
    51			return nil, apperr.New(apperr.NotFound, "campaign not found")
    52		}
    53		rows, err := s.db.Query(ctx, `SELECT id::text, step, run_id::text, attempt, kind, outcome, provider, prompt_version,
    54				model, served_model, fallback_used, effort, stream, latency_ms, first_event_ms, http_status,
    55				input_tokens, output_tokens, stop_reason, refusal_category, error_code,
    56				coalesce(validation_errors, '[]'::jsonb), raw_output, created_at
    57			FROM llm_calls WHERE campaign_id = $1 ORDER BY created_at, attempt`, id)
    58		if err != nil {
    59			return nil, fmt.Errorf("llm calls: %w", err)
    60		}
    61		calls, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (LLMCall, error) {
    62			var c LLMCall
    63			err := row.Scan(&c.ID, &c.Step, &c.RunID, &c.Attempt, &c.Kind, &c.Outcome, &c.Provider, &c.PromptVersion,
    64				&c.Model, &c.ServedModel, &c.FallbackUsed, &c.Effort, &c.Stream, &c.LatencyMS, &c.FirstEventMS, &c.HTTPStatus,
    65				&c.InputTokens, &c.OutputTokens, &c.StopReason, &c.RefusalCategory, &c.ErrorCode,
    66				&c.ValidationErrors, &c.RawOutput, &c.CreatedAt)
    67			return c, err
    68		})
    69		if err != nil {
    70			return nil, fmt.Errorf("llm calls: %w", err)
    71		}
    72		return calls, nil
    73	}
     1	package campaign
     2	
     3	import (
     4		"context"
     5		"errors"
     6		"fmt"
     7		"time"
     8	
     9		"github.com/jackc/pgx/v5"
    10		"github.com/jackc/pgx/v5/pgxpool"
    11	
    12		"scc/internal/apperr"
    13		"scc/internal/ids"
    14		"scc/internal/segment"
    15	)
    16	
    17	// Scheduled send (D28): an approved campaign is planned for a later moment
    18	// instead of being sent at once. The plan is a row state (scheduled, send_at)
    19	// in the database, so it survives restarts. When the moment comes the worker
    20	// starts it exactly like Send: the audience of that moment is frozen, so a
    21	// rule with "son 30 gün" is measured then, not when it was planned.
    22	const (
    23		// ScheduleMinLead is how far ahead a plan must be at least.
    24		ScheduleMinLead = time.Minute
    25		// ScheduleMaxAhead is how far ahead a plan may be at most.
    26		ScheduleMaxAhead = 30 * 24 * time.Hour
    27	)
    28	
    29	// Schedule plans an approved campaign at the version the person saw. The
    30	// approval stays; the estimate is the reachable audience of now per
    31	// approved channel. The state is checked before the moment, so a planned
    32	// campaign answers CAMPAIGN_SCHEDULED whatever moment is asked; a running
    33	// generation blocks the plan like it blocks Send (its result would be
    34	// refused afterwards). The moment is kept to the second: the cancel names
    35	// it back (Unschedule).
    36	func (s *Service) Schedule(ctx context.Context, tx pgx.Tx, id string, version int, sendAt time.Time) (Detail, error) {
    37		if !ids.Valid(id) {
    38			return Detail{}, notFound()
    39		}
    40		sendAt = sendAt.Truncate(time.Second)
    41		var (
    42			segID    string
    43			channels []string
    44			now      time.Time
    45		)
    46		err := tx.QueryRow(ctx, `SELECT approved_segment_version_id::text, approved_channels, clock.app_now() FROM campaigns
    47			WHERE id = $1 AND version = $2 AND status = ANY($3::text[])
    48			  AND (gen_lease_until IS NULL OR gen_lease_until <= clock.app_now()) FOR UPDATE`,
    49			id, version, fromStates(Schedule)).Scan(&segID, &channels, &now)
    50		if errors.Is(err, pgx.ErrNoRows) {
    51			if err := diagnose(ctx, tx, id, version, Schedule); err != nil {
    52				return Detail{}, err
    53			}
    54			return Detail{}, apperr.New(apperr.GenerationInProgress, blockerMessages[apperr.GenerationInProgress])
    55		}
    56		if err != nil {
    57			return Detail{}, fmt.Errorf("read campaign: %w", err)
    58		}
    59		if sendAt.Before(now.Add(ScheduleMinLead)) {
    60			return Detail{}, apperr.New(apperr.SendAtInPast, "send_at must be at least a minute ahead").
    61				With("min_seconds", int(ScheduleMinLead.Seconds()))
    62		}
    63		if sendAt.After(now.Add(ScheduleMaxAhead)) {
    64			return Detail{}, apperr.New(apperr.SendAtTooFar, "send_at is too far ahead").
    65				With("max_days", int(ScheduleMaxAhead.Hours()/24))
    66		}
    67		seg, err := getSegmentVersion(ctx, tx, segID)
    68		if err != nil {
    69			return Detail{}, err
    70		}
    71		counts, err := segment.Count(ctx, tx, seg.Rule)
    72		if err != nil {
    73			return Detail{}, err
    74		}
    75		estimate := map[string]int{}
    76		for _, ch := range channels {
    77			estimate[ch] = counts.Channel(ch).Reachable
    78		}
    79		if _, err := tx.Exec(ctx, `UPDATE campaigns SET status = $3, send_at = $4, schedule_estimate = $5,
    80			schedule_failure = NULL, updated_at = clock.app_now()
    81			WHERE id = $1 AND status = ANY($2::text[])`,
    82			id, fromStates(Schedule), string(Target(Schedule)), sendAt, estimate); err != nil {
    83			return Detail{}, fmt.Errorf("schedule: %w", err)
    84		}
    85		return s.detail(ctx, tx, id)
    86	}
    87	
    88	// Unschedule cancels the plan the person saw: the version in If-Match and
    89	// the moment in the body. Planning does not change the version, so the
    90	// moment tells a plan made since in another tab from the one seen; a cancel
    91	// of an older plan is a VERSION_CONFLICT. The campaign is approved again,
    92	// as before planning.
    93	func (s *Service) Unschedule(ctx context.Context, tx pgx.Tx, id string, version int, seen time.Time) (Detail, error) {
    94		if !ids.Valid(id) {
    95			return Detail{}, notFound()
    96		}
    97		tag, err := tx.Exec(ctx, `UPDATE campaigns SET status = $4, send_at = NULL, schedule_estimate = NULL,
    98			schedule_failure = NULL, updated_at = clock.app_now()
    99			WHERE id = $1 AND version = $2 AND status = ANY($3::text[]) AND send_at = $5`,
   100			id, version, fromStates(Unschedule), string(Target(Unschedule)), seen)
   101		if err != nil {
   102			return Detail{}, fmt.Errorf("unschedule: %w", err)
   103		}
   104		if tag.RowsAffected() == 0 {
   105			if err := diagnose(ctx, tx, id, version, Unschedule); err != nil {
   106				return Detail{}, err
   107			}
   108			return Detail{}, apperr.New(apperr.VersionConflict, "the plan changed since it was read")
   109		}
   110		return s.detail(ctx, tx, id)
   111	}
   112	
   113	// StartDue starts the scheduled campaigns whose moment has come and returns
   114	// how many it started (the worker calls it every second). One plan that
   115	// cannot start does not hold back the others: its error is collected with
   116	// the campaign id and the loop goes on; the next tick tries it again.
   117	func StartDue(ctx context.Context, db *pgxpool.Pool) (int, error) {
   118		rows, err := db.Query(ctx, `SELECT id::text FROM campaigns
   119			WHERE status = $1 AND send_at <= clock.app_now() ORDER BY send_at LIMIT 20`, string(Scheduled))
   120		if err != nil {
   121			return 0, fmt.Errorf("due plans: %w", err)
   122		}
   123		due, err := pgx.CollectRows(rows, pgx.RowTo[string])
   124		if err != nil {
   125			return 0, fmt.Errorf("due plans: %w", err)
   126		}
   127		started := 0
   128		var errs []error
   129		for _, id := range due {
   130			ok, err := startScheduled(ctx, db, id)
   131			if err != nil {
   132				errs = append(errs, fmt.Errorf("campaign %s: %w", id, err))
   133				continue
   134			}
   135			if ok {
   136				started++
   137			}
   138		}
   139		return started, errors.Join(errs...)
   140	}
   141	
   142	// startScheduled starts one plan in one transaction, like Send. The row is
   143	// locked first and only while it is still scheduled and due: a cancel or
   144	// another worker that came first leaves nothing to lock (the lock lets
   145	// exactly one of them through). The audience of now is frozen per approved
   146	// channel; with nobody reachable the freeze is undone and the plan returns
   147	// to approved with the reason (R4e), in the same transaction.
   148	func startScheduled(ctx context.Context, db *pgxpool.Pool, id string) (bool, error) {
   149		tx, err := db.Begin(ctx)
   150		if err != nil {
   151			return false, fmt.Errorf("begin: %w", err)
   152		}
   153		defer func() { _ = tx.Rollback(ctx) }()
   154		var (
   155			segID    string
   156			channels []string
   157			asOf     time.Time
   158		)
   159		err = tx.QueryRow(ctx, `SELECT approved_segment_version_id::text, approved_channels, clock.app_now() FROM campaigns
   160			WHERE id = $1 AND status = ANY($2::text[]) AND send_at <= clock.app_now() FOR UPDATE`,
   161			id, fromStates(StartScheduled)).Scan(&segID, &channels, &asOf)
   162		if errors.Is(err, pgx.ErrNoRows) {
   163			return false, nil // cancelled, or started by another worker
   164		}
   165		if err != nil {
   166			return false, fmt.Errorf("lock scheduled send: %w", err)
   167		}
   168		freeze, err := tx.Begin(ctx) // a savepoint: undone when nobody is left
   169		if err != nil {
   170			return false, fmt.Errorf("savepoint: %w", err)
   171		}
   172		_, total, err := freezeAudiences(ctx, freeze, id, segID, channels, asOf)
   173		if err != nil {
   174			return false, err
   175		}
   176		a := StartScheduled
   177		if total == 0 {
   178			if err := freeze.Rollback(ctx); err != nil {
   179				return false, fmt.Errorf("undo freeze: %w", err)
   180			}
   181			a = ScheduleFailed
   182		} else if err := freeze.Commit(ctx); err != nil {
   183			return false, fmt.Errorf("release savepoint: %w", err)
   184		}
   185		tag, err := tx.Exec(ctx, `UPDATE campaigns SET status = $3,
   186			send_started_at = CASE WHEN $3 = 'sending' THEN $4::timestamptz END,
   187			schedule_failure = CASE WHEN $3 = 'sending' THEN NULL ELSE 'audience_empty' END,
   188			updated_at = clock.app_now()
   189			WHERE id = $1 AND status = ANY($2::text[])`,
   190			id, fromStates(a), string(Target(a)), asOf)
   191		if err != nil {
   192			return false, fmt.Errorf("%s: %w", a, err)
   193		}
   194		if tag.RowsAffected() != 1 {
   195			return false, fmt.Errorf("%s: the locked plan was not scheduled", a)
   196		}
   197		if err := tx.Commit(ctx); err != nil {
   198			return false, fmt.Errorf("commit: %w", err)
   199		}
   200		return a == StartScheduled, nil
   201	}
```

### Araç çağrısı: Bash

```
{
 "command": "wc -l docs/api.md && grep -n \"Idempotency\\|replay\\|tekrar\\|schedule\\|llm-calls\\|status=\\|events\\|Retry-After\\|503\\|500\\|INTERNAL\\|UNAVAILABLE\\|limit\\|cursor\" docs/api.md | head -80",
 "description": "Scan api.md for key contract points"
}
```

#### Araç sonucu

```
     467 docs/api.md
3:Uygulamanın HTTP arayüzü (R21d). Tarayıcı API'ye nginx üzerinden, aynı origin'den ulaşır: `http://127.0.0.1:8088/api/...` (port `WEB_PORT` ile değişir). Kararlar: D10 (istek kapısı), D13 (tekrarlanan istekler ve sürüm), D19 (sözleşme), D7 (canlı akış).
16:| Tekrar anahtarı | Veri değiştiren istekte `Idempotency-Key`: 8–64 karakter, `[A-Za-z0-9_-]` | 400 `IDEMPOTENCY_KEY_REQUIRED`, `IDEMPOTENCY_KEY_INVALID` |
20:- **Tekrar:** Aynı `Idempotency-Key` ve aynı gövdeyle tekrarlanan oluşturma, onay ya da gönder isteği ilk yanıtı bayt bayt tekrarlar ve ikinci bir etki yaratmaz; farklı gövdeyle 422 `IDEMPOTENCY_KEY_REUSED` alır. Onay ve gönderde karşılaştırma `If-Match`'i de kapsar: aynı anahtar başka bir sürümle 422 alır. Anahtarın kapsamı uçtur; onay ve gönderde kampanya da kapsama girer. Yalnızca 2xx yanıtlar saklanır (24 saat). Anahtar her veri değiştiren istekte zorunludur (CSRF); diğer isteklerde yanıt tekrarlanmaz.
49:  "limits": { "brief_min": 10, "brief_max": 2000, "sms": 160, "email_subject": 80, "email_body": 5000 },
53:  "segment_limits": { "conditions": 20, "window_days_min": 1, "window_days_max": 365, "count_max": 1000 },
66:  -H "Idempotency-Key: $(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')" \
72:### `GET /api/campaigns?limit=20&cursor=...&status=...`
74:Kampanyalar, yeniden eskiye. `next_cursor` boş değilse sonraki sayfa için `cursor` olarak gönderilir. `status` isteğe bağlıdır ve durum listesinden biridir (`draft`, `approved`, `scheduled`, `sending`, `completed`, `completed_with_failures`); verilirse her sayfa yalnızca o durumdaki kampanyaları taşır, imleç de aynı süzgeçle kullanılır. Listede olmayan bir değer 422 `VALIDATION_FAILED` (`/status`) döner (D29).
78:              "created_at": "…", "updated_at": "…", "send_at": null }], "next_cursor": "" }
97:    "counts": { "as_of": "…", "total_users": 5000, "matched": 291,
108:Kampanyanın `status` değeri: `draft`, `approved`, `scheduled` (D28), `sending`, `completed`, `completed_with_failures`. `schedule` alanı planlanmış gönderimin planıdır (aşağıda `POST /schedule`); hiç planlanmadıysa ya da iptal edildiyse `null`.
116:  -H "Idempotency-Key: $(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')" -H 'If-Match: "1"' \
151:  -H "Idempotency-Key: $(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')" -H 'If-Match: "1"' --data-binary '{}'
161:| Geçici hatalar sürdü | 503 `LLM_UNAVAILABLE` |
174:**Mock senaryoları (R29d):** Anahtar yokken yanıtları mock-llm verir. Brief'e eklenen `[mock:<senaryo>]` yönergesi, ya da varsayılan olarak `MOCK_LLM_SCENARIO`, mock'un davranışını seçer: `ok`, `invalid_json`, `invalid_json_once`, `markdown_fence`, `extra_text`, `empty`, `schema_violation`, `empty_rule`, `sql_injection`, `sql_injection_once`, `max_tokens`, `refusal`, `fallback`, `rate_limited`, `rate_limited_once`, `rate_limited_long`, `overloaded`, `server_error`, `flaky`, `bad_request`, `billing`, `forbidden`, `model_not_found`, `slow`, `uninterpretable`. `bad_request` (400), `billing` (402), `forbidden` (403) ve `model_not_found` (404) gerçek API'nin kalıcı yanıtlarıdır: retry yok, 502 `LLM_REQUEST_REJECTED` (R26d). `_once` senaryoları her üretimin ilk çağrısını bozar; onarımı ya da retry'ı her seferinde canlı gösterir. `rate_limited_long` iki dakikalık `retry-after` verir: adım beklemeden 503 `LLM_UNAVAILABLE` ile biter. İçerik ve akış senaryoları `POST /content` bölümünde. Bilinmeyen senaryo 502 `LLM_REQUEST_REJECTED` olarak döner.
189:- Sınırlar: en fazla 20 koşul, her alan bir kez; koşulsuz kural ve `gte 0` gibi her zaman doğru koşul reddedilir (R3d). Bir şehir listesi en fazla 50, dil listesi en fazla 2 değer alır; uzunluk gönderildiği hâliyle, tekrarlar katlanmadan önce sayılır (R3c; aşarsa `OUT_OF_RANGE`, `/conditions/{i}/values`, `{max, length}`). Bir yanıt en fazla 20 alan hatası taşır.
209:Sıra: `started`, sonra her çağrı için `attempt`, `field_delta`'lar ve gerekirse `fallback` ile `draft_discarded`; en sonda tam olarak bir `result` ya da `error`. 15 sn'de bir `: ping`. Akış son olay gelmeden koparsa arayüz `NETWORK` gösterir. "Tekrar dene" önce kampanyayı yeniden okur; sürüm çakışmasında ya da kopan akışın sonucu kaydedilmiş çıkarsa yeni üretim başlatmaz, yoksa okunan sürümle yeniden üretir. Sunucu kapanırken süren akış `error` `UNAVAILABLE` ile biter; istemci yeniden deneyebilir. İstemci giderse model çağrısı iptal edilir, deneme `canceled` olarak kaydedilir, kira bırakılır (R26e, Y13).
213:  -H "Idempotency-Key: $(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')" -H 'If-Match: "3"' --data-binary '{}'
246:### `GET /api/campaigns/{id}/llm-calls`
286:  -H "Idempotency-Key: $(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')" -H 'If-Match: "5"' \
291:- `note` NFC'den sonra en fazla 500 kod noktasıdır; aşarsa 422 `VALIDATION_FAILED` (`errors[]`: `/note`, `OUT_OF_RANGE`). `acks` en fazla 500 kimlik alır, her biri en fazla 200 karakter.
294:- Yanıt `200` ve kampanya ayrıntısı (`status: "approved"`, `approval` dolu). Aynı anahtar ve gövdeyle tekrar aynı yanıtı verir.
304:- Yanıt `202`; `queued` kanal başına dondurulan kişi, yani oluşacak mesaj sayısıdır. Yanıt küçüktür ve kitleyle büyümez: bütün seed'e (5.000 kişi, 7.035 mesaj) gönder api-smoke'ta 13–21 ms ölçüldü (yerel ve CI). R14a'nın 500 ms sınırını hem `make test` hem api-smoke ölçer (D24). Arayüz ardından kampanyayı okur. Aynı anahtar ve gövdeyle tekrar aynı yanıtı verir; başka bir anahtarla ikinci gönder 409 `INVALID_TRANSITION` alır.
307:- Mesajları worker gönderir: kanal başına saniyede en fazla `send_rate_per_second` istek, tekrar denemeler dahil (D2, D4). İzni gönderim sırasında kalkan alıcı atlanır (R6c).
309:### `POST /api/campaigns/{id}/schedule` ve `DELETE /api/campaigns/{id}/schedule`
311:Zamanlanmış gönderim (D28). `POST`, onaylı kampanyayı hemen göndermek yerine ileri bir ana planlar (`If-Match` gerekli; gövde `{"send_at": "2026-12-02T14:00:00+03:00"}`, RFC 3339 ve saat farkıyla). Kampanya `scheduled` olur, onay korunur; yanıt kampanyanın tamamıdır (`200`).
314:"schedule": { "send_at": "2026-12-02T11:00:00Z", "estimate": { "sms": 192, "email": 215 }, "failure": null }
321:- `DELETE` planı iptal eder: `If-Match` ve gövdede görülen planın anı gerekir (`{"send_at": "2026-12-02T11:00:00Z"}`, `schedule.send_at`'in aynısı). Planlama sürümü artırmadığından an, başka bir sekmede sonradan yapılmış planı ayırır: an tutmazsa 409 `VERSION_CONFLICT` ve plan yerinde kalır. Başarılı iptalde kampanya yeniden `approved` olur ve `schedule` `null` döner. Gönderim başladıysa 409 `INVALID_TRANSITION`.
323:- Plan veritabanında durur. Zamanı gelince worker (her saniye bakar) kampanyayı `sending` yapar ve kitleyi dondurur; iki worker olsa da yalnızca biri başlatır. İptal ile başlangıç aynı ana denk gelirse yalnızca biri gerçekleşir. Sistem kapalıyken geçen zaman, worker açılınca başlar; gecikme `send_started_at − schedule.send_at`'tir.
324:- Zamanı geldiğinde ulaşılabilir kimse kalmadıysa gönderim başlamaz: kampanya `approved`'a döner, `schedule.failure` `audience_empty` olur. Bu iz, sonraki bir düzenleme ya da hemen gönderimde silinir. Başlatılamayan bir plan (ör. veritabanı hatası) diğerlerini bekletmez; worker hatayı kampanya kimliğiyle loglar ve bir sonraki saniye yeniden dener.
342:- `channels.<kanal>`: durum sayaçları, `sent_per_s` (son 5 sn'de kabul edilen / 5), `requests_per_s` (sağlayıcıya giden istekler, tekrarlar dahil; son 5 sn'lik pencere, kayıt yanıtla yazıldığı için 1 sn geriden), `attempts` (toplam istek) ve `throttled` (429 yanıtı alan istek). Hız sınırının saydığı `requests_per_s`'tir (D24).
344:- `failure_reasons`: `rejected` (400/422), `exhausted` (denemeler ya da süre bitti), `outcome_unknown` (belirsiz ve sağlayıcıdan sonuç alınamadı), `render_limit` (kişiselleştirme sınırı aştı), `payload_mismatch`. `skip_reasons`: `no_consent`, `invalid_contact`.
348:### `GET /api/campaigns/{id}/events`
350:SSE akışı (R21b, D7). Bağlanınca güncel anlık görüntü hemen gelir, sonra yalnızca değiştiğinde; olay gövdesi `/stats` ile aynıdır. Sunucu 500 ms'de bir okur; 15 sn'de bir `: ping` gönderir; `retry: 1000` ile tarayıcıya yeniden bağlanma süresini bildirir. Kampanya yoksa akış başlamadan JSON 404 döner.
368:| `scc_send_attempts_total` | worker | `channel`, `outcome` | Kaydedilen sağlayıcı denemeleri (`accepted`, `replayed`, `retryable`, `ambiguous`, `rejected`, `payload_mismatch`) |
376:| `scc_queue_depth` | worker | `channel` | Bekleyen, tekrar denenecek ve uçuştaki mesajlar |
396:| `IDEMPOTENCY_KEY_REQUIRED` | 400 | `Idempotency-Key` yok |
397:| `IDEMPOTENCY_KEY_INVALID` | 400 | `Idempotency-Key` biçimi yanlış |
406:| `INTERNAL` | 500 | Beklenmeyen hata; ayrıntı yalnızca logda |
407:| `UNAVAILABLE` | 503 | Veritabanına ulaşılamıyor, istemci isteği bıraktı ya da sunucu kapanırken süren bir akış kesildi |
420:| `LLM_UNAVAILABLE` | 503 | LLM API'si geçici hatalarla yanıt vermedi (408, 409, 429, 5xx, bağlantı) |
424:| `RATE_LIMITED` | 429 | Bu istemci kitle ve içerik üretimini sınırdan sık başlattı: ortalama dakikada `LLM_RATE_PER_MINUTE` (10), art arda en fazla aynı sayı. `Retry-After` başlığı ve `params.retry_after` (sn) beklemeyi söyler; modele ulaşmayan istek hak harcamaz (R36g, D19) |
461:| `SMS_TOO_LONG` | SMS en kötü durumda (en uzun değerler ve altbilgiyle) 160 karakteri aşıyor; `params.length`, `params.limit` |
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 5,30p docs/api.md; sed -n 246,262p docs/api.md; sed -n 309,330p docs/api.md; grep -n \"Tekrar\\|anahtar\" DECISIONS.md | sed -n 1,200p | grep -n \"D28\\|schedule\\|plan\" ; sed -n 971,996p DECISIONS.md",
 "description": "Read api.md gate/llm-calls/schedule sections and D28"
}
```

#### Araç sonucu

````
Örneklerdeki `$BASE` `http://127.0.0.1:8088`'dir. Gövdeler JSON'dur; metinler NFC'ye çevrilir, uzunluklar kod noktasıyla sayılır (Y4).

## İstek kapısı

Her `/api/` isteği şu kontrollerden geçer; kontrolü geçemeyen istek işleyiciye ulaşmaz.

| Kontrol | Kural | Hata |
|---|---|---|
| Host | Ad (port hariç) `localhost`, `127.0.0.1` ya da `::1` olmalı (DNS rebinding) | 403 `HOST_NOT_ALLOWED` |
| Origin | Veri değiştiren istekte `Origin` varsa isteğin kendi origin'iyle, port dahil, aynı olmalı; `Sec-Fetch-Site` varsa `same-origin` (ya da adres çubuğundan gelen istekte `none`) olmalı. CORS başlığı hiç gönderilmez | 403 `ORIGIN_NOT_ALLOWED` |
| İçerik türü | Veri değiştiren istekte `Content-Type: application/json` | 415 `UNSUPPORTED_MEDIA_TYPE` |
| Tekrar anahtarı | Veri değiştiren istekte `Idempotency-Key`: 8–64 karakter, `[A-Za-z0-9_-]` | 400 `IDEMPOTENCY_KEY_REQUIRED`, `IDEMPOTENCY_KEY_INVALID` |
| Gövde | En fazla 64 KiB; tek bir JSON değeri; yinelenen anahtar yok; geçerli UTF-8; metinlerde U+0000 yok | 413 `BODY_TOO_LARGE`, 400 `INVALID_JSON` |
| Şema | Bilinmeyen alan yok, tipler doğru | 422 `VALIDATION_FAILED` |

- **Tekrar:** Aynı `Idempotency-Key` ve aynı gövdeyle tekrarlanan oluşturma, onay ya da gönder isteği ilk yanıtı bayt bayt tekrarlar ve ikinci bir etki yaratmaz; farklı gövdeyle 422 `IDEMPOTENCY_KEY_REUSED` alır. Onay ve gönderde karşılaştırma `If-Match`'i de kapsar: aynı anahtar başka bir sürümle 422 alır. Anahtarın kapsamı uçtur; onay ve gönderde kampanya da kapsama girer. Yalnızca 2xx yanıtlar saklanır (24 saat). Anahtar her veri değiştiren istekte zorunludur (CSRF); diğer isteklerde yanıt tekrarlanmaz.
- **Sürüm:** Kampanya yanıtları `ETag: "<version>"` taşır. Düzenlemeler `If-Match: "<version>"` ister: başlık yoksa 428 `IF_MATCH_REQUIRED`, biçimi yanlışsa 400 `IF_MATCH_INVALID`, sürüm eskiyse 409 `VERSION_CONFLICT` (`params.current_version` ile).
- **İzleme:** Her yanıt `X-Request-ID` taşır; nginx'in verdiği kimlik korunur ve loglarda `request_id` alanında görünür.

## Hata zarfı

```json
{
  "error": {
    "code": "SEGMENT_INVALID",
    "message": "the segment rule is invalid",
### `GET /api/campaigns/{id}/llm-calls`

Kampanyanın kayıtlı bütün model çağrıları, eskiden yeniye (R32d): modelin ne ürettiği ve doğrulayıcıların ne dediği. Arayüzdeki "Model kayıtları" bölümü bunu gösterir.

```json
{ "calls": [
  { "id": "…", "step": "segment", "run_id": "…", "attempt": 1, "kind": "initial", "outcome": "invalid",
    "provider": "mock", "prompt_version": "segment.v1", "model": "claude-opus-5-5", "served_model": "claude-opus-5-5",
    "fallback_used": false, "effort": "low", "stream": false, "latency_ms": 12, "first_event_ms": null,
    "http_status": null, "input_tokens": 41, "output_tokens": 65, "stop_reason": "end_turn",
    "refusal_category": null, "error_code": null,
    "validation_errors": [ { "path": "/conditions/0/values/0", "code": "UNKNOWN_CITY", "params": { "value": "…" } } ],
    "raw_output": "…", "created_at": "2026-12-01T00:00:00Z" } ] }
```

- `kind`: `initial`, `retry` ya da `repair`; `outcome`: `valid`, `invalid`, `uninterpretable`, `refusal`, `max_tokens`, `retryable_error`, `timeout`, `rejected`, `canceled`.
- `raw_output` modelin metnidir (en fazla 64 KiB). Veridir: arayüz yalnızca metin olarak basar (R30b). Prompt ve kişisel veri kaydedilmez.
### `POST /api/campaigns/{id}/schedule` ve `DELETE /api/campaigns/{id}/schedule`

Zamanlanmış gönderim (D28). `POST`, onaylı kampanyayı hemen göndermek yerine ileri bir ana planlar (`If-Match` gerekli; gövde `{"send_at": "2026-12-02T14:00:00+03:00"}`, RFC 3339 ve saat farkıyla). Kampanya `scheduled` olur, onay korunur; yanıt kampanyanın tamamıdır (`200`).

```json
"schedule": { "send_at": "2026-12-02T11:00:00Z", "estimate": { "sms": 192, "email": 215 }, "failure": null }
```

- `estimate`, planlandığı andaki ulaşılabilir kitledir (kanal başına). Kitle gönderim başladığı anda yeniden belirlenir ve o anki hâliyle dondurulur: aradaki satın alma ya da izin değişikliği dikkate alınır (Y5).
- `send_at` veritabanı saatine göre en az 1 dakika ileride olmalı (yoksa 422 `SEND_AT_IN_PAST`) ve en fazla 30 gün ileride (yoksa 422 `SEND_AT_TOO_FAR`). Biçim hatası 422 `VALIDATION_FAILED` (`/send_at`).
- Onaysız kampanya 409 `INVALID_TRANSITION`, eski sürüm 409 `VERSION_CONFLICT`.
- Planlanmış kampanya düzenlenemez ve hemen gönderilemez: düzenleme, üretim, onay ve gönder 409 `CAMPAIGN_SCHEDULED` alır.
- `DELETE` planı iptal eder: `If-Match` ve gövdede görülen planın anı gerekir (`{"send_at": "2026-12-02T11:00:00Z"}`, `schedule.send_at`'in aynısı). Planlama sürümü artırmadığından an, başka bir sekmede sonradan yapılmış planı ayırır: an tutmazsa 409 `VERSION_CONFLICT` ve plan yerinde kalır. Başarılı iptalde kampanya yeniden `approved` olur ve `schedule` `null` döner. Gönderim başladıysa 409 `INVALID_TRANSITION`.
- `send_at` saniyeye kırpılarak saklanır. Üretim sürerken planlama 409 `GENERATION_IN_PROGRESS` alır. Planlanmış kampanyaya yeni an istemek, an geçmişte olsa da 409 `CAMPAIGN_SCHEDULED` döner (durum, andan önce denetlenir).
- Plan veritabanında durur. Zamanı gelince worker (her saniye bakar) kampanyayı `sending` yapar ve kitleyi dondurur; iki worker olsa da yalnızca biri başlatır. İptal ile başlangıç aynı ana denk gelirse yalnızca biri gerçekleşir. Sistem kapalıyken geçen zaman, worker açılınca başlar; gecikme `send_started_at − schedule.send_at`'tir.
- Zamanı geldiğinde ulaşılabilir kimse kalmadıysa gönderim başlamaz: kampanya `approved`'a döner, `schedule.failure` `audience_empty` olur. Bu iz, sonraki bir düzenleme ya da hemen gönderimde silinir. Başlatılamayan bir plan (ör. veritabanı hatası) diğerlerini bekletmez; worker hatayı kampanya kimliğiyle loglar ve bir sonraki saniye yeniden dener.
- `GET /api/campaigns` listesinde planlanmış kampanyanın `send_at` alanı dolu gelir.

### `GET /api/campaigns/{id}/stats`

Gönderim durumunun anlık görüntüsü (R21a). Bütün sayılar tek sorgudan gelir, toplamlar tutarlıdır (R20c). Taslakta sayılar sıfırdır.

43:989:- **Kanıt:** API testleri (`internal/api/schedule_test.go`): planlama, tahmin ve listedeki an; geçmiş ve uzak an; planlıyken düzenleme ve gönder reddi, iptalden sonra düzenleme; arada satın alanın başlarken kitleden çıkması; kapalıyken geçen planın gecikmeyle başlaması; sekiz eşzamanlı başlatmada tek başlama; iptal ile başlamanın yarışında tek kazanan (6 tur); kimse kalmayınca başlamama ve dondurulmuş liste kalmaması; başlayamayan planın izinin silinmesi; eski sekmeden iptalin yeni planı silmemesi; üretim sürerken planlamanın reddi; bozuk bir planın diğerini bekletmemesi; aynı isteğin tekrarı ve planlıyken bütün değişikliklerin `CAMPAIGN_SCHEDULED` alması. Worker testi (`TestWorkersStartAScheduledCampaignOnce`): iki worker, tek başlama, send-check temiz. Arayüz testleri (`schedule.spec.ts`): İstanbul saati, geçmiş saatin reddi, tahmin, iptal, düzenleme kilidi, başlayamama nedeni, dashboard'daki gecikme, listedeki durum ve an; iptalin anı ve aynı anahtarla tekrarı, çakışmada planın yeniden okunması, zamanı gelen planın sayfada gönderime geçmesi, formun en erken anının güncel kalması, üretim sürerken planlamanın kapalı olması, onay zamanının İstanbul saatiyle gösterimi.
## D28 — Zamanlanmış gönderim (bonus)

- **Bağlam:** Kullanıcının seçtiği tek bonus: pazarlamacı onaylı bir kampanyayı hemen göndermek yerine ileri bir tarih ve saate planlar, saat gelene kadar iptal edebilir. Beklentiler: kitle gönderim başladığı anda belirlenir (örnek brief'teki "son 30 gün" arada alışveriş yapana hatırlatma göndermemeli); plan veritabanında durur ve sistem kapalıyken saat geçerse açılınca başlar, gecikme ekranda görünür; iki worker'la yalnızca bir kez başlar, iptal ile başlama aynı ana denk gelirse yalnızca biri olur; hız sınırı, çift gönderim yasağı ve gönderim anındaki izin kontrolü aynen geçerlidir; planlanmış kampanya düzenlenemez; geçmiş saat seçilemez; saatler İstanbul saatiyle gösterilir.
- **Karar ve alternatifler:**

| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| Model | Yeni durum `scheduled` ve `campaigns`'te `send_at`, `schedule_estimate`, `schedule_failure` (00008). Geçişler durum tablosunda: `approved → scheduled` (planla), `scheduled → approved` (iptal ya da başlarken kitle boş), `scheduled → sending` (worker) | Ayrı bir `schedules` tablosu; harici zamanlayıcı (cron, kuyruk) | Plan kampanyanın bir hâlidir: durum makinesi ve CAS onu da korur (D8); ayrı tablo ya da zamanlayıcı ikinci bir doğruluk kaynağı olurdu |
| Kitle | Planlarken o anki ulaşılabilir kitle yalnızca tahmin olarak saklanır ve gösterilir; başlarken Gönder'in aynısı yapılır: o anın kitlesi dondurulur (`as_of` = başlama anı) | Planlarken dondurmak | "Son 30 günde satın alma yok" kuralı başlama anında ölçülmeli; arada satın alan ya da izni kalkan kişiye gitmez (Y5, R6c) |
| Başlatma | Worker her saniye, zamanı gelmiş planları tek tek ve her birini tek transaction'da başlatır: satır `SELECT … WHERE status = 'scheduled' AND send_at <= app_now() FOR UPDATE` ile kilitlenir, kitle `as_of` = başlama anıyla dondurulur, ardından durum CAS'ı (`sending` ya da kitle boşsa `approved`) aynı transaction'da yazılır. Bir planın hatası diğerlerini bekletmez; hata kampanya kimliğiyle loglanır | api'de zamanlayıcı | api'ler yatayda çoğalabilir, istek dışında iş yapmaz; worker zaten finalizer'ı aynı döngüde koşar. Satır kilidi ve durum koşulu sayesinde iki worker ve iptal arasında yalnızca biri geçer |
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
````

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend && cat -n cmd/scc/main.go; cat -n internal/db/db.go | sed -n 1,200p",
 "description": "Read scc main and db package"
}
```

#### Araç sonucu

```
     1	// Command scc is the application binary: `scc api`, `scc worker` and
     2	// `scc migrate-seed` run the compose services of the same name.
     3	package main
     4	
     5	import (
     6		"context"
     7		"fmt"
     8		"io"
     9		"log/slog"
    10		"os"
    11		"os/signal"
    12		"slices"
    13		"strconv"
    14		"syscall"
    15		"time"
    16	
    17		"scc/internal/api"
    18		"scc/internal/campaign"
    19		"scc/internal/config"
    20		"scc/internal/db"
    21		"scc/internal/dispatch"
    22		"scc/internal/httpx"
    23		"scc/internal/llm"
    24		"scc/internal/llmprovider"
    25		"scc/internal/logx"
    26		"scc/internal/migrateseed"
    27		"scc/internal/provider"
    28		"scc/internal/worker"
    29	)
    30	
    31	const usage = "usage: scc api | worker | migrate-seed"
    32	
    33	func main() {
    34		os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
    35	}
    36	
    37	func run(args []string, stdout, stderr io.Writer) int {
    38		if len(args) != 1 {
    39			fmt.Fprintln(stderr, usage)
    40			return 2
    41		}
    42		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
    43		defer stop()
    44	
    45		switch args[0] {
    46		case "api":
    47			return runAPI(ctx, stdout, stderr)
    48		case "worker":
    49			return runWorker(ctx, stdout, stderr)
    50		case "migrate-seed":
    51			return runMigrateSeed(ctx, stdout, stderr)
    52		}
    53		fmt.Fprintln(stderr, usage)
    54		return 2
    55	}
    56	
    57	func newLogger(env config.Env, service string, stdout, stderr io.Writer) (*slog.Logger, bool) {
    58		log, err := logx.New(stdout, env.String("LOG_LEVEL"), service)
    59		if err != nil {
    60			fmt.Fprintln(stderr, err)
    61			return nil, false
    62		}
    63		return log, true
    64	}
    65	
    66	func runAPI(ctx context.Context, stdout, stderr io.Writer) int {
    67		env := config.For(config.API)
    68		log, ok := newLogger(env, "api", stdout, stderr)
    69		if !ok {
    70			return 1
    71		}
    72	
    73		res, err := llmprovider.Resolve(env.String("LLM_PROVIDER"), env.String("ANTHROPIC_API_KEY"))
    74		if err != nil {
    75			log.Error("invalid LLM configuration", "error", err.Error())
    76			return 1
    77		}
    78		log.Info("llm provider resolved", "llm_provider", string(res.Provider), "reason", res.Reason, "anthropic_api_key_set", res.KeySet)
    79		runner, err := newRunner(env, res)
    80		if err != nil {
    81			log.Error("invalid LLM configuration", "error", err.Error())
    82			return 1
    83		}
    84	
    85		pool, err := db.NewPool(ctx, db.Compose(db.RoleApp, env.String("APP_DB_PASSWORD")), 10)
    86		if err != nil {
    87			log.Error("database pool", "error", err.Error())
    88			return 1
    89		}
    90		defer pool.Close()
    91	
    92		sendRate, err := strconv.ParseFloat(env.String("SEND_RATE_PER_SECOND"), 64)
    93		if err != nil || sendRate < 1 || sendRate > 100 {
    94			log.Error("SEND_RATE_PER_SECOND must be a number from 1 to 100")
    95			return 1
    96		}
    97		llmRate, err := strconv.Atoi(env.String("LLM_RATE_PER_MINUTE"))
    98		if err != nil || llmRate < 0 || llmRate > 1000 {
    99			log.Error("LLM_RATE_PER_MINUTE must be a number from 0 (no limit) to 1000")
   100			return 1
   101		}
   102		if err := httpx.ListenAndServe(ctx, ":8080", api.NewHandler(api.Deps{Log: log, DB: pool, LLM: res, Runner: runner, Messages: campaign.MessageConfig{
   103			SMSFooter:      env.String("SMS_FOOTER"),
   104			PublicBaseURL:  env.String("PUBLIC_BASE_URL"),
   105			UnsubscribeKey: env.String("UNSUBSCRIBE_HMAC_KEY"),
   106		}, SendRate: sendRate, LLMRatePerMinute: llmRate, TrustProxy: api.ProxyTrust("web")}), log); err != nil {
   107			log.Error("http server", "error", err.Error())
   108			return 1
   109		}
   110		return 0
   111	}
   112	
   113	// newRunner builds the LLM runner for the resolved provider. The mock gets a
   114	// fixed, non-secret key; the real key goes only to the Claude endpoint.
   115	func newRunner(env config.Env, res llmprovider.Resolution) (*llm.Runner, error) {
   116		effort := env.String("LLM_EFFORT")
   117		if !slices.Contains([]string{"low", "medium", "high", "xhigh", "max"}, effort) {
   118			return nil, fmt.Errorf("invalid LLM_EFFORT %q: want low, medium, high, xhigh or max", effort)
   119		}
   120		fallback := env.String("LLM_REFUSAL_FALLBACK")
   121		if fallback != "on" && fallback != "off" {
   122			return nil, fmt.Errorf("invalid LLM_REFUSAL_FALLBACK %q: want on or off", fallback)
   123		}
   124		cfg := llm.ClientConfig{BaseURL: llm.MockBaseURL, APIKey: llm.MockAPIKey}
   125		if res.Provider == llmprovider.Claude {
   126			cfg = llm.ClientConfig{BaseURL: llm.ClaudeBaseURL, APIKey: env.String("ANTHROPIC_API_KEY")}
   127		}
   128		return llm.NewRunner(llm.Config{
   129			Client:   llm.NewClient(cfg),
   130			Provider: string(res.Provider),
   131			Model:    env.String("LLM_MODEL"),
   132			Effort:   effort,
   133			Fallback: fallback == "on",
   134		}), nil
   135	}
   136	
   137	func runWorker(ctx context.Context, stdout, stderr io.Writer) int {
   138		env := config.For(config.Worker)
   139		log, ok := newLogger(env, "worker", stdout, stderr)
   140		if !ok {
   141			return 1
   142		}
   143	
   144		rate, err := strconv.ParseFloat(env.String("SEND_RATE_PER_SECOND"), 64)
   145		if err != nil || rate < 1 || rate > 100 {
   146			log.Error("SEND_RATE_PER_SECOND must be a number from 1 to 100")
   147			return 1
   148		}
   149		// Two pools (D2): leases, slots and the finalizer never wait behind
   150		// result writes.
   151		info := db.Compose(db.RoleApp, env.String("APP_DB_PASSWORD"))
   152		control, err := db.NewPool(ctx, info, 4)
   153		if err != nil {
   154			log.Error("database pool", "error", err.Error())
   155			return 1
   156		}
   157		defer control.Close()
   158		results, err := db.NewPool(ctx, info, 16)
   159		if err != nil {
   160			log.Error("database pool", "error", err.Error())
   161			return 1
   162		}
   163		defer results.Close()
   164	
   165		cfg := dispatch.DefaultConfig()
   166		cfg.Rate = rate
   167		cfg.Render = dispatch.RenderConfig{
   168			PublicBaseURL: env.String("PUBLIC_BASE_URL"), UnsubscribeKey: env.String("UNSUBSCRIBE_HMAC_KEY"),
   169		}
   170		reg, send := worker.NewMetrics(results)
   171		deps := worker.Deps{
   172			Log: log, DB: control, Results: results,
   173			Provider: provider.New(provider.ComposeBaseURL, cfg.ProviderTimeout), Dispatch: cfg,
   174			Registry: reg, Send: send,
   175		}
   176		done := make(chan struct{})
   177		go func() {
   178			defer close(done)
   179			_ = worker.Run(ctx, deps)
   180		}()
   181		err = httpx.ListenAndServe(ctx, ":8080", worker.NewHandler(deps), log)
   182		<-done
   183		if err != nil {
   184			log.Error("http server", "error", err.Error())
   185			return 1
   186		}
   187		return 0
   188	}
   189	
   190	func runMigrateSeed(ctx context.Context, stdout, stderr io.Writer) int {
   191		env := config.For(config.MigrateSeed)
   192		log, ok := newLogger(env, "migrate-seed", stdout, stderr)
   193		if !ok {
   194			return 1
   195		}
   196		users, err := env.Int("SEED_USERS")
   197		if err != nil {
   198			log.Error("invalid configuration", "error", err.Error())
   199			return 1
   200		}
   201	
   202		cfg := migrateseed.Config{
   203			Admin:          db.Compose(db.RoleMigrator, env.String("MIGRATOR_DB_PASSWORD")),
   204			AppPassword:    env.String("APP_DB_PASSWORD"),
   205			MockPassword:   env.String("MOCK_DB_PASSWORD"),
   206			SeedUsers:      users,
   207			ConnectTimeout: 30 * time.Second,
   208		}
   209		if _, err := migrateseed.Run(ctx, cfg, log); err != nil {
   210			log.Error("migrate-seed failed", "error", err.Error())
   211			return 1
   212		}
   213		return 0
   214	}
     1	// Package db opens Postgres connection pools.
     2	//
     3	// Connection settings are always built from explicit parts. pgx would
     4	// otherwise fill unset settings from PG* environment variables, which would
     5	// bypass the config registry.
     6	package db
     7	
     8	import (
     9		"context"
    10		"fmt"
    11		"net"
    12		"net/url"
    13		"strconv"
    14		"time"
    15	
    16		"github.com/jackc/pgx/v5"
    17		"github.com/jackc/pgx/v5/pgxpool"
    18	)
    19	
    20	// Defaults of the compose deployment.
    21	const (
    22		DefaultHost = "postgres"
    23		DefaultPort = 5432
    24		DefaultName = "scc"
    25	)
    26	
    27	// Database roles (D16).
    28	const (
    29		RoleMigrator = "scc_migrator" // admin: DDL and role management, used only by migrate-seed
    30		RoleApp      = "scc_app"      // api and worker
    31		RoleMock     = "scc_mock"     // mock-provider, mock_provider schema only
    32	)
    33	
    34	// ConnInfo describes one database connection.
    35	type ConnInfo struct {
    36		Host     string
    37		Port     int
    38		Database string
    39		User     string
    40		Password string
    41	}
    42	
    43	// Compose returns the connection info of the compose database for a role.
    44	func Compose(user, password string) ConnInfo {
    45		return ConnInfo{Host: DefaultHost, Port: DefaultPort, Database: DefaultName, User: user, Password: password}
    46	}
    47	
    48	// URL returns the connection URL, including the password.
    49	func (c ConnInfo) URL() string {
    50		u := url.URL{
    51			Scheme: "postgres",
    52			User:   url.UserPassword(c.User, c.Password),
    53			Host:   net.JoinHostPort(c.Host, strconv.Itoa(c.Port)),
    54			Path:   "/" + c.Database,
    55		}
    56		q := url.Values{}
    57		q.Set("sslmode", "disable") // internal compose network only (D16)
    58		q.Set("application_name", applicationName)
    59		q.Set("connect_timeout", "5")
    60		u.RawQuery = q.Encode()
    61		return u.String()
    62	}
    63	
    64	// String describes the connection without the password, for logs.
    65	func (c ConnInfo) String() string {
    66		return fmt.Sprintf("%s@%s/%s", c.User, net.JoinHostPort(c.Host, strconv.Itoa(c.Port)), c.Database)
    67	}
    68	
    69	// WithDatabase returns a copy pointing at another database.
    70	func (c ConnInfo) WithDatabase(name string) ConnInfo {
    71		c.Database = name
    72		return c
    73	}
    74	
    75	const applicationName = "scc"
    76	
    77	// ConnConfig parses c into a pgx connection config (one connection, as used
    78	// by the migrations).
    79	func ConnConfig(c ConnInfo) (*pgx.ConnConfig, error) {
    80		cfg, err := pgx.ParseConfig(c.URL())
    81		if err != nil {
    82			return nil, fmt.Errorf("db config for %s: %w", c, err)
    83		}
    84		onlyExplicit(cfg)
    85		return cfg, nil
    86	}
    87	
    88	func poolConfig(c ConnInfo, maxConns int32) (*pgxpool.Config, error) {
    89		cfg, err := pgxpool.ParseConfig(c.URL())
    90		if err != nil {
    91			return nil, fmt.Errorf("db config for %s: %w", c, err)
    92		}
    93		cfg.MaxConns = maxConns
    94		onlyExplicit(cfg.ConnConfig)
    95		return cfg, nil
    96	}
    97	
    98	// onlyExplicit resets what pgx takes from PG* environment variables when the
    99	// URL leaves it unset: session options, the time zone and target session
   100	// attributes. Host, port, user, password, database, sslmode and the timeout
   101	// are in the URL, which pgx prefers over the environment.
   102	func onlyExplicit(cc *pgx.ConnConfig) {
   103		cc.RuntimeParams = map[string]string{"application_name": applicationName}
   104		cc.ValidateConnect = nil
   105		cc.Fallbacks = nil
   106	}
   107	
   108	// NewPool creates a lazily connecting pool.
   109	func NewPool(ctx context.Context, c ConnInfo, maxConns int32) (*pgxpool.Pool, error) {
   110		cfg, err := poolConfig(c, maxConns)
   111		if err != nil {
   112			return nil, err
   113		}
   114		pool, err := pgxpool.NewWithConfig(ctx, cfg)
   115		if err != nil {
   116			return nil, fmt.Errorf("db pool for %s: %w", c, err)
   117		}
   118		return pool, nil
   119	}
   120	
   121	// WaitReady pings until the database answers or timeout passes.
   122	func WaitReady(ctx context.Context, pool *pgxpool.Pool, timeout time.Duration) error {
   123		deadline := time.Now().Add(timeout)
   124		for {
   125			pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
   126			err := pool.Ping(pingCtx)
   127			cancel()
   128			if err == nil {
   129				return nil
   130			}
   131			if time.Now().After(deadline) {
   132				return fmt.Errorf("database not ready after %s: %w", timeout, err)
   133			}
   134			select {
   135			case <-ctx.Done():
   136				return ctx.Err()
   137			case <-time.After(500 * time.Millisecond):
   138			}
   139		}
   140	}
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal/campaign && ls; sed -n 1,140p generate.go",
 "description": "Read generation lease flow"
}
```

#### Araç sonucu

```
approve.go
content.go
content_repo.go
expand.go
expand_test.go
finalize.go
finalize_test.go
generate.go
llmcalls.go
repo.go
repo_test.go
schedule.go
service.go
state.go
state_test.go
package campaign

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"scc/internal/apperr"
	"scc/internal/ids"
	"scc/internal/jsonx"
	"scc/internal/llm"
	"scc/internal/metrics"
	"scc/internal/segment"
)

// cleanupTimeout bounds the work done after the client may have left.
const cleanupTimeout = 5 * time.Second

// LeaseDuration is the generation lease in seconds (R33d). It outlasts a
// whole LLM step (llm.DefaultStepTimeout), so a running step never loses its
// lease; a crashed api frees the campaign when it expires.
const LeaseDuration = 120

// LLMInfo describes how an LLM-made version was produced.
type LLMInfo struct {
	Attempts     int    `json:"attempts"`
	Provider     string `json:"provider"`
	Model        string `json:"model"`
	ServedModel  string `json:"served_model"`
	FallbackUsed bool   `json:"fallback_used"`
}

// GenerateSegment asks the LLM for the audience rule of the campaign's brief
// (R2) at the version the client saw:
//  1. take the generation lease with one conditional UPDATE (version, status
//     and a free lease); a stale version never reaches the LLM;
//  2. run the step with no transaction open; every call is recorded;
//  3. store a valid rule with a CAS on the version and the lease token; an
//     edit made meanwhile wins and the result is discarded (D13).
//
// A failure or an uninterpretable brief releases the lease and changes
// nothing else.
func (s *Service) GenerateSegment(ctx context.Context, id string, version int) (Detail, error) {
	if !ids.Valid(id) {
		return Detail{}, notFound()
	}
	if s.runner == nil {
		return Detail{}, apperr.New(apperr.LLMUnavailable, "no LLM is configured")
	}
	v, err := s.catalog.Validator(ctx)
	if err != nil {
		return Detail{}, err
	}
	token := ids.New()
	l, err := acquireLease(ctx, s.db, id, version, token)
	if err != nil {
		return Detail{}, err
	}
	brief := l.brief
	// The lease is released whatever happens to the request (the client may
	// be gone), within a bound; the CAS below releases it in the same
	// statement on success.
	release := func() { s.release(ctx, id, token) }

	res, err := s.runner.Run(ctx, SegmentStep(v, brief), s.recorder(id))
	if err != nil {
		release()
		return Detail{}, s.ran("segment", llmError(err))
	}
	rule, _ := res.Value.(segment.Rule)
	if res.Final {
		release()
		return Detail{}, s.ran("segment", apperr.New(apperr.SegmentUninterpretable, "the brief could not be turned into an audience rule").
			With("reason", rule.Reason).With("unmapped", rule.Unmapped))
	}
	_ = s.ran("segment", nil)

	var d Detail
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		callID := res.CallID
		sv := SegmentVersion{ID: ids.New(), Source: "llm", LLMCallID: &callID, Rule: rule}
		if _, err := editLeased(ctx, tx, id, version, token, []assign{setSegmentVersion(sv.ID)}); err != nil {
			return err
		}
		counts, err := segment.Count(ctx, tx, rule)
		if err != nil {
			return err
		}
		sv.Counts, sv.Warnings = counts, segment.Warnings(rule, counts)
		if err := insertSegmentVersion(ctx, tx, id, &sv); err != nil {
			return err
		}
		d, err = s.detail(ctx, tx, id)
		return err
	})
	if err != nil {
		release()
		return Detail{}, err
	}
	return d, nil
}

// release frees a generation lease within a bound, even when the client is
// gone.
func (s *Service) release(ctx context.Context, id, token string) {
	rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
	defer cancel()
	_ = releaseLease(rctx, s.db, id, token)
}

// recorder writes every attempt of a step to llm_calls (R32).
func (s *Service) recorder(campaignID string) llm.Recorder {
	return func(ctx context.Context, a llm.Attempt) error {
		if err := insertLLMCall(ctx, s.db, campaignID, a); err != nil {
			return err
		}
		s.metrics.Recorded(metrics.Call{
			Step: a.Step, Kind: a.Kind, Outcome: a.Outcome, Latency: a.Latency, FirstEvent: a.FirstEvent,
			InputTokens: int(a.InputTokens), Output: int(a.OutputTokens), Fallback: a.FallbackUsed,
		})
		return nil
	}
}

// ran counts a finished run of step: "ok", or the code it ended with.
func (s *Service) ran(step string, err error) error {
	result := "ok"
	if err != nil {
		result = "error"
		var ae *apperr.Error
		if errors.As(err, &ae) {
			result = ae.Code
		}
	}
	s.metrics.Run(step, result)
	return err
```

### Araç çağrısı: Bash

```
{
 "command": "cat -n web/nginx/nginx.conf; grep -rn \"DefaultStepTimeout\\|StepTimeout\\s*=\\|IdleTimeout\\|idle\" backend/internal/llm/*.go | grep -v _test | head -20",
 "description": "Read nginx config and LLM step timeouts"
}
```

#### Araç sonucu

```
     1	# nginx for the web container: serves the SPA and proxies /api/ to the api.
     2	# Runs as a non-root user on a read-only filesystem; every writable path is
     3	# under /tmp (a tmpfs in compose).
     4	worker_processes auto;
     5	pid /tmp/nginx.pid;
     6	error_log /dev/stderr warn;
     7	
     8	events {
     9	    worker_connections 1024;
    10	}
    11	
    12	http {
    13	    include /etc/nginx/mime.types;
    14	    default_type application/octet-stream;
    15	    access_log /dev/stdout;
    16	    server_tokens off;
    17	    sendfile on;
    18	
    19	    client_body_temp_path /tmp/client_temp;
    20	    proxy_temp_path /tmp/proxy_temp;
    21	    fastcgi_temp_path /tmp/fastcgi_temp;
    22	    uwsgi_temp_path /tmp/uwsgi_temp;
    23	    scgi_temp_path /tmp/scgi_temp;
    24	
    25	    # Docker's embedded DNS. With a variable in proxy_pass the api address is
    26	    # resolved per request (cached 10 s), so a recreated api container is found
    27	    # again without restarting web, and web starts even if api is not resolvable.
    28	    resolver 127.0.0.11 valid=10s ipv6=off;
    29	    resolver_timeout 2s;
    30	
    31	    server {
    32	        listen 8080;
    33	        root /usr/share/nginx/html;
    34	
    35	        location = /healthz {
    36	            access_log off;
    37	            default_type text/plain;
    38	            return 200 "ok\n";
    39	        }
    40	
    41	        location /api/ {
    42	            set $api_upstream http://api:8080;
    43	            proxy_pass $api_upstream;
    44	            proxy_http_version 1.1;
    45	            proxy_set_header Connection "";
    46	            # The original Host, port included: the API checks the host name
    47	            # (DNS rebinding) and compares Origin with it, port included, so a
    48	            # page from another local port cannot post (D10).
    49	            proxy_set_header Host $http_host;
    50	            proxy_set_header X-Request-ID $request_id;
    51	            # The client the per-client LLM limit counts (R36g).
    52	            proxy_set_header X-Real-IP $remote_addr;
    53	            # Server-sent events must not be buffered.
    54	            proxy_buffering off;
    55	            proxy_read_timeout 1h;
    56	        }
    57	
    58	        location / {
    59	            try_files $uri $uri/ /index.html;
    60	        }
    61	    }
    62	}
backend/internal/llm/runner.go:56:	DefaultStepTimeout = 100 * time.Second
backend/internal/llm/runner.go:227:		cfg.StepTimeout = DefaultStepTimeout
backend/internal/llm/stream.go:23:	errIdle          = errors.New("idle_timeout")
backend/internal/llm/stream.go:28:// first, or, once text flows, no byte within idle. Thinking may be silent
backend/internal/llm/stream.go:29:// before the first text, so idle starts with the text. The total limit is a
backend/internal/llm/stream.go:33:	first, idle time.Duration
backend/internal/llm/stream.go:43:func newWatchdog(first, idle time.Duration, cancel context.CancelCauseFunc) *watchdog {
backend/internal/llm/stream.go:44:	w := &watchdog{first: first, idle: idle, cancel: cancel, start: time.Now()}
backend/internal/llm/stream.go:64:		if quiet := time.Since(w.last); quiet < w.idle {
backend/internal/llm/stream.go:65:			w.timer.Reset(w.idle - quiet)
backend/internal/llm/stream.go:88:// textSeen records the first text delta: the idle timer starts.
backend/internal/llm/stream.go:96:		w.timer.Reset(w.idle)
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rn \"statement_timeout\\|idle_in_transaction\\|lock_timeout\\|tcp_keepalives\\|HealthCheckPeriod\\|MaxConnIdle\" backend/internal --include=*.go backend/internal/migrations | grep -v _test | head; grep -n \"pause\\|stop\\|kill\\|disconnect\\|outage\" scripts/chaos.sh | head -40",
 "description": "Check DB timeouts and chaos outage method"
}
```

#### Araç sonucu

```
(eval):1: no matches found: --include=*.go
8:# Usage: make chaos [STEP="rate kill-worker provider-down db-down all-fail"]
11:#   kill-worker    kill -9 the worker at about 30 %, start it again
12:#   provider-down  stop the mock provider for 30 s in the middle of a send
13:#                  (faults off: the outage is the only failure)
14:#   db-down        stop Postgres for 20 s in the middle of a send
137:check() { # check <name> <id> [crash|outage]: the send-check of a finished campaign
138:	crash="" outage=""
139:	case ${3:-} in crash) crash=1 ;; outage) outage=1 ;; esac
140:	if CRASH=$crash OUTAGE=$outage sh "$root/scripts/send-check.sh" "$2" >"$work/check" 2>&1; then
180:step_kill_worker() {
181:	echo "== kill-worker: kill -9 at about 30 %, start again (R35b, R35c, R16c)"
183:	send "$id" || bad "kill-worker: send"
184:	wait_share "$id" 30 || bad "kill-worker: 30 % not reached"
185:	$compose kill -s SIGKILL worker >/dev/null 2>&1
187:	echo "     killed with $left messages in flight"
191:	expect "kill-worker: the campaign completes ($s)" sh -c "[ '$s' = completed ]"
194:	check "kill-worker" "$id" crash
198:	echo "== provider-down: the mock provider stops for 30 s, faults off (R35d, S26)"
199:	# The outage is the only failure here. With the default faults on, a
200:	# message that lost two attempts to the outage failed at the sixth when
202:	# the outage. all-fail covers running out of attempts.
207:	$compose stop mock-provider >/dev/null 2>&1
213:	echo "     at most $n attempts of one message fell into the outage; the sixth comes at least 49.6 s after the first (D4)"
214:	check "provider-down" "$id" outage
219:	echo "== db-down: Postgres stops for 20 s (R35e, S31)"
223:	$compose stop postgres >/dev/null 2>&1
236:	check "db-down" "$id" outage
251:steps=${*:-rate kill-worker provider-down db-down all-fail}
255:	kill-worker) step_kill_worker ;;
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rn \"statement_timeout\\|idle_in_transaction\\|lock_timeout\\|keepalive\\|HealthCheckPeriod\\|MaxConnIdle\\|WithTimeout\" backend/internal backend/cmd | grep -v _test.go | head -30",
 "description": "Grep DB and context timeouts"
}
```

#### Araç sonucu

```
backend/internal/metrics/metrics.go:173:	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
backend/internal/llm/runner.go:255:	stepCtx, cancel := context.WithTimeout(ctx, r.cfg.StepTimeout)
backend/internal/llm/runner.go:285:		recCtx, cancelRec := context.WithTimeout(context.WithoutCancel(ctx), RecordTimeout)
backend/internal/llm/runner.go:366:	callCtx, cancel := context.WithTimeout(stepCtx, r.cfg.CallTimeout)
backend/internal/llm/stream.go:154:	totalCtx, cancelTotal := context.WithTimeoutCause(stepCtx, r.cfg.Stream.Total, errTotal)
backend/internal/dispatch/dispatcher.go:137:	lctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
backend/internal/dispatch/dispatcher.go:423:	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
backend/internal/provider/client.go:86:	ctx, cancel := context.WithTimeout(ctx, c.timeout)
backend/internal/provider/client.go:162:	ctx, cancel := context.WithTimeout(ctx, c.timeout)
backend/internal/httpx/httpx.go:61:	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), grace)
backend/internal/httpx/httpx.go:118:		ctx, cancel := context.WithTimeout(r.Context(), timeout)
backend/internal/campaign/generate.go:110:	rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
backend/internal/campaign/expand.go:60:		rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
backend/internal/db/db.go:125:		pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
backend/internal/api/ratelimit.go:119:			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
backend/cmd/probe/main.go:39:	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
```

### Araç çağrısı: Bash

```
{
 "command": "cat -n compose.yaml | sed -n 1,400p",
 "description": "Read compose.yaml"
}
```

#### Araç sonucu

```
     1	# Smart Campaign Composer - local stack. `docker compose up` works without a
     2	# .env file: every variable has a default here (see .env.example).
     3	# Only `web` is published, and only on 127.0.0.1 (D16).
     4	name: scc
     5	
     6	x-healthcheck: &healthcheck
     7	  interval: 10s
     8	  timeout: 3s
     9	  retries: 3
    10	  start_period: 30s
    11	  start_interval: 1s
    12	
    13	x-hardened: &hardened
    14	  restart: unless-stopped
    15	  read_only: true
    16	  cap_drop: [ALL]
    17	  security_opt: ["no-new-privileges:true"]
    18	
    19	x-app-build: &app-build
    20	  context: .
    21	  dockerfile: backend/Dockerfile
    22	  target: app
    23	
    24	services:
    25	  postgres:
    26	    image: postgres:16.16-alpine3.24@sha256:f2f98726820d0342055351c6e9d36e705f5bfffb3dd53ff556325114b08afb6d
    27	    restart: unless-stopped
    28	    environment:
    29	      POSTGRES_USER: scc_migrator
    30	      POSTGRES_PASSWORD: ${MIGRATOR_DB_PASSWORD:-demo-only-migrator-password}
    31	      POSTGRES_DB: scc
    32	      POSTGRES_INITDB_ARGS: --encoding=UTF8 --locale=C
    33	    volumes:
    34	      - pgdata:/var/lib/postgresql/data
    35	    networks: [core]
    36	    healthcheck:
    37	      <<: *healthcheck
    38	      # -h 127.0.0.1: the temporary server during initdb listens on a socket only.
    39	      test: ["CMD", "pg_isready", "-h", "127.0.0.1", "-U", "scc_migrator", "-d", "scc"]
    40	
    41	  migrate-seed:
    42	    build: *app-build
    43	    command: ["migrate-seed"]
    44	    restart: "no"
    45	    read_only: true
    46	    cap_drop: [ALL]
    47	    security_opt: ["no-new-privileges:true"]
    48	    environment:
    49	      MIGRATOR_DB_PASSWORD: ${MIGRATOR_DB_PASSWORD:-demo-only-migrator-password}
    50	      APP_DB_PASSWORD: ${APP_DB_PASSWORD:-demo-only-app-password}
    51	      MOCK_DB_PASSWORD: ${MOCK_DB_PASSWORD:-demo-only-mock-password}
    52	      SEED_USERS: ${SEED_USERS:-5000}
    53	      LOG_LEVEL: ${LOG_LEVEL:-info}
    54	    depends_on:
    55	      postgres:
    56	        condition: service_healthy
    57	    networks: [core]
    58	
    59	  mock-llm:
    60	    <<: *hardened
    61	    build:
    62	      context: .
    63	      dockerfile: backend/Dockerfile
    64	      target: mock-llm
    65	    environment:
    66	      LOG_LEVEL: ${LOG_LEVEL:-info}
    67	      MOCK_LLM_SCENARIO: ${MOCK_LLM_SCENARIO:-ok}
    68	      MOCK_LLM_CHUNK_DELAY_MS: ${MOCK_LLM_CHUNK_DELAY_MS:-80}
    69	    networks: [core]
    70	    healthcheck:
    71	      <<: *healthcheck
    72	      test: ["CMD", "/usr/local/bin/probe", "http://127.0.0.1:8080/healthz"]
    73	
    74	  mock-provider:
    75	    <<: *hardened
    76	    build:
    77	      context: .
    78	      dockerfile: backend/Dockerfile
    79	      target: mock-provider
    80	    environment:
    81	      MOCK_DB_PASSWORD: ${MOCK_DB_PASSWORD:-demo-only-mock-password}
    82	      MOCK_PROVIDER_5XX_PERCENT: ${MOCK_PROVIDER_5XX_PERCENT:-5}
    83	      MOCK_PROVIDER_429_PERCENT: ${MOCK_PROVIDER_429_PERCENT:-3}
    84	      MOCK_PROVIDER_TIMEOUT_PERCENT: ${MOCK_PROVIDER_TIMEOUT_PERCENT:-1}
    85	      MOCK_PROVIDER_LATENCY_MS: ${MOCK_PROVIDER_LATENCY_MS:-50-500}
    86	      MOCK_PROVIDER_RATE_LIMIT: ${MOCK_PROVIDER_RATE_LIMIT:-100}
    87	      MOCK_PROVIDER_SEED: ${MOCK_PROVIDER_SEED:-20261128}
    88	      LOG_LEVEL: ${LOG_LEVEL:-info}
    89	    depends_on:
    90	      postgres:
    91	        condition: service_healthy
    92	      migrate-seed:
    93	        condition: service_completed_successfully
    94	    networks: [core]
    95	    healthcheck:
    96	      <<: *healthcheck
    97	      test: ["CMD", "/usr/local/bin/probe", "http://127.0.0.1:8080/readyz"]
    98	
    99	  api:
   100	    <<: *hardened
   101	    build: *app-build
   102	    command: ["api"]
   103	    stop_grace_period: 15s
   104	    environment:
   105	      APP_DB_PASSWORD: ${APP_DB_PASSWORD:-demo-only-app-password}
   106	      LLM_PROVIDER: ${LLM_PROVIDER:-auto}
   107	      LLM_MODEL: ${LLM_MODEL:-claude-opus-5-5}
   108	      LLM_EFFORT: ${LLM_EFFORT:-low}
   109	      LLM_REFUSAL_FALLBACK: ${LLM_REFUSAL_FALLBACK:-off}
   110	      SMS_FOOTER: ${SMS_FOOTER:-}
   111	      PUBLIC_BASE_URL: ${PUBLIC_BASE_URL:-http://127.0.0.1:8088}
   112	      UNSUBSCRIBE_HMAC_KEY: ${UNSUBSCRIBE_HMAC_KEY:-demo-only-unsubscribe-key}
   113	      SEND_RATE_PER_SECOND: ${SEND_RATE_PER_SECOND:-90}
   114	      LLM_RATE_PER_MINUTE: ${LLM_RATE_PER_MINUTE:-10}
   115	      ANTHROPIC_API_KEY: ${ANTHROPIC_API_KEY:-}
   116	      LOG_LEVEL: ${LOG_LEVEL:-info}
   117	    depends_on:
   118	      postgres:
   119	        condition: service_healthy
   120	      migrate-seed:
   121	        condition: service_completed_successfully
   122	      mock-llm:
   123	        condition: service_healthy
   124	    networks: [core, edge]
   125	    healthcheck:
   126	      <<: *healthcheck
   127	      test: ["CMD", "/usr/local/bin/probe", "http://127.0.0.1:8080/readyz"]
   128	
   129	  worker:
   130	    <<: *hardened
   131	    build: *app-build
   132	    command: ["worker"]
   133	    stop_grace_period: 15s
   134	    environment:
   135	      APP_DB_PASSWORD: ${APP_DB_PASSWORD:-demo-only-app-password}
   136	      SEND_RATE_PER_SECOND: ${SEND_RATE_PER_SECOND:-90}
   137	      PUBLIC_BASE_URL: ${PUBLIC_BASE_URL:-http://127.0.0.1:8088}
   138	      UNSUBSCRIBE_HMAC_KEY: ${UNSUBSCRIBE_HMAC_KEY:-demo-only-unsubscribe-key}
   139	      LOG_LEVEL: ${LOG_LEVEL:-info}
   140	    depends_on:
   141	      postgres:
   142	        condition: service_healthy
   143	      migrate-seed:
   144	        condition: service_completed_successfully
   145	      mock-provider:
   146	        condition: service_healthy
   147	    networks: [core]
   148	    healthcheck:
   149	      <<: *healthcheck
   150	      test: ["CMD", "/usr/local/bin/probe", "http://127.0.0.1:8080/readyz"]
   151	
   152	  web:
   153	    <<: *hardened
   154	    build:
   155	      context: ./web
   156	      target: runtime
   157	    tmpfs: [/tmp]
   158	    ports:
   159	      - "127.0.0.1:${WEB_PORT:-8088}:8080"
   160	    depends_on:
   161	      api:
   162	        condition: service_healthy
   163	    networks: [core, edge]
   164	    healthcheck:
   165	      <<: *healthcheck
   166	      test: ["CMD", "wget", "-q", "-O", "/dev/null", "http://127.0.0.1:8080/healthz"]
   167	
   168	networks:
   169	  # No internet: postgres, migrate-seed, the mocks and the worker live only here.
   170	  core:
   171	    internal: true
   172	  # Host port for web; internet egress for api (Claude). D16.
   173	  edge: {}
   174	
   175	volumes:
   176	  pgdata: {}
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -n \"NewCounterVec\\|NewHistogramVec\\|NewGaugeVec\\|Labels\\|WithLabelValues\\|func (h \\*HTTP)\\|strconv\" metrics/metrics.go | head -40; sed -n 160,200p metrics/metrics.go",
 "description": "Check metrics labels"
}
```

#### Araç sonucu

```
12:	"strconv"
47:		attempts: prometheus.NewCounterVec(prometheus.CounterOpts{
50:		responses: prometheus.NewCounterVec(prometheus.CounterOpts{
53:		retries: prometheus.NewCounterVec(prometheus.CounterOpts{
56:		finished: prometheus.NewCounterVec(prometheus.CounterOpts{
59:		slotMisses: prometheus.NewCounterVec(prometheus.CounterOpts{
62:		reclaims: prometheus.NewCounterVec(prometheus.CounterOpts{
65:		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
91:		s.attempts.WithLabelValues(r.Channel, r.Outcome).Inc()
94:			code = strconv.Itoa(r.HTTPStatus)
96:		s.responses.WithLabelValues(r.Channel, code).Inc()
97:		s.duration.WithLabelValues(r.Channel).Observe(r.Latency.Seconds())
101:		s.retries.WithLabelValues(r.Channel).Inc()
103:		s.finished.WithLabelValues(r.Channel, r.Status, r.Reason).Inc()
113:	s.finished.WithLabelValues(channel, status, reason).Add(float64(n))
119:		s.slotMisses.WithLabelValues(channel).Inc()
126:		s.reclaims.WithLabelValues(channel).Add(float64(n))
225:		calls: prometheus.NewCounterVec(prometheus.CounterOpts{
228:		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
231:		firstEvent: prometheus.NewHistogramVec(prometheus.HistogramOpts{
234:		tokens: prometheus.NewCounterVec(prometheus.CounterOpts{
237:		invalid: prometheus.NewCounterVec(prometheus.CounterOpts{
240:		fallbacks: prometheus.NewCounterVec(prometheus.CounterOpts{
243:		runs: prometheus.NewCounterVec(prometheus.CounterOpts{
265:	l.calls.WithLabelValues(c.Step, c.Kind, c.Outcome).Inc()
266:	l.duration.WithLabelValues(c.Step).Observe(c.Latency.Seconds())
268:		l.firstEvent.WithLabelValues(c.Step).Observe(c.FirstEvent.Seconds())
270:	l.tokens.WithLabelValues(c.Step, "input").Add(float64(c.InputTokens))
271:	l.tokens.WithLabelValues(c.Step, "output").Add(float64(c.Output))
273:		l.invalid.WithLabelValues(c.Step).Inc()
276:		l.fallbacks.WithLabelValues(c.Step).Inc()
283:		l.runs.WithLabelValues(step, result).Inc()
296:		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
299:		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
309:func (h *HTTP) Observe(route string, code int, d time.Duration) {
313:	h.requests.WithLabelValues(route, strconv.Itoa(code)).Inc()
314:	h.duration.WithLabelValues(route).Observe(d.Seconds())

// queueSQL counts every channel and status, the zero rows included, so a
// gauge goes back to 0 instead of disappearing.
const queueSQL = `SELECT c.channel, s.status, count(m.id),
	coalesce(extract(epoch FROM clock.app_now() - min(m.next_attempt_at)
		FILTER (WHERE m.status IN ('pending','retry') AND m.next_attempt_at <= clock.app_now())), 0)::float8
	FROM (VALUES ('sms'), ('email')) c(channel)
	CROSS JOIN (VALUES ('pending'), ('in_flight'), ('retry'), ('sent'), ('failed'), ('skipped')) s(status)
	LEFT JOIN messages m ON m.channel = c.channel AND m.status = s.status
	GROUP BY c.channel, s.status`

// Collect implements prometheus.Collector.
func (q *Queue) Collect(ch chan<- prometheus.Metric) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	rows, err := q.pool.Query(ctx, queueSQL)
	if err != nil {
		ch <- prometheus.MustNewConstMetric(q.up, prometheus.GaugeValue, 0)
		return
	}
	defer rows.Close()
	depth := map[string]float64{"sms": 0, "email": 0}
	oldest := map[string]float64{"sms": 0, "email": 0}
	for rows.Next() {
		var (
			channel, status string
			n               int64
			age             float64
		)
		if err := rows.Scan(&channel, &status, &n, &age); err != nil {
			ch <- prometheus.MustNewConstMetric(q.up, prometheus.GaugeValue, 0)
			return
		}
		ch <- prometheus.MustNewConstMetric(q.messages, prometheus.GaugeValue, float64(n), channel, status)
		if status == "pending" || status == "retry" || status == "in_flight" {
			depth[channel] += float64(n)
		}
		oldest[channel] = max(oldest[channel], age)
	}
	ok := 1.0
	if rows.Err() != nil {
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal/campaign && grep -n \"func llmError\" -A40 *.go | head -60; sed -n 325,400p content.go",
 "description": "Read llmError mapping and Preview"
}
```

#### Araç sonucu

```
generate.go:145:func llmError(err error) error {
generate.go-146-	var f *llm.Failure
generate.go-147-	if !errors.As(err, &f) {
generate.go-148-		return err
generate.go-149-	}
generate.go-150-	switch f.Kind {
generate.go-151-	case llm.FailOutputInvalid:
generate.go-152-		return apperr.New(apperr.LLMOutputInvalid, "the model produced no valid output").
generate.go-153-			With("attempts", f.Attempts).WithFields(Fields(f.Issues))
generate.go-154-	case llm.FailRefused:
generate.go-155-		return apperr.New(apperr.LLMRefused, "the model declined the request").With("category", f.RefusalCategory)
generate.go-156-	case llm.FailTimeout:
generate.go-157-		return apperr.New(apperr.LLMTimeout, "the model did not answer in time").With("attempts", f.Attempts)
generate.go-158-	case llm.FailRejected:
generate.go-159-		return apperr.New(apperr.LLMRequestRejected, "the LLM API rejected the request").With("status", f.HTTPStatus)
generate.go-160-	case llm.FailAuth:
generate.go-161-		return apperr.New(apperr.LLMAuthFailed, "the LLM API key was not accepted")
generate.go-162-	case llm.FailCanceled:
generate.go-163-		return context.Canceled
generate.go-164-	default:
generate.go-165-		return apperr.New(apperr.LLMUnavailable, "the LLM API is unavailable").
generate.go-166-			With("attempts", f.Attempts).With("status", f.HTTPStatus)
generate.go-167-	}
generate.go-168-}
generate.go-169-
generate.go-170-// SegmentMaxTokens bounds the segment answer, thinking included (phase 4
generate.go-171-// plan, decision 6).
generate.go-172-const SegmentMaxTokens = 16000
generate.go-173-
generate.go-174-// envelope is the user message: the brief as data (so text in it cannot
generate.go-175-// change the prompt's structure) and, on a repair, the rejected output with
generate.go-176-// its issues (R25a).
generate.go-177-type envelope struct {
generate.go-178-	Brief  string       `json:"brief"`
generate.go-179-	Repair *repairInput `json:"repair,omitempty"`
generate.go-180-}
generate.go-181-
generate.go-182-type repairInput struct {
generate.go-183-	Round          int           `json:"round"`
generate.go-184-	PreviousOutput string        `json:"previous_output"`
generate.go-185-	Errors         []jsonx.Issue `json:"errors"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// Preview renders the campaign's content (R10f): in the worst case of the
// audience, and for one recipient of it when userID is set.
func (s *Service) Preview(ctx context.Context, id string, userID int64) (Preview, error) {
	if !ids.Valid(id) {
		return Preview{}, notFound()
	}
	c, err := get(ctx, s.db, id)
	if err != nil {
		return Preview{}, err
	}
	if c.ContentVersionID == nil {
		return Preview{}, apperr.New(apperr.ContentRequired, "the campaign has no content yet")
	}
	if c.SegmentVersionID == nil {
		return Preview{}, apperr.New(apperr.SegmentRequired, "the campaign has no audience yet")
	}
	sv, err := getSegmentVersion(ctx, s.db, *c.SegmentVersionID)
	if err != nil {
		return Preview{}, err
	}
	cv, err := getContentVersion(ctx, s.db, *c.ContentVersionID)
	if err != nil {
		return Preview{}, err
	}
	var p Preview
	smsWorst, err := longestValues(ctx, s.db, sv.Rule, smsChannel)
	if err != nil {
		return p, err
	}
	emailWorst, err := longestValues(ctx, s.db, sv.Rule, emailChannel)
	if err != nil {
		return p, err
	}
	sample, err := s.unsubscribeURL(ctx, c.ID, 0)
	if err != nil {
		return p, err
	}
	p.WorstCase = s.render(c, cv.Content, content.SetTR, smsWorst, emailWorst, sample, true, true)
	used, _ := usedSet(c, &cv)
	for _, k := range used.Keys() {
		if k == content.SetTR {
			continue
		}
		if p.WorstCases == nil {
			p.WorstCases = map[string]Rendered{}
		}
		p.WorstCases[k] = s.render(c, used[k], k, smsWorst, emailWorst, sample, true, true)
	}
	if p.Recipients, err = recipients(ctx, s.db, sv.Rule, c.Channels); err != nil {
		return p, err
	}
	if userID > 0 {
		r, err := recipient(ctx, s.db, sv.Rule, c, userID)
		if err != nil {
			return p, err
		}
		url, err := s.unsubscribeURL(ctx, c.ID, userID)
		if err != nil {
			return p, err
		}
		key := variantFor(c, &cv, r.language, userID)
		out := s.render(c, cv.Set()[key], key, r.values, r.values, url, r.sms, r.email)
		out.UserID = userID
		p.Recipient = &out
	}
	return p, nil
}

// variantFor is the set a recipient gets (D30): the English one for an
// English speaker when the campaign writes for English and has it, Turkish
// otherwise; with an A/B test, the B set of that language for the half of
// the people whose bucket is 1 (abBucket). dispatch.Enqueue makes the same
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && cat -n api/live.ts | head -120; grep -rn \"as_of\\|stale\\|bayat\\|close()\" stores/*.ts views/*.vue components/*.vue 2>/dev/null | grep -i \"live\\|as_of\\|stale\\|events\" | head -20",
 "description": "Read web live stream client"
}
```

#### Araç sonucu

```
     1	// The live status of a send (D7, R20d): an EventSource on /events. After any
     2	// error the source is closed and opened again with a backoff of 0.5, 1, then
     3	// at most 2 s: the browser's own reconnect stops for good on a proxy's 502.
     4	// A new stream numbers its snapshots from the start, so the last sequence
     5	// seen is forgotten on every reconnect.
     6	import type { Snapshot } from './types'
     7	
     8	export type LiveState = 'live' | 'reconnecting'
     9	
    10	const firstDelay = 500
    11	const maxDelay = 2000
    12	
    13	export function watchCampaign(
    14	  id: string,
    15	  onSnapshot: (s: Snapshot) => void,
    16	  onState: (s: LiveState) => void,
    17	  open: (url: string) => EventSource = (url) => new EventSource(url),
    18	): () => void {
    19	  let source: EventSource | null = null
    20	  let timer: ReturnType<typeof setTimeout> | undefined
    21	  let delay = firstDelay
    22	  let stopped = false
    23	
    24	  function connect() {
    25	    let lastSeq = -1
    26	    const s = open(`/api/campaigns/${encodeURIComponent(id)}/events`)
    27	    source = s
    28	    s.addEventListener('snapshot', (e) => {
    29	      const snap = JSON.parse((e as MessageEvent<string>).data) as Snapshot
    30	      if (snap.seq <= lastSeq) return
    31	      lastSeq = snap.seq
    32	      delay = firstDelay
    33	      onState('live')
    34	      onSnapshot(snap)
    35	    })
    36	    s.onerror = () => {
    37	      s.close()
    38	      if (stopped || source !== s) return
    39	      onState('reconnecting')
    40	      timer = setTimeout(connect, delay)
    41	      delay = Math.min(delay * 2, maxDelay)
    42	    }
    43	  }
    44	
    45	  connect()
    46	  return () => {
    47	    stopped = true
    48	    if (timer !== undefined) clearTimeout(timer)
    49	    source?.close()
    50	  }
    51	}
stores/campaign.ts:45:// The open campaign. Every edit sends the version the user saw; a stale
components/CampaignSummary.vue:97:        :title="istanbulTime(campaign.segment.counts.as_of)"
components/CampaignSummary.vue:99:        {{ istanbulShortTime(campaign.segment.counts.as_of) }} itibarıyla. Kesin kitle gönderim anında belirlenir.
components/SendDialog.vue:27:const asOf = computed(() => (store.detail?.segment ? istanbulShortTime(store.detail.segment.counts.as_of) : ''))
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rn \"R35a\\|ShutdownGrace\\|kapanırken\\|SIGTERM\" docs/architecture.md docs/requirements.md DECISIONS.md README.md | head -20; grep -rn \"func (j \\*ContentJob) Close\\|func (j \\*.*) Close\" backend/internal/campaign/*.go",
 "description": "Find shutdown requirements and job close"
}
```

#### Araç sonucu

```
docs/architecture.md:101:   - sonucu D4'e göre sınıflar ve kira token'ıyla korunan tek ifadeyle yazar (`sent` / `retry` / `failed`); aynı ifade `send_attempts`'e deneme satırını ekler. SIGTERM'de gönderilmemiş kiralar sayaç artmadan bırakılır.
docs/architecture.md:472:| `in_flight → pending` ya da `retry` | Worker | Temiz bırakma (SIGTERM, S37) | Sayaçlar artmaz; `next_attempt_at = app_now()` |
docs/architecture.md:476:- **Temiz bırakma** (SIGTERM, S37) mesajı kiralanmadan önceki durumuna döndürür; sayaçlar artmaz.
docs/architecture.md:484:| İçerik stream'i | Sekme kapanır; proxy tamponlar; düşünme ilk metni geciktirir; akış ortasında hata ya da kopma; model susar; tarayıcı okumayı bırakır | İstek bağlamı iptali LLM çağrısını durdurur: `canceled` kaydı yazılır, kira bırakılır, içerik yazılmaz (R26e, Y13). nginx tamponlaması kapalı; api-smoke ilk ve son bayt arasını ölçer (R7e). Zamanlayıcılar (D23): ilk bayt 20 sn (ping dahil herhangi bir bayt), ilk metin parçasından sonra boşta kalma 15 sn, çağrı başına toplam 90 sn. Akış ortasındaki `error` olayı türüne göre sınıflanır. `message_stop` gelmeden kopan akış `stream_incomplete` olur ve yeniden denenir. Taslak `draft_discarded` ile atılır; yarım metin doğrulanmaz, kaydedilmez (R7d). Yanıta her yazmanın 10 sn süre sınırı var; yazmayı yalnızca istek goroutine'i yapar. Sunucu kapanırken süren akış `UNAVAILABLE` ile biter, hata olarak loglanmaz. |
docs/architecture.md:673:| S19 | SIGTERM (deploy, `docker compose restart`) | Kayıp | Yeni kiralama durur, gönderilmemiş kiralar bırakılır, uçuştaki istekler en fazla 10 sn içinde biter; bitmezse kira dolar (R35a) | Kayıp olmaz |
docs/requirements.md:90:| R35 | NF | Çökme, yeniden başlatma ve graceful shutdown | (a) SIGTERM'de worker yeni iş almaz, uçuştaki işleri ≤ 10 sn içinde bitirir ya da serbest bırakır; (b) `kill -9` sonrası "gönderiliyor"da takılan mesajlar lease süresi (öneri 30 sn) dolunca geri alınır; (c) 2.000 mesajlık gönderimin ortasında worker öldürülüp yeniden başlatılır → kayıp 0, yineleme 0; (d) mock provider 30 sn tamamen kapalı kalırsa sistem kilitlenmez ve mesajlar retry ile tamamlanır (R17a ufku içinde, kayıp 0); (e) DB ≤ 30 sn erişilemezse API 503 döner, worker'lar bekler; DB dönünce müdahalesiz toparlanır; (f) sağlayıcı %100 hata verirse kampanya döngüye girmez: azami denemeden sonra mesajlar `failed`, kampanya `completed_with_failures` | B §Güvenilirlik ("sistemin dayanıklılığı", "gönderim sürecinin güvenilirliği") | ◆ | MVP | açık |
DECISIONS.md:86:  - SIGTERM'de yeni kiralama yapılmaz ve gönderilmemiş kiralar bırakılır (temiz bırakma). Bırakılan mesaj kiralanmadan önceki durumuna döner: `attempts = 0` ise `pending`, değilse `retry`. Entrypoint exec biçiminde olduğu için sinyal binary'ye ulaşır.
DECISIONS.md:331:  - Sunucu kapanırken açık akışları hemen kapatır (`httpx.StreamContext`). Yoksa açık bir akış kapanışı 10 sn tutuyor, süreç 1 koduyla çıkıyordu (`TestShutdownEndsOpenStreams`).
DECISIONS.md:356:    - Temiz bırakma (SIGTERM, S37) mesajı kiralanmadan önceki durumuna döndürür: `in_flight → pending` ya da `in_flight → retry`.
DECISIONS.md:558:| İmajlar | Çok aşamalı build; sürümü sabit, çok mimarili temel imajlar; root olmayan kullanıcı; exec biçiminde entrypoint | — | R35a, R36g, R42a |
DECISIONS.md:1141:| B12 | §5 mesaj diyagramında temiz bırakma (SIGTERM, S37) ve zehirli mesaj geçişleri yoktu (R34a). | Düşük | Geçişler diyagrama ve D8'e eklendi | D8; mimari §5 |
backend/internal/campaign/content.go:216:func (j *ContentJob) Close() {
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal/campaign && grep -n \"^func list\" -A40 repo.go service.go | head -50; grep -n \"Statuses\" state.go | head",
 "description": "Read list query"
}
```

#### Araç sonucu

```
repo.go:436:func list(ctx context.Context, q Query, limit int, after *cursor, status string) ([]Summary, error) {
repo.go-437-	args := []any{limit, status}
repo.go-438-	where := "WHERE ($2 = '' OR status = $2)"
repo.go-439-	if after != nil {
repo.go-440-		args = append(args, after.CreatedAt, after.ID)
repo.go-441-		where += " AND (created_at, id) < ($3, $4)"
repo.go-442-	}
repo.go-443-	rows, err := q.Query(ctx, `SELECT id::text, brief, status, channels, version, created_at, updated_at,
repo.go-444-		       CASE WHEN status = 'scheduled' THEN send_at END
repo.go-445-		FROM campaigns `+where+` ORDER BY created_at DESC, id DESC LIMIT $1`, args...)
repo.go-446-	if err != nil {
repo.go-447-		return nil, fmt.Errorf("list campaigns: %w", err)
repo.go-448-	}
repo.go-449-	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Summary, error) {
repo.go-450-		var (
repo.go-451-			s      Summary
repo.go-452-			status string
repo.go-453-		)
repo.go-454-		err := row.Scan(&s.ID, &s.Brief, &status, &s.Channels, &s.Version, &s.CreatedAt, &s.UpdatedAt, &s.SendAt)
repo.go-455-		s.Status = Status(status)
repo.go-456-		return s, err
repo.go-457-	})
repo.go-458-}
12:// Statuses.
58:// Statuses lists every status.
59:var Statuses = []Status{Draft, Approved, Scheduled, Sending, Completed, CompletedWithFailures}
```

### Araç çağrısı: Bash

```
{
 "command": "grep -n 'Name:\\|Default:' backend/internal/config/config.go | paste - - | head -40; grep -n \"LLM_RATE\\|SEND_RATE\\|WEB_PORT\\|PUBLIC_BASE_URL\" README.md .env.example | head -20",
 "description": "List config registry defaults and docs"
}
```

#### Araç sonucu

```
50:	{Name: "LOG_LEVEL", Default: "info", Services: []Service{API, Worker, MigrateSeed, MockProvider, MockLLM}, Description: "Log level: debug, info, warn or error."},	51:	{Name: "LLM_PROVIDER", Default: "auto", Services: []Service{API}, Description: "auto (Claude when ANTHROPIC_API_KEY is set, otherwise the mock), mock, or claude."},
52:	{Name: "ANTHROPIC_API_KEY", Default: "", Secret: true, Services: []Service{API}, Description: "Claude API key; empty means the mock LLM is used."},	53:	{Name: "LLM_MODEL", Default: "claude-opus-5-5", Services: []Service{API}, Description: "Claude model id (R28c)."},
54:	{Name: "LLM_EFFORT", Default: "low", Services: []Service{API}, Description: "Effort sent with every LLM request: low, medium, high, xhigh or max."},	55:	{Name: "LLM_REFUSAL_FALLBACK", Default: "off", Services: []Service{API}, Description: "off: a refusal ends the step; on: a refused request is answered by a fallback model (beta field, never tried against the real API; turn on only with a key and make smoke-live)."},
56:	{Name: "MOCK_LLM_SCENARIO", Default: "ok", Services: []Service{MockLLM}, Description: "Default mock-llm scenario; a brief can pick another with [mock:<name>]."},	57:	{Name: "MOCK_LLM_CHUNK_DELAY_MS", Default: "80", Services: []Service{MockLLM}, Description: "Delay between the streamed chunks of mock-llm, in milliseconds."},
58:	{Name: "SMS_FOOTER", Default: "", Services: []Service{API}, Description: "Fixed SMS footer (e.g. an opt-out text); it counts toward the 160 limit (Y25)."},	59:	{Name: "PUBLIC_BASE_URL", Default: "http://127.0.0.1:8088", Services: []Service{API, Worker}, Description: "Base URL of the links in messages (the unsubscribe page, D15)."},
60:	{Name: "UNSUBSCRIBE_HMAC_KEY", Default: "demo-only-unsubscribe-key", Secret: true, Services: []Service{API, Worker}, Description: "Key of the unsubscribe link tokens: HMAC of the message id (D15)."},	61:	{Name: "SEND_RATE_PER_SECOND", Default: "90", Services: []Service{API, Worker}, Description: "Messages per second per channel the worker sends at most (D2, R15d); 1 to 100."},
62:	{Name: "LLM_RATE_PER_MINUTE", Default: "10", Services: []Service{API}, Description: "LLM generations (audience or content) one client may start per minute (R36g); 0: no limit."},	63:	{Name: "MOCK_PROVIDER_5XX_PERCENT", Default: "5", Services: []Service{MockProvider}, Description: "Share of requests the mock provider answers with 503, in percent (R18f)."},
64:	{Name: "MOCK_PROVIDER_429_PERCENT", Default: "3", Services: []Service{MockProvider}, Description: "Share of requests the mock provider answers with an injected 429 and Retry-After, in percent (R18f)."},	65:	{Name: "MOCK_PROVIDER_TIMEOUT_PERCENT", Default: "1", Services: []Service{MockProvider}, Description: "Share of requests the mock provider accepts but answers too late, in percent (R18f)."},
66:	{Name: "MOCK_PROVIDER_LATENCY_MS", Default: "50-500", Services: []Service{MockProvider}, Description: "Response latency range of the mock provider in milliseconds, min-max (R18f)."},	67:	{Name: "MOCK_PROVIDER_RATE_LIMIT", Default: "100", Services: []Service{MockProvider}, Description: "The mock provider's own limit per channel in any 1 s window; above it it answers 429 (R18b)."},
68:	{Name: "MOCK_PROVIDER_SEED", Default: "20261128", Services: []Service{MockProvider}, Description: "Seed of the mock provider's deterministic fault decisions (R18c)."},	69:	{Name: "APP_DB_PASSWORD", Default: "demo-only-app-password", Secret: true, Services: []Service{API, Worker, MigrateSeed}, Description: "Password of the scc_app database role."},
70:	{Name: "MOCK_DB_PASSWORD", Default: "demo-only-mock-password", Secret: true, Services: []Service{MockProvider, MigrateSeed}, Description: "Password of the scc_mock database role."},	71:	{Name: "MIGRATOR_DB_PASSWORD", Default: "demo-only-migrator-password", Secret: true, Services: []Service{MigrateSeed}, Description: "Password of the scc_migrator admin role; Postgres applies it only when the volume is created."},
72:	{Name: "SEED_USERS", Default: "5000", Services: []Service{MigrateSeed}, Description: "Number of seed users."},	73:	{Name: "WEB_PORT", Default: "8088", ComposeOnly: true, Description: "Host port of the web UI, bound to 127.0.0.1."},
74:	{Name: "SCC_TEST_DATABASE_URL", Default: "", Secret: true, Services: []Service{Tests}, Description: "Admin URL of the test Postgres maintenance database."},	75:	{Name: "SCC_TEST_SANDBOX", Default: "", Services: []Service{Tests}, Description: "Set to 1 inside the offline test sandbox; database tests then fail instead of skipping."},
README.md:27:Arayüz: <http://127.0.0.1:8088> (port `WEB_PORT` ile değiştirilebilir). Veritabanı host'a açılmaz.
README.md:34:- **Üretim sınırı:** Aynı istemci kitle ve içerik üretimini ortalama dakikada 10, art arda en fazla 10 kez başlatabilir (`LLM_RATE_PER_MINUTE`, 0: sınır yok). Fazlası 429 alır ve arayüz kaç saniye beklemek gerektiğini söyler; modele ulaşmayan istek hak harcamaz.
README.md:53:  - `PUBLIC_BASE_URL` (`http://127.0.0.1:8088`): e-postadaki abonelikten çıkma bağlantısının adresi. Bağlantı `/abonelik-iptal/<token>` demo sayfasına gider; sayfa şimdilik yalnızca bilgi verir.
README.md:65:  - **İstek/sn:** sağlayıcıya giden her istek, tekrar denemeler dahil. Hız sınırının saydığı budur; sınır kanal başına saniyede 90'dır (`SEND_RATE_PER_SECOND`).
.env.example:33:# (default http://127.0.0.1:8088; change it together with WEB_PORT).
.env.example:34:PUBLIC_BASE_URL=
.env.example:40:SEND_RATE_PER_SECOND=
.env.example:43:LLM_RATE_PER_MINUTE=
.env.example:60:WEB_PORT=
```

### Araç çağrısı: Bash

```
{
 "command": "cat -n scripts/send-check.sh | head -80; cat -n scripts/smoke.sh | head -60",
 "description": "Read send-check and smoke scripts"
}
```

#### Araç sonucu

```
     1	#!/bin/sh
     2	# Compares a finished send with the mock provider's own records (D24):
     3	#   - the dashboard's "sent" (GET /stats through nginx) equals the messages
     4	#     the provider accepted: nothing lost, nothing twice;
     5	#   - no address and no idempotency key was accepted twice;
     6	#   - the provider never answered its own "too fast" 429 (rate_limited);
     7	#     its injected 429s (fault_429) are shown apart, they are expected;
     8	#   - every provider request is an attempt the worker recorded, and no 1 s
     9	#     window held more than 100 requests per channel.
    10	# The provider numbers come from backend/internal/testkit/send_check.sql, the
    11	# file the Go tests run, through psql in the postgres container; the host
    12	# parses no JSON. Usage: make send-check CAMPAIGN=<id> [CRASH=1 | OUTAGE=1]
    13	# (honours WEB_PORT). After a crashed worker (CRASH=1) or an outage of the
    14	# provider or the database (OUTAGE=1) the provider's request count cannot
    15	# equal the recorded attempts; the difference is printed with its reason,
    16	# while sent = accepted and the duplicate checks stay strict (D26).
    17	# Exits 1 when a check fails, 2 on a bad argument.
    18	set -u
    19	
    20	id=${1:-}
    21	case $id in
    22		????????-????-????-????-????????????) ;;
    23		*)
    24			echo "usage: make send-check CAMPAIGN=<campaign id>" >&2
    25			exit 2
    26			;;
    27	esac
    28	case $id in
    29		*[!0-9a-f-]*)
    30			echo "not a campaign id: $id" >&2
    31			exit 2
    32			;;
    33	esac
    34	
    35	root=$(cd "$(dirname "$0")/.." && pwd)
    36	base="http://127.0.0.1:${WEB_PORT:-8088}"
    37	limit=100
    38	
    39	psql_at() {
    40		docker compose -f "$root/compose.yaml" exec -T postgres psql -U scc_migrator -d scc -AtqF ' ' -v ON_ERROR_STOP=1 "$@"
    41	}
    42	
    43	if ! stats=$(curl -fsS --max-time 10 "$base/api/campaigns/$id/stats"); then
    44		echo "FAIL cannot read the dashboard numbers of $id" >&2
    45		exit 1
    46	fi
    47	# The dashboard's sent per channel, parsed by jsonb in the container.
    48	if ! dash=$(printf '%s\n' "SELECT coalesce(:'stats'::jsonb #>> '{channels,sms,sent}', '0') || ' ' ||
    49		coalesce(:'stats'::jsonb #>> '{channels,email,sent}', '0')" | psql_at -v stats="$stats"); then
    50		echo "FAIL cannot read the dashboard numbers" >&2
    51		exit 1
    52	fi
    53	if ! rows=$({
    54		printf '%s\n' "SELECT set_config('scc.check_campaign', :'id', false) \\g /dev/null"
    55		cat "$root/backend/internal/testkit/send_check.sql"
    56		printf ';\n'
    57	} | psql_at -v id="$id"); then
    58		echo "FAIL the provider query failed" >&2
    59		exit 1
    60	fi
    61	if [ -z "$rows" ]; then
    62		echo "FAIL campaign $id has no messages" >&2
    63		exit 1
    64	fi
    65	
    66	set -- $dash
    67	dash_sms=${1:-0} dash_email=${2:-0}
    68	
    69	# sent_1s: our requests in any 1 s window, by the moment they left the
    70	# worker; peak_1s: the same window as the provider logged their arrival.
    71	printf '%-6s %-24s %8s %10s %9s %9s %13s %9s %9s %8s %13s %8s %8s\n' \
    72		channel status messages dashboard accepted dup_addr double_accept requests attempts own_429 injected_429 sent_1s peak_1s
    73	fail=0
    74	while read -r ch st total sent accepted dup dbl requests attempts own injected peak sent_peak; do
    75		[ -n "$ch" ] || continue
    76		shown=$dash_sms
    77		[ "$ch" = email ] && shown=$dash_email
    78		printf '%-6s %-24s %8s %10s %9s %9s %13s %9s %9s %8s %13s %8s %8s\n' \
    79			"$ch" "$st" "$total" "$shown" "$accepted" "$dup" "$dbl" "$requests" "$attempts" "$own" "$injected" "$sent_peak" "$peak"
    80		problems=""
     1	#!/bin/sh
     2	# Checks the running stack from the host. Needs only docker and curl.
     3	# Usage: make smoke   (honours WEB_PORT and COMPOSE_PROJECT_NAME)
     4	set -u
     5	
     6	port="${WEB_PORT:-8088}"
     7	base="http://127.0.0.1:${port}"
     8	fail=0
     9	
    10	check() {
    11		name=$1
    12		shift
    13		if "$@" >/dev/null 2>&1; then
    14			echo "ok   $name"
    15		else
    16			echo "FAIL $name"
    17			fail=1
    18		fi
    19	}
    20	
    21	check "web /healthz answers 200" sh -c "curl -fsS --max-time 5 '$base/healthz' | grep -qx ok"
    22	check "the SPA is served in Turkish" sh -c "curl -fsS --max-time 5 '$base/' | grep -q '<html lang=\"tr\">'"
    23	check "an unknown /api route is a JSON 404 from the api" sh -c "curl -s --max-time 5 '$base/api/__smoke__' | grep -q '\"code\":\"NOT_FOUND\"'"
    24	check "internal /readyz is not proxied" sh -c "! curl -s --max-time 5 '$base/readyz' | grep -q '\"checks\"'"
    25	for svc in postgres mock-llm mock-provider api worker web; do
    26		check "$svc is healthy" sh -c "docker compose ps --format '{{.Health}}' $svc | grep -qx healthy"
    27	done
    28	check "migrate-seed exited with code 0" sh -c "docker compose ps -a --format '{{.ExitCode}}' migrate-seed | grep -qx 0"
    29	
    30	# `docker compose port` prints ":0" for an unpublished port, so read the
    31	# container's actual host port bindings instead.
    32	no_host_port() {
    33		id=$(docker compose ps -q postgres) && [ -n "$id" ] &&
    34			[ "$(docker inspect -f '{{json .HostConfig.PortBindings}}' "$id")" = "{}" ]
    35	}
    36	check "postgres publishes no host port" no_host_port
    37	
    38	# R36g: no process of the stack runs as root (postgres drops to its own user
    39	# in its entrypoint; our images run as a fixed non-root user).
    40	no_root() {
    41		out=$(docker compose top postgres mock-llm mock-provider api worker web) && [ -n "$out" ] &&
    42			! printf '%s\n' "$out" | awk 'NR > 1 && ($3 == "root" || $3 == "0") { found = 1 } END { exit !found }'
    43	}
    44	check "no process runs as root" no_root
    45	
    46	exit $fail
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 80,140p scripts/send-check.sh; grep -n \"compose\\b\\|COMPOSE_PROJECT\\|-p \" scripts/send-check.sh scripts/chaos.sh | head",
 "description": "Read the rest of send-check"
}
```

#### Araç sonucu

```
	problems=""
	case $st in completed*) ;; *) problems="$problems; still $st" ;; esac
	[ "$shown" = "$sent" ] || problems="$problems; the dashboard shows $shown, the database $sent"
	[ "$sent" = "$accepted" ] || problems="$problems; sent $sent but the provider accepted $accepted"
	[ "$dup" = 0 ] || problems="$problems; $dup addresses accepted twice"
	[ "$dbl" = 0 ] || problems="$problems; $dbl keys accepted twice"
	[ "$own" = 0 ] || problems="$problems; $own own 429s (too fast)"
	if [ -n "${OUTAGE:-}" ]; then
		# The provider's own log is incomplete around an outage: a request
		# can reach it as it stops (no log line), or it cannot write its log
		# while the database it shares with us is down (test setup only; a
		# real provider is independent). The worker may also lose results.
		if [ "$requests" -gt "$attempts" ]; then
			echo "info $ch: $((requests - attempts)) requests reached the provider without a recorded result (outage)"
		elif [ "$attempts" -gt "$requests" ]; then
			echo "info $ch: $((attempts - requests)) recorded attempts are missing from the provider's own log (it stopped or could not write during the outage)"
		fi
	elif [ -n "${CRASH:-}" ]; then
		# After a crash a request may have reached the provider with its
		# result never written; the retry under the same key was answered
		# from the first acceptance (D26).
		[ "$requests" -ge "$attempts" ] || problems="$problems; $requests provider requests but $attempts recorded attempts reached it"
		[ "$requests" = "$attempts" ] || echo "info $ch: $((requests - attempts)) requests reached the provider without a recorded result (crash)"
	else
		[ "$requests" = "$attempts" ] || problems="$problems; $requests provider requests but $attempts recorded attempts reached it"
	fi
	[ "$sent_peak" -le "$limit" ] || problems="$problems; we sent $sent_peak requests in one second"
	[ "$peak" -le "$limit" ] || problems="$problems; $peak requests arrived in one second (we sent at most $sent_peak)"
	if [ -n "$problems" ]; then
		echo "FAIL $ch${problems}"
		fail=1
	else
		echo "ok   $ch: dashboard sent $shown = provider accepted $accepted; no duplicates; own 429s 0 (injected 429s $injected); peak sent $sent_peak/s, arrived $peak/s"
	fi
done <<EOF
$rows
EOF
exit $fail
scripts/send-check.sh:40:	docker compose -f "$root/compose.yaml" exec -T postgres psql -U scc_migrator -d scc -AtqF ' ' -v ON_ERROR_STOP=1 "$@"
scripts/chaos.sh:5:# breaks something with docker compose, waits for the end and runs the
scripts/chaos.sh:16:# The mock provider and the worker count are put back to the compose
scripts/chaos.sh:24:compose="docker compose -f $root/compose.yaml"
scripts/chaos.sh:28:# every compose command that follows. Exported, so a later `up` of the worker
scripts/chaos.sh:37:	$compose up -d --wait mock-provider >/dev/null 2>&1
scripts/chaos.sh:42:	$compose up -d --wait --scale worker=1 worker >/dev/null 2>&1
scripts/chaos.sh:70:psql_at() { $compose exec -T postgres psql -U scc_migrator -d scc -AtqF ' ' -v ON_ERROR_STOP=1 "$@"; }
scripts/chaos.sh:151:	$compose up -d --wait --scale worker=2 worker >/dev/null 2>&1
scripts/chaos.sh:177:	$compose up -d --wait --scale worker=1 worker >/dev/null 2>&1
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && grep -rn \"watchCampaign\" --include=*.ts --include=*.vue . | grep -v test | grep -v spec; grep -rn \"watchCampaign(\" -B3 -A15 stores/*.ts | grep -n \"status\\|completed\\|stop\" | head -20",
 "description": "Find where live stream is opened and stopped"
}
```

#### Araç sonucu

```
(eval):1: no matches found: --include=*.ts
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && grep -rn \"watchCampaign\" . | grep -v \"\\.spec\\.\\|\\.test\\.\" ; ",
 "description": "Find watchCampaign usages"
}
```

#### Araç sonucu (hata)

```
PreToolUse:Bash hook error: [command hook 1]: bash-guard: blocked: grep -r on . also reads .env; name the directories or add --include or --exclude=.env.

```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web && grep -rn \"watchCampaign\" src/stores src/views src/components src/api | grep -v \"spec\\|test\"",
 "description": "Find watchCampaign usages in src"
}
```

#### Araç sonucu

```
src/api/live.ts:13:export function watchCampaign(
src/components/SendDashboard.vue:4:import { watchCampaign, type LiveState } from '../api/live'
src/components/SendDashboard.vue:26:  stop = watchCampaign(
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web && sed -n 1,70p src/components/SendDashboard.vue",
 "description": "Read SendDashboard script"
}
```

#### Araç sonucu

```
<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'

import { watchCampaign, type LiveState } from '../api/live'
import type { ChannelName, Snapshot } from '../api/types'
import { channelLabels, excludedLabels, failureLabels, istanbulClockTime, setLabel, statusLabels } from '../i18n/tr'
import { useCampaignStore } from '../stores/campaign'
import { dashboardRows } from '../stores/dashboard'
import { useMetaStore } from '../stores/meta'

// The live send (R20): every number comes from one snapshot, so the rows add
// up (R20c); the two rates sit next to the limit: requests per second count
// every provider request, retries included, which is what the limit governs;
// sent per second counts acceptances (D24). Right after the send the worker
// is still creating the messages: the counters wait for them (R14a). The
// connection comes back by itself (R20d).
const store = useCampaignStore()
const meta = useMetaStore()
const snap = ref<Snapshot | null>(null)
const state = ref<LiveState | 'connecting'>('connecting')
let stop: () => void = () => {}

onMounted(() => {
  const id = store.detail?.id
  if (!id) return
  stop = watchCampaign(
    id,
    (s) => {
      snap.value = s
      remember(s)
      if (store.detail && s.status !== store.detail.status) void store.refresh()
    },
    (s) => {
      state.value = s
    },
  )
})
onBeforeUnmount(() => stop())

const rows = computed(() => (snap.value ? dashboardRows(snap.value) : []))
const fmt = new Intl.NumberFormat('tr-TR')

// D29: the requests per second of each channel over the last minute of
// snapshots, drawn against the limit. The history lives in the page only;
// a reload starts it again.
const span = 60
const history = ref<Record<ChannelName, number[]>>({ sms: [], email: [] })
function remember(s: Snapshot) {
  if (s.expanding) return
  for (const ch of ['sms', 'email'] as const) {
    const c = s.channels[ch]
    if (!c) continue
    history.value[ch] = [...history.value[ch], c.requests_per_s].slice(-span)
  }
}
const chart = { w: 300, h: 72, top: 8 }
// The scale always holds the highest value seen: a rate above the limit is
// drawn where it is, not clipped to the top (review #14).
const scale = computed(() => Math.max(limit.value * 1.15, ...Object.values(history.value).flat().map((v) => v * 1.05), 1))
function y(v: number): number {
  return chart.h - (Math.min(v, scale.value) / scale.value) * (chart.h - chart.top)
}
function line(ch: ChannelName): string {
  const h = history.value[ch]
  if (!h.length) return ''
  const step = chart.w / (span - 1)
  const x0 = (span - h.length) * step
  return 'M' + h.map((v, i) => `${(x0 + i * step).toFixed(1)},${y(v).toFixed(1)}`).join(' L')
}
function area(ch: ChannelName): string {
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && sed -n 1,61p api/outage_test.go; grep -n \"func Test\" live/live_test.go api/api_test.go | head -40",
 "description": "Check outage and live tests"
}
```

#### Araç sonucu

```
package api_test

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"scc/internal/testdb"
	"scc/internal/testkit"
)

func getStatus(t *testing.T, url string) (int, string) {
	t.Helper()
	res, err := http.Get(url) //nolint:noctx // test helper
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	b, _ := io.ReadAll(res.Body)
	var env struct {
		Error struct{ Code string } `json:"error"`
	}
	_ = json.Unmarshal(b, &env)
	return res.StatusCode, env.Error.Code
}

// R35e, S31: while the api's database is unreachable, requests get 503
// UNAVAILABLE, whether the pool's connections broke under it or new ones are
// refused, never 500; when the database is back the api answers again by
// itself.
func TestDatabaseOutageIsUnavailableNotInternal(t *testing.T) {
	d := testdb.Seeded(t)
	s := testkit.StartFullStack(t, d, testkit.FullOptions{NoWorker: true, Proxied: true})
	url := s.URL + "/api/campaigns"
	for range 3 { // fill the pool with open connections
		if code, _ := getStatus(t, url); code != 200 {
			t.Fatalf("before: %d", code)
		}
	}
	s.APIDB.Cut()
	for i := range 4 {
		if code, ec := getStatus(t, url); code != 503 || ec != "UNAVAILABLE" {
			t.Fatalf("request %d during the outage: %d %s", i, code, ec)
		}
	}
	if code, _ := getStatus(t, s.URL+"/readyz"); code != 503 {
		t.Fatalf("readyz during the outage: %d", code)
	}
	s.APIDB.Restore(t)
	waitOK := false
	for range 50 {
		if code, _ := getStatus(t, url); code == 200 {
			waitOK = true
			break
		}
	}
	if !waitOK {
		t.Fatal("the api did not recover after the outage")
	}
}
live/live_test.go:23:func TestReadAndHub(t *testing.T) {
api/api_test.go:103:func TestGateRefusesForeignAndMalformedRequests(t *testing.T) {
api/api_test.go:154:func TestCreateIsIdempotent(t *testing.T) {
api/api_test.go:177:func TestBriefRules(t *testing.T) {
api/api_test.go:205:func TestPatchNeedsTheCurrentVersion(t *testing.T) {
api/api_test.go:239:func TestConcurrentEditsOneWins(t *testing.T) {
api/api_test.go:278:func TestPutSegmentCountsTheAudience(t *testing.T) {
api/api_test.go:319:func TestStatsAndEvents(t *testing.T) {
api/api_test.go:369:func TestListPagesNewestFirst(t *testing.T) {
api/api_test.go:392:func TestListFiltersByStatus(t *testing.T) {
api/api_test.go:418:func TestMeta(t *testing.T) {
api/api_test.go:432:func TestCTALinkForms(t *testing.T) {
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal/campaign && sed -n 120,240p content.go",
 "description": "Read StartContent and ContentJob"
}
```

#### Araç sonucu

```
	version  int
	token    string
	lease    lease
	audience string
	env      content.Env

	mu       sync.Mutex
	released bool
}

// StartContent does every check that can fail before the stream starts: a
// stale version, a running generation, a missing audience (409s) (R7, R33d).
func (s *Service) StartContent(ctx context.Context, id string, version int) (*ContentJob, error) {
	if !ids.Valid(id) {
		return nil, notFound()
	}
	if s.runner == nil {
		return nil, apperr.New(apperr.LLMUnavailable, "no LLM is configured")
	}
	token := ids.New()
	l, err := acquireLease(ctx, s.db, id, version, token)
	if err != nil {
		return nil, err
	}
	j := &ContentJob{s: s, id: id, version: version, token: token, lease: l}
	if l.segmentVersionID == nil {
		j.Close()
		return nil, apperr.New(apperr.SegmentRequired, "content needs an audience first")
	}
	sv, err := getSegmentVersion(ctx, s.db, *l.segmentVersionID)
	if err == nil {
		j.env, err = s.contentEnv(ctx, s.db, sv.Rule)
	}
	if err != nil {
		j.Close()
		return nil, err
	}
	j.audience = audienceSummary(sv.Rule)
	return j, nil
}

// Run streams the content step to obs and stores a valid result with a CAS
// on the version and the lease (D13). A failure saves nothing (R7d).
func (j *ContentJob) Run(ctx context.Context, obs llm.Observer) (Detail, error) {
	keys := content.SetKeys(j.lease.languages, j.lease.ab)
	step := ContentStep(j.env, j.lease.brief, j.audience, j.lease.channels, keys, obs)
	res, err := j.s.runner.Run(ctx, step, j.s.recorder(j.id))
	if err != nil {
		j.Close()
		return Detail{}, j.s.ran("content", llmError(err))
	}
	_ = j.s.ran("content", nil)
	set, ok := res.Value.(content.Set)
	if !ok {
		j.Close()
		return Detail{}, fmt.Errorf("content step returned %T", res.Value)
	}
	callID := res.CallID
	cv := ContentVersion{ID: ids.New(), Source: "llm", LLMCallID: &callID, Content: set[content.SetTR], Variants: variantsOf(set)}
	var d Detail
	err = pgx.BeginFunc(ctx, j.s.db, func(tx pgx.Tx) error {
		if _, err := editLeased(ctx, tx, j.id, j.version, j.token, []assign{setContentVersion(cv.ID)}); err != nil {
			return err
		}
		warnings := content.WarningsSet(j.lease.brief, j.lease.cta, j.lease.channels, cv.Set())
		if err := insertContentVersion(ctx, tx, j.id, &cv, warnings); err != nil {
			return err
		}
		var err error
		d, err = j.s.detail(ctx, tx, j.id)
		return err
	})
	if err != nil {
		j.Close()
		return Detail{}, err
	}
	j.mu.Lock()
	j.released = true // the CAS released the lease
	j.mu.Unlock()
	return d, nil
}

// Fields are the flat answer fields of the sets the job asks for, in the
// order the draft shows them (D30).
func (j *ContentJob) Fields() []string {
	var out []string
	for _, key := range content.SetKeys(j.lease.languages, j.lease.ab) {
		for _, f := range []string{content.FieldSMS, content.FieldSubject, content.FieldBody} {
			out = append(out, content.FieldName(key, f))
		}
	}
	return out
}

// Close releases the lease if the job still holds it; it is safe to call
// more than once.
func (j *ContentJob) Close() {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.released {
		return
	}
	j.released = true
	j.s.release(context.Background(), j.id, j.token)
}

// PutContent stores texts written or edited by a person (R11) after the same
// checks as LLM output, in the worst case of the current audience.
// ContentInput is the body of PUT /content: the Turkish texts and, for a
// campaign with more languages, the other sets (D30).
type ContentInput struct {
	content.Content
	Variants map[string]content.Content `json:"variants"`
}

// variantsOf is a set without its Turkish texts: what the variants column
// holds.
func variantsOf(s content.Set) map[string]content.Content {
	out := map[string]content.Content{}
	for k, c := range s {
		if k != content.SetTR {
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -n \"readyz\\|Readiness\\|healthz\\|Check{\" worker/*.go mockprovider/*.go mockllm/*.go | grep -v _test",
 "description": "Check worker readiness wiring"
}
```

#### Araç sonucu

```
worker/worker.go:51:	mux.HandleFunc("GET /healthz", httpx.Liveness("worker"))
worker/worker.go:52:	mux.HandleFunc("GET /readyz", httpx.Readiness("worker", httpx.ReadyTimeout, map[string]httpx.Check{"database": d.DB.Ping}, d.Log))
mockprovider/mockprovider.go:4:// Readiness also proves that the scc_mock role can use its own schema, so a
mockprovider/mockprovider.go:154:	mux.HandleFunc("GET /healthz", httpx.Liveness("mock-provider"))
mockprovider/mockprovider.go:155:	mux.HandleFunc("GET /readyz", httpx.Readiness("mock-provider", httpx.ReadyTimeout, map[string]httpx.Check{
mockllm/mockllm.go:98:	mux.HandleFunc("GET /healthz", live)
mockllm/mockllm.go:99:	mux.HandleFunc("GET /readyz", live)
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -n \"^func Run\" -A60 worker/worker.go | head -90",
 "description": "Read worker.Run"
}
```

#### Araç sonucu

```
(Bash completed with no output)
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -rn \"func Run(\" worker/ ; ls worker",
 "description": "Locate worker.Run"
}
```

#### Araç sonucu

```
worker/run.go:16:func Run(ctx context.Context, d Deps) error {
crash_test.go
languages_test.go
metrics_test.go
run.go
worker.go
worker_test.go
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && cat -n worker/run.go | head -120",
 "description": "Read worker run loop"
}
```

#### Araç sonucu

```
     1	package worker
     2	
     3	import (
     4		"context"
     5		"sync"
     6		"time"
     7	
     8		"scc/internal/campaign"
     9		"scc/internal/dispatch"
    10		"scc/internal/idem"
    11	)
    12	
    13	// Run expands, sends, finalizes and sweeps until ctx ends, then drains: the
    14	// dispatcher gives back what waits for a slot and lets the requests in
    15	// flight finish (R35a).
    16	func Run(ctx context.Context, d Deps) error {
    17		results := d.Results
    18		if results == nil {
    19			results = d.DB
    20		}
    21		expandEvery, finalizeEvery, sweepEvery := d.ExpandEvery, d.FinalizeEvery, d.SweepEvery
    22		if expandEvery <= 0 {
    23			expandEvery = 200 * time.Millisecond
    24		}
    25		if finalizeEvery <= 0 {
    26			finalizeEvery = time.Second
    27		}
    28		if sweepEvery <= 0 {
    29			sweepEvery = time.Minute
    30		}
    31		disp := dispatch.New(dispatch.Deps{Log: d.Log, Control: d.DB, Results: results, Provider: d.Provider, Config: d.Dispatch, Metrics: d.Send})
    32		var wg sync.WaitGroup
    33		wg.Add(4)
    34		go func() {
    35			defer wg.Done()
    36			_ = disp.Run(ctx)
    37		}()
    38		go func() {
    39			defer wg.Done()
    40			every(ctx, expandEvery, func() {
    41				done, err := campaign.Expand(ctx, results)
    42				if err != nil && ctx.Err() == nil {
    43					d.Log.Error("expansion failed", "error", err.Error())
    44				}
    45				for _, id := range done {
    46					d.Log.Info("campaign expanded", "campaign_id", id)
    47				}
    48			})
    49		}()
    50		go func() {
    51			defer wg.Done()
    52			every(ctx, finalizeEvery, func() {
    53				// D28: a scheduled campaign whose moment has come starts here,
    54				// also one whose moment passed while nothing ran.
    55				// One plan that fails does not hold back the others; the error
    56				// names each campaign that did not start.
    57				n, err := campaign.StartDue(ctx, d.DB)
    58				if err != nil && ctx.Err() == nil {
    59					d.Log.Error("starting scheduled campaigns failed", "error", err.Error())
    60				}
    61				if n > 0 {
    62					d.Log.Info("scheduled campaigns started", "count", n)
    63				}
    64				done, err := campaign.Finalize(ctx, d.DB)
    65				if err != nil && ctx.Err() == nil {
    66					d.Log.Error("finalize failed", "error", err.Error())
    67				}
    68				for _, id := range done {
    69					d.Log.Info("campaign completed", "campaign_id", id)
    70				}
    71			})
    72		}()
    73		go func() {
    74			defer wg.Done()
    75			every(ctx, sweepEvery, func() {
    76				if _, err := idem.Sweep(ctx, d.DB, 24*time.Hour); err != nil && ctx.Err() == nil {
    77					d.Log.Error("idempotency sweep failed", "error", err.Error())
    78				}
    79			})
    80		}()
    81		wg.Wait()
    82		return nil
    83	}
    84	
    85	func every(ctx context.Context, period time.Duration, f func()) {
    86		t := time.NewTicker(period)
    87		defer t.Stop()
    88		for {
    89			select {
    90			case <-ctx.Done():
    91				return
    92			case <-t.C:
    93				f()
    94			}
    95		}
    96	}
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -n \"func (d \\*Dispatcher) Run\" -A40 dispatch/dispatcher.go | grep -n \"return\" ",
 "description": "Check dispatcher Run early returns"
}
```

#### Araç sonucu

```
(Bash completed with no output)
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -n \") Run(ctx\" -A45 dispatch/*.go | grep -v _test | grep -n \"return\\|func\" | head",
 "description": "Find dispatcher Run returns"
}
```

#### Araç sonucu

```
1:dispatch/dispatcher.go:79:func (x *Dispatcher) Run(ctx context.Context) error {
5:dispatch/dispatcher.go-83-		go func() {
11:dispatch/dispatcher.go-89-	return nil
27:dispatch/dispatcher.go-105-func (x *Dispatcher) channel(ctx context.Context, ch string) {
42:dispatch/dispatcher.go-120-	go func() { c.wg.Wait(); close(done) }()
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal/migrations && grep -n \"idempotency_keys\" -A12 *.sql | head -30",
 "description": "Read idempotency_keys schema"
}
```

#### Araç sonucu

```
00003_campaigns_and_queue.sql:182:CREATE TABLE idempotency_keys (
00003_campaigns_and_queue.sql-183-    scope            text NOT NULL,
00003_campaigns_and_queue.sql-184-    key              text NOT NULL CHECK (key ~ '^[A-Za-z0-9_-]{8,64}$'),
00003_campaigns_and_queue.sql-185-    request_hash     bytea NOT NULL CHECK (octet_length(request_hash) = 32),
00003_campaigns_and_queue.sql-186-    response_status  smallint CHECK (response_status BETWEEN 200 AND 299),
00003_campaigns_and_queue.sql-187-    response_headers jsonb,
00003_campaigns_and_queue.sql-188-    response_body    bytea,
00003_campaigns_and_queue.sql-189-    created_at       timestamptz NOT NULL DEFAULT clock.app_now(),
00003_campaigns_and_queue.sql-190-    PRIMARY KEY (scope, key),
00003_campaigns_and_queue.sql-191-    CHECK ((response_status IS NULL) = (response_body IS NULL))
00003_campaigns_and_queue.sql-192-);
00003_campaigns_and_queue.sql:193:CREATE INDEX idempotency_keys_created_idx ON idempotency_keys (created_at);
00003_campaigns_and_queue.sql-194-
00003_campaigns_and_queue.sql-195-GRANT SELECT, INSERT, UPDATE ON campaigns, messages TO scc_app;
00003_campaigns_and_queue.sql-196--- Versions and LLM records are append-only (D16).
00003_campaigns_and_queue.sql-197-GRANT SELECT, INSERT ON segment_versions, content_versions, llm_calls TO scc_app;
00003_campaigns_and_queue.sql-198-GRANT SELECT, UPDATE ON rate_limits TO scc_app;
00003_campaigns_and_queue.sql:199:GRANT SELECT, INSERT, UPDATE, DELETE ON idempotency_keys TO scc_app;
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -n \"cta_url\\|CHECK\" migrations/00003_campaigns_and_queue.sql | head -30; grep -rn \"func checkCTA\\|cta\" campaign/service.go | head -10",
 "description": "Compare DB checks with validators for cta"
}
```

#### Araç sonucu

```
21:    brief                       text NOT NULL CHECK (char_length(brief) BETWEEN 10 AND 2000),
23:                                CHECK (channels IN ('{sms}'::text[], '{email}'::text[], '{sms,email}'::text[])),
24:    cta_url                     text CHECK (cta_url IS NULL OR (cta_url LIKE 'https://%' AND char_length(cta_url) <= 500)),
26:                                CHECK (status IN ('draft', 'approved', 'sending', 'completed', 'completed_with_failures')),
27:    version                     integer NOT NULL CHECK (version > 0),
36:    approved_digest             text CHECK (approved_digest ~ '^[0-9a-f]{64}$'),
40:    approval_note               text CHECK (char_length(approval_note) <= 500),
48:    CHECK ((status = 'draft') = (approved_at IS NULL)),
49:    CHECK (num_nulls(approved_at, approved_version, approved_segment_version_id, approved_content_version_id,
51:    CHECK ((gen_lease_token IS NULL) = (gen_lease_until IS NULL)),
52:    CHECK ((status IN ('sending', 'completed', 'completed_with_failures')) = (send_started_at IS NOT NULL)),
53:    CHECK ((status IN ('completed', 'completed_with_failures')) = (completed_at IS NOT NULL))
61:    step              text NOT NULL CHECK (step IN ('segment', 'content')),
63:    attempt           smallint NOT NULL CHECK (attempt BETWEEN 1 AND 5),
64:    kind              text NOT NULL CHECK (kind IN ('initial', 'retry', 'repair')),
65:    provider          text NOT NULL CHECK (provider IN ('mock', 'claude')),
72:    latency_ms        integer NOT NULL CHECK (latency_ms >= 0),
73:    first_event_ms    integer CHECK (first_event_ms >= 0),
79:    outcome           text NOT NULL CHECK (outcome IN ('valid', 'invalid', 'uninterpretable', 'refusal', 'max_tokens',
83:    raw_output        text CHECK (octet_length(raw_output) <= 65536),
92:    seq         integer NOT NULL CHECK (seq > 0),
94:    rule        jsonb NOT NULL CHECK (rule ->> 'schema_version' = 'segment.v1' AND rule ->> 'status' = 'ok'
96:    source      text NOT NULL CHECK (source IN ('llm', 'human')),
103:    CHECK ((source = 'llm') = (llm_call_id IS NOT NULL))
109:    seq           integer NOT NULL CHECK (seq > 0),
112:    sms_text      text NOT NULL CHECK (char_length(sms_text) BETWEEN 1 AND 1000),
113:    email_subject text NOT NULL CHECK (char_length(email_subject) BETWEEN 1 AND 500),
114:    email_body    text NOT NULL CHECK (char_length(email_body) BETWEEN 1 AND 5000),
115:    source        text NOT NULL CHECK (source IN ('llm', 'human')),
118:    digest        text NOT NULL CHECK (digest ~ '^[0-9a-f]{64}$'),
campaign/service.go:74:	CTAURL   *string  `json:"cta_url"`
campaign/service.go:95:	cta, err := checkCTA(in.CTAURL)
campaign/service.go:103:	c, err := insert(ctx, tx, ids.New(), brief, channels, cta, languages, in.ABTest)
campaign/service.go:182:// their value, an empty cta_url clears it.
campaign/service.go:186:	CTAURL           *string   `json:"cta_url"`
campaign/service.go:222:		cta, err := checkCTA(in.CTAURL)
campaign/service.go:226:		changes = append(changes, setCTAURL(cta))
campaign/service.go:459:func checkCTA(in *string) (*string, error) {
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -rn \"func insertLLMCall\" -A25 campaign/ | grep -n \"raw\\|Truncate\\|65536\\|64\" ",
 "description": "Check raw_output truncation"
}
```

#### Araç sonucu

```
14:campaign/repo.go-349-	// U+FFFD is three bytes: the raw output is cut again to the limit.
15:campaign/repo.go-350-	a.RawOutput = textx.TruncateBytes(noNUL(a.RawOutput), llm.MaxRawOutput)
21:campaign/repo.go-356-			stop_reason, refusal_category, outcome, error_code, validation_errors, raw_output, first_event_ms)
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && grep -n \"as_of\\|state ===\\|reconnecting\\|Canlı\\|canlı\" components/SendDashboard.vue i18n/tr.ts | head -20",
 "description": "Check dashboard staleness handling"
}
```

#### Araç sonucu

```
components/SendDashboard.vue:167:          {{ state === 'live' ? 'Canlı' : state === 'reconnecting' ? 'Bağlantı koptu, yeniden bağlanıyor…' : 'Bağlanıyor…' }}
components/SendDashboard.vue:481:.conn.reconnecting {
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && grep -n \"unschedule\\|cancelSchedule\\|DELETE\" -A12 stores/campaign.ts | head -50",
 "description": "Read UI cancel-schedule flow"
}
```

#### Araç sonucu

```
309:  async function unschedule(): Promise<void> {
310-    const current = detail.value
311-    if (!current?.schedule) return
312-    const sendAt = current.schedule.send_at
313:    const action = `unschedule:${current.id}:${current.version}:${sendAt}`
314-    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/schedule`, {
315:      method: 'DELETE',
316-      body: { send_at: sendAt },
317-      ifMatch: current.version,
318-      idempotencyKey: actionKey(action),
319-    })
320-    actionKeys.delete(action)
321-    settle(current.id, r.data)
322-  }
323-
324-  // Texts written or edited by a person go through the same checks (R11).
325-  async function putContent(texts: ContentInput): Promise<void> {
326-    const current = detail.value
327-    if (!current) return
--
354:    approve, send, schedule, unschedule,
355-  }
356-})
```

### Araç çağrısı: SubagentHandback

```
{
 "message": "## API ve çalışma zamanı denetimi (yalnızca okuma; make, docker ya da test çalıştırılmadı)\n\nKritik ya da yüksek bulgu yok. 2 orta ve 11 düşük bulgu var. Hiçbiri çalıştırılarak doğrulanmadı; \"Okundu\" kodun okunarak doğrulandığı anlamına gelir.\n\n| # | Önem | Yer | Kusur | Somut senaryo | Güven | Yeni mi? |\n|---|---|---|---|---|---|---|\n| 1 | Orta | `backend/internal/live/live.go:258-266`, `backend/internal/api/campaigns.go:398-414`, `web/src/components/SendDashboard.vue:167` | Akış açıkken veritabanı düşerse hub hatayı yalnızca loglar. Akışa olay gitmez, ping sürer. | `make chaos STEP=db-down`: Postgres 20 sn durur. Dashboard bu sürede \"Canlı\" yazar, son anlık görüntüdeki \"İstek/sn 90\" ekranda kalır, grafik donar. Bu sürede gerçekte gönderim yoktur. | Okundu | Yeni |\n| 2 | Orta | `backend/internal/httpx/httpx.go:61-65`, `backend/internal/api/campaigns.go:311`, `backend/cmd/scc/main.go:102-110`, `backend/internal/campaign/generate.go:25` | Akışsız `POST /segment` kapanışta iptal edilmez; `StreamContext` yalnızca akışları keser. Adım 100 sn sürebilir, kapanış payı 10 sn. | Gerçek Claude ile kitle üretilirken `docker compose restart api` yapılır. 10 sn sonra `Shutdown` hata döner, süreç 1 koduyla çıkar, üretim yarıda ölür. Kira 120 sn dolu kalır; kullanıcı 2 dk boyunca `GENERATION_IN_PROGRESS` alır, ücretli çağrı boşa gider. | Okundu (çalışırken denenmedi) | Yeni. D7 aynı sorunu yalnızca akışlar için kapatmış. |\n| 3 | Düşük | `backend/internal/campaign/llmcalls.go:53-68` | `/llm-calls` sayfalanmaz. Bütün ham çıktılar (her biri en fazla 64 KiB) belleğe alınıp tek yanıtta döner. | Bir kampanyada yüzlerce yeniden üretim olursa (istemci başına dakikada 10) yanıt onlarca MB'a çıkar; api bunu bellekte kurar. | Okundu | Yeni. `llm_calls`'ın yalnızca büyüyen tablo olması D16'da bilinçli. |\n| 4 | Düşük | `backend/internal/api/schedule.go:40,85`, `backend/internal/campaign/schedule.go:79-100`, `web/src/stores/campaign.ts:313` | Planlama ve iptal sürümü artırmaz. Bu yüzden (sürüm, an, gövde) aynı kalır ve kayıtlı yanıtın tekrarı (replay) eskiyi döndürebilir. | Sekme A'da iptal sunucuda başarılı olur ama yanıt kaybolur; anahtar saklı kalır. Sekme B aynı saniyeye yeniden planlar. A \"iptal\"i yeniden dener, aynı anahtar eski 200'ü (`approved`) tekrarlar. A iptal edildi sanar, kampanya o saatte gider. Tersi de olur: plan yapıldı görünür ama yapılmamıştır. | Olası | Yeni |\n| 5 | Düşük | `docs/api.md:20`, DECISIONS D10 ve D13 | Belgeler kayıtlı yanıt tekrarının yalnızca oluşturma, onay ve gönderde olduğunu söylüyor. Kod `POST` ve `DELETE /schedule`'da da tekrarlıyor. | `api.md`'yi okuyan, planlama isteğinin tekrarlanmayacağını sanır. | Okundu | Yeni (doküman) |\n| 6 | Düşük | `backend/internal/api/*`, `backend/internal/db/db.go` | `statement_timeout` ya da istek süre sınırı yok; yalnızca `connect_timeout=5` var. Hub sorgusu da süresiz. | Postgres durmaz ama yanıt vermezse (`docker pause`, kilit beklemesi) istekler nginx'in 1 saatlik `proxy_read_timeout`'una kadar asılı kalır. `readyz` 2 sn'de düşer, istekler düşmez. `compose stop` hızlı hata verdiği için chaos bunu görmez. | Olası | Yeni |\n| 7 | Düşük | `backend/internal/api/campaigns.go:403-411` | `/events` yazımlarında süre sınırı yok (içerik akışında 10 sn var). | nginx'siz bir istemci okumayı bırakırsa goroutine ve abonelik süresiz kalır. Kapanışta takılan bir yazım drain'i 10 sn'ye kadar tutar. nginx arkasında `send_timeout` 60 sn bunu sınırlar. | Olası | Yeni |\n| 8 | Düşük | `backend/internal/api/respond.go:35-37` | İstemcinin bıraktığı istek 503 `UNAVAILABLE` olarak `scc_http_requests_total{code=\"503\"}`'e yazılır. | Kullanıcı kitle üretimi sürerken sayfadan çıkar. Metrik 503 gösterir, nginx 499 loglar; izleyen biri bunu kesinti sanır. | Okundu | Yeni |\n| 9 | Düşük | `backend/internal/campaign/service.go:347-349`, `backend/internal/api/campaigns.go:251` | `limit` 100'ün üstündeyse ya da sayı değilse sessizce 20 olur: 100'e kırpılmaz, 422 de dönmez. | `?limit=150` 20 satır döndürür. | Okundu | Yeni |\n| 10 | Düşük | `backend/internal/campaign/schedule.go:40` ve `97-100` | `Schedule` anı saniyeye kırpar, `Unschedule` gelen anı kırpmaz. | API'yi doğrudan kullanan biri iptali `…:00.500Z` ile gönderirse \"plan değişti\" (`VERSION_CONFLICT`) alır. Arayüz sunucunun döndürdüğü değeri yolladığı için etkilenmez. | Okundu | Yeni |\n| 11 | Düşük | `backend/internal/idem/idem.go:55-76` | Anahtarı alma (INSERT) çakıştıktan sonraki SELECT'ten önce temizlik satırı silerse `ErrNoRows` 500'e döner. | Yalnızca 24 saat sınırında aynı anahtarla gelen tekrarda olur. Çok düşük olasılık. | Olası | Yarış yeni. 24 saat sonra ikinci etki D13'te bedel. |\n| 12 | Düşük | `backend/internal/api/api.go:98` | api'nin `readyz`'i yalnızca veritabanına bakar. | Geçersiz Claude key ile api \"healthy\" görünür, her üretim `LLM_AUTH_FAILED` alır. Sağlayıcı `/api/meta`'da görünür. | Okundu | Yeni, tartışmalı |\n| 13 | Düşük | `backend/internal/api/gate.go:20` | Gövde sınırı 64 KiB. | A/B ve İngilizceyle 4 set × 5.000 karakterlik gövde, emoji ya da Latin dışı harf ağırlıklı içerikte 64 KiB'ı aşabilir. Kurallara uyan içerik `BODY_TOO_LARGE` alır. | Olası (uç durum) | Yeni |\n\n### Orta bulguların ayrıntısı\n\n**1. Veritabanı kesintisinde dashboard \"Canlı\" görünür.**\n- `Hub.once` `Read` hatasında olay üretmeden döner.\n- `events` handler'ı yalnızca değişen anlık görüntüyü ve 15 sn'lik `: ping`'i yollar. Ping bağlantıyı açık tuttuğu için tarayıcı yeniden bağlanmaz.\n- `live.ts` durumu yalnızca bir anlık görüntü gelince \"live\", hata olunca \"reconnecting\" yapar. Kesinti boyunca son değerler (hızlar dahil) \"Canlı\" etiketiyle kalır.\n- R35e bu sürede API'nin 503 dönmesini istiyor; akış bunu bildirmiyor.\n- Öneri: poll hatasında abonelere bir `error` ya da `stale` olayı göndermek, ya da akışı kapatıp istemciyi yeniden bağlanmaya zorlamak (yeni bağlantı 503 alır, arayüz \"Bağlantı koptu…\" der).\n- Alternatif: arayüz `as_of` 2–3 sn'den eskiyse \"Gecikiyor\" göstersin. Ancak anlık görüntü yalnızca değişince geldiği için bunun için sunucunun periyodik bir zaman olayı yollaması gerekir.\n\n**2. Kapanışta süren kitle üretimi.**\n- `srv.Shutdown` istek bağlamlarını iptal etmez. `generateSegment` `r.Context()` kullanır, `StreamContext`'i kullanmaz.\n- 10 sn dolunca `Serve` hata döner ve `runAPI` 1 koduyla çıkar. LLM çağrısı sürerken bağlantı tutulmadığı için `pool.Close` hemen döner ve süreç ölür; kira (`LeaseDuration` 120 sn) kendiliğinden dolana kadar kalır.\n- D7, aynı sorun akışlarda yaşandığı için `StreamContext`'i getirdi; akışsız üretim bunun dışında kaldı.\n- Öneri: `GenerateSegment`'e kapanışta iptal olan bir bağlam vermek (`StreamContext` ya da `httpx`'te ayrı bir \"uzun iş\" bağlamı). İptalde kira `release` ile hemen bırakılır, istemci 503 alır.\n- Alternatif: kalan riski bedel olarak yazmak (mock'ta adım kısa, sorun yalnızca gerçek Claude'da).\n\n### Belgelenmiş bedeller (yeni değil)\n- HTTP/1.1'de tarayıcı başına 6 bağlantı (D7).\n- Docker NAT arkasında bütün tarayıcılar tek istemci sayılır (D19).\n- Idempotency kaydı 24 saat tutulur; düzenlemelerde yanıt tekrarı yok, eski `If-Match` 409 alır (D13).\n- Arada yapılan bir düzenleme üretimin sonucunu attırır (D13).\n- Çöken api'den sonra kira 120 sn'de dolar.\n- Metrik sayaçları yeniden başlatmada sıfırlanır (D25).\n- `llm_calls` yalnızca büyür (D16).\n\n### Bakıldı, sorun bulunmadı\n- **İstek kapısı:** Host, Origin ve `Sec-Fetch-Site`, Content-Type, anahtar biçimi ve gövde sınırı doğru sırada. Panic yakalanıyor, 500 zarfı ayrıntı sızdırmıyor (ayrıntı yalnızca logda).\n- **Hata zarfı ve doğrulama:** Durum süzgeci ve imleç doğrulanıp 422 dönüyor. Geçersiz UUID'ler 404 alıyor.\n- **Idempotency:**\n  - Aynı anahtarla farklı gövde ya da farklı `If-Match` 422 alıyor.\n  - Onay ve gönderde kapsam kampanya kimliğini içeriyor.\n  - Aynı anahtarlı eşzamanlı istekler satır kilidinde bekliyor.\n  - Temizlik commit edilmemiş anahtarı silemiyor.\n- **Sürüm kontrolü:** `Schedule` satırı `FOR UPDATE` ile kilitliyor; iptal ile worker'ın başlatması arasında CAS var.\n- **Bellek ve metrikler:** Hub haritası son abonelikte temizleniyor; sınırlayıcı haritası dakikada bir temizleniyor. Metrik etiketleri sınırlı kümelerden (rota kalıbı, kod).\n- **Akışlar:**\n  - Akışlar ve LLM çağrıları veritabanı bağlantısı tutmuyor.\n  - İçerik akışında yazma süre sınırı ve istemci gidince iptal var.\n  - nginx'te `proxy_buffering off`, 1 saatlik read timeout ve 15 sn ping uyumlu.\n  - Kapanışta akışlar hemen kapanıyor.\n- **Ayarlar ve betikler:**\n  - `stop_grace_period` 15 sn, `ShutdownGrace` 10 sn'den uzun.\n  - Ayar varsayılanları README ve `.env.example` ile tutarlı.\n  - `send-check.sh` bitmemiş kampanyayı \"still <durum>\" diye bildiriyor."
}
```

#### Araç sonucu

```
{"success":true,"message":"Report delivered to your caller."}
```
