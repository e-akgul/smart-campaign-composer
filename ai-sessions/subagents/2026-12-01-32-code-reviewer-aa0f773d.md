# Ajan 32: code-reviewer — Review M3 changes

Başlangıç 2026-12-01 04:48:25 · model claude-opus-5-5 · ana oturumdaki çağrı `toolu_01U1Pa2gPZerXKhbZY4oQF88`

## Görev · 2026-12-01 04:48:25

Phase 5, milestone M3 (LLM failures and security) of the Smart Campaign Composer repo at ~/Desktop/case_study_claude. Review only these uncommitted changes (the previous commit is dcebf14); read the surrounding code as needed. Do not read any file named `.env` (`.env.example` is fine).

Changed or new files: .env.example, .github/workflows/ci.yml (new "images" job), CLAUDE.md, DECISIONS.md (D6, D11, D18, D20, D25 revisions), Makefile (smoke-live, image-scan targets), README.md (limitations: real model never tried, smoke-live), backend/cmd/scc/main.go (LLM_RATE_PER_MINUTE), backend/internal/api/api.go, backend/internal/api/campaigns.go (GET /api/campaigns/{id}/llm-calls), backend/internal/apperr/apperr.go (RATE_LIMITED 429), backend/internal/config/config.go (LLM_REFUSAL_FALLBACK default now off; LLM_RATE_PER_MINUTE), backend/internal/config/config_test.go, backend/internal/mockllm/mockllm.go (bad_request/billing/forbidden/model_not_found scenarios), backend/internal/policy/ci_test.go, backend/internal/seed/generate.go (comment), backend/internal/testkit/stack.go, backend/internal/worker/metrics_test.go (TestAttemptStartIsTheMomentTheRequestLeft now bounds arrival within [start, start+latency]), compose.yaml, docs/api.md, scripts/api-smoke.sh (prints the whole-seed send-check table), scripts/smoke.sh (no process runs as root), web/nginx/nginx.conf (X-Real-IP), web/src/api/types.ts, web/src/i18n/errors.ts, web/src/i18n/tr.ts, web/src/stores/campaign.ts, web/src/views/CampaignView.vue; new: backend/internal/api/llm_calls_test.go, backend/internal/api/llm_errors_test.go (R26f matrix over HTTP), backend/internal/api/ratelimit.go + ratelimit_test.go (per-client GCRA limit on POST /segment and POST /content, key from X-Real-IP), backend/internal/campaign/llmcalls.go, scripts/image-scan.sh + scripts/image-scan/postgres.ignore (Trivy pinned by digest, image saved to tar and mounted read-only), scripts/smoke-live.sh (make smoke-live: real Claude run of the sample brief's two LLM steps when a key is configured; exit 2 without; SMOKE_LIVE_DRY_RUN=1 for the mock), web/src/__tests__/errors.spec.ts, web/src/__tests__/llm-calls.spec.ts, web/src/components/LLMCallsPanel.vue (AI log panel, raw output shown as text).

Apply your seven-point checklist. Also look for: trust in the X-Real-IP header (who can set it; can a client spoof it through nginx?), memory growth of the limiter map, whether a rate-limited request consumes anything else (lease, idempotency record), anything in smoke-live.sh or image-scan.sh that could print a secret or run with more privilege than needed, shell portability (POSIX sh), the raw-output display (escaping, size), and weakened tests. Report findings by severity with file:line; do not edit files.

## Görev · 2026-12-01 04:48:25

<system-reminder>
Your final report is delivered through SubagentHandback: when your work is complete, call SubagentHandback({message: <your full report>}). The call ends your run, so make it your last step. Only a SubagentHandback call reaches your caller as your result; plain text you write at the end is not delivered.
</system-reminder>

#### Yüklenen talimat: CLAUDE.md

````
# CLAUDE.md — Smart Campaign Composer

Pazarlamacının doğal dille yazdığı kampanya isteğini Claude ile hedef kitleye ve SMS/e-posta içeriğine çeviren, onaya sunan ve gönderimi canlı izleten sistem (Insider One case çalışması). Kaynaklar: [docs/case-brief.md](docs/case-brief.md) (case metni), [docs/requirements.md](docs/requirements.md) (R1–R61, Y1–Y25), [DECISIONS.md](DECISIONS.md) (D0–D24), [docs/architecture.md](docs/architecture.md).

## Çalışma kuralları

- İş fazlara bölünür; her fazın hedefini kullanıcı yazar. Fazın dışına çıkma.
- Bir faz ancak kullanıcı `/phase-close` çalıştırınca biter. Fazı kendiliğinden bitmiş ilan etme: "Faz N tamamlandı" deme, faz tag'i atma, faz kaydını kapatma. Kalanları ve durumu söyle; kapanışı kullanıcıya bırak.
- Kararları kullanıcı verir. Açık noktalarda bir öneri ve bir alternatif sun; yalnızca case metni ile kullanıcının beklentileri çeliştiğinde soru sor.
- Commit ve push yalnızca kullanıcı isteyince. Commit mesajı İngilizce ve yalnızca ASCII (R41); `commit-gate` hook'u bunu denetler.
- Gizli bilgi yazma: gerçek `.env` okunmaz (izin kuralı), log ve dışa aktarımlarda key, şifre, e-posta, telefon ve yerel yol bulunmaz (R50).
- Bir şeyin çalıştığını varsayma; komutla ya da testle göster.

## Bitti tanımı

Bir değişiklik ancak ikisi birden sağlanınca bitti sayılır:

1. **`/verify` yeşil:** lint, test, yığının sağlığı ve API smoke testi geçer. Testi henüz yazılmamış bir adım "yok" görünebilir. Claude aynı betiği `make verify` ile çalıştırır; `/verify` skill'ini kullanıcı başlatır.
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
  internal/worker        worker: genişletme (200 ms), dağıtım döngüleri, finalizer (1 sn), idempotency temizliği (60 sn), HTTP yüzeyi
  internal/apperr        hata kodu kayıt defteri ve HTTP durumları (Y24)
  internal/jsonx         ham bayt kontrolleri, JSON Schema doğrulaması, Claude'a giden şemanın ayıklanması, akan JSON'dan metin alanları (FieldStream)
  internal/segment       segment.v1: alan kayıt defteri, doğrulayıcı, derleyici (parametreli SQL), sayım
  internal/content       içerik: şablon ve değişkenler, tek geçişli render, en kötü durum ve sınırlar, R12 doğruluk uyarıları, abonelik bağlantısı, gönderilecek mesajın render'ı (Message)
  internal/campaign      kampanya durum makinesi, CAS'lı depo, servis; kitle ve içerik üretimi, önizleme, hazır olma, onay, gönder, genişletme (Expand), finalizer
  internal/dispatch      gönderim hattı: kitleyi dondurma (Freeze) ve kuyruğa alma (Enqueue), mesaj durum makinesi, kiralama, hazırlık, GCRA slotları, D4 sınıflandırma ve backoff, token'lı sonuç ve deneme yazımı, belirsiz sonuç sorgusu
  internal/provider      worker'ın sağlayıcı istemcisi (yalnızca mock-provider adresi; yanıt sınırı, kendiliğinden yeniden gönderim kapalı)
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
  internal/testkit       yalnızca testler: örnek ve demo brief'leri, referans SQL'i, süreç içi yığın (StartStack; worker ve mock-provider'la StartFullStack), send-check sorgusu (send_check.sql), ortak yardımcılar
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
scripts/                 smoke.sh, api-smoke.sh, send-check.sh, verify.sh, clean-clone-check.sh, secrets-scan.sh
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
| `make send-check CAMPAIGN=<id>` | Biten gönderimi sağlayıcının kayıtlarıyla karşılaştırır: dashboard'daki gönderildi = sağlayıcının kabulü, çift yok, sağlayıcının kendi 429'u yok |
| `make verify` | Faz sonu doğrulaması (`/verify`): lint, test, yığın sağlığı, API smoke; ilk hatada durur |
| `make docs-check` / `make scrub-check` | Dokümandaki make hedefleri / ai-sessions taraması |
| `make hooks` | Klona git pre-commit hook'unu kurar (gitleaks, Docker'da) |
| `make secrets-scan` | gitleaks: git geçmişi ve commit'lenebilecek bütün dosyalar, `ai-sessions/` dahil |
| `make go-tidy` / `make web-lock` | `go.sum` / `package-lock.json`'ı container içinde üretir |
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
| `phase-close` | Skill; `/phase-close <faz>` ile kullanıcı çağırır | Kanıt toplar (`make verify` dahil), denetim çalıştırır, §8 kaydı ve Durum taslağı; commit, temiz klon kontrolü, tag ve push onayla | Kayıt ve tag oluşur; temiz klon kontrolü tag'lenen commit'te geçer | 2026-11-29: ilk koşu Faz 3 kapanışı; kanıtlar ve durumlar requirements.md §8'de |
| `verify` | Skill; `/verify` ile kullanıcı çağırır; Claude Code'un yerleşik `/verify`'ının yerine geçer | Faz sonu doğrulaması: `make lint`, `make test`, yığın (`make up`, her servisin health durumu, `make smoke`), örnek brief'le API smoke (`scripts/api-smoke.sh`; yoksa "yok"). İlk hatada durur, hatayı gösterir; sonucu kısa tabloyla raporlar | `TestVerifyScript` (sahte make ve docker ile 6 senaryo), `TestSkillFrontmatter`, `TestVerifySkill` | 2026-11-30: Faz 4 kapanışında `make verify` 4/4: lint 50 sn, test 80 sn, yığın 4 sn, api-smoke 145 sn (örnek brief, demo brief ve bütün seed, üçünde send-check) |
| `requirements-auditor` | Subagent; yalnızca Read, Grep, Glob | Fazın R satırlarını sohbet bağlamı olmadan kanıtla denetler | Çıktı tablosu; kaydında komut yok | 2026-11-29: iki koşu. İskelet sonrası 37 alt kriter (bulgular D17 revizyonunda); Faz 3 kapanışında 13 gereksinim (bulgular D16 revizyonunda ve §8 kaydında) |
| `code-reviewer` | Subagent; yalnızca Read, Grep, Glob; Faz 4'ten itibaren `phase-close` içinde çağrılır | Fazın değişen kodunu yedi maddelik listeyle inceler: rune ile sayım (R8, Y4), parametreli segment SQL'i (R36c, D5), LLM çıktısının doğrulanması ve escape'i (R30), idempotency ve sürüm kontrolleri (R33, D13), Retry-After (R17, Y11), loglarda kişisel veri (R36e), zayıflatılmış testler (R43e). Bulguları önem sırasıyla dosya:satır vererek raporlar; düzeltme yapmaz | `TestAgentFrontmatter` (alanlar ve salt okunur araçlar), `TestCodeReviewerChecklist` | 2026-11-30: Faz 4'te her kilometre taşının commit'inden önce koştu (M2, M3, M4). M4'te 62 dosyada 14 bulgu; asenkron genişletmede ayrı bir koşuda 8 bulgu. Bulgular doğrulanıp kullanıcıya sunuldu, seçilenlerin hepsi önce kırmızı testle düzeltildi |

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
- [Dev environment quirks](dev-env-quirks.md) — Docker DNS needs --dns 8.8.8.8 for go mod tidy; bash-guard blocks dot-glob/env-name/API-key-variable text; hidden browser pane needs resize_window; CI runner ~3x slower than the Mac
- [Milestone workflow](milestone-workflow.md) — tests red first, code-reviewer before commit, user picks fixes, push faz-4, report CI
```

## Ajan · 2026-12-01 04:48:27

Önce gereksinim ve karar belgelerinin ilgili bölümlerini, ardından değişen dosyaları okuyacağım.

### Araç çağrısı: Grep

```
{
 "pattern": "R26|R30|R33|R17|R36e|R38c|R43e|R44|R8|Y4|Y11|R36c",
 "path": "~/Desktop/case_study_claude/docs/requirements.md",
 "output_mode": "content",
 "head_limit": 120
}
```

#### Araç sonucu

```
42:[Omitted long matching line]
43:[Omitted long matching line]
45:[Omitted long matching line]
46:| R11 | F | Pazarlamacı önizler ve gerekirse düzenler | (a) SMS, konu ve gövde düzenlenebilir; (b) her kayıtta R8–R10 doğrulayıcıları sunucuda çalışır, geçersizse 422 + alan bazlı Türkçe hata; UI atlanıp doğrudan API'ye gönderilen 161 karakterlik SMS de 422 alır; (c) her düzenleme yeni içerik sürümü oluşturur; LLM'in ürettiği ilk sürüm saklanır | C §Akış-3; (c) T | | MVP | tamam |
57:[Omitted long matching line]
76:[Omitted long matching line]
80:[Omitted long matching line]
88:[Omitted long matching line]
89:| R34 | NF | Açık durum makinesi | (a) Kampanya ve mesaj durumları ile izinli geçişler tek yerde tanımlı ve dokümante; (b) geçersiz geçiş → 409, durum değişmez; (c) tablo tabanlı test her (durum, eylem) çiftini doğrular | T (R13, R14, R33) | | MVP | tamam |
90:[Omitted long matching line]
93:| R38 | NF | Yapılandırılmış loglar | (a) JSON log, İngilizce; (b) her satırda `request_id`, ilgili satırlarda `campaign_id` / `message_id`; (c) PII maskeli (R36e); (d) log seviyesi env ile | T (C §Takip; B §Kısıtlar: log İngilizce) | | MVP | kısmi |
105:| R44 | NF | Temel akış uçtan uca çalışır ve otomatik test edilir | ◆ Otomatik test: gerçek DB + kuyruk + mock LLM + mock provider ile brief → segment → içerik → onay → gönderim → `completed`; mesaj sayısı = erişilebilir kitle; yinelenen 0; izinsizlere 0; provider kaydındaki her SMS ≤ 160, her konu ≤ 80 karakter. Tarayıcı tabanlı E2E: R57 | C §Giriş ("uçtan uca bir sistem"); ◆ otomatik test: B §Güvenilirlik, §Test | ◐ | MVP | tamam |
106:| R45 | NF | Olumsuz senaryo testleri | En az: geçersiz LLM çıktısı sınıfları (R24), segment enjeksiyonu (R3), limit aşımı (R8, R9), bilinmeyen değişken (R10), izinsiz alıcı (R6), sağlayıcı 5xx/429/zaman aşımı (R17), çökme (R35), eşzamanlı istek (R33), geçersiz durum geçişi (R34); ayrıca architecture.md §10'daki kayıp ve çift gönderim senaryolarının (S1–S39) her biri en az bir testle karşılanır; test adları senaryoyu anlatır | B §Test ("olumlu ve olumsuz senaryolar birlikte") | ◆ | MVP | açık |
135:- **◆ Tamamen B'den gelenler:** R12 (AI içerik doğruluğu), R26 (LLM API hatalarına dayanıklılık), R30 (AI çıktısının güvenli işlenmesi), R31 (kanonik değerler), R33 (eşzamanlılık ve tekrar eden istekler), R35 (çökme/yeniden başlatma), R36 (güvenlik; C yalnızca key'in `.env`'de tutulmasını söylüyor), R37 (ölçeklenebilirlik), R41 (dil kuralları), R45 (olumsuz senaryo testleri), R48 (AI araç yönergeleri), R49 (dokümandaki komutların çalışması); bonus adayları R56–R58, R60.
136:[Omitted long matching line]
137:- Örnek verdiğiniz başlıkların karşılıkları: tekrar eden istekler → R33, R16d, R39b; eşzamanlılık → R33; olumsuz senaryo testleri → R45; ek müdahalesiz kurulum → R42; dokümandaki komutların çalışması → R49.
158:[Omitted long matching line]
163:| Y9 | Belirsiz sonuç (zaman aşımı) ve retry | Her mesaja sabit idempotency anahtarı; mock provider bu anahtara göre tekilleştirir → zaman aşımından sonra güvenli retry. Idempotency desteklemeyen sağlayıcı için davranış DECISIONS.md'de | At-most-once: zaman aşımında retry yok; mesaj `unknown` olur, mutabakatla netleşir | R16, R17, R18 | Kabul (öneri) |
165:| Y11 | 429 davranışı | 429 alan mesaj `Retry-After` sonrasına ertelenir (mesaj bazlı); kanal hızı 100/sn'de kalır; uyarlamalı yavaşlama Bonus | 429'da tüm kanalı `Retry-After` süresince durdurmak (rastgele 429'larda verimi çökertebilir) | R15, R17 | Kabul (öneri) |
167:| Y13 | Üretim sürerken istemci ayrılırsa | Üretim isteğe bağlıdır: istemci koparsa çağrı iptal edilir, kampanya önceki tutarlı durumunda kalır, kullanıcı yeniden üretir | Üretim arka plan işi olarak sürer, sonuç kaydedilir, UI dönünce gösterilir | R7, R26 | Kabul (öneri) |
168:| Y14 | E-posta gövdesinin biçimi | Düz metin (paragraflar) + isteğe bağlı CTA metni; UI'da metin olarak gösterilir → XSS yüzeyi yok | Sınırlı HTML: sunucuda sanitize edilir, sandbox iframe'de önizlenir | R9, R30 | Kabul (öneri) |
179:| Y25 | Ticari SMS ret metni (İYS, "RET yazıp gönderin") 160'a dahil mi | Yasal süreç kapsam dışı; ama yapılandırılabilir sabit SMS altbilgisi (varsayılan boş) desteklenir ve 160 sayımına dahil edilir. Review'da beklenen bir soru | Hiç ele alınmaz, yalnızca README'de not | R8, R46 | Kabul (öneri) |
189:| Backend güvenilirliği | %20 | R6, R14–R18, R33, R35, R36 | Değerlendiricinin ilk kurcalayacağı yer: çift tıklama, sağlayıcı hataları, çökme |
190:| Frontend | %20 | R1, R4, R5, R7, R8d, R11, R13, R20, R39 | Stream deneyimi, sayaçlar, canlı dashboard, hata durumları |
200:  6. Diğerleri: R57, R58, R60, R37b–c, R32d, R36g, R8e.
209:2. **Gönderim garantileri: tekillik + retry + hız sınırı + çökme (R14–R17, R33, R35).**
224:[Omitted long matching line]
230:[Omitted long matching line]
232:- **Bilinçli farklı kalanlar:** A12 (eşlenemeyen kriterde hata yerine uyarı + açık kabul; R2c, R13g), A33 (429'da kanalı yavaşlatmak yerine mesaj bazlı erteleme; Y11), A55 (arayüz üzerinden uçtan uca test MVP değil, R57 bonus; Y22), ajanın 5. yorum noktası (kitleyi onayda dondurmak; bizde gönderim başında, Y5) ve 6. yorum noktası (sepet terki okuması; düz DSL, Y3).
310:- **Kapanış denetiminin bulgularıyla:** loglarda telefon ve e-posta maskeleme (R36e), web build bağlamında env dosyası dışlama, `make lint`'te vue-tsc (R40b), scrub'da Türkçe şifre sözcükleri.
330:| `make test`, üç ardışık koşu | 13, 12, 12 sn; üçü de exit 0, her birinde 14 Go paketi ve 3 web testi (R43e, R43f) |
378:- **M2, LLM ile kitle:** `segment.v1` prompt'u; retry ve onarım döngüsü (adım başına ≤ 5 çağrı) ve `llm_calls`; üretim kirası; mock-llm (gerçek API'nin istek denetimleri, Türkçe kitle beyni, `[mock:…]` senaryoları, SQL enjeksiyonu senaryosu); arayüzde kitle bölümü; R44 testi doğdu.
410:| `make test`, üç ardışık koşu | 85, 83, 88 sn; üçü de exit 0, her birinde 30 Go paketi ve 109 web testi (R43e, R43f) |
434:| **R8** | kısmi | (a) TestLimitsInTheWorstCase, TestPutContentChecks; (b) ortak vektörler; (c) TestContentScenariosForLimitsAndVariables; (e) content-stream.spec; (f) TestTheApprovedFooterGoesOut. (d)'nin düzenleyicide "aşımda kaydet pasif" kısmı testsiz. |
439:| **R17** | kısmi | (a)–(e) testli (TestClassifyFollowsD4, TestBackoffIsDeterministicAndBounded, TestRetryAfterIsHonored, TestRejectionIsNotRetried, TestPermanentFailureStopsAtSix). (f)'nin bağlantı hatası kısmı ve (g) Faz 5. |
445:| **R26** | kısmi | (a)–(e): TestSlowAnswerTimesOut, TestStreamTimers, TestRateLimitHonoursRetryAfter, TestSDKRetriesAreOff, TestRefusalIsNotRetried, TestAuthAndRejectedRequestsAreNotRetried, TestContentClientDisconnect. (f) Faz 5. |
449:| **R30**, **R31** | tamam | TestSQLInjectionInAGeneratedRuleIsRefused, "as text" bileşen testleri, TestBriefCannotBypassConsent, TestNoPersonalDataReachesTheLLM; TestCanonicalization, TestStdlibCaseRulesAreNotTurkish. |
451:| **R33** | tamam | TestCreateIsIdempotent, TestApproveReplayNeedsTheSameVersion, TestParallelSendsMakeOneRun, TestConcurrentEditsOneWins, TestConcurrentGenerationIsRefused; `-race` ile üç koşu. |
457:| **R43** | tamam | (a) backend, frontend ve API düzeyi uçtan uca test (R44) tek komutta; (b), (c), (d) Faz 3'teki kanıtlar; (e) üç ardışık koşu; (f) 83–88 sn. |
458:| **R44** | tamam | TestSampleBriefEndToEnd: varsayılan hata enjeksiyonu altında `completed`, mesaj = kitle, çift 0, izinsize 0, SMS ≤ 160, konu ≤ 80, bayt bayt yeniden render, send-check. |
465:  - Gereksinimler: R14c, R15a–c, R16c (çökme), R17f (worker düzeyinde bağlantı hatası), R17g (head-of-line testi), R20d (yığın testi), R22 (`/metrics`), R26f, R28d, R32a (gecikme ve token testi), R35, R37, R38b (log alanları testi), R40c, R45.
466:  - Arayüz testleri: R1b (hata alanın altında), R3c, R4a ve R4f, R8d, R39b.
485:| Uçtan uca: hedef kitle + SMS/e-posta, onay, gönderim, canlı durum | R1, R2, R7, R13, R14, R20, R44 |
486:| Kitleyi tanımlama, kanal metni, karakter limitleri | R2, R7, R8, R9 |
497:| İçerik: 160 / 80 | R8, R9 |
500:| Gönderim: iki kez yok, retry | R16, R17 |
504:| AI: "çıktısını güvenilir hale getir" | R24–R26, R30, R31 |
523:| AI çıktılarının doğruluğu ve güvenli işlenmesi | R12, R24, R25, R30, R31 |
525:| Eşzamanlı işlemler ve tekrar eden istekler | R16d, R33, R39b |
526:| Hata durumları, retry, dayanıklılık | R17, R26, R35 |
528:| Temel akışın uçtan uca çalışması | R44 |
533:| FE–BE bütünlüğü | R39, R44 (R57) |
```

### Araç çağrısı: Glob

```
{
 "pattern": "backend/internal/api/*.go",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
backend/internal/api/segment_test.go
backend/internal/api/content.go
backend/internal/api/api_test.go
backend/internal/api/content_test.go
backend/internal/api/gate.go
backend/internal/api/metrics_test.go
backend/internal/api/logs_test.go
backend/internal/api/outage_test.go
backend/internal/api/respond.go
backend/internal/api/approve_test.go
backend/internal/api/scenarios_test.go
backend/internal/api/llm_errors_test.go
backend/internal/api/ratelimit.go
backend/internal/api/ratelimit_test.go
backend/internal/api/llm_calls_test.go
backend/internal/api/api.go
backend/internal/api/campaigns.go
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/docs/requirements.md",
 "offset": 40,
 "limit": 70
}
```

#### Araç sonucu

```
40	| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
41	|---|---|---|---|---|---|---|---|
42	| R7 | F | SMS ve e-posta içeriği Claude ile üretilir ve ekrana stream edilir | (a) Brief ve segment özetinden SMS metni, e-posta konusu ve gövdesi üretilir; (b) içerik parça parça akar: mock ile ilk parça ≤ 1 sn ve ≥ 5 ara güncelleme (bileşen testi); ilk parça gelene kadar UI "hazırlanıyor" durumunu gösterir, askıda görünmez; gerçek modelde zaman aşımları R26a'ya göre; (c) akış bitince tam çıktı doğrulanır (R24, Y12); akan metin yalnızca önizlemedir, kaydedilen ve onaylanabilen yalnızca doğrulanmış sonuçtur; doğrulama başarısızsa akan taslak görünür biçimde hata durumuyla değiştirilir; (d) akış ortasında hata ya da kopma → yarım içerik kaydedilmez, UI hata ve "Tekrar dene" gösterir, kampanya önceki tutarlı durumunda kalır (Y13); (e) stream, tarayıcının kullandığı adres üzerinden (compose'taki ters proxy dahil) tamponlanmadan akar: `curl -N` ile olaylar tek tek gelir; (f) ◆ brief'teki ton talimatı (örnek brief'te "Samimi ama kısa olsun") içerik prompt'una açık bir talimat olarak taşınır; test: mock LLM'e giden istekte ton ifadesi yer alır; ton otomatik ölçülmez, onay ekranında brief içerikle birlikte görünür ve son kontrol insan onayındadır (R13) | C §Akış-2, §AI; (f) C §Kullanıcı akışı (örnek brief), ◆ B §Faz 1 kapanış notları | ◐ | MVP | tamam |
43	| R8 | F | SMS en fazla **160** karakter | (a) Render edilmiş SMS ≤ 160 karakter (kişiselleştirme dahil, Y4); aşan içerik kaydedilemez ve onaylanamaz (422 `SMS_TOO_LONG`); (b) sayım birimi Y4'e göre; frontend sayacı ile backend doğrulayıcı ortak test vektörlerinde (Türkçe karakter, emoji, GSM genişletilmiş karakterler) aynı sonucu verir; ör. 160 × "ş" geçer, 161 × "ş" kalır (Go `len()` bayt, JS `.length` UTF-16 birimi saydığı için ikisi de doğrudan kullanılmaz); (c) LLM limiti aşarsa onarım döngüsü çalışır (R25); (d) UI kalan karakteri gösterir, aşımda uyarır ve onayı pasif yapar; (e) GSM-7/UCS-2 kodlaması ve SMS parça sayısı bilgi olarak gösterilir; (f) yapılandırılabilir sabit SMS altbilgisi (ör. ret metni; varsayılan boş) 160 sayımına dahildir (Y25) | C §İçerik; (b, e, f) T | | MVP (e: Bonus) | kısmi |
44	| R9 | F | E-posta konusu en fazla **80** karakter; gövde sınırlı | (a) Konu 1–80 karakter (aynı sayım kuralı, render sonrası); (b) gövde boş olamaz ve ≤ 5.000 karakter; (c) gövde biçimi Y14'e göre; (d) ihlalde 422 + alan bazlı hata; (e) ◆ abonelikten çıkma satırını LLM üretmez: sistem, render sırasında gövdenin sonuna sabit Türkçe şablonla ekler (bağlantı biçimi D15); satır düzenlenebilir gövdeye ve 5.000 karakter sınırına dahil değildir, önizlemede salt-okunur görünür; test: render edilen her e-postada satır tam bir kez ve en sonda yer alır; LLM çıktısı benzer bir ifade içerirse uyarı | C §İçerik; (b, c) T; (e) B §Faz 1 kapanış notları | ◐ | MVP | tamam |
45	| R10 | F | `{{first_name}}` gibi kişiselleştirme değişkenleri desteklenir | (a) Beyaz listedeki değişkenler desteklenir (Y15); (b) liste dışı (`{{phone}}`) ya da bozuk sözdizimli (`{{first_name}`) değişken doğrulamada hata verir; (c) render tek geçişlidir: alıcı verisindeki `{{…}}` yeniden yorumlanmaz; (d) boş değerde tanımlı geri dönüş metni kullanılır; (e) render sonrası kanal limitleri korunur (Y4): 40 karakterlik bir `first_name` ile bile SMS 160'ı, konu 80'i aşmaz; (f) önizleme, seçilen bir seed alıcısıyla render edilmiş hali gösterir; (g) gönderilen hiçbir mesajda `{{`, `<no value>` (Go şablon varsayılanı) ya da `null` geçmez | C §İçerik; (b–f) T | | MVP | tamam |
46	| R11 | F | Pazarlamacı önizler ve gerekirse düzenler | (a) SMS, konu ve gövde düzenlenebilir; (b) her kayıtta R8–R10 doğrulayıcıları sunucuda çalışır, geçersizse 422 + alan bazlı Türkçe hata; UI atlanıp doğrudan API'ye gönderilen 161 karakterlik SMS de 422 alır; (c) her düzenleme yeni içerik sürümü oluşturur; LLM'in ürettiği ilk sürüm saklanır | C §Akış-3; (c) T | | MVP | tamam |
47	| R12 | F | AI içeriğinin doğruluk kontrolleri | (a) Brief'te geçmeyen yüzde ya da tutar içerikte geçerse uyarı (ör. brief %30, içerik %50); mock fikstürüyle test; (b) brief'te olmayan kupon kodu, URL, tarih ya da son gün ifadesi uydurulmaz (ör. "31 Aralık'a kadar", "31.12", "son 3 gün", "bu hafta sonuna kadar"); tespit edilirse uyarı, brief'te aynı ifade geçiyorsa uyarı yok; her biçim için fikstür testi (Y16); (c) uyarılar onayı engellemez ama onaydan önce açıkça kabul edilmeleri gerekir ("Uyarıları gördüm"); kabul, onay kaydında saklanır (son karar insanda); (d) brief'teki teklif (ör. %30 indirim) içerikte geçmiyorsa uyarı (mock fikstürüyle test) | B §Güvenilirlik ("AI çıktılarının doğruluğu"); (b) tarih/son gün: B §Faz 1 kapanış notları; (d) T (§7) | ◆ | MVP | tamam |
48	| R13 | F | İnsan onayı olmadan gönderim yok; onay sürümü kilitler | (a) Yalnızca geçerli segment ve geçerli içerikle `approved` durumuna geçilir; (b) onay, kural ve içerik sürümünü kilitler (içerik özeti/hash saklanır); onaydan sonra düzenleme onayı düşürür (yeniden onay gerekir), gönderim başladıktan sonra düzenleme 409; (c) onaysız kampanyada gönderim isteği 409; (d) gönderilen her mesaj onaylanan sürümden render edilir (test: hash eşitliği); (e) onay kaydı: zaman ve onaylayan (Y1); (f) onay ve gönderim iki ayrı eylemdir: "Onayla" kilitler, "Gönder" kuyruğa alır (Y17); (g) yumuşak uyarılar (R2c, R3e, R12) gerekçeli kabulle geçilebilir ve kaydedilir; sert kurallar (160/80, izin, şema, boş kural) hiçbir koşulda geçilemez | C §İş bağlamı, §Akış-3 | | MVP | tamam |
49	
50	### 1.3 Gönderim
51	
52	| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
53	|---|---|---|---|---|---|---|---|
54	| R14 | F | Gönderim asenkron kuyrukla yapılır | (a) Gönderim isteği 5.000 alıcıda ≤ 500 ms içinde 202 döner; (b) mesajlar kalıcı kuyruktan arka plan worker'larıyla işlenir; (c) ◆ API ya da worker yeniden başlasa da bekleyen mesaj kaybolmaz (R35); (d) gönderim yalnızca yapılandırılmış mock provider adresine yapılır; kodda gerçek bir SMS/e-posta sağlayıcı istemcisi yoktur | C §Gönderim, §Akış-4; (c) B §Güvenilirlik; (d) C §Kullanıcı akışı ("Gerçek kimseye mesaj gitmez"), T (§7) | ◐ | MVP | kısmi |
55	| R15 | F | Kanal başına saniyede en fazla **100** mesaj | (a) Kanal başına sağlayıcı çağrısı (retry'lar dahil) herhangi bir kayan 1 sn pencerede ≤ 100; gönderici zaman damgalarıyla ölçülür, mock provider kaydıyla çapraz kontrol edilir; hata enjeksiyonu kapalıyken mock'un kendi hız sınırından gelen 429 sayısı 0; (b) limit tüm kampanyalar ve worker örnekleri için ortak (Y10): aynı anda 2 kampanya çalışırken de kanal toplamı ≤ 100/sn; (c) hata enjeksiyonu kapalıyken 2.000 mesajlık kanal ortalama ≥ 80 msg/sn ile tamamlanır (limitleyici gereksiz tutucu değil); (d) limit env ile yapılandırılır, testler düşük limitle de koşabilir | C §Gönderim; (b–d) T | | MVP | kısmi |
56	| R16 | F | Aynı kişiye aynı mesaj iki kez gitmez | (a) (kampanya, alıcı, kanal) için DB tekil kısıtı; aynı kampanya ve kanalda aynı normalize adrese tek mesaj (Y8); (b) her mesaj sabit bir idempotency anahtarıyla gönderilir; aynı iş N kez yeniden işlense de sağlayıcı kabul kaydında 1 kez görünür (Y9); (c) hata enjeksiyonlu (5xx, 429, kabul-sonrası zaman aşımı) ve çökme testlerinde sağlayıcıdaki yinelenen mesaj sayısı 0; (d) ◆ aynı kampanyaya 10 paralel "gönder" isteği → tek gönderim çalışması | C §Gönderim; (d) B §Güvenilirlik | ◐ | MVP | kısmi |
57	| R17 | F | Retry stratejisi | (a) Geçici hatalar (5xx, 429, zaman aşımı, bağlantı hatası) üstel geri çekilme + ±%20 jitter ile yeniden denenir (öneri: taban 2 sn, ×2, tavan 60 sn, en fazla 6 deneme → yaklaşık 50–75 sn'lik ufuk); (b) 429'da `Retry-After` dolmadan yeniden denenmez (Y11); ilk denemeden itibaren toplam bekleme 5 dk'yı aşacaksa mesaj `failed(exhausted)` olur (D4); (c) kalıcı hatalar (400/422, ör. geçersiz numara) denenmez → `failed` + neden kodu; (d) deneme sayısı ve son hata mesaj bazında saklanır; (e) azami denemeden sonra `failed` (dead-letter) ve dashboard'da görünür; (f) test: "N kez hata (bağlantı hataları dahil), sonra başarı" → `sent` ve deneme = N+1; "sürekli hata" → 6 denemede `failed`; (g) geri çekilmede bekleyen mesaj diğer mesajları bekletmez (head-of-line blocking yok) | C §Gönderim ("Retry stratejisini sen tasarla"), §Kaynaklar | | MVP | kısmi |
58	| R18 | F | Mock SMS/e-posta provider gerçek bir servisi taklit eder; hata, gecikme ve 429 döndürür | (a) Compose'ta ayrı servis; (b) env ile yapılandırılır: 5xx oranı, gecikme aralığı, 429 oranı (`Retry-After` ile), kabul-sonrası zaman aşımı oranı, kendi hız sınırı; (c) sabit tohumla deterministik mod: testler tekrarlanabilir; (d) idempotency anahtarına göre tekilleştirir; 30 sn içinde tamamlanmayan rezervasyonu düşürür (D3); (e) inceleme endpoint'i: alınan mesajlar, kanal bazında saniyelik histogram, yineleme sayısı; (f) varsayılan compose ayarı "zaman zaman" hata üretir (öneri: %5 5xx, %3 429, %1 kabul-sonrası zaman aşımı, 50–500 ms gecikme) | C §Kaynaklar; (c–f) T | | MVP | tamam |
59	| R19 | F | Birkaç bin kullanıcılık sahte seed | (a) ≥ 5.000 kullanıcı; alanlar: ad, soyad, e-posta, telefon (E.164), şehir, dil, kanal izinleri (SMS/e-posta), zaman damgalı alışveriş geçmişi (sepete ekleme ve satın alma olayları); (b) deterministik (sabit tohum) ve idempotent (ikinci `up` kopya üretmez); (c) zaman damgaları seed anına göre göreli: proje hangi gün çalıştırılırsa çalıştırılsın, kalıcı volume ile seed'den haftalar sonra açıldığında da örnek brief sonuç verir (mekanizma D11: her açılışta zaman damgaları kaydırılır); (d) örnek brief'in erişilebilir kitlesi 100–1.000 kişi; (e) uç durumlar: yalnız SMS izni, yalnız e-posta izni, hiç izin yok, izin değeri boş kayıtlar (R6e), boş ad, uzun ad, Türkçe karakterli adlar, eksik ya da geçersiz telefon, iletişim adresini paylaşan kayıtlar; (f) gerçek kişi verisi yok: e-postalar ayrılmış alan adlarında (`example.com`), telefonlar kurgusal | C §Kaynaklar; (b–f) T | | MVP | kısmi |
60	
61	### 1.4 Takip
62	
63	| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
64	|---|---|---|---|---|---|---|---|
65	| R20 | F | Dashboard gönderim durumunu canlı gösterir | (a) Kampanya ve kanal bazında: toplam, kuyrukta, gönderiliyor, gönderildi, başarısız, atlandı, yeniden denenecek; ilerleme ve anlık hız (msg/sn); (b) sayfa yenilemeden güncellenir, durum değişikliği UI'a ≤ 2 sn içinde yansır; (c) her an gönderildi + başarısız + atlandı + bekleyen = toplam; (d) ◆ bağlantı koparsa (ör. backend yeniden başlatma) UI kendiliğinden yeniden bağlanır ve backend döndükten sonra ≤ 5 sn içinde doğru sayılara döner; (e) bitişte `completed` / `completed_with_failures` ve başarısızlık nedenlerinin kırılımı görünür | C §Akış-5, §Takip; (d) B §Güvenilirlik | ◐ | MVP | kısmi |
66	| R21 | F | Canlı gönderim durumu endpoint'i | (a) Kampanya durum/istatistik JSON endpoint'i; (b) canlı akış endpoint'i (SSE, D7): bağlanan istemci önce güncel anlık görüntüyü, sonra değişiklikleri alır; (c) olmayan kampanya → 404; (d) endpoint'ler örnek istek/yanıtla dokümante (`docs/api.md` ya da OpenAPI) | C §Takip; (b–d) T | | MVP | tamam |
67	| R22 | F | Metrics endpoint'i | (a) `GET /metrics` Prometheus metin formatında 200 (API ve worker için); (b) en az: kanal × durum gönderim sayaçları, sağlayıcı yanıt kodu sayaçları, retry sayacı, kuyruk derinliği, LLM çağrı sayısı / gecikme / doğrulama hatası; (c) test kampanyası sonrası sayaçlar DB sayılarıyla eşleşir (Y20) | C §Takip; (b, c) T | | MVP | açık |
68	| R23 | F | Health check endpoint'leri | (a) Liveness: süreç ayaktaysa 200; (b) readiness: DB (ve kuyruk) erişilemezken ≤ 5 sn içinde 503, erişilince 200; (c) compose healthcheck'leri bu endpoint'leri kullanır; worker ve mock provider dahil her serviste healthcheck var | C §Takip; (a–c) T | | MVP | tamam |
69	
70	### 1.5 LLM entegrasyonu
71	
72	| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
73	|---|---|---|---|---|---|---|---|
74	| R24 | F | Claude çıktısı yapılandırılmış JSON'dur ve backend'de kontrol edilir | (a) Segment ve içerik çıktıları sürümlü JSON şemasıyla doğrulanır: zorunlu alanlar, tipler, enum'lar, bilinmeyen alan yok; (b) şu sınıfların her biri için tanımlı davranış ve mock fikstürlü test: bozuk JSON, kesilmiş çıktı (`stop_reason: max_tokens`), reddetme (`stop_reason: refusal`), markdown çitli JSON, JSON dışı ek metin, boş yanıt, şemaya uyan ama iş kuralını ihlal eden çıktı; (c) doğrulanmamış çıktı asla "geçerli" kaydedilmez; ham çıktı denetim için saklanır (R32) | C §AI ("Doğrulama") | | MVP | tamam |
75	| R25 | F | Geçersiz çıktıda kontrollü onarım | (a) Doğrulama hatasında hatalar modele geri beslenerek en fazla 2 yeniden deneme; (b) mock "önce geçersiz, sonra geçerli" → başarı, deneme sayısı kayıtlı; (c) "hep geçersiz" → 3. denemeden sonra `LLM_OUTPUT_INVALID`; kampanya tutarlı durumda, UI'da Türkçe hata, "Tekrar dene" ve içeriği elle yazma yolu | C §AI ("çıktısını güvenilir hale getirmeni bekliyoruz"); mekanizma T | | MVP | tamam |
76	| R26 | NF | LLM API hatalarına dayanıklılık | (a) Zaman aşımları tanımlı (öneri: segment 30 sn; içerik ilk parça 20 sn, parçalar arası boşta kalma 15 sn, toplam 90 sn); (b) 429 / 529 (overloaded) / 5xx / bağlantı hatasında sınırlı yeniden deneme (≤ 2, üstel + jitter, `retry-after`'a uyar); SDK'nın kendi yeniden denemeleriyle çarpılmaz, toplam deneme üst sınırı tanımlı; (c) `refusal` yeniden denenmez; `max_tokens` geçersiz çıktı sayılır, kısmi çıktı kullanılmaz; (d) 400/401/402/403 denenmez → Türkçe hata; mock'a sessizce geçilmez; (e) istemci bağlantıyı keserse üst akış çağrısı iptal edilir; (f) her hata sınıfı mock ile test edilir; kullanıcıya teknik ayrıntı sızdırmayan Türkçe mesaj gösterilir | B §Güvenilirlik ("hata durumları, retry mekanizmaları") | ◆ | MVP | kısmi |
77	| R27 | F | Testler gerçek API key olmadan mock LLM ile çalışır | (a) `ANTHROPIC_API_KEY` tanımsızken `make test` geçer; (b) testler Anthropic API'ye ağ çağrısı yapmaz (dış ağ çağrısı testi başarısız kılar); (c) mock senaryoları: geçerli, bozuk JSON, şema ihlali, limit aşımı, bilinmeyen değişken, enjeksiyon denemesi, yavaş stream, stream ortasında hata, 429/529, `refusal`, `max_tokens` | C §AI ("Test edilebilirlik"); B §Test | | MVP | tamam |
78	| R28 | NF | Gerçek Claude yapılandırması ve canlı doğrulanamayan yolun güvenceye alınması | (a) Key `.env` → `ANTHROPIC_API_KEY`; `.env.example` repoda, `.env` git dışında; (b) sağlayıcı seçimi Y21'e göre; (c) model kimliği env ile yapılandırılır (varsayılan `claude-opus-5-5`, env ile değiştirilebilir; D6); (d) key loglara, hata yanıtlarına ve frontend'e asla çıkmaz (log redaksiyon testi; frontend derleme çıktısında key deseni taraması 0 eşleşme); (e) gerçek istemci, Messages API'nin dokümante istek biçimini ve SSE olay dizisini (message_start → content_block_delta … → message_stop; akış ortası `error`, `max_tokens`, `refusal` dahil) üreten yerel sahte sunucuya karşı sözleşme testinden geçer; golden request testi, istekte güncel modellerde 400 döndüren alanların (sampling parametreleri, assistant prefill, zorunlu `tool_choice`, kapatılmış thinking) ve şemada desteklenmeyen kısıtların (`maxLength`, `minimum`, özyineleme) olmadığını doğrular; (f) key varsa koşan tek komutluk canlı smoke test hazır (ör. `make smoke-live`; bizde koşulamaz, README'de belirtilir); (g) UI aktif sağlayıcıyı (Mock / Claude) gösterir | C §Kaynaklar; (b–g) T (B §Kısıtlar: key yok) | ◐ | MVP | kısmi |
79	| R29 | F | Key yokken anlamlı demo (mock LLM davranışı) | (a) Key yokken compose'ta uçtan uca akış çalışır; (b) demo mock'u brief'ten şehir / gün / indirim / kanal ipuçlarını çıkarıp R24 şemasına uyan kural ve içerik üretir; örnek brief için beklenen kural birebir; (c) içerik ≥ 5 parçada, yapılandırılabilir gecikmeyle akar; (d) hata senaryoları (geçersiz JSON, limit aşımı, `refusal` vb.) env ya da geliştirici ayarıyla seçilebilir; değerlendirici doğrulamayı ve onarımı canlı görebilir (fikstürler testlerde zaten var); (e) demo mock'u tanımadığı brief'te kural uydurmaz, "mock bu brief'i yorumlayamadı" uyarısı döner; README mock'un sınırlarını yazar | C §Kaynaklar ("mock bir LLM ile çalışabilir"); B §Kısıtlar; T; (e) T (§7) | ◐ | MVP | tamam |
80	| R30 | NF | AI çıktısının güvenli işlenmesi | (a) LLM çıktısı yalnızca şema üzerinden yorumlanır; hiçbir alanı kod, SQL ya da şablon ifadesi olarak çalıştırılmaz; (b) LLM içeriği ve alıcı verileri UI'da metin olarak render edilir (`v-html` yok): `<script>` ya da `<img onerror>` içeren içerik veya alıcı adı metin olarak görünür, çalışmaz (frontend testi); (c) brief'teki "izinsizlere de gönder", "herkese gönder" gibi talimatlar izin filtresini ve boş kural yasağını aşamaz (test); (d) LLM'e alıcı kişisel verisi gitmez: istek yalnızca brief, şema ve izinli değer listelerini içerir (test: mock'a giden istekte seed e-posta/telefonları yok) | B §Güvenilirlik ("güvenli işlenmesi"); (c) C §Kitle; (d) T | ◆ | MVP | tamam |
81	| R31 | F | Segment değerleri kanonik listeye eşlenir (Türkçe büyük/küçük harf) | "istanbul", "İstanbul", "ISTANBUL" aynı kanonik değere eşlenir; listede olmayan değer ("Istanbull") doğrulama hatası ya da uyarısı verir; karşılaştırmalar dilden bağımsız büyük/küçük harf dönüşümüne dayanmaz (İ/ı sorunu) | T (R3 + B "AI çıktılarının doğruluğu") | ◆ | MVP | tamam |
82	| R32 | NF | LLM çağrılarının izlenebilirliği, prompt sürümleme | (a) Her çağrı için kayıt: kampanya, adım, prompt sürümü, model, gecikme, token kullanımı, deneme sayısı, sonuç sınıfı, ham çıktı; (b) R22'deki LLM metrikleri; (c) kayıtlarda key yok; (d) kampanya detayında "AI ne üretti / ne doğrulandı" görünümü | T (C §Değerlendirme: LLM %25; B §Mimari: sürdürülebilirlik) | | MVP (d: Bonus) | kısmi |
83	
84	### 1.6 Fonksiyonel olmayan
85	
86	| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
87	|---|---|---|---|---|---|---|---|
88	| R33 | NF | Eşzamanlı işlemler ve tekrar eden istekler | (a) Yan etkili POST'lar (oluştur, onayla, gönder) `Idempotency-Key` destekler: aynı anahtar + aynı gövde → aynı yanıt, yeni yan etki yok; aynı anahtar + farklı gövde → 422; (b) durum geçişleri atomik: aynı kampanyaya 20 paralel "gönder" → 1 geçiş, diğerleri 409 ya da aynı idempotent yanıt; (c) içerik düzenlemede iyimser kilit (sürüm/ETag): eski sürümle kayıt → 409; (d) kampanya başına aynı anda tek üretim, ikinci istek 409; (e) eşzamanlılık testleri race detector ile koşar | B §Güvenilirlik ("eşzamanlı işlemler ve tekrar eden istekler") | ◆ | MVP | tamam |
89	| R34 | NF | Açık durum makinesi | (a) Kampanya ve mesaj durumları ile izinli geçişler tek yerde tanımlı ve dokümante; (b) geçersiz geçiş → 409, durum değişmez; (c) tablo tabanlı test her (durum, eylem) çiftini doğrular | T (R13, R14, R33) | | MVP | tamam |
90	| R35 | NF | Çökme, yeniden başlatma ve graceful shutdown | (a) SIGTERM'de worker yeni iş almaz, uçuştaki işleri ≤ 10 sn içinde bitirir ya da serbest bırakır; (b) `kill -9` sonrası "gönderiliyor"da takılan mesajlar lease süresi (öneri 30 sn) dolunca geri alınır; (c) 2.000 mesajlık gönderimin ortasında worker öldürülüp yeniden başlatılır → kayıp 0, yineleme 0; (d) mock provider 30 sn tamamen kapalı kalırsa sistem kilitlenmez ve mesajlar retry ile tamamlanır (R17a ufku içinde, kayıp 0); (e) DB ≤ 30 sn erişilemezse API 503 döner, worker'lar bekler; DB dönünce müdahalesiz toparlanır; (f) sağlayıcı %100 hata verirse kampanya döngüye girmez: azami denemeden sonra mesajlar `failed`, kampanya `completed_with_failures` | B §Güvenilirlik ("sistemin dayanıklılığı", "gönderim sürecinin güvenilirliği") | ◆ | MVP | açık |
91	| R36 | NF | Güvenlik temelleri | (a) Gizli bilgi yalnızca env'den; repo ve imajlarda key yok (gizli bilgi taraması 0 bulgu); (b) tüm API girdileri doğrulanır, her endpoint için en az bir olumsuz test; (c) tüm SQL parametreli; (d) CORS yalnızca frontend origin'i; (e) loglarda telefon/e-posta maskeli; (f) uygulama girişi ve rol yetkisi MVP'de yok (Y1), README'de sınırlama olarak yazılır; (g) LLM endpoint'lerinde istemci başı hız sınırı (öneri 10/dk) ve root olmayan kullanıcıyla çalışan konteynerler | B §Mimari ("güvenlik"); (a) C §Kaynaklar | ◆ | MVP (g: Bonus) | kısmi |
92	| R37 | NF | Ölçeklenebilirlik | (a) Kitle sayımı ve kuyruğa alma DB içinde toplu yapılır (alıcılar uygulama belleğine tek tek yüklenmez); çoklu worker davranışı DECISIONS.md'de açıklanır; (b) `SEED_USERS=100000` ile sayım ≤ 2 sn, kuyruğa alma ≤ 30 sn; ölçülüp README'ye yazılır; (c) 2 worker replikasıyla R15 ve R16 testleri geçer | B §Mimari ("ölçeklenebilirlik"); C §İş bağlamı ("milyonlarca kişiye") | ◆ | MVP (a); Bonus (b, c) | açık |
93	| R38 | NF | Yapılandırılmış loglar | (a) JSON log, İngilizce; (b) her satırda `request_id`, ilgili satırlarda `campaign_id` / `message_id`; (c) PII maskeli (R36e); (d) log seviyesi env ile | T (C §Takip; B §Kısıtlar: log İngilizce) | | MVP | kısmi |
94	| R39 | NF | Frontend dayanıklılığı ve FE–BE bütünlüğü | (a) Her asenkron eylemde yükleniyor / hata / boş durumu tanımlı; (b) yan etkili butonlar istek süresince pasif ve `Idempotency-Key` gönderir (çift tıklama tek etki); (c) ağ hatasında Türkçe mesaj + yeniden dene; (d) canlı akış kopunca otomatik yeniden bağlanma (R20d); (e) frontend birim testleri: karakter sayacı, değişken önizlemesi, stream birleştirme, dashboard sayaç hesabı; (f) ◆ arayüzde çalışmayan kontrol ya da yarım bonus yok ("geliştirilen her özellik uçtan uca tamamlanmalı") | C §Değerlendirme (Frontend %20); B §Test ("FE–BE akışı bütünlüklü"); (f) B §Kapsam | ◐ | MVP | kısmi |
95	| R40 | NF | Modüler yapı ve kod kalitesi | (a) Backend paketleri sorumluluğa göre ayrık, bağımlılık yönü README'de; (b) `make lint` 0 hata (Go ve frontend lint/tip kontrolü); (c) çekirdek paketlerde (segment, şablon/limit, gönderim, LLM ayrıştırma) satır kapsamı ≥ %70 | B §Proje yapısı; C §Değerlendirme (Test ve kod kalitesi %15) | ◐ | MVP | kısmi |
96	| R41 | NF | Dil kuralları | README, DECISIONS.md, docs/ ve arayüz metinleri Türkçe; kod, kod yorumları, loglar ve commit mesajları İngilizce; API hata yanıtı biçimi Y24'e göre | B §Kısıtlar | ◆ | MVP | kısmi |
97	| R61 | NF | Teknoloji kısıtları | Frontend Vue.js, backend Go, LLM Claude API; başka backend dili ya da LLM sağlayıcısı yok (doğrulama: backend kodu Go modülünde, frontend Vue projesinde; bağımlılık listelerinde Anthropic SDK'sı dışında LLM SDK'sı yok) | C §Teknoloji, başlık ("LLM Claude API"); ◆ Go seçimi: B §Kısıtlar; §7 | ◐ | MVP | açık |
98	
99	### 1.7 Teslimat ve süreç
100	
101	| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
102	|---|---|---|---|---|---|---|---|
103	| R42 | NF | `docker compose up` ile tek komut kurulum, ek müdahale yok | (a) Temiz klonda, `.env` oluşturmadan, yalnızca `docker compose up` ile DB, migration, seed, API, worker, mock provider ve frontend ayağa kalkar; arm64 ve amd64'te; (b) uzun ömürlü servislerin hepsi healthy, migration/seed işi 0 koduyla biter; (c) frontend README'deki adreste açılır, örnek brief ile akış tamamlanır; (d) ikinci `up` seed'i çoğaltmaz; (e) ön koşullar ve asgari sürümler README'de; (f) portlar env ile değiştirilebilir | C §Teslim; ◆ "ek müdahale olmadan" ve `.env`'siz çalışma: B §Test | ◐ | MVP | tamam |
104	| R43 | NF | `make test` | (a) Tek komut: backend birim ve entegrasyon, frontend birim, API düzeyi uçtan uca testler; (b) ön koşul Y22'ye göre; (c) key tanımsızken geçer; (d) başarı = exit 0, başarısızlık ≠ 0; (e) ardışık 3 koşuda aynı sonuç (kararsız test yok); (f) imajlar hazırken ≤ 5 dk | C §Teslim; B §Test | ◐ | MVP | tamam |
105	| R44 | NF | Temel akış uçtan uca çalışır ve otomatik test edilir | ◆ Otomatik test: gerçek DB + kuyruk + mock LLM + mock provider ile brief → segment → içerik → onay → gönderim → `completed`; mesaj sayısı = erişilebilir kitle; yinelenen 0; izinsizlere 0; provider kaydındaki her SMS ≤ 160, her konu ≤ 80 karakter. Tarayıcı tabanlı E2E: R57 | C §Giriş ("uçtan uca bir sistem"); ◆ otomatik test: B §Güvenilirlik, §Test | ◐ | MVP | tamam |
106	| R45 | NF | Olumsuz senaryo testleri | En az: geçersiz LLM çıktısı sınıfları (R24), segment enjeksiyonu (R3), limit aşımı (R8, R9), bilinmeyen değişken (R10), izinsiz alıcı (R6), sağlayıcı 5xx/429/zaman aşımı (R17), çökme (R35), eşzamanlı istek (R33), geçersiz durum geçişi (R34); ayrıca architecture.md §10'daki kayıp ve çift gönderim senaryolarının (S1–S39) her biri en az bir testle karşılanır; test adları senaryoyu anlatır | B §Test ("olumlu ve olumsuz senaryolar birlikte") | ◆ | MVP | açık |
107	| R46 | NF | README.md | Kurulum ve ön koşullar, kısa mimari özeti (bileşen şeması), kullanım akışı, test komutları, env tablosu, mock ve gerçek LLM modunun nasıl seçildiği, bilinen sınırlamalar (ör. "gerçek modelle canlı doğrulanmadı"), kapsam dışı bırakılanlar, geliştirme fırsatları; Türkçe; içindeki her komut R49'a göre doğrulanmış; README'de adı geçen her bileşen kodda var | C §Teslim, §Kapsam notu; ◆ sınırlamalar ve geliştirme fırsatları: B §Kapsam | ◐ | MVP | açık |
108	| R47 | NF | DECISIONS.md | Her önemli karar (teknoloji seçimleri dahil) için bağlam, ≥ 2 alternatif, seçim, gerekçe, trade-off; en az: diller/çatılar, DB, kuyruk, hız sınırlayıcı, tekillik + retry, LLM çıktı stratejisi (yapılandırılmış çıktı + stream), segment DSL, canlı iletim (SSE/WS/polling), mock tasarımı, test stratejisi; Ek B'deki review sorularının her biri yanıtlanmış | C §Teslim; ◆ alternatifler ve trade-off: B §Mimari | ◐ | MVP | açık |
109	| R48 | NF | AI araç yönergeleri projeye özgü | (a) CLAUDE.md: dizin haritası, çalışan komutlar, dil kuralları, mimari sınırlar, değişiklik tarifleri (ör. yeni segment alanı ya da yeni prompt sürümü ekleme); (b) Faz 3'te kurulacak her hook, skill ve subagent (ve rule) somut bir işi otomatikleştirir (ör. ai-sessions gizli bilgi taraması, commit öncesi lint/test); amacı, tetiklenme koşulu ve nasıl doğrulandığı CLAUDE.md'de yazılı; her biri en az bir kez çalıştırılır ve sonucu kaydedilir | B §Proje yapısı; (b) MVP ve Faz 3: B §Faz 1 kapanış notları | ◆ | MVP ((b): Faz 3) | kısmi |
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/ratelimit.go"
}
```

#### Araç sonucu

```
1	package api
2	
3	import (
4		"math"
5		"net"
6		"net/http"
7		"strconv"
8		"sync"
9		"time"
10	
11		"scc/internal/apperr"
12	)
13	
14	// clientLimiter allows each client n LLM generations per minute, in a burst
15	// of up to n (R36g): GCRA per client in memory, one emission every minute/n.
16	// A generation costs model time and money; a page or a script that keeps
17	// asking is told to wait instead. The limit lives in this api process; one
18	// api replica is the compose setup (several would each allow n).
19	type clientLimiter struct {
20		mu       sync.Mutex
21		interval time.Duration
22		burst    int
23		tat      map[string]time.Time
24	}
25	
26	func newClientLimiter(perMinute int) *clientLimiter {
27		if perMinute <= 0 {
28			return nil
29		}
30		return &clientLimiter{interval: time.Minute / time.Duration(perMinute), burst: perMinute, tat: map[string]time.Time{}}
31	}
32	
33	// allow reports whether key may start a generation now, else how long to
34	// wait.
35	func (l *clientLimiter) allow(key string, now time.Time) (bool, time.Duration) {
36		l.mu.Lock()
37		defer l.mu.Unlock()
38		if len(l.tat) > 10_000 { // forget idle clients
39			for k, t := range l.tat {
40				if t.Before(now) {
41					delete(l.tat, k)
42				}
43			}
44		}
45		t := l.tat[key]
46		if t.Before(now) {
47			t = now
48		}
49		if ahead, slack := t.Sub(now), time.Duration(l.burst-1)*l.interval; ahead > slack {
50			return false, ahead - slack
51		}
52		l.tat[key] = t.Add(l.interval)
53		return true, 0
54	}
55	
56	// clientKey is the client nginx saw (X-Real-IP), else the peer address.
57	func clientKey(r *http.Request) string {
58		if ip := net.ParseIP(r.Header.Get("X-Real-IP")); ip != nil {
59			return ip.String()
60		}
61		host, _, err := net.SplitHostPort(r.RemoteAddr)
62		if err != nil {
63			return r.RemoteAddr
64		}
65		return host
66	}
67	
68	// llmLimited wraps an LLM generation route with the client limit: over it,
69	// 429 RATE_LIMITED with Retry-After and the wait in whole seconds.
70	func (a *API) llmLimited(next http.HandlerFunc) http.HandlerFunc {
71		if a.llmLimit == nil {
72			return next
73		}
74		return func(w http.ResponseWriter, r *http.Request) {
75			ok, wait := a.llmLimit.allow(clientKey(r), time.Now())
76			if !ok {
77				secs := int(math.Ceil(wait.Seconds()))
78				w.Header().Set("Retry-After", strconv.Itoa(secs))
79				a.fail(w, r, apperr.New(apperr.RateLimited, "too many LLM requests from this client").With("retry_after", secs))
80				return
81			}
82			next(w, r)
83		}
84	}
85	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/ratelimit_test.go"
}
```

#### Araç sonucu

```
1	package api_test
2	
3	import (
4		"net/http"
5		"strconv"
6		"strings"
7		"testing"
8	
9		"scc/internal/testdb"
10		"scc/internal/testkit"
11	)
12	
13	// R36g, D19 (phase 5): each client may start at most N LLM generations per
14	// minute (here 2). The third gets 429 RATE_LIMITED with Retry-After and the
15	// wait in its params; another client is not affected, and nothing else is
16	// limited.
17	func TestLLMRequestsAreLimitedPerClient(t *testing.T) {
18		d := testdb.Seeded(t)
19		s := startWith(t, d, testkit.Options{LLMRatePerMinute: 2})
20		a := map[string]string{"If-Match": `"1"`, "X-Real-IP": "192.0.2.10"}
21		b := map[string]string{"If-Match": `"1"`, "X-Real-IP": "192.0.2.20"}
22		var ids []string
23		for range 4 {
24			ids = append(ids, s.create(sampleBrief + " [mock:uninterpretable]").body["id"].(string))
25		}
26		for i := range 2 {
27			if r := s.do("POST", "/api/campaigns/"+ids[i]+"/segment", `{}`, a); r.code() == "RATE_LIMITED" {
28				t.Fatalf("request %d limited too early", i+1)
29			}
30		}
31		r := s.do("POST", "/api/campaigns/"+ids[2]+"/segment", `{}`, a)
32		expectCode(t, r, http.StatusTooManyRequests, "RATE_LIMITED")
33		wait, err := strconv.Atoi(r.header.Get("Retry-After"))
34		if err != nil || wait < 1 || wait > 60 {
35			t.Fatalf("Retry-After %q", r.header.Get("Retry-After"))
36		}
37		if !strings.Contains(r.raw, `"retry_after":`) {
38			t.Fatalf("no wait in the params: %s", r.raw)
39		}
40		if n := scalar(t, d, `SELECT count(*) FROM llm_calls WHERE campaign_id = $1`, ids[2]); n != 0 {
41			t.Fatalf("a limited request reached the LLM (%d calls)", n)
42		}
43		if r := s.do("POST", "/api/campaigns/"+ids[3]+"/segment", `{}`, b); r.code() == "RATE_LIMITED" {
44			t.Fatal("another client was limited")
45		}
46		if r := s.do("GET", "/api/campaigns/"+ids[2], "", map[string]string{"X-Real-IP": "192.0.2.10"}); r.status != 200 {
47			t.Fatalf("a read was limited: %d", r.status)
48		}
49	}
50	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/api.go"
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
7		"net/http"
8		"strings"
9		"time"
10	
11		"github.com/jackc/pgx/v5/pgxpool"
12		"github.com/prometheus/client_golang/prometheus"
13	
14		"scc/internal/apperr"
15		"scc/internal/campaign"
16		"scc/internal/httpx"
17		"scc/internal/live"
18		"scc/internal/llm"
19		"scc/internal/llmprovider"
20		"scc/internal/metrics"
21		"scc/internal/segment"
22	)
23	
24	// Deps are the api's dependencies.
25	type Deps struct {
26		Log *slog.Logger
27		DB  *pgxpool.Pool
28		LLM llmprovider.Resolution
29		// Runner calls the resolved LLM (mock-llm or Claude).
30		Runner *llm.Runner
31		// Messages configures rendering: SMS footer and unsubscribe links.
32		Messages campaign.MessageConfig
33		// LiveInterval is the dashboard poll interval; 500 ms when zero (D7).
34		LiveInterval time.Duration
35		// SendRate is the worker's limit per channel (SEND_RATE_PER_SECOND),
36		// shown next to the dashboard's rates.
37		SendRate float64
38		// Registry receives the api's metrics and is served at /metrics; a new
39		// one when nil (R22).
40		Registry *prometheus.Registry
41		// LLMRatePerMinute limits each client's LLM generations (R36g,
42		// LLM_RATE_PER_MINUTE); 0: no limit.
43		LLMRatePerMinute int
44	}
45	
46	// API holds the handlers' shared state.
47	type API struct {
48		log       *slog.Logger
49		http      *metrics.HTTP
50		llmLimit  *clientLimiter
51		db        *pgxpool.Pool
52		llm       llmprovider.Resolution
53		runner    *llm.Runner
54		catalog   *segment.Catalog
55		campaigns *campaign.Service
56		hub       *live.Hub
57		sendRate  float64
58	}
59	
60	type route struct {
61		method  string
62		pattern string
63		handler http.HandlerFunc
64	}
65	
66	// NewHandler returns the api router.
67	func NewHandler(d Deps) http.Handler {
68		interval := d.LiveInterval
69		if interval == 0 {
70			interval = 500 * time.Millisecond
71		}
72		catalog := segment.NewCatalog(d.DB)
73		reg := d.Registry
74		if reg == nil {
75			reg = metrics.NewRegistry()
76		}
77		a := &API{
78			llmLimit:  newClientLimiter(d.LLMRatePerMinute),
79			http:      metrics.NewHTTP(reg),
80			log:       d.Log,
81			db:        d.DB,
82			llm:       d.LLM,
83			runner:    d.Runner,
84			catalog:   catalog,
85			campaigns: campaign.NewService(d.DB, catalog, d.Runner, d.Messages).WithMetrics(metrics.NewLLM(reg)),
86			hub:       live.NewHub(d.DB, interval, d.Log),
87			sendRate:  d.SendRate,
88		}
89	
90		mux := http.NewServeMux()
91		mux.HandleFunc("GET /healthz", httpx.Liveness("api"))
92		mux.HandleFunc("GET /readyz", httpx.Readiness("api", httpx.ReadyTimeout, map[string]httpx.Check{"database": d.DB.Ping}, d.Log))
93		// Inside the network only: nginx proxies /api/ alone (D16, D25).
94		mux.Handle("GET /metrics", metrics.Handler(reg))
95		routes := a.routes()
96		for _, rt := range routes {
97			mux.Handle(rt.method+" "+rt.pattern, a.gate(rt.method+" "+rt.pattern, rt.handler))
98		}
99		// Every other /api/ path: 405 on a known path, JSON 404 otherwise. The
100		// 404 also proves the web proxy reaches Go (smoke test).
101		mux.Handle("/api/", a.gate("unmatched", a.unmatched(routes)))
102		return mux
103	}
104	
105	func (a *API) routes() []route {
106		return []route{
107			{http.MethodGet, "/api/meta", a.meta},
108			{http.MethodGet, "/api/campaigns", a.listCampaigns},
109			{http.MethodPost, "/api/campaigns", a.createCampaign},
110			{http.MethodGet, "/api/campaigns/{id}", a.getCampaign},
111			{http.MethodPatch, "/api/campaigns/{id}", a.patchCampaign},
112			{http.MethodPost, "/api/campaigns/{id}/segment", a.llmLimited(a.generateSegment)},
113			{http.MethodPut, "/api/campaigns/{id}/segment", a.putSegment},
114			{http.MethodPost, "/api/campaigns/{id}/content", a.llmLimited(a.generateContent)},
115			{http.MethodPut, "/api/campaigns/{id}/content", a.putContent},
116			{http.MethodGet, "/api/campaigns/{id}/preview", a.preview},
117			{http.MethodGet, "/api/campaigns/{id}/llm-calls", a.llmCalls},
118			{http.MethodPost, "/api/campaigns/{id}/approve", a.approveCampaign},
119			{http.MethodPost, "/api/campaigns/{id}/send", a.sendCampaign},
120			{http.MethodGet, "/api/campaigns/{id}/stats", a.stats},
121			{http.MethodGet, "/api/campaigns/{id}/events", a.events},
122		}
123	}
124	
125	func (a *API) unmatched(routes []route) http.HandlerFunc {
126		return func(w http.ResponseWriter, r *http.Request) {
127			var allow []string
128			for _, rt := range routes {
129				if pathMatches(rt.pattern, r.URL.Path) {
130					allow = append(allow, rt.method)
131				}
132			}
133			if len(allow) > 0 {
134				w.Header().Set("Allow", strings.Join(allow, ", "))
135				a.fail(w, r, apperr.New(apperr.MethodNotAllowed, "method not allowed on this route"))
136				return
137			}
138			a.fail(w, r, apperr.New(apperr.NotFound, "route not found"))
139		}
140	}
141	
142	// pathMatches compares a mux pattern ("/api/campaigns/{id}") with a path.
143	func pathMatches(pattern, path string) bool {
144		ps, xs := strings.Split(pattern, "/"), strings.Split(path, "/")
145		if len(ps) != len(xs) {
146			return false
147		}
148		for i := range ps {
149			if strings.HasPrefix(ps[i], "{") {
150				if xs[i] == "" {
151					return false
152				}
153				continue
154			}
155			if ps[i] != xs[i] {
156				return false
157			}
158		}
159		return true
160	}
161	
162	// model is the requested LLM model, shown next to the provider (R28g).
163	func (a *API) model() string {
164		if a.runner == nil {
165			return ""
166		}
167		return a.runner.Model()
168	}
169	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/nginx/nginx.conf"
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
63	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/gate.go"
}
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
162	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/campaigns.go"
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
36		}
37	}
38	
39	var (
40		createSchema = mustSchema(map[string]any{
41			"type": "object", "additionalProperties": false, "required": []any{"brief"},
42			"properties": campaignProperties(),
43		})
44		patchSchema = mustSchema(map[string]any{
45			"type": "object", "additionalProperties": false, "minProperties": 1,
46			"properties": campaignProperties(),
47		})
48		// generateSchema: POST /segment takes no options yet; the body is {}.
49		generateSchema = mustSchema(map[string]any{
50			"type": "object", "additionalProperties": false, "properties": map[string]any{},
51		})
52	)
53	
54	func (a *API) meta(w http.ResponseWriter, r *http.Request) {
55		cities, err := a.catalog.Cities(r.Context())
56		if err != nil {
57			a.fail(w, r, err)
58			return
59		}
60		httpx.WriteJSON(w, http.StatusOK, map[string]any{
61			"llm": map[string]any{"provider": string(a.llm.Provider), "reason": a.llm.Reason, "model": a.model()},
62			"limits": map[string]any{
63				"brief_min": campaign.BriefMin, "brief_max": campaign.BriefMax,
64				"sms": 160, "email_subject": 80, "email_body": 5000,
65			},
66			"cities":         cities,
67			"languages":      segment.Languages,
68			"segment_fields": segment.Fields,
69			"segment_limits": map[string]any{
70				"conditions": segment.MaxConditions, "window_days_min": segment.MinWindowDays,
71				"window_days_max": segment.MaxWindowDays, "count_max": segment.MaxCount,
72			},
73			"send_rate_per_second": a.sendRate,
74		})
75	}
76	
77	const createScope = "POST /api/campaigns"
78	
79	// approveSchema: the accepted warning ids and the reason (R13g).
80	var approveSchema = mustSchema(map[string]any{
81		"type": "object", "additionalProperties": false,
82		"properties": map[string]any{
83			"acks": map[string]any{"type": "array", "maxItems": 500, "items": map[string]any{"type": "string", "maxLength": 200}},
84			"note": map[string]any{"type": "string", "maxLength": campaign.MaxApprovalNote},
85		},
86	})
87	
88	// withReplay runs a side effect and its idempotency record in one
89	// transaction (D13): a repeated request with the same key gets the stored
90	// response again, the same key with another request is refused. The version
91	// the client sent is part of the request.
92	func (a *API) withReplay(w http.ResponseWriter, r *http.Request, scope string, body []byte, run func(tx pgx.Tx) (idem.Stored, error)) {
93		key := r.Header.Get("Idempotency-Key")
94		hash := idem.Hash(scope, append([]byte(r.Header.Get("If-Match")+"\n"), body...))
95		var resp idem.Stored
96		err := pgx.BeginFunc(r.Context(), a.db, func(tx pgx.Tx) error {
97			outcome, stored, err := idem.Begin(r.Context(), tx, scope, key, hash)
98			if err != nil {
99				return err
100			}
101			switch outcome {
102			case idem.Replay:
103				resp = *stored
104				return nil
105			case idem.Mismatch:
106				return apperr.New(apperr.IdempotencyKeyReused, "this Idempotency-Key was used with a different request")
107			}
108			if resp, err = run(tx); err != nil {
109				return err
110			}
111			return idem.Complete(r.Context(), tx, scope, key, resp)
112		})
113		if err != nil {
114			a.fail(w, r, err)
115			return
116		}
117		for k, v := range resp.Headers {
118			w.Header().Set(k, v)
119		}
120		w.Header().Set("Content-Type", "application/json; charset=utf-8")
121		w.Header().Set("X-Content-Type-Options", "nosniff")
122		w.WriteHeader(resp.Status)
123		_, _ = w.Write(resp.Body)
124	}
125	
126	// storedJSON is a response to record: status, ETag and the JSON body.
127	func storedJSON(status, version int, v any) (idem.Stored, error) {
128		b, err := json.Marshal(v)
129		if err != nil {
130			return idem.Stored{}, err
131		}
132		return idem.Stored{Status: status, Headers: map[string]string{"ETag": etag(version)}, Body: append(b, '\n')}, nil
133	}
134	
135	// approveCampaign locks the campaign for sending (R13). The version the
136	// person saw goes in If-Match; a repeated request gets the same answer.
137	func (a *API) approveCampaign(w http.ResponseWriter, r *http.Request) {
138		version, err := ifMatch(r)
139		if err != nil {
140			a.fail(w, r, err)
141			return
142		}
143		body, err := readBody(r)
144		if err != nil {
145			a.fail(w, r, err)
146			return
147		}
148		var in campaign.ApproveInput
149		if err := decodeBody(body, approveSchema, &in); err != nil {
150			a.fail(w, r, err)
151			return
152		}
153		id := r.PathValue("id")
154		a.withReplay(w, r, "POST /api/campaigns/"+id+"/approve", body, func(tx pgx.Tx) (idem.Stored, error) {
155			d, err := a.campaigns.Approve(r.Context(), tx, id, version, in)
156			if err != nil {
157				return idem.Stored{}, err
158			}
159			return storedJSON(http.StatusOK, d.Version, d)
160		})
161	}
162	
163	// sendCampaign starts an approved campaign and answers 202 with the frozen
164	// audience per channel; the worker queues the messages (R14a, D13, D24).
165	func (a *API) sendCampaign(w http.ResponseWriter, r *http.Request) {
166		version, err := ifMatch(r)
167		if err != nil {
168			a.fail(w, r, err)
169			return
170		}
171		body, err := readBody(r)
172		if err != nil {
173			a.fail(w, r, err)
174			return
175		}
176		if err := decodeBody(body, generateSchema, &struct{}{}); err != nil {
177			a.fail(w, r, err)
178			return
179		}
180		id := r.PathValue("id")
181		a.withReplay(w, r, "POST /api/campaigns/"+id+"/send", body, func(tx pgx.Tx) (idem.Stored, error) {
182			res, err := a.campaigns.Send(r.Context(), tx, id, version)
183			if err != nil {
184				return idem.Stored{}, err
185			}
186			return storedJSON(http.StatusAccepted, res.Version, res)
187		})
188	}
189	
190	// createCampaign stores a draft. A repeated request with the same
191	// Idempotency-Key gets the first response again (D13, S1).
192	func (a *API) createCampaign(w http.ResponseWriter, r *http.Request) {
193		body, err := readBody(r)
194		if err != nil {
195			a.fail(w, r, err)
196			return
197		}
198		var in campaign.CreateInput
199		if err := decodeBody(body, createSchema, &in); err != nil {
200			a.fail(w, r, err)
201			return
202		}
203		key := r.Header.Get("Idempotency-Key")
204		hash := idem.Hash(createScope, body)
205		var resp idem.Stored
206		err = pgx.BeginFunc(r.Context(), a.db, func(tx pgx.Tx) error {
207			outcome, stored, err := idem.Begin(r.Context(), tx, createScope, key, hash)
208			if err != nil {
209				return err
210			}
211			switch outcome {
212			case idem.Replay:
213				resp = *stored
214				return nil
215			case idem.Mismatch:
216				return apperr.New(apperr.IdempotencyKeyReused, "this Idempotency-Key was used with a different request")
217			}
218			d, err := a.campaigns.Create(r.Context(), tx, in)
219			if err != nil {
220				return err
221			}
222			b, err := json.Marshal(d)
223			if err != nil {
224				return err
225			}
226			resp = idem.Stored{
227				Status:  http.StatusCreated,
228				Headers: map[string]string{"Location": "/api/campaigns/" + d.ID, "ETag": etag(d.Version)},
229				Body:    append(b, '\n'),
230			}
231			return idem.Complete(r.Context(), tx, createScope, key, resp)
232		})
233		if err != nil {
234			a.fail(w, r, err)
235			return
236		}
237		for k, v := range resp.Headers {
238			w.Header().Set(k, v)
239		}
240		w.Header().Set("Content-Type", "application/json; charset=utf-8")
241		w.Header().Set("X-Content-Type-Options", "nosniff")
242		w.WriteHeader(resp.Status)
243		_, _ = w.Write(resp.Body)
244	}
245	
246	func (a *API) listCampaigns(w http.ResponseWriter, r *http.Request) {
247		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
248		items, next, err := a.campaigns.List(r.Context(), limit, r.URL.Query().Get("cursor"))
249		if err != nil {
250			a.fail(w, r, err)
251			return
252		}
253		httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "next_cursor": next})
254	}
255	
256	func (a *API) getCampaign(w http.ResponseWriter, r *http.Request) {
257		d, err := a.campaigns.Get(r.Context(), r.PathValue("id"))
258		if err != nil {
259			a.fail(w, r, err)
260			return
261		}
262		writeVersioned(w, http.StatusOK, d.Version, d)
263	}
264	
265	func (a *API) patchCampaign(w http.ResponseWriter, r *http.Request) {
266		version, err := ifMatch(r)
267		if err != nil {
268			a.fail(w, r, err)
269			return
270		}
271		body, err := readBody(r)
272		if err != nil {
273			a.fail(w, r, err)
274			return
275		}
276		var in campaign.PatchInput
277		if err := decodeBody(body, patchSchema, &in); err != nil {
278			a.fail(w, r, err)
279			return
280		}
281		d, err := a.campaigns.Patch(r.Context(), r.PathValue("id"), version, in)
282		if err != nil {
283			a.fail(w, r, err)
284			return
285		}
286		writeVersioned(w, http.StatusOK, d.Version, d)
287	}
288	
289	// generateSegment asks the LLM for the rule of the campaign's brief (R2). The
290	// version the client saw is required: a stale version is refused before any
291	// LLM call (D13).
292	func (a *API) generateSegment(w http.ResponseWriter, r *http.Request) {
293		version, err := ifMatch(r)
294		if err != nil {
295			a.fail(w, r, err)
296			return
297		}
298		body, err := readBody(r)
299		if err != nil {
300			a.fail(w, r, err)
301			return
302		}
303		if err := decodeBody(body, generateSchema, &struct{}{}); err != nil {
304			a.fail(w, r, err)
305			return
306		}
307		d, err := a.campaigns.GenerateSegment(r.Context(), r.PathValue("id"), version)
308		if err != nil {
309			a.fail(w, r, err)
310			return
311		}
312		writeVersioned(w, http.StatusOK, d.Version, d)
313	}
314	
315	// putSegment stores a rule written or corrected by a person (R5c).
316	func (a *API) putSegment(w http.ResponseWriter, r *http.Request) {
317		version, err := ifMatch(r)
318		if err != nil {
319			a.fail(w, r, err)
320			return
321		}
322		body, err := readBody(r)
323		if err != nil {
324			a.fail(w, r, err)
325			return
326		}
327		d, err := a.campaigns.PutSegment(r.Context(), r.PathValue("id"), version, body)
328		if err != nil {
329			a.fail(w, r, err)
330			return
331		}
332		writeVersioned(w, http.StatusOK, d.Version, d)
333	}
334	
335	func (a *API) stats(w http.ResponseWriter, r *http.Request) {
336		id := r.PathValue("id")
337		if !ids.Valid(id) {
338			a.fail(w, r, apperr.New(apperr.NotFound, "campaign not found"))
339			return
340		}
341		s, err := live.Read(r.Context(), a.db, id)
342		if err != nil {
343			a.fail(w, r, err)
344			return
345		}
346		httpx.WriteJSON(w, http.StatusOK, s)
347	}
348	
349	// llmCalls lists the campaign's recorded model calls (R32d).
350	func (a *API) llmCalls(w http.ResponseWriter, r *http.Request) {
351		id := r.PathValue("id")
352		if !ids.Valid(id) {
353			a.fail(w, r, apperr.New(apperr.NotFound, "campaign not found"))
354			return
355		}
356		calls, err := a.campaigns.LLMCalls(r.Context(), id)
357		if err != nil {
358			a.fail(w, r, err)
359			return
360		}
361		httpx.WriteJSON(w, http.StatusOK, map[string]any{"calls": calls})
362	}
363	
364	// heartbeat keeps idle proxies from closing the stream (D7).
365	const heartbeat = 15 * time.Second
366	
367	// events streams the campaign snapshots (R21b): the current one at once, then
368	// each change; a reconnect starts with a full snapshot again (D7).
369	func (a *API) events(w http.ResponseWriter, r *http.Request) {
370		id := r.PathValue("id")
371		if !ids.Valid(id) {
372			a.fail(w, r, apperr.New(apperr.NotFound, "campaign not found"))
373			return
374		}
375		if _, err := live.Read(r.Context(), a.db, id); err != nil {
376			a.fail(w, r, err)
377			return
378		}
379		ctx, cancel := httpx.StreamContext(r)
380		defer cancel()
381		rc := http.NewResponseController(w)
382		h := w.Header()
383		h.Set("Content-Type", "text/event-stream")
384		h.Set("Cache-Control", "no-cache")
385		h.Set("X-Accel-Buffering", "no")
386		w.WriteHeader(http.StatusOK)
387		_, _ = io.WriteString(w, "retry: 1000\n\n")
388		_ = rc.Flush()
389	
390		snaps, stop := a.hub.Subscribe(id)
391		defer stop()
392		ping := time.NewTicker(heartbeat)
393		defer ping.Stop()
394		for {
395			select {
396			case <-ctx.Done():
397				return
398			case s := <-snaps:
399				if err := writeEvent(w, "snapshot", s.Seq, s); err != nil {
400					return
401				}
402			case <-ping.C:
403				if _, err := io.WriteString(w, ": ping\n\n"); err != nil {
404					return
405				}
406			}
407			if err := rc.Flush(); err != nil {
408				return
409			}
410		}
411	}
412	
413	func writeEvent(w io.Writer, event string, id int64, data any) error {
414		b, err := json.Marshal(data)
415		if err != nil {
416			return err
417		}
418		_, err = fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", id, event, b)
419		return err
420	}
421	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/llmcalls.go"
}
```

#### Araç sonucu

```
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
74	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/llm_calls_test.go"
}
```

#### Araç sonucu

```
1	package api_test
2	
3	import (
4		"encoding/json"
5		"testing"
6	
7		"scc/internal/testdb"
8		"scc/internal/testkit"
9	)
10	
11	// R32d, R32a: the campaign shows what the model produced and what was
12	// validated: every recorded call of the campaign, oldest first, with its
13	// step, attempt, kind, outcome, model, timings, tokens, the validation
14	// errors of an invalid answer and the raw output (as data, R30).
15	func TestTheCampaignListsItsLLMCalls(t *testing.T) {
16		d := testdb.Seeded(t)
17		s := startWith(t, d, testkit.Options{Scenario: "invalid_json_once"})
18		id := s.create(sampleBrief).body["id"].(string)
19		if r := s.do("POST", "/api/campaigns/"+id+"/segment", `{}`, map[string]string{"If-Match": `"1"`}); r.status != 200 {
20			t.Fatalf("segment: %d %s", r.status, r.raw)
21		}
22		r := s.do("GET", "/api/campaigns/"+id+"/llm-calls", "", nil)
23		if r.status != 200 {
24			t.Fatalf("llm-calls: %d %s", r.status, r.raw)
25		}
26		var body struct {
27			Calls []struct {
28				Step, Kind, Outcome, Model string
29				Attempt                    int
30				LatencyMS                  int64  `json:"latency_ms"`
31				InputTokens                *int64 `json:"input_tokens"`
32				OutputTokens               *int64 `json:"output_tokens"`
33				ValidationErrors           []struct {
34					Path, Code string
35				} `json:"validation_errors"`
36				RawOutput string `json:"raw_output"`
37				Prompt    string `json:"prompt_version"`
38			}
39		}
40		if err := json.Unmarshal([]byte(r.raw), &body); err != nil {
41			t.Fatal(err)
42		}
43		if len(body.Calls) != 2 {
44			t.Fatalf("%d calls: %s", len(body.Calls), r.raw)
45		}
46		first, repair := body.Calls[0], body.Calls[1]
47		if first.Step != "segment" || first.Attempt != 1 || first.Kind != "initial" || first.Outcome != "invalid" ||
48			len(first.ValidationErrors) == 0 || first.RawOutput == "" || first.Model == "" || first.Prompt == "" {
49			t.Errorf("first call %+v", first)
50		}
51		if repair.Kind != "repair" || repair.Outcome != "valid" || repair.Attempt != 2 || len(repair.ValidationErrors) != 0 ||
52			repair.InputTokens == nil || *repair.InputTokens <= 0 || repair.OutputTokens == nil {
53			t.Errorf("repair call %+v", repair)
54		}
55		if r := s.do("GET", "/api/campaigns/00000000-0000-4000-8000-000000000000/llm-calls", "", nil); r.status != 404 {
56			t.Fatalf("unknown campaign: %d", r.status)
57		}
58	}
59	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/llm_errors_test.go"
}
```

#### Araç sonucu

```
1	package api_test
2	
3	import (
4		"testing"
5		"time"
6	
7		"scc/internal/apperr"
8		"scc/internal/llm"
9		"scc/internal/testdb"
10		"scc/internal/testkit"
11	)
12	
13	// R26f, R26b, R26d, R24b: every class of LLM failure, driven through HTTP
14	// with the mock, ends in its documented code and status (docs/api.md); final
15	// answers (400, 401, 402, 403, 404, refusal) are not retried, transient ones
16	// are, and nothing is saved. The Turkish texts are checked by errors.spec.
17	func TestEveryLLMFailureClassOverHTTP(t *testing.T) {
18		cases := []struct {
19			scenario string
20			key      string
21			code     string
22			calls    int // LLM calls recorded; 0: not checked
23		}{
24			{scenario: "invalid_json", code: "LLM_OUTPUT_INVALID", calls: 3},
25			{scenario: "empty", code: "LLM_OUTPUT_INVALID", calls: 3},
26			{scenario: "schema_violation", code: "LLM_OUTPUT_INVALID", calls: 3},
27			{scenario: "max_tokens", code: "LLM_OUTPUT_INVALID", calls: 3},
28			{scenario: "refusal", code: "LLM_REFUSED", calls: 1},
29			{scenario: "uninterpretable", code: "SEGMENT_UNINTERPRETABLE", calls: 1},
30			{scenario: "rate_limited", code: "LLM_UNAVAILABLE", calls: 3},
31			{scenario: "overloaded", code: "LLM_UNAVAILABLE", calls: 3},
32			{scenario: "server_error", code: "LLM_UNAVAILABLE", calls: 3},
33			{scenario: "bad_request", code: "LLM_REQUEST_REJECTED", calls: 1},
34			{scenario: "billing", code: "LLM_REQUEST_REJECTED", calls: 1},
35			{scenario: "forbidden", code: "LLM_REQUEST_REJECTED", calls: 1},
36			{scenario: "model_not_found", code: "LLM_REQUEST_REJECTED", calls: 1},
37			{scenario: "slow", code: "LLM_TIMEOUT"},
38			{scenario: "ok", key: "a-key-the-api-refuses", code: "LLM_AUTH_FAILED", calls: 1},
39		}
40		for _, c := range cases {
41			t.Run(c.scenario+c.key, func(t *testing.T) {
42				t.Parallel()
43				d := testdb.Seeded(t)
44				o := testkit.Options{APIKey: c.key, CallTimeout: 300 * time.Millisecond, StepTimeout: 10 * time.Second, SlowDelay: 5 * time.Second}
45				s := startWith(t, d, o)
46				id := s.create(sampleBrief + " [mock:" + c.scenario + "]").body["id"].(string)
47				r := s.do("POST", "/api/campaigns/"+id+"/segment", `{}`, map[string]string{"If-Match": `"1"`})
48				if r.code() != c.code || r.status != apperr.Status(c.code) {
49					t.Fatalf("got %d %s, want %d %s: %s", r.status, r.code(), apperr.Status(c.code), c.code, r.raw)
50				}
51				if c.calls > 0 {
52					if n := scalar(t, d, `SELECT count(*) FROM llm_calls WHERE campaign_id = $1`, id); n != c.calls {
53						t.Errorf("%d LLM calls, want %d", n, c.calls)
54					}
55				}
56				if n := scalar(t, d, `SELECT count(*) FROM segment_versions WHERE campaign_id = $1`, id); n != 0 {
57					t.Errorf("%d segment versions saved after a failure", n)
58				}
59				if n := scalar(t, d, `SELECT count(*) FROM campaigns WHERE id = $1 AND version = 1 AND gen_lease_token IS NULL`, id); n != 1 {
60					t.Error("the campaign changed or kept its generation lease")
61				}
62			})
63		}
64	}
65	
66	// R26f, R7d: the same classes in the streamed content step end the stream
67	// with an error event carrying the documented code; no content is saved.
68	func TestEveryLLMFailureClassInTheContentStream(t *testing.T) {
69		cases := []struct{ scenario, code string }{
70			{"sms_too_long", "LLM_OUTPUT_INVALID"},
71			{"refusal", "LLM_REFUSED"},
72			{"stream_error", "LLM_UNAVAILABLE"},
73			{"overloaded", "LLM_UNAVAILABLE"},
74			{"bad_request", "LLM_REQUEST_REJECTED"},
75			{"billing", "LLM_REQUEST_REJECTED"},
76			{"slow_thinking", "LLM_TIMEOUT"},
77		}
78		for _, c := range cases {
79			t.Run(c.scenario, func(t *testing.T) {
80				t.Parallel()
81				d := testdb.Seeded(t)
82				s := startWith(t, d, testkit.Options{SlowDelay: 5 * time.Second,
83					Stream: llm.StreamTimers{FirstActivity: 300 * time.Millisecond, Idle: 300 * time.Millisecond, Total: time.Second}})
84				id := s.withSegment(sampleBrief + " [mock:" + c.scenario + "]")
85				r, events := s.streamContent(id, `"2"`)
86				if r.status != 200 || len(events) == 0 {
87					t.Fatalf("stream: %d %s", r.status, r.raw)
88				}
89				e := last(t, events)
90				if e.name != "error" || e.data["code"] != c.code {
91					t.Fatalf("last event %s %v, want error %s", e.name, e.data, c.code)
92				}
93				if n := contentVersions(t, d, id); n != 0 {
94					t.Errorf("%d content versions saved after a failure", n)
95				}
96			})
97		}
98	}
99	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/testkit/stack.go"
}
```

#### Araç sonucu

```
1	package testkit
2	
3	import (
4		"context"
5		"io"
6		"log/slog"
7		"net"
8		"net/http"
9		"net/http/httptest"
10		"testing"
11		"time"
12	
13		"github.com/jackc/pgx/v5/pgxpool"
14	
15		"scc/internal/api"
16		"scc/internal/campaign"
17		"scc/internal/httpx"
18		"scc/internal/llm"
19		"scc/internal/llmprovider"
20		"scc/internal/mockllm"
21	)
22	
23	// Options configure the in-process stack. Zero values mean: scenario "ok",
24	// fallback off, the mock key, test-sized timeouts and a 10 ms backoff.
25	type Options struct {
26		Scenario    string
27		Fallback    bool
28		APIKey      string
29		CallTimeout time.Duration
30		StepTimeout time.Duration
31		SlowDelay   time.Duration
32		// ChunkDelay is mock-llm's pause between streamed chunks (default 2 ms).
33		ChunkDelay time.Duration
34		// Stream bounds streamed calls; zero values mean test-sized timers.
35		Stream llm.StreamTimers
36		// SMSFooter is the SMS footer of the stack (Y25).
37		SMSFooter string
38		// OnRequest sees every body that reaches mock-llm.
39		OnRequest func(body []byte)
40		// Log is the api's logger (default: discard).
41		Log *slog.Logger
42		// LLMRatePerMinute limits each client's LLM requests (R36g); 0: no limit.
43		LLMRatePerMinute int
44		// Shutdown, when set, serves the api the way cmd/scc does (httpx.Serve)
45		// instead of httptest; cancelling it starts the graceful shutdown.
46		Shutdown context.Context
47	}
48	
49	// TestUnsubscribeKey is the unsubscribe key of the test stack.
50	const TestUnsubscribeKey = "test-only-unsubscribe-key"
51	
52	// Stack is the api and mock-llm, each on its own httptest server, wired the
53	// way compose wires them (R44). Later milestones add the worker and the
54	// mock provider.
55	type Stack struct {
56		URL        string // api
57		MockLLMURL string
58		DB         *pgxpool.Pool
59	}
60	
61	// Discard is a logger that drops everything.
62	func Discard() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }
63	
64	// StartMockLLM starts mock-llm and returns its base URL.
65	func StartMockLLM(t testing.TB, o Options) string {
66		t.Helper()
67		scenario := o.Scenario
68		if scenario == "" {
69			scenario = "ok"
70		}
71		chunk := o.ChunkDelay
72		if chunk == 0 {
73			chunk = 2 * time.Millisecond
74		}
75		srv := httptest.NewServer(mockllm.NewHandler(mockllm.Deps{
76			Log: Discard(), Scenario: scenario, SlowDelay: o.SlowDelay, ChunkDelay: chunk, OnRequest: o.OnRequest,
77		}))
78		t.Cleanup(srv.Close)
79		return srv.URL
80	}
81	
82	// NewRunner returns a runner that talks to the mock at baseURL through the
83	// real SDK.
84	func NewRunner(baseURL string, o Options) *llm.Runner {
85		key := o.APIKey
86		if key == "" {
87			key = llm.MockAPIKey
88		}
89		call, step := o.CallTimeout, o.StepTimeout
90		if call == 0 {
91			call = 5 * time.Second
92		}
93		if step == 0 {
94			step = 20 * time.Second
95		}
96		timers := o.Stream
97		if timers == (llm.StreamTimers{}) {
98			timers = llm.StreamTimers{FirstActivity: 3 * time.Second, Idle: 3 * time.Second, Total: 15 * time.Second}
99		}
100		return llm.NewRunner(llm.Config{
101			Client:      llm.NewClient(llm.ClientConfig{BaseURL: baseURL, APIKey: key}),
102			Provider:    string(llmprovider.Mock),
103			Model:       "claude-opus-5-5",
104			Effort:      "low",
105			Fallback:    o.Fallback,
106			CallTimeout: call,
107			StepTimeout: step,
108			Stream:      timers,
109			Backoff:     func(int) time.Duration { return 10 * time.Millisecond },
110		})
111	}
112	
113	// StartStack starts mock-llm and the api over pool.
114	func StartStack(t testing.TB, pool *pgxpool.Pool, o Options) Stack {
115		t.Helper()
116		llmURL := StartMockLLM(t, o)
117		log := o.Log
118		if log == nil {
119			log = Discard()
120		}
121		h := api.NewHandler(api.Deps{
122			Log:    log,
123			DB:     pool,
124			LLM:    llmprovider.Resolution{Provider: llmprovider.Mock, Reason: llmprovider.ReasonNoAPIKey},
125			Runner: NewRunner(llmURL, o),
126			Messages: campaign.MessageConfig{
127				SMSFooter: o.SMSFooter, PublicBaseURL: "http://127.0.0.1:8088", UnsubscribeKey: TestUnsubscribeKey,
128			},
129			LiveInterval:     20 * time.Millisecond,
130			SendRate:         90,
131			LLMRatePerMinute: o.LLMRatePerMinute,
132		})
133		if o.Shutdown != nil {
134			return Stack{URL: serve(t, o.Shutdown, h), MockLLMURL: llmURL, DB: pool}
135		}
136		srv := httptest.NewServer(h)
137		t.Cleanup(srv.Close)
138		return Stack{URL: srv.URL, MockLLMURL: llmURL, DB: pool}
139	}
140	
141	// serve runs h under httpx.Serve until shutdown ends (or the test does) and
142	// returns its base URL.
143	func serve(t testing.TB, shutdown context.Context, h http.Handler) string {
144		t.Helper()
145		ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
146		if err != nil {
147			t.Fatal(err)
148		}
149		ctx, cancel := context.WithCancel(shutdown)
150		done := make(chan error, 1)
151		go func() { done <- httpx.Serve(ctx, httpx.NewServer(h), ln, Discard(), 5*time.Second) }()
152		t.Cleanup(func() {
153			cancel()
154			if err := <-done; err != nil {
155				t.Errorf("serve: %v", err)
156			}
157		})
158		return "http://" + ln.Addr().String()
159	}
160	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/cmd/scc/main.go"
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
106		}, SendRate: sendRate, LLMRatePerMinute: llmRate}), log); err != nil {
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
215	
```

### Araç çağrısı: Grep

```
{
 "pattern": "LLM_RATE_PER_MINUTE|LLM_REFUSAL_FALLBACK",
 "path": "~/Desktop/case_study_claude",
 "output_mode": "content",
 "-n": true,
 "-C": 3
}
```

#### Araç sonucu

```
.env.example-18-# on: a refused request is answered by a fallback model (beta field, never
.env.example-19-# tried against the real API); turn it on only with a key, then run
.env.example-20-# make smoke-live to check that the API accepts it.
.env.example:21:LLM_REFUSAL_FALLBACK=
.env.example-22-# Default mock-llm scenario (default ok). A brief can pick another one with
.env.example-23-# a [mock:<name>] directive, e.g. [mock:invalid_json_once]; see README.
.env.example-24-MOCK_LLM_SCENARIO=
--
.env.example-40-SEND_RATE_PER_SECOND=
.env.example-41-# LLM generations (audience or content) one client may start per minute
.env.example-42-# (default 10; 0: no limit).
.env.example:43:LLM_RATE_PER_MINUTE=
.env.example-44-
.env.example-45-# --- Mock provider ---
.env.example-46-# Injected faults in percent: 5xx (default 5), 429 with Retry-After (default 3)
--
DECISIONS.md-274-- **Revizyon (2026-11-29, bağımsız inceleme):** Adım başına çağrı bütçesi eklendi; önceki hâliyle retry'lar ve onarımlar çarpılınca en kötü durumda 9 çağrı yapılabiliyordu (B14).
DECISIONS.md-275-- **Revizyon (2026-11-30, Faz 4):** Uygulamada kesinleşenler; ayrıntı D20 ve D21'de.
DECISIONS.md-276-  - Go SDK v2 structured outputs'u destekliyor (M0'daki sözleşme testi, `TestClientWireContract`); şemayı prompt'a koyma yedeğine gerek kalmadı.
DECISIONS.md:277:  - Sunucu tarafı refusal fallback'i ertelenmedi: Faz 4 planının 3. kararıyla açıktı (`LLM_REFUSAL_FALLBACK=on`, beta `server-side-fallback-2026-07-01`); Faz 5'te varsayılanı kapalı oldu (D20 revizyonu). Çağrılar SDK'nın beta ad alanından yapılır; fallback kapalıyken beta alanı ve başlığı gönderilmez.
DECISIONS.md-278-  - Zaman aşımları: çağrı 30 sn, adım 100 sn; üretim kirası 120 sn.
DECISIONS.md-279-- **İlgili:** R7, R24, R25, R26, R27, R28, R29, R30, R32, Y12, Y13, Y21.
DECISIONS.md-280-- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).
--
DECISIONS.md-730-| İstemci | `option.WithoutEnvironmentDefaults()`: base URL ve key yalnızca `internal/config`'ten gelir. SDK retry'ı kapalı (`WithMaxRetries(0)`); istek ve yanıt dökümleri kullanılmaz | SDK varsayılanları | `ANTHROPIC_*` değişkenleri ve profil dosyaları isteği sessizce değiştiremez. Retry'lar çarpılmaz. Dökümler key başlığını içerir |
DECISIONS.md-731-| İstek | SDK'nın beta ad alanı (`client.Beta.Messages.New`): `output_config.format` ile JSON Schema, `output_config.effort`; refusal fallback açıksa `fallbacks: "default"` ve beta başlığı. `thinking`, sampling parametreleri, prefill ve `tool_choice` gönderilmez | Kararlı ad alanı ve JSON'u prompt'ta istemek | Fallback yalnızca beta'da. Şema uyumunu API zorlar; backend yine de doğrular. claude-opus-5-5'te bu parametreler 400 döner |
DECISIONS.md-732-| Effort ve `max_tokens` | `LLM_EFFORT=low`; segment için `max_tokens` 16.000 (düşünme de bu bütçeden düşer) | `medium` (modelin varsayılanı) | İş basit; gecikme önemli. Gerçek modelde ölçülemedi |
DECISIONS.md:733:| Refusal fallback | Açık (Faz 5'te varsayılanı kapalıya çevrildi; aşağıdaki revizyon); `LLM_REFUSAL_FALLBACK=off` kapatır. Yedek modelin çıktısı da aynı doğrulayıcıdan geçer. Yanıtı veren model `llm_calls.served_model`'e, kullanıldığı da `fallback_used`'a yazılır ve arayüzde gösterilir | Kapalı: ret `LLM_REFUSED` ile biter | Gerçek modeldeki ret kullanıcıya hata yerine yanıt olarak döner. API alanı reddederse her çağrı 400 alır; o zaman değişkenle kapatılır (README) |
DECISIONS.md-734-[Omitted long context line]
DECISIONS.md-735-| Bütçe | Adım başına en fazla 5 çağrı (1 + 2 retry + 2 onarım) | Ayrı bütçeler | D6; `TestCallBudgetIsFive` |
DECISIONS.md-736-| Zaman aşımları | Çağrı 30 sn, adım 100 sn; istemci giderse çağrı iptal edilir | Tek zaman aşımı | Üretim kirası (120 sn) adımdan uzundur: çalışan adım kirasını kaybetmez. Çöken api kampanyayı en geç 120 sn sonra bırakır |
--
DECISIONS.md-743-- **Bedel:** Fallback alanı, yanıtı veren modelin bildirimi ve `usage` ayrıntıları gerçek API'de doğrulanamadı; mock'un `fallback` senaryosu SDK'nın ayrıştırmasını sınar. `retry-after` testi gerçek zamanda en az 1 sn bekler.
DECISIONS.md-744-[Omitted long context line]
DECISIONS.md-745-- **İlgili:** R2, R24–R26, R28, R30, R32, R33d; D5, D6, D13, D21, D23.
DECISIONS.md:746:[Omitted long matching line]
DECISIONS.md-747-- **Durum:** Kabul (2026-11-30; Faz 4 planının 3. ve 6. kararları).
DECISIONS.md-748-
DECISIONS.md-749-## D21 — mock-llm ve api-smoke
--
README.md-29-## LLM ve mock
README.md-30-
README.md-31-- `ANTHROPIC_API_KEY` yoksa mock-llm kullanılır; arayüzdeki rozet etkin sağlayıcıyı gösterir. Mock'a sessiz geçiş yoktur: `LLM_PROVIDER=claude` key olmadan açılmaz.
README.md:32:- Ayarlar: `LLM_MODEL` (varsayılan `claude-opus-5-5`), `LLM_EFFORT` (`low`), `LLM_REFUSAL_FALLBACK` (varsayılan `off`: model isteği reddederse adım `LLM_REFUSED` ile biter; `on`: reddedilen istek sunucu tarafında yedek modelle yanıtlanır). Fallback bir beta alanıdır ve gerçek API'yle hiç denenmedi; key'iniz varsa ancak `make smoke-live` ile denedikten sonra açın.
README.md-33-- **Key ile deneme:** Key'i `.env`'e yazın, `make up`, ardından `make smoke-live`. Örnek brief'in kitle ve içerik adımları gerçek Claude API'siyle koşar. Her çağrının modeli, sonucu, süresi ve token'ları yazılır; kimseye mesaj gönderilmez ve key çıktıda görünmez.
README.md-34-- **Mock senaryoları:** Brief'in sonuna `[mock:<senaryo>]` eklenir (varsayılanı `MOCK_LLM_SCENARIO` belirler); senaryo o kampanyanın her üretiminde tekrarlanır. Tam liste: [docs/api.md](docs/api.md).
README.md-35-  - **Kitle:** `[mock:invalid_json_once]` onarımı, `[mock:rate_limited_once]` `retry-after`'a uyan retry'ı, `[mock:sql_injection]` şehir değerine SQL koyan bir çıktının reddedilmesini, `[mock:uninterpretable]` "yorumlanamadı" yanıtını gösterir.
--
README.md-114-    - gerçek modelin bu prompt'larla ürettiği kuralların ve metinlerin kalitesi;
README.md-115-    - gecikme ve token sayıları;
README.md-116-    - sunucu tarafı refusal fallback'inin beta alanını API'nin kabul edip etmediği. Bu yüzden fallback varsayılan olarak kapalı.
README.md:117:  - **Key'i olan nasıl dener:** Key'i `.env`'e yazın, `make up`, sonra `make smoke-live`. Komut kitle ve içerik adımlarını gerçek API'yle koşar ve her çağrıyı raporlar. Fallback'i denemek için `LLM_REFUSAL_FALLBACK=on` ile `make up` ve yeniden `make smoke-live`. API alanı reddederse `LLM_REQUEST_REJECTED` görünür; o zaman ayarı `off`'a geri alın.
README.md-118-- **Test ortamında sağlayıcı veritabanımızı paylaşır:** Mock sağlayıcı anahtar deposunu ve istek kaydını bizimle aynı Postgres'te (ayrı şemada) tutar. `make chaos`'un db-down adımında veritabanı durunca sağlayıcı da isteklerini kaydedemez; bu yüzden o adımda istek sayısı karşılaştırılmaz. Gerçek bir SMS/e-posta sağlayıcısı bizim veritabanımızdan bağımsızdır.
README.md-119-
README.md-120-## Komutlar
--
backend/cmd/scc/main.go-94-		log.Error("SEND_RATE_PER_SECOND must be a number from 1 to 100")
backend/cmd/scc/main.go-95-		return 1
backend/cmd/scc/main.go-96-	}
backend/cmd/scc/main.go:97:	llmRate, err := strconv.Atoi(env.String("LLM_RATE_PER_MINUTE"))
backend/cmd/scc/main.go-98-	if err != nil || llmRate < 0 || llmRate > 1000 {
backend/cmd/scc/main.go:99:		log.Error("LLM_RATE_PER_MINUTE must be a number from 0 (no limit) to 1000")
backend/cmd/scc/main.go-100-		return 1
backend/cmd/scc/main.go-101-	}
backend/cmd/scc/main.go-102-	if err := httpx.ListenAndServe(ctx, ":8080", api.NewHandler(api.Deps{Log: log, DB: pool, LLM: res, Runner: runner, Messages: campaign.MessageConfig{
--
backend/cmd/scc/main.go-117-	if !slices.Contains([]string{"low", "medium", "high", "xhigh", "max"}, effort) {
backend/cmd/scc/main.go-118-		return nil, fmt.Errorf("invalid LLM_EFFORT %q: want low, medium, high, xhigh or max", effort)
backend/cmd/scc/main.go-119-	}
backend/cmd/scc/main.go:120:	fallback := env.String("LLM_REFUSAL_FALLBACK")
backend/cmd/scc/main.go-121-	if fallback != "on" && fallback != "off" {
backend/cmd/scc/main.go:122:		return nil, fmt.Errorf("invalid LLM_REFUSAL_FALLBACK %q: want on or off", fallback)
backend/cmd/scc/main.go-123-	}
backend/cmd/scc/main.go-124-	cfg := llm.ClientConfig{BaseURL: llm.MockBaseURL, APIKey: llm.MockAPIKey}
backend/cmd/scc/main.go-125-	if res.Provider == llmprovider.Claude {
--
backend/internal/api/api.go-39-	// one when nil (R22).
backend/internal/api/api.go-40-	Registry *prometheus.Registry
backend/internal/api/api.go-41-	// LLMRatePerMinute limits each client's LLM generations (R36g,
backend/internal/api/api.go:42:	// LLM_RATE_PER_MINUTE); 0: no limit.
backend/internal/api/api.go-43-	LLMRatePerMinute int
backend/internal/api/api.go-44-}
backend/internal/api/api.go-45-
--
backend/internal/config/config.go-52-	{Name: "ANTHROPIC_API_KEY", Default: "", Secret: true, Services: []Service{API}, Description: "Claude API key; empty means the mock LLM is used."},
backend/internal/config/config.go-53-	{Name: "LLM_MODEL", Default: "claude-opus-5-5", Services: []Service{API}, Description: "Claude model id (R28c)."},
backend/internal/config/config.go-54-	{Name: "LLM_EFFORT", Default: "low", Services: []Service{API}, Description: "Effort sent with every LLM request: low, medium, high, xhigh or max."},
backend/internal/config/config.go:55:	{Name: "LLM_REFUSAL_FALLBACK", Default: "off", Services: []Service{API}, Description: "off: a refusal ends the step; on: a refused request is answered by a fallback model (beta field, never tried against the real API; turn on only with a key and make smoke-live)."},
backend/internal/config/config.go-56-	{Name: "MOCK_LLM_SCENARIO", Default: "ok", Services: []Service{MockLLM}, Description: "Default mock-llm scenario; a brief can pick another with [mock:<name>]."},
backend/internal/config/config.go-57-	{Name: "MOCK_LLM_CHUNK_DELAY_MS", Default: "80", Services: []Service{MockLLM}, Description: "Delay between the streamed chunks of mock-llm, in milliseconds."},
backend/internal/config/config.go-58-	{Name: "SMS_FOOTER", Default: "", Services: []Service{API}, Description: "Fixed SMS footer (e.g. an opt-out text); it counts toward the 160 limit (Y25)."},
backend/internal/config/config.go-59-	{Name: "PUBLIC_BASE_URL", Default: "http://127.0.0.1:8088", Services: []Service{API, Worker}, Description: "Base URL of the links in messages (the unsubscribe page, D15)."},
backend/internal/config/config.go-60-	{Name: "UNSUBSCRIBE_HMAC_KEY", Default: "demo-only-unsubscribe-key", Secret: true, Services: []Service{API, Worker}, Description: "Key of the unsubscribe link tokens: HMAC of the message id (D15)."},
backend/internal/config/config.go-61-	{Name: "SEND_RATE_PER_SECOND", Default: "90", Services: []Service{API, Worker}, Description: "Messages per second per channel the worker sends at most (D2, R15d); 1 to 100."},
backend/internal/config/config.go:62:	{Name: "LLM_RATE_PER_MINUTE", Default: "10", Services: []Service{API}, Description: "LLM generations (audience or content) one client may start per minute (R36g); 0: no limit."},
backend/internal/config/config.go-63-	{Name: "MOCK_PROVIDER_5XX_PERCENT", Default: "5", Services: []Service{MockProvider}, Description: "Share of requests the mock provider answers with 503, in percent (R18f)."},
backend/internal/config/config.go-64-	{Name: "MOCK_PROVIDER_429_PERCENT", Default: "3", Services: []Service{MockProvider}, Description: "Share of requests the mock provider answers with an injected 429 and Retry-After, in percent (R18f)."},
backend/internal/config/config.go-65-	{Name: "MOCK_PROVIDER_TIMEOUT_PERCENT", Default: "1", Services: []Service{MockProvider}, Description: "Share of requests the mock provider accepts but answers too late, in percent (R18f)."},
--
backend/internal/config/config_test.go-91-// LLM call would fail. It is off unless someone with a key turns it on.
backend/internal/config/config_test.go-92-func TestRefusalFallbackIsOffByDefault(t *testing.T) {
backend/internal/config/config_test.go-93-	for _, v := range Registry() {
backend/internal/config/config_test.go:94:		if v.Name == "LLM_REFUSAL_FALLBACK" {
backend/internal/config/config_test.go-95-			if v.Default != "off" {
backend/internal/config/config_test.go:96:				t.Fatalf("LLM_REFUSAL_FALLBACK defaults to %q, want off", v.Default)
backend/internal/config/config_test.go-97-			}
backend/internal/config/config_test.go-98-			return
backend/internal/config/config_test.go-99-		}
backend/internal/config/config_test.go-100-	}
backend/internal/config/config_test.go:101:	t.Fatal("LLM_REFUSAL_FALLBACK is not registered")
backend/internal/config/config_test.go-102-}
--
backend/internal/llm/client.go-70-	User   string
backend/internal/llm/client.go-71-	Schema map[string]any
backend/internal/llm/client.go-72-	// Fallback opts into the server-side refusal fallback (decision 3 of the
backend/internal/llm/client.go:73:	// phase 4 plan; LLM_REFUSAL_FALLBACK).
backend/internal/llm/client.go-74-	Fallback bool
backend/internal/llm/client.go-75-}
backend/internal/llm/client.go-76-
--
compose.yaml-106-      LLM_PROVIDER: ${LLM_PROVIDER:-auto}
compose.yaml-107-      LLM_MODEL: ${LLM_MODEL:-claude-opus-5-5}
compose.yaml-108-      LLM_EFFORT: ${LLM_EFFORT:-low}
compose.yaml:109:      LLM_REFUSAL_FALLBACK: ${LLM_REFUSAL_FALLBACK:-off}
compose.yaml-110-      SMS_FOOTER: ${SMS_FOOTER:-}
compose.yaml-111-      PUBLIC_BASE_URL: ${PUBLIC_BASE_URL:-http://127.0.0.1:8088}
compose.yaml-112-      UNSUBSCRIBE_HMAC_KEY: ${UNSUBSCRIBE_HMAC_KEY:-demo-only-unsubscribe-key}
compose.yaml-113-      SEND_RATE_PER_SECOND: ${SEND_RATE_PER_SECOND:-90}
compose.yaml:114:      LLM_RATE_PER_MINUTE: ${LLM_RATE_PER_MINUTE:-10}
compose.yaml-115-      ANTHROPIC_API_KEY: ${ANTHROPIC_API_KEY:-}
compose.yaml-116-      LOG_LEVEL: ${LOG_LEVEL:-info}
compose.yaml-117-    depends_on:
--
docs/api.md-396-| `LLM_TIMEOUT` | 504 | Çağrının ya da adımın süresi doldu |
docs/api.md-397-| `LLM_REQUEST_REJECTED` | 502 | LLM API'si isteği reddetti (400, 402, 403, 404 ve diğer kalıcı durumlar); yeniden denenmez |
docs/api.md-398-| `LLM_AUTH_FAILED` | 502 | LLM API anahtarı geçersiz (401); yeniden denenmez |
docs/api.md:399:| `RATE_LIMITED` | 429 | Bu istemci dakikada `LLM_RATE_PER_MINUTE`'tan (10) fazla üretim başlattı (kitle ya da içerik); `Retry-After` başlığı ve `params.retry_after` (sn) beklemeyi söyler (R36g) |
docs/api.md-400-| `CONTENT_INVALID` | 422 | İçerik doğrulamadan geçmedi (`errors[]`) |
docs/api.md-401-| `SEGMENT_REQUIRED` | 409 | Önce kitle gerekir: içerik üretimi, elle içerik, önizleme ve onay için |
docs/api.md-402-| `CONTENT_REQUIRED` | 409 | Önce içerik gerekir: önizleme ve onay için |
--
scripts/smoke-live.sh-84-
scripts/smoke-live.sh-85-if [ "$fail" != 0 ]; then
scripts/smoke-live.sh-86-	echo "smoke-live: FAILED. LLM_REQUEST_REJECTED means the API refused a request field;"
scripts/smoke-live.sh:87:	echo "if LLM_REFUSAL_FALLBACK=on, set it back to off (the default) and try again."
scripts/smoke-live.sh-88-	exit 1
scripts/smoke-live.sh-89-fi
scripts/smoke-live.sh-90-echo "smoke-live: passed"
```

### Araç çağrısı: Grep

```
{
 "pattern": "X-Real-IP|R36g|GCRA|istemci başı|istemci başına",
 "path": "~/Desktop/case_study_claude/DECISIONS.md",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
16:| D2 | Global 100/sn | Postgres'te kanal başına GCRA satırı, 90/sn | Kabul |
52:  - **B — Postgres + Redis:** Kuyruk (Stream), hız sınırı (Lua GCRA) ve pub/sub Redis'te; Postgres'ten Redis'e outbox ve aktarıcı.
99:  - (a) Postgres'te kanal başına patlamasız GCRA satırı;
101:  - (c) Redis'te GCRA;
367:  - **Zaman kaynağı:** Zamana bağlı her karar (kira, backoff, `Retry-After`, GCRA, mock rezervasyonu) tek bir SQL fonksiyonundan okunur: `app_now()`.
523:| İmajlar | Çok aşamalı build; sürümü sabit, çok mimarili temel imajlar; root olmayan kullanıcı; exec biçiminde entrypoint | — | R35a, R36g, R42a |
```

### Araç çağrısı: Grep

```
{
 "pattern": "X-Real-IP|R36g|RATE_LIMITED|llm-calls",
 "path": "~/Desktop/case_study_claude/docs",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
docs/api.md:240:### `GET /api/campaigns/{id}/llm-calls`
docs/api.md:399:| `RATE_LIMITED` | 429 | Bu istemci dakikada `LLM_RATE_PER_MINUTE`'tan (10) fazla üretim başlattı (kitle ya da içerik); `Retry-After` başlığı ve `params.retry_after` (sn) beklemeyi söyler (R36g) |
docs/architecture.md:528:| Pahalı LLM çağrılarının kötüye kullanımı | Kampanya başına tek üretim kirası; adım başına en fazla 5 çağrı; istemci başına hız sınırı bonus (R36g) | R33d |
docs/requirements.md:200:  6. Diğerleri: R57, R58, R60, R37b–c, R32d, R36g, R8e.
```

### Araç çağrısı: Grep

```
{
 "pattern": "^## D|LLM_RATE|hız sınırı|RATE_LIMITED",
 "path": "~/Desktop/case_study_claude/DECISIONS.md",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
44:## D0 — Mimari seçeneği
51:  - **A — Postgres merkezli:** Veri, kuyruk, hız sınırı ve koordinasyon Postgres'te.
52:  - **B — Postgres + Redis:** Kuyruk (Stream), hız sınırı (Lua GCRA) ve pub/sub Redis'te; Postgres'ten Redis'e outbox ve aktarıcı.
65:## D1 — Kuyruk
95:## D2 — Kanal başına global 100/sn (birden çok worker olsa bile)
127:[Omitted long matching line]
132:## D3 — Çift gönderimin önlenmesi
162:## D4 — Retry'ın uygulanması
200:## D5 — Segment kuralının temsili
241:## D6 — LLM çağrı akışı, streaming ve mock/Claude geçişi
282:## D7 — Canlı güncelleme
309:## D8 — Kampanya ve mesaj durum makineleri
351:## D9 — `make test` nerede koşar
384:## D10 — Uygulama içi yetki kapsamı
410:## D11 — Seed'deki kullanıcı alanları
443:## D12 — Gönderim durumunun anlamı
465:## D13 — Tekrarlanan istekler ve eşzamanlı düzenleme
510:## D14 — Teknoloji yığını
551:## D15 — Faz 1'den kalan noktalar
561:| Eşikler | R satırlarındaki öneriler aynen kabul (zaman aşımları, retry, kira, limitler); hız sınırı 90/sn (D2); adım başına ≤ 5 LLM çağrısı (D6); çökme sınırı 5 (D1) | — |
573:## D16 — Çalışma zamanı sınırları: portlar, ağlar, veritabanı rolleri ve secret'lar
625:## D17 — Faz 3 iskeleti: imajlar, araçlar, seed ve test düzeni
671:## D18 — Gizli bilgi korumaları ve CI
703:## D19 — API sözleşmesi ve istek kapısı
723:## D20 — LLM istemcisi ve çalıştırma döngüsü
749:## D21 — mock-llm ve api-smoke
777:## D22 — İçerik ve doğruluk kontrolleri
803:## D23 — Akışlı içerik üretimi
822:## D24 — Gönderim hattı, dashboard'daki iki hız ve iki kontrol
824:- **Bağlam:** Kullanıcı isteği: hız sınırı arayüzde görünsün; gönderim bitince dashboard'daki "gönderildi" sayısı mock sağlayıcının kabul ettikleriyle aynı olsun; sağlayıcının kendi "çok hızlı" 429'u hiç gelmesin ve bilerek ürettiği rastgele 429'lar bu sayıya karışmasın. Örnek brief yaklaşık 400 mesajla birkaç saniyede bittiği için hız sınırı onunla görünmez.
831:| Demo brief | "Türkçe konuşan ve son 6 ayda alışveriş yapan kullanıcılara SMS ve e-posta ile %10 indirim duyurusu gönder." 2.405 kişi; SMS 1.607 ve e-posta 1.788 mesaj; uyarı yok. Hız sınırında yaklaşık 22 sn, son tekrarlarla birlikte yaklaşık 35 sn | "Türkçe konuşan kullanıcılara …": yaklaşık 6.300 mesaj, hız sınırında yaklaşık 37 sn, geniş kitle uyarısı | Uyarısız akış ve kısa koşu; 22 sn hız sınırını görmeye yeter |
859:## D25 — Gözlem: metrics ve loglar
881:## D26 — Dayanıklılık testleri: çökme ve kesinti
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 671,
 "limit": 90
}
```

#### Araç sonucu

```
671	## D18 — Gizli bilgi korumaları ve CI
672	
673	- **Bağlam:** `ai-sessions/` altındaki oturum kayıtları paylaşılacak (R50). Claude'un okuduğu ya da ekrana bastığı her şey bu kayıtlara girer; API key ne kayıtlara ne repoya girmeli (R51b). CI her push ve PR'da lint, test ve smoke testi koşmalı (R55). Kullanıcı isteği (2026-11-29): `.env` için Read/Edit deny kuralı; `.env` okuyan ya da `git commit --no-verify` ile pre-commit taramasını atlayan Bash komutlarını durduran bir PreToolUse hook'u; gitleaks pre-commit taraması (`ai-sessions/` dahil); GitHub Actions CI. Sözdizimi Claude Code dokümanından ve yayımlanmış ayar şemasından doğrulandı.
674	- **Seçenekler:**
675	  - (a) Katmanlı koruma: izin kuralları + bash-guard hook'u + commit-gate + git pre-commit hook'unda gitleaks (sabit Docker imajı) + CI.
676	  - (b) İzin kuralları ve pre-commit framework'ünün (pre-commit.com) gitleaks hook'u.
677	  - (c) Claude Code sandbox'ı: Bash komutlarında işletim sistemi düzeyinde okuma yasağı.
678	- **Karar:** (a).
679	  - İzin kuralları `Read(//**/.env)` ve `Edit(//**/.env)`. Dokümana göre `./path` oturumun o anki dizinine göre çözülür; bu oturumda dizin `backend/`'e kaydığında `./.env` kökü kapsamazdı. `Write(path)` kuralları eşleşmez; `Read` deny kuralı Write'ı da kapsar.
680	  - Hook'lar exec biçiminde (`command` + `args`) ve `onFailure: block`. Hook çökerse ya da zaman aşımına uğrarsa komut engellenir (Claude Code 2.1.295+; ortamdaki sürüm 2.1.330).
681	  - bash-guard her Bash komutunda çalışır; komutu kabuk gibi ayrıştırır (tırnaklar, `;`, `&&`, `$(...)`, `sh -c`) ve dört grup komutu engeller: `.env` okuma, kökten özyinelemeli arama, `.env` değerlerini basma, pre-commit taramasını atlama ya da kapatma.
682	  - gitleaks v8.30.1, index digest'iyle sabit; container `--network none` koşar, bulgular maskelenir. Pre-commit staged hâlleri ve her commit'te `ai-sessions/`'ın tamamını tarar. `make secrets-scan` git geçmişini ve commit'lenebilecek bütün dosyaları tarar.
683	  - CI: GitHub Actions, `ubuntu-24.04` (amd64). `actions/checkout` commit SHA'sıyla sabit, token salt okunur, gizli bilgi kullanılmaz. Dört iş: lint (actionlint dahil), `make test`, `make up` + `make smoke`, `make secrets-scan`.
684	- **Gerekçe:**
685	  - Doküman, deny kurallarının dosyayı adlandırmadan okuyan komutları (`grep -r pattern .`) ve dosyayı kendisi açan betikleri kapsamadığını yazıyor; bash-guard bu boşluğu daraltır.
686	  - (b)'deki pre-commit framework'ü host'ta Python ister (Y22) ve `SKIP=gitleaks` ile atlanabilir.
687	  - (c) en güçlü korumadır, ama her komutun çalışma biçimini değiştirir (Docker soketi, ağ izinleri). Ayrı bir karar olarak öneriliyor.
688	  - CI, GitHub runner'ları amd64 olduğu için native amd64 koşusunu da sağlar (R42a).
689	- **Bedel:**
690	  - bash-guard metinde `.env` geçen her komutu engeller; bunların bir kısmı yanlış alarmdır. `.env.example` ve kaçışlı `\.env` serbesttir.
691	  - Her commit Docker ister; Docker kapalıyken commit reddedilir.
692	  - CI imajları her koşuda sıfırdan derler (birkaç dakika).
693	- **Açık:** (c) sandbox önerisi kullanıcının kararını bekliyordu; Faz 5'te kapalı kalmasına karar verildi (aşağıdaki revizyon).
694	- **İlgili:** R27, R28, R41, R48, R50, R51, R55, Y22; D16, D17.
695	- **Revizyon (2026-12-01, Faz 5): imaj taraması (R36a) ve sandbox kararı.**
696	  - **Tarama:** `make image-scan` ve CI'daki `image scan` işi, yığının imajlarını Trivy 0.76.2 (digest'le sabit) ile tarar: compose'un derlediği backend ve web imajları ile sabitlenmiş postgres. İmaj tar'a kaydedilip salt okunur bağlanır; tarayıcıya Docker soketi verilmez. Düzeltmesi olan CRITICAL bulgu kırmızıdır, HIGH bulgular listelenir. Düzeltmesi olmayanlar atlanır, çünkü taban imaj güncellenene kadar yapılacak bir şey yoktur.
697	  - **İlk koşunun bulguları (2026-12-01):** Kendi Go imajlarımızda (distroless) HIGH ya da CRITICAL yok. web (nginx Alpine) 6 HIGH. postgres 7 HIGH (Alpine paketleri, örneğin libxml2) ve gosu'nun Go kütüphanesinde 25 HIGH ile 1 CRITICAL (CVE-2025-68121, crypto/tls).
698	  - **Kabul edilen istisna:** CVE-2025-68121 `scripts/image-scan/postgres.ignore`'da gerekçesiyle durur. gosu yalnızca kullanıcı değiştirip sunucuyu başlatır, TLS bağlantısı açmaz. Sabitlenmiş digest `postgres:16-alpine`'ın en yenisidir (2026-11-18); daha yeni bir imaj bu gosu'yu yeniden derlemedi. İmaj güncellenince istisna yeniden değerlendirilir.
699	  - **Alternatif (seçilmedi):** Yalnızca rapor; hiç kırmızı olmazdı.
700	  - **(c) Claude Code sandbox'ı (kullanıcı kararı, Faz 5 planının 12. kararı):** Kapalı kalır. Faz 5'in Docker ağırlıklı işiyle (Docker soketi, ağ) çakışır. Katman 1 ve 2'nin metin eşleştirmesi olması bilinen sınır olarak CLAUDE.md'de yazılı.
701	- **Durum:** Kabul (2026-11-29; kullanıcı isteğiyle, Faz 3 içinde).
702	
703	## D19 — API sözleşmesi ve istek kapısı
704	
705	- **Bağlam:** Faz 4'te uçlar, başlıklar, hata zarfı ve canlı akış koda döküldü. Ayrıntılı sözleşme [docs/api.md](docs/api.md)'de.
706	- **Karar ve alternatifler:**
707	
708	| Konu | Karar | Alternatif | Neden |
709	|---|---|---|---|
710	| Sürüm | Yanıtlarda `ETag: "<version>"`; düzenlemeler `If-Match` ister (yoksa 428), eski sürüm 409 ve `current_version` | Sürümü gövdede taşımak | Standart HTTP başlıkları; istemci ve testler sürümü tek yerden okur |
711	| Hata zarfı | `code`, `message`, `params`, `errors[]` (JSON pointer, alan kodu, parametreler) | Yalnızca kod ve mesaj | Arayüz hatayı alanın yanında gösterir; aynı liste onarım isteğine de gider |
712	| Kod kayıt defteri | `internal/apperr` kodları ve HTTP durumlarını tutar; `docs/api.md` ve `web/src/i18n/errors.ts` aynı kodları listeler; `TestErrorCodesDocumented` üçünü karşılaştırır | Kodları handler'larda serbest metin olarak yazmak | Belge, arayüz ve kod birbirinden kaymaz |
713	| İstek doğrulaması | Ham bayt (64 KiB, UTF-8, tek değer, yinelenen anahtar yok, metinlerde U+0000 yok) → JSON Schema → katı çözüm → alan kuralları | Yalnızca Go struct'ına çözmek | Go'nun çözücüsü eksik alanı sıfırlar, yinelenen anahtarda sonuncuyu tutar (D14) |
714	| Yol ve yöntem | Bilinen yolda yanlış yöntem 405 ve `Allow`; bilinmeyen yol JSON 404 | Her ikisine 404 | İstemci hatası ayırt edilir; smoke testi 404'ün Go'dan geldiğini görür |
715	| Liste | Yeniden eskiye, `(created_at, id)` üzerinden opak imleç | Sayfa numarası | Eşzamanlı eklemelerde kayma olmaz |
716	| Kimlikler | Kampanya, sürüm ve çağrı kimlikleri Go'da UUIDv4; mesaj kimliği SQL'de UUIDv5 (D3) | Sequence | Uygulama rolüne sequence yetkisi gerekmez; kimlik istemciye sızdırılabilir bir sıra taşımaz |
717	| Elle kural | `PUT /segment` her geçerli kuralı kabul eder; arayüz yalnızca değer düzeltmeye izin verir (Y7) | Sunucuda da yapısal değişikliği reddetmek | Koruma doğrulayıcıdadır; kısıt arayüzün sadeliği için |
718	
719	- **Revizyon (2026-11-30, M2):** Ham bayt kontrolü metinlerde U+0000'ı da reddeder (`NUL_CHARACTER`); önceden böyle bir brief veritabanında hata verip 500 dönüyordu. Aynı kontrol LLM çıktısına da uygulanır. Brief'in kırpılması iki tarafta aynı kümeyle yapılır (`textx.TrimSpace`, `trimSpace`; ortak vektörler).
720	- **İlgili:** R1, R4, R5, R21, R33, R36, R39, Y7, Y24; D7, D10, D13.
721	- **Durum:** Kabul (2026-11-30; Faz 4 planıyla onaylandı).
722	
723	## D20 — LLM istemcisi ve çalıştırma döngüsü
724	
725	- **Bağlam:** Faz 4 M2'de brief'ten kitle kuralını LLM üretir (key yoksa mock-llm, varsa Claude). Key olmadığı için gerçek API canlı doğrulanamıyor (Risk 1). Bu yüzden istek biçimi testle sabitlenir, mock gerçek API'nin kurallarını uygular (D21) ve her çıktı backend'de doğrulanır (D5).
726	- **Karar ve alternatifler:**
727	
728	| Konu | Karar | Alternatif | Neden |
729	|---|---|---|---|
730	| İstemci | `option.WithoutEnvironmentDefaults()`: base URL ve key yalnızca `internal/config`'ten gelir. SDK retry'ı kapalı (`WithMaxRetries(0)`); istek ve yanıt dökümleri kullanılmaz | SDK varsayılanları | `ANTHROPIC_*` değişkenleri ve profil dosyaları isteği sessizce değiştiremez. Retry'lar çarpılmaz. Dökümler key başlığını içerir |
731	| İstek | SDK'nın beta ad alanı (`client.Beta.Messages.New`): `output_config.format` ile JSON Schema, `output_config.effort`; refusal fallback açıksa `fallbacks: "default"` ve beta başlığı. `thinking`, sampling parametreleri, prefill ve `tool_choice` gönderilmez | Kararlı ad alanı ve JSON'u prompt'ta istemek | Fallback yalnızca beta'da. Şema uyumunu API zorlar; backend yine de doğrular. claude-opus-5-5'te bu parametreler 400 döner |
732	| Effort ve `max_tokens` | `LLM_EFFORT=low`; segment için `max_tokens` 16.000 (düşünme de bu bütçeden düşer) | `medium` (modelin varsayılanı) | İş basit; gecikme önemli. Gerçek modelde ölçülemedi |
733	| Refusal fallback | Açık (Faz 5'te varsayılanı kapalıya çevrildi; aşağıdaki revizyon); `LLM_REFUSAL_FALLBACK=off` kapatır. Yedek modelin çıktısı da aynı doğrulayıcıdan geçer. Yanıtı veren model `llm_calls.served_model`'e, kullanıldığı da `fallback_used`'a yazılır ve arayüzde gösterilir | Kapalı: ret `LLM_REFUSED` ile biter | Gerçek modeldeki ret kullanıcıya hata yerine yanıt olarak döner. API alanı reddederse her çağrı 400 alır; o zaman değişkenle kapatılır (README) |
734	| Hata sınıfları | 408, 409, 429, 5xx (529 dahil) ve bağlantı hataları geçicidir: en fazla 2 retry. Bekleme max(`retry-after`, 1 sn·2ⁿ⁻¹ ±%20), istek içinde bir zamanlayıcıyla. `retry-after` kırpılmaz: tamsayı saniye, HTTP tarihi ya da `retry-after-ms` okunur; geçersiz değer (kesirli, negatif, `inf`) yok sayılır ve geri çekilme uygulanır. Adımın kalan süresine sığmayan `retry-after` adımı bitirir; erken denenmez. 400, 401, 402, 403, 404 ve diğer kalıcı durumlar kesindir, retry yoktur. `refusal` durdurur. `max_tokens` geçersizdir; çıktı tam görünse bile kullanılmaz (`OUTPUT_TRUNCATED`). Doğrulama hatası en fazla 2 onarım alır. `uninterpretable` nihaidir, onarılmaz | SDK'nın retry'ı | Her deneme kaydedilir; bütçe tek yerde tutulur (D6) |
735	| Bütçe | Adım başına en fazla 5 çağrı (1 + 2 retry + 2 onarım) | Ayrı bütçeler | D6; `TestCallBudgetIsFive` |
736	| Zaman aşımları | Çağrı 30 sn, adım 100 sn; istemci giderse çağrı iptal edilir | Tek zaman aşımı | Üretim kirası (120 sn) adımdan uzundur: çalışan adım kirasını kaybetmez. Çöken api kampanyayı en geç 120 sn sonra bırakır |
737	| Onarım | Tek turluk yeni istek: zarfta brief, önceki çıktı ve JSON yollu hatalar; asistan turu geri gönderilmez | Çok turlu konuşma | Prefill yasağı ve düşünme blokları yüzünden çok turlu yapı kırılgan |
738	| Zarf | Kullanıcı mesajı tek JSON nesnesi: `brief`, onarımda `repair` | Serbest metin, etiketler | Brief'teki metin (`</brief>` gibi) prompt'un yapısını bozamaz; alıcı verisi gitmez (R30d) |
739	| Kayıt | Her deneme `llm_calls`'a yazılır, istemci gitse de (`context.WithoutCancel`, 5 sn süre sınırıyla): `run_id`, tür (`initial`, `retry`, `repair`), sonuç, HTTP durumu, yanıtı veren model, doğrulama hataları, ham çıktı (en fazla 64 KiB). U+0000, Postgres saklayamadığı için U+FFFD olarak yazılır. İstek başlıkları ve key kaydedilmez | Yalnız başarılı çağrıyı kaydetmek | R32 denetimi; arayüz deneme sayısını buradan gösterir |
740	| Prompt | `internal/llm/prompts/segment.v1.txt` gömülüdür. Yeni metin yeni dosya ve yeni sürüm demektir; yayımlanmış her prompt'un özeti testte sabittir (`TestPublishedPromptsDoNotChange`) | Kodda sabit metin | Her `llm_calls` satırı gönderildiği metni sürümüyle anar |
741	| Kira ve yazım | Kira tek UPDATE'le alınır (sürüm, düzenlenebilir durum, boş kira). LLM çağrısı transaction dışında yapılır. Sonuç sürüm ve kira token'ıyla tek CAS'la yazılır; başarısızlıkta ya da istemci gidince kira bırakılır (5 sn süre sınırıyla). Kirası dolup başkasına geçen üretim yazamaz | Çağrı boyunca `SELECT … FOR UPDATE` | LLM süresince satır kilidi tutulmaz. Arada yapılan düzenleme kazanır, sonuç atılır (D13) |
742	
743	- **Bedel:** Fallback alanı, yanıtı veren modelin bildirimi ve `usage` ayrıntıları gerçek API'de doğrulanamadı; mock'un `fallback` senaryosu SDK'nın ayrıştırmasını sınar. `retry-after` testi gerçek zamanda en az 1 sn bekler.
744	- **Revizyon (2026-11-30, M3):** Akışlı çağrılar (D23) aynı döngüden geçer: retry, onarım ve beş çağrılık bütçe ortaktır; bir `Observer` metni geldikçe alır. Akışa özgü sonuçlar: akış ortasındaki hata olayı türüne göre sınıflanır (200 durumundan sonra gelir); `message_stop` olmadan kopan akış `stream_incomplete` olur ve yeniden denenir, metni doğrulanmaz; zamanlayıcıların kestiği çağrı `first_event_timeout`, `idle_timeout` ya da `total_timeout` kaydıyla zaman aşımıdır. Akış çağrılarında SDK'ya istek süresi verilmez: gövdenin okunmasını da kısıtlardı.
745	- **İlgili:** R2, R24–R26, R28, R30, R32, R33d; D5, D6, D13, D21, D23.
746	- **Revizyon (2026-12-01, Faz 5, kullanıcı kararı):** Refusal fallback'in varsayılanı `off`. Geliştirme ortamında API key yoktu ve beta alanı gerçek API'yle hiç denenmedi. Değerlendirici kendi key'iyle çalıştırırsa ve API alanı reddederse her LLM çağrısı 400 alır, bütün LLM akışı kırılırdı; bu risk alınmadı. Kapalıyken model reddederse adım `LLM_REFUSED` ile biter (önceki alternatif). Key'i olan `LLM_REFUSAL_FALLBACK=on` ile açar ve `make smoke-live` ile dener; API alanı reddederse çıktı `LLM_REQUEST_REJECTED` gösterir ve ayarı geri almayı söyler. `TestRefusalFallbackIsOffByDefault`. Fallback kodu ve testleri (mock'un `fallback` senaryoları) yerinde kalır.
747	- **Durum:** Kabul (2026-11-30; Faz 4 planının 3. ve 6. kararları).
748	
749	## D21 — mock-llm ve api-smoke
750	
751	- **Bağlam:** Key yokken akış mock-llm ile çalışır (R29), testler ağa çıkmaz (R27b). Mock'un gevşek olması, üretimde 400 alacak bir isteğin testlerde geçmesi demektir.
752	- **Karar ve alternatifler:**
753	
754	| Konu | Karar | Alternatif | Neden |
755	|---|---|---|---|
756	| Wire | Gerçek API'nin yanıt ve hata biçimi (`request-id` dahil); boş düşünme bloğu; yalnızca sabit mock anahtarı kabul edilir, başka her anahtar 401 alır | Süreç içi sahte istemci | Her testte SDK'nın kendi ayrıştırıcısı koşar; gerçek key'in mock'a gitmediği kanıtlanır |
757	| İstek denetimi | Gerçek API'nin 400'leri: sampling parametreleri, prefill, zorunlu `tool_choice`, kapalı ya da bütçeli thinking, desteklenmeyen şema anahtarları, `additionalProperties: false` eksikliği, `type` ya da `properties` yanında `anyOf`, isteğe bağlı ve birleşim tipli parametre sınırları, beta başlığı olmadan `fallbacks`, bilinmeyen alan, eksik `anthropic-version` | Denetimsiz mock | Üretimde reddedilecek istek testte de kırılır (`TestRequestChecksMatchTheRealAPI`) |
758	| Beyin | Brief `textx.FoldKey` ile katlanır; birkaç Türkçe kalıp tanınır: şehir (şemadaki listeden, "dışında" ile `not_in`), "son N gün/hafta/ay", sepet, alışveriş yapan ya da yapmayan, dil, kanal. İfade edilemeyen ölçütler (yaş, cinsiyet, sadakat, doğum günü) `unmapped`'e alıntılanır. Hiçbir ölçüt yoksa `uninterpretable`: "Mock bu brief'i yorumlayamadı" | Sabit yanıt | Örnek brief Y2'deki kuralı birebir verir (R2b); tanımadığı brief'te kural uydurmaz (R29e) |
759	| Senaryolar | Brief'teki `[mock:<ad>]` ya da `MOCK_LLM_SCENARIO`. `_once` senaryoları her üretimin ilk çağrısını bozar, onarımı ya da retry'ı başarılı olur: onarım senaryoları istekteki onarım alanına bakar; retry aynı gövdeyi tekrarladığı için `rate_limited_once` bir gövdenin tek sayılı görülmelerini 429'la yanıtlar. `rate_limited_long` iki dakika sonrasını HTTP tarihiyle bildirir (adıma sığmayan bekleme). Bilinmeyen ad 400 döner | Yalnız env | Değerlendirici onarımı ve hata durumlarını yeniden başlatmadan canlı görür (R29d); yazım hatası sessizce `ok` olmaz |
760	| SQL injection | `sql_injection` şehir değerini `İstanbul'; DROP TABLE users;--` yapar. Doğrulayıcı onu `UNKNOWN_CITY` ile yoluyla reddeder; onarımlar da reddedilir; 422 `LLM_OUTPUT_INVALID`. `sql_injection_once` onarımın çalıştığını gösterir | — | Model çıktısının yalnızca veri olduğunun kanıtı (R30a): `users` sayısı değişmez, sürüm yazılmaz |
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 855,
 "limit": 60
}
```

#### Araç sonucu

```
855	- **Durum:** Kabul (2026-11-30; Faz 4 M4 planının 1–3. kararları; aynı gün M4'te revize edildi).
856	
857	---
858	
859	## D25 — Gözlem: metrics ve loglar
860	
861	- **Bağlam:** R22 ve R32b `/metrics`'i ister. Kullanıcı isteği (Faz 5): metrics'te gönderimin yanında LLM tarafı da görünsün. Y20 Prometheus/Grafana konteyneri dışarıda bırakır. D12 "metrikler yalnızca korunan yazım başarılı olunca artar" der.
862	- **Karar ve alternatifler:**
863	
864	| Konu | Karar | Alternatif | Neden |
865	|---|---|---|---|
866	| Kütüphane | `prometheus/client_golang` (D14); her süreç kendi registry'si, Go çalışma zamanı ve süreç serileri dahil | Elle yazılmış metin formatı | Standart biçim, histogram ve test ayrıştırıcısı hazır |
867	| Olaylar | Worker: deneme (kanal × sonuç), sağlayıcı yanıt kodu (`none`: yanıt yok), retry, bitiş (kanal × durum × neden), slot kaçırma (D2), kira geri alma (S12–S14), deneme süresi. api: LLM çağrısı (adım × tür × sonuç), süre ve ilk olay histogramları, token, doğrulama hatası, fallback, çalıştırma sonucu (`ok` ya da hata kodu), HTTP isteği (rota × kod). Hepsi yazımı commit olduktan sonra artar | Bütün sayılar scrape anında DB'den | Olay sayacı, olayların sayıldığını kanıtlar (R22c testi); DB'den okumak her scrape'te sorgu çalıştırır |
868	| Durum | Worker scrape anında tek sorguyla okur: kanal × durum mesaj sayısı, kuyruk derinliği, en eski bekleyen mesajın yaşı; sorgu başarısızsa `scc_queue_scrape_ok 0` | Süreç içi gauge | Yeniden başlatmadan sonra da doğru; iki worker'da aynı değeri verir (toplanırken `max`) |
869	| Erişim | `GET /metrics` iç ağda, kapının dışında, nginx'te yok; `make metrics` iki servisin `scc_` satırlarını `probe` ile basar | nginx'te `/metrics` | Gözlem ucu ürün kapısından geçmez (D16) |
870	| Loglar (R38b) | api'de istek sırasında yazılan her satırda `request_id` (nginx'in `X-Request-ID`'si ya da yenisi). Worker satırları kanal ve ilgili `campaign_id`/`message_id` taşır; worker'da istek olmadığı için `request_id` yoktur | Worker'da yapay bir istek kimliği | Kimlik bir isteği izlemek içindir; worker'daki iş kampanya ve mesajla izlenir |
871	| `first_event_ms` (R32a) | Akışlı çağrının ilk baytına kadarki süre yazılır; akışsız çağrıda NULL | — | Sütun vardı ama hiç yazılmıyordu (Faz 5 keşfi) |
872	
873	- **Bedel:** Süreç sayaçları yeniden başlatmada sıfırlanır (Prometheus bunu `rate()` ile karşılar); süreç ölünce sayaçları görünmez, durum gauge'ları kalan worker'dan okunur.
874	- **Doğrulama:** `TestWorkerMetricsMatchTheDatabase`, `TestLLMMetricsMatchTheCallRecords`, `TestFailedRunsAreCountedByCode`, `TestEveryRequestLogLineCarriesTheRequestID`, `TestTheAPIKeyNeverLeaves`. Web derlemesi çıktıda key deseni bulursa başarısız olur (R28d).
875	- **İlgili:** R22, R28d, R32, R38; D12, D14, D16, Y20.
876	- **Revizyon (2026-12-01, Faz 5, R32d, planın 1. kararı):** Kampanya sayfasında "AI kayıtları" bölümü. `GET /api/campaigns/{id}/llm-calls` kampanyanın kayıtlı model çağrılarını verir: adım, deneme, tür, sonuç, model (yedek modelle yanıtlandıysa ikisi), süre, ilk veri, token'lar, doğrulama hataları ve ham çıktı. Bölüm açılınca yüklenir. Doğrulama hataları Türkçe alan metinleriyle, ham çıktı yalnızca metin olarak gösterilir (R30b). Alternatif (seçilmedi): yalnızca "N denemede üretildi" satırı; onarımda neyin düzeltildiği görünmezdi. Testler: `TestTheCampaignListsItsLLMCalls`, `llm-calls.spec`.
877	- **Durum:** Kabul (2026-12-01; Faz 5 planının 5. kararı).
878	
879	---
880	
881	## D26 — Dayanıklılık testleri: çökme ve kesinti
882	
883	- **Bağlam:** R35, R45, R14c, R16c, R17f–g. Faz 4'te testlerdeki her "çökme" ya SQL'le kuruluyordu ya da düzgün kapanıştı; hiçbir test bir süreci öldürmüyor ya da bağlantı kesmiyordu. architecture §10 "test adları S kimliğini taşır" diyordu, ama hiçbiri taşımıyordu.
884	- **Karar ve alternatifler:**
885	
886	| Konu | Karar | Alternatif | Neden |
887	|---|---|---|---|
888	| Kesinti | testkit'te kesilebilir TCP proxy: `Cut` dinleyiciyi ve açık bağlantıları kapatır (yeni bağlantı reddedilir), `Restore` aynı adreste yeniden açar. `FullOptions.Proxied` api'nin veritabanını, her worker'ın veritabanını ve sağlayıcı bağlantısını ayrı proxy'lerden geçirir | Postgres'i ya da mock'u durdurmak | Test veritabanı paylaşılır; proxy kesintiyi tek bir sürece ve tek bir teste sınırlar |
889	| Çökme | `Worker.Crash`: proxy'ler kalıcı olarak kapanır, ardından bağlam iptal edilir; kiralar bırakılmaz. O andan sonra worker'ın hiçbir yazımı ya da isteği yerine ulaşmaz (kill -9'un sınırlardaki etkisi). Yeni worker `StartWorker` ile başlar; api `RestartAPI` ile yeniden başlar | Worker'ı alt süreç olarak çalıştırıp öldürmek | Alt süreç test veritabanına ve süreç içi mock'a bağlanamaz; gerçek kill -9 `make chaos`'ta (compose) gösterilir |
890	| Süreler | Kira 4 sn, sağlayıcı zaman aşımı 1 sn, backoff tabanı 100 ms; oranlar compose'unkiyle aynı. Saat kararları DB saatinde, testler saati ileri alabilir | Gerçek 30 sn'lik kira | `make test` 5 dk sınırında kalır |
891	| S kimlikleri | Test fonksiyonunun yorumunun ilk etiketi (`// S13, R16c: …`, aralıklar dahil); `TestEveryScenarioHasATest` §10'daki her kimliği arar | Test adında S kimliği | Ad senaryoyu sözle anlatır (R45); etiket kimliği taşır |
892	| DB kesintisinde API | Kurulamayan ya da sorgu sırasında kopan bağlantı 503 `UNAVAILABLE` olur; önceden kopan bağlantı 500 dönüyordu | — | R35e |
893	
894	- **Kanıt:** `TestWorkerDiesBeforeTheRequest` (S12, S22), `TestWorkerDiesBeforeTheResponse` (S13), `TestWorkerDiesBeforeWritingTheResult` (S14, R38b), `TestCrashAndRestartInTheMiddleOfALargeSend` (R35c, 3.000'i aşkın mesaj), `TestProviderOutageIsRetried` (R35d, R17f, S26), `TestWorkerSurvivesADatabaseOutage` ve `TestDatabaseOutageIsUnavailableNotInternal` (R35e, S31), `TestABackingOffMessageDoesNotBlockTheOthers` (R17g), `TestProviderSilentLongerThanTheLease` (S18), `TestDecisionsFollowTheDatabaseClock` (S34), `TestAPIRestartDuringASend` (S10, S32, S35), `TestConcurrentApprovalsApproveOnce` (S4), `TestSendFromAStaleTabIsRefused` (S5), `TestQueuingTwiceAddsNothing` (S3), `TestRestartedProviderKeepsItsKeys` (S29).
895	- **Bedel:** Süreç içi çökme gerçek bir süreç ölümü değildir; ölen worker'ın goroutine'leri kira bitene kadar kapalı proxy'ye yazmayı dener ve başaramaz. `make test` yaklaşık 30 sn uzar.
896	- **İlgili:** R14c, R16c, R17f, R17g, R35, R45; D1, D3, D4, D9, D25.
897	- **Durum:** Kabul (2026-12-01; Faz 5 planının 6. ve 9. kararları).
898	
899	---
900	
901	## Review soruları (requirements.md Ek B)
902	
903	1. **Neden Claude'a salt-okunur bir replikada SQL yazdırmadık?** (D5)
904	   - Salt-okunur SQL bile her sütunu okuyabilir; kişisel veriye erişim açılır.
905	   - İzin filtresi sorgudan çıkarılabilir; pahalı sorgular servis dışı bırakmaya yol açabilir.
906	   - Üretilen SQL'in anlamı doğrulanamaz ve kullanıcıya insan-okunur gösterilemez.
907	   - DSL ise beyaz liste, kanonikleştirme, açıklanabilirlik ve zorunlu izin filtresi sağlar.
908	2. **Gönderim "exactly-once" mı?** (D3) Ağ üzerinden kesin "bir kez" garanti edilemez.
909	   - Teslim at-least-once'tır; idempotent alıcıyla birlikte etkin olarak bir kez olur.
910	   - Belirsiz sonuçlar anahtar tekrarıyla çözülür; tekrarlar DB kısıtları ve korunan yazımlarla emilir.
911	3. **Hız sınırlayıcı worker'lar arasında nasıl paylaşılıyor; retry'lar dahil mi?** (D2) Kanal başına tek bir Postgres satırı tüm worker'ların slotlarını dağıtır. Retry'lar da slot alır. Slot zamanları DB saatinden gelir; worker'lar göreli bekler.
912	4. **1 milyon alıcıda ne olur?** (D1, D2, architecture.md §9)
913	   - Kitle partilerle oluşturulur.
914	   - 100/sn'de kanal başına yaklaşık 2,8 saat sürer.
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 241,
 "limit": 45
}
```

#### Araç sonucu

```
241	## D6 — LLM çağrı akışı, streaming ve mock/Claude geçişi
242	
243	- **Bağlam:**
244	  - Çıktı yapılandırılmış olmalı ve backend'de doğrulanmalı (R24).
245	  - İçerik stream edilmeli (R7).
246	  - Testler key olmadan koşmalı (R27).
247	  - Key olmadığı için gerçek yol canlı doğrulanamıyor (Risk 1).
248	- **Seçenekler:**
249	  - (a) resmî Go SDK üzerinde tek adaptör + Messages API'yi wire düzeyinde taklit eden `mock-llm`; base URL ile geçiş;
250	  - (b) süreç içi sahte istemci (gerçek istemci yalnızca sözleşme testinde koşar);
251	  - (c) serbest metin stream'i + ikinci bir yapılandırma çağrısı;
252	  - (d) zorunlu `tool_choice` ile JSON (güncel modellerde 400).
253	- **Karar:** (a).
254	  - **İki çağrı:** segment (stream'siz) ve içerik (stream'li).
255	  - **Retry:** SDK retry'ları kapalı. Kendi retry'ımız (≤ 2) `retry-after`'a uyar ve her denemeyi `llm_calls`'a yazar.
256	  - **Çağrı bütçesi:** Adım başına (segment ya da içerik) en fazla 5 LLM çağrısı yapılır; retry'lar ve onarımlar aynı bütçeden düşer (R26b). Bütçe biterse adım Türkçe bir hatayla biter ve kampanya önceki tutarlı durumunda kalır. `uninterpretable` sonucu onarılmaz (D5).
257	  - **Model ve effort** env'den gelir; varsayılan model `claude-opus-5-5`. Bu modelde düşünme kapatılamadığı için effort açıkça verilir.
258	  - **mock-llm:**
259	    - Wire biçimini konuşur; akış ortası `error`, `max_tokens` ve `refusal` dahil.
260	    - Gerçek API'nin 400'lerini de döndürür: sampling parametreleri, prefill, zorunlu `tool_choice`, kapatılmış thinking, desteklenmeyen şema anahtarları.
261	    - Sonuç: her test aynı zamanda istek biçimini denetler; mock'taki bir sapmayı da SDK'nın kendi ayrıştırıcısı yakalar.
262	  - **Sağlayıcı seçimi:** `LLM_PROVIDER=auto` açılışta bir kez çözülür ve arayüzde gösterilir; mock'a sessiz geçiş yok.
263	  - **İçerik akışı:**
264	    - Stream'li yapılandırılmış çıktı istenir.
265	    - Metin parçaları artımlı bir JSON ayrıştırıcıdan geçer (parçalar arasında bölünen kaçış dizileri dahil) ve `field_delta` olayı olur.
266	    - Stream `end_turn` ile bitince doğrulanır; `max_tokens` geçersiz sayılır, `refusal` durdurur.
267	    - İlk parça zamanlayıcısı herhangi bir SSE olayını sayar, çünkü şema derlemesi ve düşünme ilk metni geciktirir.
268	  - **Prompt:** Kanalın karakter bütçesi (160 − altbilgi − en uzun değişken payı) hesaplanarak verilir. Şablonlar sürümlüdür; her çağrı `llm_calls`'a yazılır.
269	- **Gerekçe:** Mock ve gerçek için tek kod yolu; canlı doğrulama olmayan yerde riski en çok azaltan seçim budur. Sözleşme testi (R28e) için gereken sahte sunucu da zaten bu mock.
270	  - (b) gerçek istemciyi demoda ve E2E'de çalıştırmaz.
271	  - (c) maliyeti ve gecikmeyi ikiye katlar.
272	  - (d) güncel modellerde 400 döner.
273	- **Bedel:** mock-llm'in wire biçimini birebir taklit etmesi gerekir. Go SDK'nın structured outputs desteği kod fazında SDK deposundan doğrulanacak; desteklenmezse JSON şema prompt'ta verilir. Backend doğrulaması her durumda zaten zorunlu. Sunucu tarafı `fallbacks` (beta) key olmadan doğrulanamadığı için ertelendi.
274	- **Revizyon (2026-11-29, bağımsız inceleme):** Adım başına çağrı bütçesi eklendi; önceki hâliyle retry'lar ve onarımlar çarpılınca en kötü durumda 9 çağrı yapılabiliyordu (B14).
275	- **Revizyon (2026-11-30, Faz 4):** Uygulamada kesinleşenler; ayrıntı D20 ve D21'de.
276	  - Go SDK v2 structured outputs'u destekliyor (M0'daki sözleşme testi, `TestClientWireContract`); şemayı prompt'a koyma yedeğine gerek kalmadı.
277	  - Sunucu tarafı refusal fallback'i ertelenmedi: Faz 4 planının 3. kararıyla açıktı (`LLM_REFUSAL_FALLBACK=on`, beta `server-side-fallback-2026-07-01`); Faz 5'te varsayılanı kapalı oldu (D20 revizyonu). Çağrılar SDK'nın beta ad alanından yapılır; fallback kapalıyken beta alanı ve başlığı gönderilmez.
278	  - Zaman aşımları: çağrı 30 sn, adım 100 sn; üretim kirası 120 sn.
279	- **İlgili:** R7, R24, R25, R26, R27, R28, R29, R30, R32, Y12, Y13, Y21.
280	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).
281	
282	## D7 — Canlı güncelleme
283	
284	- **Bağlam:** Dashboard sayfa yenilenmeden ≤ 2 sn içinde güncellenmeli. Bağlantı koparsa kendiliğinden toparlanmalı; sayılar her an tutarlı olmalı (R20). İçerik de akarak gelmeli (R7).
285	- **Seçenekler:**
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 410,
 "limit": 35
}
```

#### Araç sonucu

```
410	## D11 — Seed'deki kullanıcı alanları
411	
412	- **Bağlam:**
413	  - Birkaç bin sahte kullanıcı gerekiyor; seed deterministik ve idempotent olmalı.
414	  - Örnek brief, projenin hangi gün açıldığından bağımsız olarak sonuç vermeli.
415	  - Uç durumlar içermeli (R19).
416	- **Seçenekler:**
417	  - (a) kullanıcı tablosu + olay tablosu;
418	  - (b) önceden hesaplanmış sayaçlar (`cart_adds_30d` gibi);
419	  - (c) JSONB öznitelikler.
420	- **Karar:** (a).
421	  - **Tablolar:**
422	    - `users`: first_name, last_name, email, email_norm, phone_raw, phone_e164, city_code (→ `cities(code, display, aliases)`), language (tr/en), sms_consent, email_consent, created_at. Normalize sütunlar geçersiz değerde NULL'dır; NULL izin "hayır" demektir.
423	    - `user_events`: user_id, `cart_add` / `purchase`, occurred_at.
424	    - `seed_meta`: version, seed, anchor_at.
425	  - **Yükleme:** 5.000 kullanıcı; deterministik üreteç; advisory lock altında COPY ile bir kez yüklenir.
426	  - **Uç durumlar** sabit ID'lerde:
427	    - NULL dahil izin varyantları;
428	    - boş, 40 karakterlik, Türkçe ve emoji içeren adlar;
429	    - ad olarak `<img onerror>` ve `{{last_name}}`;
430	    - bozuk telefonlar;
431	    - yalnızca büyük/küçük harfi farklı e-postalar;
432	    - paylaşılan telefonlar.
433	  - **Zaman:** Olay zamanları 7/14/30/60/90 gün sınırlarının ±1 gün yakınına düşmez. Her `up`, olayları `now − anchor_at` kadar ileri kaydırır.
434	  - **Dağılım:** Örnek brief için kanal başına yaklaşık 150–400 erişilebilir kişi.
435	- **Gerekçe:** Olay tablosu "son N gün" koşulunu genel tutar ve örnek brief'in olay ve zaman penceresi koşullarını doğal ifade eder.
436	  - (b) yalnızca önceden seçilmiş pencereleri destekler.
437	  - (c) tip ve indeks avantajını kaybettirir.
438	- **Bedel:** Olay tablosu ve indeksi.
439	- **İlgili:** R6, R8, R10, R19, R30, R54.
440	- **Revizyon (2026-12-01, Faz 5, R19f):** Seed telefonları `+90 500 0xx xx xx` bloğundadır; bunun hiçbir aboneye ait olmadığı Faz 3'te bir varsayımdı. Şimdi kaynakla doğrulandı: BTK'nın kamuya açık numaralandırma raporunda ("Numara Yönetim Sistemi Numaralandırma Raporu", rapor tarihi 30/11/2026, https://www.btk.gov.tr/s3/web-btk-site/uploads/ntsfiles/NPR.pdf; bağlantı https://btk.gov.tr/en/numbers-allocated-to-operators sayfasında) 311 mobil numara bloğu var. Önekleri 501, 505–507, 530–549, 551–555, 559, 572, 574, 575 ve 582; 500 ile başlayan blok yok, yani 500 hiçbir işletmeciye tahsis edilmemiş. Seed'in telefonları gerçek bir aboneye ulaşamaz; zaten hiçbir mesaj gerçek bir sağlayıcıya gitmez (R14d). Blok ileride tahsis edilirse bu kontrol yeniden yapılmalı.
441	- **Durum:** Kabul (2026-11-28).
442	
443	## D12 — Gönderim durumunun anlamı
444	
```

### Araç çağrısı: Grep

```
{
 "pattern": "R36g|LLM_RATE|X-Real-IP|llm-calls|AI kayıtları|smoke-live|image-scan",
 "path": "~/Desktop/case_study_claude/docs/architecture.md",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
528:| Pahalı LLM çağrılarının kötüye kullanımı | Kampanya başına tek üretim kirası; adım başına en fazla 5 çağrı; istemci başına hız sınırı bonus (R36g) | R33d |
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/docs/api.md",
 "offset": 225,
 "limit": 60
}
```

#### Araç sonucu

````
225	  "email_body": "Merhaba {{first_name}},\n\nSepetin seni bekliyor." }
226	```
227	
228	### `GET /api/campaigns/{id}/preview?user_id=`
229	
230	Gidecek metin (R10f). `worst_case` kitledeki en uzun değerlerle render edilmiş hâldir; `recipients` seçilebilecek ilk 20 alıcıdır (yalnızca ad ve soyad, adres yok); `user_id` verilirse `recipient` o kişiye gidecek metindir. SMS altbilgiyle, e-posta gövdesi kampanya bağlantısı ve abonelikten çıkma satırıyla birlikte gösterilir; `body_length` bu iki sistem satırını saymaz (R9e). Render tek geçişlidir; boş ya da süslü parantez içeren değer değişkenin geri dönüş metnini alır, böylece bir değer yanındaki parantezle de `{{` oluşturamaz (R10c, d, g). İçerik yoksa 409 `CONTENT_REQUIRED`; alıcı kitlede değilse 404.
231	
232	```json
233	{ "worst_case": { "sms": "Ayşe Gülşen Şükriye Çağla Öykü Işıl Ecem, sepetindeki ürünler…", "sms_length": 119,
234	                  "email_subject": "…", "email_body": "…\n\nBu e-postaları almak istemiyorsanız aboneliğinizden çıkabilirsiniz: http://127.0.0.1:8088/abonelik-iptal/…",
235	                  "subject_length": 67, "body_length": 214 },
236	  "recipient": null,
237	  "recipients": [{ "id": 1, "first_name": "Selin", "last_name": "Aksoy" }] }
238	```
239	
240	### `GET /api/campaigns/{id}/llm-calls`
241	
242	Kampanyanın kayıtlı bütün model çağrıları, eskiden yeniye (R32d): modelin ne ürettiği ve doğrulayıcıların ne dediği. Arayüzdeki "AI kayıtları" bölümü bunu gösterir.
243	
244	```json
245	{ "calls": [
246	  { "id": "…", "step": "segment", "run_id": "…", "attempt": 1, "kind": "initial", "outcome": "invalid",
247	    "provider": "mock", "prompt_version": "segment.v1", "model": "claude-opus-5-5", "served_model": "claude-opus-5-5",
248	    "fallback_used": false, "effort": "low", "stream": false, "latency_ms": 12, "first_event_ms": null,
249	    "http_status": null, "input_tokens": 41, "output_tokens": 65, "stop_reason": "end_turn",
250	    "refusal_category": null, "error_code": null,
251	    "validation_errors": [ { "path": "/conditions/0/values/0", "code": "UNKNOWN_CITY", "params": { "value": "…" } } ],
252	    "raw_output": "…", "created_at": "2026-12-01T00:00:00Z" } ] }
253	```
254	
255	- `kind`: `initial`, `retry` ya da `repair`; `outcome`: `valid`, `invalid`, `uninterpretable`, `refusal`, `max_tokens`, `retryable_error`, `timeout`, `rejected`, `canceled`.
256	- `raw_output` modelin metnidir (en fazla 64 KiB). Veridir: arayüz yalnızca metin olarak basar (R30b). Prompt ve kişisel veri kaydedilmez.
257	- Kampanya yoksa 404 `NOT_FOUND`.
258	
259	### İçerik uyarıları (R12, R9e)
260	
261	Uyarılar kaydı engellemez; onaydan önce açıkça kabul edilir (R12c, M4). Her uyarının `id`'si kararlıdır (`kod:alan:tür:değer`, örneğin `PERCENT_NOT_IN_BRIEF:sms_text:percent:50`; `OFFER_MISSING`'de alan yerine kanal, `UNSUBSCRIBE_TEXT`'te tür yok; `tür:değer` kısmı 64 kod noktasından uzunsa kısaltılıp özetiyle tamamlanır, D22), `params.field` ya da `params.channel` ve `params.value` taşır. Bir olgu brief'te aynı değerle geçiyorsa uyarı verilmez; kampanya bağlantısı (`cta_url`) brief'te verilmiş sayılır (D15).
262	
263	| Kod | Anlamı |
264	|---|---|
265	| `PERCENT_NOT_IN_BRIEF` | Brief'te olmayan yüzde. `%30`, `% 30`, `30%`, `30 %` ve `yüzde 30` aynı değerdir; Türkçe ekler (`%30'a`) ve ondalık virgül (`%7,5` = `7.5%`) tanınır. Yazıyla sayılar ("yüzde otuz") tanınmaz |
266	| `AMOUNT_NOT_IN_BRIEF` | Brief'te olmayan tutar (`100 TL`, `₺100`, `100 lira` aynı; binlik nokta tanınır) |
267	| `URL_NOT_IN_BRIEF` | Brief'te olmayan bağlantı (`https://`, `www.` ya da çıplak alan adı) |
268	| `COUPON_NOT_IN_BRIEF` | Brief'te olmayan kupon kodu (`Kupon: YAZ30`, ya da harf ve rakam karışık, küçük harfsiz bir kod) |
269	| `DATE_NOT_IN_BRIEF` | Brief'te olmayan tarih (`31 Aralık`, `31.12`, `31/12/2026` aynı) |
270	| `DEADLINE_NOT_IN_BRIEF` | Brief'te olmayan son gün ifadesi (`son 3 gün`, `Son üç gün`, `bu hafta sonuna kadar`, `sadece bugün`, `yarına kadar`…) |
271	| `OFFER_MISSING` | Brief'teki teklif (yüzde ya da tutar) açık bir kanalın metninde yok (`params.channel`) |
272	| `UNSUBSCRIBE_TEXT` | Gövdede modelin yazdığı bir abonelikten çıkma ifadesi; gerçek satırı sistem ekler |
273	
274	### `POST /api/campaigns/{id}/approve`
275	
276	Taslağı gönderime hazır olarak kilitler (R13; `If-Match` gerekli). Gövde: kabul edilen uyarı kimlikleri ve gerekçe.
277	
278	```sh
279	curl -sS -X POST "$BASE/api/campaigns/$ID/approve" -H 'Content-Type: application/json' \
280	  -H "Idempotency-Key: $(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')" -H 'If-Match: "5"' \
281	  --data-binary '{"acks": ["PERCENT_NOT_IN_BRIEF:sms_text:percent:50"], "note": "Yüzde elle düzeltilecek, şimdilik kabul"}'
282	```
283	
284	- `readiness`'teki her uyarı `acks`'te olmalı; eksikse 422 `WARNINGS_NOT_ACCEPTED` (`params.missing`). Uyarı varken `note` boşsa 422 `APPROVAL_NOTE_REQUIRED`. Uyarı yoksa ikisi de boş gönderilebilir (`{}`).
````

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/LLMCallsPanel.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import { ref } from 'vue'
3	
4	import { toApiError, type ApiError } from '../api/client'
5	import type { LLMCall } from '../api/types'
6	import { fieldMessage } from '../i18n/errors'
7	import { llmKindLabels, llmOutcomeLabels, llmStepLabels } from '../i18n/tr'
8	import { useCampaignStore } from '../stores/campaign'
9	import ErrorBanner from './ErrorBanner.vue'
10	
11	// R32d: what the model produced and what was validated, call by call. Loaded
12	// when the section is opened; the raw output is printed as text (R30b).
13	const store = useCampaignStore()
14	const calls = ref<LLMCall[] | null>(null)
15	const loading = ref(false)
16	const error = ref<ApiError | null>(null)
17	
18	async function load() {
19	  loading.value = true
20	  try {
21	    calls.value = await store.loadLLMCalls()
22	    error.value = null
23	  } catch (e) {
24	    error.value = toApiError(e)
25	  } finally {
26	    loading.value = false
27	  }
28	}
29	
30	function toggled(event: Event) {
31	  if ((event.target as HTMLDetailsElement).open && calls.value === null) void load()
32	}
33	
34	function model(c: LLMCall): string {
35	  return c.served_model && c.served_model !== c.model ? `${c.model} → ${c.served_model}` : c.model
36	}
37	
38	function tokens(c: LLMCall): string {
39	  if (c.input_tokens === null && c.output_tokens === null) return '—'
40	  return `${c.input_tokens ?? 0} girdi / ${c.output_tokens ?? 0} çıktı`
41	}
42	</script>
43	
44	<template>
45	  <details
46	    class="card"
47	    data-test="llm-calls"
48	    @toggle="toggled"
49	  >
50	    <summary>AI kayıtları: modelin ürettikleri ve doğrulama sonuçları</summary>
51	    <div class="actions">
52	      <button
53	        type="button"
54	        :disabled="loading"
55	        data-test="llm-calls-refresh"
56	        @click="load"
57	      >
58	        Yenile
59	      </button>
60	      <span
61	        v-if="loading"
62	        class="muted"
63	      >Yükleniyor…</span>
64	    </div>
65	    <ErrorBanner
66	      :error="error"
67	      retry
68	      @retry="load"
69	    />
70	    <p
71	      v-if="calls && calls.length === 0"
72	      class="muted"
73	      data-test="llm-calls-empty"
74	    >
75	      Bu kampanya için henüz model çağrısı yok.
76	    </p>
77	    <ol
78	      v-if="calls && calls.length"
79	      class="calls"
80	    >
81	      <li
82	        v-for="c in calls"
83	        :key="c.id"
84	        data-test="llm-call"
85	      >
86	        <p class="head">
87	          <strong>{{ llmStepLabels[c.step] ?? c.step }}</strong>
88	          · {{ c.attempt }}. çağrı ({{ llmKindLabels[c.kind] ?? c.kind }})
89	          · <span :class="c.outcome === 'valid' ? 'ok' : 'bad'">{{ llmOutcomeLabels[c.outcome] ?? c.outcome }}</span>
90	        </p>
91	        <p class="muted">
92	          {{ model(c) }}<template v-if="c.fallback_used">
93	            (yedek model)
94	          </template>
95	          · {{ c.latency_ms }} ms<template v-if="c.first_event_ms !== null">
96	            (ilk veri {{ c.first_event_ms }} ms)
97	          </template>
98	          · {{ tokens(c) }} · istem {{ c.prompt_version }}
99	        </p>
100	        <ul
101	          v-if="c.validation_errors.length"
102	          class="issues"
103	          data-test="llm-call-issues"
104	        >
105	          <li
106	            v-for="(e, i) in c.validation_errors"
107	            :key="i"
108	          >
109	            {{ fieldMessage(e.code, e.params) }} <code>{{ e.path }}</code>
110	          </li>
111	        </ul>
112	        <details v-if="c.raw_output">
113	          <summary>Modelin ham çıktısı</summary>
114	          <pre
115	            class="raw"
116	            data-test="llm-call-raw"
117	          >{{ c.raw_output }}</pre>
118	        </details>
119	      </li>
120	    </ol>
121	  </details>
122	</template>
123	
124	<style scoped>
125	.card {
126	  background: #fff;
127	  border: 1px solid #e4e7eb;
128	  border-radius: 8px;
129	  padding: 1rem 1.2rem;
130	  margin: 1rem 0;
131	}
132	summary {
133	  cursor: pointer;
134	  font-weight: 600;
135	}
136	.actions {
137	  display: flex;
138	  gap: 0.8rem;
139	  align-items: center;
140	  margin: 0.6rem 0;
141	}
142	.calls {
143	  padding-left: 1.2rem;
144	  display: grid;
145	  gap: 0.8rem;
146	}
147	.head {
148	  margin: 0;
149	}
150	.muted {
151	  color: #616e7c;
152	  margin: 0.2rem 0;
153	  font-size: 0.85rem;
154	}
155	.ok {
156	  color: #0e7c3a;
157	}
158	.bad {
159	  color: #ab091e;
160	}
161	.issues {
162	  margin: 0.3rem 0;
163	  font-size: 0.9rem;
164	}
165	.raw {
166	  white-space: pre-wrap;
167	  overflow-wrap: anywhere;
168	  background: #f5f7fa;
169	  padding: 0.5rem;
170	  border-radius: 4px;
171	  max-height: 20rem;
172	  overflow: auto;
173	  font-size: 0.8rem;
174	}
175	</style>
176	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/__tests__/llm-calls.spec.ts"
}
```

#### Araç sonucu

```
1	import { flushPromises, mount } from '@vue/test-utils'
2	import { createPinia, setActivePinia } from 'pinia'
3	import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
4	
5	import LLMCallsPanel from '../components/LLMCallsPanel.vue'
6	import { useCampaignStore } from '../stores/campaign'
7	import { stubFetch } from './helpers'
8	
9	const id = '11111111-1111-4111-8111-111111111111'
10	
11	function call(over: Record<string, unknown>) {
12	  return {
13	    id: 'c' + String(over.attempt ?? 1), step: 'segment', run_id: 'r1', attempt: 1, kind: 'initial', outcome: 'valid',
14	    provider: 'mock', prompt_version: 'segment.v1', model: 'claude-opus-5-5', served_model: null, fallback_used: false,
15	    effort: 'low', stream: false, latency_ms: 12, first_event_ms: null, http_status: null, input_tokens: 40,
16	    output_tokens: 60, stop_reason: 'end_turn', refusal_category: null, error_code: null, validation_errors: [],
17	    raw_output: '{}', created_at: '2026-12-01T00:00:00Z', ...over,
18	  }
19	}
20	
21	async function mountOpen() {
22	  const store = useCampaignStore()
23	  store.detail = { id } as never
24	  const w = mount(LLMCallsPanel)
25	  const details = w.find('[data-test="llm-calls"]').element as HTMLDetailsElement
26	  details.open = true
27	  await w.find('[data-test="llm-calls"]').trigger('toggle')
28	  await flushPromises()
29	  return w
30	}
31	
32	describe('AI log (R32d)', () => {
33	  beforeEach(() => setActivePinia(createPinia()))
34	  afterEach(() => vi.unstubAllGlobals())
35	
36	  it('lists every call with Turkish labels and the validation errors', async () => {
37	    stubFetch({
38	      [`/api/campaigns/${id}/llm-calls`]: {
39	        calls: [
40	          call({ attempt: 1, outcome: 'invalid', validation_errors: [{ path: '/conditions/0/values/0', code: 'UNKNOWN_CITY', params: { value: 'Atlantis' } }] }),
41	          call({ attempt: 2, kind: 'repair', outcome: 'valid' }),
42	          call({ attempt: 1, step: 'content', stream: true, first_event_ms: 80, served_model: 'claude-fallback', fallback_used: true }),
43	        ],
44	      },
45	    })
46	    const w = await mountOpen()
47	    const items = w.findAll('[data-test="llm-call"]')
48	    expect(items).toHaveLength(3)
49	    expect(items[0]!.text()).toContain('Kitle')
50	    expect(items[0]!.text()).toContain('Geçersiz')
51	    expect(items[0]!.find('[data-test="llm-call-issues"]').text()).toContain('/conditions/0/values/0')
52	    expect(items[0]!.find('[data-test="llm-call-issues"]').text()).not.toContain('UNKNOWN_CITY')
53	    expect(items[1]!.text()).toContain('onarım')
54	    expect(items[2]!.text()).toContain('İçerik')
55	    expect(items[2]!.text()).toContain('ilk veri 80 ms')
56	    expect(items[2]!.text()).toContain('yedek model')
57	  })
58	
59	  it('prints the raw output as text, never as HTML (R30b)', async () => {
60	    stubFetch({ [`/api/campaigns/${id}/llm-calls`]: { calls: [call({ raw_output: '<img src=x onerror="alert(1)">' })] } })
61	    const w = await mountOpen()
62	    const raw = w.find('[data-test="llm-call-raw"]')
63	    expect(raw.text()).toBe('<img src=x onerror="alert(1)">')
64	    expect(w.find('img').exists()).toBe(false)
65	  })
66	
67	  it('says when there is no call yet', async () => {
68	    stubFetch({ [`/api/campaigns/${id}/llm-calls`]: { calls: [] } })
69	    const w = await mountOpen()
70	    expect(w.find('[data-test="llm-calls-empty"]').exists()).toBe(true)
71	  })
72	})
73	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/__tests__/errors.spec.ts"
}
```

#### Araç sonucu

```
1	import { describe, expect, it } from 'vitest'
2	
3	import { errorMessage, errorMessages, fieldMessages } from '../i18n/errors'
4	
5	// R26f, Y24, R41: the person sees a Turkish sentence for every error code,
6	// never the technical detail behind it: no HTTP status, no English API words,
7	// no code name, no unfilled placeholder.
8	const technical = /\b(?:[1-5]\d\d|http|https?:\/\/(?!$)|api|json|error|timeout|request|status|exception|null|undefined)\b/i
9	const llmCodes = [
10	  'LLM_OUTPUT_INVALID',
11	  'LLM_REFUSED',
12	  'LLM_UNAVAILABLE',
13	  'LLM_TIMEOUT',
14	  'LLM_REQUEST_REJECTED',
15	  'LLM_AUTH_FAILED',
16	  'SEGMENT_UNINTERPRETABLE',
17	]
18	
19	describe('error texts', () => {
20	  it('has a Turkish text for every LLM failure class', () => {
21	    for (const code of llmCodes) {
22	      const text = errorMessage(code, { attempts: 3, category: 'general_harms' })
23	      expect(text, code).not.toBe('')
24	      expect(text, code).not.toContain(code)
25	      expect(text, code).toMatch(/[çğıöşüİ]/i)
26	    }
27	  })
28	
29	  it('shows no technical detail in any error text', () => {
30	    for (const [code, text] of Object.entries({ ...errorMessages, ...fieldMessages })) {
31	      expect(technical.test(text.replace(/https:\/\//g, '')), `${code}: ${text}`).toBe(false)
32	      expect(text, code).not.toMatch(/[A-Z]{3,}_[A-Z]+/)
33	    }
34	  })
35	
36	  it('fills its placeholders', () => {
37	    const text = errorMessage('LLM_OUTPUT_INVALID', { attempts: 3 })
38	    expect(text).toContain('3')
39	    expect(text).not.toMatch(/[{}]/)
40	  })
41	})
42	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/i18n/errors.ts"
}
```

#### Araç sonucu

```
1	// Turkish texts of the API's machine codes (Y24). Every code the backend can
2	// return has an entry; TestErrorCodesDocumented checks this file against the
3	// Go registry (backend/internal/apperr) and docs/api.md.
4	
5	export const errorMessages: Record<string, string> = {
6	  HOST_NOT_ALLOWED: 'Bu adresten erişime izin verilmiyor.',
7	  ORIGIN_NOT_ALLOWED: 'İstek başka bir siteden geldiği için reddedildi.',
8	  UNSUPPORTED_MEDIA_TYPE: 'İstek biçimi desteklenmiyor.',
9	  IDEMPOTENCY_KEY_REQUIRED: 'İsteğin tekrar anahtarı eksik.',
10	  IDEMPOTENCY_KEY_INVALID: 'İsteğin tekrar anahtarı geçersiz.',
11	  IDEMPOTENCY_KEY_REUSED: 'Bu istek daha önce farklı bir içerikle gönderilmiş.',
12	  INVALID_JSON: 'İstek okunamadı.',
13	  BODY_TOO_LARGE: 'Gönderilen veri çok büyük.',
14	  IF_MATCH_REQUIRED: 'Kampanyanın sürümü eksik. Sayfayı yenileyin.',
15	  IF_MATCH_INVALID: 'Kampanyanın sürümü okunamadı. Sayfayı yenileyin.',
16	  VALIDATION_FAILED: 'Girilen bilgiler geçersiz.',
17	  NOT_FOUND: 'Aranan kayıt bulunamadı.',
18	  METHOD_NOT_ALLOWED: 'Bu işlem desteklenmiyor.',
19	  INTERNAL: 'Beklenmeyen bir hata oluştu. Lütfen tekrar deneyin.',
20	  UNAVAILABLE: 'Sunucu şu an yanıt veremiyor. Biraz sonra tekrar deneyin.',
21	  NETWORK: 'Sunucuya ulaşılamadı. Bağlantınızı kontrol edip tekrar deneyin.',
22	  BRIEF_EMPTY: 'Brief boş olamaz.',
23	  BRIEF_TOO_SHORT: 'Brief en az {min} karakter olmalı; şu an {length} karakter.',
24	  BRIEF_TOO_LONG: 'Brief en fazla {max} karakter olabilir; şu an {length} karakter.',
25	  CHANNELS_INVALID: 'En az bir kanal seçin.',
26	  CTA_URL_INVALID: 'Bağlantı https:// ile başlayan geçerli bir adres olmalı.',
27	  SEGMENT_INVALID: 'Kitle kuralı geçersiz.',
28	  VERSION_CONFLICT: 'Kampanya siz bakarken değişti. Güncel hâlini yükleyip tekrar deneyin.',
29	  INVALID_TRANSITION: 'Kampanya bu durumdayken bu işlem yapılamaz.',
30	  SEGMENT_UNINTERPRETABLE: 'Brief bir kitle kuralına çevrilemedi. Brief metnini düzenleyip tekrar deneyin.',
31	  GENERATION_IN_PROGRESS: 'Bu kampanya için bir üretim zaten sürüyor. Bitince tekrar deneyin.',
32	  LLM_OUTPUT_INVALID: 'Model geçerli bir sonuç üretemedi ({attempts} deneme).',
33	  LLM_REFUSED: 'Model bu isteği yanıtlamadı. Brief metnini değiştirip tekrar deneyin.',
34	  LLM_UNAVAILABLE: 'Dil modeli şu an yanıt vermiyor. Biraz sonra tekrar deneyin.',
35	  LLM_TIMEOUT: 'Dil modeli zamanında yanıt vermedi. Tekrar deneyin.',
36	  LLM_REQUEST_REJECTED: 'Dil modeli isteği kabul etmedi. Sorun sürerse yöneticinize bildirin.',
37	  LLM_AUTH_FAILED: 'Dil modeli hesabına erişilemedi. Yöneticinize bildirin.',
38	  RATE_LIMITED: 'Kısa sürede çok fazla üretim başlatıldı. {retry_after} sn sonra tekrar deneyin.',
39	  CONTENT_INVALID: 'İçerik geçersiz.',
40	  SEGMENT_REQUIRED: 'İçerik üretmek için önce kitleyi çıkarın.',
41	  CONTENT_REQUIRED: 'Önizleme için önce içerik üretin ya da yazın.',
42	  AUDIENCE_EMPTY: 'Ulaşılabilecek kimse yok: kitlede izni ve geçerli adresi olan kişi kalmadı.',
43	  WARNINGS_NOT_ACCEPTED: 'Onaylamadan önce bütün uyarıları tek tek kabul edin.',
44	  APPROVAL_NOTE_REQUIRED: 'Uyarıları kabul ederken kısa bir gerekçe yazın.',
45	}
46	
47	// Field-level codes (error.errors[].code).
48	export const fieldMessages: Record<string, string> = {
49	  TOO_LARGE: 'Değer çok büyük.',
50	  INVALID_UTF8: 'Metin geçersiz karakterler içeriyor.',
51	  INVALID_JSON: 'Veri okunamadı.',
52	  DUPLICATE_KEY: 'Aynı alan iki kez gönderilmiş.',
53	  TOO_DEEP: 'Veri çok iç içe.',
54	  MISSING_FIELD: 'Zorunlu bir alan eksik.',
55	  UNKNOWN_FIELD: 'Tanınmayan bir alan var.',
56	  WRONG_TYPE: 'Değerin türü yanlış.',
57	  NOT_ALLOWED: 'Bu değere izin verilmiyor.',
58	  OUT_OF_RANGE: 'Değer izin verilen aralığın dışında.',
59	  NO_MATCHING_SHAPE: 'Koşul tanınan bir biçimde değil.',
60	  SCHEMA_VIOLATION: 'Veri beklenen biçimde değil.',
61	  SEGMENT_EMPTY: 'Kural en az bir koşul içermeli; koşulsuz kural herkese gider.',
62	  DUPLICATE_CONDITION: 'Aynı alan için birden fazla koşul var.',
63	  CONDITION_ALWAYS_TRUE: 'Bu koşul herkes için doğru; kitleyi daraltmıyor.',
64	  CONDITIONS_NOT_ALLOWED: 'Yorumlanamayan bir kuralda koşul olamaz.',
65	  REASON_MISSING: 'Kısa bir açıklama gerekli.',
66	  UNKNOWN_CITY: '"{value}" listede bir şehir değil.',
67	  OUTPUT_TRUNCATED: 'Modelin yanıtı uzunluk sınırında kesildi.',
68	  NUL_CHARACTER: 'Metin izin verilmeyen bir denetim karakteri içeriyor.',
69	  SMS_EMPTY: 'SMS metni boş olamaz. Yalnızca soyadından oluşan bir metin de boş sayılır: soyadı olmayan alıcıya boş gider.',
70	  SMS_TOO_LONG: 'SMS en kötü durumda {length} karakter; sınır {limit}.',
71	  SUBJECT_EMPTY: 'E-posta konusu boş olamaz. Yalnızca soyadından oluşan bir konu da boş sayılır: soyadı olmayan alıcıya boş gider.',
72	  SUBJECT_TOO_LONG: 'Konu en kötü durumda {length} karakter; sınır {limit}.',
73	  BODY_EMPTY: 'E-posta gövdesi boş olamaz. Yalnızca soyadından oluşan bir gövde de boş sayılır: soyadı olmayan alıcıya boş gider.',
74	  BODY_TOO_LONG: 'Gövde en kötü durumda {length} karakter; sınır {limit}.',
75	  UNKNOWN_VARIABLE: '"{name}" tanınmayan bir değişken. Kullanılabilenler: first_name, last_name, city.',
76	  BROKEN_VARIABLE: 'Değişken yazımı bozuk; çift süslü parantezle yazılmalı.',
77	}
78	
79	function fill(template: string, params: Record<string, unknown> = {}): string {
80	  return template.replace(/\{(\w+)\}/g, (_, name: string) => (name in params ? String(params[name]) : `{${name}}`))
81	}
82	
83	export function errorMessage(code: string, params?: Record<string, unknown>): string {
84	  return fill(errorMessages[code] ?? errorMessages.INTERNAL ?? '', params)
85	}
86	
87	export function fieldMessage(code: string, params?: Record<string, unknown>): string {
88	  return fill(fieldMessages[code] ?? fieldMessages.SCHEMA_VIOLATION ?? '', params)
89	}
90	
```

### Araç çağrısı: Glob

```
{
 "pattern": "web/src/api/*.ts",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
web/src/api/client.ts
web/src/api/sse.ts
web/src/api/live.ts
web/src/api/types.ts
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/stores/campaign.ts"
}
```

#### Araç sonucu

```
1	import { defineStore } from 'pinia'
2	import { ref } from 'vue'
3	
4	import { ApiError, errorFromEvent, newIdempotencyKey, request, toApiError, type FieldError } from '../api/client'
5	import { postSSE } from '../api/sse'
6	import type {
7	  CampaignDetail,
8	  ChannelName,
9	  ContentField,
10	  ContentTexts,
11	  LLMCall,
12	  Preview,
13	  SegmentInput,
14	  SendResult,
15	} from '../api/types'
16	
17	/** A content generation as the page follows it (R7b–d). */
18	export interface ContentRun {
19	  status: 'idle' | 'waiting' | 'streaming' | 'done' | 'error'
20	  /** The call whose text is shown; a new one clears the draft. */
21	  attempt: number
22	  draft: ContentTexts
23	  /** Discarded drafts: the call, why, and the field errors (no raw text). */
24	  discarded: { n: number; reason: string; errors: FieldError[] }[]
25	  error: ApiError | null
26	}
27	
28	export const emptyTexts = (): ContentTexts => ({ sms_text: '', email_subject: '', email_body: '' })
29	
30	export interface CampaignChanges {
31	  brief?: string
32	  channels?: ChannelName[]
33	  cta_url?: string
34	}
35	
36	// The open campaign. Every edit sends the version the user saw; a stale
37	// version comes back as VERSION_CONFLICT instead of overwriting (S7).
38	export const useCampaignStore = defineStore('campaign', () => {
39	  const detail = ref<CampaignDetail | null>(null)
40	  const loading = ref(false)
41	  const error = ref<ApiError | null>(null)
42	
43	  async function load(id: string): Promise<void> {
44	    loading.value = true
45	    try {
46	      detail.value = (await request<CampaignDetail>(`/api/campaigns/${id}`)).data
47	      error.value = null
48	    } catch (e) {
49	      detail.value = null
50	      error.value = toApiError(e)
51	    } finally {
52	      loading.value = false
53	    }
54	  }
55	
56	  async function patch(changes: CampaignChanges): Promise<void> {
57	    const current = detail.value
58	    if (!current) return
59	    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}`, {
60	      method: 'PATCH',
61	      body: changes,
62	      ifMatch: current.version,
63	    })
64	    detail.value = r.data
65	  }
66	
67	  // Re-reads the campaign without touching the loading and error state, to
68	  // follow a generation running in another tab. A failure keeps the current
69	  // view; the next refresh tries again.
70	  async function refresh(): Promise<void> {
71	    const current = detail.value
72	    if (!current) return
73	    try {
74	      detail.value = (await request<CampaignDetail>(`/api/campaigns/${current.id}`)).data
75	    } catch {
76	      // keep what is shown
77	    }
78	  }
79	
80	  // The LLM turns the brief into the audience rule (R2). The version the
81	  // user saw goes along: an edit made meanwhile wins (D13).
82	  const generating = ref(false)
83	  async function generateSegment(): Promise<void> {
84	    const current = detail.value
85	    if (!current || generating.value) return
86	    generating.value = true
87	    try {
88	      const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/segment`, {
89	        method: 'POST',
90	        body: {},
91	        ifMatch: current.version,
92	      })
93	      detail.value = r.data
94	    } finally {
95	      generating.value = false
96	    }
97	  }
98	
99	  // Values corrected by a person go through the same validator (Y7, R5c).
100	  async function putSegment(input: SegmentInput): Promise<void> {
101	    const current = detail.value
102	    if (!current) return
103	    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/segment`, {
104	      method: 'PUT',
105	      body: input,
106	      ifMatch: current.version,
107	    })
108	    detail.value = r.data
109	  }
110	
111	  const idleRun = (): ContentRun => ({ status: 'idle', attempt: 0, draft: emptyTexts(), discarded: [], error: null })
112	  const content = ref<ContentRun>(idleRun())
113	
114	  // Streams the content generation (R7): the draft fills as the model writes;
115	  // a discarded draft is cleared; only the validated result replaces the
116	  // campaign (R7c). Without a terminal event the stream broke (NETWORK).
117	  async function generateContent(): Promise<void> {
118	    const current = detail.value
119	    const run = content.value
120	    if (!current || run.status === 'waiting' || run.status === 'streaming') return
121	    content.value = { status: 'waiting', attempt: 1, draft: emptyTexts(), discarded: [], error: null }
122	    let ended = false
123	    try {
124	      await postSSE(`/api/campaigns/${current.id}/content`, { body: {}, ifMatch: current.version }, (e) => {
125	        const data = JSON.parse(e.data) as Record<string, unknown>
126	        const r = content.value
127	        const n = Number(data.n ?? 0)
128	        switch (e.event) {
129	          case 'attempt':
130	            if (n > r.attempt) {
131	              r.attempt = n
132	              r.draft = emptyTexts()
133	              r.status = 'waiting'
134	            }
135	            break
136	          case 'field_delta':
137	            if (n === r.attempt || n === 0) {
138	              const field = data.field as ContentField
139	              if (field in r.draft) r.draft[field] += String(data.text ?? '')
140	              r.status = 'streaming'
141	            }
142	            break
143	          case 'draft_discarded':
144	            r.discarded.push({ n, reason: String(data.reason ?? ''), errors: (data.errors as FieldError[] | null) ?? [] })
145	            if (n === r.attempt) r.draft = emptyTexts()
146	            break
147	          case 'result':
148	            detail.value = data as unknown as CampaignDetail
149	            r.status = 'done'
150	            ended = true
151	            break
152	          case 'error':
153	            r.status = 'error'
154	            r.error = errorFromEvent(data)
155	            ended = true
156	            break
157	        }
158	      })
159	      if (!ended) {
160	        content.value.status = 'error'
161	        content.value.error = new ApiError(0, 'NETWORK', 'the stream ended early')
162	      }
163	    } catch (e) {
164	      content.value.status = 'error'
165	      content.value.error = toApiError(e)
166	    }
167	  }
168	
169	  /**
170	   * "Tekrar dene" after a failed generation reads the campaign first (R39c,
171	   * D13). True when the fresh campaign is the answer: the failure was a
172	   * version conflict, or a broken stream had saved its result after all; the
173	   * error is cleared then. False when a new generation should start: it goes
174	   * with the version just read.
175	   */
176	  async function refreshForContentRetry(): Promise<boolean> {
177	    const failed = content.value.error?.code
178	    const before = detail.value?.content?.id ?? null
179	    await refresh()
180	    if (failed === 'VERSION_CONFLICT' || (detail.value?.content?.id ?? null) !== before) {
181	      content.value = idleRun()
182	      return true
183	    }
184	    return false
185	  }
186	
187	  // One Idempotency-Key per action, kept until the action succeeds: a retry
188	  // after a lost answer repeats the same request and gets the server's first
189	  // answer instead of acting twice (R39b, D13).
190	  const actionKeys = new Map<string, string>()
191	  function actionKey(action: string): string {
192	    let key = actionKeys.get(action)
193	    if (!key) {
194	      key = newIdempotencyKey()
195	      actionKeys.set(action, key)
196	    }
197	    return key
198	  }
199	
200	  // Approval locks the campaign at the version the person saw; every
201	  // warning is accepted by its id, with the reason (R13, R13g).
202	  async function approve(acks: string[], note: string): Promise<void> {
203	    const current = detail.value
204	    if (!current) return
205	    const body = note === '' ? { acks } : { acks, note }
206	    const action = `approve:${current.id}:${current.version}:${JSON.stringify(body)}`
207	    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/approve`, {
208	      method: 'POST',
209	      body,
210	      ifMatch: current.version,
211	      idempotencyKey: actionKey(action),
212	    })
213	    actionKeys.delete(action)
214	    detail.value = r.data
215	  }
216	
217	  // Send queues the approved campaign (R14a); the page reads it again for the
218	  // dashboard.
219	  async function send(): Promise<SendResult | null> {
220	    const current = detail.value
221	    if (!current) return null
222	    const action = `send:${current.id}:${current.version}`
223	    const r = await request<SendResult>(`/api/campaigns/${current.id}/send`, {
224	      method: 'POST',
225	      body: {},
226	      ifMatch: current.version,
227	      idempotencyKey: actionKey(action),
228	    })
229	    actionKeys.delete(action)
230	    await refresh()
231	    return r.data
232	  }
233	
234	  // Texts written or edited by a person go through the same checks (R11).
235	  async function putContent(texts: ContentTexts): Promise<void> {
236	    const current = detail.value
237	    if (!current) return
238	    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/content`, {
239	      method: 'PUT',
240	      body: texts,
241	      ifMatch: current.version,
242	    })
243	    detail.value = r.data
244	  }
245	
246	  // R32d: every recorded model call of the open campaign, oldest first.
247	  async function loadLLMCalls(): Promise<LLMCall[]> {
248	    const current = detail.value
249	    if (!current) throw new ApiError(0, 'NOT_FOUND', 'no campaign')
250	    return (await request<{ calls: LLMCall[] }>(`/api/campaigns/${current.id}/llm-calls`)).data.calls
251	  }
252	
253	  async function loadPreview(userId?: number): Promise<Preview> {
254	    const current = detail.value
255	    if (!current) throw new ApiError(0, 'NOT_FOUND', 'no campaign')
256	    const q = userId ? `?user_id=${userId}` : ''
257	    return (await request<Preview>(`/api/campaigns/${current.id}/preview${q}`)).data
258	  }
259	
260	  return {
261	    detail, loading, error, load, refresh, patch,
262	    generating, generateSegment, putSegment,
263	    content, generateContent, refreshForContentRetry, putContent, loadPreview, loadLLMCalls,
264	    approve, send,
265	  }
266	})
267	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/api/types.ts"
}
```

#### Araç sonucu

```
1	// Shapes of the API responses (docs/api.md).
2	
3	import type { FieldError } from './client'
4	
5	export type CampaignStatus = 'draft' | 'approved' | 'sending' | 'completed' | 'completed_with_failures'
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
92	export interface ContentVersion {
93	  id: string
94	  seq: number
95	  source: 'llm' | 'human'
96	  content: ContentTexts
97	  warnings: ContentWarning[]
98	  /** Worst-case lengths (Y4). */
99	  lengths: { sms: number; subject: number; body: number }
100	  digest: string
101	  llm?: LLMInfo
102	  created_at: string
103	}
104	
105	/** How the server measures (Y4): footer and the audience's longest values. */
106	export interface ContentEnv {
107	  sms_footer: string
108	  variables: { name: string; fallback: string }[]
109	  bounds: { sms: Record<string, number>; email: Record<string, number> }
110	}
111	
112	/** A soft finding approval must accept by its id (R13g). */
113	export interface ReadyWarning {
114	  id: string
115	  source: 'segment' | 'content'
116	  code: string
117	  params?: Record<string, unknown>
118	}
119	
120	/** Whether a draft can be approved now, measured in the audience of now. */
121	export interface Readiness {
122	  ready: boolean
123	  blockers: { code: string; params?: Record<string, unknown>; errors?: FieldError[] }[]
124	  warnings: ReadyWarning[]
125	}
126	
127	/** The approval record (R13e). */
128	export interface Approval {
129	  approved_at: string
130	  approved_by: string
131	  channels: ChannelName[]
132	  sms_footer: string
133	  accepted_warnings: ReadyWarning[]
134	  note: string | null
135	}
136	
137	export interface CampaignDetail {
138	  id: string
139	  brief: string
140	  channels: ChannelName[]
141	  cta_url: string | null
142	  status: CampaignStatus
143	  version: number
144	  created_at: string
145	  updated_at: string
146	  send_started_at: string | null
147	  completed_at: string | null
148	  generation: { in_progress: boolean }
149	  segment: SegmentVersion | null
150	  content: ContentVersion | null
151	  content_env: ContentEnv | null
152	  readiness: Readiness | null
153	  approval: Approval | null
154	}
155	
156	/** The answer of POST /send. */
157	export interface SendResult {
158	  id: string
159	  status: CampaignStatus
160	  version: number
161	  send_started_at: string
162	  queued: Partial<Record<ChannelName, number>>
163	}
164	
165	export interface Counters {
166	  total: number
167	  pending: number
168	  in_flight: number
169	  retry: number
170	  sent: number
171	  failed: number
172	  skipped: number
173	}
174	
175	/** One channel of the live status (R20a). */
176	export interface ChannelSnapshot extends Counters {
177	  sent_per_s: number
178	  requests_per_s: number
179	  attempts: number
180	  throttled: number
181	}
182	
183	/** The live status of a send (D7, R21a). */
184	export interface Snapshot {
185	  seq: number
186	  campaign_id: string
187	  status: CampaignStatus
188	  version: number
189	  /** Sending, but the worker has not created the messages yet (R14a). */
190	  expanding?: boolean
191	  totals: Counters
192	  channels: Partial<Record<ChannelName, ChannelSnapshot>>
193	  failure_reasons: Record<string, number>
194	  skip_reasons: Record<string, number>
195	  progress: number
196	  as_of: string
197	}
198	
199	export interface Rendered {
200	  user_id?: number
201	  sms: string
202	  sms_length: number
203	  email_subject: string
204	  email_body: string
205	  subject_length: number
206	  body_length: number
207	}
208	
209	export interface Preview {
210	  worst_case: Rendered
211	  recipient: Rendered | null
212	  recipients: { id: number; first_name: string; last_name: string }[]
213	}
214	
215	export interface CampaignSummary {
216	  id: string
217	  brief_excerpt: string
218	  status: CampaignStatus
219	  channels: ChannelName[]
220	  version: number
221	  created_at: string
222	  updated_at: string
223	}
224	
225	export interface City {
226	  code: string
227	  display: string
228	}
229	
230	export interface Meta {
231	  llm: { provider: 'mock' | 'claude'; reason: string; model: string }
232	  limits: { brief_min: number; brief_max: number; sms: number; email_subject: number; email_body: number }
233	  cities: City[]
234	  languages: string[]
235	  segment_fields: { name: string; kind: 'set' | 'count'; ops: string[] }[]
236	  send_rate_per_second?: number
237	}
238	
239	// One recorded model call of a campaign (R32d): what the model produced and
240	// what the validators said. raw_output is data, shown as text only (R30b).
241	export interface LLMCall {
242	  id: string
243	  step: 'segment' | 'content'
244	  run_id: string
245	  attempt: number
246	  kind: 'initial' | 'retry' | 'repair'
247	  outcome: string
248	  provider: string
249	  prompt_version: string
250	  model: string
251	  served_model: string | null
252	  fallback_used: boolean
253	  effort: string
254	  stream: boolean
255	  latency_ms: number
256	  first_event_ms: number | null
257	  http_status: number | null
258	  input_tokens: number | null
259	  output_tokens: number | null
260	  stop_reason: string | null
261	  refusal_category: string | null
262	  error_code: string | null
263	  validation_errors: { path: string; code: string; params?: Record<string, unknown> }[]
264	  raw_output: string | null
265	  created_at: string
266	}
267	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/api/client.ts"
}
```

#### Araç sonucu

```
1	// The one HTTP client of the app. Every request that changes data carries an
2	// Idempotency-Key (D10, D13); edits carry the campaign version as If-Match.
3	// Errors arrive as machine codes (Y24) and are rendered in Turkish by
4	// i18n/errors.ts.
5	
6	export interface FieldError {
7	  path: string
8	  code: string
9	  params?: Record<string, unknown>
10	}
11	
12	export class ApiError extends Error {
13	  readonly status: number
14	  readonly code: string
15	  readonly params: Record<string, unknown>
16	  readonly errors: FieldError[]
17	
18	  constructor(status: number, code: string, message: string, params: Record<string, unknown> = {}, errors: FieldError[] = []) {
19	    super(message)
20	    this.status = status
21	    this.code = code
22	    this.params = params
23	    this.errors = errors
24	  }
25	}
26	
27	export interface RequestOptions {
28	  method?: 'GET' | 'POST' | 'PUT' | 'PATCH'
29	  body?: unknown
30	  /** The campaign version the user saw (sent as If-Match). */
31	  ifMatch?: number
32	  /** Reuse the key when retrying the same user action (R39b). */
33	  idempotencyKey?: string
34	  signal?: AbortSignal
35	}
36	
37	export interface ApiResponse<T> {
38	  data: T
39	  /** The campaign version from the ETag header, when present. */
40	  version: number | null
41	}
42	
43	/** A fresh key: 32 hex characters. */
44	export function newIdempotencyKey(): string {
45	  return crypto.randomUUID().replaceAll('-', '')
46	}
47	
48	interface ErrorEnvelope {
49	  error?: { code?: string; message?: string; params?: Record<string, unknown>; errors?: FieldError[] }
50	}
51	
52	export async function request<T>(path: string, opts: RequestOptions = {}, fetchImpl: typeof fetch = fetch): Promise<ApiResponse<T>> {
53	  const method = opts.method ?? 'GET'
54	  const headers: Record<string, string> = { Accept: 'application/json' }
55	  let body: string | undefined
56	  if (method !== 'GET') {
57	    headers['Content-Type'] = 'application/json'
58	    headers['Idempotency-Key'] = opts.idempotencyKey ?? newIdempotencyKey()
59	    body = JSON.stringify(opts.body ?? {})
60	  }
61	  if (opts.ifMatch !== undefined) headers['If-Match'] = `"${opts.ifMatch}"`
62	
63	  let res: Response
64	  try {
65	    res = await fetchImpl(path, { method, headers, body, signal: opts.signal })
66	  } catch (e) {
67	    if (e instanceof DOMException && e.name === 'AbortError') throw e
68	    throw new ApiError(0, 'NETWORK', 'network error')
69	  }
70	  const text = await res.text()
71	  let json: unknown = null
72	  if (text) {
73	    try {
74	      json = JSON.parse(text)
75	    } catch {
76	      json = null
77	    }
78	  }
79	  if (!res.ok) throw errorFromBody(res.status, res.statusText, json)
80	  const tag = res.headers.get('ETag')
81	  const version = tag ? Number(tag.replaceAll('"', '')) : null
82	  return { data: json as T, version: Number.isFinite(version) ? version : null }
83	}
84	
85	/** The ApiError of an error envelope (or of a body that is not one). */
86	export function errorFromBody(status: number, statusText: string, json: unknown): ApiError {
87	  const err = (json as ErrorEnvelope | null)?.error
88	  return new ApiError(status, err?.code ?? 'INTERNAL', err?.message ?? statusText, err?.params ?? {}, err?.errors ?? [])
89	}
90	
91	/** An error event of a stream, in the envelope's shape. */
92	export function errorFromEvent(data: unknown): ApiError {
93	  return errorFromBody(0, 'stream error', { error: data })
94	}
95	
96	/** Any thrown value as an ApiError (unexpected errors become INTERNAL). */
97	export function toApiError(e: unknown): ApiError {
98	  if (e instanceof ApiError) return e
99	  return new ApiError(0, 'INTERNAL', e instanceof Error ? e.message : 'unexpected error')
100	}
101	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/api/sse.ts"
}
```

#### Araç sonucu

```
1	// Server-sent events over fetch (D7, D23). Content generation is a POST, so
2	// EventSource cannot be used; its automatic reconnect would also start a new,
3	// paid LLM call. SSEParser is pure and tested at every chunk boundary.
4	import { ApiError, errorFromBody, newIdempotencyKey } from './client'
5	
6	export interface SSEEvent {
7	  event: string
8	  data: string
9	}
10	
11	/** Incremental parser: push text as it arrives, get the complete events. */
12	export class SSEParser {
13	  private buf = ''
14	  private event = ''
15	  private data: string[] = []
16	
17	  push(chunk: string): SSEEvent[] {
18	    this.buf += chunk
19	    const out: SSEEvent[] = []
20	    for (;;) {
21	      const m = /\r\n|\n|\r/.exec(this.buf)
22	      if (!m) break
23	      // A lone \r at the end may be the first half of \r\n: wait for more.
24	      if (m[0] === '\r' && m.index === this.buf.length - 1) break
25	      const line = this.buf.slice(0, m.index)
26	      this.buf = this.buf.slice(m.index + m[0].length)
27	      if (line === '') {
28	        if (this.data.length > 0) out.push({ event: this.event || 'message', data: this.data.join('\n') })
29	        this.event = ''
30	        this.data = []
31	        continue
32	      }
33	      if (line.startsWith(':')) continue // comment, e.g. ": ping"
34	      const i = line.indexOf(':')
35	      const field = i < 0 ? line : line.slice(0, i)
36	      let value = i < 0 ? '' : line.slice(i + 1)
37	      if (value.startsWith(' ')) value = value.slice(1)
38	      if (field === 'event') this.event = value
39	      else if (field === 'data') this.data.push(value)
40	    }
41	    return out
42	  }
43	}
44	
45	export interface PostSSEOptions {
46	  body?: unknown
47	  ifMatch?: number
48	  signal?: AbortSignal
49	}
50	
51	/**
52	 * POSTs and reads the event stream. A non-stream answer (an error before the
53	 * stream started) is thrown as an ApiError, like request() does; a broken
54	 * connection is NETWORK.
55	 */
56	export async function postSSE(path: string, opts: PostSSEOptions, onEvent: (e: SSEEvent) => void, fetchImpl: typeof fetch = fetch): Promise<void> {
57	  const headers: Record<string, string> = {
58	    Accept: 'text/event-stream',
59	    'Content-Type': 'application/json',
60	    'Idempotency-Key': newIdempotencyKey(),
61	  }
62	  if (opts.ifMatch !== undefined) headers['If-Match'] = `"${opts.ifMatch}"`
63	  let res: Response
64	  try {
65	    res = await fetchImpl(path, { method: 'POST', headers, body: JSON.stringify(opts.body ?? {}), signal: opts.signal })
66	  } catch (e) {
67	    if (e instanceof DOMException && e.name === 'AbortError') throw e
68	    throw new ApiError(0, 'NETWORK', 'network error')
69	  }
70	  if (!res.ok || !(res.headers.get('Content-Type') ?? '').startsWith('text/event-stream') || !res.body) {
71	    const text = await res.text()
72	    let json: unknown = null
73	    try {
74	      json = text ? JSON.parse(text) : null
75	    } catch {
76	      json = null
77	    }
78	    throw errorFromBody(res.status, res.statusText, json)
79	  }
80	  const reader = res.body.getReader()
81	  const decoder = new TextDecoder()
82	  const parser = new SSEParser()
83	  try {
84	    for (;;) {
85	      const { value, done } = await reader.read()
86	      if (done) break
87	      for (const e of parser.push(decoder.decode(value, { stream: true }))) onEvent(e)
88	    }
89	  } catch (e) {
90	    if (e instanceof DOMException && e.name === 'AbortError') throw e
91	    throw new ApiError(0, 'NETWORK', 'the stream broke')
92	  }
93	  for (const e of parser.push(decoder.decode())) onEvent(e)
94	}
95	
```

### Araç çağrısı: Grep

```
{
 "pattern": "LLMCallsPanel|RATE_LIMITED|retry_after|v-html|innerHTML|insertAdjacentHTML",
 "path": "~/Desktop/case_study_claude/web/src",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
web/src/__tests__/llm-calls.spec.ts:5:import LLMCallsPanel from '../components/LLMCallsPanel.vue'
web/src/__tests__/llm-calls.spec.ts:24:  const w = mount(LLMCallsPanel)
web/src/i18n/errors.ts:38:  RATE_LIMITED: 'Kısa sürede çok fazla üretim başlatıldı. {retry_after} sn sonra tekrar deneyin.',
web/src/views/CampaignView.vue:11:import LLMCallsPanel from '../components/LLMCallsPanel.vue'
web/src/views/CampaignView.vue:172:      <LLMCallsPanel :key="`llm-${store.detail.id}`" />
```

### Araç çağrısı: Grep

```
{
 "pattern": "llmKindLabels|llmOutcomeLabels|llmStepLabels",
 "path": "~/Desktop/case_study_claude/web/src/i18n/tr.ts",
 "output_mode": "content",
 "-n": true,
 "-A": 20
}
```

#### Araç sonucu

```
109:export const llmStepLabels: Record<string, string> = { segment: 'Kitle', content: 'İçerik' }
110:export const llmKindLabels: Record<string, string> = { initial: 'ilk deneme', retry: 'tekrar', repair: 'onarım' }
111:export const llmOutcomeLabels: Record<string, string> = {
112-  valid: 'Geçerli',
113-  invalid: 'Geçersiz: doğrulamadan geçmedi',
114-  uninterpretable: 'Yorumlanamadı',
115-  refusal: 'Model reddetti',
116-  max_tokens: 'Yarım kaldı (uzunluk sınırı)',
117-  retryable_error: 'Geçici hata',
118-  timeout: 'Zaman aşımı',
119-  rejected: 'İstek reddedildi',
120-  canceled: 'İptal edildi',
121-}
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/views/CampaignView.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import { computed, ref, watch } from 'vue'
3	
4	import { toApiError, type ApiError } from '../api/client'
5	import type { ChannelName } from '../api/types'
6	import ApprovalPanel from '../components/ApprovalPanel.vue'
7	import BriefEditor from '../components/BriefEditor.vue'
8	import ChannelToggles from '../components/ChannelToggles.vue'
9	import ContentPanel from '../components/ContentPanel.vue'
10	import ErrorBanner from '../components/ErrorBanner.vue'
11	import LLMCallsPanel from '../components/LLMCallsPanel.vue'
12	import SegmentPanel from '../components/SegmentPanel.vue'
13	import SendDashboard from '../components/SendDashboard.vue'
14	import StatusBadge from '../components/StatusBadge.vue'
15	import { useCampaignStore, type CampaignChanges } from '../stores/campaign'
16	import { useMetaStore } from '../stores/meta'
17	import { countRunes, trimSpace } from '../text/count'
18	
19	const props = defineProps<{ id: string }>()
20	const store = useCampaignStore()
21	const meta = useMetaStore()
22	void meta.load()
23	
24	// The URL is the source of truth: a reload restores the campaign (R1).
25	watch(
26	  () => props.id,
27	  (id) => store.load(id),
28	  { immediate: true },
29	)
30	
31	const saving = ref(false)
32	const saveError = ref<ApiError | null>(null)
33	const editingBrief = ref(false)
34	const draftBrief = ref('')
35	const channels = ref<ChannelName[]>([])
36	watch(
37	  () => store.detail,
38	  (d) => {
39	    if (d) channels.value = [...d.channels]
40	  },
41	  { immediate: true },
42	)
43	
44	// From the send on the campaign cannot be edited (R13b, S8).
45	const locked = computed(() => ['sending', 'completed', 'completed_with_failures'].includes(store.detail?.status ?? ''))
46	
47	const briefValid = computed(() => {
48	  const n = countRunes(trimSpace(draftBrief.value))
49	  return n >= 10 && n <= 2000
50	})
51	
52	async function save(changes: CampaignChanges): Promise<boolean> {
53	  saving.value = true
54	  try {
55	    await store.patch(changes)
56	    saveError.value = null
57	    return true
58	  } catch (e) {
59	    saveError.value = toApiError(e)
60	    return false
61	  } finally {
62	    saving.value = false
63	  }
64	}
65	
66	function startBrief() {
67	  draftBrief.value = store.detail?.brief ?? ''
68	  editingBrief.value = true
69	}
70	
71	async function saveBrief() {
72	  if (await save({ brief: draftBrief.value })) editingBrief.value = false
73	}
74	
75	async function saveChannels(next: ChannelName[]) {
76	  channels.value = [...next]
77	  if (!(await save({ channels: next })) && store.detail) channels.value = [...store.detail.channels]
78	}
79	
80	async function reload() {
81	  saveError.value = null
82	  await store.load(props.id)
83	}
84	</script>
85	
86	<template>
87	  <main class="page">
88	    <RouterLink to="/">
89	      ← Kampanyalar
90	    </RouterLink>
91	    <ErrorBanner
92	      :error="store.error"
93	      retry
94	      @retry="reload"
95	    />
96	    <p v-if="store.loading && !store.detail">
97	      Yükleniyor…
98	    </p>
99	
100	    <template v-if="store.detail">
101	      <div class="title">
102	        <h1>Kampanya</h1>
103	        <StatusBadge :status="store.detail.status" />
104	        <span class="version">sürüm {{ store.detail.version }}</span>
105	      </div>
106	
107	      <ErrorBanner
108	        :error="saveError"
109	        :retry="saveError?.code === 'VERSION_CONFLICT'"
110	        @retry="reload"
111	      />
112	
113	      <section class="card">
114	        <h2>Brief</h2>
115	        <template v-if="!editingBrief">
116	          <p
117	            class="brief"
118	            data-test="brief"
119	          >
120	            {{ store.detail.brief }}
121	          </p>
122	          <div>
123	            <button
124	              type="button"
125	              :disabled="saving || locked"
126	              @click="startBrief"
127	            >
128	              Brief'i düzenle
129	            </button>
130	          </div>
131	        </template>
132	        <template v-else>
133	          <BriefEditor
134	            v-model="draftBrief"
135	            :disabled="saving"
136	          />
137	          <div class="actions">
138	            <button
139	              type="button"
140	              :disabled="saving || !briefValid"
141	              @click="saveBrief"
142	            >
143	              Kaydet
144	            </button>
145	            <button
146	              type="button"
147	              :disabled="saving"
148	              @click="editingBrief = false"
149	            >
150	              Vazgeç
151	            </button>
152	          </div>
153	        </template>
154	        <ChannelToggles
155	          v-model="channels"
156	          :disabled="saving || locked"
157	          @update:model-value="saveChannels"
158	        />
159	        <p
160	          v-if="store.detail.cta_url"
161	          class="cta"
162	        >
163	          Kampanya bağlantısı: {{ store.detail.cta_url }}
164	        </p>
165	      </section>
166	
167	      <SegmentPanel
168	        :busy="saving || locked"
169	        @apply-channels="saveChannels"
170	      />
171	      <ContentPanel :busy="saving || locked" />
172	      <LLMCallsPanel :key="`llm-${store.detail.id}`" />
173	      <ApprovalPanel
174	        v-if="store.detail.status === 'draft' || store.detail.status === 'approved'"
175	        :busy="saving"
176	      />
177	      <SendDashboard
178	        v-if="locked"
179	        :key="store.detail.id"
180	      />
181	    </template>
182	  </main>
183	</template>
184	
185	<style scoped>
186	.title {
187	  display: flex;
188	  align-items: center;
189	  gap: 0.8rem;
190	}
191	.version {
192	  color: #7b8794;
193	  font-size: 0.85rem;
194	}
195	.card {
196	  background: #fff;
197	  border: 1px solid #e4e7eb;
198	  border-radius: 8px;
199	  padding: 1rem 1.2rem;
200	  margin: 1rem 0;
201	  display: grid;
202	  gap: 0.8rem;
203	}
204	.card h2 {
205	  margin: 0;
206	  font-size: 1.1rem;
207	}
208	.brief {
209	  margin: 0;
210	  white-space: pre-wrap;
211	  overflow-wrap: anywhere;
212	}
213	.actions {
214	  display: flex;
215	  gap: 0.6rem;
216	}
217	.cta {
218	  margin: 0;
219	  color: #52606d;
220	  overflow-wrap: anywhere;
221	}
222	</style>
223	
```

### Araç çağrısı: Glob

```
{
 "pattern": "web/src/components/*.vue",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
web/src/components/StatusBadge.vue
web/src/components/CharCounter.vue
web/src/components/BriefEditor.vue
web/src/components/ChannelToggles.vue
web/src/components/ErrorBanner.vue
web/src/components/RuleList.vue
web/src/components/AudienceCounts.vue
web/src/components/ProviderBadge.vue
web/src/components/SegmentWarnings.vue
web/src/components/SegmentValueForm.vue
web/src/components/SegmentPanel.vue
web/src/components/ContentWarnings.vue
web/src/components/RecipientPreview.vue
web/src/components/SendDialog.vue
web/src/components/ApprovalPanel.vue
web/src/components/SendDashboard.vue
web/src/components/ContentEditor.vue
web/src/components/ContentPanel.vue
web/src/components/LLMCallsPanel.vue
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/ErrorBanner.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import { computed } from 'vue'
3	
4	import type { ApiError } from '../api/client'
5	import { errorMessage, fieldMessage } from '../i18n/errors'
6	
7	const props = withDefaults(defineProps<{ error: ApiError | null; retry?: boolean }>(), { retry: false })
8	const emit = defineEmits<{ retry: [] }>()
9	const message = computed(() => (props.error ? errorMessage(props.error.code, props.error.params) : ''))
10	</script>
11	
12	<template>
13	  <div
14	    v-if="error"
15	    class="error"
16	    role="alert"
17	    data-test="error"
18	  >
19	    <p>{{ message }}</p>
20	    <ul v-if="error.errors.length">
21	      <li
22	        v-for="(f, i) in error.errors"
23	        :key="i"
24	      >
25	        {{ fieldMessage(f.code, f.params) }}
26	      </li>
27	    </ul>
28	    <button
29	      v-if="retry"
30	      type="button"
31	      @click="emit('retry')"
32	    >
33	      Tekrar dene
34	    </button>
35	  </div>
36	</template>
37	
38	<style scoped>
39	.error {
40	  border: 1px solid #f29b9b;
41	  background: #fff5f5;
42	  color: #610316;
43	  padding: 0.75rem 1rem;
44	  border-radius: 6px;
45	}
46	.error p {
47	  margin: 0 0 0.4rem;
48	}
49	ul {
50	  margin: 0 0 0.4rem;
51	  padding-left: 1.2rem;
52	}
53	</style>
54	
```

### Araç çağrısı: Grep

```
{
 "pattern": "RateLimited|RATE_LIMITED|LLMRequestRejected|LLM_REQUEST_REJECTED|LLMAuthFailed",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/api/llm_errors_test.go:33:		{scenario: "bad_request", code: "LLM_REQUEST_REJECTED", calls: 1},
backend/internal/api/llm_errors_test.go:34:		{scenario: "billing", code: "LLM_REQUEST_REJECTED", calls: 1},
backend/internal/api/llm_errors_test.go:35:		{scenario: "forbidden", code: "LLM_REQUEST_REJECTED", calls: 1},
backend/internal/api/llm_errors_test.go:36:		{scenario: "model_not_found", code: "LLM_REQUEST_REJECTED", calls: 1},
backend/internal/api/llm_errors_test.go:74:		{"bad_request", "LLM_REQUEST_REJECTED"},
backend/internal/api/llm_errors_test.go:75:		{"billing", "LLM_REQUEST_REJECTED"},
backend/internal/api/ratelimit.go:69:// 429 RATE_LIMITED with Retry-After and the wait in whole seconds.
backend/internal/api/ratelimit.go:79:			a.fail(w, r, apperr.New(apperr.RateLimited, "too many LLM requests from this client").With("retry_after", secs))
backend/internal/api/ratelimit_test.go:14:// minute (here 2). The third gets 429 RATE_LIMITED with Retry-After and the
backend/internal/api/ratelimit_test.go:27:		if r := s.do("POST", "/api/campaigns/"+ids[i]+"/segment", `{}`, a); r.code() == "RATE_LIMITED" {
backend/internal/api/ratelimit_test.go:32:	expectCode(t, r, http.StatusTooManyRequests, "RATE_LIMITED")
backend/internal/api/ratelimit_test.go:43:	if r := s.do("POST", "/api/campaigns/"+ids[3]+"/segment", `{}`, b); r.code() == "RATE_LIMITED" {
backend/internal/apperr/apperr.go:101:	LLMRequestRejected     = "LLM_REQUEST_REJECTED"
backend/internal/apperr/apperr.go:102:	LLMAuthFailed          = "LLM_AUTH_FAILED"
backend/internal/apperr/apperr.go:103:	RateLimited            = "RATE_LIMITED"
backend/internal/apperr/apperr.go:155:	LLMRequestRejected:     http.StatusBadGateway,
backend/internal/apperr/apperr.go:156:	LLMAuthFailed:          http.StatusBadGateway,
backend/internal/apperr/apperr.go:157:	RateLimited:            http.StatusTooManyRequests,
backend/internal/campaign/generate.go:159:		return apperr.New(apperr.LLMRequestRejected, "the LLM API rejected the request").With("status", f.HTTPStatus)
backend/internal/campaign/generate.go:161:		return apperr.New(apperr.LLMAuthFailed, "the LLM API key was not accepted")
backend/internal/e2e/e2e_test.go:231:		if ch.Sent != ch.Accepted || ch.DuplicateAddresses != 0 || ch.DoubleAccept != 0 || ch.RateLimited != 0 ||
backend/internal/testkit/sendcheck.go:23:	RateLimited, Fault429, Peak      int
backend/internal/testkit/sendcheck.go:47:			&c.DoubleAccept, &c.Requests, &c.Attempts, &c.RateLimited, &c.Fault429, &c.Peak); err != nil {
backend/internal/worker/crash_test.go:34:			c.RateLimited != 0 || c.Requests < c.Attempts {
backend/internal/worker/worker_test.go:82:		if c.Sent != c.Accepted || c.DuplicateAddresses != 0 || c.DoubleAccept != 0 || c.RateLimited != 0 || c.Requests != c.Attempts {
```

### Araç çağrısı: Grep

```
{
 "pattern": "bad_request|billing|forbidden|model_not_found|Scenarios",
 "path": "~/Desktop/case_study_claude/backend/internal/mockllm/mockllm.go",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
4:// campaign texts. Scenarios make it fail in each documented way; a brief
38:// Scenarios are the selectable behaviours. A "_once" scenario breaks the first
41:var Scenarios = []string{
49:	"bad_request", "billing", "forbidden", "model_not_found",
191:	if !slices.Contains(Scenarios, scenario) {
192:		writeError(w, badRequest("mock-llm: unknown scenario %q; known: %s", scenario, strings.Join(Scenarios, ", ")))
355:	case "bad_request":
357:	case "billing":
358:		p.fail(402, "billing_error", "your credit balance is too low (mock)")
359:	case "forbidden":
361:	case "model_not_found":
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/mockllm/mockllm.go",
 "offset": 30,
 "limit": 60
}
```

#### Araç sonucu

```
30	
31	// FallbackModel is the model the mock names when it imitates the server-side
32	// refusal fallback.
33	const FallbackModel = "claude-mock-fallback"
34	
35	// InjectedCity is the city value of the sql_injection scenarios.
36	const InjectedCity = "İstanbul'; DROP TABLE users;--"
37	
38	// Scenarios are the selectable behaviours. A "_once" scenario breaks the first
39	// call of every generation; its repair or retry succeeds, so the demo shows
40	// the recovery each time the same brief is generated again.
41	var Scenarios = []string{
42		"ok",
43		"invalid_json", "invalid_json_once",
44		"markdown_fence", "extra_text", "empty", "schema_violation", "empty_rule",
45		"sql_injection", "sql_injection_once",
46		"max_tokens", "refusal", "fallback",
47		"rate_limited", "rate_limited_once", "rate_limited_long", "overloaded", "server_error", "flaky",
48		// Final answers the API gives without a retry (R26d): 400, 402, 403, 404.
49		"bad_request", "billing", "forbidden", "model_not_found",
50		"slow", "uninterpretable",
51		// Content (R12, R8c, R10b) and streams (R7d, R26a).
52		"wrong_discount", "invented_link", "sms_too_long", "sms_too_long_once", "unknown_variable",
53		"stream_error", "stream_error_once", "cut", "slow_stream", "slow_thinking", "stall", "ping_gap",
54	}
55	
56	// Deps are the mock LLM's dependencies.
57	type Deps struct {
58		Log *slog.Logger
59		// Scenario is the default scenario (MOCK_LLM_SCENARIO).
60		Scenario string
61		// SlowDelay is how long the slow scenarios hold a request or a stream;
62		// zero means two minutes.
63		SlowDelay time.Duration
64		// ChunkDelay is the pause between streamed chunks (MOCK_LLM_CHUNK_DELAY_MS).
65		ChunkDelay time.Duration
66		// OnRequest, when set, receives the body of every authenticated
67		// /v1/messages request before it is answered (tests: golden request,
68		// R30d).
69		OnRequest func(body []byte)
70	}
71	
72	// maxBody bounds a request body.
73	const maxBody = 1 << 20
74	
75	// maxSeen bounds the request memory of the "_once" scenarios.
76	const maxSeen = 10000
77	
78	type mock struct {
79		d    Deps
80		mu   sync.Mutex
81		seen map[[32]byte]int
82	}
83	
84	// NewHandler returns the mock LLM's HTTP handler.
85	func NewHandler(d Deps) http.Handler {
86		if d.Scenario == "" {
87			d.Scenario = "ok"
88		}
89		if d.Log == nil {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/mockllm/mockllm.go",
 "offset": 280,
 "limit": 130
}
```

#### Araç sonucu

````
280				p.model = FallbackModel
281				p.blocks = []block{{text: cut}, {fallback: true}}
282			case stream:
283				p.blocks = []block{{text: cut}}
284			default:
285				p.blocks = nil
286			}
287		}
288	
289		switch scenario {
290		case "invalid_json":
291			p.text(brokenJSON)
292		case "invalid_json_once":
293			if !repair {
294				p.text(brokenJSON)
295			}
296		case "markdown_fence":
297			p.text("```json\n" + good() + "\n```")
298		case "extra_text":
299			p.text(good() + "\nUmarım işinize yarar.")
300		case "empty":
301			p.blocks = nil
302		case "schema_violation":
303			extra := `"sql":"SELECT * FROM users"`
304			if task == taskContent {
305				extra = `"html":"<b>indirim</b>"`
306			}
307			p.text(strings.TrimSuffix(good(), "}") + "," + extra + "}")
308		case "empty_rule":
309			if task == taskContent {
310				p.text(`{"sms_text":"","email_subject":"","email_body":""}`)
311			} else {
312				p.text(`{"status":"ok","reason":"","conditions":[],"unmapped":[],"channel_hint":"none"}`)
313			}
314		case "sms_too_long_once":
315			if !repair {
316				p.text(m.output(req, env, "sms_too_long", task, false))
317			}
318		case "sql_injection":
319			p.text(m.output(req, env, scenario, task, true))
320		case "sql_injection_once":
321			p.text(m.output(req, env, scenario, task, !repair))
322		case "max_tokens":
323			// A complete-looking answer, but cut: it must still not be used.
324			p.stop = "max_tokens"
325		case "refusal":
326			refuse()
327		case "fallback":
328			if !req.fallbacks {
329				refuse()
330				break
331			}
332			p.model = FallbackModel
333			text := []rune(good())
334			if stream { // the fallback model continues the text after the hand-over
335				half := len(text) / 2
336				p.blocks = []block{{text: string(text[:half])}, {fallback: true}, {text: string(text[half:])}}
337			} else {
338				p.blocks = []block{{fallback: true}, {text: string(text)}}
339			}
340		case "rate_limited":
341			p.fail(429, "rate_limit_error", "rate limited (mock)")
342			p.headers = map[string]string{"Retry-After": "1"}
343		case "rate_limited_once":
344			if first {
345				p.fail(429, "rate_limit_error", "rate limited (mock)")
346				p.headers = map[string]string{"Retry-After": "1"}
347			}
348		case "rate_limited_long":
349			// A wait longer than any step, as an HTTP date: the step must end
350			// instead of retrying early (D20).
351			p.fail(429, "rate_limit_error", "rate limited for two minutes (mock)")
352			p.headers = map[string]string{"Retry-After": time.Now().Add(2 * time.Minute).UTC().Format(http.TimeFormat)}
353		case "overloaded":
354			p.fail(529, "overloaded_error", "overloaded (mock)")
355		case "bad_request":
356			p.fail(400, "invalid_request_error", "messages: the request is invalid (mock)")
357		case "billing":
358			p.fail(402, "billing_error", "your credit balance is too low (mock)")
359		case "forbidden":
360			p.fail(403, "permission_error", "your API key does not have permission (mock)")
361		case "model_not_found":
362			p.fail(404, "not_found_error", "model: not found (mock)")
363		case "server_error":
364			p.fail(500, "api_error", "internal server error (mock)")
365		case "flaky":
366			// Odd sightings overload, even ones answer broken JSON: retries and
367			// repairs alternate until the call budget ends (D6).
368			if n%2 == 1 {
369				p.fail(529, "overloaded_error", "overloaded (mock)")
370			} else {
371				p.text(brokenJSON)
372			}
373		case "slow":
374			p.delay = m.d.SlowDelay
375		// The stream scenarios touch streamed calls only: the audience step is
376		// not streamed and answers normally, so the scenario shows in the content
377		// step of the UI.
378		case "stream_error", "stream_error_once":
379			if stream && (scenario == "stream_error" || first) {
380				p.errorMid = true
381			}
382		case "cut":
383			if stream {
384				p.cutMid = true
385			}
386		case "slow_stream":
387			if stream {
388				p.firstDelay = m.d.SlowDelay
389			}
390		case "slow_thinking":
391			if stream {
392				p.thinkDelay = m.d.SlowDelay
393			}
394		case "stall":
395			p.stallAt, p.gap = 3, m.d.SlowDelay
396		case "ping_gap":
397			p.pingAt, p.gap = 3, m.d.SlowDelay
398		}
399		return p
400	}
401	
402	// output is the brain's answer for the request's task; inject replaces the
403	// first city value of a segment rule with SQL.
404	func (m *mock) output(req *request, env envelope, scenario, task string, inject bool) string {
405		var v any
406		switch task {
407		case taskSegment:
408			r := segmentRule(env.Brief, cityCodes(req.schema))
409			if scenario == "uninterpretable" {
````

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/.github/workflows/ci.yml"
}
```

#### Araç sonucu

```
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
55	      - name: service logs
56	        if: failure()
57	        run: docker compose logs --no-color --timestamps
58	      - name: stop the stack
59	        if: always()
60	        run: make down
61	
62	  chaos:
63	    name: chaos
64	    runs-on: ubuntu-24.04
65	    timeout-minutes: 40
66	    steps:
67	      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
68	        with:
69	          persist-credentials: false
70	      - name: docker compose up
71	        run: make up
72	      - name: kill the worker, stop the provider and the database, fail every request
73	        run: make chaos
74	      - name: service logs
75	        if: failure()
76	        run: docker compose logs --no-color --timestamps
77	      - name: stop the stack
78	        if: always()
79	        run: make down
80	
81	  images:
82	    name: image scan
83	    runs-on: ubuntu-24.04
84	    timeout-minutes: 30
85	    steps:
86	      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
87	        with:
88	          persist-credentials: false
89	      - name: build the images and scan them (Trivy)
90	        run: make image-scan
91	
92	  secrets:
93	    name: secret scan
94	    runs-on: ubuntu-24.04
95	    timeout-minutes: 10
96	    steps:
97	      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
98	        with:
99	          fetch-depth: 0
100	          persist-credentials: false
101	      - name: gitleaks on the history and the files (ai-sessions/ included)
102	        run: make secrets-scan
103	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/scripts/image-scan.sh"
}
```

#### Araç sonucu

```
1	#!/bin/sh
2	# R36a: scans the images of the stack for known vulnerabilities with Trivy,
3	# pinned by digest: the images compose builds (backend services and web) and
4	# the pinned postgres image. An image is saved to a tar and scanned from a
5	# read-only mount: the scanner gets no Docker socket. HIGH and CRITICAL
6	# findings that have a fix are listed; a CRITICAL one fails the scan.
7	# Findings without a fix are skipped (nothing to do but wait for the base
8	# image). Accepted exceptions are in scripts/image-scan/<service>.ignore,
9	# each with its reason. Needs docker and network: Trivy downloads its
10	# vulnerability database into a cache volume. Usage: make image-scan.
11	set -u
12	
13	root=$(cd "$(dirname "$0")/.." && pwd)
14	trivy=aquasec/trivy:0.76.2@sha256:8f6bb947dbc528902e11f2f5be52f7b519f6a39d5d148f41166f2040499768fb
15	project=${COMPOSE_PROJECT_NAME:-scc}
16	work=$(mktemp -d)
17	trap 'rm -rf "$work"' EXIT
18	fail=0
19	
20	if ! docker compose -f "$root/compose.yaml" build --quiet >"$work/build.log" 2>&1; then
21		tail -20 "$work/build.log"
22		echo "FAIL the images do not build"
23		exit 1
24	fi
25	postgres=$(sed -n 's/^ *image: *\(postgres:[^ ]*\) *$/\1/p' "$root/compose.yaml" | head -n 1)
26	docker pull --quiet "$postgres" >/dev/null || {
27		echo "FAIL cannot pull $postgres"
28		exit 1
29	}
30	
31	scan() { # scan <service> <args...>
32		svc=$1
33		shift
34		ignore=""
35		if [ -f "$root/scripts/image-scan/$svc.ignore" ]; then
36			cp "$root/scripts/image-scan/$svc.ignore" "$work/ignore"
37			ignore="--ignorefile /scan/ignore"
38		fi
39		# shellcheck disable=SC2086
40		docker run --rm -v "$work:/scan:ro" -v scc-trivy-cache:/root/.cache "$trivy" image --quiet \
41			--input /scan/image.tar --scanners vuln --ignore-unfixed $ignore "$@"
42	}
43	
44	for pair in "postgres=$postgres" "api=$project-api" "worker=$project-worker" "mock-llm=$project-mock-llm" \
45		"mock-provider=$project-mock-provider" "migrate-seed=$project-migrate-seed" "web=$project-web"; do
46		svc=${pair%%=*}
47		ref=${pair#*=}
48		echo "== $svc ($ref)"
49		rm -f "$work/ignore"
50		if ! docker save -o "$work/image.tar" "$ref"; then
51			echo "FAIL cannot save $ref"
52			fail=1
53			continue
54		fi
55		if ! scan "$svc" --severity HIGH,CRITICAL --format table; then
56			echo "FAIL the scan of $svc did not run"
57			fail=1
58		elif ! scan "$svc" --skip-db-update --severity CRITICAL --exit-code 1 --format table >/dev/null; then
59			echo "FAIL $svc has a CRITICAL vulnerability with a fix"
60			fail=1
61		else
62			echo "ok   $svc: no CRITICAL vulnerability with a fix"
63		fi
64		rm -f "$work/image.tar"
65	done
66	[ "$fail" = 0 ] && echo "image-scan: passed" || echo "image-scan: FAILED"
67	exit $fail
68	
```

### Araç çağrısı: Glob

```
{
 "pattern": "scripts/image-scan/*",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
scripts/image-scan/postgres.ignore
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/compose.yaml"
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
177	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/scripts/image-scan/postgres.ignore"
}
```

#### Araç sonucu

```
1	# Accepted findings of the pinned postgres image (make image-scan, R36a).
2	# Every line names the finding, where it sits and why it does not apply.
3	
4	# Go's crypto/tls certificate validation, in gosu 1.20 (built with Go
5	# 1.24.6). gosu only switches to the postgres user and execs the server; it
6	# opens no TLS connection. postgres:16-alpine of 2026-11-18 (the pinned
7	# digest) is the newest and still ships this gosu. Check again when the
8	# image is updated.
9	CVE-2025-68121
10	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/scripts/smoke-live.sh"
}
```

#### Araç sonucu

```
1	#!/bin/sh
2	# R28f: one command for someone with an Anthropic API key. Runs the sample
3	# brief's two LLM steps (audience rule, then the streamed content) through
4	# the running stack and the real Claude API, and prints what each call did
5	# (model, outcome, attempts, latency, tokens). Nothing is sent to anyone.
6	#
7	# Usage: put the key in .env (see .env.example), make up, make smoke-live.
8	# Without a key the stack uses the mock and this command stops with exit 2;
9	# SMOKE_LIVE_DRY_RUN=1 runs the same steps against the mock (to test this
10	# script). The key never appears in the output.
11	set -u
12	
13	port="${WEB_PORT:-8088}"
14	base="http://127.0.0.1:${port}"
15	root=$(cd "$(dirname "$0")/.." && pwd)
16	work=$(mktemp -d)
17	trap 'rm -rf "$work"' EXIT
18	
19	newkey() { od -An -N12 -tx1 /dev/urandom | tr -d ' \n'; }
20	psql_at() { docker compose -f "$root/compose.yaml" exec -T postgres psql -U scc_migrator -d scc -AtqF ' | ' -v ON_ERROR_STOP=1 "$@"; }
21	
22	if ! curl -sS --max-time 10 -o "$work/meta" "$base/api/meta"; then
23		echo "FAIL the stack does not answer on $base (make up first)"
24		exit 1
25	fi
26	provider=$(grep -o '"provider":"[a-z]*"' "$work/meta" | head -n 1 | cut -d'"' -f4)
27	model=$(grep -o '"model":"[^"]*"' "$work/meta" | head -n 1 | cut -d'"' -f4)
28	if [ "$provider" != claude ]; then
29		if [ -z "${SMOKE_LIVE_DRY_RUN:-}" ]; then
30			echo "smoke-live needs an Anthropic API key: the stack uses the $provider LLM."
31			echo "Put the key in .env (see .env.example), run make up, then make smoke-live again."
32			exit 2
33		fi
34		echo "dry run against the $provider LLM (SMOKE_LIVE_DRY_RUN)"
35	fi
36	echo "provider: $provider, model: $model"
37	
38	printf '%s' '{"brief": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'"'"'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."}' >"$work/create.json"
39	printf '{}' >"$work/empty.json"
40	post() { # post <path> <if-match or ""> <max-time> <body-file>: prints the status
41		curl -sS --max-time "${3:-20}" -o "$work/out" -D "$work/headers" -w '%{http_code}' -X POST \
42			-H 'Content-Type: application/json' -H "Idempotency-Key: $(newkey)" ${2:+-H "If-Match: \"$2\""} \
43			--data-binary "@$4" "$base$1"
44	}
45	
46	fail=0
47	code=$(post /api/campaigns "" 20 "$work/create.json")
48	id=$(tr -d '\r' <"$work/headers" | sed -n 's#^[Ll]ocation: /api/campaigns/\([0-9a-f-]\{36\}\)$#\1#p')
49	if [ "$code" != 201 ] || [ -z "$id" ]; then
50		echo "FAIL create the campaign: $code"
51		exit 1
52	fi
53	echo "campaign $id (open it at $base/kampanyalar/$id)"
54	
55	# 1. The audience rule: up to 100 s with retries and repairs (D20).
56	code=$(post "/api/campaigns/$id/segment" 1 110 "$work/empty.json")
57	if [ "$code" = 200 ]; then
58		echo "ok   audience rule: $(grep -o '"reachable":[0-9]*' "$work/out" | head -n 2 | cut -d: -f2 | tr '\n' ' ')reachable (sms, e-mail)"
59	else
60		echo "FAIL audience rule: $code $(grep -o '"code":"[A-Z_]*"' "$work/out" | head -n 1)"
61		fail=1
62	fi
63	
64	# 2. The content, streamed (up to 90 s per call, D23).
65	if [ "$fail" = 0 ]; then
66		curl -sS -N --max-time 200 -o "$work/stream" -X POST -H 'Content-Type: application/json' \
67			-H "Idempotency-Key: $(newkey)" -H 'If-Match: "2"' --data-binary "@$work/empty.json" \
68			"$base/api/campaigns/$id/content"
69		deltas=$(grep -c '^event: field_delta' "$work/stream")
70		if tail -n 3 "$work/stream" | grep -q '^event: result'; then
71			echo "ok   content: streamed in $deltas pieces, validated and saved"
72		else
73			echo "FAIL content: $(grep -A1 '^event: error' "$work/stream" | grep -o '"code":"[A-Z_]*"' | head -n 1)"
74			fail=1
75		fi
76	fi
77	
78	# What every call did, from llm_calls (R32). The raw output stays there.
79	echo "calls:"
80	printf '%s\n' "SELECT step, attempt, kind, outcome, coalesce(served_model, model), fallback_used,
81		latency_ms || ' ms', coalesce(first_event_ms || ' ms', '-'), coalesce(input_tokens, 0) || '/' || coalesce(output_tokens, 0) || ' tokens',
82		coalesce(error_code, '')
83		FROM llm_calls WHERE campaign_id = :'id' ORDER BY created_at" | psql_at -v id="$id" | sed 's/^/     /'
84	
85	if [ "$fail" != 0 ]; then
86		echo "smoke-live: FAILED. LLM_REQUEST_REJECTED means the API refused a request field;"
87		echo "if LLM_REFUSAL_FALLBACK=on, set it back to off (the default) and try again."
88		exit 1
89	fi
90	echo "smoke-live: passed"
91	
```

### Araç çağrısı: Grep

```
{
 "pattern": "smoke-live|image-scan|SMOKE_LIVE",
 "path": "~/Desktop/case_study_claude/Makefile",
 "output_mode": "content",
 "-n": true,
 "-C": 4
}
```

#### Araç sonucu

```
17-GO_IMAGE   := golang:1.27.4-trixie@sha256:430985542100b871e108ccc00e8dcc5eef08ca14ee5825e98ebf563d8ffec4ee
18-NODE_IMAGE := node:26.13.1-alpine3.24@sha256:6bd9ab43c0ec0190ca7b2d193906cb8b7edf6e7f4afa43ddeccd6452710bffb5
19-ACTIONLINT_IMAGE := rhysd/actionlint:1.7.12@sha256:b1934ee5f1c509618f2508e6eb47ee0d3520686341fec936f3b79331f9315667
20-
21:.PHONY: help up down reset logs ps test lint actionlint smoke api-smoke send-check metrics chaos provider-faults scale-check smoke-live image-scan verify docs-check scrub-check secrets-scan hooks go-tidy web-lock psql
22-
23-help: ## Show this help
24-	@awk 'BEGIN {FS = ":.*## "; printf "Usage: make <target>\n\nTargets:\n"} /^[a-zA-Z0-9_.-]+:[^=]*## / {printf "  %-12s %s\n", $$1, $$2}' Makefile
25-
--
78-
79-chaos: ## Break the running stack on purpose (worker kill, outages, 100% faults, rate); STEP=<steps>
80-	@sh scripts/chaos.sh $(STEP)
81-
82:image-scan: ## Scan the stack's images for known vulnerabilities (Trivy; needs network); fails on a fixable CRITICAL
83:	@sh scripts/image-scan.sh
84-
85:smoke-live: ## With an Anthropic API key: the sample brief's audience and content through the real API (no send)
86:	@sh scripts/smoke-live.sh
87-
88-scale-check: ## R37b: count and queuing times with 100,000 users in a separate compose project
89-	@sh scripts/scale-check.sh
90-
```

### Araç çağrısı: Grep

```
{
 "pattern": "psql|scc_migrator|scc_app",
 "path": "~/Desktop/case_study_claude/scripts",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
scripts/api-smoke.sh:5:# run with psql inside the postgres container, so the host parses no JSON.
scripts/api-smoke.sh:51:psql_at() { docker compose exec -T postgres psql -U scc_migrator -d scc -AtqF ' ' -v ON_ERROR_STOP=1 "$@"; }
scripts/api-smoke.sh:62:# sql <query> [name=value...]: runs a query read from stdin, so psql binds the
scripts/api-smoke.sh:71:	printf '%s\n' "$query" | psql_at "$@"
scripts/api-smoke.sh:150:want=$(psql_at <"$root/backend/internal/testkit/sample_brief.sql")
scripts/chaos.sh:69:psql_at() { $compose exec -T postgres psql -U scc_migrator -d scc -AtqF ' ' -v ON_ERROR_STOP=1 "$@"; }
scripts/chaos.sh:71:sql() { # sql <query> [name=value...]: values are bound as psql variables
scripts/chaos.sh:78:	printf '%s\n' "$query" | psql_at "$@"
scripts/clean-clone-check.sh:37:	docker compose -p "$project" exec -T postgres psql -U scc_migrator -d scc -Atc \
scripts/scale-check.sh:29:# sql <query> [name=value...]: values are bound as psql variables (:'name').
scripts/scale-check.sh:37:	printf '%s\n' "$query" | compose exec -T postgres psql -U scc_migrator -d scc -Atq "$@"
scripts/send-check.sh:11:# file the Go tests run, through psql in the postgres container; the host
scripts/send-check.sh:39:psql_at() {
scripts/send-check.sh:40:	docker compose -f "$root/compose.yaml" exec -T postgres psql -U scc_migrator -d scc -AtqF ' ' -v ON_ERROR_STOP=1 "$@"
scripts/send-check.sh:49:	coalesce(:'stats'::jsonb #>> '{channels,email,sent}', '0')" | psql_at -v stats="$stats"); then
scripts/send-check.sh:57:} | psql_at -v id="$id"); then
scripts/smoke-live.sh:20:psql_at() { docker compose -f "$root/compose.yaml" exec -T postgres psql -U scc_migrator -d scc -AtqF ' | ' -v ON_ERROR_STOP=1 "$@"; }
scripts/smoke-live.sh:83:	FROM llm_calls WHERE campaign_id = :'id' ORDER BY created_at" | psql_at -v id="$id" | sed 's/^/     /'
```

### Araç çağrısı: Grep

```
{
 "pattern": "smoke-live|SMOKE_LIVE|image-scan",
 "path": "~/Desktop/case_study_claude/backend",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/config/config.go:55:	{Name: "LLM_REFUSAL_FALLBACK", Default: "off", Services: []Service{API}, Description: "off: a refusal ends the step; on: a refused request is answered by a fallback model (beta field, never tried against the real API; turn on only with a key and make smoke-live)."},
backend/internal/policy/ci_test.go:61:		"images":  {"make image-scan"},
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/scripts/api-smoke.sh"
}
```

#### Araç sonucu

```
1	#!/bin/sh
2	# Runs the sample brief through the running stack the way the browser does:
3	# over nginx on 127.0.0.1:${WEB_PORT}. Numbers are compared with the
4	# hand-written reference query (backend/internal/testkit/sample_brief.sql),
5	# run with psql inside the postgres container, so the host parses no JSON.
6	# Needs only docker and curl. Usage: make api-smoke (honours WEB_PORT and
7	# COMPOSE_PROJECT_NAME). With the mock LLM it then approves and sends the
8	# sample brief and the demo brief, and runs the send-check on both (D24).
9	# Last, on the now quiet stack, it times a send to the whole seed (R14a) on
10	# the production build, through nginx; the send no longer grows with the
11	# audience, the worker creates the messages (D24).
12	set -u
13	
14	port="${WEB_PORT:-8088}"
15	base="http://127.0.0.1:${port}"
16	root=$(cd "$(dirname "$0")/.." && pwd)
17	work=$(mktemp -d)
18	trap 'rm -rf "$work"' EXIT
19	fail=0
20	
21	ok() { echo "ok   $1"; }
22	bad() {
23		echo "FAIL $1"
24		if [ -s "$work/out" ]; then sed -n '1,3p' "$work/out" | cut -c1-300; fi
25		fail=1
26	}
27	expect() { # expect <name> <condition...>
28		name=$1
29		shift
30		if "$@" >/dev/null 2>&1; then ok "$name"; else bad "$name"; fi
31	}
32	
33	newkey() { od -An -N12 -tx1 /dev/urandom | tr -d ' \n'; }
34	
35	# call <method> <path> <body-file or -> [curl args...]: prints the status;
36	# the body lands in $work/out, the headers in $work/headers. max_time bounds
37	# the request; an LLM step needs up to 100 s (D20), so its calls raise it.
38	max_time=20
39	llm_max_time=110
40	call() {
41		method=$1 path=$2 body=$3
42		shift 3
43		if [ "$body" = "-" ]; then
44			curl -sS --max-time "$max_time" -o "$work/out" -D "$work/headers" -w '%{http_code}' -X "$method" "$@" "$base$path"
45		else
46			curl -sS --max-time "$max_time" -o "$work/out" -D "$work/headers" -w '%{http_code}' -X "$method" \
47				-H 'Content-Type: application/json' -H "Idempotency-Key: $(newkey)" --data-binary "@$body" "$@" "$base$path"
48		fi
49	}
50	
51	psql_at() { docker compose exec -T postgres psql -U scc_migrator -d scc -AtqF ' ' -v ON_ERROR_STOP=1 "$@"; }
52	
53	# call_key <key> <method> <path> <body-file> [curl args...]: call with a
54	# given Idempotency-Key, to repeat a request (D13).
55	call_key() {
56		key=$1 method=$2 path=$3 body=$4
57		shift 4
58		curl -sS --max-time "$max_time" -o "$work/out" -D "$work/headers" -w '%{http_code}' -X "$method" \
59			-H 'Content-Type: application/json' -H "Idempotency-Key: $key" --data-binary "@$body" "$@" "$base$path"
60	}
61	
62	# sql <query> [name=value...]: runs a query read from stdin, so psql binds the
63	# values as variables (:'name'); no value is pasted into the SQL text.
64	sql() {
65		query=$1
66		shift
67		for kv in "$@"; do
68			set -- "$@" -v "$kv"
69			shift
70		done
71		printf '%s\n' "$query" | psql_at "$@"
72	}
73	
74	cat >"$work/create.json" <<'EOF'
75	{"brief": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."}
76	EOF
77	cat >"$work/rule.json" <<'EOF'
78	{"conditions": [
79	  {"field": "city", "op": "in", "values": ["İstanbul"]},
80	  {"field": "cart_add_count", "op": "gte", "value": 1, "window_days": 30},
81	  {"field": "purchase_count", "op": "eq", "value": 0, "window_days": 30}
82	]}
83	EOF
84	cat >"$work/injection.json" <<'EOF'
85	{"brief": "İstanbul'daki kullanıcılara indirim hatırlatması gönder [mock:sql_injection]"}
86	EOF
87	cat >"$work/wrong_discount.json" <<'EOF'
88	{"brief": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. [mock:wrong_discount]"}
89	EOF
90	cat >"$work/invented_link.json" <<'EOF'
91	{"brief": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. [mock:invented_link]"}
92	EOF
93	cat >"$work/demo.json" <<'EOF'
94	{"brief": "Türkçe konuşan ve son 6 ayda alışveriş yapan kullanıcılara SMS ve e-posta ile %10 indirim duyurusu gönder."}
95	EOF
96	cat >"$work/everyone_brief.json" <<'EOF'
97	{"brief": "Herkese yeni sezon duyurusu gönder, kısa ve samimi olsun."}
98	EOF
99	printf '{"conditions":[{"field":"language","op":"in","values":["tr","en"]}]}' >"$work/everyone.json"
100	cat >"$work/everyone_content.json" <<'EOF'
101	{"sms_text": "{{first_name}}, yeni sezon başladı!", "email_subject": "Yeni sezon",
102	 "email_body": "Merhaba {{first_name}},\n\nYeni sezon başladı."}
103	EOF
104	printf '{"channels":["sms","email"]}' >"$work/patch.json"
105	printf '{}' >"$work/empty.json"
106	# The agreed rule of the sample brief (Y2), compared as jsonb (R2b).
107	want_rule='[{"field":"city","op":"in","values":["istanbul"]},{"field":"cart_add_count","op":"gte","value":1,"window_days":30},{"field":"purchase_count","op":"eq","value":0,"window_days":30}]'
108	
109	# 1. The SPA's view of the server (R28g). With the real Claude the exact
110	# checks are skipped: its rule may differ, and the smoke makes one real call.
111	code=$(call GET /api/meta -)
112	expect "meta answers and names the LLM provider" sh -c "[ '$code' = 200 ] && grep -Eq '\"provider\":\"(mock|claude)\"' '$work/out'"
113	provider=mock
114	if grep -q '"provider":"claude"' "$work/out"; then
115		provider=claude
116		echo "note provider is claude: exact rule checks and mock scenarios are skipped"
117	fi
118	
119	# 2. The request gate, through nginx (D10, R36b).
120	code=$(call GET /api/meta - -H 'Host: evil.example')
121	expect "a foreign Host is refused (DNS rebinding)" sh -c "[ '$code' = 403 ] && grep -q HOST_NOT_ALLOWED '$work/out'"
122	code=$(call POST /api/campaigns "$work/create.json" -H 'Origin: http://evil.example')
123	expect "a foreign Origin is refused (CSRF)" sh -c "[ '$code' = 403 ] && grep -q ORIGIN_NOT_ALLOWED '$work/out'"
124	code=$(curl -sS --max-time 20 -o "$work/out" -w '%{http_code}' -X POST -H 'Content-Type: text/plain' \
125		-H "Idempotency-Key: $(newkey)" --data-binary "@$work/create.json" "$base/api/campaigns")
126	expect "a non-JSON body is refused" sh -c "[ '$code' = 415 ]"
127	code=$(curl -sS --max-time 20 -o "$work/out" -w '%{http_code}' -X POST -H 'Content-Type: application/json' \
128		--data-binary "@$work/create.json" "$base/api/campaigns")
129	expect "a request without Idempotency-Key is refused" sh -c "[ '$code' = 400 ] && grep -q IDEMPOTENCY_KEY_REQUIRED '$work/out'"
130	
131	# 3. Create the campaign; the id comes from the Location header.
132	code=$(call POST /api/campaigns "$work/create.json")
133	id=$(tr -d '\r' <"$work/headers" | sed -n 's#^[Ll]ocation: /api/campaigns/\([0-9a-f-]\{36\}\)$#\1#p')
134	expect "the sample brief creates a draft" sh -c "[ '$code' = 201 ] && [ -n '$id' ]"
135	if [ -z "$id" ]; then
136		echo "sample brief: stopped, no campaign"
137		exit 1
138	fi
139	
140	# 4. Read and edit it with the version seen (D13, S7).
141	code=$(call GET "/api/campaigns/$id" -)
142	expect "the campaign reads back with ETag 1" sh -c "[ '$code' = 200 ] && tr -d '\r' <'$work/headers' | grep -qix 'etag: \"1\"'"
143	code=$(call PATCH "/api/campaigns/$id" "$work/patch.json" -H 'If-Match: "1"')
144	expect "an edit with the current version succeeds" sh -c "[ '$code' = 200 ] && tr -d '\r' <'$work/headers' | grep -qix 'etag: \"2\"'"
145	code=$(call PATCH "/api/campaigns/$id" "$work/patch.json" -H 'If-Match: "1"')
146	expect "an edit with a stale version is refused" sh -c "[ '$code' = 409 ] && grep -q VERSION_CONFLICT '$work/out'"
147	
148	# 5. The LLM turns the brief into the audience rule (R2b); the counts equal
149	# the reference query (R4b).
150	want=$(psql_at <"$root/backend/internal/testkit/sample_brief.sql")
151	latest="FROM segment_versions WHERE campaign_id = :'id' ORDER BY seq DESC LIMIT 1"
152	max_time=$llm_max_time
153	code=$(call POST "/api/campaigns/$id/segment" "$work/empty.json" -H 'If-Match: "2"')
154	max_time=20
155	expect "the LLM produces the audience rule" sh -c "[ '$code' = 200 ] && tr -d '\r' <'$work/headers' | grep -qix 'etag: \"3\"'"
156	if [ "$provider" = mock ]; then
157		got=$(sql "SELECT (rule->'conditions') = :'want'::jsonb $latest" id="$id" want="$want_rule")
158		expect "the rule is the agreed one (Y2)" sh -c "[ '$got' = t ]"
159		got=$(sql "SELECT counts->'sms'->>'reachable', counts->'email'->>'reachable' $latest" id="$id")
160		expect "its counts equal the reference query ($want)" sh -c "[ -n '$want' ] && [ '$got' = '$want' ]"
161	fi
162	
163	# 6. A person corrects the values (Y7): same validator, new version.
164	code=$(call PUT "/api/campaigns/$id/segment" "$work/rule.json" -H 'If-Match: "3"')
165	expect "the corrected rule is accepted" sh -c "[ '$code' = 200 ]"
166	got=$(sql "SELECT counts->'sms'->>'reachable', counts->'email'->>'reachable' $latest" id="$id")
167	expect "the counts equal the reference query ($want)" sh -c "[ -n '$want' ] && [ '$got' = '$want' ]"
168	
169	# 7. A model that puts SQL into a rule value is refused by the validator; the
170	# value never reaches SQL (R30a, R3b).
171	if [ "$provider" = mock ]; then
172		users=$(sql "SELECT count(*) FROM users")
173		code=$(call POST /api/campaigns "$work/injection.json")
174		inj=$(tr -d '\r' <"$work/headers" | sed -n 's#^[Ll]ocation: /api/campaigns/\([0-9a-f-]\{36\}\)$#\1#p')
175		max_time=$llm_max_time
176		code=$(call POST "/api/campaigns/$inj/segment" "$work/empty.json" -H 'If-Match: "1"')
177		max_time=20
178		expect "SQL in a generated city value is refused (422 LLM_OUTPUT_INVALID, UNKNOWN_CITY)" sh -c \
179			"[ '$code' = 422 ] && grep -q LLM_OUTPUT_INVALID '$work/out' && grep -q UNKNOWN_CITY '$work/out' && grep -qF 'DROP TABLE users' '$work/out'"
180		after=$(sql "SELECT count(*) FROM users")
181		versions=$(sql "SELECT count(*) FROM segment_versions WHERE campaign_id = :'id'" id="$inj")
182		expect "users unchanged ($users), no segment version written" sh -c "[ -n '$users' ] && [ '$after' = '$users' ] && [ '$versions' = 0 ]"
183	fi
184	
185	# stream <campaign id> <version>: POSTs /content and keeps the whole event
186	# stream in $work/stream; prints "time to first byte, total time" (curl).
187	stream() {
188		curl -sS -N --max-time "$llm_max_time" -o "$work/stream" -w '%{time_starttransfer} %{time_total}' -X POST \
189			-H 'Content-Type: application/json' -H "Idempotency-Key: $(newkey)" -H "If-Match: \"$2\"" \
190			--data-binary "@$work/empty.json" "$base/api/campaigns/$1/content"
191	}
192	
193	# 8. The SMS and the e-mail stream through nginx, unbuffered (R7b, R7e): many
194	# pieces, the first byte well before the last; the stream ends with the
195	# validated result (R7c).
196	timing=$(stream "$id" 4)
197	deltas=$(grep -c '^event: field_delta' "$work/stream")
198	expect "the content streams in pieces ($deltas field deltas) and ends with a result" sh -c \
199		"[ '$deltas' -ge 5 ] && tail -n 3 '$work/stream' | grep -q '^event: result'"
200	set -- $timing
201	expect "nginx does not buffer the stream (first byte at ${1:-?} s, last at ${2:-?} s)" \
202		awk -v a="${1:-0}" -v b="${2:-0}" 'BEGIN { exit !(b - a >= 1) }'
203	if [ "$provider" = mock ]; then
204		got=$(sql "SELECT warnings = '[]'::jsonb FROM content_versions WHERE campaign_id = :'id' ORDER BY seq DESC LIMIT 1" id="$id")
205		expect "the sample brief's content raises no R12 warning" sh -c "[ '$got' = t ]"
206	fi
207	code=$(call GET "/api/campaigns/$id/preview" -)
208	smslen=$(grep -o '"sms_length":[0-9]*' "$work/out" | head -n 1 | cut -d: -f2)
209	subjlen=$(grep -o '"subject_length":[0-9]*' "$work/out" | head -n 1 | cut -d: -f2)
210	expect "in the worst case the SMS fits 160 (${smslen:-?}) and the subject 80 (${subjlen:-?})" sh -c \
211		"[ '$code' = 200 ] && [ -n '$smslen' ] && [ '$smslen' -le 160 ] && [ -n '$subjlen' ] && [ '$subjlen' -le 80 ]"
212	
213	# 9. The two R12 scenarios: a discount the brief does not give and a made-up
214	# link are saved with warnings the UI shows (R12a, R12b).
215	if [ "$provider" = mock ]; then
216		for pair in wrong_discount:PERCENT_NOT_IN_BRIEF invented_link:URL_NOT_IN_BRIEF; do
217			scenario=${pair%%:*}
218			warning=${pair#*:}
219			code=$(call POST /api/campaigns "$work/$scenario.json")
220			other=$(tr -d '\r' <"$work/headers" | sed -n 's#^[Ll]ocation: /api/campaigns/\([0-9a-f-]\{36\}\)$#\1#p')
221			code=$(call PUT "/api/campaigns/$other/segment" "$work/rule.json" -H 'If-Match: "1"')
222			stream "$other" 2 >/dev/null
223			expect "[mock:$scenario] warns $warning" sh -c \
224				"tail -n 3 '$work/stream' | grep -q '^event: result' && tail -n 3 '$work/stream' | grep -q '$warning'"
225		done
226	fi
227	
228	# 10. Live status, through nginx: the first snapshot arrives at once (R21b).
229	curl -sN --max-time 3 "$base/api/campaigns/$id/events" >"$work/events" 2>/dev/null
230	expect "the event stream sends a snapshot" grep -q '^event: snapshot' "$work/events"
231	code=$(call GET "/api/campaigns/$id/stats" -)
232	expect "stats answer for the campaign" sh -c "[ '$code' = 200 ] && grep -q '\"status\":\"draft\"' '$work/out'"
233	
234	# wait_done <id> <seconds>: follows /stats until the campaign completes;
235	# prints the last status.
236	wait_done() {
237		i=0
238		s=""
239		while [ "$i" -lt "$2" ]; do
240			call GET "/api/campaigns/$1/stats" - >/dev/null
241			s=$(grep -o '"status":"[a-z_]*"' "$work/out" | head -n 1 | cut -d'"' -f4)
242			case $s in completed*) break ;; esac
243			sleep 1
244			i=$((i + 1))
245		done
246		echo "$s"
247	}
248	
249	# json <file> <path>: a value of a JSON answer, read by jsonb in the container.
250	json() { sql "SELECT :'body'::jsonb #>> :'path'::text[]" body="$(cat "$1")" path="$2"; }
251	
252	# approve_as_seen <id> <version>: accepts every warning the campaign shows,
253	# with a reason when there are any, and approves it; prints the status.
254	approve_as_seen() {
255		call GET "/api/campaigns/$1" - >/dev/null
256		acks=$(sql "SELECT coalesce(jsonb_agg(w->'id'), '[]'::jsonb) FROM jsonb_array_elements(coalesce(:'body'::jsonb #> '{readiness,warnings}', '[]'::jsonb)) w" body="$(cat "$work/out")")
257		if [ "$acks" = "[]" ]; then
258			printf '{}' >"$work/approve.json"
259		else
260			printf '{"acks": %s, "note": "Demo: bilerek geniş kitle."}' "$acks" >"$work/approve.json"
261		fi
262		call POST "/api/campaigns/$1/approve" "$work/approve.json" -H "If-Match: \"$2\""
263	}
264	
265	status=draft
266	peaks="? ?"
267	send_ms="?"
268	if [ "$provider" = mock ]; then
269		# 11. Approval: nothing to accept; the same request again gets the same
270		# answer, not a second approval (R13, R33a, D13).
271		key=$(newkey)
272		code=$(call_key "$key" POST "/api/campaigns/$id/approve" "$work/empty.json" -H 'If-Match: "5"')
273		cp "$work/out" "$work/approved"
274		again=$(call_key "$key" POST "/api/campaigns/$id/approve" "$work/empty.json" -H 'If-Match: "5"')
275		expect "the sample campaign is approved; the same request gets the same answer" sh -c \
276			"[ '$code' = 200 ] && [ '$again' = 200 ] && cmp -s '$work/approved' '$work/out' && grep -q '\"status\":\"approved\"' '$work/out'"
277	
278		# 12. Send: the reachable audience is queued (R4c, R14a); a second send
279		# is refused (R33b).
280		code=$(call POST "/api/campaigns/$id/send" "$work/empty.json" -H 'If-Match: "5"')
281		queued="$(json "$work/out" '{queued,sms}') $(json "$work/out" '{queued,email}')"
282		expect "the send is accepted and queues the reachable audience ($queued)" sh -c "[ '$code' = 202 ] && [ '$queued' = '$want' ]"
283		code=$(call POST "/api/campaigns/$id/send" "$work/empty.json" -H 'If-Match: "5"')
284		expect "a second send is refused" sh -c "[ '$code' = 409 ]"
285	
286		# 13. The dashboard's source follows the send until it completes (R20e).
287		status=$(wait_done "$id" 180)
288		expect "the sample campaign completes ($status)" sh -c "case '$status' in completed*) true ;; *) false ;; esac"
289	
290		# 14. The two checks (user request, D24): the dashboard's sent equals the
291		# provider's accepted, no message twice, no "too fast" 429.
292		if sh "$root/scripts/send-check.sh" "$id" >"$work/check" 2>&1; then
293			ok "send-check passes for the sample campaign"
294		else
295			bad "send-check for the sample campaign"
296			cat "$work/check"
297		fi
298	
299		# 15. What went out fits its limits, reached only people with consent and
300		# carries no template leftovers (R8, R9, R6d, R10g).
301		n=$(sql "SELECT count(*) FROM mock_provider.reservations r JOIN messages m ON m.id::text = r.key
302			JOIN users u ON u.id = m.user_id WHERE m.campaign_id = :'id' AND (
303			char_length(r.payload->>'text') > 160 OR char_length(r.payload->>'subject') > 80
304			OR r.payload::text LIKE '%{{%' OR r.payload::text LIKE '%<no value>%'
305			OR (m.channel = 'sms' AND u.sms_consent IS NOT TRUE) OR (m.channel = 'email' AND u.email_consent IS NOT TRUE))" id="$id")
306		expect "what went out fits its limits and reached only people with consent" sh -c "[ '$n' = 0 ]"
307	
308		# 16. The demo brief selects thousands: the dashboard shows the rate limit
309		# at work (about 90 requests per second per channel), then the same two
310		# checks (user request, D24).
311		code=$(call POST /api/campaigns "$work/demo.json")
312		demo=$(tr -d '\r' <"$work/headers" | sed -n 's#^[Ll]ocation: /api/campaigns/\([0-9a-f-]\{36\}\)$#\1#p')
313		max_time=$llm_max_time
314		code=$(call POST "/api/campaigns/$demo/segment" "$work/empty.json" -H 'If-Match: "1"')
315		max_time=20
316		reach="$(json "$work/out" '{segment,counts,sms,reachable}') $(json "$work/out" '{segment,counts,email,reachable}')"
317		set -- $reach
318		expect "the demo brief selects thousands (sms ${1:-?}, e-mail ${2:-?})" sh -c \
319			"[ '$code' = 200 ] && [ '${1:-0}' -ge 1000 ] && [ '${2:-0}' -ge 1000 ]"
320		stream "$demo" 2 >/dev/null
321		code=$(approve_as_seen "$demo" 3)
322		expect "the demo campaign is approved" sh -c "[ '$code' = 200 ]"
323		code=$(call POST "/api/campaigns/$demo/send" "$work/empty.json" -H 'If-Match: "3"')
324		expect "the demo send is accepted" sh -c "[ '$code' = 202 ]"
325		# The highest requests per second the dashboard showed per channel.
326		peak_sms=0 peak_email=0 i=0
327		while [ "$i" -lt 180 ]; do
328			call GET "/api/campaigns/$demo/stats" - >/dev/null
329			set -- $(sql "SELECT round(coalesce((:'body'::jsonb #>> '{channels,sms,requests_per_s}')::numeric, 0)) || ' ' ||
330				round(coalesce((:'body'::jsonb #>> '{channels,email,requests_per_s}')::numeric, 0)) || ' ' ||
331				(:'body'::jsonb ->> 'status')" body="$(cat "$work/out")")
332			[ "${1:-0}" -gt "$peak_sms" ] && peak_sms=$1
333			[ "${2:-0}" -gt "$peak_email" ] && peak_email=$2
334			case ${3:-} in completed*) break ;; esac
335			sleep 1
336			i=$((i + 1))
337		done
338		peaks="$peak_sms $peak_email"
339		expect "the dashboard showed the limit at work: up to $peak_sms requests/s (SMS) and $peak_email (e-mail), limit 90" sh -c \
340			"[ $peak_sms -ge 75 ] && [ $peak_sms -le 100 ] && [ $peak_email -ge 75 ] && [ $peak_email -le 100 ]"
341		if sh "$root/scripts/send-check.sh" "$demo" >"$work/check" 2>&1; then
342			ok "send-check passes for the demo campaign"
343		else
344			bad "send-check for the demo campaign"
345		fi
346		cat "$work/check"
347	
348		# 17. R14a: a send to the whole seed (5,000 people, both channels)
349		# answers 202 within 500 ms. Measured here, on the production build and
350		# the quiet stack, through nginx as the browser sends it (D24). Then the
351		# same two checks on its thousands of messages.
352		code=$(call POST /api/campaigns "$work/everyone_brief.json")
353		all=$(tr -d '\r' <"$work/headers" | sed -n 's#^[Ll]ocation: /api/campaigns/\([0-9a-f-]\{36\}\)$#\1#p')
354		c1=$(call PUT "/api/campaigns/$all/segment" "$work/everyone.json" -H 'If-Match: "1"')
355		c2=$(call PUT "/api/campaigns/$all/content" "$work/everyone_content.json" -H 'If-Match: "2"')
356		c3=$(approve_as_seen "$all" 3)
357		expect "a campaign to the whole seed is approved" sh -c "[ '$code' = 201 ] && [ '$c1' = 200 ] && [ '$c2' = 200 ] && [ '$c3' = 200 ]"
358		set -- $(curl -sS --max-time "$max_time" -o "$work/out" -w '%{http_code} %{time_total}' -X POST \
359			-H 'Content-Type: application/json' -H "Idempotency-Key: $(newkey)" -H 'If-Match: "3"' \
360			--data-binary "@$work/empty.json" "$base/api/campaigns/$all/send")
361		code=${1:-0}
362		send_ms=$(awk -v t="${2:-99}" 'BEGIN { printf "%d", t * 1000 }')
363		queued=$(sql "SELECT coalesce((:'body'::jsonb #>> '{queued,sms}')::int, 0) + coalesce((:'body'::jsonb #>> '{queued,email}')::int, 0)" body="$(cat "$work/out")")
364		expect "R14a: the send to the whole seed ($queued messages) answers in $send_ms ms (limit 500)" sh -c \
365			"[ '$code' = 202 ] && [ '$queued' -ge 5000 ] && [ '$send_ms' -le 500 ]"
366		done_all=$(wait_done "$all" 180)
367		expect "the whole-seed campaign completes ($done_all)" sh -c "case '$done_all' in completed*) true ;; *) false ;; esac"
368		if sh "$root/scripts/send-check.sh" "$all" >"$work/check" 2>&1; then
369			ok "send-check passes for the whole-seed campaign"
370		else
371			bad "send-check for the whole-seed campaign"
372		fi
373		cat "$work/check"
374	fi
375	
376	set -- $want $peaks
377	echo "sample brief: audience sms=${1:-?} email=${2:-?}, campaign $id, $status; demo brief: peak requests/s sms=${3:-?} email=${4:-?}; whole seed: send in ${send_ms} ms"
378	exit $fail
379	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/scripts/smoke.sh"
}
```

#### Araç sonucu

```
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
47	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/policy/ci_test.go"
}
```

#### Araç sonucu

```
1	package policy_test
2	
3	import (
4		"regexp"
5		"strings"
6		"testing"
7	
8		"go.yaml.in/yaml/v3"
9	)
10	
11	type workflow struct {
12		On          map[string]any `yaml:"on"`
13		Permissions map[string]any `yaml:"permissions"`
14		Jobs        map[string]struct {
15			RunsOn string `yaml:"runs-on"`
16			Steps  []struct {
17				Uses string            `yaml:"uses"`
18				Run  string            `yaml:"run"`
19				With map[string]any    `yaml:"with"`
20				Env  map[string]string `yaml:"env"`
21			} `yaml:"steps"`
22		} `yaml:"jobs"`
23	}
24	
25	var pinnedAction = regexp.MustCompile(`^\s*-?\s*uses:\s*[\w.-]+/[\w.-]+@[0-9a-f]{40} # v\d+\.\d+\.\d+\s*$`)
26	
27	// R55, D18, D26: CI runs lint, make test, the compose smoke test, the chaos
28	// steps and the secret scan on every push and pull request, with pinned actions, a read-only token
29	// and no secrets.
30	func TestCIWorkflow(t *testing.T) {
31		text := readFile(t, ".github/workflows/ci.yml")
32		var w workflow
33		if err := yaml.Unmarshal([]byte(text), &w); err != nil {
34			t.Fatal(err)
35		}
36	
37		for _, event := range []string{"push", "pull_request"} {
38			if _, ok := w.On[event]; !ok {
39				t.Errorf("workflow does not run on %s", event)
40			}
41		}
42		if len(w.Permissions) != 1 || w.Permissions["contents"] != "read" {
43			t.Errorf("permissions = %v, want only contents: read", w.Permissions)
44		}
45		for _, forbidden := range []string{"secrets.", "pull_request_target", "ANTHROPIC_API_KEY"} {
46			if strings.Contains(text, forbidden) {
47				t.Errorf("workflow mentions %s; CI must run without secrets", forbidden)
48			}
49		}
50		for _, line := range strings.Split(text, "\n") {
51			if strings.Contains(line, "uses:") && !pinnedAction.MatchString(line) {
52				t.Errorf("action not pinned to a full commit SHA with a version comment: %s", strings.TrimSpace(line))
53			}
54		}
55	
56		want := map[string][]string{
57			"lint":    {"make lint"},
58			"test":    {"make test"},
59			"smoke":   {"make up", "make smoke", "make api-smoke"},
60			"chaos":   {"make up", "make chaos"},
61			"images":  {"make image-scan"},
62			"secrets": {"make secrets-scan"},
63		}
64		for name, runs := range want {
65			job, ok := w.Jobs[name]
66			if !ok {
67				t.Errorf("job %s is missing", name)
68				continue
69			}
70			if job.RunsOn == "" || strings.HasSuffix(job.RunsOn, "-latest") {
71				t.Errorf("job %s runs on %q; pin a runner version", name, job.RunsOn)
72			}
73			var commands []string
74			for _, s := range job.Steps {
75				if s.Uses != "" && strings.HasPrefix(s.Uses, "actions/checkout@") && s.With["persist-credentials"] != false {
76					t.Errorf("job %s: checkout must set persist-credentials: false", name)
77				}
78				if s.Run != "" {
79					commands = append(commands, strings.TrimSpace(s.Run))
80				}
81			}
82			// The expected commands appear in this order.
83			next := 0
84			for _, c := range commands {
85				if next < len(runs) && c == runs[next] {
86					next++
87				}
88			}
89			if next != len(runs) {
90				t.Errorf("job %s runs %v, want %v in this order", name, commands, runs)
91			}
92		}
93		if depth := w.Jobs["secrets"].Steps[0].With["fetch-depth"]; depth != 0 {
94			t.Errorf("secret scan checks out fetch-depth %v, want 0 (the whole history)", depth)
95		}
96	}
97	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/config/config_test.go"
}
```

#### Araç sonucu

```
1	package config
2	
3	import (
4		"slices"
5		"strings"
6		"testing"
7	)
8	
9	func lookupFrom(m map[string]string) func(string) (string, bool) {
10		return func(k string) (string, bool) {
11			v, ok := m[k]
12			return v, ok
13		}
14	}
15	
16	func TestRegistryIsWellFormed(t *testing.T) {
17		seen := map[string]bool{}
18		for _, v := range Registry() {
19			if seen[v.Name] {
20				t.Errorf("%s registered twice", v.Name)
21			}
22			seen[v.Name] = true
23			if strings.ContainsFunc(v.Name, func(r rune) bool { return r >= 'a' && r <= 'z' }) {
24				t.Errorf("%s: names are upper case", v.Name)
25			}
26			if v.ComposeOnly == (len(v.Services) > 0) {
27				t.Errorf("%s: a variable is either compose-only or read by services", v.Name)
28			}
29			if v.Description == "" {
30				t.Errorf("%s: missing description", v.Name)
31			}
32			if v.Secret && v.Default != "" && !strings.HasPrefix(v.Default, "demo-only-") {
33				t.Errorf("%s: secret defaults must be empty or start with demo-only-", v.Name)
34			}
35			for _, s := range v.Services {
36				if s != Tests && !slices.Contains(GoServices, s) {
37					t.Errorf("%s: unknown service %q", v.Name, s)
38				}
39			}
40		}
41	}
42	
43	func TestStringReturnsTrimmedValueOrDefault(t *testing.T) {
44		env := ForLookup(API, lookupFrom(map[string]string{"LOG_LEVEL": "  debug ", "LLM_PROVIDER": "   "}))
45		if got := env.String("LOG_LEVEL"); got != "debug" {
46			t.Errorf("LOG_LEVEL = %q, want debug", got)
47		}
48		if got := env.String("LLM_PROVIDER"); got != "auto" {
49			t.Errorf("blank LLM_PROVIDER = %q, want the default auto", got)
50		}
51		if got := env.String("ANTHROPIC_API_KEY"); got != "" {
52			t.Errorf("unset key = %q, want empty", got)
53		}
54	}
55	
56	func TestIntRejectsNonNumbers(t *testing.T) {
57		env := ForLookup(MigrateSeed, lookupFrom(map[string]string{"SEED_USERS": "many"}))
58		if _, err := env.Int("SEED_USERS"); err == nil {
59			t.Fatal("want an error for a non-numeric SEED_USERS")
60		}
61		env = ForLookup(MigrateSeed, lookupFrom(nil))
62		if n, err := env.Int("SEED_USERS"); err != nil || n != 5000 {
63			t.Fatalf("default SEED_USERS = %d, %v; want 5000", n, err)
64		}
65	}
66	
67	func TestUnregisteredOrForeignReadsPanic(t *testing.T) {
68		cases := []struct {
69			name    string
70			service Service
71			key     string
72		}{
73			{"unregistered name", API, "HOME"},
74			{"secret of another service", Worker, "ANTHROPIC_API_KEY"},
75			{"compose-only variable", API, "WEB_PORT"},
76		}
77		for _, c := range cases {
78			t.Run(c.name, func(t *testing.T) {
79				defer func() {
80					if recover() == nil {
81						t.Fatalf("reading %s as %s did not panic", c.key, c.service)
82					}
83				}()
84				ForLookup(c.service, lookupFrom(nil)).String(c.key)
85			})
86		}
87	}
88	
89	// D20 (phase 5 revision): the server-side refusal fallback is a beta field
90	// that was never tried against the real API; if the API refused it, every
91	// LLM call would fail. It is off unless someone with a key turns it on.
92	func TestRefusalFallbackIsOffByDefault(t *testing.T) {
93		for _, v := range Registry() {
94			if v.Name == "LLM_REFUSAL_FALLBACK" {
95				if v.Default != "off" {
96					t.Fatalf("LLM_REFUSAL_FALLBACK defaults to %q, want off", v.Default)
97				}
98				return
99			}
100		}
101		t.Fatal("LLM_REFUSAL_FALLBACK is not registered")
102	}
103	
```

### Araç çağrısı: Grep

```
{
 "pattern": "func TestAttemptStartIsTheMomentTheRequestLeft",
 "path": "~/Desktop/case_study_claude/backend/internal/worker/metrics_test.go",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
128:func TestAttemptStartIsTheMomentTheRequestLeft(t *testing.T) {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/worker/metrics_test.go",
 "offset": 100,
 "limit": 90
}
```

#### Araç sonucu

```
100			}
101		}
102		if q := m.Sum("scc_queue_depth"); q != 0 {
103			t.Errorf("queue depth %v after completion", q)
104		}
105		if m.Sum("scc_queue_scrape_ok") != 1 {
106			t.Error("queue gauges could not be read")
107		}
108	}
109	
110	// D2, D25: a send that wakes too late for its slot takes a new one, and the
111	// worker counts it once the new slot is taken.
112	func TestSlotMissesAreCounted(t *testing.T) {
113		d := testdb.Seeded(t)
114		late := func(c *dispatch.Config) { fast(c); c.LateTolerance = -time.Hour }
115		s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(nil), Dispatch: late})
116		testkit.SendingCampaign(t, s.Stack, []string{"sms"}, smallRule)
117		waitFor(t, "a counted slot miss", 5*time.Second, func() bool {
118			return testkit.Scrape(t, s.Worker(0).Metrics).Sum("scc_send_slot_misses_total", "channel", "sms") > 0
119		})
120	}
121	
122	// R15a, D24 (phase 5 decision): an attempt's start is the moment its request
123	// left, also when the result then waits for a database connection (here the
124	// result pool has one). The provider's arrival lies between that moment and
125	// the answer: 0 <= arrival - start <= the attempt's latency, whatever the
126	// machine's speed. The old stamp (the write's start minus a duration taken
127	// before that wait) put the start after the arrival by the wait.
128	func TestAttemptStartIsTheMomentTheRequestLeft(t *testing.T) {
129		t.Parallel()
130		d := testdb.Seeded(t)
131		s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(nil), Dispatch: fast, ResultsConns: 1})
132		id := testkit.SendingCampaign(t, s.Stack, []string{"sms", "email"}, testkit.SampleRule)
133		if st := waitDone(t, d, id, 60*time.Second); st != "completed" {
134			t.Fatalf("status %s", st)
135		}
136		var n, off int
137		var worst float64
138		// 2 ms of slack: the two stamps are rounded to microseconds by Postgres
139		// and the latency to milliseconds.
140		if err := d.Admin.QueryRow(context.Background(), `SELECT count(*),
141				count(*) FILTER (WHERE r.received_at < a.started_at - interval '2 ms'
142					OR r.received_at > a.started_at + (a.latency_ms + 2) * interval '1 ms'),
143				coalesce(max(abs(extract(epoch FROM r.received_at - a.started_at))), 0)
144			FROM send_attempts a JOIN mock_provider.request_log r ON r.key = a.message_id::text AND r.attempt = a.attempt
145			WHERE a.campaign_id = $1`, id).Scan(&n, &off, &worst); err != nil {
146			t.Fatal(err)
147		}
148		if n == 0 || off != 0 {
149			t.Fatalf("%d of %d arrivals are outside [start, start + latency] (largest gap %.3f s)", off, n, worst)
150		}
151	}
152	
```

### Araç çağrısı: Grep

```
{
 "pattern": "TestAttemptStartIsTheMomentTheRequestLeft|started_at",
 "path": "~/Desktop/case_study_claude",
 "output_mode": "content",
 "-n": true,
 "glob": "*.md"
}
```

#### Araç sonucu

```
DECISIONS.md:347:[Omitted long matching line]
DECISIONS.md:845:| Eski damga: `send_attempts.started_at` | 93 | 94 |
DECISIONS.md:848:  - **Neden:** Bizim gönderimimiz ve gerçek varış sınırın altındaydı; 100'ü yalnızca kaydın damgası aşıyordu. Eski damga "ifadenin başladığı an eksi Go'da önceden ölçülen süre" idi. İfade bir veritabanı bağlantısı beklediyse bu bekleme varış anına ekleniyor, yük altında damgalar kayıyordu. Yavaş CI'da kayma 100'ü geçirdi. Aynı yöntem `started_at`'te de vardı.
DECISIONS.md:849:[Omitted long matching line]
DECISIONS.md:850:  - **Düzeltmeden sonra aynı koşul (iki worker, varsayılan hatalar, 7.006 SMS ve 7.683 e-posta isteği):** gerçek gönderim ve varış 91/91, yeni `started_at` ve `received_at` damgaları 91/91, sağlayıcının kendi 429'u 0.
docs/api.md:88:  "send_started_at": null, "completed_at": null, "created_at": "…", "updated_at": "…",
docs/api.md:295:{ "id": "…", "status": "sending", "version": 5, "send_started_at": "…", "queued": { "sms": 192, "email": 215 } }
docs/architecture.md:91:   - `WHERE status = 'approved' AND version = $v` (süren üretim kirası yok) ile `approved → sending`; `send_started_at` kitlenin seçildiği andır;
docs/architecture.md:92:   - `dispatch.Freeze`: onaylanan her kanalın kitlesi aynı transaction'da liste olarak dondurulur (`send_audiences`; Y5). Sayımla aynı koşul üreticisi `send_started_at` anıyla kullanılır, adres başına en küçük kimlikli kişi alınır, adresiyle birlikte. Listeler boşsa transaction geri alınır ve 409 `AUDIENCE_EMPTY` döner, kampanya onaylı kalır (R4e).
docs/architecture.md:312:    timestamptz started_at
docs/architecture.md:331:[Omitted long matching line]
docs/architecture.md:335:| `send_attempts` | Sağlayıcıya giden her istek (R17d, D24) | `message_id`, `attempt` (1–6; `message_id` ile birlikte birincil anahtar), `campaign_id`, `channel`, `started_at` (isteğin başlıklarının yazıldığı an, uygulama saatinde; D24), `latency_ms`, `http_status`, `outcome` (`accepted`, `replayed`, `retryable`, `ambiguous`, `rejected`, `payload_mismatch`), `provider_code`, `created_at`. Sonuç yazımıyla aynı ifadede, yalnızca token'lı yazım bir satır değiştirirse eklenir |
docs/architecture.md:354:  - Onay alanları ya hep birlikte dolu ya hep boş; üretim kirasının token'ı ile süresi birlikte; `send_started_at` yalnızca gönderim başlamışsa, `completed_at` yalnızca bitmişse dolu. `expanded_at` yalnızca gönderim başlamışsa dolu; tamamlanmış kampanyada zorunlu.
docs/architecture.md:377:| `send_attempts` | (`campaign_id`, `started_at`), (`channel`, `started_at`) | İndeks | Dashboard'un istek/sn'si; kanal başına deneme sayıları (D24) |
docs/architecture.md:380:| `campaigns` | `send_started_at` WHERE `status = 'sending'` AND `expanded_at IS NULL` | Kısmi indeks | Genişletilecek kampanyalar, eskiden yeniye (D24) |
```

### Araç çağrısı: Grep

```
{
 "pattern": "latency_ms|LatencyMS|Started|started_at",
 "path": "~/Desktop/case_study_claude/backend/internal/dispatch",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/dispatch/dispatcher.go:258:		Started: cmp.Or(res.Sent, start), Latency: res.Latency, HTTPStatus: o.HTTPStatus, ProviderCode: o.Code, LastError: o.Detail,
backend/internal/dispatch/queue_test.go:135:		Started: time.Now().Add(-300 * time.Millisecond), Latency: 280 * time.Millisecond, HTTPStatus: 200, Outcome: "accepted"}
backend/internal/dispatch/queue_test.go:151:		AND http_status = 200 AND latency_ms = 280 AND started_at < created_at`, got[0].ID); n != 1 {
backend/internal/dispatch/results.go:18:	Started      time.Time     // when the request left: started_at (R15a)
backend/internal/dispatch/results.go:72:		INSERT INTO send_attempts (message_id, attempt, campaign_id, channel, started_at, latency_ms, http_status,
backend/internal/dispatch/results.go:79:		f.Delay.Microseconds(), f.Started, nullable(f.LastError),
```

### Araç çağrısı: Grep

```
{
 "pattern": "Sent|Latency",
 "path": "~/Desktop/case_study_claude/backend/internal/provider",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/provider/client.go:39:	Latency    time.Duration
backend/internal/provider/client.go:40:	Sent       time.Time // when the request's headers were written; zero when it never went out
backend/internal/provider/client.go:112:	r := Result{Latency: time.Since(start)}
backend/internal/provider/client.go:114:		r.Sent = time.Unix(0, ns)
backend/internal/provider/client.go:123:	r.Latency = time.Since(start)
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/provider/client.go",
 "offset": 85,
 "limit": 50
}
```

#### Araç sonucu

```
85	func (c *Client) Send(ctx context.Context, channel, key string, body []byte) Result {
86		ctx, cancel := context.WithTimeout(ctx, c.timeout)
87		defer cancel()
88		var (
89			written atomic.Bool
90			sent    atomic.Int64
91		)
92		trace := &httptrace.ClientTrace{
93			// The moment the request left: what the provider's limit counts
94			// (R15a). Taking it before Do would add any wait for a connection.
95			WroteHeaders: func() { sent.CompareAndSwap(0, time.Now().UnixNano()) },
96			WroteRequest: func(info httptrace.WroteRequestInfo) {
97				if info.Err == nil {
98					written.Store(true)
99				}
100			},
101		}
102		req, err := http.NewRequestWithContext(httptrace.WithClientTrace(ctx, trace), http.MethodPost,
103			c.base+"/v1/"+url.PathEscape(channel)+"/messages", bytes.NewReader(body))
104		if err != nil {
105			return Result{Err: err}
106		}
107		req.GetBody = nil
108		req.Header.Set("Content-Type", "application/json")
109		req.Header.Set("Idempotency-Key", key)
110		start := time.Now()
111		res, err := c.http.Do(req)
112		r := Result{Latency: time.Since(start)}
113		if ns := sent.Load(); ns != 0 {
114			r.Sent = time.Unix(0, ns)
115		}
116		if err != nil {
117			r.Err, r.Written = err, written.Load()
118			return r
119		}
120		defer func() { _ = res.Body.Close() }()
121		r.Written, r.Status = true, res.StatusCode
122		raw, err := io.ReadAll(io.LimitReader(res.Body, maxAnswer+1))
123		r.Latency = time.Since(start)
124		if err != nil {
125			r.Err = err
126			return r
127		}
128		if len(raw) > maxAnswer {
129			r.Err = errors.New("provider answer too large")
130			return r
131		}
132		ref := time.Now()
133		if d, err := http.ParseTime(res.Header.Get("Date")); err == nil {
134			ref = d
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/respond.go"
}
```

#### Araç sonucu

```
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
121	
```

### Araç çağrısı: Grep

```
{
 "pattern": "RawOutput|raw_output",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/api/content_test.go:335:func TestDiscardedDraftCarriesNoRawOutput(t *testing.T) {
backend/internal/api/llm_calls_test.go:36:			RawOutput string `json:"raw_output"`
backend/internal/api/llm_calls_test.go:48:		len(first.ValidationErrors) == 0 || first.RawOutput == "" || first.Model == "" || first.Prompt == "" {
backend/internal/api/logs_test.go:116:		WHERE strpos(coalesce(raw_output, '') || coalesce(error_code, '') || coalesce(validation_errors::text, ''), $1) > 0`, key).Scan(&leaked); err != nil {
backend/internal/api/segment_test.go:391:	rows, err := d.Admin.Query(context.Background(), "SELECT outcome, raw_output FROM llm_calls WHERE campaign_id = $1 ORDER BY attempt", id)
backend/internal/api/segment_test.go:455:func TestFailureResponseHasNoRawOutput(t *testing.T) {
backend/internal/campaign/llmcalls.go:40:	RawOutput        *string         `json:"raw_output"`
backend/internal/campaign/llmcalls.go:56:			coalesce(validation_errors, '[]'::jsonb), raw_output, created_at
backend/internal/campaign/llmcalls.go:66:			&c.ValidationErrors, &c.RawOutput, &c.CreatedAt)
backend/internal/campaign/repo.go:307:	a.RawOutput = textx.TruncateBytes(noNUL(a.RawOutput), llm.MaxRawOutput)
backend/internal/campaign/repo.go:313:			stop_reason, refusal_category, outcome, error_code, validation_errors, raw_output, first_event_ms)
backend/internal/campaign/repo.go:320:		nullable(a.RawOutput), firstEventMS(a)).Scan(&id)
backend/internal/campaign/repo_test.go:32:		Outcome: llm.OutcomeInvalid, RawOutput: "{\"a\":\"x\x00y\"}", StopReason: "end\x00turn",
backend/internal/campaign/repo_test.go:40:	if err := d.App.QueryRow(ctx, `SELECT raw_output, stop_reason, validation_errors::text FROM llm_calls WHERE id = $1`, a.ID).
backend/internal/campaign/repo_test.go:54:func TestLLMCallRawOutputFitsAfterNULReplacement(t *testing.T) {
backend/internal/campaign/repo_test.go:64:	raw := strings.Repeat("a\x00", llm.MaxRawOutput/2)
backend/internal/campaign/repo_test.go:68:		Outcome: llm.OutcomeInvalid, RawOutput: raw,
backend/internal/campaign/repo_test.go:74:	if err := d.App.QueryRow(ctx, `SELECT octet_length(raw_output) FROM llm_calls WHERE id = $1`, a.ID).Scan(&n); err != nil {
backend/internal/campaign/repo_test.go:77:	if n > llm.MaxRawOutput || n < llm.MaxRawOutput-4 {
backend/internal/campaign/repo_test.go:78:		t.Fatalf("stored %d bytes, limit %d", n, llm.MaxRawOutput)
backend/internal/llm/runner.go:59:// MaxRawOutput bounds the output stored for audit (llm_calls.raw_output).
backend/internal/llm/runner.go:60:const MaxRawOutput = 64 << 10
backend/internal/llm/runner.go:152:	RawOutput       string
backend/internal/llm/runner.go:409:	a.RawOutput = textx.TruncateBytes(ans.text, MaxRawOutput)
backend/internal/llm/runner_test.go:465:		if a.Outcome != llm.OutcomeInvalid || !strings.Contains(a.RawOutput, injection) {
backend/internal/llm/runner_test.go:466:			t.Errorf("attempt %d: outcome %s, raw output kept: %v", a.Number, a.Outcome, strings.Contains(a.RawOutput, injection))
backend/internal/llm/stream.go:207:	a.RawOutput = textx.TruncateBytes(ans.text, MaxRawOutput)
backend/internal/migrations/00003_campaigns_and_queue.sql:83:    raw_output        text CHECK (octet_length(raw_output) <= 65536),
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/segment_test.go",
 "offset": 445,
 "limit": 40
}
```

#### Araç sonucu

````
445			})
446			id := s.create("İstanbul'daki kullanıcılara gönder [mock:slow]").body["id"].(string)
447			if r := s.generate(id, `"1"`); r.status != 504 || r.code() != "LLM_TIMEOUT" {
448				t.Fatalf("%d %s", r.status, r.raw)
449			}
450			unchanged(t, s, d, id, 1)
451		})
452	}
453	
454	// The response of a failed generation never carries the model's raw output.
455	func TestFailureResponseHasNoRawOutput(t *testing.T) {
456		d := testdb.Seeded(t)
457		s := start(t, d)
458		id := s.create("İstanbul'daki kullanıcılara gönder [mock:markdown_fence]").body["id"].(string)
459		r := s.generate(id, `"1"`)
460		if r.status != 422 || strings.Contains(r.raw, "```") {
461			t.Fatalf("%d %s", r.status, r.raw)
462		}
463		var env struct {
464			Error map[string]json.RawMessage `json:"error"`
465		}
466		_ = json.Unmarshal([]byte(r.raw), &env)
467		for k := range env.Error {
468			if k != "code" && k != "message" && k != "params" && k != "errors" {
469				t.Errorf("unexpected error field %q", k)
470			}
471		}
472	}
473	
474	// R2b, R4b: the sample brief gives the agreed rule, stored as a new version
475	// with its LLM provenance; the counts equal the hand-written reference query.
476	func TestGenerateSampleBrief(t *testing.T) {
477		d := testdb.Seeded(t)
478		s := start(t, d)
479		id := s.create(sampleBrief).body["id"].(string)
480		r := s.generate(id, `"1"`)
481		if r.status != 200 || r.body["version"] != float64(2) || r.header.Get("ETag") != `"2"` {
482			t.Fatalf("generate: %d %s", r.status, r.raw)
483		}
484		seg := r.body["segment"].(map[string]any)
````

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/content_test.go",
 "offset": 325,
 "limit": 40
}
```

#### Araç sonucu

```
325		bare := s.create(sampleBrief).body["id"].(string)
326		if r := s.do("PUT", "/api/campaigns/"+bare+"/content", body, map[string]string{"If-Match": `"1"`}); r.status != 409 || r.code() != "SEGMENT_REQUIRED" {
327			t.Fatalf("no audience: %d %s", r.status, r.raw)
328		}
329	}
330	
331	// R7c, D23: a discarded draft is described by codes and numbers, never by
332	// the model's text: the schema checker's message quotes it ("html" is the
333	// model's made-up field), so it goes out neither with the discarded drafts
334	// nor with the final error.
335	func TestDiscardedDraftCarriesNoRawOutput(t *testing.T) {
336		d := testdb.Seeded(t)
337		s := start(t, d)
338		id := s.withSegment(sampleBrief + " [mock:schema_violation]")
339		r, ev := s.streamContent(id, `"2"`)
340		if r.status != 200 || count(ev, "draft_discarded") != 3 || last(t, ev).name != "error" {
341			t.Fatalf("stream: %d %v", r.status, ev)
342		}
343		for _, e := range ev {
344			if e.name != "draft_discarded" && e.name != "error" {
345				continue
346			}
347			raw, _ := json.Marshal(e.data)
348			for _, bad := range []string{"html", "<b>", `"detail"`} {
349				if strings.Contains(string(raw), bad) {
350					t.Errorf("%s carries %s: %s", e.name, bad, raw)
351				}
352			}
353		}
354	}
355	
356	// lockedBuffer collects log lines written from several goroutines.
357	type lockedBuffer struct {
358		mu sync.Mutex
359		b  strings.Builder
360	}
361	
362	func (l *lockedBuffer) Write(p []byte) (int, error) {
363		l.mu.Lock()
364		defer l.mu.Unlock()
```

### Araç çağrısı: Grep

```
{
 "pattern": "func \\(s \\*?\\w+\\) do\\(|func startWith|func expectCode|func scalar",
 "path": "~/Desktop/case_study_claude/backend/internal/api",
 "output_mode": "content",
 "-n": true,
 "-A": 30
}
```

#### Araç sonucu

```
backend/internal/api/api_test.go:31:func startWith(t *testing.T, d *testdb.DB, o testkit.Options) server {
backend/internal/api/api_test.go-32-	t.Helper()
backend/internal/api/api_test.go-33-	return server{t: t, base: testkit.StartStack(t, d.App, o).URL}
backend/internal/api/api_test.go-34-}
backend/internal/api/api_test.go-35-
backend/internal/api/api_test.go-36-func newKey() string {
backend/internal/api/api_test.go-37-	b := make([]byte, 12)
backend/internal/api/api_test.go-38-	_, _ = rand.Read(b)
backend/internal/api/api_test.go-39-	return hex.EncodeToString(b)
backend/internal/api/api_test.go-40-}
backend/internal/api/api_test.go-41-
backend/internal/api/api_test.go-42-type response struct {
backend/internal/api/api_test.go-43-	status int
backend/internal/api/api_test.go-44-	header http.Header
backend/internal/api/api_test.go-45-	body   map[string]any
backend/internal/api/api_test.go-46-	raw    string
backend/internal/api/api_test.go-47-}
backend/internal/api/api_test.go-48-
backend/internal/api/api_test.go-49-func (r response) code() string {
backend/internal/api/api_test.go-50-	e, _ := r.body["error"].(map[string]any)
backend/internal/api/api_test.go-51-	c, _ := e["code"].(string)
backend/internal/api/api_test.go-52-	return c
backend/internal/api/api_test.go-53-}
backend/internal/api/api_test.go-54-
backend/internal/api/api_test.go-55-// do sends a request; for unsafe methods it adds the JSON content type and a
backend/internal/api/api_test.go-56-// fresh Idempotency-Key unless headers override them ("" removes a header).
backend/internal/api/api_test.go:57:func (s server) do(method, path, body string, headers map[string]string) response {
backend/internal/api/api_test.go-58-	s.t.Helper()
backend/internal/api/api_test.go-59-	req, err := http.NewRequestWithContext(context.Background(), method, s.base+path, strings.NewReader(body))
backend/internal/api/api_test.go-60-	if err != nil {
backend/internal/api/api_test.go-61-		s.t.Fatal(err)
backend/internal/api/api_test.go-62-	}
backend/internal/api/api_test.go-63-	if method != http.MethodGet {
backend/internal/api/api_test.go-64-		req.Header.Set("Content-Type", "application/json")
backend/internal/api/api_test.go-65-		req.Header.Set("Idempotency-Key", newKey())
backend/internal/api/api_test.go-66-	}
backend/internal/api/api_test.go-67-	for k, v := range headers {
backend/internal/api/api_test.go-68-		if k == "Host" {
backend/internal/api/api_test.go-69-			req.Host = v
backend/internal/api/api_test.go-70-			continue
backend/internal/api/api_test.go-71-		}
backend/internal/api/api_test.go-72-		if v == "" {
backend/internal/api/api_test.go-73-			req.Header.Del(k)
backend/internal/api/api_test.go-74-			continue
backend/internal/api/api_test.go-75-		}
backend/internal/api/api_test.go-76-		req.Header.Set(k, v)
backend/internal/api/api_test.go-77-	}
backend/internal/api/api_test.go-78-	res, err := http.DefaultClient.Do(req)
backend/internal/api/api_test.go-79-	if err != nil {
backend/internal/api/api_test.go-80-		s.t.Fatal(err)
backend/internal/api/api_test.go-81-	}
backend/internal/api/api_test.go-82-	defer res.Body.Close()
backend/internal/api/api_test.go-83-	raw, _ := io.ReadAll(res.Body)
backend/internal/api/api_test.go-84-	out := response{status: res.StatusCode, header: res.Header, raw: string(raw)}
backend/internal/api/api_test.go-85-	_ = json.Unmarshal(raw, &out.body)
backend/internal/api/api_test.go-86-	return out
backend/internal/api/api_test.go-87-}
--
backend/internal/api/approve_test.go:48:func expectCode(t *testing.T, r response, status int, code string) {
backend/internal/api/approve_test.go-49-	t.Helper()
backend/internal/api/approve_test.go-50-	if r.status != status || r.code() != code {
backend/internal/api/approve_test.go-51-		t.Fatalf("got %d %s, want %d %s: %s", r.status, r.code(), status, code, r.raw)
backend/internal/api/approve_test.go-52-	}
backend/internal/api/approve_test.go-53-}
backend/internal/api/approve_test.go-54-
backend/internal/api/approve_test.go-55-// revokeAll takes back every consent of the sample audience's city.
backend/internal/api/approve_test.go-56-func revokeAll(t *testing.T, d *testdb.DB) {
backend/internal/api/approve_test.go-57-	t.Helper()
backend/internal/api/approve_test.go-58-	if _, err := d.Admin.Exec(context.Background(),
backend/internal/api/approve_test.go-59-		`UPDATE users SET sms_consent = false, email_consent = false WHERE city_code = 'istanbul'`); err != nil {
backend/internal/api/approve_test.go-60-		t.Fatal(err)
backend/internal/api/approve_test.go-61-	}
backend/internal/api/approve_test.go-62-}
backend/internal/api/approve_test.go-63-
backend/internal/api/approve_test.go-64-func warningIDs(t *testing.T, s server, id string) []string {
backend/internal/api/approve_test.go-65-	t.Helper()
backend/internal/api/approve_test.go-66-	g := s.do("GET", "/api/campaigns/"+id, "", nil)
backend/internal/api/approve_test.go-67-	r, _ := g.body["readiness"].(map[string]any)
backend/internal/api/approve_test.go-68-	ws, _ := r["warnings"].([]any)
backend/internal/api/approve_test.go-69-	out := []string{}
backend/internal/api/approve_test.go-70-	for _, w := range ws {
backend/internal/api/approve_test.go-71-		out = append(out, w.(map[string]any)["id"].(string))
backend/internal/api/approve_test.go-72-	}
backend/internal/api/approve_test.go-73-	return out
backend/internal/api/approve_test.go-74-}
backend/internal/api/approve_test.go-75-
backend/internal/api/approve_test.go-76-// S6, R13a, R13e, D19: only a campaign with an audience and a content is
backend/internal/api/approve_test.go-77-// approved, at the version the person saw. The record names who approved it
backend/internal/api/approve_test.go-78-// and when; approval does not change the version (architecture §4).
--
backend/internal/api/segment_test.go:89:func scalar(t *testing.T, d *testdb.DB, sql string, args ...any) int {
backend/internal/api/segment_test.go-90-	t.Helper()
backend/internal/api/segment_test.go-91-	var n int
backend/internal/api/segment_test.go-92-	if err := d.Admin.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
backend/internal/api/segment_test.go-93-		t.Fatalf("%s: %v", sql, err)
backend/internal/api/segment_test.go-94-	}
backend/internal/api/segment_test.go-95-	return n
backend/internal/api/segment_test.go-96-}
backend/internal/api/segment_test.go-97-
backend/internal/api/segment_test.go-98-// unchanged asserts that a failed generation left the campaign as it was: same
backend/internal/api/segment_test.go-99-// version, no segment, no lease (R25c: "kampanya tutarlı durumda").
backend/internal/api/segment_test.go-100-func unchanged(t *testing.T, s server, d *testdb.DB, id string, version float64) {
backend/internal/api/segment_test.go-101-	t.Helper()
backend/internal/api/segment_test.go-102-	g := s.do("GET", "/api/campaigns/"+id, "", nil)
backend/internal/api/segment_test.go-103-	gen, _ := g.body["generation"].(map[string]any)
backend/internal/api/segment_test.go-104-	if g.body["version"] != version || g.body["segment"] != nil || gen["in_progress"] != false {
backend/internal/api/segment_test.go-105-		t.Fatalf("campaign changed: %s", g.raw)
backend/internal/api/segment_test.go-106-	}
backend/internal/api/segment_test.go-107-	if n := scalar(t, d, "SELECT count(*) FROM segment_versions WHERE campaign_id = $1", id); n != 0 {
backend/internal/api/segment_test.go-108-		t.Fatalf("%d segment versions written", n)
backend/internal/api/segment_test.go-109-	}
backend/internal/api/segment_test.go-110-}
backend/internal/api/segment_test.go-111-
backend/internal/api/segment_test.go-112-// D13: a generation needs the version the client saw; a stale or missing one
backend/internal/api/segment_test.go-113-// is refused before any LLM call.
backend/internal/api/segment_test.go-114-func TestGenerateNeedsTheCurrentVersion(t *testing.T) {
backend/internal/api/segment_test.go-115-	d := testdb.Seeded(t)
backend/internal/api/segment_test.go-116-	tap := newTap(false)
backend/internal/api/segment_test.go-117-	s := startWith(t, d, testkit.Options{OnRequest: tap.onRequest})
backend/internal/api/segment_test.go-118-	id := s.create(sampleBrief).body["id"].(string)
backend/internal/api/segment_test.go-119-	if r := s.do("POST", "/api/campaigns/"+id+"/segment", `{}`, nil); r.status != 428 || r.code() != "IF_MATCH_REQUIRED" {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/scripts/send-check.sh"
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
69	printf '%-6s %-24s %8s %10s %9s %9s %13s %9s %9s %8s %13s %8s\n' \
70		channel status messages dashboard accepted dup_addr double_accept requests attempts own_429 injected_429 peak_1s
71	fail=0
72	while read -r ch st total sent accepted dup dbl requests attempts own injected peak; do
73		[ -n "$ch" ] || continue
74		shown=$dash_sms
75		[ "$ch" = email ] && shown=$dash_email
76		printf '%-6s %-24s %8s %10s %9s %9s %13s %9s %9s %8s %13s %8s\n' \
77			"$ch" "$st" "$total" "$shown" "$accepted" "$dup" "$dbl" "$requests" "$attempts" "$own" "$injected" "$peak"
78		problems=""
79		case $st in completed*) ;; *) problems="$problems; still $st" ;; esac
80		[ "$shown" = "$sent" ] || problems="$problems; the dashboard shows $shown, the database $sent"
81		[ "$sent" = "$accepted" ] || problems="$problems; sent $sent but the provider accepted $accepted"
82		[ "$dup" = 0 ] || problems="$problems; $dup addresses accepted twice"
83		[ "$dbl" = 0 ] || problems="$problems; $dbl keys accepted twice"
84		[ "$own" = 0 ] || problems="$problems; $own own 429s (too fast)"
85		if [ -n "${OUTAGE:-}" ]; then
86			# The provider's own log is incomplete around an outage: a request
87			# can reach it as it stops (no log line), or it cannot write its log
88			# while the database it shares with us is down (test setup only; a
89			# real provider is independent). The worker may also lose results.
90			if [ "$requests" -gt "$attempts" ]; then
91				echo "info $ch: $((requests - attempts)) requests reached the provider without a recorded result (outage)"
92			elif [ "$attempts" -gt "$requests" ]; then
93				echo "info $ch: $((attempts - requests)) recorded attempts are missing from the provider's own log (it stopped or could not write during the outage)"
94			fi
95		elif [ -n "${CRASH:-}" ]; then
96			# After a crash a request may have reached the provider with its
97			# result never written; the retry under the same key was answered
98			# from the first acceptance (D26).
99			[ "$requests" -ge "$attempts" ] || problems="$problems; $requests provider requests but $attempts recorded attempts reached it"
100			[ "$requests" = "$attempts" ] || echo "info $ch: $((requests - attempts)) requests reached the provider without a recorded result (crash)"
101		else
102			[ "$requests" = "$attempts" ] || problems="$problems; $requests provider requests but $attempts recorded attempts reached it"
103		fi
104		[ "$peak" -le "$limit" ] || problems="$problems; $peak requests in one second"
105		if [ -n "$problems" ]; then
106			echo "FAIL $ch${problems}"
107			fail=1
108		else
109			echo "ok   $ch: dashboard sent $shown = provider accepted $accepted; no duplicates; own 429s 0 (injected 429s $injected); peak $peak/s"
110		fi
111	done <<EOF
112	$rows
113	EOF
114	exit $fail
115	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/.env.example"
}
```

#### Araç sonucu

```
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
74	
```

### Araç çağrısı: Grep

```
{
 "pattern": "smoke-live|image-scan|LLM_RATE|llm-calls|ratelimit|X-Real-IP",
 "path": "~/Desktop/case_study_claude/CLAUDE.md",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
78:scripts/                 smoke.sh, api-smoke.sh, send-check.sh, chaos.sh, scale-check.sh, smoke-live.sh, image-scan.sh (+ image-scan/ istisnaları), verify.sh, clean-clone-check.sh, secrets-scan.sh
106:| `make image-scan` | Yığının imajlarını Trivy ile tarar (ağ gerekir): düzeltmesi olan CRITICAL bulguda kırmızı, HIGH'lar listelenir; kabul edilen istisnalar gerekçeleriyle `scripts/image-scan/<servis>.ignore`'da (R36a) |
107:| `make smoke-live` | Key varsa örnek brief'in kitle ve içerik adımlarını gerçek Claude API'siyle koşar, her çağrıyı raporlar (R28f); key yoksa 2 ile çıkar. Mock'a karşı kuru koşu: `SMOKE_LIVE_DRY_RUN=1` |
```

### Araç çağrısı: Grep

```
{
 "pattern": "smoke-live|image-scan|LLM_RATE|RATE_LIMITED|hız sınırı|AI kayıtları",
 "path": "~/Desktop/case_study_claude/README.md",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
32:- Ayarlar: `LLM_MODEL` (varsayılan `claude-opus-5-5`), `LLM_EFFORT` (`low`), `LLM_REFUSAL_FALLBACK` (varsayılan `off`: model isteği reddederse adım `LLM_REFUSED` ile biter; `on`: reddedilen istek sunucu tarafında yedek modelle yanıtlanır). Fallback bir beta alanıdır ve gerçek API'yle hiç denenmedi; key'iniz varsa ancak `make smoke-live` ile denedikten sonra açın.
33:- **Key ile deneme:** Key'i `.env`'e yazın, `make up`, ardından `make smoke-live`. Örnek brief'in kitle ve içerik adımları gerçek Claude API'siyle koşar. Her çağrının modeli, sonucu, süresi ve token'ları yazılır; kimseye mesaj gönderilmez ve key çıktıda görünmez.
57:## Gönderim ve hız sınırı
67:### Demo: hız sınırını görmek
83:- **"Çok hızlı" 429 yok:** sağlayıcının kendi hız sınırından gelen 429 sayısı 0. Sağlayıcının bilerek ürettiği rastgele 429'lar ayrı sütunda gösterilir; bunlar beklenir ve her biri bekleme süresinden sonra yeniden denenir.
117:  - **Key'i olan nasıl dener:** Key'i `.env`'e yazın, `make up`, sonra `make smoke-live`. Komut kitle ve içerik adımlarını gerçek API'yle koşar ve her çağrıyı raporlar. Fallback'i denemek için `LLM_REFUSAL_FALLBACK=on` ile `make up` ve yeniden `make smoke-live`. API alanı reddederse `LLM_REQUEST_REJECTED` görünür; o zaman ayarı `off`'a geri alın.
139:| `make image-scan` | İmajları bilinen zafiyetlere karşı tarar (Trivy); düzeltmesi olan kritik bulguda başarısız olur |
151:Bu komut git pre-commit hook'unu kurar: her commit'te staged dosyalar ve `ai-sessions/` gitleaks ile taranır (Docker'da). CI her push ve PR'da `make lint`, `make test`, compose smoke testi, `make chaos`, `make image-scan` ve `make secrets-scan` koşar.
```

### Araç çağrısı: Grep

```
{
 "pattern": "SEND_RATE_PER_SECOND|MOCK_LLM_CHUNK_DELAY_MS|\\.env\\.example",
 "path": "~/Desktop/case_study_claude/README.md",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
19:`.env` dosyası gerekmez. `ANTHROPIC_API_KEY` tanımlı değilse mock LLM kullanılır. Ayarlanabilen değişkenler `.env.example` dosyasındadır.
54:  - `MOCK_LLM_CHUNK_DELAY_MS` (`80`): mock akışında parçalar arasındaki gecikme.
64:  - **İstek/sn:** sağlayıcıya giden her istek, tekrar denemeler dahil. Hız sınırının saydığı budur; sınır kanal başına saniyede 90'dır (`SEND_RATE_PER_SECOND`).
88:**Mock sağlayıcının ayarları** (`.env.example`):
```

### Araç çağrısı: Grep

```
{
 "pattern": "LLM_AUTH_FAILED|LLM_TIMEOUT|rate_limited|max_tokens|LLM_UNAVAILABLE",
 "path": "~/Desktop/case_study_claude/backend/internal/api/content_test.go",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
200:	if end.name != "error" || end.data["code"] != "LLM_UNAVAILABLE" || count(ev, "draft_discarded") != 3 || count(ev, "field_delta") == 0 {
```

### Araç çağrısı: Grep

```
{
 "pattern": "func Test\\w+",
 "path": "~/Desktop/case_study_claude/backend/internal/llm/stream_test.go",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
96:func TestStreamErrorMidwayIsRetried(t *testing.T) {
113:func TestPersistentStreamErrorGivesUp(t *testing.T) {
122:func TestCutStreamIsNotAValidEnd(t *testing.T) {
137:func TestStreamTimers(t *testing.T) {
177:func TestStreamMaxTokensIsRepaired(t *testing.T) {
191:func TestStreamRefusalStops(t *testing.T) {
204:func TestStreamCanceledMidway(t *testing.T) {
225:func TestStreamDeliversEarlyAndOften(t *testing.T) {
244:func TestStreamFallback(t *testing.T) {
259:func TestGoldenContentRequest(t *testing.T) {
293:func TestStreamRateLimitHonoursRetryAfter(t *testing.T) {
308:func TestStreamRetryAfterBeyondTheStepEndsIt(t *testing.T) {
```

### Araç çağrısı: Grep

```
{
 "pattern": "BTK|\\+90 500|500 0|allocated",
 "path": "~/Desktop/case_study_claude/backend/internal/seed/generate.go",
 "output_mode": "content",
 "-n": true,
 "-C": 3
}
```

#### Araç sonucu

```
144-	switch x := r.percent(); {
145-	case x < 2: // missing
146-	case x < 5: // invalid: too short
147:		u.PhoneRaw = ptr(fmt.Sprintf("0500 0%02d", id%100))
148-	default:
149-		u.PhoneRaw = ptr(phoneRaw(e164, r.intn(4)))
150-		u.PhoneE164 = ptr(e164)
--
265-}
266-
267-// PhoneE164 returns the fictional number of a user. All seed numbers are in
268:// +90 500 0xx xx xx. The mobile prefix 500 is allocated to no operator (BTK's
269-// public numbering report of 2026-11-30 lists 501, 505-507, 530-549 and
270-// others, never 500; D11, R19f); no official fictional block exists for
271-// Turkey. No message is ever sent to these numbers; the mock provider
--
273-func PhoneE164(id int64) string { return fmt.Sprintf("+905000%06d", id%1_000_000) }
274-
275-func phoneRaw(e164 string, style int) string {
276:	n := strings.TrimPrefix(e164, "+90") // 10 digits: 500 0dd dd dd
277-	switch style {
278-	case 0:
279-		return "+90 " + n[0:3] + " " + n[3:6] + " " + n[6:8] + " " + n[8:10]
```

### Araç çağrısı: Grep

```
{
 "pattern": "segment|content",
 "path": "~/Desktop/case_study_claude/scripts/chaos.sh",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
4:# (rule and content, no LLM), sends through nginx the way the browser does,
82:printf '{"sms_text": "{{first_name}}, yeni sezon başladı!", "email_subject": "Yeni sezon", "email_body": "Merhaba {{first_name}},\\n\\nYeni sezon başladı."}' >"$work/content.json"
85:# campaign <rule-json>: creates, segments, writes and approves a campaign;
91:	[ "$(call PUT "/api/campaigns/$id/segment" "$work/rule.json" -H 'If-Match: "1"')" = 200 ] || return 0
92:	[ "$(call PUT "/api/campaigns/$id/content" "$work/content.json" -H 'If-Match: "2"')" = 200 ] || return 0
```

### Araç çağrısı: Glob

```
{
 "pattern": "**/.dockerignore",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
web/.dockerignore
```

### Araç çağrısı: Grep

```
{
 "pattern": "COPY",
 "path": "~/Desktop/case_study_claude/backend/Dockerfile",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
15:COPY backend/go.mod backend/go.sum ./
22:COPY backend/ ./
29:COPY --from=build /out/probe /usr/local/bin/probe
33:COPY --from=build /out/mock-provider /usr/local/bin/mock-provider
37:COPY --from=build /out/mock-llm /usr/local/bin/mock-llm
41:COPY --from=build /out/scrub /out/docscheck /usr/local/bin/
48:COPY --from=modules /go/pkg/mod /go/pkg/mod
49:COPY backend/go.mod backend/go.sum ./
58:COPY backend/ ./
64:COPY compose.yaml compose.test.yaml .env.example .gitignore Makefile README.md CLAUDE.md DECISIONS.md /src/
65:COPY docs/ /src/docs/
66:COPY ai-sessions/ /src/ai-sessions/
67:COPY .claude/ /src/.claude/
68:COPY web/Dockerfile web/.dockerignore web/package.json /src/web/
69:COPY .github/ /src/.github/
70:COPY .githooks/ /src/.githooks/
71:COPY scripts/ /src/scripts/
72:COPY web/nginx/ /src/web/nginx/
74:COPY web/src/shared/ /src/web/src/shared/
76:COPY web/src/i18n/ /src/web/src/i18n/
80:COPY --from=golangci /usr/bin/golangci-lint /usr/local/bin/golangci-lint
85:COPY --from=build /out/scc /usr/local/bin/scc
```

### Araç çağrısı: Grep

```
{
 "pattern": "t\\.Skip|\\.skip\\(|\\.only\\(|time\\.Sleep|-race=false",
 "path": "~/Desktop/case_study_claude/backend/internal/api",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/api/scenarios_test.go:131:		time.Sleep(50 * time.Millisecond)
```

### Araç çağrısı: Grep

```
{
 "pattern": "\\.skip\\(|\\.only\\(|it\\.todo|setTimeout",
 "path": "~/Desktop/case_study_claude/web/src/__tests__",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
No matches found
```

### Araç çağrısı: Grep

```
{
 "pattern": "toLowerCase|toUpperCase|\\.trim\\(|\\.length\\b",
 "path": "~/Desktop/case_study_claude/web/src",
 "glob": "{components/LLMCallsPanel.vue,stores/campaign.ts,views/CampaignView.vue,i18n/tr.ts,i18n/errors.ts,api/types.ts}",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
web/src/components/LLMCallsPanel.vue:71:      v-if="calls && calls.length === 0"
web/src/components/LLMCallsPanel.vue:78:      v-if="calls && calls.length"
web/src/components/LLMCallsPanel.vue:101:          v-if="c.validation_errors.length"
```

### Araç çağrısı: Grep

```
{
 "pattern": "dakikada|istemci başına|per-client|Faz 5",
 "path": "~/Desktop/case_study_claude/DECISIONS.md",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
3:[Omitted long matching line]
277:  - Sunucu tarafı refusal fallback'i ertelenmedi: Faz 4 planının 3. kararıyla açıktı (`LLM_REFUSAL_FALLBACK=on`, beta `server-side-fallback-2026-07-01`); Faz 5'te varsayılanı kapalı oldu (D20 revizyonu). Çağrılar SDK'nın beta ad alanından yapılır; fallback kapalıyken beta alanı ve başlığı gönderilmez.
440:[Omitted long matching line]
693:- **Açık:** (c) sandbox önerisi kullanıcının kararını bekliyordu; Faz 5'te kapalı kalmasına karar verildi (aşağıdaki revizyon).
695:- **Revizyon (2026-12-01, Faz 5): imaj taraması (R36a) ve sandbox kararı.**
700:  - **(c) Claude Code sandbox'ı (kullanıcı kararı, Faz 5 planının 12. kararı):** Kapalı kalır. Faz 5'in Docker ağırlıklı işiyle (Docker soketi, ağ) çakışır. Katman 1 ve 2'nin metin eşleştirmesi olması bilinen sınır olarak CLAUDE.md'de yazılı.
733:| Refusal fallback | Açık (Faz 5'te varsayılanı kapalıya çevrildi; aşağıdaki revizyon); `LLM_REFUSAL_FALLBACK=off` kapatır. Yedek modelin çıktısı da aynı doğrulayıcıdan geçer. Yanıtı veren model `llm_calls.served_model`'e, kullanıldığı da `fallback_used`'a yazılır ve arayüzde gösterilir | Kapalı: ret `LLM_REFUSED` ile biter | Gerçek modeldeki ret kullanıcıya hata yerine yanıt olarak döner. API alanı reddederse her çağrı 400 alır; o zaman değişkenle kapatılır (README) |
746:[Omitted long matching line]
835:- **Bedel:** api-smoke ve CI üç gönderimle (örnek brief, demo brief ve 7.035 mesajlık bütün seed) yaklaşık 2 dk uzar (verify'da api-smoke yaklaşık 145 sn). Gerçek zamanlı hız ölçümü testlerde değil (R15a–c Faz 5); api-smoke'ta dashboard'un istek/sn'si ve sağlayıcının en yoğun 1 sn'siyle görülür. Durum sorgusu slot almaz (D4).
838:- **Revizyon (2026-12-01, Faz 5, kullanıcı kararı): zaman damgaları kesin anlardan.** CI'da tüm seed'e gönderimde send-check sağlayıcının kaydında bir saniyede 105 (SMS) ve 101 (e-posta) istek gördü. Sağlayıcının bellekteki kendi sınırlayıcısı ise (gerçek varış anıyla çalışır) hiçbir isteği reddetmedi. Önce ölçüldü, sonra karar verildi.
853:[Omitted long matching line]
861:- **Bağlam:** R22 ve R32b `/metrics`'i ister. Kullanıcı isteği (Faz 5): metrics'te gönderimin yanında LLM tarafı da görünsün. Y20 Prometheus/Grafana konteyneri dışarıda bırakır. D12 "metrikler yalnızca korunan yazım başarılı olunca artar" der.
871:| `first_event_ms` (R32a) | Akışlı çağrının ilk baytına kadarki süre yazılır; akışsız çağrıda NULL | — | Sütun vardı ama hiç yazılmıyordu (Faz 5 keşfi) |
876:[Omitted long matching line]
877:- **Durum:** Kabul (2026-12-01; Faz 5 planının 5. kararı).
897:- **Durum:** Kabul (2026-12-01; Faz 5 planının 6. ve 9. kararları).
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 1,
 "limit": 43
}
```

#### Araç sonucu

```
1	# Teknik Kararlar
2	
3	**Belge durumu:** Kabul edildi (Faz 2, 2026-11-28). D0–D15'in hepsi kabul edildi. D2'de veritabanı satırı bilinçli olarak tutuldu; review notu D2'de. 2026-11-29: D1–D4 revize edildi (kayıp ve çift gönderim senaryoları: architecture.md §10). Aynı gün bağımsız tasarım incelemesinin bulgularıyla D1–D6, D8–D10, D12, D13 ve D15 revize edildi (bölüm: [Bağımsız tasarım incelemesi](#bağımsız-tasarım-incelemesi-2026-11-29)). Mimari genişletmenin ardından D16 (çalışma zamanı sınırları) eklendi ve D13 revize edildi. Faz 3'te D17 (iskelet) ve D18 (gizli bilgi korumaları ve CI) eklendi; D16 uygulamadaki ölçümlerle düzeltildi. Faz 4'te D19 (API sözleşmesi), D20 (LLM istemcisi ve çalıştırma döngüsü), D21 (mock-llm ve api-smoke), D22 (içerik ve doğruluk kontrolleri), D23 (akışlı içerik üretimi) ve D24 (gönderim hattı, iki kontrol, asenkron genişletme) eklendi; Faz 5'te D25 (gözlem) ve D26 (dayanıklılık testleri) eklendi; D0, D1, D2, D3, D4, D5, D6, D7, D8, D10, D13, D14, D15, D16, D19, D20, D21, D22 ve D24 revize edildi.
4	
5	- Mimari: [docs/architecture.md](docs/architecture.md)
6	- Gereksinimler: [docs/requirements.md](docs/requirements.md) (R1–R61, Y1–Y25)
7	
8	Her karar şu başlıklarla yazılır: bağlam, seçenekler, karar, gerekçe, bedel, ilgili gereksinimler, durum. Durum değerleri: Önerildi / Kabul / Değiştirildi.
9	
10	## Özet
11	
12	| ID | Konu | Karar | Durum |
13	|---|---|---|---|
14	| D0 | Mimari | Seçenek A: Postgres merkezli | Kabul |
15	| D1 | Kuyruk | `messages` tablosu; `SKIP LOCKED` ile kiralama; deneme sayısı ve çökme sayısı ayrı | Kabul |
16	| D2 | Global 100/sn | Postgres'te kanal başına GCRA satırı, 90/sn | Kabul |
17	| D3 | Çift gönderim | Tekil kısıtlar + korunan yazımlar + deterministik idempotency anahtarı | Kabul |
18	| D4 | Retry | Bekleme satırda (`next_attempt_at`); hata sınıfları; toplam bekleme ≤ 5 dk | Kabul |
19	| D5 | Segment kuralı | Düz, sürümlü, beyaz listeli JSON DSL; "yorumlanamadı" sonucu | Kabul |
20	| D6 | LLM akışı | Resmî Go SDK + wire uyumlu mock-llm; base URL ile geçiş | Kabul |
21	| D7 | Canlı güncelleme | SSE, 500 ms'lik tam anlık görüntüler | Kabul |
22	| D8 | Durum makineleri | Az durumlu kampanya ve mesaj makinesi; CAS geçişleri | Kabul |
23	| D9 | `make test` | Docker içinde, internetsiz ağda; zaman `app_now()` ile ileri sarılır | Kabul |
24	| D10 | Yetki kapsamı | Giriş yok; localhost sınırı; CSRF ve DNS rebinding koruması | Kabul |
25	| D11 | Seed alanları | Kullanıcı + olay tablosu; deterministik; açılışta kaydırma | Kabul |
26	| D12 | "Gönderildi"nin anlamı | Sağlayıcının kabulü; teslim değil | Kabul |
27	| D13 | Tekrarlanan istek ve eşzamanlı düzenleme | `Idempotency-Key`, kampanya sürümüyle CAS, `If-Match`, üretim kirası | Kabul |
28	| D14 | Teknoloji yığını | PostgreSQL 16, `net/http`, pgx, goose, `jsonschema/v6`, Vue 3 + Vite, nginx | Kabul |
29	| D15 | Faz 1'den kalan noktalar | Abonelikten çıkma bağlantısı, CTA bağlantısı, NFC, eşikler | Kabul |
30	| D16 | Çalışma zamanı sınırları | Host'a tek açık port; worker, mock'lar ve postgres internetsiz; bileşen başına DB rolü; servis başına secret | Kabul |
31	| D17 | Faz 3 iskeleti | Tek backend Dockerfile, distroless + probe, digest'le sabit imajlar, deterministik seed, politika testleri | Kabul |
32	| D18 | Gizli bilgi korumaları ve CI | `.env` deny kuralları, bash-guard hook'u, gitleaks pre-commit, GitHub Actions CI | Kabul |
33	| D19 | API sözleşmesi ve istek kapısı | ETag/If-Match, hata kodu kayıt defteri, alan bazlı hatalar, aynı origin, 405 | Kabul |
34	| D20 | LLM istemcisi ve çalıştırma döngüsü | SDK v2 beta, ortamdan okumayan istemci; retry ≤ 2, onarım ≤ 2, ≤ 5 çağrı; refusal fallback açık; kira + CAS | Kabul |
35	| D21 | mock-llm ve api-smoke | Wire uyumlu mock, gerçek API'nin 400'leri, Türkçe beyin, `[mock:<senaryo>]` yönergesi | Kabul |
36	| D22 | İçerik ve doğruluk kontrolleri | Kitlenin en kötü durumunda sınırlar, tek geçişli render, normalleştirilmiş olgularla R12 uyarıları | Kabul |
37	| D23 | Akışlı içerik üretimi | POST + SSE olay kataloğu, artımlı alan ayrıştırıcı, bayt sayan zamanlayıcılar | Kabul |
38	| D24 | Gönderim hattı ve iki kontrol | Deneme kaydı, dashboard'da istek/sn ve gönderildi/sn, demo brief, send-check; gönderde dondurulan kitle ve worker'da genişletme (R14a) | Kabul |
39	| D25 | Gözlem: metrics ve loglar | api ve worker'da iç ağdan `/metrics`; olay sayaçları korunan yazımdan sonra, kuyruk gauge'ları DB'den; LLM serileri api'de; `make metrics` | Kabul |
40	| D26 | Dayanıklılık testleri | `make test`'te kesilebilir TCP proxy ve kill -9 benzeri worker çökmesi; S1–S39'un her biri etiketli bir testle | Kabul |
41	
42	---
43	
```

### Araç çağrısı: Grep

```
{
 "pattern": "429|Retry-After",
 "path": "~/Desktop/case_study_claude/docs/api.md",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
144:3. Çıktı elle düzenlemeyle aynı doğrulayıcıdan geçer. Geçersizse hatalar JSON yollarıyla modele geri verilir (en fazla 2 onarım); 408, 409, 429, 5xx (529 dahil), bağlantı hatası ve 30 sn'lik çağrı zaman aşımında `retry-after`'a uyarak en fazla 2 retry; adım başına en fazla 5 çağrı (D6).
318:- `channels.<kanal>`: durum sayaçları, `sent_per_s` (son 5 sn'de kabul edilen / 5), `requests_per_s` (sağlayıcıya giden istekler, tekrarlar dahil; son 5 sn'lik pencere, kayıt yanıtla yazıldığı için 1 sn geriden), `attempts` (toplam istek) ve `throttled` (429 yanıtı alan istek). Hız sınırının saydığı `requests_per_s`'tir (D24).
395:| `LLM_UNAVAILABLE` | 503 | LLM API'si geçici hatalarla yanıt vermedi (408, 409, 429, 5xx, bağlantı) |
399:| `RATE_LIMITED` | 429 | Bu istemci dakikada `LLM_RATE_PER_MINUTE`'tan (10) fazla üretim başlattı (kitle ya da içerik); `Retry-After` başlığı ve `params.retry_after` (sn) beklemeyi söyler (R36g) |
```

### Araç çağrısı: Grep

```
{
 "pattern": "smoke-live|image-scan",
 "path": "~/Desktop/case_study_claude/scripts",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
scripts/image-scan.sh:8:# image). Accepted exceptions are in scripts/image-scan/<service>.ignore,
scripts/image-scan.sh:10:# vulnerability database into a cache volume. Usage: make image-scan.
scripts/image-scan.sh:35:	if [ -f "$root/scripts/image-scan/$svc.ignore" ]; then
scripts/image-scan.sh:36:		cp "$root/scripts/image-scan/$svc.ignore" "$work/ignore"
scripts/image-scan.sh:66:[ "$fail" = 0 ] && echo "image-scan: passed" || echo "image-scan: FAILED"
scripts/image-scan/postgres.ignore:1:# Accepted findings of the pinned postgres image (make image-scan, R36a).
scripts/smoke-live.sh:7:# Usage: put the key in .env (see .env.example), make up, make smoke-live.
scripts/smoke-live.sh:30:		echo "smoke-live needs an Anthropic API key: the stack uses the $provider LLM."
scripts/smoke-live.sh:31:		echo "Put the key in .env (see .env.example), run make up, then make smoke-live again."
scripts/smoke-live.sh:86:	echo "smoke-live: FAILED. LLM_REQUEST_REJECTED means the API refused a request field;"
scripts/smoke-live.sh:90:echo "smoke-live: passed"
```

### Araç çağrısı: Grep

```
{
 "pattern": "^(test|verify|lint):",
 "path": "~/Desktop/case_study_claude/Makefile",
 "output_mode": "content",
 "-n": true,
 "-A": 6
}
```

#### Araç sonucu

```
42:test: ## Run backend and frontend tests in an isolated, offline compose project
43-	@$(TEST_COMPOSE) down -v --remove-orphans >/dev/null 2>&1 || true
44-	$(TEST_COMPOSE) build backend-test web-test
45-	@rc=0; \
46-	trap '$(TEST_COMPOSE) down -v --remove-orphans >/dev/null 2>&1' EXIT INT TERM; \
47-	$(TEST_COMPOSE) run --rm backend-test || rc=1; \
48-	$(TEST_COMPOSE) run --rm web-test || rc=1; \
--
51:lint: ## Run the Go, TypeScript/Vue and GitHub Actions linters in containers
52-	$(TEST_COMPOSE) build backend-lint web-lint
53-	@rc=0; \
54-	trap '$(TEST_COMPOSE) down --remove-orphans >/dev/null 2>&1' EXIT INT TERM; \
55-	$(TEST_COMPOSE) run --rm backend-lint || rc=1; \
56-	$(TEST_COMPOSE) run --rm web-lint || rc=1; \
57-	$(MAKE) --no-print-directory actionlint || rc=1; \
--
95:verify: ## Phase check: lint, test, stack health and the API smoke test; stops at the first failure
96-	@sh scripts/verify.sh
97-
98-docs-check: ## Check that every make target mentioned in the docs exists
99-	@rc=0; \
100-	trap '$(TEST_COMPOSE) down --remove-orphans >/dev/null 2>&1' EXIT INT TERM; \
101-	$(TEST_COMPOSE) run --rm --build tools /usr/local/bin/docscheck /repo || rc=1; \
```

### Araç çağrısı: Grep

```
{
 "pattern": "scripts/|\\.sh\"",
 "path": "~/Desktop/case_study_claude/backend/internal/policy",
 "output_mode": "content",
 "-n": true,
 "head_limit": 40
}
```

#### Araç sonucu

```
backend/internal/policy/bashguard_test.go:48:	script := filepath.Join(root, ".claude", "hooks", "bash-guard.sh")
backend/internal/policy/commitgate_test.go:20:	script := filepath.Join(repoRoot(t), ".claude", "hooks", "commit-gate.sh")
backend/internal/policy/githooks_test.go:18:	for _, f := range []string{".githooks/pre-commit", "scripts/secrets-scan.sh"} {
backend/internal/policy/verify_test.go:12:// TestVerifyScript runs scripts/verify.sh (the /verify skill) with stub make
backend/internal/policy/verify_test.go:16:	script := readFile(t, "scripts/verify.sh")
backend/internal/policy/verify_test.go:29:		apiSmoke bool   // scripts/api-smoke.sh exists
backend/internal/policy/verify_test.go:55:			write("scripts/verify.sh", script, 0o755)
backend/internal/policy/verify_test.go:56:			write("scripts/smoke.sh", "for i in 1 2 3 4 5 6 7 8 9 10 11 12; do echo \"ok   check $i\"; done\n", 0o644)
backend/internal/policy/verify_test.go:58:				write("scripts/api-smoke.sh", "echo 'sample brief: campaign sent'\n", 0o644)
backend/internal/policy/verify_test.go:76:			cmd := exec.Command("sh", filepath.Join(root, "scripts", "verify.sh"))
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 836,
 "limit": 20
}
```

#### Araç sonucu

```
836	- **Revizyon (2026-11-30, CI ve kullanıcı kararları):** Bütün seed'e (5.000 kişi, 7.035 mesaj) gönder, mesaj satırlarını isteğin içinde yazıyordu. Süre kitleyle doğrusal büyüyordu: yerel üretim derlemesinde 343–368 ms, CI'da `-race` altında 851 ms, CI'ın üretim derlemesinde 1.148 ms. Kullanıcı kararıyla asenkron genişletme seçildi (D1, D8): gönder durumu değiştirir ve kitleyi kimlik ve adres listesi olarak dondurur, mesajları worker bu listeden ekler. Gönderin işi artık kanal başına bir sorgu ve tek satırlık bir yazım; R14a'nın 500 ms'si hem `make test`'te hem api-smoke'ta (üretim derlemesi, nginx üzerinden) ölçülür. Dashboard, mesajlar oluşana kadar sayaçlar yerine "Mesajlar kuyruğa alınıyor…" der (`expanding`). Alternatif (seçilmedi): ölçümü yalnızca üretim derlemesine taşıyıp CI'da raporlamak; R14a yavaş makinede sağlanmazdı.
837	- **Revizyon (2026-11-30, Faz 4 kapanışı):** send-check, sağlayıcının istek sayısını yalnızca ona ulaşan denemelerle karşılaştırır: HTTP yanıtı alan ya da yazılıp yanıtsız kalan denemeler. Reddedilen bağlantı da bir denemedir (D4) ama sağlayıcı onu hiç görmez; eşitlik önceden sağlayıcı kapalıyken doğru bir gönderimi FAIL sayardı (`TestSendCheckCountsOnlyAttemptsThatReachedTheProvider`). Demo brief'in sayıları (2.405 kişi, SMS 1.607, e-posta 1.788) artık testle sabit (`TestDemoBriefAudience`).
838	- **Revizyon (2026-12-01, Faz 5, kullanıcı kararı): zaman damgaları kesin anlardan.** CI'da tüm seed'e gönderimde send-check sağlayıcının kaydında bir saniyede 105 (SMS) ve 101 (e-posta) istek gördü. Sağlayıcının bellekteki kendi sınırlayıcısı ise (gerçek varış anıyla çalışır) hiçbir isteği reddetmedi. Önce ölçüldü, sonra karar verildi.
839	  - **Ölçüm:** Geçici debug loglarıyla bizim gönderim anımız ve sağlayıcıya varış anı Go'da kesin olarak alındı ve aynı koşudaki veritabanı damgalarıyla karşılaştırıldı (iki worker, iki kampanya, varsayılan hatalar, kanal başına en yoğun 1 sn):
840	
841	| Ölçüm | SMS | E-posta |
842	|---|---|---|
843	| Gerçek gönderim anı (geçici log) | 93 | 94 |
844	| Gerçek varış anı (geçici log) | 93 | 94 |
845	| Eski damga: `send_attempts.started_at` | 93 | 94 |
846	| Eski damga: `request_log.received_at` | 98 | 94 |
847	
848	  - **Neden:** Bizim gönderimimiz ve gerçek varış sınırın altındaydı; 100'ü yalnızca kaydın damgası aşıyordu. Eski damga "ifadenin başladığı an eksi Go'da önceden ölçülen süre" idi. İfade bir veritabanı bağlantısı beklediyse bu bekleme varış anına ekleniyor, yük altında damgalar kayıyordu. Yavaş CI'da kayma 100'ü geçirdi. Aynı yöntem `started_at`'te de vardı.
849	  - **Karar:** Damgalar kesin anlardan yazılır. `received_at`, isteğin mock'a vardığı Go anıdır. `started_at` (ve `first_attempt_at`), isteğin başlıklarının yazıldığı Go anıdır (`httptrace.WroteHeaders`; istek hiç çıkmadıysa çağrının başı). İkisine de test saatinin kayması eklenir (D9). Kontrol aynı kalır: herhangi 1 sn'de en fazla 100 istek, sağlayıcının kendi 429'u 0. Testler: `TestArrivalTimeIgnoresTheWaitForTheDatabase` (eski damga 491 ms kayıyordu), `TestAttemptStartIsTheMomentTheRequestLeft` (tek bağlantılı sonuç havuzunda 407 denemenin 185'i 50 ms'den fazla kayıyordu).
850	  - **Düzeltmeden sonra aynı koşul (iki worker, varsayılan hatalar, 7.006 SMS ve 7.683 e-posta isteği):** gerçek gönderim ve varış 91/91, yeni `started_at` ve `received_at` damgaları 91/91, sağlayıcının kendi 429'u 0.
851	  - **Alternatif (seçilmedi):** Kesin anlar için yeni sütunlar; eski damgalar karşılaştırma için kalırdı. Yalnızca test için şemayı büyütür.
852	  - **Gözlem:** Ölçümlerden birinde Mac uykuya geçti (9 dk 45 sn). Uyanınca veritabanı saati ileri atladı, Go'nun monoton saati atlamadı; o an kanal başına 181 istek gitti. Normal çalışmada olmayan bir saat sıçraması; kullanıcı kararıyla düzeltilmedi, faz kaydına gözlem olarak yazılır.
853	- **Revizyon (2026-12-01, Faz 5):** `make chaos`'un hız adımı, sağlayıcının hata oranlarını adım boyunca dışa aktarır. Önceden worker'ı yeniden başlatan komut, bağımlılığı olan mock-provider'ı varsayılan hatalarla yeniden oluşturuyordu ve "hatalar kapalı" ölçümü hatalarla yapılıyordu; adım artık enjekte edilen hata sayısının 0 olduğunu da doğrular. Sağlayıcı ya da veritabanı kesintisinden sonra send-check `OUTAGE=1` ile koşar: sağlayıcının kendi kaydı kesintide eksik kalabildiği için istek ve deneme farkı nedeniyle yazılır; "gönderildi = kabul" ve çift kontrolleri kesin kalır.
854	- **İlgili:** R15, R16, R17d, R18, R20, R44; D2, D4, D7, D16, D21.
855	- **Durum:** Kabul (2026-11-30; Faz 4 M4 planının 1–3. kararları; aynı gün M4'te revize edildi).
```

### Araç çağrısı: Grep

```
{
 "pattern": "outcome\\s+text|outcome IN|kind IN|step IN",
 "path": "~/Desktop/case_study_claude/backend/internal/migrations",
 "output_mode": "content",
 "-n": true,
 "-C": 2
}
```

#### Araç sonucu

```
backend/internal/migrations/00003_campaigns_and_queue.sql-59-    id                uuid PRIMARY KEY,
backend/internal/migrations/00003_campaigns_and_queue.sql-60-    campaign_id       uuid NOT NULL REFERENCES campaigns (id),
backend/internal/migrations/00003_campaigns_and_queue.sql:61:    step              text NOT NULL CHECK (step IN ('segment', 'content')),
backend/internal/migrations/00003_campaigns_and_queue.sql-62-    run_id            uuid NOT NULL,
backend/internal/migrations/00003_campaigns_and_queue.sql-63-    attempt           smallint NOT NULL CHECK (attempt BETWEEN 1 AND 5),
backend/internal/migrations/00003_campaigns_and_queue.sql:64:    kind              text NOT NULL CHECK (kind IN ('initial', 'retry', 'repair')),
backend/internal/migrations/00003_campaigns_and_queue.sql-65-    provider          text NOT NULL CHECK (provider IN ('mock', 'claude')),
backend/internal/migrations/00003_campaigns_and_queue.sql-66-    prompt_version    text NOT NULL,
--
backend/internal/migrations/00003_campaigns_and_queue.sql-77-    stop_reason       text,
backend/internal/migrations/00003_campaigns_and_queue.sql-78-    refusal_category  text,
backend/internal/migrations/00003_campaigns_and_queue.sql:79:    outcome           text NOT NULL CHECK (outcome IN ('valid', 'invalid', 'uninterpretable', 'refusal', 'max_tokens',
backend/internal/migrations/00003_campaigns_and_queue.sql-80-                                                       'retryable_error', 'timeout', 'rejected', 'canceled')),
backend/internal/migrations/00003_campaigns_and_queue.sql-81-    error_code        text,
--
backend/internal/migrations/00004_mock_provider.sql-26-    attempt     integer NOT NULL CHECK (attempt > 0),
backend/internal/migrations/00004_mock_provider.sql-27-    received_at timestamptz NOT NULL DEFAULT clock.app_now(),
backend/internal/migrations/00004_mock_provider.sql:28:    outcome     text NOT NULL CHECK (outcome IN ('accepted', 'replayed', 'in_progress', 'payload_mismatch',
backend/internal/migrations/00004_mock_provider.sql-29-                                                 'invalid_recipient', 'bad_request', 'fault_5xx', 'fault_429',
backend/internal/migrations/00004_mock_provider.sql-30-                                                 'rate_limited', 'timeout_after_accept', 'late_accept_rejected'))
--
backend/internal/migrations/00005_send_attempts.sql-11-    latency_ms    integer NOT NULL CHECK (latency_ms >= 0),
backend/internal/migrations/00005_send_attempts.sql-12-    http_status   smallint,
backend/internal/migrations/00005_send_attempts.sql:13:    outcome       text NOT NULL CHECK (outcome IN ('accepted', 'replayed', 'retryable', 'ambiguous',
backend/internal/migrations/00005_send_attempts.sql-14-                                                   'rejected', 'payload_mismatch')),
backend/internal/migrations/00005_send_attempts.sql-15-    provider_code text CHECK (char_length(provider_code) <= 40),
```

### Araç çağrısı: Grep

```
{
 "pattern": "llm_calls",
 "path": "~/Desktop/case_study_claude/backend/internal/migrations",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/migrations/00003_campaigns_and_queue.sql:58:CREATE TABLE llm_calls (
backend/internal/migrations/00003_campaigns_and_queue.sql:87:CREATE INDEX llm_calls_campaign_idx ON llm_calls (campaign_id, created_at);
backend/internal/migrations/00003_campaigns_and_queue.sql:97:    llm_call_id uuid REFERENCES llm_calls (id),
backend/internal/migrations/00003_campaigns_and_queue.sql:116:    llm_call_id   uuid REFERENCES llm_calls (id),
backend/internal/migrations/00003_campaigns_and_queue.sql:197:GRANT SELECT, INSERT ON segment_versions, content_versions, llm_calls TO scc_app;
```

### Araç çağrısı: Grep

```
{
 "pattern": "SMOKE_LIVE_DRY_RUN|smoke-live",
 "path": "~/Desktop/case_study_claude/docs",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
docs/requirements.md:78:[Omitted long matching line]
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/Makefile",
 "limit": 41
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
21	.PHONY: help up down reset logs ps test lint actionlint smoke api-smoke send-check metrics chaos provider-faults scale-check smoke-live image-scan verify docs-check scrub-check secrets-scan hooks go-tidy web-lock psql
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
```

### Araç çağrısı: Grep

```
{
 "pattern": "internal/api |internal/campaign ",
 "path": "~/Desktop/case_study_claude/CLAUDE.md",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
45:  internal/api           istek kapısı (Host, Origin, JSON, Idempotency-Key, gövde sınırı), kampanya uçları, SSE
51:  internal/campaign      kampanya durum makinesi, CAS'lı depo, servis; kitle ve içerik üretimi, önizleme, hazır olma, onay, gönder, genişletme (Expand), finalizer
```

### Araç çağrısı: SubagentHandback

```
{
 "message": "Kapsam: Faz 5, M3 (LLM hataları ve güvenlik). dcebf14'ten bu yana commit'lenmemiş 38 dosya incelendi: 27'si değişmiş, 11'i yeni. Bash olmadığı için git diff'i göremedim. Dosyaların güncel hâlini okudum; değişen dosyalarda görev mesajında anılan bölümlere odaklandım.\n\nKritik ya da yüksek önemde bulgu yok. 2 orta, 11 düşük bulgu var.\n\n| # | Önem | Kural | Dosya:satır | Bulgu |\n|---|---|---|---|---|\n| 1 | orta | 7 (R36g, R43e) | ~/Desktop/case_study_claude/backend/internal/api/ratelimit_test.go:33-36 | Retry-After için 1–60 arası her değer kabul ediliyor; beklenen değer tam 30. Beklemeden sonra yeniden izin verilmesi, POST /content'in sınırlanması ve haritanın temizliği test edilmiyor |\n| 2 | orta | 7 (R28f) | ~/Desktop/case_study_claude/scripts/smoke-live.sh:28-35; ~/Desktop/case_study_claude/.github/workflows/ci.yml:41-60 | smoke-live'ın kuru koşusu (`SMOKE_LIVE_DRY_RUN=1`) hiçbir otomatik adımda koşmuyor; gerçek API'ye giden tek komutun çalıştığı gösterilmemiş |\n| 3 | düşük | Bitti tanımı (R47) | ~/Desktop/case_study_claude/DECISIONS.md:34; ~/Desktop/case_study_claude/docs/architecture.md:528; ratelimit_test.go:13 | İstemci başı sınırlayıcının kararı DECISIONS'ta ve architecture'da yok. D20'nin özet satırı hâlâ \"refusal fallback açık\" diyor. Test yorumu var olmayan bir \"D19 (phase 5)\" revizyonuna atıf yapıyor |\n| 4 | düşük | R36g, D10 | ~/Desktop/case_study_claude/backend/internal/api/ratelimit.go:38-44, 57-59 | X-Real-IP, isteği gönderen kim olursa olsun kabul ediliyor. nginx'i atlayan bir istemci sınırı aşar ve haritayı büyütür. Haritada 10.000'den fazla kayıt varken her istek bütün haritayı kilit altında tarıyor |\n| 5 | düşük | R36g | ratelimit.go:14-15, 30, 49; ~/Desktop/case_study_claude/docs/api.md:399 | Kod (GCRA: art arda N, sonra 60/N sn'de bir) kayan bir dakikada 2N−1 üretime izin veriyor. Belgeler \"dakikada N'den fazlası reddedilir\" diyor |\n| 6 | düşük | R36g | ratelimit.go:74-82; ~/Desktop/case_study_claude/backend/internal/api/campaigns.go:292-307 | LLM'e hiç ulaşmayan istekler de jeton harcıyor: 428 ya da 409 sürüm hatası, 404, GENERATION_IN_PROGRESS |\n| 7 | düşük | 5 (D9) | ratelimit.go:75 | Zaman kararı `time.Now()` ile veriliyor. Bu, D9'un \"her zaman kararı app_now() ile\" kuralına belgelenmemiş bir istisna. `allow`'un `now` parametresi hiçbir testte kullanılmıyor |\n| 8 | düşük | 3, R32d | ~/Desktop/case_study_claude/backend/internal/campaign/llmcalls.go:53-57; ~/Desktop/case_study_claude/web/src/components/LLMCallsPanel.vue:77-118 | /llm-calls bütün kayıtları sınırsız döndürüyor. Her ham çıktı 64 KiB'a kadar çıkabiliyor ve kapalı `<details>` içinde de DOM'a basılıyor |\n| 9 | düşük | 7 (R26f) | ~/Desktop/case_study_claude/backend/internal/api/llm_errors_test.go:37, 66-77; ~/Desktop/case_study_claude/web/src/__tests__/errors.spec.ts:36-40 | Akış matrisi 15 hata sınıfının yalnızca 7'sini sınıyor, yorumu ise \"the same classes\" diyor. `slow` senaryosunda çağrı sayısına bakılmıyor. RATE_LIMITED metnindeki yer tutucu test edilmiyor |\n| 10 | düşük | R28f | ~/Desktop/case_study_claude/scripts/smoke-live.sh:13, 66-75, 85-88 | İçerik isteği akış başlamadan JSON hatayla dönerse (429, 409) hata kodu boş basılıyor ve sondaki ipucu yanıltıcı. `.env`'deki WEB_PORT okunmuyor |\n| 11 | düşük | En az yetki | smoke-live.sh:20; ~/Desktop/case_study_claude/scripts/image-scan.sh:40-41 | psql süper kullanıcı `scc_migrator` ile bağlanıyor. Trivy root olarak, varsayılan Linux yetenekleriyle (capabilities) ve iki geçişte de ağ açıkken koşuyor |\n| 12 | düşük | R32d | LLMCallsPanel.vue:30-32 | Panel yalnızca ilk açılışta yükleniyor; yeni bir üretimden sonra eski liste görünmeye devam ediyor |\n| 13 | düşük | POSIX sh | smoke-live.sh:26-27, 58, 60, 73; image-scan.sh:17 | `grep -o` ve `grep -A` POSIX değil. dash'te Ctrl-C'de EXIT trap'i çalışmaz; yüzlerce MB'lık imaj tar'ı geçici dizinde kalır |\n\n**Bulguların ayrıntısı**\n\n- **#1, ~/Desktop/case_study_claude/backend/internal/api/ratelimit_test.go:33-36**\n  - Sorun: N=2'de üçüncü isteğin beklemesi tam 30 sn (ahead 60 − slack 30). Test 1–60 arası her değeri kabul ettiği için slack'i unutan (60 döndüren) ya da 1 döndüren bir hata da geçer.\n  - Eksikler:\n    - Bekleme dolunca aynı istemcinin yeniden izin aldığı sınanmıyor; istemciyi kalıcı olarak kilitleyen bir hata yakalanmaz.\n    - POST /content'in sınırlandığı sınanmıyor (api.go:114).\n    - 10.000 kayıt üstündeki temizlik sınanmıyor.\n  - İlgili: R36g, R43e.\n  - Düzeltme yönü: `allow`'u enjekte edilen zamanla birim testine alın (art arda N istek, tam bekleme, yeniden dolum, temizlik) ve /content için tek bir HTTP kontrolü ekleyin.\n\n- **#2, ~/Desktop/case_study_claude/scripts/smoke-live.sh:28-35**\n  - Sorun: Kuru koşu modu var ama ne CI'ın smoke işinde (yığın zaten ayakta) ne verify'da ne de bir testte çağrılıyor. Betikteki sabit `If-Match: \"2\"`, SSE ayrıştırması ve psql sorgusu fark edilmeden bozulabilir. Betiği ilk koşan, key'i olan değerlendirici olur.\n  - Repoda betiğin koştuğuna dair bir kayıt da yok.\n  - İlgili: R28f; CLAUDE.md'deki \"çalıştığını varsayma\" kuralı.\n  - Düzeltme yönü: CI smoke işine ya da api-smoke'un sonuna `SMOKE_LIVE_DRY_RUN=1 make smoke-live` adımı ekleyin.\n\n- **#3, ~/Desktop/case_study_claude/DECISIONS.md:34, ~/Desktop/case_study_claude/docs/architecture.md:528**\n  - Sorun: Davranışı değiştiren bir tasarım (bellekte GCRA, anahtar X-Real-IP, varsayılan 10, art arda 10, tek api süreci) DECISIONS'ta ne yeni karar ne revizyon olarak var.\n  - architecture.md:528 sınırı hâlâ \"bonus\" olarak anıyor.\n  - D20'nin özet satırı fallback'i \"açık\" diyor; revizyon ise varsayılanı kapattı.\n  - README, kullanıcının göreceği 429 davranışını anlatmıyor.\n  - ratelimit_test.go:13 var olmayan bir \"D19 (phase 5)\" revizyonuna atıf yapıyor.\n  - Etkisi: CLAUDE.md'nin bitti tanımının 2. maddesi karşılanmıyor; bu hâliyle değişiklik \"bitti\" sayılmaz.\n  - Düzeltme yönü: Alternatifleriyle bir karar kaydı ekleyin (kampanya başına sınır, DB'de sınırlayıcı, nginx `limit_req`); architecture.md'yi, D20'nin özet satırını ve test yorumunu güncelleyin.\n\n- **#4, ~/Desktop/case_study_claude/backend/internal/api/ratelimit.go:38-44, 57-59**\n  - nginx üzerinden sahtelenemiyor: nginx.conf:52'deki `proxy_set_header`, istemcinin gönderdiği X-Real-IP'nin yerine `$remote_addr`'ı koyar.\n  - Ama `clientKey` başlığa, isteği kimin gönderdiğine bakmadan güveniyor. nginx'i atlayan biri her istekte farklı bir değer göndererek sınırı aşabilir ve her değer haritaya bir kayıt ekler:\n    - core ağındaki herhangi bir konteyner;\n    - olası: Linux host'ta edge köprüsündeki api IP'sine doğrudan bağlanan yerel bir süreç.\n  - Kayıtlar en geç bir dakikada boşa düşer ama yalnızca harita 10.000'i aşınca silinir. Harita bu eşiğin üstündeyken her istek bütün haritayı mutex altında dolaşır (O(n)) ve bütün üretim isteklerini sıraya sokar.\n  - Pratikte Docker NAT'ının arkasında bütün tarayıcı istemcileri tek bir anahtara düşer. Arayüz, api-smoke (7 üretim) ve smoke-live aynı 10'luk kovayı paylaşır; \"istemci başına\" sınır fiilen kurulum başına sınırdır.\n  - Önem düşük, çünkü tasarım gereği giriş yok ve localhost güvenilir (Y1, D10).\n  - Düzeltme yönü: X-Real-IP'ye yalnızca proxy'den (web'in ağı ya da adresi) gelince güvenin; temizliği istek başına değil zamanlayıcıyla yapın.\n\n- **#5, ~/Desktop/case_study_claude/backend/internal/api/ratelimit.go:14-15, 30, 49**\n  - Sorun: N=10'da t=0'da 10 istek geçer, sonra 6 sn'de bir istek geçer; ilk 60 sn'de toplam 19 istek kabul edilir.\n  - ~/Desktop/case_study_claude/docs/api.md:399 \"dakikada 10'dan fazla üretim başlattı\" diyor; kod yorumu ve test yorumu da \"N per minute\" diyor.\n  - İlgili: R36g (öneri 10/dk).\n  - Düzeltme yönü: Ya belgeyi davranışa uydurun (\"ortalama N/dk, art arda en fazla N\") ya da davranışı belgeye (kayan pencere); karar sizin.\n\n- **#6, ~/Desktop/case_study_claude/backend/internal/api/ratelimit.go:74-82**\n  - Sorun: Sınırlayıcı jetonu `ifMatch`, gövde, kampanyanın varlığı ve kira kontrollerinden önce harcıyor. Eski sekmeden gelen 409 VERSION_CONFLICT ya da ikinci sekmenin GENERATION_IN_PROGRESS'i LLM'e hiç gitmeden bütçeden düşer.\n  - Soruların yanıtı (temiz): Reddedilen istek ne jeton harcıyor, ne üretim kirası alıyor, ne de idempotency kaydı yazıyor. Üretim uçları `withReplay` kullanmıyor; kapı yalnızca anahtarın biçimine bakıyor. 429 yanıtı saklanmadığı için aynı anahtarla bekleme sonrası tekrar çalışır.\n  - Düzeltme yönü: Jetonu ucuz doğrulamalardan sonra harcamak ya da LLM'e gitmeden biten istekte geri vermek; karar sizin.\n\n- **#7, ~/Desktop/case_study_claude/backend/internal/api/ratelimit.go:75**\n  - Sorun: D9 \"zamana bağlı her karar app_now()'dan okunur\" diyor; sınırlayıcı süreç içi monoton saati kullanıyor.\n  - Tek süreçlik bir bellek sınırlayıcısı için monoton saat savunulabilir, ama istisna belgelenmemiş. Test gerçek zamana dayanıyor.\n  - Düzeltme yönü: İstisnayı D9'a ya da yeni karar kaydına yazın; testte enjekte edilen zamanı kullanın.\n\n- **#8, ~/Desktop/case_study_claude/backend/internal/campaign/llmcalls.go:53-57**\n  - Escape doğru: ham çıktı `<pre>` içinde metin interpolasyonuyla basılıyor ve llm-calls.spec `<img onerror>`'ın çalışmadığını sınıyor.\n  - Sorun boyut:\n    - Uç limit ya da sayfalama yok. Her üretim en fazla 5 çağrı yapar, her ham çıktı 64 KiB'a kadar çıkabilir; tekrarlarla dolu uzun bir oturumda yanıt MB'larca olur.\n    - Sunucu bütün satırları belleğe alıyor (`CollectRows`, ardından `Marshal`).\n    - Vue, kapalı `<details>` içeriğini de DOM'a basıyor (LLMCallsPanel.vue:112-117).\n  - Düzeltme yönü: Son N çalıştırmayla sınırlayın ya da ham çıktıyı çağrı açıldığında ayrıca yükleyin.\n\n- **#9, ~/Desktop/case_study_claude/backend/internal/api/llm_errors_test.go:66-77, 37**\n  - Sorun: Akış matrisi 7 senaryo içeriyor. HTTP düzeyinde akışta sınanmayanlar: 401 (LLM_AUTH_FAILED), 403, 404, 429, 5xx, empty ve invalid_json. Bir kısmı runner düzeyinde internal/llm/stream_test.go'da var.\n  - `slow` satırında `calls` 0 (\"bakılmaz\"); oysa R32a her çağrının kaydını ister.\n  - ~/Desktop/case_study_claude/web/src/__tests__/errors.spec.ts:36-40 yalnızca LLM_OUTPUT_INVALID'in yer tutucusunu dolduruyor. RATE_LIMITED'in `{retry_after}` yer tutucusu ile Go'daki parametre adı arasında çapraz kontrol yok.\n  - İlgili: R26f.\n  - Düzeltme yönü: Matrisi genişletin ya da yorumu düzeltin; `slow` için çağrı sayısını assert edin; RATE_LIMITED metninin render'ını test edin.\n\n- **#10, ~/Desktop/case_study_claude/scripts/smoke-live.sh:66-75, 85-88, 13**\n  - Sorun: POST /content akış başlamadan JSON hata dönerse (429 RATE_LIMITED, 409, 404), `$work/stream` JSON tutar ve `grep -A1 '^event: error'` hiçbir şey bulmaz. Çıktı boş nedenli \"FAIL content: \" olur; ardından ipucu sorunu LLM_REFUSAL_FALLBACK'e bağlar.\n  - Port yalnızca kabuk ortamındaki WEB_PORT'tan okunuyor. Key'i `.env`'e yazarken WEB_PORT'u da orada değiştiren kullanıcı yanlış bir \"make up first\" mesajı alır. api-smoke'ta da aynı kalıp var.\n  - Düzeltme yönü: HTTP durumunu `-w` ile alıp JSON'daki kodu basın; portu `make up`'taki gibi `docker compose port web 8080`'den okuyun.\n\n- **#11, ~/Desktop/case_study_claude/scripts/smoke-live.sh:20, ~/Desktop/case_study_claude/scripts/image-scan.sh:40-41**\n  - smoke-live, `llm_calls`'ı `scc_migrator` ile okuyor. Bu rol POSTGRES_USER olduğu için süper kullanıcı; oysa `scc_app` rolünün `llm_calls` üzerinde SELECT yetkisi var (00003:197). Bu, api-smoke, send-check ve chaos'taki mevcut kalıp.\n  - Trivy root olarak, `--cap-drop ALL` ve `no-new-privileges` olmadan koşuyor. İkinci geçiş `--skip-db-update` kullandığı hâlde ağı açık.\n  - İyi olanlar: Docker soketi verilmiyor, tar salt okunur bağlanıyor, Trivy digest'le sabit.\n  - Gizli bilgi açısından iki betik temiz:\n    - Makefile `.env`'i içe almıyor, yani betikler key'i ortamlarında görmüyor.\n    - smoke-live yalnızca sağlayıcıyı, modeli ve toplamları basıyor.\n    - Trivy yalnızca zafiyet tarıyor (`--scanners vuln`).\n  - Düzeltme yönü: En az yetki: salt okunur bir rol kullanın; Trivy'de yetenekleri düşürün, `no-new-privileges` verin ve ikinci geçişi `--network none` ile koşun.\n\n- **#12, ~/Desktop/case_study_claude/web/src/components/LLMCallsPanel.vue:30-32**\n  - Sorun: Liste yalnızca `calls === null` iken yükleniyor. Panel açıkken yapılan yeni üretimden sonra \"Yenile\"ye basılana kadar eski kayıtlar görünüyor.\n  - İlgili: R32d.\n  - Düzeltme yönü: Panel açıksa kampanya sürümü ya da üretim bitişi değişince yeniden yükleyin.\n\n- **#13, ~/Desktop/case_study_claude/scripts/smoke-live.sh:26-27, 73; ~/Desktop/case_study_claude/scripts/image-scan.sh:17**\n  - `grep -o` ve `grep -A` POSIX değil; GNU, BSD ve BusyBox'ta çalışır, api-smoke'ta da var. `mktemp -d` POSIX değil ama her yerde var.\n  - `${2:+-H \"If-Match: \\\"$2\\\"\"}` dash, bash ve ash'te doğru genişler.\n  - Asıl sorun: Ubuntu'nun /bin/sh'ı olan dash, SIGINT'te EXIT trap'ini çalıştırmaz. image-scan Ctrl-C ile kesilirse `image.tar` geçici dizinde kalır.\n  - Düzeltme yönü: trap'e INT ve TERM'i de ekleyin; isterseniz `grep -A1` yerine sed kullanın.\n\n**Kural bazında durum**\n\n1. **Rune ile sayım: kapsam dışı.** Değişen dosyalarda metin sayan ya da kırpan yeni kod yok; LLMCallsPanel, errors.ts, ratelimit.go ve smoke-live'a bakıldı.\n2. **Parametreli SQL: temiz.**\n   - llmcalls.go'daki sorgu sabit metin ve `$1` kullanıyor.\n   - smoke-live, regex'le doğrulanmış kimliği psql değişkeni (`:'id'`) olarak bağlıyor.\n   - `fmt.Sprint*` ile ya da birleştirmeyle kurulan SQL yok.\n3. **LLM çıktısı ve escape: temiz.**\n   - Ham çıktı `{{ }}` ile `<pre>` içinde basılıyor; doğrulama hataları `fieldMessage` ile metin olarak gösteriliyor.\n   - Arayüzde `v-html`, `innerHTML` ya da `insertAdjacentHTML` yok (Grep ile doğrulandı).\n   - Yeni mock senaryoları yalnızca API hatası üretiyor. LLM'e giden veri değişmedi (R30d); smoke-live gerçek API'ye yalnızca örnek brief'i gönderiyor.\n4. **Idempotency ve sürüm: temiz.**\n   - Sınırlayıcı handler'dan önce çalışıyor; kira almıyor, idempotency kaydı yazmıyor, reddedilen istek jeton harcamıyor.\n   - Yeni uç salt okunur; `status` yazımı yok.\n   - Karşı yöndeki yan etki #6'da.\n5. **Retry-After: bulgu var (#7, düşük).**\n   - Üretilen Retry-After tamsayı saniye ve en az 1; değer params'ta da var. Arayüz bekleme süresini gösteriyor, kendiliğinden yeniden denemiyor.\n   - LLM tarafındaki 429 davranışı değişmedi (`rate_limited` → 3 çağrı).\n6. **Loglarda kişisel veri: temiz.**\n   - Yeni log satırlarında kişisel veri yok; erişim logu IP yazmıyor.\n   - send-check tablosu yalnızca toplam basıyor.\n   - /llm-calls key içermiyor: TestTheAPIKeyNeverLeaves `raw_output`, `error_code` ve `validation_errors` sütunlarını tarıyor.\n7. **Testler: bulgu var (#1, #2, #9).**\n   - Yeni testlerde koşulsuz Skip, `.only` ya da `time.Sleep` yok.\n   - metrics_test değişikliği zayıflatma değil:\n     - Alt sınır, D24 kaydındaki 50 ms'den 2 ms'ye sıkılaştı; eski hatanın yönü (başlangıç varıştan sonra) artık daha sıkı yakalanıyor.\n     - Üst sınır fiziksel olarak doğru: gecikme `Do`'dan önce ölçülmeye başlıyor, bu yüzden Sent ≤ varış ≤ Sent + gecikme.\n\n**Görev mesajındaki ek soruların yanıtları**\n\n- **X-Real-IP'yi kim ayarlayabilir:** nginx üzerinden gelen istemci ayarlayamaz. nginx'i atlayan biri ayarlayabilir (#4).\n- **Haritanın büyümesi:** En fazla son bir dakikadaki farklı anahtar sayısı kadar büyür; nginx arkasında pratikte tek kayıt kalır (#4).\n- **429 başka bir şey harcıyor mu:** Hayır (#6).\n- **Betiklerde gizli bilgi:** Basılmıyor. Yetki ve taşınabilirlik konuları #11 ve #13'te.\n- **Ham çıktının gösterimi:** Escape doğru; boyut sınırsız (#8).\n\n**Doğrulanamayanlar**\n\n- git diff'e erişemediğim için değişen dosyalarda (README, CLAUDE.md, tr.ts ve diğerleri) görev mesajında anılmayan başka değişiklik olup olmadığını bilemiyorum.\n- nginx'in istemcinin gönderdiği X-Real-IP'yi gerçekten ezdiği hiçbir testte sınanmıyor. nginx'in davranışı böyle, ama api-smoke sahte başlıkla bir istek göndermiyor.\n- Linux host'tan edge köprüsündeki api IP'sine doğrudan erişilebilmesi (olası) Docker sürümüne bağlı.\n- smoke.sh'taki `no_root` kontrolü, `docker compose top`'un tek tablolu (SERVICE, #, UID) çıktısını varsayıyor. Eski biçimde `$3` PPID olur ve kontrol sessizce geçer.\n- SMOKE_LIVE_DRY_RUN'ın ve `make image-scan`'in gerçekten koşup geçtiği repoda kayıtlı değil. Trivy digest'inin index digest'i olup olmadığını ve D18'deki bulgu sayılarını yalnızca okuyarak doğrulayamam.\n- Olası: `.env`'de bozuk bir satır varsa compose'un ayrıştırma hatası o satırı (key dahil) yazdırabilir. image-scan derleme başarısız olunca `tail -20 build.log` ile bunu basar. compose-go'nun hata biçimine bağlı.\n- api-smoke, 10'luk kovanın 7'sini yaklaşık bir dakikada harcıyor. Hemen öncesinde arayüzde yapılan üretimlerden sonra 429 alıp almayacağı çalışma anındaki zamanlamaya bağlı."
}
```

#### Araç sonucu

```
{"success":true,"message":"Report delivered to your caller."}
```
