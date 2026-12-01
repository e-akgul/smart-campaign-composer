# Ajan 47: code-reviewer — Review audit fix changes

Başlangıç 2026-12-01 14:00:26 · model claude-opus-5-5 · ana oturumdaki çağrı `toolu_01JCKexPvLYTQ2QVPsTTpzKM`

## Görev · 2026-12-01 14:00:26

Review the uncommitted changes on branch dev/faz-5 of this repo (~/Desktop/case_study_claude). They fix findings of a flow audit (robustness, races, user data loss, live status). You cannot run commands; read the files. Since you cannot see a diff, compare against what the surrounding code and tests imply; focus on the changed regions described below.

Changed files and what each change is meant to do:

Group 1 (hangs and crashes):
- backend/internal/worker/run.go: `every(...)` loop wrapper recovers a panic per tick (`guard`), logs it with the stack; expansion and scheduled-start loops use `campaign.ExpandWith` / `campaign.StartDueWith` with a per-loop `campaign.NewBackoff()`.
- backend/internal/campaign/backoff.go (new): per-campaign exponential backoff (1 s doubling, cap 5 min), nil-safe; `waiting()` never returns nil.
- backend/internal/campaign/expand.go: `ExpandWith` skips campaigns in backoff; `Expand` = `ExpandWith(ctx, db, nil)`.
- backend/internal/campaign/schedule.go: `StartDueWith` excludes campaigns in backoff (`id <> ALL($2::uuid[])`), `FOR UPDATE SKIP LOCKED` in startScheduled.
- backend/internal/segment/compile.go (`fragment`): a stale/invalid rule (unknown field, empty values, bad op, nil count value/window) compiles to `FALSE` (selects nobody) instead of panicking or selecting everyone.
- backend/internal/dispatch/dispatcher.go: per-round panic recovery (`safeRound`), DB timeouts (`Config.DBTimeout`, default 10 s) around Prepare/Reserve and each Apply try; a failed Prepare/Reserve releases the batch and waits for the poll instead of spinning.
- backend/internal/dispatch/prepare.go: a render/encode/body error fails only that message (limitIDs), not the whole batch.
- Tests: backend/internal/dispatch/hardening_test.go, backend/internal/segment/segment_test.go (TestAStaleRuleSelectsNobody), backend/internal/api/schedule_test.go (TestFailingPlansDoNotStarveTheOthers), backend/internal/worker/every_test.go.

Group 2 (user data loss, wrong campaign):
- web/src/stores/campaign.ts: load() clears detail when the id changes; segment error kept in store per campaign; `briefChangedAfterAudience` flag; generatingSince.
- web/src/components/SegmentPanel.vue, ContentPanel.vue (regenerate disabled with unsaved edits), ErrorBanner.vue (reload button), SendDialog.vue / ApprovalPanel.vue / SchedulePanel.vue (on 409 offer reload, not retry), web/src/views/CampaignView.vue (leave-with-unsaved-edits confirm via router.beforeEach registered on mount, beforeunload, buttons disabled while a write runs).
- Tests: web/src/__tests__/audit.spec.ts.

Group 3 (live status and shutdown):
- backend/internal/live/live.go: on a DB read error the hub publishes the last snapshot once with `Stale: true`; the next good read clears it (`publish` helper).
- backend/internal/api/campaigns.go: generateSegment uses `httpx.StreamContext(r)` so a server shutdown cancels the model call; maps that cancel to 503 UNAVAILABLE; replayed idempotent answers (withReplay and create) carry header `Idempotent-Replayed: true` (`replayed()` copies the header map).
- web/src/api/client.ts: `ApiResponse.replayed`; web/src/stores/campaign.ts `settleAnswer`: approve/schedule/unschedule re-read the campaign on a replayed answer instead of applying the stored body.
- web/src/components/SendDashboard.vue: stale snapshot → connection text "Sayılar şu an güncellenemiyor…", rates shown as "—", not added to the rate history; the EventSource is closed after a finished (completed / completed_with_failures) non-stale snapshot. web/src/api/types.ts `Snapshot.stale`.
- Tests: backend/internal/live/live_test.go, backend/internal/api/content_test.go (TestShutdownEndsTheAudienceGeneration), backend/internal/api/schedule_test.go (replay header), web/src/__tests__/send-flow.spec.ts.

Use the project's seven-point checklist, and also look for: new races or deadlocks (e.g. live.Hub lock usage, Backoff map), goroutine/memory leaks, error paths that now swallow errors, lease/token handling on cancel, a deliberate behaviour broken (D13 replay byte-for-byte body, D8 state machine CAS, R14a send not growing with the audience, rate limiting), weakened tests, UI states that could mislead the user. Report findings by severity with file:line, each with a concrete failure scenario. Do not modify files.

## Görev · 2026-12-01 14:00:26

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
 "file_path": "~/Desktop/case_study_claude/backend/internal/worker/run.go"
}
```

#### Araç sonucu

```
1	package worker
2	
3	import (
4		"context"
5		"fmt"
6		"log/slog"
7		"runtime/debug"
8		"sync"
9		"time"
10	
11		"scc/internal/campaign"
12		"scc/internal/dispatch"
13		"scc/internal/idem"
14	)
15	
16	// Run expands, sends, finalizes and sweeps until ctx ends, then drains: the
17	// dispatcher gives back what waits for a slot and lets the requests in
18	// flight finish (R35a).
19	func Run(ctx context.Context, d Deps) error {
20		results := d.Results
21		if results == nil {
22			results = d.DB
23		}
24		expandEvery, finalizeEvery, sweepEvery := d.ExpandEvery, d.FinalizeEvery, d.SweepEvery
25		if expandEvery <= 0 {
26			expandEvery = 200 * time.Millisecond
27		}
28		if finalizeEvery <= 0 {
29			finalizeEvery = time.Second
30		}
31		if sweepEvery <= 0 {
32			sweepEvery = time.Minute
33		}
34		disp := dispatch.New(dispatch.Deps{Log: d.Log, Control: d.DB, Results: results, Provider: d.Provider, Config: d.Dispatch, Metrics: d.Send})
35		// A campaign whose expansion or planned start keeps failing waits
36		// longer each time instead of being tried every tick (audit, group 1).
37		expandBackoff, planBackoff := campaign.NewBackoff(), campaign.NewBackoff()
38		var wg sync.WaitGroup
39		wg.Add(4)
40		go func() {
41			defer wg.Done()
42			_ = disp.Run(ctx)
43		}()
44		go func() {
45			defer wg.Done()
46			every(ctx, d.Log, "expand", expandEvery, func() {
47				done, err := campaign.ExpandWith(ctx, results, expandBackoff)
48				if err != nil && ctx.Err() == nil {
49					d.Log.Error("expansion failed", "error", err.Error())
50				}
51				for _, id := range done {
52					d.Log.Info("campaign expanded", "campaign_id", id)
53				}
54			})
55		}()
56		go func() {
57			defer wg.Done()
58			every(ctx, d.Log, "finalize", finalizeEvery, func() {
59				// D28: a scheduled campaign whose moment has come starts here,
60				// also one whose moment passed while nothing ran.
61				// One plan that fails does not hold back the others; the error
62				// names each campaign that did not start.
63				n, err := campaign.StartDueWith(ctx, d.DB, planBackoff)
64				if err != nil && ctx.Err() == nil {
65					d.Log.Error("starting scheduled campaigns failed", "error", err.Error())
66				}
67				if n > 0 {
68					d.Log.Info("scheduled campaigns started", "count", n)
69				}
70				done, err := campaign.Finalize(ctx, d.DB)
71				if err != nil && ctx.Err() == nil {
72					d.Log.Error("finalize failed", "error", err.Error())
73				}
74				for _, id := range done {
75					d.Log.Info("campaign completed", "campaign_id", id)
76				}
77			})
78		}()
79		go func() {
80			defer wg.Done()
81			every(ctx, d.Log, "sweep", sweepEvery, func() {
82				if _, err := idem.Sweep(ctx, d.DB, 24*time.Hour); err != nil && ctx.Err() == nil {
83					d.Log.Error("idempotency sweep failed", "error", err.Error())
84				}
85			})
86		}()
87		wg.Wait()
88		return nil
89	}
90	
91	// every runs f each period until ctx ends. A panic in f is logged and the
92	// loop goes on: one bad campaign does not take the worker down.
93	func every(ctx context.Context, log *slog.Logger, name string, period time.Duration, f func()) {
94		t := time.NewTicker(period)
95		defer t.Stop()
96		for {
97			select {
98			case <-ctx.Done():
99				return
100			case <-t.C:
101				guard(log, name, f)
102			}
103		}
104	}
105	
106	func guard(log *slog.Logger, name string, f func()) {
107		defer func() {
108			if r := recover(); r != nil {
109				log.Error("worker loop panicked", "loop", name, "panic", fmt.Sprint(r), "stack", string(debug.Stack()))
110			}
111		}()
112		f()
113	}
114	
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
58	func expandOne(ctx context.Context, db Beginner, skip []string) (string, error) {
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
74			id, contentID string
75			channels      []string
76			now           time.Time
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
88		for _, ch := range channels {
89			if _, err := dispatch.Enqueue(ctx, tx, id, contentID, ch, now); err != nil {
90				return id, err
91			}
92		}
93		if _, err := tx.Exec(ctx, `UPDATE campaigns SET expanded_at = clock.app_now(), updated_at = clock.app_now()
94			WHERE id = $1 AND expanded_at IS NULL`, id); err != nil {
95			return id, err
96		}
97		if err := tx.Commit(ctx); err != nil {
98			return id, err
99		}
100		return id, nil
101	}
102	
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
156	func startScheduled(ctx context.Context, db *pgxpool.Pool, id string) (bool, error) {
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
176		freeze, err := tx.Begin(ctx) // a savepoint: undone when nobody is left
177		if err != nil {
178			return false, fmt.Errorf("savepoint: %w", err)
179		}
180		_, total, err := freezeAudiences(ctx, freeze, id, segID, channels, asOf)
181		if err != nil {
182			return false, err
183		}
184		a := StartScheduled
185		if total == 0 {
186			if err := freeze.Rollback(ctx); err != nil {
187				return false, fmt.Errorf("undo freeze: %w", err)
188			}
189			a = ScheduleFailed
190		} else if err := freeze.Commit(ctx); err != nil {
191			return false, fmt.Errorf("release savepoint: %w", err)
192		}
193		tag, err := tx.Exec(ctx, `UPDATE campaigns SET status = $3,
194			send_started_at = CASE WHEN $3 = 'sending' THEN $4::timestamptz END,
195			schedule_failure = CASE WHEN $3 = 'sending' THEN NULL ELSE 'audience_empty' END,
196			updated_at = clock.app_now()
197			WHERE id = $1 AND status = ANY($2::text[])`,
198			id, fromStates(a), string(Target(a)), asOf)
199		if err != nil {
200			return false, fmt.Errorf("%s: %w", a, err)
201		}
202		if tag.RowsAffected() != 1 {
203			return false, fmt.Errorf("%s: the locked plan was not scheduled", a)
204		}
205		if err := tx.Commit(ctx); err != nil {
206			return false, fmt.Errorf("commit: %w", err)
207		}
208		return a == StartScheduled, nil
209	}
210	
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
6		"fmt"
7		"log/slog"
8		"runtime/debug"
9		"sync"
10		"sync/atomic"
11		"time"
12	
13		"github.com/jackc/pgx/v5/pgxpool"
14	
15		"scc/internal/ids"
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
135	// leased messages expire and are taken again (D1); the channel goes on.
136	func (c *channelRun) safeRound(ctx context.Context) (ok bool) {
137		defer func() {
138			if r := recover(); r != nil {
139				c.x.d.Log.Error("channel round panicked", "channel", c.ch, "panic", fmt.Sprint(r), "stack", string(debug.Stack()))
140				ok = false
141			}
142		}()
143		return c.round(ctx)
144	}
145	
146	func (c *channelRun) dbTimeout() time.Duration {
147		if t := c.x.d.Config.DBTimeout; t > 0 {
148			return t
149		}
150		return 10 * time.Second
151	}
152	
153	// round leases, prepares and schedules one batch; false when nothing was due
154	// or a step failed (the channel then waits its poll before the next round,
155	// instead of leasing and releasing in a hot loop).
156	func (c *channelRun) round(ctx context.Context) bool {
157		x, cfg := c.x, c.x.d.Config
158		token := ids.New()
159		leasedAt := time.Now()
160		// The lease statement runs to its end even when the worker is stopping:
161		// one canceled midway may still commit, and its messages would then
162		// wait for the lease to expire and count a crash (D1). Taken during a
163		// shutdown, they go back at once.
164		lctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
165		batch, err := Lease(lctx, x.d.Control, c.ch, batchFor(cfg, c.interval), token, cfg.Lease)
166		cancel()
167		if err != nil {
168			x.d.Log.Error("lease failed", "channel", c.ch, "error", err.Error())
169			return false
170		}
171		if len(batch) == 0 {
172			return false
173		}
174		reclaimed := 0
175		for _, m := range batch {
176			if m.Reclaimed {
177				reclaimed++
178			}
179		}
180		x.d.Metrics.Reclaimed(c.ch, reclaimed)
181		if ctx.Err() != nil {
182			c.release(token, idsOf(batch))
183			return false
184		}
185		pctx, pcancel := context.WithTimeout(ctx, c.dbTimeout())
186		ready, settle, ended, err := Prepare(pctx, x.d.Control, token, batch, cfg.Render)
187		pcancel()
188		// Skips committed before a later failure are counted too.
189		for k, n := range ended {
190			x.d.Metrics.Skipped(c.ch, k[0], k[1], n)
191		}
192		if err != nil {
193			x.d.Log.Error("prepare failed", "channel", c.ch, "error", err.Error())
194			c.release(token, idsOf(batch))
195			return false
196		}
197		for _, s := range settle {
198			c.start()
199			go c.settle(ctx, token, s)
200		}
201		if len(ready) == 0 {
202			return true
203		}
204		slots, err := c.reserve(ctx, len(ready))
205		if err != nil {
206			x.d.Log.Error("reserve failed", "channel", c.ch, "error", err.Error())
207			ids := make([]string, len(ready))
208			for i, m := range ready {
209				ids[i] = m.ID
210			}
211			c.release(token, ids)
212			return false
213		}
214		// Each slot goes out at its moment on the database clock, mapped to ours:
215		// a reply that came back late does not move the batch (the first slots
216		// are then past and take new ones), so one worker's batch cannot land on
217		// another's, nor on its own previous one (D2).
218		for k, m := range ready {
219			deadline := x.clock.local(slots.Start.Add(time.Duration(k) * slots.Interval))
220			if !fits(deadline, cfg.ProviderTimeout, leasedAt.Add(m.LeaseLeft)) {
221				c.release(token, []string{m.ID})
222				continue
223			}
224			c.start()
225			go c.send(ctx, token, m, deadline, leasedAt)
226		}
227		c.lastSlot.Store(x.clock.local(slots.Start.Add(time.Duration(len(ready)-1) * slots.Interval)).UnixNano())
228		return true
229	}
230	
231	// reserve takes n slots of the channel and feeds the clock mapping with the
232	// reservation's timing.
233	func (c *channelRun) reserve(ctx context.Context, n int) (Slots, error) {
234		f := c.x.d.Config.Reserve
235		if f == nil {
236			f = Reserve
237		}
238		rctx, cancel := context.WithTimeout(ctx, c.dbTimeout())
239		defer cancel()
240		s, err := f(rctx, c.x.d.Control, c.ch, n, c.interval, slotLead)
241		if err == nil {
242			c.x.clock.observe(s.Sent, s.Received, s.At)
243		}
244		return s, err
245	}
246	
247	// paced reports whether this worker may send on the channel now and, if
248	// so, books the moment (a local GCRA): its theoretical next send moves on by
249	// one interval with every send, and a send may leave from the late
250	// tolerance before it, so the tolerance never adds up. It is a second guard
251	// next to the clock mapping: should the mapping be wrong for a moment (its
252	// first sample came over a slow reply), this worker's own sends still stay
253	// apart. A send that comes too soon takes a new slot, like a late one (D2).
254	func (c *channelRun) paced(now time.Time, tolerance time.Duration) bool {
255		c.pace.Lock()
256		defer c.pace.Unlock()
257		if now.Before(c.nextSend.Add(-tolerance)) {
258			return false
259		}
260		c.nextSend = later(c.nextSend, now).Add(c.interval)
261		return true
262	}
263	
264	func later(a, b time.Time) time.Time {
265		if a.After(b) {
266			return a
267		}
268		return b
269	}
270	
271	func (c *channelRun) start() {
272		c.outstanding.Add(1)
273		c.wg.Add(1)
274	}
275	
276	func (c *channelRun) finish() {
277		c.outstanding.Add(-1)
278		c.wg.Done()
279	}
280	
281	// send waits for the message's slot, sends it and records the result. A
282	// send that would leave later than its slot by more than the tolerance, or
283	// sooner than this worker's pace allows, takes a new slot instead of
284	// joining the next ones (D2). On shutdown a message still waiting is
285	// released as it was; one already sent finishes.
286	func (c *channelRun) send(ctx context.Context, token string, m Ready, deadline, leasedAt time.Time) {
287		defer c.finish()
288		x, cfg := c.x, c.x.d.Config
289		for tries := 0; ; tries++ {
290			// A new slot can fall after the lease too (S37).
291			if !fits(deadline, cfg.ProviderTimeout, leasedAt.Add(m.LeaseLeft)) {
292				c.release(token, []string{m.ID})
293				return
294			}
295			if !wait(ctx, time.Until(deadline)) {
296				c.release(token, []string{m.ID})
297				return
298			}
299			select {
300			case c.senders <- struct{}{}:
301			case <-ctx.Done():
302				c.release(token, []string{m.ID})
303				return
304			}
305			if time.Since(deadline) <= cfg.LateTolerance && c.paced(time.Now(), cfg.LateTolerance) {
306				break
307			}
308			<-c.senders
309			if tries >= 3 {
310				c.release(token, []string{m.ID})
311				return
312			}
313			s, err := c.reserve(ctx, 1)
314			if err != nil {
315				c.release(token, []string{m.ID})
316				return
317			}
318			x.d.Metrics.SlotMiss(c.ch)
319			deadline = x.clock.local(s.Start)
320		}
321		// From here the attempt is real: it finishes and is recorded even if
322		// the worker is shutting down.
323		sctx := context.WithoutCancel(ctx)
324		start := time.Now()
325		res := x.d.Provider.Send(sctx, c.ch, m.ID, m.Payload)
326		<-c.senders
327		o := Classify(res)
328		since := time.Since(start)
329		sinceFirst := since
330		if m.SinceFirst != nil {
331			sinceFirst = *m.SinceFirst + time.Since(leasedAt)
332		}
333		st := State{ID: m.ID, Attempts: m.Attempts + 1, Ambiguous: m.Ambiguous, CrashCount: m.CrashCount, SinceFirst: sinceFirst}
334		step := Decide(st, o, cfg)
335		f := Finish{
336			ID: m.ID, CampaignID: m.CampaignID, Token: token, Attempted: true, Ambiguous: o.Class == ClassRetryAmbiguous,
337			Started: cmp.Or(res.Sent, start), Latency: res.Latency, HTTPStatus: o.HTTPStatus, ProviderCode: o.Code, LastError: o.Detail,
338		}
339		switch o.Class {
340		case ClassSent:
341			f.Outcome = "accepted"
342			if o.Replayed {
343				f.Outcome = "replayed"
344			}
345		case ClassRejected:
346			f.Outcome = "rejected"
347		case ClassPayloadMismatch:
348			f.Outcome = "payload_mismatch"
349		case ClassRetryAmbiguous:
350			f.Outcome = "ambiguous"
351		default:
352			f.Outcome = "retryable"
353		}
354		switch step.Kind {
355		case StepDone:
356			switch o.Class {
357			case ClassSent:
358				f.Status, f.ProviderID, f.LastError = Sent, o.ProviderID, ""
359			case ClassPayloadMismatch:
360				f.Status, f.Reason = Failed, "payload_mismatch"
361			default:
362				f.Status, f.Reason = Failed, "rejected"
363			}
364		case StepRetry:
365			f.Status, f.Delay = Retry, step.Delay
366		case StepGiveUp:
367			f.Status, f.Reason = Failed, "exhausted"
368		case StepResolve:
369			f.Status, f.Reason, f.ProviderID = Resolve(sctx, x.d.Provider, m.ID, "")
370		}
371		c.write(sctx, f, leasedAt.Add(m.LeaseLeft))
372	}
373	
374	// settle ends a message without sending it again: it crashed too often
375	// (S38), or its recipient withdrew after an ambiguous attempt (D4). The
376	// provider's record of its key decides.
377	func (c *channelRun) settle(ctx context.Context, token string, s Settle) {
378		defer c.finish()
379		sctx := context.WithoutCancel(ctx)
380		status, reason, id := Resolve(sctx, c.x.d.Provider, s.ID, s.Skip)
381		why := "crashed too often"
382		if s.Skip != "" {
383			why = "withdrawn after an ambiguous attempt"
384		}
385		c.write(sctx, Finish{ID: s.ID, CampaignID: s.CampaignID, Token: token, Status: status, Reason: reason, ProviderID: id, Ambiguous: true,
386			LastError: why}, time.Now().Add(s.LeaseLeft))
387	}
388	
389	// fits reports whether a request leaving at slot can finish, be followed by
390	// a status query when it was the last ambiguous attempt (D4), and have its
391	// result written while the lease lasts (S37); a slot that does not fit is
392	// given back for a later batch.
393	func fits(slot time.Time, timeout time.Duration, leaseEnd time.Time) bool {
394		return !slot.Add(2*timeout + time.Second).After(leaseEnd)
395	}
396	
397	// batchFor is the number of messages to lease at once: the configured batch,
398	// but never more than the slots one lease can use (S37, R15d). At a low rate
399	// a full batch would reserve slots it then has to give back.
400	func batchFor(cfg Config, interval time.Duration) int {
401		room := cfg.Lease - 2*cfg.ProviderTimeout - time.Second - cfg.Lead
402		n := 1
403		if interval > 0 && room > 0 {
404			n = int(room / interval)
405		}
406		return max(1, min(cfg.Batch, n))
407	}
408	
409	// write applies a result, retrying a database failure until the lease ends
410	// (R35e); after that the lease expires and the message is taken again.
411	func (c *channelRun) write(ctx context.Context, f Finish, until time.Time) {
412		retried := false
413		for {
414			// One try at a time is bounded: a write that hangs is tried again
415			// until the lease ends, not waited for forever.
416			actx, cancel := context.WithTimeout(ctx, min(c.dbTimeout(), max(time.Until(until), time.Second)))
417			ok, err := Apply(actx, c.x.d.Results, f)
418			cancel()
419			if err == nil {
420				// After a failed try the write may have committed with its answer
421				// lost: then the row already holds this result.
422				if !ok && retried {
423					ok = c.alreadyWritten(ctx, f)
424				}
425				if ok {
426					c.x.d.Metrics.Recorded(metrics.Result{
427						Channel: c.ch, Attempted: f.Attempted, Outcome: f.Outcome, HTTPStatus: f.HTTPStatus,
428						Latency: f.Latency, Status: string(f.Status), Reason: f.Reason,
429					})
430				} else {
431					c.x.d.Log.Warn("result dropped: the lease was lost", "channel", c.ch, "campaign_id", f.CampaignID, "message_id", f.ID)
432				}
433				return
434			}
435			if time.Now().After(until) {
436				c.x.d.Log.Error("result not written", "channel", c.ch, "campaign_id", f.CampaignID, "message_id", f.ID, "error", err.Error())
437				return
438			}
439			retried = true
440			t := time.NewTimer(100 * time.Millisecond)
441			<-t.C
442		}
443	}
444	
445	// alreadyWritten reports whether a message holds the result f, written by an
446	// earlier try whose answer was lost: no lease, f's status and attempt count.
447	func (c *channelRun) alreadyWritten(ctx context.Context, f Finish) bool {
448		var ok bool
449		err := c.x.d.Results.QueryRow(ctx, `SELECT lease_token IS NULL AND status = $2
450			AND (NOT $3 OR EXISTS (SELECT 1 FROM send_attempts a WHERE a.message_id = m.id AND a.attempt = m.attempts))
451			FROM messages m WHERE id = $1::uuid`, f.ID, string(f.Status), f.Attempted).Scan(&ok)
452		return err == nil && ok
453	}
454	
455	// release gives messages back with a short context of its own: it also runs
456	// while the worker shuts down.
457	func (c *channelRun) release(token string, ids []string) {
458		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
459		defer cancel()
460		if err := Release(ctx, c.x.d.Control, token, ids); err != nil {
461			c.x.d.Log.Error("release failed", "channel", c.ch, "error", err.Error())
462		}
463	}
464	
465	func idsOf(ms []Leased) []string {
466		out := make([]string, len(ms))
467		for i, m := range ms {
468			out[i] = m.ID
469		}
470		return out
471	}
472	
473	// wait sleeps for d; false when ctx ended first.
474	func wait(ctx context.Context, d time.Duration) bool {
475		if d <= 0 {
476			return ctx.Err() == nil
477		}
478		t := time.NewTimer(d)
479		defer t.Stop()
480		select {
481		case <-t.C:
482			return true
483		case <-ctx.Done():
484			return false
485		}
486	}
487	
488	func sleep(ctx context.Context, d time.Duration) { wait(ctx, d) }
489	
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

### Araç çağrısı: Grep

```
{
 "pattern": "func Release|func Lease\\b|func Lease\\(",
 "path": "~/Desktop/case_study_claude/backend/internal/dispatch",
 "output_mode": "content",
 "-A": 25
}
```

#### Araç sonucu

```
backend/internal/dispatch/queue.go:58:func Lease(ctx context.Context, db DB, channel string, n int, token string, lease time.Duration) ([]Leased, error) {
backend/internal/dispatch/queue.go-59-	rows, err := db.Query(ctx, leaseSQL, channel, n, token, lease.Microseconds(), string(Target(ActLease)), sources(ActRelet))
backend/internal/dispatch/queue.go-60-	if err != nil {
backend/internal/dispatch/queue.go-61-		return nil, fmt.Errorf("lease: %w", err)
backend/internal/dispatch/queue.go-62-	}
backend/internal/dispatch/queue.go-63-	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Leased, error) {
backend/internal/dispatch/queue.go-64-		var (
backend/internal/dispatch/queue.go-65-			m     Leased
backend/internal/dispatch/queue.go-66-			since *float64
backend/internal/dispatch/queue.go-67-			left  float64
backend/internal/dispatch/queue.go-68-		)
backend/internal/dispatch/queue.go-69-		err := row.Scan(&m.ID, &m.CampaignID, &m.UserID, &m.Channel, &m.Address, &m.ContentVersionID,
backend/internal/dispatch/queue.go-70-			&m.Attempts, &m.CrashCount, &m.Ambiguous, &since, &left, &m.Rendered, &m.Reclaimed)
backend/internal/dispatch/queue.go-71-		if since != nil {
backend/internal/dispatch/queue.go-72-			d := seconds(*since)
backend/internal/dispatch/queue.go-73-			m.SinceFirst = &d
backend/internal/dispatch/queue.go-74-		}
backend/internal/dispatch/queue.go-75-		m.LeaseLeft = seconds(left)
backend/internal/dispatch/queue.go-76-		return m, err
backend/internal/dispatch/queue.go-77-	})
backend/internal/dispatch/queue.go-78-}
backend/internal/dispatch/queue.go-79-
backend/internal/dispatch/queue.go-80-// Release gives leased messages back without counting anything (D1, S20):
backend/internal/dispatch/queue.go-81-// pending when no attempt was made, retry otherwise, due now.
backend/internal/dispatch/queue.go:82:func Release(ctx context.Context, db DB, token string, ids []string) error {
backend/internal/dispatch/queue.go-83-	if len(ids) == 0 {
backend/internal/dispatch/queue.go-84-		return nil
backend/internal/dispatch/queue.go-85-	}
backend/internal/dispatch/queue.go-86-	_, err := db.Exec(ctx, `UPDATE messages
backend/internal/dispatch/queue.go-87-		SET status = CASE WHEN attempts = 0 THEN $3 ELSE $4 END, lease_token = NULL,
backend/internal/dispatch/queue.go-88-		    next_attempt_at = clock.app_now(), updated_at = clock.app_now()
backend/internal/dispatch/queue.go-89-		WHERE id = ANY($1::uuid[]) AND lease_token = $2::uuid AND status = ANY($5::text[])`,
backend/internal/dispatch/queue.go-90-		ids, token, string(Target(ActReleaseNew)), string(Target(ActReleaseRetry)), sources(ActReleaseNew))
backend/internal/dispatch/queue.go-91-	if err != nil {
backend/internal/dispatch/queue.go-92-		return fmt.Errorf("release: %w", err)
backend/internal/dispatch/queue.go-93-	}
backend/internal/dispatch/queue.go-94-	return nil
backend/internal/dispatch/queue.go-95-}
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
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/worker/every_test.go"
}
```

#### Araç sonucu

```
1	package worker
2	
3	import (
4		"context"
5		"io"
6		"log/slog"
7		"sync/atomic"
8		"testing"
9		"time"
10	)
11	
12	// Audit, group 1: a loop body that panics is logged and the loop goes on;
13	// one bad campaign does not take the whole worker down.
14	func TestALoopSurvivesAPanic(t *testing.T) {
15		ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
16		defer cancel()
17		var runs atomic.Int32
18		every(ctx, slog.New(slog.NewTextHandler(io.Discard, nil)), "test", 20*time.Millisecond, func() {
19			if runs.Add(1) == 1 {
20				panic("a broken campaign")
21			}
22		})
23		if runs.Load() < 3 {
24			t.Fatalf("the loop stopped after the panic: %d runs", runs.Load())
25		}
26	}
27	
```

### Araç çağrısı: Grep

```
{
 "pattern": "render_limit",
 "path": "~/Desktop/case_study_claude/backend",
 "glob": "*_test.go",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/content/message_test.go:14:// does not fit, the message fails with render_limit.
backend/internal/dispatch/queue_test.go:351:// render_limit and is never sent; the rest goes out within 160.
backend/internal/dispatch/queue_test.go:377:		AND reason = 'render_limit' AND rendered IS NULL AND lease_token IS NULL AND attempts = 0`, id)
backend/internal/dispatch/queue_test.go:379:		t.Fatalf("%d render_limit and %d ready of %d", failed, len(ready), len(batch))
backend/internal/dispatch/queue_test.go:381:	if len(ended) != 1 || ended[[2]string{"failed", "render_limit"}] != failed {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/dispatch/queue_test.go",
 "offset": 340,
 "limit": 60
}
```

#### Araç sonucu

```
340		}
341		if n := count(t, d, `SELECT count(*) FROM messages WHERE id = $1 AND status = 'in_flight' AND lease_token = $2::uuid`,
342			ambiguous, tokenA); n != 1 {
343			t.Fatal("the ambiguous message was ended without asking the provider")
344		}
345		if n := count(t, d, `SELECT count(*) FROM messages WHERE id = $1 AND status = 'skipped' AND reason = 'no_consent'`, plain); n != 1 {
346			t.Fatal("the plain withdrawal is not skipped")
347		}
348	}
349	
350	// Y4: a text that does not fit even with the fallback value fails as
351	// render_limit and is never sent; the rest goes out within 160.
352	func TestPrepareFailsWhatCannotFit(t *testing.T) {
353		d, id := smsCampaign(t)
354		ctx := context.Background()
355		rc := dispatch.RenderConfig{PublicBaseURL: "http://127.0.0.1:8088", UnsubscribeKey: testkit.TestUnsubscribeKey}
356		// 150 code points before the name: a name longer than 10 does not fit,
357		// nor does the fallback (18).
358		if _, err := d.Admin.Exec(ctx, `UPDATE content_versions SET sms_text = repeat('ş', 150) || '{{first_name}}'
359			WHERE id = (SELECT content_version_id FROM messages WHERE campaign_id = $1 LIMIT 1)`, id); err != nil {
360			t.Fatal(err)
361		}
362		batch, err := dispatch.Lease(ctx, d.App, "sms", 1000, tokenA, 30*time.Second)
363		if err != nil {
364			t.Fatal(err)
365		}
366		ready, _, ended, err := dispatch.Prepare(ctx, d.App, tokenA, batch, rc)
367		if err != nil {
368			t.Fatal(err)
369		}
370		for _, r := range ready {
371			var p struct{ Text string }
372			if err := json.Unmarshal(r.Payload, &p); err != nil || utf8.RuneCountInString(p.Text) > 160 {
373				t.Fatalf("%s: %d code points: %v", r.ID, utf8.RuneCountInString(p.Text), err)
374			}
375		}
376		failed := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'failed'
377			AND reason = 'render_limit' AND rendered IS NULL AND lease_token IS NULL AND attempts = 0`, id)
378		if failed == 0 || len(ready) == 0 || len(ready)+failed != len(batch) {
379			t.Fatalf("%d render_limit and %d ready of %d", failed, len(ready), len(batch))
380		}
381		if len(ended) != 1 || ended[[2]string{"failed", "render_limit"}] != failed {
382			t.Fatalf("ended %v, %d failed", ended, failed)
383		}
384		if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND char_length(vars->>'first_name') > 10
385			AND status <> 'failed'`, id); n != 0 {
386			t.Fatalf("%d messages with a name longer than 10 were not failed", n)
387		}
388	}
389	
390	// D8, R34a, R34c: every write of a message follows the transition table. A
391	// result can only take a leased message to sent, retry, failed or skipped;
392	// a lease takes pending and retry messages and expired leases only; nothing
393	// moves a finished message.
394	func TestMessageWritesFollowTheTable(t *testing.T) {
395		d, _ := smsCampaign(t)
396		ctx := context.Background()
397		batch, err := dispatch.Lease(ctx, d.App, "sms", 6, tokenA, 30*time.Second)
398		if err != nil || len(batch) != 6 {
399			t.Fatalf("lease: %d %v", len(batch), err)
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
4		"strconv"
5		"strings"
6		"time"
7	)
8	
9	// Builder collects bound parameters. SQL text only ever contains constant
10	// fragments from this file and "$n" placeholders; no value from the LLM or a
11	// person is written into SQL (D5, R3b, R36c).
12	type Builder struct {
13		args []any
14	}
15	
16	// Arg binds v and returns its placeholder.
17	func (b *Builder) Arg(v any) string {
18		b.args = append(b.args, v)
19		return "$" + strconv.Itoa(len(b.args))
20	}
21	
22	// Args returns the bound parameters in placeholder order.
23	func (b *Builder) Args() []any { return b.args }
24	
25	// Where returns the SQL condition over the users table aliased u that
26	// selects the audience of r at asOf. asOf is a parameter, so tests can pin the
27	// time; callers pass clock.app_now() (D9). Counting and enqueueing call this
28	// same function, so the number shown is the number sent (R4c).
29	func Where(b *Builder, r Rule, asOf time.Time) string {
30		// asOf is bound once, on first use: an unused parameter has no type
31		// Postgres could infer.
32		at := ""
33		clock := func() string {
34			if at == "" {
35				at = b.Arg(asOf) + "::timestamptz"
36			}
37			return at
38		}
39		parts := make([]string, 0, len(r.Conditions))
40		for _, c := range r.Conditions {
41			parts = append(parts, "("+fragment(b, c, clock)+")")
42		}
43		return strings.Join(parts, " AND ")
44	}
45	
46	// fragment is the registry's SQL for one condition. Field and operator names
47	// were validated against the registry; only their constant fragments appear.
48	//
49	// A stored rule is trusted to have been validated, but the registry can
50	// change after it was stored (a field renamed or removed) and a row can be
51	// edited by hand: a condition that does not fit is FALSE, nobody, rather
52	// than a panic in the worker or a wider audience (audit, group 1).
53	func fragment(b *Builder, c Condition, clock func() string) string {
54		f, ok := fieldByName(c.Field)
55		if !ok {
56			return "FALSE"
57		}
58		switch f.Name {
59		case "city", "language":
60			if len(c.Values) == 0 || (f.Name == "language" && c.Op != OpIn) {
61				return "FALSE"
62			}
63		default:
64			if c.Value == nil || c.WindowDays == nil {
65				return "FALSE"
66			}
67		}
68		switch f.Name {
69		case "city":
70			codes := b.Arg(c.Values) + "::text[]"
71			if c.Op == OpNotIn {
72				return "u.city_code IS NOT NULL AND NOT (u.city_code = ANY(" + codes + "))"
73			}
74			return "u.city_code = ANY(" + codes + ")"
75		case "language":
76			return "u.language = ANY(" + b.Arg(c.Values) + "::text[])"
77		}
78	
79		// Count fields: events of the registry's type within the last
80		// window_days × 24 hours (Y23), counted per user.
81		at := clock()
82		events := "FROM user_events e WHERE e.user_id = u.id AND e.type = " + b.Arg(f.EventType) +
83			" AND e.occurred_at >= " + at + " - make_interval(hours => " + b.Arg(*c.WindowDays*24) + "::int)"
84		n := *c.Value
85		switch {
86		case c.Op == OpGTE && n == 1:
87			return "EXISTS (SELECT 1 " + events + ")"
88		case (c.Op == OpEQ || c.Op == OpLTE) && n == 0:
89			return "NOT EXISTS (SELECT 1 " + events + ")"
90		}
91		cmp := ">="
92		switch c.Op {
93		case OpLTE:
94			cmp = "<="
95		case OpEQ:
96			cmp = "="
97		}
98		return "(SELECT count(*) " + events + ") " + cmp + " " + b.Arg(n)
99	}
100	
101	// Channel describes how a channel reaches a user: the consent column and the
102	// normalized address column (whitelisted constants, never input).
103	type Channel struct {
104		Name    string
105		Consent string
106		Address string
107	}
108	
109	// Channels in canonical order.
110	var Channels = []Channel{
111		{Name: "sms", Consent: "u.sms_consent", Address: "u.phone_e164"},
112		{Name: "email", Consent: "u.email_consent", Address: "u.email_norm"},
113	}
114	
115	// ChannelByName returns the whitelisted channel.
116	func ChannelByName(name string) (Channel, bool) {
117		for _, c := range Channels {
118			if c.Name == name {
119				return c, true
120			}
121		}
122		return Channel{}, false
123	}
124	
125	// Reachable is the per-channel filter every count and the frozen audience of
126	// a send add to Where: consent must be TRUE (NULL means no, R6e) and the normalized
127	// address must exist (R6a). It is not part of the rule, so a rule can never
128	// lift it (R6b, R30c).
129	func (c Channel) Reachable() string {
130		return c.Consent + " IS TRUE AND " + c.Address + " IS NOT NULL"
131	}
132	
```

### Araç çağrısı: Grep

```
{
 "pattern": "Op[A-Z][A-Za-z]* *(Op|=)|Name: *\"|EventType|Ops",
 "path": "~/Desktop/case_study_claude/backend/internal/segment/registry.go",
 "output_mode": "content"
}
```

#### Araç sonucu

```
14:	Ops       []string `json:"ops"`
15:	EventType string   `json:"-"`
20:	OpIn    = "in"
21:	OpNotIn = "not_in"
22:	OpGTE   = "gte"
23:	OpLTE   = "lte"
24:	OpEQ    = "eq"
31:	{Name: "city", Kind: KindSet, Ops: []string{OpIn, OpNotIn}},
32:	{Name: "language", Kind: KindSet, Ops: []string{OpIn}},
33:	{Name: "cart_add_count", Kind: KindCount, Ops: []string{OpGTE, OpLTE, OpEQ}, EventType: "cart_add"},
34:	{Name: "purchase_count", Kind: KindCount, Ops: []string{OpGTE, OpLTE, OpEQ}, EventType: "purchase"},
```

### Araç çağrısı: Grep

```
{
 "pattern": "TestAStaleRuleSelectsNobody",
 "path": "~/Desktop/case_study_claude/backend/internal/segment/segment_test.go",
 "output_mode": "content",
 "-A": 60
}
```

#### Araç sonucu

```
291:func TestAStaleRuleSelectsNobody(t *testing.T) {
292-	one, thirty := 1, 30
293-	for name, c := range map[string]segment.Condition{
294-		"unknown field":       {Field: "no_such_field", Op: "lte", Value: &one, WindowDays: &thirty},
295-		"unknown field eq 0":  {Field: "no_such_field", Op: "eq", Value: new(int), WindowDays: &thirty},
296-		"count without value": {Field: "purchase_count", Op: "gte", WindowDays: &thirty},
297-		"count without days":  {Field: "purchase_count", Op: "gte", Value: &one},
298-		"city without values": {Field: "city", Op: "in"},
299-	} {
300-		t.Run(name, func(t *testing.T) {
301-			b := &segment.Builder{}
302-			sql := segment.Where(b, segment.Rule{Conditions: []segment.Condition{c}}, time.Now())
303-			if !strings.Contains(sql, "FALSE") {
304-				t.Fatalf("%s compiles to %q, not to nobody", name, sql)
305-			}
306-		})
307-	}
308-}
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
194	// Hub runs one poller per watched campaign and fans its snapshots out to the
195	// subscribers (D7): N viewers cost one query per interval, not N.
196	type Hub struct {
197		db       Querier
198		interval time.Duration
199		log      *slog.Logger
200	
201		mu    sync.Mutex
202		feeds map[string]*feed
203	}
204	
205	type feed struct {
206		subs map[chan Snapshot]struct{}
207		last *Snapshot
208		key  string
209		seq  int64
210		stop context.CancelFunc
211	}
212	
213	// NewHub returns a hub polling every interval (500 ms in production).
214	func NewHub(db Querier, interval time.Duration, log *slog.Logger) *Hub {
215		return &Hub{db: db, interval: interval, log: log, feeds: map[string]*feed{}}
216	}
217	
218	// Subscribe returns a channel that receives the campaign's snapshots: the
219	// latest one at once (if known), then each change. A slow subscriber only
220	// ever misses intermediate snapshots, never the latest. Call cancel to stop.
221	func (h *Hub) Subscribe(campaignID string) (<-chan Snapshot, func()) {
222		ch := make(chan Snapshot, 1)
223		h.mu.Lock()
224		f, ok := h.feeds[campaignID]
225		if !ok {
226			ctx, stop := context.WithCancel(context.Background())
227			f = &feed{subs: map[chan Snapshot]struct{}{}, stop: stop}
228			h.feeds[campaignID] = f
229			go h.poll(ctx, campaignID, f)
230		}
231		f.subs[ch] = struct{}{}
232		if f.last != nil {
233			ch <- *f.last
234		}
235		h.mu.Unlock()
236	
237		return ch, func() {
238			h.mu.Lock()
239			defer h.mu.Unlock()
240			delete(f.subs, ch)
241			if len(f.subs) == 0 && h.feeds[campaignID] == f {
242				f.stop()
243				delete(h.feeds, campaignID)
244			}
245		}
246	}
247	
248	func (h *Hub) poll(ctx context.Context, campaignID string, f *feed) {
249		t := time.NewTicker(h.interval)
250		defer t.Stop()
251		for {
252			h.once(ctx, campaignID, f)
253			select {
254			case <-ctx.Done():
255				return
256			case <-t.C:
257			}
258		}
259	}
260	
261	func (h *Hub) once(ctx context.Context, campaignID string, f *feed) {
262		s, err := Read(ctx, h.db, campaignID)
263		if err != nil {
264			var ae *apperr.Error
265			if errors.As(err, &ae) || ctx.Err() != nil {
266				return
267			}
268			h.log.Warn("snapshot poll failed", "campaign_id", campaignID, "error", err.Error())
269			// The viewers are told once that the numbers have stopped, with the
270			// last ones read, instead of a dashboard that still says "live".
271			h.mu.Lock()
272			defer h.mu.Unlock()
273			if f.last == nil {
274				return
275			}
276			s = *f.last
277			s.Stale = true
278			h.publish(f, s)
279			return
280		}
281		h.mu.Lock()
282		defer h.mu.Unlock()
283		h.publish(f, s)
284	}
285	
286	// publish sends s to the subscribers when it differs from the last one; the
287	// caller holds h.mu.
288	func (h *Hub) publish(f *feed, s Snapshot) {
289		if k := s.key(); k != f.key {
290			f.seq++
291			s.Seq = f.seq
292			f.key = k
293			f.last = &s
294			for sub := range f.subs {
295				select { // keep only the latest snapshot in the buffer
296				case <-sub:
297				default:
298				}
299				sub <- s
300			}
301		}
302	}
303	
```

### Araç çağrısı: Grep

```
{
 "pattern": "statement_timeout|ConnectTimeout|tcp_user_timeout|keepalive",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/db/db_test.go:8:	t.Setenv("PGOPTIONS", "-c statement_timeout=1")
backend/internal/migrateseed/migrateseed.go:24:	ConnectTimeout time.Duration
backend/internal/migrateseed/migrateseed.go:45:	timeout := cfg.ConnectTimeout
```

### Araç çağrısı: Grep

```
{
 "pattern": "Stale|stale",
 "path": "~/Desktop/case_study_claude/backend/internal/live/live_test.go",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
80:// the numbers are stale, instead of a "live" dashboard that has stopped; the
82:func TestAnUnreadableDatabaseMarksTheSnapshotStale(t *testing.T) {
100:	if s := next("first"); s.Stale {
101:		t.Fatalf("first snapshot stale: %+v", s)
105:	if !s.Stale || s.Status != "draft" || s.Seq != 2 {
111:		t.Fatalf("a second stale snapshot %d", s.Seq)
115:	if s := next("recovery"); s.Stale || s.Seq != 3 {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/live/live_test.go",
 "offset": 1,
 "limit": 130
}
```

#### Araç sonucu

```
1	package live_test
2	
3	import (
4		"context"
5		"errors"
6		"io"
7		"log/slog"
8		"sync/atomic"
9		"testing"
10		"time"
11	
12		"github.com/jackc/pgx/v5"
13	
14		"scc/internal/live"
15		"scc/internal/testdb"
16	)
17	
18	func newCampaign(t *testing.T, d *testdb.DB, id string) {
19		t.Helper()
20		_, err := d.App.Exec(context.Background(),
21			`INSERT INTO campaigns (id, brief, channels, status, version) VALUES ($1, 'Örnek brief metni', '{sms,email}', 'draft', 1)`, id)
22		if err != nil {
23			t.Fatal(err)
24		}
25	}
26	
27	func TestReadAndHub(t *testing.T) {
28		d := testdb.New(t)
29		ctx := context.Background()
30		id := "11111111-2222-4333-8444-555555555555"
31		if _, err := live.Read(ctx, d.App, id); err == nil {
32			t.Fatal("unknown campaign must be an error")
33		}
34		newCampaign(t, d, id)
35		s, err := live.Read(ctx, d.App, id)
36		if err != nil || s.Status != "draft" || s.Totals.Total != 0 || s.Version != 1 {
37			t.Fatalf("snapshot %+v, %v", s, err)
38		}
39	
40		hub := live.NewHub(d.App, 20*time.Millisecond, slog.New(slog.NewTextHandler(io.Discard, nil)))
41		ch, cancel := hub.Subscribe(id)
42		defer cancel()
43		first := <-ch
44		if first.Seq != 1 || first.Status != "draft" {
45			t.Fatalf("first snapshot %+v", first)
46		}
47		// Nothing changed: no new snapshot within several poll intervals.
48		select {
49		case s := <-ch:
50			t.Fatalf("unchanged campaign produced snapshot %d", s.Seq)
51		case <-time.After(150 * time.Millisecond):
52		}
53		if _, err := d.App.Exec(ctx, `UPDATE campaigns SET version = 2 WHERE id = $1`, id); err != nil {
54			t.Fatal(err)
55		}
56		select {
57		case s := <-ch:
58			if s.Seq != 2 || s.Version != 2 {
59				t.Fatalf("change snapshot %+v", s)
60			}
61		case <-time.After(2 * time.Second):
62			t.Fatal("no snapshot after a change (R20b: <= 2 s)")
63		}
64	}
65	
66	// flaky is a database that can be made unreachable.
67	type flaky struct {
68		live.Querier
69		down atomic.Bool
70	}
71	
72	func (f *flaky) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
73		if f.down.Load() {
74			return nil, errors.New("connection refused")
75		}
76		return f.Querier.Query(ctx, sql, args...)
77	}
78	
79	// Flow audit, group 3: when the database cannot be read the viewers are told
80	// the numbers are stale, instead of a "live" dashboard that has stopped; the
81	// next good read clears it.
82	func TestAnUnreadableDatabaseMarksTheSnapshotStale(t *testing.T) {
83		d := testdb.New(t)
84		id := "11111111-2222-4333-8444-555555555555"
85		newCampaign(t, d, id)
86		db := &flaky{Querier: d.App}
87		hub := live.NewHub(db, 20*time.Millisecond, slog.New(slog.NewTextHandler(io.Discard, nil)))
88		ch, cancel := hub.Subscribe(id)
89		defer cancel()
90		next := func(what string) live.Snapshot {
91			t.Helper()
92			select {
93			case s := <-ch:
94				return s
95			case <-time.After(2 * time.Second):
96				t.Fatalf("no snapshot: %s", what)
97			}
98			return live.Snapshot{}
99		}
100		if s := next("first"); s.Stale {
101			t.Fatalf("first snapshot stale: %+v", s)
102		}
103		db.down.Store(true)
104		s := next("outage")
105		if !s.Stale || s.Status != "draft" || s.Seq != 2 {
106			t.Fatalf("outage snapshot %+v", s)
107		}
108		// Told once, not on every failed poll.
109		select {
110		case s := <-ch:
111			t.Fatalf("a second stale snapshot %d", s.Seq)
112		case <-time.After(150 * time.Millisecond):
113		}
114		db.down.Store(false)
115		if s := next("recovery"); s.Stale || s.Seq != 3 {
116			t.Fatalf("recovery snapshot %+v", s)
117		}
118	}
119	
```

### Araç çağrısı: Grep

```
{
 "pattern": "replayed|Replayed|StreamContext|withReplay|UNAVAILABLE|Unavailable",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/api/approve_test.go:221:// same key and body with another If-Match is refused, not replayed.
backend/internal/api/campaigns.go:94:// withReplay runs a side effect and its idempotency record in one
backend/internal/api/campaigns.go:98:func (a *API) withReplay(w http.ResponseWriter, r *http.Request, scope string, body []byte, run func(tx pgx.Tx) (idem.Stored, error)) {
backend/internal/api/campaigns.go:109:			resp = replayed(*stored)
backend/internal/api/campaigns.go:132:// ReplayedHeader marks a repeated answer (audit, group 3): the body is the
backend/internal/api/campaigns.go:135:const ReplayedHeader = "Idempotent-Replayed"
backend/internal/api/campaigns.go:137:// replayed is a stored answer marked as a repeat.
backend/internal/api/campaigns.go:138:func replayed(s idem.Stored) idem.Stored {
backend/internal/api/campaigns.go:143:	h[ReplayedHeader] = "true"
backend/internal/api/campaigns.go:176:	a.withReplay(w, r, "POST /api/campaigns/"+id+"/approve", body, func(tx pgx.Tx) (idem.Stored, error) {
backend/internal/api/campaigns.go:203:	a.withReplay(w, r, "POST /api/campaigns/"+id+"/send", body, func(tx pgx.Tx) (idem.Stored, error) {
backend/internal/api/campaigns.go:235:			resp = replayed(*stored)
backend/internal/api/campaigns.go:332:	ctx, cancel := httpx.StreamContext(r)
backend/internal/api/campaigns.go:337:			err = apperr.New(apperr.Unavailable, "the server is shutting down")
backend/internal/api/campaigns.go:409:	ctx, cancel := httpx.StreamContext(r)
backend/internal/api/content.go:134:	ctx, cancel := httpx.StreamContext(r)
backend/internal/api/content.go:201:					err = apperr.New(apperr.Unavailable, "the stream was interrupted")
backend/internal/api/content_test.go:200:	if end.name != "error" || end.data["code"] != "LLM_UNAVAILABLE" || count(ev, "draft_discarded") != 3 || count(ev, "field_delta") == 0 {
backend/internal/api/content_test.go:374:// R26e, Y24, D23: a shutdown ends a running content stream with UNAVAILABLE,
backend/internal/api/content_test.go:409:	if end := last(t, ev); end.name != "error" || end.data["code"] != "UNAVAILABLE" {
backend/internal/api/content_test.go:583:// gets UNAVAILABLE at once, the lease is released, nothing is logged as a
backend/internal/api/content_test.go:607:	if r.status != http.StatusServiceUnavailable || r.code() != "UNAVAILABLE" || time.Since(begun) > 3*time.Second {
backend/internal/api/llm_errors_test.go:30:		{scenario: "rate_limited", code: "LLM_UNAVAILABLE", calls: 3},
backend/internal/api/llm_errors_test.go:31:		{scenario: "overloaded", code: "LLM_UNAVAILABLE", calls: 3},
backend/internal/api/llm_errors_test.go:32:		{scenario: "server_error", code: "LLM_UNAVAILABLE", calls: 3},
backend/internal/api/llm_errors_test.go:76:		{"stream_error", "", "LLM_UNAVAILABLE"},
backend/internal/api/llm_errors_test.go:77:		{"rate_limited", "", "LLM_UNAVAILABLE"},
backend/internal/api/llm_errors_test.go:78:		{"overloaded", "", "LLM_UNAVAILABLE"},
backend/internal/api/llm_errors_test.go:79:		{"server_error", "", "LLM_UNAVAILABLE"},
backend/internal/api/outage_test.go:29:// UNAVAILABLE, whether the pool's connections broke under it or new ones are
backend/internal/api/outage_test.go:32:func TestDatabaseOutageIsUnavailableNotInternal(t *testing.T) {
backend/internal/api/outage_test.go:43:		if code, ec := getStatus(t, url); code != 503 || ec != "UNAVAILABLE" {
backend/internal/api/respond.go:24:// database is UNAVAILABLE (R35e).
backend/internal/api/respond.go:37:			ae = apperr.New(apperr.Unavailable, "the request was canceled")
backend/internal/api/respond.go:39:			ae = apperr.New(apperr.Unavailable, "the database is unavailable")
backend/internal/api/schedule.go:40:	a.withReplay(w, r, "POST /api/campaigns/"+id+"/schedule", body, func(tx pgx.Tx) (idem.Stored, error) {
backend/internal/api/schedule.go:85:	a.withReplay(w, r, "DELETE /api/campaigns/"+id+"/schedule", body, func(tx pgx.Tx) (idem.Stored, error) {
backend/internal/api/schedule_test.go:453:	if first.header.Get("Idempotent-Replayed") != "" || again.header.Get("Idempotent-Replayed") != "true" {
backend/internal/api/schedule_test.go:454:		t.Fatalf("replay header: first %q, again %q", first.header.Get("Idempotent-Replayed"), again.header.Get("Idempotent-Replayed"))
backend/internal/api/segment_test.go:422:		{"overloaded", 503, "LLM_UNAVAILABLE"},
backend/internal/api/segment_test.go:423:		{"server_error", 503, "LLM_UNAVAILABLE"},
backend/internal/apperr/apperr.go:78:	Unavailable            = "UNAVAILABLE"
backend/internal/apperr/apperr.go:99:	LLMUnavailable         = "LLM_UNAVAILABLE"
backend/internal/apperr/apperr.go:151:	Unavailable:            http.StatusServiceUnavailable,
backend/internal/apperr/apperr.go:166:	LLMUnavailable:         http.StatusServiceUnavailable,
backend/internal/campaign/content.go:137:		return nil, apperr.New(apperr.LLMUnavailable, "no LLM is configured")
backend/internal/campaign/generate.go:52:		return Detail{}, apperr.New(apperr.LLMUnavailable, "no LLM is configured")
backend/internal/campaign/generate.go:165:		return apperr.New(apperr.LLMUnavailable, "the LLM API is unavailable").
backend/internal/dispatch/classify.go:29:	Replayed   bool
backend/internal/dispatch/classify.go:41:	o := Outcome{HTTPStatus: r.Status, Code: r.Code, RetryAfter: r.RetryAfter, ProviderID: r.ID, Replayed: r.Replayed}
backend/internal/dispatch/classify_test.go:54:		{"replayed", provider.Result{Status: 200, Written: true, ID: "pm_1", Replayed: true}, dispatch.ClassSent},
backend/internal/dispatch/dispatcher.go:342:		if o.Replayed {
backend/internal/dispatch/dispatcher.go:343:			f.Outcome = "replayed"
backend/internal/httpx/httpx.go:37:// shutdown starts (StreamContext), so they do not hold the drain for the whole
backend/internal/httpx/httpx.go:82:// StreamContext returns a context that ends when the request ends or when the
backend/internal/httpx/httpx.go:85:func StreamContext(r *http.Request) (context.Context, context.CancelFunc) {
backend/internal/httpx/httpx.go:135:			status, state = http.StatusServiceUnavailable, "unavailable"
backend/internal/httpx/httpx_test.go:54:	if rec.Code != http.StatusServiceUnavailable {
backend/internal/httpx/httpx_test.go:93:			if rec.Code != http.StatusServiceUnavailable {
backend/internal/httpx/httpx_test.go:151:		ctx, cancel := StreamContext(r)
backend/internal/llm/runner.go:178:	FailUnavailable   FailureKind = "unavailable"
backend/internal/llm/runner.go:325:			giveUp := FailUnavailable
backend/internal/llm/runner.go:352:	return Result{}, &Failure{Kind: FailUnavailable, Attempts: MaxCalls}
backend/internal/llm/runner_test.go:274:	if f.Kind != llm.FailUnavailable || f.Attempts != 1 || f.HTTPStatus != 429 || len(h.requests) != 1 {
backend/internal/llm/runner_test.go:282:// R26b: persistent 529 or 500: at most two retries, then LLM_UNAVAILABLE.
backend/internal/llm/runner_test.go:292:			if f.Kind != llm.FailUnavailable || f.Attempts != 3 || f.HTTPStatus != c.status {
backend/internal/llm/runner_test.go:368:// R26b: a connection error is transient: two retries, then LLM_UNAVAILABLE;
backend/internal/llm/runner_test.go:379:	if f.Kind != llm.FailUnavailable || f.Attempts != 3 || f.HTTPStatus != 0 {
backend/internal/llm/stream_test.go:115:	if f := failure(t, err); f.Kind != llm.FailUnavailable || f.Attempts != 3 {
backend/internal/llm/stream_test.go:124:	if f := failure(t, err); f.Kind != llm.FailUnavailable || f.Attempts != 3 {
backend/internal/llm/stream_test.go:313:	if f.Kind != llm.FailUnavailable || f.Attempts != 1 || f.HTTPStatus != 429 || len(h.requests) != 1 {
backend/internal/migrations/00004_mock_provider.sql:28:    outcome     text NOT NULL CHECK (outcome IN ('accepted', 'replayed', 'in_progress', 'payload_mismatch',
backend/internal/migrations/00005_send_attempts.sql:13:    outcome       text NOT NULL CHECK (outcome IN ('accepted', 'replayed', 'retryable', 'ambiguous',
backend/internal/mockprovider/mockprovider.go:242:			fail(w, http.StatusServiceUnavailable, "injected_5xx")
backend/internal/mockprovider/mockprovider.go:324:		log("replayed")
backend/internal/mockprovider/mockprovider.go:329:		writeJSON(w, http.StatusOK, map[string]any{"id": *id, "replayed": true})
backend/internal/mockprovider/provider_test.go:123:	if b.status != 200 || b.body["id"] != id || b.body["replayed"] != true {
backend/internal/mockprovider/provider_test.go:129:	if o := outcomes(t, d); o["accepted"] != 1 || o["replayed"] != 1 || o["payload_mismatch"] != 1 {
backend/internal/mockprovider/provider_test.go:326:	if b.status != 200 || b.body["replayed"] != true {
backend/internal/mockprovider/provider_test.go:329:	if o := outcomes(t, d); o["timeout_after_accept"] != 1 || o["replayed"] != 1 {
backend/internal/mockprovider/provider_test.go:390:	if b.status != 200 || b.body["id"] != a.body["id"] || b.body["replayed"] != true {
backend/internal/mockprovider/provider_test.go:393:	if o := outcomes(t, d); o["accepted"] != 1 || o["replayed"] != 1 {
backend/internal/provider/client.go:38:	Replayed   bool          // a 2xx that repeats an earlier acceptance
backend/internal/provider/client.go:142:			Replayed bool   `json:"replayed"`
backend/internal/provider/client.go:145:			r.ID, r.Replayed = ok.ID, ok.Replayed
backend/internal/provider/client_test.go:82:			_, _ = io.WriteString(w, `{"id":"pm_9","replayed":true}`)
backend/internal/provider/client_test.go:103:	if r := c.Send(context.Background(), "email", "k9", []byte(`{}`)); r.Status != 200 || r.ID != "pm_9" || !r.Replayed {
backend/internal/skeleton/skeleton_test.go:88:	if code != http.StatusServiceUnavailable || checks["schema"] != "fail" {
backend/internal/skeleton/skeleton_test.go:116:	if code := ready(); code != http.StatusServiceUnavailable {
backend/internal/worker/crash_test.go:126:	if n := count(t, d, `SELECT count(*) FROM mock_provider.request_log WHERE outcome = 'replayed'`); n == 0 {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/campaigns.go",
 "offset": 80,
 "limit": 360
}
```

#### Araç sonucu

```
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
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/content_test.go",
 "offset": 575,
 "limit": 70
}
```

#### Araç sonucu

```
575			if n := contentVersions(t, d, id); n != 0 {
576				t.Fatalf("%s: %d versions saved", c.scenario, n)
577			}
578		}
579	}
580	
581	// Flow audit, group 3: a shutdown also ends a running audience generation
582	// (it is not a stream, but it waits on the model for as long): the client
583	// gets UNAVAILABLE at once, the lease is released, nothing is logged as a
584	// failure, and the drain does not wait for the model.
585	func TestShutdownEndsTheAudienceGeneration(t *testing.T) {
586		d := testdb.Seeded(t)
587		tap := newTap(false)
588		logs := &lockedBuffer{}
589		shutdown, begin := context.WithCancel(context.Background())
590		defer begin()
591		s := startWith(t, d, testkit.Options{
592			OnRequest: tap.onRequest, SlowDelay: 10 * time.Second,
593			Log: slog.New(slog.NewTextHandler(logs, nil)), Shutdown: shutdown,
594		})
595		id, _ := s.create(sampleBrief + " [mock:slow]").body["id"].(string)
596		got := make(chan response, 1)
597		go func() { got <- s.generate(id, `"1"`) }()
598		tap.wait(t)
599		begun := time.Now()
600		begin()
601		var r response
602		select {
603		case r = <-got:
604		case <-time.After(5 * time.Second):
605			t.Fatal("the audience generation did not end at the shutdown")
606		}
607		if r.status != http.StatusServiceUnavailable || r.code() != "UNAVAILABLE" || time.Since(begun) > 3*time.Second {
608			t.Fatalf("%d %s after %s", r.status, r.raw, time.Since(begun))
609		}
610		if n := scalar(t, d, `SELECT count(*) FROM campaigns WHERE id = $1 AND gen_lease_token IS NOT NULL`, id); n != 0 {
611			t.Fatal("the lease was kept")
612		}
613		if strings.Contains(logs.String(), "request failed") {
614			t.Fatalf("the shutdown was logged as a failure:\n%s", logs.String())
615		}
616	}
617	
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
31	// The URL is the source of truth: a reload restores the campaign (R1).
32	watch(
33	  () => props.id,
34	  (id) => store.load(id),
35	  { immediate: true },
36	)
37	
38	const saving = ref(false)
39	const saveError = ref<ApiError | null>(null)
40	const editingBrief = ref(false)
41	const draftBrief = ref('')
42	const channels = ref<ChannelName[]>([])
43	const languages = ref<string[]>(['tr'])
44	const ab = ref(false)
45	watch(
46	  () => store.detail,
47	  (d) => {
48	    if (d) {
49	      channels.value = [...d.channels]
50	      languages.value = [...(d.content_languages ?? ['tr'])]
51	      ab.value = d.ab_test === true
52	    }
53	  },
54	  { immediate: true },
55	)
56	
57	// From the send on the campaign cannot be edited (R13b, S8).
58	// A started send is final; a planned one waits for its moment and is not
59	// edited until the plan is cancelled (D28).
60	const started = computed(() => ['sending', 'completed', 'completed_with_failures'].includes(store.detail?.status ?? ''))
61	const scheduled = computed(() => store.detail?.status === 'scheduled')
62	const locked = computed(() => started.value || scheduled.value)
63	// Unsaved work on the page: the content editor's changes or a brief being
64	// rewritten. Leaving asks first (audit, group 2).
65	const unsaved = computed(
66	  () => store.contentDirty || (editingBrief.value && draftBrief.value !== (store.detail?.brief ?? '')),
67	)
68	// A guard of the page's own (it works wherever the page is rendered):
69	// leaving it, or opening another campaign, asks first.
70	const router = useRouter()
71	let removeGuard: () => void = () => {}
72	function beforeUnload(e: BeforeUnloadEvent) {
73	  if (unsaved.value) e.preventDefault()
74	}
75	onMounted(() => {
76	  removeGuard = router.beforeEach((to, from) => {
77	    if (to.path === from.path || !unsaved.value) return true
78	    return window.confirm('Kaydedilmemiş değişiklikler var. Sayfadan çıkarsanız kaybolur. Çıkılsın mı?')
79	  })
80	  window.addEventListener('beforeunload', beforeUnload)
81	})
82	onBeforeUnmount(() => {
83	  removeGuard()
84	  window.removeEventListener('beforeunload', beforeUnload)
85	})
86	
87	// The model is working on this campaign, here or in another tab.
88	const working = computed(
89	  () =>
90	    store.generating ||
91	    store.content.status === 'waiting' ||
92	    store.content.status === 'streaming' ||
93	    store.detail?.generation.in_progress === true,
94	)
95	
96	const briefValid = computed(() => {
97	  const n = countRunes(trimSpace(draftBrief.value))
98	  return n >= 10 && n <= 2000
99	})
100	
101	async function save(changes: CampaignChanges): Promise<boolean> {
102	  saving.value = true
103	  try {
104	    await store.patch(changes)
105	    saveError.value = null
106	    return true
107	  } catch (e) {
108	    saveError.value = toApiError(e)
109	    return false
110	  } finally {
111	    saving.value = false
112	  }
113	}
114	
115	function startBrief() {
116	  draftBrief.value = store.detail?.brief ?? ''
117	  editingBrief.value = true
118	}
119	
120	// The audience could not be read from the brief: open the brief where it is.
121	function editBriefFromError() {
122	  if (!editingBrief.value) startBrief()
123	  void nextTick(() => document.getElementById('brief')?.focus())
124	  document.getElementById('step-brief')?.scrollIntoView?.({ behavior: 'smooth', block: 'start' })
125	}
126	
127	async function saveBrief() {
128	  if (await save({ brief: draftBrief.value })) editingBrief.value = false
129	}
130	
131	async function saveLanguages(next: string[]) {
132	  languages.value = [...next]
133	  if (!(await save({ content_languages: next })) && store.detail) languages.value = [...(store.detail.content_languages ?? ['tr'])]
134	}
135	
136	async function saveAB(next: boolean) {
137	  ab.value = next
138	  if (!(await save({ ab_test: next })) && store.detail) ab.value = store.detail.ab_test === true
139	}
140	
141	async function saveChannels(next: ChannelName[]) {
142	  channels.value = [...next]
143	  if (!(await save({ channels: next })) && store.detail) channels.value = [...store.detail.channels]
144	}
145	
146	// The banner's cancel: the same action as the approval panel's, so a person
147	// who wants to edit finds it where the lock is explained (D28, D29).
148	async function cancelPlan() {
149	  saving.value = true
150	  try {
151	    await store.unschedule()
152	    saveError.value = null
153	  } catch (e) {
154	    saveError.value = toApiError(e)
155	    if (saveError.value.status === 409) await store.refresh()
156	  } finally {
157	    saving.value = false
158	  }
159	}
160	
161	async function reload() {
162	  saveError.value = null
163	  await store.load(props.id)
164	}
165	</script>
166	
167	<template>
168	  <main class="page">
169	    <RouterLink
170	      to="/"
171	      class="crumb"
172	    >
173	      ← Kampanyalar
174	    </RouterLink>
175	    <ErrorBanner
176	      :error="store.error"
177	      retry
178	      @retry="reload"
179	    />
180	    <p v-if="store.loading && !store.detail">
181	      Yükleniyor…
182	    </p>
183	
184	    <template v-if="store.detail">
185	      <header class="head">
186	        <h1 data-test="campaign-title">
187	          {{ campaignTitle(store.detail.brief) }}
188	        </h1>
189	        <div class="meta">
190	          <StatusBadge :status="store.detail.status" />
191	          <span>{{ store.detail.channels.map((c) => channelLabels[c]).join(' + ') }}</span>
192	          <span class="num">Oluşturuldu {{ istanbulTime(store.detail.created_at) }}</span>
193	          <span class="version num">sürüm {{ store.detail.version }}</span>
194	        </div>
195	      </header>
196	      <div
197	        v-if="scheduled && store.detail.schedule"
198	        class="locked-note"
199	        data-test="scheduled-lock"
200	      >
201	        <span>
202	          Gönderim <strong>{{ istanbulTime(store.detail.schedule.send_at) }}</strong> (İstanbul saati) için planlandı.
203	          Düzenlemek için önce planı iptal edin.
204	        </span>
205	        <button
206	          type="button"
207	          :disabled="saving"
208	          data-test="banner-cancel-schedule"
209	          @click="cancelPlan"
210	        >
211	          Planı iptal et
212	        </button>
213	      </div>
214	
215	      <StepRail :campaign="store.detail" />
216	      <CampaignSummary
217	        v-if="!started"
218	        class="next-narrow"
219	        compact
220	        :campaign="store.detail"
221	        :dirty="store.contentDirty"
222	        :working="working"
223	      />
224	
225	      <ErrorBanner
226	        :error="saveError"
227	        :retry="saveError?.code === 'VERSION_CONFLICT'"
228	        @retry="reload"
229	      />
230	
231	      <div
232	        class="work"
233	        :class="{ wide: started }"
234	      >
235	        <div class="col">
236	          <!-- D29: once the send has started the dashboard is the page; the
237	               setup folds into a summary that can be opened. -->
238	          <SendDashboard
239	            v-if="started"
240	            id="step-send"
241	            :key="store.detail.id"
242	          />
243	          <component
244	            :is="started ? 'details' : 'div'"
245	            class="setup"
246	            :class="{ folded: started }"
247	            :data-test="started ? 'setup' : undefined"
248	          >
249	            <summary v-if="started">
250	              <span class="setup-title">Kurulum</span>
251	              <span class="muted">Brief, kitle ve onaylanan içerik; gönderim başladığı için düzenlenemez.</span>
252	            </summary>
253	            <section
254	              id="step-brief"
255	              class="card"
256	            >
257	              <div class="card-head">
258	                <h2>Brief</h2>
259	                <span class="spacer" />
260	                <button
261	                  v-if="!editingBrief"
262	                  type="button"
263	                  class="quiet"
264	                  :disabled="saving || locked || working"
265	                  data-test="edit-brief"
266	                  @click="startBrief"
267	                >
268	                  Brief'i düzenle
269	                </button>
270	              </div>
271	              <template v-if="!editingBrief">
272	                <p
273	                  class="brief"
274	                  data-test="brief"
275	                >
276	                  {{ store.detail.brief }}
277	                </p>
278	              </template>
279	              <template v-else>
280	                <BriefEditor
281	                  v-model="draftBrief"
282	                  :disabled="saving"
283	                />
284	                <div class="actions">
285	                  <button
286	                    type="button"
287	                    class="primary"
288	                    :disabled="saving || !briefValid"
289	                    @click="saveBrief"
290	                  >
291	                    Kaydet
292	                  </button>
293	                  <button
294	                    type="button"
295	                    :disabled="saving"
296	                    @click="editingBrief = false"
297	                  >
298	                    Vazgeç
299	                  </button>
300	                </div>
301	              </template>
302	              <ChannelToggles
303	                v-model="channels"
304	                :disabled="saving || locked || working"
305	                @update:model-value="saveChannels"
306	              />
307	              <!-- The option waits for an unsaved edit (it would rebuild the
308	                   editor) and for a running generation (the change would
309	                   throw its paid result away). -->
310	              <LanguageToggle
311	                v-model="languages"
312	                :disabled="saving || locked || store.contentDirty || working"
313	                @update:model-value="saveLanguages"
314	              />
315	              <ABToggle
316	                v-model="ab"
317	                :disabled="saving || locked || store.contentDirty || working"
318	                @update:model-value="saveAB"
319	              />
320	              <p
321	                v-if="store.detail.cta_url"
322	                class="cta"
323	              >
324	                Kampanya bağlantısı: {{ store.detail.cta_url }}
325	              </p>
326	            </section>
327	
328	            <SegmentPanel
329	              id="step-audience"
330	              :busy="saving || locked"
331	              @apply-channels="saveChannels"
332	              @edit-brief="editBriefFromError"
333	            />
334	            <ContentPanel
335	              id="step-content"
336	              :busy="saving || locked"
337	            />
338	            <LLMCallsPanel :key="`llm-${store.detail.id}`" />
339	          </component>
340	          <ApprovalPanel
341	            v-if="!started"
342	            id="step-approval"
343	            :busy="saving || working"
344	          />
345	        </div>
346	        <CampaignSummary
347	          v-if="!started"
348	          class="side"
349	          :campaign="store.detail"
350	          :dirty="store.contentDirty"
351	          :working="working"
352	        />
353	      </div>
354	    </template>
355	  </main>
356	</template>
357	
358	<style scoped>
359	.head {
360	  display: grid;
361	  gap: 0.5rem;
362	}
363	.head h1 {
364	  margin: 0;
365	  font-size: 1.6rem;
366	  line-height: 1.25;
367	  letter-spacing: -0.015em;
368	  overflow-wrap: anywhere;
369	}
370	.meta {
371	  display: flex;
372	  flex-wrap: wrap;
373	  align-items: center;
374	  gap: 0.4rem 0.9rem;
375	  color: var(--muted);
376	  font-size: 0.88rem;
377	}
378	.locked-note {
379	  display: flex;
380	  flex-wrap: wrap;
381	  align-items: center;
382	  justify-content: space-between;
383	  gap: 0.5rem 1rem;
384	  padding: 0.65rem 0.9rem;
385	  border-radius: 8px;
386	  background: var(--warn-soft);
387	  border: 1px solid var(--warn-line);
388	  color: var(--fg);
389	}
390	.work {
391	  display: grid;
392	  grid-template-columns: minmax(0, 1fr) 19rem;
393	  gap: 1.1rem;
394	  align-items: start;
395	}
396	.work.wide {
397	  grid-template-columns: minmax(0, 1fr);
398	}
399	.col,
400	.setup {
401	  display: grid;
402	  gap: 1rem;
403	  min-width: 0;
404	}
405	.side {
406	  position: sticky;
407	  top: 1rem;
408	}
409	p.next-narrow {
410	  display: none;
411	}
412	.setup.folded {
413	  background: var(--surface);
414	  border: 1px solid var(--line);
415	  border-radius: var(--radius);
416	  padding: 0.9rem 1.1rem;
417	}
418	.setup.folded[open] {
419	  background: var(--sunken);
420	}
421	.setup summary {
422	  cursor: pointer;
423	  display: flex;
424	  flex-wrap: wrap;
425	  gap: 0.3rem 0.8rem;
426	  align-items: baseline;
427	}
428	.setup-title {
429	  font-weight: 600;
430	}
431	.muted {
432	  color: var(--muted);
433	  font-size: 0.85rem;
434	}
435	.brief {
436	  margin: 0;
437	  white-space: pre-wrap;
438	  overflow-wrap: anywhere;
439	}
440	.actions {
441	  display: flex;
442	  flex-wrap: wrap;
443	  gap: 0.6rem;
444	}
445	.cta {
446	  margin: 0;
447	  color: var(--muted);
448	  overflow-wrap: anywhere;
449	}
450	@media (max-width: 960px) {
451	  .work {
452	    grid-template-columns: minmax(0, 1fr);
453	  }
454	  /* On a narrow screen the side column gives way to a one-line next step
455	     under the step rail; the funnel carries the reach. */
456	  .side {
457	    display: none;
458	  }
459	  p.next-narrow {
460	    display: flex;
461	  }
462	}
463	@media (max-width: 640px) {
464	  .head h1 {
465	    font-size: 1.3rem;
466	  }
467	}
468	</style>
469	
```

### Araç çağrısı: Grep

```
{
 "pattern": "RouterView|router-view|props|path:",
 "path": "~/Desktop/case_study_claude/web/src",
 "glob": "{App.vue,router/*.ts}",
 "output_mode": "content"
}
```

#### Araç sonucu

```
web/src/App.vue:50:  <RouterView />
web/src/router/index.ts:10:  { path: '/', name: 'campaigns', component: CampaignListView },
web/src/router/index.ts:11:  { path: '/kampanyalar/yeni', name: 'new-campaign', component: NewCampaignView },
web/src/router/index.ts:12:  { path: '/kampanyalar/:id', name: 'campaign', component: CampaignView, props: true },
web/src/router/index.ts:13:  { path: '/abonelik-iptal/:token', name: 'unsubscribe', component: UnsubscribeView, props: true },
web/src/router/index.ts:14:  { path: '/:pathMatch(.*)*', name: 'not-found', component: NotFoundView },
```

### Araç çağrısı: Grep

```
{
 "pattern": "kampanyalar/|router\\.(push|replace)|name: 'campaign'",
 "path": "~/Desktop/case_study_claude/web/src",
 "output_mode": "content"
}
```

#### Araç sonucu

```
web/src/App.vue:32:      <RouterLink to="/kampanyalar/yeni">
web/src/__tests__/app.spec.ts:15:  await router.push(path)
web/src/__tests__/audit.spec.ts:75:  await router.push(`/kampanyalar/${at}`)
web/src/__tests__/audit.spec.ts:117:    await router.push('/')
web/src/__tests__/audit.spec.ts:119:    expect(router.currentRoute.value.path).toBe(`/kampanyalar/${id}`)
web/src/__tests__/campaign-list.spec.ts:14:  await router.push('/')
web/src/__tests__/content-stream.spec.ts:112:  await router.push(`/kampanyalar/${id}`)
web/src/__tests__/languages.spec.ts:72:  await router.push(`/kampanyalar/${id}`)
web/src/__tests__/redesign.spec.ts:66:  await router.push(`/kampanyalar/${id}`)
web/src/__tests__/redesign.spec.ts:166:    await router.push('/')
web/src/__tests__/redesign.spec.ts:190:    await router.push('/')
web/src/__tests__/redesign.spec.ts:208:    await router.push('/kampanyalar/yeni')
web/src/__tests__/redesign.spec.ts:274:    await router.push(`/kampanyalar/${id}`)
web/src/__tests__/redesign.spec.ts:295:    await router.push(`/kampanyalar/${id}`)
web/src/__tests__/redesign.spec.ts:319:    await router.push('/')
web/src/__tests__/schedule.spec.ts:75:  await router.push(`/kampanyalar/${id}`)
web/src/__tests__/schedule.spec.ts:239:    await router.push('/')
web/src/__tests__/segment-generate.spec.ts:65:  await router.push(`/kampanyalar/${id}`)
web/src/__tests__/send-flow.spec.ts:127:  await router.push(`/kampanyalar/${id}`)
web/src/__tests__/ui-gaps.spec.ts:68:  await router.push('/kampanyalar/yeni')
web/src/__tests__/ui-gaps.spec.ts:140:    await router.push('/')
web/src/__tests__/ui-gaps.spec.ts:185:  await router.push(`/kampanyalar/${id}`)
web/src/router/index.ts:11:  { path: '/kampanyalar/yeni', name: 'new-campaign', component: NewCampaignView },
web/src/router/index.ts:12:  { path: '/kampanyalar/:id', name: 'campaign', component: CampaignView, props: true },
web/src/views/CampaignListView.vue:68:        to="/kampanyalar/yeni"
web/src/views/CampaignListView.vue:128:          :to="`/kampanyalar/${c.id}`"
web/src/views/NewCampaignView.vue:68:    await router.push(`/kampanyalar/${r.data.id}`)
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/ContentPanel.vue",
 "limit": 260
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
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/SegmentPanel.vue",
 "limit": 220
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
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
20	const emit = defineEmits<{ applyChannels: [channels: ChannelName[]]; editBrief: [] }>()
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
31	// This tab writing the content holds the lease too: that is not "another
32	// tab", and a new audience waits for it (audit, group 2).
33	const contentRunning = computed(() => store.content.status === 'waiting' || store.content.status === 'streaming')
34	const elsewhere = computed(() => !store.generating && !contentRunning.value && store.detail?.generation.in_progress === true)
35	const disabled = computed(() => props.busy || saving.value || store.generating || contentRunning.value || elsewhere.value)
36	const stale = computed(() => segment.value !== null && store.briefChangedAfterAudience === store.detail?.id)
37	const retryable = new Set(['LLM_OUTPUT_INVALID', 'LLM_UNAVAILABLE', 'LLM_TIMEOUT', 'GENERATION_IN_PROGRESS', 'VERSION_CONFLICT', 'NETWORK', 'UNAVAILABLE', 'INTERNAL'])
38	const reason = computed(() => (error.value?.code === 'SEGMENT_UNINTERPRETABLE' ? String(error.value.params.reason ?? '') : ''))
39	const suggestion = computed(() => {
40	  const s = segment.value
41	  const current = store.detail?.channels ?? []
42	  const wanted = s ? hintChannels(s.rule.channel_hint) : null
43	  if (!wanted || wanted.join() === current.join()) return null
44	  return wanted
45	})
46	
47	function stopTimer() {
48	  if (timer !== undefined) clearInterval(timer)
49	  timer = undefined
50	}
51	
52	// A generation in another tab holds the lease; follow it until it ends so
53	// the button comes back without a page reload.
54	const followEvery = 2000
55	let follow: ReturnType<typeof setInterval> | undefined
56	function stopFollowing() {
57	  if (follow !== undefined) clearInterval(follow)
58	  follow = undefined
59	}
60	watch(
61	  elsewhere,
62	  (on) => {
63	    stopFollowing()
64	    if (on) {
65	      follow = setInterval(() => {
66	        void store.refresh()
67	      }, followEvery)
68	    }
69	  },
70	  { immediate: true },
71	)
72	onBeforeUnmount(() => {
73	  stopTimer()
74	  stopFollowing()
75	})
76	
77	function startTimer() {
78	  stopTimer()
79	  elapsed.value = Math.max(0, Math.floor((Date.now() - store.generatingSince) / 1000))
80	  timer = setInterval(() => {
81	    elapsed.value = Math.max(0, Math.floor((Date.now() - store.generatingSince) / 1000))
82	  }, 1000)
83	}
84	
85	// The page was left while this tab generated the audience and opened
86	// again: the timer goes on from the start, and an error that came while
87	// the page was away is shown (audit, group 2).
88	onMounted(() => {
89	  if (store.generating) startTimer()
90	  const e = store.segmentError
91	  if (e && e.id === store.detail?.id) {
92	    error.value = e.error
93	    store.segmentError = null
94	  }
95	})
96	watch(
97	  () => store.generating,
98	  (on) => {
99	    if (on) startTimer()
100	    else stopTimer()
101	  },
102	)
103	watch(
104	  () => store.segmentError,
105	  (e) => {
106	    if (e && e.id === store.detail?.id) {
107	      error.value = e.error
108	      store.segmentError = null
109	    }
110	  },
111	)
112	
113	async function generate() {
114	  error.value = null
115	  saveFailed.value = false
116	  try {
117	    await store.generateSegment()
118	    editing.value = false
119	  } catch {
120	    // the store keeps the error; the watcher above shows it
121	  }
122	}
123	
124	// The error on screen came from saving corrected values (R39f): "Tekrar
125	// dene" then saves what the form holds now, never a copy from before the
126	// failure and never a new rule (which would throw the edits away); leaving
127	// the form drops the failed save.
128	const saveFailed = ref(false)
129	const form = ref<InstanceType<typeof SegmentValueForm> | null>(null)
130	
131	async function retry() {
132	  if (error.value?.code === 'VERSION_CONFLICT' && store.detail) {
133	    // The page shows what the other tab saved; the form with the old values
134	    // closes, so they cannot be saved over it unseen (S7, D13).
135	    error.value = null
136	    saveFailed.value = false
137	    editing.value = false
138	    await store.load(store.detail.id)
139	    return
140	  }
141	  if (saveFailed.value && form.value) {
142	    form.value.submit()
143	    return
144	  }
145	  await generate()
146	}
147	
148	function cancelEdit() {
149	  editing.value = false
150	  if (saveFailed.value) {
151	    error.value = null
152	    saveFailed.value = false
153	  }
154	}
155	
156	// One save at a time (R39b): a second click while it runs does nothing, and
157	// the old error goes away so its "Tekrar dene" cannot be clicked again.
158	async function saveValues(conditions: Condition[]) {
159	  const s = segment.value
160	  if (!s || saving.value) return
161	  saving.value = true
162	  error.value = null
163	  try {
164	    await store.putSegment({ conditions, unmapped: s.rule.unmapped, channel_hint: s.rule.channel_hint })
165	    saveFailed.value = false
166	    editing.value = false
167	  } catch (e) {
168	    error.value = toApiError(e)
169	    saveFailed.value = true
170	  } finally {
171	    saving.value = false
172	  }
173	}
174	</script>
175	
176	<template>
177	  <section class="card">
178	    <div class="card-head">
179	      <h2>Kitle</h2>
180	      <span class="spacer" />
181	      <template v-if="segment && !editing">
182	        <button
183	          type="button"
184	          class="quiet"
185	          :disabled="disabled"
186	          data-test="edit-values"
187	          @click="editing = true"
188	        >
189	          Değerleri düzelt
190	        </button>
191	        <button
192	          type="button"
193	          :disabled="disabled"
194	          data-test="generate-segment"
195	          @click="generate"
196	        >
197	          Kitleyi yeniden çıkar
198	        </button>
199	      </template>
200	    </div>
201	
202	    <div
203	      v-if="!segment"
204	      class="empty"
205	    >
206	      <p
207	        v-if="!error && !store.generating"
208	        class="help"
209	        data-test="no-segment"
210	      >
211	        Model brief'i okuyup kimlere gideceğini bir kurala çevirir: şehir, dil, sepete ekleme ya da satın alma gibi ölçütler.
212	        Sonra kuralı ve kaç kişiye gideceğini görüp düzeltebilirsiniz.
213	      </p>
214	      <div>
215	        <button
216	          type="button"
217	          class="primary"
218	          :disabled="disabled"
219	          data-test="generate-segment"
220	          @click="generate"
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
101	  border: 1px solid var(--bad-line);
102	  background: var(--bad-soft);
103	  color: var(--bad);
104	  padding: 0.75rem 1rem;
105	  border-radius: 6px;
106	}
107	.error p {
108	  margin: 0 0 0.4rem;
109	}
110	ul {
111	  margin: 0 0 0.4rem;
112	  padding-left: 1.2rem;
113	}
114	.visually-hidden {
115	  position: absolute;
116	  width: 1px;
117	  height: 1px;
118	  padding: 0;
119	  margin: -1px;
120	  overflow: hidden;
121	  clip: rect(0, 0, 0, 0);
122	  white-space: nowrap;
123	  border: 0;
124	}
125	</style>
126	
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
118	          :disabled="sending"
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

### Araç çağrısı: Grep

```
{
 "pattern": "StatusConflict",
 "path": "~/Desktop/case_study_claude/backend/internal/apperr/apperr.go",
 "output_mode": "content"
}
```

#### Araç sonucu

```
145:	AudienceEmpty:          http.StatusConflict,
148:	CampaignScheduled:      http.StatusConflict,
159:	VersionConflict:   http.StatusConflict,
160:	InvalidTransition: http.StatusConflict,
163:	GenerationInProgress:   http.StatusConflict,
173:	SegmentRequired: http.StatusConflict,
174:	ContentRequired: http.StatusConflict,
176:	ContentSetsIncomplete: http.StatusConflict,
```

### Araç çağrısı: Grep

```
{
 "pattern": "409|reload|refresh|retry",
 "path": "~/Desktop/case_study_claude/web/src/components",
 "glob": "{ApprovalPanel,SchedulePanel}.vue",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
web/src/components/ApprovalPanel.vue:19:// A 409: the campaign changed elsewhere; it is read as it is now.
web/src/components/ApprovalPanel.vue:20:async function reloadCampaign() {
web/src/components/ApprovalPanel.vue:22:  await store.refresh()
web/src/components/ApprovalPanel.vue:139:        :reload="error?.status === 409"
web/src/components/ApprovalPanel.vue:140:        @reload="reloadCampaign"
web/src/components/SchedulePanel.vue:16:// A 409: the campaign changed elsewhere; it is read as it is now.
web/src/components/SchedulePanel.vue:17:async function reloadCampaign() {
web/src/components/SchedulePanel.vue:19:  await store.refresh()
web/src/components/SchedulePanel.vue:37:    void store.refresh()
web/src/components/SchedulePanel.vue:94:    if (error.value.status === 409) await store.refresh()
web/src/components/SchedulePanel.vue:192:      :reload="error?.status === 409"
web/src/components/SchedulePanel.vue:193:      @reload="reloadCampaign"
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/ApprovalPanel.vue",
 "limit": 160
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
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/SchedulePanel.vue",
 "limit": 200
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
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/SendDashboard.vue",
 "limit": 260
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
134	function rate(n: number): string {
135	  return snap.value?.stale ? '—' : n.toFixed(1)
136	}
137	</script>
138	
139	<template>
140	  <section
141	    class="dash"
142	    data-test="dashboard"
143	  >
144	    <div class="card hero">
145	      <div class="top">
146	        <div>
147	          <div class="eyebrow">
148	            Gönderildi
149	          </div>
150	          <div
151	            class="big num"
152	            data-test="sent-total"
153	          >
154	            {{ fmt.format(snap?.totals.sent ?? 0) }}
155	            <small>/ {{ fmt.format(snap?.totals.total ?? 0) }} mesaj</small>
156	          </div>
157	        </div>
158	        <div v-if="snap && !snap.expanding">
159	          <div class="eyebrow">
160	            İlerleme
161	          </div>
162	          <div class="mid num">
163	            %{{ percent }}
164	          </div>
165	        </div>
166	        <span class="spacer" />
167	        <span
168	          v-if="finished && snap"
169	          class="conn finished"
170	          :class="snap.status"
171	          data-test="finished"
172	        >{{ statusLabels[snap.status] }}</span>
173	        <span
174	          v-else
175	          class="conn"
176	          :class="connClass"
177	          data-test="connection"
178	        >
179	          {{ connText }}
180	        </span>
181	      </div>
182	      <p
183	        v-if="planned"
184	        class="muted"
185	        data-test="schedule-delay"
186	      >
187	        Planlanan: {{ planned.at }} (İstanbul saati) · başladı: {{ planned.started }}
188	        <template v-if="planned.late >= 1">
189	          · {{ planned.late }} dk gecikme (sistem o sırada çalışmıyordu)
190	        </template>
191	      </p>
192	      <p
193	        v-if="snap?.expanding"
194	        class="muted"
195	        data-test="expanding"
196	      >
197	        Mesajlar kuyruğa alınıyor…
198	      </p>
199	      <template v-if="snap && !snap.expanding">
200	        <div
201	          class="stack"
202	          aria-hidden="true"
203	        >
204	          <span
205	            class="sent"
206	            :style="{ width: share(snap.totals.sent) }"
207	          />
208	          <span
209	            class="skipped"
210	            :style="{ width: share(snap.totals.skipped) }"
211	          />
212	          <span
213	            class="retry"
214	            :style="{ width: share(snap.totals.retry) }"
215	          />
216	          <span
217	            class="failed"
218	            :style="{ width: share(snap.totals.failed) }"
219	          />
220	        </div>
221	        <progress
222	          class="sr"
223	          aria-label="Gönderim ilerlemesi"
224	          :value="snap.progress"
225	          max="1"
226	          data-test="progress"
227	        />
228	        <div class="legend">
229	          <span><i class="sent" />Gönderildi</span>
230	          <span><i class="skipped" />Atlandı</span>
231	          <span><i class="retry" />Tekrar denenecek</span>
232	          <span><i class="failed" />Başarısız</span>
233	          <span><i />Sırada</span>
234	        </div>
235	      </template>
236	    </div>
237	
238	    <div
239	      v-if="snap && !snap.expanding"
240	      class="chans"
241	    >
242	      <section
243	        v-for="k in cards"
244	        :key="k.ch"
245	        class="card chan"
246	        :data-test="`channel-card-${k.ch}`"
247	      >
248	        <header>
249	          <span
250	            class="dot"
251	            :class="k.ch"
252	          />
253	          <h3>{{ channelLabels[k.ch] }}</h3>
254	          <span class="spacer" />
255	          <span class="muted num">%{{ k.percent }}</span>
256	        </header>
257	        <div class="tiles num">
258	          <div class="tile">
259	            <small>Gönderildi</small><strong>{{ fmt.format(k.c.sent) }}</strong>
260	          </div>
```

### Araç çağrısı: Grep

```
{
 "pattern": "per_s|rate\\(|peak",
 "path": "~/Desktop/case_study_claude/web/src/components/SendDashboard.vue",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
55:    history.value[ch] = [...history.value[ch], c.requests_per_s].slice(-span)
84:    return [{ ch, c, percent: c.total ? Math.floor((done / c.total) * 100) : 0, peak: Math.max(0, ...history.value[ch]) }]
115:const limit = computed(() => meta.meta?.send_rate_per_second ?? 90)
134:function rate(n: number): string {
305:          Şu an {{ rate(k.c.requests_per_s) }} istek/sn · tepe {{ rate(k.peak) }} · sınır {{ limit }}/sn
426:                <td>{{ rate(r.requestsPerSecond) }}</td>
427:                <td>{{ rate(r.sentPerSecond) }}</td>
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/api/live.ts"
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
52	
```

### Araç çağrısı: Grep

```
{
 "pattern": "\\.skip|\\.only|t\\.Skip|setTimeout|sleep",
 "path": "~/Desktop/case_study_claude/web/src/__tests__",
 "glob": "{audit,send-flow}.spec.ts",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
web/src/__tests__/send-flow.spec.ts:435:      expect(r.pending + r.inFlight + r.retry + r.sent + r.failed + r.skipped).toBe(r.total)
web/src/__tests__/send-flow.spec.ts:438:    const counts = (r: (typeof rows)[number]) => [r.total, r.pending, r.inFlight, r.retry, r.sent, r.failed, r.skipped]
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/__tests__/audit.spec.ts"
}
```

#### Araç sonucu

```
1	import { flushPromises, mount } from '@vue/test-utils'
2	import { createPinia, setActivePinia } from 'pinia'
3	import { afterEach, describe, expect, it, vi } from 'vitest'
4	import { createMemoryHistory } from 'vue-router'
5	
6	import { createAppRouter } from '../router'
7	import vectors from '../shared/text-vectors.json'
8	import { useCampaignStore } from '../stores/campaign'
9	import CampaignView from '../views/CampaignView.vue'
10	import { meta } from './helpers'
11	
12	// The flow audit, group 2: what a person could lose or do to the wrong
13	// campaign.
14	
15	afterEach(() => {
16	  vi.unstubAllGlobals()
17	  vi.restoreAllMocks()
18	})
19	
20	const id = '11111111-2222-4333-8444-555555555555'
21	const other = '22222222-3333-4444-8555-666666666666'
22	const counts = {
23	  as_of: '2026-12-02T06:00:00Z', total_users: 5000, matched: 291,
24	  sms: { reachable: 192, excluded: { no_consent: 90, invalid_contact: 8, duplicate_address: 1 } },
25	  email: { reachable: 215, excluded: { no_consent: 68, invalid_contact: 7, duplicate_address: 1 } },
26	}
27	const segment = {
28	  id: 's1', seq: 1, source: 'human', counts, warnings: [], created_at: '2026-12-02T06:00:00Z',
29	  rule: { schema_version: 'segment.v1', status: 'ok', reason: '', unmapped: [], channel_hint: 'none', conditions: [] },
30	}
31	const texts = { sms_text: '{{first_name}}, %30 indirim!', email_subject: 'Sepetinde %30 indirim', email_body: 'Merhaba {{first_name}},' }
32	const content = {
33	  id: 'c1', seq: 1, source: 'llm', content: texts, variants: {}, warnings: [], lengths: { sms: 40, subject: 21, body: 24 },
34	  digest: 'x'.repeat(64), created_at: '2026-12-02T06:00:00Z',
35	}
36	const env = {
37	  sms_footer: '', variables: vectors.content_variables,
38	  bounds: { sms: { first_name: 10, last_name: 9, city: 8 }, email: { first_name: 10, last_name: 9, city: 8 } },
39	}
40	const draft = {
41	  id, brief: 'Sepette ürün bırakanlara %30 indirim hatırlatması gönder.', channels: ['sms', 'email'], cta_url: null,
42	  status: 'draft', version: 3, created_at: '2026-12-02T06:00:00Z', updated_at: '2026-12-02T06:00:00Z',
43	  send_started_at: null, completed_at: null, generation: { in_progress: false }, segment, content,
44	  content_env: env, approval: null, schedule: null, content_languages: ['tr'], ab_test: false,
45	  readiness: { ready: true, blockers: [], warnings: [] },
46	}
47	const approved = {
48	  ...draft, status: 'approved', readiness: null,
49	  approval: { approved_at: '2026-12-02T06:30:00Z', approved_by: 'demo-operator', channels: ['sms', 'email'], sms_footer: '', accepted_warnings: [], note: null },
50	}
51	
52	type Sent = { method: string; url: string }
53	type Answer = (method: string, url: string) => Response | Promise<Response> | null
54	function stub(details: Record<string, unknown[]>, answer: Answer = () => null): Sent[] {
55	  const sent: Sent[] = []
56	  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
57	    const method = init.method ?? 'GET'
58	    sent.push({ method, url })
59	    if (url === '/api/meta') return new Response(JSON.stringify(meta))
60	    const a = await answer(method, url)
61	    if (a) return a
62	    const key = url.replace('/api/campaigns/', '')
63	    const q = method === 'GET' ? details[key] : undefined
64	    if (q) {
65	      const body = q.length > 1 ? q.shift() : q[0]
66	      return new Response(JSON.stringify(body), { status: 200, headers: { ETag: '"3"' } })
67	    }
68	    return new Response(JSON.stringify({ calls: [] }), { status: 200 })
69	  })
70	  return sent
71	}
72	
73	async function page(at = id) {
74	  const router = createAppRouter(createMemoryHistory())
75	  await router.push(`/kampanyalar/${at}`)
76	  const w = mount(CampaignView, { props: { id: at }, global: { plugins: [router, createPinia()] } })
77	  await flushPromises()
78	  return { w, router }
79	}
80	
81	const conflict = () => new Response(JSON.stringify({ error: { code: 'VERSION_CONFLICT', message: 'x' } }), { status: 409 })
82	
83	describe('another campaign is opened', () => {
84	  it('does not show the previous one while the next one loads', async () => {
85	    let release: (r: Response) => void = () => {}
86	    stub({ [id]: [approved] }, (method, url) =>
87	      method === 'GET' && url === `/api/campaigns/${other}` ? new Promise<Response>((r) => { release = r }) : null,
88	    )
89	    const { w } = await page()
90	    expect(w.find('[data-test="open-send"]').exists()).toBe(true)
91	    await w.setProps({ id: other })
92	    await flushPromises()
93	    // Nothing of the campaign left behind can be acted on.
94	    expect(w.find('[data-test="open-send"]').exists()).toBe(false)
95	    expect(w.find('[data-test="campaign-title"]').exists()).toBe(false)
96	    release(new Response(JSON.stringify({ ...draft, id: other, brief: 'Ankara için başka bir kampanya.' }), { status: 200, headers: { ETag: '"3"' } }))
97	    await flushPromises()
98	    expect(w.find('[data-test="campaign-title"]').text()).toContain('Ankara')
99	  })
100	})
101	
102	describe('unsaved edits', () => {
103	  it('cannot be thrown away by generating the content again', async () => {
104	    stub({ [id]: [draft] })
105	    const { w } = await page()
106	    expect(w.find('[data-test="generate-content"]').attributes('disabled')).toBeUndefined()
107	    await w.find('[data-test="edit-sms_text"]').setValue('Kendi düzeltmem')
108	    expect(w.find('[data-test="generate-content"]').attributes('disabled')).toBeDefined()
109	  })
110	
111	  it('are not lost by leaving the page without a question', async () => {
112	    stub({ [id]: [draft] })
113	    const confirm = vi.fn(() => false)
114	    vi.stubGlobal('confirm', confirm)
115	    const { w, router } = await page()
116	    await w.find('[data-test="edit-sms_text"]').setValue('Kendi düzeltmem')
117	    await router.push('/')
118	    expect(confirm).toHaveBeenCalled()
119	    expect(router.currentRoute.value.path).toBe(`/kampanyalar/${id}`)
120	  })
121	})
122	
123	describe('a conflict', () => {
124	  it('offers to load the campaign as it is now instead of repeating the send', async () => {
125	    const sent = stub({ [id]: [approved, { ...approved, version: 4 }] }, (method, url) =>
126	      method === 'POST' && url.endsWith('/send') ? conflict() : null,
127	    )
128	    const { w } = await page()
129	    await w.find('[data-test="open-send"]').trigger('click')
130	    await w.find('[data-test="confirm-send"]').trigger('click')
131	    await flushPromises()
132	    const dialog = w.find('[data-test="send-dialog"]')
133	    expect(dialog.text()).not.toContain('Tekrar dene')
134	    await dialog.find('[data-test="reload-campaign"]').trigger('click')
135	    await flushPromises()
136	    expect(sent.filter((s) => s.method === 'GET' && s.url === `/api/campaigns/${id}`)).toHaveLength(2)
137	  })
138	})
139	
140	describe('while this tab writes the content', () => {
141	  it('keeps send, plan and a new audience shut', async () => {
142	    stub({ [id]: [approved] }, (method, url) =>
143	      method === 'POST' && url.endsWith('/content') ? new Promise<Response>(() => {}) : null,
144	    )
145	    const { w } = await page()
146	    await w.find('[data-test="generate-content"]').trigger('click')
147	    await flushPromises()
148	    expect(w.find('[data-test="open-send"]').attributes('disabled')).toBeDefined()
149	    expect(w.find('[data-test="open-schedule"]').attributes('disabled')).toBeDefined()
150	    expect(w.find('[data-test="generate-segment"]').attributes('disabled')).toBeDefined()
151	    // It is this tab's stream, not another tab's.
152	    expect(w.find('[data-test="generating-elsewhere"]').exists()).toBe(false)
153	  })
154	})
155	
156	describe('a brief changed after the audience', () => {
157	  it('says the audience was made from the earlier brief', async () => {
158	    const changed = { ...draft, version: 4, brief: 'Ankara’daki kullanıcılara %30 indirim hatırlatması gönder.' }
159	    stub({ [id]: [draft] }, (method) => (method === 'PATCH' ? new Response(JSON.stringify(changed), { status: 200, headers: { ETag: '"4"' } }) : null))
160	    const { w } = await page()
161	    expect(w.find('[data-test="audience-stale"]').exists()).toBe(false)
162	    await w.find('[data-test="edit-brief"]').trigger('click')
163	    await w.find('#brief').setValue(changed.brief)
164	    const save = w.findAll('button').find((b) => b.text() === 'Kaydet')
165	    await save?.trigger('click')
166	    await flushPromises()
167	    expect(w.find('[data-test="audience-stale"]').text()).toContain('önceki brief')
168	  })
169	})
170	
171	describe('an audience error', () => {
172	  it('is still shown after going to another campaign and back', async () => {
173	    let fail: (r: Response) => void = () => {}
174	    stub({ [id]: [{ ...draft, segment: null, content: null }], [other]: [{ ...draft, id: other, segment: null, content: null }] }, (method, url) =>
175	      method === 'POST' && url === `/api/campaigns/${id}/segment` ? new Promise<Response>((r) => { fail = r }) : null,
176	    )
177	    const { w } = await page()
178	    await w.find('[data-test="generate-segment"]').trigger('click')
179	    await w.setProps({ id: other })
180	    await flushPromises()
181	    await w.setProps({ id })
182	    await flushPromises()
183	    fail(new Response(JSON.stringify({ error: { code: 'LLM_UNAVAILABLE', message: 'x' } }), { status: 503 }))
184	    await flushPromises()
185	    expect(w.find('[data-test="segment-error"]').exists()).toBe(true)
186	  })
187	})
188	
189	describe('a repeated plan request', () => {
190	  it('loads the campaign as it is now, not the stored answer', async () => {
191	    const at = '2026-12-02T09:00:00Z'
192	    const planned = { ...approved, status: 'scheduled', version: 4, schedule: { send_at: at, estimate: { sms: 192 }, failure: null } }
193	    const sending = { ...planned, status: 'sending', version: 5, send_started_at: at }
194	    // The first answer was lost; the retry gets the stored one, but the plan
195	    // has started since.
196	    const sent = stub({ [id]: [approved, sending] }, (method, url) =>
197	      method === 'POST' && url.endsWith('/schedule')
198	        ? new Response(JSON.stringify(planned), { status: 200, headers: { ETag: '"4"', 'Idempotent-Replayed': 'true' } })
199	        : null,
200	    )
201	    setActivePinia(createPinia())
202	    const store = useCampaignStore()
203	    await store.load(id)
204	    await store.schedule(at)
205	    expect(sent.filter((s) => s.method === 'GET' && s.url === `/api/campaigns/${id}`)).toHaveLength(2)
206	    expect(store.detail?.status).toBe('sending')
207	  })
208	})
209	
```

### Araç çağrısı: Grep

```
{
 "pattern": "func TestFailingPlansDoNotStarveTheOthers|Idempotent-Replayed",
 "path": "~/Desktop/case_study_claude/backend/internal/api/schedule_test.go",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
453:	if first.header.Get("Idempotent-Replayed") != "" || again.header.Get("Idempotent-Replayed") != "true" {
454:		t.Fatalf("replay header: first %q, again %q", first.header.Get("Idempotent-Replayed"), again.header.Get("Idempotent-Replayed"))
462:func TestFailingPlansDoNotStarveTheOthers(t *testing.T) {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/schedule_test.go",
 "offset": 420,
 "limit": 120
}
```

#### Araç sonucu

```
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

### Araç çağrısı: Grep

```
{
 "pattern": "Idempotent-Replayed|stale|DBTimeout|Backoff",
 "path": "~/Desktop/case_study_claude/docs",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
docs/api.md:20:[Omitted long matching line]
docs/api.md:347:- `stale` (yalnızca `/events`, D31): sunucu veritabanını okuyamıyor; sayılar son okunanlardır. Bir kez gönderilir, ilk başarılı okumada alan kalkar. Normalde alan yoktur.
docs/architecture.md:492:| Sağlayıcı | 5xx, gecikme, 429, kabulden sonra zaman aşımı | Hata sınıfları ayrılır; bağlantı hataları da deneme sayılır. Backoff + jitter; 429'da max(`Retry-After`, backoff), toplam bekleme en fazla 5 dk. Retry'larda aynı anahtar ve aynı baytlar gönderilir; aynı anahtara farklı içerik 422'si `failed(payload_mismatch)` olur (R17, Y9). `Retry-After` yanıtın `Date` başlığına göre okunur; 409 (anahtar işleniyor) belirsiz sayılır; durum sorgusu slot almaz. |
docs/requirements.md:439:| **R17** | kısmi | (a)–(e) testli (TestClassifyFollowsD4, TestBackoffIsDeterministicAndBounded, TestRetryAfterIsHonored, TestRejectionIsNotRetried, TestPermanentFailureStopsAtSix). (f)'nin bağlantı hatası kısmı ve (g) Faz 5. |
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/generate.go",
 "offset": 40,
 "limit": 140
}
```

#### Araç sonucu

```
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
```

### Araç çağrısı: Grep

```
{
 "pattern": "record\\(|WithoutCancel|FailCanceled",
 "path": "~/Desktop/case_study_claude/backend/internal/llm/runner.go",
 "output_mode": "content",
 "-n": true,
 "-C": 2
}
```

#### Araç sonucu

```
180-	FailRejected      FailureKind = "rejected"
181-	FailAuth          FailureKind = "auth"
182:	FailCanceled      FailureKind = "canceled"
183-)
184-
--
283-		a.Model, a.Effort = r.cfg.Model, r.cfg.Effort
284-		// Recorded even when the client is gone, but never without a bound.
285:		recCtx, cancelRec := context.WithTimeout(context.WithoutCancel(ctx), RecordTimeout)
286-		err = rec(recCtx, a)
287-		cancelRec()
--
316-			return fail(FailRefused)
317-		case OutcomeCanceled:
318:			return fail(FailCanceled)
319-		case OutcomeRejected:
320-			if a.HTTPStatus == http.StatusUnauthorized {
--
342-			if err := sleep(stepCtx, wait); err != nil {
343-				if ctx.Err() != nil {
344:					return fail(FailCanceled)
345-				}
346-				return fail(FailTimeout)
```

### Araç çağrısı: Grep

```
{
 "pattern": "func Resolve",
 "path": "~/Desktop/case_study_claude/backend/internal/dispatch",
 "output_mode": "content",
 "-A": 30
}
```

#### Araç sonucu

```
backend/internal/dispatch/resolve.go:15:func Resolve(ctx context.Context, p *provider.Client, key, skip string) (status Status, reason, providerID string) {
backend/internal/dispatch/resolve.go-16-	s := p.Status(ctx, key)
backend/internal/dispatch/resolve.go-17-	switch {
backend/internal/dispatch/resolve.go-18-	case s.Err == nil && s.State == "accepted":
backend/internal/dispatch/resolve.go-19-		return Sent, "", s.ID
backend/internal/dispatch/resolve.go-20-	case s.Err == nil && s.State == "not_found" && skip != "":
backend/internal/dispatch/resolve.go-21-		return Skipped, skip, ""
backend/internal/dispatch/resolve.go-22-	case s.Err == nil && s.State == "not_found":
backend/internal/dispatch/resolve.go-23-		return Failed, "exhausted", ""
backend/internal/dispatch/resolve.go-24-	}
backend/internal/dispatch/resolve.go-25-	return Failed, "outcome_unknown", ""
backend/internal/dispatch/resolve.go-26-}
```

### Araç çağrısı: Grep

```
{
 "pattern": "crash_count",
 "path": "~/Desktop/case_study_claude/backend/internal/dispatch/queue.go",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
45:		crash_count = CASE WHEN m.status = ANY($6::text[]) THEN least(m.crash_count + 1, 5) ELSE m.crash_count END,
49:		m.attempts, m.crash_count, m.ambiguous OR m.crash_count > 0,
56:// retry messages, and in-flight ones whose lease expired (relet, crash_count
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/SendDashboard.vue",
 "offset": 260,
 "limit": 180
}
```

#### Araç sonucu

```
260	          </div>
261	          <div class="tile">
262	            <small>Sırada</small><strong>{{ fmt.format(k.c.pending + k.c.in_flight) }}</strong>
263	          </div>
264	          <div class="tile warn">
265	            <small>Tekrar denenecek</small><strong>{{ fmt.format(k.c.retry) }}</strong>
266	          </div>
267	          <div class="tile bad">
268	            <small>Başarısız</small><strong>{{ fmt.format(k.c.failed) }}</strong>
269	          </div>
270	          <div
271	            class="tile"
272	            title="İzni gönderim sırasında kalkan ya da adresi geçersiz çıkan kişiler"
273	          >
274	            <small>Atlandı</small><strong data-test="card-skipped">{{ fmt.format(k.c.skipped) }}</strong>
275	          </div>
276	        </div>
277	        <svg
278	          class="spark"
279	          :viewBox="`0 0 ${chart.w} ${chart.h}`"
280	          preserveAspectRatio="none"
281	          role="img"
282	          :aria-label="`${channelLabels[k.ch]}: saniyelik istek, sınır ${limit}`"
283	        >
284	          <line
285	            x1="0"
286	            :x2="chart.w"
287	            :y1="y(limit)"
288	            :y2="y(limit)"
289	            class="limit"
290	            data-test="rate-limit"
291	          />
292	          <path
293	            :d="area(k.ch)"
294	            class="area"
295	            :class="k.ch"
296	          />
297	          <path
298	            :d="line(k.ch)"
299	            class="line"
300	            :class="k.ch"
301	            data-test="rate-line"
302	          />
303	        </svg>
304	        <p class="muted num">
305	          Şu an {{ rate(k.c.requests_per_s) }} istek/sn · tepe {{ rate(k.peak) }} · sınır {{ limit }}/sn
306	        </p>
307	      </section>
308	    </div>
309	
310	    <!-- D30, R53: each text set counted on its own. -->
311	    <section
312	      v-if="snap && !snap.expanding && variantRows.length"
313	      class="card"
314	      data-test="variants"
315	    >
316	      <div class="card-head">
317	        <h2>Metin setleri</h2>
318	      </div>
319	      <div class="table-wrap">
320	        <table>
321	          <thead>
322	            <tr>
323	              <th>Set</th>
324	              <th>Toplam</th>
325	              <th>Gönderildi</th>
326	              <th>Başarısız</th>
327	              <th>Atlandı</th>
328	              <th>Dildeki pay</th>
329	            </tr>
330	          </thead>
331	          <tbody>
332	            <tr
333	              v-for="r in variantRows"
334	              :key="r.key"
335	            >
336	              <td>{{ r.label }}</td>
337	              <td>{{ fmt.format(r.c.total) }}</td>
338	              <td>{{ fmt.format(r.c.sent) }}</td>
339	              <td>{{ fmt.format(r.c.failed) }}</td>
340	              <td>{{ fmt.format(r.c.skipped) }}</td>
341	              <td>%{{ r.share }}</td>
342	            </tr>
343	          </tbody>
344	        </table>
345	      </div>
346	      <p
347	        v-if="variantRows.some((r) => r.key.endsWith('_b'))"
348	        class="muted"
349	        data-test="ab-note"
350	      >
351	        A/B testinde her kişi hep aynı kolda kalır; kollar her dilin kitlesini yaklaşık yarı yarıya böler. Kazanan seçilemez: sahte sağlayıcı açılma ya da tıklama verisi üretmiyor.
352	      </p>
353	    </section>
354	
355	    <section
356	      v-if="snap && !snap.expanding"
357	      class="card"
358	    >
359	      <div class="card-head">
360	        <h2>Sorunlar</h2>
361	        <span class="muted">Sağlayıcının "yavaşla" diyerek geri çevirdiği istek: {{ fmt.format(throttled) }}; her biri bekleme süresinden sonra yeniden denenir.</span>
362	      </div>
363	      <div
364	        v-if="Object.keys(snap.failure_reasons).length"
365	        class="reasons"
366	        data-test="failure-reasons"
367	      >
368	        <span class="label">Başarısızlık nedenleri</span>
369	        <span
370	          v-for="(n, reason) in snap.failure_reasons"
371	          :key="reason"
372	          class="chip bad"
373	        >{{ failureLabels[reason] ?? reason }}: {{ n }}</span>
374	      </div>
375	      <div
376	        v-if="Object.keys(snap.skip_reasons).length"
377	        class="reasons"
378	        data-test="skip-reasons"
379	      >
380	        <span class="label">Atlananlar</span>
381	        <span
382	          v-for="(n, reason) in snap.skip_reasons"
383	          :key="reason"
384	          class="chip"
385	        >{{ excludedLabels[reason] ?? reason }}: {{ n }}</span>
386	      </div>
387	      <p
388	        v-if="!Object.keys(snap.failure_reasons).length && !Object.keys(snap.skip_reasons).length"
389	        class="muted"
390	      >
391	        Başarısız ya da atlanan mesaj yok.
392	      </p>
393	      <details class="table">
394	        <summary>Ayrıntılı tablo</summary>
395	        <div class="table-wrap">
396	          <table>
397	            <thead>
398	              <tr>
399	                <th>Kanal</th>
400	                <th>Toplam</th>
401	                <th>Kuyrukta</th>
402	                <th>İşleniyor</th>
403	                <th>Tekrar denenecek</th>
404	                <th>Gönderildi</th>
405	                <th>Başarısız</th>
406	                <th>Atlandı</th>
407	                <th>İstek/sn</th>
408	                <th>Gönderildi/sn</th>
409	              </tr>
410	            </thead>
411	            <tbody>
412	              <tr
413	                v-for="r in rows"
414	                :key="r.name"
415	                :class="{ total: r.name === 'total' }"
416	                :data-test="`row-${r.name}`"
417	              >
418	                <td>{{ label(r.name) }}</td>
419	                <td>{{ r.total }}</td>
420	                <td>{{ r.pending }}</td>
421	                <td>{{ r.inFlight }}</td>
422	                <td>{{ r.retry }}</td>
423	                <td>{{ r.sent }}</td>
424	                <td>{{ r.failed }}</td>
425	                <td>{{ r.skipped }}</td>
426	                <td>{{ rate(r.requestsPerSecond) }}</td>
427	                <td>{{ rate(r.sentPerSecond) }}</td>
428	              </tr>
429	            </tbody>
430	          </table>
431	        </div>
432	        <p class="muted">
433	          Hız sınırı: kanal başına saniyede {{ limit }} istek; tekrar denemeler de bu sınırdan pay alır.
434	        </p>
435	      </details>
436	    </section>
437	  </section>
438	</template>
439	
```

### Araç çağrısı: Grep

```
{
 "pattern": "close|stale|güncellenemiyor",
 "path": "~/Desktop/case_study_claude/web/src/__tests__/send-flow.spec.ts",
 "output_mode": "content",
 "-n": true,
 "-C": 3
}
```

#### Araç sonucu

```
101-class FakeSource {
102-  static all: FakeSource[] = []
103-  url: string
104:  closed = false
105-  onerror: (() => void) | null = null
106-  private handlers: Record<string, ((e: MessageEvent) => void)[]> = {}
107-  constructor(url: string) {
--
117-  fail() {
118-    this.onerror?.()
119-  }
120:  close() {
121:    this.closed = true
122-  }
123-}
124-
--
308-    source?.emit(snapshot({ seq: 2, status: 'completed_with_failures', progress: 1 }))
309-    await flushPromises()
310-    expect(w.find('[data-test="finished"]').text()).toContain('Hatalarla tamamlandı')
311:    // Audit, group 3: nothing changes after the end, so the stream is closed.
312:    expect(source?.closed).toBe(true)
313-  })
314-
315-  // Audit, group 3: when the server cannot read the database the last
--
324-    source?.emit(snapshot())
325-    await flushPromises()
326-    expect(w.find('[data-test="row-sms"]').text()).toContain('82.4')
327:    source?.emit({ ...snapshot({ seq: 2 }), stale: true } as Partial<Snapshot>)
328-    await flushPromises()
329-    const conn = w.find('[data-test="connection"]').text()
330-    expect(conn).not.toContain('Canlı')
331:    expect(conn).toContain('güncellenemiyor')
332-    expect(w.find('[data-test="row-sms"]').text()).not.toContain('82.4')
333:    expect(source?.closed).toBe(false)
334-    source?.emit(snapshot({ seq: 3 }))
335-    await flushPromises()
336-    expect(w.find('[data-test="connection"]').text()).toContain('Canlı')
--
468-    made[0]?.emit(snapshot({ seq: 7 }))
469-    made[0]?.fail()
470-    expect(states.at(-1)).toBe('reconnecting')
471:    expect(made[0]?.closed).toBe(true)
472-    for (let i = 0; i < 4; i++) {
473-      vi.advanceTimersByTime(2000)
474-      made.at(-1)?.fail()
--
480-    expect(got).toEqual([7, 1])
481-    expect(states.at(-1)).toBe('live')
482-    stop()
483:    expect(made.at(-1)?.closed).toBe(true)
484-  })
485-})
```

### Araç çağrısı: Grep

```
{
 "pattern": "ExpandWith|NewBackoff|safeRound|panick",
 "path": "~/Desktop/case_study_claude/backend",
 "glob": "*_test.go",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/api/schedule_test.go:481:	b := campaign.NewBackoff()
```

### Araç çağrısı: Grep

```
{
 "pattern": "func |ReplaceAttr",
 "path": "~/Desktop/case_study_claude/backend/internal/logx",
 "glob": "*.go",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/logx/logx.go:39:func New(w io.Writer, level, service string) (*slog.Logger, error) {
backend/internal/logx/logx.go:44:	h := slog.NewJSONHandler(w, &slog.HandlerOptions{Level: lvl, ReplaceAttr: redact})
backend/internal/logx/logx.go:49:func ParseLevel(s string) (slog.Level, error) {
backend/internal/logx/logx.go:64:func IsSensitiveKey(key string) bool {
backend/internal/logx/logx.go:69:func IsPersonalKey(key string) bool {
backend/internal/logx/logx.go:73:func redact(groups []string, a slog.Attr) slog.Attr {
backend/internal/logx/logx.go:96:func MaskPersonal(s string) string {
backend/internal/logx/logx_test.go:11:func TestSecretsAreRedacted(t *testing.T) {
backend/internal/logx/logx_test.go:50:func TestPersonalDataIsMasked(t *testing.T) {
backend/internal/logx/logx_test.go:100:func TestMaskPersonal(t *testing.T) {
backend/internal/logx/logx_test.go:117:func TestParseLevel(t *testing.T) {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/logx/logx.go",
 "offset": 60,
 "limit": 60
}
```

#### Araç sonucu

```
60		return 0, fmt.Errorf("invalid LOG_LEVEL %q: want debug, info, warn or error", s)
61	}
62	
63	// IsSensitiveKey reports whether an attribute key is treated as a credential.
64	func IsSensitiveKey(key string) bool {
65		return credentialKey.MatchString(key)
66	}
67	
68	// IsPersonalKey reports whether an attribute key is treated as personal data.
69	func IsPersonalKey(key string) bool {
70		return personalKey.MatchString(key)
71	}
72	
73	func redact(groups []string, a slog.Attr) slog.Attr {
74		kind := a.Value.Kind()
75		if kind == slog.KindBool || kind == slog.KindGroup {
76			return a // flags such as anthropic_api_key_set, and groups (their attributes come one by one)
77		}
78		if IsSensitiveKey(a.Key) && (kind == slog.KindString || kind == slog.KindAny) {
79			return slog.String(a.Key, Redacted)
80		}
81		personal := IsPersonalKey(a.Key)
82		for _, g := range groups {
83			personal = personal || IsPersonalKey(g)
84		}
85		if !personal {
86			return a
87		}
88		if kind == slog.KindAny {
89			return slog.String(a.Key, Redacted) // a struct or a list: nothing safe to keep
90		}
91		return slog.String(a.Key, MaskPersonal(a.Value.String()))
92	}
93	
94	// MaskPersonal masks an e-mail address or a phone number for a log line. Any
95	// other value is replaced with [REDACTED].
96	func MaskPersonal(s string) string {
97		if at := strings.LastIndexByte(s, '@'); at > 0 {
98			first, _ := utf8.DecodeRuneInString(s)
99			return string(first) + "***" + s[at:]
100		}
101		digits := 0
102		for _, r := range s {
103			switch {
104			case r >= '0' && r <= '9':
105				digits++
106			case !strings.ContainsRune("+ -()", r):
107				return Redacted // not a phone number
108			}
109		}
110		if digits < 4 {
111			return Redacted
112		}
113		var b strings.Builder
114		seen := 0
115		for _, r := range s {
116			if r >= '0' && r <= '9' {
117				seen++
118				if seen <= digits-2 {
119					b.WriteByte('*')
```

### Araç çağrısı: Grep

```
{
 "pattern": "contentDirty",
 "path": "~/Desktop/case_study_claude/web/src/components/ContentEditor.vue",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
134:  store.contentDirty = v
137:  store.contentDirty = false
```

### Araç çağrısı: Grep

```
{
 "pattern": "v-html|innerHTML|insertAdjacentHTML|\\.length\\b|toLowerCase|toUpperCase|\\.trim\\(",
 "path": "~/Desktop/case_study_claude/web/src",
 "glob": "{components/{SegmentPanel,ContentPanel,ErrorBanner,SendDialog,ApprovalPanel,SchedulePanel,SendDashboard}.vue,views/CampaignView.vue,stores/campaign.ts,api/client.ts}",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu (hata)

```
Search failed — ripgrep rejected the pattern, glob, or file type without searching:
rg: error parsing glob '{components/{SegmentPanel,ContentPanel,ErrorBanner,SendDialog,ApprovalPanel,SchedulePanel,SendDashboard}.vue,views/CampaignView.vue,stores/campaign.ts,api/client.ts}': nested alternate groups are not allowed
```

### Araç çağrısı: Grep

```
{
 "pattern": "v-html|innerHTML|insertAdjacentHTML|\\.length\\b|toLowerCase|toUpperCase|\\.trim\\(",
 "path": "~/Desktop/case_study_claude/web/src",
 "glob": "!**/__tests__/**",
 "output_mode": "content",
 "-n": true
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
web/src/components/SendDashboard.vue:312:      v-if="snap && !snap.expanding && variantRows.length"
web/src/components/SendDashboard.vue:364:        v-if="Object.keys(snap.failure_reasons).length"
web/src/components/SendDashboard.vue:376:        v-if="Object.keys(snap.skip_reasons).length"
web/src/components/SendDashboard.vue:388:        v-if="!Object.keys(snap.failure_reasons).length && !Object.keys(snap.skip_reasons).length"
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

### Araç çağrısı: SubagentHandback

```
{
 "message": "Kapsam: dev/faz-5'teki commit'lenmemiş değişiklikler (akış denetimi, gruplar 1-3). 28 dosyaya baktım: 12 backend kod dosyası, 7 test dosyası, 9 web kod dosyası. Diff'i göremediğim için değişen bölgeleri çevredeki kodla ve testlerle karşılaştırarak okudum.\n\nKritik ve yüksek bulgu yok. 7 orta, 10 düşük bulgu var.\n\n| # | Önem | Kural | Dosya:satır | Bulgu |\n|---|---|---|---|---|\n| 1 | orta | ek (dayanıklılık) | backend/internal/worker/run.go:101,106-113; backend/internal/campaign/expand.go:36-52; backend/internal/campaign/schedule.go:135-146 | Panik tur başına yakalanıyor, kampanya başına değil. Panik yapan kampanya backoff'a girmiyor ve arkasındakilerin hepsi aç kalıyor |\n| 2 | orta | ek (yanıltan arayüz, R20a) | web/src/components/SendDashboard.vue:33, 305, 426-427 | Bitişte akış kapanınca son hız değerleri ekranda donuyor. Tamamlanmış kampanyada \"Şu an 88.0 istek/sn\" kalıyor |\n| 3 | orta | 2 / ek (D5) | backend/internal/segment/compile.go:58-67, 69-74, 91-98 | Geçersiz operatör yalnızca `language` için FALSE oluyor. `city` için IN, sayım alanları için `>=` olarak derleniyor |\n| 4 | orta | ek (yanlış kampanya) | web/src/views/CampaignView.vue:32-36, 40-41 | Bileşen id değişince yeniden kullanılıyor; `editingBrief`, `draftBrief` ve `saveError` sıfırlanmıyor. A'nın brief taslağı B'ye kaydedilebilir |\n| 5 | orta | 4 / ek (kira) | backend/internal/dispatch/dispatcher.go:136-144 | `safeRound` panikte kiralanan partiyi bırakmıyor. Kira dolunca bütün partinin crash_count'u artıyor; 5 tekrar sonunda masum mesajlar `failed(exhausted)` oluyor |\n| 6 | orta | ek (canlı durum) | backend/internal/live/live.go:262 | `Read`'in zaman sınırı yok. Yanıt vermeden asılı kalan bir DB'de bayat işareti hiç yayımlanmıyor ve pano \"Canlı\" demeye devam ediyor |\n| 7 | orta | 7 | backend/internal/dispatch/hardening_test.go; backend/internal/segment/segment_test.go:291-308 | Yeni davranışların bir kısmının testi yok: ExpandWith ve Backoff, dispatcher paniği, Prepare hatasında poll beklemesi, Apply/Prepare zaman sınırı, encode/body hatasının tek mesajı düşürmesi, geçersiz operatör |\n| 8 | düşük | ek (çökme) | backend/internal/dispatch/dispatcher.go:199, 225 | `c.send` ve `c.settle` goroutine'leri recover'ın kapsamında değil |\n| 9 | düşük | 5 (D9) | backend/internal/campaign/backoff.go:32 | Backoff kararı `time.Now` ile veriliyor, `clock.app_now()` ile değil |\n| 10 | düşük | ek (bellek) | backend/internal/campaign/backoff.go:53-73 | Hiç başarılı olmayan kampanyanın kaydı haritadan hiç silinmiyor |\n| 11 | düşük | 6 / ek | backend/internal/dispatch/dispatcher.go:185-196, 204-213 | Normal kapanışta \"prepare failed\" ve \"reserve failed\" ERROR olarak loglanıyor |\n| 12 | düşük | 4 | web/src/components/SendDialog.vue:114-123 | 409 hatası gösterilirken \"Gönderimi başlat\" hâlâ tıklanabilir |\n| 13 | düşük | ek (arayüz) | web/src/views/CampaignView.vue:225-229 | VERSION_CONFLICT'te düğme \"Tekrar dene\" diyor ama yalnızca yeniden yüklüyor; kayıt tekrarlanmıyor |\n| 14 | düşük | 7 | backend/internal/dispatch/hardening_test.go:29-33 | Zamanlama için `time.Sleep(time.Second)` var; partinin hemen bırakıldığı doğrulanmıyor |\n| 15 | düşük | 4 (D4), olası | backend/internal/dispatch/prepare.go:181-185 | Saklı render'ı olan belirsiz bir mesajda `body` hatası, sağlayıcıya sorulmadan `failed(render_limit)` yazıyor |\n| 16 | düşük | ek, olası | web/src/views/CampaignView.vue:72-74 | `beforeunload` yalnızca `preventDefault` çağırıyor; `returnValue` atanmıyor |\n| 17 | düşük | 6, olası | backend/internal/worker/run.go:109; dispatcher.go:139 | Panik değeri `fmt.Sprint(r)` ile maskesiz loglanıyor (`panic` anahtarı logx'in kişisel veri listesinde yok) |\n\n**Bulguların açıklamaları**\n\n- **#1, run.go:101 / expand.go:36-52 / schedule.go:135-146:** `guard` her döngü turunun bütününü sarıyor. `expandOne`, `Enqueue` ya da `freezeAudiences` içinde kampanya X için deterministik bir panik olursa panik `ExpandWith`'ten dışarı çıkar ve `b.failed(X)` hiç çağrılmaz. Sorgu `ORDER BY send_started_at ... LIMIT 1` (planlarda `ORDER BY send_at`) olduğu için her 200 ms'de (planlarda her saniyede) yine X seçilir. X'in arkasındaki hiçbir kampanya genişletilmez ya da başlatılmaz; log her turda yığın izi basar. Denetimin \"tek bozuk kampanya ötekileri tutmaz\" hedefi panik yolunda sağlanmıyor (R14a, D28). Düzeltme yönü: recover'ı kampanya başına çalışan koda (`expandOne`, `startScheduled`) taşıyıp paniği o kampanyanın hatası saymak ve backoff'a yazmak.\n- **#2, SendDashboard.vue:33:** `completed` ya da `completed_with_failures` anlık görüntüsü gelince `stop()` EventSource'u kapatıyor. Hızlar ise 5 sn'lik pencereden hesaplanıyor (live.go:110-116). Son mesajlar o pencerede olduğu için son görüntüdeki `requests_per_s` ve `sent_per_s` sıfır değil. Önceden akış açık kaldığından değerler 0'a iniyordu; şimdi 305. satır ve tablo (426-427) bitmiş kampanyada kalıcı olarak \"Şu an 88.0 istek/sn\" gösteriyor. Düzeltme yönü: bitmiş durumda hızları \"—\" ya da 0 göstermek, ya da akışı hızlar sıfırlanana kadar açık tutmak.\n- **#3, compile.go:58-98:** Operatör kontrolü yalnızca `language` için var. `{Field:\"city\", Op:\"eq\"}` 69-74'te `u.city_code = ANY(...)` olarak, `{Field:\"purchase_count\", Op:\"gt\"}` gibi bir sayım koşulu da 91-98'de `>=` olarak derleniyor. Yani kayıt defterine uymayan bir kural \"kimseyi seçmez\" yerine bir kitle seçiyor; bu, yorumdaki sözle (52. satır) ve D5'le çelişiyor. İzin filtresi yine uygulandığı için izinsiz alıcı yok, ama kitle istenenden geniş olabilir. Test (segment_test.go:291-308) bu durumu içermiyor ve yalnızca metinde \"FALSE\" arıyor, DB sayımına bakmıyor. Düzeltme yönü: `c.Op`'u `f.Ops` beyaz listesine karşı kontrol edip uymazsa FALSE döndürmek ve test vektörlerine geçersiz operatör satırlarını eklemek.\n- **#4, CampaignView.vue:32-36:** Rota `/kampanyalar/:id` tek bileşen kaydı ve `RouterView`'da key yok, yani CampaignView id değişince yeniden kullanılıyor. `store.load` detail'i null yapıyor; bu yüzden alt panelleri yeniden kuruluyor ama sayfanın kendi `editingBrief` ve `draftBrief` durumu kalıyor. Senaryo: kullanıcı A'nın brief'ini düzenlerken tarayıcı geçmişinden doğrudan B'ye atlıyor (A, liste, B; geri menüsünden A ya da B). Guard'daki onayı kabul ediyor. B açılınca editör A'nın taslağıyla görünüyor; \"Kaydet\" A'nın metnini B'ye PATCH ediyor. `saveError` da B'ye taşınıyor. Bu, denetim grubu 2'nin \"yanlış kampanya\" hedefini bozuyor. Düzeltme yönü: id watcher'ında sayfanın yerel düzenleme durumunu sıfırlamak ya da `<RouterView>`'a rota parametresiyle key vermek.\n- **#5, dispatcher.go:136-144:** Yorum \"kiralanan mesajların kirası dolar ve yeniden alınır\" diyor. Ama `leaseSQL` (queue.go:45) kirası dolan her mesajın crash_count'unu artırıyor. `Prepare`'de ya da `round`'un başka bir yerinde tekrarlanan bir panik olursa aynı parti (en eski mesajlar önce) 5 kez kiralanıp düşer. Sonra `Prepare` hepsini `settle`'a verir. `Resolve`, sağlayıcıda kaydı olmayan mesaj için `failed(exhausted)` döner. Partideki tek bir bozuk mesaj, hiç gönderilmemiş 63 mesajı başarısız yapar (veri ve gönderim kaybı; D1, S38). Düzeltme yönü: recover içinde kiralanan partiyi token'la `Release` etmek; bunun için round'un kiraladığı id'ler recover'a görünür olmalı.\n- **#6, live.go:262:** `Read(ctx, h.db, ...)` poller'ın iptal edilmeyen bağlamıyla çalışıyor ve kodda statement_timeout yok (grep). Yanıt vermeden asılı kalan bir DB'de (bağlantı kopmadan bölünen ağ ya da tükenen havuz) hata gelmez, `Stale` yayımlanmaz ve pano donmuş sayılarla \"Canlı\" der. Bu, denetim grubu 3'ün kapattığını söylediği durumun ta kendisi; dispatcher'a DBTimeout eklendi, hub'a eklenmedi. Düzeltme yönü: `once`'taki okumayı birkaç poll aralığıyla sınırlamak; süre dolarsa bayat sayılsın.\n- **#7, testler:** `ExpandWith`'in backoff'lu atlaması ve `Backoff`'un ikiye katlama ve 5 dk tavanı için test yok (grep: `NewBackoff` yalnızca schedule_test.go:481'de geçiyor). `safeRound` panik kurtarması, `Prepare` hatasında poll beklemesi, Apply ve Prepare zaman sınırı, encode/body hatasının yalnızca o mesajı düşürmesi de testsiz. Sınır aşan render'ın tek mesajı düşürmesi zaten `TestPrepareFailsWhatCannotFit` ile vardı. Approval ve Schedule panellerinin 409'da yeniden yükleme sunması da testsiz; yalnızca Send için var. R43e. Düzeltme yönü: her biri için önce kırmızı olan bir davranış testi yazmak.\n- **#8, dispatcher.go:199,225:** `Provider.Send`, `Classify`, `Decide` ya da `Resolve`'daki bir panik worker sürecini öldürür. kill -9 senaryoları bunu tolere ediyor, ama denetim \"bir kampanya worker'ı düşürmez\" diyor. Düzeltme yönü: goroutine gövdelerine de recover koymak ya da bilinçli sınırı D'ye yazmak.\n- **#9, backoff.go:32:** Bekleme kararı süreç saatiyle veriliyor. `testdb.Advance` ya da `FastForward` ile ileri sarılan testlerde backoff ilerlemez; zaman zaman kararlarının `clock.app_now()` ile verilmesi kuralından da (D9) sapıyor. Dispatcher'ın yerel temposu gibi bilinçli bir istisnaysa DECISIONS'a yazılmalı.\n- **#10, backoff.go:53-73:** Başka bir worker'ın genişlettiği ya da başka yoldan durumu değişen bir kampanyanın kaydı süreç ömrü boyunca haritada kalıyor. Büyüme yalnızca başarısız kampanya sayısıyla sınırlı, ama budama yok. Düzeltme yönü: süresi çoktan geçmiş kayıtları `waiting()` içinde silmek.\n- **#11, dispatcher.go:185-196, 204-213:** `pctx` ve `reserve` istek bağlamından türüyor. Kapanış sırasında iptal gelince `prepare failed` ve `reserve failed` ERROR seviyesinde loglanıyor; bu, gerçek arızaları gölgeler. Düzeltme yönü: `ctx.Err() != nil` ise sessizce bırakmak.\n- **#12, SendDialog.vue:114-123:** 409 sonrasında \"Tekrar dene\" gizleniyor ama onay düğmesi aynı isteği aynı anahtarla tekrar gönderebiliyor (D13 kaydı yok, yine 409 döner). Zararı yok ama \"tekrar etme\" niyetini delik bırakıyor. Düzeltme yönü: 409 gösterilirken onay düğmesini kapatmak.\n- **#13, CampaignView.vue:225-229:** Brief kaydı çakışınca düğme \"Tekrar dene\" diyor ama `reload` çağırıyor. Taslak editörde kalıyor; kullanıcı kaydının tekrarlandığını sanabilir. Düzeltme yönü: ErrorBanner'ın yeni `reload` prop'unu (\"Güncel hâlini yükle\") kullanmak.\n- **#14, hardening_test.go:29:** Test 1 sn uyuyup `n > 25` gibi gevşek bir üst sınırla sayıyor. Mesajların gerçekten `Release` edildiği (kira dolmasını beklemediği, crash_count'un artmadığı) doğrulanmıyor. Düzeltme yönü: DB'de `crash_count = 0` ve `lease_token IS NULL` koşullarına bakmak.\n- **#15, prepare.go:181-185:** `m.Rendered != nil` olan bir mesaj daha önce denenmiş olabilir (`Ambiguous`). Saklı JSON bozuksa `body` hatası mesajı doğrudan `failed(render_limit)` yapıyor. İzin kalkması yolunun aksine sağlayıcıya sorulmuyor (D4). Pratikte olası değil, çünkü saklı JSON `encode` ile yazıldı. Düzeltme yönü: belirsiz mesajı `settle`'a vermek.\n- **#16, CampaignView.vue:72-74:** Bazı tarayıcılar (eski Safari ve Firefox) sorma penceresini yalnızca `e.returnValue` atanınca gösterir. Düzeltme yönü: `returnValue = ''` da atamak.\n- **#17, run.go:109:** Panik değeri herhangi bir metin olabilir (bir hata sarmasındaki adres ya da mesaj metni dahil) ve maskelenmiyor. Şu an kişisel veri içeren bir panik kaynağı görmedim, bu yüzden \"olası\". R36e. Düzeltme yönü: panik değerini `logx.MaskPersonal`'dan geçirmek ya da yalnızca türünü loglamak.\n\nEk gözlem (bulgu sayılmadı): `settleAnswer` (campaign.ts:65-71) tekrar edilen yanıtta `refresh()`'in hatasını yutuyor. Okuma başarısız olursa ekranda eski detail kalıyor; sonraki eylem 409 alır ve kullanıcı yeniden yükleme yoluna yönlenir. Kabul edilebilir.\n\n**Kural bazında durum**\n\n1. **Rune ile sayım: temiz.** Değişen web dosyalarında `.length` yalnızca dizi uzunluklarında geçiyor; sayımlar `countRunes` ile yapılıyor (ApprovalPanel, CampaignView). Backend'de değişen dosyalarda metin sayımı yok.\n2. **Parametreli segment SQL'i: bulgu var (#3).** Parametre tarafı temiz: compile.go'da yalnızca sabit parçalar ve `b.Arg` var; `FALSE` literal'i sabit. expand.go:78-80 ve schedule.go:123-125 (`id <> ALL($2::uuid[])`) parametreli. Sorun beyaz liste kontrolünde: operatör kayıt defterine karşı doğrulanmıyor.\n3. **LLM çıktısı ve escape: temiz.** Değişen Vue dosyalarında `v-html`, `innerHTML` ya da `insertAdjacentHTML` yok; ErrorBanner ve SendDashboard metin interpolasyonu kullanıyor. generateSegment'teki değişiklik doğrulama yolunu etkilemiyor; iptal `llmError` ile `FailCanceled`'dan `context.Canceled`'a, oradan 503 UNAVAILABLE'a gidiyor, ve kira `release` ile `WithoutCancel` altında bırakılıyor.\n4. **Idempotency ve CAS: bulgu var (#12, #15).**\n   - D13: `replayed()` başlık haritasını kopyalıyor; saklı gövde bayt bayt aynı, başlık yalnızca yanıtta ekleniyor. schedule_test.go:447-455 hem baytları hem başlığı doğruluyor.\n   - D8: startScheduled'daki `FOR UPDATE SKIP LOCKED` kilidi ve ardından gelen durum koşullu UPDATE korunuyor; Unschedule ile yarışta biri geçiyor.\n   - Release, render_limit ve skip yazımları token koşullu.\n   - Apply'ın zaman sınırı sonrası `alreadyWritten` kontrolü korunuyor.\n5. **Retry-After ve zaman: bulgu var (#9).** Backoff süreç saatiyle çalışıyor. 429, Retry-After ve D4 sınıflandırması değişmedi; Reserve zaman aşımında tüketilmiş ama kullanılmamış slotlar yalnızca kapasite kaybı, hız sınırını aşmıyor.\n6. **Loglarda kişisel veri: olası bulgu (#17, #11).** Yeni log satırları yalnızca `campaign_id`, `message_id`, `channel` ve hata metni taşıyor. live.go:268 `err.Error()` içeriyor; pgx'in `Error()`'ı DETAIL alanını içermiyor. HTTP yanıtlarına yeni bir sızıntı eklenmemiş.\n7. **Testler: bulgu var (#7, #14).** `.skip`, `.only` ya da koşulsuz `t.Skip` yok (audit.spec.ts, send-flow.spec.ts, yeni Go testleri). Gevşetilmiş assert görmedim. Eksik testler ve bir `time.Sleep` var.\n\nEk bakılanlar:\n- `live.Hub` kilidi: `publish` h.mu altında. Kanal tamponu 1 ve önce boşaltılıyor, bu yüzden gönderim bloklamaz; kilitlenme yok.\n- `Backoff`: mutex'li ve her döngünün kendi örneği var; yarış yok.\n- R14a: gönder yolu değişmedi.\n- live.ts: callback içinde `stop()` çağrısı güvenli; `stopped` bayrağı yeniden bağlanmayı engelliyor.\n\n**Doğrulanamayanlar**\n\n- #5'teki partinin her seferinde aynı mesajları içerip içermediği `leaseSQL`'in sıralamasına bağlı. Ben sıralamayı \"en eski önce\" varsaydım; çalışma zamanında doğrulanmalı.\n- #4'teki geçmişten doğrudan atlamanın bileşeni gerçekten yeniden kullandığını Vue Router'ın çalışma zamanı davranışından çıkardım; bir Vitest senaryosuyla kesinleştirilebilir.\n- #6'daki asılı DB davranışı pgx havuz ayarlarına ve TCP keepalive'a bağlı; bunlar kodda görünmüyor.\n- `TestAFailingReservationDoesNotSpin` ile `TestALoopSurvivesAPanic`'in CI'nın yavaş runner'ında kararlı kalıp kalmayacağı.\n- `beforeunload` iletişim kutusunun hangi tarayıcılarda çıktığı (#16).\n\nİlgili dosyalar:\n- ~/Desktop/case_study_claude/backend/internal/worker/run.go\n- ~/Desktop/case_study_claude/backend/internal/campaign/backoff.go\n- ~/Desktop/case_study_claude/backend/internal/campaign/expand.go\n- ~/Desktop/case_study_claude/backend/internal/campaign/schedule.go\n- ~/Desktop/case_study_claude/backend/internal/segment/compile.go\n- ~/Desktop/case_study_claude/backend/internal/dispatch/dispatcher.go\n- ~/Desktop/case_study_claude/backend/internal/dispatch/prepare.go\n- ~/Desktop/case_study_claude/backend/internal/live/live.go\n- ~/Desktop/case_study_claude/backend/internal/dispatch/hardening_test.go\n- ~/Desktop/case_study_claude/backend/internal/segment/segment_test.go\n- ~/Desktop/case_study_claude/web/src/components/SendDashboard.vue\n- ~/Desktop/case_study_claude/web/src/components/SendDialog.vue\n- ~/Desktop/case_study_claude/web/src/views/CampaignView.vue"
}
```

#### Araç sonucu

```
{"success":true,"message":"Report delivered to your caller."}
```
