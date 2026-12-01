# Ajan 37: code-reviewer — Review UI redesign changes

Başlangıç 2026-12-01 11:09:27 · model claude-opus-5-5 · ana oturumdaki çağrı `toolu_01P7ZwHV5VCWXtysx2g9H7oM`

## Görev · 2026-12-01 11:09:27

Review the uncommitted UI redesign (D29 in DECISIONS.md) of the Smart Campaign Composer repo at ~/Desktop/case_study_claude. Apply your seven-point checklist, plus these for this change: no v-html/innerHTML (R30b); counting and cutting by code point, no toLowerCase/toUpperCase/trim() in JS (CLAUDE.md "Karakter limitleri"); Turkish UI text; behaviour regressions against the old components (look for removed information, broken data-test hooks the tests or web/e2e/sample-brief.e2e.ts use, accessibility regressions such as lost labels or focus, state that can go stale); the new server-side list status filter (SQL parameterized, validation); and whether tests were weakened.

Changed files (read them; you cannot run git):
Backend: backend/internal/api/api_test.go (TestListFiltersByStatus), backend/internal/api/campaigns.go (listCampaigns), backend/internal/campaign/repo.go (func list), backend/internal/campaign/service.go (List).
Web new: web/src/styles/base.css, web/src/text/title.ts, web/src/components/StepRail.vue, CampaignSummary.vue, LiveDraft.vue, web/src/__tests__/redesign.spec.ts.
Web changed: web/src/main.ts, App.vue, views/CampaignView.vue, CampaignListView.vue, NewCampaignView.vue, components/SendDashboard.vue, AudienceCounts.vue, ContentEditor.vue, ContentPanel.vue, ApprovalPanel.vue, SegmentPanel.vue, SchedulePanel.vue, SendDialog.vue, StatusBadge.vue, ProviderBadge.vue, ChannelToggles.vue, BriefEditor.vue, RuleList.vue (and colour-only changes in CharCounter, ContentWarnings, ErrorBanner, LLMCallsPanel, RecipientPreview, SegmentValueForm, SegmentWarnings), web/src/__tests__/campaign-list.spec.ts (two selectors changed because the list item now holds title + meta and the first button is a filter), web/src/__tests__/send-flow.spec.ts (two tests added), web/e2e/sample-brief.e2e.ts (scroll to top before screenshots).

Report findings ranked by severity with file:line, what breaks and a concrete scenario. Do not edit files.

## Görev · 2026-12-01 11:09:27

<system-reminder>
Your final report is delivered through SubagentHandback: when your work is complete, call SubagentHandback({message: <your full report>}). The call ends your run, so make it your last step. Only a SubagentHandback call reaches your caller as your result; plain text you write at the end is not delivered.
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

### Araç çağrısı: Grep

```
{
 "pattern": "D29",
 "path": "~/Desktop/case_study_claude/DECISIONS.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
3:[Omitted long matching line]
43:| D29 | Arayüz düzeni ve görsel sistem | Adım çubuğu, iki sütun (iş ve özet), kitle hunisi, yazarken önizleme; gönderim başlayınca dashboard üstte, kurulum katlanır; renk belirteçleri, açık ve koyu tema; liste sunucuda duruma göre süzülür | Kabul |
995:## D29 — Arayüz düzeni ve görsel sistem
```

### Araç çağrısı: Grep

```
{
 "pattern": "func \\(s \\*Service\\) List|func list|func \\(h \\*handler\\) listCampaigns|func.*listCampaigns",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/api/campaigns.go:246:func (a *API) listCampaigns(w http.ResponseWriter, r *http.Request) {
backend/internal/campaign/repo.go:422:func list(ctx context.Context, q Query, limit int, after *cursor, status string) ([]Summary, error) {
backend/internal/campaign/service.go:314:func (s *Service) List(ctx context.Context, limit int, rawCursor, status string) ([]Summary, string, error) {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 995,
 "limit": 60
}
```

#### Araç sonucu

```
995	## D29 — Arayüz düzeni ve görsel sistem
996	
997	- **Bağlam:** Faz 5'in sonunda arayüz işlevsel ama zayıftı: tek uzun sayfa, adım duygusu yok, bütün düğmeler aynı koyu gri, kitle ve gönderim sayıları madde listelerinde kayboluyor, gönderimden sonra gri düzenleyiciler dashboard'un üstünde kalıyor, dashboard on sütunlu bir tablo. Kullanıcı önce tıklanabilir bir taslak (mockup) gördü ve yönü onayladı.
998	- **Karar ve alternatifler:**
999	
1000	| Konu | Karar | Alternatif | Neden |
1001	|---|---|---|---|
1002	| Kapsam | Akış ve görsel sistem birlikte: adım çubuğu, iki sütunlu kampanya sayfası, kitle hunisi, yazarken önizleme, yeni dashboard, liste süzgeci, örnek brief'ler | Yalnızca cila (renk, düğme hiyerarşisi, dashboard'u üste almak) | Sorun görünüşten çok akıştı: pazarlamacı nerede olduğunu ve ne gideceğini görmüyordu. Kullanıcının seçimi |
1003	| Adımlar | Brief → Kitle → İçerik → Onay → Gönderim; her adımın durumu (bitti, sıradaki, açık, kilitli) yalnızca kampanyadan türetilir, panele bağlantıdır | Sihirbaz (adım adım ayrı ekranlar) | Sihirbaz geri dönüp düzeltmeyi zorlaştırır; tek sayfa her şeyi gösterir, çubuk yeri söyler |
1004	| Başlık | Kampanyanın adı yok; sayfa brief'in ilk cümlesiyle, en çok 80 kod noktası, kelimede kesilerek başlar (`campaignTitle`) | Ad alanı eklemek | Veri modeli ve API değişmez; ad ileride eklenebilir |
1005	| Özet sütunu | Sağda yapışkan: gidecek kişi sayıları, toplam mesaj ve sunucunun hazır olma (readiness) engelleri; dar ekranda gizlenir (adım çubuğu ve onay paneli aynı bilgiyi taşır) | Özeti üstte tekrar etmek | Ne gideceği her an görünür; eylemler kendi adımında kalır |
1006	| Önizleme | Düzenleyicinin yanında yazarken güncellenen SMS balonu ve e-posta kartı; değişkenler adlarıyla çip olarak (Ad, Soyad, Şehir). Gerçek alıcıyla render sunucunun önizlemesinde kalır | Değişkenleri örnek bir adla doldurmak | Örnek ad, uydurma bir alıcı gösterir; sayaçlar zaten en uzun değeri ölçer. Hepsi metin olarak basılır (R30b) |
1007	| Gönderimden sonra | Dashboard sayfanın başına geçer; brief, kitle ve içerik katlanmış bir "Kurulum" bölümüne girer | Sırayı korumak | Gönderim başladıktan sonra düzenlenemeyen şeyler ekranın çoğunu kaplıyordu |
1008	| Dashboard | Toplam gönderilen ve ilerleme, durum çubuğu (gönderildi, atlandı, tekrar, başarısız), kanal başına kart ve sınır çizgisiyle saniyelik istek grafiği, sorunlar çip olarak; ayrıntılı tablo katlanmış olarak kalır | Yalnızca tablo | Hız sınırı case'in kesin kuralı; grafik onu sınırla yan yana gösterir. Tablo R20c'nin toplam tutarlılığı ve testler için durur |
1009	| Görsel sistem | `web/src/styles/base.css`: renk belirteçleri (açık ve koyu tema, `prefers-color-scheme`), anlamlı renkler (iyi, uyarı, hata) vurgu renginden ayrı, kanal renkleri; düğmeler varsayılan ikincil, adımın ana eylemi `primary`. Bileşenlerde sabit renk yok | Bir bileşen kütüphanesi (Vuetify, PrimeVue) | Bağımlılık ve imaj büyümez; mevcut testlerin `data-test` kancaları değişmez |
1010	| Liste | Durum süzgeci sunucuda (`GET /api/campaigns?status=`); arama yok | İstemcide süzmek; brief içinde arama | İstemcide süzmek yalnızca yüklenen sayfayı süzer. Arama SQL'de Türkçe büyük/küçük harf katlama gerektirir (`ILIKE` İ/ı'yı yanlış katlar); kapsam dışı bırakıldı |
1011	
1012	- **Kanıt:** `redesign.spec.ts` (başlık, adım çubuğu, özet, huni, yazarken önizleme, liste süzgecinin isteği, örnek brief), `send-flow.spec.ts` (kanal kartı ve grafik, dashboard'un üstte ve kurulumun katlı olması), `TestListFiltersByStatus`; tarayıcıda 1280 ve 375 px, açık ve koyu tema; `make e2e` yeni arayüzde geçti; README ekran görüntüleri yeniden alındı.
1013	- **Bedel:** Hız grafiği yalnızca sayfa açıkken gelen anlık görüntülerden çizilir; yenileyince baştan başlar. Özet sütunu dar ekranda gösterilmez. Arama yok.
1014	- **İlgili:** R4a, R8d, R10f, R20, R30b, R39; D7, D28.
1015	- **Durum:** Kabul (2026-12-01; kullanıcı taslağı onayladı).
1016	
1017	---
1018	
1019	## Review soruları (requirements.md Ek B)
1020	
1021	1. **Neden Claude'a salt-okunur bir replikada SQL yazdırmadık?** (D5)
1022	   - Salt-okunur SQL bile her sütunu okuyabilir; kişisel veriye erişim açılır.
1023	   - İzin filtresi sorgudan çıkarılabilir; pahalı sorgular servis dışı bırakmaya yol açabilir.
1024	   - Üretilen SQL'in anlamı doğrulanamaz ve kullanıcıya insan-okunur gösterilemez.
1025	   - DSL ise beyaz liste, kanonikleştirme, açıklanabilirlik ve zorunlu izin filtresi sağlar.
1026	2. **Gönderim "exactly-once" mı?** (D3) Ağ üzerinden kesin "bir kez" garanti edilemez.
1027	   - Teslim at-least-once'tır; idempotent alıcıyla birlikte etkin olarak bir kez olur.
1028	   - Belirsiz sonuçlar anahtar tekrarıyla çözülür; tekrarlar DB kısıtları ve korunan yazımlarla emilir.
1029	3. **Hız sınırlayıcı worker'lar arasında nasıl paylaşılıyor; retry'lar dahil mi?** (D2) Kanal başına tek bir Postgres satırı tüm worker'ların slotlarını dağıtır. Retry'lar da slot alır. Slot zamanları DB saatinden gelir; worker'lar göreli bekler.
1030	4. **1 milyon alıcıda ne olur?** (D1, D2, architecture.md §9)
1031	   - Kitle partilerle oluşturulur.
1032	   - 100/sn'de kanal başına yaklaşık 2,8 saat sürer.
1033	   - Sayılar indeksli toplu sorgudan, büyüdükçe sayaç tablolarından gelir.
1034	   - Hızlanmak için limitleyici anahtarı (sağlayıcı hesabı, kanal) olur ve rota sayısı artırılır.
1035	5. **Key olmadan prompt'ların çalıştığını nereden biliyorsunuz?** (D6) Prompt kalitesini bilmiyoruz; bunu açıkça sınırlama olarak yazıyoruz.
1036	   - Bildiklerimiz:
1037	     - istek biçiminin geçerli olduğu (mock gerçek API'nin 400'lerini döndürür);
1038	     - yanıtın doğru ayrıştırıldığı (wire uyumlu mock, SDK'nın kendi ayrıştırıcısı);
1039	     - geçersiz çıktının yakalandığı (doğrulama katmanı).
1040	   - Kalite için: key ile tek komutluk smoke test (R28f) ve golden brief değerlendirme seti (R59, bonus).
1041	6. **İYS / "RET" ret metni 160 karakter sınırına nasıl sığar?** (D15, Y25)
1042	   - Yapılandırılabilir SMS altbilgisi 160 sayımına dahildir.
1043	   - Prompt'a verilen karakter bütçesi altbilgi kadar düşer.
1044	   - Yasal süreç kapsam dışı.
1045	7. **Claude ile insan ayrıştığında ne olur?** (D8, D13, R13g)
1046	   - Son karar insanındır. İnsanın her düzenlemesi yeni bir sürüm olur ve aynı doğrulayıcılardan geçer.
1047	   - Yumuşak uyarılar gerekçeyle kabul edilebilir.
1048	   - Sert kurallar (160/80, izin, şema) hiçbir koşulda geçilemez.
1049	8. **Gerçek sağlayıcı idempotency desteklemiyorsa tekillik nasıl korunur?** (D3, D4)
1050	   - Retry'dan önce istemci referansıyla durum sorgulanır.
1051	   - Bu da yoksa belirsiz sonuçlarda retry yapılmaz (at-most-once): mesaj `failed(outcome_unknown)` olur ve mutabakata bırakılır.
1052	   - Bu, bir mesajı kaybetme riskini iki kez göndermeye tercih etmektir; izin ve itibar açısından doğru taraf budur.
1053	
1054	---
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/campaigns.go",
 "offset": 235,
 "limit": 50
}
```

#### Araç sonucu

```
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
248		items, next, err := a.campaigns.List(r.Context(), limit, r.URL.Query().Get("cursor"), r.URL.Query().Get("status"))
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
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/repo.go",
 "offset": 400,
 "limit": 70
}
```

#### Araç sonucu

```
400	}
401	
402	func nullableInt(n int) *int {
403		if n == 0 {
404			return nil
405		}
406		return &n
407	}
408	
409	// Summary is one row of the campaign list.
410	type Summary struct {
411		ID        string    `json:"id"`
412		Brief     string    `json:"brief_excerpt"`
413		Status    Status    `json:"status"`
414		Channels  []string  `json:"channels"`
415		Version   int       `json:"version"`
416		CreatedAt time.Time `json:"created_at"`
417		UpdatedAt time.Time `json:"updated_at"`
418		// SendAt is the planned moment of a scheduled campaign (D28).
419		SendAt *time.Time `json:"send_at"`
420	}
421	
422	func list(ctx context.Context, q Query, limit int, after *cursor, status string) ([]Summary, error) {
423		args := []any{limit, status}
424		where := "WHERE ($2 = '' OR status = $2)"
425		if after != nil {
426			args = append(args, after.CreatedAt, after.ID)
427			where += " AND (created_at, id) < ($3, $4)"
428		}
429		rows, err := q.Query(ctx, `SELECT id::text, brief, status, channels, version, created_at, updated_at,
430			       CASE WHEN status = 'scheduled' THEN send_at END
431			FROM campaigns `+where+` ORDER BY created_at DESC, id DESC LIMIT $1`, args...)
432		if err != nil {
433			return nil, fmt.Errorf("list campaigns: %w", err)
434		}
435		return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Summary, error) {
436			var (
437				s      Summary
438				status string
439			)
440			err := row.Scan(&s.ID, &s.Brief, &status, &s.Channels, &s.Version, &s.CreatedAt, &s.UpdatedAt, &s.SendAt)
441			s.Status = Status(status)
442			return s, err
443		})
444	}
445	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/service.go",
 "offset": 300,
 "limit": 40
}
```

#### Araç sonucu

```
300		}
301		out := make(map[string]any, len(p))
302		for k, v := range p {
303			if k != "detail" {
304				out[k] = v
305			}
306		}
307		if len(out) == 0 {
308			return nil
309		}
310		return out
311	}
312	
313	// List returns campaigns newest first. The cursor is opaque to clients.
314	func (s *Service) List(ctx context.Context, limit int, rawCursor, status string) ([]Summary, string, error) {
315		if limit <= 0 || limit > 100 {
316			limit = 20
317		}
318		// D29: an optional status filter, one of the state machine's statuses.
319		if status != "" && !slices.Contains(Statuses, Status(status)) {
320			return nil, "", apperr.New(apperr.ValidationFailed, "unknown status").WithFields([]apperr.Field{
321				{Path: "/status", Code: jsonx.CodeSchemaViolation, Params: map[string]any{"enum": Statuses}}})
322		}
323		var after *cursor
324		if rawCursor != "" {
325			c, err := decodeCursor(rawCursor)
326			if err != nil {
327				return nil, "", apperr.New(apperr.ValidationFailed, "invalid cursor")
328			}
329			after = &c
330		}
331		items, err := list(ctx, s.db, limit+1, after, status)
332		if err != nil {
333			return nil, "", err
334		}
335		next := ""
336		if len(items) > limit {
337			items = items[:limit]
338			last := items[len(items)-1]
339			next = encodeCursor(cursor{CreatedAt: last.CreatedAt, ID: last.ID})
```

### Araç çağrısı: Grep

```
{
 "pattern": "TestListFiltersByStatus",
 "path": "~/Desktop/case_study_claude/backend/internal/api/api_test.go",
 "output_mode": "content",
 "-A": 60
}
```

#### Araç sonucu

```
392:func TestListFiltersByStatus(t *testing.T) {
393-	d := testdb.Seeded(t)
394-	s := start(t, d)
395-	approved := s.approved()
396-	draft := s.create(sampleBrief).body["id"].(string)
397-	page := s.do("GET", "/api/campaigns?status=approved", "", nil)
398-	items := page.body["items"].([]any)
399-	if len(items) != 1 || items[0].(map[string]any)["id"] != approved {
400-		t.Fatalf("approved filter: %s", page.raw)
401-	}
402-	page = s.do("GET", "/api/campaigns?status=draft&limit=1", "", nil)
403-	if items := page.body["items"].([]any); len(items) != 1 || items[0].(map[string]any)["id"] != draft {
404-		t.Fatalf("draft filter: %s", page.raw)
405-	}
406-	expectCode(t, s.do("GET", "/api/campaigns?status=nope", "", nil), 422, "VALIDATION_FAILED")
407-}
408-
409-// R28g: the UI can show which LLM provider is active.
410-func TestMeta(t *testing.T) {
411-	s := start(t, testdb.Seeded(t))
412-	m := s.do("GET", "/api/meta", "", nil)
413-	if m.status != 200 || m.body["llm"].(map[string]any)["provider"] != "mock" {
414-		t.Fatalf("meta: %s", m.raw)
415-	}
416-	if !strings.Contains(m.raw, `"code":"istanbul"`) || !strings.Contains(m.raw, `"cart_add_count"`) {
417-		t.Fatalf("meta lacks cities or fields: %s", m.raw)
418-	}
419-}
420-
421-// D15, R10g: a link written with an upper-case scheme is stored in the form
422-// the database accepts; a link with template braces is refused, because it
423-// would reach the e-mail with {{ in it.
424-func TestCTALinkForms(t *testing.T) {
425-	d := testdb.Seeded(t)
426-	s := start(t, d)
427-	r := s.do("POST", "/api/campaigns", `{"brief":"`+sampleBrief+`","cta_url":"HTTPS://Shop.example.com/Sepet"}`, nil)
428-	if r.status != 201 || r.body["cta_url"] != "https://Shop.example.com/Sepet" {
429-		t.Fatalf("upper-case scheme: %d %s", r.status, r.raw)
430-	}
431-	id, _ := r.body["id"].(string)
432-	expectCode(t, s.do("POST", "/api/campaigns", `{"brief":"`+sampleBrief+`","cta_url":"https://shop.example.com/?u={{first_name}}"}`, nil),
433-		422, "CTA_URL_INVALID")
434-	expectCode(t, s.do("PATCH", "/api/campaigns/"+id, `{"cta_url":"https://shop.example.com/{x}"}`, map[string]string{"If-Match": `"1"`}),
435-		422, "CTA_URL_INVALID")
436-	if r := s.do("PATCH", "/api/campaigns/"+id, `{"cta_url":"Https://shop.example.com/yeni"}`, map[string]string{"If-Match": `"1"`}); r.status != 200 || r.body["cta_url"] != "https://shop.example.com/yeni" {
437-		t.Fatalf("patch with a mixed-case scheme: %d %s", r.status, r.raw)
438-	}
439-}
```

### Araç çağrısı: Grep

```
{
 "pattern": "Statuses\\s*=|var Statuses",
 "path": "~/Desktop/case_study_claude/backend/internal/campaign",
 "output_mode": "content",
 "-A": 6
}
```

#### Araç sonucu

```
backend/internal/campaign/state.go:59:var Statuses = []Status{Draft, Approved, Scheduled, Sending, Completed, CompletedWithFailures}
backend/internal/campaign/state.go-60-
backend/internal/campaign/state.go-61-// Actions lists every action.
backend/internal/campaign/state.go-62-var Actions = []Action{Edit, Approve, Send, Schedule, Unschedule, StartScheduled, ScheduleFailed, FinalizeOK, FinalizeFailed}
backend/internal/campaign/state.go-63-
backend/internal/campaign/state.go-64-// Allowed reports whether action a is allowed in status s.
backend/internal/campaign/state.go-65-func Allowed(s Status, a Action) bool {
```

### Araç çağrısı: Glob

```
{
 "pattern": "web/src/**/*.{vue,ts,css}",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
web/src/views/NotFoundView.vue
web/src/__tests__/index-html.spec.ts
web/src/stores/meta.ts
web/src/__tests__/helpers.ts
web/src/__tests__/client.spec.ts
web/src/__tests__/rule-list.spec.ts
web/src/__tests__/char-counter.spec.ts
web/src/__tests__/app.spec.ts
web/src/__tests__/text-vectors.spec.ts
web/src/api/sse.ts
web/src/views/UnsubscribeView.vue
web/src/router/index.ts
web/src/text/count.ts
web/src/api/live.ts
web/src/stores/dashboard.ts
web/src/__tests__/llm-calls.spec.ts
web/src/__tests__/errors.spec.ts
web/src/__tests__/content-stream.spec.ts
web/src/__tests__/segment-generate.spec.ts
web/src/__tests__/ui-gaps.spec.ts
web/src/i18n/errors.ts
web/src/api/types.ts
web/src/i18n/tr.ts
web/src/api/client.ts
web/src/__tests__/schedule.spec.ts
web/src/stores/campaign.ts
web/src/styles/base.css
web/src/main.ts
web/src/App.vue
web/src/components/SegmentValueForm.vue
web/src/components/ContentWarnings.vue
web/src/components/SegmentWarnings.vue
web/src/components/RecipientPreview.vue
web/src/components/LLMCallsPanel.vue
web/src/components/CharCounter.vue
web/src/components/ErrorBanner.vue
web/src/components/StatusBadge.vue
web/src/components/ProviderBadge.vue
web/src/__tests__/send-flow.spec.ts
web/src/__tests__/redesign.spec.ts
web/src/text/title.ts
web/src/components/StepRail.vue
web/src/components/CampaignSummary.vue
web/src/components/LiveDraft.vue
web/src/views/CampaignView.vue
web/src/components/SegmentPanel.vue
web/src/components/ContentPanel.vue
web/src/components/ApprovalPanel.vue
web/src/components/SendDialog.vue
web/src/components/SchedulePanel.vue
web/src/views/NewCampaignView.vue
web/src/components/ChannelToggles.vue
web/src/components/BriefEditor.vue
web/src/__tests__/campaign-list.spec.ts
web/src/components/AudienceCounts.vue
web/src/components/ContentEditor.vue
web/src/components/RuleList.vue
web/src/views/CampaignListView.vue
web/src/components/SendDashboard.vue
```

### Araç çağrısı: Grep

```
{
 "pattern": "v-html|innerHTML|insertAdjacentHTML|toLowerCase|toUpperCase|\\.trim\\(|\\.length|\\.slice\\(|\\.substring\\(|substr\\(",
 "path": "~/Desktop/case_study_claude/web/src",
 "output_mode": "content",
 "glob": "!**/__tests__/**"
}
```

#### Araç sonucu

```
web/src/api/sse.ts:24:      if (m[0] === '\r' && m.index === this.buf.length - 1) break
web/src/api/sse.ts:25:      const line = this.buf.slice(0, m.index)
web/src/api/sse.ts:26:      this.buf = this.buf.slice(m.index + m[0].length)
web/src/api/sse.ts:28:        if (this.data.length > 0) out.push({ event: this.event || 'message', data: this.data.join('\n') })
web/src/api/sse.ts:35:      const field = i < 0 ? line : line.slice(0, i)
web/src/api/sse.ts:36:      let value = i < 0 ? '' : line.slice(i + 1)
web/src/api/sse.ts:37:      if (value.startsWith(' ')) value = value.slice(1)
web/src/components/ApprovalPanel.vue:29:const needsNote = computed(() => warnings.value.length > 0)
web/src/components/ApprovalPanel.vue:74:        v-if="blockers.length"
web/src/components/ApprovalPanel.vue:83:          <ul v-if="b.errors?.length">
web/src/components/ApprovalPanel.vue:94:        v-if="warnings.length"
web/src/components/ApprovalPanel.vue:152:      <ul v-if="d.approval.accepted_warnings.length">
web/src/components/CampaignSummary.vue:20:const warnings = computed(() => props.campaign.readiness?.warnings.length ?? 0)
web/src/components/CampaignSummary.vue:78:          v-if="!blockers.length && !dirty"
web/src/components/CampaignSummary.vue:86:        :class="{ off: blockers.length || dirty }"
web/src/components/ChannelToggles.vue:27:        :disabled="disabled || (channels.length === 1 && channels.includes(name))"
web/src/components/CharCounter.vue:6:// Counts code points after NFC, like the backend (Y4); String.length would
web/src/components/ContentPanel.vue:104:        <ul v-if="lastDiscard.errors.length">
web/src/components/ContentWarnings.vue:13:    v-if="warnings.length"
web/src/components/ErrorBanner.vue:70:    <ul v-if="error.errors.length">
web/src/components/LLMCallsPanel.vue:71:      v-if="calls && calls.length === 0"
web/src/components/LLMCallsPanel.vue:78:      v-if="calls && calls.length"
web/src/components/LLMCallsPanel.vue:101:          v-if="c.validation_errors.length"
web/src/components/LiveDraft.vue:22:    if (m.index > last) out.push({ text: template.slice(last, m.index) })
web/src/components/LiveDraft.vue:24:    last = m.index + m[0].length
web/src/components/LiveDraft.vue:26:  if (last < template.length) out.push({ text: template.slice(last) })
web/src/components/SegmentWarnings.vue:12:    v-if="warnings.length"
web/src/components/SendDashboard.vue:53:    history.value[ch] = [...history.value[ch], c.requests_per_s].slice(-span)
web/src/components/SendDashboard.vue:63:  if (!h.length) return ''
web/src/components/SendDashboard.vue:65:  const x0 = (span - h.length) * step
web/src/components/SendDashboard.vue:71:  const n = history.value[ch].length
web/src/components/SendDashboard.vue:281:        v-if="Object.keys(snap.failure_reasons).length"
web/src/components/SendDashboard.vue:293:        v-if="Object.keys(snap.skip_reasons).length"
web/src/components/SendDashboard.vue:305:        v-if="!Object.keys(snap.failure_reasons).length && !Object.keys(snap.skip_reasons).length"
web/src/components/StepRail.vue:29:  const warnings = c.readiness?.warnings.length ?? 0
web/src/components/StepRail.vue:34:    brief: `${[...c.brief].length} karakter`,
web/src/text/count.ts:2:// number of Unicode code points of the NFC form. String.length counts UTF-16
web/src/text/count.ts:3:// units ("🌸".length is 2) and must not be used for limits. Both sides are
web/src/text/count.ts:19:  return [...s.normalize('NFC')].length
web/src/text/count.ts:30:  return [...s.normalize('NFC')].slice(0, max).join('')
web/src/text/count.ts:68:  return { encoding: 'ucs2', units: text.length, parts: parts(text.length, 70, 67) }
web/src/text/count.ts:92:    n += countRunes(text.slice(last, start))
web/src/text/count.ts:95:    last = start + m[0].length
web/src/text/count.ts:97:  return n + countRunes(text.slice(last))
web/src/text/count.ts:118:    const name = trimSpace(m.slice(2, -2))
web/src/text/title.ts:11:  const first = end >= 0 ? text.slice(0, end) : text
web/src/text/title.ts:13:  if (runes.length <= max) return first
web/src/text/title.ts:14:  const head = runes.slice(0, max - 1).join('')
web/src/text/title.ts:16:  return `${(space > 20 ? head.slice(0, space) : head).replace(/[\s,;:]+$/u, '')}…`
web/src/views/CampaignListView.vue:87:    <p v-if="loading && !items.length">
web/src/views/CampaignListView.vue:91:      v-else-if="!error && !items.length"
web/src/views/CampaignListView.vue:104:      v-if="items.length"
web/src/views/NewCampaignView.vue:51:  return n >= 10 && n <= 2000 && channels.value.length > 0
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/text/title.ts"
}
```

#### Araç sonucu

```
1	import { trimSpace } from './count'
2	
3	// A campaign has no name field; the page is headed by the brief's first
4	// sentence, at most 80 code points, cut at a word (D29). Counting and
5	// cutting are by code point, like every text here (Y4).
6	const max = 80
7	
8	export function campaignTitle(brief: string): string {
9	  const text = trimSpace(brief.normalize('NFC'))
10	  const end = text.search(/[.!?](\s|$)/)
11	  const first = end >= 0 ? text.slice(0, end) : text
12	  const runes = [...first]
13	  if (runes.length <= max) return first
14	  const head = runes.slice(0, max - 1).join('')
15	  const space = head.lastIndexOf(' ')
16	  return `${(space > 20 ? head.slice(0, space) : head).replace(/[\s,;:]+$/u, '')}…`
17	}
18	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/StepRail.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import { computed } from 'vue'
3	
4	import type { CampaignDetail } from '../api/types'
5	
6	// Where the campaign is (D29): Brief → Kitle → İçerik → Onay → Gönderim.
7	// A step is done, the one to work on, open or locked; each links to its
8	// panel. Derived from the campaign alone, so it is never out of date.
9	const props = defineProps<{ campaign: CampaignDetail }>()
10	
11	type State = 'done' | 'now' | 'open' | 'locked'
12	interface Step {
13	  key: string
14	  label: string
15	  note: string
16	  state: State
17	  target: string
18	}
19	
20	const fmt = new Intl.NumberFormat('tr-TR')
21	
22	const steps = computed<Step[]>(() => {
23	  const c = props.campaign
24	  const started = ['sending', 'completed', 'completed_with_failures'].includes(c.status)
25	  const approved = c.status === 'approved' || c.status === 'scheduled' || started
26	  const reach = c.segment
27	    ? c.channels.map((ch) => `${fmt.format(c.segment?.counts[ch].reachable ?? 0)} ${ch === 'sms' ? 'SMS' : 'e-posta'}`).join(' · ')
28	    : 'Henüz çıkarılmadı'
29	  const warnings = c.readiness?.warnings.length ?? 0
30	  const done = { brief: true, audience: c.segment != null, content: c.content != null, approval: approved, send: c.status.startsWith('completed') }
31	  const order = ['brief', 'audience', 'content', 'approval', 'send'] as const
32	  const current = order.find((k) => !done[k]) ?? 'send'
33	  const notes: Record<(typeof order)[number], string> = {
34	    brief: `${[...c.brief].length} karakter`,
35	    audience: reach,
36	    content: c.content ? 'Hazır' : c.segment ? 'Sırada' : 'Kitleden sonra',
37	    approval: approved
38	      ? c.status === 'scheduled' ? 'Planlandı' : 'Onaylandı'
39	      : warnings ? `${warnings} uyarı kabul bekliyor` : 'Sırada',
40	    send: started ? (c.status === 'sending' ? 'Sürüyor' : 'Bitti') : 'Onaydan sonra',
41	  }
42	  const labels = { brief: 'Brief', audience: 'Kitle', content: 'İçerik', approval: 'Onay', send: 'Gönderim' }
43	  return order.map((k) => ({
44	    key: k,
45	    label: labels[k],
46	    note: notes[k],
47	    state: k === current && !(k === 'send' && done.send) ? 'now' : done[k] ? 'done' : k === 'send' && !approved ? 'locked' : 'open',
48	    target: `#step-${k}`,
49	  }))
50	})
51	</script>
52	
53	<template>
54	  <nav
55	    class="steps"
56	    aria-label="Kampanya adımları"
57	    data-test="steps"
58	  >
59	    <a
60	      v-for="(s, i) in steps"
61	      :key="s.key"
62	      :href="s.target"
63	      class="step"
64	      :class="s.state"
65	      :aria-current="s.state === 'now' ? 'step' : undefined"
66	      :data-test="`step-${s.key}`"
67	    >
68	      <span
69	        class="n"
70	        aria-hidden="true"
71	      >{{ s.state === 'done' ? '✓' : i + 1 }}</span>
72	      <span class="t">
73	        <strong>{{ s.label }}</strong>
74	        <small class="num">{{ s.note }}</small>
75	      </span>
76	    </a>
77	  </nav>
78	</template>
79	
80	<style scoped>
81	.steps {
82	  display: grid;
83	  grid-template-columns: repeat(5, minmax(0, 1fr));
84	  background: var(--surface);
85	  border: 1px solid var(--line);
86	  border-radius: var(--radius);
87	  overflow: hidden;
88	}
89	.step {
90	  display: flex;
91	  gap: 0.6rem;
92	  align-items: center;
93	  padding: 0.7rem 0.85rem;
94	  border-right: 1px solid var(--line);
95	  color: var(--muted);
96	  text-decoration: none;
97	  min-width: 0;
98	}
99	.step:last-child {
100	  border-right: 0;
101	}
102	.n {
103	  flex: none;
104	  width: 24px;
105	  height: 24px;
106	  border-radius: 50%;
107	  display: grid;
108	  place-items: center;
109	  font-size: 0.75rem;
110	  font-weight: 700;
111	  background: var(--sunken);
112	}
113	.t {
114	  display: grid;
115	  min-width: 0;
116	}
117	.t strong {
118	  color: var(--fg);
119	  font-size: 0.9rem;
120	}
121	.t small {
122	  white-space: nowrap;
123	  overflow: hidden;
124	  text-overflow: ellipsis;
125	  font-size: 0.75rem;
126	}
127	.done .n {
128	  background: var(--ok);
129	  color: var(--surface);
130	}
131	.now {
132	  background: var(--accent-soft);
133	  box-shadow: inset 0 -3px 0 var(--accent);
134	}
135	.now .n {
136	  background: var(--accent);
137	  color: var(--accent-ink);
138	}
139	.locked {
140	  opacity: 0.55;
141	}
142	@media (max-width: 640px) {
143	  .step {
144	    flex-direction: column;
145	    gap: 0.25rem;
146	    padding: 0.55rem 0.2rem;
147	    text-align: center;
148	  }
149	  .t small {
150	    display: none;
151	  }
152	  .t strong {
153	    font-size: 0.75rem;
154	  }
155	}
156	</style>
157	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/LiveDraft.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import type { ContentTexts } from '../api/types'
3	
4	// The draft as it reads while it is typed (D29): the SMS as a phone bubble,
5	// the e-mail as a card. Variables stay visible as named chips: their values
6	// differ per recipient, and the counters already measure the longest one.
7	// The real render for a chosen recipient is the preview below (R10f).
8	// Everything is text (R30b).
9	defineProps<{ draft: ContentTexts; footer: string }>()
10	
11	const names: Record<string, string> = { first_name: 'Ad', last_name: 'Soyad', city: 'Şehir' }
12	interface Part {
13	  text: string
14	  variable?: string
15	}
16	
17	function parts(template: string): Part[] {
18	  const out: Part[] = []
19	  const re = /\{\{\s*(first_name|last_name|city)\s*\}\}/g
20	  let last = 0
21	  for (const m of template.matchAll(re)) {
22	    if (m.index > last) out.push({ text: template.slice(last, m.index) })
23	    out.push({ text: names[m[1] ?? ''] ?? '', variable: m[1] })
24	    last = m.index + m[0].length
25	  }
26	  if (last < template.length) out.push({ text: template.slice(last) })
27	  return out
28	}
29	</script>
30	
31	<template>
32	  <aside
33	    class="live"
34	    aria-label="Taslağın görünümü"
35	  >
36	    <span class="eyebrow">Taslak böyle görünür</span>
37	    <div class="phone">
38	      <span class="from">SMS</span>
39	      <p
40	        class="bubble"
41	        data-test="live-sms"
42	      >
43	        <template
44	          v-for="(p, i) in parts(draft.sms_text)"
45	          :key="i"
46	        >
47	          <span
48	            v-if="p.variable"
49	            class="var"
50	            :data-test="`var-${p.variable}`"
51	          >{{ p.text }}</span>
52	          <template v-else>
53	            {{ p.text }}
54	          </template>
55	        </template>
56	        <template v-if="footer">
57	          <br>{{ footer }}
58	        </template>
59	      </p>
60	    </div>
61	    <div class="mail">
62	      <p
63	        class="subject"
64	        data-test="live-subject"
65	      >
66	        <template
67	          v-for="(p, i) in parts(draft.email_subject)"
68	          :key="i"
69	        >
70	          <span
71	            v-if="p.variable"
72	            class="var"
73	          >{{ p.text }}</span>
74	          <template v-else>
75	            {{ p.text }}
76	          </template>
77	        </template>
78	      </p>
79	      <p
80	        class="body"
81	        data-test="live-body"
82	      >
83	        <template
84	          v-for="(p, i) in parts(draft.email_body)"
85	          :key="i"
86	        >
87	          <span
88	            v-if="p.variable"
89	            class="var"
90	          >{{ p.text }}</span>
91	          <template v-else>
92	            {{ p.text }}
93	          </template>
94	        </template>
95	      </p>
96	      <p class="foot">
97	        Altına abonelikten çıkma bağlantısı eklenir.
98	      </p>
99	    </div>
100	  </aside>
101	</template>
102	
103	<style scoped>
104	.live {
105	  display: grid;
106	  gap: 0.8rem;
107	  align-content: start;
108	  background: var(--sunken);
109	  border-radius: var(--radius);
110	  padding: 0.9rem;
111	  min-width: 0;
112	}
113	.phone {
114	  background: var(--surface);
115	  border: 1px solid var(--line);
116	  border-radius: 18px;
117	  padding: 0.8rem;
118	  display: grid;
119	  gap: 0.4rem;
120	}
121	.from {
122	  font-size: 0.75rem;
123	  color: var(--muted);
124	  text-align: center;
125	}
126	.bubble {
127	  margin: 0;
128	  background: var(--bubble);
129	  border-radius: 16px 16px 16px 4px;
130	  padding: 0.6rem 0.75rem;
131	  font-size: 0.9rem;
132	  max-width: 95%;
133	  white-space: pre-wrap;
134	  overflow-wrap: anywhere;
135	  min-height: 1.5rem;
136	}
137	.mail {
138	  background: var(--surface);
139	  border: 1px solid var(--line);
140	  border-radius: 10px;
141	  overflow: hidden;
142	}
143	.mail p {
144	  margin: 0;
145	  overflow-wrap: anywhere;
146	}
147	.subject {
148	  padding: 0.6rem 0.75rem;
149	  border-bottom: 1px solid var(--line);
150	  font-weight: 600;
151	  font-size: 0.9rem;
152	  min-height: 2.2rem;
153	}
154	.body {
155	  padding: 0.75rem;
156	  font-size: 0.9rem;
157	  white-space: pre-wrap;
158	  max-height: 22rem;
159	  overflow: auto;
160	}
161	.foot {
162	  padding: 0.45rem 0.75rem;
163	  font-size: 0.72rem;
164	  color: var(--muted);
165	  border-top: 1px solid var(--line);
166	}
167	.var {
168	  display: inline-block;
169	  font-size: 0.78rem;
170	  font-weight: 600;
171	  line-height: 1.3;
172	  padding: 0 0.35rem;
173	  border-radius: 4px;
174	  background: var(--accent-soft);
175	  color: var(--accent);
176	  white-space: nowrap;
177	}
178	</style>
179	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/CampaignSummary.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import { computed } from 'vue'
3	
4	import type { CampaignDetail } from '../api/types'
5	import { errorMessage } from '../i18n/errors'
6	import { channelLabels, istanbulTime } from '../i18n/tr'
7	
8	// The side column (D29): what goes out (reach per channel, total messages)
9	// and what still stands between the draft and approval, from the server's
10	// readiness. It only reads the campaign; every action stays in its step.
11	const props = defineProps<{ campaign: CampaignDetail; dirty: boolean }>()
12	const fmt = new Intl.NumberFormat('tr-TR')
13	
14	const channels = computed(() => props.campaign.approval?.channels ?? props.campaign.channels)
15	const reach = computed(() =>
16	  channels.value.map((ch) => ({ ch, n: props.campaign.segment?.counts[ch].reachable ?? null })),
17	)
18	const total = computed(() => reach.value.reduce((n, r) => n + (r.n ?? 0), 0))
19	const blockers = computed(() => props.campaign.readiness?.blockers ?? [])
20	const warnings = computed(() => props.campaign.readiness?.warnings.length ?? 0)
21	</script>
22	
23	<template>
24	  <aside
25	    class="summary"
26	    data-test="summary"
27	  >
28	    <section class="box">
29	      <h3>Gidecek olan</h3>
30	      <dl class="kv num">
31	        <template
32	          v-for="r in reach"
33	          :key="r.ch"
34	        >
35	          <dt>{{ channelLabels[r.ch] }}</dt>
36	          <dd>{{ r.n === null ? '—' : `${fmt.format(r.n)} kişi` }}</dd>
37	        </template>
38	        <dt>Toplam mesaj</dt>
39	        <dd>{{ campaign.segment ? fmt.format(total) : '—' }}</dd>
40	      </dl>
41	      <p
42	        v-if="campaign.segment"
43	        class="muted"
44	      >
45	        Sayılar {{ istanbulTime(campaign.segment.counts.as_of) }} itibarıyla; kitle gönderim anında yeniden belirlenir.
46	      </p>
47	    </section>
48	
49	    <section
50	      v-if="campaign.status === 'draft'"
51	      class="box"
52	    >
53	      <h3>Onaya hazır mı?</h3>
54	      <ul
55	        class="checks"
56	        data-test="summary-blockers"
57	      >
58	        <li
59	          v-for="b in blockers"
60	          :key="b.code"
61	          class="todo"
62	        >
63	          {{ errorMessage(b.code, b.params) }}
64	        </li>
65	        <li
66	          v-if="warnings"
67	          class="warn"
68	        >
69	          {{ warnings }} uyarı onayda tek tek kabul edilmeli.
70	        </li>
71	        <li
72	          v-if="dirty"
73	          class="warn"
74	        >
75	          İçerikte kaydedilmemiş değişiklik var.
76	        </li>
77	        <li
78	          v-if="!blockers.length && !dirty"
79	          class="ok"
80	        >
81	          Engel yok: onaylanabilir.
82	        </li>
83	      </ul>
84	      <a
85	        class="button primary go"
86	        :class="{ off: blockers.length || dirty }"
87	        href="#step-approval"
88	      >Onaya geç</a>
89	    </section>
90	    <section
91	      v-else-if="campaign.status === 'approved' || campaign.status === 'scheduled'"
92	      class="box"
93	    >
94	      <h3>{{ campaign.status === 'scheduled' ? 'Planlandı' : 'Onaylandı' }}</h3>
95	      <p class="muted">
96	        Metin ve kitle kuralı kilitli. Bir düzenleme onayı kaldırır.
97	      </p>
98	      <a
99	        class="button primary go"
100	        href="#step-approval"
101	      >{{ campaign.status === 'scheduled' ? 'Plana git' : 'Gönderime geç' }}</a>
102	    </section>
103	  </aside>
104	</template>
105	
106	<style scoped>
107	.summary {
108	  display: grid;
109	  gap: 0.9rem;
110	  align-content: start;
111	}
112	.box {
113	  background: var(--surface);
114	  border: 1px solid var(--line);
115	  border-radius: var(--radius);
116	  padding: 1rem;
117	  display: grid;
118	  gap: 0.7rem;
119	}
120	h3 {
121	  margin: 0;
122	  font-size: 0.95rem;
123	}
124	.kv {
125	  display: grid;
126	  grid-template-columns: 1fr auto;
127	  gap: 0.35rem 0.8rem;
128	  margin: 0;
129	  font-size: 0.9rem;
130	}
131	dt {
132	  color: var(--muted);
133	}
134	dd {
135	  margin: 0;
136	  font-weight: 600;
137	  text-align: right;
138	}
139	.muted {
140	  margin: 0;
141	  color: var(--muted);
142	  font-size: 0.8rem;
143	}
144	.checks {
145	  list-style: none;
146	  margin: 0;
147	  padding: 0;
148	  display: grid;
149	  gap: 0.45rem;
150	  font-size: 0.88rem;
151	}
152	.checks li {
153	  display: flex;
154	  gap: 0.5rem;
155	  align-items: flex-start;
156	}
157	.checks li::before {
158	  flex: none;
159	  width: 18px;
160	  height: 18px;
161	  border-radius: 50%;
162	  display: grid;
163	  place-items: center;
164	  font-size: 0.7rem;
165	  font-weight: 700;
166	  margin-top: 1px;
167	}
168	.ok::before {
169	  content: '✓';
170	  background: var(--ok-soft);
171	  color: var(--ok);
172	}
173	.todo::before {
174	  content: '•';
175	  background: var(--sunken);
176	  color: var(--muted);
177	}
178	.warn::before {
179	  content: '!';
180	  background: var(--warn-soft);
181	  color: var(--warn);
182	}
183	.go {
184	  justify-content: center;
185	}
186	.go.off {
187	  background: var(--surface);
188	  border-color: var(--line-strong);
189	  color: var(--fg);
190	}
191	</style>
192	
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
8	import CampaignSummary from '../components/CampaignSummary.vue'
9	import ChannelToggles from '../components/ChannelToggles.vue'
10	import ContentPanel from '../components/ContentPanel.vue'
11	import ErrorBanner from '../components/ErrorBanner.vue'
12	import LLMCallsPanel from '../components/LLMCallsPanel.vue'
13	import SegmentPanel from '../components/SegmentPanel.vue'
14	import SendDashboard from '../components/SendDashboard.vue'
15	import StatusBadge from '../components/StatusBadge.vue'
16	import StepRail from '../components/StepRail.vue'
17	import { channelLabels, istanbulTime } from '../i18n/tr'
18	import { useCampaignStore, type CampaignChanges } from '../stores/campaign'
19	import { useMetaStore } from '../stores/meta'
20	import { countRunes, trimSpace } from '../text/count'
21	import { campaignTitle } from '../text/title'
22	
23	const props = defineProps<{ id: string }>()
24	const store = useCampaignStore()
25	const meta = useMetaStore()
26	void meta.load()
27	
28	// The URL is the source of truth: a reload restores the campaign (R1).
29	watch(
30	  () => props.id,
31	  (id) => store.load(id),
32	  { immediate: true },
33	)
34	
35	const saving = ref(false)
36	const saveError = ref<ApiError | null>(null)
37	const editingBrief = ref(false)
38	const draftBrief = ref('')
39	const channels = ref<ChannelName[]>([])
40	watch(
41	  () => store.detail,
42	  (d) => {
43	    if (d) channels.value = [...d.channels]
44	  },
45	  { immediate: true },
46	)
47	
48	// From the send on the campaign cannot be edited (R13b, S8).
49	// A started send is final; a planned one waits for its moment and is not
50	// edited until the plan is cancelled (D28).
51	const started = computed(() => ['sending', 'completed', 'completed_with_failures'].includes(store.detail?.status ?? ''))
52	const scheduled = computed(() => store.detail?.status === 'scheduled')
53	const locked = computed(() => started.value || scheduled.value)
54	
55	const briefValid = computed(() => {
56	  const n = countRunes(trimSpace(draftBrief.value))
57	  return n >= 10 && n <= 2000
58	})
59	
60	async function save(changes: CampaignChanges): Promise<boolean> {
61	  saving.value = true
62	  try {
63	    await store.patch(changes)
64	    saveError.value = null
65	    return true
66	  } catch (e) {
67	    saveError.value = toApiError(e)
68	    return false
69	  } finally {
70	    saving.value = false
71	  }
72	}
73	
74	function startBrief() {
75	  draftBrief.value = store.detail?.brief ?? ''
76	  editingBrief.value = true
77	}
78	
79	async function saveBrief() {
80	  if (await save({ brief: draftBrief.value })) editingBrief.value = false
81	}
82	
83	async function saveChannels(next: ChannelName[]) {
84	  channels.value = [...next]
85	  if (!(await save({ channels: next })) && store.detail) channels.value = [...store.detail.channels]
86	}
87	
88	async function reload() {
89	  saveError.value = null
90	  await store.load(props.id)
91	}
92	</script>
93	
94	<template>
95	  <main class="page">
96	    <RouterLink
97	      to="/"
98	      class="crumb"
99	    >
100	      ← Kampanyalar
101	    </RouterLink>
102	    <ErrorBanner
103	      :error="store.error"
104	      retry
105	      @retry="reload"
106	    />
107	    <p v-if="store.loading && !store.detail">
108	      Yükleniyor…
109	    </p>
110	
111	    <template v-if="store.detail">
112	      <header class="head">
113	        <h1 data-test="campaign-title">
114	          {{ campaignTitle(store.detail.brief) }}
115	        </h1>
116	        <div class="meta">
117	          <StatusBadge :status="store.detail.status" />
118	          <span>{{ store.detail.channels.map((c) => channelLabels[c]).join(' + ') }}</span>
119	          <span class="num">Oluşturuldu {{ istanbulTime(store.detail.created_at) }}</span>
120	          <span class="version num">sürüm {{ store.detail.version }}</span>
121	        </div>
122	      </header>
123	      <p
124	        v-if="scheduled"
125	        class="locked-note"
126	        data-test="scheduled-lock"
127	      >
128	        Kampanya planlandı; düzenlemek için önce planı iptal edin.
129	      </p>
130	
131	      <StepRail :campaign="store.detail" />
132	
133	      <ErrorBanner
134	        :error="saveError"
135	        :retry="saveError?.code === 'VERSION_CONFLICT'"
136	        @retry="reload"
137	      />
138	
139	      <div
140	        class="work"
141	        :class="{ wide: started }"
142	      >
143	        <div class="col">
144	          <!-- D29: once the send has started the dashboard is the page; the
145	               setup folds into a summary that can be opened. -->
146	          <SendDashboard
147	            v-if="started"
148	            id="step-send"
149	            :key="store.detail.id"
150	          />
151	          <component
152	            :is="started ? 'details' : 'div'"
153	            class="setup"
154	            :class="{ folded: started }"
155	            :data-test="started ? 'setup' : undefined"
156	          >
157	            <summary v-if="started">
158	              <span class="setup-title">Kurulum</span>
159	              <span class="muted">Brief, kitle ve onaylanan içerik; gönderim başladığı için düzenlenemez.</span>
160	            </summary>
161	            <section
162	              id="step-brief"
163	              class="card"
164	            >
165	              <div class="card-head">
166	                <h2>Brief</h2>
167	                <span class="spacer" />
168	                <button
169	                  v-if="!editingBrief"
170	                  type="button"
171	                  class="quiet"
172	                  :disabled="saving || locked"
173	                  data-test="edit-brief"
174	                  @click="startBrief"
175	                >
176	                  Brief'i düzenle
177	                </button>
178	              </div>
179	              <template v-if="!editingBrief">
180	                <p
181	                  class="brief"
182	                  data-test="brief"
183	                >
184	                  {{ store.detail.brief }}
185	                </p>
186	              </template>
187	              <template v-else>
188	                <BriefEditor
189	                  v-model="draftBrief"
190	                  :disabled="saving"
191	                />
192	                <div class="actions">
193	                  <button
194	                    type="button"
195	                    class="primary"
196	                    :disabled="saving || !briefValid"
197	                    @click="saveBrief"
198	                  >
199	                    Kaydet
200	                  </button>
201	                  <button
202	                    type="button"
203	                    :disabled="saving"
204	                    @click="editingBrief = false"
205	                  >
206	                    Vazgeç
207	                  </button>
208	                </div>
209	              </template>
210	              <ChannelToggles
211	                v-model="channels"
212	                :disabled="saving || locked"
213	                @update:model-value="saveChannels"
214	              />
215	              <p
216	                v-if="store.detail.cta_url"
217	                class="cta"
218	              >
219	                Kampanya bağlantısı: {{ store.detail.cta_url }}
220	              </p>
221	            </section>
222	
223	            <SegmentPanel
224	              id="step-audience"
225	              :busy="saving || locked"
226	              @apply-channels="saveChannels"
227	            />
228	            <ContentPanel
229	              id="step-content"
230	              :busy="saving || locked"
231	            />
232	            <LLMCallsPanel :key="`llm-${store.detail.id}`" />
233	          </component>
234	          <ApprovalPanel
235	            v-if="!started"
236	            id="step-approval"
237	            :busy="saving"
238	          />
239	        </div>
240	        <CampaignSummary
241	          v-if="!started"
242	          class="side"
243	          :campaign="store.detail"
244	          :dirty="store.contentDirty"
245	        />
246	      </div>
247	    </template>
248	  </main>
249	</template>
250	
251	<style scoped>
252	.head {
253	  display: grid;
254	  gap: 0.5rem;
255	}
256	.head h1 {
257	  margin: 0;
258	  font-size: 1.6rem;
259	  line-height: 1.25;
260	  letter-spacing: -0.015em;
261	  overflow-wrap: anywhere;
262	}
263	.meta {
264	  display: flex;
265	  flex-wrap: wrap;
266	  align-items: center;
267	  gap: 0.4rem 0.9rem;
268	  color: var(--muted);
269	  font-size: 0.88rem;
270	}
271	.locked-note {
272	  margin: 0;
273	  padding: 0.6rem 0.8rem;
274	  border-radius: 8px;
275	  background: var(--warn-soft);
276	  color: var(--warn);
277	}
278	.work {
279	  display: grid;
280	  grid-template-columns: minmax(0, 1fr) 19rem;
281	  gap: 1.1rem;
282	  align-items: start;
283	}
284	.work.wide {
285	  grid-template-columns: minmax(0, 1fr);
286	}
287	.col,
288	.setup {
289	  display: grid;
290	  gap: 1rem;
291	  min-width: 0;
292	}
293	.side {
294	  position: sticky;
295	  top: 1rem;
296	}
297	.setup.folded {
298	  background: var(--surface);
299	  border: 1px solid var(--line);
300	  border-radius: var(--radius);
301	  padding: 0.9rem 1.1rem;
302	}
303	.setup.folded[open] {
304	  background: var(--sunken);
305	}
306	.setup summary {
307	  cursor: pointer;
308	  display: flex;
309	  flex-wrap: wrap;
310	  gap: 0.3rem 0.8rem;
311	  align-items: baseline;
312	}
313	.setup-title {
314	  font-weight: 600;
315	}
316	.muted {
317	  color: var(--muted);
318	  font-size: 0.85rem;
319	}
320	.brief {
321	  margin: 0;
322	  white-space: pre-wrap;
323	  overflow-wrap: anywhere;
324	}
325	.actions {
326	  display: flex;
327	  flex-wrap: wrap;
328	  gap: 0.6rem;
329	}
330	.cta {
331	  margin: 0;
332	  color: var(--muted);
333	  overflow-wrap: anywhere;
334	}
335	@media (max-width: 960px) {
336	  .work {
337	    grid-template-columns: minmax(0, 1fr);
338	  }
339	  /* On a narrow screen the step rail carries the reach and the approval
340	     panel the blockers; the side column would repeat them. */
341	  .side {
342	    display: none;
343	  }
344	}
345	@media (max-width: 640px) {
346	  .head h1 {
347	    font-size: 1.3rem;
348	  }
349	}
350	</style>
351	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/views/CampaignListView.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import { onMounted, ref } from 'vue'
3	
4	import { request, toApiError, type ApiError } from '../api/client'
5	import type { CampaignStatus, CampaignSummary } from '../api/types'
6	import ErrorBanner from '../components/ErrorBanner.vue'
7	import StatusBadge from '../components/StatusBadge.vue'
8	import { channelLabels, istanbulTime, statusLabels } from '../i18n/tr'
9	import { campaignTitle } from '../text/title'
10	
11	interface Page {
12	  items: CampaignSummary[]
13	  next_cursor: string
14	}
15	
16	const items = ref<CampaignSummary[]>([])
17	// D29: the status filter is applied by the server, so every page of a
18	// filter holds only that status.
19	const filters: (CampaignStatus | '')[] = ['', 'draft', 'approved', 'scheduled', 'sending', 'completed', 'completed_with_failures']
20	const status = ref<CampaignStatus | ''>('')
21	function pick(s: CampaignStatus | '') {
22	  status.value = s
23	  void load()
24	}
25	const next = ref('')
26	const loading = ref(false)
27	const error = ref<ApiError | null>(null)
28	
29	// Times are shown in Europe/Istanbul (Y23).
30	const format = new Intl.DateTimeFormat('tr-TR', { dateStyle: 'short', timeStyle: 'short', timeZone: 'Europe/Istanbul' })
31	
32	async function load(more = false) {
33	  loading.value = true
34	  try {
35	    const params = new URLSearchParams()
36	    if (status.value) params.set('status', status.value)
37	    if (more && next.value) params.set('cursor', next.value)
38	    const q = params.toString()
39	    const page = (await request<Page>(`/api/campaigns${q ? `?${q}` : ''}`)).data
40	    items.value = more ? [...items.value, ...page.items] : page.items
41	    next.value = page.next_cursor
42	    error.value = null
43	  } catch (e) {
44	    error.value = toApiError(e)
45	  } finally {
46	    loading.value = false
47	  }
48	}
49	
50	onMounted(() => load())
51	</script>
52	
53	<template>
54	  <main class="page">
55	    <div class="title">
56	      <h1>Kampanyalar</h1>
57	      <RouterLink
58	        class="button primary"
59	        to="/kampanyalar/yeni"
60	      >
61	        + Yeni kampanya
62	      </RouterLink>
63	    </div>
64	
65	    <div
66	      class="filters"
67	      role="group"
68	      aria-label="Duruma göre süz"
69	    >
70	      <button
71	        v-for="f in filters"
72	        :key="f || 'all'"
73	        type="button"
74	        :aria-pressed="status === f ? 'true' : 'false'"
75	        :data-test="`filter-${f || 'all'}`"
76	        @click="pick(f)"
77	      >
78	        {{ f ? statusLabels[f] : 'Hepsi' }}
79	      </button>
80	    </div>
81	
82	    <ErrorBanner
83	      :error="error"
84	      retry
85	      @retry="load()"
86	    />
87	    <p v-if="loading && !items.length">
88	      Yükleniyor…
89	    </p>
90	    <div
91	      v-else-if="!error && !items.length"
92	      class="empty"
93	      data-test="empty"
94	    >
95	      <template v-if="status">
96	        Bu durumda kampanya yok.
97	      </template>
98	      <template v-else>
99	        Henüz kampanya yok. İlk kampanyanızı oluşturun: brief'i yazın, kitleyi ve metni model çıkarsın.
100	      </template>
101	    </div>
102	
103	    <ul
104	      v-if="items.length"
105	      class="list"
106	    >
107	      <li
108	        v-for="c in items"
109	        :key="c.id"
110	      >
111	        <RouterLink
112	          :to="`/kampanyalar/${c.id}`"
113	          class="item"
114	          data-test="campaign"
115	        >
116	          <span class="name">{{ campaignTitle(c.brief_excerpt) }}</span>
117	          <span class="meta">
118	            <StatusBadge :status="c.status" />
119	            <span>{{ c.channels.map((ch) => channelLabels[ch]).join(' + ') }}</span>
120	            <span
121	              v-if="c.status === 'scheduled' && c.send_at"
122	              class="when num"
123	              data-test="list-send-at"
124	            >gönderim {{ istanbulTime(c.send_at) }}</span>
125	            <span
126	              v-else
127	              class="when num"
128	            >{{ format.format(new Date(c.updated_at)) }}</span>
129	          </span>
130	        </RouterLink>
131	      </li>
132	    </ul>
133	    <button
134	      v-if="next"
135	      type="button"
136	      class="more"
137	      :disabled="loading"
138	      @click="load(true)"
139	    >
140	      Daha fazla göster
141	    </button>
142	  </main>
143	</template>
144	
145	<style scoped>
146	.title {
147	  display: flex;
148	  flex-wrap: wrap;
149	  gap: 0.6rem;
150	  justify-content: space-between;
151	  align-items: center;
152	}
153	.title h1 {
154	  margin: 0;
155	  font-size: 1.6rem;
156	}
157	.filters {
158	  display: flex;
159	  flex-wrap: wrap;
160	  gap: 0.4rem;
161	}
162	.filters button {
163	  font-weight: 500;
164	  font-size: 0.82rem;
165	  border-radius: 999px;
166	  padding: 0.3rem 0.8rem;
167	}
168	.filters button[aria-pressed='true'] {
169	  background: var(--fg);
170	  border-color: var(--fg);
171	  color: var(--bg);
172	}
173	.empty {
174	  background: var(--surface);
175	  border: 1px dashed var(--line-strong);
176	  border-radius: var(--radius);
177	  padding: 1.5rem;
178	  color: var(--muted);
179	  text-align: center;
180	}
181	.list {
182	  list-style: none;
183	  margin: 0;
184	  padding: 0;
185	  background: var(--surface);
186	  border: 1px solid var(--line);
187	  border-radius: var(--radius);
188	  overflow: hidden;
189	}
190	.list li + li {
191	  border-top: 1px solid var(--line);
192	}
193	.item {
194	  display: grid;
195	  grid-template-columns: minmax(0, 1fr) auto;
196	  gap: 0.4rem 1rem;
197	  align-items: center;
198	  padding: 0.85rem 1.1rem;
199	  color: var(--fg);
200	  text-decoration: none;
201	}
202	.item:hover {
203	  background: var(--sunken);
204	}
205	.name {
206	  font-weight: 600;
207	  overflow-wrap: anywhere;
208	}
209	.meta {
210	  display: flex;
211	  flex-wrap: wrap;
212	  gap: 0.3rem 0.9rem;
213	  align-items: center;
214	  justify-content: flex-end;
215	  font-size: 0.85rem;
216	  color: var(--muted);
217	}
218	/* Each item stays whole; a narrow row puts the next one on a new line. */
219	.meta > * {
220	  white-space: nowrap;
221	}
222	.more {
223	  justify-self: center;
224	}
225	@media (max-width: 700px) {
226	  /* One row of filters that scrolls sideways instead of three lines. */
227	  .filters {
228	    flex-wrap: nowrap;
229	    overflow-x: auto;
230	    padding-bottom: 0.2rem;
231	  }
232	  .filters button {
233	    flex: none;
234	  }
235	  .item {
236	    grid-template-columns: minmax(0, 1fr);
237	  }
238	  .meta {
239	    justify-content: flex-start;
240	  }
241	}
242	</style>
243	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/ApprovalPanel.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import { computed, ref } from 'vue'
3	
4	import { toApiError, type ApiError } from '../api/client'
5	import type { ReadyWarning, Warning } from '../api/types'
6	import { errorMessage, fieldMessage } from '../i18n/errors'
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
73	      <ul
74	        v-if="blockers.length"
75	        class="blockers"
76	        data-test="blockers"
77	      >
78	        <li
79	          v-for="b in blockers"
80	          :key="b.code"
81	        >
82	          {{ errorMessage(b.code, b.params) }}
83	          <ul v-if="b.errors?.length">
84	            <li
85	              v-for="(e, i) in b.errors"
86	              :key="i"
87	            >
88	              {{ fieldMessage(e.code, e.params) }}
89	            </li>
90	          </ul>
91	        </li>
92	      </ul>
93	      <div
94	        v-if="warnings.length"
95	        class="acks"
96	        data-test="ack-list"
97	      >
98	        <p>Onaylamadan önce her uyarıyı tek tek kabul edin:</p>
99	        <label
100	          v-for="w in warnings"
101	          :key="w.id"
102	        >
103	          <input
104	            v-model="acks"
105	            type="checkbox"
106	            :value="w.id"
107	            :data-test="`ack-${w.code}`"
108	          >
109	          {{ text(w) }}
110	        </label>
111	        <label class="note">
112	          Gerekçe
113	          <textarea
114	            v-model="note"
115	            rows="2"
116	            data-test="approval-note"
117	          />
118	          <span
119	            class="count"
120	            :class="{ over: noteLength > noteMax }"
121	            data-test="note-count"
122	          >{{ noteLength }} / {{ noteMax }}</span>
123	        </label>
124	      </div>
125	      <ErrorBanner :error="error" />
126	      <div>
127	        <button
128	          type="button"
129	          class="primary"
130	          :disabled="!canApprove"
131	          data-test="approve"
132	          @click="approve"
133	        >
134	          Onayla
135	        </button>
136	      </div>
137	      <p
138	        v-if="store.contentDirty"
139	        class="muted"
140	        data-test="unsaved-content"
141	      >
142	        İçerikte kaydedilmemiş değişiklik var. Onaylamadan önce kaydedin; onay kaydedilmiş içeriği kilitler.
143	      </p>
144	    </template>
145	    <div
146	      v-else-if="(d.status === 'approved' || d.status === 'scheduled') && d.approval"
147	      data-test="approved"
148	    >
149	      <p>
150	        Onaylandı: {{ istanbulTime(d.approval.approved_at) }} (İstanbul saati) · {{ d.approval.approved_by }}
151	      </p>
152	      <ul v-if="d.approval.accepted_warnings.length">
153	        <li
154	          v-for="w in d.approval.accepted_warnings"
155	          :key="w.id"
156	        >
157	          Kabul edildi: {{ text(w) }}
158	        </li>
159	      </ul>
160	      <p v-if="d.approval.note">
161	        Gerekçe: {{ d.approval.note }}
162	      </p>
163	      <p class="muted">
164	        Bir düzenleme onayı kaldırır; gönderim için yeniden onay gerekir.
165	      </p>
166	      <!-- R13: what goes out is the approved text; while the editor shows
167	           another, unsaved one, the send waits. -->
168	      <p
169	        v-if="store.contentDirty"
170	        class="muted"
171	        data-test="unsaved-content"
172	      >
173	        İçerikte kaydedilmemiş değişiklik var. Gönderilecek olan onaylanan metindir: değişikliği kaydedin (onay kalkar) ya da geri alın.
174	      </p>
175	      <SendDialog
176	        v-if="d.status === 'approved'"
177	        :busy="props.busy || store.contentDirty"
178	      />
179	      <SchedulePanel :busy="props.busy" />
180	    </div>
181	  </section>
182	</template>
183	
184	<style scoped>
185	.blockers {
186	  margin: 0;
187	  color: var(--bad);
188	}
189	.acks {
190	  display: grid;
191	  gap: 0.4rem;
192	  padding: 0.6rem 0.8rem;
193	  background: var(--warn-soft);
194	  border: 1px solid var(--warn-line);
195	  border-radius: 6px;
196	}
197	.acks p {
198	  margin: 0;
199	  font-weight: 600;
200	}
201	.note {
202	  display: grid;
203	  gap: 0.25rem;
204	}
205	.count {
206	  justify-self: end;
207	  color: var(--muted);
208	  font-size: 0.8rem;
209	  font-variant-numeric: tabular-nums;
210	}
211	.count.over {
212	  color: var(--bad);
213	  font-weight: 600;
214	}
215	textarea {
216	  font: inherit;
217	  padding: 0.4rem;
218	}
219	p {
220	  margin: 0;
221	}
222	.muted {
223	  color: var(--muted);
224	  font-size: 0.85rem;
225	}
226	</style>
227	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/SendDashboard.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
3	
4	import { watchCampaign, type LiveState } from '../api/live'
5	import type { ChannelName, Snapshot } from '../api/types'
6	import { channelLabels, excludedLabels, failureLabels, istanbulClockTime, statusLabels } from '../i18n/tr'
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
57	const scale = computed(() => Math.max(limit.value * 1.15, 1))
58	function y(v: number): number {
59	  return chart.h - (Math.min(v, scale.value) / scale.value) * (chart.h - chart.top)
60	}
61	function line(ch: ChannelName): string {
62	  const h = history.value[ch]
63	  if (!h.length) return ''
64	  const step = chart.w / (span - 1)
65	  const x0 = (span - h.length) * step
66	  return 'M' + h.map((v, i) => `${(x0 + i * step).toFixed(1)},${y(v).toFixed(1)}`).join(' L')
67	}
68	function area(ch: ChannelName): string {
69	  const l = line(ch)
70	  if (!l) return ''
71	  const n = history.value[ch].length
72	  const step = chart.w / (span - 1)
73	  return `${l} L${chart.w},${chart.h} L${((span - n) * step).toFixed(1)},${chart.h} Z`
74	}
75	const cards = computed(() =>
76	  (['sms', 'email'] as const).flatMap((ch) => {
77	    const c = snap.value?.channels[ch]
78	    if (!c) return []
79	    const done = c.sent + c.failed + c.skipped
80	    return [{ ch, c, percent: c.total ? Math.floor((done / c.total) * 100) : 0, peak: Math.max(0, ...history.value[ch]) }]
81	  }),
82	)
83	const share = (n: number) => `${snap.value?.totals.total ? (n / snap.value.totals.total) * 100 : 0}%`
84	
85	// D28: a scheduled send shows when it was planned and when it started; a
86	// start later than planned (the system was down) says by how much.
87	const planned = computed(() => {
88	  const plan = store.detail?.schedule
89	  const started = store.detail?.send_started_at
90	  if (!plan || !started) return null
91	  const late = Math.round((new Date(started).getTime() - new Date(plan.send_at).getTime()) / 60_000)
92	  return { at: istanbulClockTime(plan.send_at), started: istanbulClockTime(started), late }
93	})
94	const limit = computed(() => meta.meta?.send_rate_per_second ?? 90)
95	const finished = computed(() => snap.value?.status === 'completed' || snap.value?.status === 'completed_with_failures')
96	const throttled = computed(() => Object.values(snap.value?.channels ?? {}).reduce((n, c) => n + (c?.throttled ?? 0), 0))
97	const percent = computed(() => Math.floor((snap.value?.progress ?? 0) * 100))
98	
99	function label(name: string): string {
100	  return name === 'total' ? 'Toplam' : (channelLabels[name] ?? name)
101	}
102	
103	function rate(n: number): string {
104	  return n.toFixed(1)
105	}
106	</script>
107	
108	<template>
109	  <section
110	    class="dash"
111	    data-test="dashboard"
112	  >
113	    <div class="card hero">
114	      <div class="top">
115	        <div>
116	          <div class="eyebrow">
117	            Gönderildi
118	          </div>
119	          <div
120	            class="big num"
121	            data-test="sent-total"
122	          >
123	            {{ fmt.format(snap?.totals.sent ?? 0) }}
124	            <small>/ {{ fmt.format(snap?.totals.total ?? 0) }} mesaj</small>
125	          </div>
126	        </div>
127	        <div v-if="snap && !snap.expanding">
128	          <div class="eyebrow">
129	            İlerleme
130	          </div>
131	          <div class="mid num">
132	            %{{ percent }}
133	          </div>
134	        </div>
135	        <span class="spacer" />
136	        <span
137	          v-if="finished && snap"
138	          class="conn finished"
139	          :class="snap.status"
140	          data-test="finished"
141	        >{{ statusLabels[snap.status] }}</span>
142	        <span
143	          v-else
144	          class="conn"
145	          :class="state"
146	          data-test="connection"
147	        >
148	          {{ state === 'live' ? 'Canlı' : state === 'reconnecting' ? 'Bağlantı koptu, yeniden bağlanıyor…' : 'Bağlanıyor…' }}
149	        </span>
150	      </div>
151	      <p
152	        v-if="planned"
153	        class="muted"
154	        data-test="schedule-delay"
155	      >
156	        Planlanan: {{ planned.at }} (İstanbul saati) · başladı: {{ planned.started }}
157	        <template v-if="planned.late >= 1">
158	          · {{ planned.late }} dk gecikme (sistem o sırada çalışmıyordu)
159	        </template>
160	      </p>
161	      <p
162	        v-if="snap?.expanding"
163	        class="muted"
164	        data-test="expanding"
165	      >
166	        Mesajlar kuyruğa alınıyor…
167	      </p>
168	      <template v-if="snap && !snap.expanding">
169	        <div
170	          class="stack"
171	          aria-hidden="true"
172	        >
173	          <span
174	            class="sent"
175	            :style="{ width: share(snap.totals.sent) }"
176	          />
177	          <span
178	            class="skipped"
179	            :style="{ width: share(snap.totals.skipped) }"
180	          />
181	          <span
182	            class="retry"
183	            :style="{ width: share(snap.totals.retry) }"
184	          />
185	          <span
186	            class="failed"
187	            :style="{ width: share(snap.totals.failed) }"
188	          />
189	        </div>
190	        <progress
191	          class="sr"
192	          :value="snap.progress"
193	          max="1"
194	          data-test="progress"
195	        />
196	        <div class="legend">
197	          <span><i class="sent" />Gönderildi</span>
198	          <span><i class="skipped" />Atlandı</span>
199	          <span><i class="retry" />Tekrar denenecek</span>
200	          <span><i class="failed" />Başarısız</span>
201	          <span><i />Sırada</span>
202	        </div>
203	      </template>
204	    </div>
205	
206	    <div
207	      v-if="snap && !snap.expanding"
208	      class="chans"
209	    >
210	      <section
211	        v-for="k in cards"
212	        :key="k.ch"
213	        class="card chan"
214	        :data-test="`channel-${k.ch}`"
215	      >
216	        <header>
217	          <span
218	            class="dot"
219	            :class="k.ch"
220	          />
221	          <h3>{{ channelLabels[k.ch] }}</h3>
222	          <span class="spacer" />
223	          <span class="muted num">%{{ k.percent }}</span>
224	        </header>
225	        <div class="tiles num">
226	          <div class="tile">
227	            <small>Gönderildi</small><strong>{{ fmt.format(k.c.sent) }}</strong>
228	          </div>
229	          <div class="tile">
230	            <small>Sırada</small><strong>{{ fmt.format(k.c.pending + k.c.in_flight) }}</strong>
231	          </div>
232	          <div class="tile warn">
233	            <small>Tekrar denenecek</small><strong>{{ fmt.format(k.c.retry) }}</strong>
234	          </div>
235	          <div class="tile bad">
236	            <small>Başarısız</small><strong>{{ fmt.format(k.c.failed) }}</strong>
237	          </div>
238	        </div>
239	        <svg
240	          class="spark"
241	          :viewBox="`0 0 ${chart.w} ${chart.h}`"
242	          preserveAspectRatio="none"
243	          role="img"
244	          :aria-label="`${channelLabels[k.ch]}: saniyelik istek, sınır ${limit}`"
245	        >
246	          <line
247	            x1="0"
248	            :x2="chart.w"
249	            :y1="y(limit)"
250	            :y2="y(limit)"
251	            class="limit"
252	            data-test="rate-limit"
253	          />
254	          <path
255	            :d="area(k.ch)"
256	            class="area"
257	            :class="k.ch"
258	          />
259	          <path
260	            :d="line(k.ch)"
261	            class="line"
262	            :class="k.ch"
263	            data-test="rate-line"
264	          />
265	        </svg>
266	        <p class="muted num">
267	          Şu an {{ rate(k.c.requests_per_s) }} istek/sn · tepe {{ rate(k.peak) }} · sınır {{ limit }}/sn
268	        </p>
269	      </section>
270	    </div>
271	
272	    <section
273	      v-if="snap && !snap.expanding"
274	      class="card"
275	    >
276	      <div class="card-head">
277	        <h2>Sorunlar</h2>
278	        <span class="muted">Sağlayıcının 429 ile geri çevirdiği istek: {{ fmt.format(throttled) }}; her biri bekleme süresinden sonra yeniden denenir.</span>
279	      </div>
280	      <div
281	        v-if="Object.keys(snap.failure_reasons).length"
282	        class="reasons"
283	        data-test="failure-reasons"
284	      >
285	        <span class="label">Başarısızlık nedenleri</span>
286	        <span
287	          v-for="(n, reason) in snap.failure_reasons"
288	          :key="reason"
289	          class="chip bad"
290	        >{{ failureLabels[reason] ?? reason }}: {{ n }}</span>
291	      </div>
292	      <div
293	        v-if="Object.keys(snap.skip_reasons).length"
294	        class="reasons"
295	        data-test="skip-reasons"
296	      >
297	        <span class="label">Atlananlar</span>
298	        <span
299	          v-for="(n, reason) in snap.skip_reasons"
300	          :key="reason"
301	          class="chip"
302	        >{{ excludedLabels[reason] ?? reason }}: {{ n }}</span>
303	      </div>
304	      <p
305	        v-if="!Object.keys(snap.failure_reasons).length && !Object.keys(snap.skip_reasons).length"
306	        class="muted"
307	      >
308	        Başarısız ya da atlanan mesaj yok.
309	      </p>
310	      <details class="table">
311	        <summary>Ayrıntılı tablo</summary>
312	        <div class="table-wrap">
313	          <table>
314	            <thead>
315	              <tr>
316	                <th>Kanal</th>
317	                <th>Toplam</th>
318	                <th>Kuyrukta</th>
319	                <th>İşleniyor</th>
320	                <th>Tekrar denenecek</th>
321	                <th>Gönderildi</th>
322	                <th>Başarısız</th>
323	                <th>Atlandı</th>
324	                <th>İstek/sn</th>
325	                <th>Gönderildi/sn</th>
326	              </tr>
327	            </thead>
328	            <tbody>
329	              <tr
330	                v-for="r in rows"
331	                :key="r.name"
332	                :class="{ total: r.name === 'total' }"
333	                :data-test="`row-${r.name}`"
334	              >
335	                <td>{{ label(r.name) }}</td>
336	                <td>{{ r.total }}</td>
337	                <td>{{ r.pending }}</td>
338	                <td>{{ r.inFlight }}</td>
339	                <td>{{ r.retry }}</td>
340	                <td>{{ r.sent }}</td>
341	                <td>{{ r.failed }}</td>
342	                <td>{{ r.skipped }}</td>
343	                <td>{{ rate(r.requestsPerSecond) }}</td>
344	                <td>{{ rate(r.sentPerSecond) }}</td>
345	              </tr>
346	            </tbody>
347	          </table>
348	        </div>
349	        <p class="muted">
350	          Hız sınırı: kanal başına saniyede {{ limit }} istek; tekrar denemeler de bu sınırdan pay alır.
351	        </p>
352	      </details>
353	    </section>
354	  </section>
355	</template>
356	
357	<style scoped>
358	.dash {
359	  display: grid;
360	  gap: 1rem;
361	  min-width: 0;
362	}
363	.top {
364	  display: flex;
365	  flex-wrap: wrap;
366	  gap: 0.8rem 2rem;
367	  align-items: flex-end;
368	}
369	.spacer {
370	  flex: 1;
371	}
372	.big {
373	  font-size: 2.4rem;
374	  font-weight: 700;
375	  letter-spacing: -0.02em;
376	  line-height: 1.1;
377	}
378	.big small {
379	  font-size: 1rem;
380	  font-weight: 500;
381	  color: var(--muted);
382	  letter-spacing: 0;
383	}
384	.mid {
385	  font-size: 1.6rem;
386	  font-weight: 600;
387	  line-height: 1.1;
388	}
389	.conn {
390	  display: inline-flex;
391	  align-items: center;
392	  gap: 0.4rem;
393	  font-size: 0.85rem;
394	  font-weight: 600;
395	  color: var(--muted);
396	}
397	.conn::before {
398	  content: '';
399	  width: 8px;
400	  height: 8px;
401	  border-radius: 50%;
402	  background: currentColor;
403	}
404	.conn.live {
405	  color: var(--ok);
406	}
407	.conn.live::before {
408	  animation: pulse 1.6s infinite;
409	}
410	.conn.reconnecting {
411	  color: var(--warn);
412	}
413	@keyframes pulse {
414	  50% {
415	    opacity: 0.3;
416	  }
417	}
418	.stack {
419	  height: 14px;
420	  border-radius: 999px;
421	  overflow: hidden;
422	  display: flex;
423	  background: var(--sunken);
424	}
425	.stack span {
426	  height: 100%;
427	  transition: width 0.5s;
428	}
429	.sent {
430	  background: var(--ok);
431	}
432	.skipped {
433	  background: var(--muted);
434	}
435	.retry {
436	  background: var(--warn);
437	}
438	.failed {
439	  background: var(--bad);
440	}
441	.legend {
442	  display: flex;
443	  flex-wrap: wrap;
444	  gap: 0.3rem 1rem;
445	  font-size: 0.8rem;
446	  color: var(--muted);
447	}
448	.legend i {
449	  display: inline-block;
450	  width: 10px;
451	  height: 10px;
452	  border-radius: 3px;
453	  margin-right: 0.35rem;
454	  vertical-align: -1px;
455	}
456	.legend i:not([class]) {
457	  background: var(--sunken);
458	  border: 1px solid var(--line);
459	}
460	.sr {
461	  position: absolute;
462	  width: 1px;
463	  height: 1px;
464	  overflow: hidden;
465	  clip-path: inset(50%);
466	}
467	.conn.finished {
468	  color: var(--ok);
469	}
470	.conn.finished.completed_with_failures {
471	  color: var(--bad);
472	}
473	.chans {
474	  display: grid;
475	  grid-template-columns: repeat(auto-fit, minmax(min(100%, 22rem), 1fr));
476	  gap: 1rem;
477	}
478	.chan header {
479	  display: flex;
480	  align-items: center;
481	  gap: 0.5rem;
482	}
483	.chan h3 {
484	  margin: 0;
485	  font-size: 1rem;
486	}
487	.dot {
488	  width: 10px;
489	  height: 10px;
490	  border-radius: 3px;
491	}
492	.dot.sms {
493	  background: var(--sms);
494	}
495	.dot.email {
496	  background: var(--email);
497	}
498	.tiles {
499	  display: grid;
500	  grid-template-columns: repeat(4, minmax(0, 1fr));
501	  gap: 0.5rem;
502	}
503	.tile {
504	  background: var(--sunken);
505	  border-radius: 8px;
506	  padding: 0.45rem 0.6rem;
507	  display: grid;
508	  min-width: 0;
509	}
510	.tile small {
511	  font-size: 0.72rem;
512	  color: var(--muted);
513	  white-space: nowrap;
514	  overflow: hidden;
515	  text-overflow: ellipsis;
516	}
517	.tile strong {
518	  font-size: 1.1rem;
519	}
520	.tile.warn strong {
521	  color: var(--warn);
522	}
523	.tile.bad strong {
524	  color: var(--bad);
525	}
526	.spark {
527	  width: 100%;
528	  height: 72px;
529	  display: block;
530	}
531	.limit {
532	  stroke: var(--bad);
533	  stroke-dasharray: 4 4;
534	  stroke-width: 1;
535	  vector-effect: non-scaling-stroke;
536	}
537	.line {
538	  fill: none;
539	  stroke-width: 2;
540	  vector-effect: non-scaling-stroke;
541	}
542	.line.sms {
543	  stroke: var(--sms);
544	}
545	.line.email {
546	  stroke: var(--email);
547	}
548	.area {
549	  opacity: 0.15;
550	}
551	.area.sms {
552	  fill: var(--sms);
553	}
554	.area.email {
555	  fill: var(--email);
556	}
557	.reasons {
558	  display: flex;
559	  flex-wrap: wrap;
560	  gap: 0.4rem;
561	  align-items: center;
562	}
563	.label {
564	  font-size: 0.85rem;
565	  font-weight: 600;
566	  margin-right: 0.3rem;
567	}
568	.chip {
569	  font-size: 0.8rem;
570	  padding: 0.15rem 0.6rem;
571	  border-radius: 999px;
572	  background: var(--sunken);
573	  color: var(--muted);
574	}
575	.chip.bad {
576	  background: var(--bad-soft);
577	  color: var(--bad);
578	}
579	.table summary {
580	  cursor: pointer;
581	  color: var(--accent);
582	  font-size: 0.9rem;
583	}
584	.table-wrap {
585	  overflow-x: auto;
586	  margin: 0.6rem 0;
587	}
588	table {
589	  width: 100%;
590	  border-collapse: collapse;
591	  font-variant-numeric: tabular-nums;
592	  font-size: 0.85rem;
593	}
594	th,
595	td {
596	  border-bottom: 1px solid var(--line);
597	  padding: 0.3rem 0.35rem;
598	  text-align: right;
599	}
600	th {
601	  vertical-align: bottom;
602	}
603	th:first-child,
604	td:first-child {
605	  text-align: left;
606	  /* The channel stays in view when a narrow screen scrolls the table. */
607	  position: sticky;
608	  left: 0;
609	  background: var(--surface);
610	}
611	.total td {
612	  font-weight: 600;
613	}
614	p {
615	  margin: 0;
616	}
617	.muted {
618	  color: var(--muted);
619	  font-size: 0.85rem;
620	}
621	@media (max-width: 640px) {
622	  .tiles {
623	    grid-template-columns: repeat(2, minmax(0, 1fr));
624	  }
625	  .big {
626	    font-size: 1.9rem;
627	  }
628	}
629	</style>
630	
```

### Araç çağrısı: Grep

```
{
 "pattern": "data-test=|getByTestId|\\[data-test",
 "path": "~/Desktop/case_study_claude/web/e2e/sample-brief.e2e.ts",
 "output_mode": "content"
}
```

#### Araç sonucu

```
26:  const cells = await page.locator('[data-test="row-total"] td').allTextContents()
36:  await page.locator('[data-test="create"]').click()
43:  await page.locator('[data-test="generate-segment"]').click()
44:  await expect(page.locator('[data-test="reach-sms"]')).toContainText('192 kişiye gidecek')
45:  await expect(page.locator('[data-test="reach-email"]')).toContainText('215 kişiye gidecek')
56:      const text = document.querySelector('[data-test="draft-sms_text"]')?.textContent ?? ''
61:  await page.locator('[data-test="generate-content"]').click()
62:  await expect(page.locator('[data-test="content-editor"]')).toBeVisible({ timeout: 90_000 })
69:  await page.locator('[data-test="approve"]').click()
70:  await expect(page.locator('[data-test="open-send"]')).toBeEnabled()
80:  await page.locator('[data-test="open-send"]').click()
81:  await page.locator('[data-test="confirm-send"]').click()
82:  const connection = page.locator('[data-test="connection"]')
84:  await expect(page.locator('[data-test="finished"]')).toHaveCount(0)
99:  await expect(page.locator('[data-test="finished"]')).toHaveText('Tamamlandı', { timeout: 180_000 })
108:    await expect(page.locator('[data-test="finished"]')).toHaveText('Tamamlandı')
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/e2e/sample-brief.e2e.ts"
}
```

#### Araç sonucu

```
1	import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
2	
3	import { expect, test, type Page } from '@playwright/test'
4	
5	// R57, R44, R20d: the sample brief from the new campaign page to a completed
6	// send, the way a person does it: the audience (192 SMS, 215 e-mail), the
7	// content streaming in, approval, the send with an api restart on the way,
8	// and the dashboard at "Tamamlandı". The mock LLM answers (no API key in
9	// tests). Every wait has a generous limit; the measured times are printed.
10	
11	const sample =
12	  "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."
13	const out = process.env.E2E_OUT ?? 'test-results'
14	const shots = process.env.SCREENSHOTS === '1' ? (process.env.SHOTS_DIR ?? 'shots') : ''
15	
16	async function shot(page: Page, name: string): Promise<void> {
17	  if (!shots) return
18	  // From the top: the side column is sticky and would follow the scroll.
19	  await page.evaluate(() => window.scrollTo(0, 0))
20	  await page.screenshot({ path: `${shots}/${name}.png`, fullPage: true })
21	}
22	
23	// The dashboard's total row: messages, waiting, in flight, to retry, sent,
24	// failed, skipped.
25	async function totals(page: Page) {
26	  const cells = await page.locator('[data-test="row-total"] td').allTextContents()
27	  const [total, pending, inFlight, retry, sent, failed, skipped] = cells.slice(1, 8).map((c) => Number(c.replace(/\D/g, '')))
28	  return { total, pending, inFlight, retry, sent, failed, skipped }
29	}
30	
31	test('the sample brief goes from the new campaign page to a completed send', async ({ page }) => {
32	  // 1. A new campaign with the sample brief, both channels.
33	  await page.goto('/kampanyalar/yeni')
34	  await page.locator('#brief').fill(sample)
35	  await shot(page, '01-yeni-kampanya')
36	  await page.locator('[data-test="create"]').click()
37	  await expect(page).toHaveURL(/\/kampanyalar\/[0-9a-f-]{36}$/)
38	  const id = page.url().split('/').pop() ?? ''
39	  mkdirSync(out, { recursive: true })
40	  writeFileSync(`${out}/campaign-id`, id)
41	
42	  // 2. The audience: the agreed rule's reach (Y2).
43	  await page.locator('[data-test="generate-segment"]').click()
44	  await expect(page.locator('[data-test="reach-sms"]')).toContainText('192 kişiye gidecek')
45	  await expect(page.locator('[data-test="reach-email"]')).toContainText('215 kişiye gidecek')
46	  await shot(page, '02-kitle')
47	
48	  // 3. The content streams in pieces (R7b: at least 5 updates); then the
49	  //    validated result replaces the draft. The page counts the different
50	  //    SMS drafts it shows itself (a MutationObserver), so the count does
51	  //    not depend on how fast the test can look.
52	  await page.evaluate(() => {
53	    const seen = new Set<string>()
54	    ;(window as unknown as { __drafts: Set<string> }).__drafts = seen
55	    new MutationObserver(() => {
56	      const text = document.querySelector('[data-test="draft-sms_text"]')?.textContent ?? ''
57	      if (text !== '') seen.add(text)
58	    }).observe(document.body, { subtree: true, childList: true, characterData: true })
59	  })
60	  const started = Date.now()
61	  await page.locator('[data-test="generate-content"]').click()
62	  await expect(page.locator('[data-test="content-editor"]')).toBeVisible({ timeout: 90_000 })
63	  const drafts = await page.evaluate(() => (window as unknown as { __drafts: Set<string> }).__drafts.size)
64	  console.log(`content: ${drafts} different drafts while streaming, done in ${((Date.now() - started) / 1000).toFixed(1)} s`)
65	  expect(drafts).toBeGreaterThanOrEqual(5)
66	  await shot(page, '03-icerik')
67	
68	  // 4. Approval: the sample brief raises no warning.
69	  await page.locator('[data-test="approve"]').click()
70	  await expect(page.locator('[data-test="open-send"]')).toBeEnabled()
71	  await shot(page, '04-onay')
72	
73	  // 5. The send, with the api restarted while it runs (R20d): the dashboard
74	  //    loses its live stream, reconnects by itself once the api is back, and
75	  //    its numbers add up. scripts/e2e.sh restarts the api when this test
76	  //    asks (a marker file in the shared results directory) and answers with
77	  //    the campaign's status at the moment the api stopped, once the api is
78	  //    healthy again. (The browser's offline mode does not cut a stream that
79	  //    is already open.)
80	  await page.locator('[data-test="open-send"]').click()
81	  await page.locator('[data-test="confirm-send"]').click()
82	  const connection = page.locator('[data-test="connection"]')
83	  await expect(connection).toHaveText('Canlı')
84	  await expect(page.locator('[data-test="finished"]')).toHaveCount(0)
85	  writeFileSync(`${out}/restart-api`, '')
86	  await expect(connection).not.toHaveText('Canlı', { timeout: 60_000 })
87	  await expect
88	    .poll(() => existsSync(`${out}/api-restarted`) || existsSync(`${out}/api-restart-failed`), { timeout: 150_000, intervals: [100] })
89	    .toBe(true)
90	  expect(existsSync(`${out}/api-restart-failed`), 'the api did not come back (see the script output)').toBe(false)
91	  expect(readFileSync(`${out}/api-restarted`, 'utf8').replace(/\n$/, ''), 'the campaign was still sending when the api stopped').toBe('sending')
92	  const back = Date.now()
93	  await expect(connection).toHaveText('Canlı', { timeout: 30_000 })
94	  console.log(`dashboard live again ${((Date.now() - back) / 1000).toFixed(1)} s after the api was back (R20d: at most 5 s)`)
95	  const t = await totals(page)
96	  expect(t.pending + t.inFlight + t.retry + t.sent + t.failed + t.skipped).toBe(t.total)
97	
98	  // 6. The end: completed, every message sent.
99	  await expect(page.locator('[data-test="finished"]')).toHaveText('Tamamlandı', { timeout: 180_000 })
100	  const end = await totals(page)
101	  expect(end).toEqual({ total: 407, pending: 0, inFlight: 0, retry: 0, sent: 407, failed: 0, skipped: 0 })
102	  await shot(page, '05-gonderim')
103	
104	  // 7. The same pages on a phone-sized screen (README).
105	  if (shots) {
106	    await page.setViewportSize({ width: 390, height: 844 })
107	    await page.reload()
108	    await expect(page.locator('[data-test="finished"]')).toHaveText('Tamamlandı')
109	    await shot(page, '06-telefon-kampanya')
110	    await page.goto('/')
111	    await expect(page.locator(`a[href="/kampanyalar/${id}"]`)).toBeVisible()
112	    await shot(page, '07-telefon-liste')
113	  }
114	})
115	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/ContentPanel.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import { computed, onBeforeUnmount, ref } from 'vue'
3	
4	import type { ContentField } from '../api/types'
5	import { fieldMessage } from '../i18n/errors'
6	import { discardText, fieldLabels } from '../i18n/tr'
7	import { useCampaignStore } from '../stores/campaign'
8	import ContentEditor from './ContentEditor.vue'
9	import ContentWarnings from './ContentWarnings.vue'
10	import ErrorBanner from './ErrorBanner.vue'
11	import RecipientPreview from './RecipientPreview.vue'
12	
13	// The content step (R7–R12): the model's answer streams into a draft; only
14	// the validated result is kept and shown with its warnings, the editor and
15	// the recipient preview. Everything the model wrote is rendered as text
16	// (R30b).
17	const props = withDefaults(defineProps<{ busy?: boolean }>(), { busy: false })
18	const store = useCampaignStore()
19	
20	const fields: ContentField[] = ['sms_text', 'email_subject', 'email_body']
21	const run = computed(() => store.content)
22	const running = computed(() => run.value.status === 'waiting' || run.value.status === 'streaming')
23	const hasSegment = computed(() => store.detail?.segment != null)
24	const saved = computed(() => store.detail?.content ?? null)
25	const disabled = computed(
26	  () => props.busy || running.value || !hasSegment.value || store.generating || store.detail?.generation.in_progress === true,
27	)
28	const lastDiscard = computed(() => run.value.discarded.at(-1) ?? null)
29	// R25c: without content the person can write it; the server checks it like
30	// the model's (R11b).
31	const writing = ref(false)
32	
33	const elapsed = ref(0)
34	let timer: ReturnType<typeof setInterval> | undefined
35	function stopTimer() {
36	  if (timer !== undefined) clearInterval(timer)
37	  timer = undefined
38	}
39	onBeforeUnmount(stopTimer)
40	
41	// R39c, D13: a retry reads the campaign first; it generates again only when
42	// the fresh campaign does not answer the failure already.
43	async function retry() {
44	  if (await store.refreshForContentRetry()) return
45	  await generate()
46	}
47	
48	async function generate() {
49	  elapsed.value = 0
50	  stopTimer()
51	  timer = setInterval(() => {
52	    elapsed.value += 1
53	  }, 1000)
54	  try {
55	    await store.generateContent()
56	  } finally {
57	    stopTimer()
58	  }
59	}
60	</script>
61	
62	<template>
63	  <section class="card">
64	    <h2>İçerik</h2>
65	    <div class="actions">
66	      <button
67	        type="button"
68	        :class="{ primary: !saved }"
69	        :disabled="disabled"
70	        data-test="generate-content"
71	        @click="generate"
72	      >
73	        {{ saved ? 'İçeriği yeniden üret' : 'İçeriği üret' }}
74	      </button>
75	      <button
76	        v-if="!saved && !running && hasSegment && !writing"
77	        type="button"
78	        :disabled="disabled"
79	        data-test="write-content"
80	        @click="writing = true"
81	      >
82	        İçeriği elle yaz
83	      </button>
84	      <span
85	        v-if="!hasSegment"
86	        class="muted"
87	      >Önce kitleyi çıkarın: metinler kitledeki en uzun adlara göre ölçülür.</span>
88	    </div>
89	
90	    <template v-if="running">
91	      <p
92	        v-if="run.status === 'waiting'"
93	        class="muted"
94	        data-test="content-waiting"
95	      >
96	        İçerik hazırlanıyor… {{ elapsed }} sn
97	      </p>
98	      <div
99	        v-if="lastDiscard"
100	        class="discarded"
101	        data-test="draft-discarded"
102	      >
103	        <p>{{ discardText(lastDiscard.n, lastDiscard.reason) }}</p>
104	        <ul v-if="lastDiscard.errors.length">
105	          <li
106	            v-for="(e, i) in lastDiscard.errors"
107	            :key="i"
108	          >
109	            {{ fieldMessage(e.code, e.params) }}
110	          </li>
111	        </ul>
112	      </div>
113	      <div class="draft">
114	        <div
115	          v-for="f in fields"
116	          :key="f"
117	        >
118	          <h4>{{ fieldLabels[f] }}</h4>
119	          <p
120	            class="text"
121	            :data-test="`draft-${f}`"
122	          >
123	            {{ run.draft[f] }}
124	          </p>
125	        </div>
126	      </div>
127	    </template>
128	
129	    <div
130	      v-if="run.status === 'error'"
131	      data-test="content-error"
132	    >
133	      <ErrorBanner
134	        :error="run.error"
135	        retry
136	        @retry="retry"
137	        @expired="store.dismissContentError()"
138	      />
139	    </div>
140	
141	    <ContentEditor
142	      v-if="writing && !saved && !running"
143	      :saved="null"
144	      :env="store.detail?.content_env ?? null"
145	      :disabled="disabled"
146	    />
147	
148	    <template v-if="saved && !running">
149	      <p
150	        class="muted"
151	        data-test="content-provenance"
152	      >
153	        <template v-if="saved.source === 'human'">
154	          Elle yazıldı ya da düzenlendi (sürüm {{ saved.seq }}).
155	        </template>
156	        <template v-else-if="saved.llm">
157	          {{ saved.llm.attempts > 1 ? `${saved.llm.attempts} denemede üretildi` : 'İlk denemede üretildi' }} (sürüm {{ saved.seq }}).
158	        </template>
159	      </p>
160	      <ContentWarnings :warnings="saved.warnings" />
161	      <ContentEditor
162	        :key="saved.id"
163	        :saved="saved"
164	        :env="store.detail?.content_env ?? null"
165	        :disabled="disabled"
166	      />
167	      <RecipientPreview :key="`preview-${saved.id}`" />
168	    </template>
169	  </section>
170	</template>
171	
172	<style scoped>
173	.actions {
174	  display: flex;
175	  flex-wrap: wrap;
176	  gap: 0.8rem;
177	  align-items: center;
178	}
179	.muted {
180	  color: var(--muted);
181	  margin: 0;
182	}
183	.draft h4 {
184	  margin: 0.4rem 0 0.2rem;
185	}
186	.text {
187	  margin: 0;
188	  white-space: pre-wrap;
189	  overflow-wrap: anywhere;
190	  background: var(--sunken);
191	  padding: 0.4rem 0.6rem;
192	  border-radius: 4px;
193	  min-height: 1.2rem;
194	}
195	.discarded {
196	  border: 1px solid var(--warn-line);
197	  background: var(--warn-soft);
198	  padding: 0.5rem 0.8rem;
199	  border-radius: 6px;
200	}
201	.discarded p,
202	.discarded ul {
203	  margin: 0;
204	}
205	</style>
206	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/ContentEditor.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import { computed, onBeforeUnmount, ref, watch } from 'vue'
3	
4	import { toApiError, type ApiError } from '../api/client'
5	import type { ContentEnv, ContentTexts, ContentVersion } from '../api/types'
6	import { useCampaignStore } from '../stores/campaign'
7	import { fieldLength, normalizeText, smsInfo } from '../text/count'
8	import ErrorBanner from './ErrorBanner.vue'
9	import LiveDraft from './LiveDraft.vue'
10	
11	// Edits the three texts (R11), or writes them from scratch when there is no
12	// content yet (R25c: the model could not write it). The counters measure
13	// like the server: the text as it is stored, the audience's longest values
14	// and the SMS footer included, the body at least as written (Y4, shared
15	// vectors); the server checks again on save.
16	const props = withDefaults(defineProps<{ saved: ContentVersion | null; env: ContentEnv | null; disabled?: boolean }>(), {
17	  disabled: false,
18	})
19	const store = useCampaignStore()
20	
21	const empty: ContentTexts = { sms_text: '', email_subject: '', email_body: '' }
22	const start = props.saved?.content ?? empty
23	const draft = ref<ContentTexts>({ ...start })
24	const saving = ref(false)
25	const error = ref<ApiError | null>(null)
26	const help = 'Kişiselleştirme: {{first_name}}, {{last_name}}, {{city}}. Sayaçlar kitledeki en uzun değerlerle ve SMS altbilgisiyle en kötü durumu gösterir.'
27	
28	const vars = computed(() => props.env?.variables ?? [])
29	const footer = computed(() => props.env?.sms_footer ?? '')
30	const smsLen = computed(() => fieldLength('sms_text', draft.value.sms_text, props.env?.bounds.sms ?? {}, footer.value, vars.value))
31	const subjectLen = computed(() => fieldLength('email_subject', draft.value.email_subject, props.env?.bounds.email ?? {}, '', vars.value))
32	const bodyLen = computed(() => fieldLength('email_body', draft.value.email_body, props.env?.bounds.email ?? {}, '', vars.value))
33	// R8e: the parts of the SMS as it goes out, the footer on its own line.
34	const sms = computed(() => {
35	  const text = normalizeText('sms_text', draft.value.sms_text)
36	  return smsInfo(footer.value === '' ? text : `${text}\n${footer.value}`)
37	})
38	const over = computed(() => smsLen.value > 160 || subjectLen.value > 80 || bodyLen.value > 5000)
39	const changed = computed(
40	  () =>
41	    draft.value.sms_text !== start.sms_text ||
42	    draft.value.email_subject !== start.email_subject ||
43	    draft.value.email_body !== start.email_body,
44	)
45	
46	// R8d: what is left of each limit, or by how much it is exceeded.
47	function remaining(length: number, limit: number): string {
48	  return length <= limit ? `kalan ${limit - length}` : `${limit} sınırını ${length - limit} aşıyor`
49	}
50	
51	// Approval waits for unsaved edits (R8d): they would not be what is approved.
52	watch(changed, (v) => {
53	  store.contentDirty = v
54	}, { immediate: true })
55	onBeforeUnmount(() => {
56	  store.contentDirty = false
57	})
58	
59	async function save() {
60	  saving.value = true
61	  try {
62	    await store.putContent(draft.value)
63	    error.value = null
64	  } catch (e) {
65	    error.value = toApiError(e)
66	  } finally {
67	    saving.value = false
68	  }
69	}
70	</script>
71	
72	<template>
73	  <form
74	    class="editor"
75	    data-test="content-editor"
76	    @submit.prevent="save"
77	  >
78	    <div class="fields">
79	      <label>
80	        <span class="head">SMS
81	          <span
82	            class="count"
83	            :class="{ over: smsLen > 160, near: smsLen <= 160 && smsLen > 160 * 0.9 }"
84	            data-test="count-sms_text"
85	          >{{ smsLen }} / 160</span>
86	        </span>
87	        <small
88	          class="remaining"
89	          :class="{ over: smsLen > 160 }"
90	          data-test="remaining-sms_text"
91	        >{{ remaining(smsLen, 160) }}</small>
92	        <textarea
93	          v-model="draft.sms_text"
94	          rows="3"
95	          :disabled="disabled || saving"
96	          data-test="edit-sms_text"
97	        />
98	        <small
99	          class="muted"
100	          data-test="sms-info"
101	        >{{ sms.encoding === 'gsm7' ? 'GSM-7' : 'UCS-2' }}, {{ sms.parts }} parça (bilgi; sınır her durumda 160 karakter)</small>
102	      </label>
103	      <label>
104	        <span class="head">Konu
105	          <span
106	            class="count"
107	            :class="{ over: subjectLen > 80, near: subjectLen <= 80 && subjectLen > 80 * 0.9 }"
108	            data-test="count-email_subject"
109	          >{{ subjectLen }} / 80</span>
110	        </span>
111	        <small
112	          class="remaining"
113	          :class="{ over: subjectLen > 80 }"
114	          data-test="remaining-email_subject"
115	        >{{ remaining(subjectLen, 80) }}</small>
116	        <input
117	          v-model="draft.email_subject"
118	          :disabled="disabled || saving"
119	          data-test="edit-email_subject"
120	        >
121	      </label>
122	      <label>
123	        <span class="head">Gövde
124	          <span
125	            class="count"
126	            :class="{ over: bodyLen > 5000, near: bodyLen <= 5000 && bodyLen > 5000 * 0.9 }"
127	            data-test="count-email_body"
128	          >{{ bodyLen }} / 5000</span>
129	        </span>
130	        <small
131	          class="remaining"
132	          :class="{ over: bodyLen > 5000 }"
133	          data-test="remaining-email_body"
134	        >{{ remaining(bodyLen, 5000) }}</small>
135	        <textarea
136	          v-model="draft.email_body"
137	          rows="8"
138	          :disabled="disabled || saving"
139	          data-test="edit-email_body"
140	        />
141	      </label>
142	      <p class="muted">
143	        {{ help }}
144	      </p>
145	      <ErrorBanner :error="error" />
146	      <div class="buttons">
147	        <button
148	          type="submit"
149	          class="primary"
150	          :disabled="disabled || saving || !changed || over"
151	          data-test="save-content"
152	        >
153	          Değişiklikleri kaydet
154	        </button>
155	        <button
156	          v-if="changed && !disabled"
157	          type="button"
158	          class="quiet"
159	          data-test="undo-content"
160	          @click="draft = { ...start }"
161	        >
162	          Geri al
163	        </button>
164	      </div>
165	    </div>
166	    <LiveDraft
167	      :draft="draft"
168	      :footer="footer"
169	    />
170	  </form>
171	</template>
172	
173	<style scoped>
174	.editor {
175	  display: grid;
176	  grid-template-columns: minmax(0, 1fr) minmax(0, 0.85fr);
177	  gap: 1.1rem;
178	  align-items: start;
179	}
180	.fields {
181	  display: grid;
182	  gap: 0.8rem;
183	  min-width: 0;
184	}
185	.buttons {
186	  display: flex;
187	  flex-wrap: wrap;
188	  gap: 0.5rem;
189	}
190	@media (max-width: 760px) {
191	  .editor {
192	    grid-template-columns: minmax(0, 1fr);
193	  }
194	}
195	label {
196	  display: grid;
197	  gap: 0.25rem;
198	}
199	.head {
200	  display: flex;
201	  justify-content: space-between;
202	  font-weight: 600;
203	}
204	.count {
205	  font-size: 0.75rem;
206	  font-weight: 600;
207	  padding: 0.05rem 0.5rem;
208	  border-radius: 999px;
209	  background: var(--ok-soft);
210	  color: var(--ok);
211	  font-variant-numeric: tabular-nums;
212	}
213	.count.near {
214	  background: var(--warn-soft);
215	  color: var(--warn);
216	}
217	.count.over {
218	  background: var(--bad-soft);
219	}
220	.remaining {
221	  font-size: 0.8rem;
222	  color: var(--muted);
223	}
224	.over {
225	  color: var(--bad);
226	  font-weight: 600;
227	}
228	textarea {
229	  resize: vertical;
230	}
231	.muted {
232	  color: var(--muted);
233	  margin: 0;
234	  font-size: 0.85rem;
235	}
236	</style>
237	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/text/count.ts"
}
```

#### Araç sonucu

```
1	// Text rules shared with the backend (internal/textx, Y4, R8b): length is the
2	// number of Unicode code points of the NFC form. String.length counts UTF-16
3	// units ("🌸".length is 2) and must not be used for limits. Both sides are
4	// tested against src/shared/text-vectors.json.
5	
6	// White space as Go's unicode.IsSpace defines it (backend textx.TrimSpace):
7	// String.prototype.trim also strips U+FEFF and keeps U+0085, so a brief near
8	// a limit could get different verdicts on the two sides.
9	const space = '[\\t\\n\\v\\f\\r \\u0085\\u00a0\\u1680\\u2000-\\u200a\\u2028\\u2029\\u202f\\u205f\\u3000]'
10	const edges = new RegExp(`^${space}+|${space}+$`, 'g')
11	
12	/** s without leading and trailing white space, as the backend trims it. */
13	export function trimSpace(s: string): string {
14	  return s.replace(edges, '')
15	}
16	
17	/** Number of code points after NFC normalization. */
18	export function countRunes(s: string): number {
19	  return [...s.normalize('NFC')].length
20	}
21	
22	/** Whether s has at most `limit` code points after NFC. */
23	export function fits(s: string, limit: number): boolean {
24	  return countRunes(s) <= limit
25	}
26	
27	/** NFC form of s cut to at most `max` code points, never splitting one. */
28	export function truncate(s: string, max: number): string {
29	  if (max <= 0) return ''
30	  return [...s.normalize('NFC')].slice(0, max).join('')
31	}
32	
33	export type SMSEncoding = 'gsm7' | 'ucs2'
34	
35	export interface SMSInfo {
36	  encoding: SMSEncoding
37	  /** GSM-7 septets (extension characters count twice) or UTF-16 units. */
38	  units: number
39	  parts: number
40	}
41	
42	const gsm7Basic = new Set(
43	  '@£$¥èéùìòÇ\nØø\rÅåΔ_ΦΓΛΩΠΨΣΘΞÆæßÉ !"#¤%&\'()*+,-./0123456789:;<=>?' +
44	    '¡ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÑÜ§¿abcdefghijklmnopqrstuvwxyzäöñüà',
45	)
46	const gsm7Extension = new Set('\f^{}\\[~]|€')
47	
48	function parts(units: number, single: number, multi: number): number {
49	  if (units === 0) return 0
50	  if (units <= single) return 1
51	  return Math.ceil(units / multi)
52	}
53	
54	/**
55	 * Encoding and part count of an SMS (R8e). Information only: the limit is
56	 * always 160 code points (Y4).
57	 */
58	export function smsInfo(s: string): SMSInfo {
59	  const text = s.normalize('NFC')
60	  let septets = 0
61	  let gsm = true
62	  for (const ch of text) {
63	    if (gsm7Basic.has(ch)) septets += 1
64	    else if (gsm7Extension.has(ch)) septets += 2
65	    else gsm = false
66	  }
67	  if (gsm) return { encoding: 'gsm7', units: septets, parts: parts(septets, 160, 153) }
68	  return { encoding: 'ucs2', units: text.length, parts: parts(text.length, 70, 67) }
69	}
70	
71	export interface TemplateVariable {
72	  name: string
73	  fallback: string
74	}
75	
76	// The backend's placeholder pattern: in Go, \s is ASCII white space only, so
77	// the class is spelled out here (JS's \s would take U+FEFF and leave U+0085).
78	const placeholder = /\{\{[\t\n\f\r ]*([^{}]*?)[\t\n\f\r ]*\}\}/g
79	
80	/**
81	 * Worst-case length of a template (Y4): literal code points, and every
82	 * variable at the larger of its bound and its fallback; an unknown variable
83	 * counts as written. The backend measures the same way (content.WorstCase;
84	 * shared vectors).
85	 */
86	export function worstCase(template: string, bounds: Record<string, number>, variables: TemplateVariable[]): number {
87	  const text = template.normalize('NFC')
88	  let n = 0
89	  let last = 0
90	  for (const m of text.matchAll(placeholder)) {
91	    const start = m.index ?? 0
92	    n += countRunes(text.slice(last, start))
93	    const v = variables.find((x) => x.name === m[1])
94	    n += v ? Math.max(bounds[v.name] ?? 0, countRunes(v.fallback)) : countRunes(m[0])
95	    last = start + m[0].length
96	  }
97	  return n + countRunes(text.slice(last))
98	}
99	
100	/** worstCase of an SMS, plus the footer on its own line (Y25). */
101	export function worstCaseLength(template: string, bounds: Record<string, number>, footer: string, variables: TemplateVariable[]): number {
102	  const f = footer.normalize('NFC')
103	  return worstCase(template, bounds, variables) + (f === '' ? 0 : 1 + countRunes(f))
104	}
105	
106	const spaceRun = new RegExp(`${space}+`)
107	
108	/** A text as the server stores it: NFC, trimmed, the subject on one line. */
109	export function normalizeText(field: string, text: string): string {
110	  let t = text.normalize('NFC')
111	  if (field === 'email_subject') t = t.split(spaceRun).filter((x) => x !== '').join(' ')
112	  return trimSpace(t)
113	}
114	
115	/** {{ name }} written as {{name}}, the way the server stores a known variable. */
116	function canonical(text: string, variables: TemplateVariable[]): string {
117	  return text.replace(placeholder, (m) => {
118	    const name = trimSpace(m.slice(2, -2))
119	    return variables.some((v) => v.name === name) ? `{{${name}}}` : m
120	  })
121	}
122	
123	/**
124	 * Worst-case length of one text the way the server checks it
125	 * (content.FieldLength, shared vectors): normalized, variables canonical, the
126	 * SMS with its footer, the body at least as written.
127	 */
128	export function fieldLength(field: string, text: string, bounds: Record<string, number>, footer: string, variables: TemplateVariable[]): number {
129	  const t = canonical(normalizeText(field, text), variables)
130	  if (field === 'sms_text') return worstCaseLength(t, bounds, footer, variables)
131	  const worst = worstCase(t, bounds, variables)
132	  return field === 'email_body' ? Math.max(worst, countRunes(t)) : worst
133	}
134	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/AudienceCounts.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import type { ChannelName, Counts } from '../api/types'
3	import { channelLabels, excludedLabels } from '../i18n/tr'
4	
5	// How many people a channel reaches and why the others are excluded (R4a),
6	// as a funnel (D29): all users → matching the rule → reachable per channel.
7	const props = defineProps<{ counts: Counts; channels: ChannelName[] }>()
8	const reasons = ['no_consent', 'invalid_contact', 'duplicate_address'] as const
9	const fmt = new Intl.NumberFormat('tr-TR')
10	// A bar is at least visible; the number beside it is the fact.
11	const width = (n: number) => `${Math.max(n > 0 ? 1.5 : 0, (n / Math.max(1, props.counts.total_users)) * 100)}%`
12	</script>
13	
14	<template>
15	  <div class="counts">
16	    <div
17	      class="funnel"
18	      data-test="funnel"
19	    >
20	      <div class="row">
21	        <span>Bütün kullanıcılar</span>
22	        <span class="track"><span :style="{ width: width(counts.total_users) }" /></span>
23	        <span class="v num">{{ fmt.format(counts.total_users) }}</span>
24	      </div>
25	      <div class="row">
26	        <span>Kurala uyan</span>
27	        <span class="track"><span :style="{ width: width(counts.matched) }" /></span>
28	        <span class="v num">{{ fmt.format(counts.matched) }}</span>
29	      </div>
30	      <div
31	        v-for="ch in channels"
32	        :key="ch"
33	        class="row"
34	        :class="ch"
35	        :data-test="`reach-${ch}`"
36	      >
37	        <span>{{ channelLabels[ch] }}</span>
38	        <span class="track"><span :style="{ width: width(counts[ch].reachable) }" /></span>
39	        <span class="v num">{{ fmt.format(counts[ch].reachable) }}</span>
40	        <span class="sr">{{ channelLabels[ch] }}: {{ counts[ch].reachable }} kişiye gidecek</span>
41	        <span class="why num">
42	          <template
43	            v-for="(r, i) in reasons"
44	            :key="r"
45	          >{{ i ? ' · ' : 'Gitmeyenler: ' }}{{ excludedLabels[r] }}: {{ counts[ch].excluded[r] }}</template>
46	        </span>
47	      </div>
48	    </div>
49	  </div>
50	</template>
51	
52	<style scoped>
53	.counts {
54	  display: grid;
55	  gap: 0.7rem;
56	}
57	.funnel {
58	  display: grid;
59	  gap: 0.55rem;
60	}
61	.row {
62	  display: grid;
63	  grid-template-columns: 9.5rem minmax(0, 1fr) 4.5rem;
64	  gap: 0.75rem;
65	  align-items: center;
66	  font-size: 0.9rem;
67	  position: relative;
68	}
69	.track {
70	  height: 12px;
71	  background: var(--sunken);
72	  border-radius: 999px;
73	  overflow: hidden;
74	}
75	.track span {
76	  display: block;
77	  height: 100%;
78	  border-radius: 999px;
79	  background: var(--muted);
80	}
81	.sms .track span {
82	  background: var(--sms);
83	}
84	.email .track span {
85	  background: var(--email);
86	}
87	.v {
88	  text-align: right;
89	  font-weight: 600;
90	}
91	/* The sentence for screen readers and for the page's text. */
92	.sr {
93	  position: absolute;
94	  width: 1px;
95	  height: 1px;
96	  overflow: hidden;
97	  clip-path: inset(50%);
98	  white-space: nowrap;
99	}
100	.why {
101	  grid-column: 2 / -1;
102	  font-size: 0.78rem;
103	  color: var(--muted);
104	  margin-top: -0.3rem;
105	}
106	@media (max-width: 640px) {
107	  .row {
108	    grid-template-columns: 6.5rem minmax(0, 1fr) 3.5rem;
109	    gap: 0.5rem;
110	    font-size: 0.82rem;
111	  }
112	}
113	</style>
114	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/SegmentPanel.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import { computed, onBeforeUnmount, ref, watch } from 'vue'
3	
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
14	
15	// The audience step: the LLM turns the brief into a rule (R2), the rule is
16	// shown in Turkish from the validated rule itself (R5a), counted per channel
17	// (R4) and its values can be corrected (Y7). Everything the model or a
18	// recipient wrote is rendered as text (R30b).
19	const props = withDefaults(defineProps<{ busy?: boolean }>(), { busy: false })
20	const emit = defineEmits<{ applyChannels: [channels: ChannelName[]] }>()
21	
22	const store = useCampaignStore()
23	const meta = useMetaStore()
24	const error = ref<ApiError | null>(null)
25	const editing = ref(false)
26	const saving = ref(false)
27	const elapsed = ref(0)
28	let timer: ReturnType<typeof setInterval> | undefined
29	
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
42	
43	function stopTimer() {
44	  if (timer !== undefined) clearInterval(timer)
45	  timer = undefined
46	}
47	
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
72	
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
90	
91	// The error on screen came from saving corrected values (R39f): "Tekrar
92	// dene" then saves what the form holds now, never a copy from before the
93	// failure and never a new rule (which would throw the edits away); leaving
94	// the form drops the failed save.
95	const saveFailed = ref(false)
96	const form = ref<InstanceType<typeof SegmentValueForm> | null>(null)
97	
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
114	
115	function cancelEdit() {
116	  editing.value = false
117	  if (saveFailed.value) {
118	    error.value = null
119	    saveFailed.value = false
120	  }
121	}
122	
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
142	
143	<template>
144	  <section class="card">
145	    <h2>Kitle</h2>
146	
147	    <div class="actions">
148	      <button
149	        type="button"
150	        :class="{ primary: !segment }"
151	        :disabled="disabled"
152	        data-test="generate-segment"
153	        @click="generate"
154	      >
155	        {{ segment ? 'Kitleyi yeniden çıkar' : 'Kitleyi çıkar' }}
156	      </button>
157	      <span
158	        v-if="store.generating"
159	        class="muted"
160	        data-test="generating"
161	      >
162	        Kitle çıkarılıyor… {{ elapsed }} sn
163	      </span>
164	      <span
165	        v-else-if="elsewhere"
166	        class="muted"
167	        data-test="generating-elsewhere"
168	      >
169	        Bu kampanya için başka bir sekmede üretim sürüyor; bitince düğme açılır.
170	        <button
171	          type="button"
172	          data-test="refresh-generation"
173	          @click="store.refresh()"
174	        >
175	          Yenile
176	        </button>
177	      </span>
178	    </div>
179	
180	    <div
181	      v-if="error"
182	      data-test="segment-error"
183	    >
184	      <ErrorBanner
185	        :error="error"
186	        :retry="retryable.has(error.code)"
187	        @retry="retry"
188	        @expired="error = null"
189	      />
190	      <p
191	        v-if="reason"
192	        class="reason"
193	        data-test="uninterpretable-reason"
194	      >
195	        {{ reason }}
196	      </p>
197	    </div>
198	
199	    <template v-if="segment">
200	      <template v-if="!editing">
201	        <RuleList
202	          :rule="segment.rule"
203	          :cities="meta.meta?.cities ?? []"
204	        />
205	        <p
206	          class="muted"
207	          data-test="provenance"
208	        >
209	          <template v-if="segment.source === 'human'">
210	            Değerler elle düzeltildi.
211	          </template>
212	          <template v-else-if="segment.llm">
213	            {{ segment.llm.attempts > 1 ? `${segment.llm.attempts} denemede üretildi.` : 'İlk denemede üretildi.' }}
214	            <template v-if="segment.llm.fallback_used">
215	              Yanıtı yedek model verdi ({{ segment.llm.served_model }}).
216	            </template>
217	          </template>
218	        </p>
219	        <div>
220	          <button
221	            type="button"
222	            :disabled="disabled"
223	            data-test="edit-values"
224	            @click="editing = true"
225	          >
226	            Değerleri düzelt
227	          </button>
228	        </div>
229	      </template>
230	      <SegmentValueForm
231	        v-else
232	        ref="form"
233	        :key="segment.id"
234	        :rule="segment.rule"
235	        :cities="meta.meta?.cities ?? []"
236	        :disabled="disabled"
237	        @submit="saveValues"
238	        @cancel="cancelEdit"
239	      />
240	      <SegmentWarnings :warnings="segment.warnings" />
241	      <p
242	        v-if="suggestion"
243	        class="hint"
244	        data-test="channel-hint"
245	      >
246	        Brief {{ suggestion.map((c) => channelLabels[c]).join(' ve ') }} kanalını istiyor.
247	        <button
248	          type="button"
249	          :disabled="disabled"
250	          @click="emit('applyChannels', suggestion)"
251	        >
252	          Öneriyi uygula
253	        </button>
254	      </p>
255	      <AudienceCounts
256	        :counts="segment.counts"
257	        :channels="store.detail?.channels ?? []"
258	      />
259	    </template>
260	    <p
261	      v-else-if="!store.generating"
262	      data-test="no-segment"
263	    >
264	      Bu kampanyanın kitle kuralı henüz yok. "Kitleyi çıkar" brief'i bir kurala çevirir.
265	    </p>
266	  </section>
267	</template>
268	
269	<style scoped>
270	.actions {
271	  display: flex;
272	  flex-wrap: wrap;
273	  gap: 0.8rem;
274	  align-items: center;
275	}
276	.muted {
277	  color: var(--muted);
278	  margin: 0;
279	}
280	.reason {
281	  margin: 0.4rem 0 0;
282	  white-space: pre-wrap;
283	  overflow-wrap: anywhere;
284	}
285	.hint {
286	  margin: 0;
287	}
288	</style>
289	
```

### Araç çağrısı: Grep

```
{
 "pattern": "interface Counts|interface ChannelCounts|reachable|interface Readiness|readiness\\??:|segment\\??:|interface CampaignSummary|brief_excerpt",
 "path": "~/Desktop/case_study_claude/web/src/api/types.ts",
 "output_mode": "content",
 "-A": 4
}
```

#### Araç sonucu

```
31:export interface ChannelCounts {
32:  reachable: number
33-  excluded: Excluded
34-}
35-
36:export interface Counts {
37-  as_of: string
38-  total_users: number
39-  matched: number
40-  sms: ChannelCounts
--
70:/** The body of PUT /segment: values corrected by a person (Y7). */
71-export interface SegmentInput {
72-  conditions: Condition[]
73-  unmapped: string[]
74-  channel_hint: Rule['channel_hint']
--
121:export interface Readiness {
122-  ready: boolean
123-  blockers: { code: string; params?: Record<string, unknown>; errors?: FieldError[] }[]
124-  warnings: ReadyWarning[]
125-}
--
149:  segment: SegmentVersion | null
150-  content: ContentVersion | null
151-  content_env: ContentEnv | null
152:  readiness: Readiness | null
153-  approval: Approval | null
154-  /** The plan of a scheduled send (D28): set while scheduled, kept after the start and when it could not start. */
155-  schedule?: SendPlan | null
156-}
--
226:export interface CampaignSummary {
227-  id: string
228:  brief_excerpt: string
229-  status: CampaignStatus
230-  channels: ChannelName[]
231-  version: number
232-  created_at: string
```

### Araç çağrısı: Grep

```
{
 "pattern": "Readiness\\s*=|\\.Readiness =|Readiness \\*|readiness",
 "path": "~/Desktop/case_study_claude/backend/internal/campaign",
 "output_mode": "content",
 "glob": "!*_test.go"
}
```

#### Araç sonucu

```
backend/internal/campaign/approve.go:98:// readiness measures a draft against the audience of now (D8, D22): a
backend/internal/campaign/approve.go:102:func (s *Service) readiness(ctx context.Context, q Query, c Campaign, seg *SegmentVersion, cv *ContentVersion, env content.Env) (*Readiness, error) {
backend/internal/campaign/approve.go:192:		return Detail{}, fmt.Errorf("approve: no readiness for status %s", d.Status)
backend/internal/campaign/service.go:61:	Readiness  *Readiness      `json:"readiness"`
backend/internal/campaign/service.go:140:		r, err := s.readiness(ctx, q, c, d.Segment, d.Content, env)
backend/internal/campaign/service.go:144:		d.Readiness = r
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/service.go",
 "offset": 125,
 "limit": 25
}
```

#### Araç sonucu

```
125				return Detail{}, err
126			}
127			d.ContentEnv = newContentEnv(env)
128		}
129		if c.ContentVersionID != nil {
130			cv, err := getContentVersion(ctx, q, *c.ContentVersionID)
131			if err != nil {
132				return Detail{}, err
133			}
134			// Warnings follow the current brief and link (R12, R13g).
135			cv.Warnings = content.Warnings(c.Brief, c.CTAURL, c.Channels, cv.Content)
136			cv.Lengths.SMS, cv.Lengths.Subject, cv.Lengths.Body = content.Lengths(cv.Content, env)
137			d.Content = &cv
138		}
139		if c.Status == Draft {
140			r, err := s.readiness(ctx, q, c, d.Segment, d.Content, env)
141			if err != nil {
142				return Detail{}, err
143			}
144			d.Readiness = r
145		}
146		if c.ApprovedAt != nil {
147			d.Approval = &Approval{
148				ApprovedAt: *c.ApprovedAt, Channels: c.ApprovedChannels, Note: c.ApprovalNote,
149				AcceptedWarnings: c.AcceptedWarnings,
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/approve.go",
 "offset": 95,
 "limit": 80
}
```

#### Araç sonucu

```
95		"/" + content.FieldSMS: "sms", "/" + content.FieldSubject: "email", "/" + content.FieldBody: "email",
96	}
97	
98	// readiness measures a draft against the audience of now (D8, D22): a
99	// running generation, a missing audience or content, nobody reachable, or a
100	// text that no longer fits the longest values block approval; the warnings
101	// of the audience and of the content must be accepted.
102	func (s *Service) readiness(ctx context.Context, q Query, c Campaign, seg *SegmentVersion, cv *ContentVersion, env content.Env) (*Readiness, error) {
103		r := &Readiness{Blockers: []Blocker{}, Warnings: []ReadyWarning{}}
104		if c.GenInProgress {
105			r.Blockers = append(r.Blockers, Blocker{Code: apperr.GenerationInProgress})
106		}
107		if seg == nil {
108			r.Blockers = append(r.Blockers, Blocker{Code: apperr.SegmentRequired})
109		} else {
110			counts, err := segment.Count(ctx, q, seg.Rule)
111			if err != nil {
112				return nil, err
113			}
114			reach := 0
115			for _, ch := range c.Channels {
116				reach += counts.Channel(ch).Reachable
117			}
118			if reach == 0 {
119				r.Blockers = append(r.Blockers, Blocker{Code: apperr.AudienceEmpty})
120			}
121			for _, w := range segment.Warnings(seg.Rule, counts) {
122				r.Warnings = append(r.Warnings, ReadyWarning{ID: w.ID, Source: "segment", Code: w.Code, Params: w.Params})
123			}
124		}
125		if cv == nil {
126			r.Blockers = append(r.Blockers, Blocker{Code: apperr.ContentRequired})
127		} else {
128			if seg != nil {
129				_, issues := content.Check(cv.Content, env)
130				var fields []BlockerField
131				for _, is := range issues {
132					if slices.Contains(c.Channels, channelOfField[is.Path]) {
133						fields = append(fields, BlockerField{Path: is.Path, Code: is.Code, Params: is.Params})
134					}
135				}
136				if len(fields) > 0 {
137					r.Blockers = append(r.Blockers, Blocker{Code: apperr.ContentInvalid, Errors: fields})
138				}
139			}
140			for _, w := range cv.Warnings {
141				r.Warnings = append(r.Warnings, ReadyWarning{ID: w.ID, Source: "content", Code: w.Code, Params: w.Params})
142			}
143		}
144		r.Ready = len(r.Blockers) == 0
145		return r, nil
146	}
147	
148	var blockerMessages = map[string]string{
149		apperr.GenerationInProgress: "a generation is running for this campaign",
150		apperr.SegmentRequired:      "the campaign has no audience yet",
151		apperr.ContentRequired:      "the campaign has no content yet",
152		apperr.AudienceEmpty:        "nobody in the audience can be reached",
153		apperr.ContentInvalid:       "the content does not fit the audience of now",
154	}
155	
156	func (b Blocker) err() error {
157		e := apperr.New(b.Code, blockerMessages[b.Code])
158		if len(b.Errors) > 0 {
159			fields := make([]apperr.Field, len(b.Errors))
160			for i, f := range b.Errors {
161				fields[i] = apperr.Field{Path: f.Path, Code: f.Code, Params: f.Params}
162			}
163			e = e.WithFields(fields)
164		}
165		return e
166	}
167	
168	// Approve locks a draft for sending (R13, D8) at the version the person saw:
169	// the audience and content versions, the channel set, the SMS footer of now
170	// and the content digest; the accepted warnings and the reason go into the
171	// record. Approval does not change the version (architecture §4); a later
172	// edit drops it.
173	func (s *Service) Approve(ctx context.Context, tx pgx.Tx, id string, version int, in ApproveInput) (Detail, error) {
174		if !ids.Valid(id) {
```

### Araç çağrısı: Grep

```
{
 "pattern": "approved_at = NULL|approved_at=NULL|approved_channels = NULL",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/campaign/repo.go:163:		approved_channels = NULL, approved_sms_footer = NULL, approved_digest = NULL, accepted_warnings = NULL,
backend/internal/campaign/repo.go:164:		approved_by = NULL, approved_at = NULL, approval_note = NULL,
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/views/NewCampaignView.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import { computed, ref, watch } from 'vue'
3	import { useRouter } from 'vue-router'
4	
5	import { newIdempotencyKey, request, toApiError, type ApiError } from '../api/client'
6	import type { CampaignDetail, ChannelName } from '../api/types'
7	import BriefEditor from '../components/BriefEditor.vue'
8	import ChannelToggles from '../components/ChannelToggles.vue'
9	import ErrorBanner from '../components/ErrorBanner.vue'
10	import { errorMessage, fieldMessage } from '../i18n/errors'
11	import { countRunes, trimSpace } from '../text/count'
12	
13	const router = useRouter()
14	
15	// Briefs to start from (D29): the case's sample and two of the kinds the
16	// mock model knows; clicking one fills the field, nothing is sent.
17	const examples = [
18	  {
19	    label: 'Sepet hatırlatması · İstanbul · %30',
20	    text: "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.",
21	  },
22	  {
23	    label: 'Alışveriş yapanlara %10',
24	    text: 'Türkçe konuşan ve son 6 ayda alışveriş yapan kullanıcılara SMS ve e-posta ile %10 indirim duyurusu gönder.',
25	  },
26	  { label: 'Yeni sezon duyurusu', text: 'Herkese yeni sezon duyurusu gönder, kısa ve samimi olsun.' },
27	]
28	const brief = ref('')
29	const channels = ref<ChannelName[]>(['sms', 'email'])
30	const ctaURL = ref('')
31	const sending = ref(false)
32	const error = ref<ApiError | null>(null)
33	
34	// A refusal of the brief is shown under the field (R1b); other errors in
35	// the banner, with a retry for the transient ones (R39c).
36	const briefError = ref('')
37	const briefCodes = new Set(['BRIEF_EMPTY', 'BRIEF_TOO_SHORT', 'BRIEF_TOO_LONG'])
38	const retryable = new Set(['NETWORK', 'UNAVAILABLE', 'INTERNAL'])
39	
40	// One key per user action: a retry after a network error reuses it, so the
41	// campaign is created at most once (R39b, S1). Editing the form starts a new
42	// action.
43	let key = ''
44	watch([brief, channels, ctaURL], () => {
45	  key = ''
46	  briefError.value = ''
47	})
48	
49	const valid = computed(() => {
50	  const n = countRunes(trimSpace(brief.value))
51	  return n >= 10 && n <= 2000 && channels.value.length > 0
52	})
53	
54	async function submit() {
55	  if (!valid.value || sending.value) return
56	  key ||= newIdempotencyKey()
57	  sending.value = true
58	  try {
59	    const body: Record<string, unknown> = { brief: brief.value, channels: channels.value }
60	    if (trimSpace(ctaURL.value)) body.cta_url = trimSpace(ctaURL.value)
61	    const r = await request<CampaignDetail>('/api/campaigns', { method: 'POST', body, idempotencyKey: key })
62	    await router.push(`/kampanyalar/${r.data.id}`)
63	  } catch (e) {
64	    const err = toApiError(e)
65	    const field = err.errors.find((f) => f.path === '/brief')
66	    if (briefCodes.has(err.code)) {
67	      briefError.value = errorMessage(err.code, err.params)
68	      error.value = null
69	    } else if (field) {
70	      briefError.value = fieldMessage(field.code, field.params)
71	      error.value = null
72	    } else {
73	      error.value = err
74	    }
75	  } finally {
76	    sending.value = false
77	  }
78	}
79	</script>
80	
81	<template>
82	  <main class="page narrow">
83	    <RouterLink
84	      to="/"
85	      class="crumb"
86	    >
87	      ← Kampanyalar
88	    </RouterLink>
89	    <h1>Yeni kampanya</h1>
90	    <form
91	      class="form"
92	      @submit.prevent="submit"
93	    >
94	      <BriefEditor
95	        v-model="brief"
96	        :disabled="sending"
97	        :server-error="briefError"
98	      />
99	      <div
100	        class="examples"
101	        aria-label="Örnek brief'ler"
102	      >
103	        <span class="muted">Örnekle başlayın:</span>
104	        <button
105	          v-for="e in examples"
106	          :key="e.label"
107	          type="button"
108	          class="example"
109	          :disabled="sending"
110	          data-test="example-brief"
111	          @click="brief = e.text"
112	        >
113	          {{ e.label }}
114	        </button>
115	      </div>
116	      <ChannelToggles
117	        v-model="channels"
118	        :disabled="sending"
119	      />
120	      <label class="cta">
121	        <span>Kampanya bağlantısı <span class="muted">isteğe bağlı, yalnızca e-postada</span></span>
122	        <input
123	          v-model="ctaURL"
124	          type="url"
125	          placeholder="https://"
126	          :disabled="sending"
127	        >
128	      </label>
129	      <ErrorBanner
130	        :error="error"
131	        :retry="error !== null && retryable.has(error.code)"
132	        @retry="submit"
133	      />
134	      <div>
135	        <button
136	          type="submit"
137	          class="primary"
138	          :disabled="!valid || sending"
139	          data-test="create"
140	        >
141	          {{ sending ? 'Oluşturuluyor…' : 'Kampanyayı oluştur' }}
142	        </button>
143	      </div>
144	      <ol class="next">
145	        <li><b>Kitle</b>Model brief'ten bir kural çıkarır; kaç kişiye gideceğini görürsünüz.</li>
146	        <li><b>İçerik</b>SMS ve e-posta metni; sınırlar ve önizlemeyle düzenlenir.</li>
147	        <li><b>Onay ve gönderim</b>Hemen ya da ileri bir saatte; canlı izlenir.</li>
148	      </ol>
149	    </form>
150	  </main>
151	</template>
152	
153	<style scoped>
154	h1 {
155	  margin: 0;
156	  font-size: 1.6rem;
157	}
158	.form {
159	  display: grid;
160	  gap: 1.1rem;
161	}
162	.examples {
163	  display: flex;
164	  flex-wrap: wrap;
165	  gap: 0.45rem;
166	  align-items: center;
167	}
168	.example {
169	  font-weight: 500;
170	  font-size: 0.82rem;
171	  border-radius: 999px;
172	  padding: 0.3rem 0.8rem;
173	  white-space: normal;
174	  text-align: left;
175	}
176	.cta {
177	  display: grid;
178	  gap: 0.35rem;
179	  font-weight: 600;
180	}
181	.muted {
182	  color: var(--muted);
183	  font-weight: 400;
184	  font-size: 0.85rem;
185	}
186	.next {
187	  list-style: none;
188	  margin: 0.5rem 0 0;
189	  padding: 0;
190	  display: grid;
191	  grid-template-columns: repeat(3, minmax(0, 1fr));
192	  gap: 0.6rem;
193	  counter-reset: step;
194	}
195	.next li {
196	  counter-increment: step;
197	  background: var(--sunken);
198	  border-radius: 8px;
199	  padding: 0.6rem 0.75rem;
200	  font-size: 0.82rem;
201	  color: var(--muted);
202	}
203	.next b {
204	  display: block;
205	  color: var(--fg);
206	  font-size: 0.9rem;
207	}
208	.next b::before {
209	  content: counter(step) ' · ';
210	}
211	@media (max-width: 640px) {
212	  .next {
213	    grid-template-columns: minmax(0, 1fr);
214	  }
215	}
216	</style>
217	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/BriefEditor.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import { computed } from 'vue'
3	
4	import { errorMessage } from '../i18n/errors'
5	import { countRunes, trimSpace } from '../text/count'
6	import CharCounter from './CharCounter.vue'
7	
8	// The brief with its counter and, under the field, what is wrong with it
9	// (R1b): the length the server measures (trimmed, NFC code points), or the
10	// server's own refusal (serverError).
11	const props = withDefaults(defineProps<{ min?: number; max?: number; disabled?: boolean; serverError?: string }>(), {
12	  min: 10,
13	  max: 2000,
14	  disabled: false,
15	  serverError: '',
16	})
17	const brief = defineModel<string>({ required: true })
18	
19	const trimmed = computed(() => trimSpace(brief.value))
20	const problem = computed(() => {
21	  if (props.serverError) return props.serverError
22	  const n = countRunes(trimmed.value)
23	  if (brief.value === '') return ''
24	  if (n === 0) return errorMessage('BRIEF_EMPTY')
25	  if (n < props.min) return errorMessage('BRIEF_TOO_SHORT', { min: props.min, length: n })
26	  if (n > props.max) return errorMessage('BRIEF_TOO_LONG', { max: props.max, length: n })
27	  return ''
28	})
29	</script>
30	
31	<template>
32	  <div class="brief-editor">
33	    <label for="brief">Brief</label>
34	    <textarea
35	      id="brief"
36	      v-model="brief"
37	      rows="5"
38	      :disabled="disabled"
39	      :aria-invalid="problem ? 'true' : 'false'"
40	      aria-describedby="brief-error"
41	      placeholder="Örnek: Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."
42	    />
43	    <div class="meta">
44	      <span class="hint">En az {{ min }}, en fazla {{ max }} karakter.</span>
45	      <CharCounter
46	        :text="trimmed"
47	        :min="min"
48	        :max="max"
49	      />
50	    </div>
51	    <p
52	      v-if="problem"
53	      id="brief-error"
54	      class="problem"
55	      role="alert"
56	      data-test="brief-error"
57	    >
58	      {{ problem }}
59	    </p>
60	  </div>
61	</template>
62	
63	<style scoped>
64	.brief-editor {
65	  display: grid;
66	  gap: 0.35rem;
67	}
68	label {
69	  font-weight: 600;
70	}
71	textarea {
72	  width: 100%;
73	  resize: vertical;
74	}
75	.meta {
76	  display: flex;
77	  justify-content: space-between;
78	  gap: 0.5rem;
79	}
80	.hint {
81	  font-size: 0.8rem;
82	  color: var(--muted);
83	}
84	.problem {
85	  margin: 0;
86	  color: var(--bad);
87	  font-size: 0.85rem;
88	}
89	</style>
90	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/ChannelToggles.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import type { ChannelName } from '../api/types'
3	import { channelLabels } from '../i18n/tr'
4	
5	withDefaults(defineProps<{ disabled?: boolean }>(), { disabled: false })
6	const channels = defineModel<ChannelName[]>({ required: true })
7	const all: ChannelName[] = ['sms', 'email']
8	
9	function toggle(name: ChannelName, on: boolean) {
10	  const next = on ? [...channels.value, name] : channels.value.filter((c) => c !== name)
11	  channels.value = all.filter((c) => next.includes(c))
12	}
13	</script>
14	
15	<template>
16	  <fieldset class="channels">
17	    <legend>Kanallar</legend>
18	    <label
19	      v-for="name in all"
20	      :key="name"
21	      class="chip"
22	      :class="{ on: channels.includes(name), off: disabled }"
23	    >
24	      <input
25	        type="checkbox"
26	        :checked="channels.includes(name)"
27	        :disabled="disabled || (channels.length === 1 && channels.includes(name))"
28	        :data-test="`channel-${name}`"
29	        @change="toggle(name, ($event.target as HTMLInputElement).checked)"
30	      >
31	      {{ channelLabels[name] }}
32	    </label>
33	  </fieldset>
34	</template>
35	
36	<style scoped>
37	.channels {
38	  border: none;
39	  padding: 0;
40	  margin: 0;
41	  display: flex;
42	  flex-wrap: wrap;
43	  gap: 0.5rem;
44	  align-items: center;
45	}
46	legend {
47	  font-weight: 600;
48	  margin-bottom: 0.4rem;
49	  padding: 0;
50	}
51	.chip {
52	  display: inline-flex;
53	  align-items: center;
54	  gap: 0.45rem;
55	  padding: 0.4rem 0.8rem;
56	  border: 1px solid var(--line-strong);
57	  border-radius: 8px;
58	  background: var(--surface);
59	  cursor: pointer;
60	  font-size: 0.9rem;
61	}
62	.chip.on {
63	  border-color: var(--accent);
64	  background: var(--accent-soft);
65	}
66	.chip.off {
67	  cursor: default;
68	  opacity: 0.7;
69	}
70	</style>
71	
```

### Araç çağrısı: Grep

```
{
 "pattern": "channel-(sms|email|\\$)",
 "path": "~/Desktop/case_study_claude/web",
 "output_mode": "content",
 "glob": "!**/node_modules/**"
}
```

#### Araç sonucu

```
web/src/__tests__/send-flow.spec.ts:324:    const card = w.find('[data-test="channel-sms"]')
web/src/__tests__/ui-gaps.spec.ts:207:    await w.find('[data-test="channel-email"]').setValue(false)
web/src/__tests__/ui-gaps.spec.ts:214:    await w.find('[data-test="channel-email"]').setValue(true)
web/src/__tests__/ui-gaps.spec.ts:216:    expect((w.find('[data-test="channel-email"]').element as HTMLInputElement).checked).toBe(false)
web/src/components/ChannelToggles.vue:28:        :data-test="`channel-${name}`"
web/src/components/SendDashboard.vue:214:        :data-test="`channel-${k.ch}`"
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/__tests__/send-flow.spec.ts",
 "offset": 270,
 "limit": 120
}
```

#### Araç sonucu

```
270	    const w = await render()
271	    const edits = w.findAll('button').filter((x) => /düzenle|çıkar|üret|kaydet|düzelt|uygula/i.test(x.text()))
272	    expect(edits.map((b) => b.text())).toEqual(
273	      expect.arrayContaining(["Brief'i düzenle", 'Kitleyi yeniden çıkar', 'İçeriği yeniden üret', 'Değişiklikleri kaydet']),
274	    )
275	    for (const b of edits) {
276	      expect(b.attributes('disabled'), b.text()).toBeDefined()
277	    }
278	    const boxes = w.findAll('input[type="checkbox"]')
279	    expect(boxes.length).toBe(2)
280	    for (const c of boxes) {
281	      expect(c.attributes('disabled')).toBeDefined()
282	    }
283	    for (const t of w.findAll('textarea')) {
284	      expect(t.attributes('disabled')).toBeDefined()
285	    }
286	  })
287	})
288	
289	describe('dashboard', () => {
290	  // R20a, R20c, R20e: counters, the two rates against the limit, the
291	  // reasons and the end, all from one snapshot.
292	  it('shows one snapshot: counters, rates and reasons', async () => {
293	    FakeSource.all = []
294	    stub([sending])
295	    vi.stubGlobal('EventSource', FakeSource)
296	    const w = await render()
297	    const source = FakeSource.all.at(-1)
298	    expect(source?.url).toBe(`/api/campaigns/${id}/events`)
299	    source?.emit(snapshot())
300	    await flushPromises()
301	    const sms = w.find('[data-test="row-sms"]').text()
302	    expect(sms).toContain('1607')
303	    expect(sms).toContain('90')
304	    expect(sms).toContain('82.4')
305	    expect(w.find('[data-test="dashboard"]').text()).toContain('90')
306	    expect(w.find('[data-test="failure-reasons"]').text()).toContain('Denemeler tükendi')
307	    expect(w.find('[data-test="connection"]').text()).toContain('Canlı')
308	    source?.emit(snapshot({ seq: 2, status: 'completed_with_failures', progress: 1 }))
309	    await flushPromises()
310	    expect(w.find('[data-test="finished"]').text()).toContain('Hatalarla tamamlandı')
311	  })
312	
313	  // D29: each channel gets a card with its counters and a per-second rate
314	  // chart against the limit, built up from the snapshots as they come.
315	  it('shows a card per channel with its rate over time', async () => {
316	    FakeSource.all = []
317	    stub([sending])
318	    vi.stubGlobal('EventSource', FakeSource)
319	    const w = await render()
320	    const source = FakeSource.all.at(-1)
321	    source?.emit(snapshot())
322	    source?.emit(snapshot({ seq: 2 }))
323	    await flushPromises()
324	    const card = w.find('[data-test="channel-sms"]')
325	    expect(card.text()).toContain('810')
326	    expect(card.text()).toContain('SMS')
327	    expect(card.find('[data-test="rate-line"]').attributes('d')).toMatch(/^M/)
328	    expect(card.find('[data-test="rate-limit"]').exists()).toBe(true)
329	    expect(w.find('[data-test="sent-total"]').text()).toContain('1.700')
330	  })
331	
332	  // D29: once the send has started, the dashboard comes first and the
333	  // setup (brief, audience, content) folds into a summary.
334	  it('puts the dashboard first and folds the setup', async () => {
335	    FakeSource.all = []
336	    stub([sending])
337	    vi.stubGlobal('EventSource', FakeSource)
338	    const w = await render()
339	    const html = w.html()
340	    expect(html.indexOf('data-test="dashboard"')).toBeLessThan(html.indexOf('data-test="setup"'))
341	    expect(w.find('[data-test="setup"]').attributes('open')).toBeUndefined()
342	  })
343	
344	  // R14a, D24: right after the send the worker is still creating the
345	  // messages; the dashboard says so instead of showing empty counters.
346	  it('says when the messages are being queued', async () => {
347	    FakeSource.all = []
348	    stub([sending])
349	    vi.stubGlobal('EventSource', FakeSource)
350	    const w = await render()
351	    const source = FakeSource.all.at(-1)
352	    const empty = { total: 0, pending: 0, in_flight: 0, retry: 0, sent: 0, failed: 0, skipped: 0 }
353	    source?.emit(snapshot({ expanding: true, totals: empty, channels: {}, failure_reasons: {}, skip_reasons: {}, progress: 0 }))
354	    await flushPromises()
355	    expect(w.find('[data-test="expanding"]').text()).toContain('kuyruğa alınıyor')
356	    expect(w.find('[data-test="row-sms"]').exists()).toBe(false)
357	    expect(w.find('[data-test="progress"]').exists()).toBe(false)
358	    source?.emit(snapshot({ seq: 2, expanding: false }))
359	    await flushPromises()
360	    expect(w.find('[data-test="expanding"]').exists()).toBe(false)
361	    expect(w.find('[data-test="row-sms"]').text()).toContain('1607')
362	  })
363	
364	  // R20c: every row adds up to its total, and every number lands in its
365	  // own column (the fixture's numbers differ per column).
366	  it('computes rows that add up', () => {
367	    const rows = dashboardRows(snapshot() as Snapshot)
368	    for (const r of rows) {
369	      expect(r.pending + r.inFlight + r.retry + r.sent + r.failed + r.skipped).toBe(r.total)
370	    }
371	    expect(rows.map((r) => r.name)).toEqual(['sms', 'email', 'total'])
372	    const counts = (r: (typeof rows)[number]) => [r.total, r.pending, r.inFlight, r.retry, r.sent, r.failed, r.skipped]
373	    expect(counts(rows[0])).toEqual([1607, 700, 60, 20, 810, 2, 15])
374	    expect(counts(rows[1])).toEqual([1788, 800, 60, 20, 890, 3, 15])
375	    expect(counts(rows[2])).toEqual([3395, 1500, 120, 40, 1700, 5, 30])
376	    expect(rows[0].requestsPerSecond).toBeCloseTo(90)
377	    expect(rows[0].sentPerSecond).toBeCloseTo(82.4)
378	    expect(rows[2].requestsPerSecond).toBeCloseTo(179.8)
379	    expect(rows[2].sentPerSecond).toBeCloseTo(164)
380	  })
381	})
382	
383	describe('live connection', () => {
384	  // R20d, D7: after an error the connection comes back with a backoff of at
385	  // most 2 s, and the new stream's first snapshot is taken even though its
386	  // sequence starts over.
387	  it('reconnects and takes the new first snapshot', async () => {
388	    vi.useFakeTimers()
389	    const made: FakeSource[] = []
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/__tests__/redesign.spec.ts"
}
```

#### Araç sonucu

```
1	import { flushPromises, mount } from '@vue/test-utils'
2	import { createPinia } from 'pinia'
3	import { afterEach, describe, expect, it, vi } from 'vitest'
4	import { createMemoryHistory } from 'vue-router'
5	
6	import { createAppRouter } from '../router'
7	import { campaignTitle } from '../text/title'
8	import CampaignListView from '../views/CampaignListView.vue'
9	import CampaignView from '../views/CampaignView.vue'
10	import NewCampaignView from '../views/NewCampaignView.vue'
11	import vectors from '../shared/text-vectors.json'
12	import { meta } from './helpers'
13	
14	// The redesign (D29): a title from the brief, the step rail, the summary of
15	// what goes out, the audience funnel, the live draft preview, the status
16	// filter of the list and the example briefs.
17	
18	afterEach(() => vi.unstubAllGlobals())
19	
20	type Reply = { status: number; body: unknown }
21	function stub(routes: Record<string, Reply[]>): string[] {
22	  const urls: string[] = []
23	  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
24	    const method = init.method ?? 'GET'
25	    urls.push(`${method} ${url}`)
26	    const q = routes[`${method} ${url}`] ?? routes[`${method} ${url.split('?')[0]}`]
27	    const r = (q && (q.length > 1 ? q.shift() : q[0])) ?? { status: 404, body: { error: { code: 'NOT_FOUND', message: 'x' } } }
28	    return new Response(JSON.stringify(r.body), { status: r.status, headers: { ETag: '"2"' } })
29	  })
30	  return urls
31	}
32	const ok = (body: unknown) => ({ status: 200, body })
33	
34	const id = '11111111-2222-4333-8444-555555555555'
35	const brief = "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."
36	const counts = {
37	  as_of: '2026-12-02T06:00:00Z', total_users: 5000, matched: 291,
38	  sms: { reachable: 192, excluded: { no_consent: 90, invalid_contact: 8, duplicate_address: 1 } },
39	  email: { reachable: 215, excluded: { no_consent: 68, invalid_contact: 7, duplicate_address: 1 } },
40	}
41	const segment = {
42	  id: 's1', seq: 1, source: 'llm', counts, warnings: [], created_at: '2026-12-02T06:00:00Z',
43	  rule: { schema_version: 'segment.v1', status: 'ok', reason: '', unmapped: [], channel_hint: 'none', conditions: [{ field: 'city', op: 'in', values: ['istanbul'] }] },
44	}
45	const content = {
46	  id: 'c1', seq: 1, source: 'llm', warnings: [], lengths: { sms: 90, subject: 40, body: 60 }, digest: 'x'.repeat(64), created_at: '2026-12-02T06:00:00Z',
47	  content: { sms_text: '{{first_name}}, sepetin seni bekliyor!', email_subject: 'Sepetinde %30 indirim', email_body: 'Merhaba {{first_name}},' },
48	}
49	const env = {
50	  sms_footer: '', variables: vectors.content_variables,
51	  bounds: { sms: { first_name: 40, last_name: 9, city: 8 }, email: { first_name: 40, last_name: 9, city: 8 } },
52	}
53	const base = {
54	  id, brief, channels: ['sms', 'email'], cta_url: null, status: 'draft', version: 2,
55	  created_at: '2026-12-02T06:00:00Z', updated_at: '2026-12-02T06:00:00Z', send_started_at: null, completed_at: null,
56	  generation: { in_progress: false }, segment, content: null, content_env: env, approval: null, schedule: null,
57	  readiness: { ready: false, blockers: [{ code: 'CONTENT_REQUIRED' }], warnings: [] },
58	}
59	
60	async function page(detail: unknown) {
61	  stub({ 'GET /api/meta': [ok(meta)], [`GET /api/campaigns/${id}`]: [ok(detail)], [`GET /api/campaigns/${id}/llm-calls`]: [ok({ items: [] })] })
62	  const router = createAppRouter(createMemoryHistory())
63	  await router.push(`/kampanyalar/${id}`)
64	  const w = mount(CampaignView, { props: { id }, global: { plugins: [router, createPinia()] } })
65	  await flushPromises()
66	  return w
67	}
68	
69	describe('campaign title', () => {
70	  it('is the first sentence of the brief, cut at a word within 80 code points', () => {
71	    const t = campaignTitle(brief)
72	    expect([...t].length).toBeLessThanOrEqual(80)
73	    expect(t.startsWith('Son 30 günde sepetine')).toBe(true)
74	    expect(t.endsWith('…')).toBe(true)
75	    expect(t).not.toContain('Samimi')
76	    expect(campaignTitle('Herkese yeni sezon duyurusu gönder, kısa ve samimi olsun.')).toBe('Herkese yeni sezon duyurusu gönder, kısa ve samimi olsun')
77	  })
78	
79	  it('heads the campaign page', async () => {
80	    const w = await page(base)
81	    expect(w.find('[data-test="campaign-title"]').text()).toBe(campaignTitle(brief))
82	  })
83	})
84	
85	describe('step rail', () => {
86	  it('marks what is done, the step to work on, and what is locked', async () => {
87	    const w = await page(base)
88	    const step = (n: string) => w.find(`[data-test="step-${n}"]`)
89	    expect(step('brief').classes()).toContain('done')
90	    expect(step('audience').classes()).toContain('done')
91	    expect(step('content').attributes('aria-current')).toBe('step')
92	    expect(step('approval').classes()).not.toContain('done')
93	    expect(step('send').classes()).toContain('locked')
94	    expect(step('audience').text()).toContain('192')
95	  })
96	
97	  it('moves on to the send once it has started', async () => {
98	    vi.stubGlobal('EventSource', class { addEventListener() {} close() {} onerror = null })
99	    const w = await page({ ...base, status: 'sending', content, readiness: null, send_started_at: '2026-12-02T07:00:00Z', approval: { approved_at: '2026-12-02T06:50:00Z', approved_by: 'demo-operator', channels: ['sms', 'email'], sms_footer: '', accepted_warnings: [], note: null } })
100	    expect(w.find('[data-test="step-send"]').attributes('aria-current')).toBe('step')
101	    expect(w.find('[data-test="step-approval"]').classes()).toContain('done')
102	  })
103	})
104	
105	describe('summary', () => {
106	  it('shows what goes out and what still blocks approval', async () => {
107	    const w = await page(base)
108	    const s = w.find('[data-test="summary"]').text()
109	    expect(s).toContain('192')
110	    expect(s).toContain('215')
111	    expect(s).toContain('407')
112	    expect(w.find('[data-test="summary-blockers"]').text()).toContain('içerik')
113	  })
114	})
115	
116	describe('audience funnel', () => {
117	  it('shows all users, the matched and the reach per channel, in Turkish number format', async () => {
118	    const w = await page(base)
119	    const f = w.find('[data-test="funnel"]').text()
120	    expect(f).toContain('5.000')
121	    expect(f).toContain('291')
122	    expect(w.find('[data-test="reach-sms"]').text()).toContain('192 kişiye gidecek')
123	    expect(w.find('[data-test="reach-email"]').text()).toContain('215 kişiye gidecek')
124	  })
125	})
126	
127	describe('live draft preview', () => {
128	  it('shows the draft as an SMS and an e-mail, variables as named chips, while typing', async () => {
129	    const w = await page({ ...base, content, readiness: { ready: true, blockers: [], warnings: [] } })
130	    const sms = w.find('[data-test="live-sms"]')
131	    expect(sms.text()).toContain('sepetin seni bekliyor!')
132	    expect(sms.find('[data-test="var-first_name"]').text()).toBe('Ad')
133	    await w.find('[data-test="edit-sms_text"]').setValue('Merhaba {{city}}!')
134	    expect(w.find('[data-test="live-sms"]').text()).toContain('Merhaba')
135	    expect(w.find('[data-test="live-sms"] [data-test="var-city"]').text()).toBe('Şehir')
136	    expect(w.find('[data-test="live-subject"]').text()).toBe('Sepetinde %30 indirim')
137	  })
138	})
139	
140	describe('campaign list', () => {
141	  it('filters by status on the server', async () => {
142	    const item = { id, brief_excerpt: 'Sepet', status: 'draft', channels: ['sms'], version: 2, created_at: '2026-12-02T06:00:00Z', updated_at: '2026-12-02T06:00:00Z' }
143	    const urls = stub({ 'GET /api/meta': [ok(meta)], 'GET /api/campaigns': [ok({ items: [item], next_cursor: '' })] })
144	    const router = createAppRouter(createMemoryHistory())
145	    await router.push('/')
146	    const w = mount(CampaignListView, { global: { plugins: [router, createPinia()] } })
147	    await flushPromises()
148	    await w.find('[data-test="filter-draft"]').trigger('click')
149	    await flushPromises()
150	    expect(urls).toContain('GET /api/campaigns?status=draft')
151	    expect(w.find('[data-test="filter-draft"]').attributes('aria-pressed')).toBe('true')
152	  })
153	})
154	
155	describe('new campaign', () => {
156	  it('fills the brief from an example', async () => {
157	    stub({ 'GET /api/meta': [ok(meta)] })
158	    const router = createAppRouter(createMemoryHistory())
159	    await router.push('/kampanyalar/yeni')
160	    const w = mount(NewCampaignView, { global: { plugins: [router, createPinia()] } })
161	    await flushPromises()
162	    await w.findAll('[data-test="example-brief"]')[0]?.trigger('click')
163	    expect((w.find('#brief').element as HTMLTextAreaElement).value).toContain('sepetine ürün')
164	    expect(w.find('[data-test="create"]').attributes('disabled')).toBeUndefined()
165	  })
166	})
167	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/__tests__/campaign-list.spec.ts"
}
```

#### Araç sonucu

```
1	import { flushPromises, mount } from '@vue/test-utils'
2	import { createPinia } from 'pinia'
3	import { afterEach, describe, expect, it, vi } from 'vitest'
4	import { createMemoryHistory } from 'vue-router'
5	
6	import { createAppRouter } from '../router'
7	import CampaignListView from '../views/CampaignListView.vue'
8	import { stubFetch } from './helpers'
9	
10	afterEach(() => vi.unstubAllGlobals())
11	
12	async function render() {
13	  const router = createAppRouter(createMemoryHistory())
14	  await router.push('/')
15	  const w = mount(CampaignListView, { global: { plugins: [router, createPinia()] } })
16	  await flushPromises()
17	  return w
18	}
19	
20	const campaign = (brief: string) => ({
21	  id: '11111111-2222-4333-8444-555555555555',
22	  brief_excerpt: brief,
23	  status: 'draft',
24	  channels: ['sms', 'email'],
25	  version: 1,
26	  created_at: '2026-11-30T09:00:00Z',
27	  updated_at: '2026-11-30T09:00:00Z',
28	})
29	
30	describe('CampaignListView', () => {
31	  it('shows the empty state', async () => {
32	    stubFetch({ '/api/campaigns': { items: [], next_cursor: '' } })
33	    const w = await render()
34	    expect(w.find('[data-test="empty"]').exists()).toBe(true)
35	  })
36	
37	  // R30b: text from users or the model is rendered as text, never as HTML.
38	  it('renders a brief with markup as plain text', async () => {
39	    const evil = '<img src=x onerror="alert(1)"> %30 indirim'
40	    stubFetch({ '/api/campaigns': { items: [campaign(evil)], next_cursor: '' } })
41	    const w = await render()
42	    expect(w.find('img').exists()).toBe(false)
43	    expect(w.find('[data-test="campaign"] .name').text()).toBe(evil)
44	    expect(w.text()).toContain('Taslak')
45	  })
46	
47	  it('shows a Turkish error with a retry button when the API fails', async () => {
48	    stubFetch({})
49	    const w = await render()
50	    expect(w.find('[data-test="error"]').text()).toContain('Aranan kayıt bulunamadı.')
51	    expect(w.find('[data-test="error"] button').text()).toBe('Tekrar dene')
52	  })
53	})
54	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/SchedulePanel.vue"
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
161	          data-test="schedule-problem"
162	        >
163	          {{ problem }}
164	        </p>
165	        <div class="actions">
166	          <button
167	            class="primary"
168	            type="button"
169	            :disabled="saving || props.busy || generating || when === '' || problem !== ''"
170	            data-test="confirm-schedule"
171	            @click="confirm"
172	          >
173	            Planla
174	          </button>
175	          <button
176	            type="button"
177	            :disabled="saving"
178	            @click="open = false"
179	          >
180	            Vazgeç
181	          </button>
182	        </div>
183	      </div>
184	    </template>
185	    <ErrorBanner :error="error" />
186	  </div>
187	</template>
188	
189	<style scoped>
190	.schedule {
191	  display: grid;
192	  gap: 0.5rem;
193	}
194	.form {
195	  display: grid;
196	  gap: 0.5rem;
197	  border: 1px solid var(--line);
198	  border-radius: 6px;
199	  padding: 0.6rem 0.8rem;
200	}
201	.form label {
202	  display: grid;
203	  gap: 0.3rem;
204	}
205	.actions {
206	  display: flex;
207	  flex-wrap: wrap;
208	  gap: 0.6rem;
209	}
210	.muted {
211	  color: var(--muted);
212	  margin: 0;
213	  font-size: 0.85rem;
214	}
215	.problem,
216	.failure {
217	  margin: 0;
218	  color: var(--bad);
219	}
220	p {
221	  margin: 0;
222	}
223	</style>
224	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/SendDialog.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import { computed, ref } from 'vue'
3	
4	import { toApiError, type ApiError } from '../api/client'
5	import type { ChannelName } from '../api/types'
6	import { channelLabels } from '../i18n/tr'
7	import { useCampaignStore } from '../stores/campaign'
8	import ErrorBanner from './ErrorBanner.vue'
9	
10	// Approve and send are separate (Y17): "Gönder" asks once more, with the
11	// number of people per approved channel; the send cannot be undone.
12	const props = withDefaults(defineProps<{ busy?: boolean }>(), { busy: false })
13	const store = useCampaignStore()
14	const open = ref(false)
15	const sending = ref(false)
16	const error = ref<ApiError | null>(null)
17	
18	const rows = computed(() => {
19	  const d = store.detail
20	  const counts = d?.segment?.counts
21	  const channels: ChannelName[] = d?.approval?.channels ?? d?.channels ?? []
22	  return channels.map((ch) => ({ ch, n: counts ? counts[ch].reachable : 0 }))
23	})
24	
25	async function send() {
26	  sending.value = true
27	  try {
28	    await store.send()
29	    error.value = null
30	    open.value = false
31	  } catch (e) {
32	    error.value = toApiError(e)
33	  } finally {
34	    sending.value = false
35	  }
36	}
37	</script>
38	
39	<template>
40	  <div class="send">
41	    <button
42	      type="button"
43	      class="primary"
44	      :disabled="props.busy || sending || open"
45	      data-test="open-send"
46	      @click="open = true"
47	    >
48	      Gönder
49	    </button>
50	    <div
51	      v-if="open"
52	      class="dialog"
53	      data-test="send-dialog"
54	    >
55	      <p>Gönderilecek mesajlar (kitle sayımına göre):</p>
56	      <ul>
57	        <li
58	          v-for="r in rows"
59	          :key="r.ch"
60	        >
61	          {{ channelLabels[r.ch] }}: {{ r.n }} kişi
62	        </li>
63	      </ul>
64	      <p class="muted">
65	        Gönderim başlayınca kampanya düzenlenemez. İzni o ana kadar kalkan kişiler atlanır.
66	      </p>
67	      <ErrorBanner
68	        :error="error"
69	        retry
70	        @retry="send"
71	      />
72	      <div class="actions">
73	        <button
74	          type="button"
75	          class="primary"
76	          :disabled="sending"
77	          data-test="confirm-send"
78	          @click="send"
79	        >
80	          Gönderimi başlat
81	        </button>
82	        <button
83	          type="button"
84	          :disabled="sending"
85	          @click="open = false"
86	        >
87	          Vazgeç
88	        </button>
89	      </div>
90	    </div>
91	  </div>
92	</template>
93	
94	<style scoped>
95	.send {
96	  display: grid;
97	  gap: 0.6rem;
98	  justify-items: start;
99	}
100	.dialog {
101	  justify-self: stretch;
102	}
103	.dialog {
104	  border: 1px solid var(--info-line);
105	  background: var(--info-soft);
106	  border-radius: 6px;
107	  padding: 0.7rem 0.9rem;
108	  display: grid;
109	  gap: 0.4rem;
110	}
111	.dialog p,
112	.dialog ul {
113	  margin: 0;
114	}
115	.actions {
116	  display: flex;
117	  flex-wrap: wrap;
118	  gap: 0.6rem;
119	}
120	.muted {
121	  color: var(--muted);
122	  font-size: 0.85rem;
123	}
124	</style>
125	
```

### Araç çağrısı: Grep

```
{
 "pattern": "open-send|send-dialog",
 "path": "~/Desktop/case_study_claude/web/src/__tests__",
 "output_mode": "content"
}
```

#### Araç sonucu

```
web/src/__tests__/schedule.spec.ts:117:    expect(w.find('[data-test="open-send"]').exists()).toBe(false)
web/src/__tests__/send-flow.spec.ts:233:    await w.find('[data-test="open-send"]').trigger('click')
web/src/__tests__/send-flow.spec.ts:234:    const dialog = w.find('[data-test="send-dialog"]')
web/src/__tests__/send-flow.spec.ts:252:    await w.find('[data-test="open-send"]').trigger('click')
web/src/__tests__/send-flow.spec.ts:255:    expect(w.find('[data-test="send-dialog"]').text()).toContain('Sunucuya ulaşılamadı')
web/src/__tests__/ui-gaps.spec.ts:340:    expect(w.find('[data-test="open-send"]').attributes('disabled')).toBeUndefined()
web/src/__tests__/ui-gaps.spec.ts:342:    expect(w.find('[data-test="open-send"]').attributes('disabled')).toBeDefined()
```

## Ajan · 2026-12-01 11:11:36

Now the remaining smaller components and app shell.

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/App.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import { onMounted } from 'vue'
3	
4	import ErrorBanner from './components/ErrorBanner.vue'
5	import ProviderBadge from './components/ProviderBadge.vue'
6	import { useMetaStore } from './stores/meta'
7	
8	// The server facts (limits, cities, the LLM provider) load once; when they
9	// cannot, the page says so and offers a retry (R39a).
10	const metaStore = useMetaStore()
11	onMounted(() => {
12	  void metaStore.load()
13	})
14	</script>
15	
16	<template>
17	  <header class="top">
18	    <RouterLink
19	      to="/"
20	      class="brand"
21	    >
22	      <span
23	        class="logo"
24	        aria-hidden="true"
25	      />
26	      Campaign Composer
27	    </RouterLink>
28	    <nav class="nav">
29	      <RouterLink to="/">
30	        Kampanyalar
31	      </RouterLink>
32	      <RouterLink to="/kampanyalar/yeni">
33	        Yeni kampanya
34	      </RouterLink>
35	    </nav>
36	    <span class="spacer" />
37	    <ProviderBadge />
38	  </header>
39	  <div
40	    v-if="metaStore.error"
41	    class="meta-error"
42	    data-test="meta-error"
43	  >
44	    <ErrorBanner
45	      :error="metaStore.error"
46	      retry
47	      @retry="metaStore.load()"
48	    />
49	  </div>
50	  <RouterView />
51	</template>
52	
53	<style>
54	.top {
55	  display: flex;
56	  align-items: center;
57	  gap: 0.6rem 1.2rem;
58	  padding: 0.7rem 1.2rem;
59	  background: var(--surface);
60	  border-bottom: 1px solid var(--line);
61	}
62	
63	.top .spacer {
64	  flex: 1;
65	}
66	
67	.brand {
68	  display: inline-flex;
69	  align-items: center;
70	  gap: 0.5rem;
71	  font-weight: 700;
72	  letter-spacing: -0.01em;
73	  color: var(--fg);
74	  text-decoration: none;
75	  white-space: nowrap;
76	}
77	
78	.logo {
79	  width: 22px;
80	  height: 22px;
81	  border-radius: 6px;
82	  background: var(--accent);
83	  position: relative;
84	}
85	
86	.logo::after {
87	  content: '';
88	  position: absolute;
89	  inset: 6px 5px;
90	  border: 2px solid var(--accent-ink);
91	  border-top-width: 5px;
92	  border-radius: 2px;
93	}
94	
95	.nav {
96	  display: flex;
97	  gap: 0.2rem;
98	}
99	
100	.nav a {
101	  color: var(--muted);
102	  text-decoration: none;
103	  padding: 0.35rem 0.6rem;
104	  border-radius: 6px;
105	  font-size: 0.9rem;
106	}
107	
108	.nav a.router-link-exact-active {
109	  color: var(--fg);
110	  background: var(--sunken);
111	}
112	
113	.meta-error {
114	  max-width: 72rem;
115	  margin: 1rem auto 0;
116	  padding: 0 1rem;
117	}
118	
119	@media (max-width: 640px) {
120	  .nav {
121	    display: none;
122	  }
123	}
124	</style>
125	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/main.ts"
}
```

#### Araç sonucu

```
1	import { createPinia } from 'pinia'
2	import { createApp } from 'vue'
3	
4	import './styles/base.css'
5	
6	import App from './App.vue'
7	import { createAppRouter } from './router'
8	
9	createApp(App).use(createPinia()).use(createAppRouter()).mount('#app')
10	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/StatusBadge.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import type { CampaignStatus } from '../api/types'
3	import { statusLabels } from '../i18n/tr'
4	
5	// The status as a coloured pill: the colour is the state's meaning (D29).
6	defineProps<{ status: CampaignStatus }>()
7	</script>
8	
9	<template>
10	  <span
11	    class="status"
12	    :class="status"
13	  >
14	    {{ statusLabels[status] }}
15	  </span>
16	</template>
17	
18	<style scoped>
19	.status {
20	  display: inline-flex;
21	  align-items: center;
22	  gap: 0.4rem;
23	  font-size: 0.78rem;
24	  font-weight: 600;
25	  padding: 0.18rem 0.6rem;
26	  border-radius: 999px;
27	  white-space: nowrap;
28	  background: var(--sunken);
29	  color: var(--muted);
30	}
31	.status::before {
32	  content: '';
33	  width: 7px;
34	  height: 7px;
35	  border-radius: 50%;
36	  background: currentColor;
37	}
38	.approved {
39	  background: var(--info-soft);
40	  color: var(--info);
41	}
42	.scheduled {
43	  background: var(--warn-soft);
44	  color: var(--warn);
45	}
46	.sending {
47	  background: var(--accent-soft);
48	  color: var(--accent);
49	}
50	.completed {
51	  background: var(--ok-soft);
52	  color: var(--ok);
53	}
54	.completed_with_failures {
55	  background: var(--bad-soft);
56	  color: var(--bad);
57	}
58	</style>
59	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/ProviderBadge.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import { computed, onMounted } from 'vue'
3	
4	import { providerLabels } from '../i18n/tr'
5	import { useMetaStore } from '../stores/meta'
6	
7	const store = useMetaStore()
8	onMounted(() => {
9	  void store.load()
10	})
11	const label = computed(() => {
12	  const p = store.meta?.llm.provider
13	  return p ? (providerLabels[p] ?? p) : ''
14	})
15	</script>
16	
17	<template>
18	  <span
19	    v-if="label"
20	    class="provider"
21	    :class="store.meta?.llm.provider"
22	    :title="store.meta?.llm.model"
23	    data-test="provider"
24	  >
25	    LLM: {{ label }}
26	  </span>
27	</template>
28	
29	<style scoped>
30	.provider {
31	  display: inline-flex;
32	  align-items: center;
33	  gap: 0.4rem;
34	  font-size: 0.78rem;
35	  white-space: nowrap;
36	  padding: 0.2rem 0.65rem;
37	  border-radius: 999px;
38	  background: var(--sunken);
39	  color: var(--muted);
40	}
41	/* The mock model is marked: its texts do not come from Claude. */
42	.provider::before {
43	  content: '';
44	  width: 7px;
45	  height: 7px;
46	  border-radius: 50%;
47	  background: var(--warn);
48	}
49	.provider.claude::before {
50	  background: var(--ok);
51	}
52	</style>
53	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/RuleList.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import type { City, Rule } from '../api/types'
3	import { conditionText } from '../i18n/tr'
4	
5	// The rule as Turkish lines, built from the validated rule itself, never from
6	// the model's free text (R5a).
7	defineProps<{ rule: Rule; cities: City[] }>()
8	</script>
9	
10	<template>
11	  <ul
12	    class="rule"
13	    data-test="rule"
14	  >
15	    <li
16	      v-for="(c, i) in rule.conditions"
17	      :key="i"
18	    >
19	      {{ conditionText(c, cities) }}
20	    </li>
21	  </ul>
22	</template>
23	
24	<style scoped>
25	/* Each condition as a chip (D29); still a list for screen readers. */
26	.rule {
27	  list-style: none;
28	  margin: 0;
29	  padding: 0;
30	  display: flex;
31	  flex-wrap: wrap;
32	  gap: 0.45rem;
33	}
34	.rule li {
35	  background: var(--sunken);
36	  border: 1px solid var(--line);
37	  border-radius: 8px;
38	  padding: 0.3rem 0.65rem;
39	  font-size: 0.9rem;
40	  overflow-wrap: anywhere;
41	}
42	</style>
43	
```

### Araç çağrısı: Grep

```
{
 "pattern": "unmapped|mock|send_rate_per_second",
 "path": "~/Desktop/case_study_claude/web/src",
 "output_mode": "content",
 "glob": "*.{vue,ts}"
}
```

#### Araç sonucu

```
web/src/__tests__/content-stream.spec.ts:26:    unmapped: [],
web/src/__tests__/helpers.ts:24:  llm: { provider: 'mock', reason: 'no_api_key' },
web/src/__tests__/llm-calls.spec.ts:14:    provider: 'mock', prompt_version: 'segment.v1', model: 'claude-opus-5-5', served_model: null, fallback_used: false,
web/src/__tests__/redesign.spec.ts:43:  rule: { schema_version: 'segment.v1', status: 'ok', reason: '', unmapped: [], channel_hint: 'none', conditions: [{ field: 'city', op: 'in', values: ['istanbul'] }] },
web/src/__tests__/rule-list.spec.ts:18:  unmapped: [],
web/src/__tests__/schedule.spec.ts:48:  rule: { status: 'ok', reason: '', unmapped: [], channel_hint: 'none', conditions: [{ field: 'city', op: 'in', values: ['istanbul'] }] },
web/src/__tests__/segment-generate.spec.ts:148:    unmapped: ['25-34 yaş arası'],
web/src/__tests__/segment-generate.spec.ts:159:  llm: { attempts: 2, provider: 'mock', model: 'claude-opus-5-5', served_model: 'claude-opus-5-5', fallback_used: false },
web/src/__tests__/segment-generate.spec.ts:164:  it('shows the rule, the attempts, the unmapped criteria and the channel hint', async () => {
web/src/__tests__/segment-generate.spec.ts:211:      unmapped: ['25-34 yaş arası'],
web/src/__tests__/send-flow.spec.ts:42:    rule: { schema_version: 'segment.v1', status: 'ok', reason: '', conditions: [], unmapped: [], channel_hint: 'none' },
web/src/__tests__/send-flow.spec.ts:82:    if (url === '/api/meta') return new Response(JSON.stringify({ ...meta, send_rate_per_second: 90 }), { status: 200 })
web/src/__tests__/ui-gaps.spec.ts:154:    status: 'ok', reason: '', unmapped: [], channel_hint: 'none',
web/src/api/types.ts:21:  unmapped: string[]
web/src/api/types.ts:53:  provider: 'mock' | 'claude'
web/src/api/types.ts:73:  unmapped: string[]
web/src/api/types.ts:244:  llm: { provider: 'mock' | 'claude'; reason: string; model: string }
web/src/api/types.ts:249:  send_rate_per_second?: number
web/src/components/ProviderBadge.vue:41:/* The mock model is marked: its texts do not come from Claude. */
web/src/components/SegmentPanel.vue:131:    await store.putSegment({ conditions, unmapped: s.rule.unmapped, channel_hint: s.rule.channel_hint })
web/src/components/SendDashboard.vue:94:const limit = computed(() => meta.meta?.send_rate_per_second ?? 90)
web/src/i18n/tr.ts:61:export const providerLabels: Record<string, string> = { mock: 'Mock LLM', claude: 'Claude' }
web/src/views/NewCampaignView.vue:16:// mock model knows; clicking one fills the field, nothing is sent.
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/__tests__/segment-generate.spec.ts",
 "offset": 160,
 "limit": 40
}
```

#### Araç sonucu

```
160	  created_at: '2026-11-30T09:00:00Z',
161	}
162	
163	describe('generated audience', () => {
164	  it('shows the rule, the attempts, the unmapped criteria and the channel hint', async () => {
165	    stub([{ status: 200, body: { ...detail, version: 2, segment } }])
166	    const w = await render()
167	    await w.find('[data-test="generate-segment"]').trigger('click')
168	    await flushPromises()
169	    expect(w.findAll('[data-test="rule"] li').map((li) => li.text())).toEqual([
170	      'Şehir: İstanbul',
171	      'Son 30 günde sepete ekleme: en az 1',
172	      'Son 30 günde satın alma: yok',
173	    ])
174	    expect(w.find('[data-test="provenance"]').text()).toBe('2 denemede üretildi.')
175	    expect(w.find('[data-test="warning-UNMAPPED_CRITERIA"]').text()).toContain('25-34 yaş arası')
176	    expect(w.find('[data-test="channel-hint"]').text()).toContain('Brief SMS kanalını istiyor.')
177	    expect(w.find('[data-test="reach-sms"]').text()).toContain('192 kişiye gidecek')
178	    expect(w.find('[data-test="generate-segment"]').text()).toBe('Kitleyi yeniden çıkar')
179	  })
180	
181	  // Y7, R5c: values are corrected with a form; the backend validates them.
182	  it('sends corrected values with the version seen and shows a refusal', async () => {
183	    const corrected = { ...segment, source: 'human', llm: undefined }
184	    const sent = stub([
185	      { status: 200, body: { ...detail, version: 2, segment } },
186	      failure(422, 'SEGMENT_INVALID', {}, [{ path: '/conditions/1/window_days', code: 'OUT_OF_RANGE' }]),
187	      { status: 200, body: { ...detail, version: 3, segment: corrected } },
188	    ])
189	    const w = await render()
190	    await w.find('[data-test="generate-segment"]').trigger('click')
191	    await flushPromises()
192	    await w.find('[data-test="edit-values"]').trigger('click')
193	    await w.find('[data-test="city-0-ankara"]').setValue(true)
194	    await w.find('[data-test="window-1"]').setValue('400')
195	    await w.find('[data-test="value-form"]').trigger('submit')
196	    await flushPromises()
197	    expect(w.find('[data-test="segment-error"]').text()).toContain('Değer izin verilen aralığın dışında.')
198	
199	    await w.find('[data-test="window-1"]').setValue('7')
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/SegmentWarnings.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import type { Warning } from '../api/types'
3	import { warningText } from '../i18n/tr'
4	
5	// Soft findings of the audience step (R2c, R3e). Approval will need them
6	// acknowledged (R13g); here they are shown.
7	defineProps<{ warnings: Warning[] }>()
8	</script>
9	
10	<template>
11	  <ul
12	    v-if="warnings.length"
13	    class="warnings"
14	    data-test="segment-warnings"
15	  >
16	    <li
17	      v-for="w in warnings"
18	      :key="w.id"
19	      :data-test="`warning-${w.code}`"
20	    >
21	      {{ warningText(w) }}
22	    </li>
23	  </ul>
24	</template>
25	
26	<style scoped>
27	.warnings {
28	  margin: 0;
29	  padding: 0.6rem 0.8rem 0.6rem 1.8rem;
30	  background: var(--warn-soft);
31	  border: 1px solid var(--warn-line);
32	  border-radius: 6px;
33	  color: var(--warn);
34	}
35	</style>
36	
```

### Araç çağrısı: Grep

```
{
 "pattern": "itibar|as_of|excluded-|duplicate_address|Gitmeyen",
 "path": "~/Desktop/case_study_claude/web/src",
 "output_mode": "content"
}
```

#### Araç sonucu

```
web/src/__tests__/content-stream.spec.ts:30:    as_of: '2026-11-30T09:00:00Z',
web/src/__tests__/content-stream.spec.ts:33:    sms: { reachable: 192, excluded: { no_consent: 90, invalid_contact: 8, duplicate_address: 1 } },
web/src/__tests__/content-stream.spec.ts:34:    email: { reachable: 215, excluded: { no_consent: 68, invalid_contact: 7, duplicate_address: 1 } },
web/src/__tests__/redesign.spec.ts:37:  as_of: '2026-12-02T06:00:00Z', total_users: 5000, matched: 291,
web/src/__tests__/redesign.spec.ts:38:  sms: { reachable: 192, excluded: { no_consent: 90, invalid_contact: 8, duplicate_address: 1 } },
web/src/__tests__/redesign.spec.ts:39:  email: { reachable: 215, excluded: { no_consent: 68, invalid_contact: 7, duplicate_address: 1 } },
web/src/__tests__/schedule.spec.ts:50:    as_of: '2026-12-02T06:00:00Z', total_users: 5000, matched: 291,
web/src/__tests__/schedule.spec.ts:51:    sms: { reachable: 192, excluded: { no_consent: 90, invalid_contact: 8, duplicate_address: 1 } },
web/src/__tests__/schedule.spec.ts:52:    email: { reachable: 215, excluded: { no_consent: 68, invalid_contact: 7, duplicate_address: 1 } },
web/src/__tests__/segment-generate.spec.ts:152:    as_of: '2026-11-30T09:00:00Z',
web/src/__tests__/segment-generate.spec.ts:155:    sms: { reachable: 192, excluded: { no_consent: 90, invalid_contact: 8, duplicate_address: 1 } },
web/src/__tests__/segment-generate.spec.ts:156:    email: { reachable: 215, excluded: { no_consent: 68, invalid_contact: 7, duplicate_address: 1 } },
web/src/__tests__/send-flow.spec.ts:22:  as_of: '2026-11-30T09:00:00Z',
web/src/__tests__/send-flow.spec.ts:25:  sms: { reachable: 1607, excluded: { no_consent: 700, invalid_contact: 90, duplicate_address: 8 } },
web/src/__tests__/send-flow.spec.ts:26:  email: { reachable: 1788, excluded: { no_consent: 560, invalid_contact: 50, duplicate_address: 7 } },
web/src/__tests__/send-flow.spec.ts:146:  as_of: '2026-11-30T10:01:20Z',
web/src/__tests__/ui-gaps.spec.ts:158:    as_of: '2026-11-30T09:00:00Z', total_users: 5000, matched: 300,
web/src/__tests__/ui-gaps.spec.ts:159:    sms: { reachable: 192, excluded: { no_consent: 70, invalid_contact: 30, duplicate_address: 8 } },
web/src/__tests__/ui-gaps.spec.ts:160:    email: { reachable: 215, excluded: { no_consent: 60, invalid_contact: 20, duplicate_address: 5 } },
web/src/api/types.ts:28:  duplicate_address: number
web/src/api/types.ts:37:  as_of: string
web/src/api/types.ts:207:  as_of: string
web/src/components/AudienceCounts.vue:8:const reasons = ['no_consent', 'invalid_contact', 'duplicate_address'] as const
web/src/components/AudienceCounts.vue:45:          >{{ i ? ' · ' : 'Gitmeyenler: ' }}{{ excludedLabels[r] }}: {{ counts[ch].excluded[r] }}</template>
web/src/components/CampaignSummary.vue:45:        Sayılar {{ istanbulTime(campaign.segment.counts.as_of) }} itibarıyla; kitle gönderim anında yeniden belirlenir.
web/src/i18n/tr.ts:68:  duplicate_address: 'Aynı adres başka bir kişide',
```

### Araç çağrısı: Grep

```
{
 "pattern": "^\\| ?R4|R4[a-e]|R20[a-e]",
 "path": "~/Desktop/case_study_claude/docs/requirements.md",
 "output_mode": "content",
 "head_limit": 30
}
```

#### Araç sonucu

```
34:[Omitted long matching line]
94:[Omitted long matching line]
95:| R40 | NF | Modüler yapı ve kod kalitesi | (a) Backend paketleri sorumluluğa göre ayrık, bağımlılık yönü README'de; (b) `make lint` 0 hata (Go ve frontend lint/tip kontrolü); (c) çekirdek paketlerde (segment, şablon/limit, gönderim, LLM ayrıştırma) satır kapsamı ≥ %70 | B §Proje yapısı; C §Değerlendirme (Test ve kod kalitesi %15) | ◐ | MVP | kısmi |
96:| R41 | NF | Dil kuralları | README, DECISIONS.md, docs/ ve arayüz metinleri Türkçe; kod, kod yorumları, loglar ve commit mesajları İngilizce; API hata yanıtı biçimi Y24'e göre | B §Kısıtlar | ◆ | MVP | kısmi |
103:[Omitted long matching line]
104:| R43 | NF | `make test` | (a) Tek komut: backend birim ve entegrasyon, frontend birim, API düzeyi uçtan uca testler; (b) ön koşul Y22'ye göre; (c) key tanımsızken geçer; (d) başarı = exit 0, başarısızlık ≠ 0; (e) ardışık 3 koşuda aynı sonuç (kararsız test yok); (f) imajlar hazırken ≤ 5 dk | C §Teslim; B §Test | ◐ | MVP | tamam |
105:| R44 | NF | Temel akış uçtan uca çalışır ve otomatik test edilir | ◆ Otomatik test: gerçek DB + kuyruk + mock LLM + mock provider ile brief → segment → içerik → onay → gönderim → `completed`; mesaj sayısı = erişilebilir kitle; yinelenen 0; izinsizlere 0; provider kaydındaki her SMS ≤ 160, her konu ≤ 80 karakter. Tarayıcı tabanlı E2E: R57 | C §Giriş ("uçtan uca bir sistem"); ◆ otomatik test: B §Güvenilirlik, §Test | ◐ | MVP | tamam |
106:| R45 | NF | Olumsuz senaryo testleri | En az: geçersiz LLM çıktısı sınıfları (R24), segment enjeksiyonu (R3), limit aşımı (R8, R9), bilinmeyen değişken (R10), izinsiz alıcı (R6), sağlayıcı 5xx/429/zaman aşımı (R17), çökme (R35), eşzamanlı istek (R33), geçersiz durum geçişi (R34); ayrıca architecture.md §10'daki kayıp ve çift gönderim senaryolarının (S1–S39) her biri en az bir testle karşılanır; test adları senaryoyu anlatır | B §Test ("olumlu ve olumsuz senaryolar birlikte") | ◆ | MVP | açık |
107:| R46 | NF | README.md | Kurulum ve ön koşullar, kısa mimari özeti (bileşen şeması), kullanım akışı, test komutları, env tablosu, mock ve gerçek LLM modunun nasıl seçildiği, bilinen sınırlamalar (ör. "gerçek modelle canlı doğrulanmadı"), kapsam dışı bırakılanlar, geliştirme fırsatları; Türkçe; içindeki her komut R49'a göre doğrulanmış; README'de adı geçen her bileşen kodda var | C §Teslim, §Kapsam notu; ◆ sınırlamalar ve geliştirme fırsatları: B §Kapsam | ◐ | MVP | açık |
108:| R47 | NF | DECISIONS.md | Her önemli karar (teknoloji seçimleri dahil) için bağlam, ≥ 2 alternatif, seçim, gerekçe, trade-off; en az: diller/çatılar, DB, kuyruk, hız sınırlayıcı, tekillik + retry, LLM çıktı stratejisi (yapılandırılmış çıktı + stream), segment DSL, canlı iletim (SSE/WS/polling), mock tasarımı, test stratejisi; Ek B'deki review sorularının her biri yanıtlanmış | C §Teslim; ◆ alternatifler ve trade-off: B §Mimari | ◐ | MVP | açık |
109:[Omitted long matching line]
110:| R49 | NF | Dokümandaki komutlar gerçekten çalışır | (a) README ve CLAUDE.md'deki komutlar Makefile hedefleri ya da compose komutlarıdır; (b) bir kontrol (ör. `make docs-check` ya da CI adımı) dokümanlarda geçen `make <hedef>` adlarının Makefile'da var olduğunu doğrular; (c) teslimden önce temiz klonda README adımları baştan sona uygulanır, sonuç kaydedilir; (d) `.env.example`, kodun okuduğu env değişkenleriyle birebir eşleşir (test) | B §Proje yapısı | ◆ | MVP | kısmi |
136:[Omitted long matching line]
230:[Omitted long matching line]
255:| R48b MVP'ye alındı, Faz 3'te kurulacak | R48; §5; case-brief §4 |
465:  - Gereksinimler: R14c, R15a–c, R16c (çökme), R17f (worker düzeyinde bağlantı hatası), R17g (head-of-line testi), R20d (yığın testi), R22 (`/metrics`), R26f, R28d, R32a (gecikme ve token testi), R35, R37, R38b (log alanları testi), R40c, R45.
466:  - Arayüz testleri: R1b (hata alanın altında), R3c, R4a ve R4f, R8d, R39b.
```

### Araç çağrısı: Grep

```
{
 "pattern": "^\\| R(4|20) \\|",
 "path": "~/Desktop/case_study_claude/docs/requirements.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
34:[Omitted long matching line]
65:[Omitted long matching line]
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/docs/requirements.md",
 "offset": 34,
 "limit": 1,
 "allow_large": true
}
```

#### Araç sonucu

```
34	| R4 | F | Arayüz kaç kişiye gideceğini gösterir | (a) Segment eşleşmesi, kanal bazında erişilebilir sayı (izinli + geçerli iletişim bilgisi, adres tekilleştirmesi sonrası) ve hariç tutulanlar (neden kırılımıyla) gösterilir; (b) gösterilen sayılar aynı kural için doğrudan SQL COUNT ile birebir eşit (entegrasyon testi); ayrıca örnek brief'in sayısı elle yazılmış bir referans SQL sorgusuyla karşılaştırılır (golden test; çevirici kendi kendini doğrulamasın); (c) veri değişmediyse gönderimde oluşan mesaj sayısı = onayda gösterilen erişilebilir sayı (Y5); (d) 5.000 kullanıcıda sayım ≤ 1 sn; (e) erişilebilir kitle 0 ise onay ve gönderim engellenir (API 4xx), UI nedenini açıklar; (f) kanal seçimi: varsayılan iki kanal, LLM brief'ten kanal tercihi önerebilir, pazarlamacı kanalları açıp kapatır; kapalı kanalda mesaj oluşmaz, sayılar buna göre güncellenir (Y6) | C §Akış-1, §Kitle; (b) golden test ve (e) onay engeli: T (§7) | | MVP | kısmi |
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/docs/requirements.md",
 "offset": 65,
 "limit": 1,
 "allow_large": true
}
```

#### Araç sonucu

```
65	| R20 | F | Dashboard gönderim durumunu canlı gösterir | (a) Kampanya ve kanal bazında: toplam, kuyrukta, gönderiliyor, gönderildi, başarısız, atlandı, yeniden denenecek; ilerleme ve anlık hız (msg/sn); (b) sayfa yenilemeden güncellenir, durum değişikliği UI'a ≤ 2 sn içinde yansır; (c) her an gönderildi + başarısız + atlandı + bekleyen = toplam; (d) ◆ bağlantı koparsa (ör. backend yeniden başlatma) UI kendiliğinden yeniden bağlanır ve backend döndükten sonra ≤ 5 sn içinde doğru sayılara döner; (e) bitişte `completed` / `completed_with_failures` ve başarısızlık nedenlerinin kırılımı görünür | C §Akış-5, §Takip; (d) B §Güvenilirlik | ◐ | MVP | kısmi |
```

### Araç çağrısı: Grep

```
{
 "pattern": "outline|focus|prefers-reduced-motion|button:disabled|\\.button|a\\.button",
 "path": "~/Desktop/case_study_claude/web/src/styles/base.css",
 "output_mode": "content",
 "-A": 3
}
```

#### Araç sonucu

```
87::focus-visible {
88:  outline: 2px solid var(--accent);
89:  outline-offset: 2px;
90-}
91-
92-input,
--
103:input:focus,
104:textarea:focus,
105:select:focus {
106-  border-color: var(--accent);
107:  outline: none;
108-  box-shadow: 0 0 0 3px var(--accent-soft);
109-}
110-
--
125:.button {
126-  font: inherit;
127-  font-size: 0.9rem;
128-  font-weight: 600;
--
143:.button:hover {
144-  border-color: var(--muted);
145-}
146-
--
148:.button.primary {
149-  background: var(--accent);
150-  border-color: var(--accent);
151-  color: var(--accent-ink);
--
155:.button.primary:hover {
156-  filter: brightness(1.08);
157-  border-color: var(--accent);
158-}
--
172:button:disabled {
173-  opacity: 0.45;
174-  cursor: not-allowed;
175-}
--
240:@media (prefers-reduced-motion: reduce) {
241-  * {
242-    animation: none !important;
243-    transition: none !important;
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/styles/base.css"
}
```

#### Araç sonucu

```
1	/* The app's visual system (D29): colour tokens for light and dark, the
2	   type scale, and the few shared pieces every screen uses (buttons, panels,
3	   pills). Components style themselves through these tokens only. */
4	:root {
5	  --bg: #f4f6f8;
6	  --surface: #ffffff;
7	  --sunken: #eef1f4;
8	  --line: #dde3e9;
9	  --line-strong: #c3ccd5;
10	  --fg: #17212b;
11	  --muted: #5b6b7a;
12	  --accent: #0b6e74;
13	  --accent-ink: #ffffff;
14	  --accent-soft: #e2f1f1;
15	  --ok: #1f7a3d;
16	  --ok-soft: #e3f3e8;
17	  --warn: #7a4f00;
18	  --warn-soft: #fff3d6;
19	  --warn-line: #f0d27a;
20	  --bad: #b42318;
21	  --bad-soft: #fde8e6;
22	  --bad-line: #f2a59d;
23	  --info: #2b5fb3;
24	  --info-soft: #e6eefb;
25	  --info-line: #bcd0f3;
26	  --sms: #0b6e74;
27	  --email: #6a4bb3;
28	  --bubble: #e9edf1;
29	  --font: system-ui, -apple-system, 'Segoe UI', Roboto, sans-serif;
30	  --mono: ui-monospace, 'SF Mono', Menlo, Consolas, monospace;
31	  --radius: 10px;
32	  color-scheme: light;
33	}
34	
35	@media (prefers-color-scheme: dark) {
36	  :root {
37	    --bg: #0f151b;
38	    --surface: #17202a;
39	    --sunken: #121a22;
40	    --line: #263342;
41	    --line-strong: #3a4a5c;
42	    --fg: #e6edf3;
43	    --muted: #93a4b5;
44	    --accent: #3fb5b9;
45	    --accent-ink: #062426;
46	    --accent-soft: #123236;
47	    --ok: #57c27a;
48	    --ok-soft: #14301f;
49	    --warn: #e0b04a;
50	    --warn-soft: #33290f;
51	    --warn-line: #6b5420;
52	    --bad: #f07a6e;
53	    --bad-soft: #3a1b18;
54	    --bad-line: #7a3029;
55	    --info: #7aa7ee;
56	    --info-soft: #172a47;
57	    --info-line: #2d4a78;
58	    --sms: #3fb5b9;
59	    --email: #a58cec;
60	    --bubble: #223040;
61	    color-scheme: dark;
62	  }
63	}
64	
65	* {
66	  box-sizing: border-box;
67	}
68	
69	body {
70	  margin: 0;
71	  font: 15px/1.5 var(--font);
72	  color: var(--fg);
73	  background: var(--bg);
74	}
75	
76	h1,
77	h2,
78	h3,
79	h4 {
80	  text-wrap: balance;
81	}
82	
83	a {
84	  color: var(--accent);
85	}
86	
87	:focus-visible {
88	  outline: 2px solid var(--accent);
89	  outline-offset: 2px;
90	}
91	
92	input,
93	textarea,
94	select {
95	  font: inherit;
96	  color: var(--fg);
97	  background: var(--surface);
98	  border: 1px solid var(--line-strong);
99	  border-radius: 8px;
100	  padding: 0.5rem 0.65rem;
101	}
102	
103	input:focus,
104	textarea:focus,
105	select:focus {
106	  border-color: var(--accent);
107	  outline: none;
108	  box-shadow: 0 0 0 3px var(--accent-soft);
109	}
110	
111	input:disabled,
112	textarea:disabled {
113	  background: var(--sunken);
114	  color: var(--muted);
115	}
116	
117	input[type='checkbox'],
118	input[type='radio'] {
119	  accent-color: var(--accent);
120	  padding: 0;
121	}
122	
123	/* Buttons: secondary by default; one primary per step, quiet for links. */
124	button,
125	.button {
126	  font: inherit;
127	  font-size: 0.9rem;
128	  font-weight: 600;
129	  white-space: nowrap;
130	  padding: 0.5rem 0.95rem;
131	  border-radius: 8px;
132	  border: 1px solid var(--line-strong);
133	  background: var(--surface);
134	  color: var(--fg);
135	  cursor: pointer;
136	  text-decoration: none;
137	  display: inline-flex;
138	  align-items: center;
139	  gap: 0.4rem;
140	}
141	
142	button:hover:not(:disabled),
143	.button:hover {
144	  border-color: var(--muted);
145	}
146	
147	button.primary,
148	.button.primary {
149	  background: var(--accent);
150	  border-color: var(--accent);
151	  color: var(--accent-ink);
152	}
153	
154	button.primary:hover:not(:disabled),
155	.button.primary:hover {
156	  filter: brightness(1.08);
157	  border-color: var(--accent);
158	}
159	
160	button.quiet {
161	  background: none;
162	  border-color: transparent;
163	  color: var(--accent);
164	  padding-inline: 0.4rem;
165	}
166	
167	button.danger {
168	  color: var(--bad);
169	  border-color: var(--bad-line);
170	}
171	
172	button:disabled {
173	  opacity: 0.45;
174	  cursor: not-allowed;
175	}
176	
177	/* A step's panel. */
178	.card {
179	  background: var(--surface);
180	  border: 1px solid var(--line);
181	  border-radius: var(--radius);
182	  padding: 1.1rem 1.25rem;
183	  display: grid;
184	  gap: 0.85rem;
185	  min-width: 0;
186	}
187	
188	.card > h2,
189	.card-head h2 {
190	  margin: 0;
191	  font-size: 1.05rem;
192	}
193	
194	.card-head {
195	  display: flex;
196	  flex-wrap: wrap;
197	  align-items: center;
198	  gap: 0.5rem 0.8rem;
199	}
200	
201	.card-head .spacer {
202	  flex: 1;
203	}
204	
205	.eyebrow {
206	  font-size: 0.75rem;
207	  font-weight: 600;
208	  text-transform: uppercase;
209	  letter-spacing: 0.06em;
210	  color: var(--muted);
211	}
212	
213	.num {
214	  font-variant-numeric: tabular-nums;
215	}
216	
217	.page {
218	  max-width: 72rem;
219	  margin: 0 auto;
220	  padding: 1.5rem 1rem 4rem;
221	  display: grid;
222	  gap: 1.1rem;
223	}
224	
225	.page.narrow {
226	  max-width: 48rem;
227	}
228	
229	.crumb {
230	  color: var(--muted);
231	  font-size: 0.9rem;
232	  text-decoration: none;
233	  justify-self: start;
234	}
235	
236	.crumb:hover {
237	  color: var(--fg);
238	}
239	
240	@media (prefers-reduced-motion: reduce) {
241	  * {
242	    animation: none !important;
243	    transition: none !important;
244	  }
245	}
246	
```

### Araç çağrısı: Grep

```
{
 "pattern": "<html",
 "path": "~/Desktop/case_study_claude/web/index.html",
 "output_mode": "content"
}
```

#### Araç sonucu

```
2:<html lang="tr">
```

### Araç çağrısı: Grep

```
{
 "pattern": "#[0-9a-fA-F]{3,6}\\b|rgb\\(",
 "path": "~/Desktop/case_study_claude/web/src",
 "glob": "*.vue",
 "output_mode": "content"
}
```

#### Araç sonucu

```
No matches found
```

### Araç çağrısı: Grep

```
{
 "pattern": "\\.sr\\b|class=\"sr\"|visually-hidden",
 "path": "~/Desktop/case_study_claude/web/src",
 "output_mode": "content"
}
```

#### Araç sonucu

```
web/src/components/AudienceCounts.vue:40:        <span class="sr">{{ channelLabels[ch] }}: {{ counts[ch].reachable }} kişiye gidecek</span>
web/src/components/AudienceCounts.vue:92:.sr {
web/src/components/ErrorBanner.vue:64:      <span class="visually-hidden">{{ spoken }}</span>
web/src/components/ErrorBanner.vue:104:.visually-hidden {
web/src/components/SendDashboard.vue:191:          class="sr"
web/src/components/SendDashboard.vue:460:.sr {
```

### Araç çağrısı: Grep

```
{
 "pattern": "status\\s+(text|campaign_status)|CREATE TYPE",
 "path": "~/Desktop/case_study_claude/backend/internal/migrations",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/migrations/00003_campaigns_and_queue.sql:25:    status                      text NOT NULL
backend/internal/migrations/00003_campaigns_and_queue.sql:147:    status              text NOT NULL CHECK (status IN ('pending', 'in_flight', 'retry', 'sent', 'failed', 'skipped')),
backend/internal/migrations/00004_mock_provider.sql:10:    status              text NOT NULL CHECK (status IN ('processing', 'accepted')),
```

### Araç çağrısı: Grep

```
{
 "pattern": "CREATE (UNIQUE )?INDEX.*campaigns\\b|ON campaigns",
 "path": "~/Desktop/case_study_claude/backend/internal/migrations",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/migrations/00003_campaigns_and_queue.sql:55:CREATE INDEX campaigns_list_idx ON campaigns (created_at DESC, id DESC);
backend/internal/migrations/00003_campaigns_and_queue.sql:56:CREATE INDEX campaigns_sending_idx ON campaigns (id) WHERE status = 'sending';
backend/internal/migrations/00003_campaigns_and_queue.sql:195:GRANT SELECT, INSERT, UPDATE ON campaigns, messages TO scc_app;
backend/internal/migrations/00006_send_expansion.sql:14:CREATE INDEX campaigns_unexpanded_idx ON campaigns (send_started_at) WHERE status = 'sending' AND expanded_at IS NULL;
backend/internal/migrations/00008_scheduled_send.sql:15:CREATE INDEX campaigns_due_idx ON campaigns (send_at) WHERE status = 'scheduled';
```

### Araç çağrısı: Grep

```
{
 "pattern": "status=|\\?status",
 "path": "~/Desktop/case_study_claude/docs/api.md",
 "output_mode": "content",
 "-C": 2
}
```

#### Araç sonucu

```
70-Yanıt `201`, `Location: /api/campaigns/<id>`, `ETag: "1"` ve kampanya ayrıntısı (aşağıda). Brief hataları: `BRIEF_EMPTY`, `BRIEF_TOO_SHORT`, `BRIEF_TOO_LONG` (`params.min`/`max` ve `length`).
71-
72:### `GET /api/campaigns?limit=20&cursor=...&status=...`
73-
74-Kampanyalar, yeniden eskiye. `next_cursor` boş değilse sonraki sayfa için `cursor` olarak gönderilir. `status` isteğe bağlıdır ve durum listesinden biridir (`draft`, `approved`, `scheduled`, `sending`, `completed`, `completed_with_failures`); verilirse her sayfa yalnızca o durumdaki kampanyaları taşır, imleç de aynı süzgeçle kullanılır. Listede olmayan bir değer 422 `VALIDATION_FAILED` (`/status`) döner (D29).
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/CharCounter.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import { computed } from 'vue'
3	
4	import { countRunes } from '../text/count'
5	
6	// Counts code points after NFC, like the backend (Y4); String.length would
7	// count an emoji twice.
8	const props = withDefaults(defineProps<{ text: string; max: number; min?: number }>(), { min: 0 })
9	const count = computed(() => countRunes(props.text))
10	const state = computed(() => {
11	  if (count.value > props.max) return 'over'
12	  if (count.value < props.min) return 'under'
13	  return 'ok'
14	})
15	</script>
16	
17	<template>
18	  <span
19	    class="counter"
20	    :class="state"
21	    data-test="counter"
22	  >
23	    {{ count }} / {{ max }}
24	  </span>
25	</template>
26	
27	<style scoped>
28	.counter {
29	  font-size: 0.8rem;
30	  color: var(--muted);
31	  font-variant-numeric: tabular-nums;
32	}
33	.over {
34	  color: var(--bad);
35	  font-weight: 600;
36	}
37	</style>
38	
```

### Araç çağrısı: Grep

```
{
 "pattern": "func normalizeBrief|Brief = textx|textx.NFC\\(in.Brief|TrimSpace\\(.*[Bb]rief",
 "path": "~/Desktop/case_study_claude/backend/internal/campaign",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/campaign/service.go:342:		items[i].Brief = textx.Truncate(items[i].Brief, 140)
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/service.go",
 "offset": 336,
 "limit": 10
}
```

#### Araç sonucu

```
336		if len(items) > limit {
337			items = items[:limit]
338			last := items[len(items)-1]
339			next = encodeCursor(cursor{CreatedAt: last.CreatedAt, ID: last.ID})
340		}
341		for i := range items {
342			items[i].Brief = textx.Truncate(items[i].Brief, 140)
343		}
344		return items, next, nil
345	}
```

### Araç çağrısı: Grep

```
{
 "pattern": "[Bb]rief.*(Trim|NFC|Normalize)|(Trim|NFC|Normalize).*[Bb]rief",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content",
 "glob": "!*_test.go"
}
```

#### Araç sonucu

```
backend/internal/campaign/approve.go:256:	}{d.Brief, d.Channels, d.CTAURL, textx.NFC(footer), d.Segment.ID, d.Content.ID, content.Digest(d.Content.Content)})
backend/internal/campaign/service.go:372:// checkBrief normalizes (NFC, trimmed) and checks the length in code points
backend/internal/campaign/service.go:375:	brief := textx.TrimSpace(textx.NFC(s))
backend/internal/mockllm/brain.go:53:	return strings.TrimSpace(directive.ReplaceAllString(brief, " "))
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/router/index.ts"
}
```

#### Araç sonucu

```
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
20	
```

### Araç çağrısı: Grep

```
{
 "pattern": "send_rate_per_second",
 "path": "~/Desktop/case_study_claude",
 "output_mode": "content",
 "glob": "*.{go,md}"
}
```

#### Araç sonucu

```
backend/internal/api/campaigns.go:73:		"send_rate_per_second": a.sendRate,
docs/api.md:54:  "send_rate_per_second": 90
docs/api.md:58:`send_rate_per_second` kanal başına gönderim hızı sınırıdır (`SEND_RATE_PER_SECOND`, D2); dashboard hızları bu sınırın yanında gösterir.
docs/api.md:303:- Mesajları worker gönderir: kanal başına saniyede en fazla `send_rate_per_second` istek, tekrar denemeler dahil (D2, D4). İzni gönderim sırasında kalkan alıcı atlanır (R6c).
```

### Araç çağrısı: Grep

```
{
 "pattern": "data-test=\"[a-zA-Z_-]+",
 "path": "~/Desktop/case_study_claude/web/src/__tests__",
 "output_mode": "content",
 "-o": true,
 "-n": false,
 "head_limit": 0
}
```

#### Araç sonucu

```
web/src/__tests__/app.spec.ts:data-test="provider
web/src/__tests__/campaign-list.spec.ts:data-test="empty
web/src/__tests__/campaign-list.spec.ts:data-test="campaign
web/src/__tests__/campaign-list.spec.ts:data-test="error
web/src/__tests__/campaign-list.spec.ts:data-test="error
web/src/__tests__/char-counter.spec.ts:data-test="counter
web/src/__tests__/content-stream.spec.ts:data-test="generate-content
web/src/__tests__/content-stream.spec.ts:data-test="content-error
web/src/__tests__/content-stream.spec.ts:data-test="content-error
web/src/__tests__/content-stream.spec.ts:data-test="generate-content
web/src/__tests__/content-stream.spec.ts:data-test="content-error
web/src/__tests__/content-stream.spec.ts:data-test="content-error
web/src/__tests__/content-stream.spec.ts:data-test="generate-content
web/src/__tests__/content-stream.spec.ts:data-test="content-error
web/src/__tests__/content-stream.spec.ts:data-test="content-error
web/src/__tests__/content-stream.spec.ts:data-test="content-provenance
web/src/__tests__/content-stream.spec.ts:data-test="count-email_body
web/src/__tests__/content-stream.spec.ts:data-test="edit-email_subject
web/src/__tests__/content-stream.spec.ts:data-test="count-email_subject
web/src/__tests__/content-stream.spec.ts:data-test="sms-info
web/src/__tests__/content-stream.spec.ts:data-test="preview-load
web/src/__tests__/content-stream.spec.ts:data-test="preview-recipient
web/src/__tests__/content-stream.spec.ts:data-test="preview-recipient
web/src/__tests__/content-stream.spec.ts:data-test="preview-sms
web/src/__tests__/content-stream.spec.ts:data-test="preview-body
web/src/__tests__/content-stream.spec.ts:data-test="generate-content
web/src/__tests__/content-stream.spec.ts:data-test="generate-content
web/src/__tests__/content-stream.spec.ts:data-test="content-waiting
web/src/__tests__/content-stream.spec.ts:data-test="draft-sms_text
web/src/__tests__/content-stream.spec.ts:data-test="content-waiting
web/src/__tests__/content-stream.spec.ts:data-test="generate-content
web/src/__tests__/content-stream.spec.ts:data-test="generate-content
web/src/__tests__/content-stream.spec.ts:data-test="draft-sms_text
web/src/__tests__/content-stream.spec.ts:data-test="draft-discarded
web/src/__tests__/content-stream.spec.ts:data-test="generate-content
web/src/__tests__/content-stream.spec.ts:data-test="draft-discarded
web/src/__tests__/content-stream.spec.ts:data-test="draft-discarded
web/src/__tests__/content-stream.spec.ts:data-test="draft-discarded
web/src/__tests__/content-stream.spec.ts:data-test="generate-content
web/src/__tests__/content-stream.spec.ts:data-test="draft-sms_text
web/src/__tests__/content-stream.spec.ts:data-test="content-error
web/src/__tests__/content-stream.spec.ts:data-test="generate-content
web/src/__tests__/content-stream.spec.ts:data-test="write-content
web/src/__tests__/content-stream.spec.ts:data-test="edit-sms_text
web/src/__tests__/content-stream.spec.ts:data-test="edit-email_subject
web/src/__tests__/content-stream.spec.ts:data-test="edit-email_body
web/src/__tests__/content-stream.spec.ts:data-test="content-editor
web/src/__tests__/content-stream.spec.ts:data-test="content-provenance
web/src/__tests__/content-stream.spec.ts:data-test="generate-content
web/src/__tests__/content-stream.spec.ts:data-test="draft-email_body
web/src/__tests__/content-stream.spec.ts:data-test="content-warnings
web/src/__tests__/content-stream.spec.ts:data-test="content-warning-PERCENT_NOT_IN_BRIEF
web/src/__tests__/content-stream.spec.ts:data-test="content-warning-OFFER_MISSING
web/src/__tests__/content-stream.spec.ts:data-test="content-warning-URL_NOT_IN_BRIEF
web/src/__tests__/content-stream.spec.ts:data-test="count-sms_text
web/src/__tests__/content-stream.spec.ts:data-test="edit-sms_text
web/src/__tests__/content-stream.spec.ts:data-test="count-sms_text
web/src/__tests__/llm-calls.spec.ts:data-test="llm-calls
web/src/__tests__/llm-calls.spec.ts:data-test="llm-calls
web/src/__tests__/llm-calls.spec.ts:data-test="llm-call
web/src/__tests__/llm-calls.spec.ts:data-test="llm-call-issues
web/src/__tests__/llm-calls.spec.ts:data-test="llm-call-issues
web/src/__tests__/llm-calls.spec.ts:data-test="llm-call-raw
web/src/__tests__/llm-calls.spec.ts:data-test="llm-calls-empty
web/src/__tests__/redesign.spec.ts:data-test="campaign-title
web/src/__tests__/redesign.spec.ts:data-test="step-
web/src/__tests__/redesign.spec.ts:data-test="step-send
web/src/__tests__/redesign.spec.ts:data-test="step-approval
web/src/__tests__/redesign.spec.ts:data-test="summary
web/src/__tests__/redesign.spec.ts:data-test="summary-blockers
web/src/__tests__/redesign.spec.ts:data-test="funnel
web/src/__tests__/redesign.spec.ts:data-test="reach-sms
web/src/__tests__/redesign.spec.ts:data-test="reach-email
web/src/__tests__/redesign.spec.ts:data-test="live-sms
web/src/__tests__/redesign.spec.ts:data-test="var-first_name
web/src/__tests__/redesign.spec.ts:data-test="edit-sms_text
web/src/__tests__/redesign.spec.ts:data-test="live-sms
web/src/__tests__/redesign.spec.ts:data-test="live-sms
web/src/__tests__/redesign.spec.ts:data-test="var-city
web/src/__tests__/redesign.spec.ts:data-test="live-subject
web/src/__tests__/redesign.spec.ts:data-test="filter-draft
web/src/__tests__/redesign.spec.ts:data-test="filter-draft
web/src/__tests__/redesign.spec.ts:data-test="example-brief
web/src/__tests__/redesign.spec.ts:data-test="create
web/src/__tests__/schedule.spec.ts:data-test="open-schedule
web/src/__tests__/schedule.spec.ts:data-test="schedule-at
web/src/__tests__/schedule.spec.ts:data-test="schedule-estimate
web/src/__tests__/schedule.spec.ts:data-test="schedule-estimate
web/src/__tests__/schedule.spec.ts:data-test="confirm-schedule
web/src/__tests__/schedule.spec.ts:data-test="schedule-info
web/src/__tests__/schedule.spec.ts:data-test="open-schedule
web/src/__tests__/schedule.spec.ts:data-test="schedule-at
web/src/__tests__/schedule.spec.ts:data-test="confirm-schedule
web/src/__tests__/schedule.spec.ts:data-test="schedule-problem
web/src/__tests__/schedule.spec.ts:data-test="schedule-info
web/src/__tests__/schedule.spec.ts:data-test="open-send
web/src/__tests__/schedule.spec.ts:data-test="cancel-schedule
web/src/__tests__/schedule.spec.ts:data-test="schedule-info
web/src/__tests__/schedule.spec.ts:data-test="open-schedule
web/src/__tests__/schedule.spec.ts:data-test="scheduled-lock
web/src/__tests__/schedule.spec.ts:data-test="edit-brief
web/src/__tests__/schedule.spec.ts:data-test="generate-segment
web/src/__tests__/schedule.spec.ts:data-test="generate-content
web/src/__tests__/schedule.spec.ts:data-test="save-content
web/src/__tests__/schedule.spec.ts:data-test="schedule-failure
web/src/__tests__/schedule.spec.ts:data-test="schedule-delay
web/src/__tests__/schedule.spec.ts:data-test="cancel-schedule
web/src/__tests__/schedule.spec.ts:data-test="cancel-schedule
web/src/__tests__/schedule.spec.ts:data-test="cancel-schedule
web/src/__tests__/schedule.spec.ts:data-test="schedule-info
web/src/__tests__/schedule.spec.ts:data-test="schedule-info
web/src/__tests__/schedule.spec.ts:data-test="schedule-info
web/src/__tests__/schedule.spec.ts:data-test="schedule-delay
web/src/__tests__/schedule.spec.ts:data-test="open-schedule
web/src/__tests__/schedule.spec.ts:data-test="schedule-at
web/src/__tests__/schedule.spec.ts:data-test="schedule-at
web/src/__tests__/schedule.spec.ts:data-test="open-schedule
web/src/__tests__/schedule.spec.ts:data-test="approved
web/src/__tests__/segment-generate.spec.ts:data-test="generate-segment
web/src/__tests__/segment-generate.spec.ts:data-test="generate-segment
web/src/__tests__/segment-generate.spec.ts:data-test="generating
web/src/__tests__/segment-generate.spec.ts:data-test="generate-segment
web/src/__tests__/segment-generate.spec.ts:data-test="segment-error
web/src/__tests__/segment-generate.spec.ts:data-test="generate-segment
web/src/__tests__/segment-generate.spec.ts:data-test="segment-error
web/src/__tests__/segment-generate.spec.ts:data-test="generate-segment
web/src/__tests__/segment-generate.spec.ts:data-test="uninterpretable-reason
web/src/__tests__/segment-generate.spec.ts:data-test="generate-segment
web/src/__tests__/segment-generate.spec.ts:data-test="segment-error
web/src/__tests__/segment-generate.spec.ts:data-test="generate-segment
web/src/__tests__/segment-generate.spec.ts:data-test="rule
web/src/__tests__/segment-generate.spec.ts:data-test="provenance
web/src/__tests__/segment-generate.spec.ts:data-test="warning-UNMAPPED_CRITERIA
web/src/__tests__/segment-generate.spec.ts:data-test="channel-hint
web/src/__tests__/segment-generate.spec.ts:data-test="reach-sms
web/src/__tests__/segment-generate.spec.ts:data-test="generate-segment
web/src/__tests__/segment-generate.spec.ts:data-test="generate-segment
web/src/__tests__/segment-generate.spec.ts:data-test="edit-values
web/src/__tests__/segment-generate.spec.ts:data-test="city-
web/src/__tests__/segment-generate.spec.ts:data-test="window-
web/src/__tests__/segment-generate.spec.ts:data-test="value-form
web/src/__tests__/segment-generate.spec.ts:data-test="segment-error
web/src/__tests__/segment-generate.spec.ts:data-test="window-
web/src/__tests__/segment-generate.spec.ts:data-test="value-form
web/src/__tests__/segment-generate.spec.ts:data-test="provenance
web/src/__tests__/segment-generate.spec.ts:data-test="value-form
web/src/__tests__/segment-generate.spec.ts:data-test="generate-segment
web/src/__tests__/segment-generate.spec.ts:data-test="edit-values
web/src/__tests__/segment-generate.spec.ts:data-test="window-
web/src/__tests__/segment-generate.spec.ts:data-test="value-form
web/src/__tests__/segment-generate.spec.ts:data-test="segment-error
web/src/__tests__/segment-generate.spec.ts:data-test="segment-error
web/src/__tests__/segment-generate.spec.ts:data-test="retry
web/src/__tests__/segment-generate.spec.ts:data-test="provenance
web/src/__tests__/segment-generate.spec.ts:data-test="generate-segment
web/src/__tests__/segment-generate.spec.ts:data-test="edit-values
web/src/__tests__/segment-generate.spec.ts:data-test="window-
web/src/__tests__/segment-generate.spec.ts:data-test="value-form
web/src/__tests__/segment-generate.spec.ts:data-test="window-
web/src/__tests__/segment-generate.spec.ts:data-test="segment-error
web/src/__tests__/segment-generate.spec.ts:data-test="retry
web/src/__tests__/segment-generate.spec.ts:data-test="segment-error
web/src/__tests__/segment-generate.spec.ts:data-test="cancel-values
web/src/__tests__/segment-generate.spec.ts:data-test="segment-error
web/src/__tests__/segment-generate.spec.ts:data-test="value-form
web/src/__tests__/segment-generate.spec.ts:data-test="segment-error
web/src/__tests__/segment-generate.spec.ts:data-test="retry
web/src/__tests__/segment-generate.spec.ts:data-test="segment-error
web/src/__tests__/segment-generate.spec.ts:data-test="segment-error
web/src/__tests__/segment-generate.spec.ts:data-test="retry
web/src/__tests__/segment-generate.spec.ts:data-test="value-form
web/src/__tests__/segment-generate.spec.ts:data-test="rule
web/src/__tests__/segment-generate.spec.ts:data-test="generating-elsewhere
web/src/__tests__/segment-generate.spec.ts:data-test="generate-segment
web/src/__tests__/segment-generate.spec.ts:data-test="refresh-generation
web/src/__tests__/segment-generate.spec.ts:data-test="generating-elsewhere
web/src/__tests__/segment-generate.spec.ts:data-test="generating-elsewhere
web/src/__tests__/segment-generate.spec.ts:data-test="generate-segment
web/src/__tests__/send-flow.spec.ts:data-test="approve
web/src/__tests__/send-flow.spec.ts:data-test="ack-BROAD_AUDIENCE
web/src/__tests__/send-flow.spec.ts:data-test="ack-PERCENT_NOT_IN_BRIEF
web/src/__tests__/send-flow.spec.ts:data-test="approval-note
web/src/__tests__/send-flow.spec.ts:data-test="approved
web/src/__tests__/send-flow.spec.ts:data-test="blockers
web/src/__tests__/send-flow.spec.ts:data-test="approve
web/src/__tests__/send-flow.spec.ts:data-test="approve
web/src/__tests__/send-flow.spec.ts:data-test="approval
web/src/__tests__/send-flow.spec.ts:data-test="approve
web/src/__tests__/send-flow.spec.ts:data-test="approve
web/src/__tests__/send-flow.spec.ts:data-test="ack-BROAD_AUDIENCE
web/src/__tests__/send-flow.spec.ts:data-test="ack-PERCENT_NOT_IN_BRIEF
web/src/__tests__/send-flow.spec.ts:data-test="approval-note
web/src/__tests__/send-flow.spec.ts:data-test="note-count
web/src/__tests__/send-flow.spec.ts:data-test="note-count
web/src/__tests__/send-flow.spec.ts:data-test="approved
web/src/__tests__/send-flow.spec.ts:data-test="open-send
web/src/__tests__/send-flow.spec.ts:data-test="send-dialog
web/src/__tests__/send-flow.spec.ts:data-test="confirm-send
web/src/__tests__/send-flow.spec.ts:data-test="dashboard
web/src/__tests__/send-flow.spec.ts:data-test="open-send
web/src/__tests__/send-flow.spec.ts:data-test="confirm-send
web/src/__tests__/send-flow.spec.ts:data-test="send-dialog
web/src/__tests__/send-flow.spec.ts:data-test="confirm-send
web/src/__tests__/send-flow.spec.ts:data-test="dashboard
web/src/__tests__/send-flow.spec.ts:data-test="row-sms
web/src/__tests__/send-flow.spec.ts:data-test="dashboard
web/src/__tests__/send-flow.spec.ts:data-test="failure-reasons
web/src/__tests__/send-flow.spec.ts:data-test="connection
web/src/__tests__/send-flow.spec.ts:data-test="finished
web/src/__tests__/send-flow.spec.ts:data-test="channel-sms
web/src/__tests__/send-flow.spec.ts:data-test="rate-line
web/src/__tests__/send-flow.spec.ts:data-test="rate-limit
web/src/__tests__/send-flow.spec.ts:data-test="sent-total
web/src/__tests__/send-flow.spec.ts:data-test="dashboard
web/src/__tests__/send-flow.spec.ts:data-test="setup
web/src/__tests__/send-flow.spec.ts:data-test="setup
web/src/__tests__/send-flow.spec.ts:data-test="expanding
web/src/__tests__/send-flow.spec.ts:data-test="row-sms
web/src/__tests__/send-flow.spec.ts:data-test="progress
web/src/__tests__/send-flow.spec.ts:data-test="expanding
web/src/__tests__/send-flow.spec.ts:data-test="row-sms
web/src/__tests__/ui-gaps.spec.ts:data-test="counter
web/src/__tests__/ui-gaps.spec.ts:data-test="brief-error
web/src/__tests__/ui-gaps.spec.ts:data-test="create
web/src/__tests__/ui-gaps.spec.ts:data-test="brief-error
web/src/__tests__/ui-gaps.spec.ts:data-test="error
web/src/__tests__/ui-gaps.spec.ts:data-test="create
web/src/__tests__/ui-gaps.spec.ts:data-test="error
web/src/__tests__/ui-gaps.spec.ts:data-test="retry
web/src/__tests__/ui-gaps.spec.ts:data-test="meta-error
web/src/__tests__/ui-gaps.spec.ts:data-test="meta-error
web/src/__tests__/ui-gaps.spec.ts:data-test="retry
web/src/__tests__/ui-gaps.spec.ts:data-test="meta-error
web/src/__tests__/ui-gaps.spec.ts:data-test="reach-sms
web/src/__tests__/ui-gaps.spec.ts:data-test="reach-email
web/src/__tests__/ui-gaps.spec.ts:data-test="channel-email
web/src/__tests__/ui-gaps.spec.ts:data-test="reach-email
web/src/__tests__/ui-gaps.spec.ts:data-test="channel-email
web/src/__tests__/ui-gaps.spec.ts:data-test="channel-email
web/src/__tests__/ui-gaps.spec.ts:data-test="error
web/src/__tests__/ui-gaps.spec.ts:data-test="error
web/src/__tests__/ui-gaps.spec.ts:data-test="retry
web/src/__tests__/ui-gaps.spec.ts:data-test="generate-segment
web/src/__tests__/ui-gaps.spec.ts:data-test="generate-content
web/src/__tests__/ui-gaps.spec.ts:data-test="segment-error
web/src/__tests__/ui-gaps.spec.ts:data-test="content-error
web/src/__tests__/ui-gaps.spec.ts:data-test="segment-error
web/src/__tests__/ui-gaps.spec.ts:data-test="content-error
web/src/__tests__/ui-gaps.spec.ts:data-test="remaining-sms_text
web/src/__tests__/ui-gaps.spec.ts:data-test="edit-sms_text
web/src/__tests__/ui-gaps.spec.ts:data-test="remaining-sms_text
web/src/__tests__/ui-gaps.spec.ts:data-test="save-content
web/src/__tests__/ui-gaps.spec.ts:data-test="approve
web/src/__tests__/ui-gaps.spec.ts:data-test="unsaved-content
web/src/__tests__/ui-gaps.spec.ts:data-test="edit-sms_text
web/src/__tests__/ui-gaps.spec.ts:data-test="approve
web/src/__tests__/ui-gaps.spec.ts:data-test="content-editor
web/src/__tests__/ui-gaps.spec.ts:data-test="unsaved-content
web/src/__tests__/ui-gaps.spec.ts:data-test="approve
web/src/__tests__/ui-gaps.spec.ts:data-test="open-send
web/src/__tests__/ui-gaps.spec.ts:data-test="edit-sms_text
web/src/__tests__/ui-gaps.spec.ts:data-test="open-send
web/src/__tests__/ui-gaps.spec.ts:data-test="unsaved-content
web/src/__tests__/ui-gaps.spec.ts:data-test="generate-segment
web/src/__tests__/ui-gaps.spec.ts:data-test="generate-segment
web/src/__tests__/ui-gaps.spec.ts:data-test="generate-content
web/src/__tests__/ui-gaps.spec.ts:data-test="draft-sms_text
web/src/__tests__/ui-gaps.spec.ts:data-test="draft-sms_text
web/src/__tests__/ui-gaps.spec.ts:data-test="content-error
```

### Araç çağrısı: SubagentHandback

```
{
 "message": "D29 arayüz yeniden tasarımını (commit'lenmemiş değişiklik) inceledim. Kapsam: 4 backend dosyası, 25 web dosyası, 3 test dosyası ve 1 e2e dosyası; ayrıca bağlam için types.ts, count.ts, router, approve.go ve migration'lar. Testleri ve tarayıcıyı çalıştırmadım; bulguların hepsi kod okumaya dayanıyor. Git diff'i göremediğim için eski bileşenlerle karşılaştırmayı testlerin ve kodun bugünkü hâli üzerinden yaptım.\n\nKritik ve yüksek bulgu yok: 5 orta, 9 düşük.\n\n| # | Önem | Kural | Dosya:satır | Bulgu |\n|---|---|---|---|---|\n| 1 | orta | regresyon / bayat durum | web/src/views/CampaignListView.vue:21-24, 32-48 | Süzgeç değişince sürmekte olan yanıt iptal edilmiyor, `next` sıfırlanmıyor; eski süzgecin sonucu yeni süzgecin altında görünebiliyor |\n| 2 | orta | erişilebilirlik regresyonu | web/src/styles/base.css:103-109 | `input:focus { outline: none }` checkbox'ların klavye odak göstergesini neredeyse görünmez yapıyor |\n| 3 | orta | regresyon (R20a) | web/src/components/SendDashboard.vue:210-269, 310 | Varsayılan görünümde kanal başına \"atlandı\", \"işleniyor\" ayrımı, toplam ve gönderildi/sn yok; hepsi katlanmış tabloda |\n| 4 | orta | 7 (eksik / zayıf test) | backend/internal/api/api_test.go:402-405 | `status=draft&limit=1` assert'i süzgeç olmadan da geçer; süzgeç ile imlecin birlikte kullanımı (`$3, $4`) test edilmiyor |\n| 5 | orta | 1, 7 (eksik test) | web/src/__tests__/redesign.spec.ts:70-77 | `campaignTitle` testinde emoji, NFD girdi ya da kesme sınırında iki birimlik karakter vektörü yok |\n| 6 | düşük | data-test çakışması | SendDashboard.vue:214, ChannelToggles.vue:28 | Gönderimden sonra aynı sayfada iki `data-test=\"channel-sms\"` / `channel-email` var |\n| 7 | düşük | 7 (zayıf assert) | AudienceCounts.vue:40; e2e/sample-brief.e2e.ts:44-45; redesign.spec.ts:122-123 | \"192 kişiye gidecek\" artık yalnızca görünmeyen bir span'de; görünen sayı (`.v`) hiçbir testte doğrulanmıyor |\n| 8 | düşük | 7 (zayıf assert) | web/src/__tests__/send-flow.spec.ts:327 | Grafik testi yalnızca `d` niteliğinin `M` ile başladığını kontrol ediyor |\n| 9 | düşük | gezinme | StepRail.vue:48; CampaignView.vue:146-149, 234-237; CampaignSummary.vue:84-88 | Ölü bağlantılar: `#step-send` gönderimden önce, `#step-approval` sonra yok. \"Onaya geç\" engel varken de tıklanabiliyor |\n| 10 | düşük | 1 / önizleme tutarlılığı | web/src/components/LiveDraft.vue:11, 19 | Değişken deseni JS'in `\\s`'ini kullanıyor ve adlar sabit; backend'in deseninden ve `env.variables`'tan ayrışıyor |\n| 11 | düşük | uç durum | web/src/text/title.ts:10-16 | Brief \"1. ...\" ile başlarsa başlık \"1\" oluyor; kelime kesmede yalnızca ASCII boşluğa bakılıyor |\n| 12 | düşük | erişilebilirlik | RuleList.vue:26-27; CampaignListView.vue:181-184; CampaignSummary.vue:144-147 | `list-style: none`, Safari/VoiceOver'da liste anlamını kaldırıyor; RuleList'teki \"still a list for screen readers\" yorumu bu yüzden doğru değil |\n| 13 | düşük | erişilebilirlik | NewCampaignView.vue:99-102; SendDashboard.vue:190-195 | role'süz `div` üzerindeki `aria-label` okunmaz; görünmeyen `<progress>`'in adı yok |\n| 14 | düşük | görünüm | SendDashboard.vue:57-59 | Grafik 1,15 × sınırda kırpılıyor; sınırı çok aşan bir değer düz çizgi görünür |\n\n**Bulguların ayrıntısı**\n\n- **#1, CampaignListView.vue:21-24, 32-48:**\n  - `pick()` her tıklamada `load()` başlatıyor. Süren istek iptal edilmiyor, istek sırası (sıra numarası ya da AbortController) tutulmuyor. Filtre düğmeleri `loading` sırasında da açık.\n  - Senaryo 1: \"Taslak\"a, hemen ardından \"Tamamlandı\"ya tıklanır; taslak yanıtı geç gelir. `items` taslaklarla dolar, oysa `aria-pressed` \"Tamamlandı\"da kalır.\n  - Senaryo 2: \"Daha fazla göster\" sürerken süzgeç değişir. Eski süzgecin sayfası yeni listenin sonuna eklenir (`more ? [...items, ...page.items]`), `next` da eski süzgecin imleci olur.\n  - Senaryo 3: Süzgeç isteği hata verirse eski süzgecin satırları ve eski `next` ekranda kalır. \"Daha fazla\" bu durumda yeni `status` ile eski imleci birlikte gönderir.\n  - D29'un \"her sayfa yalnızca o durumu taşır\" vaadi istemci tarafında bozuluyor.\n  - Düzeltme yönü: süzgeç değişince listeyi ve imleci sıfırlayın, yalnızca en son isteğin yanıtını yazın.\n- **#2, base.css:103-109:**\n  - `input:focus` (özgüllük 0,1,1), `:focus-visible` outline'ını (0,1,0) eziyor; odakta `outline: none` kalıyor.\n  - Metin alanlarında kenar rengi değiştiği için sorun yok. Native checkbox'ta ise border uygulanmıyor ve tek gösterge açık temada beyaz üstündeki `#e2f1f1` gölge; kontrast yaklaşık 1,1:1.\n  - Etkilenen yerler: kanal seçimi, uyarı kabul kutuları (`ack-*`), şehir kutuları. Klavyeyle onay veren biri hangi uyarıda olduğunu göremez (WCAG 2.4.7).\n  - Düzeltme yönü: outline'ı checkbox ve radio için koruyun ya da `:focus-visible`'ı daha özgül yazın.\n- **#3, SendDashboard.vue:210-269, 310:**\n  - R20a kanal başına toplam, kuyrukta, gönderiliyor, gönderildi, başarısız, atlandı, yeniden denenecek ve hız ister.\n  - Kartlarda ise yalnızca dört kutu var: Gönderildi, Sırada (pending + in_flight birleşik), Tekrar, Başarısız. Kanal başına \"Atlandı\", toplam ve gönderildi/sn yalnızca `<details>` içindeki, varsayılanı kapalı tabloda.\n  - Senaryo: izni gönderim sırasında kalkan 15 SMS alıcısı. Kanal kartında görünmez; yalnızca \"Atlananlar\" çipindeki kampanya toplamı ve kapalı tablo bunu söyler.\n  - D29 bunu kabul etmiş (\"ayrıntılı tablo katlanmış olarak kalır\"), ama R20a'nın \"gösterilir\" ölçütüne karşı zayıf.\n  - Düzeltme yönü: karta \"Atlandı\" kutusu ekleyin ya da R20a'nın bu yorumunu D29'un \"Bedel\" maddesine yazın.\n- **#4, api_test.go:402-405:**\n  - Taslak en son oluşturulan kampanya. `limit=1` süzgeç olmadan da onu döndürür; ikinci assert süzgeci ayırt etmiyor.\n  - Süzgeç ile imlecin birlikte kullanımı hiç sınanmıyor. Bu dal `repo.go:426-427`'de `$3, $4` ile ayrı bir SQL üretiyor. SQL'in kendisi parametreli ve doğru görünüyor.\n  - Düzeltme yönü: iki taslak ve araya giren bir onaylı kampanyayla `status=draft&limit=1` sayfalamasını, ikinci sayfanın onaylıyı atladığını da doğrulayarak sınayın.\n- **#5, redesign.spec.ts:70-77:**\n  - `title.ts` doğru: rune dizisiyle sayıyor, kesmeyi boşlukta yapıyor.\n  - Ama test yalnızca ASCII/Türkçe tek birimli metinle koşuyor. 79. kod noktasında emoji olan, 🇹🇷 içeren ya da NFD gelen bir brief için vektör yok; ileride biri `.slice(0, 79)`'a dönerse hiçbir test kırılmaz.\n  - Düzeltme yönü: `text-vectors.json`'dan astral karakterli bir vektörle başlığın ≤ 80 kod noktası olduğunu ve vekil çiftin bölünmediğini sınayın.\n- **#6, SendDashboard.vue:214 / ChannelToggles.vue:28:**\n  - Gönderim başlayınca dashboard kartı ve katlı kurulumdaki kanal checkbox'ı aynı `data-test`'i taşıyor.\n  - `send-flow.spec.ts:324` yalnızca belge sırası sayesinde kartı buluyor. Toggle'ı arayan bir test ise kartı alır.\n  - Düzeltme yönü: kartı `channel-card-<ch>` gibi ayrı bir kancaya taşıyın.\n- **#7, AudienceCounts.vue:40:**\n  - Testler ve e2e, kullanıcının görmediği bir cümleyi doğruluyor. Görünen huni sayısı (`.v`, `fmt.format(counts[ch].reachable)`) bozulsa ya da yanlış kanala bağlansa testler geçer. Ayrıca ekran okuyucu sayıyı iki kez okur.\n  - Düzeltme yönü: görünen `.v` değerini de assert edin ya da görünen değerin yanına `aria-hidden` koyun.\n- **#8, send-flow.spec.ts:327:**\n  - \"rate over time\" testinde iki anlık görüntü gönderiliyor, ama noktaların sayısı ve y değerinin sınır çizgisine göre konumu kontrol edilmiyor.\n  - Düzeltme yönü: iki farklı `requests_per_s` ile yoldaki nokta sayısını ve sırasını doğrulayın.\n- **#9, StepRail.vue:48:**\n  - Gönderimden önce \"Gönderim\" adımı `#step-send`'e gidiyor, ama bu id yalnızca `started` iken var. Gönderimden sonra \"Onay\" adımı `#step-approval`'a gidiyor, ama ApprovalPanel artık render edilmiyor. İki bağlantı da sessizce hiçbir yere gitmiyor.\n  - Gönderimden sonra Brief, Kitle ve İçerik kapalı `<details>` içinde. Bağlantının detayı açıp açmadığı tarayıcıya göre değişir (aşağıda).\n  - `CampaignSummary.vue:86`: `.off` yalnızca görünüm; engel varken de bağlantı çalışıyor ve `aria-disabled` yok.\n  - Düzeltme yönü: hedefi olmayan adımı bağlantı olmaktan çıkarın, `.off` için `aria-disabled` ekleyin.\n- **#10, LiveDraft.vue:11, 19:**\n  - Desen `\\{\\{\\s*(first_name|last_name|city)\\s*\\}\\}`. JS'in `\\s`'i U+00A0 ve U+FEFF'yi de kapsıyor; backend'in deseni (`count.ts:78`) yalnızca `[\\t\\n\\f\\r ]`.\n  - Örnek: `{{<U+00A0>first_name}}` önizlemede \"Ad\" çipi olarak görünür, sunucu ise bilinmeyen değişken sayar.\n  - Adlar `env.variables` yerine sabit yazılmış.\n  - Düzeltme yönü: `count.ts`'teki `placeholder` desenini ve `env.variables`'ı kullanın.\n- **#11, title.ts:10-16:**\n  - `[.!?](\\s|$)` ilk eşleşmede kesiyor. \"1. Son 30 gün...\" başlığı \"1\" olur; \". Herkese...\" boş bir h1 ve boş adlı liste bağlantısı üretir.\n  - `lastIndexOf(' ')` satır sonu ya da NBSP'yi görmüyor. `space > 20` karşılaştırması UTF-16 indeksiyle yapılıyor; bölme boşlukta olduğu için güvenli, ama birim tutarsız.\n  - Düzeltme yönü: boş ya da çok kısa ilk cümlede brief'in başına dönün.\n- **#12:** `role=\"list\"` eklenmeli ya da yorum düzeltilmeli.\n- **#13:**\n  - `NewCampaignView.vue:99-102`: örneklerin kapsayıcısına `role=\"group\"` gerekiyor.\n  - `SendDashboard.vue:190-195`: görünmeyen `<progress>`'e `aria-label` gerekiyor (örneğin \"Gönderim ilerlemesi\").\n- **#14, SendDashboard.vue:57-59:**\n  - Sınırın 1,15 katının üstündeki değerler grafiğin tepesinde düz çizgi olarak görünüyor; gerçek değeri yalnızca \"tepe\" metni söylüyor.\n  - Bu bir ihlali görsel olarak küçültür.\n  - Düzeltme yönü: ölçeği `max(limit*1.15, peak)` yapın.\n\n**Kural bazında durum**\n\n1. **Rune ile sayım: temiz, test eksik (#5).**\n   - `title.ts` ve `StepRail.vue:34` rune dizisiyle sayıyor; brief backend'de zaten NFC ve kırpılmış olarak saklanıyor (`service.go:375`).\n   - `web/src` içinde (testler hariç) `toLowerCase`, `toUpperCase` ya da `.trim()` yok. `.length`'in kalan kullanımları dizi uzunluğu ya da UTF-16 regex indeksi; sayıma girmiyor.\n   - `text-transform: uppercase`, `index.html`'deki `lang=\"tr\"` ile doğru çalışıyor.\n2. **Parametreli SQL: temiz.**\n   - `repo.go:422-431`: `status` değeri `$2` ile bağlanıyor, imleç `$3/$4`; SQL metnine giren tek şey sabit `where` parçaları.\n   - `service.go:319` değeri `Statuses` beyaz listesiyle doğruluyor ve 422 `VALIDATION_FAILED` (`/status`) döndürüyor. Sütun `text` (00003), dolayısıyla tip çıkarımında sorun yok.\n   - `docs/api.md:72-74` güncel.\n3. **LLM çıktısı ve escape: temiz.**\n   - `web/src` içinde `v-html`, `innerHTML` ya da `insertAdjacentHTML` yok.\n   - LiveDraft, CampaignSummary, StepRail ve liste başlığı yalnızca interpolasyon kullanıyor. `campaign-list.spec.ts:38-44` markup'lı brief testi hâlâ anlamlı.\n4. **Idempotency ve sürüm kontrolleri: kapsam dışı.** Yeni bir yan etkili POST ya da durum geçişi yok; liste GET. SendDialog, ApprovalPanel ve SchedulePanel'in akışı değişmemiş, yalnızca stil değişmiş.\n5. **Retry-After: kapsam dışı.**\n6. **Loglarda kişisel veri: temiz.** `listCampaigns` log yazmıyor; hata zarfında yalnızca \"unknown status\" ve enum listesi var.\n7. **Testler: bulgu var (#4, #5, #7, #8).**\n   - Koşulsuz `skip` ya da `only` yok. `campaign-list.spec.ts`'teki iki seçici değişikliği gerekçeli ve assert'leri gevşetmiyor.\n   - e2e değişikliği yalnızca ekran görüntüsünden önce sayfanın başına kaydırıyor; `row-total` okuması kapalı `<details>` içinde de `textContent` ile çalışır.\n\nDiğer kontroller:\n- **Türkçe arayüz metni:** temiz. Tek istisna üst bardaki \"Campaign Composer\" marka adı (App.vue:26); ürün adı sayılırsa sorun değil.\n- **Kayıp bilgi:** ApprovalPanel önceden de gönderimden sonra yalnızca başlık gösteriyordu, burada bilgi kaybı yok. Sayıların \"itibarıyla\" tarihi (`as_of`) yalnızca özet sütununda ve o sütun 960 px'in altında gizli; D29'un \"Bedel\" maddesi bunu kapsıyor ama tarihi anmıyor.\n\n**Doğrulanamayanlar**\n\n- Vitest ve e2e'nin yeni arayüzde gerçekten geçtiği.\n- Kapalı `<details>` içindeki bir hedefe `#step-*` bağlantısıyla gidilince detayın açılıp açılmadığı (Chrome açar, Firefox ve Safari'de belirsiz) ve vue-router'ın history modunda düz hash bağlantısını karışıklıksız geçirdiği.\n- Koyu temadaki odak ve renk kontrast oranları.\n- SendDialog'daki `:disabled=\"... || open\"` (SendDialog.vue:44) bu değişiklikte mi eklendi, bilemiyorum. Tıklanan \"Gönder\" düğmesi devre dışı kalınca klavye odağı `body`'ye düşer; olası bir erişilebilirlik sorunu ama regresyon olup olmadığını diff olmadan söyleyemem.\n- Süzgeçli sorgunun (`$2 = '' OR status = $2`) büyük tabloda planı: indeks `(created_at, id)` üzerinde, nadir durumlarda tarama uzayabilir. `make scale-check` ölçmedi."
}
```

#### Araç sonucu

```
{"success":true,"message":"Report delivered to your caller."}
```
