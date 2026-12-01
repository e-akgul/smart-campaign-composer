# Ajan 34: code-reviewer — Review the send pacing fix

Başlangıç 2026-12-01 07:12:14 · model claude-opus-5-5 · ana oturumdaki çağrı `toolu_01Dsxd4uFouYMUd6CYgc4P9Y`

## Görev · 2026-12-01 07:12:14

Phase 5: review one focused, uncommitted change to the send rate limiting (rule: at most 100 requests per channel in any sliding 1 s window at the provider, D2, R15a; sender rate 90/s). You cannot run commands; read the files.

Changed files (since commit a1bf432 on branch dev/faz-5):
- backend/internal/dispatch/dispatcher.go: new `channelRun.paced(now, tolerance)` (a per-worker, per-channel local GCRA: a send may leave only if now >= nextSend - tolerance; then nextSend = max(nextSend, now) + interval) and its use in `send()`: `if time.Since(deadline) <= cfg.LateTolerance && c.paced(time.Now(), cfg.LateTolerance) { break }`; a send that comes too soon falls into the existing late path (release the sender token, after 3 tries release the message, else Reserve one new slot, count SlotMiss, new deadline). Calls to Reserve now go through a package variable `reserve`.
- backend/internal/dispatch/ratelimit.go: `var reserve = Reserve` (test seam).
- backend/internal/dispatch/export_test.go: `SetReserve` to replace it in tests.
- backend/internal/dispatch/pacing_test.go (new): `TestASlowReservationReplyDoesNotStackBatches` holds the first batch reservation's reply 200 ms at 50/s and asserts our send-side and the provider's arrival peak <= 51 per 1 s window (it failed with 61/61 before the change).
- DECISIONS.md (D2 revision "worker'ın kendi gönderimleri de aralıklı çıkar"), docs/architecture.md (row "Hız sınırı ile hat"), docs/api.md (scc_send_slot_misses_total).

Background (measured): a batch's deadlines are `base + slots.Offset(k)` with `base := time.Now()` taken after the Reserve reply arrives. A slow reply (commit/network on a busy CI runner) shifts that batch late; the next batch (fast reply) overlapped it. CI showed 106 requests sent by us in one second (our send timestamps = provider arrival). An earlier attempt shifted whole batches after the previous batch's end; it was dropped because it leaves the worker behind the shared schedule and would crowd another worker's slots.

Check especially:
1. Correctness of the local GCRA: can a single worker still put more than rate+1 requests into any 1 s window (re-slotted sends, retries, settle/status queries, concurrent goroutines, the tolerance)? Does the check run at the right moment relative to acquiring the sender token and the HTTP call?
2. Liveness and throughput: can the pace check cause re-slot storms, starvation, messages released after 3 tries in normal operation, or drop the average below 80/s (R15c)? Interaction with `fits` and the lease (S37), with shutdown/drain, with the `lastSlot`/Lead lease trigger.
3. Two workers sharing the row (R37c, Y10): does the change make cross-worker overlap better, worse or the same?
4. Data races: `nextSend` under the mutex; the package variable `reserve` (written only by tests before workers start).
5. Is the new test meaningful and robust on a slow CI runner (timing assumptions, the 200 ms hold, the 51 bound, the held flag), and does it really fail without the fix?
6. Docs: do D2, architecture and api.md describe the behaviour accurately?

Report findings by severity (critical, high, medium, low) with file:line and a concrete failure scenario. Do not modify files.

## Görev · 2026-12-01 07:12:14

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

## Ajan · 2026-12-01 07:12:16

Önce değişen dosyaları ve ilgili kararları okuyorum.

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
7		"sync"
8		"sync/atomic"
9		"time"
10	
11		"github.com/jackc/pgx/v5/pgxpool"
12	
13		"scc/internal/ids"
14		"scc/internal/metrics"
15		"scc/internal/provider"
16	)
17	
18	// Config tunes the dispatcher; Go-side durations are shortened in tests.
19	type Config struct {
20		Rate            float64       // per channel per second (SEND_RATE_PER_SECOND)
21		Batch           int           // messages per lease
22		MaxOutstanding  int           // leased and not finished, per channel
23		Senders         int           // HTTP requests at once, per channel (D2: 64)
24		Lead            time.Duration // lease again when the last slot is this close
25		Poll            time.Duration // wait when nothing is due
26		LateTolerance   time.Duration // a send later than this takes a new slot
27		Lease           time.Duration
28		ProviderTimeout time.Duration
29		BackoffBase     time.Duration
30		BackoffCap      time.Duration
31		MaxAttempts     int
32		MaxWait         time.Duration // since the first attempt (K1)
33		Drain           time.Duration // SIGTERM budget (R35a)
34		Render          RenderConfig
35	}
36	
37	// DefaultConfig is the configuration of compose (D1, D2, D4).
38	func DefaultConfig() Config {
39		return Config{
40			Rate: 90, Batch: 64, MaxOutstanding: 128, Senders: 64, Lead: 250 * time.Millisecond, Poll: 250 * time.Millisecond,
41			LateTolerance: 5 * time.Millisecond, Lease: 30 * time.Second, ProviderTimeout: 5 * time.Second,
42			BackoffBase: 2 * time.Second, BackoffCap: 60 * time.Second, MaxAttempts: 6, MaxWait: 5 * time.Minute,
43			Drain: 10 * time.Second,
44		}
45	}
46	
47	// Deps are the dispatcher's dependencies: a small pool for leasing and slots,
48	// a larger one for result writes (D2).
49	type Deps struct {
50		Log      *slog.Logger
51		Control  *pgxpool.Pool
52		Results  *pgxpool.Pool
53		Provider *provider.Client
54		Config   Config
55		// Metrics counts committed results (nil: none).
56		Metrics *metrics.Send
57	}
58	
59	// Dispatcher sends the queued messages of every channel.
60	type Dispatcher struct {
61		d Deps
62	}
63	
64	// New returns a dispatcher.
65	func New(d Deps) *Dispatcher {
66		if d.Config.Senders <= 0 {
67			d.Config.Senders = 64
68		}
69		return &Dispatcher{d: d}
70	}
71	
72	// Run sends until ctx ends, then drains (R35a): no new leases, the messages
73	// still waiting for a slot are released as they were, the requests in flight
74	// finish and write their results within the drain budget.
75	func (x *Dispatcher) Run(ctx context.Context) error {
76		var wg sync.WaitGroup
77		for _, ch := range []string{"sms", "email"} {
78			wg.Add(1)
79			go func() {
80				defer wg.Done()
81				x.channel(ctx, ch)
82			}()
83		}
84		wg.Wait()
85		return nil
86	}
87	
88	// channelRun is the state of one channel's loop.
89	type channelRun struct {
90		x           *Dispatcher
91		ch          string
92		interval    time.Duration
93		outstanding atomic.Int64
94		lastSlot    atomic.Int64 // unix nanoseconds of the latest reserved slot
95		pace        sync.Mutex
96		nextSend    time.Time // this worker's earliest next send on the channel (paced)
97		senders     chan struct{}
98		wg          sync.WaitGroup
99	}
100	
101	func (x *Dispatcher) channel(ctx context.Context, ch string) {
102		cfg := x.d.Config
103		c := &channelRun{x: x, ch: ch, interval: Interval(cfg.Rate), senders: make(chan struct{}, cfg.Senders)}
104		for ctx.Err() == nil {
105			// Stay about one batch ahead of the slots: lease again when few
106			// messages are outstanding and the last slot is near (D2).
107			if c.outstanding.Load() > int64(cfg.MaxOutstanding-cfg.Batch) || time.Until(time.Unix(0, c.lastSlot.Load())) > cfg.Lead {
108				sleep(ctx, 5*time.Millisecond)
109				continue
110			}
111			if !c.round(ctx) {
112				sleep(ctx, cfg.Poll)
113			}
114		}
115		done := make(chan struct{})
116		go func() { c.wg.Wait(); close(done) }()
117		select {
118		case <-done:
119		case <-time.After(cfg.Drain):
120			x.d.Log.Warn("drain budget spent; leases will expire", "channel", ch)
121		}
122	}
123	
124	// round leases, prepares and schedules one batch; false when nothing was due.
125	func (c *channelRun) round(ctx context.Context) bool {
126		x, cfg := c.x, c.x.d.Config
127		token := ids.New()
128		leasedAt := time.Now()
129		// The lease statement runs to its end even when the worker is stopping:
130		// one canceled midway may still commit, and its messages would then
131		// wait for the lease to expire and count a crash (D1). Taken during a
132		// shutdown, they go back at once.
133		lctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
134		batch, err := Lease(lctx, x.d.Control, c.ch, batchFor(cfg, c.interval), token, cfg.Lease)
135		cancel()
136		if err != nil {
137			x.d.Log.Error("lease failed", "channel", c.ch, "error", err.Error())
138			return false
139		}
140		if len(batch) == 0 {
141			return false
142		}
143		reclaimed := 0
144		for _, m := range batch {
145			if m.Reclaimed {
146				reclaimed++
147			}
148		}
149		x.d.Metrics.Reclaimed(c.ch, reclaimed)
150		if ctx.Err() != nil {
151			c.release(token, idsOf(batch))
152			return false
153		}
154		ready, settle, ended, err := Prepare(ctx, x.d.Control, token, batch, cfg.Render)
155		// Skips committed before a later failure are counted too.
156		for k, n := range ended {
157			x.d.Metrics.Skipped(c.ch, k[0], k[1], n)
158		}
159		if err != nil {
160			x.d.Log.Error("prepare failed", "channel", c.ch, "error", err.Error())
161			c.release(token, idsOf(batch))
162			return true
163		}
164		for _, s := range settle {
165			c.start()
166			go c.settle(ctx, token, s)
167		}
168		if len(ready) == 0 {
169			return true
170		}
171		slots, err := reserve(ctx, x.d.Control, c.ch, len(ready), c.interval)
172		if err != nil {
173			x.d.Log.Error("reserve failed", "channel", c.ch, "error", err.Error())
174			ids := make([]string, len(ready))
175			for i, m := range ready {
176				ids[i] = m.ID
177			}
178			c.release(token, ids)
179			return true
180		}
181		base := time.Now()
182		for k, m := range ready {
183			deadline := base.Add(slots.Offset(k))
184			if !fits(deadline, cfg.ProviderTimeout, leasedAt.Add(m.LeaseLeft)) {
185				c.release(token, []string{m.ID})
186				continue
187			}
188			c.start()
189			go c.send(ctx, token, m, deadline, leasedAt)
190		}
191		c.lastSlot.Store(base.Add(slots.Offset(len(ready) - 1)).UnixNano())
192		return true
193	}
194	
195	
196	// paced reports whether this worker may send on the channel now and, if
197	// so, books the moment: its sends stay one interval apart, within the late
198	// tolerance, whatever the shared row's slots say (a local GCRA). A
199	// reservation's deadlines are counted from the moment its reply arrives, so a
200	// slow reply (a commit or the network on a busy machine) moves a batch later
201	// than its slots, and the next batch, answered at once, would land on top of
202	// it: on CI 106 requests left in one second. A send that comes too soon
203	// takes a new slot, like a late one (D2); the worker never falls behind the
204	// shared schedule, so it cannot crowd another worker's slots either.
205	func (c *channelRun) paced(now time.Time, tolerance time.Duration) bool {
206		c.pace.Lock()
207		defer c.pace.Unlock()
208		if now.Before(c.nextSend.Add(-tolerance)) {
209			return false
210		}
211		c.nextSend = later(c.nextSend, now).Add(c.interval)
212		return true
213	}
214	
215	func later(a, b time.Time) time.Time {
216		if a.After(b) {
217			return a
218		}
219		return b
220	}
221	
222	func (c *channelRun) start() {
223		c.outstanding.Add(1)
224		c.wg.Add(1)
225	}
226	
227	func (c *channelRun) finish() {
228		c.outstanding.Add(-1)
229		c.wg.Done()
230	}
231	
232	// send waits for the message's slot, sends it and records the result. A
233	// send that would leave later than the tolerance takes a new slot, so no
234	// burst ever reaches the provider (D2). On shutdown a message still waiting
235	// is released as it was; one already sent finishes.
236	func (c *channelRun) send(ctx context.Context, token string, m Ready, deadline, leasedAt time.Time) {
237		defer c.finish()
238		x, cfg := c.x, c.x.d.Config
239		for tries := 0; ; tries++ {
240			// A new slot can fall after the lease too (S37).
241			if !fits(deadline, cfg.ProviderTimeout, leasedAt.Add(m.LeaseLeft)) {
242				c.release(token, []string{m.ID})
243				return
244			}
245			if !wait(ctx, time.Until(deadline)) {
246				c.release(token, []string{m.ID})
247				return
248			}
249			select {
250			case c.senders <- struct{}{}:
251			case <-ctx.Done():
252				c.release(token, []string{m.ID})
253				return
254			}
255			if time.Since(deadline) <= cfg.LateTolerance && c.paced(time.Now(), cfg.LateTolerance) {
256				break
257			}
258			<-c.senders
259			if tries >= 3 {
260				c.release(token, []string{m.ID})
261				return
262			}
263			s, err := reserve(ctx, x.d.Control, c.ch, 1, c.interval)
264			if err != nil {
265				c.release(token, []string{m.ID})
266				return
267			}
268			x.d.Metrics.SlotMiss(c.ch)
269			deadline = time.Now().Add(s.Offset(0))
270		}
271		// From here the attempt is real: it finishes and is recorded even if
272		// the worker is shutting down.
273		sctx := context.WithoutCancel(ctx)
274		start := time.Now()
275		res := x.d.Provider.Send(sctx, c.ch, m.ID, m.Payload)
276		<-c.senders
277		o := Classify(res)
278		since := time.Since(start)
279		sinceFirst := since
280		if m.SinceFirst != nil {
281			sinceFirst = *m.SinceFirst + time.Since(leasedAt)
282		}
283		st := State{ID: m.ID, Attempts: m.Attempts + 1, Ambiguous: m.Ambiguous, CrashCount: m.CrashCount, SinceFirst: sinceFirst}
284		step := Decide(st, o, cfg)
285		f := Finish{
286			ID: m.ID, CampaignID: m.CampaignID, Token: token, Attempted: true, Ambiguous: o.Class == ClassRetryAmbiguous,
287			Started: cmp.Or(res.Sent, start), Latency: res.Latency, HTTPStatus: o.HTTPStatus, ProviderCode: o.Code, LastError: o.Detail,
288		}
289		switch o.Class {
290		case ClassSent:
291			f.Outcome = "accepted"
292			if o.Replayed {
293				f.Outcome = "replayed"
294			}
295		case ClassRejected:
296			f.Outcome = "rejected"
297		case ClassPayloadMismatch:
298			f.Outcome = "payload_mismatch"
299		case ClassRetryAmbiguous:
300			f.Outcome = "ambiguous"
301		default:
302			f.Outcome = "retryable"
303		}
304		switch step.Kind {
305		case StepDone:
306			switch o.Class {
307			case ClassSent:
308				f.Status, f.ProviderID, f.LastError = Sent, o.ProviderID, ""
309			case ClassPayloadMismatch:
310				f.Status, f.Reason = Failed, "payload_mismatch"
311			default:
312				f.Status, f.Reason = Failed, "rejected"
313			}
314		case StepRetry:
315			f.Status, f.Delay = Retry, step.Delay
316		case StepGiveUp:
317			f.Status, f.Reason = Failed, "exhausted"
318		case StepResolve:
319			f.Status, f.Reason, f.ProviderID = Resolve(sctx, x.d.Provider, m.ID, "")
320		}
321		c.write(sctx, f, leasedAt.Add(m.LeaseLeft))
322	}
323	
324	// settle ends a message without sending it again: it crashed too often
325	// (S38), or its recipient withdrew after an ambiguous attempt (D4). The
326	// provider's record of its key decides.
327	func (c *channelRun) settle(ctx context.Context, token string, s Settle) {
328		defer c.finish()
329		sctx := context.WithoutCancel(ctx)
330		status, reason, id := Resolve(sctx, c.x.d.Provider, s.ID, s.Skip)
331		why := "crashed too often"
332		if s.Skip != "" {
333			why = "withdrawn after an ambiguous attempt"
334		}
335		c.write(sctx, Finish{ID: s.ID, CampaignID: s.CampaignID, Token: token, Status: status, Reason: reason, ProviderID: id, Ambiguous: true,
336			LastError: why}, time.Now().Add(s.LeaseLeft))
337	}
338	
339	// fits reports whether a request leaving at slot can finish, be followed by
340	// a status query when it was the last ambiguous attempt (D4), and have its
341	// result written while the lease lasts (S37); a slot that does not fit is
342	// given back for a later batch.
343	func fits(slot time.Time, timeout time.Duration, leaseEnd time.Time) bool {
344		return !slot.Add(2*timeout + time.Second).After(leaseEnd)
345	}
346	
347	// batchFor is the number of messages to lease at once: the configured batch,
348	// but never more than the slots one lease can use (S37, R15d). At a low rate
349	// a full batch would reserve slots it then has to give back.
350	func batchFor(cfg Config, interval time.Duration) int {
351		room := cfg.Lease - 2*cfg.ProviderTimeout - time.Second - cfg.Lead
352		n := 1
353		if interval > 0 && room > 0 {
354			n = int(room / interval)
355		}
356		return max(1, min(cfg.Batch, n))
357	}
358	
359	// write applies a result, retrying a database failure until the lease ends
360	// (R35e); after that the lease expires and the message is taken again.
361	func (c *channelRun) write(ctx context.Context, f Finish, until time.Time) {
362		retried := false
363		for {
364			ok, err := Apply(ctx, c.x.d.Results, f)
365			if err == nil {
366				// After a failed try the write may have committed with its answer
367				// lost: then the row already holds this result.
368				if !ok && retried {
369					ok = c.alreadyWritten(ctx, f)
370				}
371				if ok {
372					c.x.d.Metrics.Recorded(metrics.Result{
373						Channel: c.ch, Attempted: f.Attempted, Outcome: f.Outcome, HTTPStatus: f.HTTPStatus,
374						Latency: f.Latency, Status: string(f.Status), Reason: f.Reason,
375					})
376				} else {
377					c.x.d.Log.Warn("result dropped: the lease was lost", "channel", c.ch, "campaign_id", f.CampaignID, "message_id", f.ID)
378				}
379				return
380			}
381			if time.Now().After(until) {
382				c.x.d.Log.Error("result not written", "channel", c.ch, "campaign_id", f.CampaignID, "message_id", f.ID, "error", err.Error())
383				return
384			}
385			retried = true
386			t := time.NewTimer(100 * time.Millisecond)
387			<-t.C
388		}
389	}
390	
391	// alreadyWritten reports whether a message holds the result f, written by an
392	// earlier try whose answer was lost: no lease, f's status and attempt count.
393	func (c *channelRun) alreadyWritten(ctx context.Context, f Finish) bool {
394		var ok bool
395		err := c.x.d.Results.QueryRow(ctx, `SELECT lease_token IS NULL AND status = $2
396			AND (NOT $3 OR EXISTS (SELECT 1 FROM send_attempts a WHERE a.message_id = m.id AND a.attempt = m.attempts))
397			FROM messages m WHERE id = $1::uuid`, f.ID, string(f.Status), f.Attempted).Scan(&ok)
398		return err == nil && ok
399	}
400	
401	// release gives messages back with a short context of its own: it also runs
402	// while the worker shuts down.
403	func (c *channelRun) release(token string, ids []string) {
404		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
405		defer cancel()
406		if err := Release(ctx, c.x.d.Control, token, ids); err != nil {
407			c.x.d.Log.Error("release failed", "channel", c.ch, "error", err.Error())
408		}
409	}
410	
411	func idsOf(ms []Leased) []string {
412		out := make([]string, len(ms))
413		for i, m := range ms {
414			out[i] = m.ID
415		}
416		return out
417	}
418	
419	// wait sleeps for d; false when ctx ended first.
420	func wait(ctx context.Context, d time.Duration) bool {
421		if d <= 0 {
422			return ctx.Err() == nil
423		}
424		t := time.NewTimer(d)
425		defer t.Stop()
426		select {
427		case <-t.C:
428			return true
429		case <-ctx.Done():
430			return false
431		}
432	}
433	
434	func sleep(ctx context.Context, d time.Duration) { wait(ctx, d) }
435	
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
13	// Slots are n consecutive sending slots of a channel (D2): slot k starts
14	// First + k·Interval after the reservation statement started; ExecDelay is
15	// how long the statement itself took (a row lock wait included), so a stall
16	// in the database never shifts a batch late.
17	type Slots struct {
18		Start     time.Time // slot 0 in database time (clock.app_now)
19		First     time.Duration
20		ExecDelay time.Duration
21		Interval  time.Duration
22		N         int
23	}
24	
25	// Offset is when slot k starts, relative to the end of the reservation.
26	func (s Slots) Offset(k int) time.Duration {
27		return s.First + time.Duration(k)*s.Interval - s.ExecDelay
28	}
29	
30	// Interval is the slot spacing of a rate, rounded up to the microsecond so
31	// the rate never exceeds the limit (90/s: 11112 µs).
32	func Interval(rate float64) time.Duration {
33		if rate <= 0 {
34			return time.Second
35		}
36		return time.Duration(math.Ceil(1e6/rate)) * time.Microsecond
37	}
38	
39	// Reserve takes n slots of a channel's GCRA row in one statement (D2): the
40	// theoretical arrival time moves on by n intervals from now or from where it
41	// was, whichever is later. All workers share the row, so the limit holds for
42	// every campaign and worker together (Y10).
43	func Reserve(ctx context.Context, db DB, channel string, n int, interval time.Duration) (Slots, error) {
44		var (
45			start       time.Time
46			first, exec float64
47		)
48		err := db.QueryRow(ctx, `UPDATE rate_limits
49			SET tat = greatest(tat, clock.app_now()) + ($2::bigint * $3::bigint) * interval '1 microsecond'
50			WHERE channel = $1
51			RETURNING tat - ($2::bigint * $3::bigint) * interval '1 microsecond',
52			          extract(epoch FROM tat - ($2::bigint * $3::bigint) * interval '1 microsecond' - clock.app_now()),
53			          extract(epoch FROM clock_timestamp() - now())`,
54			channel, n, interval.Microseconds()).Scan(&start, &first, &exec)
55		if errors.Is(err, pgx.ErrNoRows) {
56			return Slots{}, errors.New("dispatch: no rate limit row for channel " + channel)
57		}
58		if err != nil {
59			return Slots{}, fmt.Errorf("reserve slots: %w", err)
60		}
61		return Slots{Start: start, First: seconds(first), ExecDelay: seconds(exec), Interval: interval, N: n}, nil
62	}
63	
64	func seconds(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }
65	
66	// reserve is Reserve; a test replaces it to slow a reply down
67	// (SetReserve, export_test.go).
68	var reserve = Reserve
69	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/dispatch/export_test.go"
}
```

#### Araç sonucu

```
1	package dispatch
2	
3	import (
4		"context"
5		"time"
6	)
7	
8	// BatchFor exposes batchFor to the tests.
9	var BatchFor = batchFor
10	
11	// Fits exposes fits to the tests.
12	var Fits = fits
13	
14	// SetReserve replaces the slot reservation for a test (a reply that comes
15	// back late) and returns the function that puts it back. Set it before the
16	// workers start and put it back after they stop.
17	func SetReserve(f func(ctx context.Context, db DB, channel string, n int, interval time.Duration) (Slots, error)) func() {
18		old := reserve
19		reserve = f
20		return func() { reserve = old }
21	}
22	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/dispatch/pacing_test.go"
}
```

#### Araç sonucu

```
1	package dispatch_test
2	
3	import (
4		"context"
5		"strings"
6		"sync/atomic"
7		"testing"
8		"time"
9	
10		"scc/internal/dispatch"
11		"scc/internal/testdb"
12		"scc/internal/testkit"
13	)
14	
15	// R15a, D2: the deadlines of a batch are counted from the moment the slot
16	// reservation's reply arrives. When that reply is slow (a commit or the
17	// network on a busy machine), the batch goes out later than its slots; the
18	// next batch, answered at once, must not land on top of it. On CI this put
19	// 106 SMS requests into one second (M4 run, our side and the provider's
20	// alike). Here the first batch reservation's reply is held 200 ms at 50/s:
21	// neither our side nor the provider may see more than 51 requests in any
22	// 1 s window.
23	func TestASlowReservationReplyDoesNotStackBatches(t *testing.T) {
24		var held atomic.Bool
25		restore := dispatch.SetReserve(func(ctx context.Context, db dispatch.DB, ch string, n int, interval time.Duration) (dispatch.Slots, error) {
26			s, err := dispatch.Reserve(ctx, db, ch, n, interval)
27			if n > 1 && held.CompareAndSwap(false, true) {
28				time.Sleep(200 * time.Millisecond)
29			}
30			return s, err
31		})
32		t.Cleanup(restore) // runs after the stack below has stopped
33	
34		d := testdb.Seeded(t)
35		s := testkit.StartFullStack(t, d, testkit.FullOptions{Dispatch: func(c *dispatch.Config) { c.Rate = 50 }})
36		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
37	
38		deadline := time.Now().Add(30 * time.Second)
39		for {
40			var status string
41			if err := d.Admin.QueryRow(context.Background(), `SELECT status FROM campaigns WHERE id = $1`, id).Scan(&status); err != nil {
42				t.Fatal(err)
43			}
44			if strings.HasPrefix(status, "completed") {
45				break
46			}
47			if time.Now().After(deadline) {
48				t.Fatalf("campaign still %s after 30 s", status)
49			}
50			time.Sleep(50 * time.Millisecond)
51		}
52		if !held.Load() {
53			t.Fatal("no batch reservation was held; the test did not test anything")
54		}
55		for _, c := range testkit.SendCheck(t, d.Admin, id) {
56			t.Logf("at 50/s with the first batch reply held 200 ms: peak sent %d, arrived %d", c.SentPeak, c.Peak)
57			if c.SentPeak > 51 || c.Peak > 51 || c.RateLimited != 0 || c.Sent != c.Total {
58				t.Fatalf("at 50/s: peak sent %d, arrived %d; own 429s %d; sent %d of %d", c.SentPeak, c.Peak, c.RateLimited, c.Sent, c.Total)
59			}
60		}
61	}
62	
```

### Araç çağrısı: Grep

```
{
 "pattern": "^## D2\\b|^### D2\\b|D2[ :.]",
 "path": "~/Desktop/case_study_claude/DECISIONS.md",
 "output_mode": "content",
 "head_limit": 60
}
```

#### Araç sonucu

```
16:| D2 | Global 100/sn | Postgres'te kanal başına GCRA satırı, 90/sn | Kabul |
95:## D2 — Kanal başına global 100/sn (birden çok worker olsa bile)
```

### Araç çağrısı: Grep

```
{
 "pattern": "aralıklı|paced|nextSend|kendi gönderimleri",
 "path": "~/Desktop/case_study_claude",
 "output_mode": "content",
 "glob": "*.md"
}
```

#### Araç sonucu

```
DECISIONS.md:130:- **Revizyon (2026-12-01, Faz 5, M4 CI koşuları): worker'ın kendi gönderimleri de aralıklı çıkar.**
DECISIONS.md:133:  - **Karar:** Her worker kanal başına kendi gönderimlerini yerel bir GCRA ile aralar: bir gönderim, bu worker'ın kanaldaki bir önceki gönderiminden bir aralık (5 ms payla) sonra çıkabilir. Erken kalan gönderim, geç kalan gibi yeni slot alır. Worker paylaşılan takvimin gerisine düşmez; böylece başka bir worker'ın slotlarına da taşmaz. Erken kalan gönderim `scc_send_slot_misses_total`'a sayılır.
docs/architecture.md:481:[Omitted long matching line]
docs/requirements.md:437:| **R15** | kısmi | Mekanizma ve (d): TestSlotsAreSpaced, TestBatchFitsTheLease, TestTwoWorkersShareTheLimit, send-check'te tepe ≤ 100. (a)–(c) Faz 5. |
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 90,
 "limit": 60
}
```

#### Araç sonucu

```
90	- **Revizyon (2026-11-29, bağımsız inceleme):** İlk revizyonda bağlantı hataları deneme sayılmıyor, her retry ise kiralama sayacını artırıyordu; 30 sn'lik kesintide mesajlar yaklaşık 20 sn'de `failed` oluyordu (B1). Kiralama sayacının yerini `crash_count` aldı. Zaman `app_now()`'dan okunur (B2).
91	- **Revizyon (2026-11-30, asenkron genişletme; kullanıcı kararları):** Mesajlar artık gönder transaction'ında değil, worker'ın genişletme transaction'ında oluşturulur (D24). Gönder transaction'ı durum geçişini, kanal başına dondurulan kitle listesini (`send_audiences`) ve idempotency kaydını yazar. Kampanya satırı (`sending`, `expanded_at` boş) ve liste genişletilecek işin kaydıdır, aynı veritabanında; aktarıcı ve mutabakat gerekmez. Genişletme idempotenttir: satır kilidi `SKIP LOCKED`, kimlik `message_id()`, çakışmada `ON CONFLICT DO NOTHING`. Yarıda kalan bir genişletme geri alınır. Hata veren kampanya o geçişte atlanır, sonrakileri bekletmez; bir sonraki geçişte yeniden denenir. Kuyruk durumu yine dashboard durumuyla aynıdır (R20c).
92	- **İlgili:** R14, R16, R17, R35.
93	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).
94	
95	## D2 — Kanal başına global 100/sn (birden çok worker olsa bile)
96	
97	- **Bağlam:** Kanal başına sağlayıcı çağrıları (retry'lar dahil) herhangi bir kayan 1 sn'lik pencerede 100'ü aşmamalı; sınır tüm kampanyalar ve worker'lar için ortak olmalı. Hata enjeksiyonu kapalıyken ortalama ≥ 80/sn verim sağlanmalı (R15, Y10).
98	- **Seçenekler:**
99	  - (a) Postgres'te kanal başına patlamasız GCRA satırı;
100	  - (b) kanal başına lider (advisory lock) + yerel limitleyici;
101	  - (c) Redis'te GCRA;
102	  - (d) worker başına 100/N;
103	  - (e) `golang.org/x/time/rate` + "tek worker" kuralı.
104	- **Karar:** (a).
105	  - Ayırtma tek bir ifadedir: `UPDATE rate_limits SET tat = greatest(tat, app_now()) + n·I RETURNING …`. Her worker n slotluk bir parti ayırtır ve ilk slota kalan *göreli* süreyi bekler; host saatleri farklı olsa da sonuç değişmez.
106	  - **Dağıtım sırası:** Kiralamadan hemen sonra izin kontrolü ve render/saklama tek bir toplu yazımla yapılır. Slotlar ondan sonra ayırtılır. Slot ile HTTP çağrısı arasında DB işi yoktur; sonuç HTTP'den sonra yazılır.
107	  - Slotunu 5 ms'den fazla kaçıran gönderim yeni slot ayırtır. Retry'lar da slot alır.
108	  - Hız 90/sn'ye ayarlanır (I ≈ 11,1 ms).
109	    - Gönderimler slotlarından en fazla D kadar geç kalırsa herhangi bir 1 sn'lik pencerede en fazla ⌊90 × (1 + D)⌋ + 1 gönderim olur: D = 0 iken 91, D = 100 ms iken 100.
110	    - D, DB tur süresindeki dalgalanma ile 5 ms'lik geç kalma payının toplamıdır. Gönderim slotundan erken çıkamaz, çünkü bekleme yanıt geldikten sonra başlar.
111	    - 90/sn, R15c'nin ≥ 80/sn alt sınırını da korur.
112	  - Kanal başına 64 gönderici ve `MaxIdleConnsPerHost ≥ 64` kullanılır. Little yasasına göre 90/sn × 0,5 sn gecikme ≈ 45 eşzamanlı istek gerekir. Go'nun varsayılanı 2'dir; değiştirilmezse R15c tutmaz.
113	  - pgx havuzu kanal başına gönderici sayısından büyük tutulur; sonuç yazımları kiralamayı ve slot ayırtmayı bekletmez. Slot kaçırma sayısı bir metrikle izlenir.
114	- **Gerekçe:** Worker sayısından bağımsız olarak doğru; lider seçimi yok; durum yeniden başlatmada kaybolmaz.
115	  - (b) lider değişiminde bekleme ve "zombi lider" sorunları getirir.
116	  - (c) ek bir bileşen ister.
117	  - (d) worker sayısı değişince bozulur.
118	  - (e) sayacı süreç belleğinde tutar; iki replikada kanal toplamı 200/sn olur.
119	- **Bedel:** Her partide bir DB turu. Slot ayırtıp çöken bir worker yalnızca verimi biraz düşürür, sınırı aşmaz.
120	- **Review notu (2026-11-28):** Tek worker'da `x/time/rate` yeter miydi diye soruldu.
121	  - Yeterdi, ama yalnızca tek worker garanti edilebilirse. Bu garanti kırılgan: `docker compose up --scale worker=2` (R37c), ikinci bir compose projesi ya da eskisi kapanmadan başlayan yeni konteyner sınırı sessizce ikiye katlar. Yerel sayaç da yeniden başlatmada sıfırlanır.
122	  - Kullanılsaydı burst 1 olmak zorundaydı (`rate.NewLimiter(90, 1)`). Burst 100 ile sistem boşta kaldıktan sonra 100 mesajı birden gönderir; bir saniyelik pencerede yaklaşık 200 mesaj olur ve R15a bozulur.
123	  - Sonuç: "birden çok worker olsa bile" koşulu için veritabanı satırı tutuldu.
124	- **Revizyon (2026-11-29):** Ayırtılan slotun zamanı kiranın bitişinden sonraysa worker mesajı bırakır; slot boşa gider ama mesaj iki worker'da işlenmez (K3; senaryo S37).
125	- **Revizyon (2026-11-29, bağımsız inceleme):** Önceki metinde slotlar ayırtıldıktan sonra mesaj başına DB işi yapılıyor, havuz boyutu tanımsız kalıyordu. "En fazla 96" sınırı da sıfır gecikme dalgalanması varsayıyordu (B4). Dağıtım sırası değişti, hız 95/sn'den 90/sn'ye indi ve sınırın dayandığı varsayım açık yazıldı. Zaman `app_now()`'dan okunur (B2).
126	- **Revizyon (2026-11-30, Faz 4 M4):** Uygulamada kesinleşenler. Slot aralığı mikrosaniyeye yukarı yuvarlanır (90/sn'de 11.112 µs). Slot ayırma ifadesi kendi süresini (`clock_timestamp() - now()`) döndürür ve worker bunu beklemeden düşer: satır kilidinde bekleyen bir ifade bütün partiyi geç göndermez. Worker son slot 250 ms'ye yaklaşınca yeniden kiralar, kanal başına en fazla 128 mesaj tutar ve en fazla 64 HTTP isteği açar; gecikme kontrolü bu sınır alındıktan sonra, istekten hemen önce yapılır. İki havuz: kontrol 4 (kiralama, slot, finalizer), sonuç 16. Sağlayıcı istemcisi bağlantı sınırı koymaz ve `net/http`'nin isteği kendiliğinden yeniden göndermesini kapatır (`GetBody` boş): sağlayıcıya her varış, worker'ın kaydettiği bir denemedir.
127	- **Revizyon (2026-11-30, M4 kod incelemesi):** Parti boyu, bir kiraya sığan slot sayısıyla sınırlanır (en az 1, en fazla 64): 30 sn'lik kirada 1/sn'de 23, 2/sn'de 47. Yoksa düşük hızda ayrılan slotların bir kısmı geri verilir ve gerçek hız sınırın çok altında kalırdı (R15d). Kira sonu kontrolü (S37) geç kalıp yeni slot alan istek için de yapılır. Kiralama ifadesi kapanışta da sonuna kadar koşar; kapanış sırasında alınan mesajlar hemen bırakılır. İptal edilen bir ifade yine de commit olmuş olabilirdi; o zaman mesajlar kira dolana kadar bekler ve çökme sayacı artardı (D1).
128	- **İlgili:** R15, R37, Y10.
129	- **Revizyon (2026-12-01, Faz 4 kapanış incelemesinin bulgusu):** Bir slot, istek ve ardından gelebilecek durum sorgusu (son belirsiz denemede, D4) kiranın içinde bitecekse kullanılır: iki zaman aşımı ve yazım için 1 sn. Önceden tek zaman aşımı sayılıyordu; durum sorgusu kiradan taşabilirdi. Parti boyu da buna göre: 30 sn'lik kirada 3/sn'de 56, 2/sn'de 37, 1/sn'de 18 (`TestBatchFitsTheLease`, `TestASlotLeavesRoomForTheStatusQuery`).
130	- **Revizyon (2026-12-01, Faz 5, M4 CI koşuları): worker'ın kendi gönderimleri de aralıklı çıkar.**
131	  - **Bulgu:** M4'ün CI koşusunda (ce6d5c1) demo gönderiminde sağlayıcı bir saniyede 104 SMS isteği kaydetti ve kendi sınırlayıcısı 5'ini 429'la geri çevirdi. send-check'e bizim tarafın tepe değeri eklendikten sonraki koşuda (a1bf432) örnek brief'in SMS'inde bizim taraf bir saniyede 106 istek gönderdi, sağlayıcıya 106 vardı ve 6'sı 429 aldı; tüm seed'in SMS'i 100/100'de, chaos adımları 91–94'te kaldı. İki taraf her satırda eşitti: fazlalık gönderdiğimiz anda oluşuyordu, varışta değil. Kayıp ve çift 0.
132	  - **Neden:** Bir partinin zamanları, slot ayırtma ifadesinin yanıtının geldiği andan sayılır. Yanıt geç gelirse (meşgul makinede commit ya da ağ) parti slotlarından geç çıkar; hemen yanıtlanan sonraki parti onun üstüne biner. Bu, yukarıdaki sınırın kendisidir: ⌊90 × (1 + D)⌋ + 1, D ≈ 180 ms iken 106. CI'da DB tur süresinin dalgalanması varsayılan 100 ms'yi aştı. Yerelde 16 meşgul döngüyle CPU aç bırakıldığında tepe 91'den 94'e çıktı, sınıra yaklaşmadı.
133	  - **Karar:** Her worker kanal başına kendi gönderimlerini yerel bir GCRA ile aralar: bir gönderim, bu worker'ın kanaldaki bir önceki gönderiminden bir aralık (5 ms payla) sonra çıkabilir. Erken kalan gönderim, geç kalan gibi yeni slot alır. Worker paylaşılan takvimin gerisine düşmez; böylece başka bir worker'ın slotlarına da taşmaz. Erken kalan gönderim `scc_send_slot_misses_total`'a sayılır.
134	  - **Test:** `TestASlowReservationReplyDoesNotStackBatches`: 50/sn'de ilk partinin ayırtma yanıtı 200 ms bekletilir. Düzeltmeden önce bir saniyede 61 gönderim ve 61 varış (sınır 51); sonra ≤ 51.
135	  - **Alternatifler (seçilmedi):** Sonraki partiyi öncekinin bitişine kaydırmak tek worker'da yeter, ama worker'ı paylaşılan takvimin gerisinde bırakır; iki worker'da onun geç gönderimleri her parti sınırında öbür worker'ın slotlarına biner. Hızı düşürmek (kullanıcı istemedi). Yerel saati DB saatine en kısa tur süreli örneklerle eşlemek: daha karmaşık, testler DB saatini ileri aldığı için sıçramaları da yönetmek gerekir.
136	  - **Bedel:** Üst üste binen baş yeni slot aldığı için paylaşılan satırdaki eski slotları boşa gider; o an verim, örtüşme kadar düşer (180 ms'de yaklaşık 16 slot).
137	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).
138	
139	## D3 — Çift gönderimin önlenmesi
140	
141	- **Bağlam:** Aynı kişiye aynı mesaj iki kez gitmemeli (R16); retry de var. İki gereksinim, sağlayıcının mesajı kabul edip yanıtın kaybolduğu anda çatışır (Y9).
142	- **Seçenekler:**
143	  - (a) at-least-once + idempotent alıcı;
144	  - (b) at-most-once: zaman aşımında retry yok, `unknown` + mutabakat;
145	  - (c) yalnızca sağlayıcı tarafında tekilleştirme.
146	- **Karar:** (a). Koruma katmanları:
147	  - **DB:** Tekil kısıtlar (kampanya, kanal, alıcı) ve (kampanya, kanal, normalize adres). Gönder CAS'ı ve `INSERT … ON CONFLICT DO NOTHING` aynı transaction'da.
148	  - **Worker:** Sonuç yazımları kira token'ıyla korunur. Mesaj kimliği (kampanya, kanal, alıcı) üzerinden UUIDv5 ile deterministik üretilir ve `Idempotency-Key` olarak kullanılır; satır yeniden oluşturulsa da anahtar aynı kalır. İçerik bir kez render edilip saklanır; her denemede bayt olarak aynı içerik gönderilir. Abonelikten çıkma token'ı da mesaj kimliğinden türetilir (D15); yeniden oluşturulan satır aynı baytları üretir.
149	  - **mock-provider:** Anahtarı alır almaz atomik olarak ayırtır ve kalıcı saklar (Postgres'te `mock_provider` şeması). Yanıtları:
```

### Araç çağrısı: Grep

```
{
 "pattern": "Hız sınırı ile hat",
 "path": "~/Desktop/case_study_claude/docs/architecture.md",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
481:[Omitted long matching line]
```

### Araç çağrısı: Grep

```
{
 "pattern": "scc_send_slot_misses_total",
 "path": "~/Desktop/case_study_claude",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
DECISIONS.md:133:  - **Karar:** Her worker kanal başına kendi gönderimlerini yerel bir GCRA ile aralar: bir gönderim, bu worker'ın kanaldaki bir önceki gönderiminden bir aralık (5 ms payla) sonra çıkabilir. Erken kalan gönderim, geç kalan gibi yeni slot alır. Worker paylaşılan takvimin gerisine düşmez; böylece başka bir worker'ın slotlarına da taşmaz. Erken kalan gönderim `scc_send_slot_misses_total`'a sayılır.
backend/internal/metrics/metrics.go:60:			Name: "scc_send_slot_misses_total", Help: "Sends that woke too late for their slot and took a new one (D2).",
backend/internal/worker/metrics_test.go:118:		return testkit.Scrape(t, s.Worker(0).Metrics).Sum("scc_send_slot_misses_total", "channel", "sms") > 0
docs/api.md:347:| `scc_send_slot_misses_total` | worker | `channel` | Yeni slot alan gönderimler: slotuna geç uyananlar ve worker'ın bir önceki gönderimine bir aralıktan yakın düşenler (D2) |
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/docs/architecture.md",
 "offset": 470,
 "limit": 25,
 "allow_large": true
}
```

#### Araç sonucu

````
470	- **Kira dolumu:** Kirası dolan mesaj yeniden kiralanınca `crash_count` artar. Sayaç 5'e ulaşırsa mesaj "zehirli" sayılır ve belirsiz sonuç kuralıyla `sent` ya da `failed` olur (D1, D4).
471	
472	## 6. Hata noktaları
473	
474	| Nokta | Olası hata | Nasıl ele alınır |
475	|---|---|---|
476	| LLM | Zaman aşımı, 429/529, `refusal`, geçersiz ya da kesik JSON, yorumlanamayan brief | Zaman aşımları: çağrı 30 sn (akışlı içerik çağrısında toplam 90 sn, D23), adım 100 sn; üretim kirası 120 sn. Kendi retry'ımız ≤ 2 (`retry-after`'a uyar, kırpmaz; adımın kalanına sığmıyorsa adım biter; zamanlayıcıyla bekler); onarım ≤ 2; adım başına toplam ≤ 5 çağrı. `max_tokens` geçersiz sayılır, `refusal` durdurur (yedek model açıksa önce o yanıtlar), `uninterpretable` onarılmaz. 400, 401, 402, 403, 404 ve diğer kalıcı durumlar denenmez. Her deneme `llm_calls`'a yazılır; kampanya önceki tutarlı durumunda kalır (R24–R26, R2d; D20). |
477	| İçerik stream'i | Sekme kapanır; proxy tamponlar; düşünme ilk metni geciktirir; akış ortasında hata ya da kopma; model susar; tarayıcı okumayı bırakır | İstek bağlamı iptali LLM çağrısını durdurur: `canceled` kaydı yazılır, kira bırakılır, içerik yazılmaz (R26e, Y13). nginx tamponlaması kapalı; api-smoke ilk ve son bayt arasını ölçer (R7e). Zamanlayıcılar (D23): ilk bayt 20 sn (ping dahil herhangi bir bayt), ilk metin parçasından sonra boşta kalma 15 sn, çağrı başına toplam 90 sn. Akış ortasındaki `error` olayı türüne göre sınıflanır. `message_stop` gelmeden kopan akış `stream_incomplete` olur ve yeniden denenir. Taslak `draft_discarded` ile atılır; yarım metin doğrulanmaz, kaydedilmez (R7d). Yanıta her yazmanın 10 sn süre sınırı var; yazmayı yalnızca istek goroutine'i yapar. Sunucu kapanırken süren akış `UNAVAILABLE` ile biter, hata olarak loglanmaz. |
478	| Postgres | Erişilemez | `/readyz` 503; worker'lar bekler. Sonuç yazımı kira bitene kadar yeniden denenir; bitince mesaj geri alınıp idempotent biçimde yeniden gönderilir (R35e). |
479	| Takılan (zombi) worker | Kirası dolan worker uyanıp daha yeni bir sonucu ezer | Her sonuç yazımı `WHERE lease_token = $t AND status = 'in_flight'` koşuluyla yapılır; 0 satır etkilenirse sonuç atılır. Metrikler (Faz 5) commit'ten sonra artacak. |
480	| Worker çökmesi | Kiralı mesajlar sahipsiz kalır | Kira 30 sn'de dolar ve mesaj yeniden "zamanı gelmiş" sayılır. Kirası dolan mesaj yeniden kiralanınca `crash_count` artar; normal kiralama, retry ve temiz bırakma bu sayacı artırmaz. Sayaç 5'e ulaşınca belirsiz sonuç kuralı uygulanır (D4). Sağlayıcı deneme sayısı çökmeyle değil, sınıflandırılmış sonuçla artar (R35b–c). |
481	| Hız sınırı ile hat | Slotlar düzgün aralıklı ama gönderimler kümelenir (GC, yeni bağlantı, DB tur süresi) | Slot zamanı DB saatinden ve göreli; slotunu 5 ms'den fazla kaçıran gönderim yeni slot alır. Worker'ın kendi gönderimleri de kanal başına bir aralık arayla çıkar (yerel GCRA, 5 ms pay): yanıtı geç gelen ayırtma bir partiyi slotlarından geç gönderirse, sonraki partinin üstüne binen başı yeni slot alır (D2; CI'da bir saniyede 106 istek görülmüştü). Retry'lar da slot alır. İzin kontrolü ve render slottan önce toplu yapılır; slot ile HTTP arasında DB işi yok. Hız 90/sn: gecikme dalgalanması 100 ms'yi aşmadıkça her 1 sn'de en fazla 100 gönderim (D2). Slot ifadesi kendi gecikmesini döndürür; satır kilidinde bekleyen ifade partiyi geç göndermez. Sağlayıcı istemcisi bağlantı sınırı koymaz (sınır istekleri `net/http` içinde bekletip birlikte bırakırdı) ve `net/http`'nin isteği kendiliğinden yeniden göndermesi kapalıdır. Kanıt: sağlayıcının kendi sınırı (100/sn) aşılırsa `rate_limited` 429'u kaydeder; `make send-check` bunun 0 olduğunu ve en yoğun 1 sn'yi denetler (D24). |
482	| Sayı ile oluşan mesaj farkı | Sayım ve kuyruğa alma farklı SQL kullanır; NULL adres ve izinler farklı işlenir; zaman penceresi kayar | Sayım ve kuyruğa alma tek koşul üreticisinden çıkar. NULL adres tekilleştirmeden önce elenir. İzin koşulu `IS TRUE`; ayrı bir "izin bilinmiyor" sepeti tutulur. Test: eşleşen = erişilebilir + Σ hariç; dört farklı kuralda sayım = gönderde dondurulan liste (`TestFrozenAudienceMatchesTheCount`). |
483	| Kampanyanın bitmemesi | Son iki mesaj aynı anda biter, iki worker da diğerini bitmemiş görür; ya da mesajlar henüz oluşmadan kampanya "bitmemiş mesajı yok" görünür | Ayrı, idempotent finalizer süpürmesi (CAS). Finalizer yalnızca `expanded_at`'i dolu kampanyayı tamamlar; veritabanı kısıtı da bunu ister. Genişletme kampanya başına tek transaction'dır, yarıda kalırsa geri alınır ve tekrar yapılır. |
484	| Limitin hatta aşılması | NFD karakterler, altbilgi ya da uzun ad doğrulamadan sonra eklenir | Girdi NFC'ye normalize edilir; kod noktası sayılır. Ortak test vektörleri kullanılır. Kitledeki en uzun değerler ve altbilgiyle render edilmiş hâl onayda doğrulanır (Y4). Gönderimde mesaj başına son kontrol Y4'teki sırayla yapılır: aşan alıcı için önce değişkenin geri dönüş metni kullanılır; o da aşarsa `failed(render_limit)`. |
485	| Sağlayıcı | 5xx, gecikme, 429, kabulden sonra zaman aşımı | Hata sınıfları ayrılır; bağlantı hataları da deneme sayılır. Backoff + jitter; 429'da max(`Retry-After`, backoff), toplam bekleme en fazla 5 dk. Retry'larda aynı anahtar ve aynı baytlar gönderilir; aynı anahtara farklı içerik 422'si `failed(payload_mismatch)` olur (R17, Y9). `Retry-After` yanıtın `Date` başlığına göre okunur; 409 (anahtar işleniyor) belirsiz sayılır; durum sorgusu slot almaz. |
486	| Sağlayıcı tamamen kapalı | Uzun kesinti | Bağlantı hataları deneme sayıldığı için backoff büyür; ilk hatadan son denemeye 50–75 sn. Sonra `failed`, kampanya `completed_with_failures` (R35d, R35f). |
487	| Canlı akış kopması | Backend yeniden başlarken proxy 502 döner; tarayıcının EventSource'u 200 dışı yanıtta yeniden bağlanmayı bırakır | Küçük bir sarmalayıcı backoff ile yeniden bağlanır; ilk olay tam anlık görüntüdür (R20d). |
488	| Başlatma sırası | Şema yokken servis başlar | compose'ta `service_completed_successfully` bağımlılığı. |
489	
490	## 7. Güvenlik sınırları
491	
492	Güvenilmeyen her girdi bir sınırdan geçerken kontrol edilir; hiçbir garanti prompt'a ya da arayüze dayanmaz. Uygulama girişi yok (Y1); sınır yerel demodur (D10).
493	
494	```mermaid
````

### Araç çağrısı: Grep

```
{
 "pattern": "R15|R37|Y10",
 "path": "~/Desktop/case_study_claude/docs/requirements.md",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
55:[Omitted long matching line]
92:| R37 | NF | Ölçeklenebilirlik | (a) Kitle sayımı ve kuyruğa alma DB içinde toplu yapılır (alıcılar uygulama belleğine tek tek yüklenmez); çoklu worker davranışı DECISIONS.md'de açıklanır; (b) `SEED_USERS=100000` ile sayım ≤ 2 sn, kuyruğa alma ≤ 30 sn; ölçülüp README'ye yazılır; (c) 2 worker replikasıyla R15 ve R16 testleri geçer | B §Mimari ("ölçeklenebilirlik"); C §İş bağlamı ("milyonlarca kişiye") | ◆ | MVP (a); Bonus (b, c) | açık |
135:- **◆ Tamamen B'den gelenler:** R12 (AI içerik doğruluğu), R26 (LLM API hatalarına dayanıklılık), R30 (AI çıktısının güvenli işlenmesi), R31 (kanonik değerler), R33 (eşzamanlılık ve tekrar eden istekler), R35 (çökme/yeniden başlatma), R36 (güvenlik; C yalnızca key'in `.env`'de tutulmasını söylüyor), R37 (ölçeklenebilirlik), R41 (dil kuralları), R45 (olumsuz senaryo testleri), R48 (AI araç yönergeleri), R49 (dokümandaki komutların çalışması); bonus adayları R56–R58, R60.
164:| Y10 | 100 msg/sn nasıl ölçülür, kapsamı ne | Kayan 1 sn pencere; retry'lar dahil tüm sağlayıcı çağrıları; tüm kampanyalar ve worker örnekleri için ortak (kanal = sağlayıcı hesabı); kampanyalar arası sıra FIFO | Takvim saniyesi kovaları; kampanya başına ya da worker başına limit | R15, R37 | Kabul (öneri) |
165:| Y11 | 429 davranışı | 429 alan mesaj `Retry-After` sonrasına ertelenir (mesaj bazlı); kanal hızı 100/sn'de kalır; uyarlamalı yavaşlama Bonus | 429'da tüm kanalı `Retry-After` süresince durdurmak (rastgele 429'larda verimi çökertebilir) | R15, R17 | Kabul (öneri) |
188:| Mimari ve kararlar | %20 | R34, R37a, R40, R47, R61 | Gereksiz bileşen yok; her kararın gerekçesi DECISIONS.md'de |
200:  6. Diğerleri: R57, R58, R60, R37b–c, R32d, R36g, R8e.
224:[Omitted long matching line]
437:| **R15** | kısmi | Mekanizma ve (d): TestSlotsAreSpaced, TestBatchFitsTheLease, TestTwoWorkersShareTheLimit, send-check'te tepe ≤ 100. (a)–(c) Faz 5. |
465:  - Gereksinimler: R14c, R15a–c, R16c (çökme), R17f (worker düzeyinde bağlantı hatası), R17g (head-of-line testi), R20d (yığın testi), R22 (`/metrics`), R26f, R28d, R32a (gecikme ve token testi), R35, R37, R38b (log alanları testi), R40c, R45.
499:| Gönderim: asenkron, 100/sn/kanal | R14, R15 |
522:| Mimari: uyum, sorumluluk ayrımı, güvenlik, ölçeklenebilirlik, sürdürülebilirlik, sadelik, alternatifler | R36, R37, R40, R47 |
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/docs/requirements.md",
 "offset": 55,
 "limit": 1,
 "allow_large": true
}
```

#### Araç sonucu

```
55	| R15 | F | Kanal başına saniyede en fazla **100** mesaj | (a) Kanal başına sağlayıcı çağrısı (retry'lar dahil) herhangi bir kayan 1 sn pencerede ≤ 100; gönderici zaman damgalarıyla ölçülür, mock provider kaydıyla çapraz kontrol edilir; hata enjeksiyonu kapalıyken mock'un kendi hız sınırından gelen 429 sayısı 0; (b) limit tüm kampanyalar ve worker örnekleri için ortak (Y10): aynı anda 2 kampanya çalışırken de kanal toplamı ≤ 100/sn; (c) hata enjeksiyonu kapalıyken 2.000 mesajlık kanal ortalama ≥ 80 msg/sn ile tamamlanır (limitleyici gereksiz tutucu değil); (d) limit env ile yapılandırılır, testler düşük limitle de koşabilir | C §Gönderim; (b–d) T | | MVP | kısmi |
```

### Araç çağrısı: Glob

```
{
 "pattern": "backend/internal/dispatch/*.go",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
backend/internal/dispatch/state.go
backend/internal/dispatch/resolve.go
backend/internal/dispatch/enqueue.go
backend/internal/dispatch/classify.go
backend/internal/dispatch/queue.go
backend/internal/dispatch/prepare.go
backend/internal/dispatch/classify_test.go
backend/internal/dispatch/results.go
backend/internal/dispatch/queue_test.go
backend/internal/dispatch/ratelimit.go
backend/internal/dispatch/export_test.go
backend/internal/dispatch/dispatcher.go
backend/internal/dispatch/pacing_test.go
```

### Araç çağrısı: Grep

```
{
 "pattern": "func Test(SlotsAreSpaced|TwoWorkersShareTheLimit|BatchFitsTheLease|ASlotLeavesRoomForTheStatusQuery|ALateSend|.*Slot.*)\\(",
 "path": "~/Desktop/case_study_claude/backend",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/dispatch/classify_test.go:161:func TestBatchFitsTheLease(t *testing.T) {
backend/internal/dispatch/classify_test.go:178:func TestASlotLeavesRoomForTheStatusQuery(t *testing.T) {
backend/internal/dispatch/queue_test.go:158:func TestSlotsAreSpaced(t *testing.T) {
backend/internal/worker/metrics_test.go:112:func TestSlotMissesAreCounted(t *testing.T) {
backend/internal/worker/worker_test.go:230:func TestTwoWorkersShareTheLimit(t *testing.T) {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/worker/metrics_test.go"
}
```

#### Araç sonucu

```
1	package worker_test
2	
3	import (
4		"context"
5		"testing"
6		"time"
7	
8		"scc/internal/dispatch"
9		"scc/internal/testdb"
10		"scc/internal/testkit"
11	)
12	
13	type group struct {
14		labels []string
15		n      int
16	}
17	
18	// groups runs a GROUP BY query whose last column is the count.
19	func groups(t *testing.T, d *testdb.DB, sql string, args ...any) []group {
20		t.Helper()
21		rows, err := d.Admin.Query(context.Background(), sql, args...)
22		if err != nil {
23			t.Fatal(err)
24		}
25		defer rows.Close()
26		var out []group
27		for rows.Next() {
28			vals, err := rows.Values()
29			if err != nil {
30				t.Fatal(err)
31			}
32			g := group{n: int(vals[len(vals)-1].(int64))}
33			for _, v := range vals[:len(vals)-1] {
34				g.labels = append(g.labels, v.(string))
35			}
36			out = append(out, g)
37		}
38		if err := rows.Err(); err != nil {
39			t.Fatal(err)
40		}
41		return out
42	}
43	
44	// R22c, Y20, D25: after a campaign sent under the default fault injection,
45	// the worker's counters equal what the database recorded: attempts by
46	// outcome and provider status, retries, final statuses with their reasons,
47	// and the queue gauges.
48	func TestWorkerMetricsMatchTheDatabase(t *testing.T) {
49		d := testdb.Seeded(t)
50		s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: testkit.DefaultFaults(), Dispatch: fast, FastForward: true})
51		id := testkit.SendingCampaign(t, s.Stack, []string{"sms", "email"}, testkit.SampleRule)
52		waitDone(t, d, id, 60*time.Second)
53		// A counter moves right after its write commits; the campaign can
54		// complete in between, so wait for the last one.
55		messages := count(t, d, `SELECT count(*) FROM messages`)
56		var m testkit.Metrics
57		waitFor(t, "every final status counted", 2*time.Second, func() bool {
58			m = testkit.Scrape(t, s.Worker(0).Metrics)
59			return int(m.Sum("scc_messages_finished_total")) == messages
60		})
61	
62		total := 0
63		for _, g := range groups(t, d, `SELECT channel, outcome, count(*) FROM send_attempts GROUP BY 1, 2`) {
64			total += g.n
65			if got := m.Sum("scc_send_attempts_total", "channel", g.labels[0], "outcome", g.labels[1]); int(got) != g.n {
66				t.Errorf("attempts %v: metric %v, database %d", g.labels, got, g.n)
67			}
68		}
69		if total == 0 || int(m.Sum("scc_send_attempts_total")) != total {
70			t.Errorf("attempts: metric %v, database %d", m.Sum("scc_send_attempts_total"), total)
71		}
72		for _, g := range groups(t, d, `SELECT channel, coalesce(http_status::text, 'none'), count(*) FROM send_attempts GROUP BY 1, 2`) {
73			if got := m.Sum("scc_provider_responses_total", "channel", g.labels[0], "code", g.labels[1]); int(got) != g.n {
74				t.Errorf("provider responses %v: metric %v, database %d", g.labels, got, g.n)
75			}
76		}
77		if int(m.Sum("scc_provider_responses_total")) != total {
78			t.Errorf("provider responses: metric %v, attempts %d", m.Sum("scc_provider_responses_total"), total)
79		}
80		if int(m.Sum("scc_send_attempt_duration_seconds")) != total {
81			t.Errorf("duration observations %v, attempts %d", m.Sum("scc_send_attempt_duration_seconds"), total)
82		}
83		for _, g := range groups(t, d, `SELECT channel, status, coalesce(reason, ''), count(*) FROM messages GROUP BY 1, 2, 3`) {
84			if got := m.Sum("scc_messages_finished_total", "channel", g.labels[0], "status", g.labels[1], "reason", g.labels[2]); int(got) != g.n {
85				t.Errorf("finished %v: metric %v, database %d", g.labels, got, g.n)
86			}
87		}
88		for _, g := range groups(t, d, `SELECT channel, status, count(*) FROM messages GROUP BY 1, 2`) {
89			if got := m.Sum("scc_messages", "channel", g.labels[0], "status", g.labels[1]); int(got) != g.n {
90				t.Errorf("gauge %v: %v, database %d", g.labels, got, g.n)
91			}
92		}
93		if int(m.Sum("scc_messages")) != messages {
94			t.Errorf("gauge total %v, messages %d", m.Sum("scc_messages"), messages)
95		}
96		// Every attempt but the one that ended a message scheduled a retry.
97		for _, g := range groups(t, d, `SELECT channel, sum(attempts - 1)::bigint FROM messages WHERE attempts > 0 GROUP BY 1`) {
98			if got := m.Sum("scc_send_retries_total", "channel", g.labels[0]); int(got) != g.n {
99				t.Errorf("retries %s: metric %v, database %d", g.labels[0], got, g.n)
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

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/worker/worker_test.go",
 "offset": 180,
 "limit": 140
}
```

#### Araç sonucu

```
180		check(t, d, id)
181	}
182	
183	// D4, S27: a different body under a key the provider already accepted is our
184	// bug: failed(payload_mismatch), never retried.
185	func TestPayloadMismatchIsOurError(t *testing.T) {
186		d := testdb.Seeded(t)
187		s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(nil), Dispatch: fast, NoWorker: true})
188		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
189		ctx := context.Background()
190		if _, err := d.Admin.Exec(ctx, `INSERT INTO mock_provider.reservations
191			(key, channel, payload_hash, reservation_token, status, reserved_at, to_address, payload, provider_message_id, accepted_at)
192			SELECT id::text, 'sms', sha256('other'::bytea), gen_random_uuid(), 'accepted', clock.app_now(), address_norm, '{}', 'pm_x', clock.app_now()
193			FROM messages WHERE campaign_id = $1 ORDER BY id LIMIT 1`, id); err != nil {
194			t.Fatal(err)
195		}
196		s2 := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(nil), Dispatch: fast})
197		_ = s2
198		if st := waitDone(t, d, id, 30*time.Second); st != "completed_with_failures" {
199			t.Fatalf("status %s", st)
200		}
201		if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'failed'
202			AND reason = 'payload_mismatch' AND attempts = 1`, id); n != 1 {
203			t.Fatalf("%d payload mismatches", n)
204		}
205	}
206	
207	// R35a, S19: on shutdown the worker stops leasing, lets the requests in
208	// flight finish and gives the waiting messages back as they were.
209	func TestShutdownReleasesWaitingMessages(t *testing.T) {
210		d := testdb.Seeded(t)
211		s := testkit.StartFullStack(t, d, testkit.FullOptions{Dispatch: func(c *dispatch.Config) { c.Rate = 20 }})
212		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
213		waitCount(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'sent'`, id)
214		s.StopWorker()
215		if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'in_flight'`, id); n != 0 {
216			t.Fatalf("%d messages left in flight", n)
217		}
218		sent := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'sent'`, id)
219		back := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'pending' AND attempts = 0 AND crash_count = 0`, id)
220		total := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1`, id)
221		if sent == 0 || sent+back != total {
222			t.Fatalf("sent %d, back %d, total %d", sent, back, total)
223		}
224	}
225	
226	// R15a, R15b, Y10: two workers share one limit per channel: neither our
227	// side (when the requests left) nor the provider (when they arrived) sees
228	// more than rate+1 requests in any 1 s window, and the provider never says
229	// "too fast".
230	func TestTwoWorkersShareTheLimit(t *testing.T) {
231		d := testdb.Seeded(t)
232		slow := func(c *dispatch.Config) { c.Rate, c.Batch, c.MaxOutstanding = 20, 4, 8 }
233		s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: mockprovider.Config{RateLimit: 22}, Dispatch: slow, Workers: 2})
234		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, `{"conditions":[{"field":"city","op":"in","values":["trabzon"]},
235			{"field":"purchase_count","op":"gte","value":1,"window_days":30}]}`)
236		if st := waitDone(t, d, id, 30*time.Second); st != "completed" {
237			t.Fatalf("status %s", st)
238		}
239		for _, c := range check(t, d, id) {
240			if c.SentPeak > 21 || c.Peak > 21 || c.Total < 20 {
241				t.Fatalf("peak sent %d, arrived %d for %d messages at 20/s", c.SentPeak, c.Peak, c.Total)
242			}
243		}
244	}
245	
246	// D4, R6c, D24: the recipients withdraw while their first attempt is lost
247	// after the provider accepted it. They are not sent to again, and what the
248	// provider accepted counts as sent: the dashboard and the provider agree.
249	func TestWithdrawalAfterAnAmbiguousAttemptKeepsTheProviderRecord(t *testing.T) {
250		d := testdb.Seeded(t)
251		var once sync.Once
252		plan := func(key string, attempt int) mockprovider.Fault {
253			once.Do(func() {
254				if _, err := d.Admin.Exec(context.Background(), `UPDATE users SET sms_consent = false WHERE city_code = 'istanbul'`); err != nil {
255					t.Error(err)
256				}
257			})
258			if attempt == 1 {
259				return mockprovider.FaultTimeout
260			}
261			return mockprovider.FaultNone
262		}
263		s := testkit.StartFullStack(t, d, testkit.FullOptions{
264			Provider: func() mockprovider.Config { c := scripted(plan); c.HoldMax = time.Second; return c }(),
265			Dispatch: fastTimeout, FastForward: true,
266		})
267		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
268		if st := waitDone(t, d, id, 60*time.Second); st != "completed" {
269			t.Fatalf("status %s", st)
270		}
271		check(t, d, id)
272		if n := count(t, d, `SELECT count(*) FROM (SELECT key FROM mock_provider.request_log GROUP BY key HAVING count(*) > 1) k`); n != 0 {
273			t.Fatalf("%d keys sent again after the recipient withdrew", n)
274		}
275		sent := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'sent' AND ambiguous AND attempts = 1`, id)
276		skipped := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'skipped' AND reason = 'no_consent'`, id)
277		if sent == 0 || skipped == 0 || sent+skipped != count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1`, id) {
278			t.Fatalf("sent %d, skipped %d", sent, skipped)
279		}
280	}
281	
282	// D1, D4, S38: a message that crashed five times while in flight is not sent
283	// again: the provider's record of its key settles it, and no attempt is
284	// counted.
285	func TestCrashedTooOftenIsNotSentAgain(t *testing.T) {
286		d := testdb.Seeded(t)
287		s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(nil), Dispatch: fast, NoWorker: true})
288		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
289		ctx := context.Background()
290		var accepted, unknown string
291		if err := d.Admin.QueryRow(ctx, `SELECT (array_agg(id::text ORDER BY id))[1], (array_agg(id::text ORDER BY id))[2]
292			FROM messages WHERE campaign_id = $1`, id).Scan(&accepted, &unknown); err != nil {
293			t.Fatal(err)
294		}
295		both := []string{accepted, unknown}
296		// Both were in flight four times when a worker died; the provider has
297		// the first one.
298		if _, err := d.Admin.Exec(ctx, `UPDATE messages SET status = 'in_flight', lease_token = gen_random_uuid(),
299			crash_count = 4, attempts = 1, ambiguous = true, first_attempt_at = clock.app_now(),
300			next_attempt_at = clock.app_now() - interval '1 second' WHERE id = ANY($1::uuid[])`, both); err != nil {
301			t.Fatal(err)
302		}
303		if _, err := d.Admin.Exec(ctx, `INSERT INTO mock_provider.reservations
304			(key, channel, payload_hash, reservation_token, status, reserved_at, to_address, payload, provider_message_id, accepted_at)
305			SELECT id::text, 'sms', sha256('x'::bytea), gen_random_uuid(), 'accepted', clock.app_now(), address_norm, '{}', 'pm_crashed', clock.app_now()
306			FROM messages WHERE id = $1`, accepted); err != nil {
307			t.Fatal(err)
308		}
309		_ = testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(nil), Dispatch: fast})
310		if st := waitDone(t, d, id, 30*time.Second); st != "completed_with_failures" {
311			t.Fatalf("status %s", st)
312		}
313		if n := count(t, d, `SELECT count(*) FROM messages WHERE id = $1 AND status = 'sent'
314			AND provider_message_id = 'pm_crashed' AND attempts = 1 AND crash_count = 5`, accepted); n != 1 {
315			t.Fatal("the accepted message is not settled as sent")
316		}
317		if n := count(t, d, `SELECT count(*) FROM messages WHERE id = $1 AND status = 'failed'
318			AND reason = 'exhausted' AND attempts = 1`, unknown); n != 1 {
319			t.Fatal("the message the provider does not know is not failed(exhausted)")
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/worker/worker_test.go",
 "offset": 1,
 "limit": 180
}
```

#### Araç sonucu

```
1	package worker_test
2	
3	import (
4		"context"
5		"strings"
6		"sync"
7		"testing"
8		"time"
9	
10		"scc/internal/dispatch"
11		"scc/internal/mockprovider"
12		"scc/internal/testdb"
13		"scc/internal/testkit"
14	)
15	
16	// fast is a dispatcher for scripted tests: a high rate, and a provider
17	// timeout well above the mock's answer time even on a loaded CI runner
18	// with the race detector, so that no answer the test scripted turns into an
19	// ambiguous timeout and an extra attempt.
20	func fast(c *dispatch.Config) {
21		c.Rate = 1000
22		c.ProviderTimeout = 2 * time.Second
23	}
24	
25	// fastTimeout is fast for the tests whose provider holds its answer on
26	// purpose (FaultTimeout): the client gives up after 300 ms.
27	func fastTimeout(c *dispatch.Config) {
28		fast(c)
29		c.ProviderTimeout = 300 * time.Millisecond
30	}
31	
32	// scripted is a provider that follows plan and has no limit of its own: the
33	// scripted tests send far faster than 100/s on purpose.
34	func scripted(plan func(string, int) mockprovider.Fault) mockprovider.Config {
35		return mockprovider.Config{Plan: plan, RateLimit: 1 << 20}
36	}
37	
38	func count(t *testing.T, d *testdb.DB, sql string, args ...any) int {
39		t.Helper()
40		var n int
41		if err := d.Admin.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
42			t.Fatal(err)
43		}
44		return n
45	}
46	
47	// waitDone waits until the campaign leaves sending.
48	func waitDone(t *testing.T, d *testdb.DB, id string, within time.Duration) string {
49		t.Helper()
50		deadline := time.Now().Add(within)
51		for time.Now().Before(deadline) {
52			var status string
53			if err := d.Admin.QueryRow(context.Background(), `SELECT status FROM campaigns WHERE id = $1`, id).Scan(&status); err != nil {
54				t.Fatal(err)
55			}
56			if strings.HasPrefix(status, "completed") {
57				return status
58			}
59			time.Sleep(50 * time.Millisecond)
60		}
61		t.Fatalf("campaign %s still sending after %v", id, within)
62		return ""
63	}
64	
65	// waitCount waits until a count query with the campaign id gives at least one.
66	func waitCount(t *testing.T, d *testdb.DB, sql, id string) {
67		t.Helper()
68		deadline := time.Now().Add(10 * time.Second)
69		for time.Now().Before(deadline) {
70			if count(t, d, sql, id) > 0 {
71				return
72			}
73			time.Sleep(10 * time.Millisecond)
74		}
75		t.Fatalf("still nothing after 10 s: %s", sql)
76	}
77	
78	func check(t *testing.T, d *testdb.DB, id string) []testkit.ChannelCheck {
79		t.Helper()
80		cs := testkit.SendCheck(t, d.Admin, id)
81		for _, c := range cs {
82			if c.Sent != c.Accepted || c.DuplicateAddresses != 0 || c.DoubleAccept != 0 || c.RateLimited != 0 || c.Requests != c.Attempts {
83				t.Errorf("send-check %+v", c)
84			}
85			// Our side of the 1 s window is measured wherever anything was
86			// sent (the tests run faster than 90/s; the limit itself is checked
87			// in TestTwoWorkersShareTheLimit).
88			if c.Attempts > 0 && c.SentPeak < 1 {
89				t.Errorf("send-check our peak %d: %+v", c.SentPeak, c)
90			}
91		}
92		return cs
93	}
94	
95	// S24, R17f: N 5xx failures, then success: sent after N+1 attempts,
96	// every attempt recorded.
97	func TestRetryUntilSent(t *testing.T) {
98		d := testdb.Seeded(t)
99		plan := func(key string, attempt int) mockprovider.Fault {
100			if attempt <= 2 {
101				return mockprovider.Fault5xx
102			}
103			return mockprovider.FaultNone
104		}
105		s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(plan), Dispatch: fast, FastForward: true})
106		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
107		if st := waitDone(t, d, id, 30*time.Second); st != "completed" {
108			t.Fatalf("status %s", st)
109		}
110		if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND (status <> 'sent' OR attempts <> 3)`, id); n != 0 {
111			t.Fatalf("%d messages not sent at the third attempt", n)
112		}
113		cs := check(t, d, id)
114		if cs[0].Attempts != 3*cs[0].Total {
115			t.Fatalf("%d attempts recorded for %d messages", cs[0].Attempts, cs[0].Total)
116		}
117	}
118	
119	// R17f, R35f: a provider that always fails: failed(exhausted) at the sixth
120	// attempt, the campaign completes with failures; nothing loops.
121	func TestPermanentFailureStopsAtSix(t *testing.T) {
122		d := testdb.Seeded(t)
123		plan := func(string, int) mockprovider.Fault { return mockprovider.Fault5xx }
124		s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(plan), Dispatch: fast, FastForward: true})
125		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
126		if st := waitDone(t, d, id, 60*time.Second); st != "completed_with_failures" {
127			t.Fatalf("status %s", st)
128		}
129		if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1
130			AND NOT (status = 'failed' AND reason = 'exhausted' AND attempts = 6)`, id); n != 0 {
131			t.Fatalf("%d messages not failed(exhausted) at six", n)
132		}
133	}
134	
135	// S25, R17b, Y11: after a 429 the next attempt waits at least Retry-After.
136	func TestRetryAfterIsHonored(t *testing.T) {
137		d := testdb.Seeded(t)
138		plan := func(key string, attempt int) mockprovider.Fault {
139			if attempt == 1 {
140				return mockprovider.Fault429
141			}
142			return mockprovider.FaultNone
143		}
144		s := testkit.StartFullStack(t, d, testkit.FullOptions{
145			Provider: func() mockprovider.Config { c := scripted(plan); c.RetryAfter = 20 * time.Second; return c }(),
146			Dispatch: fast, FastForward: true,
147		})
148		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
149		if st := waitDone(t, d, id, 30*time.Second); st != "completed" {
150			t.Fatalf("status %s", st)
151		}
152		if n := count(t, d, `SELECT count(*) FROM send_attempts a JOIN send_attempts b ON b.message_id = a.message_id AND b.attempt = 2
153			WHERE a.campaign_id = $1 AND a.attempt = 1 AND b.started_at - a.started_at < interval '20 seconds'`, id); n != 0 {
154			t.Fatalf("%d messages retried before Retry-After", n)
155		}
156		if n := count(t, d, `SELECT count(*) FROM send_attempts WHERE campaign_id = $1 AND attempt = 1 AND http_status = 429`, id); n == 0 {
157			t.Fatal("no 429 at all")
158		}
159	}
160	
161	// D4, S23, S28: an answer that never comes after the provider accepted: the
162	// retries are ambiguous, and when they run out the provider's record decides:
163	// sent, accepted once.
164	func TestAmbiguousOutcomeResolution(t *testing.T) {
165		d := testdb.Seeded(t)
166		plan := func(string, int) mockprovider.Fault { return mockprovider.FaultTimeout }
167		s := testkit.StartFullStack(t, d, testkit.FullOptions{
168			Provider: func() mockprovider.Config { c := scripted(plan); c.HoldMax = time.Second; return c }(),
169			Dispatch: fastTimeout, FastForward: true,
170		})
171		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, `{"conditions":[{"field":"city","op":"in","values":["trabzon"]},
172			{"field":"purchase_count","op":"gte","value":1,"window_days":30}]}`)
173		if st := waitDone(t, d, id, 60*time.Second); st != "completed" {
174			t.Fatalf("status %s", st)
175		}
176		if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1
177			AND NOT (status = 'sent' AND attempts = 6 AND ambiguous)`, id); n != 0 {
178			t.Fatalf("%d messages not settled as sent after six ambiguous attempts", n)
179		}
180		check(t, d, id)
```

### Araç çağrısı: Glob

```
{
 "pattern": "backend/internal/testkit/*",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
backend/internal/testkit/sample_brief.sql
backend/internal/testkit/testkit.go
backend/internal/testkit/testkit_test.go
backend/internal/testkit/proxy_test.go
backend/internal/testkit/metrics.go
backend/internal/testkit/send.go
backend/internal/testkit/proxy.go
backend/internal/testkit/full.go
backend/internal/testkit/stack.go
backend/internal/testkit/send_check.sql
backend/internal/testkit/sendcheck.go
```

### Araç çağrısı: Grep

```
{
 "pattern": "Sent\\b|Sent =|Sent:|WroteRequest|GotConn|httptrace",
 "path": "~/Desktop/case_study_claude/backend/internal/provider",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/provider/client.go:14:	"net/http/httptrace"
backend/internal/provider/client.go:40:	Sent       time.Time // when the request's headers were written; zero when it never went out
backend/internal/provider/client.go:92:	trace := &httptrace.ClientTrace{
backend/internal/provider/client.go:96:		WroteRequest: func(info httptrace.WroteRequestInfo) {
backend/internal/provider/client.go:102:	req, err := http.NewRequestWithContext(httptrace.WithClientTrace(ctx, trace), http.MethodPost,
backend/internal/provider/client.go:114:		r.Sent = time.Unix(0, ns)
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
 "file_path": "~/Desktop/case_study_claude/backend/internal/testkit/sendcheck.go"
}
```

#### Araç sonucu

```
1	package testkit
2	
3	import (
4		"context"
5		_ "embed" // the send-check query
6		"testing"
7	
8		"github.com/jackc/pgx/v5/pgxpool"
9	)
10	
11	// SendCheckSQL is the send-check query, shared with scripts/send-check.sh.
12	//
13	//go:embed send_check.sql
14	var SendCheckSQL string
15	
16	// ChannelCheck is one channel's line of the send-check.
17	type ChannelCheck struct {
18		Channel                          string
19		Status                           string
20		Total, Sent, Accepted            int
21		DuplicateAddresses, DoubleAccept int
22		Requests, Attempts               int
23		RateLimited, Fault429, Peak      int
24		// SentPeak is Peak over our side: requests by the moment they left the
25		// worker, in any 1 s window.
26		SentPeak int
27	}
28	
29	// SendCheck runs the send-check of a campaign as the admin role.
30	func SendCheck(t testing.TB, admin *pgxpool.Pool, campaignID string) []ChannelCheck {
31		t.Helper()
32		ctx := context.Background()
33		conn, err := admin.Acquire(ctx)
34		if err != nil {
35			t.Fatal(err)
36		}
37		defer conn.Release()
38		if _, err := conn.Exec(ctx, "SELECT set_config('scc.check_campaign', $1, false)", campaignID); err != nil {
39			t.Fatal(err)
40		}
41		rows, err := conn.Query(ctx, SendCheckSQL)
42		if err != nil {
43			t.Fatalf("send-check: %v", err)
44		}
45		defer rows.Close()
46		var out []ChannelCheck
47		for rows.Next() {
48			var c ChannelCheck
49			if err := rows.Scan(&c.Channel, &c.Status, &c.Total, &c.Sent, &c.Accepted, &c.DuplicateAddresses,
50				&c.DoubleAccept, &c.Requests, &c.Attempts, &c.RateLimited, &c.Fault429, &c.Peak, &c.SentPeak); err != nil {
51				t.Fatal(err)
52			}
53			out = append(out, c)
54		}
55		if err := rows.Err(); err != nil {
56			t.Fatal(err)
57		}
58		return out
59	}
60	
```

### Araç çağrısı: Grep

```
{
 "pattern": "Started|started_at",
 "path": "~/Desktop/case_study_claude/backend/internal/dispatch/results.go",
 "output_mode": "content",
 "-n": true,
 "-C": 3
}
```

#### Araç sonucu

```
15-	Ambiguous    bool
16-	ProviderID   string
17-	Delay        time.Duration // retry delay
18:	Started      time.Time     // when the request left: started_at (R15a)
19-	Latency      time.Duration
20-	HTTPStatus   int
21-	Outcome      string // send_attempts outcome
--
69-		WHERE id = $1::uuid AND lease_token = $2::uuid AND status = ANY($15::text[])
70-		RETURNING id, campaign_id, channel, attempts),
71-	ins AS (
72:		INSERT INTO send_attempts (message_id, attempt, campaign_id, channel, started_at, latency_ms, http_status,
73-			outcome, provider_code)
74-		SELECT id, attempts, campaign_id, channel, $9::timestamptz + `+skewSQL+`, $11, $12, $13, $14
75-		FROM upd WHERE $5
76-		RETURNING 1)
77-	SELECT (SELECT count(*) FROM upd)::int`,
78-		f.ID, f.Token, string(Target(a)), reason, f.Attempted, f.Ambiguous, nullable(f.ProviderID),
79:		f.Delay.Microseconds(), f.Started, nullable(f.LastError),
80-		f.Latency.Milliseconds(), httpStatus, nullable(f.Outcome), nullable(f.ProviderCode), sources(a)).Scan(&n)
81-	if err != nil {
82-		return false, fmt.Errorf("write result: %w", err)
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/testkit/full.go"
}
```

#### Araç sonucu

```
1	package testkit
2	
3	import (
4		"cmp"
5		"context"
6		"log/slog"
7		"net"
8		"net/http"
9		"net/http/httptest"
10		"net/url"
11		"strconv"
12		"sync"
13		"testing"
14		"time"
15	
16		"scc/internal/api"
17		"scc/internal/campaign"
18		"scc/internal/dispatch"
19		"scc/internal/llmprovider"
20		"scc/internal/mockprovider"
21		"scc/internal/provider"
22		"scc/internal/testdb"
23		"scc/internal/worker"
24	)
25	
26	// FullOptions configure the sending side of StartFullStack.
27	type FullOptions struct {
28		Options
29		// Provider is the mock provider's behavior; the zero value injects no
30		// faults, answers in 1–5 ms and keeps its own limit of 100/s.
31		Provider mockprovider.Config
32		// Dispatch adjusts the worker's configuration (rate, timeouts …).
33		Dispatch func(*dispatch.Config)
34		// FastForward moves the SQL clock to the next retry while nothing is in
35		// flight, so backoffs and Retry-After pass without waiting (D9).
36		FastForward bool
37		// NoWorker starts everything but the worker; Workers starts more than one.
38		NoWorker bool
39		Workers  int
40		// WorkerLog is the workers' logger (default: discard).
41		WorkerLog *slog.Logger
42		// ResultsConns is the size of each worker's result pool (default 8).
43		ResultsConns int32
44		// Proxied puts a cuttable TCP proxy in front of the api's database and
45		// in front of each worker's database and provider connections, so tests
46		// can simulate outages and kill -9 (D26).
47		Proxied bool
48	}
49	
50	// DefaultFaults is the mock provider's compose behavior (R18f: 5 % 5xx, 3 %
51	// 429, 1 % timeout after acceptance) with test-sized latency.
52	func DefaultFaults() mockprovider.Config {
53		return mockprovider.Config{Percent5xx: 5, Percent429: 3, PercentTimeout: 1, Seed: 20261128, RateLimit: 100}
54	}
55	
56	// FullStack is the api, mock-llm, mock-provider and worker in process (R44).
57	type FullStack struct {
58		Stack
59		ProviderURL string
60		// APIDB is the proxy in front of the api's database (Proxied only).
61		APIDB      *Proxy
62		workers    *[]*Worker
63		mu         *sync.Mutex
64		stopWorker func()
65		start      func(t testing.TB) *Worker
66		restartAPI func(t testing.TB) string
67	}
68	
69	// RestartAPI stops the api (open streams are cut) and starts a new one over
70	// the same database, the way `docker compose restart api` does; it returns
71	// the new base URL (S32).
72	func (s FullStack) RestartAPI(t testing.TB) string {
73		t.Helper()
74		return s.restartAPI(t)
75	}
76	
77	// Worker is one worker of the stack.
78	type Worker struct {
79		// DB and Provider are the proxies in front of the worker's database and
80		// provider connections (Proxied only).
81		DB, Provider *Proxy
82		// Metrics serves the worker's /metrics.
83		Metrics http.Handler
84		cancel  context.CancelFunc
85		done    chan struct{}
86	}
87	
88	// Crash stops the worker the way kill -9 does: its proxies are cut first,
89	// so nothing it does afterwards reaches the database or the provider, and
90	// its leases are left to expire (S12–S14, R35b). Requires Proxied.
91	func (w *Worker) Crash() {
92		if w.DB == nil {
93			panic("testkit: Crash needs FullOptions.Proxied")
94		}
95		// Closed, not cut: the crashed worker's goroutines may keep trying until
96		// their lease ends, and nothing they do may ever land (kill -9).
97		w.DB.Close()
98		w.Provider.Close()
99		w.cancel()
100		<-w.done
101	}
102	
103	// Stop shuts the worker down the way SIGTERM does and waits for it.
104	func (w *Worker) Stop() {
105		w.cancel()
106		<-w.done
107	}
108	
109	// Worker returns the i-th started worker.
110	func (s FullStack) Worker(i int) *Worker {
111		s.mu.Lock()
112		defer s.mu.Unlock()
113		return (*s.workers)[i]
114	}
115	
116	// StopWorker shuts every worker down the way SIGTERM does and waits.
117	func (s FullStack) StopWorker() { s.stopWorker() }
118	
119	// StartWorker starts one more worker, e.g. the replacement after a crash.
120	func (s FullStack) StartWorker(t testing.TB) *Worker {
121		t.Helper()
122		return s.start(t)
123	}
124	
125	// TestDispatch is the dispatcher configuration of the tests: compose's
126	// numbers with short Go-side waits.
127	func TestDispatch() dispatch.Config {
128		c := dispatch.DefaultConfig()
129		c.Poll = 10 * time.Millisecond
130		c.ProviderTimeout = time.Second
131		c.Drain = 3 * time.Second
132		c.Render = dispatch.RenderConfig{PublicBaseURL: "http://127.0.0.1:8088", UnsubscribeKey: TestUnsubscribeKey}
133		return c
134	}
135	
136	// StartFullStack starts the whole sending path over the test database.
137	func StartFullStack(t testing.TB, d *testdb.DB, o FullOptions) FullStack {
138		t.Helper()
139		pc := o.Provider
140		if pc.LatencyMax == 0 {
141			pc.LatencyMin, pc.LatencyMax = time.Millisecond, 5*time.Millisecond
142		}
143		if pc.RateLimit == 0 {
144			pc.RateLimit = 100
145		}
146		if pc.StaleAfter == 0 {
147			pc.StaleAfter = 30 * time.Second
148		}
149		if pc.HoldMax == 0 {
150			pc.HoldMax = 5 * time.Second
151		}
152		mock := httptest.NewServer(mockprovider.NewHandler(mockprovider.Deps{Log: Discard(), DB: d.Connect(t, d.MockInfo, 16), Config: pc}))
153		t.Cleanup(mock.Close)
154	
155		llmURL := StartMockLLM(t, o.Options)
156		apiDB := d.App
157		var apiProxy *Proxy
158		if o.Proxied {
159			apiProxy = NewProxy(t, net.JoinHostPort(d.AppInfo.Host, strconv.Itoa(d.AppInfo.Port)))
160			info := d.AppInfo
161			info.Host, info.Port = apiProxy.Host(), apiProxy.Port()
162			apiDB = d.Connect(t, info, 10)
163		}
164		alog := o.Log
165		if alog == nil {
166			alog = Discard()
167		}
168		newAPI := func() http.Handler {
169			return api.NewHandler(api.Deps{
170				Log: alog, DB: apiDB,
171				LLM:    llmprovider.Resolution{Provider: llmprovider.Mock, Reason: llmprovider.ReasonNoAPIKey},
172				Runner: NewRunner(llmURL, o.Options),
173				Messages: campaign.MessageConfig{
174					SMSFooter: o.SMSFooter, PublicBaseURL: "http://127.0.0.1:8088", UnsubscribeKey: TestUnsubscribeKey,
175				},
176				LiveInterval: 20 * time.Millisecond,
177				SendRate:     90,
178			})
179		}
180		srv := httptest.NewServer(newAPI())
181		t.Cleanup(srv.Close)
182		s := FullStack{Stack: Stack{URL: srv.URL, MockLLMURL: llmURL, DB: d.App}, ProviderURL: mock.URL, APIDB: apiProxy, stopWorker: func() {}}
183		s.restartAPI = func(t testing.TB) string {
184			srv.CloseClientConnections()
185			srv.Close()
186			srv = httptest.NewServer(newAPI())
187			t.Cleanup(srv.Close)
188			return srv.URL
189		}
190	
191		ctx, cancel := context.WithCancel(context.Background())
192		var wg sync.WaitGroup
193		if o.FastForward {
194			wg.Add(1)
195			go func() {
196				defer wg.Done()
197				tick := time.NewTicker(20 * time.Millisecond)
198				defer tick.Stop()
199				for {
200					select {
201					case <-ctx.Done():
202						return
203					case <-tick.C:
204						_, _ = d.FastForwardOnce(20 * time.Second)
205					}
206				}
207			}()
208		}
209		cfg := TestDispatch()
210		if o.Dispatch != nil {
211			o.Dispatch(&cfg)
212		}
213		wlog := o.WorkerLog
214		if wlog == nil {
215			wlog = Discard()
216		}
217		workers := []*Worker{}
218		mu := &sync.Mutex{}
219		s.workers, s.mu = &workers, mu
220		s.start = func(t testing.TB) *Worker {
221			info, purl := d.AppInfo, mock.URL
222			w := &Worker{done: make(chan struct{})}
223			if o.Proxied {
224				w.DB = NewProxy(t, net.JoinHostPort(info.Host, strconv.Itoa(info.Port)))
225				info.Host, info.Port = w.DB.Host(), w.DB.Port()
226				u, _ := url.Parse(mock.URL)
227				w.Provider = NewProxy(t, u.Host)
228				purl = "http://" + w.Provider.Addr()
229			}
230			control := d.Connect(t, info, 2)
231			results := d.Connect(t, info, cmp.Or(o.ResultsConns, 8))
232			reg, send := worker.NewMetrics(results)
233			deps := worker.Deps{
234				Log: wlog, DB: control, Results: results,
235				Provider: provider.New(purl, cfg.ProviderTimeout), Dispatch: cfg,
236				FinalizeEvery: 20 * time.Millisecond, SweepEvery: time.Minute,
237				Registry: reg, Send: send,
238			}
239			w.Metrics = worker.NewHandler(deps)
240			wctx, stop := context.WithCancel(ctx)
241			w.cancel = stop
242			go func() {
243				defer close(w.done)
244				_ = worker.Run(wctx, deps)
245			}()
246			// Runs before the pools and proxies above are closed (LIFO).
247			t.Cleanup(w.Stop)
248			mu.Lock()
249			workers = append(workers, w)
250			mu.Unlock()
251			return w
252		}
253		if !o.NoWorker {
254			for i := 0; i < max(o.Workers, 1); i++ {
255				s.start(t)
256			}
257		}
258		var once sync.Once
259		s.stopWorker = func() {
260			once.Do(func() {
261				mu.Lock()
262				ws := append([]*Worker(nil), workers...)
263				mu.Unlock()
264				for _, w := range ws {
265					w.Stop()
266				}
267			})
268		}
269		t.Cleanup(s.stopWorker)
270		t.Cleanup(func() { cancel(); wg.Wait() })
271		return s
272	}
273	
```

### Araç çağrısı: Grep

```
{
 "pattern": "dispatch\\.New|dispatch\\.Deps",
 "path": "~/Desktop/case_study_claude/backend",
 "output_mode": "content",
 "-n": true,
 "-C": 3
}
```

#### Araç sonucu

```
backend/internal/worker/run.go-28-	if sweepEvery <= 0 {
backend/internal/worker/run.go-29-		sweepEvery = time.Minute
backend/internal/worker/run.go-30-	}
backend/internal/worker/run.go:31:	disp := dispatch.New(dispatch.Deps{Log: d.Log, Control: d.DB, Results: results, Provider: d.Provider, Config: d.Dispatch, Metrics: d.Send})
backend/internal/worker/run.go-32-	var wg sync.WaitGroup
backend/internal/worker/run.go-33-	wg.Add(4)
backend/internal/worker/run.go-34-	go func() {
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
53				done, err := campaign.Finalize(ctx, d.DB)
54				if err != nil && ctx.Err() == nil {
55					d.Log.Error("finalize failed", "error", err.Error())
56				}
57				for _, id := range done {
58					d.Log.Info("campaign completed", "campaign_id", id)
59				}
60			})
61		}()
62		go func() {
63			defer wg.Done()
64			every(ctx, sweepEvery, func() {
65				if _, err := idem.Sweep(ctx, d.DB, 24*time.Hour); err != nil && ctx.Err() == nil {
66					d.Log.Error("idempotency sweep failed", "error", err.Error())
67				}
68			})
69		}()
70		wg.Wait()
71		return nil
72	}
73	
74	func every(ctx context.Context, period time.Duration, f func()) {
75		t := time.NewTicker(period)
76		defer t.Stop()
77		for {
78			select {
79			case <-ctx.Done():
80				return
81			case <-t.C:
82				f()
83			}
84		}
85	}
86	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/dispatch/queue.go"
}
```

#### Araç sonucu

```
1	package dispatch
2	
3	import (
4		"context"
5		"fmt"
6		"time"
7	
8		"github.com/jackc/pgx/v5"
9		"github.com/jackc/pgx/v5/pgconn"
10	)
11	
12	// DB is satisfied by pgxpool.Pool, pgxpool.Conn and pgx.Tx.
13	type DB interface {
14		Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
15		Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
16		QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
17	}
18	
19	// Leased is a message the worker holds under a lease.
20	type Leased struct {
21		ID               string
22		CampaignID       string
23		UserID           int64
24		Channel          string
25		Address          string
26		ContentVersionID string
27		Attempts         int
28		CrashCount       int
29		Ambiguous        bool           // an earlier attempt was ambiguous or the message crashed
30		Reclaimed        bool           // taken again after its lease expired (S12–S14)
31		SinceFirst       *time.Duration // since the first attempt; nil before any
32		LeaseLeft        time.Duration
33		Rendered         []byte // nil until rendered once
34	}
35	
36	// leaseSQL takes due messages: the sources of lease and of relet, written as
37	// literals from the transition table so the partial due index applies.
38	var leaseSQL = `WITH due AS (
39			SELECT id, status AS was FROM messages
40			WHERE channel = $1 AND status IN (` + literal(sources(ActLease), sources(ActRelet)) + `) AND next_attempt_at <= clock.app_now()
41			ORDER BY next_attempt_at, id
42			LIMIT $2
43			FOR UPDATE SKIP LOCKED)
44		UPDATE messages m SET status = $5, lease_token = $3::uuid,
45			crash_count = CASE WHEN m.status = ANY($6::text[]) THEN least(m.crash_count + 1, 5) ELSE m.crash_count END,
46			next_attempt_at = clock.app_now() + $4::bigint * interval '1 microsecond', updated_at = clock.app_now()
47		FROM due WHERE m.id = due.id
48		RETURNING m.id::text, m.campaign_id::text, m.user_id, m.channel, m.address_norm, m.content_version_id::text,
49			m.attempts, m.crash_count, m.ambiguous OR m.crash_count > 0,
50			extract(epoch FROM clock.app_now() - m.first_attempt_at)::float8,
51			extract(epoch FROM m.next_attempt_at - clock.app_now())::float8, m.rendered,
52			due.was = ANY($6::text[])`
53	
54	// Lease takes up to n due messages of a channel, oldest first, under token
55	// for lease, in one statement committed before any send (D1): pending and
56	// retry messages, and in-flight ones whose lease expired (relet, crash_count
57	// + 1, capped at 5 so the CHECK never stops a channel, S38).
58	func Lease(ctx context.Context, db DB, channel string, n int, token string, lease time.Duration) ([]Leased, error) {
59		rows, err := db.Query(ctx, leaseSQL, channel, n, token, lease.Microseconds(), string(Target(ActLease)), sources(ActRelet))
60		if err != nil {
61			return nil, fmt.Errorf("lease: %w", err)
62		}
63		return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Leased, error) {
64			var (
65				m     Leased
66				since *float64
67				left  float64
68			)
69			err := row.Scan(&m.ID, &m.CampaignID, &m.UserID, &m.Channel, &m.Address, &m.ContentVersionID,
70				&m.Attempts, &m.CrashCount, &m.Ambiguous, &since, &left, &m.Rendered, &m.Reclaimed)
71			if since != nil {
72				d := seconds(*since)
73				m.SinceFirst = &d
74			}
75			m.LeaseLeft = seconds(left)
76			return m, err
77		})
78	}
79	
80	// Release gives leased messages back without counting anything (D1, S20):
81	// pending when no attempt was made, retry otherwise, due now.
82	func Release(ctx context.Context, db DB, token string, ids []string) error {
83		if len(ids) == 0 {
84			return nil
85		}
86		_, err := db.Exec(ctx, `UPDATE messages
87			SET status = CASE WHEN attempts = 0 THEN $3 ELSE $4 END, lease_token = NULL,
88			    next_attempt_at = clock.app_now(), updated_at = clock.app_now()
89			WHERE id = ANY($1::uuid[]) AND lease_token = $2::uuid AND status = ANY($5::text[])`,
90			ids, token, string(Target(ActReleaseNew)), string(Target(ActReleaseRetry)), sources(ActReleaseNew))
91		if err != nil {
92			return fmt.Errorf("release: %w", err)
93		}
94		return nil
95	}
96	
```

### Araç çağrısı: Grep

```
{
 "pattern": "received_at|RateLimit|rate_limited|func \\(h \\*handler\\)|limiter|tat",
 "path": "~/Desktop/case_study_claude/backend/internal/mockprovider/mockprovider.go",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
1:// Package mockprovider imitates the SMS/e-mail provider (R18): idempotency
3:// per-channel rate limit, a status endpoint and an inspection endpoint.
7:// Its limiter and latency use Go's monotonic clock on purpose: it imitates
51:	RateLimit                              int           // per channel in any 1 s window; 0: no limit
106:// limiter is the provider's own limit per channel: at most n admitted
108:type limiter struct {
114:func (l *limiter) allow(channel string, now time.Time) bool {
137:	limiter *limiter
148:	s := &server{d: d, limiter: &limiter{n: d.Config.RateLimit, recent: map[string][]time.Time{}}}
152:	mux.HandleFunc("GET /v1/messages/{key}", s.status)
188:func writeJSON(w http.ResponseWriter, status int, v any) {
190:	w.WriteHeader(status)
194:func fail(w http.ResponseWriter, status int, code string) {
195:	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code}})
200:// the acceptance written with the request's log line in one statement.
207:			fail(w, http.StatusBadRequest, "bad_request")
212:			fail(w, http.StatusInternalServerError, "internal")
224:			fail(w, http.StatusBadRequest, "bad_request")
229:			fail(w, http.StatusUnprocessableEntity, "invalid_recipient")
232:		if !s.limiter.allow(channel, arrived) {
233:			log("rate_limited")
235:			fail(w, http.StatusTooManyRequests, "rate_limited")
242:			fail(w, http.StatusServiceUnavailable, "injected_5xx")
247:			fail(w, http.StatusTooManyRequests, "injected_429")
251:			fail(w, http.StatusUnprocessableEntity, "invalid_recipient")
259:			(key, channel, payload_hash, reservation_token, status, reserved_at, to_address, payload)
264:			WHERE r.status = 'processing' AND r.reserved_at <= clock.app_now() - $7::bigint * interval '1 microsecond'
272:			fail(w, http.StatusInternalServerError, "internal")
284:			UPDATE reservations SET status = 'accepted', provider_message_id = $3, accepted_at = clock.app_now()
285:			WHERE key = $1 AND reservation_token = $2::uuid AND status = 'processing' RETURNING key)
286:			INSERT INTO request_log (key, channel, attempt, received_at, outcome)
292:			fail(w, http.StatusInternalServerError, "internal")
296:			fail(w, http.StatusConflict, "in_progress")
303:		writeJSON(w, http.StatusOK, map[string]any{"id": id})
312:		status string
316:	err := s.d.DB.QueryRow(ctx, `SELECT status, payload_hash = $2, provider_message_id FROM reservations WHERE key = $1`,
317:		key, hash).Scan(&status, &same, &id)
319:		fail(w, http.StatusInternalServerError, "internal")
323:	case status == "accepted" && same && id != nil:
329:		writeJSON(w, http.StatusOK, map[string]any{"id": *id, "replayed": true})
330:	case status == "accepted":
332:		fail(w, http.StatusUnprocessableEntity, "payload_mismatch")
335:		fail(w, http.StatusConflict, "in_progress")
365:// the request came in, not as "now minus a duration": a statement that waits
371:	if _, err := s.d.DB.Exec(ctx, `INSERT INTO request_log (key, channel, attempt, received_at, outcome)
394:// status is GET /v1/messages/{key}: the record of an idempotency key (D3).
395:func (s *server) status(w http.ResponseWriter, r *http.Request) {
397:		status string
400:	err := s.d.DB.QueryRow(r.Context(), `SELECT status, provider_message_id FROM reservations WHERE key = $1`,
401:		r.PathValue("key")).Scan(&status, &id)
404:		writeJSON(w, http.StatusNotFound, map[string]any{"status": "not_found"})
406:		fail(w, http.StatusInternalServerError, "internal")
407:	case status == "accepted" && id != nil:
408:		writeJSON(w, http.StatusOK, map[string]any{"status": "accepted", "id": *id})
410:		writeJSON(w, http.StatusOK, map[string]any{"status": "processing"})
419:	type channelStats struct {
427:	out := map[string]*channelStats{}
428:	get := func(ch string) *channelStats {
430:			out[ch] = &channelStats{Outcomes: map[string]int{}, PerSecond: []perSecond{}}
451:		WHERE status = 'accepted' GROUP BY channel`, func(rows pgx.Rows) error {
465:		SELECT channel, count(*) OVER (PARTITION BY channel ORDER BY received_at
473:	}) && scan(`SELECT channel, date_trunc('second', received_at), count(*) FROM request_log
474:		WHERE received_at > clock.app_now() - interval '10 minutes'
483:		fail(w, http.StatusInternalServerError, "internal")
486:	writeJSON(w, http.StatusOK, map[string]any{"channels": out})
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/mockprovider/mockprovider.go",
 "offset": 100,
 "limit": 140
}
```

#### Araç sonucu

```
100		case r < (cfg.Percent5xx+cfg.Percent429+cfg.PercentTimeout)*100:
101			return FaultTimeout
102		}
103		return FaultNone
104	}
105	
106	// limiter is the provider's own limit per channel: at most n admitted
107	// requests in any sliding 1 s window (R18b).
108	type limiter struct {
109		mu     sync.Mutex
110		n      int
111		recent map[string][]time.Time
112	}
113	
114	func (l *limiter) allow(channel string, now time.Time) bool {
115		if l.n <= 0 {
116			return true
117		}
118		l.mu.Lock()
119		defer l.mu.Unlock()
120		w := l.recent[channel]
121		cut := now.Add(-time.Second)
122		i := 0
123		for i < len(w) && !w[i].After(cut) {
124			i++
125		}
126		w = w[i:]
127		if len(w) >= l.n {
128			l.recent[channel] = w
129			return false
130		}
131		l.recent[channel] = append(w, now)
132		return true
133	}
134	
135	type server struct {
136		d       Deps
137		limiter *limiter
138	}
139	
140	// NewHandler returns the mock provider's HTTP handler.
141	func NewHandler(d Deps) http.Handler {
142		if d.Config.StaleAfter <= 0 {
143			d.Config.StaleAfter = 30 * time.Second
144		}
145		if d.Config.HoldMax <= 0 {
146			d.Config.HoldMax = 10 * time.Second
147		}
148		s := &server{d: d, limiter: &limiter{n: d.Config.RateLimit, recent: map[string][]time.Time{}}}
149		mux := http.NewServeMux()
150		mux.HandleFunc("POST /v1/sms/messages", s.send("sms"))
151		mux.HandleFunc("POST /v1/email/messages", s.send("email"))
152		mux.HandleFunc("GET /v1/messages/{key}", s.status)
153		mux.HandleFunc("GET /v1/inspect", s.inspect)
154		mux.HandleFunc("GET /healthz", httpx.Liveness("mock-provider"))
155		mux.HandleFunc("GET /readyz", httpx.Readiness("mock-provider", httpx.ReadyTimeout, map[string]httpx.Check{
156			"database": d.DB.Ping,
157			"schema":   schemaCheck(d.DB),
158		}, d.Log))
159		return mux
160	}
161	
162	func schemaCheck(pool *pgxpool.Pool) httpx.Check {
163		return func(ctx context.Context) error {
164			var ok bool
165			if err := pool.QueryRow(ctx, "SELECT has_schema_privilege('mock_provider', 'USAGE')").Scan(&ok); err != nil {
166				return err
167			}
168			if !ok {
169				return errors.New("no USAGE privilege on schema mock_provider")
170			}
171			return nil
172		}
173	}
174	
175	var (
176		e164  = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)
177		email = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
178	)
179	
180	// message is a request body: {to, text} or {to, subject, body}.
181	type message struct {
182		To      string `json:"to"`
183		Text    string `json:"text"`
184		Subject string `json:"subject"`
185		Body    string `json:"body"`
186	}
187	
188	func writeJSON(w http.ResponseWriter, status int, v any) {
189		w.Header().Set("Content-Type", "application/json")
190		w.WriteHeader(status)
191		_ = json.NewEncoder(w).Encode(v)
192	}
193	
194	func fail(w http.ResponseWriter, status int, code string) {
195		writeJSON(w, status, map[string]any{"error": map[string]string{"code": code}})
196	}
197	
198	// send is POST /v1/{channel}/messages. The order: strict validation, the own
199	// rate limit, the fault roll, the reservation of the key, the latency, then
200	// the acceptance written with the request's log line in one statement.
201	func (s *server) send(channel string) http.HandlerFunc {
202		return func(w http.ResponseWriter, r *http.Request) {
203			arrived := time.Now()
204			ctx := context.WithoutCancel(r.Context())
205			key := r.Header.Get("Idempotency-Key")
206			if key == "" || len(key) > 128 {
207				fail(w, http.StatusBadRequest, "bad_request")
208				return
209			}
210			attempt, err := s.attempt(ctx, key)
211			if err != nil {
212				fail(w, http.StatusInternalServerError, "internal")
213				return
214			}
215			log := func(outcome string) {
216				s.log(ctx, key, channel, attempt, outcome, arrived)
217			}
218			raw, err := io.ReadAll(io.LimitReader(r.Body, maxBody+1))
219			var m message
220			dec := json.NewDecoder(bytes.NewReader(raw))
221			dec.DisallowUnknownFields()
222			if err != nil || len(raw) > maxBody || dec.Decode(&m) != nil || dec.Decode(&struct{}{}) != io.EOF || !complete(channel, m) {
223				log("bad_request")
224				fail(w, http.StatusBadRequest, "bad_request")
225				return
226			}
227			if (channel == "sms" && !e164.MatchString(m.To)) || (channel == "email" && (!email.MatchString(m.To) || len(m.To) > 254)) {
228				log("invalid_recipient")
229				fail(w, http.StatusUnprocessableEntity, "invalid_recipient")
230				return
231			}
232			if !s.limiter.allow(channel, arrived) {
233				log("rate_limited")
234				w.Header().Set("Retry-After", "1")
235				fail(w, http.StatusTooManyRequests, "rate_limited")
236				return
237			}
238			fault := Roll(s.d.Config, key, attempt)
239			switch fault {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/mockprovider/mockprovider.go",
 "offset": 355,
 "limit": 40
}
```

#### Araç sonucu

```
355	
356	// attempt is this request's number for its key: one more than logged.
357	func (s *server) attempt(ctx context.Context, key string) (int, error) {
358		var n int
359		err := s.d.DB.QueryRow(ctx, `SELECT count(*) + 1 FROM request_log WHERE key = $1`, key).Scan(&n)
360		return n, err
361	}
362	
363	// skewSQL turns a Go time into the application clock: the same instant plus
364	// the test clock's skew (D9). An arrival is written as the Go time taken when
365	// the request came in, not as "now minus a duration": a statement that waits
366	// for a database connection would move it (R15a, D24).
367	const skewSQL = `(SELECT coalesce(max(skew), interval '0') FROM clock.app_clock)`
368	
369	// log records a request with its arrival time (R15a), not its end.
370	func (s *server) log(ctx context.Context, key, channel string, attempt int, outcome string, arrived time.Time) {
371		if _, err := s.d.DB.Exec(ctx, `INSERT INTO request_log (key, channel, attempt, received_at, outcome)
372			VALUES ($1, $2, $3, $4::timestamptz + `+skewSQL+`, $5)`,
373			key, channel, attempt, arrived, outcome); err != nil {
374			s.d.Log.Error("request log failed", "error", err.Error())
375		}
376	}
377	
378	func (s *server) latency(key string, attempt int) time.Duration {
379		lo, hi := s.d.Config.LatencyMin, s.d.Config.LatencyMax
380		if hi <= lo {
381			return lo
382		}
383		span := uint64(hi - lo)
384		return lo + time.Duration(hash64(s.d.Config.Seed, key, strconv.Itoa(attempt), "latency")%span)
385	}
386	
387	func (s *server) retryAfter(key string, attempt int) string {
388		if d := s.d.Config.RetryAfter; d > 0 {
389			return strconv.Itoa(int((d + time.Second - 1) / time.Second))
390		}
391		return strconv.Itoa(1 + int(hash64(s.d.Config.Seed, key, strconv.Itoa(attempt), "retry")%3))
392	}
393	
394	// status is GET /v1/messages/{key}: the record of an idempotency key (D3).
```

### Araç çağrısı: Grep

```
{
 "pattern": "SampleRule|func SendingCampaign",
 "path": "~/Desktop/case_study_claude/backend/internal/testkit",
 "output_mode": "content",
 "-n": true,
 "-A": 6
}
```

#### Araç sonucu

```
backend/internal/testkit/send.go:24:// SampleRule is the sample brief's agreed rule (Y2).
backend/internal/testkit/send.go:25:const SampleRule = `{"conditions":[{"field":"city","op":"in","values":["istanbul"]},
backend/internal/testkit/send.go-26-	{"field":"cart_add_count","op":"gte","value":1,"window_days":30},
backend/internal/testkit/send.go-27-	{"field":"purchase_count","op":"eq","value":0,"window_days":30}]}`
backend/internal/testkit/send.go-28-
backend/internal/testkit/send.go-29-// SampleBrief is the case's sample brief.
backend/internal/testkit/send.go-30-const SampleBrief = "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."
backend/internal/testkit/send.go-31-
--
backend/internal/testkit/send.go:86:func SendingCampaign(t testing.TB, s Stack, channels []string, rule string) string {
backend/internal/testkit/send.go-87-	t.Helper()
backend/internal/testkit/send.go-88-	id := AcceptedSend(t, s, channels, rule)
backend/internal/testkit/send.go-89-	Expand(t, s.DB, id)
backend/internal/testkit/send.go-90-	return id
backend/internal/testkit/send.go-91-}
backend/internal/testkit/send.go-92-
```

### Araç çağrısı: Grep

```
{
 "pattern": "(eşleşen|matched|reachable|erişilebilir)[^\\n]{0,80}\\b\\d{2,4}\\b",
 "path": "~/Desktop/case_study_claude/docs/requirements.md",
 "output_mode": "content",
 "-n": true,
 "head_limit": 15
}
```

#### Araç sonucu

```
34:[Omitted long matching line]
59:[Omitted long matching line]
105:| R44 | NF | Temel akış uçtan uca çalışır ve otomatik test edilir | ◆ Otomatik test: gerçek DB + kuyruk + mock LLM + mock provider ile brief → segment → içerik → onay → gönderim → `completed`; mesaj sayısı = erişilebilir kitle; yinelenen 0; izinsizlere 0; provider kaydındaki her SMS ≤ 160, her konu ≤ 80 karakter. Tarayıcı tabanlı E2E: R57 | C §Giriş ("uçtan uca bir sistem"); ◆ otomatik test: B §Güvenilirlik, §Test | ◐ | MVP | tamam |
```

### Araç çağrısı: Grep

```
{
 "pattern": "örnek brief[^\\n]{0,200}(SMS|sms)[^\\n]{0,60}\\d{2,3}",
 "path": "~/Desktop/case_study_claude",
 "output_mode": "content",
 "-n": true,
 "glob": "*.md",
 "head_limit": 10
}
```

#### Araç sonucu

```
DECISIONS.md:131:[Omitted long matching line]
DECISIONS.md:660:| Seed kapsamı | Tam R19: 5.000 kullanıcı, 20 sabit uç durum, örnek brief kitlesi kanal başına 150–400 (ölçüm: SMS 192, e-posta 215) | Temel veri şimdi, uç durumlar Faz 4'te | Sonradan değişiklik seed sürümünü ve `make reset`'i gerektirir |
DECISIONS.md:793:  - api-smoke v3: nginx üzerinden içerik akışı (en az 5 `field_delta`, ilk ve son bayt arasında ≥ 1 sn), örnek brief'te uyarı 0, en kötü durumda SMS ≤ 160 ve konu ≤ 80, iki R12 senaryosunun uyarıları.
```

### Araç çağrısı: Glob

```
{
 "pattern": "backend/.golangci*",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
backend/.golangci.yml
```

### Araç çağrısı: Grep

```
{
 "pattern": "Sleep|time\\.Now\\(\\)|time\\.Since|time\\.Until",
 "path": "~/Desktop/case_study_claude/backend/internal/policy",
 "output_mode": "content",
 "-n": true,
 "head_limit": 30
}
```

#### Araç sonucu

```
No matches found
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/.golangci.yml"
}
```

#### Araç sonucu

```
1	version: "2"
2	
3	run:
4	  timeout: 5m
5	
6	linters:
7	  default: standard
8	  enable:
9	    - bodyclose
10	    - errorlint
11	    - forbidigo
12	    - noctx
13	  settings:
14	    errcheck:
15	      # Writes to stdout/stderr or a hash cannot usefully fail here.
16	      exclude-functions:
17	        - fmt.Fprint
18	        - fmt.Fprintf
19	        - fmt.Fprintln
20	    forbidigo:
21	      forbid:
22	        - pattern: ^os\.(Getenv|LookupEnv|Environ)$
23	          msg: read environment variables only through internal/config (R49d)
24	        # The standard case rules are not Turkish (ToUpper("i") is "I",
25	        # EqualFold("İ", "i") is false); matching needs the explicit rules in
26	        # internal/textx (CLAUDE.md invariants, R31).
27	        - pattern: ^(strings|bytes)\.(ToLower|ToUpper|ToTitle|Title|EqualFold)$
28	          msg: Turkish text needs explicit case rules; use internal/textx (FoldKey, LowerASCII)
29	        # SQL text comes only from constant fragments; values are $n parameters
30	        # (D5, R36c). Enforced in the packages that build SQL.
31	        - pattern: ^fmt\.(Sprint|Sprintf|Sprintln)$
32	          msg: build SQL only from constant fragments and $n parameters
33	  exclusions:
34	    rules:
35	      - path: internal/config/
36	        linters:
37	          - forbidigo
38	      - path: internal/textx/
39	        text: use internal/textx
40	        linters:
41	          - forbidigo
42	      - path-except: internal/(segment|campaign|dispatch|idem|live|mockprovider)/
43	        text: build SQL only
44	        linters:
45	          - forbidigo
46	      - path: _test\.go
47	        linters:
48	          - errcheck
49	          - noctx
50	
51	formatters:
52	  enable:
53	    - gofmt
54	    - goimports
55	  settings:
56	    goimports:
57	      local-prefixes:
58	        - scc
59	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/metrics/metrics.go",
 "offset": 40,
 "limit": 40
}
```

#### Araç sonucu

```
40		reclaims   *prometheus.CounterVec
41		duration   *prometheus.HistogramVec
42	}
43	
44	// NewSend registers the sending series.
45	func NewSend(r prometheus.Registerer) *Send {
46		s := &Send{
47			attempts: prometheus.NewCounterVec(prometheus.CounterOpts{
48				Name: "scc_send_attempts_total", Help: "Provider attempts recorded, by outcome.",
49			}, []string{"channel", "outcome"}),
50			responses: prometheus.NewCounterVec(prometheus.CounterOpts{
51				Name: "scc_provider_responses_total", Help: `Provider HTTP status of recorded attempts; "none" when no answer came.`,
52			}, []string{"channel", "code"}),
53			retries: prometheus.NewCounterVec(prometheus.CounterOpts{
54				Name: "scc_send_retries_total", Help: "Attempts that scheduled another attempt.",
55			}, []string{"channel"}),
56			finished: prometheus.NewCounterVec(prometheus.CounterOpts{
57				Name: "scc_messages_finished_total", Help: "Messages that reached a final status, with the reason of failed and skipped ones.",
58			}, []string{"channel", "status", "reason"}),
59			slotMisses: prometheus.NewCounterVec(prometheus.CounterOpts{
60				Name: "scc_send_slot_misses_total", Help: "Sends that woke too late for their slot and took a new one (D2).",
61			}, []string{"channel"}),
62			reclaims: prometheus.NewCounterVec(prometheus.CounterOpts{
63				Name: "scc_lease_reclaims_total", Help: "In-flight messages taken again after their lease expired (S12-S14, S38).",
64			}, []string{"channel"}),
65			duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
66				Name: "scc_send_attempt_duration_seconds", Help: "Provider request duration of recorded attempts.",
67				Buckets: []float64{.025, .05, .1, .25, .5, 1, 2.5, 5},
68			}, []string{"channel"}),
69		}
70		r.MustRegister(s.attempts, s.responses, s.retries, s.finished, s.slotMisses, s.reclaims, s.duration)
71		return s
72	}
73	
74	// Result is one committed result write.
75	type Result struct {
76		Channel    string
77		Attempted  bool   // an attempt row was written
78		Outcome    string // attempt outcome
79		HTTPStatus int    // 0 when no answer came
```

### Araç çağrısı: Grep

```
{
 "pattern": "func \\(s \\*Send\\) SlotMiss",
 "path": "~/Desktop/case_study_claude/backend/internal/metrics",
 "output_mode": "content",
 "-n": true,
 "-B": 3,
 "-A": 8
}
```

#### Araç sonucu

```
backend/internal/metrics/metrics.go-114-}
backend/internal/metrics/metrics.go-115-
backend/internal/metrics/metrics.go-116-// SlotMiss counts a send that took a new slot.
backend/internal/metrics/metrics.go:117:func (s *Send) SlotMiss(channel string) {
backend/internal/metrics/metrics.go-118-	if s != nil {
backend/internal/metrics/metrics.go-119-		s.slotMisses.WithLabelValues(channel).Inc()
backend/internal/metrics/metrics.go-120-	}
backend/internal/metrics/metrics.go-121-}
backend/internal/metrics/metrics.go-122-
backend/internal/metrics/metrics.go-123-// Reclaimed counts messages leased again after an expired lease.
backend/internal/metrics/metrics.go-124-func (s *Send) Reclaimed(channel string, n int) {
backend/internal/metrics/metrics.go-125-	if s != nil && n > 0 {
```

### Araç çağrısı: Grep

```
{
 "pattern": "80|avg|average|ortalama",
 "path": "~/Desktop/case_study_claude/scripts/chaos.sh",
 "output_mode": "content",
 "-n": true,
 "head_limit": 30
}
```

#### Araç sonucu

```
10:#                  window above 100 requests per channel, average >= 80/s
20:port="${WEB_PORT:-8088}"
165:	# The average per channel over both campaigns: messages / (last - first).
168:	# email n avg sms n avg
169:	expect "average >= 80/s on channels of 2,000+ (email ${2:-?} at ${3:-?}/s, sms ${5:-?} at ${6:-?}/s)" sh -c \
170:		"awk 'BEGIN { exit !((${2:-0} < 2000 || ${3:-0} >= 80) && (${5:-0} < 2000 || ${6:-0} >= 80) && (${2:-0} >= 2000 || ${5:-0} >= 2000)) }'"
```

### Araç çağrısı: Grep

```
{
 "pattern": "\\b80\\b|average|rate|ortalama",
 "path": "~/Desktop/case_study_claude/scripts/api-smoke.sh",
 "output_mode": "content",
 "-n": true,
 "head_limit": 30
}
```

#### Araç sonucu

```
178:	expect "SQL in a generated city value is refused (422 LLM_OUTPUT_INVALID, UNKNOWN_CITY)" sh -c \
210:expect "in the worst case the SMS fits 160 (${smslen:-?}) and the subject 80 (${subjlen:-?})" sh -c \
211:	"[ '$code' = 200 ] && [ -n '$smslen' ] && [ '$smslen' -le 160 ] && [ -n '$subjlen' ] && [ '$subjlen' -le 80 ]"
303:		char_length(r.payload->>'text') > 160 OR char_length(r.payload->>'subject') > 80
308:	# 16. The demo brief selects thousands: the dashboard shows the rate limit
```

### Araç çağrısı: Grep

```
{
 "pattern": "FUNCTION clock\\.app_now|app_now\\(\\)\\s+RETURNS",
 "path": "~/Desktop/case_study_claude/backend/internal/migrations",
 "output_mode": "content",
 "-n": true,
 "-A": 8
}
```

#### Araç sonucu

```
backend/internal/migrations/00001_schemas_and_clock.sql:22:CREATE FUNCTION clock.app_now() RETURNS timestamptz
backend/internal/migrations/00001_schemas_and_clock.sql-23-    LANGUAGE sql STABLE PARALLEL SAFE
backend/internal/migrations/00001_schemas_and_clock.sql-24-    AS $$ SELECT pg_catalog.now() + COALESCE((SELECT skew FROM clock.app_clock WHERE id = 1), interval '0') $$;
backend/internal/migrations/00001_schemas_and_clock.sql-25--- +goose StatementEnd
backend/internal/migrations/00001_schemas_and_clock.sql:26:REVOKE ALL ON FUNCTION clock.app_now() FROM PUBLIC;
backend/internal/migrations/00001_schemas_and_clock.sql-27-
backend/internal/migrations/00001_schemas_and_clock.sql-28-GRANT USAGE ON SCHEMA clock TO scc_app, scc_mock;
backend/internal/migrations/00001_schemas_and_clock.sql-29-GRANT SELECT ON clock.app_clock TO scc_app, scc_mock;
backend/internal/migrations/00001_schemas_and_clock.sql:30:GRANT EXECUTE ON FUNCTION clock.app_now() TO scc_app, scc_mock;
backend/internal/migrations/00001_schemas_and_clock.sql-31-
backend/internal/migrations/00001_schemas_and_clock.sql-32--- The mock provider's own data lives here; scc_mock gets nothing in public.
backend/internal/migrations/00001_schemas_and_clock.sql-33-CREATE SCHEMA mock_provider;
backend/internal/migrations/00001_schemas_and_clock.sql-34-REVOKE ALL ON SCHEMA mock_provider FROM PUBLIC;
backend/internal/migrations/00001_schemas_and_clock.sql-35-GRANT USAGE ON SCHEMA mock_provider TO scc_mock;
```

### Araç çağrısı: Grep

```
{
 "pattern": "slot_miss|SlotMiss|slot miss",
 "path": "~/Desktop/case_study_claude",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
DECISIONS.md:133:  - **Karar:** Her worker kanal başına kendi gönderimlerini yerel bir GCRA ile aralar: bir gönderim, bu worker'ın kanaldaki bir önceki gönderiminden bir aralık (5 ms payla) sonra çıkabilir. Erken kalan gönderim, geç kalan gibi yeni slot alır. Worker paylaşılan takvimin gerisine düşmez; böylece başka bir worker'ın slotlarına da taşmaz. Erken kalan gönderim `scc_send_slot_misses_total`'a sayılır.
backend/internal/dispatch/dispatcher.go:267:		x.d.Metrics.SlotMiss(c.ch)
backend/internal/metrics/metrics.go:60:			Name: "scc_send_slot_misses_total", Help: "Sends that woke too late for their slot and took a new one (D2).",
backend/internal/metrics/metrics.go:116:// SlotMiss counts a send that took a new slot.
backend/internal/metrics/metrics.go:117:func (s *Send) SlotMiss(channel string) {
backend/internal/worker/metrics_test.go:112:func TestSlotMissesAreCounted(t *testing.T) {
backend/internal/worker/metrics_test.go:117:	waitFor(t, "a counted slot miss", 5*time.Second, func() bool {
backend/internal/worker/metrics_test.go:118:		return testkit.Scrape(t, s.Worker(0).Metrics).Sum("scc_send_slot_misses_total", "channel", "sms") > 0
docs/api.md:347:| `scc_send_slot_misses_total` | worker | `channel` | Yeni slot alan gönderimler: slotuna geç uyananlar ve worker'ın bir önceki gönderimine bir aralıktan yakın düşenler (D2) |
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/dispatch/dispatcher.go",
 "offset": 180,
 "limit": 95
}
```

#### Araç sonucu

```
180		}
181		base := time.Now()
182		for k, m := range ready {
183			deadline := base.Add(slots.Offset(k))
184			if !fits(deadline, cfg.ProviderTimeout, leasedAt.Add(m.LeaseLeft)) {
185				c.release(token, []string{m.ID})
186				continue
187			}
188			c.start()
189			go c.send(ctx, token, m, deadline, leasedAt)
190		}
191		c.lastSlot.Store(base.Add(slots.Offset(len(ready) - 1)).UnixNano())
192		return true
193	}
194	
195	// paced reports whether this worker may send on the channel now and, if
196	// so, books the moment: its sends stay one interval apart, within the late
197	// tolerance, whatever the shared row's slots say (a local GCRA). A
198	// reservation's deadlines are counted from the moment its reply arrives, so a
199	// slow reply (a commit or the network on a busy machine) moves a batch later
200	// than its slots, and the next batch, answered at once, would land on top of
201	// it: on CI 106 requests left in one second. A send that comes too soon
202	// takes a new slot, like a late one (D2); the worker never falls behind the
203	// shared schedule, so it cannot crowd another worker's slots either.
204	func (c *channelRun) paced(now time.Time, tolerance time.Duration) bool {
205		c.pace.Lock()
206		defer c.pace.Unlock()
207		if now.Before(c.nextSend.Add(-tolerance)) {
208			return false
209		}
210		c.nextSend = later(c.nextSend, now).Add(c.interval)
211		return true
212	}
213	
214	func later(a, b time.Time) time.Time {
215		if a.After(b) {
216			return a
217		}
218		return b
219	}
220	
221	func (c *channelRun) start() {
222		c.outstanding.Add(1)
223		c.wg.Add(1)
224	}
225	
226	func (c *channelRun) finish() {
227		c.outstanding.Add(-1)
228		c.wg.Done()
229	}
230	
231	// send waits for the message's slot, sends it and records the result. A
232	// send that would leave later than the tolerance takes a new slot, so no
233	// burst ever reaches the provider (D2). On shutdown a message still waiting
234	// is released as it was; one already sent finishes.
235	func (c *channelRun) send(ctx context.Context, token string, m Ready, deadline, leasedAt time.Time) {
236		defer c.finish()
237		x, cfg := c.x, c.x.d.Config
238		for tries := 0; ; tries++ {
239			// A new slot can fall after the lease too (S37).
240			if !fits(deadline, cfg.ProviderTimeout, leasedAt.Add(m.LeaseLeft)) {
241				c.release(token, []string{m.ID})
242				return
243			}
244			if !wait(ctx, time.Until(deadline)) {
245				c.release(token, []string{m.ID})
246				return
247			}
248			select {
249			case c.senders <- struct{}{}:
250			case <-ctx.Done():
251				c.release(token, []string{m.ID})
252				return
253			}
254			if time.Since(deadline) <= cfg.LateTolerance && c.paced(time.Now(), cfg.LateTolerance) {
255				break
256			}
257			<-c.senders
258			if tries >= 3 {
259				c.release(token, []string{m.ID})
260				return
261			}
262			s, err := reserve(ctx, x.d.Control, c.ch, 1, c.interval)
263			if err != nil {
264				c.release(token, []string{m.ID})
265				return
266			}
267			x.d.Metrics.SlotMiss(c.ch)
268			deadline = time.Now().Add(s.Offset(0))
269		}
270		// From here the attempt is real: it finishes and is recorded even if
271		// the worker is shutting down.
272		sctx := context.WithoutCancel(ctx)
273		start := time.Now()
274		res := x.d.Provider.Send(sctx, c.ch, m.ID, m.Payload)
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/dispatch/dispatcher.go",
 "offset": 86,
 "limit": 40
}
```

#### Araç sonucu

```
86	}
87	
88	// channelRun is the state of one channel's loop.
89	type channelRun struct {
90		x           *Dispatcher
91		ch          string
92		interval    time.Duration
93		outstanding atomic.Int64
94		lastSlot    atomic.Int64 // unix nanoseconds of the latest reserved slot
95		pace        sync.Mutex
96		nextSend    time.Time // this worker's earliest next send on the channel (paced)
97		senders     chan struct{}
98		wg          sync.WaitGroup
99	}
100	
101	func (x *Dispatcher) channel(ctx context.Context, ch string) {
102		cfg := x.d.Config
103		c := &channelRun{x: x, ch: ch, interval: Interval(cfg.Rate), senders: make(chan struct{}, cfg.Senders)}
104		for ctx.Err() == nil {
105			// Stay about one batch ahead of the slots: lease again when few
106			// messages are outstanding and the last slot is near (D2).
107			if c.outstanding.Load() > int64(cfg.MaxOutstanding-cfg.Batch) || time.Until(time.Unix(0, c.lastSlot.Load())) > cfg.Lead {
108				sleep(ctx, 5*time.Millisecond)
109				continue
110			}
111			if !c.round(ctx) {
112				sleep(ctx, cfg.Poll)
113			}
114		}
115		done := make(chan struct{})
116		go func() { c.wg.Wait(); close(done) }()
117		select {
118		case <-done:
119		case <-time.After(cfg.Drain):
120			x.d.Log.Warn("drain budget spent; leases will expire", "channel", ch)
121		}
122	}
123	
124	// round leases, prepares and schedules one batch; false when nothing was due.
125	func (c *channelRun) round(ctx context.Context) bool {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/dispatch/pacing_test.go"
}
```

#### Araç sonucu

```
1	package dispatch_test
2	
3	import (
4		"context"
5		"strings"
6		"sync/atomic"
7		"testing"
8		"time"
9	
10		"scc/internal/dispatch"
11		"scc/internal/testdb"
12		"scc/internal/testkit"
13	)
14	
15	// R15a, D2: the deadlines of a batch are counted from the moment the slot
16	// reservation's reply arrives. When that reply is slow (a commit or the
17	// network on a busy machine), the batch goes out later than its slots; the
18	// next batch, answered at once, must not land on top of it. On CI this put
19	// 106 SMS requests into one second (M4 run, our side and the provider's
20	// alike). Here the first batch reservation's reply is held 200 ms at 50/s:
21	// neither our side nor the provider may see more than 51 requests in any
22	// 1 s window.
23	func TestASlowReservationReplyDoesNotStackBatches(t *testing.T) {
24		var held atomic.Bool
25		restore := dispatch.SetReserve(func(ctx context.Context, db dispatch.DB, ch string, n int, interval time.Duration) (dispatch.Slots, error) {
26			s, err := dispatch.Reserve(ctx, db, ch, n, interval)
27			if n > 1 && held.CompareAndSwap(false, true) {
28				time.Sleep(200 * time.Millisecond)
29			}
30			return s, err
31		})
32		t.Cleanup(restore) // runs after the stack below has stopped
33	
34		d := testdb.Seeded(t)
35		s := testkit.StartFullStack(t, d, testkit.FullOptions{Dispatch: func(c *dispatch.Config) { c.Rate = 50 }})
36		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
37	
38		deadline := time.Now().Add(30 * time.Second)
39		for {
40			var status string
41			if err := d.Admin.QueryRow(context.Background(), `SELECT status FROM campaigns WHERE id = $1`, id).Scan(&status); err != nil {
42				t.Fatal(err)
43			}
44			if strings.HasPrefix(status, "completed") {
45				break
46			}
47			if time.Now().After(deadline) {
48				t.Fatalf("campaign still %s after 30 s", status)
49			}
50			time.Sleep(50 * time.Millisecond)
51		}
52		if !held.Load() {
53			t.Fatal("no batch reservation was held; the test did not test anything")
54		}
55		for _, c := range testkit.SendCheck(t, d.Admin, id) {
56			t.Logf("at 50/s with the first batch reply held 200 ms: peak sent %d, arrived %d", c.SentPeak, c.Peak)
57			if c.SentPeak > 51 || c.Peak > 51 || c.RateLimited != 0 || c.Sent != c.Total {
58				t.Fatalf("at 50/s: peak sent %d, arrived %d; own 429s %d; sent %d of %d", c.SentPeak, c.Peak, c.RateLimited, c.Sent, c.Total)
59			}
60		}
61	}
62	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/docs/api.md",
 "offset": 335,
 "limit": 20
}
```

#### Araç sonucu

````
335	```
336	
337	## Metrics (iç ağ, R22, D25)
338	
339	`GET /metrics` api ve worker'da, Prometheus metin formatında. Uçlar nginx'te yoktur; çalışan yığında `make metrics` ikisinin `scc_` satırlarını basar. Olay sayaçları yazım commit olduktan sonra artar ve süreç yeniden başlayınca sıfırlanır; `scc_messages`, `scc_queue_*` scrape anında veritabanından okunur.
340	
341	| Seri | Servis | Etiketler | Anlamı |
342	|---|---|---|---|
343	| `scc_send_attempts_total` | worker | `channel`, `outcome` | Kaydedilen sağlayıcı denemeleri (`accepted`, `replayed`, `retryable`, `ambiguous`, `rejected`, `payload_mismatch`) |
344	| `scc_provider_responses_total` | worker | `channel`, `code` | Denemelerin HTTP durumu; yanıt gelmediyse `none` |
345	| `scc_send_retries_total` | worker | `channel` | Yeni bir deneme planlayan denemeler |
346	| `scc_messages_finished_total` | worker | `channel`, `status`, `reason` | Son duruma ulaşan mesajlar (`sent`, `failed`, `skipped`) ve nedenleri |
347	| `scc_send_slot_misses_total` | worker | `channel` | Yeni slot alan gönderimler: slotuna geç uyananlar ve worker'ın bir önceki gönderimine bir aralıktan yakın düşenler (D2) |
348	| `scc_lease_reclaims_total` | worker | `channel` | Kirası dolduktan sonra yeniden kiralanan mesajlar (S12–S14) |
349	| `scc_send_attempt_duration_seconds` | worker | `channel` | Deneme süresi (histogram) |
350	| `scc_messages` | worker | `channel`, `status` | Bütün kampanyalarda kanal × durum mesaj sayısı |
351	| `scc_queue_depth` | worker | `channel` | Bekleyen, tekrar denenecek ve uçuştaki mesajlar |
352	| `scc_queue_oldest_seconds` | worker | `channel` | Vadesi gelmiş en eski bekleyen mesajın yaşı |
353	| `scc_queue_scrape_ok` | worker | — | Kuyruk gauge'ları okunabildiyse 1 |
354	| `scc_llm_calls_total` | api | `step`, `kind`, `outcome` | `llm_calls`'a yazılan model çağrıları |
````

### Araç çağrısı: Grep

```
{
 "pattern": "func TestMetricsAreDocumented",
 "path": "~/Desktop/case_study_claude/backend",
 "output_mode": "content",
 "-n": true,
 "-A": 25
}
```

#### Araç sonucu

```
backend/internal/policy/metrics_test.go:11:func TestMetricsAreDocumented(t *testing.T) {
backend/internal/policy/metrics_test.go-12-	code := readFile(t, "backend/internal/metrics/metrics.go")
backend/internal/policy/metrics_test.go-13-	doc := readFile(t, "docs/api.md")
backend/internal/policy/metrics_test.go-14-	names := metricName.FindAllStringSubmatch(code, -1)
backend/internal/policy/metrics_test.go-15-	if len(names) < 15 {
backend/internal/policy/metrics_test.go-16-		t.Fatalf("found only %d series in metrics.go", len(names))
backend/internal/policy/metrics_test.go-17-	}
backend/internal/policy/metrics_test.go-18-	for _, m := range names {
backend/internal/policy/metrics_test.go-19-		if !regexp.MustCompile("`" + m[1] + "`").MatchString(doc) {
backend/internal/policy/metrics_test.go-20-			t.Errorf("%s is not documented in docs/api.md", m[1])
backend/internal/policy/metrics_test.go-21-		}
backend/internal/policy/metrics_test.go-22-	}
backend/internal/policy/metrics_test.go-23-}
```

### Araç çağrısı: Grep

```
{
 "pattern": "t\\.Parallel\\(\\)|StartFullStack|SetReserve",
 "path": "~/Desktop/case_study_claude/backend/internal/dispatch",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/dispatch/export_test.go:14:// SetReserve replaces the slot reservation for a test (a reply that comes
backend/internal/dispatch/export_test.go:17:func SetReserve(f func(ctx context.Context, db DB, channel string, n int, interval time.Duration) (Slots, error)) func() {
backend/internal/dispatch/pacing_test.go:25:	restore := dispatch.SetReserve(func(ctx context.Context, db dispatch.DB, ch string, n int, interval time.Duration) (dispatch.Slots, error) {
backend/internal/dispatch/pacing_test.go:35:	s := testkit.StartFullStack(t, d, testkit.FullOptions{Dispatch: func(c *dispatch.Config) { c.Rate = 50 }})
backend/internal/dispatch/ratelimit.go:67:// (SetReserve, export_test.go).
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 126,
 "limit": 12
}
```

#### Araç sonucu

```
126	- **Revizyon (2026-11-30, Faz 4 M4):** Uygulamada kesinleşenler. Slot aralığı mikrosaniyeye yukarı yuvarlanır (90/sn'de 11.112 µs). Slot ayırma ifadesi kendi süresini (`clock_timestamp() - now()`) döndürür ve worker bunu beklemeden düşer: satır kilidinde bekleyen bir ifade bütün partiyi geç göndermez. Worker son slot 250 ms'ye yaklaşınca yeniden kiralar, kanal başına en fazla 128 mesaj tutar ve en fazla 64 HTTP isteği açar; gecikme kontrolü bu sınır alındıktan sonra, istekten hemen önce yapılır. İki havuz: kontrol 4 (kiralama, slot, finalizer), sonuç 16. Sağlayıcı istemcisi bağlantı sınırı koymaz ve `net/http`'nin isteği kendiliğinden yeniden göndermesini kapatır (`GetBody` boş): sağlayıcıya her varış, worker'ın kaydettiği bir denemedir.
127	- **Revizyon (2026-11-30, M4 kod incelemesi):** Parti boyu, bir kiraya sığan slot sayısıyla sınırlanır (en az 1, en fazla 64): 30 sn'lik kirada 1/sn'de 23, 2/sn'de 47. Yoksa düşük hızda ayrılan slotların bir kısmı geri verilir ve gerçek hız sınırın çok altında kalırdı (R15d). Kira sonu kontrolü (S37) geç kalıp yeni slot alan istek için de yapılır. Kiralama ifadesi kapanışta da sonuna kadar koşar; kapanış sırasında alınan mesajlar hemen bırakılır. İptal edilen bir ifade yine de commit olmuş olabilirdi; o zaman mesajlar kira dolana kadar bekler ve çökme sayacı artardı (D1).
128	- **İlgili:** R15, R37, Y10.
129	- **Revizyon (2026-12-01, Faz 4 kapanış incelemesinin bulgusu):** Bir slot, istek ve ardından gelebilecek durum sorgusu (son belirsiz denemede, D4) kiranın içinde bitecekse kullanılır: iki zaman aşımı ve yazım için 1 sn. Önceden tek zaman aşımı sayılıyordu; durum sorgusu kiradan taşabilirdi. Parti boyu da buna göre: 30 sn'lik kirada 3/sn'de 56, 2/sn'de 37, 1/sn'de 18 (`TestBatchFitsTheLease`, `TestASlotLeavesRoomForTheStatusQuery`).
130	- **Revizyon (2026-12-01, Faz 5, M4 CI koşuları): worker'ın kendi gönderimleri de aralıklı çıkar.**
131	  - **Bulgu:** M4'ün CI koşusunda (ce6d5c1) demo gönderiminde sağlayıcı bir saniyede 104 SMS isteği kaydetti ve kendi sınırlayıcısı 5'ini 429'la geri çevirdi. send-check'e bizim tarafın tepe değeri eklendikten sonraki koşuda (a1bf432) örnek brief'in SMS'inde bizim taraf bir saniyede 106 istek gönderdi, sağlayıcıya 106 vardı ve 6'sı 429 aldı; tüm seed'in SMS'i 100/100'de, chaos adımları 91–94'te kaldı. İki taraf her satırda eşitti: fazlalık gönderdiğimiz anda oluşuyordu, varışta değil. Kayıp ve çift 0.
132	  - **Neden:** Bir partinin zamanları, slot ayırtma ifadesinin yanıtının geldiği andan sayılır. Yanıt geç gelirse (meşgul makinede commit ya da ağ) parti slotlarından geç çıkar; hemen yanıtlanan sonraki parti onun üstüne biner. Bu, yukarıdaki sınırın kendisidir: ⌊90 × (1 + D)⌋ + 1, D ≈ 180 ms iken 106. CI'da DB tur süresinin dalgalanması varsayılan 100 ms'yi aştı. Yerelde 16 meşgul döngüyle CPU aç bırakıldığında tepe 91'den 94'e çıktı, sınıra yaklaşmadı.
133	  - **Karar:** Her worker kanal başına kendi gönderimlerini yerel bir GCRA ile aralar: bir gönderim, bu worker'ın kanaldaki bir önceki gönderiminden bir aralık (5 ms payla) sonra çıkabilir. Erken kalan gönderim, geç kalan gibi yeni slot alır. Worker paylaşılan takvimin gerisine düşmez; böylece başka bir worker'ın slotlarına da taşmaz. Erken kalan gönderim `scc_send_slot_misses_total`'a sayılır.
134	  - **Test:** `TestASlowReservationReplyDoesNotStackBatches`: 50/sn'de ilk partinin ayırtma yanıtı 200 ms bekletilir. Düzeltmeden önce bir saniyede 61 gönderim ve 61 varış (sınır 51); sonra ≤ 51.
135	  - **Alternatifler (seçilmedi):** Sonraki partiyi öncekinin bitişine kaydırmak tek worker'da yeter, ama worker'ı paylaşılan takvimin gerisinde bırakır; iki worker'da onun geç gönderimleri her parti sınırında öbür worker'ın slotlarına biner. Hızı düşürmek (kullanıcı istemedi). Yerel saati DB saatine en kısa tur süreli örneklerle eşlemek: daha karmaşık, testler DB saatini ileri aldığı için sıçramaları da yönetmek gerekir.
136	  - **Bedel:** Üst üste binen baş yeni slot aldığı için paylaşılan satırdaki eski slotları boşa gider; o an verim, örtüşme kadar düşer (180 ms'de yaklaşık 16 slot).
137	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).
```

### Araç çağrısı: Grep

```
{
 "pattern": "LateTolerance",
 "path": "~/Desktop/case_study_claude/backend",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/dispatch/dispatcher.go:26:	LateTolerance   time.Duration // a send later than this takes a new slot
backend/internal/dispatch/dispatcher.go:41:		LateTolerance: 5 * time.Millisecond, Lease: 30 * time.Second, ProviderTimeout: 5 * time.Second,
backend/internal/dispatch/dispatcher.go:254:		if time.Since(deadline) <= cfg.LateTolerance && c.paced(time.Now(), cfg.LateTolerance) {
backend/internal/worker/metrics_test.go:114:	late := func(c *dispatch.Config) { fast(c); c.LateTolerance = -time.Hour }
```

### Araç çağrısı: Grep

```
{
 "pattern": "SEND_RATE|LATE|Tolerance",
 "path": "~/Desktop/case_study_claude/backend/internal/config/config.go",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
61:	{Name: "SEND_RATE_PER_SECOND", Default: "90", Services: []Service{API, Worker}, Description: "Messages per second per channel the worker sends at most (D2, R15d); 1 to 100."},
66:	{Name: "MOCK_PROVIDER_LATENCY_MS", Default: "50-500", Services: []Service{MockProvider}, Description: "Response latency range of the mock provider in milliseconds, min-max (R18f)."},
```

### Araç çağrısı: Grep

```
{
 "pattern": "5 ms|geç kalan|slotunu|yeni slot",
 "path": "~/Desktop/case_study_claude/docs/architecture.md",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
100:   - her mesaj slotunu zamanlayıcıyla bekler; kanal başına en fazla 64 eşzamanlı istek açılır; istek hakkı alındıktan sonra 5 ms'den geç kalan yeni slot alır. Slot ile HTTP çağrısı arasında DB işi yapılmaz. `Idempotency-Key` mesaj kimliği, gövde saklanan baytlardır;
481:[Omitted long matching line]
685:| S30 | mock-provider anahtarı ayırttıktan sonra, kabulü yazmadan çöker ya da takılır | Kayıp / çift | "İşleniyor" rezervasyonu 30 sn'de düşer; mesaj kabul edilmemiş sayılır ve aynı anahtarla yeniden denenir. Kabul yazımı rezervasyon token'ıyla korunur: geç kalan ilk istek kabul yazamaz, 409 alır (D3) | Gider, tek kabul |
703:| K2 | mock-provider anahtarı ayırtıp kabulü yazmadan çökerse anahtar her denemede 409 alır | Denemeler 409'la tükenir; anahtar sorgusu "işleniyor" döner ve mesaj teslim edilmeden `failed(outcome_unknown)` olur (belirsiz sonuç kuralı, D4) | Düzeltildi (D3): rezervasyon 30 sn'de düşer; geç kalan kabul rezervasyon token'ıyla engellenir (S30) |
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/docs/architecture.md",
 "offset": 90,
 "limit": 20
}
```

#### Araç sonucu

````
90	6. **Gönder:** `POST /api/campaigns/{id}/send` (`If-Match`; gövde `{}`) → tek bir transaction, ardından 202 ve kanal başına kuyruğa alınacak sayılar. Yanıt kitleyle büyümez (R14a, D24):
91	   - `WHERE status = 'approved' AND version = $v` (süren üretim kirası yok) ile `approved → sending`; `send_started_at` kitlenin seçildiği andır;
92	   - `dispatch.Freeze`: onaylanan her kanalın kitlesi aynı transaction'da liste olarak dondurulur (`send_audiences`; Y5). Sayımla aynı koşul üreticisi `send_started_at` anıyla kullanılır, adres başına en küçük kimlikli kişi alınır, adresiyle birlikte. Listeler boşsa transaction geri alınır ve 409 `AUDIENCE_EMPTY` döner, kampanya onaylı kalır (R4e).
93	7. **Genişletme:** Worker 200 ms'de bir `sending` olup `expanded_at`'i boş kampanyaları alır. Her kampanya kendi transaction'ında, `FOR UPDATE SKIP LOCKED` ile işlenir (`campaign.Expand`):
94	   - `dispatch.Enqueue`: onaylanan her kanal için dondurulan listeden `INSERT … SELECT`. Kural yeniden çalışmaz; kişi başına, gönderdeki adresiyle bir mesaj; kişiselleştirme değerlerinin anlık görüntüsü alınır, çakışmada `ON CONFLICT DO NOTHING`. Arada izni kalkan kişiyi gönderim öncesi kontrol `skipped(no_consent)` yapar (R6c);
95	   - ardından `expanded_at` yazılır ve commit edilir. Dashboard o ana kadar sayaçlar yerine "Mesajlar kuyruğa alınıyor…" gösterir (`expanding`). Hata veren kampanya geri alınır ve o geçişte atlanır.
96	8. **Dağıtım:** Worker'da kanal başına bir döngü (`internal/dispatch`; D2, D4, D24):
97	   - zamanı gelen en fazla 64 mesajı (düşük hızda bir kiraya sığan slot kadarını) tek bir `UPDATE … FOR UPDATE SKIP LOCKED` ile 30 sn'lik kirayla alır ve commit eder; kanal başına en fazla 128 mesaj elde tutar, son slot 250 ms'ye yaklaşınca yeni parti kiralar;
98	   - hazırlık: 5 kez çöken mesajı göndermez, belirsiz sonuç kuralına verir (D4); izni ve adresi yeniden okur, kalkanları `skipped(no_consent | invalid_contact)` yapar (R6c). Belirsiz denemesi olan mesaj yeniden gönderilmez, sağlayıcının kaydı karar verir: kabul edilmişse `sent`, kaydı yoksa `skipped` (D4); henüz render edilmemiş olanları onaylanan içerik, `vars`, dondurulmuş altbilgi, kampanya bağlantısı ve abonelik bağlantısıyla bir kez render edip tek toplu yazımla saklar (geri dönüş metniyle de limiti aşan `failed(render_limit)` olur, §6);
99	   - partinin bütün mesajları için kanalın hız sınırı satırından tek ifadeyle slot alır; ifade kendi gecikmesini döndürür ve worker bunu beklemeden düşer. Slotu kiranın bitişine sığmayan mesaj temiz bırakılır (S37);
100	   - her mesaj slotunu zamanlayıcıyla bekler; kanal başına en fazla 64 eşzamanlı istek açılır; istek hakkı alındıktan sonra 5 ms'den geç kalan yeni slot alır. Slot ile HTTP çağrısı arasında DB işi yapılmaz. `Idempotency-Key` mesaj kimliği, gövde saklanan baytlardır;
101	   - sonucu D4'e göre sınıflar ve kira token'ıyla korunan tek ifadeyle yazar (`sent` / `retry` / `failed`); aynı ifade `send_attempts`'e deneme satırını ekler. SIGTERM'de gönderilmemiş kiralar sayaç artmadan bırakılır.
102	9. **Tamamlama:** Worker'daki finalizer her saniye, genişletilmiş ve bitmemiş mesajı kalmayan `sending` kampanyalarını CAS ile `completed` ya da `completed_with_failures` yapar. Temizlikçi her 60 sn'de 24 saatten eski idempotency kayıtlarını siler.
103	10. **Canlı durum:** `GET /api/campaigns/{id}/events` (EventSource + yeniden bağlanma sarmalayıcısı) → kampanya başına tek bir toplu sorgu her 500 ms'de çalışır; sıra numaralı tam anlık görüntü yalnızca değiştiyse gönderilir. Kanal başına istek/sn (`send_attempts`'ten, tekrarlar dahil; hız sınırının saydığı) ve gönderildi/sn taşır (D24).
104	11. **Gözlem:** api ve worker'da `/healthz`, `/readyz` ve iç ağdan `/metrics` (R22, D25). Seri listesi `docs/api.md`'de; `make metrics` ikisini basar.
105	
106	**Hazırlık: brief'ten onaya**
107	
108	```mermaid
109	sequenceDiagram
````

### Araç çağrısı: Grep

```
{
 "pattern": "slot|GCRA",
 "path": "~/Desktop/case_study_claude/README.md",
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
 "pattern": "dispatch\\.Reserve|[^.]reserve\\(",
 "path": "~/Desktop/case_study_claude/backend",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/dispatch/dispatcher.go:171:	slots, err := reserve(ctx, x.d.Control, c.ch, len(ready), c.interval)
backend/internal/dispatch/dispatcher.go:262:		s, err := reserve(ctx, x.d.Control, c.ch, 1, c.interval)
backend/internal/dispatch/pacing_test.go:26:		s, err := dispatch.Reserve(ctx, db, ch, n, interval)
backend/internal/dispatch/queue_test.go:172:				s, err := dispatch.Reserve(ctx, d.App, "sms", 5, interval)
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/dispatch/dispatcher.go",
 "offset": 268,
 "limit": 70
}
```

#### Araç sonucu

```
268			deadline = time.Now().Add(s.Offset(0))
269		}
270		// From here the attempt is real: it finishes and is recorded even if
271		// the worker is shutting down.
272		sctx := context.WithoutCancel(ctx)
273		start := time.Now()
274		res := x.d.Provider.Send(sctx, c.ch, m.ID, m.Payload)
275		<-c.senders
276		o := Classify(res)
277		since := time.Since(start)
278		sinceFirst := since
279		if m.SinceFirst != nil {
280			sinceFirst = *m.SinceFirst + time.Since(leasedAt)
281		}
282		st := State{ID: m.ID, Attempts: m.Attempts + 1, Ambiguous: m.Ambiguous, CrashCount: m.CrashCount, SinceFirst: sinceFirst}
283		step := Decide(st, o, cfg)
284		f := Finish{
285			ID: m.ID, CampaignID: m.CampaignID, Token: token, Attempted: true, Ambiguous: o.Class == ClassRetryAmbiguous,
286			Started: cmp.Or(res.Sent, start), Latency: res.Latency, HTTPStatus: o.HTTPStatus, ProviderCode: o.Code, LastError: o.Detail,
287		}
288		switch o.Class {
289		case ClassSent:
290			f.Outcome = "accepted"
291			if o.Replayed {
292				f.Outcome = "replayed"
293			}
294		case ClassRejected:
295			f.Outcome = "rejected"
296		case ClassPayloadMismatch:
297			f.Outcome = "payload_mismatch"
298		case ClassRetryAmbiguous:
299			f.Outcome = "ambiguous"
300		default:
301			f.Outcome = "retryable"
302		}
303		switch step.Kind {
304		case StepDone:
305			switch o.Class {
306			case ClassSent:
307				f.Status, f.ProviderID, f.LastError = Sent, o.ProviderID, ""
308			case ClassPayloadMismatch:
309				f.Status, f.Reason = Failed, "payload_mismatch"
310			default:
311				f.Status, f.Reason = Failed, "rejected"
312			}
313		case StepRetry:
314			f.Status, f.Delay = Retry, step.Delay
315		case StepGiveUp:
316			f.Status, f.Reason = Failed, "exhausted"
317		case StepResolve:
318			f.Status, f.Reason, f.ProviderID = Resolve(sctx, x.d.Provider, m.ID, "")
319		}
320		c.write(sctx, f, leasedAt.Add(m.LeaseLeft))
321	}
322	
323	// settle ends a message without sending it again: it crashed too often
324	// (S38), or its recipient withdrew after an ambiguous attempt (D4). The
325	// provider's record of its key decides.
326	func (c *channelRun) settle(ctx context.Context, token string, s Settle) {
327		defer c.finish()
328		sctx := context.WithoutCancel(ctx)
329		status, reason, id := Resolve(sctx, c.x.d.Provider, s.ID, s.Skip)
330		why := "crashed too often"
331		if s.Skip != "" {
332			why = "withdrawn after an ambiguous attempt"
333		}
334		c.write(sctx, Finish{ID: s.ID, CampaignID: s.CampaignID, Token: token, Status: status, Reason: reason, ProviderID: id, Ambiguous: true,
335			LastError: why}, time.Now().Add(s.LeaseLeft))
336	}
337	
```

### Araç çağrısı: SubagentHandback

```
{
 "message": "Kapsam: Faz 5, hız sınırı değişikliği (a1bf432'den bu yana commit'lenmemiş). 4 kod dosyası (dispatcher.go, ratelimit.go, export_test.go, pacing_test.go) ve 3 doküman (DECISIONS.md D2, docs/architecture.md, docs/api.md) incelendi. Bağlam için metrics.go, provider/client.go, mockprovider.go, testkit (full.go, send_check.sql), worker testleri ve queue.go da okundu.\n\nNot: dispatcher.go inceleme sırasında değişti. İlk okumada 194–195. satırlarda çift boş satır vardı (gofmt hatası olurdu), ikinci okumada kaldırılmıştı. Aşağıdaki satır numaraları dosyanın son hâline göre.\n\nSonuç: Kritik ya da yüksek bulgu yok. Yerel GCRA, tek worker için doğru. En önemli sorun şu: düzeltme iki worker'ın birbirine binmesini kapsamıyor, ama D2 ve kod yorumları kapsıyormuş gibi anlatıyor.\n\n| # | Önem | Kural | Dosya:satır | Bulgu |\n|---|---|---|---|---|\n| 1 | orta | Madde 7 (eksik test); R15a–b, R37c, Y10, D2 | ~/Desktop/case_study_claude/DECISIONS.md:133, ~/Desktop/case_study_claude/backend/internal/dispatch/dispatcher.go:202-203 ve 232-233 | Yerel GCRA yalnızca aynı worker'ın kendi partileriyle örtüşmesini görür. İki worker'da ise bir worker'ın partisinden sonra her zaman öbür worker'ın partisi gelir, bu yüzden yavaş yanıtın yol açtığı örtüşme yakalanmaz. Doküman ve yorumlar \"başka worker'ın slotlarına taşmaz\" diyor. |\n| 2 | orta (olası) | Madde 7; R15a | ~/Desktop/case_study_claude/backend/internal/dispatch/pacing_test.go:57 | 51, kontrol anları için tam teorik GCRA sınırı. İsteğin çıkış ve varış anlarındaki dalgalanmaya yalnızca 15–20 ms pay kalıyor; meşgul CI'da düzeltme doğru çalışırken de 52 ölçülebilir. |\n| 3 | düşük | Madde 7; D2, D25 | ~/Desktop/case_study_claude/backend/internal/dispatch/pacing_test.go:52-60 | `held` yalnızca bekletmenin yapıldığını kanıtlar. Örtüşmenin gerçekten oluştuğu ve erken kalan gönderimin sayaca yazıldığı doğrulanmıyor; test ileride hiçbir şey sınamadan geçebilir. |\n| 4 | düşük | Doküman doğruluğu; D2 | ~/Desktop/case_study_claude/DECISIONS.md:132-137, ~/Desktop/case_study_claude/docs/architecture.md:100 ve 481, ~/Desktop/case_study_claude/docs/api.md:347 | Metinde kesinlik sorunları: payın birikmediği yazılmamış, reddedilen her zaman \"baş\" değil, formül, Durum satırı ve akış adımı 8 güncel değil. |\n| 5 | düşük | Bakım; D2, D25 | ~/Desktop/case_study_claude/backend/internal/metrics/metrics.go:60, dispatcher.go:26 ve 231-234 | Metriğin Help metni, `LateTolerance` yorumu ve `send()` yorumu yeni davranışı anlatmıyor. |\n| 6 | düşük (olası) | Veri yarışı (soru 4) | ~/Desktop/case_study_claude/backend/internal/dispatch/ratelimit.go:68, ~/Desktop/case_study_claude/backend/internal/dispatch/export_test.go:17-21 | Üretim kodunda testin değiştirdiği bir paket değişkeni var. Bugün güvenli; paralel bir testte ya da drenaj bütçesi dolduğunda yarış doğar. |\n\n**Bulguların ayrıntısı**\n\n- **#1, dispatcher.go:202-203 ve 232-233, DECISIONS.md:133**\n  - **İddia:** Yorumda \"the worker never falls behind the shared schedule, so it cannot crowd another worker's slots either\" ve \"so no burst ever reaches the provider\" yazıyor. D2'de \"böylece başka bir worker'ın slotlarına da taşmaz\" yazıyor.\n  - **Senaryo:** İki worker'ın da birikmiş kuyruğu var. Bir worker yeni partiyi ancak kendi son slotu 250 ms'ye yaklaşınca ayırtır (dispatcher.go:107). O ana kadar öbür worker kendi partisini çoktan ayırtmıştır. Bu yüzden ortak satırdaki sıra kararlı hâlde A1, B1, A2, B2 olur. Bir worker'ın ardışık iki partisi arasında hep öbürünün 64 slotu (yaklaşık 711 ms) vardır.\n  - **Sonuç:** A2'nin ayırtma yanıtı 180 ms geç gelirse A2'nin kuyruğu B2'nin başıyla 180 ms örtüşür. Bir saniyede yaklaşık 106 istek çıkar, CI'da görülenin aynısı. A'nın yerel GCRA'sı yalnızca A'yı, B'ninki yalnızca B'yi görür; ikisi de reddetmez. R37c düzeninde düzeltme yavaş yanıt örtüşmelerinin neredeyse hiçbirini kapsamaz. Sınır eskisi gibi ⌊90(1+D)⌋+1.\n  - **Kötüleşme yok:** Reddedilen istek satırın sonuna gider ve yalnızca kendi eski slotunu boşa harcar.\n  - **Eksik test:** Yanıtı bekletilen iki worker'lı bir test yok. `TestTwoWorkersShareTheLimit` yanıtı bekletmiyor.\n  - **Düzeltme yönü:** D2'nin Karar ve Alternatifler maddeleri, architecture satırı ve iki yorum garantiyi tek worker'la sınırlasın ve iki worker için kalan sınırı yazsın. R37c'nin CI dalgalanmasında da tutması isteniyorsa iki seçenek var:\n    - ortak bir zaman referansı. D2'de seçilmeyen \"yerel saati DB saatine eşlemek\" alternatifi iki worker'ı da kapsar; bu bilgi Alternatifler maddesine de yazılmalı.\n    - en azından bu boşluğu görünür kılan iki worker'lı bir test varyantı. Bugünkü kodla kırmızı olur.\n\n    Karar kullanıcının.\n\n- **#2, pacing_test.go:57**\n  - **Sınırın hesabı:** Kilit sırasında her kabul `nextSend`'i en az I kadar ilerletir. Her kabul anı da bir önceki `nextSend − τ` değerinden küçük olamaz. Bu yüzden W uzunluğundaki bir pencerede en fazla 1 + ⌊(W+τ)/I⌋ kabul olur. send-check penceresi 999,999 ms; 50/sn'de I = 20 ms, τ = 5 ms ile bu tam olarak 51 eder. Yani testin sınırında hiç pay yok.\n  - **Ölçülen şey kontrol anı değil:**\n    - `SentPeak`: başlıkların yazıldığı an (`WroteHeaders`, ~/Desktop/case_study_claude/backend/internal/provider/client.go:95).\n    - `Peak`: sağlayıcı handler'ına giriş anı (~/Desktop/case_study_claude/backend/internal/mockprovider/mockprovider.go:203).\n  - **52 için gereken:** Ardışık 52 kabulün kontrol anları en az 51·20 − 5 = 1015 ms'ye yayılır (pay kullanılmadıysa 1020 ms). Pencereye 52 sığması için ilk isteğin çıkışının sonuncudan 15–20 ms daha fazla gecikmesi yeter.\n  - **Senaryo:** Race detector'lı 2 vCPU'lu runner'da i. isteği yazan writeLoop goroutine'i, `paced` döndükten sonra 20 ms bekler (ya da sağlayıcı handler'ı geç başlar). i+1 ile i+51 arası zamanında çıkar. Pencerede 52 olur ve düzeltme doğru çalışırken test kırmızı olur.\n  - **Karşılaştırma:** 192 SMS'te bunun olabileceği yaklaşık 140 konum var. Benzer testlerin en dar payı bu; `TestTwoWorkersShareTheLimit`'te pay yaklaşık 45 ms.\n  - **Düzeltme yönü:** Aralığı dalgalanmaya göre büyük tut: daha düşük hız (ör. 20/sn), orantılı olarak daha uzun bekletme ve daha küçük parti ya da kitle. Ya da 50/sn'de 52'ye izin ver; düzeltmesiz 61 yine yakalanır. Karar kullanıcının.\n\n- **#3, pacing_test.go:52-60**\n  - **Ne kanıtlanmıyor:** `held` bekletmenin yapıldığını kanıtlar, örtüşmenin oluştuğunu değil.\n  - **Örtüşmenin koşulları:**\n    - ikinci partinin turu (Lease + Prepare + Reserve), Lead tetiklemesinden sonraki yaklaşık 70 ms içinde biter;\n    - kitle 64'ten büyüktür. Örnek brief'in SMS kitlesi 192 (DECISIONS.md:660).\n  - **Risk:** Batch, Lead ya da seed değişirse (örneğin parti kitleden büyük olursa) test düzeltme olmadan da yeşil kalır.\n  - **Testsiz iddia:** D2:133 ve api.md:347'deki \"erken kalan gönderim `scc_send_slot_misses_total`'a sayılır\" davranışının testi yok. `TestSlotMissesAreCounted`, `LateTolerance = -1h` kullanır; kısa devre yüzünden `paced` hiç çağrılmaz.\n  - **Düzeltme yönü:** Testte ön koşulu ya da sonucu ölç: SMS için slot kaçırma sayacının 0'dan büyük olması, ya da ikinci ayırtmanın ilk partinin son slotundan önce dönmesi.\n\n- **#4, dokümanlar**\n  - DECISIONS.md:133, \"bir önceki gönderiminden bir aralık (5 ms payla) sonra\": Kod önceki gönderime değil, GCRA'nın teorik zamanına bakar (`later(nextSend, now) + I`), bu yüzden pay birikmez. Metin \"her gönderim bir öncekinden I − 5 ms sonra çıkabilir\" diye okunursa saniyede yaklaşık 164 istek sonucuna varılır. Güvenlik argümanı tam da birikmemeye dayandığı için bu açıkça yazılmalı.\n  - DECISIONS.md:136 ve architecture.md:481, \"üst üste binen baş yeni slot alır\": Her adımda iki aday yarışır ve ikinci gelen reddedilir. İki partinin faz farkı φ < I − τ ise sonraki partinin başı, değilse geç kalan partinin kuyruğu reddedilir; 90/sn'de oran kabaca %55'e %45. Reddedilen sayı ve bedel aynı, ama tarif yanlış.\n  - DECISIONS.md:132, \"D ≈ 180 ms iken 106\": Formül 180 ms'de ⌊90×1,18⌋+1 = 107 verir. 106 için D yaklaşık 170 ms olmalı.\n  - DECISIONS.md:137: Durum satırı 2026-12-01 tarihli revizyonları anmıyor; bunlardan biri bu değişiklik.\n  - architecture.md:100 (akış, adım 8): Hâlâ yalnızca \"5 ms'den geç kalan yeni slot alır\" diyor; erken kalan gönderim yok.\n  - api.md:347, \"bir aralıktan yakın\": Küçük bir eksik; 5 ms pay ve teorik zaman belirtilmemiş.\n\n- **#5**\n  - metrics.go:60: Help metni hâlâ \"Sends that woke too late for their slot and took a new one (D2)\". Bu metin `/metrics`'te görünür ve artık eksik.\n  - dispatcher.go:26: `LateTolerance` yorumu, alanın artık GCRA payı olarak da kullanıldığını söylemiyor.\n  - dispatcher.go:231-234: `send()` yorumu erken kalan gönderim yolunu anmıyor ve \"no burst ever reaches the provider\" diyor (bkz. #1).\n  - Sayaç iki nedeni (geç ve erken) ayırmıyor. Etiket eklemek kullanıcının kararı.\n\n- **#6, ratelimit.go:68 ve export_test.go**\n  - **Bugün neden güvenli:**\n    - Değişken, worker goroutine'leri başlamadan önce yazılıyor; `go` deyimi sırayı garanti ediyor.\n    - Eski değer, `t.Cleanup`'ın LIFO sırası sayesinde `w.Stop()` ve `<-w.done` tamamlandıktan sonra geri yükleniyor (full.go:247, 269-270).\n    - dispatch paketinde `t.Parallel` kullanan test yok.\n  - **Yarış nerede doğar:**\n    - (a) İleride `SetReserve` kullanan paralel bir test yazılırsa.\n    - (b) `channel()`'ın drenaj bütçesi dolarsa (testte 3 sn; dispatcher.go:117-121). O sırada yaşayan bir `send()` goroutine'i 262. satırda `reserve`'ü okurken geri yükleme yazar.\n  - **Düzeltme yönü:** Fonksiyonu `Deps` ya da `Config` üzerinden enjekte et, ya da \"paralel testte kullanılmaz\" kısıtını yoruma açıkça yaz.\n\n**Sorulara yanıtlar**\n\n1. **Doğruluk.**\n   - Kontrol anlarında tek bir worker'ın 1 sn'lik penceresindeki gönderim sınırı 1 + ⌊(W+τ)/I⌋: 90/sn'de 91, 50/sn'de 51. Goroutine sırası bunu bozmaz. `now` kilitten önce okunur; daha eski bir `now` yalnızca reddedilebilir, sınır kilit sırasında yine geçerli.\n   - Kapsanan yollar: yeniden slot alan istekler, retry'lar ve eşzamanlı goroutine'ler. Hepsi sağlayıcıya tek çağrı noktasından gider (dispatcher.go:274); reddedilen istek sağlayıcıya hiç ulaşmaz.\n   - τ = 5 ms, I'dan küçük olduğu için patlama 1. \"Hız + 1\" sınırı 200/sn'nin altındaki hızlarda geçerli.\n   - Gerçek çıkış anı için sınıra Δ eklenir. Δ, kontrol ile `WroteHeaders` arasındaki dalgalanmadır (bağlantı kurma, writeLoop'un çalışmaya başlaması). 90/sn'de Δ yaklaşık 105 ms'nin altında kaldıkça en fazla 100.\n   - Kontrolün yeri doğru: gönderici hakkı alındıktan sonra, HTTP çağrısından hemen önce. Hakkı beklemeden önce kontrol etmek, kuyrukta bekleyen istekleri topluca bırakırdı.\n   - Durum sorguları (Resolve; dispatcher.go:318 ve 329) aralanmıyor ve slot almıyor. mock-provider bunları ne sınırlıyor ne `request_log`'a yazıyor. Bu, D2 ve D4'ün eski kararı; değişmedi.\n   - Bu değişiklikten bağımsız not: `SEND_RATE_PER_SECOND` 100'e kadar izin veriyor. 100/sn'de kapalı 1 sn penceresinde 101 istek mümkün; slotlarla da öyleydi.\n\n2. **Canlılık ve verim.**\n   - **Kilitlenme ya da açlık yok.** Bir istek ancak bu worker'ın son kabulünden en fazla bir aralık sonra gelmişse reddedilir; çünkü `nextSend` son kabulden en fazla I + τ ileridedir. Son kabulden I + τ sonra gelen ilk aday mutlaka geçer.\n   - **Ret sayısı:** Kendi iki partisi arasındaki her yanıt gecikmesi düşüşü için yaklaşık ⌈(düşüş − τ)/I⌉ ret olur. 180 ms'de bu 16 ediyor.\n   - **Zincirleme ret olmaz.** Yeni slot satırın sonunda, zaten ayırtılmış sonraki partinin arkasındadır; zincirleme ancak yeni slotun yanıtı da yavaşsa olur.\n   - **Kenar durum:** Satırda bekleyen iş yoksa (tat ≤ now) ve tek mesajlık bir tur, geç kalan bir partinin kuyruğuna denk gelirse yeni slot \"şimdi\" çıkar. Mesaj art arda reddedilebilir: 4 deneme, ardından bırakma, ardından yeniden kiralama (Release, `next_attempt_at = now` yazar; queue.go:86-90). Bu döngü en fazla kuyruğun kalan süresi (≤ D) kadar sürer. Deneme sayılmaz, çökme sayacı artmaz, kayıp olmaz.\n   - **3 denemede bırakma:** Normal çalışmada nadir olmalı, ama bunu gösteren bir metrik yok.\n   - **Verim (R15c):** Her yavaş yanıt, o partinin geç başlaması kadar (D) süre kaybettirir; bu D2'deki \"Bedel\" maddesiyle uyumlu. Eski kod bu süreyi patlamayla geri kazanıyordu. 80/sn'nin altına düşmek için her partide ortalama yaklaşık 80 ms'lik bir düşüş gerekir. Risk düşük.\n   - **`fits` (S37):** Her döngünün başında kontrol ediliyor (dispatcher.go:240).\n   - **Kapanış:** İptal edilmiş bağlamla `reserve` hata verir; mesaj bırakılır, slot kaçırma sayılmaz (dispatcher.go:262-266).\n   - **`lastSlot` ve Lead:** Yeniden slot alan istekler `lastSlot`'u güncellemez. Bu zararsız: bu istekler satırın sonundadır, `MaxOutstanding` elde tutulan mesaj sayısını sınırlar ve sonraki parti onların arkasına gelir.\n   - **Hızlı testler** (1000/sn, I = 1 ms, τ'dan küçük): Aynı anda 6'ya kadar istek çıkabilir. CI'da parti sınırlarında biraz daha fazla yeniden slot alma ve bırakma görülür; bu yalnızca süreyi etkiler. Bunlara bağlı bir doğrulama yok: `TestShutdownReleasesWaitingMessages` ve `TestWorkerMetricsMatchTheDatabase` yalnızca deneme ve retry sayıyor.\n\n3. **İki worker.**\n   - En kötü durumda aynı, kötüleşme yok. Ayrıntı #1'de.\n   - Kararlı hâlde partiler worker'lar arasında sırayla dağıldığı için yerel GCRA neredeyse hiç devreye girmez.\n\n4. **Veri yarışları.**\n   - `nextSend` yalnızca `paced` içinde, `c.pace` kilidi altında okunup yazılıyor; temiz.\n   - `reserve` bugün güvenli; kalan risk #6'da.\n\n5. **Test.**\n   - **Anlamlı:** Düzeltmesiz beklenen değer 50 + 10 + 1 = 61; bildirilen 61/61 ile tutarlı. 200 ms'lik bekletme CI'da görülen yaklaşık 170–180 ms'ye yakın.\n   - **Koşu süresine bağlılık:** Runner yavaşladıkça örtüşme küçülür. İkinci partinin turu 150 ms sürerse düzeltmesiz değer yaklaşık 57 olur, yine 51'in üstünde. Tur yaklaşık 250 ms'yi aşarsa örtüşme kalmaz ve test boşa geçer (#3).\n   - **Sağlamlık:** #2.\n   - **Uyku kullanımı:** 50 ms'lik yoklama, son tarihi olan bir döngü; worker testlerindeki `waitDone` ile aynı kalıp. 200 ms'lik uyku senkronizasyon için değil, enjekte edilen hatanın kendisi; uygun.\n\n6. **Dokümanlar:** #1, #4 ve #5.\n\n**Kural bazında durum**\n\n1. **Rune ile sayım:** kapsam dışı. Metin işleme yok.\n2. **Parametreli SQL:** temiz. Yeni SQL yok; Reserve ifadesi değişmedi, değerler $1–$3 ile bağlı.\n3. **LLM çıktısı:** kapsam dışı.\n4. **Idempotency ve sürüm:** temiz.\n   - Yeni durum yazımı yok.\n   - Gönderim hakkı ayrıldıktan sonra sağlayıcı tam bir kez çağrılıyor; reddedilen istek hiç çağırmıyor.\n   - Bırakma, mevcut token ve durum CAS'ıyla yapılıyor.\n   - Anahtar değişmedi.\n5. **Retry-After ve zaman:** temiz.\n   - 429, backoff ve Retry-After değişmedi.\n   - Yerel GCRA bilerek yerel monoton saati kullanıyor: D2'deki göreli beklemelerle tutarlı. `app_now` testlerde kaydırıldığı için burada yanlış sonuç verirdi.\n   - Üretim kodunda `time.Sleep` yok.\n6. **Loglarda kişisel veri:** temiz. Yeni log yok; mevcut `reserve failed` ve `release failed` satırları yalnızca kanal ve pgx hatası içeriyor.\n7. **Testler:** bulgu var: #2, #3 ve #1'deki eksik iki worker'lı test.\n\n**Doğrulanamayanlar**\n\n- Testin düzeltmesiz 61/61 kırmızı, düzeltmeyle yeşil olduğu; koşu gerekir, aritmetik tutarlı.\n- CI runner'da `paced` ile `WroteHeaders` arasındaki ve sağlayıcı handler'ının girişindeki dalgalanmanın dağılımı; #2'nin gerçek olasılığı buna bağlı.\n- Compose'da ve CI'da erken red ve 3 denemede bırakma sıklığı. Bırakma için metrik yok; `make api-smoke` ve `make chaos`'un hız adımından sonra `scc_send_slot_misses_total` okunarak görülebilir.\n- İki worker'lı yükte gerçek tepe değeri (`make chaos` hız adımı, CI benzeri yük altında); #1'in pratik etkisi.\n- `make lint` sonucu. İlk okumadaki gofmt sorunu ikinci okumada giderilmişti."
}
```

#### Araç sonucu

```
{"success":true,"message":"Report delivered to your caller."}
```
