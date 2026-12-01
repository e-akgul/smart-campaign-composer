# Ajan 46: general-purpose — Audit frontend flow risks

Başlangıç 2026-12-01 13:27:12 · model claude-opus-5-5 · ana oturumdaki çağrı `toolu_01GHDbbBEogvEaWC5JVXJSgw`

## Görev · 2026-12-01 13:27:12

Read-only audit of the Vue frontend of the Smart Campaign Composer repo at ~/Desktop/case_study_claude/web. Do NOT edit any file and do NOT run npm, make, docker or tests; reading files and grep are fine. Read ~/Desktop/case_study_claude/CLAUDE.md, then DECISIONS.md D7, D13, D23, D27–D30 and docs/api.md to learn the intended behaviour and accepted costs.

Area: web/src (stores/campaign.ts, stores/meta.ts, api/client.ts, api/sse.ts, api/live.ts, views/*, components/* — especially CampaignView, ContentPanel, ContentEditor, LiveDraft, SegmentPanel, SegmentValueForm, ApprovalPanel, SendDialog, SchedulePanel, SendDashboard, CampaignSummary, StepRail, RecipientPreview, LLMCallsPanel, LanguageToggle, ABToggle, CampaignListView, NewCampaignView), i18n/*, text/*.

Look for, with a concrete scenario each: state that goes stale or mixes campaigns when navigating between campaigns mid-request or mid-stream; double submits; timers, intervals, EventSource or fetch streams that leak after unmount or keep running for the wrong campaign; reconnect storms; unsaved edits lost silently (tab switch, option toggles, regenerate, navigation away with no warning); race between the live stream and store.refresh; error states with no way out or with technical text shown to the user; buttons enabled when the server will refuse, or disabled with no explanation; times shown in the wrong zone; Turkish casing or counting mistakes (toLowerCase, .length, trim); inconsistent labels across screens (status names, set names "Türkçe A", "Deneme modeli"); layout shifts; anything a marketer would find absurd or confusing; places where the recent redesign (D29) or text sets (D30) broke an earlier intended behaviour. Separate documented costs from new problems.

Report: a table ranked by severity (critical/high/medium/low) with file:line, the defect, a concrete user scenario, your confidence (confirmed by reading / likely / possible), and whether it is new or documented. Then short details for medium and above. Write the report in Turkish, plain and concise.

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
 "command": "grep -n \"^## D\\|^### D\" DECISIONS.md | head -60; find web/src -type f | grep -v node_modules | xargs wc -l | sort -n | tail -70",
 "description": "List decisions and frontend files with sizes"
}
```

#### Araç sonucu

```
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
       8 web/src/views/NotFoundView.vue
      13 web/src/__tests__/index-html.spec.ts
      15 web/src/views/UnsubscribeView.vue
      17 web/src/__tests__/char-counter.spec.ts
      19 web/src/main.ts
      19 web/src/router/index.ts
      21 web/src/__tests__/font.spec.ts
      31 web/src/stores/meta.ts
      32 web/src/__tests__/helpers.ts
      33 web/src/__tests__/app.spec.ts
      35 web/src/components/SegmentWarnings.vue
      37 web/src/components/CharCounter.vue
      38 web/src/__tests__/rule-list.spec.ts
      41 web/src/text/title.ts
      44 web/src/components/RuleList.vue
      47 web/src/components/ContentWarnings.vue
      48 web/src/stores/dashboard.ts
      49 web/src/__tests__/errors.spec.ts
      51 web/src/api/live.ts
      53 web/src/__tests__/campaign-list.spec.ts
      53 web/src/components/ProviderBadge.vue
      56 web/src/__tests__/text-vectors.spec.ts
      58 web/src/components/StatusBadge.vue
      59 web/src/__tests__/client.spec.ts
      61 web/src/components/ABToggle.vue
      66 web/src/components/LanguageToggle.vue
      70 web/src/components/ChannelToggles.vue
      72 web/src/__tests__/llm-calls.spec.ts
      92 web/src/components/BriefEditor.vue
      93 web/src/shared/text-vectors.json
      94 web/src/api/sse.ts
     100 web/src/api/client.ts
     109 web/src/i18n/errors.ts
     115 web/src/components/ErrorBanner.vue
     116 web/src/components/AudienceCounts.vue
     132 web/src/App.vue
     133 web/src/text/count.ts
     156 web/src/components/SendDialog.vue
     159 web/src/components/SegmentValueForm.vue
     165 web/src/components/StepRail.vue
     170 web/src/components/RecipientPreview.vue
     181 web/src/components/LLMCallsPanel.vue
     190 web/src/components/LiveDraft.vue
     212 web/src/i18n/tr.ts
     223 web/src/components/SchedulePanel.vue
     246 web/src/__tests__/schedule.spec.ts
     247 web/src/views/NewCampaignView.vue
     260 web/src/__tests__/languages.spec.ts
     265 web/src/components/ApprovalPanel.vue
     277 web/src/components/CampaignSummary.vue
     286 web/src/views/CampaignListView.vue
     292 web/src/styles/base.css
     297 web/src/api/types.ts
     320 web/src/components/ContentPanel.vue
     325 web/src/__tests__/redesign.spec.ts
     345 web/src/__tests__/segment-generate.spec.ts
     348 web/src/components/SegmentPanel.vue
     356 web/src/stores/campaign.ts
     400 web/src/__tests__/ui-gaps.spec.ts
     419 web/src/components/ContentEditor.vue
     443 web/src/views/CampaignView.vue
     459 web/src/__tests__/send-flow.spec.ts
     520 web/src/__tests__/content-stream.spec.ts
     700 web/src/components/SendDashboard.vue
   10391 total
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 309,336p DECISIONS.md; sed -n 494,545p DECISIONS.md; sed -n 846,865p DECISIONS.md; sed -n 949,1200p DECISIONS.md",
 "description": "Read relevant decisions"
}
```

#### Araç sonucu

```
<persisted-output>
Output too large (45.7KB). Full output saved to: ~/.claude/projects/-Users-<kullanici>-Desktop-case-study-claude/5e0b3c44-c337-419f-84a1-1c1c5db697b2/tool-results/bl7tvt0e9.txt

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

[Tam çıktı, bl7tvt0e9.txt:]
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
- **Durum:** Kabul (2026-12-01; kullanıcı taslağı onayladı).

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
| Bölme | Kişi başına `md5("<kampanya id>:<kullanıcı id>")`'nin ilk baytı tek ise B (`dispatch.Enqueue` SQL'de, `campaign.abBucket` önizlemede, aynı hesap). Seçim `messages.variant`'a yazılır | Kanal başına tam yarı yarıya bölme (`row_number`) | Kişi iki kanalda da aynı kolu alır ve yeniden genişletme aynı sonucu verir; test kirlenmez. Bedel: bölme rastgeledir, küçük kitlede kollar %50'den birkaç puan sapabilir (R53'ün "%2 içinde" ölçütü yalnızca büyük kitlede tutar); dashboard payı gösterir |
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

## Review soruları (requirements.md Ek B)

1. **Neden Claude'a salt-okunur bir replikada SQL yazdırmadık?** (D5)
   - Salt-okunur SQL bile her sütunu okuyabilir; kişisel veriye erişim açılır.
   - İzin filtresi sorgudan çıkarılabilir; pahalı sorgular servis dışı bırakmaya yol açabilir.
   - Üretilen SQL'in anlamı doğrulanamaz ve kullanıcıya insan-okunur gösterilemez.
   - DSL ise beyaz liste, kanonikleştirme, açıklanabilirlik ve zorunlu izin filtresi sağlar.
2. **Gönderim "exactly-once" mı?** (D3) Ağ üzerinden kesin "bir kez" garanti edilemez.
   - Teslim at-least-once'tır; idempotent alıcıyla birlikte etkin olarak bir kez olur.
   - Belirsiz sonuçlar anahtar tekrarıyla çözülür; tekrarlar DB kısıtları ve korunan yazımlarla emilir.
3. **Hız sınırlayıcı worker'lar arasında nasıl paylaşılıyor; retry'lar dahil mi?** (D2) Kanal başına tek bir Postgres satırı tüm worker'ların slotlarını dağıtır. Retry'lar da slot alır. Slot zamanları DB saatinden gelir; worker'lar göreli bekler.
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

```

### Araç çağrısı: Read

```
{
 "file_path": "~/.claude/projects/-Users-<kullanici>-Desktop-case-study-claude/5e0b3c44-c337-419f-84a1-1c1c5db697b2/tool-results/bl7tvt0e9.txt"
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
29	## D13 — Tekrarlanan istekler ve eşzamanlı düzenleme
30	
31	- **Bağlam:**
32	  - Ağ tekrarları ve çift tıklama tek bir etki üretmeli.
33	  - İki sekmeden yapılan düzenlemeler birbirini sessizce ezmemeli.
34	  - Aynı anda tek üretim olmalı (R33).
35	- **Seçenekler:**
36	  - (a) DB'de idempotency kaydı + CAS + `If-Match` + üretim kirası;
37	  - (b) bellek içi mutex;
38	  - (c) Redis SETNX;
39	  - (d) son yazan kazanır.
40	- **Karar:** (a).
41	  - **Idempotency kaydı:**
42	    - `Idempotency-Key` veri değiştiren her istekte zorunludur; CSRF koruması da buna dayanır (D10). Kayıtlı yanıtın tekrarı yalnızca oluşturma, onay ve gönderde yapılır. Düzenlemelerde tekrarlanan istek eski `If-Match` ile gelir ve 409 alır; ikinci bir etki oluşmaz.
43	    - (kapsam, anahtar) birincil anahtarlı satır, istek özeti ve yanıtla birlikte, etkiyle aynı transaction'da yazılır.
44	    - Aynı anahtarla eşzamanlı gelen ikinci istek, ilki commit edene kadar bekler ve onun yanıtını tekrarlar; ilki geri alındıysa kendisi devam eder.
45	    - Aynı anahtar, farklı gövde → 422.
46	  - **Geçişler** her durumda CAS ile yapılır: 20 paralel gönder → bir 202, on dokuz 409.
47	  - **Düzenleme ve onay:**
48	    - Segment ve içerik düzenlemeleri değişmez sürüm oluşturur; brief ve kanal seti kampanya satırındadır. Hepsi `If-Match: <kampanya sürümü>` ister ve `campaigns.version`'ı artırır (D8).
49	    - LLM üretim istekleri (`POST …/segment`, `POST …/content`) de birer değişikliktir ve `If-Match` taşır. Sürüm, üretim kirası alınırken ve sonuç yazılırken kontrol edilir; arada değişiklik olduysa sonuç atılır ve 409 döner.
50	    - Segment koşullarının değerleri `PUT /api/campaigns/{id}/segment` ile düzeltilir; sonuç aynı doğrulayıcılardan geçer (R5c).
51	    - Onay ve gönder, kullanıcının gördüğü kampanya sürümünü taşır ve CAS bu sürümle yapılır. B sekmesinde düzenleme ya da yeniden onay yapılmışsa A sekmesinin eski onay ya da gönder isteği 409 alır (S5, S6).
52	    - Gönderde kitle oluşturma 0 satır üretirse transaction geri alınır ve 409 döner (R4e).
53	  - **Üretim:** Kira doluysa ikinci üretim isteği 409 alır.
54	  - **Arayüz:** Butonlar istek süresince pasif kalır.
55	- **Gerekçe:** Etkiyle anahtar kaydı arasında çökme olsa da anlam kesin kalır.
56	  - (b) birden çok API örneğinde çalışmaz.
57	  - (c) DB etkisiyle atomik değil.
58	  - (d) veri kaybettirir.
59	- **Bedel:** İstek başına bir satır ve 24 saatlik temizlik. Tek kampanya sürümü kullanıldığı için farklı bölümlerdeki eşzamanlı düzenlemeler de çakışır; bu bilinçli, çünkü onay tutarlı bir bütünü kilitler. Uzun bir üretimin sonucu, arada yapılan bir düzenleme yüzünden atılabilir; o çağrının LLM maliyeti boşa gider.
60	- **Revizyon (2026-11-29, bağımsız inceleme):**
61	  - `Idempotency-Key` tanımı D10 ile birleştirildi (B11).
62	  - Onay ve gönder kampanya sürümüyle CAS yapar; S5'teki ABA durumu kapandı (B5).
63	  - Segment düzenleme ucu ve boş kitle reddi eklendi (B9, B10).
64	- **Revizyon (2026-11-29, mimari genişletme):** LLM üretim istekleri de `If-Match` taşır; üretim sürerken yapılan bir değişiklik sonucu geçersiz kılar.
65	- **Revizyon (2026-11-30, Faz 4):**
66	  - Yalnızca 2xx yanıtlar saklanır. Hata etkiyle birlikte geri alınır ve anahtarı serbest bırakır; aynı anahtarla yeniden deneme başarılı olabilir.
67	  - Kapsam: yöntem ve yol (oluşturmada `POST /api/campaigns`).
68	  - Yanıt bayt olarak saklanır ve tekrarda bayt bayt döner.
69	  - Eşzamanlı aynı anahtarlı on istekten yalnızca biri etki üretir (`TestConcurrentDuplicatesProduceOneEffect`). Aynı sürümle gelen sekiz eşzamanlı düzenlemeden yalnızca biri geçer (`TestConcurrentEditsOneWins`).
70	- **Revizyon (2026-11-30, Faz 4 M4):** Onay ve gönder de kayıtlı yanıtı tekrar eder. Kapsam kampanya kimliğini içerir (`POST /api/campaigns/{id}/approve`); özet `If-Match`'i ve gövdeyi kapsar, aynı anahtarla başka sürüm ya da gövde 422 alır. Gönderin 202'si küçüktür (durum, sürüm, kanal başına kuyruğa alınan); arayüz ardından kampanyayı okur. Arayüz eylem başına bir anahtarı başarıya kadar tutar ve ağ hatasından sonra aynı anahtarla dener (R39b).
71	- **Revizyon (2026-12-01, Faz 5, M4 kod incelemesi): Arayüz aynı ilkelere uyar.**
72	  - **Sürüm çakışması:** "Tekrar dene" kampanyayı yeniden okur ve eski değerleri tutan düzeltme formunu kapatır; form segment kimliğine bağlıdır. Önceden form açık kalıyordu; sonraki kayıt yeni sürümle gidip öbür sekmenin kuralını, kullanıcı onu görmeden eziyordu (S7).
73	  - **Başarısız değer kaydı:** "Tekrar dene", formun o anki değerlerini kaydeder (önceden hatadan önceki kopyayı). Formdan vazgeçmek başarısız kaydı da bırakır. Kayıt sürerken ikinci tıklama bir şey yapmaz.
74	  - **Kampanya değişimi:** Bir kampanyanın işi sürerken (kitle üretimi, içerik akışı, kayıtlar) başka bir kampanya açılırsa, geç gelen yanıt yeni sayfaya yazılmaz ve yeni sayfa o işle meşgul görünmez. Sayfa yüklemeleri de sıralıdır: önce açılanın geç yanıtı sonrakinin yerini almaz.
75	  - **Onaylı kampanyada kaydedilmemiş içerik:** "Gönder" bekler ve nedenini söyler. Giden onaylanan metindir; ekranda başka bir metin dururken gönderilmemeli (R13).
76	  - **Testler:** `segment-generate.spec.ts` (çakışmada form kapanır, vazgeçince hata kalkar, güncel değerler gider, çift tıklamada tek PUT), `ui-gaps.spec.ts` (geç kitle yanıtı ve eski içerik akışı yeni sayfaya yazılmaz, onaylı kampanyada gönder bekler).
77	- **İlgili:** R4, R5, R33, R39.
78	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).
79	
80	## D14 — Teknoloji yığını
81	## D23 — Akışlı içerik üretimi
82	
83	- **Bağlam:** İçerik ekrana akarak gelmeli (R7b), ama yalnızca doğrulanmış sonuç kaydedilir (R7c). Akış yarıda kesilirse hiçbir şey kaydedilmez (R7d). İstemci giderse çağrı iptal edilir (R26e, Y13). Key olmadığı için gerçek akışın zamanlaması ölçülemiyor.
84	- **Karar ve alternatifler:**
85	
86	| Konu | Karar | Alternatif | Neden |
87	|---|---|---|---|
88	| Taşıma | `POST /content` yanıtı SSE; tarayıcı `fetch` ve `ReadableStream` ile okur. Akıştan önceki hatalar normal JSON zarfı; sonrakiler `error` olayı. `retry:` satırı yok | EventSource ile GET | EventSource'un kendiliğinden yeniden bağlanması ücretli çağrıyı yeniden başlatır (D7) |
89	| Olaylar | `started`, `attempt`, `field_delta`, `fallback`, `draft_discarded`, sonda tam bir `result` ya da `error`; 15 sn'de bir `: ping`. Hatalarda alan yolu, kod ve parametreler gider; ayrıştırıcının serbest metinli açıklaması (`detail`) gitmez, `llm_calls`'ta kalır. Kapanış ya da yazma hatası akışı `UNAVAILABLE` ile bitirir | Yalnızca metin parçaları | Arayüz taslağın atıldığını, retry'ı ve onarımı bilir; ham çıktı hiç gitmez |
90	| Yeniden deneme | Arayüzün "Tekrar dene"si önce kampanyayı okur. Sürüm çakışmasında ya da kopan akışın sonucu kaydedilmiş çıkarsa yeni üretim başlatmaz; yoksa okunan sürümle üretir | Aynı sürümle yeniden POST | Eski sürüm 409 döngüsüne girer; kaydedilmiş bir sonuç için ücretli çağrı boşuna tekrarlanır |
91	| Alan ayrıştırıcı | `jsonx.FieldStream`: üst düzey metin alanlarının çözülmüş parçaları; bölünmüş kaçışlar, `\uXXXX` ve vekil çiftleri tamamlanana kadar tutulur; eşi olmayan vekil U+FFFD (`encoding/json` gibi); bozuk girdi, akışı "bozuk" yapar | Taslakta ham JSON göstermek | Her bölünme noktasında `json.Unmarshal` ile aynı sonuç (test) |
92	| Zamanlayıcılar | İlk bayt 20 sn; ilk metin parçasından sonra iki bayt arası 15 sn; çağrı başına toplam 90 sn ve adımın kalanı. Bayt, istek bağlamıyla taşınan bir SDK ara katmanında sayılır (SDK `ping`'i olay olarak vermez) | Boşta kalmayı ilk bayttan saymak | Gerçek modelin düşünürken ping gönderip göndermediği key olmadan doğrulanamadı; sessiz düşünmeyi kesmemek için boşta kalma ilk metinle başlar. Mantık `testing/synctest` ile sahte saatte sınanır |
93	| Yazma | Yalnızca istek goroutine'i yanıta yazar; üretim kendi goroutine'inde, olaylar tamponlu kanaldan gelir; her yazmaya 10 sn süre sınırı | Üretim goroutine'inin yazması | Takılan tarayıcı akışı kilitlemez ve modelin susması gibi görünmez |
94	| Kira | Kitle üretimindeki kira ve CAS; kitle yoksa akış başlamadan 409 | — | D13, R33d |
95	
96	- **Bedel:** Gerçek API'de yedek modelin metni nasıl sürdürdüğü ve sessiz düşünmede ping gelip gelmediği doğrulanamadı; mock iki durumu da taklit eder. Taslak kullanıcıya gösterildikten sonra atılabilir; arayüz bunu açıkça söyler.
97	- **İlgili:** R7, R26, R39; D6, D7, D13, D20, D21, D22.
98	- **Durum:** Kabul (2026-11-30; Faz 4 M3 planı).
99	
100	## D24 — Gönderim hattı, dashboard'daki iki hız ve iki kontrol
101	## D27 — Tarayıcıda uçtan uca test (R57)
102	
103	- **Bağlam:** R57 bonusu: örnek brief'ten `completed`'a, tarayıcıda tek senaryo. Kullanıcı: tek senaryo, CI'da rastgele kırmızıya düşmesin, ekran görüntüleri sahte modelle alındığı README'de yazsın.
104	- **Karar ve alternatifler:**
105	
106	| Konu | Karar | Alternatif | Neden |
107	|---|---|---|---|
108	| Araç | Playwright 1.65.1, Chromium; resmi `mcr.microsoft.com/playwright:v1.65.1-noble` imajı index digest'iyle sabit (amd64 + arm64). `web/e2e/` kendi `package.json` ve kilidini taşır; `make web-lock` ikisini de üretir | Cypress; Vitest'in tarayıcı modu | Playwright imajı tarayıcılarıyla gelir, host'ta kurulum gerekmez; Cypress'in imajı daha büyük, tarayıcı modu tam bir sayfa akışı için değil |
109	| Uygulamaya erişim | Test konteyneri web konteynerinin ağ ad alanını paylaşır ve `http://127.0.0.1:8080`'i açar; istek kapısı değişmez | Host'taki yayınlanan port; compose'a test servisi | Mac'te konteynerden host portuna erişim platforma bağlı; compose'a test servisi koymak yığını büyütür |
110	| Senaryo | Yeni kampanya, kitle (192/215), akan içerik (en az 5 farklı taslak), onay, gönder; gönderim sürerken api yeniden başlatılır, dashboard kendiliğinden yeniden bağlanır ve toplam satırı tutar (R20c, R20d); sonda `Tamamlandı` ve 407 gönderildi; ardından send-check | Bağlantıyı tarayıcının çevrimdışı moduyla kesmek | Çevrimdışı mod açık bir SSE akışını kesmedi (ilk koşuda ölçüldü); R20d'nin örneği zaten "backend yeniden başlatma". Test yeniden başlatmayı ortak sonuç dizinine bir işaret dosyası bırakarak ister; `scripts/e2e.sh` api'yi bir kez durdurur, o anki kampanya durumunu yazar ve api sağlıklı olunca yanıtlar. Test, durumun `sending` olduğunu doğrular (yeniden başlatma gönderimin ortasına denk geldi). Akan taslakları sayfanın içindeki bir MutationObserver sayar; sayım testin hızına bağlı değildir |
111	| Zamanlama | Bütün beklemeler geniş sınırlı (test 240 sn, beklenti 30 sn, yeniden bağlanma 15 sn, bitiş 180 sn); ölçülen süreler çıktıya yazılır; tekrar deneme yok | Sıkı sınırlar (R20d'nin 5 sn'si) | CI makinesi yerelden yaklaşık 3 kat yavaş; testin rastgele kırmızı olmaması istendi. 5 sn sınırını Vitest'teki sahte saatli test sınar |
112	| Kullanıcı | Konteyner host kullanıcısıyla koşar (`--user uid:gid`); imajın kendi kullanıcısı `pwuser` | root | Sonuçlar ve ekran görüntüleri host kullanıcısına ait olur |
113	| Ekran görüntüleri | `make screenshots` aynı akışı koşar ve `docs/img/`'e 1280 ve 390 px görüntü yazar. Yığın sahte modelle çalışmıyorsa (`/api/meta`'da sağlayıcı `mock` değilse) betik baştan durur | Elle alınan görüntüler | Arayüz değiştikçe aynı komutla yenilenir. Görüntüler ve kesin sayılar sahte modelindir; README bunu söyler. Key'le gerçek model ücretli çağrı yapardı |
114	| Tip kontrolü | Test kodu imaj derlenirken `tsc --noEmit` ile denetlenir; ESLint web'in lint'inde | Denetimsiz | Playwright yalnızca tipleri siler |
115	| CI | Ayrı `e2e` işi (`make up`, `make e2e`); başarısızlıkta trace artifact olarak 7 gün saklanır. `make verify`'ın 5. adımı | Yalnızca yerelde | Akış her push'ta tarayıcıda sınanır |
116	
117	- **Kanıt:** Yerelde art arda koşular geçti (her biri 15–25 sn; içerik akışında 14 farklı taslak; yeniden başlatma her seferinde gönderim sürerken oldu; send-check temiz, tepe 91/91). CI'daki göreli sonuç dizini mutlak yola çevrilir; yoksa Docker onu bir named volume sayıyordu (M5 incelemesi).
118	- **Açık kalanlar (M5 incelemesi, kullanıcı seçmedi):** test konteynerinin `--ipc=host` yerine `--shm-size` ve yetki düşürmeyle koşması; başarılı koşuda geçici dizinin silinmesi ve Ctrl-C'de arka plandaki konteynerin durdurulması.
119	- **Bedel:** Playwright imajı yaklaşık 2 GB; CI'da işe birkaç dakika ekler. Senaryo bilinçli olarak tektir; hata yolları birim ve bileşen testlerinde kalır.
120	- **İlgili:** R7b, R20c, R20d, R44, R57; D21, D24.
121	- **Durum:** Kabul (2026-12-01; Faz 5 planının 7. kararı).
122	
123	## D28 — Zamanlanmış gönderim (bonus)
124	
125	- **Bağlam:** Kullanıcının seçtiği tek bonus: pazarlamacı onaylı bir kampanyayı hemen göndermek yerine ileri bir tarih ve saate planlar, saat gelene kadar iptal edebilir. Beklentiler: kitle gönderim başladığı anda belirlenir (örnek brief'teki "son 30 gün" arada alışveriş yapana hatırlatma göndermemeli); plan veritabanında durur ve sistem kapalıyken saat geçerse açılınca başlar, gecikme ekranda görünür; iki worker'la yalnızca bir kez başlar, iptal ile başlama aynı ana denk gelirse yalnızca biri olur; hız sınırı, çift gönderim yasağı ve gönderim anındaki izin kontrolü aynen geçerlidir; planlanmış kampanya düzenlenemez; geçmiş saat seçilemez; saatler İstanbul saatiyle gösterilir.
126	- **Karar ve alternatifler:**
127	
128	| Konu | Karar | Alternatif | Neden |
129	|---|---|---|---|
130	| Model | Yeni durum `scheduled` ve `campaigns`'te `send_at`, `schedule_estimate`, `schedule_failure` (00008). Geçişler durum tablosunda: `approved → scheduled` (planla), `scheduled → approved` (iptal ya da başlarken kitle boş), `scheduled → sending` (worker) | Ayrı bir `schedules` tablosu; harici zamanlayıcı (cron, kuyruk) | Plan kampanyanın bir hâlidir: durum makinesi ve CAS onu da korur (D8); ayrı tablo ya da zamanlayıcı ikinci bir doğruluk kaynağı olurdu |
131	| Kitle | Planlarken o anki ulaşılabilir kitle yalnızca tahmin olarak saklanır ve gösterilir; başlarken Gönder'in aynısı yapılır: o anın kitlesi dondurulur (`as_of` = başlama anı) | Planlarken dondurmak | "Son 30 günde satın alma yok" kuralı başlama anında ölçülmeli; arada satın alan ya da izni kalkan kişiye gitmez (Y5, R6c) |
132	| Başlatma | Worker her saniye, zamanı gelmiş planları tek tek ve her birini tek transaction'da başlatır: satır `SELECT … WHERE status = 'scheduled' AND send_at <= app_now() FOR UPDATE` ile kilitlenir, kitle `as_of` = başlama anıyla dondurulur, ardından durum CAS'ı (`sending` ya da kitle boşsa `approved`) aynı transaction'da yazılır. Bir planın hatası diğerlerini bekletmez; hata kampanya kimliğiyle loglanır | api'de zamanlayıcı | api'ler yatayda çoğalabilir, istek dışında iş yapmaz; worker zaten finalizer'ı aynı döngüde koşar. Satır kilidi ve durum koşulu sayesinde iki worker ve iptal arasında yalnızca biri geçer |
133	| Gecikme | `send_at` başladıktan sonra da durur; gecikme `send_started_at − send_at`'tir ve dashboard gösterir | Ayrı "gecikti" alanı | İki zaman damgası yeter; sistem kapalıyken geçen plan açılınca başlar |
134	| Boş kitle | Başlama anında ulaşılabilir kimse yoksa gönderim başlamaz; kampanya `approved`'a döner ve `schedule_failure = audience_empty` | Boş gönderim | R4e: kimsesiz gönderim olmaz; aynı plan her saniye yeniden denenmez |
135	| Düzenleme | `scheduled`'da düzenleme, üretim, onay ve gönder 409 `CAMPAIGN_SCHEDULED`; önce plan iptal edilir | Planı otomatik iptal eden düzenleme | Plan, onaylanan içeriğe ve kitle kuralına dayanır; sessizce değişmemeli |
136	| Zaman | `send_at` RFC 3339, saat farkıyla; en az 1 dk, en fazla 30 gün ileride (DB saatine göre: `SEND_AT_IN_PAST`, `SEND_AT_TOO_FAR`). Arayüz İstanbul saatini gösterir ve alır (UTC+3; 2016'dan beri yaz saati yok) | Tarayıcının saat dilimi | Pazarlamacı nerede olursa olsun gönderim İstanbul saatine göre planlanır |
137	| Sürüm | Planlama ve iptal sürümü artırmaz; durumu CAS'la değiştirir. İptal, görülen planın anını da taşır (`DELETE` gövdesinde `send_at`; CAS'ta `send_at = $`): başka sekmede sonradan yapılan plan eski sekmeden iptal edilemez (`VERSION_CONFLICT`). An bu yüzden saniyeye kırpılarak saklanır | Sürümü artırmak (onayı ve `approved_version`'ı da kaydırırdı) | Onay bir sürümü kilitler; plan içeriği değiştirmez. Eski sekmenin isteği durum koşulunda, `If-Match`'te ya da anda reddedilir |
138	| Üretim | Üretim kirası varken planlama 409 `GENERATION_IN_PROGRESS`; arayüz planlamayı kapatır | Planlayıp üretimi beklemek | Üretimin sonucu onayı kaldırır; plan ona dayanamaz (Gönder'deki kuralın aynısı) |
139	| İz | Başlayamayan planın `send_at` ve `schedule_failure`'ı, düzenleme ve hemen gönderimde silinir | Kalması | Dashboard'da sahte gecikme ve eski bir "başlayamadı" notu görünmez |
140	
141	- **Kanıt:** API testleri (`internal/api/schedule_test.go`): planlama, tahmin ve listedeki an; geçmiş ve uzak an; planlıyken düzenleme ve gönder reddi, iptalden sonra düzenleme; arada satın alanın başlarken kitleden çıkması; kapalıyken geçen planın gecikmeyle başlaması; sekiz eşzamanlı başlatmada tek başlama; iptal ile başlamanın yarışında tek kazanan (6 tur); kimse kalmayınca başlamama ve dondurulmuş liste kalmaması; başlayamayan planın izinin silinmesi; eski sekmeden iptalin yeni planı silmemesi; üretim sürerken planlamanın reddi; bozuk bir planın diğerini bekletmemesi; aynı isteğin tekrarı ve planlıyken bütün değişikliklerin `CAMPAIGN_SCHEDULED` alması. Worker testi (`TestWorkersStartAScheduledCampaignOnce`): iki worker, tek başlama, send-check temiz. Arayüz testleri (`schedule.spec.ts`): İstanbul saati, geçmiş saatin reddi, tahmin, iptal, düzenleme kilidi, başlayamama nedeni, dashboard'daki gecikme, listedeki durum ve an; iptalin anı ve aynı anahtarla tekrarı, çakışmada planın yeniden okunması, zamanı gelen planın sayfada gönderime geçmesi, formun en erken anının güncel kalması, üretim sürerken planlamanın kapalı olması, onay zamanının İstanbul saatiyle gösterimi.
142	- **Bedel:** Plan saniyelik çözünürlükle başlar (worker döngüsü 1 sn). Plan sırasında kampanya düzenlenemez. Tahmin planlandığı anın sayısıdır; gerçek kitle başlarken değişebilir.
143	- **İlgili:** R4e, R6c, R14a, R15, R16, Y5; D8, D13, D24.
144	- **Durum:** Kabul (2026-12-01; kullanıcının seçtiği bonus).
145	
146	---
147	
148	## D29 — Arayüz düzeni ve görsel sistem
149	
150	- **Bağlam:** Faz 5'in sonunda arayüz işlevsel ama zayıftı: tek uzun sayfa, adım duygusu yok, bütün düğmeler aynı koyu gri, kitle ve gönderim sayıları madde listelerinde kayboluyor, gönderimden sonra gri düzenleyiciler dashboard'un üstünde kalıyor, dashboard on sütunlu bir tablo. Kullanıcı önce tıklanabilir bir taslak (mockup) gördü ve yönü onayladı.
151	- **Karar ve alternatifler:**
152	
153	| Konu | Karar | Alternatif | Neden |
154	|---|---|---|---|
155	| Kapsam | Akış ve görsel sistem birlikte: adım çubuğu, iki sütunlu kampanya sayfası, kitle hunisi, yazarken önizleme, yeni dashboard, liste süzgeci, örnek brief'ler | Yalnızca cila (renk, düğme hiyerarşisi, dashboard'u üste almak) | Sorun görünüşten çok akıştı: pazarlamacı nerede olduğunu ve ne gideceğini görmüyordu. Kullanıcının seçimi |
156	| Adımlar | Brief → Kitle → İçerik → Onay → Gönderim; her adımın durumu (bitti, sıradaki, açık, kilitli) yalnızca kampanyadan türetilir, panele bağlantıdır | Sihirbaz (adım adım ayrı ekranlar) | Sihirbaz geri dönüp düzeltmeyi zorlaştırır; tek sayfa her şeyi gösterir, çubuk yeri söyler |
157	| Başlık | Kampanyanın adı yok; sayfa brief'in ilk cümlesiyle, en çok 80 kod noktası, kelimede kesilerek başlar (`campaignTitle`) | Ad alanı eklemek | Veri modeli ve API değişmez; ad ileride eklenebilir |
158	| Özet sütunu | Sağda yapışkan: gidecek kişi sayıları, toplam mesaj ve sunucunun hazır olma (readiness) engelleri; 960 px altında gizlenir, yerine adım çubuğunun altında tek satırlık "Sıradaki adım" çıkar (kişi sayıları hunide) | Özeti üstte tekrar etmek | Ne gideceği her an görünür; eylemler kendi adımında kalır |
159	| Önizleme | Düzenleyicinin yanında yazarken güncellenen SMS balonu ve e-posta kartı; değişkenler adlarıyla çip olarak (Ad, Soyad, Şehir). Gerçek alıcıyla render sunucunun önizlemesinde kalır | Değişkenleri örnek bir adla doldurmak | Örnek ad, uydurma bir alıcı gösterir; sayaçlar zaten en uzun değeri ölçer. Hepsi metin olarak basılır (R30b) |
160	| Gönderimden sonra | Dashboard sayfanın başına geçer; brief, kitle ve içerik katlanmış bir "Kurulum" bölümüne girer | Sırayı korumak | Gönderim başladıktan sonra düzenlenemeyen şeyler ekranın çoğunu kaplıyordu |
161	| Dashboard | Toplam gönderilen ve ilerleme, durum çubuğu (gönderildi, atlandı, tekrar, başarısız), kanal başına kart ve sınır çizgisiyle saniyelik istek grafiği, sorunlar çip olarak; ayrıntılı tablo katlanmış olarak kalır | Yalnızca tablo | Hız sınırı case'in kesin kuralı; grafik onu sınırla yan yana gösterir. Tablo R20c'nin toplam tutarlılığı ve testler için durur |
162	| Görsel sistem | `web/src/styles/base.css`: renk belirteçleri (açık ve koyu tema, `prefers-color-scheme`), anlamlı renkler (iyi, uyarı, hata) vurgu renginden ayrı, kanal renkleri; düğmeler varsayılan ikincil, adımın ana eylemi `primary`. Bileşenlerde sabit renk yok | Bir bileşen kütüphanesi (Vuetify, PrimeVue) | Bağımlılık ve imaj büyümez; mevcut testlerin `data-test` kancaları değişmez |
163	| Liste | Durum süzgeci sunucuda (`GET /api/campaigns?status=`); arama yok | İstemcide süzmek; brief içinde arama | İstemcide süzmek yalnızca yüklenen sayfayı süzer. Arama SQL'de Türkçe büyük/küçük harf katlama gerektirir (`ILIKE` İ/ı'yı yanlış katlar); kapsam dışı bırakıldı |
164	
165	| Yazı tipi | Inter, `latin-ext` alt kümesiyle paket olarak (`@fontsource/inter`) ve yığının başında | Sistem yazı tipi | Sistem yazı tipinde ş, ğ, ı, İ yoksa bu harfler başka bir yazı tipinden çizilip kalın ve kayık görünüyordu (Linux'ta, README ekran görüntülerinde görüldü). Dosyalar derlemeye girer; çalışırken dışarıya istek yok |
166	| Sıradaki adım | Özet sütunu adımları bir yapılacaklar listesi olarak gösterir ve tek bir "Sıradaki adım" bağlantısı verir (Kitleyi çıkar, İçeriği üret, Onayla: önce N uyarıyı kabul edin, Gönderin ya da planlayın). Model çalışırken "bekleyin" der | Sunucunun engel metinlerini olduğu gibi göstermek | İlk kez gelen biri ne yapacağını tek yerden görür; engel metinleri onay paneli için yazılmıştı |
167	| Dil | Kullanıcıya teknik terim gösterilmez: "UCS-2, 2 parça" yerine "Türkçe harf içerdiği için operatörde 2 parça olarak gider"; `{{first_name}}` yazmak yerine "+ Ad" düğmesi; "Mock LLM" yerine "Deneme modeli"; modelin açıklaması "Modelin açıklaması:" diye ayrılır | Terimleri bırakmak | Pazarlamacı için yazıldı; teknik ayrıntı "Model kayıtları" panelinde kalır |
168	| Bekleme ve hata | Model beklenirken dönen simge ve süre; içerik akarken taslak, düzenleyiciyle aynı SMS balonu ve e-posta kartında yazılır (sonuç gelince yerleşim kaymaz); "yorumlanamadı" hatası brief'i açan bir düğme verir; içerik hatasında elle yazma yolu söylenir; onay engelleri hata kırmızısıyla değil yapılacaklar listesi olarak | Yalnızca hata kutusu | Kullanıcı ne olduğunu ve ne yapacağını görür |
169	| Plan | Planlanmış kampanyanın üst şeridi gönderim saatini ve "Planı iptal et" düğmesini taşır; adım çubuğu da saati gösterir | Saati yalnızca onay panelinde göstermek | Kilit, nedeni ve çıkış yolu aynı yerde |
170	| Liste | Satırlar sütunlara hizalı (başlık, durum, kanal, zaman); başlığın altında brief'in kalanı (aynı başlıklı kampanyalar ayırt edilir); zaman oluşturulma anı, kısa biçimde ("Bugün 14:08"), sıralamayla aynı; süzgeç değişince yalnızca son isteğin yanıtı yazılır | Güncelleme anı | Sıra oluşturulma anına göre; güncelleme anı listeyi karışık gösteriyordu |
171	
172	- **Revizyon (2026-12-01, ikinci geçiş):** Ana akış tarayıcıda baştan sona ve hata senaryolarıyla (`[mock:uninterpretable]`, `rate_limited`, `stream_error`, `slow_stream`, `wrong_discount`) dolaşıldı. Yukarıdaki son altı satır bu geçişin kararlarıdır. code-reviewer'ın D29 bulgularından kullanıcının seçtikleri de düzeltildi: süzgeç yarışı, işaret kutularında klavye odağı, hedefi olmayan adım bağlantıları, kanal kartında "Atlandı", sınırı aşan değerin grafikte kırpılmaması, ayrı test kancası, önizlemede sunucunun değişken deseni, "1." ile başlayan brief'in başlığı, liste rolleri ve okunmayan etiketler.
173	- **Kanıt:** `redesign.spec.ts` (başlık ve kod noktası vektörleri, adım çubuğu, özet ve sıradaki adım, huni, yazarken önizleme, liste süzgeci ve yarışı, liste satırı, plan şeridi, yorumlanamayan brief, örnek brief), `content-stream.spec.ts` (akan taslağın önizleme biçiminde gösterilmesi, SMS notunun sade Türkçesi, kişisel alan düğmesi), `send-flow.spec.ts` (kanal kartı, grafik noktaları, atlananlar, dashboard'un üstte ve kurulumun katlı olması), `font.spec.ts`, `TestListFiltersByStatus` (süzgeç ve imleç birlikte); tarayıcıda 1280 ve 375 px, açık ve koyu tema; `make e2e` yeni arayüzde geçti; README ekran görüntüleri yeniden alındı.
174	- **Bedel:** Hız grafiği yalnızca sayfa açıkken gelen anlık görüntülerden çizilir; yenileyince baştan başlar. Özet sütunu dar ekranda gösterilmez. Arama yok.
175	- **İlgili:** R4a, R8d, R10f, R20, R30b, R39; D7, D28.
176	- **Durum:** Kabul (2026-12-01; kullanıcı taslağı onayladı).
177	
178	---
179	
180	## D30 — Metin setleri: kullanıcının diline göre içerik ve A/B varyantları (bonus, R54, R53)
181	
182	- **Bağlam:** Case'in bonuslarından "Kullanıcının diline göre içerik". Seed'de kullanıcıların yaklaşık %10'unun dili İngilizce (`users.language`; örnek brief'in 291 kişilik kitlesinde 29 kişi). Bugüne kadar herkese tek bir Türkçe metin gidiyordu. Kullanıcı A/B varyantlarını da istedi; ikisi aynı altyapıyı ister: bir kampanyada birden fazla metin seti. Bu karar o altyapıyı ve dili kapsar; A/B ayrı bir taş olarak bunun üstüne gelir.
183	- **Karar ve alternatifler:**
184	
185	| Konu | Karar | Alternatif | Neden |
186	|---|---|---|---|
187	| Seçenek | `campaigns.content_languages` (`{tr}` ya da `{tr,en}`; Türkçe her zaman var). Oluştururken ya da PATCH ile; değişiklik düzenlemedir, onayı kaldırır (D8) | Dil başına ayrı kampanya | Tek kampanya, tek onay, tek dashboard; kitle aynı kalır |
188	| Veri | `content_versions.variants jsonb`: Türkçe dışındaki setler (`{"en": {sms_text, email_subject, email_body}}`); Türkçe set eski sütunlarda. `messages.variant`: mesajın aldığı set. Migration 00009 | Ayrı `content_texts` tablosu | Sürüm satırı bütün setleri birlikte dondurur: onaylanan sürüm onaylanan bütün metinlerdir; eski kampanyalar ve tek setli akış hiç değişmez |
189	| Kime hangi set | Genişletmede SQL'de: dili `en` olan alıcı, kampanya İngilizce yazılıyor ve onaylı sürümde `en` seti varsa `en`, yoksa `tr` (`dispatch.Enqueue`); önizleme aynı kuralı Go'da uygular (`campaign.variantFor`). Seçim `messages.variant`'a yazılır, `Prepare` o seti render eder | Gönderim anında seçmek | Seçim mesajla birlikte sabitlenir: yeniden deneme aynı metni gönderir, `rendered` ilk denemede donar, D3'ün `payload_mismatch` güvencesi değişmez |
190	| Dil | Geri dönüş metinleri dile göre ("Valued customer", "your city"); e-postanın sistem satırları (kampanya bağlantısı, abonelikten çıkma) alıcının dilinde, bağlantılar aynı. En kötü durum ölçümü setin diliyle (`content.Env.Lang`) | Türkçe geri dönüş ve sistem satırı | İngilizce bir e-postanın Türkçe "Değerli Müşterimiz" ya da Türkçe abonelik satırıyla gitmesi yarım iş olurdu |
191	| LLM | Prompt `content.v2` (v1 değişmedi): zarfta `sets`; şema istek başına üretilir ve düzdür: Türkçe alanlar eski adlarıyla, diğerleri önekli (`en__sms_text`), böylece akış (D23) değişmeden her alanı izler. Bütün setler tek çağrıda yazılır; her set kendi diliyle ayrı doğrulanır, eksik ya da fazla set şema hatasıdır ve onarıma gider (R25) | Dil başına ayrı çağrı | Tek çağrıda setler aynı teklifi taşır; maliyet ve süre tek üretim kadar. Bedel: bir setin hatası bütün cevabı onarıma gönderir |
192	| Doğrulama ve onay | Her set aynı kurallardan geçer; hata yolu seti adlandırır (`/en/email_body`). Kampanyanın yazıldığı bir dilin seti yoksa onay engeli `CONTENT_SETS_INCOMPLETE`. Onay özeti bütün setlerin özetini içerir; yalnızca Türkçe yazılan kampanyanın özeti eskisiyle aynıdır (`content.DigestSet`) | Eksik seti Türkçeyle doldurmak | Sessiz yedek, İngilizce okuyucuya beklenmedik Türkçe metin demektir; kararı pazarlamacı verir |
193	| Uyarılar (R12) | Her set brief'le ayrı karşılaştırılır; İngilizce setin uyarı kimliği seti taşır (`PERCENT_NOT_IN_BRIEF:en/sms_text:…`) ve ayrıca kabul edilir. `30%` brief'teki `%30`'la aynı sayılır | Yalnızca Türkçeyi denetlemek | Uydurma oran İngilizce metinde de yakalanır |
194	| Arayüz | Brief kartında ve yeni kampanya formunda "İngilizce konuşanlara İngilizce metin gönder". İçerik adımında set sekmeleri (Türkçe, İngilizce); akış sırasında sekme yazılan seti izler; kayıt bütün setleri tek PUT'la gönderir; eksik set sekmede "eksik" ve özet sütununda yapılacak olarak görünür; önizleme alıcının hangi seti aldığını söyler | Ayrı sayfa | Aynı düzenleyici, sayaçlar ve önizleme her sette çalışır |
195	
196	- **A/B varyantları (R53, ikinci taş):**
197	
198	| Konu | Karar | Alternatif | Neden |
199	|---|---|---|---|
200	| Kapsam | `campaigns.ab_test` (migration 00010) her dilde ikinci bir set ister: `tr_b`, `en_b`; en fazla dört set (kullanıcı kararı: her dilde A/B) | A/B yalnızca Türkçede | İngilizce alıcılar da test edilir; kollar küçük kalır, sayılar dashboard'da görünür |
201	| Bölme | Kişi başına `md5("<kampanya id>:<kullanıcı id>")`'nin ilk baytı tek ise B (`dispatch.Enqueue` SQL'de, `campaign.abBucket` önizlemede, aynı hesap). Seçim `messages.variant`'a yazılır | Kanal başına tam yarı yarıya bölme (`row_number`) | Kişi iki kanalda da aynı kolu alır ve yeniden genişletme aynı sonucu verir; test kirlenmez. Bedel: bölme rastgeledir, küçük kitlede kollar %50'den birkaç puan sapabilir (R53'ün "%2 içinde" ölçütü yalnızca büyük kitlede tutar); dashboard payı gösterir |
202	| İçerik | Model B'yi aynı teklifle, başka bir açıdan yazar (prompt `content.v2`'nin kuralı); B de aynı doğrulayıcılardan ve doğruluk uyarılarından geçer | B'yi pazarlamacının yazması | İki metin de üretilir, ikisi de düzenlenebilir |
203	| Ölçüm | Canlı durumda set başına sayaçlar (`variants`); dashboard'da "Metin setleri" kartı, her kolun kendi dilindeki payıyla. Kazanan seçilmez | Açılma ve tıklamaya göre kazanan | Sahte sağlayıcı açılma ya da tıklama üretmiyor; uydurma bir kazanan yanıltıcı olurdu. Kartta ve README'de açıkça yazılı |
204	
205	- **Bedel:**
206	  - Tarih ve son gün kontrolleri Türkçe ifadelere dayanır (D22); İngilizce sette çalışmaz. Oran, tutar, bağlantı, kupon ve modelin yazdığı abonelik satırı ("unsubscribe", "opt out") kontrolleri çalışır.
207	  - Alıcının dili genişletme anında okunur; gönder ile genişletme arasındaki saniyelerde dil değişirse yeni dil geçerlidir.
208	  - Seed'deki adlar Türkçe; İngilizce alıcılar da Türkçe adlarla gelir.
209	- **Kanıt:**
210	  - `content/sets_test.go`: set anahtarları; İngilizce geri dönüş ve sistem satırları; set doğrulaması ve hata yolu; eksik ya da fazla set; tek setli özetin eskisiyle aynı olması; set başına uyarılar.
211	  - `api/languages_test.go`: seçenek; İngilizce setin denetimi ve onay engeli; alıcının diliyle önizleme; modelin iki seti yazıp akıtması.
212	  - `worker/languages_test.go`: tam yığında gönderim; her mesajın setinin alıcının diline uyması; İngilizce e-postaların İngilizce sistem satırı; send-check temiz. A/B: her mesajın setinin bağımsız hesaplanan kola uyması, kimsenin iki set almaması, iki kolun da mesaj alması, canlı sayaçların DB'yle eşitliği, B metninin yalnızca B koluna gitmesi.
213	  - `TestGoldenContentRequest` (v2), `TestPublishedPromptsDoNotChange`.
214	  - Arayüz: `languages.spec.ts`.
215	- **İnceleme düzeltmeleri (2026-12-01, kullanıcının seçtikleri):**
216	  - Dil seçeneği, kaydedilmemiş düzenleme varken ve model çalışırken kapalı.
217	  - Elle yazma düzenleyicisi setler değişince yeniden kurulur.
218	  - Alan hatası setin adını söyler ("İngilizce: …").
219	  - Model her dilin en uzun geri dönüş metnini bilir.
220	  - Önizleme her setin en kötü durumunu verir (`worst_cases`).
221	  - Veritabanı yalnızca `{tr}` ve `{tr,en}` dil listelerini ve üç metni tam setleri kabul eder.
222	  - Seti eksik bir mesaj başka dilde gitmez, açıkça başarısız olur (`render_limit`).
223	  - Gönderim testi İngilizce mesajların metnini de doğrular.
224	  - İki setli istek için ayrı test.
225	- **A/B inceleme düzeltmeleri (2026-12-01, kullanıcının seçtikleri):**
226	  - Kullanıcı kararı: md5 bölmesi kalır, R53'ün "≤ %2" ölçütü D30'a göre revize edildi (requirements.md).
227	  - Önizlemenin kolu SQL'deki hesapla karşılaştırılarak sınanır (`TestPreviewTellsTheABArm`).
228	  - Hash girdisi açıkça `$1::uuid::text`.
229	  - Dashboard'daki pay dil içindedir; A/B notu yalnızca B kolu varken görünür.
230	  - Önizleme setleri sekmelerdeki adlarıyla gösterir ("Türkçe A").
231	  - Testler sıkılaştırıldı: dört kol, set toplamı = genel toplam, tek setli kampanyada `variants` yok, A/B'nin düzenleme sayılması, kullanılmayan B setinin reddi, arayüzde seçeneğin kapalı durumları ve gönder notu.
232	- **İlgili:** R53, R54, R10, R12, R13, R25; D3, D5, D8, D22, D23.
233	- **Durum:** Kabul (2026-12-01; kullanıcının seçtiği bonus).
234	
235	---
236	
237	## Review soruları (requirements.md Ek B)
238	
239	1. **Neden Claude'a salt-okunur bir replikada SQL yazdırmadık?** (D5)
240	   - Salt-okunur SQL bile her sütunu okuyabilir; kişisel veriye erişim açılır.
241	   - İzin filtresi sorgudan çıkarılabilir; pahalı sorgular servis dışı bırakmaya yol açabilir.
242	   - Üretilen SQL'in anlamı doğrulanamaz ve kullanıcıya insan-okunur gösterilemez.
243	   - DSL ise beyaz liste, kanonikleştirme, açıklanabilirlik ve zorunlu izin filtresi sağlar.
244	2. **Gönderim "exactly-once" mı?** (D3) Ağ üzerinden kesin "bir kez" garanti edilemez.
245	   - Teslim at-least-once'tır; idempotent alıcıyla birlikte etkin olarak bir kez olur.
246	   - Belirsiz sonuçlar anahtar tekrarıyla çözülür; tekrarlar DB kısıtları ve korunan yazımlarla emilir.
247	3. **Hız sınırlayıcı worker'lar arasında nasıl paylaşılıyor; retry'lar dahil mi?** (D2) Kanal başına tek bir Postgres satırı tüm worker'ların slotlarını dağıtır. Retry'lar da slot alır. Slot zamanları DB saatinden gelir; worker'lar göreli bekler.
248	4. **1 milyon alıcıda ne olur?** (D1, D2, architecture.md §9)
249	   - Kitle partilerle oluşturulur.
250	   - 100/sn'de kanal başına yaklaşık 2,8 saat sürer.
251	   - Sayılar indeksli toplu sorgudan, büyüdükçe sayaç tablolarından gelir.
252	   - Hızlanmak için limitleyici anahtarı (sağlayıcı hesabı, kanal) olur ve rota sayısı artırılır.
253	5. **Key olmadan prompt'ların çalıştığını nereden biliyorsunuz?** (D6) Prompt kalitesini bilmiyoruz; bunu açıkça sınırlama olarak yazıyoruz.
254	   - Bildiklerimiz:
255	     - istek biçiminin geçerli olduğu (mock gerçek API'nin 400'lerini döndürür);
256	     - yanıtın doğru ayrıştırıldığı (wire uyumlu mock, SDK'nın kendi ayrıştırıcısı);
257	     - geçersiz çıktının yakalandığı (doğrulama katmanı).
258	   - Kalite için: key ile tek komutluk smoke test (R28f) ve golden brief değerlendirme seti (R59, bonus).
259	6. **İYS / "RET" ret metni 160 karakter sınırına nasıl sığar?** (D15, Y25)
260	   - Yapılandırılabilir SMS altbilgisi 160 sayımına dahildir.
261	   - Prompt'a verilen karakter bütçesi altbilgi kadar düşer.
262	   - Yasal süreç kapsam dışı.
263	7. **Claude ile insan ayrıştığında ne olur?** (D8, D13, R13g)
264	   - Son karar insanındır. İnsanın her düzenlemesi yeni bir sürüm olur ve aynı doğrulayıcılardan geçer.
265	   - Yumuşak uyarılar gerekçeyle kabul edilebilir.
266	   - Sert kurallar (160/80, izin, şema) hiçbir koşulda geçilemez.
267	8. **Gerçek sağlayıcı idempotency desteklemiyorsa tekillik nasıl korunur?** (D3, D4)
268	   - Retry'dan önce istemci referansıyla durum sorgulanır.
269	   - Bu da yoksa belirsiz sonuçlarda retry yapılmaz (at-most-once): mesaj `failed(outcome_unknown)` olur ve mutabakata bırakılır.
270	   - Bu, bir mesajı kaybetme riskini iki kez göndermeye tercih etmektir; izin ve itibar açısından doğru taraf budur.
271	
272	---
273	
274	## Bağımsız tasarım incelemesi (2026-11-29)
275	
276	- **Nasıl yapıldı:** Bu sohbeti görmeyen bir ajan yalnızca `docs/requirements.md`, `DECISIONS.md` ve `docs/architecture.md`'yi okudu. Görevi, tasarımın karşılamadığı gereksinimleri ve en zayıf noktasını bulmaktı.
277	- **İzolasyon kontrolü:** Ajanın kayıtlarında yalnızca bu üç dosyaya `Read` var; başka dosya, kabuk komutu ya da web erişimi yok.
278	- **Sonuç:** 15 bulgunun hepsi geçerli bulundu ve düzeltildi. En ciddisi (B1), bir önceki revizyonda (K4) eklenen bir hataydı. Ajanın "uygulamaya bırakılabilir" dediği noktalar (R1, R3c, R19, R22, R23, R46–R51, bonuslar) kod fazına kaldı.
279	
280	| ID | Bulgu | Ciddiyet | Düzeltme | Nerede |
281	|---|---|---|---|---|
282	| B1 | Bağlantı reddi ve DNS hatası deneme sayılmıyordu, her retry ise kiralama sayacını artırıyordu. Sağlayıcı 30 sn kapalıyken backoff 2 sn'de kalıyor, mesajlar yaklaşık 20 sn'de `failed` oluyordu (R35d, R17f). Temiz bırakmalar da sayaca ekleniyordu (S38). | Yüksek (en zayıf nokta) | `attempts` her sınıflandırılmış sonuçta artar. Kiralama sayacının yerini `crash_count` aldı: yalnızca kirası dolan mesaj yeniden kiralanınca artar, sınır 5. | D1, D4, D8; mimari §4–§6, §10 (S26, S38, K4, K7); R17f |
283	| B2 | Zaman kararları SQL'deydi; Go'daki sahte saat Postgres'in saatini ilerletemezdi. Kira, backoff ve kesinti testleri gerçek zamanda koşar, R43e–f risk altında kalırdı. | Orta-yüksek | Tek zaman kaynağı `app_now()` (`now()` + test ofseti); testler zamanı ileri sarar | D9; D1–D4; mimari §4, §10 (S34) |
284	| B3 | Yorumlanamayan brief için çıktı yoktu. Boş olmama kuralı ve onarım döngüsü modeli koşul uydurmaya itiyordu; mock "yorumlayamadım" diyemiyordu (R2d, R29e). | Orta-yüksek | `segment.v1`'e `status` ve `reason`; `uninterpretable` nihai sonuçtur, onarılmaz | D5, D6; mimari §3 |
285	| B4 | Slotlar ayırtıldıktan sonra mesaj başına DB işi yapılıyordu; havuz boyutu tanımsızdı. "En fazla 96" sınırı sıfır gecikme dalgalanması varsayıyordu (R15a, R15c). | Orta | İzin ve render slottan önce ve toplu; slot ile HTTP arasında DB işi yok. Hız 90/sn; sınırın formülü ve varsayımı açık. Havuz boyutu ve slot kaçırma metriği | D2, D15; mimari §2, §3, §6, §10 (S25) |
286	| B5 | Onay; kanal setini, brief'i ve güncel kitleye karşı render'ı kilitlemiyordu. S5'te ABA vardı: B düzenleyip yeniden onaylarsa A'nın eski "Gönder"i geçiyordu. S6 isteğe bağlı sürüm CAS'ına dayanıyordu (R4c, R4f, Y6). | Orta | Her değişiklik `campaigns.version`'ı artırır; onay ve gönder bu sürümle CAS yapar; kanal seti onaya yazılır | D8, D13; mimari §3, §4, §10 (S5, S6) |
287	| B6 | Süresi dolan rezervasyonun geç kabulü mock'ta korunmuyordu. Takılan ilk istek, retry anahtarı yeniden ayırttıktan sonra kabul yazabilir ve iki kabul oluşurdu (S30, R16c). | Orta | Kabul yazımı rezervasyon token'ıyla korunur; geç kabul atılır ve 409 döner | D3; mimari §2, §4, §10 (S30, K2) |
288	| B7 | Abonelikten çıkma token'ı rastgeleydi. Yeniden oluşturulan satır farklı bayt üretiyor, mock 422 dönüyor ve bu bizim hatamız alıcının reddiyle (`failed(rejected)`) karışıyordu (S39). | Düşük-orta | Token = HMAC(gizli anahtar, mesaj kimliği); aynı anahtara farklı içerik `failed(payload_mismatch)` olur ve metrikle izlenir | D3, D4, D12, D15; mimari §4, §10 (S21, S39) |
289	| B8 | Y4'teki render geri dönüş adımı (önce değişkenin geri dönüş metni) §6'da yoktu. Kitlenin en uzun değerleriyle render kontrolü onay koşullarında yazmıyordu. | Orta | Geri dönüş sırası §6'da; render kontrolü onay koşulunda | D8; mimari §3, §6 |
290	| B9 | Gönderimde kitle oluşturma 0 satır üretirse istek reddedilmiyor, kampanya mesajsız `completed` oluyordu (R4e). | Düşük | Transaction geri alınır ve 409 döner | D13; mimari §3 |
291	| B10 | Segment değerlerini düzenleme akışı (uç, `If-Match`) yoktu; brief sürümlenmiyor ve onaya bağlı değildi (R5b, R5c). | Düşük | `PUT /api/campaigns/{id}/segment` (`If-Match`); brief değişikliği kampanya sürümünü artırır | D8, D13; mimari §3 |
292	| B11 | `Idempotency-Key` D10'da tüm veri değiştiren isteklerde, D13'te yalnızca üç istekte zorunluydu. Belirsiz sonucun son durumu D4, S28 ve K2'de üç farklı biçimde yazılmıştı. | Düşük | Tek tanım (D10 ve D13); tek belirsiz sonuç kuralı (D4) | D4, D10, D12, D13; mimari §10 (S28, K2) |
293	| B12 | §5 mesaj diyagramında temiz bırakma (SIGTERM, S37) ve zehirli mesaj geçişleri yoktu (R34a). | Düşük | Geçişler diyagrama ve D8'e eklendi | D8; mimari §5 |
294	| B13 | S13, S14, S16, S18, S23 ve S31'de çift gönderimi yalnızca sağlayıcının idempotency'si önlüyordu. Bu sağlayıcı bizim yazdığımız ve sistemle aynı Postgres'i paylaşan mock; satırlar bunu söylemiyordu (K8). | Düşük | Satırlara "yalnızca idempotent sağlayıcıyla" notu; aynı durumdaki S39 da işaretlendi | D3; mimari §10 |
295	| B14 | Adım başına toplam LLM çağrısı için üst sınır yoktu; en kötü durumda 9 çağrı yapılabiliyordu (R26b). | Düşük | Adım başına en fazla 5 çağrı; retry ve onarım aynı bütçeden | D6, D15; mimari §3, §6 |
296	| B15 | CTA bağlantısı için alan yoktu; R12b'deki URL uyarısına ve SMS bütçesine etkisi tanımsızdı (Y16). | Düşük | `campaigns.cta_url`: isteğe bağlı, yalnızca `https`, yalnızca e-postada; R12b uyarısı üretmez | D15; mimari §4 |
297	
298	**Düzeltme sırasında netleşenler:**
299	
300	- **Çökme sayacı:** İlk düşünülen "gönderim başladı" işareti yerine kira dolumu sayılır. İşaret ya slot ile HTTP arasına DB işi sokuyor ya da render sırasında çöken mesajı kaçırıyordu (gerekçe D1).
301	- **Zaman kaynağı:** `app_now()`, `clock_timestamp()` yerine `now()` üzerine kurulur. `VOLATILE` bir fonksiyon indeks koşulunda kullanılamaz (D9).
302	- **Hız payı:** 90/sn'de "en fazla 91" yalnızca gecikme dalgalanması yokken geçerlidir; 100 ms dalgalanmada sınır tam 100'dür (D2).
303	
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && cat -n stores/campaign.ts stores/meta.ts stores/dashboard.ts",
 "description": "Read stores"
}
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && cat -n api/client.ts api/sse.ts api/live.ts router/index.ts main.ts",
 "description": "Read API layer and router"
}
```

#### Araç sonucu

```
     1	import { defineStore } from 'pinia'
     2	import { computed, ref } from 'vue'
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
    23	  /** The other sets' drafts (D30), by set key. */
    24	  drafts: Record<string, ContentTexts>
    25	  /** The set whose text arrived last: the tab follows it. */
    26	  active: string
    27	  /** Discarded drafts: the call, why, and the field errors (no raw text). */
    28	  discarded: { n: number; reason: string; errors: FieldError[] }[]
    29	  error: ApiError | null
    30	}
    31	
    32	export const emptyTexts = (): ContentTexts => ({ sms_text: '', email_subject: '', email_body: '' })
    33	
    34	export interface CampaignChanges {
    35	  brief?: string
    36	  channels?: ChannelName[]
    37	  cta_url?: string
    38	  content_languages?: string[]
    39	  ab_test?: boolean
    40	}
    41	
    42	/** The body of PUT /content: the Turkish texts and the other sets (D30). */
    43	export type ContentInput = ContentTexts & { variants?: Record<string, ContentTexts> }
    44	
    45	// The open campaign. Every edit sends the version the user saw; a stale
    46	// version comes back as VERSION_CONFLICT instead of overwriting (S7).
    47	export const useCampaignStore = defineStore('campaign', () => {
    48	  const detail = ref<CampaignDetail | null>(null)
    49	  const loading = ref(false)
    50	  const error = ref<ApiError | null>(null)
    51	
    52	  // Work runs for one campaign; its answer may come back after the person
    53	  // has opened another. Such an answer is dropped: it would show one
    54	  // campaign's state on the other's page, and the next action would go with
    55	  // the wrong id and version.
    56	  function settle(id: string, d: CampaignDetail): boolean {
    57	    if (detail.value?.id !== id) return false
    58	    detail.value = d
    59	    return true
    60	  }
    61	
    62	  // Each load is numbered; only the latest one lands (a slow answer for the
    63	  // campaign opened before does not replace the one opened after).
    64	  let loads = 0
    65	  async function load(id: string): Promise<void> {
    66	    const n = ++loads
    67	    if (detail.value?.id !== id) {
    68	      // The page now shows another campaign: the run of the one left behind
    69	      // is not this page's.
    70	      content.value = idleRun()
    71	    }
    72	    loading.value = true
    73	    try {
    74	      const d = (await request<CampaignDetail>(`/api/campaigns/${id}`)).data
    75	      if (n !== loads) return
    76	      detail.value = d
    77	      error.value = null
    78	    } catch (e) {
    79	      if (n !== loads) return
    80	      detail.value = null
    81	      error.value = toApiError(e)
    82	    } finally {
    83	      if (n === loads) loading.value = false
    84	    }
    85	  }
    86	
    87	  async function patch(changes: CampaignChanges): Promise<void> {
    88	    const current = detail.value
    89	    if (!current) return
    90	    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}`, {
    91	      method: 'PATCH',
    92	      body: changes,
    93	      ifMatch: current.version,
    94	    })
    95	    settle(current.id, r.data)
    96	  }
    97	
    98	  // Re-reads the campaign without touching the loading and error state, to
    99	  // follow a generation running in another tab. A failure keeps the current
   100	  // view; the next refresh tries again.
   101	  async function refresh(): Promise<void> {
   102	    const current = detail.value
   103	    if (!current) return
   104	    try {
   105	      settle(current.id, (await request<CampaignDetail>(`/api/campaigns/${current.id}`)).data)
   106	    } catch {
   107	      // keep what is shown
   108	    }
   109	  }
   110	
   111	  // The LLM turns the brief into the audience rule (R2). The version the
   112	  // user saw goes along: an edit made meanwhile wins (D13).
   113	  // The campaign whose audience is being generated here; the page of
   114	  // another campaign is not busy with it.
   115	  const generatingFor = ref<string | null>(null)
   116	  const generating = computed(() => generatingFor.value !== null && generatingFor.value === detail.value?.id)
   117	  // R8d: the content editor holds unsaved changes; approval waits for them.
   118	  const contentDirty = ref(false)
   119	  async function generateSegment(): Promise<void> {
   120	    const current = detail.value
   121	    if (!current || generating.value) return
   122	    generatingFor.value = current.id
   123	    try {
   124	      const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/segment`, {
   125	        method: 'POST',
   126	        body: {},
   127	        ifMatch: current.version,
   128	      })
   129	      settle(current.id, r.data)
   130	    } finally {
   131	      if (generatingFor.value === current.id) generatingFor.value = null
   132	    }
   133	  }
   134	
   135	  // Values corrected by a person go through the same validator (Y7, R5c).
   136	  async function putSegment(input: SegmentInput): Promise<void> {
   137	    const current = detail.value
   138	    if (!current) return
   139	    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/segment`, {
   140	      method: 'PUT',
   141	      body: input,
   142	      ifMatch: current.version,
   143	    })
   144	    settle(current.id, r.data)
   145	  }
   146	
   147	  const idleRun = (): ContentRun => ({ status: 'idle', attempt: 0, draft: emptyTexts(), drafts: {}, active: 'tr', discarded: [], error: null })
   148	  const content = ref<ContentRun>(idleRun())
   149	
   150	  // Streams the content generation (R7): the draft fills as the model writes;
   151	  // a discarded draft is cleared; only the validated result replaces the
   152	  // campaign (R7c). Without a terminal event the stream broke (NETWORK).
   153	  async function generateContent(): Promise<void> {
   154	    const current = detail.value
   155	    const run = content.value
   156	    if (!current || run.status === 'waiting' || run.status === 'streaming') return
   157	    content.value = { status: 'waiting', attempt: 1, draft: emptyTexts(), drafts: {}, active: 'tr', discarded: [], error: null }
   158	    // This run; when the person opens another campaign the page gets a new
   159	    // one, and what still arrives here is dropped.
   160	    const mine = content.value
   161	    const isMine = () => content.value === mine
   162	    let ended = false
   163	    try {
   164	      await postSSE(`/api/campaigns/${current.id}/content`, { body: {}, ifMatch: current.version }, (e) => {
   165	        if (!isMine()) return
   166	        const data = JSON.parse(e.data) as Record<string, unknown>
   167	        const r = content.value
   168	        const n = Number(data.n ?? 0)
   169	        switch (e.event) {
   170	          case 'attempt':
   171	            if (n > r.attempt) {
   172	              r.attempt = n
   173	              r.draft = emptyTexts()
   174	              r.drafts = {}
   175	              r.status = 'waiting'
   176	            }
   177	            break
   178	          case 'field_delta':
   179	            if (n === r.attempt || n === 0) {
   180	              // "en__sms_text" is the English set's SMS (D30).
   181	              const [key, name] = String(data.field).includes('__') ? String(data.field).split('__') : ['tr', String(data.field)]
   182	              const field = name as ContentField
   183	              const target = key === 'tr' ? r.draft : (r.drafts[key ?? ''] ??= emptyTexts())
   184	              if (field in target) {
   185	                target[field] += String(data.text ?? '')
   186	                r.active = key ?? 'tr'
   187	              }
   188	              r.status = 'streaming'
   189	            }
   190	            break
   191	          case 'draft_discarded':
   192	            r.discarded.push({ n, reason: String(data.reason ?? ''), errors: (data.errors as FieldError[] | null) ?? [] })
   193	            if (n === r.attempt) {
   194	              r.draft = emptyTexts()
   195	              r.drafts = {}
   196	            }
   197	            break
   198	          case 'result':
   199	            settle(current.id, data as unknown as CampaignDetail)
   200	            r.status = 'done'
   201	            ended = true
   202	            break
   203	          case 'error':
   204	            r.status = 'error'
   205	            r.error = errorFromEvent(data)
   206	            ended = true
   207	            break
   208	        }
   209	      })
   210	      if (!ended && isMine()) {
   211	        content.value.status = 'error'
   212	        content.value.error = new ApiError(0, 'NETWORK', 'the stream ended early')
   213	      }
   214	    } catch (e) {
   215	      if (!isMine()) return
   216	      content.value.status = 'error'
   217	      content.value.error = toApiError(e)
   218	    }
   219	  }
   220	
   221	  // The wait of a RATE_LIMITED error is over: the error box goes away (R36g).
   222	  function dismissContentError(): void {
   223	    if (content.value.status === 'error') content.value = idleRun()
   224	  }
   225	
   226	  /**
   227	   * "Tekrar dene" after a failed generation reads the campaign first (R39c,
   228	   * D13). True when the fresh campaign is the answer: the failure was a
   229	   * version conflict, or a broken stream had saved its result after all; the
   230	   * error is cleared then. False when a new generation should start: it goes
   231	   * with the version just read.
   232	   */
   233	  async function refreshForContentRetry(): Promise<boolean> {
   234	    const failed = content.value.error?.code
   235	    const before = detail.value?.content?.id ?? null
   236	    await refresh()
   237	    if (failed === 'VERSION_CONFLICT' || (detail.value?.content?.id ?? null) !== before) {
   238	      content.value = idleRun()
   239	      return true
   240	    }
   241	    return false
   242	  }
   243	
   244	  // One Idempotency-Key per action, kept until the action succeeds: a retry
   245	  // after a lost answer repeats the same request and gets the server's first
   246	  // answer instead of acting twice (R39b, D13).
   247	  const actionKeys = new Map<string, string>()
   248	  function actionKey(action: string): string {
   249	    let key = actionKeys.get(action)
   250	    if (!key) {
   251	      key = newIdempotencyKey()
   252	      actionKeys.set(action, key)
   253	    }
   254	    return key
   255	  }
   256	
   257	  // Approval locks the campaign at the version the person saw; every
   258	  // warning is accepted by its id, with the reason (R13, R13g).
   259	  async function approve(acks: string[], note: string): Promise<void> {
   260	    const current = detail.value
   261	    if (!current) return
   262	    const body = note === '' ? { acks } : { acks, note }
   263	    const action = `approve:${current.id}:${current.version}:${JSON.stringify(body)}`
   264	    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/approve`, {
   265	      method: 'POST',
   266	      body,
   267	      ifMatch: current.version,
   268	      idempotencyKey: actionKey(action),
   269	    })
   270	    actionKeys.delete(action)
   271	    settle(current.id, r.data)
   272	  }
   273	
   274	  // Send queues the approved campaign (R14a); the page reads it again for the
   275	  // dashboard.
   276	  async function send(): Promise<SendResult | null> {
   277	    const current = detail.value
   278	    if (!current) return null
   279	    const action = `send:${current.id}:${current.version}`
   280	    const r = await request<SendResult>(`/api/campaigns/${current.id}/send`, {
   281	      method: 'POST',
   282	      body: {},
   283	      ifMatch: current.version,
   284	      idempotencyKey: actionKey(action),
   285	    })
   286	    actionKeys.delete(action)
   287	    await refresh()
   288	    return r.data
   289	  }
   290	
   291	  // D28: plan an approved campaign for a later moment (send_at with its
   292	  // offset), or cancel the plan; both at the version the person saw.
   293	  async function schedule(sendAt: string): Promise<void> {
   294	    const current = detail.value
   295	    if (!current) return
   296	    const action = `schedule:${current.id}:${current.version}:${sendAt}`
   297	    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/schedule`, {
   298	      method: 'POST',
   299	      body: { send_at: sendAt },
   300	      ifMatch: current.version,
   301	      idempotencyKey: actionKey(action),
   302	    })
   303	    actionKeys.delete(action)
   304	    settle(current.id, r.data)
   305	  }
   306	
   307	  // The cancel names the plan seen: one made since in another tab is not
   308	  // cancelled (VERSION_CONFLICT). A retry after a lost answer keeps its key.
   309	  async function unschedule(): Promise<void> {
   310	    const current = detail.value
   311	    if (!current?.schedule) return
   312	    const sendAt = current.schedule.send_at
   313	    const action = `unschedule:${current.id}:${current.version}:${sendAt}`
   314	    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/schedule`, {
   315	      method: 'DELETE',
   316	      body: { send_at: sendAt },
   317	      ifMatch: current.version,
   318	      idempotencyKey: actionKey(action),
   319	    })
   320	    actionKeys.delete(action)
   321	    settle(current.id, r.data)
   322	  }
   323	
   324	  // Texts written or edited by a person go through the same checks (R11).
   325	  async function putContent(texts: ContentInput): Promise<void> {
   326	    const current = detail.value
   327	    if (!current) return
   328	    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/content`, {
   329	      method: 'PUT',
   330	      body: texts,
   331	      ifMatch: current.version,
   332	    })
   333	    settle(current.id, r.data)
   334	  }
   335	
   336	  // R32d: every recorded model call of the open campaign, oldest first.
   337	  async function loadLLMCalls(): Promise<LLMCall[]> {
   338	    const current = detail.value
   339	    if (!current) throw new ApiError(0, 'NOT_FOUND', 'no campaign')
   340	    return (await request<{ calls: LLMCall[] }>(`/api/campaigns/${current.id}/llm-calls`)).data.calls
   341	  }
   342	
   343	  async function loadPreview(userId?: number): Promise<Preview> {
   344	    const current = detail.value
   345	    if (!current) throw new ApiError(0, 'NOT_FOUND', 'no campaign')
   346	    const q = userId ? `?user_id=${userId}` : ''
   347	    return (await request<Preview>(`/api/campaigns/${current.id}/preview${q}`)).data
   348	  }
   349	
   350	  return {
   351	    detail, loading, error, load, refresh, patch, contentDirty,
   352	    generating, generateSegment, putSegment,
   353	    content, generateContent, refreshForContentRetry, dismissContentError, putContent, loadPreview, loadLLMCalls,
   354	    approve, send, schedule, unschedule,
   355	  }
   356	})
     1	import { defineStore } from 'pinia'
     2	import { ref } from 'vue'
     3	
     4	import { request, toApiError, type ApiError } from '../api/client'
     5	import type { Meta } from '../api/types'
     6	
     7	// Server facts the UI needs: the active LLM provider (R28g), limits, cities
     8	// and the segment field registry.
     9	export const useMetaStore = defineStore('meta', () => {
    10	  const meta = ref<Meta | null>(null)
    11	  const error = ref<ApiError | null>(null)
    12	  let pending: Promise<void> | null = null
    13	
    14	  function load(): Promise<void> {
    15	    if (meta.value) return Promise.resolve()
    16	    pending ??= request<Meta>('/api/meta')
    17	      .then((r) => {
    18	        meta.value = r.data
    19	        error.value = null
    20	      })
    21	      .catch((e: unknown) => {
    22	        error.value = toApiError(e)
    23	      })
    24	      .finally(() => {
    25	        pending = null
    26	      })
    27	    return pending
    28	  }
    29	
    30	  return { meta, error, load }
    31	})
     1	// The dashboard's rows: one per channel and the total, all from one snapshot,
     2	// so every row adds up to its total (R20c).
     3	import type { ChannelName, Counters, Snapshot } from '../api/types'
     4	
     5	export interface DashboardRow {
     6	  name: string
     7	  total: number
     8	  pending: number
     9	  inFlight: number
    10	  retry: number
    11	  sent: number
    12	  failed: number
    13	  skipped: number
    14	  requestsPerSecond: number
    15	  sentPerSecond: number
    16	}
    17	
    18	const channels: ChannelName[] = ['sms', 'email']
    19	
    20	function row(name: string, c: Counters, requestsPerSecond: number, sentPerSecond: number): DashboardRow {
    21	  return {
    22	    name,
    23	    total: c.total,
    24	    pending: c.pending,
    25	    inFlight: c.in_flight,
    26	    retry: c.retry,
    27	    sent: c.sent,
    28	    failed: c.failed,
    29	    skipped: c.skipped,
    30	    requestsPerSecond,
    31	    sentPerSecond,
    32	  }
    33	}
    34	
    35	export function dashboardRows(s: Snapshot): DashboardRow[] {
    36	  const rows: DashboardRow[] = []
    37	  let requests = 0
    38	  let sent = 0
    39	  for (const name of channels) {
    40	    const c = s.channels[name]
    41	    if (!c) continue
    42	    rows.push(row(name, c, c.requests_per_s, c.sent_per_s))
    43	    requests += c.requests_per_s
    44	    sent += c.sent_per_s
    45	  }
    46	  rows.push(row('total', s.totals, requests, sent))
    47	  return rows
    48	}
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
    28	  method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'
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
     1	import { createRouter, createWebHistory, type Router, type RouterHistory } from 'vue-router'
     2	
     3	import CampaignListView from '../views/CampaignListView.vue'
     4	import CampaignView from '../views/CampaignView.vue'
     5	import NewCampaignView from '../views/NewCampaignView.vue'
     6	import NotFoundView from '../views/NotFoundView.vue'
     7	import UnsubscribeView from '../views/UnsubscribeView.vue'
     8	
     9	export const routes = [
    10	  { path: '/', name: 'campaigns', component: CampaignListView },
    11	  { path: '/kampanyalar/yeni', name: 'new-campaign', component: NewCampaignView },
    12	  { path: '/kampanyalar/:id', name: 'campaign', component: CampaignView, props: true },
    13	  { path: '/abonelik-iptal/:token', name: 'unsubscribe', component: UnsubscribeView, props: true },
    14	  { path: '/:pathMatch(.*)*', name: 'not-found', component: NotFoundView },
    15	]
    16	
    17	export function createAppRouter(history: RouterHistory = createWebHistory()): Router {
    18	  return createRouter({ history, routes })
    19	}
     1	import { createPinia } from 'pinia'
     2	import { createApp } from 'vue'
     3	
     4	// Inter with its latin-ext subset: ş, ğ, ı and İ come from the same face as
     5	// the letters around them on every system (D29).
     6	import '@fontsource/inter/latin-400.css'
     7	import '@fontsource/inter/latin-ext-400.css'
     8	import '@fontsource/inter/latin-500.css'
     9	import '@fontsource/inter/latin-ext-500.css'
    10	import '@fontsource/inter/latin-600.css'
    11	import '@fontsource/inter/latin-ext-600.css'
    12	import '@fontsource/inter/latin-700.css'
    13	import '@fontsource/inter/latin-ext-700.css'
    14	import './styles/base.css'
    15	
    16	import App from './App.vue'
    17	import { createAppRouter } from './router'
    18	
    19	createApp(App).use(createPinia()).use(createAppRouter()).mount('#app')
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && cat -n views/CampaignView.vue",
 "description": "Read CampaignView"
}
```

#### Araç sonucu

```
     1	<script setup lang="ts">
     2	import { computed, nextTick, ref, watch } from 'vue'
     3	
     4	import { toApiError, type ApiError } from '../api/client'
     5	import type { ChannelName } from '../api/types'
     6	import ApprovalPanel from '../components/ApprovalPanel.vue'
     7	import BriefEditor from '../components/BriefEditor.vue'
     8	import CampaignSummary from '../components/CampaignSummary.vue'
     9	import ChannelToggles from '../components/ChannelToggles.vue'
    10	import ContentPanel from '../components/ContentPanel.vue'
    11	import ErrorBanner from '../components/ErrorBanner.vue'
    12	import ABToggle from '../components/ABToggle.vue'
    13	import LanguageToggle from '../components/LanguageToggle.vue'
    14	import LLMCallsPanel from '../components/LLMCallsPanel.vue'
    15	import SegmentPanel from '../components/SegmentPanel.vue'
    16	import SendDashboard from '../components/SendDashboard.vue'
    17	import StatusBadge from '../components/StatusBadge.vue'
    18	import StepRail from '../components/StepRail.vue'
    19	import { channelLabels, istanbulTime } from '../i18n/tr'
    20	import { useCampaignStore, type CampaignChanges } from '../stores/campaign'
    21	import { useMetaStore } from '../stores/meta'
    22	import { countRunes, trimSpace } from '../text/count'
    23	import { campaignTitle } from '../text/title'
    24	
    25	const props = defineProps<{ id: string }>()
    26	const store = useCampaignStore()
    27	const meta = useMetaStore()
    28	void meta.load()
    29	
    30	// The URL is the source of truth: a reload restores the campaign (R1).
    31	watch(
    32	  () => props.id,
    33	  (id) => store.load(id),
    34	  { immediate: true },
    35	)
    36	
    37	const saving = ref(false)
    38	const saveError = ref<ApiError | null>(null)
    39	const editingBrief = ref(false)
    40	const draftBrief = ref('')
    41	const channels = ref<ChannelName[]>([])
    42	const languages = ref<string[]>(['tr'])
    43	const ab = ref(false)
    44	watch(
    45	  () => store.detail,
    46	  (d) => {
    47	    if (d) {
    48	      channels.value = [...d.channels]
    49	      languages.value = [...(d.content_languages ?? ['tr'])]
    50	      ab.value = d.ab_test === true
    51	    }
    52	  },
    53	  { immediate: true },
    54	)
    55	
    56	// From the send on the campaign cannot be edited (R13b, S8).
    57	// A started send is final; a planned one waits for its moment and is not
    58	// edited until the plan is cancelled (D28).
    59	const started = computed(() => ['sending', 'completed', 'completed_with_failures'].includes(store.detail?.status ?? ''))
    60	const scheduled = computed(() => store.detail?.status === 'scheduled')
    61	const locked = computed(() => started.value || scheduled.value)
    62	// The model is working on this campaign, here or in another tab.
    63	const working = computed(
    64	  () =>
    65	    store.generating ||
    66	    store.content.status === 'waiting' ||
    67	    store.content.status === 'streaming' ||
    68	    store.detail?.generation.in_progress === true,
    69	)
    70	
    71	const briefValid = computed(() => {
    72	  const n = countRunes(trimSpace(draftBrief.value))
    73	  return n >= 10 && n <= 2000
    74	})
    75	
    76	async function save(changes: CampaignChanges): Promise<boolean> {
    77	  saving.value = true
    78	  try {
    79	    await store.patch(changes)
    80	    saveError.value = null
    81	    return true
    82	  } catch (e) {
    83	    saveError.value = toApiError(e)
    84	    return false
    85	  } finally {
    86	    saving.value = false
    87	  }
    88	}
    89	
    90	function startBrief() {
    91	  draftBrief.value = store.detail?.brief ?? ''
    92	  editingBrief.value = true
    93	}
    94	
    95	// The audience could not be read from the brief: open the brief where it is.
    96	function editBriefFromError() {
    97	  if (!editingBrief.value) startBrief()
    98	  void nextTick(() => document.getElementById('brief')?.focus())
    99	  document.getElementById('step-brief')?.scrollIntoView?.({ behavior: 'smooth', block: 'start' })
   100	}
   101	
   102	async function saveBrief() {
   103	  if (await save({ brief: draftBrief.value })) editingBrief.value = false
   104	}
   105	
   106	async function saveLanguages(next: string[]) {
   107	  languages.value = [...next]
   108	  if (!(await save({ content_languages: next })) && store.detail) languages.value = [...(store.detail.content_languages ?? ['tr'])]
   109	}
   110	
   111	async function saveAB(next: boolean) {
   112	  ab.value = next
   113	  if (!(await save({ ab_test: next })) && store.detail) ab.value = store.detail.ab_test === true
   114	}
   115	
   116	async function saveChannels(next: ChannelName[]) {
   117	  channels.value = [...next]
   118	  if (!(await save({ channels: next })) && store.detail) channels.value = [...store.detail.channels]
   119	}
   120	
   121	// The banner's cancel: the same action as the approval panel's, so a person
   122	// who wants to edit finds it where the lock is explained (D28, D29).
   123	async function cancelPlan() {
   124	  saving.value = true
   125	  try {
   126	    await store.unschedule()
   127	    saveError.value = null
   128	  } catch (e) {
   129	    saveError.value = toApiError(e)
   130	    if (saveError.value.status === 409) await store.refresh()
   131	  } finally {
   132	    saving.value = false
   133	  }
   134	}
   135	
   136	async function reload() {
   137	  saveError.value = null
   138	  await store.load(props.id)
   139	}
   140	</script>
   141	
   142	<template>
   143	  <main class="page">
   144	    <RouterLink
   145	      to="/"
   146	      class="crumb"
   147	    >
   148	      ← Kampanyalar
   149	    </RouterLink>
   150	    <ErrorBanner
   151	      :error="store.error"
   152	      retry
   153	      @retry="reload"
   154	    />
   155	    <p v-if="store.loading && !store.detail">
   156	      Yükleniyor…
   157	    </p>
   158	
   159	    <template v-if="store.detail">
   160	      <header class="head">
   161	        <h1 data-test="campaign-title">
   162	          {{ campaignTitle(store.detail.brief) }}
   163	        </h1>
   164	        <div class="meta">
   165	          <StatusBadge :status="store.detail.status" />
   166	          <span>{{ store.detail.channels.map((c) => channelLabels[c]).join(' + ') }}</span>
   167	          <span class="num">Oluşturuldu {{ istanbulTime(store.detail.created_at) }}</span>
   168	          <span class="version num">sürüm {{ store.detail.version }}</span>
   169	        </div>
   170	      </header>
   171	      <div
   172	        v-if="scheduled && store.detail.schedule"
   173	        class="locked-note"
   174	        data-test="scheduled-lock"
   175	      >
   176	        <span>
   177	          Gönderim <strong>{{ istanbulTime(store.detail.schedule.send_at) }}</strong> (İstanbul saati) için planlandı.
   178	          Düzenlemek için önce planı iptal edin.
   179	        </span>
   180	        <button
   181	          type="button"
   182	          :disabled="saving"
   183	          data-test="banner-cancel-schedule"
   184	          @click="cancelPlan"
   185	        >
   186	          Planı iptal et
   187	        </button>
   188	      </div>
   189	
   190	      <StepRail :campaign="store.detail" />
   191	      <CampaignSummary
   192	        v-if="!started"
   193	        class="next-narrow"
   194	        compact
   195	        :campaign="store.detail"
   196	        :dirty="store.contentDirty"
   197	        :working="working"
   198	      />
   199	
   200	      <ErrorBanner
   201	        :error="saveError"
   202	        :retry="saveError?.code === 'VERSION_CONFLICT'"
   203	        @retry="reload"
   204	      />
   205	
   206	      <div
   207	        class="work"
   208	        :class="{ wide: started }"
   209	      >
   210	        <div class="col">
   211	          <!-- D29: once the send has started the dashboard is the page; the
   212	               setup folds into a summary that can be opened. -->
   213	          <SendDashboard
   214	            v-if="started"
   215	            id="step-send"
   216	            :key="store.detail.id"
   217	          />
   218	          <component
   219	            :is="started ? 'details' : 'div'"
   220	            class="setup"
   221	            :class="{ folded: started }"
   222	            :data-test="started ? 'setup' : undefined"
   223	          >
   224	            <summary v-if="started">
   225	              <span class="setup-title">Kurulum</span>
   226	              <span class="muted">Brief, kitle ve onaylanan içerik; gönderim başladığı için düzenlenemez.</span>
   227	            </summary>
   228	            <section
   229	              id="step-brief"
   230	              class="card"
   231	            >
   232	              <div class="card-head">
   233	                <h2>Brief</h2>
   234	                <span class="spacer" />
   235	                <button
   236	                  v-if="!editingBrief"
   237	                  type="button"
   238	                  class="quiet"
   239	                  :disabled="saving || locked"
   240	                  data-test="edit-brief"
   241	                  @click="startBrief"
   242	                >
   243	                  Brief'i düzenle
   244	                </button>
   245	              </div>
   246	              <template v-if="!editingBrief">
   247	                <p
   248	                  class="brief"
   249	                  data-test="brief"
   250	                >
   251	                  {{ store.detail.brief }}
   252	                </p>
   253	              </template>
   254	              <template v-else>
   255	                <BriefEditor
   256	                  v-model="draftBrief"
   257	                  :disabled="saving"
   258	                />
   259	                <div class="actions">
   260	                  <button
   261	                    type="button"
   262	                    class="primary"
   263	                    :disabled="saving || !briefValid"
   264	                    @click="saveBrief"
   265	                  >
   266	                    Kaydet
   267	                  </button>
   268	                  <button
   269	                    type="button"
   270	                    :disabled="saving"
   271	                    @click="editingBrief = false"
   272	                  >
   273	                    Vazgeç
   274	                  </button>
   275	                </div>
   276	              </template>
   277	              <ChannelToggles
   278	                v-model="channels"
   279	                :disabled="saving || locked"
   280	                @update:model-value="saveChannels"
   281	              />
   282	              <!-- The option waits for an unsaved edit (it would rebuild the
   283	                   editor) and for a running generation (the change would
   284	                   throw its paid result away). -->
   285	              <LanguageToggle
   286	                v-model="languages"
   287	                :disabled="saving || locked || store.contentDirty || working"
   288	                @update:model-value="saveLanguages"
   289	              />
   290	              <ABToggle
   291	                v-model="ab"
   292	                :disabled="saving || locked || store.contentDirty || working"
   293	                @update:model-value="saveAB"
   294	              />
   295	              <p
   296	                v-if="store.detail.cta_url"
   297	                class="cta"
   298	              >
   299	                Kampanya bağlantısı: {{ store.detail.cta_url }}
   300	              </p>
   301	            </section>
   302	
   303	            <SegmentPanel
   304	              id="step-audience"
   305	              :busy="saving || locked"
   306	              @apply-channels="saveChannels"
   307	              @edit-brief="editBriefFromError"
   308	            />
   309	            <ContentPanel
   310	              id="step-content"
   311	              :busy="saving || locked"
   312	            />
   313	            <LLMCallsPanel :key="`llm-${store.detail.id}`" />
   314	          </component>
   315	          <ApprovalPanel
   316	            v-if="!started"
   317	            id="step-approval"
   318	            :busy="saving"
   319	          />
   320	        </div>
   321	        <CampaignSummary
   322	          v-if="!started"
   323	          class="side"
   324	          :campaign="store.detail"
   325	          :dirty="store.contentDirty"
   326	          :working="working"
   327	        />
   328	      </div>
   329	    </template>
   330	  </main>
   331	</template>
   332	
   333	<style scoped>
   334	.head {
   335	  display: grid;
   336	  gap: 0.5rem;
   337	}
   338	.head h1 {
   339	  margin: 0;
   340	  font-size: 1.6rem;
   341	  line-height: 1.25;
   342	  letter-spacing: -0.015em;
   343	  overflow-wrap: anywhere;
   344	}
   345	.meta {
   346	  display: flex;
   347	  flex-wrap: wrap;
   348	  align-items: center;
   349	  gap: 0.4rem 0.9rem;
   350	  color: var(--muted);
   351	  font-size: 0.88rem;
   352	}
   353	.locked-note {
   354	  display: flex;
   355	  flex-wrap: wrap;
   356	  align-items: center;
   357	  justify-content: space-between;
   358	  gap: 0.5rem 1rem;
   359	  padding: 0.65rem 0.9rem;
   360	  border-radius: 8px;
   361	  background: var(--warn-soft);
   362	  border: 1px solid var(--warn-line);
   363	  color: var(--fg);
   364	}
   365	.work {
   366	  display: grid;
   367	  grid-template-columns: minmax(0, 1fr) 19rem;
   368	  gap: 1.1rem;
   369	  align-items: start;
   370	}
   371	.work.wide {
   372	  grid-template-columns: minmax(0, 1fr);
   373	}
   374	.col,
   375	.setup {
   376	  display: grid;
   377	  gap: 1rem;
   378	  min-width: 0;
   379	}
   380	.side {
   381	  position: sticky;
   382	  top: 1rem;
   383	}
   384	p.next-narrow {
   385	  display: none;
   386	}
   387	.setup.folded {
   388	  background: var(--surface);
   389	  border: 1px solid var(--line);
   390	  border-radius: var(--radius);
   391	  padding: 0.9rem 1.1rem;
   392	}
   393	.setup.folded[open] {
   394	  background: var(--sunken);
   395	}
   396	.setup summary {
   397	  cursor: pointer;
   398	  display: flex;
   399	  flex-wrap: wrap;
   400	  gap: 0.3rem 0.8rem;
   401	  align-items: baseline;
   402	}
   403	.setup-title {
   404	  font-weight: 600;
   405	}
   406	.muted {
   407	  color: var(--muted);
   408	  font-size: 0.85rem;
   409	}
   410	.brief {
   411	  margin: 0;
   412	  white-space: pre-wrap;
   413	  overflow-wrap: anywhere;
   414	}
   415	.actions {
   416	  display: flex;
   417	  flex-wrap: wrap;
   418	  gap: 0.6rem;
   419	}
   420	.cta {
   421	  margin: 0;
   422	  color: var(--muted);
   423	  overflow-wrap: anywhere;
   424	}
   425	@media (max-width: 960px) {
   426	  .work {
   427	    grid-template-columns: minmax(0, 1fr);
   428	  }
   429	  /* On a narrow screen the side column gives way to a one-line next step
   430	     under the step rail; the funnel carries the reach. */
   431	  .side {
   432	    display: none;
   433	  }
   434	  p.next-narrow {
   435	    display: flex;
   436	  }
   437	}
   438	@media (max-width: 640px) {
   439	  .head h1 {
   440	    font-size: 1.3rem;
   441	  }
   442	}
   443	</style>
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && cat -n components/SegmentPanel.vue components/SegmentValueForm.vue | grep -v \"^\\s*[0-9]*\\s*$\" | sed -n 1,520p",
 "description": "Read SegmentPanel and SegmentValueForm"
}
```

#### Araç sonucu

```
     1	<script setup lang="ts">
     2	import { computed, onBeforeUnmount, ref, watch } from 'vue'
     4	import { toApiError, type ApiError } from '../api/client'
     5	import type { ChannelName, Condition } from '../api/types'
     6	import { channelLabels, hintChannels } from '../i18n/tr'
     7	import { useCampaignStore } from '../stores/campaign'
     8	import { useMetaStore } from '../stores/meta'
     9	import AudienceCounts from './AudienceCounts.vue'
    10	import ErrorBanner from './ErrorBanner.vue'
    11	import RuleList from './RuleList.vue'
    12	import SegmentValueForm from './SegmentValueForm.vue'
    13	import SegmentWarnings from './SegmentWarnings.vue'
    15	// The audience step: the LLM turns the brief into a rule (R2), the rule is
    16	// shown in Turkish from the validated rule itself (R5a), counted per channel
    17	// (R4) and its values can be corrected (Y7). Everything the model or a
    18	// recipient wrote is rendered as text (R30b).
    19	const props = withDefaults(defineProps<{ busy?: boolean }>(), { busy: false })
    20	const emit = defineEmits<{ applyChannels: [channels: ChannelName[]]; editBrief: [] }>()
    22	const store = useCampaignStore()
    23	const meta = useMetaStore()
    24	const error = ref<ApiError | null>(null)
    25	const editing = ref(false)
    26	const saving = ref(false)
    27	const elapsed = ref(0)
    28	let timer: ReturnType<typeof setInterval> | undefined
    30	const segment = computed(() => store.detail?.segment ?? null)
    31	const elsewhere = computed(() => !store.generating && store.detail?.generation.in_progress === true)
    32	const disabled = computed(() => props.busy || saving.value || store.generating || elsewhere.value)
    33	const retryable = new Set(['LLM_OUTPUT_INVALID', 'LLM_UNAVAILABLE', 'LLM_TIMEOUT', 'GENERATION_IN_PROGRESS', 'VERSION_CONFLICT', 'NETWORK', 'UNAVAILABLE', 'INTERNAL'])
    34	const reason = computed(() => (error.value?.code === 'SEGMENT_UNINTERPRETABLE' ? String(error.value.params.reason ?? '') : ''))
    35	const suggestion = computed(() => {
    36	  const s = segment.value
    37	  const current = store.detail?.channels ?? []
    38	  const wanted = s ? hintChannels(s.rule.channel_hint) : null
    39	  if (!wanted || wanted.join() === current.join()) return null
    40	  return wanted
    41	})
    43	function stopTimer() {
    44	  if (timer !== undefined) clearInterval(timer)
    45	  timer = undefined
    46	}
    48	// A generation in another tab holds the lease; follow it until it ends so
    49	// the button comes back without a page reload.
    50	const followEvery = 2000
    51	let follow: ReturnType<typeof setInterval> | undefined
    52	function stopFollowing() {
    53	  if (follow !== undefined) clearInterval(follow)
    54	  follow = undefined
    55	}
    56	watch(
    57	  elsewhere,
    58	  (on) => {
    59	    stopFollowing()
    60	    if (on) {
    61	      follow = setInterval(() => {
    62	        void store.refresh()
    63	      }, followEvery)
    64	    }
    65	  },
    66	  { immediate: true },
    67	)
    68	onBeforeUnmount(() => {
    69	  stopTimer()
    70	  stopFollowing()
    71	})
    73	async function generate() {
    74	  error.value = null
    75	  saveFailed.value = false
    76	  elapsed.value = 0
    77	  stopTimer()
    78	  timer = setInterval(() => {
    79	    elapsed.value += 1
    80	  }, 1000)
    81	  try {
    82	    await store.generateSegment()
    83	    editing.value = false
    84	  } catch (e) {
    85	    error.value = toApiError(e)
    86	  } finally {
    87	    stopTimer()
    88	  }
    89	}
    91	// The error on screen came from saving corrected values (R39f): "Tekrar
    92	// dene" then saves what the form holds now, never a copy from before the
    93	// failure and never a new rule (which would throw the edits away); leaving
    94	// the form drops the failed save.
    95	const saveFailed = ref(false)
    96	const form = ref<InstanceType<typeof SegmentValueForm> | null>(null)
    98	async function retry() {
    99	  if (error.value?.code === 'VERSION_CONFLICT' && store.detail) {
   100	    // The page shows what the other tab saved; the form with the old values
   101	    // closes, so they cannot be saved over it unseen (S7, D13).
   102	    error.value = null
   103	    saveFailed.value = false
   104	    editing.value = false
   105	    await store.load(store.detail.id)
   106	    return
   107	  }
   108	  if (saveFailed.value && form.value) {
   109	    form.value.submit()
   110	    return
   111	  }
   112	  await generate()
   113	}
   115	function cancelEdit() {
   116	  editing.value = false
   117	  if (saveFailed.value) {
   118	    error.value = null
   119	    saveFailed.value = false
   120	  }
   121	}
   123	// One save at a time (R39b): a second click while it runs does nothing, and
   124	// the old error goes away so its "Tekrar dene" cannot be clicked again.
   125	async function saveValues(conditions: Condition[]) {
   126	  const s = segment.value
   127	  if (!s || saving.value) return
   128	  saving.value = true
   129	  error.value = null
   130	  try {
   131	    await store.putSegment({ conditions, unmapped: s.rule.unmapped, channel_hint: s.rule.channel_hint })
   132	    saveFailed.value = false
   133	    editing.value = false
   134	  } catch (e) {
   135	    error.value = toApiError(e)
   136	    saveFailed.value = true
   137	  } finally {
   138	    saving.value = false
   139	  }
   140	}
   141	</script>
   143	<template>
   144	  <section class="card">
   145	    <div class="card-head">
   146	      <h2>Kitle</h2>
   147	      <span class="spacer" />
   148	      <template v-if="segment && !editing">
   149	        <button
   150	          type="button"
   151	          class="quiet"
   152	          :disabled="disabled"
   153	          data-test="edit-values"
   154	          @click="editing = true"
   155	        >
   156	          Değerleri düzelt
   157	        </button>
   158	        <button
   159	          type="button"
   160	          :disabled="disabled"
   161	          data-test="generate-segment"
   162	          @click="generate"
   163	        >
   164	          Kitleyi yeniden çıkar
   165	        </button>
   166	      </template>
   167	    </div>
   169	    <div
   170	      v-if="!segment"
   171	      class="empty"
   172	    >
   173	      <p
   174	        v-if="!error && !store.generating"
   175	        class="help"
   176	        data-test="no-segment"
   177	      >
   178	        Model brief'i okuyup kimlere gideceğini bir kurala çevirir: şehir, dil, sepete ekleme ya da satın alma gibi ölçütler.
   179	        Sonra kuralı ve kaç kişiye gideceğini görüp düzeltebilirsiniz.
   180	      </p>
   181	      <div>
   182	        <button
   183	          type="button"
   184	          class="primary"
   185	          :disabled="disabled"
   186	          data-test="generate-segment"
   187	          @click="generate"
   188	        >
   189	          Kitleyi çıkar
   190	        </button>
   191	      </div>
   192	    </div>
   194	    <p
   195	      v-if="store.generating"
   196	      class="status-line"
   197	      data-test="generating"
   198	      role="status"
   199	    >
   200	      <span
   201	        class="spinner"
   202	        aria-hidden="true"
   203	      />
   204	      Model brief'i okuyor ve kitle kuralını çıkarıyor… {{ elapsed }} sn
   205	      <template v-if="elapsed >= 8">
   206	        · model yoğunsa biraz uzayabilir
   207	      </template>
   208	    </p>
   209	    <p
   210	      v-else-if="elsewhere"
   211	      class="status-line"
   212	      data-test="generating-elsewhere"
   213	    >
   214	      <span
   215	        class="spinner"
   216	        aria-hidden="true"
   217	      />
   218	      Bu kampanya için başka bir sekmede üretim sürüyor; bitince düğmeler açılır.
   219	      <button
   220	        type="button"
   221	        class="quiet"
   222	        data-test="refresh-generation"
   223	        @click="store.refresh()"
   224	      >
   225	        Yenile
   226	      </button>
   227	    </p>
   229	    <div
   230	      v-if="error"
   231	      class="error"
   232	      data-test="segment-error"
   233	    >
   234	      <ErrorBanner
   235	        :error="error"
   236	        :retry="retryable.has(error.code)"
   237	        @retry="retry"
   238	        @expired="error = null"
   239	      />
   240	      <p
   241	        v-if="reason"
   242	        class="reason"
   243	        data-test="model-reason"
   244	      >
   245	        <span class="who">Modelin açıklaması:</span> <span data-test="uninterpretable-reason">{{ reason }}</span>
   246	      </p>
   247	      <div v-if="error.code === 'SEGMENT_UNINTERPRETABLE'">
   248	        <button
   249	          type="button"
   250	          :disabled="props.busy"
   251	          data-test="edit-brief-from-error"
   252	          @click="emit('editBrief')"
   253	        >
   254	          Brief'i düzenle
   255	        </button>
   256	      </div>
   257	    </div>
   259	    <template v-if="segment">
   260	      <template v-if="!editing">
   261	        <RuleList
   262	          :rule="segment.rule"
   263	          :cities="meta.meta?.cities ?? []"
   264	        />
   265	        <p
   266	          class="help"
   267	          data-test="provenance"
   268	        >
   269	          <template v-if="segment.source === 'human'">
   270	            Değerler elle düzeltildi.
   271	          </template>
   272	          <template v-else-if="segment.llm">
   273	            {{ segment.llm.attempts > 1 ? `${segment.llm.attempts} denemede üretildi.` : 'İlk denemede üretildi.' }}
   274	            <template v-if="segment.llm.fallback_used">
   275	              Yanıtı yedek model verdi.
   276	            </template>
   277	          </template>
   278	        </p>
   279	      </template>
   280	      <SegmentValueForm
   281	        v-else
   282	        ref="form"
   283	        :key="segment.id"
   284	        :rule="segment.rule"
   285	        :cities="meta.meta?.cities ?? []"
   286	        :disabled="disabled"
   287	        @submit="saveValues"
   288	        @cancel="cancelEdit"
   289	      />
   290	      <SegmentWarnings :warnings="segment.warnings" />
   291	      <p
   292	        v-if="suggestion"
   293	        class="hint"
   294	        data-test="channel-hint"
   295	      >
   296	        Brief {{ suggestion.map((c) => channelLabels[c]).join(' ve ') }} kanalını istiyor.
   297	        <button
   298	          type="button"
   299	          :disabled="disabled"
   300	          @click="emit('applyChannels', suggestion)"
   301	        >
   302	          Öneriyi uygula
   303	        </button>
   304	      </p>
   305	      <AudienceCounts
   306	        :counts="segment.counts"
   307	        :channels="store.detail?.channels ?? []"
   308	      />
   309	    </template>
   310	  </section>
   311	</template>
   313	<style scoped>
   314	.actions {
   315	  display: flex;
   316	  flex-wrap: wrap;
   317	  gap: 0.8rem;
   318	  align-items: center;
   319	}
   320	.muted {
   321	  color: var(--muted);
   322	  margin: 0;
   323	}
   324	.empty {
   325	  display: grid;
   326	  gap: 0.7rem;
   327	}
   328	.error {
   329	  display: grid;
   330	  gap: 0.6rem;
   331	}
   332	.reason {
   333	  margin: 0;
   334	  white-space: pre-wrap;
   335	  overflow-wrap: anywhere;
   336	  font-size: 0.9rem;
   337	  padding: 0.55rem 0.75rem;
   338	  border-left: 3px solid var(--line-strong);
   339	  background: var(--sunken);
   340	  border-radius: 0 6px 6px 0;
   341	}
   342	.who {
   343	  font-weight: 600;
   344	}
   345	.hint {
   346	  margin: 0;
   347	}
   348	</style>
     1	<script setup lang="ts">
     2	import { ref } from 'vue'
     4	import type { City, Condition, Rule } from '../api/types'
     5	import { languageLabels } from '../i18n/tr'
     7	// Corrects the values of the existing conditions (Y7): cities, languages,
     8	// counts and windows. Fields and operators stay; the backend validates the
     9	// result with the same validator as LLM output (R5c).
    10	const props = withDefaults(defineProps<{ rule: Rule; cities: City[]; disabled?: boolean }>(), { disabled: false })
    11	const emit = defineEmits<{ submit: [conditions: Condition[]]; cancel: [] }>()
    13	const draft = ref<Condition[]>(props.rule.conditions.map((c) => ({ ...c, values: c.values ? [...c.values] : undefined })))
    14	const countLabels: Record<string, string> = { cart_add_count: 'Sepete ekleme', purchase_count: 'Satın alma' }
    15	const opLabels: Record<string, string> = { gte: 'en az', lte: 'en fazla', eq: 'tam' }
    16	const languages = Object.keys(languageLabels)
    18	function toggle(c: Condition, value: string, on: boolean) {
    19	  const current = c.values ?? []
    20	  c.values = on ? [...current, value] : current.filter((v) => v !== value)
    21	}
    23	function submit() {
    24	  emit('submit', draft.value.map((c) => ({ ...c })))
    25	}
    27	// The panel's "Tekrar dene" after a failed save sends what the form holds
    28	// now (R39f).
    29	defineExpose({ submit })
    30	</script>
    32	<template>
    33	  <form
    34	    class="form"
    35	    data-test="value-form"
    36	    @submit.prevent="submit"
    37	  >
    38	    <fieldset
    39	      v-for="(c, i) in draft"
    40	      :key="i"
    41	    >
    42	      <template v-if="c.field === 'city'">
    43	        <legend>Şehir {{ c.op === 'not_in' ? '(bu şehirler dışında)' : '' }}</legend>
    44	        <label
    45	          v-for="city in cities"
    46	          :key="city.code"
    47	          class="option"
    48	        >
    49	          <input
    50	            type="checkbox"
    51	            :checked="c.values?.includes(city.code)"
    52	            :disabled="disabled"
    53	            :data-test="`city-${i}-${city.code}`"
    54	            @change="toggle(c, city.code, ($event.target as HTMLInputElement).checked)"
    55	          >
    56	          {{ city.display }}
    57	        </label>
    58	      </template>
    59	      <template v-else-if="c.field === 'language'">
    60	        <legend>Dil</legend>
    61	        <label
    62	          v-for="lang in languages"
    63	          :key="lang"
    64	          class="option"
    65	        >
    66	          <input
    67	            type="checkbox"
    68	            :checked="c.values?.includes(lang)"
    69	            :disabled="disabled"
    70	            @change="toggle(c, lang, ($event.target as HTMLInputElement).checked)"
    71	          >
    72	          {{ languageLabels[lang] }}
    73	        </label>
    74	      </template>
    75	      <template v-else>
    76	        <legend>{{ countLabels[c.field] ?? c.field }}</legend>
    77	        <label>
    78	          Son
    79	          <input
    80	            v-model.number="c.window_days"
    81	            type="number"
    82	            min="1"
    83	            max="365"
    84	            :disabled="disabled"
    85	            :data-test="`window-${i}`"
    86	          >
    87	          gün
    88	        </label>
    89	        <label>
    90	          {{ opLabels[c.op] ?? c.op }}
    91	          <input
    92	            v-model.number="c.value"
    93	            type="number"
    94	            min="0"
    95	            max="1000"
    96	            :disabled="disabled"
    97	            :data-test="`value-${i}`"
    98	          >
    99	          kez
   100	        </label>
   101	      </template>
   102	    </fieldset>
   103	    <div class="actions">
   104	      <button
   105	        type="submit"
   106	        class="primary"
   107	        :disabled="disabled"
   108	        data-test="save-values"
   109	      >
   110	        Değerleri kaydet
   111	      </button>
   112	      <button
   113	        type="button"
   114	        :disabled="disabled"
   115	        data-test="cancel-values"
   116	        @click="emit('cancel')"
   117	      >
   118	        Vazgeç
   119	      </button>
   120	    </div>
   121	  </form>
   122	</template>
   124	<style scoped>
   125	.form {
   126	  display: grid;
   127	  gap: 0.6rem;
   128	}
   129	/* Each condition is a sub-panel; the legend sits inside as its title. */
   130	fieldset {
   131	  margin: 0;
   132	  border: 1px solid var(--line);
   133	  border-radius: 8px;
   134	  background: var(--sunken);
   135	  padding: 2.1rem 0.9rem 0.75rem;
   136	  position: relative;
   137	  display: flex;
   138	  flex-wrap: wrap;
   139	  gap: 0.45rem 1rem;
   140	  align-items: center;
   141	}
   142	legend {
   143	  position: absolute;
   144	  top: 0.65rem;
   145	  left: 0.9rem;
   146	  padding: 0;
   147	  font-weight: 600;
   148	  font-size: 0.9rem;
   149	}
   150	input[type='number'] {
   151	  width: 5rem;
   152	  padding: 0.35rem 0.5rem;
   153	}
   154	.actions {
   155	  display: flex;
   156	  flex-wrap: wrap;
   157	  gap: 0.6rem;
   158	}
   159	</style>
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && cat -n components/ContentPanel.vue | sed -n 1,230p",
 "description": "Read ContentPanel"
}
```

#### Araç sonucu

```
     1	<script setup lang="ts">
     2	import { computed, onBeforeUnmount, ref, watch } from 'vue'
     3	
     4	import { fieldMessage } from '../i18n/errors'
     5	import { discardText, setKeys, setLabel } from '../i18n/tr'
     6	import { useCampaignStore } from '../stores/campaign'
     7	import ContentEditor from './ContentEditor.vue'
     8	import ContentWarnings from './ContentWarnings.vue'
     9	import ErrorBanner from './ErrorBanner.vue'
    10	import LiveDraft from './LiveDraft.vue'
    11	import RecipientPreview from './RecipientPreview.vue'
    12	
    13	// The content step (R7–R12): the model's answer streams into a draft; only
    14	// the validated result is kept and shown with its warnings, the editor and
    15	// the recipient preview. Everything the model wrote is rendered as text
    16	// (R30b).
    17	const props = withDefaults(defineProps<{ busy?: boolean }>(), { busy: false })
    18	const store = useCampaignStore()
    19	
    20	const run = computed(() => store.content)
    21	const running = computed(() => run.value.status === 'waiting' || run.value.status === 'streaming')
    22	const hasSegment = computed(() => store.detail?.segment != null)
    23	const saved = computed(() => store.detail?.content ?? null)
    24	const disabled = computed(
    25	  () => props.busy || running.value || !hasSegment.value || store.generating || store.detail?.generation.in_progress === true,
    26	)
    27	const lastDiscard = computed(() => run.value.discarded.at(-1) ?? null)
    28	const rawFields = [
    29	  { key: 'sms_text', label: 'SMS' },
    30	  { key: 'email_subject', label: 'E-posta konusu' },
    31	  { key: 'email_body', label: 'E-posta gövdesi' },
    32	] as const
    33	// The text sets of the campaign (D30) and the ones its content lacks.
    34	const keys = computed(() => setKeys(store.detail?.content_languages, store.detail?.ab_test))
    35	const missing = computed(() => {
    36	  const b = store.detail?.readiness?.blockers.find((x) => x.code === 'CONTENT_SETS_INCOMPLETE')
    37	  return (b?.params?.missing as string[] | undefined) ?? []
    38	})
    39	// While streaming the tab follows the set the model is writing; a click
    40	// picks another.
    41	const streamTab = ref<string | null>(null)
    42	const shownSet = computed(() => streamTab.value ?? run.value.active ?? 'tr')
    43	const shownDraft = computed(() => (shownSet.value === 'tr' ? run.value.draft : run.value.drafts[shownSet.value]) ?? { sms_text: '', email_subject: '', email_body: '' })
    44	watch(
    45	  () => run.value.status,
    46	  (s) => {
    47	    if (s === 'waiting') streamTab.value = null
    48	  },
    49	)
    50	const known = computed(() => (store.detail?.content_env?.variables ?? []).map((v) => v.name))
    51	// R25c: without content the person can write it; the server checks it like
    52	// the model's (R11b).
    53	const writing = ref(false)
    54	
    55	const elapsed = ref(0)
    56	let timer: ReturnType<typeof setInterval> | undefined
    57	function stopTimer() {
    58	  if (timer !== undefined) clearInterval(timer)
    59	  timer = undefined
    60	}
    61	onBeforeUnmount(stopTimer)
    62	
    63	// R39c, D13: a retry reads the campaign first; it generates again only when
    64	// the fresh campaign does not answer the failure already.
    65	async function retry() {
    66	  if (await store.refreshForContentRetry()) return
    67	  await generate()
    68	}
    69	
    70	async function generate() {
    71	  elapsed.value = 0
    72	  stopTimer()
    73	  timer = setInterval(() => {
    74	    elapsed.value += 1
    75	  }, 1000)
    76	  try {
    77	    await store.generateContent()
    78	  } finally {
    79	    stopTimer()
    80	  }
    81	}
    82	</script>
    83	
    84	<template>
    85	  <section class="card">
    86	    <h2>İçerik</h2>
    87	    <p
    88	      v-if="!saved && !running && hasSegment && !writing && run.status !== 'error'"
    89	      class="help"
    90	    >
    91	      Model, brief'e ve kitleye göre SMS ve e-posta metnini yazar; sınırları aşan ya da brief'te olmayan bir teklif içeren metin işaretlenir.
    92	      İsterseniz metni kendiniz de yazabilirsiniz.
    93	    </p>
    94	    <div class="actions">
    95	      <button
    96	        type="button"
    97	        :class="{ primary: !saved }"
    98	        :disabled="disabled || (writing && !saved && store.contentDirty)"
    99	        :title="writing && !saved && store.contentDirty ? 'Elle yazdığınız metin kaydedilmedi; önce kaydedin ya da silin.' : undefined"
   100	        data-test="generate-content"
   101	        @click="generate"
   102	      >
   103	        {{ saved ? 'İçeriği yeniden üret' : 'İçeriği üret' }}
   104	      </button>
   105	      <button
   106	        v-if="!saved && !running && hasSegment && !writing"
   107	        type="button"
   108	        :disabled="disabled"
   109	        data-test="write-content"
   110	        @click="writing = true"
   111	      >
   112	        İçeriği elle yaz
   113	      </button>
   114	      <span
   115	        v-if="!hasSegment"
   116	        class="muted"
   117	      >Önce kitleyi çıkarın: metinlerin uzunluğu kitledeki en uzun adlara göre ölçülür.</span>
   118	    </div>
   119	
   120	    <template v-if="running">
   121	      <p
   122	        class="status-line"
   123	        role="status"
   124	        data-test="content-status"
   125	      >
   126	        <span
   127	          class="spinner"
   128	          aria-hidden="true"
   129	        />
   130	        <span
   131	          v-if="run.status === 'waiting'"
   132	          data-test="content-waiting"
   133	        >İçerik hazırlanıyor: model brief'i ve kitleyi okuyor… {{ elapsed }} sn</span>
   134	        <span v-else>Model metni yazıyor… {{ elapsed }} sn · bitince kontrol edilip düzenlemeye açılır</span>
   135	      </p>
   136	      <div
   137	        v-if="lastDiscard"
   138	        class="discarded"
   139	        data-test="draft-discarded"
   140	      >
   141	        <p>{{ discardText(lastDiscard.n, lastDiscard.reason) }}</p>
   142	        <ul v-if="lastDiscard.errors.length">
   143	          <li
   144	            v-for="(e, i) in lastDiscard.errors"
   145	            :key="i"
   146	          >
   147	            {{ fieldMessage(e.code, e.params) }}
   148	          </li>
   149	        </ul>
   150	      </div>
   151	      <div
   152	        v-if="keys.length > 1"
   153	        class="tabs"
   154	        role="tablist"
   155	        aria-label="Metin setleri"
   156	      >
   157	        <button
   158	          v-for="k in keys"
   159	          :key="k"
   160	          type="button"
   161	          role="tab"
   162	          class="tab"
   163	          :class="{ on: shownSet === k }"
   164	          :aria-selected="shownSet === k ? 'true' : 'false'"
   165	          :data-test="`set-tab-${k}`"
   166	          @click="streamTab = k"
   167	        >
   168	          {{ setLabel(k, keys) }}
   169	        </button>
   170	      </div>
   171	      <!-- The editor's two-column frame: the raw text on the left, the
   172	           preview on the right, so nothing moves when the result arrives. -->
   173	      <div class="compose">
   174	        <div class="raw">
   175	          <div
   176	            v-for="f in rawFields"
   177	            :key="f.key"
   178	            class="raw-field"
   179	          >
   180	            <span class="raw-name">{{ f.label }}</span>
   181	            <p class="raw-text">
   182	              {{ shownDraft[f.key] }}
   183	            </p>
   184	          </div>
   185	        </div>
   186	        <LiveDraft
   187	          :draft="shownDraft"
   188	          :footer="store.detail?.content_env?.sms_footer ?? ''"
   189	          :known="known"
   190	          streaming
   191	        />
   192	      </div>
   193	    </template>
   194	
   195	    <div
   196	      v-if="run.status === 'error'"
   197	      data-test="content-error"
   198	    >
   199	      <ErrorBanner
   200	        :error="run.error"
   201	        retry
   202	        @retry="retry"
   203	        @expired="store.dismissContentError()"
   204	      />
   205	      <p
   206	        v-if="!saved && hasSegment"
   207	        class="help"
   208	      >
   209	        Beklemek istemezseniz metni kendiniz de yazabilirsiniz: "İçeriği elle yaz".
   210	      </p>
   211	    </div>
   212	
   213	    <ContentEditor
   214	      v-if="writing && !saved && !running"
   215	      :key="`write-${keys.join()}`"
   216	      :saved="null"
   217	      :env="store.detail?.content_env ?? null"
   218	      :disabled="disabled"
   219	      :keys="keys"
   220	    />
   221	
   222	    <template v-if="saved && !running">
   223	      <p
   224	        class="muted"
   225	        data-test="content-provenance"
   226	      >
   227	        <template v-if="saved.source === 'human'">
   228	          Elle yazıldı ya da düzenlendi.
   229	        </template>
   230	        <template v-else-if="saved.llm">
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && cat -n components/ContentPanel.vue | sed -n 230,320p; cat -n components/ContentEditor.vue",
 "description": "Read rest of ContentPanel and ContentEditor"
}
```

#### Araç sonucu

```
   230	        <template v-else-if="saved.llm">
   231	          {{ saved.llm.attempts > 1 ? `Model ${saved.llm.attempts} denemede yazdı.` : 'Model yazdı.' }} Metni düzenleyebilirsiniz; kaydettiğiniz metin onaya gider.
   232	        </template>
   233	      </p>
   234	      <ContentWarnings :warnings="saved.warnings" />
   235	      <ContentEditor
   236	        :key="`${saved.id}-${keys.join()}`"
   237	        :saved="saved"
   238	        :env="store.detail?.content_env ?? null"
   239	        :disabled="disabled"
   240	        :keys="keys"
   241	        :missing="missing"
   242	      />
   243	      <RecipientPreview :key="`preview-${saved.id}`" />
   244	    </template>
   245	  </section>
   246	</template>
   247	
   248	<style scoped>
   249	.tabs {
   250	  display: flex;
   251	  gap: 0.3rem;
   252	  border-bottom: 1px solid var(--line);
   253	}
   254	.tab {
   255	  border: 0;
   256	  border-bottom: 2px solid transparent;
   257	  border-radius: 0;
   258	  background: none;
   259	  padding: 0.45rem 0.8rem;
   260	  color: var(--muted);
   261	}
   262	.tab.on {
   263	  color: var(--fg);
   264	  border-bottom-color: var(--accent);
   265	}
   266	.compose {
   267	  display: grid;
   268	  grid-template-columns: minmax(0, 1fr) minmax(0, 0.85fr);
   269	  gap: 1.1rem;
   270	  align-items: start;
   271	}
   272	.raw {
   273	  display: grid;
   274	  gap: 0.8rem;
   275	  min-width: 0;
   276	}
   277	.raw-field {
   278	  display: grid;
   279	  gap: 0.3rem;
   280	}
   281	.raw-name {
   282	  font-weight: 600;
   283	}
   284	.raw-text {
   285	  margin: 0;
   286	  min-height: 2.6rem;
   287	  padding: 0.5rem 0.65rem;
   288	  border: 1px dashed var(--line-strong);
   289	  border-radius: 8px;
   290	  color: var(--muted);
   291	  white-space: pre-wrap;
   292	  overflow-wrap: anywhere;
   293	  font-size: 0.9rem;
   294	}
   295	@media (max-width: 760px) {
   296	  .compose {
   297	    grid-template-columns: minmax(0, 1fr);
   298	  }
   299	}
   300	.actions {
   301	  display: flex;
   302	  flex-wrap: wrap;
   303	  gap: 0.8rem;
   304	  align-items: center;
   305	}
   306	.muted {
   307	  color: var(--muted);
   308	  margin: 0;
   309	}
   310	.discarded {
   311	  border: 1px solid var(--warn-line);
   312	  background: var(--warn-soft);
   313	  padding: 0.5rem 0.8rem;
   314	  border-radius: 6px;
   315	}
   316	.discarded p,
   317	.discarded ul {
   318	  margin: 0;
   319	}
   320	</style>
     1	<script setup lang="ts">
     2	import { computed, onBeforeUnmount, ref, watch } from 'vue'
     3	
     4	import { toApiError, type ApiError } from '../api/client'
     5	import type { ContentEnv, ContentTexts, ContentVersion } from '../api/types'
     6	import { setLabel } from '../i18n/tr'
     7	import { useCampaignStore } from '../stores/campaign'
     8	import { fieldLength, normalizeText, smsInfo } from '../text/count'
     9	import ErrorBanner from './ErrorBanner.vue'
    10	import LiveDraft from './LiveDraft.vue'
    11	
    12	// Edits the three texts (R11), or writes them from scratch when there is no
    13	// content yet (R25c: the model could not write it). The counters measure
    14	// like the server: the text as it is stored, the audience's longest values
    15	// and the SMS footer included, the body at least as written (Y4, shared
    16	// vectors); the server checks again on save.
    17	const props = withDefaults(
    18	  defineProps<{ saved: ContentVersion | null; env: ContentEnv | null; disabled?: boolean; keys?: string[]; missing?: string[] }>(),
    19	  { disabled: false, keys: () => ['tr'], missing: () => [] },
    20	)
    21	const store = useCampaignStore()
    22	
    23	// One draft per text set (D30): the Turkish one and, for a campaign that
    24	// also writes in English, the English one, each in its own tab.
    25	const empty = (): ContentTexts => ({ sms_text: '', email_subject: '', email_body: '' })
    26	const startOf = (k: string): ContentTexts => ({ ...((k === 'tr' ? props.saved?.content : props.saved?.variants?.[k]) ?? empty()) })
    27	const starts: Record<string, ContentTexts> = Object.fromEntries(props.keys.map((k) => [k, startOf(k)]))
    28	const drafts = ref<Record<string, ContentTexts>>(Object.fromEntries(props.keys.map((k) => [k, startOf(k)])))
    29	const active = ref(props.keys[0] ?? 'tr')
    30	const draft = computed(() => drafts.value[active.value] ?? drafts.value.tr ?? empty())
    31	const saving = ref(false)
    32	const error = ref<ApiError | null>(null)
    33	
    34	const langOf = (k: string) => k.replace(/_b$/, '')
    35	const varsOf = (k: string) => props.env?.variables_by_language?.[langOf(k)] ?? props.env?.variables ?? []
    36	const vars = computed(() => varsOf(active.value))
    37	// The fallback of the open set's language (D30).
    38	const firstNameFallback = computed(() => vars.value.find((v) => v.name === 'first_name')?.fallback ?? '')
    39	const footer = computed(() => props.env?.sms_footer ?? '')
    40	function lengthsOf(k: string) {
    41	  const t = drafts.value[k] ?? empty()
    42	  const v = varsOf(k)
    43	  return {
    44	    sms: fieldLength('sms_text', t.sms_text, props.env?.bounds.sms ?? {}, footer.value, v),
    45	    subject: fieldLength('email_subject', t.email_subject, props.env?.bounds.email ?? {}, '', v),
    46	    body: fieldLength('email_body', t.email_body, props.env?.bounds.email ?? {}, '', v),
    47	  }
    48	}
    49	const overOf = (k: string) => {
    50	  const l = lengthsOf(k)
    51	  return l.sms > 160 || l.subject > 80 || l.body > 5000
    52	}
    53	const changedOf = (k: string) => {
    54	  const a = drafts.value[k] ?? empty()
    55	  const b = starts[k] ?? empty()
    56	  return a.sms_text !== b.sms_text || a.email_subject !== b.email_subject || a.email_body !== b.email_body
    57	}
    58	const smsLen = computed(() => lengthsOf(active.value).sms)
    59	const subjectLen = computed(() => lengthsOf(active.value).subject)
    60	const bodyLen = computed(() => lengthsOf(active.value).body)
    61	// R8e: the parts of the SMS as it goes out, the footer on its own line.
    62	const sms = computed(() => {
    63	  const text = normalizeText('sms_text', draft.value.sms_text)
    64	  return smsInfo(footer.value === '' ? text : `${text}\n${footer.value}`)
    65	})
    66	const over = computed(() => props.keys.some(overOf))
    67	const changed = computed(() => props.keys.some(changedOf))
    68	// A set the campaign writes for may still be empty (written by hand later):
    69	// saving waits until every set has its three texts.
    70	const incomplete = computed(() =>
    71	  props.keys.length > 1 && props.keys.some((k) => {
    72	    const t = drafts.value[k] ?? empty()
    73	    return t.sms_text === '' && t.email_subject === '' && t.email_body === ''
    74	  }),
    75	)
    76	function tabLabel(k: string): string {
    77	  let s = setLabel(k, props.keys)
    78	  if (changedOf(k)) s += ' •'
    79	  if (props.missing.includes(k) && !changedOf(k)) s += ' · eksik'
    80	  return s
    81	}
    82	function undo() {
    83	  drafts.value = Object.fromEntries(props.keys.map((k) => [k, { ...(starts[k] ?? empty()) }]))
    84	}
    85	
    86	// R8d: what is left of each limit, or by how much it is exceeded.
    87	function remaining(length: number, limit: number): string {
    88	  return length <= limit ? `${limit - length} karakter kaldı` : `${limit} sınırını ${length - limit} karakter aşıyor`
    89	}
    90	
    91	// R8e in plain Turkish: how many SMS parts the operator sends; information
    92	// only, the limit stays 160 code points.
    93	// With a personal field the count is a minimum: a name with ş or ğ can
    94	// raise it. An empty SMS has no note.
    95	const smsNote = computed(() => {
    96	  if (draft.value.sms_text === '') return ''
    97	  const least = /\{\{/.test(draft.value.sms_text) ? 'en az ' : ''
    98	  return sms.value.encoding === 'gsm7'
    99	    ? `Operatörde ${least}${sms.value.parts} parça olarak gider${least ? '; Türkçe harfli adlar sayıyı artırabilir' : ''}.`
   100	    : `Türkçe harf ya da özel karakter içerdiği için operatörde ${least}${sms.value.parts} parça olarak gider (parça başına 70 karakter). Bilgi içindir; sınır yine 160 karakter.`
   101	})
   102	
   103	// Personal fields are added with a click at the cursor of the field last
   104	// used; the {{...}} form stays out of the way.
   105	const fieldNames: Record<string, string> = { first_name: 'Ad', last_name: 'Soyad', city: 'Şehir' }
   106	const known = computed(() => vars.value.map((v) => v.name))
   107	type Field = keyof ContentTexts
   108	const refs: Partial<Record<Field, HTMLInputElement | HTMLTextAreaElement>> = {}
   109	let lastField: Field = 'sms_text'
   110	function focused(f: Field) {
   111	  lastField = f
   112	}
   113	function bind(f: Field) {
   114	  return (el: unknown) => {
   115	    if (el) refs[f] = el as HTMLInputElement | HTMLTextAreaElement
   116	  }
   117	}
   118	function insert(name: string) {
   119	  const el = refs[lastField]
   120	  const token = `{{${name}}}`
   121	  const value = draft.value[lastField]
   122	  const at = el?.selectionStart ?? value.length
   123	  const end = el?.selectionEnd ?? at
   124	  draft.value[lastField] = value.slice(0, at) + token + value.slice(end)
   125	  if (el) {
   126	    el.value = draft.value[lastField]
   127	    el.focus()
   128	    el.setSelectionRange(at + token.length, at + token.length)
   129	  }
   130	}
   131	
   132	// Approval waits for unsaved edits (R8d): they would not be what is approved.
   133	watch(changed, (v) => {
   134	  store.contentDirty = v
   135	}, { immediate: true })
   136	onBeforeUnmount(() => {
   137	  store.contentDirty = false
   138	})
   139	
   140	async function save() {
   141	  saving.value = true
   142	  try {
   143	    const tr = drafts.value.tr ?? empty()
   144	    const others = props.keys.filter((k) => k !== 'tr')
   145	    await store.putContent(
   146	      others.length
   147	        ? { ...tr, variants: Object.fromEntries(others.map((k) => [k, drafts.value[k] ?? empty()])) }
   148	        : tr,
   149	    )
   150	    error.value = null
   151	  } catch (e) {
   152	    error.value = toApiError(e)
   153	  } finally {
   154	    saving.value = false
   155	  }
   156	}
   157	</script>
   158	
   159	<template>
   160	  <form
   161	    class="editor compose"
   162	    data-test="content-editor"
   163	    @submit.prevent="save"
   164	  >
   165	    <div
   166	      v-if="keys.length > 1"
   167	      class="tabs"
   168	      role="tablist"
   169	      aria-label="Metin setleri"
   170	    >
   171	      <button
   172	        v-for="k in keys"
   173	        :key="k"
   174	        type="button"
   175	        role="tab"
   176	        class="tab"
   177	        :class="{ on: active === k, bad: overOf(k) }"
   178	        :aria-selected="active === k ? 'true' : 'false'"
   179	        :data-test="`set-tab-${k}`"
   180	        @click="active = k"
   181	      >
   182	        {{ tabLabel(k) }}
   183	      </button>
   184	    </div>
   185	    <div class="fields">
   186	      <label class="field">
   187	        <span class="head">
   188	          <span class="name">SMS</span>
   189	          <small
   190	            class="remaining"
   191	            :class="{ over: smsLen > 160 }"
   192	            data-test="remaining-sms_text"
   193	          >{{ remaining(smsLen, 160) }}</small>
   194	          <span
   195	            class="count"
   196	            :class="{ over: smsLen > 160, near: smsLen <= 160 && smsLen > 160 * 0.9 }"
   197	            data-test="count-sms_text"
   198	          >{{ smsLen }} / 160</span>
   199	        </span>
   200	        <textarea
   201	          :ref="bind('sms_text')"
   202	          v-model="draft.sms_text"
   203	          rows="3"
   204	          :disabled="disabled || saving"
   205	          data-test="edit-sms_text"
   206	          @focus="focused('sms_text')"
   207	        />
   208	        <small
   209	          v-if="smsNote"
   210	          class="note"
   211	          data-test="sms-info"
   212	        >{{ smsNote }}</small>
   213	      </label>
   214	      <label class="field">
   215	        <span class="head">
   216	          <span class="name">E-posta konusu</span>
   217	          <small
   218	            class="remaining"
   219	            :class="{ over: subjectLen > 80 }"
   220	            data-test="remaining-email_subject"
   221	          >{{ remaining(subjectLen, 80) }}</small>
   222	          <span
   223	            class="count"
   224	            :class="{ over: subjectLen > 80, near: subjectLen <= 80 && subjectLen > 80 * 0.9 }"
   225	            data-test="count-email_subject"
   226	          >{{ subjectLen }} / 80</span>
   227	        </span>
   228	        <input
   229	          :ref="bind('email_subject')"
   230	          v-model="draft.email_subject"
   231	          :disabled="disabled || saving"
   232	          data-test="edit-email_subject"
   233	          @focus="focused('email_subject')"
   234	        >
   235	      </label>
   236	      <label class="field">
   237	        <span class="head">
   238	          <span class="name">E-posta gövdesi</span>
   239	          <small
   240	            class="remaining"
   241	            :class="{ over: bodyLen > 5000 }"
   242	            data-test="remaining-email_body"
   243	          >{{ remaining(bodyLen, 5000) }}</small>
   244	          <span
   245	            class="count"
   246	            :class="{ over: bodyLen > 5000, near: bodyLen <= 5000 && bodyLen > 5000 * 0.9 }"
   247	            data-test="count-email_body"
   248	          >{{ bodyLen }} / 5000</span>
   249	        </span>
   250	        <textarea
   251	          :ref="bind('email_body')"
   252	          v-model="draft.email_body"
   253	          rows="8"
   254	          :disabled="disabled || saving"
   255	          data-test="edit-email_body"
   256	          @focus="focused('email_body')"
   257	        />
   258	      </label>
   259	      <div
   260	        v-if="!disabled && !saving"
   261	        class="insert"
   262	        role="group"
   263	        aria-label="Kişisel alan ekle"
   264	      >
   265	        <span>Kişisel alan ekle:</span>
   266	        <button
   267	          v-for="v in known"
   268	          :key="v"
   269	          type="button"
   270	          class="chip"
   271	          :data-test="`insert-${v}`"
   272	          @mousedown.prevent
   273	          @click="insert(v)"
   274	        >
   275	          + {{ fieldNames[v] ?? v }}
   276	        </button>
   277	      </div>
   278	      <p class="note">
   279	        Sayaçlar kitledeki en uzun adla hesaplar; metin herkes için sınırın içinde kalır. Adı olmayan alıcıya "{{ firstNameFallback }}" yazılır.
   280	      </p>
   281	      <ErrorBanner :error="error" />
   282	      <div class="buttons">
   283	        <button
   284	          type="submit"
   285	          class="primary"
   286	          :disabled="disabled || saving || !changed || over || incomplete"
   287	          data-test="save-content"
   288	        >
   289	          Değişiklikleri kaydet
   290	        </button>
   291	        <button
   292	          v-if="changed && !disabled"
   293	          type="button"
   294	          class="quiet"
   295	          data-test="undo-content"
   296	          @click="undo"
   297	        >
   298	          Geri al
   299	        </button>
   300	      </div>
   301	    </div>
   302	    <LiveDraft
   303	      :draft="draft"
   304	      :footer="footer"
   305	      :known="known"
   306	    />
   307	  </form>
   308	</template>
   309	
   310	<style scoped>
   311	.tabs {
   312	  grid-column: 1 / -1;
   313	  display: flex;
   314	  gap: 0.3rem;
   315	  border-bottom: 1px solid var(--line);
   316	}
   317	.tab {
   318	  border: 0;
   319	  border-bottom: 2px solid transparent;
   320	  border-radius: 0;
   321	  background: none;
   322	  padding: 0.45rem 0.8rem;
   323	  color: var(--muted);
   324	}
   325	.tab.on {
   326	  color: var(--fg);
   327	  border-bottom-color: var(--accent);
   328	}
   329	.tab.bad {
   330	  color: var(--bad);
   331	}
   332	.editor {
   333	  display: grid;
   334	  grid-template-columns: minmax(0, 1fr) minmax(0, 0.85fr);
   335	  gap: 1.1rem;
   336	  align-items: start;
   337	}
   338	.fields {
   339	  display: grid;
   340	  gap: 0.8rem;
   341	  min-width: 0;
   342	}
   343	.buttons {
   344	  display: flex;
   345	  flex-wrap: wrap;
   346	  gap: 0.5rem;
   347	}
   348	@media (max-width: 760px) {
   349	  .editor {
   350	    grid-template-columns: minmax(0, 1fr);
   351	  }
   352	}
   353	.field {
   354	  display: grid;
   355	  gap: 0.3rem;
   356	}
   357	.head {
   358	  display: flex;
   359	  align-items: baseline;
   360	  gap: 0.6rem;
   361	}
   362	.name {
   363	  font-weight: 600;
   364	  flex: 1;
   365	}
   366	.remaining {
   367	  font-size: 0.8rem;
   368	  color: var(--muted);
   369	}
   370	.remaining.over {
   371	  color: var(--bad);
   372	  font-weight: 600;
   373	}
   374	.note {
   375	  margin: 0;
   376	  color: var(--muted);
   377	  font-size: 0.8rem;
   378	}
   379	.insert {
   380	  display: flex;
   381	  flex-wrap: wrap;
   382	  gap: 0.4rem;
   383	  align-items: center;
   384	  font-size: 0.85rem;
   385	  color: var(--muted);
   386	}
   387	.chip {
   388	  font-size: 0.8rem;
   389	  font-weight: 600;
   390	  padding: 0.15rem 0.55rem;
   391	  border-radius: 999px;
   392	  background: var(--accent-soft);
   393	  border-color: transparent;
   394	  color: var(--accent);
   395	}
   396	.count {
   397	  font-size: 0.75rem;
   398	  font-weight: 600;
   399	  padding: 0.05rem 0.5rem;
   400	  border-radius: 999px;
   401	  background: var(--ok-soft);
   402	  color: var(--ok);
   403	  font-variant-numeric: tabular-nums;
   404	}
   405	.count.near {
   406	  background: var(--warn-soft);
   407	  color: var(--warn);
   408	}
   409	.count.over {
   410	  background: var(--bad-soft);
   411	}
   412	.over {
   413	  color: var(--bad);
   414	  font-weight: 600;
   415	}
   416	textarea {
   417	  resize: vertical;
   418	}
   419	</style>
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && cat -n components/ApprovalPanel.vue | sed -n 1,200p; cat -n components/SendDialog.vue | sed -n 1,110p",
 "description": "Read ApprovalPanel and SendDialog"
}
```

#### Araç sonucu

```
     1	<script setup lang="ts">
     2	import { computed, ref } from 'vue'
     3	
     4	import { toApiError, type ApiError } from '../api/client'
     5	import type { ReadyWarning, Warning } from '../api/types'
     6	import { errorMessage, fieldMessageAt } from '../i18n/errors'
     7	import { contentWarningText, istanbulTime, warningText } from '../i18n/tr'
     8	import { useCampaignStore } from '../stores/campaign'
     9	import { countRunes, trimSpace } from '../text/count'
    10	import ErrorBanner from './ErrorBanner.vue'
    11	import SchedulePanel from './SchedulePanel.vue'
    12	import SendDialog from './SendDialog.vue'
    13	
    14	// Approval (R13): what blocks it, the warnings to accept one by one with a
    15	// reason (R12c, R13g), then the record and the send. Everything shown is
    16	// text (R30b).
    17	const props = withDefaults(defineProps<{ busy?: boolean }>(), { busy: false })
    18	const store = useCampaignStore()
    19	const acks = ref<string[]>([])
    20	const note = ref('')
    21	const approving = ref(false)
    22	const error = ref<ApiError | null>(null)
    23	
    24	const d = computed(() => store.detail)
    25	const readiness = computed(() => d.value?.readiness ?? null)
    26	const warnings = computed(() => readiness.value?.warnings ?? [])
    27	const blockers = computed(() => readiness.value?.blockers ?? [])
    28	const allAccepted = computed(() => warnings.value.every((w) => acks.value.includes(w.id)))
    29	const needsNote = computed(() => warnings.value.length > 0)
    30	// The reason is counted like every text: code points after NFC (Y4); the
    31	// browser's maxlength counts UTF-16 units and is not used.
    32	const noteMax = 500
    33	const noteLength = computed(() => countRunes(trimSpace(note.value)))
    34	const canApprove = computed(
    35	  () =>
    36	    readiness.value?.ready === true &&
    37	    allAccepted.value &&
    38	    (!needsNote.value || trimSpace(note.value) !== '') &&
    39	    noteLength.value <= noteMax &&
    40	    !store.contentDirty &&
    41	    !approving.value &&
    42	    !props.busy,
    43	)
    44	
    45	function text(w: ReadyWarning): string {
    46	  return w.source === 'segment' ? warningText(w as Warning) : contentWarningText(w as Warning)
    47	}
    48	
    49	async function approve() {
    50	  approving.value = true
    51	  try {
    52	    await store.approve(
    53	      warnings.value.map((w) => w.id),
    54	      trimSpace(note.value),
    55	    )
    56	    error.value = null
    57	  } catch (e) {
    58	    error.value = toApiError(e)
    59	  } finally {
    60	    approving.value = false
    61	  }
    62	}
    63	</script>
    64	
    65	<template>
    66	  <section
    67	    v-if="d"
    68	    class="card"
    69	    data-test="approval"
    70	  >
    71	    <h2>Onay</h2>
    72	    <template v-if="d.status === 'draft' && readiness">
    73	      <p
    74	        class="help"
    75	        data-test="approval-intro"
    76	      >
    77	        Onay, kaydedilmiş metni ve kitle kuralını kilitler. Sonra hemen gönderebilir ya da ileri bir saate planlayabilirsiniz.
    78	      </p>
    79	      <ul
    80	        v-if="blockers.length"
    81	        class="blockers"
    82	        role="list"
    83	        data-test="blockers"
    84	      >
    85	        <li
    86	          v-for="b in blockers"
    87	          :key="b.code"
    88	        >
    89	          {{ errorMessage(b.code, b.params) }}
    90	          <ul v-if="b.errors?.length">
    91	            <li
    92	              v-for="(e, i) in b.errors"
    93	              :key="i"
    94	            >
    95	              {{ fieldMessageAt(e.path, e.code, e.params) }}
    96	            </li>
    97	          </ul>
    98	        </li>
    99	      </ul>
   100	      <div
   101	        v-if="warnings.length"
   102	        class="acks"
   103	        data-test="ack-list"
   104	      >
   105	        <p>Onaylamadan önce her uyarıyı okuyup tek tek kabul edin:</p>
   106	        <label
   107	          v-for="w in warnings"
   108	          :key="w.id"
   109	        >
   110	          <input
   111	            v-model="acks"
   112	            type="checkbox"
   113	            :value="w.id"
   114	            :data-test="`ack-${w.code}`"
   115	          >
   116	          {{ text(w) }}
   117	        </label>
   118	        <label class="note">
   119	          Neden yine de onaylıyorsunuz? (zorunlu, onay kaydında saklanır)
   120	          <textarea
   121	            v-model="note"
   122	            rows="2"
   123	            data-test="approval-note"
   124	          />
   125	          <span
   126	            class="count"
   127	            :class="{ over: noteLength > noteMax }"
   128	            data-test="note-count"
   129	          >{{ noteLength }} / {{ noteMax }}</span>
   130	        </label>
   131	      </div>
   132	      <ErrorBanner :error="error" />
   133	      <div>
   134	        <button
   135	          type="button"
   136	          class="primary"
   137	          :disabled="!canApprove"
   138	          data-test="approve"
   139	          @click="approve"
   140	        >
   141	          Onayla
   142	        </button>
   143	      </div>
   144	      <p
   145	        v-if="store.contentDirty"
   146	        class="muted"
   147	        data-test="unsaved-content"
   148	      >
   149	        İçerikte kaydedilmemiş değişiklik var. Onaylamadan önce kaydedin; onay kaydedilmiş içeriği kilitler.
   150	      </p>
   151	    </template>
   152	    <div
   153	      v-else-if="(d.status === 'approved' || d.status === 'scheduled') && d.approval"
   154	      data-test="approved"
   155	    >
   156	      <p>
   157	        Onaylandı: {{ istanbulTime(d.approval.approved_at) }} (İstanbul saati) · {{ d.approval.approved_by }}
   158	      </p>
   159	      <ul v-if="d.approval.accepted_warnings.length">
   160	        <li
   161	          v-for="w in d.approval.accepted_warnings"
   162	          :key="w.id"
   163	        >
   164	          Kabul edildi: {{ text(w) }}
   165	        </li>
   166	      </ul>
   167	      <p v-if="d.approval.note">
   168	        Gerekçe: {{ d.approval.note }}
   169	      </p>
   170	      <p class="muted">
   171	        Metni ya da kitleyi değiştirirseniz onay kalkar; göndermek için yeniden onaylamanız gerekir.
   172	      </p>
   173	      <!-- R13: what goes out is the approved text; while the editor shows
   174	           another, unsaved one, the send waits. -->
   175	      <p
   176	        v-if="store.contentDirty"
   177	        class="muted"
   178	        data-test="unsaved-content"
   179	      >
   180	        İçerikte kaydedilmemiş değişiklik var. Gönderilecek olan onaylanan metindir: değişikliği kaydedin (onay kalkar) ya da geri alın.
   181	      </p>
   182	      <div class="choices">
   183	        <SendDialog
   184	          v-if="d.status === 'approved'"
   185	          :busy="props.busy || store.contentDirty"
   186	        />
   187	        <SchedulePanel :busy="props.busy" />
   188	      </div>
   189	    </div>
   190	  </section>
   191	</template>
   192	
   193	<style scoped>
   194	/* What still blocks approval: a to-do list, not an error. */
   195	.blockers {
   196	  list-style: none;
   197	  margin: 0;
   198	  padding: 0;
   199	  display: grid;
   200	  gap: 0.4rem;
     1	<script setup lang="ts">
     2	import { computed, nextTick, ref } from 'vue'
     3	
     4	import { toApiError, type ApiError } from '../api/client'
     5	import type { ChannelName } from '../api/types'
     6	import { channelLabels, istanbulShortTime } from '../i18n/tr'
     7	import { useCampaignStore } from '../stores/campaign'
     8	import { useMetaStore } from '../stores/meta'
     9	import ErrorBanner from './ErrorBanner.vue'
    10	
    11	// Approve and send are separate (Y17): "Gönder" asks once more, with the
    12	// number of people per approved channel; the send cannot be undone.
    13	const props = withDefaults(defineProps<{ busy?: boolean }>(), { busy: false })
    14	const store = useCampaignStore()
    15	const open = ref(false)
    16	const sending = ref(false)
    17	const error = ref<ApiError | null>(null)
    18	
    19	const rows = computed(() => {
    20	  const d = store.detail
    21	  const counts = d?.segment?.counts
    22	  const channels: ChannelName[] = d?.approval?.channels ?? d?.channels ?? []
    23	  return channels.map((ch) => ({ ch, n: counts ? counts[ch].reachable : 0 }))
    24	})
    25	
    26	const meta = useMetaStore()
    27	const asOf = computed(() => (store.detail?.segment ? istanbulShortTime(store.detail.segment.counts.as_of) : ''))
    28	const fmt = new Intl.NumberFormat('tr-TR')
    29	const total = computed(() => rows.value.reduce((n, r) => n + r.n, 0))
    30	// Channels go out side by side at the rate limit, so the longest channel
    31	// sets the time; retries can add to it.
    32	const duration = computed(() => {
    33	  const rate = meta.meta?.send_rate_per_second ?? 90
    34	  const s = Math.ceil(Math.max(0, ...rows.value.map((r) => r.n)) / rate)
    35	  return s < 60 ? `yaklaşık ${Math.max(1, s)} sn` : `yaklaşık ${Math.ceil(s / 60)} dk`
    36	})
    37	
    38	// The confirm button takes the focus when the question opens, so a keyboard
    39	// user is not left on the disabled "Gönder" (review #13).
    40	const confirmButton = ref<HTMLButtonElement | null>(null)
    41	async function ask() {
    42	  open.value = true
    43	  await nextTick()
    44	  confirmButton.value?.focus()
    45	}
    46	
    47	async function send() {
    48	  sending.value = true
    49	  try {
    50	    await store.send()
    51	    error.value = null
    52	    open.value = false
    53	  } catch (e) {
    54	    error.value = toApiError(e)
    55	  } finally {
    56	    sending.value = false
    57	  }
    58	}
    59	</script>
    60	
    61	<template>
    62	  <div class="send">
    63	    <button
    64	      type="button"
    65	      class="primary"
    66	      :disabled="props.busy || sending || open"
    67	      data-test="open-send"
    68	      @click="ask"
    69	    >
    70	      Şimdi gönder
    71	    </button>
    72	    <div
    73	      v-if="open"
    74	      class="dialog"
    75	      data-test="send-dialog"
    76	    >
    77	      <p><strong>Gönderim başlasın mı?</strong> {{ asOf ? `${asOf} sayımına göre` : 'Kitle sayımına göre' }}:</p>
    78	      <ul>
    79	        <li
    80	          v-for="r in rows"
    81	          :key="r.ch"
    82	        >
    83	          {{ channelLabels[r.ch] }}: {{ fmt.format(r.n) }} kişi
    84	        </li>
    85	      </ul>
    86	      <p class="num">
    87	        Toplam {{ fmt.format(total) }} mesaj; {{ duration }} sürer.
    88	      </p>
    89	      <p
    90	        v-if="store.detail?.ab_test"
    91	        data-test="send-ab"
    92	      >
    93	        A/B testi açık: her dildeki kitle ikiye bölünür, her kişi hep aynı metni alır.
    94	      </p>
    95	      <p class="muted">
    96	        Gönderim başlayınca geri alınamaz ve kampanya düzenlenemez. İzni o ana kadar kalkan kişiler atlanır.
    97	      </p>
    98	      <ErrorBanner
    99	        :error="error"
   100	        retry
   101	        @retry="send"
   102	      />
   103	      <div class="actions">
   104	        <button
   105	          ref="confirmButton"
   106	          type="button"
   107	          class="primary"
   108	          :disabled="sending"
   109	          data-test="confirm-send"
   110	          @click="send"
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && cat -n components/SchedulePanel.vue | sed -n 1,160p",
 "description": "Read SchedulePanel"
}
```

#### Araç sonucu

```
     1	<script setup lang="ts">
     2	import { computed, onUnmounted, ref } from 'vue'
     3	
     4	import { toApiError, type ApiError } from '../api/client'
     5	import type { ChannelName } from '../api/types'
     6	import { channelLabels, fromIstanbulInput, istanbulInputValue, istanbulTime, scheduleFailureText } from '../i18n/tr'
     7	import { useCampaignStore } from '../stores/campaign'
     8	import ErrorBanner from './ErrorBanner.vue'
     9	
    10	// Scheduled send (D28): an approved campaign is planned for a later moment
    11	// instead of being sent at once, and cancelled until then. Times are Istanbul
    12	// time whatever the browser's zone. The audience is decided when the send
    13	// starts; the numbers here are only an estimate.
    14	const props = withDefaults(defineProps<{ busy?: boolean }>(), { busy: false })
    15	const store = useCampaignStore()
    16	const d = computed(() => store.detail)
    17	const plan = computed(() => d.value?.schedule ?? null)
    18	const channels = computed<ChannelName[]>(() => d.value?.approval?.channels ?? [])
    19	
    20	const open = ref(false)
    21	const when = ref('')
    22	const saving = ref(false)
    23	const error = ref<ApiError | null>(null)
    24	
    25	// A clock for the page: the form's bounds stay current while it is open,
    26	// and a plan whose moment has come is followed into its send (the page
    27	// re-reads the campaign until the worker has started it).
    28	const now = ref(Date.now())
    29	const tick = setInterval(() => {
    30	  now.value = Date.now()
    31	  if (d.value?.status === 'scheduled' && plan.value && now.value >= Date.parse(plan.value.send_at)) {
    32	    void store.refresh()
    33	  }
    34	}, 5_000)
    35	onUnmounted(() => clearInterval(tick))
    36	
    37	// A generation running in this or another tab: its result would undo the
    38	// approval, so planning waits (the server refuses it too).
    39	const generating = computed(() => store.generating || d.value?.generation.in_progress === true)
    40	
    41	// The earliest and latest moments the server takes: a minute ahead, at most
    42	// 30 days ahead (the server checks the same on its clock).
    43	const min = computed(() => istanbulInputValue(new Date(now.value + 60_000)))
    44	const max = computed(() => istanbulInputValue(new Date(now.value + 30 * 24 * 3600_000)))
    45	const problem = computed(() => {
    46	  if (when.value === '') return ''
    47	  if (when.value < min.value) return 'Seçilen an geçmişte ya da bir dakikadan yakın; daha ileri bir saat seçin.'
    48	  if (when.value > max.value) return 'En fazla 30 gün sonrası planlanabilir.'
    49	  return ''
    50	})
    51	
    52	function reach(ch: ChannelName): number {
    53	  return d.value?.segment?.counts[ch].reachable ?? 0
    54	}
    55	const estimateNow = computed(() => channels.value.map((ch) => `${channelLabels[ch]} ${reach(ch)}`).join(' · '))
    56	const estimatePlanned = computed(() =>
    57	  channels.value.map((ch) => `${channelLabels[ch]} ${plan.value?.estimate[ch] ?? 0}`).join(' · '),
    58	)
    59	
    60	function openForm() {
    61	  when.value = ''
    62	  error.value = null
    63	  open.value = true
    64	}
    65	
    66	async function confirm() {
    67	  if (saving.value || problem.value || when.value === '') return
    68	  saving.value = true
    69	  error.value = null
    70	  try {
    71	    await store.schedule(fromIstanbulInput(when.value))
    72	    open.value = false
    73	  } catch (e) {
    74	    error.value = toApiError(e)
    75	  } finally {
    76	    saving.value = false
    77	  }
    78	}
    79	
    80	async function cancel() {
    81	  if (saving.value) return
    82	  saving.value = true
    83	  error.value = null
    84	  try {
    85	    await store.unschedule()
    86	  } catch (e) {
    87	    error.value = toApiError(e)
    88	    // The plan changed or started meanwhile: show it as it is now.
    89	    if (error.value.status === 409) await store.refresh()
    90	  } finally {
    91	    saving.value = false
    92	  }
    93	}
    94	</script>
    95	
    96	<template>
    97	  <div
    98	    v-if="d"
    99	    class="schedule"
   100	  >
   101	    <p
   102	      v-if="d.status === 'approved' && plan?.failure"
   103	      class="failure"
   104	      data-test="schedule-failure"
   105	    >
   106	      {{ scheduleFailureText[plan.failure] }}
   107	    </p>
   108	    <template v-if="d.status === 'scheduled' && plan">
   109	      <p data-test="schedule-info">
   110	        Gönderim planlandı: <strong>{{ istanbulTime(plan.send_at) }}</strong> (İstanbul saati).
   111	        Tahmini kitle, planlandığı andaki verilerle: {{ estimatePlanned }}. Gönderim başladığında kitle o anki verilerle
   112	        yeniden belirlenir.
   113	      </p>
   114	      <div>
   115	        <button
   116	          type="button"
   117	          :disabled="saving || props.busy"
   118	          data-test="cancel-schedule"
   119	          @click="cancel"
   120	        >
   121	          Planı iptal et
   122	        </button>
   123	      </div>
   124	    </template>
   125	    <template v-else-if="d.status === 'approved'">
   126	      <div v-if="!open">
   127	        <button
   128	          type="button"
   129	          :disabled="props.busy || store.contentDirty || generating"
   130	          data-test="open-schedule"
   131	          @click="openForm"
   132	        >
   133	          İleri bir zamana planla
   134	        </button>
   135	      </div>
   136	      <div
   137	        v-else
   138	        class="form"
   139	        data-test="schedule-form"
   140	      >
   141	        <label>
   142	          Gönderim zamanı (İstanbul saati)
   143	          <input
   144	            v-model="when"
   145	            type="datetime-local"
   146	            :min="min"
   147	            :max="max"
   148	            data-test="schedule-at"
   149	          >
   150	        </label>
   151	        <p
   152	          class="muted"
   153	          data-test="schedule-estimate"
   154	        >
   155	          Tahmini kitle (şu an): {{ estimateNow }}. Gönderim başladığında kitle o anki verilerle yeniden belirlenir: bu arada
   156	          satın alan ya da izni kalkan kişiye gitmez.
   157	        </p>
   158	        <p
   159	          v-if="problem"
   160	          class="problem"
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && sed -n 160,223p components/SchedulePanel.vue | grep -n \"button\\|click\\|disabled\" ; cat -n components/SendDashboard.vue | sed -n 1,330p",
 "description": "Read SendDashboard script and template"
}
```

#### Araç sonucu

```
7:          <button
9:            type="button"
10:            :disabled="saving || props.busy || generating || when === '' || problem !== ''"
12:            @click="confirm"
15:          </button>
16:          <button
17:            type="button"
18:            :disabled="saving"
19:            @click="open = false"
22:          </button>
     1	<script setup lang="ts">
     2	import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
     3	
     4	import { watchCampaign, type LiveState } from '../api/live'
     5	import type { ChannelName, Snapshot } from '../api/types'
     6	import { channelLabels, excludedLabels, failureLabels, istanbulClockTime, setLabel, statusLabels } from '../i18n/tr'
     7	import { useCampaignStore } from '../stores/campaign'
     8	import { dashboardRows } from '../stores/dashboard'
     9	import { useMetaStore } from '../stores/meta'
    10	
    11	// The live send (R20): every number comes from one snapshot, so the rows add
    12	// up (R20c); the two rates sit next to the limit: requests per second count
    13	// every provider request, retries included, which is what the limit governs;
    14	// sent per second counts acceptances (D24). Right after the send the worker
    15	// is still creating the messages: the counters wait for them (R14a). The
    16	// connection comes back by itself (R20d).
    17	const store = useCampaignStore()
    18	const meta = useMetaStore()
    19	const snap = ref<Snapshot | null>(null)
    20	const state = ref<LiveState | 'connecting'>('connecting')
    21	let stop: () => void = () => {}
    22	
    23	onMounted(() => {
    24	  const id = store.detail?.id
    25	  if (!id) return
    26	  stop = watchCampaign(
    27	    id,
    28	    (s) => {
    29	      snap.value = s
    30	      remember(s)
    31	      if (store.detail && s.status !== store.detail.status) void store.refresh()
    32	    },
    33	    (s) => {
    34	      state.value = s
    35	    },
    36	  )
    37	})
    38	onBeforeUnmount(() => stop())
    39	
    40	const rows = computed(() => (snap.value ? dashboardRows(snap.value) : []))
    41	const fmt = new Intl.NumberFormat('tr-TR')
    42	
    43	// D29: the requests per second of each channel over the last minute of
    44	// snapshots, drawn against the limit. The history lives in the page only;
    45	// a reload starts it again.
    46	const span = 60
    47	const history = ref<Record<ChannelName, number[]>>({ sms: [], email: [] })
    48	function remember(s: Snapshot) {
    49	  if (s.expanding) return
    50	  for (const ch of ['sms', 'email'] as const) {
    51	    const c = s.channels[ch]
    52	    if (!c) continue
    53	    history.value[ch] = [...history.value[ch], c.requests_per_s].slice(-span)
    54	  }
    55	}
    56	const chart = { w: 300, h: 72, top: 8 }
    57	// The scale always holds the highest value seen: a rate above the limit is
    58	// drawn where it is, not clipped to the top (review #14).
    59	const scale = computed(() => Math.max(limit.value * 1.15, ...Object.values(history.value).flat().map((v) => v * 1.05), 1))
    60	function y(v: number): number {
    61	  return chart.h - (Math.min(v, scale.value) / scale.value) * (chart.h - chart.top)
    62	}
    63	function line(ch: ChannelName): string {
    64	  const h = history.value[ch]
    65	  if (!h.length) return ''
    66	  const step = chart.w / (span - 1)
    67	  const x0 = (span - h.length) * step
    68	  return 'M' + h.map((v, i) => `${(x0 + i * step).toFixed(1)},${y(v).toFixed(1)}`).join(' L')
    69	}
    70	function area(ch: ChannelName): string {
    71	  const l = line(ch)
    72	  if (!l) return ''
    73	  const n = history.value[ch].length
    74	  const step = chart.w / (span - 1)
    75	  return `${l} L${chart.w},${chart.h} L${((span - n) * step).toFixed(1)},${chart.h} Z`
    76	}
    77	const cards = computed(() =>
    78	  (['sms', 'email'] as const).flatMap((ch) => {
    79	    const c = snap.value?.channels[ch]
    80	    if (!c) return []
    81	    const done = c.sent + c.failed + c.skipped
    82	    return [{ ch, c, percent: c.total ? Math.floor((done / c.total) * 100) : 0, peak: Math.max(0, ...history.value[ch]) }]
    83	  }),
    84	)
    85	// D30: the counters of each text set, in set order.
    86	const variantRows = computed(() => {
    87	  const v = snap.value?.variants
    88	  if (!v) return []
    89	  const keys = ['tr', 'tr_b', 'en', 'en_b'].filter((k) => v[k])
    90	  // The share of an arm within its language: A and B of Turkish add up to
    91	  // 100, and so do A and B of English (R53).
    92	  const langTotal = (k: string) => {
    93	    const lang = k.replace(/_b$/, '')
    94	    return (v[lang]?.total ?? 0) + (v[`${lang}_b`]?.total ?? 0)
    95	  }
    96	  return keys.map((k) => {
    97	    const c = v[k]!
    98	    const t = langTotal(k)
    99	    return { key: k, label: setLabel(k, keys), c, share: t ? Math.round((c.total / t) * 100) : 0 }
   100	  })
   101	})
   102	const share = (n: number) => `${snap.value?.totals.total ? (n / snap.value.totals.total) * 100 : 0}%`
   103	
   104	// D28: a scheduled send shows when it was planned and when it started; a
   105	// start later than planned (the system was down) says by how much.
   106	const planned = computed(() => {
   107	  const plan = store.detail?.schedule
   108	  const started = store.detail?.send_started_at
   109	  if (!plan || !started) return null
   110	  const late = Math.round((new Date(started).getTime() - new Date(plan.send_at).getTime()) / 60_000)
   111	  return { at: istanbulClockTime(plan.send_at), started: istanbulClockTime(started), late }
   112	})
   113	const limit = computed(() => meta.meta?.send_rate_per_second ?? 90)
   114	const finished = computed(() => snap.value?.status === 'completed' || snap.value?.status === 'completed_with_failures')
   115	const throttled = computed(() => Object.values(snap.value?.channels ?? {}).reduce((n, c) => n + (c?.throttled ?? 0), 0))
   116	const percent = computed(() => Math.floor((snap.value?.progress ?? 0) * 100))
   117	
   118	function label(name: string): string {
   119	  return name === 'total' ? 'Toplam' : (channelLabels[name] ?? name)
   120	}
   121	
   122	function rate(n: number): string {
   123	  return n.toFixed(1)
   124	}
   125	</script>
   126	
   127	<template>
   128	  <section
   129	    class="dash"
   130	    data-test="dashboard"
   131	  >
   132	    <div class="card hero">
   133	      <div class="top">
   134	        <div>
   135	          <div class="eyebrow">
   136	            Gönderildi
   137	          </div>
   138	          <div
   139	            class="big num"
   140	            data-test="sent-total"
   141	          >
   142	            {{ fmt.format(snap?.totals.sent ?? 0) }}
   143	            <small>/ {{ fmt.format(snap?.totals.total ?? 0) }} mesaj</small>
   144	          </div>
   145	        </div>
   146	        <div v-if="snap && !snap.expanding">
   147	          <div class="eyebrow">
   148	            İlerleme
   149	          </div>
   150	          <div class="mid num">
   151	            %{{ percent }}
   152	          </div>
   153	        </div>
   154	        <span class="spacer" />
   155	        <span
   156	          v-if="finished && snap"
   157	          class="conn finished"
   158	          :class="snap.status"
   159	          data-test="finished"
   160	        >{{ statusLabels[snap.status] }}</span>
   161	        <span
   162	          v-else
   163	          class="conn"
   164	          :class="state"
   165	          data-test="connection"
   166	        >
   167	          {{ state === 'live' ? 'Canlı' : state === 'reconnecting' ? 'Bağlantı koptu, yeniden bağlanıyor…' : 'Bağlanıyor…' }}
   168	        </span>
   169	      </div>
   170	      <p
   171	        v-if="planned"
   172	        class="muted"
   173	        data-test="schedule-delay"
   174	      >
   175	        Planlanan: {{ planned.at }} (İstanbul saati) · başladı: {{ planned.started }}
   176	        <template v-if="planned.late >= 1">
   177	          · {{ planned.late }} dk gecikme (sistem o sırada çalışmıyordu)
   178	        </template>
   179	      </p>
   180	      <p
   181	        v-if="snap?.expanding"
   182	        class="muted"
   183	        data-test="expanding"
   184	      >
   185	        Mesajlar kuyruğa alınıyor…
   186	      </p>
   187	      <template v-if="snap && !snap.expanding">
   188	        <div
   189	          class="stack"
   190	          aria-hidden="true"
   191	        >
   192	          <span
   193	            class="sent"
   194	            :style="{ width: share(snap.totals.sent) }"
   195	          />
   196	          <span
   197	            class="skipped"
   198	            :style="{ width: share(snap.totals.skipped) }"
   199	          />
   200	          <span
   201	            class="retry"
   202	            :style="{ width: share(snap.totals.retry) }"
   203	          />
   204	          <span
   205	            class="failed"
   206	            :style="{ width: share(snap.totals.failed) }"
   207	          />
   208	        </div>
   209	        <progress
   210	          class="sr"
   211	          aria-label="Gönderim ilerlemesi"
   212	          :value="snap.progress"
   213	          max="1"
   214	          data-test="progress"
   215	        />
   216	        <div class="legend">
   217	          <span><i class="sent" />Gönderildi</span>
   218	          <span><i class="skipped" />Atlandı</span>
   219	          <span><i class="retry" />Tekrar denenecek</span>
   220	          <span><i class="failed" />Başarısız</span>
   221	          <span><i />Sırada</span>
   222	        </div>
   223	      </template>
   224	    </div>
   225	
   226	    <div
   227	      v-if="snap && !snap.expanding"
   228	      class="chans"
   229	    >
   230	      <section
   231	        v-for="k in cards"
   232	        :key="k.ch"
   233	        class="card chan"
   234	        :data-test="`channel-card-${k.ch}`"
   235	      >
   236	        <header>
   237	          <span
   238	            class="dot"
   239	            :class="k.ch"
   240	          />
   241	          <h3>{{ channelLabels[k.ch] }}</h3>
   242	          <span class="spacer" />
   243	          <span class="muted num">%{{ k.percent }}</span>
   244	        </header>
   245	        <div class="tiles num">
   246	          <div class="tile">
   247	            <small>Gönderildi</small><strong>{{ fmt.format(k.c.sent) }}</strong>
   248	          </div>
   249	          <div class="tile">
   250	            <small>Sırada</small><strong>{{ fmt.format(k.c.pending + k.c.in_flight) }}</strong>
   251	          </div>
   252	          <div class="tile warn">
   253	            <small>Tekrar denenecek</small><strong>{{ fmt.format(k.c.retry) }}</strong>
   254	          </div>
   255	          <div class="tile bad">
   256	            <small>Başarısız</small><strong>{{ fmt.format(k.c.failed) }}</strong>
   257	          </div>
   258	          <div
   259	            class="tile"
   260	            title="İzni gönderim sırasında kalkan ya da adresi geçersiz çıkan kişiler"
   261	          >
   262	            <small>Atlandı</small><strong data-test="card-skipped">{{ fmt.format(k.c.skipped) }}</strong>
   263	          </div>
   264	        </div>
   265	        <svg
   266	          class="spark"
   267	          :viewBox="`0 0 ${chart.w} ${chart.h}`"
   268	          preserveAspectRatio="none"
   269	          role="img"
   270	          :aria-label="`${channelLabels[k.ch]}: saniyelik istek, sınır ${limit}`"
   271	        >
   272	          <line
   273	            x1="0"
   274	            :x2="chart.w"
   275	            :y1="y(limit)"
   276	            :y2="y(limit)"
   277	            class="limit"
   278	            data-test="rate-limit"
   279	          />
   280	          <path
   281	            :d="area(k.ch)"
   282	            class="area"
   283	            :class="k.ch"
   284	          />
   285	          <path
   286	            :d="line(k.ch)"
   287	            class="line"
   288	            :class="k.ch"
   289	            data-test="rate-line"
   290	          />
   291	        </svg>
   292	        <p class="muted num">
   293	          Şu an {{ rate(k.c.requests_per_s) }} istek/sn · tepe {{ rate(k.peak) }} · sınır {{ limit }}/sn
   294	        </p>
   295	      </section>
   296	    </div>
   297	
   298	    <!-- D30, R53: each text set counted on its own. -->
   299	    <section
   300	      v-if="snap && !snap.expanding && variantRows.length"
   301	      class="card"
   302	      data-test="variants"
   303	    >
   304	      <div class="card-head">
   305	        <h2>Metin setleri</h2>
   306	      </div>
   307	      <div class="table-wrap">
   308	        <table>
   309	          <thead>
   310	            <tr>
   311	              <th>Set</th>
   312	              <th>Toplam</th>
   313	              <th>Gönderildi</th>
   314	              <th>Başarısız</th>
   315	              <th>Atlandı</th>
   316	              <th>Dildeki pay</th>
   317	            </tr>
   318	          </thead>
   319	          <tbody>
   320	            <tr
   321	              v-for="r in variantRows"
   322	              :key="r.key"
   323	            >
   324	              <td>{{ r.label }}</td>
   325	              <td>{{ fmt.format(r.c.total) }}</td>
   326	              <td>{{ fmt.format(r.c.sent) }}</td>
   327	              <td>{{ fmt.format(r.c.failed) }}</td>
   328	              <td>{{ fmt.format(r.c.skipped) }}</td>
   329	              <td>%{{ r.share }}</td>
   330	            </tr>
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && ls api live; grep -n \"completed\\|return\\|terminal\\|final\" live/*.go | grep -v _test | head -40",
 "description": "Check whether live stream closes on completion"
}
```

#### Araç sonucu

```
api:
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

live:
live.go
live_test.go
rates_test.go
live/live.go:84:	return string(b)
live/live.go:119:// Read returns the current snapshot of a campaign (Seq 0).
live/live.go:123:		return Snapshot{}, fmt.Errorf("read snapshot: %w", err)
live/live.go:139:			return Snapshot{}, fmt.Errorf("scan snapshot: %w", err)
live/live.go:175:		return Snapshot{}, fmt.Errorf("read snapshot: %w", err)
live/live.go:178:		return Snapshot{}, apperr.New(apperr.NotFound, "campaign not found")
live/live.go:188:	return s, nil
live/live.go:210:// NewHub returns a hub polling every interval (500 ms in production).
live/live.go:212:	return &Hub{db: db, interval: interval, log: log, feeds: map[string]*feed{}}
live/live.go:215:// Subscribe returns a channel that receives the campaign's snapshots: the
live/live.go:234:	return ch, func() {
live/live.go:252:			return
live/live.go:265:		return
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && sed -n 195,300p live/live.go; grep -n \"events\\|Subscribe\" api/campaigns.go | head",
 "description": "Read hub subscription logic"
}
```

#### Araç sonucu

```
	interval time.Duration
	log      *slog.Logger

	mu    sync.Mutex
	feeds map[string]*feed
}

type feed struct {
	subs map[chan Snapshot]struct{}
	last *Snapshot
	key  string
	seq  int64
	stop context.CancelFunc
}

// NewHub returns a hub polling every interval (500 ms in production).
func NewHub(db Querier, interval time.Duration, log *slog.Logger) *Hub {
	return &Hub{db: db, interval: interval, log: log, feeds: map[string]*feed{}}
}

// Subscribe returns a channel that receives the campaign's snapshots: the
// latest one at once (if known), then each change. A slow subscriber only
// ever misses intermediate snapshots, never the latest. Call cancel to stop.
func (h *Hub) Subscribe(campaignID string) (<-chan Snapshot, func()) {
	ch := make(chan Snapshot, 1)
	h.mu.Lock()
	f, ok := h.feeds[campaignID]
	if !ok {
		ctx, stop := context.WithCancel(context.Background())
		f = &feed{subs: map[chan Snapshot]struct{}{}, stop: stop}
		h.feeds[campaignID] = f
		go h.poll(ctx, campaignID, f)
	}
	f.subs[ch] = struct{}{}
	if f.last != nil {
		ch <- *f.last
	}
	h.mu.Unlock()

	return ch, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(f.subs, ch)
		if len(f.subs) == 0 && h.feeds[campaignID] == f {
			f.stop()
			delete(h.feeds, campaignID)
		}
	}
}

func (h *Hub) poll(ctx context.Context, campaignID string, f *feed) {
	t := time.NewTicker(h.interval)
	defer t.Stop()
	for {
		h.once(ctx, campaignID, f)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func (h *Hub) once(ctx context.Context, campaignID string, f *feed) {
	s, err := Read(ctx, h.db, campaignID)
	if err != nil {
		var ae *apperr.Error
		if !errors.As(err, &ae) && ctx.Err() == nil {
			h.log.Warn("snapshot poll failed", "campaign_id", campaignID, "error", err.Error())
		}
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if k := s.key(); k != f.key {
		f.seq++
		s.Seq = f.seq
		f.key = k
		f.last = &s
		for sub := range f.subs {
			select { // keep only the latest snapshot in the buffer
			case <-sub:
			default:
			}
			sub <- s
		}
	}
}
371:// events streams the campaign snapshots (R21b): the current one at once, then
373:func (a *API) events(w http.ResponseWriter, r *http.Request) {
394:	snaps, stop := a.hub.Subscribe(id)
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && sed -n 1,140p components/CampaignSummary.vue; sed -n 1,90p components/StepRail.vue",
 "description": "Read CampaignSummary and StepRail scripts"
}
```

#### Araç sonucu

```
<script setup lang="ts">
import { computed } from 'vue'

import type { CampaignDetail } from '../api/types'
import { channelLabels, istanbulShortTime, istanbulTime, setKeys, setLabel } from '../i18n/tr'

// The side column (D29): what goes out (reach per channel, total messages),
// where the campaign stands and the one thing to do next, as a link to the
// step that does it. It only reads the campaign; every action stays in its
// step.
// compact: only the next step, for a narrow screen where the column is
// hidden (under the step rail).
const props = withDefaults(defineProps<{ campaign: CampaignDetail; dirty: boolean; working?: boolean; compact?: boolean }>(), {
  working: false,
  compact: false,
})
const fmt = new Intl.NumberFormat('tr-TR')

const channels = computed(() => props.campaign.approval?.channels ?? props.campaign.channels)
const reach = computed(() =>
  channels.value.map((ch) => ({ ch, n: props.campaign.segment?.counts[ch].reachable ?? null })),
)
const total = computed(() => reach.value.reduce((n, r) => n + (r.n ?? 0), 0))
const blockers = computed(() => (props.campaign.readiness?.blockers ?? []).map((b) => b.code))
const warnings = computed(() => props.campaign.readiness?.warnings.length ?? 0)

type Check = { text: string; state: 'ok' | 'todo' | 'warn' }
const checks = computed<Check[]>(() => {
  const c = props.campaign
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

// The next step: a short instruction and the panel that does it.
const next = computed<{ text: string; target: string; ready: boolean }>(() => {
  const c = props.campaign
  if (c.status === 'scheduled') return { text: 'Planı görün ya da iptal edin', target: '#step-approval', ready: true }
  if (c.status === 'approved') return { text: 'Gönderin ya da ileri bir saate planlayın', target: '#step-approval', ready: true }
  if (props.working || blockers.value.includes('GENERATION_IN_PROGRESS')) return { text: 'Model çalışıyor; bitmesini bekleyin', target: '#step-content', ready: false }
  if (!c.segment) return { text: 'Kitleyi çıkar', target: '#step-audience', ready: true }
  if (blockers.value.includes('AUDIENCE_EMPTY')) return { text: 'Kitleyi genişletin: kimseye gitmiyor', target: '#step-audience', ready: true }
  if (!c.content) return { text: 'İçeriği üret ya da yaz', target: '#step-content', ready: true }
  if (props.dirty) return { text: 'İçerikteki değişiklikleri kaydedin', target: '#step-content', ready: true }
  if (blockers.value.includes('CONTENT_SETS_INCOMPLETE')) return { text: 'Eksik metni yazın ya da içeriği yeniden üretin', target: '#step-content', ready: true }
  if (blockers.value.length) return { text: 'Metni sınırların içine getirin', target: '#step-content', ready: true }
  if (warnings.value) return { text: `Onayla: önce ${warnings.value} uyarıyı kabul edin`, target: '#step-approval', ready: true }
  return { text: 'Onayla', target: '#step-approval', ready: true }
})
</script>

<template>
  <p
    v-if="compact"
    class="compact"
    data-test="next-step-compact"
  >
    <span class="eyebrow-in">Sıradaki adım</span>
    <a
      v-if="next.ready"
      :href="next.target"
    >{{ next.text }}</a>
    <span v-else>{{ next.text }}</span>
  </p>
  <aside
    v-else
    class="summary"
    data-test="summary"
  >
    <section class="box">
      <h3>Gidecek olan</h3>
      <dl class="kv num">
        <template
          v-for="r in reach"
          :key="r.ch"
        >
          <dt>{{ channelLabels[r.ch] }}</dt>
          <dd>{{ r.n === null ? '—' : `${fmt.format(r.n)} kişi` }}</dd>
        </template>
        <dt>Toplam mesaj</dt>
        <dd>{{ campaign.segment ? fmt.format(total) : '—' }}</dd>
      </dl>
      <p
        v-if="campaign.segment"
        class="muted"
        :title="istanbulTime(campaign.segment.counts.as_of)"
      >
        {{ istanbulShortTime(campaign.segment.counts.as_of) }} itibarıyla. Kesin kitle gönderim anında belirlenir.
      </p>
      <p
        v-else
        class="muted"
      >
        Kitle çıkarılınca kanal başına kaç kişiye gideceği burada görünür.
      </p>
    </section>

    <section class="box">
      <h3>Durum</h3>
      <ul
        v-if="campaign.status === 'draft'"
        class="checks"
        role="list"
        data-test="summary-blockers"
      >
        <li
          v-for="c in checks"
          :key="c.text"
          :class="c.state"
        >
          {{ c.text }}
        </li>
      </ul>
      <p
        v-else-if="campaign.status === 'scheduled' && campaign.schedule"
        class="muted"
      >
        Onaylandı ve {{ istanbulTime(campaign.schedule.send_at) }} (İstanbul saati) için planlandı. Plan iptal edilene kadar düzenlenemez.
      </p>
      <p
        v-else
        class="muted"
      >
        Onaylandı: metin ve kitle kuralı kilitli. Bir düzenleme onayı kaldırır.
      </p>
      <a
        v-if="next.ready"
        class="button primary next"
        :href="next.target"
<script setup lang="ts">
import { computed } from 'vue'

import type { CampaignDetail } from '../api/types'
import { istanbulShortTime } from '../i18n/tr'

// Where the campaign is (D29): Brief → Kitle → İçerik → Onay → Gönderim.
// A step is done, the one to work on, open or locked; each links to its
// panel. Derived from the campaign alone, so it is never out of date.
const props = defineProps<{ campaign: CampaignDetail }>()

type State = 'done' | 'now' | 'open' | 'locked'
interface Step {
  key: string
  label: string
  note: string
  state: State
  /** The panel it links to; none when that panel is not on the page. */
  target: string | null
}

const fmt = new Intl.NumberFormat('tr-TR')

const steps = computed<Step[]>(() => {
  const c = props.campaign
  const started = ['sending', 'completed', 'completed_with_failures'].includes(c.status)
  const approved = c.status === 'approved' || c.status === 'scheduled' || started
  const reach = c.segment
    ? c.channels.map((ch) => `${fmt.format(c.segment?.counts[ch].reachable ?? 0)} ${ch === 'sms' ? 'SMS' : 'e-posta'}`).join(' · ')
    : 'Henüz çıkarılmadı'
  const warnings = c.readiness?.warnings.length ?? 0
  const done = { brief: true, audience: c.segment != null, content: c.content != null, approval: approved, send: c.status.startsWith('completed') }
  const order = ['brief', 'audience', 'content', 'approval', 'send'] as const
  const current = order.find((k) => !done[k]) ?? 'send'
  const notes: Record<(typeof order)[number], string> = {
    brief: `${[...c.brief].length} karakter`,
    audience: reach,
    content: c.content ? 'Hazır' : c.segment ? 'Sırada' : 'Kitleden sonra',
    approval: approved
      ? c.status === 'scheduled' ? 'Planlandı' : 'Onaylandı'
      : warnings ? `${warnings} uyarı kabul bekliyor` : 'Sırada',
    send: started
      ? c.status === 'sending' ? 'Sürüyor' : 'Bitti'
      : c.status === 'scheduled' && c.schedule ? `Plan: ${istanbulShortTime(c.schedule.send_at)}` : 'Onaydan sonra',
  }
  const labels = { brief: 'Brief', audience: 'Kitle', content: 'İçerik', approval: 'Onay', send: 'Gönderim' }
  return order.map((k) => ({
    key: k,
    label: labels[k],
    note: notes[k],
    state: k === current && !(k === 'send' && done.send) ? 'now' : done[k] ? 'done' : k === 'send' && !approved ? 'locked' : 'open',
    // Before the send there is no dashboard; after it, no approval panel.
    target: (k === 'send' && !started) || (k === 'approval' && started) ? null : `#step-${k}`,
  }))
})
</script>

<template>
  <nav
    class="steps"
    aria-label="Kampanya adımları"
    data-test="steps"
  >
    <component
      :is="s.target ? 'a' : 'span'"
      v-for="(s, i) in steps"
      :key="s.key"
      :href="s.target ?? undefined"
      class="step"
      :class="s.state"
      :aria-current="s.state === 'now' ? 'step' : undefined"
      :data-test="`step-${s.key}`"
    >
      <span
        class="n"
        aria-hidden="true"
      >{{ s.state === 'done' ? '✓' : i + 1 }}</span>
      <span class="t">
        <strong>{{ s.label }}</strong>
        <small class="num">{{ s.note }}</small>
      </span>
    </component>
  </nav>
</template>

<style scoped>
.steps {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  background: var(--surface);
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && sed -n 1,80p components/LiveDraft.vue; sed -n 1,90p components/RecipientPreview.vue",
 "description": "Read LiveDraft and RecipientPreview"
}
```

#### Araç sonucu

```
<script setup lang="ts">
import type { ContentField, ContentTexts } from '../api/types'

// The draft as it reads (D29): the SMS as a phone bubble, the e-mail as a
// card. Variables stay visible as named chips: their values differ per
// recipient, and the counters already measure the longest one. The same
// shapes show the model's draft while it streams, so nothing jumps when the
// result arrives. The real render for a chosen recipient is the preview
// below (R10f). Everything is text (R30b).
const props = withDefaults(
  defineProps<{ draft: ContentTexts; footer: string; known?: string[]; streaming?: boolean }>(),
  { known: () => ['first_name', 'last_name', 'city'], streaming: false },
)

const names: Record<string, string> = { first_name: 'Ad', last_name: 'Soyad', city: 'Şehir' }
// The backend's placeholder pattern (text/count.ts): only ASCII white space
// inside the braces, like Go's \s.
const placeholder = /\{\{[\t\n\f\r ]*([^{}]*?)[\t\n\f\r ]*\}\}/g

interface Part {
  text: string
  variable?: string
}

function parts(template: string): Part[] {
  const out: Part[] = []
  let last = 0
  for (const m of template.matchAll(placeholder)) {
    const name = m[1] ?? ''
    if (!props.known.includes(name)) continue
    if (m.index > last) out.push({ text: template.slice(last, m.index) })
    out.push({ text: names[name] ?? name, variable: name })
    last = m.index + m[0].length
  }
  if (last < template.length) out.push({ text: template.slice(last) })
  return out
}

// While streaming, the text spans carry the draft hooks the tests and the
// browser test read.
const hook = (f: ContentField) => (props.streaming ? `draft-${f}` : undefined)
</script>

<template>
  <aside
    class="live"
    :class="{ streaming }"
    :aria-label="streaming ? 'Modelin yazdığı taslak' : 'Taslağın görünümü'"
    :aria-busy="streaming ? 'true' : undefined"
  >
    <span class="eyebrow">{{ streaming ? 'Model yazıyor' : 'Taslak böyle görünür' }}</span>
    <div class="phone">
      <span class="from">SMS</span>
      <p
        class="bubble"
        data-test="live-sms"
      >
        <span :data-test="hook('sms_text')"><span
          v-for="(p, i) in parts(draft.sms_text)"
          :key="i"
          :class="{ var: p.variable }"
          :data-test="p.variable ? `var-${p.variable}` : undefined"
        >{{ p.text }}</span></span>
        <template v-if="footer">
          <br>{{ footer }}
        </template>
      </p>
    </div>
    <div class="mail">
      <p
        class="subject"
        data-test="live-subject"
      >
        <span :data-test="hook('email_subject')"><span
          v-for="(p, i) in parts(draft.email_subject)"
          :key="i"
          :class="{ var: p.variable }"
        >{{ p.text }}</span></span>
      </p>
      <p
<script setup lang="ts">
import { computed, ref } from 'vue'

import { toApiError, type ApiError } from '../api/client'
import type { Preview } from '../api/types'
import { languageLabels, setKeys, setLabel } from '../i18n/tr'
import { useCampaignStore } from '../stores/campaign'
import ErrorBanner from './ErrorBanner.vue'

// What a recipient will get (R10f): the worst case of the audience, or a
// chosen recipient with fallbacks, the footer, the campaign link and the
// unsubscribe line. Recipient data is rendered as text (R30b).
const store = useCampaignStore()
const preview = ref<Preview | null>(null)
const selected = ref(0)
const loading = ref(false)
const error = ref<ApiError | null>(null)

// The worst case of each set (D30): Turkish, and English when the campaign
// writes it.
const worstSet = ref('tr')
const sets = computed(() => ['tr', ...Object.keys(preview.value?.worst_cases ?? {})])
const shown = computed(
  () =>
    (selected.value
      ? preview.value?.recipient
      : worstSet.value === 'tr' ? preview.value?.worst_case : preview.value?.worst_cases?.[worstSet.value]) ?? null,
)
const langLabel = (v: string) => languageLabels[v.replace(/_b$/, '')] ?? v
// Set names as the tabs and the dashboard give them ("Türkçe A").
const allKeys = computed(() => setKeys(store.detail?.content_languages, store.detail?.ab_test))
const name = (k: string) => setLabel(k, allKeys.value)

async function load(userId?: number) {
  loading.value = true
  try {
    preview.value = await store.loadPreview(userId)
    error.value = null
  } catch (e) {
    error.value = toApiError(e)
  } finally {
    loading.value = false
  }
}

function choose(event: Event) {
  selected.value = Number((event.target as HTMLSelectElement).value)
  void load(selected.value || undefined)
}
</script>

<template>
  <section
    class="preview"
    data-test="recipient-preview"
  >
    <div class="actions">
      <button
        type="button"
        :disabled="loading"
        data-test="preview-load"
        @click="load(selected || undefined)"
      >
        Önizle
      </button>
      <select
        v-if="preview && !selected && sets.length > 1"
        v-model="worstSet"
        data-test="preview-set"
        aria-label="Metin seti"
      >
        <option
          v-for="k in sets"
          :key="k"
          :value="k"
        >
          {{ name(k) }}
        </option>
      </select>
      <select
        v-if="preview"
        :value="selected"
        data-test="preview-recipient"
        @change="choose"
      >
        <option :value="0">
          En kötü durum (kitledeki en uzun değerler)
        </option>
        <option
          v-for="r in preview.recipients"
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && sed -n 90,170p components/RecipientPreview.vue; sed -n 1,80p components/LLMCallsPanel.vue",
 "description": "Read RecipientPreview template and LLMCallsPanel"
}
```

#### Araç sonucu

```
          v-for="r in preview.recipients"
          :key="r.id"
          :value="r.id"
        >
          #{{ r.id }} {{ r.first_name }} {{ r.last_name }}
        </option>
      </select>
    </div>
    <ErrorBanner :error="error" />
    <template v-if="shown">
      <p
        v-if="shown.variant && shown.variant !== 'tr'"
        class="variant"
        data-test="preview-variant"
      >
        <template v-if="selected">
          Bu alıcı {{ name(shown.variant) }} metni alır (dili {{ langLabel(shown.variant) }}).
        </template>
        <template v-else>
          {{ name(shown.variant) }} metnin en kötü durumu.
        </template>
      </p>
      <h4>SMS ({{ shown.sms_length }} / 160 karakter)</h4>
      <p
        class="text"
        data-test="preview-sms"
      >
        {{ shown.sms || 'Bu alıcıya SMS gitmez.' }}
      </p>
      <h4>E-posta</h4>
      <p
        class="text subject"
        data-test="preview-subject"
      >
        {{ shown.email_subject || 'Bu alıcıya e-posta gitmez.' }}
      </p>
      <p
        v-if="shown.email_body"
        class="text"
        data-test="preview-body"
      >
        {{ shown.email_body }}
      </p>
    </template>
  </section>
</template>

<style scoped>
.variant {
  margin: 0;
  font-size: 0.85rem;
  color: var(--accent);
  font-weight: 600;
}
.preview {
  display: grid;
  gap: 0.5rem;
  border-top: 1px solid var(--line);
  padding-top: 0.8rem;
}
.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.6rem;
  align-items: center;
}
h4 {
  margin: 0.3rem 0 0;
}
.text {
  margin: 0;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  background: var(--sunken);
  padding: 0.4rem 0.6rem;
  border-radius: 4px;
}
.subject {
  font-weight: 600;
}
</style>
<script setup lang="ts">
import { ref } from 'vue'

import { toApiError, type ApiError } from '../api/client'
import type { LLMCall } from '../api/types'
import { fieldMessage } from '../i18n/errors'
import { llmKindLabels, llmOutcomeLabels, llmStepLabels } from '../i18n/tr'
import { useCampaignStore } from '../stores/campaign'
import ErrorBanner from './ErrorBanner.vue'

// R32d: what the model produced and what was validated, call by call. Loaded
// when the section is opened; the raw output is printed as text (R30b).
const store = useCampaignStore()
const calls = ref<LLMCall[] | null>(null)
const loading = ref(false)
const error = ref<ApiError | null>(null)

async function load() {
  loading.value = true
  try {
    calls.value = await store.loadLLMCalls()
    error.value = null
  } catch (e) {
    error.value = toApiError(e)
  } finally {
    loading.value = false
  }
}

function toggled(event: Event) {
  if ((event.target as HTMLDetailsElement).open && calls.value === null) void load()
}

function model(c: LLMCall): string {
  return c.served_model && c.served_model !== c.model ? `${c.model} → ${c.served_model}` : c.model
}

function tokens(c: LLMCall): string {
  if (c.input_tokens === null && c.output_tokens === null) return '—'
  return `${c.input_tokens ?? 0} girdi / ${c.output_tokens ?? 0} çıktı`
}
</script>

<template>
  <details
    class="card"
    data-test="llm-calls"
    @toggle="toggled"
  >
    <summary>Model kayıtları <span class="hint">(teknik ayrıntı: her çağrının çıktısı, süresi ve doğrulama sonucu)</span></summary>
    <div class="actions">
      <button
        type="button"
        :disabled="loading"
        data-test="llm-calls-refresh"
        @click="load"
      >
        Yenile
      </button>
      <span
        v-if="loading"
        class="muted"
      >Yükleniyor…</span>
    </div>
    <ErrorBanner
      :error="error"
      retry
      @retry="load"
    />
    <p
      v-if="calls && calls.length === 0"
      class="muted"
      data-test="llm-calls-empty"
    >
      Bu kampanya için henüz model çağrısı yok.
    </p>
    <ol
      v-if="calls && calls.length"
      class="calls"
    >
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && cat components/LanguageToggle.vue components/ABToggle.vue components/ChannelToggles.vue | grep -v \"^\\s*$\" | head -150",
 "description": "Read toggle components"
}
```

#### Araç sonucu

```
<script setup lang="ts">
// Content per user language (D30, R54): Turkish always; English on request,
// for the recipients whose language is English. The others still get the
// Turkish text.
withDefaults(defineProps<{ disabled?: boolean }>(), { disabled: false })
const languages = defineModel<string[]>({ required: true })
function toggle(on: boolean) {
  languages.value = on ? ['tr', 'en'] : ['tr']
}
</script>
<template>
  <label
    class="lang"
    :class="{ on: languages.includes('en'), off: disabled }"
  >
    <input
      type="checkbox"
      :checked="languages.includes('en')"
      :disabled="disabled"
      data-test="language-en"
      @change="toggle(($event.target as HTMLInputElement).checked)"
    >
    <span>
      <strong>İngilizce konuşanlara İngilizce metin gönder</strong>
      <small>Model İngilizce bir metin de yazar; dili İngilizce olan alıcılar onu, diğerleri Türkçesini alır.</small>
    </span>
  </label>
</template>
<style scoped>
.lang {
  display: flex;
  gap: 0.6rem;
  align-items: flex-start;
  padding: 0.55rem 0.8rem;
  border: 1px solid var(--line-strong);
  border-radius: 8px;
  cursor: pointer;
  max-width: 34rem;
}
.lang.on {
  border-color: var(--accent);
  background: var(--accent-soft);
}
.lang.off {
  cursor: default;
  opacity: 0.7;
}
.lang input {
  margin-top: 0.2rem;
}
.lang span {
  display: grid;
  gap: 0.1rem;
}
.lang strong {
  font-size: 0.9rem;
  font-weight: 600;
}
.lang small {
  color: var(--muted);
  font-size: 0.8rem;
}
</style>
<script setup lang="ts">
// A/B test (D30, R53): a second text set per language; each language's
// recipients are split in two, each person always in the same arm.
withDefaults(defineProps<{ disabled?: boolean }>(), { disabled: false })
const ab = defineModel<boolean>({ required: true })
</script>
<template>
  <label
    class="opt"
    :class="{ on: ab, off: disabled }"
  >
    <input
      type="checkbox"
      :checked="ab"
      :disabled="disabled"
      data-test="ab-test"
      @change="ab = ($event.target as HTMLInputElement).checked"
    >
    <span>
      <strong>A/B testi: her dilde iki metin</strong>
      <small>Model aynı teklifi iki farklı biçimde yazar; kitle ikiye bölünür ve dashboard iki kolu ayrı sayar.</small>
    </span>
  </label>
</template>
<style scoped>
.opt {
  display: flex;
  gap: 0.6rem;
  align-items: flex-start;
  padding: 0.55rem 0.8rem;
  border: 1px solid var(--line-strong);
  border-radius: 8px;
  cursor: pointer;
  max-width: 34rem;
}
.opt.on {
  border-color: var(--accent);
  background: var(--accent-soft);
}
.opt.off {
  cursor: default;
  opacity: 0.7;
}
.opt input {
  margin-top: 0.2rem;
}
.opt span {
  display: grid;
  gap: 0.1rem;
}
.opt strong {
  font-size: 0.9rem;
  font-weight: 600;
}
.opt small {
  color: var(--muted);
  font-size: 0.8rem;
}
</style>
<script setup lang="ts">
import type { ChannelName } from '../api/types'
import { channelLabels } from '../i18n/tr'
withDefaults(defineProps<{ disabled?: boolean }>(), { disabled: false })
const channels = defineModel<ChannelName[]>({ required: true })
const all: ChannelName[] = ['sms', 'email']
function toggle(name: ChannelName, on: boolean) {
  const next = on ? [...channels.value, name] : channels.value.filter((c) => c !== name)
  channels.value = all.filter((c) => next.includes(c))
}
</script>
<template>
  <fieldset class="channels">
    <legend>Kanallar</legend>
    <label
      v-for="name in all"
      :key="name"
      class="chip"
      :class="{ on: channels.includes(name), off: disabled }"
    >
      <input
        type="checkbox"
        :checked="channels.includes(name)"
        :disabled="disabled || (channels.length === 1 && channels.includes(name))"
        :data-test="`channel-${name}`"
        @change="toggle(name, ($event.target as HTMLInputElement).checked)"
      >
      {{ channelLabels[name] }}
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && sed -n 1,150p views/CampaignListView.vue",
 "description": "Read CampaignListView"
}
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && sed -n 1,170p views/NewCampaignView.vue",
 "description": "Read NewCampaignView"
}
```

#### Araç sonucu

```
<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'

import { newIdempotencyKey, request, toApiError, type ApiError } from '../api/client'
import type { CampaignDetail, ChannelName } from '../api/types'
import BriefEditor from '../components/BriefEditor.vue'
import ChannelToggles from '../components/ChannelToggles.vue'
import ABToggle from '../components/ABToggle.vue'
import LanguageToggle from '../components/LanguageToggle.vue'
import ErrorBanner from '../components/ErrorBanner.vue'
import { errorMessage, fieldMessage } from '../i18n/errors'
import { countRunes, trimSpace } from '../text/count'

const router = useRouter()

// Briefs to start from (D29): the case's sample and two of the kinds the
// mock model knows; clicking one fills the field, nothing is sent.
const examples = [
  {
    label: 'Sepet hatırlatması · İstanbul · %30',
    text: "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.",
  },
  {
    label: 'Alışveriş yapanlara %10',
    text: 'Türkçe konuşan ve son 6 ayda alışveriş yapan kullanıcılara SMS ve e-posta ile %10 indirim duyurusu gönder.',
  },
  { label: 'Yeni sezon duyurusu', text: 'Herkese yeni sezon duyurusu gönder, kısa ve samimi olsun.' },
]
const brief = ref('')
const channels = ref<ChannelName[]>(['sms', 'email'])
const ctaURL = ref('')
const languages = ref<string[]>(['tr'])
const ab = ref(false)
const sending = ref(false)
const error = ref<ApiError | null>(null)

// A refusal of the brief is shown under the field (R1b); other errors in
// the banner, with a retry for the transient ones (R39c).
const briefError = ref('')
const briefCodes = new Set(['BRIEF_EMPTY', 'BRIEF_TOO_SHORT', 'BRIEF_TOO_LONG'])
const retryable = new Set(['NETWORK', 'UNAVAILABLE', 'INTERNAL'])

// One key per user action: a retry after a network error reuses it, so the
// campaign is created at most once (R39b, S1). Editing the form starts a new
// action.
let key = ''
watch([brief, channels, ctaURL, languages, ab], () => {
  key = ''
  briefError.value = ''
})

const valid = computed(() => {
  const n = countRunes(trimSpace(brief.value))
  return n >= 10 && n <= 2000 && channels.value.length > 0
})

async function submit() {
  if (!valid.value || sending.value) return
  key ||= newIdempotencyKey()
  sending.value = true
  try {
    const body: Record<string, unknown> = { brief: brief.value, channels: channels.value }
    if (languages.value.includes('en')) body.content_languages = languages.value
    if (ab.value) body.ab_test = true
    if (trimSpace(ctaURL.value)) body.cta_url = trimSpace(ctaURL.value)
    const r = await request<CampaignDetail>('/api/campaigns', { method: 'POST', body, idempotencyKey: key })
    await router.push(`/kampanyalar/${r.data.id}`)
  } catch (e) {
    const err = toApiError(e)
    const field = err.errors.find((f) => f.path === '/brief')
    if (briefCodes.has(err.code)) {
      briefError.value = errorMessage(err.code, err.params)
      error.value = null
    } else if (field) {
      briefError.value = fieldMessage(field.code, field.params)
      error.value = null
    } else {
      error.value = err
    }
  } finally {
    sending.value = false
  }
}
</script>

<template>
  <main class="page narrow">
    <RouterLink
      to="/"
      class="crumb"
    >
      ← Kampanyalar
    </RouterLink>
    <h1>Yeni kampanya</h1>
    <form
      class="form"
      @submit.prevent="submit"
    >
      <BriefEditor
        v-model="brief"
        :disabled="sending"
        :server-error="briefError"
      />
      <div
        class="examples"
        role="group"
        aria-label="Örnek brief'ler"
      >
        <span class="muted">Örnekle başlayın:</span>
        <button
          v-for="e in examples"
          :key="e.label"
          type="button"
          class="example"
          :disabled="sending"
          data-test="example-brief"
          @click="brief = e.text"
        >
          {{ e.label }}
        </button>
      </div>
      <ChannelToggles
        v-model="channels"
        :disabled="sending"
      />
      <LanguageToggle
        v-model="languages"
        :disabled="sending"
      />
      <ABToggle
        v-model="ab"
        :disabled="sending"
      />
      <label class="cta">
        <span>Kampanya bağlantısı <span class="muted">isteğe bağlı, yalnızca e-postada</span></span>
        <input
          v-model="ctaURL"
          type="url"
          placeholder="https://"
          :disabled="sending"
        >
      </label>
      <ErrorBanner
        :error="error"
        :retry="error !== null && retryable.has(error.code)"
        @retry="submit"
      />
      <div class="submit">
        <button
          type="submit"
          class="primary"
          :disabled="!valid || sending"
          data-test="create"
        >
          <span
            v-if="sending"
            class="spinner"
            aria-hidden="true"
          />
          {{ sending ? 'Oluşturuluyor…' : 'Kampanyayı oluştur' }}
        </button>
        <span
          v-if="!valid && !sending"
          class="help"
          data-test="create-hint"
        >{{ channels.length ? 'Oluşturmak için en az 10 karakterlik bir istek yazın.' : 'En az bir kanal seçin.' }}</span>
      </div>
      <ol class="next">
        <li><b>Kitle</b>Model brief'ten bir kural çıkarır; kaç kişiye gideceğini görürsünüz.</li>
```

#### Araç sonucu

```
<script setup lang="ts">
import { onMounted, ref } from 'vue'

import { request, toApiError, type ApiError } from '../api/client'
import type { CampaignStatus, CampaignSummary } from '../api/types'
import ErrorBanner from '../components/ErrorBanner.vue'
import StatusBadge from '../components/StatusBadge.vue'
import { channelLabels, istanbulShortTime, istanbulTime, statusLabels } from '../i18n/tr'
import { briefRest, campaignTitle } from '../text/title'

interface Page {
  items: CampaignSummary[]
  next_cursor: string
}

const items = ref<CampaignSummary[]>([])
// D29: the status filter is applied by the server, so every page of a
// filter holds only that status.
const filters: (CampaignStatus | '')[] = ['', 'draft', 'approved', 'scheduled', 'sending', 'completed', 'completed_with_failures']
const status = ref<CampaignStatus | ''>('')
const next = ref('')
const loading = ref(false)
const error = ref<ApiError | null>(null)

// Only the answer of the last request is shown: a slow answer of an earlier
// filter or page never lands under the filter picked since (review #1).
let seq = 0

function pick(s: CampaignStatus | '') {
  if (status.value === s) return
  status.value = s
  items.value = []
  next.value = ''
  error.value = null
  void load()
}

async function load(more = false) {
  const mine = ++seq
  loading.value = true
  try {
    const params = new URLSearchParams()
    if (status.value) params.set('status', status.value)
    if (more && next.value) params.set('cursor', next.value)
    const q = params.toString()
    const page = (await request<Page>(`/api/campaigns${q ? `?${q}` : ''}`)).data
    if (mine !== seq) return
    items.value = more ? [...items.value, ...page.items] : page.items
    next.value = page.next_cursor
    error.value = null
  } catch (e) {
    if (mine !== seq) return
    error.value = toApiError(e)
  } finally {
    if (mine === seq) loading.value = false
  }
}

onMounted(() => load())
</script>

<template>
  <main class="page">
    <div class="title">
      <h1>Kampanyalar</h1>
      <RouterLink
        class="button primary"
        to="/kampanyalar/yeni"
      >
        + Yeni kampanya
      </RouterLink>
    </div>

    <div
      class="filters"
      role="group"
      aria-label="Duruma göre süz"
    >
      <button
        v-for="f in filters"
        :key="f || 'all'"
        type="button"
        :aria-pressed="status === f ? 'true' : 'false'"
        :data-test="`filter-${f || 'all'}`"
        @click="pick(f)"
      >
        {{ f ? statusLabels[f] : 'Hepsi' }}
      </button>
    </div>

    <ErrorBanner
      :error="error"
      retry
      @retry="load()"
    />
    <p
      v-if="loading && !items.length"
      class="status-line"
    >
      <span
        class="spinner"
        aria-hidden="true"
      />Kampanyalar yükleniyor…
    </p>
    <div
      v-else-if="!error && !items.length"
      class="empty"
      data-test="empty"
    >
      <template v-if="status">
        Bu durumda kampanya yok.
      </template>
      <template v-else>
        Henüz kampanya yok. İlk kampanyanızı oluşturun: brief'i yazın, kitleyi ve metni model çıkarsın.
      </template>
    </div>

    <ul
      v-if="items.length"
      class="list"
      role="list"
    >
      <li
        v-for="c in items"
        :key="c.id"
      >
        <RouterLink
          :to="`/kampanyalar/${c.id}`"
          class="item"
          data-test="campaign"
        >
          <span class="text">
            <span class="name">{{ campaignTitle(c.brief_excerpt) }}</span>
            <span
              v-if="briefRest(c.brief_excerpt)"
              class="detail"
              data-test="campaign-detail"
            >{{ briefRest(c.brief_excerpt) }}</span>
          </span>
          <span class="state"><StatusBadge :status="c.status" /></span>
          <span class="channels">{{ c.channels.map((ch) => channelLabels[ch]).join(' + ') }}</span>
          <span
            v-if="c.status === 'scheduled' && c.send_at"
            class="when num"
            data-test="list-send-at"
          >gönderim {{ istanbulTime(c.send_at) }}</span>
          <span
            v-else
            class="when num"
            :title="`Oluşturuldu ${istanbulTime(c.created_at)}`"
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && sed -n 1,80p components/ErrorBanner.vue; cat -n i18n/errors.ts",
 "description": "Read ErrorBanner and error messages"
}
```

#### Araç sonucu

```
<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'

import type { ApiError } from '../api/client'
import { errorMessage, fieldMessageAt } from '../i18n/errors'

const props = withDefaults(defineProps<{ error: ApiError | null; retry?: boolean }>(), { retry: false })
// expired: the wait of a RATE_LIMITED error is over; the parent drops the
// error, and with it the box around this banner.
const emit = defineEmits<{ retry: []; expired: [] }>()

// RATE_LIMITED carries the wait in seconds (R36g). It is counted down on the
// screen, and the message goes away when the wait is over: a fixed "4 sn
// sonra" would soon be untrue. No retry is offered meanwhile; it would only be
// refused again.
const left = ref<number | null>(null)
const first = ref<number | null>(null)
let tick: ReturnType<typeof setInterval> | undefined
function stop() {
  if (tick !== undefined) clearInterval(tick)
  tick = undefined
}
watch(
  () => props.error,
  (e) => {
    stop()
    const wait = e?.code === 'RATE_LIMITED' ? Number(e.params.retry_after) : NaN
    left.value = Number.isFinite(wait) && wait > 0 ? Math.ceil(wait) : null
    first.value = left.value
    if (left.value === null) return
    tick = setInterval(() => {
      if (left.value !== null && left.value > 0) left.value -= 1
      if (left.value === 0) {
        stop()
        emit('expired')
      }
    }, 1000)
  },
  { immediate: true },
)
onBeforeUnmount(stop)

const counting = computed(() => left.value !== null)
const shown = computed(() => props.error !== null && left.value !== 0)
const textWith = (wait: number | null) => {
  if (!props.error) return ''
  const params = wait === null ? props.error.params : { ...props.error.params, retry_after: wait }
  return errorMessage(props.error.code, params)
}
const message = computed(() => textWith(left.value))
// What a screen reader reads: the alert as it first appeared. The ticking
// seconds are only shown; an alert whose text changes is read again.
const spoken = computed(() => textWith(first.value))
</script>

<template>
  <div
    v-if="error && shown"
    class="error"
    role="alert"
    data-test="error"
  >
    <p v-if="counting">
      <span class="visually-hidden">{{ spoken }}</span>
      <span aria-hidden="true">{{ message }}</span>
    </p>
    <p v-else>
      {{ message }}
    </p>
    <ul v-if="error.errors.length">
      <li
        v-for="(f, i) in error.errors"
        :key="i"
      >
        {{ fieldMessageAt(f.path, f.code, f.params) }}
      </li>
    </ul>
    <button
      v-if="retry && !counting"
      type="button"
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
    41	  CONTENT_REQUIRED: 'Önce içeriği üretin ya da kendiniz yazın.',
    42	  CONTENT_SETS_INCOMPLETE: 'Bir metin seti eksik: içeriği yeniden üretin ya da eksik sekmeyi doldurun.',
    43	  AUDIENCE_EMPTY: 'Ulaşılabilecek kimse yok: kitlede izni ve geçerli adresi olan kişi kalmadı.',
    44	  CAMPAIGN_SCHEDULED: 'Kampanya planlanmış; değiştirmek için önce planı iptal edin.',
    45	  SEND_AT_IN_PAST: 'Geçmiş bir an seçilemez; en az {min_seconds} sn sonrasını seçin.',
    46	  SEND_AT_TOO_FAR: 'En fazla {max_days} gün sonrası planlanabilir.',
    47	  WARNINGS_NOT_ACCEPTED: 'Onaylamadan önce bütün uyarıları tek tek kabul edin.',
    48	  APPROVAL_NOTE_REQUIRED: 'Uyarıları kabul ederken kısa bir gerekçe yazın.',
    49	}
    50	
    51	// Field-level codes (error.errors[].code).
    52	export const fieldMessages: Record<string, string> = {
    53	  TOO_LARGE: 'Değer çok büyük.',
    54	  INVALID_UTF8: 'Metin geçersiz karakterler içeriyor.',
    55	  INVALID_JSON: 'Veri okunamadı.',
    56	  DUPLICATE_KEY: 'Aynı alan iki kez gönderilmiş.',
    57	  TOO_DEEP: 'Veri çok iç içe.',
    58	  MISSING_FIELD: 'Zorunlu bir alan eksik.',
    59	  UNKNOWN_FIELD: 'Tanınmayan bir alan var.',
    60	  WRONG_TYPE: 'Değerin türü yanlış.',
    61	  NOT_ALLOWED: 'Bu değere izin verilmiyor.',
    62	  OUT_OF_RANGE: 'Değer izin verilen aralığın dışında.',
    63	  NO_MATCHING_SHAPE: 'Koşul tanınan bir biçimde değil.',
    64	  SCHEMA_VIOLATION: 'Veri beklenen biçimde değil.',
    65	  SEGMENT_EMPTY: 'Kural en az bir koşul içermeli; koşulsuz kural herkese gider.',
    66	  DUPLICATE_CONDITION: 'Aynı alan için birden fazla koşul var.',
    67	  CONDITION_ALWAYS_TRUE: 'Bu koşul herkes için doğru; kitleyi daraltmıyor.',
    68	  CONDITIONS_NOT_ALLOWED: 'Yorumlanamayan bir kuralda koşul olamaz.',
    69	  REASON_MISSING: 'Kısa bir açıklama gerekli.',
    70	  UNKNOWN_CITY: '"{value}" listede bir şehir değil.',
    71	  OUTPUT_TRUNCATED: 'Modelin yanıtı uzunluk sınırında kesildi.',
    72	  NUL_CHARACTER: 'Metin izin verilmeyen bir denetim karakteri içeriyor.',
    73	  SMS_EMPTY: 'SMS metni boş olamaz. Yalnızca soyadından oluşan bir metin de boş sayılır: soyadı olmayan alıcıya boş gider.',
    74	  SMS_TOO_LONG: 'SMS en kötü durumda {length} karakter; sınır {limit}.',
    75	  SUBJECT_EMPTY: 'E-posta konusu boş olamaz. Yalnızca soyadından oluşan bir konu da boş sayılır: soyadı olmayan alıcıya boş gider.',
    76	  SUBJECT_TOO_LONG: 'Konu en kötü durumda {length} karakter; sınır {limit}.',
    77	  BODY_EMPTY: 'E-posta gövdesi boş olamaz. Yalnızca soyadından oluşan bir gövde de boş sayılır: soyadı olmayan alıcıya boş gider.',
    78	  BODY_TOO_LONG: 'Gövde en kötü durumda {length} karakter; sınır {limit}.',
    79	  UNKNOWN_VARIABLE: '"{name}" tanınmayan bir değişken. Kullanılabilenler: first_name, last_name, city.',
    80	  BROKEN_VARIABLE: 'Değişken yazımı bozuk; çift süslü parantezle yazılmalı.',
    81	}
    82	
    83	function fill(template: string, params: Record<string, unknown> = {}): string {
    84	  return template.replace(/\{(\w+)\}/g, (_, name: string) => (name in params ? String(params[name]) : `{${name}}`))
    85	}
    86	
    87	// RATE_LIMITED without a usable wait says "biraz sonra" instead of showing
    88	// an unfilled placeholder (R36g; the API always sends one, this is the
    89	// fallback).
    90	const rateLimitedNoWait = 'Kısa sürede çok fazla üretim başlatıldı. Biraz sonra tekrar deneyin.'
    91	
    92	export function errorMessage(code: string, params?: Record<string, unknown>): string {
    93	  if (code === 'RATE_LIMITED' && !(Number(params?.retry_after) > 0)) return rateLimitedNoWait
    94	  return fill(errorMessages[code] ?? errorMessages.INTERNAL ?? '', params)
    95	}
    96	
    97	export function fieldMessage(code: string, params?: Record<string, unknown>): string {
    98	  return fill(fieldMessages[code] ?? fieldMessages.SCHEMA_VIOLATION ?? '', params)
    99	}
   100	
   101	const setNames: Record<string, string> = { en: 'İngilizce', tr_b: 'Türkçe B', en_b: 'İngilizce B' }
   102	
   103	/** A field error with its text set named (D30): "/en/email_body" is the
   104	 * English set's body. */
   105	export function fieldMessageAt(path: string | undefined, code: string, params?: Record<string, unknown>): string {
   106	  const set = /^\/(en|tr_b|en_b)\//.exec(path ?? '')?.[1]
   107	  const msg = fieldMessage(code, params)
   108	  return set ? `${setNames[set]}: ${msg}` : msg
   109	}
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && cat -n i18n/tr.ts",
 "description": "Read Turkish labels"
}
```

#### Araç sonucu

```
     1	// Turkish labels. The rule text is built from the validated rule and these
     2	// labels, never from LLM free text (R5a).
     3	import type { CampaignStatus, ChannelName, City, Condition, Rule, Warning } from '../api/types'
     4	
     5	export const statusLabels: Record<CampaignStatus, string> = {
     6	  draft: 'Taslak',
     7	  approved: 'Onaylandı',
     8	  scheduled: 'Planlandı',
     9	  sending: 'Gönderiliyor',
    10	  completed: 'Tamamlandı',
    11	  completed_with_failures: 'Hatalarla tamamlandı',
    12	}
    13	
    14	// Times of a scheduled send are shown in Istanbul time whatever the
    15	// browser's zone (D28): "2 Aralık 2026 14:00".
    16	const istanbulDate = new Intl.DateTimeFormat('tr-TR', { timeZone: 'Europe/Istanbul', day: 'numeric', month: 'long', year: 'numeric' })
    17	const istanbulClock = new Intl.DateTimeFormat('tr-TR', { timeZone: 'Europe/Istanbul', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' })
    18	
    19	/** A moment as Istanbul date and time: "2 Aralık 2026 14:00". */
    20	export function istanbulTime(iso: string): string {
    21	  const d = new Date(iso)
    22	  return `${istanbulDate.format(d)} ${istanbulClock.format(d)}`
    23	}
    24	
    25	/** Only the Istanbul clock time: "14:00". */
    26	export function istanbulClockTime(iso: string): string {
    27	  return istanbulClock.format(new Date(iso))
    28	}
    29	
    30	/** A moment for lists: "Bugün 14:00", "Dün 14:00", "Yarın 09:30" or the
    31	 * full Istanbul date and time; days are Istanbul days. */
    32	export function istanbulShortTime(iso: string, now: Date = new Date()): string {
    33	  const day = (d: Date) => istanbulInputValue(d).slice(0, 10)
    34	  const d = new Date(iso)
    35	  const shift = (n: number) => day(new Date(now.getTime() + n * 86_400_000))
    36	  const clock = istanbulClock.format(d)
    37	  if (day(d) === day(now)) return `Bugün ${clock}`
    38	  if (day(d) === shift(-1)) return `Dün ${clock}`
    39	  if (day(d) === shift(1)) return `Yarın ${clock}`
    40	  return istanbulTime(iso)
    41	}
    42	
    43	/** The value of a datetime-local input for a moment, in Istanbul time. */
    44	export function istanbulInputValue(d: Date): string {
    45	  const parts = Object.fromEntries(
    46	    new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Istanbul', year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' })
    47	      .formatToParts(d)
    48	      .map((p) => [p.type, p.value]),
    49	  )
    50	  return `${parts.year}-${parts.month}-${parts.day}T${parts.hour}:${parts.minute}`
    51	}
    52	
    53	/** A datetime-local value read as Istanbul time (UTC+3, no daylight saving
    54	 * since 2016), as RFC 3339 with its offset. */
    55	export function fromIstanbulInput(value: string): string {
    56	  return `${value}:00+03:00`
    57	}
    58	
    59	export const scheduleFailureText: Record<string, string> = {
    60	  audience_empty: 'Planlanan gönderim başlamadı: o anda ulaşılabilecek kimse kalmamıştı. Kampanya yeniden onaylı; kitleyi kontrol edip yeniden planlayabilir ya da gönderebilirsiniz.',
    61	}
    62	
    63	export const channelLabels: Record<string, string> = { sms: 'SMS', email: 'E-posta' }
    64	
    65	/** Why a message failed (D12, R20e). */
    66	export const failureLabels: Record<string, string> = {
    67	  rejected: 'Sağlayıcı reddetti',
    68	  exhausted: 'Denemeler tükendi',
    69	  outcome_unknown: 'Belirsiz: sağlayıcıdan sonuç alınamadı',
    70	  render_limit: 'Kişiselleştirmeyle karakter sınırı aşıldı',
    71	  payload_mismatch: 'İçerik uyuşmazlığı (sistem hatası)',
    72	}
    73	
    74	// The model in use, for the person: the mock is named for what it is to
    75	// them, a stand-in that is not Claude (R28g).
    76	export const providerLabels: Record<string, string> = { mock: 'Deneme modeli', claude: 'Claude' }
    77	export const providerHints: Record<string, string> = {
    78	  mock: 'Metinleri gerçek Claude değil, deneme için sahte bir model üretiyor.',
    79	  claude: 'Metinleri Claude üretiyor.',
    80	}
    81	
    82	export const languageLabels: Record<string, string> = { tr: 'Türkçe', en: 'İngilizce' }
    83	
    84	export const excludedLabels: Record<string, string> = {
    85	  no_consent: 'İzin yok',
    86	  invalid_contact: 'İletişim bilgisi geçersiz',
    87	  duplicate_address: 'Aynı adres başka bir kişide',
    88	}
    89	
    90	const countLabels: Record<string, string> = {
    91	  cart_add_count: 'sepete ekleme',
    92	  purchase_count: 'satın alma',
    93	}
    94	
    95	function countText(op: string, value: number): string {
    96	  if ((op === 'eq' || op === 'lte') && value === 0) return 'yok'
    97	  if (op === 'gte') return `en az ${value}`
    98	  if (op === 'lte') return `en fazla ${value}`
    99	  return `tam ${value}`
   100	}
   101	
   102	/** One Turkish line for a validated condition. */
   103	export function conditionText(c: Condition, cities: City[]): string {
   104	  if (c.field === 'city') {
   105	    const names = (c.values ?? []).map((code) => cities.find((x) => x.code === code)?.display ?? code)
   106	    return c.op === 'not_in' ? `Şehir: ${names.join(', ')} dışında` : `Şehir: ${names.join(', ')}`
   107	  }
   108	  if (c.field === 'language') {
   109	    return `Dil: ${(c.values ?? []).map((v) => languageLabels[v] ?? v).join(', ')}`
   110	  }
   111	  const label = countLabels[c.field] ?? c.field
   112	  return `Son ${c.window_days ?? 0} günde ${label}: ${countText(c.op, c.value ?? 0)}`
   113	}
   114	
   115	/** Turkish text of an audience warning (R2c, R3e). */
   116	export function warningText(w: Warning): string {
   117	  const p = w.params ?? {}
   118	  if (w.code === 'UNMAPPED_CRITERIA') {
   119	    const items = Array.isArray(p.items) ? (p.items as unknown[]).map(String) : []
   120	    return `Brief'teki şu ölçütler kurala çevrilemedi; kitle bunlar olmadan hesaplandı: ${items.join(', ')}`
   121	  }
   122	  if (w.code === 'BROAD_AUDIENCE') {
   123	    return `Kural çok geniş: ${String(p.matched)} / ${String(p.total)} kişi eşleşiyor.`
   124	  }
   125	  return w.code
   126	}
   127	
   128	/** The channels a brief's hint asks for, or null when it names none. */
   129	export function hintChannels(hint: Rule['channel_hint']): ChannelName[] | null {
   130	  if (hint === 'sms') return ['sms']
   131	  if (hint === 'email') return ['email']
   132	  if (hint === 'both') return ['sms', 'email']
   133	  return null
   134	}
   135	
   136	export const fieldLabels: Record<string, string> = { sms_text: 'SMS', email_subject: 'Konu', email_body: 'Gövde' }
   137	
   138	/** Text sets by key (D30): the tab names. */
   139	export const setLabels: Record<string, string> = { tr: 'Türkçe', en: 'İngilizce', tr_b: 'Türkçe B', en_b: 'İngilizce B' }
   140	
   141	/** The sets a campaign writes, in tab order (content.SetKeys). */
   142	export function setKeys(languages: string[] | undefined, ab = false): string[] {
   143	  const langs = languages ?? ['tr']
   144	  return ['tr', 'tr_b', 'en', 'en_b'].filter((k) => {
   145	    const lang = k.replace(/_b$/, '')
   146	    return (lang === 'tr' || langs.includes(lang)) && (ab || !k.endsWith('_b'))
   147	  })
   148	}
   149	
   150	/** A set's name among the sets shown: with an A/B test the first set of a
   151	 * language is "A". */
   152	export function setLabel(k: string, keys: string[]): string {
   153	  if (!k.endsWith('_b') && keys.includes(`${k}_b`)) return `${setLabels[k] ?? k} A`
   154	  return setLabels[k] ?? k
   155	}
   156	
   157	// "en/sms_text" names the English set's SMS; a Turkish field has no prefix.
   158	function whereOf(p: Record<string, unknown>): string {
   159	  const raw = String(p.field ?? p.channel ?? '')
   160	  const [set, name] = raw.includes('/') ? raw.split('/') : ['', raw]
   161	  const label = fieldLabels[name ?? ''] ?? channelLabels[name ?? ''] ?? ''
   162	  return set ? `${setLabels[set] ?? set} ${label}` : label
   163	}
   164	
   165	/** Turkish text of a content warning (R12, R9e); values stay as written. */
   166	export function contentWarningText(w: Warning): string {
   167	  const p = w.params ?? {}
   168	  const where = whereOf(p)
   169	  const value = String(p.value ?? '')
   170	  switch (w.code) {
   171	    case 'PERCENT_NOT_IN_BRIEF':
   172	      return `${where}: brief'te olmayan bir oran var: ${value}`
   173	    case 'AMOUNT_NOT_IN_BRIEF':
   174	      return `${where}: brief'te olmayan bir tutar var: ${value}`
   175	    case 'URL_NOT_IN_BRIEF':
   176	      return `${where}: brief'te olmayan bir bağlantı var: ${value}`
   177	    case 'COUPON_NOT_IN_BRIEF':
   178	      return `${where}: brief'te olmayan bir kupon kodu var: ${value}`
   179	    case 'DATE_NOT_IN_BRIEF':
   180	      return `${where}: brief'te olmayan bir tarih var: ${value}`
   181	    case 'DEADLINE_NOT_IN_BRIEF':
   182	      return `${where}: brief'te olmayan bir son gün ifadesi var: ${value}`
   183	    case 'OFFER_MISSING':
   184	      return `${where}: brief'teki teklif (${value}) bu kanalın metninde yok`
   185	    case 'UNSUBSCRIBE_TEXT':
   186	      return `${where}: abonelikten çıkma satırını sistem ekler; metindeki ifade: ${value}`
   187	  }
   188	  return w.code
   189	}
   190	
   191	/** Why a streamed draft the person saw was thrown away (R7c), by the
   192	 * attempt's outcome: a stream that broke off or ran out of time was cut,
   193	 * not invalid. */
   194	export function discardText(n: number, reason: string): string {
   195	  if (reason === 'retryable_error' || reason === 'timeout') return `${n}. taslak yarıda kesildi ve atıldı; model yeniden yazıyor.`
   196	  return `${n}. taslak geçersizdi ve atıldı; model yeniden yazıyor.`
   197	}
   198	
   199	// The AI log of a campaign (R32d).
   200	export const llmStepLabels: Record<string, string> = { segment: 'Kitle', content: 'İçerik' }
   201	export const llmKindLabels: Record<string, string> = { initial: 'ilk deneme', retry: 'tekrar', repair: 'onarım' }
   202	export const llmOutcomeLabels: Record<string, string> = {
   203	  valid: 'Geçerli',
   204	  invalid: 'Geçersiz: doğrulamadan geçmedi',
   205	  uninterpretable: 'Yorumlanamadı',
   206	  refusal: 'Model reddetti',
   207	  max_tokens: 'Yarım kaldı (uzunluk sınırı)',
   208	  retryable_error: 'Geçici hata',
   209	  timeout: 'Zaman aşımı',
   210	  rejected: 'İstek reddedildi',
   211	  canceled: 'İptal edildi',
   212	}
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && grep -rn \"toLocale\\|getHours\\|toISOString\\|DateTimeFormat\\|\\.length\\b\\|toLowerCase\\|toUpperCase\\|\\.trim()\\|localeCompare\\|beforeunload\\|onBeforeRouteLeave\\|AbortController\" --include=*.vue --include=*.ts . | grep -v __tests__",
 "description": "Grep for timezone, casing, length, leave guards"
}
```

#### Araç sonucu

```
(eval):1: no matches found: --include=*.vue
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && grep -rnE \"toLocale|getHours|toISOString|DateTimeFormat|\\.length\\b|toLowerCase|toUpperCase|\\.trim\\(\\)|localeCompare|beforeunload|onBeforeRouteLeave|AbortController\" components views stores api text i18n App.vue",
 "description": "Grep for timezone, casing, length, leave guards"
}
```

#### Araç sonucu

```
components/ContentWarnings.vue:13:    v-if="warnings.length"
components/RecipientPreview.vue:67:        v-if="preview && !selected && sets.length > 1"
components/LiveDraft.vue:33:    last = m.index + m[0].length
components/LiveDraft.vue:35:  if (last < template.length) out.push({ text: template.slice(last) })
components/SegmentWarnings.vue:12:    v-if="warnings.length"
components/LLMCallsPanel.vue:71:      v-if="calls && calls.length === 0"
components/LLMCallsPanel.vue:78:      v-if="calls && calls.length"
components/LLMCallsPanel.vue:101:          v-if="c.validation_errors.length"
components/StepRail.vue:31:  const warnings = c.readiness?.warnings.length ?? 0
components/StepRail.vue:36:    brief: `${[...c.brief].length} karakter`,
components/CharCounter.vue:6:// Counts code points after NFC, like the backend (Y4); String.length would
components/ChannelToggles.vue:27:        :disabled="disabled || (channels.length === 1 && channels.includes(name))"
components/CampaignSummary.vue:25:const warnings = computed(() => props.campaign.readiness?.warnings.length ?? 0)
components/CampaignSummary.vue:57:  if (blockers.value.length) return { text: 'Metni sınırların içine getirin', target: '#step-content', ready: true }
components/ErrorBanner.vue:70:    <ul v-if="error.errors.length">
components/ApprovalPanel.vue:29:const needsNote = computed(() => warnings.value.length > 0)
components/ApprovalPanel.vue:80:        v-if="blockers.length"
components/ApprovalPanel.vue:90:          <ul v-if="b.errors?.length">
components/ApprovalPanel.vue:101:        v-if="warnings.length"
components/ApprovalPanel.vue:159:      <ul v-if="d.approval.accepted_warnings.length">
components/ContentEditor.vue:71:  props.keys.length > 1 && props.keys.some((k) => {
components/ContentEditor.vue:122:  const at = el?.selectionStart ?? value.length
components/ContentEditor.vue:128:    el.setSelectionRange(at + token.length, at + token.length)
components/ContentEditor.vue:146:      others.length
components/ContentEditor.vue:166:      v-if="keys.length > 1"
views/CampaignListView.vue:97:      v-if="loading && !items.length"
views/CampaignListView.vue:106:      v-else-if="!error && !items.length"
views/CampaignListView.vue:119:      v-if="items.length"
components/SendDashboard.vue:65:  if (!h.length) return ''
components/SendDashboard.vue:67:  const x0 = (span - h.length) * step
components/SendDashboard.vue:73:  const n = history.value[ch].length
components/SendDashboard.vue:300:      v-if="snap && !snap.expanding && variantRows.length"
components/SendDashboard.vue:352:        v-if="Object.keys(snap.failure_reasons).length"
components/SendDashboard.vue:364:        v-if="Object.keys(snap.skip_reasons).length"
components/SendDashboard.vue:376:        v-if="!Object.keys(snap.failure_reasons).length && !Object.keys(snap.skip_reasons).length"
api/sse.ts:24:      if (m[0] === '\r' && m.index === this.buf.length - 1) break
api/sse.ts:26:      this.buf = this.buf.slice(m.index + m[0].length)
api/sse.ts:28:        if (this.data.length > 0) out.push({ event: this.event || 'message', data: this.data.join('\n') })
components/ContentPanel.vue:142:        <ul v-if="lastDiscard.errors.length">
components/ContentPanel.vue:152:        v-if="keys.length > 1"
views/NewCampaignView.vue:55:  return n >= 10 && n <= 2000 && channels.value.length > 0
views/NewCampaignView.vue:167:        >{{ channels.length ? 'Oluşturmak için en az 10 karakterlik bir istek yazın.' : 'En az bir kanal seçin.' }}</span>
text/count.ts:2:// number of Unicode code points of the NFC form. String.length counts UTF-16
text/count.ts:3:// units ("🌸".length is 2) and must not be used for limits. Both sides are
text/count.ts:19:  return [...s.normalize('NFC')].length
text/count.ts:68:  return { encoding: 'ucs2', units: text.length, parts: parts(text.length, 70, 67) }
text/count.ts:95:    last = start + m[0].length
text/title.ts:23:  if (runes.length <= max) return first
text/title.ts:25:  let cut = head.length
text/title.ts:26:  for (let i = head.length - 1; i > 20; i--) {
text/title.ts:40:  return trimSpace(text.slice(first.length).replace(/^[.!?]/u, ''))
i18n/tr.ts:16:const istanbulDate = new Intl.DateTimeFormat('tr-TR', { timeZone: 'Europe/Istanbul', day: 'numeric', month: 'long', year: 'numeric' })
i18n/tr.ts:17:const istanbulClock = new Intl.DateTimeFormat('tr-TR', { timeZone: 'Europe/Istanbul', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' })
i18n/tr.ts:46:    new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Istanbul', year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' })
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && cat -n text/title.ts; sed -n 1,133p text/count.ts",
 "description": "Read title and count helpers"
}
```

#### Araç sonucu

```
     1	import { trimSpace } from './count'
     2	
     3	// A campaign has no name field; the page is headed by the brief's first
     4	// sentence, at most 80 code points, cut at white space (D29). Counting and
     5	// cutting are by code point, like every text here (Y4). A sentence end only
     6	// counts once the sentence has a word: "1. Son 30 gün..." stays whole.
     7	const max = 80
     8	const word = /\p{L}{2,}/u
     9	
    10	function firstSentence(text: string): string {
    11	  for (const m of text.matchAll(/[.!?](\s|$)/gu)) {
    12	    const head = text.slice(0, m.index)
    13	    if (word.test(head)) return head
    14	  }
    15	  return text
    16	}
    17	
    18	export function campaignTitle(brief: string): string {
    19	  const text = trimSpace((brief ?? '').normalize('NFC')).replace(/^[\s.!?]+/u, '')
    20	  const first = firstSentence(text)
    21	  if (!word.test(first) && !/\p{L}|\p{N}/u.test(first)) return 'Adsız kampanya'
    22	  const runes = [...first]
    23	  if (runes.length <= max) return first
    24	  const head = runes.slice(0, max - 1)
    25	  let cut = head.length
    26	  for (let i = head.length - 1; i > 20; i--) {
    27	    if (/\s/u.test(head[i] ?? '')) {
    28	      cut = i
    29	      break
    30	    }
    31	  }
    32	  return `${head.slice(0, cut).join('').replace(/[\s,;:]+$/u, '')}…`
    33	}
    34	
    35	/** The brief after its first sentence: tells apart campaigns whose titles
    36	 * match. Empty when the brief is one sentence. */
    37	export function briefRest(brief: string): string {
    38	  const text = trimSpace(brief.normalize('NFC')).replace(/^[\s.!?]+/u, '')
    39	  const first = firstSentence(text)
    40	  return trimSpace(text.slice(first.length).replace(/^[.!?]/u, ''))
    41	}
// Text rules shared with the backend (internal/textx, Y4, R8b): length is the
// number of Unicode code points of the NFC form. String.length counts UTF-16
// units ("🌸".length is 2) and must not be used for limits. Both sides are
// tested against src/shared/text-vectors.json.

// White space as Go's unicode.IsSpace defines it (backend textx.TrimSpace):
// String.prototype.trim also strips U+FEFF and keeps U+0085, so a brief near
// a limit could get different verdicts on the two sides.
const space = '[\\t\\n\\v\\f\\r \\u0085\\u00a0\\u1680\\u2000-\\u200a\\u2028\\u2029\\u202f\\u205f\\u3000]'
const edges = new RegExp(`^${space}+|${space}+$`, 'g')

/** s without leading and trailing white space, as the backend trims it. */
export function trimSpace(s: string): string {
  return s.replace(edges, '')
}

/** Number of code points after NFC normalization. */
export function countRunes(s: string): number {
  return [...s.normalize('NFC')].length
}

/** Whether s has at most `limit` code points after NFC. */
export function fits(s: string, limit: number): boolean {
  return countRunes(s) <= limit
}

/** NFC form of s cut to at most `max` code points, never splitting one. */
export function truncate(s: string, max: number): string {
  if (max <= 0) return ''
  return [...s.normalize('NFC')].slice(0, max).join('')
}

export type SMSEncoding = 'gsm7' | 'ucs2'

export interface SMSInfo {
  encoding: SMSEncoding
  /** GSM-7 septets (extension characters count twice) or UTF-16 units. */
  units: number
  parts: number
}

const gsm7Basic = new Set(
  '@£$¥èéùìòÇ\nØø\rÅåΔ_ΦΓΛΩΠΨΣΘΞÆæßÉ !"#¤%&\'()*+,-./0123456789:;<=>?' +
    '¡ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÑÜ§¿abcdefghijklmnopqrstuvwxyzäöñüà',
)
const gsm7Extension = new Set('\f^{}\\[~]|€')

function parts(units: number, single: number, multi: number): number {
  if (units === 0) return 0
  if (units <= single) return 1
  return Math.ceil(units / multi)
}

/**
 * Encoding and part count of an SMS (R8e). Information only: the limit is
 * always 160 code points (Y4).
 */
export function smsInfo(s: string): SMSInfo {
  const text = s.normalize('NFC')
  let septets = 0
  let gsm = true
  for (const ch of text) {
    if (gsm7Basic.has(ch)) septets += 1
    else if (gsm7Extension.has(ch)) septets += 2
    else gsm = false
  }
  if (gsm) return { encoding: 'gsm7', units: septets, parts: parts(septets, 160, 153) }
  return { encoding: 'ucs2', units: text.length, parts: parts(text.length, 70, 67) }
}

export interface TemplateVariable {
  name: string
  fallback: string
}

// The backend's placeholder pattern: in Go, \s is ASCII white space only, so
// the class is spelled out here (JS's \s would take U+FEFF and leave U+0085).
const placeholder = /\{\{[\t\n\f\r ]*([^{}]*?)[\t\n\f\r ]*\}\}/g

/**
 * Worst-case length of a template (Y4): literal code points, and every
 * variable at the larger of its bound and its fallback; an unknown variable
 * counts as written. The backend measures the same way (content.WorstCase;
 * shared vectors).
 */
export function worstCase(template: string, bounds: Record<string, number>, variables: TemplateVariable[]): number {
  const text = template.normalize('NFC')
  let n = 0
  let last = 0
  for (const m of text.matchAll(placeholder)) {
    const start = m.index ?? 0
    n += countRunes(text.slice(last, start))
    const v = variables.find((x) => x.name === m[1])
    n += v ? Math.max(bounds[v.name] ?? 0, countRunes(v.fallback)) : countRunes(m[0])
    last = start + m[0].length
  }
  return n + countRunes(text.slice(last))
}

/** worstCase of an SMS, plus the footer on its own line (Y25). */
export function worstCaseLength(template: string, bounds: Record<string, number>, footer: string, variables: TemplateVariable[]): number {
  const f = footer.normalize('NFC')
  return worstCase(template, bounds, variables) + (f === '' ? 0 : 1 + countRunes(f))
}

const spaceRun = new RegExp(`${space}+`)

/** A text as the server stores it: NFC, trimmed, the subject on one line. */
export function normalizeText(field: string, text: string): string {
  let t = text.normalize('NFC')
  if (field === 'email_subject') t = t.split(spaceRun).filter((x) => x !== '').join(' ')
  return trimSpace(t)
}

/** {{ name }} written as {{name}}, the way the server stores a known variable. */
function canonical(text: string, variables: TemplateVariable[]): string {
  return text.replace(placeholder, (m) => {
    const name = trimSpace(m.slice(2, -2))
    return variables.some((v) => v.name === name) ? `{{${name}}}` : m
  })
}

/**
 * Worst-case length of one text the way the server checks it
 * (content.FieldLength, shared vectors): normalized, variables canonical, the
 * SMS with its footer, the body at least as written.
 */
export function fieldLength(field: string, text: string, bounds: Record<string, number>, footer: string, variables: TemplateVariable[]): number {
  const t = canonical(normalizeText(field, text), variables)
  if (field === 'sms_text') return worstCaseLength(t, bounds, footer, variables)
  const worst = worstCase(t, bounds, variables)
  return field === 'email_body' ? Math.max(worst, countRunes(t)) : worst
}
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -n \"Name:\\|\\\"[a-z_]*\\\":\" segment/registry.go | head -30; grep -n \"counts\\|Counts\" ../../web/src/api/types.ts | head; grep -n \"GenerationInProgress\\|lease\\|Lease\" campaign/*.go | grep -iv _test | grep -i \"approve\\|send\" | head",
 "description": "Check segment fields, counts type, approve lease checks"
}
```

#### Araç sonucu

```
31:	{Name: "city", Kind: KindSet, Ops: []string{OpIn, OpNotIn}},
32:	{Name: "language", Kind: KindSet, Ops: []string{OpIn}},
33:	{Name: "cart_add_count", Kind: KindCount, Ops: []string{OpGTE, OpLTE, OpEQ}, EventType: "cart_add"},
34:	{Name: "purchase_count", Kind: KindCount, Ops: []string{OpGTE, OpLTE, OpEQ}, EventType: "purchase"},
31:export interface ChannelCounts {
36:export interface Counts {
40:  sms: ChannelCounts
41:  email: ChannelCounts
64:  counts: Counts
campaign/approve.go:127:		r.Blockers = append(r.Blockers, Blocker{Code: apperr.GenerationInProgress})
campaign/approve.go:175:	apperr.GenerationInProgress:  "a generation is running for this campaign",
campaign/approve.go:254:		  AND (gen_lease_until IS NULL OR gen_lease_until <= clock.app_now())
campaign/approve.go:263:		return Detail{}, apperr.New(apperr.GenerationInProgress, blockerMessages[apperr.GenerationInProgress])
campaign/approve.go:327:		  AND (gen_lease_until IS NULL OR gen_lease_until <= clock.app_now())
campaign/approve.go:334:		return SendResult{}, apperr.New(apperr.GenerationInProgress, blockerMessages[apperr.GenerationInProgress])
campaign/repo.go:74:	approval_note, accepted_warnings, gen_lease_until, send_started_at, completed_at,
campaign/repo.go:89:		&c.ApprovalNote, &accepted, &c.GenLeaseUntil, &c.SendStartedAt, &c.CompletedAt,
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal/campaign && grep -n \"content_version_id\\|content_id\" *.go | grep -v _test | grep -i \"null\\|=\" | head -20",
 "description": "Check whether segment change clears content"
}
```

#### Araç sonucu

```
approve.go:250:		approved_segment_version_id = segment_version_id, approved_content_version_id = content_version_id,
approve.go:255:		  AND segment_version_id = $10 AND content_version_id = $11
expand.go:72:	err = tx.QueryRow(ctx, `SELECT id::text, approved_content_version_id::text, approved_channels, clock.app_now()
repo.go:174:		approved_version = NULL, approved_segment_version_id = NULL, approved_content_version_id = NULL,
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && sed -n 1,60p App.vue; cat components/ProviderBadge.vue | head -30; cat components/StatusBadge.vue | head -25; cat components/BriefEditor.vue | head -50",
 "description": "Read App, badges, BriefEditor"
}
```

#### Araç sonucu

```
<script setup lang="ts">
import { onMounted } from 'vue'

import ErrorBanner from './components/ErrorBanner.vue'
import ProviderBadge from './components/ProviderBadge.vue'
import { useMetaStore } from './stores/meta'

// The server facts (limits, cities, the LLM provider) load once; when they
// cannot, the page says so and offers a retry (R39a).
const metaStore = useMetaStore()
onMounted(() => {
  void metaStore.load()
})
</script>

<template>
  <header class="top">
    <RouterLink
      to="/"
      class="brand"
    >
      <span
        class="logo"
        aria-hidden="true"
      />
      <span><span class="long">Smart </span>Campaign Composer</span>
    </RouterLink>
    <nav class="nav">
      <RouterLink to="/">
        Kampanyalar
      </RouterLink>
      <RouterLink to="/kampanyalar/yeni">
        Yeni kampanya
      </RouterLink>
    </nav>
    <span class="spacer" />
    <ProviderBadge />
  </header>
  <div
    v-if="metaStore.error"
    class="meta-error"
    data-test="meta-error"
  >
    <ErrorBanner
      :error="metaStore.error"
      retry
      @retry="metaStore.load()"
    />
  </div>
  <RouterView />
</template>

<style>
.top {
  display: flex;
  align-items: center;
  gap: 0.6rem 1.2rem;
  padding: 0.7rem 1.2rem;
  background: var(--surface);
  border-bottom: 1px solid var(--line);
<script setup lang="ts">
import { computed, onMounted } from 'vue'

import { providerHints, providerLabels } from '../i18n/tr'
import { useMetaStore } from '../stores/meta'

const store = useMetaStore()
onMounted(() => {
  void store.load()
})
const label = computed(() => {
  const p = store.meta?.llm.provider
  return p ? (providerLabels[p] ?? p) : ''
})
</script>

<template>
  <span
    v-if="label"
    class="provider"
    :class="store.meta?.llm.provider"
    :title="`${providerHints[store.meta?.llm.provider ?? ''] ?? ''} ${store.meta?.llm.model ?? ''}`.replace(/\s+$/, '')"
    data-test="provider"
  >
    {{ label }}
  </span>
</template>

<style scoped>
.provider {
<script setup lang="ts">
import type { CampaignStatus } from '../api/types'
import { statusLabels } from '../i18n/tr'

// The status as a coloured pill: the colour is the state's meaning (D29).
defineProps<{ status: CampaignStatus }>()
</script>

<template>
  <span
    class="status"
    :class="status"
  >
    {{ statusLabels[status] }}
  </span>
</template>

<style scoped>
.status {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  font-size: 0.78rem;
  font-weight: 600;
  padding: 0.18rem 0.6rem;
<script setup lang="ts">
import { computed } from 'vue'

import { errorMessage } from '../i18n/errors'
import { countRunes, trimSpace } from '../text/count'
import CharCounter from './CharCounter.vue'

// The brief with its counter and, under the field, what is wrong with it
// (R1b): the length the server measures (trimmed, NFC code points), or the
// server's own refusal (serverError).
const props = withDefaults(defineProps<{ min?: number; max?: number; disabled?: boolean; serverError?: string }>(), {
  min: 10,
  max: 2000,
  disabled: false,
  serverError: '',
})
const brief = defineModel<string>({ required: true })

const trimmed = computed(() => trimSpace(brief.value))
const problem = computed(() => {
  if (props.serverError) return props.serverError
  const n = countRunes(trimmed.value)
  if (brief.value === '') return ''
  if (n === 0) return errorMessage('BRIEF_EMPTY')
  if (n < props.min) return errorMessage('BRIEF_TOO_SHORT', { min: props.min, length: n })
  if (n > props.max) return errorMessage('BRIEF_TOO_LONG', { max: props.max, length: n })
  return ''
})
</script>

<template>
  <div class="brief-editor">
    <label for="brief">Kampanya isteği (brief)</label>
    <p class="help">
      Kime, hangi kanaldan ve ne söylemek istediğinizi düz cümlelerle yazın. Kitleyi ve metni model bundan çıkarır; ikisini de sonra görüp düzeltebilirsiniz.
    </p>
    <textarea
      id="brief"
      v-model="brief"
      rows="5"
      :disabled="disabled"
      :aria-invalid="problem ? 'true' : 'false'"
      aria-describedby="brief-error"
      placeholder="Örnek: İstanbul'da sepetini bırakanlara %30 indirim hatırlatması gönder."
    />
    <div class="meta">
      <span class="hint">En az {{ min }}, en fazla {{ max }} karakter.</span>
      <CharCounter
        :text="trimmed"
        :min="min"
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rn \"segment_version_id = NULL\\|stale\\|brief_changed\\|outdated\" backend/internal/campaign/*.go | grep -v _test | head; grep -n \"brief\" docs/api.md | head -20",
 "description": "Check if brief edit invalidates segment"
}
```

#### Araç sonucu

```
backend/internal/campaign/content.go:131:// stale version, a running generation, a missing audience (409s) (R7, R33d).
backend/internal/campaign/generate.go:40://     and a free lease); a stale version never reaches the LLM;
backend/internal/campaign/repo.go:174:		approved_version = NULL, approved_segment_version_id = NULL, approved_content_version_id = NULL,
backend/internal/campaign/repo.go:242:// diagnose explains a CAS miss: unknown campaign, stale version (S7) or a
49:  "limits": { "brief_min": 10, "brief_max": 2000, "sms": 160, "email_subject": 80, "email_body": 5000 },
67:  --data-binary '{"brief": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'"'"'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."}'
77:{ "items": [{ "id": "…", "brief_excerpt": "…", "status": "draft", "channels": ["sms", "email"], "version": 1,
87:  "id": "…", "brief": "…", "channels": ["sms", "email"], "cta_url": null, "status": "draft", "version": 2,
120:Kampanyanın içeriği varsa ayrıntıda `content` (üç metin şablonu, `warnings`, en kötü durum uzunlukları `lengths`, `digest`, LLM ürettiyse `llm`) ve kitlesi varsa `content_env` (SMS altbilgisi, değişkenler ve geri dönüş metinleri, kanal bazında kitlenin en uzun değerlerinin uzunlukları, `bounds`) bulunur. Düzenleyici sayaçları `content_env` ile sunucuyla aynı biçimde hesaplar. Uyarılar her okumada güncel brief'e ve kampanya bağlantısına göre yeniden hesaplanır.
145:2. LLM'e yalnızca brief (JSON zarfı içinde), `segment.v1` şeması ve izinli değerler gider; alıcı verisi gitmez (R30d).
218:- **İçerik ve akış senaryoları** (mock): `wrong_discount` brief'teki indirim yerine %50 yazar (uyarılar `PERCENT_NOT_IN_BRIEF` ve `OFFER_MISSING`); `invented_link` gövdeye uydurma bir bağlantı ekler (`URL_NOT_IN_BRIEF`); `sms_too_long`, `sms_too_long_once` (onarım), `unknown_variable`; `stream_error`, `stream_error_once` (akış ortası hata, taslak atılır), `cut` (bağlantı `message_stop`'tan önce kopar), `slow_stream` (ilk bayt gecikir), `slow_thinking` (sessiz düşünme), `stall` (metin akarken susar), `ping_gap` (metin arasında yalnız `ping`). Akış senaryoları yalnızca akışlı çağrıyı etkiler; kitle adımı normal yanıt alır.
267:Uyarılar kaydı engellemez; onaydan önce açıkça kabul edilir (R12c, M4). Her uyarının `id`'si kararlıdır (`kod:alan:tür:değer`, örneğin `PERCENT_NOT_IN_BRIEF:sms_text:percent:50`; `OFFER_MISSING`'de alan yerine kanal, `UNSUBSCRIBE_TEXT`'te tür yok; `tür:değer` kısmı 64 kod noktasından uzunsa kısaltılıp özetiyle tamamlanır, D22), `params.field` ya da `params.channel` ve `params.value` taşır. Bir olgu brief'te aynı değerle geçiyorsa uyarı verilmez; kampanya bağlantısı (`cta_url`) brief'te verilmiş sayılır (D15).
```

### Araç çağrısı: Bash

```
{
 "command": "grep -n \"brief'i değiş\\|Brief değiş\\|brief değiş\\|eski brief\\|brief düzenle\" DECISIONS.md docs/*.md | head",
 "description": "Search docs for brief-change behaviour"
}
```

#### Araç sonucu

```
DECISIONS.md:835:| Güncellik | Uyarılar her okumada güncel brief ve bağlantıyla yeniden hesaplanır; sürüm satırı yazıldığı anınkileri denetim için saklar | Yalnızca saklananı göstermek | Brief değişince ekran bayat uyarı göstermez; onay da güncelini kabul eder |
DECISIONS.md:1139:| B10 | Segment değerlerini düzenleme akışı (uç, `If-Match`) yoktu; brief sürümlenmiyor ve onaya bağlı değildi (R5b, R5c). | Düşük | `PUT /api/campaigns/{id}/segment` (`If-Match`); brief değişikliği kampanya sürümünü artırır | D8, D13; mimari §3 |
docs/requirements.md:35:| R5 | F | Segment insan-okunur gösterilir ve düzeltilebilir | (a) Kural Türkçe koşul listesi olarak gösterilir (ör. "Şehir: İstanbul", "Son 30 günde sepete ekleme: en az 1", "Son 30 günde satın alma: yok"); bu metin LLM'in serbest açıklamasından değil, doğrulanmış kuraldan üretilir (test: mock kuralda `Ankara`, açıklamada "İstanbul" → UI "Ankara" gösterir); (b) brief düzenlenip kural yeniden üretilebilir, sayı kendiliğinden güncellenir; (c) mevcut koşulların değerleri (ör. şehir, gün sayısı) formla düzeltilebilir, sonuç aynı backend doğrulayıcısından geçer (Y7) | C §İş bağlamı ("son kararı insanın verdiği"), §Akış-3; T | | MVP | tamam |
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && sed -n 330,450p components/SendDashboard.vue",
 "description": "Read rest of SendDashboard template"
}
```

#### Araç sonucu

```
            </tr>
          </tbody>
        </table>
      </div>
      <p
        v-if="variantRows.some((r) => r.key.endsWith('_b'))"
        class="muted"
        data-test="ab-note"
      >
        A/B testinde her kişi hep aynı kolda kalır; kollar her dilin kitlesini yaklaşık yarı yarıya böler. Kazanan seçilemez: sahte sağlayıcı açılma ya da tıklama verisi üretmiyor.
      </p>
    </section>

    <section
      v-if="snap && !snap.expanding"
      class="card"
    >
      <div class="card-head">
        <h2>Sorunlar</h2>
        <span class="muted">Sağlayıcının "yavaşla" diyerek geri çevirdiği istek: {{ fmt.format(throttled) }}; her biri bekleme süresinden sonra yeniden denenir.</span>
      </div>
      <div
        v-if="Object.keys(snap.failure_reasons).length"
        class="reasons"
        data-test="failure-reasons"
      >
        <span class="label">Başarısızlık nedenleri</span>
        <span
          v-for="(n, reason) in snap.failure_reasons"
          :key="reason"
          class="chip bad"
        >{{ failureLabels[reason] ?? reason }}: {{ n }}</span>
      </div>
      <div
        v-if="Object.keys(snap.skip_reasons).length"
        class="reasons"
        data-test="skip-reasons"
      >
        <span class="label">Atlananlar</span>
        <span
          v-for="(n, reason) in snap.skip_reasons"
          :key="reason"
          class="chip"
        >{{ excludedLabels[reason] ?? reason }}: {{ n }}</span>
      </div>
      <p
        v-if="!Object.keys(snap.failure_reasons).length && !Object.keys(snap.skip_reasons).length"
        class="muted"
      >
        Başarısız ya da atlanan mesaj yok.
      </p>
      <details class="table">
        <summary>Ayrıntılı tablo</summary>
        <div class="table-wrap">
          <table>
            <thead>
              <tr>
                <th>Kanal</th>
                <th>Toplam</th>
                <th>Kuyrukta</th>
                <th>İşleniyor</th>
                <th>Tekrar denenecek</th>
                <th>Gönderildi</th>
                <th>Başarısız</th>
                <th>Atlandı</th>
                <th>İstek/sn</th>
                <th>Gönderildi/sn</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="r in rows"
                :key="r.name"
                :class="{ total: r.name === 'total' }"
                :data-test="`row-${r.name}`"
              >
                <td>{{ label(r.name) }}</td>
                <td>{{ r.total }}</td>
                <td>{{ r.pending }}</td>
                <td>{{ r.inFlight }}</td>
                <td>{{ r.retry }}</td>
                <td>{{ r.sent }}</td>
                <td>{{ r.failed }}</td>
                <td>{{ r.skipped }}</td>
                <td>{{ rate(r.requestsPerSecond) }}</td>
                <td>{{ rate(r.sentPerSecond) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <p class="muted">
          Hız sınırı: kanal başına saniyede {{ limit }} istek; tekrar denemeler de bu sınırdan pay alır.
        </p>
      </details>
    </section>
  </section>
</template>

<style scoped>
.dash {
  display: grid;
  gap: 1rem;
  min-width: 0;
}
.top {
  display: flex;
  flex-wrap: wrap;
  gap: 0.8rem 2rem;
  align-items: flex-end;
}
.spacer {
  flex: 1;
}
.big {
  font-size: 2.4rem;
  font-weight: 700;
  letter-spacing: -0.02em;
  line-height: 1.1;
}
.big small {
  font-size: 1rem;
```

### Araç çağrısı: Bash

```
{
 "command": "grep -n \"send_rate_per_second\\|rate_limit_per_second\\|provider_limit\" docs/api.md web/src/api/types.ts backend/internal/api/*.go | grep -v _test | head",
 "description": "Check send rate meta field meaning"
}
```

#### Araç sonucu

```
docs/api.md:54:  "send_rate_per_second": 90
docs/api.md:58:`send_rate_per_second` kanal başına gönderim hızı sınırıdır (`SEND_RATE_PER_SECOND`, D2); dashboard hızları bu sınırın yanında gösterir.
docs/api.md:307:- Mesajları worker gönderir: kanal başına saniyede en fazla `send_rate_per_second` istek, tekrar denemeler dahil (D2, D4). İzni gönderim sırasında kalkan alıcı atlanır (R6c).
web/src/api/types.ts:267:  send_rate_per_second?: number
backend/internal/api/campaigns.go:77:		"send_rate_per_second": a.sendRate,
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && sed -n 1,70p components/AudienceCounts.vue; sed -n 140,277p components/CampaignSummary.vue | grep -n \"href\\|button\\|next\" ",
 "description": "Read AudienceCounts and summary links"
}
```

#### Araç sonucu

```
<script setup lang="ts">
import type { ChannelName, Counts } from '../api/types'
import { channelLabels, excludedLabels } from '../i18n/tr'

// How many people a channel reaches and why the others are excluded (R4a),
// as a funnel (D29): all users → matching the rule → reachable per channel.
const props = defineProps<{ counts: Counts; channels: ChannelName[] }>()
const reasons = ['no_consent', 'invalid_contact', 'duplicate_address'] as const
const fmt = new Intl.NumberFormat('tr-TR')
// A bar is at least visible; the number beside it is the fact.
const width = (n: number) => `${Math.max(n > 0 ? 1.5 : 0, (n / Math.max(1, props.counts.total_users)) * 100)}%`
</script>

<template>
  <div class="counts">
    <div
      class="funnel"
      data-test="funnel"
    >
      <div class="row">
        <span>Bütün kullanıcılar</span>
        <span class="track"><span :style="{ width: width(counts.total_users) }" /></span>
        <span class="v num">{{ fmt.format(counts.total_users) }}</span>
      </div>
      <div class="row">
        <span>Kurala uyan</span>
        <span class="track"><span :style="{ width: width(counts.matched) }" /></span>
        <span class="v num">{{ fmt.format(counts.matched) }}</span>
      </div>
      <div
        v-for="ch in channels"
        :key="ch"
        class="row"
        :class="ch"
        :data-test="`reach-${ch}`"
      >
        <span>{{ channelLabels[ch] }}</span>
        <span class="track"><span :style="{ width: width(counts[ch].reachable) }" /></span>
        <span
          class="v num"
          aria-hidden="true"
        >{{ fmt.format(counts[ch].reachable) }}</span>
        <span class="sr">{{ channelLabels[ch] }}: {{ fmt.format(counts[ch].reachable) }} kişiye gidecek</span>
        <span class="why num">
          <template
            v-for="(r, i) in reasons"
            :key="r"
          >{{ i ? ' · ' : 'Gitmeyenler: ' }}{{ excludedLabels[r] }}: {{ fmt.format(counts[ch].excluded[r]) }}</template>
        </span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.counts {
  display: grid;
  gap: 0.7rem;
}
.funnel {
  display: grid;
  gap: 0.55rem;
}
.row {
  display: grid;
  grid-template-columns: 9.5rem minmax(0, 1fr) 4.5rem;
  gap: 0.75rem;
  align-items: center;
  font-size: 0.9rem;
  position: relative;
1:        :href="next.target"
2:        data-test="next-step"
5:        {{ next.text }}
9:        class="next waiting"
11:        data-test="next-step"
14:        {{ next.text }}
97:.next {
112:.next.waiting {
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && sed -n 78,140p components/LLMCallsPanel.vue",
 "description": "Read LLMCallsPanel list template"
}
```

#### Araç sonucu

```
      v-if="calls && calls.length"
      class="calls"
    >
      <li
        v-for="c in calls"
        :key="c.id"
        data-test="llm-call"
      >
        <p class="head">
          <strong>{{ llmStepLabels[c.step] ?? c.step }}</strong>
          · {{ c.attempt }}. çağrı ({{ llmKindLabels[c.kind] ?? c.kind }})
          · <span :class="c.outcome === 'valid' ? 'ok' : 'bad'">{{ llmOutcomeLabels[c.outcome] ?? c.outcome }}</span>
        </p>
        <p class="muted">
          {{ model(c) }}<template v-if="c.fallback_used">
            (yedek model)
          </template>
          · {{ c.latency_ms }} ms<template v-if="c.first_event_ms !== null">
            (ilk veri {{ c.first_event_ms }} ms)
          </template>
          · {{ tokens(c) }} · istem {{ c.prompt_version }}
        </p>
        <ul
          v-if="c.validation_errors.length"
          class="issues"
          data-test="llm-call-issues"
        >
          <li
            v-for="(e, i) in c.validation_errors"
            :key="i"
          >
            {{ fieldMessage(e.code, e.params) }} <code>{{ e.path }}</code>
          </li>
        </ul>
        <details v-if="c.raw_output">
          <summary>Modelin ham çıktısı</summary>
          <pre
            class="raw"
            data-test="llm-call-raw"
          >{{ c.raw_output }}</pre>
        </details>
      </li>
    </ol>
  </details>
</template>

<style scoped>
summary .hint {
  color: var(--muted);
  font-weight: 400;
  font-size: 0.85rem;
}
.card {
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 8px;
  padding: 1rem 1.2rem;
  margin: 1rem 0;
}
summary {
  cursor: pointer;
  font-weight: 600;
}
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && grep -rn \"Mock\\|mock\\|LLM\\|UCS\\|GSM\\|first_name\\|Türkçe A\\|Türkçe B\\|İngilizce B\" components views i18n | grep -v \"^.*//\" | grep -v \"import\\|llmStep\\|llmKind\\|llmOutcome\\|LLMCall\\|loadLLMCalls\\|LLMCallsPanel\" | head -30",
 "description": "Grep for technical terms in UI strings"
}
```

#### Araç sonucu

```
components/LiveDraft.vue:12:  { known: () => ['first_name', 'last_name', 'city'], streaming: false },
components/LiveDraft.vue:15:const names: Record<string, string> = { first_name: 'Ad', last_name: 'Soyad', city: 'Şehir' }
components/SegmentPanel.vue:33:const retryable = new Set(['LLM_OUTPUT_INVALID', 'LLM_UNAVAILABLE', 'LLM_TIMEOUT', 'GENERATION_IN_PROGRESS', 'VERSION_CONFLICT', 'NETWORK', 'UNAVAILABLE', 'INTERNAL'])
components/RecipientPreview.vue:94:          #{{ r.id }} {{ r.first_name }} {{ r.last_name }}
components/ContentEditor.vue:38:const firstNameFallback = computed(() => vars.value.find((v) => v.name === 'first_name')?.fallback ?? '')
components/ContentEditor.vue:105:const fieldNames: Record<string, string> = { first_name: 'Ad', last_name: 'Soyad', city: 'Şehir' }
components/ProviderBadge.vue:42:/* The mock model is marked: its texts do not come from Claude. */
i18n/errors.ts:32:  LLM_OUTPUT_INVALID: 'Model geçerli bir sonuç üretemedi ({attempts} deneme).',
i18n/errors.ts:33:  LLM_REFUSED: 'Model bu isteği yanıtlamadı. Brief metnini değiştirip tekrar deneyin.',
i18n/errors.ts:34:  LLM_UNAVAILABLE: 'Dil modeli şu an yanıt vermiyor. Biraz sonra tekrar deneyin.',
i18n/errors.ts:35:  LLM_TIMEOUT: 'Dil modeli zamanında yanıt vermedi. Tekrar deneyin.',
i18n/errors.ts:36:  LLM_REQUEST_REJECTED: 'Dil modeli isteği kabul etmedi. Sorun sürerse yöneticinize bildirin.',
i18n/errors.ts:37:  LLM_AUTH_FAILED: 'Dil modeli hesabına erişilemedi. Yöneticinize bildirin.',
i18n/errors.ts:79:  UNKNOWN_VARIABLE: '"{name}" tanınmayan bir değişken. Kullanılabilenler: first_name, last_name, city.',
i18n/errors.ts:101:const setNames: Record<string, string> = { en: 'İngilizce', tr_b: 'Türkçe B', en_b: 'İngilizce B' }
i18n/tr.ts:76:export const providerLabels: Record<string, string> = { mock: 'Deneme modeli', claude: 'Claude' }
i18n/tr.ts:78:  mock: 'Metinleri gerçek Claude değil, deneme için sahte bir model üretiyor.',
i18n/tr.ts:139:export const setLabels: Record<string, string> = { tr: 'Türkçe', en: 'İngilizce', tr_b: 'Türkçe B', en_b: 'İngilizce B' }
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && sed -n 150,200p views/CampaignListView.vue",
 "description": "Read rest of list template"
}
```

#### Araç sonucu

```
            :title="`Oluşturuldu ${istanbulTime(c.created_at)}`"
          >{{ istanbulShortTime(c.created_at) }}</span>
        </RouterLink>
      </li>
    </ul>
    <button
      v-if="next"
      type="button"
      class="more"
      :disabled="loading"
      @click="load(true)"
    >
      Daha fazla göster
    </button>
  </main>
</template>

<style scoped>
.title {
  display: flex;
  flex-wrap: wrap;
  gap: 0.6rem;
  justify-content: space-between;
  align-items: center;
}
.title h1 {
  margin: 0;
  font-size: 1.6rem;
}
.filters {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem;
}
.filters button {
  font-weight: 500;
  font-size: 0.82rem;
  border-radius: 999px;
  padding: 0.3rem 0.8rem;
}
.filters button[aria-pressed='true'] {
  background: var(--fg);
  border-color: var(--fg);
  color: var(--bg);
}
.empty {
  background: var(--surface);
  border: 1px dashed var(--line-strong);
  border-radius: var(--radius);
  padding: 1.5rem;
  color: var(--muted);
```

### Araç çağrısı: SubagentHandback

```
{
 "message": "## Vue arayüzü salt okunur denetimi (web/src)\n\nHiçbir dosya değişmedi. npm, make, docker ya da test çalıştırılmadı. CLAUDE.md, DECISIONS (D7, D13, D23, D27–D30) ve docs/api.md'nin ilgili bölümleri okundu. Sonuçların hepsi kod okumasına dayanıyor; tarayıcıda denenmedi.\n\n### Bulgular (önem sırasıyla)\n\n| # | Önem | Yer (dosya:satır) | Kusur | Senaryo | Güven | Yeni mi / belgeli mi |\n|---|---|---|---|---|---|---|\n| 1 | Yüksek | stores/campaign.ts:65-85, views/CampaignView.vue:155-159 | `load()` id değişince `detail`'i temizlemiyor. Yeni sayfa, yanıt gelene kadar önceki kampanyayı gösteriyor ve onun düğmelerini çalıştırıyor. | A açılır, listeye dönülür, B açılır (ya da \"Yeni kampanya\" ile B oluşturulur). `/kampanyalar/B` adresinde A'nın başlığı, durumu ve düğmeleri görünür. A gönderimdeyse A'nın dashboard'u kısa süre için A'ya EventSource bile açar. Yavaş ağda \"Şimdi gönder\" A'ya gider. | Okunarak doğrulandı | Yeni (D13 revizyonu kampanya değişiminin çözüldüğünü söylüyor) |\n| 2 | Yüksek | components/ContentPanel.vue:98, :222 | \"İçeriği yeniden üret\", düzenleyicide kaydedilmemiş değişiklik varken de açık. Tıklanınca düzenleyici kapanıyor ve düzenlemeler uyarısız kayboluyor. | Pazarlamacı metni düzeltir, kaydetmeden \"yeniden üret\"e basar. Düzenlemeleri gider, üretim başarısız olsa bile geri gelmez. | Okunarak doğrulandı | Yeni. Dil ve A/B seçeneği aynı neden için kapatılmıştı (D30 inceleme düzeltmesi); bu yol açık kaldı. |\n| 3 | Orta | Bütün kampanya sayfası (`onBeforeRouteLeave` ya da `beforeunload` hiç yok); ContentEditor.vue:132-138 | Kaydedilmemiş içerik, brief taslağı ve segment değer formu sayfadan çıkınca sessizce kayboluyor. | Metin düzenlenirken üst menüden \"Kampanyalar\" ya da \"Yeni kampanya\" tıklanır, sekme kapatılır ya da sayfa yenilenir. Uyarı çıkmaz. | Okunarak doğrulandı | Yeni |\n| 4 | Orta | ApprovalPanel.vue:132; ContentEditor.vue:281; SendDialog.vue:98-102; SchedulePanel.vue:66-78; campaign.ts:279 | 409 sonrası çıkış yok. VERSION_CONFLICT metni \"Güncel hâlini yükleyip tekrar deneyin\" diyor ama yükleme düğmesi yok. Gönder'in \"Tekrar dene\"si aynı sürüm ve aynı anahtarla aynı 409'u tekrarlıyor. | B sekmesi düzenleme yapar. A'da Onayla, içerik kaydı, Gönder ya da Planla hep 409 alır; Gönder'in \"Tekrar dene\"si döngüye girer. Tek çıkış tarayıcıyı yenilemek, bu da düzenlemeleri kaybettirir. AUDIENCE_EMPTY ve INVALID_TRANSITION için de aynı. | Okunarak doğrulandı | Yeni. D13 revizyonu bunu yalnızca segment formu için çözdü. |\n| 5 | Orta | SchedulePanel.vue:39; ApprovalPanel.vue:34-43, :185; SegmentPanel.vue:31-32 | Bu sekmenin kendi içerik akışı diğer panellerin \"kapalı\" hesabına girmiyor. `store.generating` yalnızca kitleyi kapsıyor; `generation.in_progress` yüklemeden kalma bir değer. | Onaylı kampanyada içerik yeniden üretilirken \"Şimdi gönder\", \"İleri bir zamana planla\", \"Onayla\" ve \"Kitleyi yeniden çıkar\" açık kalıyor; sunucu 409 GENERATION_IN_PROGRESS dönüyor. \"Değerleri düzelt\", brief ve kanal da açık; kaydedilirse ücretli sonuç atılıyor. | Okunarak doğrulandı | Kısmen belgeli: sonucun atılması D13'ün bedeli. Arayüzün planlamayı kapatması (D28) ve dil/A-B'nin kapalı olması (D30) ile tutarsız. |\n| 6 | Orta | CampaignView.vue:102-104 | Brief kaydedilince eski kitle ve içerik olduğu gibi kalıyor; \"kitle eski brief'ten çıkarıldı\" uyarısı yok. | Brief'te İstanbul, Ankara yapılır ve kaydedilir. Kitle kartı hâlâ İstanbul gösterir; onaylanıp İstanbul'a gönderilebilir. Yalnızca oran ve tutar gibi içerik uyarıları güncelleniyor. | Okunarak doğrulandı | Yeni (belgelenmemiş) |\n| 7 | Orta | SegmentPanel.vue:24, :73-89, :31, :209-218; ContentPanel.vue:55-61; campaign.ts:67 | Kitle hatası bileşenin kendi içinde tutuluyor. Üretim sürerken listeye gidip dönülürse hata eski (kapanmış) bileşene düşüyor ve yeni sayfada görünmüyor. Süre sayacı \"0 sn\"de donuyor. Aynı sekmede içerik akarken dönülürse Kitle kartı \"başka bir sekmede üretim sürüyor\" diyor ve 2 sn'de bir okuma yapıyor. | \"Kitleyi çıkar\", sonra liste, sonra geri: model hata verir, sayfa açıklamasız başa döner. İçerik akarken aynı gidip dönüşte: üstte \"başka sekmede\" yazar, altta akış bu sekmede sürer. | Okunarak doğrulandı | Yeni |\n| 8 | Düşük | CampaignView.vue:136-139, :202-203 | Sürüm çakışmasında \"Tekrar dene\" kampanyayı yeniden yüklüyor ama açık brief düzenleyicisini kapatmıyor. | Öbür sekmenin brief değişikliği görülmeden eski taslak yeni sürümle kaydedilebilir. Segment formunda S7 için kapatılan açığın aynısı. | Okunarak doğrulandı | Yeni |\n| 9 | Düşük | ContentPanel.vue:195-204; campaign.ts:233-242 | İçerik üretimi hatası elle içerik kaydedildikten sonra da ekranda kalıyor. \"Tekrar dene\" yeni üretim başlatıp elle yazılan metnin üstüne yazıyor. LLM_REFUSED gibi tekrarı anlamsız hatalarda da \"Tekrar dene\" var. | Model hata verir, pazarlamacı metni elle yazıp kaydeder. Eski hata kutusu durur; \"Tekrar dene\" ücretli bir çağrı yapıp elle yazılanı değiştirir. | Okunarak doğrulandı | Yeni |\n| 10 | Düşük | i18n/tr.ts:139, :162; i18n/errors.ts:101-108; SendDashboard.vue:89, :99 | Set adları ekranlar arasında farklı. Sekmede \"Türkçe A\" ve \"İngilizce A\"; uyarı ve hata metinlerinde öneksiz ya da \"İngilizce\". Dashboard yalnızca mesajı olan setlere bakıyor; B kolu boşsa \"İngilizce A\" yerine \"İngilizce\" yazıyor. | A/B'li kampanyada İngilizce A'nın uyarısı \"İngilizce SMS: …\" diye geliyor. | Okunarak doğrulandı | Yeni (D30 önizlemeyi düzeltti, diğerleri kaldı) |\n| 11 | Düşük | errors.ts:79 | UNKNOWN_VARIABLE metni \"first_name, last_name, city\" yazıyor. | Arayüz değişkenleri \"+ Ad\" düğmesiyle veriyor (D29 dil kararı). | Okunarak doğrulandı | Yeni |\n| 12 | Düşük | ContentEditor.vue:62-65, :95-101; text/count.ts:56-69 | SMS parça sayısı `{{first_name}}`'i yazıldığı gibi sayıyor; `{` ve `}` GSM'de 2 septet. \"En az N parça\" fazla çıkabiliyor. | ASCII metin ve kısa adla gerçekte 1 parça giden SMS için \"en az 2 parça\" yazılabilir. | Olası | Yeni |\n| 13 | Düşük | RecipientPreview.vue:34-49 | Önizleme isteklerinin sırası korunmuyor. | Alıcı hızlıca A'dan B'ye değiştirilir; geç gelen A yanıtı B seçiliyken gösterilir. | Okunarak doğrulandı | Yeni |\n| 14 | Düşük | SendDashboard.vue:23-38; api/live.ts | Gönderim bitince de EventSource açık kalıyor; sunucu her açık sayfa için 500 ms'de bir sorgu yapıyor. | Tamamlanmış kampanya sayfası açık bırakılır. | Okunarak doğrulandı | Yeni (bağlantı sınırı D7'de belgeli) |\n| 15 | Düşük | SendDashboard.vue:113, :293, ~422 | Grafik çizgisi ve metin \"sınır 90/sn\" diyor; case'in sınırı 100. D2'ye göre 91–100 arası tepe olağan ama grafikte \"sınırı aşmış\" görünüyor. | İnceleyen ya da pazarlamacı tepe 96'yı ihlal sanar. | Okunarak doğrulandı | Belgeli (D2, api.md) ama yanıltıcı |\n| 16 | Düşük | campaign.ts:276-289; SendDialog.vue:47-58 | Gönderin ardından yapılan `refresh()` hatası yutuluyor. | Gönderim başlar ama sayfa \"Onaylandı\"da kalır. Tekrar \"Şimdi gönder\" yeni anahtarla 409 alır, \"Kampanya bu durumdayken…\" yazar. | Okunarak doğrulandı | Yeni |\n| 17 | Düşük | CampaignView.vue:285-294; LanguageToggle ve ABToggle | Seçenekler kapalıyken neden söylenmiyor (yalnızca soluk görünüyor). Onaylı kampanyada tek tıklama onayı uyarısız kaldırıyor. | — | Okunarak doğrulandı | Onayın kalkması belgeli (D8, D30); açıklamasız kapalılık yeni |\n| 18 | Düşük | CampaignSummary.vue:49-50 | Onaylı ve kaydedilmemiş değişiklik varken \"Sıradaki adım\" \"Gönderin\" diyor. | Gönder ise bekliyor. Aynı yerde \"Onaylandı: metin… kilitli\" yazıyor ama metin düzenlenebiliyor. | Okunarak doğrulandı | Yeni |\n| 19 | Düşük | NewCampaignView.vue:167 | Brief 2000'i aşınca alttaki ipucu \"en az 10 karakter yazın\" diyor. | Alandaki \"en fazla\" mesajıyla çelişiyor. | Okunarak doğrulandı | Yeni |\n| 20 | Düşük | CampaignListView.vue:92-95 | \"Daha fazla göster\" hata verirse \"Tekrar dene\" `load()` çağırıyor ve listeyi ilk sayfaya döndürüyor. | — | Okunarak doğrulandı | Yeni |\n| 21 | Düşük | SegmentValueForm.vue:79-98; errors.ts:105-108 | Boş bırakılan sayı alanının hatası alanı söylemiyor (\"Değerin türü yanlış.\"). | — | Olası | Yeni |\n\n### Orta ve üstü için kısa ayrıntı\n\n1. **Önceki kampanya yeni adreste görünüyor.** `load()` yalnızca içerik akışını sıfırlıyor; `detail` yeni yanıt gelene kadar eski kampanyada kalıyor. `CampaignView` ise \"Yükleniyor\"u yalnızca `detail` boşken gösteriyor. Bütün eylemler `detail.id` ve `detail.version` ile gittiği için o arada yapılan tıklama önceki kampanyaya gider. Çözüm önerisi: id değişince `detail`'i boşaltmak ya da `detail.id !== props.id` iken sayfayı yükleniyor saymak. Alternatif: eski kampanyayı göstermeye devam edip bütün eylem düğmelerini kapatmak.\n2. **Yeniden üret, kaydedilmemiş düzenlemeyi siler.** Düğme yalnızca elle yazma kipinde kirli düzenlemeye bakıyor. Öneri: değişiklik varken düğmeyi kapatıp nedenini yazmak; dil seçeneğinde de böyle yapılıyor. Alternatif: onay sorusu (\"Kaydedilmemiş değişiklikler silinecek\").\n3. **Sayfadan çıkış koruması yok.** `contentDirty`, brief düzenleme kipi ve segment formu bilgisi zaten var. Bunlara bağlı bir `onBeforeRouteLeave` ile `beforeunload` eklenebilir.\n4. **409 çıkmazı.** Yalnızca `SegmentPanel` ve `CampaignView.saveError` yeniden yükleme sunuyor. Onay, içerik kaydı, Gönder ve Planla'da VERSION_CONFLICT ya da başka bir 409 gelince kullanıcı sayfada kalıyor. Gönder'in \"Tekrar dene\"si aynı anahtar ve aynı sürümle aynı 409'u alıyor. Öneri: 409'da `refresh()` ve \"Güncel hâlini yükle\" düğmesi; içerik düzenleyicisinde taslak korunarak.\n5. **Kendi akışı \"kapalı\" hesabına girmiyor.** `working` yalnızca `CampaignView`'da var ve yalnızca dil ve A/B seçeneklerine veriliyor. Onay, Gönder, Planla ve kitle düğmeleri `store.content.status`'a bakmıyor; sunucu reddediyor ya da ücretli sonuç atılıyor. Sonucun atılması D13'te bedel olarak yazılı; düğmelerin açık kalması belgelenmemiş.\n6. **Brief değişince kitle eski kalıyor.** Sunucu segmenti ve içeriği koruyor; arayüz bunu söylemiyor. Öneri: brief kaydından sonra Kitle kartında \"Kitle önceki brief'ten çıkarıldı; yeniden çıkarın\" notu. Alternatif: brief değişince sunucunun segmenti düşürmesi (davranış değişikliği olur, D8 ve D13'e yazılması gerekir).\n7. **Gidip dönünce kitle hatası kayboluyor.** Kitle hatası ve süre sayacı bileşenin içinde. Hata store'a, içerik akışındaki `content.error` gibi taşınabilir; süre başlangıç anından hesaplanabilir. \"Başka sekmede\" metni, akış bu sekmede sürüyorsa gösterilmemeli.\n\n### Belgeli bedeller (yeni sorun sayılmadı)\n- D13: üretim sürerken yapılan düzenleme sonucu atar; ilgili kampanyalar arası eşzamanlı düzenleme çakışması bilinçli.\n- D7: 500 ms gecikme ve HTTP/1.1'de tarayıcı başına 6 bağlantı.\n- D29: hız grafiği yenileyince sıfırlanır; dar ekranda özet sütunu yok; arama yok.\n- D28: İstanbul saati sabit +03:00; tahmin planlandığı anın sayısı; plan sırasında düzenleme yok.\n- D30: md5 bölmesi küçük kitlede %50'den sapar; tarih ve son gün kontrolleri İngilizcede çalışmaz.\n- D2: dashboard'daki sınır 90/sn olarak gösterilir.\n\n### Temiz çıkanlar\n- Türkçe büyük/küçük harf: `toLowerCase`, `toUpperCase`, `trim()` hiç yok.\n- Sayım: her yerde kod noktası ve NFC kullanılıyor; UCS-2'deki `.length` doğru.\n- Saatler her yerde İstanbul saatiyle gösteriliyor.\n- `v-html` yok.\n- Zamanlayıcılar ve EventSource kapanışta temizleniyor; yeniden bağlanma fırtınası yok (sunucu akışı kapatmıyor, bekleme 2 sn'de sınırlı).\n- Onay, Gönder, Planla, iptal ve oluşturma çift tıklamaya karşı korunuyor (düğme kapalı ya da aynı Idempotency-Key).\n- Liste süzgecinde ve sayfa yüklemelerinde geç gelen yanıt önleniyor.\n"
}
```

#### Araç sonucu

```
{"success":true,"message":"Report delivered to your caller."}
```
