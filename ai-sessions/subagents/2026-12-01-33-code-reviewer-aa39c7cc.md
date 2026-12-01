# Ajan 33: code-reviewer — Review the M4 UI changes

Başlangıç 2026-12-01 05:42:34 · model claude-opus-5-5 · ana oturumdaki çağrı `toolu_01UjjRCQGDX2HMt7xs9Mekre`

## Görev · 2026-12-01 05:42:34

Phase 5, milestone M4 (UI): review the uncommitted changes in this repo against the project checklist (CLAUDE.md "Değişmez kurallar" and your agent checklist). You cannot run commands; read the files directly. Compare with the last commit's state where useful (the files below changed since commit e1df6e0 on branch dev/faz-5).

Changed files:
- backend/internal/segment/validate.go (new `longLists` check: a list longer than the schema's maxItems is refused with OUT_OF_RANGE at /conditions/i/values BEFORE canonicalize folds duplicates; R3c)
- backend/internal/segment/segment_test.go ("too many values" case: 51 × "istanbul")
- web/src/App.vue (meta load error banner with retry, R39a; global `button { white-space: nowrap }`; header gap)
- web/src/components/BriefEditor.vue (counts the trimmed brief like the server, shows what is wrong under the field, server refusal under the field; R1b)
- web/src/views/NewCampaignView.vue (BRIEF_* codes and /brief field errors go under the field, others to the banner; retry only for NETWORK/UNAVAILABLE/INTERNAL with the same Idempotency-Key; R39b/c)
- web/src/components/ErrorBanner.vue (retry button data-test; NEW: RATE_LIMITED wait counted down from params.retry_after and the banner hides when it reaches 0; R36g)
- web/src/components/ContentEditor.vue ("kalan N" / "{limit} sınırını N aşıyor" per field; reports unsaved edits through store.contentDirty; R8d)
- web/src/stores/campaign.ts (contentDirty ref)
- web/src/components/ApprovalPanel.vue (approve disabled while content edits are unsaved; notice)
- web/src/components/SegmentPanel.vue ("Tekrar dene" after a failed value save re-saves the same values instead of generating a new rule; R39f)
- web/src/components/ContentPanel.vue (NEW: discarded-draft note chosen by the attempt's reason via discardText; actions row wraps)
- web/src/i18n/tr.ts (NEW discardText: retryable_error/timeout → "yarıda kesildi", otherwise "geçersizdi")
- CSS only (narrow screens, 320–375 px): web/src/components/LLMCallsPanel.vue, ProviderBadge.vue, RecipientPreview.vue, SegmentValueForm.vue, SendDashboard.vue (sticky first column in the horizontally scrolling stats table), SendDialog.vue, web/src/views/CampaignListView.vue, web/src/views/CampaignView.vue
- Tests: web/src/__tests__/ui-gaps.spec.ts (new file), web/src/__tests__/content-stream.spec.ts, web/src/__tests__/segment-generate.spec.ts

Focus especially on:
1. R30b: no v-html/innerHTML; LLM text and recipient data only via text interpolation.
2. Idempotency: does the new-campaign retry really reuse the same Idempotency-Key, and is a NEW key used when the brief changes after a failure (a retry with a changed body and the old key would get IDEMPOTENCY_KEY_REUSED or replay the old request)? Check NewCampaignView.vue and the API client.
3. Version checks (If-Match) in the channel toggle and segment re-save paths.
4. Character counting: BriefEditor and ContentEditor must count runes of NFC text, never .length; trimming with trimSpace, never .trim(); no toLowerCase/toUpperCase.
5. ErrorBanner countdown: timer leaks (cleared on unmount and on error change?), behaviour when the same error object is set again, when retry_after is missing/non-numeric, and whether a parent that renders its own wrapper around the banner (e.g. SegmentPanel's data-test="segment-error" div, ContentPanel's data-test="content-error") leaves stale content visible after the banner hides.
6. contentDirty: is it reset correctly (unmount, campaign change, after save, after a new generation)? Could it block approval forever or let unsaved overflowing text be approved?
7. longLists in validate.go: correct JSON pointer, params, and that it cannot be bypassed (e.g. by values that are not strings, or ops with a different max); parameterized SQL rules untouched.
8. Weakened or meaningless tests (R43e): tests that would pass without the fix, fake timers restored, assertions that check behaviour rather than implementation.

Report findings by severity (critical, high, medium, low) with file:line and a concrete failure scenario for each. Do not modify files.

## Görev · 2026-12-01 05:42:34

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
scripts/                 smoke.sh, api-smoke.sh, send-check.sh, chaos.sh, scale-check.sh, smoke-live.sh, image-scan.sh (+ image-scan/ istisnaları), verify.sh, clean-clone-check.sh, secrets-scan.sh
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
| `make send-check CAMPAIGN=<id>` | Biten gönderimi sağlayıcının kayıtlarıyla karşılaştırır: dashboard'daki gönderildi = sağlayıcının kabulü, çift yok, sağlayıcının kendi 429'u yok. Bir çökmeden sonra `CRASH=1`, sağlayıcı ya da veritabanı kesintisinden sonra `OUTAGE=1`: istek ile deneme farkı nedeniyle bilgi olarak yazılır, kayıp ve çift kontrolleri kesin kalır |
| `make metrics` | Çalışan api ve worker'ın `scc_` metriklerini basar (iç ağ; seri listesi `docs/api.md`) |
| `make chaos [STEP=...]` | Çalışan yığını bilerek bozar: hız ölçümü (iki worker, iki kampanya), worker'ı öldürme, sağlayıcı ve veritabanı kesintisi, %100 hata; her adım send-check'le biter (D26) |
| `make provider-faults P5XX=40` | mock-provider'ı verilen hata yüzdeleriyle yeniden oluşturur (P5XX, P429, PTIMEOUT); verilmeyen varsayılana döner |
| `make scale-check` | 100.000 kullanıcılık ayrı bir compose projesinde sayım ve kuyruğa alma sürelerini ölçer (R37b) |
| `make image-scan` | Yığının imajlarını Trivy ile tarar (ağ gerekir): düzeltmesi olan CRITICAL bulguda kırmızı, HIGH'lar listelenir; kabul edilen istisnalar gerekçeleriyle `scripts/image-scan/<servis>.ignore`'da (R36a) |
| `make smoke-live` | Key varsa örnek brief'in kitle ve içerik adımlarını gerçek Claude API'siyle koşar, her çağrıyı raporlar (R28f); key yoksa 2 ile çıkar. Mock'a karşı kuru koşu: `SMOKE_LIVE_DRY_RUN=1` |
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
| `verify` | Skill; `/verify` ile kullanıcı çağırır; Claude Code'un yerleşik `/verify`'ının yerine geçer | Faz sonu doğrulaması: `make lint`, `make test`, yığın (`make up`, her servisin health durumu, `make smoke`), örnek brief'le API smoke (`scripts/api-smoke.sh`; yoksa "yok"). İlk hatada durur, hatayı gösterir; sonucu kısa tabloyla raporlar | `TestVerifyScript` (sahte make ve docker ile 6 senaryo), `TestSkillFrontmatter`, `TestVerifySkill` | 2026-11-30: Faz 4 kapanışında `make verify` 4/4: lint 64 sn, test 85 sn, yığın 8 sn, api-smoke 139 sn (örnek brief, demo brief ve bütün seed, üçünde send-check) |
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
- [Dev environment quirks](dev-env-quirks.md) — Docker DNS needs --dns 8.8.8.8 for go mod tidy; bash-guard blocks dot-glob/env-name/API-key-variable text; hidden browser pane needs resize_window; CI runner ~3x slower than the Mac; faz-4 branch and tag share a name (use full refs)
- [Milestone workflow](milestone-workflow.md) — tests red first, code-reviewer before commit, user picks fixes, push faz-4, report CI
```

## Ajan · 2026-12-01 05:42:36

Önce gereksinim ve karar belgelerinin ilgili kısımlarını ve değişen dosyaları okuyorum.

### Araç çağrısı: Grep

```
{
 "pattern": "R3c|R1b|R39|R36g|R8d|R30b|R33|R3\\b|R3[a-z]",
 "path": "~/Desktop/case_study_claude/docs/requirements.md",
 "output_mode": "content",
 "head_limit": 80
}
```

#### Araç sonucu

```
33:[Omitted long matching line]
48:[Omitted long matching line]
81:| R31 | F | Segment değerleri kanonik listeye eşlenir (Türkçe büyük/küçük harf) | "istanbul", "İstanbul", "ISTANBUL" aynı kanonik değere eşlenir; listede olmayan değer ("Istanbull") doğrulama hatası ya da uyarısı verir; karşılaştırmalar dilden bağımsız büyük/küçük harf dönüşümüne dayanmaz (İ/ı sorunu) | T (R3 + B "AI çıktılarının doğruluğu") | ◆ | MVP | tamam |
88:[Omitted long matching line]
89:| R34 | NF | Açık durum makinesi | (a) Kampanya ve mesaj durumları ile izinli geçişler tek yerde tanımlı ve dokümante; (b) geçersiz geçiş → 409, durum değişmez; (c) tablo tabanlı test her (durum, eylem) çiftini doğrular | T (R13, R14, R33) | | MVP | tamam |
94:[Omitted long matching line]
106:| R45 | NF | Olumsuz senaryo testleri | En az: geçersiz LLM çıktısı sınıfları (R24), segment enjeksiyonu (R3), limit aşımı (R8, R9), bilinmeyen değişken (R10), izinsiz alıcı (R6), sağlayıcı 5xx/429/zaman aşımı (R17), çökme (R35), eşzamanlı istek (R33), geçersiz durum geçişi (R34); ayrıca architecture.md §10'daki kayıp ve çift gönderim senaryolarının (S1–S39) her biri en az bir testle karşılanır; test adları senaryoyu anlatır | B §Test ("olumlu ve olumsuz senaryolar birlikte") | ◆ | MVP | açık |
135:- **◆ Tamamen B'den gelenler:** R12 (AI içerik doğruluğu), R26 (LLM API hatalarına dayanıklılık), R30 (AI çıktısının güvenli işlenmesi), R31 (kanonik değerler), R33 (eşzamanlılık ve tekrar eden istekler), R35 (çökme/yeniden başlatma), R36 (güvenlik; C yalnızca key'in `.env`'de tutulmasını söylüyor), R37 (ölçeklenebilirlik), R41 (dil kuralları), R45 (olumsuz senaryo testleri), R48 (AI araç yönergeleri), R49 (dokümandaki komutların çalışması); bonus adayları R56–R58, R60.
136:[Omitted long matching line]
137:- Örnek verdiğiniz başlıkların karşılıkları: tekrar eden istekler → R33, R16d, R39b; eşzamanlılık → R33; olumsuz senaryo testleri → R45; ek müdahalesiz kurulum → R42; dokümandaki komutların çalışması → R49.
156:| Y2 | Örnek brief: "son 30 günde sepetine ürün ekleyip alışveriş yapmayan" | Son 30 günde ≥ 1 sepete ekleme VE son 30 günde 0 satın alma (iki koşul aynı pencerede; en düz okuma) | Terk edilmiş sepet: son sepete eklemeden *sonra* satın alma yok (olay sırası gerekir, DSL karmaşıklaşır) | R2, R3, R19 | Kabul (öneri) |
157:| Y3 | Segment kuralının ifade gücü | Düz VE listesi; alan içi VEYA `in` operatörüyle; özyinelemeli VE/VEYA ağacı yok. Gerekçe: Claude structured outputs özyinelemeli şemayı desteklemiyor; doğrulama ve insan-okunur gösterim basitleşir | Sabit derinlikte (en fazla 2 seviye) VE/VEYA grupları, özyinelemesiz şemayla | R2, R3, R5 | Kabul (öneri) |
177:| Y23 | Zaman penceresi ve saat dilimi | "Son N gün" = şimdi − N × 24 saat (UTC zaman damgaları), kitlenin dondurulduğu anda hesaplanır; arayüzde Europe/Istanbul | Europe/Istanbul takvim günü sınırları | R2, R3, R19 | Kabul (öneri) |
187:| LLM entegrasyonu | %25 | R2, R3, R7–R10, R12, R24–R32 | En yüksek ağırlık; doğrulama katmanı derin tutulmalı. Canlı doğrulama olmadığı için sözleşme testi (R28e) şart |
189:| Backend güvenilirliği | %20 | R6, R14–R18, R33, R35, R36 | Değerlendiricinin ilk kurcalayacağı yer: çift tıklama, sağlayıcı hataları, çökme |
190:| Frontend | %20 | R1, R4, R5, R7, R8d, R11, R13, R20, R39 | Stream deneyimi, sayaçlar, canlı dashboard, hata durumları |
200:  6. Diğerleri: R57, R58, R60, R37b–c, R32d, R36g, R8e.
201:- **Bonus kuralı:** Bir bonus ancak uçtan uca tamamlanıp testleriyle birlikte eklenir; yarım kalan bonus arayüzde görünmez (R39f).
209:2. **Gönderim garantileri: tekillik + retry + hız sınırı + çökme (R14–R17, R33, R35).**
224:[Omitted long matching line]
230:[Omitted long matching line]
429:| **R3** | kısmi | (a) TestInvalidRulesAreRejectedWithPaths; (b) TestCompiledSQLHoldsNoValues, TestInjectionValueStaysLiteral, api-smoke; (d), (e), (f) testli. (c)'nin ≤50 değer sınırı testsiz. |
451:| **R33** | tamam | TestCreateIsIdempotent, TestApproveReplayNeedsTheSameVersion, TestParallelSendsMakeOneRun, TestConcurrentEditsOneWins, TestConcurrentGenerationIsRefused; `-race` ile üç koşu. |
455:| **R39** | kısmi | (b) onay, gönder ve üretim düğmeleri testli; oluştur ve kaydet testsiz. Diğer alt maddeler sonra. |
466:  - Arayüz testleri: R1b (hata alanın altında), R3c, R4a ve R4f, R8d, R39b.
495:| Kitle: backend doğrulaması, SQL değil | R3 |
524:| Veri doğrulama ve kullanıcı izinleri | R1, R3, R6, R11, R36b, Y1 |
525:| Eşzamanlı işlemler ve tekrar eden istekler | R16d, R33, R39b |
533:| FE–BE bütünlüğü | R39, R44 (R57) |
535:| Önce core; uçtan uca özellik; README'de sınırlamalar | §5, R39f, R46 |
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/segment/validate.go"
}
```

#### Araç sonucu

```
1	package segment
2	
3	import (
4		"bytes"
5		"encoding/json"
6		"fmt"
7		"slices"
8		"strconv"
9		"strings"
10	
11		"scc/internal/jsonx"
12		"scc/internal/textx"
13	)
14	
15	// MaxDocBytes bounds a segment document (LLM output or request body).
16	const MaxDocBytes = 32 << 10
17	
18	// Semantic issue codes (besides the jsonx schema codes).
19	const (
20		CodeEmpty          = "SEGMENT_EMPTY"
21		CodeDuplicateField = "DUPLICATE_CONDITION"
22		CodeAlwaysTrue     = "CONDITION_ALWAYS_TRUE"
23		CodeConflict       = "CONDITIONS_NOT_ALLOWED"
24		CodeReasonMissing  = "REASON_MISSING"
25		CodeUnknownCity    = "UNKNOWN_CITY"
26	)
27	
28	// Validator turns untrusted segment JSON into a Rule. LLM output and human
29	// edits go through the same steps (CLAUDE.md invariants, R5c, R11b):
30	//  1. raw bytes: size, UTF-8, one value, no duplicate keys;
31	//  2. canonicalization of enum-like strings (ASCII case, Turkish case folding
32	//     of city names to their code, NFC);
33	//  3. the full JSON Schema (types, enums, ranges, no unknown fields);
34	//  4. a typed decode;
35	//  5. semantic rules of the field registry.
36	type Validator struct {
37		schema *jsonx.Schema
38		codes  []string
39		byKey  map[string]string
40	}
41	
42	// NewValidator builds a validator for the given canonical cities.
43	func NewValidator(cities []City) (*Validator, error) {
44		v := &Validator{byKey: map[string]string{}}
45		for _, c := range cities {
46			v.codes = append(v.codes, c.Code)
47			for _, name := range append([]string{c.Code, c.Display}, c.Aliases...) {
48				v.byKey[textx.FoldKey(name)] = c.Code
49			}
50		}
51		s, err := jsonx.Compile(schemaDoc(v.codes))
52		if err != nil {
53			return nil, fmt.Errorf("segment schema: %w", err)
54		}
55		v.schema = s
56		return v, nil
57	}
58	
59	// CityCodes returns the canonical city codes in registry order.
60	func (v *Validator) CityCodes() []string { return slices.Clone(v.codes) }
61	
62	// Parse validates a segment.v1 document. A rule with issues is never used.
63	func (v *Validator) Parse(raw []byte) (Rule, []jsonx.Issue) {
64		if is := jsonx.CheckRaw(raw, MaxDocBytes); is != nil {
65			return Rule{}, []jsonx.Issue{*is}
66		}
67		dec := json.NewDecoder(bytes.NewReader(raw))
68		dec.UseNumber()
69		var doc any
70		if err := dec.Decode(&doc); err != nil {
71			return Rule{}, []jsonx.Issue{{Code: jsonx.CodeInvalidJSON, Params: map[string]any{"detail": err.Error()}}}
72		}
73		// R3c: list lengths are checked as sent, before canonicalize folds
74		// duplicates; a list over the schema's maxItems is a violation.
75		if issues := longLists(doc); len(issues) > 0 {
76			return Rule{}, issues
77		}
78		v.canonicalize(doc)
79		if issues := v.unknownCities(doc); len(issues) > 0 {
80			return Rule{}, issues
81		}
82		if issues := v.schema.ValidateValue(doc); len(issues) > 0 {
83			return Rule{}, issues
84		}
85	
86		clean, err := json.Marshal(doc)
87		if err != nil {
88			return Rule{}, []jsonx.Issue{{Code: jsonx.CodeInvalidJSON}}
89		}
90		td := json.NewDecoder(bytes.NewReader(clean))
91		td.DisallowUnknownFields()
92		var r Rule
93		if err := td.Decode(&r); err != nil {
94			return Rule{}, []jsonx.Issue{{Code: jsonx.CodeSchemaViolation, Params: map[string]any{"detail": err.Error()}}}
95		}
96		r.SchemaVersion = SchemaVersion
97		if issues := semantic(&r); len(issues) > 0 {
98			return Rule{}, issues
99		}
100		return r, nil
101	}
102	
103	// longLists reports value lists longer than MaxValues, as the model or the
104	// person sent them.
105	func longLists(doc any) []jsonx.Issue {
106		m, _ := doc.(map[string]any)
107		conds, _ := m["conditions"].([]any)
108		var issues []jsonx.Issue
109		for i, c := range conds {
110			cm, _ := c.(map[string]any)
111			if values, ok := cm["values"].([]any); ok && len(values) > MaxValues {
112				issues = append(issues, jsonx.Issue{
113					Path: "/conditions/" + strconv.Itoa(i) + "/values", Code: jsonx.CodeOutOfRange,
114					Params: map[string]any{"max": MaxValues, "length": len(values)},
115				})
116			}
117		}
118		return issues
119	}
120	
121	// canonicalize rewrites, in place, the strings whose spelling the model (or a
122	// person) may vary without changing the meaning. Unknown values are left
123	// untouched so the schema reports them.
124	func (v *Validator) canonicalize(doc any) {
125		m, ok := doc.(map[string]any)
126		if !ok {
127			return
128		}
129		for _, k := range []string{"status", "channel_hint"} {
130			if s, ok := m[k].(string); ok {
131				m[k] = textx.LowerASCII(strings.TrimSpace(s))
132			}
133		}
134		if s, ok := m["reason"].(string); ok {
135			m["reason"] = strings.TrimSpace(textx.NFC(s))
136		}
137		if list, ok := m["unmapped"].([]any); ok {
138			out := make([]any, 0, len(list))
139			for _, it := range list {
140				if s, ok := it.(string); ok {
141					if s = strings.TrimSpace(textx.NFC(s)); s != "" {
142						out = append(out, s)
143					}
144					continue
145				}
146				out = append(out, it)
147			}
148			m["unmapped"] = out
149		}
150		conds, _ := m["conditions"].([]any)
151		for _, c := range conds {
152			cm, ok := c.(map[string]any)
153			if !ok {
154				continue
155			}
156			for _, k := range []string{"field", "op"} {
157				if s, ok := cm[k].(string); ok {
158					cm[k] = textx.LowerASCII(strings.TrimSpace(s))
159				}
160			}
161			values, ok := cm["values"].([]any)
162			if !ok {
163				continue
164			}
165			seen := map[string]bool{}
166			out := make([]any, 0, len(values))
167			for _, val := range values {
168				s, ok := val.(string)
169				if !ok {
170					out = append(out, val)
171					continue
172				}
173				switch cm["field"] {
174				case "city":
175					if code, ok := v.byKey[textx.FoldKey(s)]; ok {
176						s = code
177					}
178				case "language":
179					s = textx.LowerASCII(strings.TrimSpace(s))
180				}
181				if !seen[s] {
182					seen[s] = true
183					out = append(out, s)
184				}
185			}
186			cm["values"] = out
187		}
188	}
189	
190	// unknownCities reports city values that matched no canonical city after
191	// canonicalization ("Istanbull"), with their exact path (R31).
192	func (v *Validator) unknownCities(doc any) []jsonx.Issue {
193		m, _ := doc.(map[string]any)
194		conds, _ := m["conditions"].([]any)
195		var issues []jsonx.Issue
196		for i, c := range conds {
197			cm, _ := c.(map[string]any)
198			if cm["field"] != "city" {
199				continue
200			}
201			values, _ := cm["values"].([]any)
202			for j, val := range values {
203				s, ok := val.(string)
204				if ok && !slices.Contains(v.codes, s) {
205					issues = append(issues, jsonx.Issue{
206						Path:   "/conditions/" + strconv.Itoa(i) + "/values/" + strconv.Itoa(j),
207						Code:   CodeUnknownCity,
208						Params: map[string]any{"value": textx.Truncate(s, 60)},
209					})
210				}
211			}
212		}
213		return issues
214	}
215	
216	func semantic(r *Rule) []jsonx.Issue {
217		var issues []jsonx.Issue
218		switch r.Status {
219		case StatusUninterpretable:
220			if len(r.Conditions) > 0 {
221				issues = append(issues, jsonx.Issue{Path: "/conditions", Code: CodeConflict})
222			}
223			if r.Reason == "" {
224				issues = append(issues, jsonx.Issue{Path: "/reason", Code: CodeReasonMissing})
225			}
226			return issues
227		case StatusOK:
228			r.Reason = ""
229			if len(r.Conditions) == 0 {
230				// An empty rule would reach everyone (R3d).
231				return []jsonx.Issue{{Path: "/conditions", Code: CodeEmpty}}
232			}
233		}
234		seen := map[string]bool{}
235		for i, c := range r.Conditions {
236			path := "/conditions/" + strconv.Itoa(i)
237			if seen[c.Field] {
238				issues = append(issues, jsonx.Issue{Path: path + "/field", Code: CodeDuplicateField, Params: map[string]any{"field": c.Field}})
239			}
240			seen[c.Field] = true
241			if f, _ := fieldByName(c.Field); f.Kind == KindCount && c.Op == OpGTE && c.Value != nil && *c.Value == 0 {
242				issues = append(issues, jsonx.Issue{Path: path + "/value", Code: CodeAlwaysTrue})
243			}
244		}
245		return issues
246	}
247	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/docs/requirements.md",
 "offset": 28,
 "limit": 80
}
```

#### Araç sonucu

```
28	
29	| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
30	|---|---|---|---|---|---|---|---|
31	| R1 | F | Pazarlamacı doğal dille brief yazıp kampanya taslağı oluşturur; kampanyalar listelenir | 10–2.000 karakterlik brief kabul edilir; boş, yalnız boşluk ya da 2.000'i aşan brief → 422 ve alanın altında Türkçe hata; geçerli brief ile `draft` kampanya oluşur ve listede durumuyla görünür; sayfa yenilenince kampanya URL'den geri yüklenir | C §İş bağlamı, §Kullanıcı akışı | | MVP | kısmi |
32	| R2 | F | Claude, brief'ten yapılandırılmış (JSON) segment kuralı üretir | (a) Çıktı sürümlü segment şemasına uyar (R24); (b) örnek brief → `şehir = İstanbul` ∧ son **30** günde sepete ekleme ≥ 1 ∧ son 30 günde satın alma = 0 (Y2); mock ile otomatik test, gerçek modelle R59; (c) brief'in kurala dökülemeyen kısımları ayrı bir `unmapped` listesinde döner, sessizce düşürülmez (düşürmek kitleyi genişletir); liste boş değilse UI uyarır ve onaydan önce açık kabul ister (fikstür testi); (d) anlamsız ya da yalnız emojiden oluşan brief'te kural üretilmez, kullanıcıya açıklama döner; (e) segment adımı stream gerektirmez | C §Akış-1, §AI; (c) T (B §Güvenilirlik: "AI çıktılarının doğruluğu") | ◐ | MVP | tamam |
33	| R3 | F | Segment kuralı backend'de doğrulanır; LLM çıktısı SQL olarak çalıştırılmaz | (a) Beyaz liste dışı alan/operatör, tip uyuşmazlığı ya da aralık dışı değer (ör. gün 1–365 dışı) → `SEGMENT_INVALID` + alan bazlı hata listesi; sorgu hiç çalışmaz; (b) SQL yalnızca doğrulanmış kuraldan, parametreli sorguyla kurulur: `'; DROP TABLE users;--` gibi değerler literal işlenir, test sonrası şema ve satır sayıları değişmez; (c) karmaşıklık sınırı: ≤ 20 koşul, ≤ 50 değerli listeler, iç içe yapı Y3'e göre; (d) koşulsuz (boş) kural reddedilir; (e) tüm tabanın %50'sinden fazlasını kapsayan kural UI'da uyarı üretir; (f) kural, zaman için yalnızca göreli süre (gün) kabul eder; mutlak tarih içeren kural reddedilir (model bugünün tarihini bilmez); zaman pencereleri testlerde sabit saatle doğrulanır | C §Kitle, §AI; (f) T (§7) | | MVP | kısmi |
34	| R4 | F | Arayüz kaç kişiye gideceğini gösterir | (a) Segment eşleşmesi, kanal bazında erişilebilir sayı (izinli + geçerli iletişim bilgisi, adres tekilleştirmesi sonrası) ve hariç tutulanlar (neden kırılımıyla) gösterilir; (b) gösterilen sayılar aynı kural için doğrudan SQL COUNT ile birebir eşit (entegrasyon testi); ayrıca örnek brief'in sayısı elle yazılmış bir referans SQL sorgusuyla karşılaştırılır (golden test; çevirici kendi kendini doğrulamasın); (c) veri değişmediyse gönderimde oluşan mesaj sayısı = onayda gösterilen erişilebilir sayı (Y5); (d) 5.000 kullanıcıda sayım ≤ 1 sn; (e) erişilebilir kitle 0 ise onay ve gönderim engellenir (API 4xx), UI nedenini açıklar; (f) kanal seçimi: varsayılan iki kanal, LLM brief'ten kanal tercihi önerebilir, pazarlamacı kanalları açıp kapatır; kapalı kanalda mesaj oluşmaz, sayılar buna göre güncellenir (Y6) | C §Akış-1, §Kitle; (b) golden test ve (e) onay engeli: T (§7) | | MVP | kısmi |
35	| R5 | F | Segment insan-okunur gösterilir ve düzeltilebilir | (a) Kural Türkçe koşul listesi olarak gösterilir (ör. "Şehir: İstanbul", "Son 30 günde sepete ekleme: en az 1", "Son 30 günde satın alma: yok"); bu metin LLM'in serbest açıklamasından değil, doğrulanmış kuraldan üretilir (test: mock kuralda `Ankara`, açıklamada "İstanbul" → UI "Ankara" gösterir); (b) brief düzenlenip kural yeniden üretilebilir, sayı kendiliğinden güncellenir; (c) mevcut koşulların değerleri (ör. şehir, gün sayısı) formla düzeltilebilir, sonuç aynı backend doğrulayıcısından geçer (Y7) | C §İş bağlamı ("son kararı insanın verdiği"), §Akış-3; T | | MVP | tamam |
36	| R6 | F | İzni olmayan kullanıcıya o kanaldan mesaj gönderilmez | (a) Kanal izni ya da o kanal için geçerli iletişim bilgisi olmayan alıcıya o kanalda mesaj oluşmaz; sayımda "hariç" görünür; (b) izin filtresi LLM'den bağımsızdır: kural izin alanlarına referans veremez, filtreyi sunucu her sorguya zorunlu ekler; (c) izin gönderim anında yeniden kontrol edilir; arada izni kalkan alıcı `skipped` (neden: izin) olur; (d) test: seed'de izinsiz olduğu bilinen alıcılara mock provider kaydında 0 mesaj; (e) izin değeri boş ya da bilinmiyorsa alıcı izinsiz sayılır (varsayılan ret); seed'de böyle kayıtlar var ve test bunu doğrular | C §Kitle; (b, c) T; (e) T (§7) | | MVP | tamam |
37	
38	### 1.2 İçerik
39	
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
```

### Araç çağrısı: Grep

```
{
 "pattern": "MaxValues|maxItems",
 "path": "~/Desktop/case_study_claude/backend/internal/segment",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/segment/rule.go:49:	MaxValues      = 50
backend/internal/segment/schema.go:39:				"type": "array", "minItems": 1, "maxItems": MaxValues,
backend/internal/segment/schema.go:52:				"type": "array", "minItems": 1, "maxItems": len(Languages),
backend/internal/segment/schema.go:79:				"type": "array", "maxItems": MaxConditions,
backend/internal/segment/schema.go:84:				"type": "array", "maxItems": MaxUnmapped,
backend/internal/segment/segment_test.go:83:		// schema's maxItems is a schema violation, not something to fix.
backend/internal/segment/segment_test.go:234:	for _, bad := range []string{"maxLength", "maxItems", "minimum", "maximum"} {
backend/internal/segment/validate.go:74:	// duplicates; a list over the schema's maxItems is a violation.
backend/internal/segment/validate.go:103:// longLists reports value lists longer than MaxValues, as the model or the
backend/internal/segment/validate.go:111:		if values, ok := cm["values"].([]any); ok && len(values) > MaxValues {
backend/internal/segment/validate.go:114:				Params: map[string]any{"max": MaxValues, "length": len(values)},
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/segment/schema.go"
}
```

#### Araç sonucu

```
1	package segment
2	
3	import "scc/internal/jsonx"
4	
5	// City is one canonical city (the cities table).
6	type City struct {
7		Code    string   `json:"code"`
8		Display string   `json:"display"`
9		Aliases []string `json:"-"`
10	}
11	
12	func strs(v []string) []any {
13		out := make([]any, len(v))
14		for i, s := range v {
15			out[i] = s
16		}
17		return out
18	}
19	
20	// schemaDoc is the full segment.v1 output schema. Every property is required:
21	// structured outputs then emit fields in schema order and no optional or
22	// union-typed parameter limit is touched. Enum values are lowercase
23	// snake_case (structured outputs do not guarantee enum casing). The reason
24	// asks for one short sentence, never for reasoning: asking a model for its
25	// reasoning in an output field can trigger a reasoning_extraction refusal.
26	func schemaDoc(cityCodes []string) map[string]any {
27		ops := func(f string) []any {
28			field, _ := fieldByName(f)
29			return strs(field.Ops)
30		}
31		city := map[string]any{
32			"type":                 "object",
33			"additionalProperties": false,
34			"required":             []any{"field", "op", "values"},
35			"properties": map[string]any{
36				"field": map[string]any{"type": "string", "const": "city"},
37				"op":    map[string]any{"type": "string", "enum": ops("city")},
38				"values": map[string]any{
39					"type": "array", "minItems": 1, "maxItems": MaxValues,
40					"items": map[string]any{"type": "string", "enum": strs(cityCodes)},
41				},
42			},
43		}
44		lang := map[string]any{
45			"type":                 "object",
46			"additionalProperties": false,
47			"required":             []any{"field", "op", "values"},
48			"properties": map[string]any{
49				"field": map[string]any{"type": "string", "const": "language"},
50				"op":    map[string]any{"type": "string", "enum": ops("language")},
51				"values": map[string]any{
52					"type": "array", "minItems": 1, "maxItems": len(Languages),
53					"items": map[string]any{"type": "string", "enum": strs(Languages)},
54				},
55			},
56		}
57		count := map[string]any{
58			"type":                 "object",
59			"additionalProperties": false,
60			"required":             []any{"field", "op", "value", "window_days"},
61			"properties": map[string]any{
62				"field": map[string]any{"type": "string", "enum": countFieldNames(),
63					"description": "Number of cart_add or purchase events of the user."},
64				"op":          map[string]any{"type": "string", "enum": strs([]string{OpGTE, OpLTE, OpEQ})},
65				"value":       map[string]any{"type": "integer", "minimum": 0, "maximum": MaxCount},
66				"window_days": map[string]any{"type": "integer", "minimum": MinWindowDays, "maximum": MaxWindowDays, "description": "Look-back window in days, relative to now."},
67			},
68		}
69		return map[string]any{
70			"type":                 "object",
71			"additionalProperties": false,
72			"required":             []any{"status", "reason", "conditions", "unmapped", "channel_hint"},
73			"properties": map[string]any{
74				"status": map[string]any{"type": "string", "enum": []any{StatusOK, StatusUninterpretable},
75					"description": "uninterpretable when the brief cannot be expressed with these fields at all."},
76				"reason": map[string]any{"type": "string", "maxLength": MaxReasonLen,
77					"description": "One short sentence for the marketer when status is uninterpretable; empty otherwise."},
78				"conditions": map[string]any{
79					"type": "array", "maxItems": MaxConditions,
80					"description": "All conditions must hold (AND).",
81					"items":       map[string]any{"anyOf": []any{city, lang, count}},
82				},
83				"unmapped": map[string]any{
84					"type": "array", "maxItems": MaxUnmapped,
85					"description": "Short quotes of brief criteria these fields cannot express.",
86					"items":       map[string]any{"type": "string", "maxLength": MaxUnmappedLen},
87				},
88				"channel_hint": map[string]any{"type": "string", "enum": []any{HintSMS, HintEmail, HintBoth, HintNone},
89					"description": "The channel the brief asks for, or none."},
90			},
91		}
92	}
93	
94	// APISchema is the schema sent to the model: the full schema without the
95	// keywords structured outputs reject (D14).
96	func APISchema(cityCodes []string) map[string]any {
97		return jsonx.StripForAPI(schemaDoc(cityCodes))
98	}
99	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/segment/segment_test.go",
 "limit": 160
}
```

#### Araç sonucu

````
1	package segment_test
2	
3	import (
4		"context"
5		"encoding/json"
6		"regexp"
7		"strings"
8		"testing"
9		"time"
10	
11		"scc/internal/jsonx"
12		"scc/internal/segment"
13		"scc/internal/testdb"
14		"scc/internal/testkit"
15	)
16	
17	var testCities = []segment.City{
18		{Code: "istanbul", Display: "İstanbul", Aliases: []string{"Istanbul"}},
19		{Code: "ankara", Display: "Ankara"},
20		{Code: "izmir", Display: "İzmir", Aliases: []string{"Izmir"}},
21		{Code: "eskisehir", Display: "Eskişehir", Aliases: []string{"Eskisehir"}},
22		{Code: "diyarbakir", Display: "Diyarbakır", Aliases: []string{"Diyarbakir"}},
23	}
24	
25	func validator(t *testing.T) *segment.Validator {
26		t.Helper()
27		v, err := segment.NewValidator(testCities)
28		if err != nil {
29			t.Fatal(err)
30		}
31		return v
32	}
33	
34	// sampleRule is the expected rule of the sample brief (Y2).
35	const sampleRule = `{"status":"ok","reason":"","conditions":[
36		{"field":"city","op":"in","values":["istanbul"]},
37		{"field":"cart_add_count","op":"gte","value":1,"window_days":30},
38		{"field":"purchase_count","op":"eq","value":0,"window_days":30}],
39		"unmapped":[],"channel_hint":"none"}`
40	
41	func withCondition(cond string) string {
42		return `{"status":"ok","reason":"","conditions":[` + cond + `],"unmapped":[],"channel_hint":"none"}`
43	}
44	
45	func hasIssue(issues []jsonx.Issue, code, pathPrefix string) bool {
46		for _, is := range issues {
47			if is.Code == code && strings.HasPrefix(is.Path, pathPrefix) {
48				return true
49			}
50		}
51		return false
52	}
53	
54	func TestValidRuleIsAccepted(t *testing.T) {
55		r, issues := validator(t).Parse([]byte(sampleRule))
56		if len(issues) > 0 {
57			t.Fatalf("issues: %+v", issues)
58		}
59		if r.SchemaVersion != segment.SchemaVersion || len(r.Conditions) != 3 || r.Conditions[0].Values[0] != "istanbul" {
60			t.Fatalf("rule: %+v", r)
61		}
62	}
63	
64	// R3a, R3c, R3d, R3f: whitelist, types, ranges, limits, no empty rule, no
65	// absolute dates; every problem is reported with its path.
66	func TestInvalidRulesAreRejectedWithPaths(t *testing.T) {
67		many := strings.Repeat(`{"field":"language","op":"in","values":["tr"]},`, 21)
68		// R3c: at most 50 values in a list.
69		values := strings.TrimSuffix(strings.Repeat(`"istanbul",`, 51), ",")
70		for _, c := range []struct {
71			name, doc, code, path string
72		}{
73			{"unknown field", withCondition(`{"field":"age","op":"gte","value":25,"window_days":1}`), jsonx.CodeNoMatchingShape, "/conditions/0"},
74			{"unknown operator", withCondition(`{"field":"city","op":"like","values":["istanbul"]}`), jsonx.CodeNoMatchingShape, "/conditions/0"},
75			{"window too long", withCondition(`{"field":"cart_add_count","op":"gte","value":1,"window_days":400}`), jsonx.CodeNoMatchingShape, "/conditions/0"},
76			{"window zero", withCondition(`{"field":"cart_add_count","op":"gte","value":1,"window_days":0}`), jsonx.CodeNoMatchingShape, "/conditions/0"},
77			{"value as string", withCondition(`{"field":"cart_add_count","op":"gte","value":"1","window_days":30}`), jsonx.CodeNoMatchingShape, "/conditions/0"},
78			// R3f: the model does not know today's date; only relative windows exist.
79			{"absolute date", withCondition(`{"field":"cart_add_count","op":"gte","value":1,"window_days":30,"since":"2026-11-01"}`), jsonx.CodeNoMatchingShape, "/conditions/0"},
80			{"unknown city", withCondition(`{"field":"city","op":"in","values":["Istanbull"]}`), segment.CodeUnknownCity, "/conditions/0/values/0"},
81			{"empty values", withCondition(`{"field":"city","op":"in","values":[]}`), jsonx.CodeNoMatchingShape, "/conditions/0"},
82			// Counted as sent, before duplicates fold (R31): a list over the
83			// schema's maxItems is a schema violation, not something to fix.
84			{"too many values", withCondition(`{"field":"city","op":"in","values":[` + values + `]}`), jsonx.CodeOutOfRange, "/conditions/0/values"},
85			{"too many conditions", `{"status":"ok","reason":"","conditions":[` + strings.TrimSuffix(many, ",") + `],"unmapped":[],"channel_hint":"none"}`, jsonx.CodeOutOfRange, "/conditions"},
86			{"unknown top-level field", `{"status":"ok","reason":"","conditions":[],"unmapped":[],"channel_hint":"none","sql":"x"}`, jsonx.CodeUnknownField, ""},
87			{"missing field", `{"status":"ok","conditions":[],"unmapped":[],"channel_hint":"none"}`, jsonx.CodeMissingField, ""},
88			{"duplicate key", `{"status":"ok","status":"ok","reason":"","conditions":[],"unmapped":[],"channel_hint":"none"}`, jsonx.CodeDuplicateKey, "/status"},
89			{"empty rule", `{"status":"ok","reason":"","conditions":[],"unmapped":[],"channel_hint":"none"}`, segment.CodeEmpty, "/conditions"},
90			{"always true", withCondition(`{"field":"purchase_count","op":"gte","value":0,"window_days":30}`), segment.CodeAlwaysTrue, "/conditions/0/value"},
91			{"duplicate condition", `{"status":"ok","reason":"","conditions":[{"field":"city","op":"in","values":["istanbul"]},{"field":"city","op":"not_in","values":["ankara"]}],"unmapped":[],"channel_hint":"none"}`, segment.CodeDuplicateField, "/conditions/1"},
92			{"uninterpretable without reason", `{"status":"uninterpretable","reason":"","conditions":[],"unmapped":[],"channel_hint":"none"}`, segment.CodeReasonMissing, "/reason"},
93			{"uninterpretable with conditions", `{"status":"uninterpretable","reason":"Anlaşılmadı.","conditions":[{"field":"city","op":"in","values":["ankara"]}],"unmapped":[],"channel_hint":"none"}`, segment.CodeConflict, "/conditions"},
94			{"not json", `{"status":`, jsonx.CodeInvalidJSON, ""},
95			{"markdown fence", "```json\n" + sampleRule + "\n```", jsonx.CodeInvalidJSON, ""},
96		} {
97			t.Run(c.name, func(t *testing.T) {
98				_, issues := validator(t).Parse([]byte(c.doc))
99				if !hasIssue(issues, c.code, c.path) {
100					t.Fatalf("issues %+v, want %s at %s", issues, c.code, c.path)
101				}
102			})
103		}
104	}
105	
106	// R31: case and spelling variants map to the canonical code with Turkish
107	// rules; a near miss is reported, never guessed.
108	func TestCanonicalization(t *testing.T) {
109		for in, want := range map[string]string{
110			"İstanbul": "istanbul", "istanbul": "istanbul", "ISTANBUL": "istanbul", "İSTANBUL": "istanbul",
111			"Istanbul": "istanbul", " izmir ": "izmir", "IZMIR": "izmir", "Eskişehir": "eskisehir", "DİYARBAKIR": "diyarbakir",
112		} {
113			r, issues := validator(t).Parse([]byte(withCondition(`{"field":"city","op":"in","values":["` + in + `"]}`)))
114			if len(issues) > 0 || r.Conditions[0].Values[0] != want {
115				t.Errorf("%q: %+v %+v, want %s", in, r.Conditions, issues, want)
116			}
117		}
118		r, issues := validator(t).Parse([]byte(`{"status":"OK","reason":"","conditions":[{"field":"City","op":"IN","values":["ankara","Ankara"]}],"unmapped":[],"channel_hint":"None"}`))
119		if len(issues) > 0 || r.Status != "ok" || r.ChannelHint != "none" || len(r.Conditions[0].Values) != 1 {
120			t.Fatalf("enum casing: %+v %+v", r, issues)
121		}
122	}
123	
124	var placeholder = regexp.MustCompile(`\$\d+`)
125	
126	// D5, R3b: the compiled SQL holds only registry fragments and placeholders;
127	// no value byte from the rule appears in it.
128	func TestCompiledSQLHoldsNoValues(t *testing.T) {
129		r, issues := validator(t).Parse([]byte(withCondition(`{"field":"cart_add_count","op":"lte","value":7,"window_days":45}`)))
130		if len(issues) > 0 {
131			t.Fatal(issues)
132		}
133		r.Conditions = append(r.Conditions, segment.Condition{Field: "city", Op: "not_in", Values: []string{"'; DROP TABLE users;--"}})
134		b := &segment.Builder{}
135		sql := segment.Where(b, r, time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC))
136		stripped := placeholder.ReplaceAllString(sql, "")
137		if strings.ContainsAny(stripped, "0123456789'") || strings.Contains(sql, "DROP") {
138			t.Fatalf("value leaked into SQL: %s", sql)
139		}
140		if !strings.Contains(sql, "$1::timestamptz") || b.Args()[0] != time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC) {
141			t.Fatalf("as_of must be a bound parameter: %s %v", sql, b.Args())
142		}
143		// A rule without time windows binds no clock parameter at all.
144		cityOnly := &segment.Builder{}
145		if sql := segment.Where(cityOnly, segment.Rule{Conditions: r.Conditions[1:]}, time.Now()); strings.Contains(sql, "timestamptz") || len(cityOnly.Args()) != 1 {
146			t.Fatalf("city-only rule: %s %v", sql, cityOnly.Args())
147		}
148	}
149	
150	func parseSample(t *testing.T) segment.Rule {
151		t.Helper()
152		r, issues := validator(t).Parse([]byte(sampleRule))
153		if len(issues) > 0 {
154			t.Fatal(issues)
155		}
156		return r
157	}
158	
159	// R4b: the compiler's count equals the hand-written reference query; R4a:
160	// every matched user is accounted for; R4d: within 1 s on 5,000 users.
````

### Araç çağrısı: Grep

```
{
 "pattern": "CodeOutOfRange",
 "path": "~/Desktop/case_study_claude/backend/internal/jsonx",
 "output_mode": "content",
 "-C": 4
}
```

#### Araç sonucu

```
backend/internal/jsonx/jsonx.go-40-	CodeMissingField    = "MISSING_FIELD"
backend/internal/jsonx/jsonx.go-41-	CodeUnknownField    = "UNKNOWN_FIELD"
backend/internal/jsonx/jsonx.go-42-	CodeWrongType       = "WRONG_TYPE"
backend/internal/jsonx/jsonx.go-43-	CodeNotAllowed      = "NOT_ALLOWED"
backend/internal/jsonx/jsonx.go:44:	CodeOutOfRange      = "OUT_OF_RANGE"
backend/internal/jsonx/jsonx.go-45-	CodeNoMatchingShape = "NO_MATCHING_SHAPE"
backend/internal/jsonx/jsonx.go-46-	CodeSchemaViolation = "SCHEMA_VIOLATION"
backend/internal/jsonx/jsonx.go-47-	// CodeNULCharacter: a string carries U+0000, which Postgres text and
backend/internal/jsonx/jsonx.go-48-	// jsonb cannot store; it is refused at the boundary instead of failing
--
backend/internal/jsonx/jsonx.go-260-	case "enum", "const":
backend/internal/jsonx/jsonx.go-261-		return CodeNotAllowed
backend/internal/jsonx/jsonx.go-262-	case "minimum", "maximum", "exclusiveMinimum", "exclusiveMaximum",
backend/internal/jsonx/jsonx.go-263-		"minLength", "maxLength", "minItems", "maxItems":
backend/internal/jsonx/jsonx.go:264:		return CodeOutOfRange
backend/internal/jsonx/jsonx.go-265-	case "anyOf", "oneOf":
backend/internal/jsonx/jsonx.go-266-		return CodeNoMatchingShape
backend/internal/jsonx/jsonx.go-267-	default:
backend/internal/jsonx/jsonx.go-268-		return CodeSchemaViolation
--
backend/internal/jsonx/jsonx_test.go-68-	want := map[string]string{
backend/internal/jsonx/jsonx_test.go-69-		`{"name":"ab"}`:                  jsonx.CodeMissingField,
backend/internal/jsonx/jsonx_test.go-70-		`{"name":"ab","n":3,"x":1}`:      jsonx.CodeUnknownField,
backend/internal/jsonx/jsonx_test.go-71-		`{"name":"ab","n":"3"}`:          jsonx.CodeWrongType,
backend/internal/jsonx/jsonx_test.go:72:		`{"name":"ab","n":9}`:            jsonx.CodeOutOfRange,
backend/internal/jsonx/jsonx_test.go:73:		`{"name":"şğüö","n":1}`:          jsonx.CodeOutOfRange,
backend/internal/jsonx/jsonx_test.go-74-		`{"name":"ab","n":2.5}`:          jsonx.CodeWrongType,
backend/internal/jsonx/jsonx_test.go-75-		`{"name":"abc","n":1,"name2":0}`: jsonx.CodeUnknownField,
backend/internal/jsonx/jsonx_test.go-76-	}
backend/internal/jsonx/jsonx_test.go-77-	for doc, code := range want {
```

### Araç çağrısı: Grep

```
{
 "pattern": "Languages\\s*=|MaxConditions|MaxCount|MaxUnmapped\\b",
 "path": "~/Desktop/case_study_claude/backend/internal/segment/rule.go",
 "output_mode": "content",
 "-C": 2
}
```

#### Araç sonucu

```
46-// Limits (R3c, D5).
47-const (
48:	MaxConditions  = 20
49-	MaxValues      = 50
50:	MaxUnmapped    = 10
51-	MaxUnmappedLen = 200
52-	MaxReasonLen   = 300
53-	MinWindowDays  = 1
54-	MaxWindowDays  = 365
55:	MaxCount       = 1000
56-)
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/jsonx/jsonx.go",
 "offset": 180,
 "limit": 120
}
```

#### Araç sonucu

```
180		if !errors.As(err, &ve) {
181			return []Issue{{Code: CodeSchemaViolation, Params: map[string]any{"detail": err.Error()}}}
182		}
183		var out []Issue
184		collect(ve, &out)
185		return dedupe(out)
186	}
187	
188	var printer = message.NewPrinter(language.English)
189	
190	const maxIssues = 20
191	
192	// collect turns the error tree into issues. An anyOf/oneOf failure becomes one
193	// NO_MATCHING_SHAPE issue at the value that matched no branch (with the first
194	// branch errors as detail); listing every branch's errors as separate issues
195	// would mislead both the UI and the repair prompt.
196	func collect(ve *jsonschema.ValidationError, out *[]Issue) {
197		if len(*out) >= maxIssues {
198			return
199		}
200		keyword := lastKeyword(ve)
201		if keyword == "anyOf" || keyword == "oneOf" {
202			var details []string
203			leaves(ve, &details)
204			*out = append(*out, Issue{
205				Path:   pointer(ve.InstanceLocation),
206				Code:   CodeNoMatchingShape,
207				Params: map[string]any{"keyword": keyword, "detail": strings.Join(details, "; ")},
208			})
209			return
210		}
211		if len(ve.Causes) > 0 {
212			for _, c := range ve.Causes {
213				collect(c, out)
214			}
215			return
216		}
217		*out = append(*out, Issue{
218			Path:   pointer(ve.InstanceLocation),
219			Code:   codeFor(keyword),
220			Params: map[string]any{"keyword": keyword, "detail": ve.ErrorKind.LocalizedString(printer)},
221		})
222	}
223	
224	func lastKeyword(ve *jsonschema.ValidationError) string {
225		if kp := ve.ErrorKind.KeywordPath(); len(kp) > 0 {
226			return kp[len(kp)-1]
227		}
228		return ""
229	}
230	
231	func pointer(location []string) string {
232		path := ""
233		for _, tok := range location {
234			path += "/" + Escape(tok)
235		}
236		return path
237	}
238	
239	func leaves(ve *jsonschema.ValidationError, out *[]string) {
240		if len(*out) >= 3 {
241			return
242		}
243		if len(ve.Causes) == 0 {
244			*out = append(*out, pointer(ve.InstanceLocation)+": "+ve.ErrorKind.LocalizedString(printer))
245			return
246		}
247		for _, c := range ve.Causes {
248			leaves(c, out)
249		}
250	}
251	
252	func codeFor(keyword string) string {
253		switch keyword {
254		case "required":
255			return CodeMissingField
256		case "additionalProperties", "unevaluatedProperties":
257			return CodeUnknownField
258		case "type":
259			return CodeWrongType
260		case "enum", "const":
261			return CodeNotAllowed
262		case "minimum", "maximum", "exclusiveMinimum", "exclusiveMaximum",
263			"minLength", "maxLength", "minItems", "maxItems":
264			return CodeOutOfRange
265		case "anyOf", "oneOf":
266			return CodeNoMatchingShape
267		default:
268			return CodeSchemaViolation
269		}
270	}
271	
272	func dedupe(in []Issue) []Issue {
273		seen := map[string]bool{}
274		out := in[:0]
275		for _, is := range in {
276			k := is.Path + "\x00" + is.Code
277			if seen[k] {
278				continue
279			}
280			seen[k] = true
281			out = append(out, is)
282		}
283		return out
284	}
285	
286	// unsupportedForAPI are the JSON Schema keywords Claude's structured outputs
287	// reject with a 400. The backend keeps them in the full schema and enforces
288	// them itself; the copy sent to the model drops them (D14).
289	var unsupportedForAPI = []string{
290		"$schema", "$id", "minimum", "maximum", "exclusiveMinimum", "exclusiveMaximum", "multipleOf",
291		"minLength", "maxLength", "maxItems", "uniqueItems", "minProperties", "maxProperties",
292	}
293	
294	// StripForAPI returns a deep copy of a schema without the keywords that
295	// structured outputs do not support. minItems is kept only when it is 0 or 1.
296	func StripForAPI(doc map[string]any) map[string]any {
297		out, _ := strip(doc).(map[string]any)
298		return out
299	}
```

### Araç çağrısı: Grep

```
{
 "pattern": "Languages",
 "path": "~/Desktop/case_study_claude/backend/internal/segment",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/segment/registry.go:37:// Languages are the values of the language field (users.language).
backend/internal/segment/registry.go:38:var Languages = []string{"tr", "en"}
backend/internal/segment/schema.go:52:				"type": "array", "minItems": 1, "maxItems": len(Languages),
backend/internal/segment/schema.go:53:				"items": map[string]any{"type": "string", "enum": strs(Languages)},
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
14	const brief = ref('')
15	const channels = ref<ChannelName[]>(['sms', 'email'])
16	const ctaURL = ref('')
17	const sending = ref(false)
18	const error = ref<ApiError | null>(null)
19	
20	// A refusal of the brief is shown under the field (R1b); other errors in
21	// the banner, with a retry for the transient ones (R39c).
22	const briefError = ref('')
23	const briefCodes = new Set(['BRIEF_EMPTY', 'BRIEF_TOO_SHORT', 'BRIEF_TOO_LONG'])
24	const retryable = new Set(['NETWORK', 'UNAVAILABLE', 'INTERNAL'])
25	
26	// One key per user action: a retry after a network error reuses it, so the
27	// campaign is created at most once (R39b, S1). Editing the form starts a new
28	// action.
29	let key = ''
30	watch([brief, channels, ctaURL], () => {
31	  key = ''
32	  briefError.value = ''
33	})
34	
35	const valid = computed(() => {
36	  const n = countRunes(trimSpace(brief.value))
37	  return n >= 10 && n <= 2000 && channels.value.length > 0
38	})
39	
40	async function submit() {
41	  if (!valid.value || sending.value) return
42	  key ||= newIdempotencyKey()
43	  sending.value = true
44	  try {
45	    const body: Record<string, unknown> = { brief: brief.value, channels: channels.value }
46	    if (trimSpace(ctaURL.value)) body.cta_url = trimSpace(ctaURL.value)
47	    const r = await request<CampaignDetail>('/api/campaigns', { method: 'POST', body, idempotencyKey: key })
48	    await router.push(`/kampanyalar/${r.data.id}`)
49	  } catch (e) {
50	    const err = toApiError(e)
51	    const field = err.errors.find((f) => f.path === '/brief')
52	    if (briefCodes.has(err.code)) {
53	      briefError.value = errorMessage(err.code, err.params)
54	      error.value = null
55	    } else if (field) {
56	      briefError.value = fieldMessage(field.code, field.params)
57	      error.value = null
58	    } else {
59	      error.value = err
60	    }
61	  } finally {
62	    sending.value = false
63	  }
64	}
65	</script>
66	
67	<template>
68	  <main class="page">
69	    <h1>Yeni kampanya</h1>
70	    <form
71	      class="form"
72	      @submit.prevent="submit"
73	    >
74	      <BriefEditor
75	        v-model="brief"
76	        :disabled="sending"
77	        :server-error="briefError"
78	      />
79	      <ChannelToggles
80	        v-model="channels"
81	        :disabled="sending"
82	      />
83	      <label class="cta">
84	        Kampanya bağlantısı (isteğe bağlı, yalnızca e-postada)
85	        <input
86	          v-model="ctaURL"
87	          type="url"
88	          placeholder="https://"
89	          :disabled="sending"
90	        >
91	      </label>
92	      <ErrorBanner
93	        :error="error"
94	        :retry="error !== null && retryable.has(error.code)"
95	        @retry="submit"
96	      />
97	      <div>
98	        <button
99	          type="submit"
100	          :disabled="!valid || sending"
101	          data-test="create"
102	        >
103	          {{ sending ? 'Oluşturuluyor…' : 'Kampanyayı oluştur' }}
104	        </button>
105	      </div>
106	    </form>
107	  </main>
108	</template>
109	
110	<style scoped>
111	.form {
112	  display: grid;
113	  gap: 1rem;
114	}
115	.cta {
116	  display: grid;
117	  gap: 0.35rem;
118	}
119	.cta input {
120	  font: inherit;
121	  padding: 0.5rem;
122	  border: 1px solid #cbd2d9;
123	  border-radius: 6px;
124	}
125	</style>
126	
```

### Araç çağrısı: Glob

```
{
 "pattern": "web/src/api/**/*",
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

### Araç çağrısı: Glob

```
{
 "pattern": "web/src/components/ChannelToggles.vue",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
web/src/components/ChannelToggles.vue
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
21	    >
22	      <input
23	        type="checkbox"
24	        :checked="channels.includes(name)"
25	        :disabled="disabled || (channels.length === 1 && channels.includes(name))"
26	        :data-test="`channel-${name}`"
27	        @change="toggle(name, ($event.target as HTMLInputElement).checked)"
28	      >
29	      {{ channelLabels[name] }}
30	    </label>
31	  </fieldset>
32	</template>
33	
34	<style scoped>
35	.channels {
36	  border: none;
37	  padding: 0;
38	  margin: 0;
39	  display: flex;
40	  gap: 1.2rem;
41	  align-items: center;
42	}
43	legend {
44	  font-weight: 600;
45	  margin-bottom: 0.35rem;
46	}
47	</style>
48	
```

### Araç çağrısı: Glob

```
{
 "pattern": "backend/internal/idem/*.go",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
backend/internal/idem/idem_test.go
backend/internal/idem/idem.go
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/idem/idem.go"
}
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
120	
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
5	import { errorMessage, fieldMessage } from '../i18n/errors'
6	
7	const props = withDefaults(defineProps<{ error: ApiError | null; retry?: boolean }>(), { retry: false })
8	const emit = defineEmits<{ retry: [] }>()
9	
10	// RATE_LIMITED carries the wait in seconds (R36g). It is counted down on the
11	// screen, and the message goes away when the wait is over: a fixed "4 sn
12	// sonra" would soon be untrue.
13	const left = ref<number | null>(null)
14	let tick: ReturnType<typeof setInterval> | undefined
15	function stop() {
16	  if (tick !== undefined) clearInterval(tick)
17	  tick = undefined
18	}
19	watch(
20	  () => props.error,
21	  (e) => {
22	    stop()
23	    const wait = e?.code === 'RATE_LIMITED' ? Number(e.params.retry_after) : NaN
24	    left.value = Number.isFinite(wait) && wait > 0 ? Math.ceil(wait) : null
25	    if (left.value === null) return
26	    tick = setInterval(() => {
27	      if (left.value !== null && left.value > 0) left.value -= 1
28	      if (left.value === 0) stop()
29	    }, 1000)
30	  },
31	  { immediate: true },
32	)
33	onBeforeUnmount(stop)
34	
35	const shown = computed(() => props.error !== null && left.value !== 0)
36	const message = computed(() => {
37	  if (!props.error) return ''
38	  const params = left.value === null ? props.error.params : { ...props.error.params, retry_after: left.value }
39	  return errorMessage(props.error.code, params)
40	})
41	</script>
42	
43	<template>
44	  <div
45	    v-if="error && shown"
46	    class="error"
47	    role="alert"
48	    data-test="error"
49	  >
50	    <p>{{ message }}</p>
51	    <ul v-if="error.errors.length">
52	      <li
53	        v-for="(f, i) in error.errors"
54	        :key="i"
55	      >
56	        {{ fieldMessage(f.code, f.params) }}
57	      </li>
58	    </ul>
59	    <button
60	      v-if="retry"
61	      type="button"
62	      data-test="retry"
63	      @click="emit('retry')"
64	    >
65	      Tekrar dene
66	    </button>
67	  </div>
68	</template>
69	
70	<style scoped>
71	.error {
72	  border: 1px solid #f29b9b;
73	  background: #fff5f5;
74	  color: #610316;
75	  padding: 0.75rem 1rem;
76	  border-radius: 6px;
77	}
78	.error p {
79	  margin: 0 0 0.4rem;
80	}
81	ul {
82	  margin: 0 0 0.4rem;
83	  padding-left: 1.2rem;
84	}
85	</style>
86	
```

### Araç çağrısı: Grep

```
{
 "pattern": "RATE_LIMITED|retry_after",
 "path": "~/Desktop/case_study_claude/web/src",
 "output_mode": "content",
 "-n": true,
 "-C": 3
}
```

#### Araç sonucu

```
web/src/__tests__/errors.spec.ts-41-})
web/src/__tests__/errors.spec.ts-42-
web/src/__tests__/errors.spec.ts-43-describe('rate limit text (R36g)', () => {
web/src/__tests__/errors.spec.ts:44:  it('fills the wait the API sends in params.retry_after', () => {
web/src/__tests__/errors.spec.ts:45:    const text = errorMessage('RATE_LIMITED', { retry_after: 30 })
web/src/__tests__/errors.spec.ts-46-    expect(text).toContain('30 sn')
web/src/__tests__/errors.spec.ts-47-    expect(text).not.toMatch(/[{}]/)
web/src/__tests__/errors.spec.ts-48-  })
--
web/src/__tests__/ui-gaps.spec.ts-180-  it('counts the wait down and takes the message away when it is over', async () => {
web/src/__tests__/ui-gaps.spec.ts-181-    vi.useFakeTimers()
web/src/__tests__/ui-gaps.spec.ts-182-    try {
web/src/__tests__/ui-gaps.spec.ts:183:      const w = mount(ErrorBanner, { props: { error: new ApiError(429, 'RATE_LIMITED', 'x', { retry_after: 3 }) } })
web/src/__tests__/ui-gaps.spec.ts-184-      expect(w.text()).toContain('3 sn sonra')
web/src/__tests__/ui-gaps.spec.ts-185-      await vi.advanceTimersByTimeAsync(1000)
web/src/__tests__/ui-gaps.spec.ts-186-      expect(w.text()).toContain('2 sn sonra')
--
web/src/__tests__/ui-gaps.spec.ts-188-      expect(w.find('[data-test="error"]').exists()).toBe(false)
web/src/__tests__/ui-gaps.spec.ts-189-
web/src/__tests__/ui-gaps.spec.ts-190-      // A new refusal shows again with its own wait.
web/src/__tests__/ui-gaps.spec.ts:191:      await w.setProps({ error: new ApiError(429, 'RATE_LIMITED', 'x', { retry_after: 5 }) })
web/src/__tests__/ui-gaps.spec.ts-192-      expect(w.text()).toContain('5 sn sonra')
web/src/__tests__/ui-gaps.spec.ts-193-    } finally {
web/src/__tests__/ui-gaps.spec.ts-194-      vi.useRealTimers()
--
web/src/components/ErrorBanner.vue-7-const props = withDefaults(defineProps<{ error: ApiError | null; retry?: boolean }>(), { retry: false })
web/src/components/ErrorBanner.vue-8-const emit = defineEmits<{ retry: [] }>()
web/src/components/ErrorBanner.vue-9-
web/src/components/ErrorBanner.vue:10:// RATE_LIMITED carries the wait in seconds (R36g). It is counted down on the
web/src/components/ErrorBanner.vue-11-// screen, and the message goes away when the wait is over: a fixed "4 sn
web/src/components/ErrorBanner.vue-12-// sonra" would soon be untrue.
web/src/components/ErrorBanner.vue-13-const left = ref<number | null>(null)
--
web/src/components/ErrorBanner.vue-20-  () => props.error,
web/src/components/ErrorBanner.vue-21-  (e) => {
web/src/components/ErrorBanner.vue-22-    stop()
web/src/components/ErrorBanner.vue:23:    const wait = e?.code === 'RATE_LIMITED' ? Number(e.params.retry_after) : NaN
web/src/components/ErrorBanner.vue-24-    left.value = Number.isFinite(wait) && wait > 0 ? Math.ceil(wait) : null
web/src/components/ErrorBanner.vue-25-    if (left.value === null) return
web/src/components/ErrorBanner.vue-26-    tick = setInterval(() => {
--
web/src/components/ErrorBanner.vue-35-const shown = computed(() => props.error !== null && left.value !== 0)
web/src/components/ErrorBanner.vue-36-const message = computed(() => {
web/src/components/ErrorBanner.vue-37-  if (!props.error) return ''
web/src/components/ErrorBanner.vue:38:  const params = left.value === null ? props.error.params : { ...props.error.params, retry_after: left.value }
web/src/components/ErrorBanner.vue-39-  return errorMessage(props.error.code, params)
web/src/components/ErrorBanner.vue-40-})
web/src/components/ErrorBanner.vue-41-</script>
--
web/src/i18n/errors.ts-35-  LLM_TIMEOUT: 'Dil modeli zamanında yanıt vermedi. Tekrar deneyin.',
web/src/i18n/errors.ts-36-  LLM_REQUEST_REJECTED: 'Dil modeli isteği kabul etmedi. Sorun sürerse yöneticinize bildirin.',
web/src/i18n/errors.ts-37-  LLM_AUTH_FAILED: 'Dil modeli hesabına erişilemedi. Yöneticinize bildirin.',
web/src/i18n/errors.ts:38:  RATE_LIMITED: 'Kısa sürede çok fazla üretim başlatıldı. {retry_after} sn sonra tekrar deneyin.',
web/src/i18n/errors.ts-39-  CONTENT_INVALID: 'İçerik geçersiz.',
web/src/i18n/errors.ts-40-  SEGMENT_REQUIRED: 'İçerik üretmek için önce kitleyi çıkarın.',
web/src/i18n/errors.ts-41-  CONTENT_REQUIRED: 'Önizleme için önce içerik üretin ya da yazın.',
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

### Araç çağrısı: Grep

```
{
 "pattern": "retry_after|RateLimited|RATE_LIMITED",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content",
 "-n": true,
 "glob": "!*_test.go"
}
```

#### Araç sonucu

```
backend/internal/api/ratelimit.go:140:// 429 RATE_LIMITED with Retry-After and the wait in whole seconds. A request
backend/internal/api/ratelimit.go:152:			a.fail(w, r, apperr.New(apperr.RateLimited, "too many LLM requests from this client").With("retry_after", secs))
backend/internal/apperr/apperr.go:103:	RateLimited            = "RATE_LIMITED"
backend/internal/apperr/apperr.go:157:	RateLimited:            http.StatusTooManyRequests,
backend/internal/testkit/sendcheck.go:23:	RateLimited, Fault429, Peak      int
backend/internal/testkit/sendcheck.go:47:			&c.DoubleAccept, &c.Requests, &c.Attempts, &c.RateLimited, &c.Fault429, &c.Peak); err != nil {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/ratelimit.go",
 "offset": 120,
 "limit": 50
}
```

#### Araç sonucu

```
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
75	  failedSave = null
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
91	// The values of a failed save: "Tekrar dene" saves them again instead of
92	// asking for a new rule, which would throw the edits away (R39f).
93	let failedSave: Condition[] | null = null
94	
95	async function retry() {
96	  if (error.value?.code === 'VERSION_CONFLICT' && store.detail) {
97	    error.value = null
98	    failedSave = null
99	    await store.load(store.detail.id)
100	    return
101	  }
102	  if (failedSave) {
103	    await saveValues(failedSave)
104	    return
105	  }
106	  await generate()
107	}
108	
109	async function saveValues(conditions: Condition[]) {
110	  const s = segment.value
111	  if (!s) return
112	  saving.value = true
113	  try {
114	    await store.putSegment({ conditions, unmapped: s.rule.unmapped, channel_hint: s.rule.channel_hint })
115	    error.value = null
116	    failedSave = null
117	    editing.value = false
118	  } catch (e) {
119	    error.value = toApiError(e)
120	    failedSave = conditions
121	  } finally {
122	    saving.value = false
123	  }
124	}
125	</script>
126	
127	<template>
128	  <section class="card">
129	    <h2>Kitle</h2>
130	
131	    <div class="actions">
132	      <button
133	        type="button"
134	        :disabled="disabled"
135	        data-test="generate-segment"
136	        @click="generate"
137	      >
138	        {{ segment ? 'Kitleyi yeniden çıkar' : 'Kitleyi çıkar' }}
139	      </button>
140	      <span
141	        v-if="store.generating"
142	        class="muted"
143	        data-test="generating"
144	      >
145	        Kitle çıkarılıyor… {{ elapsed }} sn
146	      </span>
147	      <span
148	        v-else-if="elsewhere"
149	        class="muted"
150	        data-test="generating-elsewhere"
151	      >
152	        Bu kampanya için başka bir sekmede üretim sürüyor; bitince düğme açılır.
153	        <button
154	          type="button"
155	          data-test="refresh-generation"
156	          @click="store.refresh()"
157	        >
158	          Yenile
159	        </button>
160	      </span>
161	    </div>
162	
163	    <div
164	      v-if="error"
165	      data-test="segment-error"
166	    >
167	      <ErrorBanner
168	        :error="error"
169	        :retry="retryable.has(error.code)"
170	        @retry="retry"
171	      />
172	      <p
173	        v-if="reason"
174	        class="reason"
175	        data-test="uninterpretable-reason"
176	      >
177	        {{ reason }}
178	      </p>
179	    </div>
180	
181	    <template v-if="segment">
182	      <template v-if="!editing">
183	        <RuleList
184	          :rule="segment.rule"
185	          :cities="meta.meta?.cities ?? []"
186	        />
187	        <p
188	          class="muted"
189	          data-test="provenance"
190	        >
191	          <template v-if="segment.source === 'human'">
192	            Değerler elle düzeltildi.
193	          </template>
194	          <template v-else-if="segment.llm">
195	            {{ segment.llm.attempts > 1 ? `${segment.llm.attempts} denemede üretildi.` : 'İlk denemede üretildi.' }}
196	            <template v-if="segment.llm.fallback_used">
197	              Yanıtı yedek model verdi ({{ segment.llm.served_model }}).
198	            </template>
199	          </template>
200	        </p>
201	        <div>
202	          <button
203	            type="button"
204	            :disabled="disabled"
205	            data-test="edit-values"
206	            @click="editing = true"
207	          >
208	            Değerleri düzelt
209	          </button>
210	        </div>
211	      </template>
212	      <SegmentValueForm
213	        v-else
214	        :rule="segment.rule"
215	        :cities="meta.meta?.cities ?? []"
216	        :disabled="disabled"
217	        @submit="saveValues"
218	        @cancel="editing = false"
219	      />
220	      <SegmentWarnings :warnings="segment.warnings" />
221	      <p
222	        v-if="suggestion"
223	        class="hint"
224	        data-test="channel-hint"
225	      >
226	        Brief {{ suggestion.map((c) => channelLabels[c]).join(' ve ') }} kanalını istiyor.
227	        <button
228	          type="button"
229	          :disabled="disabled"
230	          @click="emit('applyChannels', suggestion)"
231	        >
232	          Öneriyi uygula
233	        </button>
234	      </p>
235	      <AudienceCounts
236	        :counts="segment.counts"
237	        :channels="store.detail?.channels ?? []"
238	      />
239	    </template>
240	    <p
241	      v-else-if="!store.generating"
242	      data-test="no-segment"
243	    >
244	      Bu kampanyanın kitle kuralı henüz yok. "Kitleyi çıkar" brief'i bir kurala çevirir.
245	    </p>
246	  </section>
247	</template>
248	
249	<style scoped>
250	.card {
251	  background: #fff;
252	  border: 1px solid #e4e7eb;
253	  border-radius: 8px;
254	  padding: 1rem 1.2rem;
255	  margin: 1rem 0;
256	  display: grid;
257	  gap: 0.8rem;
258	}
259	.card h2 {
260	  margin: 0;
261	  font-size: 1.1rem;
262	}
263	.actions {
264	  display: flex;
265	  flex-wrap: wrap;
266	  gap: 0.8rem;
267	  align-items: center;
268	}
269	.muted {
270	  color: #7b8794;
271	  margin: 0;
272	}
273	.reason {
274	  margin: 0.4rem 0 0;
275	  white-space: pre-wrap;
276	  overflow-wrap: anywhere;
277	}
278	.hint {
279	  margin: 0;
280	}
281	</style>
282	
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
83	  // R8d: the content editor holds unsaved changes; approval waits for them.
84	  const contentDirty = ref(false)
85	  async function generateSegment(): Promise<void> {
86	    const current = detail.value
87	    if (!current || generating.value) return
88	    generating.value = true
89	    try {
90	      const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/segment`, {
91	        method: 'POST',
92	        body: {},
93	        ifMatch: current.version,
94	      })
95	      detail.value = r.data
96	    } finally {
97	      generating.value = false
98	    }
99	  }
100	
101	  // Values corrected by a person go through the same validator (Y7, R5c).
102	  async function putSegment(input: SegmentInput): Promise<void> {
103	    const current = detail.value
104	    if (!current) return
105	    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/segment`, {
106	      method: 'PUT',
107	      body: input,
108	      ifMatch: current.version,
109	    })
110	    detail.value = r.data
111	  }
112	
113	  const idleRun = (): ContentRun => ({ status: 'idle', attempt: 0, draft: emptyTexts(), discarded: [], error: null })
114	  const content = ref<ContentRun>(idleRun())
115	
116	  // Streams the content generation (R7): the draft fills as the model writes;
117	  // a discarded draft is cleared; only the validated result replaces the
118	  // campaign (R7c). Without a terminal event the stream broke (NETWORK).
119	  async function generateContent(): Promise<void> {
120	    const current = detail.value
121	    const run = content.value
122	    if (!current || run.status === 'waiting' || run.status === 'streaming') return
123	    content.value = { status: 'waiting', attempt: 1, draft: emptyTexts(), discarded: [], error: null }
124	    let ended = false
125	    try {
126	      await postSSE(`/api/campaigns/${current.id}/content`, { body: {}, ifMatch: current.version }, (e) => {
127	        const data = JSON.parse(e.data) as Record<string, unknown>
128	        const r = content.value
129	        const n = Number(data.n ?? 0)
130	        switch (e.event) {
131	          case 'attempt':
132	            if (n > r.attempt) {
133	              r.attempt = n
134	              r.draft = emptyTexts()
135	              r.status = 'waiting'
136	            }
137	            break
138	          case 'field_delta':
139	            if (n === r.attempt || n === 0) {
140	              const field = data.field as ContentField
141	              if (field in r.draft) r.draft[field] += String(data.text ?? '')
142	              r.status = 'streaming'
143	            }
144	            break
145	          case 'draft_discarded':
146	            r.discarded.push({ n, reason: String(data.reason ?? ''), errors: (data.errors as FieldError[] | null) ?? [] })
147	            if (n === r.attempt) r.draft = emptyTexts()
148	            break
149	          case 'result':
150	            detail.value = data as unknown as CampaignDetail
151	            r.status = 'done'
152	            ended = true
153	            break
154	          case 'error':
155	            r.status = 'error'
156	            r.error = errorFromEvent(data)
157	            ended = true
158	            break
159	        }
160	      })
161	      if (!ended) {
162	        content.value.status = 'error'
163	        content.value.error = new ApiError(0, 'NETWORK', 'the stream ended early')
164	      }
165	    } catch (e) {
166	      content.value.status = 'error'
167	      content.value.error = toApiError(e)
168	    }
169	  }
170	
171	  /**
172	   * "Tekrar dene" after a failed generation reads the campaign first (R39c,
173	   * D13). True when the fresh campaign is the answer: the failure was a
174	   * version conflict, or a broken stream had saved its result after all; the
175	   * error is cleared then. False when a new generation should start: it goes
176	   * with the version just read.
177	   */
178	  async function refreshForContentRetry(): Promise<boolean> {
179	    const failed = content.value.error?.code
180	    const before = detail.value?.content?.id ?? null
181	    await refresh()
182	    if (failed === 'VERSION_CONFLICT' || (detail.value?.content?.id ?? null) !== before) {
183	      content.value = idleRun()
184	      return true
185	    }
186	    return false
187	  }
188	
189	  // One Idempotency-Key per action, kept until the action succeeds: a retry
190	  // after a lost answer repeats the same request and gets the server's first
191	  // answer instead of acting twice (R39b, D13).
192	  const actionKeys = new Map<string, string>()
193	  function actionKey(action: string): string {
194	    let key = actionKeys.get(action)
195	    if (!key) {
196	      key = newIdempotencyKey()
197	      actionKeys.set(action, key)
198	    }
199	    return key
200	  }
201	
202	  // Approval locks the campaign at the version the person saw; every
203	  // warning is accepted by its id, with the reason (R13, R13g).
204	  async function approve(acks: string[], note: string): Promise<void> {
205	    const current = detail.value
206	    if (!current) return
207	    const body = note === '' ? { acks } : { acks, note }
208	    const action = `approve:${current.id}:${current.version}:${JSON.stringify(body)}`
209	    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/approve`, {
210	      method: 'POST',
211	      body,
212	      ifMatch: current.version,
213	      idempotencyKey: actionKey(action),
214	    })
215	    actionKeys.delete(action)
216	    detail.value = r.data
217	  }
218	
219	  // Send queues the approved campaign (R14a); the page reads it again for the
220	  // dashboard.
221	  async function send(): Promise<SendResult | null> {
222	    const current = detail.value
223	    if (!current) return null
224	    const action = `send:${current.id}:${current.version}`
225	    const r = await request<SendResult>(`/api/campaigns/${current.id}/send`, {
226	      method: 'POST',
227	      body: {},
228	      ifMatch: current.version,
229	      idempotencyKey: actionKey(action),
230	    })
231	    actionKeys.delete(action)
232	    await refresh()
233	    return r.data
234	  }
235	
236	  // Texts written or edited by a person go through the same checks (R11).
237	  async function putContent(texts: ContentTexts): Promise<void> {
238	    const current = detail.value
239	    if (!current) return
240	    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/content`, {
241	      method: 'PUT',
242	      body: texts,
243	      ifMatch: current.version,
244	    })
245	    detail.value = r.data
246	  }
247	
248	  // R32d: every recorded model call of the open campaign, oldest first.
249	  async function loadLLMCalls(): Promise<LLMCall[]> {
250	    const current = detail.value
251	    if (!current) throw new ApiError(0, 'NOT_FOUND', 'no campaign')
252	    return (await request<{ calls: LLMCall[] }>(`/api/campaigns/${current.id}/llm-calls`)).data.calls
253	  }
254	
255	  async function loadPreview(userId?: number): Promise<Preview> {
256	    const current = detail.value
257	    if (!current) throw new ApiError(0, 'NOT_FOUND', 'no campaign')
258	    const q = userId ? `?user_id=${userId}` : ''
259	    return (await request<Preview>(`/api/campaigns/${current.id}/preview${q}`)).data
260	  }
261	
262	  return {
263	    detail, loading, error, load, refresh, patch, contentDirty,
264	    generating, generateSegment, putSegment,
265	    content, generateContent, refreshForContentRetry, putContent, loadPreview, loadLLMCalls,
266	    approve, send,
267	  }
268	})
269	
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
188	  flex-wrap: wrap;
189	  align-items: center;
190	  gap: 0.8rem;
191	}
192	.version {
193	  color: #7b8794;
194	  font-size: 0.85rem;
195	}
196	.card {
197	  background: #fff;
198	  border: 1px solid #e4e7eb;
199	  border-radius: 8px;
200	  padding: 1rem 1.2rem;
201	  margin: 1rem 0;
202	  display: grid;
203	  gap: 0.8rem;
204	}
205	.card h2 {
206	  margin: 0;
207	  font-size: 1.1rem;
208	}
209	.brief {
210	  margin: 0;
211	  white-space: pre-wrap;
212	  overflow-wrap: anywhere;
213	}
214	.actions {
215	  display: flex;
216	  flex-wrap: wrap;
217	  gap: 0.6rem;
218	}
219	.cta {
220	  margin: 0;
221	  color: #52606d;
222	  overflow-wrap: anywhere;
223	}
224	</style>
225	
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
68	textarea {
69	  width: 100%;
70	  box-sizing: border-box;
71	  font: inherit;
72	  padding: 0.6rem;
73	  border: 1px solid #cbd2d9;
74	  border-radius: 6px;
75	  resize: vertical;
76	}
77	.meta {
78	  display: flex;
79	  justify-content: space-between;
80	  gap: 0.5rem;
81	}
82	.hint {
83	  font-size: 0.8rem;
84	  color: #616e7c;
85	}
86	.problem {
87	  margin: 0;
88	  color: #ab091e;
89	  font-size: 0.85rem;
90	}
91	</style>
92	
```

### Araç çağrısı: Glob

```
{
 "pattern": "web/src/text/*",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
web/src/text/count.ts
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

### Araç çağrısı: Glob

```
{
 "pattern": "web/src/components/CharCounter.vue",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
web/src/components/CharCounter.vue
```

### Araç çağrısı: Grep

```
{
 "pattern": "BriefTooShort|BriefEmpty|BriefTooLong|MinBrief|MaxBrief",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content",
 "-n": true,
 "glob": "!*_test.go",
 "-C": 3
}
```

#### Araç sonucu

```
backend/internal/apperr/apperr.go-80-
backend/internal/apperr/apperr.go-81-// Domain codes.
backend/internal/apperr/apperr.go-82-const (
backend/internal/apperr/apperr.go:83:	BriefEmpty        = "BRIEF_EMPTY"
backend/internal/apperr/apperr.go:84:	BriefTooShort     = "BRIEF_TOO_SHORT"
backend/internal/apperr/apperr.go:85:	BriefTooLong      = "BRIEF_TOO_LONG"
backend/internal/apperr/apperr.go-86-	ChannelsInvalid   = "CHANNELS_INVALID"
backend/internal/apperr/apperr.go-87-	CTAURLInvalid     = "CTA_URL_INVALID"
backend/internal/apperr/apperr.go-88-	SegmentInvalid    = "SEGMENT_INVALID"
--
backend/internal/apperr/apperr.go-137-	ApprovalNoteRequired:   http.StatusUnprocessableEntity,
backend/internal/apperr/apperr.go-138-	Unavailable:            http.StatusServiceUnavailable,
backend/internal/apperr/apperr.go-139-
backend/internal/apperr/apperr.go:140:	BriefEmpty:        http.StatusUnprocessableEntity,
backend/internal/apperr/apperr.go:141:	BriefTooShort:     http.StatusUnprocessableEntity,
backend/internal/apperr/apperr.go:142:	BriefTooLong:      http.StatusUnprocessableEntity,
backend/internal/apperr/apperr.go-143-	ChannelsInvalid:   http.StatusUnprocessableEntity,
backend/internal/apperr/apperr.go-144-	CTAURLInvalid:     http.StatusUnprocessableEntity,
backend/internal/apperr/apperr.go-145-	SegmentInvalid:    http.StatusUnprocessableEntity,
--
backend/internal/campaign/service.go-371-	n := textx.Len(brief)
backend/internal/campaign/service.go-372-	switch {
backend/internal/campaign/service.go-373-	case n == 0:
backend/internal/campaign/service.go:374:		return "", apperr.New(apperr.BriefEmpty, "the brief is empty")
backend/internal/campaign/service.go-375-	case n < BriefMin:
backend/internal/campaign/service.go:376:		return "", apperr.New(apperr.BriefTooShort, "the brief is too short").With("min", BriefMin).With("length", n)
backend/internal/campaign/service.go-377-	case n > BriefMax:
backend/internal/campaign/service.go:378:		return "", apperr.New(apperr.BriefTooLong, "the brief is too long").With("max", BriefMax).With("length", n)
backend/internal/campaign/service.go-379-	}
backend/internal/campaign/service.go-380-	return brief, nil
backend/internal/campaign/service.go-381-}
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/service.go",
 "offset": 355,
 "limit": 30
}
```

#### Araç sonucu

```
355		if err != nil {
356			return c, err
357		}
358		if err := json.Unmarshal(b, &c); err != nil {
359			return c, err
360		}
361		if !ids.Valid(c.ID) {
362			return c, errors.New("invalid cursor id")
363		}
364		return c, nil
365	}
366	
367	// checkBrief normalizes (NFC, trimmed) and checks the length in code points
368	// (R1, Y4).
369	func checkBrief(s string) (string, error) {
370		brief := textx.TrimSpace(textx.NFC(s))
371		n := textx.Len(brief)
372		switch {
373		case n == 0:
374			return "", apperr.New(apperr.BriefEmpty, "the brief is empty")
375		case n < BriefMin:
376			return "", apperr.New(apperr.BriefTooShort, "the brief is too short").With("min", BriefMin).With("length", n)
377		case n > BriefMax:
378			return "", apperr.New(apperr.BriefTooLong, "the brief is too long").With("max", BriefMax).With("length", n)
379		}
380		return brief, nil
381	}
382	
383	// checkChannels accepts a non-empty subset of sms and email and returns it in
384	// canonical order.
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
30	  color: #616e7c;
31	  font-variant-numeric: tabular-nums;
32	}
33	.over {
34	  color: #ab091e;
35	  font-weight: 600;
36	}
37	</style>
38	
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
9	
10	// Edits the three texts (R11), or writes them from scratch when there is no
11	// content yet (R25c: the model could not write it). The counters measure
12	// like the server: the text as it is stored, the audience's longest values
13	// and the SMS footer included, the body at least as written (Y4, shared
14	// vectors); the server checks again on save.
15	const props = withDefaults(defineProps<{ saved: ContentVersion | null; env: ContentEnv | null; disabled?: boolean }>(), {
16	  disabled: false,
17	})
18	const store = useCampaignStore()
19	
20	const empty: ContentTexts = { sms_text: '', email_subject: '', email_body: '' }
21	const start = props.saved?.content ?? empty
22	const draft = ref<ContentTexts>({ ...start })
23	const saving = ref(false)
24	const error = ref<ApiError | null>(null)
25	const help = 'Kişiselleştirme: {{first_name}}, {{last_name}}, {{city}}. Sayaçlar kitledeki en uzun değerlerle ve SMS altbilgisiyle en kötü durumu gösterir.'
26	
27	const vars = computed(() => props.env?.variables ?? [])
28	const footer = computed(() => props.env?.sms_footer ?? '')
29	const smsLen = computed(() => fieldLength('sms_text', draft.value.sms_text, props.env?.bounds.sms ?? {}, footer.value, vars.value))
30	const subjectLen = computed(() => fieldLength('email_subject', draft.value.email_subject, props.env?.bounds.email ?? {}, '', vars.value))
31	const bodyLen = computed(() => fieldLength('email_body', draft.value.email_body, props.env?.bounds.email ?? {}, '', vars.value))
32	// R8e: the parts of the SMS as it goes out, the footer on its own line.
33	const sms = computed(() => {
34	  const text = normalizeText('sms_text', draft.value.sms_text)
35	  return smsInfo(footer.value === '' ? text : `${text}\n${footer.value}`)
36	})
37	const over = computed(() => smsLen.value > 160 || subjectLen.value > 80 || bodyLen.value > 5000)
38	const changed = computed(
39	  () =>
40	    draft.value.sms_text !== start.sms_text ||
41	    draft.value.email_subject !== start.email_subject ||
42	    draft.value.email_body !== start.email_body,
43	)
44	
45	// R8d: what is left of each limit, or by how much it is exceeded.
46	function remaining(length: number, limit: number): string {
47	  return length <= limit ? `kalan ${limit - length}` : `${limit} sınırını ${length - limit} aşıyor`
48	}
49	
50	// Approval waits for unsaved edits (R8d): they would not be what is approved.
51	watch(changed, (v) => {
52	  store.contentDirty = v
53	}, { immediate: true })
54	onBeforeUnmount(() => {
55	  store.contentDirty = false
56	})
57	
58	async function save() {
59	  saving.value = true
60	  try {
61	    await store.putContent(draft.value)
62	    error.value = null
63	  } catch (e) {
64	    error.value = toApiError(e)
65	  } finally {
66	    saving.value = false
67	  }
68	}
69	</script>
70	
71	<template>
72	  <form
73	    class="editor"
74	    data-test="content-editor"
75	    @submit.prevent="save"
76	  >
77	    <label>
78	      <span class="head">SMS
79	        <span
80	          class="count"
81	          :class="{ over: smsLen > 160 }"
82	          data-test="count-sms_text"
83	        >{{ smsLen }} / 160</span>
84	      </span>
85	      <small
86	        class="remaining"
87	        :class="{ over: smsLen > 160 }"
88	        data-test="remaining-sms_text"
89	      >{{ remaining(smsLen, 160) }}</small>
90	      <textarea
91	        v-model="draft.sms_text"
92	        rows="3"
93	        :disabled="disabled || saving"
94	        data-test="edit-sms_text"
95	      />
96	      <small
97	        class="muted"
98	        data-test="sms-info"
99	      >{{ sms.encoding === 'gsm7' ? 'GSM-7' : 'UCS-2' }}, {{ sms.parts }} parça (bilgi; sınır her durumda 160 karakter)</small>
100	    </label>
101	    <label>
102	      <span class="head">Konu
103	        <span
104	          class="count"
105	          :class="{ over: subjectLen > 80 }"
106	          data-test="count-email_subject"
107	        >{{ subjectLen }} / 80</span>
108	      </span>
109	      <small
110	        class="remaining"
111	        :class="{ over: subjectLen > 80 }"
112	        data-test="remaining-email_subject"
113	      >{{ remaining(subjectLen, 80) }}</small>
114	      <input
115	        v-model="draft.email_subject"
116	        :disabled="disabled || saving"
117	        data-test="edit-email_subject"
118	      >
119	    </label>
120	    <label>
121	      <span class="head">Gövde
122	        <span
123	          class="count"
124	          :class="{ over: bodyLen > 5000 }"
125	          data-test="count-email_body"
126	        >{{ bodyLen }} / 5000</span>
127	      </span>
128	      <small
129	        class="remaining"
130	        :class="{ over: bodyLen > 5000 }"
131	        data-test="remaining-email_body"
132	      >{{ remaining(bodyLen, 5000) }}</small>
133	      <textarea
134	        v-model="draft.email_body"
135	        rows="8"
136	        :disabled="disabled || saving"
137	        data-test="edit-email_body"
138	      />
139	    </label>
140	    <p class="muted">
141	      {{ help }}
142	    </p>
143	    <ErrorBanner :error="error" />
144	    <div>
145	      <button
146	        type="submit"
147	        :disabled="disabled || saving || !changed || over"
148	        data-test="save-content"
149	      >
150	        Değişiklikleri kaydet
151	      </button>
152	    </div>
153	  </form>
154	</template>
155	
156	<style scoped>
157	.editor {
158	  display: grid;
159	  gap: 0.7rem;
160	}
161	label {
162	  display: grid;
163	  gap: 0.25rem;
164	}
165	.head {
166	  display: flex;
167	  justify-content: space-between;
168	  font-weight: 600;
169	}
170	.count {
171	  font-weight: 400;
172	  font-size: 0.85rem;
173	  color: #616e7c;
174	  font-variant-numeric: tabular-nums;
175	}
176	.remaining {
177	  font-size: 0.8rem;
178	  color: #616e7c;
179	}
180	.over {
181	  color: #ab091e;
182	  font-weight: 600;
183	}
184	textarea,
185	input {
186	  font: inherit;
187	  padding: 0.4rem;
188	}
189	.muted {
190	  color: #7b8794;
191	  margin: 0;
192	  font-size: 0.85rem;
193	}
194	</style>
195	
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
68	        :disabled="disabled"
69	        data-test="generate-content"
70	        @click="generate"
71	      >
72	        {{ saved ? 'İçeriği yeniden üret' : 'İçeriği üret' }}
73	      </button>
74	      <button
75	        v-if="!saved && !running && hasSegment && !writing"
76	        type="button"
77	        :disabled="disabled"
78	        data-test="write-content"
79	        @click="writing = true"
80	      >
81	        İçeriği elle yaz
82	      </button>
83	      <span
84	        v-if="!hasSegment"
85	        class="muted"
86	      >Önce kitleyi çıkarın: metinler kitledeki en uzun adlara göre ölçülür.</span>
87	    </div>
88	
89	    <template v-if="running">
90	      <p
91	        v-if="run.status === 'waiting'"
92	        class="muted"
93	        data-test="content-waiting"
94	      >
95	        İçerik hazırlanıyor… {{ elapsed }} sn
96	      </p>
97	      <div
98	        v-if="lastDiscard"
99	        class="discarded"
100	        data-test="draft-discarded"
101	      >
102	        <p>{{ discardText(lastDiscard.n, lastDiscard.reason) }}</p>
103	        <ul v-if="lastDiscard.errors.length">
104	          <li
105	            v-for="(e, i) in lastDiscard.errors"
106	            :key="i"
107	          >
108	            {{ fieldMessage(e.code, e.params) }}
109	          </li>
110	        </ul>
111	      </div>
112	      <div class="draft">
113	        <div
114	          v-for="f in fields"
115	          :key="f"
116	        >
117	          <h4>{{ fieldLabels[f] }}</h4>
118	          <p
119	            class="text"
120	            :data-test="`draft-${f}`"
121	          >
122	            {{ run.draft[f] }}
123	          </p>
124	        </div>
125	      </div>
126	    </template>
127	
128	    <div
129	      v-if="run.status === 'error'"
130	      data-test="content-error"
131	    >
132	      <ErrorBanner
133	        :error="run.error"
134	        retry
135	        @retry="retry"
136	      />
137	    </div>
138	
139	    <ContentEditor
140	      v-if="writing && !saved && !running"
141	      :saved="null"
142	      :env="store.detail?.content_env ?? null"
143	      :disabled="disabled"
144	    />
145	
146	    <template v-if="saved && !running">
147	      <p
148	        class="muted"
149	        data-test="content-provenance"
150	      >
151	        <template v-if="saved.source === 'human'">
152	          Elle yazıldı ya da düzenlendi (sürüm {{ saved.seq }}).
153	        </template>
154	        <template v-else-if="saved.llm">
155	          {{ saved.llm.attempts > 1 ? `${saved.llm.attempts} denemede üretildi` : 'İlk denemede üretildi' }} (sürüm {{ saved.seq }}).
156	        </template>
157	      </p>
158	      <ContentWarnings :warnings="saved.warnings" />
159	      <ContentEditor
160	        :key="saved.id"
161	        :saved="saved"
162	        :env="store.detail?.content_env ?? null"
163	        :disabled="disabled"
164	      />
165	      <RecipientPreview :key="`preview-${saved.id}`" />
166	    </template>
167	  </section>
168	</template>
169	
170	<style scoped>
171	.card {
172	  background: #fff;
173	  border: 1px solid #e4e7eb;
174	  border-radius: 8px;
175	  padding: 1rem 1.2rem;
176	  margin: 1rem 0;
177	  display: grid;
178	  gap: 0.8rem;
179	}
180	.card h2 {
181	  margin: 0;
182	  font-size: 1.1rem;
183	}
184	.actions {
185	  display: flex;
186	  flex-wrap: wrap;
187	  gap: 0.8rem;
188	  align-items: center;
189	}
190	.muted {
191	  color: #7b8794;
192	  margin: 0;
193	}
194	.draft h4 {
195	  margin: 0.4rem 0 0.2rem;
196	}
197	.text {
198	  margin: 0;
199	  white-space: pre-wrap;
200	  overflow-wrap: anywhere;
201	  background: #f5f7fa;
202	  padding: 0.4rem 0.6rem;
203	  border-radius: 4px;
204	  min-height: 1.2rem;
205	}
206	.discarded {
207	  border: 1px solid #f0d27a;
208	  background: #fffbea;
209	  padding: 0.5rem 0.8rem;
210	  border-radius: 6px;
211	}
212	.discarded p,
213	.discarded ul {
214	  margin: 0;
215	}
216	</style>
217	
```

### Araç çağrısı: Grep

```
{
 "pattern": "func \\(s \\*Service\\) (PutContent|SetContent|EditContent|SaveContent)|func .*PutContent",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/api/content_test.go:246:func TestPutContentChecks(t *testing.T) {
backend/internal/api/content_test.go:314:func TestPutContentNeedsCurrentVersionAndAudience(t *testing.T) {
backend/internal/campaign/content.go:188:func (s *Service) PutContent(ctx context.Context, id string, version int, in content.Content) (Detail, error) {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/content.go",
 "offset": 170,
 "limit": 90
}
```

#### Araç sonucu

```
170		j.mu.Unlock()
171		return d, nil
172	}
173	
174	// Close releases the lease if the job still holds it; it is safe to call
175	// more than once.
176	func (j *ContentJob) Close() {
177		j.mu.Lock()
178		defer j.mu.Unlock()
179		if j.released {
180			return
181		}
182		j.released = true
183		j.s.release(context.Background(), j.id, j.token)
184	}
185	
186	// PutContent stores texts written or edited by a person (R11) after the same
187	// checks as LLM output, in the worst case of the current audience.
188	func (s *Service) PutContent(ctx context.Context, id string, version int, in content.Content) (Detail, error) {
189		if !ids.Valid(id) {
190			return Detail{}, notFound()
191		}
192		c, err := get(ctx, s.db, id)
193		if err != nil {
194			return Detail{}, err
195		}
196		if c.SegmentVersionID == nil {
197			return Detail{}, apperr.New(apperr.SegmentRequired, "content needs an audience first")
198		}
199		sv, err := getSegmentVersion(ctx, s.db, *c.SegmentVersionID)
200		if err != nil {
201			return Detail{}, err
202		}
203		env, err := s.contentEnv(ctx, s.db, sv.Rule)
204		if err != nil {
205			return Detail{}, err
206		}
207		canon, issues := content.Check(in, env)
208		if len(issues) > 0 {
209			return Detail{}, apperr.New(apperr.ContentInvalid, "the content is invalid").WithFields(Fields(issues))
210		}
211		cv := ContentVersion{ID: ids.New(), Source: "human", Content: canon}
212		var d Detail
213		err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
214			if _, err := edit(ctx, tx, id, version, []assign{setContentVersion(cv.ID)}); err != nil {
215				return err
216			}
217			if err := insertContentVersion(ctx, tx, id, &cv, content.Warnings(c.Brief, c.CTAURL, c.Channels, canon)); err != nil {
218				return err
219			}
220			var err error
221			d, err = s.detail(ctx, tx, id)
222			return err
223		})
224		return d, err
225	}
226	
227	// Preview is the content rendered for one recipient and in the worst case
228	// (R10f).
229	type Preview struct {
230		WorstCase  Rendered    `json:"worst_case"`
231		Recipient  *Rendered   `json:"recipient"`
232		Recipients []Recipient `json:"recipients"`
233	}
234	
235	// Rendered is what a recipient would get. SMS includes the footer; the
236	// e-mail body includes the campaign link and the unsubscribe line, which
237	// BodyLen does not count (R9e).
238	type Rendered struct {
239		UserID       int64  `json:"user_id,omitempty"`
240		SMS          string `json:"sms"`
241		SMSLength    int    `json:"sms_length"`
242		EmailSubject string `json:"email_subject"`
243		EmailBody    string `json:"email_body"`
244		SubjectLen   int    `json:"subject_length"`
245		BodyLen      int    `json:"body_length"`
246	}
247	
248	// Recipient is one selectable recipient of the preview: no address.
249	type Recipient struct {
250		ID        int64  `json:"id"`
251		FirstName string `json:"first_name"`
252		LastName  string `json:"last_name"`
253	}
254	
255	// Preview renders the campaign's content (R10f): in the worst case of the
256	// audience, and for one recipient of it when userID is set.
257	func (s *Service) Preview(ctx context.Context, id string, userID int64) (Preview, error) {
258		if !ids.Valid(id) {
259			return Preview{}, notFound()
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
7	import { contentWarningText, warningText } from '../i18n/tr'
8	import { useCampaignStore } from '../stores/campaign'
9	import { countRunes, trimSpace } from '../text/count'
10	import ErrorBanner from './ErrorBanner.vue'
11	import SendDialog from './SendDialog.vue'
12	
13	// Approval (R13): what blocks it, the warnings to accept one by one with a
14	// reason (R12c, R13g), then the record and the send. Everything shown is
15	// text (R30b).
16	const props = withDefaults(defineProps<{ busy?: boolean }>(), { busy: false })
17	const store = useCampaignStore()
18	const acks = ref<string[]>([])
19	const note = ref('')
20	const approving = ref(false)
21	const error = ref<ApiError | null>(null)
22	
23	const d = computed(() => store.detail)
24	const readiness = computed(() => d.value?.readiness ?? null)
25	const warnings = computed(() => readiness.value?.warnings ?? [])
26	const blockers = computed(() => readiness.value?.blockers ?? [])
27	const allAccepted = computed(() => warnings.value.every((w) => acks.value.includes(w.id)))
28	const needsNote = computed(() => warnings.value.length > 0)
29	// The reason is counted like every text: code points after NFC (Y4); the
30	// browser's maxlength counts UTF-16 units and is not used.
31	const noteMax = 500
32	const noteLength = computed(() => countRunes(trimSpace(note.value)))
33	const canApprove = computed(
34	  () =>
35	    readiness.value?.ready === true &&
36	    allAccepted.value &&
37	    (!needsNote.value || trimSpace(note.value) !== '') &&
38	    noteLength.value <= noteMax &&
39	    !store.contentDirty &&
40	    !approving.value &&
41	    !props.busy,
42	)
43	
44	function text(w: ReadyWarning): string {
45	  return w.source === 'segment' ? warningText(w as Warning) : contentWarningText(w as Warning)
46	}
47	
48	async function approve() {
49	  approving.value = true
50	  try {
51	    await store.approve(
52	      warnings.value.map((w) => w.id),
53	      trimSpace(note.value),
54	    )
55	    error.value = null
56	  } catch (e) {
57	    error.value = toApiError(e)
58	  } finally {
59	    approving.value = false
60	  }
61	}
62	</script>
63	
64	<template>
65	  <section
66	    v-if="d"
67	    class="card"
68	    data-test="approval"
69	  >
70	    <h2>Onay</h2>
71	    <template v-if="d.status === 'draft' && readiness">
72	      <ul
73	        v-if="blockers.length"
74	        class="blockers"
75	        data-test="blockers"
76	      >
77	        <li
78	          v-for="b in blockers"
79	          :key="b.code"
80	        >
81	          {{ errorMessage(b.code, b.params) }}
82	          <ul v-if="b.errors?.length">
83	            <li
84	              v-for="(e, i) in b.errors"
85	              :key="i"
86	            >
87	              {{ fieldMessage(e.code, e.params) }}
88	            </li>
89	          </ul>
90	        </li>
91	      </ul>
92	      <div
93	        v-if="warnings.length"
94	        class="acks"
95	        data-test="ack-list"
96	      >
97	        <p>Onaylamadan önce her uyarıyı tek tek kabul edin:</p>
98	        <label
99	          v-for="w in warnings"
100	          :key="w.id"
101	        >
102	          <input
103	            v-model="acks"
104	            type="checkbox"
105	            :value="w.id"
106	            :data-test="`ack-${w.code}`"
107	          >
108	          {{ text(w) }}
109	        </label>
110	        <label class="note">
111	          Gerekçe
112	          <textarea
113	            v-model="note"
114	            rows="2"
115	            data-test="approval-note"
116	          />
117	          <span
118	            class="count"
119	            :class="{ over: noteLength > noteMax }"
120	            data-test="note-count"
121	          >{{ noteLength }} / {{ noteMax }}</span>
122	        </label>
123	      </div>
124	      <ErrorBanner :error="error" />
125	      <div>
126	        <button
127	          type="button"
128	          :disabled="!canApprove"
129	          data-test="approve"
130	          @click="approve"
131	        >
132	          Onayla
133	        </button>
134	      </div>
135	      <p
136	        v-if="store.contentDirty"
137	        class="muted"
138	        data-test="unsaved-content"
139	      >
140	        İçerikte kaydedilmemiş değişiklik var. Onaylamadan önce kaydedin; onay kaydedilmiş içeriği kilitler.
141	      </p>
142	    </template>
143	    <div
144	      v-else-if="d.status === 'approved' && d.approval"
145	      data-test="approved"
146	    >
147	      <p>
148	        Onaylandı: {{ new Date(d.approval.approved_at).toLocaleString('tr-TR') }} · {{ d.approval.approved_by }}
149	      </p>
150	      <ul v-if="d.approval.accepted_warnings.length">
151	        <li
152	          v-for="w in d.approval.accepted_warnings"
153	          :key="w.id"
154	        >
155	          Kabul edildi: {{ text(w) }}
156	        </li>
157	      </ul>
158	      <p v-if="d.approval.note">
159	        Gerekçe: {{ d.approval.note }}
160	      </p>
161	      <p class="muted">
162	        Bir düzenleme onayı kaldırır; gönderim için yeniden onay gerekir.
163	      </p>
164	      <SendDialog :busy="props.busy" />
165	    </div>
166	  </section>
167	</template>
168	
169	<style scoped>
170	.card {
171	  background: #fff;
172	  border: 1px solid #e4e7eb;
173	  border-radius: 8px;
174	  padding: 1rem 1.2rem;
175	  margin: 1rem 0;
176	  display: grid;
177	  gap: 0.7rem;
178	}
179	.card h2 {
180	  margin: 0;
181	  font-size: 1.1rem;
182	}
183	.blockers {
184	  margin: 0;
185	  color: #ab091e;
186	}
187	.acks {
188	  display: grid;
189	  gap: 0.4rem;
190	  padding: 0.6rem 0.8rem;
191	  background: #fffbea;
192	  border: 1px solid #f0d27a;
193	  border-radius: 6px;
194	}
195	.acks p {
196	  margin: 0;
197	  font-weight: 600;
198	}
199	.note {
200	  display: grid;
201	  gap: 0.25rem;
202	}
203	.count {
204	  justify-self: end;
205	  color: #616e7c;
206	  font-size: 0.8rem;
207	  font-variant-numeric: tabular-nums;
208	}
209	.count.over {
210	  color: #ab091e;
211	  font-weight: 600;
212	}
213	textarea {
214	  font: inherit;
215	  padding: 0.4rem;
216	}
217	p {
218	  margin: 0;
219	}
220	.muted {
221	  color: #616e7c;
222	  font-size: 0.85rem;
223	}
224	</style>
225	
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
43	      :disabled="props.busy || sending || open"
44	      data-test="open-send"
45	      @click="open = true"
46	    >
47	      Gönder
48	    </button>
49	    <div
50	      v-if="open"
51	      class="dialog"
52	      data-test="send-dialog"
53	    >
54	      <p>Gönderilecek mesajlar (kitle sayımına göre):</p>
55	      <ul>
56	        <li
57	          v-for="r in rows"
58	          :key="r.ch"
59	        >
60	          {{ channelLabels[r.ch] }}: {{ r.n }} kişi
61	        </li>
62	      </ul>
63	      <p class="muted">
64	        Gönderim başlayınca kampanya düzenlenemez. İzni o ana kadar kalkan kişiler atlanır.
65	      </p>
66	      <ErrorBanner
67	        :error="error"
68	        retry
69	        @retry="send"
70	      />
71	      <div class="actions">
72	        <button
73	          type="button"
74	          :disabled="sending"
75	          data-test="confirm-send"
76	          @click="send"
77	        >
78	          Gönderimi başlat
79	        </button>
80	        <button
81	          type="button"
82	          :disabled="sending"
83	          @click="open = false"
84	        >
85	          Vazgeç
86	        </button>
87	      </div>
88	    </div>
89	  </div>
90	</template>
91	
92	<style scoped>
93	.send {
94	  display: grid;
95	  gap: 0.6rem;
96	}
97	.dialog {
98	  border: 1px solid #c3dafe;
99	  background: #f0f4ff;
100	  border-radius: 6px;
101	  padding: 0.7rem 0.9rem;
102	  display: grid;
103	  gap: 0.4rem;
104	}
105	.dialog p,
106	.dialog ul {
107	  margin: 0;
108	}
109	.actions {
110	  display: flex;
111	  flex-wrap: wrap;
112	  gap: 0.6rem;
113	}
114	.muted {
115	  color: #616e7c;
116	  font-size: 0.85rem;
117	}
118	</style>
119	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/ratelimit.go",
 "limit": 100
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
```

### Araç çağrısı: Grep

```
{
 "pattern": "discardText|retryable_error|timeout",
 "path": "~/Desktop/case_study_claude/web/src/i18n/tr.ts",
 "output_mode": "content",
 "-n": true,
 "-C": 6
}
```

#### Araç sonucu

```
105-  return w.code
106-}
107-
108-/** Why a streamed draft the person saw was thrown away (R7c), by the
109- * attempt's outcome: a stream that broke off or ran out of time was cut,
110- * not invalid. */
111:export function discardText(n: number, reason: string): string {
112:  if (reason === 'retryable_error' || reason === 'timeout') return `${n}. taslak yarıda kesildi ve atıldı; model yeniden yazıyor.`
113-  return `${n}. taslak geçersizdi ve atıldı; model yeniden yazıyor.`
114-}
115-
116-// The AI log of a campaign (R32d).
117-export const llmStepLabels: Record<string, string> = { segment: 'Kitle', content: 'İçerik' }
118-export const llmKindLabels: Record<string, string> = { initial: 'ilk deneme', retry: 'tekrar', repair: 'onarım' }
119-export const llmOutcomeLabels: Record<string, string> = {
120-  valid: 'Geçerli',
121-  invalid: 'Geçersiz: doğrulamadan geçmedi',
122-  uninterpretable: 'Yorumlanamadı',
123-  refusal: 'Model reddetti',
124-  max_tokens: 'Yarım kaldı (uzunluk sınırı)',
125:  retryable_error: 'Geçici hata',
126:  timeout: 'Zaman aşımı',
127-  rejected: 'İstek reddedildi',
128-  canceled: 'İptal edildi',
129-}
```

### Araç çağrısı: Grep

```
{
 "pattern": "draft_discarded",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content",
 "-n": true,
 "-C": 8,
 "glob": "!*_test.go"
}
```

#### Araç sonucu

```
backend/internal/api/content.go-73-	if a.Outcome == llm.OutcomeValid {
backend/internal/api/content.go-74-		return
backend/internal/api/content.go-75-	}
backend/internal/api/content.go-76-	fields := campaign.Fields(a.Issues)
backend/internal/api/content.go-77-	errs := make([]httpx.FieldError, len(fields))
backend/internal/api/content.go-78-	for i, f := range fields {
backend/internal/api/content.go-79-		errs[i] = httpx.FieldError{Path: f.Path, Code: f.Code, Params: f.Params}
backend/internal/api/content.go-80-	}
backend/internal/api/content.go:81:	o.events <- sseEvent{"draft_discarded", map[string]any{"n": n, "reason": a.Outcome, "errors": errs}}
backend/internal/api/content.go-82-}
backend/internal/api/content.go-83-
backend/internal/api/content.go-84-func writeNamed(w io.Writer, event string, data any) error {
backend/internal/api/content.go-85-	b, err := json.Marshal(data)
backend/internal/api/content.go-86-	if err != nil {
backend/internal/api/content.go-87-		return err
backend/internal/api/content.go-88-	}
backend/internal/api/content.go-89-	_, err = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b)
backend/internal/api/content.go-90-	return err
backend/internal/api/content.go-91-}
backend/internal/api/content.go-92-
backend/internal/api/content.go-93-// generateContent streams the content generation as server-sent events (R7,
backend/internal/api/content.go-94-// D23): started, then per call attempt, field_delta, fallback and
backend/internal/api/content.go:95:// draft_discarded, and last result or error. Errors found before the stream
backend/internal/api/content.go-96-// starts are plain JSON errors with their status. There is no retry line: a
backend/internal/api/content.go-97-// reconnect would start a new, paid call (D7).
backend/internal/api/content.go-98-func (a *API) generateContent(w http.ResponseWriter, r *http.Request) {
backend/internal/api/content.go-99-	version, err := ifMatch(r)
backend/internal/api/content.go-100-	if err != nil {
backend/internal/api/content.go-101-		a.fail(w, r, err)
backend/internal/api/content.go-102-		return
backend/internal/api/content.go-103-	}
```

### Araç çağrısı: Grep

```
{
 "pattern": "Outcome[A-Z][A-Za-z]*\\s*(Outcome)?\\s*=",
 "path": "~/Desktop/case_study_claude/backend/internal/llm",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/llm/runner.go:22:	OutcomeValid           = "valid"
backend/internal/llm/runner.go:23:	OutcomeInvalid         = "invalid"
backend/internal/llm/runner.go:24:	OutcomeUninterpretable = "uninterpretable"
backend/internal/llm/runner.go:25:	OutcomeRefusal         = "refusal"
backend/internal/llm/runner.go:26:	OutcomeMaxTokens       = "max_tokens"
backend/internal/llm/runner.go:27:	OutcomeRetryable       = "retryable_error"
backend/internal/llm/runner.go:28:	OutcomeTimeout         = "timeout"
backend/internal/llm/runner.go:29:	OutcomeRejected        = "rejected"
backend/internal/llm/runner.go:30:	OutcomeCanceled        = "canceled"
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/__tests__/ui-gaps.spec.ts"
}
```

#### Araç sonucu

```
1	import { flushPromises, mount } from '@vue/test-utils'
2	import { createPinia } from 'pinia'
3	import { afterEach, describe, expect, it, vi } from 'vitest'
4	import { createMemoryHistory } from 'vue-router'
5	
6	import { ApiError } from '../api/client'
7	import App from '../App.vue'
8	import ErrorBanner from '../components/ErrorBanner.vue'
9	import { createAppRouter } from '../router'
10	import CampaignView from '../views/CampaignView.vue'
11	import NewCampaignView from '../views/NewCampaignView.vue'
12	import { meta } from './helpers'
13	
14	afterEach(() => vi.unstubAllGlobals())
15	
16	interface Sent {
17	  method: string
18	  url: string
19	  headers: Record<string, string>
20	  body: unknown
21	}
22	type Answer = { status: number; body: unknown } | 'network' | 'pending'
23	
24	/** A fetch stub answering by "METHOD path" from queues; the last answer of a
25	 * queue repeats. */
26	function stub(routes: Record<string, Answer[]>): Sent[] {
27	  const sent: Sent[] = []
28	  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
29	    const method = init.method ?? 'GET'
30	    sent.push({ method, url, headers: (init.headers ?? {}) as Record<string, string>, body: init.body ? JSON.parse(String(init.body)) : null })
31	    const q = routes[`${method} ${url.split('?')[0]}`]
32	    const answer: Answer = (q && (q.length > 1 ? q.shift() : q[0])) ?? { status: 404, body: { error: { code: 'NOT_FOUND', message: 'x' } } }
33	    if (answer === 'network') throw new TypeError('Failed to fetch')
34	    if (answer === 'pending') return new Promise<Response>(() => {})
35	    return new Response(JSON.stringify(answer.body), { status: answer.status, headers: { ETag: '"1"' } })
36	  })
37	  return sent
38	}
39	const ok = (body: unknown) => ({ status: 200, body })
40	const failure = (status: number, code: string, params: Record<string, unknown> = {}) => ({ status, body: { error: { code, message: 'x', params } } })
41	
42	async function newCampaign() {
43	  const router = createAppRouter(createMemoryHistory())
44	  await router.push('/kampanyalar/yeni')
45	  const w = mount(NewCampaignView, { global: { plugins: [router, createPinia()] } })
46	  await flushPromises()
47	  return w
48	}
49	
50	describe('new campaign (R1b, R39b, R39c)', () => {
51	  it('counts the brief as the server does (trimmed) and says under the field what is wrong', async () => {
52	    stub({ 'GET /api/meta': [ok(meta)] })
53	    const w = await newCampaign()
54	    await w.find('textarea').setValue('   kısa   ')
55	    expect(w.find('[data-test="counter"]').text()).toBe('4 / 2000')
56	    expect(w.find('[data-test="brief-error"]').text()).toContain('en az 10')
57	    expect(w.find('[data-test="create"]').attributes('disabled')).toBeDefined()
58	  })
59	
60	  it('shows the server refusal of the brief under the field, not as a general error', async () => {
61	    stub({ 'GET /api/meta': [ok(meta)], 'POST /api/campaigns': [failure(422, 'BRIEF_TOO_LONG', { max: 2000, length: 2001 })] })
62	    const w = await newCampaign()
63	    await w.find('textarea').setValue('Bu brief sunucuda uzun sayılacak bir metin.')
64	    await w.find('form').trigger('submit')
65	    await flushPromises()
66	    expect(w.find('[data-test="brief-error"]').text()).toContain('en fazla 2000')
67	    expect(w.find('[data-test="error"]').exists()).toBe(false)
68	  })
69	
70	  it('creates once on a double click while the request is on its way', async () => {
71	    const sent = stub({ 'GET /api/meta': [ok(meta)], 'POST /api/campaigns': ['pending'] })
72	    const w = await newCampaign()
73	    await w.find('textarea').setValue('Sepette ürün bırakanlara %30 indirim hatırlatması gönder.')
74	    await w.find('form').trigger('submit')
75	    await w.find('form').trigger('submit')
76	    await flushPromises()
77	    expect(sent.filter((s) => s.method === 'POST')).toHaveLength(1)
78	    expect(w.find('[data-test="create"]').attributes('disabled')).toBeDefined()
79	  })
80	
81	  it('retries a network error with the same key', async () => {
82	    const sent = stub({ 'GET /api/meta': [ok(meta)], 'POST /api/campaigns': ['network', 'pending'] })
83	    const w = await newCampaign()
84	    await w.find('textarea').setValue('Sepette ürün bırakanlara %30 indirim hatırlatması gönder.')
85	    await w.find('form').trigger('submit')
86	    await flushPromises()
87	    expect(w.find('[data-test="error"]').text()).toContain('Sunucuya ulaşılamadı')
88	    await w.find('[data-test="retry"]').trigger('click')
89	    await flushPromises()
90	    const posts = sent.filter((s) => s.method === 'POST')
91	    expect(posts).toHaveLength(2)
92	    expect(posts[1]!.headers['Idempotency-Key']).toBe(posts[0]!.headers['Idempotency-Key'])
93	  })
94	})
95	
96	describe('server facts (R39a)', () => {
97	  it('says when the server facts could not be loaded and loads them again', async () => {
98	    stub({ 'GET /api/meta': [failure(503, 'UNAVAILABLE'), ok(meta)], 'GET /api/campaigns': [ok({ items: [], next_cursor: '' })] })
99	    const router = createAppRouter(createMemoryHistory())
100	    await router.push('/')
101	    const w = mount(App, { global: { plugins: [router, createPinia()] } })
102	    await flushPromises()
103	    expect(w.find('[data-test="meta-error"]').text()).toContain('Sunucu şu an yanıt veremiyor')
104	    await w.find('[data-test="meta-error"] [data-test="retry"]').trigger('click')
105	    await flushPromises()
106	    expect(w.find('[data-test="meta-error"]').exists()).toBe(false)
107	  })
108	})
109	
110	const id = '11111111-2222-4333-8444-555555555555'
111	const segment = {
112	  id: 's1', seq: 1, source: 'llm', llm: { attempts: 1 },
113	  rule: {
114	    status: 'ok', reason: '', unmapped: [], channel_hint: 'none',
115	    conditions: [{ field: 'city', op: 'in', values: ['istanbul'] }],
116	  },
117	  counts: {
118	    matched: 300, total: 5000,
119	    sms: { reachable: 192, excluded: { no_consent: 70, invalid_contact: 30, shared_address: 8 } },
120	    email: { reachable: 215, excluded: { no_consent: 60, invalid_contact: 20, shared_address: 5 } },
121	  },
122	  warnings: [],
123	  created_at: '2026-11-30T09:00:00Z',
124	}
125	const env = {
126	  sms_footer: '',
127	  variables: ['first_name', 'last_name', 'city'],
128	  bounds: { sms: { first_name: 10, last_name: 9, city: 10 }, email: { first_name: 10, last_name: 9, city: 10 } },
129	}
130	const content = {
131	  id: 'c1', seq: 1, source: 'llm', llm: { attempts: 1 },
132	  content: { sms_text: 'Merhaba {{first_name}}', email_subject: 'Konu', email_body: 'Gövde' },
133	  warnings: [], lengths: { sms: 0, subject: 0, body: 0 }, digest: 'x'.repeat(64), created_at: '2026-11-30T09:00:00Z',
134	}
135	const detail = {
136	  id, brief: 'Sepette ürün bırakanlara %30 indirim hatırlatması gönder.', channels: ['sms', 'email'], cta_url: null,
137	  status: 'draft', version: 3, created_at: '2026-11-30T09:00:00Z', updated_at: '2026-11-30T09:00:00Z',
138	  send_started_at: null, completed_at: null, generation: { in_progress: false }, segment, content, content_env: env,
139	  readiness: { ready: true, blockers: [], warnings: [] }, approval: null,
140	}
141	
142	async function campaign(routes: Record<string, Answer[]>) {
143	  const sent = stub({ 'GET /api/meta': [ok(meta)], [`GET /api/campaigns/${id}`]: [ok(detail)], ...routes })
144	  const router = createAppRouter(createMemoryHistory())
145	  await router.push(`/kampanyalar/${id}`)
146	  const w = mount(CampaignView, { props: { id }, global: { plugins: [router, createPinia()] } })
147	  await flushPromises()
148	  return { w, sent }
149	}
150	
151	describe('audience and channels (R4a, R4f)', () => {
152	  it('shows each channel reach and why the others are excluded', async () => {
153	    const { w } = await campaign({})
154	    const sms = w.find('[data-test="reach-sms"]').text()
155	    expect(sms).toContain('192 kişiye gidecek')
156	    expect(sms).toMatch(/70/)
157	    expect(sms).toMatch(/30/)
158	    expect(w.find('[data-test="reach-email"]').text()).toContain('215 kişiye gidecek')
159	  })
160	
161	  it('turns a channel off with the version seen, and back on when the server refuses', async () => {
162	    const smsOnly = { ...detail, version: 4, channels: ['sms'] }
163	    const { w, sent } = await campaign({ [`PATCH /api/campaigns/${id}`]: [ok(smsOnly), failure(409, 'VERSION_CONFLICT')] })
164	    await w.find('[data-test="channel-email"]').setValue(false)
165	    await flushPromises()
166	    const patch = sent.find((s) => s.method === 'PATCH')
167	    expect(patch?.body).toEqual({ channels: ['sms'] })
168	    expect(patch?.headers['If-Match']).toBe('"3"')
169	    expect(w.find('[data-test="reach-email"]').exists()).toBe(false)
170	
171	    await w.find('[data-test="channel-email"]').setValue(true)
172	    await flushPromises()
173	    expect((w.find('[data-test="channel-email"]').element as HTMLInputElement).checked).toBe(false)
174	  })
175	})
176	
177	describe('rate limit wait (R36g)', () => {
178	  // The wait the API sends is counted down, and the message goes away when
179	  // it is over: "4 sn sonra" left on the screen would soon be untrue.
180	  it('counts the wait down and takes the message away when it is over', async () => {
181	    vi.useFakeTimers()
182	    try {
183	      const w = mount(ErrorBanner, { props: { error: new ApiError(429, 'RATE_LIMITED', 'x', { retry_after: 3 }) } })
184	      expect(w.text()).toContain('3 sn sonra')
185	      await vi.advanceTimersByTimeAsync(1000)
186	      expect(w.text()).toContain('2 sn sonra')
187	      await vi.advanceTimersByTimeAsync(2000)
188	      expect(w.find('[data-test="error"]').exists()).toBe(false)
189	
190	      // A new refusal shows again with its own wait.
191	      await w.setProps({ error: new ApiError(429, 'RATE_LIMITED', 'x', { retry_after: 5 }) })
192	      expect(w.text()).toContain('5 sn sonra')
193	    } finally {
194	      vi.useRealTimers()
195	    }
196	  })
197	
198	  it('leaves the other errors as they are', async () => {
199	    vi.useFakeTimers()
200	    try {
201	      const w = mount(ErrorBanner, { props: { error: new ApiError(503, 'UNAVAILABLE', 'x') } })
202	      await vi.advanceTimersByTimeAsync(60_000)
203	      expect(w.find('[data-test="error"]').text()).toContain('Sunucu şu an yanıt veremiyor')
204	    } finally {
205	      vi.useRealTimers()
206	    }
207	  })
208	})
209	
210	describe('content editor (R8d)', () => {
211	  it('shows the characters left, and refuses to save or approve past the limit', async () => {
212	    const { w } = await campaign({})
213	    expect(w.find('[data-test="remaining-sms_text"]').text()).toContain('kalan')
214	    await w.find('[data-test="edit-sms_text"]').setValue('{{first_name}} ' + 'a'.repeat(150))
215	    expect(w.find('[data-test="remaining-sms_text"]').text()).toContain('aşıyor')
216	    expect(w.find('[data-test="save-content"]').attributes('disabled')).toBeDefined()
217	    expect(w.find('[data-test="approve"]').attributes('disabled')).toBeDefined()
218	    expect(w.find('[data-test="unsaved-content"]').exists()).toBe(true)
219	  })
220	})
221	
```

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
22	      Smart Campaign Composer
23	    </RouterLink>
24	    <ProviderBadge />
25	  </header>
26	  <div
27	    v-if="metaStore.error"
28	    class="meta-error"
29	    data-test="meta-error"
30	  >
31	    <ErrorBanner
32	      :error="metaStore.error"
33	      retry
34	      @retry="metaStore.load()"
35	    />
36	  </div>
37	  <RouterView />
38	</template>
39	
40	<style>
41	body {
42	  margin: 0;
43	  font-family: system-ui, -apple-system, 'Segoe UI', sans-serif;
44	  color: #1f2933;
45	  background: #f7f8fa;
46	}
47	
48	.top {
49	  display: flex;
50	  justify-content: space-between;
51	  align-items: center;
52	  gap: 0.6rem;
53	  padding: 0.8rem 1.2rem;
54	  background: #fff;
55	  border-bottom: 1px solid #e4e7eb;
56	}
57	
58	.meta-error {
59	  max-width: 60rem;
60	  margin: 1rem auto 0;
61	  padding: 0 1rem;
62	}
63	
64	.brand {
65	  font-weight: 700;
66	  color: #1f2933;
67	  text-decoration: none;
68	}
69	
70	.page {
71	  max-width: 48rem;
72	  margin: 2rem auto 4rem;
73	  padding: 0 1rem;
74	}
75	
76	button,
77	.button {
78	  font: inherit;
79	  white-space: nowrap;
80	  padding: 0.45rem 0.9rem;
81	  border-radius: 6px;
82	  border: 1px solid #3e4c59;
83	  background: #3e4c59;
84	  color: #fff;
85	  cursor: pointer;
86	  text-decoration: none;
87	}
88	
89	button:disabled {
90	  opacity: 0.5;
91	  cursor: not-allowed;
92	}
93	</style>
94	
```

### Araç çağrısı: Grep

```
{
 "pattern": "Idempotency-Key",
 "path": "~/Desktop/case_study_claude/web/src/__tests__",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
web/src/__tests__/client.spec.ts:9:  it('sends JSON, an Idempotency-Key and If-Match on edits', async () => {
web/src/__tests__/client.spec.ts:18:    expect(h['Idempotency-Key']).toBe('key-0000001')
web/src/__tests__/client.spec.ts:27:      keys.push((init.headers as Record<string, string>)['Idempotency-Key'] ?? '')
web/src/__tests__/send-flow.spec.ts:81:    sent.push({ method, url, key: h.get('Idempotency-Key'), ifMatch: h.get('If-Match'), body: init.body ? JSON.parse(String(init.body)) : null })
web/src/__tests__/send-flow.spec.ts:183:  it('retries with the same Idempotency-Key', async () => {
web/src/__tests__/send-flow.spec.ts:247:  it('retries the send with the same Idempotency-Key', async () => {
web/src/__tests__/ui-gaps.spec.ts:92:    expect(posts[1]!.headers['Idempotency-Key']).toBe(posts[0]!.headers['Idempotency-Key'])
```

### Araç çağrısı: Glob

```
{
 "pattern": "web/src/stores/*.ts",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
web/src/stores/meta.ts
web/src/stores/dashboard.ts
web/src/stores/campaign.ts
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/stores/meta.ts"
}
```

#### Araç sonucu

```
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
32	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/SegmentValueForm.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import { ref } from 'vue'
3	
4	import type { City, Condition, Rule } from '../api/types'
5	import { languageLabels } from '../i18n/tr'
6	
7	// Corrects the values of the existing conditions (Y7): cities, languages,
8	// counts and windows. Fields and operators stay; the backend validates the
9	// result with the same validator as LLM output (R5c).
10	const props = withDefaults(defineProps<{ rule: Rule; cities: City[]; disabled?: boolean }>(), { disabled: false })
11	const emit = defineEmits<{ submit: [conditions: Condition[]]; cancel: [] }>()
12	
13	const draft = ref<Condition[]>(props.rule.conditions.map((c) => ({ ...c, values: c.values ? [...c.values] : undefined })))
14	const countLabels: Record<string, string> = { cart_add_count: 'Sepete ekleme', purchase_count: 'Satın alma' }
15	const opLabels: Record<string, string> = { gte: 'en az', lte: 'en fazla', eq: 'tam' }
16	const languages = Object.keys(languageLabels)
17	
18	function toggle(c: Condition, value: string, on: boolean) {
19	  const current = c.values ?? []
20	  c.values = on ? [...current, value] : current.filter((v) => v !== value)
21	}
22	
23	function submit() {
24	  emit('submit', draft.value.map((c) => ({ ...c })))
25	}
26	</script>
27	
28	<template>
29	  <form
30	    class="form"
31	    data-test="value-form"
32	    @submit.prevent="submit"
33	  >
34	    <fieldset
35	      v-for="(c, i) in draft"
36	      :key="i"
37	    >
38	      <template v-if="c.field === 'city'">
39	        <legend>Şehir {{ c.op === 'not_in' ? '(bu şehirler dışında)' : '' }}</legend>
40	        <label
41	          v-for="city in cities"
42	          :key="city.code"
43	          class="option"
44	        >
45	          <input
46	            type="checkbox"
47	            :checked="c.values?.includes(city.code)"
48	            :disabled="disabled"
49	            :data-test="`city-${i}-${city.code}`"
50	            @change="toggle(c, city.code, ($event.target as HTMLInputElement).checked)"
51	          >
52	          {{ city.display }}
53	        </label>
54	      </template>
55	      <template v-else-if="c.field === 'language'">
56	        <legend>Dil</legend>
57	        <label
58	          v-for="lang in languages"
59	          :key="lang"
60	          class="option"
61	        >
62	          <input
63	            type="checkbox"
64	            :checked="c.values?.includes(lang)"
65	            :disabled="disabled"
66	            @change="toggle(c, lang, ($event.target as HTMLInputElement).checked)"
67	          >
68	          {{ languageLabels[lang] }}
69	        </label>
70	      </template>
71	      <template v-else>
72	        <legend>{{ countLabels[c.field] ?? c.field }}</legend>
73	        <label>
74	          Son
75	          <input
76	            v-model.number="c.window_days"
77	            type="number"
78	            min="1"
79	            max="365"
80	            :disabled="disabled"
81	            :data-test="`window-${i}`"
82	          >
83	          gün
84	        </label>
85	        <label>
86	          {{ opLabels[c.op] ?? c.op }}
87	          <input
88	            v-model.number="c.value"
89	            type="number"
90	            min="0"
91	            max="1000"
92	            :disabled="disabled"
93	            :data-test="`value-${i}`"
94	          >
95	          kez
96	        </label>
97	      </template>
98	    </fieldset>
99	    <div class="actions">
100	      <button
101	        type="submit"
102	        :disabled="disabled"
103	        data-test="save-values"
104	      >
105	        Değerleri kaydet
106	      </button>
107	      <button
108	        type="button"
109	        :disabled="disabled"
110	        @click="emit('cancel')"
111	      >
112	        Vazgeç
113	      </button>
114	    </div>
115	  </form>
116	</template>
117	
118	<style scoped>
119	.form {
120	  display: grid;
121	  gap: 0.6rem;
122	}
123	fieldset {
124	  border: 1px solid #e4e7eb;
125	  border-radius: 6px;
126	  display: flex;
127	  flex-wrap: wrap;
128	  gap: 0.4rem 1rem;
129	  align-items: center;
130	}
131	legend {
132	  font-weight: 600;
133	}
134	input[type='number'] {
135	  width: 5rem;
136	}
137	.actions {
138	  display: flex;
139	  flex-wrap: wrap;
140	  gap: 0.6rem;
141	}
142	</style>
143	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/__tests__/segment-generate.spec.ts"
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
7	import CampaignView from '../views/CampaignView.vue'
8	import { meta } from './helpers'
9	
10	afterEach(() => vi.unstubAllGlobals())
11	
12	const id = '11111111-2222-4333-8444-555555555555'
13	const injected = "İstanbul'; DROP TABLE users;--"
14	
15	const detail = {
16	  id,
17	  brief: "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder.",
18	  channels: ['sms', 'email'],
19	  cta_url: null,
20	  status: 'draft',
21	  version: 1,
22	  created_at: '2026-11-30T09:00:00Z',
23	  updated_at: '2026-11-30T09:00:00Z',
24	  send_started_at: null,
25	  completed_at: null,
26	  generation: { in_progress: false },
27	  segment: null,
28	}
29	
30	interface Sent {
31	  method: string
32	  url: string
33	  headers: Record<string, string>
34	  body: unknown
35	}
36	
37	type Answer = { status: number; body: unknown } | 'pending'
38	
39	/** A fetch stub: GET meta answers at once; GET detail walks through
40	 * `details` (the last one repeats); each POST or PUT /segment takes the next
41	 * answer. */
42	function stub(answers: Answer[], details: unknown[] = [detail]): Sent[] {
43	  const sent: Sent[] = []
44	  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
45	    const method = init.method ?? 'GET'
46	    sent.push({ method, url, headers: (init.headers ?? {}) as Record<string, string>, body: init.body ? JSON.parse(String(init.body)) : null })
47	    let answer: Answer = { status: 404, body: { error: { code: 'NOT_FOUND', message: 'route not found' } } }
48	    if (url === '/api/meta') answer = { status: 200, body: meta }
49	    else if (method === 'GET' && url === `/api/campaigns/${id}`)
50	      answer = { status: 200, body: details.length > 1 ? details.shift() : details[0] }
51	    else if (method !== 'GET' && url === `/api/campaigns/${id}/segment`) answer = answers.shift() ?? answer
52	    if (answer === 'pending') return new Promise<Response>(() => {})
53	    return new Response(JSON.stringify(answer.body), { status: answer.status, headers: { ETag: '"1"' } })
54	  })
55	  return sent
56	}
57	
58	const failure = (status: number, code: string, params: Record<string, unknown> = {}, errors: unknown[] = []) => ({
59	  status,
60	  body: { error: { code, message: 'x', params, errors } },
61	})
62	
63	async function render() {
64	  const router = createAppRouter(createMemoryHistory())
65	  await router.push(`/kampanyalar/${id}`)
66	  const w = mount(CampaignView, { props: { id }, global: { plugins: [router, createPinia()] } })
67	  await flushPromises()
68	  return w
69	}
70	
71	describe('segment generation', () => {
72	  // R39b: a side-effecting button is disabled while its request runs.
73	  it('disables the button while the LLM works and sends the version seen', async () => {
74	    const sent = stub(['pending'])
75	    const w = await render()
76	    const button = w.find('[data-test="generate-segment"]')
77	    expect(button.text()).toBe('Kitleyi çıkar')
78	    await button.trigger('click')
79	    await flushPromises()
80	    expect(w.find('[data-test="generate-segment"]').attributes('disabled')).toBeDefined()
81	    expect(w.find('[data-test="generating"]').exists()).toBe(true)
82	    const post = sent.find((s) => s.method === 'POST')
83	    expect(post?.headers['If-Match']).toBe('"1"')
84	  })
85	
86	  // R25c, user request: the injection value is shown as data, in Turkish,
87	  // with a retry; the retry sends the request again.
88	  it('shows an invalid LLM output in Turkish with the rejected value and a retry', async () => {
89	    const answer = failure(422, 'LLM_OUTPUT_INVALID', { attempts: 3 }, [
90	      { path: '/conditions/0/values/0', code: 'UNKNOWN_CITY', params: { value: injected } },
91	    ])
92	    const sent = stub([answer, answer])
93	    const w = await render()
94	    await w.find('[data-test="generate-segment"]').trigger('click')
95	    await flushPromises()
96	    const banner = w.find('[data-test="segment-error"]')
97	    expect(banner.text()).toContain('Model geçerli bir sonuç üretemedi (3 deneme).')
98	    expect(banner.text()).toContain(`"${injected}" listede bir şehir değil.`)
99	    await banner.find('button').trigger('click')
100	    await flushPromises()
101	    expect(sent.filter((s) => s.method === 'POST')).toHaveLength(2)
102	  })
103	
104	  // R30b: a value or reason carrying markup stays text.
105	  it('renders markup in a rejected value and in a reason as text', async () => {
106	    const evil = '<img src=x onerror="alert(1)">'
107	    stub([
108	      failure(422, 'LLM_OUTPUT_INVALID', { attempts: 3 }, [{ path: '/conditions/0/values/0', code: 'UNKNOWN_CITY', params: { value: evil } }]),
109	      failure(422, 'SEGMENT_UNINTERPRETABLE', { reason: `<b>${evil}</b>` }),
110	    ])
111	    const w = await render()
112	    await w.find('[data-test="generate-segment"]').trigger('click')
113	    await flushPromises()
114	    expect(w.find('img').exists()).toBe(false)
115	    expect(w.find('[data-test="segment-error"]').text()).toContain(evil)
116	
117	    await w.find('[data-test="generate-segment"]').trigger('click')
118	    await flushPromises()
119	    expect(w.find('b').exists()).toBe(false)
120	    expect(w.find('[data-test="uninterpretable-reason"]').text()).toBe(`<b>${evil}</b>`)
121	  })
122	
123	  // R26f: every LLM failure class has its own Turkish text.
124	  it('shows each LLM failure in Turkish', async () => {
125	    stub([failure(503, 'LLM_UNAVAILABLE'), failure(409, 'GENERATION_IN_PROGRESS'), failure(422, 'LLM_REFUSED', { category: 'general_harms' })])
126	    const w = await render()
127	    for (const text of ['Dil modeli şu an yanıt vermiyor', 'bir üretim zaten sürüyor', 'Model bu isteği yanıtlamadı']) {
128	      await w.find('[data-test="generate-segment"]').trigger('click')
129	      await flushPromises()
130	      expect(w.find('[data-test="segment-error"]').text()).toContain(text)
131	    }
132	  })
133	})
134	
135	const segment = {
136	  id: '22222222-3333-4444-8555-666666666666',
137	  seq: 1,
138	  source: 'llm',
139	  rule: {
140	    schema_version: 'segment.v1',
141	    status: 'ok',
142	    reason: '',
143	    conditions: [
144	      { field: 'city', op: 'in', values: ['istanbul'] },
145	      { field: 'cart_add_count', op: 'gte', value: 1, window_days: 30 },
146	      { field: 'purchase_count', op: 'eq', value: 0, window_days: 30 },
147	    ],
148	    unmapped: ['25-34 yaş arası'],
149	    channel_hint: 'sms',
150	  },
151	  counts: {
152	    as_of: '2026-11-30T09:00:00Z',
153	    total_users: 5000,
154	    matched: 291,
155	    sms: { reachable: 192, excluded: { no_consent: 90, invalid_contact: 8, duplicate_address: 1 } },
156	    email: { reachable: 215, excluded: { no_consent: 68, invalid_contact: 7, duplicate_address: 1 } },
157	  },
158	  warnings: [{ id: 'UNMAPPED_CRITERIA', code: 'UNMAPPED_CRITERIA', params: { items: ['25-34 yaş arası'] } }],
159	  llm: { attempts: 2, provider: 'mock', model: 'claude-opus-5-5', served_model: 'claude-opus-5-5', fallback_used: false },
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
200	    await w.find('[data-test="value-form"]').trigger('submit')
201	    await flushPromises()
202	    const puts = sent.filter((x) => x.method === 'PUT')
203	    expect(puts).toHaveLength(2)
204	    expect(puts[1]?.headers['If-Match']).toBe('"2"')
205	    expect(puts[1]?.body).toEqual({
206	      conditions: [
207	        { field: 'city', op: 'in', values: ['istanbul', 'ankara'] },
208	        { field: 'cart_add_count', op: 'gte', value: 1, window_days: 7 },
209	        { field: 'purchase_count', op: 'eq', value: 0, window_days: 30 },
210	      ],
211	      unmapped: ['25-34 yaş arası'],
212	      channel_hint: 'sms',
213	    })
214	    expect(w.find('[data-test="provenance"]').text()).toBe('Değerler elle düzeltildi.')
215	    expect(w.find('[data-test="value-form"]').exists()).toBe(false)
216	  })
217	})
218	
219	describe('value correction retry (R39f)', () => {
220	  // R39f, R39c: after a failed save of corrected values, "Tekrar dene" saves
221	  // the same values again; it never asks the LLM for a new rule (which would
222	  // throw the person's edits away).
223	  it('retries the save, not the generation', async () => {
224	    const corrected = { ...segment, source: 'human', llm: undefined }
225	    const sent = stub([
226	      { status: 200, body: { ...detail, version: 2, segment } },
227	      failure(503, 'UNAVAILABLE'),
228	      { status: 200, body: { ...detail, version: 3, segment: corrected } },
229	    ])
230	    const w = await render()
231	    await w.find('[data-test="generate-segment"]').trigger('click')
232	    await flushPromises()
233	    await w.find('[data-test="edit-values"]').trigger('click')
234	    await w.find('[data-test="window-1"]').setValue('7')
235	    await w.find('[data-test="value-form"]').trigger('submit')
236	    await flushPromises()
237	    expect(w.find('[data-test="segment-error"]').text()).toContain('Sunucu şu an yanıt veremiyor')
238	    await w.find('[data-test="segment-error"] [data-test="retry"]').trigger('click')
239	    await flushPromises()
240	    expect(sent.filter((x) => x.method === 'POST')).toHaveLength(1) // the first generation only
241	    const puts = sent.filter((x) => x.method === 'PUT')
242	    expect(puts).toHaveLength(2)
243	    expect(puts[1]?.body).toEqual(puts[0]?.body)
244	    expect(w.find('[data-test="provenance"]').text()).toBe('Değerler elle düzeltildi.')
245	  })
246	})
247	
248	describe('generation in another tab', () => {
249	  // R33d: the lease of another tab disables the button; the page follows it
250	  // and enables the button when that generation ends, without a reload.
251	  it('follows the other generation and enables the button when it ends', async () => {
252	    vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] })
253	    try {
254	      const busy = { ...detail, generation: { in_progress: true } }
255	      const sent = stub([], [busy, busy, detail])
256	      const w = await render()
257	      expect(w.find('[data-test="generating-elsewhere"]').exists()).toBe(true)
258	      expect(w.find('[data-test="generate-segment"]').attributes('disabled')).toBeDefined()
259	
260	      await w.find('[data-test="refresh-generation"]').trigger('click')
261	      await flushPromises()
262	      expect(w.find('[data-test="generating-elsewhere"]').exists()).toBe(true)
263	
264	      vi.advanceTimersByTime(2000)
265	      await flushPromises()
266	      expect(w.find('[data-test="generating-elsewhere"]').exists()).toBe(false)
267	      expect(w.find('[data-test="generate-segment"]').attributes('disabled')).toBeUndefined()
268	      const reads = sent.filter((x) => x.method === 'GET' && x.url === `/api/campaigns/${id}`)
269	      expect(reads).toHaveLength(3)
270	
271	      vi.advanceTimersByTime(10000)
272	      await flushPromises()
273	      expect(sent.filter((x) => x.method === 'GET' && x.url === `/api/campaigns/${id}`)).toHaveLength(3)
274	    } finally {
275	      vi.useRealTimers()
276	    }
277	  })
278	})
279	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/__tests__/content-stream.spec.ts"
}
```

#### Araç sonucu

```
1	import { flushPromises, mount } from '@vue/test-utils'
2	import { createPinia } from 'pinia'
3	import { afterEach, describe, expect, it, vi } from 'vitest'
4	import { createMemoryHistory } from 'vue-router'
5	
6	import { SSEParser, type SSEEvent } from '../api/sse'
7	import { createAppRouter } from '../router'
8	import vectors from '../shared/text-vectors.json'
9	import { fieldLength, worstCaseLength } from '../text/count'
10	import CampaignView from '../views/CampaignView.vue'
11	import { meta } from './helpers'
12	
13	afterEach(() => vi.unstubAllGlobals())
14	
15	const id = '11111111-2222-4333-8444-555555555555'
16	
17	const segment = {
18	  id: '22222222-3333-4444-8555-666666666666',
19	  seq: 1,
20	  source: 'human',
21	  rule: {
22	    schema_version: 'segment.v1',
23	    status: 'ok',
24	    reason: '',
25	    conditions: [{ field: 'city', op: 'in', values: ['istanbul'] }],
26	    unmapped: [],
27	    channel_hint: 'none',
28	  },
29	  counts: {
30	    as_of: '2026-11-30T09:00:00Z',
31	    total_users: 5000,
32	    matched: 291,
33	    sms: { reachable: 192, excluded: { no_consent: 90, invalid_contact: 8, duplicate_address: 1 } },
34	    email: { reachable: 215, excluded: { no_consent: 68, invalid_contact: 7, duplicate_address: 1 } },
35	  },
36	  warnings: [],
37	  created_at: '2026-11-30T09:00:00Z',
38	}
39	
40	const env = {
41	  sms_footer: '',
42	  variables: vectors.content_variables,
43	  bounds: { sms: { first_name: 40, last_name: 9, city: 10 }, email: { first_name: 40, last_name: 9, city: 10 } },
44	}
45	
46	const detail = {
47	  id,
48	  brief: 'Sepette ürün bırakanlara %30 indirim hatırlatması gönder.',
49	  channels: ['sms', 'email'],
50	  cta_url: null,
51	  status: 'draft',
52	  version: 2,
53	  created_at: '2026-11-30T09:00:00Z',
54	  updated_at: '2026-11-30T09:00:00Z',
55	  send_started_at: null,
56	  completed_at: null,
57	  generation: { in_progress: false },
58	  segment,
59	  content: null,
60	  content_env: env,
61	}
62	
63	const savedContent = (texts: Record<string, string>, warnings: unknown[] = []) => ({
64	  id: '33333333-4444-4555-8666-777777777777',
65	  seq: 1,
66	  source: 'llm',
67	  content: texts,
68	  warnings,
69	  lengths: { sms: 0, subject: 0, body: 0 },
70	  digest: 'x'.repeat(64),
71	  created_at: '2026-11-30T09:00:00Z',
72	})
73	
74	/** A streamed answer the test feeds event by event. */
75	function eventStream() {
76	  const enc = new TextEncoder()
77	  let ctrl!: ReadableStreamDefaultController<Uint8Array>
78	  const body = new ReadableStream<Uint8Array>({
79	    start(c) {
80	      ctrl = c
81	    },
82	  })
83	  return {
84	    response: new Response(body, { status: 200, headers: { 'Content-Type': 'text/event-stream' } }),
85	    send(event: string, data: unknown) {
86	      ctrl.enqueue(enc.encode(`event: ${event}\ndata: ${JSON.stringify(data)}\n\n`))
87	    },
88	    close() {
89	      ctrl.close()
90	    },
91	  }
92	}
93	
94	function stub(details: unknown[], stream?: ReturnType<typeof eventStream>) {
95	  const sent: { method: string; url: string }[] = []
96	  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
97	    const method = init.method ?? 'GET'
98	    sent.push({ method, url })
99	    if (url === '/api/meta') return new Response(JSON.stringify(meta), { status: 200 })
100	    if (method === 'GET' && url === `/api/campaigns/${id}`) {
101	      const body = details.length > 1 ? details.shift() : details[0]
102	      return new Response(JSON.stringify(body), { status: 200, headers: { ETag: '"2"' } })
103	    }
104	    if (method === 'POST' && url === `/api/campaigns/${id}/content` && stream) return stream.response
105	    return new Response(JSON.stringify({ error: { code: 'NOT_FOUND', message: 'x' } }), { status: 404 })
106	  })
107	  return sent
108	}
109	
110	async function render() {
111	  const router = createAppRouter(createMemoryHistory())
112	  await router.push(`/kampanyalar/${id}`)
113	  const w = mount(CampaignView, { props: { id }, global: { plugins: [router, createPinia()] } })
114	  await flushPromises()
115	  return w
116	}
117	
118	describe('SSEParser', () => {
119	  const text =
120	    'event: started\ndata: {"campaign_id":"x"}\n\n: ping\n\n' +
121	    'event: field_delta\r\ndata: {"n":1,"field":"sms_text","text":"Mer\\nhaba"}\r\n\r\n' +
122	    'event: result\ndata: {"a":1}\ndata: {"b":2}\n\n'
123	  const want: SSEEvent[] = [
124	    { event: 'started', data: '{"campaign_id":"x"}' },
125	    { event: 'field_delta', data: '{"n":1,"field":"sms_text","text":"Mer\\nhaba"}' },
126	    { event: 'result', data: '{"a":1}\n{"b":2}' },
127	  ]
128	
129	  it('gives the same events at every split point', () => {
130	    for (let i = 0; i <= text.length; i++) {
131	      const p = new SSEParser()
132	      expect([...p.push(text.slice(0, i)), ...p.push(text.slice(i))]).toEqual(want)
133	    }
134	  })
135	})
136	
137	describe('worst-case counter', () => {
138	  // R8b: the editor counts like the backend validator (shared vectors).
139	  it.each(vectors.worst_case)('measures $name', ({ template, bounds, footer, length }) => {
140	    expect(worstCaseLength(template, bounds as Record<string, number>, footer, vectors.content_variables)).toBe(length)
141	  })
142	})
143	
144	describe('field length', () => {
145	  // R8b, R9: the editor measures a text the way the server checks it (shared
146	  // vectors): trimmed, the subject on one line, canonical variables, the body
147	  // at least as written.
148	  it.each(vectors.field_length)('measures $name', ({ field, text, bounds, footer, length }) => {
149	    expect(fieldLength(field, text, bounds as Record<string, number>, footer, vectors.content_variables)).toBe(length)
150	  })
151	})
152	
153	/** Like stub, with a queue of streams, the If-Match sent and a preview. */
154	function stubSeq(details: unknown[], streams: ReturnType<typeof eventStream>[], preview?: unknown) {
155	  const sent: { method: string; url: string; ifMatch: string | null }[] = []
156	  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
157	    const method = init.method ?? 'GET'
158	    sent.push({ method, url, ifMatch: new Headers(init.headers).get('If-Match') })
159	    if (url === '/api/meta') return new Response(JSON.stringify(meta), { status: 200 })
160	    if (method === 'GET' && url === `/api/campaigns/${id}`) {
161	      const body = details.length > 1 ? details.shift() : details[0]
162	      return new Response(JSON.stringify(body), { status: 200 })
163	    }
164	    if (method === 'GET' && url.startsWith(`/api/campaigns/${id}/preview`) && preview) {
165	      return new Response(JSON.stringify(preview), { status: 200 })
166	    }
167	    const next = streams.shift()
168	    if (method === 'POST' && url === `/api/campaigns/${id}/content` && next) return next.response
169	    return new Response(JSON.stringify({ error: { code: 'NOT_FOUND', message: 'x' } }), { status: 404 })
170	  })
171	  return sent
172	}
173	
174	const line = (r: { method: string; url: string; ifMatch: string | null }) => `${r.method} ${r.url}${r.ifMatch ? ' ' + r.ifMatch : ''}`
175	
176	describe('content retry', () => {
177	  // D13, R39c: after a version conflict "Tekrar dene" reads the campaign
178	  // again instead of sending the same stale version once more.
179	  it('reloads instead of generating again after a version conflict', async () => {
180	    const s = eventStream()
181	    const sent = stubSeq([detail, { ...detail, version: 3 }], [s])
182	    const w = await render()
183	    await w.find('[data-test="generate-content"]').trigger('click')
184	    s.send('started', { campaign_id: id })
185	    s.send('error', { code: 'VERSION_CONFLICT', message: 'x', params: { current_version: 3 } })
186	    s.close()
187	    await flushPromises()
188	    const before = sent.length
189	    await w.find('[data-test="content-error"] button').trigger('click')
190	    await flushPromises()
191	    expect(sent.slice(before).map(line)).toEqual([`GET /api/campaigns/${id}`])
192	    expect(w.find('[data-test="content-error"]').exists()).toBe(false)
193	  })
194	
195	  // R7d, D13: a stream that broke is retried with the version read first.
196	  it('retries a broken stream with the version it reads first', async () => {
197	    const first = eventStream()
198	    const second = eventStream()
199	    const sent = stubSeq([detail, { ...detail, version: 3 }], [first, second])
200	    const w = await render()
201	    await w.find('[data-test="generate-content"]').trigger('click')
202	    first.send('started', { campaign_id: id })
203	    first.close()
204	    await flushPromises()
205	    expect(w.find('[data-test="content-error"]').exists()).toBe(true)
206	    const before = sent.length
207	    await w.find('[data-test="content-error"] button').trigger('click')
208	    await flushPromises()
209	    expect(sent.slice(before).map(line)).toEqual([`GET /api/campaigns/${id}`, `POST /api/campaigns/${id}/content "3"`])
210	  })
211	
212	  // R7c: when the broken stream had saved its result after all, the fresh
213	  // campaign shows it and no new (paid) generation starts.
214	  it('shows a result the broken stream had saved', async () => {
215	    const first = eventStream()
216	    const saved = { ...detail, version: 3, content: savedContent({ sms_text: 'Kaydedildi', email_subject: 'Konu', email_body: 'Gövde' }) }
217	    const sent = stubSeq([detail, saved], [first])
218	    const w = await render()
219	    await w.find('[data-test="generate-content"]').trigger('click')
220	    first.send('started', { campaign_id: id })
221	    first.close()
222	    await flushPromises()
223	    const before = sent.length
224	    await w.find('[data-test="content-error"] button').trigger('click')
225	    await flushPromises()
226	    expect(sent.slice(before).map(line)).toEqual([`GET /api/campaigns/${id}`])
227	    expect(w.find('[data-test="content-error"]').exists()).toBe(false)
228	    expect(w.find('[data-test="content-provenance"]').exists()).toBe(true)
229	  })
230	})
231	
232	describe('content editor and preview', () => {
233	  // R9b, D22: the body counts at least as written: {{last_name}} is 13 code
234	  // points even when the longest last name has 9.
235	  it('counts the body at least as written', async () => {
236	    stubSeq([{ ...detail, version: 3, content: savedContent({ sms_text: 'abc', email_subject: 'Konu', email_body: '{{last_name}}' }) }], [])
237	    const w = await render()
238	    expect(w.find('[data-test="count-email_body"]').text()).toBe('13 / 5000')
239	  })
240	
241	  // R9a: the subject is measured on one line, as the server stores it.
242	  it('counts the subject on one line', async () => {
243	    stubSeq([{ ...detail, version: 3, content: savedContent({ sms_text: 'abc', email_subject: 'Konu', email_body: 'Gövde' }) }], [])
244	    const w = await render()
245	    await w.find('[data-test="edit-email_subject"]').setValue('  Sepette   indirim  ')
246	    expect(w.find('[data-test="count-email_subject"]').text()).toBe('15 / 80')
247	  })
248	
249	  // R8e, Y25: the part count includes the footer the SMS goes out with.
250	  it('gives the SMS parts with the footer', async () => {
251	    const withFooter = { ...env, sms_footer: 'RET yaz 4609' }
252	    stubSeq([{ ...detail, version: 3, content_env: withFooter, content: savedContent({ sms_text: 'a'.repeat(150), email_subject: 'Konu', email_body: 'Gövde' }) }], [])
253	    const w = await render()
254	    expect(w.find('[data-test="sms-info"]').text()).toContain('2 parça')
255	  })
256	
257	  // R30b: recipient data stays text in the preview: the recipient list and
258	  // the rendered message.
259	  it('renders recipient names as text', async () => {
260	    const evil = '<img src=x onerror="alert(1)">'
261	    const rendered = { sms: `${evil}, sepetin seni bekliyor`, sms_length: 60, email_subject: `${evil}, %30`, email_body: `Merhaba ${evil}`, subject_length: 40, body_length: 40 }
262	    const preview = { worst_case: rendered, recipient: { ...rendered, user_id: 11 }, recipients: [{ id: 11, first_name: evil, last_name: 'Test' }] }
263	    stubSeq([{ ...detail, version: 3, content: savedContent({ sms_text: 'abc', email_subject: 'Konu', email_body: 'Gövde' }) }], [], preview)
264	    const w = await render()
265	    await w.find('[data-test="preview-load"]').trigger('click')
266	    await flushPromises()
267	    await w.find('[data-test="preview-recipient"]').setValue('11')
268	    await flushPromises()
269	    expect(w.find('img').exists()).toBe(false)
270	    expect(w.find('[data-test="preview-recipient"]').text()).toContain(evil)
271	    expect(w.find('[data-test="preview-sms"]').text()).toContain(evil)
272	    expect(w.find('[data-test="preview-body"]').text()).toContain(evil)
273	  })
274	})
275	
276	describe('content generation', () => {
277	  it('needs an audience first', async () => {
278	    stub([{ ...detail, segment: null, content_env: null }])
279	    const w = await render()
280	    expect(w.find('[data-test="generate-content"]').attributes('disabled')).toBeDefined()
281	  })
282	
283	  // R7b: "hazırlanıyor" until the first piece, then the draft grows piece by
284	  // piece.
285	  it('shows the draft as it streams', async () => {
286	    const s = eventStream()
287	    stub([detail], s)
288	    const w = await render()
289	    await w.find('[data-test="generate-content"]').trigger('click')
290	    s.send('started', { campaign_id: id })
291	    s.send('attempt', { n: 1, kind: 'initial', wait_ms: 0 })
292	    await flushPromises()
293	    expect(w.find('[data-test="content-waiting"]').exists()).toBe(true)
294	    const seen = new Set<string>()
295	    for (const piece of ['{{first_name}}', ', sepetin', ' seni', ' bekliyor', '! %30', ' indirim']) {
296	      s.send('field_delta', { n: 1, field: 'sms_text', text: piece })
297	      await flushPromises()
298	      seen.add(w.find('[data-test="draft-sms_text"]').text())
299	    }
300	    expect(seen.size).toBeGreaterThanOrEqual(5)
301	    expect(w.find('[data-test="content-waiting"]').exists()).toBe(false)
302	    expect(w.find('[data-test="generate-content"]').attributes('disabled')).toBeDefined()
303	  })
304	
305	  // R7c, R25: a discarded draft disappears, with a note; the next call
306	  // starts from empty.
307	  it('clears a discarded draft', async () => {
308	    const s = eventStream()
309	    stub([detail], s)
310	    const w = await render()
311	    await w.find('[data-test="generate-content"]').trigger('click')
312	    s.send('started', { campaign_id: id })
313	    s.send('attempt', { n: 1, kind: 'initial', wait_ms: 0 })
314	    s.send('field_delta', { n: 1, field: 'sms_text', text: 'eski taslak' })
315	    s.send('draft_discarded', { n: 1, reason: 'invalid', errors: [{ path: '/sms_text', code: 'SMS_TOO_LONG', params: { length: 190, limit: 160 } }] })
316	    s.send('attempt', { n: 2, kind: 'repair', wait_ms: 0 })
317	    s.send('field_delta', { n: 2, field: 'sms_text', text: 'yeni' })
318	    await flushPromises()
319	    expect(w.find('[data-test="draft-sms_text"]').text()).toBe('yeni')
320	    expect(w.find('[data-test="draft-discarded"]').text()).toContain('SMS en kötü durumda 190 karakter')
321	  })
322	
323	  // R7c: the note says why the draft went away. A stream that broke off or
324	  // ran out of time was cut, not invalid; saying "invalid" would blame the
325	  // text for a connection problem.
326	  it('says a draft that broke off was cut, not invalid', async () => {
327	    const s = eventStream()
328	    stub([detail], s)
329	    const w = await render()
330	    await w.find('[data-test="generate-content"]').trigger('click')
331	    s.send('started', { campaign_id: id })
332	    s.send('attempt', { n: 1, kind: 'initial', wait_ms: 0 })
333	    s.send('field_delta', { n: 1, field: 'sms_text', text: 'yarım' })
334	    s.send('draft_discarded', { n: 1, reason: 'retryable_error', errors: [] })
335	    await flushPromises()
336	    const note = w.find('[data-test="draft-discarded"]').text()
337	    expect(note).toContain('1. taslak yarıda kesildi')
338	    expect(note).not.toContain('geçersiz')
339	
340	    s.send('attempt', { n: 2, kind: 'retry', wait_ms: 0 })
341	    s.send('draft_discarded', { n: 2, reason: 'timeout', errors: [] })
342	    await flushPromises()
343	    expect(w.find('[data-test="draft-discarded"]').text()).toContain('2. taslak yarıda kesildi')
344	
345	    s.send('attempt', { n: 3, kind: 'retry', wait_ms: 0 })
346	    s.send('draft_discarded', { n: 3, reason: 'invalid', errors: [] })
347	    await flushPromises()
348	    expect(w.find('[data-test="draft-discarded"]').text()).toContain('3. taslak geçersizdi')
349	  })
350	
351	  // R7d: an error replaces the draft with a Turkish message and a retry.
352	  it('replaces the draft with the error', async () => {
353	    const s = eventStream()
354	    stub([detail], s)
355	    const w = await render()
356	    await w.find('[data-test="generate-content"]').trigger('click')
357	    s.send('started', { campaign_id: id })
358	    s.send('field_delta', { n: 1, field: 'sms_text', text: 'yarım' })
359	    s.send('error', { code: 'LLM_UNAVAILABLE', message: 'x', params: { attempts: 3 } })
360	    s.close()
361	    await flushPromises()
362	    expect(w.find('[data-test="draft-sms_text"]').exists()).toBe(false)
363	    const err = w.find('[data-test="content-error"]')
364	    expect(err.text()).toContain('Dil modeli şu an yanıt vermiyor')
365	    expect(err.find('button').text()).toBe('Tekrar dene')
366	  })
367	
368	  // R25c: when the model cannot write the content, the person can: the
369	  // editor opens empty, its texts go through the server's checks and become
370	  // the campaign's content.
371	  it('lets the content be written by hand after a failed generation', async () => {
372	    const s = eventStream()
373	    const texts = {
374	      sms_text: '{{first_name}}, sepetin seni bekliyor!',
375	      email_subject: 'Sepetin seni bekliyor',
376	      email_body: 'Merhaba {{first_name}},\n\nSepetin seni bekliyor.',
377	    }
378	    const written = { ...detail, version: 3, content: { ...savedContent(texts), source: 'human' } }
379	    const sent: { method: string; url: string; ifMatch: string | null; body: unknown }[] = []
380	    vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
381	      const method = init.method ?? 'GET'
382	      sent.push({ method, url, ifMatch: new Headers(init.headers).get('If-Match'), body: init.body ? JSON.parse(String(init.body)) : null })
383	      if (url === '/api/meta') return new Response(JSON.stringify(meta), { status: 200 })
384	      if (method === 'GET' && url === `/api/campaigns/${id}`) return new Response(JSON.stringify(detail), { status: 200 })
385	      if (method === 'POST' && url === `/api/campaigns/${id}/content`) return s.response
386	      if (method === 'PUT' && url === `/api/campaigns/${id}/content`) return new Response(JSON.stringify(written), { status: 200 })
387	      return new Response(JSON.stringify({ error: { code: 'NOT_FOUND', message: 'x' } }), { status: 404 })
388	    })
389	    const w = await render()
390	    await w.find('[data-test="generate-content"]').trigger('click')
391	    s.send('started', { campaign_id: id })
392	    s.send('error', { code: 'LLM_OUTPUT_INVALID', message: 'x', params: { attempts: 3 } })
393	    s.close()
394	    await flushPromises()
395	    await w.find('[data-test="write-content"]').trigger('click')
396	    await w.find('[data-test="edit-sms_text"]').setValue(texts.sms_text)
397	    await w.find('[data-test="edit-email_subject"]').setValue(texts.email_subject)
398	    await w.find('[data-test="edit-email_body"]').setValue(texts.email_body)
399	    await w.find('[data-test="content-editor"]').trigger('submit')
400	    await flushPromises()
401	    const put = sent.find((r) => r.method === 'PUT')
402	    expect(put?.url).toBe(`/api/campaigns/${id}/content`)
403	    expect(put?.ifMatch).toBe('"2"')
404	    expect(put?.body).toEqual(texts)
405	    expect(w.find('[data-test="content-provenance"]').text()).toContain('Elle yazıldı')
406	  })
407	
408	  // R30b: markup from the model stays text, in the draft and in the result.
409	  it('renders markup as text', async () => {
410	    const evil = '<img src=x onerror="alert(1)">'
411	    const s = eventStream()
412	    stub([detail], s)
413	    const w = await render()
414	    await w.find('[data-test="generate-content"]').trigger('click')
415	    s.send('started', { campaign_id: id })
416	    s.send('field_delta', { n: 1, field: 'email_body', text: evil })
417	    await flushPromises()
418	    expect(w.find('img').exists()).toBe(false)
419	    expect(w.find('[data-test="draft-email_body"]').text()).toBe(evil)
420	    s.send('result', { ...detail, version: 3, content: savedContent({ sms_text: evil, email_subject: 'Konu', email_body: evil }) })
421	    s.close()
422	    await flushPromises()
423	    expect(w.find('img').exists()).toBe(false)
424	  })
425	
426	  // R12, user request: the warnings of the saved content, in Turkish, with
427	  // their values.
428	  it('lists the R12 warnings', async () => {
429	    const warnings = [
430	      { id: 'a', code: 'PERCENT_NOT_IN_BRIEF', params: { field: 'sms_text', value: '%50' } },
431	      { id: 'b', code: 'OFFER_MISSING', params: { channel: 'sms', value: '%30' } },
432	      { id: 'c', code: 'URL_NOT_IN_BRIEF', params: { field: 'email_body', value: 'kampanya.example.com/sepet' } },
433	    ]
434	    stub([{ ...detail, version: 3, content: savedContent({ sms_text: '%50 indirim', email_subject: 'Konu', email_body: 'Gövde' }, warnings) }])
435	    const w = await render()
436	    const list = w.find('[data-test="content-warnings"]')
437	    expect(list.find('[data-test="content-warning-PERCENT_NOT_IN_BRIEF"]').text()).toContain('%50')
438	    expect(list.find('[data-test="content-warning-OFFER_MISSING"]').text()).toContain('%30')
439	    expect(list.find('[data-test="content-warning-URL_NOT_IN_BRIEF"]').text()).toContain('kampanya.example.com/sepet')
440	  })
441	
442	  // Y4, R8d: the SMS counter measures the worst case of the audience.
443	  it('counts the SMS in the worst case', async () => {
444	    stub([{ ...detail, version: 3, content: savedContent({ sms_text: '{{first_name}} abc', email_subject: 'Konu', email_body: 'Gövde' }) }])
445	    const w = await render()
446	    expect(w.find('[data-test="count-sms_text"]').text()).toBe('44 / 160')
447	    await w.find('[data-test="edit-sms_text"]').setValue('{{first_name}} abcdef')
448	    expect(w.find('[data-test="count-sms_text"]').text()).toBe('47 / 160')
449	  })
450	})
451	
```

### Araç çağrısı: Grep

```
{
 "pattern": "unsaved-content|contentDirty|save-content",
 "path": "~/Desktop/case_study_claude/web/src",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
web/src/__tests__/ui-gaps.spec.ts:216:    expect(w.find('[data-test="save-content"]').attributes('disabled')).toBeDefined()
web/src/__tests__/ui-gaps.spec.ts:218:    expect(w.find('[data-test="unsaved-content"]').exists()).toBe(true)
web/src/components/ApprovalPanel.vue:39:    !store.contentDirty &&
web/src/components/ApprovalPanel.vue:136:        v-if="store.contentDirty"
web/src/components/ApprovalPanel.vue:138:        data-test="unsaved-content"
web/src/components/ContentEditor.vue:52:  store.contentDirty = v
web/src/components/ContentEditor.vue:55:  store.contentDirty = false
web/src/components/ContentEditor.vue:148:        data-test="save-content"
web/src/stores/campaign.ts:84:  const contentDirty = ref(false)
web/src/stores/campaign.ts:263:    detail, loading, error, load, refresh, patch, contentDirty,
```

### Araç çağrısı: Grep

```
{
 "pattern": "edit-sms_text|edit-email|content-editor",
 "path": "~/Desktop/case_study_claude/web/src/__tests__",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
web/src/__tests__/content-stream.spec.ts:245:    await w.find('[data-test="edit-email_subject"]').setValue('  Sepette   indirim  ')
web/src/__tests__/content-stream.spec.ts:396:    await w.find('[data-test="edit-sms_text"]').setValue(texts.sms_text)
web/src/__tests__/content-stream.spec.ts:397:    await w.find('[data-test="edit-email_subject"]').setValue(texts.email_subject)
web/src/__tests__/content-stream.spec.ts:398:    await w.find('[data-test="edit-email_body"]').setValue(texts.email_body)
web/src/__tests__/content-stream.spec.ts:399:    await w.find('[data-test="content-editor"]').trigger('submit')
web/src/__tests__/content-stream.spec.ts:447:    await w.find('[data-test="edit-sms_text"]').setValue('{{first_name}} abcdef')
web/src/__tests__/ui-gaps.spec.ts:214:    await w.find('[data-test="edit-sms_text"]').setValue('{{first_name}} ' + 'a'.repeat(150))
```

### Araç çağrısı: Grep

```
{
 "pattern": "v-html|innerHTML|insertAdjacentHTML|outerHTML|\\.trim\\(\\)|toLowerCase|toUpperCase|toLocaleLowerCase|toLocaleUpperCase",
 "path": "~/Desktop/case_study_claude/web/src",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
web/src/__tests__/text-vectors.spec.ts:45:    expect('\ufeffabc'.trim()).toBe('abc')
web/src/__tests__/text-vectors.spec.ts:48:    expect('\u0085abc'.trim()).toBe('\u0085abc')
```

### Araç çağrısı: Grep

```
{
 "pattern": "\\.length",
 "path": "~/Desktop/case_study_claude/web/src",
 "output_mode": "content",
 "-n": true,
 "glob": "*.vue"
}
```

#### Araç sonucu

```
web/src/components/ApprovalPanel.vue:28:const needsNote = computed(() => warnings.value.length > 0)
web/src/components/ApprovalPanel.vue:73:        v-if="blockers.length"
web/src/components/ApprovalPanel.vue:82:          <ul v-if="b.errors?.length">
web/src/components/ApprovalPanel.vue:93:        v-if="warnings.length"
web/src/components/ApprovalPanel.vue:150:      <ul v-if="d.approval.accepted_warnings.length">
web/src/components/ChannelToggles.vue:25:        :disabled="disabled || (channels.length === 1 && channels.includes(name))"
web/src/components/CharCounter.vue:6:// Counts code points after NFC, like the backend (Y4); String.length would
web/src/components/ContentPanel.vue:103:        <ul v-if="lastDiscard.errors.length">
web/src/components/ContentWarnings.vue:13:    v-if="warnings.length"
web/src/components/ErrorBanner.vue:51:    <ul v-if="error.errors.length">
web/src/components/LLMCallsPanel.vue:71:      v-if="calls && calls.length === 0"
web/src/components/LLMCallsPanel.vue:78:      v-if="calls && calls.length"
web/src/components/LLMCallsPanel.vue:101:          v-if="c.validation_errors.length"
web/src/components/SegmentWarnings.vue:12:    v-if="warnings.length"
web/src/components/SendDashboard.vue:130:        v-if="Object.keys(snap.failure_reasons).length"
web/src/components/SendDashboard.vue:144:        v-if="Object.keys(snap.skip_reasons).length"
web/src/views/CampaignListView.vue:58:    <p v-if="loading && !items.length">
web/src/views/CampaignListView.vue:62:      v-else-if="!error && !items.length"
web/src/views/CampaignListView.vue:69:      v-if="items.length"
web/src/views/NewCampaignView.vue:37:  return n >= 10 && n <= 2000 && channels.value.length > 0
```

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
138	  flex-wrap: wrap;
139	  gap: 0.8rem;
140	  align-items: center;
141	  margin: 0.6rem 0;
142	}
143	.calls {
144	  padding-left: 1.2rem;
145	  display: grid;
146	  gap: 0.8rem;
147	}
148	.head {
149	  margin: 0;
150	}
151	.muted {
152	  color: #616e7c;
153	  margin: 0.2rem 0;
154	  font-size: 0.85rem;
155	}
156	.ok {
157	  color: #0e7c3a;
158	}
159	.bad {
160	  color: #ab091e;
161	}
162	.issues {
163	  margin: 0.3rem 0;
164	  font-size: 0.9rem;
165	}
166	.raw {
167	  white-space: pre-wrap;
168	  overflow-wrap: anywhere;
169	  background: #f5f7fa;
170	  padding: 0.5rem;
171	  border-radius: 4px;
172	  max-height: 20rem;
173	  overflow: auto;
174	  font-size: 0.8rem;
175	}
176	</style>
177	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/RecipientPreview.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import { computed, ref } from 'vue'
3	
4	import { toApiError, type ApiError } from '../api/client'
5	import type { Preview } from '../api/types'
6	import { useCampaignStore } from '../stores/campaign'
7	import ErrorBanner from './ErrorBanner.vue'
8	
9	// What a recipient will get (R10f): the worst case of the audience, or a
10	// chosen recipient with fallbacks, the footer, the campaign link and the
11	// unsubscribe line. Recipient data is rendered as text (R30b).
12	const store = useCampaignStore()
13	const preview = ref<Preview | null>(null)
14	const selected = ref(0)
15	const loading = ref(false)
16	const error = ref<ApiError | null>(null)
17	
18	const shown = computed(() => (selected.value ? preview.value?.recipient : preview.value?.worst_case) ?? null)
19	
20	async function load(userId?: number) {
21	  loading.value = true
22	  try {
23	    preview.value = await store.loadPreview(userId)
24	    error.value = null
25	  } catch (e) {
26	    error.value = toApiError(e)
27	  } finally {
28	    loading.value = false
29	  }
30	}
31	
32	function choose(event: Event) {
33	  selected.value = Number((event.target as HTMLSelectElement).value)
34	  void load(selected.value || undefined)
35	}
36	</script>
37	
38	<template>
39	  <section
40	    class="preview"
41	    data-test="recipient-preview"
42	  >
43	    <div class="actions">
44	      <button
45	        type="button"
46	        :disabled="loading"
47	        data-test="preview-load"
48	        @click="load(selected || undefined)"
49	      >
50	        Önizle
51	      </button>
52	      <select
53	        v-if="preview"
54	        :value="selected"
55	        data-test="preview-recipient"
56	        @change="choose"
57	      >
58	        <option :value="0">
59	          En kötü durum (kitledeki en uzun değerler)
60	        </option>
61	        <option
62	          v-for="r in preview.recipients"
63	          :key="r.id"
64	          :value="r.id"
65	        >
66	          #{{ r.id }} {{ r.first_name }} {{ r.last_name }}
67	        </option>
68	      </select>
69	    </div>
70	    <ErrorBanner :error="error" />
71	    <template v-if="shown">
72	      <h4>SMS ({{ shown.sms_length }} / 160 karakter)</h4>
73	      <p
74	        class="text"
75	        data-test="preview-sms"
76	      >
77	        {{ shown.sms || 'Bu alıcıya SMS gitmez.' }}
78	      </p>
79	      <h4>E-posta</h4>
80	      <p
81	        class="text subject"
82	        data-test="preview-subject"
83	      >
84	        {{ shown.email_subject || 'Bu alıcıya e-posta gitmez.' }}
85	      </p>
86	      <p
87	        v-if="shown.email_body"
88	        class="text"
89	        data-test="preview-body"
90	      >
91	        {{ shown.email_body }}
92	      </p>
93	    </template>
94	  </section>
95	</template>
96	
97	<style scoped>
98	.preview {
99	  display: grid;
100	  gap: 0.5rem;
101	  border-top: 1px solid #e4e7eb;
102	  padding-top: 0.8rem;
103	}
104	.actions {
105	  display: flex;
106	  flex-wrap: wrap;
107	  gap: 0.6rem;
108	  align-items: center;
109	}
110	h4 {
111	  margin: 0.3rem 0 0;
112	}
113	.text {
114	  margin: 0;
115	  white-space: pre-wrap;
116	  overflow-wrap: anywhere;
117	  background: #f5f7fa;
118	  padding: 0.4rem 0.6rem;
119	  border-radius: 4px;
120	}
121	.subject {
122	  font-weight: 600;
123	}
124	</style>
125	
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
5	import type { Snapshot } from '../api/types'
6	import { channelLabels, excludedLabels, failureLabels, statusLabels } from '../i18n/tr'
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
30	      if (store.detail && s.status !== store.detail.status) void store.refresh()
31	    },
32	    (s) => {
33	      state.value = s
34	    },
35	  )
36	})
37	onBeforeUnmount(() => stop())
38	
39	const rows = computed(() => (snap.value ? dashboardRows(snap.value) : []))
40	const limit = computed(() => meta.meta?.send_rate_per_second ?? 90)
41	const finished = computed(() => snap.value?.status === 'completed' || snap.value?.status === 'completed_with_failures')
42	const throttled = computed(() => Object.values(snap.value?.channels ?? {}).reduce((n, c) => n + (c?.throttled ?? 0), 0))
43	const percent = computed(() => Math.floor((snap.value?.progress ?? 0) * 100))
44	
45	function label(name: string): string {
46	  return name === 'total' ? 'Toplam' : (channelLabels[name] ?? name)
47	}
48	
49	function rate(n: number): string {
50	  return n.toFixed(1)
51	}
52	</script>
53	
54	<template>
55	  <section
56	    class="card"
57	    data-test="dashboard"
58	  >
59	    <h2>Gönderim</h2>
60	    <p
61	      class="muted"
62	      data-test="connection"
63	    >
64	      {{ state === 'live' ? 'Canlı' : state === 'reconnecting' ? 'Bağlantı koptu, yeniden bağlanıyor…' : 'Bağlanıyor…' }}
65	    </p>
66	    <template v-if="snap">
67	      <p
68	        v-if="snap.expanding"
69	        class="muted"
70	        data-test="expanding"
71	      >
72	        Mesajlar kuyruğa alınıyor…
73	      </p>
74	      <div
75	        v-if="!snap.expanding"
76	        class="progress"
77	      >
78	        <progress
79	          :value="snap.progress"
80	          max="1"
81	          data-test="progress"
82	        />
83	        <span>%{{ percent }}</span>
84	      </div>
85	      <div
86	        v-if="!snap.expanding"
87	        class="table-wrap"
88	      >
89	        <table>
90	          <thead>
91	            <tr>
92	              <th>Kanal</th>
93	              <th>Toplam</th>
94	              <th>Kuyrukta</th>
95	              <th>İşleniyor</th>
96	              <th>Tekrar denenecek</th>
97	              <th>Gönderildi</th>
98	              <th>Başarısız</th>
99	              <th>Atlandı</th>
100	              <th>İstek/sn</th>
101	              <th>Gönderildi/sn</th>
102	            </tr>
103	          </thead>
104	          <tbody>
105	            <tr
106	              v-for="r in rows"
107	              :key="r.name"
108	              :class="{ total: r.name === 'total' }"
109	              :data-test="`row-${r.name}`"
110	            >
111	              <td>{{ label(r.name) }}</td>
112	              <td>{{ r.total }}</td>
113	              <td>{{ r.pending }}</td>
114	              <td>{{ r.inFlight }}</td>
115	              <td>{{ r.retry }}</td>
116	              <td>{{ r.sent }}</td>
117	              <td>{{ r.failed }}</td>
118	              <td>{{ r.skipped }}</td>
119	              <td>{{ rate(r.requestsPerSecond) }}</td>
120	              <td>{{ rate(r.sentPerSecond) }}</td>
121	            </tr>
122	          </tbody>
123	        </table>
124	      </div>
125	      <p class="muted">
126	        Hız sınırı: kanal başına saniyede {{ limit }} istek; tekrar denemeler de bu sınırdan pay alır. Sağlayıcının 429
127	        ile geri çevirdiği istek: {{ throttled }} (her biri bekleme süresinden sonra yeniden denenir).
128	      </p>
129	      <div
130	        v-if="Object.keys(snap.failure_reasons).length"
131	        data-test="failure-reasons"
132	      >
133	        <h4>Başarısızlık nedenleri</h4>
134	        <ul>
135	          <li
136	            v-for="(n, reason) in snap.failure_reasons"
137	            :key="reason"
138	          >
139	            {{ failureLabels[reason] ?? reason }}: {{ n }}
140	          </li>
141	        </ul>
142	      </div>
143	      <div
144	        v-if="Object.keys(snap.skip_reasons).length"
145	        data-test="skip-reasons"
146	      >
147	        <h4>Atlananlar</h4>
148	        <ul>
149	          <li
150	            v-for="(n, reason) in snap.skip_reasons"
151	            :key="reason"
152	          >
153	            {{ excludedLabels[reason] ?? reason }}: {{ n }}
154	          </li>
155	        </ul>
156	      </div>
157	      <p
158	        v-if="finished"
159	        class="finished"
160	        data-test="finished"
161	      >
162	        {{ statusLabels[snap.status] }}
163	      </p>
164	    </template>
165	  </section>
166	</template>
167	
168	<style scoped>
169	.card {
170	  background: #fff;
171	  border: 1px solid #e4e7eb;
172	  border-radius: 8px;
173	  padding: 1rem 1.2rem;
174	  margin: 1rem 0;
175	  display: grid;
176	  gap: 0.7rem;
177	}
178	.card h2 {
179	  margin: 0;
180	  font-size: 1.1rem;
181	}
182	.progress {
183	  display: flex;
184	  align-items: center;
185	  gap: 0.6rem;
186	}
187	progress {
188	  flex: 1;
189	  height: 0.9rem;
190	}
191	.table-wrap {
192	  overflow-x: auto;
193	}
194	table {
195	  width: 100%;
196	  border-collapse: collapse;
197	  font-variant-numeric: tabular-nums;
198	  font-size: 0.85rem;
199	}
200	th,
201	td {
202	  border-bottom: 1px solid #e4e7eb;
203	  padding: 0.3rem 0.35rem;
204	  text-align: right;
205	}
206	th {
207	  vertical-align: bottom;
208	}
209	th:first-child,
210	td:first-child {
211	  text-align: left;
212	  /* The channel stays in view when a narrow screen scrolls the table. */
213	  position: sticky;
214	  left: 0;
215	  background: #fff;
216	}
217	.total td {
218	  font-weight: 600;
219	}
220	h4 {
221	  margin: 0.2rem 0;
222	}
223	ul,
224	p {
225	  margin: 0;
226	}
227	.muted {
228	  color: #616e7c;
229	  font-size: 0.85rem;
230	}
231	.finished {
232	  font-weight: 600;
233	}
234	</style>
235	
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
5	import type { CampaignSummary } from '../api/types'
6	import ErrorBanner from '../components/ErrorBanner.vue'
7	import StatusBadge from '../components/StatusBadge.vue'
8	import { channelLabels } from '../i18n/tr'
9	
10	interface Page {
11	  items: CampaignSummary[]
12	  next_cursor: string
13	}
14	
15	const items = ref<CampaignSummary[]>([])
16	const next = ref('')
17	const loading = ref(false)
18	const error = ref<ApiError | null>(null)
19	
20	// Times are shown in Europe/Istanbul (Y23).
21	const format = new Intl.DateTimeFormat('tr-TR', { dateStyle: 'short', timeStyle: 'short', timeZone: 'Europe/Istanbul' })
22	
23	async function load(more = false) {
24	  loading.value = true
25	  try {
26	    const q = more && next.value ? `?cursor=${encodeURIComponent(next.value)}` : ''
27	    const page = (await request<Page>(`/api/campaigns${q}`)).data
28	    items.value = more ? [...items.value, ...page.items] : page.items
29	    next.value = page.next_cursor
30	    error.value = null
31	  } catch (e) {
32	    error.value = toApiError(e)
33	  } finally {
34	    loading.value = false
35	  }
36	}
37	
38	onMounted(() => load())
39	</script>
40	
41	<template>
42	  <main class="page">
43	    <div class="title">
44	      <h1>Kampanyalar</h1>
45	      <RouterLink
46	        class="button"
47	        to="/kampanyalar/yeni"
48	      >
49	        Yeni kampanya
50	      </RouterLink>
51	    </div>
52	
53	    <ErrorBanner
54	      :error="error"
55	      retry
56	      @retry="load()"
57	    />
58	    <p v-if="loading && !items.length">
59	      Yükleniyor…
60	    </p>
61	    <p
62	      v-else-if="!error && !items.length"
63	      data-test="empty"
64	    >
65	      Henüz kampanya yok. İlk kampanyanızı oluşturun.
66	    </p>
67	
68	    <ul
69	      v-if="items.length"
70	      class="list"
71	    >
72	      <li
73	        v-for="c in items"
74	        :key="c.id"
75	      >
76	        <RouterLink
77	          :to="`/kampanyalar/${c.id}`"
78	          class="brief"
79	          data-test="campaign"
80	        >
81	          {{ c.brief_excerpt }}
82	        </RouterLink>
83	        <div class="meta">
84	          <StatusBadge :status="c.status" />
85	          <span>{{ c.channels.map((ch) => channelLabels[ch]).join(' + ') }}</span>
86	          <span>{{ format.format(new Date(c.updated_at)) }}</span>
87	        </div>
88	      </li>
89	    </ul>
90	    <button
91	      v-if="next"
92	      type="button"
93	      :disabled="loading"
94	      @click="load(true)"
95	    >
96	      Daha fazla göster
97	    </button>
98	  </main>
99	</template>
100	
101	<style scoped>
102	.title {
103	  display: flex;
104	  flex-wrap: wrap;
105	  gap: 0.6rem;
106	  justify-content: space-between;
107	  align-items: center;
108	}
109	.list {
110	  list-style: none;
111	  padding: 0;
112	  display: grid;
113	  gap: 0.75rem;
114	}
115	.list li {
116	  background: #fff;
117	  border: 1px solid #e4e7eb;
118	  border-radius: 8px;
119	  padding: 0.8rem 1rem;
120	}
121	.brief {
122	  color: #1f2933;
123	  text-decoration: none;
124	  font-weight: 500;
125	  white-space: pre-wrap;
126	  overflow-wrap: anywhere;
127	}
128	.meta {
129	  display: flex;
130	  flex-wrap: wrap;
131	  gap: 0.3rem 0.8rem;
132	  align-items: center;
133	  font-size: 0.85rem;
134	  color: #616e7c;
135	  margin-top: 0.4rem;
136	}
137	/* Each item stays whole; a narrow card puts the next one on a new line. */
138	.meta > * {
139	  white-space: nowrap;
140	}
141	</style>
142	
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
31	  font-size: 0.8rem;
32	  white-space: nowrap;
33	  padding: 0.2rem 0.6rem;
34	  border-radius: 999px;
35	  background: #e4e7eb;
36	  color: #3e4c59;
37	}
38	.provider.claude {
39	  background: #e0e8f9;
40	  color: #2d3a8c;
41	}
42	</style>
43	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/i18n/tr.ts"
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
8	  sending: 'Gönderiliyor',
9	  completed: 'Tamamlandı',
10	  completed_with_failures: 'Hatalarla tamamlandı',
11	}
12	
13	export const channelLabels: Record<string, string> = { sms: 'SMS', email: 'E-posta' }
14	
15	/** Why a message failed (D12, R20e). */
16	export const failureLabels: Record<string, string> = {
17	  rejected: 'Sağlayıcı reddetti',
18	  exhausted: 'Denemeler tükendi',
19	  outcome_unknown: 'Belirsiz: sağlayıcıdan sonuç alınamadı',
20	  render_limit: 'Kişiselleştirmeyle karakter sınırı aşıldı',
21	  payload_mismatch: 'İçerik uyuşmazlığı (sistem hatası)',
22	}
23	
24	export const providerLabels: Record<string, string> = { mock: 'Mock LLM', claude: 'Claude' }
25	
26	export const languageLabels: Record<string, string> = { tr: 'Türkçe', en: 'İngilizce' }
27	
28	export const excludedLabels: Record<string, string> = {
29	  no_consent: 'İzin yok',
30	  invalid_contact: 'İletişim bilgisi geçersiz',
31	  duplicate_address: 'Aynı adres başka bir kişide',
32	}
33	
34	const countLabels: Record<string, string> = {
35	  cart_add_count: 'sepete ekleme',
36	  purchase_count: 'satın alma',
37	}
38	
39	function countText(op: string, value: number): string {
40	  if ((op === 'eq' || op === 'lte') && value === 0) return 'yok'
41	  if (op === 'gte') return `en az ${value}`
42	  if (op === 'lte') return `en fazla ${value}`
43	  return `tam ${value}`
44	}
45	
46	/** One Turkish line for a validated condition. */
47	export function conditionText(c: Condition, cities: City[]): string {
48	  if (c.field === 'city') {
49	    const names = (c.values ?? []).map((code) => cities.find((x) => x.code === code)?.display ?? code)
50	    return c.op === 'not_in' ? `Şehir: ${names.join(', ')} dışında` : `Şehir: ${names.join(', ')}`
51	  }
52	  if (c.field === 'language') {
53	    return `Dil: ${(c.values ?? []).map((v) => languageLabels[v] ?? v).join(', ')}`
54	  }
55	  const label = countLabels[c.field] ?? c.field
56	  return `Son ${c.window_days ?? 0} günde ${label}: ${countText(c.op, c.value ?? 0)}`
57	}
58	
59	/** Turkish text of an audience warning (R2c, R3e). */
60	export function warningText(w: Warning): string {
61	  const p = w.params ?? {}
62	  if (w.code === 'UNMAPPED_CRITERIA') {
63	    const items = Array.isArray(p.items) ? (p.items as unknown[]).map(String) : []
64	    return `Brief'teki şu ölçütler kurala çevrilemedi; kitle bunlar olmadan hesaplandı: ${items.join(', ')}`
65	  }
66	  if (w.code === 'BROAD_AUDIENCE') {
67	    return `Kural çok geniş: ${String(p.matched)} / ${String(p.total)} kişi eşleşiyor.`
68	  }
69	  return w.code
70	}
71	
72	/** The channels a brief's hint asks for, or null when it names none. */
73	export function hintChannels(hint: Rule['channel_hint']): ChannelName[] | null {
74	  if (hint === 'sms') return ['sms']
75	  if (hint === 'email') return ['email']
76	  if (hint === 'both') return ['sms', 'email']
77	  return null
78	}
79	
80	export const fieldLabels: Record<string, string> = { sms_text: 'SMS', email_subject: 'Konu', email_body: 'Gövde' }
81	
82	/** Turkish text of a content warning (R12, R9e); values stay as written. */
83	export function contentWarningText(w: Warning): string {
84	  const p = w.params ?? {}
85	  const where = fieldLabels[String(p.field)] ?? channelLabels[String(p.channel)] ?? ''
86	  const value = String(p.value ?? '')
87	  switch (w.code) {
88	    case 'PERCENT_NOT_IN_BRIEF':
89	      return `${where}: brief'te olmayan bir oran var: ${value}`
90	    case 'AMOUNT_NOT_IN_BRIEF':
91	      return `${where}: brief'te olmayan bir tutar var: ${value}`
92	    case 'URL_NOT_IN_BRIEF':
93	      return `${where}: brief'te olmayan bir bağlantı var: ${value}`
94	    case 'COUPON_NOT_IN_BRIEF':
95	      return `${where}: brief'te olmayan bir kupon kodu var: ${value}`
96	    case 'DATE_NOT_IN_BRIEF':
97	      return `${where}: brief'te olmayan bir tarih var: ${value}`
98	    case 'DEADLINE_NOT_IN_BRIEF':
99	      return `${where}: brief'te olmayan bir son gün ifadesi var: ${value}`
100	    case 'OFFER_MISSING':
101	      return `${where}: brief'teki teklif (${value}) bu kanalın metninde yok`
102	    case 'UNSUBSCRIBE_TEXT':
103	      return `${where}: abonelikten çıkma satırını sistem ekler; metindeki ifade: ${value}`
104	  }
105	  return w.code
106	}
107	
108	/** Why a streamed draft the person saw was thrown away (R7c), by the
109	 * attempt's outcome: a stream that broke off or ran out of time was cut,
110	 * not invalid. */
111	export function discardText(n: number, reason: string): string {
112	  if (reason === 'retryable_error' || reason === 'timeout') return `${n}. taslak yarıda kesildi ve atıldı; model yeniden yazıyor.`
113	  return `${n}. taslak geçersizdi ve atıldı; model yeniden yazıyor.`
114	}
115	
116	// The AI log of a campaign (R32d).
117	export const llmStepLabels: Record<string, string> = { segment: 'Kitle', content: 'İçerik' }
118	export const llmKindLabels: Record<string, string> = { initial: 'ilk deneme', retry: 'tekrar', repair: 'onarım' }
119	export const llmOutcomeLabels: Record<string, string> = {
120	  valid: 'Geçerli',
121	  invalid: 'Geçersiz: doğrulamadan geçmedi',
122	  uninterpretable: 'Yorumlanamadı',
123	  refusal: 'Model reddetti',
124	  max_tokens: 'Yarım kaldı (uzunluk sınırı)',
125	  retryable_error: 'Geçici hata',
126	  timeout: 'Zaman aşımı',
127	  rejected: 'İstek reddedildi',
128	  canceled: 'İptal edildi',
129	}
130	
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
 "pattern": "VERSION_CONFLICT",
 "path": "~/Desktop/case_study_claude/web/src",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
web/src/__tests__/content-stream.spec.ts:185:    s.send('error', { code: 'VERSION_CONFLICT', message: 'x', params: { current_version: 3 } })
web/src/__tests__/ui-gaps.spec.ts:163:    const { w, sent } = await campaign({ [`PATCH /api/campaigns/${id}`]: [ok(smsOnly), failure(409, 'VERSION_CONFLICT')] })
web/src/components/SegmentPanel.vue:33:const retryable = new Set(['LLM_OUTPUT_INVALID', 'LLM_UNAVAILABLE', 'LLM_TIMEOUT', 'GENERATION_IN_PROGRESS', 'VERSION_CONFLICT', 'NETWORK', 'UNAVAILABLE', 'INTERNAL'])
web/src/components/SegmentPanel.vue:96:  if (error.value?.code === 'VERSION_CONFLICT' && store.detail) {
web/src/i18n/errors.ts:28:  VERSION_CONFLICT: 'Kampanya siz bakarken değişti. Güncel hâlini yükleyip tekrar deneyin.',
web/src/stores/campaign.ts:37:// version comes back as VERSION_CONFLICT instead of overwriting (S7).
web/src/stores/campaign.ts:182:    if (failed === 'VERSION_CONFLICT' || (detail.value?.content?.id ?? null) !== before) {
web/src/views/CampaignView.vue:109:        :retry="saveError?.code === 'VERSION_CONFLICT'"
```

### Araç çağrısı: Grep

```
{
 "pattern": "func .*[Rr]eadiness|Blockers|blockers",
 "path": "~/Desktop/case_study_claude/backend/internal/campaign",
 "output_mode": "content",
 "-n": true,
 "glob": "!*_test.go"
}
```

#### Araç sonucu

```
backend/internal/campaign/approve.go:37:	Blockers []Blocker      `json:"blockers"`
backend/internal/campaign/approve.go:102:func (s *Service) readiness(ctx context.Context, q Query, c Campaign, seg *SegmentVersion, cv *ContentVersion, env content.Env) (*Readiness, error) {
backend/internal/campaign/approve.go:103:	r := &Readiness{Blockers: []Blocker{}, Warnings: []ReadyWarning{}}
backend/internal/campaign/approve.go:105:		r.Blockers = append(r.Blockers, Blocker{Code: apperr.GenerationInProgress})
backend/internal/campaign/approve.go:108:		r.Blockers = append(r.Blockers, Blocker{Code: apperr.SegmentRequired})
backend/internal/campaign/approve.go:119:			r.Blockers = append(r.Blockers, Blocker{Code: apperr.AudienceEmpty})
backend/internal/campaign/approve.go:126:		r.Blockers = append(r.Blockers, Blocker{Code: apperr.ContentRequired})
backend/internal/campaign/approve.go:137:				r.Blockers = append(r.Blockers, Blocker{Code: apperr.ContentInvalid, Errors: fields})
backend/internal/campaign/approve.go:144:	r.Ready = len(r.Blockers) == 0
backend/internal/campaign/approve.go:195:		return Detail{}, r.Blockers[0].err()
```

### Araç çağrısı: Grep

```
{
 "pattern": "console\\.",
 "path": "~/Desktop/case_study_claude/web/src",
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
 "pattern": "\\| S7 \\||\\| S1 \\|",
 "path": "~/Desktop/case_study_claude/docs/architecture.md",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
643:| S1 | "Gönder" çift tıklanır ya da istek ağda tekrarlanır (aynı `Idempotency-Key`) | Çift | İkinci istek ilkinin commit'ini bekler, aynı 202'yi döner (D13) | Tek gönderim |
649:| S7 | İki sekmede aynı içerik düzenlenir | Bir düzenleme sessizce ezilir | `If-Match`: eski sürümle kayıt 409 alır (D13) | Ezilme olmaz |
```

### Araç çağrısı: Grep

```
{
 "pattern": "llmOutcomeLabels|retryable_error",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "files_with_matches"
}
```

#### Araç sonucu

```
Found 2 files
backend/internal/llm/runner.go
backend/internal/migrations/00003_campaigns_and_queue.sql
```

### Araç çağrısı: Glob

```
{
 "pattern": "web/src/components/AudienceCounts.vue",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
web/src/components/AudienceCounts.vue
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
5	// How many people a channel reaches and why the others are excluded (R4a).
6	defineProps<{ counts: Counts; channels: ChannelName[] }>()
7	const reasons = ['no_consent', 'invalid_contact', 'duplicate_address'] as const
8	</script>
9	
10	<template>
11	  <div class="counts">
12	    <p class="matched">
13	      Kurala uyan: <strong>{{ counts.matched }}</strong> kişi (toplam {{ counts.total_users }})
14	    </p>
15	    <div
16	      v-for="ch in channels"
17	      :key="ch"
18	      class="channel"
19	      :data-test="`reach-${ch}`"
20	    >
21	      <h4>{{ channelLabels[ch] }}: {{ counts[ch].reachable }} kişiye gidecek</h4>
22	      <ul>
23	        <li
24	          v-for="r in reasons"
25	          :key="r"
26	        >
27	          {{ excludedLabels[r] }}: {{ counts[ch].excluded[r] }}
28	        </li>
29	      </ul>
30	    </div>
31	  </div>
32	</template>
33	
34	<style scoped>
35	.counts {
36	  display: grid;
37	  gap: 0.6rem;
38	}
39	.matched {
40	  margin: 0;
41	}
42	.channel h4 {
43	  margin: 0 0 0.2rem;
44	}
45	.channel ul {
46	  margin: 0;
47	  padding-left: 1.2rem;
48	  color: #52606d;
49	  font-size: 0.9rem;
50	}
51	</style>
52	
```

### Araç çağrısı: Grep

```
{
 "pattern": "^#+ D13|^#+ D10",
 "path": "~/Desktop/case_study_claude/DECISIONS.md",
 "output_mode": "content",
 "-n": true,
 "-A": 30
}
```

#### Araç sonucu

```
386:## D10 — Uygulama içi yetki kapsamı
387-
388-- **Bağlam:** "Kullanıcı izinleri" alıcıların kanal izni olarak yorumlandı; uygulama girişi MVP dışı (Y1). Yine de yerel servis kötüye kullanılmamalı (R36).
389-- **Seçenekler:**
390-  - (a) giriş yok + localhost sınırı + CSRF ve DNS rebinding koruması;
391-  - (b) statik API token;
392-  - (c) roller ve dört göz onayı olan giriş (R60);
393-  - (d) OIDC.
394-- **Karar:** (a).
395-  - Bir middleware sabit bir aktör (`demo-operator`) ekler ve onaylara yazar; R60 için kanca burasıdır.
396-  - Portlar yalnızca `127.0.0.1`'e açılır, SPA aynı origin'de, CORS izin listesiyle. Hangi portun açıldığı, ağ ayrımı ve veritabanı rolleri D16'da.
397-  - Kimlik doğrulama olmadığı için herhangi bir web sayfası localhost'a POST atabilir (drive-by CSRF). Bu yüzden veri değiştiren her istek `application/json` ve `Idempotency-Key` başlığını zorunlu tutar. Bu, CORS ön kontrolünü (preflight) zorlar; yabancı origin'ler reddedilir. Kayıtlı yanıtın tekrarı yalnızca oluşturma, onay ve gönderde yapılır (D13).
398-  - Host başlığı izin listesi DNS rebinding'i engeller.
399-- **Gerekçe:** Yerel demoda güvenlik kazandırmayan karmaşıklıktan kaçınılır; gerçek bir saldırı yolu (CSRF) yine de kapanır.
400-  - (b) frontend'e gömülmek zorunda olduğu için sahte güvenlik.
401-  - (c) bonus olarak kalır (R60).
402-  - (d) bu kapsam için gereksiz.
403-- **Bedel:** Gerçek hesap verebilirlik yok; dışa açık bir ortamda bu hâliyle kullanılamaz. README'de açıkça yazılır.
404-- **Revizyon (2026-11-29, bağımsız inceleme):** `Idempotency-Key` D10'da tüm veri değiştiren isteklerde, D13'te yalnızca üç istekte zorunluydu; iki karar aynı tanıma bağlandı (B11).
405-- **Revizyon (2026-11-30, Faz 4):** CSRF korumasına `Origin` ve `Sec-Fetch-Site` eklendi. Veri değiştiren bir istekte `Origin` varsa isteğin kendi origin'iyle, port dahil, aynı olmalı; `Sec-Fetch-Site` varsa `same-origin` (ya da `none`) olmalı.
406-  - nginx `Host`'u portuyla iletir (`$http_host`); aksi hâlde başka bir porttaki yerel bir uygulama da istek atabilirdi.
407-  - Host izin listesi ad düzeyindedir (port hariç): `localhost`, `127.0.0.1`, `::1`.
408-  - Alternatif: yalnızca ad düzeyinde `Origin` kontrolü. Aynı makinedeki başka porttan gelen istekleri ayıramazdı.
409-- **İlgili:** R36, R60, Y1.
410-- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).
411-
412-## D11 — Seed'deki kullanıcı alanları
413-
414-- **Bağlam:**
415-  - Birkaç bin sahte kullanıcı gerekiyor; seed deterministik ve idempotent olmalı.
416-  - Örnek brief, projenin hangi gün açıldığından bağımsız olarak sonuç vermeli.
--
467:## D13 — Tekrarlanan istekler ve eşzamanlı düzenleme
468-
469-- **Bağlam:**
470-  - Ağ tekrarları ve çift tıklama tek bir etki üretmeli.
471-  - İki sekmeden yapılan düzenlemeler birbirini sessizce ezmemeli.
472-  - Aynı anda tek üretim olmalı (R33).
473-- **Seçenekler:**
474-  - (a) DB'de idempotency kaydı + CAS + `If-Match` + üretim kirası;
475-  - (b) bellek içi mutex;
476-  - (c) Redis SETNX;
477-  - (d) son yazan kazanır.
478-- **Karar:** (a).
479-  - **Idempotency kaydı:**
480-    - `Idempotency-Key` veri değiştiren her istekte zorunludur; CSRF koruması da buna dayanır (D10). Kayıtlı yanıtın tekrarı yalnızca oluşturma, onay ve gönderde yapılır. Düzenlemelerde tekrarlanan istek eski `If-Match` ile gelir ve 409 alır; ikinci bir etki oluşmaz.
481-    - (kapsam, anahtar) birincil anahtarlı satır, istek özeti ve yanıtla birlikte, etkiyle aynı transaction'da yazılır.
482-    - Aynı anahtarla eşzamanlı gelen ikinci istek, ilki commit edene kadar bekler ve onun yanıtını tekrarlar; ilki geri alındıysa kendisi devam eder.
483-    - Aynı anahtar, farklı gövde → 422.
484-  - **Geçişler** her durumda CAS ile yapılır: 20 paralel gönder → bir 202, on dokuz 409.
485-  - **Düzenleme ve onay:**
486-    - Segment ve içerik düzenlemeleri değişmez sürüm oluşturur; brief ve kanal seti kampanya satırındadır. Hepsi `If-Match: <kampanya sürümü>` ister ve `campaigns.version`'ı artırır (D8).
487-    - LLM üretim istekleri (`POST …/segment`, `POST …/content`) de birer değişikliktir ve `If-Match` taşır. Sürüm, üretim kirası alınırken ve sonuç yazılırken kontrol edilir; arada değişiklik olduysa sonuç atılır ve 409 döner.
488-    - Segment koşullarının değerleri `PUT /api/campaigns/{id}/segment` ile düzeltilir; sonuç aynı doğrulayıcılardan geçer (R5c).
489-    - Onay ve gönder, kullanıcının gördüğü kampanya sürümünü taşır ve CAS bu sürümle yapılır. B sekmesinde düzenleme ya da yeniden onay yapılmışsa A sekmesinin eski onay ya da gönder isteği 409 alır (S5, S6).
490-    - Gönderde kitle oluşturma 0 satır üretirse transaction geri alınır ve 409 döner (R4e).
491-  - **Üretim:** Kira doluysa ikinci üretim isteği 409 alır.
492-  - **Arayüz:** Butonlar istek süresince pasif kalır.
493-- **Gerekçe:** Etkiyle anahtar kaydı arasında çökme olsa da anlam kesin kalır.
494-  - (b) birden çok API örneğinde çalışmaz.
495-  - (c) DB etkisiyle atomik değil.
496-  - (d) veri kaybettirir.
497-- **Bedel:** İstek başına bir satır ve 24 saatlik temizlik. Tek kampanya sürümü kullanıldığı için farklı bölümlerdeki eşzamanlı düzenlemeler de çakışır; bu bilinçli, çünkü onay tutarlı bir bütünü kilitler. Uzun bir üretimin sonucu, arada yapılan bir düzenleme yüzünden atılabilir; o çağrının LLM maliyeti boşa gider.
```

### Araç çağrısı: Grep

```
{
 "pattern": "t\\.Skip|>=|<=|time\\.Sleep",
 "path": "~/Desktop/case_study_claude/backend/internal/segment/segment_test.go",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
169:		t.Errorf("count took %v (R4d: <= 1 s)", took)
```

### Araç çağrısı: Grep

```
{
 "pattern": "\\.skip|\\.only|it\\.todo|xit\\(|describe\\.skip",
 "path": "~/Desktop/case_study_claude/web/src/__tests__",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
web/src/__tests__/send-flow.spec.ts:338:      expect(r.pending + r.inFlight + r.retry + r.sent + r.failed + r.skipped).toBe(r.total)
web/src/__tests__/send-flow.spec.ts:341:    const counts = (r: (typeof rows)[number]) => [r.total, r.pending, r.inFlight, r.retry, r.sent, r.failed, r.skipped]
```

### Araç çağrısı: Grep

```
{
 "pattern": "content\\.value\\s*=|idleRun|\\$reset|store\\.content\\s*=",
 "path": "~/Desktop/case_study_claude/web/src",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
web/src/stores/campaign.ts:113:  const idleRun = (): ContentRun => ({ status: 'idle', attempt: 0, draft: emptyTexts(), discarded: [], error: null })
web/src/stores/campaign.ts:114:  const content = ref<ContentRun>(idleRun())
web/src/stores/campaign.ts:123:    content.value = { status: 'waiting', attempt: 1, draft: emptyTexts(), discarded: [], error: null }
web/src/stores/campaign.ts:183:      content.value = idleRun()
```

### Araç çağrısı: Glob

```
{
 "pattern": "web/src/router/*",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
web/src/router/index.ts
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
 "pattern": "interface Counts|duplicate_address|total_users|shared_address",
 "path": "~/Desktop/case_study_claude/web/src",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
web/src/__tests__/content-stream.spec.ts:31:    total_users: 5000,
web/src/__tests__/content-stream.spec.ts:33:    sms: { reachable: 192, excluded: { no_consent: 90, invalid_contact: 8, duplicate_address: 1 } },
web/src/__tests__/content-stream.spec.ts:34:    email: { reachable: 215, excluded: { no_consent: 68, invalid_contact: 7, duplicate_address: 1 } },
web/src/__tests__/segment-generate.spec.ts:153:    total_users: 5000,
web/src/__tests__/segment-generate.spec.ts:155:    sms: { reachable: 192, excluded: { no_consent: 90, invalid_contact: 8, duplicate_address: 1 } },
web/src/__tests__/segment-generate.spec.ts:156:    email: { reachable: 215, excluded: { no_consent: 68, invalid_contact: 7, duplicate_address: 1 } },
web/src/__tests__/send-flow.spec.ts:23:  total_users: 5000,
web/src/__tests__/send-flow.spec.ts:25:  sms: { reachable: 1607, excluded: { no_consent: 700, invalid_contact: 90, duplicate_address: 8 } },
web/src/__tests__/send-flow.spec.ts:26:  email: { reachable: 1788, excluded: { no_consent: 560, invalid_contact: 50, duplicate_address: 7 } },
web/src/__tests__/ui-gaps.spec.ts:119:    sms: { reachable: 192, excluded: { no_consent: 70, invalid_contact: 30, shared_address: 8 } },
web/src/__tests__/ui-gaps.spec.ts:120:    email: { reachable: 215, excluded: { no_consent: 60, invalid_contact: 20, shared_address: 5 } },
web/src/api/types.ts:28:  duplicate_address: number
web/src/api/types.ts:36:export interface Counts {
web/src/api/types.ts:38:  total_users: number
web/src/components/AudienceCounts.vue:7:const reasons = ['no_consent', 'invalid_contact', 'duplicate_address'] as const
web/src/components/AudienceCounts.vue:13:      Kurala uyan: <strong>{{ counts.matched }}</strong> kişi (toplam {{ counts.total_users }})
web/src/i18n/tr.ts:31:  duplicate_address: 'Aynı adres başka bir kişide',
```

### Araç çağrısı: Grep

```
{
 "pattern": "50 değer|≤ 50|en fazla 50|maxItems|OUT_OF_RANGE",
 "path": "~/Desktop/case_study_claude/docs",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
docs/api.md:187:- Sınırlar: en fazla 20 koşul, her alan bir kez; koşulsuz kural ve `gte 0` gibi her zaman doğru koşul reddedilir (R3d). Bir değer listesi en fazla 50 değer alır; uzunluk gönderildiği hâliyle, tekrarlar katlanmadan önce sayılır (R3c; aşarsa `OUT_OF_RANGE`, `/conditions/{i}/values`, `{max, length}`).
docs/api.md:285:- `note` NFC'den sonra en fazla 500 kod noktasıdır; aşarsa 422 `VALIDATION_FAILED` (`errors[]`: `/note`, `OUT_OF_RANGE`). `acks` en fazla 500 kimlik alır, her biri en fazla 200 karakter.
docs/api.md:420:| `OUT_OF_RANGE` | Aralık dışı değer |
docs/requirements.md:33:[Omitted long matching line]
docs/requirements.md:54:[Omitted long matching line]
docs/requirements.md:429:| **R3** | kısmi | (a) TestInvalidRulesAreRejectedWithPaths; (b) TestCompiledSQLHoldsNoValues, TestInjectionValueStaysLiteral, api-smoke; (d), (e), (f) testli. (c)'nin ≤50 değer sınırı testsiz. |
```

### Araç çağrısı: Grep

```
{
 "pattern": "maxIssues|len\\(issues\\)|issues\\[:|Issues\\[:",
 "path": "~/Desktop/case_study_claude/backend/internal/llm",
 "output_mode": "content",
 "-n": true,
 "glob": "!*_test.go"
}
```

#### Araç sonucu

```
No matches found
```

### Araç çağrısı: Grep

```
{
 "pattern": "func .*[Rr]epair|Issues",
 "path": "~/Desktop/case_study_claude/backend/internal/llm/runner.go",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
116:	Issues         []jsonx.Issue
119:// Verdict is the validator's answer. Issues mean invalid (a repair follows);
123:	Issues []jsonx.Issue
151:	Issues          []jsonx.Issue
189:	Issues          []jsonx.Issue // the last attempt's issues (output_invalid)
297:				f.Issues = a.Issues
313:			repair = &Repair{Round: repairs, PreviousOutput: ans.text, Issues: a.Issues}
```

### Araç çağrısı: Grep

```
{
 "pattern": "PreviousOutput|r\\.Issues|repair\\.Issues|range .*Issues",
 "path": "~/Desktop/case_study_claude/backend/internal/llm",
 "output_mode": "content",
 "-n": true,
 "glob": "!*_test.go",
 "-C": 3
}
```

#### Araç sonucu

```
backend/internal/llm/runner.go-112-// the validator found, with JSON pointers (R25a).
backend/internal/llm/runner.go-113-type Repair struct {
backend/internal/llm/runner.go-114-	Round          int
backend/internal/llm/runner.go:115:	PreviousOutput string
backend/internal/llm/runner.go-116-	Issues         []jsonx.Issue
backend/internal/llm/runner.go-117-}
backend/internal/llm/runner.go-118-
--
backend/internal/llm/runner.go-310-				return fail(FailOutputInvalid)
backend/internal/llm/runner.go-311-			}
backend/internal/llm/runner.go-312-			repairs++
backend/internal/llm/runner.go:313:			repair = &Repair{Round: repairs, PreviousOutput: ans.text, Issues: a.Issues}
backend/internal/llm/runner.go-314-			kind, waited = KindRepair, 0
backend/internal/llm/runner.go-315-		case OutcomeRefusal:
backend/internal/llm/runner.go-316-			return fail(FailRefused)
```

### Araç çağrısı: Grep

```
{
 "pattern": "\\.Issues",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content",
 "-n": true,
 "glob": "!*_test.go"
}
```

#### Araç sonucu

```
backend/internal/api/content.go:76:	fields := campaign.Fields(a.Issues)
backend/internal/campaign/content.go:368:				e.Repair = &repairInput{Round: r.Round, PreviousOutput: r.PreviousOutput, Errors: r.Issues}
backend/internal/campaign/generate.go:153:			With("attempts", f.Attempts).WithFields(Fields(f.Issues))
backend/internal/campaign/generate.go:211:				e.Repair = &repairInput{Round: r.Round, PreviousOutput: r.PreviousOutput, Errors: r.Issues}
backend/internal/campaign/repo.go:295:	if len(a.Issues) > 0 {
backend/internal/campaign/repo.go:296:		clean := make([]map[string]any, len(a.Issues))
backend/internal/campaign/repo.go:297:		for i, is := range a.Issues {
backend/internal/llm/runner.go:297:				f.Issues = a.Issues
backend/internal/llm/runner.go:313:			repair = &Repair{Round: repairs, PreviousOutput: ans.text, Issues: a.Issues}
backend/internal/llm/stream.go:264:		a.Issues = []jsonx.Issue{{Code: CodeTruncated, Params: map[string]any{"max_tokens": step.MaxTokens}}}
backend/internal/llm/stream.go:268:		case len(v.Issues) > 0:
backend/internal/llm/stream.go:269:			a.Outcome, a.Issues = OutcomeInvalid, v.Issues
backend/internal/llm/stream.go:277:		a.Issues = []jsonx.Issue{{Code: jsonx.CodeSchemaViolation, Params: map[string]any{"stop_reason": a.StopReason}}}
```

### Araç çağrısı: Grep

```
{
 "pattern": "^func Fields",
 "path": "~/Desktop/case_study_claude/backend/internal/campaign",
 "output_mode": "content",
 "-n": true,
 "-A": 20
}
```

#### Araç sonucu

```
backend/internal/campaign/service.go:286:func Fields(issues []jsonx.Issue) []apperr.Field {
backend/internal/campaign/service.go-287-	out := make([]apperr.Field, len(issues))
backend/internal/campaign/service.go-288-	for i, is := range issues {
backend/internal/campaign/service.go-289-		out[i] = apperr.Field{Path: is.Path, Code: is.Code, Params: publicParams(is.Params)}
backend/internal/campaign/service.go-290-	}
backend/internal/campaign/service.go-291-	return out
backend/internal/campaign/service.go-292-}
backend/internal/campaign/service.go-293-
backend/internal/campaign/service.go-294-// publicParams leaves out the free-text "detail" of a parser or schema
backend/internal/campaign/service.go-295-// checker: it can quote the model's output without bound (R7c). The repair
backend/internal/campaign/service.go-296-// prompt and llm_calls keep it.
backend/internal/campaign/service.go-297-func publicParams(p map[string]any) map[string]any {
backend/internal/campaign/service.go-298-	if _, ok := p["detail"]; !ok {
backend/internal/campaign/service.go-299-		return p
backend/internal/campaign/service.go-300-	}
backend/internal/campaign/service.go-301-	out := make(map[string]any, len(p))
backend/internal/campaign/service.go-302-	for k, v := range p {
backend/internal/campaign/service.go-303-		if k != "detail" {
backend/internal/campaign/service.go-304-			out[k] = v
backend/internal/campaign/service.go-305-		}
backend/internal/campaign/service.go-306-	}
```

### Araç çağrısı: Grep

```
{
 "pattern": "func \\(s \\*Service\\) PutSegment|validator\\.Parse|\\.Parse\\(",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content",
 "-n": true,
 "glob": "!*_test.go"
}
```

#### Araç sonucu

```
backend/internal/campaign/generate.go:216:			rule, issues := v.Parse([]byte(out))
backend/internal/campaign/service.go:214:func (s *Service) PutSegment(ctx context.Context, id string, version int, body []byte) (Detail, error) {
backend/internal/campaign/service.go:226:	rule, issues := v.Parse(doc)
backend/internal/campaign/service.go:412:	u, err := url.Parse(v)
backend/internal/testdb/testdb.go:335:	u, err := url.Parse(raw)
backend/internal/testkit/full.go:226:			u, _ := url.Parse(mock.URL)
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/service.go",
 "offset": 195,
 "limit": 60
}
```

#### Araç sonucu

```
195		}
196		if len(changes) == 0 {
197			return Detail{}, apperr.New(apperr.ValidationFailed, "nothing to change")
198		}
199		var d Detail
200		err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
201			if _, err := edit(ctx, tx, id, version, changes); err != nil {
202				return err
203			}
204			var err error
205			d, err = s.detail(ctx, tx, id)
206			return err
207		})
208		return d, err
209	}
210	
211	// PutSegment stores a rule written or corrected by a person (R5c, Y7). It
212	// goes through the same validator as LLM output; the result is a new,
213	// immutable version with fresh counts.
214	func (s *Service) PutSegment(ctx context.Context, id string, version int, body []byte) (Detail, error) {
215		if !ids.Valid(id) {
216			return Detail{}, notFound()
217		}
218		doc, err := segmentDocument(body)
219		if err != nil {
220			return Detail{}, err
221		}
222		v, err := s.catalog.Validator(ctx)
223		if err != nil {
224			return Detail{}, err
225		}
226		rule, issues := v.Parse(doc)
227		if len(issues) > 0 {
228			return Detail{}, apperr.New(apperr.SegmentInvalid, "the segment rule is invalid").WithFields(Fields(issues))
229		}
230		var d Detail
231		err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
232			sv := SegmentVersion{ID: ids.New(), Source: "human", Rule: rule}
233			if _, err := edit(ctx, tx, id, version, []assign{setSegmentVersion(sv.ID)}); err != nil {
234				return err
235			}
236			counts, err := segment.Count(ctx, tx, rule)
237			if err != nil {
238				return err
239			}
240			sv.Counts, sv.Warnings = counts, segment.Warnings(rule, counts)
241			if err := insertSegmentVersion(ctx, tx, id, &sv); err != nil {
242				return err
243			}
244			d, err = s.detail(ctx, tx, id)
245			return err
246		})
247		return d, err
248	}
249	
250	// segmentDocument turns the body of PUT /segment ({conditions, unmapped?,
251	// channel_hint?}) into a segment.v1 document with status ok.
252	func segmentDocument(body []byte) ([]byte, error) {
253		var in struct {
254			Conditions  json.RawMessage `json:"conditions"`
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/service.go",
 "offset": 252,
 "limit": 35
}
```

#### Araç sonucu

```
252	func segmentDocument(body []byte) ([]byte, error) {
253		var in struct {
254			Conditions  json.RawMessage `json:"conditions"`
255			Unmapped    json.RawMessage `json:"unmapped"`
256			ChannelHint json.RawMessage `json:"channel_hint"`
257		}
258		dec := json.NewDecoder(bytes.NewReader(body))
259		dec.DisallowUnknownFields()
260		if err := dec.Decode(&in); err != nil {
261			return nil, apperr.New(apperr.ValidationFailed, "invalid segment body").
262				WithFields([]apperr.Field{{Path: "", Code: jsonx.CodeUnknownField, Params: map[string]any{"detail": err.Error()}}})
263		}
264		if len(in.Conditions) == 0 {
265			return nil, apperr.New(apperr.SegmentInvalid, "conditions are required").
266				WithFields([]apperr.Field{{Path: "/conditions", Code: jsonx.CodeMissingField}})
267		}
268		if len(in.Unmapped) == 0 {
269			in.Unmapped = json.RawMessage(`[]`)
270		}
271		if len(in.ChannelHint) == 0 {
272			in.ChannelHint = json.RawMessage(`"none"`)
273		}
274		var b bytes.Buffer
275		b.WriteString(`{"status":"ok","reason":"","conditions":`)
276		b.Write(in.Conditions)
277		b.WriteString(`,"unmapped":`)
278		b.Write(in.Unmapped)
279		b.WriteString(`,"channel_hint":`)
280		b.Write(in.ChannelHint)
281		b.WriteString(`}`)
282		return b.Bytes(), nil
283	}
284	
285	// Fields converts validation issues into API field errors.
286	func Fields(issues []jsonx.Issue) []apperr.Field {
```

### Araç çağrısı: Grep

```
{
 "pattern": "data-test=\"approve\"|content:|readiness",
 "path": "~/Desktop/case_study_claude/web/src/__tests__/send-flow.spec.ts",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
44:  content: {
47:    content: { sms_text: '{{first_name}}, %10 indirim!', email_subject: 'Yeni sezon', email_body: 'Merhaba {{first_name}},' },
61:const draft = (readiness: unknown) => ({ ...base, status: 'draft', readiness })
65:  readiness: null,
157:    const button = () => w.find('[data-test="approve"]')
178:    expect(w.find('[data-test="approve"]').attributes('disabled')).toBeDefined()
186:    await w.find('[data-test="approve"]').trigger('click')
189:    await w.find('[data-test="approve"]').trigger('click')
202:    const button = () => w.find('[data-test="approve"]')
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/__tests__/send-flow.spec.ts",
 "offset": 140,
 "limit": 80
}
```

#### Araç sonucu

```
140	    sms: { total: 1607, pending: 700, in_flight: 60, retry: 20, sent: 810, failed: 2, skipped: 15, sent_per_s: 82.4, requests_per_s: 90, attempts: 905, throttled: 26 },
141	    email: { total: 1788, pending: 800, in_flight: 60, retry: 20, sent: 890, failed: 3, skipped: 15, sent_per_s: 81.6, requests_per_s: 89.8, attempts: 990, throttled: 31 },
142	  },
143	  failure_reasons: { exhausted: 4, rejected: 1 },
144	  skip_reasons: { no_consent: 30 },
145	  progress: 0.51,
146	  as_of: '2026-11-30T10:01:20Z',
147	  ...over,
148	})
149	
150	describe('approval', () => {
151	  // R12c, R13g: every warning is ticked one by one and a reason is written
152	  // before "Onayla" works; the request carries the acks, the note and the
153	  // version the person saw.
154	  it('needs every warning accepted and a reason', async () => {
155	    const sent = stub([draft({ ready: true, blockers: [], warnings })], [[200, approved]])
156	    const w = await render()
157	    const button = () => w.find('[data-test="approve"]')
158	    expect(button().attributes('disabled')).toBeDefined()
159	    await w.find('[data-test="ack-BROAD_AUDIENCE"]').setValue(true)
160	    await w.find('[data-test="ack-PERCENT_NOT_IN_BRIEF"]').setValue(true)
161	    expect(button().attributes('disabled')).toBeDefined()
162	    await w.find('[data-test="approval-note"]').setValue('Geniş kitle ve oran bilerek seçildi.')
163	    expect(button().attributes('disabled')).toBeUndefined()
164	    await button().trigger('click')
165	    await flushPromises()
166	    const post = sent.find((r) => r.method === 'POST')
167	    expect(post?.url).toBe(`/api/campaigns/${id}/approve`)
168	    expect(post?.ifMatch).toBe('"3"')
169	    expect(post?.body).toEqual({ acks: warnings.map((x) => x.id), note: 'Geniş kitle ve oran bilerek seçildi.' })
170	    expect(w.find('[data-test="approved"]').exists()).toBe(true)
171	  })
172	
173	  // R4e, R13a: a blocker is explained in Turkish and approval stays off.
174	  it('explains what blocks approval', async () => {
175	    stub([draft({ ready: false, blockers: [{ code: 'AUDIENCE_EMPTY' }], warnings: [] })])
176	    const w = await render()
177	    expect(w.find('[data-test="blockers"]').text()).toContain('Ulaşılabilecek kimse yok')
178	    expect(w.find('[data-test="approve"]').attributes('disabled')).toBeDefined()
179	  })
180	
181	  // R39b, D13: after a lost answer the retry sends the same key, so the
182	  // server can repeat its first answer instead of acting twice.
183	  it('retries with the same Idempotency-Key', async () => {
184	    const sent = stub([draft({ ready: true, blockers: [], warnings: [] })], ['network', [200, approved]])
185	    const w = await render()
186	    await w.find('[data-test="approve"]').trigger('click')
187	    await flushPromises()
188	    expect(w.find('[data-test="approval"]').text()).toContain('Sunucuya ulaşılamadı')
189	    await w.find('[data-test="approve"]').trigger('click')
190	    await flushPromises()
191	    const keys = sent.filter((r) => r.method === 'POST').map((r) => r.key)
192	    expect(keys.length).toBe(2)
193	    expect(keys[0]).toBeTruthy()
194	    expect(keys[1]).toBe(keys[0])
195	  })
196	
197	  // Y4: the reason is counted in code points like every text, so 500 emoji
198	  // fit; the browser's maxlength, which counts UTF-16 units, is not used.
199	  it('counts the reason in code points', async () => {
200	    stub([draft({ ready: true, blockers: [], warnings })])
201	    const w = await render()
202	    const button = () => w.find('[data-test="approve"]')
203	    await w.find('[data-test="ack-BROAD_AUDIENCE"]').setValue(true)
204	    await w.find('[data-test="ack-PERCENT_NOT_IN_BRIEF"]').setValue(true)
205	    const note = w.find('[data-test="approval-note"]')
206	    expect(note.attributes('maxlength')).toBeUndefined()
207	    await note.setValue('🌸'.repeat(500))
208	    expect(w.find('[data-test="note-count"]').text()).toBe('500 / 500')
209	    expect(button().attributes('disabled')).toBeUndefined()
210	    await note.setValue('🌸'.repeat(501))
211	    expect(w.find('[data-test="note-count"]').text()).toBe('501 / 500')
212	    expect(button().attributes('disabled')).toBeDefined()
213	  })
214	
215	  // R30b: the reason is shown as text.
216	  it('shows the reason as text', async () => {
217	    const evil = '<img src=x onerror="alert(1)">'
218	    stub([{ ...approved, approval: { ...approved.approval, note: evil } }])
219	    const w = await render()
```

### Araç çağrısı: SubagentHandback

```
{
 "message": "Kapsam: Faz 5, M4 (UI). 23 dosya incelendi (22 değişen, 1 yeni: `ui-gaps.spec.ts`). e1df6e0'a karşı diff alamadım (Bash yok), dosyaları bütün hâlinde okudum. Bu yüzden bazı bulgular bu milestone'dan önce de var olabilir; ilgili maddelerde belirttim.\n\nKritik ve yüksek bulgu yok. 6 orta, 13 düşük bulgu var.\n\n| # | Önem | Kural | Dosya:satır | Bulgu |\n|---|---|---|---|---|\n| 1 | orta | 4 (R33c, D13, S7) | ~/Desktop/case_study_claude/web/src/components/SegmentPanel.vue:96-100, 212-219 | VERSION_CONFLICT'ten sonra \"Tekrar dene\" kampanyayı yeniden yüklüyor ama düzeltme formu eski kuralın değerleriyle açık kalıyor. Sonraki kayıt yeni sürümle gidiyor ve diğer sekmenin kuralını sessizce eziyor. |\n| 2 | orta | 4 (yarış; R1 \"URL kaynaktır\") | ~/Desktop/case_study_claude/web/src/stores/campaign.ts:43-54, 85-99, 149-152 | Büyük olasılıkla önceden var. Kampanya değişince içerik koşusu ve `generating` sıfırlanmıyor. Sürmekte olan bir üretimin sonucu `detail`'i koşulsuz yazıyor. |\n| 3 | orta | 4 (R39f, R5c) | ~/Desktop/case_study_claude/web/src/components/SegmentPanel.vue:93, 102-105, 118-121, 218 | `failedSave`, \"Vazgeç\"te ve form değişince temizlenmiyor. \"Tekrar dene\" kullanıcının vazgeçtiği ya da sonradan değiştirdiği değerlerin eski kopyasını kaydediyor. |\n| 4 | orta | 4 (R39b, D13) | ~/Desktop/case_study_claude/web/src/components/ErrorBanner.vue:59-66; ~/Desktop/case_study_claude/web/src/components/SegmentPanel.vue:109-113 | Banner'daki \"Tekrar dene\" istek sürerken de tıklanabiliyor. Çift tıklamada aynı If-Match'le iki PUT gidiyor; kayıt başarılı olsa bile ekranda yanlış bir 409 kalabiliyor. |\n| 5 | orta | 7 (R33a, R39b) | ~/Desktop/case_study_claude/web/src/__tests__/ui-gaps.spec.ts:81-93; ~/Desktop/case_study_claude/web/src/views/NewCampaignView.vue:29-33 | Form değişince yeni anahtar üretildiğini sınayan test yok. |\n| 6 | orta | 7 (R8d, R13) | ~/Desktop/case_study_claude/web/src/__tests__/ui-gaps.spec.ts:210-219; ~/Desktop/case_study_claude/web/src/components/ContentPanel.vue:160; ~/Desktop/case_study_claude/web/src/components/ContentEditor.vue:21, 51-56 | `contentDirty`'nin kayıttan sonra sıfırlandığını sınayan test yok. |\n| 7 | düşük | 5 (R36g) | ~/Desktop/case_study_claude/web/src/components/ContentPanel.vue:132-136 | RATE_LIMITED'de \"Tekrar dene\" bekleme sürerken görünüyor, bekleme bitince banner'la birlikte kayboluyor. |\n| 8 | düşük | 3 (UI) | ~/Desktop/case_study_claude/web/src/components/SegmentPanel.vue:163-179; ~/Desktop/case_study_claude/web/src/components/ContentPanel.vue:128-137 | Banner gizlenince boş sarmalayıcı div kalıyor. Eski metin görünmüyor. |\n| 9 | düşük | 5 (R36g) | ~/Desktop/case_study_claude/web/src/components/ErrorBanner.vue:23-24, 38; ~/Desktop/case_study_claude/web/src/i18n/errors.ts:38, 80 | `retry_after` yoksa ya da sayı değilse geri sayım başlamıyor, banner hiç kapanmıyor ve metinde \"{retry_after}\" görünüyor. |\n| 10 | düşük | erişilebilirlik | ~/Desktop/case_study_claude/web/src/components/ErrorBanner.vue:44-50 | `role=\"alert\"` içindeki metin her saniye değişiyor. |\n| 11 | düşük (olası) | 4 (R33a, S1) | ~/Desktop/case_study_claude/web/src/views/NewCampaignView.vue:30-33 | Düzenleyip geri almak da anahtarı sıfırlıyor; yanıtı kaybolmuş bir oluşturmadan sonra ikinci bir taslak açılabiliyor. |\n| 12 | düşük | R1b | ~/Desktop/case_study_claude/web/src/views/CampaignView.vue:133-136, 107-111 | Kampanya sayfasında brief kaydedilirken sunucunun reddi alanın altında değil, sayfa banner'ında görünüyor. |\n| 13 | düşük | 4 (R13, R8d) | ~/Desktop/case_study_claude/web/src/components/ApprovalPanel.vue:135-141, 164; ~/Desktop/case_study_claude/web/src/components/SendDialog.vue:41-48 | Onaylanmış kampanyada kaydedilmemiş içerik düzenlemesi \"Gönder\"i engellemiyor ve uyarı da çıkmıyor. |\n| 14 | düşük | 3 (R3c, R31) | ~/Desktop/case_study_claude/backend/internal/segment/validate.go:73-74, 111 | \"Gönderildiği hâliyle say\" kuralı yalnızca 50'lik sınıra uygulanıyor. Dil listesinin `maxItems` değeri 2; tekrarlı dil listesi katlanıp kabul ediliyor. |\n| 15 | düşük | 3 (R25) | ~/Desktop/case_study_claude/backend/internal/segment/validate.go:75-77, 105-119 | `longLists`'in ürettiği sorun sayısı sınırsız ve fonksiyon erken dönüyor. |\n| 16 | düşük | 7 (R4a, R43e) | ~/Desktop/case_study_claude/web/src/__tests__/ui-gaps.spec.ts:117-121, 154-158 | Fikstür API tipine uymuyor; assert'ler gevşek regex. |\n| 17 | düşük | 7 (R3c) | ~/Desktop/case_study_claude/backend/internal/segment/segment_test.go:69, 84 | Tam 50 değer için sınır testi yok; `params` kontrol edilmiyor. |\n| 18 | düşük | 7 (R33c) | ~/Desktop/case_study_claude/web/src/__tests__/segment-generate.spec.ts:223-245 | Tekrar kaydetmedeki ikinci PUT'un If-Match başlığı kontrol edilmiyor. |\n| 19 | düşük | bakım | ~/Desktop/case_study_claude/web/src/i18n/tr.ts:111-114, 124 | `discardText`, Go'daki sonuç adlarına elle bağlı ve bunu sınayan bir test yok. `max_tokens` için metin AI kaydındaki etiketle çelişiyor. |\n\n**Maddeler**\n\n- **#1, SegmentPanel.vue:96-100, 212-219:** Senaryo şöyle:\n  - A sekmesinde kullanıcı \"Değerleri düzelt\"i açıyor ve pencereyi 30'dan 7'ye indiriyor.\n  - B sekmesi kitleyi yeniden üretiyor; kampanya v6 oluyor.\n  - A'da kayıt v5 ile gidiyor ve 409 alıyor. \"Tekrar dene\" `store.load` çağırıyor ama `editing` true kalıyor. `SegmentValueForm` anahtarsız olduğu ve `draft`'ını kurulumda bir kez aldığı için (SegmentValueForm.vue:13) form v5'in koşullarını göstermeye devam ediyor. RuleList gizli olduğu için B'nin kuralı ekranda yok.\n  - \"Değerleri kaydet\" `If-Match: 6` ile gidiyor ve 200 dönüyor. B'nin kuralı ezilmiş oluyor. Üstelik `saveValues` eski koşulları yeni segmentin `unmapped` ve `channel_hint` değerleriyle karıştırıyor (satır 114).\n  - Sunucunun CAS'ı sağlam, ama S7 ve D13'ün \"sessizce ezilmez\" sözünü arayüz deliyor.\n  - Düzeltme yönü: 409'dan sonra yükleyince formu kapatmak ya da formu, ContentEditor'daki gibi, segment kimliğiyle anahtarlamak.\n- **#2, campaign.ts:43-54, 85-99, 149-152 (bu milestone'da değişmeyen fonksiyonlar):** `load()` içindeki `content` koşusunu ve `generating`'i sıfırlamıyor. `generateSegment` (satır 95) ve SSE `result` (satır 150) `detail.value`'yu kampanya kimliğine bakmadan yazıyor. İki sonucu var:\n  - A'da kitle üretilirken kullanıcı listeye dönüp B'yi açıyor. B'nin paneli \"Kitle çıkarılıyor…\" gösteriyor ve düğmeler kapalı. A'nın yanıtı gelince `/kampanyalar/B` adresinde A görünüyor ve sonraki eylemler A'nın kimliği ve sürümüyle gidiyor.\n  - A'da içerik hatası, örneğin RATE_LIMITED, varken B açılırsa hata B'nin içerik panelinde çıkıyor. ErrorBanner yeniden mount olduğu için sayaç baştan başlıyor. Oradaki \"Tekrar dene\" de B için ücretli bir üretim başlatıyor.\n  - Düzeltme yönü: kimlik değişince koşu durumunu sıfırlamak ve kimliği güncel `detail` ile eşleşmeyen sonuçları atmak (ya da isteği iptal etmek).\n- **#3, SegmentPanel.vue:93, 102-105, 118-121, 218:** İki yol var:\n  - PUT 503 dönüyor, kullanıcı \"Vazgeç\"e basıyor ve kural listesi eski hâline dönüyor. Banner duruyor; \"Tekrar dene\" vazgeçilen değerleri kaydediyor.\n  - Hatadan sonra kullanıcı formda bir değeri daha değiştirip banner'daki \"Tekrar dene\"ye basıyor. Eski kopya kaydediliyor, form kapanıyor ve yeni düzenleme kayboluyor. R39f'nin amacı olan \"düzenlemeler atılmasın\"ın tersi bu.\n  - Ek not: `failedSave` satır 93'te, onu kullanan `generate()`'ten (satır 75) sonra tanımlanmış. Okunabilirlik açısından düşük.\n  - Düzeltme yönü: vazgeçince ve form değişince `failedSave` ile hatayı temizlemek, ya da retry'da formun güncel değerlerini göndermek.\n- **#4, ErrorBanner.vue:59-66; SegmentPanel.vue:109-113:** Banner'ın retry düğmesi ebeveynin meşgul durumunu bilmiyor. `saveValues` hem `saving` korumasından yoksun hem de hatayı başta temizlemiyor, bu yüzden banner istek boyunca açık kalıyor.\n  - Çift tıklamada iki PUT aynı If-Match'le gidiyor (her biri yeni bir Idempotency-Key ile); biri 200, biri 409 alıyor.\n  - 409 sonra dönerse başarılı kaydın üstünde \"Kampanya siz bakarken değişti\" görünüyor (D13 \"Butonlar istek süresince pasif kalır\", R39b).\n  - ContentPanel'de çift retry iki GET yapıyor; ikinci `generate()` ilkinin süre sayacını durdurup \"0 sn\"de donduruyor. SendDialog'da ikinci POST aynı anahtarla gittiği için etki tek kalıyor.\n  - Düzeltme yönü: ErrorBanner'a pasiflik durumu geçirmek ya da `saveValues`'a koruma eklemek.\n- **#5, ui-gaps.spec.ts:81-93:** Yalnızca aynı anahtarla retry sınanıyor. Watch'ın kaldırıldığını düşünelim: sunucu kampanyayı oluşturmuş ama yanıt kaybolmuş, kullanıcı brief'i düzenleyip yeniden gönderiyor. Değişmiş gövde eski anahtarla gider, 422 IDEMPOTENCY_KEY_REUSED döner ve sayfa yenilenene kadar bu hata sürer; testler yine yeşil kalır. Düzeltme yönü: \"ağ hatası, sonra brief düzenle, sonra gönder: anahtar farklı\" testi.\n- **#6, ui-gaps.spec.ts:210-219:** Test yalnızca düzenlemeden sonra onayın kapandığına bakıyor. Başlangıçta `false` olduğu send-flow testlerinde dolaylı görülüyor, ama kayıttan sonra sıfırlanması sınanmıyor. `:key=\"saved.id\"` kalkarsa `start` (ContentEditor.vue:21) eski kalır, `changed` true kalır ve onay sayfa yenilenene kadar kapalı kalır; hiçbir test kırılmaz. Düzeltme yönü: \"düzenle, kaydet, onay yeniden açık\" testi.\n- **#7, ContentPanel.vue:132-136:** Banner \"12 sn sonra tekrar deneyin\" derken bir de \"Tekrar dene\" düğmesi sunuyor. Basılırsa yine 429 dönüyor; zararı yok çünkü reddedilen istek hak tüketmiyor. Düğme, tekrar denemenin işe yarayacağı anda, sayaç 0 olunca kayboluyor. SegmentPanel ise RATE_LIMITED için retry göstermiyor; ikisi tutarsız. Düzeltme yönü: geri sayım sürerken retry'ı gizlemek ya da düğmeyi 0'da açmak.\n- **#8, SegmentPanel.vue:163-179; ContentPanel.vue:128-137:** Sayaç 0'a inince yalnızca ErrorBanner gizleniyor. `data-test=\"segment-error\"` ve `\"content-error\"` div'leri boş olarak kalıyor ve kartın grid'inde fazladan 0.8rem boşluk bırakıyor. Eski metin görünmüyor: `reason` paragrafı yalnızca SEGMENT_UNINTERPRETABLE için çıkıyor. Bu div'in varlığına bakarak \"hata görünüyor\" diyen bir test yanılır. Düzeltme yönü: sarmalayıcının görünürlüğünü banner'ın görünürlüğüne bağlamak.\n- **#9, ErrorBanner.vue:23-24, 38:** `retry_after` eksikse ya da \"30s\" gibi sayı olmayan bir değerse `left` null kalıyor; sayaç yok, banner kapanmıyor. `fill` bilinmeyen yer tutucuyu olduğu gibi bıraktığı için (errors.ts:80) metinde \"{retry_after}\" görünüyor. Tek üretici her zaman 1 ya da daha büyük bir tam sayı gönderiyor (ratelimit.go:48-50, 150-152), yani pratikte bu yola düşülmüyor. Düzeltme yönü: sayı yoksa sayısız bir metne düşmek.\n- **#10, ErrorBanner.vue:44-50:** Assertive canlı bölgedeki metin her saniye değişiyor; ekran okuyucular mesajı her saniye yeniden okuyabilir. Düzeltme yönü: sayıyı alert bölgesinin dışına almak.\n- **#11, NewCampaignView.vue:30-33:** Ağ hatası alınıyor ama sunucu aslında oluşturmuş. Kullanıcı brief'e bir boşluk ekleyip siliyor; anahtar sıfırlanıyor ve gönder ikinci bir taslak kampanya açıyor. Mesaj gitmez, ama S1'in \"en fazla bir kez\" sözü form \"dokunulunca\" bozuluyor. Düzeltme yönü: gönderilen gövde aynı kaldıkça anahtarı korumak.\n- **#12, CampaignView.vue:133-136:** `BriefEditor`'a `server-error` geçilmiyor; sunucunun BRIEF_* reddi üstteki `saveError` banner'ına gidiyor. İstemci tarafı kontrol ortak kurallarla aynı ve \"Kaydet\"i kapatıyor, bu yüzden pratikte nadir. NewCampaignView ile tutarsız.\n- **#13, ApprovalPanel.vue:135-141, 164; SendDialog.vue:41-48:** `approved` durumunda içerik düzenleyicisinde kaydedilmemiş, sınırı aşan bir metin varken \"Gönder\" açık ve uyarı yalnızca `draft` dalında var. Giden, onaylanan sürüm; R13 korunuyor. Ama ekranda başka metin duruyor. Düzeltme yönü: aynı uyarıyı göstermek ya da gönderi bekletmek.\n- **#14, validate.go:73-74, 111:** Yorum \"şemanın `maxItems` değerini aşan liste ihlaldir\" diyor, ama yalnızca `MaxValues` (50) kontrol ediliyor. Dil listesinin `maxItems` değeri `len(Languages)` = 2 (schema.go:52). `[\"tr\",\"TR\",\"tr\"]` gibi bir liste katlanıp kabul ediliyor. Zararsız, ama kural ve yorum tutarsız. Düzeltme yönü: alanın kendi `maxItems` değerini kullanmak ya da yorumu daraltmak.\n- **#15, validate.go:75-77, 105-119:** `jsonx`'teki 20 sorunluk sınır (`maxIssues`) burada yok. 32 KiB'lik bir belge yüzlerce OUT_OF_RANGE üretebiliyor; bunlar 422 gövdesine, `llm_calls` kaydına ve onarım istemine giriyor. Erken dönüş yüzünden aynı belgedeki öteki hatalar bir sonraki tura kalıyor ve en fazla 2 onarım hakkından birini harcıyor. `unknownCities`'te de aynı durum var ve o önceden de böyleydi. Düzeltme yönü: sorunları sınırlamak.\n- **#16, ui-gaps.spec.ts:117-121, 154-158:** Fikstürde `shared_address` ve `total` kullanılmış; API tipinde bunlar `duplicate_address` ve `total_users` (types.ts:28, 38). Üçüncü neden boş render ediliyor ve test fark etmiyor. `/70/` ve `/30/` regex'leri de gevşek.\n- **#17, segment_test.go:69, 84:** 51 değer reddediliyor, ama tam 50'nin kabul edildiği sınanmıyor. `>` yerine `>=` yazılsa test yeşil kalır. `{max, length}` parametreleri de kontrol edilmiyor.\n- **#18, segment-generate.spec.ts:223-245:** Retry'da giden PUT'un gövdesi karşılaştırılıyor, sürüm başlığı (`If-Match: \"2\"`) karşılaştırılmıyor.\n- **#19, tr.ts:111-114:** `\"retryable_error\"` ve `\"timeout\"` dizeleri runner.go:22-30 ile elle eşleştirilmiş. Go tarafında ad değişirse not sessizce \"geçersizdi\"ye düşer. Ayrıca `max_tokens` için not \"geçersizdi\" diyor, AI kaydı aynı sonucu \"Yarım kaldı\" diye etiketliyor (tr.ts:124).\n\n**Kural bazında durum**\n\n1. **Rune ile sayım: temiz.**\n   - BriefEditor.vue:19-27 ve NewCampaignView.vue:35-38 `trimSpace` ile kırpıp `countRunes` ile sayıyor; bu, sunucunun `checkBrief`'i ile aynı (service.go:369-381).\n   - ContentEditor.vue:29-31 `fieldLength` kullanıyor (NFC, `trimSpace`, kod noktası). ApprovalPanel.vue:32 de aynı kuralla sayıyor.\n   - `web/src`'de `.trim()`, `toLowerCase` ve `toUpperCase` yok; tek geçiş, text-vectors.spec.ts'teki bilinçli karşı örnek. `.length` kullanımlarının hepsi dizi uzunluğu.\n   - `smsInfo`'daki `text.length` UCS-2 birimi sayıyor ve yalnızca bilgi amaçlı; bu kod değişmedi.\n2. **Parametreli segment SQL'i: kapsam dışı.** validate.go yalnızca doğrulama yapıyor, derleyici değişmedi. PUT /segment koşulları ham hâliyle doğrulayıcıya veriyor (service.go:252-283); SQL metni üretilmiyor.\n3. **LLM çıktısının doğrulanması ve escape: temiz (#14 ve #15 düşük).**\n   - `longLists` canonicalize'dan önce çalışıyor. JSON pointer `/conditions/{i}/values` doğru; parametreler docs/api.md:187 ile aynı.\n   - String olmayan değerler de sayılıyor. Çift anahtar `CheckRaw`'da reddediliyor ve PUT ham koşulları geçiriyor; bu sınırı atlatan bir yol bulamadım.\n   - `v-html`, `innerHTML` ve `insertAdjacentHTML` yok. Yeni metinler (`discardText`, sayaç, `brief-error`, \"kalan N\") metin interpolasyonuyla basılıyor; mevcut XSS testleri duruyor.\n4. **Idempotency ve sürüm: bulgu var (#1-#4, #11, #13).** Doğrulananlar:\n   - Retry aynı anahtarı kullanıyor (NewCampaignView.vue:42, 47).\n   - Form değişince anahtar sıfırlanıyor; ChannelToggles yeni bir dizi atadığı için watch tetikleniyor (ChannelToggles.vue:10-11).\n   - Sunucu yalnızca 2xx yanıtları sakladığı için (idem.go:6-7, 89-93) 5xx sonrası aynı anahtarla retry ya etkiyi yeniden çalıştırır ya da ilk 2xx'i tekrarlar.\n   - Kanal düğmesi If-Match taşıyor ve hata olunca geri dönüyor (CampaignView.vue:75-78, campaign.ts:56-65; test ui-gaps:161-174). PUT /segment If-Match taşıyor (campaign.ts:102-111).\n   - `contentDirty` unmount'ta, kayıttan ve kampanya değişiminden sonra (`saved.id` anahtarı) ve yeni üretimde sıfırlanıyor. Onayı kalıcı olarak kilitlemiyor; kaydedilmemiş, sınırı aşan metin de onaylanamıyor (ApprovalPanel.vue:39).\n5. **Retry-After: worker yolu kapsam dışı.** Arayüz sayacı unmount'ta ve hata değişince zamanlayıcıyı temizliyor; sızıntı yok. Aynı hata nesnesi yeniden verilirse sayaç tetiklenmez, ama hiçbir ebeveyn bunu yapmıyor; yalnızca #2'deki yeniden mount sayacı baştan başlatıyor. İlgili bulgular #7, #9, #10.\n6. **Loglarda kişisel veri: temiz.** Değişen backend kodunda log yok; yeni hata parametreleri yalnızca sayı. `web/src`'de `console.*` yok.\n7. **Testler: bulgu var (#5, #6, #16-#18).** Olumlu tarafı:\n   - Yeni testler düzeltme olmadan kırılıyor. Örneğin 51 × \"istanbul\" önce tek değere katlanıp kabul ediliyordu. Brief kırpma, sunucu reddinin alan altında gösterilmesi, aynı anahtarla retry, geri sayım, R8d ve değer kaydını yeniden deneme testleri de aynı durumda.\n   - Fake timer'lar `finally` içinde geri alınıyor. `skip` ya da `only` yok. `toBeGreaterThanOrEqual(5)` doğrudan R7b'nin \"≥ 5\" kriteri.\n\n**Doğrulanamayanlar**\n\n- e1df6e0'a karşı diff alamadım. Hangi satırların bu milestone'da değiştiği görev mesajına ve okumaya dayanıyor; #1 ve #2 önceden de var olabilir.\n- Testleri, lint'i ve `vue-tsc`'yi çalıştırmadım.\n- `role=\"alert\"` içeriğinin her saniye okunup okunmadığı kullanılan ekran okuyucuya bağlı.\n- Arka plandaki sekmede tarayıcı zamanlayıcıları yavaşlatıyor; sayaç geç kapanır. Bu güvenli yönde bir sapma.\n- 320-375 px düzeni, global `white-space: nowrap`'ın taşmaya yol açıp açmadığı ve boş sarmalayıcının görsel etkisi ancak tarayıcıda görülebilir.\n- RATE_LIMITED'in `retry_after` olmadan geldiği başka bir yol bulamadım; tek üretici ratelimit.go:152."
}
```

#### Araç sonucu

```
{"success":true,"message":"Report delivered to your caller."}
```
