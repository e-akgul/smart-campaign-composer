# Ajan 49: code-reviewer — Review Faz 5 code changes

Başlangıç 2026-12-01 14:39:54 · model claude-opus-5-5 · ana oturumdaki çağrı `toolu_01Cu33LRQcHp3Xi5mJcVhLjj`

## Görev · 2026-12-01 14:39:54

Faz 5 kapanış incelemesi. Repo: ~/Desktop/case_study_claude, dal dev/faz-5, son commit 7ebdeb5. Komut çalıştıramazsın; dosyaları oku. Fazın değişen kod dosyaları (faz-4 tag'inden bu yana, 178 dosya):

.github/workflows/ci.yml Makefile backend/Dockerfile backend/Dockerfile.dockerignore backend/cmd/scc/main.go backend/internal/api/api.go backend/internal/api/campaigns.go backend/internal/api/content.go backend/internal/api/gate.go backend/internal/api/ratelimit.go backend/internal/api/respond.go backend/internal/api/schedule.go backend/internal/apperr/apperr.go backend/internal/campaign/approve.go backend/internal/campaign/backoff.go backend/internal/campaign/content.go backend/internal/campaign/content_repo.go backend/internal/campaign/expand.go backend/internal/campaign/generate.go backend/internal/campaign/hook.go backend/internal/campaign/llmcalls.go backend/internal/campaign/repo.go backend/internal/campaign/schedule.go backend/internal/campaign/service.go backend/internal/campaign/state.go backend/internal/config/config.go backend/internal/content/content.go backend/internal/content/facts.go backend/internal/content/message.go backend/internal/content/render.go backend/internal/content/sets.go backend/internal/content/template.go backend/internal/dispatch/clock.go backend/internal/dispatch/dispatcher.go backend/internal/dispatch/enqueue.go backend/internal/dispatch/prepare.go backend/internal/dispatch/queue.go backend/internal/dispatch/ratelimit.go backend/internal/dispatch/results.go backend/internal/jsonx/jsonx.go backend/internal/live/live.go backend/internal/llm/calls.go backend/internal/llm/prompt.go backend/internal/llm/runner.go backend/internal/logx/logx.go backend/internal/metrics/metrics.go backend/internal/migrations/00008_scheduled_send.sql backend/internal/migrations/00009_content_languages.sql backend/internal/migrations/00010_ab_test.sql backend/internal/mockllm/content.go backend/internal/mockllm/mockllm.go backend/internal/mockprovider/mockprovider.go backend/internal/provider/client.go backend/internal/seed/generate.go backend/internal/segment/compile.go backend/internal/segment/validate.go backend/internal/testkit/full.go backend/internal/testkit/metrics.go backend/internal/testkit/proxy.go backend/internal/testkit/send.go backend/internal/testkit/send_check.sql backend/internal/testkit/sendcheck.go backend/internal/testkit/stack.go backend/internal/worker/run.go backend/internal/worker/worker.go compose.yaml scripts/api-smoke.sh scripts/chaos.sh scripts/e2e.sh scripts/image-scan.sh scripts/scale-check.sh scripts/send-check.sh scripts/smoke-live.sh scripts/smoke.sh scripts/verify.sh web/Dockerfile web/e2e/Dockerfile web/e2e/playwright.config.ts web/e2e/sample-brief.e2e.ts web/nginx/nginx.conf web/src/App.vue web/src/api/client.ts web/src/api/types.ts web/src/components/ABToggle.vue web/src/components/ApprovalPanel.vue web/src/components/AudienceCounts.vue web/src/components/BriefEditor.vue web/src/components/CampaignSummary.vue web/src/components/ChannelToggles.vue web/src/components/CharCounter.vue web/src/components/ContentEditor.vue web/src/components/ContentPanel.vue web/src/components/ContentWarnings.vue web/src/components/ErrorBanner.vue web/src/components/LLMCallsPanel.vue web/src/components/LanguageToggle.vue web/src/components/LiveDraft.vue web/src/components/ProviderBadge.vue web/src/components/RecipientPreview.vue web/src/components/RuleList.vue web/src/components/SchedulePanel.vue web/src/components/SegmentPanel.vue web/src/components/SegmentValueForm.vue web/src/components/SegmentWarnings.vue web/src/components/SendDashboard.vue web/src/components/SendDialog.vue web/src/components/StatusBadge.vue web/src/components/StepRail.vue web/src/i18n/errors.ts web/src/i18n/tr.ts web/src/main.ts web/src/stores/campaign.ts web/src/text/title.ts web/src/views/CampaignListView.vue web/src/views/CampaignView.vue web/src/views/NewCampaignView.vue
Test dosyaları (kural 7 için): backend/internal/**/_test.go ve web/src/__tests__/*.spec.ts içindeki fazda değişenler (api, campaign, content, dispatch, live, llm, logx, mockprovider, policy, provider, segment, testkit, worker, e2e paketleri; audit, languages, schedule, send-flow, redesign, ui-gaps, llm-calls, errors, font, app, campaign-list, content-stream, segment-generate spec'leri).

Faz boyunca her kilometre taşı ayrı ayrı incelendi; o incelemelerde kullanıcının bilerek açık bıraktığı bulgular DECISIONS.md'de (D31'in "Kod incelemesi" paragrafı, D29, D30) ve docs/requirements.md'de değil, plan kaydında var. Bunları yeniden bulursan "bilinen" diye işaretle, yeni bulguları ayrı tut. Özellikle fazın parçaları arasındaki etkileşimlere bak: zamanlanmış gönderim (D28) × metin setleri ve A/B (D30) × asenkron genişletme ve backoff (D24, D31) × hız sınırı ve ortak saat (D2) × canlı durum (D7) × arayüzün kaydedilmemiş düzenleme ve 409 korumaları (D29, D31). Projenin yedi maddelik listesini uygula; bulguları önem sırasıyla dosya:satır ve somut bir hata senaryosuyla raporla. Dosya değiştirme.

## Görev · 2026-12-01 14:39:54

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

## Ajan · 2026-12-01 14:39:55

Önce kararları ve gereksinimleri okuyacağım, ardından dosyalara geçeceğim.

### Araç çağrısı: Grep

```
{
 "pattern": "^## D(2|7|24|28|29|30|31)\\b",
 "path": "~/Desktop/case_study_claude/DECISIONS.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
100:## D2 — Kanal başına global 100/sn (birden çok worker olsa bile)
310:## D7 — Canlı güncelleme
868:## D24 — Gönderim hattı, dashboard'daki iki hız ve iki kontrol
974:## D28 — Zamanlanmış gönderim (bonus)
999:## D29 — Arayüz düzeni ve görsel sistem
1031:## D30 — Metin setleri: kullanıcının diline göre içerik ve A/B varyantları (bonus, R54, R53)
1155:## D31 — Akış denetimi: takılma, veri kaybı ve canlı durum
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 974,
 "limit": 300
}
```

#### Araç sonucu

```
974	## D28 — Zamanlanmış gönderim (bonus)
975	
976	- **Bağlam:** Kullanıcının seçtiği tek bonus: pazarlamacı onaylı bir kampanyayı hemen göndermek yerine ileri bir tarih ve saate planlar, saat gelene kadar iptal edebilir. Beklentiler: kitle gönderim başladığı anda belirlenir (örnek brief'teki "son 30 gün" arada alışveriş yapana hatırlatma göndermemeli); plan veritabanında durur ve sistem kapalıyken saat geçerse açılınca başlar, gecikme ekranda görünür; iki worker'la yalnızca bir kez başlar, iptal ile başlama aynı ana denk gelirse yalnızca biri olur; hız sınırı, çift gönderim yasağı ve gönderim anındaki izin kontrolü aynen geçerlidir; planlanmış kampanya düzenlenemez; geçmiş saat seçilemez; saatler İstanbul saatiyle gösterilir.
977	- **Karar ve alternatifler:**
978	
979	| Konu | Karar | Alternatif | Neden |
980	|---|---|---|---|
981	| Model | Yeni durum `scheduled` ve `campaigns`'te `send_at`, `schedule_estimate`, `schedule_failure` (00008). Geçişler durum tablosunda: `approved → scheduled` (planla), `scheduled → approved` (iptal ya da başlarken kitle boş), `scheduled → sending` (worker) | Ayrı bir `schedules` tablosu; harici zamanlayıcı (cron, kuyruk) | Plan kampanyanın bir hâlidir: durum makinesi ve CAS onu da korur (D8); ayrı tablo ya da zamanlayıcı ikinci bir doğruluk kaynağı olurdu |
982	| Kitle | Planlarken o anki ulaşılabilir kitle yalnızca tahmin olarak saklanır ve gösterilir; başlarken Gönder'in aynısı yapılır: o anın kitlesi dondurulur (`as_of` = başlama anı) | Planlarken dondurmak | "Son 30 günde satın alma yok" kuralı başlama anında ölçülmeli; arada satın alan ya da izni kalkan kişiye gitmez (Y5, R6c) |
983	| Başlatma | Worker her saniye, zamanı gelmiş planları tek tek ve her birini tek transaction'da başlatır: satır `SELECT … WHERE status = 'scheduled' AND send_at <= app_now() FOR UPDATE` ile kilitlenir, kitle `as_of` = başlama anıyla dondurulur, ardından durum CAS'ı (`sending` ya da kitle boşsa `approved`) aynı transaction'da yazılır. Bir planın hatası diğerlerini bekletmez; hata kampanya kimliğiyle loglanır | api'de zamanlayıcı | api'ler yatayda çoğalabilir, istek dışında iş yapmaz; worker zaten finalizer'ı aynı döngüde koşar. Satır kilidi ve durum koşulu sayesinde iki worker ve iptal arasında yalnızca biri geçer |
984	| Gecikme | `send_at` başladıktan sonra da durur; gecikme `send_started_at − send_at`'tir ve dashboard gösterir | Ayrı "gecikti" alanı | İki zaman damgası yeter; sistem kapalıyken geçen plan açılınca başlar |
985	| Boş kitle | Başlama anında ulaşılabilir kimse yoksa gönderim başlamaz; kampanya `approved`'a döner ve `schedule_failure = audience_empty` | Boş gönderim | R4e: kimsesiz gönderim olmaz; aynı plan her saniye yeniden denenmez |
986	| Düzenleme | `scheduled`'da düzenleme, üretim, onay ve gönder 409 `CAMPAIGN_SCHEDULED`; önce plan iptal edilir | Planı otomatik iptal eden düzenleme | Plan, onaylanan içeriğe ve kitle kuralına dayanır; sessizce değişmemeli |
987	| Zaman | `send_at` RFC 3339, saat farkıyla; en az 1 dk, en fazla 30 gün ileride (DB saatine göre: `SEND_AT_IN_PAST`, `SEND_AT_TOO_FAR`). Arayüz İstanbul saatini gösterir ve alır (UTC+3; 2016'dan beri yaz saati yok) | Tarayıcının saat dilimi | Pazarlamacı nerede olursa olsun gönderim İstanbul saatine göre planlanır |
988	| Sürüm | Planlama ve iptal sürümü artırmaz; durumu CAS'la değiştirir. İptal, görülen planın anını da taşır (`DELETE` gövdesinde `send_at`; CAS'ta `send_at = $`): başka sekmede sonradan yapılan plan eski sekmeden iptal edilemez (`VERSION_CONFLICT`). An bu yüzden saniyeye kırpılarak saklanır | Sürümü artırmak (onayı ve `approved_version`'ı da kaydırırdı) | Onay bir sürümü kilitler; plan içeriği değiştirmez. Eski sekmenin isteği durum koşulunda, `If-Match`'te ya da anda reddedilir |
989	| Üretim | Üretim kirası varken planlama 409 `GENERATION_IN_PROGRESS`; arayüz planlamayı kapatır | Planlayıp üretimi beklemek | Üretimin sonucu onayı kaldırır; plan ona dayanamaz (Gönder'deki kuralın aynısı) |
990	| İz | Başlayamayan planın `send_at` ve `schedule_failure`'ı, düzenleme ve hemen gönderimde silinir | Kalması | Dashboard'da sahte gecikme ve eski bir "başlayamadı" notu görünmez |
991	
992	- **Kanıt:** API testleri (`internal/api/schedule_test.go`): planlama, tahmin ve listedeki an; geçmiş ve uzak an; planlıyken düzenleme ve gönder reddi, iptalden sonra düzenleme; arada satın alanın başlarken kitleden çıkması; kapalıyken geçen planın gecikmeyle başlaması; sekiz eşzamanlı başlatmada tek başlama; iptal ile başlamanın yarışında tek kazanan (6 tur); kimse kalmayınca başlamama ve dondurulmuş liste kalmaması; başlayamayan planın izinin silinmesi; eski sekmeden iptalin yeni planı silmemesi; üretim sürerken planlamanın reddi; bozuk bir planın diğerini bekletmemesi; aynı isteğin tekrarı ve planlıyken bütün değişikliklerin `CAMPAIGN_SCHEDULED` alması. Worker testi (`TestWorkersStartAScheduledCampaignOnce`): iki worker, tek başlama, send-check temiz. Arayüz testleri (`schedule.spec.ts`): İstanbul saati, geçmiş saatin reddi, tahmin, iptal, düzenleme kilidi, başlayamama nedeni, dashboard'daki gecikme, listedeki durum ve an; iptalin anı ve aynı anahtarla tekrarı, çakışmada planın yeniden okunması, zamanı gelen planın sayfada gönderime geçmesi, formun en erken anının güncel kalması, üretim sürerken planlamanın kapalı olması, onay zamanının İstanbul saatiyle gösterimi.
993	- **Bedel:** Plan saniyelik çözünürlükle başlar (worker döngüsü 1 sn). Plan sırasında kampanya düzenlenemez. Tahmin planlandığı anın sayısıdır; gerçek kitle başlarken değişebilir.
994	- **İlgili:** R4e, R6c, R14a, R15, R16, Y5; D8, D13, D24.
995	- **Durum:** Kabul (2026-12-01; kullanıcının seçtiği bonus).
996	
997	---
998	
999	## D29 — Arayüz düzeni ve görsel sistem
1000	
1001	- **Bağlam:** Faz 5'in sonunda arayüz işlevsel ama zayıftı: tek uzun sayfa, adım duygusu yok, bütün düğmeler aynı koyu gri, kitle ve gönderim sayıları madde listelerinde kayboluyor, gönderimden sonra gri düzenleyiciler dashboard'un üstünde kalıyor, dashboard on sütunlu bir tablo. Kullanıcı önce tıklanabilir bir taslak (mockup) gördü ve yönü onayladı.
1002	- **Karar ve alternatifler:**
1003	
1004	| Konu | Karar | Alternatif | Neden |
1005	|---|---|---|---|
1006	| Kapsam | Akış ve görsel sistem birlikte: adım çubuğu, iki sütunlu kampanya sayfası, kitle hunisi, yazarken önizleme, yeni dashboard, liste süzgeci, örnek brief'ler | Yalnızca cila (renk, düğme hiyerarşisi, dashboard'u üste almak) | Sorun görünüşten çok akıştı: pazarlamacı nerede olduğunu ve ne gideceğini görmüyordu. Kullanıcının seçimi |
1007	| Adımlar | Brief → Kitle → İçerik → Onay → Gönderim; her adımın durumu (bitti, sıradaki, açık, kilitli) yalnızca kampanyadan türetilir, panele bağlantıdır | Sihirbaz (adım adım ayrı ekranlar) | Sihirbaz geri dönüp düzeltmeyi zorlaştırır; tek sayfa her şeyi gösterir, çubuk yeri söyler |
1008	| Başlık | Kampanyanın adı yok; sayfa brief'in ilk cümlesiyle, en çok 80 kod noktası, kelimede kesilerek başlar (`campaignTitle`) | Ad alanı eklemek | Veri modeli ve API değişmez; ad ileride eklenebilir |
1009	| Özet sütunu | Sağda yapışkan: gidecek kişi sayıları, toplam mesaj ve sunucunun hazır olma (readiness) engelleri; 960 px altında gizlenir, yerine adım çubuğunun altında tek satırlık "Sıradaki adım" çıkar (kişi sayıları hunide) | Özeti üstte tekrar etmek | Ne gideceği her an görünür; eylemler kendi adımında kalır |
1010	| Önizleme | Düzenleyicinin yanında yazarken güncellenen SMS balonu ve e-posta kartı; değişkenler adlarıyla çip olarak (Ad, Soyad, Şehir). Gerçek alıcıyla render sunucunun önizlemesinde kalır | Değişkenleri örnek bir adla doldurmak | Örnek ad, uydurma bir alıcı gösterir; sayaçlar zaten en uzun değeri ölçer. Hepsi metin olarak basılır (R30b) |
1011	| Gönderimden sonra | Dashboard sayfanın başına geçer; brief, kitle ve içerik katlanmış bir "Kurulum" bölümüne girer | Sırayı korumak | Gönderim başladıktan sonra düzenlenemeyen şeyler ekranın çoğunu kaplıyordu |
1012	| Dashboard | Toplam gönderilen ve ilerleme, durum çubuğu (gönderildi, atlandı, tekrar, başarısız), kanal başına kart ve sınır çizgisiyle saniyelik istek grafiği, sorunlar çip olarak; ayrıntılı tablo katlanmış olarak kalır | Yalnızca tablo | Hız sınırı case'in kesin kuralı; grafik onu sınırla yan yana gösterir. Tablo R20c'nin toplam tutarlılığı ve testler için durur |
1013	| Görsel sistem | `web/src/styles/base.css`: renk belirteçleri (açık ve koyu tema, `prefers-color-scheme`), anlamlı renkler (iyi, uyarı, hata) vurgu renginden ayrı, kanal renkleri; düğmeler varsayılan ikincil, adımın ana eylemi `primary`. Bileşenlerde sabit renk yok | Bir bileşen kütüphanesi (Vuetify, PrimeVue) | Bağımlılık ve imaj büyümez; mevcut testlerin `data-test` kancaları değişmez |
1014	| Liste | Durum süzgeci sunucuda (`GET /api/campaigns?status=`); arama yok | İstemcide süzmek; brief içinde arama | İstemcide süzmek yalnızca yüklenen sayfayı süzer. Arama SQL'de Türkçe büyük/küçük harf katlama gerektirir (`ILIKE` İ/ı'yı yanlış katlar); kapsam dışı bırakıldı |
1015	
1016	| Yazı tipi | Inter, `latin-ext` alt kümesiyle paket olarak (`@fontsource/inter`) ve yığının başında | Sistem yazı tipi | Sistem yazı tipinde ş, ğ, ı, İ yoksa bu harfler başka bir yazı tipinden çizilip kalın ve kayık görünüyordu (Linux'ta, README ekran görüntülerinde görüldü). Dosyalar derlemeye girer; çalışırken dışarıya istek yok |
1017	| Sıradaki adım | Özet sütunu adımları bir yapılacaklar listesi olarak gösterir ve tek bir "Sıradaki adım" bağlantısı verir (Kitleyi çıkar, İçeriği üret, Onayla: önce N uyarıyı kabul edin, Gönderin ya da planlayın). Model çalışırken "bekleyin" der | Sunucunun engel metinlerini olduğu gibi göstermek | İlk kez gelen biri ne yapacağını tek yerden görür; engel metinleri onay paneli için yazılmıştı |
1018	| Dil | Kullanıcıya teknik terim gösterilmez: "UCS-2, 2 parça" yerine "Türkçe harf içerdiği için operatörde 2 parça olarak gider"; `{{first_name}}` yazmak yerine "+ Ad" düğmesi; "Mock LLM" yerine "Deneme modeli"; modelin açıklaması "Modelin açıklaması:" diye ayrılır | Terimleri bırakmak | Pazarlamacı için yazıldı; teknik ayrıntı "Model kayıtları" panelinde kalır |
1019	| Bekleme ve hata | Model beklenirken dönen simge ve süre; içerik akarken taslak, düzenleyiciyle aynı SMS balonu ve e-posta kartında yazılır (sonuç gelince yerleşim kaymaz); "yorumlanamadı" hatası brief'i açan bir düğme verir; içerik hatasında elle yazma yolu söylenir; onay engelleri hata kırmızısıyla değil yapılacaklar listesi olarak | Yalnızca hata kutusu | Kullanıcı ne olduğunu ve ne yapacağını görür |
1020	| Plan | Planlanmış kampanyanın üst şeridi gönderim saatini ve "Planı iptal et" düğmesini taşır; adım çubuğu da saati gösterir | Saati yalnızca onay panelinde göstermek | Kilit, nedeni ve çıkış yolu aynı yerde |
1021	| Liste | Satırlar sütunlara hizalı (başlık, durum, kanal, zaman); başlığın altında brief'in kalanı (aynı başlıklı kampanyalar ayırt edilir); zaman oluşturulma anı, kısa biçimde ("Bugün 14:08"), sıralamayla aynı; süzgeç değişince yalnızca son isteğin yanıtı yazılır | Güncelleme anı | Sıra oluşturulma anına göre; güncelleme anı listeyi karışık gösteriyordu |
1022	
1023	- **Revizyon (2026-12-01, ikinci geçiş):** Ana akış tarayıcıda baştan sona ve hata senaryolarıyla (`[mock:uninterpretable]`, `rate_limited`, `stream_error`, `slow_stream`, `wrong_discount`) dolaşıldı. Yukarıdaki son altı satır bu geçişin kararlarıdır. code-reviewer'ın D29 bulgularından kullanıcının seçtikleri de düzeltildi: süzgeç yarışı, işaret kutularında klavye odağı, hedefi olmayan adım bağlantıları, kanal kartında "Atlandı", sınırı aşan değerin grafikte kırpılmaması, ayrı test kancası, önizlemede sunucunun değişken deseni, "1." ile başlayan brief'in başlığı, liste rolleri ve okunmayan etiketler.
1024	- **Kanıt:** `redesign.spec.ts` (başlık ve kod noktası vektörleri, adım çubuğu, özet ve sıradaki adım, huni, yazarken önizleme, liste süzgeci ve yarışı, liste satırı, plan şeridi, yorumlanamayan brief, örnek brief), `content-stream.spec.ts` (akan taslağın önizleme biçiminde gösterilmesi, SMS notunun sade Türkçesi, kişisel alan düğmesi), `send-flow.spec.ts` (kanal kartı, grafik noktaları, atlananlar, dashboard'un üstte ve kurulumun katlı olması), `font.spec.ts`, `TestListFiltersByStatus` (süzgeç ve imleç birlikte); tarayıcıda 1280 ve 375 px, açık ve koyu tema; `make e2e` yeni arayüzde geçti; README ekran görüntüleri yeniden alındı.
1025	- **Bedel:** Hız grafiği yalnızca sayfa açıkken gelen anlık görüntülerden çizilir; yenileyince baştan başlar. Özet sütunu dar ekranda gösterilmez. Arama yok.
1026	- **İlgili:** R4a, R8d, R10f, R20, R30b, R39; D7, D28.
1027	- **Durum:** Kabul (2026-12-01; kullanıcı taslağı onayladı).
1028	
1029	---
1030	
1031	## D30 — Metin setleri: kullanıcının diline göre içerik ve A/B varyantları (bonus, R54, R53)
1032	
1033	- **Bağlam:** Case'in bonuslarından "Kullanıcının diline göre içerik". Seed'de kullanıcıların yaklaşık %10'unun dili İngilizce (`users.language`; örnek brief'in 291 kişilik kitlesinde 29 kişi). Bugüne kadar herkese tek bir Türkçe metin gidiyordu. Kullanıcı A/B varyantlarını da istedi; ikisi aynı altyapıyı ister: bir kampanyada birden fazla metin seti. Bu karar o altyapıyı ve dili kapsar; A/B ayrı bir taş olarak bunun üstüne gelir.
1034	- **Karar ve alternatifler:**
1035	
1036	| Konu | Karar | Alternatif | Neden |
1037	|---|---|---|---|
1038	| Seçenek | `campaigns.content_languages` (`{tr}` ya da `{tr,en}`; Türkçe her zaman var). Oluştururken ya da PATCH ile; değişiklik düzenlemedir, onayı kaldırır (D8) | Dil başına ayrı kampanya | Tek kampanya, tek onay, tek dashboard; kitle aynı kalır |
1039	| Veri | `content_versions.variants jsonb`: Türkçe dışındaki setler (`{"en": {sms_text, email_subject, email_body}}`); Türkçe set eski sütunlarda. `messages.variant`: mesajın aldığı set. Migration 00009 | Ayrı `content_texts` tablosu | Sürüm satırı bütün setleri birlikte dondurur: onaylanan sürüm onaylanan bütün metinlerdir; eski kampanyalar ve tek setli akış hiç değişmez |
1040	| Kime hangi set | Genişletmede SQL'de: dili `en` olan alıcı, kampanya İngilizce yazılıyor ve onaylı sürümde `en` seti varsa `en`, yoksa `tr` (`dispatch.Enqueue`); önizleme aynı kuralı Go'da uygular (`campaign.variantFor`). Seçim `messages.variant`'a yazılır, `Prepare` o seti render eder | Gönderim anında seçmek | Seçim mesajla birlikte sabitlenir: yeniden deneme aynı metni gönderir, `rendered` ilk denemede donar, D3'ün `payload_mismatch` güvencesi değişmez |
1041	| Dil | Geri dönüş metinleri dile göre ("Valued customer", "your city"); e-postanın sistem satırları (kampanya bağlantısı, abonelikten çıkma) alıcının dilinde, bağlantılar aynı. En kötü durum ölçümü setin diliyle (`content.Env.Lang`) | Türkçe geri dönüş ve sistem satırı | İngilizce bir e-postanın Türkçe "Değerli Müşterimiz" ya da Türkçe abonelik satırıyla gitmesi yarım iş olurdu |
1042	| LLM | Prompt `content.v2` (v1 değişmedi): zarfta `sets`; şema istek başına üretilir ve düzdür: Türkçe alanlar eski adlarıyla, diğerleri önekli (`en__sms_text`), böylece akış (D23) değişmeden her alanı izler. Bütün setler tek çağrıda yazılır; her set kendi diliyle ayrı doğrulanır, eksik ya da fazla set şema hatasıdır ve onarıma gider (R25) | Dil başına ayrı çağrı | Tek çağrıda setler aynı teklifi taşır; maliyet ve süre tek üretim kadar. Bedel: bir setin hatası bütün cevabı onarıma gönderir |
1043	| Doğrulama ve onay | Her set aynı kurallardan geçer; hata yolu seti adlandırır (`/en/email_body`). Kampanyanın yazıldığı bir dilin seti yoksa onay engeli `CONTENT_SETS_INCOMPLETE`. Onay özeti bütün setlerin özetini içerir; yalnızca Türkçe yazılan kampanyanın özeti eskisiyle aynıdır (`content.DigestSet`) | Eksik seti Türkçeyle doldurmak | Sessiz yedek, İngilizce okuyucuya beklenmedik Türkçe metin demektir; kararı pazarlamacı verir |
1044	| Uyarılar (R12) | Her set brief'le ayrı karşılaştırılır; İngilizce setin uyarı kimliği seti taşır (`PERCENT_NOT_IN_BRIEF:en/sms_text:…`) ve ayrıca kabul edilir. `30%` brief'teki `%30`'la aynı sayılır | Yalnızca Türkçeyi denetlemek | Uydurma oran İngilizce metinde de yakalanır |
1045	| Arayüz | Brief kartında ve yeni kampanya formunda "İngilizce konuşanlara İngilizce metin gönder". İçerik adımında set sekmeleri (Türkçe, İngilizce); akış sırasında sekme yazılan seti izler; kayıt bütün setleri tek PUT'la gönderir; eksik set sekmede "eksik" ve özet sütununda yapılacak olarak görünür; önizleme alıcının hangi seti aldığını söyler | Ayrı sayfa | Aynı düzenleyici, sayaçlar ve önizleme her sette çalışır |
1046	
1047	- **A/B varyantları (R53, ikinci taş):**
1048	
1049	| Konu | Karar | Alternatif | Neden |
1050	|---|---|---|---|
1051	| Kapsam | `campaigns.ab_test` (migration 00010) her dilde ikinci bir set ister: `tr_b`, `en_b`; en fazla dört set (kullanıcı kararı: her dilde A/B) | A/B yalnızca Türkçede | İngilizce alıcılar da test edilir; kollar küçük kalır, sayılar dashboard'da görünür |
1052	| Bölme | Kişi başına `md5("<kampanya id>:<kullanıcı id>")`'nin ilk baytı tek ise B (`dispatch.Enqueue` SQL'de, `campaign.abBucket` önizlemede, aynı hesap). Seçim `messages.variant`'a yazılır | Kanal başına tam yarı yarıya bölme (`row_number`) | Kişi iki kanalda da aynı kolu alır ve yeniden genişletme aynı sonucu verir; test kirlenmez. Bedel: bölme rastgeledir, küçük kitlede kollar %50'den birkaç puan sapabilir (R53'ün "%2 içinde" ölçütü yalnızca büyük kitlede tutar); dashboard payı gösterir |
1053	| İçerik | Model B'yi aynı teklifle, başka bir açıdan yazar (prompt `content.v2`'nin kuralı); B de aynı doğrulayıcılardan ve doğruluk uyarılarından geçer | B'yi pazarlamacının yazması | İki metin de üretilir, ikisi de düzenlenebilir |
1054	| Ölçüm | Canlı durumda set başına sayaçlar (`variants`); dashboard'da "Metin setleri" kartı, her kolun kendi dilindeki payıyla. Kazanan seçilmez | Açılma ve tıklamaya göre kazanan | Sahte sağlayıcı açılma ya da tıklama üretmiyor; uydurma bir kazanan yanıltıcı olurdu. Kartta ve README'de açıkça yazılı |
1055	
1056	- **Bedel:**
1057	  - Tarih ve son gün kontrolleri Türkçe ifadelere dayanır (D22); İngilizce sette çalışmaz. Oran, tutar, bağlantı, kupon ve modelin yazdığı abonelik satırı ("unsubscribe", "opt out") kontrolleri çalışır.
1058	  - Alıcının dili genişletme anında okunur; gönder ile genişletme arasındaki saniyelerde dil değişirse yeni dil geçerlidir.
1059	  - Seed'deki adlar Türkçe; İngilizce alıcılar da Türkçe adlarla gelir.
1060	- **Kanıt:**
1061	  - `content/sets_test.go`: set anahtarları; İngilizce geri dönüş ve sistem satırları; set doğrulaması ve hata yolu; eksik ya da fazla set; tek setli özetin eskisiyle aynı olması; set başına uyarılar.
1062	  - `api/languages_test.go`: seçenek; İngilizce setin denetimi ve onay engeli; alıcının diliyle önizleme; modelin iki seti yazıp akıtması.
1063	  - `worker/languages_test.go`: tam yığında gönderim; her mesajın setinin alıcının diline uyması; İngilizce e-postaların İngilizce sistem satırı; send-check temiz. A/B: her mesajın setinin bağımsız hesaplanan kola uyması, kimsenin iki set almaması, iki kolun da mesaj alması, canlı sayaçların DB'yle eşitliği, B metninin yalnızca B koluna gitmesi.
1064	  - `TestGoldenContentRequest` (v2), `TestPublishedPromptsDoNotChange`.
1065	  - Arayüz: `languages.spec.ts`.
1066	- **İnceleme düzeltmeleri (2026-12-01, kullanıcının seçtikleri):**
1067	  - Dil seçeneği, kaydedilmemiş düzenleme varken ve model çalışırken kapalı.
1068	  - Elle yazma düzenleyicisi setler değişince yeniden kurulur.
1069	  - Alan hatası setin adını söyler ("İngilizce: …").
1070	  - Model her dilin en uzun geri dönüş metnini bilir.
1071	  - Önizleme her setin en kötü durumunu verir (`worst_cases`).
1072	  - Veritabanı yalnızca `{tr}` ve `{tr,en}` dil listelerini ve üç metni tam setleri kabul eder.
1073	  - Seti eksik bir mesaj başka dilde gitmez, açıkça başarısız olur (`render_limit`).
1074	  - Gönderim testi İngilizce mesajların metnini de doğrular.
1075	  - İki setli istek için ayrı test.
1076	- **A/B inceleme düzeltmeleri (2026-12-01, kullanıcının seçtikleri):**
1077	  - Kullanıcı kararı: md5 bölmesi kalır, R53'ün "≤ %2" ölçütü D30'a göre revize edildi (requirements.md).
1078	  - Önizlemenin kolu SQL'deki hesapla karşılaştırılarak sınanır (`TestPreviewTellsTheABArm`).
1079	  - Hash girdisi açıkça `$1::uuid::text`.
1080	  - Dashboard'daki pay dil içindedir; A/B notu yalnızca B kolu varken görünür.
1081	  - Önizleme setleri sekmelerdeki adlarıyla gösterir ("Türkçe A").
1082	  - Testler sıkılaştırıldı: dört kol, set toplamı = genel toplam, tek setli kampanyada `variants` yok, A/B'nin düzenleme sayılması, kullanılmayan B setinin reddi, arayüzde seçeneğin kapalı durumları ve gönder notu.
1083	- **İlgili:** R53, R54, R10, R12, R13, R25; D3, D5, D8, D22, D23.
1084	- **Durum:** Kabul (2026-12-01; kullanıcının seçtiği bonus).
1085	
1086	---
1087	
1088	## Review soruları (requirements.md Ek B)
1089	
1090	1. **Neden Claude'a salt-okunur bir replikada SQL yazdırmadık?** (D5)
1091	   - Salt-okunur SQL bile her sütunu okuyabilir; kişisel veriye erişim açılır.
1092	   - İzin filtresi sorgudan çıkarılabilir; pahalı sorgular servis dışı bırakmaya yol açabilir.
1093	   - Üretilen SQL'in anlamı doğrulanamaz ve kullanıcıya insan-okunur gösterilemez.
1094	   - DSL ise beyaz liste, kanonikleştirme, açıklanabilirlik ve zorunlu izin filtresi sağlar.
1095	2. **Gönderim "exactly-once" mı?** (D3) Ağ üzerinden kesin "bir kez" garanti edilemez.
1096	   - Teslim at-least-once'tır; idempotent alıcıyla birlikte etkin olarak bir kez olur.
1097	   - Belirsiz sonuçlar anahtar tekrarıyla çözülür; tekrarlar DB kısıtları ve korunan yazımlarla emilir.
1098	3. **Hız sınırlayıcı worker'lar arasında nasıl paylaşılıyor; retry'lar dahil mi?** (D2) Kanal başına tek bir Postgres satırı tüm worker'ların slotlarını dağıtır. Retry'lar da slot alır. Slot zamanları DB saatinden gelir; worker'lar göreli bekler.
1099	4. **1 milyon alıcıda ne olur?** (D1, D2, architecture.md §9)
1100	   - Kitle partilerle oluşturulur.
1101	   - 100/sn'de kanal başına yaklaşık 2,8 saat sürer.
1102	   - Sayılar indeksli toplu sorgudan, büyüdükçe sayaç tablolarından gelir.
1103	   - Hızlanmak için limitleyici anahtarı (sağlayıcı hesabı, kanal) olur ve rota sayısı artırılır.
1104	5. **Key olmadan prompt'ların çalıştığını nereden biliyorsunuz?** (D6) Prompt kalitesini bilmiyoruz; bunu açıkça sınırlama olarak yazıyoruz.
1105	   - Bildiklerimiz:
1106	     - istek biçiminin geçerli olduğu (mock gerçek API'nin 400'lerini döndürür);
1107	     - yanıtın doğru ayrıştırıldığı (wire uyumlu mock, SDK'nın kendi ayrıştırıcısı);
1108	     - geçersiz çıktının yakalandığı (doğrulama katmanı).
1109	   - Kalite için: key ile tek komutluk smoke test (R28f) ve golden brief değerlendirme seti (R59, bonus).
1110	6. **İYS / "RET" ret metni 160 karakter sınırına nasıl sığar?** (D15, Y25)
1111	   - Yapılandırılabilir SMS altbilgisi 160 sayımına dahildir.
1112	   - Prompt'a verilen karakter bütçesi altbilgi kadar düşer.
1113	   - Yasal süreç kapsam dışı.
1114	7. **Claude ile insan ayrıştığında ne olur?** (D8, D13, R13g)
1115	   - Son karar insanındır. İnsanın her düzenlemesi yeni bir sürüm olur ve aynı doğrulayıcılardan geçer.
1116	   - Yumuşak uyarılar gerekçeyle kabul edilebilir.
1117	   - Sert kurallar (160/80, izin, şema) hiçbir koşulda geçilemez.
1118	8. **Gerçek sağlayıcı idempotency desteklemiyorsa tekillik nasıl korunur?** (D3, D4)
1119	   - Retry'dan önce istemci referansıyla durum sorgulanır.
1120	   - Bu da yoksa belirsiz sonuçlarda retry yapılmaz (at-most-once): mesaj `failed(outcome_unknown)` olur ve mutabakata bırakılır.
1121	   - Bu, bir mesajı kaybetme riskini iki kez göndermeye tercih etmektir; izin ve itibar açısından doğru taraf budur.
1122	
1123	---
1124	
1125	## Bağımsız tasarım incelemesi (2026-11-29)
1126	
1127	- **Nasıl yapıldı:** Bu sohbeti görmeyen bir ajan yalnızca `docs/requirements.md`, `DECISIONS.md` ve `docs/architecture.md`'yi okudu. Görevi, tasarımın karşılamadığı gereksinimleri ve en zayıf noktasını bulmaktı.
1128	- **İzolasyon kontrolü:** Ajanın kayıtlarında yalnızca bu üç dosyaya `Read` var; başka dosya, kabuk komutu ya da web erişimi yok.
1129	- **Sonuç:** 15 bulgunun hepsi geçerli bulundu ve düzeltildi. En ciddisi (B1), bir önceki revizyonda (K4) eklenen bir hataydı. Ajanın "uygulamaya bırakılabilir" dediği noktalar (R1, R3c, R19, R22, R23, R46–R51, bonuslar) kod fazına kaldı.
1130	
1131	| ID | Bulgu | Ciddiyet | Düzeltme | Nerede |
1132	|---|---|---|---|---|
1133	| B1 | Bağlantı reddi ve DNS hatası deneme sayılmıyordu, her retry ise kiralama sayacını artırıyordu. Sağlayıcı 30 sn kapalıyken backoff 2 sn'de kalıyor, mesajlar yaklaşık 20 sn'de `failed` oluyordu (R35d, R17f). Temiz bırakmalar da sayaca ekleniyordu (S38). | Yüksek (en zayıf nokta) | `attempts` her sınıflandırılmış sonuçta artar. Kiralama sayacının yerini `crash_count` aldı: yalnızca kirası dolan mesaj yeniden kiralanınca artar, sınır 5. | D1, D4, D8; mimari §4–§6, §10 (S26, S38, K4, K7); R17f |
1134	| B2 | Zaman kararları SQL'deydi; Go'daki sahte saat Postgres'in saatini ilerletemezdi. Kira, backoff ve kesinti testleri gerçek zamanda koşar, R43e–f risk altında kalırdı. | Orta-yüksek | Tek zaman kaynağı `app_now()` (`now()` + test ofseti); testler zamanı ileri sarar | D9; D1–D4; mimari §4, §10 (S34) |
1135	| B3 | Yorumlanamayan brief için çıktı yoktu. Boş olmama kuralı ve onarım döngüsü modeli koşul uydurmaya itiyordu; mock "yorumlayamadım" diyemiyordu (R2d, R29e). | Orta-yüksek | `segment.v1`'e `status` ve `reason`; `uninterpretable` nihai sonuçtur, onarılmaz | D5, D6; mimari §3 |
1136	| B4 | Slotlar ayırtıldıktan sonra mesaj başına DB işi yapılıyordu; havuz boyutu tanımsızdı. "En fazla 96" sınırı sıfır gecikme dalgalanması varsayıyordu (R15a, R15c). | Orta | İzin ve render slottan önce ve toplu; slot ile HTTP arasında DB işi yok. Hız 90/sn; sınırın formülü ve varsayımı açık. Havuz boyutu ve slot kaçırma metriği | D2, D15; mimari §2, §3, §6, §10 (S25) |
1137	| B5 | Onay; kanal setini, brief'i ve güncel kitleye karşı render'ı kilitlemiyordu. S5'te ABA vardı: B düzenleyip yeniden onaylarsa A'nın eski "Gönder"i geçiyordu. S6 isteğe bağlı sürüm CAS'ına dayanıyordu (R4c, R4f, Y6). | Orta | Her değişiklik `campaigns.version`'ı artırır; onay ve gönder bu sürümle CAS yapar; kanal seti onaya yazılır | D8, D13; mimari §3, §4, §10 (S5, S6) |
1138	| B6 | Süresi dolan rezervasyonun geç kabulü mock'ta korunmuyordu. Takılan ilk istek, retry anahtarı yeniden ayırttıktan sonra kabul yazabilir ve iki kabul oluşurdu (S30, R16c). | Orta | Kabul yazımı rezervasyon token'ıyla korunur; geç kabul atılır ve 409 döner | D3; mimari §2, §4, §10 (S30, K2) |
1139	| B7 | Abonelikten çıkma token'ı rastgeleydi. Yeniden oluşturulan satır farklı bayt üretiyor, mock 422 dönüyor ve bu bizim hatamız alıcının reddiyle (`failed(rejected)`) karışıyordu (S39). | Düşük-orta | Token = HMAC(gizli anahtar, mesaj kimliği); aynı anahtara farklı içerik `failed(payload_mismatch)` olur ve metrikle izlenir | D3, D4, D12, D15; mimari §4, §10 (S21, S39) |
1140	| B8 | Y4'teki render geri dönüş adımı (önce değişkenin geri dönüş metni) §6'da yoktu. Kitlenin en uzun değerleriyle render kontrolü onay koşullarında yazmıyordu. | Orta | Geri dönüş sırası §6'da; render kontrolü onay koşulunda | D8; mimari §3, §6 |
1141	| B9 | Gönderimde kitle oluşturma 0 satır üretirse istek reddedilmiyor, kampanya mesajsız `completed` oluyordu (R4e). | Düşük | Transaction geri alınır ve 409 döner | D13; mimari §3 |
1142	| B10 | Segment değerlerini düzenleme akışı (uç, `If-Match`) yoktu; brief sürümlenmiyor ve onaya bağlı değildi (R5b, R5c). | Düşük | `PUT /api/campaigns/{id}/segment` (`If-Match`); brief değişikliği kampanya sürümünü artırır | D8, D13; mimari §3 |
1143	| B11 | `Idempotency-Key` D10'da tüm veri değiştiren isteklerde, D13'te yalnızca üç istekte zorunluydu. Belirsiz sonucun son durumu D4, S28 ve K2'de üç farklı biçimde yazılmıştı. | Düşük | Tek tanım (D10 ve D13); tek belirsiz sonuç kuralı (D4) | D4, D10, D12, D13; mimari §10 (S28, K2) |
1144	| B12 | §5 mesaj diyagramında temiz bırakma (SIGTERM, S37) ve zehirli mesaj geçişleri yoktu (R34a). | Düşük | Geçişler diyagrama ve D8'e eklendi | D8; mimari §5 |
1145	| B13 | S13, S14, S16, S18, S23 ve S31'de çift gönderimi yalnızca sağlayıcının idempotency'si önlüyordu. Bu sağlayıcı bizim yazdığımız ve sistemle aynı Postgres'i paylaşan mock; satırlar bunu söylemiyordu (K8). | Düşük | Satırlara "yalnızca idempotent sağlayıcıyla" notu; aynı durumdaki S39 da işaretlendi | D3; mimari §10 |
1146	| B14 | Adım başına toplam LLM çağrısı için üst sınır yoktu; en kötü durumda 9 çağrı yapılabiliyordu (R26b). | Düşük | Adım başına en fazla 5 çağrı; retry ve onarım aynı bütçeden | D6, D15; mimari §3, §6 |
1147	| B15 | CTA bağlantısı için alan yoktu; R12b'deki URL uyarısına ve SMS bütçesine etkisi tanımsızdı (Y16). | Düşük | `campaigns.cta_url`: isteğe bağlı, yalnızca `https`, yalnızca e-postada; R12b uyarısı üretmez | D15; mimari §4 |
1148	
1149	**Düzeltme sırasında netleşenler:**
1150	
1151	- **Çökme sayacı:** İlk düşünülen "gönderim başladı" işareti yerine kira dolumu sayılır. İşaret ya slot ile HTTP arasına DB işi sokuyor ya da render sırasında çöken mesajı kaçırıyordu (gerekçe D1).
1152	- **Zaman kaynağı:** `app_now()`, `clock_timestamp()` yerine `now()` üzerine kurulur. `VOLATILE` bir fonksiyon indeks koşulunda kullanılamaz (D9).
1153	- **Hız payı:** 90/sn'de "en fazla 91" yalnızca gecikme dalgalanması yokken geçerlidir; 100 ms dalgalanmada sınır tam 100'dür (D2).
1154	
1155	## D31 — Akış denetimi: takılma, veri kaybı ve canlı durum
1156	
1157	**Bağlam:** Faz 5'in sonunda kullanıcı akışın "patlayabileceği" yerleri sordu. Dört salt okunur denetim (arayüz, canlı durum ve API, gönderim hattı ve worker, LLM ve içerik) bulgu çıkardı; kullanıcı dört gruptan üçünü seçti: takılma ve çökme, kullanıcı veri kaybı, canlı durum ve kapanış. Dördüncü grup (sınırlar, İngilizce, metinler) seçilmedi. Her düzeltme önce kırmızı bir testle yapıldı.
1158	
1159	**Takılma ve çökme (D1, D2, D5, D24, D28):**
1160	
1161	| Bulgu | Karar | Alternatif | Test |
1162	|---|---|---|---|
1163	| Worker döngüsündeki bir panik süreci düşürüyordu | Her döngü turu `recover` ile korunur. Bir kampanyanın genişletmesindeki ya da planlı başlangıcındaki panik o kampanyanın hatasıdır (`campaign.PanicError`): kampanya geri çekilir, arkasındakiler aynı turda işlenir. Kanal turundaki panik, turun elinde kalan mesajları hemen bırakır; gönderim ve sonuçlandırma goroutine'lerindeki panik süreci düşürmez, mesaj kirasıyla kalır | Panikte süreci bitirip compose'un yeniden başlatmasına bırakmak: genişletme ve finalizer da dururdu | `TestALoopSurvivesAPanic`, `TestAPanickingExpansionHoldsBackOnlyItsCampaign`, `TestAPanickingPlanHoldsBackOnlyItself`, `TestAPanickingRoundGivesItsBatchBack` |
1164	| Genişletilemeyen ya da başlatılamayan bir kampanya her turda yeniden deneniyor, arkasındakileri bekletiyordu | Kampanya başına üstel geri çekilme (1 sn'den 5 dk'ya, `campaign.Backoff`); bekleyenler sorgudan çıkarılır. `startScheduled` `FOR UPDATE SKIP LOCKED` kullanır | Bozuk kampanyayı kalıcı olarak işaretlemek: geçici bir DB hatası kampanyayı kalıcı olarak durdururdu | `TestFailingPlansDoNotStarveTheOthers` |
1165	| Hazırlık ya da slot ayırma hata verince kanal döngüsü hiç beklemeden tekrar deniyordu; takılan bir sorgu kanalı kilitliyordu | Prepare, Reserve ve her sonuç yazımı denemesi `DBTimeout` (10 sn) içinde koşar; başarısız tur partiyi bırakır ve kanal bir sonraki yoklamayı bekler | Süre sınırı olmadan yalnızca geri çekilme: takılan bağlantı yine kanalı kilitlerdi | `TestAFailingReservationDoesNotSpin`, `TestAHangingReservationIsGivenUp` |
1166	| Tek bir mesajın render hatası bütün partiyi düşürüyordu | Render, kodlama ya da gövde hatası yalnızca o mesajı `failed(render_limit)` yapar | — | `hardening_test.go` |
1167	| Kayıt defterinde olmayan alan, alanın sahip olmadığı operatör ya da boş değerli koşul derleyicide panik veriyor ya da daha geniş bir kitle seçiyordu | Böyle bir koşul `FALSE` derlenir: bayat kural kimseyi seçmez (gönder `AUDIENCE_EMPTY` alır) | Hata döndürmek: sayım ucunda 500 olurdu; kural doğrulayıcıdan zaten geçmiş olmalı | `TestAStaleRuleSelectsNobody` |
1168	
1169	**Kullanıcı veri kaybı ve yanlış kampanya (D13, D29):**
1170	
1171	- Başka bir kampanya açılınca bir öncekinin bilgisi yüklenene kadar ekranda kalmaz; eski kampanyada eylem yapılamaz.
1172	- Kaydedilmemiş metin düzenlemesi varken "İçeriği yeniden üret" kapalıdır; sayfadan çıkarken (uygulama içi ya da sekmeyi kapatma) onay sorulur.
1173	- Onay, gönder ve planlamada 409 `VERSION_CONFLICT` "Tekrar dene" değil "Güncel hâlini yükle" sunar: aynı isteği eski sürümle tekrarlamak yine 409 alırdı.
1174	- Bu sekme içerik yazarken gönder, planla ve kitle üretimi kapalıdır.
1175	- Kitle oluşturulduktan sonra brief değişirse "bu kitle önceki brief'ten çıkarıldı" notu görünür. Alternatif (seçilmedi): brief değişince kitleyi silmek; pazarlamacının düzelttiği değerler kaybolurdu.
1176	- Kitle üretiminin hatası kampanyadan ayrılıp dönünce de görünür.
1177	- Sayfa bir sonraki kampanya için yeniden kullanılır: yazılmakta olan brief taslağı ve kayıt hatası kampanya değişince silinir, A'nın taslağı B'ye kaydedilemez. Brief kaydındaki çakışma da "Güncel hâlini yükle" sunar; 409 gösterilirken gönder düğmesi kapalıdır.
1178	- Testler: `audit.spec.ts`.
1179	
1180	**Canlı durum ve kapanış (D7, D13, D23):**
1181	
1182	| Bulgu | Karar | Alternatif | Test |
1183	|---|---|---|---|
1184	| Veritabanına ulaşılamayınca dashboard donmuş sayılarla "Canlı" diyordu | Hub'ın bir okuması en fazla beş yoklama aralığı (2,5 sn) sürer; yanıt vermeyen veritabanı da okunamaz sayılır. Okuma hatasında hub son anlık görüntüyü bir kez `stale: true` ile yayınlar; ilk başarılı okuma işareti kaldırır. Arayüz "Sayılar şu an güncellenemiyor" der, hızları "—" gösterir ve grafiğe eklemez | Akışı kapatmak: istemci yeniden bağlanır ve aynı hatayı alır, son sayılar da kaybolur | `TestAnUnreadableDatabaseMarksTheSnapshotStale`, `send-flow.spec` |
1185	| Kapanış kitle üretimini kesmiyordu: süren model çağrısı boşaltma süresini dolduruyordu | `POST /segment` akışlar gibi `httpx.StreamContext` kullanır: kapanışta model çağrısı iptal edilir, kira bırakılır, istemci 503 `UNAVAILABLE` alır ve yeniden deneyebilir | — | `TestShutdownEndsTheAudienceGeneration` |
1186	| Yanıtı kaybolan bir onay ya da planlama tekrarlanınca saklı yanıt, o arada değişmiş kampanyanın eski hâlini ekrana basıyordu | Tekrar edilen yanıt `Idempotent-Replayed: true` başlığını taşır; gövde ilk yanıtın aynısıdır (D13). Arayüz bu başlıkta gövdeyi değil kampanyanın güncel hâlini okur | Planlama ve iptali kayıtlı yanıt yerine duruma göre idempotent yapmak: D13'ün "aynı anahtar, aynı yanıt" güvencesi bu iki uçta bozulurdu | `TestScheduleReplaysTheSameRequest`, `audit.spec` |
1187	| Biten gönderimin dashboard'u akışı açık tutuyordu | Bitmiş (bayat olmayan) anlık görüntüden sonra EventSource kapanır; bitmiş gönderimde hızlar "—" gösterilir (son pencerenin hızı "şu an" değildir) | — | `send-flow.spec` |
1188	
1189	**Bedel:**
1190	
1191	- Geri çekilmedeki kampanya 5 dakikaya kadar bekleyebilir; geri çekilme bellekte ve süreç saatiyle tutulur (D9'un istisnası: yalnızca yeniden deneme temposudur, gönderim kararı değil), worker yeniden başlayınca sıfırlanır.
1192	- Her seferinde panik veren bir kanal turu partisini bırakır ve bir sonraki yoklamada yeniden dener: kanal ilerlemez ve her yoklamada loglanır, ama hiçbir mesaj suçsuz yere `failed` olmaz. Tek bir mesajın gönderimindeki panik ise o mesajın kirasını bırakmaz; kira dolunca çökme sayılır ve beş çökmede mesaj sonuçlanır (S38), döngü olmaz.
1193	- Panik değeri loglara yalnızca türüyle yazılır (çalışma zamanı hatasının kendi mesajı hariç; `logx.PanicValue`): serbest metin kişisel veri taşıyabilir. Yer, yığından okunur.
1194	- Bayat işareti yalnızca hub'ın okuyamadığını söyler; api'nin kendisine ulaşılamıyorsa arayüz zaten "yeniden bağlanıyor" der.
1195	- Dördüncü grubun bulguları (İngilizce binlik ayırıcı, içerik sorunlarının sınırı vb.) açık kaldı.
1196	
1197	**Kod incelemesi (2026-12-01):** code-reviewer denetim değişikliklerinde kritik ve yüksek bulgu bulmadı; 7 orta, 10 düşük. Kullanıcı üç grubu seçti, her biri önce kırmızı testle düzeltildi: worker paniği (#1, #5, #8, #11, #17), arayüz (#2, #4, #12, #13, #16), kural operatörü ve canlı okumanın süresi (#3, #6). Seçilmeyenler (faz kaydına açık): #7'nin bu düzeltmelere düşmeyen eksik testleri (geri çekilmenin ikiye katlanması ve tavanı, Prepare ve Apply zaman sınırı, kodlama hatasının tek mesajı düşürmesi, onay ve plan panellerinde 409), #10 başarısız kampanyanın geri çekilme kaydı haritadan silinmiyor, #14 hardening testinde sabit bekleme ve gevşek sınır, #15 belirsiz mesajın bozuk saklı gövdesi sağlayıcıya sorulmadan `failed(render_limit)`. #8'in gönderim ve sonuçlandırma goroutine'leri için ayrı test yok (panik enjekte edecek bir kanca yok).
1198	
1199	
```

### Araç çağrısı: Grep

```
{
 "pattern": "code-reviewer|bilerek açık|açık bırak",
 "path": "~/Desktop/case_study_claude",
 "glob": "*.md",
 "output_mode": "files_with_matches"
}
```

#### Araç sonucu

```
Found 5 files
CLAUDE.md
DECISIONS.md
docs/requirements.md
.claude/skills/phase-close/SKILL.md
.claude/agents/code-reviewer.md
```

### Araç çağrısı: Grep

```
{
 "pattern": "code-reviewer",
 "path": "~/Desktop/case_study_claude/docs/requirements.md",
 "output_mode": "content",
 "-C": 2
}
```

#### Araç sonucu

```
305-- **İskelet (D17):** Go servisleri (api, worker, migrate-seed, mock-provider, mock-llm) ve health uçları; goose migration'ları ve bileşen başına DB rolleri; deterministik seed (5.000 kullanıcı, 20 uç durum, zaman kaydırma, yalnızca tamsayı aritmetiği); `.env`'siz açılan compose yığını; Vue iskeleti ve nginx proxy.
306-- **Testler:** internetsiz test projesi, race detector, gerçek Postgres; politika testleri (compose, Dockerfile, env eşleşmesi, dokümanlar, hook'lar, CI, skill ve agent frontmatter'ı).
307:- **AI araçları (R48b):** `.env` izin kuralları; bash-guard ve commit-gate hook'ları; ai-session-export, phase-close ve verify skill'leri; requirements-auditor ve code-reviewer subagent'ları.
308-- **Gizli bilgi korumaları ve CI (D18):** gitleaks pre-commit hook'u, `make secrets-scan`, GitHub Actions (lint, `make test`, compose smoke, secret scan).
309-- **CLAUDE.md:** değişmez kurallar, bitti tanımı, faz kapanışı kuralı.
--
354-| **R42** | kısmi | (a) arm64 temiz klon ve amd64 CI; (b) 6/6 healthy, migrate-seed 0; (c1) smoke; (d) temiz klonda yeniden başlatma; (e) README; (f) `WEB_PORT=8099` ile temiz klon. (c2) örnek akış sonraki faz. |
355-| **R43** | kısmi | (a1) 14 Go paketi ve web testleri; (b) yalnızca Docker ve make; (c) key'siz; (d) kırık testte exit 2; (e) üç ardışık koşu; (f) 12–13 sn. (a2) API uçtan uca sonraki faz. |
356:| **R48** | kısmi | (a): CLAUDE.md, docs-check. (b): hook'lar canlı denendi ve testli; requirements-auditor iki koşu; `/verify` ilk koşu (lint 17 sn, test 14 sn, stack 3 sn); phase-close ilk koşu (bu kayıt). ai-session-export koşmadı; code-reviewer'ın ilk koşusu Faz 4 kapanışında. |
357-| **R49** | kısmi | (a) README ve CLAUDE.md'de yalnızca make ve compose komutları; (b) docscheck testleri; (d) TestEnvParity. (c) iskelet README'siyle temiz klon geçti; tam README'yle teslimde tekrarlanacak. |
358-| **R50** | kısmi | (d): scrub kuralları ve testleri (TestDetects, Türkçe şifre sözcükleri dahil), `make scrub-check`. (a)–(c): dışa aktarım yok. |
--
367-- R36a: imajlar taranmadı.
368-- D18: Claude Code sandbox'ı önerisi kullanıcı kararını bekliyor.
369:- Faz 4: örnek brief akışı (`scripts/api-smoke.sh`; R42c, R43a, R55) ve code-reviewer'ın ilk koşusu.
370-- R51a: repo erişimi teslimde verilecek.
371-
--
418-| Git geçmişinde env dosyası | yalnızca `.env.example` (R51b) |
419-| Sürümler | yerel Docker Engine 29.9.3 (linux/arm64) ve Compose v5.7.1; CI ubuntu-24.04 runner |
420:| Bağımsız denetim | requirements-auditor: Faz 4'ün R kimlikleri, alt madde düzeyinde. code-reviewer: M2, M3, M4 ve genişletmede birer koşu; kapanışta fazın 181 kod dosyası (kritik ve yüksek yok; 2 orta, 8 düşük) |
421-| `scripts/clean-clone-check.sh` (arm64, `f7dcfd7`) | exit 0, 97 sn: `.env`'siz up, port 8099 (`WEB_PORT`), smoke 12/12 (6/6 healthy, migrate-seed 0, postgres'in host portu yok), yeniden başlatmada seed aynı (5.000 kullanıcı, 10.790 olay), klonda `make test`: 30 Go paketi ve 109 web testi (R42a, R42d, R42f, R49c) |
422-
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 868,
 "limit": 106
}
```

#### Araç sonucu

```
868	## D24 — Gönderim hattı, dashboard'daki iki hız ve iki kontrol
869	
870	- **Bağlam:** Kullanıcı isteği: hız sınırı arayüzde görünsün; gönderim bitince dashboard'daki "gönderildi" sayısı mock sağlayıcının kabul ettikleriyle aynı olsun; sağlayıcının kendi "çok hızlı" 429'u hiç gelmesin ve bilerek ürettiği rastgele 429'lar bu sayıya karışmasın. Örnek brief yaklaşık 400 mesajla birkaç saniyede bittiği için hız sınırı onunla görünmez.
871	- **Karar ve alternatifler:**
872	
873	| Konu | Karar | Alternatif | Neden |
874	|---|---|---|---|
875	| Deneme kaydı | `send_attempts` (00005): mesaj, deneme no, kampanya, kanal, başlangıç (DB saati), süre, HTTP durumu, sonuç, sağlayıcı kodu. Sonuç yazımıyla aynı ifadede, yalnızca token'lı yazım bir satır değiştirirse eklenir | Mesaja `last_attempt_at` sütunu | Bir mesajın birkaç denemesi aynı pencereye düşebilir; sütun onları tek sayar. Kayıt ayrıca R17d'yi ve sağlayıcı günlüğüyle "istek = deneme" karşılaştırmasını verir |
876	| Dashboard'daki hız | Kanal başına iki sayı: istek/sn (tekrarlar dahil, sınırın saydığı; ≈ 90) ve gönderildi/sn (kabuller; %9 hata enjeksiyonuyla ≈ 82) | Yalnızca gönderildi/sn | Sınır istekleri sayar; yalnızca kabuller gösterilseydi 90 hiç görünmezdi |
877	| Demo brief | "Türkçe konuşan ve son 6 ayda alışveriş yapan kullanıcılara SMS ve e-posta ile %10 indirim duyurusu gönder." 2.405 kişi; SMS 1.607 ve e-posta 1.788 mesaj; uyarı yok. Hız sınırında yaklaşık 22 sn, son tekrarlarla birlikte yaklaşık 35 sn | "Türkçe konuşan kullanıcılara …": yaklaşık 6.300 mesaj, hız sınırında yaklaşık 37 sn, geniş kitle uyarısı | Uyarısız akış ve kısa koşu; 22 sn hız sınırını görmeye yeter |
878	| İki kontrol | Tek dosya `testkit/send_check.sql`: `make send-check` (dashboard sayısı `/stats`'tan, sağlayıcının sayıları psql'den), api-smoke v4 ve R44 aynı sorguyu koşar. Sağlayıcının kendi 429'u `request_log`'da `rate_limited`, enjekte 429 `fault_429` | Sonucu dashboard'da göstermek | api mock şemasını okuyamaz (D16); denetim aracı ürün arayüzüne karışmaz |
879	| Uç kontrolü | En yoğun 1 sn, sağlayıcının varış kayıtlarından, bütün kampanyalar birlikte (sınır globaldir) | Worker'ın kendi sayımı | Sınırın ölçüldüğü yer sağlayıcının gördüğüdür |
880	
881	- **Bedel:** api-smoke ve CI üç gönderimle (örnek brief, demo brief ve 7.035 mesajlık bütün seed) yaklaşık 2 dk uzar (verify'da api-smoke yaklaşık 145 sn). Gerçek zamanlı hız ölçümü testlerde değil (R15a–c Faz 5); api-smoke'ta dashboard'un istek/sn'si ve sağlayıcının en yoğun 1 sn'siyle görülür. Durum sorgusu slot almaz (D4).
882	- **Revizyon (2026-11-30, CI ve kullanıcı kararları):** Bütün seed'e (5.000 kişi, 7.035 mesaj) gönder, mesaj satırlarını isteğin içinde yazıyordu. Süre kitleyle doğrusal büyüyordu: yerel üretim derlemesinde 343–368 ms, CI'da `-race` altında 851 ms, CI'ın üretim derlemesinde 1.148 ms. Kullanıcı kararıyla asenkron genişletme seçildi (D1, D8): gönder durumu değiştirir ve kitleyi kimlik ve adres listesi olarak dondurur, mesajları worker bu listeden ekler. Gönderin işi artık kanal başına bir sorgu ve tek satırlık bir yazım; R14a'nın 500 ms'si hem `make test`'te hem api-smoke'ta (üretim derlemesi, nginx üzerinden) ölçülür. Dashboard, mesajlar oluşana kadar sayaçlar yerine "Mesajlar kuyruğa alınıyor…" der (`expanding`). Alternatif (seçilmedi): ölçümü yalnızca üretim derlemesine taşıyıp CI'da raporlamak; R14a yavaş makinede sağlanmazdı.
883	- **Revizyon (2026-11-30, Faz 4 kapanışı):** send-check, sağlayıcının istek sayısını yalnızca ona ulaşan denemelerle karşılaştırır: HTTP yanıtı alan ya da yazılıp yanıtsız kalan denemeler. Reddedilen bağlantı da bir denemedir (D4) ama sağlayıcı onu hiç görmez; eşitlik önceden sağlayıcı kapalıyken doğru bir gönderimi FAIL sayardı (`TestSendCheckCountsOnlyAttemptsThatReachedTheProvider`). Demo brief'in sayıları (2.405 kişi, SMS 1.607, e-posta 1.788) artık testle sabit (`TestDemoBriefAudience`).
884	- **Revizyon (2026-12-01, Faz 5, kullanıcı kararı): zaman damgaları kesin anlardan.** CI'da tüm seed'e gönderimde send-check sağlayıcının kaydında bir saniyede 105 (SMS) ve 101 (e-posta) istek gördü. Sağlayıcının bellekteki kendi sınırlayıcısı ise (gerçek varış anıyla çalışır) hiçbir isteği reddetmedi. Önce ölçüldü, sonra karar verildi.
885	  - **Ölçüm:** Geçici debug loglarıyla bizim gönderim anımız ve sağlayıcıya varış anı Go'da kesin olarak alındı ve aynı koşudaki veritabanı damgalarıyla karşılaştırıldı (iki worker, iki kampanya, varsayılan hatalar, kanal başına en yoğun 1 sn):
886	
887	| Ölçüm | SMS | E-posta |
888	|---|---|---|
889	| Gerçek gönderim anı (geçici log) | 93 | 94 |
890	| Gerçek varış anı (geçici log) | 93 | 94 |
891	| Eski damga: `send_attempts.started_at` | 93 | 94 |
892	| Eski damga: `request_log.received_at` | 98 | 94 |
893	
894	  - **Neden:** Bizim gönderimimiz ve gerçek varış sınırın altındaydı; 100'ü yalnızca kaydın damgası aşıyordu. Eski damga "ifadenin başladığı an eksi Go'da önceden ölçülen süre" idi. İfade bir veritabanı bağlantısı beklediyse bu bekleme varış anına ekleniyor, yük altında damgalar kayıyordu. Yavaş CI'da kayma 100'ü geçirdi. Aynı yöntem `started_at`'te de vardı.
895	  - **Karar:** Damgalar kesin anlardan yazılır. `received_at`, isteğin mock'a vardığı Go anıdır. `started_at` (ve `first_attempt_at`), isteğin başlıklarının yazıldığı Go anıdır (`httptrace.WroteHeaders`; istek hiç çıkmadıysa çağrının başı). İkisine de test saatinin kayması eklenir (D9). Kontrol aynı kalır: herhangi 1 sn'de en fazla 100 istek, sağlayıcının kendi 429'u 0. Testler: `TestArrivalTimeIgnoresTheWaitForTheDatabase` (eski damga 491 ms kayıyordu), `TestAttemptStartIsTheMomentTheRequestLeft` (tek bağlantılı sonuç havuzunda 407 denemenin 185'i 50 ms'den fazla kayıyordu).
896	  - **Düzeltmeden sonra aynı koşul (iki worker, varsayılan hatalar, 7.006 SMS ve 7.683 e-posta isteği):** gerçek gönderim ve varış 91/91, yeni `started_at` ve `received_at` damgaları 91/91, sağlayıcının kendi 429'u 0.
897	  - **Alternatif (seçilmedi):** Kesin anlar için yeni sütunlar; eski damgalar karşılaştırma için kalırdı. Yalnızca test için şemayı büyütür.
898	  - **Gözlem:** Ölçümlerden birinde Mac uykuya geçti (9 dk 45 sn). Uyanınca veritabanı saati ileri atladı, Go'nun monoton saati atlamadı; o an kanal başına 181 istek gitti. Normal çalışmada olmayan bir saat sıçraması; kullanıcı kararıyla düzeltilmedi, faz kaydına gözlem olarak yazılır.
899	- **Revizyon (2026-12-01, Faz 5):** `make chaos`'un hız adımı, sağlayıcının hata oranlarını adım boyunca dışa aktarır. Önceden worker'ı yeniden başlatan komut, bağımlılığı olan mock-provider'ı varsayılan hatalarla yeniden oluşturuyordu ve "hatalar kapalı" ölçümü hatalarla yapılıyordu; adım artık enjekte edilen hata sayısının 0 olduğunu da doğrular. Sağlayıcı ya da veritabanı kesintisinden sonra send-check `OUTAGE=1` ile koşar: sağlayıcının kendi kaydı kesintide eksik kalabildiği için istek ve deneme farkı nedeniyle yazılır; "gönderildi = kabul" ve çift kontrolleri kesin kalır.
900	- **Revizyon (2026-12-01, Faz 5, M4 CI koşusu): send-check iki tarafın tepe değerini yazar.** M4'ün CI koşusunda (ce6d5c1) demo gönderiminde sağlayıcı bir saniyede 104 SMS isteği kaydetti ve kendi sınırlayıcısı 5'ini 429'la geri çevirdi (kayıp ve çift 0). Damga düzeltmesinden sonra sağlayıcının kendi 429'u ilk kez görüldü; send-check bizim tarafın tepe değerini yazmadığı için fazlalığın gönderdiğimiz anda mı yoksa yalnızca varışta mı oluştuğu o koşuda ölçülemedi. send-check artık kanal başına iki tepe yazar: `sent_1s` (isteğin worker'dan çıktığı an, `send_attempts.started_at`) ve `peak_1s` (sağlayıcıya varış); ikisi de ≤ 100 olmalı. Reddedilen bağlantı da `sent_1s`'e sayılır, yani değer yukarı doğru yanılır.
901	- **İlgili:** R15, R16, R17d, R18, R20, R44; D2, D4, D7, D16, D21.
902	- **Durum:** Kabul (2026-11-30; Faz 4 M4 planının 1–3. kararları; aynı gün M4'te revize edildi).
903	
904	---
905	
906	## D25 — Gözlem: metrics ve loglar
907	
908	- **Bağlam:** R22 ve R32b `/metrics`'i ister. Kullanıcı isteği (Faz 5): metrics'te gönderimin yanında LLM tarafı da görünsün. Y20 Prometheus/Grafana konteyneri dışarıda bırakır. D12 "metrikler yalnızca korunan yazım başarılı olunca artar" der.
909	- **Karar ve alternatifler:**
910	
911	| Konu | Karar | Alternatif | Neden |
912	|---|---|---|---|
913	| Kütüphane | `prometheus/client_golang` (D14); her süreç kendi registry'si, Go çalışma zamanı ve süreç serileri dahil | Elle yazılmış metin formatı | Standart biçim, histogram ve test ayrıştırıcısı hazır |
914	| Olaylar | Worker: deneme (kanal × sonuç), sağlayıcı yanıt kodu (`none`: yanıt yok), retry, bitiş (kanal × durum × neden), slot kaçırma (D2), kira geri alma (S12–S14), deneme süresi. api: LLM çağrısı (adım × tür × sonuç), süre ve ilk olay histogramları, token, doğrulama hatası, fallback, çalıştırma sonucu (`ok` ya da hata kodu), HTTP isteği (rota × kod). Hepsi yazımı commit olduktan sonra artar | Bütün sayılar scrape anında DB'den | Olay sayacı, olayların sayıldığını kanıtlar (R22c testi); DB'den okumak her scrape'te sorgu çalıştırır |
915	| Durum | Worker scrape anında tek sorguyla okur: kanal × durum mesaj sayısı, kuyruk derinliği, en eski bekleyen mesajın yaşı; sorgu başarısızsa `scc_queue_scrape_ok 0` | Süreç içi gauge | Yeniden başlatmadan sonra da doğru; iki worker'da aynı değeri verir (toplanırken `max`) |
916	| Erişim | `GET /metrics` iç ağda, kapının dışında, nginx'te yok; `make metrics` iki servisin `scc_` satırlarını `probe` ile basar | nginx'te `/metrics` | Gözlem ucu ürün kapısından geçmez (D16) |
917	| Loglar (R38b) | api'de istek sırasında yazılan her satırda `request_id` (nginx'in `X-Request-ID`'si ya da yenisi). Worker satırları kanal ve ilgili `campaign_id`/`message_id` taşır; worker'da istek olmadığı için `request_id` yoktur | Worker'da yapay bir istek kimliği | Kimlik bir isteği izlemek içindir; worker'daki iş kampanya ve mesajla izlenir |
918	| `first_event_ms` (R32a) | Akışlı çağrının ilk baytına kadarki süre yazılır; akışsız çağrıda NULL | — | Sütun vardı ama hiç yazılmıyordu (Faz 5 keşfi) |
919	
920	- **Bedel:** Süreç sayaçları yeniden başlatmada sıfırlanır (Prometheus bunu `rate()` ile karşılar); süreç ölünce sayaçları görünmez, durum gauge'ları kalan worker'dan okunur.
921	- **Doğrulama:** `TestWorkerMetricsMatchTheDatabase`, `TestLLMMetricsMatchTheCallRecords`, `TestFailedRunsAreCountedByCode`, `TestEveryRequestLogLineCarriesTheRequestID`, `TestTheAPIKeyNeverLeaves`. Web derlemesi çıktıda key deseni bulursa başarısız olur (R28d).
922	- **İlgili:** R22, R28d, R32, R38; D12, D14, D16, Y20.
923	- **Revizyon (2026-12-01, Faz 5, R32d, planın 1. kararı):** Kampanya sayfasında "AI kayıtları" bölümü. `GET /api/campaigns/{id}/llm-calls` kampanyanın kayıtlı model çağrılarını verir: adım, deneme, tür, sonuç, model (yedek modelle yanıtlandıysa ikisi), süre, ilk veri, token'lar, doğrulama hataları ve ham çıktı. Bölüm açılınca yüklenir. Doğrulama hataları Türkçe alan metinleriyle, ham çıktı yalnızca metin olarak gösterilir (R30b). Alternatif (seçilmedi): yalnızca "N denemede üretildi" satırı; onarımda neyin düzeltildiği görünmezdi. Testler: `TestTheCampaignListsItsLLMCalls`, `llm-calls.spec`.
924	- **Durum:** Kabul (2026-12-01; Faz 5 planının 5. kararı).
925	
926	---
927	
928	## D26 — Dayanıklılık testleri: çökme ve kesinti
929	
930	- **Bağlam:** R35, R45, R14c, R16c, R17f–g. Faz 4'te testlerdeki her "çökme" ya SQL'le kuruluyordu ya da düzgün kapanıştı; hiçbir test bir süreci öldürmüyor ya da bağlantı kesmiyordu. architecture §10 "test adları S kimliğini taşır" diyordu, ama hiçbiri taşımıyordu.
931	- **Karar ve alternatifler:**
932	
933	| Konu | Karar | Alternatif | Neden |
934	|---|---|---|---|
935	| Kesinti | testkit'te kesilebilir TCP proxy: `Cut` dinleyiciyi ve açık bağlantıları kapatır (yeni bağlantı reddedilir), `Restore` aynı adreste yeniden açar. `FullOptions.Proxied` api'nin veritabanını, her worker'ın veritabanını ve sağlayıcı bağlantısını ayrı proxy'lerden geçirir | Postgres'i ya da mock'u durdurmak | Test veritabanı paylaşılır; proxy kesintiyi tek bir sürece ve tek bir teste sınırlar |
936	| Çökme | `Worker.Crash`: proxy'ler kalıcı olarak kapanır, ardından bağlam iptal edilir; kiralar bırakılmaz. O andan sonra worker'ın hiçbir yazımı ya da isteği yerine ulaşmaz (kill -9'un sınırlardaki etkisi). Yeni worker `StartWorker` ile başlar; api `RestartAPI` ile yeniden başlar | Worker'ı alt süreç olarak çalıştırıp öldürmek | Alt süreç test veritabanına ve süreç içi mock'a bağlanamaz; gerçek kill -9 `make chaos`'ta (compose) gösterilir |
937	| Süreler | Kira 4 sn, sağlayıcı zaman aşımı 1 sn, backoff tabanı 100 ms; oranlar compose'unkiyle aynı. Saat kararları DB saatinde, testler saati ileri alabilir | Gerçek 30 sn'lik kira | `make test` 5 dk sınırında kalır |
938	| S kimlikleri | Test fonksiyonunun yorumunun ilk etiketi (`// S13, R16c: …`, aralıklar dahil); `TestEveryScenarioHasATest` §10'daki her kimliği arar | Test adında S kimliği | Ad senaryoyu sözle anlatır (R45); etiket kimliği taşır |
939	| DB kesintisinde API | Kurulamayan ya da sorgu sırasında kopan bağlantı 503 `UNAVAILABLE` olur; önceden kopan bağlantı 500 dönüyordu | — | R35e |
940	
941	- **Kanıt:** `TestWorkerDiesBeforeTheRequest` (S12, S22), `TestWorkerDiesBeforeTheResponse` (S13), `TestWorkerDiesBeforeWritingTheResult` (S14, R38b), `TestCrashAndRestartInTheMiddleOfALargeSend` (R35c, 3.000'i aşkın mesaj), `TestProviderOutageIsRetried` (R35d, R17f, S26), `TestWorkerSurvivesADatabaseOutage` ve `TestDatabaseOutageIsUnavailableNotInternal` (R35e, S31), `TestABackingOffMessageDoesNotBlockTheOthers` (R17g), `TestProviderSilentLongerThanTheLease` (S18), `TestDecisionsFollowTheDatabaseClock` (S34), `TestAPIRestartDuringASend` (S10, S32, S35), `TestConcurrentApprovalsApproveOnce` (S4), `TestSendFromAStaleTabIsRefused` (S5), `TestQueuingTwiceAddsNothing` (S3), `TestRestartedProviderKeepsItsKeys` (S29).
942	- **Bedel:** Süreç içi çökme gerçek bir süreç ölümü değildir; ölen worker'ın goroutine'leri kira bitene kadar kapalı proxy'ye yazmayı dener ve başaramaz. `make test` yaklaşık 30 sn uzar.
943	- **İlgili:** R14c, R16c, R17f, R17g, R35, R45; D1, D3, D4, D9, D25.
944	- **Revizyon (2026-12-01, Faz 5, M4, CI bulgusu): provider-down adımında enjekte hatalar kapalı.**
945	  - **Bulgu:** CI'da (e1df6e0) adım bir kez kırmızı oldu: bir SMS mesajı `failed` oldu, kampanya `completed_with_failures` bitti; kayıp ve çift 0.
946	  - **Ölçüm (yerel, aynı adım):** Worker kesintiyi 34,06 sn gördü. SMS'te 2.079 mesaj bir, 490 mesaj iki denemesini kesintiye harcadı; e-postada 2.760 ve 149. Üç ve daha fazla deneme kaybeden mesaj yok. Sağlayıcıya ulaşan isteklerin %7,4–8,7'si varsayılan enjekte hataydı (503 ve 429).
947	  - **Neden:** İki denemesi kesintiye giden bir mesaj, kalan dört denemesinde art arda dört enjekte hata alırsa 6. denemede tükenir. Ölçülen sayılarla bu, koşu başına yaklaşık 0,04 mesaj eder (koşuların yaklaşık %4'ü kırmızı). Davranış D4'ün kendisi; kesintiden gelen bir hata değil.
948	  - **Karar (kullanıcı):** Adım, rate adımı gibi enjekte hataları kapatır; tek arıza kesintidir ve "completed" kontrolü kesin kalır. Backoff ±%20 sapmayla 2, 4, 8, 16 ve 32 sn olduğu için 6. deneme ilkinden en az 49,6 sn sonra gelir; 30 sn'lik kesinti tek başına bir mesajı tüketemez. Adım, kesintiye giden en fazla deneme sayısını da yazar. Denemelerin tükenmesini all-fail adımı sınar.
949	  - **Alternatif (seçilmedi):** Hatalar açık kalır; `completed_with_failures` yalnızca her başarısız mesaj 6 denemede tükendiyse ve denemelerinden en az biri enjekte hataysa kabul edilir. Daha gerçekçi, ama kontrol karmaşıklaşır ve "tamamlanır" iddiası zayıflar.
950	- **Durum:** Kabul (2026-12-01; Faz 5 planının 6. ve 9. kararları; aynı gün M4'te revize edildi).
951	
952	## D27 — Tarayıcıda uçtan uca test (R57)
953	
954	- **Bağlam:** R57 bonusu: örnek brief'ten `completed`'a, tarayıcıda tek senaryo. Kullanıcı: tek senaryo, CI'da rastgele kırmızıya düşmesin, ekran görüntüleri sahte modelle alındığı README'de yazsın.
955	- **Karar ve alternatifler:**
956	
957	| Konu | Karar | Alternatif | Neden |
958	|---|---|---|---|
959	| Araç | Playwright 1.65.1, Chromium; resmi `mcr.microsoft.com/playwright:v1.65.1-noble` imajı index digest'iyle sabit (amd64 + arm64). `web/e2e/` kendi `package.json` ve kilidini taşır; `make web-lock` ikisini de üretir | Cypress; Vitest'in tarayıcı modu | Playwright imajı tarayıcılarıyla gelir, host'ta kurulum gerekmez; Cypress'in imajı daha büyük, tarayıcı modu tam bir sayfa akışı için değil |
960	| Uygulamaya erişim | Test konteyneri web konteynerinin ağ ad alanını paylaşır ve `http://127.0.0.1:8080`'i açar; istek kapısı değişmez | Host'taki yayınlanan port; compose'a test servisi | Mac'te konteynerden host portuna erişim platforma bağlı; compose'a test servisi koymak yığını büyütür |
961	| Senaryo | Yeni kampanya, kitle (192/215), akan içerik (en az 5 farklı taslak), onay, gönder; gönderim sürerken api yeniden başlatılır, dashboard kendiliğinden yeniden bağlanır ve toplam satırı tutar (R20c, R20d); sonda `Tamamlandı` ve 407 gönderildi; ardından send-check | Bağlantıyı tarayıcının çevrimdışı moduyla kesmek | Çevrimdışı mod açık bir SSE akışını kesmedi (ilk koşuda ölçüldü); R20d'nin örneği zaten "backend yeniden başlatma". Test yeniden başlatmayı ortak sonuç dizinine bir işaret dosyası bırakarak ister; `scripts/e2e.sh` api'yi bir kez durdurur, o anki kampanya durumunu yazar ve api sağlıklı olunca yanıtlar. Test, durumun `sending` olduğunu doğrular (yeniden başlatma gönderimin ortasına denk geldi). Akan taslakları sayfanın içindeki bir MutationObserver sayar; sayım testin hızına bağlı değildir |
962	| Zamanlama | Bütün beklemeler geniş sınırlı (test 240 sn, beklenti 30 sn, yeniden bağlanma 15 sn, bitiş 180 sn); ölçülen süreler çıktıya yazılır; tekrar deneme yok | Sıkı sınırlar (R20d'nin 5 sn'si) | CI makinesi yerelden yaklaşık 3 kat yavaş; testin rastgele kırmızı olmaması istendi. 5 sn sınırını Vitest'teki sahte saatli test sınar |
963	| Kullanıcı | Konteyner host kullanıcısıyla koşar (`--user uid:gid`); imajın kendi kullanıcısı `pwuser` | root | Sonuçlar ve ekran görüntüleri host kullanıcısına ait olur |
964	| Ekran görüntüleri | `make screenshots` aynı akışı koşar ve `docs/img/`'e 1280 ve 390 px görüntü yazar. Yığın sahte modelle çalışmıyorsa (`/api/meta`'da sağlayıcı `mock` değilse) betik baştan durur | Elle alınan görüntüler | Arayüz değiştikçe aynı komutla yenilenir. Görüntüler ve kesin sayılar sahte modelindir; README bunu söyler. Key'le gerçek model ücretli çağrı yapardı |
965	| Tip kontrolü | Test kodu imaj derlenirken `tsc --noEmit` ile denetlenir; ESLint web'in lint'inde | Denetimsiz | Playwright yalnızca tipleri siler |
966	| CI | Ayrı `e2e` işi (`make up`, `make e2e`); başarısızlıkta trace artifact olarak 7 gün saklanır. `make verify`'ın 5. adımı | Yalnızca yerelde | Akış her push'ta tarayıcıda sınanır |
967	
968	- **Kanıt:** Yerelde art arda koşular geçti (her biri 15–25 sn; içerik akışında 14 farklı taslak; yeniden başlatma her seferinde gönderim sürerken oldu; send-check temiz, tepe 91/91). CI'daki göreli sonuç dizini mutlak yola çevrilir; yoksa Docker onu bir named volume sayıyordu (M5 incelemesi).
969	- **Açık kalanlar (M5 incelemesi, kullanıcı seçmedi):** test konteynerinin `--ipc=host` yerine `--shm-size` ve yetki düşürmeyle koşması; başarılı koşuda geçici dizinin silinmesi ve Ctrl-C'de arka plandaki konteynerin durdurulması.
970	- **Bedel:** Playwright imajı yaklaşık 2 GB; CI'da işe birkaç dakika ekler. Senaryo bilinçli olarak tektir; hata yolları birim ve bileşen testlerinde kalır.
971	- **İlgili:** R7b, R20c, R20d, R44, R57; D21, D24.
972	- **Durum:** Kabul (2026-12-01; Faz 5 planının 7. kararı).
973	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/schedule.go"
}
```

#### Araç sonucu

```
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
117	func StartDue(ctx context.Context, db *pgxpool.Pool) (int, error) { return StartDueWith(ctx, db, nil) }
118	
119	// StartDueWith is StartDue that passes over the plans b holds back (they
120	// failed lately) and records each plan's outcome in b: twenty plans that
121	// keep failing do not take every turn from the ones behind them.
122	func StartDueWith(ctx context.Context, db *pgxpool.Pool, b *Backoff) (int, error) {
123		rows, err := db.Query(ctx, `SELECT id::text FROM campaigns
124			WHERE status = $1 AND send_at <= clock.app_now() AND id <> ALL($2::uuid[]) ORDER BY send_at LIMIT 20`,
125			string(Scheduled), b.waiting())
126		if err != nil {
127			return 0, fmt.Errorf("due plans: %w", err)
128		}
129		due, err := pgx.CollectRows(rows, pgx.RowTo[string])
130		if err != nil {
131			return 0, fmt.Errorf("due plans: %w", err)
132		}
133		started := 0
134		var errs []error
135		for _, id := range due {
136			ok, err := startScheduled(ctx, db, id)
137			if err != nil {
138				b.failed(id)
139				errs = append(errs, fmt.Errorf("campaign %s: %w", id, err))
140				continue
141			}
142			b.succeeded(id)
143			if ok {
144				started++
145			}
146		}
147		return started, errors.Join(errs...)
148	}
149	
150	// startScheduled starts one plan in one transaction, like Send. The row is
151	// locked first and only while it is still scheduled and due: a cancel or
152	// another worker that came first leaves nothing to lock (the lock lets
153	// exactly one of them through). The audience of now is frozen per approved
154	// channel; with nobody reachable the freeze is undone and the plan returns
155	// to approved with the reason (R4e), in the same transaction.
156	func startScheduled(ctx context.Context, db *pgxpool.Pool, id string) (ok bool, err error) {
157		tx, err := db.Begin(ctx)
158		if err != nil {
159			return false, fmt.Errorf("begin: %w", err)
160		}
161		defer func() { _ = tx.Rollback(ctx) }()
162		var (
163			segID    string
164			channels []string
165			asOf     time.Time
166		)
167		err = tx.QueryRow(ctx, `SELECT approved_segment_version_id::text, approved_channels, clock.app_now() FROM campaigns
168			WHERE id = $1 AND status = ANY($2::text[]) AND send_at <= clock.app_now() FOR UPDATE SKIP LOCKED`,
169			id, fromStates(StartScheduled)).Scan(&segID, &channels, &asOf)
170		if errors.Is(err, pgx.ErrNoRows) {
171			return false, nil // cancelled, started, or being started by another worker
172		}
173		if err != nil {
174			return false, fmt.Errorf("lock scheduled send: %w", err)
175		}
176		// A panic from here on is this plan's error (review A #1).
177		defer recovered(&err)
178		hook("start", id)
179		freeze, err := tx.Begin(ctx) // a savepoint: undone when nobody is left
180		if err != nil {
181			return false, fmt.Errorf("savepoint: %w", err)
182		}
183		_, total, err := freezeAudiences(ctx, freeze, id, segID, channels, asOf)
184		if err != nil {
185			return false, err
186		}
187		a := StartScheduled
188		if total == 0 {
189			if err := freeze.Rollback(ctx); err != nil {
190				return false, fmt.Errorf("undo freeze: %w", err)
191			}
192			a = ScheduleFailed
193		} else if err := freeze.Commit(ctx); err != nil {
194			return false, fmt.Errorf("release savepoint: %w", err)
195		}
196		tag, err := tx.Exec(ctx, `UPDATE campaigns SET status = $3,
197			send_started_at = CASE WHEN $3 = 'sending' THEN $4::timestamptz END,
198			schedule_failure = CASE WHEN $3 = 'sending' THEN NULL ELSE 'audience_empty' END,
199			updated_at = clock.app_now()
200			WHERE id = $1 AND status = ANY($2::text[])`,
201			id, fromStates(a), string(Target(a)), asOf)
202		if err != nil {
203			return false, fmt.Errorf("%s: %w", a, err)
204		}
205		if tag.RowsAffected() != 1 {
206			return false, fmt.Errorf("%s: the locked plan was not scheduled", a)
207		}
208		if err := tx.Commit(ctx); err != nil {
209			return false, fmt.Errorf("commit: %w", err)
210		}
211		return a == StartScheduled, nil
212	}
213	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/approve.go"
}
```

#### Araç sonucu

```
1	package campaign
2	
3	import (
4		"context"
5		"crypto/sha256"
6		"encoding/hex"
7		"encoding/json"
8		"errors"
9		"fmt"
10		"slices"
11		"strings"
12		"time"
13	
14		"github.com/jackc/pgx/v5"
15	
16		"scc/internal/apperr"
17		"scc/internal/content"
18		"scc/internal/dispatch"
19		"scc/internal/ids"
20		"scc/internal/jsonx"
21		"scc/internal/segment"
22		"scc/internal/textx"
23	)
24	
25	// ApproveInput is the body of POST /api/campaigns/{id}/approve: the ids of
26	// the warnings the person accepts and, when there are warnings, the reason
27	// (R12c, R13g).
28	type ApproveInput struct {
29		Acks []string `json:"acks"`
30		Note string   `json:"note"`
31	}
32	
33	// Readiness tells whether the campaign can be approved now (R13a, D8): what
34	// blocks it and which soft warnings approval must accept. It is measured in
35	// the audience of the moment.
36	type Readiness struct {
37		Ready    bool           `json:"ready"`
38		Blockers []Blocker      `json:"blockers"`
39		Warnings []ReadyWarning `json:"warnings"`
40	}
41	
42	// Blocker is a hard reason approval is refused, with the error it gives.
43	type Blocker struct {
44		Code   string         `json:"code"`
45		Params map[string]any `json:"params,omitempty"`
46		Errors []BlockerField `json:"errors,omitempty"`
47	}
48	
49	// BlockerField is one field error of a blocker (CONTENT_INVALID).
50	type BlockerField struct {
51		Path   string         `json:"path"`
52		Code   string         `json:"code"`
53		Params map[string]any `json:"params,omitempty"`
54	}
55	
56	// ReadyWarning is a soft finding of the audience or the content that
57	// approval must accept by its id.
58	type ReadyWarning struct {
59		ID     string         `json:"id"`
60		Source string         `json:"source"`
61		Code   string         `json:"code"`
62		Params map[string]any `json:"params,omitempty"`
63	}
64	
65	// Approval is the approval record (R13e): who, when, what was locked and
66	// which warnings were accepted with which reason.
67	type Approval struct {
68		ApprovedAt       time.Time      `json:"approved_at"`
69		ApprovedBy       string         `json:"approved_by"`
70		Channels         []string       `json:"channels"`
71		SMSFooter        string         `json:"sms_footer"`
72		AcceptedWarnings []ReadyWarning `json:"accepted_warnings"`
73		Note             *string        `json:"note"`
74	}
75	
76	// SendResult is the answer of POST /send: the campaign's new status and the
77	// frozen audience per approved channel, the messages the worker queues.
78	// It stays small: the send must answer quickly (R14a); the page reads the
79	// campaign afterwards.
80	type SendResult struct {
81		ID            string         `json:"id"`
82		Status        Status         `json:"status"`
83		Version       int            `json:"version"`
84		SendStartedAt time.Time      `json:"send_started_at"`
85		Queued        map[string]int `json:"queued"`
86	}
87	
88	// Actor is the fixed approver of the MVP (Y1, D10).
89	const Actor = "demo-operator"
90	
91	// MaxApprovalNote is the longest reason in code points after NFC (R13g).
92	const MaxApprovalNote = 500
93	
94	// channelOfField is the channel a content field goes out on; a path of
95	// another set ("/en/sms_text") goes by its last part.
96	var channelOfField = map[string]string{
97		content.FieldSMS: "sms", content.FieldSubject: "email", content.FieldBody: "email",
98	}
99	
100	func channelOfPath(path string) string {
101		return channelOfField[path[strings.LastIndex(path, "/")+1:]]
102	}
103	
104	// usedSet is the part of a version's sets the campaign writes for (D30), and
105	// the sets it lacks.
106	func usedSet(c Campaign, cv *ContentVersion) (content.Set, []string) {
107		all := cv.Set()
108		used := content.Set{}
109		var missing []string
110		for _, k := range content.SetKeys(c.ContentLanguages, c.ABTest) {
111			if t, ok := all[k]; ok {
112				used[k] = t
113			} else {
114				missing = append(missing, k)
115			}
116		}
117		return used, missing
118	}
119	
120	// readiness measures a draft against the audience of now (D8, D22): a
121	// running generation, a missing audience or content, nobody reachable, or a
122	// text that no longer fits the longest values block approval; the warnings
123	// of the audience and of the content must be accepted.
124	func (s *Service) readiness(ctx context.Context, q Query, c Campaign, seg *SegmentVersion, cv *ContentVersion, env content.Env) (*Readiness, error) {
125		r := &Readiness{Blockers: []Blocker{}, Warnings: []ReadyWarning{}}
126		if c.GenInProgress {
127			r.Blockers = append(r.Blockers, Blocker{Code: apperr.GenerationInProgress})
128		}
129		if seg == nil {
130			r.Blockers = append(r.Blockers, Blocker{Code: apperr.SegmentRequired})
131		} else {
132			counts, err := segment.Count(ctx, q, seg.Rule)
133			if err != nil {
134				return nil, err
135			}
136			reach := 0
137			for _, ch := range c.Channels {
138				reach += counts.Channel(ch).Reachable
139			}
140			if reach == 0 {
141				r.Blockers = append(r.Blockers, Blocker{Code: apperr.AudienceEmpty})
142			}
143			for _, w := range segment.Warnings(seg.Rule, counts) {
144				r.Warnings = append(r.Warnings, ReadyWarning{ID: w.ID, Source: "segment", Code: w.Code, Params: w.Params})
145			}
146		}
147		if cv == nil {
148			r.Blockers = append(r.Blockers, Blocker{Code: apperr.ContentRequired})
149		} else {
150			used, missing := usedSet(c, cv)
151			if len(missing) > 0 {
152				r.Blockers = append(r.Blockers, Blocker{Code: apperr.ContentSetsIncomplete, Params: map[string]any{"missing": missing}})
153			}
154			if seg != nil {
155				_, issues := content.CheckSet(used, env)
156				var fields []BlockerField
157				for _, is := range issues {
158					if slices.Contains(c.Channels, channelOfPath(is.Path)) {
159						fields = append(fields, BlockerField{Path: is.Path, Code: is.Code, Params: is.Params})
160					}
161				}
162				if len(fields) > 0 {
163					r.Blockers = append(r.Blockers, Blocker{Code: apperr.ContentInvalid, Errors: fields})
164				}
165			}
166			for _, w := range cv.Warnings {
167				r.Warnings = append(r.Warnings, ReadyWarning{ID: w.ID, Source: "content", Code: w.Code, Params: w.Params})
168			}
169		}
170		r.Ready = len(r.Blockers) == 0
171		return r, nil
172	}
173	
174	var blockerMessages = map[string]string{
175		apperr.GenerationInProgress:  "a generation is running for this campaign",
176		apperr.SegmentRequired:       "the campaign has no audience yet",
177		apperr.ContentRequired:       "the campaign has no content yet",
178		apperr.AudienceEmpty:         "nobody in the audience can be reached",
179		apperr.ContentInvalid:        "the content does not fit the audience of now",
180		apperr.ContentSetsIncomplete: "the content lacks a text set the campaign writes for",
181	}
182	
183	func (b Blocker) err() error {
184		e := apperr.New(b.Code, blockerMessages[b.Code])
185		if len(b.Errors) > 0 {
186			fields := make([]apperr.Field, len(b.Errors))
187			for i, f := range b.Errors {
188				fields[i] = apperr.Field{Path: f.Path, Code: f.Code, Params: f.Params}
189			}
190			e = e.WithFields(fields)
191		}
192		return e
193	}
194	
195	// Approve locks a draft for sending (R13, D8) at the version the person saw:
196	// the audience and content versions, the channel set, the SMS footer of now
197	// and the content digest; the accepted warnings and the reason go into the
198	// record. Approval does not change the version (architecture §4); a later
199	// edit drops it.
200	func (s *Service) Approve(ctx context.Context, tx pgx.Tx, id string, version int, in ApproveInput) (Detail, error) {
201		if !ids.Valid(id) {
202			return Detail{}, notFound()
203		}
204		// The schema counted the reason as sent; NFC can make it longer (Y4).
205		note := textx.TrimSpace(textx.NFC(in.Note))
206		if n := textx.Len(note); n > MaxApprovalNote {
207			return Detail{}, apperr.New(apperr.ValidationFailed, "the request body is invalid").WithFields([]apperr.Field{
208				{Path: "/note", Code: jsonx.CodeOutOfRange, Params: map[string]any{"max": MaxApprovalNote, "length": n}}})
209		}
210		if err := diagnose(ctx, tx, id, version, Approve); err != nil {
211			return Detail{}, err
212		}
213		d, err := s.detail(ctx, tx, id)
214		if err != nil {
215			return Detail{}, err
216		}
217		r := d.Readiness
218		if r == nil {
219			return Detail{}, fmt.Errorf("approve: no readiness for status %s", d.Status)
220		}
221		if !r.Ready {
222			return Detail{}, r.Blockers[0].err()
223		}
224		missing := []string{}
225		for _, w := range r.Warnings {
226			if !slices.Contains(in.Acks, w.ID) {
227				missing = append(missing, w.ID)
228			}
229		}
230		if len(missing) > 0 {
231			return Detail{}, apperr.New(apperr.WarningsNotAccepted, "every warning must be accepted").With("missing", missing)
232		}
233		if len(r.Warnings) > 0 && note == "" {
234			return Detail{}, apperr.New(apperr.ApprovalNoteRequired, "accepting warnings needs a reason")
235		}
236		var notePtr *string
237		if note != "" {
238			notePtr = &note
239		}
240		accepted, err := json.Marshal(r.Warnings)
241		if err != nil {
242			return Detail{}, err
243		}
244		digest, err := approvalDigest(d, s.messages.SMSFooter)
245		if err != nil {
246			return Detail{}, err
247		}
248		var got string
249		err = tx.QueryRow(ctx, `UPDATE campaigns SET status = $3, approved_version = version,
250			approved_segment_version_id = segment_version_id, approved_content_version_id = content_version_id,
251			approved_channels = channels, approved_sms_footer = $4, approved_digest = $5, accepted_warnings = $6::jsonb,
252			approved_by = $7, approved_at = clock.app_now(), approval_note = $8, updated_at = clock.app_now()
253			WHERE id = $1 AND version = $2 AND status = ANY($9::text[])
254			  AND (gen_lease_until IS NULL OR gen_lease_until <= clock.app_now())
255			  AND segment_version_id = $10 AND content_version_id = $11
256			RETURNING id::text`,
257			id, version, string(Target(Approve)), s.messages.SMSFooter, digest, accepted,
258			Actor, notePtr, fromStates(Approve), d.Segment.ID, d.Content.ID).Scan(&got)
259		if errors.Is(err, pgx.ErrNoRows) {
260			if err := diagnose(ctx, tx, id, version, Approve); err != nil {
261				return Detail{}, err
262			}
263			return Detail{}, apperr.New(apperr.GenerationInProgress, blockerMessages[apperr.GenerationInProgress])
264		}
265		if err != nil {
266			return Detail{}, fmt.Errorf("approve campaign: %w", err)
267		}
268		return s.detail(ctx, tx, id)
269	}
270	
271	// approvalDigest is the SHA-256 of what approval locks (architecture §4.2):
272	// brief, channels, link, SMS footer, the audience and content versions and
273	// the content's own digest.
274	func approvalDigest(d Detail, footer string) (string, error) {
275		b, err := json.Marshal(struct {
276			Brief            string   `json:"brief"`
277			Channels         []string `json:"channels"`
278			CTAURL           *string  `json:"cta_url"`
279			SMSFooter        string   `json:"sms_footer"`
280			SegmentVersionID string   `json:"segment_version_id"`
281			ContentVersionID string   `json:"content_version_id"`
282			ContentDigest    string   `json:"content_digest"`
283			// Languages beyond Turkish (D30); absent for a Turkish-only
284			// campaign, so its digest is the one it always had.
285			Languages []string `json:"content_languages,omitempty"`
286			ABTest    bool     `json:"ab_test,omitempty"`
287		}{d.Brief, d.Channels, d.CTAURL, textx.NFC(footer), d.Segment.ID, d.Content.ID, contentDigest(d), extraLanguages(d.ContentLanguages), d.ABTest})
288		if err != nil {
289			return "", err
290		}
291		sum := sha256.Sum256(b)
292		return hex.EncodeToString(sum[:]), nil
293	}
294	
295	func contentDigest(d Detail) string {
296		used, _ := usedSet(d.Campaign, d.Content)
297		return content.DigestSet(used)
298	}
299	
300	func extraLanguages(langs []string) []string {
301		if len(langs) <= 1 {
302			return nil
303		}
304		return langs
305	}
306	
307	// Send starts an approved campaign in one transaction (D13, D24): approved
308	// → sending at the version the person saw, and per approved channel the
309	// audience of that moment frozen as a list (Y5): the reachable people, one
310	// per address. Nobody reachable rolls it back (R4e). The worker creates the
311	// messages from the lists afterwards (Expand), so the answer stays small
312	// whatever the audience (R14a).
313	func (s *Service) Send(ctx context.Context, tx pgx.Tx, id string, version int) (SendResult, error) {
314		if !ids.Valid(id) {
315			return SendResult{}, notFound()
316		}
317		var (
318			segID    string
319			channels []string
320			asOf     time.Time
321		)
322		// A plan that did not start earlier leaves nothing behind (D28): no
323		// planned moment, so no delay on the dashboard.
324		err := tx.QueryRow(ctx, `UPDATE campaigns SET status = $3, send_started_at = clock.app_now(), updated_at = clock.app_now(),
325			send_at = NULL, schedule_estimate = NULL, schedule_failure = NULL
326			WHERE id = $1 AND version = $2 AND status = ANY($4::text[])
327			  AND (gen_lease_until IS NULL OR gen_lease_until <= clock.app_now())
328			RETURNING approved_segment_version_id::text, approved_channels, send_started_at`,
329			id, version, string(Target(Send)), fromStates(Send)).Scan(&segID, &channels, &asOf)
330		if errors.Is(err, pgx.ErrNoRows) {
331			if err := diagnose(ctx, tx, id, version, Send); err != nil {
332				return SendResult{}, err
333			}
334			return SendResult{}, apperr.New(apperr.GenerationInProgress, blockerMessages[apperr.GenerationInProgress])
335		}
336		if err != nil {
337			return SendResult{}, fmt.Errorf("start sending: %w", err)
338		}
339		queued, total, err := freezeAudiences(ctx, tx, id, segID, channels, asOf)
340		if err != nil {
341			return SendResult{}, err
342		}
343		if total == 0 {
344			return SendResult{}, apperr.New(apperr.AudienceEmpty, blockerMessages[apperr.AudienceEmpty])
345		}
346		return SendResult{ID: id, Status: Target(Send), Version: version, SendStartedAt: asOf, Queued: queued}, nil
347	}
348	
349	// freezeAudiences freezes, per approved channel, the reachable audience of
350	// asOf (Y5, D24): Send and a scheduled start (D28) do the same.
351	func freezeAudiences(ctx context.Context, tx pgx.Tx, id, segID string, channels []string, asOf time.Time) (map[string]int, int, error) {
352		seg, err := getSegmentVersion(ctx, tx, segID)
353		if err != nil {
354			return nil, 0, err
355		}
356		queued, total := map[string]int{}, 0
357		for _, ch := range segment.Channels {
358			if !slices.Contains(channels, ch.Name) {
359				continue
360			}
361			n, err := dispatch.Freeze(ctx, tx, id, ch, seg.Rule, asOf)
362			if err != nil {
363				return nil, 0, err
364			}
365			queued[ch.Name] = n
366			total += n
367		}
368		return queued, total, nil
369	}
370	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/expand.go"
}
```

#### Araç sonucu

```
1	package campaign
2	
3	import (
4		"context"
5		"errors"
6		"fmt"
7		"time"
8	
9		"github.com/jackc/pgx/v5"
10	
11		"scc/internal/dispatch"
12	)
13	
14	// Beginner is satisfied by pgxpool.Pool.
15	type Beginner interface {
16		Begin(ctx context.Context) (pgx.Tx, error)
17	}
18	
19	// Expand creates the messages of the campaigns whose send was accepted
20	// (R14a, D24), oldest first, each in a transaction of its own under a row
21	// lock that other workers skip: per approved channel the messages of the
22	// audience frozen by the send, then the campaign is marked expanded; the
23	// finalizer waits for that. A campaign whose expansion fails is rolled
24	// back and passed over until the next call, so it holds up no other. It
25	// returns the campaigns it expanded and the failures.
26	func Expand(ctx context.Context, db Beginner) ([]string, error) { return ExpandWith(ctx, db, nil) }
27	
28	// ExpandWith is Expand that passes over the campaigns b holds back and
29	// records the outcome of each in b.
30	func ExpandWith(ctx context.Context, db Beginner, b *Backoff) ([]string, error) {
31		var (
32			done []string
33			errs []error
34		)
35		failed := b.waiting()
36		for {
37			id, err := expandOne(ctx, db, failed)
38			if err != nil && id == "" {
39				return done, errors.Join(append(errs, err)...)
40			}
41			if err != nil {
42				failed = append(failed, id)
43				b.failed(id)
44				errs = append(errs, fmt.Errorf("expand campaign %s: %w", id, err))
45				continue
46			}
47			if id == "" {
48				return done, errors.Join(errs...)
49			}
50			b.succeeded(id)
51			done = append(done, id)
52		}
53	}
54	
55	// expandOne expands the oldest campaign that no other worker holds and that
56	// did not fail in this pass. It returns "" when none is left; with an error
57	// it returns the campaign it failed on, or "" when it could not pick one.
58	func expandOne(ctx context.Context, db Beginner, skip []string) (id string, err error) {
59		tx, err := db.Begin(ctx)
60		if err != nil {
61			return "", fmt.Errorf("expand: %w", err)
62		}
63		defer func() {
64			// The rollback runs even when the worker is stopping, but not for
65			// longer than the drain allows (R35a).
66			rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
67			defer cancel()
68			_ = tx.Rollback(rctx)
69		}()
70		if skip == nil {
71			skip = []string{}
72		}
73		var (
74			contentID string
75			channels  []string
76			now       time.Time
77		)
78		err = tx.QueryRow(ctx, `SELECT id::text, approved_content_version_id::text, approved_channels, clock.app_now()
79			FROM campaigns WHERE status = $1 AND expanded_at IS NULL AND id <> ALL($2::uuid[])
80			ORDER BY send_started_at, id LIMIT 1 FOR UPDATE SKIP LOCKED`, string(Sending), skip).
81			Scan(&id, &contentID, &channels, &now)
82		if errors.Is(err, pgx.ErrNoRows) {
83			return "", nil
84		}
85		if err != nil {
86			return "", fmt.Errorf("expand: %w", err)
87		}
88		// A panic from here on is this campaign's error (review A #1).
89		defer recovered(&err)
90		hook("expand", id)
91		for _, ch := range channels {
92			if _, err := dispatch.Enqueue(ctx, tx, id, contentID, ch, now); err != nil {
93				return id, err
94			}
95		}
96		if _, err := tx.Exec(ctx, `UPDATE campaigns SET expanded_at = clock.app_now(), updated_at = clock.app_now()
97			WHERE id = $1 AND expanded_at IS NULL`, id); err != nil {
98			return id, err
99		}
100		if err := tx.Commit(ctx); err != nil {
101			return id, err
102		}
103		return id, nil
104	}
105	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/backoff.go"
}
```

#### Araç sonucu

```
1	package campaign
2	
3	import (
4		"sync"
5		"time"
6	)
7	
8	// Backoff remembers the campaigns whose expansion or planned start failed
9	// (audit, group 1): each waits 1 s after its first failure, twice as long
10	// after each further one, at most 5 min, and is passed over meanwhile, so
11	// a campaign that keeps failing neither floods the log every tick nor
12	// holds back the ones behind it. A success forgets it. Safe for one loop;
13	// the mutex makes it safe for more.
14	type Backoff struct {
15		mu   sync.Mutex
16		wait map[string]backoffEntry
17		now  func() time.Time
18	}
19	
20	type backoffEntry struct {
21		until time.Time
22		delay time.Duration
23	}
24	
25	const (
26		backoffFirst = time.Second
27		backoffMax   = 5 * time.Minute
28	)
29	
30	// NewBackoff returns an empty Backoff.
31	func NewBackoff() *Backoff {
32		return &Backoff{wait: map[string]backoffEntry{}, now: time.Now}
33	}
34	
35	// waiting is the campaigns to pass over now; never nil (a NULL array in
36	// "id <> ALL($n)" would match nothing).
37	func (b *Backoff) waiting() []string {
38		if b == nil {
39			return []string{}
40		}
41		b.mu.Lock()
42		defer b.mu.Unlock()
43		now := b.now()
44		out := []string{}
45		for id, e := range b.wait {
46			if now.Before(e.until) {
47				out = append(out, id)
48			}
49		}
50		return out
51	}
52	
53	func (b *Backoff) failed(id string) {
54		if b == nil {
55			return
56		}
57		b.mu.Lock()
58		defer b.mu.Unlock()
59		d := backoffFirst
60		if e, ok := b.wait[id]; ok {
61			d = min(2*e.delay, backoffMax)
62		}
63		b.wait[id] = backoffEntry{until: b.now().Add(d), delay: d}
64	}
65	
66	func (b *Backoff) succeeded(id string) {
67		if b == nil {
68			return
69		}
70		b.mu.Lock()
71		defer b.mu.Unlock()
72		delete(b.wait, id)
73	}
74	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/dispatch/enqueue.go"
}
```

#### Araç sonucu

```
1	// Package dispatch is the message queue and its state machine (D1, D8): it
2	// freezes the audience of a send, queues its messages, leases them to the
3	// worker, prepares them, takes rate limit slots, sends them to the provider
4	// and records the result. It is the only package that writes message
5	// statuses.
6	package dispatch
7	
8	import (
9		"context"
10		"fmt"
11		"time"
12	
13		"github.com/jackc/pgx/v5"
14	
15		"scc/internal/segment"
16	)
17	
18	// Freeze records the audience of a send on one channel inside the send
19	// transaction (Y5, R14a, D24): the reachable people of the rule at asOf, the
20	// condition the counts use, one per address (the lowest user id of the
21	// people sharing it, Y8), with the address of that moment. It returns how
22	// many there are. The messages are created from this list later (Enqueue);
23	// the rule is not run again.
24	func Freeze(ctx context.Context, tx pgx.Tx, campaignID string, ch segment.Channel, r segment.Rule, asOf time.Time) (int, error) {
25		b := &segment.Builder{}
26		cid, name := b.Arg(campaignID), b.Arg(ch.Name)
27		where := segment.Where(b, r, asOf)
28		var n int
29		err := tx.QueryRow(ctx, `INSERT INTO send_audiences (campaign_id, channel, user_ids, addresses)
30			SELECT `+cid+`::uuid, `+name+`::text, coalesce(array_agg(x.id ORDER BY x.id), '{}'),
31			       coalesce(array_agg(x.address ORDER BY x.id), '{}')
32			FROM (SELECT DISTINCT ON (`+ch.Address+`) u.id, `+ch.Address+` AS address
33			      FROM users u
34			      WHERE `+where+` AND `+ch.Reachable()+`
35			      ORDER BY `+ch.Address+`, u.id) x
36			RETURNING cardinality(user_ids)`, b.Args()...).Scan(&n)
37		if err != nil {
38			return 0, fmt.Errorf("freeze %s audience: %w", ch.Name, err)
39		}
40		return n, nil
41	}
42	
43	// Enqueue creates the messages of a frozen audience (R4c, D3, D24) inside
44	// the worker's expansion transaction: one per person of the list, at the
45	// address of the send, with the personal values of now and message_id() as
46	// the id and the provider's idempotency key. A repeated expansion creates
47	// nothing twice. Consent and contact are checked again before sending
48	// (Prepare, R6c). Each message records its text set (D30): the English set
49	// for an English speaker when the campaign writes for English and the
50	// approved content has it, the Turkish one otherwise; with an A/B test,
51	// the B set of that language for the people whose md5 bucket is 1, the
52	// same on every channel. campaign.variantFor makes the same choice for the
53	// preview. It returns the number of messages
54	// created.
55	func Enqueue(ctx context.Context, tx pgx.Tx, campaignID, contentVersionID, channel string, at time.Time) (int, error) {
56		tag, err := tx.Exec(ctx, `INSERT INTO messages
57			(id, campaign_id, user_id, channel, address_norm, content_version_id, vars, status, next_attempt_at,
58			 created_at, updated_at, variant)
59			SELECT message_id($1::uuid, $2::text, a.id), $1::uuid, a.id, $2::text, a.address, $3::uuid,
60			       jsonb_build_object('first_name', u.first_name, 'last_name', u.last_name, 'city', coalesce(ct.display, '')),
61			       $4, $5::timestamptz, $5::timestamptz, $5::timestamptz,
62			       l.lang || CASE WHEN c.ab_test AND cv.variants ? (l.lang || '_b')
63			                 AND get_byte(decode(md5($1::uuid::text || ':' || a.id::text), 'hex'), 0) % 2 = 1 THEN '_b' ELSE '' END
64			FROM send_audiences s
65			CROSS JOIN LATERAL unnest(s.user_ids, s.addresses) AS a(id, address)
66			JOIN users u ON u.id = a.id
67			JOIN campaigns c ON c.id = s.campaign_id
68			JOIN content_versions cv ON cv.id = $3::uuid
69			CROSS JOIN LATERAL (SELECT CASE WHEN u.language = 'en' AND 'en' = ANY (c.content_languages) AND cv.variants ? 'en'
70			                               THEN 'en' ELSE 'tr' END AS lang) l
71			LEFT JOIN cities ct ON ct.code = u.city_code
72			WHERE s.campaign_id = $1::uuid AND s.channel = $2::text
73			ON CONFLICT DO NOTHING`, campaignID, channel, contentVersionID, string(Pending), at)
74		if err != nil {
75			return 0, fmt.Errorf("queue %s messages: %w", channel, err)
76		}
77		return int(tag.RowsAffected()), nil
78	}
79	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/worker/run.go"
}
```

#### Araç sonucu

```
1	package worker
2	
3	import (
4		"context"
5		"errors"
6		"log/slog"
7		"runtime/debug"
8		"sync"
9		"time"
10	
11		"scc/internal/campaign"
12		"scc/internal/dispatch"
13		"scc/internal/idem"
14		"scc/internal/logx"
15	)
16	
17	// Run expands, sends, finalizes and sweeps until ctx ends, then drains: the
18	// dispatcher gives back what waits for a slot and lets the requests in
19	// flight finish (R35a).
20	func Run(ctx context.Context, d Deps) error {
21		results := d.Results
22		if results == nil {
23			results = d.DB
24		}
25		expandEvery, finalizeEvery, sweepEvery := d.ExpandEvery, d.FinalizeEvery, d.SweepEvery
26		if expandEvery <= 0 {
27			expandEvery = 200 * time.Millisecond
28		}
29		if finalizeEvery <= 0 {
30			finalizeEvery = time.Second
31		}
32		if sweepEvery <= 0 {
33			sweepEvery = time.Minute
34		}
35		disp := dispatch.New(dispatch.Deps{Log: d.Log, Control: d.DB, Results: results, Provider: d.Provider, Config: d.Dispatch, Metrics: d.Send})
36		// A campaign whose expansion or planned start keeps failing waits
37		// longer each time instead of being tried every tick (audit, group 1).
38		expandBackoff, planBackoff := campaign.NewBackoff(), campaign.NewBackoff()
39		var wg sync.WaitGroup
40		wg.Add(4)
41		go func() {
42			defer wg.Done()
43			_ = disp.Run(ctx)
44		}()
45		go func() {
46			defer wg.Done()
47			every(ctx, d.Log, "expand", expandEvery, func() {
48				done, err := campaign.ExpandWith(ctx, results, expandBackoff)
49				if err != nil && ctx.Err() == nil {
50					d.Log.Error("expansion failed", "error", err.Error())
51					logPanics(d.Log, "expand", err)
52				}
53				for _, id := range done {
54					d.Log.Info("campaign expanded", "campaign_id", id)
55				}
56			})
57		}()
58		go func() {
59			defer wg.Done()
60			every(ctx, d.Log, "finalize", finalizeEvery, func() {
61				// D28: a scheduled campaign whose moment has come starts here,
62				// also one whose moment passed while nothing ran.
63				// One plan that fails does not hold back the others; the error
64				// names each campaign that did not start.
65				n, err := campaign.StartDueWith(ctx, d.DB, planBackoff)
66				if err != nil && ctx.Err() == nil {
67					d.Log.Error("starting scheduled campaigns failed", "error", err.Error())
68					logPanics(d.Log, "start", err)
69				}
70				if n > 0 {
71					d.Log.Info("scheduled campaigns started", "count", n)
72				}
73				done, err := campaign.Finalize(ctx, d.DB)
74				if err != nil && ctx.Err() == nil {
75					d.Log.Error("finalize failed", "error", err.Error())
76				}
77				for _, id := range done {
78					d.Log.Info("campaign completed", "campaign_id", id)
79				}
80			})
81		}()
82		go func() {
83			defer wg.Done()
84			every(ctx, d.Log, "sweep", sweepEvery, func() {
85				if _, err := idem.Sweep(ctx, d.DB, 24*time.Hour); err != nil && ctx.Err() == nil {
86					d.Log.Error("idempotency sweep failed", "error", err.Error())
87				}
88			})
89		}()
90		wg.Wait()
91		return nil
92	}
93	
94	// every runs f each period until ctx ends. A panic in f is logged and the
95	// loop goes on: one bad campaign does not take the worker down.
96	func every(ctx context.Context, log *slog.Logger, name string, period time.Duration, f func()) {
97		t := time.NewTicker(period)
98		defer t.Stop()
99		for {
100			select {
101			case <-ctx.Done():
102				return
103			case <-t.C:
104				guard(log, name, f)
105			}
106		}
107	}
108	
109	func guard(log *slog.Logger, name string, f func()) {
110		defer func() {
111			if r := recover(); r != nil {
112				log.Error("worker loop panicked", "loop", name, "panic", logx.PanicValue(r), "stack", string(debug.Stack()))
113			}
114		}()
115		f()
116	}
117	
118	// logPanics logs the stack of each campaign's panic in err (the error line
119	// names the campaign; the stack says where).
120	func logPanics(log *slog.Logger, loop string, err error) {
121		errs := []error{err}
122		if j, ok := err.(interface{ Unwrap() []error }); ok {
123			errs = j.Unwrap()
124		}
125		for _, e := range errs {
126			var p *campaign.PanicError
127			if errors.As(e, &p) {
128				log.Error("campaign work panicked", "loop", loop, "error", e.Error(), "stack", string(p.Stack))
129			}
130		}
131	}
132	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/dispatch/prepare.go"
}
```

#### Araç sonucu

```
1	package dispatch
2	
3	import (
4		"bytes"
5		"context"
6		"encoding/json"
7		"fmt"
8	
9		"github.com/jackc/pgx/v5"
10	
11		"scc/internal/content"
12		"scc/internal/segment"
13	)
14	
15	// RenderConfig is what rendering needs beyond the approved content.
16	type RenderConfig struct {
17		PublicBaseURL  string
18		UnsubscribeKey string
19	}
20	
21	// Ready is a prepared message: the exact request body it is sent with.
22	type Ready struct {
23		Leased
24		Payload []byte
25	}
26	
27	// Settle is a leased message that is not sent again; the provider's record
28	// of its key decides how it ends (D4): it crashed too often (S38), or its
29	// recipient withdrew after an attempt the provider may have accepted. Skip
30	// is the skip reason for when the provider has no record of it.
31	type Settle struct {
32		Leased
33		Skip string
34	}
35	
36	// add counts n messages.
37	func (e Ended) add(status, reason string, n int) {
38		if n > 0 {
39			e[[2]string{status, reason}] += n
40		}
41	}
42	
43	// Ended counts messages Prepare finished without a send, by status and
44	// reason, once their write committed (metrics, D25).
45	type Ended map[[2]string]int
46	
47	// Prepare re-checks consent and contact (R6c, S36), renders what is not
48	// rendered yet from the approved content, the values of the send and the
49	// frozen footer (R13d, Y4) and stores it once (D3, S21), then builds the
50	// request bodies. Messages that crashed too often are returned apart: they
51	// are not sent again (S38). Skips, render failures and renders are written
52	// under the lease token.
53	func Prepare(ctx context.Context, db DB, token string, batch []Leased, rc RenderConfig) (ready []Ready, settle []Settle, ended Ended, err error) {
54		ended = Ended{}
55		var check []Leased
56		for _, m := range batch {
57			if m.CrashCount >= 5 {
58				settle = append(settle, Settle{Leased: m})
59				continue
60			}
61			check = append(check, m)
62		}
63		if len(check) == 0 {
64			return nil, settle, nil, nil
65		}
66		ids := make([]string, len(check))
67		for i, m := range check {
68			ids[i] = m.ID
69		}
70		sms, email := segment.Channels[0], segment.Channels[1]
71		rows, err := db.Query(ctx, `SELECT m.id::text,
72			CASE m.channel WHEN 'sms' THEN `+sms.Consent+` IS TRUE ELSE `+email.Consent+` IS TRUE END,
73			CASE m.channel WHEN 'sms' THEN `+sms.Address+` ELSE `+email.Address+` END,
74			m.vars,
75			CASE WHEN m.variant = 'tr' THEN cv.sms_text ELSE cv.variants -> m.variant ->> 'sms_text' END,
76			CASE WHEN m.variant = 'tr' THEN cv.email_subject ELSE cv.variants -> m.variant ->> 'email_subject' END,
77			CASE WHEN m.variant = 'tr' THEN cv.email_body ELSE cv.variants -> m.variant ->> 'email_body' END,
78			c.approved_sms_footer, c.cta_url, m.variant
79			FROM messages m JOIN users u ON u.id = m.user_id JOIN campaigns c ON c.id = m.campaign_id
80			JOIN content_versions cv ON cv.id = m.content_version_id
81			WHERE m.id = ANY($1::uuid[]) AND m.lease_token = $2::uuid AND m.status = 'in_flight'`, ids, token)
82		if err != nil {
83			return nil, nil, nil, fmt.Errorf("prepare: %w", err)
84		}
85		type info struct {
86			consent bool
87			address *string
88			vars    map[string]string
89			tpl     content.Content
90			// missing: the message's set is not in the version (D30); the
91			// database refuses incomplete sets and Enqueue picks only sets that
92			// exist, so this does not happen; if it did, the message fails
93			// rather than going out in another language.
94			missing bool
95			footer  *string
96			cta     *string
97			variant string
98		}
99		infos := map[string]info{}
100		for rows.Next() {
101			var (
102				id string
103				i  info
104			)
105			var sms, subject, body *string
106			if err := rows.Scan(&id, &i.consent, &i.address, &i.vars, &sms, &subject, &body,
107				&i.footer, &i.cta, &i.variant); err != nil {
108				rows.Close()
109				return nil, nil, nil, fmt.Errorf("prepare: %w", err)
110			}
111			if sms == nil || subject == nil || body == nil {
112				i.missing = true
113			} else {
114				i.tpl = content.Content{SMSText: *sms, EmailSubject: *subject, EmailBody: *body}
115			}
116			infos[id] = i
117		}
118		rows.Close()
119		if err := rows.Err(); err != nil {
120			return nil, nil, nil, fmt.Errorf("prepare: %w", err)
121		}
122	
123		var (
124			skipIDs, skipReasons []string
125			limitIDs             []string
126			renderIDs            []string
127			renders              [][]byte
128		)
129		for _, m := range check {
130			i, ok := infos[m.ID]
131			if !ok {
132				continue // the lease was lost meanwhile
133			}
134			skip := ""
135			switch {
136			case !i.consent:
137				skip = "no_consent"
138			case i.address == nil || *i.address != m.Address:
139				skip = "invalid_contact"
140			}
141			if skip != "" {
142				// Not sent again either way. After an attempt the provider may
143				// have accepted, its record decides between sent and skipped
144				// (D4): the dashboard must not say skipped for a message that
145				// went out.
146				if m.Ambiguous {
147					settle = append(settle, Settle{Leased: m, Skip: skip})
148				} else {
149					skipIDs, skipReasons = append(skipIDs, m.ID), append(skipReasons, skip)
150				}
151				continue
152			}
153			rendered := m.Rendered
154			if rendered == nil && i.missing {
155				limitIDs = append(limitIDs, m.ID)
156				continue
157			}
158			if rendered == nil {
159				footer := ""
160				if i.footer != nil {
161					footer = *i.footer
162				}
163				unsubscribe := ""
164				if m.Channel == "email" {
165					unsubscribe = content.UnsubscribeURL(rc.PublicBaseURL, rc.UnsubscribeKey, m.ID)
166				}
167				// The message's own set and language (D30).
168				r, err := content.MessageLang(m.Channel, i.tpl, i.vars, footer, i.cta, unsubscribe, content.LangOf(i.variant))
169				if err == nil {
170					rendered, err = encode(r)
171				}
172				// A message that cannot be rendered fails on its own (render
173				// limit): it does not send the whole batch back again and
174				// again (audit, group 1).
175				if err != nil {
176					limitIDs = append(limitIDs, m.ID)
177					continue
178				}
179				renderIDs, renders = append(renderIDs, m.ID), append(renders, rendered)
180			}
181			payload, err := body(m.Address, rendered)
182			if err != nil {
183				limitIDs = append(limitIDs, m.ID)
184				continue
185			}
186			ready = append(ready, Ready{Leased: m, Payload: payload})
187		}
188	
189		if len(skipIDs) > 0 {
190			rows, err := db.Query(ctx, `UPDATE messages m SET status = $4, reason = v.reason, lease_token = NULL,
191				updated_at = clock.app_now()
192				FROM unnest($1::uuid[], $2::text[]) v(id, reason)
193				WHERE m.id = v.id AND m.lease_token = $3::uuid AND m.status = ANY($5::text[])
194				RETURNING m.reason`,
195				skipIDs, skipReasons, token, string(Target(ActSkip)), sources(ActSkip))
196			if err != nil {
197				return nil, nil, nil, fmt.Errorf("skip: %w", err)
198			}
199			reasons, err := pgx.CollectRows(rows, pgx.RowTo[string])
200			if err != nil {
201				return nil, nil, ended, fmt.Errorf("skip: %w", err)
202			}
203			for _, r := range reasons {
204				ended.add(string(Target(ActSkip)), r, 1)
205			}
206		}
207		if len(limitIDs) > 0 {
208			tag, err := db.Exec(ctx, `UPDATE messages SET status = $3, reason = 'render_limit', lease_token = NULL,
209				updated_at = clock.app_now()
210				WHERE id = ANY($1::uuid[]) AND lease_token = $2::uuid AND status = ANY($4::text[])`,
211				limitIDs, token, string(Target(ActFail)), sources(ActFail))
212			if err != nil {
213				return nil, nil, ended, fmt.Errorf("render limit: %w", err)
214			}
215			ended.add(string(Target(ActFail)), "render_limit", int(tag.RowsAffected()))
216		}
217		if len(renderIDs) > 0 {
218			stored, err := db.Query(ctx, `UPDATE messages m SET rendered = v.r, updated_at = clock.app_now()
219				FROM unnest($1::uuid[], $2::jsonb[]) v(id, r)
220				WHERE m.id = v.id AND m.lease_token = $3::uuid AND m.status = 'in_flight' AND m.rendered IS NULL
221				RETURNING m.id::text`, renderIDs, renders, token)
222			if err != nil {
223				return nil, nil, ended, fmt.Errorf("store renders: %w", err)
224			}
225			kept, err := pgx.CollectRows(stored, pgx.RowTo[string])
226			if err != nil {
227				return nil, nil, ended, fmt.Errorf("store renders: %w", err)
228			}
229			// Only what is stored goes out: a lost lease drops its render.
230			keep := map[string]bool{}
231			for _, id := range kept {
232				keep[id] = true
233			}
234			fresh := map[string]bool{}
235			for _, id := range renderIDs {
236				fresh[id] = true
237			}
238			out := ready[:0]
239			for _, r := range ready {
240				if !fresh[r.ID] || keep[r.ID] {
241					out = append(out, r)
242				}
243			}
244			ready = out
245		}
246		return ready, settle, ended, nil
247	}
248	
249	// encode is the stored form of a rendered message (the rendered column).
250	func encode(r content.Rendered) ([]byte, error) {
251		var b bytes.Buffer
252		enc := json.NewEncoder(&b)
253		enc.SetEscapeHTML(false)
254		if err := enc.Encode(r); err != nil {
255			return nil, err
256		}
257		return bytes.TrimRight(b.Bytes(), "\n"), nil
258	}
259	
260	// body is the request body: the address and the rendered fields, always in
261	// the same order, so every attempt sends the same bytes (D3).
262	func body(to string, rendered []byte) ([]byte, error) {
263		var r content.Rendered
264		if err := json.Unmarshal(rendered, &r); err != nil {
265			return nil, fmt.Errorf("rendered message: %w", err)
266		}
267		var b bytes.Buffer
268		enc := json.NewEncoder(&b)
269		enc.SetEscapeHTML(false)
270		err := enc.Encode(struct {
271			To      string `json:"to"`
272			Text    string `json:"text,omitempty"`
273			Subject string `json:"subject,omitempty"`
274			Body    string `json:"body,omitempty"`
275		}{to, r.Text, r.Subject, r.Body})
276		if err != nil {
277			return nil, err
278		}
279		return bytes.TrimRight(b.Bytes(), "\n"), nil
280	}
281	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/state.go"
}
```

#### Araç sonucu

```
1	// Package campaign owns the campaign lifecycle: the state machine, the
2	// repository and the service behind the API. Campaign status changes only
3	// here, through the transition table and one conditional (CAS) UPDATE per
4	// transition (D8, CLAUDE.md invariants).
5	package campaign
6	
7	import "slices"
8	
9	// Status is a campaign state (D8).
10	type Status string
11	
12	// Statuses.
13	const (
14		Draft                 Status = "draft"
15		Approved              Status = "approved"
16		Scheduled             Status = "scheduled"
17		Sending               Status = "sending"
18		Completed             Status = "completed"
19		CompletedWithFailures Status = "completed_with_failures"
20	)
21	
22	// Action is a transition trigger.
23	type Action string
24	
25	// Actions. An edit covers brief, channel set, segment and content changes,
26	// including LLM generations; on an approved campaign it drops the approval.
27	const (
28		Edit           Action = "edit"
29		Approve        Action = "approve"
30		Send           Action = "send"
31		Schedule       Action = "schedule"        // plan an approved campaign (D28)
32		Unschedule     Action = "unschedule"      // cancel the plan
33		StartScheduled Action = "start_scheduled" // the worker starts a due plan
34		ScheduleFailed Action = "schedule_failed" // a due plan with nobody reachable
35		FinalizeOK     Action = "finalize_ok"
36		FinalizeFailed Action = "finalize_failed"
37	)
38	
39	type transition struct {
40		from []Status
41		to   Status
42	}
43	
44	// transitions is the single transition table (architecture §5). Every status
45	// write uses it: the CAS condition is "status IN from", the new value is to.
46	var transitions = map[Action]transition{
47		Edit:           {from: []Status{Draft, Approved}, to: Draft},
48		Approve:        {from: []Status{Draft}, to: Approved},
49		Send:           {from: []Status{Approved}, to: Sending},
50		Schedule:       {from: []Status{Approved}, to: Scheduled},
51		Unschedule:     {from: []Status{Scheduled}, to: Approved},
52		StartScheduled: {from: []Status{Scheduled}, to: Sending},
53		ScheduleFailed: {from: []Status{Scheduled}, to: Approved},
54		FinalizeOK:     {from: []Status{Sending}, to: Completed},
55		FinalizeFailed: {from: []Status{Sending}, to: CompletedWithFailures},
56	}
57	
58	// Statuses lists every status.
59	var Statuses = []Status{Draft, Approved, Scheduled, Sending, Completed, CompletedWithFailures}
60	
61	// Actions lists every action.
62	var Actions = []Action{Edit, Approve, Send, Schedule, Unschedule, StartScheduled, ScheduleFailed, FinalizeOK, FinalizeFailed}
63	
64	// Allowed reports whether action a is allowed in status s.
65	func Allowed(s Status, a Action) bool {
66		t, ok := transitions[a]
67		return ok && slices.Contains(t.from, s)
68	}
69	
70	// Target returns the status after action a.
71	func Target(a Action) Status { return transitions[a].to }
72	
73	// fromStates returns the CAS condition values of a.
74	func fromStates(a Action) []string {
75		t := transitions[a]
76		out := make([]string, len(t.from))
77		for i, s := range t.from {
78			out[i] = string(s)
79		}
80		return out
81	}
82	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/schedule.go"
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
93	
```

### Araç çağrısı: Grep

```
{
 "pattern": "func \\(a \\*API\\) withReplay|Idempotent-Replayed|func storedJSON",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/api/campaigns.go:98:func (a *API) withReplay(w http.ResponseWriter, r *http.Request, scope string, body []byte, run func(tx pgx.Tx) (idem.Stored, error)) {
backend/internal/api/campaigns.go:135:const ReplayedHeader = "Idempotent-Replayed"
backend/internal/api/campaigns.go:149:func storedJSON(status, version int, v any) (idem.Stored, error) {
backend/internal/api/schedule_test.go:453:	if first.header.Get("Idempotent-Replayed") != "" || again.header.Get("Idempotent-Replayed") != "true" {
backend/internal/api/schedule_test.go:454:		t.Fatalf("replay header: first %q, again %q", first.header.Get("Idempotent-Replayed"), again.header.Get("Idempotent-Replayed"))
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
451	
```

### Araç çağrısı: Grep

```
{
 "pattern": "func diagnose|func \\(s \\*Service\\) Patch|CampaignScheduled",
 "path": "~/Desktop/case_study_claude/backend/internal/campaign",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/campaign/repo.go:245:func diagnose(ctx context.Context, q Query, id string, version int, a Action) error {
backend/internal/campaign/repo.go:263:		return apperr.New(apperr.CampaignScheduled, "the campaign is scheduled; cancel the plan first")
backend/internal/campaign/service.go:192:func (s *Service) Patch(ctx context.Context, id string, version int, in PatchInput) (Detail, error) {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/repo.go"
}
```

#### Araç sonucu

```
1	package campaign
2	
3	import (
4		"context"
5		"encoding/json"
6		"errors"
7		"fmt"
8		"strconv"
9		"strings"
10		"time"
11	
12		"github.com/jackc/pgx/v5"
13	
14		"scc/internal/apperr"
15		"scc/internal/llm"
16		"scc/internal/segment"
17		"scc/internal/textx"
18	)
19	
20	// Campaign is one campaigns row.
21	type Campaign struct {
22		ID               string         `json:"id"`
23		Brief            string         `json:"brief"`
24		Channels         []string       `json:"channels"`
25		CTAURL           *string        `json:"cta_url"`
26		Status           Status         `json:"status"`
27		Version          int            `json:"version"`
28		SegmentVersionID *string        `json:"-"`
29		ContentVersionID *string        `json:"-"`
30		ApprovedVersion  *int           `json:"-"`
31		ApprovedAt       *time.Time     `json:"-"`
32		ApprovedChannels []string       `json:"-"`
33		ApprovedFooter   *string        `json:"-"`
34		ApprovedBy       *string        `json:"-"`
35		ApprovalNote     *string        `json:"-"`
36		AcceptedWarnings []ReadyWarning `json:"-"`
37		GenLeaseUntil    *time.Time     `json:"-"`
38		GenInProgress    bool           `json:"-"`
39		SendStartedAt    *time.Time     `json:"send_started_at"`
40		CompletedAt      *time.Time     `json:"completed_at"`
41		CreatedAt        time.Time      `json:"created_at"`
42		UpdatedAt        time.Time      `json:"updated_at"`
43		// Schedule is the plan of a scheduled send (D28): set while scheduled,
44		// kept after the start (the delay is SendStartedAt - SendAt) and when a
45		// plan could not start (Failure); nil when never planned or cancelled.
46		Schedule *SendPlan `json:"schedule"`
47		// ContentLanguages are the languages the campaign writes for (D30,
48		// R54): Turkish always, English on request; a recipient gets the set
49		// of their language.
50		ContentLanguages []string `json:"content_languages"`
51		// ABTest asks for a second text set per language (D30, R53); each
52		// language's recipients are split in two.
53		ABTest bool `json:"ab_test"`
54	}
55	
56	// SendPlan is a planned send (D28).
57	type SendPlan struct {
58		SendAt time.Time `json:"send_at"`
59		// Estimate is the reachable audience per approved channel when the
60		// plan was made; the send freezes the audience of its start.
61		Estimate map[string]int `json:"estimate"`
62		// Failure is why a due plan did not start: audience_empty.
63		Failure *string `json:"failure"`
64	}
65	
66	// Query is satisfied by pgxpool.Pool and pgx.Tx.
67	type Query interface {
68		QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
69		Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
70	}
71	
72	const campaignColumns = `id::text, brief, channels, cta_url, status, version, segment_version_id::text,
73		content_version_id::text, approved_version, approved_at, approved_channels, approved_sms_footer, approved_by,
74		approval_note, accepted_warnings, gen_lease_until, send_started_at, completed_at,
75		created_at, updated_at, coalesce(gen_lease_until > clock.app_now(), false),
76		send_at, schedule_estimate, schedule_failure, content_languages, ab_test`
77	
78	func scanCampaign(row pgx.Row) (Campaign, error) {
79		var (
80			c        Campaign
81			status   string
82			accepted []byte
83			sendAt   *time.Time
84			estimate []byte
85			failure  *string
86		)
87		err := row.Scan(&c.ID, &c.Brief, &c.Channels, &c.CTAURL, &status, &c.Version, &c.SegmentVersionID,
88			&c.ContentVersionID, &c.ApprovedVersion, &c.ApprovedAt, &c.ApprovedChannels, &c.ApprovedFooter, &c.ApprovedBy,
89			&c.ApprovalNote, &accepted, &c.GenLeaseUntil, &c.SendStartedAt, &c.CompletedAt,
90			&c.CreatedAt, &c.UpdatedAt, &c.GenInProgress, &sendAt, &estimate, &failure, &c.ContentLanguages, &c.ABTest)
91		c.Status = Status(status)
92		if err == nil && accepted != nil {
93			err = json.Unmarshal(accepted, &c.AcceptedWarnings)
94		}
95		if err == nil && sendAt != nil {
96			c.Schedule = &SendPlan{SendAt: *sendAt, Estimate: map[string]int{}, Failure: failure}
97			if estimate != nil {
98				err = json.Unmarshal(estimate, &c.Schedule.Estimate)
99			}
100		}
101		return c, err
102	}
103	
104	func notFound() error { return apperr.New(apperr.NotFound, "campaign not found") }
105	
106	// insert creates a draft campaign at version 1 ("[*] → draft").
107	func insert(ctx context.Context, tx pgx.Tx, id, brief string, channels []string, cta *string, languages []string, ab bool) (Campaign, error) {
108		if languages == nil {
109			languages = []string{"tr"}
110		}
111		c, err := scanCampaign(tx.QueryRow(ctx,
112			`INSERT INTO campaigns (id, brief, channels, cta_url, status, version, content_languages, ab_test) VALUES ($1, $2, $3, $4, $5, 1, $6, $7)
113			 RETURNING `+campaignColumns, id, brief, channels, cta, string(Draft), languages, ab))
114		if err != nil {
115			return Campaign{}, fmt.Errorf("insert campaign: %w", err)
116		}
117		return c, nil
118	}
119	
120	// get reads a campaign.
121	func get(ctx context.Context, q Query, id string) (Campaign, error) {
122		c, err := scanCampaign(q.QueryRow(ctx, "SELECT "+campaignColumns+" FROM campaigns WHERE id = $1", id))
123		if errors.Is(err, pgx.ErrNoRows) {
124			return Campaign{}, notFound()
125		}
126		if err != nil {
127			return Campaign{}, fmt.Errorf("read campaign: %w", err)
128		}
129		return c, nil
130	}
131	
132	// assign is one column change of an edit. Columns are whitelisted constants.
133	type assign struct {
134		column string
135		value  any
136	}
137	
138	func setBrief(v string) assign           { return assign{"brief", v} }
139	func setChannels(v []string) assign      { return assign{"channels", v} }
140	func setCTAURL(v *string) assign         { return assign{"cta_url", v} }
141	func setLanguages(v []string) assign     { return assign{"content_languages", v} }
142	func setABTest(v bool) assign            { return assign{"ab_test", v} }
143	func setSegmentVersion(id string) assign { return assign{"segment_version_id", id} }
144	func setContentVersion(id string) assign { return assign{"content_version_id", id} }
145	
146	// edit applies an Edit transition with one conditional UPDATE (D8, D13): the
147	// row changes only if it still has the version the client saw and a status
148	// that allows editing. The version goes up, the status becomes draft and any
149	// approval is dropped (S5, S6).
150	func edit(ctx context.Context, tx pgx.Tx, id string, version int, changes []assign) (Campaign, error) {
151		return update(ctx, tx, id, version, "", changes)
152	}
153	
154	// editLeased is edit for the result of an LLM generation: the row must also
155	// still carry the generation's lease token, and the lease is released in the
156	// same statement.
157	func editLeased(ctx context.Context, tx pgx.Tx, id string, version int, token string, changes []assign) (Campaign, error) {
158		return update(ctx, tx, id, version, token, changes)
159	}
160	
161	func update(ctx context.Context, tx pgx.Tx, id string, version int, token string, changes []assign) (Campaign, error) {
162		args := []any{id, version, fromStates(Edit), string(Target(Edit))}
163		set, where := "", ""
164		for _, a := range changes {
165			args = append(args, a.value)
166			set += a.column + " = $" + strconv.Itoa(len(args)) + ", "
167		}
168		if token != "" {
169			args = append(args, token)
170			set += "gen_lease_token = NULL, gen_lease_until = NULL, "
171			where = " AND gen_lease_token = $" + strconv.Itoa(len(args))
172		}
173		sql := "UPDATE campaigns SET " + set + `version = version + 1, status = $4,
174			approved_version = NULL, approved_segment_version_id = NULL, approved_content_version_id = NULL,
175			approved_channels = NULL, approved_sms_footer = NULL, approved_digest = NULL, accepted_warnings = NULL,
176			approved_by = NULL, approved_at = NULL, approval_note = NULL,
177			send_at = NULL, schedule_estimate = NULL, schedule_failure = NULL, updated_at = clock.app_now()
178			WHERE id = $1 AND version = $2 AND status = ANY($3::text[])` + where + `
179			RETURNING ` + campaignColumns
180		c, err := scanCampaign(tx.QueryRow(ctx, sql, args...))
181		if errors.Is(err, pgx.ErrNoRows) {
182			if err := diagnose(ctx, tx, id, version, Edit); err != nil {
183				return Campaign{}, err
184			}
185			if token != "" {
186				// Version and status match: the lease was lost (it expired
187				// and another generation took it).
188				return Campaign{}, apperr.New(apperr.GenerationInProgress, "another generation holds the campaign")
189			}
190			return Campaign{}, apperr.New(apperr.VersionConflict, "the campaign changed since it was read")
191		}
192		if err != nil {
193			return Campaign{}, fmt.Errorf("edit campaign: %w", err)
194		}
195		return c, nil
196	}
197	
198	// lease is what a generation works on, read in the statement that took the
199	// lease: nothing can change it while the lease and the version hold.
200	type lease struct {
201		brief            string
202		channels         []string
203		cta              *string
204		segmentVersionID *string
205		languages        []string
206		ab               bool
207	}
208	
209	// acquireLease takes the generation lease (R33d) at the version the client
210	// saw, if the status allows editing and no live lease exists.
211	func acquireLease(ctx context.Context, q Query, id string, version int, token string) (lease, error) {
212		var l lease
213		err := q.QueryRow(ctx, `UPDATE campaigns
214			SET gen_lease_token = $3, gen_lease_until = clock.app_now() + make_interval(secs => $4)
215			WHERE id = $1 AND version = $2 AND status = ANY($5::text[])
216			  AND (gen_lease_until IS NULL OR gen_lease_until <= clock.app_now())
217			RETURNING brief, channels, cta_url, segment_version_id::text, content_languages, ab_test`, id, version, token, LeaseDuration, fromStates(Edit)).
218			Scan(&l.brief, &l.channels, &l.cta, &l.segmentVersionID, &l.languages, &l.ab)
219		if errors.Is(err, pgx.ErrNoRows) {
220			if err := diagnose(ctx, q, id, version, Edit); err != nil {
221				return lease{}, err
222			}
223			return lease{}, apperr.New(apperr.GenerationInProgress, "a generation is already running for this campaign")
224		}
225		if err != nil {
226			return lease{}, fmt.Errorf("acquire generation lease: %w", err)
227		}
228		return l, nil
229	}
230	
231	// releaseLease frees the lease if this generation still holds it.
232	func releaseLease(ctx context.Context, q Query, id, token string) error {
233		var released string
234		err := q.QueryRow(ctx, `UPDATE campaigns SET gen_lease_token = NULL, gen_lease_until = NULL
235			WHERE id = $1 AND gen_lease_token = $2 RETURNING id::text`, id, token).Scan(&released)
236		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
237			return fmt.Errorf("release generation lease: %w", err)
238		}
239		return nil
240	}
241	
242	// diagnose explains a CAS miss: unknown campaign, stale version (S7) or a
243	// status that does not allow the action (R34b). It returns nil when version
244	// and status match, i.e. another condition of the CAS failed.
245	func diagnose(ctx context.Context, q Query, id string, version int, a Action) error {
246		var (
247			current int
248			status  string
249		)
250		err := q.QueryRow(ctx, "SELECT version, status FROM campaigns WHERE id = $1", id).Scan(&current, &status)
251		if errors.Is(err, pgx.ErrNoRows) {
252			return notFound()
253		}
254		if err != nil {
255			return fmt.Errorf("read campaign: %w", err)
256		}
257		if current != version {
258			return apperr.New(apperr.VersionConflict, "the campaign changed since it was read").
259				With("current_version", current).With("status", status)
260		}
261		if Status(status) == Scheduled && !Allowed(Scheduled, a) {
262			// D28: a planned campaign is not edited or sent at once.
263			return apperr.New(apperr.CampaignScheduled, "the campaign is scheduled; cancel the plan first")
264		}
265		if !Allowed(Status(status), a) {
266			return apperr.New(apperr.InvalidTransition, "the action is not allowed in this status").
267				With("status", status).With("action", string(a))
268		}
269		return nil
270	}
271	
272	// SegmentVersion is one immutable segment_versions row.
273	type SegmentVersion struct {
274		ID        string            `json:"id"`
275		Seq       int               `json:"seq"`
276		Source    string            `json:"source"`
277		LLMCallID *string           `json:"-"`
278		Rule      segment.Rule      `json:"rule"`
279		Counts    segment.Counts    `json:"counts"`
280		Warnings  []segment.Warning `json:"warnings"`
281		LLM       *LLMInfo          `json:"llm,omitempty"`
282		CreatedAt time.Time         `json:"created_at"`
283	}
284	
285	// insertSegmentVersion appends a version. seq is the next number of the
286	// campaign; the caller holds the campaign row lock (its edit ran first in the
287	// same transaction), so concurrent inserts cannot pick the same number.
288	func insertSegmentVersion(ctx context.Context, tx pgx.Tx, campaignID string, v *SegmentVersion) error {
289		err := tx.QueryRow(ctx,
290			`INSERT INTO segment_versions (id, campaign_id, seq, rule, source, llm_call_id, counts, warnings)
291			 SELECT $1, $2, coalesce(max(seq), 0) + 1, $3, $4, $5, $6, $7 FROM segment_versions WHERE campaign_id = $2
292			 RETURNING seq, created_at`,
293			v.ID, campaignID, v.Rule, v.Source, v.LLMCallID, v.Counts, v.Warnings).Scan(&v.Seq, &v.CreatedAt)
294		if err != nil {
295			return fmt.Errorf("insert segment version: %w", err)
296		}
297		return nil
298	}
299	
300	func getSegmentVersion(ctx context.Context, q Query, id string) (SegmentVersion, error) {
301		var (
302			v                            SegmentVersion
303			attempt                      *int
304			provider, model, servedModel *string
305			fallbackUsed                 *bool
306		)
307		err := q.QueryRow(ctx,
308			`SELECT sv.id::text, sv.seq, sv.source, sv.llm_call_id::text, sv.rule, sv.counts, sv.warnings, sv.created_at,
309			        lc.attempt, lc.provider, lc.model, lc.served_model, lc.fallback_used
310			 FROM segment_versions sv LEFT JOIN llm_calls lc ON lc.id = sv.llm_call_id
311			 WHERE sv.id = $1`, id).
312			Scan(&v.ID, &v.Seq, &v.Source, &v.LLMCallID, &v.Rule, &v.Counts, &v.Warnings, &v.CreatedAt,
313				&attempt, &provider, &model, &servedModel, &fallbackUsed)
314		if err != nil {
315			return SegmentVersion{}, fmt.Errorf("read segment version: %w", err)
316		}
317		if attempt != nil {
318			// The accepted call is the run's last: its number is the attempt count.
319			v.LLM = &LLMInfo{Attempts: *attempt, Provider: deref(provider), Model: deref(model),
320				ServedModel: deref(servedModel), FallbackUsed: fallbackUsed != nil && *fallbackUsed}
321		}
322		return v, nil
323	}
324	
325	func deref(s *string) string {
326		if s == nil {
327			return ""
328		}
329		return *s
330	}
331	
332	// insertLLMCall records one LLM attempt (R32). Only the raw output, never a
333	// prompt with personal data, is stored; the output is data for audit. Text
334	// from the model or the API may carry U+0000, which Postgres text and jsonb
335	// cannot store: it becomes U+FFFD, so the record never fails on it.
336	func insertLLMCall(ctx context.Context, q Query, campaignID string, a llm.Attempt) error {
337		var issues any
338		if len(a.Issues) > 0 {
339			clean := make([]map[string]any, len(a.Issues))
340			for i, is := range a.Issues {
341				m := map[string]any{"path": noNUL(is.Path), "code": is.Code}
342				if len(is.Params) > 0 {
343					m["params"] = scrubNUL(is.Params)
344				}
345				clean[i] = m
346			}
347			issues = clean
348		}
349		// U+FFFD is three bytes: the raw output is cut again to the limit.
350		a.RawOutput = textx.TruncateBytes(noNUL(a.RawOutput), llm.MaxRawOutput)
351		a.ServedModel, a.StopReason = noNUL(a.ServedModel), noNUL(a.StopReason)
352		a.RefusalCategory, a.ErrorCode = noNUL(a.RefusalCategory), noNUL(a.ErrorCode)
353		var id string
354		err := q.QueryRow(ctx, `INSERT INTO llm_calls (id, campaign_id, step, run_id, attempt, kind, provider, prompt_version,
355				model, served_model, fallback_used, effort, stream, latency_ms, http_status, input_tokens, output_tokens,
356				stop_reason, refusal_category, outcome, error_code, validation_errors, raw_output, first_event_ms)
357			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24)
358			RETURNING id::text`,
359			a.ID, campaignID, a.Step, a.RunID, a.Number, a.Kind, a.Provider, a.PromptVersion,
360			a.Model, nullable(a.ServedModel), a.FallbackUsed, a.Effort, a.Stream, a.Latency.Milliseconds(),
361			nullableInt(a.HTTPStatus), nullableInt(int(a.InputTokens)), nullableInt(int(a.OutputTokens)),
362			nullable(a.StopReason), nullable(a.RefusalCategory), a.Outcome, nullable(a.ErrorCode), issues,
363			nullable(a.RawOutput), firstEventMS(a)).Scan(&id)
364		if err != nil {
365			return fmt.Errorf("insert llm call: %w", err)
366		}
367		return nil
368	}
369	
370	// firstEventMS is the time to the first streamed byte (R32a); unstreamed
371	// calls have none.
372	func firstEventMS(a llm.Attempt) any {
373		if !a.Stream || a.FirstEvent <= 0 {
374			return nil
375		}
376		return a.FirstEvent.Milliseconds()
377	}
378	
379	func noNUL(s string) string { return strings.ReplaceAll(s, "\x00", "\uFFFD") }
380	
381	// scrubNUL applies noNUL to every string inside a decoded JSON value.
382	func scrubNUL(v any) any {
383		switch t := v.(type) {
384		case string:
385			return noNUL(t)
386		case []string:
387			out := make([]string, len(t))
388			for i, s := range t {
389				out[i] = noNUL(s)
390			}
391			return out
392		case []any:
393			out := make([]any, len(t))
394			for i, x := range t {
395				out[i] = scrubNUL(x)
396			}
397			return out
398		case map[string]any:
399			out := make(map[string]any, len(t))
400			for k, x := range t {
401				out[noNUL(k)] = scrubNUL(x)
402			}
403			return out
404		default:
405			return v
406		}
407	}
408	
409	func nullable(s string) *string {
410		if s == "" {
411			return nil
412		}
413		return &s
414	}
415	
416	func nullableInt(n int) *int {
417		if n == 0 {
418			return nil
419		}
420		return &n
421	}
422	
423	// Summary is one row of the campaign list.
424	type Summary struct {
425		ID        string    `json:"id"`
426		Brief     string    `json:"brief_excerpt"`
427		Status    Status    `json:"status"`
428		Channels  []string  `json:"channels"`
429		Version   int       `json:"version"`
430		CreatedAt time.Time `json:"created_at"`
431		UpdatedAt time.Time `json:"updated_at"`
432		// SendAt is the planned moment of a scheduled campaign (D28).
433		SendAt *time.Time `json:"send_at"`
434	}
435	
436	func list(ctx context.Context, q Query, limit int, after *cursor, status string) ([]Summary, error) {
437		args := []any{limit, status}
438		where := "WHERE ($2 = '' OR status = $2)"
439		if after != nil {
440			args = append(args, after.CreatedAt, after.ID)
441			where += " AND (created_at, id) < ($3, $4)"
442		}
443		rows, err := q.Query(ctx, `SELECT id::text, brief, status, channels, version, created_at, updated_at,
444			       CASE WHEN status = 'scheduled' THEN send_at END
445			FROM campaigns `+where+` ORDER BY created_at DESC, id DESC LIMIT $1`, args...)
446		if err != nil {
447			return nil, fmt.Errorf("list campaigns: %w", err)
448		}
449		return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Summary, error) {
450			var (
451				s      Summary
452				status string
453			)
454			err := row.Scan(&s.ID, &s.Brief, &status, &s.Channels, &s.Version, &s.CreatedAt, &s.UpdatedAt, &s.SendAt)
455			s.Status = Status(status)
456			return s, err
457		})
458	}
459	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/live/live.go"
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
201		interval time.Duration
202		log      *slog.Logger
203	
204		mu    sync.Mutex
205		feeds map[string]*feed
206	}
207	
208	type feed struct {
209		subs map[chan Snapshot]struct{}
210		last *Snapshot
211		key  string
212		seq  int64
213		stop context.CancelFunc
214	}
215	
216	// NewHub returns a hub polling every interval (500 ms in production).
217	func NewHub(db Querier, interval time.Duration, log *slog.Logger) *Hub {
218		return &Hub{db: db, interval: interval, log: log, feeds: map[string]*feed{}}
219	}
220	
221	// Subscribe returns a channel that receives the campaign's snapshots: the
222	// latest one at once (if known), then each change. A slow subscriber only
223	// ever misses intermediate snapshots, never the latest. Call cancel to stop.
224	func (h *Hub) Subscribe(campaignID string) (<-chan Snapshot, func()) {
225		ch := make(chan Snapshot, 1)
226		h.mu.Lock()
227		f, ok := h.feeds[campaignID]
228		if !ok {
229			ctx, stop := context.WithCancel(context.Background())
230			f = &feed{subs: map[chan Snapshot]struct{}{}, stop: stop}
231			h.feeds[campaignID] = f
232			go h.poll(ctx, campaignID, f)
233		}
234		f.subs[ch] = struct{}{}
235		if f.last != nil {
236			ch <- *f.last
237		}
238		h.mu.Unlock()
239	
240		return ch, func() {
241			h.mu.Lock()
242			defer h.mu.Unlock()
243			delete(f.subs, ch)
244			if len(f.subs) == 0 && h.feeds[campaignID] == f {
245				f.stop()
246				delete(h.feeds, campaignID)
247			}
248		}
249	}
250	
251	func (h *Hub) poll(ctx context.Context, campaignID string, f *feed) {
252		t := time.NewTicker(h.interval)
253		defer t.Stop()
254		for {
255			h.once(ctx, campaignID, f)
256			select {
257			case <-ctx.Done():
258				return
259			case <-t.C:
260			}
261		}
262	}
263	
264	func (h *Hub) once(ctx context.Context, campaignID string, f *feed) {
265		// A database that does not answer is unreadable too: the read is given
266		// up after a few polls (review C #6).
267		rctx, cancel := context.WithTimeout(ctx, readPolls*h.interval)
268		defer cancel()
269		s, err := Read(rctx, h.db, campaignID)
270		if err != nil {
271			var ae *apperr.Error
272			if errors.As(err, &ae) || ctx.Err() != nil {
273				return
274			}
275			h.log.Warn("snapshot poll failed", "campaign_id", campaignID, "error", err.Error())
276			// The viewers are told once that the numbers have stopped, with the
277			// last ones read, instead of a dashboard that still says "live".
278			h.mu.Lock()
279			defer h.mu.Unlock()
280			if f.last == nil {
281				return
282			}
283			s = *f.last
284			s.Stale = true
285			h.publish(f, s)
286			return
287		}
288		h.mu.Lock()
289		defer h.mu.Unlock()
290		h.publish(f, s)
291	}
292	
293	// publish sends s to the subscribers when it differs from the last one; the
294	// caller holds h.mu.
295	func (h *Hub) publish(f *feed, s Snapshot) {
296		if k := s.key(); k != f.key {
297			f.seq++
298			s.Seq = f.seq
299			f.key = k
300			f.last = &s
301			for sub := range f.subs {
302				select { // keep only the latest snapshot in the buffer
303				case <-sub:
304				default:
305				}
306				sub <- s
307			}
308		}
309	}
310	
```

### Araç çağrısı: Grep

```
{
 "pattern": "v-html|innerHTML|insertAdjacentHTML|\\.length\\b|toLowerCase|toUpperCase|\\.trim\\(\\)",
 "path": "~/Desktop/case_study_claude/web/src",
 "output_mode": "content",
 "-n": true,
 "glob": "!**/__tests__/**"
}
```

#### Araç sonucu

```
web/src/api/sse.ts:24:      if (m[0] === '\r' && m.index === this.buf.length - 1) break
web/src/api/sse.ts:26:      this.buf = this.buf.slice(m.index + m[0].length)
web/src/api/sse.ts:28:        if (this.data.length > 0) out.push({ event: this.event || 'message', data: this.data.join('\n') })
web/src/components/ApprovalPanel.vue:34:const needsNote = computed(() => warnings.value.length > 0)
web/src/components/ApprovalPanel.vue:85:        v-if="blockers.length"
web/src/components/ApprovalPanel.vue:95:          <ul v-if="b.errors?.length">
web/src/components/ApprovalPanel.vue:106:        v-if="warnings.length"
web/src/components/ApprovalPanel.vue:168:      <ul v-if="d.approval.accepted_warnings.length">
web/src/components/CampaignSummary.vue:25:const warnings = computed(() => props.campaign.readiness?.warnings.length ?? 0)
web/src/components/CampaignSummary.vue:57:  if (blockers.value.length) return { text: 'Metni sınırların içine getirin', target: '#step-content', ready: true }
web/src/components/ChannelToggles.vue:27:        :disabled="disabled || (channels.length === 1 && channels.includes(name))"
web/src/components/CharCounter.vue:6:// Counts code points after NFC, like the backend (Y4); String.length would
web/src/components/ContentEditor.vue:71:  props.keys.length > 1 && props.keys.some((k) => {
web/src/components/ContentEditor.vue:122:  const at = el?.selectionStart ?? value.length
web/src/components/ContentEditor.vue:128:    el.setSelectionRange(at + token.length, at + token.length)
web/src/components/ContentEditor.vue:146:      others.length
web/src/components/ContentEditor.vue:166:      v-if="keys.length > 1"
web/src/components/ContentPanel.vue:142:        <ul v-if="lastDiscard.errors.length">
web/src/components/ContentPanel.vue:152:        v-if="keys.length > 1"
web/src/components/ContentWarnings.vue:13:    v-if="warnings.length"
web/src/components/ErrorBanner.vue:72:    <ul v-if="error.errors.length">
web/src/components/LLMCallsPanel.vue:71:      v-if="calls && calls.length === 0"
web/src/components/LLMCallsPanel.vue:78:      v-if="calls && calls.length"
web/src/components/LLMCallsPanel.vue:101:          v-if="c.validation_errors.length"
web/src/components/LiveDraft.vue:33:    last = m.index + m[0].length
web/src/components/LiveDraft.vue:35:  if (last < template.length) out.push({ text: template.slice(last) })
web/src/components/RecipientPreview.vue:67:        v-if="preview && !selected && sets.length > 1"
web/src/components/SegmentWarnings.vue:12:    v-if="warnings.length"
web/src/components/SendDashboard.vue:67:  if (!h.length) return ''
web/src/components/SendDashboard.vue:69:  const x0 = (span - h.length) * step
web/src/components/SendDashboard.vue:75:  const n = history.value[ch].length
web/src/components/SendDashboard.vue:314:      v-if="snap && !snap.expanding && variantRows.length"
web/src/components/SendDashboard.vue:366:        v-if="Object.keys(snap.failure_reasons).length"
web/src/components/SendDashboard.vue:378:        v-if="Object.keys(snap.skip_reasons).length"
web/src/components/SendDashboard.vue:390:        v-if="!Object.keys(snap.failure_reasons).length && !Object.keys(snap.skip_reasons).length"
web/src/components/StepRail.vue:31:  const warnings = c.readiness?.warnings.length ?? 0
web/src/components/StepRail.vue:36:    brief: `${[...c.brief].length} karakter`,
web/src/text/count.ts:2:// number of Unicode code points of the NFC form. String.length counts UTF-16
web/src/text/count.ts:3:// units ("🌸".length is 2) and must not be used for limits. Both sides are
web/src/text/count.ts:19:  return [...s.normalize('NFC')].length
web/src/text/count.ts:68:  return { encoding: 'ucs2', units: text.length, parts: parts(text.length, 70, 67) }
web/src/text/count.ts:95:    last = start + m[0].length
web/src/text/title.ts:23:  if (runes.length <= max) return first
web/src/text/title.ts:25:  let cut = head.length
web/src/text/title.ts:26:  for (let i = head.length - 1; i > 20; i--) {
web/src/text/title.ts:40:  return trimSpace(text.slice(first.length).replace(/^[.!?]/u, ''))
web/src/views/CampaignListView.vue:97:      v-if="loading && !items.length"
web/src/views/CampaignListView.vue:106:      v-else-if="!error && !items.length"
web/src/views/CampaignListView.vue:119:      v-if="items.length"
web/src/views/NewCampaignView.vue:55:  return n >= 10 && n <= 2000 && channels.value.length > 0
web/src/views/NewCampaignView.vue:167:        >{{ channels.length ? 'Oluşturmak için en az 10 karakterlik bir istek yazın.' : 'En az bir kanal seçin.' }}</span>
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
42	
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
5	import { istanbulShortTime } from '../i18n/tr'
6	
7	// Where the campaign is (D29): Brief → Kitle → İçerik → Onay → Gönderim.
8	// A step is done, the one to work on, open or locked; each links to its
9	// panel. Derived from the campaign alone, so it is never out of date.
10	const props = defineProps<{ campaign: CampaignDetail }>()
11	
12	type State = 'done' | 'now' | 'open' | 'locked'
13	interface Step {
14	  key: string
15	  label: string
16	  note: string
17	  state: State
18	  /** The panel it links to; none when that panel is not on the page. */
19	  target: string | null
20	}
21	
22	const fmt = new Intl.NumberFormat('tr-TR')
23	
24	const steps = computed<Step[]>(() => {
25	  const c = props.campaign
26	  const started = ['sending', 'completed', 'completed_with_failures'].includes(c.status)
27	  const approved = c.status === 'approved' || c.status === 'scheduled' || started
28	  const reach = c.segment
29	    ? c.channels.map((ch) => `${fmt.format(c.segment?.counts[ch].reachable ?? 0)} ${ch === 'sms' ? 'SMS' : 'e-posta'}`).join(' · ')
30	    : 'Henüz çıkarılmadı'
31	  const warnings = c.readiness?.warnings.length ?? 0
32	  const done = { brief: true, audience: c.segment != null, content: c.content != null, approval: approved, send: c.status.startsWith('completed') }
33	  const order = ['brief', 'audience', 'content', 'approval', 'send'] as const
34	  const current = order.find((k) => !done[k]) ?? 'send'
35	  const notes: Record<(typeof order)[number], string> = {
36	    brief: `${[...c.brief].length} karakter`,
37	    audience: reach,
38	    content: c.content ? 'Hazır' : c.segment ? 'Sırada' : 'Kitleden sonra',
39	    approval: approved
40	      ? c.status === 'scheduled' ? 'Planlandı' : 'Onaylandı'
41	      : warnings ? `${warnings} uyarı kabul bekliyor` : 'Sırada',
42	    send: started
43	      ? c.status === 'sending' ? 'Sürüyor' : 'Bitti'
44	      : c.status === 'scheduled' && c.schedule ? `Plan: ${istanbulShortTime(c.schedule.send_at)}` : 'Onaydan sonra',
45	  }
46	  const labels = { brief: 'Brief', audience: 'Kitle', content: 'İçerik', approval: 'Onay', send: 'Gönderim' }
47	  return order.map((k) => ({
48	    key: k,
49	    label: labels[k],
50	    note: notes[k],
51	    state: k === current && !(k === 'send' && done.send) ? 'now' : done[k] ? 'done' : k === 'send' && !approved ? 'locked' : 'open',
52	    // Before the send there is no dashboard; after it, no approval panel.
53	    target: (k === 'send' && !started) || (k === 'approval' && started) ? null : `#step-${k}`,
54	  }))
55	})
56	</script>
57	
58	<template>
59	  <nav
60	    class="steps"
61	    aria-label="Kampanya adımları"
62	    data-test="steps"
63	  >
64	    <component
65	      :is="s.target ? 'a' : 'span'"
66	      v-for="(s, i) in steps"
67	      :key="s.key"
68	      :href="s.target ?? undefined"
69	      class="step"
70	      :class="s.state"
71	      :aria-current="s.state === 'now' ? 'step' : undefined"
72	      :data-test="`step-${s.key}`"
73	    >
74	      <span
75	        class="n"
76	        aria-hidden="true"
77	      >{{ s.state === 'done' ? '✓' : i + 1 }}</span>
78	      <span class="t">
79	        <strong>{{ s.label }}</strong>
80	        <small class="num">{{ s.note }}</small>
81	      </span>
82	    </component>
83	  </nav>
84	</template>
85	
86	<style scoped>
87	.steps {
88	  display: grid;
89	  grid-template-columns: repeat(5, minmax(0, 1fr));
90	  background: var(--surface);
91	  border: 1px solid var(--line);
92	  border-radius: var(--radius);
93	  overflow: hidden;
94	}
95	.step {
96	  display: flex;
97	  gap: 0.6rem;
98	  align-items: center;
99	  padding: 0.7rem 0.85rem;
100	  border-right: 1px solid var(--line);
101	  color: var(--muted);
102	  text-decoration: none;
103	  min-width: 0;
104	}
105	a.step:hover {
106	  background: var(--sunken);
107	}
108	.step:last-child {
109	  border-right: 0;
110	}
111	.n {
112	  flex: none;
113	  width: 24px;
114	  height: 24px;
115	  border-radius: 50%;
116	  display: grid;
117	  place-items: center;
118	  font-size: 0.75rem;
119	  font-weight: 700;
120	  background: var(--sunken);
121	}
122	.t {
123	  display: grid;
124	  min-width: 0;
125	}
126	.t strong {
127	  color: var(--fg);
128	  font-size: 0.9rem;
129	}
130	.t small {
131	  white-space: nowrap;
132	  overflow: hidden;
133	  text-overflow: ellipsis;
134	  font-size: 0.75rem;
135	}
136	.done .n {
137	  background: var(--ok);
138	  color: var(--surface);
139	}
140	.now {
141	  background: var(--accent-soft);
142	  box-shadow: inset 0 -3px 0 var(--accent);
143	}
144	.now .n {
145	  background: var(--accent);
146	  color: var(--accent-ink);
147	}
148	.locked {
149	  opacity: 0.55;
150	}
151	@media (max-width: 640px) {
152	  .step {
153	    flex-direction: column;
154	    gap: 0.25rem;
155	    padding: 0.55rem 0.2rem;
156	    text-align: center;
157	  }
158	  .t small {
159	    display: none;
160	  }
161	  .t strong {
162	    font-size: 0.75rem;
163	  }
164	}
165	</style>
166	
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
62	  // The answer of an action: a repeated one (the first answer was lost) may
63	  // be older than the campaign is now, so the campaign is read again
64	  // (audit, group 3).
65	  async function settleAnswer(id: string, r: { data: CampaignDetail; replayed: boolean }): Promise<void> {
66	    if (!r.replayed) {
67	      settle(id, r.data)
68	      return
69	    }
70	    if (detail.value?.id === id) await refresh()
71	  }
72	
73	  // Each load is numbered; only the latest one lands (a slow answer for the
74	  // campaign opened before does not replace the one opened after).
75	  let loads = 0
76	  async function load(id: string): Promise<void> {
77	    const n = ++loads
78	    if (detail.value?.id !== id) {
79	      // The page now shows another campaign: the run of the one left behind
80	      // is not this page's, and nothing of it stays on screen to be acted
81	      // on while the next one loads (audit, group 2).
82	      content.value = idleRun()
83	      detail.value = null
84	    }
85	    loading.value = true
86	    try {
87	      const d = (await request<CampaignDetail>(`/api/campaigns/${id}`)).data
88	      if (n !== loads) return
89	      detail.value = d
90	      error.value = null
91	    } catch (e) {
92	      if (n !== loads) return
93	      detail.value = null
94	      error.value = toApiError(e)
95	    } finally {
96	      if (n === loads) loading.value = false
97	    }
98	  }
99	
100	  async function patch(changes: CampaignChanges): Promise<void> {
101	    const current = detail.value
102	    if (!current) return
103	    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}`, {
104	      method: 'PATCH',
105	      body: changes,
106	      ifMatch: current.version,
107	    })
108	    settle(current.id, r.data)
109	    if (changes.brief !== undefined && current.segment && changes.brief !== current.brief) {
110	      briefChangedAfterAudience.value = current.id
111	    }
112	  }
113	
114	  // Re-reads the campaign without touching the loading and error state, to
115	  // follow a generation running in another tab. A failure keeps the current
116	  // view; the next refresh tries again.
117	  async function refresh(): Promise<void> {
118	    const current = detail.value
119	    if (!current) return
120	    try {
121	      settle(current.id, (await request<CampaignDetail>(`/api/campaigns/${current.id}`)).data)
122	    } catch {
123	      // keep what is shown
124	    }
125	  }
126	
127	  // The LLM turns the brief into the audience rule (R2). The version the
128	  // user saw goes along: an edit made meanwhile wins (D13).
129	  // The campaign whose audience is being generated here; the page of
130	  // another campaign is not busy with it.
131	  const generatingFor = ref<string | null>(null)
132	  const generating = computed(() => generatingFor.value !== null && generatingFor.value === detail.value?.id)
133	  // When this tab's audience generation started, and the error of one that
134	  // ended while its page was not shown: the panel picks both up when it
135	  // mounts again (audit, group 2).
136	  const generatingSince = ref(0)
137	  const segmentError = ref<{ id: string; error: ApiError } | null>(null)
138	  // A brief saved after the audience was made: the audience may no longer
139	  // fit it (audit, group 2). Per campaign, for this page's life.
140	  const briefChangedAfterAudience = ref<string | null>(null)
141	  // R8d: the content editor holds unsaved changes; approval waits for them.
142	  const contentDirty = ref(false)
143	  async function generateSegment(): Promise<void> {
144	    const current = detail.value
145	    if (!current || generating.value) return
146	    generatingFor.value = current.id
147	    generatingSince.value = Date.now()
148	    segmentError.value = null
149	    try {
150	      const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/segment`, {
151	        method: 'POST',
152	        body: {},
153	        ifMatch: current.version,
154	      })
155	      settle(current.id, r.data)
156	      if (briefChangedAfterAudience.value === current.id) briefChangedAfterAudience.value = null
157	    } catch (e) {
158	      segmentError.value = { id: current.id, error: toApiError(e) }
159	      throw e
160	    } finally {
161	      if (generatingFor.value === current.id) generatingFor.value = null
162	    }
163	  }
164	
165	  // Values corrected by a person go through the same validator (Y7, R5c).
166	  async function putSegment(input: SegmentInput): Promise<void> {
167	    const current = detail.value
168	    if (!current) return
169	    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/segment`, {
170	      method: 'PUT',
171	      body: input,
172	      ifMatch: current.version,
173	    })
174	    settle(current.id, r.data)
175	    if (briefChangedAfterAudience.value === current.id) briefChangedAfterAudience.value = null
176	  }
177	
178	  const idleRun = (): ContentRun => ({ status: 'idle', attempt: 0, draft: emptyTexts(), drafts: {}, active: 'tr', discarded: [], error: null })
179	  const content = ref<ContentRun>(idleRun())
180	
181	  // Streams the content generation (R7): the draft fills as the model writes;
182	  // a discarded draft is cleared; only the validated result replaces the
183	  // campaign (R7c). Without a terminal event the stream broke (NETWORK).
184	  async function generateContent(): Promise<void> {
185	    const current = detail.value
186	    const run = content.value
187	    if (!current || run.status === 'waiting' || run.status === 'streaming') return
188	    content.value = { status: 'waiting', attempt: 1, draft: emptyTexts(), drafts: {}, active: 'tr', discarded: [], error: null }
189	    // This run; when the person opens another campaign the page gets a new
190	    // one, and what still arrives here is dropped.
191	    const mine = content.value
192	    const isMine = () => content.value === mine
193	    let ended = false
194	    try {
195	      await postSSE(`/api/campaigns/${current.id}/content`, { body: {}, ifMatch: current.version }, (e) => {
196	        if (!isMine()) return
197	        const data = JSON.parse(e.data) as Record<string, unknown>
198	        const r = content.value
199	        const n = Number(data.n ?? 0)
200	        switch (e.event) {
201	          case 'attempt':
202	            if (n > r.attempt) {
203	              r.attempt = n
204	              r.draft = emptyTexts()
205	              r.drafts = {}
206	              r.status = 'waiting'
207	            }
208	            break
209	          case 'field_delta':
210	            if (n === r.attempt || n === 0) {
211	              // "en__sms_text" is the English set's SMS (D30).
212	              const [key, name] = String(data.field).includes('__') ? String(data.field).split('__') : ['tr', String(data.field)]
213	              const field = name as ContentField
214	              const target = key === 'tr' ? r.draft : (r.drafts[key ?? ''] ??= emptyTexts())
215	              if (field in target) {
216	                target[field] += String(data.text ?? '')
217	                r.active = key ?? 'tr'
218	              }
219	              r.status = 'streaming'
220	            }
221	            break
222	          case 'draft_discarded':
223	            r.discarded.push({ n, reason: String(data.reason ?? ''), errors: (data.errors as FieldError[] | null) ?? [] })
224	            if (n === r.attempt) {
225	              r.draft = emptyTexts()
226	              r.drafts = {}
227	            }
228	            break
229	          case 'result':
230	            settle(current.id, data as unknown as CampaignDetail)
231	            r.status = 'done'
232	            ended = true
233	            break
234	          case 'error':
235	            r.status = 'error'
236	            r.error = errorFromEvent(data)
237	            ended = true
238	            break
239	        }
240	      })
241	      if (!ended && isMine()) {
242	        content.value.status = 'error'
243	        content.value.error = new ApiError(0, 'NETWORK', 'the stream ended early')
244	      }
245	    } catch (e) {
246	      if (!isMine()) return
247	      content.value.status = 'error'
248	      content.value.error = toApiError(e)
249	    }
250	  }
251	
252	  // The wait of a RATE_LIMITED error is over: the error box goes away (R36g).
253	  function dismissContentError(): void {
254	    if (content.value.status === 'error') content.value = idleRun()
255	  }
256	
257	  /**
258	   * "Tekrar dene" after a failed generation reads the campaign first (R39c,
259	   * D13). True when the fresh campaign is the answer: the failure was a
260	   * version conflict, or a broken stream had saved its result after all; the
261	   * error is cleared then. False when a new generation should start: it goes
262	   * with the version just read.
263	   */
264	  async function refreshForContentRetry(): Promise<boolean> {
265	    const failed = content.value.error?.code
266	    const before = detail.value?.content?.id ?? null
267	    await refresh()
268	    if (failed === 'VERSION_CONFLICT' || (detail.value?.content?.id ?? null) !== before) {
269	      content.value = idleRun()
270	      return true
271	    }
272	    return false
273	  }
274	
275	  // One Idempotency-Key per action, kept until the action succeeds: a retry
276	  // after a lost answer repeats the same request and gets the server's first
277	  // answer instead of acting twice (R39b, D13).
278	  const actionKeys = new Map<string, string>()
279	  function actionKey(action: string): string {
280	    let key = actionKeys.get(action)
281	    if (!key) {
282	      key = newIdempotencyKey()
283	      actionKeys.set(action, key)
284	    }
285	    return key
286	  }
287	
288	  // Approval locks the campaign at the version the person saw; every
289	  // warning is accepted by its id, with the reason (R13, R13g).
290	  async function approve(acks: string[], note: string): Promise<void> {
291	    const current = detail.value
292	    if (!current) return
293	    const body = note === '' ? { acks } : { acks, note }
294	    const action = `approve:${current.id}:${current.version}:${JSON.stringify(body)}`
295	    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/approve`, {
296	      method: 'POST',
297	      body,
298	      ifMatch: current.version,
299	      idempotencyKey: actionKey(action),
300	    })
301	    actionKeys.delete(action)
302	    await settleAnswer(current.id, r)
303	  }
304	
305	  // Send queues the approved campaign (R14a); the page reads it again for the
306	  // dashboard.
307	  async function send(): Promise<SendResult | null> {
308	    const current = detail.value
309	    if (!current) return null
310	    const action = `send:${current.id}:${current.version}`
311	    const r = await request<SendResult>(`/api/campaigns/${current.id}/send`, {
312	      method: 'POST',
313	      body: {},
314	      ifMatch: current.version,
315	      idempotencyKey: actionKey(action),
316	    })
317	    actionKeys.delete(action)
318	    await refresh()
319	    return r.data
320	  }
321	
322	  // D28: plan an approved campaign for a later moment (send_at with its
323	  // offset), or cancel the plan; both at the version the person saw.
324	  async function schedule(sendAt: string): Promise<void> {
325	    const current = detail.value
326	    if (!current) return
327	    const action = `schedule:${current.id}:${current.version}:${sendAt}`
328	    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/schedule`, {
329	      method: 'POST',
330	      body: { send_at: sendAt },
331	      ifMatch: current.version,
332	      idempotencyKey: actionKey(action),
333	    })
334	    actionKeys.delete(action)
335	    await settleAnswer(current.id, r)
336	  }
337	
338	  // The cancel names the plan seen: one made since in another tab is not
339	  // cancelled (VERSION_CONFLICT). A retry after a lost answer keeps its key.
340	  async function unschedule(): Promise<void> {
341	    const current = detail.value
342	    if (!current?.schedule) return
343	    const sendAt = current.schedule.send_at
344	    const action = `unschedule:${current.id}:${current.version}:${sendAt}`
345	    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/schedule`, {
346	      method: 'DELETE',
347	      body: { send_at: sendAt },
348	      ifMatch: current.version,
349	      idempotencyKey: actionKey(action),
350	    })
351	    actionKeys.delete(action)
352	    await settleAnswer(current.id, r)
353	  }
354	
355	  // Texts written or edited by a person go through the same checks (R11).
356	  async function putContent(texts: ContentInput): Promise<void> {
357	    const current = detail.value
358	    if (!current) return
359	    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/content`, {
360	      method: 'PUT',
361	      body: texts,
362	      ifMatch: current.version,
363	    })
364	    settle(current.id, r.data)
365	  }
366	
367	  // R32d: every recorded model call of the open campaign, oldest first.
368	  async function loadLLMCalls(): Promise<LLMCall[]> {
369	    const current = detail.value
370	    if (!current) throw new ApiError(0, 'NOT_FOUND', 'no campaign')
371	    return (await request<{ calls: LLMCall[] }>(`/api/campaigns/${current.id}/llm-calls`)).data.calls
372	  }
373	
374	  async function loadPreview(userId?: number): Promise<Preview> {
375	    const current = detail.value
376	    if (!current) throw new ApiError(0, 'NOT_FOUND', 'no campaign')
377	    const q = userId ? `?user_id=${userId}` : ''
378	    return (await request<Preview>(`/api/campaigns/${current.id}/preview${q}`)).data
379	  }
380	
381	  return {
382	    detail, loading, error, load, refresh, patch, contentDirty,
383	    generating, generateSegment, putSegment,
384	    generatingSince, segmentError, briefChangedAfterAudience,
385	    content, generateContent, refreshForContentRetry, dismissContentError, putContent, loadPreview, loadLLMCalls,
386	    approve, send, schedule, unschedule,
387	  }
388	})
389	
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
177	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/logx/logx.go"
}
```

#### Araç sonucu

```
1	// Package logx builds the JSON loggers used by every service.
2	//
3	// Before a record is written:
4	//   - attributes whose key names a credential (authorization, password,
5	//     secret, token, or an api, hmac, signing or private key) are replaced with
6	//     [REDACTED];
7	//   - attributes whose key names personal data (email, phone, msisdn, e164,
8	//     recipient), or that sit in a group with such a name, are masked: an
9	//     e-mail address keeps its first letter and its domain, a phone number its
10	//     last two digits (R36e).
11	//
12	// Matching is by key, so a careless log call cannot leak a secret or a
13	// recipient into container logs or exported AI session transcripts (D16).
14	// Free text, such as an error message, is not inspected: never put personal
15	// data there.
16	package logx
17	
18	import (
19		"fmt"
20		"io"
21		"log/slog"
22		"regexp"
23		"runtime"
24		"strings"
25		"unicode/utf8"
26	
27		"scc/internal/textx"
28	)
29	
30	// Redacted replaces the value of a sensitive attribute.
31	const Redacted = "[REDACTED]"
32	
33	var (
34		credentialKey = regexp.MustCompile(`(?i)(^|[_.-])(authorization|password|passwd|secret|token|(api|hmac|signing|private)[_-]?key)($|[_.-])`)
35		personalKey   = regexp.MustCompile(`(?i)(^|[_.-])(e[_-]?mail|phone|msisdn|e164|recipient)($|[_.-])`)
36	)
37	
38	// New returns a JSON logger that writes to w at the given level and tags every
39	// record with the service name.
40	func New(w io.Writer, level, service string) (*slog.Logger, error) {
41		lvl, err := ParseLevel(level)
42		if err != nil {
43			return nil, err
44		}
45		h := slog.NewJSONHandler(w, &slog.HandlerOptions{Level: lvl, ReplaceAttr: redact})
46		return slog.New(h).With("service", service), nil
47	}
48	
49	// ParseLevel parses debug, info, warn or error (case-insensitive).
50	func ParseLevel(s string) (slog.Level, error) {
51		switch textx.LowerASCII(strings.TrimSpace(s)) {
52		case "debug":
53			return slog.LevelDebug, nil
54		case "", "info":
55			return slog.LevelInfo, nil
56		case "warn", "warning":
57			return slog.LevelWarn, nil
58		case "error":
59			return slog.LevelError, nil
60		}
61		return 0, fmt.Errorf("invalid LOG_LEVEL %q: want debug, info, warn or error", s)
62	}
63	
64	// IsSensitiveKey reports whether an attribute key is treated as a credential.
65	func IsSensitiveKey(key string) bool {
66		return credentialKey.MatchString(key)
67	}
68	
69	// IsPersonalKey reports whether an attribute key is treated as personal data.
70	func IsPersonalKey(key string) bool {
71		return personalKey.MatchString(key)
72	}
73	
74	func redact(groups []string, a slog.Attr) slog.Attr {
75		kind := a.Value.Kind()
76		if kind == slog.KindBool || kind == slog.KindGroup {
77			return a // flags such as anthropic_api_key_set, and groups (their attributes come one by one)
78		}
79		if IsSensitiveKey(a.Key) && (kind == slog.KindString || kind == slog.KindAny) {
80			return slog.String(a.Key, Redacted)
81		}
82		personal := IsPersonalKey(a.Key)
83		for _, g := range groups {
84			personal = personal || IsPersonalKey(g)
85		}
86		if !personal {
87			return a
88		}
89		if kind == slog.KindAny {
90			return slog.String(a.Key, Redacted) // a struct or a list: nothing safe to keep
91		}
92		return slog.String(a.Key, MaskPersonal(a.Value.String()))
93	}
94	
95	// MaskPersonal masks an e-mail address or a phone number for a log line. Any
96	// other value is replaced with [REDACTED].
97	func MaskPersonal(s string) string {
98		if at := strings.LastIndexByte(s, '@'); at > 0 {
99			first, _ := utf8.DecodeRuneInString(s)
100			return string(first) + "***" + s[at:]
101		}
102		digits := 0
103		for _, r := range s {
104			switch {
105			case r >= '0' && r <= '9':
106				digits++
107			case !strings.ContainsRune("+ -()", r):
108				return Redacted // not a phone number
109			}
110		}
111		if digits < 4 {
112			return Redacted
113		}
114		var b strings.Builder
115		seen := 0
116		for _, r := range s {
117			if r >= '0' && r <= '9' {
118				seen++
119				if seen <= digits-2 {
120					b.WriteByte('*')
121					continue
122				}
123			}
124			b.WriteRune(r)
125		}
126		return b.String()
127	}
128	
129	// PanicValue is what a log line says of a recovered panic. A panic value is
130	// free text that may carry anything (an address in an error message), so
131	// only a runtime error's own message, which holds no data, is logged as it
132	// is; any other value by its type (review A #17). The stack says where.
133	func PanicValue(r any) string {
134		if e, ok := r.(runtime.Error); ok {
135			return e.Error()
136		}
137		return fmt.Sprintf("%T", r)
138	}
139	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/hook.go"
}
```

#### Araç sonucu

```
1	package campaign
2	
3	import (
4		"runtime/debug"
5		"sync/atomic"
6	
7		"scc/internal/logx"
8	)
9	
10	// testHook is called with the stage and the campaign id once the expansion
11	// ("expand") or the start of a plan ("start") has picked a campaign; only
12	// tests set it (export_test.go).
13	var testHook atomic.Pointer[func(stage, id string)]
14	
15	func hook(stage, id string) {
16		if h := testHook.Load(); h != nil {
17			(*h)(stage, id)
18		}
19	}
20	
21	// PanicError is a panic in the work on one campaign, returned as that
22	// campaign's error: it is held back like any failing campaign and the
23	// others go on (review A #1). Stack is the goroutine's stack at the panic.
24	type PanicError struct {
25		Value any
26		Stack []byte
27	}
28	
29	func (e *PanicError) Error() string { return "panic: " + logx.PanicValue(e.Value) }
30	
31	// recovered turns a panic into *err; deferred by the work on one campaign.
32	func recovered(err *error) {
33		if r := recover(); r != nil {
34			*err = &PanicError{Value: r, Stack: debug.Stack()}
35		}
36	}
37	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/dispatch/dispatcher.go"
}
```

#### Araç sonucu

```
1	package dispatch
2	
3	import (
4		"cmp"
5		"context"
6		"log/slog"
7		"runtime/debug"
8		"sync"
9		"sync/atomic"
10		"time"
11	
12		"github.com/jackc/pgx/v5/pgxpool"
13	
14		"scc/internal/ids"
15		"scc/internal/logx"
16		"scc/internal/metrics"
17		"scc/internal/provider"
18	)
19	
20	// Config tunes the dispatcher; Go-side durations are shortened in tests.
21	type Config struct {
22		Rate            float64       // per channel per second (SEND_RATE_PER_SECOND)
23		Batch           int           // messages per lease
24		MaxOutstanding  int           // leased and not finished, per channel
25		Senders         int           // HTTP requests at once, per channel (D2: 64)
26		Lead            time.Duration // lease again when the last slot is this close
27		Poll            time.Duration // wait when nothing is due
28		LateTolerance   time.Duration // a send later than its slot, or this much sooner than the worker's pace allows, takes a new slot
29		Lease           time.Duration
30		ProviderTimeout time.Duration
31		BackoffBase     time.Duration
32		BackoffCap      time.Duration
33		MaxAttempts     int
34		MaxWait         time.Duration // since the first attempt (K1)
35		Drain           time.Duration // SIGTERM budget (R35a)
36		// DBTimeout bounds one database call of a round (prepare, slots, one
37		// try of a result write): a database that hangs without answering does
38		// not stop the channel (audit, group 1). Zero means 10 s.
39		DBTimeout time.Duration
40		Render    RenderConfig
41		// Reserve replaces Reserve in tests (a reservation reply that comes back
42		// late); nil means Reserve.
43		Reserve ReserveFunc
44	}
45	
46	// DefaultConfig is the configuration of compose (D1, D2, D4).
47	func DefaultConfig() Config {
48		return Config{
49			Rate: 90, Batch: 64, MaxOutstanding: 128, Senders: 64, Lead: 250 * time.Millisecond, Poll: 250 * time.Millisecond,
50			LateTolerance: 5 * time.Millisecond, Lease: 30 * time.Second, ProviderTimeout: 5 * time.Second,
51			BackoffBase: 2 * time.Second, BackoffCap: 60 * time.Second, MaxAttempts: 6, MaxWait: 5 * time.Minute,
52			Drain: 10 * time.Second, DBTimeout: 10 * time.Second,
53		}
54	}
55	
56	// Deps are the dispatcher's dependencies: a small pool for leasing and slots,
57	// a larger one for result writes (D2).
58	type Deps struct {
59		Log      *slog.Logger
60		Control  *pgxpool.Pool
61		Results  *pgxpool.Pool
62		Provider *provider.Client
63		Config   Config
64		// Metrics counts committed results (nil: none).
65		Metrics *metrics.Send
66	}
67	
68	// Dispatcher sends the queued messages of every channel.
69	type Dispatcher struct {
70		d     Deps
71		clock dbClock // the slots' database clock on this process's clock
72	}
73	
74	// New returns a dispatcher.
75	func New(d Deps) *Dispatcher {
76		if d.Config.Senders <= 0 {
77			d.Config.Senders = 64
78		}
79		return &Dispatcher{d: d}
80	}
81	
82	// Run sends until ctx ends, then drains (R35a): no new leases, the messages
83	// still waiting for a slot are released as they were, the requests in flight
84	// finish and write their results within the drain budget.
85	func (x *Dispatcher) Run(ctx context.Context) error {
86		var wg sync.WaitGroup
87		for _, ch := range []string{"sms", "email"} {
88			wg.Add(1)
89			go func() {
90				defer wg.Done()
91				x.channel(ctx, ch)
92			}()
93		}
94		wg.Wait()
95		return nil
96	}
97	
98	// channelRun is the state of one channel's loop.
99	type channelRun struct {
100		x           *Dispatcher
101		ch          string
102		interval    time.Duration
103		outstanding atomic.Int64
104		lastSlot    atomic.Int64 // unix nanoseconds of the latest reserved slot
105		pace        sync.Mutex
106		nextSend    time.Time // this worker's earliest next send on the channel (paced)
107		senders     chan struct{}
108		wg          sync.WaitGroup
109	}
110	
111	func (x *Dispatcher) channel(ctx context.Context, ch string) {
112		cfg := x.d.Config
113		c := &channelRun{x: x, ch: ch, interval: Interval(cfg.Rate), senders: make(chan struct{}, cfg.Senders)}
114		for ctx.Err() == nil {
115			// Stay about one batch ahead of the slots: lease again when few
116			// messages are outstanding and the last slot is near (D2).
117			if c.outstanding.Load() > int64(cfg.MaxOutstanding-cfg.Batch) || time.Until(time.Unix(0, c.lastSlot.Load())) > cfg.Lead {
118				sleep(ctx, 5*time.Millisecond)
119				continue
120			}
121			if !c.safeRound(ctx) {
122				sleep(ctx, cfg.Poll)
123			}
124		}
125		done := make(chan struct{})
126		go func() { c.wg.Wait(); close(done) }()
127		select {
128		case <-done:
129		case <-time.After(cfg.Drain):
130			x.d.Log.Warn("drain budget spent; leases will expire", "channel", ch)
131		}
132	}
133	
134	// safeRound is round with a panic logged and treated as an idle round: the
135	// messages the round still held go back at once (round's own recover), so
136	// a panic does not count as a crash of each of them (review A #5); the
137	// channel goes on.
138	func (c *channelRun) safeRound(ctx context.Context) (ok bool) {
139		defer func() {
140			if r := recover(); r != nil {
141				c.x.d.Log.Error("channel round panicked", "channel", c.ch, "panic", logx.PanicValue(r), "stack", string(debug.Stack()))
142				ok = false
143			}
144		}()
145		return c.round(ctx)
146	}
147	
148	// held is the set of leased messages a round has not handed on yet (to a
149	// send, a settle, or back with a release).
150	type held map[string]struct{}
151	
152	func (h held) drop(id string) { delete(h, id) }
153	
154	func (h held) ids() []string {
155		out := make([]string, 0, len(h))
156		for id := range h {
157			out = append(out, id)
158		}
159		return out
160	}
161	
162	func (c *channelRun) dbTimeout() time.Duration {
163		if t := c.x.d.Config.DBTimeout; t > 0 {
164			return t
165		}
166		return 10 * time.Second
167	}
168	
169	// round leases, prepares and schedules one batch; false when nothing was due
170	// or a step failed (the channel then waits its poll before the next round,
171	// instead of leasing and releasing in a hot loop).
172	func (c *channelRun) round(ctx context.Context) bool {
173		x, cfg := c.x, c.x.d.Config
174		token := ids.New()
175		leasedAt := time.Now()
176		// The lease statement runs to its end even when the worker is stopping:
177		// one canceled midway may still commit, and its messages would then
178		// wait for the lease to expire and count a crash (D1). Taken during a
179		// shutdown, they go back at once.
180		lctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
181		batch, err := Lease(lctx, x.d.Control, c.ch, batchFor(cfg, c.interval), token, cfg.Lease)
182		cancel()
183		if err != nil {
184			x.d.Log.Error("lease failed", "channel", c.ch, "error", err.Error())
185			return false
186		}
187		if len(batch) == 0 {
188			return false
189		}
190		// A panic below gives back what the round still holds, then goes on to
191		// safeRound (review A #5).
192		h := held{}
193		for _, m := range batch {
194			h[m.ID] = struct{}{}
195		}
196		defer func() {
197			if r := recover(); r != nil {
198				if ids := h.ids(); len(ids) > 0 {
199					c.release(token, ids)
200				}
201				panic(r)
202			}
203		}()
204		reclaimed := 0
205		for _, m := range batch {
206			if m.Reclaimed {
207				reclaimed++
208			}
209		}
210		x.d.Metrics.Reclaimed(c.ch, reclaimed)
211		if ctx.Err() != nil {
212			c.release(token, idsOf(batch))
213			return false
214		}
215		pctx, pcancel := context.WithTimeout(ctx, c.dbTimeout())
216		ready, settle, ended, err := Prepare(pctx, x.d.Control, token, batch, cfg.Render)
217		pcancel()
218		// Skips committed before a later failure are counted too.
219		for k, n := range ended {
220			x.d.Metrics.Skipped(c.ch, k[0], k[1], n)
221		}
222		if err != nil {
223			if ctx.Err() == nil { // a shutdown is not a failure (review A #11)
224				x.d.Log.Error("prepare failed", "channel", c.ch, "error", err.Error())
225			}
226			c.release(token, idsOf(batch))
227			return false
228		}
229		for _, m := range batch {
230			h.drop(m.ID) // skipped or failed by Prepare: no longer leased
231		}
232		for _, m := range ready {
233			h[m.ID] = struct{}{}
234		}
235		for _, s := range settle {
236			c.start()
237			go c.settle(ctx, token, s)
238		}
239		if len(ready) == 0 {
240			return true
241		}
242		slots, err := c.reserve(ctx, len(ready))
243		if err != nil {
244			if ctx.Err() == nil {
245				x.d.Log.Error("reserve failed", "channel", c.ch, "error", err.Error())
246			}
247			ids := make([]string, len(ready))
248			for i, m := range ready {
249				ids[i] = m.ID
250			}
251			c.release(token, ids)
252			return false
253		}
254		// Each slot goes out at its moment on the database clock, mapped to ours:
255		// a reply that came back late does not move the batch (the first slots
256		// are then past and take new ones), so one worker's batch cannot land on
257		// another's, nor on its own previous one (D2).
258		for k, m := range ready {
259			deadline := x.clock.local(slots.Start.Add(time.Duration(k) * slots.Interval))
260			h.drop(m.ID)
261			if !fits(deadline, cfg.ProviderTimeout, leasedAt.Add(m.LeaseLeft)) {
262				c.release(token, []string{m.ID})
263				continue
264			}
265			c.start()
266			go c.send(ctx, token, m, deadline, leasedAt)
267		}
268		c.lastSlot.Store(x.clock.local(slots.Start.Add(time.Duration(len(ready)-1) * slots.Interval)).UnixNano())
269		return true
270	}
271	
272	// reserve takes n slots of the channel and feeds the clock mapping with the
273	// reservation's timing.
274	func (c *channelRun) reserve(ctx context.Context, n int) (Slots, error) {
275		f := c.x.d.Config.Reserve
276		if f == nil {
277			f = Reserve
278		}
279		rctx, cancel := context.WithTimeout(ctx, c.dbTimeout())
280		defer cancel()
281		s, err := f(rctx, c.x.d.Control, c.ch, n, c.interval, slotLead)
282		if err == nil {
283			c.x.clock.observe(s.Sent, s.Received, s.At)
284		}
285		return s, err
286	}
287	
288	// paced reports whether this worker may send on the channel now and, if
289	// so, books the moment (a local GCRA): its theoretical next send moves on by
290	// one interval with every send, and a send may leave from the late
291	// tolerance before it, so the tolerance never adds up. It is a second guard
292	// next to the clock mapping: should the mapping be wrong for a moment (its
293	// first sample came over a slow reply), this worker's own sends still stay
294	// apart. A send that comes too soon takes a new slot, like a late one (D2).
295	func (c *channelRun) paced(now time.Time, tolerance time.Duration) bool {
296		c.pace.Lock()
297		defer c.pace.Unlock()
298		if now.Before(c.nextSend.Add(-tolerance)) {
299			return false
300		}
301		c.nextSend = later(c.nextSend, now).Add(c.interval)
302		return true
303	}
304	
305	func later(a, b time.Time) time.Time {
306		if a.After(b) {
307			return a
308		}
309		return b
310	}
311	
312	func (c *channelRun) start() {
313		c.outstanding.Add(1)
314		c.wg.Add(1)
315	}
316	
317	func (c *channelRun) finish() {
318		c.outstanding.Add(-1)
319		c.wg.Done()
320	}
321	
322	// send waits for the message's slot, sends it and records the result. A
323	// send that would leave later than its slot by more than the tolerance, or
324	// sooner than this worker's pace allows, takes a new slot instead of
325	// joining the next ones (D2). On shutdown a message still waiting is
326	// released as it was; one already sent finishes.
327	func (c *channelRun) send(ctx context.Context, token string, m Ready, deadline, leasedAt time.Time) {
328		defer c.finish()
329		defer c.recoverMessage(m.ID)
330		x, cfg := c.x, c.x.d.Config
331		for tries := 0; ; tries++ {
332			// A new slot can fall after the lease too (S37).
333			if !fits(deadline, cfg.ProviderTimeout, leasedAt.Add(m.LeaseLeft)) {
334				c.release(token, []string{m.ID})
335				return
336			}
337			if !wait(ctx, time.Until(deadline)) {
338				c.release(token, []string{m.ID})
339				return
340			}
341			select {
342			case c.senders <- struct{}{}:
343			case <-ctx.Done():
344				c.release(token, []string{m.ID})
345				return
346			}
347			if time.Since(deadline) <= cfg.LateTolerance && c.paced(time.Now(), cfg.LateTolerance) {
348				break
349			}
350			<-c.senders
351			if tries >= 3 {
352				c.release(token, []string{m.ID})
353				return
354			}
355			s, err := c.reserve(ctx, 1)
356			if err != nil {
357				c.release(token, []string{m.ID})
358				return
359			}
360			x.d.Metrics.SlotMiss(c.ch)
361			deadline = x.clock.local(s.Start)
362		}
363		// From here the attempt is real: it finishes and is recorded even if
364		// the worker is shutting down.
365		sctx := context.WithoutCancel(ctx)
366		start := time.Now()
367		res := x.d.Provider.Send(sctx, c.ch, m.ID, m.Payload)
368		<-c.senders
369		o := Classify(res)
370		since := time.Since(start)
371		sinceFirst := since
372		if m.SinceFirst != nil {
373			sinceFirst = *m.SinceFirst + time.Since(leasedAt)
374		}
375		st := State{ID: m.ID, Attempts: m.Attempts + 1, Ambiguous: m.Ambiguous, CrashCount: m.CrashCount, SinceFirst: sinceFirst}
376		step := Decide(st, o, cfg)
377		f := Finish{
378			ID: m.ID, CampaignID: m.CampaignID, Token: token, Attempted: true, Ambiguous: o.Class == ClassRetryAmbiguous,
379			Started: cmp.Or(res.Sent, start), Latency: res.Latency, HTTPStatus: o.HTTPStatus, ProviderCode: o.Code, LastError: o.Detail,
380		}
381		switch o.Class {
382		case ClassSent:
383			f.Outcome = "accepted"
384			if o.Replayed {
385				f.Outcome = "replayed"
386			}
387		case ClassRejected:
388			f.Outcome = "rejected"
389		case ClassPayloadMismatch:
390			f.Outcome = "payload_mismatch"
391		case ClassRetryAmbiguous:
392			f.Outcome = "ambiguous"
393		default:
394			f.Outcome = "retryable"
395		}
396		switch step.Kind {
397		case StepDone:
398			switch o.Class {
399			case ClassSent:
400				f.Status, f.ProviderID, f.LastError = Sent, o.ProviderID, ""
401			case ClassPayloadMismatch:
402				f.Status, f.Reason = Failed, "payload_mismatch"
403			default:
404				f.Status, f.Reason = Failed, "rejected"
405			}
406		case StepRetry:
407			f.Status, f.Delay = Retry, step.Delay
408		case StepGiveUp:
409			f.Status, f.Reason = Failed, "exhausted"
410		case StepResolve:
411			f.Status, f.Reason, f.ProviderID = Resolve(sctx, x.d.Provider, m.ID, "")
412		}
413		c.write(sctx, f, leasedAt.Add(m.LeaseLeft))
414	}
415	
416	// settle ends a message without sending it again: it crashed too often
417	// (S38), or its recipient withdrew after an ambiguous attempt (D4). The
418	// provider's record of its key decides.
419	func (c *channelRun) settle(ctx context.Context, token string, s Settle) {
420		defer c.finish()
421		defer c.recoverMessage(s.ID)
422		sctx := context.WithoutCancel(ctx)
423		status, reason, id := Resolve(sctx, c.x.d.Provider, s.ID, s.Skip)
424		why := "crashed too often"
425		if s.Skip != "" {
426			why = "withdrawn after an ambiguous attempt"
427		}
428		c.write(sctx, Finish{ID: s.ID, CampaignID: s.CampaignID, Token: token, Status: status, Reason: reason, ProviderID: id, Ambiguous: true,
429			LastError: why}, time.Now().Add(s.LeaseLeft))
430	}
431	
432	// fits reports whether a request leaving at slot can finish, be followed by
433	// a status query when it was the last ambiguous attempt (D4), and have its
434	// result written while the lease lasts (S37); a slot that does not fit is
435	// given back for a later batch.
436	func fits(slot time.Time, timeout time.Duration, leaseEnd time.Time) bool {
437		return !slot.Add(2*timeout + time.Second).After(leaseEnd)
438	}
439	
440	// batchFor is the number of messages to lease at once: the configured batch,
441	// but never more than the slots one lease can use (S37, R15d). At a low rate
442	// a full batch would reserve slots it then has to give back.
443	func batchFor(cfg Config, interval time.Duration) int {
444		room := cfg.Lease - 2*cfg.ProviderTimeout - time.Second - cfg.Lead
445		n := 1
446		if interval > 0 && room > 0 {
447			n = int(room / interval)
448		}
449		return max(1, min(cfg.Batch, n))
450	}
451	
452	// write applies a result, retrying a database failure until the lease ends
453	// (R35e); after that the lease expires and the message is taken again.
454	func (c *channelRun) write(ctx context.Context, f Finish, until time.Time) {
455		retried := false
456		for {
457			// One try at a time is bounded: a write that hangs is tried again
458			// until the lease ends, not waited for forever.
459			actx, cancel := context.WithTimeout(ctx, min(c.dbTimeout(), max(time.Until(until), time.Second)))
460			ok, err := Apply(actx, c.x.d.Results, f)
461			cancel()
462			if err == nil {
463				// After a failed try the write may have committed with its answer
464				// lost: then the row already holds this result.
465				if !ok && retried {
466					ok = c.alreadyWritten(ctx, f)
467				}
468				if ok {
469					c.x.d.Metrics.Recorded(metrics.Result{
470						Channel: c.ch, Attempted: f.Attempted, Outcome: f.Outcome, HTTPStatus: f.HTTPStatus,
471						Latency: f.Latency, Status: string(f.Status), Reason: f.Reason,
472					})
473				} else {
474					c.x.d.Log.Warn("result dropped: the lease was lost", "channel", c.ch, "campaign_id", f.CampaignID, "message_id", f.ID)
475				}
476				return
477			}
478			if time.Now().After(until) {
479				c.x.d.Log.Error("result not written", "channel", c.ch, "campaign_id", f.CampaignID, "message_id", f.ID, "error", err.Error())
480				return
481			}
482			retried = true
483			t := time.NewTimer(100 * time.Millisecond)
484			<-t.C
485		}
486	}
487	
488	// alreadyWritten reports whether a message holds the result f, written by an
489	// earlier try whose answer was lost: no lease, f's status and attempt count.
490	func (c *channelRun) alreadyWritten(ctx context.Context, f Finish) bool {
491		var ok bool
492		err := c.x.d.Results.QueryRow(ctx, `SELECT lease_token IS NULL AND status = $2
493			AND (NOT $3 OR EXISTS (SELECT 1 FROM send_attempts a WHERE a.message_id = m.id AND a.attempt = m.attempts))
494			FROM messages m WHERE id = $1::uuid`, f.ID, string(f.Status), f.Attempted).Scan(&ok)
495		return err == nil && ok
496	}
497	
498	// release gives messages back with a short context of its own: it also runs
499	// while the worker shuts down.
500	// recoverMessage keeps a panic in the work on one message from taking the
501	// worker down (review A #8). The message keeps its lease: when it expires
502	// the message is taken again and counts a crash, so a message that panics
503	// every time ends after five of them (S38) instead of looping; one that was
504	// sent in the meantime is repeated with the same key (D3).
505	func (c *channelRun) recoverMessage(id string) {
506		if r := recover(); r != nil {
507			c.x.d.Log.Error("message work panicked", "channel", c.ch, "message_id", id, "panic", logx.PanicValue(r), "stack", string(debug.Stack()))
508		}
509	}
510	
511	func (c *channelRun) release(token string, ids []string) {
512		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
513		defer cancel()
514		if err := Release(ctx, c.x.d.Control, token, ids); err != nil {
515			c.x.d.Log.Error("release failed", "channel", c.ch, "error", err.Error())
516		}
517	}
518	
519	func idsOf(ms []Leased) []string {
520		out := make([]string, len(ms))
521		for i, m := range ms {
522			out[i] = m.ID
523		}
524		return out
525	}
526	
527	// wait sleeps for d; false when ctx ended first.
528	func wait(ctx context.Context, d time.Duration) bool {
529		if d <= 0 {
530			return ctx.Err() == nil
531		}
532		t := time.NewTimer(d)
533		defer t.Stop()
534		select {
535		case <-t.C:
536			return true
537		case <-ctx.Done():
538			return false
539		}
540	}
541	
542	func sleep(ctx context.Context, d time.Duration) { wait(ctx, d) }
543	
```

### Araç çağrısı: Grep

```
{
 "pattern": "RetryAfter|Retry-After",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content",
 "-n": true,
 "glob": "!*_test.go"
}
```

#### Araç sonucu

```
backend/internal/api/ratelimit.go:140:// 429 RATE_LIMITED with Retry-After and the wait in whole seconds. A request
backend/internal/api/ratelimit.go:151:			w.Header().Set("Retry-After", strconv.Itoa(secs))
backend/internal/config/config.go:64:	{Name: "MOCK_PROVIDER_429_PERCENT", Default: "3", Services: []Service{MockProvider}, Description: "Share of requests the mock provider answers with an injected 429 and Retry-After, in percent (R18f)."},
backend/internal/dispatch/classify.go:27:	RetryAfter time.Duration
backend/internal/dispatch/classify.go:41:	o := Outcome{HTTPStatus: r.Status, Code: r.Code, RetryAfter: r.RetryAfter, ProviderID: r.ID, Replayed: r.Replayed}
backend/internal/dispatch/classify.go:124:// attempt is the larger of the backoff and Retry-After (R17b, Y11). At the
backend/internal/dispatch/classify.go:133:	delay := max(Backoff(st.ID, st.Attempts, cfg.BackoffBase, cfg.BackoffCap), o.RetryAfter)
backend/internal/httpx/retryafter.go:10:// maxRetryAfter bounds a Retry-After value; anything longer is far past every
backend/internal/httpx/retryafter.go:12:const maxRetryAfter = 24 * time.Hour
backend/internal/httpx/retryafter.go:14:// RetryAfter reads a Retry-After header (R17b, Y11): delta seconds, or an
backend/internal/httpx/retryafter.go:17:func RetryAfter(h http.Header, ref time.Time) (time.Duration, bool) {
backend/internal/httpx/retryafter.go:18:	v := strings.TrimSpace(h.Get("Retry-After"))
backend/internal/httpx/retryafter.go:26:		if n > int64(maxRetryAfter/time.Second) {
backend/internal/httpx/retryafter.go:27:			return maxRetryAfter, true
backend/internal/httpx/retryafter.go:32:		return min(max(t.Sub(ref), 0), maxRetryAfter), true
backend/internal/llm/runner.go:453:	if d, ok := digits(h.Get("Retry-After-Ms"), time.Millisecond); ok {
backend/internal/llm/runner.go:456:	v := strings.TrimSpace(h.Get("Retry-After"))
backend/internal/mockllm/mockllm.go:343:		p.headers = map[string]string{"Retry-After": "1"}
backend/internal/mockllm/mockllm.go:347:			p.headers = map[string]string{"Retry-After": "1"}
backend/internal/mockllm/mockllm.go:353:		p.headers = map[string]string{"Retry-After": time.Now().Add(2 * time.Minute).UTC().Format(http.TimeFormat)}
backend/internal/mockprovider/mockprovider.go:42:	Fault429           // 429 with Retry-After 1–3 s
backend/internal/mockprovider/mockprovider.go:55:	RetryAfter                             time.Duration // Retry-After of an injected 429; 0: 1–3 s from the roll
backend/internal/mockprovider/mockprovider.go:234:			w.Header().Set("Retry-After", "1")
backend/internal/mockprovider/mockprovider.go:246:			w.Header().Set("Retry-After", s.retryAfter(key, attempt))
backend/internal/mockprovider/mockprovider.go:388:	if d := s.d.Config.RetryAfter; d > 0 {
backend/internal/provider/client.go:35:	RetryAfter time.Duration // Retry-After relative to the response's Date
backend/internal/provider/client.go:136:	if d, ok := httpx.RetryAfter(res.Header, ref); ok {
backend/internal/provider/client.go:137:		r.RetryAfter = d
backend/internal/testdb/testdb.go:126:// Retry-After windows pass without real waiting (D9).
backend/internal/testdb/testdb.go:371:// Backoffs and Retry-After windows then pass without real waiting (D9); a
backend/internal/testkit/full.go:35:	// flight, so backoffs and Retry-After pass without waiting (D9).
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/provider/client.go"
}
```

#### Araç sonucu

```
1	// Package provider is the worker's client of the SMS and e-mail provider
2	// (R14d): only the configured mock provider address, no real provider
3	// client. Responses are size-limited and parsed strictly (architecture §7.4).
4	package provider
5	
6	import (
7		"bytes"
8		"context"
9		"encoding/json"
10		"errors"
11		"io"
12		"net"
13		"net/http"
14		"net/http/httptrace"
15		"net/url"
16		"strconv"
17		"strings"
18		"sync/atomic"
19		"time"
20	
21		"scc/internal/httpx"
22	)
23	
24	// ComposeBaseURL is the provider's address inside compose; tests pass theirs.
25	const ComposeBaseURL = "http://mock-provider:8080"
26	
27	// maxAnswer bounds a provider answer.
28	const maxAnswer = 16 << 10
29	
30	// Result is what one send request learned.
31	type Result struct {
32		Status     int           // HTTP status; 0 without a response
33		Written    bool          // the request went out: a failure after it is ambiguous (D4)
34		Err        error         // transport error
35		RetryAfter time.Duration // Retry-After relative to the response's Date
36		ID         string        // provider message id of a 2xx
37		Code       string        // error code of the response body
38		Replayed   bool          // a 2xx that repeats an earlier acceptance
39		Latency    time.Duration
40		Sent       time.Time // when the request's headers were written; zero when it never went out
41	}
42	
43	// StatusResult is the provider's record of an idempotency key.
44	type StatusResult struct {
45		State string // "accepted", "processing" or "not_found"
46		ID    string
47		Err   error
48	}
49	
50	// Client sends to one provider address.
51	type Client struct {
52		base    string
53		timeout time.Duration
54		http    *http.Client
55	}
56	
57	// New returns a client of baseURL with a per-request timeout. The transport
58	// never uses a proxy, never follows a redirect and does not cap connections
59	// per host: a cap would queue requests inside net/http after the worker's
60	// slot check and release them together (D2).
61	func New(baseURL string, timeout time.Duration) *Client {
62		tr := &http.Transport{
63			Proxy:               nil,
64			DialContext:         (&net.Dialer{Timeout: time.Second, KeepAlive: 30 * time.Second}).DialContext,
65			MaxIdleConns:        256,
66			MaxIdleConnsPerHost: 128,
67			IdleConnTimeout:     30 * time.Second,
68			DisableCompression:  true,
69		}
70		return &Client{
71			base:    strings.TrimRight(baseURL, "/"),
72			timeout: timeout,
73			http: &http.Client{
74				Transport:     tr,
75				CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
76			},
77		}
78	}
79	
80	// Send posts one message body to the channel's endpoint with the message id
81	// as the Idempotency-Key (D3). net/http treats a request with that header as
82	// replayable and may send it again on its own when a reused connection
83	// breaks; GetBody is cleared so that never happens: every arrival at the
84	// provider is an attempt the worker made and recorded.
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
135		}
136		if d, ok := httpx.RetryAfter(res.Header, ref); ok {
137			r.RetryAfter = d
138		}
139		if r.Status >= 200 && r.Status < 300 {
140			var ok struct {
141				ID       string `json:"id"`
142				Replayed bool   `json:"replayed"`
143			}
144			if json.Unmarshal(raw, &ok) == nil && ok.ID != "" && len(ok.ID) <= 128 {
145				r.ID, r.Replayed = ok.ID, ok.Replayed
146			}
147			return r
148		}
149		var e struct {
150			Error struct {
151				Code string `json:"code"`
152			} `json:"error"`
153		}
154		if json.Unmarshal(raw, &e) == nil && len(e.Error.Code) <= 40 {
155			r.Code = e.Error.Code
156		}
157		return r
158	}
159	
160	// Status asks the provider for an idempotency key's record (D4, S28).
161	func (c *Client) Status(ctx context.Context, key string) StatusResult {
162		ctx, cancel := context.WithTimeout(ctx, c.timeout)
163		defer cancel()
164		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/v1/messages/"+url.PathEscape(key), nil)
165		if err != nil {
166			return StatusResult{Err: err}
167		}
168		res, err := c.http.Do(req)
169		if err != nil {
170			return StatusResult{Err: err}
171		}
172		defer func() { _ = res.Body.Close() }()
173		raw, err := io.ReadAll(io.LimitReader(res.Body, maxAnswer+1))
174		if err != nil {
175			return StatusResult{Err: err}
176		}
177		if len(raw) > maxAnswer {
178			return StatusResult{Err: errors.New("provider answer too large")}
179		}
180		if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusNotFound {
181			return StatusResult{Err: errors.New("provider status answered " + strconv.Itoa(res.StatusCode))}
182		}
183		var s struct {
184			Status string `json:"status"`
185			ID     string `json:"id"`
186		}
187		if err := json.Unmarshal(raw, &s); err != nil {
188			return StatusResult{Err: err}
189		}
190		// Only the provider's own answer means it has no record: a 404 from
191		// anything else (a wrong path, a proxy) leaves the outcome unknown (D4).
192		if res.StatusCode == http.StatusNotFound {
193			if s.Status == "not_found" {
194				return StatusResult{State: "not_found"}
195			}
196			return StatusResult{Err: errors.New("provider status answered 404 without its record")}
197		}
198		switch {
199		case s.Status == "accepted" && s.ID != "" && len(s.ID) <= 128:
200			return StatusResult{State: "accepted", ID: s.ID}
201		case s.Status == "processing":
202			return StatusResult{State: "processing"}
203		}
204		return StatusResult{Err: errors.New("provider status: unexpected answer")}
205	}
206	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/dispatch/classify.go",
 "offset": 110,
 "limit": 50
}
```

#### Araç sonucu

```
110		f := float64(mix(h.Sum64())%40001)/100000 - 0.2
111		return time.Duration(float64(d) * (1 + f))
112	}
113	
114	// mix is splitmix64's finalizer: it spreads FNV's low bits.
115	func mix(x uint64) uint64 {
116		x ^= x >> 30
117		x *= 0xbf58476d1ce4e5b9
118		x ^= x >> 27
119		x *= 0x94d049bb133111eb
120		return x ^ (x >> 31)
121	}
122	
123	// Decide applies D4 to an attempt's outcome. The wait before the next
124	// attempt is the larger of the backoff and Retry-After (R17b, Y11). At the
125	// last attempt, or when that wait would pass the time limit since the first
126	// attempt (K1), the message gives up; if any attempt may have been accepted
127	// or the message crashed before, the provider is asked instead.
128	func Decide(st State, o Outcome, cfg Config) Step {
129		switch o.Class {
130		case ClassSent, ClassRejected, ClassPayloadMismatch:
131			return Step{Kind: StepDone}
132		}
133		delay := max(Backoff(st.ID, st.Attempts, cfg.BackoffBase, cfg.BackoffCap), o.RetryAfter)
134		if st.Attempts >= cfg.MaxAttempts || st.SinceFirst+delay > cfg.MaxWait {
135			if st.Ambiguous || o.Class == ClassRetryAmbiguous || st.CrashCount > 0 {
136				return Step{Kind: StepResolve}
137			}
138			return Step{Kind: StepGiveUp}
139		}
140		return Step{Kind: StepRetry, Delay: delay}
141	}
142	
```

### Araç çağrısı: Grep

```
{
 "pattern": "next_attempt_at|first_attempt_at|started_at",
 "path": "~/Desktop/case_study_claude/backend/internal/dispatch/results.go",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
18:	Started      time.Time     // when the request left: started_at (R15a)
64:			next_attempt_at = CASE WHEN $3 = 'retry' THEN clock.app_now() + $8::bigint * interval '1 microsecond'
65:			                       ELSE next_attempt_at END,
66:			first_attempt_at = CASE WHEN $5 THEN coalesce(first_attempt_at, $9::timestamptz + `+skewSQL+`)
67:			                        ELSE first_attempt_at END,
72:		INSERT INTO send_attempts (message_id, attempt, campaign_id, channel, started_at, latency_ms, http_status,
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
2	import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
3	import { useRouter } from 'vue-router'
4	
5	import { toApiError, type ApiError } from '../api/client'
6	import type { ChannelName } from '../api/types'
7	import ApprovalPanel from '../components/ApprovalPanel.vue'
8	import BriefEditor from '../components/BriefEditor.vue'
9	import CampaignSummary from '../components/CampaignSummary.vue'
10	import ChannelToggles from '../components/ChannelToggles.vue'
11	import ContentPanel from '../components/ContentPanel.vue'
12	import ErrorBanner from '../components/ErrorBanner.vue'
13	import ABToggle from '../components/ABToggle.vue'
14	import LanguageToggle from '../components/LanguageToggle.vue'
15	import LLMCallsPanel from '../components/LLMCallsPanel.vue'
16	import SegmentPanel from '../components/SegmentPanel.vue'
17	import SendDashboard from '../components/SendDashboard.vue'
18	import StatusBadge from '../components/StatusBadge.vue'
19	import StepRail from '../components/StepRail.vue'
20	import { channelLabels, istanbulTime } from '../i18n/tr'
21	import { useCampaignStore, type CampaignChanges } from '../stores/campaign'
22	import { useMetaStore } from '../stores/meta'
23	import { countRunes, trimSpace } from '../text/count'
24	import { campaignTitle } from '../text/title'
25	
26	const props = defineProps<{ id: string }>()
27	const store = useCampaignStore()
28	const meta = useMetaStore()
29	void meta.load()
30	
31	const saving = ref(false)
32	const saveError = ref<ApiError | null>(null)
33	const editingBrief = ref(false)
34	const draftBrief = ref('')
35	
36	// The URL is the source of truth: a reload restores the campaign (R1). The
37	// page is reused for the next campaign: what was being written for the one
38	// left behind does not stay to be saved onto it (review B #4).
39	watch(
40	  () => props.id,
41	  (id, before) => {
42	    if (before !== undefined && id !== before) {
43	      editingBrief.value = false
44	      draftBrief.value = ''
45	      saveError.value = null
46	    }
47	    void store.load(id)
48	  },
49	  { immediate: true },
50	)
51	const channels = ref<ChannelName[]>([])
52	const languages = ref<string[]>(['tr'])
53	const ab = ref(false)
54	watch(
55	  () => store.detail,
56	  (d) => {
57	    if (d) {
58	      channels.value = [...d.channels]
59	      languages.value = [...(d.content_languages ?? ['tr'])]
60	      ab.value = d.ab_test === true
61	    }
62	  },
63	  { immediate: true },
64	)
65	
66	// From the send on the campaign cannot be edited (R13b, S8).
67	// A started send is final; a planned one waits for its moment and is not
68	// edited until the plan is cancelled (D28).
69	const started = computed(() => ['sending', 'completed', 'completed_with_failures'].includes(store.detail?.status ?? ''))
70	const scheduled = computed(() => store.detail?.status === 'scheduled')
71	const locked = computed(() => started.value || scheduled.value)
72	// Unsaved work on the page: the content editor's changes or a brief being
73	// rewritten. Leaving asks first (audit, group 2).
74	const unsaved = computed(
75	  () => store.contentDirty || (editingBrief.value && draftBrief.value !== (store.detail?.brief ?? '')),
76	)
77	// A guard of the page's own (it works wherever the page is rendered):
78	// leaving it, or opening another campaign, asks first.
79	const router = useRouter()
80	let removeGuard: () => void = () => {}
81	function beforeUnload(e: BeforeUnloadEvent) {
82	  if (!unsaved.value) return
83	  e.preventDefault()
84	  e.returnValue = '' // older browsers ask only when this is set (review B #16)
85	}
86	onMounted(() => {
87	  removeGuard = router.beforeEach((to, from) => {
88	    if (to.path === from.path || !unsaved.value) return true
89	    return window.confirm('Kaydedilmemiş değişiklikler var. Sayfadan çıkarsanız kaybolur. Çıkılsın mı?')
90	  })
91	  window.addEventListener('beforeunload', beforeUnload)
92	})
93	onBeforeUnmount(() => {
94	  removeGuard()
95	  window.removeEventListener('beforeunload', beforeUnload)
96	})
97	
98	// The model is working on this campaign, here or in another tab.
99	const working = computed(
100	  () =>
101	    store.generating ||
102	    store.content.status === 'waiting' ||
103	    store.content.status === 'streaming' ||
104	    store.detail?.generation.in_progress === true,
105	)
106	
107	const briefValid = computed(() => {
108	  const n = countRunes(trimSpace(draftBrief.value))
109	  return n >= 10 && n <= 2000
110	})
111	
112	async function save(changes: CampaignChanges): Promise<boolean> {
113	  saving.value = true
114	  try {
115	    await store.patch(changes)
116	    saveError.value = null
117	    return true
118	  } catch (e) {
119	    saveError.value = toApiError(e)
120	    return false
121	  } finally {
122	    saving.value = false
123	  }
124	}
125	
126	function startBrief() {
127	  draftBrief.value = store.detail?.brief ?? ''
128	  editingBrief.value = true
129	}
130	
131	// The audience could not be read from the brief: open the brief where it is.
132	function editBriefFromError() {
133	  if (!editingBrief.value) startBrief()
134	  void nextTick(() => document.getElementById('brief')?.focus())
135	  document.getElementById('step-brief')?.scrollIntoView?.({ behavior: 'smooth', block: 'start' })
136	}
137	
138	async function saveBrief() {
139	  if (await save({ brief: draftBrief.value })) editingBrief.value = false
140	}
141	
142	async function saveLanguages(next: string[]) {
143	  languages.value = [...next]
144	  if (!(await save({ content_languages: next })) && store.detail) languages.value = [...(store.detail.content_languages ?? ['tr'])]
145	}
146	
147	async function saveAB(next: boolean) {
148	  ab.value = next
149	  if (!(await save({ ab_test: next })) && store.detail) ab.value = store.detail.ab_test === true
150	}
151	
152	async function saveChannels(next: ChannelName[]) {
153	  channels.value = [...next]
154	  if (!(await save({ channels: next })) && store.detail) channels.value = [...store.detail.channels]
155	}
156	
157	// The banner's cancel: the same action as the approval panel's, so a person
158	// who wants to edit finds it where the lock is explained (D28, D29).
159	async function cancelPlan() {
160	  saving.value = true
161	  try {
162	    await store.unschedule()
163	    saveError.value = null
164	  } catch (e) {
165	    saveError.value = toApiError(e)
166	    if (saveError.value.status === 409) await store.refresh()
167	  } finally {
168	    saving.value = false
169	  }
170	}
171	
172	async function reload() {
173	  saveError.value = null
174	  await store.load(props.id)
175	}
176	</script>
177	
178	<template>
179	  <main class="page">
180	    <RouterLink
181	      to="/"
182	      class="crumb"
183	    >
184	      ← Kampanyalar
185	    </RouterLink>
186	    <ErrorBanner
187	      :error="store.error"
188	      retry
189	      @retry="reload"
190	    />
191	    <p v-if="store.loading && !store.detail">
192	      Yükleniyor…
193	    </p>
194	
195	    <template v-if="store.detail">
196	      <header class="head">
197	        <h1 data-test="campaign-title">
198	          {{ campaignTitle(store.detail.brief) }}
199	        </h1>
200	        <div class="meta">
201	          <StatusBadge :status="store.detail.status" />
202	          <span>{{ store.detail.channels.map((c) => channelLabels[c]).join(' + ') }}</span>
203	          <span class="num">Oluşturuldu {{ istanbulTime(store.detail.created_at) }}</span>
204	          <span class="version num">sürüm {{ store.detail.version }}</span>
205	        </div>
206	      </header>
207	      <div
208	        v-if="scheduled && store.detail.schedule"
209	        class="locked-note"
210	        data-test="scheduled-lock"
211	      >
212	        <span>
213	          Gönderim <strong>{{ istanbulTime(store.detail.schedule.send_at) }}</strong> (İstanbul saati) için planlandı.
214	          Düzenlemek için önce planı iptal edin.
215	        </span>
216	        <button
217	          type="button"
218	          :disabled="saving"
219	          data-test="banner-cancel-schedule"
220	          @click="cancelPlan"
221	        >
222	          Planı iptal et
223	        </button>
224	      </div>
225	
226	      <StepRail :campaign="store.detail" />
227	      <CampaignSummary
228	        v-if="!started"
229	        class="next-narrow"
230	        compact
231	        :campaign="store.detail"
232	        :dirty="store.contentDirty"
233	        :working="working"
234	      />
235	
236	      <ErrorBanner
237	        :error="saveError"
238	        :reload="saveError?.status === 409"
239	        @reload="reload"
240	      />
241	
242	      <div
243	        class="work"
244	        :class="{ wide: started }"
245	      >
246	        <div class="col">
247	          <!-- D29: once the send has started the dashboard is the page; the
248	               setup folds into a summary that can be opened. -->
249	          <SendDashboard
250	            v-if="started"
251	            id="step-send"
252	            :key="store.detail.id"
253	          />
254	          <component
255	            :is="started ? 'details' : 'div'"
256	            class="setup"
257	            :class="{ folded: started }"
258	            :data-test="started ? 'setup' : undefined"
259	          >
260	            <summary v-if="started">
261	              <span class="setup-title">Kurulum</span>
262	              <span class="muted">Brief, kitle ve onaylanan içerik; gönderim başladığı için düzenlenemez.</span>
263	            </summary>
264	            <section
265	              id="step-brief"
266	              class="card"
267	            >
268	              <div class="card-head">
269	                <h2>Brief</h2>
270	                <span class="spacer" />
271	                <button
272	                  v-if="!editingBrief"
273	                  type="button"
274	                  class="quiet"
275	                  :disabled="saving || locked || working"
276	                  data-test="edit-brief"
277	                  @click="startBrief"
278	                >
279	                  Brief'i düzenle
280	                </button>
281	              </div>
282	              <template v-if="!editingBrief">
283	                <p
284	                  class="brief"
285	                  data-test="brief"
286	                >
287	                  {{ store.detail.brief }}
288	                </p>
289	              </template>
290	              <template v-else>
291	                <BriefEditor
292	                  v-model="draftBrief"
293	                  :disabled="saving"
294	                />
295	                <div class="actions">
296	                  <button
297	                    type="button"
298	                    class="primary"
299	                    :disabled="saving || !briefValid"
300	                    @click="saveBrief"
301	                  >
302	                    Kaydet
303	                  </button>
304	                  <button
305	                    type="button"
306	                    :disabled="saving"
307	                    @click="editingBrief = false"
308	                  >
309	                    Vazgeç
310	                  </button>
311	                </div>
312	              </template>
313	              <ChannelToggles
314	                v-model="channels"
315	                :disabled="saving || locked || working"
316	                @update:model-value="saveChannels"
317	              />
318	              <!-- The option waits for an unsaved edit (it would rebuild the
319	                   editor) and for a running generation (the change would
320	                   throw its paid result away). -->
321	              <LanguageToggle
322	                v-model="languages"
323	                :disabled="saving || locked || store.contentDirty || working"
324	                @update:model-value="saveLanguages"
325	              />
326	              <ABToggle
327	                v-model="ab"
328	                :disabled="saving || locked || store.contentDirty || working"
329	                @update:model-value="saveAB"
330	              />
331	              <p
332	                v-if="store.detail.cta_url"
333	                class="cta"
334	              >
335	                Kampanya bağlantısı: {{ store.detail.cta_url }}
336	              </p>
337	            </section>
338	
339	            <SegmentPanel
340	              id="step-audience"
341	              :busy="saving || locked"
342	              @apply-channels="saveChannels"
343	              @edit-brief="editBriefFromError"
344	            />
345	            <ContentPanel
346	              id="step-content"
347	              :busy="saving || locked"
348	            />
349	            <LLMCallsPanel :key="`llm-${store.detail.id}`" />
350	          </component>
351	          <ApprovalPanel
352	            v-if="!started"
353	            id="step-approval"
354	            :busy="saving || working"
355	          />
356	        </div>
357	        <CampaignSummary
358	          v-if="!started"
359	          class="side"
360	          :campaign="store.detail"
361	          :dirty="store.contentDirty"
362	          :working="working"
363	        />
364	      </div>
365	    </template>
366	  </main>
367	</template>
368	
369	<style scoped>
370	.head {
371	  display: grid;
372	  gap: 0.5rem;
373	}
374	.head h1 {
375	  margin: 0;
376	  font-size: 1.6rem;
377	  line-height: 1.25;
378	  letter-spacing: -0.015em;
379	  overflow-wrap: anywhere;
380	}
381	.meta {
382	  display: flex;
383	  flex-wrap: wrap;
384	  align-items: center;
385	  gap: 0.4rem 0.9rem;
386	  color: var(--muted);
387	  font-size: 0.88rem;
388	}
389	.locked-note {
390	  display: flex;
391	  flex-wrap: wrap;
392	  align-items: center;
393	  justify-content: space-between;
394	  gap: 0.5rem 1rem;
395	  padding: 0.65rem 0.9rem;
396	  border-radius: 8px;
397	  background: var(--warn-soft);
398	  border: 1px solid var(--warn-line);
399	  color: var(--fg);
400	}
401	.work {
402	  display: grid;
403	  grid-template-columns: minmax(0, 1fr) 19rem;
404	  gap: 1.1rem;
405	  align-items: start;
406	}
407	.work.wide {
408	  grid-template-columns: minmax(0, 1fr);
409	}
410	.col,
411	.setup {
412	  display: grid;
413	  gap: 1rem;
414	  min-width: 0;
415	}
416	.side {
417	  position: sticky;
418	  top: 1rem;
419	}
420	p.next-narrow {
421	  display: none;
422	}
423	.setup.folded {
424	  background: var(--surface);
425	  border: 1px solid var(--line);
426	  border-radius: var(--radius);
427	  padding: 0.9rem 1.1rem;
428	}
429	.setup.folded[open] {
430	  background: var(--sunken);
431	}
432	.setup summary {
433	  cursor: pointer;
434	  display: flex;
435	  flex-wrap: wrap;
436	  gap: 0.3rem 0.8rem;
437	  align-items: baseline;
438	}
439	.setup-title {
440	  font-weight: 600;
441	}
442	.muted {
443	  color: var(--muted);
444	  font-size: 0.85rem;
445	}
446	.brief {
447	  margin: 0;
448	  white-space: pre-wrap;
449	  overflow-wrap: anywhere;
450	}
451	.actions {
452	  display: flex;
453	  flex-wrap: wrap;
454	  gap: 0.6rem;
455	}
456	.cta {
457	  margin: 0;
458	  color: var(--muted);
459	  overflow-wrap: anywhere;
460	}
461	@media (max-width: 960px) {
462	  .work {
463	    grid-template-columns: minmax(0, 1fr);
464	  }
465	  /* On a narrow screen the side column gives way to a one-line next step
466	     under the step rail; the funnel carries the reach. */
467	  .side {
468	    display: none;
469	  }
470	  p.next-narrow {
471	    display: flex;
472	  }
473	}
474	@media (max-width: 640px) {
475	  .head h1 {
476	    font-size: 1.3rem;
477	  }
478	}
479	</style>
480	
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
19	// A 409: the campaign changed elsewhere; it is read as it is now.
20	async function reloadCampaign() {
21	  error.value = null
22	  await store.refresh()
23	}
24	const acks = ref<string[]>([])
25	const note = ref('')
26	const approving = ref(false)
27	const error = ref<ApiError | null>(null)
28	
29	const d = computed(() => store.detail)
30	const readiness = computed(() => d.value?.readiness ?? null)
31	const warnings = computed(() => readiness.value?.warnings ?? [])
32	const blockers = computed(() => readiness.value?.blockers ?? [])
33	const allAccepted = computed(() => warnings.value.every((w) => acks.value.includes(w.id)))
34	const needsNote = computed(() => warnings.value.length > 0)
35	// The reason is counted like every text: code points after NFC (Y4); the
36	// browser's maxlength counts UTF-16 units and is not used.
37	const noteMax = 500
38	const noteLength = computed(() => countRunes(trimSpace(note.value)))
39	const canApprove = computed(
40	  () =>
41	    readiness.value?.ready === true &&
42	    allAccepted.value &&
43	    (!needsNote.value || trimSpace(note.value) !== '') &&
44	    noteLength.value <= noteMax &&
45	    !store.contentDirty &&
46	    !approving.value &&
47	    !props.busy,
48	)
49	
50	function text(w: ReadyWarning): string {
51	  return w.source === 'segment' ? warningText(w as Warning) : contentWarningText(w as Warning)
52	}
53	
54	async function approve() {
55	  approving.value = true
56	  try {
57	    await store.approve(
58	      warnings.value.map((w) => w.id),
59	      trimSpace(note.value),
60	    )
61	    error.value = null
62	  } catch (e) {
63	    error.value = toApiError(e)
64	  } finally {
65	    approving.value = false
66	  }
67	}
68	</script>
69	
70	<template>
71	  <section
72	    v-if="d"
73	    class="card"
74	    data-test="approval"
75	  >
76	    <h2>Onay</h2>
77	    <template v-if="d.status === 'draft' && readiness">
78	      <p
79	        class="help"
80	        data-test="approval-intro"
81	      >
82	        Onay, kaydedilmiş metni ve kitle kuralını kilitler. Sonra hemen gönderebilir ya da ileri bir saate planlayabilirsiniz.
83	      </p>
84	      <ul
85	        v-if="blockers.length"
86	        class="blockers"
87	        role="list"
88	        data-test="blockers"
89	      >
90	        <li
91	          v-for="b in blockers"
92	          :key="b.code"
93	        >
94	          {{ errorMessage(b.code, b.params) }}
95	          <ul v-if="b.errors?.length">
96	            <li
97	              v-for="(e, i) in b.errors"
98	              :key="i"
99	            >
100	              {{ fieldMessageAt(e.path, e.code, e.params) }}
101	            </li>
102	          </ul>
103	        </li>
104	      </ul>
105	      <div
106	        v-if="warnings.length"
107	        class="acks"
108	        data-test="ack-list"
109	      >
110	        <p>Onaylamadan önce her uyarıyı okuyup tek tek kabul edin:</p>
111	        <label
112	          v-for="w in warnings"
113	          :key="w.id"
114	        >
115	          <input
116	            v-model="acks"
117	            type="checkbox"
118	            :value="w.id"
119	            :data-test="`ack-${w.code}`"
120	          >
121	          {{ text(w) }}
122	        </label>
123	        <label class="note">
124	          Neden yine de onaylıyorsunuz? (zorunlu, onay kaydında saklanır)
125	          <textarea
126	            v-model="note"
127	            rows="2"
128	            data-test="approval-note"
129	          />
130	          <span
131	            class="count"
132	            :class="{ over: noteLength > noteMax }"
133	            data-test="note-count"
134	          >{{ noteLength }} / {{ noteMax }}</span>
135	        </label>
136	      </div>
137	      <ErrorBanner
138	        :error="error"
139	        :reload="error?.status === 409"
140	        @reload="reloadCampaign"
141	      />
142	      <div>
143	        <button
144	          type="button"
145	          class="primary"
146	          :disabled="!canApprove"
147	          data-test="approve"
148	          @click="approve"
149	        >
150	          Onayla
151	        </button>
152	      </div>
153	      <p
154	        v-if="store.contentDirty"
155	        class="muted"
156	        data-test="unsaved-content"
157	      >
158	        İçerikte kaydedilmemiş değişiklik var. Onaylamadan önce kaydedin; onay kaydedilmiş içeriği kilitler.
159	      </p>
160	    </template>
161	    <div
162	      v-else-if="(d.status === 'approved' || d.status === 'scheduled') && d.approval"
163	      data-test="approved"
164	    >
165	      <p>
166	        Onaylandı: {{ istanbulTime(d.approval.approved_at) }} (İstanbul saati) · {{ d.approval.approved_by }}
167	      </p>
168	      <ul v-if="d.approval.accepted_warnings.length">
169	        <li
170	          v-for="w in d.approval.accepted_warnings"
171	          :key="w.id"
172	        >
173	          Kabul edildi: {{ text(w) }}
174	        </li>
175	      </ul>
176	      <p v-if="d.approval.note">
177	        Gerekçe: {{ d.approval.note }}
178	      </p>
179	      <p class="muted">
180	        Metni ya da kitleyi değiştirirseniz onay kalkar; göndermek için yeniden onaylamanız gerekir.
181	      </p>
182	      <!-- R13: what goes out is the approved text; while the editor shows
183	           another, unsaved one, the send waits. -->
184	      <p
185	        v-if="store.contentDirty"
186	        class="muted"
187	        data-test="unsaved-content"
188	      >
189	        İçerikte kaydedilmemiş değişiklik var. Gönderilecek olan onaylanan metindir: değişikliği kaydedin (onay kalkar) ya da geri alın.
190	      </p>
191	      <div class="choices">
192	        <SendDialog
193	          v-if="d.status === 'approved'"
194	          :busy="props.busy || store.contentDirty"
195	        />
196	        <SchedulePanel :busy="props.busy" />
197	      </div>
198	    </div>
199	  </section>
200	</template>
201	
202	<style scoped>
203	/* What still blocks approval: a to-do list, not an error. */
204	.blockers {
205	  list-style: none;
206	  margin: 0;
207	  padding: 0;
208	  display: grid;
209	  gap: 0.4rem;
210	}
211	.blockers > li {
212	  position: relative;
213	  padding-left: 1.6rem;
214	}
215	.blockers > li::before {
216	  content: '';
217	  position: absolute;
218	  left: 0;
219	  top: 0.2rem;
220	  width: 16px;
221	  height: 16px;
222	  border-radius: 50%;
223	  border: 1.5px solid var(--line-strong);
224	  background: var(--sunken);
225	}
226	.choices {
227	  display: flex;
228	  flex-wrap: wrap;
229	  gap: 0.6rem;
230	  align-items: flex-start;
231	}
232	/* An open question (send or plan) takes the whole row. */
233	.choices > :has(.dialog),
234	.choices > :has(.form) {
235	  flex-basis: 100%;
236	}
237	.acks {
238	  display: grid;
239	  gap: 0.4rem;
240	  padding: 0.6rem 0.8rem;
241	  background: var(--warn-soft);
242	  border: 1px solid var(--warn-line);
243	  border-radius: 6px;
244	}
245	.acks p {
246	  margin: 0;
247	  font-weight: 600;
248	}
249	.note {
250	  display: grid;
251	  gap: 0.25rem;
252	}
253	.count {
254	  justify-self: end;
255	  color: var(--muted);
256	  font-size: 0.8rem;
257	  font-variant-numeric: tabular-nums;
258	}
259	.count.over {
260	  color: var(--bad);
261	  font-weight: 600;
262	}
263	textarea {
264	  font: inherit;
265	  padding: 0.4rem;
266	}
267	p {
268	  margin: 0;
269	}
270	.muted {
271	  color: var(--muted);
272	  font-size: 0.85rem;
273	}
274	</style>
275	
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
16	// A 409: the campaign changed elsewhere; it is read as it is now.
17	async function reloadCampaign() {
18	  error.value = null
19	  await store.refresh()
20	}
21	const d = computed(() => store.detail)
22	const plan = computed(() => d.value?.schedule ?? null)
23	const channels = computed<ChannelName[]>(() => d.value?.approval?.channels ?? [])
24	
25	const open = ref(false)
26	const when = ref('')
27	const saving = ref(false)
28	const error = ref<ApiError | null>(null)
29	
30	// A clock for the page: the form's bounds stay current while it is open,
31	// and a plan whose moment has come is followed into its send (the page
32	// re-reads the campaign until the worker has started it).
33	const now = ref(Date.now())
34	const tick = setInterval(() => {
35	  now.value = Date.now()
36	  if (d.value?.status === 'scheduled' && plan.value && now.value >= Date.parse(plan.value.send_at)) {
37	    void store.refresh()
38	  }
39	}, 5_000)
40	onUnmounted(() => clearInterval(tick))
41	
42	// A generation running in this or another tab: its result would undo the
43	// approval, so planning waits (the server refuses it too).
44	const generating = computed(() => store.generating || d.value?.generation.in_progress === true)
45	
46	// The earliest and latest moments the server takes: a minute ahead, at most
47	// 30 days ahead (the server checks the same on its clock).
48	const min = computed(() => istanbulInputValue(new Date(now.value + 60_000)))
49	const max = computed(() => istanbulInputValue(new Date(now.value + 30 * 24 * 3600_000)))
50	const problem = computed(() => {
51	  if (when.value === '') return ''
52	  if (when.value < min.value) return 'Seçilen an geçmişte ya da bir dakikadan yakın; daha ileri bir saat seçin.'
53	  if (when.value > max.value) return 'En fazla 30 gün sonrası planlanabilir.'
54	  return ''
55	})
56	
57	function reach(ch: ChannelName): number {
58	  return d.value?.segment?.counts[ch].reachable ?? 0
59	}
60	const estimateNow = computed(() => channels.value.map((ch) => `${channelLabels[ch]} ${reach(ch)}`).join(' · '))
61	const estimatePlanned = computed(() =>
62	  channels.value.map((ch) => `${channelLabels[ch]} ${plan.value?.estimate[ch] ?? 0}`).join(' · '),
63	)
64	
65	function openForm() {
66	  when.value = ''
67	  error.value = null
68	  open.value = true
69	}
70	
71	async function confirm() {
72	  if (saving.value || problem.value || when.value === '') return
73	  saving.value = true
74	  error.value = null
75	  try {
76	    await store.schedule(fromIstanbulInput(when.value))
77	    open.value = false
78	  } catch (e) {
79	    error.value = toApiError(e)
80	  } finally {
81	    saving.value = false
82	  }
83	}
84	
85	async function cancel() {
86	  if (saving.value) return
87	  saving.value = true
88	  error.value = null
89	  try {
90	    await store.unschedule()
91	  } catch (e) {
92	    error.value = toApiError(e)
93	    // The plan changed or started meanwhile: show it as it is now.
94	    if (error.value.status === 409) await store.refresh()
95	  } finally {
96	    saving.value = false
97	  }
98	}
99	</script>
100	
101	<template>
102	  <div
103	    v-if="d"
104	    class="schedule"
105	  >
106	    <p
107	      v-if="d.status === 'approved' && plan?.failure"
108	      class="failure"
109	      data-test="schedule-failure"
110	    >
111	      {{ scheduleFailureText[plan.failure] }}
112	    </p>
113	    <template v-if="d.status === 'scheduled' && plan">
114	      <p data-test="schedule-info">
115	        Gönderim planlandı: <strong>{{ istanbulTime(plan.send_at) }}</strong> (İstanbul saati).
116	        Tahmini kitle, planlandığı andaki verilerle: {{ estimatePlanned }}. Gönderim başladığında kitle o anki verilerle
117	        yeniden belirlenir.
118	      </p>
119	      <div>
120	        <button
121	          type="button"
122	          :disabled="saving || props.busy"
123	          data-test="cancel-schedule"
124	          @click="cancel"
125	        >
126	          Planı iptal et
127	        </button>
128	      </div>
129	    </template>
130	    <template v-else-if="d.status === 'approved'">
131	      <div v-if="!open">
132	        <button
133	          type="button"
134	          :disabled="props.busy || store.contentDirty || generating"
135	          data-test="open-schedule"
136	          @click="openForm"
137	        >
138	          İleri bir zamana planla
139	        </button>
140	      </div>
141	      <div
142	        v-else
143	        class="form"
144	        data-test="schedule-form"
145	      >
146	        <label>
147	          Gönderim zamanı (İstanbul saati)
148	          <input
149	            v-model="when"
150	            type="datetime-local"
151	            :min="min"
152	            :max="max"
153	            data-test="schedule-at"
154	          >
155	        </label>
156	        <p
157	          class="muted"
158	          data-test="schedule-estimate"
159	        >
160	          Tahmini kitle (şu an): {{ estimateNow }}. Gönderim başladığında kitle o anki verilerle yeniden belirlenir: bu arada
161	          satın alan ya da izni kalkan kişiye gitmez.
162	        </p>
163	        <p
164	          v-if="problem"
165	          class="problem"
166	          data-test="schedule-problem"
167	        >
168	          {{ problem }}
169	        </p>
170	        <div class="actions">
171	          <button
172	            class="primary"
173	            type="button"
174	            :disabled="saving || props.busy || generating || when === '' || problem !== ''"
175	            data-test="confirm-schedule"
176	            @click="confirm"
177	          >
178	            Planla
179	          </button>
180	          <button
181	            type="button"
182	            :disabled="saving"
183	            @click="open = false"
184	          >
185	            Vazgeç
186	          </button>
187	        </div>
188	      </div>
189	    </template>
190	    <ErrorBanner
191	      :error="error"
192	      :reload="error?.status === 409"
193	      @reload="reloadCampaign"
194	    />
195	  </div>
196	</template>
197	
198	<style scoped>
199	.schedule {
200	  display: grid;
201	  gap: 0.5rem;
202	}
203	.form {
204	  display: grid;
205	  gap: 0.5rem;
206	  border: 1px solid var(--line);
207	  border-radius: 6px;
208	  padding: 0.6rem 0.8rem;
209	}
210	.form label {
211	  display: grid;
212	  gap: 0.3rem;
213	}
214	.actions {
215	  display: flex;
216	  flex-wrap: wrap;
217	  gap: 0.6rem;
218	}
219	.muted {
220	  color: var(--muted);
221	  margin: 0;
222	  font-size: 0.85rem;
223	}
224	.problem,
225	.failure {
226	  margin: 0;
227	  color: var(--bad);
228	}
229	p {
230	  margin: 0;
231	}
232	</style>
233	
```

### Araç çağrısı: Grep

```
{
 "pattern": "export function (istanbulInputValue|fromIstanbulInput|istanbulTime|istanbulShortTime)",
 "path": "~/Desktop/case_study_claude/web/src/i18n/tr.ts",
 "output_mode": "content",
 "-n": true,
 "-A": 14
}
```

#### Araç sonucu

```
20:export function istanbulTime(iso: string): string {
21-  const d = new Date(iso)
22-  return `${istanbulDate.format(d)} ${istanbulClock.format(d)}`
23-}
24-
25-/** Only the Istanbul clock time: "14:00". */
26-export function istanbulClockTime(iso: string): string {
27-  return istanbulClock.format(new Date(iso))
28-}
29-
30-/** A moment for lists: "Bugün 14:00", "Dün 14:00", "Yarın 09:30" or the
31- * full Istanbul date and time; days are Istanbul days. */
32:export function istanbulShortTime(iso: string, now: Date = new Date()): string {
33-  const day = (d: Date) => istanbulInputValue(d).slice(0, 10)
34-  const d = new Date(iso)
35-  const shift = (n: number) => day(new Date(now.getTime() + n * 86_400_000))
36-  const clock = istanbulClock.format(d)
37-  if (day(d) === day(now)) return `Bugün ${clock}`
38-  if (day(d) === shift(-1)) return `Dün ${clock}`
39-  if (day(d) === shift(1)) return `Yarın ${clock}`
40-  return istanbulTime(iso)
41-}
42-
43-/** The value of a datetime-local input for a moment, in Istanbul time. */
44:export function istanbulInputValue(d: Date): string {
45-  const parts = Object.fromEntries(
46-    new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Istanbul', year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' })
47-      .formatToParts(d)
48-      .map((p) => [p.type, p.value]),
49-  )
50-  return `${parts.year}-${parts.month}-${parts.day}T${parts.hour}:${parts.minute}`
51-}
52-
53-/** A datetime-local value read as Istanbul time (UTC+3, no daylight saving
54- * since 2016), as RFC 3339 with its offset. */
55:export function fromIstanbulInput(value: string): string {
56-  return `${value}:00+03:00`
57-}
58-
59-export const scheduleFailureText: Record<string, string> = {
60-  audience_empty: 'Planlanan gönderim başlamadı: o anda ulaşılabilecek kimse kalmamıştı. Kampanya yeniden onaylı; kitleyi kontrol edip yeniden planlayabilir ya da gönderebilirsiniz.',
61-}
62-
63-export const channelLabels: Record<string, string> = { sms: 'SMS', email: 'E-posta' }
64-
65-/** Why a message failed (D12, R20e). */
66-export const failureLabels: Record<string, string> = {
67-  rejected: 'Sağlayıcı reddetti',
68-  exhausted: 'Denemeler tükendi',
69-  outcome_unknown: 'Belirsiz: sağlayıcıdan sonuç alınamadı',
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
47	// A 409 (changed in another tab, nobody left, a plan made meanwhile): the
48	// send is not repeated; the campaign is read as it is now.
49	async function reloadCampaign() {
50	  error.value = null
51	  open.value = false
52	  await store.refresh()
53	}
54	
55	async function send() {
56	  sending.value = true
57	  try {
58	    await store.send()
59	    error.value = null
60	    open.value = false
61	  } catch (e) {
62	    error.value = toApiError(e)
63	  } finally {
64	    sending.value = false
65	  }
66	}
67	</script>
68	
69	<template>
70	  <div class="send">
71	    <button
72	      type="button"
73	      class="primary"
74	      :disabled="props.busy || sending || open"
75	      data-test="open-send"
76	      @click="ask"
77	    >
78	      Şimdi gönder
79	    </button>
80	    <div
81	      v-if="open"
82	      class="dialog"
83	      data-test="send-dialog"
84	    >
85	      <p><strong>Gönderim başlasın mı?</strong> {{ asOf ? `${asOf} sayımına göre` : 'Kitle sayımına göre' }}:</p>
86	      <ul>
87	        <li
88	          v-for="r in rows"
89	          :key="r.ch"
90	        >
91	          {{ channelLabels[r.ch] }}: {{ fmt.format(r.n) }} kişi
92	        </li>
93	      </ul>
94	      <p class="num">
95	        Toplam {{ fmt.format(total) }} mesaj; {{ duration }} sürer.
96	      </p>
97	      <p
98	        v-if="store.detail?.ab_test"
99	        data-test="send-ab"
100	      >
101	        A/B testi açık: her dildeki kitle ikiye bölünür, her kişi hep aynı metni alır.
102	      </p>
103	      <p class="muted">
104	        Gönderim başlayınca geri alınamaz ve kampanya düzenlenemez. İzni o ana kadar kalkan kişiler atlanır.
105	      </p>
106	      <ErrorBanner
107	        :error="error"
108	        :retry="error?.status !== 409"
109	        :reload="error?.status === 409"
110	        @retry="send"
111	        @reload="reloadCampaign"
112	      />
113	      <div class="actions">
114	        <button
115	          ref="confirmButton"
116	          type="button"
117	          class="primary"
118	          :disabled="sending || error?.status === 409"
119	          data-test="confirm-send"
120	          @click="send"
121	        >
122	          Gönderimi başlat
123	        </button>
124	        <button
125	          type="button"
126	          :disabled="sending"
127	          @click="open = false"
128	        >
129	          Vazgeç
130	        </button>
131	      </div>
132	    </div>
133	  </div>
134	</template>
135	
136	<style scoped>
137	.send {
138	  display: grid;
139	  gap: 0.6rem;
140	  justify-items: start;
141	}
142	.dialog {
143	  justify-self: stretch;
144	}
145	.dialog {
146	  border: 1px solid var(--info-line);
147	  background: var(--info-soft);
148	  border-radius: 6px;
149	  padding: 0.7rem 0.9rem;
150	  display: grid;
151	  gap: 0.4rem;
152	}
153	.dialog p,
154	.dialog ul {
155	  margin: 0;
156	}
157	.actions {
158	  display: flex;
159	  flex-wrap: wrap;
160	  gap: 0.6rem;
161	}
162	.muted {
163	  color: var(--muted);
164	  font-size: 0.85rem;
165	}
166	</style>
167	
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
98	        :disabled="disabled || store.contentDirty"
99	        :title="store.contentDirty ? 'Kaydedilmemiş değişiklik var; önce kaydedin ya da geri alın.' : undefined"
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
321	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/ContentEditor.vue",
 "limit": 160
}
```

#### Araç sonucu

```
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
```

### Araç çağrısı: Grep

```
{
 "pattern": "func \\(s \\*Service\\) (PutContent|GenerateContent|Preview)|func variantFor|func abBucket",
 "path": "~/Desktop/case_study_claude/backend/internal/campaign",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/campaign/content.go:247:func (s *Service) PutContent(ctx context.Context, id string, version int, in ContentInput) (Detail, error) {
backend/internal/campaign/content.go:331:func (s *Service) Preview(ctx context.Context, id string, userID int64) (Preview, error) {
backend/internal/campaign/content.go:402:func variantFor(c Campaign, cv *ContentVersion, language string, userID int64) string {
backend/internal/campaign/content.go:420:func abBucket(campaignID string, userID int64) int {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/content.go"
}
```

#### Araç sonucu

```
1	package campaign
2	
3	import (
4		"context"
5		"crypto/md5" //nolint:gosec // a bucket, not a secret: the same hash as the SQL split
6		"fmt"
7		"slices"
8		"strconv"
9		"strings"
10		"sync"
11		"time"
12	
13		"github.com/jackc/pgx/v5"
14	
15		"scc/internal/apperr"
16		"scc/internal/content"
17		"scc/internal/ids"
18		"scc/internal/jsonx"
19		"scc/internal/llm"
20		"scc/internal/segment"
21		"scc/internal/textx"
22	)
23	
24	// MessageConfig is what rendering needs beyond the campaign: the SMS footer
25	// (Y25) and the unsubscribe link (D15).
26	type MessageConfig struct {
27		SMSFooter      string
28		PublicBaseURL  string
29		UnsubscribeKey string
30	}
31	
32	// ContentMaxTokens bounds the content answer, thinking included (phase 4
33	// plan, decision 6).
34	const ContentMaxTokens = 64000
35	
36	// ContentVersion is one immutable content_versions row. Warnings are computed
37	// against the current brief and link whenever the campaign is read; the row
38	// keeps the ones of its own time for audit.
39	type ContentVersion struct {
40		ID        string          `json:"id"`
41		Seq       int             `json:"seq"`
42		Source    string          `json:"source"`
43		LLMCallID *string         `json:"-"`
44		Content   content.Content `json:"content"`
45		// Variants are the other text sets (D30): "en" for English speakers.
46		Variants map[string]content.Content `json:"variants"`
47		Warnings []content.Warning          `json:"warnings"`
48		Lengths  ContentLengths             `json:"lengths"`
49		// VariantLengths are the worst-case lengths of the other sets.
50		VariantLengths map[string]ContentLengths `json:"variant_lengths,omitempty"`
51		Digest         string                    `json:"digest"`
52		LLM            *LLMInfo                  `json:"llm,omitempty"`
53		CreatedAt      time.Time                 `json:"created_at"`
54	}
55	
56	// Set is every text set of the version, the Turkish one under "tr".
57	func (v ContentVersion) Set() content.Set {
58		s := content.Set{content.SetTR: v.Content}
59		for k, c := range v.Variants {
60			s[k] = c
61		}
62		return s
63	}
64	
65	// ContentLengths are the worst-case lengths of the three texts (Y4).
66	type ContentLengths struct {
67		SMS     int `json:"sms"`
68		Subject int `json:"subject"`
69		Body    int `json:"body"`
70	}
71	
72	// ContentEnv tells the editor how the server measures (Y4): the footer and,
73	// per channel, the longest value of each variable in the audience.
74	type ContentEnv struct {
75		SMSFooter string             `json:"sms_footer"`
76		Variables []content.Variable `json:"variables"`
77		// VariablesByLanguage are the variables with each language's fallbacks
78		// (D30): the editor measures the English set with the English ones.
79		VariablesByLanguage map[string][]content.Variable `json:"variables_by_language"`
80		Bounds              struct {
81			SMS   content.Bounds `json:"sms"`
82			Email content.Bounds `json:"email"`
83		} `json:"bounds"`
84	}
85	
86	func newContentEnv(env content.Env) *ContentEnv {
87		e := &ContentEnv{SMSFooter: env.Footer, Variables: content.Variables, VariablesByLanguage: map[string][]content.Variable{}}
88		for _, l := range content.Languages {
89			e.VariablesByLanguage[l] = content.VariablesFor(l)
90		}
91		e.Bounds.SMS, e.Bounds.Email = env.SMS, env.Email
92		return e
93	}
94	
95	var (
96		smsChannel, _   = segment.ChannelByName("sms")
97		emailChannel, _ = segment.ChannelByName("email")
98	)
99	
100	// contentEnv measures the audience of a rule: the longest value of every
101	// variable among the people each channel reaches (Y4).
102	func (s *Service) contentEnv(ctx context.Context, q Query, r segment.Rule) (content.Env, error) {
103		sms, err := variableBounds(ctx, q, r, smsChannel)
104		if err != nil {
105			return content.Env{}, err
106		}
107		email, err := variableBounds(ctx, q, r, emailChannel)
108		if err != nil {
109			return content.Env{}, err
110		}
111		return content.Env{Footer: s.messages.SMSFooter, SMS: sms, Email: email}, nil
112	}
113	
114	// ContentJob is a content generation in progress: StartContent took the
115	// lease, Run streams the step and writes the result, Close releases the
116	// lease if Run did not.
117	type ContentJob struct {
118		s        *Service
119		id       string
120		version  int
121		token    string
122		lease    lease
123		audience string
124		env      content.Env
125	
126		mu       sync.Mutex
127		released bool
128	}
129	
130	// StartContent does every check that can fail before the stream starts: a
131	// stale version, a running generation, a missing audience (409s) (R7, R33d).
132	func (s *Service) StartContent(ctx context.Context, id string, version int) (*ContentJob, error) {
133		if !ids.Valid(id) {
134			return nil, notFound()
135		}
136		if s.runner == nil {
137			return nil, apperr.New(apperr.LLMUnavailable, "no LLM is configured")
138		}
139		token := ids.New()
140		l, err := acquireLease(ctx, s.db, id, version, token)
141		if err != nil {
142			return nil, err
143		}
144		j := &ContentJob{s: s, id: id, version: version, token: token, lease: l}
145		if l.segmentVersionID == nil {
146			j.Close()
147			return nil, apperr.New(apperr.SegmentRequired, "content needs an audience first")
148		}
149		sv, err := getSegmentVersion(ctx, s.db, *l.segmentVersionID)
150		if err == nil {
151			j.env, err = s.contentEnv(ctx, s.db, sv.Rule)
152		}
153		if err != nil {
154			j.Close()
155			return nil, err
156		}
157		j.audience = audienceSummary(sv.Rule)
158		return j, nil
159	}
160	
161	// Run streams the content step to obs and stores a valid result with a CAS
162	// on the version and the lease (D13). A failure saves nothing (R7d).
163	func (j *ContentJob) Run(ctx context.Context, obs llm.Observer) (Detail, error) {
164		keys := content.SetKeys(j.lease.languages, j.lease.ab)
165		step := ContentStep(j.env, j.lease.brief, j.audience, j.lease.channels, keys, obs)
166		res, err := j.s.runner.Run(ctx, step, j.s.recorder(j.id))
167		if err != nil {
168			j.Close()
169			return Detail{}, j.s.ran("content", llmError(err))
170		}
171		_ = j.s.ran("content", nil)
172		set, ok := res.Value.(content.Set)
173		if !ok {
174			j.Close()
175			return Detail{}, fmt.Errorf("content step returned %T", res.Value)
176		}
177		callID := res.CallID
178		cv := ContentVersion{ID: ids.New(), Source: "llm", LLMCallID: &callID, Content: set[content.SetTR], Variants: variantsOf(set)}
179		var d Detail
180		err = pgx.BeginFunc(ctx, j.s.db, func(tx pgx.Tx) error {
181			if _, err := editLeased(ctx, tx, j.id, j.version, j.token, []assign{setContentVersion(cv.ID)}); err != nil {
182				return err
183			}
184			warnings := content.WarningsSet(j.lease.brief, j.lease.cta, j.lease.channels, cv.Set())
185			if err := insertContentVersion(ctx, tx, j.id, &cv, warnings); err != nil {
186				return err
187			}
188			var err error
189			d, err = j.s.detail(ctx, tx, j.id)
190			return err
191		})
192		if err != nil {
193			j.Close()
194			return Detail{}, err
195		}
196		j.mu.Lock()
197		j.released = true // the CAS released the lease
198		j.mu.Unlock()
199		return d, nil
200	}
201	
202	// Fields are the flat answer fields of the sets the job asks for, in the
203	// order the draft shows them (D30).
204	func (j *ContentJob) Fields() []string {
205		var out []string
206		for _, key := range content.SetKeys(j.lease.languages, j.lease.ab) {
207			for _, f := range []string{content.FieldSMS, content.FieldSubject, content.FieldBody} {
208				out = append(out, content.FieldName(key, f))
209			}
210		}
211		return out
212	}
213	
214	// Close releases the lease if the job still holds it; it is safe to call
215	// more than once.
216	func (j *ContentJob) Close() {
217		j.mu.Lock()
218		defer j.mu.Unlock()
219		if j.released {
220			return
221		}
222		j.released = true
223		j.s.release(context.Background(), j.id, j.token)
224	}
225	
226	// PutContent stores texts written or edited by a person (R11) after the same
227	// checks as LLM output, in the worst case of the current audience.
228	// ContentInput is the body of PUT /content: the Turkish texts and, for a
229	// campaign with more languages, the other sets (D30).
230	type ContentInput struct {
231		content.Content
232		Variants map[string]content.Content `json:"variants"`
233	}
234	
235	// variantsOf is a set without its Turkish texts: what the variants column
236	// holds.
237	func variantsOf(s content.Set) map[string]content.Content {
238		out := map[string]content.Content{}
239		for k, c := range s {
240			if k != content.SetTR {
241				out[k] = c
242			}
243		}
244		return out
245	}
246	
247	func (s *Service) PutContent(ctx context.Context, id string, version int, in ContentInput) (Detail, error) {
248		if !ids.Valid(id) {
249			return Detail{}, notFound()
250		}
251		c, err := get(ctx, s.db, id)
252		if err != nil {
253			return Detail{}, err
254		}
255		if c.SegmentVersionID == nil {
256			return Detail{}, apperr.New(apperr.SegmentRequired, "content needs an audience first")
257		}
258		sv, err := getSegmentVersion(ctx, s.db, *c.SegmentVersionID)
259		if err != nil {
260			return Detail{}, err
261		}
262		env, err := s.contentEnv(ctx, s.db, sv.Rule)
263		if err != nil {
264			return Detail{}, err
265		}
266		// Only the sets the campaign writes for are taken (D30).
267		allowed := content.SetKeys(c.ContentLanguages, c.ABTest)
268		set := content.Set{content.SetTR: in.Content}
269		for k, v := range in.Variants {
270			if !slices.Contains(allowed, k) || k == content.SetTR {
271				return Detail{}, apperr.New(apperr.ValidationFailed, "the campaign does not use this text set").WithFields([]apperr.Field{
272					{Path: "/variants/" + textx.Truncate(k, 10), Code: jsonx.CodeSchemaViolation, Params: map[string]any{"enum": allowed}}})
273			}
274			set[k] = v
275		}
276		canonSet, issues := content.CheckSet(set, env)
277		if len(issues) > 0 {
278			return Detail{}, apperr.New(apperr.ContentInvalid, "the content is invalid").WithFields(Fields(issues))
279		}
280		canon := canonSet[content.SetTR]
281		cv := ContentVersion{ID: ids.New(), Source: "human", Content: canon, Variants: variantsOf(canonSet)}
282		var d Detail
283		err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
284			if _, err := edit(ctx, tx, id, version, []assign{setContentVersion(cv.ID)}); err != nil {
285				return err
286			}
287			if err := insertContentVersion(ctx, tx, id, &cv, content.WarningsSet(c.Brief, c.CTAURL, c.Channels, cv.Set())); err != nil {
288				return err
289			}
290			var err error
291			d, err = s.detail(ctx, tx, id)
292			return err
293		})
294		return d, err
295	}
296	
297	// Preview is the content rendered for one recipient and in the worst case
298	// (R10f).
299	type Preview struct {
300		WorstCase Rendered `json:"worst_case"`
301		// WorstCases are the other sets' worst cases (D30), by set key.
302		WorstCases map[string]Rendered `json:"worst_cases,omitempty"`
303		Recipient  *Rendered           `json:"recipient"`
304		Recipients []Recipient         `json:"recipients"`
305	}
306	
307	// Rendered is what a recipient would get. SMS includes the footer; the
308	// e-mail body includes the campaign link and the unsubscribe line, which
309	// BodyLen does not count (R9e).
310	type Rendered struct {
311		UserID int64 `json:"user_id,omitempty"`
312		// Variant is the text set the recipient gets (D30): "tr" or "en".
313		Variant      string `json:"variant"`
314		SMS          string `json:"sms"`
315		SMSLength    int    `json:"sms_length"`
316		EmailSubject string `json:"email_subject"`
317		EmailBody    string `json:"email_body"`
318		SubjectLen   int    `json:"subject_length"`
319		BodyLen      int    `json:"body_length"`
320	}
321	
322	// Recipient is one selectable recipient of the preview: no address.
323	type Recipient struct {
324		ID        int64  `json:"id"`
325		FirstName string `json:"first_name"`
326		LastName  string `json:"last_name"`
327	}
328	
329	// Preview renders the campaign's content (R10f): in the worst case of the
330	// audience, and for one recipient of it when userID is set.
331	func (s *Service) Preview(ctx context.Context, id string, userID int64) (Preview, error) {
332		if !ids.Valid(id) {
333			return Preview{}, notFound()
334		}
335		c, err := get(ctx, s.db, id)
336		if err != nil {
337			return Preview{}, err
338		}
339		if c.ContentVersionID == nil {
340			return Preview{}, apperr.New(apperr.ContentRequired, "the campaign has no content yet")
341		}
342		if c.SegmentVersionID == nil {
343			return Preview{}, apperr.New(apperr.SegmentRequired, "the campaign has no audience yet")
344		}
345		sv, err := getSegmentVersion(ctx, s.db, *c.SegmentVersionID)
346		if err != nil {
347			return Preview{}, err
348		}
349		cv, err := getContentVersion(ctx, s.db, *c.ContentVersionID)
350		if err != nil {
351			return Preview{}, err
352		}
353		var p Preview
354		smsWorst, err := longestValues(ctx, s.db, sv.Rule, smsChannel)
355		if err != nil {
356			return p, err
357		}
358		emailWorst, err := longestValues(ctx, s.db, sv.Rule, emailChannel)
359		if err != nil {
360			return p, err
361		}
362		sample, err := s.unsubscribeURL(ctx, c.ID, 0)
363		if err != nil {
364			return p, err
365		}
366		p.WorstCase = s.render(c, cv.Content, content.SetTR, smsWorst, emailWorst, sample, true, true)
367		used, _ := usedSet(c, &cv)
368		for _, k := range used.Keys() {
369			if k == content.SetTR {
370				continue
371			}
372			if p.WorstCases == nil {
373				p.WorstCases = map[string]Rendered{}
374			}
375			p.WorstCases[k] = s.render(c, used[k], k, smsWorst, emailWorst, sample, true, true)
376		}
377		if p.Recipients, err = recipients(ctx, s.db, sv.Rule, c.Channels); err != nil {
378			return p, err
379		}
380		if userID > 0 {
381			r, err := recipient(ctx, s.db, sv.Rule, c, userID)
382			if err != nil {
383				return p, err
384			}
385			url, err := s.unsubscribeURL(ctx, c.ID, userID)
386			if err != nil {
387				return p, err
388			}
389			key := variantFor(c, &cv, r.language, userID)
390			out := s.render(c, cv.Set()[key], key, r.values, r.values, url, r.sms, r.email)
391			out.UserID = userID
392			p.Recipient = &out
393		}
394		return p, nil
395	}
396	
397	// variantFor is the set a recipient gets (D30): the English one for an
398	// English speaker when the campaign writes for English and has it, Turkish
399	// otherwise; with an A/B test, the B set of that language for the half of
400	// the people whose bucket is 1 (abBucket). dispatch.Enqueue makes the same
401	// choice in SQL.
402	func variantFor(c Campaign, cv *ContentVersion, language string, userID int64) string {
403		key := content.SetTR
404		if language == "en" && contains(c.ContentLanguages, "en") {
405			if _, ok := cv.Variants[content.SetEN]; ok {
406				key = content.SetEN
407			}
408		}
409		if c.ABTest && abBucket(c.ID, userID) == 1 {
410			if _, ok := cv.Variants[key+"_b"]; ok {
411				key += "_b"
412			}
413		}
414		return key
415	}
416	
417	// abBucket is a person's arm of a campaign's A/B test: the first byte of
418	// md5("<campaign id>:<user id>"), even or odd. Deterministic, so a person
419	// gets the same arm on every channel and every expansion (D30).
420	func abBucket(campaignID string, userID int64) int {
421		sum := md5.Sum([]byte(campaignID + ":" + strconv.FormatInt(userID, 10)))
422		return int(sum[0] % 2)
423	}
424	
425	func (s *Service) render(c Campaign, tpl content.Content, key string, smsValues, emailValues map[string]string, unsubscribe string, sms, email bool) Rendered {
426		out := Rendered{Variant: key}
427		lang := content.LangOf(key)
428		if sms && contains(c.Channels, "sms") {
429			out.SMS = content.SMS(content.RenderLang(tpl.SMSText, smsValues, lang), s.messages.SMSFooter)
430			out.SMSLength = textx.Len(out.SMS)
431		}
432		if email && contains(c.Channels, "email") {
433			out.EmailSubject = content.RenderLang(tpl.EmailSubject, emailValues, lang)
434			body := content.RenderLang(tpl.EmailBody, emailValues, lang)
435			out.EmailBody = content.EmailBodyLang(body, c.CTAURL, unsubscribe, lang)
436			out.SubjectLen, out.BodyLen = textx.Len(out.EmailSubject), textx.Len(body)
437		}
438		return out
439	}
440	
441	// unsubscribeURL is the link the e-mail of a recipient will carry: the
442	// message id is the one the worker's expansion will create (D3, D15).
443	func (s *Service) unsubscribeURL(ctx context.Context, campaignID string, userID int64) (string, error) {
444		var messageID string
445		if err := s.db.QueryRow(ctx, `SELECT message_id($1, 'email', $2)::text`, campaignID, userID).Scan(&messageID); err != nil {
446			return "", err
447		}
448		return content.UnsubscribeURL(s.messages.PublicBaseURL, s.messages.UnsubscribeKey, messageID), nil
449	}
450	
451	func contains(list []string, s string) bool {
452		for _, v := range list {
453			if v == s {
454				return true
455			}
456		}
457		return false
458	}
459	
460	// ContentStep is the content.v2 step for a campaign (D30: every set asked): the prompt, the schema,
461	// the JSON envelope (the brief as data, the limits, the variables with their
462	// longest values, the footer) and the validator every answer must pass.
463	// Nothing about a recipient reaches the model (R30d).
464	func ContentStep(env content.Env, brief, audience string, channels, sets []string, obs llm.Observer) llm.Step {
465		if len(sets) == 0 {
466			sets = []string{content.SetTR}
467		}
468		// The longest value a variable can take in any set: the audience's
469		// longest, or the longest fallback of the languages asked (D30).
470		vars := make([]envVariable, len(content.Variables))
471		for i, v := range content.Variables {
472			n := max(env.SMS[v.Name], env.Email[v.Name])
473			for _, key := range sets {
474				for _, lv := range content.VariablesFor(content.LangOf(key)) {
475					if lv.Name == v.Name {
476						n = max(n, textx.Len(lv.Fallback))
477					}
478				}
479			}
480			vars[i] = envVariable{Name: v.Name, MaxLength: n}
481		}
482		return llm.Step{
483			Name:          "content",
484			PromptVersion: llm.PromptContentV2,
485			System:        llm.Prompt(llm.PromptContentV2),
486			Schema:        content.SetAPISchema(sets),
487			MaxTokens:     ContentMaxTokens,
488			Envelope: func(r *llm.Repair) (string, error) {
489				e := contentEnvelope{
490					Brief: brief, Audience: audience, Channels: channels, Sets: sets, Variables: vars, SMSFooter: env.Footer,
491					Limits: map[string]int{"sms_text": content.SMSLimit, "email_subject": content.SubjectLimit, "email_body": content.BodyLimit},
492				}
493				if r != nil {
494					e.Repair = &repairInput{Round: r.Round, PreviousOutput: r.PreviousOutput, Errors: r.Issues}
495				}
496				return marshalEnvelope(e)
497			},
498			Validate: func(out string) llm.Verdict {
499				set, issues := content.ValidateSet([]byte(out), sets, env)
500				if len(issues) > 0 {
501					return llm.Verdict{Issues: issues}
502				}
503				return llm.Verdict{Value: set}
504			},
505			Observer: obs,
506		}
507	}
508	
509	type contentEnvelope struct {
510		Brief     string         `json:"brief"`
511		Audience  string         `json:"audience"`
512		Channels  []string       `json:"channels"`
513		Sets      []string       `json:"sets"`
514		Limits    map[string]int `json:"limits"`
515		Variables []envVariable  `json:"variables"`
516		SMSFooter string         `json:"sms_footer"`
517		Repair    *repairInput   `json:"repair,omitempty"`
518	}
519	
520	type envVariable struct {
521		Name      string `json:"name"`
522		MaxLength int    `json:"max_length"`
523	}
524	
525	// audienceSummary describes a rule for the model, without any recipient.
526	func audienceSummary(r segment.Rule) string {
527		parts := make([]string, 0, len(r.Conditions))
528		for _, c := range r.Conditions {
529			switch {
530			case len(c.Values) > 0:
531				parts = append(parts, c.Field+" "+c.Op+" ["+strings.Join(c.Values, ", ")+"]")
532			case c.Value != nil && c.WindowDays != nil:
533				parts = append(parts, c.Field+" "+c.Op+" "+strconv.Itoa(*c.Value)+" in the last "+strconv.Itoa(*c.WindowDays)+" days")
534			}
535		}
536		return strings.Join(parts, "; ")
537	}
538	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/dispatch/ratelimit.go"
}
```

#### Araç sonucu

```
1	package dispatch
2	
3	import (
4		"context"
5		"errors"
6		"fmt"
7		"math"
8		"time"
9	
10		"github.com/jackc/pgx/v5"
11	)
12	
13	// Slots are n consecutive sending slots of a channel (D2): slot k starts at
14	// Start + k·Interval on the database clock (clock.app_now). At is the
15	// database clock as the statement read it, Sent and Received the moments
16	// (on this process's clock) the request left and its reply arrived: the
17	// dispatcher maps the slots to its own clock with them (dbClock).
18	type Slots struct {
19		Start    time.Time // slot 0, database clock
20		At       time.Time // the database clock when the statement ran
21		Sent     time.Time // the request left (local, monotonic)
22		Received time.Time // its reply arrived (local, monotonic)
23		Interval time.Duration
24		N        int
25	}
26	
27	// Interval is the slot spacing of a rate, rounded up to the microsecond so
28	// the rate never exceeds the limit (90/s: 11112 µs).
29	func Interval(rate float64) time.Duration {
30		if rate <= 0 {
31			return time.Second
32		}
33		return time.Duration(math.Ceil(1e6/rate)) * time.Microsecond
34	}
35	
36	// Reserve takes n slots of a channel's GCRA row in one statement (D2): the
37	// theoretical arrival time moves on by n intervals from where it was, or
38	// from lead after now if that is later, so that the first slot of an idle
39	// channel is not already past when the reply arrives. All workers share the
40	// row, so the limit holds for every campaign and worker together (Y10).
41	func Reserve(ctx context.Context, db DB, channel string, n int, interval, lead time.Duration) (Slots, error) {
42		var start, at time.Time
43		sent := time.Now()
44		err := db.QueryRow(ctx, `UPDATE rate_limits
45			SET tat = greatest(tat, clock.app_now() + $4::bigint * interval '1 microsecond')
46			          + ($2::bigint * $3::bigint) * interval '1 microsecond'
47			WHERE channel = $1
48			RETURNING tat - ($2::bigint * $3::bigint) * interval '1 microsecond',
49			          clock.app_now() + (clock_timestamp() - now())`,
50			channel, n, interval.Microseconds(), lead.Microseconds()).Scan(&start, &at)
51		received := time.Now()
52		if errors.Is(err, pgx.ErrNoRows) {
53			return Slots{}, errors.New("dispatch: no rate limit row for channel " + channel)
54		}
55		if err != nil {
56			return Slots{}, fmt.Errorf("reserve slots: %w", err)
57		}
58		return Slots{Start: start, At: at, Sent: sent, Received: received, Interval: interval, N: n}, nil
59	}
60	
61	// ReserveFunc is the signature of Reserve; Config.Reserve can replace it in
62	// a test (a reply that comes back late).
63	type ReserveFunc func(ctx context.Context, db DB, channel string, n int, interval, lead time.Duration) (Slots, error)
64	
65	// slotLead is how far ahead of now the first slot of an idle channel lies:
66	// longer than a usual reservation round trip.
67	const slotLead = 25 * time.Millisecond
68	
69	func seconds(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }
70	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/dispatch/clock.go"
}
```

#### Araç sonucu

```
1	package dispatch
2	
3	import (
4		"sync"
5		"time"
6	)
7	
8	// dbClock maps the database's clock (clock.app_now, the clock the slots are
9	// on) to this process's own monotonic clock, so that every worker sends a
10	// slot at the same moment, however long its reservation's reply took (D2).
11	//
12	// Each reservation is a sample: the statement read the database clock at
13	// some moment between the request leaving (sent) and its reply arriving
14	// (received); taking the midpoint is wrong by at most half that round trip.
15	// The mapping uses the sample with the shortest round trip of the last
16	// clockWindow, so a slow reply (a commit, the network, a busy machine) does
17	// not move it. A sample that disagrees with the mapping by more than both
18	// round trips allow means one of the clocks jumped (a test moved the
19	// database clock, the machine slept): the old samples are dropped.
20	type dbClock struct {
21		mu      sync.Mutex
22		samples []clockSample // oldest first
23	}
24	
25	type clockSample struct {
26		local time.Time     // midpoint of sent and received; carries the monotonic reading
27		db    time.Time     // the database clock read by the statement
28		rtt   time.Duration // received - sent
29	}
30	
31	const (
32		clockWindow = 30 * time.Second
33		clockSlack  = 20 * time.Millisecond // drift and rounding a disagreement may show without a jump
34	)
35	
36	// observe adds the sample of one reservation.
37	func (c *dbClock) observe(sent, received, db time.Time) {
38		s := clockSample{local: sent.Add(received.Sub(sent) / 2), db: db, rtt: received.Sub(sent)}
39		c.mu.Lock()
40		defer c.mu.Unlock()
41		keep := c.samples[:0]
42		for _, o := range c.samples {
43			if s.local.Sub(o.local) <= clockWindow {
44				keep = append(keep, o)
45			}
46		}
47		c.samples = keep
48		if best, ok := c.best(); ok {
49			diff := offset(s) - offset(best)
50			if diff < 0 {
51				diff = -diff
52			}
53			if diff > (s.rtt+best.rtt)/2+clockSlack {
54				c.samples = c.samples[:0]
55			}
56		}
57		c.samples = append(c.samples, s)
58	}
59	
60	// local is the moment on this process's clock when the database clock
61	// shows t. Without a sample it is t as it stands (never used before the
62	// first reservation, which brings one).
63	func (c *dbClock) local(t time.Time) time.Time {
64		c.mu.Lock()
65		defer c.mu.Unlock()
66		best, ok := c.best()
67		if !ok {
68			return t
69		}
70		return best.local.Add(t.Sub(best.db))
71	}
72	
73	func (c *dbClock) best() (clockSample, bool) {
74		if len(c.samples) == 0 {
75			return clockSample{}, false
76		}
77		best := c.samples[0]
78		for _, s := range c.samples[1:] {
79			if s.rtt <= best.rtt {
80				best = s
81			}
82		}
83		return best, true
84	}
85	
86	// offset is how far the database clock is ahead of the local wall clock in
87	// a sample (the two clocks' difference, plus the sample's error).
88	func offset(s clockSample) time.Duration {
89		return s.db.Sub(s.local.Round(0))
90	}
91	
```

### Araç çağrısı: Grep

```
{
 "pattern": "\\.(Info|Warn|Error|Debug)\\(\\\"",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content",
 "-n": true,
 "glob": "!*_test.go"
}
```

#### Araç sonucu

```
backend/internal/api/content.go:165:				a.log.Error("panic in content generation", "request_id", RequestID(r.Context()))
backend/internal/api/gate.go:57:				a.log.Error("panic in handler", "request_id", rid, "panic", textx.Truncate(stringify(p), 300))
backend/internal/api/gate.go:62:			a.log.Info("request", "request_id", rid, "method", r.Method, "path", r.URL.Path,
backend/internal/api/respond.go:41:			a.log.Error("request failed", "request_id", RequestID(r.Context()), "error", err.Error())
backend/internal/dispatch/dispatcher.go:130:		x.d.Log.Warn("drain budget spent; leases will expire", "channel", ch)
backend/internal/dispatch/dispatcher.go:141:			c.x.d.Log.Error("channel round panicked", "channel", c.ch, "panic", logx.PanicValue(r), "stack", string(debug.Stack()))
backend/internal/dispatch/dispatcher.go:184:		x.d.Log.Error("lease failed", "channel", c.ch, "error", err.Error())
backend/internal/dispatch/dispatcher.go:224:			x.d.Log.Error("prepare failed", "channel", c.ch, "error", err.Error())
backend/internal/dispatch/dispatcher.go:245:			x.d.Log.Error("reserve failed", "channel", c.ch, "error", err.Error())
backend/internal/dispatch/dispatcher.go:474:				c.x.d.Log.Warn("result dropped: the lease was lost", "channel", c.ch, "campaign_id", f.CampaignID, "message_id", f.ID)
backend/internal/dispatch/dispatcher.go:479:			c.x.d.Log.Error("result not written", "channel", c.ch, "campaign_id", f.CampaignID, "message_id", f.ID, "error", err.Error())
backend/internal/dispatch/dispatcher.go:507:		c.x.d.Log.Error("message work panicked", "channel", c.ch, "message_id", id, "panic", logx.PanicValue(r), "stack", string(debug.Stack()))
backend/internal/dispatch/dispatcher.go:515:		c.x.d.Log.Error("release failed", "channel", c.ch, "error", err.Error())
backend/internal/httpx/httpx.go:49:	log.Info("http server started", "addr", ln.Addr().String())
backend/internal/httpx/httpx.go:60:	log.Info("shutting down", "grace", grace.String())
backend/internal/httpx/httpx.go:69:	log.Info("stopped")
backend/internal/httpx/httpx.go:127:				log.Warn("readiness check failed", "check", name, "error", err.Error())
backend/internal/live/live.go:275:		h.log.Warn("snapshot poll failed", "campaign_id", campaignID, "error", err.Error())
backend/internal/migrateseed/migrateseed.go:81:	log.Info("migrate-seed finished",
backend/internal/mockllm/mockllm.go:199:	m.d.Log.Info("mock-llm request", "scenario", scenario, "sighting", n, "repair", repair, "stream", stream)
backend/internal/mockprovider/mockprovider.go:374:		s.d.Log.Error("request log failed", "error", err.Error())
backend/internal/worker/run.go:50:				d.Log.Error("expansion failed", "error", err.Error())
backend/internal/worker/run.go:54:				d.Log.Info("campaign expanded", "campaign_id", id)
backend/internal/worker/run.go:67:				d.Log.Error("starting scheduled campaigns failed", "error", err.Error())
backend/internal/worker/run.go:71:				d.Log.Info("scheduled campaigns started", "count", n)
backend/internal/worker/run.go:75:				d.Log.Error("finalize failed", "error", err.Error())
backend/internal/worker/run.go:78:				d.Log.Info("campaign completed", "campaign_id", id)
backend/internal/worker/run.go:86:				d.Log.Error("idempotency sweep failed", "error", err.Error())
backend/internal/worker/run.go:112:			log.Error("worker loop panicked", "loop", name, "panic", logx.PanicValue(r), "stack", string(debug.Stack()))
backend/internal/worker/run.go:128:			log.Error("campaign work panicked", "loop", loop, "error", e.Error(), "stack", string(p.Stack))
```

### Araç çağrısı: Grep

```
{
 "pattern": "t\\.Skip|time\\.Sleep|\\.only\\(|\\.skip\\(|it\\.todo|test\\.todo",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content",
 "-n": true,
 "glob": "*_test.go"
}
```

#### Araç sonucu

```
backend/internal/api/scenarios_test.go:131:		time.Sleep(50 * time.Millisecond)
backend/internal/dispatch/hardening_test.go:29:	time.Sleep(time.Second)
backend/internal/dispatch/hardening_test.go:59:		time.Sleep(200 * time.Millisecond)
backend/internal/dispatch/hardening_test.go:95:	for deadline := time.Now().Add(within); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
backend/internal/dispatch/pacing_test.go:44:		time.Sleep(s.hold)
backend/internal/dispatch/pacing_test.go:93:		time.Sleep(50 * time.Millisecond)
backend/internal/e2e/e2e_test.go:216:		if tt.Pending+tt.InFlight+tt.Retry+tt.Sent+tt.Failed+tt.Skipped != tt.Total || tt.Total != want {
backend/internal/e2e/e2e_test.go:226:		time.Sleep(100 * time.Millisecond)
backend/internal/httpx/httpx_test.go:107:		time.Sleep(300 * time.Millisecond)
backend/internal/llm/watchdog_test.go:19:		time.Sleep(19 * time.Second)
backend/internal/llm/watchdog_test.go:24:		time.Sleep(60 * time.Second) // silent thinking: no idle limit yet
backend/internal/llm/watchdog_test.go:31:		time.Sleep(14 * time.Second)
backend/internal/llm/watchdog_test.go:33:		time.Sleep(14 * time.Second)
backend/internal/llm/watchdog_test.go:38:		time.Sleep(2 * time.Second) // 16 s of silence
backend/internal/llm/watchdog_test.go:51:		time.Sleep(21 * time.Second)
backend/internal/llm/watchdog_test.go:66:		time.Sleep(time.Minute)
backend/internal/mockprovider/provider_test.go:224:		time.Sleep(5 * time.Millisecond)
backend/internal/mockprovider/provider_test.go:284:	time.Sleep(1100 * time.Millisecond)
backend/internal/mockprovider/provider_test.go:419:	time.Sleep(100 * time.Millisecond)
backend/internal/mockprovider/provider_test.go:424:	time.Sleep(700 * time.Millisecond)
backend/internal/policy/docs_test.go:43:		t.Skip("only meaningful inside the offline test sandbox (make test)")
backend/internal/policy/docs_test.go:59:		t.Skip("a developer machine may have a .env")
backend/internal/skeleton/skeleton_test.go:129:		time.Sleep(200 * time.Millisecond)
backend/internal/worker/crash_test.go:57:		time.Sleep(10 * time.Millisecond)
backend/internal/worker/crash_test.go:233:	time.Sleep(time.Second)
backend/internal/worker/crash_test.go:260:	time.Sleep(1500 * time.Millisecond)
backend/internal/worker/crash_test.go:352:	time.Sleep(500 * time.Millisecond)
backend/internal/worker/worker_test.go:59:		time.Sleep(50 * time.Millisecond)
backend/internal/worker/worker_test.go:73:		time.Sleep(10 * time.Millisecond)
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/dispatch/hardening_test.go"
}
```

#### Araç sonucu

```
1	package dispatch_test
2	
3	import (
4		"context"
5		"errors"
6		"sync/atomic"
7		"testing"
8		"time"
9	
10		"scc/internal/dispatch"
11		"scc/internal/testdb"
12		"scc/internal/testkit"
13	)
14	
15	// Audit, group 1: a failing slot reservation does not spin. The batch goes
16	// back and the channel waits its poll before leasing again, instead of
17	// leasing, failing and releasing in a hot loop.
18	func TestAFailingReservationDoesNotSpin(t *testing.T) {
19		d := testdb.Seeded(t)
20		var calls atomic.Int32
21		s := testkit.StartFullStack(t, d, testkit.FullOptions{Dispatch: func(c *dispatch.Config) {
22			c.Poll = 100 * time.Millisecond
23			c.Reserve = func(context.Context, dispatch.DB, string, int, time.Duration, time.Duration) (dispatch.Slots, error) {
24				calls.Add(1)
25				return dispatch.Slots{}, errors.New("reservation refused")
26			}
27		}})
28		testkit.SendingCampaign(t, s.Stack, []string{"sms"}, pacingRule)
29		time.Sleep(time.Second)
30		// About one try per poll on the channel; a hot loop makes hundreds.
31		if n := calls.Load(); n == 0 || n > 25 {
32			t.Fatalf("%d reservations in 1 s", n)
33		}
34	}
35	
36	// Audit, group 1: a reservation that hangs is given up after the database
37	// call limit; the channel goes on with the next round.
38	func TestAHangingReservationIsGivenUp(t *testing.T) {
39		d := testdb.Seeded(t)
40		var calls atomic.Int32
41		s := testkit.StartFullStack(t, d, testkit.FullOptions{Dispatch: func(c *dispatch.Config) {
42			c.Poll, c.DBTimeout = 50*time.Millisecond, 200*time.Millisecond
43			c.Reserve = func(ctx context.Context, db dispatch.DB, ch string, n int, interval, lead time.Duration) (dispatch.Slots, error) {
44				if calls.Add(1) == 1 {
45					<-ctx.Done() // the database never answers
46					return dispatch.Slots{}, ctx.Err()
47				}
48				return dispatch.Reserve(ctx, db, ch, n, interval, lead)
49			}
50		}})
51		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, pacingRule)
52		deadline := time.Now().Add(30 * time.Second)
53		for time.Now().Before(deadline) {
54			var st string
55			_ = d.Admin.QueryRow(context.Background(), `SELECT status FROM campaigns WHERE id = $1`, id).Scan(&st)
56			if st == "completed" {
57				return
58			}
59			time.Sleep(200 * time.Millisecond)
60		}
61		t.Fatalf("the send did not finish after a hanging reservation (%d calls)", calls.Load())
62	}
63	
64	// Review A #5: a round that panics after leasing gives its batch back at
65	// once. Left to expire, every lease would count a crash, and a panic that
66	// repeats would end innocent messages as failed after five of them (S38).
67	func TestAPanickingRoundGivesItsBatchBack(t *testing.T) {
68		d := testdb.Seeded(t)
69		var calls atomic.Int32
70		s := testkit.StartFullStack(t, d, testkit.FullOptions{Dispatch: func(c *dispatch.Config) {
71			c.Poll, c.Lease = 50*time.Millisecond, 6*time.Second
72			c.Reserve = func(ctx context.Context, db dispatch.DB, ch string, n int, interval, lead time.Duration) (dispatch.Slots, error) {
73				if calls.Add(1) <= 3 {
74					panic("reservation bug")
75				}
76				return dispatch.Reserve(ctx, db, ch, n, interval, lead)
77			}
78		}})
79		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, pacingRule)
80		if st := waitStatus(t, d, id, 30*time.Second); st != "completed" {
81			t.Fatalf("status %s after %d reservations", st, calls.Load())
82		}
83		var crashed int
84		if err := d.Admin.QueryRow(context.Background(), `SELECT count(*) FROM messages WHERE campaign_id = $1 AND crash_count > 0`, id).Scan(&crashed); err != nil {
85			t.Fatal(err)
86		}
87		if crashed != 0 {
88			t.Fatalf("%d messages counted a crash: the batch waited for its lease", crashed)
89		}
90	}
91	
92	func waitStatus(t *testing.T, d *testdb.DB, id string, within time.Duration) string {
93		t.Helper()
94		var st string
95		for deadline := time.Now().Add(within); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
96			_ = d.Admin.QueryRow(context.Background(), `SELECT status FROM campaigns WHERE id = $1`, id).Scan(&st)
97			if st == "completed" || st == "completed_with_failures" {
98				break
99			}
100		}
101		return st
102	}
103	
```

### Araç çağrısı: Grep

```
{
 "pattern": "synctest",
 "path": "~/Desktop/case_study_claude/backend/internal/llm/watchdog_test.go",
 "output_mode": "count"
}
```

#### Araç sonucu

```
backend/internal/llm/watchdog_test.go:9

Found 9 total occurrences across 1 file.
```

### Araç çağrısı: Grep

```
{
 "pattern": "\\.(only|skip|todo)\\(|setTimeout\\(|vi\\.mock\\(",
 "path": "~/Desktop/case_study_claude/web",
 "output_mode": "content",
 "-n": true,
 "glob": "*.{spec,e2e}.ts"
}
```

#### Araç sonucu

```
No matches found
```

### Araç çağrısı: Grep

```
{
 "pattern": "^func Test",
 "path": "~/Desktop/case_study_claude/backend/internal/api/schedule_test.go",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
91:func TestScheduleAnApprovedCampaign(t *testing.T) {
123:func TestScheduleRefusesThePastAndTheFarFuture(t *testing.T) {
140:func TestAScheduledCampaignCannotBeEdited(t *testing.T) {
174:func TestTheAudienceIsDecidedWhenTheSendStarts(t *testing.T) {
211:func TestAPlanThatPassedStartsLateAndSaysSo(t *testing.T) {
233:func TestAScheduledCampaignStartsOnce(t *testing.T) {
271:func TestCancelAndStartAtTheSameMomentHaveOneWinner(t *testing.T) {
310:func TestAPlanWithNobodyLeftDoesNotStart(t *testing.T) {
338:func TestAFailedPlanDoesNotFollowTheCampaign(t *testing.T) {
373:func TestAStaleCancelDoesNotCancelANewerPlan(t *testing.T) {
398:func TestNoPlanWhileGenerating(t *testing.T) {
411:func TestABrokenPlanDoesNotStopTheOthers(t *testing.T) {
439:func TestScheduleReplaysTheSameRequest(t *testing.T) {
462:func TestFailingPlansDoNotStarveTheOthers(t *testing.T) {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/schedule_test.go",
 "offset": 1,
 "limit": 520
}
```

#### Araç sonucu

```
1	package api_test
2	
3	import (
4		"context"
5		"fmt"
6		"strings"
7		"sync"
8		"testing"
9		"time"
10	
11		"scc/internal/campaign"
12		"scc/internal/testdb"
13	)
14	
15	// Scheduled send (D28): an approved campaign can be planned for a later
16	// moment instead of being sent at once, and cancelled until that moment.
17	
18	func (s server) schedule(id, ifMatch string, at time.Time) response {
19		s.t.Helper()
20		return s.do("POST", "/api/campaigns/"+id+"/schedule", fmt.Sprintf(`{"send_at":%q}`, at.Format(time.RFC3339)), map[string]string{"If-Match": ifMatch})
21	}
22	
23	// unschedule cancels the plan the person saw: its send_at goes along.
24	func (s server) unschedule(id, ifMatch string, seen time.Time) response {
25		s.t.Helper()
26		return s.do("DELETE", "/api/campaigns/"+id+"/schedule", fmt.Sprintf(`{"send_at":%q}`, seen.Format(time.RFC3339)), map[string]string{"If-Match": ifMatch})
27	}
28	
29	// plannedAt is the send_at of the campaign's plan as the server keeps it.
30	func plannedAt(t *testing.T, d *testdb.DB, id string) time.Time {
31		t.Helper()
32		var at time.Time
33		if err := d.Admin.QueryRow(context.Background(), `SELECT send_at FROM campaigns WHERE id = $1`, id).Scan(&at); err != nil {
34			t.Fatal(err)
35		}
36		return at
37	}
38	
39	// approved gives a new campaign the sample audience, a content and the
40	// approval: version 3, status approved.
41	func (s server) approved() string {
42		s.t.Helper()
43		id := s.ready(sampleBrief, readySMS)
44		if r := s.approve(id, `"3"`, `{}`); r.status != 200 {
45			s.t.Fatalf("approve: %d %s", r.status, r.raw)
46		}
47		return id
48	}
49	
50	// dbNow is the database clock (clock.app_now), the clock the plan is on.
51	func dbNow(t *testing.T, d *testdb.DB) time.Time {
52		t.Helper()
53		var now time.Time
54		if err := d.Admin.QueryRow(context.Background(), `SELECT clock.app_now()`).Scan(&now); err != nil {
55			t.Fatal(err)
56		}
57		return now
58	}
59	
60	func startDue(t *testing.T, d *testdb.DB) int {
61		t.Helper()
62		n, err := campaign.StartDue(context.Background(), d.App)
63		if err != nil {
64			t.Fatal(err)
65		}
66		return n
67	}
68	
69	func statusOf(t *testing.T, d *testdb.DB, id string) string {
70		t.Helper()
71		var st string
72		if err := d.Admin.QueryRow(context.Background(), `SELECT status FROM campaigns WHERE id = $1`, id).Scan(&st); err != nil {
73			t.Fatal(err)
74		}
75		return st
76	}
77	
78	// audience is the frozen list of a channel: its people, or nil.
79	func audience(t *testing.T, d *testdb.DB, id, ch string) []int64 {
80		t.Helper()
81		var ids []int64
82		err := d.Admin.QueryRow(context.Background(), `SELECT coalesce((SELECT user_ids FROM send_audiences WHERE campaign_id = $1 AND channel = $2), '{}')`, id, ch).Scan(&ids)
83		if err != nil {
84			t.Fatal(err)
85		}
86		return ids
87	}
88	
89	// D28, R14a: planning keeps the approval, shows the estimated reach of now
90	// and the planned moment; the list shows it too.
91	func TestScheduleAnApprovedCampaign(t *testing.T) {
92		d := testdb.Seeded(t)
93		s := start(t, d)
94		id := s.approved()
95		at := dbNow(t, d).Add(time.Hour).Truncate(time.Second)
96		r := s.schedule(id, `"3"`, at)
97		if r.status != 200 || r.body["status"] != "scheduled" {
98			t.Fatalf("schedule: %d %s", r.status, r.raw)
99		}
100		sc, _ := r.body["schedule"].(map[string]any)
101		if got, _ := time.Parse(time.RFC3339, fmt.Sprint(sc["send_at"])); !got.Equal(at) {
102			t.Fatalf("send_at %v, want %v", sc["send_at"], at)
103		}
104		if est, _ := sc["estimate"].(map[string]any); est["sms"] != float64(192) || est["email"] != float64(215) {
105			t.Fatalf("estimate %v, want sms 192, email 215", sc["estimate"])
106		}
107		if r.body["approval"] == nil {
108			t.Fatal("planning dropped the approval")
109		}
110		l := s.do("GET", "/api/campaigns", "", nil)
111		items, _ := l.body["items"].([]any)
112		first, _ := items[0].(map[string]any)
113		if first["status"] != "scheduled" || first["send_at"] == nil {
114			t.Fatalf("list: %v", first)
115		}
116		if startDue(t, d) != 0 || statusOf(t, d, id) != "scheduled" {
117			t.Fatal("started before its time")
118		}
119	}
120	
121	// D28: a moment in the past (or under a minute away) or more than 30 days
122	// ahead is refused; only an approved campaign can be planned.
123	func TestScheduleRefusesThePastAndTheFarFuture(t *testing.T) {
124		d := testdb.Seeded(t)
125		s := start(t, d)
126		id := s.approved()
127		now := dbNow(t, d)
128		expectCode(t, s.schedule(id, `"3"`, now.Add(-time.Minute)), 422, "SEND_AT_IN_PAST")
129		expectCode(t, s.schedule(id, `"3"`, now.Add(30*time.Second)), 422, "SEND_AT_IN_PAST")
130		expectCode(t, s.schedule(id, `"3"`, now.Add(31*24*time.Hour)), 422, "SEND_AT_TOO_FAR")
131		expectCode(t, s.do("POST", "/api/campaigns/"+id+"/schedule", `{"send_at":"yarın"}`, map[string]string{"If-Match": `"3"`}), 422, "VALIDATION_FAILED")
132		draft := s.ready(sampleBrief, readySMS)
133		expectCode(t, s.schedule(draft, `"3"`, now.Add(time.Hour)), 409, "INVALID_TRANSITION")
134		expectCode(t, s.schedule(id, `"2"`, now.Add(time.Hour)), 409, "VERSION_CONFLICT")
135	}
136	
137	// D28, D13: a planned campaign is not edited or sent at once; the plan is
138	// cancelled first. Cancelling returns it to approved, and then an edit drops
139	// the approval as before.
140	func TestAScheduledCampaignCannotBeEdited(t *testing.T) {
141		d := testdb.Seeded(t)
142		s := start(t, d)
143		id := s.approved()
144		if r := s.schedule(id, `"3"`, dbNow(t, d).Add(time.Hour)); r.status != 200 {
145			t.Fatalf("schedule: %d %s", r.status, r.raw)
146		}
147		expectCode(t, s.do("PATCH", "/api/campaigns/"+id, `{"brief":"Başka bir brief yazıldı, yeterince uzun."}`, map[string]string{"If-Match": `"3"`}), 409, "CAMPAIGN_SCHEDULED")
148		expectCode(t, s.do("PUT", "/api/campaigns/"+id+"/content", `{"sms_text":"x {{first_name}}","email_subject":"a","email_body":"b"}`, map[string]string{"If-Match": `"3"`}), 409, "CAMPAIGN_SCHEDULED")
149		expectCode(t, s.send(id, `"3"`), 409, "CAMPAIGN_SCHEDULED")
150		// Every other change too (review #7): the audience, its generation,
151		// the content generation and the approval.
152		expectCode(t, s.do("PUT", "/api/campaigns/"+id+"/segment", `{"conditions":[{"field":"city","op":"in","values":["ankara"]}],"unmapped":[],"channel_hint":"none"}`, map[string]string{"If-Match": `"3"`}), 409, "CAMPAIGN_SCHEDULED")
153		expectCode(t, s.do("POST", "/api/campaigns/"+id+"/segment", `{}`, map[string]string{"If-Match": `"3"`}), 409, "CAMPAIGN_SCHEDULED")
154		expectCode(t, s.do("POST", "/api/campaigns/"+id+"/content", `{}`, map[string]string{"If-Match": `"3"`}), 409, "CAMPAIGN_SCHEDULED")
155		expectCode(t, s.approve(id, `"3"`, `{}`), 409, "CAMPAIGN_SCHEDULED")
156		// A new moment needs the plan cancelled first; the state wins over a
157		// moment in the past (review #11).
158		expectCode(t, s.schedule(id, `"3"`, dbNow(t, d).Add(2*time.Hour)), 409, "CAMPAIGN_SCHEDULED")
159		expectCode(t, s.schedule(id, `"3"`, dbNow(t, d).Add(-time.Hour)), 409, "CAMPAIGN_SCHEDULED")
160	
161		r := s.unschedule(id, `"3"`, plannedAt(t, d, id))
162		if r.status != 200 || r.body["status"] != "approved" || r.body["schedule"] != nil {
163			t.Fatalf("cancel: %d %s", r.status, r.raw)
164		}
165		expectCode(t, s.unschedule(id, `"3"`, time.Now()), 409, "INVALID_TRANSITION")
166		if p := s.do("PATCH", "/api/campaigns/"+id, `{"brief":"Başka bir brief yazıldı, yeterince uzun."}`, map[string]string{"If-Match": `"3"`}); p.status != 200 || p.body["status"] != "draft" {
167			t.Fatalf("edit after cancel: %d %s", p.status, p.raw)
168		}
169	}
170	
171	// D28, Y5, R6c: the audience is decided when the send starts, not when it
172	// was planned: someone who bought in between ("son 30 günde satın alma
173	// yok") gets no reminder.
174	func TestTheAudienceIsDecidedWhenTheSendStarts(t *testing.T) {
175		d := testdb.Seeded(t)
176		s := start(t, d)
177		// Who the sample audience holds now: a campaign sent at once.
178		now := s.approved()
179		if r := s.send(now, `"3"`); r.status != 202 {
180			t.Fatalf("send: %d %s", r.status, r.raw)
181		}
182		before := audience(t, d, now, "sms")
183		buyer := before[0]
184	
185		id := s.approved()
186		if r := s.schedule(id, `"3"`, dbNow(t, d).Add(time.Hour)); r.status != 200 {
187			t.Fatalf("schedule: %d %s", r.status, r.raw)
188		}
189		if _, err := d.Admin.Exec(context.Background(),
190			`INSERT INTO user_events (id, user_id, type, occurred_at) SELECT max(id) + 1, $1, 'purchase', clock.app_now() + interval '10 minutes' FROM user_events`, buyer); err != nil {
191			t.Fatal(err)
192		}
193		d.Advance(t, time.Hour+time.Minute)
194		if n := startDue(t, d); n != 1 {
195			t.Fatalf("started %d, want 1", n)
196		}
197		after := audience(t, d, id, "sms")
198		if len(after) != len(before)-1 {
199			t.Fatalf("frozen SMS audience %d, want %d (one bought in between)", len(after), len(before)-1)
200		}
201		for _, u := range after {
202			if u == buyer {
203				t.Fatal("the buyer is in the audience")
204			}
205		}
206	}
207	
208	// D28, D9: the plan is in the database. A moment that passed while nothing
209	// ran is started when the worker is back, and the delay is visible:
210	// send_started_at against send_at.
211	func TestAPlanThatPassedStartsLateAndSaysSo(t *testing.T) {
212		d := testdb.Seeded(t)
213		s := start(t, d)
214		id := s.approved()
215		at := dbNow(t, d).Add(2 * time.Minute)
216		if r := s.schedule(id, `"3"`, at); r.status != 200 {
217			t.Fatalf("schedule: %d %s", r.status, r.raw)
218		}
219		d.Advance(t, 40*time.Minute) // nothing ran meanwhile
220		if n := startDue(t, d); n != 1 {
221			t.Fatalf("started %d, want 1", n)
222		}
223		g := s.do("GET", "/api/campaigns/"+id, "", nil)
224		started, _ := time.Parse(time.RFC3339Nano, fmt.Sprint(g.body["send_started_at"]))
225		sc, _ := g.body["schedule"].(map[string]any)
226		planned, _ := time.Parse(time.RFC3339Nano, fmt.Sprint(sc["send_at"]))
227		if g.body["status"] != "sending" || started.Sub(planned) < 35*time.Minute {
228			t.Fatalf("status %v, planned %v, started %v", g.body["status"], planned, started)
229		}
230	}
231	
232	// D28, R15b, Y10: with several workers the plan starts once.
233	func TestAScheduledCampaignStartsOnce(t *testing.T) {
234		d := testdb.Seeded(t)
235		s := start(t, d)
236		id := s.approved()
237		if r := s.schedule(id, `"3"`, dbNow(t, d).Add(2*time.Minute)); r.status != 200 {
238			t.Fatalf("schedule: %d %s", r.status, r.raw)
239		}
240		d.Advance(t, 3*time.Minute)
241		var (
242			wg      sync.WaitGroup
243			mu      sync.Mutex
244			started int
245		)
246		for range 8 {
247			wg.Add(1)
248			go func() {
249				defer wg.Done()
250				n, err := campaign.StartDue(context.Background(), d.App)
251				if err != nil {
252					t.Error(err)
253				}
254				mu.Lock()
255				started += n
256				mu.Unlock()
257			}()
258		}
259		wg.Wait()
260		var lists int
261		if err := d.Admin.QueryRow(context.Background(), `SELECT count(*) FROM send_audiences WHERE campaign_id = $1`, id).Scan(&lists); err != nil {
262			t.Fatal(err)
263		}
264		if started != 1 || lists != 2 || statusOf(t, d, id) != "sending" {
265			t.Fatalf("started %d times, %d frozen lists, status %s", started, lists, statusOf(t, d, id))
266		}
267	}
268	
269	// D28, D8: a cancel and the start at the same moment: exactly one of them
270	// happens, never both, never neither.
271	func TestCancelAndStartAtTheSameMomentHaveOneWinner(t *testing.T) {
272		d := testdb.Seeded(t)
273		s := start(t, d)
274		for i := range 6 {
275			id := s.approved()
276			if r := s.schedule(id, `"3"`, dbNow(t, d).Add(2*time.Minute)); r.status != 200 {
277				t.Fatalf("schedule: %d %s", r.status, r.raw)
278			}
279			d.Advance(t, 3*time.Minute)
280			var (
281				wg      sync.WaitGroup
282				cancel  response
283				started int
284			)
285			wg.Add(2)
286			seen := plannedAt(t, d, id)
287			go func() { defer wg.Done(); cancel = s.unschedule(id, `"3"`, seen) }()
288			go func() {
289				defer wg.Done()
290				n, err := campaign.StartDue(context.Background(), d.App)
291				if err != nil {
292					t.Error(err)
293				}
294				started = n
295			}()
296			wg.Wait()
297			st := statusOf(t, d, id)
298			lists := len(audience(t, d, id, "sms")) > 0
299			switch {
300			case cancel.status == 200 && started == 0 && st == "approved" && !lists:
301			case cancel.status == 409 && cancel.code() == "INVALID_TRANSITION" && started == 1 && st == "sending" && lists:
302			default:
303				t.Fatalf("round %d: cancel %d %s, started %d, status %s, frozen %v", i, cancel.status, cancel.code(), started, st, lists)
304			}
305		}
306	}
307	
308	// D28, R4e: when nobody can be reached any more at the planned moment the
309	// send does not start; the campaign returns to approved and says why.
310	func TestAPlanWithNobodyLeftDoesNotStart(t *testing.T) {
311		d := testdb.Seeded(t)
312		s := start(t, d)
313		id := s.approved()
314		if r := s.schedule(id, `"3"`, dbNow(t, d).Add(2*time.Minute)); r.status != 200 {
315			t.Fatalf("schedule: %d %s", r.status, r.raw)
316		}
317		revokeAll(t, d)
318		d.Advance(t, 3*time.Minute)
319		if n := startDue(t, d); n != 0 {
320			t.Fatalf("started %d, want 0", n)
321		}
322		g := s.do("GET", "/api/campaigns/"+id, "", nil)
323		sc, _ := g.body["schedule"].(map[string]any)
324		if g.body["status"] != "approved" || sc["failure"] != "audience_empty" {
325			t.Fatalf("status %v, schedule %v", g.body["status"], sc)
326		}
327		if startDue(t, d) != 0 {
328			t.Fatal("tried again")
329		}
330		// Nothing was frozen (review #13).
331		if len(audience(t, d, id, "sms")) != 0 || len(audience(t, d, id, "email")) != 0 {
332			t.Fatal("a plan that did not start left a frozen audience")
333		}
334	}
335	
336	// D28, review #1: a plan that did not start leaves no trace on a later send
337	// at once or an edit: no false delay on the dashboard, no old failure note.
338	func TestAFailedPlanDoesNotFollowTheCampaign(t *testing.T) {
339		d := testdb.Seeded(t)
340		s := start(t, d)
341		id := s.approved()
342		if r := s.schedule(id, `"3"`, dbNow(t, d).Add(2*time.Minute)); r.status != 200 {
343			t.Fatalf("schedule: %d %s", r.status, r.raw)
344		}
345		revokeAll(t, d)
346		d.Advance(t, 3*time.Minute)
347		startDue(t, d)
348		if _, err := d.Admin.Exec(context.Background(), `UPDATE users SET sms_consent = true WHERE city_code = 'istanbul'`); err != nil {
349			t.Fatal(err)
350		}
351		r := s.send(id, `"3"`)
352		if r.status != 202 {
353			t.Fatalf("send: %d %s", r.status, r.raw)
354		}
355		if g := s.do("GET", "/api/campaigns/"+id, "", nil); g.body["schedule"] != nil {
356			t.Fatalf("a send at once still carries the old plan: %v", g.body["schedule"])
357		}
358	
359		other := s.approved()
360		if r := s.schedule(other, `"3"`, dbNow(t, d).Add(time.Hour)); r.status != 200 {
361			t.Fatalf("schedule: %d %s", r.status, r.raw)
362		}
363		if r := s.unschedule(other, `"3"`, plannedAt(t, d, other)); r.status != 200 {
364			t.Fatalf("cancel: %d %s", r.status, r.raw)
365		}
366		if p := s.do("PATCH", "/api/campaigns/"+other, `{"brief":"Başka bir brief yazıldı, yeterince uzun."}`, map[string]string{"If-Match": `"3"`}); p.status != 200 || p.body["schedule"] != nil {
367			t.Fatalf("edit: %d %s", p.status, p.raw)
368		}
369	}
370	
371	// D28, D13, review #2: a cancel from a stale tab does not cancel a plan made
372	// since in another tab: the cancel names the plan it saw.
373	func TestAStaleCancelDoesNotCancelANewerPlan(t *testing.T) {
374		d := testdb.Seeded(t)
375		s := start(t, d)
376		id := s.approved()
377		if r := s.schedule(id, `"3"`, dbNow(t, d).Add(time.Hour)); r.status != 200 {
378			t.Fatalf("schedule: %d %s", r.status, r.raw)
379		}
380		seenByA := plannedAt(t, d, id)
381		// Tab B moves the plan to later.
382		if r := s.unschedule(id, `"3"`, seenByA); r.status != 200 {
383			t.Fatalf("cancel B: %d %s", r.status, r.raw)
384		}
385		later := dbNow(t, d).Add(5 * time.Hour).Truncate(time.Second)
386		if r := s.schedule(id, `"3"`, later); r.status != 200 {
387			t.Fatalf("schedule B: %d %s", r.status, r.raw)
388		}
389		// Tab A cancels the plan it saw.
390		expectCode(t, s.unschedule(id, `"3"`, seenByA), 409, "VERSION_CONFLICT")
391		if st := statusOf(t, d, id); st != "scheduled" || !plannedAt(t, d, id).Equal(later) {
392			t.Fatalf("status %s, send_at %v; B's plan is gone", st, plannedAt(t, d, id))
393		}
394	}
395	
396	// D28, R33d, review #4: a plan is not made while a generation holds the
397	// campaign: its result would be refused afterwards.
398	func TestNoPlanWhileGenerating(t *testing.T) {
399		d := testdb.Seeded(t)
400		s := start(t, d)
401		id := s.approved()
402		if _, err := d.Admin.Exec(context.Background(),
403			`UPDATE campaigns SET gen_lease_token = gen_random_uuid(), gen_lease_until = clock.app_now() + interval '1 minute' WHERE id = $1`, id); err != nil {
404			t.Fatal(err)
405		}
406		expectCode(t, s.schedule(id, `"3"`, dbNow(t, d).Add(time.Hour)), 409, "GENERATION_IN_PROGRESS")
407	}
408	
409	// D28, review #5: a plan that fails to start does not hold back the plans
410	// after it; its error names the campaign.
411	func TestABrokenPlanDoesNotStopTheOthers(t *testing.T) {
412		d := testdb.Seeded(t)
413		s := start(t, d)
414		broken, fine := s.approved(), s.approved()
415		if r := s.schedule(broken, `"3"`, dbNow(t, d).Add(2*time.Minute)); r.status != 200 {
416			t.Fatalf("schedule: %d %s", r.status, r.raw)
417		}
418		if r := s.schedule(fine, `"3"`, dbNow(t, d).Add(3*time.Minute)); r.status != 200 {
419			t.Fatalf("schedule: %d %s", r.status, r.raw)
420		}
421		// The broken plan cannot freeze its audience: a frozen list is already
422		// there (a state no path makes; it stands for any error of one plan).
423		if _, err := d.Admin.Exec(context.Background(),
424			`INSERT INTO send_audiences (campaign_id, channel, user_ids, addresses) VALUES ($1, 'sms', '{}', '{}')`, broken); err != nil {
425			t.Fatal(err)
426		}
427		d.Advance(t, 4*time.Minute)
428		n, err := campaign.StartDue(context.Background(), d.App)
429		if n != 1 || statusOf(t, d, fine) != "sending" {
430			t.Fatalf("started %d, the fine plan is %s", n, statusOf(t, d, fine))
431		}
432		if err == nil || !strings.Contains(err.Error(), broken) {
433			t.Fatalf("error %v does not name the broken campaign", err)
434		}
435	}
436	
437	// D13, R33a: planning is idempotent like approval: the same key and body
438	// get the same answer, the same key with another body is refused.
439	func TestScheduleReplaysTheSameRequest(t *testing.T) {
440		d := testdb.Seeded(t)
441		s := start(t, d)
442		id := s.approved()
443		at := dbNow(t, d).Add(time.Hour).Format(time.RFC3339)
444		h := map[string]string{"If-Match": `"3"`, "Idempotency-Key": newKey()}
445		first := s.do("POST", "/api/campaigns/"+id+"/schedule", `{"send_at":"`+at+`"}`, h)
446		again := s.do("POST", "/api/campaigns/"+id+"/schedule", `{"send_at":"`+at+`"}`, h)
447		if first.status != 200 || again.status != 200 || first.raw != again.raw {
448			t.Fatalf("first %d, again %d", first.status, again.status)
449		}
450		// Audit, group 3: the repeat says it is one, so a client that lost the
451		// first answer reads the campaign as it is now instead of the stored
452		// detail (the plan may have started or been cancelled since).
453		if first.header.Get("Idempotent-Replayed") != "" || again.header.Get("Idempotent-Replayed") != "true" {
454			t.Fatalf("replay header: first %q, again %q", first.header.Get("Idempotent-Replayed"), again.header.Get("Idempotent-Replayed"))
455		}
456		expectCode(t, s.do("POST", "/api/campaigns/"+id+"/schedule", `{"send_at":"`+dbNow(t, d).Add(2*time.Hour).Format(time.RFC3339)+`"}`, h), 422, "IDEMPOTENCY_KEY_REUSED")
457	}
458	
459	// Audit, group 1: plans that keep failing do not hold back the ones behind
460	// them, even more than one batch of them: a failing plan waits before it
461	// is tried again (campaign.Backoff), and the others get their turn.
462	func TestFailingPlansDoNotStarveTheOthers(t *testing.T) {
463		d := testdb.Seeded(t)
464		s := start(t, d)
465		ctx := context.Background()
466		at := dbNow(t, d).Add(2 * time.Minute)
467		for range 21 {
468			id := s.approved()
469			if r := s.schedule(id, `"3"`, at); r.status != 200 {
470				t.Fatalf("schedule: %d %s", r.status, r.raw)
471			}
472			if _, err := d.Admin.Exec(ctx, `INSERT INTO send_audiences (campaign_id, channel, user_ids, addresses) VALUES ($1, 'sms', '{}', '{}')`, id); err != nil {
473				t.Fatal(err)
474			}
475		}
476		fine := s.approved()
477		if r := s.schedule(fine, `"3"`, at.Add(time.Minute)); r.status != 200 {
478			t.Fatalf("schedule: %d %s", r.status, r.raw)
479		}
480		d.Advance(t, 5*time.Minute)
481		b := campaign.NewBackoff()
482		for range 3 {
483			_, _ = campaign.StartDueWith(ctx, d.App, b)
484		}
485		if st := statusOf(t, d, fine); st != "sending" {
486			t.Fatalf("the plan behind the failing ones is %s", st)
487		}
488	}
489	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/migrations/00010_ab_test.sql"
}
```

#### Araç sonucu

```
1	-- +goose Up
2	-- D30, R53: an A/B test writes a second text set per language; the
3	-- expansion splits each language's recipients in two by a hash of the
4	-- campaign and the person (messages.variant: tr_b, en_b).
5	
6	ALTER TABLE campaigns ADD COLUMN ab_test boolean NOT NULL DEFAULT false;
7	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/migrations/00009_content_languages.sql"
}
```

#### Araç sonucu

```
1	-- +goose Up
2	-- D30, R54: content per user language. A campaign names the languages it
3	-- writes for (Turkish always); a content version holds, beside its own
4	-- Turkish texts, the other text sets; a message records the set it got.
5	
6	ALTER TABLE campaigns ADD COLUMN content_languages text[] NOT NULL DEFAULT '{tr}'
7	    CONSTRAINT campaigns_content_languages_check
8	    CHECK (content_languages IN ('{tr}'::text[], '{tr,en}'::text[]));
9	
10	ALTER TABLE content_versions ADD COLUMN variants jsonb NOT NULL DEFAULT '{}'
11	    CONSTRAINT content_versions_variants_check
12	    CHECK (jsonb_typeof(variants) = 'object' AND variants - 'tr_b' - 'en' - 'en_b' = '{}'::jsonb
13	        -- every set has its three texts
14	        AND (NOT variants ? 'tr_b' OR (variants -> 'tr_b') ?& ARRAY['sms_text', 'email_subject', 'email_body']) AND (NOT variants ? 'en' OR (variants -> 'en') ?& ARRAY['sms_text', 'email_subject', 'email_body']) AND (NOT variants ? 'en_b' OR (variants -> 'en_b') ?& ARRAY['sms_text', 'email_subject', 'email_body']));
15	
16	ALTER TABLE messages ADD COLUMN variant text NOT NULL DEFAULT 'tr'
17	    CONSTRAINT messages_variant_check
18	    CHECK (variant IN ('tr', 'tr_b', 'en', 'en_b'));
19	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/service.go",
 "offset": 100,
 "limit": 170
}
```

#### Araç sonucu

```
100		if err != nil {
101			return Detail{}, err
102		}
103		c, err := insert(ctx, tx, ids.New(), brief, channels, cta, languages, in.ABTest)
104		if err != nil {
105			return Detail{}, err
106		}
107		return Detail{Campaign: c}, nil
108	}
109	
110	// Get returns the campaign detail.
111	func (s *Service) Get(ctx context.Context, id string) (Detail, error) {
112		if !ids.Valid(id) {
113			return Detail{}, notFound()
114		}
115		return s.detail(ctx, s.db, id)
116	}
117	
118	func (s *Service) detail(ctx context.Context, q Query, id string) (Detail, error) {
119		c, err := get(ctx, q, id)
120		if err != nil {
121			return Detail{}, err
122		}
123		d := Detail{Campaign: c}
124		d.Generation.InProgress = c.GenInProgress
125		var env content.Env
126		if c.SegmentVersionID != nil {
127			v, err := getSegmentVersion(ctx, q, *c.SegmentVersionID)
128			if err != nil {
129				return Detail{}, err
130			}
131			d.Segment = &v
132			if env, err = s.contentEnv(ctx, q, v.Rule); err != nil {
133				return Detail{}, err
134			}
135			d.ContentEnv = newContentEnv(env)
136		}
137		if c.ContentVersionID != nil {
138			cv, err := getContentVersion(ctx, q, *c.ContentVersionID)
139			if err != nil {
140				return Detail{}, err
141			}
142			// Warnings follow the current brief and link (R12, R13g), for every
143			// set the campaign writes for (D30).
144			used, _ := usedSet(c, &cv)
145			cv.Warnings = content.WarningsSet(c.Brief, c.CTAURL, c.Channels, used)
146			cv.Lengths.SMS, cv.Lengths.Subject, cv.Lengths.Body = content.Lengths(cv.Content, env)
147			for k, t := range cv.Variants {
148				e := env
149				e.Lang = content.LangOf(k)
150				var l ContentLengths
151				l.SMS, l.Subject, l.Body = content.Lengths(t, e)
152				if cv.VariantLengths == nil {
153					cv.VariantLengths = map[string]ContentLengths{}
154				}
155				cv.VariantLengths[k] = l
156			}
157			d.Content = &cv
158		}
159		if c.Status == Draft {
160			r, err := s.readiness(ctx, q, c, d.Segment, d.Content, env)
161			if err != nil {
162				return Detail{}, err
163			}
164			d.Readiness = r
165		}
166		if c.ApprovedAt != nil {
167			d.Approval = &Approval{
168				ApprovedAt: *c.ApprovedAt, Channels: c.ApprovedChannels, Note: c.ApprovalNote,
169				AcceptedWarnings: c.AcceptedWarnings,
170			}
171			if c.ApprovedBy != nil {
172				d.Approval.ApprovedBy = *c.ApprovedBy
173			}
174			if c.ApprovedFooter != nil {
175				d.Approval.SMSFooter = *c.ApprovedFooter
176			}
177		}
178		return d, nil
179	}
180	
181	// PatchInput is the body of PATCH /api/campaigns/{id}; absent fields keep
182	// their value, an empty cta_url clears it.
183	type PatchInput struct {
184		Brief            *string   `json:"brief"`
185		Channels         *[]string `json:"channels"`
186		CTAURL           *string   `json:"cta_url"`
187		ContentLanguages *[]string `json:"content_languages"`
188		ABTest           *bool     `json:"ab_test"`
189	}
190	
191	// Patch edits brief, channel set or CTA link at the version the client saw.
192	func (s *Service) Patch(ctx context.Context, id string, version int, in PatchInput) (Detail, error) {
193		if !ids.Valid(id) {
194			return Detail{}, notFound()
195		}
196		var changes []assign
197		if in.Brief != nil {
198			brief, err := checkBrief(*in.Brief)
199			if err != nil {
200				return Detail{}, err
201			}
202			changes = append(changes, setBrief(brief))
203		}
204		if in.Channels != nil {
205			channels, err := checkChannels(*in.Channels)
206			if err != nil {
207				return Detail{}, err
208			}
209			changes = append(changes, setChannels(channels))
210		}
211		if in.ContentLanguages != nil {
212			languages, err := checkLanguages(*in.ContentLanguages)
213			if err != nil {
214				return Detail{}, err
215			}
216			changes = append(changes, setLanguages(languages))
217		}
218		if in.ABTest != nil {
219			changes = append(changes, setABTest(*in.ABTest))
220		}
221		if in.CTAURL != nil {
222			cta, err := checkCTA(in.CTAURL)
223			if err != nil {
224				return Detail{}, err
225			}
226			changes = append(changes, setCTAURL(cta))
227		}
228		if len(changes) == 0 {
229			return Detail{}, apperr.New(apperr.ValidationFailed, "nothing to change")
230		}
231		var d Detail
232		err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
233			if _, err := edit(ctx, tx, id, version, changes); err != nil {
234				return err
235			}
236			var err error
237			d, err = s.detail(ctx, tx, id)
238			return err
239		})
240		return d, err
241	}
242	
243	// PutSegment stores a rule written or corrected by a person (R5c, Y7). It
244	// goes through the same validator as LLM output; the result is a new,
245	// immutable version with fresh counts.
246	func (s *Service) PutSegment(ctx context.Context, id string, version int, body []byte) (Detail, error) {
247		if !ids.Valid(id) {
248			return Detail{}, notFound()
249		}
250		doc, err := segmentDocument(body)
251		if err != nil {
252			return Detail{}, err
253		}
254		v, err := s.catalog.Validator(ctx)
255		if err != nil {
256			return Detail{}, err
257		}
258		rule, issues := v.Parse(doc)
259		if len(issues) > 0 {
260			return Detail{}, apperr.New(apperr.SegmentInvalid, "the segment rule is invalid").WithFields(Fields(issues))
261		}
262		var d Detail
263		err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
264			sv := SegmentVersion{ID: ids.New(), Source: "human", Rule: rule}
265			if _, err := edit(ctx, tx, id, version, []assign{setSegmentVersion(sv.ID)}); err != nil {
266				return err
267			}
268			counts, err := segment.Count(ctx, tx, rule)
269			if err != nil {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/segment/compile.go"
}
```

#### Araç sonucu

```
1	package segment
2	
3	import (
4		"slices"
5		"strconv"
6		"strings"
7		"time"
8	)
9	
10	// Builder collects bound parameters. SQL text only ever contains constant
11	// fragments from this file and "$n" placeholders; no value from the LLM or a
12	// person is written into SQL (D5, R3b, R36c).
13	type Builder struct {
14		args []any
15	}
16	
17	// Arg binds v and returns its placeholder.
18	func (b *Builder) Arg(v any) string {
19		b.args = append(b.args, v)
20		return "$" + strconv.Itoa(len(b.args))
21	}
22	
23	// Args returns the bound parameters in placeholder order.
24	func (b *Builder) Args() []any { return b.args }
25	
26	// Where returns the SQL condition over the users table aliased u that
27	// selects the audience of r at asOf. asOf is a parameter, so tests can pin the
28	// time; callers pass clock.app_now() (D9). Counting and enqueueing call this
29	// same function, so the number shown is the number sent (R4c).
30	func Where(b *Builder, r Rule, asOf time.Time) string {
31		// asOf is bound once, on first use: an unused parameter has no type
32		// Postgres could infer.
33		at := ""
34		clock := func() string {
35			if at == "" {
36				at = b.Arg(asOf) + "::timestamptz"
37			}
38			return at
39		}
40		parts := make([]string, 0, len(r.Conditions))
41		for _, c := range r.Conditions {
42			parts = append(parts, "("+fragment(b, c, clock)+")")
43		}
44		return strings.Join(parts, " AND ")
45	}
46	
47	// fragment is the registry's SQL for one condition. Field and operator names
48	// were validated against the registry; only their constant fragments appear.
49	//
50	// A stored rule is trusted to have been validated, but the registry can
51	// change after it was stored (a field renamed or removed) and a row can be
52	// edited by hand: a condition that does not fit is FALSE, nobody, rather
53	// than a panic in the worker or a wider audience (audit, group 1).
54	func fragment(b *Builder, c Condition, clock func() string) string {
55		f, ok := fieldByName(c.Field)
56		if !ok || !slices.Contains(f.Ops, c.Op) {
57			return "FALSE"
58		}
59		switch f.Name {
60		case "city", "language":
61			if len(c.Values) == 0 {
62				return "FALSE"
63			}
64		default:
65			if c.Value == nil || c.WindowDays == nil {
66				return "FALSE"
67			}
68		}
69		switch f.Name {
70		case "city":
71			codes := b.Arg(c.Values) + "::text[]"
72			if c.Op == OpNotIn {
73				return "u.city_code IS NOT NULL AND NOT (u.city_code = ANY(" + codes + "))"
74			}
75			return "u.city_code = ANY(" + codes + ")"
76		case "language":
77			return "u.language = ANY(" + b.Arg(c.Values) + "::text[])"
78		}
79	
80		// Count fields: events of the registry's type within the last
81		// window_days × 24 hours (Y23), counted per user.
82		at := clock()
83		events := "FROM user_events e WHERE e.user_id = u.id AND e.type = " + b.Arg(f.EventType) +
84			" AND e.occurred_at >= " + at + " - make_interval(hours => " + b.Arg(*c.WindowDays*24) + "::int)"
85		n := *c.Value
86		switch {
87		case c.Op == OpGTE && n == 1:
88			return "EXISTS (SELECT 1 " + events + ")"
89		case (c.Op == OpEQ || c.Op == OpLTE) && n == 0:
90			return "NOT EXISTS (SELECT 1 " + events + ")"
91		}
92		cmp := ">="
93		switch c.Op {
94		case OpLTE:
95			cmp = "<="
96		case OpEQ:
97			cmp = "="
98		}
99		return "(SELECT count(*) " + events + ") " + cmp + " " + b.Arg(n)
100	}
101	
102	// Channel describes how a channel reaches a user: the consent column and the
103	// normalized address column (whitelisted constants, never input).
104	type Channel struct {
105		Name    string
106		Consent string
107		Address string
108	}
109	
110	// Channels in canonical order.
111	var Channels = []Channel{
112		{Name: "sms", Consent: "u.sms_consent", Address: "u.phone_e164"},
113		{Name: "email", Consent: "u.email_consent", Address: "u.email_norm"},
114	}
115	
116	// ChannelByName returns the whitelisted channel.
117	func ChannelByName(name string) (Channel, bool) {
118		for _, c := range Channels {
119			if c.Name == name {
120				return c, true
121			}
122		}
123		return Channel{}, false
124	}
125	
126	// Reachable is the per-channel filter every count and the frozen audience of
127	// a send add to Where: consent must be TRUE (NULL means no, R6e) and the normalized
128	// address must exist (R6a). It is not part of the rule, so a rule can never
129	// lift it (R6b, R30c).
130	func (c Channel) Reachable() string {
131		return c.Consent + " IS TRUE AND " + c.Address + " IS NOT NULL"
132	}
133	
```

### Araç çağrısı: Grep

```
{
 "pattern": "Name: *\"language\"|Name: *\"city\"",
 "path": "~/Desktop/case_study_claude/backend/internal/segment/registry.go",
 "output_mode": "content",
 "-n": true,
 "-A": 3
}
```

#### Araç sonucu

```
31:	{Name: "city", Kind: KindSet, Ops: []string{OpIn, OpNotIn}},
32:	{Name: "language", Kind: KindSet, Ops: []string{OpIn}},
33-	{Name: "cart_add_count", Kind: KindCount, Ops: []string{OpGTE, OpLTE, OpEQ}, EventType: "cart_add"},
34-	{Name: "purchase_count", Kind: KindCount, Ops: []string{OpGTE, OpLTE, OpEQ}, EventType: "purchase"},
35-}
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/SendDashboard.vue",
 "limit": 160
}
```

#### Araç sonucu

```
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
32	      // Nothing changes after the end: the stream is closed (audit, group 3).
33	      if (finished.value && !s.stale) stop()
34	    },
35	    (s) => {
36	      state.value = s
37	    },
38	  )
39	})
40	onBeforeUnmount(() => stop())
41	
42	const rows = computed(() => (snap.value ? dashboardRows(snap.value) : []))
43	const fmt = new Intl.NumberFormat('tr-TR')
44	
45	// D29: the requests per second of each channel over the last minute of
46	// snapshots, drawn against the limit. The history lives in the page only;
47	// a reload starts it again.
48	const span = 60
49	const history = ref<Record<ChannelName, number[]>>({ sms: [], email: [] })
50	function remember(s: Snapshot) {
51	  if (s.expanding || s.stale) return
52	  for (const ch of ['sms', 'email'] as const) {
53	    const c = s.channels[ch]
54	    if (!c) continue
55	    history.value[ch] = [...history.value[ch], c.requests_per_s].slice(-span)
56	  }
57	}
58	const chart = { w: 300, h: 72, top: 8 }
59	// The scale always holds the highest value seen: a rate above the limit is
60	// drawn where it is, not clipped to the top (review #14).
61	const scale = computed(() => Math.max(limit.value * 1.15, ...Object.values(history.value).flat().map((v) => v * 1.05), 1))
62	function y(v: number): number {
63	  return chart.h - (Math.min(v, scale.value) / scale.value) * (chart.h - chart.top)
64	}
65	function line(ch: ChannelName): string {
66	  const h = history.value[ch]
67	  if (!h.length) return ''
68	  const step = chart.w / (span - 1)
69	  const x0 = (span - h.length) * step
70	  return 'M' + h.map((v, i) => `${(x0 + i * step).toFixed(1)},${y(v).toFixed(1)}`).join(' L')
71	}
72	function area(ch: ChannelName): string {
73	  const l = line(ch)
74	  if (!l) return ''
75	  const n = history.value[ch].length
76	  const step = chart.w / (span - 1)
77	  return `${l} L${chart.w},${chart.h} L${((span - n) * step).toFixed(1)},${chart.h} Z`
78	}
79	const cards = computed(() =>
80	  (['sms', 'email'] as const).flatMap((ch) => {
81	    const c = snap.value?.channels[ch]
82	    if (!c) return []
83	    const done = c.sent + c.failed + c.skipped
84	    return [{ ch, c, percent: c.total ? Math.floor((done / c.total) * 100) : 0, peak: Math.max(0, ...history.value[ch]) }]
85	  }),
86	)
87	// D30: the counters of each text set, in set order.
88	const variantRows = computed(() => {
89	  const v = snap.value?.variants
90	  if (!v) return []
91	  const keys = ['tr', 'tr_b', 'en', 'en_b'].filter((k) => v[k])
92	  // The share of an arm within its language: A and B of Turkish add up to
93	  // 100, and so do A and B of English (R53).
94	  const langTotal = (k: string) => {
95	    const lang = k.replace(/_b$/, '')
96	    return (v[lang]?.total ?? 0) + (v[`${lang}_b`]?.total ?? 0)
97	  }
98	  return keys.map((k) => {
99	    const c = v[k]!
100	    const t = langTotal(k)
101	    return { key: k, label: setLabel(k, keys), c, share: t ? Math.round((c.total / t) * 100) : 0 }
102	  })
103	})
104	const share = (n: number) => `${snap.value?.totals.total ? (n / snap.value.totals.total) * 100 : 0}%`
105	
106	// D28: a scheduled send shows when it was planned and when it started; a
107	// start later than planned (the system was down) says by how much.
108	const planned = computed(() => {
109	  const plan = store.detail?.schedule
110	  const started = store.detail?.send_started_at
111	  if (!plan || !started) return null
112	  const late = Math.round((new Date(started).getTime() - new Date(plan.send_at).getTime()) / 60_000)
113	  return { at: istanbulClockTime(plan.send_at), started: istanbulClockTime(started), late }
114	})
115	const limit = computed(() => meta.meta?.send_rate_per_second ?? 90)
116	// The server is connected but cannot read the database: the last numbers
117	// stay on screen and are not called live.
118	const connClass = computed(() => (state.value === 'live' && snap.value?.stale ? 'reconnecting' : state.value))
119	const connText = computed(() => {
120	  if (state.value === 'reconnecting') return 'Bağlantı koptu, yeniden bağlanıyor…'
121	  if (state.value === 'connecting') return 'Bağlanıyor…'
122	  return snap.value?.stale ? 'Sayılar şu an güncellenemiyor; son okunan durum gösteriliyor' : 'Canlı'
123	})
124	const finished = computed(() => snap.value?.status === 'completed' || snap.value?.status === 'completed_with_failures')
125	const throttled = computed(() => Object.values(snap.value?.channels ?? {}).reduce((n, c) => n + (c?.throttled ?? 0), 0))
126	const percent = computed(() => Math.floor((snap.value?.progress ?? 0) * 100))
127	
128	function label(name: string): string {
129	  return name === 'total' ? 'Toplam' : (channelLabels[name] ?? name)
130	}
131	
132	// The rates of a moment ago are not shown as the rates of now when the
133	// numbers cannot be updated (audit, group 3).
134	// After the end nothing is sent: the last window's rates are not the rates
135	// of now either (review B #2).
136	function rate(n: number): string {
137	  return snap.value?.stale || finished.value ? '—' : n.toFixed(1)
138	}
139	</script>
140	
141	<template>
142	  <section
143	    class="dash"
144	    data-test="dashboard"
145	  >
146	    <div class="card hero">
147	      <div class="top">
148	        <div>
149	          <div class="eyebrow">
150	            Gönderildi
151	          </div>
152	          <div
153	            class="big num"
154	            data-test="sent-total"
155	          >
156	            {{ fmt.format(snap?.totals.sent ?? 0) }}
157	            <small>/ {{ fmt.format(snap?.totals.total ?? 0) }} mesaj</small>
158	          </div>
159	        </div>
160	        <div v-if="snap && !snap.expanding">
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

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/content.go"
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
256	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/generate.go"
}
```

#### Araç sonucu

```
1	package campaign
2	
3	import (
4		"bytes"
5		"context"
6		"encoding/json"
7		"errors"
8		"time"
9	
10		"github.com/jackc/pgx/v5"
11	
12		"scc/internal/apperr"
13		"scc/internal/ids"
14		"scc/internal/jsonx"
15		"scc/internal/llm"
16		"scc/internal/metrics"
17		"scc/internal/segment"
18	)
19	
20	// cleanupTimeout bounds the work done after the client may have left.
21	const cleanupTimeout = 5 * time.Second
22	
23	// LeaseDuration is the generation lease in seconds (R33d). It outlasts a
24	// whole LLM step (llm.DefaultStepTimeout), so a running step never loses its
25	// lease; a crashed api frees the campaign when it expires.
26	const LeaseDuration = 120
27	
28	// LLMInfo describes how an LLM-made version was produced.
29	type LLMInfo struct {
30		Attempts     int    `json:"attempts"`
31		Provider     string `json:"provider"`
32		Model        string `json:"model"`
33		ServedModel  string `json:"served_model"`
34		FallbackUsed bool   `json:"fallback_used"`
35	}
36	
37	// GenerateSegment asks the LLM for the audience rule of the campaign's brief
38	// (R2) at the version the client saw:
39	//  1. take the generation lease with one conditional UPDATE (version, status
40	//     and a free lease); a stale version never reaches the LLM;
41	//  2. run the step with no transaction open; every call is recorded;
42	//  3. store a valid rule with a CAS on the version and the lease token; an
43	//     edit made meanwhile wins and the result is discarded (D13).
44	//
45	// A failure or an uninterpretable brief releases the lease and changes
46	// nothing else.
47	func (s *Service) GenerateSegment(ctx context.Context, id string, version int) (Detail, error) {
48		if !ids.Valid(id) {
49			return Detail{}, notFound()
50		}
51		if s.runner == nil {
52			return Detail{}, apperr.New(apperr.LLMUnavailable, "no LLM is configured")
53		}
54		v, err := s.catalog.Validator(ctx)
55		if err != nil {
56			return Detail{}, err
57		}
58		token := ids.New()
59		l, err := acquireLease(ctx, s.db, id, version, token)
60		if err != nil {
61			return Detail{}, err
62		}
63		brief := l.brief
64		// The lease is released whatever happens to the request (the client may
65		// be gone), within a bound; the CAS below releases it in the same
66		// statement on success.
67		release := func() { s.release(ctx, id, token) }
68	
69		res, err := s.runner.Run(ctx, SegmentStep(v, brief), s.recorder(id))
70		if err != nil {
71			release()
72			return Detail{}, s.ran("segment", llmError(err))
73		}
74		rule, _ := res.Value.(segment.Rule)
75		if res.Final {
76			release()
77			return Detail{}, s.ran("segment", apperr.New(apperr.SegmentUninterpretable, "the brief could not be turned into an audience rule").
78				With("reason", rule.Reason).With("unmapped", rule.Unmapped))
79		}
80		_ = s.ran("segment", nil)
81	
82		var d Detail
83		err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
84			callID := res.CallID
85			sv := SegmentVersion{ID: ids.New(), Source: "llm", LLMCallID: &callID, Rule: rule}
86			if _, err := editLeased(ctx, tx, id, version, token, []assign{setSegmentVersion(sv.ID)}); err != nil {
87				return err
88			}
89			counts, err := segment.Count(ctx, tx, rule)
90			if err != nil {
91				return err
92			}
93			sv.Counts, sv.Warnings = counts, segment.Warnings(rule, counts)
94			if err := insertSegmentVersion(ctx, tx, id, &sv); err != nil {
95				return err
96			}
97			d, err = s.detail(ctx, tx, id)
98			return err
99		})
100		if err != nil {
101			release()
102			return Detail{}, err
103		}
104		return d, nil
105	}
106	
107	// release frees a generation lease within a bound, even when the client is
108	// gone.
109	func (s *Service) release(ctx context.Context, id, token string) {
110		rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
111		defer cancel()
112		_ = releaseLease(rctx, s.db, id, token)
113	}
114	
115	// recorder writes every attempt of a step to llm_calls (R32).
116	func (s *Service) recorder(campaignID string) llm.Recorder {
117		return func(ctx context.Context, a llm.Attempt) error {
118			if err := insertLLMCall(ctx, s.db, campaignID, a); err != nil {
119				return err
120			}
121			s.metrics.Recorded(metrics.Call{
122				Step: a.Step, Kind: a.Kind, Outcome: a.Outcome, Latency: a.Latency, FirstEvent: a.FirstEvent,
123				InputTokens: int(a.InputTokens), Output: int(a.OutputTokens), Fallback: a.FallbackUsed,
124			})
125			return nil
126		}
127	}
128	
129	// ran counts a finished run of step: "ok", or the code it ended with.
130	func (s *Service) ran(step string, err error) error {
131		result := "ok"
132		if err != nil {
133			result = "error"
134			var ae *apperr.Error
135			if errors.As(err, &ae) {
136				result = ae.Code
137			}
138		}
139		s.metrics.Run(step, result)
140		return err
141	}
142	
143	// llmError maps a failed step to its API code (R26f). The raw output never
144	// goes to the client; the last attempt's issues do (R25c).
145	func llmError(err error) error {
146		var f *llm.Failure
147		if !errors.As(err, &f) {
148			return err
149		}
150		switch f.Kind {
151		case llm.FailOutputInvalid:
152			return apperr.New(apperr.LLMOutputInvalid, "the model produced no valid output").
153				With("attempts", f.Attempts).WithFields(Fields(f.Issues))
154		case llm.FailRefused:
155			return apperr.New(apperr.LLMRefused, "the model declined the request").With("category", f.RefusalCategory)
156		case llm.FailTimeout:
157			return apperr.New(apperr.LLMTimeout, "the model did not answer in time").With("attempts", f.Attempts)
158		case llm.FailRejected:
159			return apperr.New(apperr.LLMRequestRejected, "the LLM API rejected the request").With("status", f.HTTPStatus)
160		case llm.FailAuth:
161			return apperr.New(apperr.LLMAuthFailed, "the LLM API key was not accepted")
162		case llm.FailCanceled:
163			return context.Canceled
164		default:
165			return apperr.New(apperr.LLMUnavailable, "the LLM API is unavailable").
166				With("attempts", f.Attempts).With("status", f.HTTPStatus)
167		}
168	}
169	
170	// SegmentMaxTokens bounds the segment answer, thinking included (phase 4
171	// plan, decision 6).
172	const SegmentMaxTokens = 16000
173	
174	// envelope is the user message: the brief as data (so text in it cannot
175	// change the prompt's structure) and, on a repair, the rejected output with
176	// its issues (R25a).
177	type envelope struct {
178		Brief  string       `json:"brief"`
179		Repair *repairInput `json:"repair,omitempty"`
180	}
181	
182	type repairInput struct {
183		Round          int           `json:"round"`
184		PreviousOutput string        `json:"previous_output"`
185		Errors         []jsonx.Issue `json:"errors"`
186	}
187	
188	func marshalEnvelope(e any) (string, error) {
189		var b bytes.Buffer
190		enc := json.NewEncoder(&b)
191		enc.SetEscapeHTML(false)
192		if err := enc.Encode(e); err != nil {
193			return "", err
194		}
195		return string(bytes.TrimSpace(b.Bytes())), nil
196	}
197	
198	// SegmentStep is the segment.v1 step for a brief: the prompt, the schema sent
199	// to the model, the JSON envelope and the validator every answer must pass.
200	// Only the brief, the schema and its allowed values reach the model (R30d).
201	func SegmentStep(v *segment.Validator, brief string) llm.Step {
202		return llm.Step{
203			Name:          "segment",
204			PromptVersion: llm.PromptSegmentV1,
205			System:        llm.Prompt(llm.PromptSegmentV1),
206			Schema:        segment.APISchema(v.CityCodes()),
207			MaxTokens:     SegmentMaxTokens,
208			Envelope: func(r *llm.Repair) (string, error) {
209				e := envelope{Brief: brief}
210				if r != nil {
211					e.Repair = &repairInput{Round: r.Round, PreviousOutput: r.PreviousOutput, Errors: r.Issues}
212				}
213				return marshalEnvelope(e)
214			},
215			Validate: func(out string) llm.Verdict {
216				rule, issues := v.Parse([]byte(out))
217				if len(issues) > 0 {
218					return llm.Verdict{Issues: issues}
219				}
220				return llm.Verdict{Value: rule, Final: rule.Status == segment.StatusUninterpretable}
221			},
222		}
223	}
224	
```

### Araç çağrısı: Grep

```
{
 "pattern": "record\\(|Recorder|WithoutCancel",
 "path": "~/Desktop/case_study_claude/backend/internal/llm/runner.go",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
155:// Recorder stores an attempt. The runner calls it with a context that is not
157:type Recorder func(ctx context.Context, a Attempt) error
251:func (r *Runner) Run(ctx context.Context, step Step, rec Recorder) (Result, error) {
285:		recCtx, cancelRec := context.WithTimeout(context.WithoutCancel(ctx), RecordTimeout)
```

### Araç çağrısı: Grep

```
{
 "pattern": "os\\.Getenv|os\\.LookupEnv|fmt\\.Sprint",
 "path": "~/Desktop/case_study_claude/backend",
 "output_mode": "content",
 "-n": true,
 "glob": "!*_test.go"
}
```

#### Araç sonucu

```
backend/internal/config/config.go:96:	return Env{service: s, lookup: os.LookupEnv}
backend/internal/config/config.go:132:			panic(fmt.Sprintf("config: %s is not registered for service %q", name, e.service))
backend/internal/config/config.go:136:	panic(fmt.Sprintf("config: %s is not a registered environment variable", name))
backend/internal/db/db.go:66:	return fmt.Sprintf("%s@%s/%s", c.User, net.JoinHostPort(c.Host, strconv.Itoa(c.Port)), c.Database)
backend/internal/devtools/docscheck/docscheck.go:25:	return fmt.Sprintf("%s:%d: make %s: no such target in Makefile", p.Path, p.Line, p.Target)
backend/internal/devtools/scrub/scrub.go:32:	return fmt.Sprintf("%s:%d: %s: %s", f.Path, f.Line, f.Rule, f.Masked)
backend/internal/devtools/scrub/scrub.go:132:	return string(r[:4]) + "…(" + fmt.Sprint(len(r)) + " chars)"
backend/internal/logx/logx.go:137:	return fmt.Sprintf("%T", r)
backend/internal/mockllm/checks.go:18:	return &apiError{status: 400, errType: "invalid_request_error", message: fmt.Sprintf(format, args...)}
backend/internal/mockllm/checks.go:193:				if err := checkSchema(bm, fmt.Sprintf("%s.anyOf[%d]", path, i), optional, unions); err != nil {
backend/internal/seed/generate.go:147:		u.PhoneRaw = ptr(fmt.Sprintf("0500 0%02d", id%100))
backend/internal/seed/generate.go:273:func PhoneE164(id int64) string { return fmt.Sprintf("+905000%06d", id%1_000_000) }
backend/internal/testdb/testdb.go:245:	want := fmt.Sprintf("%s seed-v%d users-%d", digest, seed.Version, SeededUsers)
```

### Araç çağrısı: Grep

```
{
 "pattern": "Version\\s*=|language|English|\"en\"",
 "path": "~/Desktop/case_study_claude/backend/internal/seed",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/seed/generate.go:26:	Version  = 2
backend/internal/seed/generate.go:77:// Event ages avoid one day on either side of every window the brief language
backend/internal/seed/generate.go:129:		u.Language = "en"
backend/internal/seed/generate.go:258:			u.Language = "en"
backend/internal/seed/load.go:81:		"city_code", "language", "sms_consent", "email_consent", "created_at"}
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/seed/generate.go",
 "offset": 1,
 "limit": 60
}
```

#### Araç sonucu

```
1	// Package seed generates and loads the deterministic seed dataset (D11, R19).
2	//
3	// Timestamps are generated as offsets before an anchor. The loader turns them
4	// into absolute times using the database clock, and every migrate-seed run
5	// shifts them forward by the time elapsed since the anchor, so the sample
6	// brief ("last 30 days") keeps working on an old volume.
7	package seed
8	
9	import (
10		"crypto/sha256"
11		"encoding/hex"
12		"fmt"
13		"strconv"
14		"strings"
15		"time"
16	
17		"scc/internal/textx"
18	)
19	
20	// Dataset identity, stored in seed_meta. Bump Version whenever the generator
21	// output changes (the golden digest test enforces this).
22	//
23	//	1: first generator
24	//	2: probabilities as integer percentages instead of floating point
25	const (
26		Version  = 2
27		Seed     = 20261128
28		MinUsers = 50
29	)
30	
31	// Event types.
32	const (
33		CartAdd  = "cart_add"
34		Purchase = "purchase"
35	)
36	
37	const day = 24 * time.Hour
38	
39	// City is a row of the cities table.
40	type City struct {
41		Code    string
42		Display string
43		Aliases []string
44	}
45	
46	// User is a row of the users table with created_at as an offset.
47	type User struct {
48		ID           int64
49		FirstName    string
50		LastName     string
51		Email        *string
52		EmailNorm    *string
53		PhoneRaw     *string
54		PhoneE164    *string
55		CityCode     string
56		Language     string
57		SMSConsent   *bool
58		EmailConsent *bool
59		CreatedAgo   time.Duration
60	}
```

### Araç çağrısı: Grep

```
{
 "pattern": "golden|digest",
 "path": "~/Desktop/case_study_claude/backend/internal/seed",
 "output_mode": "content",
 "-n": true,
 "glob": "*_test.go"
}
```

#### Araç sonucu

```
backend/internal/seed/generate_test.go:10:// goldenDigest pins the generator output for Version. When the generator
backend/internal/seed/generate_test.go:12:const goldenDigest = "6542cd2eba90e5c721e5be6dd88f3a6cbd61061dec2b168c3a97ae4c94bc1e21"
backend/internal/seed/generate_test.go:28:	if got := a.Digest(); got != goldenDigest {
backend/internal/seed/generate_test.go:29:		t.Fatalf("seed digest changed: got %s, want %s (bump Version if intended)", got, goldenDigest)
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/seed/generate.go",
 "offset": 235,
 "limit": 50
}
```

#### Araç sonucu

```
235			{FirstName: "Deniz", LastName: "Kaya", SMSConsent: t, EmailConsent: t},                        // 20
236		}
237	
238		out := make([]User, len(cases))
239		for i, c := range cases {
240			id := int64(i + 1)
241			u := base(c.FirstName, c.LastName)
242			u.SMSConsent, u.EmailConsent = c.SMSConsent, c.EmailConsent
243			u = withContacts(u, id)
244			switch id {
245			case 13:
246				u.PhoneRaw, u.PhoneE164 = ptr("12345"), nil
247			case 14:
248				u.PhoneRaw, u.PhoneE164 = nil, nil
249			case 15:
250				u.Email, u.EmailNorm = ptr("hasan.polat-at-example.com"), nil
251			case 16:
252				u.Email, u.EmailNorm = nil, nil
253			case 18:
254				shared := PhoneE164(17)
255				u.PhoneRaw, u.PhoneE164 = ptr(phoneRaw(shared, 1)), ptr(shared)
256			case 19:
257				u.Email, u.EmailNorm = ptr("Deniz.Kaya@Example.com"), ptr("deniz.kaya@example.com")
258				u.Language = "en"
259			case 20:
260				u.Email, u.EmailNorm = ptr("deniz.kaya@example.com"), ptr("deniz.kaya@example.com")
261			}
262			out[i] = u
263		}
264		return out
265	}
266	
267	// PhoneE164 returns the fictional number of a user. All seed numbers are in
268	// +90 500 0xx xx xx. The mobile prefix 500 is allocated to no operator (BTK's
269	// public numbering report of 2026-11-30 lists 501, 505-507, 530-549 and
270	// others, never 500; D11, R19f); no official fictional block exists for
271	// Turkey. No message is ever sent to these numbers; the mock provider
272	// receives them.
273	func PhoneE164(id int64) string { return fmt.Sprintf("+905000%06d", id%1_000_000) }
274	
275	func phoneRaw(e164 string, style int) string {
276		n := strings.TrimPrefix(e164, "+90") // 10 digits: 500 0dd dd dd
277		switch style {
278		case 0:
279			return "+90 " + n[0:3] + " " + n[3:6] + " " + n[6:8] + " " + n[8:10]
280		case 1:
281			return "0" + n[0:3] + " " + n[3:6] + " " + n[6:8] + " " + n[8:10]
282		case 2:
283			return n
284		}
```

### Araç çağrısı: Grep

```
{
 "pattern": "len\\([a-zA-Z_.]*(text|Text|s|str|body|Body|subject|Subject|sms|SMS|v|val|value|name)\\)|\\[:[a-z0-9]+\\]",
 "path": "~/Desktop/case_study_claude/backend/internal/content",
 "output_mode": "content",
 "-n": true,
 "glob": "!*_test.go"
}
```

#### Araç sonucu

```
backend/internal/content/content.go:77:	if issues := compiled.Validate(raw); len(issues) > 0 {
backend/internal/content/content.go:116:	empty := make([]bool, len(rules))
backend/internal/content/facts.go:57:// runeIndex maps every byte offset of s (and len(s)) to a rune offset;
backend/internal/content/facts.go:60:	idx := make([]int, len(s)+1)
backend/internal/content/facts.go:66:	idx[len(s)] = n
backend/internal/content/facts.go:68:	for i := 0; i < len(s); i++ {
backend/internal/content/facts.go:350:	before := strings.TrimRight(string(s.low[:at]), " ")
backend/internal/content/sets.go:130:	if is := jsonx.CheckRaw(raw, MaxDocBytes*len(keys)); is != nil {
backend/internal/content/sets.go:137:	if issues := schema.Validate(raw); len(issues) > 0 {
backend/internal/content/sets.go:180:	if len(keys) == 1 && keys[0] == SetTR {
backend/internal/content/sets.go:219:	if len(parts) == 3 {
backend/internal/content/template.go:37:	out := make([]Variable, len(Variables))
backend/internal/content/warnings.go:139:	return textx.Truncate(key, maxIDValue-17) + "~" + hex.EncodeToString(sum[:8])
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/content/sets.go"
}
```

#### Araç sonucu

```
1	package content
2	
3	import (
4		"bytes"
5		"crypto/sha256"
6		"encoding/hex"
7		"encoding/json"
8		"slices"
9		"sort"
10		"strings"
11	
12		"scc/internal/jsonx"
13	)
14	
15	// Text sets (D30): a campaign may have one text set per language and, with
16	// an A/B test, a second one per language. "tr" is the primary set (the one
17	// every campaign has, stored in the version's own columns); "tr_b", "en"
18	// and "en_b" are the others. A recipient gets the set of their language and
19	// bucket (dispatch.Enqueue).
20	const (
21		SetTR  = "tr"
22		SetTRB = "tr_b"
23		SetEN  = "en"
24		SetENB = "en_b"
25	)
26	
27	// SetOrder is every set key in display and digest order.
28	var SetOrder = []string{SetTR, SetTRB, SetEN, SetENB}
29	
30	// Languages a campaign can write for: Turkish always, English on request.
31	var Languages = []string{"tr", "en"}
32	
33	// Set is the texts of a content version, by set key.
34	type Set map[string]Content
35	
36	// LangOf is the language of a set key.
37	func LangOf(key string) string { return strings.TrimSuffix(key, "_b") }
38	
39	// SetKeys are the sets a campaign needs: one per language, two with an A/B
40	// test, in SetOrder. Turkish is always among them.
41	func SetKeys(languages []string, ab bool) []string {
42		var keys []string
43		for _, key := range SetOrder {
44			lang := LangOf(key)
45			if lang != SetTR && !slices.Contains(languages, lang) {
46				continue
47			}
48			if strings.HasSuffix(key, "_b") && !ab {
49				continue
50			}
51			keys = append(keys, key)
52		}
53		return keys
54	}
55	
56	// Keys are the set's keys in SetOrder.
57	func (s Set) Keys() []string {
58		var keys []string
59		for _, k := range SetOrder {
60			if _, ok := s[k]; ok {
61				keys = append(keys, k)
62			}
63		}
64		return keys
65	}
66	
67	// FieldName is the flat answer field of a set's text: the Turkish set keeps
68	// the bare names, the others are prefixed ("en__sms_text"), so the stream
69	// follows every field at the top level (D23).
70	func FieldName(key, field string) string {
71		if key == SetTR {
72			return field
73		}
74		return key + "__" + field
75	}
76	
77	// IssuePath is where an issue of a set's text points: "/sms_text" for the
78	// Turkish set, "/en/sms_text" for the others.
79	func IssuePath(key, field string) string {
80		if key == SetTR {
81			return "/" + field
82		}
83		return "/" + key + "/" + field
84	}
85	
86	var textFields = []string{FieldSMS, FieldSubject, FieldBody}
87	
88	// SetSchema is the answer schema for the sets asked: every text of every
89	// set, flat and required (D30).
90	func SetSchema(keys []string) map[string]any {
91		base := schemaDoc()["properties"].(map[string]any)
92		props := map[string]any{}
93		required := []any{}
94		for _, key := range keys {
95			for _, f := range textFields {
96				name := FieldName(key, f)
97				prop := map[string]any{}
98				for k, v := range base[f].(map[string]any) {
99					prop[k] = v
100				}
101				if key != SetTR {
102					prop["description"] = setDescription(key) + " " + prop["description"].(string)
103				}
104				props[name] = prop
105				required = append(required, name)
106			}
107		}
108		return map[string]any{"type": "object", "additionalProperties": false, "required": required, "properties": props}
109	}
110	
111	func setDescription(key string) string {
112		switch key {
113		case SetTRB:
114			return "Variant B in Turkish:"
115		case SetEN:
116			return "In English:"
117		case SetENB:
118			return "Variant B in English:"
119		}
120		return ""
121	}
122	
123	// SetAPISchema is SetSchema without the keywords structured outputs reject.
124	func SetAPISchema(keys []string) map[string]any { return jsonx.StripForAPI(SetSchema(keys)) }
125	
126	// ValidateSet checks an answer with the sets asked: raw bytes, the schema
127	// (a missing or an extra set is an issue), then each set on its own with
128	// the fallbacks of its language. A single "tr" set is Validate.
129	func ValidateSet(raw []byte, keys []string, env Env) (Set, []jsonx.Issue) {
130		if is := jsonx.CheckRaw(raw, MaxDocBytes*len(keys)); is != nil {
131			return nil, []jsonx.Issue{*is}
132		}
133		schema, err := jsonx.Compile(SetSchema(keys))
134		if err != nil {
135			return nil, []jsonx.Issue{{Code: jsonx.CodeSchemaViolation, Params: map[string]any{"detail": err.Error()}}}
136		}
137		if issues := schema.Validate(raw); len(issues) > 0 {
138			return nil, issues
139		}
140		dec := json.NewDecoder(bytes.NewReader(raw))
141		dec.DisallowUnknownFields()
142		var flat map[string]string
143		if err := dec.Decode(&flat); err != nil {
144			return nil, []jsonx.Issue{{Code: jsonx.CodeSchemaViolation, Params: map[string]any{"detail": err.Error()}}}
145		}
146		set := Set{}
147		for _, key := range keys {
148			set[key] = Content{
149				SMSText:      flat[FieldName(key, FieldSMS)],
150				EmailSubject: flat[FieldName(key, FieldSubject)],
151				EmailBody:    flat[FieldName(key, FieldBody)],
152			}
153		}
154		return CheckSet(set, env)
155	}
156	
157	// CheckSet runs Check on every set with the fallbacks of its language; the
158	// issues name their set (IssuePath).
159	func CheckSet(set Set, env Env) (Set, []jsonx.Issue) {
160		out := Set{}
161		var issues []jsonx.Issue
162		for _, key := range set.Keys() {
163			e := env
164			e.Lang = LangOf(key)
165			c, is := Check(set[key], e)
166			out[key] = c
167			for _, i := range is {
168				i.Path = IssuePath(key, strings.TrimPrefix(i.Path, "/"))
169				issues = append(issues, i)
170			}
171		}
172		return out, issues
173	}
174	
175	// DigestSet is the digest approval locks (R13b): a single set digests as
176	// Digest did, so approvals made before sets keep their digest; more sets
177	// digest their texts in SetOrder.
178	func DigestSet(s Set) string {
179		keys := s.Keys()
180		if len(keys) == 1 && keys[0] == SetTR {
181			return Digest(s[SetTR])
182		}
183		var b bytes.Buffer
184		for _, k := range keys {
185			b.WriteString(k + "=" + Digest(s[k]) + "\n")
186		}
187		sum := sha256.Sum256(b.Bytes())
188		return hex.EncodeToString(sum[:])
189	}
190	
191	// WarningsSet runs Warnings on every set (R12, D30): each set is compared
192	// with the brief on its own. The Turkish set's warnings keep their ids; the
193	// others carry their set in the id and in the field or channel param
194	// ("en/sms_text", "en/sms"), so each is accepted on its own.
195	func WarningsSet(brief string, cta *string, channels []string, s Set) []Warning {
196		out := []Warning{}
197		for _, key := range s.Keys() {
198			for _, w := range Warnings(brief, cta, channels, s[key]) {
199				if key != SetTR {
200					w = prefixWarning(key, w)
201				}
202				out = append(out, w)
203			}
204		}
205		return out
206	}
207	
208	func prefixWarning(key string, w Warning) Warning {
209		params := map[string]any{}
210		for k, v := range w.Params {
211			params[k] = v
212		}
213		for _, p := range []string{"field", "channel"} {
214			if v, ok := params[p].(string); ok {
215				params[p] = key + "/" + v
216			}
217		}
218		parts := strings.SplitN(w.ID, ":", 3)
219		if len(parts) == 3 {
220			parts[1] = key + "/" + parts[1]
221		}
222		w.ID = strings.Join(parts, ":")
223		w.Params = params
224		return w
225	}
226	
227	// SortedKeys returns the keys of any map of sets in SetOrder (helper for
228	// callers holding the extra sets alone).
229	func SortedKeys[V any](m map[string]V) []string {
230		keys := make([]string, 0, len(m))
231		for k := range m {
232			keys = append(keys, k)
233		}
234		sort.Slice(keys, func(i, j int) bool { return slices.Index(SetOrder, keys[i]) < slices.Index(SetOrder, keys[j]) })
235		return keys
236	}
237	
```

### Araç çağrısı: Grep

```
{
 "pattern": "func (MessageLang|RenderLang|EmailBodyLang|SMS|Lengths|VariablesFor)\\b",
 "path": "~/Desktop/case_study_claude/backend/internal/content",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/content/content.go:172:func Lengths(c Content, env Env) (sms, subject, body int) {
backend/internal/content/message.go:34:func MessageLang(channel string, tpl Content, values map[string]string, footer string, cta *string, unsubscribeURL, lang string) (Rendered, error) {
backend/internal/content/render.go:14:func SMS(rendered, footer string) string {
backend/internal/content/render.go:51:func EmailBodyLang(rendered string, cta *string, unsubscribeURL, lang string) string {
backend/internal/content/template.go:36:func VariablesFor(lang string) []Variable {
backend/internal/content/template.go:111:func RenderLang(tpl string, values map[string]string, lang string) string {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/content/message.go"
}
```

#### Araç sonucu

```
1	package content
2	
3	import (
4		"errors"
5	
6		"scc/internal/textx"
7	)
8	
9	// ErrRenderLimit means a message exceeds its limit even with every variable
10	// at its fallback (Y4): it fails with render_limit.
11	var ErrRenderLimit = errors.New("content: the message exceeds its limit with the fallbacks")
12	
13	// Rendered is what goes out on a channel: the SMS text with its footer, or
14	// the e-mail subject and the body with the system lines.
15	type Rendered struct {
16		Text    string `json:"text,omitempty"`
17		Subject string `json:"subject,omitempty"`
18		Body    string `json:"body,omitempty"`
19	}
20	
21	// Message renders one recipient's message for sending (Y4, Y25, R9e, D15):
22	// the SMS with its footer, or the subject and the body with the campaign
23	// link and the unsubscribe line. A recipient whose values push a text over
24	// its limit gets every fallback instead; if even that does not fit, the
25	// message fails with ErrRenderLimit. The limits apply to the rendered text:
26	// the SMS with its footer, the subject, and the body without the two system
27	// lines.
28	func Message(channel string, tpl Content, values map[string]string, footer string, cta *string, unsubscribeURL string) (Rendered, error) {
29		return MessageLang(channel, tpl, values, footer, cta, unsubscribeURL, "tr")
30	}
31	
32	// MessageLang is Message for a recipient of a language (R54): its fallbacks
33	// and system lines.
34	func MessageLang(channel string, tpl Content, values map[string]string, footer string, cta *string, unsubscribeURL, lang string) (Rendered, error) {
35		fallbacks := map[string]string{}
36		for _, try := range []map[string]string{values, fallbacks} {
37			if channel == "sms" {
38				text := SMS(RenderLang(tpl.SMSText, try, lang), footer)
39				if textx.Len(text) <= SMSLimit {
40					return Rendered{Text: text}, nil
41				}
42				continue
43			}
44			subject, body := RenderLang(tpl.EmailSubject, try, lang), RenderLang(tpl.EmailBody, try, lang)
45			if textx.Len(subject) <= SubjectLimit && textx.Len(body) <= BodyLimit {
46				return Rendered{Subject: subject, Body: EmailBodyLang(body, cta, unsubscribeURL, lang)}, nil
47			}
48		}
49		return Rendered{}, ErrRenderLimit
50	}
51	
```

### Araç çağrısı: Grep

```
{
 "pattern": ":href|:src|v-bind:href|window\\.open|location\\.href",
 "path": "~/Desktop/case_study_claude/web/src",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
web/src/components/CampaignSummary.vue:72:      :href="next.target"
web/src/components/CampaignSummary.vue:140:        :href="next.target"
web/src/components/StepRail.vue:68:      :href="s.target ?? undefined"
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
162	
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
41	  /** The server repeated its first answer to this key (D13): the body may be older than the campaign is now. */
42	  replayed: boolean
43	}
44	
45	/** A fresh key: 32 hex characters. */
46	export function newIdempotencyKey(): string {
47	  return crypto.randomUUID().replaceAll('-', '')
48	}
49	
50	interface ErrorEnvelope {
51	  error?: { code?: string; message?: string; params?: Record<string, unknown>; errors?: FieldError[] }
52	}
53	
54	export async function request<T>(path: string, opts: RequestOptions = {}, fetchImpl: typeof fetch = fetch): Promise<ApiResponse<T>> {
55	  const method = opts.method ?? 'GET'
56	  const headers: Record<string, string> = { Accept: 'application/json' }
57	  let body: string | undefined
58	  if (method !== 'GET') {
59	    headers['Content-Type'] = 'application/json'
60	    headers['Idempotency-Key'] = opts.idempotencyKey ?? newIdempotencyKey()
61	    body = JSON.stringify(opts.body ?? {})
62	  }
63	  if (opts.ifMatch !== undefined) headers['If-Match'] = `"${opts.ifMatch}"`
64	
65	  let res: Response
66	  try {
67	    res = await fetchImpl(path, { method, headers, body, signal: opts.signal })
68	  } catch (e) {
69	    if (e instanceof DOMException && e.name === 'AbortError') throw e
70	    throw new ApiError(0, 'NETWORK', 'network error')
71	  }
72	  const text = await res.text()
73	  let json: unknown = null
74	  if (text) {
75	    try {
76	      json = JSON.parse(text)
77	    } catch {
78	      json = null
79	    }
80	  }
81	  if (!res.ok) throw errorFromBody(res.status, res.statusText, json)
82	  const tag = res.headers.get('ETag')
83	  const version = tag ? Number(tag.replaceAll('"', '')) : null
84	  return { data: json as T, version: Number.isFinite(version) ? version : null, replayed: res.headers.get('Idempotent-Replayed') === 'true' }
85	}
86	
87	/** The ApiError of an error envelope (or of a body that is not one). */
88	export function errorFromBody(status: number, statusText: string, json: unknown): ApiError {
89	  const err = (json as ErrorEnvelope | null)?.error
90	  return new ApiError(status, err?.code ?? 'INTERNAL', err?.message ?? statusText, err?.params ?? {}, err?.errors ?? [])
91	}
92	
93	/** An error event of a stream, in the envelope's shape. */
94	export function errorFromEvent(data: unknown): ApiError {
95	  return errorFromBody(0, 'stream error', { error: data })
96	}
97	
98	/** Any thrown value as an ApiError (unexpected errors become INTERNAL). */
99	export function toApiError(e: unknown): ApiError {
100	  if (e instanceof ApiError) return e
101	  return new ApiError(0, 'INTERNAL', e instanceof Error ? e.message : 'unexpected error')
102	}
103	
```

### Araç çağrısı: Grep

```
{
 "pattern": "`\\s*\\+|\\+\\s*`",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content",
 "-n": true,
 "glob": "!*_test.go"
}
```

#### Araç sonucu

```
backend/internal/api/respond.go:52:func etag(version int) string { return `"` + strconv.Itoa(version) + `"` }
backend/internal/campaign/content_repo.go:43:		WHERE `+where+` AND `+ch.Reachable(), b.Args()...).Scan(&first, &last, &city)
backend/internal/campaign/content_repo.go:60:		return `coalesce((SELECT ` + expr + ` FROM users u ` + join + ` WHERE ` + segment.Where(b, r, asOf) +
backend/internal/campaign/content_repo.go:61:			` AND ` + ch.Reachable() + ` ORDER BY char_length(` + expr + `) DESC, u.id LIMIT 1), '')`
backend/internal/campaign/content_repo.go:63:	sql := `SELECT ` + longest("u.first_name", "") + `, ` + longest("u.last_name", "") + `, ` +
backend/internal/campaign/content_repo.go:98:		WHERE `+where+` AND `+reachableOn(channels)+` ORDER BY u.id LIMIT 20`, b.Args()...)
backend/internal/campaign/content_repo.go:129:		(`+smsChannel.Reachable()+`), (`+emailChannel.Reachable()+`), u.language
backend/internal/campaign/content_repo.go:131:		WHERE u.id = `+uid+` AND `+where, b.Args()...).Scan(&first, &last, &city, &sms, &email, &lang)
backend/internal/campaign/finalize.go:27:			  AND `+failed+` (SELECT 1 FROM messages m WHERE m.campaign_id = c.id AND m.status = 'failed')
backend/internal/campaign/repo.go:113:		 RETURNING `+campaignColumns, id, brief, channels, cta, string(Draft), languages, ab))
backend/internal/campaign/repo.go:173:	sql := "UPDATE campaigns SET " + set + `version = version + 1, status = $4,
backend/internal/campaign/repo.go:178:		WHERE id = $1 AND version = $2 AND status = ANY($3::text[])` + where + `
backend/internal/campaign/repo.go:179:		RETURNING ` + campaignColumns
backend/internal/campaign/repo.go:445:		FROM campaigns `+where+` ORDER BY created_at DESC, id DESC LIMIT $1`, args...)
backend/internal/content/facts.go:140:	urlRe = regexp.MustCompile(`(?:https?://|www\.)[^\s<>"'(){}\[\]]+|` +
backend/internal/content/facts.go:144:	amountRe   = regexp.MustCompile(number + ` ?(?:(tl|try|lira|usd|dolar|eur|euro)\b|(₺|\$|€))`)
backend/internal/content/facts.go:145:	amountPre  = regexp.MustCompile(`(₺|\$|€) ?` + number)
backend/internal/content/facts.go:157:	dateMonth  = regexp.MustCompile(`\b(\d{1,2}) (` + monthAlt + `)`)
backend/internal/content/facts.go:182:		{regexp.MustCompile(`\b(` + monthAlt + `) sonuna kadar`), func(g []string) string { return monthName(g[1]) + " sonuna kadar" }},
backend/internal/content/facts.go:190:	unsubscribeRe = regexp.MustCompile(`\babonel\w* (?:iptal|sonlandir\w*|cik\w*)|\bliste(?:den|mizden) cik\w*|\b(?:e-?posta|mail|ileti)\w* almak istemiyor\w*` +
backend/internal/devtools/scrub/scrub.go:55:	{name: "password-env", re: regexp.MustCompile(`\b[A-Z0-9_]*PASSWORD\s*[=:]\s*([^\s#"'` + "`" + `]+)`), group: 1, allow: placeholder},
backend/internal/dispatch/enqueue.go:30:		SELECT `+cid+`::uuid, `+name+`::text, coalesce(array_agg(x.id ORDER BY x.id), '{}'),
backend/internal/dispatch/enqueue.go:32:		FROM (SELECT DISTINCT ON (`+ch.Address+`) u.id, `+ch.Address+` AS address
backend/internal/dispatch/enqueue.go:34:		      WHERE `+where+` AND `+ch.Reachable()+`
backend/internal/dispatch/enqueue.go:35:		      ORDER BY `+ch.Address+`, u.id) x
backend/internal/dispatch/prepare.go:72:		CASE m.channel WHEN 'sms' THEN `+sms.Consent+` IS TRUE ELSE `+email.Consent+` IS TRUE END,
backend/internal/dispatch/prepare.go:73:		CASE m.channel WHEN 'sms' THEN `+sms.Address+` ELSE `+email.Address+` END,
backend/internal/dispatch/queue.go:40:		WHERE channel = $1 AND status IN (` + literal(sources(ActLease), sources(ActRelet)) + `) AND next_attempt_at <= clock.app_now()
backend/internal/dispatch/results.go:66:			first_attempt_at = CASE WHEN $5 THEN coalesce(first_attempt_at, $9::timestamptz + `+skewSQL+`)
backend/internal/dispatch/results.go:74:		SELECT id, attempts, campaign_id, channel, $9::timestamptz + `+skewSQL+`, $11, $12, $13, $14
backend/internal/mockprovider/mockprovider.go:287:			SELECT $1, $4, $5, $6::timestamptz + `+skewSQL+`,
backend/internal/mockprovider/mockprovider.go:372:		VALUES ($1, $2, $3, $4::timestamptz + `+skewSQL+`, $5)`,
backend/internal/segment/count.go:56:	sql := `WITH m AS (SELECT u.sms_consent, u.email_consent, u.phone_e164, u.email_norm FROM users u WHERE ` + where + `)
backend/internal/testkit/send.go:67:		req.Header.Set("If-Match", `"`+strconv.Itoa(ifMatch)+`"`)
```

### Araç çağrısı: Grep

```
{
 "pattern": "func checkLanguages",
 "path": "~/Desktop/case_study_claude/backend/internal/campaign",
 "output_mode": "content",
 "-n": true,
 "-A": 20
}
```

#### Araç sonucu

```
backend/internal/campaign/service.go:442:func checkLanguages(in []string) ([]string, error) {
backend/internal/campaign/service.go-443-	out := []string{"tr"}
backend/internal/campaign/service.go-444-	for _, l := range content.Languages[1:] {
backend/internal/campaign/service.go-445-		if slices.Contains(in, l) {
backend/internal/campaign/service.go-446-			out = append(out, l)
backend/internal/campaign/service.go-447-		}
backend/internal/campaign/service.go-448-	}
backend/internal/campaign/service.go-449-	for _, l := range in {
backend/internal/campaign/service.go-450-		if !slices.Contains(content.Languages, l) {
backend/internal/campaign/service.go-451-			return nil, apperr.New(apperr.ValidationFailed, "unknown content language").WithFields([]apperr.Field{
backend/internal/campaign/service.go-452-				{Path: "/content_languages", Code: jsonx.CodeSchemaViolation, Params: map[string]any{"enum": content.Languages}}})
backend/internal/campaign/service.go-453-		}
backend/internal/campaign/service.go-454-	}
backend/internal/campaign/service.go-455-	return out, nil
backend/internal/campaign/service.go-456-}
backend/internal/campaign/service.go-457-
backend/internal/campaign/service.go-458-// checkCTA accepts an optional https link (D15); an empty value clears it.
backend/internal/campaign/service.go-459-func checkCTA(in *string) (*string, error) {
backend/internal/campaign/service.go-460-	if in == nil {
backend/internal/campaign/service.go-461-		return nil, nil
backend/internal/campaign/service.go-462-	}
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/testkit/send_check.sql"
}
```

#### Araç sonucu

```
1	-- Send-check (D24): a finished send's numbers next to the mock provider's own
2	-- records, per channel. scripts/send-check.sh and the Go tests run this same
3	-- file. The campaign comes from the setting scc.check_campaign, set by the
4	-- caller with set_config(), so no value is ever pasted into the SQL text.
5	--
6	-- sent                 messages in status sent (the dashboard's number)
7	-- accepted             the provider's accepted reservations of the campaign's keys
8	-- duplicate_addresses  accepted messages beyond one per address (must be 0)
9	-- double_accepts       keys the provider accepted more than once (must be 0)
10	-- requests, attempts   requests the provider logged; attempts the worker recorded
11	--                      that reached it: an HTTP answer, or written and unanswered
12	--                      (a refused connection is an attempt the provider never saw)
13	-- rate_limited         the provider's own "too fast" 429s (must be 0)
14	-- fault_429            the provider's injected 429s (expected, shown apart)
15	-- peak                 most requests of the channel in any 1 s window while the
16	--                      campaign was sending, all campaigns together, as the
17	--                      provider logged their arrival (≤ 100)
18	-- sent_peak            the same window over our side: attempts by the moment
19	--                      the request left the worker (send_attempts.started_at),
20	--                      all campaigns together (≤ 100). Next to peak it tells
21	--                      whether an excess began when we sent or only on arrival.
22	--                      A refused connection counts too, so it errs high.
23	WITH c AS (
24	    SELECT id, status, send_started_at, coalesce(completed_at, clock.app_now()) AS ended_at
25	    FROM campaigns WHERE id = current_setting('scc.check_campaign')::uuid
26	), m AS (
27	    SELECT m.id::text AS key, m.channel, m.status FROM messages m JOIN c ON c.id = m.campaign_id
28	), msg AS (
29	    SELECT channel, count(*) AS total, count(*) FILTER (WHERE status = 'sent') AS sent FROM m GROUP BY channel
30	), acc AS (
31	    SELECT r.channel, count(*) AS accepted, count(*) - count(DISTINCT r.to_address) AS duplicate_addresses
32	    FROM mock_provider.reservations r JOIN m ON m.key = r.key
33	    WHERE r.status = 'accepted' GROUP BY r.channel
34	), lg AS (
35	    SELECT l.channel, l.key, l.outcome FROM mock_provider.request_log l JOIN m ON m.key = l.key
36	), log AS (
37	    SELECT channel, count(*) AS requests,
38	           count(*) FILTER (WHERE outcome = 'rate_limited') AS rate_limited,
39	           count(*) FILTER (WHERE outcome = 'fault_429') AS fault_429
40	    FROM lg GROUP BY channel
41	), dbl AS (
42	    SELECT channel, count(*) AS double_accepts FROM (
43	        SELECT channel, key FROM lg WHERE outcome IN ('accepted', 'timeout_after_accept')
44	        GROUP BY channel, key HAVING count(*) > 1) k
45	    GROUP BY channel
46	), att AS (
47	    SELECT a.channel, count(*) FILTER (WHERE a.http_status IS NOT NULL OR a.outcome = 'ambiguous') AS attempts
48	    FROM send_attempts a JOIN c ON c.id = a.campaign_id GROUP BY a.channel
49	), peak AS (
50	    SELECT channel, max(n) AS peak FROM (
51	        SELECT l.channel, count(*) OVER (PARTITION BY l.channel ORDER BY l.received_at
52	               RANGE BETWEEN CURRENT ROW AND interval '999999 microseconds' FOLLOWING) AS n
53	        FROM mock_provider.request_log l, c
54	        WHERE l.received_at >= c.send_started_at AND l.received_at <= c.ended_at) w
55	    GROUP BY channel
56	), sent_peak AS (
57	    SELECT channel, max(n) AS sent_peak FROM (
58	        SELECT a.channel, count(*) OVER (PARTITION BY a.channel ORDER BY a.started_at
59	               RANGE BETWEEN CURRENT ROW AND interval '999999 microseconds' FOLLOWING) AS n
60	        FROM send_attempts a, c
61	        WHERE a.started_at >= c.send_started_at AND a.started_at <= c.ended_at) w
62	    GROUP BY channel
63	)
64	SELECT msg.channel, (SELECT status FROM c), msg.total, msg.sent,
65	       coalesce(acc.accepted, 0), coalesce(acc.duplicate_addresses, 0), coalesce(dbl.double_accepts, 0),
66	       coalesce(log.requests, 0), coalesce(att.attempts, 0),
67	       coalesce(log.rate_limited, 0), coalesce(log.fault_429, 0), coalesce(peak.peak, 0),
68	       coalesce(sent_peak.sent_peak, 0)
69	FROM msg
70	LEFT JOIN acc USING (channel) LEFT JOIN dbl USING (channel) LEFT JOIN log USING (channel)
71	LEFT JOIN att USING (channel) LEFT JOIN peak USING (channel) LEFT JOIN sent_peak USING (channel)
72	ORDER BY msg.channel DESC
73	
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

### Araç çağrısı: Grep

```
{
 "pattern": "CAMPAIGN|set_config|psql",
 "path": "~/Desktop/case_study_claude/scripts/send-check.sh",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
11:# file the Go tests run, through psql in the postgres container; the host
12:# parses no JSON. Usage: make send-check CAMPAIGN=<id> [CRASH=1 | OUTAGE=1]
24:		echo "usage: make send-check CAMPAIGN=<campaign id>" >&2
39:psql_at() {
40:	docker compose -f "$root/compose.yaml" exec -T postgres psql -U scc_migrator -d scc -AtqF ' ' -v ON_ERROR_STOP=1 "$@"
49:	coalesce(:'stats'::jsonb #>> '{channels,email,sent}', '0')" | psql_at -v stats="$stats"); then
54:	printf '%s\n' "SELECT set_config('scc.check_campaign', :'id', false) \\g /dev/null"
57:} | psql_at -v id="$id"); then
```

### Araç çağrısı: Grep

```
{
 "pattern": "^func Test|md5|get_byte",
 "path": "~/Desktop/case_study_claude/backend/internal/worker/languages_test.go",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
17:func TestEnglishRecipientsGetTheEnglishSet(t *testing.T) {
93:func TestABSplitsEachLanguage(t *testing.T) {
136:		    || (CASE WHEN get_byte(decode(md5(m.campaign_id::text || ':' || m.user_id::text), 'hex'), 0) % 2 = 1 THEN '_b' ELSE '' END)),
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/worker/languages_test.go",
 "offset": 93,
 "limit": 110
}
```

#### Araç sonucu

```
93	func TestABSplitsEachLanguage(t *testing.T) {
94		d := testdb.Seeded(t)
95		s := testkit.StartFullStack(t, d, testkit.FullOptions{})
96		base := s.URL
97		var c struct {
98			ID string `json:"id"`
99		}
100		if st := testkit.Call(t, base, "POST", "/api/campaigns",
101			map[string]any{"brief": testkit.SampleBrief, "channels": []string{"sms", "email"}, "content_languages": []string{"tr", "en"}, "ab_test": true}, 0, &c); st != 201 {
102			t.Fatalf("create: %d", st)
103		}
104		if st := testkit.Call(t, base, "PUT", "/api/campaigns/"+c.ID+"/segment", json.RawMessage(testkit.SampleRule), 1, nil); st != 200 {
105			t.Fatalf("segment: %d", st)
106		}
107		set := func(sms, subject, body string) map[string]string {
108			return map[string]string{"sms_text": sms, "email_subject": subject, "email_body": body}
109		}
110		texts := map[string]any{}
111		for k, v := range testkit.SampleContent {
112			texts[k] = v
113		}
114		texts["variants"] = map[string]any{
115			"tr_b": set("{{first_name}}, %30 indirim sepetinde: B", "B: sepetinde %30 indirim", "Merhaba {{first_name}},\n\nB metni: %30 indirim."),
116			"en":   set("{{first_name}}, 30% off your cart: A", "A: 30% off your cart", "Hi {{first_name}},\n\nA text: 30% off."),
117			"en_b": set("{{first_name}}, 30% off your cart: B", "B: 30% off your cart", "Hi {{first_name}},\n\nB text: 30% off."),
118		}
119		if st := testkit.Call(t, base, "PUT", "/api/campaigns/"+c.ID+"/content", texts, 2, nil); st != 200 {
120			t.Fatalf("content: %d", st)
121		}
122		if st := testkit.Call(t, base, "POST", "/api/campaigns/"+c.ID+"/approve", map[string]any{}, 3, nil); st != 200 {
123			t.Fatalf("approve: %d", st)
124		}
125		if st := testkit.Call(t, base, "POST", "/api/campaigns/"+c.ID+"/send", map[string]any{}, 3, nil); st != 202 {
126			t.Fatalf("send: %d", st)
127		}
128		if st := waitDone(t, d, c.ID, 60*time.Second); st != "completed" {
129			t.Fatalf("status %s", st)
130		}
131		ctx := context.Background()
132		// The expected set, computed here independently of the code.
133		var wrong, split int
134		if err := d.Admin.QueryRow(ctx, `SELECT
135			count(*) FILTER (WHERE m.variant <> (CASE WHEN u.language = 'en' THEN 'en' ELSE 'tr' END)
136			    || (CASE WHEN get_byte(decode(md5(m.campaign_id::text || ':' || m.user_id::text), 'hex'), 0) % 2 = 1 THEN '_b' ELSE '' END)),
137			(SELECT count(*) FROM (SELECT user_id FROM messages WHERE campaign_id = $1 GROUP BY user_id HAVING count(DISTINCT variant) > 1) x)
138			FROM messages m JOIN users u ON u.id = m.user_id WHERE m.campaign_id = $1`, c.ID).Scan(&wrong, &split); err != nil {
139			t.Fatal(err)
140		}
141		if wrong != 0 || split != 0 {
142			t.Fatalf("%d messages with the wrong set, %d people with two sets", wrong, split)
143		}
144		counts := map[string]int{}
145		rows, err := d.Admin.Query(ctx, `SELECT variant, count(*) FILTER (WHERE status = 'sent') FROM messages WHERE campaign_id = $1 GROUP BY 1`, c.ID)
146		if err != nil {
147			t.Fatal(err)
148		}
149		for rows.Next() {
150			var v string
151			var n int
152			if err := rows.Scan(&v, &n); err != nil {
153				t.Fatal(err)
154			}
155			counts[v] = n
156		}
157		rows.Close()
158		if counts["tr"] == 0 || counts["tr_b"] == 0 || counts["en"] == 0 || counts["en_b"] == 0 {
159			t.Fatalf("arms %v", counts)
160		}
161		var stats struct {
162			Totals struct {
163				Total int `json:"total"`
164			} `json:"totals"`
165			Variants map[string]struct {
166				Total int `json:"total"`
167				Sent  int `json:"sent"`
168			} `json:"variants"`
169		}
170		if st := testkit.Call(t, base, "GET", "/api/campaigns/"+c.ID+"/stats", nil, 0, &stats); st != 200 {
171			t.Fatalf("stats: %d", st)
172		}
173		sum := 0
174		for v, n := range counts {
175			if stats.Variants[v].Sent != n {
176				t.Fatalf("stats %v, database %v", stats.Variants, counts)
177			}
178		}
179		for _, v := range stats.Variants {
180			sum += v.Total
181		}
182		// R20c: the sets add up to the totals, and there is no other set.
183		if len(stats.Variants) != len(counts) || sum != stats.Totals.Total {
184			t.Fatalf("variants %v, totals %d", stats.Variants, stats.Totals.Total)
185		}
186		// The B texts went to the B arm.
187		var bad int
188		if err := d.Admin.QueryRow(ctx, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND channel = 'sms' AND
189			((variant IN ('tr_b', 'en_b') AND rendered->>'text' NOT LIKE '%: B%') OR (variant IN ('tr', 'en') AND rendered->>'text' LIKE '%: B%'))`, c.ID).Scan(&bad); err != nil {
190			t.Fatal(err)
191		}
192		if bad != 0 {
193			t.Fatalf("%d SMS with the other arm's text", bad)
194		}
195	}
196	
```

### Araç çağrısı: Grep

```
{
 "pattern": "func |Handle|log\\.",
 "path": "~/Desktop/case_study_claude/backend/internal/worker/worker.go",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
25:	Log           *slog.Logger
41:func NewMetrics(db *pgxpool.Pool) (*prometheus.Registry, *metrics.Send) {
48:// NewHandler returns the worker's internal HTTP handler.
49:func NewHandler(d Deps) http.Handler {
51:	mux.HandleFunc("GET /healthz", httpx.Liveness("worker"))
52:	mux.HandleFunc("GET /readyz", httpx.Readiness("worker", httpx.ReadyTimeout, map[string]httpx.Check{"database": d.DB.Ping}, d.Log))
54:		mux.Handle("GET /metrics", metrics.Handler(d.Registry))
```

### Araç çağrısı: Grep

```
{
 "pattern": "Final|Verdict|Value",
 "path": "~/Desktop/case_study_claude/backend/internal/llm/runner.go",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
106:	Validate func(output string) Verdict
119:// Verdict is the validator's answer. Issues mean invalid (a repair follows);
120:// Final means a valid but final answer such as "uninterpretable", which is
122:type Verdict struct {
124:	Final  bool
125:	Value  any
165:	Value        any
166:	Final        bool
305:				RunID: runID, Attempts: n, CallID: a.ID, Output: ans.text, Value: ans.value,
306:				Final: a.Outcome == OutcomeUninterpretable, ServedModel: a.ServedModel, FallbackUsed: a.FallbackUsed,
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/views/NewCampaignView.vue",
 "limit": 110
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
9	import ABToggle from '../components/ABToggle.vue'
10	import LanguageToggle from '../components/LanguageToggle.vue'
11	import ErrorBanner from '../components/ErrorBanner.vue'
12	import { errorMessage, fieldMessage } from '../i18n/errors'
13	import { countRunes, trimSpace } from '../text/count'
14	
15	const router = useRouter()
16	
17	// Briefs to start from (D29): the case's sample and two of the kinds the
18	// mock model knows; clicking one fills the field, nothing is sent.
19	const examples = [
20	  {
21	    label: 'Sepet hatırlatması · İstanbul · %30',
22	    text: "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.",
23	  },
24	  {
25	    label: 'Alışveriş yapanlara %10',
26	    text: 'Türkçe konuşan ve son 6 ayda alışveriş yapan kullanıcılara SMS ve e-posta ile %10 indirim duyurusu gönder.',
27	  },
28	  { label: 'Yeni sezon duyurusu', text: 'Herkese yeni sezon duyurusu gönder, kısa ve samimi olsun.' },
29	]
30	const brief = ref('')
31	const channels = ref<ChannelName[]>(['sms', 'email'])
32	const ctaURL = ref('')
33	const languages = ref<string[]>(['tr'])
34	const ab = ref(false)
35	const sending = ref(false)
36	const error = ref<ApiError | null>(null)
37	
38	// A refusal of the brief is shown under the field (R1b); other errors in
39	// the banner, with a retry for the transient ones (R39c).
40	const briefError = ref('')
41	const briefCodes = new Set(['BRIEF_EMPTY', 'BRIEF_TOO_SHORT', 'BRIEF_TOO_LONG'])
42	const retryable = new Set(['NETWORK', 'UNAVAILABLE', 'INTERNAL'])
43	
44	// One key per user action: a retry after a network error reuses it, so the
45	// campaign is created at most once (R39b, S1). Editing the form starts a new
46	// action.
47	let key = ''
48	watch([brief, channels, ctaURL, languages, ab], () => {
49	  key = ''
50	  briefError.value = ''
51	})
52	
53	const valid = computed(() => {
54	  const n = countRunes(trimSpace(brief.value))
55	  return n >= 10 && n <= 2000 && channels.value.length > 0
56	})
57	
58	async function submit() {
59	  if (!valid.value || sending.value) return
60	  key ||= newIdempotencyKey()
61	  sending.value = true
62	  try {
63	    const body: Record<string, unknown> = { brief: brief.value, channels: channels.value }
64	    if (languages.value.includes('en')) body.content_languages = languages.value
65	    if (ab.value) body.ab_test = true
66	    if (trimSpace(ctaURL.value)) body.cta_url = trimSpace(ctaURL.value)
67	    const r = await request<CampaignDetail>('/api/campaigns', { method: 'POST', body, idempotencyKey: key })
68	    await router.push(`/kampanyalar/${r.data.id}`)
69	  } catch (e) {
70	    const err = toApiError(e)
71	    const field = err.errors.find((f) => f.path === '/brief')
72	    if (briefCodes.has(err.code)) {
73	      briefError.value = errorMessage(err.code, err.params)
74	      error.value = null
75	    } else if (field) {
76	      briefError.value = fieldMessage(field.code, field.params)
77	      error.value = null
78	    } else {
79	      error.value = err
80	    }
81	  } finally {
82	    sending.value = false
83	  }
84	}
85	</script>
86	
87	<template>
88	  <main class="page narrow">
89	    <RouterLink
90	      to="/"
91	      class="crumb"
92	    >
93	      ← Kampanyalar
94	    </RouterLink>
95	    <h1>Yeni kampanya</h1>
96	    <form
97	      class="form"
98	      @submit.prevent="submit"
99	    >
100	      <BriefEditor
101	        v-model="brief"
102	        :disabled="sending"
103	        :server-error="briefError"
104	      />
105	      <div
106	        class="examples"
107	        role="group"
108	        aria-label="Örnek brief'ler"
109	      >
110	        <span class="muted">Örnekle başlayın:</span>
```

### Araç çağrısı: Grep

```
{
 "pattern": "ErrorBanner|reload|409",
 "path": "~/Desktop/case_study_claude/web/src/components",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
web/src/components/ApprovalPanel.vue:10:import ErrorBanner from './ErrorBanner.vue'
web/src/components/ApprovalPanel.vue:19:// A 409: the campaign changed elsewhere; it is read as it is now.
web/src/components/ApprovalPanel.vue:20:async function reloadCampaign() {
web/src/components/ApprovalPanel.vue:137:      <ErrorBanner
web/src/components/ApprovalPanel.vue:139:        :reload="error?.status === 409"
web/src/components/ApprovalPanel.vue:140:        @reload="reloadCampaign"
web/src/components/ContentEditor.vue:9:import ErrorBanner from './ErrorBanner.vue'
web/src/components/ContentEditor.vue:281:      <ErrorBanner :error="error" />
web/src/components/ContentPanel.vue:9:import ErrorBanner from './ErrorBanner.vue'
web/src/components/ContentPanel.vue:199:      <ErrorBanner
web/src/components/ErrorBanner.vue:7:// reload: the campaign changed elsewhere (a 409): the way out is to load it
web/src/components/ErrorBanner.vue:9:const props = withDefaults(defineProps<{ error: ApiError | null; retry?: boolean; reload?: boolean }>(), { retry: false, reload: false })
web/src/components/ErrorBanner.vue:12:const emit = defineEmits<{ retry: []; expired: []; reload: [] }>()
web/src/components/ErrorBanner.vue:89:      v-if="reload"
web/src/components/ErrorBanner.vue:91:      data-test="reload-campaign"
web/src/components/ErrorBanner.vue:92:      @click="emit('reload')"
web/src/components/LLMCallsPanel.vue:9:import ErrorBanner from './ErrorBanner.vue'
web/src/components/LLMCallsPanel.vue:65:    <ErrorBanner
web/src/components/RecipientPreview.vue:8:import ErrorBanner from './ErrorBanner.vue'
web/src/components/RecipientPreview.vue:98:    <ErrorBanner :error="error" />
web/src/components/SchedulePanel.vue:8:import ErrorBanner from './ErrorBanner.vue'
web/src/components/SchedulePanel.vue:16:// A 409: the campaign changed elsewhere; it is read as it is now.
web/src/components/SchedulePanel.vue:17:async function reloadCampaign() {
web/src/components/SchedulePanel.vue:94:    if (error.value.status === 409) await store.refresh()
web/src/components/SchedulePanel.vue:190:    <ErrorBanner
web/src/components/SchedulePanel.vue:192:      :reload="error?.status === 409"
web/src/components/SchedulePanel.vue:193:      @reload="reloadCampaign"
web/src/components/SegmentPanel.vue:10:import ErrorBanner from './ErrorBanner.vue'
web/src/components/SegmentPanel.vue:53:// the button comes back without a page reload.
web/src/components/SegmentPanel.vue:275:      <ErrorBanner
web/src/components/SendDashboard.vue:47:// a reload starts it again.
web/src/components/SendDialog.vue:9:import ErrorBanner from './ErrorBanner.vue'
web/src/components/SendDialog.vue:47:// A 409 (changed in another tab, nobody left, a plan made meanwhile): the
web/src/components/SendDialog.vue:49:async function reloadCampaign() {
web/src/components/SendDialog.vue:106:      <ErrorBanner
web/src/components/SendDialog.vue:108:        :retry="error?.status !== 409"
web/src/components/SendDialog.vue:109:        :reload="error?.status === 409"
web/src/components/SendDialog.vue:111:        @reload="reloadCampaign"
web/src/components/SendDialog.vue:118:          :disabled="sending || error?.status === 409"
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/ErrorBanner.vue",
 "limit": 100
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import { computed, onBeforeUnmount, ref, watch } from 'vue'
3	
4	import type { ApiError } from '../api/client'
5	import { errorMessage, fieldMessageAt } from '../i18n/errors'
6	
7	// reload: the campaign changed elsewhere (a 409): the way out is to load it
8	// as it is now, not to repeat the request (audit, group 2).
9	const props = withDefaults(defineProps<{ error: ApiError | null; retry?: boolean; reload?: boolean }>(), { retry: false, reload: false })
10	// expired: the wait of a RATE_LIMITED error is over; the parent drops the
11	// error, and with it the box around this banner.
12	const emit = defineEmits<{ retry: []; expired: []; reload: [] }>()
13	
14	// RATE_LIMITED carries the wait in seconds (R36g). It is counted down on the
15	// screen, and the message goes away when the wait is over: a fixed "4 sn
16	// sonra" would soon be untrue. No retry is offered meanwhile; it would only be
17	// refused again.
18	const left = ref<number | null>(null)
19	const first = ref<number | null>(null)
20	let tick: ReturnType<typeof setInterval> | undefined
21	function stop() {
22	  if (tick !== undefined) clearInterval(tick)
23	  tick = undefined
24	}
25	watch(
26	  () => props.error,
27	  (e) => {
28	    stop()
29	    const wait = e?.code === 'RATE_LIMITED' ? Number(e.params.retry_after) : NaN
30	    left.value = Number.isFinite(wait) && wait > 0 ? Math.ceil(wait) : null
31	    first.value = left.value
32	    if (left.value === null) return
33	    tick = setInterval(() => {
34	      if (left.value !== null && left.value > 0) left.value -= 1
35	      if (left.value === 0) {
36	        stop()
37	        emit('expired')
38	      }
39	    }, 1000)
40	  },
41	  { immediate: true },
42	)
43	onBeforeUnmount(stop)
44	
45	const counting = computed(() => left.value !== null)
46	const shown = computed(() => props.error !== null && left.value !== 0)
47	const textWith = (wait: number | null) => {
48	  if (!props.error) return ''
49	  const params = wait === null ? props.error.params : { ...props.error.params, retry_after: wait }
50	  return errorMessage(props.error.code, params)
51	}
52	const message = computed(() => textWith(left.value))
53	// What a screen reader reads: the alert as it first appeared. The ticking
54	// seconds are only shown; an alert whose text changes is read again.
55	const spoken = computed(() => textWith(first.value))
56	</script>
57	
58	<template>
59	  <div
60	    v-if="error && shown"
61	    class="error"
62	    role="alert"
63	    data-test="error"
64	  >
65	    <p v-if="counting">
66	      <span class="visually-hidden">{{ spoken }}</span>
67	      <span aria-hidden="true">{{ message }}</span>
68	    </p>
69	    <p v-else>
70	      {{ message }}
71	    </p>
72	    <ul v-if="error.errors.length">
73	      <li
74	        v-for="(f, i) in error.errors"
75	        :key="i"
76	      >
77	        {{ fieldMessageAt(f.path, f.code, f.params) }}
78	      </li>
79	    </ul>
80	    <button
81	      v-if="retry && !counting"
82	      type="button"
83	      data-test="retry"
84	      @click="emit('retry')"
85	    >
86	      Tekrar dene
87	    </button>
88	    <button
89	      v-if="reload"
90	      type="button"
91	      data-test="reload-campaign"
92	      @click="emit('reload')"
93	    >
94	      Güncel hâlini yükle
95	    </button>
96	  </div>
97	</template>
98	
99	<style scoped>
100	.error {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/ContentEditor.vue",
 "offset": 160,
 "limit": 135
}
```

#### Araç sonucu

```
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
```

### Araç çağrısı: SubagentHandback

```
{
 "message": "Kapsam: Faz 5 kapanış incelemesi (dev/faz-5, 7ebdeb5). Görev mesajındaki 178 dosya listesi esas alındı. Etkileşim yolları ve yedi madde için yaklaşık 45 kod dosyası satır satır okundu; geri kalanlarda Grep taraması yapıldı. Test dosyalarına kural 7 için örnekleyerek ve desen aramasıyla bakıldı. Plan kaydını göremedim. \"Bilinen\" işaretini yalnızca DECISIONS.md'deki açık maddelere (D31 \"Kod incelemesi\", D27) dayanarak verdim; plan kaydında başka bilerek açık bırakılmış bulgu varsa aşağıdaki \"yeni\" maddelerden bazıları da bilinen olabilir.\n\nKritik ve yüksek bulgu yok.\n\n| # | Önem | Kural | Dosya:satır | Bulgu |\n|---|---|---|---|---|\n| 1 | orta | 4 (R33, D13) | web/src/stores/campaign.ts:327, 344 | Planla ve iptal sürümü artırmıyor. Yanıtı kaybolan bir isteğin Idempotency-Key'i kalıyor ve aynı plan anı yeniden seçilince eski anahtarla tekrar gidiyor. Sunucu eski yanıtı tekrar dönüyor, işlem sessizce yapılmıyor. |\n| 2 | orta | 4 (D13, D31) | web/src/components/ContentEditor.vue:140-156, 281 | İçerik kaydı 409 alınca \"Güncel hâlini yükle\" yolu yok. Kaydet her seferinde aynı eski sürümle gidip yine 409 alıyor. Tek çıkış sayfadan ayrılmak, bu da kaydedilmemiş metni kaybettiriyor. |\n| 3 | orta | 4 (R13, D31) | web/src/components/SendDialog.vue:118; web/src/components/SchedulePanel.vue:174 (ApprovalPanel.vue:196) | Gönder diyaloğu ya da plan formu açıldıktan sonra içerik düzenlenirse \"Gönderimi başlat\" ve \"Planla\" düğmeleri `contentDirty`'ye bakmadan açık kalıyor. |\n| 4 | düşük | 6 (R36e, D31) | backend/internal/api/gate.go:57, 153-161 | api'nin istek kapısı panik değerini serbest metin olarak logluyor (`stringify`). D31 ise panik değerinin yalnızca türüyle yazılmasını istiyor (`logx.PanicValue`). |\n| 5 | düşük | D28 (kapsam dışı madde) | web/src/components/SchedulePanel.vue:48-53; web/src/i18n/tr.ts:44-57 | Formun en erken anı dakikaya kırpılıyor. Gösterilen en erken an seçilince sunucu `SEND_AT_IN_PAST` döndürüyor. |\n| 6 | düşük | (takılma; listede değil) | backend/internal/api/ratelimit.go:115-129 | DNS hata verirken `ProxyTrust` her LLM isteğinde mutex tutarak 1 sn'lik bir arama yapıyor; LLM istekleri sıraya giriyor. |\n| B1 | bilinen (D31 #10) | 5 | backend/internal/campaign/backoff.go:53-73 | İptal edilen ya da hiç başarılı olmayan kampanyanın geri çekilme kaydı haritadan silinmiyor. |\n| B2 | bilinen (D31 #14) | 7 | backend/internal/dispatch/hardening_test.go:29-33 | Sabit `time.Sleep(time.Second)` ve gevşek üst sınır (≤ 25). |\n| B3 | bilinen (D31 #7, #8) | 7 | backend/internal/campaign/backoff.go; backend/internal/dispatch/dispatcher.go:329, 421 | Katlanma ve tavan, Prepare ve Apply zaman sınırı ile onay ve plan panellerindeki 409 için test yok. Gönderim ve sonuçlandırma goroutine'lerinin paniği için kanca yok. |\n\n**#1, web/src/stores/campaign.ts:324-353**\n- **Sorun:** Anahtar `schedule:<id>:<version>:<sendAt>` ve `unschedule:<id>:<version>:<sendAt>` ile tutuluyor ve yalnızca başarıda siliniyor (`actionKeys.delete`). Plan ve iptal kampanya sürümünü değiştirmiyor (D28), bu yüzden aynı üçlü aynı sekmede tekrar oluşabiliyor.\n- **Senaryo:**\n  1. 14:00 planının iptal yanıtı kayboluyor (ağ kesintisi ya da api yeniden başlatması). Sunucuda iptal commit olmuş, anahtar K1 istemcide kalıyor.\n  2. Kullanıcı listeye gidip geri dönüyor (Pinia store yaşıyor), kampanyayı onaylı görüyor ve yine 14:00'e planlıyor (yeni anahtar).\n  3. \"Planı iptal et\"e basınca istek K1 ve aynı gövdeyle gidiyor. `withReplay` ilk saklı yanıtı (`approved`) `Idempotent-Replayed: true` ile dönüyor ve hiçbir şey değişmiyor.\n  4. `settleAnswer` kampanyayı yeniden okuyor ve plan hâlâ görünüyor. Her yeni tıklama aynı anahtarla aynı sonucu alıyor. Sekme yenilenmezse plan 14:00'te gönderilir.\n- Aynısı planlama yönünde de oluyor: o anda planlamak sessizce hiçbir şey yapmıyor.\n- **İlgili:** R33a, R39b, D13, D28, D31 grup 3. Bu yolu sınayan test yok.\n- **Düzeltme yönü:** Kampanya durumu değişince ya da saklı yanıt tekrar dönünce o eylemin anahtarını unutun; ya da anahtarı istemcinin gördüğü plan durumuna bağlayın.\n\n**#2, web/src/components/ContentEditor.vue:140-156, 281**\n- **Sorun:** `save()` `store.putContent` ile `detail.version`'ı gönderiyor. 409 (`VERSION_CONFLICT`) yalnızca `<ErrorBanner :error=\"error\" />` ile gösteriliyor; `reload` yok, store'u yenileyen başka bir yol da yok.\n- **Senaryo:**\n  1. Kullanıcı A sekmesinde metni düzenliyor.\n  2. B sekmesinde brief kaydediliyor ve sürüm artıyor.\n  3. A'da Kaydet 409 alıyor. Sonraki her Kaydet aynı eski sürümle gidip yine 409 alıyor.\n  4. Kullanıcının elindeki tek yol sayfadan çıkmak. Çıkışta onay soruluyor ve geri dönünce düzenleyici yeniden kuruluyor; metin kayboluyor.\n- Yalnızca brief değiştiyse, kampanyayı yenilemek düzenleyiciyi korurdu: anahtar `saved.id`, ContentPanel.vue:236. Kaydet o zaman güncel sürümle geçerdi.\n- **İlgili:** D31'in \"Kullanıcı veri kaybı\" grubu ve 409'da \"Güncel hâlini yükle\" kuralı. Bu kural onay, gönder, plan ve brief için uygulanmış, içerik kaydı için uygulanmamış. Test yok.\n- **Düzeltme yönü:** İçerik kaydının 409'unda da `store.refresh()` sunun. İçerik sürümü değişmediyse taslağı koruyun.\n\n**#3, web/src/components/SendDialog.vue:118 ve SchedulePanel.vue:174**\n- **Sorun:** Açma düğmeleri `contentDirty`'yi dikkate alıyor: ApprovalPanel.vue:194'te `busy || contentDirty`, SchedulePanel.vue:134'te `store.contentDirty`. Açık diyalog ve formun onay düğmeleri ise yalnızca `sending` ya da `saving`'e ve 409'a bakıyor. `SchedulePanel`'e `busy` olarak `contentDirty` hiç geçmiyor (ApprovalPanel.vue:196).\n- **Senaryo:**\n  1. Onaylı kampanyada \"Şimdi gönder\" ya da \"İleri bir zamana planla\" açılıyor.\n  2. Kullanıcı içerik düzenleyicisinde metni değiştiriyor; `approved` durumunda düzenleyici kilitli değil.\n  3. \"Gönderimi başlat\" ya da \"Planla\" hâlâ tıklanabiliyor ve onaylanan eski metin gidiyor.\n- ApprovalPanel.vue:182-183'teki yorum tersini söylüyor: \"the send waits\".\n- Planlama yolunda ek bir sonuç var. Kampanya `scheduled` olunca düzenleyici kilitleniyor ama `contentDirty` true kalıyor. Plan boyunca her çıkış \"kaydedilmemiş değişiklik\" uyarısı veriyor ve kaydetmenin yolu yok.\n- **İlgili:** R13, R8d, D31 (\"içerik yazarken gönder ve planla kapalı\").\n- **Düzeltme yönü:** Onay düğmelerine de `contentDirty`'yi ekleyin ve `SchedulePanel`'in `busy` değerine dahil edin.\n\n**#4, backend/internal/api/gate.go:57**\n- **Sorun:** `textx.Truncate(stringify(p), 300)` bir `error` ya da `string` paniğinin metnini olduğu gibi logluyor. Worker tarafında D31'in kararı ve `logx.PanicValue` serbest metni kişisel veri taşıyabileceği için yalnızca türüyle yazıyor. Değer `\"panic\"` anahtarıyla loglandığından logx maskelemesi de devreye girmiyor.\n- **Senaryo:** Bir handler'da `panic(fmt.Errorf(\"... %s\", address))` olursa adres loga düşer. Şu an böyle bir panik bulunmadığı için olası bir bulgu.\n- **İlgili:** R36e, D31 \"Bedel\".\n- **Düzeltme yönü:** api kapısında da `logx.PanicValue` kullanın.\n\n**#5, web/src/components/SchedulePanel.vue:48-53**\n- **Sorun:** `min = istanbulInputValue(now+60s)` dakikaya kırpılıyor. `fromIstanbulInput` saniyeyi `:00` yapıyor.\n- **Senaryo:** Saat 14:00:30'da form en erken 14:01'e izin veriyor. Bu an 60 sn'den yakın olduğu için sunucu 422 `SEND_AT_IN_PAST` döndürüyor; formun kendi sınırı reddedilen bir değer önermiş oluyor.\n- **İlgili:** D28 \"Zaman\".\n- **Düzeltme yönü:** En erken anı bir sonraki tam dakikaya yuvarlayın.\n\n**#6, backend/internal/api/ratelimit.go:115-129**\n- **Sorun:** Arama başarısız olursa `fetched` güncellenmiyor. Bundan sonraki her LLM isteği mutex'i tutarak en fazla 1 sn'lik yeni bir arama yapıyor.\n- **Senaryo:** DNS sorunu sırasında LLM istekleri birbirini bekliyor.\n- **Düzeltme yönü:** Başarısız aramayı da kısa süreliğine önbelleğe alın ya da aramayı kilidin dışında yapın.\n\n**Kural bazında durum**\n1. **Rune ile sayım: temiz.**\n   - Backend'de `content/message.go`, `sets.go`, `facts.go` (rune dizini), `approve.go` (not uzunluğu) ve `campaign/content.go` (`render`) `textx.Len` kullanıyor.\n   - Arayüzde `text/title.ts` rune dizisiyle kesiyor; `CharCounter`, `ContentEditor` ve `ApprovalPanel` `countRunes` kullanıyor. Diğer `.length` kullanımları dizi ya da UTF-16 imleç konumları için.\n2. **Parametreli SQL: temiz.**\n   - Bakılanlar: `segment/compile.go` (bayat kural `FALSE`, değerler `b.Arg`) ve `dispatch/enqueue.go`.\n   - `Freeze`'de birleştirilen parçalar beyaz listedeki sabitler. A/B md5 hash'inin girdisi `$1::uuid::text`.\n   - `campaign/repo.go`: `update` sütun adlarını sabitlerden alıyor, `list`'te `status` bağlı.\n   - `content_repo.go`, `prepare.go`, `live.go` ve `scripts/send-check.sh` (psql değişkeni) da temiz.\n3. **LLM çıktısı ve escape: temiz.**\n   - `content.ValidateSet` ile `CheckSet` her seti kendi diliyle doğruluyor; `PutContent` aynı doğrulayıcıdan geçiyor ve kullanılmayan seti reddediyor.\n   - `v-html`, `innerHTML` ya da LLM'den gelen `:href` yok.\n   - `ContentStep` envelope'unda alıcı verisi yok; yalnızca en uzun uzunluklar gidiyor (R30d).\n   - `llm-calls` ham çıktıyı metin olarak gösteriyor.\n4. **Idempotency ve sürüm: bulgu var (#1, #2, #3).**\n   - Sunucu tarafı sağlam:\n     - Planlama satırı `FOR UPDATE` ile kilitliyor, sürümü ve kirayı kontrol ediyor.\n     - İptal'in CAS'ı sürüm ve `send_at` üzerinden.\n     - `startScheduled` `FOR UPDATE SKIP LOCKED` ile çalışıyor; dondurma savepoint'le geri alınıyor ve durum CAS'ı aynı transaction'da.\n     - `Enqueue` `ON CONFLICT DO NOTHING` kullanıyor; mesaj kimliği deterministik.\n     - Saklı yanıt tekrar dönünce `Idempotent-Replayed` başlığı ekleniyor.\n   - Önce okuyup sonra yazan yarış bulamadım. `PutContent` kampanyayı transaction dışında okuyor ama sürüm CAS'ı bunu koruyor.\n5. **Retry-After ve backoff: temiz (bilinen B1 dışında).**\n   - `provider/client.go` Retry-After'ı yanıtın `Date` başlığına göre okuyor (saniye ve HTTP tarihi biçimi).\n   - `Decide` backoff ile Retry-After'ın büyüğünü alıyor ve 5 dk sınırını uyguluyor.\n   - Sonuç yazımı `clock.app_now()` kullanıyor.\n   - `campaign.Backoff` ve `clientLimiter`'daki `time.Now` D31 ve R36g'de belgelenmiş istisnalar. `dbClock` örnekler arasında saat sıçramasını algılıyor.\n6. **Loglarda kişisel veri: bulgu var (#4, olası).**\n   - Worker ve dispatch logları yalnızca kanal, `campaign_id` ve `message_id` taşıyor; panikler `PanicValue` ile yazılıyor.\n   - pg hata metinlerinde (`PgError.Error()`) satır verisi yok.\n   - HTTP hata zarfı `INTERNAL` ayrıntı vermiyor.\n7. **Testler: bulgu var (bilinen B2 ve B3; yeni: #1, #2 ve #3'ün testi yok).**\n   - Koşulsuz `t.Skip`, `.only` ya da `.skip` yok. `policy/docs_test.go`'daki Skip'ler koşullu.\n   - `schedule_test.go`'daki yarış testleri (8 eşzamanlı başlatma; iptal ile başlamanın 6 turu) ve `worker/languages_test.go`'daki A/B testi kolu koddan bağımsız SQL'le hesaplıyor ve B metninin B koluna gittiğini doğruluyor. İkisi de davranışı sınıyor.\n   - `TestAHangingReservationIsGivenUp` zaman sınırı olmasa kırmızı kalırdı.\n   - `seed/generate.go` değişmiş ama altın digest ve `seed.Version` değişmemiş; test dosyası fazın değişen listesinde yok, yani üretici çıktısı değişmemiş görünüyor.\n\n**Doğrulanamayanlar**\n- #1'in gerçek tarayıcıda yeniden üretilmesi: Pinia store'unun rotalar arası ömrü ve idempotency kaydının 24 saatlik süresi çalışma zamanında doğrulanmalı.\n- `dbClock`'un sıçrama algılamasının Mac'in uyku senaryosunda (D24 gözlemi) gerçekten devreye girdiği.\n- `seed/generate.go`'daki değişikliğin içeriği: diff göremiyorum. Altın digest değişmediği için çıktının aynı kaldığını varsaydım; `make test` bunu doğrular.\n- Plan kaydındaki açık bulgular: göremediğim için yeni bulguların bir kısmı orada zaten kayıtlı olabilir."
}
```

#### Araç sonucu

```
{"success":true,"message":"Report delivered to your caller."}
```
