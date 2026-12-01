# Ajan 50: general-purpose — Audit README and api.md vs code

Başlangıç 2026-12-01 15:50:57 · model claude-opus-5-5 · ana oturumdaki çağrı `toolu_015auv9Xfh8tgijuTxgX6RXQ`

## Görev · 2026-12-01 15:50:57

Read-only documentation-vs-code audit in ~/Desktop/case_study_claude (Go backend in backend/, Vue web in web/, compose.yaml, Makefile, scripts/). Do NOT edit any file. Do not read any file named .env (only .env.example).

Audit two documents against the code:
1. README.md: every command, port, URL, env var, path, step, number and claim. Check against Makefile, compose.yaml, .env.example, scripts/*.sh, backend/internal/config/config.go, web/. Also flag outdated wording (e.g. a line still calling the project "iskelet"/skeleton, mixed terms "mock LLM"/"mock-llm"/"sahte model", CI job list missing jobs vs .github/workflows/ci.yml).
2. docs/api.md: every route, method, header, status code, error code, request/response field, SSE event, metric name and mock scenario. Check against backend/internal/api/*.go (routes in api.go), backend/internal/apperr, backend/internal/live/live.go, backend/internal/metrics/metrics.go, backend/internal/mockllm/mockllm.go, backend/internal/campaign (Detail JSON), web/src/api/types.ts.

Report in Turkish as a table: dosya:satır | ne yazıyor | kod ne diyor (dosya:satır) | önerilen düzeltme | tür (çelişki / bayat / eksik). Only real, verified mismatches; skip style. Also list endpoints or fields that exist in code but are undocumented. Be precise with line numbers.

## Görev · 2026-12-01 15:50:57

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
  internal/content       içerik: şablon ve değişkenler, tek geçişli render, en kötü durum ve sınırlar, R12 doğruluk uyarıları, abonelik bağlantısı, gönderilecek mesajın render'ı (Message); metin setleri ve dile göre geri dönüş ve sistem satırları (sets.go, D30)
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
  src/styles             görsel sistem: renk belirteçleri (açık ve koyu tema), düğmeler, paneller (D29)
  src/text               karakter sayacı, en kötü durum uzunluğu ve SMS bilgisi (backend'deki textx ve content ile aynı kurallar); kampanya başlığı (title.ts)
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
 "command": "wc -l README.md docs/api.md Makefile compose.yaml .env.example backend/internal/config/config.go backend/internal/api/*.go backend/internal/live/live.go backend/internal/metrics/metrics.go backend/internal/mockllm/mockllm.go web/src/api/types.ts .github/workflows/ci.yml; ls scripts backend/internal/apperr"
}
```

#### Araç sonucu

```
     212 README.md
     469 docs/api.md
     136 Makefile
     176 compose.yaml
      73 .env.example
     137 backend/internal/config/config.go
     176 backend/internal/api/api.go
     447 backend/internal/api/api_test.go
     532 backend/internal/api/approve_test.go
     450 backend/internal/api/campaigns.go
     255 backend/internal/api/content.go
     616 backend/internal/api/content_test.go
     161 backend/internal/api/gate.go
     284 backend/internal/api/languages_test.go
      58 backend/internal/api/llm_calls_test.go
     107 backend/internal/api/llm_errors_test.go
     122 backend/internal/api/logs_test.go
      99 backend/internal/api/metrics_test.go
      61 backend/internal/api/outage_test.go
     161 backend/internal/api/ratelimit.go
      67 backend/internal/api/ratelimit_internal_test.go
      71 backend/internal/api/ratelimit_test.go
     120 backend/internal/api/respond.go
     144 backend/internal/api/scenarios_test.go
      92 backend/internal/api/schedule.go
     488 backend/internal/api/schedule_test.go
     580 backend/internal/api/segment_test.go
     309 backend/internal/live/live.go
     315 backend/internal/metrics/metrics.go
     618 backend/internal/mockllm/mockllm.go
     299 web/src/api/types.ts
     134 .github/workflows/ci.yml
    7969 total
backend/internal/apperr:
apperr.go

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
```

### Araç çağrısı: Bash

```
{
 "command": "cat -n README.md"
}
```

#### Araç sonucu

````
     1	# Smart Campaign Composer
     2	
     3	[![ci](https://github.com/<git-kullanici>/smart-campaign-composer/actions/workflows/ci.yml/badge.svg)](https://github.com/<git-kullanici>/smart-campaign-composer/actions/workflows/ci.yml)
     4	
     5	Pazarlamacının doğal dille yazdığı kampanya isteğini Claude ile hedef kitleye ve SMS/e-posta içeriğine çeviren, onaya sunan ve gönderimi canlı izleten sistem. Bu README şu an iskelet aşamasındadır; tam hâli son fazda yazılacak (R46).
     6	
     7	## Ön koşullar
     8	
     9	- Docker Engine 25+ ve Docker Compose v2.24+
    10	- GNU Make 3.81+
    11	- Host'ta Go veya Node gerekmez; derleme ve testler container içinde koşar.
    12	
    13	## Çalıştırma
    14	
    15	```bash
    16	docker compose up
    17	```
    18	
    19	`.env` dosyası gerekmez. `ANTHROPIC_API_KEY` tanımlı değilse mock LLM kullanılır. Ayarlanabilen değişkenler `.env.example` dosyasındadır.
    20	
    21	Arka planda başlatıp servislerin hazır olmasını beklemek için:
    22	
    23	```bash
    24	make up
    25	```
    26	
    27	Arayüz: <http://127.0.0.1:8088> (port `WEB_PORT` ile değiştirilebilir). Veritabanı host'a açılmaz.
    28	
    29	## LLM ve mock
    30	
    31	- `ANTHROPIC_API_KEY` yoksa mock-llm kullanılır; arayüzdeki rozet etkin sağlayıcıyı gösterir. Mock'a sessiz geçiş yoktur: `LLM_PROVIDER=claude` key olmadan açılmaz.
    32	- Ayarlar: `LLM_MODEL` (varsayılan `claude-opus-5-5`), `LLM_EFFORT` (`low`), `LLM_REFUSAL_FALLBACK` (varsayılan `off`: model isteği reddederse adım `LLM_REFUSED` ile biter; `on`: reddedilen istek sunucu tarafında yedek modelle yanıtlanır). Fallback bir beta alanıdır ve gerçek API'yle hiç denenmedi; key'iniz varsa ancak `make smoke-live` ile denedikten sonra açın.
    33	- **Key ile deneme:** Key'i `.env`'e yazın, `make up`, ardından `make smoke-live`. Örnek brief'in kitle ve içerik adımları gerçek Claude API'siyle koşar. Her çağrının modeli, sonucu, süresi ve token'ları yazılır; kimseye mesaj gönderilmez ve key çıktıda görünmez.
    34	- **Üretim sınırı:** Aynı istemci kitle ve içerik üretimini ortalama dakikada 10, art arda en fazla 10 kez başlatabilir (`LLM_RATE_PER_MINUTE`, 0: sınır yok). Fazlası 429 alır ve arayüz kaç saniye beklemek gerektiğini söyler; modele ulaşmayan istek hak harcamaz.
    35	- **Mock senaryoları:** Brief'in sonuna `[mock:<senaryo>]` eklenir (varsayılanı `MOCK_LLM_SCENARIO` belirler); senaryo o kampanyanın her üretiminde tekrarlanır. Tam liste: [docs/api.md](docs/api.md).
    36	  - **Kitle:** `[mock:invalid_json_once]` onarımı, `[mock:rate_limited_once]` `retry-after`'a uyan retry'ı, `[mock:sql_injection]` şehir değerine SQL koyan bir çıktının reddedilmesini, `[mock:uninterpretable]` "yorumlanamadı" yanıtını gösterir.
    37	  - **İçerikte doğruluk uyarıları (R12):**
    38	    - `[mock:wrong_discount]`: içerik brief'te olmayan bir indirim oranı (%50) yazar. İçerik bölümünde "brief'te olmayan bir oran var: %50" uyarıları görünür; brief'te bir oran varsa (örneğin %30), o oranın metinde olmadığı uyarısı da gelir.
    39	    - `[mock:invented_link]`: gövdeye brief'te olmayan bir bağlantı koyar; "brief'te olmayan bir bağlantı var" uyarısı görünür.
    40	  - **İçerik akışı:**
    41	    - `[mock:sms_too_long_once]`: sınırı aşan ilk taslak atılır ve onarılır.
    42	    - `[mock:stream_error_once]`: akış ortasında hata gelir; taslak atılır ve yeniden denenir.
    43	    - `[mock:cut]`: akış kopar; denemeler bitince hata ve "Tekrar dene" görünür.
    44	    - `[mock:slow_thinking]`: ilk metin gelmeden geçen süre sayılır; yaklaşık 100 sn sonra zaman aşımı gelir.
    45	
    46	    Akış senaryoları kitle adımını etkilemez.
    47	- **Doğruluk uyarıları:**
    48	  - Uyarılar kaydı engellemez; onaydan önce kabul edilir.
    49	  - Yüzde yazımları aynı değer sayılır: `%30`, `% 30`, `30%`, `30 %` ve `yüzde 30`. Brief'te %30 varken içerikteki "yüzde 30" uyarı vermez, "%50" verir.
    50	  - Yazıyla yazılmış sayılar ("yüzde otuz") tanınmaz; böyle bir oran uyarısız geçer.
    51	- **İçerik ayarları:**
    52	  - `SMS_FOOTER` (boş): SMS'e kendi satırında eklenir ve 160 karaktere sayılır.
    53	  - `PUBLIC_BASE_URL` (`http://127.0.0.1:8088`): e-postadaki abonelikten çıkma bağlantısının adresi. Bağlantı `/abonelik-iptal/<token>` demo sayfasına gider; sayfa şimdilik yalnızca bilgi verir.
    54	  - `UNSUBSCRIBE_HMAC_KEY`: bağlantı token'ının anahtarı. Demo değeri vardır; gerçek kullanımda değiştirin.
    55	  - `MOCK_LLM_CHUNK_DELAY_MS` (`80`): mock akışında parçalar arasındaki gecikme.
    56	- **Mock'un sınırları:** Bir model değildir; birkaç Türkçe kalıp tanır (şehir, "son N gün/hafta/ay", sepet, alışveriş yapan ya da yapmayan, dil, kanal). Yaş, cinsiyet gibi ifade edilemeyen ölçütleri uyarı olarak listeler; hiçbir ölçüt bulamadığı brief'te kural uydurmaz.
    57	
    58	## Gönderim ve hız sınırı
    59	
    60	Kampanya sayfasında akış şu sırayla ilerler: kitle, içerik, onay, gönder, canlı dashboard.
    61	
    62	- **Onay:** Varsa her uyarı tek tek işaretlenir ve kısa bir gerekçe yazılır. Onay, kitleyi, içeriği, kanalları ve SMS altbilgisini kilitler; sonraki bir düzenleme onayı kaldırır.
    63	- **Gönder:** Kanal bazında kişi sayılarıyla bir kez daha sorulur. İstek hemen döner, mesajları worker ardından kuyruğa alır; dashboard o kısa anda "Mesajlar kuyruğa alınıyor…" der. Gönderim başlayınca kampanya düzenlenemez.
    64	- **Dashboard:** Her kanalda kuyrukta, işleniyor, tekrar denenecek, gönderildi, başarısız ve atlandı sayılarını, ilerlemeyi ve iki hızı gösterir:
    65	  - **İstek/sn:** sağlayıcıya giden her istek, tekrar denemeler dahil. Hız sınırının saydığı budur; sınır kanal başına saniyede 90'dır (`SEND_RATE_PER_SECOND`).
    66	  - **Gönderildi/sn:** sağlayıcının kabul ettiği mesajlar. Mock sağlayıcı bilerek hata ürettiği için (%5 5xx, %3 429, %1 kabulden sonra zaman aşımı) yaklaşık 82 görünür.
    67	
    68	### Demo: hız sınırını görmek
    69	
    70	Örnek brief yaklaşık 400 mesaj üretir ve birkaç saniyede biter. Hız sınırını görmek için binlerce kişiyi seçen bu brief'i kullanın:
    71	
    72	> Türkçe konuşan ve son 6 ayda alışveriş yapan kullanıcılara SMS ve e-posta ile %10 indirim duyurusu gönder.
    73	
    74	Mock LLM bunu "dil Türkçe ve son 180 günde en az bir alışveriş" kuralına çevirir: 2.405 kişi, SMS 1.607 ve e-posta 1.788 mesaj. Kitleyi çıkarın, içeriği üretin, onaylayın ve gönderin. Gönderim yaklaşık 35 sn sürer. İlk 20–22 sn'de dashboard her kanalda saniyede yaklaşık 90 istek ve 80'in üstünde gönderildi gösterir; kalan süre, son tekrar denemelerin bekleme süresidir.
    75	
    76	### Gönderim bitince iki kontrol
    77	
    78	```bash
    79	make send-check CAMPAIGN=<kampanya-id>
    80	```
    81	
    82	Kampanya kimliği sayfanın adresindedir (`/kampanyalar/<kampanya-id>`). Komut kanal başına şunları yazar:
    83	- **Kayıp ya da çift yok:** dashboard'daki "gönderildi" sayısı, mock sağlayıcının kabul ettiği mesaj sayısına eşit. Hiçbir adres ve hiçbir idempotency anahtarı iki kez kabul edilmemiş.
    84	- **"Çok hızlı" 429 yok:** sağlayıcının kendi hız sınırından gelen 429 sayısı 0. Sağlayıcının bilerek ürettiği rastgele 429'lar ayrı sütunda gösterilir; bunlar beklenir ve her biri bekleme süresinden sonra yeniden denenir.
    85	- **Diğer kontroller:** sağlayıcıya gelen her isteğin worker'da bir deneme kaydı var; herhangi bir 1 saniyede 100'den fazla istek yok.
    86	
    87	Bir kontrol tutmazsa komut 1 ile çıkar. `make api-smoke` aynı kontrolleri örnek brief, demo brief ve bütün seed'e yapılan gönderim (R14a ölçümü) için kendiliğinden yapar.
    88	
    89	**Mock sağlayıcının ayarları** (`.env.example`):
    90	- `MOCK_PROVIDER_5XX_PERCENT`, `MOCK_PROVIDER_429_PERCENT`, `MOCK_PROVIDER_TIMEOUT_PERCENT`: bilerek üretilen hata oranları (5, 3, 1).
    91	- `MOCK_PROVIDER_LATENCY_MS`: gecikme aralığı (`50-500`).
    92	- `MOCK_PROVIDER_RATE_LIMIT`: kendi sınırı (100/sn).
    93	- `MOCK_PROVIDER_SEED`: hataların tohumu; aynı tohumla aynı istek aynı hatayı alır.
    94	
    95	### Dayanıklılık: `make chaos`
    96	
    97	Çalışan yığını bilerek bozar ve her adımın sonunda send-check'i koşar:
    98	- **rate:** hatalar kapalı, iki worker ve aynı anda iki kampanya; kanal başına hiçbir 1 saniyede 100'den fazla istek yok, 2.000'i aşan kanalda ortalama 80/sn'nin üstünde.
    99	- **kill-worker:** gönderimin yaklaşık %30'unda worker `kill -9` ile öldürülür, 5 sn sonra yeniden başlar. Uçuştaki mesajlar kira dolunca (30 sn) yeniden alınır; kayıp ve çift yok.
   100	- **provider-down:** mock sağlayıcı 30 sn durur; mesajlar tekrar denenerek tamamlanır. Bu adımda enjekte hatalar kapalıdır, tek arıza kesintidir: 6. deneme ilkinden en az 49,6 sn sonra geldiği için 30 sn'lik kesinti tek başına bir mesajı tüketemez (D26).
   101	- **db-down:** Postgres 20 sn durur; bu sürede API 503 döner, sonra kendiliğinden toparlanır.
   102	- **all-fail:** sağlayıcı her isteği reddeder; her mesaj 6. denemede `failed`, kampanya `completed_with_failures` olur, sonsuz tekrar yok.
   103	
   104	Kesinti ve çökme adımlarında sağlayıcıya giden istek sayısı, worker'ın kaydettiği denemelerle birebir tutmayabilir. Bu fark çıktıda nedeniyle birlikte yazılır; kayıp ve çift kontrolleri yine kesindir.
   105	
   106	## Zamanlanmış gönderim
   107	
   108	Onaylanmış bir kampanya hemen gönderilmek yerine ileri bir tarih ve saate planlanabilir (D28):
   109	- Saatler İstanbul saatiyle seçilir ve gösterilir. Geçmiş bir saat ya da bir dakikadan yakın an seçilemez; en fazla 30 gün ileriye planlanır.
   110	- Planlarken o anki tahmini kitle görünür. Kitle gönderim başladığı anda o anki verilerle yeniden belirlenir: örnek brief'teki "son 30 günde satın alma yok" kuralında, arada alışveriş yapan kişiye hatırlatma gitmez.
   111	- Planlanmış kampanya düzenlenemez; önce plan iptal edilir. Saat gelene kadar "Planı iptal et" ile iptal edilir.
   112	- Plan veritabanında durur. Sistem kapalıyken saat geçerse worker açılınca gönderimi başlatır; dashboard planlanan saati, başlama saatini ve gecikmeyi gösterir.
   113	- İki worker olsa da gönderim bir kez başlar; iptal ile başlama aynı ana denk gelirse yalnızca biri olur. Hız sınırı, çift gönderim yasağı ve gönderim anındaki izin kontrolü aynen geçerlidir.
   114	
   115	**Nasıl denenir:**
   116	1. `make up`, ardından `http://127.0.0.1:8088`'de örnek brief'le bir kampanya oluşturun, kitleyi ve içeriği üretip onaylayın.
   117	2. Onay kartında "İleri bir zamana planla"ya basın, 2–3 dakika sonrasını seçip "Planla"ya basın. Liste ve kampanya sayfası "Planlandı" ve saati gösterir; brief ve içerik düzenlenemez.
   118	3. Saat gelince sayfa kendiliğinden gönderime geçer ve dashboard planlanan ile başlama saatini gösterir.
   119	4. Gecikmeyi görmek için: planlayın, saat gelmeden `docker compose stop worker` ile worker'ı durdurun, saat geçtikten bir süre sonra `docker compose start worker`. Gönderim başlar ve dashboard gecikmeyi dakika olarak yazar.
   120	5. İptal için saat gelmeden "Planı iptal et"e basın; kampanya yeniden onaylı olur.
   121	
   122	## Kullanıcının diline göre içerik
   123	
   124	Bir kampanya Türkçenin yanında İngilizce de yazılabilir (D30). Seed'deki kullanıcıların yaklaşık %10'unun dili İngilizce; örnek brief'in kitlesinde 291 kişiden 29'u.
   125	- Brief kartında ya da yeni kampanya formunda "İngilizce konuşanlara İngilizce metin gönder" açılır.
   126	- Model iki metni tek seferde yazar; içerik adımında "Türkçe" ve "İngilizce" sekmeleri görünür. Her metin aynı sınırlardan ve doğruluk kontrollerinden ayrı geçer (tarih ve son gün kontrolleri yalnızca Türkçede).
   127	- Dili İngilizce olan alıcıya İngilizce metin gider; adı yoksa "Valued customer" yazılır, e-postanın abonelikten çıkma satırı da İngilizcedir. Diğer herkes Türkçesini alır.
   128	- İngilizce açık ama İngilizce metin yoksa onay beklenir ("İngilizce metin eksik").
   129	
   130	**A/B varyantları:** "A/B testi: her dilde iki metin" açılırsa model her dilde aynı teklifi iki farklı biçimde yazar (Türkçe A ve B, İngilizce A ve B). Her dilin alıcıları kişiye göre sabit biçimde ikiye bölünür: aynı kişi SMS'te ve e-postada aynı metni alır. Dashboard "Metin setleri" kartında her kolu ayrı sayar. Kazanan seçilmez: sahte sağlayıcı açılma ya da tıklama verisi üretmiyor. Küçük kitlede kollar tam yarı yarıya olmayabilir; pay kartta görünür.
   131	
   132	**Nasıl denenir:** örnek brief'le kampanya oluşturun, İngilizce seçeneğini (ve isterseniz A/B testini) açın, kitleyi ve içeriği üretin. İçerik adımında "İngilizce" sekmesine geçin. Önizle'de dili İngilizce olan bir alıcı seçin: "Bu alıcı İngilizce metni alır" yazar. Gönderimden sonra `make psql` ile `SELECT variant, count(*) FROM messages WHERE campaign_id = '<id>' GROUP BY 1;` İngilizce mesajları sayar.
   133	
   134	## Tarayıcı testi ve ekran görüntüleri
   135	
   136	`make e2e`, çalışan yığında örnek brief'i bir kullanıcı gibi baştan sona götürür (Playwright, Chromium):
   137	1. Yeni kampanya sayfasında brief yazılır.
   138	2. Kitle çıkarılır: SMS 192, e-posta 215.
   139	3. İçerik ekrana akarak gelir (en az 5 ara güncelleme).
   140	4. Onaylanır ve gönderilir.
   141	5. Gönderim sürerken api yeniden başlatılır; dashboard kendiliğinden yeniden bağlanır ve sayılar tutarlı kalır (R20d).
   142	6. Dashboard `Tamamlandı` gösterir.
   143	
   144	Sonra aynı kampanyaya send-check koşar. Yığın sahte modelle çalışmıyorsa (API key varsa) komut baştan durur. Bekleme sınırları geniştir (yavaş CI'da rastgele kırmızı olmasın); ölçülen süreler çıktıya yazılır. Önce `make up` gerekir. CI'da ayrı iştir; başarısız koşunun izi (trace) artifact olarak saklanır.
   145	
   146	`make screenshots` aynı akışı koşar ve ekran görüntülerini `docs/img/`'e yazar: masaüstü (1280 px) ve telefon genişliği (390 px).
   147	
   148	Sayfa düzeni (D29): üstte adım çubuğu (Brief → Kitle → İçerik → Onay → Gönderim), solda üzerinde çalışılan adım, sağda gidecek kişi sayıları ve onayı bekleten engeller. İçerik yazılırken yanında SMS balonu ve e-posta kartı olarak görünür. Gönderim başlayınca dashboard sayfanın başına geçer: kanal başına sayılar ve hız sınırıyla yan yana saniyelik istek grafiği. Arayüz sistemin açık ya da koyu temasını izler.
   149	
   150	> **Ekran görüntüleri sahte modelle alınmıştır.** Kitle kuralı ve metinler mock-llm'in ürettiğidir; gerçek Claude'un çıktısı farklı olabilir (bkz. Bilinen sınırlamalar).
   151	
   152	| Kitle | İçerik |
   153	|---|---|
   154	| ![Kitle: kural ve kanal başına erişim](docs/img/02-kitle.png) | ![İçerik: akarak gelen ve doğrulanan metin](docs/img/03-icerik.png) |
   155	
   156	| Onay | Gönderim |
   157	|---|---|
   158	| ![Onay](docs/img/04-onay.png) | ![Dashboard: tamamlanan gönderim](docs/img/05-gonderim.png) |
   159	
   160	Telefon genişliğinde: [kampanya sayfası](docs/img/06-telefon-kampanya.png), [kampanya listesi](docs/img/07-telefon-liste.png). Yeni kampanya sayfası: [docs/img/01-yeni-kampanya.png](docs/img/01-yeni-kampanya.png).
   161	
   162	## Bilinen sınırlamalar
   163	
   164	- **Gerçek Claude modeliyle denenmedi:** Geliştirme ortamında API key yoktu; bütün LLM akışı mock-llm'e karşı çalıştı.
   165	  - **Doğrulananlar:**
   166	    - Giden istekler Messages API'nin dokümante biçimine uyuyor: golden request testleri ve mock-llm'in gerçek API'den taklit ettiği 400 kuralları (sampling parametresi, prefill, zorunlu `tool_choice`, desteklenmeyen şema anahtarları).
   167	    - Akış olay dizisi (`message_start` … `message_stop`), akış ortasında gelen hata, `max_tokens` ve `refusal` ele alınıyor.
   168	    - Retry, onarım ve zaman aşımları bütün hata sınıflarında çalışıyor.
   169	    - Modelin çıktısı ne olursa olsun şema ve içerik doğrulayıcılarından geçiyor.
   170	  - **Doğrulanamayanlar:**
   171	    - gerçek modelin bu prompt'larla ürettiği kuralların ve metinlerin kalitesi;
   172	    - gecikme ve token sayıları;
   173	    - sunucu tarafı refusal fallback'inin beta alanını API'nin kabul edip etmediği. Bu yüzden fallback varsayılan olarak kapalı.
   174	  - **Key'i olan nasıl dener:** Key'i `.env`'e yazın, `make up`, sonra `make smoke-live`. Komut kitle ve içerik adımlarını gerçek API'yle koşar ve her çağrıyı raporlar. Fallback'i denemek için `LLM_REFUSAL_FALLBACK=on` ile `make up` ve yeniden `make smoke-live`. API alanı reddederse `LLM_REQUEST_REJECTED` görünür; o zaman ayarı `off`'a geri alın.
   175	- **Test ortamında sağlayıcı veritabanımızı paylaşır:** Mock sağlayıcı anahtar deposunu ve istek kaydını bizimle aynı Postgres'te (ayrı şemada) tutar. `make chaos`'un db-down adımında veritabanı durunca sağlayıcı da isteklerini kaydedemez; bu yüzden o adımda istek sayısı karşılaştırılmaz. Gerçek bir SMS/e-posta sağlayıcısı bizim veritabanımızdan bağımsızdır.
   176	
   177	## Komutlar
   178	
   179	```bash
   180	make help
   181	```
   182	
   183	| Komut | İş |
   184	|---|---|
   185	| `make up` / `make down` | Yığını başlatır / durdurur |
   186	| `make reset` | Yığını durdurur ve veritabanını siler |
   187	| `make logs` | Logları izler (`make logs SERVICE=api`) |
   188	| `make test` | Bütün testleri container içinde, internetsiz koşar |
   189	| `make lint` | Go, TypeScript/Vue ve GitHub Actions linter'ları |
   190	| `make api-smoke` | Örnek ve demo brief'i çalışan yığında, nginx üzerinden API'ye koşar; onay, gönder ve iki kontrol dahil. Sonda bütün seed'e gönderin 500 ms içinde döndüğünü ölçer (R14a) |
   191	| `make send-check CAMPAIGN=<id>` | Biten bir gönderimi mock sağlayıcının kayıtlarıyla karşılaştırır; kanal başına 1 sn'lik tepe değeri hem gönderdiğimiz anda hem sağlayıcıya varışta gösterir |
   192	| `make metrics` | Çalışan api ve worker'ın metriklerini basar (gönderim, kuyruk, LLM) |
   193	| `make chaos` | Yığını bilerek bozar (worker'ı öldürme, sağlayıcı ve veritabanı kesintisi, %100 hata, hız ölçümü) ve kayıp ya da çift mesaj olmadığını kontrol eder |
   194	| `make provider-faults P5XX=40` | mock sağlayıcının hata oranlarını değiştirir; değersiz çağrı varsayılanlara döner |
   195	| `make scale-check` | 100.000 kullanıcıyla sayım ve kuyruğa alma süresini ayrı bir yığında ölçer. Son ölçüm (2026-12-01, yerel arm64): bütün tabanın sayımı 0,96 sn (sınır 2 sn); gönder 0,22 sn'de döndü, 139.454 mesaj gönderden 0,36 sn sonra kuyruktaydı (sınır 30 sn) (R37b) |
   196	| `make image-scan` | İmajları bilinen zafiyetlere karşı tarar (Trivy); düzeltmesi olan kritik bulguda başarısız olur |
   197	| `make e2e` | Tarayıcı testi: örnek brief'i çalışan yığında yeni kampanya sayfasından biten gönderime kadar götürür, sonra send-check |
   198	| `make screenshots` | Aynı akıştan README ekran görüntülerini `docs/img/`'e yazar (sahte modelle) |
   199	| `make verify` | Faz sonu doğrulaması: lint, test, yığının sağlığı, API smoke testi ve tarayıcı testi; ilk hatada durur |
   200	| `make secrets-scan` | gitleaks ile git geçmişi ve commit'lenebilecek dosyalar |
   201	
   202	## Geliştirme
   203	
   204	Klonladıktan sonra bir kez:
   205	
   206	```bash
   207	make hooks
   208	```
   209	
   210	Bu komut git pre-commit hook'unu kurar: her commit'te staged dosyalar ve `ai-sessions/` gitleaks ile taranır (Docker'da). CI her push ve PR'da `make lint`, `make test`, compose smoke testi, `make chaos`, `make image-scan` ve `make secrets-scan` koşar.
   211	
   212	Mimari ve kararlar: [docs/architecture.md](docs/architecture.md), [DECISIONS.md](DECISIONS.md).
````

### Araç çağrısı: Bash

```
{
 "command": "cat -n Makefile; cat -n .env.example; cat -n compose.yaml"
}
```

#### Araç sonucu

```
     1	# Smart Campaign Composer - developer commands.
     2	# Needs only Docker (Compose v2.24+) and GNU Make 3.81+; no Go or Node on the host.
     3	# Keep this file compatible with GNU Make 3.81 (macOS default): no .ONESHELL,
     4	# no $(file ...), no != assignments. Recipes are POSIX sh.
     5	
     6	SHELL := /bin/sh
     7	.DEFAULT_GOAL := help
     8	.NOTPARALLEL:
     9	
    10	COMPOSE      := docker compose -f compose.yaml
    11	TEST_PROJECT ?= scc-test
    12	TEST_COMPOSE := docker compose -f compose.test.yaml -p $(TEST_PROJECT)
    13	LONG_RUNNING := postgres mock-llm mock-provider api worker web
    14	SERVICE      ?=
    15	
    16	# Must match the ARG defaults in backend/Dockerfile and web/Dockerfile (a policy test checks this).
    17	GO_IMAGE   := golang:1.27.4-trixie@sha256:430985542100b871e108ccc00e8dcc5eef08ca14ee5825e98ebf563d8ffec4ee
    18	NODE_IMAGE := node:26.13.1-alpine3.24@sha256:6bd9ab43c0ec0190ca7b2d193906cb8b7edf6e7f4afa43ddeccd6452710bffb5
    19	ACTIONLINT_IMAGE := rhysd/actionlint:1.7.12@sha256:b1934ee5f1c509618f2508e6eb47ee0d3520686341fec936f3b79331f9315667
    20	
    21	.PHONY: help up down reset logs ps test lint actionlint smoke api-smoke e2e screenshots send-check metrics chaos provider-faults scale-check smoke-live image-scan verify docs-check scrub-check secrets-scan hooks go-tidy web-lock psql
    22	
    23	help: ## Show this help
    24		@awk 'BEGIN {FS = ":.*## "; printf "Usage: make <target>\n\nTargets:\n"} /^[a-zA-Z0-9_.-]+:[^=]*## / {printf "  %-12s %s\n", $$1, $$2}' Makefile
    25	
    26	up: ## Build and start the stack in the background; wait until healthy
    27		$(COMPOSE) up -d --build --wait --wait-timeout 300 $(LONG_RUNNING)
    28		@port=$$($(COMPOSE) port web 8080 2>/dev/null | sed 's/.*://'); echo "Web UI: http://127.0.0.1:$${port:-8088}"
    29	
    30	down: ## Stop the stack (keeps the database volume)
    31		$(COMPOSE) down --remove-orphans
    32	
    33	reset: ## Stop the stack and delete the database volume (re-seeds on next up)
    34		$(COMPOSE) down -v --remove-orphans
    35	
    36	logs: ## Follow logs (all services, or SERVICE=api)
    37		$(COMPOSE) logs -f --tail=200 $(SERVICE)
    38	
    39	ps: ## Show service status
    40		$(COMPOSE) ps -a
    41	
    42	test: ## Run backend and frontend tests in an isolated, offline compose project
    43		@$(TEST_COMPOSE) down -v --remove-orphans >/dev/null 2>&1 || true
    44		$(TEST_COMPOSE) build backend-test web-test
    45		@rc=0; \
    46		trap '$(TEST_COMPOSE) down -v --remove-orphans >/dev/null 2>&1' EXIT INT TERM; \
    47		$(TEST_COMPOSE) run --rm backend-test || rc=1; \
    48		$(TEST_COMPOSE) run --rm web-test || rc=1; \
    49		exit $$rc
    50	
    51	lint: ## Run the Go, TypeScript/Vue and GitHub Actions linters in containers
    52		$(TEST_COMPOSE) build backend-lint web-lint
    53		@rc=0; \
    54		trap '$(TEST_COMPOSE) down --remove-orphans >/dev/null 2>&1' EXIT INT TERM; \
    55		$(TEST_COMPOSE) run --rm backend-lint || rc=1; \
    56		$(TEST_COMPOSE) run --rm web-lint || rc=1; \
    57		$(MAKE) --no-print-directory actionlint || rc=1; \
    58		exit $$rc
    59	
    60	actionlint: ## Lint the GitHub Actions workflows (also part of make lint)
    61		docker run --rm --network none -v "$(CURDIR):/repo:ro" -w /repo $(ACTIONLINT_IMAGE) -color
    62	
    63	smoke: ## Check the running stack from the host (needs curl)
    64		@sh scripts/smoke.sh
    65	
    66	api-smoke: ## Run the sample brief through the running stack via nginx (needs curl)
    67		@sh scripts/api-smoke.sh
    68	
    69	e2e: ## Browser test (Playwright) in the running stack: the sample brief from the new campaign page to a completed send, then the send-check
    70		@sh scripts/e2e.sh
    71	
    72	screenshots: ## README screenshots into docs/img/ (desktop and phone width) from the same browser flow, with the mock LLM
    73		@SCREENSHOTS=1 sh scripts/e2e.sh
    74	
    75	send-check: ## Compare a finished send with the mock provider's records (CAMPAIGN=<id>; CRASH=1 after a crash, OUTAGE=1 after an outage)
    76		@sh scripts/send-check.sh "$$CAMPAIGN"
    77	
    78	metrics: ## Print the scc_* metrics of the running api and worker (inside the network)
    79		@for s in api worker; do \
    80			echo "# $$s"; \
    81			out=$$($(COMPOSE) exec -T $$s /usr/local/bin/probe -body http://127.0.0.1:8080/metrics) || exit 1; \
    82			printf '%s\n' "$$out" | grep '^scc_' || echo "(no scc_ samples yet)"; \
    83		done
    84	
    85	chaos: ## Break the running stack on purpose (worker kill, outages, 100% faults, rate); STEP=<steps>
    86		@sh scripts/chaos.sh $(STEP)
    87	
    88	image-scan: ## Scan the stack's images for known vulnerabilities (Trivy; needs network); fails on a fixable CRITICAL
    89		@sh scripts/image-scan.sh
    90	
    91	smoke-live: ## With an Anthropic API key: the sample brief's audience and content through the real API (no send)
    92		@sh scripts/smoke-live.sh
    93	
    94	scale-check: ## R37b: count and queuing times with 100,000 users in a separate compose project
    95		@sh scripts/scale-check.sh
    96	
    97	provider-faults: ## Recreate the mock provider with fault percentages (P5XX, P429, PTIMEOUT; default 5 3 1)
    98		MOCK_PROVIDER_5XX_PERCENT=$(or $(P5XX),5) MOCK_PROVIDER_429_PERCENT=$(or $(P429),3) \
    99			MOCK_PROVIDER_TIMEOUT_PERCENT=$(or $(PTIMEOUT),1) $(COMPOSE) up -d --wait mock-provider
   100	
   101	verify: ## Phase check: lint, test, stack health and the API smoke test; stops at the first failure
   102		@sh scripts/verify.sh
   103	
   104	docs-check: ## Check that every make target mentioned in the docs exists
   105		@rc=0; \
   106		trap '$(TEST_COMPOSE) down --remove-orphans >/dev/null 2>&1' EXIT INT TERM; \
   107		$(TEST_COMPOSE) run --rm --build tools /usr/local/bin/docscheck /repo || rc=1; \
   108		exit $$rc
   109	
   110	scrub-check: ## Scan ai-sessions/ for secrets and personal data
   111		@rc=0; \
   112		trap '$(TEST_COMPOSE) down --remove-orphans >/dev/null 2>&1' EXIT INT TERM; \
   113		$(TEST_COMPOSE) run --rm --build tools /usr/local/bin/scrub /repo/ai-sessions || rc=1; \
   114		exit $$rc
   115	
   116	secrets-scan: ## Scan the git history and every committable file (ai-sessions/ included) with gitleaks
   117		@sh scripts/secrets-scan.sh
   118	
   119	hooks: ## Install the git pre-commit hook (gitleaks secret scan) in this clone
   120		git config core.hooksPath .githooks
   121		@echo "pre-commit hook active: .githooks/pre-commit runs gitleaks in Docker on every commit"
   122	
   123	go-tidy: ## Run go mod tidy in a container (no host Go needed)
   124		docker run --rm -v "$(CURDIR)/backend:/src" -w /src --user "$$(id -u):$$(id -g)" \
   125			-e HOME=/tmp -e GOCACHE=/tmp/gocache -e GOMODCACHE=/tmp/gomod -e GOTOOLCHAIN=local \
   126			$(GO_IMAGE) go mod tidy
   127	
   128	web-lock: ## Regenerate web/package-lock.json and web/e2e/package-lock.json in a container (no host Node needed)
   129		for d in web web/e2e; do \
   130			docker run --rm -v "$(CURDIR)/$$d:/app" -w /app --user "$$(id -u):$$(id -g)" \
   131				-e HOME=/tmp -e npm_config_cache=/tmp/.npm -e npm_config_update_notifier=false \
   132				$(NODE_IMAGE) npm install --package-lock-only --no-audit --no-fund || exit 1; \
   133		done
   134	
   135	psql: ## Open psql in the database as the migration (admin) role
   136		$(COMPOSE) exec postgres psql -U scc_migrator -d scc
     1	# Smart Campaign Composer - example environment.
     2	# `docker compose up` works without a .env file. Copying this file to .env
     3	# changes nothing: every empty value falls back to the default in
     4	# compose.yaml. Set only what you want to override.
     5	# Secret defaults are local-demo-only values; the database is never published.
     6	
     7	# --- LLM ---
     8	# Claude API key. Empty: the mock LLM is used.
     9	ANTHROPIC_API_KEY=
    10	# auto (default): Claude when ANTHROPIC_API_KEY is set, otherwise the mock.
    11	# mock: always the mock. claude: requires ANTHROPIC_API_KEY.
    12	LLM_PROVIDER=
    13	# Claude model id (default claude-opus-5-5).
    14	LLM_MODEL=
    15	# Effort sent with every request: low (default), medium, high, xhigh or max.
    16	LLM_EFFORT=
    17	# off (default): a refusal ends the step with LLM_REFUSED.
    18	# on: a refused request is answered by a fallback model (beta field, never
    19	# tried against the real API); turn it on only with a key, then run
    20	# make smoke-live to check that the API accepts it.
    21	LLM_REFUSAL_FALLBACK=
    22	# Default mock-llm scenario (default ok). A brief can pick another one with
    23	# a [mock:<name>] directive, e.g. [mock:invalid_json_once]; see README.
    24	MOCK_LLM_SCENARIO=
    25	# Delay between the streamed chunks of mock-llm in milliseconds (default 80).
    26	MOCK_LLM_CHUNK_DELAY_MS=
    27	
    28	# --- Messages ---
    29	# Fixed SMS footer, e.g. an opt-out text; it counts toward the 160 limit
    30	# (default empty).
    31	SMS_FOOTER=
    32	# Base URL of the links in messages, e.g. the unsubscribe page
    33	# (default http://127.0.0.1:8088; change it together with WEB_PORT).
    34	PUBLIC_BASE_URL=
    35	# Key of the unsubscribe link tokens (default: a demo-only value).
    36	UNSUBSCRIBE_HMAC_KEY=
    37	
    38	# --- Sending ---
    39	# Messages per second per channel the worker sends at most (default 90, 1-100).
    40	SEND_RATE_PER_SECOND=
    41	# LLM generations (audience or content) one client may start per minute
    42	# (default 10; 0: no limit).
    43	LLM_RATE_PER_MINUTE=
    44	
    45	# --- Mock provider ---
    46	# Injected faults in percent: 5xx (default 5), 429 with Retry-After (default 3)
    47	# and a timeout after the message was accepted (default 1).
    48	MOCK_PROVIDER_5XX_PERCENT=
    49	MOCK_PROVIDER_429_PERCENT=
    50	MOCK_PROVIDER_TIMEOUT_PERCENT=
    51	# Response latency range in milliseconds (default 50-500).
    52	MOCK_PROVIDER_LATENCY_MS=
    53	# The provider's own limit per channel in any 1 s window; above it: 429 (default 100).
    54	MOCK_PROVIDER_RATE_LIMIT=
    55	# Seed of the deterministic fault decisions (default 20261128).
    56	MOCK_PROVIDER_SEED=
    57	
    58	# --- Web ---
    59	# Host port of the web UI, bound to 127.0.0.1 only (default 8088).
    60	WEB_PORT=
    61	
    62	# --- Database (internal network only) ---
    63	# Admin role; Postgres applies it only when the volume is created (`make reset` after a change).
    64	MIGRATOR_DB_PASSWORD=
    65	# Application role (api, worker) and mock role (mock-provider); re-applied on every start.
    66	APP_DB_PASSWORD=
    67	MOCK_DB_PASSWORD=
    68	
    69	# --- Seed and logs ---
    70	# Number of seed users (default 5000); a change requires `make reset`.
    71	SEED_USERS=
    72	# debug, info (default), warn or error.
    73	LOG_LEVEL=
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
 "command": "cat -n backend/internal/config/config.go; cat -n .github/workflows/ci.yml; cat -n scripts/verify.sh | head -80"
}
```

#### Araç sonucu

```
     1	// Package config is the only place that reads environment variables.
     2	//
     3	// Every variable is declared once in the registry below, together with the
     4	// services that read it. Reading an unregistered name, or a name that is not
     5	// registered for the calling service, panics: configuration drift shows up as a
     6	// test failure instead of a silently ignored setting. Policy tests compare the
     7	// registry with compose.yaml and .env.example (R49d).
     8	package config
     9	
    10	import (
    11		"fmt"
    12		"os"
    13		"slices"
    14		"strconv"
    15		"strings"
    16	)
    17	
    18	// Service identifies a process (or the test suite) that reads configuration.
    19	type Service string
    20	
    21	// Services that read configuration.
    22	const (
    23		API          Service = "api"
    24		Worker       Service = "worker"
    25		MigrateSeed  Service = "migrate-seed"
    26		MockProvider Service = "mock-provider"
    27		MockLLM      Service = "mock-llm"
    28		Tests        Service = "tests"
    29	)
    30	
    31	// GoServices lists the compose services that run Go binaries.
    32	var GoServices = []Service{API, Worker, MigrateSeed, MockProvider, MockLLM}
    33	
    34	// Var describes one environment variable.
    35	type Var struct {
    36		Name        string
    37		Default     string
    38		Secret      bool
    39		Services    []Service // readers; empty for compose-only variables
    40		ComposeOnly bool      // read by docker compose, not by Go code
    41		Description string
    42	}
    43	
    44	// TestOnly reports whether only the test suite reads the variable.
    45	func (v Var) TestOnly() bool {
    46		return len(v.Services) == 1 && v.Services[0] == Tests
    47	}
    48	
    49	var registry = []Var{
    50		{Name: "LOG_LEVEL", Default: "info", Services: []Service{API, Worker, MigrateSeed, MockProvider, MockLLM}, Description: "Log level: debug, info, warn or error."},
    51		{Name: "LLM_PROVIDER", Default: "auto", Services: []Service{API}, Description: "auto (Claude when ANTHROPIC_API_KEY is set, otherwise the mock), mock, or claude."},
    52		{Name: "ANTHROPIC_API_KEY", Default: "", Secret: true, Services: []Service{API}, Description: "Claude API key; empty means the mock LLM is used."},
    53		{Name: "LLM_MODEL", Default: "claude-opus-5-5", Services: []Service{API}, Description: "Claude model id (R28c)."},
    54		{Name: "LLM_EFFORT", Default: "low", Services: []Service{API}, Description: "Effort sent with every LLM request: low, medium, high, xhigh or max."},
    55		{Name: "LLM_REFUSAL_FALLBACK", Default: "off", Services: []Service{API}, Description: "off: a refusal ends the step; on: a refused request is answered by a fallback model (beta field, never tried against the real API; turn on only with a key and make smoke-live)."},
    56		{Name: "MOCK_LLM_SCENARIO", Default: "ok", Services: []Service{MockLLM}, Description: "Default mock-llm scenario; a brief can pick another with [mock:<name>]."},
    57		{Name: "MOCK_LLM_CHUNK_DELAY_MS", Default: "80", Services: []Service{MockLLM}, Description: "Delay between the streamed chunks of mock-llm, in milliseconds."},
    58		{Name: "SMS_FOOTER", Default: "", Services: []Service{API}, Description: "Fixed SMS footer (e.g. an opt-out text); it counts toward the 160 limit (Y25)."},
    59		{Name: "PUBLIC_BASE_URL", Default: "http://127.0.0.1:8088", Services: []Service{API, Worker}, Description: "Base URL of the links in messages (the unsubscribe page, D15)."},
    60		{Name: "UNSUBSCRIBE_HMAC_KEY", Default: "demo-only-unsubscribe-key", Secret: true, Services: []Service{API, Worker}, Description: "Key of the unsubscribe link tokens: HMAC of the message id (D15)."},
    61		{Name: "SEND_RATE_PER_SECOND", Default: "90", Services: []Service{API, Worker}, Description: "Messages per second per channel the worker sends at most (D2, R15d); 1 to 100."},
    62		{Name: "LLM_RATE_PER_MINUTE", Default: "10", Services: []Service{API}, Description: "LLM generations (audience or content) one client may start per minute (R36g); 0: no limit."},
    63		{Name: "MOCK_PROVIDER_5XX_PERCENT", Default: "5", Services: []Service{MockProvider}, Description: "Share of requests the mock provider answers with 503, in percent (R18f)."},
    64		{Name: "MOCK_PROVIDER_429_PERCENT", Default: "3", Services: []Service{MockProvider}, Description: "Share of requests the mock provider answers with an injected 429 and Retry-After, in percent (R18f)."},
    65		{Name: "MOCK_PROVIDER_TIMEOUT_PERCENT", Default: "1", Services: []Service{MockProvider}, Description: "Share of requests the mock provider accepts but answers too late, in percent (R18f)."},
    66		{Name: "MOCK_PROVIDER_LATENCY_MS", Default: "50-500", Services: []Service{MockProvider}, Description: "Response latency range of the mock provider in milliseconds, min-max (R18f)."},
    67		{Name: "MOCK_PROVIDER_RATE_LIMIT", Default: "100", Services: []Service{MockProvider}, Description: "The mock provider's own limit per channel in any 1 s window; above it it answers 429 (R18b)."},
    68		{Name: "MOCK_PROVIDER_SEED", Default: "20261128", Services: []Service{MockProvider}, Description: "Seed of the mock provider's deterministic fault decisions (R18c)."},
    69		{Name: "APP_DB_PASSWORD", Default: "demo-only-app-password", Secret: true, Services: []Service{API, Worker, MigrateSeed}, Description: "Password of the scc_app database role."},
    70		{Name: "MOCK_DB_PASSWORD", Default: "demo-only-mock-password", Secret: true, Services: []Service{MockProvider, MigrateSeed}, Description: "Password of the scc_mock database role."},
    71		{Name: "MIGRATOR_DB_PASSWORD", Default: "demo-only-migrator-password", Secret: true, Services: []Service{MigrateSeed}, Description: "Password of the scc_migrator admin role; Postgres applies it only when the volume is created."},
    72		{Name: "SEED_USERS", Default: "5000", Services: []Service{MigrateSeed}, Description: "Number of seed users."},
    73		{Name: "WEB_PORT", Default: "8088", ComposeOnly: true, Description: "Host port of the web UI, bound to 127.0.0.1."},
    74		{Name: "SCC_TEST_DATABASE_URL", Default: "", Secret: true, Services: []Service{Tests}, Description: "Admin URL of the test Postgres maintenance database."},
    75		{Name: "SCC_TEST_SANDBOX", Default: "", Services: []Service{Tests}, Description: "Set to 1 inside the offline test sandbox; database tests then fail instead of skipping."},
    76	}
    77	
    78	// Registry returns a copy of all registered variables.
    79	func Registry() []Var {
    80		out := make([]Var, len(registry))
    81		for i, v := range registry {
    82			v.Services = slices.Clone(v.Services)
    83			out[i] = v
    84		}
    85		return out
    86	}
    87	
    88	// Env reads registered variables on behalf of one service.
    89	type Env struct {
    90		service Service
    91		lookup  func(string) (string, bool)
    92	}
    93	
    94	// For returns an Env that reads the process environment for service s.
    95	func For(s Service) Env {
    96		return Env{service: s, lookup: os.LookupEnv}
    97	}
    98	
    99	// ForLookup returns an Env backed by a custom lookup function (for tests).
   100	func ForLookup(s Service, lookup func(string) (string, bool)) Env {
   101		return Env{service: s, lookup: lookup}
   102	}
   103	
   104	// String returns the trimmed value of name, or its registered default when the
   105	// variable is unset or blank.
   106	func (e Env) String(name string) string {
   107		v := e.mustVar(name)
   108		if val, ok := e.lookup(name); ok {
   109			if trimmed := strings.TrimSpace(val); trimmed != "" {
   110				return trimmed
   111			}
   112		}
   113		return v.Default
   114	}
   115	
   116	// Int returns the value of name parsed as a decimal integer.
   117	func (e Env) Int(name string) (int, error) {
   118		raw := e.String(name)
   119		n, err := strconv.Atoi(raw)
   120		if err != nil {
   121			return 0, fmt.Errorf("%s must be an integer, got %q", name, raw)
   122		}
   123		return n, nil
   124	}
   125	
   126	func (e Env) mustVar(name string) Var {
   127		for _, v := range registry {
   128			if v.Name != name {
   129				continue
   130			}
   131			if !slices.Contains(v.Services, e.service) {
   132				panic(fmt.Sprintf("config: %s is not registered for service %q", name, e.service))
   133			}
   134			return v
   135		}
   136		panic(fmt.Sprintf("config: %s is not a registered environment variable", name))
   137	}
     1	# CI (R55, D18): the make targets a developer runs, so the runner needs only
     2	# Docker and make (Y22). GitHub-hosted runners are linux/amd64, so this is also
     3	# the native amd64 run of the race tests and of the stack (R42a). No secrets
     4	# are used: the stack starts without a .env file and with the mock LLM.
     5	name: ci
     6	
     7	on:
     8	  push:
     9	  pull_request:
    10	
    11	permissions:
    12	  contents: read
    13	
    14	concurrency:
    15	  group: ci-${{ github.event_name }}-${{ github.ref }}
    16	  cancel-in-progress: true
    17	
    18	jobs:
    19	  lint:
    20	    name: lint
    21	    runs-on: ubuntu-24.04
    22	    timeout-minutes: 20
    23	    steps:
    24	      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
    25	        with:
    26	          persist-credentials: false
    27	      - name: make lint (golangci-lint, ESLint, vue-tsc, actionlint)
    28	        run: make lint
    29	
    30	  test:
    31	    name: make test
    32	    runs-on: ubuntu-24.04
    33	    timeout-minutes: 30
    34	    steps:
    35	      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
    36	        with:
    37	          persist-credentials: false
    38	      - name: make test (offline sandbox, race detector, real Postgres)
    39	        run: make test
    40	
    41	  smoke:
    42	    name: compose smoke
    43	    runs-on: ubuntu-24.04
    44	    timeout-minutes: 30
    45	    steps:
    46	      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
    47	        with:
    48	          persist-credentials: false
    49	      - name: docker compose up without a .env file
    50	        run: make up
    51	      - name: smoke checks
    52	        run: make smoke
    53	      - name: sample brief through the API
    54	        run: make api-smoke
    55	      - name: the live LLM smoke test's steps, against the mock (R28f)
    56	        run: make smoke-live
    57	        env:
    58	          SMOKE_LIVE_DRY_RUN: "1"
    59	      - name: service logs
    60	        if: failure()
    61	        run: docker compose logs --no-color --timestamps
    62	      - name: stop the stack
    63	        if: always()
    64	        run: make down
    65	
    66	  chaos:
    67	    name: chaos
    68	    runs-on: ubuntu-24.04
    69	    timeout-minutes: 40
    70	    steps:
    71	      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
    72	        with:
    73	          persist-credentials: false
    74	      - name: docker compose up
    75	        run: make up
    76	      - name: kill the worker, stop the provider and the database, fail every request
    77	        run: make chaos
    78	      - name: service logs
    79	        if: failure()
    80	        run: docker compose logs --no-color --timestamps
    81	      - name: stop the stack
    82	        if: always()
    83	        run: make down
    84	
    85	  e2e:
    86	    name: browser test
    87	    runs-on: ubuntu-24.04
    88	    timeout-minutes: 30
    89	    steps:
    90	      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
    91	        with:
    92	          persist-credentials: false
    93	      - name: docker compose up
    94	        run: make up
    95	      - name: the sample brief in a browser, from the new campaign page to a completed send
    96	        run: make e2e
    97	        env:
    98	          E2E_ARTIFACTS: e2e-artifacts
    99	      - name: keep the trace of a failed run
   100	        if: failure()
   101	        uses: actions/upload-artifact@cf430e030ddbb5b0abf93d22962f4752f3646cd9 # v7.0.2
   102	        with:
   103	          name: e2e-artifacts
   104	          path: e2e-artifacts
   105	          retention-days: 7
   106	      - name: service logs
   107	        if: failure()
   108	        run: docker compose logs --no-color --timestamps
   109	      - name: stop the stack
   110	        if: always()
   111	        run: make down
   112	
   113	  images:
   114	    name: image scan
   115	    runs-on: ubuntu-24.04
   116	    timeout-minutes: 30
   117	    steps:
   118	      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
   119	        with:
   120	          persist-credentials: false
   121	      - name: build the images and scan them (Trivy)
   122	        run: make image-scan
   123	
   124	  secrets:
   125	    name: secret scan
   126	    runs-on: ubuntu-24.04
   127	    timeout-minutes: 10
   128	    steps:
   129	      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
   130	        with:
   131	          fetch-depth: 0
   132	          persist-credentials: false
   133	      - name: gitleaks on the history and the files (ai-sessions/ included)
   134	        run: make secrets-scan
     1	#!/bin/sh
     2	# Phase verification: run by the /verify skill and by `make verify`.
     3	# Steps, in this order; the first failure stops the run:
     4	#   lint       make lint
     5	#   test       make test
     6	#   stack      make up (docker compose up -d --build --wait), the health of
     7	#              every service, and the host smoke checks (scripts/smoke.sh)
     8	#   api-smoke  the sample brief through the API (scripts/api-smoke.sh). Until
     9	#              that script exists, the step is reported as NONE.
    10	#   e2e        the sample brief in a browser, Playwright (scripts/e2e.sh;
    11	#              NONE without it)
    12	# Results: PASS, FAIL, SKIPPED (not run after a failure), NONE (no test yet).
    13	# The summary is printed at the end and written to .cache/verify/summary.txt.
    14	# Each step's full output is in .cache/verify/<step>.log; for a failed step,
    15	# the end of its log is printed and written to .cache/verify/error.txt.
    16	# Exits 1 when a step fails. The stack keeps running; `make down` stops it.
    17	# Tested by TestVerifyScript (backend/internal/policy).
    18	set -u
    19	
    20	root=$(cd "$(dirname "$0")/.." && pwd) || exit 1
    21	cd "$root" || exit 1
    22	out=.cache/verify
    23	mkdir -p "$out" || exit 1
    24	rm -f "$out"/*.log "$out"/*.txt
    25	
    26	failed=""
    27	summary=""
    28	
    29	# no_color strips terminal colour codes from tool output.
    30	no_color() {
    31		if command -v perl >/dev/null 2>&1; then perl -pe 's/\e\[[0-9;]*[A-Za-z]//g'; else cat; fi
    32	}
    33	
    34	record() { # step result time detail
    35		summary="$summary$(printf '%-10s %-8s %-6s %s' "$1" "$2" "$3" "$4")
    36	"
    37	}
    38	
    39	# Each step function prints into the step log and may set $detail for the
    40	# summary; setting $none marks the step as not available yet.
    41	
    42	step_lint() { make lint; }
    43	
    44	step_test() { make test; }
    45	
    46	step_stack() {
    47		make up
    48		up=$?
    49		docker compose ps -a --format '{{.Service}}|{{.State}}|{{.Health}}|{{.ExitCode}}' >"$out/services.txt"
    50		cat "$out/services.txt"
    51		healthy=0
    52		total=0
    53		bad=""
    54		while IFS='|' read -r svc state health code; do
    55			[ -n "$svc" ] || continue
    56			if [ "$svc" = migrate-seed ]; then
    57				if [ "$state" != exited ] || [ "$code" != 0 ]; then
    58					bad="$bad migrate-seed:$state/exit-$code"
    59				fi
    60				continue
    61			fi
    62			total=$((total + 1))
    63			if [ "$state" = running ] && [ "$health" = healthy ]; then
    64				healthy=$((healthy + 1))
    65			else
    66				bad="$bad $svc:$state/${health:-no-health}"
    67			fi
    68		done <"$out/services.txt"
    69	
    70		sh scripts/smoke.sh >"$out/smoke.txt" 2>&1
    71		smoke=$?
    72		cat "$out/smoke.txt"
    73		ok=$(grep -c '^ok ' "$out/smoke.txt")
    74		checks=$(grep -cE '^(ok|FAIL) ' "$out/smoke.txt")
    75	
    76		if [ "$up" -ne 0 ] || [ -n "$bad" ] || [ "$smoke" -ne 0 ] || [ "$total" -eq 0 ]; then
    77			detail="$healthy/$total healthy;${bad:+ not ready:$bad;} smoke $ok/$checks"
    78			for s in $bad; do
    79				docker compose logs --no-color --tail 30 "${s%%:*}"
    80			done
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 1,80p scripts/chaos.sh; grep -n \"2405\\|1607\\|1788\\|2.405\\|192\\|215\\|291\\|500\" scripts/api-smoke.sh | head -40"
}
```

#### Araç sonucu

```
#!/bin/sh
# Breaks the running stack on purpose and checks that no message is lost or
# sent twice (R35, R15, R37c; D26). Every step builds its campaigns by hand
# (rule and content, no LLM), sends through nginx the way the browser does,
# breaks something with docker compose, waits for the end and runs the
# send-check. Needs docker and curl.
#
# Usage: make chaos [STEP="rate kill-worker provider-down db-down all-fail"]
#   rate           faults off, two workers, two campaigns at once: no 1 s
#                  window above 100 requests per channel, average >= 80/s
#   kill-worker    kill -9 the worker at about 30 %, start it again
#   provider-down  stop the mock provider for 30 s in the middle of a send
#                  (faults off: the outage is the only failure)
#   db-down        stop Postgres for 20 s in the middle of a send
#   all-fail       the provider fails every request: no endless retries
# The mock provider and the worker count are put back to the compose
# defaults at the end, also after a failure.
set -u

port="${WEB_PORT:-8088}"
base="http://127.0.0.1:${port}"
root=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
compose="docker compose -f $root/compose.yaml"
fail=0

# faults <5xx> <429> <timeout>: the mock provider's fault percentages for
# every compose command that follows. Exported, so a later `up` of the worker
# does not recreate its dependency with the defaults; `faults` with no
# arguments goes back to the defaults.
faults() {
	if [ $# -eq 0 ]; then
		unset MOCK_PROVIDER_5XX_PERCENT MOCK_PROVIDER_429_PERCENT MOCK_PROVIDER_TIMEOUT_PERCENT
	else
		export MOCK_PROVIDER_5XX_PERCENT=$1 MOCK_PROVIDER_429_PERCENT=$2 MOCK_PROVIDER_TIMEOUT_PERCENT=$3
	fi
	$compose up -d --wait mock-provider >/dev/null 2>&1
}

restore() {
	faults
	$compose up -d --wait --scale worker=1 worker >/dev/null 2>&1
	rm -rf "$work"
}
trap restore EXIT

ok() { echo "ok   $1"; }
bad() {
	echo "FAIL $1"
	fail=1
}
expect() {
	name=$1
	shift
	if "$@" >/dev/null 2>&1; then ok "$name"; else bad "$name"; fi
}
newkey() { od -An -N12 -tx1 /dev/urandom | tr -d ' \n'; }

call() { # call <method> <path> <body-file or -> [curl args...]: prints the status
	method=$1 path=$2 body=$3
	shift 3
	if [ "$body" = "-" ]; then
		curl -sS --max-time 20 -o "$work/out" -D "$work/headers" -w '%{http_code}' -X "$method" "$@" "$base$path"
	else
		curl -sS --max-time 20 -o "$work/out" -D "$work/headers" -w '%{http_code}' -X "$method" \
			-H 'Content-Type: application/json' -H "Idempotency-Key: $(newkey)" --data-binary "@$body" "$@" "$base$path"
	fi
}

psql_at() { $compose exec -T postgres psql -U scc_migrator -d scc -AtqF ' ' -v ON_ERROR_STOP=1 "$@"; }

sql() { # sql <query> [name=value...]: values are bound as psql variables
	query=$1
	shift
	for kv in "$@"; do
		set -- "$@" -v "$kv"
		shift
	done
	printf '%s\n' "$query" | psql_at "$@"
}
349:	# answers 202 within 500 ms. Measured here, on the production build and
364:	expect "R14a: the send to the whole seed ($queued messages) answers in $send_ms ms (limit 500)" sh -c \
365:		"[ '$code' = 202 ] && [ '$queued' -ge 5000 ] && [ '$send_ms' -le 500 ]"
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rn \"192\\|215\\b\\|2405\\|1607\\|1788\\|291\\b\" web/e2e/*.ts web/e2e/tests 2>/dev/null | head; grep -rn \"2405\\|1607\\|1788\\|\\b291\\b\\|\\b29\\b\" backend/internal/testkit backend/internal/e2e backend/internal/api/languages_test.go scripts | head -20"
}
```

#### Araç sonucu

```
web/e2e/sample-brief.e2e.ts:6:// send, the way a person does it: the audience (192 SMS, 215 e-mail), the
web/e2e/sample-brief.e2e.ts:44:  await expect(page.locator('[data-test="reach-sms"]')).toContainText('192 kişiye gidecek')
web/e2e/sample-brief.e2e.ts:45:  await expect(page.locator('[data-test="reach-email"]')).toContainText('215 kişiye gidecek')
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rn \"2[.,]\\?405\\|1[.,]\\?607\\|1[.,]\\?788\" --include=*.go --include=*.sh --include=*.md . | grep -v ai-sessions | head; grep -rn \"291\\|English\\b.*29\" backend/internal/api/languages_test.go backend/internal/seed/*.go | head"
}
```

#### Araç sonucu

```
(eval):1: no matches found: --include=*.go
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rnE \"2\\.?405|1\\.?607|1\\.?788\" backend scripts docs DECISIONS.md | head; grep -rnE \"\\b291\\b\" backend docs scripts | head"
}
```

#### Araç sonucu

```
backend/internal/api/approve_test.go:523:	if ws, _ := seg["warnings"].([]any); len(ws) != 0 || counts["matched"] != float64(2405) || reach("sms") != 1607 || reach("email") != 1788 {
DECISIONS.md:877:| Demo brief | "Türkçe konuşan ve son 6 ayda alışveriş yapan kullanıcılara SMS ve e-posta ile %10 indirim duyurusu gönder." 2.405 kişi; SMS 1.607 ve e-posta 1.788 mesaj; uyarı yok. Hız sınırında yaklaşık 22 sn, son tekrarlarla birlikte yaklaşık 35 sn | "Türkçe konuşan kullanıcılara …": yaklaşık 6.300 mesaj, hız sınırında yaklaşık 37 sn, geniş kitle uyarısı | Uyarısız akış ve kısa koşu; 22 sn hız sınırını görmeye yeter |
DECISIONS.md:883:- **Revizyon (2026-11-30, Faz 4 kapanışı):** send-check, sağlayıcının istek sayısını yalnızca ona ulaşan denemelerle karşılaştırır: HTTP yanıtı alan ya da yazılıp yanıtsız kalan denemeler. Reddedilen bağlantı da bir denemedir (D4) ama sağlayıcı onu hiç görmez; eşitlik önceden sağlayıcı kapalıyken doğru bir gönderimi FAIL sayardı (`TestSendCheckCountsOnlyAttemptsThatReachedTheProvider`). Demo brief'in sayıları (2.405 kişi, SMS 1.607, e-posta 1.788) artık testle sabit (`TestDemoBriefAudience`).
docs/api.md:97:    "counts": { "as_of": "…", "total_users": 5000, "matched": 291,
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rnE \"Lease|lease.*Second|30 \\* time.Second|MaxAttempts|maxAttempts\" backend/internal/dispatch/*.go | grep -v _test | head -15; grep -nE \"Minute|Hour|30|time\\.\" backend/internal/api/schedule.go backend/internal/campaign/schedule*.go 2>/dev/null | head -20; grep -nE \"10|burst|Burst|perMinute\" backend/internal/api/ratelimit.go | head; grep -rnE \"100 \\* time|FirstToken|firstText|Second\" backend/internal/llm/stream.go | head"
}
```

#### Araç sonucu

```
backend/internal/dispatch/clock.go:32:	clockWindow = 30 * time.Second
backend/internal/dispatch/classify.go:134:	if st.Attempts >= cfg.MaxAttempts || st.SinceFirst+delay > cfg.MaxWait {
backend/internal/dispatch/queue.go:19:// Leased is a message the worker holds under a lease.
backend/internal/dispatch/queue.go:20:type Leased struct {
backend/internal/dispatch/queue.go:32:	LeaseLeft        time.Duration
backend/internal/dispatch/queue.go:40:		WHERE channel = $1 AND status IN (` + literal(sources(ActLease), sources(ActRelet)) + `) AND next_attempt_at <= clock.app_now()
backend/internal/dispatch/queue.go:54:// Lease takes up to n due messages of a channel, oldest first, under token
backend/internal/dispatch/queue.go:58:func Lease(ctx context.Context, db DB, channel string, n int, token string, lease time.Duration) ([]Leased, error) {
backend/internal/dispatch/queue.go:59:	rows, err := db.Query(ctx, leaseSQL, channel, n, token, lease.Microseconds(), string(Target(ActLease)), sources(ActRelet))
backend/internal/dispatch/queue.go:63:	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Leased, error) {
backend/internal/dispatch/queue.go:65:			m     Leased
backend/internal/dispatch/queue.go:75:		m.LeaseLeft = seconds(left)
backend/internal/dispatch/prepare.go:23:	Leased
backend/internal/dispatch/prepare.go:32:	Leased
backend/internal/dispatch/prepare.go:53:func Prepare(ctx context.Context, db DB, token string, batch []Leased, rc RenderConfig) (ready []Ready, settle []Settle, ended Ended, err error) {
backend/internal/api/schedule.go:50:func sendAtOf(body []byte) (time.Time, error) {
backend/internal/api/schedule.go:55:		return time.Time{}, err
backend/internal/api/schedule.go:57:	at, err := time.Parse(time.RFC3339, in.SendAt)
backend/internal/api/schedule.go:59:		return time.Time{}, apperr.New(apperr.ValidationFailed, "the request body is invalid").WithFields([]apperr.Field{
backend/internal/campaign/schedule.go:21:// rule with "son 30 gün" is measured then, not when it was planned.
backend/internal/campaign/schedule.go:24:	ScheduleMinLead = time.Minute
backend/internal/campaign/schedule.go:26:	ScheduleMaxAhead = 30 * 24 * time.Hour
backend/internal/campaign/schedule.go:36:func (s *Service) Schedule(ctx context.Context, tx pgx.Tx, id string, version int, sendAt time.Time) (Detail, error) {
backend/internal/campaign/schedule.go:40:	sendAt = sendAt.Truncate(time.Second)
backend/internal/campaign/schedule.go:44:		now      time.Time
backend/internal/campaign/schedule.go:65:			With("max_days", int(ScheduleMaxAhead.Hours()/24))
backend/internal/campaign/schedule.go:93:func (s *Service) Unschedule(ctx context.Context, tx pgx.Tx, id string, version int, seen time.Time) (Detail, error) {
backend/internal/campaign/schedule.go:165:		asOf     time.Time
18:// every minute/n with a burst of n. A generation costs model time and money;
26:	burst     int
31:func newClientLimiter(perMinute int) *clientLimiter {
32:	if perMinute <= 0 {
35:	return &clientLimiter{interval: time.Minute / time.Duration(perMinute), burst: perMinute, tat: map[string]time.Time{}}
48:	if ahead, slack := t.Sub(now), time.Duration(l.burst-1)*l.interval; ahead > slack {
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rnE \"Lease(Duration|For|Time)?\\s*[:=]|lease\\s*[:=].*Second|LeaseDuration\" backend/internal/worker/*.go backend/cmd/scc/*.go | grep -v _test | head; grep -rnE \"MaxAttempts\\s*[:=]|Base\\s*[:=]|MaxWait\\s*[:=]\" backend/internal | grep -v _test | head; grep -rnE \"time.Second|Timeout\" backend/internal/llm/stream.go backend/internal/llm/*.go | grep -v _test | grep -iE \"first|idle|total|think|100\" | head"
}
```

#### Araç sonucu

```
backend/internal/dispatch/dispatcher.go:51:		BackoffBase: 2 * time.Second, BackoffCap: 60 * time.Second, MaxAttempts: 6, MaxWait: 5 * time.Minute,
backend/internal/llm/stream.go:154:	totalCtx, cancelTotal := context.WithTimeoutCause(stepCtx, r.cfg.Stream.Total, errTotal)
backend/internal/llm/runner.go:56:	DefaultStepTimeout = 100 * time.Second
backend/internal/llm/runner.go:90:var DefaultStreamTimers = StreamTimers{FirstActivity: 20 * time.Second, Idle: 15 * time.Second, Total: 90 * time.Second}
backend/internal/llm/stream.go:154:	totalCtx, cancelTotal := context.WithTimeoutCause(stepCtx, r.cfg.Stream.Total, errTotal)
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 40,60p backend/internal/dispatch/dispatcher.go; grep -rn \"slow_thinking\" backend/internal --include=*.go | grep -v _test | head; grep -rn \"slow_thinking\" docs/api.md backend/internal/llm/*_test.go | head -5"
}
```

#### Araç sonucu

```
	Render    RenderConfig
	// Reserve replaces Reserve in tests (a reservation reply that comes back
	// late); nil means Reserve.
	Reserve ReserveFunc
}

// DefaultConfig is the configuration of compose (D1, D2, D4).
func DefaultConfig() Config {
	return Config{
		Rate: 90, Batch: 64, MaxOutstanding: 128, Senders: 64, Lead: 250 * time.Millisecond, Poll: 250 * time.Millisecond,
		LateTolerance: 5 * time.Millisecond, Lease: 30 * time.Second, ProviderTimeout: 5 * time.Second,
		BackoffBase: 2 * time.Second, BackoffCap: 60 * time.Second, MaxAttempts: 6, MaxWait: 5 * time.Minute,
		Drain: 10 * time.Second, DBTimeout: 10 * time.Second,
	}
}

// Deps are the dispatcher's dependencies: a small pool for leasing and slots,
// a larger one for result writes (D2).
type Deps struct {
	Log      *slog.Logger
	Control  *pgxpool.Pool
(eval):1: no matches found: --include=*.go
docs/api.md:219:- **İçerik ve akış senaryoları** (mock): `wrong_discount` brief'teki indirim yerine %50 yazar (uyarılar `PERCENT_NOT_IN_BRIEF` ve `OFFER_MISSING`); `invented_link` gövdeye uydurma bir bağlantı ekler (`URL_NOT_IN_BRIEF`); `sms_too_long`, `sms_too_long_once` (onarım), `unknown_variable`; `stream_error`, `stream_error_once` (akış ortası hata, taslak atılır), `cut` (bağlantı `message_stop`'tan önce kopar), `slow_stream` (ilk bayt gecikir), `slow_thinking` (sessiz düşünme), `stall` (metin akarken susar), `ping_gap` (metin arasında yalnız `ping`). Akış senaryoları yalnızca akışlı çağrıyı etkiler; kitle adımı normal yanıt alır.
backend/internal/llm/stream_test.go:148:		{"silent thinking is not idle", "slow_thinking", 800 * time.Millisecond, llm.StreamTimers{FirstActivity: time.Second, Idle: 300 * time.Millisecond, Total: 5 * time.Second}, ""},
backend/internal/llm/stream_test.go:149:		{"too long in all", "slow_thinking", 1500 * time.Millisecond, llm.StreamTimers{FirstActivity: time.Second, Idle: 300 * time.Millisecond, Total: 600 * time.Millisecond}, "total_timeout"},
```

### Araç çağrısı: Bash

```
{
 "command": "cat -n docs/api.md | sed -n 1,240p"
}
```

#### Araç sonucu

````
     1	# API
     2	
     3	Uygulamanın HTTP arayüzü (R21d). Tarayıcı API'ye nginx üzerinden, aynı origin'den ulaşır: `http://127.0.0.1:8088/api/...` (port `WEB_PORT` ile değişir). Kararlar: D10 (istek kapısı), D13 (tekrarlanan istekler ve sürüm), D19 (sözleşme), D7 (canlı akış).
     4	
     5	Örneklerdeki `$BASE` `http://127.0.0.1:8088`'dir. Gövdeler JSON'dur; metinler NFC'ye çevrilir, uzunluklar kod noktasıyla sayılır (Y4).
     6	
     7	## İstek kapısı
     8	
     9	Her `/api/` isteği şu kontrollerden geçer; kontrolü geçemeyen istek işleyiciye ulaşmaz.
    10	
    11	| Kontrol | Kural | Hata |
    12	|---|---|---|
    13	| Host | Ad (port hariç) `localhost`, `127.0.0.1` ya da `::1` olmalı (DNS rebinding) | 403 `HOST_NOT_ALLOWED` |
    14	| Origin | Veri değiştiren istekte `Origin` varsa isteğin kendi origin'iyle, port dahil, aynı olmalı; `Sec-Fetch-Site` varsa `same-origin` (ya da adres çubuğundan gelen istekte `none`) olmalı. CORS başlığı hiç gönderilmez | 403 `ORIGIN_NOT_ALLOWED` |
    15	| İçerik türü | Veri değiştiren istekte `Content-Type: application/json` | 415 `UNSUPPORTED_MEDIA_TYPE` |
    16	| Tekrar anahtarı | Veri değiştiren istekte `Idempotency-Key`: 8–64 karakter, `[A-Za-z0-9_-]` | 400 `IDEMPOTENCY_KEY_REQUIRED`, `IDEMPOTENCY_KEY_INVALID` |
    17	| Gövde | En fazla 64 KiB; tek bir JSON değeri; yinelenen anahtar yok; geçerli UTF-8; metinlerde U+0000 yok | 413 `BODY_TOO_LARGE`, 400 `INVALID_JSON` |
    18	| Şema | Bilinmeyen alan yok, tipler doğru | 422 `VALIDATION_FAILED` |
    19	
    20	- **Tekrar:** Aynı `Idempotency-Key` ve aynı gövdeyle tekrarlanan oluşturma, onay ya da gönder isteği ilk yanıtı bayt bayt tekrarlar ve ikinci bir etki yaratmaz; farklı gövdeyle 422 `IDEMPOTENCY_KEY_REUSED` alır. Onay ve gönderde karşılaştırma `If-Match`'i de kapsar: aynı anahtar başka bir sürümle 422 alır. Anahtarın kapsamı uçtur; onay ve gönderde kampanya da kapsama girer. Yalnızca 2xx yanıtlar saklanır (24 saat). Tekrar edilen yanıt `Idempotent-Replayed: true` başlığını taşır: gövde ilk yanıtındır ve kampanyanın o arada değişmiş hâlinden eski olabilir; arayüz bu başlıkta kampanyayı yeniden okur (D31). Anahtar her veri değiştiren istekte zorunludur (CSRF); diğer isteklerde yanıt tekrarlanmaz.
    21	- **Sürüm:** Kampanya yanıtları `ETag: "<version>"` taşır. Düzenlemeler `If-Match: "<version>"` ister: başlık yoksa 428 `IF_MATCH_REQUIRED`, biçimi yanlışsa 400 `IF_MATCH_INVALID`, sürüm eskiyse 409 `VERSION_CONFLICT` (`params.current_version` ile).
    22	- **İzleme:** Her yanıt `X-Request-ID` taşır; nginx'in verdiği kimlik korunur ve loglarda `request_id` alanında görünür.
    23	
    24	## Hata zarfı
    25	
    26	```json
    27	{
    28	  "error": {
    29	    "code": "SEGMENT_INVALID",
    30	    "message": "the segment rule is invalid",
    31	    "errors": [
    32	      { "path": "/conditions/0/values/0", "code": "UNKNOWN_CITY", "params": { "value": "Istanbull" } }
    33	    ]
    34	  }
    35	}
    36	```
    37	
    38	`code` makine kodudur, `message` İngilizce geliştirici mesajıdır; Türkçe metni arayüz `code`'dan üretir (Y24). `errors[]` alan bazlı sorunları JSON pointer yollarıyla verir.
    39	
    40	## Uçlar
    41	
    42	### `GET /api/meta`
    43	
    44	Arayüzün sunucudan öğrendikleri: etkin LLM sağlayıcısı ve istenen model (R28g), sınırlar, şehirler ve segment alanları.
    45	
    46	```json
    47	{
    48	  "llm": { "provider": "mock", "reason": "no_api_key", "model": "claude-opus-5-5" },
    49	  "limits": { "brief_min": 10, "brief_max": 2000, "sms": 160, "email_subject": 80, "email_body": 5000 },
    50	  "cities": [{ "code": "istanbul", "display": "İstanbul" }],
    51	  "languages": ["tr", "en"],
    52	  "segment_fields": [{ "name": "city", "kind": "set", "ops": ["in", "not_in"] }],
    53	  "segment_limits": { "conditions": 20, "window_days_min": 1, "window_days_max": 365, "count_max": 1000 },
    54	  "send_rate_per_second": 90
    55	}
    56	```
    57	
    58	`send_rate_per_second` kanal başına gönderim hızı sınırıdır (`SEND_RATE_PER_SECOND`, D2); dashboard hızları bu sınırın yanında gösterir.
    59	
    60	### `POST /api/campaigns`
    61	
    62	Taslak kampanya oluşturur (R1). `channels` verilmezse iki kanal da açıktır (Y6); `cta_url` isteğe bağlı ve yalnızca `https`'tir; şema büyük harfle yazılmışsa küçük harfle saklanır, süslü parantez içeremez (D15). `content_languages` (D30, R54) kampanyanın hangi dillerde yazılacağıdır: `["tr"]` (varsayılan) ya da `["tr", "en"]`; Türkçe her zaman listededir, bilinmeyen dil 422 `VALIDATION_FAILED` (`/content_languages`). İngilizce açıksa dili İngilizce olan alıcıya İngilizce metin gider. `ab_test` (boolean, R53) her dilde ikinci bir metin seti ister (`tr_b`, `en_b`); her dilin alıcıları `md5("<kampanya id>:<kullanıcı id>")`'nin ilk baytının tek ya da çift olmasına göre ikiye bölünür, kişi iki kanalda da aynı kolda kalır.
    63	
    64	```sh
    65	curl -sS -X POST "$BASE/api/campaigns" -H 'Content-Type: application/json' \
    66	  -H "Idempotency-Key: $(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')" \
    67	  --data-binary '{"brief": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'"'"'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."}'
    68	```
    69	
    70	Yanıt `201`, `Location: /api/campaigns/<id>`, `ETag: "1"` ve kampanya ayrıntısı (aşağıda). Brief hataları: `BRIEF_EMPTY`, `BRIEF_TOO_SHORT`, `BRIEF_TOO_LONG` (`params.min`/`max` ve `length`).
    71	
    72	### `GET /api/campaigns?limit=20&cursor=...&status=...`
    73	
    74	Kampanyalar, yeniden eskiye. `next_cursor` boş değilse sonraki sayfa için `cursor` olarak gönderilir. `status` isteğe bağlıdır ve durum listesinden biridir (`draft`, `approved`, `scheduled`, `sending`, `completed`, `completed_with_failures`); verilirse her sayfa yalnızca o durumdaki kampanyaları taşır, imleç de aynı süzgeçle kullanılır. Listede olmayan bir değer 422 `VALIDATION_FAILED` (`/status`) döner (D29).
    75	
    76	```json
    77	{ "items": [{ "id": "…", "brief_excerpt": "…", "status": "draft", "channels": ["sms", "email"], "version": 1,
    78	              "created_at": "…", "updated_at": "…", "send_at": null }], "next_cursor": "" }
    79	```
    80	
    81	### `GET /api/campaigns/{id}`
    82	
    83	Kampanya ayrıntısı; `ETag` güncel sürümdür.
    84	
    85	```json
    86	{
    87	  "id": "…", "brief": "…", "channels": ["sms", "email"], "cta_url": null, "status": "draft", "version": 2,
    88	  "send_started_at": null, "completed_at": null, "created_at": "…", "updated_at": "…",
    89	  "generation": { "in_progress": false },
    90	  "segment": {
    91	    "id": "…", "seq": 1, "source": "llm",
    92	    "llm": { "attempts": 1, "provider": "mock", "model": "claude-opus-5-5", "served_model": "claude-opus-5-5", "fallback_used": false },
    93	    "rule": { "schema_version": "segment.v1", "status": "ok", "reason": "", "unmapped": [], "channel_hint": "none",
    94	              "conditions": [{ "field": "city", "op": "in", "values": ["istanbul"] },
    95	                             { "field": "cart_add_count", "op": "gte", "value": 1, "window_days": 30 },
    96	                             { "field": "purchase_count", "op": "eq", "value": 0, "window_days": 30 }] },
    97	    "counts": { "as_of": "…", "total_users": 5000, "matched": 291,
    98	                "sms": { "reachable": 192, "excluded": { "no_consent": 90, "invalid_contact": 8, "duplicate_address": 1 } },
    99	                "email": { "reachable": 215, "excluded": { "no_consent": 68, "invalid_contact": 7, "duplicate_address": 1 } } },
   100	    "warnings": [],
   101	    "created_at": "…"
   102	  }
   103	}
   104	```
   105	
   106	Her kanalda `matched = reachable + no_consent + invalid_contact + duplicate_address` (R4a).
   107	
   108	Kampanyanın `status` değeri: `draft`, `approved`, `scheduled` (D28), `sending`, `completed`, `completed_with_failures`. `schedule` alanı planlanmış gönderimin planıdır (aşağıda `POST /schedule`); hiç planlanmadıysa ya da iptal edildiyse `null`.
   109	
   110	### `PATCH /api/campaigns/{id}`
   111	
   112	Brief, kanal seti, CTA bağlantısı, `content_languages` ya da `ab_test` (`If-Match` gerekli). Verilmeyen alan değişmez; `cta_url` için boş metin (`""`) bağlantıyı siler, `null` değişiklik sayılmaz. Sürüm artar; onaylı kampanya taslağa döner (D8).
   113	
   114	```sh
   115	curl -sS -X PATCH "$BASE/api/campaigns/$ID" -H 'Content-Type: application/json' \
   116	  -H "Idempotency-Key: $(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')" -H 'If-Match: "1"' \
   117	  --data-binary '{"channels": ["sms"]}'
   118	```
   119	
   120	Kampanyanın içeriği varsa ayrıntıda `content` (üç metin şablonu, `warnings`, en kötü durum uzunlukları `lengths`, `digest`, LLM ürettiyse `llm`) ve kitlesi varsa `content_env` (SMS altbilgisi, değişkenler ve geri dönüş metinleri, kanal bazında kitlenin en uzun değerlerinin uzunlukları, `bounds`) bulunur. Düzenleyici sayaçları `content_env` ile sunucuyla aynı biçimde hesaplar. Uyarılar her okumada güncel brief'e ve kampanya bağlantısına göre yeniden hesaplanır.
   121	
   122	Taslakta ayrıntı `readiness` taşır: kampanya şu an onaylanabilir mi (R13a, D8). Kitle güncel veriyle yeniden sayılır, içerik güncel en uzun değerlerle yeniden ölçülür.
   123	
   124	```json
   125	"readiness": {
   126	  "ready": true,
   127	  "blockers": [],
   128	  "warnings": [{ "id": "PERCENT_NOT_IN_BRIEF:sms_text:percent:50", "source": "content", "code": "PERCENT_NOT_IN_BRIEF",
   129	                 "params": { "field": "sms_text", "value": "%50" } }]
   130	}
   131	```
   132	
   133	- `blockers[].code`: `GENERATION_IN_PROGRESS`, `SEGMENT_REQUIRED`, `CONTENT_REQUIRED`, `CONTENT_SETS_INCOMPLETE` (kampanyanın yazıldığı bir dilin seti yok; `params.missing`), `AUDIENCE_EMPTY` (açık kanallarda ulaşılabilir kimse yok), `CONTENT_INVALID` (metin güncel kitleyle sınırı aşıyor; `errors[]` yalnızca açık kanalların alanları). Onay aynı kontrolleri yapar ve ilk engelin hatasını döner.
   134	- `warnings[]`: kitle (`source: "segment"`: `UNMAPPED_CRITERIA`, `BROAD_AUDIENCE`) ve içerik (`source: "content"`, R12) uyarıları; onayda kimlikleriyle kabul edilir.
   135	
   136	Onaylanmış kampanyada (gönderim başladıktan ve bittikten sonra da) `approval` onay kaydıdır (R13e): `approved_at`, `approved_by` (`demo-operator`), onaylanan `channels`, dondurulmuş `sms_footer`, `accepted_warnings` (kabul anındaki hâlleriyle) ve `note`. Kampanya düzenlenip taslağa dönünce `approval` boşalır.
   137	
   138	`segment.llm` yalnızca LLM'in ürettiği sürümlerde vardır: `attempts` onarımlar ve retry'lar dahil çağrı sayısı, `served_model` yanıtı veren model (sunucu tarafı yedek model devreye girdiyse onun adı, `fallback_used: true`). `generation.in_progress`, kampanya için bir LLM üretiminin kirası sürüyorsa `true`'dur (R33d).
   139	
   140	### `POST /api/campaigns/{id}/segment`
   141	
   142	Brief'ten kitle kuralını LLM üretir (R2; `If-Match` gerekli, gövde `{}`). Akış (D20):
   143	
   144	1. Kampanya başına üretim kirası alınır (120 sn): sürüm eskiyse 409 `VERSION_CONFLICT`, başka bir üretim sürüyorsa 409 `GENERATION_IN_PROGRESS`; bu durumlarda LLM hiç çağrılmaz.
   145	2. LLM'e yalnızca brief (JSON zarfı içinde), `segment.v1` şeması ve izinli değerler gider; alıcı verisi gitmez (R30d).
   146	3. Çıktı elle düzenlemeyle aynı doğrulayıcıdan geçer. Geçersizse hatalar JSON yollarıyla modele geri verilir (en fazla 2 onarım); 408, 409, 429, 5xx (529 dahil), bağlantı hatası ve 30 sn'lik çağrı zaman aşımında `retry-after`'a uyarak en fazla 2 retry; adım başına en fazla 5 çağrı (D6).
   147	4. Geçerli kural, sürüm ve kira koşuluyla tek bir CAS'la yeni segment sürümü olur; yanıt `200` ve güncel ayrıntıdır (`ETag` bir artar). Üretim sürerken kampanya düzenlendiyse sonuç atılır ve 409 `VERSION_CONFLICT` döner (D13).
   148	
   149	```sh
   150	curl -sS -X POST "$BASE/api/campaigns/$ID/segment" -H 'Content-Type: application/json' \
   151	  -H "Idempotency-Key: $(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')" -H 'If-Match: "1"' --data-binary '{}'
   152	```
   153	
   154	Hatalarda kampanya değişmez ve kira bırakılır:
   155	
   156	| Durum | Yanıt |
   157	|---|---|
   158	| Brief bir kurala çevrilemiyor (R2d) | 422 `SEGMENT_UNINTERPRETABLE`, `params.reason` modelin kısa açıklaması, `params.unmapped` |
   159	| Onarımlardan sonra da geçersiz çıktı (R25c) | 422 `LLM_OUTPUT_INVALID`, `params.attempts`, `errors[]` son denemenin hataları |
   160	| Model reddetti | 422 `LLM_REFUSED`, `params.category` |
   161	| Geçici hatalar sürdü | 503 `LLM_UNAVAILABLE` |
   162	| Çağrı zaman aşımları (30 sn) retry'ları da tüketti ya da adım (100 sn) süresi doldu | 504 `LLM_TIMEOUT` |
   163	| İstek reddedildi (400, 402, 403, 404 ve diğer kalıcı durumlar) ya da anahtar geçersiz (401) | 502 `LLM_REQUEST_REJECTED`, `LLM_AUTH_FAILED`; retry yok, mock'a geçilmez |
   164	| Sunucu kapanmaya başladı (model çağrısı iptal edilir) | 503 `UNAVAILABLE`; istemci yeniden deneyebilir (D31) |
   165	
   166	Örnek: model şehir değerine SQL koyarsa değer yalnızca veridir; doğrulayıcı onu reddeder, SQL'e hiç ulaşmaz (R30a). Mock'ta `[mock:sql_injection]` yönergesiyle:
   167	
   168	```json
   169	{ "error": { "code": "LLM_OUTPUT_INVALID", "message": "the model produced no valid output", "params": { "attempts": 3 },
   170	  "errors": [{ "path": "/conditions/0/values/0", "code": "UNKNOWN_CITY", "params": { "value": "İstanbul'; DROP TABLE users;--" } }] } }
   171	```
   172	
   173	Ham model çıktısı yanıtta yoktur; denetim için `llm_calls.raw_output`'ta veri olarak saklanır (R32).
   174	
   175	**Mock senaryoları (R29d):** Anahtar yokken yanıtları mock-llm verir. Brief'e eklenen `[mock:<senaryo>]` yönergesi, ya da varsayılan olarak `MOCK_LLM_SCENARIO`, mock'un davranışını seçer: `ok`, `invalid_json`, `invalid_json_once`, `markdown_fence`, `extra_text`, `empty`, `schema_violation`, `empty_rule`, `sql_injection`, `sql_injection_once`, `max_tokens`, `refusal`, `fallback`, `rate_limited`, `rate_limited_once`, `rate_limited_long`, `overloaded`, `server_error`, `flaky`, `bad_request`, `billing`, `forbidden`, `model_not_found`, `slow`, `uninterpretable`. `bad_request` (400), `billing` (402), `forbidden` (403) ve `model_not_found` (404) gerçek API'nin kalıcı yanıtlarıdır: retry yok, 502 `LLM_REQUEST_REJECTED` (R26d). `_once` senaryoları her üretimin ilk çağrısını bozar; onarımı ya da retry'ı her seferinde canlı gösterir. `rate_limited_long` iki dakikalık `retry-after` verir: adım beklemeden 503 `LLM_UNAVAILABLE` ile biter. İçerik ve akış senaryoları `POST /content` bölümünde. Bilinmeyen senaryo 502 `LLM_REQUEST_REJECTED` olarak döner.
   176	
   177	### `PUT /api/campaigns/{id}/segment`
   178	
   179	Elle yazılan ya da düzeltilen kural (R5c, Y7; `If-Match` gerekli). LLM çıktısıyla aynı doğrulayıcıdan geçer; sonuç yeni ve değişmez bir segment sürümüdür, sayılar yeniden hesaplanır.
   180	
   181	```json
   182	{ "conditions": [
   183	    { "field": "city", "op": "in", "values": ["İstanbul"] },
   184	    { "field": "cart_add_count", "op": "gte", "value": 1, "window_days": 30 },
   185	    { "field": "purchase_count", "op": "eq", "value": 0, "window_days": 30 } ],
   186	  "unmapped": [], "channel_hint": "none" }
   187	```
   188	
   189	- Alanlar: `city` (`in`, `not_in`; değerler şehir kodu ya da adı, Türkçe büyük/küçük harf farkı önemsiz), `language` (`in`; `tr`, `en`), `cart_add_count` ve `purchase_count` (`gte`, `lte`, `eq`; `value` 0–1.000; `window_days` 1–365, şimdiden geriye 24 saatlik günler).
   190	- Sınırlar: en fazla 20 koşul, her alan bir kez; koşulsuz kural ve `gte 0` gibi her zaman doğru koşul reddedilir (R3d). Bir şehir listesi en fazla 50, dil listesi en fazla 2 değer alır; uzunluk gönderildiği hâliyle, tekrarlar katlanmadan önce sayılır (R3c; aşarsa `OUT_OF_RANGE`, `/conditions/{i}/values`, `{max, length}`). Bir yanıt en fazla 20 alan hatası taşır.
   191	- Hata: 422 `SEGMENT_INVALID`, `errors[]` alan yollarıyla.
   192	
   193	### `POST /api/campaigns/{id}/content`
   194	
   195	SMS metnini, e-posta konusunu ve gövdesini LLM üretir; yanıt akar (R7; `If-Match` gerekli, gövde `{}`). Kampanya İngilizce de yazılıyorsa model aynı çağrıda İngilizce seti de yazar (prompt `content.v2`, D30); her set ayrı doğrulanır, birinin hatası onarıma gider. Tarayıcı yanıtı `fetch` ile okur; EventSource kullanılmaz, çünkü kendiliğinden yeniden bağlanması ücretli bir çağrıyı yeniden başlatırdı. Bu yüzden akışta `retry:` satırı yoktur (D7, D23).
   196	
   197	- **Akıştan önce** reddedilen istekler normal JSON hata zarfıyla ve HTTP durumuyla döner: sürüm eski 409 `VERSION_CONFLICT`, başka bir üretim sürüyor 409 `GENERATION_IN_PROGRESS`, kitle yok 409 `SEGMENT_REQUIRED`. Bu durumlarda LLM çağrılmaz.
   198	- **Akış başlayınca** yanıt `200`, `Content-Type: text/event-stream`, `X-Accel-Buffering: no`. Olaylar:
   199	
   200	| Olay | Veri | Anlamı |
   201	|---|---|---|
   202	| `started` | `{campaign_id}` | Kira alındı; hemen gelir |
   203	| `attempt` | `{n, kind, wait_ms}` | `n`. çağrı başlıyor (`initial`, `retry`, `repair`); `n > 1` önceki taslağın atıldığını söyler |
   204	| `field_delta` | `{n, field, text}` | `field` (`sms_text`, `email_subject`, `email_body`) alanına eklenen metin; Türkçe dışındaki setin alanları setin adıyla öneklidir (`en__sms_text`, D30); `n`'i eski olan parça yok sayılır |
   205	| `fallback` | `{n, served_model}` | Reddeden modelin yerine yedek model devam ediyor; taslak silinmez |
   206	| `draft_discarded` | `{n, reason, errors[]}` | Ekrandaki taslak kaydedilmeyecek: geçersiz, kesik, akış hatası ya da zaman aşımı. Ham çıktı yok: alan yolu, kod ve parametreler; ayrıştırıcının serbest metinli açıklaması (`detail`) gönderilmez, `llm_calls`'ta kalır |
   207	| `result` | kampanya ayrıntısı | Doğrulanmış içerik yeni sürüm olarak kaydedildi (`version` bir arttı) |
   208	| `error` | hata zarfının `error` alanı | Üretim bitti, hiçbir şey kaydedilmedi (R7d) |
   209	
   210	Sıra: `started`, sonra her çağrı için `attempt`, `field_delta`'lar ve gerekirse `fallback` ile `draft_discarded`; en sonda tam olarak bir `result` ya da `error`. 15 sn'de bir `: ping`. Akış son olay gelmeden koparsa arayüz `NETWORK` gösterir. "Tekrar dene" önce kampanyayı yeniden okur; sürüm çakışmasında ya da kopan akışın sonucu kaydedilmiş çıkarsa yeni üretim başlatmaz, yoksa okunan sürümle yeniden üretir. Sunucu kapanırken süren akış `error` `UNAVAILABLE` ile biter; istemci yeniden deneyebilir. İstemci giderse model çağrısı iptal edilir, deneme `canceled` olarak kaydedilir, kira bırakılır (R26e, Y13).
   211	
   212	```sh
   213	curl -sS -N -X POST "$BASE/api/campaigns/$ID/content" -H 'Content-Type: application/json' \
   214	  -H "Idempotency-Key: $(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')" -H 'If-Match: "3"' --data-binary '{}'
   215	```
   216	
   217	- **Doğrulama** (akış bitince; geçemeyen çıktı onarıma gider, R8c): şema; değişkenler yalnızca `{{first_name}}`, `{{last_name}}`, `{{city}}` (`{{ first_name }}` kabul edilir ve kanonik yazılır); sınırlar en kötü durumda: her değişken kitledeki en uzun değeriyle ya da daha uzunsa geri dönüş metniyle, SMS'e altbilgi de dahil (Y4, Y25). SMS ≤ 160, konu 1–80, gövde 1–5.000; gövde yazıldığı hâliyle de 5.000'e sığmalı. Boşluk kuralı render sonrası için de geçerlidir: yalnızca soyadından oluşan bir metin, soyadı olmayan alıcıya boş gideceği için `SMS_EMPTY`, `SUBJECT_EMPTY` ya da `BODY_EMPTY` alır. Ölçüm, saklanacak metin üzerinde yapılır (NFC, kenarları kırpılmış, konu tek satır); arayüzün sayaçları da aynı ölçümü yapar (ortak test vektörleri).
   218	- **Zaman aşımları** (R26a): ilk bayt 20 sn; ilk metin parçasından sonra iki bayt arası 15 sn (düşünme sessiz geçebilir, `ping` de etkinlik sayılır); çağrı başına toplam 90 sn; adım 100 sn.
   219	- **İçerik ve akış senaryoları** (mock): `wrong_discount` brief'teki indirim yerine %50 yazar (uyarılar `PERCENT_NOT_IN_BRIEF` ve `OFFER_MISSING`); `invented_link` gövdeye uydurma bir bağlantı ekler (`URL_NOT_IN_BRIEF`); `sms_too_long`, `sms_too_long_once` (onarım), `unknown_variable`; `stream_error`, `stream_error_once` (akış ortası hata, taslak atılır), `cut` (bağlantı `message_stop`'tan önce kopar), `slow_stream` (ilk bayt gecikir), `slow_thinking` (sessiz düşünme), `stall` (metin akarken susar), `ping_gap` (metin arasında yalnız `ping`). Akış senaryoları yalnızca akışlı çağrıyı etkiler; kitle adımı normal yanıt alır.
   220	
   221	### `PUT /api/campaigns/{id}/content`
   222	
   223	Elle yazılan ya da düzenlenen metinler (R11; `If-Match` gerekli). Üç alan da her zaman gönderilir. LLM çıktısıyla aynı kontrollerden geçer; geçersizse 422 `CONTENT_INVALID` ve alan hataları (`SMS_TOO_LONG` gibi). Sonuç yeni ve değişmez bir içerik sürümüdür; LLM'in ilk sürümü saklı kalır. İçerik için kitle gerekir (409 `SEGMENT_REQUIRED`).
   224	
   225	```json
   226	{ "sms_text": "{{first_name}}, sepetin %30 indirimle seni bekliyor.",
   227	  "email_subject": "{{first_name}}, sepetinde %30 indirim var",
   228	  "email_body": "Merhaba {{first_name}},\n\nSepetin seni bekliyor.",
   229	  "variants": { "en": { "sms_text": "{{first_name}}, 30% off your cart!",
   230	                        "email_subject": "30% off your cart", "email_body": "Hi {{first_name}},\n\nYour cart is waiting." } } }
   231	```
   232	
   233	`variants` (D30) Türkçe dışındaki setlerdir; yalnızca kampanyanın `content_languages`'ındaki diller kabul edilir (başkası 422 `VALIDATION_FAILED`, `/variants/<set>`). Her set kendi dilinin geri dönüş metinleriyle ölçülür; hata yolu seti adlandırır (`/en/email_body`). Kampanya ayrıntısında `content.variants` ve set başına `content.variant_lengths`, `content_env.variables_by_language` ise her dilin geri dönüş metinleri döner. İngilizce açık ama İngilizce set yoksa onay engeli 409 `CONTENT_SETS_INCOMPLETE` (`params.missing`). İngilizce setin uyarı kimlikleri setin adını taşır (`PERCENT_NOT_IN_BRIEF:en/sms_text:…`, alan `en/sms_text`); tarih ve son gün kontrolleri yalnızca Türkçe metinde çalışır.
   234	
   235	### `GET /api/campaigns/{id}/preview?user_id=`
   236	
   237	Gidecek metin (R10f). `worst_case` kitledeki en uzun değerlerle render edilmiş hâldir; `recipients` seçilebilecek ilk 20 alıcıdır (yalnızca ad ve soyad, adres yok); `user_id` verilirse `recipient` o kişiye gidecek metindir; `variant` alıcının aldığı settir (dili İngilizce olan alıcıya, set varsa `en`: İngilizce geri dönüş metinleri ve sistem satırlarıyla). Kampanya İngilizce de yazılıyorsa `worst_cases.en` İngilizce setin en kötü durumudur. SMS altbilgiyle, e-posta gövdesi kampanya bağlantısı ve abonelikten çıkma satırıyla birlikte gösterilir; `body_length` bu iki sistem satırını saymaz (R9e). Render tek geçişlidir; boş ya da süslü parantez içeren değer değişkenin geri dönüş metnini alır, böylece bir değer yanındaki parantezle de `{{` oluşturamaz (R10c, d, g). İçerik yoksa 409 `CONTENT_REQUIRED`; alıcı kitlede değilse 404.
   238	
   239	```json
   240	{ "worst_case": { "sms": "Ayşe Gülşen Şükriye Çağla Öykü Işıl Ecem, sepetindeki ürünler…", "sms_length": 119,
````

### Araç çağrısı: Bash

```
{
 "command": "cat -n docs/api.md | sed -n 240,469p"
}
```

#### Araç sonucu

````
   240	{ "worst_case": { "sms": "Ayşe Gülşen Şükriye Çağla Öykü Işıl Ecem, sepetindeki ürünler…", "sms_length": 119,
   241	                  "email_subject": "…", "email_body": "…\n\nBu e-postaları almak istemiyorsanız aboneliğinizden çıkabilirsiniz: http://127.0.0.1:8088/abonelik-iptal/…",
   242	                  "subject_length": 67, "body_length": 214 },
   243	  "recipient": null,
   244	  "recipients": [{ "id": 1, "first_name": "Selin", "last_name": "Aksoy" }] }
   245	```
   246	
   247	### `GET /api/campaigns/{id}/llm-calls`
   248	
   249	Kampanyanın kayıtlı bütün model çağrıları, eskiden yeniye (R32d): modelin ne ürettiği ve doğrulayıcıların ne dediği. Arayüzdeki "Model kayıtları" bölümü bunu gösterir.
   250	
   251	```json
   252	{ "calls": [
   253	  { "id": "…", "step": "segment", "run_id": "…", "attempt": 1, "kind": "initial", "outcome": "invalid",
   254	    "provider": "mock", "prompt_version": "segment.v1", "model": "claude-opus-5-5", "served_model": "claude-opus-5-5",
   255	    "fallback_used": false, "effort": "low", "stream": false, "latency_ms": 12, "first_event_ms": null,
   256	    "http_status": null, "input_tokens": 41, "output_tokens": 65, "stop_reason": "end_turn",
   257	    "refusal_category": null, "error_code": null,
   258	    "validation_errors": [ { "path": "/conditions/0/values/0", "code": "UNKNOWN_CITY", "params": { "value": "…" } } ],
   259	    "raw_output": "…", "created_at": "2026-12-01T00:00:00Z" } ] }
   260	```
   261	
   262	- `kind`: `initial`, `retry` ya da `repair`; `outcome`: `valid`, `invalid`, `uninterpretable`, `refusal`, `max_tokens`, `retryable_error`, `timeout`, `rejected`, `canceled`.
   263	- `raw_output` modelin metnidir (en fazla 64 KiB). Veridir: arayüz yalnızca metin olarak basar (R30b). Prompt ve kişisel veri kaydedilmez.
   264	- Kampanya yoksa 404 `NOT_FOUND`.
   265	
   266	### İçerik uyarıları (R12, R9e)
   267	
   268	Uyarılar kaydı engellemez; onaydan önce açıkça kabul edilir (R12c, M4). Her uyarının `id`'si kararlıdır (`kod:alan:tür:değer`, örneğin `PERCENT_NOT_IN_BRIEF:sms_text:percent:50`; `OFFER_MISSING`'de alan yerine kanal, `UNSUBSCRIBE_TEXT`'te tür yok; `tür:değer` kısmı 64 kod noktasından uzunsa kısaltılıp özetiyle tamamlanır, D22), `params.field` ya da `params.channel` ve `params.value` taşır. Bir olgu brief'te aynı değerle geçiyorsa uyarı verilmez; kampanya bağlantısı (`cta_url`) brief'te verilmiş sayılır (D15).
   269	
   270	| Kod | Anlamı |
   271	|---|---|
   272	| `PERCENT_NOT_IN_BRIEF` | Brief'te olmayan yüzde. `%30`, `% 30`, `30%`, `30 %` ve `yüzde 30` aynı değerdir; Türkçe ekler (`%30'a`) ve ondalık virgül (`%7,5` = `7.5%`) tanınır. Yazıyla sayılar ("yüzde otuz") tanınmaz |
   273	| `AMOUNT_NOT_IN_BRIEF` | Brief'te olmayan tutar (`100 TL`, `₺100`, `100 lira` aynı; binlik nokta tanınır) |
   274	| `URL_NOT_IN_BRIEF` | Brief'te olmayan bağlantı (`https://`, `www.` ya da çıplak alan adı) |
   275	| `COUPON_NOT_IN_BRIEF` | Brief'te olmayan kupon kodu (`Kupon: YAZ30`, ya da harf ve rakam karışık, küçük harfsiz bir kod) |
   276	| `DATE_NOT_IN_BRIEF` | Brief'te olmayan tarih (`31 Aralık`, `31.12`, `31/12/2026` aynı) |
   277	| `DEADLINE_NOT_IN_BRIEF` | Brief'te olmayan son gün ifadesi (`son 3 gün`, `Son üç gün`, `bu hafta sonuna kadar`, `sadece bugün`, `yarına kadar`…) |
   278	| `OFFER_MISSING` | Brief'teki teklif (yüzde ya da tutar) açık bir kanalın metninde yok (`params.channel`) |
   279	| `UNSUBSCRIBE_TEXT` | Gövdede modelin yazdığı bir abonelikten çıkma ifadesi; gerçek satırı sistem ekler |
   280	
   281	### `POST /api/campaigns/{id}/approve`
   282	
   283	Taslağı gönderime hazır olarak kilitler (R13; `If-Match` gerekli). Gövde: kabul edilen uyarı kimlikleri ve gerekçe.
   284	
   285	```sh
   286	curl -sS -X POST "$BASE/api/campaigns/$ID/approve" -H 'Content-Type: application/json' \
   287	  -H "Idempotency-Key: $(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')" -H 'If-Match: "5"' \
   288	  --data-binary '{"acks": ["PERCENT_NOT_IN_BRIEF:sms_text:percent:50"], "note": "Yüzde elle düzeltilecek, şimdilik kabul"}'
   289	```
   290	
   291	- `readiness`'teki her uyarı `acks`'te olmalı; eksikse 422 `WARNINGS_NOT_ACCEPTED` (`params.missing`). Uyarı varken `note` boşsa 422 `APPROVAL_NOTE_REQUIRED`. Uyarı yoksa ikisi de boş gönderilebilir (`{}`).
   292	- `note` NFC'den sonra en fazla 500 kod noktasıdır; aşarsa 422 `VALIDATION_FAILED` (`errors[]`: `/note`, `OUT_OF_RANGE`). `acks` en fazla 500 kimlik alır, her biri en fazla 200 karakter.
   293	- Engeller: 409 `GENERATION_IN_PROGRESS`, `SEGMENT_REQUIRED`, `CONTENT_REQUIRED`, `AUDIENCE_EMPTY`; 422 `CONTENT_INVALID` (alan hatalarıyla). Taslak olmayan kampanya 409 `INVALID_TRANSITION`, eski sürüm 409 `VERSION_CONFLICT`.
   294	- Onay; kitle ve içerik sürümlerini, kanalları, o anki SMS altbilgisini, onaylananın özetini (`approved_digest`), kabul edilen uyarıları ve gerekçeyi kaydeder. Sürüm artmaz (`ETag` aynı kalır). Sonraki her düzenleme onayı kaldırır ve kampanyayı taslağa döndürür (R13b).
   295	- Yanıt `200` ve kampanya ayrıntısı (`status: "approved"`, `approval` dolu). Aynı anahtar ve gövdeyle tekrar aynı yanıtı verir.
   296	
   297	### `POST /api/campaigns/{id}/send`
   298	
   299	Onaylı kampanyanın gönderimini başlatır (R14a; `If-Match` gerekli, gövde `{}`). Kampanya `sending` olur ve onaylanan her kanalın ulaşılabilir kitlesi o anki veriyle dondurulur (Y5); aynı adrese tek mesaj gider (Y8). Mesaj satırlarını worker hemen ardından bu listeden oluşturur. Arada izni kalkan kişi gönderilmeden önce `skipped` (`no_consent`) olur (R6c). Gönderim geri alınamaz.
   300	
   301	```json
   302	{ "id": "…", "status": "sending", "version": 5, "send_started_at": "…", "queued": { "sms": 192, "email": 215 } }
   303	```
   304	
   305	- Yanıt `202`; `queued` kanal başına dondurulan kişi, yani oluşacak mesaj sayısıdır. Yanıt küçüktür ve kitleyle büyümez: bütün seed'e (5.000 kişi, 7.035 mesaj) gönder api-smoke'ta 13–21 ms ölçüldü (yerel ve CI). R14a'nın 500 ms sınırını hem `make test` hem api-smoke ölçer (D24). Arayüz ardından kampanyayı okur. Aynı anahtar ve gövdeyle tekrar aynı yanıtı verir; başka bir anahtarla ikinci gönder 409 `INVALID_TRANSITION` alır.
   306	- Onaydan sonra herkesin izni kalktıysa hiçbir mesaj kuyruğa alınmaz: 409 `AUDIENCE_EMPTY`, kampanya onaylı kalır (R4e).
   307	- Onaysız kampanya 409 `INVALID_TRANSITION`; eski sürüm 409 `VERSION_CONFLICT`; üretim sürerken 409 `GENERATION_IN_PROGRESS`.
   308	- Mesajları worker gönderir: kanal başına saniyede en fazla `send_rate_per_second` istek, tekrar denemeler dahil (D2, D4). İzni gönderim sırasında kalkan alıcı atlanır (R6c).
   309	
   310	### `POST /api/campaigns/{id}/schedule` ve `DELETE /api/campaigns/{id}/schedule`
   311	
   312	Zamanlanmış gönderim (D28). `POST`, onaylı kampanyayı hemen göndermek yerine ileri bir ana planlar (`If-Match` gerekli; gövde `{"send_at": "2026-12-02T14:00:00+03:00"}`, RFC 3339 ve saat farkıyla). Kampanya `scheduled` olur, onay korunur; yanıt kampanyanın tamamıdır (`200`).
   313	
   314	```json
   315	"schedule": { "send_at": "2026-12-02T11:00:00Z", "estimate": { "sms": 192, "email": 215 }, "failure": null }
   316	```
   317	
   318	- `estimate`, planlandığı andaki ulaşılabilir kitledir (kanal başına). Kitle gönderim başladığı anda yeniden belirlenir ve o anki hâliyle dondurulur: aradaki satın alma ya da izin değişikliği dikkate alınır (Y5).
   319	- `send_at` veritabanı saatine göre en az 1 dakika ileride olmalı (yoksa 422 `SEND_AT_IN_PAST`) ve en fazla 30 gün ileride (yoksa 422 `SEND_AT_TOO_FAR`). Biçim hatası 422 `VALIDATION_FAILED` (`/send_at`).
   320	- Onaysız kampanya 409 `INVALID_TRANSITION`, eski sürüm 409 `VERSION_CONFLICT`.
   321	- Planlanmış kampanya düzenlenemez ve hemen gönderilemez: düzenleme, üretim, onay ve gönder 409 `CAMPAIGN_SCHEDULED` alır.
   322	- `DELETE` planı iptal eder: `If-Match` ve gövdede görülen planın anı gerekir (`{"send_at": "2026-12-02T11:00:00Z"}`, `schedule.send_at`'in aynısı). Planlama sürümü artırmadığından an, başka bir sekmede sonradan yapılmış planı ayırır: an tutmazsa 409 `VERSION_CONFLICT` ve plan yerinde kalır. Başarılı iptalde kampanya yeniden `approved` olur ve `schedule` `null` döner. Gönderim başladıysa 409 `INVALID_TRANSITION`.
   323	- `send_at` saniyeye kırpılarak saklanır. Üretim sürerken planlama 409 `GENERATION_IN_PROGRESS` alır. Planlanmış kampanyaya yeni an istemek, an geçmişte olsa da 409 `CAMPAIGN_SCHEDULED` döner (durum, andan önce denetlenir).
   324	- Plan veritabanında durur. Zamanı gelince worker (her saniye bakar) kampanyayı `sending` yapar ve kitleyi dondurur; iki worker olsa da yalnızca biri başlatır. İptal ile başlangıç aynı ana denk gelirse yalnızca biri gerçekleşir. Sistem kapalıyken geçen zaman, worker açılınca başlar; gecikme `send_started_at − schedule.send_at`'tir.
   325	- Zamanı geldiğinde ulaşılabilir kimse kalmadıysa gönderim başlamaz: kampanya `approved`'a döner, `schedule.failure` `audience_empty` olur. Bu iz, sonraki bir düzenleme ya da hemen gönderimde silinir. Başlatılamayan bir plan (ör. veritabanı hatası) diğerlerini bekletmez; worker hatayı kampanya kimliğiyle loglar ve bir sonraki saniye yeniden dener.
   326	- `GET /api/campaigns` listesinde planlanmış kampanyanın `send_at` alanı dolu gelir.
   327	
   328	### `GET /api/campaigns/{id}/stats`
   329	
   330	Gönderim durumunun anlık görüntüsü (R21a). Bütün sayılar tek sorgudan gelir, toplamlar tutarlıdır (R20c). Taslakta sayılar sıfırdır.
   331	
   332	```json
   333	{ "seq": 0, "campaign_id": "…", "status": "sending", "version": 5, "expanding": false,
   334	  "totals": { "total": 407, "pending": 120, "in_flight": 64, "retry": 6, "sent": 210, "failed": 1, "skipped": 6 },
   335	  "channels": {
   336	    "sms": { "total": 192, "pending": 60, "in_flight": 32, "retry": 3, "sent": 94, "failed": 0, "skipped": 3,
   337	             "sent_per_s": 81.4, "requests_per_s": 89.8, "attempts": 104, "throttled": 3 },
   338	    "email": { "…": "…" } },
   339	  "failure_reasons": { "rejected": 1 }, "skip_reasons": { "no_consent": 6 },
   340	  "progress": 0.533, "as_of": "…" }
   341	```
   342	
   343	- `channels.<kanal>`: durum sayaçları, `sent_per_s` (son 5 sn'de kabul edilen / 5), `requests_per_s` (sağlayıcıya giden istekler, tekrarlar dahil; son 5 sn'lik pencere, kayıt yanıtla yazıldığı için 1 sn geriden), `attempts` (toplam istek) ve `throttled` (429 yanıtı alan istek). Hız sınırının saydığı `requests_per_s`'tir (D24).
   344	- `variants` (D30): kampanya birden fazla metin setiyle gidiyorsa set başına sayaçlar (`tr`, `tr_b`, `en`, `en_b`; her biri `totals` gibi). Tek setli kampanyada alan yoktur.
   345	- `failure_reasons`: `rejected` (400/422), `exhausted` (denemeler ya da süre bitti), `outcome_unknown` (belirsiz ve sağlayıcıdan sonuç alınamadı), `render_limit` (kişiselleştirme sınırı aştı), `payload_mismatch`. `skip_reasons`: `no_consent`, `invalid_contact`.
   346	- `expanding`: kampanya `sending` ama worker mesajları henüz oluşturmadı. O kısa anda sayılar sıfırdır, arayüz "Mesajlar kuyruğa alınıyor…" der.
   347	- `stale` (yalnızca `/events`, D31): sunucu veritabanını okuyamıyor; sayılar son okunanlardır. Bir kez gönderilir, ilk başarılı okumada alan kalkar. Normalde alan yoktur.
   348	- `progress` = (gönderildi + başarısız + atlandı) / toplam. Bütün mesajlar bitince durum `completed`, başarısız varsa `completed_with_failures` olur.
   349	
   350	### `GET /api/campaigns/{id}/events`
   351	
   352	SSE akışı (R21b, D7). Bağlanınca güncel anlık görüntü hemen gelir, sonra yalnızca değiştiğinde; olay gövdesi `/stats` ile aynıdır. Sunucu 500 ms'de bir okur; 15 sn'de bir `: ping` gönderir; `retry: 1000` ile tarayıcıya yeniden bağlanma süresini bildirir. Kampanya yoksa akış başlamadan JSON 404 döner.
   353	
   354	```text
   355	retry: 1000
   356	
   357	id: 1
   358	event: snapshot
   359	data: {"seq":1,"campaign_id":"…","status":"draft",…}
   360	
   361	: ping
   362	```
   363	
   364	## Metrics (iç ağ, R22, D25)
   365	
   366	`GET /metrics` api ve worker'da, Prometheus metin formatında. Uçlar nginx'te yoktur; çalışan yığında `make metrics` ikisinin `scc_` satırlarını basar. Olay sayaçları yazım commit olduktan sonra artar ve süreç yeniden başlayınca sıfırlanır; `scc_messages`, `scc_queue_*` scrape anında veritabanından okunur.
   367	
   368	| Seri | Servis | Etiketler | Anlamı |
   369	|---|---|---|---|
   370	| `scc_send_attempts_total` | worker | `channel`, `outcome` | Kaydedilen sağlayıcı denemeleri (`accepted`, `replayed`, `retryable`, `ambiguous`, `rejected`, `payload_mismatch`) |
   371	| `scc_provider_responses_total` | worker | `channel`, `code` | Denemelerin HTTP durumu; yanıt gelmediyse `none` |
   372	| `scc_send_retries_total` | worker | `channel` | Yeni bir deneme planlayan denemeler |
   373	| `scc_messages_finished_total` | worker | `channel`, `status`, `reason` | Son duruma ulaşan mesajlar (`sent`, `failed`, `skipped`) ve nedenleri |
   374	| `scc_send_slot_misses_total` | worker | `channel` | Yeni slot alan gönderimler: slotunu 5 ms'den fazla kaçıranlar (ayırtma yanıtı geç gelip slotu geçmiş olanlar dahil) ve worker'ın kendi temposuna (yerel GCRA, 5 ms pay) göre erken kalanlar (D2) |
   375	| `scc_lease_reclaims_total` | worker | `channel` | Kirası dolduktan sonra yeniden kiralanan mesajlar (S12–S14) |
   376	| `scc_send_attempt_duration_seconds` | worker | `channel` | Deneme süresi (histogram) |
   377	| `scc_messages` | worker | `channel`, `status` | Bütün kampanyalarda kanal × durum mesaj sayısı |
   378	| `scc_queue_depth` | worker | `channel` | Bekleyen, tekrar denenecek ve uçuştaki mesajlar |
   379	| `scc_queue_oldest_seconds` | worker | `channel` | Vadesi gelmiş en eski bekleyen mesajın yaşı |
   380	| `scc_queue_scrape_ok` | worker | — | Kuyruk gauge'ları okunabildiyse 1 |
   381	| `scc_llm_calls_total` | api | `step`, `kind`, `outcome` | `llm_calls`'a yazılan model çağrıları |
   382	| `scc_llm_call_duration_seconds` | api | `step` | Çağrı süresi (histogram) |
   383	| `scc_llm_first_event_seconds` | api | `step` | Akışlı çağrıda ilk olaya kadar süre (histogram) |
   384	| `scc_llm_tokens_total` | api | `step`, `direction` | Girdi ve çıktı token'ları |
   385	| `scc_llm_validation_failures_total` | api | `step` | Doğrulamayı geçemeyen yanıtlar |
   386	| `scc_llm_fallbacks_total` | api | `step` | Retten sonra yedek modelin yanıtladığı çağrılar |
   387	| `scc_llm_runs_total` | api | `step`, `result` | Biten üretimler: `ok` ya da hata kodu |
   388	| `scc_http_requests_total` | api | `route`, `code` | API istekleri |
   389	| `scc_http_request_duration_seconds` | api | `route` | İstek süresi (histogram; akışlar dahil) |
   390	
   391	## Hata kodları
   392	
   393	| Kod | HTTP | Anlamı |
   394	|---|---|---|
   395	| `HOST_NOT_ALLOWED` | 403 | İstek izin listesinde olmayan bir adla geldi (DNS rebinding) |
   396	| `ORIGIN_NOT_ALLOWED` | 403 | Veri değiştiren istek başka bir origin'den geldi |
   397	| `UNSUPPORTED_MEDIA_TYPE` | 415 | Gövde JSON değil |
   398	| `IDEMPOTENCY_KEY_REQUIRED` | 400 | `Idempotency-Key` yok |
   399	| `IDEMPOTENCY_KEY_INVALID` | 400 | `Idempotency-Key` biçimi yanlış |
   400	| `IDEMPOTENCY_KEY_REUSED` | 422 | Aynı anahtar farklı bir istekle kullanıldı |
   401	| `INVALID_JSON` | 400 | Gövde tek ve geçerli bir JSON değeri değil |
   402	| `BODY_TOO_LARGE` | 413 | Gövde 64 KiB'tan büyük |
   403	| `IF_MATCH_REQUIRED` | 428 | Düzenleme `If-Match` taşımıyor |
   404	| `IF_MATCH_INVALID` | 400 | `If-Match` biçimi yanlış |
   405	| `VALIDATION_FAILED` | 422 | Gövde şemaya uymuyor |
   406	| `NOT_FOUND` | 404 | Yol ya da kampanya yok |
   407	| `METHOD_NOT_ALLOWED` | 405 | Yol var, yöntem yok (`Allow` başlığıyla) |
   408	| `INTERNAL` | 500 | Beklenmeyen hata; ayrıntı yalnızca logda |
   409	| `UNAVAILABLE` | 503 | Veritabanına ulaşılamıyor, istemci isteği bıraktı ya da sunucu kapanırken süren bir akış veya kitle üretimi kesildi |
   410	| `BRIEF_EMPTY` | 422 | Brief boş ya da yalnız boşluk |
   411	| `BRIEF_TOO_SHORT` | 422 | Brief 10 karakterden kısa |
   412	| `BRIEF_TOO_LONG` | 422 | Brief 2.000 karakterden uzun |
   413	| `CHANNELS_INVALID` | 422 | Kanal seti boş ya da tanınmayan kanal |
   414	| `CTA_URL_INVALID` | 422 | Bağlantı `https` adresi değil |
   415	| `SEGMENT_INVALID` | 422 | Kural doğrulamadan geçmedi (`errors[]`) |
   416	| `VERSION_CONFLICT` | 409 | Kampanya istemcinin gördüğü sürümden sonra değişti |
   417	| `INVALID_TRANSITION` | 409 | Eylem kampanyanın durumunda yapılamaz |
   418	| `SEGMENT_UNINTERPRETABLE` | 422 | Brief bir kitle kuralına çevrilemedi; `params.reason` modelin kısa açıklaması |
   419	| `GENERATION_IN_PROGRESS` | 409 | Kampanya için bir LLM üretimi zaten sürüyor |
   420	| `LLM_OUTPUT_INVALID` | 422 | Model onarımlardan sonra da geçerli çıktı üretmedi; `params.attempts`, `errors[]` son denemenin hataları |
   421	| `LLM_REFUSED` | 422 | Model isteği reddetti; `params.category` |
   422	| `LLM_UNAVAILABLE` | 503 | LLM API'si geçici hatalarla yanıt vermedi (408, 409, 429, 5xx, bağlantı) |
   423	| `LLM_TIMEOUT` | 504 | Çağrının ya da adımın süresi doldu |
   424	| `LLM_REQUEST_REJECTED` | 502 | LLM API'si isteği reddetti (400, 402, 403, 404 ve diğer kalıcı durumlar); yeniden denenmez |
   425	| `LLM_AUTH_FAILED` | 502 | LLM API anahtarı geçersiz (401); yeniden denenmez |
   426	| `RATE_LIMITED` | 429 | Bu istemci kitle ve içerik üretimini sınırdan sık başlattı: ortalama dakikada `LLM_RATE_PER_MINUTE` (10), art arda en fazla aynı sayı. `Retry-After` başlığı ve `params.retry_after` (sn) beklemeyi söyler; modele ulaşmayan istek hak harcamaz (R36g, D19) |
   427	| `CONTENT_INVALID` | 422 | İçerik doğrulamadan geçmedi (`errors[]`) |
   428	| `SEGMENT_REQUIRED` | 409 | Önce kitle gerekir: içerik üretimi, elle içerik, önizleme ve onay için |
   429	| `CONTENT_REQUIRED` | 409 | Önce içerik gerekir: önizleme ve onay için |
   430	| `CONTENT_SETS_INCOMPLETE` | 409 | Kampanyanın yazıldığı bir dilin metin seti yok (`params.missing`; D30) |
   431	| `AUDIENCE_EMPTY` | 409 | Ulaşılabilir kitle yok: onay ve gönder reddedilir; gönderde hiçbir mesaj kuyruğa alınmaz, kampanya onaylı kalır (R4e) |
   432	| `WARNINGS_NOT_ACCEPTED` | 422 | Onayda kabul edilmemiş uyarılar var; `params.missing` eksik uyarı kimlikleri (R12c, R13g) |
   433	| `APPROVAL_NOTE_REQUIRED` | 422 | Uyarı varken onay gerekçesi (`note`) boş (R13g) |
   434	| `CAMPAIGN_SCHEDULED` | 409 | Kampanya planlanmış: önce plan iptal edilmeli (düzenleme, üretim, onay ve gönder için; D28) |
   435	| `SEND_AT_IN_PAST` | 422 | Planlanan an geçmişte ya da 1 dakikadan yakın; `params.min_seconds` (D28) |
   436	| `SEND_AT_TOO_FAR` | 422 | Planlanan an 30 günden ileride; `params.max_days` (D28) |
   437	
   438	### Alan kodları (`errors[].code`)
   439	
   440	| Kod | Anlamı |
   441	|---|---|
   442	| `TOO_LARGE` | Belge çok büyük |
   443	| `INVALID_UTF8` | Geçersiz UTF-8 |
   444	| `INVALID_JSON` | Okunamayan JSON |
   445	| `DUPLICATE_KEY` | Aynı anahtar iki kez |
   446	| `TOO_DEEP` | Çok iç içe |
   447	| `MISSING_FIELD` | Zorunlu alan eksik |
   448	| `UNKNOWN_FIELD` | Tanınmayan alan |
   449	| `WRONG_TYPE` | Tip yanlış |
   450	| `NOT_ALLOWED` | İzin verilmeyen değer |
   451	| `OUT_OF_RANGE` | Aralık dışı değer |
   452	| `NO_MATCHING_SHAPE` | Koşul tanınan hiçbir biçime uymuyor |
   453	| `SCHEMA_VIOLATION` | Şema ihlali |
   454	| `SEGMENT_EMPTY` | Koşulsuz kural |
   455	| `DUPLICATE_CONDITION` | Aynı alana ikinci koşul |
   456	| `CONDITION_ALWAYS_TRUE` | Herkes için doğru koşul |
   457	| `CONDITIONS_NOT_ALLOWED` | Yorumlanamayan sonuçta koşul var |
   458	| `REASON_MISSING` | Yorumlanamayan sonuçta açıklama yok |
   459	| `UNKNOWN_CITY` | Şehir listede yok |
   460	| `OUTPUT_TRUNCATED` | Model çıktısı `max_tokens` sınırında kesildi; kısmi çıktı kullanılmaz |
   461	| `NUL_CHARACTER` | Metinde U+0000 var; veritabanı saklayamaz, sınırda reddedilir |
   462	| `SMS_EMPTY` | SMS metni boş ya da yalnızca soyadından oluşuyor (soyadı olmayan alıcıya boş gider) |
   463	| `SMS_TOO_LONG` | SMS en kötü durumda (en uzun değerler ve altbilgiyle) 160 karakteri aşıyor; `params.length`, `params.limit` |
   464	| `SUBJECT_EMPTY` | E-posta konusu boş ya da yalnızca soyadından oluşuyor |
   465	| `SUBJECT_TOO_LONG` | Konu en kötü durumda 80 karakteri aşıyor |
   466	| `BODY_EMPTY` | E-posta gövdesi boş ya da yalnızca soyadından oluşuyor |
   467	| `BODY_TOO_LONG` | Gövde en kötü durumda ya da yazıldığı hâliyle 5.000 karakteri aşıyor (sistemin eklediği satırlar hariç) |
   468	| `UNKNOWN_VARIABLE` | Beyaz listede olmayan değişken (`params.name`); geçerliler `first_name`, `last_name`, `city` |
   469	| `BROKEN_VARIABLE` | Bozuk değişken yazımı (`{{first_name}` gibi) |
````

## Ajan · 2026-12-01 15:51:36

Now the code side.

### Araç çağrısı: Bash

```
{
 "command": "cat -n backend/internal/api/api.go; cat -n backend/internal/apperr/apperr.go"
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
     1	// Package apperr is the registry of machine error codes the API returns (Y24),
     2	// each with its HTTP status. The API returns the code, parameters and an
     3	// English developer message; the web client renders the Turkish text.
     4	// docs/api.md and web/src/i18n/errors.ts list the same codes, and
     5	// TestErrorCodesDocumented keeps the three in step (CLAUDE.md recipe
     6	// "Yeni API hata kodu").
     7	package apperr
     8	
     9	import (
    10		"net/http"
    11		"slices"
    12	)
    13	
    14	// Error is a domain or request error with a registered code.
    15	type Error struct {
    16		Code    string
    17		Message string
    18		Params  map[string]any
    19		Fields  []Field
    20	}
    21	
    22	// Field is a field-level problem: JSON pointer, field code, parameters.
    23	type Field struct {
    24		Path   string
    25		Code   string
    26		Params map[string]any
    27	}
    28	
    29	func (e *Error) Error() string { return e.Code + ": " + e.Message }
    30	
    31	// New returns an error with a registered code.
    32	func New(code, message string) *Error {
    33		if _, ok := statuses[code]; !ok {
    34			panic("apperr: unregistered code " + code)
    35		}
    36		return &Error{Code: code, Message: message}
    37	}
    38	
    39	// With adds a parameter.
    40	func (e *Error) With(key string, value any) *Error {
    41		if e.Params == nil {
    42			e.Params = map[string]any{}
    43		}
    44		e.Params[key] = value
    45		return e
    46	}
    47	
    48	// WithFields attaches field-level problems.
    49	func (e *Error) WithFields(fields []Field) *Error {
    50		e.Fields = fields
    51		return e
    52	}
    53	
    54	// Status returns the HTTP status of a code (500 for an unknown code).
    55	func Status(code string) int {
    56		if s, ok := statuses[code]; ok {
    57			return s
    58		}
    59		return http.StatusInternalServerError
    60	}
    61	
    62	// Request and gate codes.
    63	const (
    64		HostNotAllowed         = "HOST_NOT_ALLOWED"
    65		OriginNotAllowed       = "ORIGIN_NOT_ALLOWED"
    66		UnsupportedMediaType   = "UNSUPPORTED_MEDIA_TYPE"
    67		IdempotencyKeyRequired = "IDEMPOTENCY_KEY_REQUIRED"
    68		IdempotencyKeyInvalid  = "IDEMPOTENCY_KEY_INVALID"
    69		IdempotencyKeyReused   = "IDEMPOTENCY_KEY_REUSED"
    70		InvalidJSON            = "INVALID_JSON"
    71		BodyTooLarge           = "BODY_TOO_LARGE"
    72		IfMatchRequired        = "IF_MATCH_REQUIRED"
    73		IfMatchInvalid         = "IF_MATCH_INVALID"
    74		ValidationFailed       = "VALIDATION_FAILED"
    75		NotFound               = "NOT_FOUND"
    76		MethodNotAllowed       = "METHOD_NOT_ALLOWED"
    77		Internal               = "INTERNAL"
    78		Unavailable            = "UNAVAILABLE"
    79	)
    80	
    81	// Domain codes.
    82	const (
    83		BriefEmpty        = "BRIEF_EMPTY"
    84		BriefTooShort     = "BRIEF_TOO_SHORT"
    85		BriefTooLong      = "BRIEF_TOO_LONG"
    86		ChannelsInvalid   = "CHANNELS_INVALID"
    87		CTAURLInvalid     = "CTA_URL_INVALID"
    88		SegmentInvalid    = "SEGMENT_INVALID"
    89		VersionConflict   = "VERSION_CONFLICT"
    90		InvalidTransition = "INVALID_TRANSITION"
    91	)
    92	
    93	// LLM step codes (D6, R25, R26).
    94	const (
    95		SegmentUninterpretable = "SEGMENT_UNINTERPRETABLE"
    96		GenerationInProgress   = "GENERATION_IN_PROGRESS"
    97		LLMOutputInvalid       = "LLM_OUTPUT_INVALID"
    98		LLMRefused             = "LLM_REFUSED"
    99		LLMUnavailable         = "LLM_UNAVAILABLE"
   100		LLMTimeout             = "LLM_TIMEOUT"
   101		LLMRequestRejected     = "LLM_REQUEST_REJECTED"
   102		LLMAuthFailed          = "LLM_AUTH_FAILED"
   103		RateLimited            = "RATE_LIMITED"
   104	)
   105	
   106	// Content codes (R8–R11).
   107	const (
   108		ContentInvalid  = "CONTENT_INVALID"
   109		SegmentRequired = "SEGMENT_REQUIRED"
   110		ContentRequired = "CONTENT_REQUIRED"
   111		// ContentSetsIncomplete: the campaign writes for a language whose text
   112		// set the content does not have yet (D30).
   113		ContentSetsIncomplete = "CONTENT_SETS_INCOMPLETE"
   114	)
   115	
   116	// Approval and send codes (R4e, R13).
   117	const (
   118		AudienceEmpty        = "AUDIENCE_EMPTY"
   119		WarningsNotAccepted  = "WARNINGS_NOT_ACCEPTED"
   120		ApprovalNoteRequired = "APPROVAL_NOTE_REQUIRED"
   121	)
   122	
   123	// Scheduled send codes (D28).
   124	const (
   125		CampaignScheduled = "CAMPAIGN_SCHEDULED"
   126		SendAtInPast      = "SEND_AT_IN_PAST"
   127		SendAtTooFar      = "SEND_AT_TOO_FAR"
   128	)
   129	
   130	var statuses = map[string]int{
   131		HostNotAllowed:         http.StatusForbidden,
   132		OriginNotAllowed:       http.StatusForbidden,
   133		UnsupportedMediaType:   http.StatusUnsupportedMediaType,
   134		IdempotencyKeyRequired: http.StatusBadRequest,
   135		IdempotencyKeyInvalid:  http.StatusBadRequest,
   136		IdempotencyKeyReused:   http.StatusUnprocessableEntity,
   137		InvalidJSON:            http.StatusBadRequest,
   138		BodyTooLarge:           http.StatusRequestEntityTooLarge,
   139		IfMatchRequired:        http.StatusPreconditionRequired,
   140		IfMatchInvalid:         http.StatusBadRequest,
   141		ValidationFailed:       http.StatusUnprocessableEntity,
   142		NotFound:               http.StatusNotFound,
   143		MethodNotAllowed:       http.StatusMethodNotAllowed,
   144		Internal:               http.StatusInternalServerError,
   145		AudienceEmpty:          http.StatusConflict,
   146		WarningsNotAccepted:    http.StatusUnprocessableEntity,
   147		ApprovalNoteRequired:   http.StatusUnprocessableEntity,
   148		CampaignScheduled:      http.StatusConflict,
   149		SendAtInPast:           http.StatusUnprocessableEntity,
   150		SendAtTooFar:           http.StatusUnprocessableEntity,
   151		Unavailable:            http.StatusServiceUnavailable,
   152	
   153		BriefEmpty:        http.StatusUnprocessableEntity,
   154		BriefTooShort:     http.StatusUnprocessableEntity,
   155		BriefTooLong:      http.StatusUnprocessableEntity,
   156		ChannelsInvalid:   http.StatusUnprocessableEntity,
   157		CTAURLInvalid:     http.StatusUnprocessableEntity,
   158		SegmentInvalid:    http.StatusUnprocessableEntity,
   159		VersionConflict:   http.StatusConflict,
   160		InvalidTransition: http.StatusConflict,
   161	
   162		SegmentUninterpretable: http.StatusUnprocessableEntity,
   163		GenerationInProgress:   http.StatusConflict,
   164		LLMOutputInvalid:       http.StatusUnprocessableEntity,
   165		LLMRefused:             http.StatusUnprocessableEntity,
   166		LLMUnavailable:         http.StatusServiceUnavailable,
   167		LLMTimeout:             http.StatusGatewayTimeout,
   168		LLMRequestRejected:     http.StatusBadGateway,
   169		LLMAuthFailed:          http.StatusBadGateway,
   170		RateLimited:            http.StatusTooManyRequests,
   171	
   172		ContentInvalid:  http.StatusUnprocessableEntity,
   173		SegmentRequired: http.StatusConflict,
   174		ContentRequired: http.StatusConflict,
   175	
   176		ContentSetsIncomplete: http.StatusConflict,
   177	}
   178	
   179	// FieldCodes are the codes that appear in Error.Fields (from jsonx and the
   180	// domain validators). They have no HTTP status of their own.
   181	var FieldCodes = []string{
   182		"TOO_LARGE", "INVALID_UTF8", "INVALID_JSON", "DUPLICATE_KEY", "TOO_DEEP",
   183		"MISSING_FIELD", "UNKNOWN_FIELD", "WRONG_TYPE", "NOT_ALLOWED", "OUT_OF_RANGE",
   184		"NO_MATCHING_SHAPE", "SCHEMA_VIOLATION",
   185		"SEGMENT_EMPTY", "DUPLICATE_CONDITION", "CONDITION_ALWAYS_TRUE", "CONDITIONS_NOT_ALLOWED",
   186		"REASON_MISSING", "UNKNOWN_CITY",
   187		"OUTPUT_TRUNCATED", "NUL_CHARACTER",
   188		"SMS_EMPTY", "SMS_TOO_LONG", "SUBJECT_EMPTY", "SUBJECT_TOO_LONG", "BODY_EMPTY", "BODY_TOO_LONG",
   189		"UNKNOWN_VARIABLE", "BROKEN_VARIABLE",
   190	}
   191	
   192	// Codes returns every top-level code, sorted.
   193	func Codes() []string {
   194		out := make([]string, 0, len(statuses))
   195		for c := range statuses {
   196			out = append(out, c)
   197		}
   198		slices.Sort(out)
   199		return out
   200	}
```

### Araç çağrısı: Bash

```
{
 "command": "cat -n backend/internal/api/gate.go; cat -n backend/internal/api/respond.go"
}
```

### Araç çağrısı: Bash

```
{
 "command": "cat -n backend/internal/api/campaigns.go"
}
```

#### Araç sonucu

```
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
    13		"github.com/jackc/pgx/v5"
    14	
    15		"scc/internal/apperr"
    16		"scc/internal/campaign"
    17		"scc/internal/httpx"
    18		"scc/internal/idem"
    19		"scc/internal/ids"
    20		"scc/internal/jsonx"
    21		"scc/internal/live"
    22		"scc/internal/segment"
    23	)
    24	
    25	func mustSchema(doc map[string]any) *jsonx.Schema {
    26		s, err := jsonx.Compile(doc)
    27		if err != nil {
    28			panic(err)
    29		}
    30		return s
    31	}
    32	
    33	func campaignProperties() map[string]any {
    34		return map[string]any{
    35			"brief":    map[string]any{"type": "string"},
    36			"channels": map[string]any{"type": "array", "minItems": 1, "maxItems": 2, "items": map[string]any{"type": "string", "enum": []any{"sms", "email"}}},
    37			"cta_url":  map[string]any{"type": []any{"string", "null"}},
    38			// D30: the languages the campaign writes for; Turkish is always one.
    39			"content_languages": map[string]any{"type": "array", "maxItems": 2, "items": map[string]any{"type": "string", "enum": []any{"tr", "en"}}},
    40			// D30, R53: a second text set per language, each language split in two.
    41			"ab_test": map[string]any{"type": "boolean"},
    42		}
    43	}
    44	
    45	var (
    46		createSchema = mustSchema(map[string]any{
    47			"type": "object", "additionalProperties": false, "required": []any{"brief"},
    48			"properties": campaignProperties(),
    49		})
    50		patchSchema = mustSchema(map[string]any{
    51			"type": "object", "additionalProperties": false, "minProperties": 1,
    52			"properties": campaignProperties(),
    53		})
    54		// generateSchema: POST /segment takes no options yet; the body is {}.
    55		generateSchema = mustSchema(map[string]any{
    56			"type": "object", "additionalProperties": false, "properties": map[string]any{},
    57		})
    58	)
    59	
    60	func (a *API) meta(w http.ResponseWriter, r *http.Request) {
    61		cities, err := a.catalog.Cities(r.Context())
    62		if err != nil {
    63			a.fail(w, r, err)
    64			return
    65		}
    66		httpx.WriteJSON(w, http.StatusOK, map[string]any{
    67			"llm": map[string]any{"provider": string(a.llm.Provider), "reason": a.llm.Reason, "model": a.model()},
    68			"limits": map[string]any{
    69				"brief_min": campaign.BriefMin, "brief_max": campaign.BriefMax,
    70				"sms": 160, "email_subject": 80, "email_body": 5000,
    71			},
    72			"cities":         cities,
    73			"languages":      segment.Languages,
    74			"segment_fields": segment.Fields,
    75			"segment_limits": map[string]any{
    76				"conditions": segment.MaxConditions, "window_days_min": segment.MinWindowDays,
    77				"window_days_max": segment.MaxWindowDays, "count_max": segment.MaxCount,
    78			},
    79			"send_rate_per_second": a.sendRate,
    80		})
    81	}
    82	
    83	const createScope = "POST /api/campaigns"
    84	
    85	// approveSchema: the accepted warning ids and the reason (R13g).
    86	var approveSchema = mustSchema(map[string]any{
    87		"type": "object", "additionalProperties": false,
    88		"properties": map[string]any{
    89			"acks": map[string]any{"type": "array", "maxItems": 500, "items": map[string]any{"type": "string", "maxLength": 200}},
    90			"note": map[string]any{"type": "string", "maxLength": campaign.MaxApprovalNote},
    91		},
    92	})
    93	
    94	// withReplay runs a side effect and its idempotency record in one
    95	// transaction (D13): a repeated request with the same key gets the stored
    96	// response again, the same key with another request is refused. The version
    97	// the client sent is part of the request.
    98	func (a *API) withReplay(w http.ResponseWriter, r *http.Request, scope string, body []byte, run func(tx pgx.Tx) (idem.Stored, error)) {
    99		key := r.Header.Get("Idempotency-Key")
   100		hash := idem.Hash(scope, append([]byte(r.Header.Get("If-Match")+"\n"), body...))
   101		var resp idem.Stored
   102		err := pgx.BeginFunc(r.Context(), a.db, func(tx pgx.Tx) error {
   103			outcome, stored, err := idem.Begin(r.Context(), tx, scope, key, hash)
   104			if err != nil {
   105				return err
   106			}
   107			switch outcome {
   108			case idem.Replay:
   109				resp = replayed(*stored)
   110				return nil
   111			case idem.Mismatch:
   112				return apperr.New(apperr.IdempotencyKeyReused, "this Idempotency-Key was used with a different request")
   113			}
   114			if resp, err = run(tx); err != nil {
   115				return err
   116			}
   117			return idem.Complete(r.Context(), tx, scope, key, resp)
   118		})
   119		if err != nil {
   120			a.fail(w, r, err)
   121			return
   122		}
   123		for k, v := range resp.Headers {
   124			w.Header().Set(k, v)
   125		}
   126		w.Header().Set("Content-Type", "application/json; charset=utf-8")
   127		w.Header().Set("X-Content-Type-Options", "nosniff")
   128		w.WriteHeader(resp.Status)
   129		_, _ = w.Write(resp.Body)
   130	}
   131	
   132	// ReplayedHeader marks a repeated answer (audit, group 3): the body is the
   133	// first answer's, byte for byte, and may be older than the campaign is now; a
   134	// client that lost the first answer reads the campaign again.
   135	const ReplayedHeader = "Idempotent-Replayed"
   136	
   137	// replayed is a stored answer marked as a repeat.
   138	func replayed(s idem.Stored) idem.Stored {
   139		h := make(map[string]string, len(s.Headers)+1)
   140		for k, v := range s.Headers {
   141			h[k] = v
   142		}
   143		h[ReplayedHeader] = "true"
   144		s.Headers = h
   145		return s
   146	}
   147	
   148	// storedJSON is a response to record: status, ETag and the JSON body.
   149	func storedJSON(status, version int, v any) (idem.Stored, error) {
   150		b, err := json.Marshal(v)
   151		if err != nil {
   152			return idem.Stored{}, err
   153		}
   154		return idem.Stored{Status: status, Headers: map[string]string{"ETag": etag(version)}, Body: append(b, '\n')}, nil
   155	}
   156	
   157	// approveCampaign locks the campaign for sending (R13). The version the
   158	// person saw goes in If-Match; a repeated request gets the same answer.
   159	func (a *API) approveCampaign(w http.ResponseWriter, r *http.Request) {
   160		version, err := ifMatch(r)
   161		if err != nil {
   162			a.fail(w, r, err)
   163			return
   164		}
   165		body, err := readBody(r)
   166		if err != nil {
   167			a.fail(w, r, err)
   168			return
   169		}
   170		var in campaign.ApproveInput
   171		if err := decodeBody(body, approveSchema, &in); err != nil {
   172			a.fail(w, r, err)
   173			return
   174		}
   175		id := r.PathValue("id")
   176		a.withReplay(w, r, "POST /api/campaigns/"+id+"/approve", body, func(tx pgx.Tx) (idem.Stored, error) {
   177			d, err := a.campaigns.Approve(r.Context(), tx, id, version, in)
   178			if err != nil {
   179				return idem.Stored{}, err
   180			}
   181			return storedJSON(http.StatusOK, d.Version, d)
   182		})
   183	}
   184	
   185	// sendCampaign starts an approved campaign and answers 202 with the frozen
   186	// audience per channel; the worker queues the messages (R14a, D13, D24).
   187	func (a *API) sendCampaign(w http.ResponseWriter, r *http.Request) {
   188		version, err := ifMatch(r)
   189		if err != nil {
   190			a.fail(w, r, err)
   191			return
   192		}
   193		body, err := readBody(r)
   194		if err != nil {
   195			a.fail(w, r, err)
   196			return
   197		}
   198		if err := decodeBody(body, generateSchema, &struct{}{}); err != nil {
   199			a.fail(w, r, err)
   200			return
   201		}
   202		id := r.PathValue("id")
   203		a.withReplay(w, r, "POST /api/campaigns/"+id+"/send", body, func(tx pgx.Tx) (idem.Stored, error) {
   204			res, err := a.campaigns.Send(r.Context(), tx, id, version)
   205			if err != nil {
   206				return idem.Stored{}, err
   207			}
   208			return storedJSON(http.StatusAccepted, res.Version, res)
   209		})
   210	}
   211	
   212	// createCampaign stores a draft. A repeated request with the same
   213	// Idempotency-Key gets the first response again (D13, S1).
   214	func (a *API) createCampaign(w http.ResponseWriter, r *http.Request) {
   215		body, err := readBody(r)
   216		if err != nil {
   217			a.fail(w, r, err)
   218			return
   219		}
   220		var in campaign.CreateInput
   221		if err := decodeBody(body, createSchema, &in); err != nil {
   222			a.fail(w, r, err)
   223			return
   224		}
   225		key := r.Header.Get("Idempotency-Key")
   226		hash := idem.Hash(createScope, body)
   227		var resp idem.Stored
   228		err = pgx.BeginFunc(r.Context(), a.db, func(tx pgx.Tx) error {
   229			outcome, stored, err := idem.Begin(r.Context(), tx, createScope, key, hash)
   230			if err != nil {
   231				return err
   232			}
   233			switch outcome {
   234			case idem.Replay:
   235				resp = replayed(*stored)
   236				return nil
   237			case idem.Mismatch:
   238				return apperr.New(apperr.IdempotencyKeyReused, "this Idempotency-Key was used with a different request")
   239			}
   240			d, err := a.campaigns.Create(r.Context(), tx, in)
   241			if err != nil {
   242				return err
   243			}
   244			b, err := json.Marshal(d)
   245			if err != nil {
   246				return err
   247			}
   248			resp = idem.Stored{
   249				Status:  http.StatusCreated,
   250				Headers: map[string]string{"Location": "/api/campaigns/" + d.ID, "ETag": etag(d.Version)},
   251				Body:    append(b, '\n'),
   252			}
   253			return idem.Complete(r.Context(), tx, createScope, key, resp)
   254		})
   255		if err != nil {
   256			a.fail(w, r, err)
   257			return
   258		}
   259		for k, v := range resp.Headers {
   260			w.Header().Set(k, v)
   261		}
   262		w.Header().Set("Content-Type", "application/json; charset=utf-8")
   263		w.Header().Set("X-Content-Type-Options", "nosniff")
   264		w.WriteHeader(resp.Status)
   265		_, _ = w.Write(resp.Body)
   266	}
   267	
   268	func (a *API) listCampaigns(w http.ResponseWriter, r *http.Request) {
   269		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
   270		items, next, err := a.campaigns.List(r.Context(), limit, r.URL.Query().Get("cursor"), r.URL.Query().Get("status"))
   271		if err != nil {
   272			a.fail(w, r, err)
   273			return
   274		}
   275		httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "next_cursor": next})
   276	}
   277	
   278	func (a *API) getCampaign(w http.ResponseWriter, r *http.Request) {
   279		d, err := a.campaigns.Get(r.Context(), r.PathValue("id"))
   280		if err != nil {
   281			a.fail(w, r, err)
   282			return
   283		}
   284		writeVersioned(w, http.StatusOK, d.Version, d)
   285	}
   286	
   287	func (a *API) patchCampaign(w http.ResponseWriter, r *http.Request) {
   288		version, err := ifMatch(r)
   289		if err != nil {
   290			a.fail(w, r, err)
   291			return
   292		}
   293		body, err := readBody(r)
   294		if err != nil {
   295			a.fail(w, r, err)
   296			return
   297		}
   298		var in campaign.PatchInput
   299		if err := decodeBody(body, patchSchema, &in); err != nil {
   300			a.fail(w, r, err)
   301			return
   302		}
   303		d, err := a.campaigns.Patch(r.Context(), r.PathValue("id"), version, in)
   304		if err != nil {
   305			a.fail(w, r, err)
   306			return
   307		}
   308		writeVersioned(w, http.StatusOK, d.Version, d)
   309	}
   310	
   311	// generateSegment asks the LLM for the rule of the campaign's brief (R2). The
   312	// version the client saw is required: a stale version is refused before any
   313	// LLM call (D13).
   314	func (a *API) generateSegment(w http.ResponseWriter, r *http.Request) {
   315		version, err := ifMatch(r)
   316		if err != nil {
   317			a.fail(w, r, err)
   318			return
   319		}
   320		body, err := readBody(r)
   321		if err != nil {
   322			a.fail(w, r, err)
   323			return
   324		}
   325		if err := decodeBody(body, generateSchema, &struct{}{}); err != nil {
   326			a.fail(w, r, err)
   327			return
   328		}
   329		// The model may take a minute: like a stream, the call ends when the
   330		// server starts shutting down, so it does not hold the drain; the lease is
   331		// released and the client may try again (audit, group 3).
   332		ctx, cancel := httpx.StreamContext(r)
   333		defer cancel()
   334		d, err := a.campaigns.GenerateSegment(ctx, r.PathValue("id"), version)
   335		if err != nil {
   336			if errors.Is(err, context.Canceled) && ctx.Err() != nil && r.Context().Err() == nil {
   337				err = apperr.New(apperr.Unavailable, "the server is shutting down")
   338			}
   339			a.fail(w, r, err)
   340			return
   341		}
   342		writeVersioned(w, http.StatusOK, d.Version, d)
   343	}
   344	
   345	// putSegment stores a rule written or corrected by a person (R5c).
   346	func (a *API) putSegment(w http.ResponseWriter, r *http.Request) {
   347		version, err := ifMatch(r)
   348		if err != nil {
   349			a.fail(w, r, err)
   350			return
   351		}
   352		body, err := readBody(r)
   353		if err != nil {
   354			a.fail(w, r, err)
   355			return
   356		}
   357		d, err := a.campaigns.PutSegment(r.Context(), r.PathValue("id"), version, body)
   358		if err != nil {
   359			a.fail(w, r, err)
   360			return
   361		}
   362		writeVersioned(w, http.StatusOK, d.Version, d)
   363	}
   364	
   365	func (a *API) stats(w http.ResponseWriter, r *http.Request) {
   366		id := r.PathValue("id")
   367		if !ids.Valid(id) {
   368			a.fail(w, r, apperr.New(apperr.NotFound, "campaign not found"))
   369			return
   370		}
   371		s, err := live.Read(r.Context(), a.db, id)
   372		if err != nil {
   373			a.fail(w, r, err)
   374			return
   375		}
   376		httpx.WriteJSON(w, http.StatusOK, s)
   377	}
   378	
   379	// llmCalls lists the campaign's recorded model calls (R32d).
   380	func (a *API) llmCalls(w http.ResponseWriter, r *http.Request) {
   381		id := r.PathValue("id")
   382		if !ids.Valid(id) {
   383			a.fail(w, r, apperr.New(apperr.NotFound, "campaign not found"))
   384			return
   385		}
   386		calls, err := a.campaigns.LLMCalls(r.Context(), id)
   387		if err != nil {
   388			a.fail(w, r, err)
   389			return
   390		}
   391		httpx.WriteJSON(w, http.StatusOK, map[string]any{"calls": calls})
   392	}
   393	
   394	// heartbeat keeps idle proxies from closing the stream (D7).
   395	const heartbeat = 15 * time.Second
   396	
   397	// events streams the campaign snapshots (R21b): the current one at once, then
   398	// each change; a reconnect starts with a full snapshot again (D7).
   399	func (a *API) events(w http.ResponseWriter, r *http.Request) {
   400		id := r.PathValue("id")
   401		if !ids.Valid(id) {
   402			a.fail(w, r, apperr.New(apperr.NotFound, "campaign not found"))
   403			return
   404		}
   405		if _, err := live.Read(r.Context(), a.db, id); err != nil {
   406			a.fail(w, r, err)
   407			return
   408		}
   409		ctx, cancel := httpx.StreamContext(r)
   410		defer cancel()
   411		rc := http.NewResponseController(w)
   412		h := w.Header()
   413		h.Set("Content-Type", "text/event-stream")
   414		h.Set("Cache-Control", "no-cache")
   415		h.Set("X-Accel-Buffering", "no")
   416		w.WriteHeader(http.StatusOK)
   417		_, _ = io.WriteString(w, "retry: 1000\n\n")
   418		_ = rc.Flush()
   419	
   420		snaps, stop := a.hub.Subscribe(id)
   421		defer stop()
   422		ping := time.NewTicker(heartbeat)
   423		defer ping.Stop()
   424		for {
   425			select {
   426			case <-ctx.Done():
   427				return
   428			case s := <-snaps:
   429				if err := writeEvent(w, "snapshot", s.Seq, s); err != nil {
   430					return
   431				}
   432			case <-ping.C:
   433				if _, err := io.WriteString(w, ": ping\n\n"); err != nil {
   434					return
   435				}
   436			}
   437			if err := rc.Flush(); err != nil {
   438				return
   439			}
   440		}
   441	}
   442	
   443	func writeEvent(w io.Writer, event string, id int64, data any) error {
   444		b, err := json.Marshal(data)
   445		if err != nil {
   446			return err
   447		}
   448		_, err = fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", id, event, b)
   449		return err
   450	}
```

#### Araç sonucu

```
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
 "command": "cat -n backend/internal/api/schedule.go; cat -n backend/internal/api/content.go"
}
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
```

### Araç çağrısı: Bash

```
{
 "command": "ls backend/internal/campaign/; grep -n 'json:\"' backend/internal/campaign/*.go | grep -v _test"
}
```

#### Araç sonucu

```
approve.go
backoff.go
content.go
content_repo.go
expand.go
expand_test.go
export_test.go
finalize.go
finalize_test.go
generate.go
hook.go
llmcalls.go
panic_test.go
repo.go
repo_test.go
schedule.go
service.go
state.go
state_test.go
backend/internal/campaign/approve.go:29:	Acks []string `json:"acks"`
backend/internal/campaign/approve.go:30:	Note string   `json:"note"`
backend/internal/campaign/approve.go:37:	Ready    bool           `json:"ready"`
backend/internal/campaign/approve.go:38:	Blockers []Blocker      `json:"blockers"`
backend/internal/campaign/approve.go:39:	Warnings []ReadyWarning `json:"warnings"`
backend/internal/campaign/approve.go:44:	Code   string         `json:"code"`
backend/internal/campaign/approve.go:45:	Params map[string]any `json:"params,omitempty"`
backend/internal/campaign/approve.go:46:	Errors []BlockerField `json:"errors,omitempty"`
backend/internal/campaign/approve.go:51:	Path   string         `json:"path"`
backend/internal/campaign/approve.go:52:	Code   string         `json:"code"`
backend/internal/campaign/approve.go:53:	Params map[string]any `json:"params,omitempty"`
backend/internal/campaign/approve.go:59:	ID     string         `json:"id"`
backend/internal/campaign/approve.go:60:	Source string         `json:"source"`
backend/internal/campaign/approve.go:61:	Code   string         `json:"code"`
backend/internal/campaign/approve.go:62:	Params map[string]any `json:"params,omitempty"`
backend/internal/campaign/approve.go:68:	ApprovedAt       time.Time      `json:"approved_at"`
backend/internal/campaign/approve.go:69:	ApprovedBy       string         `json:"approved_by"`
backend/internal/campaign/approve.go:70:	Channels         []string       `json:"channels"`
backend/internal/campaign/approve.go:71:	SMSFooter        string         `json:"sms_footer"`
backend/internal/campaign/approve.go:72:	AcceptedWarnings []ReadyWarning `json:"accepted_warnings"`
backend/internal/campaign/approve.go:73:	Note             *string        `json:"note"`
backend/internal/campaign/approve.go:81:	ID            string         `json:"id"`
backend/internal/campaign/approve.go:82:	Status        Status         `json:"status"`
backend/internal/campaign/approve.go:83:	Version       int            `json:"version"`
backend/internal/campaign/approve.go:84:	SendStartedAt time.Time      `json:"send_started_at"`
backend/internal/campaign/approve.go:85:	Queued        map[string]int `json:"queued"`
backend/internal/campaign/approve.go:276:		Brief            string   `json:"brief"`
backend/internal/campaign/approve.go:277:		Channels         []string `json:"channels"`
backend/internal/campaign/approve.go:278:		CTAURL           *string  `json:"cta_url"`
backend/internal/campaign/approve.go:279:		SMSFooter        string   `json:"sms_footer"`
backend/internal/campaign/approve.go:280:		SegmentVersionID string   `json:"segment_version_id"`
backend/internal/campaign/approve.go:281:		ContentVersionID string   `json:"content_version_id"`
backend/internal/campaign/approve.go:282:		ContentDigest    string   `json:"content_digest"`
backend/internal/campaign/approve.go:285:		Languages []string `json:"content_languages,omitempty"`
backend/internal/campaign/content.go:40:	ID        string          `json:"id"`
backend/internal/campaign/content.go:41:	Seq       int             `json:"seq"`
backend/internal/campaign/content.go:42:	Source    string          `json:"source"`
backend/internal/campaign/content.go:43:	LLMCallID *string         `json:"-"`
backend/internal/campaign/content.go:44:	Content   content.Content `json:"content"`
backend/internal/campaign/content.go:46:	Variants map[string]content.Content `json:"variants"`
backend/internal/campaign/content.go:47:	Warnings []content.Warning          `json:"warnings"`
backend/internal/campaign/content.go:48:	Lengths  ContentLengths             `json:"lengths"`
backend/internal/campaign/content.go:50:	VariantLengths map[string]ContentLengths `json:"variant_lengths,omitempty"`
backend/internal/campaign/content.go:51:	Digest         string                    `json:"digest"`
backend/internal/campaign/content.go:52:	LLM            *LLMInfo                  `json:"llm,omitempty"`
backend/internal/campaign/content.go:53:	CreatedAt      time.Time                 `json:"created_at"`
backend/internal/campaign/content.go:67:	SMS     int `json:"sms"`
backend/internal/campaign/content.go:68:	Subject int `json:"subject"`
backend/internal/campaign/content.go:69:	Body    int `json:"body"`
backend/internal/campaign/content.go:75:	SMSFooter string             `json:"sms_footer"`
backend/internal/campaign/content.go:76:	Variables []content.Variable `json:"variables"`
backend/internal/campaign/content.go:79:	VariablesByLanguage map[string][]content.Variable `json:"variables_by_language"`
backend/internal/campaign/content.go:81:		SMS   content.Bounds `json:"sms"`
backend/internal/campaign/content.go:82:		Email content.Bounds `json:"email"`
backend/internal/campaign/content.go:83:	} `json:"bounds"`
backend/internal/campaign/content.go:232:	Variants map[string]content.Content `json:"variants"`
backend/internal/campaign/content.go:300:	WorstCase Rendered `json:"worst_case"`
backend/internal/campaign/content.go:302:	WorstCases map[string]Rendered `json:"worst_cases,omitempty"`
backend/internal/campaign/content.go:303:	Recipient  *Rendered           `json:"recipient"`
backend/internal/campaign/content.go:304:	Recipients []Recipient         `json:"recipients"`
backend/internal/campaign/content.go:311:	UserID int64 `json:"user_id,omitempty"`
backend/internal/campaign/content.go:313:	Variant      string `json:"variant"`
backend/internal/campaign/content.go:314:	SMS          string `json:"sms"`
backend/internal/campaign/content.go:315:	SMSLength    int    `json:"sms_length"`
backend/internal/campaign/content.go:316:	EmailSubject string `json:"email_subject"`
backend/internal/campaign/content.go:317:	EmailBody    string `json:"email_body"`
backend/internal/campaign/content.go:318:	SubjectLen   int    `json:"subject_length"`
backend/internal/campaign/content.go:319:	BodyLen      int    `json:"body_length"`
backend/internal/campaign/content.go:324:	ID        int64  `json:"id"`
backend/internal/campaign/content.go:325:	FirstName string `json:"first_name"`
backend/internal/campaign/content.go:326:	LastName  string `json:"last_name"`
backend/internal/campaign/content.go:510:	Brief     string         `json:"brief"`
backend/internal/campaign/content.go:511:	Audience  string         `json:"audience"`
backend/internal/campaign/content.go:512:	Channels  []string       `json:"channels"`
backend/internal/campaign/content.go:513:	Sets      []string       `json:"sets"`
backend/internal/campaign/content.go:514:	Limits    map[string]int `json:"limits"`
backend/internal/campaign/content.go:515:	Variables []envVariable  `json:"variables"`
backend/internal/campaign/content.go:516:	SMSFooter string         `json:"sms_footer"`
backend/internal/campaign/content.go:517:	Repair    *repairInput   `json:"repair,omitempty"`
backend/internal/campaign/content.go:521:	Name      string `json:"name"`
backend/internal/campaign/content.go:522:	MaxLength int    `json:"max_length"`
backend/internal/campaign/llmcalls.go:18:	ID               string          `json:"id"`
backend/internal/campaign/llmcalls.go:19:	Step             string          `json:"step"`
backend/internal/campaign/llmcalls.go:20:	RunID            string          `json:"run_id"`
backend/internal/campaign/llmcalls.go:21:	Attempt          int             `json:"attempt"`
backend/internal/campaign/llmcalls.go:22:	Kind             string          `json:"kind"`
backend/internal/campaign/llmcalls.go:23:	Outcome          string          `json:"outcome"`
backend/internal/campaign/llmcalls.go:24:	Provider         string          `json:"provider"`
backend/internal/campaign/llmcalls.go:25:	PromptVersion    string          `json:"prompt_version"`
backend/internal/campaign/llmcalls.go:26:	Model            string          `json:"model"`
backend/internal/campaign/llmcalls.go:27:	ServedModel      *string         `json:"served_model"`
backend/internal/campaign/llmcalls.go:28:	FallbackUsed     bool            `json:"fallback_used"`
backend/internal/campaign/llmcalls.go:29:	Effort           string          `json:"effort"`
backend/internal/campaign/llmcalls.go:30:	Stream           bool            `json:"stream"`
backend/internal/campaign/llmcalls.go:31:	LatencyMS        int64           `json:"latency_ms"`
backend/internal/campaign/llmcalls.go:32:	FirstEventMS     *int64          `json:"first_event_ms"`
backend/internal/campaign/llmcalls.go:33:	HTTPStatus       *int            `json:"http_status"`
backend/internal/campaign/llmcalls.go:34:	InputTokens      *int64          `json:"input_tokens"`
backend/internal/campaign/llmcalls.go:35:	OutputTokens     *int64          `json:"output_tokens"`
backend/internal/campaign/llmcalls.go:36:	StopReason       *string         `json:"stop_reason"`
backend/internal/campaign/llmcalls.go:37:	RefusalCategory  *string         `json:"refusal_category"`
backend/internal/campaign/llmcalls.go:38:	ErrorCode        *string         `json:"error_code"`
backend/internal/campaign/llmcalls.go:39:	ValidationErrors json.RawMessage `json:"validation_errors"`
backend/internal/campaign/llmcalls.go:40:	RawOutput        *string         `json:"raw_output"`
backend/internal/campaign/llmcalls.go:41:	CreatedAt        time.Time       `json:"created_at"`
backend/internal/campaign/service.go:57:	Generation Generation      `json:"generation"`
backend/internal/campaign/service.go:58:	Segment    *SegmentVersion `json:"segment"`
backend/internal/campaign/service.go:59:	Content    *ContentVersion `json:"content"`
backend/internal/campaign/service.go:60:	ContentEnv *ContentEnv     `json:"content_env"`
backend/internal/campaign/service.go:61:	Readiness  *Readiness      `json:"readiness"`
backend/internal/campaign/service.go:62:	Approval   *Approval       `json:"approval"`
backend/internal/campaign/service.go:67:	InProgress bool `json:"in_progress"`
backend/internal/campaign/service.go:72:	Brief    string   `json:"brief"`
backend/internal/campaign/service.go:73:	Channels []string `json:"channels"`
backend/internal/campaign/service.go:74:	CTAURL   *string  `json:"cta_url"`
backend/internal/campaign/service.go:76:	ContentLanguages []string `json:"content_languages"`
backend/internal/campaign/service.go:184:	Brief            *string   `json:"brief"`
backend/internal/campaign/service.go:185:	Channels         *[]string `json:"channels"`
backend/internal/campaign/service.go:186:	CTAURL           *string   `json:"cta_url"`
backend/internal/campaign/service.go:187:	ContentLanguages *[]string `json:"content_languages"`
backend/internal/campaign/service.go:286:		Conditions  json.RawMessage `json:"conditions"`
backend/internal/campaign/service.go:287:		Unmapped    json.RawMessage `json:"unmapped"`
backend/internal/campaign/service.go:288:		ChannelHint json.RawMessage `json:"channel_hint"`
backend/internal/campaign/service.go:380:	CreatedAt time.Time `json:"t"`
backend/internal/campaign/service.go:381:	ID        string    `json:"id"`
backend/internal/campaign/repo.go:22:	ID               string         `json:"id"`
backend/internal/campaign/repo.go:23:	Brief            string         `json:"brief"`
backend/internal/campaign/repo.go:24:	Channels         []string       `json:"channels"`
backend/internal/campaign/repo.go:25:	CTAURL           *string        `json:"cta_url"`
backend/internal/campaign/repo.go:26:	Status           Status         `json:"status"`
backend/internal/campaign/repo.go:27:	Version          int            `json:"version"`
backend/internal/campaign/repo.go:28:	SegmentVersionID *string        `json:"-"`
backend/internal/campaign/repo.go:29:	ContentVersionID *string        `json:"-"`
backend/internal/campaign/repo.go:30:	ApprovedVersion  *int           `json:"-"`
backend/internal/campaign/repo.go:31:	ApprovedAt       *time.Time     `json:"-"`
backend/internal/campaign/repo.go:32:	ApprovedChannels []string       `json:"-"`
backend/internal/campaign/repo.go:33:	ApprovedFooter   *string        `json:"-"`
backend/internal/campaign/repo.go:34:	ApprovedBy       *string        `json:"-"`
backend/internal/campaign/repo.go:35:	ApprovalNote     *string        `json:"-"`
backend/internal/campaign/repo.go:36:	AcceptedWarnings []ReadyWarning `json:"-"`
backend/internal/campaign/repo.go:37:	GenLeaseUntil    *time.Time     `json:"-"`
backend/internal/campaign/repo.go:38:	GenInProgress    bool           `json:"-"`
backend/internal/campaign/repo.go:39:	SendStartedAt    *time.Time     `json:"send_started_at"`
backend/internal/campaign/repo.go:40:	CompletedAt      *time.Time     `json:"completed_at"`
backend/internal/campaign/repo.go:41:	CreatedAt        time.Time      `json:"created_at"`
backend/internal/campaign/repo.go:42:	UpdatedAt        time.Time      `json:"updated_at"`
backend/internal/campaign/repo.go:46:	Schedule *SendPlan `json:"schedule"`
backend/internal/campaign/repo.go:50:	ContentLanguages []string `json:"content_languages"`
backend/internal/campaign/repo.go:58:	SendAt time.Time `json:"send_at"`
backend/internal/campaign/repo.go:61:	Estimate map[string]int `json:"estimate"`
backend/internal/campaign/repo.go:63:	Failure *string `json:"failure"`
backend/internal/campaign/repo.go:274:	ID        string            `json:"id"`
backend/internal/campaign/repo.go:275:	Seq       int               `json:"seq"`
backend/internal/campaign/repo.go:276:	Source    string            `json:"source"`
backend/internal/campaign/repo.go:277:	LLMCallID *string           `json:"-"`
backend/internal/campaign/repo.go:278:	Rule      segment.Rule      `json:"rule"`
backend/internal/campaign/repo.go:279:	Counts    segment.Counts    `json:"counts"`
backend/internal/campaign/repo.go:280:	Warnings  []segment.Warning `json:"warnings"`
backend/internal/campaign/repo.go:281:	LLM       *LLMInfo          `json:"llm,omitempty"`
backend/internal/campaign/repo.go:282:	CreatedAt time.Time         `json:"created_at"`
backend/internal/campaign/repo.go:425:	ID        string    `json:"id"`
backend/internal/campaign/repo.go:426:	Brief     string    `json:"brief_excerpt"`
backend/internal/campaign/repo.go:427:	Status    Status    `json:"status"`
backend/internal/campaign/repo.go:428:	Channels  []string  `json:"channels"`
backend/internal/campaign/repo.go:429:	Version   int       `json:"version"`
backend/internal/campaign/repo.go:430:	CreatedAt time.Time `json:"created_at"`
backend/internal/campaign/repo.go:431:	UpdatedAt time.Time `json:"updated_at"`
backend/internal/campaign/repo.go:433:	SendAt *time.Time `json:"send_at"`
backend/internal/campaign/generate.go:30:	Attempts     int    `json:"attempts"`
backend/internal/campaign/generate.go:31:	Provider     string `json:"provider"`
backend/internal/campaign/generate.go:32:	Model        string `json:"model"`
backend/internal/campaign/generate.go:33:	ServedModel  string `json:"served_model"`
backend/internal/campaign/generate.go:34:	FallbackUsed bool   `json:"fallback_used"`
backend/internal/campaign/generate.go:178:	Brief  string       `json:"brief"`
backend/internal/campaign/generate.go:179:	Repair *repairInput `json:"repair,omitempty"`
backend/internal/campaign/generate.go:183:	Round          int           `json:"round"`
backend/internal/campaign/generate.go:184:	PreviousOutput string        `json:"previous_output"`
backend/internal/campaign/generate.go:185:	Errors         []jsonx.Issue `json:"errors"`
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 15,70p backend/internal/campaign/repo.go; sed -n 50,80p backend/internal/campaign/service.go; sed -n 180,195p backend/internal/campaign/service.go; sed -n 290,330p backend/internal/campaign/content.go"
}
```

#### Araç sonucu

```
	"scc/internal/llm"
	"scc/internal/segment"
	"scc/internal/textx"
)

// Campaign is one campaigns row.
type Campaign struct {
	ID               string         `json:"id"`
	Brief            string         `json:"brief"`
	Channels         []string       `json:"channels"`
	CTAURL           *string        `json:"cta_url"`
	Status           Status         `json:"status"`
	Version          int            `json:"version"`
	SegmentVersionID *string        `json:"-"`
	ContentVersionID *string        `json:"-"`
	ApprovedVersion  *int           `json:"-"`
	ApprovedAt       *time.Time     `json:"-"`
	ApprovedChannels []string       `json:"-"`
	ApprovedFooter   *string        `json:"-"`
	ApprovedBy       *string        `json:"-"`
	ApprovalNote     *string        `json:"-"`
	AcceptedWarnings []ReadyWarning `json:"-"`
	GenLeaseUntil    *time.Time     `json:"-"`
	GenInProgress    bool           `json:"-"`
	SendStartedAt    *time.Time     `json:"send_started_at"`
	CompletedAt      *time.Time     `json:"completed_at"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	// Schedule is the plan of a scheduled send (D28): set while scheduled,
	// kept after the start (the delay is SendStartedAt - SendAt) and when a
	// plan could not start (Failure); nil when never planned or cancelled.
	Schedule *SendPlan `json:"schedule"`
	// ContentLanguages are the languages the campaign writes for (D30,
	// R54): Turkish always, English on request; a recipient gets the set
	// of their language.
	ContentLanguages []string `json:"content_languages"`
	// ABTest asks for a second text set per language (D30, R53); each
	// language's recipients are split in two.
	ABTest bool `json:"ab_test"`
}

// SendPlan is a planned send (D28).
type SendPlan struct {
	SendAt time.Time `json:"send_at"`
	// Estimate is the reachable audience per approved channel when the
	// plan was made; the send freezes the audience of its start.
	Estimate map[string]int `json:"estimate"`
	// Failure is why a due plan did not start: audience_empty.
	Failure *string `json:"failure"`
}

// Query is satisfied by pgxpool.Pool and pgx.Tx.
type Query interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}
func NewService(db *pgxpool.Pool, catalog *segment.Catalog, runner *llm.Runner, messages MessageConfig) *Service {
	return &Service{db: db, catalog: catalog, runner: runner, messages: messages}
}

// Detail is the campaign as the UI shows it.
type Detail struct {
	Campaign
	Generation Generation      `json:"generation"`
	Segment    *SegmentVersion `json:"segment"`
	Content    *ContentVersion `json:"content"`
	ContentEnv *ContentEnv     `json:"content_env"`
	Readiness  *Readiness      `json:"readiness"`
	Approval   *Approval       `json:"approval"`
}

// Generation tells whether an LLM generation holds the campaign's lease.
type Generation struct {
	InProgress bool `json:"in_progress"`
}

// CreateInput is the body of POST /api/campaigns.
type CreateInput struct {
	Brief    string   `json:"brief"`
	Channels []string `json:"channels"`
	CTAURL   *string  `json:"cta_url"`
	// ContentLanguages: Turkish always; "en" adds an English set (D30).
	ContentLanguages []string `json:"content_languages"`
	// ABTest: a second text set per language (D30, R53).
	ABTest bool `json:"ab_test"`
}


// PatchInput is the body of PATCH /api/campaigns/{id}; absent fields keep
// their value, an empty cta_url clears it.
type PatchInput struct {
	Brief            *string   `json:"brief"`
	Channels         *[]string `json:"channels"`
	CTAURL           *string   `json:"cta_url"`
	ContentLanguages *[]string `json:"content_languages"`
	ABTest           *bool     `json:"ab_test"`
}

// Patch edits brief, channel set or CTA link at the version the client saw.
func (s *Service) Patch(ctx context.Context, id string, version int, in PatchInput) (Detail, error) {
	if !ids.Valid(id) {
		return Detail{}, notFound()
	}
		var err error
		d, err = s.detail(ctx, tx, id)
		return err
	})
	return d, err
}

// Preview is the content rendered for one recipient and in the worst case
// (R10f).
type Preview struct {
	WorstCase Rendered `json:"worst_case"`
	// WorstCases are the other sets' worst cases (D30), by set key.
	WorstCases map[string]Rendered `json:"worst_cases,omitempty"`
	Recipient  *Rendered           `json:"recipient"`
	Recipients []Recipient         `json:"recipients"`
}

// Rendered is what a recipient would get. SMS includes the footer; the
// e-mail body includes the campaign link and the unsubscribe line, which
// BodyLen does not count (R9e).
type Rendered struct {
	UserID int64 `json:"user_id,omitempty"`
	// Variant is the text set the recipient gets (D30): "tr" or "en".
	Variant      string `json:"variant"`
	SMS          string `json:"sms"`
	SMSLength    int    `json:"sms_length"`
	EmailSubject string `json:"email_subject"`
	EmailBody    string `json:"email_body"`
	SubjectLen   int    `json:"subject_length"`
	BodyLen      int    `json:"body_length"`
}

// Recipient is one selectable recipient of the preview: no address.
type Recipient struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// Preview renders the campaign's content (R10f): in the worst case of the
// audience, and for one recipient of it when userID is set.
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 36,90p backend/internal/campaign/content.go; grep -n \"json:\\\"\" backend/internal/content/*.go backend/internal/segment/*.go | grep -v _test"
}
```

#### Araç sonucu

```
// ContentVersion is one immutable content_versions row. Warnings are computed
// against the current brief and link whenever the campaign is read; the row
// keeps the ones of its own time for audit.
type ContentVersion struct {
	ID        string          `json:"id"`
	Seq       int             `json:"seq"`
	Source    string          `json:"source"`
	LLMCallID *string         `json:"-"`
	Content   content.Content `json:"content"`
	// Variants are the other text sets (D30): "en" for English speakers.
	Variants map[string]content.Content `json:"variants"`
	Warnings []content.Warning          `json:"warnings"`
	Lengths  ContentLengths             `json:"lengths"`
	// VariantLengths are the worst-case lengths of the other sets.
	VariantLengths map[string]ContentLengths `json:"variant_lengths,omitempty"`
	Digest         string                    `json:"digest"`
	LLM            *LLMInfo                  `json:"llm,omitempty"`
	CreatedAt      time.Time                 `json:"created_at"`
}

// Set is every text set of the version, the Turkish one under "tr".
func (v ContentVersion) Set() content.Set {
	s := content.Set{content.SetTR: v.Content}
	for k, c := range v.Variants {
		s[k] = c
	}
	return s
}

// ContentLengths are the worst-case lengths of the three texts (Y4).
type ContentLengths struct {
	SMS     int `json:"sms"`
	Subject int `json:"subject"`
	Body    int `json:"body"`
}

// ContentEnv tells the editor how the server measures (Y4): the footer and,
// per channel, the longest value of each variable in the audience.
type ContentEnv struct {
	SMSFooter string             `json:"sms_footer"`
	Variables []content.Variable `json:"variables"`
	// VariablesByLanguage are the variables with each language's fallbacks
	// (D30): the editor measures the English set with the English ones.
	VariablesByLanguage map[string][]content.Variable `json:"variables_by_language"`
	Bounds              struct {
		SMS   content.Bounds `json:"sms"`
		Email content.Bounds `json:"email"`
	} `json:"bounds"`
}

func newContentEnv(env content.Env) *ContentEnv {
	e := &ContentEnv{SMSFooter: env.Footer, Variables: content.Variables, VariablesByLanguage: map[string][]content.Variable{}}
	for _, l := range content.Languages {
		e.VariablesByLanguage[l] = content.VariablesFor(l)
	}
backend/internal/content/message.go:16:	Text    string `json:"text,omitempty"`
backend/internal/content/message.go:17:	Subject string `json:"subject,omitempty"`
backend/internal/content/message.go:18:	Body    string `json:"body,omitempty"`
backend/internal/content/content.go:22:	SMSText      string `json:"sms_text"`
backend/internal/content/content.go:23:	EmailSubject string `json:"email_subject"`
backend/internal/content/content.go:24:	EmailBody    string `json:"email_body"`
backend/internal/content/template.go:13:	Name string `json:"name"`
backend/internal/content/template.go:16:	Fallback string `json:"fallback"`
backend/internal/content/warnings.go:14:	ID     string         `json:"id"`
backend/internal/content/warnings.go:15:	Code   string         `json:"code"`
backend/internal/content/warnings.go:16:	Params map[string]any `json:"params,omitempty"`
backend/internal/segment/schema.go:7:	Code    string   `json:"code"`
backend/internal/segment/schema.go:8:	Display string   `json:"display"`
backend/internal/segment/schema.go:9:	Aliases []string `json:"-"`
backend/internal/segment/rule.go:28:	SchemaVersion string      `json:"schema_version"`
backend/internal/segment/rule.go:29:	Status        string      `json:"status"`
backend/internal/segment/rule.go:30:	Reason        string      `json:"reason"`
backend/internal/segment/rule.go:31:	Conditions    []Condition `json:"conditions"`
backend/internal/segment/rule.go:32:	Unmapped      []string    `json:"unmapped"`
backend/internal/segment/rule.go:33:	ChannelHint   string      `json:"channel_hint"`
backend/internal/segment/rule.go:39:	Field      string   `json:"field"`
backend/internal/segment/rule.go:40:	Op         string   `json:"op"`
backend/internal/segment/rule.go:41:	Values     []string `json:"values,omitempty"`
backend/internal/segment/rule.go:42:	Value      *int     `json:"value,omitempty"`
backend/internal/segment/rule.go:43:	WindowDays *int     `json:"window_days,omitempty"`
backend/internal/segment/count.go:20:	NoConsent        int `json:"no_consent"`
backend/internal/segment/count.go:21:	InvalidContact   int `json:"invalid_contact"`
backend/internal/segment/count.go:22:	DuplicateAddress int `json:"duplicate_address"`
backend/internal/segment/count.go:27:	Reachable int      `json:"reachable"`
backend/internal/segment/count.go:28:	Excluded  Excluded `json:"excluded"`
backend/internal/segment/count.go:33:	AsOf       time.Time     `json:"as_of"`
backend/internal/segment/count.go:34:	TotalUsers int           `json:"total_users"`
backend/internal/segment/count.go:35:	Matched    int           `json:"matched"`
backend/internal/segment/count.go:36:	SMS        ChannelCounts `json:"sms"`
backend/internal/segment/count.go:37:	Email      ChannelCounts `json:"email"`
backend/internal/segment/count.go:81:	ID     string         `json:"id"`
backend/internal/segment/count.go:82:	Code   string         `json:"code"`
backend/internal/segment/count.go:83:	Params map[string]any `json:"params,omitempty"`
backend/internal/segment/registry.go:12:	Name      string   `json:"name"`
backend/internal/segment/registry.go:13:	Kind      string   `json:"kind"`
backend/internal/segment/registry.go:14:	Ops       []string `json:"ops"`
backend/internal/segment/registry.go:15:	EventType string   `json:"-"`
```

### Araç çağrısı: Bash

```
{
 "command": "cat -n backend/internal/live/live.go | sed -n 1,200p"
}
```

#### Araç sonucu

```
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
    77		// Stale says the database could not be read: these are the last numbers
    78		// read, not the numbers of now. The next good read clears it.
    79		Stale bool `json:"stale,omitempty"`
    80	}
    81	
    82	// key identifies the content of a snapshot apart from Seq and AsOf, which
    83	// change on every poll.
    84	func (s Snapshot) key() string {
    85		s.Seq, s.AsOf = 0, time.Time{}
    86		b, _ := json.Marshal(s)
    87		return string(b)
    88	}
    89	
    90	// Querier is satisfied by pgxpool.Pool and pgx.Tx.
    91	type Querier interface {
    92		Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
    93	}
    94	
    95	// rateWindow is the window of the per-channel rates; requestLag ends the
    96	// request window a second ago, because an attempt is recorded only once its
    97	// answer is in (D24).
    98	const (
    99		rateWindow = 5
   100		requestLag = 1
   101	)
   102	
   103	// snapshotSQL is one statement, so every number comes from one MVCC snapshot
   104	// and the counters always add up (R20c): the messages by channel, status and
   105	// reason, and the attempts by channel.
   106	const snapshotSQL = `SELECT c.status, c.version, c.status = 'sending' AND c.expanded_at IS NULL, clock.app_now(), g.kind, g.channel, g.status, g.reason, g.n, g.recent, g.throttled, g.variant
   107	FROM campaigns c
   108	LEFT JOIN LATERAL (
   109	    SELECT 'm' AS kind, m.channel, m.status, m.reason, count(*) AS n,
   110	           count(*) FILTER (WHERE m.sent_at > clock.app_now() - make_interval(secs => $2)) AS recent,
   111	           0::bigint AS throttled, m.variant
   112	    FROM messages m WHERE m.campaign_id = c.id GROUP BY m.channel, m.status, m.reason, m.variant
   113	    UNION ALL
   114	    SELECT 'a', a.channel, NULL, NULL, count(*),
   115	           count(*) FILTER (WHERE a.started_at > clock.app_now() - make_interval(secs => $2 + $3)
   116	                              AND a.started_at <= clock.app_now() - make_interval(secs => $3)),
   117	           count(*) FILTER (WHERE a.http_status = 429), NULL
   118	    FROM send_attempts a WHERE a.campaign_id = c.id GROUP BY a.channel
   119	) g ON true
   120	WHERE c.id = $1`
   121	
   122	// Read returns the current snapshot of a campaign (Seq 0).
   123	func Read(ctx context.Context, q Querier, campaignID string) (Snapshot, error) {
   124		rows, err := q.Query(ctx, snapshotSQL, campaignID, float64(rateWindow), float64(requestLag))
   125		if err != nil {
   126			return Snapshot{}, fmt.Errorf("read snapshot: %w", err)
   127		}
   128		defer rows.Close()
   129		s := Snapshot{
   130			CampaignID:     campaignID,
   131			Channels:       map[string]Channel{},
   132			FailureReasons: map[string]int{},
   133			SkipReasons:    map[string]int{},
   134		}
   135		found := false
   136		for rows.Next() {
   137			var (
   138				kind, channel, mstatus, reason, variant *string
   139				n, recent, throttled                    *int
   140			)
   141			if err := rows.Scan(&s.Status, &s.Version, &s.Expanding, &s.AsOf, &kind, &channel, &mstatus, &reason, &n, &recent, &throttled, &variant); err != nil {
   142				return Snapshot{}, fmt.Errorf("scan snapshot: %w", err)
   143			}
   144			found = true
   145			if channel == nil {
   146				continue
   147			}
   148			ch := s.Channels[*channel]
   149			if *kind == "a" {
   150				ch.Attempts += *n
   151				ch.RequestsPerSecond += float64(*recent) / rateWindow
   152				ch.Throttled += *throttled
   153				s.Channels[*channel] = ch
   154				continue
   155			}
   156			ch.add(*mstatus, *n)
   157			ch.SentPerSecond += float64(*recent) / rateWindow
   158			s.Channels[*channel] = ch
   159			s.Totals.add(*mstatus, *n)
   160			if variant != nil {
   161				if s.Variants == nil {
   162					s.Variants = map[string]Counters{}
   163				}
   164				v := s.Variants[*variant]
   165				v.add(*mstatus, *n)
   166				s.Variants[*variant] = v
   167			}
   168			if reason != nil {
   169				switch *mstatus {
   170				case "failed":
   171					s.FailureReasons[*reason] += *n
   172				case "skipped":
   173					s.SkipReasons[*reason] += *n
   174				}
   175			}
   176		}
   177		if err := rows.Err(); err != nil {
   178			return Snapshot{}, fmt.Errorf("read snapshot: %w", err)
   179		}
   180		if !found {
   181			return Snapshot{}, apperr.New(apperr.NotFound, "campaign not found")
   182		}
   183		if s.Totals.Total > 0 {
   184			done := s.Totals.Sent + s.Totals.Failed + s.Totals.Skipped
   185			s.Progress = float64(done) / float64(s.Totals.Total)
   186		}
   187		// One set is the campaign's only text: no per-variant counters.
   188		if len(s.Variants) < 2 {
   189			s.Variants = nil
   190		}
   191		return s, nil
   192	}
   193	
   194	// readPolls bounds one read of the hub, in poll intervals (2.5 s at 500 ms).
   195	const readPolls = 5
   196	
   197	// Hub runs one poller per watched campaign and fans its snapshots out to the
   198	// subscribers (D7): N viewers cost one query per interval, not N.
   199	type Hub struct {
   200		db       Querier
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rn \"reason IN\\|reason in\\|CHECK (reason\\|variant\" backend/internal/migrations/*.sql | head -20; grep -rn \"Reason[A-Za-z]* *= *\\\"\" backend/internal/dispatch/state.go | head -20"
}
```

#### Araç sonucu

```
backend/internal/migrations/00003_campaigns_and_queue.sql:163:    CHECK (status <> 'failed' OR reason IN ('rejected', 'exhausted', 'outcome_unknown', 'render_limit', 'payload_mismatch')),
backend/internal/migrations/00003_campaigns_and_queue.sql:164:    CHECK (status <> 'skipped' OR reason IN ('no_consent', 'invalid_contact')),
backend/internal/migrations/00009_content_languages.sql:10:ALTER TABLE content_versions ADD COLUMN variants jsonb NOT NULL DEFAULT '{}'
backend/internal/migrations/00009_content_languages.sql:11:    CONSTRAINT content_versions_variants_check
backend/internal/migrations/00009_content_languages.sql:12:    CHECK (jsonb_typeof(variants) = 'object' AND variants - 'tr_b' - 'en' - 'en_b' = '{}'::jsonb
backend/internal/migrations/00009_content_languages.sql:14:        AND (NOT variants ? 'tr_b' OR (variants -> 'tr_b') ?& ARRAY['sms_text', 'email_subject', 'email_body']) AND (NOT variants ? 'en' OR (variants -> 'en') ?& ARRAY['sms_text', 'email_subject', 'email_body']) AND (NOT variants ? 'en_b' OR (variants -> 'en_b') ?& ARRAY['sms_text', 'email_subject', 'email_body']));
backend/internal/migrations/00009_content_languages.sql:16:ALTER TABLE messages ADD COLUMN variant text NOT NULL DEFAULT 'tr'
backend/internal/migrations/00009_content_languages.sql:17:    CONSTRAINT messages_variant_check
backend/internal/migrations/00009_content_languages.sql:18:    CHECK (variant IN ('tr', 'tr_b', 'en', 'en_b'));
backend/internal/migrations/00010_ab_test.sql:4:-- campaign and the person (messages.variant: tr_b, en_b).
```

### Araç çağrısı: Bash

```
{
 "command": "grep -n \"variants/\\|/variants\\|SetKeys\\|func (s \\*Service) PutContent\" -A3 backend/internal/campaign/content.go | head -40; grep -rn \"func.*Fields()\" -A15 backend/internal/campaign/content.go | head -30"
}
```

#### Araç sonucu

```
164:	keys := content.SetKeys(j.lease.languages, j.lease.ab)
165-	step := ContentStep(j.env, j.lease.brief, j.audience, j.lease.channels, keys, obs)
166-	res, err := j.s.runner.Run(ctx, step, j.s.recorder(j.id))
167-	if err != nil {
--
206:	for _, key := range content.SetKeys(j.lease.languages, j.lease.ab) {
207-		for _, f := range []string{content.FieldSMS, content.FieldSubject, content.FieldBody} {
208-			out = append(out, content.FieldName(key, f))
209-		}
--
247:func (s *Service) PutContent(ctx context.Context, id string, version int, in ContentInput) (Detail, error) {
248-	if !ids.Valid(id) {
249-		return Detail{}, notFound()
250-	}
--
267:	allowed := content.SetKeys(c.ContentLanguages, c.ABTest)
268-	set := content.Set{content.SetTR: in.Content}
269-	for k, v := range in.Variants {
270-		if !slices.Contains(allowed, k) || k == content.SetTR {
--
272:				{Path: "/variants/" + textx.Truncate(k, 10), Code: jsonx.CodeSchemaViolation, Params: map[string]any{"enum": allowed}}})
273-		}
274-		set[k] = v
275-	}
backend/internal/campaign/content.go:204:func (j *ContentJob) Fields() []string {
backend/internal/campaign/content.go-205-	var out []string
backend/internal/campaign/content.go-206-	for _, key := range content.SetKeys(j.lease.languages, j.lease.ab) {
backend/internal/campaign/content.go-207-		for _, f := range []string{content.FieldSMS, content.FieldSubject, content.FieldBody} {
backend/internal/campaign/content.go-208-			out = append(out, content.FieldName(key, f))
backend/internal/campaign/content.go-209-		}
backend/internal/campaign/content.go-210-	}
backend/internal/campaign/content.go-211-	return out
backend/internal/campaign/content.go-212-}
backend/internal/campaign/content.go-213-
backend/internal/campaign/content.go-214-// Close releases the lease if the job still holds it; it is safe to call
backend/internal/campaign/content.go-215-// more than once.
backend/internal/campaign/content.go-216-func (j *ContentJob) Close() {
backend/internal/campaign/content.go-217-	j.mu.Lock()
backend/internal/campaign/content.go-218-	defer j.mu.Unlock()
backend/internal/campaign/content.go-219-	if j.released {
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rn \"func FieldName\\|func SetKeys\" -A14 backend/internal/content/*.go | head -40"
}
```

#### Araç sonucu

```
backend/internal/content/sets.go:41:func SetKeys(languages []string, ab bool) []string {
backend/internal/content/sets.go-42-	var keys []string
backend/internal/content/sets.go-43-	for _, key := range SetOrder {
backend/internal/content/sets.go-44-		lang := LangOf(key)
backend/internal/content/sets.go-45-		if lang != SetTR && !slices.Contains(languages, lang) {
backend/internal/content/sets.go-46-			continue
backend/internal/content/sets.go-47-		}
backend/internal/content/sets.go-48-		if strings.HasSuffix(key, "_b") && !ab {
backend/internal/content/sets.go-49-			continue
backend/internal/content/sets.go-50-		}
backend/internal/content/sets.go-51-		keys = append(keys, key)
backend/internal/content/sets.go-52-	}
backend/internal/content/sets.go-53-	return keys
backend/internal/content/sets.go-54-}
backend/internal/content/sets.go-55-
--
backend/internal/content/sets.go:70:func FieldName(key, field string) string {
backend/internal/content/sets.go-71-	if key == SetTR {
backend/internal/content/sets.go-72-		return field
backend/internal/content/sets.go-73-	}
backend/internal/content/sets.go-74-	return key + "__" + field
backend/internal/content/sets.go-75-}
backend/internal/content/sets.go-76-
backend/internal/content/sets.go-77-// IssuePath is where an issue of a set's text points: "/sms_text" for the
backend/internal/content/sets.go-78-// Turkish set, "/en/sms_text" for the others.
backend/internal/content/sets.go-79-func IssuePath(key, field string) string {
backend/internal/content/sets.go-80-	if key == SetTR {
backend/internal/content/sets.go-81-		return "/" + field
backend/internal/content/sets.go-82-	}
backend/internal/content/sets.go-83-	return "/" + key + "/" + field
backend/internal/content/sets.go-84-}
```

### Araç çağrısı: Bash

```
{
 "command": "ls backend/internal/llm/prompts/; grep -rn \"content.v[0-9]\\|segment.v[0-9]\" backend/internal/llm/*.go backend/internal/campaign/*.go | grep -v _test | head"
}
```

#### Araç sonucu

```
content.v1.txt
content.v2.txt
segment.v1.txt
backend/internal/llm/prompt.go:13:	PromptSegmentV1 = "segment.v1"
backend/internal/llm/prompt.go:14:	PromptContentV1 = "content.v1"
backend/internal/llm/prompt.go:16:	PromptContentV2 = "content.v2"
backend/internal/campaign/content.go:460:// ContentStep is the content.v2 step for a campaign (D30: every set asked): the prompt, the schema,
backend/internal/campaign/generate.go:198:// SegmentStep is the segment.v1 step for a brief: the prompt, the schema sent
backend/internal/campaign/service.go:283:// channel_hint?}) into a segment.v1 document with status ok.
```

## Ajan · 2026-12-01 15:52:14

Now metrics and mockllm.

### Araç çağrısı: Bash

```
{
 "command": "grep -n 'Name:\\|\"scc_\\|Namespace\\|Help:\\|\\[\\]string{' backend/internal/metrics/metrics.go"
}
```

#### Araç sonucu

```
48:			Name: "scc_send_attempts_total", Help: "Provider attempts recorded, by outcome.",
49:		}, []string{"channel", "outcome"}),
51:			Name: "scc_provider_responses_total", Help: `Provider HTTP status of recorded attempts; "none" when no answer came.`,
52:		}, []string{"channel", "code"}),
54:			Name: "scc_send_retries_total", Help: "Attempts that scheduled another attempt.",
55:		}, []string{"channel"}),
57:			Name: "scc_messages_finished_total", Help: "Messages that reached a final status, with the reason of failed and skipped ones.",
58:		}, []string{"channel", "status", "reason"}),
60:			Name: "scc_send_slot_misses_total", Help: "Sends that took a new slot: later than their slot (a late reservation reply included) or sooner than the worker's own pace allows (D2).",
61:		}, []string{"channel"}),
63:			Name: "scc_lease_reclaims_total", Help: "In-flight messages taken again after their lease expired (S12-S14, S38).",
64:		}, []string{"channel"}),
66:			Name: "scc_send_attempt_duration_seconds", Help: "Provider request duration of recorded attempts.",
68:		}, []string{"channel"}),
144:		messages: prometheus.NewDesc("scc_messages", "Messages by channel and status (all campaigns).", []string{"channel", "status"}, nil),
145:		depth:    prometheus.NewDesc("scc_queue_depth", "Messages waiting to be sent: pending, retry and in flight.", []string{"channel"}, nil),
146:		oldest:   prometheus.NewDesc("scc_queue_oldest_seconds", "Age of the oldest due pending or retry message.", []string{"channel"}, nil),
147:		up:       prometheus.NewDesc("scc_queue_scrape_ok", "1 when the queue gauges could be read from the database.", nil, nil),
203:	for _, c := range []string{"sms", "email"} {
226:			Name: "scc_llm_calls_total", Help: "Model calls recorded in llm_calls, by step, kind and outcome.",
227:		}, []string{"step", "kind", "outcome"}),
229:			Name: "scc_llm_call_duration_seconds", Help: "Duration of recorded model calls.", Buckets: buckets,
230:		}, []string{"step"}),
232:			Name: "scc_llm_first_event_seconds", Help: "Time to the first streamed event of recorded calls.", Buckets: buckets,
233:		}, []string{"step"}),
235:			Name: "scc_llm_tokens_total", Help: "Tokens of recorded model calls.",
236:		}, []string{"step", "direction"}),
238:			Name: "scc_llm_validation_failures_total", Help: "Model answers that failed validation (schema or content rules).",
239:		}, []string{"step"}),
241:			Name: "scc_llm_fallbacks_total", Help: "Calls answered by the fallback model after a refusal.",
242:		}, []string{"step"}),
244:			Name: "scc_llm_runs_total", Help: "Finished generation runs (up to five calls each), by result.",
245:		}, []string{"step", "result"}),
297:			Name: "scc_http_requests_total", Help: "API requests by route pattern and status.",
298:		}, []string{"route", "code"}),
300:			Name: "scc_http_request_duration_seconds", Help: "API request duration by route pattern (streams included).",
302:		}, []string{"route"}),
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 60,140p backend/internal/metrics/metrics.go; grep -rn \"outcome IN\\|outcome in\" backend/internal/migrations/*.sql | head"
}
```

#### Araç sonucu

```
			Name: "scc_send_slot_misses_total", Help: "Sends that took a new slot: later than their slot (a late reservation reply included) or sooner than the worker's own pace allows (D2).",
		}, []string{"channel"}),
		reclaims: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "scc_lease_reclaims_total", Help: "In-flight messages taken again after their lease expired (S12-S14, S38).",
		}, []string{"channel"}),
		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name: "scc_send_attempt_duration_seconds", Help: "Provider request duration of recorded attempts.",
			Buckets: []float64{.025, .05, .1, .25, .5, 1, 2.5, 5},
		}, []string{"channel"}),
	}
	r.MustRegister(s.attempts, s.responses, s.retries, s.finished, s.slotMisses, s.reclaims, s.duration)
	return s
}

// Result is one committed result write.
type Result struct {
	Channel    string
	Attempted  bool   // an attempt row was written
	Outcome    string // attempt outcome
	HTTPStatus int    // 0 when no answer came
	Latency    time.Duration
	Status     string // the message's new status
	Reason     string
}

// Recorded counts a result whose guarded write committed.
func (s *Send) Recorded(r Result) {
	if s == nil {
		return
	}
	if r.Attempted {
		s.attempts.WithLabelValues(r.Channel, r.Outcome).Inc()
		code := "none"
		if r.HTTPStatus > 0 {
			code = strconv.Itoa(r.HTTPStatus)
		}
		s.responses.WithLabelValues(r.Channel, code).Inc()
		s.duration.WithLabelValues(r.Channel).Observe(r.Latency.Seconds())
	}
	switch r.Status {
	case "retry":
		s.retries.WithLabelValues(r.Channel).Inc()
	case "sent", "failed", "skipped":
		s.finished.WithLabelValues(r.Channel, r.Status, r.Reason).Inc()
	}
}

// Skipped counts messages skipped before any send (no consent, no contact,
// render limit) once their write committed.
func (s *Send) Skipped(channel, status, reason string, n int) {
	if s == nil || n == 0 {
		return
	}
	s.finished.WithLabelValues(channel, status, reason).Add(float64(n))
}

// SlotMiss counts a send that took a new slot.
func (s *Send) SlotMiss(channel string) {
	if s != nil {
		s.slotMisses.WithLabelValues(channel).Inc()
	}
}

// Reclaimed counts messages leased again after an expired lease.
func (s *Send) Reclaimed(channel string, n int) {
	if s != nil && n > 0 {
		s.reclaims.WithLabelValues(channel).Add(float64(n))
	}
}

// Queue reads the queue's state from the database at scrape time: messages
// by channel and status, the due backlog and the age of its oldest message.
type Queue struct {
	pool     *pgxpool.Pool
	messages *prometheus.Desc
	depth    *prometheus.Desc
	oldest   *prometheus.Desc
	up       *prometheus.Desc
}

// NewQueue registers the queue gauges.
backend/internal/migrations/00003_campaigns_and_queue.sql:79:    outcome           text NOT NULL CHECK (outcome IN ('valid', 'invalid', 'uninterpretable', 'refusal', 'max_tokens',
backend/internal/migrations/00004_mock_provider.sql:28:    outcome     text NOT NULL CHECK (outcome IN ('accepted', 'replayed', 'in_progress', 'payload_mismatch',
backend/internal/migrations/00005_send_attempts.sql:13:    outcome       text NOT NULL CHECK (outcome IN ('accepted', 'replayed', 'retryable', 'ambiguous',
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 78,82p backend/internal/migrations/00003_campaigns_and_queue.sql; sed -n 12,16p backend/internal/migrations/00005_send_attempts.sql; grep -rn \"outcome\" backend/internal/migrations/*.sql | grep -i \"alter\\|check\" | head"
}
```

#### Araç sonucu

```
    refusal_category  text,
    outcome           text NOT NULL CHECK (outcome IN ('valid', 'invalid', 'uninterpretable', 'refusal', 'max_tokens',
                                                       'retryable_error', 'timeout', 'rejected', 'canceled')),
    error_code        text,
    validation_errors jsonb,
    http_status   smallint,
    outcome       text NOT NULL CHECK (outcome IN ('accepted', 'replayed', 'retryable', 'ambiguous',
                                                   'rejected', 'payload_mismatch')),
    provider_code text CHECK (char_length(provider_code) <= 40),
    created_at    timestamptz NOT NULL DEFAULT clock.app_now(),
backend/internal/migrations/00004_mock_provider.sql:28:    outcome     text NOT NULL CHECK (outcome IN ('accepted', 'replayed', 'in_progress', 'payload_mismatch',
backend/internal/migrations/00005_send_attempts.sql:13:    outcome       text NOT NULL CHECK (outcome IN ('accepted', 'replayed', 'retryable', 'ambiguous',
backend/internal/migrations/00003_campaigns_and_queue.sql:79:    outcome           text NOT NULL CHECK (outcome IN ('valid', 'invalid', 'uninterpretable', 'refusal', 'max_tokens',
backend/internal/migrations/00003_campaigns_and_queue.sql:163:    CHECK (status <> 'failed' OR reason IN ('rejected', 'exhausted', 'outcome_unknown', 'render_limit', 'payload_mismatch')),
```

### Araç çağrısı: Bash

```
{
 "command": "grep -n \"Scenarios\" -A25 backend/internal/mockllm/mockllm.go | head -50"
}
```

#### Araç sonucu

```
4:// campaign texts. Scenarios make it fail in each documented way; a brief
5-// picks one with a [mock:<name>] directive, MOCK_LLM_SCENARIO sets the
6-// default.
7-package mockllm
8-
9-import (
10-	"bytes"
11-	"context"
12-	"crypto/rand"
13-	"crypto/sha256"
14-	"encoding/binary"
15-	"encoding/hex"
16-	"encoding/json"
17-	"fmt"
18-	"io"
19-	"log/slog"
20-	mrand "math/rand/v2"
21-	"net/http"
22-	"slices"
23-	"strings"
24-	"sync"
25-	"time"
26-
27-	"scc/internal/httpx"
28-	"scc/internal/llm"
29-)
--
38:// Scenarios are the selectable behaviours. A "_once" scenario breaks the first
39-// call of every generation; its repair or retry succeeds, so the demo shows
40-// the recovery each time the same brief is generated again.
41:var Scenarios = []string{
42-	"ok",
43-	"invalid_json", "invalid_json_once",
44-	"markdown_fence", "extra_text", "empty", "schema_violation", "empty_rule",
45-	"sql_injection", "sql_injection_once",
46-	"max_tokens", "refusal", "fallback",
47-	"rate_limited", "rate_limited_once", "rate_limited_long", "overloaded", "server_error", "flaky",
48-	// Final answers the API gives without a retry (R26d): 400, 402, 403, 404.
49-	"bad_request", "billing", "forbidden", "model_not_found",
50-	"slow", "uninterpretable",
51-	// Content (R12, R8c, R10b) and streams (R7d, R26a).
52-	"wrong_discount", "invented_link", "sms_too_long", "sms_too_long_once", "unknown_variable",
53-	"stream_error", "stream_error_once", "cut", "slow_stream", "slow_thinking", "stall", "ping_gap",
54-}
55-
56-// Deps are the mock LLM's dependencies.
57-type Deps struct {
58-	Log *slog.Logger
59-	// Scenario is the default scenario (MOCK_LLM_SCENARIO).
60-	Scenario string
```

### Araç çağrısı: Bash

```
{
 "command": "grep -n \"unknown scenario\\|unknown_scenario\\|!slices.Contains(Scenarios\" -B2 -A6 backend/internal/mockllm/mockllm.go | head -30; grep -n \"rate_limited_long\\|retry-after\\|120\" backend/internal/mockllm/mockllm.go | head"
}
```

#### Araç sonucu

```
190-		scenario = mm[1]
191-	}
192:	if !slices.Contains(Scenarios, scenario) {
193:		writeError(w, badRequest("mock-llm: unknown scenario %q; known: %s", scenario, strings.Join(Scenarios, ", ")))
194-		return
195-	}
196-	repair := len(env.Repair) > 0 && string(env.Repair) != "null"
197-	key := sha256.Sum256(body)
198-	n := m.sighting(key)
199-	m.d.Log.Info("mock-llm request", "scenario", scenario, "sighting", n, "repair", repair, "stream", stream)
47:	"rate_limited", "rate_limited_once", "rate_limited_long", "overloaded", "server_error", "flaky",
349:	case "rate_limited_long":
```

### Araç çağrısı: Bash

```
{
 "command": "cat -n web/src/api/types.ts"
}
```

#### Araç sonucu

```
     1	// Shapes of the API responses (docs/api.md).
     2	
     3	import type { FieldError } from './client'
     4	
     5	export type CampaignStatus = 'draft' | 'approved' | 'scheduled' | 'sending' | 'completed' | 'completed_with_failures'
     6	export type ChannelName = 'sms' | 'email'
     7	
     8	export interface Condition {
     9	  field: string
    10	  op: string
    11	  values?: string[]
    12	  value?: number
    13	  window_days?: number
    14	}
    15	
    16	export interface Rule {
    17	  schema_version: string
    18	  status: 'ok' | 'uninterpretable'
    19	  reason: string
    20	  conditions: Condition[]
    21	  unmapped: string[]
    22	  channel_hint: 'sms' | 'email' | 'both' | 'none'
    23	}
    24	
    25	export interface Excluded {
    26	  no_consent: number
    27	  invalid_contact: number
    28	  duplicate_address: number
    29	}
    30	
    31	export interface ChannelCounts {
    32	  reachable: number
    33	  excluded: Excluded
    34	}
    35	
    36	export interface Counts {
    37	  as_of: string
    38	  total_users: number
    39	  matched: number
    40	  sms: ChannelCounts
    41	  email: ChannelCounts
    42	}
    43	
    44	export interface Warning {
    45	  id: string
    46	  code: string
    47	  params?: Record<string, unknown>
    48	}
    49	
    50	/** How an LLM-made version was produced (attempts include repairs). */
    51	export interface LLMInfo {
    52	  attempts: number
    53	  provider: 'mock' | 'claude'
    54	  model: string
    55	  served_model: string
    56	  fallback_used: boolean
    57	}
    58	
    59	export interface SegmentVersion {
    60	  id: string
    61	  seq: number
    62	  source: 'llm' | 'human'
    63	  rule: Rule
    64	  counts: Counts
    65	  warnings: Warning[]
    66	  llm?: LLMInfo
    67	  created_at: string
    68	}
    69	
    70	/** The body of PUT /segment: values corrected by a person (Y7). */
    71	export interface SegmentInput {
    72	  conditions: Condition[]
    73	  unmapped: string[]
    74	  channel_hint: Rule['channel_hint']
    75	}
    76	
    77	/** The three texts; they are templates with {{first_name}}, {{last_name}}, {{city}}. */
    78	export interface ContentTexts {
    79	  sms_text: string
    80	  email_subject: string
    81	  email_body: string
    82	}
    83	
    84	export type ContentField = keyof ContentTexts
    85	
    86	export interface ContentWarning {
    87	  id: string
    88	  code: string
    89	  params?: Record<string, unknown>
    90	}
    91	
    92	/** A text set key (D30): "tr", "en"; later "tr_b", "en_b" (A/B). */
    93	export type SetKey = string
    94	
    95	export interface ContentVersion {
    96	  id: string
    97	  seq: number
    98	  source: 'llm' | 'human'
    99	  content: ContentTexts
   100	  /** The other text sets (D30): "en" for English speakers. */
   101	  variants?: Record<SetKey, ContentTexts>
   102	  variant_lengths?: Record<SetKey, { sms: number; subject: number; body: number }>
   103	  warnings: ContentWarning[]
   104	  /** Worst-case lengths (Y4). */
   105	  lengths: { sms: number; subject: number; body: number }
   106	  digest: string
   107	  llm?: LLMInfo
   108	  created_at: string
   109	}
   110	
   111	/** How the server measures (Y4): footer and the audience's longest values. */
   112	export interface ContentEnv {
   113	  sms_footer: string
   114	  variables: { name: string; fallback: string }[]
   115	  /** The variables with each language's fallbacks (D30). */
   116	  variables_by_language?: Record<string, { name: string; fallback: string }[]>
   117	  bounds: { sms: Record<string, number>; email: Record<string, number> }
   118	}
   119	
   120	/** A soft finding approval must accept by its id (R13g). */
   121	export interface ReadyWarning {
   122	  id: string
   123	  source: 'segment' | 'content'
   124	  code: string
   125	  params?: Record<string, unknown>
   126	}
   127	
   128	/** Whether a draft can be approved now, measured in the audience of now. */
   129	export interface Readiness {
   130	  ready: boolean
   131	  blockers: { code: string; params?: Record<string, unknown>; errors?: FieldError[] }[]
   132	  warnings: ReadyWarning[]
   133	}
   134	
   135	/** The approval record (R13e). */
   136	export interface Approval {
   137	  approved_at: string
   138	  approved_by: string
   139	  channels: ChannelName[]
   140	  sms_footer: string
   141	  accepted_warnings: ReadyWarning[]
   142	  note: string | null
   143	}
   144	
   145	export interface CampaignDetail {
   146	  id: string
   147	  brief: string
   148	  channels: ChannelName[]
   149	  cta_url: string | null
   150	  status: CampaignStatus
   151	  version: number
   152	  created_at: string
   153	  updated_at: string
   154	  send_started_at: string | null
   155	  completed_at: string | null
   156	  generation: { in_progress: boolean }
   157	  /** The languages the campaign writes for (D30): ["tr"] or ["tr", "en"]. */
   158	  content_languages?: string[]
   159	  /** A second text set per language, each language split in two (D30, R53). */
   160	  ab_test?: boolean
   161	  segment: SegmentVersion | null
   162	  content: ContentVersion | null
   163	  content_env: ContentEnv | null
   164	  readiness: Readiness | null
   165	  approval: Approval | null
   166	  /** The plan of a scheduled send (D28): set while scheduled, kept after the start and when it could not start. */
   167	  schedule?: SendPlan | null
   168	}
   169	
   170	/** A planned send (D28). */
   171	export interface SendPlan {
   172	  send_at: string
   173	  /** Reachable people per approved channel when the plan was made. */
   174	  estimate: Partial<Record<ChannelName, number>>
   175	  /** Why a due plan did not start. */
   176	  failure: 'audience_empty' | null
   177	}
   178	
   179	/** The answer of POST /send. */
   180	export interface SendResult {
   181	  id: string
   182	  status: CampaignStatus
   183	  version: number
   184	  send_started_at: string
   185	  queued: Partial<Record<ChannelName, number>>
   186	}
   187	
   188	export interface Counters {
   189	  total: number
   190	  pending: number
   191	  in_flight: number
   192	  retry: number
   193	  sent: number
   194	  failed: number
   195	  skipped: number
   196	}
   197	
   198	/** One channel of the live status (R20a). */
   199	export interface ChannelSnapshot extends Counters {
   200	  sent_per_s: number
   201	  requests_per_s: number
   202	  attempts: number
   203	  throttled: number
   204	}
   205	
   206	/** The live status of a send (D7, R21a). */
   207	export interface Snapshot {
   208	  seq: number
   209	  campaign_id: string
   210	  status: CampaignStatus
   211	  version: number
   212	  /** Sending, but the worker has not created the messages yet (R14a). */
   213	  expanding?: boolean
   214	  totals: Counters
   215	  channels: Partial<Record<ChannelName, ChannelSnapshot>>
   216	  failure_reasons: Record<string, number>
   217	  skip_reasons: Record<string, number>
   218	  /** Counters per text set when there is more than one (D30). */
   219	  variants?: Record<string, Counters>
   220	  progress: number
   221	  as_of: string
   222	  /** The database could not be read: the last numbers, not the numbers of now. */
   223	  stale?: boolean
   224	}
   225	
   226	export interface Rendered {
   227	  user_id?: number
   228	  sms: string
   229	  sms_length: number
   230	  email_subject: string
   231	  email_body: string
   232	  subject_length: number
   233	  body_length: number
   234	  /** The text set this recipient gets (D30). */
   235	  variant?: string
   236	}
   237	
   238	export interface Preview {
   239	  worst_case: Rendered
   240	  /** The other sets' worst cases (D30). */
   241	  worst_cases?: Record<string, Rendered>
   242	  recipient: Rendered | null
   243	  recipients: { id: number; first_name: string; last_name: string }[]
   244	}
   245	
   246	export interface CampaignSummary {
   247	  id: string
   248	  brief_excerpt: string
   249	  status: CampaignStatus
   250	  channels: ChannelName[]
   251	  version: number
   252	  created_at: string
   253	  updated_at: string
   254	  /** The planned moment of a scheduled campaign (D28). */
   255	  send_at?: string | null
   256	}
   257	
   258	export interface City {
   259	  code: string
   260	  display: string
   261	}
   262	
   263	export interface Meta {
   264	  llm: { provider: 'mock' | 'claude'; reason: string; model: string }
   265	  limits: { brief_min: number; brief_max: number; sms: number; email_subject: number; email_body: number }
   266	  cities: City[]
   267	  languages: string[]
   268	  segment_fields: { name: string; kind: 'set' | 'count'; ops: string[] }[]
   269	  send_rate_per_second?: number
   270	}
   271	
   272	// One recorded model call of a campaign (R32d): what the model produced and
   273	// what the validators said. raw_output is data, shown as text only (R30b).
   274	export interface LLMCall {
   275	  id: string
   276	  step: 'segment' | 'content'
   277	  run_id: string
   278	  attempt: number
   279	  kind: 'initial' | 'retry' | 'repair'
   280	  outcome: string
   281	  provider: string
   282	  prompt_version: string
   283	  model: string
   284	  served_model: string | null
   285	  fallback_used: boolean
   286	  effort: string
   287	  stream: boolean
   288	  latency_ms: number
   289	  first_event_ms: number | null
   290	  http_status: number | null
   291	  input_tokens: number | null
   292	  output_tokens: number | null
   293	  stop_reason: string | null
   294	  refusal_category: string | null
   295	  error_code: string | null
   296	  validation_errors: { path: string; code: string; params?: Record<string, unknown> }[]
   297	  raw_output: string | null
   298	  created_at: string
   299	}
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rnE \"BriefMin|BriefMax|MaxApprovalNote|demo-operator\" backend/internal/campaign/*.go | grep -E \"=|const\" | grep -v _test | head; grep -rnE \"MaxConditions|MinWindowDays|MaxWindowDays|MaxCount|maxCities|MaxCities|MaxLanguages|maxValues|MaxFieldErrors|maxIssues\" backend/internal/segment/*.go | grep -E \"= \" | grep -v _test | head; grep -rnE \"Hour|ttl|TTL\" backend/internal/idem/*.go | grep -v _test | head -5; grep -rnE \"genLease|GenLease|120 \\* time|2 \\* time.Minute\" backend/internal/campaign/*.go | grep -v _test | head -5; grep -rnE \"MaxRepairs|MaxRetries|MaxCalls|CallTimeout|30 \\* time.Second\" backend/internal/llm/runner.go | head"
}
```

#### Araç sonucu

```
backend/internal/campaign/approve.go:89:const Actor = "demo-operator"
backend/internal/campaign/approve.go:92:const MaxApprovalNote = 500
backend/internal/campaign/approve.go:206:	if n := textx.Len(note); n > MaxApprovalNote {
backend/internal/campaign/service.go:29:	BriefMin = 10
backend/internal/campaign/service.go:30:	BriefMax = 2000
backend/internal/segment/rule.go:48:	MaxConditions  = 20
backend/internal/segment/rule.go:53:	MinWindowDays  = 1
backend/internal/segment/rule.go:54:	MaxWindowDays  = 365
backend/internal/segment/rule.go:55:	MaxCount       = 1000
backend/internal/campaign/repo.go:37:	GenLeaseUntil    *time.Time     `json:"-"`
backend/internal/campaign/repo.go:89:		&c.ApprovalNote, &accepted, &c.GenLeaseUntil, &c.SendStartedAt, &c.CompletedAt,
backend/internal/llm/runner.go:47:	MaxRetries = 2
backend/internal/llm/runner.go:48:	MaxRepairs = 2
backend/internal/llm/runner.go:49:	MaxCalls   = 5
backend/internal/llm/runner.go:55:	DefaultCallTimeout = 30 * time.Second
backend/internal/llm/runner.go:205:	// CallTimeout bounds one call, StepTimeout the whole step; zero means the
backend/internal/llm/runner.go:207:	CallTimeout time.Duration
backend/internal/llm/runner.go:223:	if cfg.CallTimeout <= 0 {
backend/internal/llm/runner.go:224:		cfg.CallTimeout = DefaultCallTimeout
backend/internal/llm/runner.go:265:	for n := 1; n <= MaxCalls; n++ {
backend/internal/llm/runner.go:309:			if repairs == MaxRepairs {
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 44,60p backend/internal/segment/rule.go; grep -rnE \"interval|hours|24\" backend/internal/idem/*.go | grep -v _test | head -5; grep -rnE \"lease|Lease\" backend/internal/campaign/generate.go backend/internal/campaign/service.go | grep -iE \"second|minute|interval|const\" | head -5"
}
```

#### Araç sonucu

```
}

// Limits (R3c, D5).
const (
	MaxConditions  = 20
	MaxValues      = 50
	MaxUnmapped    = 10
	MaxUnmappedLen = 200
	MaxReasonLen   = 300
	MinWindowDays  = 1
	MaxWindowDays  = 365
	MaxCount       = 1000
)
backend/internal/idem/idem.go:109:// Sweep deletes the records older than olderThan (D13: 24 h).
backend/internal/idem/idem.go:114:		WHERE created_at < clock.app_now() - $1::bigint * interval '1 microsecond'`, olderThan.Microseconds())
backend/internal/campaign/generate.go:23:// LeaseDuration is the generation lease in seconds (R33d). It outlasts a
backend/internal/campaign/generate.go:26:const LeaseDuration = 120
```

### Araç çağrısı: Bash

```
{
 "command": "grep -n \"func (s \\*Service) List\" -A30 backend/internal/campaign/*.go | grep -nE \"limit|status|Validation|/status|100|20\" | head -15"
}
```

#### Araç sonucu

```
1:backend/internal/campaign/service.go:346:func (s *Service) List(ctx context.Context, limit int, rawCursor, status string) ([]Summary, string, error) {
2:backend/internal/campaign/service.go-347-	if limit <= 0 || limit > 100 {
3:backend/internal/campaign/service.go-348-		limit = 20
5:backend/internal/campaign/service.go-350-	// D29: an optional status filter, one of the state machine's statuses.
6:backend/internal/campaign/service.go-351-	if status != "" && !slices.Contains(Statuses, Status(status)) {
7:backend/internal/campaign/service.go-352-		return nil, "", apperr.New(apperr.ValidationFailed, "unknown status").WithFields([]apperr.Field{
8:backend/internal/campaign/service.go-353-			{Path: "/status", Code: jsonx.CodeSchemaViolation, Params: map[string]any{"enum": Statuses}}})
14:backend/internal/campaign/service.go-359-			return nil, "", apperr.New(apperr.ValidationFailed, "invalid cursor")
18:backend/internal/campaign/service.go-363-	items, err := list(ctx, s.db, limit+1, after, status)
23:backend/internal/campaign/service.go-368-	if len(items) > limit {
24:backend/internal/campaign/service.go-369-		items = items[:limit]
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 328,420p backend/internal/campaign/content.go | grep -nE \"LIMIT|20|NotFound|notFound|ContentRequired|SegmentRequired|apperr\" "
}
```

#### Araç sonucu

```
6:		return Preview{}, notFound()
13:		return Preview{}, apperr.New(apperr.ContentRequired, "the campaign has no content yet")
16:		return Preview{}, apperr.New(apperr.SegmentRequired, "the campaign has no audience yet")
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 328,460p backend/internal/campaign/content.go"
}
```

#### Araç sonucu

```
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
// choice in SQL.
func variantFor(c Campaign, cv *ContentVersion, language string, userID int64) string {
	key := content.SetTR
	if language == "en" && contains(c.ContentLanguages, "en") {
		if _, ok := cv.Variants[content.SetEN]; ok {
			key = content.SetEN
		}
	}
	if c.ABTest && abBucket(c.ID, userID) == 1 {
		if _, ok := cv.Variants[key+"_b"]; ok {
			key += "_b"
		}
	}
	return key
}

// abBucket is a person's arm of a campaign's A/B test: the first byte of
// md5("<campaign id>:<user id>"), even or odd. Deterministic, so a person
// gets the same arm on every channel and every expansion (D30).
func abBucket(campaignID string, userID int64) int {
	sum := md5.Sum([]byte(campaignID + ":" + strconv.FormatInt(userID, 10)))
	return int(sum[0] % 2)
}

func (s *Service) render(c Campaign, tpl content.Content, key string, smsValues, emailValues map[string]string, unsubscribe string, sms, email bool) Rendered {
	out := Rendered{Variant: key}
	lang := content.LangOf(key)
	if sms && contains(c.Channels, "sms") {
		out.SMS = content.SMS(content.RenderLang(tpl.SMSText, smsValues, lang), s.messages.SMSFooter)
		out.SMSLength = textx.Len(out.SMS)
	}
	if email && contains(c.Channels, "email") {
		out.EmailSubject = content.RenderLang(tpl.EmailSubject, emailValues, lang)
		body := content.RenderLang(tpl.EmailBody, emailValues, lang)
		out.EmailBody = content.EmailBodyLang(body, c.CTAURL, unsubscribe, lang)
		out.SubjectLen, out.BodyLen = textx.Len(out.EmailSubject), textx.Len(body)
	}
	return out
}

// unsubscribeURL is the link the e-mail of a recipient will carry: the
// message id is the one the worker's expansion will create (D3, D15).
func (s *Service) unsubscribeURL(ctx context.Context, campaignID string, userID int64) (string, error) {
	var messageID string
	if err := s.db.QueryRow(ctx, `SELECT message_id($1, 'email', $2)::text`, campaignID, userID).Scan(&messageID); err != nil {
		return "", err
	}
	return content.UnsubscribeURL(s.messages.PublicBaseURL, s.messages.UnsubscribeKey, messageID), nil
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// ContentStep is the content.v2 step for a campaign (D30: every set asked): the prompt, the schema,
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rn \"func recipients\\|func recipient(\" -A25 backend/internal/campaign/*.go | grep -nE \"LIMIT|NotFound|notFound|apperr\" | head"
}
```

#### Araç sonucu

```
9:backend/internal/campaign/content_repo.go-98-		WHERE `+where+` AND `+reachableOn(channels)+` ORDER BY u.id LIMIT 20`, b.Args()...)
43:backend/internal/campaign/content_repo.go-132-	notInAudience := apperr.New(apperr.NotFound, "the recipient is not in the campaign's audience")
```

### Araç çağrısı: Bash

```
{
 "command": "grep -n \"claude\\|error\\|Errorf\" backend/internal/llmprovider/*.go | grep -v _test | head -15; grep -rn \"kampanyalar\\|abonelik-iptal\" web/src/router/*.ts | head"
}
```

#### Araç sonucu

```
backend/internal/llmprovider/llmprovider.go:7:	"errors"
backend/internal/llmprovider/llmprovider.go:18:	Claude Provider = "claude"
backend/internal/llmprovider/llmprovider.go:26:	ReasonForcedClaude  = "forced_claude"
backend/internal/llmprovider/llmprovider.go:29:// ErrClaudeWithoutKey is returned when LLM_PROVIDER=claude but no key is set.
backend/internal/llmprovider/llmprovider.go:31:var ErrClaudeWithoutKey = errors.New("LLM_PROVIDER=claude requires ANTHROPIC_API_KEY")
backend/internal/llmprovider/llmprovider.go:40:// Resolve maps LLM_PROVIDER (auto, mock or claude; empty means auto) and the
backend/internal/llmprovider/llmprovider.go:42:func Resolve(mode, apiKey string) (Resolution, error) {
backend/internal/llmprovider/llmprovider.go:52:	case "claude":
backend/internal/llmprovider/llmprovider.go:58:	return Resolution{}, fmt.Errorf("invalid LLM_PROVIDER %q: want auto, mock or claude", mode)
web/src/router/index.ts:11:  { path: '/kampanyalar/yeni', name: 'new-campaign', component: NewCampaignView },
web/src/router/index.ts:12:  { path: '/kampanyalar/:id', name: 'campaign', component: CampaignView, props: true },
web/src/router/index.ts:13:  { path: '/abonelik-iptal/:token', name: 'unsubscribe', component: UnsubscribeView, props: true },
```

### Araç çağrısı: Bash

```
{
 "command": "for s in \"İngilizce konuşanlara İngilizce metin gönder\" \"A/B testi: her dilde iki metin\" \"İleri bir zamana planla\" \">Planla<\" \"Planı iptal et\" \"Mesajlar kuyruğa alınıyor\" \"Bu alıcı İngilizce metni alır\" \"İngilizce metin eksik\" \"Metin setleri\" \"Tamamlandı\" \"Tekrar dene\" \"Model kayıtları\" \"Önizle\" \"Planlandı\" \"brief'te olmayan bir oran var\" \"brief'te olmayan bir bağlantı var\"; do printf '%s => ' \"$s\"; grep -rlF \"$s\" web/src | head -2 | tr '\\n' ' '; echo; done; grep -rn \"Valued customer\" backend/internal/content | head -2"
}
```

#### Araç sonucu

```
İngilizce konuşanlara İngilizce metin gönder => web/src/components/LanguageToggle.vue 
A/B testi: her dilde iki metin => web/src/components/ABToggle.vue 
İleri bir zamana planla => web/src/components/SchedulePanel.vue 
>Planla< => 
Planı iptal et => web/src/components/SchedulePanel.vue web/src/views/CampaignView.vue 
Mesajlar kuyruğa alınıyor => web/src/components/SendDashboard.vue 
Bu alıcı İngilizce metni alır => 
İngilizce metin eksik => 
Metin setleri => web/src/components/ContentEditor.vue web/src/components/SendDashboard.vue 
Tamamlandı => web/src/i18n/tr.ts 
Tekrar dene => web/src/stores/campaign.ts web/src/components/SegmentValueForm.vue 
Model kayıtları => web/src/components/LLMCallsPanel.vue 
Önizle => web/src/components/RecipientPreview.vue 
Planlandı => web/src/components/StepRail.vue web/src/__tests__/schedule.spec.ts 
brief'te olmayan bir oran var => web/src/i18n/tr.ts 
brief'te olmayan bir bağlantı var => web/src/i18n/tr.ts 
backend/internal/content/template.go:31:	"en": {"first_name": "Valued customer", "last_name": "", "city": "your city"},
backend/internal/content/sets_test.go:33:	if got := content.RenderLang("Hi {{first_name}}!", map[string]string{}, "en"); got != "Hi Valued customer!" {
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rn \"İngilizce metni\\|İngilizce metin\\b\\|CONTENT_SETS_INCOMPLETE\" web/src --include=*.ts --include=*.vue 2>/dev/null | head; grep -rn \"İngilizce\" web/src/components/RecipientPreview.vue web/src/i18n/*.ts | head; grep -rn \"Planla\" web/src/components/SchedulePanel.vue | head -5"
}
```

#### Araç sonucu

```
(eval):1: no matches found: --include=*.ts
web/src/i18n/errors.ts:101:const setNames: Record<string, string> = { en: 'İngilizce', tr_b: 'Türkçe B', en_b: 'İngilizce B' }
web/src/i18n/tr.ts:82:export const languageLabels: Record<string, string> = { tr: 'Türkçe', en: 'İngilizce' }
web/src/i18n/tr.ts:139:export const setLabels: Record<string, string> = { tr: 'Türkçe', en: 'İngilizce', tr_b: 'Türkçe B', en_b: 'İngilizce B' }
web/src/components/SchedulePanel.vue:178:            Planla
```

### Araç çağrısı: Bash

```
{
 "command": "grep -n \"CONTENT_SETS_INCOMPLETE\" -A4 web/src/i18n/errors.ts | head; grep -n \"alır\\|setLabels\\|variant\" web/src/components/RecipientPreview.vue | head"
}
```

#### Araç sonucu

```
42:  CONTENT_SETS_INCOMPLETE: 'Bir metin seti eksik: içeriği yeniden üretin ya da eksik sekmeyi doldurun.',
43-  AUDIENCE_EMPTY: 'Ulaşılabilecek kimse yok: kitlede izni ve geçerli adresi olan kişi kalmadı.',
44-  CAMPAIGN_SCHEDULED: 'Kampanya planlanmış; değiştirmek için önce planı iptal edin.',
45-  SEND_AT_IN_PAST: 'Geçmiş bir an seçilemez; en az {min_seconds} sn sonrasını seçin.',
46-  SEND_AT_TOO_FAR: 'En fazla {max_days} gün sonrası planlanabilir.',
101:        v-if="shown.variant && shown.variant !== 'tr'"
102:        class="variant"
103:        data-test="preview-variant"
106:          Bu alıcı {{ name(shown.variant) }} metni alır (dili {{ langLabel(shown.variant) }}).
109:          {{ name(shown.variant) }} metnin en kötü durumu.
138:.variant {
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rn \"CONTENT_SETS_INCOMPLETE\\|eksik\" web/src/i18n/tr.ts web/src/components/ApprovalPanel.vue web/src/components/*.vue 2>/dev/null | head"
}
```

#### Araç sonucu

```
web/src/components/CampaignSummary.vue:35:  if (c.content && blockers.value.includes('CONTENT_SETS_INCOMPLETE')) {
web/src/components/CampaignSummary.vue:36:    const missing = ((c.readiness?.blockers.find((b) => b.code === 'CONTENT_SETS_INCOMPLETE')?.params?.missing as string[] | undefined) ?? [])
web/src/components/CampaignSummary.vue:56:  if (blockers.value.includes('CONTENT_SETS_INCOMPLETE')) return { text: 'Eksik metni yazın ya da içeriği yeniden üretin', target: '#step-content', ready: true }
web/src/components/ContentPanel.vue:36:  const b = store.detail?.readiness?.blockers.find((x) => x.code === 'CONTENT_SETS_INCOMPLETE')
web/src/components/ContentEditor.vue:79:  if (props.missing.includes(k) && !changedOf(k)) s += ' · eksik'
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 30,45p web/src/components/CampaignSummary.vue"
}
```

#### Araç sonucu

```
  const list: Check[] = [
    { text: c.segment ? 'Kitle çıkarıldı' : 'Kitle henüz çıkarılmadı', state: c.segment ? 'ok' : 'todo' },
  ]
  if (c.segment && blockers.value.includes('AUDIENCE_EMPTY')) list.push({ text: 'Kitlede ulaşılabilecek kimse yok', state: 'warn' })
  list.push({ text: c.content ? 'İçerik hazır' : 'İçerik henüz yok', state: c.content ? 'ok' : 'todo' })
  if (c.content && blockers.value.includes('CONTENT_SETS_INCOMPLETE')) {
    const missing = ((c.readiness?.blockers.find((b) => b.code === 'CONTENT_SETS_INCOMPLETE')?.params?.missing as string[] | undefined) ?? [])
    const keys = setKeys(c.content_languages, c.ab_test)
    list.push({ text: `Eksik metin: ${missing.map((k) => setLabel(k, keys)).join(', ')}`, state: 'warn' })
  }
  if (c.content && blockers.value.includes('CONTENT_INVALID')) list.push({ text: 'Bir metin sınırı aşıyor', state: 'warn' })
  if (props.dirty) list.push({ text: 'Kaydedilmemiş değişiklik var', state: 'warn' })
  if (warnings.value) list.push({ text: `${warnings.value} uyarı onayda tek tek kabul edilmeli`, state: 'warn' })
  return list
})
```

### Araç çağrısı: Bash

```
{
 "command": "grep -nE \"2000|80|sleep 5|30|20|kill -9|%\" scripts/chaos.sh | sed -n 1,60p"
}
```

#### Araç sonucu

```
10:#                  window above 100 requests per channel, average >= 80/s
11:#   kill-worker    kill -9 the worker at about 30 %, start it again
12:#   provider-down  stop the mock provider for 30 s in the middle of a send
14:#   db-down        stop Postgres for 20 s in the middle of a send
20:port="${WEB_PORT:-8088}"
63:		curl -sS --max-time 20 -o "$work/out" -D "$work/headers" -w '%{http_code}' -X "$method" "$@" "$base$path"
65:		curl -sS --max-time 20 -o "$work/out" -D "$work/headers" -w '%{http_code}' -X "$method" \
79:	printf '%s\n' "$query" | psql_at "$@"
89:	printf '%s' "$1" >"$work/rule.json"
90:	[ "$(call POST /api/campaigns "$work/brief.json")" = 201 ] || return 0
92:	[ "$(call PUT "/api/campaigns/$id/segment" "$work/rule.json" -H 'If-Match: "1"')" = 200 ] || return 0
93:	[ "$(call PUT "/api/campaigns/$id/content" "$work/content.json" -H 'If-Match: "2"')" = 200 ] || return 0
99:		printf '{"acks": %s, "note": "Kaos denemesi: bilerek geniş kitle."}' "$acks" >"$work/approve.json"
101:	[ "$(call POST "/api/campaigns/$id/approve" "$work/approve.json" -H 'If-Match: "3"')" = 200 ] || return 0
105:send() { [ "$(call POST "/api/campaigns/$1/send" "$work/empty.json" -H 'If-Match: "3"')" = 202 ]; }
109:sample='{"conditions":[{"field":"city","op":"in","values":["istanbul"]},{"field":"cart_add_count","op":"gte","value":1,"window_days":30},{"field":"purchase_count","op":"eq","value":0,"window_days":30}]}'
127:	while [ "$i" -lt 120 ]; do
169:	expect "average >= 80/s on channels of 2,000+ (email ${2:-?} at ${3:-?}/s, sms ${5:-?} at ${6:-?}/s)" sh -c \
170:		"awk 'BEGIN { exit !((${2:-0} < 2000 || ${3:-0} >= 80) && (${5:-0} < 2000 || ${6:-0} >= 80) && (${2:-0} >= 2000 || ${5:-0} >= 2000)) }'"
171:	n=$(sql "SELECT count(*) FROM mock_provider.request_log WHERE outcome LIKE 'fault%' AND key IN
181:	echo "== kill-worker: kill -9 at about 30 %, start again (R35b, R35c, R16c)"
184:	wait_share "$id" 30 || bad "kill-worker: 30 % not reached"
188:	sleep 5
198:	echo "== provider-down: the mock provider stops for 30 s, faults off (R35d, S26)"
201:	# four injected faults came in a row (about 4 % of runs): D4 at work, not
206:	wait_share "$id" 20 || bad "provider-down: 20 % not reached"
208:	sleep 30
210:	s=$(wait_done "$id" 300)
219:	echo "== db-down: Postgres stops for 20 s (R35e, S31)"
222:	wait_share "$id" 20 || bad "db-down: 20 % not reached"
226:	sleep 20
229:	until [ "$(call GET /api/campaigns -)" = 200 ] || [ "$i" -ge 60 ]; do
234:	s=$(wait_done "$id" 300)
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rnE \"\\b29\\b|10 ?%|English|en.*500\" backend/internal/api/languages_test.go backend/internal/seed/seed.go | head -10"
}
```

#### Araç sonucu

```
ugrep: warning: backend/internal/seed/seed.go: No such file or directory
backend/internal/api/languages_test.go:28:// english gives a new campaign the English language and the sample audience
backend/internal/api/languages_test.go:65:// The English set is checked like the Turkish one, an issue names it, and
backend/internal/api/languages_test.go:67:func TestTheEnglishSetIsCheckedAndRequired(t *testing.T) {
backend/internal/api/languages_test.go:78:	bad["variants"] = map[string]any{"en": enTexts(strings.Repeat("x", 5001))}
backend/internal/api/languages_test.go:100:// R10f, R54: the preview of an English recipient is the English set with
backend/internal/api/languages_test.go:101:// the English fallbacks and system lines.
backend/internal/api/languages_test.go:119:	// Review V1 #8: the worst case of the English set too.
backend/internal/api/languages_test.go:136:func TestGenerateWritesTheEnglishSet(t *testing.T) {
backend/internal/api/languages_test.go:154:		t.Fatal("no English field streamed")
backend/internal/api/languages_test.go:160:		t.Fatalf("English SMS %q", sms)
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rnE \"\\b29\\b\" backend/internal --include='*_test.go' 2>/dev/null | head; grep -rnE \"29 (kişi|of|English)|291 kişiden 29|29 English\" DECISIONS.md docs | head"
}
```

#### Araç sonucu

```
backend/internal/dispatch/queue_test.go:76:	if m := a[0]; m.Attempts != 0 || m.CrashCount != 0 || m.LeaseLeft < 29*time.Second || m.SinceFirst != nil || m.Address == "" {
backend/internal/policy/agents_test.go:15:// reference", checked 2026-11-29). Claude Code ignores an unknown field
backend/internal/policy/skills_test.go:16:// 2026-11-29). Claude Code ignores an unknown field without an error, so a
DECISIONS.md:1033:- **Bağlam:** Case'in bonuslarından "Kullanıcının diline göre içerik". Seed'de kullanıcıların yaklaşık %10'unun dili İngilizce (`users.language`; örnek brief'in 291 kişilik kitlesinde 29 kişi). Bugüne kadar herkese tek bir Türkçe metin gidiyordu. Kullanıcı A/B varyantlarını da istedi; ikisi aynı altyapıyı ister: bir kampanyada birden fazla metin seti. Bu karar o altyapıyı ve dili kapsar; A/B ayrı bir taş olarak bunun üstüne gelir.
```

### Araç çağrısı: Bash

```
{
 "command": "grep -nE \"5|restart|Tamamlandı|NODE|1280|390\" web/e2e/sample-brief.e2e.ts | head -20; grep -nE \"LLM_PROVIDER|key|claude|exit\" scripts/e2e.sh | head"
}
```

#### Araç sonucu

```
5:// R57, R44, R20d: the sample brief from the new campaign page to a completed
6:// send, the way a person does it: the audience (192 SMS, 215 e-mail), the
7:// content streaming in, approval, the send with an api restart on the way,
8:// and the dashboard at "Tamamlandı". The mock LLM answers (no API key in
45:  await expect(page.locator('[data-test="reach-email"]')).toContainText('215 kişiye gidecek')
48:  // 3. The content streams in pieces (R7b: at least 5 updates); then the
65:  expect(drafts).toBeGreaterThanOrEqual(5)
73:  // 5. The send, with the api restarted while it runs (R20d): the dashboard
75:  //    its numbers add up. scripts/e2e.sh restarts the api when this test
85:  writeFileSync(`${out}/restart-api`, '')
88:    .poll(() => existsSync(`${out}/api-restarted`) || existsSync(`${out}/api-restart-failed`), { timeout: 150_000, intervals: [100] })
90:  expect(existsSync(`${out}/api-restart-failed`), 'the api did not come back (see the script output)').toBe(false)
91:  expect(readFileSync(`${out}/api-restarted`, 'utf8').replace(/\n$/, ''), 'the campaign was still sending when the api stopped').toBe('sending')
94:  console.log(`dashboard live again ${((Date.now() - back) / 1000).toFixed(1)} s after the api was back (R20d: at most 5 s)`)
99:  await expect(page.locator('[data-test="finished"]')).toHaveText('Tamamlandı', { timeout: 180_000 })
102:  await shot(page, '05-gonderim')
106:    await page.setViewportSize({ width: 390, height: 844 })
108:    await expect(page.locator('[data-test="finished"]')).toHaveText('Tamamlandı')
10:# numbers and the screenshots are the mock's (with a key the real model would
26:	exit 1
29:	echo "FAIL the stack does not run the mock LLM: the browser test and its screenshots expect the mock (remove the API key, make up)" >&2
30:	exit 1
35:mkdir -p "$out" || exit 1
36:out=$(cd "$out" && pwd) || exit 1
39:docker build -q -t "$image" "$root/web/e2e" >/dev/null || exit 1
44:	mkdir -p "$root/docs/img" || exit 1
96:exit "$rc"
```

### Araç çağrısı: Bash

```
{
 "command": "ls docs/img/; grep -n \"screenshot\\|shot(page\" web/e2e/sample-brief.e2e.ts | head"
}
```

#### Araç sonucu

```
01-yeni-kampanya.png
02-kitle.png
03-icerik.png
04-onay.png
05-gonderim.png
06-telefon-kampanya.png
07-telefon-liste.png
16:async function shot(page: Page, name: string): Promise<void> {
20:  await page.screenshot({ path: `${shots}/${name}.png`, fullPage: true })
35:  await shot(page, '01-yeni-kampanya')
46:  await shot(page, '02-kitle')
66:  await shot(page, '03-icerik')
71:  await shot(page, '04-onay')
102:  await shot(page, '05-gonderim')
109:    await shot(page, '06-telefon-kampanya')
112:    await shot(page, '07-telefon-liste')
```

### Araç çağrısı: Bash

```
{
 "command": "grep -nE \"100000|100,000|2000|2 s|30 s|limit\" scripts/scale-check.sh | head; grep -nE \"160|peak|sent_1s|100\" scripts/send-check.sh | head"
}
```

#### Araç sonucu

```
2:# R37b: with SEED_USERS=100000 the audience count takes <= 2 s and queuing
3:# (send + expansion) <= 30 s. Runs a separate compose project (scc-scale)
12:users=${SCALE_USERS:-100000}
55:	echo "ok   count of the whole base: $count_s s (limit 2 s), $reach reachable messages"
76:	echo "ok   queuing: send answered in $send_s s, $msgs messages queued $q s after the send (limit 30 s)"
9:#     window held more than 100 requests per channel.
37:limit=100
69:# sent_1s: our requests in any 1 s window, by the moment they left the
70:# worker; peak_1s: the same window as the provider logged their arrival.
72:	channel status messages dashboard accepted dup_addr double_accept requests attempts own_429 injected_429 sent_1s peak_1s
74:while read -r ch st total sent accepted dup dbl requests attempts own injected peak sent_peak; do
79:		"$ch" "$st" "$total" "$shown" "$accepted" "$dup" "$dbl" "$requests" "$attempts" "$own" "$injected" "$sent_peak" "$peak"
106:	[ "$sent_peak" -le "$limit" ] || problems="$problems; we sent $sent_peak requests in one second"
107:	[ "$peak" -le "$limit" ] || problems="$problems; $peak requests arrived in one second (we sent at most $sent_peak)"
112:		echo "ok   $ch: dashboard sent $shown = provider accepted $accepted; no duplicates; own 429s 0 (injected 429s $injected); peak sent $sent_peak/s, arrived $peak/s"
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 20,30p backend/internal/llmprovider/llmprovider.go; grep -n \"Languages\\b\\|Languages =\" backend/internal/segment/*.go | grep -v _test | head -3; grep -n \"Fields = \\|var Fields\" -A8 backend/internal/segment/registry.go | head -12"
}
```

#### Araç sonucu

```
// Reasons reported in the start-up log.
const (
	ReasonNoAPIKey      = "no_api_key"
	ReasonAPIKeyPresent = "api_key_present"
	ReasonForcedMock    = "forced_mock"
	ReasonForcedClaude  = "forced_claude"
)

// ErrClaudeWithoutKey is returned when LLM_PROVIDER=claude but no key is set.
// The api then refuses to start instead of silently falling back (R26d).
backend/internal/segment/registry.go:37:// Languages are the values of the language field (users.language).
backend/internal/segment/registry.go:38:var Languages = []string{"tr", "en"}
backend/internal/segment/validate.go:120:			limit = len(Languages)
30:var Fields = []Field{
31-	{Name: "city", Kind: KindSet, Ops: []string{OpIn, OpNotIn}},
32-	{Name: "language", Kind: KindSet, Ops: []string{OpIn}},
33-	{Name: "cart_add_count", Kind: KindCount, Ops: []string{OpGTE, OpLTE, OpEQ}, EventType: "cart_add"},
34-	{Name: "purchase_count", Kind: KindCount, Ops: []string{OpGTE, OpLTE, OpEQ}, EventType: "purchase"},
35-}
36-
37-// Languages are the values of the language field (users.language).
38-var Languages = []string{"tr", "en"}
```

#### Dosya diskte değişti: ~/Desktop/case_study_claude/README.md

```

```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 36,92p backend/internal/campaign/schedule.go; grep -nE \"408|409|429|529|500|Retryable|retryable\" backend/internal/llm/classify*.go backend/internal/llm/errors*.go 2>/dev/null | head"
}
```

#### Araç sonucu

```
func (s *Service) Schedule(ctx context.Context, tx pgx.Tx, id string, version int, sendAt time.Time) (Detail, error) {
	if !ids.Valid(id) {
		return Detail{}, notFound()
	}
	sendAt = sendAt.Truncate(time.Second)
	var (
		segID    string
		channels []string
		now      time.Time
	)
	err := tx.QueryRow(ctx, `SELECT approved_segment_version_id::text, approved_channels, clock.app_now() FROM campaigns
		WHERE id = $1 AND version = $2 AND status = ANY($3::text[])
		  AND (gen_lease_until IS NULL OR gen_lease_until <= clock.app_now()) FOR UPDATE`,
		id, version, fromStates(Schedule)).Scan(&segID, &channels, &now)
	if errors.Is(err, pgx.ErrNoRows) {
		if err := diagnose(ctx, tx, id, version, Schedule); err != nil {
			return Detail{}, err
		}
		return Detail{}, apperr.New(apperr.GenerationInProgress, blockerMessages[apperr.GenerationInProgress])
	}
	if err != nil {
		return Detail{}, fmt.Errorf("read campaign: %w", err)
	}
	if sendAt.Before(now.Add(ScheduleMinLead)) {
		return Detail{}, apperr.New(apperr.SendAtInPast, "send_at must be at least a minute ahead").
			With("min_seconds", int(ScheduleMinLead.Seconds()))
	}
	if sendAt.After(now.Add(ScheduleMaxAhead)) {
		return Detail{}, apperr.New(apperr.SendAtTooFar, "send_at is too far ahead").
			With("max_days", int(ScheduleMaxAhead.Hours()/24))
	}
	seg, err := getSegmentVersion(ctx, tx, segID)
	if err != nil {
		return Detail{}, err
	}
	counts, err := segment.Count(ctx, tx, seg.Rule)
	if err != nil {
		return Detail{}, err
	}
	estimate := map[string]int{}
	for _, ch := range channels {
		estimate[ch] = counts.Channel(ch).Reachable
	}
	if _, err := tx.Exec(ctx, `UPDATE campaigns SET status = $3, send_at = $4, schedule_estimate = $5,
		schedule_failure = NULL, updated_at = clock.app_now()
		WHERE id = $1 AND status = ANY($2::text[])`,
		id, fromStates(Schedule), string(Target(Schedule)), sendAt, estimate); err != nil {
		return Detail{}, fmt.Errorf("schedule: %w", err)
	}
	return s.detail(ctx, tx, id)
}

// Unschedule cancels the plan the person saw: the version in If-Match and
// the moment in the body. Planning does not change the version, so the
// moment tells a plan made since in another tab from the one seen; a cancel
// of an older plan is a VERSION_CONFLICT. The campaign is approved again,
// as before planning.
(eval):1: no matches found: backend/internal/llm/classify*.go
```

### Araç çağrısı: Bash

```
{
 "command": "git diff --stat; git diff README.md | head -150"
}
```

#### Araç sonucu

````
 README.md | 438 ++++++++++++++++++++++++++++++++++++++++++++------------------
 1 file changed, 312 insertions(+), 126 deletions(-)
diff --git a/README.md b/README.md
index 71012fd..d929172 100644
--- a/README.md
+++ b/README.md
@@ -2,152 +2,265 @@
 
 [![ci](https://github.com/<git-kullanici>/smart-campaign-composer/actions/workflows/ci.yml/badge.svg)](https://github.com/<git-kullanici>/smart-campaign-composer/actions/workflows/ci.yml)
 
-Pazarlamacının doğal dille yazdığı kampanya isteğini Claude ile hedef kitleye ve SMS/e-posta içeriğine çeviren, onaya sunan ve gönderimi canlı izleten sistem. Bu README şu an iskelet aşamasındadır; tam hâli son fazda yazılacak (R46).
+Pazarlamacının doğal dille yazdığı kampanya isteğini (brief) Claude ile hedef kitleye ve SMS/e-posta metnine çeviren, pazarlamacının onayına sunan, gönderimi kanal başına saniyede 100 mesaj sınırının altında yapan ve canlı izleten sistem (Insider One case çalışması).
 
-## Ön koşullar
+**Değerlendiren için kısa yol:**
+1. [Hızlı başlangıç](#hızlı-başlangıç): `docker compose up`, sonra örnek brief.
+2. [Mimari özet](#mimari-özet) ve [Health check ve metrics](#health-check-ve-metrics).
+3. [Bilinen sınırlamalar](#bilinen-sınırlamalar) ve [Geliştirme fırsatları](#geliştirme-fırsatları).
 
-- Docker Engine 25+ ve Docker Compose v2.24+
-- GNU Make 3.81+
-- Host'ta Go veya Node gerekmez; derleme ve testler container içinde koşar.
+Ayrıntılı belgeler:
+- [docs/architecture.md](docs/architecture.md): mimari, veri modeli, durum makineleri, kayıp ve çift gönderim senaryoları.
+- [DECISIONS.md](DECISIONS.md): D0–D32 kararları, alternatifleriyle.
+- [docs/api.md](docs/api.md): API sözleşmesi, hata kodları, metrikler.
+- [docs/requirements.md](docs/requirements.md): gereksinimler ve faz kayıtları, kanıtlarıyla.
 
-## Çalıştırma
+## Hızlı başlangıç
+
+**Ön koşullar:** Docker Engine 25+ ve Docker Compose v2.24+; GNU Make 3.81+ (yalnızca `make` komutları için). Host'ta Go ya da Node gerekmez: derleme ve testler container içinde koşar.
 
 ```bash
 docker compose up
 ```
 
-`.env` dosyası gerekmez. `ANTHROPIC_API_KEY` tanımlı değilse mock LLM kullanılır. Ayarlanabilen değişkenler `.env.example` dosyasındadır.
+- `.env` dosyası gerekmez. `ANTHROPIC_API_KEY` tanımlı değilse sahte model (mock-llm) kullanılır.
+- İlk açılışta imajlar derlenir ve 5.000 kullanıcılık deterministik seed yüklenir.
+- Arayüz: <http://127.0.0.1:8088> (port `WEB_PORT` ile değişir; yalnızca 127.0.0.1'e açılır). Veritabanı ve diğer servisler host'a açılmaz.
+
+Arka planda başlatıp bütün servisler sağlıklı olana kadar beklemek için `make up`.
+
+**Örnek brief'le deneme:**
+1. "Yeni kampanya"ya şu brief'i yazın, SMS ve e-postayı seçin:
+   > Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.
+2. **Kitleyi çıkar:** model brief'i kurala çevirir (şehir İstanbul, son 30 günde sepete ekleme var, satın alma yok). 291 kişi eşleşir; izin ve geçerli adres sonrası SMS 192, e-posta 215 kişi.
+3. **İçeriği üret:** metin ekrana akarak gelir. Karakter sayaçları ve en uzun adla önizleme görünür; brief'te olmayan bir oran ya da bağlantı varsa uyarı çıkar.
+4. **Onayla**, sonra **Gönder.** Dashboard kanal başına sayıları, iki hızı ve ilerlemeyi canlı gösterir; gönderim birkaç saniyede `Tamamlandı` olur.
+5. **Kontrol:** `make send-check CAMPAIGN=<kampanya-id>` dashboard'daki "gönderildi"nin sağlayıcının kabulüne eşit olduğunu, çift mesaj olmadığını ve 1 sn'de 100 sınırının aşılmadığını gösterir.
+
+## Mimari özet
+
+```mermaid
+flowchart LR
+  B[Tarayıcı] -->|HTTP + SSE, 127.0.0.1| W[web: nginx + Vue]
+  W -->|/api| A[api: Go]
+  A -->|Messages API| L[Claude API ya da mock-llm]
+  A --> P[(PostgreSQL)]
+  K[worker: Go] --> P
+  K -->|SMS / e-posta| M[mock-provider]
+  M --> P
+```
+
+| Servis | İşi |
+|---|---|
+| `web` | Vue 3 arayüzünü sunar; `/api`'yi aynı origin'den, canlı akışı tamponlamadan api'ye iletir. Host'a açık tek servis |
+| `api` | Kampanya yaşam döngüsü: brief, LLM ile kitle ve içerik, doğrulama, sürümlü düzenleme, onay, gönder, zamanlanmış gönderim, canlı durum (SSE). Sağlayıcıyı çağırmaz |
+| `worker` | Gönderimi yapar: dondurulan kitleden mesajları oluşturur, kiralar, hız sınırına göre slot ayırır, sağlayıcıya gönderir, sonucu sınıflar ve tekrar dener; zamanı gelen planları başlatır, biten kampanyaları kapatır |
+| `postgres` | Tek durum kaynağı: kampanyalar, sürümler, mesaj kuyruğu, hız sınırı satırları, LLM kayıtları, seed |
+| `mock-llm` | Anthropic Messages API'nin istek ve akış biçimini taklit eder; key yokken aynı Claude istemcisi buna bağlanır |
+| `mock-provider` | SMS/e-posta sağlayıcısı taklidi: idempotency anahtarı, bilerek üretilen hatalar, kendi 100/sn sınırı, inceleme ucu |
+| `migrate-seed` | Tek seferlik iş: migration'lar, roller ve seed |
+
+**Akış:**
+1. **Brief'ten kural:** Brief, model tarafından bir segment kuralına (`segment.v1` JSON) çevrilir. Kural şemadan ve beyaz listeden geçer; derleyici onu parametreli SQL'e çevirir ve kanal başına ulaşılabilir kişi sayılır.
+2. **İçerik:** Model SMS'i, e-posta konusunu ve gövdesini akışla yazar. Çıktı şemadan, karakter sınırlarından (kitledeki en uzun adla) ve brief'le doğruluk karşılaştırmasından geçer.
+3. **Onay:** İçeriği ve kitleyi kilitler.
+4. **Gönder:** Kitleyi kanal başına bir listeye dondurur ve hemen döner.
+5. **Gönderim:** Worker mesajları oluşturur ve gönderir. Dashboard 500 ms'lik anlık görüntülerle güncellenir.
+
+**Ana kararlar:**
+- **Kuyruk, broker yok (D0, D1):** Postgres merkezli. Kuyruk `messages` tablosu; worker'lar `FOR UPDATE SKIP LOCKED` ile kiralar; çöken worker'ın mesajları kira dolunca yeniden alınır.
+- **Hız sınırı (D2):** Kanal başına veritabanında bir GCRA satırı, 90/sn (100'ün altında pay). Slotlar veritabanı saatinde verilir, her worker kendi saatine çevirir; birden çok worker birlikte sınırı aşmaz.
+- **Çift gönderim yok (D3, D4):**
+  - Mesaj başına deterministik idempotency anahtarı.
+  - Sağlayıcı aynı anahtara ilk kabulünü tekrar eder; her sonuç yazımı kira token'ına bağlıdır.
+  - Hatalar sınıflanır; en fazla 6 deneme ve 5 dk.
+- **LLM çıktısı (D5, D6, D20, D23):**
+  - Yalnızca veridir: şemadan ve doğrulayıcılardan geçmeyen çıktı onarıma ya da "yorumlanamadı"ya gider; SQL'e ya da şablona çalıştırılarak girmez.
+  - Resmî Go SDK kullanılır. İçerik akışlı üretilir.
+- **Tutarlılık (D7, D8, D13):**
+  - Kampanya ve mesaj durumları yalnızca durum makinesiyle, koşullu (CAS) `UPDATE`'le değişir.
+  - Kullanıcı eylemleri `If-Match` (sürüm) ve `Idempotency-Key` taşır.
+  - Canlı durum SSE'dir.
+- **Diğer:** Zamanlanmış gönderim (D28), dile göre içerik ve A/B (D30), akış denetiminin dayanıklılık önlemleri (D31).
+
+Bileşen sınırları, veri modeli, durum tabloları, hata noktaları ve 39 kayıp/çift gönderim senaryosu [docs/architecture.md](docs/architecture.md)'de.
+
+## Health check ve metrics
+
+Her serviste iki sağlık ucu var. compose bunları healthcheck olarak kullanır; `docker compose ps` her servisin durumunu gösterir.
+
+| Adres | Nerede | Ne döner |
+|---|---|---|
+| `GET /healthz` | web (host'tan: <http://127.0.0.1:8088/healthz>) | `200 ok`; nginx ayakta |
+| `GET /healthz` | api, worker, mock-provider, mock-llm (iç ağ, port 8080) | `200 {"status":"ok","service":"<ad>"}`: süreç ayakta |
+| `GET /readyz` | api, worker, mock-provider (iç ağ) | Veritabanına ulaşılıyorsa `200 {"status":"ok","checks":{"database":"ok"}}`, değilse `503 {"status":"unavailable",…}` |
+| `GET /metrics` | api ve worker (iç ağ) | Prometheus metin biçimi: `scc_*` serileri ve Go çalışma zamanı serileri |
+
+İç uçlar host'a ve nginx'e açık değildir (`/readyz`, `/metrics` dışarıdan 404). Bakmak için:
+
+```bash
+make smoke
+```
 
-Arka planda başlatıp servislerin hazır olmasını beklemek için:
+`make smoke` her servisin sağlıklı olduğunu, migrate-seed'in 0 ile bittiğini, postgres'in host portu olmadığını ve hiçbir sürecin root olmadığını kontrol eder.
 
 ```bash
-make up
+make metrics
 ```
 
-Arayüz: <http://127.0.0.1:8088> (port `WEB_PORT` ile değiştirilebilir). Veritabanı host'a açılmaz.
+`make metrics` api ve worker'ın `scc_` satırlarını basar. Başlıca seriler:
+- **Gönderim (worker):**
+  - `scc_send_attempts_total{channel,outcome}`, `scc_provider_responses_total{channel,code}`, `scc_send_retries_total`, `scc_messages_finished_total{channel,status,reason}`;
+  - kuyruk: `scc_queue_depth{channel}`, `scc_queue_oldest_seconds{channel}`, `scc_messages{channel,status}`;
+  - kira ve slot: `scc_lease_reclaims_total`, `scc_send_slot_misses_total`.
+- **LLM (api):** `scc_llm_calls_total{step,kind,outcome}`, `scc_llm_call_duration_seconds`, `scc_llm_first_event_seconds`, `scc_llm_tokens_total{step,direction}`, `scc_llm_validation_failures_total`, `scc_llm_runs_total`.
+- **HTTP (api):** `scc_http_requests_total{route,code}`, `scc_http_request_duration_seconds`.
 
-## LLM ve mock
+Tam liste ve etiketler [docs/api.md](docs/api.md#metrics)'de. Olay sayaçları yalnızca veritabanı yazımı commit olduktan sonra artar; testler sayaçları veritabanıyla karşılaştırır (D25). Kampanya başına canlı durum ayrıca `GET /api/campaigns/{id}/stats` ve SSE akışı `GET /api/campaigns/{id}/events` ile alınır.
 
-- `ANTHROPIC_API_KEY` yoksa mock-llm kullanılır; arayüzdeki rozet etkin sağlayıcıyı gösterir. Mock'a sessiz geçiş yoktur: `LLM_PROVIDER=claude` key olmadan açılmaz.
-- Ayarlar: `LLM_MODEL` (varsayılan `claude-opus-5-5`), `LLM_EFFORT` (`low`), `LLM_REFUSAL_FALLBACK` (varsayılan `off`: model isteği reddederse adım `LLM_REFUSED` ile biter; `on`: reddedilen istek sunucu tarafında yedek modelle yanıtlanır). Fallback bir beta alanıdır ve gerçek API'yle hiç denenmedi; key'iniz varsa ancak `make smoke-live` ile denedikten sonra açın.
+## LLM: gerçek model ve sahte model
+
+- **Sağlayıcı seçimi:**
+  - `ANTHROPIC_API_KEY` yoksa sahte model (mock-llm) kullanılır; arayüzdeki rozet etkin sağlayıcıyı gösterir.
+  - `LLM_PROVIDER=auto` (varsayılan): key varsa Claude, yoksa mock. `mock`: her zaman mock. `claude`: key ister; key yoksa api açılmaz, mock'a sessiz geçiş yoktur.
+- **Ayarlar:**
+  - `LLM_MODEL` (varsayılan `claude-opus-5-5`), `LLM_EFFORT` (`low`).
+  - `LLM_REFUSAL_FALLBACK` (varsayılan `off`): model reddederse adım `LLM_REFUSED` ile biter. `on` reddedilen isteği sunucu tarafında yedek modelle yanıtlatır. Beta bir alandır, gerçek API'yle denenmedi.
 - **Key ile deneme:** Key'i `.env`'e yazın, `make up`, ardından `make smoke-live`. Örnek brief'in kitle ve içerik adımları gerçek Claude API'siyle koşar. Her çağrının modeli, sonucu, süresi ve token'ları yazılır; kimseye mesaj gönderilmez ve key çıktıda görünmez.
-- **Üretim sınırı:** Aynı istemci kitle ve içerik üretimini ortalama dakikada 10, art arda en fazla 10 kez başlatabilir (`LLM_RATE_PER_MINUTE`, 0: sınır yok). Fazlası 429 alır ve arayüz kaç saniye beklemek gerektiğini söyler; modele ulaşmayan istek hak harcamaz.
-- **Mock senaryoları:** Brief'in sonuna `[mock:<senaryo>]` eklenir (varsayılanı `MOCK_LLM_SCENARIO` belirler); senaryo o kampanyanın her üretiminde tekrarlanır. Tam liste: [docs/api.md](docs/api.md).
-  - **Kitle:** `[mock:invalid_json_once]` onarımı, `[mock:rate_limited_once]` `retry-after`'a uyan retry'ı, `[mock:sql_injection]` şehir değerine SQL koyan bir çıktının reddedilmesini, `[mock:uninterpretable]` "yorumlanamadı" yanıtını gösterir.
-  - **İçerikte doğruluk uyarıları (R12):**
````

### Araç çağrısı: Bash

```
{
 "command": "cat -n README.md"
}
```

#### Araç sonucu

````
<persisted-output>
Output too large (32.3KB). Full output saved to: ~/.claude/projects/-Users-<kullanici>-Desktop-case-study-claude/5e0b3c44-c337-419f-84a1-1c1c5db697b2/tool-results/bty9ycww8.txt

Preview (first 2KB):
     1	# Smart Campaign Composer
     2	
     3	[![ci](https://github.com/<git-kullanici>/smart-campaign-composer/actions/workflows/ci.yml/badge.svg)](https://github.com/<git-kullanici>/smart-campaign-composer/actions/workflows/ci.yml)
     4	
     5	Pazarlamacının doğal dille yazdığı kampanya isteğini (brief) Claude ile hedef kitleye ve SMS/e-posta metnine çeviren, pazarlamacının onayına sunan, gönderimi kanal başına saniyede 100 mesaj sınırının altında yapan ve canlı izleten sistem (Insider One case çalışması).
     6	
     7	**Değerlendiren için kısa yol:**
     8	1. [Hızlı başlangıç](#hızlı-başlangıç): `docker compose up`, sonra örnek brief.
     9	2. [Mimari özet](#mimari-özet) ve [Health check ve metrics](#health-check-ve-metrics).
    10	3. [Bilinen sınırlamalar](#bilinen-sınırlamalar) ve [Geliştirme fırsatları](#geliştirme-fırsatları).
    11	
    12	Ayrıntılı belgeler:
    13	- [docs/architecture.md](docs/architecture.md): mimari, veri modeli, durum makineleri, kayıp ve çift gönderim senaryoları.
    14	- [DECISIONS.md](DECISIONS.md): D0–D32 kararları, alternatifleriyle.
    15	- [docs/api.md](docs/api.md): API sözleşmesi, hata kodları, metrikler.
    16	- [docs/requirements.md](docs/requirements.md): gereksinimler ve faz kayıtları, kanıtlarıyla.
    17	
    18	## Hızlı başlangıç
    19	
    20	**Ön koşullar:** Docker Engine 25+ ve Docker Compose v2.24+; GNU Make 3.81+ (yalnızca `make` komutları için). Host'ta Go ya da Node gerekmez: derleme ve testler container içinde koşar.
    21	
    22	```bash
    23	docker compose up
    24	```
    25	
    26	- `.env` dosyası gerekmez. `ANTHROPIC_API_KEY` tanımlı değilse sahte model (mock-llm) kullanılır.
    27	- İlk açılışta imajlar derlenir ve 5.000 kullanıcılık deterministik seed yüklenir.
    28	- Arayüz: <http://127.0.0.1:8088> (port `WEB_PORT` ile değişir; yalnızca 127.0.0.1'e açılır). Veritabanı ve diğer servisler host'a açılmaz.
    29	
...
</persisted-output>

[Tam çıktı, bty9ycww8.txt:]
     1	# Smart Campaign Composer
     2	
     3	[![ci](https://github.com/<git-kullanici>/smart-campaign-composer/actions/workflows/ci.yml/badge.svg)](https://github.com/<git-kullanici>/smart-campaign-composer/actions/workflows/ci.yml)
     4	
     5	Pazarlamacının doğal dille yazdığı kampanya isteğini (brief) Claude ile hedef kitleye ve SMS/e-posta metnine çeviren, pazarlamacının onayına sunan, gönderimi kanal başına saniyede 100 mesaj sınırının altında yapan ve canlı izleten sistem (Insider One case çalışması).
     6	
     7	**Değerlendiren için kısa yol:**
     8	1. [Hızlı başlangıç](#hızlı-başlangıç): `docker compose up`, sonra örnek brief.
     9	2. [Mimari özet](#mimari-özet) ve [Health check ve metrics](#health-check-ve-metrics).
    10	3. [Bilinen sınırlamalar](#bilinen-sınırlamalar) ve [Geliştirme fırsatları](#geliştirme-fırsatları).
    11	
    12	Ayrıntılı belgeler:
    13	- [docs/architecture.md](docs/architecture.md): mimari, veri modeli, durum makineleri, kayıp ve çift gönderim senaryoları.
    14	- [DECISIONS.md](DECISIONS.md): D0–D32 kararları, alternatifleriyle.
    15	- [docs/api.md](docs/api.md): API sözleşmesi, hata kodları, metrikler.
    16	- [docs/requirements.md](docs/requirements.md): gereksinimler ve faz kayıtları, kanıtlarıyla.
    17	
    18	## Hızlı başlangıç
    19	
    20	**Ön koşullar:** Docker Engine 25+ ve Docker Compose v2.24+; GNU Make 3.81+ (yalnızca `make` komutları için). Host'ta Go ya da Node gerekmez: derleme ve testler container içinde koşar.
    21	
    22	```bash
    23	docker compose up
    24	```
    25	
    26	- `.env` dosyası gerekmez. `ANTHROPIC_API_KEY` tanımlı değilse sahte model (mock-llm) kullanılır.
    27	- İlk açılışta imajlar derlenir ve 5.000 kullanıcılık deterministik seed yüklenir.
    28	- Arayüz: <http://127.0.0.1:8088> (port `WEB_PORT` ile değişir; yalnızca 127.0.0.1'e açılır). Veritabanı ve diğer servisler host'a açılmaz.
    29	
    30	Arka planda başlatıp bütün servisler sağlıklı olana kadar beklemek için `make up`.
    31	
    32	**Örnek brief'le deneme:**
    33	1. "Yeni kampanya"ya şu brief'i yazın, SMS ve e-postayı seçin:
    34	   > Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.
    35	2. **Kitleyi çıkar:** model brief'i kurala çevirir (şehir İstanbul, son 30 günde sepete ekleme var, satın alma yok). 291 kişi eşleşir; izin ve geçerli adres sonrası SMS 192, e-posta 215 kişi.
    36	3. **İçeriği üret:** metin ekrana akarak gelir. Karakter sayaçları ve en uzun adla önizleme görünür; brief'te olmayan bir oran ya da bağlantı varsa uyarı çıkar.
    37	4. **Onayla**, sonra **Gönder.** Dashboard kanal başına sayıları, iki hızı ve ilerlemeyi canlı gösterir; gönderim birkaç saniyede `Tamamlandı` olur.
    38	5. **Kontrol:** `make send-check CAMPAIGN=<kampanya-id>` dashboard'daki "gönderildi"nin sağlayıcının kabulüne eşit olduğunu, çift mesaj olmadığını ve 1 sn'de 100 sınırının aşılmadığını gösterir.
    39	
    40	## Mimari özet
    41	
    42	```mermaid
    43	flowchart LR
    44	  B[Tarayıcı] -->|HTTP + SSE, 127.0.0.1| W[web: nginx + Vue]
    45	  W -->|/api| A[api: Go]
    46	  A -->|Messages API| L[Claude API ya da mock-llm]
    47	  A --> P[(PostgreSQL)]
    48	  K[worker: Go] --> P
    49	  K -->|SMS / e-posta| M[mock-provider]
    50	  M --> P
    51	```
    52	
    53	| Servis | İşi |
    54	|---|---|
    55	| `web` | Vue 3 arayüzünü sunar; `/api`'yi aynı origin'den, canlı akışı tamponlamadan api'ye iletir. Host'a açık tek servis |
    56	| `api` | Kampanya yaşam döngüsü: brief, LLM ile kitle ve içerik, doğrulama, sürümlü düzenleme, onay, gönder, zamanlanmış gönderim, canlı durum (SSE). Sağlayıcıyı çağırmaz |
    57	| `worker` | Gönderimi yapar: dondurulan kitleden mesajları oluşturur, kiralar, hız sınırına göre slot ayırır, sağlayıcıya gönderir, sonucu sınıflar ve tekrar dener; zamanı gelen planları başlatır, biten kampanyaları kapatır |
    58	| `postgres` | Tek durum kaynağı: kampanyalar, sürümler, mesaj kuyruğu, hız sınırı satırları, LLM kayıtları, seed |
    59	| `mock-llm` | Anthropic Messages API'nin istek ve akış biçimini taklit eder; key yokken aynı Claude istemcisi buna bağlanır |
    60	| `mock-provider` | SMS/e-posta sağlayıcısı taklidi: idempotency anahtarı, bilerek üretilen hatalar, kendi 100/sn sınırı, inceleme ucu |
    61	| `migrate-seed` | Tek seferlik iş: migration'lar, roller ve seed |
    62	
    63	**Akış:**
    64	1. **Brief'ten kural:** Brief, model tarafından bir segment kuralına (`segment.v1` JSON) çevrilir. Kural şemadan ve beyaz listeden geçer; derleyici onu parametreli SQL'e çevirir ve kanal başına ulaşılabilir kişi sayılır.
    65	2. **İçerik:** Model SMS'i, e-posta konusunu ve gövdesini akışla yazar. Çıktı şemadan, karakter sınırlarından (kitledeki en uzun adla) ve brief'le doğruluk karşılaştırmasından geçer.
    66	3. **Onay:** İçeriği ve kitleyi kilitler.
    67	4. **Gönder:** Kitleyi kanal başına bir listeye dondurur ve hemen döner.
    68	5. **Gönderim:** Worker mesajları oluşturur ve gönderir. Dashboard 500 ms'lik anlık görüntülerle güncellenir.
    69	
    70	**Ana kararlar:**
    71	- **Kuyruk, broker yok (D0, D1):** Postgres merkezli. Kuyruk `messages` tablosu; worker'lar `FOR UPDATE SKIP LOCKED` ile kiralar; çöken worker'ın mesajları kira dolunca yeniden alınır.
    72	- **Hız sınırı (D2):** Kanal başına veritabanında bir GCRA satırı, 90/sn (100'ün altında pay). Slotlar veritabanı saatinde verilir, her worker kendi saatine çevirir; birden çok worker birlikte sınırı aşmaz.
    73	- **Çift gönderim yok (D3, D4):**
    74	  - Mesaj başına deterministik idempotency anahtarı.
    75	  - Sağlayıcı aynı anahtara ilk kabulünü tekrar eder; her sonuç yazımı kira token'ına bağlıdır.
    76	  - Hatalar sınıflanır; en fazla 6 deneme ve 5 dk.
    77	- **LLM çıktısı (D5, D6, D20, D23):**
    78	  - Yalnızca veridir: şemadan ve doğrulayıcılardan geçmeyen çıktı onarıma ya da "yorumlanamadı"ya gider; SQL'e ya da şablona çalıştırılarak girmez.
    79	  - Resmî Go SDK kullanılır. İçerik akışlı üretilir.
    80	- **Tutarlılık (D7, D8, D13):**
    81	  - Kampanya ve mesaj durumları yalnızca durum makinesiyle, koşullu (CAS) `UPDATE`'le değişir.
    82	  - Kullanıcı eylemleri `If-Match` (sürüm) ve `Idempotency-Key` taşır.
    83	  - Canlı durum SSE'dir.
    84	- **Diğer:** Zamanlanmış gönderim (D28), dile göre içerik ve A/B (D30), akış denetiminin dayanıklılık önlemleri (D31).
    85	
    86	Bileşen sınırları, veri modeli, durum tabloları, hata noktaları ve 39 kayıp/çift gönderim senaryosu [docs/architecture.md](docs/architecture.md)'de.
    87	
    88	## Health check ve metrics
    89	
    90	Her serviste iki sağlık ucu var. compose bunları healthcheck olarak kullanır; `docker compose ps` her servisin durumunu gösterir.
    91	
    92	| Adres | Nerede | Ne döner |
    93	|---|---|---|
    94	| `GET /healthz` | web (host'tan: <http://127.0.0.1:8088/healthz>) | `200 ok`; nginx ayakta |
    95	| `GET /healthz` | api, worker, mock-provider, mock-llm (iç ağ, port 8080) | `200 {"status":"ok","service":"<ad>"}`: süreç ayakta |
    96	| `GET /readyz` | api, worker, mock-provider (iç ağ) | Veritabanına ulaşılıyorsa `200 {"status":"ok","checks":{"database":"ok"}}`, değilse `503 {"status":"unavailable",…}` |
    97	| `GET /metrics` | api ve worker (iç ağ) | Prometheus metin biçimi: `scc_*` serileri ve Go çalışma zamanı serileri |
    98	
    99	İç uçlar host'a ve nginx'e açık değildir (`/readyz`, `/metrics` dışarıdan 404). Bakmak için:
   100	
   101	```bash
   102	make smoke
   103	```
   104	
   105	`make smoke` her servisin sağlıklı olduğunu, migrate-seed'in 0 ile bittiğini, postgres'in host portu olmadığını ve hiçbir sürecin root olmadığını kontrol eder.
   106	
   107	```bash
   108	make metrics
   109	```
   110	
   111	`make metrics` api ve worker'ın `scc_` satırlarını basar. Başlıca seriler:
   112	- **Gönderim (worker):**
   113	  - `scc_send_attempts_total{channel,outcome}`, `scc_provider_responses_total{channel,code}`, `scc_send_retries_total`, `scc_messages_finished_total{channel,status,reason}`;
   114	  - kuyruk: `scc_queue_depth{channel}`, `scc_queue_oldest_seconds{channel}`, `scc_messages{channel,status}`;
   115	  - kira ve slot: `scc_lease_reclaims_total`, `scc_send_slot_misses_total`.
   116	- **LLM (api):** `scc_llm_calls_total{step,kind,outcome}`, `scc_llm_call_duration_seconds`, `scc_llm_first_event_seconds`, `scc_llm_tokens_total{step,direction}`, `scc_llm_validation_failures_total`, `scc_llm_runs_total`.
   117	- **HTTP (api):** `scc_http_requests_total{route,code}`, `scc_http_request_duration_seconds`.
   118	
   119	Tam liste ve etiketler [docs/api.md](docs/api.md#metrics)'de. Olay sayaçları yalnızca veritabanı yazımı commit olduktan sonra artar; testler sayaçları veritabanıyla karşılaştırır (D25). Kampanya başına canlı durum ayrıca `GET /api/campaigns/{id}/stats` ve SSE akışı `GET /api/campaigns/{id}/events` ile alınır.
   120	
   121	## LLM: gerçek model ve sahte model
   122	
   123	- **Sağlayıcı seçimi:**
   124	  - `ANTHROPIC_API_KEY` yoksa sahte model (mock-llm) kullanılır; arayüzdeki rozet etkin sağlayıcıyı gösterir.
   125	  - `LLM_PROVIDER=auto` (varsayılan): key varsa Claude, yoksa mock. `mock`: her zaman mock. `claude`: key ister; key yoksa api açılmaz, mock'a sessiz geçiş yoktur.
   126	- **Ayarlar:**
   127	  - `LLM_MODEL` (varsayılan `claude-opus-5-5`), `LLM_EFFORT` (`low`).
   128	  - `LLM_REFUSAL_FALLBACK` (varsayılan `off`): model reddederse adım `LLM_REFUSED` ile biter. `on` reddedilen isteği sunucu tarafında yedek modelle yanıtlatır. Beta bir alandır, gerçek API'yle denenmedi.
   129	- **Key ile deneme:** Key'i `.env`'e yazın, `make up`, ardından `make smoke-live`. Örnek brief'in kitle ve içerik adımları gerçek Claude API'siyle koşar. Her çağrının modeli, sonucu, süresi ve token'ları yazılır; kimseye mesaj gönderilmez ve key çıktıda görünmez.
   130	- **Üretim sınırı:** Aynı istemci kitle ve içerik üretimini ortalama dakikada 10, art arda en fazla 10 kez başlatabilir (`LLM_RATE_PER_MINUTE`, 0: sınır yok). Fazlası 429 alır ve arayüz kaç saniye beklemek gerektiğini söyler.
   131	- **AI kayıtları:** Kampanya sayfasındaki "AI kayıtları" bölümü her model çağrısının deneme sayısını, sonucunu, süresini, token'larını, doğrulama hatalarını ve ham çıktısını (yalnızca metin olarak) gösterir.
   132	- **Sahte modelin senaryoları:** Brief'in sonuna `[mock:<senaryo>]` eklenir (varsayılanı `MOCK_LLM_SCENARIO` belirler); senaryo o kampanyanın her üretiminde tekrarlanır. Tam liste [docs/api.md](docs/api.md)'de.
   133	  - **Kitle:**
   134	    - `[mock:invalid_json_once]`: onarım.
   135	    - `[mock:rate_limited_once]`: `retry-after`'a uyan retry.
   136	    - `[mock:sql_injection]`: şehir değerine SQL koyan çıktının reddi.
   137	    - `[mock:uninterpretable]`: "yorumlanamadı" yanıtı.
   138	  - **Doğruluk uyarıları (R12):**
   139	    - `[mock:wrong_discount]`: brief'te olmayan bir oran (%50) yazar.
   140	    - `[mock:invented_link]`: brief'te olmayan bir bağlantı koyar.
   141	
   142	    Uyarılar kaydı engellemez; onaydan önce tek tek kabul edilir. `%30`, `% 30`, `30%` ve `yüzde 30` aynı değer sayılır. Yazıyla yazılmış sayılar ("yüzde otuz") tanınmaz.
   143	  - **İçerik akışı:**
   144	    - `[mock:sms_too_long_once]`: sınırı aşan ilk taslak atılır ve onarılır.
   145	    - `[mock:stream_error_once]`: akış ortasında hata, yeniden deneme.
   146	    - `[mock:cut]`: akış kopar; denemeler bitince "Tekrar dene".
   147	    - `[mock:slow_thinking]`: yaklaşık 100 sn sonra zaman aşımı.
   148	- **Sahte modelin sınırları:** Bir model değildir; birkaç Türkçe kalıp tanır (şehir, "son N gün/hafta/ay", sepet, alışveriş yapan ya da yapmayan, dil, kanal). Yaş, cinsiyet gibi ifade edilemeyen ölçütleri uyarı olarak listeler; ölçüt bulamadığı brief'te kural uydurmaz.
   149	
   150	## Gönderim ve hız sınırı
   151	
   152	- **Onay:** Varsa her uyarı tek tek işaretlenir ve kısa bir gerekçe yazılır. Onay kitleyi, içeriği, kanalları ve SMS altbilgisini kilitler; sonraki bir düzenleme onayı kaldırır.
   153	- **Gönder:** Kanal başına kişi sayılarıyla bir kez daha sorulur. İstek hemen döner (bütün seed'e gönder 20 ms civarında, R14a); mesajları worker ardından oluşturur, dashboard o anda "Mesajlar kuyruğa alınıyor…" der. Gönderim başlayınca kampanya düzenlenemez.
   154	- **İzin:** Kitle sayılırken ve her mesaj gönderilmeden hemen önce kanal izni kontrol edilir; arada izni kalkan kişi `atlandı` olur.
   155	- **Dashboard:** Her kanalda kuyrukta, işleniyor, tekrar denenecek, gönderildi, başarısız ve atlandı sayıları, ilerleme ve iki hız:
   156	  - **İstek/sn:** Sağlayıcıya giden her istek, tekrar denemeler dahil. Hız sınırının saydığı budur: kanal başına saniyede 90 (`SEND_RATE_PER_SECOND`, 1–100).
   157	  - **Gönderildi/sn:** Sağlayıcının kabul ettiği mesajlar. Sahte sağlayıcı bilerek hata ürettiği için (%5 5xx, %3 429, %1 kabulden sonra zaman aşımı) yaklaşık 82 görünür.
   158	
   159	  Bağlantı koparsa "yeniden bağlanıyor" der ve kendiliğinden döner. Sunucu veritabanını okuyamazsa son sayıları "güncellenemiyor" diye gösterir, "Canlı" demez.
   160	
   161	**Hız sınırını görmek:** Örnek brief yaklaşık 400 mesajla birkaç saniyede biter. Binlerce kişiyi seçen şu brief'i kullanın:
   162	
   163	> Türkçe konuşan ve son 6 ayda alışveriş yapan kullanıcılara SMS ve e-posta ile %10 indirim duyurusu gönder.
   164	
   165	Kitle 2.405 kişi: SMS 1.607 ve e-posta 1.788 mesaj. Gönderim yaklaşık 35 sn sürer. İlk 20 sn'de dashboard her kanalda saniyede yaklaşık 90 istek gösterir; kalan süre son tekrar denemelerin beklemesidir.
   166	
   167	**Gönderim bitince kontrol:**
   168	
   169	```bash
   170	make send-check CAMPAIGN=<kampanya-id>
   171	```
   172	
   173	Kampanya kimliği sayfanın adresindedir (`/kampanyalar/<kampanya-id>`). Komut kanal başına şunları yazar:
   174	- **Kayıp ya da çift yok:** dashboard'daki "gönderildi" = sağlayıcının kabulü; hiçbir adres ve anahtar iki kez kabul edilmemiş.
   175	- **Sağlayıcının kendi 429'u 0:** bilerek üretilen 429'lar ayrı sütunda gösterilir.
   176	- **1 sn tepe değeri ≤ 100:** hem isteğin worker'dan çıktığı anda hem sağlayıcıya varışta.
   177	
   178	Bir kontrol tutmazsa komut 1 ile çıkar.
   179	
   180	**Sahte sağlayıcının ayarları:**
   181	- `MOCK_PROVIDER_5XX_PERCENT`, `MOCK_PROVIDER_429_PERCENT`, `MOCK_PROVIDER_TIMEOUT_PERCENT`: hata oranları (5, 3, 1).
   182	- `MOCK_PROVIDER_LATENCY_MS` (`50-500`): gecikme aralığı.
   183	- `MOCK_PROVIDER_RATE_LIMIT` (100/sn): kendi sınırı.
   184	- `MOCK_PROVIDER_SEED`: aynı tohumla aynı istek aynı hatayı alır.
   185	- Çalışırken değiştirmek için `make provider-faults P5XX=40`; değersiz çağrı varsayılanlara döner.
   186	
   187	## Zamanlanmış gönderim
   188	
   189	Onaylanmış bir kampanya ileri bir tarih ve saate planlanabilir (D28):
   190	- Saatler İstanbul saatiyle seçilir ve gösterilir. En erken bir dakika, en geç 30 gün sonrası seçilebilir.
   191	- Planlarken o anki tahmini kitle görünür. Kitle gönderim başladığı anda yeniden belirlenir: "son 30 günde satın alma yok" kuralında arada alışveriş yapan kişiye hatırlatma gitmez.
   192	- Planlanmış kampanya düzenlenemez; saat gelene kadar "Planı iptal et" ile iptal edilir.
   193	- Plan veritabanında durur. Sistem kapalıyken saat geçerse worker açılınca gönderimi başlatır; dashboard planlanan saati, başlama saatini ve gecikmeyi gösterir.
   194	- İki worker olsa da gönderim bir kez başlar; iptal ile başlama aynı ana denk gelirse yalnızca biri olur.
   195	
   196	**Nasıl denenir:**
   197	1. Onaylı bir kampanyada "İleri bir zamana planla" ile 2–3 dakika sonrasını seçin. Liste ve sayfa "Planlandı" ve saati gösterir.
   198	2. Saat gelince sayfa kendiliğinden gönderime geçer.
   199	3. Gecikmeyi görmek için saat gelmeden `docker compose stop worker`, saat geçince `docker compose start worker`.
   200	
   201	## Kullanıcının diline göre içerik ve A/B
   202	
   203	**İngilizce metin (D30):**
   204	- Brief kartında ya da yeni kampanya formunda "İngilizce konuşanlara İngilizce metin gönder" açılır. Seed'deki kullanıcıların yaklaşık %10'unun dili İngilizce; örnek brief'in kitlesinde 291 kişiden 29'u.
   205	- Model iki metni tek seferde yazar; içerik adımında "Türkçe" ve "İngilizce" sekmeleri görünür. Her metin aynı sınırlardan ve doğruluk kontrollerinden ayrı geçer (tarih ve son gün kontrolleri yalnızca Türkçede).
   206	- Dili İngilizce olan alıcıya İngilizce metin gider (ad yoksa "Valued customer"; abonelikten çıkma satırı da İngilizce). Diğer herkes Türkçesini alır. İngilizce açık ama İngilizce metin yoksa onay beklenir.
   207	
   208	**A/B varyantları:**
   209	- "A/B testi: her dilde iki metin" açılırsa model her dilde aynı teklifi iki farklı biçimde yazar.
   210	- Her dilin alıcıları kişiye göre sabit biçimde ikiye bölünür: aynı kişi SMS'te ve e-postada aynı metni alır.
   211	- Dashboard'daki "Metin setleri" kartı her kolu ayrı sayar. Küçük kitlede kollar tam yarı yarıya olmayabilir; pay kartta görünür.
   212	- Kazanan seçilmez (bkz. [Bilinen sınırlamalar](#bilinen-sınırlamalar)).
   213	
   214	**Nasıl denenir:** İngilizce seçeneğini (ve isterseniz A/B'yi) açın, kitleyi ve içeriği üretin, "Önizle"de dili İngilizce olan bir alıcı seçin. Gönderimden sonra:
   215	
   216	```bash
   217	make psql
   218	```
   219	
   220	Açılan psql'de `SELECT variant, count(*) FROM messages WHERE campaign_id = '<id>' GROUP BY 1;` her setin mesajlarını sayar.
   221	
   222	## Testler ve doğrulama
   223	
   224	| Komut | Ne yapar |
   225	|---|---|
   226	| `make test` | Backend (gerçek Postgres, `-race`) ve frontend (Vitest) testleri; internetsiz bir Docker ağında, API key'siz. Yaklaşık 2–3 dk |
   227	| `make lint` | golangci-lint, ESLint, vue-tsc, actionlint |
   228	| `make smoke` | Çalışan yığının sağlığı (yukarıda) |
   229	| `make api-smoke` | Örnek ve demo brief'i çalışan yığında nginx üzerinden API'ye koşar: sayılar referans SQL'le, onay, gönder, `completed`, send-check; sonda bütün seed'e gönderin ≤ 500 ms olduğu |
   230	| `make e2e` | Tarayıcı testi (Playwright): örnek brief'i yeni kampanya sayfasından `Tamamlandı`'ya götürür; gönderim sırasında api yeniden başlatılır, dashboard kendiliğinden döner; sonra send-check |
   231	| `make chaos` | Çalışan yığını bilerek bozar, her adımı send-check'le bitirir (aşağıda) |
   232	| `make scale-check` | 100.000 kullanıcıyla ayrı bir yığında sayım ve kuyruğa alma süresi |
   233	| `make verify` | Sırayla lint, test, yığın sağlığı, api-smoke ve tarayıcı testi; ilk hatada durur |
   234	
   235	Test kapsamı:
   236	- **Senaryolar:** architecture.md'deki 39 kayıp ve çift gönderim senaryosunun her birinin etiketli bir testi var. Worker'ı kill -9 gibi durduran ve bağlantıları kesen test altyapısı kullanılır (D26).
   237	- **Uçtan uca:** örnek brief'in tam yığında uçtan uca testi var (R44).
   238	- **Ortak vektörler:** Go ve Vitest aynı Türkçe metin vektörlerini kullanır.
   239	
   240	**`make chaos` adımları:**
   241	- **rate:** hatalar kapalı, iki worker, aynı anda iki kampanya. Kanal başına hiçbir 1 sn'de 100'den fazla istek yok; ortalama ≥ 80/sn.
   242	- **kill-worker:** gönderimin yaklaşık %30'unda worker `kill -9` ile durdurulur ve yeniden başlar; uçuştaki mesajlar kira dolunca yeniden alınır.
   243	- **provider-down:** sağlayıcı 30 sn durur; mesajlar tekrar denenerek tamamlanır.
   244	- **db-down:** Postgres 20 sn durur; o sırada API 503 döner, sonra kendiliğinden toparlanır.
   245	- **all-fail:** sağlayıcı her isteği reddeder; her mesaj 6. denemede `failed`, kampanya `completed_with_failures`, sonsuz tekrar yok.
   246	
   247	**Son ölçümler** (2026-12-01; ayrıntı ve koşu numaraları [requirements.md §8](docs/requirements.md)'de):
   248	- `make verify` 5/5 geçti; `make test` üç ardışık koşuda yeşil (30 Go paketi, 210 web testi).
   249	- CI'da chaos: iki worker ve iki kampanyada kanal başına tepe 91/sn, ortalama 89,4/sn, sağlayıcının kendi 429'u 0. Kesinti ve çökme adımlarında kayıp ve çift 0.
   250	- `make scale-check` (yerel arm64, 100.000 kullanıcı): bütün tabanın sayımı 0,96 sn (sınır 2 sn); 139.454 mesaj gönderden 0,36 sn sonra kuyruktaydı (sınır 30 sn).
   251	
   252	**CI:** Her push ve PR'da yedi iş koşar: `make lint`, `make test`, compose smoke (`.env`'siz up, smoke, api-smoke ve sahte modele karşı smoke-live), tarayıcı testi, `make chaos`, `make image-scan` ve `make secrets-scan`.
   253	
   254	## Ekran görüntüleri
   255	
   256	Sayfa düzeni (D29):
   257	- Üstte adım çubuğu (Brief → Kitle → İçerik → Onay → Gönderim).
   258	- Solda üzerinde çalışılan adım, sağda gidecek kişi sayıları ve onayı bekleten engeller.
   259	- İçerik yazılırken yanında SMS balonu ve e-posta kartı olarak görünür.
   260	- Gönderim başlayınca dashboard sayfanın başına geçer.
   261	- Arayüz sistemin açık ya da koyu temasını izler.
   262	
   263	> **Ekran görüntüleri sahte modelle alınmıştır.** Kitle kuralı ve metinler mock-llm'in ürettiğidir; gerçek Claude'un çıktısı farklı olabilir.
   264	
   265	| Kitle | İçerik |
   266	|---|---|
   267	| ![Kitle: kural ve kanal başına erişim](docs/img/02-kitle.png) | ![İçerik: akarak gelen ve doğrulanan metin](docs/img/03-icerik.png) |
   268	
   269	| Onay | Gönderim |
   270	|---|---|
   271	| ![Onay](docs/img/04-onay.png) | ![Dashboard: tamamlanan gönderim](docs/img/05-gonderim.png) |
   272	
   273	Telefon genişliğinde: [kampanya sayfası](docs/img/06-telefon-kampanya.png), [kampanya listesi](docs/img/07-telefon-liste.png). Yeni kampanya sayfası: [docs/img/01-yeni-kampanya.png](docs/img/01-yeni-kampanya.png). Görüntüler `make screenshots` ile aynı tarayıcı akışından üretilir.
   274	
   275	## Bilinen sınırlamalar
   276	
   277	- **Gerçek Claude API'siyle hiç denenmedi.** Geliştirme ortamında API key yoktu. Bütün testler, ekran görüntüleri ve ölçümler sahte modelle (mock-llm) alındı.
   278	  - **Doğrulananlar:**
   279	    - Giden istekler Messages API'nin dokümante biçimine uyuyor: golden request testleri ve mock-llm'in taklit ettiği 400 kuralları.
   280	    - Akış olay dizisi, akış ortasında hata, `max_tokens` ve `refusal` ele alınıyor.
   281	    - Retry, onarım ve zaman aşımları her hata sınıfında çalışıyor.
   282	    - Çıktı ne olursa olsun doğrulayıcılardan geçiyor.
   283	  - **Doğrulanamayanlar:**
   284	    - gerçek modelin bu prompt'larla ürettiği kuralların ve metinlerin kalitesi;
   285	    - gecikme ve token sayıları;
   286	    - refusal fallback'in beta alanının API'de kabul edilip edilmediği (bu yüzden varsayılan kapalı).
   287	  - Key'i olan [yukarıdaki](#llm-gerçek-model-ve-sahte-model) `make smoke-live` ile dener.
   288	- **A/B'de kazanan seçilmiyor.** Sahte sağlayıcı açılma ve tıklama verisi üretmiyor; kollar yalnızca gönderildi, başarısız ve atlandı olarak sayılır. Kitle kişiye göre md5 ile bölünür. Küçük kitlede kollar birkaç puan sapabilir; bu sapma dashboard'da görünür.
   289	- **"Gönderildi", sağlayıcının kabulüdür, teslim değil (D12).** Teslim raporu (webhook) yok.
   290	- **Giriş ve rol yetkisi yok (D10).** Uygulama yalnızca 127.0.0.1'e açılır; CSRF ve DNS rebinding'e karşı Origin, Host ve `Idempotency-Key` kontrolleri var. Hazırlayan ve onaylayan ayrımı (dört göz) yok.
   291	- **Sağlayıcı sahte; test ortamında veritabanımızı paylaşır.** Mock sağlayıcı anahtar deposunu ve istek kaydını aynı Postgres'te, ayrı şemada tutar. `make chaos`'un db-down adımında sağlayıcı da kayıt yazamaz; o adımda istek sayısı karşılaştırılmaz.
   292	- **Doğruluk kontrollerinin dil sınırı.** Tarih ve "son gün" kontrolleri yalnızca Türkçe ifadeleri tanır. Oran, tutar, bağlantı ve kupon kontrolleri iki dilde de çalışır. Yazıyla yazılmış sayılar tanınmaz.
   293	- **Zamanlanmış gönderimin dakikliği ölçülmedi.** Worker saniyede bir kontrol eder. Testler saati ileri alarak çalışır; gerçek başlama sapması (hedef ±5 sn) ayrıca ölçülmedi.
   294	- **Uyku ve saat sıçraması.** Docker'ın sanal makinesi askıya alınıp uyandığında (ör. dizüstünün kapağı kapanınca) veritabanı saati ileri atlar. O anda süren bir gönderimde hız sınırı aşılabilir ve bazı mesajlar 5 dk sınırını geçip başarısız olabilir. Bir kez gözlendi; normal çalışmada olmayan bir durum olduğu için düzeltilmedi.
   295	- **İmaj taraması yalnızca zafiyetlere bakar.** Git geçmişi ve dosyalar gitleaks ile gizli bilgi için taranır; imajların içi gizli bilgi için taranmaz.
   296	- **Çekirdek paketlerin test kapsamı:** segment %80, content %91, dispatch %80, llm %90; `jsonx` %69 (hedef %70).
   297	
   298	## Geliştirme fırsatları
   299	
   300	**Sektörde olup kapsam dışı bırakılanlar:**
   301	- **Kendine test gönderimi:** Onaydan önce metnin pazarlamacının kendi telefonuna ve adresine gönderilmesi. Bugün yalnızca ekranda önizleme var.
   302	- **Kişi başına sıklık sınırı:** Aynı kişiye belirli bir sürede en fazla N mesaj. Bugün iki ayrı kampanya aynı kişiye arka arkaya gidebilir.
   303	- **Sessiz saatler:** Gece saatlerinde gönderimin ertelenmesi. Bugün gönderim, ya da planlanan an, saate bakmaz.
   304	- **İYS ve SMS'teki ret talimatı:**
   305	  - Türkiye'de ticari ileti için İleti Yönetim Sistemi'ne (İYS) kayıtlı izin ve SMS'te ücretsiz ret yolu gerekir.
   306	  - Bugün izin seed'deki bir alandır; İYS sorgusu yok.
   307	  - SMS'teki ret metni yalnızca isteğe bağlı sabit altbilgiyle (`SMS_FOOTER`) eklenebilir. E-postada abonelikten çıkma bağlantısı var; sayfa bir demo.
   308	- **Türkçe karakterlerin SMS uzunluğuna etkisi:**
   309	  - ş, ğ, ı gibi harfler içeren bir SMS gerçek operatörde UCS-2'ye düşer: parça başına 70 karakter (birleşik mesajda 67).
   310	  - Bugün sınır 160 kod noktasıdır ve parça sayısı arayüzde yalnızca bilgi olarak gösterilir.
   311	  - Maliyet hesabı, GSM-7'ye uygun yazım önerisi ya da parça sınırı yok.
   312	
   313	**Yapılmayan bonuslar ve sonraki adımlar:**
   314	- Gönderim sürerken kampanya iptali.
   315	- Teslim raporu simülasyonu (webhook ile delivered/undelivered).
   316	- LLM değerlendirme seti (golden brief'lerle doğruluk oranı).
   317	- Rol bazlı yetki.
   318	- A/B için açılma ve tıklama verisiyle kazanan seçimi.
   319	- Gerçek bir sağlayıcı adaptörü.
   320	- Akış denetiminin dördüncü grubundan kalanlar (D31): İngilizce binlik ayırıcı, içerik sorunlarının sayısına sınır ve benzerleri.
   321	- **Ölçek:** Bugünkü tasarım tek Postgres ile kanal başına 100/sn hedefini karşılıyor. Milyonlarca kişi için kuyruğun bölümlenmesi ve hız sınırının dağıtık bir sayaca taşınması [architecture.md §9](docs/architecture.md)'da tartışılıyor.
   322	
   323	## Ortam değişkenleri
   324	
   325	Hepsi isteğe bağlıdır; boş değer compose'taki varsayılana düşer. Tam liste ve açıklamalar `.env.example`'da; kod bu listeyle birebir eşleşir (test).
   326	
   327	| Değişken | Varsayılan | İş |
   328	|---|---|---|
   329	| `ANTHROPIC_API_KEY` | boş | Claude API key; boşsa sahte model |
   330	| `LLM_PROVIDER` | `auto` | `auto`, `mock` ya da `claude` |
   331	| `LLM_MODEL`, `LLM_EFFORT` | `claude-opus-5-5`, `low` | Model ve effort |
   332	| `LLM_REFUSAL_FALLBACK` | `off` | Reddedilen isteği yedek modele verme (beta) |
   333	| `LLM_RATE_PER_MINUTE` | `10` | İstemci başına dakikada LLM üretimi (0: sınırsız) |
   334	| `MOCK_LLM_SCENARIO`, `MOCK_LLM_CHUNK_DELAY_MS` | `ok`, `80` | Sahte modelin varsayılan senaryosu ve akış hızı |
   335	| `SEND_RATE_PER_SECOND` | `90` | Kanal başına saniyede en fazla gönderim (1–100) |
   336	| `SMS_FOOTER` | boş | SMS'e eklenen sabit satır; 160'a sayılır |
   337	| `PUBLIC_BASE_URL` | `http://127.0.0.1:8088` | Mesajlardaki bağlantıların adresi |
   338	| `UNSUBSCRIBE_HMAC_KEY` | demo değeri | Abonelikten çıkma token'ının anahtarı |
   339	| `MOCK_PROVIDER_*` | 5, 3, 1, `50-500`, 100, sabit tohum | Sahte sağlayıcının hataları, gecikmesi, sınırı ve tohumu |
   340	| `WEB_PORT` | `8088` | Arayüzün host portu (yalnızca 127.0.0.1) |
   341	| `MIGRATOR_DB_PASSWORD`, `APP_DB_PASSWORD`, `MOCK_DB_PASSWORD` | demo değerleri | Veritabanı rolleri (yalnızca iç ağ) |
   342	| `SEED_USERS` | `5000` | Seed kullanıcı sayısı; değişince `make reset` |
   343	| `LOG_LEVEL` | `info` | Log seviyesi |
   344	
   345	## Komutlar
   346	
   347	`make help` bütün hedefleri listeler.
   348	
   349	| Komut | İş |
   350	|---|---|
   351	| `make up` / `make down` | Yığını başlatır (sağlıklı olana kadar bekler) / durdurur |
   352	| `make ps` | Servislerin durumu |
   353	| `make reset` | Yığını durdurur ve veritabanını siler |
   354	| `make logs SERVICE=api` | Logları izler |
   355	| `make psql` | Yönetici rolüyle psql |
   356	| `make metrics` | api ve worker'ın `scc_` metrikleri |
   357	| `make send-check CAMPAIGN=<id>` | Biten gönderimi sağlayıcının kayıtlarıyla karşılaştırır |
   358	| `make provider-faults P5XX=40` | Sahte sağlayıcının hata oranlarını değiştirir |
   359	| `make smoke-live` | Key varsa örnek brief'in kitle ve içerik adımlarını gerçek API'yle koşar |
   360	| `make screenshots` | README ekran görüntülerini üretir |
   361	| `make image-scan` | İmajları Trivy ile zafiyetlere karşı tarar |
   362	| `make secrets-scan` | gitleaks: git geçmişi ve commit'lenebilecek dosyalar |
   363	
   364	Test ve doğrulama komutları [yukarıda](#testler-ve-doğrulama).
   365	
   366	## Repo düzeni
   367	
   368	```
   369	backend/   Go modülü: api, worker, migrate-seed (cmd/scc), mock-llm, mock-provider; internal/ paketleri
   370	web/       Vue 3 + TypeScript arayüzü, nginx yapılandırması, e2e/ (Playwright)
   371	scripts/   smoke, api-smoke, e2e, send-check, chaos, scale-check, verify, temiz klon kontrolü
   372	docs/      mimari, API, gereksinimler, ekran görüntüleri
   373	.claude/   Claude Code izin kuralları, hook'lar, skill'ler ve subagent'lar
   374	ai-sessions/  Claude oturumlarının temizlenmiş dışa aktarımları
   375	```
   376	
   377	Backend paketlerinin sorumlulukları ve bağımlılık yönü [CLAUDE.md](CLAUDE.md#dizin-haritası)'de.
   378	
   379	## Claude ile geliştirme
   380	
   381	Proje baştan sona Claude Code ile, fazlara bölünerek geliştirildi. Her fazın hedefini ve her kararı geliştirici verdi; faz kayıtları [requirements.md §8](docs/requirements.md)'de.
   382	- **CLAUDE.md:** Projeye özgü kurallar, değişmez kurallar ve değişiklik tarifleri.
   383	- **`.claude/`:**
   384	  - **İzin kuralları:** `.env` okunamaz.
   385	  - **Hook'lar:** `bash-guard` gizli bilgiyi basan komutları engeller; `commit-gate` commit'ten önce mesajı, taramayı, lint'i ve testi denetler.
   386	  - **Skill'ler:** `verify`, `phase-close`, `ai-session-export`.
   387	  - **Subagent'lar:** `code-reviewer`, `requirements-auditor`.
   388	- **Oturum kayıtları:** [ai-sessions/](ai-sessions/README.md). Dışa aktarımlar commit'ten önce temizlenir; `make scrub-check` 0 bulgu ister.
   389	
   390	## Geliştirme
   391	
   392	Klonladıktan sonra bir kez:
   393	
   394	```bash
   395	make hooks
   396	```
   397	
   398	Bu komut git pre-commit hook'unu kurar: her commit'te staged dosyalar ve `ai-sessions/` gitleaks ile taranır (Docker'da). `make go-tidy` ve `make web-lock` bağımlılık kilit dosyalarını container içinde üretir.

````

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/README.md",
 "offset": 96
}
```

#### Araç sonucu

````
96	| `GET /readyz` | api, worker, mock-provider (iç ağ) | Veritabanına ulaşılıyorsa `200 {"status":"ok","checks":{"database":"ok"}}`, değilse `503 {"status":"unavailable",…}` |
97	| `GET /metrics` | api ve worker (iç ağ) | Prometheus metin biçimi: `scc_*` serileri ve Go çalışma zamanı serileri |
98	
99	İç uçlar host'a ve nginx'e açık değildir (`/readyz`, `/metrics` dışarıdan 404). Bakmak için:
100	
101	```bash
102	make smoke
103	```
104	
105	`make smoke` her servisin sağlıklı olduğunu, migrate-seed'in 0 ile bittiğini, postgres'in host portu olmadığını ve hiçbir sürecin root olmadığını kontrol eder.
106	
107	```bash
108	make metrics
109	```
110	
111	`make metrics` api ve worker'ın `scc_` satırlarını basar. Başlıca seriler:
112	- **Gönderim (worker):**
113	  - `scc_send_attempts_total{channel,outcome}`, `scc_provider_responses_total{channel,code}`, `scc_send_retries_total`, `scc_messages_finished_total{channel,status,reason}`;
114	  - kuyruk: `scc_queue_depth{channel}`, `scc_queue_oldest_seconds{channel}`, `scc_messages{channel,status}`;
115	  - kira ve slot: `scc_lease_reclaims_total`, `scc_send_slot_misses_total`.
116	- **LLM (api):** `scc_llm_calls_total{step,kind,outcome}`, `scc_llm_call_duration_seconds`, `scc_llm_first_event_seconds`, `scc_llm_tokens_total{step,direction}`, `scc_llm_validation_failures_total`, `scc_llm_runs_total`.
117	- **HTTP (api):** `scc_http_requests_total{route,code}`, `scc_http_request_duration_seconds`.
118	
119	Tam liste ve etiketler [docs/api.md](docs/api.md#metrics)'de. Olay sayaçları yalnızca veritabanı yazımı commit olduktan sonra artar; testler sayaçları veritabanıyla karşılaştırır (D25). Kampanya başına canlı durum ayrıca `GET /api/campaigns/{id}/stats` ve SSE akışı `GET /api/campaigns/{id}/events` ile alınır.
120	
121	## LLM: gerçek model ve sahte model
122	
123	- **Sağlayıcı seçimi:**
124	  - `ANTHROPIC_API_KEY` yoksa sahte model (mock-llm) kullanılır; arayüzdeki rozet etkin sağlayıcıyı gösterir.
125	  - `LLM_PROVIDER=auto` (varsayılan): key varsa Claude, yoksa mock. `mock`: her zaman mock. `claude`: key ister; key yoksa api açılmaz, mock'a sessiz geçiş yoktur.
126	- **Ayarlar:**
127	  - `LLM_MODEL` (varsayılan `claude-opus-5-5`), `LLM_EFFORT` (`low`).
128	  - `LLM_REFUSAL_FALLBACK` (varsayılan `off`): model reddederse adım `LLM_REFUSED` ile biter. `on` reddedilen isteği sunucu tarafında yedek modelle yanıtlatır. Beta bir alandır, gerçek API'yle denenmedi.
129	- **Key ile deneme:** Key'i `.env`'e yazın, `make up`, ardından `make smoke-live`. Örnek brief'in kitle ve içerik adımları gerçek Claude API'siyle koşar. Her çağrının modeli, sonucu, süresi ve token'ları yazılır; kimseye mesaj gönderilmez ve key çıktıda görünmez.
130	- **Üretim sınırı:** Aynı istemci kitle ve içerik üretimini ortalama dakikada 10, art arda en fazla 10 kez başlatabilir (`LLM_RATE_PER_MINUTE`, 0: sınır yok). Fazlası 429 alır ve arayüz kaç saniye beklemek gerektiğini söyler.
131	- **AI kayıtları:** Kampanya sayfasındaki "AI kayıtları" bölümü her model çağrısının deneme sayısını, sonucunu, süresini, token'larını, doğrulama hatalarını ve ham çıktısını (yalnızca metin olarak) gösterir.
132	- **Sahte modelin senaryoları:** Brief'in sonuna `[mock:<senaryo>]` eklenir (varsayılanı `MOCK_LLM_SCENARIO` belirler); senaryo o kampanyanın her üretiminde tekrarlanır. Tam liste [docs/api.md](docs/api.md)'de.
133	  - **Kitle:**
134	    - `[mock:invalid_json_once]`: onarım.
135	    - `[mock:rate_limited_once]`: `retry-after`'a uyan retry.
136	    - `[mock:sql_injection]`: şehir değerine SQL koyan çıktının reddi.
137	    - `[mock:uninterpretable]`: "yorumlanamadı" yanıtı.
138	  - **Doğruluk uyarıları (R12):**
139	    - `[mock:wrong_discount]`: brief'te olmayan bir oran (%50) yazar.
140	    - `[mock:invented_link]`: brief'te olmayan bir bağlantı koyar.
141	
142	    Uyarılar kaydı engellemez; onaydan önce tek tek kabul edilir. `%30`, `% 30`, `30%` ve `yüzde 30` aynı değer sayılır. Yazıyla yazılmış sayılar ("yüzde otuz") tanınmaz.
143	  - **İçerik akışı:**
144	    - `[mock:sms_too_long_once]`: sınırı aşan ilk taslak atılır ve onarılır.
145	    - `[mock:stream_error_once]`: akış ortasında hata, yeniden deneme.
146	    - `[mock:cut]`: akış kopar; denemeler bitince "Tekrar dene".
147	    - `[mock:slow_thinking]`: yaklaşık 100 sn sonra zaman aşımı.
148	- **Sahte modelin sınırları:** Bir model değildir; birkaç Türkçe kalıp tanır (şehir, "son N gün/hafta/ay", sepet, alışveriş yapan ya da yapmayan, dil, kanal). Yaş, cinsiyet gibi ifade edilemeyen ölçütleri uyarı olarak listeler; ölçüt bulamadığı brief'te kural uydurmaz.
149	
150	## Gönderim ve hız sınırı
151	
152	- **Onay:** Varsa her uyarı tek tek işaretlenir ve kısa bir gerekçe yazılır. Onay kitleyi, içeriği, kanalları ve SMS altbilgisini kilitler; sonraki bir düzenleme onayı kaldırır.
153	- **Gönder:** Kanal başına kişi sayılarıyla bir kez daha sorulur. İstek hemen döner (bütün seed'e gönder 20 ms civarında, R14a); mesajları worker ardından oluşturur, dashboard o anda "Mesajlar kuyruğa alınıyor…" der. Gönderim başlayınca kampanya düzenlenemez.
154	- **İzin:** Kitle sayılırken ve her mesaj gönderilmeden hemen önce kanal izni kontrol edilir; arada izni kalkan kişi `atlandı` olur.
155	- **Dashboard:** Her kanalda kuyrukta, işleniyor, tekrar denenecek, gönderildi, başarısız ve atlandı sayıları, ilerleme ve iki hız:
156	  - **İstek/sn:** Sağlayıcıya giden her istek, tekrar denemeler dahil. Hız sınırının saydığı budur: kanal başına saniyede 90 (`SEND_RATE_PER_SECOND`, 1–100).
157	  - **Gönderildi/sn:** Sağlayıcının kabul ettiği mesajlar. Sahte sağlayıcı bilerek hata ürettiği için (%5 5xx, %3 429, %1 kabulden sonra zaman aşımı) yaklaşık 82 görünür.
158	
159	  Bağlantı koparsa "yeniden bağlanıyor" der ve kendiliğinden döner. Sunucu veritabanını okuyamazsa son sayıları "güncellenemiyor" diye gösterir, "Canlı" demez.
160	
161	**Hız sınırını görmek:** Örnek brief yaklaşık 400 mesajla birkaç saniyede biter. Binlerce kişiyi seçen şu brief'i kullanın:
162	
163	> Türkçe konuşan ve son 6 ayda alışveriş yapan kullanıcılara SMS ve e-posta ile %10 indirim duyurusu gönder.
164	
165	Kitle 2.405 kişi: SMS 1.607 ve e-posta 1.788 mesaj. Gönderim yaklaşık 35 sn sürer. İlk 20 sn'de dashboard her kanalda saniyede yaklaşık 90 istek gösterir; kalan süre son tekrar denemelerin beklemesidir.
166	
167	**Gönderim bitince kontrol:**
168	
169	```bash
170	make send-check CAMPAIGN=<kampanya-id>
171	```
172	
173	Kampanya kimliği sayfanın adresindedir (`/kampanyalar/<kampanya-id>`). Komut kanal başına şunları yazar:
174	- **Kayıp ya da çift yok:** dashboard'daki "gönderildi" = sağlayıcının kabulü; hiçbir adres ve anahtar iki kez kabul edilmemiş.
175	- **Sağlayıcının kendi 429'u 0:** bilerek üretilen 429'lar ayrı sütunda gösterilir.
176	- **1 sn tepe değeri ≤ 100:** hem isteğin worker'dan çıktığı anda hem sağlayıcıya varışta.
177	
178	Bir kontrol tutmazsa komut 1 ile çıkar.
179	
180	**Sahte sağlayıcının ayarları:**
181	- `MOCK_PROVIDER_5XX_PERCENT`, `MOCK_PROVIDER_429_PERCENT`, `MOCK_PROVIDER_TIMEOUT_PERCENT`: hata oranları (5, 3, 1).
182	- `MOCK_PROVIDER_LATENCY_MS` (`50-500`): gecikme aralığı.
183	- `MOCK_PROVIDER_RATE_LIMIT` (100/sn): kendi sınırı.
184	- `MOCK_PROVIDER_SEED`: aynı tohumla aynı istek aynı hatayı alır.
185	- Çalışırken değiştirmek için `make provider-faults P5XX=40`; değersiz çağrı varsayılanlara döner.
186	
187	## Zamanlanmış gönderim
188	
189	Onaylanmış bir kampanya ileri bir tarih ve saate planlanabilir (D28):
190	- Saatler İstanbul saatiyle seçilir ve gösterilir. En erken bir dakika, en geç 30 gün sonrası seçilebilir.
191	- Planlarken o anki tahmini kitle görünür. Kitle gönderim başladığı anda yeniden belirlenir: "son 30 günde satın alma yok" kuralında arada alışveriş yapan kişiye hatırlatma gitmez.
192	- Planlanmış kampanya düzenlenemez; saat gelene kadar "Planı iptal et" ile iptal edilir.
193	- Plan veritabanında durur. Sistem kapalıyken saat geçerse worker açılınca gönderimi başlatır; dashboard planlanan saati, başlama saatini ve gecikmeyi gösterir.
194	- İki worker olsa da gönderim bir kez başlar; iptal ile başlama aynı ana denk gelirse yalnızca biri olur.
195	
196	**Nasıl denenir:**
197	1. Onaylı bir kampanyada "İleri bir zamana planla" ile 2–3 dakika sonrasını seçin. Liste ve sayfa "Planlandı" ve saati gösterir.
198	2. Saat gelince sayfa kendiliğinden gönderime geçer.
199	3. Gecikmeyi görmek için saat gelmeden `docker compose stop worker`, saat geçince `docker compose start worker`.
200	
201	## Kullanıcının diline göre içerik ve A/B
202	
203	**İngilizce metin (D30):**
204	- Brief kartında ya da yeni kampanya formunda "İngilizce konuşanlara İngilizce metin gönder" açılır. Seed'deki kullanıcıların yaklaşık %10'unun dili İngilizce; örnek brief'in kitlesinde 291 kişiden 29'u.
205	- Model iki metni tek seferde yazar; içerik adımında "Türkçe" ve "İngilizce" sekmeleri görünür. Her metin aynı sınırlardan ve doğruluk kontrollerinden ayrı geçer (tarih ve son gün kontrolleri yalnızca Türkçede).
206	- Dili İngilizce olan alıcıya İngilizce metin gider (ad yoksa "Valued customer"; abonelikten çıkma satırı da İngilizce). Diğer herkes Türkçesini alır. İngilizce açık ama İngilizce metin yoksa onay beklenir.
207	
208	**A/B varyantları:**
209	- "A/B testi: her dilde iki metin" açılırsa model her dilde aynı teklifi iki farklı biçimde yazar.
210	- Her dilin alıcıları kişiye göre sabit biçimde ikiye bölünür: aynı kişi SMS'te ve e-postada aynı metni alır.
211	- Dashboard'daki "Metin setleri" kartı her kolu ayrı sayar. Küçük kitlede kollar tam yarı yarıya olmayabilir; pay kartta görünür.
212	- Kazanan seçilmez (bkz. [Bilinen sınırlamalar](#bilinen-sınırlamalar)).
213	
214	**Nasıl denenir:** İngilizce seçeneğini (ve isterseniz A/B'yi) açın, kitleyi ve içeriği üretin, "Önizle"de dili İngilizce olan bir alıcı seçin. Gönderimden sonra:
215	
216	```bash
217	make psql
218	```
219	
220	Açılan psql'de `SELECT variant, count(*) FROM messages WHERE campaign_id = '<id>' GROUP BY 1;` her setin mesajlarını sayar.
221	
222	## Testler ve doğrulama
223	
224	| Komut | Ne yapar |
225	|---|---|
226	| `make test` | Backend (gerçek Postgres, `-race`) ve frontend (Vitest) testleri; internetsiz bir Docker ağında, API key'siz. Yaklaşık 2–3 dk |
227	| `make lint` | golangci-lint, ESLint, vue-tsc, actionlint |
228	| `make smoke` | Çalışan yığının sağlığı (yukarıda) |
229	| `make api-smoke` | Örnek ve demo brief'i çalışan yığında nginx üzerinden API'ye koşar: sayılar referans SQL'le, onay, gönder, `completed`, send-check; sonda bütün seed'e gönderin ≤ 500 ms olduğu |
230	| `make e2e` | Tarayıcı testi (Playwright): örnek brief'i yeni kampanya sayfasından `Tamamlandı`'ya götürür; gönderim sırasında api yeniden başlatılır, dashboard kendiliğinden döner; sonra send-check |
231	| `make chaos` | Çalışan yığını bilerek bozar, her adımı send-check'le bitirir (aşağıda) |
232	| `make scale-check` | 100.000 kullanıcıyla ayrı bir yığında sayım ve kuyruğa alma süresi |
233	| `make verify` | Sırayla lint, test, yığın sağlığı, api-smoke ve tarayıcı testi; ilk hatada durur |
234	
235	Test kapsamı:
236	- **Senaryolar:** architecture.md'deki 39 kayıp ve çift gönderim senaryosunun her birinin etiketli bir testi var. Worker'ı kill -9 gibi durduran ve bağlantıları kesen test altyapısı kullanılır (D26).
237	- **Uçtan uca:** örnek brief'in tam yığında uçtan uca testi var (R44).
238	- **Ortak vektörler:** Go ve Vitest aynı Türkçe metin vektörlerini kullanır.
239	
240	**`make chaos` adımları:**
241	- **rate:** hatalar kapalı, iki worker, aynı anda iki kampanya. Kanal başına hiçbir 1 sn'de 100'den fazla istek yok; ortalama ≥ 80/sn.
242	- **kill-worker:** gönderimin yaklaşık %30'unda worker `kill -9` ile durdurulur ve yeniden başlar; uçuştaki mesajlar kira dolunca yeniden alınır.
243	- **provider-down:** sağlayıcı 30 sn durur; mesajlar tekrar denenerek tamamlanır.
244	- **db-down:** Postgres 20 sn durur; o sırada API 503 döner, sonra kendiliğinden toparlanır.
245	- **all-fail:** sağlayıcı her isteği reddeder; her mesaj 6. denemede `failed`, kampanya `completed_with_failures`, sonsuz tekrar yok.
246	
247	**Son ölçümler** (2026-12-01; ayrıntı ve koşu numaraları [requirements.md §8](docs/requirements.md)'de):
248	- `make verify` 5/5 geçti; `make test` üç ardışık koşuda yeşil (30 Go paketi, 210 web testi).
249	- CI'da chaos: iki worker ve iki kampanyada kanal başına tepe 91/sn, ortalama 89,4/sn, sağlayıcının kendi 429'u 0. Kesinti ve çökme adımlarında kayıp ve çift 0.
250	- `make scale-check` (yerel arm64, 100.000 kullanıcı): bütün tabanın sayımı 0,96 sn (sınır 2 sn); 139.454 mesaj gönderden 0,36 sn sonra kuyruktaydı (sınır 30 sn).
251	
252	**CI:** Her push ve PR'da yedi iş koşar: `make lint`, `make test`, compose smoke (`.env`'siz up, smoke, api-smoke ve sahte modele karşı smoke-live), tarayıcı testi, `make chaos`, `make image-scan` ve `make secrets-scan`.
253	
254	## Ekran görüntüleri
255	
256	Sayfa düzeni (D29):
257	- Üstte adım çubuğu (Brief → Kitle → İçerik → Onay → Gönderim).
258	- Solda üzerinde çalışılan adım, sağda gidecek kişi sayıları ve onayı bekleten engeller.
259	- İçerik yazılırken yanında SMS balonu ve e-posta kartı olarak görünür.
260	- Gönderim başlayınca dashboard sayfanın başına geçer.
261	- Arayüz sistemin açık ya da koyu temasını izler.
262	
263	> **Ekran görüntüleri sahte modelle alınmıştır.** Kitle kuralı ve metinler mock-llm'in ürettiğidir; gerçek Claude'un çıktısı farklı olabilir.
264	
265	| Kitle | İçerik |
266	|---|---|
267	| ![Kitle: kural ve kanal başına erişim](docs/img/02-kitle.png) | ![İçerik: akarak gelen ve doğrulanan metin](docs/img/03-icerik.png) |
268	
269	| Onay | Gönderim |
270	|---|---|
271	| ![Onay](docs/img/04-onay.png) | ![Dashboard: tamamlanan gönderim](docs/img/05-gonderim.png) |
272	
273	Telefon genişliğinde: [kampanya sayfası](docs/img/06-telefon-kampanya.png), [kampanya listesi](docs/img/07-telefon-liste.png). Yeni kampanya sayfası: [docs/img/01-yeni-kampanya.png](docs/img/01-yeni-kampanya.png). Görüntüler `make screenshots` ile aynı tarayıcı akışından üretilir.
274	
275	## Bilinen sınırlamalar
276	
277	- **Gerçek Claude API'siyle hiç denenmedi.** Geliştirme ortamında API key yoktu. Bütün testler, ekran görüntüleri ve ölçümler sahte modelle (mock-llm) alındı.
278	  - **Doğrulananlar:**
279	    - Giden istekler Messages API'nin dokümante biçimine uyuyor: golden request testleri ve mock-llm'in taklit ettiği 400 kuralları.
280	    - Akış olay dizisi, akış ortasında hata, `max_tokens` ve `refusal` ele alınıyor.
281	    - Retry, onarım ve zaman aşımları her hata sınıfında çalışıyor.
282	    - Çıktı ne olursa olsun doğrulayıcılardan geçiyor.
283	  - **Doğrulanamayanlar:**
284	    - gerçek modelin bu prompt'larla ürettiği kuralların ve metinlerin kalitesi;
285	    - gecikme ve token sayıları;
286	    - refusal fallback'in beta alanının API'de kabul edilip edilmediği (bu yüzden varsayılan kapalı).
287	  - Key'i olan [yukarıdaki](#llm-gerçek-model-ve-sahte-model) `make smoke-live` ile dener.
288	- **A/B'de kazanan seçilmiyor.** Sahte sağlayıcı açılma ve tıklama verisi üretmiyor; kollar yalnızca gönderildi, başarısız ve atlandı olarak sayılır. Kitle kişiye göre md5 ile bölünür. Küçük kitlede kollar birkaç puan sapabilir; bu sapma dashboard'da görünür.
289	- **"Gönderildi", sağlayıcının kabulüdür, teslim değil (D12).** Teslim raporu (webhook) yok.
290	- **Giriş ve rol yetkisi yok (D10).** Uygulama yalnızca 127.0.0.1'e açılır; CSRF ve DNS rebinding'e karşı Origin, Host ve `Idempotency-Key` kontrolleri var. Hazırlayan ve onaylayan ayrımı (dört göz) yok.
291	- **Sağlayıcı sahte; test ortamında veritabanımızı paylaşır.** Mock sağlayıcı anahtar deposunu ve istek kaydını aynı Postgres'te, ayrı şemada tutar. `make chaos`'un db-down adımında sağlayıcı da kayıt yazamaz; o adımda istek sayısı karşılaştırılmaz.
292	- **Doğruluk kontrollerinin dil sınırı.** Tarih ve "son gün" kontrolleri yalnızca Türkçe ifadeleri tanır. Oran, tutar, bağlantı ve kupon kontrolleri iki dilde de çalışır. Yazıyla yazılmış sayılar tanınmaz.
293	- **Zamanlanmış gönderimin dakikliği ölçülmedi.** Worker saniyede bir kontrol eder. Testler saati ileri alarak çalışır; gerçek başlama sapması (hedef ±5 sn) ayrıca ölçülmedi.
294	- **Uyku ve saat sıçraması.** Docker'ın sanal makinesi askıya alınıp uyandığında (ör. dizüstünün kapağı kapanınca) veritabanı saati ileri atlar. O anda süren bir gönderimde hız sınırı aşılabilir ve bazı mesajlar 5 dk sınırını geçip başarısız olabilir. Bir kez gözlendi; normal çalışmada olmayan bir durum olduğu için düzeltilmedi.
295	- **İmaj taraması yalnızca zafiyetlere bakar.** Git geçmişi ve dosyalar gitleaks ile gizli bilgi için taranır; imajların içi gizli bilgi için taranmaz.
296	- **Çekirdek paketlerin test kapsamı:** segment %80, content %91, dispatch %80, llm %90; `jsonx` %69 (hedef %70).
297	
298	## Geliştirme fırsatları
299	
300	**Sektörde olup kapsam dışı bırakılanlar:**
301	- **Kendine test gönderimi:** Onaydan önce metnin pazarlamacının kendi telefonuna ve adresine gönderilmesi. Bugün yalnızca ekranda önizleme var.
302	- **Kişi başına sıklık sınırı:** Aynı kişiye belirli bir sürede en fazla N mesaj. Bugün iki ayrı kampanya aynı kişiye arka arkaya gidebilir.
303	- **Sessiz saatler:** Gece saatlerinde gönderimin ertelenmesi. Bugün gönderim, ya da planlanan an, saate bakmaz.
304	- **İYS ve SMS'teki ret talimatı:**
305	  - Türkiye'de ticari ileti için İleti Yönetim Sistemi'ne (İYS) kayıtlı izin ve SMS'te ücretsiz ret yolu gerekir.
306	  - Bugün izin seed'deki bir alandır; İYS sorgusu yok.
307	  - SMS'teki ret metni yalnızca isteğe bağlı sabit altbilgiyle (`SMS_FOOTER`) eklenebilir. E-postada abonelikten çıkma bağlantısı var; sayfa bir demo.
308	- **Türkçe karakterlerin SMS uzunluğuna etkisi:**
309	  - ş, ğ, ı gibi harfler içeren bir SMS gerçek operatörde UCS-2'ye düşer: parça başına 70 karakter (birleşik mesajda 67).
310	  - Bugün sınır 160 kod noktasıdır ve parça sayısı arayüzde yalnızca bilgi olarak gösterilir.
311	  - Maliyet hesabı, GSM-7'ye uygun yazım önerisi ya da parça sınırı yok.
312	
313	**Yapılmayan bonuslar ve sonraki adımlar:**
314	- Gönderim sürerken kampanya iptali.
315	- Teslim raporu simülasyonu (webhook ile delivered/undelivered).
316	- LLM değerlendirme seti (golden brief'lerle doğruluk oranı).
317	- Rol bazlı yetki.
318	- A/B için açılma ve tıklama verisiyle kazanan seçimi.
319	- Gerçek bir sağlayıcı adaptörü.
320	- Akış denetiminin dördüncü grubundan kalanlar (D31): İngilizce binlik ayırıcı, içerik sorunlarının sayısına sınır ve benzerleri.
321	- **Ölçek:** Bugünkü tasarım tek Postgres ile kanal başına 100/sn hedefini karşılıyor. Milyonlarca kişi için kuyruğun bölümlenmesi ve hız sınırının dağıtık bir sayaca taşınması [architecture.md §9](docs/architecture.md)'da tartışılıyor.
322	
323	## Ortam değişkenleri
324	
325	Hepsi isteğe bağlıdır; boş değer compose'taki varsayılana düşer. Tam liste ve açıklamalar `.env.example`'da; kod bu listeyle birebir eşleşir (test).
326	
327	| Değişken | Varsayılan | İş |
328	|---|---|---|
329	| `ANTHROPIC_API_KEY` | boş | Claude API key; boşsa sahte model |
330	| `LLM_PROVIDER` | `auto` | `auto`, `mock` ya da `claude` |
331	| `LLM_MODEL`, `LLM_EFFORT` | `claude-opus-5-5`, `low` | Model ve effort |
332	| `LLM_REFUSAL_FALLBACK` | `off` | Reddedilen isteği yedek modele verme (beta) |
333	| `LLM_RATE_PER_MINUTE` | `10` | İstemci başına dakikada LLM üretimi (0: sınırsız) |
334	| `MOCK_LLM_SCENARIO`, `MOCK_LLM_CHUNK_DELAY_MS` | `ok`, `80` | Sahte modelin varsayılan senaryosu ve akış hızı |
335	| `SEND_RATE_PER_SECOND` | `90` | Kanal başına saniyede en fazla gönderim (1–100) |
336	| `SMS_FOOTER` | boş | SMS'e eklenen sabit satır; 160'a sayılır |
337	| `PUBLIC_BASE_URL` | `http://127.0.0.1:8088` | Mesajlardaki bağlantıların adresi |
338	| `UNSUBSCRIBE_HMAC_KEY` | demo değeri | Abonelikten çıkma token'ının anahtarı |
339	| `MOCK_PROVIDER_*` | 5, 3, 1, `50-500`, 100, sabit tohum | Sahte sağlayıcının hataları, gecikmesi, sınırı ve tohumu |
340	| `WEB_PORT` | `8088` | Arayüzün host portu (yalnızca 127.0.0.1) |
341	| `MIGRATOR_DB_PASSWORD`, `APP_DB_PASSWORD`, `MOCK_DB_PASSWORD` | demo değerleri | Veritabanı rolleri (yalnızca iç ağ) |
342	| `SEED_USERS` | `5000` | Seed kullanıcı sayısı; değişince `make reset` |
343	| `LOG_LEVEL` | `info` | Log seviyesi |
344	
345	## Komutlar
346	
347	`make help` bütün hedefleri listeler.
348	
349	| Komut | İş |
350	|---|---|
351	| `make up` / `make down` | Yığını başlatır (sağlıklı olana kadar bekler) / durdurur |
352	| `make ps` | Servislerin durumu |
353	| `make reset` | Yığını durdurur ve veritabanını siler |
354	| `make logs SERVICE=api` | Logları izler |
355	| `make psql` | Yönetici rolüyle psql |
356	| `make metrics` | api ve worker'ın `scc_` metrikleri |
357	| `make send-check CAMPAIGN=<id>` | Biten gönderimi sağlayıcının kayıtlarıyla karşılaştırır |
358	| `make provider-faults P5XX=40` | Sahte sağlayıcının hata oranlarını değiştirir |
359	| `make smoke-live` | Key varsa örnek brief'in kitle ve içerik adımlarını gerçek API'yle koşar |
360	| `make screenshots` | README ekran görüntülerini üretir |
361	| `make image-scan` | İmajları Trivy ile zafiyetlere karşı tarar |
362	| `make secrets-scan` | gitleaks: git geçmişi ve commit'lenebilecek dosyalar |
363	
364	Test ve doğrulama komutları [yukarıda](#testler-ve-doğrulama).
365	
366	## Repo düzeni
367	
368	```
369	backend/   Go modülü: api, worker, migrate-seed (cmd/scc), mock-llm, mock-provider; internal/ paketleri
370	web/       Vue 3 + TypeScript arayüzü, nginx yapılandırması, e2e/ (Playwright)
371	scripts/   smoke, api-smoke, e2e, send-check, chaos, scale-check, verify, temiz klon kontrolü
372	docs/      mimari, API, gereksinimler, ekran görüntüleri
373	.claude/   Claude Code izin kuralları, hook'lar, skill'ler ve subagent'lar
374	ai-sessions/  Claude oturumlarının temizlenmiş dışa aktarımları
375	```
376	
377	Backend paketlerinin sorumlulukları ve bağımlılık yönü [CLAUDE.md](CLAUDE.md#dizin-haritası)'de.
378	
379	## Claude ile geliştirme
380	
381	Proje baştan sona Claude Code ile, fazlara bölünerek geliştirildi. Her fazın hedefini ve her kararı geliştirici verdi; faz kayıtları [requirements.md §8](docs/requirements.md)'de.
382	- **CLAUDE.md:** Projeye özgü kurallar, değişmez kurallar ve değişiklik tarifleri.
383	- **`.claude/`:**
384	  - **İzin kuralları:** `.env` okunamaz.
385	  - **Hook'lar:** `bash-guard` gizli bilgiyi basan komutları engeller; `commit-gate` commit'ten önce mesajı, taramayı, lint'i ve testi denetler.
386	  - **Skill'ler:** `verify`, `phase-close`, `ai-session-export`.
387	  - **Subagent'lar:** `code-reviewer`, `requirements-auditor`.
388	- **Oturum kayıtları:** [ai-sessions/](ai-sessions/README.md). Dışa aktarımlar commit'ten önce temizlenir; `make scrub-check` 0 bulgu ister.
389	
390	## Geliştirme
391	
392	Klonladıktan sonra bir kez:
393	
394	```bash
395	make hooks
396	```
397	
398	Bu komut git pre-commit hook'unu kurar: her commit'te staged dosyalar ve `ai-sessions/` gitleaks ile taranır (Docker'da). `make go-tidy` ve `make web-lock` bağımlılık kilit dosyalarını container içinde üretir.
399	
````

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/README.md",
 "offset": 29,
 "limit": 67
}
```

#### Araç sonucu

````
29	
30	Arka planda başlatıp bütün servisler sağlıklı olana kadar beklemek için `make up`.
31	
32	**Örnek brief'le deneme:**
33	1. "Yeni kampanya"ya şu brief'i yazın, SMS ve e-postayı seçin:
34	   > Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.
35	2. **Kitleyi çıkar:** model brief'i kurala çevirir (şehir İstanbul, son 30 günde sepete ekleme var, satın alma yok). 291 kişi eşleşir; izin ve geçerli adres sonrası SMS 192, e-posta 215 kişi.
36	3. **İçeriği üret:** metin ekrana akarak gelir. Karakter sayaçları ve en uzun adla önizleme görünür; brief'te olmayan bir oran ya da bağlantı varsa uyarı çıkar.
37	4. **Onayla**, sonra **Gönder.** Dashboard kanal başına sayıları, iki hızı ve ilerlemeyi canlı gösterir; gönderim birkaç saniyede `Tamamlandı` olur.
38	5. **Kontrol:** `make send-check CAMPAIGN=<kampanya-id>` dashboard'daki "gönderildi"nin sağlayıcının kabulüne eşit olduğunu, çift mesaj olmadığını ve 1 sn'de 100 sınırının aşılmadığını gösterir.
39	
40	## Mimari özet
41	
42	```mermaid
43	flowchart LR
44	  B[Tarayıcı] -->|HTTP + SSE, 127.0.0.1| W[web: nginx + Vue]
45	  W -->|/api| A[api: Go]
46	  A -->|Messages API| L[Claude API ya da mock-llm]
47	  A --> P[(PostgreSQL)]
48	  K[worker: Go] --> P
49	  K -->|SMS / e-posta| M[mock-provider]
50	  M --> P
51	```
52	
53	| Servis | İşi |
54	|---|---|
55	| `web` | Vue 3 arayüzünü sunar; `/api`'yi aynı origin'den, canlı akışı tamponlamadan api'ye iletir. Host'a açık tek servis |
56	| `api` | Kampanya yaşam döngüsü: brief, LLM ile kitle ve içerik, doğrulama, sürümlü düzenleme, onay, gönder, zamanlanmış gönderim, canlı durum (SSE). Sağlayıcıyı çağırmaz |
57	| `worker` | Gönderimi yapar: dondurulan kitleden mesajları oluşturur, kiralar, hız sınırına göre slot ayırır, sağlayıcıya gönderir, sonucu sınıflar ve tekrar dener; zamanı gelen planları başlatır, biten kampanyaları kapatır |
58	| `postgres` | Tek durum kaynağı: kampanyalar, sürümler, mesaj kuyruğu, hız sınırı satırları, LLM kayıtları, seed |
59	| `mock-llm` | Anthropic Messages API'nin istek ve akış biçimini taklit eder; key yokken aynı Claude istemcisi buna bağlanır |
60	| `mock-provider` | SMS/e-posta sağlayıcısı taklidi: idempotency anahtarı, bilerek üretilen hatalar, kendi 100/sn sınırı, inceleme ucu |
61	| `migrate-seed` | Tek seferlik iş: migration'lar, roller ve seed |
62	
63	**Akış:**
64	1. **Brief'ten kural:** Brief, model tarafından bir segment kuralına (`segment.v1` JSON) çevrilir. Kural şemadan ve beyaz listeden geçer; derleyici onu parametreli SQL'e çevirir ve kanal başına ulaşılabilir kişi sayılır.
65	2. **İçerik:** Model SMS'i, e-posta konusunu ve gövdesini akışla yazar. Çıktı şemadan, karakter sınırlarından (kitledeki en uzun adla) ve brief'le doğruluk karşılaştırmasından geçer.
66	3. **Onay:** İçeriği ve kitleyi kilitler.
67	4. **Gönder:** Kitleyi kanal başına bir listeye dondurur ve hemen döner.
68	5. **Gönderim:** Worker mesajları oluşturur ve gönderir. Dashboard 500 ms'lik anlık görüntülerle güncellenir.
69	
70	**Ana kararlar:**
71	- **Kuyruk, broker yok (D0, D1):** Postgres merkezli. Kuyruk `messages` tablosu; worker'lar `FOR UPDATE SKIP LOCKED` ile kiralar; çöken worker'ın mesajları kira dolunca yeniden alınır.
72	- **Hız sınırı (D2):** Kanal başına veritabanında bir GCRA satırı, 90/sn (100'ün altında pay). Slotlar veritabanı saatinde verilir, her worker kendi saatine çevirir; birden çok worker birlikte sınırı aşmaz.
73	- **Çift gönderim yok (D3, D4):**
74	  - Mesaj başına deterministik idempotency anahtarı.
75	  - Sağlayıcı aynı anahtara ilk kabulünü tekrar eder; her sonuç yazımı kira token'ına bağlıdır.
76	  - Hatalar sınıflanır; en fazla 6 deneme ve 5 dk.
77	- **LLM çıktısı (D5, D6, D20, D23):**
78	  - Yalnızca veridir: şemadan ve doğrulayıcılardan geçmeyen çıktı onarıma ya da "yorumlanamadı"ya gider; SQL'e ya da şablona çalıştırılarak girmez.
79	  - Resmî Go SDK kullanılır. İçerik akışlı üretilir.
80	- **Tutarlılık (D7, D8, D13):**
81	  - Kampanya ve mesaj durumları yalnızca durum makinesiyle, koşullu (CAS) `UPDATE`'le değişir.
82	  - Kullanıcı eylemleri `If-Match` (sürüm) ve `Idempotency-Key` taşır.
83	  - Canlı durum SSE'dir.
84	- **Diğer:** Zamanlanmış gönderim (D28), dile göre içerik ve A/B (D30), akış denetiminin dayanıklılık önlemleri (D31).
85	
86	Bileşen sınırları, veri modeli, durum tabloları, hata noktaları ve 39 kayıp/çift gönderim senaryosu [docs/architecture.md](docs/architecture.md)'de.
87	
88	## Health check ve metrics
89	
90	Her serviste iki sağlık ucu var. compose bunları healthcheck olarak kullanır; `docker compose ps` her servisin durumunu gösterir.
91	
92	| Adres | Nerede | Ne döner |
93	|---|---|---|
94	| `GET /healthz` | web (host'tan: <http://127.0.0.1:8088/healthz>) | `200 ok`; nginx ayakta |
95	| `GET /healthz` | api, worker, mock-provider, mock-llm (iç ağ, port 8080) | `200 {"status":"ok","service":"<ad>"}`: süreç ayakta |
````

### Araç çağrısı: Bash

```
{
 "command": "grep -oE \"^#+ D[0-9]+|^\\#\\#\\# D[0-9]+|\\*\\*D[0-9]+\" DECISIONS.md | grep -oE \"D[0-9]+\" | sort -t D -k1.2 -n | uniq | tail -3; grep -cE \"^\\| S[0-9]+ \" docs/architecture.md; grep -oE \"^\\| S[0-9]+\" docs/architecture.md | tail -2; ls web/nginx/; ls .claude/skills .claude/agents; ls ai-sessions/ | head"
}
```

#### Araç sonucu

```
D29
D30
D31
39
| S35
| S36
nginx.conf
.claude/agents:
code-reviewer.md
requirements-auditor.md

.claude/skills:
ai-session-export
phase-close
verify
README.md
```

### Araç çağrısı: Bash

```
{
 "command": "grep -nE \"^#+ .*D3[0-9]|^## D|^### D\" DECISIONS.md | tail -5; grep -oE \"^\\| S[0-9]+[a-z]?\" docs/architecture.md | sort -u | wc -l; cat web/nginx/nginx.conf | grep -nE \"location|return|try_files|healthz\" "
}
```

#### Araç sonucu

```
952:## D27 — Tarayıcıda uçtan uca test (R57)
974:## D28 — Zamanlanmış gönderim (bonus)
999:## D29 — Arayüz düzeni ve görsel sistem
1031:## D30 — Metin setleri: kullanıcının diline göre içerik ve A/B varyantları (bonus, R54, R53)
1155:## D31 — Akış denetimi: takılma, veri kaybı ve canlı durum
      39
35:        location = /healthz {
38:            return 200 "ok\n";
41:        location /api/ {
58:        location / {
59:            try_files $uri $uri/ /index.html;
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rn \"D32\" DECISIONS.md docs/*.md CLAUDE.md | head -5; grep -oE \"^\\| S[0-9]+[a-z]?\" docs/architecture.md | sort -u | tr '\\n' ' '"
}
```

#### Araç sonucu

```
| S1 | S10 | S11 | S12 | S13 | S14 | S15 | S16 | S17 | S18 | S19 | S2 | S20 | S21 | S22 | S23 | S24 | S25 | S26 | S27 | S28 | S29 | S3 | S30 | S31 | S32 | S33 | S34 | S35 | S36 | S37 | S38 | S39 | S4 | S5 | S6 | S7 | S8 | S9
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 30,70p web/nginx/nginx.conf; cat -n scripts/smoke.sh | grep -nE \"readyz|metrics|root|port|migrate|healthy|404|ok \" | head -30"
}
```

#### Araç sonucu

```
    server {
        listen 8080;
        root /usr/share/nginx/html;

        location = /healthz {
            access_log off;
            default_type text/plain;
            return 200 "ok\n";
        }

        location /api/ {
            set $api_upstream http://api:8080;
            proxy_pass $api_upstream;
            proxy_http_version 1.1;
            proxy_set_header Connection "";
            # The original Host, port included: the API checks the host name
            # (DNS rebinding) and compares Origin with it, port included, so a
            # page from another local port cannot post (D10).
            proxy_set_header Host $http_host;
            proxy_set_header X-Request-ID $request_id;
            # The client the per-client LLM limit counts (R36g).
            proxy_set_header X-Real-IP $remote_addr;
            # Server-sent events must not be buffered.
            proxy_buffering off;
            proxy_read_timeout 1h;
        }

        location / {
            try_files $uri $uri/ /index.html;
        }
    }
}
6:     6	port="${WEB_PORT:-8088}"
7:     7	base="http://127.0.0.1:${port}"
14:    14			echo "ok   $name"
23:    23	check "an unknown /api route is a JSON 404 from the api" sh -c "curl -s --max-time 5 '$base/api/__smoke__' | grep -q '\"code\":\"NOT_FOUND\"'"
24:    24	check "internal /readyz is not proxied" sh -c "! curl -s --max-time 5 '$base/readyz' | grep -q '\"checks\"'"
26:    26		check "$svc is healthy" sh -c "docker compose ps --format '{{.Health}}' $svc | grep -qx healthy"
28:    28	check "migrate-seed exited with code 0" sh -c "docker compose ps -a --format '{{.ExitCode}}' migrate-seed | grep -qx 0"
30:    30	# `docker compose port` prints ":0" for an unpublished port, so read the
31:    31	# container's actual host port bindings instead.
32:    32	no_host_port() {
36:    36	check "postgres publishes no host port" no_host_port
38:    38	# R36g: no process of the stack runs as root (postgres drops to its own user
39:    39	# in its entrypoint; our images run as a fixed non-root user).
40:    40	no_root() {
42:    42			! printf '%s\n' "$out" | awk 'NR > 1 && ($3 == "root" || $3 == "0") { found = 1 } END { exit !found }'
44:    44	check "no process runs as root" no_root
```

### Araç çağrısı: Bash

```
{
 "command": "grep -n \"func Liveness\\|func Readiness\" -A25 backend/internal/httpx/*.go | grep -nE \"status|service|checks|unavailable|WriteJSON\" | head; grep -n \"func NewRegistry\" -A8 backend/internal/metrics/metrics.go; grep -n \"readyz\\|healthz\" backend/internal/mockllm/mockllm.go backend/cmd/mock-llm/*.go backend/internal/worker/*.go backend/internal/mockprovider/*.go 2>/dev/null | grep -v _test | head"
}
```

#### Araç sonucu

```
1:backend/internal/httpx/httpx.go:102:func Liveness(service string) http.HandlerFunc {
3:backend/internal/httpx/httpx.go-104-		WriteJSON(w, http.StatusOK, map[string]any{"status": "ok", "service": service})
9:backend/internal/httpx/httpx.go:110:func Readiness(service string, timeout time.Duration, checks map[string]Check, log *slog.Logger) http.HandlerFunc {
10:backend/internal/httpx/httpx.go-111-	names := make([]string, 0, len(checks))
11:backend/internal/httpx/httpx.go-112-	for name := range checks {
23:backend/internal/httpx/httpx.go-124-			if err := checks[name](ctx); err != nil {
32:backend/internal/httpx/httpx.go-133-		status, state := http.StatusOK, "ok"
34:backend/internal/httpx/httpx.go-135-			status, state = http.StatusServiceUnavailable, "unavailable"
22:func NewRegistry() *prometheus.Registry {
23-	r := prometheus.NewRegistry()
24-	r.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
25-	return r
26-}
27-
28-// Handler serves a registry in the Prometheus text format.
29-func Handler(r *prometheus.Registry) http.Handler {
30-	return promhttp.HandlerFor(r, promhttp.HandlerOpts{Registry: r})
backend/internal/mockllm/mockllm.go:98:	mux.HandleFunc("GET /healthz", live)
backend/internal/mockllm/mockllm.go:99:	mux.HandleFunc("GET /readyz", live)
backend/internal/worker/worker.go:51:	mux.HandleFunc("GET /healthz", httpx.Liveness("worker"))
backend/internal/worker/worker.go:52:	mux.HandleFunc("GET /readyz", httpx.Readiness("worker", httpx.ReadyTimeout, map[string]httpx.Check{"database": d.DB.Ping}, d.Log))
backend/internal/mockprovider/mockprovider.go:154:	mux.HandleFunc("GET /healthz", httpx.Liveness("mock-provider"))
backend/internal/mockprovider/mockprovider.go:155:	mux.HandleFunc("GET /readyz", httpx.Readiness("mock-provider", httpx.ReadyTimeout, map[string]httpx.Check{
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 118,145p backend/internal/httpx/httpx.go; grep -rn \"Model kayıtları\\|AI kayıtları\" web/src | head; grep -rnE \"yeniden bağlanıyor|güncellenemiyor|'Canlı'|>Canlı<|Canlı\" web/src/components/*.vue | head -5; grep -rn \"Yeni kampanya\" web/src | head -3"
}
```

#### Araç sonucu

```
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()

		results := make(map[string]string, len(names))
		ready := true
		for _, name := range names {
			if err := checks[name](ctx); err != nil {
				ready = false
				results[name] = "fail"
				log.Warn("readiness check failed", "check", name, "error", err.Error())
				continue
			}
			results[name] = "ok"
		}

		status, state := http.StatusOK, "ok"
		if !ready {
			status, state = http.StatusServiceUnavailable, "unavailable"
		}
		WriteJSON(w, status, map[string]any{"status": state, "service": service, "checks": results})
	}
}

// ErrorBody is the API error envelope (Y24): a stable machine code, optional
// parameters and an English developer message. The UI renders Turkish text
// from the code.
type ErrorBody struct {
	Error ErrorDetail `json:"error"`
web/src/components/LLMCallsPanel.vue:50:    <summary>Model kayıtları <span class="hint">(teknik ayrıntı: her çağrının çıktısı, süresi ve doğrulama sonucu)</span></summary>
web/src/components/SendDashboard.vue:120:  if (state.value === 'reconnecting') return 'Bağlantı koptu, yeniden bağlanıyor…'
web/src/components/SendDashboard.vue:122:  return snap.value?.stale ? 'Sayılar şu an güncellenemiyor; son okunan durum gösteriliyor' : 'Canlı'
web/src/App.vue:33:        Yeni kampanya
web/src/views/CampaignListView.vue:70:        + Yeni kampanya
web/src/views/NewCampaignView.vue:95:    <h1>Yeni kampanya</h1>
```

### Araç çağrısı: Bash

```
{
 "command": "find backend -name '*_test.go' -exec dirname {} \\; | sort -u | wc -l; find backend -name '*.go' -exec dirname {} \\; | sort -u | wc -l; grep -n \"variants\\|Metin setleri\" web/src/components/SendDashboard.vue | head -3"
}
```

#### Araç sonucu

```
      30
      39
89:  const v = snap.value?.variants
316:      data-test="variants"
319:        <h2>Metin setleri</h2>
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rnE \"case 408|408|529|StatusConflict|>= 500\" backend/internal/llm/*.go | grep -v _test | head -8; grep -n \"CampaignScheduled\\|ContentSetsIncomplete\" backend/internal/campaign/approve.go backend/internal/campaign/state.go | head"
}
```

#### Araç sonucu

```
backend/internal/llm/runner.go:416:// classify sorts an HTTP or transport error (D6, R26b, R26d): 408, 409, 429
backend/internal/llm/runner.go:417:// and 5xx (529 included) are transient; every other status is final.
backend/internal/llm/runner.go:431:	case s == http.StatusRequestTimeout, s == http.StatusConflict, s == http.StatusTooManyRequests, s >= 500:
backend/internal/campaign/approve.go:152:			r.Blockers = append(r.Blockers, Blocker{Code: apperr.ContentSetsIncomplete, Params: map[string]any{"missing": missing}})
backend/internal/campaign/approve.go:180:	apperr.ContentSetsIncomplete: "the content lacks a text set the campaign writes for",
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rn \"idem.Sweep\\|Sweep(\" backend/internal/worker/*.go | grep -v _test | head -3; grep -rn \"24 \\* time.Hour\" backend/internal/worker/*.go backend/internal/idem/*.go | head"
}
```

#### Araç sonucu

```
backend/internal/worker/run.go:85:			if _, err := idem.Sweep(ctx, d.DB, 24*time.Hour); err != nil && ctx.Err() == nil {
```

### Araç çağrısı: SubagentHandback

```
{
 "message": "## Belge–kod denetimi: README.md ve docs/api.md\n\nHiçbir dosya değiştirilmedi. `.env` okunmadı.\n\n**Önemli not:** README.md denetim sırasında diskte yeniden yazıldı (git diff: +312/−126, commit edilmemiş). Aşağıdaki README satır numaraları **şu anki çalışma kopyasına** göredir (399 satır). Eski sürümdeki \"iskelet aşamasındadır\" satırı ve e2e işini atlayan CI listesi yeni sürümde artık yok; o yüzden tabloda yer almıyorlar. Terim karışıklığı ise yer yer sürüyor (aşağıda).\n\n### README.md\n\n| dosya:satır | ne yazıyor | kod ne diyor (dosya:satır) | önerilen düzeltme | tür |\n|---|---|---|---|---|\n| README.md:14 | \"D0–D32 kararları\" | DECISIONS.md'de son karar D31 (`## D31`, DECISIONS.md:1155); D32 repoda hiç geçmiyor | \"D0–D31\" | çelişki |\n| README.md:99 | \"`/readyz`, `/metrics` dışarıdan 404\" | nginx `location /` için `try_files $uri $uri/ /index.html` (web/nginx/nginx.conf:58-59). Host'tan `/readyz` ve `/metrics` 200 ile SPA'nın index.html'ini döner. smoke yalnızca yanıtta `\"checks\"` olmadığına bakıyor (scripts/smoke.sh:24) | \"nginx bu uçları api'ye iletmez; host'tan istenirse arayüz sayfası döner\" | çelişki |\n| README.md:131 | Kampanya sayfasındaki bölümün adı \"AI kayıtları\" | Arayüzde bölümün başlığı \"Model kayıtları\" (web/src/components/LLMCallsPanel.vue:50); docs/api.md:249 de \"Model kayıtları\" diyor | \"Model kayıtları\" | çelişki |\n| README.md:90 | \"Her serviste iki sağlık ucu var\" | web'de yalnızca `/healthz` var (nginx.conf:34-38); postgres'in HTTP ucu yok, healthcheck'i `pg_isready` (compose.yaml:39). Aynı README'nin 94-96. satırlarındaki tablo da bunu gösteriyor | \"Go servislerinde iki sağlık ucu var; web'de yalnızca /healthz, postgres'te pg_isready\" | çelişki |\n| README.md:96 | `/readyz`: \"api, worker, mock-provider\"; gövde `{\"status\":\"ok\",\"checks\":{...}}` | mock-llm de `/readyz` sunuyor (mockllm.go:99). Gövdede `service` alanı da var (httpx/httpx.go:136) | mock-llm'i ekle; gövdeye `\"service\":\"<ad>\"` ekle | eksik |\n| README.md:291 | \"Mock sağlayıcı anahtar deposunu…\" | README'nin geri kalanı \"Sahte sağlayıcı\" diyor (157, 180, 288, 358) | \"Sahte sağlayıcı\" | bayat (terim) |\n| README.md:377 | Paketlerin \"sorumlulukları ve bağımlılık yönü\" CLAUDE.md#dizin-haritası'nda | CLAUDE.md'nin dizin haritası paket sorumluluklarını listeliyor ama bağımlılık yönünden hiç söz etmiyor | \"bağımlılık yönü\"nü sil ya da architecture.md'ye bağla | çelişki |\n| README.md:233 (ilgili) | `make verify` \"lint, test, yığın sağlığı, api-smoke ve tarayıcı testi\" | README doğru (scripts/verify.sh:10 e2e'yi koşuyor). Ama `make help` metni tarayıcı testini atlıyor: \"lint, test, stack health and the API smoke test\" (Makefile:101) | Makefile:101'e \"and the browser test\" ekle | bayat (Makefile help) |\n\n### docs/api.md\n\n| dosya:satır | ne yazıyor | kod ne diyor (dosya:satır) | önerilen düzeltme | tür |\n|---|---|---|---|---|\n| docs/api.md:20 | Yanıt tekrarı yalnızca \"oluşturma, onay ya da gönder\" için; `If-Match` ve kampanya kapsamı yalnızca \"onay ve gönderde\" | `POST /schedule` ve `DELETE /schedule` de `withReplay` kullanıyor (api/schedule.go:40, :85). If-Match hash'e giriyor (campaigns.go:100); kapsamda kampanya kimliği var | \"oluşturma, onay, gönder, planlama ve plan iptali\"; kapsam cümlesine planlamayı ekle | eksik |\n| docs/api.md:72-74 | `limit=20`, `cursor` (varsayılan, üst sınır ve hata yok) | `limit` ≤0 ya da >100 ise 20'ye düşer (campaign/service.go:347-348). Geçersiz imleç 422 `VALIDATION_FAILED` (service.go:359) | \"limit 1–100, varsayılan 20; bozuk cursor 422 VALIDATION_FAILED\" | eksik |\n| docs/api.md:85-103 | Kampanya ayrıntısı örneği | `Detail` ayrıca `content_languages`, `ab_test`, `schedule` (repo.go:46-53), `content`, `content_env`, `readiness`, `approval` (service.go:57-62) taşıyor. Örnekte yoklar; `content_languages` ve `ab_test`'in ayrıntıda döndüğü hiçbir yerde yazmıyor | Örneğe `\"content_languages\": [\"tr\"], \"ab_test\": false, \"schedule\": null, \"content\": null, \"content_env\": null, \"readiness\": {...}, \"approval\": null` ekle | eksik |\n| docs/api.md:204 | \"Türkçe dışındaki setin alanları setin adıyla öneklidir (`en__sms_text`)\" | Önek `tr` dışındaki her sette var; A/B'de Türkçe B seti de `tr_b__sms_text` olur (content/sets.go:70-75, campaign/content.go:204-211) | \"`tr` dışındaki setlerin alanları (`en__…`, `tr_b__…`, `en_b__…`)\" | eksik |\n| docs/api.md:233 | `variants`'ta \"yalnızca `content_languages`'ındaki diller kabul edilir\" | Kabul edilen anahtarlar `content.SetKeys(languages, ab)`: `ab_test` açıksa `tr_b` ve `en_b` de (campaign/content.go:267-272, sets.go:41-54) | \"`content_languages` ve `ab_test`'e göre setler: `en`, `tr_b`, `en_b`\" | eksik |\n| docs/api.md:237 | `worst_cases.en`; `variant` \"set varsa `en`\" | `worst_cases` kullanılan her `tr` dışı seti taşır (`tr_b`, `en_b` dahil; content.go:366-374). A/B'de alıcının `variant`'ı `tr_b` ya da `en_b` olabilir (content.go:397-411) | A/B setlerini ekle | eksik |\n| docs/api.md:237 | Hatalar: yalnızca 409 `CONTENT_REQUIRED` ve 404 | Kitle yoksa 409 `SEGMENT_REQUIRED` (content.go:341-342). Geçersiz `user_id` 422 `VALIDATION_FAILED` (api/content.go:243-245) | İki hatayı ekle | eksik |\n| docs/api.md:240-244 | Önizleme örneğinde `worst_case` | `Rendered.variant` alanı her zaman var (omitempty yok; content.go:313); `recipient`'ta `user_id` de geliyor | Örneğe `\"variant\": \"tr\"` ekle | eksik |\n| docs/api.md:293 | Onay engelleri: `GENERATION_IN_PROGRESS`, `SEGMENT_REQUIRED`, `CONTENT_REQUIRED`, `AUDIENCE_EMPTY`; 422 `CONTENT_INVALID` | Onay `CONTENT_SETS_INCOMPLETE` (409) de döner (approve.go:152, :180). Planlanmış kampanyada `CAMPAIGN_SCHEDULED` döner; bu yalnızca :321'de yazıyor | Listeye `CONTENT_SETS_INCOMPLETE` ve `CAMPAIGN_SCHEDULED` ekle | eksik |\n\n### Uyumlu bulunanlar (kısaca)\n\n- **Rotalar:** api.go:111-130'daki 17 rotanın hepsi belgede var.\n- **Hata kodları:** apperr'deki kodlar, HTTP durumları ve FieldCodes, api.md:391-469 ile birebir.\n- **SSE:** başlıklar, `retry: 1000`, 15 sn ping ve olay adları uyuşuyor.\n- **Metrikler:** metrics.go'daki 19 seri, etiketleriyle tabloyla aynı.\n- **Mock senaryoları:** mockllm.go:41-54'teki 37 senaryo eksiksiz.\n- **`/stats`:** alanlar ve failure/skip nedenleri migration 00003 ile uyumlu.\n- **Sabitler:** kira 120 sn, 2 onarım, 2 retry, 5 çağrı, zaman aşımları 30/20/15/90/100 sn, not 500, brief 10–2000, planlama 1 dk–30 gün, idempotency 24 saat.\n- **Ortam değişkenleri:** config.go, compose.yaml ve .env.example'daki varsayılanlar README'nin tablosuyla uyumlu.\n- **Sayılar:** README'deki 291/192/215 ve 2.405/1.607/1.788 testlerle sabit (approve_test.go:523, e2e spec).\n- **Diğer:** 39 senaryo, CI'daki 7 iş, `/kampanyalar/<id>` ve `/abonelik-iptal/<token>` rotaları doğru.\n\n### Kodda olup belgelenmeyenler\n\n- **`X-Content-Type-Options: nosniff`:** tekrar edilebilen yanıtlarda gönderiliyor (campaigns.go:127). `/events` ve içerik akışı da `Cache-Control: no-cache` gönderiyor (campaigns.go:414, content.go:139).\n- **`GET /healthz` ve `GET /readyz`:** api'nin bu uçları api.md'de yok (yalnızca README'de).\n- **Ayrıntıdaki alanlar:** `content_languages` ve `ab_test` (yukarıda).\n- **Önizleme:** `recipient.user_id` alanı.\n- **`segment_limits` (`/api/meta`):** yanıtta dönüyor ve api.md'de yazıyor, ama `web/src/api/types.ts`'teki `Meta` tipinde yok. Bu bir belge hatası değil, tip eksikliği.\n\n### Doğrulanamayanlar (çalıştırmadan)\n\nŞu ölçüm değerlerini kodla doğrulayamadım:\n- \"yaklaşık 82 gönderildi/sn\"\n- \"13–21 ms\" ve \"20 ms civarında\"\n- CI chaos'taki 91/sn ve 89,4/sn\n- scale-check'teki 0,96 sn ve 0,36 sn\n- \"210 web testi\"\n- kapsam yüzdeleri\n\n\"30 Go paketi\" ise test dosyası olan paket sayısıyla (30) uyuşuyor."
}
```

#### Araç sonucu

```
{"success":true,"message":"Report delivered to your caller."}
```
