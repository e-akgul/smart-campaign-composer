# Ajan 23: general-purpose — Audit docs against the code

Başlangıç 2026-11-30 17:20:31 · model claude-opus-5-5 · ana oturumdaki çağrı `toolu_016gMfbAPNoscSQwMyKSBMvA`

## Görev · 2026-11-30 17:20:31

Smart Campaign Composer projesinin belgelerini koda karşı denetle; belgelerin kodla çeliştiği ya da eksik kaldığı yerleri bul. Repo: ~/Desktop/case_study_claude (Go backend `backend/`, Vue web `web/`). Dosya değiştirme, komut da çalıştırma: yalnızca Read, Grep ve Glob kullan. `.env` adlı dosyayı okuma; `.env.example` serbest.

## Denetlenecek belgeler (Türkçe)

1. `docs/api.md`: uçlar, istek ve yanıt alanları, başlıklar, hata kodları, SSE olayları, örnekler.
2. `docs/architecture.md`: §2 bileşenler, §3 çekirdek akış ve sequence diyagramları, §4 veri modeli (4.1 ER, 4.2 tablolar ve CHECK'ler, 4.3 indeksler, 4.4 sürüm alanları), §5 durum makineleri, §6 hata noktaları, §7 güvenlik sınırları, §10 senaryolar.
3. `CLAUDE.md`: dizin haritası, komutlar tablosu, değişiklik tarifleri.
4. `README.md`: komutlar tablosu, gönderim ve demo bölümleri, mock ayarları.
5. `DECISIONS.md`: yalnızca başlık satırı (3. satır), indeks tablosu ve D19–D24 ile 2026-11-30 tarihli "Revizyon" maddeleri. Son durumu anlatıyorlar mı, kendi aralarında ya da kodla çelişiyorlar mı?

## Doğruluk kaynakları (kod)

- Uçlar ve JSON: `backend/internal/api/` (api.go'daki yönlendirici, campaigns.go, content.go, segment uçları, respond.go), `backend/internal/campaign/` (Detail, Readiness, Approval, SendResult tipleri; approve.go, expand.go, finalize.go, service.go), `backend/internal/live/live.go` (Snapshot).
- Hata kodları: `backend/internal/apperr/`.
- Şema: `backend/internal/migrations/00001…00007_*.sql`.
- Gönderim hattı: `backend/internal/dispatch/` (state.go geçiş tablosu, enqueue.go Freeze ve Enqueue, queue.go, prepare.go, dispatcher.go, classify.go, resolve.go, results.go), `backend/internal/provider/client.go`, `backend/internal/mockprovider/mockprovider.go`, `backend/internal/worker/`.
- Ortam değişkenleri: `backend/internal/config/config.go`, `compose.yaml`, `.env.example`.
- Make hedefleri: `Makefile`. Betikler: `scripts/`.
- Web: `web/src/` (router, views, components, stores, api, i18n).

## Bilinen son değişiklikler (kontrol et, doğru anlatılıyor mu)

- Gönder artık mesaj yazmıyor: kanal başına kitleyi `send_audiences`'e dondurur (`dispatch.Freeze`). Worker'ın genişletme döngüsü (`campaign.Expand`, 200 ms) mesajları bu listeden oluşturur ve `expanded_at`'i yazar. Finalizer yalnızca genişletilmiş kampanyayı tamamlar. Anlık görüntüde `expanding` alanı var.
- Onay ve gönder `If-Match` ister, aynı Idempotency-Key ile kayıtlı yanıtı tekrar eder; onay gövdesi `{acks, note}`.
- `send_attempts` tablosu, dashboard'da `requests_per_s` ve `sent_per_s`, `make send-check`, api-smoke v4 (R14a ölçümü dahil).

## Çıktı

Bulguları belge ve bölüm sırasıyla listele. Her bulgu için:
- belge:satır,
- belgenin dediği,
- kodun gösterdiği (dosya:satır),
- önerilen düzeltme (bir cümle, Türkçe).

Yalnızca kodla doğrulayabildiğin çelişkileri ve eksikleri yaz. Üslup ya da tercih önerisi verme. Emin olmadığını "olası" diye işaretle. Sonda temiz bulduğun bölümleri kısaca say.

## Görev · 2026-11-30 17:20:31

<system-reminder>
Your final report is delivered through SubagentHandback: when your work is complete, call SubagentHandback({message: <your full report>}). The call ends your run, so make it your last step. Only a SubagentHandback call reaches your caller as your result; plain text you write at the end is not delivered. Do not also send the report with SendMessage: your caller would get it twice.
</system-reminder>

#### Yüklenen talimat: CLAUDE.md

````
# CLAUDE.md — Smart Campaign Composer

Pazarlamacının doğal dille yazdığı kampanya isteğini Claude ile hedef kitleye ve SMS/e-posta içeriğine çeviren, onaya sunan ve gönderimi canlı izleten sistem (Insider One case çalışması). Kaynaklar: [docs/case-brief.md](docs/case-brief.md) (case metni), [docs/requirements.md](docs/requirements.md) (R1–R61, Y1–Y25), [DECISIONS.md](DECISIONS.md) (D0–D18), [docs/architecture.md](docs/architecture.md).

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
  internal/httpx         sunucu, health, graceful shutdown, hata zarfı
  internal/logx          slog kurulumu; kimlik bilgisi ve kişisel veri maskeleme (R36e)
  internal/api           istek kapısı (Host, Origin, JSON, Idempotency-Key, gövde sınırı), kampanya uçları, SSE
  internal/worker        worker'ın HTTP yüzeyi
  internal/apperr        hata kodu kayıt defteri ve HTTP durumları (Y24)
  internal/jsonx         ham bayt kontrolleri, JSON Schema doğrulaması, Claude'a giden şemanın ayıklanması, akan JSON'dan metin alanları (FieldStream)
  internal/segment       segment.v1: alan kayıt defteri, doğrulayıcı, derleyici (parametreli SQL), sayım
  internal/content       içerik: şablon ve değişkenler, tek geçişli render, en kötü durum ve sınırlar, R12 doğruluk uyarıları, abonelik bağlantısı
  internal/campaign      kampanya durum makinesi, CAS'lı depo, servis; kitle ve içerik üretimi, önizleme
  internal/idem, live, ids  Idempotency-Key kayıtları; durum anlık görüntüleri ve SSE hub'ı; UUID üretimi
  internal/mockprovider  mock sağlayıcının handler'ları
  internal/mockllm       mock-llm: gerçek API'nin istek denetimleri, JSON ve SSE yanıtları, Türkçe kitle ve içerik beyni, `[mock:<senaryo>]` senaryoları
  internal/llmprovider   LLM sağlayıcı seçimi (auto | mock | claude)
  internal/llm           Messages API istemcisi (Go SDK v2; ortamdan okumaz), adım döngüsü (retry, onarım, ≤ 5 çağrı), akışlı çağrı ve zamanlayıcıları (stream.go), prompts/
  internal/textx         NFC, rune sayımı, Türkçe harf katlama (FoldKey), SMS kodlama bilgisi
  internal/dbadmin       advisory lock, roller, DB yetkileri
  internal/migrations    goose SQL migration'ları (embed)
  internal/seed          deterministik seed (yalnızca tamsayı) ve zaman kaydırma
  internal/migrateseed   tek seferlik kurulum işi
  internal/devtools      scrub ve docscheck paketleri
  internal/testdb        test başına şablondan klon veritabanı; seed'li şablon (Seeded), saat ileri sarma (Advance)
  internal/testkit       yalnızca testler: örnek brief'in referans SQL'i, süreç içi yığın (StartStack), ortak yardımcılar
  internal/policy        repo politika testleri (compose, Dockerfile, env, dokümanlar, hook'lar, CI)
  internal/skeleton      süreç içi uçtan uca iskelet testi
  internal/e2e           R44: örnek brief'in uçtan uca testi (StartStack); her kilometre taşında bir adım uzar
web/                     Vue 3 + TS + Vite + Pinia; nginx yapılandırması web/nginx/
  src/text               karakter sayacı, en kötü durum uzunluğu ve SMS bilgisi (backend'deki textx ve content ile aynı kurallar)
  src/api                HTTP istemcisi (Idempotency-Key, If-Match, hata zarfı), yanıt tipleri, POST yanıtı SSE okuyucusu (sse.ts)
  src/i18n               Türkçe hata ve uyarı metinleri, etiketler; kural metni kuraldan üretilir
  src/stores, src/views, src/components  Pinia store'ları, ekranlar, bileşenler
  src/shared             Go ve Vitest'in ortak test vektörleri (text-vectors.json)
scripts/                 smoke.sh, verify.sh, clean-clone-check.sh, secrets-scan.sh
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
| `make up` / `make down` | Yığını başlatır (healthy olana kadar bekler) / durdurur |
| `make reset` | Yığını durdurur ve veritabanını siler; seed sürümü değişince gerekir |
| `make logs SERVICE=api` | Logları izler |
| `make test` | Backend (race, gerçek Postgres) ve frontend testleri; internetsiz test projesi |
| `make lint` | golangci-lint, ESLint, vue-tsc ve workflow'lar için actionlint (`make actionlint`) |
| `make smoke` | Çalışan yığını host'tan kontrol eder |
| `make api-smoke` | Örnek brief'i çalışan yığında nginx üzerinden API'ye koşar; sayıları referans SQL'le karşılaştırır |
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
| `ai-session-export` | Skill; `/ai-session-export <faz> <konu>` ile kullanıcı çağırır | Ham dışa aktarımı temizler, `ai-sessions/`'a ekler, listeyi günceller | `make scrub-check` 0 bulgu | Bekliyor: ilk koşu ilk dışa aktarımla, Faz 3 kapanışında |
| `phase-close` | Skill; `/phase-close <faz>` ile kullanıcı çağırır | Kanıt toplar (`make verify` dahil), denetim çalıştırır, §8 kaydı ve Durum taslağı; commit, temiz klon kontrolü, tag ve push onayla | Kayıt ve tag oluşur; temiz klon kontrolü tag'lenen commit'te geçer | 2026-11-29: ilk koşu Faz 3 kapanışı; kanıtlar ve durumlar requirements.md §8'de |
| `verify` | Skill; `/verify` ile kullanıcı çağırır; Claude Code'un yerleşik `/verify`'ının yerine geçer | Faz sonu doğrulaması: `make lint`, `make test`, yığın (`make up`, her servisin health durumu, `make smoke`), örnek brief'le API smoke (`scripts/api-smoke.sh`; yoksa "yok"). İlk hatada durur, hatayı gösterir; sonucu kısa tabloyla raporlar | `TestVerifyScript` (sahte make ve docker ile 6 senaryo), `TestSkillFrontmatter`, `TestVerifySkill` | 2026-11-29: testler geçti; `/verify` ilk koşu: lint 17 sn, test 14 sn, stack 3 sn, api-smoke yok |
| `requirements-auditor` | Subagent; yalnızca Read, Grep, Glob | Fazın R satırlarını sohbet bağlamı olmadan kanıtla denetler | Çıktı tablosu; kaydında komut yok | 2026-11-29: iki koşu. İskelet sonrası 37 alt kriter (bulgular D17 revizyonunda); Faz 3 kapanışında 13 gereksinim (bulgular D16 revizyonunda ve §8 kaydında) |
| `code-reviewer` | Subagent; yalnızca Read, Grep, Glob; Faz 4'ten itibaren `phase-close` içinde çağrılır | Fazın değişen kodunu yedi maddelik listeyle inceler: rune ile sayım (R8, Y4), parametreli segment SQL'i (R36c, D5), LLM çıktısının doğrulanması ve escape'i (R30), idempotency ve sürüm kontrolleri (R33, D13), Retry-After (R17, Y11), loglarda kişisel veri (R36e), zayıflatılmış testler (R43e). Bulguları önem sırasıyla dosya:satır vererek raporlar; düzeltme yapmaz | `TestAgentFrontmatter` (alanlar ve salt okunur araçlar), `TestCodeReviewerChecklist` | 2026-11-29: testler geçti, agent tipi oturumda yüklendi; Faz 3 deneme koşusu kullanıcı isteğiyle durduruldu. İlk tam koşu Faz 4 kapanışında |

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
- [Dev environment quirks](dev-env-quirks.md) — Docker DNS needs --dns 8.8.8.8 for go mod tidy; bash-guard blocks dot-glob/env-name/API-key-variable text; hidden browser pane needs resize_window
```

### Araç çağrısı: ToolSearch

```
{
 "query": "select:Grep,Glob",
 "max_results": 5
}
```

#### Araç sonucu

```
No matching deferred tools found
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/docs/api.md"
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
14	| Origin | Veri değiştiren istekte `Origin` varsa isteğin kendi origin'iyle, port dahil, aynı olmalı; `Sec-Fetch-Site` varsa `same-origin` olmalı. CORS başlığı hiç gönderilmez | 403 `ORIGIN_NOT_ALLOWED` |
15	| İçerik türü | Veri değiştiren istekte `Content-Type: application/json` | 415 `UNSUPPORTED_MEDIA_TYPE` |
16	| Tekrar anahtarı | Veri değiştiren istekte `Idempotency-Key`: 8–64 karakter, `[A-Za-z0-9_-]` | 400 `IDEMPOTENCY_KEY_REQUIRED`, `IDEMPOTENCY_KEY_INVALID` |
17	| Gövde | En fazla 64 KiB; tek bir JSON değeri; yinelenen anahtar yok; geçerli UTF-8; metinlerde U+0000 yok | 413 `BODY_TOO_LARGE`, 400 `INVALID_JSON` |
18	| Şema | Bilinmeyen alan yok, tipler doğru | 422 `VALIDATION_FAILED` |
19	
20	- **Tekrar:** Aynı `Idempotency-Key` ve aynı gövdeyle tekrarlanan oluşturma, onay ya da gönder isteği ilk yanıtı bayt bayt tekrarlar ve ikinci bir etki yaratmaz; farklı gövdeyle 422 `IDEMPOTENCY_KEY_REUSED` alır. Onay ve gönderde karşılaştırma `If-Match`'i de kapsar: aynı anahtar başka bir sürümle 422 alır. Anahtarın kapsamı uçtur; onay ve gönderde kampanya da kapsama girer. Yalnızca 2xx yanıtlar saklanır (24 saat). Anahtar her veri değiştiren istekte zorunludur (CSRF); diğer isteklerde yanıt tekrarlanmaz.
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
31	    "params": {},
32	    "errors": [
33	      { "path": "/conditions/0/values/0", "code": "UNKNOWN_CITY", "params": { "value": "Istanbull" } }
34	    ]
35	  }
36	}
37	```
38	
39	`code` makine kodudur, `message` İngilizce geliştirici mesajıdır; Türkçe metni arayüz `code`'dan üretir (Y24). `errors[]` alan bazlı sorunları JSON pointer yollarıyla verir.
40	
41	## Uçlar
42	
43	### `GET /api/meta`
44	
45	Arayüzün sunucudan öğrendikleri: etkin LLM sağlayıcısı ve istenen model (R28g), sınırlar, şehirler ve segment alanları.
46	
47	```json
48	{
49	  "llm": { "provider": "mock", "reason": "no_api_key", "model": "claude-opus-5-5" },
50	  "limits": { "brief_min": 10, "brief_max": 2000, "sms": 160, "email_subject": 80, "email_body": 5000 },
51	  "cities": [{ "code": "istanbul", "display": "İstanbul" }],
52	  "languages": ["tr", "en"],
53	  "segment_fields": [{ "name": "city", "kind": "set", "ops": ["in", "not_in"] }],
54	  "segment_limits": { "conditions": 20, "window_days_min": 1, "window_days_max": 365, "count_max": 1000 },
55	  "send_rate_per_second": 90
56	}
57	```
58	
59	`send_rate_per_second` kanal başına gönderim hızı sınırıdır (`SEND_RATE_PER_SECOND`, D2); dashboard hızları bu sınırın yanında gösterir.
60	
61	### `POST /api/campaigns`
62	
63	Taslak kampanya oluşturur (R1). `channels` verilmezse iki kanal da açıktır (Y6); `cta_url` isteğe bağlı ve yalnızca `https`'tir (D15).
64	
65	```sh
66	curl -sS -X POST "$BASE/api/campaigns" -H 'Content-Type: application/json' \
67	  -H "Idempotency-Key: $(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')" \
68	  --data-binary '{"brief": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'"'"'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."}'
69	```
70	
71	Yanıt `201`, `Location: /api/campaigns/<id>`, `ETag: "1"` ve kampanya ayrıntısı (aşağıda). Brief hataları: `BRIEF_EMPTY`, `BRIEF_TOO_SHORT`, `BRIEF_TOO_LONG` (`params.min`/`max` ve `length`).
72	
73	### `GET /api/campaigns?limit=20&cursor=...`
74	
75	Kampanyalar, yeniden eskiye. `next_cursor` boş değilse sonraki sayfa için `cursor` olarak gönderilir.
76	
77	```json
78	{ "items": [{ "id": "…", "brief_excerpt": "…", "status": "draft", "channels": ["sms", "email"], "version": 1,
79	              "created_at": "…", "updated_at": "…" }], "next_cursor": "" }
80	```
81	
82	### `GET /api/campaigns/{id}`
83	
84	Kampanya ayrıntısı; `ETag` güncel sürümdür.
85	
86	```json
87	{
88	  "id": "…", "brief": "…", "channels": ["sms", "email"], "cta_url": null, "status": "draft", "version": 2,
89	  "send_started_at": null, "completed_at": null, "created_at": "…", "updated_at": "…",
90	  "generation": { "in_progress": false },
91	  "segment": {
92	    "id": "…", "seq": 1, "source": "llm",
93	    "llm": { "attempts": 1, "provider": "mock", "model": "claude-opus-5-5", "served_model": "claude-opus-5-5", "fallback_used": false },
94	    "rule": { "schema_version": "segment.v1", "status": "ok", "reason": "", "unmapped": [], "channel_hint": "none",
95	              "conditions": [{ "field": "city", "op": "in", "values": ["istanbul"] },
96	                             { "field": "cart_add_count", "op": "gte", "value": 1, "window_days": 30 },
97	                             { "field": "purchase_count", "op": "eq", "value": 0, "window_days": 30 }] },
98	    "counts": { "as_of": "…", "total_users": 5000, "matched": 291,
99	                "sms": { "reachable": 192, "excluded": { "no_consent": 90, "invalid_contact": 8, "duplicate_address": 1 } },
100	                "email": { "reachable": 215, "excluded": { "no_consent": 68, "invalid_contact": 7, "duplicate_address": 1 } } },
101	    "warnings": [],
102	    "created_at": "…"
103	  }
104	}
105	```
106	
107	Her kanalda `matched = reachable + no_consent + invalid_contact + duplicate_address` (R4a).
108	
109	### `PATCH /api/campaigns/{id}`
110	
111	Brief, kanal seti ya da CTA bağlantısı (`If-Match` gerekli). Verilmeyen alan değişmez; boş `cta_url` bağlantıyı siler. Sürüm artar; onaylı kampanya taslağa döner (D8).
112	
113	```sh
114	curl -sS -X PATCH "$BASE/api/campaigns/$ID" -H 'Content-Type: application/json' \
115	  -H "Idempotency-Key: $(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')" -H 'If-Match: "1"' \
116	  --data-binary '{"channels": ["sms"]}'
117	```
118	
119	Kampanyanın içeriği varsa ayrıntıda `content` (üç metin şablonu, `warnings`, en kötü durum uzunlukları `lengths`, `digest`, LLM ürettiyse `llm`) ve kitlesi varsa `content_env` (SMS altbilgisi, değişkenler ve geri dönüş metinleri, kanal bazında kitlenin en uzun değerleri) bulunur. Düzenleyici sayaçları `content_env` ile sunucuyla aynı biçimde hesaplar. Uyarılar her okumada güncel brief'e ve kampanya bağlantısına göre yeniden hesaplanır.
120	
121	Taslakta ayrıntı `readiness` taşır: kampanya şu an onaylanabilir mi (R13a, D8). Kitle güncel veriyle yeniden sayılır, içerik güncel en uzun değerlerle yeniden ölçülür.
122	
123	```json
124	"readiness": {
125	  "ready": true,
126	  "blockers": [],
127	  "warnings": [{ "id": "PERCENT_NOT_IN_BRIEF:sms_text:percent:50", "source": "content", "code": "PERCENT_NOT_IN_BRIEF",
128	                 "params": { "field": "sms_text", "value": "%50" } }]
129	}
130	```
131	
132	- `blockers[].code`: `GENERATION_IN_PROGRESS`, `SEGMENT_REQUIRED`, `CONTENT_REQUIRED`, `AUDIENCE_EMPTY` (açık kanallarda ulaşılabilir kimse yok), `CONTENT_INVALID` (metin güncel kitleyle sınırı aşıyor; `errors[]` yalnızca açık kanalların alanları). Onay aynı kontrolleri yapar ve ilk engelin hatasını döner.
133	- `warnings[]`: kitle (`source: "segment"`: `UNMAPPED_CRITERIA`, `BROAD_AUDIENCE`) ve içerik (`source: "content"`, R12) uyarıları; onayda kimlikleriyle kabul edilir.
134	
135	Onaylanmış kampanyada (gönderim başladıktan ve bittikten sonra da) `approval` onay kaydıdır (R13e): `approved_at`, `approved_by` (`demo-operator`), onaylanan `channels`, dondurulmuş `sms_footer`, `accepted_warnings` (kabul anındaki hâlleriyle) ve `note`. Kampanya düzenlenip taslağa dönünce `approval` boşalır.
136	
137	`segment.llm` yalnızca LLM'in ürettiği sürümlerde vardır: `attempts` onarımlar ve retry'lar dahil çağrı sayısı, `served_model` yanıtı veren model (sunucu tarafı yedek model devreye girdiyse onun adı, `fallback_used: true`). `generation.in_progress`, kampanya için bir LLM üretiminin kirası sürüyorsa `true`'dur (R33d).
138	
139	### `POST /api/campaigns/{id}/segment`
140	
141	Brief'ten kitle kuralını LLM üretir (R2; `If-Match` gerekli, gövde `{}`). Akış (D20):
142	
143	1. Kampanya başına üretim kirası alınır (120 sn): sürüm eskiyse 409 `VERSION_CONFLICT`, başka bir üretim sürüyorsa 409 `GENERATION_IN_PROGRESS`; bu durumlarda LLM hiç çağrılmaz.
144	2. LLM'e yalnızca brief (JSON zarfı içinde), `segment.v1` şeması ve izinli değerler gider; alıcı verisi gitmez (R30d).
145	3. Çıktı elle düzenlemeyle aynı doğrulayıcıdan geçer. Geçersizse hatalar JSON yollarıyla modele geri verilir (en fazla 2 onarım); 429, 529, 5xx ve bağlantı hatalarında `retry-after`'a uyarak en fazla 2 retry; adım başına en fazla 5 çağrı (D6).
146	4. Geçerli kural, sürüm ve kira koşuluyla tek bir CAS'la yeni segment sürümü olur; yanıt `200` ve güncel ayrıntıdır (`ETag` bir artar). Üretim sürerken kampanya düzenlendiyse sonuç atılır ve 409 `VERSION_CONFLICT` döner (D13).
147	
148	```sh
149	curl -sS -X POST "$BASE/api/campaigns/$ID/segment" -H 'Content-Type: application/json' \
150	  -H "Idempotency-Key: $(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')" -H 'If-Match: "1"' --data-binary '{}'
151	```
152	
153	Hatalarda kampanya değişmez ve kira bırakılır:
154	
155	| Durum | Yanıt |
156	|---|---|
157	| Brief bir kurala çevrilemiyor (R2d) | 422 `SEGMENT_UNINTERPRETABLE`, `params.reason` modelin kısa açıklaması, `params.unmapped` |
158	| Onarımlardan sonra da geçersiz çıktı (R25c) | 422 `LLM_OUTPUT_INVALID`, `params.attempts`, `errors[]` son denemenin hataları |
159	| Model reddetti | 422 `LLM_REFUSED`, `params.category` |
160	| Geçici hatalar sürdü | 503 `LLM_UNAVAILABLE` |
161	| Çağrı (30 sn) ya da adım (100 sn) süresi doldu | 504 `LLM_TIMEOUT` |
162	| İstek reddedildi (400, 403, 404) ya da anahtar geçersiz (401) | 502 `LLM_REQUEST_REJECTED`, `LLM_AUTH_FAILED`; retry yok, mock'a geçilmez |
163	
164	Örnek: model şehir değerine SQL koyarsa değer yalnızca veridir; doğrulayıcı onu reddeder, SQL'e hiç ulaşmaz (R30a). Mock'ta `[mock:sql_injection]` yönergesiyle:
165	
166	```json
167	{ "error": { "code": "LLM_OUTPUT_INVALID", "message": "the model produced no valid output", "params": { "attempts": 3 },
168	  "errors": [{ "path": "/conditions/0/values/0", "code": "UNKNOWN_CITY", "params": { "value": "İstanbul'; DROP TABLE users;--" } }] } }
169	```
170	
171	Ham model çıktısı yanıtta yoktur; denetim için `llm_calls.raw_output`'ta veri olarak saklanır (R32).
172	
173	**Mock senaryoları (R29d):** Anahtar yokken yanıtları mock-llm verir. Brief'e eklenen `[mock:<senaryo>]` yönergesi, ya da varsayılan olarak `MOCK_LLM_SCENARIO`, mock'un davranışını seçer: `ok`, `invalid_json`, `invalid_json_once`, `markdown_fence`, `extra_text`, `empty`, `schema_violation`, `empty_rule`, `sql_injection`, `sql_injection_once`, `max_tokens`, `refusal`, `fallback`, `rate_limited`, `rate_limited_once`, `rate_limited_long`, `overloaded`, `server_error`, `flaky`, `slow`, `uninterpretable`. `_once` senaryoları her üretimin ilk çağrısını bozar; onarımı ya da retry'ı her seferinde canlı gösterir. `rate_limited_long` iki dakikalık `retry-after` verir: adım beklemeden 503 `LLM_UNAVAILABLE` ile biter. İçerik ve akış senaryoları `POST /content` bölümünde. Bilinmeyen senaryo 502 `LLM_REQUEST_REJECTED` olarak döner.
174	
175	### `PUT /api/campaigns/{id}/segment`
176	
177	Elle yazılan ya da düzeltilen kural (R5c, Y7; `If-Match` gerekli). LLM çıktısıyla aynı doğrulayıcıdan geçer; sonuç yeni ve değişmez bir segment sürümüdür, sayılar yeniden hesaplanır.
178	
179	```json
180	{ "conditions": [
181	    { "field": "city", "op": "in", "values": ["İstanbul"] },
182	    { "field": "cart_add_count", "op": "gte", "value": 1, "window_days": 30 },
183	    { "field": "purchase_count", "op": "eq", "value": 0, "window_days": 30 } ],
184	  "unmapped": [], "channel_hint": "none" }
185	```
186	
187	- Alanlar: `city` (`in`, `not_in`; değerler şehir kodu ya da adı, Türkçe büyük/küçük harf farkı önemsiz), `language` (`in`; `tr`, `en`), `cart_add_count` ve `purchase_count` (`gte`, `lte`, `eq`; `value` 0–1.000; `window_days` 1–365, şimdiden geriye 24 saatlik günler).
188	- Sınırlar: en fazla 20 koşul, her alan bir kez; koşulsuz kural ve `gte 0` gibi her zaman doğru koşul reddedilir (R3d).
189	- Hata: 422 `SEGMENT_INVALID`, `errors[]` alan yollarıyla.
190	
191	### `POST /api/campaigns/{id}/content`
192	
193	SMS metnini, e-posta konusunu ve gövdesini LLM üretir; yanıt akar (R7; `If-Match` gerekli, gövde `{}`). Tarayıcı yanıtı `fetch` ile okur; EventSource kullanılmaz, çünkü kendiliğinden yeniden bağlanması ücretli bir çağrıyı yeniden başlatırdı. Bu yüzden akışta `retry:` satırı yoktur (D7, D23).
194	
195	- **Akıştan önce** reddedilen istekler normal JSON hata zarfıyla ve HTTP durumuyla döner: sürüm eski 409 `VERSION_CONFLICT`, başka bir üretim sürüyor 409 `GENERATION_IN_PROGRESS`, kitle yok 409 `SEGMENT_REQUIRED`. Bu durumlarda LLM çağrılmaz.
196	- **Akış başlayınca** yanıt `200`, `Content-Type: text/event-stream`, `X-Accel-Buffering: no`. Olaylar:
197	
198	| Olay | Veri | Anlamı |
199	|---|---|---|
200	| `started` | `{campaign_id}` | Kira alındı; hemen gelir |
201	| `attempt` | `{n, kind, wait_ms}` | `n`. çağrı başlıyor (`initial`, `retry`, `repair`); `n > 1` önceki taslağın atıldığını söyler |
202	| `field_delta` | `{n, field, text}` | `field` (`sms_text`, `email_subject`, `email_body`) alanına eklenen metin; `n`'i eski olan parça yok sayılır |
203	| `fallback` | `{n, served_model}` | Reddeden modelin yerine yedek model devam ediyor; taslak silinmez |
204	| `draft_discarded` | `{n, reason, errors[]}` | Ekrandaki taslak kaydedilmeyecek: geçersiz, kesik, akış hatası ya da zaman aşımı. Ham çıktı yok: alan yolu, kod ve parametreler; ayrıştırıcının serbest metinli açıklaması (`detail`) gönderilmez, `llm_calls`'ta kalır |
205	| `result` | kampanya ayrıntısı | Doğrulanmış içerik yeni sürüm olarak kaydedildi (`version` bir arttı) |
206	| `error` | hata zarfının `error` alanı | Üretim bitti, hiçbir şey kaydedilmedi (R7d) |
207	
208	Sıra: `started`, sonra her çağrı için `attempt`, `field_delta`'lar ve gerekirse `fallback` ile `draft_discarded`; en sonda tam olarak bir `result` ya da `error`. 15 sn'de bir `: ping`. Akış son olay gelmeden koparsa arayüz `NETWORK` gösterir. "Tekrar dene" önce kampanyayı yeniden okur; sürüm çakışmasında ya da kopan akışın sonucu kaydedilmiş çıkarsa yeni üretim başlatmaz, yoksa okunan sürümle yeniden üretir. Sunucu kapanırken süren akış `error` `UNAVAILABLE` ile biter; istemci yeniden deneyebilir. İstemci giderse model çağrısı iptal edilir, deneme `canceled` olarak kaydedilir, kira bırakılır (R26e, Y13).
209	
210	```sh
211	curl -sS -N -X POST "$BASE/api/campaigns/$ID/content" -H 'Content-Type: application/json' \
212	  -H "Idempotency-Key: $(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')" -H 'If-Match: "3"' --data-binary '{}'
213	```
214	
215	- **Doğrulama** (akış bitince; geçemeyen çıktı onarıma gider, R8c): şema; değişkenler yalnızca `{{first_name}}`, `{{last_name}}`, `{{city}}` (`{{ first_name }}` kabul edilir ve kanonik yazılır); sınırlar en kötü durumda: her değişken kitledeki en uzun değeriyle ya da daha uzunsa geri dönüş metniyle, SMS'e altbilgi de dahil (Y4, Y25). SMS ≤ 160, konu 1–80, gövde 1–5.000; gövde yazıldığı hâliyle de 5.000'e sığmalı. Boşluk kuralı render sonrası için de geçerlidir: yalnızca soyadından oluşan bir metin, soyadı olmayan alıcıya boş gideceği için `SMS_EMPTY`, `SUBJECT_EMPTY` ya da `BODY_EMPTY` alır. Ölçüm, saklanacak metin üzerinde yapılır (NFC, kenarları kırpılmış, konu tek satır); arayüzün sayaçları da aynı ölçümü yapar (ortak test vektörleri).
216	- **Zaman aşımları** (R26a): ilk bayt 20 sn; ilk metin parçasından sonra iki bayt arası 15 sn (düşünme sessiz geçebilir, `ping` de etkinlik sayılır); çağrı başına toplam 90 sn; adım 100 sn.
217	- **İçerik ve akış senaryoları** (mock): `wrong_discount` brief'teki indirim yerine %50 yazar (uyarılar `PERCENT_NOT_IN_BRIEF` ve `OFFER_MISSING`); `invented_link` gövdeye uydurma bir bağlantı ekler (`URL_NOT_IN_BRIEF`); `sms_too_long`, `sms_too_long_once` (onarım), `unknown_variable`; `stream_error`, `stream_error_once` (akış ortası hata, taslak atılır), `cut` (bağlantı `message_stop`'tan önce kopar), `slow_stream` (ilk bayt gecikir), `slow_thinking` (sessiz düşünme), `stall` (metin akarken susar), `ping_gap` (metin arasında yalnız `ping`). Akış senaryoları yalnızca akışlı çağrıyı etkiler; kitle adımı normal yanıt alır.
218	
219	### `PUT /api/campaigns/{id}/content`
220	
221	Elle yazılan ya da düzenlenen metinler (R11; `If-Match` gerekli). Üç alan da her zaman gönderilir. LLM çıktısıyla aynı kontrollerden geçer; geçersizse 422 `CONTENT_INVALID` ve alan hataları (`SMS_TOO_LONG` gibi). Sonuç yeni ve değişmez bir içerik sürümüdür; LLM'in ilk sürümü saklı kalır. İçerik için kitle gerekir (409 `SEGMENT_REQUIRED`).
222	
223	```json
224	{ "sms_text": "{{first_name}}, sepetin %30 indirimle seni bekliyor.",
225	  "email_subject": "{{first_name}}, sepetinde %30 indirim var",
226	  "email_body": "Merhaba {{first_name}},\n\nSepetin seni bekliyor." }
227	```
228	
229	### `GET /api/campaigns/{id}/preview?user_id=`
230	
231	Gidecek metin (R10f). `worst_case` kitledeki en uzun değerlerle render edilmiş hâldir; `recipients` seçilebilecek ilk 20 alıcıdır (yalnızca ad ve soyad, adres yok); `user_id` verilirse `recipient` o kişiye gidecek metindir. SMS altbilgiyle, e-posta gövdesi kampanya bağlantısı ve abonelikten çıkma satırıyla birlikte gösterilir; `body_length` bu iki sistem satırını saymaz (R9e). Render tek geçişlidir; boş ya da süslü parantez içeren değer değişkenin geri dönüş metnini alır, böylece bir değer yanındaki parantezle de `{{` oluşturamaz (R10c, d, g). İçerik yoksa 409 `CONTENT_REQUIRED`; alıcı kitlede değilse 404.
232	
233	```json
234	{ "worst_case": { "sms": "Ayşe Gülşen Şükriye Çağla Öykü Işıl Ecem, sepetindeki ürünler…", "sms_length": 119,
235	                  "email_subject": "…", "email_body": "…\n\nBu e-postaları almak istemiyorsanız aboneliğinizden çıkabilirsiniz: http://127.0.0.1:8088/abonelik-iptal/…",
236	                  "subject_length": 67, "body_length": 214 },
237	  "recipient": null,
238	  "recipients": [{ "id": 1, "first_name": "Selin", "last_name": "Aksoy" }] }
239	```
240	
241	### İçerik uyarıları (R12, R9e)
242	
243	Uyarılar kaydı engellemez; onaydan önce açıkça kabul edilir (R12c, M4). Her uyarının `id`'si kararlıdır (`kod:alan:tür:değer`, örneğin `PERCENT_NOT_IN_BRIEF:sms_text:percent:50`; 64 kod noktasından uzun bir değer kısaltılıp özetiyle tamamlanır, D22), `params.field` ya da `params.channel` ve `params.value` taşır. Bir olgu brief'te aynı değerle geçiyorsa uyarı verilmez; kampanya bağlantısı (`cta_url`) brief'te verilmiş sayılır (D15).
244	
245	| Kod | Anlamı |
246	|---|---|
247	| `PERCENT_NOT_IN_BRIEF` | Brief'te olmayan yüzde. `%30`, `% 30`, `30%`, `30 %` ve `yüzde 30` aynı değerdir; Türkçe ekler (`%30'a`) ve ondalık virgül (`%7,5` = `7.5%`) tanınır. Yazıyla sayılar ("yüzde otuz") tanınmaz |
248	| `AMOUNT_NOT_IN_BRIEF` | Brief'te olmayan tutar (`100 TL`, `₺100`, `100 lira` aynı; binlik nokta tanınır) |
249	| `URL_NOT_IN_BRIEF` | Brief'te olmayan bağlantı (`https://`, `www.` ya da çıplak alan adı) |
250	| `COUPON_NOT_IN_BRIEF` | Brief'te olmayan kupon kodu (`Kupon: YAZ30`, ya da harf ve rakam karışık, küçük harfsiz bir kod) |
251	| `DATE_NOT_IN_BRIEF` | Brief'te olmayan tarih (`31 Aralık`, `31.12`, `31/12/2026` aynı) |
252	| `DEADLINE_NOT_IN_BRIEF` | Brief'te olmayan son gün ifadesi (`son 3 gün`, `Son üç gün`, `bu hafta sonuna kadar`, `sadece bugün`, `yarına kadar`…) |
253	| `OFFER_MISSING` | Brief'teki teklif (yüzde ya da tutar) açık bir kanalın metninde yok (`params.channel`) |
254	| `UNSUBSCRIBE_TEXT` | Gövdede modelin yazdığı bir abonelikten çıkma ifadesi; gerçek satırı sistem ekler |
255	
256	### `POST /api/campaigns/{id}/approve`
257	
258	Taslağı gönderime hazır olarak kilitler (R13; `If-Match` gerekli). Gövde: kabul edilen uyarı kimlikleri ve gerekçe.
259	
260	```sh
261	curl -sS -X POST "$BASE/api/campaigns/$ID/approve" -H 'Content-Type: application/json' \
262	  -H "Idempotency-Key: $(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')" -H 'If-Match: "5"' \
263	  --data-binary '{"acks": ["PERCENT_NOT_IN_BRIEF:sms_text:percent:50"], "note": "Yüzde elle düzeltilecek, şimdilik kabul"}'
264	```
265	
266	- `readiness`'teki her uyarı `acks`'te olmalı; eksikse 422 `WARNINGS_NOT_ACCEPTED` (`params.missing`). Uyarı varken `note` boşsa 422 `APPROVAL_NOTE_REQUIRED`. Uyarı yoksa ikisi de boş gönderilebilir (`{}`).
267	- `note` NFC'den sonra en fazla 500 kod noktasıdır; aşarsa 422 `VALIDATION_FAILED` (`errors[]`: `/note`, `OUT_OF_RANGE`). `acks` en fazla 500 kimlik alır.
268	- Engeller: 409 `GENERATION_IN_PROGRESS`, `SEGMENT_REQUIRED`, `CONTENT_REQUIRED`, `AUDIENCE_EMPTY`; 422 `CONTENT_INVALID` (alan hatalarıyla). Taslak olmayan kampanya 409 `INVALID_TRANSITION`, eski sürüm 409 `VERSION_CONFLICT`.
269	- Onay; kitle ve içerik sürümlerini, kanalları, o anki SMS altbilgisini, onaylananın özetini (`approved_digest`), kabul edilen uyarıları ve gerekçeyi kaydeder. Sürüm artmaz (`ETag` aynı kalır). Sonraki her düzenleme onayı kaldırır ve kampanyayı taslağa döndürür (R13b).
270	- Yanıt `200` ve kampanya ayrıntısı (`status: "approved"`, `approval` dolu). Aynı anahtar ve gövdeyle tekrar aynı yanıtı verir.
271	
272	### `POST /api/campaigns/{id}/send`
273	
274	Onaylı kampanyanın gönderimini başlatır (R14a; `If-Match` gerekli, gövde `{}`). Kampanya `sending` olur ve onaylanan her kanalın ulaşılabilir kitlesi o anki veriyle dondurulur (Y5); aynı adrese tek mesaj gider (Y8). Mesaj satırlarını worker hemen ardından bu listeden oluşturur. Arada izni kalkan kişi gönderilmeden önce `skipped` (`no_consent`) olur (R6c). Gönderim geri alınamaz.
275	
276	```json
277	{ "id": "…", "status": "sending", "version": 5, "send_started_at": "…", "queued": { "sms": 192, "email": 215 } }
278	```
279	
280	- Yanıt `202`; `queued` kanal başına dondurulan kişi, yani oluşacak mesaj sayısıdır. Yanıt küçüktür ve kitleyle büyümez: bütün seed'e (5.000 kişi, 7.035 mesaj) gönder birkaç milisaniye sürer. R14a'nın 500 ms sınırını hem `make test` hem api-smoke ölçer (D24). Arayüz ardından kampanyayı okur. Aynı anahtar ve gövdeyle tekrar aynı yanıtı verir; başka bir anahtarla ikinci gönder 409 `INVALID_TRANSITION` alır.
281	- Onaydan sonra herkesin izni kalktıysa hiçbir mesaj kuyruğa alınmaz: 409 `AUDIENCE_EMPTY`, kampanya onaylı kalır (R4e).
282	- Onaysız kampanya 409 `INVALID_TRANSITION`; eski sürüm 409 `VERSION_CONFLICT`; üretim sürerken 409 `GENERATION_IN_PROGRESS`.
283	- Mesajları worker gönderir: kanal başına saniyede en fazla `send_rate_per_second` istek, tekrar denemeler dahil (D2, D4). İzni gönderim sırasında kalkan alıcı atlanır (R6c).
284	
285	### `GET /api/campaigns/{id}/stats`
286	
287	Gönderim durumunun anlık görüntüsü (R21a). Bütün sayılar tek sorgudan gelir, toplamlar tutarlıdır (R20c). Taslakta sayılar sıfırdır.
288	
289	```json
290	{ "seq": 0, "campaign_id": "…", "status": "sending", "version": 5, "expanding": false,
291	  "totals": { "total": 407, "pending": 120, "in_flight": 64, "retry": 6, "sent": 210, "failed": 1, "skipped": 6 },
292	  "channels": {
293	    "sms": { "total": 192, "pending": 60, "in_flight": 32, "retry": 3, "sent": 94, "failed": 0, "skipped": 3,
294	             "sent_per_s": 81.4, "requests_per_s": 89.8, "attempts": 104, "throttled": 3 },
295	    "email": { "…": "…" } },
296	  "failure_reasons": { "rejected": 1 }, "skip_reasons": { "no_consent": 6 },
297	  "progress": 0.533, "as_of": "…" }
298	```
299	
300	- `channels.<kanal>`: durum sayaçları, `sent_per_s` (son 5 sn'de kabul edilen / 5), `requests_per_s` (sağlayıcıya giden istekler, tekrarlar dahil; son 5 sn'lik pencere, kayıt yanıtla yazıldığı için 1 sn geriden), `attempts` (toplam istek) ve `throttled` (429 yanıtı alan istek). Hız sınırının saydığı `requests_per_s`'tir (D24).
301	- `failure_reasons`: `rejected` (400/422), `exhausted` (denemeler ya da süre bitti), `outcome_unknown` (belirsiz ve sağlayıcıdan sonuç alınamadı), `render_limit` (kişiselleştirme sınırı aştı), `payload_mismatch`. `skip_reasons`: `no_consent`, `invalid_contact`.
302	- `expanding`: kampanya `sending` ama worker mesajları henüz oluşturmadı. O kısa anda sayılar sıfırdır, arayüz "Mesajlar kuyruğa alınıyor…" der.
303	- `progress` = (gönderildi + başarısız + atlandı) / toplam. Bütün mesajlar bitince durum `completed`, başarısız varsa `completed_with_failures` olur.
304	
305	### `GET /api/campaigns/{id}/events`
306	
307	SSE akışı (R21b, D7). Bağlanınca güncel anlık görüntü hemen gelir, sonra yalnızca değiştiğinde; olay gövdesi `/stats` ile aynıdır. Sunucu 500 ms'de bir okur; 15 sn'de bir `: ping` gönderir; `retry: 1000` ile tarayıcıya yeniden bağlanma süresini bildirir. Kampanya yoksa akış başlamadan JSON 404 döner.
308	
309	```text
310	retry: 1000
311	
312	id: 1
313	event: snapshot
314	data: {"seq":1,"campaign_id":"…","status":"draft",…}
315	
316	: ping
317	```
318	
319	## Hata kodları
320	
321	| Kod | HTTP | Anlamı |
322	|---|---|---|
323	| `HOST_NOT_ALLOWED` | 403 | İstek izin listesinde olmayan bir adla geldi (DNS rebinding) |
324	| `ORIGIN_NOT_ALLOWED` | 403 | Veri değiştiren istek başka bir origin'den geldi |
325	| `UNSUPPORTED_MEDIA_TYPE` | 415 | Gövde JSON değil |
326	| `IDEMPOTENCY_KEY_REQUIRED` | 400 | `Idempotency-Key` yok |
327	| `IDEMPOTENCY_KEY_INVALID` | 400 | `Idempotency-Key` biçimi yanlış |
328	| `IDEMPOTENCY_KEY_REUSED` | 422 | Aynı anahtar farklı bir istekle kullanıldı |
329	| `INVALID_JSON` | 400 | Gövde tek ve geçerli bir JSON değeri değil |
330	| `BODY_TOO_LARGE` | 413 | Gövde 64 KiB'tan büyük |
331	| `IF_MATCH_REQUIRED` | 428 | Düzenleme `If-Match` taşımıyor |
332	| `IF_MATCH_INVALID` | 400 | `If-Match` biçimi yanlış |
333	| `VALIDATION_FAILED` | 422 | Gövde şemaya uymuyor |
334	| `NOT_FOUND` | 404 | Yol ya da kampanya yok |
335	| `METHOD_NOT_ALLOWED` | 405 | Yol var, yöntem yok (`Allow` başlığıyla) |
336	| `INTERNAL` | 500 | Beklenmeyen hata; ayrıntı yalnızca logda |
337	| `UNAVAILABLE` | 503 | Veritabanına ulaşılamıyor |
338	| `BRIEF_EMPTY` | 422 | Brief boş ya da yalnız boşluk |
339	| `BRIEF_TOO_SHORT` | 422 | Brief 10 karakterden kısa |
340	| `BRIEF_TOO_LONG` | 422 | Brief 2.000 karakterden uzun |
341	| `CHANNELS_INVALID` | 422 | Kanal seti boş ya da tanınmayan kanal |
342	| `CTA_URL_INVALID` | 422 | Bağlantı `https` adresi değil |
343	| `SEGMENT_INVALID` | 422 | Kural doğrulamadan geçmedi (`errors[]`) |
344	| `VERSION_CONFLICT` | 409 | Kampanya istemcinin gördüğü sürümden sonra değişti |
345	| `INVALID_TRANSITION` | 409 | Eylem kampanyanın durumunda yapılamaz |
346	| `SEGMENT_UNINTERPRETABLE` | 422 | Brief bir kitle kuralına çevrilemedi; `params.reason` modelin kısa açıklaması |
347	| `GENERATION_IN_PROGRESS` | 409 | Kampanya için bir LLM üretimi zaten sürüyor |
348	| `LLM_OUTPUT_INVALID` | 422 | Model onarımlardan sonra da geçerli çıktı üretmedi; `params.attempts`, `errors[]` son denemenin hataları |
349	| `LLM_REFUSED` | 422 | Model isteği reddetti; `params.category` |
350	| `LLM_UNAVAILABLE` | 503 | LLM API'si geçici hatalarla yanıt vermedi (429, 529, 5xx, bağlantı) |
351	| `LLM_TIMEOUT` | 504 | Çağrının ya da adımın süresi doldu |
352	| `LLM_REQUEST_REJECTED` | 502 | LLM API'si isteği reddetti (400, 403, 404); yeniden denenmez |
353	| `LLM_AUTH_FAILED` | 502 | LLM API anahtarı geçersiz (401); yeniden denenmez |
354	| `CONTENT_INVALID` | 422 | İçerik doğrulamadan geçmedi (`errors[]`) |
355	| `SEGMENT_REQUIRED` | 409 | İçerik üretmek için önce kitle gerekir |
356	| `CONTENT_REQUIRED` | 409 | Önizleme için önce içerik gerekir |
357	| `AUDIENCE_EMPTY` | 409 | Ulaşılabilir kitle yok: onay ve gönder reddedilir; gönderde hiçbir mesaj kuyruğa alınmaz, kampanya onaylı kalır (R4e) |
358	| `WARNINGS_NOT_ACCEPTED` | 422 | Onayda kabul edilmemiş uyarılar var; `params.missing` eksik uyarı kimlikleri (R12c, R13g) |
359	| `APPROVAL_NOTE_REQUIRED` | 422 | Uyarı varken onay gerekçesi (`note`) boş (R13g) |
360	
361	### Alan kodları (`errors[].code`)
362	
363	| Kod | Anlamı |
364	|---|---|
365	| `TOO_LARGE` | Belge çok büyük |
366	| `INVALID_UTF8` | Geçersiz UTF-8 |
367	| `INVALID_JSON` | Okunamayan JSON |
368	| `DUPLICATE_KEY` | Aynı anahtar iki kez |
369	| `TOO_DEEP` | Çok iç içe |
370	| `MISSING_FIELD` | Zorunlu alan eksik |
371	| `UNKNOWN_FIELD` | Tanınmayan alan |
372	| `WRONG_TYPE` | Tip yanlış |
373	| `NOT_ALLOWED` | İzin verilmeyen değer |
374	| `OUT_OF_RANGE` | Aralık dışı değer |
375	| `NO_MATCHING_SHAPE` | Koşul tanınan hiçbir biçime uymuyor |
376	| `SCHEMA_VIOLATION` | Şema ihlali |
377	| `SEGMENT_EMPTY` | Koşulsuz kural |
378	| `DUPLICATE_CONDITION` | Aynı alana ikinci koşul |
379	| `CONDITION_ALWAYS_TRUE` | Herkes için doğru koşul |
380	| `CONDITIONS_NOT_ALLOWED` | Yorumlanamayan sonuçta koşul var |
381	| `REASON_MISSING` | Yorumlanamayan sonuçta açıklama yok |
382	| `UNKNOWN_CITY` | Şehir listede yok |
383	| `OUTPUT_TRUNCATED` | Model çıktısı `max_tokens` sınırında kesildi; kısmi çıktı kullanılmaz |
384	| `NUL_CHARACTER` | Metinde U+0000 var; veritabanı saklayamaz, sınırda reddedilir |
385	| `SMS_EMPTY` | SMS metni boş ya da yalnızca soyadından oluşuyor (soyadı olmayan alıcıya boş gider) |
386	| `SMS_TOO_LONG` | SMS en kötü durumda (en uzun değerler ve altbilgiyle) 160 karakteri aşıyor; `params.length`, `params.limit` |
387	| `SUBJECT_EMPTY` | E-posta konusu boş ya da yalnızca soyadından oluşuyor |
388	| `SUBJECT_TOO_LONG` | Konu en kötü durumda 80 karakteri aşıyor |
389	| `BODY_EMPTY` | E-posta gövdesi boş ya da yalnızca soyadından oluşuyor |
390	| `BODY_TOO_LONG` | Gövde en kötü durumda ya da yazıldığı hâliyle 5.000 karakteri aşıyor (sistemin eklediği satırlar hariç) |
391	| `UNKNOWN_VARIABLE` | Beyaz listede olmayan değişken (`params.name`); geçerliler `first_name`, `last_name`, `city` |
392	| `BROKEN_VARIABLE` | Bozuk değişken yazımı (`{{first_name}` gibi) |
393	
````

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/migrations"
}
```

#### Araç sonucu (hata)

```
EISDIR: illegal operation on a directory, read '~/Desktop/case_study_claude/backend/internal/migrations'
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/docs/architecture.md"
}
```

#### Araç sonucu

````
1	# Mimari — Smart Campaign Composer
2	
3	**Belge durumu:** Kabul edildi (Faz 2, 2026-11-28; D0). 2026-11-29'da §10 (teslim garantileri) eklendi. Aynı gün bağımsız tasarım incelemesinin bulgularıyla (B1–B15) §2–§6 ve §10 güncellendi; kayıt DECISIONS.md'nin sonunda. Ardından §2–§5 ve §7 genişletildi: bileşen sınırları, iki sequence diyagramı, ER diyagramıyla kısıt, indeks ve sürüm tabloları, geçiş tabloları, güvenlik sınırları ve secret'lar. Faz 3'te §2, §4.2 ve §7.4 uygulamadaki ölçümlerle düzeltildi (D16, D17).
4	
5	- Kararların gerekçesi ve alternatifleri: [DECISIONS.md](../DECISIONS.md) (D0–D18).
6	- Gereksinimler: [requirements.md](requirements.md) (R1–R61, Y1–Y25).
7	
8	## 1. Özet
9	
10	İki seçenek değerlendirildi:
11	
12	- **A — Postgres merkezli:** Veri, kuyruk, hız sınırı durumu ve koordinasyon tek kalıcı depoda.
13	- **B — Postgres + Redis:** Kuyruk, hız sınırı ve canlı bildirim Redis'te.
14	
15	Seçilen: **A** (D0). API ve worker aynı Go binary'sinden ayrı konteynerler olarak çalışır.
16	
17	## 2. Bileşenler
18	
19	Her bileşenin tek bir sorumluluğu ve dar bir sınırı var. Diyagramdaki oklar izin verilen bağlantıların tamamıdır; diyagramda olmayan bir bağlantı ağ, veritabanı rolü ya da yapılandırma düzeyinde kapalıdır. Ağ, rol ve secret ayrıntıları §7'de; gerekçesi D16'da.
20	
21	```mermaid
22	flowchart TB
23	  browser["Tarayıcı<br/>Vue SPA<br/>güvenilmeyen istemci"]
24	  subgraph compose["docker compose projesi"]
25	    subgraph entry["Giriş"]
26	      web["web: nginx<br/>SPA ve /api proxy<br/>iş mantığı ve secret yok"]
27	    end
28	    subgraph app["Uygulama: aynı Go imajı"]
29	      api["api, durumsuz<br/>yaşam döngüsü, LLM,<br/>doğrulama, onay,<br/>gönder, SSE"]
30	      worker["worker, N replika<br/>genişletme, kiralama,<br/>render, hız slotu,<br/>gönderim, finalizer"]
31	    end
32	    subgraph data["Veri"]
33	      pg[("postgres<br/>public ve<br/>mock_provider şemaları")]
34	      seed["migrate-seed<br/>migration ve seed<br/>tek seferlik"]
35	    end
36	    subgraph fakes["Taklit dış servisler"]
37	      mp["mock-provider<br/>idempotent kabul,<br/>hata enjeksiyonu,<br/>inceleme API'si"]
38	      mllm["mock-llm<br/>Messages API taklidi<br/>durumsuz"]
39	    end
40	  end
41	  claude["Claude API<br/>internet"]
42	
43	  browser -->|"HTTP + SSE<br/>yalnızca 127.0.0.1"| web
44	  web -->|"/api<br/>aynı origin"| api
45	  api -->|"uygulama rolü"| pg
46	  worker -->|"uygulama rolü"| pg
47	  seed -->|"migration rolü<br/>DDL"| pg
48	  mp -->|"mock rolü<br/>yalnızca kendi şeması"| pg
49	  worker -->|"HTTP +<br/>Idempotency-Key"| mp
50	  api -->|"key yok ya da<br/>LLM_PROVIDER=mock"| mllm
51	  api -->|"key var<br/>tek internet çıkışı"| claude
52	```
53	
54	| Bileşen | Sorumluluk | Sınır | Ağ ve port |
55	|---|---|---|---|
56	| `web` (nginx + Vue SPA) | Arayüzü sunar; `/api` isteklerini aynı origin'den, SSE'yi tamponlamadan API'ye iletir. | İş mantığı ve secret yok; yalnızca `api`'ye proxy yapar. | `edge` ve `core`; host'a açık tek port, yalnızca `127.0.0.1` (port env ile değişir, R42f) |
57	| `api` (Go, durumsuz) | Kampanya yaşam döngüsünü yönetir: brief, LLM orkestrasyonu, segment doğrulama ve derleme, içerik doğrulama, sürümlü düzenleme, onay, gönder (durum geçişi ve kitle sayımı), canlı durum (SSE). | Sağlayıcıyı çağırmaz, mesaj göndermez. SQL'i yalnızca sabit sorgular ve segment derleyicisi üretir. LLM key'ini gören ve dışarıya istek atan tek servis; çıkışı yalnızca Claude API'ye. | `core` ve `edge` (yalnızca çıkış için); port yayını yok |
58	| `worker` (Go, aynı imaj, N replika) | Gönderi kabul edilen kampanyanın mesaj satırlarını oluşturur (genişletme). Mesajları kiralar; izni yeniden kontrol eder, içeriği toplu render edip saklar; ardından hız slotu alır, sağlayıcıyı çağırır ve sonucu kira token'ıyla korunan bir yazımla kaydeder. Kampanyaları tamamlayan süpürmeyi (finalizer) de yürütür. | LLM'e erişmez, içerik üretmez; yalnızca onaylanan sürümü render eder. Yalnızca yapılandırılmış sağlayıcı adresine gider; ağında internet yok (R14d). | Yalnızca `core` |
59	| `postgres` | Tek kalıcı durum: kullanıcılar, kampanyalar ve sürümleri, mesajlar (aynı zamanda kuyruk), hız sınırı satırları, idempotency kayıtları, LLM kayıtları; ayrı şemada mock-provider kayıtları. | Port yayını yok. Her bileşen kendi rolüyle bağlanır (§7.4). | Yalnızca `core` |
60	| `mock-provider` (Go) | SMS/e-posta sağlayıcısını taklit eder: tohumlu 5xx, 429, kabulden sonra zaman aşımı ve gecikme üretir. Anahtarla tekilleştirir, 30 sn içinde tamamlanmayan rezervasyonu düşürür ve kabulü rezervasyon token'ıyla korunan bir yazımla kaydeder. Kendi hız sınırı ve inceleme API'si var; kayıtları yeniden başlatmada kaybolmaz. | Yalnızca `mock_provider` şemasına erişir; uygulama verisini okuyamaz ve yazamaz. Hata ayarı ve inceleme uçları iç ağda kalır. | Yalnızca `core` |
61	| `mock-llm` (Go) | Anthropic Messages API'nin istek ve SSE biçimini birebir taklit eder; kural tabanlı bir brief yorumlayıcısı içerir. Key yokken aynı Claude istemcisi buna bağlanır. | Durumsuz; veritabanına ve internete erişmez. | Yalnızca `core` |
62	| `migrate-seed` (tek seferlik iş) | Şemayı kurar, deterministik seed'i yükler ve her açılışta zaman damgalarını bugüne kaydırır. api ve worker bunun bitmesini bekler. | DDL yetkisi olan tek bileşen; işi bitince kapanır. | Yalnızca `core` |
63	| Claude API (dış) | Key varsa segment ve içerik üretir. | Yalnızca `api` çağırır; kişisel veri gönderilmez (R30d); testlerde erişilemez (D9). | İnternet |
64	
65	## 3. Çekirdek akış
66	
67	Uçların kesin sözleşmesi (başlıklar, gövdeler, hata kodları, SSE olayları) [api.md](api.md)'de; kararları D19'da.
68	
69	1. **Brief:** `POST /api/campaigns` (`Idempotency-Key` ile) → API doğrular, kampanyayı `draft` olarak kaydeder.
70	2. **Segment:** `POST /api/campaigns/{id}/segment` (`If-Match`) → kampanya başına üretim kirası tek bir koşullu UPDATE'le alınır (sürüm, düzenlenebilir durum, boş kira; 120 sn). API, transaction açık tutmadan LLM'den stream'siz yapılandırılmış çıktı ister (D20). Çıktı şu sırayla işlenir:
71	   - Ham bayt JSON şemaya göre, ardından anlamsal olarak doğrulanır; gerekirse onarılır.
72	   - `status = uninterpretable` ise onarım denenmez, sürüm yazılmaz; arayüz nedeni gösterir (R2d).
73	   - Değerler kanonikleştirilir, kural derlenir.
74	   - Kanal bazında sayılır; yeni segment sürümü, sürüm ve kira token'ıyla tek bir CAS'la yazılır ve kira aynı ifadede bırakılır. Hata ya da "yorumlanamadı" sonucunda yalnızca kira bırakılır.
75	3. **İçerik:** `POST /api/campaigns/{id}/content` (`If-Match`; yanıt SSE, `fetch` ile okunur; D23). Kampanya başına üretim kirası alınır. Kampanyanın kitlesi yoksa kira bırakılır ve akış başlamadan 409 `SEGMENT_REQUIRED` döner. Ardından:
76	   - Kitlenin kanal bazında erişilebilir kişileri içindeki en uzun ad, soyad ve şehir okunur: en kötü durum bunlarla ölçülür (D22, Y4).
77	   - LLM stream ile çağrılır. Zarfta brief, kitle özeti, kanallar, sınırlar, değişkenlerin en uzun değerleri ve SMS altbilgisi var; kişisel veri yok. Akan JSON `jsonx.FieldStream` ile artımlı ayrıştırılır, alan parçaları `field_delta` olayı olarak iletilir.
78	   - Stream bitince doğrulama yapılır: şema, değişkenler, en kötü durumda sınırlar. Geçemeyen taslak `draft_discarded` olayıyla atılır. Ardından onarım ya da retry gelir; kopan akış ve akış ortasındaki hata da retry'a gider. Adım başına toplam en fazla 5 LLM çağrısı (D6).
79	   - Geçerli sonuç, sürüm ve kira token'ıyla CAS'lanarak tek transaction'da yeni bir içerik sürümü olarak yazılır. O anki doğruluk uyarıları da denetim için saklanır. Son olay `result` (güncel kampanya) ya da `error` olur.
80	   - İstemci giderse çağrı iptal edilir, `canceled` kaydı yazılır ve kira bırakılır; içerik yazılmaz (R26e).
81	4. **Düzenleme:** `PUT /api/campaigns/{id}/content` ve `PUT /api/campaigns/{id}/segment` (`If-Match: <kampanya sürümü>`) → aynı doğrulayıcılar → yeni ve değişmez bir sürüm.
82	   - Brief ve kanal seti değişiklikleri de aynı kuralla yapılır.
83	   - Her değişiklik `campaigns.version`'ı artırır; onaylı kampanya `draft`'a döner (D8).
84	   - LLM üretimleri de birer değişikliktir: sonuç yazılırken sürüm yeniden kontrol edilir; arada başka bir değişiklik olduysa sonuç atılır ve 409 döner (D13).
85	   - Önizleme (`GET /api/campaigns/{id}/preview?user_id=`) gönderimdeki render'ı kullanır. En kötü durumu ya da kitleden seçilen bir alıcıyı gösterir; altbilgi, kampanya bağlantısı ve abonelik satırı da eklenir (D15, D22).
86	5. **Onay:** `POST /api/campaigns/{id}/approve` (`If-Match`; gövde `{acks, note}`) → ayrıntıdaki `readiness` onay anında aynı kontrollerle yeniden ölçülür (D8).
87	   - Engeller: süren üretim; kitle ya da içerik yok; açık kanallarda ulaşılabilir kimse yok (R4e); içerik kitlenin güncel en uzun değerleri ve altbilgiyle sınırı aşıyor (Y4).
88	   - Kitle ve içerik uyarıları güncel brief'e göre hesaplanır ve kimlikleriyle kabul edilmiş olmalıdır; uyarı varsa gerekçe zorunludur (R12c, R13g).
89	   - Koşullar sağlanırsa tek CAS: `WHERE version = $v AND status = 'draft'`, süren üretim kirası yok ve sürüm kimlikleri okunanla aynı. Segment ve içerik sürümleri, kanal seti, o anki SMS altbilgisi, özet, kabuller ve gerekçe kilitlenir; `version` artmaz.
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
104	11. **Gözlem:** api ve worker'da `/metrics`, `/healthz`, `/readyz`.
105	
106	**Hazırlık: brief'ten onaya**
107	
108	```mermaid
109	sequenceDiagram
110	  autonumber
111	  actor P as Pazarlamacı
112	  participant W as web (SPA)
113	  participant A as api
114	  participant L as LLM (Claude ya da mock-llm)
115	  participant D as postgres
116	  P->>W: Brief yazar
117	  W->>A: POST /api/campaigns (Idempotency-Key)
118	  A->>A: Brief kontrolü<br/>10–2.000 karakter, NFC
119	  A->>D: draft kampanya ve idempotency kaydı<br/>tek transaction
120	  A-->>W: 201, kampanya ve version
121	  W->>A: POST /segment (If-Match)
122	  A->>L: Brief, şema, izinli değer listeleri<br/>kişisel veri yok
123	  L-->>A: segment.v1 JSON
124	  A->>A: Ham bayt, JSON Schema,<br/>anlamsal kurallar
125	  break status = uninterpretable
126	    A-->>W: Neden metni, sürüm yazılmaz
127	  end
128	  opt Şema ya da kural ihlali
129	    A->>L: Onarım isteği, hata yollarıyla
130	    L-->>A: Düzeltilmiş JSON
131	  end
132	  Note over A,L: Retry ve onarım dahil<br/>adım başına en fazla 5 çağrı
133	  A->>A: Kanonikleştir, derle<br/>parametreli SQL
134	  A->>D: Kanal bazında sayım<br/>segment sürümü, version artar
135	  A-->>W: Türkçe kural metni ve sayılar
136	  W->>A: POST /content (If-Match)
137	  A->>D: Üretim kirası (sürüm eşitse, kitle varsa)<br/>kitledeki en uzun değerler
138	  A-->>W: started (SSE)
139	  A->>L: İçerik isteği, stream<br/>brief, sınırlar, en uzun değerler
140	  loop Metin parçaları
141	    L-->>A: content_block_delta
142	    A-->>W: field_delta (SSE)
143	  end
144	  A->>A: Şema, değişkenler,<br/>en kötü durumda sınırlar
145	  opt Geçersiz taslak, kopan akış ya da akış ortasında hata
146	    A-->>W: draft_discarded
147	    A->>L: Onarım ya da retry, stream
148	  end
149	  A->>D: İçerik sürümü ve uyarılar, version artar<br/>kira bırakılır
150	  A-->>W: result (doğruluk uyarılarıyla)
151	  opt Pazarlamacı düzenler
152	    W->>A: PUT /segment ya da /content (If-Match)
153	    A->>D: Yeni sürüm, version artar
154	    Note over A,D: Eski If-Match ile gelen kayıt 409 alır
155	  end
156	  P->>W: Önizler, uyarıları kabul eder, onaylar
157	  W->>A: POST /approve (If-Match)<br/>acks, note, Idempotency-Key
158	  A->>D: Kitle sayımı ve en uzun<br/>değerlerle render kontrolü
159	  A->>D: CAS draft → approved<br/>sürümler ve kanal seti kilitlenir
160	  A-->>W: 200, onay kaydı (version aynı)
161	```
162	
163	**Gönderim: onaydan sağlayıcıya ve dashboard'a**
164	
165	```mermaid
166	sequenceDiagram
167	  autonumber
168	  participant W as web (SPA)
169	  participant A as api
170	  participant D as postgres
171	  participant K as worker (N replika)
172	  participant S as mock-provider
173	  Note over W: Pazarlamacı Gönder'e basar
174	  W->>A: POST /send (If-Match, Idempotency-Key)
175	  A->>D: CAS approved → sending<br/>kitle listesi dondurulur<br/>idempotency kaydı
176	  alt Ulaşılabilir kimse yok
177	    A->>D: ROLLBACK
178	    A-->>W: 409, erişilebilir kitle yok
179	  else Kitle var
180	    A->>D: COMMIT
181	    A-->>W: 202, kuyruğa alınacak sayılar
182	  end
183	  K->>D: Genişletme (SKIP LOCKED)<br/>INSERT … SELECT mesajlar<br/>expanded_at
184	  par Canlı durum
185	    W->>A: GET /events (EventSource)
186	    loop Her 500 ms
187	      A->>D: Tek toplu sayım sorgusu
188	      A-->>W: Tam anlık görüntü<br/>sıra numaralı, değiştiyse
189	    end
190	  and Dağıtım
191	    loop Her worker döngüsü
192	      K->>D: Kirala (SKIP LOCKED, kira 30 sn)
193	      K->>D: İzin kontrolü<br/>toplu render ve saklama
194	      K->>D: Slot ayırt (GCRA)
195	      Note over K,S: Slot ile HTTP arasında DB işi yok
196	      K->>S: POST mesaj<br/>Idempotency-Key, aynı baytlar
197	      alt Kabul ya da önceki kabulün tekrarı
198	        S-->>K: 200 ve sağlayıcı kimliği
199	        K->>D: sent ve deneme kaydı, kira token'ıyla
200	      else Geçici ya da belirsiz sonuç
201	        S-->>K: 5xx, 429, 409, bağlantı hatası<br/>ya da zaman aşımı
202	        K->>D: retry ve deneme kaydı<br/>next_attempt_at = app_now() + max(backoff, Retry-After)
203	      else Kalıcı hata
204	        S-->>K: 400 ya da 422
205	        K->>D: failed ve deneme kaydı<br/>rejected ya da payload_mismatch
206	      end
207	      opt Denemeler bitti ve en az biri belirsizdi
208	        K->>S: Anahtar sorgusu
209	        S-->>K: Kabul edildi, kayıt yok<br/>ya da işleniyor
210	        K->>D: sent, failed(exhausted)<br/>ya da failed(outcome_unknown)
211	      end
212	    end
213	  and Tamamlama
214	    loop Finalizer, her saniye
215	      K->>D: Bitmemiş mesajı kalmayan<br/>kampanyayı CAS ile tamamla
216	    end
217	  end
218	```
219	
220	## 4. Veri modeli taslağı
221	
222	Bu bir taslaktır; ad ve tipler kod fazında migration'larla kesinleşir. Kimlikler `uuid` (seed tablolarında `bigint`), zaman damgaları `timestamptz`. Zamana bağlı her yazım ve karşılaştırma `app_now()` ile yapılır (D9).
223	
224	### 4.1 İlişkiler
225	
226	Diyagram `public` şemasındaki tabloları ve anahtar alanları gösterir; alanların tamamı 4.2'de.
227	
228	```mermaid
229	erDiagram
230	  cities ||--o{ users : "şehir"
231	  users ||--o{ user_events : "olay"
232	  users ||--o{ messages : "alıcı"
233	  campaigns ||--o{ segment_versions : "segment sürümü"
234	  campaigns ||--o{ content_versions : "içerik sürümü"
235	  campaigns ||--o{ messages : "mesaj"
236	  campaigns ||--o{ llm_calls : "LLM kaydı"
237	  campaigns ||--o{ send_audiences : "dondurulan kitle"
238	  messages ||--o{ send_attempts : "deneme"
239	  campaigns {
240	    uuid id PK
241	    text status
242	    int version "her değişiklikte artar"
243	    uuid segment_version_id FK "güncel"
244	    uuid content_version_id FK "güncel"
245	    int approved_version "onaylanan sürüm"
246	    text approved_digest
247	    uuid gen_lease_token "üretim kirası"
248	  }
249	  segment_versions {
250	    uuid id PK
251	    uuid campaign_id FK
252	    int seq "kampanya içinde sıra"
253	    jsonb rule "segment.v1"
254	    text source "llm ya da human"
255	  }
256	  content_versions {
257	    uuid id PK
258	    uuid campaign_id FK
259	    int seq "kampanya içinde sıra"
260	    text sms_text
261	    text email_subject
262	    text email_body
263	    text digest
264	  }
265	  messages {
266	    uuid id PK "UUIDv5, Idempotency-Key"
267	    uuid campaign_id FK
268	    bigint user_id FK
269	    text channel
270	    text address_norm
271	    text status
272	    timestamptz next_attempt_at
273	    uuid lease_token "kira token'ı"
274	    smallint attempts
275	    smallint crash_count
276	  }
277	  users {
278	    bigint id PK
279	    text city_code FK
280	    text email_norm
281	    text phone_e164
282	    bool sms_consent "NULL izin yok demek"
283	    bool email_consent
284	  }
285	  user_events {
286	    bigint id PK
287	    bigint user_id FK
288	    text type "cart_add ya da purchase"
289	    timestamptz occurred_at
290	  }
291	  cities {
292	    text code PK
293	    text display
294	  }
295	  llm_calls {
296	    uuid id PK
297	    uuid campaign_id FK
298	    text step
299	    text prompt_version
300	    text outcome
301	  }
302	  send_audiences {
303	    uuid campaign_id PK
304	    text channel PK
305	    bigint_array user_ids
306	    text_array addresses
307	  }
308	  send_attempts {
309	    uuid message_id PK "messages.id"
310	    int attempt PK
311	    text channel
312	    timestamptz started_at
313	    text outcome
314	  }
315	  rate_limits {
316	    text channel PK
317	    timestamptz tat "GCRA"
318	  }
319	  idempotency_keys {
320	    text scope PK
321	    text key PK
322	    bytea request_hash
323	    jsonb response_body
324	  }
325	```
326	
327	### 4.2 Tablolar
328	
329	| Tablo | Amaç | Alanlar (taslak) |
330	|---|---|---|
331	| `campaigns` | Kampanya, güncel sürümler, onay kaydı | `id`, `brief`, `channels` (kanal seti), `cta_url`, `status`, `version`, `segment_version_id`, `content_version_id`. Onay: `approved_version`, `approved_segment_version_id`, `approved_content_version_id`, `approved_channels`, `approved_sms_footer` (altbilgi onayda dondurulur; worker onaylananı render eder), `approved_digest` (brief, sürümler ve kanal setinin özeti), `accepted_warnings`, `approved_by`, `approved_at`, `approval_note`. Üretim kirası: `gen_lease_token`, `gen_lease_until`. `send_started_at`, `expanded_at` (worker mesajları oluşturunca; D24), `completed_at`, `created_at`, `updated_at` |
332	| `segment_versions` | Değişmez segment sürümleri | `id`, `campaign_id`, `seq`, `rule` (`segment.v1`), `source` (`llm` ya da `human`), `llm_call_id`, `counts` (kanal bazında erişilebilir ve hariç sayılar), `warnings`, `created_at` |
333	| `content_versions` | Değişmez içerik sürümleri | `id`, `campaign_id`, `seq`, `sms_text`, `email_subject`, `email_body`, `source`, `llm_call_id`, `warnings`, `digest` (SHA-256), `created_at` |
334	| `messages` | Gönderim birimi ve kuyruk | Kimlik: `id` (SQL'deki `message_id()` ile UUIDv5; aynı zamanda `Idempotency-Key`), `campaign_id`, `user_id`, `channel`, `address_norm`. İçerik: `content_version_id`, `vars` (kişiselleştirme anlık görüntüsü), `rendered` (abonelikten çıkma bağlantısı dahil; token mesaj kimliğinden HMAC ile türetilir, ayrı saklanmaz). Kuyruk: `status`, `next_attempt_at`, `lease_token`, `attempts`, `crash_count`, `first_attempt_at`, `ambiguous`. Sonuç: `reason`, `provider_message_id`, `last_error`, `sent_at` |
335	| `send_attempts` | Sağlayıcıya giden her istek (R17d, D24) | `message_id`, `attempt` (1–6; `message_id` ile birlikte birincil anahtar), `campaign_id`, `channel`, `started_at` (DB saati), `latency_ms`, `http_status`, `outcome` (`accepted`, `replayed`, `retryable`, `ambiguous`, `rejected`, `payload_mismatch`), `provider_code`, `created_at`. Sonuç yazımıyla aynı ifadede, yalnızca token'lı yazım bir satır değiştirirse eklenir |
336	| `send_audiences` | Gönderde dondurulan kitle (Y5, D24) | `campaign_id`, `channel` (ikisi birincil anahtar), `user_ids`, `addresses` (aynı uzunlukta), `created_at`. Gönder yazar, genişletme okur; yalnızca INSERT |
337	| `rate_limits` | Kanal başına GCRA durumu (D2) | `channel`, `tat` (teorik varış zamanı); hız env'den |
338	| `idempotency_keys` | Tekrarlanan isteğin kayıtlı yanıtı (D13) | `scope`, `key`, `request_hash`, `response_status` (yalnızca 2xx), `response_headers`, `response_body` (bayt olarak), `created_at` |
339	| `llm_calls` | Her LLM çağrısının kaydı (R32) | `id`, `campaign_id`, `step`, `run_id`, `attempt` (adım içinde 1–5), `kind` (`initial`, `retry`, `repair`), `provider`, `prompt_version`, `model`, `served_model` ve `fallback_used` (refusal fallback), `effort`, `stream`, `latency_ms`, `first_event_ms`, `http_status`, `input_tokens`, `output_tokens`, `stop_reason`, `refusal_category`, `outcome`, `error_code`, `validation_errors`, `raw_output` (64 KiB ile sınırlı), `created_at`. Key ve istek başlıkları saklanmaz |
340	| `users` | Seed alıcıları (D11) | `id`, `first_name`, `last_name`, `email`, `email_norm`, `phone_raw`, `phone_e164`, `city_code`, `language`, `sms_consent`, `email_consent`, `created_at` |
341	| `user_events` | Sepete ekleme ve satın alma olayları | `id`, `user_id`, `type` (`cart_add` ya da `purchase`), `occurred_at` |
342	| `cities` | Kanonik şehir listesi | `code`, `display`, `aliases` |
343	| `seed_meta` | Seed sürümü ve zaman kaydırma çapası | Tek satır: `version`, `seed`, `user_count`, `anchor_at`, `loaded_at` |
344	| `clock.app_clock` | Test saati (D9); ayrı `clock` şemasında, uygulama ve mock rolü okuyabilir | Tek satır: `skew` (üretimde 0). `clock.app_now()` = `now()` + `skew` |
345	| `mock_provider.reservations` | Sağlayıcının anahtar kaydı (D3) | `key`, `channel`, `reservation_token`, `reserved_at`, `status` (`processing` ya da `accepted`), `payload_hash`, `to_address`, `payload`, `provider_message_id`, `accepted_at` |
346	| `mock_provider.request_log` | Sağlayıcıya gelen her istek | `id`, `key`, `channel`, `attempt` (anahtarın kaçıncı isteği), `received_at` (varış zamanı), `outcome`. Sağlayıcının kendi hız sınırı `rate_limited`, bilerek ürettiği hatalar `fault_429` ve `fault_5xx` olarak ayrı yazılır (D24) |
347	
348	**CHECK kısıtları** (değişmezlerin veritabanındaki karşılığı):
349	
350	- `campaigns`:
351	  - `status` yalnızca tanımlı beş durumdan biri; `version > 0`.
352	  - `channels` boş değil ve yalnızca `sms`, `email` içerir; `cta_url` NULL ya da `https://` ile başlar.
353	  - `(status = 'draft') = (approved_at IS NULL)`: onay kaydı olmayan kampanya gönderime geçemez (R13).
354	  - Onay alanları ya hep birlikte dolu ya hep boş; üretim kirasının token'ı ile süresi birlikte; `send_started_at` yalnızca gönderim başlamışsa, `completed_at` yalnızca bitmişse dolu. `expanded_at` yalnızca gönderim başlamışsa dolu; tamamlanmış kampanyada zorunlu.
355	  - Kampanya yalnızca kendi sürümlerine işaret eder: `(id, sürüm kimliği)` yabancı anahtarları `DEFERRABLE`, böylece CAS ile sürüm eklemesi aynı transaction'da her sırayla yapılabilir.
356	- `messages`:
357	  - `status` ve `reason` tanımlı listelerden; `(status IN ('failed', 'skipped')) = (reason IS NOT NULL)`.
358	  - `(status = 'in_flight') = (lease_token IS NOT NULL)`: kira token'ı yalnızca kiralı mesajda bulunur.
359	  - `attempts` 0–6, `crash_count` 0–5; `address_norm` NOT NULL (NULL adres kuyruğa girmez, §6).
360	  - `sent` ⇔ `sent_at` ve sağlayıcı kimliği dolu; `rendered` doluysa kanalın alanlarını içerir.
361	- `segment_versions`: `rule->>'status' = 'ok'`; yorumlanamayan sonuç sürüm olmaz (D5).
362	- `content_versions`: `email_body` en fazla 5.000 karakter (R9b). 160 ve 80 limitleri kişiselleştirmeye bağlı olduğu için Go'da, render edilmiş metne uygulanır.
363	- `users`: `language IN ('tr', 'en')`.
364	
365	### 4.3 Tekil kısıtlar ve indeksler
366	
367	| Tablo | Kısıt ya da indeks | Tür | Neden |
368	|---|---|---|---|
369	| `messages` | `id` = UUIDv5(kampanya, kanal, alıcı) | Birincil anahtar | Satır yeniden oluşturulsa da idempotency anahtarı aynı kalır (S39) |
370	| `messages` | (`campaign_id`, `channel`, `user_id`) | Tekil | Kampanya ve kanal başına kişiye tek mesaj (R16a, S3) |
371	| `messages` | (`campaign_id`, `channel`, `address_norm`) | Tekil | Aynı adrese tek mesaj; ortak telefon ve e-posta (Y8, S11) |
372	| `messages` | (`channel`, `next_attempt_at`) WHERE `status` IN (`pending`, `retry`, `in_flight`) | Kısmi indeks | Kiralama sorgusu. `app_now()` `STABLE` olduğu için indeks koşulunda kullanılabilir (D1, D9) |
373	| `messages` | (`campaign_id`) WHERE `status` IN (`pending`, `retry`, `in_flight`) | Kısmi indeks | Finalizer'ın "bitmemiş mesaj kaldı mı" kontrolü |
374	| `segment_versions`, `content_versions` | (`campaign_id`, `seq`) | Tekil | Sürüm numarası kampanya içinde tekil |
375	| `idempotency_keys` | (`scope`, `key`) | Birincil anahtar | Tekrarlanan istek aynı yanıtı alır; eşzamanlı ikinci istek ilkinin commit'ini bekler (D13, S1) |
376	| `idempotency_keys` | `created_at` | İndeks | 24 saatlik temizlik |
377	| `send_attempts` | (`campaign_id`, `started_at`), (`channel`, `started_at`) | İndeks | Dashboard'un istek/sn'si; kanal başına deneme sayıları (D24) |
378	| `campaigns` | `send_started_at` WHERE `status = 'sending'` AND `expanded_at IS NULL` | Kısmi indeks | Genişletilecek kampanyalar, eskiden yeniye (D24) |
379	| `rate_limits` | `channel` | Birincil anahtar | Kanal başına tek GCRA satırı (D2) |
380	| `user_events` | (`user_id`, `type`, `occurred_at`) | İndeks | "Son N günde" koşulları (D5) |
381	| `users` | `city_code` | İndeks | Şehir koşulu |
382	| `llm_calls` | (`campaign_id`, `created_at`) | İndeks | Kampanya detayındaki LLM kayıtları (R32) |
383	| `mock_provider.reservations` | `key` | Birincil anahtar | Sağlayıcıda anahtar başına tek kabul (D3) |
384	| `mock_provider.request_log` | (`channel`, `received_at`) | İndeks | Saniyelik histogram ve hız çapraz kontrolü (R15a, R18e) |
385	
386	- Postgres yabancı anahtarlar için kendiliğinden indeks açmaz; burada yalnızca bir sorgunun ya da garantinin gerektirdiği indeksler var.
387	- Dashboard sayımı (R20c) `messages` tekil indeksinin `campaign_id` önekini kullanır; büyük ölçekte `campaign_stats` sayaçlarına geçilir (§9).
388	- `users` tablosunda e-posta ve telefon tekil değildir: seed bilerek ortak telefon ve yalnızca harf büyüklüğü farklı e-postalar içerir (D11). Tekilleştirme mesaj düzeyinde yapılır.
389	
390	### 4.4 Sürüm ve eşzamanlılık alanları
391	
392	| Alan | Tablo | Ne zaman değişir | Kim kontrol eder | Neyi önler |
393	|---|---|---|---|---|
394	| `version` | `campaigns` | Brief, kanal seti, segment ya da içerik değişince (LLM üretimi dahil) artar; onay ve gönder artırmaz | `If-Match`; onay ve gönder CAS'ı (`WHERE version = $v`) | Sessiz ezilme; onaylanmamış içeriğin gitmesi (S5–S7) |
395	| `approved_version`, `approved_digest` | `campaigns` | Onayda yazılır, düzenlemede silinir | Gönder; render edilen içeriğin özet eşitliği (R13d) | Onaylanandan farklı içeriğin gitmesi |
396	| `seq` | `segment_versions`, `content_versions` | Her yeni sürümde, kampanya içinde | Arayüz ve onay kaydı | Hangi sürümün onaylandığının belirsiz kalması |
397	| `gen_lease_token`, `gen_lease_until` | `campaigns` | Üretim başında alınır, bitince bırakılır | İkinci üretim isteği 409 alır (R33d) | Aynı anda iki LLM üretimi |
398	| `lease_token`, `next_attempt_at` | `messages` | Her kiralamada yeni token | Sonuç yazımı `WHERE lease_token = $t` | Zombi worker'ın sonucu ezmesi (S15) |
399	| `attempts`, `crash_count` | `messages` | Sınıflandırılmış sonuçta ya da kira dolumunda | Worker | Sonsuz retry; zehirli mesaj döngüsü (D1, D4) |
400	| `reservation_token` | `mock_provider.reservations` | Her rezervasyonda | Kabul yazımı `WHERE reservation_token = $t` | Geç kabulün ikinci kabul olması (S30) |
401	| `tat` | `rate_limits` | Her slot ayırtmada | GCRA ifadesi | Kanal başına 100/sn'nin aşılması (R15) |
402	| (`scope`, `key`) | `idempotency_keys` | İstek başına | API | Tekrarlanan isteğin ikinci etkisi (S1) |
403	
404	**Değişmezlik:** `segment_versions`, `content_versions`, `llm_calls`, `send_attempts` ve `send_audiences` yalnızca INSERT alır; uygulama rolünün bu tablolarda UPDATE ve DELETE yetkisi yoktur. `messages.rendered` bir kez yazılır (`WHERE rendered IS NULL`) ve her denemede aynı baytlar gönderilir (D3).
405	
406	## 5. Durum makineleri
407	
408	Ayrıntılar: D8. Geçişler tek bir Go tablosunda tanımlıdır; tabloda olmayan her geçiş güncel durumla birlikte 409 döner ve durum değişmez (R34b).
409	
410	**Kampanya**
411	
412	```mermaid
413	stateDiagram-v2
414	  [*] --> draft: oluştur
415	  draft --> draft: düzenle ya da üret, version artar
416	  draft --> approved: onayla
417	  approved --> draft: düzenle
418	  approved --> sending: gönder
419	  sending --> completed: tüm mesajlar sent ya da skipped
420	  sending --> completed_with_failures: en az bir failed
421	  completed --> [*]
422	  completed_with_failures --> [*]
423	```
424	
425	| Geçiş | Tetikleyen | Koşul | Etki |
426	|---|---|---|---|
427	| `[*] → draft` | `POST /api/campaigns` | Brief geçerli (R1) | `version = 1` |
428	| `draft → draft` | Brief, kanal seti, segment ya da içerik değişikliği; LLM üretimi | `If-Match` güncel sürümle eşleşir | Yeni sürüm; `version` artar |
429	| `draft → approved` | `POST /approve {version, acks}` | Sürüm güncel; segment ve içerik geçerli; kitle > 0; en uzun değerlerle render limiti aşmıyor (Y4); uyarılar kabul edilmiş | Onay alanları yazılır; sürümler ve kanal seti kilitlenir |
430	| `approved → draft` | Herhangi bir değişiklik | `If-Match` güncel sürümle eşleşir | Onay alanları silinir; `version` artar |
431	| `approved → sending` | `POST /send` (`If-Match`) | Sürüm güncel; dondurulan kitle en az bir kişi (R4e) | Kanal başına kitle listesi (`send_audiences`) aynı transaction'da yazılır; mesajları worker'ın genişletmesi oluşturur (D24) |
432	| `sending → completed` | Finalizer | Genişletilmiş (`expanded_at` dolu), bitmemiş mesaj yok, `failed` yok | — |
433	| `sending → completed_with_failures` | Finalizer | Genişletilmiş, bitmemiş mesaj yok, en az bir `failed` | — |
434	
435	**Mesaj**
436	
437	```mermaid
438	stateDiagram-v2
439	  [*] --> pending
440	  pending --> in_flight: kirala
441	  retry --> in_flight: zamanı geldi
442	  in_flight --> in_flight: kira doldu, yeni token
443	  in_flight --> pending: temiz bırakma, hiç denenmedi
444	  in_flight --> sent: kabul, tekrar ya da sorguda bulundu
445	  in_flight --> retry: geçici hata ya da temiz bırakma
446	  in_flight --> failed: kalıcı hata, azami deneme, zehirli mesaj, render_limit
447	  in_flight --> skipped: izin yok, iletişim geçersiz
448	  sent --> [*]
449	  failed --> [*]
450	  skipped --> [*]
451	```
452	
453	| Geçiş | Tetikleyen | Koşul | Etki |
454	|---|---|---|---|
455	| `[*] → pending` | Worker'ın genişletme transaction'ı | Gönderde dondurulan listede (o an izinli, geçerli ve tekil adres) | `next_attempt_at = app_now()` |
456	| `pending → in_flight`, `retry → in_flight` | Kiralama | `next_attempt_at ≤ app_now()` | Yeni `lease_token`; kira 30 sn |
457	| `in_flight → in_flight` | Kiralama | Kira dolmuş | Yeni `lease_token`; `crash_count` artar |
458	| `in_flight → skipped` | Worker, toplu adım | İzin kalkmış ya da iletişim geçersiz | `reason` yazılır |
459	| `in_flight → sent` | Worker | 2xx, önceki kabulün tekrarı ya da anahtar sorgusunda bulundu | Sağlayıcı kimliği yazılır |
460	| `in_flight → retry` | Worker | Geçici ya da belirsiz sonuç; 6 deneme dolmadı; toplam bekleme ≤ 5 dk | `attempts` artar; `next_attempt_at = app_now() + backoff` |
````

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/docs/architecture.md",
 "offset": 461,
 "limit": 260
}
```

#### Araç sonucu

````
461	| `in_flight → pending` ya da `retry` | Worker | Temiz bırakma (SIGTERM, S37) | Sayaçlar artmaz; `next_attempt_at = app_now()` |
462	| `in_flight → failed` | Worker | Kalıcı hata, azami deneme, zehirli mesajda sorgu sonucu ya da render limiti | `reason` yazılır |
463	
464	- Worker'ın her yazımı `WHERE id = $id AND lease_token = $t AND status = 'in_flight'` koşuluyla yapılır; 0 satır etkilenirse sonuç atılır (S15).
465	- **Temiz bırakma** (SIGTERM, S37) mesajı kiralanmadan önceki durumuna döndürür; sayaçlar artmaz.
466	- **Kira dolumu:** Kirası dolan mesaj yeniden kiralanınca `crash_count` artar. Sayaç 5'e ulaşırsa mesaj "zehirli" sayılır ve belirsiz sonuç kuralıyla `sent` ya da `failed` olur (D1, D4).
467	
468	## 6. Hata noktaları
469	
470	| Nokta | Olası hata | Nasıl ele alınır |
471	|---|---|---|
472	| LLM | Zaman aşımı, 429/529, `refusal`, geçersiz ya da kesik JSON, yorumlanamayan brief | Zaman aşımları: çağrı 30 sn (akışlı içerik çağrısında toplam 90 sn, D23), adım 100 sn; üretim kirası 120 sn. Kendi retry'ımız ≤ 2 (`retry-after`'a uyar, kırpmaz; adımın kalanına sığmıyorsa adım biter; zamanlayıcıyla bekler); onarım ≤ 2; adım başına toplam ≤ 5 çağrı. `max_tokens` geçersiz sayılır, `refusal` durdurur (yedek model açıksa önce o yanıtlar), `uninterpretable` onarılmaz. 400/401/403/404 denenmez. Her deneme `llm_calls`'a yazılır; kampanya önceki tutarlı durumunda kalır (R24–R26, R2d; D20). |
473	| İçerik stream'i | Sekme kapanır; proxy tamponlar; düşünme ilk metni geciktirir; akış ortasında hata ya da kopma; model susar; tarayıcı okumayı bırakır | İstek bağlamı iptali LLM çağrısını durdurur: `canceled` kaydı yazılır, kira bırakılır, içerik yazılmaz (R26e, Y13). nginx tamponlaması kapalı; api-smoke ilk ve son bayt arasını ölçer (R7e). Zamanlayıcılar (D23): ilk bayt 20 sn (ping dahil herhangi bir bayt), ilk metin parçasından sonra boşta kalma 15 sn, çağrı başına toplam 90 sn. Akış ortasındaki `error` olayı türüne göre sınıflanır. `message_stop` gelmeden kopan akış `stream_incomplete` olur ve yeniden denenir. Taslak `draft_discarded` ile atılır; yarım metin doğrulanmaz, kaydedilmez (R7d). Yanıta her yazmanın 10 sn süre sınırı var; yazmayı yalnızca istek goroutine'i yapar. Sunucu kapanırken süren akış `UNAVAILABLE` ile biter, hata olarak loglanmaz. |
474	| Postgres | Erişilemez | `/readyz` 503; worker'lar bekler. Sonuç yazımı kira bitene kadar yeniden denenir; bitince mesaj geri alınıp idempotent biçimde yeniden gönderilir (R35e). |
475	| Takılan (zombi) worker | Kirası dolan worker uyanıp daha yeni bir sonucu ezer | Her sonuç yazımı `WHERE lease_token = $t AND status = 'in_flight'` koşuluyla yapılır; 0 satır etkilenirse sonuç atılır. Metrikler commit'ten sonra artar. |
476	| Worker çökmesi | Kiralı mesajlar sahipsiz kalır | Kira 30 sn'de dolar ve mesaj yeniden "zamanı gelmiş" sayılır. Kirası dolan mesaj yeniden kiralanınca `crash_count` artar; normal kiralama, retry ve temiz bırakma bu sayacı artırmaz. Sayaç 5'e ulaşınca belirsiz sonuç kuralı uygulanır (D4). Sağlayıcı deneme sayısı çökmeyle değil, sınıflandırılmış sonuçla artar (R35b–c). |
477	| Hız sınırı ile hat | Slotlar düzgün aralıklı ama gönderimler kümelenir (GC, yeni bağlantı, DB tur süresi) | Slot zamanı DB saatinden ve göreli; slotunu 5 ms'den fazla kaçıran gönderim yeni slot alır. Retry'lar da slot alır. İzin kontrolü ve render slottan önce toplu yapılır; slot ile HTTP arasında DB işi yok. Hız 90/sn: gecikme dalgalanması 100 ms'yi aşmadıkça her 1 sn'de en fazla 100 gönderim (D2). Slot ifadesi kendi gecikmesini döndürür; satır kilidinde bekleyen ifade partiyi geç göndermez. Sağlayıcı istemcisi bağlantı sınırı koymaz (sınır istekleri `net/http` içinde bekletip birlikte bırakırdı) ve `net/http`'nin isteği kendiliğinden yeniden göndermesi kapalıdır. Kanıt: sağlayıcının kendi sınırı (100/sn) aşılırsa `rate_limited` 429'u kaydeder; `make send-check` bunun 0 olduğunu ve en yoğun 1 sn'yi denetler (D24). |
478	| Sayı ile oluşan mesaj farkı | Sayım ve kuyruğa alma farklı SQL kullanır; NULL adres ve izinler farklı işlenir; zaman penceresi kayar | Sayım ve kuyruğa alma tek koşul üreticisinden çıkar. NULL adres tekilleştirmeden önce elenir. İzin koşulu `IS TRUE`; ayrı bir "izin bilinmiyor" sepeti tutulur. Test: eşleşen = erişilebilir + Σ hariç. |
479	| Kampanyanın bitmemesi | Son iki mesaj aynı anda biter, iki worker da diğerini bitmemiş görür; ya da mesajlar henüz oluşmadan kampanya "bitmemiş mesajı yok" görünür | Ayrı, idempotent finalizer süpürmesi (CAS). Finalizer yalnızca `expanded_at`'i dolu kampanyayı tamamlar; veritabanı kısıtı da bunu ister. Genişletme kampanya başına tek transaction'dır, yarıda kalırsa geri alınır ve tekrar yapılır. |
480	| Limitin hatta aşılması | NFD karakterler, altbilgi ya da uzun ad doğrulamadan sonra eklenir | Girdi NFC'ye normalize edilir; kod noktası sayılır. Ortak test vektörleri kullanılır. Kitledeki en uzun değerler ve altbilgiyle render edilmiş hâl onayda doğrulanır (Y4). Gönderimde mesaj başına son kontrol Y4'teki sırayla yapılır: aşan alıcı için önce değişkenin geri dönüş metni kullanılır; o da aşarsa `failed(render_limit)`. |
481	| Sağlayıcı | 5xx, gecikme, 429, kabulden sonra zaman aşımı | Hata sınıfları ayrılır; bağlantı hataları da deneme sayılır. Backoff + jitter; 429'da max(`Retry-After`, backoff), toplam bekleme en fazla 5 dk. Retry'larda aynı anahtar ve aynı baytlar gönderilir; aynı anahtara farklı içerik 422'si `failed(payload_mismatch)` olur (R17, Y9). `Retry-After` yanıtın `Date` başlığına göre okunur; 409 (anahtar işleniyor) belirsiz sayılır; durum sorgusu slot almaz. |
482	| Sağlayıcı tamamen kapalı | Uzun kesinti | Bağlantı hataları deneme sayıldığı için backoff büyür; ilk hatadan son denemeye 50–75 sn. Sonra `failed`, kampanya `completed_with_failures` (R35d, R35f). |
483	| Canlı akış kopması | Backend yeniden başlarken proxy 502 döner; tarayıcının EventSource'u 200 dışı yanıtta yeniden bağlanmayı bırakır | Küçük bir sarmalayıcı backoff ile yeniden bağlanır; ilk olay tam anlık görüntüdür (R20d). |
484	| Başlatma sırası | Şema yokken servis başlar | compose'ta `service_completed_successfully` bağımlılığı. |
485	
486	## 7. Güvenlik sınırları
487	
488	Güvenilmeyen her girdi bir sınırdan geçerken kontrol edilir; hiçbir garanti prompt'a ya da arayüze dayanmaz. Uygulama girişi yok (Y1); sınır yerel demodur (D10).
489	
490	```mermaid
491	flowchart LR
492	  subgraph untrusted["Güvenilmeyen"]
493	    u["Kullanıcı girdisi<br/>brief, düzenleme, başlıklar"]
494	    l["LLM çıktısı<br/>segment.v1, içerik JSON"]
495	    r["Alıcı verisi<br/>ad, şehir, adres"]
496	    s["Sağlayıcı yanıtı"]
497	  end
498	  subgraph checks["Sınır kontrolleri"]
499	    k1["İstek kapısı<br/>Host, JSON, Idempotency-Key,<br/>boyut, ham bayt, şema"]
500	    k2["Çıktı kapısı<br/>şema, alan kayıt defteri,<br/>kanonikleştirme, limit, uyarı"]
501	    k3["Render kapısı<br/>tek geçiş, NFC, limit"]
502	    k4["Yanıt kapısı<br/>boyut sınırı, katı ayrıştırma"]
503	  end
504	  subgraph trusted["Güvenilen"]
505	    db[("Doğrulanmış durum<br/>yalnızca parametreli SQL")]
506	  end
507	  u --> k1 --> db
508	  l --> k2 --> db
509	  r --> k3 --> db
510	  s --> k4 --> db
511	```
512	
513	### 7.1 Kullanıcı girdisi (tarayıcı → web → api)
514	
515	| Tehdit | Kontrol | Kanıt |
516	|---|---|---|
517	| Başka bir sitenin localhost'a istek atması (drive-by CSRF) | Veri değiştiren her istekte `Content-Type: application/json` ve `Idempotency-Key` zorunlu; bu, tarayıcıyı CORS ön kontrolüne zorlar ve API hiçbir ön kontrole izin vermez. `Origin` varsa isteğin kendi origin'iyle, port dahil, aynı olmalı; `Sec-Fetch-Site` varsa `same-origin` olmalı (nginx `Host`'u portuyla iletir). | R36d; `TestGateRefusesForeignAndMalformedRequests`, api-smoke |
518	| DNS rebinding | `Host` başlığı izin listesi | Olumsuz test |
519	| Büyük ya da hileli JSON | Gövde boyut sınırı; yinelenen anahtar kontrolü; metinlerde U+0000 reddi; bilinmeyen alan reddi; JSON Schema; Go'da anlamsal kurallar (D14) | R36b |
520	| Geçersiz brief | 10–2.000 karakter, NFC; boş ya da yalnız boşluk reddedilir | R1 |
521	| Segment değerleriyle SQL enjeksiyonu | Değerler alan kayıt defterinden geçer ve bağlı parametre olur; SQL parçaları yalnızca kayıt defterinden gelir | R3b |
522	| XSS (brief, içerik, alıcı adı) | Her metin arayüzde metin olarak gösterilir, `v-html` yok; e-posta gövdesi düz metin (Y14) | R30b frontend testi |
523	| Tekrarlanan ya da eşzamanlı istek | `Idempotency-Key` kaydı, `If-Match`, sürüm CAS'ı (D13) | R33; S1–S7 |
524	| Pahalı LLM çağrılarının kötüye kullanımı | Kampanya başına tek üretim kirası; adım başına en fazla 5 çağrı; istemci başına hız sınırı bonus (R36g) | R33d |
525	| Hata yanıtından bilgi sızması | Makine kodu ve parametreler döner; stack trace ve iç ayrıntı dönmez (Y24) | Olumsuz test |
526	
527	### 7.2 LLM sınırı (api ↔ LLM)
528	
529	| Yön | Tehdit | Kontrol | Kanıt |
530	|---|---|---|---|
531	| Giden | Kişisel verinin modele gitmesi | İstek yalnızca brief, şema ve izinli değer listelerini içerir; alıcı verisi hiç gitmez | R30d (mock'a giden istekte seed adresleri yok) |
532	| Giden | Brief'te prompt injection ("izni yok say, herkese gönder") | Hiçbir garanti prompt'a dayanmaz: izin ve iletişim koşulları kanal katmanından gelir, DSL'de izin alanı yok, boş kural reddedilir | R30c |
533	| Gelen | Şemaya uymayan, kesik ya da fazladan metin içeren çıktı | Ham bayt, JSON Schema, anlamsal kurallar; `max_tokens` geçersiz sayılır, `refusal` durdurur; onarım bütçeyle sınırlı | R24b fikstürleri |
534	| Gelen | Çıktının kod gibi çalıştırılması | Çıktı yalnızca veridir; SQL, şablon ya da kod olarak çalıştırılmaz. Kural yalnızca kayıt defterindeki parçalarla derlenir. Şehir değerine SQL koyan çıktı (`İstanbul'; DROP TABLE users;--`) `UNKNOWN_CITY` ile reddedilir, derleyiciye ulaşmaz | R30a, R3b; `TestSQLInjectionInAGeneratedRuleIsRefused`, api-smoke |
535	| Gelen | Uydurma rakam, kupon, URL ya da tarih | Doğruluk kontrolleri (D22) metindeki yüzde, tutar, bağlantı, kupon, tarih ve son gün ifadelerini normalleştirip brief ve CTA ile karşılaştırır; brief'teki teklif bir kanalda yoksa da uyarır. Uyarılar her okumada güncel brief'le yeniden hesaplanır ve onaydan önce açık kabul ister (M4). CTA bağlantısı LLM'den değil kampanya alanından gelir (D15) | R12; `TestPercentSpellingsAreTheSameValue`, `TestPercentNotInTheBriefWarns`, `TestFactsNotInTheBrief`, `TestSampleBriefHasNoFalseAlarm`, `TestR12ScenariosWarn`; api-smoke (`wrong_discount`, `invented_link`) |
536	| Gelen | Şablon enjeksiyonu, bilinmeyen değişken | Beyaz listedeki değişkenler; bilinmeyen ya da bozuk değişken hata; tek geçişli render, süslü parantez içeren değere geri dönüş metni | R10; `TestVariables`, `TestRenderIsSinglePass`, `TestRenderKeepsBracesApart` |
537	| Gelen | Sınırı aşan ya da boş kalabilen metin | Sınırlar kitlenin en uzun değerleri ve altbilgiyle en kötü durumda, gövde yazıldığı hâliyle de ölçülür; yalnızca soyadından oluşan metin boş sayılır. LLM çıktısı onarıma, elle düzenleme 422 `CONTENT_INVALID`'e gider; arayüz sayacı aynı ölçümü yapar | R8, R9, R11b; `TestLimitsInTheWorstCase`, `TestTextThatMayRenderEmpty`, `TestFieldLengthSharedVectors`, `TestPutContentChecks` |
538	| Gelen | Yorumlanamayan brief için uydurma kural | `status = uninterpretable`; neden düz metin olarak ve uzunluğu sınırlı gösterilir | R2d, R29e |
539	| İki yön | Çağrının denetlenememesi | Her çağrı `llm_calls`'a yazılır; kayıtta key ve istek başlıkları yok | R32 |
540	
541	### 7.3 Secret'lar
542	
543	| Secret | Kaynak | Gören konteyner | Asla gitmediği yer |
544	|---|---|---|---|
545	| `ANTHROPIC_API_KEY` | `.env`; isteğe bağlı, yoksa mock-llm kullanılır | Yalnızca `api` | Loglar, hata yanıtları, `llm_calls`, frontend, imajlar, repo (R28d) |
546	| Abonelikten çıkma HMAC anahtarı (D15) | `.env`; yoksa compose varsayılanı | `api`, `worker` | Loglar ve frontend; dışarıya yalnızca türetilmiş token çıkar |
547	| Veritabanı rol parolaları | `.env`; yoksa compose varsayılanı | Yalnızca o rolü kullanan konteyner | Loglar; DB portu yayınlanmaz |
548	
549	- **`.env`'siz açılış (R42a, D16):** Key yoksa mock-llm kullanılır. HMAC anahtarı ve DB parolaları için compose'taki varsayılanlar açıkça "yalnızca yerel demo" diye adlandırılır. DB portu yayınlanmadığı ve tek açık port `127.0.0.1`'e bağlı olduğu için bu değerler host dışından kullanılamaz.
550	  - Alternatif: migrate-seed ilk açılışta rastgele değerler üretip bir volume'de saklar. Repoda varsayılan kalmaz; ama kurulum karmaşıklaşır ve volume silinince abonelikten çıkma token'ları değişir.
551	- **Repo:** `.env` git dışında; `.env.example` yalnızca yer tutucu içerir (R28a). Commit'lerden önce gizli bilgi taraması yapılır (R36a).
552	- **Konteynerler:** Her servise yalnızca gereken secret verilir; compose'ta servis başına `environment` kullanılır, tüm servislere ortak bir `env_file` verilmez. Backend ve web build bağlamları `.env` dosyalarını dışarıda bırakır (`TestDockerignoresKeepEnvFilesOut`); build argümanlarında secret yok.
553	- **Loglar:** slog işleyicisi kimlik bilgisi adlı alanları (`authorization`, `password`, `secret`, `token`, API ya da HMAC key) tümüyle gizler. Telefon ve e-posta adlı alanları maskeler: e-posta ilk harfini ve alan adını, telefon son iki hanesini korur (R36e, D16). SDK'nın istek dökümü kapalıdır. Log redaksiyonu `logx` testleriyle sınanır; frontend derleme çıktısında key deseni taraması R28d ile eklenecek.
554	- **Teslim:** `ai-sessions/` altındaki oturum dışa aktarımları göndermeden önce API key, şifre ve kişisel bilgiden temizlenir.
555	
556	### 7.4 Ağ, veritabanı ve servis sınırları
557	
558	Gerekçe ve alternatifler: D16.
559	
560	| Sınır | Kural |
561	|---|---|
562	| Host ↔ compose | Yalnızca `web` yayınlanır ve yalnızca `127.0.0.1`'e bağlanır (D10); port env ile değişir (R42f). |
563	| Compose ağları | `core` (`internal: true`): bütün servisler, internete çıkış yok. `edge`: yalnızca `web` (host portu için) ve `api` (Claude'a çıkış için). İkisinin de internete çıkışı var; dışarıya istek atan kod yolu yalnızca `api`'de. Ölçüldü: worker ve mock-provider'dan çıkış yok (D16). |
564	| Gerçek gönderim | Worker'ın ağında internet yok; yapılandırma hatasında bile gerçek bir sağlayıcıya ulaşamaz (R14d). |
565	| Testler | Ayrı compose projesi ve `internal: true` ağ; Anthropic'e çağrı yapılamaz (D9, R27b). |
566	| Veritabanı rolleri | Migration rolü (`scc_migrator`, imajın yönetici rolü): DDL, yalnızca migrate-seed. Uygulama rolü (`scc_app`): `public` şemasında DML, seed tablolarında yalnızca okuma; sürüm tablolarında ve `llm_calls`'ta yalnızca INSERT. Mock rolü (`scc_mock`): yalnızca `mock_provider` şeması, uygulama verisine erişim yok. İkisi de `clock.app_now()`'ı kullanır. Rol sınırları ve tablo yetki matrisi testlerle denetlenir. |
567	| Mock uçları | Hata ayarı ve inceleme uçları iç ağda kalır; testlerden ve `docker compose exec` ile erişilir. |
568	| Sağlayıcı yanıtları | Yalnızca yapılandırılmış adrese gidilir; yanıt boyutu sınırlı, ayrıştırma katı. |
569	| Konteynerler | Root olmayan kullanıcı, exec biçiminde entrypoint, sürümü sabit temel imajlar (D14). |
570	
571	## 8. Seçenek B ve karşılaştırma
572	
573	**B — Postgres (durum) + Redis (taşıma)**
574	
575	| Bileşen | Sorumluluk |
576	|---|---|
577	| `postgres` | Kayıtlar, mesaj durumları, idempotency ve outbox. |
578	| `redis` (AOF açık) | Kanal başına Stream ve consumer group; retry'lar için sorted set; Lua ile GCRA limitleyici; pub/sub. |
579	| aktarıcı (worker içinde, lider) | Outbox satırlarını ve zamanı gelen retry'ları Stream'e taşır. |
580	| `worker` | Stream'den okur, durumu Postgres'te CAS ile kilitler, Lua'dan slot alır, sağlayıcıyı çağırır, sonucu Postgres'e yazar, mesajı onaylar (`XACK`); 30 sn sonra sahipsiz mesajları geri alır. |
581	| `api`, `web`, mock'lar | A'daki gibi; SSE pub/sub ve Postgres anlık görüntüsünden beslenir. |
582	
583	- **Veri akışı:** Onaya kadar A ile aynı. Gönder transaction'ı mesajları ve outbox'ı yazar. Sonra sırayla: aktarıcı → Stream → worker'lar → Postgres'te durum → pub/sub → SSE.
584	- **Hata noktaları:**
585	  - Çift yazma: aktarıcı çökerse kayıtları iki kez yayımlar; bunu Postgres'teki CAS emer.
586	  - Redis çökerse yaklaşık 1 sn'lik veri kaybolur; takılı kalan kayıtları yeniden yayımlayan bir mutabakat işi gerekir.
587	  - pub/sub yeniden bağlanmada olay kaçırır.
588	  - Aktarıcı için lider seçimi gerekir; hazır olma kontrolü iki bağımlılığa bakar.
589	- **Güvenlik:** A ile aynı; ek olarak iç ağda, erişim kontrollü (ACL) ve yalnızca kimlik taşıyan bir Redis.
590	
591	**Karşılaştırma**
592	
593	| Ölçüt | A: Postgres merkezli | B: Postgres + Redis |
594	|---|---|---|
595	| Kalıcı bağımlılık | 1 | 2 |
596	| Kuyruğa alma ile durum geçişi | Kampanya satırı iş kaydıdır; worker aynı Postgres'te genişletir (outbox yok) | Outbox + aktarıcı + mutabakat |
597	| Dashboard tutarlılığı (R20c) | Kuyruk durumu = dashboard durumu; tek sorgu | Redis ile Postgres arasında fark olabilir |
598	| Global 100/sn | Postgres'te GCRA satırı | Redis'te Lua ile GCRA |
599	| Garantilerin testi | Her biri gerçek Postgres'te test edilen bir SQL ifadesi | Redis ve aktarıcı da testlere girer |
600	| Kurulum riski (R42) | Düşük | Orta (Redis kalıcılığı) |
601	| Büyük ölçeğe geçiş | Kuyruğun Kafka'ya taşınması gerekir | Daha yakın |
602	
603	## 9. Insider ölçeğine büyüme
604	
605	**Bugünkü tavan:** Kanal başına 100/sn, kanal başına günde yaklaşık 8,6 milyon mesaj eder. Tek kiracı için "günde milyonlarca mesaj" bu tasarımla gönderilebilir. 1 milyon alıcılık bir kampanya 100/sn'de yaklaşık 2,8 saat sürer; hızlanmak için daha fazla sağlayıcı hesabı/rotası gerekir.
606	
607	**Büyüme adımları** (ihtiyaç doğdukça):
608	
609	1. **Büyük kampanyalar:** Kitle, devam ettirilebilir parçalarla oluşturulur (`user_id` üzerinden imleç, kampanyada saklanır). Kiralar ve slotlar partilenir; sayılar `campaign_stats` sayaçlarından gelir.
610	2. **Günde milyonlarca mesaj:** `messages` günlük bölümlenir; temizlik `DELETE` yerine bölüm düşürülerek yapılır. Sayımlar replikadan okunur; worker'lar LISTEN/NOTIFY ile uyandırılır.
611	3. **Çok kiracı:**
612	   - Her tabloda `tenant_id` ve satır düzeyinde güvenlik.
613	   - İç içe limitler: sağlayıcı tavanı içinde kiracı kotası; kiralama kiracılar arasında adil sırayla yapılır.
614	   - Kiracı başına LLM kotası.
615	4. **Tek Postgres'in ötesi:**
616	   - Outbox'tan (kiracı, kanal) anahtarlı Kafka'ya; durumsuz göndericiler; Redis GCRA.
617	   - Kitleler CDP'nin sütun tabanlı deposundan gelir.
618	   - Teslim raporları webhook ile alınır.
619	
620	**Hep aynı kalanlar:** idempotency anahtarı, korunan (fenced) geçişler, DSL derleyicisi, LLM doğrulaması, anlık görüntü tabanlı durum. Bugün yalnızca dağıtıcı arayüzü ve limitleyici anahtarı bu geçişi engellemeyecek biçimde tutulur.
621	
622	## 10. Teslim garantileri: kayıp ve çift gönderim senaryoları
623	
624	Bir kampanya içinde mesajın kaybolmasına ya da iki kez gitmesine karşı dört katman var:
625	
626	1. Veritabanındaki tekil kısıtlar.
627	2. Durum geçişlerinin yalnızca beklenen durumdan yapılması (CAS).
628	3. Worker'ın sonucu yalnızca kirası hâlâ kendisindeyse yazabilmesi (kira token'ı).
629	4. Sağlayıcının aynı anahtar ve aynı içerikle gelen mesajı ikinci kez kabul etmemesi.
630	
631	Her senaryo R45 kapsamında en az bir testle doğrulanır; test adları S kimliğini taşır.
632	
633	Dördüncü katman bizim yazdığımız ve sistemle aynı Postgres'i paylaşan mock-provider'dır. Çift gönderimi yalnızca bu katmanın önlediği satırlar "yalnızca idempotent sağlayıcıyla" notunu taşır (K8). Tablolar 2026-11-29'daki bağımsız tasarım incelemesinden sonra güncellendi (DECISIONS.md, B1–B15).
634	
635	**Onay ve gönderim**
636	
637	| ID | Senaryo | Risk | Neyle karşılanıyor | Sonuç |
638	|---|---|---|---|---|
639	| S1 | "Gönder" çift tıklanır ya da istek ağda tekrarlanır (aynı `Idempotency-Key`) | Çift | İkinci istek ilkinin commit'ini bekler, aynı 202'yi döner (D13) | Tek gönderim |
640	| S2 | Gönder farklı anahtarla ya da iki sekmeden aynı anda gelir | Çift | `approved → sending` geçişi yalnızca bir kez başarılı olur, diğeri 409 alır (D8) | Tek gönderim |
641	| S3 | Kitle oluşturma iki kez çalışır (varsayımsal) | Çift | Tekil kısıtlar + `ON CONFLICT DO NOTHING` (D3) | Satır çoğalmaz |
642	| S4 | Aynı kampanya iki kez ya da aynı anda onaylanır | — (onay mesaj göndermez) | `draft → approved` bir kez olur; ikinci istek 409 alır ya da ilk yanıt tekrarlanır | Tek onay |
643	| S5 | A sekmesi onaylar, B sekmesi düzenler (ve yeniden onaylayabilir), A eski sayfadan gönderir | Onaylanmamış içerik gider | Her değişiklik `campaigns.version`'ı artırır ve kampanyayı `draft`'a döndürür. Gönder isteği onaylanan sürümü taşır, CAS bu sürümle yapılır; B yeniden onaylamış olsa da A'nın isteği 409 alır (D8, D13) | A'nın isteği gönderim yapmaz |
644	| S6 | B düzenlerken A eski sürümü onaylar | Onaylanmamış içerik gider | Onay isteği kampanya sürümünü taşır; sürüm koşulu zorunludur, uyuşmazsa 409 (D8, D13) | Onay olmaz |
645	| S7 | İki sekmede aynı içerik düzenlenir | Bir düzenleme sessizce ezilir | `If-Match`: eski sürümle kayıt 409 alır (D13) | Ezilme olmaz |
646	| S8 | Gönderim başladıktan sonra düzenleme | Mesajlarda karışık içerik | Düzenleme 409 alır; mesajlar değişmez sürümden render edilir (R13b) | İçerik sabit |
647	| S9 | API gönder transaction'ının ortasında, ya da worker genişletmenin ortasında çöker | Kayıp / çift | Durum geçişi, dondurulan kitle ve idempotency kaydı aynı transaction'da; istemci aynı anahtarla tekrar dener. Genişletme kampanya başına tek transaction'dır; yarıda kalırsa geri alınır, `expanded_at` boş kalır ve başka bir worker baştan yapar | Tutarlı |
648	| S10 | Tamamlanmış kampanya yeniden gönderilmek istenir | Çift | `completed` durumundan çıkış yok; 409 | Gönderim olmaz |
649	| S11 | İki kullanıcı kaydı aynı telefonu ya da e-postayı paylaşır | Çift | (kampanya, kanal, normalize adres) tekil kısıtı (D3, Y8) | Adrese tek mesaj |
650	
651	**Worker ve dağıtım**
652	
653	| ID | Senaryo | Risk | Neyle karşılanıyor | Sonuç |
654	|---|---|---|---|---|
655	| S12 | Worker mesajı kiralar, HTTP isteğini göndermeden ölür | Kayıp | Kira 30 sn'de dolar, mesaj yeniden kiralanır (D1) | Gecikmeyle gider |
656	| S13 | Worker isteği gönderir, yanıt gelmeden ölür | Çift | Mesaj yeniden kiralanır (`crash_count` artar); aynı anahtar ve aynı baytlarla gönderilir; mock ilk kabulü tekrarlar (D3) | Tek kabul, `sent` (yalnızca idempotent sağlayıcıyla, K8) |
657	| S14 | Worker yanıtı alır, sonucu yazmadan ölür | Çift | S13 ile aynı | Tek kabul (yalnızca idempotent sağlayıcıyla, K8) |
658	| S15 | Takılan ("zombi") worker uyanıp eski sonucu yazar | Yanlış durum / çift sayım | Yazım kira token'ına bağlı: eski token hiçbir satırı güncellemez, sonuç atılır; metrik commit'ten sonra artar (D1, D12) | Durum bozulmaz |
659	| S16 | Zombi worker ile yeni worker aynı mesajı aynı anda gönderir | Çift | Mock anahtarı alır almaz ayırtır; ikinci istek 409 ("işleniyor") ya da ilk kabulün tekrarını alır (D3) | Tek kabul (yalnızca idempotent sağlayıcıyla, K8) |
660	| S17 | İki worker aynı mesajı kiralamaya çalışır | Çift | Tek `UPDATE … FOR UPDATE SKIP LOCKED` (D1) | Yalnızca biri alır |
661	| S18 | Sağlayıcı 30 sn'lik kiradan uzun süre yanıt vermez | Çift | HTTP zaman aşımı (5 sn) kiradan kısa; kira dolup başka bir worker mesajı alsa bile aynı anahtarı kullanır | Tek kabul (yalnızca idempotent sağlayıcıyla, K8) |
662	| S19 | SIGTERM (deploy, `docker compose restart`) | Kayıp | Yeni kiralama durur, gönderilmemiş kiralar bırakılır, uçuştaki istekler en fazla 10 sn içinde biter; bitmezse kira dolar (R35a) | Kayıp olmaz |
663	| S20 | Kiralama transaction'ı commit'ten önce ölür | Kayıp | Transaction geri alınır, mesaj `pending` kalır | Kayıp olmaz |
664	| S21 | Retry'da içerik farklı render edilir (ör. abonelikten çıkma token'ı yeniden üretilir) | Kayıp (mock 422 döner) | Render değişmez sürüm ve anlık görüntüden bir kez yapılıp saklanır; token mesaj kimliğinden HMAC ile türetilir (D3, D15). Yine de olursa `failed(payload_mismatch)` olur ve metrikle görünür (D4) | Aynı baytlar |
665	| S22 | Worker slot ayırtıp çöker | — | Slot boşa gider; mesaj kira dolunca yeniden kiralanır (D2) | Yalnızca verim düşer |
666	| S37 | Slot beklemesi kiradan uzun sürer (çok worker, büyük parti) | Çift | Slotun zamanı kiranın bitişinden sonraysa worker mesajı bırakır (D2) | Mesaj tek worker'da işlenir |
667	| S38 | Mesajla ilgisiz bir çökme döngüsü (OOM, yanlış ayar) | Kayıp | Yalnızca kirası dolan mesaj yeniden kiralanınca `crash_count` artar; normal kiralama, retry ve temiz bırakma saymaz. Çökme sağlayıcı deneme sayısını artırmaz (D1) | Sınırlı: yalnızca çökme anında kiralı olan mesajlar sayaç alır; art arda 5 çökme yaşayan mesaj belirsiz sonuç kuralına girer (D4) |
668	| S39 | Mesaj satırı yeniden oluşturulur (ör. ileride eklenecek bir "yeniden gönder" özelliği) | Çift | Mesaj kimliği (kampanya, kanal, alıcı) üzerinden UUIDv5; abonelikten çıkma token'ı mesaj kimliğinden HMAC. Anahtar da baytlar da değişmez; mock ilk kabulü tekrarlar (D3, D15) | Tek kabul (yalnızca idempotent sağlayıcıyla, K8) |
669	
670	**Sağlayıcı ve 429**
671	
672	| ID | Senaryo | Risk | Neyle karşılanıyor | Sonuç |
673	|---|---|---|---|---|
674	| S23 | Sağlayıcı mesajı kabul eder ama yanıt zaman aşımına uğrar | Çift | Aynı anahtarla retry → ilk kabulün tekrarı → `sent` (D3) | Tek kabul (yalnızca idempotent sağlayıcıyla, K8) |
675	| S24 | Kabulden önce 5xx | Kayıp | Geçici hata sayılır, backoff ile yeniden denenir (D4) | Gider |
676	| S25 | 429 | Kayıp | `Retry-After`'a uyulur, retry de slot alır; toplam bekleme en fazla 5 dk. Kendi hızımız 90/sn olduğu için sağlayıcının 100/sn sınırından gelen 429 beklenmez (D2, D4). | Gider |
677	| S26 | Bağlantı reddedilir (sağlayıcı kapalı) | Kayıp | İstek hiç gitmediği için güvenle tekrar denenir. Bağlantı hatası da deneme sayılır, backoff büyür; ilk hatadan son denemeye 50–75 sn (D4) | 30 sn'lik kesintide gider |
678	| S27 | 400/422 kalıcı hata | — | `failed(rejected)`; tekrar denenmez. Aynı anahtara farklı içerik 422'si ayrı tutulur: `failed(payload_mismatch)` (D4) | Gönderilmez, dashboard'da görünür |
679	| S28 | Denemeler tükenir ve en az biri belirsizdi (ya da mesaj kiradayken çöktü) | Kayıp / çift | Belirsiz sonuç kuralı (D4): anahtar sağlayıcıda sorgulanır. Kabul edilmişse `sent`; kayıt yoksa `failed(exhausted)`; sorgu başarısızsa ya da sonuç belirlenemiyorsa `failed(outcome_unknown)` | Belirsizlik görünür |
680	| S29 | mock-provider yeniden başlar | Çift | Anahtar deposu Postgres'te, kalıcı (D3) | Tekilleştirme sürer |
681	| S30 | mock-provider anahtarı ayırttıktan sonra, kabulü yazmadan çöker ya da takılır | Kayıp / çift | "İşleniyor" rezervasyonu 30 sn'de düşer; mesaj kabul edilmemiş sayılır ve aynı anahtarla yeniden denenir. Kabul yazımı rezervasyon token'ıyla korunur: geç kalan ilk istek kabul yazamaz, 409 alır (D3) | Gider, tek kabul |
682	
683	**Servisler, veritabanı ve izin**
684	
685	| ID | Senaryo | Risk | Neyle karşılanıyor | Sonuç |
686	|---|---|---|---|---|
687	| S31 | Postgres kısa süre erişilemez | Kayıp / çift | API `/readyz`'de 503 döner; worker sonucu kira bitene kadar yazmayı dener; olmazsa mesaj yeniden kiralanır ve aynı anahtarla gönderilir (R35e) | Tutarlı (çift gönderime karşı yalnızca idempotent sağlayıcıyla, K8) |
688	| S32 | API, gönderim sürerken yeniden başlar | — | Dağıtım worker'da yapılır, API'ye bağlı değil | Etkisiz |
689	| S33 | `migrate-seed` her `up`'ta yeniden çalışır | Çift | Seed idempotent; zaman kaydırma yalnızca olay tablosunu değiştirir, mesajlara dokunmaz (D11) | Etkisiz |
690	| S34 | Host saatleri birbirinden farklı | Kayıp / çift | Zamanlama, kira ve slotlar DB saatiyle, tek kaynaktan (`app_now()`) hesaplanır (D9) | Etkisiz |
691	| S35 | Tarayıcı yenilenir ya da SSE bağlantısı kopar | — | Gönderim sunucu tarafında sürer; SSE yeniden bağlanır (D7) | Etkisiz |
692	| S36 | İzin onaydan sonra kaldırılır | Yanlış alıcı | İzin gönderim anında yeniden kontrol edilir → `skipped(no_consent)` (R6c) | Gitmez |
693	
694	### Karşılanmayan ve açık noktalar
695	
696	| ID | Nokta | Etki | Durum |
697	|---|---|---|---|
698	| K1 | Sağlayıcı 429'da çok büyük bir `Retry-After` dönerse mesaj sınırsız bekler | Kampanya saatlerce bitmez | Düzeltildi (D4): `Retry-After`'a uyulur; ilk denemeden itibaren toplam bekleme 5 dk'yı aşacaksa mesaj `failed(exhausted)` olur |
699	| K2 | mock-provider anahtarı ayırtıp kabulü yazmadan çökerse anahtar her denemede 409 alır | Denemeler 409'la tükenir; anahtar sorgusu "işleniyor" döner ve mesaj teslim edilmeden `failed(outcome_unknown)` olur (belirsiz sonuç kuralı, D4) | Düzeltildi (D3): rezervasyon 30 sn'de düşer; geç kalan kabul rezervasyon token'ıyla engellenir (S30) |
700	| K3 | Slot beklemesi kiradan uzun sürerse mesaj iki worker'da işlenir | Çift gönderimi yalnızca sağlayıcının tekilleştirmesi önler | Düzeltildi (D2): slot kiranın bitişinden sonraya düşerse mesaj bırakılır (S37) |
701	| K4 | Deneme sayısı kiralamada artıyor; mesajla ilgisiz bir çökme döngüsü masum mesajları `failed` yapar | Görünür kayıp | Düzeltildi (D1). İlk düzeltmedeki kiralama sayacı retry'ları ve temiz bırakmaları da sayıyordu (B1). Şimdi `attempts` her sınıflandırılmış sonuçta, `crash_count` yalnızca kirası dolan mesajda artar (S38) |
702	| K5 | Mesaj UUID'si rastgele; satır yeniden oluşturulursa yeni anahtar doğar | İleride eklenecek bir "yeniden gönder" özelliğinde çift gönderim | Düzeltildi (D3): mesaj kimliği deterministik, UUIDv5 (S39) |
703	| K6 | Kampanyalar arası tekrar yok (Y8); farklı anahtarla iki kez oluşturulan kampanya da buna dahil | Aynı içerik aynı kişiye iki kez gidebilir | Bilinçli kapsam; README'ye |
704	| K7 | Yaklaşık 50 sn'yi aşan sağlayıcı kesintisi (retry ufku 50–75 sn) | Mesajlar `failed(exhausted)` olur, kendiliğinden yeniden kuyruğa girmez | Bilinçli sınır; README'ye |
705	| K8 | Gerçek sağlayıcı idempotency desteklemezse | Zaman aşımından sonra yapılan retry çift gönderebilir | Bilinçli kapsam (gerçek sağlayıcı yok; yol D3/D4'te yazılı); README'ye |
706	| K9 | Ortam varsayımları: izin kontrolü ile gönderim arasındaki kısa yarış (slot beklemesi kadar; normalde 1 sn'nin altında, en fazla kira süresi); Postgres'te `fsync` ve `synchronous_commit` açık; operatör tarafında çift teslim; aynı kişinin farklı adresleri | Kontrol dışı ya da varsayıma bağlı | README'ye |
707	
708	K6–K9, README yazıldığında "Bilinen sınırlamalar" bölümüne taşınacak; README henüz yok.
709	
````

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/README.md"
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
32	- Ayarlar: `LLM_MODEL` (varsayılan `claude-opus-5-5`), `LLM_EFFORT` (`low`), `LLM_REFUSAL_FALLBACK` (`on`: reddedilen istek sunucu tarafında yedek modelle yanıtlanır; beta alanı canlı doğrulanamadı, API reddederse `off` yapın).
33	- **Mock senaryoları:** Brief'in sonuna `[mock:<senaryo>]` eklenir (varsayılanı `MOCK_LLM_SCENARIO` belirler); senaryo o kampanyanın her üretiminde tekrarlanır. Tam liste: [docs/api.md](docs/api.md).
34	  - **Kitle:** `[mock:invalid_json_once]` onarımı, `[mock:rate_limited_once]` `retry-after`'a uyan retry'ı, `[mock:sql_injection]` şehir değerine SQL koyan bir çıktının reddedilmesini, `[mock:uninterpretable]` "yorumlanamadı" yanıtını gösterir.
35	  - **İçerikte doğruluk uyarıları (R12):**
36	    - `[mock:wrong_discount]`: içerik brief'te olmayan bir indirim oranı (%50) yazar. İçerik bölümünde "brief'te olmayan bir oran var: %50" uyarıları görünür; brief'te bir oran varsa (örneğin %30), o oranın metinde olmadığı uyarısı da gelir.
37	    - `[mock:invented_link]`: gövdeye brief'te olmayan bir bağlantı koyar; "brief'te olmayan bir bağlantı var" uyarısı görünür.
38	  - **İçerik akışı:**
39	    - `[mock:sms_too_long_once]`: sınırı aşan ilk taslak atılır ve onarılır.
40	    - `[mock:stream_error_once]`: akış ortasında hata gelir; taslak atılır ve yeniden denenir.
41	    - `[mock:cut]`: akış kopar; denemeler bitince hata ve "Tekrar dene" görünür.
42	    - `[mock:slow_thinking]`: ilk metin gelmeden geçen süre sayılır; yaklaşık 100 sn sonra zaman aşımı gelir.
43	
44	    Akış senaryoları kitle adımını etkilemez.
45	- **Doğruluk uyarıları:**
46	  - Uyarılar kaydı engellemez; onaydan önce kabul edilir.
47	  - Yüzde yazımları aynı değer sayılır: `%30`, `% 30`, `30%`, `30 %` ve `yüzde 30`. Brief'te %30 varken içerikteki "yüzde 30" uyarı vermez, "%50" verir.
48	  - Yazıyla yazılmış sayılar ("yüzde otuz") tanınmaz; böyle bir oran uyarısız geçer.
49	- **İçerik ayarları:**
50	  - `SMS_FOOTER` (boş): SMS'e kendi satırında eklenir ve 160 karaktere sayılır.
51	  - `PUBLIC_BASE_URL` (`http://127.0.0.1:8088`): e-postadaki abonelikten çıkma bağlantısının adresi. Bağlantı `/abonelik-iptal/<token>` demo sayfasına gider; sayfa şimdilik yalnızca bilgi verir.
52	  - `UNSUBSCRIBE_HMAC_KEY`: bağlantı token'ının anahtarı. Demo değeri vardır; gerçek kullanımda değiştirin.
53	  - `MOCK_LLM_CHUNK_DELAY_MS` (`80`): mock akışında parçalar arasındaki gecikme.
54	- **Mock'un sınırları:** Bir model değildir; birkaç Türkçe kalıp tanır (şehir, "son N gün/hafta/ay", sepet, alışveriş yapan ya da yapmayan, dil, kanal). Yaş, cinsiyet gibi ifade edilemeyen ölçütleri uyarı olarak listeler; hiçbir ölçüt bulamadığı brief'te kural uydurmaz.
55	
56	## Gönderim ve hız sınırı
57	
58	Kampanya sayfasında akış şu sırayla ilerler: kitle, içerik, onay, gönder, canlı dashboard.
59	
60	- **Onay:** Varsa her uyarı tek tek işaretlenir ve kısa bir gerekçe yazılır. Onay, kitleyi, içeriği, kanalları ve SMS altbilgisini kilitler; sonraki bir düzenleme onayı kaldırır.
61	- **Gönder:** Kanal bazında kişi sayılarıyla bir kez daha sorulur. İstek hemen döner, mesajları worker ardından kuyruğa alır; dashboard o kısa anda "Mesajlar kuyruğa alınıyor…" der. Gönderim başlayınca kampanya düzenlenemez.
62	- **Dashboard:** Her kanalda kuyrukta, işleniyor, tekrar denenecek, gönderildi, başarısız ve atlandı sayılarını, ilerlemeyi ve iki hızı gösterir:
63	  - **İstek/sn:** sağlayıcıya giden her istek, tekrar denemeler dahil. Hız sınırının saydığı budur; sınır kanal başına saniyede 90'dır (`SEND_RATE_PER_SECOND`).
64	  - **Gönderildi/sn:** sağlayıcının kabul ettiği mesajlar. Mock sağlayıcı bilerek hata ürettiği için (%5 5xx, %3 429, %1 kabulden sonra zaman aşımı) yaklaşık 82 görünür.
65	
66	### Demo: hız sınırını görmek
67	
68	Örnek brief yaklaşık 400 mesaj üretir ve birkaç saniyede biter. Hız sınırını görmek için binlerce kişiyi seçen bu brief'i kullanın:
69	
70	> Türkçe konuşan ve son 6 ayda alışveriş yapan kullanıcılara SMS ve e-posta ile %10 indirim duyurusu gönder.
71	
72	Mock LLM bunu "dil Türkçe ve son 180 günde en az bir alışveriş" kuralına çevirir: 2.405 kişi, SMS 1.607 ve e-posta 1.788 mesaj. Kitleyi çıkarın, içeriği üretin, onaylayın ve gönderin. Gönderim yaklaşık 35 sn sürer. İlk 20–22 sn'de dashboard her kanalda saniyede yaklaşık 90 istek ve 80'in üstünde gönderildi gösterir; kalan süre, son tekrar denemelerin bekleme süresidir.
73	
74	### Gönderim bitince iki kontrol
75	
76	```bash
77	make send-check CAMPAIGN=<kampanya-id>
78	```
79	
80	Kampanya kimliği sayfanın adresindedir (`/kampanyalar/<kampanya-id>`). Komut kanal başına şunları yazar:
81	- **Kayıp ya da çift yok:** dashboard'daki "gönderildi" sayısı, mock sağlayıcının kabul ettiği mesaj sayısına eşit. Hiçbir adres ve hiçbir idempotency anahtarı iki kez kabul edilmemiş.
82	- **"Çok hızlı" 429 yok:** sağlayıcının kendi hız sınırından gelen 429 sayısı 0. Sağlayıcının bilerek ürettiği rastgele 429'lar ayrı sütunda gösterilir; bunlar beklenir ve her biri bekleme süresinden sonra yeniden denenir.
83	- **Diğer kontroller:** sağlayıcıya gelen her isteğin worker'da bir deneme kaydı var; herhangi bir 1 saniyede 100'den fazla istek yok.
84	
85	Bir kontrol tutmazsa komut 1 ile çıkar. `make api-smoke` aynı kontrolleri örnek ve demo brief için kendiliğinden yapar.
86	
87	**Mock sağlayıcının ayarları** (`.env.example`):
88	- `MOCK_PROVIDER_5XX_PERCENT`, `MOCK_PROVIDER_429_PERCENT`, `MOCK_PROVIDER_TIMEOUT_PERCENT`: bilerek üretilen hata oranları (5, 3, 1).
89	- `MOCK_PROVIDER_LATENCY_MS`: gecikme aralığı (`50-500`).
90	- `MOCK_PROVIDER_RATE_LIMIT`: kendi sınırı (100/sn).
91	- `MOCK_PROVIDER_SEED`: hataların tohumu; aynı tohumla aynı istek aynı hatayı alır.
92	
93	## Komutlar
94	
95	```bash
96	make help
97	```
98	
99	| Komut | İş |
100	|---|---|
101	| `make up` / `make down` | Yığını başlatır / durdurur |
102	| `make reset` | Yığını durdurur ve veritabanını siler |
103	| `make logs` | Logları izler (`make logs SERVICE=api`) |
104	| `make test` | Bütün testleri container içinde, internetsiz koşar |
105	| `make lint` | Go, TypeScript/Vue ve GitHub Actions linter'ları |
106	| `make api-smoke` | Örnek ve demo brief'i çalışan yığında, nginx üzerinden API'ye koşar; onay, gönder ve iki kontrol dahil. Sonda bütün seed'e gönderin 500 ms içinde döndüğünü ölçer (R14a) |
107	| `make send-check CAMPAIGN=<id>` | Biten bir gönderimi mock sağlayıcının kayıtlarıyla karşılaştırır |
108	| `make verify` | Faz sonu doğrulaması: lint, test, yığının sağlığı ve API smoke testi; ilk hatada durur |
109	| `make secrets-scan` | gitleaks ile git geçmişi ve commit'lenebilecek dosyalar |
110	
111	## Geliştirme
112	
113	Klonladıktan sonra bir kez:
114	
115	```bash
116	make hooks
117	```
118	
119	Bu komut git pre-commit hook'unu kurar: her commit'te staged dosyalar ve `ai-sessions/` gitleaks ile taranır (Docker'da). CI her push ve PR'da `make lint`, `make test`, compose smoke testi ve `make secrets-scan` koşar.
120	
121	Mimari ve kararlar: [docs/architecture.md](docs/architecture.md), [DECISIONS.md](DECISIONS.md).
122	
````

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/CLAUDE.md"
}
```

#### Araç sonucu

````
1	# CLAUDE.md — Smart Campaign Composer
2	
3	Pazarlamacının doğal dille yazdığı kampanya isteğini Claude ile hedef kitleye ve SMS/e-posta içeriğine çeviren, onaya sunan ve gönderimi canlı izleten sistem (Insider One case çalışması). Kaynaklar: [docs/case-brief.md](docs/case-brief.md) (case metni), [docs/requirements.md](docs/requirements.md) (R1–R61, Y1–Y25), [DECISIONS.md](DECISIONS.md) (D0–D18), [docs/architecture.md](docs/architecture.md).
4	
5	## Çalışma kuralları
6	
7	- İş fazlara bölünür; her fazın hedefini kullanıcı yazar. Fazın dışına çıkma.
8	- Bir faz ancak kullanıcı `/phase-close` çalıştırınca biter. Fazı kendiliğinden bitmiş ilan etme: "Faz N tamamlandı" deme, faz tag'i atma, faz kaydını kapatma. Kalanları ve durumu söyle; kapanışı kullanıcıya bırak.
9	- Kararları kullanıcı verir. Açık noktalarda bir öneri ve bir alternatif sun; yalnızca case metni ile kullanıcının beklentileri çeliştiğinde soru sor.
10	- Commit ve push yalnızca kullanıcı isteyince. Commit mesajı İngilizce ve yalnızca ASCII (R41); `commit-gate` hook'u bunu denetler.
11	- Gizli bilgi yazma: gerçek `.env` okunmaz (izin kuralı), log ve dışa aktarımlarda key, şifre, e-posta, telefon ve yerel yol bulunmaz (R50).
12	- Bir şeyin çalıştığını varsayma; komutla ya da testle göster.
13	
14	## Bitti tanımı
15	
16	Bir değişiklik ancak ikisi birden sağlanınca bitti sayılır:
17	
18	1. **`/verify` yeşil:** lint, test, yığının sağlığı ve API smoke testi geçer. Testi henüz yazılmamış bir adım "yok" görünebilir. Claude aynı betiği `make verify` ile çalıştırır; `/verify` skill'ini kullanıcı başlatır.
19	2. **Dokümanlar ve kararlar güncel:** değişikliğin dokunduğu her yer aynı değişiklikte güncellenir.
20	   - Davranış ya da tasarım değiştiyse: ilgili karar `DECISIONS.md`'de (yeni karar ya da revizyon, alternatifiyle) ve `docs/architecture.md`'de.
21	   - Komut, dizin ya da araç değiştiyse: README ve CLAUDE.md.
22	   - Gereksinim durumları (`docs/requirements.md`): faz kapanışında, kanıtla.
23	
24	Biri eksikse "bitti" denmez; eksik olan açıkça söylenir.
25	
26	## Dil kuralları (R41)
27	
28	- Türkçe: README, DECISIONS.md, `docs/`, CLAUDE.md, skill ve subagent dosyaları, arayüz metinleri.
29	- İngilizce: kod, kod yorumları, loglar, commit mesajları, Makefile help, `.env.example` yorumları.
30	- API hataları makine kodu + İngilizce geliştirici mesajı döner; Türkçe metni arayüz üretir (Y24).
31	
32	## Dizin haritası
33	
34	```
35	backend/                 Go modülü (scc); Dockerfile bağlamı repo köküdür
36	  cmd/scc                api | worker | migrate-seed
37	  cmd/mock-provider      SMS/e-posta sağlayıcı taklidi
38	  cmd/mock-llm           Anthropic Messages API taklidi
39	  cmd/probe              distroless healthcheck istemcisi
40	  cmd/scrub, cmd/docscheck  geliştirici araçları (R50d, R49b)
41	  internal/config        env kayıt defteri: env'i okuyan tek yer
42	  internal/db            bağlantı bilgisi ve havuz; PG* ortam ayarları sıfırlanır
43	  internal/httpx         sunucu, health, graceful shutdown, hata zarfı, Retry-After okuma
44	  internal/logx          slog kurulumu; kimlik bilgisi ve kişisel veri maskeleme (R36e)
45	  internal/api           istek kapısı (Host, Origin, JSON, Idempotency-Key, gövde sınırı), kampanya uçları, SSE
46	  internal/worker        worker: genişletme (200 ms), dağıtım döngüleri, finalizer (1 sn), idempotency temizliği (60 sn), HTTP yüzeyi
47	  internal/apperr        hata kodu kayıt defteri ve HTTP durumları (Y24)
48	  internal/jsonx         ham bayt kontrolleri, JSON Schema doğrulaması, Claude'a giden şemanın ayıklanması, akan JSON'dan metin alanları (FieldStream)
49	  internal/segment       segment.v1: alan kayıt defteri, doğrulayıcı, derleyici (parametreli SQL), sayım
50	  internal/content       içerik: şablon ve değişkenler, tek geçişli render, en kötü durum ve sınırlar, R12 doğruluk uyarıları, abonelik bağlantısı, gönderilecek mesajın render'ı (Message)
51	  internal/campaign      kampanya durum makinesi, CAS'lı depo, servis; kitle ve içerik üretimi, önizleme, hazır olma, onay, gönder, genişletme (Expand), finalizer
52	  internal/dispatch      gönderim hattı: kitleyi dondurma (Freeze) ve kuyruğa alma (Enqueue), mesaj durum makinesi, kiralama, hazırlık, GCRA slotları, D4 sınıflandırma ve backoff, token'lı sonuç ve deneme yazımı, belirsiz sonuç sorgusu
53	  internal/provider      worker'ın sağlayıcı istemcisi (yalnızca mock-provider adresi; yanıt sınırı, kendiliğinden yeniden gönderim kapalı)
54	  internal/idem, live, ids  Idempotency-Key kayıtları ve temizliği; durum anlık görüntüleri (kanal hızları dahil) ve SSE hub'ı; UUID üretimi
55	  internal/mockprovider  mock sağlayıcı: rezervasyon, deterministik hatalar, kendi hız sınırı, durum ve inceleme uçları
56	  internal/mockllm       mock-llm: gerçek API'nin istek denetimleri, JSON ve SSE yanıtları, Türkçe kitle ve içerik beyni, `[mock:<senaryo>]` senaryoları
57	  internal/llmprovider   LLM sağlayıcı seçimi (auto | mock | claude)
58	  internal/llm           Messages API istemcisi (Go SDK v2; ortamdan okumaz), adım döngüsü (retry, onarım, ≤ 5 çağrı), akışlı çağrı ve zamanlayıcıları (stream.go), prompts/
59	  internal/textx         NFC, rune sayımı, Türkçe harf katlama (FoldKey), SMS kodlama bilgisi
60	  internal/dbadmin       advisory lock, roller, DB yetkileri
61	  internal/migrations    goose SQL migration'ları (embed)
62	  internal/seed          deterministik seed (yalnızca tamsayı) ve zaman kaydırma
63	  internal/migrateseed   tek seferlik kurulum işi
64	  internal/devtools      scrub ve docscheck paketleri
65	  internal/testdb        test başına şablondan klon veritabanı; seed'li şablon (Seeded), saat ileri sarma (Advance, FastForward)
66	  internal/testkit       yalnızca testler: örnek ve demo brief'leri, referans SQL'i, süreç içi yığın (StartStack; worker ve mock-provider'la StartFullStack), send-check sorgusu (send_check.sql), ortak yardımcılar
67	  internal/policy        repo politika testleri (compose, Dockerfile, env, dokümanlar, hook'lar, CI)
68	  internal/skeleton      süreç içi uçtan uca iskelet testi
69	  internal/e2e           R44: örnek brief'in uçtan uca testi (StartFullStack): kitle, içerik, onay, gönderim, send-check
70	web/                     Vue 3 + TS + Vite + Pinia; nginx yapılandırması web/nginx/
71	  src/text               karakter sayacı, en kötü durum uzunluğu ve SMS bilgisi (backend'deki textx ve content ile aynı kurallar)
72	  src/api                HTTP istemcisi (Idempotency-Key, If-Match, hata zarfı), yanıt tipleri, POST yanıtı SSE okuyucusu (sse.ts), yeniden bağlanan canlı durum akışı (live.ts)
73	  src/i18n               Türkçe hata ve uyarı metinleri, etiketler; kural metni kuraldan üretilir
74	  src/stores, src/views, src/components  Pinia store'ları, ekranlar, bileşenler
75	  src/shared             Go ve Vitest'in ortak test vektörleri (text-vectors.json)
76	scripts/                 smoke.sh, api-smoke.sh, send-check.sh, verify.sh, clean-clone-check.sh, secrets-scan.sh
77	compose.yaml             yığın (proje scc); compose.test.yaml testler (proje scc-test)
78	.claude/                 izin kuralları, hook, skill ve subagent tanımları
79	.githooks/               git pre-commit: gitleaks taraması (make hooks ile kurulur)
80	.github/workflows/       CI: lint, make test, compose smoke, gizli bilgi taraması
81	ai-sessions/             temizlenmiş oturum kayıtları; .raw/ git dışı
82	```
83	
84	## Komutlar
85	
86	Host'ta yalnızca Docker ve make gerekir; Go ve Node gerekmez.
87	
88	| Komut | İş |
89	|---|---|
90	| `make help` | Hedefleri listeler |
91	| `make up` / `make down` | Yığını başlatır (healthy olana kadar bekler) / durdurur |
92	| `make reset` | Yığını durdurur ve veritabanını siler; seed sürümü değişince gerekir |
93	| `make logs SERVICE=api` | Logları izler |
94	| `make test` | Backend (race, gerçek Postgres) ve frontend testleri; internetsiz test projesi |
95	| `make lint` | golangci-lint, ESLint, vue-tsc ve workflow'lar için actionlint (`make actionlint`) |
96	| `make smoke` | Çalışan yığını host'tan kontrol eder |
97	| `make api-smoke` | Örnek brief'i çalışan yığında nginx üzerinden API'ye koşar: sayılar referans SQL'le, onay, gönderim ve `completed`; ardından demo brief'le hız sınırı; sonda bütün seed'e gönderin ≤ 500 ms olduğu (R14a); hepsinde send-check |
98	| `make send-check CAMPAIGN=<id>` | Biten gönderimi sağlayıcının kayıtlarıyla karşılaştırır: dashboard'daki gönderildi = sağlayıcının kabulü, çift yok, sağlayıcının kendi 429'u yok |
99	| `make verify` | Faz sonu doğrulaması (`/verify`): lint, test, yığın sağlığı, API smoke; ilk hatada durur |
100	| `make docs-check` / `make scrub-check` | Dokümandaki make hedefleri / ai-sessions taraması |
101	| `make hooks` | Klona git pre-commit hook'unu kurar (gitleaks, Docker'da) |
102	| `make secrets-scan` | gitleaks: git geçmişi ve commit'lenebilecek bütün dosyalar, `ai-sessions/` dahil |
103	| `make go-tidy` / `make web-lock` | `go.sum` / `package-lock.json`'ı container içinde üretir |
104	| `make psql` | Yönetici rolüyle psql |
105	
106	## Değişmez kurallar
107	
108	Her değişiklikte geçerlidir; bir kuralı bozan değişiklik bitmiş sayılmaz. Faz kapanışında code-reviewer bunları denetler.
109	
110	**Veri ve akış**
111	
112	- **LLM çıktısı doğrulanmadan kullanılmaz (R30, D5, D6).** Her yanıt önce şema doğrulamasından, sonra içerik doğrulayıcılarından geçer. Geçemeyen çıktı onarım döngüsüne (R25) ya da "yorumlanamadı" sonucuna gider; tahminle tamamlanmaz. Çıktı yalnızca veridir: hiçbir alanı SQL, şablon ya da kod olarak çalıştırılmaz. Kullanıcının elle yaptığı düzenlemeler de aynı doğrulayıcılardan geçer.
113	- **Segment yalnızca derleyiciyle SQL'e çevrilir (D5, R36c).** Derleyici kayıt defterindeki SQL parçalarını üretir; her değer bağlı parametredir (`$1`, `$2`; `as_of` dahil). LLM'den ya da kullanıcıdan gelen bir değer SQL metnine `fmt.Sprintf` ya da birleştirmeyle girmez (SQL kuran paketlerde `fmt.Sprint*` lint hatasıdır); tablo ve sütun adları beyaz listeden gelir. Sayım ve kuyruğa alma aynı koşul üreticisini kullanır. Bunun dışındaki bütün SQL de parametrelidir.
114	- **Kampanya ve mesaj durumları yalnızca durum makinesiyle değişir (D8).** Her geçiş, geçiş tablosundaki bir satıra karşılık gelir ve tek bir koşullu (CAS) `UPDATE` ile yapılır. Kullanıcı eylemlerinde koşul kampanya sürümüdür (`If-Match`); sistem geçişlerinde kira token'ı ya da durum koşuludur. `status` sütununa makinenin dışından `UPDATE` yazılmaz (`TestStatusWritesOnlyInStateMachines`: yalnızca `internal/campaign` ve `internal/dispatch`). Önce okuyup sonra ayrı bir sorguyla yazmak yarış koşuludur.
115	- **LLM metni ve alıcı verisi arayüzde escape edilmeden basılmaz (R30b).** Vue'da yalnızca metin interpolasyonu kullanılır; `v-html`, `innerHTML` ya da `insertAdjacentHTML` yoktur. ESLint'in `vue/no-v-html` kuralı hata verir.
116	
117	**Karakter limitleri ve Türkçe metin (R8, R9, Y4, D5, D15)**
118	
119	- **Birim:** NFC'ye normalleştirilmiş, render edilmiş metnin Unicode kod noktası (rune) sayısı. Sınırlar: SMS ≤ 160, e-posta konusu 1–80, gövde ≤ 5.000. Kişiselleştirmede sınır render edilmiş metne uygulanır; onayda şablon, hedef kitledeki en uzun değerle render edilerek kontrol edilir.
120	- **Neden NFC:** "ş" NFC'de tek kod noktasıdır (U+015F), NFD'de iki (`s` + U+0327). Normalleştirilmeden sayılırsa aynı metin farklı uzunluk verir. Bu yüzden bütün metin girdileri girişte NFC'ye çevrilir.
121	- **Neden rune:** Go'da `len("ş")` 2 döner (bayt), JS'te `"🌸".length` 2 döner (UTF-16 birimi); ikisi de sayım için kullanılmaz. Go'da `utf8.RuneCountInString`, JS'te `[...s].length` kullanılır; kırpma da rune sınırında yapılır. Frontend sayacı ile backend doğrulayıcı aynı test vektörlerini kullanır.
122	- **Kod noktası her zaman ekranda görülen tek "harf" değildir:** 🇹🇷 iki kod noktası, birleşik emojiler (ZWJ dizileri) daha fazlası sayılır. Bu bilinçli: case'teki "karakter"in karşılığı kod noktasıdır (Y4).
123	- **Büyük/küçük harf:** Dönüşüm Türkçe kurallarla, açık eşlemeyle yapılır (İ↔i, I↔ı); eşleştirme anahtarı `textx.FoldKey`'dir. Go'da `strings.ToLower`, `ToUpper` ve `EqualFold`, JS'te `toLowerCase()` ve `toUpperCase()` kullanılmaz; ikisi de lint hatasıdır. Nedeni: standart kurallar Türkçe değil.
124	  - Go'da `strings.ToUpper("i")` "İ" yerine "I", `strings.ToLower("I")` "ı" yerine "i" üretir.
125	  - Go'da `strings.EqualFold("İ", "i")` false döner.
126	  - JS'te `"İ".toLowerCase()` "i̇" üretir (`i` + birleşik nokta, iki kod noktası).
127	
128	  Bunlar hem eşleşmeyi hem sayımı bozar.
129	- **Kırpma:** Boşluk kümesi iki tarafta aynıdır: Go'da `textx.TrimSpace` (`unicode.IsSpace`), JS'te `trimSpace` (`src/text/count`); ortak vektörler sınar. JS'in `trim()`'i U+FEFF'yi kırpar, U+0085'i kırpmaz; ESLint hatasıdır.
130	- **GSM-7/UCS-2:** Kodlama ve SMS parça sayısı yalnızca bilgidir. ş, ğ ya da ı içeren bir SMS gerçek operatörde UCS-2'ye düşer (parça başına 70 karakter). Bu, 160 sınırını değiştirmez; arayüzde parça sayısı olarak gösterilir (R8e).
131	
132	**Testler**
133	
134	- **Testler gerçek ağa çıkmaz (R27b, D9).** `make test` internetsiz `sandbox` ağında koşar. LLM ve sağlayıcı yerine mock'lar kullanılır; test projesinde API key yoktur. `TestSandboxHasNoEgress` bunu doğrular. Gerçek Claude'a giden bir deneme `make test`'in parçası olamaz.
135	
136	**Çalışma ortamı (D16, D17)**
137	
138	- Host'a yalnızca `web` yayınlanır, yalnızca `127.0.0.1`'e. Postgres ve diğer servislerin portu yok.
139	- Ağlar: `core` internetsiz (bütün servisler); `edge` yalnızca web ve api. Worker gerçek bir sağlayıcıya ulaşamaz.
140	- DB rolleri: `scc_migrator` (DDL, yalnızca migrate-seed), `scc_app` (api, worker), `scc_mock` (yalnızca `mock_provider` şeması). Zaman kararları `clock.app_now()` ile verilir (D9).
141	- Env yalnızca `internal/config` üzerinden okunur; `os.Getenv` başka yerde lint hatasıdır.
142	- Her harici imaj index digest'iyle sabittir; `platform:` kullanılmaz.
143	
144	## Değişiklik tarifleri
145	
146	**Yeni ortam değişkeni**
147	1. `backend/internal/config/config.go` kayıt defterine ekle: ad, varsayılan, secret mi, okuyan servisler, açıklama.
148	2. compose.yaml'da yalnızca okuyan servislerin `environment:` bölümüne `${AD:-varsayılan}` olarak ekle.
149	3. `.env.example`'a boş değerle ve İngilizce yorumla ekle.
150	4. `make test`: `internal/policy` eşleşme testleri üçünü karşılaştırır.
151	
152	**Yeni migration**
153	1. `backend/internal/migrations/0000N_ad.sql`, `-- +goose Up` ile; yalnızca ileri. Fonksiyon gövdelerini `StatementBegin/End` ile sar.
154	2. Yetkileri açıkça ver (varsayılan yetki yok). `backend/internal/dbadmin/dbadmin_test.go` içindeki yetki matrisine yeni tabloyu ekle; eklenmezse test kırılır.
155	3. Seed verisini değiştiriyorsan `seed.Version`'ı artır, altın digest'i güncelle; mevcut volume için `make reset` gerekir.
156	
157	**Yeni segment alanı**
158	1. `backend/internal/segment/registry.go`'ya alanı, tipini ve operatörlerini ekle; `schema.go`'ya şema dalını, `compile.go`'ya SQL parçasını (değerler yalnızca `b.Arg`) yaz.
159	2. Doğrulama, derleme ("SQL'de değer yok") ve gerekiyorsa referans sayım testlerini genişlet.
160	3. Arayüzde `web/src/i18n/tr.ts`'teki `conditionText`'e Türkçe satırı ekle.
161	4. `docs/api.md` (PUT /segment) ve DECISIONS D5'i güncelle.
162	
163	**Yeni API hata kodu**
164	1. `backend/internal/apperr` kayıt defterine kodu ve HTTP durumunu ekle (alan kodu ise `FieldCodes`'a).
165	2. `docs/api.md` hata tablosuna ve `web/src/i18n/errors.ts`'e Türkçe metni ekle; `TestErrorCodesDocumented` üçünü karşılaştırır.
166	
167	**Yeni prompt sürümü**
168	1. `backend/internal/llm/prompts/<adım>.vN.txt` yeni dosya olarak eklenir; eski sürüm değişmez (`llm_calls` her çağrıyı sürümüyle anar).
169	2. `llm` paketine sürüm sabitini ekle, adımı (`campaign.SegmentStep` ya da `campaign.ContentStep`) ona geçir. Giden isteği segmentte golden request testi (`TestGoldenSegmentRequest`), içerikte `TestContentRequestCarriesToneAndNoPersonalData` doğrular. Yayımlarken özetini `TestPublishedPromptsDoNotChange`'e ekle.
170	
171	**Yeni mock-llm senaryosu**
172	1. `backend/internal/mockllm/mockllm.go`: `Scenarios` listesine ve `plan`'a ekle (içerik metni `content.go`'daki beyinde); plan hem JSON hem SSE olarak yazılır, yanıt ve hata gerçek API'nin biçiminde olur.
173	2. Döngü davranışını `internal/llm/runner_test.go`'da (akışlıysa `stream_test.go`), uç davranışını `internal/api/segment_test.go`'da ya da `content_test.go`'da sına; `docs/api.md` ve README'deki listeyi güncelle.
174	
175	**Yeni doğruluk kontrolü (R12)**
176	1. `backend/internal/content/facts.go`: çıkarıcıyı Türkçe katlanmış metinde çalışan bir düzenli ifadeyle ve normalleştirilmiş anahtarla ekle; aynı değerin her yazımı aynı anahtarı vermeli. Sıra önemli: önce gelen çıkarıcı bulduğunu maskeler ("%12.5" tarih sayılmaz).
177	2. `warnings.go`: türü bir uyarı koduna bağla (`codeOf`, `WarningCodes`).
178	3. `web/src/i18n/tr.ts`'teki `contentWarningText`'e Türkçe satırı, `docs/api.md`'deki "İçerik uyarıları" tablosuna kodu ekle; `TestContentWarningsDocumented` üçünü karşılaştırır.
179	4. Her yazım için brief'te var ve yok fikstürü (`TestFactsNotInTheBrief`); örnek brief'te uyarı 0 kalmalı (`TestSampleBriefHasNoFalseAlarm`). Yeni yanlış alarm riskini D22'nin "Bedel" maddesine yaz.
180	
181	**Yeni make hedefi**
182	1. Makefile'a `hedef: ## İngilizce açıklama` biçiminde ekle (GNU Make 3.81 uyumlu: `.ONESHELL`, `$(file)`, `!=` yok).
183	2. Dokümanda geçiyorsa `make docs-check` doğrular.
184	
185	## Testler
186	
187	- Ağ kuralı için: Değişmez kurallar → Testler. Testlere özel parolalar sabit metindir. DB testleri sandbox dışında atlanır, içinde zorunludur.
188	- Sahte key ve kişisel veriler testlerde çalışma anında üretilir; literal yazma (commit-gate taraması ve GitHub push koruması). Kod yorumlarındaki örneklerde yer tutucu kullan (`<value>`, `/Users/<name>`).
189	
190	## AI araçları (R48)
191	
192	| Araç | Tür ve tetiklenme | Amaç | Nasıl doğrulanır | Son doğrulama |
193	|---|---|---|---|---|
194	| `.env` izin kuralları | `permissions.deny`: `Read(//**/.env)`, `Edit(//**/.env)` | Claude'un dosya araçları `.env`'i okuyamaz, yazamaz, düzenleyemez; key oturum kayıtlarına girmez | `.env` için Read, Write ve Edit reddedilir | 2026-11-29: canlı oturumda kökte ve `backend/`'de Read, Write ve Edit reddedildi |
195	| `bash-guard` | PreToolUse hook (Bash), her komutta; `onFailure: block` | `.env`'i adıyla ya da nokta globuyla okuyan, kökten `grep -r`/`rg -uu` yapan, `.env` değerlerini basan (`docker compose config`, `docker inspect`, `env`, `printenv`) ve pre-commit taramasını atlayan (`--no-verify`, `-n`, `core.hooksPath`, `.githooks/` silme) komutları engeller | `TestBashGuard` (`make test`): 77 alt test, engellenen ve izin verilen komutlar | 2026-11-29: test host'ta (BWK awk 20200816) ve sandbox'ta (mawk) geçti; canlı oturumda `cat .env`, `grep -r … .`, `docker compose config`, `--no-verify`, `-n` ve `core.hooksPath` denemeleri engellendi |
196	| `commit-gate` | PreToolUse hook (Bash); betik yalnızca `git commit` içeren komutlarda çalışır; `onFailure: block` | Commit'i engeller: ASCII olmayan mesaj (R41), `.env` (R51b), scrub bulgusu (R50d), docs-check hatası (R49b); kod değiştiyse kırmızı `make lint test`. bash-guard'ın engellediği komutta yavaş kontrollere girmez. Fail-closed: girdi okunamazsa ya da 1.100 sn'lik bütçe dolarsa engeller | `TestCommitGate` (`make test`): 15 örnek girdi | 2026-11-29: test sandbox'ta (perl) ve host'ta (jq) geçti; canlı oturumda Türkçe mesajlı ve `--no-verify`'lı dry-run engellendi |
197	| `ai-session-export` | Skill; `/ai-session-export <faz> <konu>` ile kullanıcı çağırır | Ham dışa aktarımı temizler, `ai-sessions/`'a ekler, listeyi günceller | `make scrub-check` 0 bulgu | Bekliyor: ilk koşu ilk dışa aktarımla, Faz 3 kapanışında |
198	| `phase-close` | Skill; `/phase-close <faz>` ile kullanıcı çağırır | Kanıt toplar (`make verify` dahil), denetim çalıştırır, §8 kaydı ve Durum taslağı; commit, temiz klon kontrolü, tag ve push onayla | Kayıt ve tag oluşur; temiz klon kontrolü tag'lenen commit'te geçer | 2026-11-29: ilk koşu Faz 3 kapanışı; kanıtlar ve durumlar requirements.md §8'de |
199	| `verify` | Skill; `/verify` ile kullanıcı çağırır; Claude Code'un yerleşik `/verify`'ının yerine geçer | Faz sonu doğrulaması: `make lint`, `make test`, yığın (`make up`, her servisin health durumu, `make smoke`), örnek brief'le API smoke (`scripts/api-smoke.sh`; yoksa "yok"). İlk hatada durur, hatayı gösterir; sonucu kısa tabloyla raporlar | `TestVerifyScript` (sahte make ve docker ile 6 senaryo), `TestSkillFrontmatter`, `TestVerifySkill` | 2026-11-29: testler geçti; `/verify` ilk koşu: lint 17 sn, test 14 sn, stack 3 sn, api-smoke yok |
200	| `requirements-auditor` | Subagent; yalnızca Read, Grep, Glob | Fazın R satırlarını sohbet bağlamı olmadan kanıtla denetler | Çıktı tablosu; kaydında komut yok | 2026-11-29: iki koşu. İskelet sonrası 37 alt kriter (bulgular D17 revizyonunda); Faz 3 kapanışında 13 gereksinim (bulgular D16 revizyonunda ve §8 kaydında) |
201	| `code-reviewer` | Subagent; yalnızca Read, Grep, Glob; Faz 4'ten itibaren `phase-close` içinde çağrılır | Fazın değişen kodunu yedi maddelik listeyle inceler: rune ile sayım (R8, Y4), parametreli segment SQL'i (R36c, D5), LLM çıktısının doğrulanması ve escape'i (R30), idempotency ve sürüm kontrolleri (R33, D13), Retry-After (R17, Y11), loglarda kişisel veri (R36e), zayıflatılmış testler (R43e). Bulguları önem sırasıyla dosya:satır vererek raporlar; düzeltme yapmaz | `TestAgentFrontmatter` (alanlar ve salt okunur araçlar), `TestCodeReviewerChecklist` | 2026-11-29: testler geçti, agent tipi oturumda yüklendi; Faz 3 deneme koşusu kullanıcı isteğiyle durduruldu. İlk tam koşu Faz 4 kapanışında |
202	
203	## Gizli bilgi katmanları (D18)
204	
205	Amaç: API key ne oturum kayıtlarına (`ai-sessions/`) ne repoya girer. Her katman bir öncekinin kaçırdığını yakalar:
206	
207	1. **İzin kuralları** (`.claude/settings.json`): dosya araçları `.env`'e erişemez. `./.env` yerine `//**/.env` kullanılır: `./` oturumun o anki dizinine göre çözülür ve `cd backend` sonrası kökteki `.env`'i kapsamaz. `Write(...)` kuralı yazılmaz; doküman gereği eşleşmez, `Read` ve `Edit` kuralları Write'ı da kapsar.
208	2. **bash-guard**: izin kurallarının göremediği Bash yollarını keser (`grep -r pattern .`, betikler, `docker compose config`). Metin kontrolüdür; dosya adını kendisi kuran bir betiği göremez.
209	3. **commit-gate**: Claude'un commit'lerinde scrub, docs-check, lint ve test.
210	4. **git pre-commit** (`.githooks/pre-commit`, `make hooks`): bütün commit'lerde gitleaks; staged dosyalar ve her seferinde `ai-sessions/`'ın tamamı. Docker yoksa commit'i reddeder.
211	5. **CI** (`.github/workflows/ci.yml`): her push ve PR'da `make secrets-scan` (git geçmişi dahil), lint, test ve smoke. Yerel hook'lar atlansa bile kırmızı olur.
212	
213	Bilinen sınırlar:
214	- Katman 1 ve 2 metin ve yol eşleştirmesidir; işletim sistemi düzeyinde değildir. Tam kapsama için Claude Code sandbox'ı açılmalıdır (D18'de öneri; karar kullanıcının).
215	- bash-guard, metinde `.env` geçen her komutu engeller. Kodda `.env` aramak için noktayı kaçır (`grep -n '\.env' dosya`); `.env.example` serbesttir.
216	- Git takma adlarını (alias) ve betik içinden yapılan commit'leri commit-gate tanımaz; pre-commit hook'u yine çalışır.
217	- `.githooks/pre-commit` dosya araçlarıyla değiştirilebilir; bunu engellemek için `Edit(/.githooks/**)` deny kuralı eklenebilir (şu an yok, bakım için).
218	- requirements-auditor komut çalıştıramaz; bu oturumda yapılıp repoda kaydı olmayan ölçümleri göremez. Kanıtlar bu yüzden faz kaydına (requirements.md §8) yazılır.
219	- Projedeki her subagent yalnızca Read, Grep ve Glob kullanır (`TestAgentFrontmatter`); Bash verilmez, çünkü Bash ile dosya değiştirilebilir. Bu yüzden değişen dosyaların listesi görev mesajıyla verilir.
220	- Subagent'lar CLAUDE.md'yi oturumun başındaki hâliyle görür. Oturum içinde değişen bir kural geçerli olacaksa görev mesajında tekrar yazılır.
221	- Projedeki her skill `disable-model-invocation: true` taşır (`TestSkillFrontmatter`). Claude Code, Claude'un çağırabildiği `verify` adlı bir skill bulursa Claude'a her commit'ten önce onu çalıştırmasını söyler. Burada bu davranış bilerek kapalıdır: doğrulama yığını başlatır ve dakikalar sürer; commit'lerde lint ve testi commit-gate koşar.
222	
````

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "limit": 80
}
```

#### Araç sonucu

```
1	# Teknik Kararlar
2	
3	**Belge durumu:** Kabul edildi (Faz 2, 2026-11-28). D0–D15'in hepsi kabul edildi. D2'de veritabanı satırı bilinçli olarak tutuldu; review notu D2'de. 2026-11-29: D1–D4 revize edildi (kayıp ve çift gönderim senaryoları: architecture.md §10). Aynı gün bağımsız tasarım incelemesinin bulgularıyla D1–D6, D8–D10, D12, D13 ve D15 revize edildi (bölüm: [Bağımsız tasarım incelemesi](#bağımsız-tasarım-incelemesi-2026-11-29)). Mimari genişletmenin ardından D16 (çalışma zamanı sınırları) eklendi ve D13 revize edildi. Faz 3'te D17 (iskelet) ve D18 (gizli bilgi korumaları ve CI) eklendi; D16 uygulamadaki ölçümlerle düzeltildi. Faz 4'te D19 (API sözleşmesi), D20 (LLM istemcisi ve çalıştırma döngüsü), D21 (mock-llm ve api-smoke), D22 (içerik ve doğruluk kontrolleri), D23 (akışlı içerik üretimi) ve D24 (gönderim hattı ve iki kontrol) eklendi; D2, D3, D4, D5, D6, D7, D8, D10, D13, D14, D15, D16, D19, D20 ve D21 revize edildi.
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
38	| D24 | Gönderim hattı ve iki kontrol | Deneme kaydı, dashboard'da istek/sn ve gönderildi/sn, demo brief, send-check | Kabul |
39	
40	---
41	
42	## D0 — Mimari seçeneği
43	
44	- **Bağlam:** Sistem, brief'ten kitle ve içerik üretir; onaydan sonra kanal başına en fazla 100/sn ile gönderir ve durumu canlı gösterir. Bunu tekrarsız, çökmeye dayanıklı ve tek komutla kurulabilir biçimde yapmalı. Bugünkü yük:
45	  - sağlayıcıya saniyede en fazla 200 çağrı;
46	  - saniyede 1.000'in altında yazma;
47	  - en fazla 100 bin alıcı.
48	- **Seçenekler:**
49	  - **A — Postgres merkezli:** Veri, kuyruk, hız sınırı ve koordinasyon Postgres'te.
50	  - **B — Postgres + Redis:** Kuyruk (Stream), hız sınırı (Lua GCRA) ve pub/sub Redis'te; Postgres'ten Redis'e outbox ve aktarıcı.
51	- **Karar:** A.
52	- **Gerekçe:**
53	  - Tek kalıcı bağımlılık var.
54	  - Kuyruğa alma, durum geçişiyle aynı transaction'da yapılır; outbox, aktarıcı ve mutabakat gerekmez.
55	  - Kuyruk durumu dashboard durumuyla aynı olduğu için R20c tek sorguyla tutar.
56	  - Her garanti bir SQL ifadesidir ve gerçek Postgres'te test edilir.
57	  - B'nin avantajı (serbest yatay ölçek) yalnızca ölçek yolunda işe yarıyor. Mesaj başına durum güncellemesi B'de de Postgres'e gittiği için DB yükünü de azaltmıyor.
58	- **Bedel:** Büyük ölçekte kuyruğun Kafka'ya taşınması gerekir (architecture.md §9).
59	- **Revizyon (2026-11-30, asenkron genişletme):** Gönder transaction'ı durum geçişini ve dondurulan kitle listesini yazar; mesajları worker aynı Postgres'te bu listeden oluşturur (D1, D24). Liste bir tür outbox'tır, ama aynı veritabanında, tek transaction'la işlenir; aktarıcı ve mutabakat yine gerekmez.
60	- **İlgili:** R14, R15, R16, R20, R35, R37, R42.
61	- **Durum:** Kabul (2026-11-28).
62	
63	## D1 — Kuyruk
64	
65	- **Bağlam:** Gönderim asenkron olmalı (R14); API ya da worker yeniden başlasa da bekleyen mesaj kaybolmamalı (R14c, R35).
66	- **Seçenekler:**
67	  - (a) `messages` tablosu kuyruk olarak (`FOR UPDATE SKIP LOCKED`);
68	  - (b) River (Postgres tabanlı iş kütüphanesi);
69	  - (c) Redis Streams + outbox;
70	  - (d) RabbitMQ;
71	  - (e) süreç içi kanal (kalıcı değil, R14c'yi karşılamaz).
72	- **Karar:** (a).
73	  - Kiralama tek bir ifadedir: `UPDATE … WHERE id IN (SELECT … ORDER BY next_attempt_at LIMIT n FOR UPDATE SKIP LOCKED)`. İfade durumu `in_flight` yapar, yeni bir `lease_token` verir ve `next_attempt_at = app_now() + 30 sn` yazar (`app_now()`: D9).
74	  - Böylece kirası dolan mesaj yeniden "zamanı gelmiş" olur: tek koşul, tek kısmi indeks.
75	  - Kiralama, HTTP çağrısından önce commit edilir.
76	  - **İki sayaç:**
77	    - `attempts` (sağlayıcı deneme sayısı) her sınıflandırılmış sağlayıcı sonucunda artar; bağlantı reddi ve DNS hatası da buna dahildir. Backoff ve 6 deneme sınırı bu sayıya bağlıdır (D4).
78	    - `crash_count` yalnızca kirası dolmuş bir mesaj yeniden kiralanırken, kiralama ifadesinin içinde artar. `pending` ya da `retry`'dan yapılan normal kiralama ve temiz bırakma bu sayacı artırmaz.
79	    - `crash_count` 5'e ulaşınca worker mesajı göndermez; belirsiz sonuç kuralı uygulanır (D4).
80	  - SIGTERM'de yeni kiralama yapılmaz ve gönderilmemiş kiralar bırakılır (temiz bırakma). Bırakılan mesaj kiralanmadan önceki durumuna döner: `attempts = 0` ise `pending`, değilse `retry`. Entrypoint exec biçiminde olduğu için sinyal binary'ye ulaşır.
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 80,
 "limit": 250
}
```

#### Araç sonucu

```
80	  - SIGTERM'de yeni kiralama yapılmaz ve gönderilmemiş kiralar bırakılır (temiz bırakma). Bırakılan mesaj kiralanmadan önceki durumuna döner: `attempts = 0` ise `pending`, değilse `retry`. Entrypoint exec biçiminde olduğu için sinyal binary'ye ulaşır.
81	- **Gerekçe:** Kuyruğa alma durum geçişiyle aynı transaction'da yapılır; ayrı bir kuyruk sistemi ve çift yazma yoktur.
82	  - Worker'ı sürekli çökerten ("zehirli") bir mesaj en fazla 5 çökmeden sonra sonuca bağlanır.
83	  - Sağlayıcı kesintisi `crash_count`'u değil `attempts`'ı artırır. Backoff büyür ve 30 sn'lik kesinti retry ufku içinde kalır (R35d).
84	  - Mesajla ilgisiz bir çökme döngüsünde yalnızca o an kiralı olan mesajlar sayaç alır (S38).
85	  - Çökme sayacı için bir "gönderim başladı" işareti de düşünüldü. HTTP çağrısından hemen önce yazılırsa slot ile HTTP arasına DB işi girer (D2). Toplu render adımında yazılırsa kiralamayla neredeyse aynı ana denk gelir ve render sırasında çöken mesajı hiç saymaz.
86	- **Bedel:** Verim tavanı Postgres'e bağlı; saniyede 200 mesajda önemsiz. Büyük ölçekte Kafka'ya geçiş gerekir.
87	- **Revizyon (2026-11-29):** Kiralama sayısı ile sağlayıcı deneme sayısı ayrıldı (K4; senaryo S38, architecture.md §10).
88	- **Revizyon (2026-11-29, bağımsız inceleme):** İlk revizyonda bağlantı hataları deneme sayılmıyor, her retry ise kiralama sayacını artırıyordu; 30 sn'lik kesintide mesajlar yaklaşık 20 sn'de `failed` oluyordu (B1). Kiralama sayacının yerini `crash_count` aldı. Zaman `app_now()`'dan okunur (B2).
89	- **Revizyon (2026-11-30, asenkron genişletme; kullanıcı kararları):** Mesajlar artık gönder transaction'ında değil, worker'ın genişletme transaction'ında oluşturulur (D24). Gönder transaction'ı durum geçişini, kanal başına dondurulan kitle listesini (`send_audiences`) ve idempotency kaydını yazar. Kampanya satırı (`sending`, `expanded_at` boş) ve liste genişletilecek işin kaydıdır, aynı veritabanında; aktarıcı ve mutabakat gerekmez. Genişletme idempotenttir: satır kilidi `SKIP LOCKED`, kimlik `message_id()`, çakışmada `ON CONFLICT DO NOTHING`. Yarıda kalan bir genişletme geri alınır. Hata veren kampanya o geçişte atlanır, sonrakileri bekletmez; bir sonraki geçişte yeniden denenir. Kuyruk durumu yine dashboard durumuyla aynıdır (R20c).
90	- **İlgili:** R14, R16, R17, R35.
91	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi).
92	
93	## D2 — Kanal başına global 100/sn (birden çok worker olsa bile)
94	
95	- **Bağlam:** Kanal başına sağlayıcı çağrıları (retry'lar dahil) herhangi bir kayan 1 sn'lik pencerede 100'ü aşmamalı; sınır tüm kampanyalar ve worker'lar için ortak olmalı. Hata enjeksiyonu kapalıyken ortalama ≥ 80/sn verim sağlanmalı (R15, Y10).
96	- **Seçenekler:**
97	  - (a) Postgres'te kanal başına patlamasız GCRA satırı;
98	  - (b) kanal başına lider (advisory lock) + yerel limitleyici;
99	  - (c) Redis'te GCRA;
100	  - (d) worker başına 100/N;
101	  - (e) `golang.org/x/time/rate` + "tek worker" kuralı.
102	- **Karar:** (a).
103	  - Ayırtma tek bir ifadedir: `UPDATE rate_limits SET tat = greatest(tat, app_now()) + n·I RETURNING …`. Her worker n slotluk bir parti ayırtır ve ilk slota kalan *göreli* süreyi bekler; host saatleri farklı olsa da sonuç değişmez.
104	  - **Dağıtım sırası:** Kiralamadan hemen sonra izin kontrolü ve render/saklama tek bir toplu yazımla yapılır. Slotlar ondan sonra ayırtılır. Slot ile HTTP çağrısı arasında DB işi yoktur; sonuç HTTP'den sonra yazılır.
105	  - Slotunu 5 ms'den fazla kaçıran gönderim yeni slot ayırtır. Retry'lar da slot alır.
106	  - Hız 90/sn'ye ayarlanır (I ≈ 11,1 ms).
107	    - Gönderimler slotlarından en fazla D kadar geç kalırsa herhangi bir 1 sn'lik pencerede en fazla ⌊90 × (1 + D)⌋ + 1 gönderim olur: D = 0 iken 91, D = 100 ms iken 100.
108	    - D, DB tur süresindeki dalgalanma ile 5 ms'lik geç kalma payının toplamıdır. Gönderim slotundan erken çıkamaz, çünkü bekleme yanıt geldikten sonra başlar.
109	    - 90/sn, R15c'nin ≥ 80/sn alt sınırını da korur.
110	  - Kanal başına 64 gönderici ve `MaxIdleConnsPerHost ≥ 64` kullanılır. Little yasasına göre 90/sn × 0,5 sn gecikme ≈ 45 eşzamanlı istek gerekir. Go'nun varsayılanı 2'dir; değiştirilmezse R15c tutmaz.
111	  - pgx havuzu kanal başına gönderici sayısından büyük tutulur; sonuç yazımları kiralamayı ve slot ayırtmayı bekletmez. Slot kaçırma sayısı bir metrikle izlenir.
112	- **Gerekçe:** Worker sayısından bağımsız olarak doğru; lider seçimi yok; durum yeniden başlatmada kaybolmaz.
113	  - (b) lider değişiminde bekleme ve "zombi lider" sorunları getirir.
114	  - (c) ek bir bileşen ister.
115	  - (d) worker sayısı değişince bozulur.
116	  - (e) sayacı süreç belleğinde tutar; iki replikada kanal toplamı 200/sn olur.
117	- **Bedel:** Her partide bir DB turu. Slot ayırtıp çöken bir worker yalnızca verimi biraz düşürür, sınırı aşmaz.
118	- **Review notu (2026-11-28):** Tek worker'da `x/time/rate` yeter miydi diye soruldu.
119	  - Yeterdi, ama yalnızca tek worker garanti edilebilirse. Bu garanti kırılgan: `docker compose up --scale worker=2` (R37c), ikinci bir compose projesi ya da eskisi kapanmadan başlayan yeni konteyner sınırı sessizce ikiye katlar. Yerel sayaç da yeniden başlatmada sıfırlanır.
120	  - Kullanılsaydı burst 1 olmak zorundaydı (`rate.NewLimiter(90, 1)`). Burst 100 ile sistem boşta kaldıktan sonra 100 mesajı birden gönderir; bir saniyelik pencerede yaklaşık 200 mesaj olur ve R15a bozulur.
121	  - Sonuç: "birden çok worker olsa bile" koşulu için veritabanı satırı tutuldu.
122	- **Revizyon (2026-11-29):** Ayırtılan slotun zamanı kiranın bitişinden sonraysa worker mesajı bırakır; slot boşa gider ama mesaj iki worker'da işlenmez (K3; senaryo S37).
123	- **Revizyon (2026-11-29, bağımsız inceleme):** Önceki metinde slotlar ayırtıldıktan sonra mesaj başına DB işi yapılıyor, havuz boyutu tanımsız kalıyordu. "En fazla 96" sınırı da sıfır gecikme dalgalanması varsayıyordu (B4). Dağıtım sırası değişti, hız 95/sn'den 90/sn'ye indi ve sınırın dayandığı varsayım açık yazıldı. Zaman `app_now()`'dan okunur (B2).
124	- **Revizyon (2026-11-30, Faz 4 M4):** Uygulamada kesinleşenler. Slot aralığı mikrosaniyeye yukarı yuvarlanır (90/sn'de 11.112 µs). Slot ayırma ifadesi kendi süresini (`clock_timestamp() - now()`) döndürür ve worker bunu beklemeden düşer: satır kilidinde bekleyen bir ifade bütün partiyi geç göndermez. Worker son slot 250 ms'ye yaklaşınca yeniden kiralar, kanal başına en fazla 128 mesaj tutar ve en fazla 64 HTTP isteği açar; gecikme kontrolü bu sınır alındıktan sonra, istekten hemen önce yapılır. İki havuz: kontrol 4 (kiralama, slot, finalizer), sonuç 16. Sağlayıcı istemcisi bağlantı sınırı koymaz ve `net/http`'nin isteği kendiliğinden yeniden göndermesini kapatır (`GetBody` boş): sağlayıcıya her varış, worker'ın kaydettiği bir denemedir.
125	- **Revizyon (2026-11-30, M4 kod incelemesi):** Parti boyu, bir kiraya sığan slot sayısıyla sınırlanır (en az 1, en fazla 64): 30 sn'lik kirada 1/sn'de 23, 2/sn'de 47. Yoksa düşük hızda ayrılan slotların bir kısmı geri verilir ve gerçek hız sınırın çok altında kalırdı (R15d). Kira sonu kontrolü (S37) geç kalıp yeni slot alan istek için de yapılır. Kiralama ifadesi kapanışta da sonuna kadar koşar; kapanış sırasında alınan mesajlar hemen bırakılır. İptal edilen bir ifade yine de commit olmuş olabilirdi; o zaman mesajlar kira dolana kadar bekler ve çökme sayacı artardı (D1).
126	- **İlgili:** R15, R37, Y10.
127	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi).
128	
129	## D3 — Çift gönderimin önlenmesi
130	
131	- **Bağlam:** Aynı kişiye aynı mesaj iki kez gitmemeli (R16); retry de var. İki gereksinim, sağlayıcının mesajı kabul edip yanıtın kaybolduğu anda çatışır (Y9).
132	- **Seçenekler:**
133	  - (a) at-least-once + idempotent alıcı;
134	  - (b) at-most-once: zaman aşımında retry yok, `unknown` + mutabakat;
135	  - (c) yalnızca sağlayıcı tarafında tekilleştirme.
136	- **Karar:** (a). Koruma katmanları:
137	  - **DB:** Tekil kısıtlar (kampanya, kanal, alıcı) ve (kampanya, kanal, normalize adres). Gönder CAS'ı ve `INSERT … ON CONFLICT DO NOTHING` aynı transaction'da.
138	  - **Worker:** Sonuç yazımları kira token'ıyla korunur. Mesaj kimliği (kampanya, kanal, alıcı) üzerinden UUIDv5 ile deterministik üretilir ve `Idempotency-Key` olarak kullanılır; satır yeniden oluşturulsa da anahtar aynı kalır. İçerik bir kez render edilip saklanır; her denemede bayt olarak aynı içerik gönderilir. Abonelikten çıkma token'ı da mesaj kimliğinden türetilir (D15); yeniden oluşturulan satır aynı baytları üretir.
139	  - **mock-provider:** Anahtarı alır almaz atomik olarak ayırtır ve kalıcı saklar (Postgres'te `mock_provider` şeması). Yanıtları:
140	    - önceden kabul edilmişse ilk kimlikle 200 (tekrar);
141	    - hâlâ işleniyorsa 409 (retry edilebilir);
142	    - içerik farklıysa 422; yanıttaki hata kodu bunu alıcının reddinden ayırır;
143	    - 30 sn içinde tamamlanmayan "işleniyor" rezervasyonu düşer (`app_now()` ile); mesaj kabul edilmemiş sayılır ve aynı anahtarla yeniden denenebilir (K2).
144	  - **Korumalı kabul (mock):** Rezervasyon bir token taşır; kabul `UPDATE … WHERE key = $k AND reservation_token = $t` ile yazılır. Süresi dolup başka bir isteğe geçen rezervasyonun geç kabulü atılır ve o isteğe 409 döner (S30).
145	  - **Belirsiz sonuç** (kabul edildi, yanıt kayboldu): retry → tekrar yanıtı → `sent`. Denemeler tükenirse belirsiz sonuç kuralı uygulanır (D4).
146	- **Gerekçe:** Retry ile "iki kez gitmez" kuralını birlikte sağlayan yol budur: at-least-once teslim + idempotent alıcı = etkin olarak bir kez. (b) mesaj kaybettirir; (c) tek başına kırılgandır.
147	- **Bedel:** Sağlayıcının idempotency desteğine dayanır. Desteklemeyen sağlayıcıda retry'dan önce istemci referansıyla durum sorgulanır; mock bunun için anahtarla bir durum endpoint'i sunar. Testler yinelenenleri anahtarla değil (kampanya, kanal, adres) ile sayar.
148	  - S13, S14, S16, S18, S23, S31 ve S39'da çift gönderimi yalnızca bu katman önler. Bu katman, bizim yazdığımız ve sistemle aynı Postgres'i paylaşan mock'tur. Bu yüzden o satırlar "yalnızca idempotent sağlayıcıyla" notunu taşır (K8).
149	- **Revizyon (2026-11-29):** Rezervasyon zaman aşımı (K2) ve deterministik mesaj kimliği (K5) eklendi; senaryolar architecture.md §10'da (S30, S39).
150	- **Revizyon (2026-11-29, bağımsız inceleme):** Süresi dolan rezervasyonun geç kabulü iki kabul üretebiliyordu; kabul yazımı rezervasyon token'ıyla korundu (B6). Rastgele abonelikten çıkma token'ı yeniden oluşturulan satırda farklı bayt üretiyordu; token deterministik oldu (B7). Yalnızca sağlayıcıya dayanan senaryolar işaretlendi (B13).
151	- **Revizyon (2026-11-30, Faz 4):** Mesaj kimliği SQL'de üretilir: `message_id(kampanya, kanal, alıcı)`, `uuid-ossp` uzantısının `uuid_generate_v5`'iyle, sabit bir ad alanı üzerinden `kampanya/kanal/alıcı` metninden. Gönder transaction'ındaki `INSERT … SELECT` kimliği veritabanında üretmek zorunda.
152	  - Alternatif: kimliği Go'da üretmek. Alıcıların uygulama belleğine yüklenmesini gerektirir (R37a).
153	  - Alternatif: `pgcrypto` ile v5'i elle kurmak. Daha çok kod, aynı sonuç.
154	  - `TestMessageIDIsDeterministic` aynı girdinin aynı kimliği, farklı kanalın farklı kimliği verdiğini sınar.
155	- **Revizyon (2026-11-30, asenkron genişletme):** Mesajların `INSERT … SELECT`'i artık worker'ın genişletme transaction'ındadır ve gönderde dondurulan listeden okur (D24). Kimlik yine SQL'de üretilir, yeniden denenen bir genişletme aynı kimlikleri verir.
156	- **İlgili:** R16, R18, R33, Y8, Y9.
157	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4 uygulamasıyla).
158	
159	## D4 — Retry'ın uygulanması
160	
161	- **Bağlam:** Geçici hatalar backoff ile yeniden denenmeli. 429'da `Retry-After`'a uyulmalı. Bekleyen bir mesaj diğerlerini durdurmamalı (R17).
162	- **Seçenekler:**
163	  - (a) bekleme mesaj satırında (`next_attempt_at`);
164	  - (b) worker belleğinde uyuma ya da zamanlayıcı;
165	  - (c) RabbitMQ DLX ya da Redis ZSET ile gecikme kuyruğu.
166	- **Karar:** (a).
167	  - Geçici hatada durum `retry` olur: `next_attempt_at = app_now() + backoff`.
168	    - Backoff 2 sn × 2ⁿ; n = `attempts` − 1 ve bağlantı hataları da sayılır (D1). Tavan 60 sn, ±%20 jitter, en fazla 6 deneme; ilk hatadan son denemeye kadar 50–75 sn.
169	    - 429'da max(`Retry-After`, backoff). `Retry-After`'a her zaman uyulur; ama ilk denemeden itibaren toplam bekleme 5 dk'yı aşacaksa mesaj beklemez, `failed(exhausted)` olur (K1).
170	  - Kiralama sorgusu, zamanı gelen mesajı yeniden alır.
171	  - Hata sınıfları:
172	
173	    | Durum | Sınıf | Davranış |
174	    |---|---|---|
175	    | Bağlantı reddedildi, DNS hatası | İstek hiç gitmedi | Güvenle retry; deneme sayılır |
176	    | İstek gittikten sonra zaman aşımı ya da bağlantı kopması | Belirsiz | Retry (idempotency sayesinde güvenli) |
177	    | 5xx, 429, 409 ("işleniyor") | Geçici | Retry |
178	    | 400, 422 (alıcı ya da içerik geçersiz) | Kalıcı | `failed(rejected)` |
179	    | 422 (aynı anahtar, farklı içerik) | Bizim hatamız | `failed(payload_mismatch)` + metrik; retry yok |
180	
181	  - **Belirsiz sonuç kuralı:** Denemelerden biri belirsizse ya da mesaj kiradayken çökme yaşadıysa (`crash_count` > 0), denemeler bitince anahtar sağlayıcıda sorgulanır:
182	    - kabul edilmişse `sent`;
183	    - kayıt yoksa `failed(exhausted)`;
184	    - sorgu başarısızsa ya da sonuç belirlenemiyorsa (hâlâ "işleniyor") `failed(outcome_unknown)`.
185	
186	    Belirsiz deneme yoksa sorgu yapılmaz; denemeler tükenince mesaj `failed(exhausted)` olur. Aynı kural, `crash_count` sınırına ulaşan mesaja da uygulanır (D1).
187	- **Gerekçe:** Kimse uyumaz, yeniden başlatmada bir şey kaybolmaz, bekleyen mesaj arkadakileri durdurmaz (head-of-line blocking yok). Ek bileşen gerekmez. (b) çökmede kaybolur ve kuyruğu tıkar; (c) yeni bir bileşen getirir.
188	- **Bedel:** Yaklaşık 250 ms'lik yoklama ayrıntısı. Zamanı gelenleri seçen sorgu için kısmi indeks şart.
189	- **Revizyon (2026-11-29):** Toplam bekleme sınırı eklendi (K1); önceki metinde büyük bir `Retry-After` mesajı sınırsız bekletebiliyordu. `Retry-After`'ı 60 sn'ye kırpmak da düşünüldü, ama R17b'yle (`Retry-After` dolmadan retry yok) çeliştiği için alınmadı.
190	- **Revizyon (2026-11-29, bağımsız inceleme):** Bağlantı hataları deneme sayılır (B1). Aynı anahtara farklı içerik için gelen 422 artık `failed(rejected)` değil `failed(payload_mismatch)` olur (B7). Belirsiz sonuç için tek kural yazıldı (B11). Zaman `app_now()`'dan okunur (B2).
191	- **Revizyon (2026-11-30, Faz 4 M4):** `Retry-After` saniye ya da HTTP tarihidir; tarih yanıtın `Date` başlığına göre okunur, negatif, kesirli ya da okunamayan değer yok sayılır. 409 (aynı anahtar işleniyor) belirsiz sayılır. Denemeler ya da 5 dakika bitince belirsiz bir deneme olmuşsa sağlayıcıya anahtar sorulur; bu durum sorgusu slot almaz (yalnızca tükenen ya da çok çöken mesajda). Jitter mesaj kimliği ve deneme numarasından gelir, aynı karar aynı beklemeyi verir. Her deneme sonuç yazımıyla aynı ifadede `send_attempts`'e kaydedilir (D24).
192	- **Revizyon (2026-11-30, M4 kod incelemesi):** Belirsiz denemesi olan (ya da çökmüş) bir mesajın alıcısı izni kaldırırsa ya da adresi değişirse mesaj yeniden gönderilmez. Ama doğrudan "atlandı" da olmaz: sağlayıcıya anahtarı sorulur. Kabul edilmişse `sent`, kaydı yoksa `skipped` (`no_consent` ya da `invalid_contact`), hâlâ işleniyorsa `failed(outcome_unknown)`. Yoksa sağlayıcının kabul ettiği mesaj dashboard'da "atlandı" görünür, send-check tutmazdı (D24). Durum sorgusunda yalnızca sağlayıcının kendi `{"status":"not_found"}` yanıtı "kayıt yok" sayılır; başka her 404 belirsizdir.
193	- **İlgili:** R16, R17, R35.
194	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi).
195	
196	## D5 — Segment kuralının temsili
197	
198	- **Bağlam:** LLM'in ürettiği kural backend'de doğrulanmalı; LLM asla SQL üretmemeli (R3). Kural insan-okunur gösterilebilmeli (R5) ve kanonik değerlere eşlenmeli (R31).
199	- **Seçenekler:**
200	  - (a) düz, sürümlü, beyaz listeli JSON DSL;
201	  - (b) LLM'e ayrıştırıcı izin listesiyle SQL yazdırmak;
202	  - (c) özyinelemeli AST (JSONLogic benzeri);
203	  - (d) bellekte değerlendirilen CEL ifadeleri.
204	- **Karar:** (a) `segment.v1`: `status` (`ok` ya da `uninterpretable`), `reason`, `conditions[{field, op, value / values, window_days}]`, `unmapped[]`, `channel_hint`.
205	  - **Yorumlanamayan brief:** Model brief'i kurala dökemiyorsa `status = uninterpretable` ve kısa bir `reason` döner; `conditions` boş kalır.
206	    - Bu nihai bir sonuçtur: onarım denenmez, segment sürümü yazılmaz.
207	    - Arayüz nedeni düz metin olarak gösterir ve brief'in düzeltilmesini ister (R2d).
208	    - mock-llm tanımadığı brief'te bu sonucu döner (R29e).
209	  - **Şema:** `field` ve `op`, alan tipi başına bir `anyOf` dalında `enum`/`const` olarak tanımlanır (structured outputs bunu destekler). Sayı aralıkları sunucuda kontrol edilir; structured outputs `minimum`/`maximum` desteklemez.
210	  - **Ham bayt doğrulaması:** Önce ham bayt JSON şemaya göre doğrulanır. Nedeni Go'nun JSON çözücüsü: eksik alanı sıfır değerle doldurur, bilinmeyen anahtarı yok sayar, yinelenen anahtarda sonuncuyu tutar.
211	  - **Alan kayıt defteri:** tip, operatör, 1–365 gün, ≤ 20 koşul; `status = ok` iken en az bir koşul.
212	  - **Kanonikleştirme:** Değerler açıkça İ/I/ı/i katlanarak kanonik koda çevrilir; `lower()` ya da `toLowerCase()` kullanılmaz.
213	  - **Derleyici:** Yalnızca kayıt defterindeki SQL parçalarını ve bağlı parametreleri üretir; `as_of` da parametredir (sabit saatli testler için). Sayım ve kuyruğa alma aynı koşul üreticisini kullanır.
214	  - **İzin ve iletişim koşulları** kanal katmanından gelir, kuraldan değil.
215	  - **Arayüz metni** kuraldan üretilir, LLM'in açıklamasından değil.
216	- **Gerekçe:** Doğrulanabilirlik ifade gücünden önce gelir; DSL'e sığmayan kriter `unmapped`'e gider. "İzni yok say, herkese gönder" gibi brief'ler etkisiz kalır. Açık bir "yorumlanamadı" çıkışı olmasaydı, boş olmama kuralı ve onarım döngüsü modeli koşul uydurmaya iterdi.
217	  - (b) salt-okunur replikada bile kişisel verileri açar ve izin filtresini atlatabilir.
218	  - (c) structured outputs ile uyumsuz, doğrulaması zor.
219	  - (d) LLM çıktısını kısıtlamak zor.
220	- **Bedel:** "Son sepete eklemeden sonra satın alma yok" gibi sıralı olay koşulları ifade edilemez (Y2 ve Y3'te kabul edildi).
221	- **Revizyon (2026-11-29, bağımsız inceleme):** `status` ve `reason` alanları eklendi; boş olmama kuralı yalnızca `ok` için geçerli (B3).
222	- **Revizyon (2026-11-30, Faz 4):** Alan kayıt defterinin ilk sürümü ve doğrulamanın sırası kesinleşti.
223	  - **Alanlar:**
224	    - `city`: `in`, `not_in`; `not_in` şehri boş kullanıcıyı kapsamaz.
225	    - `language`: `in`; değerler `tr`, `en`.
226	    - `cart_add_count`, `purchase_count`: `gte`, `lte`, `eq`; `value` 0–1.000; `window_days` 1–365. Pencere "şimdi − gün × 24 saat"tir (Y23).
227	  - **Kurallar:** Her alan bir kez kullanılır; `gte 0` gibi her zaman doğru koşul reddedilir (R3d).
228	  - **Şehir:** Şehirler şemada kod listesi (enum) olarak durur. Yazım ve harf varyantları şemadan önce `textx.FoldKey` ile koda çevrilir. Eşleşmeyen şehir, yoluyla birlikte `UNKNOWN_CITY` olur.
229	  - **`anyOf` hataları:** Tek bir `NO_MATCHING_SHAPE` bulgusuna indirilir; her dalın hatasını ayrı ayrı göstermek arayüzü ve onarım isteğini yanıltırdı.
230	  - **Hariç önceliği:** izin yok → iletişim geçersiz → aynı adres. Her kanalda eşleşen = erişilebilir + hariç toplamı.
231	  - **`as_of`:** Parametre olarak yalnızca zaman penceresi olan kuralda bağlanır; kullanılmayan parametrenin tipini Postgres çıkaramaz.
232	  - **Testler:** `TestCountMatchesTheReferenceQuery` (SMS 192, e-posta 215; elle yazılmış referans SQL), `TestCompiledSQLHoldsNoValues`, `TestInjectionValueStaysLiteral`, `TestCanonicalization`.
233	  - **Alternatif:** Şehri serbest metin bırakıp yalnızca Go'da eşlemek. Model listedeki kodları göremez, yanlış yazımlar onarıma düşerdi.
234	- **İlgili:** R2, R3, R4, R5, R29, R31, Y2, Y3.
235	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi).
236	
237	## D6 — LLM çağrı akışı, streaming ve mock/Claude geçişi
238	
239	- **Bağlam:**
240	  - Çıktı yapılandırılmış olmalı ve backend'de doğrulanmalı (R24).
241	  - İçerik stream edilmeli (R7).
242	  - Testler key olmadan koşmalı (R27).
243	  - Key olmadığı için gerçek yol canlı doğrulanamıyor (Risk 1).
244	- **Seçenekler:**
245	  - (a) resmî Go SDK üzerinde tek adaptör + Messages API'yi wire düzeyinde taklit eden `mock-llm`; base URL ile geçiş;
246	  - (b) süreç içi sahte istemci (gerçek istemci yalnızca sözleşme testinde koşar);
247	  - (c) serbest metin stream'i + ikinci bir yapılandırma çağrısı;
248	  - (d) zorunlu `tool_choice` ile JSON (güncel modellerde 400).
249	- **Karar:** (a).
250	  - **İki çağrı:** segment (stream'siz) ve içerik (stream'li).
251	  - **Retry:** SDK retry'ları kapalı. Kendi retry'ımız (≤ 2) `retry-after`'a uyar ve her denemeyi `llm_calls`'a yazar.
252	  - **Çağrı bütçesi:** Adım başına (segment ya da içerik) en fazla 5 LLM çağrısı yapılır; retry'lar ve onarımlar aynı bütçeden düşer (R26b). Bütçe biterse adım Türkçe bir hatayla biter ve kampanya önceki tutarlı durumunda kalır. `uninterpretable` sonucu onarılmaz (D5).
253	  - **Model ve effort** env'den gelir; varsayılan model `claude-opus-5-5`. Bu modelde düşünme kapatılamadığı için effort açıkça verilir.
254	  - **mock-llm:**
255	    - Wire biçimini konuşur; akış ortası `error`, `max_tokens` ve `refusal` dahil.
256	    - Gerçek API'nin 400'lerini de döndürür: sampling parametreleri, prefill, zorunlu `tool_choice`, kapatılmış thinking, desteklenmeyen şema anahtarları.
257	    - Sonuç: her test aynı zamanda istek biçimini denetler; mock'taki bir sapmayı da SDK'nın kendi ayrıştırıcısı yakalar.
258	  - **Sağlayıcı seçimi:** `LLM_PROVIDER=auto` açılışta bir kez çözülür ve arayüzde gösterilir; mock'a sessiz geçiş yok.
259	  - **İçerik akışı:**
260	    - Stream'li yapılandırılmış çıktı istenir.
261	    - Metin parçaları artımlı bir JSON ayrıştırıcıdan geçer (parçalar arasında bölünen kaçış dizileri dahil) ve `field_delta` olayı olur.
262	    - Stream `end_turn` ile bitince doğrulanır; `max_tokens` geçersiz sayılır, `refusal` durdurur.
263	    - İlk parça zamanlayıcısı herhangi bir SSE olayını sayar, çünkü şema derlemesi ve düşünme ilk metni geciktirir.
264	  - **Prompt:** Kanalın karakter bütçesi (160 − altbilgi − en uzun değişken payı) hesaplanarak verilir. Şablonlar sürümlüdür; her çağrı `llm_calls`'a yazılır.
265	- **Gerekçe:** Mock ve gerçek için tek kod yolu; canlı doğrulama olmayan yerde riski en çok azaltan seçim budur. Sözleşme testi (R28e) için gereken sahte sunucu da zaten bu mock.
266	  - (b) gerçek istemciyi demoda ve E2E'de çalıştırmaz.
267	  - (c) maliyeti ve gecikmeyi ikiye katlar.
268	  - (d) güncel modellerde 400 döner.
269	- **Bedel:** mock-llm'in wire biçimini birebir taklit etmesi gerekir. Go SDK'nın structured outputs desteği kod fazında SDK deposundan doğrulanacak; desteklenmezse JSON şema prompt'ta verilir. Backend doğrulaması her durumda zaten zorunlu. Sunucu tarafı `fallbacks` (beta) key olmadan doğrulanamadığı için ertelendi.
270	- **Revizyon (2026-11-29, bağımsız inceleme):** Adım başına çağrı bütçesi eklendi; önceki hâliyle retry'lar ve onarımlar çarpılınca en kötü durumda 9 çağrı yapılabiliyordu (B14).
271	- **Revizyon (2026-11-30, Faz 4):** Uygulamada kesinleşenler; ayrıntı D20 ve D21'de.
272	  - Go SDK v2 structured outputs'u destekliyor (M0'daki sözleşme testi, `TestClientWireContract`); şemayı prompt'a koyma yedeğine gerek kalmadı.
273	  - Sunucu tarafı refusal fallback'i ertelenmedi: Faz 4 planının 3. kararıyla açık (`LLM_REFUSAL_FALLBACK=on`, beta `server-side-fallback-2026-07-01`). Bu yüzden çağrılar SDK'nın beta ad alanından yapılır.
274	  - Zaman aşımları: çağrı 30 sn, adım 100 sn; üretim kirası 120 sn.
275	- **İlgili:** R7, R24, R25, R26, R27, R28, R29, R30, R32, Y12, Y13, Y21.
276	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi).
277	
278	## D7 — Canlı güncelleme
279	
280	- **Bağlam:** Dashboard sayfa yenilenmeden ≤ 2 sn içinde güncellenmeli. Bağlantı koparsa kendiliğinden toparlanmalı; sayılar her an tutarlı olmalı (R20). İçerik de akarak gelmeli (R7).
281	- **Seçenekler:**
282	  - (a) SSE;
283	  - (b) WebSocket;
284	  - (c) istemcinin 1–2 sn'de bir yoklaması;
285	  - (d) NOTIFY ile delta olayları.
286	- **Karar:** (a).
287	  - Kampanya başına bir hub her 500 ms'de tek bir toplu sorgu çalıştırır. Tek sorgu tek bir MVCC anlık görüntüsü gördüğü için R20c toplamı her zaman tutar.
288	  - Sıra numaralı tam anlık görüntüler gönderilir; yeniden bağlanma yeniden eşitlemedir.
289	  - 15 sn'de bir heartbeat; `X-Accel-Buffering: no`.
290	  - İçerik üretimi EventSource ile değil POST + `fetch` ile yapılır, çünkü EventSource'un otomatik yeniden bağlanması ücretli bir LLM çağrısını yeniden başlatırdı.
291	  - Backend yeniden başlarken proxy 502 döner ve tarayıcının EventSource'u 200 dışı yanıtta yeniden bağlanmayı bırakır. Bu yüzden küçük bir sarmalayıcı backoff ile yeniden bağlanır.
292	- **Gerekçe:** Tek yönlü akış için en sade standart. Anlık görüntü olayları tutarlılığı ve yeniden bağlanmayı kendiliğinden sağlar.
293	  - (b) çift yön gerektirmeyen bir iş için proxy ve yeniden bağlanma zahmeti getirir.
294	  - (c) LLM akışı için yine stream gerektirir.
295	  - (d) kopma sonrası olay kaçırabilir.
296	- **Bedel:** En fazla 500 ms gecikme; HTTP/1.1'de tarayıcı başına 6 bağlantı sınırı.
297	- **Revizyon (2026-11-30, Faz 4):** Akışın ayrıntıları.
298	  - Olay adı `snapshot`, olay kimliği akışın sıra numarasıdır. Bağlanınca güncel anlık görüntü hemen, sonra yalnızca değişince gelir.
299	  - `retry: 1000`; 15 sn'de bir `: ping`.
300	  - Sunucu kapanırken açık akışları hemen kapatır (`httpx.StreamContext`). Yoksa açık bir akış kapanışı 10 sn tutuyor, süreç 1 koduyla çıkıyordu (`TestShutdownEndsOpenStreams`).
301	- **Revizyon (2026-11-30, Faz 4 M4):** Anlık görüntü kanal başına iki hız taşır: `sent_per_s` (son 5 sn'deki kabuller / 5) ve `requests_per_s` (`send_attempts`'ten sağlayıcı istekleri, tekrarlar dahil; deneme yanıt gelince kaydedildiği için pencere 1 sn geriden biter). Ayrıca `attempts` ve `throttled` (429 sayısı); hepsi tek ifadede okunur (R20c). Tarayıcı istemcisi her hatada kaynağı kapatıp 0,5, 1, en fazla 2 sn sonra yeniden açar; yeni bağlantının sırası baştan başladığı için son görülen sıra unutulur.
302	- **İlgili:** R7, R20, R21, R39.
303	- **Durum:** Kabul (2026-11-28).
304	
305	## D8 — Kampanya ve mesaj durum makineleri
306	
307	- **Bağlam:**
308	  - Onaysız gönderim olmamalı (R13).
309	  - Geçişler tek yerde tanımlanmalı; geçersiz geçiş 409 dönmeli (R34).
310	  - Eşzamanlı istekler tek bir geçiş üretmeli (R33).
311	- **Seçenekler:**
312	  - (a) az durumlu, tek geçiş tablosu ve CAS'lı açık makine;
313	  - (b) handler'lara dağılmış durum metinleri;
314	  - (c) event sourcing;
315	  - (d) iş akışı motoru (Temporal).
316	- **Karar:** (a).
317	  - **Kampanya:** `draft → approved → sending → completed / completed_with_failures`.
318	    - Brief, kanal seti, segment ya da içerik değişikliği `campaigns.version`'ı aynı transaction'da artırır. Onaylıyken yapılan değişiklik kampanyayı `draft`'a döndürür.
319	    - Hazır olma veriden türetilir: geçerli segment ve içerik sürümü, kitle > 0, kitlenin en uzun değerleri ve altbilgiyle render limiti aşmıyor (Y4).
320	    - Onay; segment ve içerik sürümlerini, kanal setini ve kabul edilen uyarıları kilitler. Gönder, onaylanan sürümle CAS yapar. Arada yapılan düzenleme ve yeniden onay da eski gönder isteğini geçersiz kılar (S5).
321	    - Üretim bir durum değil, kira sütunudur.
322	  - **Mesaj:** `pending → in_flight → sent / retry / failed(neden) / skipped(neden)`.
323	    - `retry → in_flight`.
324	    - Kira dolunca geri alma `in_flight → in_flight` olur (yeni token; `crash_count` artar, D1).
325	    - Temiz bırakma (SIGTERM, S37) mesajı kiralanmadan önceki durumuna döndürür: `in_flight → pending` ya da `in_flight → retry`.
326	    - Zehirli mesaj: `crash_count` 5'e ulaşınca belirsiz sonuç kuralıyla `sent` ya da `failed` olur (D4).
327	  - **Mekanizma:**
328	    - Tek bir Go geçiş tablosu; her geçiş `UPDATE … WHERE status = $from AND version = $v` ile yapılır.
329	    - Kullanıcı eylemlerinde sürüm koşulu zorunludur; `$v` istemcinin gördüğü kampanya sürümüdür. Sistem geçişleri (worker, finalizer) sürüm yerine kira token'ı ya da durum koşulu kullanır.
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 330,
 "limit": 250
}
```

#### Araç sonucu

```
330	    - 0 satır etkilenirse güncel durumla birlikte 409 döner.
331	    - Tablo testi her (durum, eylem) çiftini kapsar.
332	    - Bonus durumlar (`scheduled`, `cancelled`) sonradan eklenebilir.
333	  - **Diyagramlar:** architecture.md §5.
334	- **Gerekçe:** Durum az, geçiş tablosu sıkı. Üretim sırasında API çökerse kira dolar. Tamamlanma yarışını (son iki mesaj aynı anda biter) ayrı bir finalizer çözer.
335	  - (b) geçişleri denetlenemez kılar.
336	  - (c) ve (d) bu ölçek için gereksiz karmaşıklık.
337	- **Bedel:** Yeni bir durum (iptal, zamanlama) eklemek geçiş tablosunu ve testlerini genişletir.
338	- **Revizyon (2026-11-29, bağımsız inceleme):**
339	  - Sürüm koşulu zorunlu oldu; brief ve kanal seti de sürümü artırır. Onay kanal setini ve güncel kitleye karşı render kontrolünü kapsar (B5, B8).
340	  - Mesaj makinesine temiz bırakma ve zehirli mesaj geçişleri eklendi (B1, B12).
341	- **Revizyon (2026-11-30, Faz 4 M4):** Hazır olma ayrıntıda `readiness` olarak verilir ve onayda yeniden ölçülür: üretim sürmüyor; kitle ve içerik var; ulaşılabilir kişi var; içerik güncel en uzun değerlerle sınırlara sığıyor. Uyarılar kimlikleriyle kabul edilir, uyarı varsa gerekçe zorunludur. Onay ve gönder sürümü artırmaz (architecture §4.4); üretim kirası tutulurken ikisi de reddedilir, yoksa biten üretim onayı sessizce düşürürdü. Mesaj durum makinesi `internal/dispatch/state.go`'da tek tablodur; kuyruğa alma da `dispatch.Enqueue`'dadır.
342	- **Revizyon (2026-11-30, M4 kod incelemesi):** Mesaj yazımları kaynak ve hedef durumlarını `internal/dispatch/state.go`'daki geçiş tablosundan alır. Sonuç yazımı (`Apply`) yalnızca bir sonuç eyleminin hedefini (gönderildi, tekrar, başarısız, atlandı) yazar, başka bir durumu reddeder. Kiralama ifadesinin durum listesi kısmi indeks için sabit metindir, o da tablodan üretilir. `TestMessageWritesFollowTheTable` her yazımı veritabanında dener.
343	- **Revizyon (2026-11-30, asenkron genişletme; kullanıcı kararları):** Gönder mesaj oluşturmaz. `approved → sending` CAS'ı ile aynı transaction'da onaylanan her kanalın kitlesi liste olarak dondurulur (`send_audiences`; Y5): kuralın `send_started_at` anındaki ulaşılabilir kişileri, adres başına en küçük kimlikli kişi, o anki adresiyle. Liste boyu 202'nin `queued` değeridir; listeler boşsa geri alınır, 409 `AUDIENCE_EMPTY` (R4e). Mesajları worker'ın genişletme döngüsü (`campaign.Expand`, 200 ms'de bir) bu listeden oluşturur, sonra `expanded_at`'i yazar. Kural yeniden çalışmaz: yeniden başlatmadaki seed kayması ya da arada değişen izin kuyruğa alınan kitleyi değiştirmez. Arada izni kalkan kişi, worker'ın gönderim öncesi kontrolünde `skipped(no_consent)` olur (R6c). Finalizer yalnızca genişletilmiş kampanyayı tamamlar; veritabanı kısıtı da bunu ister. Alternatif (seçilmedi): kuralı genişletmede yeniden çalıştırıp R6c ve Y5 metnini revize etmek.
344	- **İlgili:** R4, R5, R13, R33, R34, R56, Y4, Y6.
345	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi).
346	
347	## D9 — `make test` nerede koşar
348	
349	- **Bağlam:**
350	  - Testler tek komutla koşmalı (R43); ön koşul yalnızca Docker + make (Y22).
351	  - Testlerde Anthropic'e ağ çağrısı olmamalı (R27b).
352	  - Olumsuz senaryolar tekrarlanabilir olmalı (R45).
353	- **Seçenekler:**
354	  - (a) yalnızca konteynerlerde;
355	  - (b) ana makinede Go/Node;
356	  - (c) testcontainers.
357	- **Karar:** (a). Testler portu dışarı açılmayan ayrı bir compose projesinde koşar.
358	  - **Altyapı:** Postgres tmpfs'te. Go modülleri imaja gömülür. `internal: true` ağ Anthropic'i erişilemez kılar.
359	  - **Backend:** `go test -race ./...` gerçek Postgres'e karşı koşar.
360	    - api, worker ve iki mock süreç içinde başlatılır (httptest).
361	    - "Çökme", kirası olan bir worker'ı bırakmak demektir.
362	    - Paralel paketlerin her biri, migration'ları uygulanmış bir şablondan kopyalanan kendi DB'sini alır.
363	  - **Zaman kaynağı:** Zamana bağlı her karar (kira, backoff, `Retry-After`, GCRA, mock rezervasyonu) tek bir SQL fonksiyonundan okunur: `app_now()`.
364	    - Fonksiyon `now()` artı bir ofset döner. Üretimde ofset 0'dır; testler ofset satırını güncelleyerek zamanı ileri sarar. Kira dolumu, backoff ve kesinti testleri gerçek süreyi beklemez (R43f).
365	    - Fonksiyon `STABLE`'dır, bu yüzden zamanı gelen mesaj sorgusunda indeks koşulu olarak kullanılabilir. `VOLATILE` olan `clock_timestamp()` indeks koşulunda kullanılamaz. Kiralama ve slot ayırtma tek ifadelik transaction'lar olduğu için `now()` ifadenin başlangıç zamanıdır. Satır kilidi beklemesi gönderimi yalnızca geciktirir, öne almaz.
366	    - Gerçek zamanda yalnızca hız testleri (R15) koşar. Go tarafındaki süreler (HTTP zaman aşımı, kapanma süresi) testte yapılandırmayla kısaltılır.
367	    - Alternatif: süreleri env ile 1/30 ölçeklemek. Daha basittir, ama testler yine gerçek zamanda bekler ve zamanlamaya duyarlı kalır.
368	  - **Frontend:** Vitest + `vue-tsc`.
369	  - **Ortak test vektörleri:** Karakter sayımı ve render için tek bir JSON dosyasını Go ve Vitest birlikte kullanır.
370	  - **Deterministik hatalar:** Mock hataları paylaşılan bir rastgele akıştan değil `H(seed, anahtar, deneme)`'den türetilir; goroutine sırası sonucu değiştirmez.
371	  - **Bonus:** Playwright, compose yığınına karşı tarayıcı E2E koşar (R57); hedefi eklendiğinde Makefile'a `e2e` adıyla girer.
372	- **Gerekçe:** Değerlendiricide yalnızca Docker ve make yeter; dış ağ yasağı ağ düzeyinde garanti edilir; sonuçlar tekrarlanabilir.
373	  - (b) değerlendiriciye ek kurulum yükler.
374	  - (c) konteyner içinden Docker soketi ister.
375	- **Bedel:** İlk koşuda imaj build süresi (önbellek volume'leri yardımcı olur).
376	- **Revizyon (2026-11-29, bağımsız inceleme):** Önceki metindeki "sahte saat" Go'daydı; ama zaman kararları SQL'de verildiği için Postgres'in saatini ilerletemezdi (B2). Tek zaman kaynağı `app_now()` oldu.
377	- **İlgili:** R27, R43, R44, R45, R57, Y22.
378	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi).
379	
380	## D10 — Uygulama içi yetki kapsamı
381	
382	- **Bağlam:** "Kullanıcı izinleri" alıcıların kanal izni olarak yorumlandı; uygulama girişi MVP dışı (Y1). Yine de yerel servis kötüye kullanılmamalı (R36).
383	- **Seçenekler:**
384	  - (a) giriş yok + localhost sınırı + CSRF ve DNS rebinding koruması;
385	  - (b) statik API token;
386	  - (c) roller ve dört göz onayı olan giriş (R60);
387	  - (d) OIDC.
388	- **Karar:** (a).
389	  - Bir middleware sabit bir aktör (`demo-operator`) ekler ve onaylara yazar; R60 için kanca burasıdır.
390	  - Portlar yalnızca `127.0.0.1`'e açılır, SPA aynı origin'de, CORS izin listesiyle. Hangi portun açıldığı, ağ ayrımı ve veritabanı rolleri D16'da.
391	  - Kimlik doğrulama olmadığı için herhangi bir web sayfası localhost'a POST atabilir (drive-by CSRF). Bu yüzden veri değiştiren her istek `application/json` ve `Idempotency-Key` başlığını zorunlu tutar. Bu, CORS ön kontrolünü (preflight) zorlar; yabancı origin'ler reddedilir. Kayıtlı yanıtın tekrarı yalnızca oluşturma, onay ve gönderde yapılır (D13).
392	  - Host başlığı izin listesi DNS rebinding'i engeller.
393	- **Gerekçe:** Yerel demoda güvenlik kazandırmayan karmaşıklıktan kaçınılır; gerçek bir saldırı yolu (CSRF) yine de kapanır.
394	  - (b) frontend'e gömülmek zorunda olduğu için sahte güvenlik.
395	  - (c) bonus olarak kalır (R60).
396	  - (d) bu kapsam için gereksiz.
397	- **Bedel:** Gerçek hesap verebilirlik yok; dışa açık bir ortamda bu hâliyle kullanılamaz. README'de açıkça yazılır.
398	- **Revizyon (2026-11-29, bağımsız inceleme):** `Idempotency-Key` D10'da tüm veri değiştiren isteklerde, D13'te yalnızca üç istekte zorunluydu; iki karar aynı tanıma bağlandı (B11).
399	- **Revizyon (2026-11-30, Faz 4):** CSRF korumasına `Origin` ve `Sec-Fetch-Site` eklendi. Veri değiştiren bir istekte `Origin` varsa isteğin kendi origin'iyle, port dahil, aynı olmalı; `Sec-Fetch-Site` varsa `same-origin` (ya da `none`) olmalı.
400	  - nginx `Host`'u portuyla iletir (`$http_host`); aksi hâlde başka bir porttaki yerel bir uygulama da istek atabilirdi.
401	  - Host izin listesi ad düzeyindedir (port hariç): `localhost`, `127.0.0.1`, `::1`.
402	  - Alternatif: yalnızca ad düzeyinde `Origin` kontrolü. Aynı makinedeki başka porttan gelen istekleri ayıramazdı.
403	- **İlgili:** R36, R60, Y1.
404	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi).
405	
406	## D11 — Seed'deki kullanıcı alanları
407	
408	- **Bağlam:**
409	  - Birkaç bin sahte kullanıcı gerekiyor; seed deterministik ve idempotent olmalı.
410	  - Örnek brief, projenin hangi gün açıldığından bağımsız olarak sonuç vermeli.
411	  - Uç durumlar içermeli (R19).
412	- **Seçenekler:**
413	  - (a) kullanıcı tablosu + olay tablosu;
414	  - (b) önceden hesaplanmış sayaçlar (`cart_adds_30d` gibi);
415	  - (c) JSONB öznitelikler.
416	- **Karar:** (a).
417	  - **Tablolar:**
418	    - `users`: first_name, last_name, email, email_norm, phone_raw, phone_e164, city_code (→ `cities(code, display, aliases)`), language (tr/en), sms_consent, email_consent, created_at. Normalize sütunlar geçersiz değerde NULL'dır; NULL izin "hayır" demektir.
419	    - `user_events`: user_id, `cart_add` / `purchase`, occurred_at.
420	    - `seed_meta`: version, seed, anchor_at.
421	  - **Yükleme:** 5.000 kullanıcı; deterministik üreteç; advisory lock altında COPY ile bir kez yüklenir.
422	  - **Uç durumlar** sabit ID'lerde:
423	    - NULL dahil izin varyantları;
424	    - boş, 40 karakterlik, Türkçe ve emoji içeren adlar;
425	    - ad olarak `<img onerror>` ve `{{last_name}}`;
426	    - bozuk telefonlar;
427	    - yalnızca büyük/küçük harfi farklı e-postalar;
428	    - paylaşılan telefonlar.
429	  - **Zaman:** Olay zamanları 7/14/30/60/90 gün sınırlarının ±1 gün yakınına düşmez. Her `up`, olayları `now − anchor_at` kadar ileri kaydırır.
430	  - **Dağılım:** Örnek brief için kanal başına yaklaşık 150–400 erişilebilir kişi.
431	- **Gerekçe:** Olay tablosu "son N gün" koşulunu genel tutar ve örnek brief'in olay ve zaman penceresi koşullarını doğal ifade eder.
432	  - (b) yalnızca önceden seçilmiş pencereleri destekler.
433	  - (c) tip ve indeks avantajını kaybettirir.
434	- **Bedel:** Olay tablosu ve indeksi.
435	- **İlgili:** R6, R8, R10, R19, R30, R54.
436	- **Durum:** Kabul (2026-11-28).
437	
438	## D12 — Gönderim durumunun anlamı
439	
440	- **Bağlam:** Dashboard "gönderildi" diyorsa bunun doğrulanabilir bir karşılığı olmalı; teslim takibi kapsam dışı (Y19).
441	- **Seçenekler:**
442	  - (a) `sent` = sağlayıcının kabulü;
443	  - (b) `sent` = istek bizden çıktı;
444	  - (c) `sent` = teslim edildi (teslim raporu, R58).
445	- **Karar:** (a).
446	  - `sent`: sağlayıcı bu anahtarın sorumluluğunu aldı; 2xx ya da önceki kabulün tekrarı. Sağlayıcı kimliği saklanır.
447	  - Belirsiz sonuç, bir tekrar ya da anahtar sorgusu çözene kadar bitmemiş sayılır (D4).
448	  - Başarısızlık nedenleri: `rejected`, `exhausted`, `outcome_unknown` (arayüzde "belirsiz"), `render_limit`, `payload_mismatch` (aynı anahtara farklı içerik; alıcının değil bizim hatamız, metrikle izlenir).
449	  - Atlanma nedenleri: `no_consent`, `invalid_contact`.
450	  - Metrikler yalnızca korunan yazım başarılı olunca artar.
451	  - Arayüzde her durum Türkçe etiket ve açıklamayla gösterilir.
452	- **Gerekçe:** Doğrulanabilen tek gerçek sağlayıcının kabulüdür.
453	  - (b) zaman aşımında belirsiz kalır.
454	  - (c) teslim raporu gerektirir (bonus).
455	- **Bedel:** Sayılar kısa süre geride kalabilir; teslim edilmeyen mesajlar görünmez.
456	- **Revizyon (2026-11-29, bağımsız inceleme):** `payload_mismatch` nedeni eklendi (B7); belirsiz sonuç D4'teki tek kurala bağlandı (B11).
457	- **İlgili:** R20, R22, R58, Y19.
458	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi).
459	
460	## D13 — Tekrarlanan istekler ve eşzamanlı düzenleme
461	
462	- **Bağlam:**
463	  - Ağ tekrarları ve çift tıklama tek bir etki üretmeli.
464	  - İki sekmeden yapılan düzenlemeler birbirini sessizce ezmemeli.
465	  - Aynı anda tek üretim olmalı (R33).
466	- **Seçenekler:**
467	  - (a) DB'de idempotency kaydı + CAS + `If-Match` + üretim kirası;
468	  - (b) bellek içi mutex;
469	  - (c) Redis SETNX;
470	  - (d) son yazan kazanır.
471	- **Karar:** (a).
472	  - **Idempotency kaydı:**
473	    - `Idempotency-Key` veri değiştiren her istekte zorunludur; CSRF koruması da buna dayanır (D10). Kayıtlı yanıtın tekrarı yalnızca oluşturma, onay ve gönderde yapılır. Düzenlemelerde tekrarlanan istek eski `If-Match` ile gelir ve 409 alır; ikinci bir etki oluşmaz.
474	    - (kapsam, anahtar) birincil anahtarlı satır, istek özeti ve yanıtla birlikte, etkiyle aynı transaction'da yazılır.
475	    - Aynı anahtarla eşzamanlı gelen ikinci istek, ilki commit edene kadar bekler ve onun yanıtını tekrarlar; ilki geri alındıysa kendisi devam eder.
476	    - Aynı anahtar, farklı gövde → 422.
477	  - **Geçişler** her durumda CAS ile yapılır: 20 paralel gönder → bir 202, on dokuz 409.
478	  - **Düzenleme ve onay:**
479	    - Segment ve içerik düzenlemeleri değişmez sürüm oluşturur; brief ve kanal seti kampanya satırındadır. Hepsi `If-Match: <kampanya sürümü>` ister ve `campaigns.version`'ı artırır (D8).
480	    - LLM üretim istekleri (`POST …/segment`, `POST …/content`) de birer değişikliktir ve `If-Match` taşır. Sürüm, üretim kirası alınırken ve sonuç yazılırken kontrol edilir; arada değişiklik olduysa sonuç atılır ve 409 döner.
481	    - Segment koşullarının değerleri `PUT /api/campaigns/{id}/segment` ile düzeltilir; sonuç aynı doğrulayıcılardan geçer (R5c).
482	    - Onay ve gönder, kullanıcının gördüğü kampanya sürümünü taşır ve CAS bu sürümle yapılır. B sekmesinde düzenleme ya da yeniden onay yapılmışsa A sekmesinin eski onay ya da gönder isteği 409 alır (S5, S6).
483	    - Gönderde kitle oluşturma 0 satır üretirse transaction geri alınır ve 409 döner (R4e).
484	  - **Üretim:** Kira doluysa ikinci üretim isteği 409 alır.
485	  - **Arayüz:** Butonlar istek süresince pasif kalır.
486	- **Gerekçe:** Etkiyle anahtar kaydı arasında çökme olsa da anlam kesin kalır.
487	  - (b) birden çok API örneğinde çalışmaz.
488	  - (c) DB etkisiyle atomik değil.
489	  - (d) veri kaybettirir.
490	- **Bedel:** İstek başına bir satır ve 24 saatlik temizlik. Tek kampanya sürümü kullanıldığı için farklı bölümlerdeki eşzamanlı düzenlemeler de çakışır; bu bilinçli, çünkü onay tutarlı bir bütünü kilitler. Uzun bir üretimin sonucu, arada yapılan bir düzenleme yüzünden atılabilir; o çağrının LLM maliyeti boşa gider.
491	- **Revizyon (2026-11-29, bağımsız inceleme):**
492	  - `Idempotency-Key` tanımı D10 ile birleştirildi (B11).
493	  - Onay ve gönder kampanya sürümüyle CAS yapar; S5'teki ABA durumu kapandı (B5).
494	  - Segment düzenleme ucu ve boş kitle reddi eklendi (B9, B10).
495	- **Revizyon (2026-11-29, mimari genişletme):** LLM üretim istekleri de `If-Match` taşır; üretim sürerken yapılan bir değişiklik sonucu geçersiz kılar.
496	- **Revizyon (2026-11-30, Faz 4):**
497	  - Yalnızca 2xx yanıtlar saklanır. Hata etkiyle birlikte geri alınır ve anahtarı serbest bırakır; aynı anahtarla yeniden deneme başarılı olabilir.
498	  - Kapsam: yöntem ve yol (oluşturmada `POST /api/campaigns`).
499	  - Yanıt bayt olarak saklanır ve tekrarda bayt bayt döner.
500	  - Eşzamanlı aynı anahtarlı on istekten yalnızca biri etki üretir (`TestConcurrentDuplicatesProduceOneEffect`). Aynı sürümle gelen sekiz eşzamanlı düzenlemeden yalnızca biri geçer (`TestConcurrentEditsOneWins`).
501	- **Revizyon (2026-11-30, Faz 4 M4):** Onay ve gönder de kayıtlı yanıtı tekrar eder. Kapsam kampanya kimliğini içerir (`POST /api/campaigns/{id}/approve`); özet `If-Match`'i ve gövdeyi kapsar, aynı anahtarla başka sürüm ya da gövde 422 alır. Gönderin 202'si küçüktür (durum, sürüm, kanal başına kuyruğa alınan); arayüz ardından kampanyayı okur. Arayüz eylem başına bir anahtarı başarıya kadar tutar ve ağ hatasından sonra aynı anahtarla dener (R39b).
502	- **İlgili:** R4, R5, R33, R39.
503	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi).
504	
505	## D14 — Teknoloji yığını
506	
507	| Konu | Karar | Alternatif | Neden |
508	|---|---|---|---|
509	| Veritabanı | PostgreSQL 16 | MySQL 8; SQLite | SKIP LOCKED, advisory lock, jsonb, şablon DB |
510	| Go HTTP | Standart kütüphane `net/http` (Go 1.22+ yönlendirme) | chi; Gin; Echo | Ek bağımlılık yok |
511	| DB erişimi | `pgx/v5` + elle yazılmış SQL; segment için küçük derleyici | sqlc; GORM | Dinamik SQL şeffaf kalır |
512	| Migration | goose (gömülü), `migrate-seed` işinde | golang-migrate | |
513	| JSON doğrulaması | Üç katman (aşağıda): ham bayt kontrolleri, `santhosh-tekuri/jsonschema/v6`, Go'da anlamsal kurallar | `xeipuuv/gojsonschema`; `google/jsonschema-go`; yalnızca Go struct doğrulaması | Tek şema dosyası; Claude'a giden sürümden desteklenmeyen anahtarlar çıkarılır |
514	| LLM istemcisi | Resmî `anthropic-sdk-go`; model ve effort env'den | — | R61 |
515	| Gözlem | `log/slog` (JSON), `prometheus/client_golang` | zap; zerolog | |
516	| Frontend | Vue 3 + TypeScript + Vite + Vue Router + Pinia; Vitest + Vue Test Utils + `vue-tsc`; ağır UI kütüphanesi yok | Vuetify; PrimeVue | Hafif kalır |
517	| Sunum | nginx (SPA + `/api` proxy; SSE tamponlaması kapalı) | Caddy | |
518	| İmajlar | Çok aşamalı build; sürümü sabit, çok mimarili temel imajlar; root olmayan kullanıcı; exec biçiminde entrypoint | — | R35a, R36g, R42a |
519	
520	**JSON doğrulaması** (LLM çıktısı ve API girdileri):
521	
522	1. **Ham baytlar:** Boyut sınırı ve yinelenen anahtar kontrolü. Go'nun `encoding/json` paketi yinelenen anahtarda sonuncuyu sessizce tutar; `Decoder.Token()` ile anahtarları gezen kısa bir kontrol bunu yakalar. Ek bağımlılık gerekmez.
523	2. **JSON Schema:** `github.com/santhosh-tekuri/jsonschema/v6` (JSON Schema 2020-12).
524	   - Yakaladıkları: eksik zorunlu alan, bilinmeyen alan (`additionalProperties: false`), yanlış tip, enum, `anyOf` dalları.
525	   - Hata çıktısı her ihlalin JSON yolunu verir (ör. `/conditions/0/op`). Bu yollar, onarım denemesinde modele geri gönderilen hata listesini ve arayüzdeki alan bazlı hataları üretir.
526	3. **Go'da anlamsal kurallar:** Şemadan geçen çıktı tipli bir struct'a çözülür (`DisallowUnknownFields` ile). Ardından alan kayıt defteri, 1–365 gün aralığı, kanonikleştirme, render edilmiş metinde 160/80 limitleri, değişkenler ve doğruluk uyarıları kontrol edilir (D5, D6). Bunlar JSON Schema'nın işi değil; örneğin 160 sınırı ancak kişiselleştirmeden sonra kontrol edilebilir.
527	
528	- **Tek şema, iki kullanım:** Şema tek dosyada durur.
529	  - Backend tam şemayla doğrular.
530	  - Claude'a giden sürümden structured outputs'un desteklemediği anahtarlar (`minLength`, `maxLength`, `minimum`, `maximum` vb.) çıkarılır.
531	  - mock-llm bu anahtarlarda gerçek API gibi 400 döndürdüğü için (D6), çıkarma unutulursa testler kırılır.
532	- **Alternatifler:**
533	  - `xeipuuv/gojsonschema`: en fazla draft-07; bakımı yavaşladı.
534	  - `google/jsonschema-go`: Go tiplerinden şema çıkarabiliyor ama daha yeni.
535	  - Yalnızca Go struct doğrulaması: bağımlılık yok, ama Claude'a giden şema ayrıca elle yazılır ve iki kaynak zamanla birbirinden kayar.
536	- Kütüphanenin güncel sürümü ve API'si kod fazında kontrol edilecek.
537	
538	- **Revizyon (2026-11-30, Faz 4):** Sürümler ve uygulamada netleşenler:
539	  - `anthropic-sdk-go/v2` v2.15.0 (API sürümü `2026-10-21`). Key'i `Authorization: Bearer` başlığıyla gönderir. İstemci `option.WithoutEnvironmentDefaults()` ile kurulur: SDK ortamdan hiçbir şey okumaz (`ANTHROPIC_*`, profil dosyası); ayarlar yalnızca `internal/config`'ten gelir. Testi: `TestClientWireContract`.
540	  - `golang.org/x/text` v0.44.0 (NFC). Türkçe harf katlama `internal/textx`'te açık kurallarla yapılır.
541	  - Pinia 4.1.0.
542	  - Lint: `strings.ToLower`/`ToUpper`/`EqualFold` `textx` dışında, SQL kuran paketlerde `fmt.Sprint*`, web'de `toLowerCase`/`toUpperCase` yasak. Standart kurallar Türkçe değil: Go'da `ToUpper("i")` "I", `EqualFold("İ", "i")` false; JS'te `"İ".toLowerCase()` iki kod noktası.
543	- **İlgili:** R24, R36, R40, R42, R61.
544	- **Durum:** Kabul (2026-11-28; 2026-11-30'da Faz 4 uygulamasıyla revize edildi).
545	
546	## D15 — Faz 1'den kalan noktalar
547	
548	| Nokta | Karar | Alternatif |
549	|---|---|---|
550	| Abonelikten çıkma bağlantısı (R9e) | Mesaj başına `{PUBLIC_BASE_URL}/abonelik-iptal/{token}`; token = HMAC(gizli anahtar, mesaj kimliği), anahtar env'den gelir. Yeniden oluşturulan satır aynı baytları üretir (D3, S39). Bağlantının izni kapatan bir endpoint'e gitmesi bonus. | Rastgele token (satır yeniden oluşturulunca içerik değişir); sabit bağlantı |
551	| CTA bağlantısı (Y16) | İsteğe bağlı `campaigns.cta_url`; yalnızca `https` kabul edilir. Yalnızca e-postada kullanılır: sistem bağlantıyı abonelikten çıkma satırından önce ekler. Bu adres R12b'de uyarı üretmez. SMS'te bağlantı yoktur, karakter bütçesi değişmez. | Bağlantıyı LLM'e yazdırmak (uydurma URL riski, R12b) |
552	| Seed zamanı (R19c) | Her açılışta `now − anchor_at` kadar kaydırma (D11) | Her açılışta yeniden seed (kampanyaları siler) |
553	| Canlı akış biçimi (R21b) | SSE (D7) | WebSocket |
554	| Model (R28c) | Varsayılan `claude-opus-5-5`, env ile değiştirilebilir (D6) | — |
555	| Metin normalleştirme | Tüm metin girdileri NFC'ye; sayım kod noktasıyla (R8b) | Normalleştirmesiz (NFD'de "ş" iki karakter sayılır) |
556	| Eşikler | R satırlarındaki öneriler aynen kabul (zaman aşımları, retry, kira, limitler); hız sınırı 90/sn (D2); adım başına ≤ 5 LLM çağrısı (D6); çökme sınırı 5 (D1) | — |
557	
558	- **Revizyon (2026-11-29, bağımsız inceleme):** Abonelikten çıkma token'ı deterministik oldu (B7); hız 90/sn'ye indi (B4); CTA bağlantısı eklendi (B15).
559	- **Revizyon (2026-11-30, Faz 4 M3):** Uygulamada kesinleşenler:
560	  - Bağlantı `{PUBLIC_BASE_URL}/abonelik-iptal/{token}`, token HMAC-SHA256(`UNSUBSCRIBE_HMAC_KEY`, `message_id(kampanya, 'email', alıcı)`) base64url; önizleme gönderimdeki bağlantının aynısını gösterir. `/abonelik-iptal/:token` şimdilik bilgi sayfasıdır.
561	  - Satırın metni sabit: "Bu e-postaları almak istemiyorsanız aboneliğinizden çıkabilirsiniz: <bağlantı>". Kampanya bağlantısı "Kampanya sayfası: <bağlantı>" olarak ondan önce gelir; ikisi de gövde sınırına sayılmaz.
562	  - Geri dönüş metinleri: `first_name` → "Değerli Müşterimiz", `last_name` → boş, `city` → "şehriniz". Süslü parantez içeren bir değer de geri dönüş metnini alır: tek geçişli render onu yorumlamaz, ama mesajda `{{` görünmemeli ve değer yanındaki parantezle de `{{` oluşturamaz (R10g).
563	  - SMS altbilgisi (`SMS_FOOTER`) kendi satırında eklenir ve 160'a sayılır.
564	- **İlgili:** R8, R9, R12, R15, R19, R21, R28, Y16.
565	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi).
566	
567	## D16 — Çalışma zamanı sınırları: portlar, ağlar, veritabanı rolleri ve secret'lar
568	
569	- **Bağlam:**
570	  - Uygulama girişi yok ve sınır yerel demo (D10). Yine de bir servisin yanlış yapılandırılması ya da ele geçirilmesi etkisini dar tutmalı.
571	  - Gerçek kimseye mesaj gitmemeli (R14d); key loglara, hata yanıtlarına ve frontend'e çıkmamalı (R28d).
572	  - Sistem `.env` olmadan da ayağa kalkmalı (R42a); gizli bilgi yalnızca env'den gelmeli (R36a).
573	- **Seçenekler:**
574	  - (a) katmanlı sınırlar: host'a tek açık port, internetsiz iç ağ, bileşen başına veritabanı rolü, servis başına secret;
575	  - (b) düz yapı: tek ağ, tek veritabanı rolü, tüm servislere ortak `env_file`, servis portlarının hepsi `127.0.0.1`'de açık;
576	  - (c) (a) ile aynı, ama `.env`'siz açılışta secret'lar ilk açılışta rastgele üretilip bir volume'de saklanır.
577	- **Karar:** (a).
578	  - **Portlar:** Host'a yalnızca `web` yayınlanır, yalnızca `127.0.0.1`'e; port env ile değişir (R42f). `api`, `worker`, mock'lar ve `postgres` yayınlanmaz. `/metrics`, `/healthz` ve mock inceleme uçlarına iç ağdan erişilir: testlerden ve `docker compose exec` ile.
579	  - **Ağlar:**
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 579,
 "limit": 250
}
```

#### Araç sonucu

```
579	  - **Ağlar:**
580	    - `core` (`internal: true`): bütün servisler; internete çıkış yok.
581	    - `edge`: yalnızca `web` ve `api`. `web` host portunu bu ağ üzerinden yayınlar; `api` Claude API'ye bu ağdan çıkar. İkisinin de internete çıkışı var; dışarıya istek atan kod yolu ise yalnızca `api`'de (Claude). nginx yalnızca `api`'ye proxy yapar.
582	    - Worker'ın ağında internet olmadığı için yanlış girilmiş bir sağlayıcı adresi bile gerçek bir servise ulaşamaz (R14d).
583	  - **Veritabanı rolleri:**
584	    - Migration rolü (`scc_migrator`): Postgres imajının kurduğu yönetici rol; DDL ve rol yönetimi. Yalnızca postgres ve migrate-seed bilir.
585	    - Uygulama rolü (`scc_app`; api, worker): `public` şemasında DML; `segment_versions`, `content_versions` ve `llm_calls`'ta yalnızca INSERT. Seed tablolarını yalnızca okur.
586	    - Mock rolü (`scc_mock`): yalnızca `mock_provider` şeması; uygulama tablolarının verisini okuyamaz ve yazamaz. Tablo adları `pg_catalog`'da her role açıktır.
587	    - İki rol de `clock.app_now()`'ı kullanır (`clock` şeması, D9).
588	  - **Secret'lar:** Her servise yalnızca gereken secret verilir; compose'ta servis başına `environment` kullanılır, ortak `env_file` kullanılmaz.
589	    - `ANTHROPIC_API_KEY` yalnızca `api`'de.
590	    - Abonelikten çıkma HMAC anahtarı (D15) `api` ve `worker`'da.
591	    - DB parolaları yalnızca o rolü kullanan serviste. Tek istisna migrate-seed: rolleri kurup parolalarını her çalışmada yeniden uyguladığı için uygulama ve mock parolalarını da bilir.
592	  - **`.env`'siz açılış (R42a):** Key yoksa mock-llm kullanılır. HMAC anahtarı ve DB parolaları için compose'ta açıkça "yalnızca yerel demo" diye adlandırılmış varsayılanlar bulunur. DB portu yayınlanmadığı ve tek açık port `127.0.0.1`'e bağlı olduğu için bu değerler host dışından kullanılamaz.
593	  - **Loglar ve imajlar:**
594	    - slog işleyicisi adında `authorization`, `password`, `secret`, `token` ya da API, HMAC, imzalama veya özel anahtar (`api_key`, `hmac_key` …) geçen alanları tümüyle gizler.
595	    - Adında `email`, `phone`, `msisdn`, `e164` ya da `recipient` geçen alanları, bu adı taşıyan grupların içindekiler dahil, maskeler: e-posta ilk harfini ve alan adını, telefon son iki hanesini korur (R36e).
596	    - Backend ve web build bağlamlarının ikisi de `.env` dosyalarını dışarıda bırakır; build argümanlarında secret yoktur.
597	- **Gerekçe:** Her sınır, bir yanlış yapılandırmanın ya da hatanın etkisini daraltır.
598	  - Worker'a gerçek bir adres girilse bile ağ çıkışı yoktur; mock-provider uygulama verisine erişemez; uygulama rolü değişmez sürümleri değiştiremez.
599	  - Tek açık port, kurulumdaki port çakışması riskini de (requirements.md §6) azaltır.
600	  - (b) daha basittir, ama bu korumaları yalnızca kod disiplinine bırakır.
601	  - (c) repoda hiç varsayılan bırakmaz; ama ilk açılışa bir adım ekler ve volume silinince abonelikten çıkma token'ları değişir.
602	- **Bedel:**
603	  - Compose dosyası iki ağ ve servis başına ortam değişkenleriyle uzar; migration'lar rolleri ve yetkileri de kurar.
604	  - Değerlendirici iç uçlara `docker compose exec` ile ulaşır; bu komutlar README'de yazılır.
605	  - Compose'taki demo varsayılanları gizli değildir; gizli bilgi taramasında (R36a) bilinçli istisna olarak kaydedilir.
606	- **Revizyon (2026-11-29, Faz 3 uygulaması):** Bağımsız plan incelemesi dört noktayı düzeltti; çıkış durumu ölçüldü.
607	  - "İnternete yalnızca api çıkar" yanlıştı: `web` de NAT'lı `edge` ağında. Ölçüm: worker ve mock-provider'dan çıkış yok; api ve web'den var. Web için masquerade'i kapalı ayrı bir ağ denendi; Docker Desktop'ta çıkışı engellemedi, bu yüzden alınmadı.
608	  - migrate-seed'in uygulama ve mock parolalarını bilmesi açık istisna olarak yazıldı.
609	  - Migration rolü adlandırıldı: `scc_migrator`, imajın yönetici rolü. Alternatif: init betiğiyle süper kullanıcı olmayan bir sahip rol.
610	  - Mock rolü için "göremez" yerine "verisini okuyamaz ve yazamaz" yazıldı.
611	- **Revizyon (2026-11-29, Faz 3 kapanış denetimi):** Maskeleme ve `.dockerignore` iddialarının kodda tam karşılığı yoktu.
612	  - `logx` telefon ve e-postayı maskelemiyordu; "adında `key` geçen" kuralı yalnızca API key'i kapsıyordu.
613	  - `web/.dockerignore` env dosyalarını dışarıda bırakmıyordu.
614	  - Kod karara uyduruldu ve testlendi (`TestPersonalDataIsMasked`, `TestMaskPersonal`, `TestDockerignoresKeepEnvFilesOut`).
615	- **Revizyon (2026-11-30, Faz 4 M4):** Worker `PUBLIC_BASE_URL` ve `UNSUBSCRIBE_HMAC_KEY`'i de okur: abonelik bağlantısı gönderimde render edilir; api ile worker'da farklı olurlarsa önizlemedeki bağlantı gidenden farklı olur. `SEND_RATE_PER_SECOND` worker ve api'de okunur (dashboard sınırı gösterir); 1–100 dışı değer başlangıç hatasıdır. Yeni tablo `send_attempts`: `scc_app` yalnızca SELECT ve INSERT.
616	- **İlgili:** R14, R28, R36, R42, Y1.
617	- **Durum:** Kabul (2026-11-29; aynı gün Faz 3 uygulaması ve kapanış denetimiyle revize edildi).
618	
619	## D17 — Faz 3 iskeleti: imajlar, araçlar, seed ve test düzeni
620	
621	- **Bağlam:** Faz 3'ün hedefi iş mantığı olmadan çalışan bir iskelet ve geliştirme araçları.
622	  - `docker compose up` `.env` olmadan çalışmalı (R42a); servisler healthcheck'lerle doğru sırada kalkmalı.
623	  - Seed tekrar çalıştırılabilir olmalı (R19b); Postgres host'ta 5432'yi işgal etmemeli.
624	  - İmajlar arm64 ve amd64'te çalışmalı; `make test` container içinde koşmalı (R43).
625	  - Plan, bu sohbeti görmeyen bir plan ajanının tasarımıyla karşılaştırılarak hazırlandı; uygulamada her madde ölçüldü.
626	- **Karar ve alternatifler:**
627	
628	| Konu | Karar | Alternatif | Neden |
629	|---|---|---|---|
630	| Backend imajları | Tek Dockerfile, birden çok hedef: `app` (`scc api`, `worker`, `migrate-seed`), `mock-provider`, `mock-llm`, `tools`, `test`, `lint` | Her servise ayrı Dockerfile | Tek Go derlemesi; mock kodu uygulama imajına girmez |
631	| Runtime imajı | distroless static, uid 65532; healthcheck'ler exec biçiminde `probe` binary'siyle | alpine + wget | Kabuk yok, saldırı yüzeyi küçük; `probe` iç kontroller için de kullanılır |
632	| Taban imajlar | Index digest'iyle sabit: golang 1.27.4-trixie, postgres 16.16-alpine3.24, node 26.13.1 (LTS), nginx 1.30.8-alpine3.24, golangci-lint v2.15.0 (binary'si kopyalanır) | Etiketle sabitleme | Index digest iki mimariyi de kapsar; `platform:` yok |
633	| Race testleri | Test aşaması glibc'li trixie üzerinde, hedef platformda; std ve bağımlılıklar `-race` ile imaja önceden derlenir | alpine (musl) | musl'de race detector sorunlu; bağımlılık katmanı yalnızca go.mod ile değişir, her kod değişikliğinde disk dolmaz |
634	| Çapraz derleme | Build aşaması `$BUILDPLATFORM`'da, CGO kapalı | Emülasyonla derleme | amd64 imajı arm64'te yerel hızla derlenir |
635	| TypeScript | 6.0.3 | 7.0 (Go ile yazılan yeni derleyici) | typescript-eslint yalnızca `< 6.1` destekliyor |
636	| nginx | Resmî imaj + kendi non-root yapılandırması; `resolver 127.0.0.11` ve değişkenli `proxy_pass` | `nginx-unprivileged` imajı; sabit upstream | unprivileged imaj geride (1.30.6). Ölçüm: api'nin IP'si değişince web yeniden başlatılmadan 1 sn içinde yeni api'ye ulaştı |
637	| Postgres yerel ayarı | `--locale=C` | Varsayılan | musl ile glibc arasında collation farkı olmaz; Türkçe harf katlama zaten Go'da (D5) |
638	| Zaman | `clock` şeması: `clock.app_clock` ve `clock.app_now()` | `public` şeması | Mock rolü `public`'e erişmeden saati kullanabilir |
639	| Seed kapsamı | Tam R19: 5.000 kullanıcı, 20 sabit uç durum, örnek brief kitlesi kanal başına 150–400 (ölçüm: SMS 192, e-posta 215) | Temel veri şimdi, uç durumlar Faz 4'te | Sonradan değişiklik seed sürümünü ve `make reset`'i gerektirir |
640	| Seed üreteci | Repodaki splitmix64; yalnızca tamsayı aritmetiği (olasılıklar tamsayı yüzde); altın SHA-256 testi; deterministik birincil anahtarlar | `math/rand`, kayan nokta | Kayan nokta arm64'te farklı yuvarlanabilir (FMA); veri iki mimaride aynı olmalı |
641	| Seed uyuşmazlığı | Sürüm, tohum ya da kullanıcı sayısı değişirse migrate-seed "`make reset`" hatasıyla durur | Otomatik yeniden yükleme | Kampanya verisini sessizce silmemek |
642	| Zaman kaydırma | Olaylar, `users.created_at` ve `anchor_at` birlikte kaydırılır; 1 sn altı fark yok sayılır | Yalnızca olaylar (D11) | Her satırın çapaya uzaklığı korunur |
643	| Seed telefonları | `+90 500 0xx xx xx` bloğu | Gerçek operatör blokları | Resmî kurgusal blok bulunamadı. Abone kısmı 0 ile başladığı için kullanımda olmadığı varsayılır; bu bir varsayım, doğrulama değil. Hiçbir mesaj gerçek numaraya gitmez |
644	| Env değişkenleri | Tek kayıt defteri (`internal/config`); başka paketlerde `os.Getenv` lint ile yasak | Her pakette doğrudan okuma | R49d makineyle denetlenir |
645	| R49d yorumu | `.env.example` = compose'un `${…}` ile okuduğu kullanıcı değişkenleri = kayıt defteri. Her Go servisinin `environment:` anahtarları = kayıt defterinde o servise ait olanlar | Kodun okuduğu her değişkeni `.env.example`'a yazmak | Compose'un kurduğu iç değerleri `.env`'de ayarlamak etkisiz olurdu |
646	| Test düzeni | Ayrı compose projesi, internetsiz `sandbox` ağı, tmpfs Postgres, testlere özel sabit parolalar; paket başına şablon veritabanı; rol yarışları için kısa yeniden deneme | Host'ta Go, testcontainers | Değerlendiricide yalnızca Docker ve make gerekir (Y22) |
647	| Politika testleri | compose, Dockerfile, Makefile, `.env.example`, dokümanlar ve `ai-sessions/` testle denetlenir | Yalnızca inceleme | D16 kuralları (tek port, ağlar, servis başına secret) kod incelemesine kalmaz |
648	| docs-check kapsamı | README, CLAUDE.md, DECISIONS.md, `ai-sessions/README.md`, `docs/` ve `.claude/`; gereksinim matrisi ve case metni hariç. Zorunlu bir doküman eksikse kontrol hata verir | Bütün markdown | Gereksinim matrisi ileri faz hedeflerini (ör. bonus E2E) planlar; talimat değildir |
649	| Web portu | `WEB_PORT` varsayılanı 8088 | 8080 | 8080, 3000 ve 5173 geliştirme makinelerinde sık dolu |
650	| Proxy kanıtı | `/api/` altındaki her bilinmeyen yol Go'dan JSON 404 döner; ek uç yok | `/api/status` | "Yalnızca health endpoint" kapsamı korunur |
651	
652	- **Bedel:**
653	  - Test imajı ilk derlemede büyüktür; Docker diski dar makinelerde temizlik gerekebilir.
654	  - Kendi paketlerimiz her `make test`'te yeniden derlenir.
655	  - Seed değişikliği `make reset` ister.
656	- **İlgili:** R19, R23, R27, R36, R42, R43, R49, R50, Y22; D9, D11, D14, D16.
657	- **Revizyon (2026-11-29, Faz 3 denetimi):** `requirements-auditor`'ın ilk koşusu kodun bu karardan saptığı yerleri buldu; kod karara uyduruldu.
658	  - Seed olasılıkları kayan noktalıydı; tamsayı yüzdeye çevrildi (seed sürümü 2). Altın digest darwin/arm64, linux/arm64 ve emülasyonlu linux/amd64'te aynı çıktı.
659	  - docs-check, `make test` içinde DECISIONS.md'yi görmüyordu: dosya test imajında yoktu ve eksik dosya sessizce atlanıyordu. Artık imajda; zorunlu doküman eksikse kontrol hata verir. Çok hedefli `make` satırlarında her hedef denetlenir.
660	  - commit-gate, zaman aşımında ve JSON ayrıştırıcı yokken commit'i geçiriyordu. Artık yavaş adımlar 1.100 sn'lik tek bir bütçeyi paylaşır; süre dolarsa ya da girdi okunamazsa commit engellenir. Karar yolları `TestCommitGate` ile sınanır.
661	  - pgx, URL'de olmayan ayarları `PG*` ortam değişkenlerinden okuyordu; bu ayarlar artık sıfırlanır (`TestConfigIgnoresPGEnvironment`).
662	  - Yeni testler: R19c (kaydırmadan sonra örnek brief aynı kitleyi bulur), R23b (DB geri gelince readiness kendiliğinden 200'e döner), `.gitignore`'un `.env` dosyalarını dışarıda tutması.
663	- **Durum:** Kabul (2026-11-29; Faz 3 planıyla onaylandı; aynı gün denetim bulgularıyla kod karara uyduruldu).
664	
665	## D18 — Gizli bilgi korumaları ve CI
666	
667	- **Bağlam:** `ai-sessions/` altındaki oturum kayıtları paylaşılacak (R50). Claude'un okuduğu ya da ekrana bastığı her şey bu kayıtlara girer; API key ne kayıtlara ne repoya girmeli (R51b). CI her push ve PR'da lint, test ve smoke testi koşmalı (R55). Kullanıcı isteği (2026-11-29): `.env` için Read/Edit deny kuralı; `.env` okuyan ya da `git commit --no-verify` ile pre-commit taramasını atlayan Bash komutlarını durduran bir PreToolUse hook'u; gitleaks pre-commit taraması (`ai-sessions/` dahil); GitHub Actions CI. Sözdizimi Claude Code dokümanından ve yayımlanmış ayar şemasından doğrulandı.
668	- **Seçenekler:**
669	  - (a) Katmanlı koruma: izin kuralları + bash-guard hook'u + commit-gate + git pre-commit hook'unda gitleaks (sabit Docker imajı) + CI.
670	  - (b) İzin kuralları ve pre-commit framework'ünün (pre-commit.com) gitleaks hook'u.
671	  - (c) Claude Code sandbox'ı: Bash komutlarında işletim sistemi düzeyinde okuma yasağı.
672	- **Karar:** (a).
673	  - İzin kuralları `Read(//**/.env)` ve `Edit(//**/.env)`. Dokümana göre `./path` oturumun o anki dizinine göre çözülür; bu oturumda dizin `backend/`'e kaydığında `./.env` kökü kapsamazdı. `Write(path)` kuralları eşleşmez; `Read` deny kuralı Write'ı da kapsar.
674	  - Hook'lar exec biçiminde (`command` + `args`) ve `onFailure: block`. Hook çökerse ya da zaman aşımına uğrarsa komut engellenir (Claude Code 2.1.295+; ortamdaki sürüm 2.1.330).
675	  - bash-guard her Bash komutunda çalışır; komutu kabuk gibi ayrıştırır (tırnaklar, `;`, `&&`, `$(...)`, `sh -c`) ve dört grup komutu engeller: `.env` okuma, kökten özyinelemeli arama, `.env` değerlerini basma, pre-commit taramasını atlama ya da kapatma.
676	  - gitleaks v8.30.1, index digest'iyle sabit; container `--network none` koşar, bulgular maskelenir. Pre-commit staged hâlleri ve her commit'te `ai-sessions/`'ın tamamını tarar. `make secrets-scan` git geçmişini ve commit'lenebilecek bütün dosyaları tarar.
677	  - CI: GitHub Actions, `ubuntu-24.04` (amd64). `actions/checkout` commit SHA'sıyla sabit, token salt okunur, gizli bilgi kullanılmaz. Dört iş: lint (actionlint dahil), `make test`, `make up` + `make smoke`, `make secrets-scan`.
678	- **Gerekçe:**
679	  - Doküman, deny kurallarının dosyayı adlandırmadan okuyan komutları (`grep -r pattern .`) ve dosyayı kendisi açan betikleri kapsamadığını yazıyor; bash-guard bu boşluğu daraltır.
680	  - (b)'deki pre-commit framework'ü host'ta Python ister (Y22) ve `SKIP=gitleaks` ile atlanabilir.
681	  - (c) en güçlü korumadır, ama her komutun çalışma biçimini değiştirir (Docker soketi, ağ izinleri). Ayrı bir karar olarak öneriliyor.
682	  - CI, GitHub runner'ları amd64 olduğu için native amd64 koşusunu da sağlar (R42a).
683	- **Bedel:**
684	  - bash-guard metinde `.env` geçen her komutu engeller; bunların bir kısmı yanlış alarmdır. `.env.example` ve kaçışlı `\.env` serbesttir.
685	  - Her commit Docker ister; Docker kapalıyken commit reddedilir.
686	  - CI imajları her koşuda sıfırdan derler (birkaç dakika).
687	- **Açık:** (c) sandbox önerisi kullanıcının kararını bekliyor. CI'nın GitHub'daki ilk koşusu push gerektirir.
688	- **İlgili:** R27, R28, R41, R48, R50, R51, R55, Y22; D16, D17.
689	- **Durum:** Kabul (2026-11-29; kullanıcı isteğiyle, Faz 3 içinde).
690	
691	## D19 — API sözleşmesi ve istek kapısı
692	
693	- **Bağlam:** Faz 4'te uçlar, başlıklar, hata zarfı ve canlı akış koda döküldü. Ayrıntılı sözleşme [docs/api.md](docs/api.md)'de.
694	- **Karar ve alternatifler:**
695	
696	| Konu | Karar | Alternatif | Neden |
697	|---|---|---|---|
698	| Sürüm | Yanıtlarda `ETag: "<version>"`; düzenlemeler `If-Match` ister (yoksa 428), eski sürüm 409 ve `current_version` | Sürümü gövdede taşımak | Standart HTTP başlıkları; istemci ve testler sürümü tek yerden okur |
699	| Hata zarfı | `code`, `message`, `params`, `errors[]` (JSON pointer, alan kodu, parametreler) | Yalnızca kod ve mesaj | Arayüz hatayı alanın yanında gösterir; aynı liste onarım isteğine de gider |
700	| Kod kayıt defteri | `internal/apperr` kodları ve HTTP durumlarını tutar; `docs/api.md` ve `web/src/i18n/errors.ts` aynı kodları listeler; `TestErrorCodesDocumented` üçünü karşılaştırır | Kodları handler'larda serbest metin olarak yazmak | Belge, arayüz ve kod birbirinden kaymaz |
701	| İstek doğrulaması | Ham bayt (64 KiB, UTF-8, tek değer, yinelenen anahtar yok, metinlerde U+0000 yok) → JSON Schema → katı çözüm → alan kuralları | Yalnızca Go struct'ına çözmek | Go'nun çözücüsü eksik alanı sıfırlar, yinelenen anahtarda sonuncuyu tutar (D14) |
702	| Yol ve yöntem | Bilinen yolda yanlış yöntem 405 ve `Allow`; bilinmeyen yol JSON 404 | Her ikisine 404 | İstemci hatası ayırt edilir; smoke testi 404'ün Go'dan geldiğini görür |
703	| Liste | Yeniden eskiye, `(created_at, id)` üzerinden opak imleç | Sayfa numarası | Eşzamanlı eklemelerde kayma olmaz |
704	| Kimlikler | Kampanya, sürüm ve çağrı kimlikleri Go'da UUIDv4; mesaj kimliği SQL'de UUIDv5 (D3) | Sequence | Uygulama rolüne sequence yetkisi gerekmez; kimlik istemciye sızdırılabilir bir sıra taşımaz |
705	| Elle kural | `PUT /segment` her geçerli kuralı kabul eder; arayüz yalnızca değer düzeltmeye izin verir (Y7) | Sunucuda da yapısal değişikliği reddetmek | Koruma doğrulayıcıdadır; kısıt arayüzün sadeliği için |
706	
707	- **Revizyon (2026-11-30, M2):** Ham bayt kontrolü metinlerde U+0000'ı da reddeder (`NUL_CHARACTER`); önceden böyle bir brief veritabanında hata verip 500 dönüyordu. Aynı kontrol LLM çıktısına da uygulanır. Brief'in kırpılması iki tarafta aynı kümeyle yapılır (`textx.TrimSpace`, `trimSpace`; ortak vektörler).
708	- **İlgili:** R1, R4, R5, R21, R33, R36, R39, Y7, Y24; D7, D10, D13.
709	- **Durum:** Kabul (2026-11-30; Faz 4 planıyla onaylandı).
710	
711	## D20 — LLM istemcisi ve çalıştırma döngüsü
712	
713	- **Bağlam:** Faz 4 M2'de brief'ten kitle kuralını LLM üretir (key yoksa mock-llm, varsa Claude). Key olmadığı için gerçek API canlı doğrulanamıyor (Risk 1). Bu yüzden istek biçimi testle sabitlenir, mock gerçek API'nin kurallarını uygular (D21) ve her çıktı backend'de doğrulanır (D5).
714	- **Karar ve alternatifler:**
715	
716	| Konu | Karar | Alternatif | Neden |
717	|---|---|---|---|
718	| İstemci | `option.WithoutEnvironmentDefaults()`: base URL ve key yalnızca `internal/config`'ten gelir. SDK retry'ı kapalı (`WithMaxRetries(0)`); istek ve yanıt dökümleri kullanılmaz | SDK varsayılanları | `ANTHROPIC_*` değişkenleri ve profil dosyaları isteği sessizce değiştiremez. Retry'lar çarpılmaz. Dökümler key başlığını içerir |
719	| İstek | SDK'nın beta ad alanı (`client.Beta.Messages.New`): `output_config.format` ile JSON Schema, `output_config.effort`; refusal fallback açıksa `fallbacks: "default"` ve beta başlığı. `thinking`, sampling parametreleri, prefill ve `tool_choice` gönderilmez | Kararlı ad alanı ve JSON'u prompt'ta istemek | Fallback yalnızca beta'da. Şema uyumunu API zorlar; backend yine de doğrular. claude-opus-5-5'te bu parametreler 400 döner |
720	| Effort ve `max_tokens` | `LLM_EFFORT=low`; segment için `max_tokens` 16.000 (düşünme de bu bütçeden düşer) | `medium` (modelin varsayılanı) | İş basit; gecikme önemli. Gerçek modelde ölçülemedi |
721	| Refusal fallback | Açık; `LLM_REFUSAL_FALLBACK=off` kapatır. Yedek modelin çıktısı da aynı doğrulayıcıdan geçer. Yanıtı veren model `llm_calls.served_model`'e, kullanıldığı da `fallback_used`'a yazılır ve arayüzde gösterilir | Kapalı: ret `LLM_REFUSED` ile biter | Gerçek modeldeki ret kullanıcıya hata yerine yanıt olarak döner. API alanı reddederse her çağrı 400 alır; o zaman değişkenle kapatılır (README) |
722	| Hata sınıfları | 408, 409, 429, 5xx (529 dahil) ve bağlantı hataları geçicidir: en fazla 2 retry. Bekleme max(`retry-after`, 1 sn·2ⁿ⁻¹ ±%20), istek içinde bir zamanlayıcıyla. `retry-after` kırpılmaz: tamsayı saniye, HTTP tarihi ya da `retry-after-ms` okunur; geçersiz değer (kesirli, negatif, `inf`) yok sayılır ve geri çekilme uygulanır. Adımın kalan süresine sığmayan `retry-after` adımı bitirir; erken denenmez. 400, 401, 403 ve 404 kesindir, retry yoktur. `refusal` durdurur. `max_tokens` geçersizdir; çıktı tam görünse bile kullanılmaz (`OUTPUT_TRUNCATED`). Doğrulama hatası en fazla 2 onarım alır. `uninterpretable` nihaidir, onarılmaz | SDK'nın retry'ı | Her deneme kaydedilir; bütçe tek yerde tutulur (D6) |
723	| Bütçe | Adım başına en fazla 5 çağrı (1 + 2 retry + 2 onarım) | Ayrı bütçeler | D6; `TestCallBudgetIsFive` |
724	| Zaman aşımları | Çağrı 30 sn, adım 100 sn; istemci giderse çağrı iptal edilir | Tek zaman aşımı | Üretim kirası (120 sn) adımdan uzundur: çalışan adım kirasını kaybetmez. Çöken api kampanyayı en geç 120 sn sonra bırakır |
725	| Onarım | Tek turluk yeni istek: zarfta brief, önceki çıktı ve JSON yollu hatalar; asistan turu geri gönderilmez | Çok turlu konuşma | Prefill yasağı ve düşünme blokları yüzünden çok turlu yapı kırılgan |
726	| Zarf | Kullanıcı mesajı tek JSON nesnesi: `brief`, onarımda `repair` | Serbest metin, etiketler | Brief'teki metin (`</brief>` gibi) prompt'un yapısını bozamaz; alıcı verisi gitmez (R30d) |
727	| Kayıt | Her deneme `llm_calls`'a yazılır, istemci gitse de (`context.WithoutCancel`, 5 sn süre sınırıyla): `run_id`, tür (`initial`, `retry`, `repair`), sonuç, HTTP durumu, yanıtı veren model, doğrulama hataları, ham çıktı (en fazla 64 KiB). U+0000, Postgres saklayamadığı için U+FFFD olarak yazılır. İstek başlıkları ve key kaydedilmez | Yalnız başarılı çağrıyı kaydetmek | R32 denetimi; arayüz deneme sayısını buradan gösterir |
728	| Prompt | `internal/llm/prompts/segment.v1.txt` gömülüdür. Yeni metin yeni dosya ve yeni sürüm demektir; yayımlanmış her prompt'un özeti testte sabittir (`TestPublishedPromptsDoNotChange`) | Kodda sabit metin | Her `llm_calls` satırı gönderildiği metni sürümüyle anar |
729	| Kira ve yazım | Kira tek UPDATE'le alınır (sürüm, düzenlenebilir durum, boş kira). LLM çağrısı transaction dışında yapılır. Sonuç sürüm ve kira token'ıyla tek CAS'la yazılır; başarısızlıkta ya da istemci gidince kira bırakılır (5 sn süre sınırıyla). Kirası dolup başkasına geçen üretim yazamaz | Çağrı boyunca `SELECT … FOR UPDATE` | LLM süresince satır kilidi tutulmaz. Arada yapılan düzenleme kazanır, sonuç atılır (D13) |
730	
731	- **Bedel:** Fallback alanı, yanıtı veren modelin bildirimi ve `usage` ayrıntıları gerçek API'de doğrulanamadı; mock'un `fallback` senaryosu SDK'nın ayrıştırmasını sınar. `retry-after` testi gerçek zamanda en az 1 sn bekler.
732	- **Revizyon (2026-11-30, M3):** Akışlı çağrılar (D23) aynı döngüden geçer: retry, onarım ve beş çağrılık bütçe ortaktır; bir `Observer` metni geldikçe alır. Akışa özgü sonuçlar: akış ortasındaki hata olayı türüne göre sınıflanır (200 durumundan sonra gelir); `message_stop` olmadan kopan akış `stream_incomplete` olur ve yeniden denenir, metni doğrulanmaz; zamanlayıcıların kestiği çağrı `first_event_timeout`, `idle_timeout` ya da `total_timeout` kaydıyla zaman aşımıdır. Akış çağrılarında SDK'ya istek süresi verilmez: gövdenin okunmasını da kısıtlardı.
733	- **İlgili:** R2, R24–R26, R28, R30, R32, R33d; D5, D6, D13, D21, D23.
734	- **Durum:** Kabul (2026-11-30; Faz 4 planının 3. ve 6. kararları).
735	
736	## D21 — mock-llm ve api-smoke
737	
738	- **Bağlam:** Key yokken akış mock-llm ile çalışır (R29), testler ağa çıkmaz (R27b). Mock'un gevşek olması, üretimde 400 alacak bir isteğin testlerde geçmesi demektir.
739	- **Karar ve alternatifler:**
740	
741	| Konu | Karar | Alternatif | Neden |
742	|---|---|---|---|
743	| Wire | Gerçek API'nin yanıt ve hata biçimi (`request-id` dahil); boş düşünme bloğu; yalnızca sabit mock anahtarı kabul edilir, başka her anahtar 401 alır | Süreç içi sahte istemci | Her testte SDK'nın kendi ayrıştırıcısı koşar; gerçek key'in mock'a gitmediği kanıtlanır |
744	| İstek denetimi | Gerçek API'nin 400'leri: sampling parametreleri, prefill, zorunlu `tool_choice`, kapalı ya da bütçeli thinking, desteklenmeyen şema anahtarları, `additionalProperties: false` eksikliği, `type` ya da `properties` yanında `anyOf`, isteğe bağlı ve birleşim tipli parametre sınırları, beta başlığı olmadan `fallbacks`, bilinmeyen alan, eksik `anthropic-version` | Denetimsiz mock | Üretimde reddedilecek istek testte de kırılır (`TestRequestChecksMatchTheRealAPI`) |
745	| Beyin | Brief `textx.FoldKey` ile katlanır; birkaç Türkçe kalıp tanınır: şehir (şemadaki listeden, "dışında" ile `not_in`), "son N gün/hafta/ay", sepet, alışveriş yapan ya da yapmayan, dil, kanal. İfade edilemeyen ölçütler (yaş, cinsiyet, sadakat, doğum günü) `unmapped`'e alıntılanır. Hiçbir ölçüt yoksa `uninterpretable`: "Mock bu brief'i yorumlayamadı" | Sabit yanıt | Örnek brief Y2'deki kuralı birebir verir (R2b); tanımadığı brief'te kural uydurmaz (R29e) |
746	| Senaryolar | Brief'teki `[mock:<ad>]` ya da `MOCK_LLM_SCENARIO`. `_once` senaryoları her üretimin ilk çağrısını bozar, onarımı ya da retry'ı başarılı olur: onarım senaryoları istekteki onarım alanına bakar; retry aynı gövdeyi tekrarladığı için `rate_limited_once` bir gövdenin tek sayılı görülmelerini 429'la yanıtlar. `rate_limited_long` iki dakika sonrasını HTTP tarihiyle bildirir (adıma sığmayan bekleme). Bilinmeyen ad 400 döner | Yalnız env | Değerlendirici onarımı ve hata durumlarını yeniden başlatmadan canlı görür (R29d); yazım hatası sessizce `ok` olmaz |
747	| SQL injection | `sql_injection` şehir değerini `İstanbul'; DROP TABLE users;--` yapar. Doğrulayıcı onu `UNKNOWN_CITY` ile yoluyla reddeder; onarımlar da reddedilir; 422 `LLM_OUTPUT_INVALID`. `sql_injection_once` onarımın çalıştığını gösterir | — | Model çıktısının yalnızca veri olduğunun kanıtı (R30a): `users` sayısı değişmez, sürüm yazılmaz |
748	| Test kancası | `Deps.OnRequest` gelen gövdeleri testlere verir | — | Golden request (R28e) ve kişisel veri kontrolü (R30d) |
749	| api-smoke | v2: kural üretimi; birebir kural (jsonb eşitliği) ve sayılar = referans SQL; elle düzeltme; injection → 422, `users` sayısı aynı, sürüm yok. Değerler psql'e değişken olarak bağlanır, SQL metnine girmez. LLM çağrılarına adım bütçesine uyan 110 sn verilir. Sağlayıcı `claude` ise birebir kontroller ve mock senaryoları atlanır | Go istemcisi | Faz 4 planının 4. kararı: host'ta yalnızca sh, curl ve psql (container'da) |
750	
751	- **Revizyon (2026-11-30, M3):**
752	  - Mock `stream: true` isteklerini gerçek olay dizisiyle yanıtlar: `message_start`, `ping`, boş düşünme bloğu ve `signature_delta`, rastgele kod noktası sınırlarında (JSON kaçışlarının içinden de) bölünmüş `text_delta`'lar, araya `ping`'ler, `message_delta`, `message_stop`; parçalar arası gecikme `MOCK_LLM_CHUNK_DELAY_MS` (80).
753	  - Her senaryo önce bir yanıt planına dönüşür; plan JSON ya da SSE olarak yazılır. Akıştan önceki hatalar (429, 529, 5xx) iki biçimde de HTTP hatasıdır.
754	  - İçerik beyni: brief'in tonu ("samimi" → sen, "resmi" ya da hiçbiri → siz), sepet ifadesi ve indirimi; SMS ve konu, zarftaki en uzun değerlerle sınıra sığan ilk şablon. İndirimi SMS'te "%30", gövdede "yüzde 30" diye yazar.
755	  - Yeni senaryolar: `wrong_discount` ve `invented_link` (R12 uyarılarını canlı göstermek için, kullanıcı isteği), `sms_too_long`, `sms_too_long_once`, `unknown_variable`, `stream_error`, `stream_error_once`, `cut`, `slow_stream`, `slow_thinking`, `stall`, `ping_gap`.
756	  - Akış senaryoları yalnızca akışlı çağrıyı etkiler; stream'siz kitle adımı normal yanıt alır. Böylece senaryo, arayüzde içerik adımına kadar gelinip görülebilir.
757	  - api-smoke v3: nginx üzerinden içerik akışı (en az 5 `field_delta`, ilk ve son bayt arasında ≥ 1 sn), örnek brief'te uyarı 0, en kötü durumda SMS ≤ 160 ve konu ≤ 80, iki R12 senaryosunun uyarıları.
758	- **Bedel:** Beyin bir model değildir; README sınırlarını yazar. Mock'un kuralları gerçek API'den ayrışabilir; ayrışma ancak key'le koşan canlı smoke testinde (R28f, Faz 6) görülür.
759	- **Revizyon (2026-11-30, Faz 4 M4):** mock-provider tamamlandı: anahtar başına rezervasyon (30 sn'de devralma, token'la kabul); `H(tohum, anahtar, deneme)` ile deterministik hatalar (%5 503, %3 429 ve `Retry-After: 1–3`, %1 kabulden sonra geç yanıt); 50–500 ms gecikme; kendi sınırı (kanal başına herhangi bir 1 sn'de 100; aşan istek 429, gövde kodu `rate_limited`, enjekte 429'un kodu `injected_429`, `request_log`'da ayrı sonuçlar); durum ucu (`GET /v1/messages/{key}`) ve inceleme ucu (`GET /v1/inspect`). Kayıtlar varış zamanıyla yazılır. api-smoke v4: örnek brief onay, gönder ve `completed`'a gider; demo brief binlerce mesajla gönderilir ve dashboard'un istek/sn'si örneklenir; ikisinde de send-check koşar (D24).
760	- **Revizyon (2026-11-30, M4 kod incelemesi):** Senaryolu testler için mock-provider'a bir ret hatası eklendi (`FaultReject`: 422 `invalid_recipient`). Yalnızca test planıyla seçilir, yüzdelerle hiç üretilmez.
761	- **İlgili:** R2b, R24b, R27, R28e, R29, R30, R42c; D6, D9, D20.
762	- **Durum:** Kabul (2026-11-30; Faz 4 planının 4. ve 7. kararları).
763	
764	## D22 — İçerik ve doğruluk kontrolleri
765	
766	- **Bağlam:** SMS 160, konu 80, gövde 5.000 karakteri aşmamalı (R8, R9). Sınır render edilmiş metne uygulanır (Y4), ama içerik yazılırken alıcı belli değildir. LLM içeriğinde uydurma oran, bağlantı ya da tarih olabilir (R12). Faz 4 M3 planının kararları geçerli: içerik kitle ister (1), ton brief'le gider (2), geçersiz içerik `CONTENT_INVALID` (3), yazıyla sayı tanınmaz (4), önizlemede gerçek abonelik bağlantısı (5).
767	- **Karar ve alternatifler:**
768	
769	| Konu | Karar | Alternatif | Neden |
770	|---|---|---|---|
771	| En kötü durum | Şablonun düz kod noktaları ve her değişken için kitlenin kanal bazında erişilebilir kişileri içindeki en uzun değer ya da daha uzunsa geri dönüş metni; SMS'e altbilgi ve satır sonu eklenir. Gövde yazıldığı hâliyle de sınıra sığmalı. Arayüzün sayacı aynı ölçümü yapar (`FieldLength` ve `fieldLength`, ortak test vektörleri) | Yer tutucuyu sabit bir uzunlukla saymak | Seed'deki 40 kod noktalı ad gerçekten kitlede; sınır gerçek alıcıya göre tutar (R10e) |
772	| Kitle şartı | İçerik üretimi ve elle kayıt kitle ister (409 `SEGMENT_REQUIRED`) | Bütün kullanıcıların en uzun değerleri | En kötü durum kitleye bağlı; kitle değişirse onay (M4) yeniden ölçer |
773	| Değişkenler | Beyaz liste `first_name`, `last_name`, `city`; `{{ ad }}` kanonik `{{ad}}` olur; liste dışı `UNKNOWN_VARIABLE`, eşleşmeyen süslü parantez `BROKEN_VARIABLE` | Serbest değişken | Y15 |
774	| Render | Tek geçiş; boş ya da süslü parantez içeren değer geri dönüş metnini alır, böylece değer yanındaki parantezle de `{{` oluşturamaz | Değeri aynen yazmak | R10c ve R10g birlikte: değer yorumlanmaz ve mesajda `{{` görünmez |
775	| Normalleştirme | NFC, kenar boşlukları (`textx.TrimSpace`), konu tek satır. Boşluk kuralı render sonrası da: yalnızca soyadından oluşan metin boş sayılır, çünkü soyadının geri dönüş metni boş | — | Sayım ve kırpma iki tarafta aynı; soyadı olmayan alıcıya boş metin gitmez (R9a, R9b) |
776	| Uyarıların tespiti | Metin NFKC'ye çevrilir; rune rune hizalı, Türkçe katlanmış bir kopyada aranır, değer özgün metinden gösterilir. Sıra: bağlantı, tutar, yüzde, kupon, tarih, son gün, abonelik ifadesi; her çıkarıcı bulduğunu maskeler ("%12.5" tarih, "99.90 TL" yüzde sayılmaz) | Tek bir düzenli ifade | Biçimler birbirine karışmaz; her biçim fikstürle sınanır |
777	| Eşdeğerlik | Yüzde ve tutar sayıya (binlik nokta düşer, ondalık virgül nokta olur), tarih (gün, ay)'a, son gün ifadeleri kanonik Türkçe ifadeye, bağlantılar şemasız ana makine ve yola çevrilip karşılaştırılır. `%30`, `% 30`, `30%`, `30 %`, `yüzde 30` aynı değer (kullanıcı isteği) | Metin eşitliği | Brief'te "%30", içerikte "yüzde 30" uyarı vermez; "%50" verir |
778	| Teklif | Brief'teki her yüzde ve tutar açık her kanalın metninde aranır; yoksa `OFFER_MISSING` | Yalnızca fazlasını aramak | R12d |
779	| Güncellik | Uyarılar her okumada güncel brief ve bağlantıyla yeniden hesaplanır; sürüm satırı yazıldığı anınkileri denetim için saklar | Yalnızca saklananı göstermek | Brief değişince ekran bayat uyarı göstermez; onay da güncelini kabul eder |
780	| Kimlik | `kod:alan:değer` | Sıra numarası | Onay uyarıyı kimliğiyle kabul eder; yeniden hesaplamada değişmez |
781	
782	- **Bedel:** Yanlış alarm ve kaçırma riskleri:
783	  - Yazıyla sayı ("yüzde otuz") ve çıplak sayılar ("2 al 1 öde") denetlenmez.
784	  - "18.12" gibi bir ondalık tarih sanılabilir; tamamı büyük harfli bir model adı ("IPHONE15") kupon sanılabilir.
785	  - Brief'teki kitle penceresi ("son 30 gün") içerikte tekrarlanırsa son gün ifadesi olarak susar.
786	- **Revizyon (2026-11-30, M4 kod incelemesi):** Uyarı kimliğinin değer kısmı en fazla 64 kod noktasıdır (`kod:alan:tür:değer`). Daha uzun bir değer (izleme parametreli bir bağlantı gibi) ilk 47 kod noktası, `~` ve tamamının SHA-256 özetinin 16 hanesiyle yazılır. Kimlik kararlı ve değere özgü kalır; uyarıda bağlantının tamamı gösterilir. Önceden 200 karakteri aşan kimlik onay isteğinin şemasına takılıyor, kampanya onaylanamıyordu.
787	- **İlgili:** R7–R12, R13g, Y4, Y14–Y16, Y25; D5, D15, D23.
788	- **Durum:** Kabul (2026-11-30; Faz 4 M3 planı).
789	
790	## D23 — Akışlı içerik üretimi
791	
792	- **Bağlam:** İçerik ekrana akarak gelmeli (R7b), ama yalnızca doğrulanmış sonuç kaydedilir (R7c). Akış yarıda kesilirse hiçbir şey kaydedilmez (R7d). İstemci giderse çağrı iptal edilir (R26e, Y13). Key olmadığı için gerçek akışın zamanlaması ölçülemiyor.
793	- **Karar ve alternatifler:**
794	
795	| Konu | Karar | Alternatif | Neden |
796	|---|---|---|---|
797	| Taşıma | `POST /content` yanıtı SSE; tarayıcı `fetch` ve `ReadableStream` ile okur. Akıştan önceki hatalar normal JSON zarfı; sonrakiler `error` olayı. `retry:` satırı yok | EventSource ile GET | EventSource'un kendiliğinden yeniden bağlanması ücretli çağrıyı yeniden başlatır (D7) |
798	| Olaylar | `started`, `attempt`, `field_delta`, `fallback`, `draft_discarded`, sonda tam bir `result` ya da `error`; 15 sn'de bir `: ping`. Hatalarda alan yolu, kod ve parametreler gider; ayrıştırıcının serbest metinli açıklaması (`detail`) gitmez, `llm_calls`'ta kalır. Kapanış ya da yazma hatası akışı `UNAVAILABLE` ile bitirir | Yalnızca metin parçaları | Arayüz taslağın atıldığını, retry'ı ve onarımı bilir; ham çıktı hiç gitmez |
799	| Yeniden deneme | Arayüzün "Tekrar dene"si önce kampanyayı okur. Sürüm çakışmasında ya da kopan akışın sonucu kaydedilmiş çıkarsa yeni üretim başlatmaz; yoksa okunan sürümle üretir | Aynı sürümle yeniden POST | Eski sürüm 409 döngüsüne girer; kaydedilmiş bir sonuç için ücretli çağrı boşuna tekrarlanır |
800	| Alan ayrıştırıcı | `jsonx.FieldStream`: üst düzey metin alanlarının çözülmüş parçaları; bölünmüş kaçışlar, `\uXXXX` ve vekil çiftleri tamamlanana kadar tutulur; eşi olmayan vekil U+FFFD (`encoding/json` gibi); bozuk girdi, akışı "bozuk" yapar | Taslakta ham JSON göstermek | Her bölünme noktasında `json.Unmarshal` ile aynı sonuç (test) |
801	| Zamanlayıcılar | İlk bayt 20 sn; ilk metin parçasından sonra iki bayt arası 15 sn; çağrı başına toplam 90 sn ve adımın kalanı. Bayt, istek bağlamıyla taşınan bir SDK ara katmanında sayılır (SDK `ping`'i olay olarak vermez) | Boşta kalmayı ilk bayttan saymak | Gerçek modelin düşünürken ping gönderip göndermediği key olmadan doğrulanamadı; sessiz düşünmeyi kesmemek için boşta kalma ilk metinle başlar. Mantık `testing/synctest` ile sahte saatte sınanır |
802	| Yazma | Yalnızca istek goroutine'i yanıta yazar; üretim kendi goroutine'inde, olaylar tamponlu kanaldan gelir; her yazmaya 10 sn süre sınırı | Üretim goroutine'inin yazması | Takılan tarayıcı akışı kilitlemez ve modelin susması gibi görünmez |
803	| Kira | Kitle üretimindeki kira ve CAS; kitle yoksa akış başlamadan 409 | — | D13, R33d |
804	
805	- **Bedel:** Gerçek API'de yedek modelin metni nasıl sürdürdüğü ve sessiz düşünmede ping gelip gelmediği doğrulanamadı; mock iki durumu da taklit eder. Taslak kullanıcıya gösterildikten sonra atılabilir; arayüz bunu açıkça söyler.
806	- **İlgili:** R7, R26, R39; D6, D7, D13, D20, D21, D22.
807	- **Durum:** Kabul (2026-11-30; Faz 4 M3 planı).
808	
809	## D24 — Gönderim hattı, dashboard'daki iki hız ve iki kontrol
810	
811	- **Bağlam:** Kullanıcı isteği: hız sınırı arayüzde görünsün; gönderim bitince dashboard'daki "gönderildi" sayısı mock sağlayıcının kabul ettikleriyle aynı olsun; sağlayıcının kendi "çok hızlı" 429'u hiç gelmesin ve bilerek ürettiği rastgele 429'lar bu sayıya karışmasın. Örnek brief yaklaşık 400 mesajla birkaç saniyede bittiği için hız sınırı onunla görünmez.
812	- **Karar ve alternatifler:**
813	
814	| Konu | Karar | Alternatif | Neden |
815	|---|---|---|---|
816	| Deneme kaydı | `send_attempts` (00005): mesaj, deneme no, kampanya, kanal, başlangıç (DB saati), süre, HTTP durumu, sonuç, sağlayıcı kodu. Sonuç yazımıyla aynı ifadede, yalnızca token'lı yazım bir satır değiştirirse eklenir | Mesaja `last_attempt_at` sütunu | Bir mesajın birkaç denemesi aynı pencereye düşebilir; sütun onları tek sayar. Kayıt ayrıca R17d'yi ve sağlayıcı günlüğüyle "istek = deneme" karşılaştırmasını verir |
817	| Dashboard'daki hız | Kanal başına iki sayı: istek/sn (tekrarlar dahil, sınırın saydığı; ≈ 90) ve gönderildi/sn (kabuller; %9 hata enjeksiyonuyla ≈ 82) | Yalnızca gönderildi/sn | Sınır istekleri sayar; yalnızca kabuller gösterilseydi 90 hiç görünmezdi |
818	| Demo brief | "Türkçe konuşan ve son 6 ayda alışveriş yapan kullanıcılara SMS ve e-posta ile %10 indirim duyurusu gönder." 2.405 kişi; SMS 1.607 ve e-posta 1.788 mesaj; uyarı yok. Hız sınırında yaklaşık 22 sn, son tekrarlarla birlikte yaklaşık 35 sn | "Türkçe konuşan kullanıcılara …": yaklaşık 6.300 mesaj, hız sınırında yaklaşık 37 sn, geniş kitle uyarısı | Uyarısız akış ve kısa koşu; 22 sn hız sınırını görmeye yeter |
819	| İki kontrol | Tek dosya `testkit/send_check.sql`: `make send-check` (dashboard sayısı `/stats`'tan, sağlayıcının sayıları psql'den), api-smoke v4 ve R44 aynı sorguyu koşar. Sağlayıcının kendi 429'u `request_log`'da `rate_limited`, enjekte 429 `fault_429` | Sonucu dashboard'da göstermek | api mock şemasını okuyamaz (D16); denetim aracı ürün arayüzüne karışmaz |
820	| Uç kontrolü | En yoğun 1 sn, sağlayıcının varış kayıtlarından, bütün kampanyalar birlikte (sınır globaldir) | Worker'ın kendi sayımı | Sınırın ölçüldüğü yer sağlayıcının gördüğüdür |
821	
822	- **Bedel:** api-smoke ve CI iki gönderimle yaklaşık 1 dk uzar (verify'da api-smoke 86 sn). Gerçek zamanlı hız ölçümü testlerde değil (R15a–c Faz 5); api-smoke'ta dashboard'un istek/sn'si ve sağlayıcının en yoğun 1 sn'siyle görülür. Durum sorgusu slot almaz (D4).
823	- **Revizyon (2026-11-30, CI ve kullanıcı kararları):** Bütün seed'e (5.000 kişi, 7.035 mesaj) gönder, mesaj satırlarını isteğin içinde yazıyordu. Süre kitleyle doğrusal büyüyordu: yerel üretim derlemesinde 343–368 ms, CI'da `-race` altında 851 ms, CI'ın üretim derlemesinde 1.148 ms. Kullanıcı kararıyla asenkron genişletme seçildi (D1, D8): gönder durumu değiştirir ve kitleyi kimlik ve adres listesi olarak dondurur, mesajları worker bu listeden ekler. Gönderin işi artık kanal başına bir sorgu ve tek satırlık bir yazım; R14a'nın 500 ms'si hem `make test`'te hem api-smoke'ta (üretim derlemesi, nginx üzerinden) ölçülür. Dashboard, mesajlar oluşana kadar sayaçlar yerine "Mesajlar kuyruğa alınıyor…" der (`expanding`). Alternatif (seçilmedi): ölçümü yalnızca üretim derlemesine taşıyıp CI'da raporlamak; R14a yavaş makinede sağlanmazdı.
824	- **İlgili:** R15, R16, R17d, R18, R20, R44; D2, D4, D7, D16, D21.
825	- **Durum:** Kabul (2026-11-30; Faz 4 M4 planının 1–3. kararları).
826	
827	---
828	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 827,
 "limit": 120
}
```

#### Araç sonucu

```
827	---
828	
829	## Review soruları (requirements.md Ek B)
830	
831	1. **Neden Claude'a salt-okunur bir replikada SQL yazdırmadık?** (D5)
832	   - Salt-okunur SQL bile her sütunu okuyabilir; kişisel veriye erişim açılır.
833	   - İzin filtresi sorgudan çıkarılabilir; pahalı sorgular servis dışı bırakmaya yol açabilir.
834	   - Üretilen SQL'in anlamı doğrulanamaz ve kullanıcıya insan-okunur gösterilemez.
835	   - DSL ise beyaz liste, kanonikleştirme, açıklanabilirlik ve zorunlu izin filtresi sağlar.
836	2. **Gönderim "exactly-once" mı?** (D3) Ağ üzerinden kesin "bir kez" garanti edilemez.
837	   - Teslim at-least-once'tır; idempotent alıcıyla birlikte etkin olarak bir kez olur.
838	   - Belirsiz sonuçlar anahtar tekrarıyla çözülür; tekrarlar DB kısıtları ve korunan yazımlarla emilir.
839	3. **Hız sınırlayıcı worker'lar arasında nasıl paylaşılıyor; retry'lar dahil mi?** (D2) Kanal başına tek bir Postgres satırı tüm worker'ların slotlarını dağıtır. Retry'lar da slot alır. Slot zamanları DB saatinden gelir; worker'lar göreli bekler.
840	4. **1 milyon alıcıda ne olur?** (D1, D2, architecture.md §9)
841	   - Kitle partilerle oluşturulur.
842	   - 100/sn'de kanal başına yaklaşık 2,8 saat sürer.
843	   - Sayılar indeksli toplu sorgudan, büyüdükçe sayaç tablolarından gelir.
844	   - Hızlanmak için limitleyici anahtarı (sağlayıcı hesabı, kanal) olur ve rota sayısı artırılır.
845	5. **Key olmadan prompt'ların çalıştığını nereden biliyorsunuz?** (D6) Prompt kalitesini bilmiyoruz; bunu açıkça sınırlama olarak yazıyoruz.
846	   - Bildiklerimiz:
847	     - istek biçiminin geçerli olduğu (mock gerçek API'nin 400'lerini döndürür);
848	     - yanıtın doğru ayrıştırıldığı (wire uyumlu mock, SDK'nın kendi ayrıştırıcısı);
849	     - geçersiz çıktının yakalandığı (doğrulama katmanı).
850	   - Kalite için: key ile tek komutluk smoke test (R28f) ve golden brief değerlendirme seti (R59, bonus).
851	6. **İYS / "RET" ret metni 160 karakter sınırına nasıl sığar?** (D15, Y25)
852	   - Yapılandırılabilir SMS altbilgisi 160 sayımına dahildir.
853	   - Prompt'a verilen karakter bütçesi altbilgi kadar düşer.
854	   - Yasal süreç kapsam dışı.
855	7. **Claude ile insan ayrıştığında ne olur?** (D8, D13, R13g)
856	   - Son karar insanındır. İnsanın her düzenlemesi yeni bir sürüm olur ve aynı doğrulayıcılardan geçer.
857	   - Yumuşak uyarılar gerekçeyle kabul edilebilir.
858	   - Sert kurallar (160/80, izin, şema) hiçbir koşulda geçilemez.
859	8. **Gerçek sağlayıcı idempotency desteklemiyorsa tekillik nasıl korunur?** (D3, D4)
860	   - Retry'dan önce istemci referansıyla durum sorgulanır.
861	   - Bu da yoksa belirsiz sonuçlarda retry yapılmaz (at-most-once): mesaj `failed(outcome_unknown)` olur ve mutabakata bırakılır.
862	   - Bu, bir mesajı kaybetme riskini iki kez göndermeye tercih etmektir; izin ve itibar açısından doğru taraf budur.
863	
864	---
865	
866	## Bağımsız tasarım incelemesi (2026-11-29)
867	
868	- **Nasıl yapıldı:** Bu sohbeti görmeyen bir ajan yalnızca `docs/requirements.md`, `DECISIONS.md` ve `docs/architecture.md`'yi okudu. Görevi, tasarımın karşılamadığı gereksinimleri ve en zayıf noktasını bulmaktı.
869	- **İzolasyon kontrolü:** Ajanın kayıtlarında yalnızca bu üç dosyaya `Read` var; başka dosya, kabuk komutu ya da web erişimi yok.
870	- **Sonuç:** 15 bulgunun hepsi geçerli bulundu ve düzeltildi. En ciddisi (B1), bir önceki revizyonda (K4) eklenen bir hataydı. Ajanın "uygulamaya bırakılabilir" dediği noktalar (R1, R3c, R19, R22, R23, R46–R51, bonuslar) kod fazına kaldı.
871	
872	| ID | Bulgu | Ciddiyet | Düzeltme | Nerede |
873	|---|---|---|---|---|
874	| B1 | Bağlantı reddi ve DNS hatası deneme sayılmıyordu, her retry ise kiralama sayacını artırıyordu. Sağlayıcı 30 sn kapalıyken backoff 2 sn'de kalıyor, mesajlar yaklaşık 20 sn'de `failed` oluyordu (R35d, R17f). Temiz bırakmalar da sayaca ekleniyordu (S38). | Yüksek (en zayıf nokta) | `attempts` her sınıflandırılmış sonuçta artar. Kiralama sayacının yerini `crash_count` aldı: yalnızca kirası dolan mesaj yeniden kiralanınca artar, sınır 5. | D1, D4, D8; mimari §4–§6, §10 (S26, S38, K4, K7); R17f |
875	| B2 | Zaman kararları SQL'deydi; Go'daki sahte saat Postgres'in saatini ilerletemezdi. Kira, backoff ve kesinti testleri gerçek zamanda koşar, R43e–f risk altında kalırdı. | Orta-yüksek | Tek zaman kaynağı `app_now()` (`now()` + test ofseti); testler zamanı ileri sarar | D9; D1–D4; mimari §4, §10 (S34) |
876	| B3 | Yorumlanamayan brief için çıktı yoktu. Boş olmama kuralı ve onarım döngüsü modeli koşul uydurmaya itiyordu; mock "yorumlayamadım" diyemiyordu (R2d, R29e). | Orta-yüksek | `segment.v1`'e `status` ve `reason`; `uninterpretable` nihai sonuçtur, onarılmaz | D5, D6; mimari §3 |
877	| B4 | Slotlar ayırtıldıktan sonra mesaj başına DB işi yapılıyordu; havuz boyutu tanımsızdı. "En fazla 96" sınırı sıfır gecikme dalgalanması varsayıyordu (R15a, R15c). | Orta | İzin ve render slottan önce ve toplu; slot ile HTTP arasında DB işi yok. Hız 90/sn; sınırın formülü ve varsayımı açık. Havuz boyutu ve slot kaçırma metriği | D2, D15; mimari §2, §3, §6, §10 (S25) |
878	| B5 | Onay; kanal setini, brief'i ve güncel kitleye karşı render'ı kilitlemiyordu. S5'te ABA vardı: B düzenleyip yeniden onaylarsa A'nın eski "Gönder"i geçiyordu. S6 isteğe bağlı sürüm CAS'ına dayanıyordu (R4c, R4f, Y6). | Orta | Her değişiklik `campaigns.version`'ı artırır; onay ve gönder bu sürümle CAS yapar; kanal seti onaya yazılır | D8, D13; mimari §3, §4, §10 (S5, S6) |
879	| B6 | Süresi dolan rezervasyonun geç kabulü mock'ta korunmuyordu. Takılan ilk istek, retry anahtarı yeniden ayırttıktan sonra kabul yazabilir ve iki kabul oluşurdu (S30, R16c). | Orta | Kabul yazımı rezervasyon token'ıyla korunur; geç kabul atılır ve 409 döner | D3; mimari §2, §4, §10 (S30, K2) |
880	| B7 | Abonelikten çıkma token'ı rastgeleydi. Yeniden oluşturulan satır farklı bayt üretiyor, mock 422 dönüyor ve bu bizim hatamız alıcının reddiyle (`failed(rejected)`) karışıyordu (S39). | Düşük-orta | Token = HMAC(gizli anahtar, mesaj kimliği); aynı anahtara farklı içerik `failed(payload_mismatch)` olur ve metrikle izlenir | D3, D4, D12, D15; mimari §4, §10 (S21, S39) |
881	| B8 | Y4'teki render geri dönüş adımı (önce değişkenin geri dönüş metni) §6'da yoktu. Kitlenin en uzun değerleriyle render kontrolü onay koşullarında yazmıyordu. | Orta | Geri dönüş sırası §6'da; render kontrolü onay koşulunda | D8; mimari §3, §6 |
882	| B9 | Gönderimde kitle oluşturma 0 satır üretirse istek reddedilmiyor, kampanya mesajsız `completed` oluyordu (R4e). | Düşük | Transaction geri alınır ve 409 döner | D13; mimari §3 |
883	| B10 | Segment değerlerini düzenleme akışı (uç, `If-Match`) yoktu; brief sürümlenmiyor ve onaya bağlı değildi (R5b, R5c). | Düşük | `PUT /api/campaigns/{id}/segment` (`If-Match`); brief değişikliği kampanya sürümünü artırır | D8, D13; mimari §3 |
884	| B11 | `Idempotency-Key` D10'da tüm veri değiştiren isteklerde, D13'te yalnızca üç istekte zorunluydu. Belirsiz sonucun son durumu D4, S28 ve K2'de üç farklı biçimde yazılmıştı. | Düşük | Tek tanım (D10 ve D13); tek belirsiz sonuç kuralı (D4) | D4, D10, D12, D13; mimari §10 (S28, K2) |
885	| B12 | §5 mesaj diyagramında temiz bırakma (SIGTERM, S37) ve zehirli mesaj geçişleri yoktu (R34a). | Düşük | Geçişler diyagrama ve D8'e eklendi | D8; mimari §5 |
886	| B13 | S13, S14, S16, S18, S23 ve S31'de çift gönderimi yalnızca sağlayıcının idempotency'si önlüyordu. Bu sağlayıcı bizim yazdığımız ve sistemle aynı Postgres'i paylaşan mock; satırlar bunu söylemiyordu (K8). | Düşük | Satırlara "yalnızca idempotent sağlayıcıyla" notu; aynı durumdaki S39 da işaretlendi | D3; mimari §10 |
887	| B14 | Adım başına toplam LLM çağrısı için üst sınır yoktu; en kötü durumda 9 çağrı yapılabiliyordu (R26b). | Düşük | Adım başına en fazla 5 çağrı; retry ve onarım aynı bütçeden | D6, D15; mimari §3, §6 |
888	| B15 | CTA bağlantısı için alan yoktu; R12b'deki URL uyarısına ve SMS bütçesine etkisi tanımsızdı (Y16). | Düşük | `campaigns.cta_url`: isteğe bağlı, yalnızca `https`, yalnızca e-postada; R12b uyarısı üretmez | D15; mimari §4 |
889	
890	**Düzeltme sırasında netleşenler:**
891	
892	- **Çökme sayacı:** İlk düşünülen "gönderim başladı" işareti yerine kira dolumu sayılır. İşaret ya slot ile HTTP arasına DB işi sokuyor ya da render sırasında çöken mesajı kaçırıyordu (gerekçe D1).
893	- **Zaman kaynağı:** `app_now()`, `clock_timestamp()` yerine `now()` üzerine kurulur. `VOLATILE` bir fonksiyon indeks koşulunda kullanılamaz (D9).
894	- **Hız payı:** 90/sn'de "en fazla 91" yalnızca gecikme dalgalanması yokken geçerlidir; 100 ms dalgalanmada sınır tam 100'dür (D2).
895	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/.git/index",
 "limit": 50
}
```

#### Araç sonucu

```
1	DIRC      k,��k,�˸  &�%  ��  �     	���A_�p�ʅ���h4� .claude/agents/code-reviewer.md   ko��:kko��Z�  %��  ��  �     {z�w�kw��1�#���'�(� &.claude/agents/requirements-auditor.md    k*�v�kx/�  &n3  ��  �     @��^�7��^19�fs�h���R/� .claude/hooks/bash-guard.sh       k;&��k;&��  &t�  ��  �     w1Nӎᵀ�r0J�o;�:Q� .claude/hooks/commit-gate.sh      kya��ky\=�  &n,  ��  �     �EcP4�z����M6�62�+u{ .claude/hooks/lib.sh      kA4�$�kA4��k  &t
  ��  �     �'����N�LJ7 �:2�C�� .claude/settings.json     ko�;Oxko�5�>  %��  ��  �     	����)<��-ao-��h�
2		" ).claude/skills/ai-session-export/SKILL.md k�7��:k�7��T  &ȩ  ��  �     �Rݤ�	Y��hl�o�,F(�� #.claude/skills/phase-close/SKILL.md       k��k���  &�]  ��  �     ���*Q�����xB`A"[��u .claude/skills/verify/SKILL.md    k
|� ���k
|� ��5  *��  ��  �     
3	� 5�i!*8=N;��j��o�� .env.example      kg+_�kg+_�  %�  ��  �      :���(2C�ؓ"����{8/� .gitattributes    k�, U�k�$���  &v  ��  �     ��,�z�����o�}໹
��� .githooks/pre-commit      k���k���  &y  ��  �     3�l��(̇�Q�HP{e��_K .github/workflows/ci.yml  kg+�~�kg+�~�  $��  ��  �     ���@�?�_����d�aqH�G� 
4	.gitignore        k
��|�k
��|�  (|d  ��  �     a�ui��<��1
�.���Tʉ�� 	CLAUDE.md k
��e{xk
��e{x  (  ��  �    ���A~�����g��7Y��b6bn DECISIONS.md      k
�&}ak
�&}a  (��  ��  �     ��m�\HQ�98k��qZ1C Makefile  k
��V�Ok
��V�O  (!  ��  �      �*Ӕ�IML��ҟ��� 	README.md kgF�kgFP�  %�  ��  �     [��N��$�D�˦�R��_2 ai-sessions/README.md     k�/ʒ�k�/ʒ�  %��  ��  �     �����_�mjД����BRYm backend/.golangci.yml     k�'*�B�k�'*�B�  %��  ��  �     xh�Z�*V�t�����m�~L backend/Dockerfile        k�'*���k�'*���  %i  ��  �     �0T�	������.�C�U||�e backend/Dockerfile.dockerignore   kh�(1��kh�(,0=  %�  ��  �     Z��f��'�^7Z�.Lk�ڮ/� backend/cmd/docscheck/main.go     k
KQ07u�k
KQ07u�  )?Q  ��  �     $�{T�:�LM��{�\�#S�Z� backend/cmd/mock-llm/main.go      k
����k
����   %�  ��  �     	���
x\�`
5	C���0��y !backend/cmd/mock-provider/main.go kn
+���kn
+��  %�)  ��  �     ��ǵ��CD�`Ц�]��i backend/cmd/probe/main.go kh�+��tkh�+��0  %L1  ��  �     ;������a�x+QC���" backend/cmd/probe/main_test.go    k
��((�=k
��((�=  %�  ��  �     ����P�����$;��
6	�O� backend/cmd/scc/main.go   kh�'t�kh�'0x  %�  ��  �     ~�fJ׿�C��{LQa��hכ� backend/cmd/scrub/main.go k��fƓk��fƓ  %J  ��  �     ��^P�̐���X��?<	D��: backend/go.mod    k��\�Ak��\�A  %(  ��  �     ?՘���:���/��ʱ���� backend/go.sum    k
��(izk
��(iz  (��  ��  �     �
�Y��2�ʡ��
7	#lDwᏮ backend/internal/api/api.go       k
?� &�Bk
?� &�B  (�4  ��  �     =��DF�[N���Dy [��=�  backend/internal/api/api_test.go  k
��
�=�k
��
�=�  *�j  ��  �     R~>X.bmH�[�'ے/s�Iq�� $backend/internal/api/approve_test.go      k
��#*k
��#*  (��  ��  �     ,v�\��L
8	��ʨBẂQi�n� !backend/internal/api/campaigns.go k
\�飸k
\�飸  )�  ��  �     ��]]�D����0	B��N�M backend/internal/api/content.go   k
[�ъwk
[�ъw  )�  ��  �     I��a�R��P��JK����> $backend/internal/api/content_test.go      k�i1��dk�i1Ǝg  (��  ��  �     �C^[�:��Ӏ����Y backend/internal/api/gate.go      k
P{Y/�k
P{Y/�  (��  ��  �     �r��>
9	�#�ks���!� backend/internal/api/respond.go   k
>���xk
>���x  )B�  ��  �     QT�.��7��w�K��-M�;� $backend/internal/api/segment_test.go      k
z�0#�Xk
z�0#�X  (��  ��  �     �,��W�2�r�����m�� !backend/internal/apperr/apperr.go k
�X4Z!k
�X4Z!  *��  ��  �     ,ָ��8���VM��ۚ��~��/ $backend/internal/campaign/approve.go      k
��#E�k
��#E�  )��  ��  �     3 ��Y.fĕ��{�>.�� $backend/internal/campaign/content.go      k
PC,�k
PC�W  * 4  ��  �     6!�	@���B�5��h�C#� )backend/internal/campaign/content_repo.go k
�X4c��k
�X4c��  +YM  ��  �     �����j-a*+��� Î��� #backend/internal/campaign/expand.go       k
��9ek
��.J�  +ɑ  ��  �     %�A2��bH*=���T$Y�� (backend/internal/campaign/expand_test.go  k
�YZ�zk
�YZ�z  *�<  ��  �     ���o�^�A����͐�$N� %backend/internal/campaign/finalize.go     k
�aW��k
�aW��  *��  ��  �     	e��ɰԤ2��w�,w,w *backend/internal/campaign/finalize_test.go        k
O�'�ݭk
O�'�ݭ  )D�  ��  �     Ώ 1W�C{ҏ�,�^��5�	 %backend/internal/campaign/generate.go     k
{�0��k
{�02�  (��  ��  �     ;K��W �f�e�Z�wW�
10	bU� !backend/internal/campaign/repo.go k
?�E�Gk
?�9��  )�  ��  �     �XI���l�M��T1L6���' &backend/internal/campaign/repo_test.go    k
{�9J'�k
{�9J'�  (��  ��  �     ,P���@�=o�����5 vT� $backend/internal/campaign/service.go      k��9s6k��9s6  (�3  ��  �     �Nں����%���'�J8�F "backend/internal/campaign/state.go        k��9���k��9���  (�5  ��  �     �ခ[nIx#����	6*K�� 'backend/internal/campaign/state_test.go   k
|�_�(k
|�_�(  %Q  ��  �     �~�̈�Oʪ���}lu�}�  !backend/internal/config/config.go k���hk���h  %L  ��  �     	�ߙg�ys��e�JI�˟� &backend/internal/config/config_test.go    k
\�0�G�k
\�0�G�  )��  ��  �     ȑ(d��T��%����2UeB #backend/internal/content/content.go       k
[�)�jk
[�)�j  )�  ��  �     !��,d(��~�J��ZPu;Z���f (backend/internal/content/content_test.go  k
N���k
N���  )��  ��  �     +:�۟)(iy��6dX+9�$S� !backend/internal/content/facts.go k
�+p k
�+p   *�A  ��  �     ����\PKn� BJ���-�5�� #backend/internal/content/message.go       k
~�*V�-k
~�*Q~=  *�+  ��  �     ueUg�!�
11	ꞎ��a�3Լ�� (backend/internal/content/message_test.go  k
Ni"��k
Ni!��  )��  ��  �     5���q��J{5�Gz��0�B "backend/internal/content/render.go        k
[�)�jWk
[�)�jW  )��  ��  �     ��u�����z�d�~%o%� 'backend/internal/content/render_test.go   k
\�0�Qk
\�0�Q  )�   ��  �     �+*�:�=������hc��ƕ "backend/internal/content/schema.go        k
\�0��k
\�0��  )��  ��  �     No�&S����&�C��hY� $backend/internal/content/template.go      k
��
�9�k
��
�9�  )�  ��  �     b���3��
��Xi�@���~*� $backend/internal/content/warnings.go      k
��]�k
��]�  )�I  ��  �     )�B>d�ӐHn�̉eU
12	�^\]7 )backend/internal/content/warnings_test.go k�=��Lk�=�  &L�  ��  �     G0e˩{f��hv8Ҩ_ښ{ backend/internal/db/db.go k�=s2k�=n*V  &L�  ��  �     j"�OKf��iއ������	 backend/internal/db/db_test.go    kk���kk�Fa  %l�  ��  �     R�ތl7�6�6Y�`n��
13	�Ҷ #backend/internal/dbadmin/dbadmin.go       k
���5k
���5  (x�  ��  �     � �� �a��Z���j�� (backend/internal/dbadmin/dbadmin_test.go  k��=��k��7�Y  &R�  ��  �     G�z���㬹Pۘ���1lJ#� 0backend/internal/devtools/docscheck/docscheck.go  k���.�k���.�  &R�  ��  �     
14	�m����{63X6�Cֶ.�� 5backend/internal/devtools/docscheck/docscheck_test.go     k���bk���b  (�  ��  �     ����YZ7&�WO;�r��fi�� (backend/internal/devtools/scrub/scrub.go  k�O.�l$k�O.�m�  (	�  ��  �     $���O���.2��G��
15	 -backend/internal/devtools/scrub/scrub_test.go     k
��'%��k
��'%��  *��  ��  �     ��gæ�/"�������s�i� %backend/internal/dispatch/classify.go     k
�� TT2k
�� TT2  *�$  ��  �     ���Ԧ�,��y����[%z�(� *backend/internal/dispatch/classify_test.go        k
��x[Nk
��x[N  *�F  ��  �     +[6n���n{XN����!'��� 'backend/internal/dispatch/dispatcher.go   k
�B �$&k
�B ��`  +��  ��  �      �9�~J���c|� n2o $backend/internal/dispatch/enqueue.go      k
�\:bzik
�\:bzi  *��  ��  �      U�!�y�ujw���:�;.�9 (backend/internal/dispatch/export_test.go  k
�l:_�k
�l:�v  *��  ��  �     N�Y��&����B~5�zG $backend/internal/dispatch/prepare.go      k
��3AWk
��3AW  *��  ��  �     u��8�����ظD����� "backend/internal/dispatch/queue.go        k
�aP��k
�aP��  *�$  ��  �     EB4����o�!���2�I[��� 'backend/internal/dispatch/queue_test.go   k
��'EI�k
��'EI�  *�  ��  �     	���f|=��3���k��f��� &backend/internal/dispatch/ratelimit.go    k
��3J8#k
��3J8#  *��  ��  �     ����5��G�:�����mr��; $backend/internal/dispatch/resolve.go      k
��3>9�k
��3>9�  *�  ��  �     O����at,*s�=����$J $backend/internal/dispatch/results.go      k
��3:Ek
��3:E  *��  ��  �     ^�G\�z�*2Y;�26!�P�� "backend/internal/dispatch/state.go        k
��#,<�k
��#,<�  )F  ��  �     0�t �#R���%ɼ�b�v�k�W  backend/internal/e2e/e2e_test.go  k���r�k���r�  %��  ��  �     &����~@^:F�����I��R backend/internal/httpx/httpx.go   k����"k����"  %i6  ��  �     ��ϓOoԐ��=���V=�x	b $backend/internal/httpx/httpx_test.go      k
��&֏�k
��&֏�  *�7  ��  �     �;���c��a��p������ $backend/internal/httpx/retryafter.go      k
~,:Tk
~,:T  *�N  ��  �     	7,�͊(h�]�\�͠RF� )backend/internal/httpx/retryafter_test.go k
�/��Mk
�/��M  (��  ��  �     ����"y#�R"���;>�w backend/internal/idem/idem.go     k�=!�)�k�=!�)�  (��  ��  �     
H���Z�PY�6�r�@X3f�� "backend/internal/idem/idem_test.go        k��9V��k��9V��  (�1  ��  �     ;E�h�Ly�T�V���8[j backend/internal/ids/ids.go       k
S�$�Tk
S�$�f�  )�G  ��  �     S<n?
����m�og�5�>t %backend/internal/jsonx/fieldstream.go     k
K�;=�k
K�;9�M  )�O  ��  �     %�|���E��_�
16	�ra����� *backend/internal/jsonx/fieldstream_test.go        k
?� �k
?� �  (�  ��  �     #D5e0/)lܜ]g�*0��]�� backend/internal/jsonx/jsonx.go   k
?� 	�]k
?� 	�]  (�  ��  �     u��f��&��X�.�޳�q $backend/internal/jsonx/jsonx_test.go      k�$[
17	k�$X{�  (�  ��  �      u$���IH�����I�}� %backend/internal/jsonx/render_test.go     k
�Ym��k
�Ym��  (�&  ��  �     w�h��n����,�5��%L% backend/internal/live/live.go     k�
uh&k�
uh&  (�  ��  �     >���*�u����*�RC�1�� "backend/internal/live/live_test.go        k
�a]s�k
�a]s�  *�B  ��  �     	H�p
18	}�+�5 ��	}HB�� #backend/internal/live/rates_test.go       k
O9)3Qk
O9)3Q  (z�  ��  �     
�]��o6�x���c^�I�� backend/internal/llm/client.go    k�/��k�/��  (z�  ��  �     �),�.�Qr,%j1��R� #backend/internal/llm/client_test.go       k
K*�YQk
K*�YQ  )?0  ��  �     T',���G+��B�v^(}�; backend/internal/llm/prompt.go    k
K��Xk
K��X  )dS  ��  �     �P�:| _\�u���9�p�S� #backend/internal/llm/prompt_test.go       k
K 
\qk
K 
Y�  )�$  ��  �     ��>&����8q:�7�� +backend/internal/llm/prompts/content.v1.txt       k
2�L$�k
2�Hr�  )?  ��  �     ������l��O n��&O +backend/internal/llm/prompts/segment.v1.txt       k
>?�bk
>?
(�  )cW  ��  �     	M��4�ױ��θ�"��`��� "backend/internal/llm/retry_test.go        k
O9%k
O9%  )c9  ��  �     <S�f�I��l�9�"K�h	�W backend/internal/llm/runner.go    k
?TX�Vk
?TX�V  )B  ��  �     J^Y R��e���[6�q* #backend/internal/llm/runner_test.go       k
N���k
N��+  )�)  ��  �     ���э_�$�'"��^0�#'ٟ  backend/internal/llm/stream.go    k
[��vqk
[��vq  )�  ��  �     -���o��D�3�3��Ձ`WX= #backend/internal/llm/stream_test.go       k
L��Yok
L���  )�  ��  �     �Pt��<�����&;X�3�Ŝ %backend/internal/llm/watchdog_test.go     kg} 3kg} ��  %c  ��  �     엜�P�N���[Qܠ���.pV +backend/internal/llmprovider/llmprovider.go       kh�)Y�`kh�)S�F  %L#  ��  �     ު�e[J?0��s)*��
JT 0backend/internal/llmprovider/llmprovider_test.go  k��pK�k��pK�  '�  ��  �     ��u��о���l�*�����T backend/internal/logx/logx.go     k�&j��k�&g��  '��  ��  �     a�x��j�8���AG6� "backend/internal/logx/logx_test.go        khiV2khiRף  %�  ��  �     �d  ��u}"v�P[:�Ĳ��� +backend/internal/migrateseed/migrateseed.go       k����wk����w  (y�  ��  �     ��1�j�0���
19	�W�$�%D 0backend/internal/migrateseed/migrateseed_test.go  kh?��kh? fJ  %9  ��  �     �|n�L����GL�f������p 7backend/internal/migrations/00001_schemas_and_clock.sql   kg�8T�Fkg�8P�0  %�  ��  �     5u��'Sc�*�d��N�V��^ 1backend/internal/migrations/00002_seed_tables.sql k�[:�Zk�[:�6  (x�  ��  �     +��ψ��	�om���:+��ɳ 9backend/internal/migrations/00003_campaigns_and_queue.sql k�\ ��k�\ ��/  (x�  ��  �     2$˴���L#%J����m���� 3backend/internal/migrations/00004_mock_provider.sql       k
}(��Gk
}(��G  *�  ��  �     ��ܱ.�������PJ+�� 3backend/internal/migrations/00005_send_attempts.sql       k
�X8���k
�X8���  +YI  ��  �     �'0 �y#�c=u�>�Rs� 4backend/internal/migrations/00006_send_expansion.sql      k
��V��k
��V��  +�=  ��  �     c��C�=����0iX���[� 4backend/internal/migrations/00007_send_audiences.sql      k
��$�k
��$�  &L�  ��  �     e����+W�p�ؓ�A�t?)�� )backend/internal/migrations/migrations.go k
��)��k
��)��  %l�  ��  �     �ja򰼜^��X�"I���{� .backend/internal/migrations/migrations_test.go    k
5�.�c^k
5�.��%  )DH  ��  �     �O���v���oQ�r���cr� !backend/internal/mockllm/brain.go k
68+�k
68%�-  )E�  ��  �     �S�D�7��7[�)���٥�[� &backend/internal/mockllm/brain_test.go    k
5}#Y�ak
5}#VSf  )D-  ��  �     G��-_jJHxm	n�m$��� "backend/internal/mockllm/checks.go        k
S�%�0
k
S�%�  )�&  ��  �     rc���ŭ�$[������"߱� #backend/internal/mockllm/content.go       k
\��Քk
\��Ք  )��  ��  �     H"��U�j���*oS)��� #backend/internal/mockllm/mockllm.go       k
44+ߌ�k
44+�@  )B"  ��  �     ��Ae�%^��(��]���= (backend/internal/mockllm/mockllm_test.go  k
S�&lG�k
S�&l�  )��  ��  �     %恑�@I�����}�h8�:@O�C 'backend/internal/mockllm/stream_test.go   k
�l9�s�k
�l9�_�  *�q  ��  �     >i,q.߮
=~৒|떏�DKF -backend/internal/mockprovider/mockprovider.go     k
��
20	��k
��
21	��  *�Z  ��  �     1�ZFD��^��BJ�3jW���,�V .backend/internal/mockprovider/provider_test.go    kGg��kGbE�  &�7  ��  �     �v�P圅�/E�ۯ�n�! &backend/internal/policy/agents_test.go    k9Wh*k9P�;  &}m  ��  �     d��*������DG,m���W )backend/internal/policy/bashguard_test.go k��$�,k��$�,  &y�  ��  �     ]�%ȗ�5����՟"+���� "backend/internal/policy/ci_test.go        k�
zk���  &t�  ��  �     ������Q�6��rNφdu� *backend/internal/policy/commitgate_test.go        kk��HCkk��_!  %m8  ��  �     �B��)��B��U2�@Nj�ύ 'backend/internal/policy/compose_test.go   kk�`��kk�Wm�  %m   ��  �      ��m�|���ےN��ď�>�g backend/internal/policy/doc.go    k�e{�k�ew-;  (  ��  �     �-������� ���J�X� ,backend/internal/policy/dockerignore_test.go      kk��kk���  %m?  ��  �     l�U�U3s�˙?7���; $backend/internal/policy/docs_test.go      kk��e�kk���  %m4  ��  �     ��z��r�H+e19Z�' #backend/internal/policy/env_test.go       k
R�$ɢ�k
R�$ɢ�  (�A  ��  �     ���t�l��?�&��C�� *backend/internal/policy/errorcodes_test.go        k}�c�k}�@P  &y�  ��  �     	��_F1�V�ܦ\�_<� r��� (backend/internal/policy/githooks_test.go  k��(@�ek��(;}�  &T�  ��  �     _�~�L*�#�1KZ��S�� )backend/internal/policy/gitignore_test.go kk�j�6kk�f�/  %m*  ��  �     
22	@A�JUZ��ܪ�/o#��� $backend/internal/policy/repo_test.go      k�"
L�k�"��  &��  ��  �     z8J�4�EO�J�s5>.��� &backend/internal/policy/skills_test.go    k��&k��&  (�k  ��  �     �M̭�S� ����&T�:�CV  +backend/internal/policy/statewrites_test.go       k� �
�k� ��u  &��  ��  �     �}c��>�df�5��Q"��� &backend/internal/policy/verify_test.go    k
��
��vk
��
��v  *�/  ��  �     ����C$�hp��+l��ċe-9 #backend/internal/provider/client.go       k
�15�,k
�1%�z  *�=  ��  �     Dy�V+|J�)4"y�(�E� (backend/internal/provider/client_test.go  kh?9ڏkh?&ʕ  %A  ��  �     	1u��򬦯W�x$�="6� backend/internal/seed/data.go     k��x�\k��x�\  &H�  ��  �     -�\�q�������d���� !backend/internal/seed/generate.go k��:��qk��:��  &J�  ��  �     N��w��]�~t7� x��Ȧ &backend/internal/seed/generate_test.go    kh? �tkh? V�  %R  ��  �     �����*��o.�4�ǿ��+B backend/internal/seed/load.go     k��+�5%k��+䣂  &H�  ��  �     �
23	���&n����P����ǃ� backend/internal/seed/rng.go      k�y'��}k�y'�/�  (�W  ��  �     �S�D��B����A�� �v� #backend/internal/segment/catalog.go       k
��#>�k
��#>�  (�O  ��  �     
�J)�6^����3��(�&! n #backend/internal/segment/compile.go       k�y&��>k�y&��  (�S  ��  �     K��m�kyTc�C�V��*� !backend/internal/segment/count.go k�*0_Tlk�*0Z��  (�3  ��  �     �Q���0�S�"�qs$�/oL $backend/internal/segment/registry.go      k�*/4�{k�*/1C�  (�2  ��  �     ��2�"�&Xjup5����l  backend/internal/segment/rule.go  k�*1O��k�*1L�  (�4  ��  �     ���HA�{�!����ǣ��̂� "backend/internal/segment/schema.go        k�rR��k�rR��  (��  ��  �     *SO�h�p|\�n?����R��� (backend/internal/segment/segment_test.go  k��8�ޫk��8�ޫ  (�H  ��  �     ��
24	��jY�Hc~.:��v $backend/internal/segment/validate.go      kk���kk�
|I  %m  ��  �      �3��/y�Z3�7�BĻ�+VA  backend/internal/skeleton/doc.go  k��.8��k��.8��  &LD  ��  �     (��o���+�[�?�TA�� *backend/internal/skeleton/skeleton_test.go        k
}�%`�k
}�%`�  %�  ��  �     1GHܩaV3�.����/��%� !backend/internal/testdb/testdb.go k
�x#Uk
�x#U  *�h  ��  �     tRw�T���ڸ�
25	ź�:�D  backend/internal/testkit/full.go  k��1�gk��1�g  (y�  ��  �     �i
2�S�X:����& N�$�q )backend/internal/testkit/sample_brief.sql k
����nk
����n  *��  ��  �     e���c����b��@j�X���8  backend/internal/testkit/send.go  k
}�(�1k
}�(�1  *�d  ��  �     ���Ʀ��@dG9�z�/E��0� 'backend/internal/testkit/send_check.sql   k
}�((��k
}�((��  *�f  ��  �     �� �E�WG��%(ru�_yH�5 %backend/internal/testkit/sendcheck.go     k
�Yw	k
�Yw	  )@�  ��  �     �)����W�B���}�Fƌ �_ !backend/internal/testkit/stack.go k��1�lk��1�l  (y�  ��  �     I�Ӝ��NNS��R���3~b� #backend/internal/testkit/testkit.go       k�d�k�d�  (}G  ��  �     ;��|(�&:xm��(�W� (backend/internal/testkit/testkit_test.go  k��;z�?k��;wd6  (l�  ��  �     ���P2?̩v[m]	��_e� backend/internal/textx/sms.go     k
>�lpvk
>�lpv  (l�  ��  �     �3¸�^�f������&�4 backend/internal/textx/textx.go   k
>�
26	u�sk
>�
27	u�s  (l�  ��  �     ���O��z9q�Q������ $backend/internal/textx/textx_test.go      k
��#&L\k
��#&L\  *��  ��  �     ������Q3�kQ#�&gW�Q� backend/internal/worker/run.go    k
��# MVk
��# MV  *��  ��  �     �|=ƒ�	v�4ї��U���o !backend/internal/worker/worker.go k
�x���k
�x���  *��  ��  �     ;�p.|ƶW)�]�-#��0� &backend/internal/worker/worker_test.go    kk��xkk�
28	��  %q�  ��  �     %}�ş�,2[$���ZG_u?�� compose.test.yaml k
|�e%k
|�e%  )�  ��  �     @�%x`?���<����I!�� compose.yaml      k
��t?ek
��t?e  (�  ��  �     wІ�Qf�� ���w	[ُcJ� docs/api.md       k
����$k
����$  (
  ��  �    @��T%Ӎo��I,�3D�]��� docs/architecture.md      k&u�k&u|-w  $��  ��  �     -��Ft<�@�|����O��f�~� docs/case-brief.md        k�<# ��k�-"��  (�  ��  �    (�h�l4��
29	v����H docs/requirements.md      k
����k
����  (�t  ��  �     M����¡kL��/qe0g�u scripts/api-smoke.sh      k��&��rk��&�|�  &X  ��  �     �J����f/�r$*�R� scripts/clean-clone-check.sh      k�, ��k�&+�
30	  &v  ��  �     �F�c��m�"LP�?6�أ� scripts/secrets-scan.sh   k
�+>�}k
�+7)�  *�T  ��  �     ΃���J�1�;����#�� scripts/send-check.sh     knX7�F�knX7�B  %��  ��  �     �ʚ���3�x��^z�T�I�� scripts/smoke.sh  k�5J��k�.�q  &�.  ��  �     Ï��lc�׋KÝ[;
31	H�� scripts/verify.sh k�A �jk�A ��  (�  ��  �      ���<9.�S;�p-=2�S�d�� web/.dockerignore kj�'W��kj�'Q��  %j�  ��  �     p��Pۢ�#��5)�079l�; web/Dockerfile    k
>�.�-#k
>�.�-#  %jS  ��  �     �S�D{��m�3�XTRMO���� web/eslint.config.js      kj����kj����  %j0  ��  �     Z$���5L4nW��B�3�QB�� web/index.html    k��8ylEk��8tJG  (�{  ��  �     gǺ]�A��\{�;��ٌ;� web/nginx/nginx.conf      k�J+���k�J+���  %x�  ��  �    U���f��,��2&�'��`��f web/package-lock.json     k�H4���k�H4���  (�  ��  �     G�Łb]Z/�a�O���u��{.B web/package.json  k��j�Mk��fu�  (��  ��  �     ��X|C��h�9O����5�� web/src/App.vue   k��/F�k��/F�  %j�  ��  �     ������9��Yi;��բ|�l web/src/__tests__/app.spec.ts     k���k���  (�d  ��  �     L�J'�Nr�ض������<j 'web/src/__tests__/campaign-list.spec.ts   k��w%k��w%  (�f  ��  �     PX�zT���T>����^O &web/src/__tests__/char-counter.spec.ts    k����k����  (�`  ��  �     
32	��Bn���S������y�l�  web/src/__tests__/client.spec.ts  k
\$#�k
\$#�  )�   ��  �     CV����l�<���e~ R�� (web/src/__tests__/content-stream.spec.ts  k����^k����^  (�^  ��  �     ��n�����r[jK�|��B�� web/src/__tests__/helpers.ts      kmMٝkmMX3  %��  ��  �     �<g��9���:T�>X�:���e $web/src/__tests__/index-html.spec.ts      k��Ե}k��Ե}  (�b  ��  �     J�*RP����
33	�<8�Dn�6 #web/src/__tests__/rule-list.spec.ts       k
?qF��k
?qF��  )B�  ��  �     +u�'1%d%v�-m~�i;}߷	� *web/src/__tests__/segment-generate.spec.ts        k
��T�k
��T�  *��  ��  �     B�d��q��:X����l� #web/src/__tests__/send-flow.spec.ts       k
>�
34	s��k
>�
35	s��  (|�  ��  �     ��%�w{�x����8y[� &web/src/__tests__/text-vectors.spec.ts    k
P� �"�k
P� �"�  (�9  ��  �     
{�k� ��G[�X����O web/src/api/client.ts     k
��-8g�k
��-3z�  *�{  ��  �     Y�ɤrtq��	(�+T�j[C7
 web/src/api/live.ts       k
P�!��k
P�!��  )�  ��  �     
�Ͻ��d�7�Y��Uԏh� web/src/api/sse.ts        k
��C�k
��C�  *��  ��  �     :�w�/��H6
>�Ɇ_]�Nn web/src/api/types.ts      k
�#[D0k
�#[D0  *��  ��  �     �� �d\o2�������F�� $web/src/components/ApprovalPanel.vue      k�*3�Yk�*3�Y  (�  ��  �     ��w�:��#��"�8�i�ϴ#� %web/src/components/AudienceCounts.vue     k�*2��|k�*2��|  (�  ��  �     ���B<ُFݡI	���_��]� "web/src/components/BriefEditor.vue        k�*2�(�k�*2�(�  (�  ��  �     ��D��� �*��v�T�&z�� %web/src/components/ChannelToggles.vue     k�*2�M�k�*2�M�  (�  ��  �     #H-�����vs=.9�8!� "web/src/components/CharCounter.vue        k
\�4p\k
\�4p\  *�  ��  �     �Pd��*I�H5����|	��{ $web/src/components/ContentEditor.vue      k
\�4$��k
\�4$��  *�  ��  �     �c4zf2Mm��c�˭��e #web/src/components/ContentPanel.vue       k
P�&}�_k
P�&zy�  *�  ��  �     �a�s�c��[�)O�t@*`51 &web/src/components/ContentWarnings.vue    k�*2煂k�*2煂  (�  ��  �     P�J��3�_���p���L�+1 "web/src/components/ErrorBanner.vue        k
6�Q��k
6�Q��  (�  ��  �     �
36	��Y]oY?�<oZi5b�= $web/src/components/ProviderBadge.vue      k
P�(�9�k
P�(�
37	�  *�  ��  �     h����e���h�^�}��% 'web/src/components/RecipientPreview.vue   k�*32�k�*32�  (�  ��  �     H#�5|������9�c$ZU web/src/components/RuleList.vue   k
?q@ak
?q@a  )F�  ��  �     ��A�L�H���q(1�� #web/src/components/SegmentPanel.vue       k
6�1Q��k
6�1N�I  )F�  ��  �     ��ug��om�c��G
?��� 'web/src/components/SegmentValueForm.vue   k
6�/+0|k
6�/(��  )F�  ��  �     �|�Ϋ0URyy0��"q�_� &web/src/components/SegmentWarnings.vue    k
�~��k
�~��  +\�  ��  �     +���L.�:/䘗��	��F $web/src/components/SendDashboard.vue      k
�,���k
�,Ą$  *��  ��  �     
38	=
39	s���6"9a�\�^c�iL� !web/src/components/SendDialog.vue k�*2pbk�*2pb  (�  ��  �     �8H~�;�.�ԇS�M�����@� "web/src/components/StatusBadge.vue        k
{.,�k
{.,�  )?�  ��  �     4\������4�4Ƙ��/욻 web/src/i18n/errors.ts    k
�+8k
�+2$:  *��  ��  �     �r}:�A"�H�2m�\N�<Da� web/src/i18n/tr.ts        k��
40	@k��
41	;-�  (��  ��  �      ԍd�Fv�){���Փf�8 web/src/main.ts   k
P�3U�#k
P�3U�#  (��  ��  �     �ćr�����(i��z��HQK� web/src/router/index.ts   k
[��V�k
[��V�  (u�  ��  �     ��T
42	��E��"��t%�  web/src/shared/text-vectors.json  k
��r=Fk
��n��  *��  ��  �     "������6��w��n&w�(B2  web/src/stores/campaign.ts        k
��.Ou�k
��.HN�  *��  ��  �     ����Ð0m��P)fܹ'��� web/src/stores/dashboard.ts       k�*2��k�*2��  (�  ��  �     ^�_��	�θ*���	b,7 web/src/stores/meta.ts    k
\�4kk
\�4k  (|�  ��  �     H ��k��J�3���x���X� web/src/text/count.ts     k���e-k�����  (��  ��  �     �c�K{�����A�_ "web/src/views/CampaignListView.vue        k
�%nVgk
�%nVg  (��  ��  �     ��힄�V�� H��b��9 web/src/views/CampaignView.vue    k
>�.��qk
>�.��q  (��  ��  �     
43	l`׳'�[Կs����%��  !web/src/views/NewCampaignView.vue kj���[kj���J  %ju  ��  �      ��pN��n����T��z���4 web/src/views/NotFoundView.vue    k
P�/ڤ�k
P�/ڤ�  *�  ��  �     �VĨj�v(_�S��Uhc�ԯ !web/src/views/UnsubscribeView.vue k�H5H7k�H5H7  %jN  ��  �     �����	��^R5})I�0: web/tsconfig.json kj� \��kj� V��  %jA  ��  �      ��!�ؤ<*c��W��ALSɲ�� web/vite.config.ts        TREE  � 256 8
44	#o���>�zϞ��#:ؔ�web 57 2
45	�2VF��{$�������src 48 9
46	��b?���|k-�ټ ��api 4 0
47	��i[�}��((Ϸ){����i18n 2 0
48	7��vX�X2���@�	�Ztext 1 0
49	y�h�B��װ��Ϝ4views 5 0
50	R�b����%>pl�q4�t	router 1 0

[This file has NUL bytes in its first 8 KB: binary data, UTF-16/UTF-32 without a byte-order mark, or text with embedded NULs. Edit and Write will refuse it: change it with a shell command that keeps its encoding, or ask the user whether to convert it to UTF-8.]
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
12	
13		"scc/internal/apperr"
14		"scc/internal/campaign"
15		"scc/internal/httpx"
16		"scc/internal/live"
17		"scc/internal/llm"
18		"scc/internal/llmprovider"
19		"scc/internal/segment"
20	)
21	
22	// Deps are the api's dependencies.
23	type Deps struct {
24		Log *slog.Logger
25		DB  *pgxpool.Pool
26		LLM llmprovider.Resolution
27		// Runner calls the resolved LLM (mock-llm or Claude).
28		Runner *llm.Runner
29		// Messages configures rendering: SMS footer and unsubscribe links.
30		Messages campaign.MessageConfig
31		// LiveInterval is the dashboard poll interval; 500 ms when zero (D7).
32		LiveInterval time.Duration
33		// SendRate is the worker's limit per channel (SEND_RATE_PER_SECOND),
34		// shown next to the dashboard's rates.
35		SendRate float64
36	}
37	
38	// API holds the handlers' shared state.
39	type API struct {
40		log       *slog.Logger
41		db        *pgxpool.Pool
42		llm       llmprovider.Resolution
43		runner    *llm.Runner
44		catalog   *segment.Catalog
45		campaigns *campaign.Service
46		hub       *live.Hub
47		sendRate  float64
48	}
49	
50	type route struct {
51		method  string
52		pattern string
53		handler http.HandlerFunc
54	}
55	
56	// NewHandler returns the api router.
57	func NewHandler(d Deps) http.Handler {
58		interval := d.LiveInterval
59		if interval == 0 {
60			interval = 500 * time.Millisecond
61		}
62		catalog := segment.NewCatalog(d.DB)
63		a := &API{
64			log:       d.Log,
65			db:        d.DB,
66			llm:       d.LLM,
67			runner:    d.Runner,
68			catalog:   catalog,
69			campaigns: campaign.NewService(d.DB, catalog, d.Runner, d.Messages),
70			hub:       live.NewHub(d.DB, interval, d.Log),
71			sendRate:  d.SendRate,
72		}
73	
74		mux := http.NewServeMux()
75		mux.HandleFunc("GET /healthz", httpx.Liveness("api"))
76		mux.HandleFunc("GET /readyz", httpx.Readiness("api", httpx.ReadyTimeout, map[string]httpx.Check{"database": d.DB.Ping}, d.Log))
77		routes := a.routes()
78		for _, rt := range routes {
79			mux.Handle(rt.method+" "+rt.pattern, a.gate(rt.handler))
80		}
81		// Every other /api/ path: 405 on a known path, JSON 404 otherwise. The
82		// 404 also proves the web proxy reaches Go (smoke test).
83		mux.Handle("/api/", a.gate(a.unmatched(routes)))
84		return mux
85	}
86	
87	func (a *API) routes() []route {
88		return []route{
89			{http.MethodGet, "/api/meta", a.meta},
90			{http.MethodGet, "/api/campaigns", a.listCampaigns},
91			{http.MethodPost, "/api/campaigns", a.createCampaign},
92			{http.MethodGet, "/api/campaigns/{id}", a.getCampaign},
93			{http.MethodPatch, "/api/campaigns/{id}", a.patchCampaign},
94			{http.MethodPost, "/api/campaigns/{id}/segment", a.generateSegment},
95			{http.MethodPut, "/api/campaigns/{id}/segment", a.putSegment},
96			{http.MethodPost, "/api/campaigns/{id}/content", a.generateContent},
97			{http.MethodPut, "/api/campaigns/{id}/content", a.putContent},
98			{http.MethodGet, "/api/campaigns/{id}/preview", a.preview},
99			{http.MethodPost, "/api/campaigns/{id}/approve", a.approveCampaign},
100			{http.MethodPost, "/api/campaigns/{id}/send", a.sendCampaign},
101			{http.MethodGet, "/api/campaigns/{id}/stats", a.stats},
102			{http.MethodGet, "/api/campaigns/{id}/events", a.events},
103		}
104	}
105	
106	func (a *API) unmatched(routes []route) http.HandlerFunc {
107		return func(w http.ResponseWriter, r *http.Request) {
108			var allow []string
109			for _, rt := range routes {
110				if pathMatches(rt.pattern, r.URL.Path) {
111					allow = append(allow, rt.method)
112				}
113			}
114			if len(allow) > 0 {
115				w.Header().Set("Allow", strings.Join(allow, ", "))
116				a.fail(w, r, apperr.New(apperr.MethodNotAllowed, "method not allowed on this route"))
117				return
118			}
119			a.fail(w, r, apperr.New(apperr.NotFound, "route not found"))
120		}
121	}
122	
123	// pathMatches compares a mux pattern ("/api/campaigns/{id}") with a path.
124	func pathMatches(pattern, path string) bool {
125		ps, xs := strings.Split(pattern, "/"), strings.Split(path, "/")
126		if len(ps) != len(xs) {
127			return false
128		}
129		for i := range ps {
130			if strings.HasPrefix(ps[i], "{") {
131				if xs[i] == "" {
132					return false
133				}
134				continue
135			}
136			if ps[i] != xs[i] {
137				return false
138			}
139		}
140		return true
141	}
142	
143	// model is the requested LLM model, shown next to the provider (R28g).
144	func (a *API) model() string {
145		if a.runner == nil {
146			return ""
147		}
148		return a.runner.Model()
149	}
150	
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
45	func (a *API) gate(next http.Handler) http.Handler {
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
64			}()
65	
66			if !hostAllowed(r.Host) {
67				a.fail(rec, r, apperr.New(apperr.HostNotAllowed, "host not allowed"))
68				return
69			}
70			if unsafeMethod(r.Method) {
71				if !sameOrigin(r) {
72					a.fail(rec, r, apperr.New(apperr.OriginNotAllowed, "cross-origin requests are not allowed"))
73					return
74				}
75				if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
76					a.fail(rec, r, apperr.New(apperr.UnsupportedMediaType, "Content-Type must be application/json"))
77					return
78				}
79				key := r.Header.Get("Idempotency-Key")
80				if key == "" {
81					a.fail(rec, r, apperr.New(apperr.IdempotencyKeyRequired, "Idempotency-Key header is required"))
82					return
83				}
84				if !idempotencyKeyFormat.MatchString(key) {
85					a.fail(rec, r, apperr.New(apperr.IdempotencyKeyInvalid, "Idempotency-Key must be 8-64 characters of [A-Za-z0-9_-]"))
86					return
87				}
88				r.Body = http.MaxBytesReader(rec, r.Body, maxBody)
89			}
90			next.ServeHTTP(rec, r)
91		})
92	}
93	
94	func unsafeMethod(m string) bool {
95		return m != http.MethodGet && m != http.MethodHead && m != http.MethodOptions
96	}
97	
98	func hostname(hostport string) string {
99		if h, _, err := net.SplitHostPort(hostport); err == nil {
100			return h
101		}
102		return strings.Trim(hostport, "[]")
103	}
104	
105	func hostAllowed(host string) bool {
106		return slices.Contains(allowedHosts, textx.LowerASCII(hostname(host)))
107	}
108	
109	// sameOrigin rejects browser requests from another origin: Sec-Fetch-Site
110	// must be same-origin (or none: typed URL), and an Origin header must equal
111	// this request's own origin, port included, so another local web app on a
112	// different port cannot post either. Non-browser clients send neither.
113	func sameOrigin(r *http.Request) bool {
114		if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
115			return false
116		}
117		origin := r.Header.Get("Origin")
118		if origin == "" {
119			return true
120		}
121		return textx.EqualASCIIFold(origin, "http://"+r.Host) || textx.EqualASCIIFold(origin, "https://"+r.Host)
122	}
123	
124	func newRequestID() string {
125		b := make([]byte, 16)
126		_, _ = rand.Read(b)
127		return hex.EncodeToString(b)
128	}
129	
130	// recorder captures the status for the access log; Unwrap lets
131	// http.ResponseController reach Flush for SSE.
132	type recorder struct {
133		http.ResponseWriter
134		status int
135		wrote  bool
136	}
137	
138	func (r *recorder) WriteHeader(code int) {
139		if !r.wrote {
140			r.status, r.wrote = code, true
141		}
142		r.ResponseWriter.WriteHeader(code)
143	}
144	
145	func (r *recorder) Write(b []byte) (int, error) {
146		r.wrote = true
147		return r.ResponseWriter.Write(b)
148	}
149	
150	func (r *recorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }
151	
152	func stringify(v any) string {
153		if err, ok := v.(error); ok {
154			return err.Error()
155		}
156		if s, ok := v.(string); ok {
157			return s
158		}
159		return "non-string panic value"
160	}
161	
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
9		"net/http"
10		"regexp"
11		"strconv"
12	
13		"github.com/jackc/pgx/v5/pgconn"
14	
15		"scc/internal/apperr"
16		"scc/internal/httpx"
17		"scc/internal/jsonx"
18	)
19	
20	// fail writes the error envelope (Y24). Unknown errors are logged with the
21	// request id and reported as INTERNAL without detail; an unreachable
22	// database is UNAVAILABLE (R35e).
23	func (a *API) fail(w http.ResponseWriter, r *http.Request, err error) {
24		status, detail := a.errorDetail(r, err)
25		httpx.WriteJSON(w, status, httpx.ErrorBody{Error: detail})
26	}
27	
28	// errorDetail maps an error to its status and envelope; a stream sends the
29	// same envelope as its last event.
30	func (a *API) errorDetail(r *http.Request, err error) (int, httpx.ErrorDetail) {
31		var ae *apperr.Error
32		if !errors.As(err, &ae) {
33			var connErr *pgconn.ConnectError
34			if errors.Is(err, context.Canceled) && r.Context().Err() != nil {
35				// The client went away; nobody reads this answer.
36				ae = apperr.New(apperr.Unavailable, "the request was canceled")
37			} else if errors.As(err, &connErr) {
38				ae = apperr.New(apperr.Unavailable, "the database is unavailable")
39			} else {
40				a.log.Error("request failed", "request_id", RequestID(r.Context()), "error", err.Error())
41				ae = apperr.New(apperr.Internal, "internal error")
42			}
43		}
44		detail := httpx.ErrorDetail{Code: ae.Code, Message: ae.Message, Params: ae.Params}
45		for _, f := range ae.Fields {
46			detail.Errors = append(detail.Errors, httpx.FieldError{Path: f.Path, Code: f.Code, Params: f.Params})
47		}
48		return apperr.Status(ae.Code), detail
49	}
50	
51	func etag(version int) string { return `"` + strconv.Itoa(version) + `"` }
52	
53	// writeVersioned writes a JSON body with the campaign version as ETag.
54	func writeVersioned(w http.ResponseWriter, status, version int, v any) {
55		w.Header().Set("ETag", etag(version))
56		httpx.WriteJSON(w, status, v)
57	}
58	
59	var ifMatchFormat = regexp.MustCompile(`^"([1-9][0-9]{0,8})"$`)
60	
61	// ifMatch reads the campaign version the client saw (D13). Edits without it
62	// are refused, so two tabs cannot silently overwrite each other (S7).
63	func ifMatch(r *http.Request) (int, error) {
64		h := r.Header.Get("If-Match")
65		if h == "" {
66			return 0, apperr.New(apperr.IfMatchRequired, `If-Match: "<version>" is required`)
67		}
68		m := ifMatchFormat.FindStringSubmatch(h)
69		if m == nil {
70			return 0, apperr.New(apperr.IfMatchInvalid, `If-Match must be "<version>"`)
71		}
72		v, _ := strconv.Atoi(m[1])
73		return v, nil
74	}
75	
76	// readBody reads a request body and runs the raw-byte checks (D14).
77	func readBody(r *http.Request) ([]byte, error) {
78		b, err := io.ReadAll(r.Body)
79		if err != nil {
80			var tooLarge *http.MaxBytesError
81			if errors.As(err, &tooLarge) {
82				return nil, apperr.New(apperr.BodyTooLarge, "request body too large").With("max_bytes", maxBody)
83			}
84			return nil, apperr.New(apperr.InvalidJSON, "could not read the request body")
85		}
86		if is := jsonx.CheckRaw(b, maxBody); is != nil {
87			return nil, apperr.New(apperr.InvalidJSON, "the body is not a valid JSON document").
88				WithFields([]apperr.Field{{Path: is.Path, Code: is.Code, Params: is.Params}})
89		}
90		return b, nil
91	}
92	
93	// decodeBody validates the body against schema, then decodes it strictly.
94	func decodeBody(body []byte, schema *jsonx.Schema, dst any) error {
95		if issues := schema.Validate(body); len(issues) > 0 {
96			fields := make([]apperr.Field, len(issues))
97			for i, is := range issues {
98				fields[i] = apperr.Field{Path: is.Path, Code: is.Code, Params: is.Params}
99			}
100			return apperr.New(apperr.ValidationFailed, "the request body is invalid").WithFields(fields)
101		}
102		dec := json.NewDecoder(bytes.NewReader(body))
103		dec.DisallowUnknownFields()
104		if err := dec.Decode(dst); err != nil {
105			return apperr.New(apperr.ValidationFailed, "the request body is invalid")
106		}
107		return nil
108	}
109	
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
349	// heartbeat keeps idle proxies from closing the stream (D7).
350	const heartbeat = 15 * time.Second
351	
352	// events streams the campaign snapshots (R21b): the current one at once, then
353	// each change; a reconnect starts with a full snapshot again (D7).
354	func (a *API) events(w http.ResponseWriter, r *http.Request) {
355		id := r.PathValue("id")
356		if !ids.Valid(id) {
357			a.fail(w, r, apperr.New(apperr.NotFound, "campaign not found"))
358			return
359		}
360		if _, err := live.Read(r.Context(), a.db, id); err != nil {
361			a.fail(w, r, err)
362			return
363		}
364		ctx, cancel := httpx.StreamContext(r)
365		defer cancel()
366		rc := http.NewResponseController(w)
367		h := w.Header()
368		h.Set("Content-Type", "text/event-stream")
369		h.Set("Cache-Control", "no-cache")
370		h.Set("X-Accel-Buffering", "no")
371		w.WriteHeader(http.StatusOK)
372		_, _ = io.WriteString(w, "retry: 1000\n\n")
373		_ = rc.Flush()
374	
375		snaps, stop := a.hub.Subscribe(id)
376		defer stop()
377		ping := time.NewTicker(heartbeat)
378		defer ping.Stop()
379		for {
380			select {
381			case <-ctx.Done():
382				return
383			case s := <-snaps:
384				if err := writeEvent(w, "snapshot", s.Seq, s); err != nil {
385					return
386				}
387			case <-ping.C:
388				if _, err := io.WriteString(w, ": ping\n\n"); err != nil {
389					return
390				}
391			}
392			if err := rc.Flush(); err != nil {
393				return
394			}
395		}
396	}
397	
398	func writeEvent(w io.Writer, event string, id int64, data any) error {
399		b, err := json.Marshal(data)
400		if err != nil {
401			return err
402		}
403		_, err = fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", id, event, b)
404		return err
405	}
406	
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
15		"scc/internal/content"
16		"scc/internal/httpx"
17		"scc/internal/jsonx"
18		"scc/internal/llm"
19	)
20	
21	var contentSchema = mustSchema(map[string]any{
22		"type": "object", "additionalProperties": false,
23		"required": []any{"sms_text", "email_subject", "email_body"},
24		"properties": map[string]any{
25			"sms_text":      map[string]any{"type": "string"},
26			"email_subject": map[string]any{"type": "string"},
27			"email_body":    map[string]any{"type": "string"},
28		},
29	})
30	
31	// writeTimeout bounds one write to the browser, below the stream's idle
32	// limit: a stuck browser must not look like a stalled model.
33	const writeTimeout = 10 * time.Second
34	
35	// contentFields are the fields the draft shows as they stream.
36	var contentFields = []string{"sms_text", "email_subject", "email_body"}
37	
38	type sseEvent struct {
39		name string
40		data any
41	}
42	
43	// streamObserver turns the step's progress into events (D23). It runs on the
44	// job's goroutine; the handler alone writes to the response.
45	type streamObserver struct {
46		events  chan<- sseEvent
47		parsers map[int]*jsonx.FieldStream
48	}
49	
50	func (o *streamObserver) Call(n int, kind string, wait time.Duration) {
51		o.parsers[n] = jsonx.NewFieldStream(contentFields...)
52		o.events <- sseEvent{"attempt", map[string]any{"n": n, "kind": kind, "wait_ms": wait.Milliseconds()}}
53	}
54	
55	func (o *streamObserver) Text(n int, delta string) {
56		fs := o.parsers[n]
57		if fs == nil {
58			return
59		}
60		for _, f := range fs.Write(delta) {
61			o.events <- sseEvent{"field_delta", map[string]any{"n": n, "field": f.Field, "text": f.Text}}
62		}
63	}
64	
65	func (o *streamObserver) Fallback(n int, servedModel string) {
66		o.events <- sseEvent{"fallback", map[string]any{"n": n, "served_model": servedModel}}
67	}
68	
69	// Done reports a draft the user saw but that will not be kept: codes,
70	// pointers and the public parameters of the issues, never the raw output
71	// (R7c; campaign.Fields).
72	func (o *streamObserver) Done(n int, a llm.Attempt) {
73		if a.Outcome == llm.OutcomeValid {
74			return
75		}
76		fields := campaign.Fields(a.Issues)
77		errs := make([]httpx.FieldError, len(fields))
78		for i, f := range fields {
79			errs[i] = httpx.FieldError{Path: f.Path, Code: f.Code, Params: f.Params}
80		}
81		o.events <- sseEvent{"draft_discarded", map[string]any{"n": n, "reason": a.Outcome, "errors": errs}}
82	}
83	
84	func writeNamed(w io.Writer, event string, data any) error {
85		b, err := json.Marshal(data)
86		if err != nil {
87			return err
88		}
89		_, err = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b)
90		return err
91	}
92	
93	// generateContent streams the content generation as server-sent events (R7,
94	// D23): started, then per call attempt, field_delta, fallback and
95	// draft_discarded, and last result or error. Errors found before the stream
96	// starts are plain JSON errors with their status. There is no retry line: a
97	// reconnect would start a new, paid call (D7).
98	func (a *API) generateContent(w http.ResponseWriter, r *http.Request) {
99		version, err := ifMatch(r)
100		if err != nil {
101			a.fail(w, r, err)
102			return
103		}
104		body, err := readBody(r)
105		if err != nil {
106			a.fail(w, r, err)
107			return
108		}
109		if err := decodeBody(body, generateSchema, &struct{}{}); err != nil {
110			a.fail(w, r, err)
111			return
112		}
113		id := r.PathValue("id")
114		job, err := a.campaigns.StartContent(r.Context(), id, version)
115		if err != nil {
116			a.fail(w, r, err)
117			return
118		}
119		defer job.Close()
120	
121		ctx, cancel := httpx.StreamContext(r)
122		defer cancel()
123		rc := http.NewResponseController(w)
124		h := w.Header()
125		h.Set("Content-Type", "text/event-stream")
126		h.Set("Cache-Control", "no-cache")
127		h.Set("X-Accel-Buffering", "no")
128		w.WriteHeader(http.StatusOK)
129	
130		alive := true
131		send := func(event string, data any) {
132			if !alive {
133				return
134			}
135			_ = rc.SetWriteDeadline(time.Now().Add(writeTimeout))
136			if writeNamed(w, event, data) != nil || rc.Flush() != nil {
137				alive = false
138				cancel() // the client is gone: stop the model (Y13)
139			}
140		}
141		send("started", map[string]any{"campaign_id": id})
142	
143		events := make(chan sseEvent, 256)
144		type outcome struct {
145			d   campaign.Detail
146			err error
147		}
148		done := make(chan outcome, 1)
149		go func() {
150			defer func() {
151				if p := recover(); p != nil {
152					a.log.Error("panic in content generation", "request_id", RequestID(r.Context()))
153					done <- outcome{err: apperr.New(apperr.Internal, "internal error")}
154				}
155			}()
156			d, err := job.Run(ctx, &streamObserver{events: events, parsers: map[int]*jsonx.FieldStream{}})
157			done <- outcome{d, err}
158		}()
159	
160		ping := time.NewTicker(heartbeat)
161		defer ping.Stop()
162		for {
163			select {
164			case ev := <-events:
165				send(ev.name, ev.data)
166			case <-ping.C:
167				if alive {
168					_ = rc.SetWriteDeadline(time.Now().Add(writeTimeout))
169					if _, err := io.WriteString(w, ": ping\n\n"); err != nil || rc.Flush() != nil {
170						alive = false
171						cancel()
172					}
173				}
174			case out := <-done:
175				for drained := false; !drained; {
176					select {
177					case ev := <-events:
178						send(ev.name, ev.data)
179					default:
180						drained = true
181					}
182				}
183				if out.err != nil {
184					err := out.err
185					if errors.Is(err, context.Canceled) && ctx.Err() != nil {
186						// The shutdown or a failed write cut the stream, not a
187						// fault: the client may try again (Y24).
188						err = apperr.New(apperr.Unavailable, "the stream was interrupted")
189					}
190					_, detail := a.errorDetail(r, err)
191					send("error", detail)
192					return
193				}
194				send("result", out.d)
195				return
196			}
197		}
198	}
199	
200	// putContent stores texts written or edited by a person (R11).
201	func (a *API) putContent(w http.ResponseWriter, r *http.Request) {
202		version, err := ifMatch(r)
203		if err != nil {
204			a.fail(w, r, err)
205			return
206		}
207		body, err := readBody(r)
208		if err != nil {
209			a.fail(w, r, err)
210			return
211		}
212		var in content.Content
213		if err := decodeBody(body, contentSchema, &in); err != nil {
214			a.fail(w, r, err)
215			return
216		}
217		d, err := a.campaigns.PutContent(r.Context(), r.PathValue("id"), version, in)
218		if err != nil {
219			a.fail(w, r, err)
220			return
221		}
222		writeVersioned(w, http.StatusOK, d.Version, d)
223	}
224	
225	// preview renders the content for a recipient and in the worst case (R10f).
226	func (a *API) preview(w http.ResponseWriter, r *http.Request) {
227		var userID int64
228		if raw := r.URL.Query().Get("user_id"); raw != "" {
229			v, err := strconv.ParseInt(raw, 10, 64)
230			if err != nil || v <= 0 {
231				a.fail(w, r, apperr.New(apperr.ValidationFailed, "user_id must be a positive integer"))
232				return
233			}
234			userID = v
235		}
236		p, err := a.campaigns.Preview(r.Context(), r.PathValue("id"), userID)
237		if err != nil {
238			a.fail(w, r, err)
239			return
240		}
241		httpx.WriteJSON(w, http.StatusOK, p)
242	}
243	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/service.go"
}
```

#### Araç sonucu

```
1	package campaign
2	
3	import (
4		"bytes"
5		"context"
6		"encoding/base64"
7		"encoding/json"
8		"errors"
9		"net/url"
10		"slices"
11		"time"
12	
13		"github.com/jackc/pgx/v5"
14		"github.com/jackc/pgx/v5/pgxpool"
15	
16		"scc/internal/apperr"
17		"scc/internal/content"
18		"scc/internal/ids"
19		"scc/internal/jsonx"
20		"scc/internal/llm"
21		"scc/internal/segment"
22		"scc/internal/textx"
23	)
24	
25	// Brief limits (R1).
26	const (
27		BriefMin = 10
28		BriefMax = 2000
29	)
30	
31	// Service implements the campaign use cases behind the API.
32	type Service struct {
33		db       *pgxpool.Pool
34		catalog  *segment.Catalog
35		runner   *llm.Runner
36		messages MessageConfig
37	}
38	
39	// NewService returns a service over db; runner calls the LLM, messages
40	// configures rendering.
41	func NewService(db *pgxpool.Pool, catalog *segment.Catalog, runner *llm.Runner, messages MessageConfig) *Service {
42		return &Service{db: db, catalog: catalog, runner: runner, messages: messages}
43	}
44	
45	// Detail is the campaign as the UI shows it.
46	type Detail struct {
47		Campaign
48		Generation Generation      `json:"generation"`
49		Segment    *SegmentVersion `json:"segment"`
50		Content    *ContentVersion `json:"content"`
51		ContentEnv *ContentEnv     `json:"content_env"`
52		Readiness  *Readiness      `json:"readiness"`
53		Approval   *Approval       `json:"approval"`
54	}
55	
56	// Generation tells whether an LLM generation holds the campaign's lease.
57	type Generation struct {
58		InProgress bool `json:"in_progress"`
59	}
60	
61	// CreateInput is the body of POST /api/campaigns.
62	type CreateInput struct {
63		Brief    string   `json:"brief"`
64		Channels []string `json:"channels"`
65		CTAURL   *string  `json:"cta_url"`
66	}
67	
68	// Create validates the input and inserts a draft campaign inside tx (the API
69	// writes the idempotency record in the same transaction).
70	func (s *Service) Create(ctx context.Context, tx pgx.Tx, in CreateInput) (Detail, error) {
71		brief, err := checkBrief(in.Brief)
72		if err != nil {
73			return Detail{}, err
74		}
75		channels := in.Channels
76		if channels == nil {
77			channels = []string{"sms", "email"} // Y6: both channels by default
78		}
79		if channels, err = checkChannels(channels); err != nil {
80			return Detail{}, err
81		}
82		cta, err := checkCTA(in.CTAURL)
83		if err != nil {
84			return Detail{}, err
85		}
86		c, err := insert(ctx, tx, ids.New(), brief, channels, cta)
87		if err != nil {
88			return Detail{}, err
89		}
90		return Detail{Campaign: c}, nil
91	}
92	
93	// Get returns the campaign detail.
94	func (s *Service) Get(ctx context.Context, id string) (Detail, error) {
95		if !ids.Valid(id) {
96			return Detail{}, notFound()
97		}
98		return s.detail(ctx, s.db, id)
99	}
100	
101	func (s *Service) detail(ctx context.Context, q Query, id string) (Detail, error) {
102		c, err := get(ctx, q, id)
103		if err != nil {
104			return Detail{}, err
105		}
106		d := Detail{Campaign: c}
107		d.Generation.InProgress = c.GenInProgress
108		var env content.Env
109		if c.SegmentVersionID != nil {
110			v, err := getSegmentVersion(ctx, q, *c.SegmentVersionID)
111			if err != nil {
112				return Detail{}, err
113			}
114			d.Segment = &v
115			if env, err = s.contentEnv(ctx, q, v.Rule); err != nil {
116				return Detail{}, err
117			}
118			d.ContentEnv = newContentEnv(env)
119		}
120		if c.ContentVersionID != nil {
121			cv, err := getContentVersion(ctx, q, *c.ContentVersionID)
122			if err != nil {
123				return Detail{}, err
124			}
125			// Warnings follow the current brief and link (R12, R13g).
126			cv.Warnings = content.Warnings(c.Brief, c.CTAURL, c.Channels, cv.Content)
127			cv.Lengths.SMS, cv.Lengths.Subject, cv.Lengths.Body = content.Lengths(cv.Content, env)
128			d.Content = &cv
129		}
130		if c.Status == Draft {
131			r, err := s.readiness(ctx, q, c, d.Segment, d.Content, env)
132			if err != nil {
133				return Detail{}, err
134			}
135			d.Readiness = r
136		}
137		if c.ApprovedAt != nil {
138			d.Approval = &Approval{
139				ApprovedAt: *c.ApprovedAt, Channels: c.ApprovedChannels, Note: c.ApprovalNote,
140				AcceptedWarnings: c.AcceptedWarnings,
141			}
142			if c.ApprovedBy != nil {
143				d.Approval.ApprovedBy = *c.ApprovedBy
144			}
145			if c.ApprovedFooter != nil {
146				d.Approval.SMSFooter = *c.ApprovedFooter
147			}
148		}
149		return d, nil
150	}
151	
152	// PatchInput is the body of PATCH /api/campaigns/{id}; absent fields keep
153	// their value, an empty cta_url clears it.
154	type PatchInput struct {
155		Brief    *string   `json:"brief"`
156		Channels *[]string `json:"channels"`
157		CTAURL   *string   `json:"cta_url"`
158	}
159	
160	// Patch edits brief, channel set or CTA link at the version the client saw.
161	func (s *Service) Patch(ctx context.Context, id string, version int, in PatchInput) (Detail, error) {
162		if !ids.Valid(id) {
163			return Detail{}, notFound()
164		}
165		var changes []assign
166		if in.Brief != nil {
167			brief, err := checkBrief(*in.Brief)
168			if err != nil {
169				return Detail{}, err
170			}
171			changes = append(changes, setBrief(brief))
172		}
173		if in.Channels != nil {
174			channels, err := checkChannels(*in.Channels)
175			if err != nil {
176				return Detail{}, err
177			}
178			changes = append(changes, setChannels(channels))
179		}
180		if in.CTAURL != nil {
181			cta, err := checkCTA(in.CTAURL)
182			if err != nil {
183				return Detail{}, err
184			}
185			changes = append(changes, setCTAURL(cta))
186		}
187		if len(changes) == 0 {
188			return Detail{}, apperr.New(apperr.ValidationFailed, "nothing to change")
189		}
190		var d Detail
191		err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
192			if _, err := edit(ctx, tx, id, version, changes); err != nil {
193				return err
194			}
195			var err error
196			d, err = s.detail(ctx, tx, id)
197			return err
198		})
199		return d, err
200	}
201	
202	// PutSegment stores a rule written or corrected by a person (R5c, Y7). It
203	// goes through the same validator as LLM output; the result is a new,
204	// immutable version with fresh counts.
205	func (s *Service) PutSegment(ctx context.Context, id string, version int, body []byte) (Detail, error) {
206		if !ids.Valid(id) {
207			return Detail{}, notFound()
208		}
209		doc, err := segmentDocument(body)
210		if err != nil {
211			return Detail{}, err
212		}
213		v, err := s.catalog.Validator(ctx)
214		if err != nil {
215			return Detail{}, err
216		}
217		rule, issues := v.Parse(doc)
218		if len(issues) > 0 {
219			return Detail{}, apperr.New(apperr.SegmentInvalid, "the segment rule is invalid").WithFields(Fields(issues))
220		}
221		var d Detail
222		err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
223			sv := SegmentVersion{ID: ids.New(), Source: "human", Rule: rule}
224			if _, err := edit(ctx, tx, id, version, []assign{setSegmentVersion(sv.ID)}); err != nil {
225				return err
226			}
227			counts, err := segment.Count(ctx, tx, rule)
228			if err != nil {
229				return err
230			}
231			sv.Counts, sv.Warnings = counts, segment.Warnings(rule, counts)
232			if err := insertSegmentVersion(ctx, tx, id, &sv); err != nil {
233				return err
234			}
235			d, err = s.detail(ctx, tx, id)
236			return err
237		})
238		return d, err
239	}
240	
241	// segmentDocument turns the body of PUT /segment ({conditions, unmapped?,
242	// channel_hint?}) into a segment.v1 document with status ok.
243	func segmentDocument(body []byte) ([]byte, error) {
244		var in struct {
245			Conditions  json.RawMessage `json:"conditions"`
246			Unmapped    json.RawMessage `json:"unmapped"`
247			ChannelHint json.RawMessage `json:"channel_hint"`
248		}
249		dec := json.NewDecoder(bytes.NewReader(body))
250		dec.DisallowUnknownFields()
251		if err := dec.Decode(&in); err != nil {
252			return nil, apperr.New(apperr.ValidationFailed, "invalid segment body").
253				WithFields([]apperr.Field{{Path: "", Code: jsonx.CodeUnknownField, Params: map[string]any{"detail": err.Error()}}})
254		}
255		if len(in.Conditions) == 0 {
256			return nil, apperr.New(apperr.SegmentInvalid, "conditions are required").
257				WithFields([]apperr.Field{{Path: "/conditions", Code: jsonx.CodeMissingField}})
258		}
259		if len(in.Unmapped) == 0 {
260			in.Unmapped = json.RawMessage(`[]`)
261		}
262		if len(in.ChannelHint) == 0 {
263			in.ChannelHint = json.RawMessage(`"none"`)
264		}
265		var b bytes.Buffer
266		b.WriteString(`{"status":"ok","reason":"","conditions":`)
267		b.Write(in.Conditions)
268		b.WriteString(`,"unmapped":`)
269		b.Write(in.Unmapped)
270		b.WriteString(`,"channel_hint":`)
271		b.Write(in.ChannelHint)
272		b.WriteString(`}`)
273		return b.Bytes(), nil
274	}
275	
276	// Fields converts validation issues into API field errors.
277	func Fields(issues []jsonx.Issue) []apperr.Field {
278		out := make([]apperr.Field, len(issues))
279		for i, is := range issues {
280			out[i] = apperr.Field{Path: is.Path, Code: is.Code, Params: publicParams(is.Params)}
281		}
282		return out
283	}
284	
285	// publicParams leaves out the free-text "detail" of a parser or schema
286	// checker: it can quote the model's output without bound (R7c). The repair
287	// prompt and llm_calls keep it.
288	func publicParams(p map[string]any) map[string]any {
289		if _, ok := p["detail"]; !ok {
290			return p
291		}
292		out := make(map[string]any, len(p))
293		for k, v := range p {
294			if k != "detail" {
295				out[k] = v
296			}
297		}
298		if len(out) == 0 {
299			return nil
300		}
301		return out
302	}
303	
304	// List returns campaigns newest first. The cursor is opaque to clients.
305	func (s *Service) List(ctx context.Context, limit int, rawCursor string) ([]Summary, string, error) {
306		if limit <= 0 || limit > 100 {
307			limit = 20
308		}
309		var after *cursor
310		if rawCursor != "" {
311			c, err := decodeCursor(rawCursor)
312			if err != nil {
313				return nil, "", apperr.New(apperr.ValidationFailed, "invalid cursor")
314			}
315			after = &c
316		}
317		items, err := list(ctx, s.db, limit+1, after)
318		if err != nil {
319			return nil, "", err
320		}
321		next := ""
322		if len(items) > limit {
323			items = items[:limit]
324			last := items[len(items)-1]
325			next = encodeCursor(cursor{CreatedAt: last.CreatedAt, ID: last.ID})
326		}
327		for i := range items {
328			items[i].Brief = textx.Truncate(items[i].Brief, 140)
329		}
330		return items, next, nil
331	}
332	
333	type cursor struct {
334		CreatedAt time.Time `json:"t"`
335		ID        string    `json:"id"`
336	}
337	
338	func encodeCursor(c cursor) string {
339		b, _ := json.Marshal(c)
340		return base64.RawURLEncoding.EncodeToString(b)
341	}
342	
343	func decodeCursor(s string) (cursor, error) {
344		var c cursor
345		b, err := base64.RawURLEncoding.DecodeString(s)
346		if err != nil {
347			return c, err
348		}
349		if err := json.Unmarshal(b, &c); err != nil {
350			return c, err
351		}
352		if !ids.Valid(c.ID) {
353			return c, errors.New("invalid cursor id")
354		}
355		return c, nil
356	}
357	
358	// checkBrief normalizes (NFC, trimmed) and checks the length in code points
359	// (R1, Y4).
360	func checkBrief(s string) (string, error) {
361		brief := textx.TrimSpace(textx.NFC(s))
362		n := textx.Len(brief)
363		switch {
364		case n == 0:
365			return "", apperr.New(apperr.BriefEmpty, "the brief is empty")
366		case n < BriefMin:
367			return "", apperr.New(apperr.BriefTooShort, "the brief is too short").With("min", BriefMin).With("length", n)
368		case n > BriefMax:
369			return "", apperr.New(apperr.BriefTooLong, "the brief is too long").With("max", BriefMax).With("length", n)
370		}
371		return brief, nil
372	}
373	
374	// checkChannels accepts a non-empty subset of sms and email and returns it in
375	// canonical order.
376	func checkChannels(in []string) ([]string, error) {
377		var out []string
378		for _, ch := range segment.Channels {
379			if slices.Contains(in, ch.Name) {
380				out = append(out, ch.Name)
381			}
382		}
383		for _, c := range in {
384			if _, ok := segment.ChannelByName(c); !ok {
385				return nil, apperr.New(apperr.ChannelsInvalid, "unknown channel").With("channel", textx.Truncate(c, 20))
386			}
387		}
388		if len(out) == 0 {
389			return nil, apperr.New(apperr.ChannelsInvalid, "at least one channel is required")
390		}
391		return out, nil
392	}
393	
394	// checkCTA accepts an optional https link (D15); an empty value clears it.
395	func checkCTA(in *string) (*string, error) {
396		if in == nil {
397			return nil, nil
398		}
399		v := textx.TrimSpace(textx.NFC(*in))
400		if v == "" {
401			return nil, nil
402		}
403		u, err := url.Parse(v)
404		if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || textx.Len(v) > 500 {
405			return nil, apperr.New(apperr.CTAURLInvalid, "the CTA link must be an https URL")
406		}
407		return &v, nil
408	}
409	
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
17	)
18	
19	// Campaign is one campaigns row.
20	type Campaign struct {
21		ID               string         `json:"id"`
22		Brief            string         `json:"brief"`
23		Channels         []string       `json:"channels"`
24		CTAURL           *string        `json:"cta_url"`
25		Status           Status         `json:"status"`
26		Version          int            `json:"version"`
27		SegmentVersionID *string        `json:"-"`
28		ContentVersionID *string        `json:"-"`
29		ApprovedVersion  *int           `json:"-"`
30		ApprovedAt       *time.Time     `json:"-"`
31		ApprovedChannels []string       `json:"-"`
32		ApprovedFooter   *string        `json:"-"`
33		ApprovedBy       *string        `json:"-"`
34		ApprovalNote     *string        `json:"-"`
35		AcceptedWarnings []ReadyWarning `json:"-"`
36		GenLeaseUntil    *time.Time     `json:"-"`
37		GenInProgress    bool           `json:"-"`
38		SendStartedAt    *time.Time     `json:"send_started_at"`
39		CompletedAt      *time.Time     `json:"completed_at"`
40		CreatedAt        time.Time      `json:"created_at"`
41		UpdatedAt        time.Time      `json:"updated_at"`
42	}
43	
44	// Query is satisfied by pgxpool.Pool and pgx.Tx.
45	type Query interface {
46		QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
47		Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
48	}
49	
50	const campaignColumns = `id::text, brief, channels, cta_url, status, version, segment_version_id::text,
51		content_version_id::text, approved_version, approved_at, approved_channels, approved_sms_footer, approved_by,
52		approval_note, accepted_warnings, gen_lease_until, send_started_at, completed_at,
53		created_at, updated_at, coalesce(gen_lease_until > clock.app_now(), false)`
54	
55	func scanCampaign(row pgx.Row) (Campaign, error) {
56		var (
57			c        Campaign
58			status   string
59			accepted []byte
60		)
61		err := row.Scan(&c.ID, &c.Brief, &c.Channels, &c.CTAURL, &status, &c.Version, &c.SegmentVersionID,
62			&c.ContentVersionID, &c.ApprovedVersion, &c.ApprovedAt, &c.ApprovedChannels, &c.ApprovedFooter, &c.ApprovedBy,
63			&c.ApprovalNote, &accepted, &c.GenLeaseUntil, &c.SendStartedAt, &c.CompletedAt,
64			&c.CreatedAt, &c.UpdatedAt, &c.GenInProgress)
65		c.Status = Status(status)
66		if err == nil && accepted != nil {
67			err = json.Unmarshal(accepted, &c.AcceptedWarnings)
68		}
69		return c, err
70	}
71	
72	func notFound() error { return apperr.New(apperr.NotFound, "campaign not found") }
73	
74	// insert creates a draft campaign at version 1 ("[*] → draft").
75	func insert(ctx context.Context, tx pgx.Tx, id, brief string, channels []string, cta *string) (Campaign, error) {
76		c, err := scanCampaign(tx.QueryRow(ctx,
77			`INSERT INTO campaigns (id, brief, channels, cta_url, status, version) VALUES ($1, $2, $3, $4, $5, 1)
78			 RETURNING `+campaignColumns, id, brief, channels, cta, string(Draft)))
79		if err != nil {
80			return Campaign{}, fmt.Errorf("insert campaign: %w", err)
81		}
82		return c, nil
83	}
84	
85	// get reads a campaign.
86	func get(ctx context.Context, q Query, id string) (Campaign, error) {
87		c, err := scanCampaign(q.QueryRow(ctx, "SELECT "+campaignColumns+" FROM campaigns WHERE id = $1", id))
88		if errors.Is(err, pgx.ErrNoRows) {
89			return Campaign{}, notFound()
90		}
91		if err != nil {
92			return Campaign{}, fmt.Errorf("read campaign: %w", err)
93		}
94		return c, nil
95	}
96	
97	// assign is one column change of an edit. Columns are whitelisted constants.
98	type assign struct {
99		column string
100		value  any
101	}
102	
103	func setBrief(v string) assign           { return assign{"brief", v} }
104	func setChannels(v []string) assign      { return assign{"channels", v} }
105	func setCTAURL(v *string) assign         { return assign{"cta_url", v} }
106	func setSegmentVersion(id string) assign { return assign{"segment_version_id", id} }
107	func setContentVersion(id string) assign { return assign{"content_version_id", id} }
108	
109	// edit applies an Edit transition with one conditional UPDATE (D8, D13): the
110	// row changes only if it still has the version the client saw and a status
111	// that allows editing. The version goes up, the status becomes draft and any
112	// approval is dropped (S5, S6).
113	func edit(ctx context.Context, tx pgx.Tx, id string, version int, changes []assign) (Campaign, error) {
114		return update(ctx, tx, id, version, "", changes)
115	}
116	
117	// editLeased is edit for the result of an LLM generation: the row must also
118	// still carry the generation's lease token, and the lease is released in the
119	// same statement.
120	func editLeased(ctx context.Context, tx pgx.Tx, id string, version int, token string, changes []assign) (Campaign, error) {
121		return update(ctx, tx, id, version, token, changes)
122	}
123	
124	func update(ctx context.Context, tx pgx.Tx, id string, version int, token string, changes []assign) (Campaign, error) {
125		args := []any{id, version, fromStates(Edit), string(Target(Edit))}
126		set, where := "", ""
127		for _, a := range changes {
128			args = append(args, a.value)
129			set += a.column + " = $" + strconv.Itoa(len(args)) + ", "
130		}
131		if token != "" {
132			args = append(args, token)
133			set += "gen_lease_token = NULL, gen_lease_until = NULL, "
134			where = " AND gen_lease_token = $" + strconv.Itoa(len(args))
135		}
136		sql := "UPDATE campaigns SET " + set + `version = version + 1, status = $4,
137			approved_version = NULL, approved_segment_version_id = NULL, approved_content_version_id = NULL,
138			approved_channels = NULL, approved_sms_footer = NULL, approved_digest = NULL, accepted_warnings = NULL,
139			approved_by = NULL, approved_at = NULL, approval_note = NULL, updated_at = clock.app_now()
140			WHERE id = $1 AND version = $2 AND status = ANY($3::text[])` + where + `
141			RETURNING ` + campaignColumns
142		c, err := scanCampaign(tx.QueryRow(ctx, sql, args...))
143		if errors.Is(err, pgx.ErrNoRows) {
144			if err := diagnose(ctx, tx, id, version, Edit); err != nil {
145				return Campaign{}, err
146			}
147			if token != "" {
148				// Version and status match: the lease was lost (it expired
149				// and another generation took it).
150				return Campaign{}, apperr.New(apperr.GenerationInProgress, "another generation holds the campaign")
151			}
152			return Campaign{}, apperr.New(apperr.VersionConflict, "the campaign changed since it was read")
153		}
154		if err != nil {
155			return Campaign{}, fmt.Errorf("edit campaign: %w", err)
156		}
157		return c, nil
158	}
159	
160	// lease is what a generation works on, read in the statement that took the
161	// lease: nothing can change it while the lease and the version hold.
162	type lease struct {
163		brief            string
164		channels         []string
165		cta              *string
166		segmentVersionID *string
167	}
168	
169	// acquireLease takes the generation lease (R33d) at the version the client
170	// saw, if the status allows editing and no live lease exists.
171	func acquireLease(ctx context.Context, q Query, id string, version int, token string) (lease, error) {
172		var l lease
173		err := q.QueryRow(ctx, `UPDATE campaigns
174			SET gen_lease_token = $3, gen_lease_until = clock.app_now() + make_interval(secs => $4)
175			WHERE id = $1 AND version = $2 AND status = ANY($5::text[])
176			  AND (gen_lease_until IS NULL OR gen_lease_until <= clock.app_now())
177			RETURNING brief, channels, cta_url, segment_version_id::text`, id, version, token, LeaseDuration, fromStates(Edit)).
178			Scan(&l.brief, &l.channels, &l.cta, &l.segmentVersionID)
179		if errors.Is(err, pgx.ErrNoRows) {
180			if err := diagnose(ctx, q, id, version, Edit); err != nil {
181				return lease{}, err
182			}
183			return lease{}, apperr.New(apperr.GenerationInProgress, "a generation is already running for this campaign")
184		}
185		if err != nil {
186			return lease{}, fmt.Errorf("acquire generation lease: %w", err)
187		}
188		return l, nil
189	}
190	
191	// releaseLease frees the lease if this generation still holds it.
192	func releaseLease(ctx context.Context, q Query, id, token string) error {
193		var released string
194		err := q.QueryRow(ctx, `UPDATE campaigns SET gen_lease_token = NULL, gen_lease_until = NULL
195			WHERE id = $1 AND gen_lease_token = $2 RETURNING id::text`, id, token).Scan(&released)
196		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
197			return fmt.Errorf("release generation lease: %w", err)
198		}
199		return nil
200	}
201	
202	// diagnose explains a CAS miss: unknown campaign, stale version (S7) or a
203	// status that does not allow the action (R34b). It returns nil when version
204	// and status match, i.e. another condition of the CAS failed.
205	func diagnose(ctx context.Context, q Query, id string, version int, a Action) error {
206		var (
207			current int
208			status  string
209		)
210		err := q.QueryRow(ctx, "SELECT version, status FROM campaigns WHERE id = $1", id).Scan(&current, &status)
211		if errors.Is(err, pgx.ErrNoRows) {
212			return notFound()
213		}
214		if err != nil {
215			return fmt.Errorf("read campaign: %w", err)
216		}
217		if current != version {
218			return apperr.New(apperr.VersionConflict, "the campaign changed since it was read").
219				With("current_version", current).With("status", status)
220		}
221		if !Allowed(Status(status), a) {
222			return apperr.New(apperr.InvalidTransition, "the action is not allowed in this status").
223				With("status", status).With("action", string(a))
224		}
225		return nil
226	}
227	
228	// SegmentVersion is one immutable segment_versions row.
229	type SegmentVersion struct {
230		ID        string            `json:"id"`
231		Seq       int               `json:"seq"`
232		Source    string            `json:"source"`
233		LLMCallID *string           `json:"-"`
234		Rule      segment.Rule      `json:"rule"`
235		Counts    segment.Counts    `json:"counts"`
236		Warnings  []segment.Warning `json:"warnings"`
237		LLM       *LLMInfo          `json:"llm,omitempty"`
238		CreatedAt time.Time         `json:"created_at"`
239	}
240	
241	// insertSegmentVersion appends a version. seq is the next number of the
242	// campaign; the caller holds the campaign row lock (its edit ran first in the
243	// same transaction), so concurrent inserts cannot pick the same number.
244	func insertSegmentVersion(ctx context.Context, tx pgx.Tx, campaignID string, v *SegmentVersion) error {
245		err := tx.QueryRow(ctx,
246			`INSERT INTO segment_versions (id, campaign_id, seq, rule, source, llm_call_id, counts, warnings)
247			 SELECT $1, $2, coalesce(max(seq), 0) + 1, $3, $4, $5, $6, $7 FROM segment_versions WHERE campaign_id = $2
248			 RETURNING seq, created_at`,
249			v.ID, campaignID, v.Rule, v.Source, v.LLMCallID, v.Counts, v.Warnings).Scan(&v.Seq, &v.CreatedAt)
250		if err != nil {
251			return fmt.Errorf("insert segment version: %w", err)
252		}
253		return nil
254	}
255	
256	func getSegmentVersion(ctx context.Context, q Query, id string) (SegmentVersion, error) {
257		var (
258			v                            SegmentVersion
259			attempt                      *int
260			provider, model, servedModel *string
261			fallbackUsed                 *bool
262		)
263		err := q.QueryRow(ctx,
264			`SELECT sv.id::text, sv.seq, sv.source, sv.llm_call_id::text, sv.rule, sv.counts, sv.warnings, sv.created_at,
265			        lc.attempt, lc.provider, lc.model, lc.served_model, lc.fallback_used
266			 FROM segment_versions sv LEFT JOIN llm_calls lc ON lc.id = sv.llm_call_id
267			 WHERE sv.id = $1`, id).
268			Scan(&v.ID, &v.Seq, &v.Source, &v.LLMCallID, &v.Rule, &v.Counts, &v.Warnings, &v.CreatedAt,
269				&attempt, &provider, &model, &servedModel, &fallbackUsed)
270		if err != nil {
271			return SegmentVersion{}, fmt.Errorf("read segment version: %w", err)
272		}
273		if attempt != nil {
274			// The accepted call is the run's last: its number is the attempt count.
275			v.LLM = &LLMInfo{Attempts: *attempt, Provider: deref(provider), Model: deref(model),
276				ServedModel: deref(servedModel), FallbackUsed: fallbackUsed != nil && *fallbackUsed}
277		}
278		return v, nil
279	}
280	
281	func deref(s *string) string {
282		if s == nil {
283			return ""
284		}
285		return *s
286	}
287	
288	// insertLLMCall records one LLM attempt (R32). Only the raw output, never a
289	// prompt with personal data, is stored; the output is data for audit. Text
290	// from the model or the API may carry U+0000, which Postgres text and jsonb
291	// cannot store: it becomes U+FFFD, so the record never fails on it.
292	func insertLLMCall(ctx context.Context, q Query, campaignID string, a llm.Attempt) error {
293		var issues any
294		if len(a.Issues) > 0 {
295			clean := make([]map[string]any, len(a.Issues))
296			for i, is := range a.Issues {
297				m := map[string]any{"path": noNUL(is.Path), "code": is.Code}
298				if len(is.Params) > 0 {
299					m["params"] = scrubNUL(is.Params)
300				}
301				clean[i] = m
302			}
303			issues = clean
304		}
305		a.RawOutput, a.ServedModel, a.StopReason = noNUL(a.RawOutput), noNUL(a.ServedModel), noNUL(a.StopReason)
306		a.RefusalCategory, a.ErrorCode = noNUL(a.RefusalCategory), noNUL(a.ErrorCode)
307		var id string
308		err := q.QueryRow(ctx, `INSERT INTO llm_calls (id, campaign_id, step, run_id, attempt, kind, provider, prompt_version,
309				model, served_model, fallback_used, effort, stream, latency_ms, http_status, input_tokens, output_tokens,
310				stop_reason, refusal_category, outcome, error_code, validation_errors, raw_output)
311			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23)
312			RETURNING id::text`,
313			a.ID, campaignID, a.Step, a.RunID, a.Number, a.Kind, a.Provider, a.PromptVersion,
314			a.Model, nullable(a.ServedModel), a.FallbackUsed, a.Effort, a.Stream, a.Latency.Milliseconds(),
315			nullableInt(a.HTTPStatus), nullableInt(int(a.InputTokens)), nullableInt(int(a.OutputTokens)),
316			nullable(a.StopReason), nullable(a.RefusalCategory), a.Outcome, nullable(a.ErrorCode), issues,
317			nullable(a.RawOutput)).Scan(&id)
318		if err != nil {
319			return fmt.Errorf("insert llm call: %w", err)
320		}
321		return nil
322	}
323	
324	func noNUL(s string) string { return strings.ReplaceAll(s, "\x00", "\uFFFD") }
325	
326	// scrubNUL applies noNUL to every string inside a decoded JSON value.
327	func scrubNUL(v any) any {
328		switch t := v.(type) {
329		case string:
330			return noNUL(t)
331		case []string:
332			out := make([]string, len(t))
333			for i, s := range t {
334				out[i] = noNUL(s)
335			}
336			return out
337		case []any:
338			out := make([]any, len(t))
339			for i, x := range t {
340				out[i] = scrubNUL(x)
341			}
342			return out
343		case map[string]any:
344			out := make(map[string]any, len(t))
345			for k, x := range t {
346				out[noNUL(k)] = scrubNUL(x)
347			}
348			return out
349		default:
350			return v
351		}
352	}
353	
354	func nullable(s string) *string {
355		if s == "" {
356			return nil
357		}
358		return &s
359	}
360	
361	func nullableInt(n int) *int {
362		if n == 0 {
363			return nil
364		}
365		return &n
366	}
367	
368	// Summary is one row of the campaign list.
369	type Summary struct {
370		ID        string    `json:"id"`
371		Brief     string    `json:"brief_excerpt"`
372		Status    Status    `json:"status"`
373		Channels  []string  `json:"channels"`
374		Version   int       `json:"version"`
375		CreatedAt time.Time `json:"created_at"`
376		UpdatedAt time.Time `json:"updated_at"`
377	}
378	
379	func list(ctx context.Context, q Query, limit int, after *cursor) ([]Summary, error) {
380		args := []any{limit}
381		where := ""
382		if after != nil {
383			args = append(args, after.CreatedAt, after.ID)
384			where = "WHERE (created_at, id) < ($2, $3)"
385		}
386		rows, err := q.Query(ctx, `SELECT id::text, brief, status, channels, version, created_at, updated_at
387			FROM campaigns `+where+` ORDER BY created_at DESC, id DESC LIMIT $1`, args...)
388		if err != nil {
389			return nil, fmt.Errorf("list campaigns: %w", err)
390		}
391		return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Summary, error) {
392			var (
393				s      Summary
394				status string
395			)
396			err := row.Scan(&s.ID, &s.Brief, &status, &s.Channels, &s.Version, &s.CreatedAt, &s.UpdatedAt)
397			s.Status = Status(status)
398			return s, err
399		})
400	}
401	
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
16		Sending               Status = "sending"
17		Completed             Status = "completed"
18		CompletedWithFailures Status = "completed_with_failures"
19	)
20	
21	// Action is a transition trigger.
22	type Action string
23	
24	// Actions. An edit covers brief, channel set, segment and content changes,
25	// including LLM generations; on an approved campaign it drops the approval.
26	const (
27		Edit           Action = "edit"
28		Approve        Action = "approve"
29		Send           Action = "send"
30		FinalizeOK     Action = "finalize_ok"
31		FinalizeFailed Action = "finalize_failed"
32	)
33	
34	type transition struct {
35		from []Status
36		to   Status
37	}
38	
39	// transitions is the single transition table (architecture §5). Every status
40	// write uses it: the CAS condition is "status IN from", the new value is to.
41	var transitions = map[Action]transition{
42		Edit:           {from: []Status{Draft, Approved}, to: Draft},
43		Approve:        {from: []Status{Draft}, to: Approved},
44		Send:           {from: []Status{Approved}, to: Sending},
45		FinalizeOK:     {from: []Status{Sending}, to: Completed},
46		FinalizeFailed: {from: []Status{Sending}, to: CompletedWithFailures},
47	}
48	
49	// Statuses lists every status.
50	var Statuses = []Status{Draft, Approved, Sending, Completed, CompletedWithFailures}
51	
52	// Actions lists every action.
53	var Actions = []Action{Edit, Approve, Send, FinalizeOK, FinalizeFailed}
54	
55	// Allowed reports whether action a is allowed in status s.
56	func Allowed(s Status, a Action) bool {
57		t, ok := transitions[a]
58		return ok && slices.Contains(t.from, s)
59	}
60	
61	// Target returns the status after action a.
62	func Target(a Action) Status { return transitions[a].to }
63	
64	// fromStates returns the CAS condition values of a.
65	func fromStates(a Action) []string {
66		t := transitions[a]
67		out := make([]string, len(t.from))
68		for i, s := range t.from {
69			out[i] = string(s)
70		}
71		return out
72	}
73	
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
11		"time"
12	
13		"github.com/jackc/pgx/v5"
14	
15		"scc/internal/apperr"
16		"scc/internal/content"
17		"scc/internal/dispatch"
18		"scc/internal/ids"
19		"scc/internal/jsonx"
20		"scc/internal/segment"
21		"scc/internal/textx"
22	)
23	
24	// ApproveInput is the body of POST /api/campaigns/{id}/approve: the ids of
25	// the warnings the person accepts and, when there are warnings, the reason
26	// (R12c, R13g).
27	type ApproveInput struct {
28		Acks []string `json:"acks"`
29		Note string   `json:"note"`
30	}
31	
32	// Readiness tells whether the campaign can be approved now (R13a, D8): what
33	// blocks it and which soft warnings approval must accept. It is measured in
34	// the audience of the moment.
35	type Readiness struct {
36		Ready    bool           `json:"ready"`
37		Blockers []Blocker      `json:"blockers"`
38		Warnings []ReadyWarning `json:"warnings"`
39	}
40	
41	// Blocker is a hard reason approval is refused, with the error it gives.
42	type Blocker struct {
43		Code   string         `json:"code"`
44		Params map[string]any `json:"params,omitempty"`
45		Errors []BlockerField `json:"errors,omitempty"`
46	}
47	
48	// BlockerField is one field error of a blocker (CONTENT_INVALID).
49	type BlockerField struct {
50		Path   string         `json:"path"`
51		Code   string         `json:"code"`
52		Params map[string]any `json:"params,omitempty"`
53	}
54	
55	// ReadyWarning is a soft finding of the audience or the content that
56	// approval must accept by its id.
57	type ReadyWarning struct {
58		ID     string         `json:"id"`
59		Source string         `json:"source"`
60		Code   string         `json:"code"`
61		Params map[string]any `json:"params,omitempty"`
62	}
63	
64	// Approval is the approval record (R13e): who, when, what was locked and
65	// which warnings were accepted with which reason.
66	type Approval struct {
67		ApprovedAt       time.Time      `json:"approved_at"`
68		ApprovedBy       string         `json:"approved_by"`
69		Channels         []string       `json:"channels"`
70		SMSFooter        string         `json:"sms_footer"`
71		AcceptedWarnings []ReadyWarning `json:"accepted_warnings"`
72		Note             *string        `json:"note"`
73	}
74	
75	// SendResult is the answer of POST /send: the campaign's new status and the
76	// frozen audience per approved channel, the messages the worker queues.
77	// It stays small: the send must answer quickly (R14a); the page reads the
78	// campaign afterwards.
79	type SendResult struct {
80		ID            string         `json:"id"`
81		Status        Status         `json:"status"`
82		Version       int            `json:"version"`
83		SendStartedAt time.Time      `json:"send_started_at"`
84		Queued        map[string]int `json:"queued"`
85	}
86	
87	// Actor is the fixed approver of the MVP (Y1, D10).
88	const Actor = "demo-operator"
89	
90	// MaxApprovalNote is the longest reason in code points after NFC (R13g).
91	const MaxApprovalNote = 500
92	
93	// channelOfField is the channel a content field goes out on.
94	var channelOfField = map[string]string{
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
175			return Detail{}, notFound()
176		}
177		// The schema counted the reason as sent; NFC can make it longer (Y4).
178		note := textx.TrimSpace(textx.NFC(in.Note))
179		if n := textx.Len(note); n > MaxApprovalNote {
180			return Detail{}, apperr.New(apperr.ValidationFailed, "the request body is invalid").WithFields([]apperr.Field{
181				{Path: "/note", Code: jsonx.CodeOutOfRange, Params: map[string]any{"max": MaxApprovalNote, "length": n}}})
182		}
183		if err := diagnose(ctx, tx, id, version, Approve); err != nil {
184			return Detail{}, err
185		}
186		d, err := s.detail(ctx, tx, id)
187		if err != nil {
188			return Detail{}, err
189		}
190		r := d.Readiness
191		if r == nil {
192			return Detail{}, fmt.Errorf("approve: no readiness for status %s", d.Status)
193		}
194		if !r.Ready {
195			return Detail{}, r.Blockers[0].err()
196		}
197		missing := []string{}
198		for _, w := range r.Warnings {
199			if !slices.Contains(in.Acks, w.ID) {
200				missing = append(missing, w.ID)
201			}
202		}
203		if len(missing) > 0 {
204			return Detail{}, apperr.New(apperr.WarningsNotAccepted, "every warning must be accepted").With("missing", missing)
205		}
206		if len(r.Warnings) > 0 && note == "" {
207			return Detail{}, apperr.New(apperr.ApprovalNoteRequired, "accepting warnings needs a reason")
208		}
209		var notePtr *string
210		if note != "" {
211			notePtr = &note
212		}
213		accepted, err := json.Marshal(r.Warnings)
214		if err != nil {
215			return Detail{}, err
216		}
217		digest, err := approvalDigest(d, s.messages.SMSFooter)
218		if err != nil {
219			return Detail{}, err
220		}
221		var got string
222		err = tx.QueryRow(ctx, `UPDATE campaigns SET status = $3, approved_version = version,
223			approved_segment_version_id = segment_version_id, approved_content_version_id = content_version_id,
224			approved_channels = channels, approved_sms_footer = $4, approved_digest = $5, accepted_warnings = $6::jsonb,
225			approved_by = $7, approved_at = clock.app_now(), approval_note = $8, updated_at = clock.app_now()
226			WHERE id = $1 AND version = $2 AND status = ANY($9::text[])
227			  AND (gen_lease_until IS NULL OR gen_lease_until <= clock.app_now())
228			  AND segment_version_id = $10 AND content_version_id = $11
229			RETURNING id::text`,
230			id, version, string(Target(Approve)), s.messages.SMSFooter, digest, accepted,
231			Actor, notePtr, fromStates(Approve), d.Segment.ID, d.Content.ID).Scan(&got)
232		if errors.Is(err, pgx.ErrNoRows) {
233			if err := diagnose(ctx, tx, id, version, Approve); err != nil {
234				return Detail{}, err
235			}
236			return Detail{}, apperr.New(apperr.GenerationInProgress, blockerMessages[apperr.GenerationInProgress])
237		}
238		if err != nil {
239			return Detail{}, fmt.Errorf("approve campaign: %w", err)
240		}
241		return s.detail(ctx, tx, id)
242	}
243	
244	// approvalDigest is the SHA-256 of what approval locks (architecture §4.2):
245	// brief, channels, link, SMS footer, the audience and content versions and
246	// the content's own digest.
247	func approvalDigest(d Detail, footer string) (string, error) {
248		b, err := json.Marshal(struct {
249			Brief            string   `json:"brief"`
250			Channels         []string `json:"channels"`
251			CTAURL           *string  `json:"cta_url"`
252			SMSFooter        string   `json:"sms_footer"`
253			SegmentVersionID string   `json:"segment_version_id"`
254			ContentVersionID string   `json:"content_version_id"`
255			ContentDigest    string   `json:"content_digest"`
256		}{d.Brief, d.Channels, d.CTAURL, textx.NFC(footer), d.Segment.ID, d.Content.ID, content.Digest(d.Content.Content)})
257		if err != nil {
258			return "", err
259		}
260		sum := sha256.Sum256(b)
261		return hex.EncodeToString(sum[:]), nil
262	}
263	
264	// Send starts an approved campaign in one transaction (D13, D24): approved
265	// → sending at the version the person saw, and per approved channel the
266	// audience of that moment frozen as a list (Y5): the reachable people, one
267	// per address. Nobody reachable rolls it back (R4e). The worker creates the
268	// messages from the lists afterwards (Expand), so the answer stays small
269	// whatever the audience (R14a).
270	func (s *Service) Send(ctx context.Context, tx pgx.Tx, id string, version int) (SendResult, error) {
271		if !ids.Valid(id) {
272			return SendResult{}, notFound()
273		}
274		var (
275			segID    string
276			channels []string
277			asOf     time.Time
278		)
279		err := tx.QueryRow(ctx, `UPDATE campaigns SET status = $3, send_started_at = clock.app_now(), updated_at = clock.app_now()
280			WHERE id = $1 AND version = $2 AND status = ANY($4::text[])
281			  AND (gen_lease_until IS NULL OR gen_lease_until <= clock.app_now())
282			RETURNING approved_segment_version_id::text, approved_channels, send_started_at`,
283			id, version, string(Target(Send)), fromStates(Send)).Scan(&segID, &channels, &asOf)
284		if errors.Is(err, pgx.ErrNoRows) {
285			if err := diagnose(ctx, tx, id, version, Send); err != nil {
286				return SendResult{}, err
287			}
288			return SendResult{}, apperr.New(apperr.GenerationInProgress, blockerMessages[apperr.GenerationInProgress])
289		}
290		if err != nil {
291			return SendResult{}, fmt.Errorf("start sending: %w", err)
292		}
293		seg, err := getSegmentVersion(ctx, tx, segID)
294		if err != nil {
295			return SendResult{}, err
296		}
297		res := SendResult{ID: id, Status: Target(Send), Version: version, SendStartedAt: asOf, Queued: map[string]int{}}
298		total := 0
299		for _, ch := range segment.Channels {
300			if !slices.Contains(channels, ch.Name) {
301				continue
302			}
303			n, err := dispatch.Freeze(ctx, tx, id, ch, seg.Rule, asOf)
304			if err != nil {
305				return SendResult{}, err
306			}
307			res.Queued[ch.Name] = n
308			total += n
309		}
310		if total == 0 {
311			return SendResult{}, apperr.New(apperr.AudienceEmpty, blockerMessages[apperr.AudienceEmpty])
312		}
313		return res, nil
314	}
315	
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
26	func Expand(ctx context.Context, db Beginner) ([]string, error) {
27		var (
28			done   []string
29			failed []string
30			errs   []error
31		)
32		for {
33			id, err := expandOne(ctx, db, failed)
34			if err != nil && id == "" {
35				return done, errors.Join(append(errs, err)...)
36			}
37			if err != nil {
38				failed = append(failed, id)
39				errs = append(errs, fmt.Errorf("expand campaign %s: %w", id, err))
40				continue
41			}
42			if id == "" {
43				return done, errors.Join(errs...)
44			}
45			done = append(done, id)
46		}
47	}
48	
49	// expandOne expands the oldest campaign that no other worker holds and that
50	// did not fail in this pass. It returns "" when none is left; with an error
51	// it returns the campaign it failed on, or "" when it could not pick one.
52	func expandOne(ctx context.Context, db Beginner, skip []string) (string, error) {
53		tx, err := db.Begin(ctx)
54		if err != nil {
55			return "", fmt.Errorf("expand: %w", err)
56		}
57		defer func() {
58			// The rollback runs even when the worker is stopping, but not for
59			// longer than the drain allows (R35a).
60			rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
61			defer cancel()
62			_ = tx.Rollback(rctx)
63		}()
64		if skip == nil {
65			skip = []string{}
66		}
67		var (
68			id, contentID string
69			channels      []string
70			now           time.Time
71		)
72		err = tx.QueryRow(ctx, `SELECT id::text, approved_content_version_id::text, approved_channels, clock.app_now()
73			FROM campaigns WHERE status = $1 AND expanded_at IS NULL AND id <> ALL($2::uuid[])
74			ORDER BY send_started_at, id LIMIT 1 FOR UPDATE SKIP LOCKED`, string(Sending), skip).
75			Scan(&id, &contentID, &channels, &now)
76		if errors.Is(err, pgx.ErrNoRows) {
77			return "", nil
78		}
79		if err != nil {
80			return "", fmt.Errorf("expand: %w", err)
81		}
82		for _, ch := range channels {
83			if _, err := dispatch.Enqueue(ctx, tx, id, contentID, ch, now); err != nil {
84				return id, err
85			}
86		}
87		if _, err := tx.Exec(ctx, `UPDATE campaigns SET expanded_at = clock.app_now(), updated_at = clock.app_now()
88			WHERE id = $1 AND expanded_at IS NULL`, id); err != nil {
89			return id, err
90		}
91		if err := tx.Commit(ctx); err != nil {
92			return id, err
93		}
94		return id, nil
95	}
96	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/finalize.go"
}
```

#### Araç sonucu

```
1	package campaign
2	
3	import (
4		"context"
5		"fmt"
6	
7		"github.com/jackc/pgx/v5"
8	)
9	
10	// Finalize completes the sending campaigns that have no unfinished message
11	// (D8, R20e): completed_with_failures when a message failed, completed
12	// otherwise; skipped messages are not failures. It is a CAS on the status:
13	// concurrent finalizers on every worker make one transition, and a message
14	// that is still moving only defers completion to the next pass.
15	func Finalize(ctx context.Context, db interface {
16		Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
17	}) ([]string, error) {
18		var done []string
19		for _, a := range []Action{FinalizeFailed, FinalizeOK} {
20			failed := "EXISTS"
21			if a == FinalizeOK {
22				failed = "NOT EXISTS"
23			}
24			rows, err := db.Query(ctx, `UPDATE campaigns c SET status = $1, completed_at = clock.app_now(), updated_at = clock.app_now()
25				WHERE c.status = ANY($2::text[]) AND c.expanded_at IS NOT NULL
26				  AND NOT EXISTS (SELECT 1 FROM messages m WHERE m.campaign_id = c.id AND m.status IN ('pending', 'retry', 'in_flight'))
27				  AND `+failed+` (SELECT 1 FROM messages m WHERE m.campaign_id = c.id AND m.status = 'failed')
28				RETURNING c.id::text`, string(Target(a)), fromStates(a))
29			if err != nil {
30				return done, fmt.Errorf("finalize: %w", err)
31			}
32			ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
33			if err != nil {
34				return done, fmt.Errorf("finalize: %w", err)
35			}
36			done = append(done, ids...)
37		}
38		return done, nil
39	}
40	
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
48	// (Prepare, R6c). It returns the number of messages created.
49	func Enqueue(ctx context.Context, tx pgx.Tx, campaignID, contentVersionID, channel string, at time.Time) (int, error) {
50		tag, err := tx.Exec(ctx, `INSERT INTO messages
51			(id, campaign_id, user_id, channel, address_norm, content_version_id, vars, status, next_attempt_at,
52			 created_at, updated_at)
53			SELECT message_id($1::uuid, $2::text, a.id), $1::uuid, a.id, $2::text, a.address, $3::uuid,
54			       jsonb_build_object('first_name', u.first_name, 'last_name', u.last_name, 'city', coalesce(ct.display, '')),
55			       $4, $5::timestamptz, $5::timestamptz, $5::timestamptz
56			FROM send_audiences s
57			CROSS JOIN LATERAL unnest(s.user_ids, s.addresses) AS a(id, address)
58			JOIN users u ON u.id = a.id
59			LEFT JOIN cities ct ON ct.code = u.city_code
60			WHERE s.campaign_id = $1::uuid AND s.channel = $2::text
61			ON CONFLICT DO NOTHING`, campaignID, channel, contentVersionID, string(Pending), at)
62		if err != nil {
63			return 0, fmt.Errorf("queue %s messages: %w", channel, err)
64		}
65		return int(tag.RowsAffected()), nil
66	}
67	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/dispatch/state.go"
}
```

#### Araç sonucu

```
1	package dispatch
2	
3	import "strings"
4	
5	// Status is a message status (D8, D12).
6	type Status string
7	
8	// Message statuses.
9	const (
10		Pending  Status = "pending"
11		InFlight Status = "in_flight"
12		Retry    Status = "retry"
13		Sent     Status = "sent"
14		Failed   Status = "failed"
15		Skipped  Status = "skipped"
16	)
17	
18	// Action is a message transition (D8).
19	type Action string
20	
21	// Message actions.
22	const (
23		ActLease        Action = "lease"         // pending | retry → in_flight
24		ActRelet        Action = "relet"         // in_flight (lease expired) → in_flight, crash_count + 1
25		ActReleaseNew   Action = "release_new"   // in_flight → pending (clean release, no attempt yet)
26		ActReleaseRetry Action = "release_retry" // in_flight → retry (clean release after attempts)
27		ActSkip         Action = "skip"          // in_flight → skipped (consent or contact gone)
28		ActFail         Action = "fail"          // in_flight → failed
29		ActReschedule   Action = "reschedule"    // in_flight → retry (transient result)
30		ActDeliver      Action = "deliver"       // in_flight → sent (provider acceptance)
31	)
32	
33	type transition struct {
34		from []Status
35		to   Status
36	}
37	
38	// transitions is the message state machine in one place (R34a, D8). Every
39	// write of this package is one conditional UPDATE matching a row of it.
40	var transitions = map[Action]transition{
41		ActLease:        {[]Status{Pending, Retry}, InFlight},
42		ActRelet:        {[]Status{InFlight}, InFlight},
43		ActReleaseNew:   {[]Status{InFlight}, Pending},
44		ActReleaseRetry: {[]Status{InFlight}, Retry},
45		ActSkip:         {[]Status{InFlight}, Skipped},
46		ActFail:         {[]Status{InFlight}, Failed},
47		ActReschedule:   {[]Status{InFlight}, Retry},
48		ActDeliver:      {[]Status{InFlight}, Sent},
49	}
50	
51	// Allowed reports whether a message in status s may take action a.
52	func Allowed(s Status, a Action) bool {
53		t, ok := transitions[a]
54		if !ok {
55			return false
56		}
57		for _, f := range t.from {
58			if f == s {
59				return true
60			}
61		}
62		return false
63	}
64	
65	// Target is the status an action leads to.
66	func Target(a Action) Status { return transitions[a].to }
67	
68	// sources is an action's source statuses, as a SQL parameter.
69	func sources(a Action) []string {
70		from := transitions[a].from
71		out := make([]string, len(from))
72		for i, s := range from {
73			out[i] = string(s)
74		}
75		return out
76	}
77	
78	// literal is a list of statuses as SQL literals, for the lease statement
79	// whose partial index needs constants. The statuses come from the table
80	// above, never from input.
81	func literal(lists ...[]string) string {
82		var q []string
83		for _, l := range lists {
84			for _, s := range l {
85				q = append(q, "'"+s+"'")
86			}
87		}
88		return strings.Join(q, ", ")
89	}
90	
91	// resultAction is the action that writes a result status.
92	var resultAction = map[Status]Action{Sent: ActDeliver, Retry: ActReschedule, Failed: ActFail, Skipped: ActSkip}
93	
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
30		SinceFirst       *time.Duration // since the first attempt; nil before any
31		LeaseLeft        time.Duration
32		Rendered         []byte // nil until rendered once
33	}
34	
35	// leaseSQL takes due messages: the sources of lease and of relet, written as
36	// literals from the transition table so the partial due index applies.
37	var leaseSQL = `WITH due AS (
38			SELECT id FROM messages
39			WHERE channel = $1 AND status IN (` + literal(sources(ActLease), sources(ActRelet)) + `) AND next_attempt_at <= clock.app_now()
40			ORDER BY next_attempt_at, id
41			LIMIT $2
42			FOR UPDATE SKIP LOCKED)
43		UPDATE messages m SET status = $5, lease_token = $3::uuid,
44			crash_count = CASE WHEN m.status = ANY($6::text[]) THEN least(m.crash_count + 1, 5) ELSE m.crash_count END,
45			next_attempt_at = clock.app_now() + $4::bigint * interval '1 microsecond', updated_at = clock.app_now()
46		FROM due WHERE m.id = due.id
47		RETURNING m.id::text, m.campaign_id::text, m.user_id, m.channel, m.address_norm, m.content_version_id::text,
48			m.attempts, m.crash_count, m.ambiguous OR m.crash_count > 0,
49			extract(epoch FROM clock.app_now() - m.first_attempt_at)::float8,
50			extract(epoch FROM m.next_attempt_at - clock.app_now())::float8, m.rendered`
51	
52	// Lease takes up to n due messages of a channel, oldest first, under token
53	// for lease, in one statement committed before any send (D1): pending and
54	// retry messages, and in-flight ones whose lease expired (relet, crash_count
55	// + 1, capped at 5 so the CHECK never stops a channel, S38).
56	func Lease(ctx context.Context, db DB, channel string, n int, token string, lease time.Duration) ([]Leased, error) {
57		rows, err := db.Query(ctx, leaseSQL, channel, n, token, lease.Microseconds(), string(Target(ActLease)), sources(ActRelet))
58		if err != nil {
59			return nil, fmt.Errorf("lease: %w", err)
60		}
61		return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Leased, error) {
62			var (
63				m     Leased
64				since *float64
65				left  float64
66			)
67			err := row.Scan(&m.ID, &m.CampaignID, &m.UserID, &m.Channel, &m.Address, &m.ContentVersionID,
68				&m.Attempts, &m.CrashCount, &m.Ambiguous, &since, &left, &m.Rendered)
69			if since != nil {
70				d := seconds(*since)
71				m.SinceFirst = &d
72			}
73			m.LeaseLeft = seconds(left)
74			return m, err
75		})
76	}
77	
78	// Release gives leased messages back without counting anything (D1, S20):
79	// pending when no attempt was made, retry otherwise, due now.
80	func Release(ctx context.Context, db DB, token string, ids []string) error {
81		if len(ids) == 0 {
82			return nil
83		}
84		_, err := db.Exec(ctx, `UPDATE messages
85			SET status = CASE WHEN attempts = 0 THEN $3 ELSE $4 END, lease_token = NULL,
86			    next_attempt_at = clock.app_now(), updated_at = clock.app_now()
87			WHERE id = ANY($1::uuid[]) AND lease_token = $2::uuid AND status = ANY($5::text[])`,
88			ids, token, string(Target(ActReleaseNew)), string(Target(ActReleaseRetry)), sources(ActReleaseNew))
89		if err != nil {
90			return fmt.Errorf("release: %w", err)
91		}
92		return nil
93	}
94	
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
7		"errors"
8		"fmt"
9	
10		"github.com/jackc/pgx/v5"
11	
12		"scc/internal/content"
13		"scc/internal/segment"
14	)
15	
16	// RenderConfig is what rendering needs beyond the approved content.
17	type RenderConfig struct {
18		PublicBaseURL  string
19		UnsubscribeKey string
20	}
21	
22	// Ready is a prepared message: the exact request body it is sent with.
23	type Ready struct {
24		Leased
25		Payload []byte
26	}
27	
28	// Settle is a leased message that is not sent again; the provider's record
29	// of its key decides how it ends (D4): it crashed too often (S38), or its
30	// recipient withdrew after an attempt the provider may have accepted. Skip
31	// is the skip reason for when the provider has no record of it.
32	type Settle struct {
33		Leased
34		Skip string
35	}
36	
37	// Prepare re-checks consent and contact (R6c, S36), renders what is not
38	// rendered yet from the approved content, the values of the send and the
39	// frozen footer (R13d, Y4) and stores it once (D3, S21), then builds the
40	// request bodies. Messages that crashed too often are returned apart: they
41	// are not sent again (S38). Skips, render failures and renders are written
42	// under the lease token.
43	func Prepare(ctx context.Context, db DB, token string, batch []Leased, rc RenderConfig) (ready []Ready, settle []Settle, err error) {
44		var check []Leased
45		for _, m := range batch {
46			if m.CrashCount >= 5 {
47				settle = append(settle, Settle{Leased: m})
48				continue
49			}
50			check = append(check, m)
51		}
52		if len(check) == 0 {
53			return nil, settle, nil
54		}
55		ids := make([]string, len(check))
56		for i, m := range check {
57			ids[i] = m.ID
58		}
59		sms, email := segment.Channels[0], segment.Channels[1]
60		rows, err := db.Query(ctx, `SELECT m.id::text,
61			CASE m.channel WHEN 'sms' THEN `+sms.Consent+` IS TRUE ELSE `+email.Consent+` IS TRUE END,
62			CASE m.channel WHEN 'sms' THEN `+sms.Address+` ELSE `+email.Address+` END,
63			m.vars, cv.sms_text, cv.email_subject, cv.email_body, c.approved_sms_footer, c.cta_url
64			FROM messages m JOIN users u ON u.id = m.user_id JOIN campaigns c ON c.id = m.campaign_id
65			JOIN content_versions cv ON cv.id = m.content_version_id
66			WHERE m.id = ANY($1::uuid[]) AND m.lease_token = $2::uuid AND m.status = 'in_flight'`, ids, token)
67		if err != nil {
68			return nil, nil, fmt.Errorf("prepare: %w", err)
69		}
70		type info struct {
71			consent bool
72			address *string
73			vars    map[string]string
74			tpl     content.Content
75			footer  *string
76			cta     *string
77		}
78		infos := map[string]info{}
79		for rows.Next() {
80			var (
81				id string
82				i  info
83			)
84			if err := rows.Scan(&id, &i.consent, &i.address, &i.vars, &i.tpl.SMSText, &i.tpl.EmailSubject, &i.tpl.EmailBody,
85				&i.footer, &i.cta); err != nil {
86				rows.Close()
87				return nil, nil, fmt.Errorf("prepare: %w", err)
88			}
89			infos[id] = i
90		}
91		rows.Close()
92		if err := rows.Err(); err != nil {
93			return nil, nil, fmt.Errorf("prepare: %w", err)
94		}
95	
96		var (
97			skipIDs, skipReasons []string
98			limitIDs             []string
99			renderIDs            []string
100			renders              [][]byte
101		)
102		for _, m := range check {
103			i, ok := infos[m.ID]
104			if !ok {
105				continue // the lease was lost meanwhile
106			}
107			skip := ""
108			switch {
109			case !i.consent:
110				skip = "no_consent"
111			case i.address == nil || *i.address != m.Address:
112				skip = "invalid_contact"
113			}
114			if skip != "" {
115				// Not sent again either way. After an attempt the provider may
116				// have accepted, its record decides between sent and skipped
117				// (D4): the dashboard must not say skipped for a message that
118				// went out.
119				if m.Ambiguous {
120					settle = append(settle, Settle{Leased: m, Skip: skip})
121				} else {
122					skipIDs, skipReasons = append(skipIDs, m.ID), append(skipReasons, skip)
123				}
124				continue
125			}
126			rendered := m.Rendered
127			if rendered == nil {
128				footer := ""
129				if i.footer != nil {
130					footer = *i.footer
131				}
132				unsubscribe := ""
133				if m.Channel == "email" {
134					unsubscribe = content.UnsubscribeURL(rc.PublicBaseURL, rc.UnsubscribeKey, m.ID)
135				}
136				r, err := content.Message(m.Channel, i.tpl, i.vars, footer, i.cta, unsubscribe)
137				if errors.Is(err, content.ErrRenderLimit) {
138					limitIDs = append(limitIDs, m.ID)
139					continue
140				}
141				if err != nil {
142					return nil, nil, err
143				}
144				if rendered, err = encode(r); err != nil {
145					return nil, nil, err
146				}
147				renderIDs, renders = append(renderIDs, m.ID), append(renders, rendered)
148			}
149			payload, err := body(m.Address, rendered)
150			if err != nil {
151				return nil, nil, err
152			}
153			ready = append(ready, Ready{Leased: m, Payload: payload})
154		}
155	
156		if len(skipIDs) > 0 {
157			if _, err := db.Exec(ctx, `UPDATE messages m SET status = $4, reason = v.reason, lease_token = NULL,
158				updated_at = clock.app_now()
159				FROM unnest($1::uuid[], $2::text[]) v(id, reason)
160				WHERE m.id = v.id AND m.lease_token = $3::uuid AND m.status = ANY($5::text[])`,
161				skipIDs, skipReasons, token, string(Target(ActSkip)), sources(ActSkip)); err != nil {
162				return nil, nil, fmt.Errorf("skip: %w", err)
163			}
164		}
165		if len(limitIDs) > 0 {
166			if _, err := db.Exec(ctx, `UPDATE messages SET status = $3, reason = 'render_limit', lease_token = NULL,
167				updated_at = clock.app_now()
168				WHERE id = ANY($1::uuid[]) AND lease_token = $2::uuid AND status = ANY($4::text[])`,
169				limitIDs, token, string(Target(ActFail)), sources(ActFail)); err != nil {
170				return nil, nil, fmt.Errorf("render limit: %w", err)
171			}
172		}
173		if len(renderIDs) > 0 {
174			stored, err := db.Query(ctx, `UPDATE messages m SET rendered = v.r, updated_at = clock.app_now()
175				FROM unnest($1::uuid[], $2::jsonb[]) v(id, r)
176				WHERE m.id = v.id AND m.lease_token = $3::uuid AND m.status = 'in_flight' AND m.rendered IS NULL
177				RETURNING m.id::text`, renderIDs, renders, token)
178			if err != nil {
179				return nil, nil, fmt.Errorf("store renders: %w", err)
180			}
181			kept, err := pgx.CollectRows(stored, pgx.RowTo[string])
182			if err != nil {
183				return nil, nil, fmt.Errorf("store renders: %w", err)
184			}
185			// Only what is stored goes out: a lost lease drops its render.
186			keep := map[string]bool{}
187			for _, id := range kept {
188				keep[id] = true
189			}
190			fresh := map[string]bool{}
191			for _, id := range renderIDs {
192				fresh[id] = true
193			}
194			out := ready[:0]
195			for _, r := range ready {
196				if !fresh[r.ID] || keep[r.ID] {
197					out = append(out, r)
198				}
199			}
200			ready = out
201		}
202		return ready, settle, nil
203	}
204	
205	// encode is the stored form of a rendered message (the rendered column).
206	func encode(r content.Rendered) ([]byte, error) {
207		var b bytes.Buffer
208		enc := json.NewEncoder(&b)
209		enc.SetEscapeHTML(false)
210		if err := enc.Encode(r); err != nil {
211			return nil, err
212		}
213		return bytes.TrimRight(b.Bytes(), "\n"), nil
214	}
215	
216	// body is the request body: the address and the rendered fields, always in
217	// the same order, so every attempt sends the same bytes (D3).
218	func body(to string, rendered []byte) ([]byte, error) {
219		var r content.Rendered
220		if err := json.Unmarshal(rendered, &r); err != nil {
221			return nil, fmt.Errorf("rendered message: %w", err)
222		}
223		var b bytes.Buffer
224		enc := json.NewEncoder(&b)
225		enc.SetEscapeHTML(false)
226		err := enc.Encode(struct {
227			To      string `json:"to"`
228			Text    string `json:"text,omitempty"`
229			Subject string `json:"subject,omitempty"`
230			Body    string `json:"body,omitempty"`
231		}{to, r.Text, r.Subject, r.Body})
232		if err != nil {
233			return nil, err
234		}
235		return bytes.TrimRight(b.Bytes(), "\n"), nil
236	}
237	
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
4		"context"
5		"log/slog"
6		"sync"
7		"sync/atomic"
8		"time"
9	
10		"github.com/jackc/pgx/v5/pgxpool"
11	
12		"scc/internal/ids"
13		"scc/internal/provider"
14	)
15	
16	// Config tunes the dispatcher; Go-side durations are shortened in tests.
17	type Config struct {
18		Rate            float64       // per channel per second (SEND_RATE_PER_SECOND)
19		Batch           int           // messages per lease
20		MaxOutstanding  int           // leased and not finished, per channel
21		Senders         int           // HTTP requests at once, per channel (D2: 64)
22		Lead            time.Duration // lease again when the last slot is this close
23		Poll            time.Duration // wait when nothing is due
24		LateTolerance   time.Duration // a send later than this takes a new slot
25		Lease           time.Duration
26		ProviderTimeout time.Duration
27		BackoffBase     time.Duration
28		BackoffCap      time.Duration
29		MaxAttempts     int
30		MaxWait         time.Duration // since the first attempt (K1)
31		Drain           time.Duration // SIGTERM budget (R35a)
32		Render          RenderConfig
33	}
34	
35	// DefaultConfig is the configuration of compose (D1, D2, D4).
36	func DefaultConfig() Config {
37		return Config{
38			Rate: 90, Batch: 64, MaxOutstanding: 128, Senders: 64, Lead: 250 * time.Millisecond, Poll: 250 * time.Millisecond,
39			LateTolerance: 5 * time.Millisecond, Lease: 30 * time.Second, ProviderTimeout: 5 * time.Second,
40			BackoffBase: 2 * time.Second, BackoffCap: 60 * time.Second, MaxAttempts: 6, MaxWait: 5 * time.Minute,
41			Drain: 10 * time.Second,
42		}
43	}
44	
45	// Deps are the dispatcher's dependencies: a small pool for leasing and slots,
46	// a larger one for result writes (D2).
47	type Deps struct {
48		Log      *slog.Logger
49		Control  *pgxpool.Pool
50		Results  *pgxpool.Pool
51		Provider *provider.Client
52		Config   Config
53	}
54	
55	// Dispatcher sends the queued messages of every channel.
56	type Dispatcher struct {
57		d Deps
58	}
59	
60	// New returns a dispatcher.
61	func New(d Deps) *Dispatcher {
62		if d.Config.Senders <= 0 {
63			d.Config.Senders = 64
64		}
65		return &Dispatcher{d: d}
66	}
67	
68	// Run sends until ctx ends, then drains (R35a): no new leases, the messages
69	// still waiting for a slot are released as they were, the requests in flight
70	// finish and write their results within the drain budget.
71	func (x *Dispatcher) Run(ctx context.Context) error {
72		var wg sync.WaitGroup
73		for _, ch := range []string{"sms", "email"} {
74			wg.Add(1)
75			go func() {
76				defer wg.Done()
77				x.channel(ctx, ch)
78			}()
79		}
80		wg.Wait()
81		return nil
82	}
83	
84	// channelRun is the state of one channel's loop.
85	type channelRun struct {
86		x           *Dispatcher
87		ch          string
88		interval    time.Duration
89		outstanding atomic.Int64
90		lastSlot    atomic.Int64 // unix nanoseconds of the latest reserved slot
91		senders     chan struct{}
92		wg          sync.WaitGroup
93	}
94	
95	func (x *Dispatcher) channel(ctx context.Context, ch string) {
96		cfg := x.d.Config
97		c := &channelRun{x: x, ch: ch, interval: Interval(cfg.Rate), senders: make(chan struct{}, cfg.Senders)}
98		for ctx.Err() == nil {
99			// Stay about one batch ahead of the slots: lease again when few
100			// messages are outstanding and the last slot is near (D2).
101			if c.outstanding.Load() > int64(cfg.MaxOutstanding-cfg.Batch) || time.Until(time.Unix(0, c.lastSlot.Load())) > cfg.Lead {
102				sleep(ctx, 5*time.Millisecond)
103				continue
104			}
105			if !c.round(ctx) {
106				sleep(ctx, cfg.Poll)
107			}
108		}
109		done := make(chan struct{})
110		go func() { c.wg.Wait(); close(done) }()
111		select {
112		case <-done:
113		case <-time.After(cfg.Drain):
114			x.d.Log.Warn("drain budget spent; leases will expire", "channel", ch)
115		}
116	}
117	
118	// round leases, prepares and schedules one batch; false when nothing was due.
119	func (c *channelRun) round(ctx context.Context) bool {
120		x, cfg := c.x, c.x.d.Config
121		token := ids.New()
122		leasedAt := time.Now()
123		// The lease statement runs to its end even when the worker is stopping:
124		// one canceled midway may still commit, and its messages would then
125		// wait for the lease to expire and count a crash (D1). Taken during a
126		// shutdown, they go back at once.
127		lctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
128		batch, err := Lease(lctx, x.d.Control, c.ch, batchFor(cfg, c.interval), token, cfg.Lease)
129		cancel()
130		if err != nil {
131			x.d.Log.Error("lease failed", "channel", c.ch, "error", err.Error())
132			return false
133		}
134		if len(batch) == 0 {
135			return false
136		}
137		if ctx.Err() != nil {
138			c.release(token, idsOf(batch))
139			return false
140		}
141		ready, settle, err := Prepare(ctx, x.d.Control, token, batch, cfg.Render)
142		if err != nil {
143			x.d.Log.Error("prepare failed", "channel", c.ch, "error", err.Error())
144			c.release(token, idsOf(batch))
145			return true
146		}
147		for _, s := range settle {
148			c.start()
149			go c.settle(ctx, token, s)
150		}
151		if len(ready) == 0 {
152			return true
153		}
154		slots, err := Reserve(ctx, x.d.Control, c.ch, len(ready), c.interval)
155		if err != nil {
156			x.d.Log.Error("reserve failed", "channel", c.ch, "error", err.Error())
157			ids := make([]string, len(ready))
158			for i, m := range ready {
159				ids[i] = m.ID
160			}
161			c.release(token, ids)
162			return true
163		}
164		base := time.Now()
165		for k, m := range ready {
166			deadline := base.Add(slots.Offset(k))
167			if !fits(deadline, cfg.ProviderTimeout, leasedAt.Add(m.LeaseLeft)) {
168				c.release(token, []string{m.ID})
169				continue
170			}
171			c.start()
172			go c.send(ctx, token, m, deadline, leasedAt)
173		}
174		c.lastSlot.Store(base.Add(slots.Offset(len(ready) - 1)).UnixNano())
175		return true
176	}
177	
178	func (c *channelRun) start() {
179		c.outstanding.Add(1)
180		c.wg.Add(1)
181	}
182	
183	func (c *channelRun) finish() {
184		c.outstanding.Add(-1)
185		c.wg.Done()
186	}
187	
188	// send waits for the message's slot, sends it and records the result. A
189	// send that would leave later than the tolerance takes a new slot, so no
190	// burst ever reaches the provider (D2). On shutdown a message still waiting
191	// is released as it was; one already sent finishes.
192	func (c *channelRun) send(ctx context.Context, token string, m Ready, deadline, leasedAt time.Time) {
193		defer c.finish()
194		x, cfg := c.x, c.x.d.Config
195		for tries := 0; ; tries++ {
196			// A new slot can fall after the lease too (S37).
197			if !fits(deadline, cfg.ProviderTimeout, leasedAt.Add(m.LeaseLeft)) {
198				c.release(token, []string{m.ID})
199				return
200			}
201			if !wait(ctx, time.Until(deadline)) {
202				c.release(token, []string{m.ID})
203				return
204			}
205			select {
206			case c.senders <- struct{}{}:
207			case <-ctx.Done():
208				c.release(token, []string{m.ID})
209				return
210			}
211			if time.Since(deadline) <= cfg.LateTolerance {
212				break
213			}
214			<-c.senders
215			if tries >= 3 {
216				c.release(token, []string{m.ID})
217				return
218			}
219			s, err := Reserve(ctx, x.d.Control, c.ch, 1, c.interval)
220			if err != nil {
221				c.release(token, []string{m.ID})
222				return
223			}
224			deadline = time.Now().Add(s.Offset(0))
225		}
226		// From here the attempt is real: it finishes and is recorded even if
227		// the worker is shutting down.
228		sctx := context.WithoutCancel(ctx)
229		start := time.Now()
230		res := x.d.Provider.Send(sctx, c.ch, m.ID, m.Payload)
231		<-c.senders
232		o := Classify(res)
233		since := time.Since(start)
234		sinceFirst := since
235		if m.SinceFirst != nil {
236			sinceFirst = *m.SinceFirst + time.Since(leasedAt)
237		}
238		st := State{ID: m.ID, Attempts: m.Attempts + 1, Ambiguous: m.Ambiguous, CrashCount: m.CrashCount, SinceFirst: sinceFirst}
239		step := Decide(st, o, cfg)
240		f := Finish{
241			ID: m.ID, Token: token, Attempted: true, Ambiguous: o.Class == ClassRetryAmbiguous,
242			Since: time.Since(start), Latency: res.Latency, HTTPStatus: o.HTTPStatus, ProviderCode: o.Code, LastError: o.Detail,
243		}
244		switch o.Class {
245		case ClassSent:
246			f.Outcome = "accepted"
247			if o.Replayed {
248				f.Outcome = "replayed"
249			}
250		case ClassRejected:
251			f.Outcome = "rejected"
252		case ClassPayloadMismatch:
253			f.Outcome = "payload_mismatch"
254		case ClassRetryAmbiguous:
255			f.Outcome = "ambiguous"
256		default:
257			f.Outcome = "retryable"
258		}
259		switch step.Kind {
260		case StepDone:
261			switch o.Class {
262			case ClassSent:
263				f.Status, f.ProviderID, f.LastError = Sent, o.ProviderID, ""
264			case ClassPayloadMismatch:
265				f.Status, f.Reason = Failed, "payload_mismatch"
266			default:
267				f.Status, f.Reason = Failed, "rejected"
268			}
269		case StepRetry:
270			f.Status, f.Delay = Retry, step.Delay
271		case StepGiveUp:
272			f.Status, f.Reason = Failed, "exhausted"
273		case StepResolve:
274			f.Status, f.Reason, f.ProviderID = Resolve(sctx, x.d.Provider, m.ID, "")
275		}
276		f.Since = time.Since(start)
277		c.write(sctx, f, leasedAt.Add(m.LeaseLeft))
278	}
279	
280	// settle ends a message without sending it again: it crashed too often
281	// (S38), or its recipient withdrew after an ambiguous attempt (D4). The
282	// provider's record of its key decides.
283	func (c *channelRun) settle(ctx context.Context, token string, s Settle) {
284		defer c.finish()
285		sctx := context.WithoutCancel(ctx)
286		status, reason, id := Resolve(sctx, c.x.d.Provider, s.ID, s.Skip)
287		why := "crashed too often"
288		if s.Skip != "" {
289			why = "withdrawn after an ambiguous attempt"
290		}
291		c.write(sctx, Finish{ID: s.ID, Token: token, Status: status, Reason: reason, ProviderID: id, Ambiguous: true,
292			LastError: why}, time.Now().Add(s.LeaseLeft))
293	}
294	
295	// fits reports whether a request leaving at slot can finish and have its
296	// result written while the lease lasts (S37); a slot that does not fit is
297	// given back for a later batch.
298	func fits(slot time.Time, timeout time.Duration, leaseEnd time.Time) bool {
299		return !slot.Add(timeout + time.Second).After(leaseEnd)
300	}
301	
302	// batchFor is the number of messages to lease at once: the configured batch,
303	// but never more than the slots one lease can use (S37, R15d). At a low rate
304	// a full batch would reserve slots it then has to give back.
305	func batchFor(cfg Config, interval time.Duration) int {
306		room := cfg.Lease - cfg.ProviderTimeout - time.Second - cfg.Lead
307		n := 1
308		if interval > 0 && room > 0 {
309			n = int(room / interval)
310		}
311		return max(1, min(cfg.Batch, n))
312	}
313	
314	// write applies a result, retrying a database failure until the lease ends
315	// (R35e); after that the lease expires and the message is taken again.
316	func (c *channelRun) write(ctx context.Context, f Finish, until time.Time) {
317		for {
318			ok, err := Apply(ctx, c.x.d.Results, f)
319			if err == nil {
320				if !ok {
321					c.x.d.Log.Warn("result dropped: the lease was lost", "message_id", f.ID)
322				}
323				return
324			}
325			if time.Now().After(until) {
326				c.x.d.Log.Error("result not written", "message_id", f.ID, "error", err.Error())
327				return
328			}
329			time.Sleep(100 * time.Millisecond)
330		}
331	}
332	
333	// release gives messages back with a short context of its own: it also runs
334	// while the worker shuts down.
335	func (c *channelRun) release(token string, ids []string) {
336		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
337		defer cancel()
338		if err := Release(ctx, c.x.d.Control, token, ids); err != nil {
339			c.x.d.Log.Error("release failed", "channel", c.ch, "error", err.Error())
340		}
341	}
342	
343	func idsOf(ms []Leased) []string {
344		out := make([]string, len(ms))
345		for i, m := range ms {
346			out[i] = m.ID
347		}
348		return out
349	}
350	
351	// wait sleeps for d; false when ctx ended first.
352	func wait(ctx context.Context, d time.Duration) bool {
353		if d <= 0 {
354			return ctx.Err() == nil
355		}
356		t := time.NewTimer(d)
357		defer t.Stop()
358		select {
359		case <-t.C:
360			return true
361		case <-ctx.Done():
362			return false
363		}
364	}
365	
366	func sleep(ctx context.Context, d time.Duration) { wait(ctx, d) }
367	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/dispatch/classify.go"
}
```

#### Araç sonucu

```
1	package dispatch
2	
3	import (
4		"hash/fnv"
5		"strconv"
6		"time"
7	
8		"scc/internal/provider"
9		"scc/internal/textx"
10	)
11	
12	// Class is the D4 class of a provider result.
13	type Class int
14	
15	// Classes of D4.
16	const (
17		ClassSent            Class = iota + 1 // 2xx with an id
18		ClassRetry                            // transient, never reached the provider or a clear refusal (5xx, 429, refused dial)
19		ClassRetryAmbiguous                   // transient and maybe accepted (timeout or reset after the request was written, 409)
20		ClassRejected                         // 400, 422: permanent
21		ClassPayloadMismatch                  // 422 payload_mismatch: our bug, never retried
22	)
23	
24	// Outcome is a classified provider result.
25	type Outcome struct {
26		Class      Class
27		RetryAfter time.Duration
28		ProviderID string
29		Replayed   bool
30		HTTPStatus int
31		Code       string
32		Detail     string // short error text for last_error
33	}
34	
35	// Classify sorts a provider result into a D4 class. A refused dial never
36	// reached the provider; a failure after the request was written, a 2xx
37	// without an id and a 409 (the same key is being processed, K2) may have
38	// been accepted; 5xx and 429 are transient; 400 and 422 are permanent, and a
39	// payload mismatch is our own bug.
40	func Classify(r provider.Result) Outcome {
41		o := Outcome{HTTPStatus: r.Status, Code: r.Code, RetryAfter: r.RetryAfter, ProviderID: r.ID, Replayed: r.Replayed}
42		switch {
43		case r.Status == 0:
44			o.Class = ClassRetry
45			if r.Written {
46				o.Class = ClassRetryAmbiguous
47			}
48			if r.Err != nil {
49				o.Detail = textx.Truncate(r.Err.Error(), 200)
50			}
51			return o
52		case r.Status >= 200 && r.Status < 300:
53			if r.ID != "" && r.Err == nil {
54				o.Class = ClassSent
55				return o
56			}
57			o.Class = ClassRetryAmbiguous
58		case r.Status == 409:
59			o.Class = ClassRetryAmbiguous
60		case r.Status == 429 || r.Status >= 500:
61			o.Class = ClassRetry
62		case r.Status == 422 && r.Code == "payload_mismatch":
63			o.Class = ClassPayloadMismatch
64		default:
65			o.Class = ClassRejected
66		}
67		o.Detail = textx.Truncate("HTTP "+strconv.Itoa(r.Status)+" "+r.Code, 200)
68		return o
69	}
70	
71	// StepKind is what happens after an attempt.
72	type StepKind int
73	
74	// Steps after an attempt.
75	const (
76		StepDone    StepKind = iota + 1 // sent or failed for good
77		StepRetry                       // try again after Delay
78		StepGiveUp                      // attempts or time ran out: failed(exhausted)
79		StepResolve                     // ran out with an ambiguous attempt: ask the provider (D4)
80	)
81	
82	// Step is the decision after an attempt.
83	type Step struct {
84		Kind  StepKind
85		Delay time.Duration
86	}
87	
88	// State is what a decision needs to know about the message after this
89	// attempt.
90	type State struct {
91		ID         string
92		Attempts   int           // including this attempt
93		Ambiguous  bool          // any earlier attempt was ambiguous
94		CrashCount int           // expired leases so far
95		SinceFirst time.Duration // from the first attempt to now
96	}
97	
98	// Backoff is the D4 delay before attempt n+1: base × 2^(n-1), capped, with a
99	// ±20 % jitter that depends only on the message and the attempt, so a
100	// repeated decision gives the same wait.
101	func Backoff(id string, attempt int, base, cap time.Duration) time.Duration {
102		d := base
103		for i := 1; i < attempt && d < cap; i++ {
104			d *= 2
105		}
106		d = min(d, cap)
107		h := fnv.New64a()
108		_, _ = h.Write([]byte(id))
109		_, _ = h.Write([]byte{0, byte(attempt)})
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

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/dispatch/resolve.go"
}
```

#### Araç sonucu

```
1	package dispatch
2	
3	import (
4		"context"
5	
6		"scc/internal/provider"
7	)
8	
9	// Resolve settles a message that is not sent again by asking the provider
10	// for its key (D4, S28): its attempts ran out after an ambiguous one, it
11	// crashed too often, or its recipient withdrew after an ambiguous attempt.
12	// Accepted means sent; no record means skipped(skip) for a withdrawal and
13	// failed(exhausted) otherwise; still processing, an error or a strange
14	// answer means failed(outcome_unknown).
15	func Resolve(ctx context.Context, p *provider.Client, key, skip string) (status Status, reason, providerID string) {
16		s := p.Status(ctx, key)
17		switch {
18		case s.Err == nil && s.State == "accepted":
19			return Sent, "", s.ID
20		case s.Err == nil && s.State == "not_found" && skip != "":
21			return Skipped, skip, ""
22		case s.Err == nil && s.State == "not_found":
23			return Failed, "exhausted", ""
24		}
25		return Failed, "outcome_unknown", ""
26	}
27	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/dispatch/results.go"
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
7	)
8	
9	// Finish is the result write of a leased message.
10	type Finish struct {
11		ID, Token    string
12		Status       Status // Sent, Retry, Failed or Skipped
13		Reason       string // failed or skipped reason
14		Attempted    bool   // closes an attempt made under this lease
15		Ambiguous    bool
16		ProviderID   string
17		Delay        time.Duration // retry delay
18		Since        time.Duration // from the request start to now: started_at
19		Latency      time.Duration
20		HTTPStatus   int
21		Outcome      string // send_attempts outcome
22		ProviderCode string
23		LastError    string
24	}
25	
26	func nullable(s string) *string {
27		if s == "" {
28			return nil
29		}
30		return &s
31	}
32	
33	// Apply writes a result in one statement guarded by the lease token (S15):
34	// the message's new status and, when an attempt was made, its record in
35	// send_attempts with the attempt number the message now has (R17d). A false
36	// result means the lease was lost: nothing was written (D1).
37	func Apply(ctx context.Context, db DB, f Finish) (bool, error) {
38		a, ok := resultAction[f.Status]
39		if !ok {
40			return false, fmt.Errorf("write result: %q is not a result status", f.Status)
41		}
42		var httpStatus *int
43		if f.HTTPStatus != 0 {
44			httpStatus = &f.HTTPStatus
45		}
46		reason := nullable(f.Reason)
47		if f.Status != Failed && f.Status != Skipped {
48			reason = nil
49		}
50		var n int
51		err := db.QueryRow(ctx, `WITH upd AS (
52			UPDATE messages SET status = $3, reason = $4, lease_token = NULL,
53				attempts = attempts + CASE WHEN $5 THEN 1 ELSE 0 END,
54				ambiguous = ambiguous OR $6,
55				provider_message_id = CASE WHEN $3 = 'sent' THEN $7 END,
56				sent_at = CASE WHEN $3 = 'sent' THEN clock.app_now() END,
57				next_attempt_at = CASE WHEN $3 = 'retry' THEN clock.app_now() + $8::bigint * interval '1 microsecond'
58				                       ELSE next_attempt_at END,
59				first_attempt_at = CASE WHEN $5 THEN coalesce(first_attempt_at, clock.app_now() - $9::bigint * interval '1 microsecond')
60				                        ELSE first_attempt_at END,
61				last_error = $10, updated_at = clock.app_now()
62			WHERE id = $1::uuid AND lease_token = $2::uuid AND status = ANY($15::text[])
63			RETURNING id, campaign_id, channel, attempts),
64		ins AS (
65			INSERT INTO send_attempts (message_id, attempt, campaign_id, channel, started_at, latency_ms, http_status,
66				outcome, provider_code)
67			SELECT id, attempts, campaign_id, channel, clock.app_now() - $9::bigint * interval '1 microsecond', $11, $12, $13, $14
68			FROM upd WHERE $5
69			RETURNING 1)
70		SELECT (SELECT count(*) FROM upd)::int`,
71			f.ID, f.Token, string(Target(a)), reason, f.Attempted, f.Ambiguous, nullable(f.ProviderID),
72			f.Delay.Microseconds(), f.Since.Microseconds(), nullable(f.LastError),
73			f.Latency.Milliseconds(), httpStatus, nullable(f.Outcome), nullable(f.ProviderCode), sources(a)).Scan(&n)
74		if err != nil {
75			return false, fmt.Errorf("write result: %w", err)
76		}
77		return n == 1, nil
78	}
79	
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
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/migrations/00005_send_attempts.sql"
}
```

#### Araç sonucu

```
1	-- +goose Up
2	-- Every provider request of the worker, written in the statement that records
3	-- the message's result (D24): the attempt history of a message (R17d), the
4	-- dashboard's request rate (R20a) and the cross-check with the provider log.
5	CREATE TABLE send_attempts (
6	    message_id    uuid NOT NULL REFERENCES messages (id),
7	    attempt       smallint NOT NULL CHECK (attempt BETWEEN 1 AND 6),
8	    campaign_id   uuid NOT NULL REFERENCES campaigns (id),
9	    channel       text NOT NULL CHECK (channel IN ('sms', 'email')),
10	    started_at    timestamptz NOT NULL,
11	    latency_ms    integer NOT NULL CHECK (latency_ms >= 0),
12	    http_status   smallint,
13	    outcome       text NOT NULL CHECK (outcome IN ('accepted', 'replayed', 'retryable', 'ambiguous',
14	                                                   'rejected', 'payload_mismatch')),
15	    provider_code text CHECK (char_length(provider_code) <= 40),
16	    created_at    timestamptz NOT NULL DEFAULT clock.app_now(),
17	    PRIMARY KEY (message_id, attempt)
18	);
19	CREATE INDEX send_attempts_campaign_idx ON send_attempts (campaign_id, started_at);
20	CREATE INDEX send_attempts_channel_idx ON send_attempts (channel, started_at);
21	
22	-- Append-only for the application, like the other records (D16).
23	GRANT SELECT, INSERT ON send_attempts TO scc_app;
24	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/migrations/00006_send_expansion.sql"
}
```

#### Araç sonucu

```
1	-- +goose Up
2	-- The send answers once the campaign is sending and its audience is counted;
3	-- the worker creates the messages afterwards (R14a, D24). expanded_at marks
4	-- the campaigns whose messages exist: the worker expands those without it,
5	-- and the finalizer completes only expanded campaigns. Campaigns already
6	-- sending or done had their messages created by the send itself.
7	ALTER TABLE campaigns ADD COLUMN expanded_at timestamptz;
8	UPDATE campaigns SET expanded_at = send_started_at
9	WHERE status IN ('sending', 'completed', 'completed_with_failures');
10	ALTER TABLE campaigns
11	    ADD CONSTRAINT campaigns_expanded_check CHECK (
12	        (expanded_at IS NULL OR status IN ('sending', 'completed', 'completed_with_failures'))
13	        AND (status NOT IN ('completed', 'completed_with_failures') OR expanded_at IS NOT NULL));
14	CREATE INDEX campaigns_unexpanded_idx ON campaigns (send_started_at) WHERE status = 'sending' AND expanded_at IS NULL;
15	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/migrations/00007_send_audiences.sql"
}
```

#### Araç sonucu

```
1	-- +goose Up
2	-- The audience of a send, frozen when the send is accepted (Y5, R14a, D24):
3	-- per approved channel the reachable people, one per address, with the
4	-- address of that moment. The worker's expansion creates the messages from
5	-- this list and never runs the audience rule again; consent and contact are
6	-- checked again before each message goes out (R6c).
7	CREATE TABLE send_audiences (
8	    campaign_id uuid NOT NULL REFERENCES campaigns (id),
9	    channel     text NOT NULL CHECK (channel IN ('sms', 'email')),
10	    user_ids    bigint[] NOT NULL,
11	    addresses   text[] NOT NULL CHECK (cardinality(addresses) = cardinality(user_ids)),
12	    created_at  timestamptz NOT NULL DEFAULT clock.app_now(),
13	    PRIMARY KEY (campaign_id, channel)
14	);
15	
16	-- Append-only for the application, like the other records (D16).
17	GRANT SELECT, INSERT ON send_audiences TO scc_app;
18	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/migrations/00003_campaigns_and_queue.sql"
}
```

#### Araç sonucu

```
1	-- Campaigns, immutable versions, the message queue, rate limits, idempotency
2	-- records and LLM call records (architecture §4, D1–D4, D8, D13, D16).
3	-- Every time value comes from clock.app_now() (D9). Identifiers are UUIDs
4	-- generated in Go, except message ids, which the send transaction derives in
5	-- SQL (UUIDv5 over campaign, channel and recipient; D3).
6	
7	-- +goose Up
8	CREATE EXTENSION IF NOT EXISTS "uuid-ossp" WITH SCHEMA public;
9	
10	-- +goose StatementBegin
11	CREATE FUNCTION message_id(campaign uuid, channel text, user_id bigint) RETURNS uuid
12	    LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE
13	    AS $$ SELECT public.uuid_generate_v5('6f2c1b7e-3d4a-4f5b-9c8d-7e6f5a4b3c2d'::uuid,
14	                                         campaign::text || '/' || channel || '/' || user_id::text) $$;
15	-- +goose StatementEnd
16	REVOKE ALL ON FUNCTION message_id(uuid, text, bigint) FROM PUBLIC;
17	GRANT EXECUTE ON FUNCTION message_id(uuid, text, bigint) TO scc_app;
18	
19	CREATE TABLE campaigns (
20	    id                          uuid PRIMARY KEY,
21	    brief                       text NOT NULL CHECK (char_length(brief) BETWEEN 10 AND 2000),
22	    channels                    text[] NOT NULL
23	                                CHECK (channels IN ('{sms}'::text[], '{email}'::text[], '{sms,email}'::text[])),
24	    cta_url                     text CHECK (cta_url IS NULL OR (cta_url LIKE 'https://%' AND char_length(cta_url) <= 500)),
25	    status                      text NOT NULL
26	                                CHECK (status IN ('draft', 'approved', 'sending', 'completed', 'completed_with_failures')),
27	    version                     integer NOT NULL CHECK (version > 0),
28	    segment_version_id          uuid,
29	    content_version_id          uuid,
30	    -- Approval record (R13): written by approve, cleared by any edit.
31	    approved_version            integer,
32	    approved_segment_version_id uuid,
33	    approved_content_version_id uuid,
34	    approved_channels           text[],
35	    approved_sms_footer         text,
36	    approved_digest             text CHECK (approved_digest ~ '^[0-9a-f]{64}$'),
37	    accepted_warnings           jsonb,
38	    approved_by                 text,
39	    approved_at                 timestamptz,
40	    approval_note               text CHECK (char_length(approval_note) <= 500),
41	    -- Generation lease (R33d): one LLM generation per campaign at a time.
42	    gen_lease_token             uuid,
43	    gen_lease_until             timestamptz,
44	    send_started_at             timestamptz,
45	    completed_at                timestamptz,
46	    created_at                  timestamptz NOT NULL DEFAULT clock.app_now(),
47	    updated_at                  timestamptz NOT NULL DEFAULT clock.app_now(),
48	    CHECK ((status = 'draft') = (approved_at IS NULL)),
49	    CHECK (num_nulls(approved_at, approved_version, approved_segment_version_id, approved_content_version_id,
50	                     approved_channels, approved_sms_footer, approved_digest, accepted_warnings, approved_by) IN (0, 9)),
51	    CHECK ((gen_lease_token IS NULL) = (gen_lease_until IS NULL)),
52	    CHECK ((status IN ('sending', 'completed', 'completed_with_failures')) = (send_started_at IS NOT NULL)),
53	    CHECK ((status IN ('completed', 'completed_with_failures')) = (completed_at IS NOT NULL))
54	);
55	CREATE INDEX campaigns_list_idx ON campaigns (created_at DESC, id DESC);
56	CREATE INDEX campaigns_sending_idx ON campaigns (id) WHERE status = 'sending';
57	
58	CREATE TABLE llm_calls (
59	    id                uuid PRIMARY KEY,
60	    campaign_id       uuid NOT NULL REFERENCES campaigns (id),
61	    step              text NOT NULL CHECK (step IN ('segment', 'content')),
62	    run_id            uuid NOT NULL,
63	    attempt           smallint NOT NULL CHECK (attempt BETWEEN 1 AND 5),
64	    kind              text NOT NULL CHECK (kind IN ('initial', 'retry', 'repair')),
65	    provider          text NOT NULL CHECK (provider IN ('mock', 'claude')),
66	    prompt_version    text NOT NULL,
67	    model             text NOT NULL,
68	    served_model      text,
69	    fallback_used     boolean NOT NULL DEFAULT false,
70	    effort            text NOT NULL,
71	    stream            boolean NOT NULL,
72	    latency_ms        integer NOT NULL CHECK (latency_ms >= 0),
73	    first_event_ms    integer CHECK (first_event_ms >= 0),
74	    http_status       smallint,
75	    input_tokens      integer,
76	    output_tokens     integer,
77	    stop_reason       text,
78	    refusal_category  text,
79	    outcome           text NOT NULL CHECK (outcome IN ('valid', 'invalid', 'uninterpretable', 'refusal', 'max_tokens',
80	                                                       'retryable_error', 'timeout', 'rejected', 'canceled')),
81	    error_code        text,
82	    validation_errors jsonb,
83	    raw_output        text CHECK (octet_length(raw_output) <= 65536),
84	    created_at        timestamptz NOT NULL DEFAULT clock.app_now(),
85	    UNIQUE (run_id, attempt)
86	);
87	CREATE INDEX llm_calls_campaign_idx ON llm_calls (campaign_id, created_at);
88	
89	CREATE TABLE segment_versions (
90	    id          uuid PRIMARY KEY,
91	    campaign_id uuid NOT NULL REFERENCES campaigns (id),
92	    seq         integer NOT NULL CHECK (seq > 0),
93	    -- Uninterpretable results never become a version (D5).
94	    rule        jsonb NOT NULL CHECK (rule ->> 'schema_version' = 'segment.v1' AND rule ->> 'status' = 'ok'
95	                                      AND jsonb_array_length(rule -> 'conditions') BETWEEN 1 AND 20),
96	    source      text NOT NULL CHECK (source IN ('llm', 'human')),
97	    llm_call_id uuid REFERENCES llm_calls (id),
98	    counts      jsonb NOT NULL,
99	    warnings    jsonb NOT NULL,
100	    created_at  timestamptz NOT NULL DEFAULT clock.app_now(),
101	    UNIQUE (campaign_id, seq),
102	    UNIQUE (campaign_id, id),
103	    CHECK ((source = 'llm') = (llm_call_id IS NOT NULL))
104	);
105	
106	CREATE TABLE content_versions (
107	    id            uuid PRIMARY KEY,
108	    campaign_id   uuid NOT NULL REFERENCES campaigns (id),
109	    seq           integer NOT NULL CHECK (seq > 0),
110	    -- 160 and 80 apply to the rendered text and are checked in Go (Y4);
111	    -- these bounds only stop absurd rows.
112	    sms_text      text NOT NULL CHECK (char_length(sms_text) BETWEEN 1 AND 1000),
113	    email_subject text NOT NULL CHECK (char_length(email_subject) BETWEEN 1 AND 500),
114	    email_body    text NOT NULL CHECK (char_length(email_body) BETWEEN 1 AND 5000),
115	    source        text NOT NULL CHECK (source IN ('llm', 'human')),
116	    llm_call_id   uuid REFERENCES llm_calls (id),
117	    warnings      jsonb NOT NULL,
118	    digest        text NOT NULL CHECK (digest ~ '^[0-9a-f]{64}$'),
119	    created_at    timestamptz NOT NULL DEFAULT clock.app_now(),
120	    UNIQUE (campaign_id, seq),
121	    UNIQUE (campaign_id, id),
122	    CHECK ((source = 'llm') = (llm_call_id IS NOT NULL))
123	);
124	
125	-- A campaign can only point at its own versions. Deferred, so a CAS update
126	-- and the version insert can happen in either order inside one transaction.
127	ALTER TABLE campaigns
128	    ADD FOREIGN KEY (id, segment_version_id) REFERENCES segment_versions (campaign_id, id) DEFERRABLE INITIALLY DEFERRED,
129	    ADD FOREIGN KEY (id, content_version_id) REFERENCES content_versions (campaign_id, id) DEFERRABLE INITIALLY DEFERRED,
130	    ADD FOREIGN KEY (id, approved_segment_version_id) REFERENCES segment_versions (campaign_id, id) DEFERRABLE INITIALLY DEFERRED,
131	    ADD FOREIGN KEY (id, approved_content_version_id) REFERENCES content_versions (campaign_id, id) DEFERRABLE INITIALLY DEFERRED;
132	
133	-- The send unit and the queue (D1). The id is message_id() and doubles as the
134	-- provider Idempotency-Key (D3).
135	CREATE TABLE messages (
136	    id                  uuid PRIMARY KEY,
137	    campaign_id         uuid NOT NULL REFERENCES campaigns (id),
138	    user_id             bigint NOT NULL REFERENCES users (id),
139	    channel             text NOT NULL CHECK (channel IN ('sms', 'email')),
140	    address_norm        text NOT NULL,
141	    content_version_id  uuid NOT NULL REFERENCES content_versions (id),
142	    vars                jsonb NOT NULL,
143	    -- Rendered once and resent byte for byte on every attempt (D3, S21).
144	    rendered            jsonb CHECK (rendered IS NULL
145	                                     OR (channel = 'sms' AND rendered ? 'text')
146	                                     OR (channel = 'email' AND rendered ?& ARRAY['subject', 'body'])),
147	    status              text NOT NULL CHECK (status IN ('pending', 'in_flight', 'retry', 'sent', 'failed', 'skipped')),
148	    reason              text,
149	    next_attempt_at     timestamptz NOT NULL,
150	    lease_token         uuid,
151	    attempts            smallint NOT NULL DEFAULT 0 CHECK (attempts BETWEEN 0 AND 6),
152	    crash_count         smallint NOT NULL DEFAULT 0 CHECK (crash_count BETWEEN 0 AND 5),
153	    ambiguous           boolean NOT NULL DEFAULT false,
154	    first_attempt_at    timestamptz,
155	    provider_message_id text,
156	    last_error          text CHECK (char_length(last_error) <= 500),
157	    sent_at             timestamptz,
158	    created_at          timestamptz NOT NULL DEFAULT clock.app_now(),
159	    updated_at          timestamptz NOT NULL DEFAULT clock.app_now(),
160	    UNIQUE (campaign_id, channel, user_id),
161	    UNIQUE (campaign_id, channel, address_norm),
162	    CHECK ((status IN ('failed', 'skipped')) = (reason IS NOT NULL)),
163	    CHECK (status <> 'failed' OR reason IN ('rejected', 'exhausted', 'outcome_unknown', 'render_limit', 'payload_mismatch')),
164	    CHECK (status <> 'skipped' OR reason IN ('no_consent', 'invalid_contact')),
165	    CHECK ((status = 'in_flight') = (lease_token IS NOT NULL)),
166	    CHECK ((status = 'sent') = (sent_at IS NOT NULL AND provider_message_id IS NOT NULL))
167	);
168	-- Leasing: due work per channel; app_now() is STABLE, so it can drive the scan.
169	CREATE INDEX messages_due_idx ON messages (channel, next_attempt_at) WHERE status IN ('pending', 'retry', 'in_flight');
170	-- Finalizer: is anything left unfinished in this campaign?
171	CREATE INDEX messages_unfinished_idx ON messages (campaign_id) WHERE status IN ('pending', 'retry', 'in_flight');
172	
173	-- One GCRA row per channel (D2).
174	CREATE TABLE rate_limits (
175	    channel text PRIMARY KEY CHECK (channel IN ('sms', 'email')),
176	    tat     timestamptz NOT NULL DEFAULT '-infinity'
177	);
178	INSERT INTO rate_limits (channel) VALUES ('sms'), ('email');
179	
180	-- Stored responses of repeated requests (D13). Only 2xx responses are kept;
181	-- an error rolls the effect back together with the key.
182	CREATE TABLE idempotency_keys (
183	    scope            text NOT NULL,
184	    key              text NOT NULL CHECK (key ~ '^[A-Za-z0-9_-]{8,64}$'),
185	    request_hash     bytea NOT NULL CHECK (octet_length(request_hash) = 32),
186	    response_status  smallint CHECK (response_status BETWEEN 200 AND 299),
187	    response_headers jsonb,
188	    response_body    bytea,
189	    created_at       timestamptz NOT NULL DEFAULT clock.app_now(),
190	    PRIMARY KEY (scope, key),
191	    CHECK ((response_status IS NULL) = (response_body IS NULL))
192	);
193	CREATE INDEX idempotency_keys_created_idx ON idempotency_keys (created_at);
194	
195	GRANT SELECT, INSERT, UPDATE ON campaigns, messages TO scc_app;
196	-- Versions and LLM records are append-only (D16).
197	GRANT SELECT, INSERT ON segment_versions, content_versions, llm_calls TO scc_app;
198	GRANT SELECT, UPDATE ON rate_limits TO scc_app;
199	GRANT SELECT, INSERT, UPDATE, DELETE ON idempotency_keys TO scc_app;
200	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/migrations/00004_mock_provider.sql"
}
```

#### Araç sonucu

```
1	-- The mock provider's own records (D3, R18). Only scc_mock can touch them; the
2	-- application roles cannot read or write this schema.
3	
4	-- +goose Up
5	CREATE TABLE mock_provider.reservations (
6	    key                 text PRIMARY KEY CHECK (char_length(key) BETWEEN 1 AND 128),
7	    channel             text NOT NULL CHECK (channel IN ('sms', 'email')),
8	    payload_hash        bytea NOT NULL CHECK (octet_length(payload_hash) = 32),
9	    reservation_token   uuid NOT NULL,
10	    status              text NOT NULL CHECK (status IN ('processing', 'accepted')),
11	    reserved_at         timestamptz NOT NULL,
12	    to_address          text NOT NULL,
13	    payload             jsonb NOT NULL,
14	    provider_message_id text,
15	    accepted_at         timestamptz,
16	    CHECK ((status = 'accepted') = (accepted_at IS NOT NULL AND provider_message_id IS NOT NULL))
17	);
18	CREATE INDEX reservations_accepted_idx ON mock_provider.reservations (channel, accepted_at) WHERE status = 'accepted';
19	
20	-- Every request, for the attempt counter, the per-second histogram and the
21	-- rate cross-check (R15a, R18e).
22	CREATE TABLE mock_provider.request_log (
23	    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
24	    key         text NOT NULL,
25	    channel     text NOT NULL CHECK (channel IN ('sms', 'email')),
26	    attempt     integer NOT NULL CHECK (attempt > 0),
27	    received_at timestamptz NOT NULL DEFAULT clock.app_now(),
28	    outcome     text NOT NULL CHECK (outcome IN ('accepted', 'replayed', 'in_progress', 'payload_mismatch',
29	                                                 'invalid_recipient', 'bad_request', 'fault_5xx', 'fault_429',
30	                                                 'rate_limited', 'timeout_after_accept', 'late_accept_rejected'))
31	);
32	CREATE INDEX request_log_channel_idx ON mock_provider.request_log (channel, received_at);
33	CREATE INDEX request_log_key_idx ON mock_provider.request_log (key);
34	
35	GRANT SELECT, INSERT, UPDATE ON mock_provider.reservations TO scc_mock;
36	GRANT SELECT, INSERT ON mock_provider.request_log TO scc_mock;
37	GRANT USAGE ON SEQUENCE mock_provider.request_log_id_seq TO scc_mock;
38	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/migrations/00002_seed_tables.sql"
}
```

#### Araç sonucu

```
1	-- Seed tables (D11). The application can read them but never modify them.
2	
3	-- +goose Up
4	CREATE TABLE cities (
5	    code    text PRIMARY KEY,
6	    display text NOT NULL,
7	    aliases text[] NOT NULL DEFAULT '{}'
8	);
9	
10	-- Normalized columns are NULL when the raw value is invalid. A NULL consent
11	-- means "unknown" and is treated as "no" (R6e).
12	CREATE TABLE users (
13	    id            bigint PRIMARY KEY,
14	    first_name    text NOT NULL,
15	    last_name     text NOT NULL,
16	    email         text,
17	    email_norm    text,
18	    phone_raw     text,
19	    phone_e164    text,
20	    city_code     text REFERENCES cities (code),
21	    language      text NOT NULL CHECK (language IN ('tr', 'en')),
22	    sms_consent   boolean,
23	    email_consent boolean,
24	    created_at    timestamptz NOT NULL
25	);
26	CREATE INDEX users_city_code_idx ON users (city_code);
27	
28	CREATE TABLE user_events (
29	    id          bigint PRIMARY KEY,
30	    user_id     bigint NOT NULL REFERENCES users (id),
31	    type        text NOT NULL CHECK (type IN ('cart_add', 'purchase')),
32	    occurred_at timestamptz NOT NULL
33	);
34	CREATE INDEX user_events_user_type_time_idx ON user_events (user_id, type, occurred_at);
35	
36	-- Single row (id = 1): which dataset is loaded and the anchor that every
37	-- relative timestamp is measured from.
38	CREATE TABLE seed_meta (
39	    id         smallint PRIMARY KEY DEFAULT 1 CHECK (id = 1),
40	    version    integer NOT NULL,
41	    seed       bigint NOT NULL,
42	    user_count integer NOT NULL,
43	    anchor_at  timestamptz NOT NULL,
44	    loaded_at  timestamptz NOT NULL
45	);
46	
47	GRANT SELECT ON cities, users, user_events, seed_meta TO scc_app;
48	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/migrations/00001_schemas_and_clock.sql"
}
```

#### Araç sonucu

```
1	-- Schemas, the shared clock and schema-level privileges (D9, D16).
2	-- The scc_app and scc_mock roles are created by migrate-seed before this runs.
3	
4	-- +goose Up
5	REVOKE ALL ON SCHEMA public FROM PUBLIC;
6	GRANT USAGE ON SCHEMA public TO scc_app;
7	
8	-- One time source for every scheduling decision. Production skew is 0;
9	-- tests move time forward by updating the single row.
10	CREATE SCHEMA clock;
11	REVOKE ALL ON SCHEMA clock FROM PUBLIC;
12	
13	CREATE TABLE clock.app_clock (
14	    id   smallint PRIMARY KEY DEFAULT 1 CHECK (id = 1),
15	    skew interval NOT NULL DEFAULT interval '0'
16	);
17	INSERT INTO clock.app_clock DEFAULT VALUES;
18	
19	-- STABLE (not VOLATILE) so it can be used in index conditions; COALESCE keeps
20	-- a deleted clock row from silently turning every comparison into NULL.
21	-- +goose StatementBegin
22	CREATE FUNCTION clock.app_now() RETURNS timestamptz
23	    LANGUAGE sql STABLE PARALLEL SAFE
24	    AS $$ SELECT pg_catalog.now() + COALESCE((SELECT skew FROM clock.app_clock WHERE id = 1), interval '0') $$;
25	-- +goose StatementEnd
26	REVOKE ALL ON FUNCTION clock.app_now() FROM PUBLIC;
27	
28	GRANT USAGE ON SCHEMA clock TO scc_app, scc_mock;
29	GRANT SELECT ON clock.app_clock TO scc_app, scc_mock;
30	GRANT EXECUTE ON FUNCTION clock.app_now() TO scc_app, scc_mock;
31	
32	-- The mock provider's own data lives here; scc_mock gets nothing in public.
33	CREATE SCHEMA mock_provider;
34	REVOKE ALL ON SCHEMA mock_provider FROM PUBLIC;
35	GRANT USAGE ON SCHEMA mock_provider TO scc_mock;
36	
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
72		Progress       float64            `json:"progress"`
73		AsOf           time.Time          `json:"as_of"`
74	}
75	
76	// key identifies the content of a snapshot apart from Seq and AsOf, which
77	// change on every poll.
78	func (s Snapshot) key() string {
79		s.Seq, s.AsOf = 0, time.Time{}
80		b, _ := json.Marshal(s)
81		return string(b)
82	}
83	
84	// Querier is satisfied by pgxpool.Pool and pgx.Tx.
85	type Querier interface {
86		Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
87	}
88	
89	// rateWindow is the window of the per-channel rates; requestLag ends the
90	// request window a second ago, because an attempt is recorded only once its
91	// answer is in (D24).
92	const (
93		rateWindow = 5
94		requestLag = 1
95	)
96	
97	// snapshotSQL is one statement, so every number comes from one MVCC snapshot
98	// and the counters always add up (R20c): the messages by channel, status and
99	// reason, and the attempts by channel.
100	const snapshotSQL = `SELECT c.status, c.version, c.status = 'sending' AND c.expanded_at IS NULL, clock.app_now(), g.kind, g.channel, g.status, g.reason, g.n, g.recent, g.throttled
101	FROM campaigns c
102	LEFT JOIN LATERAL (
103	    SELECT 'm' AS kind, m.channel, m.status, m.reason, count(*) AS n,
104	           count(*) FILTER (WHERE m.sent_at > clock.app_now() - make_interval(secs => $2)) AS recent,
105	           0::bigint AS throttled
106	    FROM messages m WHERE m.campaign_id = c.id GROUP BY m.channel, m.status, m.reason
107	    UNION ALL
108	    SELECT 'a', a.channel, NULL, NULL, count(*),
109	           count(*) FILTER (WHERE a.started_at > clock.app_now() - make_interval(secs => $2 + $3)
110	                              AND a.started_at <= clock.app_now() - make_interval(secs => $3)),
111	           count(*) FILTER (WHERE a.http_status = 429)
112	    FROM send_attempts a WHERE a.campaign_id = c.id GROUP BY a.channel
113	) g ON true
114	WHERE c.id = $1`
115	
116	// Read returns the current snapshot of a campaign (Seq 0).
117	func Read(ctx context.Context, q Querier, campaignID string) (Snapshot, error) {
118		rows, err := q.Query(ctx, snapshotSQL, campaignID, float64(rateWindow), float64(requestLag))
119		if err != nil {
120			return Snapshot{}, fmt.Errorf("read snapshot: %w", err)
121		}
122		defer rows.Close()
123		s := Snapshot{
124			CampaignID:     campaignID,
125			Channels:       map[string]Channel{},
126			FailureReasons: map[string]int{},
127			SkipReasons:    map[string]int{},
128		}
129		found := false
130		for rows.Next() {
131			var (
132				kind, channel, mstatus, reason *string
133				n, recent, throttled           *int
134			)
135			if err := rows.Scan(&s.Status, &s.Version, &s.Expanding, &s.AsOf, &kind, &channel, &mstatus, &reason, &n, &recent, &throttled); err != nil {
136				return Snapshot{}, fmt.Errorf("scan snapshot: %w", err)
137			}
138			found = true
139			if channel == nil {
140				continue
141			}
142			ch := s.Channels[*channel]
143			if *kind == "a" {
144				ch.Attempts += *n
145				ch.RequestsPerSecond += float64(*recent) / rateWindow
146				ch.Throttled += *throttled
147				s.Channels[*channel] = ch
148				continue
149			}
150			ch.add(*mstatus, *n)
151			ch.SentPerSecond += float64(*recent) / rateWindow
152			s.Channels[*channel] = ch
153			s.Totals.add(*mstatus, *n)
154			if reason != nil {
155				switch *mstatus {
156				case "failed":
157					s.FailureReasons[*reason] += *n
158				case "skipped":
159					s.SkipReasons[*reason] += *n
160				}
161			}
162		}
163		if err := rows.Err(); err != nil {
164			return Snapshot{}, fmt.Errorf("read snapshot: %w", err)
165		}
166		if !found {
167			return Snapshot{}, apperr.New(apperr.NotFound, "campaign not found")
168		}
169		if s.Totals.Total > 0 {
170			done := s.Totals.Sent + s.Totals.Failed + s.Totals.Skipped
171			s.Progress = float64(done) / float64(s.Totals.Total)
172		}
173		return s, nil
174	}
175	
176	// Hub runs one poller per watched campaign and fans its snapshots out to the
177	// subscribers (D7): N viewers cost one query per interval, not N.
178	type Hub struct {
179		db       Querier
180		interval time.Duration
181		log      *slog.Logger
182	
183		mu    sync.Mutex
184		feeds map[string]*feed
185	}
186	
187	type feed struct {
188		subs map[chan Snapshot]struct{}
189		last *Snapshot
190		key  string
191		seq  int64
192		stop context.CancelFunc
193	}
194	
195	// NewHub returns a hub polling every interval (500 ms in production).
196	func NewHub(db Querier, interval time.Duration, log *slog.Logger) *Hub {
197		return &Hub{db: db, interval: interval, log: log, feeds: map[string]*feed{}}
198	}
199	
200	// Subscribe returns a channel that receives the campaign's snapshots: the
201	// latest one at once (if known), then each change. A slow subscriber only
202	// ever misses intermediate snapshots, never the latest. Call cancel to stop.
203	func (h *Hub) Subscribe(campaignID string) (<-chan Snapshot, func()) {
204		ch := make(chan Snapshot, 1)
205		h.mu.Lock()
206		f, ok := h.feeds[campaignID]
207		if !ok {
208			ctx, stop := context.WithCancel(context.Background())
209			f = &feed{subs: map[chan Snapshot]struct{}{}, stop: stop}
210			h.feeds[campaignID] = f
211			go h.poll(ctx, campaignID, f)
212		}
213		f.subs[ch] = struct{}{}
214		if f.last != nil {
215			ch <- *f.last
216		}
217		h.mu.Unlock()
218	
219		return ch, func() {
220			h.mu.Lock()
221			defer h.mu.Unlock()
222			delete(f.subs, ch)
223			if len(f.subs) == 0 && h.feeds[campaignID] == f {
224				f.stop()
225				delete(h.feeds, campaignID)
226			}
227		}
228	}
229	
230	func (h *Hub) poll(ctx context.Context, campaignID string, f *feed) {
231		t := time.NewTicker(h.interval)
232		defer t.Stop()
233		for {
234			h.once(ctx, campaignID, f)
235			select {
236			case <-ctx.Done():
237				return
238			case <-t.C:
239			}
240		}
241	}
242	
243	func (h *Hub) once(ctx context.Context, campaignID string, f *feed) {
244		s, err := Read(ctx, h.db, campaignID)
245		if err != nil {
246			var ae *apperr.Error
247			if !errors.As(err, &ae) && ctx.Err() == nil {
248				h.log.Warn("snapshot poll failed", "campaign_id", campaignID, "error", err.Error())
249			}
250			return
251		}
252		h.mu.Lock()
253		defer h.mu.Unlock()
254		if k := s.key(); k != f.key {
255			f.seq++
256			s.Seq = f.seq
257			f.key = k
258			f.last = &s
259			for sub := range f.subs {
260				select { // keep only the latest snapshot in the buffer
261				case <-sub:
262				default:
263				}
264				sub <- s
265			}
266		}
267	}
268	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/apperr/apperr.go"
}
```

#### Araç sonucu

```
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
103	)
104	
105	// Content codes (R8–R11).
106	const (
107		ContentInvalid  = "CONTENT_INVALID"
108		SegmentRequired = "SEGMENT_REQUIRED"
109		ContentRequired = "CONTENT_REQUIRED"
110	)
111	
112	// Approval and send codes (R4e, R13).
113	const (
114		AudienceEmpty        = "AUDIENCE_EMPTY"
115		WarningsNotAccepted  = "WARNINGS_NOT_ACCEPTED"
116		ApprovalNoteRequired = "APPROVAL_NOTE_REQUIRED"
117	)
118	
119	var statuses = map[string]int{
120		HostNotAllowed:         http.StatusForbidden,
121		OriginNotAllowed:       http.StatusForbidden,
122		UnsupportedMediaType:   http.StatusUnsupportedMediaType,
123		IdempotencyKeyRequired: http.StatusBadRequest,
124		IdempotencyKeyInvalid:  http.StatusBadRequest,
125		IdempotencyKeyReused:   http.StatusUnprocessableEntity,
126		InvalidJSON:            http.StatusBadRequest,
127		BodyTooLarge:           http.StatusRequestEntityTooLarge,
128		IfMatchRequired:        http.StatusPreconditionRequired,
129		IfMatchInvalid:         http.StatusBadRequest,
130		ValidationFailed:       http.StatusUnprocessableEntity,
131		NotFound:               http.StatusNotFound,
132		MethodNotAllowed:       http.StatusMethodNotAllowed,
133		Internal:               http.StatusInternalServerError,
134		AudienceEmpty:          http.StatusConflict,
135		WarningsNotAccepted:    http.StatusUnprocessableEntity,
136		ApprovalNoteRequired:   http.StatusUnprocessableEntity,
137		Unavailable:            http.StatusServiceUnavailable,
138	
139		BriefEmpty:        http.StatusUnprocessableEntity,
140		BriefTooShort:     http.StatusUnprocessableEntity,
141		BriefTooLong:      http.StatusUnprocessableEntity,
142		ChannelsInvalid:   http.StatusUnprocessableEntity,
143		CTAURLInvalid:     http.StatusUnprocessableEntity,
144		SegmentInvalid:    http.StatusUnprocessableEntity,
145		VersionConflict:   http.StatusConflict,
146		InvalidTransition: http.StatusConflict,
147	
148		SegmentUninterpretable: http.StatusUnprocessableEntity,
149		GenerationInProgress:   http.StatusConflict,
150		LLMOutputInvalid:       http.StatusUnprocessableEntity,
151		LLMRefused:             http.StatusUnprocessableEntity,
152		LLMUnavailable:         http.StatusServiceUnavailable,
153		LLMTimeout:             http.StatusGatewayTimeout,
154		LLMRequestRejected:     http.StatusBadGateway,
155		LLMAuthFailed:          http.StatusBadGateway,
156	
157		ContentInvalid:  http.StatusUnprocessableEntity,
158		SegmentRequired: http.StatusConflict,
159		ContentRequired: http.StatusConflict,
160	}
161	
162	// FieldCodes are the codes that appear in Error.Fields (from jsonx and the
163	// domain validators). They have no HTTP status of their own.
164	var FieldCodes = []string{
165		"TOO_LARGE", "INVALID_UTF8", "INVALID_JSON", "DUPLICATE_KEY", "TOO_DEEP",
166		"MISSING_FIELD", "UNKNOWN_FIELD", "WRONG_TYPE", "NOT_ALLOWED", "OUT_OF_RANGE",
167		"NO_MATCHING_SHAPE", "SCHEMA_VIOLATION",
168		"SEGMENT_EMPTY", "DUPLICATE_CONDITION", "CONDITION_ALWAYS_TRUE", "CONDITIONS_NOT_ALLOWED",
169		"REASON_MISSING", "UNKNOWN_CITY",
170		"OUTPUT_TRUNCATED", "NUL_CHARACTER",
171		"SMS_EMPTY", "SMS_TOO_LONG", "SUBJECT_EMPTY", "SUBJECT_TOO_LONG", "BODY_EMPTY", "BODY_TOO_LONG",
172		"UNKNOWN_VARIABLE", "BROKEN_VARIABLE",
173	}
174	
175	// Codes returns every top-level code, sorted.
176	func Codes() []string {
177		out := make([]string, 0, len(statuses))
178		for c := range statuses {
179			out = append(out, c)
180		}
181		slices.Sort(out)
182		return out
183	}
184	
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
31		disp := dispatch.New(dispatch.Deps{Log: d.Log, Control: d.DB, Results: results, Provider: d.Provider, Config: d.Dispatch})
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
 "file_path": "~/Desktop/case_study_claude/backend/internal/worker/worker.go"
}
```

#### Araç sonucu

```
1	// Package worker is the background sender: the expansion that creates the
2	// messages of an accepted send, the dispatcher of every channel, the
3	// finalizer that completes campaigns and the sweeper of old idempotency
4	// records, next to the health endpoints.
5	package worker
6	
7	import (
8		"log/slog"
9		"net/http"
10		"time"
11	
12		"github.com/jackc/pgx/v5/pgxpool"
13	
14		"scc/internal/dispatch"
15		"scc/internal/httpx"
16		"scc/internal/provider"
17	)
18	
19	// Deps are the worker's dependencies. DB is the control pool (leases, slots,
20	// finalizer); Results is the pool of result writes and of the expansion
21	// (D2).
22	type Deps struct {
23		Log           *slog.Logger
24		DB            *pgxpool.Pool
25		Results       *pgxpool.Pool
26		Provider      *provider.Client
27		Dispatch      dispatch.Config
28		ExpandEvery   time.Duration // 200 ms
29		FinalizeEvery time.Duration // 1 s
30		SweepEvery    time.Duration // 60 s
31	}
32	
33	// NewHandler returns the worker's internal HTTP handler.
34	func NewHandler(d Deps) http.Handler {
35		mux := http.NewServeMux()
36		mux.HandleFunc("GET /healthz", httpx.Liveness("worker"))
37		mux.HandleFunc("GET /readyz", httpx.Readiness("worker", httpx.ReadyTimeout, map[string]httpx.Check{"database": d.DB.Ping}, d.Log))
38		return mux
39	}
40	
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
97		if err := httpx.ListenAndServe(ctx, ":8080", api.NewHandler(api.Deps{Log: log, DB: pool, LLM: res, Runner: runner, Messages: campaign.MessageConfig{
98			SMSFooter:      env.String("SMS_FOOTER"),
99			PublicBaseURL:  env.String("PUBLIC_BASE_URL"),
100			UnsubscribeKey: env.String("UNSUBSCRIBE_HMAC_KEY"),
101		}, SendRate: sendRate}), log); err != nil {
102			log.Error("http server", "error", err.Error())
103			return 1
104		}
105		return 0
106	}
107	
108	// newRunner builds the LLM runner for the resolved provider. The mock gets a
109	// fixed, non-secret key; the real key goes only to the Claude endpoint.
110	func newRunner(env config.Env, res llmprovider.Resolution) (*llm.Runner, error) {
111		effort := env.String("LLM_EFFORT")
112		if !slices.Contains([]string{"low", "medium", "high", "xhigh", "max"}, effort) {
113			return nil, fmt.Errorf("invalid LLM_EFFORT %q: want low, medium, high, xhigh or max", effort)
114		}
115		fallback := env.String("LLM_REFUSAL_FALLBACK")
116		if fallback != "on" && fallback != "off" {
117			return nil, fmt.Errorf("invalid LLM_REFUSAL_FALLBACK %q: want on or off", fallback)
118		}
119		cfg := llm.ClientConfig{BaseURL: llm.MockBaseURL, APIKey: llm.MockAPIKey}
120		if res.Provider == llmprovider.Claude {
121			cfg = llm.ClientConfig{BaseURL: llm.ClaudeBaseURL, APIKey: env.String("ANTHROPIC_API_KEY")}
122		}
123		return llm.NewRunner(llm.Config{
124			Client:   llm.NewClient(cfg),
125			Provider: string(res.Provider),
126			Model:    env.String("LLM_MODEL"),
127			Effort:   effort,
128			Fallback: fallback == "on",
129		}), nil
130	}
131	
132	func runWorker(ctx context.Context, stdout, stderr io.Writer) int {
133		env := config.For(config.Worker)
134		log, ok := newLogger(env, "worker", stdout, stderr)
135		if !ok {
136			return 1
137		}
138	
139		rate, err := strconv.ParseFloat(env.String("SEND_RATE_PER_SECOND"), 64)
140		if err != nil || rate < 1 || rate > 100 {
141			log.Error("SEND_RATE_PER_SECOND must be a number from 1 to 100")
142			return 1
143		}
144		// Two pools (D2): leases, slots and the finalizer never wait behind
145		// result writes.
146		info := db.Compose(db.RoleApp, env.String("APP_DB_PASSWORD"))
147		control, err := db.NewPool(ctx, info, 4)
148		if err != nil {
149			log.Error("database pool", "error", err.Error())
150			return 1
151		}
152		defer control.Close()
153		results, err := db.NewPool(ctx, info, 16)
154		if err != nil {
155			log.Error("database pool", "error", err.Error())
156			return 1
157		}
158		defer results.Close()
159	
160		cfg := dispatch.DefaultConfig()
161		cfg.Rate = rate
162		cfg.Render = dispatch.RenderConfig{
163			PublicBaseURL: env.String("PUBLIC_BASE_URL"), UnsubscribeKey: env.String("UNSUBSCRIBE_HMAC_KEY"),
164		}
165		deps := worker.Deps{
166			Log: log, DB: control, Results: results,
167			Provider: provider.New(provider.ComposeBaseURL, cfg.ProviderTimeout), Dispatch: cfg,
168		}
169		done := make(chan struct{})
170		go func() {
171			defer close(done)
172			_ = worker.Run(ctx, deps)
173		}()
174		err = httpx.ListenAndServe(ctx, ":8080", worker.NewHandler(deps), log)
175		<-done
176		if err != nil {
177			log.Error("http server", "error", err.Error())
178			return 1
179		}
180		return 0
181	}
182	
183	func runMigrateSeed(ctx context.Context, stdout, stderr io.Writer) int {
184		env := config.For(config.MigrateSeed)
185		log, ok := newLogger(env, "migrate-seed", stdout, stderr)
186		if !ok {
187			return 1
188		}
189		users, err := env.Int("SEED_USERS")
190		if err != nil {
191			log.Error("invalid configuration", "error", err.Error())
192			return 1
193		}
194	
195		cfg := migrateseed.Config{
196			Admin:          db.Compose(db.RoleMigrator, env.String("MIGRATOR_DB_PASSWORD")),
197			AppPassword:    env.String("APP_DB_PASSWORD"),
198			MockPassword:   env.String("MOCK_DB_PASSWORD"),
199			SeedUsers:      users,
200			ConnectTimeout: 30 * time.Second,
201		}
202		if _, err := migrateseed.Run(ctx, cfg, log); err != nil {
203			log.Error("migrate-seed failed", "error", err.Error())
204			return 1
205		}
206		return 0
207	}
208	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/httpx/httpx.go"
}
```

#### Araç sonucu

```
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
182	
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
40	}
41	
42	// StatusResult is the provider's record of an idempotency key.
43	type StatusResult struct {
44		State string // "accepted", "processing" or "not_found"
45		ID    string
46		Err   error
47	}
48	
49	// Client sends to one provider address.
50	type Client struct {
51		base    string
52		timeout time.Duration
53		http    *http.Client
54	}
55	
56	// New returns a client of baseURL with a per-request timeout. The transport
57	// never uses a proxy, never follows a redirect and does not cap connections
58	// per host: a cap would queue requests inside net/http after the worker's
59	// slot check and release them together (D2).
60	func New(baseURL string, timeout time.Duration) *Client {
61		tr := &http.Transport{
62			Proxy:               nil,
63			DialContext:         (&net.Dialer{Timeout: time.Second, KeepAlive: 30 * time.Second}).DialContext,
64			MaxIdleConns:        256,
65			MaxIdleConnsPerHost: 128,
66			IdleConnTimeout:     30 * time.Second,
67			DisableCompression:  true,
68		}
69		return &Client{
70			base:    strings.TrimRight(baseURL, "/"),
71			timeout: timeout,
72			http: &http.Client{
73				Transport:     tr,
74				CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
75			},
76		}
77	}
78	
79	// Send posts one message body to the channel's endpoint with the message id
80	// as the Idempotency-Key (D3). net/http treats a request with that header as
81	// replayable and may send it again on its own when a reused connection
82	// breaks; GetBody is cleared so that never happens: every arrival at the
83	// provider is an attempt the worker made and recorded.
84	func (c *Client) Send(ctx context.Context, channel, key string, body []byte) Result {
85		ctx, cancel := context.WithTimeout(ctx, c.timeout)
86		defer cancel()
87		var written atomic.Bool
88		trace := &httptrace.ClientTrace{WroteRequest: func(info httptrace.WroteRequestInfo) {
89			if info.Err == nil {
90				written.Store(true)
91			}
92		}}
93		req, err := http.NewRequestWithContext(httptrace.WithClientTrace(ctx, trace), http.MethodPost,
94			c.base+"/v1/"+url.PathEscape(channel)+"/messages", bytes.NewReader(body))
95		if err != nil {
96			return Result{Err: err}
97		}
98		req.GetBody = nil
99		req.Header.Set("Content-Type", "application/json")
100		req.Header.Set("Idempotency-Key", key)
101		start := time.Now()
102		res, err := c.http.Do(req)
103		r := Result{Latency: time.Since(start)}
104		if err != nil {
105			r.Err, r.Written = err, written.Load()
106			return r
107		}
108		defer func() { _ = res.Body.Close() }()
109		r.Written, r.Status = true, res.StatusCode
110		raw, err := io.ReadAll(io.LimitReader(res.Body, maxAnswer+1))
111		r.Latency = time.Since(start)
112		if err != nil {
113			r.Err = err
114			return r
115		}
116		if len(raw) > maxAnswer {
117			r.Err = errors.New("provider answer too large")
118			return r
119		}
120		ref := time.Now()
121		if d, err := http.ParseTime(res.Header.Get("Date")); err == nil {
122			ref = d
123		}
124		if d, ok := httpx.RetryAfter(res.Header, ref); ok {
125			r.RetryAfter = d
126		}
127		if r.Status >= 200 && r.Status < 300 {
128			var ok struct {
129				ID       string `json:"id"`
130				Replayed bool   `json:"replayed"`
131			}
132			if json.Unmarshal(raw, &ok) == nil && ok.ID != "" && len(ok.ID) <= 128 {
133				r.ID, r.Replayed = ok.ID, ok.Replayed
134			}
135			return r
136		}
137		var e struct {
138			Error struct {
139				Code string `json:"code"`
140			} `json:"error"`
141		}
142		if json.Unmarshal(raw, &e) == nil && len(e.Error.Code) <= 40 {
143			r.Code = e.Error.Code
144		}
145		return r
146	}
147	
148	// Status asks the provider for an idempotency key's record (D4, S28).
149	func (c *Client) Status(ctx context.Context, key string) StatusResult {
150		ctx, cancel := context.WithTimeout(ctx, c.timeout)
151		defer cancel()
152		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/v1/messages/"+url.PathEscape(key), nil)
153		if err != nil {
154			return StatusResult{Err: err}
155		}
156		res, err := c.http.Do(req)
157		if err != nil {
158			return StatusResult{Err: err}
159		}
160		defer func() { _ = res.Body.Close() }()
161		raw, err := io.ReadAll(io.LimitReader(res.Body, maxAnswer+1))
162		if err != nil {
163			return StatusResult{Err: err}
164		}
165		if len(raw) > maxAnswer {
166			return StatusResult{Err: errors.New("provider answer too large")}
167		}
168		if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusNotFound {
169			return StatusResult{Err: errors.New("provider status answered " + strconv.Itoa(res.StatusCode))}
170		}
171		var s struct {
172			Status string `json:"status"`
173			ID     string `json:"id"`
174		}
175		if err := json.Unmarshal(raw, &s); err != nil {
176			return StatusResult{Err: err}
177		}
178		// Only the provider's own answer means it has no record: a 404 from
179		// anything else (a wrong path, a proxy) leaves the outcome unknown (D4).
180		if res.StatusCode == http.StatusNotFound {
181			if s.Status == "not_found" {
182				return StatusResult{State: "not_found"}
183			}
184			return StatusResult{Err: errors.New("provider status answered 404 without its record")}
185		}
186		switch {
187		case s.Status == "accepted" && s.ID != "" && len(s.ID) <= 128:
188			return StatusResult{State: "accepted", ID: s.ID}
189		case s.Status == "processing":
190			return StatusResult{State: "processing"}
191		}
192		return StatusResult{Err: errors.New("provider status: unexpected answer")}
193	}
194	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/mockprovider/mockprovider.go"
}
```

#### Araç sonucu

```
1	// Package mockprovider imitates the SMS/e-mail provider (R18): idempotency
2	// keys with reservations, deterministic injected faults, latency, its own
3	// per-channel rate limit, a status endpoint and an inspection endpoint.
4	// Readiness also proves that the scc_mock role can use its own schema, so a
5	// grant regression makes the service unhealthy.
6	//
7	// Its limiter and latency use Go's monotonic clock on purpose: it imitates
8	// an external service, whose clock is not ours. Everything it records uses
9	// clock.app_now(), so tests can move time.
10	package mockprovider
11	
12	import (
13		"bytes"
14		"context"
15		"crypto/sha256"
16		"encoding/binary"
17		"encoding/json"
18		"errors"
19		"hash/fnv"
20		"io"
21		"log/slog"
22		"net/http"
23		"regexp"
24		"strconv"
25		"sync"
26		"time"
27	
28		"github.com/jackc/pgx/v5"
29		"github.com/jackc/pgx/v5/pgxpool"
30	
31		"scc/internal/httpx"
32		"scc/internal/ids"
33	)
34	
35	// Fault is an injected failure of one request (R18b).
36	type Fault int
37	
38	// Faults.
39	const (
40		FaultNone    Fault = iota
41		Fault5xx           // 503
42		Fault429           // 429 with Retry-After 1–3 s
43		FaultTimeout       // accepted, but the answer comes after the client gave up
44		FaultReject        // scripted tests only: refused as an invalid recipient (422)
45	)
46	
47	// Config sets the behavior; the zero value injects nothing.
48	type Config struct {
49		Percent5xx, Percent429, PercentTimeout int
50		LatencyMin, LatencyMax                 time.Duration
51		RateLimit                              int           // per channel in any 1 s window; 0: no limit
52		Seed                                   uint64        // deterministic faults (R18c)
53		StaleAfter                             time.Duration // a processing reservation older than this is taken over (30 s)
54		HoldMax                                time.Duration // how long a timeout-after-accept answer is held at most
55		RetryAfter                             time.Duration // Retry-After of an injected 429; 0: 1–3 s from the roll
56		// Plan, when set, decides the fault of each request instead of the
57		// seeded roll (scripted tests).
58		Plan func(key string, attempt int) Fault
59	}
60	
61	// Deps are the mock provider's dependencies.
62	type Deps struct {
63		Log    *slog.Logger
64		DB     *pgxpool.Pool
65		Config Config
66	}
67	
68	// maxBody bounds a request body.
69	const maxBody = 16 << 10
70	
71	func hash64(seed uint64, parts ...string) uint64 {
72		h := fnv.New64a()
73		var b [8]byte
74		binary.LittleEndian.PutUint64(b[:], seed)
75		_, _ = h.Write(b[:])
76		for _, p := range parts {
77			_, _ = h.Write([]byte(p))
78			_, _ = h.Write([]byte{0})
79		}
80		x := h.Sum64()
81		x ^= x >> 30
82		x *= 0xbf58476d1ce4e5b9
83		x ^= x >> 27
84		x *= 0x94d049bb133111eb
85		return x ^ (x >> 31)
86	}
87	
88	// Roll is the fault of a request: a pure function of the seed, the key and
89	// the attempt (R18c), at the configured rates (R18f).
90	func Roll(cfg Config, key string, attempt int) Fault {
91		if cfg.Plan != nil {
92			return cfg.Plan(key, attempt)
93		}
94		r := int(hash64(cfg.Seed, key, strconv.Itoa(attempt), "fault") % 10000)
95		switch {
96		case r < cfg.Percent5xx*100:
97			return Fault5xx
98		case r < (cfg.Percent5xx+cfg.Percent429)*100:
99			return Fault429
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
216				s.log(ctx, key, channel, attempt, outcome, time.Since(arrived))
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
240			case Fault5xx:
241				log("fault_5xx")
242				fail(w, http.StatusServiceUnavailable, "injected_5xx")
243				return
244			case Fault429:
245				log("fault_429")
246				w.Header().Set("Retry-After", s.retryAfter(key, attempt))
247				fail(w, http.StatusTooManyRequests, "injected_429")
248				return
249			case FaultReject:
250				log("invalid_recipient")
251				fail(w, http.StatusUnprocessableEntity, "invalid_recipient")
252				return
253			}
254	
255			hash := sha256.Sum256(raw)
256			token := ids.New()
257			var got string
258			err = s.d.DB.QueryRow(ctx, `INSERT INTO reservations AS r
259				(key, channel, payload_hash, reservation_token, status, reserved_at, to_address, payload)
260				VALUES ($1, $2, $3, $4::uuid, 'processing', clock.app_now(), $5, $6::jsonb)
261				ON CONFLICT (key) DO UPDATE SET channel = EXCLUDED.channel, payload_hash = EXCLUDED.payload_hash,
262					reservation_token = EXCLUDED.reservation_token, reserved_at = EXCLUDED.reserved_at,
263					to_address = EXCLUDED.to_address, payload = EXCLUDED.payload
264				WHERE r.status = 'processing' AND r.reserved_at <= clock.app_now() - $7::bigint * interval '1 microsecond'
265				RETURNING r.reservation_token::text`,
266				key, channel, hash[:], token, m.To, string(raw), s.d.Config.StaleAfter.Microseconds()).Scan(&got)
267			if errors.Is(err, pgx.ErrNoRows) {
268				s.existing(ctx, w, r, key, hash[:], fault, log)
269				return
270			}
271			if err != nil {
272				fail(w, http.StatusInternalServerError, "internal")
273				return
274			}
275	
276			time.Sleep(s.latency(key, attempt))
277			id := "pm_" + strconv.FormatUint(hash64(s.d.Config.Seed, key, "id"), 16)
278			outcome := "accepted"
279			if fault == FaultTimeout {
280				outcome = "timeout_after_accept"
281			}
282			var logged string
283			err = s.d.DB.QueryRow(ctx, `WITH acc AS (
284				UPDATE reservations SET status = 'accepted', provider_message_id = $3, accepted_at = clock.app_now()
285				WHERE key = $1 AND reservation_token = $2::uuid AND status = 'processing' RETURNING key)
286				INSERT INTO request_log (key, channel, attempt, received_at, outcome)
287				SELECT $1, $4, $5, clock.app_now() - $6::bigint * interval '1 microsecond',
288				       CASE WHEN EXISTS (SELECT 1 FROM acc) THEN $7 ELSE 'late_accept_rejected' END
289				RETURNING outcome`,
290				key, token, id, channel, attempt, time.Since(arrived).Microseconds(), outcome).Scan(&logged)
291			if err != nil {
292				fail(w, http.StatusInternalServerError, "internal")
293				return
294			}
295			if logged == "late_accept_rejected" {
296				fail(w, http.StatusConflict, "in_progress")
297				return
298			}
299			if fault == FaultTimeout {
300				s.hold(r)
301				return
302			}
303			writeJSON(w, http.StatusOK, map[string]any{"id": id})
304		}
305	}
306	
307	// existing answers a key that is already reserved: the same body again
308	// replays the acceptance, another body is the caller's bug, a fresh
309	// reservation still processing is a conflict (D3, S16).
310	func (s *server) existing(ctx context.Context, w http.ResponseWriter, r *http.Request, key string, hash []byte, fault Fault, log func(string)) {
311		var (
312			status string
313			same   bool
314			id     *string
315		)
316		err := s.d.DB.QueryRow(ctx, `SELECT status, payload_hash = $2, provider_message_id FROM reservations WHERE key = $1`,
317			key, hash).Scan(&status, &same, &id)
318		if err != nil {
319			fail(w, http.StatusInternalServerError, "internal")
320			return
321		}
322		switch {
323		case status == "accepted" && same && id != nil:
324			log("replayed")
325			if fault == FaultTimeout {
326				s.hold(r)
327				return
328			}
329			writeJSON(w, http.StatusOK, map[string]any{"id": *id, "replayed": true})
330		case status == "accepted":
331			log("payload_mismatch")
332			fail(w, http.StatusUnprocessableEntity, "payload_mismatch")
333		default:
334			log("in_progress")
335			fail(w, http.StatusConflict, "in_progress")
336		}
337	}
338	
339	// hold keeps the answer back until the client gives up (or HoldMax).
340	func (s *server) hold(r *http.Request) {
341		t := time.NewTimer(s.d.Config.HoldMax)
342		defer t.Stop()
343		select {
344		case <-r.Context().Done():
345		case <-t.C:
346		}
347	}
348	
349	func complete(channel string, m message) bool {
350		if channel == "sms" {
351			return m.To != "" && m.Text != "" && m.Subject == "" && m.Body == ""
352		}
353		return m.To != "" && m.Subject != "" && m.Body != "" && m.Text == ""
354	}
355	
356	// attempt is this request's number for its key: one more than logged.
357	func (s *server) attempt(ctx context.Context, key string) (int, error) {
358		var n int
359		err := s.d.DB.QueryRow(ctx, `SELECT count(*) + 1 FROM request_log WHERE key = $1`, key).Scan(&n)
360		return n, err
361	}
362	
363	// log records a request with its arrival time (R15a), not its end.
364	func (s *server) log(ctx context.Context, key, channel string, attempt int, outcome string, since time.Duration) {
365		if _, err := s.d.DB.Exec(ctx, `INSERT INTO request_log (key, channel, attempt, received_at, outcome)
366			VALUES ($1, $2, $3, clock.app_now() - $4::bigint * interval '1 microsecond', $5)`,
367			key, channel, attempt, since.Microseconds(), outcome); err != nil {
368			s.d.Log.Error("request log failed", "error", err.Error())
369		}
370	}
371	
372	func (s *server) latency(key string, attempt int) time.Duration {
373		lo, hi := s.d.Config.LatencyMin, s.d.Config.LatencyMax
374		if hi <= lo {
375			return lo
376		}
377		span := uint64(hi - lo)
378		return lo + time.Duration(hash64(s.d.Config.Seed, key, strconv.Itoa(attempt), "latency")%span)
379	}
380	
381	func (s *server) retryAfter(key string, attempt int) string {
382		if d := s.d.Config.RetryAfter; d > 0 {
383			return strconv.Itoa(int((d + time.Second - 1) / time.Second))
384		}
385		return strconv.Itoa(1 + int(hash64(s.d.Config.Seed, key, strconv.Itoa(attempt), "retry")%3))
386	}
387	
388	// status is GET /v1/messages/{key}: the record of an idempotency key (D3).
389	func (s *server) status(w http.ResponseWriter, r *http.Request) {
390		var (
391			status string
392			id     *string
393		)
394		err := s.d.DB.QueryRow(r.Context(), `SELECT status, provider_message_id FROM reservations WHERE key = $1`,
395			r.PathValue("key")).Scan(&status, &id)
396		switch {
397		case errors.Is(err, pgx.ErrNoRows):
398			writeJSON(w, http.StatusNotFound, map[string]any{"status": "not_found"})
399		case err != nil:
400			fail(w, http.StatusInternalServerError, "internal")
401		case status == "accepted" && id != nil:
402			writeJSON(w, http.StatusOK, map[string]any{"status": "accepted", "id": *id})
403		default:
404			writeJSON(w, http.StatusOK, map[string]any{"status": "processing"})
405		}
406	}
407	
408	// inspect is GET /v1/inspect (R18e): per channel the accepted messages, the
409	// addresses accepted more than once, every request outcome, the requests per
410	// second and the most requests in any 1 s window.
411	func (s *server) inspect(w http.ResponseWriter, r *http.Request) {
412		ctx := r.Context()
413		type channelStats struct {
414			Accepted           int            `json:"accepted"`
415			DuplicateAddresses int            `json:"duplicate_addresses"`
416			Requests           int            `json:"requests"`
417			Outcomes           map[string]int `json:"outcomes"`
418			PeakPerSecond      int            `json:"peak_per_second"`
419			PerSecond          []perSecond    `json:"per_second"`
420		}
421		out := map[string]*channelStats{}
422		get := func(ch string) *channelStats {
423			if out[ch] == nil {
424				out[ch] = &channelStats{Outcomes: map[string]int{}, PerSecond: []perSecond{}}
425			}
426			return out[ch]
427		}
428		for _, ch := range []string{"sms", "email"} {
429			get(ch)
430		}
431		scan := func(sql string, each func(rows pgx.Rows) error) bool {
432			rows, err := s.d.DB.Query(ctx, sql)
433			if err != nil {
434				return false
435			}
436			defer rows.Close()
437			for rows.Next() {
438				if each(rows) != nil {
439					return false
440				}
441			}
442			return rows.Err() == nil
443		}
444		ok := scan(`SELECT channel, count(*), count(*) - count(DISTINCT to_address) FROM reservations
445			WHERE status = 'accepted' GROUP BY channel`, func(rows pgx.Rows) error {
446			var ch string
447			var a, d int
448			err := rows.Scan(&ch, &a, &d)
449			get(ch).Accepted, get(ch).DuplicateAddresses = a, d
450			return err
451		}) && scan(`SELECT channel, outcome, count(*) FROM request_log GROUP BY channel, outcome`, func(rows pgx.Rows) error {
452			var ch, o string
453			var n int
454			err := rows.Scan(&ch, &o, &n)
455			get(ch).Outcomes[o] = n
456			get(ch).Requests += n
457			return err
458		}) && scan(`SELECT channel, max(n) FROM (
459			SELECT channel, count(*) OVER (PARTITION BY channel ORDER BY received_at
460			       RANGE BETWEEN CURRENT ROW AND interval '999999 microseconds' FOLLOWING) AS n
461			FROM request_log) w GROUP BY channel`, func(rows pgx.Rows) error {
462			var ch string
463			var n int
464			err := rows.Scan(&ch, &n)
465			get(ch).PeakPerSecond = n
466			return err
467		}) && scan(`SELECT channel, date_trunc('second', received_at), count(*) FROM request_log
468			WHERE received_at > clock.app_now() - interval '10 minutes'
469			GROUP BY 1, 2 ORDER BY 1, 2`, func(rows pgx.Rows) error {
470			var ch string
471			var p perSecond
472			err := rows.Scan(&ch, &p.Second, &p.Requests)
473			get(ch).PerSecond = append(get(ch).PerSecond, p)
474			return err
475		})
476		if !ok {
477			fail(w, http.StatusInternalServerError, "internal")
478			return
479		}
480		writeJSON(w, http.StatusOK, map[string]any{"channels": out})
481	}
482	
483	type perSecond struct {
484		Second   time.Time `json:"second"`
485		Requests int       `json:"requests"`
486	}
487	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/config/config.go"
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
55		{Name: "LLM_REFUSAL_FALLBACK", Default: "on", Services: []Service{API}, Description: "on: a refused request is answered by a fallback model (beta); off: a refusal ends the step."},
56		{Name: "MOCK_LLM_SCENARIO", Default: "ok", Services: []Service{MockLLM}, Description: "Default mock-llm scenario; a brief can pick another with [mock:<name>]."},
57		{Name: "MOCK_LLM_CHUNK_DELAY_MS", Default: "80", Services: []Service{MockLLM}, Description: "Delay between the streamed chunks of mock-llm, in milliseconds."},
58		{Name: "SMS_FOOTER", Default: "", Services: []Service{API}, Description: "Fixed SMS footer (e.g. an opt-out text); it counts toward the 160 limit (Y25)."},
59		{Name: "PUBLIC_BASE_URL", Default: "http://127.0.0.1:8088", Services: []Service{API, Worker}, Description: "Base URL of the links in messages (the unsubscribe page, D15)."},
60		{Name: "UNSUBSCRIBE_HMAC_KEY", Default: "demo-only-unsubscribe-key", Secret: true, Services: []Service{API, Worker}, Description: "Key of the unsubscribe link tokens: HMAC of the message id (D15)."},
61		{Name: "SEND_RATE_PER_SECOND", Default: "90", Services: []Service{API, Worker}, Description: "Messages per second per channel the worker sends at most (D2, R15d); 1 to 100."},
62		{Name: "MOCK_PROVIDER_5XX_PERCENT", Default: "5", Services: []Service{MockProvider}, Description: "Share of requests the mock provider answers with 503, in percent (R18f)."},
63		{Name: "MOCK_PROVIDER_429_PERCENT", Default: "3", Services: []Service{MockProvider}, Description: "Share of requests the mock provider answers with an injected 429 and Retry-After, in percent (R18f)."},
64		{Name: "MOCK_PROVIDER_TIMEOUT_PERCENT", Default: "1", Services: []Service{MockProvider}, Description: "Share of requests the mock provider accepts but answers too late, in percent (R18f)."},
65		{Name: "MOCK_PROVIDER_LATENCY_MS", Default: "50-500", Services: []Service{MockProvider}, Description: "Response latency range of the mock provider in milliseconds, min-max (R18f)."},
66		{Name: "MOCK_PROVIDER_RATE_LIMIT", Default: "100", Services: []Service{MockProvider}, Description: "The mock provider's own limit per channel in any 1 s window; above it it answers 429 (R18b)."},
67		{Name: "MOCK_PROVIDER_SEED", Default: "20261128", Services: []Service{MockProvider}, Description: "Seed of the mock provider's deterministic fault decisions (R18c)."},
68		{Name: "APP_DB_PASSWORD", Default: "demo-only-app-password", Secret: true, Services: []Service{API, Worker, MigrateSeed}, Description: "Password of the scc_app database role."},
69		{Name: "MOCK_DB_PASSWORD", Default: "demo-only-mock-password", Secret: true, Services: []Service{MockProvider, MigrateSeed}, Description: "Password of the scc_mock database role."},
70		{Name: "MIGRATOR_DB_PASSWORD", Default: "demo-only-migrator-password", Secret: true, Services: []Service{MigrateSeed}, Description: "Password of the scc_migrator admin role; Postgres applies it only when the volume is created."},
71		{Name: "SEED_USERS", Default: "5000", Services: []Service{MigrateSeed}, Description: "Number of seed users."},
72		{Name: "WEB_PORT", Default: "8088", ComposeOnly: true, Description: "Host port of the web UI, bound to 127.0.0.1."},
73		{Name: "SCC_TEST_DATABASE_URL", Default: "", Secret: true, Services: []Service{Tests}, Description: "Admin URL of the test Postgres maintenance database."},
74		{Name: "SCC_TEST_SANDBOX", Default: "", Services: []Service{Tests}, Description: "Set to 1 inside the offline test sandbox; database tests then fail instead of skipping."},
75	}
76	
77	// Registry returns a copy of all registered variables.
78	func Registry() []Var {
79		out := make([]Var, len(registry))
80		for i, v := range registry {
81			v.Services = slices.Clone(v.Services)
82			out[i] = v
83		}
84		return out
85	}
86	
87	// Env reads registered variables on behalf of one service.
88	type Env struct {
89		service Service
90		lookup  func(string) (string, bool)
91	}
92	
93	// For returns an Env that reads the process environment for service s.
94	func For(s Service) Env {
95		return Env{service: s, lookup: os.LookupEnv}
96	}
97	
98	// ForLookup returns an Env backed by a custom lookup function (for tests).
99	func ForLookup(s Service, lookup func(string) (string, bool)) Env {
100		return Env{service: s, lookup: lookup}
101	}
102	
103	// String returns the trimmed value of name, or its registered default when the
104	// variable is unset or blank.
105	func (e Env) String(name string) string {
106		v := e.mustVar(name)
107		if val, ok := e.lookup(name); ok {
108			if trimmed := strings.TrimSpace(val); trimmed != "" {
109				return trimmed
110			}
111		}
112		return v.Default
113	}
114	
115	// Int returns the value of name parsed as a decimal integer.
116	func (e Env) Int(name string) (int, error) {
117		raw := e.String(name)
118		n, err := strconv.Atoi(raw)
119		if err != nil {
120			return 0, fmt.Errorf("%s must be an integer, got %q", name, raw)
121		}
122		return n, nil
123	}
124	
125	func (e Env) mustVar(name string) Var {
126		for _, v := range registry {
127			if v.Name != name {
128				continue
129			}
130			if !slices.Contains(v.Services, e.service) {
131				panic(fmt.Sprintf("config: %s is not registered for service %q", name, e.service))
132			}
133			return v
134		}
135		panic(fmt.Sprintf("config: %s is not a registered environment variable", name))
136	}
137	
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
109	      LLM_REFUSAL_FALLBACK: ${LLM_REFUSAL_FALLBACK:-on}
110	      SMS_FOOTER: ${SMS_FOOTER:-}
111	      PUBLIC_BASE_URL: ${PUBLIC_BASE_URL:-http://127.0.0.1:8088}
112	      UNSUBSCRIBE_HMAC_KEY: ${UNSUBSCRIBE_HMAC_KEY:-demo-only-unsubscribe-key}
113	      SEND_RATE_PER_SECOND: ${SEND_RATE_PER_SECOND:-90}
114	      ANTHROPIC_API_KEY: ${ANTHROPIC_API_KEY:-}
115	      LOG_LEVEL: ${LOG_LEVEL:-info}
116	    depends_on:
117	      postgres:
118	        condition: service_healthy
119	      migrate-seed:
120	        condition: service_completed_successfully
121	      mock-llm:
122	        condition: service_healthy
123	    networks: [core, edge]
124	    healthcheck:
125	      <<: *healthcheck
126	      test: ["CMD", "/usr/local/bin/probe", "http://127.0.0.1:8080/readyz"]
127	
128	  worker:
129	    <<: *hardened
130	    build: *app-build
131	    command: ["worker"]
132	    stop_grace_period: 15s
133	    environment:
134	      APP_DB_PASSWORD: ${APP_DB_PASSWORD:-demo-only-app-password}
135	      SEND_RATE_PER_SECOND: ${SEND_RATE_PER_SECOND:-90}
136	      PUBLIC_BASE_URL: ${PUBLIC_BASE_URL:-http://127.0.0.1:8088}
137	      UNSUBSCRIBE_HMAC_KEY: ${UNSUBSCRIBE_HMAC_KEY:-demo-only-unsubscribe-key}
138	      LOG_LEVEL: ${LOG_LEVEL:-info}
139	    depends_on:
140	      postgres:
141	        condition: service_healthy
142	      migrate-seed:
143	        condition: service_completed_successfully
144	      mock-provider:
145	        condition: service_healthy
146	    networks: [core]
147	    healthcheck:
148	      <<: *healthcheck
149	      test: ["CMD", "/usr/local/bin/probe", "http://127.0.0.1:8080/readyz"]
150	
151	  web:
152	    <<: *hardened
153	    build:
154	      context: ./web
155	      target: runtime
156	    tmpfs: [/tmp]
157	    ports:
158	      - "127.0.0.1:${WEB_PORT:-8088}:8080"
159	    depends_on:
160	      api:
161	        condition: service_healthy
162	    networks: [core, edge]
163	    healthcheck:
164	      <<: *healthcheck
165	      test: ["CMD", "wget", "-q", "-O", "/dev/null", "http://127.0.0.1:8080/healthz"]
166	
167	networks:
168	  # No internet: postgres, migrate-seed, the mocks and the worker live only here.
169	  core:
170	    internal: true
171	  # Host port for web; internet egress for api (Claude). D16.
172	  edge: {}
173	
174	volumes:
175	  pgdata: {}
176	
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
17	# on (default): a refused request is answered by a fallback model (beta).
18	# off: a refusal ends the step; use it if the API rejects the beta field.
19	LLM_REFUSAL_FALLBACK=
20	# Default mock-llm scenario (default ok). A brief can pick another one with
21	# a [mock:<name>] directive, e.g. [mock:invalid_json_once]; see README.
22	MOCK_LLM_SCENARIO=
23	# Delay between the streamed chunks of mock-llm in milliseconds (default 80).
24	MOCK_LLM_CHUNK_DELAY_MS=
25	
26	# --- Messages ---
27	# Fixed SMS footer, e.g. an opt-out text; it counts toward the 160 limit
28	# (default empty).
29	SMS_FOOTER=
30	# Base URL of the links in messages, e.g. the unsubscribe page
31	# (default http://127.0.0.1:8088; change it together with WEB_PORT).
32	PUBLIC_BASE_URL=
33	# Key of the unsubscribe link tokens (default: a demo-only value).
34	UNSUBSCRIBE_HMAC_KEY=
35	
36	# --- Sending ---
37	# Messages per second per channel the worker sends at most (default 90, 1-100).
38	SEND_RATE_PER_SECOND=
39	
40	# --- Mock provider ---
41	# Injected faults in percent: 5xx (default 5), 429 with Retry-After (default 3)
42	# and a timeout after the message was accepted (default 1).
43	MOCK_PROVIDER_5XX_PERCENT=
44	MOCK_PROVIDER_429_PERCENT=
45	MOCK_PROVIDER_TIMEOUT_PERCENT=
46	# Response latency range in milliseconds (default 50-500).
47	MOCK_PROVIDER_LATENCY_MS=
48	# The provider's own limit per channel in any 1 s window; above it: 429 (default 100).
49	MOCK_PROVIDER_RATE_LIMIT=
50	# Seed of the deterministic fault decisions (default 20261128).
51	MOCK_PROVIDER_SEED=
52	
53	# --- Web ---
54	# Host port of the web UI, bound to 127.0.0.1 only (default 8088).
55	WEB_PORT=
56	
57	# --- Database (internal network only) ---
58	# Admin role; Postgres applies it only when the volume is created (`make reset` after a change).
59	MIGRATOR_DB_PASSWORD=
60	# Application role (api, worker) and mock role (mock-provider); re-applied on every start.
61	APP_DB_PASSWORD=
62	MOCK_DB_PASSWORD=
63	
64	# --- Seed and logs ---
65	# Number of seed users (default 5000); a change requires `make reset`.
66	SEED_USERS=
67	# debug, info (default), warn or error.
68	LOG_LEVEL=
69	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/Makefile"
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
21	.PHONY: help up down reset logs ps test lint actionlint smoke api-smoke send-check verify docs-check scrub-check secrets-scan hooks go-tidy web-lock psql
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
69	send-check: ## Compare a finished send with the mock provider's records (CAMPAIGN=<id>)
70		@sh scripts/send-check.sh "$$CAMPAIGN"
71	
72	verify: ## Phase check: lint, test, stack health and the API smoke test; stops at the first failure
73		@sh scripts/verify.sh
74	
75	docs-check: ## Check that every make target mentioned in the docs exists
76		@rc=0; \
77		trap '$(TEST_COMPOSE) down --remove-orphans >/dev/null 2>&1' EXIT INT TERM; \
78		$(TEST_COMPOSE) run --rm --build tools /usr/local/bin/docscheck /repo || rc=1; \
79		exit $$rc
80	
81	scrub-check: ## Scan ai-sessions/ for secrets and personal data
82		@rc=0; \
83		trap '$(TEST_COMPOSE) down --remove-orphans >/dev/null 2>&1' EXIT INT TERM; \
84		$(TEST_COMPOSE) run --rm --build tools /usr/local/bin/scrub /repo/ai-sessions || rc=1; \
85		exit $$rc
86	
87	secrets-scan: ## Scan the git history and every committable file (ai-sessions/ included) with gitleaks
88		@sh scripts/secrets-scan.sh
89	
90	hooks: ## Install the git pre-commit hook (gitleaks secret scan) in this clone
91		git config core.hooksPath .githooks
92		@echo "pre-commit hook active: .githooks/pre-commit runs gitleaks in Docker on every commit"
93	
94	go-tidy: ## Run go mod tidy in a container (no host Go needed)
95		docker run --rm -v "$(CURDIR)/backend:/src" -w /src --user "$$(id -u):$$(id -g)" \
96			-e HOME=/tmp -e GOCACHE=/tmp/gocache -e GOMODCACHE=/tmp/gomod -e GOTOOLCHAIN=local \
97			$(GO_IMAGE) go mod tidy
98	
99	web-lock: ## Regenerate web/package-lock.json in a container (no host Node needed)
100		docker run --rm -v "$(CURDIR)/web:/app" -w /app --user "$$(id -u):$$(id -g)" \
101			-e HOME=/tmp -e npm_config_cache=/tmp/.npm -e npm_config_update_notifier=false \
102			$(NODE_IMAGE) npm install --package-lock-only --no-audit --no-fund
103	
104	psql: ## Open psql in the database as the migration (admin) role
105		$(COMPOSE) exec postgres psql -U scc_migrator -d scc
106	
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
12	# parses no JSON. Usage: make send-check CAMPAIGN=<id> (honours WEB_PORT).
13	# Exits 1 when a check fails, 2 on a bad argument.
14	set -u
15	
16	id=${1:-}
17	case $id in
18		????????-????-????-????-????????????) ;;
19		*)
20			echo "usage: make send-check CAMPAIGN=<campaign id>" >&2
21			exit 2
22			;;
23	esac
24	case $id in
25		*[!0-9a-f-]*)
26			echo "not a campaign id: $id" >&2
27			exit 2
28			;;
29	esac
30	
31	root=$(cd "$(dirname "$0")/.." && pwd)
32	base="http://127.0.0.1:${WEB_PORT:-8088}"
33	limit=100
34	
35	psql_at() {
36		docker compose -f "$root/compose.yaml" exec -T postgres psql -U scc_migrator -d scc -AtqF ' ' -v ON_ERROR_STOP=1 "$@"
37	}
38	
39	if ! stats=$(curl -fsS --max-time 10 "$base/api/campaigns/$id/stats"); then
40		echo "FAIL cannot read the dashboard numbers of $id" >&2
41		exit 1
42	fi
43	# The dashboard's sent per channel, parsed by jsonb in the container.
44	if ! dash=$(printf '%s\n' "SELECT coalesce(:'stats'::jsonb #>> '{channels,sms,sent}', '0') || ' ' ||
45		coalesce(:'stats'::jsonb #>> '{channels,email,sent}', '0')" | psql_at -v stats="$stats"); then
46		echo "FAIL cannot read the dashboard numbers" >&2
47		exit 1
48	fi
49	if ! rows=$({
50		printf '%s\n' "SELECT set_config('scc.check_campaign', :'id', false) \\g /dev/null"
51		cat "$root/backend/internal/testkit/send_check.sql"
52		printf ';\n'
53	} | psql_at -v id="$id"); then
54		echo "FAIL the provider query failed" >&2
55		exit 1
56	fi
57	if [ -z "$rows" ]; then
58		echo "FAIL campaign $id has no messages" >&2
59		exit 1
60	fi
61	
62	set -- $dash
63	dash_sms=${1:-0} dash_email=${2:-0}
64	
65	printf '%-6s %-24s %8s %10s %9s %9s %13s %9s %9s %8s %13s %8s\n' \
66		channel status messages dashboard accepted dup_addr double_accept requests attempts own_429 injected_429 peak_1s
67	fail=0
68	while read -r ch st total sent accepted dup dbl requests attempts own injected peak; do
69		[ -n "$ch" ] || continue
70		shown=$dash_sms
71		[ "$ch" = email ] && shown=$dash_email
72		printf '%-6s %-24s %8s %10s %9s %9s %13s %9s %9s %8s %13s %8s\n' \
73			"$ch" "$st" "$total" "$shown" "$accepted" "$dup" "$dbl" "$requests" "$attempts" "$own" "$injected" "$peak"
74		problems=""
75		case $st in completed*) ;; *) problems="$problems; still $st" ;; esac
76		[ "$shown" = "$sent" ] || problems="$problems; the dashboard shows $shown, the database $sent"
77		[ "$sent" = "$accepted" ] || problems="$problems; sent $sent but the provider accepted $accepted"
78		[ "$dup" = 0 ] || problems="$problems; $dup addresses accepted twice"
79		[ "$dbl" = 0 ] || problems="$problems; $dbl keys accepted twice"
80		[ "$own" = 0 ] || problems="$problems; $own own 429s (too fast)"
81		[ "$requests" = "$attempts" ] || problems="$problems; $requests provider requests but $attempts recorded attempts"
82		[ "$peak" -le "$limit" ] || problems="$problems; $peak requests in one second"
83		if [ -n "$problems" ]; then
84			echo "FAIL $ch${problems}"
85			fail=1
86		else
87			echo "ok   $ch: dashboard sent $shown = provider accepted $accepted; no duplicates; own 429s 0 (injected 429s $injected); peak $peak/s"
88		fi
89	done <<EOF
90	$rows
91	EOF
92	exit $fail
93	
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
11	-- rate_limited         the provider's own "too fast" 429s (must be 0)
12	-- fault_429            the provider's injected 429s (expected, shown apart)
13	-- peak                 most requests of the channel in any 1 s window while the
14	--                      campaign was sending, all campaigns together (≤ 100)
15	WITH c AS (
16	    SELECT id, status, send_started_at, coalesce(completed_at, clock.app_now()) AS ended_at
17	    FROM campaigns WHERE id = current_setting('scc.check_campaign')::uuid
18	), m AS (
19	    SELECT m.id::text AS key, m.channel, m.status FROM messages m JOIN c ON c.id = m.campaign_id
20	), msg AS (
21	    SELECT channel, count(*) AS total, count(*) FILTER (WHERE status = 'sent') AS sent FROM m GROUP BY channel
22	), acc AS (
23	    SELECT r.channel, count(*) AS accepted, count(*) - count(DISTINCT r.to_address) AS duplicate_addresses
24	    FROM mock_provider.reservations r JOIN m ON m.key = r.key
25	    WHERE r.status = 'accepted' GROUP BY r.channel
26	), lg AS (
27	    SELECT l.channel, l.key, l.outcome FROM mock_provider.request_log l JOIN m ON m.key = l.key
28	), log AS (
29	    SELECT channel, count(*) AS requests,
30	           count(*) FILTER (WHERE outcome = 'rate_limited') AS rate_limited,
31	           count(*) FILTER (WHERE outcome = 'fault_429') AS fault_429
32	    FROM lg GROUP BY channel
33	), dbl AS (
34	    SELECT channel, count(*) AS double_accepts FROM (
35	        SELECT channel, key FROM lg WHERE outcome IN ('accepted', 'timeout_after_accept')
36	        GROUP BY channel, key HAVING count(*) > 1) k
37	    GROUP BY channel
38	), att AS (
39	    SELECT a.channel, count(*) AS attempts FROM send_attempts a JOIN c ON c.id = a.campaign_id GROUP BY a.channel
40	), peak AS (
41	    SELECT channel, max(n) AS peak FROM (
42	        SELECT l.channel, count(*) OVER (PARTITION BY l.channel ORDER BY l.received_at
43	               RANGE BETWEEN CURRENT ROW AND interval '999999 microseconds' FOLLOWING) AS n
44	        FROM mock_provider.request_log l, c
45	        WHERE l.received_at >= c.send_started_at AND l.received_at <= c.ended_at) w
46	    GROUP BY channel
47	)
48	SELECT msg.channel, (SELECT status FROM c), msg.total, msg.sent,
49	       coalesce(acc.accepted, 0), coalesce(acc.duplicate_addresses, 0), coalesce(dbl.double_accepts, 0),
50	       coalesce(log.requests, 0), coalesce(att.attempts, 0),
51	       coalesce(log.rate_limited, 0), coalesce(log.fault_429, 0), coalesce(peak.peak, 0)
52	FROM msg
53	LEFT JOIN acc USING (channel) LEFT JOIN dbl USING (channel) LEFT JOIN log USING (channel)
54	LEFT JOIN att USING (channel) LEFT JOIN peak USING (channel)
55	ORDER BY msg.channel DESC
56	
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
372			cat "$work/check"
373		fi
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
212	}
213	.total td {
214	  font-weight: 600;
215	}
216	h4 {
217	  margin: 0.2rem 0;
218	}
219	ul,
220	p {
221	  margin: 0;
222	}
223	.muted {
224	  color: #616e7c;
225	  font-size: 0.85rem;
226	}
227	.finished {
228	  font-weight: 600;
229	}
230	</style>
231	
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
111	  gap: 0.6rem;
112	}
113	.muted {
114	  color: #616e7c;
115	  font-size: 0.85rem;
116	}
117	</style>
118	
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
39	    !approving.value &&
40	    !props.busy,
41	)
42	
43	function text(w: ReadyWarning): string {
44	  return w.source === 'segment' ? warningText(w as Warning) : contentWarningText(w as Warning)
45	}
46	
47	async function approve() {
48	  approving.value = true
49	  try {
50	    await store.approve(
51	      warnings.value.map((w) => w.id),
52	      trimSpace(note.value),
53	    )
54	    error.value = null
55	  } catch (e) {
56	    error.value = toApiError(e)
57	  } finally {
58	    approving.value = false
59	  }
60	}
61	</script>
62	
63	<template>
64	  <section
65	    v-if="d"
66	    class="card"
67	    data-test="approval"
68	  >
69	    <h2>Onay</h2>
70	    <template v-if="d.status === 'draft' && readiness">
71	      <ul
72	        v-if="blockers.length"
73	        class="blockers"
74	        data-test="blockers"
75	      >
76	        <li
77	          v-for="b in blockers"
78	          :key="b.code"
79	        >
80	          {{ errorMessage(b.code, b.params) }}
81	          <ul v-if="b.errors?.length">
82	            <li
83	              v-for="(e, i) in b.errors"
84	              :key="i"
85	            >
86	              {{ fieldMessage(e.code, e.params) }}
87	            </li>
88	          </ul>
89	        </li>
90	      </ul>
91	      <div
92	        v-if="warnings.length"
93	        class="acks"
94	        data-test="ack-list"
95	      >
96	        <p>Onaylamadan önce her uyarıyı tek tek kabul edin:</p>
97	        <label
98	          v-for="w in warnings"
99	          :key="w.id"
100	        >
101	          <input
102	            v-model="acks"
103	            type="checkbox"
104	            :value="w.id"
105	            :data-test="`ack-${w.code}`"
106	          >
107	          {{ text(w) }}
108	        </label>
109	        <label class="note">
110	          Gerekçe
111	          <textarea
112	            v-model="note"
113	            rows="2"
114	            data-test="approval-note"
115	          />
116	          <span
117	            class="count"
118	            :class="{ over: noteLength > noteMax }"
119	            data-test="note-count"
120	          >{{ noteLength }} / {{ noteMax }}</span>
121	        </label>
122	      </div>
123	      <ErrorBanner :error="error" />
124	      <div>
125	        <button
126	          type="button"
127	          :disabled="!canApprove"
128	          data-test="approve"
129	          @click="approve"
130	        >
131	          Onayla
132	        </button>
133	      </div>
134	    </template>
135	    <div
136	      v-else-if="d.status === 'approved' && d.approval"
137	      data-test="approved"
138	    >
139	      <p>
140	        Onaylandı: {{ new Date(d.approval.approved_at).toLocaleString('tr-TR') }} · {{ d.approval.approved_by }}
141	      </p>
142	      <ul v-if="d.approval.accepted_warnings.length">
143	        <li
144	          v-for="w in d.approval.accepted_warnings"
145	          :key="w.id"
146	        >
147	          Kabul edildi: {{ text(w) }}
148	        </li>
149	      </ul>
150	      <p v-if="d.approval.note">
151	        Gerekçe: {{ d.approval.note }}
152	      </p>
153	      <p class="muted">
154	        Bir düzenleme onayı kaldırır; gönderim için yeniden onay gerekir.
155	      </p>
156	      <SendDialog :busy="props.busy" />
157	    </div>
158	  </section>
159	</template>
160	
161	<style scoped>
162	.card {
163	  background: #fff;
164	  border: 1px solid #e4e7eb;
165	  border-radius: 8px;
166	  padding: 1rem 1.2rem;
167	  margin: 1rem 0;
168	  display: grid;
169	  gap: 0.7rem;
170	}
171	.card h2 {
172	  margin: 0;
173	  font-size: 1.1rem;
174	}
175	.blockers {
176	  margin: 0;
177	  color: #ab091e;
178	}
179	.acks {
180	  display: grid;
181	  gap: 0.4rem;
182	  padding: 0.6rem 0.8rem;
183	  background: #fffbea;
184	  border: 1px solid #f0d27a;
185	  border-radius: 6px;
186	}
187	.acks p {
188	  margin: 0;
189	  font-weight: 600;
190	}
191	.note {
192	  display: grid;
193	  gap: 0.25rem;
194	}
195	.count {
196	  justify-self: end;
197	  color: #616e7c;
198	  font-size: 0.8rem;
199	  font-variant-numeric: tabular-nums;
200	}
201	.count.over {
202	  color: #ab091e;
203	  font-weight: 600;
204	}
205	textarea {
206	  font: inherit;
207	  padding: 0.4rem;
208	}
209	p {
210	  margin: 0;
211	}
212	.muted {
213	  color: #616e7c;
214	  font-size: 0.85rem;
215	}
216	</style>
217	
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
11	  Preview,
12	  SegmentInput,
13	  SendResult,
14	} from '../api/types'
15	
16	/** A content generation as the page follows it (R7b–d). */
17	export interface ContentRun {
18	  status: 'idle' | 'waiting' | 'streaming' | 'done' | 'error'
19	  /** The call whose text is shown; a new one clears the draft. */
20	  attempt: number
21	  draft: ContentTexts
22	  /** Discarded drafts: the call, why, and the field errors (no raw text). */
23	  discarded: { n: number; reason: string; errors: FieldError[] }[]
24	  error: ApiError | null
25	}
26	
27	export const emptyTexts = (): ContentTexts => ({ sms_text: '', email_subject: '', email_body: '' })
28	
29	export interface CampaignChanges {
30	  brief?: string
31	  channels?: ChannelName[]
32	  cta_url?: string
33	}
34	
35	// The open campaign. Every edit sends the version the user saw; a stale
36	// version comes back as VERSION_CONFLICT instead of overwriting (S7).
37	export const useCampaignStore = defineStore('campaign', () => {
38	  const detail = ref<CampaignDetail | null>(null)
39	  const loading = ref(false)
40	  const error = ref<ApiError | null>(null)
41	
42	  async function load(id: string): Promise<void> {
43	    loading.value = true
44	    try {
45	      detail.value = (await request<CampaignDetail>(`/api/campaigns/${id}`)).data
46	      error.value = null
47	    } catch (e) {
48	      detail.value = null
49	      error.value = toApiError(e)
50	    } finally {
51	      loading.value = false
52	    }
53	  }
54	
55	  async function patch(changes: CampaignChanges): Promise<void> {
56	    const current = detail.value
57	    if (!current) return
58	    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}`, {
59	      method: 'PATCH',
60	      body: changes,
61	      ifMatch: current.version,
62	    })
63	    detail.value = r.data
64	  }
65	
66	  // Re-reads the campaign without touching the loading and error state, to
67	  // follow a generation running in another tab. A failure keeps the current
68	  // view; the next refresh tries again.
69	  async function refresh(): Promise<void> {
70	    const current = detail.value
71	    if (!current) return
72	    try {
73	      detail.value = (await request<CampaignDetail>(`/api/campaigns/${current.id}`)).data
74	    } catch {
75	      // keep what is shown
76	    }
77	  }
78	
79	  // The LLM turns the brief into the audience rule (R2). The version the
80	  // user saw goes along: an edit made meanwhile wins (D13).
81	  const generating = ref(false)
82	  async function generateSegment(): Promise<void> {
83	    const current = detail.value
84	    if (!current || generating.value) return
85	    generating.value = true
86	    try {
87	      const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/segment`, {
88	        method: 'POST',
89	        body: {},
90	        ifMatch: current.version,
91	      })
92	      detail.value = r.data
93	    } finally {
94	      generating.value = false
95	    }
96	  }
97	
98	  // Values corrected by a person go through the same validator (Y7, R5c).
99	  async function putSegment(input: SegmentInput): Promise<void> {
100	    const current = detail.value
101	    if (!current) return
102	    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/segment`, {
103	      method: 'PUT',
104	      body: input,
105	      ifMatch: current.version,
106	    })
107	    detail.value = r.data
108	  }
109	
110	  const idleRun = (): ContentRun => ({ status: 'idle', attempt: 0, draft: emptyTexts(), discarded: [], error: null })
111	  const content = ref<ContentRun>(idleRun())
112	
113	  // Streams the content generation (R7): the draft fills as the model writes;
114	  // a discarded draft is cleared; only the validated result replaces the
115	  // campaign (R7c). Without a terminal event the stream broke (NETWORK).
116	  async function generateContent(): Promise<void> {
117	    const current = detail.value
118	    const run = content.value
119	    if (!current || run.status === 'waiting' || run.status === 'streaming') return
120	    content.value = { status: 'waiting', attempt: 1, draft: emptyTexts(), discarded: [], error: null }
121	    let ended = false
122	    try {
123	      await postSSE(`/api/campaigns/${current.id}/content`, { body: {}, ifMatch: current.version }, (e) => {
124	        const data = JSON.parse(e.data) as Record<string, unknown>
125	        const r = content.value
126	        const n = Number(data.n ?? 0)
127	        switch (e.event) {
128	          case 'attempt':
129	            if (n > r.attempt) {
130	              r.attempt = n
131	              r.draft = emptyTexts()
132	              r.status = 'waiting'
133	            }
134	            break
135	          case 'field_delta':
136	            if (n === r.attempt || n === 0) {
137	              const field = data.field as ContentField
138	              if (field in r.draft) r.draft[field] += String(data.text ?? '')
139	              r.status = 'streaming'
140	            }
141	            break
142	          case 'draft_discarded':
143	            r.discarded.push({ n, reason: String(data.reason ?? ''), errors: (data.errors as FieldError[] | null) ?? [] })
144	            if (n === r.attempt) r.draft = emptyTexts()
145	            break
146	          case 'result':
147	            detail.value = data as unknown as CampaignDetail
148	            r.status = 'done'
149	            ended = true
150	            break
151	          case 'error':
152	            r.status = 'error'
153	            r.error = errorFromEvent(data)
154	            ended = true
155	            break
156	        }
157	      })
158	      if (!ended) {
159	        content.value.status = 'error'
160	        content.value.error = new ApiError(0, 'NETWORK', 'the stream ended early')
161	      }
162	    } catch (e) {
163	      content.value.status = 'error'
164	      content.value.error = toApiError(e)
165	    }
166	  }
167	
168	  /**
169	   * "Tekrar dene" after a failed generation reads the campaign first (R39c,
170	   * D13). True when the fresh campaign is the answer: the failure was a
171	   * version conflict, or a broken stream had saved its result after all; the
172	   * error is cleared then. False when a new generation should start: it goes
173	   * with the version just read.
174	   */
175	  async function refreshForContentRetry(): Promise<boolean> {
176	    const failed = content.value.error?.code
177	    const before = detail.value?.content?.id ?? null
178	    await refresh()
179	    if (failed === 'VERSION_CONFLICT' || (detail.value?.content?.id ?? null) !== before) {
180	      content.value = idleRun()
181	      return true
182	    }
183	    return false
184	  }
185	
186	  // One Idempotency-Key per action, kept until the action succeeds: a retry
187	  // after a lost answer repeats the same request and gets the server's first
188	  // answer instead of acting twice (R39b, D13).
189	  const actionKeys = new Map<string, string>()
190	  function actionKey(action: string): string {
191	    let key = actionKeys.get(action)
192	    if (!key) {
193	      key = newIdempotencyKey()
194	      actionKeys.set(action, key)
195	    }
196	    return key
197	  }
198	
199	  // Approval locks the campaign at the version the person saw; every
200	  // warning is accepted by its id, with the reason (R13, R13g).
201	  async function approve(acks: string[], note: string): Promise<void> {
202	    const current = detail.value
203	    if (!current) return
204	    const body = note === '' ? { acks } : { acks, note }
205	    const action = `approve:${current.id}:${current.version}:${JSON.stringify(body)}`
206	    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/approve`, {
207	      method: 'POST',
208	      body,
209	      ifMatch: current.version,
210	      idempotencyKey: actionKey(action),
211	    })
212	    actionKeys.delete(action)
213	    detail.value = r.data
214	  }
215	
216	  // Send queues the approved campaign (R14a); the page reads it again for the
217	  // dashboard.
218	  async function send(): Promise<SendResult | null> {
219	    const current = detail.value
220	    if (!current) return null
221	    const action = `send:${current.id}:${current.version}`
222	    const r = await request<SendResult>(`/api/campaigns/${current.id}/send`, {
223	      method: 'POST',
224	      body: {},
225	      ifMatch: current.version,
226	      idempotencyKey: actionKey(action),
227	    })
228	    actionKeys.delete(action)
229	    await refresh()
230	    return r.data
231	  }
232	
233	  // Texts written or edited by a person go through the same checks (R11).
234	  async function putContent(texts: ContentTexts): Promise<void> {
235	    const current = detail.value
236	    if (!current) return
237	    const r = await request<CampaignDetail>(`/api/campaigns/${current.id}/content`, {
238	      method: 'PUT',
239	      body: texts,
240	      ifMatch: current.version,
241	    })
242	    detail.value = r.data
243	  }
244	
245	  async function loadPreview(userId?: number): Promise<Preview> {
246	    const current = detail.value
247	    if (!current) throw new ApiError(0, 'NOT_FOUND', 'no campaign')
248	    const q = userId ? `?user_id=${userId}` : ''
249	    return (await request<Preview>(`/api/campaigns/${current.id}/preview${q}`)).data
250	  }
251	
252	  return {
253	    detail, loading, error, load, refresh, patch,
254	    generating, generateSegment, putSegment,
255	    content, generateContent, refreshForContentRetry, putContent, loadPreview,
256	    approve, send,
257	  }
258	})
259	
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
5		"strconv"
6		"strings"
7		"sync"
8		"time"
9	
10		"github.com/jackc/pgx/v5"
11	
12		"scc/internal/apperr"
13		"scc/internal/content"
14		"scc/internal/ids"
15		"scc/internal/llm"
16		"scc/internal/segment"
17		"scc/internal/textx"
18	)
19	
20	// MessageConfig is what rendering needs beyond the campaign: the SMS footer
21	// (Y25) and the unsubscribe link (D15).
22	type MessageConfig struct {
23		SMSFooter      string
24		PublicBaseURL  string
25		UnsubscribeKey string
26	}
27	
28	// ContentMaxTokens bounds the content answer, thinking included (phase 4
29	// plan, decision 6).
30	const ContentMaxTokens = 64000
31	
32	// ContentVersion is one immutable content_versions row. Warnings are computed
33	// against the current brief and link whenever the campaign is read; the row
34	// keeps the ones of its own time for audit.
35	type ContentVersion struct {
36		ID        string            `json:"id"`
37		Seq       int               `json:"seq"`
38		Source    string            `json:"source"`
39		LLMCallID *string           `json:"-"`
40		Content   content.Content   `json:"content"`
41		Warnings  []content.Warning `json:"warnings"`
42		Lengths   ContentLengths    `json:"lengths"`
43		Digest    string            `json:"digest"`
44		LLM       *LLMInfo          `json:"llm,omitempty"`
45		CreatedAt time.Time         `json:"created_at"`
46	}
47	
48	// ContentLengths are the worst-case lengths of the three texts (Y4).
49	type ContentLengths struct {
50		SMS     int `json:"sms"`
51		Subject int `json:"subject"`
52		Body    int `json:"body"`
53	}
54	
55	// ContentEnv tells the editor how the server measures (Y4): the footer and,
56	// per channel, the longest value of each variable in the audience.
57	type ContentEnv struct {
58		SMSFooter string             `json:"sms_footer"`
59		Variables []content.Variable `json:"variables"`
60		Bounds    struct {
61			SMS   content.Bounds `json:"sms"`
62			Email content.Bounds `json:"email"`
63		} `json:"bounds"`
64	}
65	
66	func newContentEnv(env content.Env) *ContentEnv {
67		e := &ContentEnv{SMSFooter: env.Footer, Variables: content.Variables}
68		e.Bounds.SMS, e.Bounds.Email = env.SMS, env.Email
69		return e
70	}
71	
72	var (
73		smsChannel, _   = segment.ChannelByName("sms")
74		emailChannel, _ = segment.ChannelByName("email")
75	)
76	
77	// contentEnv measures the audience of a rule: the longest value of every
78	// variable among the people each channel reaches (Y4).
79	func (s *Service) contentEnv(ctx context.Context, q Query, r segment.Rule) (content.Env, error) {
80		sms, err := variableBounds(ctx, q, r, smsChannel)
81		if err != nil {
82			return content.Env{}, err
83		}
84		email, err := variableBounds(ctx, q, r, emailChannel)
85		if err != nil {
86			return content.Env{}, err
87		}
88		return content.Env{Footer: s.messages.SMSFooter, SMS: sms, Email: email}, nil
89	}
90	
91	// ContentJob is a content generation in progress: StartContent took the
92	// lease, Run streams the step and writes the result, Close releases the
93	// lease if Run did not.
94	type ContentJob struct {
95		s        *Service
96		id       string
97		version  int
98		token    string
99		lease    lease
100		audience string
101		env      content.Env
102	
103		mu       sync.Mutex
104		released bool
105	}
106	
107	// StartContent does every check that can fail before the stream starts: a
108	// stale version, a running generation, a missing audience (409s) (R7, R33d).
109	func (s *Service) StartContent(ctx context.Context, id string, version int) (*ContentJob, error) {
110		if !ids.Valid(id) {
111			return nil, notFound()
112		}
113		if s.runner == nil {
114			return nil, apperr.New(apperr.LLMUnavailable, "no LLM is configured")
115		}
116		token := ids.New()
117		l, err := acquireLease(ctx, s.db, id, version, token)
118		if err != nil {
119			return nil, err
120		}
121		j := &ContentJob{s: s, id: id, version: version, token: token, lease: l}
122		if l.segmentVersionID == nil {
123			j.Close()
124			return nil, apperr.New(apperr.SegmentRequired, "content needs an audience first")
125		}
126		sv, err := getSegmentVersion(ctx, s.db, *l.segmentVersionID)
127		if err == nil {
128			j.env, err = s.contentEnv(ctx, s.db, sv.Rule)
129		}
130		if err != nil {
131			j.Close()
132			return nil, err
133		}
134		j.audience = audienceSummary(sv.Rule)
135		return j, nil
136	}
137	
138	// Run streams the content step to obs and stores a valid result with a CAS
139	// on the version and the lease (D13). A failure saves nothing (R7d).
140	func (j *ContentJob) Run(ctx context.Context, obs llm.Observer) (Detail, error) {
141		step := ContentStep(j.env, j.lease.brief, j.audience, j.lease.channels, obs)
142		res, err := j.s.runner.Run(ctx, step, j.s.recorder(j.id))
143		if err != nil {
144			j.Close()
145			return Detail{}, llmError(err)
146		}
147		c, _ := res.Value.(content.Content)
148		callID := res.CallID
149		cv := ContentVersion{ID: ids.New(), Source: "llm", LLMCallID: &callID, Content: c}
150		var d Detail
151		err = pgx.BeginFunc(ctx, j.s.db, func(tx pgx.Tx) error {
152			if _, err := editLeased(ctx, tx, j.id, j.version, j.token, []assign{setContentVersion(cv.ID)}); err != nil {
153				return err
154			}
155			warnings := content.Warnings(j.lease.brief, j.lease.cta, j.lease.channels, c)
156			if err := insertContentVersion(ctx, tx, j.id, &cv, warnings); err != nil {
157				return err
158			}
159			var err error
160			d, err = j.s.detail(ctx, tx, j.id)
161			return err
162		})
163		if err != nil {
164			j.Close()
165			return Detail{}, err
166		}
167		j.mu.Lock()
168		j.released = true // the CAS released the lease
169		j.mu.Unlock()
170		return d, nil
171	}
172	
173	// Close releases the lease if the job still holds it; it is safe to call
174	// more than once.
175	func (j *ContentJob) Close() {
176		j.mu.Lock()
177		defer j.mu.Unlock()
178		if j.released {
179			return
180		}
181		j.released = true
182		j.s.release(context.Background(), j.id, j.token)
183	}
184	
185	// PutContent stores texts written or edited by a person (R11) after the same
186	// checks as LLM output, in the worst case of the current audience.
187	func (s *Service) PutContent(ctx context.Context, id string, version int, in content.Content) (Detail, error) {
188		if !ids.Valid(id) {
189			return Detail{}, notFound()
190		}
191		c, err := get(ctx, s.db, id)
192		if err != nil {
193			return Detail{}, err
194		}
195		if c.SegmentVersionID == nil {
196			return Detail{}, apperr.New(apperr.SegmentRequired, "content needs an audience first")
197		}
198		sv, err := getSegmentVersion(ctx, s.db, *c.SegmentVersionID)
199		if err != nil {
200			return Detail{}, err
201		}
202		env, err := s.contentEnv(ctx, s.db, sv.Rule)
203		if err != nil {
204			return Detail{}, err
205		}
206		canon, issues := content.Check(in, env)
207		if len(issues) > 0 {
208			return Detail{}, apperr.New(apperr.ContentInvalid, "the content is invalid").WithFields(Fields(issues))
209		}
210		cv := ContentVersion{ID: ids.New(), Source: "human", Content: canon}
211		var d Detail
212		err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
213			if _, err := edit(ctx, tx, id, version, []assign{setContentVersion(cv.ID)}); err != nil {
214				return err
215			}
216			if err := insertContentVersion(ctx, tx, id, &cv, content.Warnings(c.Brief, c.CTAURL, c.Channels, canon)); err != nil {
217				return err
218			}
219			var err error
220			d, err = s.detail(ctx, tx, id)
221			return err
222		})
223		return d, err
224	}
225	
226	// Preview is the content rendered for one recipient and in the worst case
227	// (R10f).
228	type Preview struct {
229		WorstCase  Rendered    `json:"worst_case"`
230		Recipient  *Rendered   `json:"recipient"`
231		Recipients []Recipient `json:"recipients"`
232	}
233	
234	// Rendered is what a recipient would get. SMS includes the footer; the
235	// e-mail body includes the campaign link and the unsubscribe line, which
236	// BodyLen does not count (R9e).
237	type Rendered struct {
238		UserID       int64  `json:"user_id,omitempty"`
239		SMS          string `json:"sms"`
240		SMSLength    int    `json:"sms_length"`
241		EmailSubject string `json:"email_subject"`
242		EmailBody    string `json:"email_body"`
243		SubjectLen   int    `json:"subject_length"`
244		BodyLen      int    `json:"body_length"`
245	}
246	
247	// Recipient is one selectable recipient of the preview: no address.
248	type Recipient struct {
249		ID        int64  `json:"id"`
250		FirstName string `json:"first_name"`
251		LastName  string `json:"last_name"`
252	}
253	
254	// Preview renders the campaign's content (R10f): in the worst case of the
255	// audience, and for one recipient of it when userID is set.
256	func (s *Service) Preview(ctx context.Context, id string, userID int64) (Preview, error) {
257		if !ids.Valid(id) {
258			return Preview{}, notFound()
259		}
260		c, err := get(ctx, s.db, id)
261		if err != nil {
262			return Preview{}, err
263		}
264		if c.ContentVersionID == nil {
265			return Preview{}, apperr.New(apperr.ContentRequired, "the campaign has no content yet")
266		}
267		if c.SegmentVersionID == nil {
268			return Preview{}, apperr.New(apperr.SegmentRequired, "the campaign has no audience yet")
269		}
270		sv, err := getSegmentVersion(ctx, s.db, *c.SegmentVersionID)
271		if err != nil {
272			return Preview{}, err
273		}
274		cv, err := getContentVersion(ctx, s.db, *c.ContentVersionID)
275		if err != nil {
276			return Preview{}, err
277		}
278		var p Preview
279		smsWorst, err := longestValues(ctx, s.db, sv.Rule, smsChannel)
280		if err != nil {
281			return p, err
282		}
283		emailWorst, err := longestValues(ctx, s.db, sv.Rule, emailChannel)
284		if err != nil {
285			return p, err
286		}
287		sample, err := s.unsubscribeURL(ctx, c.ID, 0)
288		if err != nil {
289			return p, err
290		}
291		p.WorstCase = s.render(c, cv.Content, smsWorst, emailWorst, sample, true, true)
292		if p.Recipients, err = recipients(ctx, s.db, sv.Rule, c.Channels); err != nil {
293			return p, err
294		}
295		if userID > 0 {
296			r, err := recipient(ctx, s.db, sv.Rule, c, userID)
297			if err != nil {
298				return p, err
299			}
300			url, err := s.unsubscribeURL(ctx, c.ID, userID)
301			if err != nil {
302				return p, err
303			}
304			out := s.render(c, cv.Content, r.values, r.values, url, r.sms, r.email)
305			out.UserID = userID
306			p.Recipient = &out
307		}
308		return p, nil
309	}
310	
311	func (s *Service) render(c Campaign, tpl content.Content, smsValues, emailValues map[string]string, unsubscribe string, sms, email bool) Rendered {
312		var out Rendered
313		if sms && contains(c.Channels, "sms") {
314			out.SMS = content.SMS(content.Render(tpl.SMSText, smsValues), s.messages.SMSFooter)
315			out.SMSLength = textx.Len(out.SMS)
316		}
317		if email && contains(c.Channels, "email") {
318			out.EmailSubject = content.Render(tpl.EmailSubject, emailValues)
319			body := content.Render(tpl.EmailBody, emailValues)
320			out.EmailBody = content.EmailBody(body, c.CTAURL, unsubscribe)
321			out.SubjectLen, out.BodyLen = textx.Len(out.EmailSubject), textx.Len(body)
322		}
323		return out
324	}
325	
326	// unsubscribeURL is the link the e-mail of a recipient will carry: the
327	// message id is the one the worker's expansion will create (D3, D15).
328	func (s *Service) unsubscribeURL(ctx context.Context, campaignID string, userID int64) (string, error) {
329		var messageID string
330		if err := s.db.QueryRow(ctx, `SELECT message_id($1, 'email', $2)::text`, campaignID, userID).Scan(&messageID); err != nil {
331			return "", err
332		}
333		return content.UnsubscribeURL(s.messages.PublicBaseURL, s.messages.UnsubscribeKey, messageID), nil
334	}
335	
336	func contains(list []string, s string) bool {
337		for _, v := range list {
338			if v == s {
339				return true
340			}
341		}
342		return false
343	}
344	
345	// ContentStep is the content.v1 step for a campaign: the prompt, the schema,
346	// the JSON envelope (the brief as data, the limits, the variables with their
347	// longest values, the footer) and the validator every answer must pass.
348	// Nothing about a recipient reaches the model (R30d).
349	func ContentStep(env content.Env, brief, audience string, channels []string, obs llm.Observer) llm.Step {
350		vars := make([]envVariable, len(content.Variables))
351		for i, v := range content.Variables {
352			n := max(env.SMS[v.Name], env.Email[v.Name], textx.Len(v.Fallback))
353			vars[i] = envVariable{Name: v.Name, MaxLength: n}
354		}
355		return llm.Step{
356			Name:          "content",
357			PromptVersion: llm.PromptContentV1,
358			System:        llm.Prompt(llm.PromptContentV1),
359			Schema:        content.APISchema(),
360			MaxTokens:     ContentMaxTokens,
361			Envelope: func(r *llm.Repair) (string, error) {
362				e := contentEnvelope{
363					Brief: brief, Audience: audience, Channels: channels, Variables: vars, SMSFooter: env.Footer,
364					Limits: map[string]int{"sms_text": content.SMSLimit, "email_subject": content.SubjectLimit, "email_body": content.BodyLimit},
365				}
366				if r != nil {
367					e.Repair = &repairInput{Round: r.Round, PreviousOutput: r.PreviousOutput, Errors: r.Issues}
368				}
369				return marshalEnvelope(e)
370			},
371			Validate: func(out string) llm.Verdict {
372				c, issues := content.Validate([]byte(out), env)
373				if len(issues) > 0 {
374					return llm.Verdict{Issues: issues}
375				}
376				return llm.Verdict{Value: c}
377			},
378			Observer: obs,
379		}
380	}
381	
382	type contentEnvelope struct {
383		Brief     string         `json:"brief"`
384		Audience  string         `json:"audience"`
385		Channels  []string       `json:"channels"`
386		Limits    map[string]int `json:"limits"`
387		Variables []envVariable  `json:"variables"`
388		SMSFooter string         `json:"sms_footer"`
389		Repair    *repairInput   `json:"repair,omitempty"`
390	}
391	
392	type envVariable struct {
393		Name      string `json:"name"`
394		MaxLength int    `json:"max_length"`
395	}
396	
397	// audienceSummary describes a rule for the model, without any recipient.
398	func audienceSummary(r segment.Rule) string {
399		parts := make([]string, 0, len(r.Conditions))
400		for _, c := range r.Conditions {
401			switch {
402			case len(c.Values) > 0:
403				parts = append(parts, c.Field+" "+c.Op+" ["+strings.Join(c.Values, ", ")+"]")
404			case c.Value != nil && c.WindowDays != nil:
405				parts = append(parts, c.Field+" "+c.Op+" "+strconv.Itoa(*c.Value)+" in the last "+strconv.Itoa(*c.WindowDays)+" days")
406			}
407		}
408		return strings.Join(parts, "; ")
409	}
410	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/content_repo.go"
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
7		"strings"
8		"time"
9	
10		"github.com/jackc/pgx/v5"
11	
12		"scc/internal/apperr"
13		"scc/internal/content"
14		"scc/internal/segment"
15		"scc/internal/textx"
16	)
17	
18	// The audience queries below use the segment compiler's condition (bound
19	// parameters only, D5) and a channel's reachability filter, the same pair
20	// the counts and the send use.
21	
22	func appNow(ctx context.Context, q Query) (time.Time, error) {
23		var t time.Time
24		if err := q.QueryRow(ctx, "SELECT clock.app_now()").Scan(&t); err != nil {
25			return t, fmt.Errorf("read clock: %w", err)
26		}
27		return t, nil
28	}
29	
30	// variableBounds is the longest value of every variable among the people a
31	// channel reaches (Y4).
32	func variableBounds(ctx context.Context, q Query, r segment.Rule, ch segment.Channel) (content.Bounds, error) {
33		asOf, err := appNow(ctx, q)
34		if err != nil {
35			return nil, err
36		}
37		b := &segment.Builder{}
38		where := segment.Where(b, r, asOf)
39		var first, last, city int
40		err = q.QueryRow(ctx, `SELECT coalesce(max(char_length(u.first_name)), 0), coalesce(max(char_length(u.last_name)), 0),
41			coalesce(max(char_length(ct.display)), 0)
42			FROM users u LEFT JOIN cities ct ON ct.code = u.city_code
43			WHERE `+where+` AND `+ch.Reachable(), b.Args()...).Scan(&first, &last, &city)
44		if err != nil {
45			return nil, fmt.Errorf("variable bounds: %w", err)
46		}
47		return content.Bounds{"first_name": first, "last_name": last, "city": city}, nil
48	}
49	
50	// longestValues are the values of the worst case: the longest of each
51	// variable in a channel's audience, or "" where the fallback is longer (an
52	// empty value renders as the fallback).
53	func longestValues(ctx context.Context, q Query, r segment.Rule, ch segment.Channel) (map[string]string, error) {
54		asOf, err := appNow(ctx, q)
55		if err != nil {
56			return nil, err
57		}
58		b := &segment.Builder{}
59		longest := func(expr, join string) string {
60			return `coalesce((SELECT ` + expr + ` FROM users u ` + join + ` WHERE ` + segment.Where(b, r, asOf) +
61				` AND ` + ch.Reachable() + ` ORDER BY char_length(` + expr + `) DESC, u.id LIMIT 1), '')`
62		}
63		sql := `SELECT ` + longest("u.first_name", "") + `, ` + longest("u.last_name", "") + `, ` +
64			longest("ct.display", "JOIN cities ct ON ct.code = u.city_code")
65		var first, last, city string
66		if err := q.QueryRow(ctx, sql, b.Args()...).Scan(&first, &last, &city); err != nil {
67			return nil, fmt.Errorf("longest values: %w", err)
68		}
69		values := map[string]string{"first_name": first, "last_name": last, "city": city}
70		for _, v := range content.Variables {
71			if textx.Len(values[v.Name]) < textx.Len(v.Fallback) {
72				values[v.Name] = ""
73			}
74		}
75		return values, nil
76	}
77	
78	func reachableOn(channels []string) string {
79		var parts []string
80		for _, name := range channels {
81			if ch, ok := segment.ChannelByName(name); ok {
82				parts = append(parts, "("+ch.Reachable()+")")
83			}
84		}
85		return "(" + strings.Join(parts, " OR ") + ")"
86	}
87	
88	// recipients are the first 20 people the campaign reaches, for the preview
89	// picker; only names, no address.
90	func recipients(ctx context.Context, q Query, r segment.Rule, channels []string) ([]Recipient, error) {
91		asOf, err := appNow(ctx, q)
92		if err != nil {
93			return nil, err
94		}
95		b := &segment.Builder{}
96		where := segment.Where(b, r, asOf)
97		rows, err := q.Query(ctx, `SELECT u.id, u.first_name, u.last_name FROM users u
98			WHERE `+where+` AND `+reachableOn(channels)+` ORDER BY u.id LIMIT 20`, b.Args()...)
99		if err != nil {
100			return nil, fmt.Errorf("preview recipients: %w", err)
101		}
102		return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Recipient, error) {
103			var p Recipient
104			err := row.Scan(&p.ID, &p.FirstName, &p.LastName)
105			return p, err
106		})
107	}
108	
109	type recipientRow struct {
110		values     map[string]string
111		sms, email bool
112	}
113	
114	// recipient reads one person of the audience; anyone else is not found.
115	func recipient(ctx context.Context, q Query, r segment.Rule, c Campaign, userID int64) (recipientRow, error) {
116		asOf, err := appNow(ctx, q)
117		if err != nil {
118			return recipientRow{}, err
119		}
120		b := &segment.Builder{}
121		where := segment.Where(b, r, asOf)
122		uid := b.Arg(userID)
123		var (
124			first, last, city string
125			sms, email        bool
126		)
127		err = q.QueryRow(ctx, `SELECT u.first_name, u.last_name, coalesce(ct.display, ''),
128			(`+smsChannel.Reachable()+`), (`+emailChannel.Reachable()+`)
129			FROM users u LEFT JOIN cities ct ON ct.code = u.city_code
130			WHERE u.id = `+uid+` AND `+where, b.Args()...).Scan(&first, &last, &city, &sms, &email)
131		notInAudience := apperr.New(apperr.NotFound, "the recipient is not in the campaign's audience")
132		if errors.Is(err, pgx.ErrNoRows) {
133			return recipientRow{}, notInAudience
134		}
135		if err != nil {
136			return recipientRow{}, fmt.Errorf("preview recipient: %w", err)
137		}
138		row := recipientRow{
139			values: map[string]string{"first_name": first, "last_name": last, "city": city},
140			sms:    sms && contains(c.Channels, "sms"),
141			email:  email && contains(c.Channels, "email"),
142		}
143		if !row.sms && !row.email {
144			return recipientRow{}, notInAudience
145		}
146		return row, nil
147	}
148	
149	// insertContentVersion appends a version; the caller's edit holds the row
150	// lock, so seq cannot collide. warnings are the ones of this moment (audit).
151	func insertContentVersion(ctx context.Context, tx pgx.Tx, campaignID string, v *ContentVersion, warnings []content.Warning) error {
152		v.Digest = content.Digest(v.Content)
153		err := tx.QueryRow(ctx,
154			`INSERT INTO content_versions (id, campaign_id, seq, sms_text, email_subject, email_body, source, llm_call_id, warnings, digest)
155			 SELECT $1, $2, coalesce(max(seq), 0) + 1, $3, $4, $5, $6, $7, $8, $9 FROM content_versions WHERE campaign_id = $2
156			 RETURNING seq, created_at`,
157			v.ID, campaignID, v.Content.SMSText, v.Content.EmailSubject, v.Content.EmailBody, v.Source, v.LLMCallID,
158			warnings, v.Digest).Scan(&v.Seq, &v.CreatedAt)
159		if err != nil {
160			return fmt.Errorf("insert content version: %w", err)
161		}
162		return nil
163	}
164	
165	func getContentVersion(ctx context.Context, q Query, id string) (ContentVersion, error) {
166		var (
167			v                            ContentVersion
168			attempt                      *int
169			provider, model, servedModel *string
170			fallbackUsed                 *bool
171		)
172		err := q.QueryRow(ctx,
173			`SELECT cv.id::text, cv.seq, cv.source, cv.llm_call_id::text, cv.sms_text, cv.email_subject, cv.email_body,
174			        cv.digest, cv.created_at, lc.attempt, lc.provider, lc.model, lc.served_model, lc.fallback_used
175			 FROM content_versions cv LEFT JOIN llm_calls lc ON lc.id = cv.llm_call_id
176			 WHERE cv.id = $1`, id).
177			Scan(&v.ID, &v.Seq, &v.Source, &v.LLMCallID, &v.Content.SMSText, &v.Content.EmailSubject, &v.Content.EmailBody,
178				&v.Digest, &v.CreatedAt, &attempt, &provider, &model, &servedModel, &fallbackUsed)
179		if err != nil {
180			return ContentVersion{}, fmt.Errorf("read content version: %w", err)
181		}
182		if attempt != nil {
183			v.LLM = &LLMInfo{Attempts: *attempt, Provider: deref(provider), Model: deref(model),
184				ServedModel: deref(servedModel), FallbackUsed: fallbackUsed != nil && *fallbackUsed}
185		}
186		return v, nil
187	}
188	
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
16		"scc/internal/segment"
17	)
18	
19	// cleanupTimeout bounds the work done after the client may have left.
20	const cleanupTimeout = 5 * time.Second
21	
22	// LeaseDuration is the generation lease in seconds (R33d). It outlasts a
23	// whole LLM step (llm.DefaultStepTimeout), so a running step never loses its
24	// lease; a crashed api frees the campaign when it expires.
25	const LeaseDuration = 120
26	
27	// LLMInfo describes how an LLM-made version was produced.
28	type LLMInfo struct {
29		Attempts     int    `json:"attempts"`
30		Provider     string `json:"provider"`
31		Model        string `json:"model"`
32		ServedModel  string `json:"served_model"`
33		FallbackUsed bool   `json:"fallback_used"`
34	}
35	
36	// GenerateSegment asks the LLM for the audience rule of the campaign's brief
37	// (R2) at the version the client saw:
38	//  1. take the generation lease with one conditional UPDATE (version, status
39	//     and a free lease); a stale version never reaches the LLM;
40	//  2. run the step with no transaction open; every call is recorded;
41	//  3. store a valid rule with a CAS on the version and the lease token; an
42	//     edit made meanwhile wins and the result is discarded (D13).
43	//
44	// A failure or an uninterpretable brief releases the lease and changes
45	// nothing else.
46	func (s *Service) GenerateSegment(ctx context.Context, id string, version int) (Detail, error) {
47		if !ids.Valid(id) {
48			return Detail{}, notFound()
49		}
50		if s.runner == nil {
51			return Detail{}, apperr.New(apperr.LLMUnavailable, "no LLM is configured")
52		}
53		v, err := s.catalog.Validator(ctx)
54		if err != nil {
55			return Detail{}, err
56		}
57		token := ids.New()
58		l, err := acquireLease(ctx, s.db, id, version, token)
59		if err != nil {
60			return Detail{}, err
61		}
62		brief := l.brief
63		// The lease is released whatever happens to the request (the client may
64		// be gone), within a bound; the CAS below releases it in the same
65		// statement on success.
66		release := func() { s.release(ctx, id, token) }
67	
68		res, err := s.runner.Run(ctx, SegmentStep(v, brief), s.recorder(id))
69		if err != nil {
70			release()
71			return Detail{}, llmError(err)
72		}
73		rule, _ := res.Value.(segment.Rule)
74		if res.Final {
75			release()
76			return Detail{}, apperr.New(apperr.SegmentUninterpretable, "the brief could not be turned into an audience rule").
77				With("reason", rule.Reason).With("unmapped", rule.Unmapped)
78		}
79	
80		var d Detail
81		err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
82			callID := res.CallID
83			sv := SegmentVersion{ID: ids.New(), Source: "llm", LLMCallID: &callID, Rule: rule}
84			if _, err := editLeased(ctx, tx, id, version, token, []assign{setSegmentVersion(sv.ID)}); err != nil {
85				return err
86			}
87			counts, err := segment.Count(ctx, tx, rule)
88			if err != nil {
89				return err
90			}
91			sv.Counts, sv.Warnings = counts, segment.Warnings(rule, counts)
92			if err := insertSegmentVersion(ctx, tx, id, &sv); err != nil {
93				return err
94			}
95			d, err = s.detail(ctx, tx, id)
96			return err
97		})
98		if err != nil {
99			release()
100			return Detail{}, err
101		}
102		return d, nil
103	}
104	
105	// release frees a generation lease within a bound, even when the client is
106	// gone.
107	func (s *Service) release(ctx context.Context, id, token string) {
108		rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
109		defer cancel()
110		_ = releaseLease(rctx, s.db, id, token)
111	}
112	
113	// recorder writes every attempt of a step to llm_calls (R32).
114	func (s *Service) recorder(campaignID string) llm.Recorder {
115		return func(ctx context.Context, a llm.Attempt) error {
116			return insertLLMCall(ctx, s.db, campaignID, a)
117		}
118	}
119	
120	// llmError maps a failed step to its API code (R26f). The raw output never
121	// goes to the client; the last attempt's issues do (R25c).
122	func llmError(err error) error {
123		var f *llm.Failure
124		if !errors.As(err, &f) {
125			return err
126		}
127		switch f.Kind {
128		case llm.FailOutputInvalid:
129			return apperr.New(apperr.LLMOutputInvalid, "the model produced no valid output").
130				With("attempts", f.Attempts).WithFields(Fields(f.Issues))
131		case llm.FailRefused:
132			return apperr.New(apperr.LLMRefused, "the model declined the request").With("category", f.RefusalCategory)
133		case llm.FailTimeout:
134			return apperr.New(apperr.LLMTimeout, "the model did not answer in time").With("attempts", f.Attempts)
135		case llm.FailRejected:
136			return apperr.New(apperr.LLMRequestRejected, "the LLM API rejected the request").With("status", f.HTTPStatus)
137		case llm.FailAuth:
138			return apperr.New(apperr.LLMAuthFailed, "the LLM API key was not accepted")
139		case llm.FailCanceled:
140			return context.Canceled
141		default:
142			return apperr.New(apperr.LLMUnavailable, "the LLM API is unavailable").
143				With("attempts", f.Attempts).With("status", f.HTTPStatus)
144		}
145	}
146	
147	// SegmentMaxTokens bounds the segment answer, thinking included (phase 4
148	// plan, decision 6).
149	const SegmentMaxTokens = 16000
150	
151	// envelope is the user message: the brief as data (so text in it cannot
152	// change the prompt's structure) and, on a repair, the rejected output with
153	// its issues (R25a).
154	type envelope struct {
155		Brief  string       `json:"brief"`
156		Repair *repairInput `json:"repair,omitempty"`
157	}
158	
159	type repairInput struct {
160		Round          int           `json:"round"`
161		PreviousOutput string        `json:"previous_output"`
162		Errors         []jsonx.Issue `json:"errors"`
163	}
164	
165	func marshalEnvelope(e any) (string, error) {
166		var b bytes.Buffer
167		enc := json.NewEncoder(&b)
168		enc.SetEscapeHTML(false)
169		if err := enc.Encode(e); err != nil {
170			return "", err
171		}
172		return string(bytes.TrimSpace(b.Bytes())), nil
173	}
174	
175	// SegmentStep is the segment.v1 step for a brief: the prompt, the schema sent
176	// to the model, the JSON envelope and the validator every answer must pass.
177	// Only the brief, the schema and its allowed values reach the model (R30d).
178	func SegmentStep(v *segment.Validator, brief string) llm.Step {
179		return llm.Step{
180			Name:          "segment",
181			PromptVersion: llm.PromptSegmentV1,
182			System:        llm.Prompt(llm.PromptSegmentV1),
183			Schema:        segment.APISchema(v.CityCodes()),
184			MaxTokens:     SegmentMaxTokens,
185			Envelope: func(r *llm.Repair) (string, error) {
186				e := envelope{Brief: brief}
187				if r != nil {
188					e.Repair = &repairInput{Round: r.Round, PreviousOutput: r.PreviousOutput, Errors: r.Issues}
189				}
190				return marshalEnvelope(e)
191			},
192			Validate: func(out string) llm.Verdict {
193				rule, issues := v.Parse([]byte(out))
194				if len(issues) > 0 {
195					return llm.Verdict{Issues: issues}
196				}
197				return llm.Verdict{Value: rule, Final: rule.Status == segment.StatusUninterpretable}
198			},
199		}
200	}
201	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/llm/runner.go",
 "limit": 140
}
```

#### Araç sonucu

```
1	package llm
2	
3	import (
4		"context"
5		"errors"
6		"fmt"
7		"math/rand/v2"
8		"net/http"
9		"strconv"
10		"strings"
11		"time"
12	
13		"github.com/anthropics/anthropic-sdk-go/v2"
14	
15		"scc/internal/ids"
16		"scc/internal/jsonx"
17		"scc/internal/textx"
18	)
19	
20	// Outcomes of one attempt, as stored in llm_calls.outcome.
21	const (
22		OutcomeValid           = "valid"
23		OutcomeInvalid         = "invalid"
24		OutcomeUninterpretable = "uninterpretable"
25		OutcomeRefusal         = "refusal"
26		OutcomeMaxTokens       = "max_tokens"
27		OutcomeRetryable       = "retryable_error"
28		OutcomeTimeout         = "timeout"
29		OutcomeRejected        = "rejected"
30		OutcomeCanceled        = "canceled"
31	)
32	
33	// Attempt kinds, as stored in llm_calls.kind.
34	const (
35		KindInitial = "initial"
36		KindRetry   = "retry"
37		KindRepair  = "repair"
38	)
39	
40	// CodeTruncated is the field code of an output cut at max_tokens; a partial
41	// output is never used (R26c).
42	const CodeTruncated = "OUTPUT_TRUNCATED"
43	
44	// Budgets of one step (D6): at most 2 retries for transient errors and at
45	// most 2 repairs for invalid output, never more than 5 calls in all.
46	const (
47		MaxRetries = 2
48		MaxRepairs = 2
49		MaxCalls   = 5
50	)
51	
52	// Default timeouts (R26a). The generation lease of a campaign (120 s) is
53	// longer than a step, so a lease never expires under a running step.
54	const (
55		DefaultCallTimeout = 30 * time.Second
56		DefaultStepTimeout = 100 * time.Second
57	)
58	
59	// MaxRawOutput bounds the output stored for audit (llm_calls.raw_output).
60	const MaxRawOutput = 64 << 10
61	
62	// RecordTimeout bounds the write of one attempt; it runs on a context that
63	// is not canceled with the request (R32), so it needs its own limit.
64	const RecordTimeout = 5 * time.Second
65	
66	// Observer follows a streamed step (content, R7): the start of every call,
67	// its text as it arrives, a hand-over to the fallback model and every
68	// finished attempt. A nil Observer means a call without streaming.
69	type Observer interface {
70		// Call is called before call n; wait is the backoff that preceded it.
71		Call(n int, kind string, wait time.Duration)
72		// Text delivers the next piece of the model's text of call n.
73		Text(n int, delta string)
74		// Fallback reports that the fallback model continues call n.
75		Fallback(n int, servedModel string)
76		// Done reports the recorded attempt n, whatever its outcome.
77		Done(n int, a Attempt)
78	}
79	
80	// StreamTimers bound a streamed call (R26a): the first byte, the silence
81	// between bytes once text flows (thinking may be silent before it) and the
82	// whole call.
83	type StreamTimers struct {
84		FirstActivity time.Duration
85		Idle          time.Duration
86		Total         time.Duration
87	}
88	
89	// DefaultStreamTimers are R26a's values.
90	var DefaultStreamTimers = StreamTimers{FirstActivity: 20 * time.Second, Idle: 15 * time.Second, Total: 90 * time.Second}
91	
92	// Step is one structured-output step (segment or content). The llm package
93	// knows nothing about the domain: the caller builds the prompt envelope and
94	// validates the output.
95	type Step struct {
96		Name          string // "segment" or "content"
97		PromptVersion string
98		System        string
99		Schema        map[string]any
100		MaxTokens     int64
101		// Envelope returns the user message for the first call (repair == nil)
102		// and for each repair.
103		Envelope func(repair *Repair) (string, error)
104		// Validate checks the model output. It is mandatory: no output is used
105		// without it (R30a).
106		Validate func(output string) Verdict
107		// Observer, when set, makes every call a stream and follows it.
108		Observer Observer
109	}
110	
111	// Repair is the feedback of a repair call: the rejected output and the issues
112	// the validator found, with JSON pointers (R25a).
113	type Repair struct {
114		Round          int
115		PreviousOutput string
116		Issues         []jsonx.Issue
117	}
118	
119	// Verdict is the validator's answer. Issues mean invalid (a repair follows);
120	// Final means a valid but final answer such as "uninterpretable", which is
121	// never repaired (D5).
122	type Verdict struct {
123		Issues []jsonx.Issue
124		Final  bool
125		Value  any
126	}
127	
128	// Attempt is one call, recorded in llm_calls whatever its outcome.
129	type Attempt struct {
130		ID              string
131		RunID           string
132		Step            string
133		Number          int
134		Kind            string
135		Provider        string
136		PromptVersion   string
137		Model           string
138		ServedModel     string
139		FallbackUsed    bool
140		Effort          string
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/content/warnings.go"
}
```

#### Araç sonucu

```
1	package content
2	
3	import (
4		"crypto/sha256"
5		"encoding/hex"
6		"unicode/utf8"
7	
8		"scc/internal/textx"
9	)
10	
11	// Warning is a soft finding about the content (R12, R9e): it never blocks
12	// saving, and approval needs it acknowledged (R13g).
13	type Warning struct {
14		ID     string         `json:"id"`
15		Code   string         `json:"code"`
16		Params map[string]any `json:"params,omitempty"`
17	}
18	
19	// Warning codes.
20	const (
21		WarnPercent     = "PERCENT_NOT_IN_BRIEF"
22		WarnAmount      = "AMOUNT_NOT_IN_BRIEF"
23		WarnURL         = "URL_NOT_IN_BRIEF"
24		WarnCoupon      = "COUPON_NOT_IN_BRIEF"
25		WarnDate        = "DATE_NOT_IN_BRIEF"
26		WarnDeadline    = "DEADLINE_NOT_IN_BRIEF"
27		WarnOfferMissed = "OFFER_MISSING"
28		WarnUnsubscribe = "UNSUBSCRIBE_TEXT"
29	)
30	
31	// WarningCodes lists every warning code (docs/api.md and the Turkish texts
32	// must cover them all).
33	func WarningCodes() []string {
34		return []string{WarnPercent, WarnAmount, WarnURL, WarnCoupon, WarnDate, WarnDeadline, WarnOfferMissed, WarnUnsubscribe}
35	}
36	
37	var codeOf = map[string]string{
38		kindPercent: WarnPercent, kindAmount: WarnAmount, kindURL: WarnURL,
39		kindCoupon: WarnCoupon, kindDate: WarnDate, kindDeadline: WarnDeadline,
40	}
41	
42	// channelFields are the texts each channel sends.
43	var channelFields = []struct {
44		channel string
45		fields  []string
46	}{
47		{"sms", []string{"sms_text"}},
48		{"email", []string{"email_subject", "email_body"}},
49	}
50	
51	// Warnings compares the facts of the content with the brief: a percentage,
52	// amount, coupon, link, date or deadline the brief does not give; the brief's
53	// offer missing from a channel; an unsubscribe line written by the model. The
54	// campaign link (cta) counts as given (D15). channels are the enabled ones;
55	// the texts of a disabled channel are not checked.
56	func Warnings(brief string, cta *string, channels []string, c Content) []Warning {
57		given := map[string]map[string]bool{}
58		var offers []fact
59		for _, f := range extract(brief) {
60			if given[f.kind] == nil {
61				given[f.kind] = map[string]bool{}
62			}
63			if !given[f.kind][f.key] && (f.kind == kindPercent || f.kind == kindAmount) {
64				offers = append(offers, f)
65			}
66			given[f.kind][f.key] = true
67		}
68		if cta != nil && *cta != "" {
69			for _, f := range extract(*cta) {
70				if f.kind == kindURL {
71					if given[kindURL] == nil {
72						given[kindURL] = map[string]bool{}
73					}
74					given[kindURL][f.key] = true
75				}
76			}
77		}
78	
79		text := map[string]string{"sms_text": c.SMSText, "email_subject": c.EmailSubject, "email_body": c.EmailBody}
80		out := []Warning{}
81		seen := map[string]bool{}
82		warn := func(code, where, key string, params map[string]any) {
83			id := code + ":" + where + ":" + idValue(key)
84			if !seen[id] {
85				seen[id] = true
86				out = append(out, Warning{ID: id, Code: code, Params: params})
87			}
88		}
89		for _, cf := range channelFields {
90			if !contains(channels, cf.channel) {
91				continue
92			}
93			present := map[string]bool{}
94			for _, field := range cf.fields {
95				for _, f := range extract(text[field]) {
96					switch f.kind {
97					case kindUnsubscribe:
98						if field == "email_body" {
99							warn(WarnUnsubscribe, field, f.key, map[string]any{"field": field, "value": f.value})
100						}
101						continue
102					case kindPercent, kindAmount:
103						present[f.kind+":"+f.key] = true
104					}
105					if !given[f.kind][f.key] {
106						warn(codeOf[f.kind], field, f.kind+":"+f.key, map[string]any{"field": field, "value": f.value})
107					}
108				}
109			}
110			for _, o := range offers {
111				if !present[o.kind+":"+o.key] {
112					warn(WarnOfferMissed, cf.channel, o.kind+":"+o.key, map[string]any{"channel": cf.channel, "value": o.value})
113				}
114			}
115		}
116		return out
117	}
118	
119	func contains(list []string, s string) bool {
120		for _, v := range list {
121			if v == s {
122				return true
123			}
124		}
125		return false
126	}
127	
128	// maxIDValue bounds the value part of a warning id (D22): approval accepts
129	// warnings by id, and a long tracking link must not make one too long.
130	const maxIDValue = 64
131	
132	// idValue is key itself when short; a longer one keeps its first code points
133	// and gets a digest of the whole, so the id stays stable and distinct.
134	func idValue(key string) string {
135		if utf8.RuneCountInString(key) <= maxIDValue {
136			return key
137		}
138		sum := sha256.Sum256([]byte(key))
139		return textx.Truncate(key, maxIDValue-17) + "~" + hex.EncodeToString(sum[:8])
140	}
141	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/content/facts.go",
 "limit": 120
}
```

#### Araç sonucu

```
1	package content
2	
3	import (
4		"regexp"
5		"strconv"
6		"strings"
7		"unicode"
8	
9		"golang.org/x/text/unicode/norm"
10	)
11	
12	// A fact is something a text states that the brief has to back (R12):
13	// a percentage, an amount, a link, a coupon, a date, a deadline, or an
14	// unsubscribe phrase. key compares; value is shown to the marketer.
15	type fact struct {
16		kind  string
17		key   string
18		value string
19	}
20	
21	const (
22		kindPercent     = "percent"
23		kindAmount      = "amount"
24		kindURL         = "url"
25		kindCoupon      = "coupon"
26		kindDate        = "date"
27		kindDeadline    = "deadline"
28		kindUnsubscribe = "unsubscribe"
29	)
30	
31	// scan holds a text twice, rune by rune aligned: the original (NFKC, so
32	// "％30" is "%30"; variables masked) and a folded copy for matching (Turkish
33	// lower case, ş→s and the like, apostrophes and dashes unified, white space
34	// as plain spaces). Extractors mask what they take, so a later extractor
35	// cannot read "%12.5" as a date or "99.90 TL" as a percentage.
36	type scan struct {
37		orig []rune
38		low  []rune
39	}
40	
41	func prepare(text string) *scan {
42		text = norm.NFKC.String(text)
43		orig := []rune(text)
44		idx := runeIndex(text)
45		for _, m := range placeholder.FindAllStringIndex(text, -1) {
46			for i := idx[m[0]]; i < idx[m[1]]; i++ {
47				orig[i] = ' '
48			}
49		}
50		low := make([]rune, len(orig))
51		for i, r := range orig {
52			low[i] = fold(r)
53		}
54		return &scan{orig: orig, low: low}
55	}
56	
57	// runeIndex maps every byte offset of s (and len(s)) to a rune offset;
58	// regexp reports byte offsets, the scan works in runes.
59	func runeIndex(s string) []int {
60		idx := make([]int, len(s)+1)
61		n := 0
62		for i := range s { // i is the byte offset of each rune start
63			idx[i] = n
64			n++
65		}
66		idx[len(s)] = n
67		cur := 0
68		for i := 0; i < len(s); i++ {
69			if isRuneStart(s[i]) {
70				cur = idx[i]
71			} else {
72				idx[i] = cur
73			}
74		}
75		return idx
76	}
77	
78	func isRuneStart(b byte) bool { return b&0xC0 != 0x80 }
79	
80	func fold(r rune) rune {
81		switch r {
82		case '’', '‘', '`', '´', 'ʼ':
83			return '\''
84		case '–', '—':
85			return '-'
86		}
87		if unicode.IsSpace(r) {
88			return ' '
89		}
90		r = unicode.TurkishCase.ToLower(r)
91		switch r {
92		case 'ç':
93			return 'c'
94		case 'ğ':
95			return 'g'
96		case 'ı', 'î':
97			return 'i'
98		case 'ö':
99			return 'o'
100		case 'ş':
101			return 's'
102		case 'ü', 'û':
103			return 'u'
104		case 'â':
105			return 'a'
106		}
107		return r
108	}
109	
110	// each runs re over the folded text and calls fn with the rune offsets of
111	// the match and its groups (-1 when a group did not take part); the matched
112	// runes are masked afterwards when fn reports it used them.
113	func (s *scan) each(re *regexp.Regexp, fn func(g []int) bool) {
114		text := string(s.low)
115		idx := runeIndex(text)
116		var used [][2]int
117		for _, m := range re.FindAllStringSubmatchIndex(text, -1) {
118			g := make([]int, len(m))
119			for i, b := range m {
120				g[i] = -1
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/testkit/testkit.go"
}
```

#### Araç sonucu

```
1	// Package testkit holds helpers shared by integration and end-to-end tests.
2	// Only _test.go files import it.
3	package testkit
4	
5	import (
6		"context"
7		_ "embed"
8		"testing"
9	
10		"github.com/jackc/pgx/v5/pgxpool"
11	)
12	
13	// SampleBriefSQL is the hand-written reference query of the sample brief's
14	// reachable audience; scripts/api-smoke.sh runs the same file with psql.
15	//
16	//go:embed sample_brief.sql
17	var SampleBriefSQL string
18	
19	// SampleBriefReach runs the reference query and returns the reachable SMS and
20	// e-mail audience of the sample brief.
21	func SampleBriefReach(t testing.TB, pool *pgxpool.Pool) (sms, email int) {
22		t.Helper()
23		if err := pool.QueryRow(context.Background(), SampleBriefSQL).Scan(&sms, &email); err != nil {
24			t.Fatalf("sample brief reference query: %v", err)
25		}
26		return sms, email
27	}
28	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/testkit/send.go"
}
```

#### Araç sonucu

```
1	package testkit
2	
3	import (
4		"bytes"
5		"context"
6		"crypto/rand"
7		"encoding/hex"
8		"encoding/json"
9		"io"
10		"net/http"
11		"strconv"
12		"testing"
13		"time"
14	
15		"github.com/jackc/pgx/v5/pgxpool"
16	
17		"scc/internal/campaign"
18	)
19	
20	// SampleRule is the sample brief's agreed rule (Y2).
21	const SampleRule = `{"conditions":[{"field":"city","op":"in","values":["istanbul"]},
22		{"field":"cart_add_count","op":"gte","value":1,"window_days":30},
23		{"field":"purchase_count","op":"eq","value":0,"window_days":30}]}`
24	
25	// SampleBrief is the case's sample brief.
26	const SampleBrief = "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."
27	
28	// DemoBrief selects thousands of people (README "Demo"): enough messages for
29	// the dashboard to show the rate limit at work for about 20 s (D24).
30	const DemoBrief = "Türkçe konuşan ve son 6 ayda alışveriş yapan kullanıcılara SMS ve e-posta ile %10 indirim duyurusu gönder."
31	
32	// SampleContent fits the sample audience and repeats the brief's offer: no
33	// warnings.
34	var SampleContent = map[string]string{
35		"sms_text":      "{{first_name}}, sepetindeki ürünler seni bekliyor! %30 indirimle tamamla.",
36		"email_subject": "{{first_name}}, sepetinde %30 indirim var",
37		"email_body":    "Merhaba {{first_name}},\n\nSepetindeki ürünler %30 indirimle seni bekliyor.",
38	}
39	
40	// Call sends one API request with a fresh Idempotency-Key and decodes the
41	// JSON answer into out (when not nil); it returns the status.
42	func Call(t testing.TB, base, method, path string, body any, ifMatch int, out any) int {
43		t.Helper()
44		var rd io.Reader
45		if body != nil {
46			b, err := json.Marshal(body)
47			if err != nil {
48				t.Fatal(err)
49			}
50			rd = bytes.NewReader(b)
51		}
52		req, err := http.NewRequestWithContext(context.Background(), method, base+path, rd)
53		if err != nil {
54			t.Fatal(err)
55		}
56		if method != http.MethodGet {
57			req.Header.Set("Content-Type", "application/json")
58			k := make([]byte, 12)
59			_, _ = rand.Read(k)
60			req.Header.Set("Idempotency-Key", hex.EncodeToString(k))
61		}
62		if ifMatch > 0 {
63			req.Header.Set("If-Match", `"`+strconv.Itoa(ifMatch)+`"`)
64		}
65		res, err := http.DefaultClient.Do(req)
66		if err != nil {
67			t.Fatal(err)
68		}
69		defer func() { _ = res.Body.Close() }()
70		raw, _ := io.ReadAll(res.Body)
71		if out != nil {
72			if err := json.Unmarshal(raw, out); err != nil {
73				t.Fatalf("%s %s: %d %s", method, path, res.StatusCode, raw)
74			}
75		}
76		return res.StatusCode
77	}
78	
79	// SendingCampaign takes a campaign through audience, content, approval and
80	// send by hand (no LLM): the given rule and channels, SampleContent. Every
81	// warning is accepted. It returns the campaign id once its messages exist.
82	func SendingCampaign(t testing.TB, s Stack, channels []string, rule string) string {
83		t.Helper()
84		id := AcceptedSend(t, s, channels, rule)
85		Expand(t, s.DB, id)
86		return id
87	}
88	
89	// AcceptedSend is SendingCampaign up to the 202: the campaign is sending and
90	// its messages are not created yet (R14a, D24).
91	func AcceptedSend(t testing.TB, s Stack, channels []string, rule string) string {
92		t.Helper()
93		base := s.URL
94		var c struct {
95			ID      string `json:"id"`
96			Version int    `json:"version"`
97		}
98		if s := Call(t, base, "POST", "/api/campaigns", map[string]any{"brief": SampleBrief, "channels": channels}, 0, &c); s != 201 {
99			t.Fatalf("create: %d", s)
100		}
101		var r json.RawMessage = []byte(rule)
102		if s := Call(t, base, "PUT", "/api/campaigns/"+c.ID+"/segment", r, 1, nil); s != 200 {
103			t.Fatalf("segment: %d", s)
104		}
105		var d struct {
106			Readiness struct {
107				Warnings []struct {
108					ID string `json:"id"`
109				} `json:"warnings"`
110			} `json:"readiness"`
111		}
112		if s := Call(t, base, "PUT", "/api/campaigns/"+c.ID+"/content", SampleContent, 2, &d); s != 200 {
113			t.Fatalf("content: %d", s)
114		}
115		acks := []string{}
116		for _, w := range d.Readiness.Warnings {
117			acks = append(acks, w.ID)
118		}
119		body := map[string]any{"acks": acks}
120		if len(acks) > 0 {
121			body["note"] = "Test kampanyası."
122		}
123		if s := Call(t, base, "POST", "/api/campaigns/"+c.ID+"/approve", body, 3, nil); s != 200 {
124			t.Fatalf("approve: %d", s)
125		}
126		if s := Call(t, base, "POST", "/api/campaigns/"+c.ID+"/send", map[string]any{}, 3, nil); s != 202 {
127			t.Fatalf("send: %d", s)
128		}
129		return c.ID
130	}
131	
132	// Expand creates the messages of a campaign whose send was accepted, as the
133	// worker does (R14a), and returns once they exist: a running worker may be
134	// expanding the same campaign at that moment.
135	func Expand(t testing.TB, pool *pgxpool.Pool, id string) {
136		t.Helper()
137		ctx := context.Background()
138		deadline := time.Now().Add(10 * time.Second)
139		for {
140			if _, err := campaign.Expand(ctx, pool); err != nil {
141				t.Fatal(err)
142			}
143			var done bool
144			if err := pool.QueryRow(ctx, `SELECT expanded_at IS NOT NULL FROM campaigns WHERE id = $1`, id).Scan(&done); err != nil {
145				t.Fatal(err)
146			}
147			if done {
148				return
149			}
150			if time.Now().After(deadline) {
151				t.Fatalf("campaign %s not expanded after 10 s", id)
152			}
153			time.Sleep(10 * time.Millisecond)
154		}
155	}
156	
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
4		"context"
5		"net/http/httptest"
6		"sync"
7		"testing"
8		"time"
9	
10		"scc/internal/api"
11		"scc/internal/campaign"
12		"scc/internal/dispatch"
13		"scc/internal/llmprovider"
14		"scc/internal/mockprovider"
15		"scc/internal/provider"
16		"scc/internal/testdb"
17		"scc/internal/worker"
18	)
19	
20	// FullOptions configure the sending side of StartFullStack.
21	type FullOptions struct {
22		Options
23		// Provider is the mock provider's behavior; the zero value injects no
24		// faults, answers in 1–5 ms and keeps its own limit of 100/s.
25		Provider mockprovider.Config
26		// Dispatch adjusts the worker's configuration (rate, timeouts …).
27		Dispatch func(*dispatch.Config)
28		// FastForward moves the SQL clock to the next retry while nothing is in
29		// flight, so backoffs and Retry-After pass without waiting (D9).
30		FastForward bool
31		// NoWorker starts everything but the worker; Workers starts more than one.
32		NoWorker bool
33		Workers  int
34	}
35	
36	// DefaultFaults is the mock provider's compose behavior (R18f: 5 % 5xx, 3 %
37	// 429, 1 % timeout after acceptance) with test-sized latency.
38	func DefaultFaults() mockprovider.Config {
39		return mockprovider.Config{Percent5xx: 5, Percent429: 3, PercentTimeout: 1, Seed: 20261128, RateLimit: 100}
40	}
41	
42	// FullStack is the api, mock-llm, mock-provider and worker in process (R44).
43	type FullStack struct {
44		Stack
45		ProviderURL string
46		stopWorker  func()
47	}
48	
49	// StopWorker shuts the worker down the way SIGTERM does and waits for it.
50	func (s FullStack) StopWorker() { s.stopWorker() }
51	
52	// TestDispatch is the dispatcher configuration of the tests: compose's
53	// numbers with short Go-side waits.
54	func TestDispatch() dispatch.Config {
55		c := dispatch.DefaultConfig()
56		c.Poll = 10 * time.Millisecond
57		c.ProviderTimeout = time.Second
58		c.Drain = 3 * time.Second
59		c.Render = dispatch.RenderConfig{PublicBaseURL: "http://127.0.0.1:8088", UnsubscribeKey: TestUnsubscribeKey}
60		return c
61	}
62	
63	// StartFullStack starts the whole sending path over the test database.
64	func StartFullStack(t testing.TB, d *testdb.DB, o FullOptions) FullStack {
65		t.Helper()
66		pc := o.Provider
67		if pc.LatencyMax == 0 {
68			pc.LatencyMin, pc.LatencyMax = time.Millisecond, 5*time.Millisecond
69		}
70		if pc.RateLimit == 0 {
71			pc.RateLimit = 100
72		}
73		if pc.StaleAfter == 0 {
74			pc.StaleAfter = 30 * time.Second
75		}
76		if pc.HoldMax == 0 {
77			pc.HoldMax = 5 * time.Second
78		}
79		mock := httptest.NewServer(mockprovider.NewHandler(mockprovider.Deps{Log: Discard(), DB: d.Connect(t, d.MockInfo, 16), Config: pc}))
80		t.Cleanup(mock.Close)
81	
82		llmURL := StartMockLLM(t, o.Options)
83		h := api.NewHandler(api.Deps{
84			Log: Discard(), DB: d.App,
85			LLM:    llmprovider.Resolution{Provider: llmprovider.Mock, Reason: llmprovider.ReasonNoAPIKey},
86			Runner: NewRunner(llmURL, o.Options),
87			Messages: campaign.MessageConfig{
88				SMSFooter: o.SMSFooter, PublicBaseURL: "http://127.0.0.1:8088", UnsubscribeKey: TestUnsubscribeKey,
89			},
90			LiveInterval: 20 * time.Millisecond,
91			SendRate:     90,
92		})
93		srv := httptest.NewServer(h)
94		t.Cleanup(srv.Close)
95		s := FullStack{Stack: Stack{URL: srv.URL, MockLLMURL: llmURL, DB: d.App}, ProviderURL: mock.URL, stopWorker: func() {}}
96	
97		ctx, cancel := context.WithCancel(context.Background())
98		var wg sync.WaitGroup
99		if o.FastForward {
100			wg.Add(1)
101			go func() {
102				defer wg.Done()
103				tick := time.NewTicker(20 * time.Millisecond)
104				defer tick.Stop()
105				for {
106					select {
107					case <-ctx.Done():
108						return
109					case <-tick.C:
110						_, _ = d.FastForwardOnce(20 * time.Second)
111					}
112				}
113			}()
114		}
115		if !o.NoWorker {
116			cfg := TestDispatch()
117			if o.Dispatch != nil {
118				o.Dispatch(&cfg)
119			}
120			n := max(o.Workers, 1)
121			wctx, stop := context.WithCancel(ctx)
122			var running sync.WaitGroup
123			for i := 0; i < n; i++ {
124				deps := worker.Deps{
125					Log: Discard(), DB: d.Connect(t, d.AppInfo, 2), Results: d.Connect(t, d.AppInfo, 8),
126					Provider: provider.New(mock.URL, cfg.ProviderTimeout), Dispatch: cfg,
127					FinalizeEvery: 20 * time.Millisecond, SweepEvery: time.Minute,
128				}
129				running.Add(1)
130				go func() {
131					defer running.Done()
132					_ = worker.Run(wctx, deps)
133				}()
134			}
135			var once sync.Once
136			s.stopWorker = func() { once.Do(func() { stop(); running.Wait() }) }
137			t.Cleanup(s.stopWorker)
138		}
139		t.Cleanup(func() { cancel(); wg.Wait() })
140		return s
141	}
142	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/testdb/testdb.go"
}
```

#### Araç sonucu

```
1	// Package testdb gives each test its own Postgres database (D9).
2	//
3	// A template database with roles, grants and migrations is built once per
4	// test cluster (guarded by an advisory lock, so parallel test packages
5	// cooperate) and cloned for every test. The template is rebuilt when the
6	// migrations change.
7	//
8	// Database tests need SCC_TEST_DATABASE_URL (the admin URL of the maintenance
9	// database). Without it they skip, except inside the offline test sandbox
10	// (SCC_TEST_SANDBOX=1), where a missing database is a failure.
11	package testdb
12	
13	import (
14		"context"
15		"crypto/rand"
16		"encoding/hex"
17		"errors"
18		"fmt"
19		"net/url"
20		"strconv"
21		"sync"
22		"testing"
23		"time"
24	
25		"github.com/jackc/pgx/v5"
26		"github.com/jackc/pgx/v5/pgxpool"
27	
28		"scc/internal/config"
29		"scc/internal/db"
30		"scc/internal/dbadmin"
31		"scc/internal/migrations"
32		"scc/internal/seed"
33	)
34	
35	// Fixed test-only passwords of the application roles in the test cluster.
36	const (
37		AppPassword  = "test-only-app-password"
38		MockPassword = "test-only-mock-password"
39		templateName = "scc_template"
40		buildName    = "scc_template_build"
41	
42		seededTemplateName = "scc_template_seeded"
43		seededBuildName    = "scc_template_seeded_build"
44	
45		// SeededUsers is the seed size of Seeded databases: the compose default,
46		// so reference numbers (SMS 192, e-mail 215) match the running stack.
47		SeededUsers = 5000
48	)
49	
50	// DB is one cloned test database with a pool per role.
51	type DB struct {
52		Name      string
53		AdminInfo db.ConnInfo
54		AppInfo   db.ConnInfo
55		MockInfo  db.ConnInfo
56		Admin     *pgxpool.Pool
57		App       *pgxpool.Pool
58		Mock      *pgxpool.Pool
59	}
60	
61	var (
62		templateOnce sync.Once
63		templateErr  error
64		seededOnce   sync.Once
65		seededErr    error
66	)
67	
68	// Sandbox reports whether the tests run inside the offline test sandbox.
69	func Sandbox() bool {
70		return config.For(config.Tests).String("SCC_TEST_SANDBOX") == "1"
71	}
72	
73	// MaintenanceInfo returns the admin connection to the maintenance database,
74	// skipping (or failing in the sandbox) when it is not configured.
75	func MaintenanceInfo(t testing.TB) db.ConnInfo {
76		t.Helper()
77		raw := config.For(config.Tests).String("SCC_TEST_DATABASE_URL")
78		if raw == "" {
79			if Sandbox() {
80				t.Fatal("SCC_TEST_DATABASE_URL is required inside the test sandbox")
81			}
82			t.Skip("SCC_TEST_DATABASE_URL not set; database tests run with `make test`")
83		}
84		info, err := parseURL(raw)
85		if err != nil {
86			t.Fatalf("SCC_TEST_DATABASE_URL: %v", err)
87		}
88		return info
89	}
90	
91	// New returns a fresh database cloned from the migrated template.
92	func New(t testing.TB) *DB {
93		t.Helper()
94		maint := MaintenanceInfo(t)
95		templateOnce.Do(func() { templateErr = ensureTemplate(context.Background(), maint) })
96		if templateErr != nil {
97			t.Fatalf("test template: %v", templateErr)
98		}
99		return clone(t, maint, templateName)
100	}
101	
102	// Seeded returns a fresh database cloned from a template that also holds the
103	// deterministic seed (SeededUsers users), with the seed timestamps shifted to
104	// the current time so that "last N days" windows behave as on a fresh stack.
105	func Seeded(t testing.TB) *DB {
106		t.Helper()
107		maint := MaintenanceInfo(t)
108		ctx := context.Background()
109		templateOnce.Do(func() { templateErr = ensureTemplate(ctx, maint) })
110		if templateErr != nil {
111			t.Fatalf("test template: %v", templateErr)
112		}
113		seededOnce.Do(func() { seededErr = ensureSeededTemplate(ctx, maint) })
114		if seededErr != nil {
115			t.Fatalf("seeded test template: %v", seededErr)
116		}
117		d := clone(t, maint, seededTemplateName)
118		if _, err := seed.Shift(ctx, d.Admin); err != nil {
119			t.Fatalf("shift seed: %v", err)
120		}
121		return d
122	}
123	
124	// Advance moves the shared clock (clock.app_now) forward by d. Every time
125	// decision is taken in SQL against that clock, so leases, backoffs and
126	// Retry-After windows pass without real waiting (D9).
127	func (d *DB) Advance(t testing.TB, by time.Duration) {
128		t.Helper()
129		if _, err := d.Admin.Exec(context.Background(),
130			"UPDATE clock.app_clock SET skew = skew + $1::bigint * interval '1 microsecond'", by.Microseconds()); err != nil {
131			t.Fatalf("advance clock: %v", err)
132		}
133	}
134	
135	func clone(t testing.TB, maint db.ConnInfo, template string) *DB {
136		t.Helper()
137		ctx := context.Background()
138		name := uniqueName()
139		admin := connect(t, maint, 2)
140		if _, err := admin.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize()+" TEMPLATE "+template); err != nil {
141			t.Fatalf("clone template: %v", err)
142		}
143		t.Cleanup(func() { dropDatabase(t, admin, name) })
144	
145		d := &DB{Name: name, AdminInfo: maint.WithDatabase(name)}
146		d.AppInfo = db.ConnInfo{Host: maint.Host, Port: maint.Port, Database: name, User: db.RoleApp, Password: AppPassword}
147		d.MockInfo = db.ConnInfo{Host: maint.Host, Port: maint.Port, Database: name, User: db.RoleMock, Password: MockPassword}
148		d.Admin = connect(t, d.AdminInfo, 4)
149		if err := dbadmin.ApplyDatabaseGrants(ctx, d.Admin, name); err != nil {
150			t.Fatalf("grants on clone: %v", err)
151		}
152		d.App = connect(t, d.AppInfo, 4)
153		d.Mock = connect(t, d.MockInfo, 4)
154		return d
155	}
156	
157	// Empty returns a fresh database without migrations, for migration tests.
158	// Roles exist cluster-wide once the template has been built.
159	func Empty(t testing.TB) *DB {
160		t.Helper()
161		maint := MaintenanceInfo(t)
162		ctx := context.Background()
163		templateOnce.Do(func() { templateErr = ensureTemplate(ctx, maint) })
164		if templateErr != nil {
165			t.Fatalf("test template: %v", templateErr)
166		}
167	
168		name := uniqueName()
169		admin := connect(t, maint, 2)
170		if _, err := admin.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize()); err != nil {
171			t.Fatalf("create database: %v", err)
172		}
173		t.Cleanup(func() { dropDatabase(t, admin, name) })
174		d := &DB{Name: name, AdminInfo: maint.WithDatabase(name)}
175		d.Admin = connect(t, d.AdminInfo, 4)
176		return d
177	}
178	
179	func ensureTemplate(ctx context.Context, maint db.ConnInfo) error {
180		digest, err := migrations.Digest()
181		if err != nil {
182			return err
183		}
184		pool, err := db.NewPool(ctx, maint, 2)
185		if err != nil {
186			return err
187		}
188		defer pool.Close()
189		if err := db.WaitReady(ctx, pool, 30*time.Second); err != nil {
190			return err
191		}
192	
193		return dbadmin.WithAdvisoryLock(ctx, pool, dbadmin.TestTemplateLock, func(ctx context.Context) error {
194			var comment *string
195			err := pool.QueryRow(ctx,
196				"SELECT shobj_description(oid, 'pg_database') FROM pg_database WHERE datname = $1", templateName).Scan(&comment)
197			switch {
198			case err == nil && comment != nil && *comment == digest:
199				return nil // up to date
200			case err == nil:
201				if _, err := pool.Exec(ctx, "ALTER DATABASE "+templateName+" WITH IS_TEMPLATE false"); err != nil {
202					return err
203				}
204				if _, err := pool.Exec(ctx, "DROP DATABASE "+templateName+" WITH (FORCE)"); err != nil {
205					return err
206				}
207			case !errors.Is(err, pgx.ErrNoRows):
208				return err
209			}
210	
211			if _, err := pool.Exec(ctx, "DROP DATABASE IF EXISTS "+buildName+" WITH (FORCE)"); err != nil {
212				return err
213			}
214			if _, err := pool.Exec(ctx, "CREATE DATABASE "+buildName); err != nil {
215				return err
216			}
217			if err := dbadmin.EnsureRoles(ctx, pool, dbadmin.AppRoles(AppPassword, MockPassword)); err != nil {
218				return err
219			}
220			build := maint.WithDatabase(buildName)
221			if err := migrate(ctx, build); err != nil {
222				return err
223			}
224			for _, stmt := range []string{
225				"ALTER DATABASE " + buildName + " RENAME TO " + templateName,
226				"ALTER DATABASE " + templateName + " WITH IS_TEMPLATE true ALLOW_CONNECTIONS false",
227				"COMMENT ON DATABASE " + templateName + " IS '" + digest + "'",
228			} {
229				if _, err := pool.Exec(ctx, stmt); err != nil {
230					return fmt.Errorf("%s: %w", stmt, err)
231				}
232			}
233			return nil
234		})
235	}
236	
237	// ensureSeededTemplate clones the migrated template, loads the seed into it
238	// and turns it into a second template. It is rebuilt when the migrations or
239	// the seed version change.
240	func ensureSeededTemplate(ctx context.Context, maint db.ConnInfo) error {
241		digest, err := migrations.Digest()
242		if err != nil {
243			return err
244		}
245		want := fmt.Sprintf("%s seed-v%d users-%d", digest, seed.Version, SeededUsers)
246		pool, err := db.NewPool(ctx, maint, 2)
247		if err != nil {
248			return err
249		}
250		defer pool.Close()
251	
252		return dbadmin.WithAdvisoryLock(ctx, pool, dbadmin.TestTemplateLock, func(ctx context.Context) error {
253			var comment *string
254			err := pool.QueryRow(ctx,
255				"SELECT shobj_description(oid, 'pg_database') FROM pg_database WHERE datname = $1", seededTemplateName).Scan(&comment)
256			switch {
257			case err == nil && comment != nil && *comment == want:
258				return nil
259			case err == nil:
260				if _, err := pool.Exec(ctx, "ALTER DATABASE "+seededTemplateName+" WITH IS_TEMPLATE false"); err != nil {
261					return err
262				}
263				if _, err := pool.Exec(ctx, "DROP DATABASE "+seededTemplateName+" WITH (FORCE)"); err != nil {
264					return err
265				}
266			case !errors.Is(err, pgx.ErrNoRows):
267				return err
268			}
269	
270			if _, err := pool.Exec(ctx, "DROP DATABASE IF EXISTS "+seededBuildName+" WITH (FORCE)"); err != nil {
271				return err
272			}
273			if _, err := pool.Exec(ctx, "CREATE DATABASE "+seededBuildName+" TEMPLATE "+templateName); err != nil {
274				return err
275			}
276			build, err := db.NewPool(ctx, maint.WithDatabase(seededBuildName), 2)
277			if err != nil {
278				return err
279			}
280			_, loadErr := seed.EnsureLoaded(ctx, build, SeededUsers)
281			build.Close()
282			if loadErr != nil {
283				return loadErr
284			}
285			for _, stmt := range []string{
286				"ALTER DATABASE " + seededBuildName + " RENAME TO " + seededTemplateName,
287				"ALTER DATABASE " + seededTemplateName + " WITH IS_TEMPLATE true ALLOW_CONNECTIONS false",
288				"COMMENT ON DATABASE " + seededTemplateName + " IS '" + want + "'",
289			} {
290				if _, err := pool.Exec(ctx, stmt); err != nil {
291					return fmt.Errorf("%s: %w", stmt, err)
292				}
293			}
294			return nil
295		})
296	}
297	
298	func migrate(ctx context.Context, info db.ConnInfo) error {
299		pool, err := db.NewPool(ctx, info, 2)
300		if err != nil {
301			return err
302		}
303		defer pool.Close()
304		if err := dbadmin.ApplyDatabaseGrants(ctx, pool, info.Database); err != nil {
305			return err
306		}
307		_, err = migrations.Apply(ctx, info)
308		return err
309	}
310	
311	func connect(t testing.TB, info db.ConnInfo, maxConns int32) *pgxpool.Pool {
312		t.Helper()
313		pool, err := db.NewPool(context.Background(), info, maxConns)
314		if err != nil {
315			t.Fatalf("connect %s: %v", info, err)
316		}
317		t.Cleanup(pool.Close)
318		return pool
319	}
320	
321	func dropDatabase(t testing.TB, admin *pgxpool.Pool, name string) {
322		t.Helper()
323		if _, err := admin.Exec(context.Background(), "DROP DATABASE IF EXISTS "+pgx.Identifier{name}.Sanitize()+" WITH (FORCE)"); err != nil {
324			t.Errorf("drop %s: %v", name, err)
325		}
326	}
327	
328	func uniqueName() string {
329		b := make([]byte, 6)
330		_, _ = rand.Read(b)
331		return "t_" + hex.EncodeToString(b)
332	}
333	
334	func parseURL(raw string) (db.ConnInfo, error) {
335		u, err := url.Parse(raw)
336		if err != nil {
337			return db.ConnInfo{}, err
338		}
339		port := db.DefaultPort
340		if p := u.Port(); p != "" {
341			if port, err = strconv.Atoi(p); err != nil {
342				return db.ConnInfo{}, fmt.Errorf("port: %w", err)
343			}
344		}
345		password, _ := u.User.Password()
346		return db.ConnInfo{
347			Host:     u.Hostname(),
348			Port:     port,
349			Database: trimSlash(u.Path),
350			User:     u.User.Username(),
351			Password: password,
352		}, nil
353	}
354	
355	func trimSlash(p string) string {
356		if len(p) > 0 && p[0] == '/' {
357			return p[1:]
358		}
359		return p
360	}
361	
362	// Connect opens another pool of maxConns connections as info's role, for
363	// tests that run several services (api, worker, mock provider) side by side.
364	func (d *DB) Connect(t testing.TB, info db.ConnInfo, maxConns int32) *pgxpool.Pool {
365		t.Helper()
366		return connect(t, info, maxConns)
367	}
368	
369	// FastForward moves the shared clock to the next due retry while nothing is
370	// in flight, by at most max (shorter than a lease), and returns the jump.
371	// Backoffs and Retry-After windows then pass without real waiting (D9); a
372	// jump never cuts a lease short because no message holds one.
373	func (d *DB) FastForward(t testing.TB, max time.Duration) time.Duration {
374		t.Helper()
375		jump, err := d.FastForwardOnce(max)
376		if err != nil {
377			t.Fatalf("fast forward: %v", err)
378		}
379		return jump
380	}
381	
382	// FastForwardOnce is FastForward for background goroutines: it reports the
383	// error instead of failing the test.
384	func (d *DB) FastForwardOnce(max time.Duration) (time.Duration, error) {
385		var us int64
386		err := d.Admin.QueryRow(context.Background(), `WITH step AS (
387			SELECT least($1::bigint * interval '1 microsecond',
388			             greatest(interval '0', (SELECT min(next_attempt_at) FROM messages WHERE status = 'retry') - clock.app_now())) AS by
389			WHERE NOT EXISTS (SELECT 1 FROM messages WHERE status = 'in_flight'))
390			UPDATE clock.app_clock SET skew = skew + step.by FROM step
391			WHERE id = 1 AND step.by > interval '0'
392			RETURNING (extract(epoch FROM step.by) * 1e6)::bigint`, max.Microseconds()).Scan(&us)
393		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
394			return 0, err
395		}
396		return time.Duration(us) * time.Microsecond, nil
397	}
398	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/e2e/e2e_test.go"
}
```

#### Araç sonucu

```
1	// Package e2e_test holds the end-to-end test of the sample brief (R44). It
2	// drives the HTTP API the way the SPA does, against a real database and the
3	// mocks, in process. Phase 4 grows it milestone by milestone: M2 added the
4	// audience, M3 the content; M4 adds approval, sending and the dashboard.
5	package e2e_test
6	
7	import (
8		"bufio"
9		"context"
10		"crypto/rand"
11		"encoding/hex"
12		"encoding/json"
13		"io"
14		"net/http"
15		"strings"
16		"testing"
17		"time"
18	
19		"scc/internal/content"
20		"scc/internal/testdb"
21		"scc/internal/testkit"
22	)
23	
24	const sampleBrief = "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."
25	
26	type client struct {
27		t    *testing.T
28		base string
29	}
30	
31	func (c client) call(method, path, body, ifMatch string, out any) (int, http.Header) {
32		c.t.Helper()
33		req, err := http.NewRequestWithContext(context.Background(), method, c.base+path, strings.NewReader(body))
34		if err != nil {
35			c.t.Fatal(err)
36		}
37		if method != http.MethodGet {
38			req.Header.Set("Content-Type", "application/json")
39			key := make([]byte, 12)
40			_, _ = rand.Read(key)
41			req.Header.Set("Idempotency-Key", hex.EncodeToString(key))
42		}
43		if ifMatch != "" {
44			req.Header.Set("If-Match", ifMatch)
45		}
46		res, err := http.DefaultClient.Do(req)
47		if err != nil {
48			c.t.Fatal(err)
49		}
50		defer res.Body.Close()
51		raw, _ := io.ReadAll(res.Body)
52		if out != nil {
53			if err := json.Unmarshal(raw, out); err != nil {
54				c.t.Fatalf("%s %s: %d %s", method, path, res.StatusCode, raw)
55			}
56		}
57		return res.StatusCode, res.Header
58	}
59	
60	type detail struct {
61		ID         string `json:"id"`
62		Version    int    `json:"version"`
63		Status     string `json:"status"`
64		Generation struct {
65			InProgress bool `json:"in_progress"`
66		} `json:"generation"`
67		Segment *struct {
68			Source string `json:"source"`
69			Rule   struct {
70				Conditions  json.RawMessage `json:"conditions"`
71				Unmapped    []string        `json:"unmapped"`
72				ChannelHint string          `json:"channel_hint"`
73			} `json:"rule"`
74			Counts struct {
75				SMS   struct{ Reachable int } `json:"sms"`
76				Email struct{ Reachable int } `json:"email"`
77			} `json:"counts"`
78			Warnings []json.RawMessage `json:"warnings"`
79		} `json:"segment"`
80	}
81	
82	func TestSampleBriefEndToEnd(t *testing.T) {
83		d := testdb.Seeded(t)
84		// The mock provider fails now and then, as compose does (R18f).
85		stack := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: testkit.DefaultFaults(), FastForward: true})
86		c := client{t: t, base: stack.URL}
87	
88		// 1. The marketer writes the brief.
89		var created detail
90		if code, h := c.call("POST", "/api/campaigns", `{"brief":"`+sampleBrief+`"}`, "", &created); code != 201 || h.Get("Location") == "" {
91			t.Fatalf("create: %d", code)
92		}
93	
94		// 2. Claude (here mock-llm) turns it into the audience rule (R2b) and the
95		// audience is counted (R4).
96		var generated detail
97		if code, _ := c.call("POST", "/api/campaigns/"+created.ID+"/segment", `{}`, `"1"`, &generated); code != 200 {
98			t.Fatalf("generate: %d", code)
99		}
100		var got detail
101		if code, _ := c.call("GET", "/api/campaigns/"+created.ID, "", "", &got); code != 200 || got.Segment == nil {
102			t.Fatalf("read back: %d", code)
103		}
104		want := `[{"field":"city","op":"in","values":["istanbul"]},` +
105			`{"field":"cart_add_count","op":"gte","value":1,"window_days":30},` +
106			`{"field":"purchase_count","op":"eq","value":0,"window_days":30}]`
107		if string(got.Segment.Rule.Conditions) != want || len(got.Segment.Rule.Unmapped) != 0 || got.Segment.Source != "llm" {
108			t.Fatalf("rule = %s, unmapped %v, source %s", got.Segment.Rule.Conditions, got.Segment.Rule.Unmapped, got.Segment.Source)
109		}
110		sms, email := testkit.SampleBriefReach(t, d.App)
111		if got.Segment.Counts.SMS.Reachable != sms || got.Segment.Counts.Email.Reachable != email {
112			t.Fatalf("reachable sms=%d email=%d, reference sms=%d email=%d",
113				got.Segment.Counts.SMS.Reachable, got.Segment.Counts.Email.Reachable, sms, email)
114		}
115		if len(got.Segment.Warnings) != 0 || got.Version != 2 || got.Status != "draft" || got.Generation.InProgress {
116			t.Fatalf("detail after the audience step: %+v", got)
117		}
118	
119		// 3. The SMS and the e-mail stream in (R7b) and are validated at the end
120		// (R7c); the sample brief raises no R12 warning.
121		deltas, end := c.streamContent(created.ID, `"2"`)
122		if deltas < 5 || end.name != "result" {
123			t.Fatalf("content stream: %d deltas, end %s %s", deltas, end.name, end.data)
124		}
125		var withContent struct {
126			Version int `json:"version"`
127			Content *struct {
128				Source   string            `json:"source"`
129				Warnings []json.RawMessage `json:"warnings"`
130			} `json:"content"`
131		}
132		if err := json.Unmarshal([]byte(end.data), &withContent); err != nil || withContent.Content == nil {
133			t.Fatalf("result: %v %s", err, end.data)
134		}
135		if withContent.Version != 3 || withContent.Content.Source != "llm" || len(withContent.Content.Warnings) != 0 {
136			t.Fatalf("content after generation: %s", end.data)
137		}
138	
139		// 4. In the worst case of the audience (its 40-character name, R10e) the
140		// SMS fits 160 and the subject 80 (R8, R9, Y4).
141		var preview struct {
142			WorstCase struct {
143				SMSLength  int `json:"sms_length"`
144				SubjectLen int `json:"subject_length"`
145			} `json:"worst_case"`
146		}
147		if code, _ := c.call("GET", "/api/campaigns/"+created.ID+"/preview", "", "", &preview); code != 200 {
148			t.Fatalf("preview: %d", code)
149		}
150		if w := preview.WorstCase; w.SMSLength == 0 || w.SMSLength > 160 || w.SubjectLen == 0 || w.SubjectLen > 80 {
151			t.Fatalf("worst case: %+v", w)
152		}
153	
154		// 5. The person approves; there is nothing to accept (R13a, R13e).
155		var approved struct {
156			Status   string `json:"status"`
157			Version  int    `json:"version"`
158			Approval *struct {
159				ApprovedBy string `json:"approved_by"`
160			} `json:"approval"`
161		}
162		if code, _ := c.call("POST", "/api/campaigns/"+created.ID+"/approve", `{}`, `"3"`, &approved); code != 200 ||
163			approved.Status != "approved" || approved.Version != 3 || approved.Approval == nil {
164			t.Fatalf("approve: %d %+v", code, approved)
165		}
166	
167		// 6. Send: the reachable audience is queued (R4c, R14a).
168		var queued struct {
169			Status string         `json:"status"`
170			Queued map[string]int `json:"queued"`
171		}
172		if code, _ := c.call("POST", "/api/campaigns/"+created.ID+"/send", `{}`, `"3"`, &queued); code != 202 ||
173			queued.Status != "sending" || queued.Queued["sms"] != sms || queued.Queued["email"] != email {
174			t.Fatalf("send: %d %+v", code, queued)
175		}
176	
177		// 7. The dashboard's numbers add up at every moment (R20c) until the
178		// campaign completes (R20e).
179		type counters struct {
180			Total, Pending, InFlight, Retry, Sent, Failed, Skipped int
181		}
182		var stats struct {
183			Status string   `json:"status"`
184			Totals counters `json:"totals"`
185		}
186		deadline := time.Now().Add(90 * time.Second)
187		for {
188			var raw struct {
189				Status    string `json:"status"`
190				Expanding bool   `json:"expanding"`
191				Totals    struct {
192					Total    int `json:"total"`
193					Pending  int `json:"pending"`
194					InFlight int `json:"in_flight"`
195					Retry    int `json:"retry"`
196					Sent     int `json:"sent"`
197					Failed   int `json:"failed"`
198					Skipped  int `json:"skipped"`
199				} `json:"totals"`
200			}
201			if code, _ := c.call("GET", "/api/campaigns/"+created.ID+"/stats", "", "", &raw); code != 200 {
202				t.Fatalf("stats: %d", code)
203			}
204			tt := raw.Totals
205			// The worker creates the messages in one transaction (D24): every
206			// snapshot read here shows none of them or all of them.
207			want := sms + email
208			if raw.Expanding {
209				want = 0
210			}
211			if tt.Pending+tt.InFlight+tt.Retry+tt.Sent+tt.Failed+tt.Skipped != tt.Total || tt.Total != want {
212				t.Fatalf("the dashboard does not add up (expanding %v): %+v", raw.Expanding, tt)
213			}
214			stats.Status, stats.Totals = raw.Status, counters(tt)
215			if strings.HasPrefix(raw.Status, "completed") {
216				break
217			}
218			if time.Now().After(deadline) {
219				t.Fatalf("still %s: %+v", raw.Status, tt)
220			}
221			time.Sleep(100 * time.Millisecond)
222		}
223		if stats.Status != "completed" || stats.Totals.Sent != sms+email {
224			t.Fatalf("finished %s with %+v", stats.Status, stats.Totals)
225		}
226	
227		// 8. The two checks of the send (user request, D24): what the dashboard
228		// calls sent is what the provider accepted, no message twice, and the
229		// provider never said "too fast" (its injected 429s are counted apart).
230		for _, ch := range testkit.SendCheck(t, d.Admin, created.ID) {
231			if ch.Sent != ch.Accepted || ch.DuplicateAddresses != 0 || ch.DoubleAccept != 0 || ch.RateLimited != 0 ||
232				ch.Peak > 100 || ch.Requests != ch.Attempts {
233				t.Errorf("send-check %+v", ch)
234			}
235		}
236	
237		// 9. R44, R6d, R8, R9, R10g, R13d: nobody without consent got a message;
238		// every SMS fits 160 and every subject 80 as the provider got them; no
239		// template leftovers; each body is the approved version rendered again,
240		// byte for byte, and the provider got exactly those bytes.
241		ctx := context.Background()
242		var n int
243		if err := d.Admin.QueryRow(ctx, `SELECT count(*) FROM mock_provider.reservations r JOIN messages m ON m.id::text = r.key
244			JOIN users u ON u.id = m.user_id WHERE m.campaign_id = $1 AND
245			((m.channel = 'sms' AND u.sms_consent IS NOT TRUE) OR (m.channel = 'email' AND u.email_consent IS NOT TRUE))`, created.ID).Scan(&n); err != nil || n != 0 {
246			t.Fatalf("%d messages reached people without consent (%v)", n, err)
247		}
248		if err := d.Admin.QueryRow(ctx, `SELECT count(*) FROM mock_provider.reservations r JOIN messages m ON m.id::text = r.key
249			WHERE m.campaign_id = $1 AND (char_length(r.payload->>'text') > 160 OR char_length(r.payload->>'subject') > 80
250			  OR r.payload::text LIKE '%{{%' OR r.payload::text LIKE '%<no value>%' OR r.payload::text LIKE '%null%')`, created.ID).Scan(&n); err != nil || n != 0 {
251			t.Fatalf("%d payloads break a limit or leak a template (%v)", n, err)
252		}
253		rows, err := d.Admin.Query(ctx, `SELECT m.id::text, m.channel, m.vars, m.rendered, r.payload, cv.sms_text, cv.email_subject,
254			cv.email_body, c.approved_sms_footer, c.cta_url, m.content_version_id = c.approved_content_version_id
255			FROM messages m JOIN campaigns c ON c.id = m.campaign_id JOIN content_versions cv ON cv.id = m.content_version_id
256			JOIN mock_provider.reservations r ON r.key = m.id::text WHERE m.campaign_id = $1`, created.ID)
257		if err != nil {
258			t.Fatal(err)
259		}
260		checked := 0
261		for rows.Next() {
262			var (
263				id, channel, footer string
264				vars                map[string]string
265				rendered, payload   map[string]string
266				tpl                 content.Content
267				cta                 *string
268				approvedVersion     bool
269			)
270			if err := rows.Scan(&id, &channel, &vars, &rendered, &payload, &tpl.SMSText, &tpl.EmailSubject, &tpl.EmailBody,
271				&footer, &cta, &approvedVersion); err != nil {
272				t.Fatal(err)
273			}
274			again, err := content.Message(channel, tpl, vars, footer, cta,
275				content.UnsubscribeURL("http://127.0.0.1:8088", testkit.TestUnsubscribeKey, id))
276			if err != nil || !approvedVersion {
277				t.Fatalf("%s: %v (approved version %v)", id, err, approvedVersion)
278			}
279			want := map[string]string{"text": again.Text}
280			if channel == "email" {
281				want = map[string]string{"subject": again.Subject, "body": again.Body}
282			}
283			for k, v := range want {
284				if rendered[k] != v || payload[k] != v {
285					t.Fatalf("%s: %s differs:\n rendered %q\n provider %q\n again    %q", id, k, rendered[k], payload[k], v)
286				}
287			}
288			checked++
289		}
290		if err := rows.Err(); err != nil || checked != sms+email {
291			t.Fatalf("checked %d of %d (%v)", checked, sms+email, err)
292		}
293	}
294	
295	type event struct{ name, data string }
296	
297	// streamContent reads the content stream: the number of field deltas and the
298	// last event.
299	func (c client) streamContent(id, ifMatch string) (int, event) {
300		c.t.Helper()
301		req, err := http.NewRequestWithContext(context.Background(), "POST", c.base+"/api/campaigns/"+id+"/content", strings.NewReader(`{}`))
302		if err != nil {
303			c.t.Fatal(err)
304		}
305		key := make([]byte, 12)
306		_, _ = rand.Read(key)
307		req.Header.Set("Content-Type", "application/json")
308		req.Header.Set("Idempotency-Key", hex.EncodeToString(key))
309		req.Header.Set("If-Match", ifMatch)
310		res, err := http.DefaultClient.Do(req)
311		if err != nil {
312			c.t.Fatal(err)
313		}
314		defer res.Body.Close()
315		sc := bufio.NewScanner(res.Body)
316		sc.Buffer(make([]byte, 1<<20), 1<<20)
317		deltas := 0
318		var cur, last event
319		for sc.Scan() {
320			line := sc.Text()
321			switch {
322			case strings.HasPrefix(line, "event: "):
323				cur.name = strings.TrimPrefix(line, "event: ")
324			case strings.HasPrefix(line, "data: "):
325				cur.data = strings.TrimPrefix(line, "data: ")
326			case line == "" && cur.name != "":
327				if cur.name == "field_delta" {
328					deltas++
329				}
330				last, cur = cur, event{}
331			}
332		}
333		return deltas, last
334	}
335	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/approve_test.go",
 "limit": 60
}
```

#### Araç sonucu

```
1	package api_test
2	
3	import (
4		"context"
5		"encoding/json"
6		"fmt"
7		"io"
8		"net/http"
9		"slices"
10		"strings"
11		"sync"
12		"testing"
13		"time"
14	
15		"scc/internal/testdb"
16		"scc/internal/testkit"
17	)
18	
19	// readySMS fits the sample audience and repeats the brief's offer: no
20	// warnings.
21	const readySMS = "{{first_name}}, sepetindeki ürünler seni bekliyor! %30 indirimle tamamla."
22	
23	func (s server) approve(id, ifMatch, body string) response {
24		s.t.Helper()
25		return s.do("POST", "/api/campaigns/"+id+"/approve", body, map[string]string{"If-Match": ifMatch})
26	}
27	
28	func (s server) send(id, ifMatch string) response {
29		s.t.Helper()
30		return s.do("POST", "/api/campaigns/"+id+"/send", `{}`, map[string]string{"If-Match": ifMatch})
31	}
32	
33	// ready gives a new campaign the sample audience and a hand-written content:
34	// version 3.
35	func (s server) ready(brief, sms string) string {
36		s.t.Helper()
37		id := s.withSegment(brief)
38		body, _ := json.Marshal(map[string]string{
39			"sms_text": sms, "email_subject": "{{first_name}}, sepetinde %30 indirim var",
40			"email_body": "Merhaba {{first_name}},\n\nSepetin seni bekliyor.",
41		})
42		if r := s.do("PUT", "/api/campaigns/"+id+"/content", string(body), map[string]string{"If-Match": `"2"`}); r.status != 200 {
43			s.t.Fatalf("content: %d %s", r.status, r.raw)
44		}
45		return id
46	}
47	
48	func expectCode(t *testing.T, r response, status int, code string) {
49		t.Helper()
50		if r.status != status || r.code() != code {
51			t.Fatalf("got %d %s, want %d %s: %s", r.status, r.code(), status, code, r.raw)
52		}
53	}
54	
55	// revokeAll takes back every consent of the sample audience's city.
56	func revokeAll(t *testing.T, d *testdb.DB) {
57		t.Helper()
58		if _, err := d.Admin.Exec(context.Background(),
59			`UPDATE users SET sms_consent = false, email_consent = false WHERE city_code = 'istanbul'`); err != nil {
60			t.Fatal(err)
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/approve_test.go",
 "offset": 60,
 "limit": 400
}
```

#### Araç sonucu

```
60			t.Fatal(err)
61		}
62	}
63	
64	func warningIDs(t *testing.T, s server, id string) []string {
65		t.Helper()
66		g := s.do("GET", "/api/campaigns/"+id, "", nil)
67		r, _ := g.body["readiness"].(map[string]any)
68		ws, _ := r["warnings"].([]any)
69		out := []string{}
70		for _, w := range ws {
71			out = append(out, w.(map[string]any)["id"].(string))
72		}
73		return out
74	}
75	
76	// R13a, R13e, D19: only a campaign with an audience and a content is
77	// approved, at the version the person saw. The record names who approved it
78	// and when; approval does not change the version (architecture §4).
79	func TestApproveChecksTheCampaign(t *testing.T) {
80		d := testdb.Seeded(t)
81		s := start(t, d)
82		bare := s.create(sampleBrief).body["id"].(string)
83		expectCode(t, s.approve(bare, `"1"`, `{}`), 409, "SEGMENT_REQUIRED")
84		seg := s.withSegment(sampleBrief)
85		expectCode(t, s.approve(seg, `"2"`, `{}`), 409, "CONTENT_REQUIRED")
86		id := s.ready(sampleBrief, readySMS)
87		expectCode(t, s.approve(id, `"2"`, `{}`), 409, "VERSION_CONFLICT")
88		r := s.approve(id, `"3"`, `{}`)
89		if r.status != 200 || r.body["status"] != "approved" || r.body["version"] != float64(3) {
90			t.Fatalf("approve: %d %s", r.status, r.raw)
91		}
92		a, _ := r.body["approval"].(map[string]any)
93		if a["approved_by"] != "demo-operator" || a["approved_at"] == nil || fmt.Sprint(a["channels"]) != "[sms email]" {
94			t.Fatalf("approval record: %v", a)
95		}
96		expectCode(t, s.approve(id, `"3"`, `{}`), 409, "INVALID_TRANSITION")
97	}
98	
99	// R12c, R13g: every warning is accepted one by one and with a reason; the
100	// acceptance is part of the approval record.
101	func TestApproveNeedsTheWarningsAccepted(t *testing.T) {
102		d := testdb.Seeded(t)
103		s := start(t, d)
104		id := s.ready(sampleBrief, "{{first_name}}, sepetindeki ürünler %50 indirimle seni bekliyor!")
105		ids := warningIDs(t, s, id)
106		if len(ids) < 2 {
107			t.Fatalf("warnings %v, want the %%50 and the missing %%30", ids)
108		}
109		r := s.approve(id, `"3"`, `{"acks":[]}`)
110		expectCode(t, r, 422, "WARNINGS_NOT_ACCEPTED")
111		e, _ := r.body["error"].(map[string]any)
112		p, _ := e["params"].(map[string]any)
113		if fmt.Sprint(p["missing"]) != fmt.Sprint(ids) {
114			t.Fatalf("missing %v, want %v", p["missing"], ids)
115		}
116		acks, _ := json.Marshal(ids)
117		expectCode(t, s.approve(id, `"3"`, `{"acks":`+string(acks)+`}`), 422, "APPROVAL_NOTE_REQUIRED")
118		r = s.approve(id, `"3"`, `{"acks":`+string(acks)+`,"note":"Oran bilerek değişti."}`)
119		if r.status != 200 {
120			t.Fatalf("approve: %d %s", r.status, r.raw)
121		}
122		a, _ := r.body["approval"].(map[string]any)
123		var accepted []string
124		for _, w := range a["accepted_warnings"].([]any) {
125			accepted = append(accepted, w.(map[string]any)["id"].(string))
126		}
127		if !slices.Equal(accepted, ids) || a["note"] != "Oran bilerek değişti." {
128			t.Fatalf("approval record: %v", a)
129		}
130	}
131	
132	// R4e: an audience nobody can be reached in blocks approval.
133	func TestApproveRefusesAnEmptyAudience(t *testing.T) {
134		d := testdb.Seeded(t)
135		s := start(t, d)
136		id := s.ready(sampleBrief, readySMS)
137		revokeAll(t, d)
138		expectCode(t, s.approve(id, `"3"`, `{}`), 409, "AUDIENCE_EMPTY")
139	}
140	
141	// Y4, D22: approval measures the content in the audience of now. A longer
142	// name that joined the audience after the content was written pushes the
143	// SMS over 160.
144	func TestApproveMeasuresTheCurrentAudience(t *testing.T) {
145		d := testdb.Seeded(t)
146		s := start(t, d)
147		id := s.ready(sampleBrief, "{{first_name}} "+strings.Repeat("a", 119)) // 40 + 1 + 119 = 160
148		phone := fmt.Sprintf("+90555%07d", 900001)
149		if _, err := d.Admin.Exec(context.Background(), `INSERT INTO users
150			(id, first_name, last_name, phone_raw, phone_e164, city_code, language, sms_consent, email_consent, created_at)
151			VALUES (900001, $1, 'Uzun', $2, $2, 'istanbul', 'tr', true, false, clock.app_now())`,
152			strings.Repeat("Ş", 45), phone); err != nil {
153			t.Fatal(err)
154		}
155		if _, err := d.Admin.Exec(context.Background(), `INSERT INTO user_events (id, user_id, type, occurred_at)
156			SELECT max(id) + 1, 900001, 'cart_add', clock.app_now() - interval '3 days' FROM user_events`); err != nil {
157			t.Fatal(err)
158		}
159		r := s.approve(id, `"3"`, `{}`)
160		expectCode(t, r, 422, "CONTENT_INVALID")
161		if !strings.Contains(r.raw, "SMS_TOO_LONG") {
162			t.Fatalf("errors: %s", r.raw)
163		}
164	}
165	
166	// D8, D20: a running generation would change what is approved; approval
167	// waits for it.
168	func TestApproveWhileGeneratingIsRefused(t *testing.T) {
169		d := testdb.Seeded(t)
170		tap := newTap(false)
171		s := startWith(t, d, testkit.Options{OnRequest: tap.onRequest, SlowDelay: 10 * time.Second})
172		id := s.ready(sampleBrief+" [mock:slow_thinking]", readySMS)
173		ctx, cancel := context.WithCancel(context.Background())
174		done := make(chan struct{})
175		go func() {
176			defer close(done)
177			req, _ := http.NewRequestWithContext(ctx, "POST", s.base+"/api/campaigns/"+id+"/content", strings.NewReader(`{}`))
178			req.Header.Set("Content-Type", "application/json")
179			req.Header.Set("Idempotency-Key", newKey())
180			req.Header.Set("If-Match", `"3"`)
181			if res, err := http.DefaultClient.Do(req); err == nil {
182				_, _ = io.Copy(io.Discard, res.Body)
183				_ = res.Body.Close()
184			}
185		}()
186		t.Cleanup(func() { cancel(); <-done })
187		tap.wait(t)
188		expectCode(t, s.approve(id, `"3"`, `{}`), 409, "GENERATION_IN_PROGRESS")
189	}
190	
191	// R13b: an edit after approval drops it; the campaign is a draft again.
192	func TestEditAfterApprovalDropsIt(t *testing.T) {
193		d := testdb.Seeded(t)
194		s := start(t, d)
195		id := s.ready(sampleBrief, readySMS)
196		if r := s.approve(id, `"3"`, `{}`); r.status != 200 {
197			t.Fatalf("approve: %d %s", r.status, r.raw)
198		}
199		r := s.do("PATCH", "/api/campaigns/"+id, `{"cta_url":"https://shop.example.com/sepet"}`, map[string]string{"If-Match": `"3"`})
200		if r.status != 200 || r.body["status"] != "draft" || r.body["version"] != float64(4) || r.body["approval"] != nil {
201			t.Fatalf("edit: %d %s", r.status, r.raw)
202		}
203	}
204	
205	// R33a, D13: the same key and body get the same answer and one approval;
206	// the same key with another body is refused.
207	func TestApproveReplaysTheSameRequest(t *testing.T) {
208		d := testdb.Seeded(t)
209		s := start(t, d)
210		id := s.ready(sampleBrief, readySMS)
211		h := map[string]string{"If-Match": `"3"`, "Idempotency-Key": newKey()}
212		a := s.do("POST", "/api/campaigns/"+id+"/approve", `{}`, h)
213		b := s.do("POST", "/api/campaigns/"+id+"/approve", `{}`, h)
214		if a.status != 200 || b.status != 200 || a.raw != b.raw {
215			t.Fatalf("replay: %d %d\n%s\n%s", a.status, b.status, a.raw, b.raw)
216		}
217		expectCode(t, s.do("POST", "/api/campaigns/"+id+"/approve", `{"note":"başka"}`, h), 422, "IDEMPOTENCY_KEY_REUSED")
218	}
219	
220	// R33a, D13: a stored answer belongs to the version it was given at: the
221	// same key and body with another If-Match is refused, not replayed.
222	func TestApproveReplayNeedsTheSameVersion(t *testing.T) {
223		d := testdb.Seeded(t)
224		s := start(t, d)
225		id := s.ready(sampleBrief, readySMS)
226		key := newKey()
227		if r := s.do("POST", "/api/campaigns/"+id+"/approve", `{}`, map[string]string{"If-Match": `"3"`, "Idempotency-Key": key}); r.status != 200 {
228			t.Fatalf("approve: %d %s", r.status, r.raw)
229		}
230		expectCode(t, s.do("POST", "/api/campaigns/"+id+"/approve", `{}`, map[string]string{"If-Match": `"4"`, "Idempotency-Key": key}),
231			422, "IDEMPOTENCY_KEY_REUSED")
232	}
233	
234	// R13g, D22: a long tracking link in the content gives a warning that can be
235	// accepted like any other: its id stays short.
236	func TestApproveAcceptsALongLinkWarning(t *testing.T) {
237		d := testdb.Seeded(t)
238		s := start(t, d)
239		id := s.withSegment(sampleBrief)
240		link := "https://kampanya.example.com/sepet?utm_source=sms&utm_campaign=" + strings.Repeat("x", 250)
241		body, _ := json.Marshal(map[string]string{
242			"sms_text": readySMS, "email_subject": "{{first_name}}, sepetinde %30 indirim var",
243			"email_body": "Merhaba {{first_name}},\n\nSepetin seni bekliyor: " + link,
244		})
245		if r := s.do("PUT", "/api/campaigns/"+id+"/content", string(body), map[string]string{"If-Match": `"2"`}); r.status != 200 {
246			t.Fatalf("content: %d %s", r.status, r.raw)
247		}
248		ids := warningIDs(t, s, id)
249		if len(ids) != 1 || !strings.HasPrefix(ids[0], "URL_NOT_IN_BRIEF:") {
250			t.Fatalf("warnings %v, want the link", ids)
251		}
252		acks, _ := json.Marshal(ids)
253		if r := s.approve(id, `"3"`, `{"acks":`+string(acks)+`,"note":"İzleme bağlantısı bilerek eklendi."}`); r.status != 200 {
254			t.Fatalf("approve: %d %s", r.status, r.raw)
255		}
256	}
257	
258	// Y4, R36b: the reason is measured in code points after NFC, where some
259	// characters grow: too long is a 422 on the field, never a database error.
260	func TestApproveMeasuresTheNoteAfterNFC(t *testing.T) {
261		d := testdb.Seeded(t)
262		s := start(t, d)
263		id := s.ready(sampleBrief, readySMS)
264		// 300 code points in the request; U+0958 is two after NFC.
265		grows, _ := json.Marshal(map[string]string{"note": strings.Repeat("\u0958", 300)})
266		r := s.approve(id, `"3"`, string(grows))
267		expectCode(t, r, 422, "VALIDATION_FAILED")
268		e, _ := r.body["error"].(map[string]any)
269		fields, _ := e["errors"].([]any)
270		if len(fields) != 1 || fields[0].(map[string]any)["path"] != "/note" || fields[0].(map[string]any)["code"] != "OUT_OF_RANGE" {
271			t.Fatalf("field errors %v", e["errors"])
272		}
273		fits, _ := json.Marshal(map[string]string{"note": strings.Repeat("🌸", 500)})
274		if r := s.approve(id, `"3"`, string(fits)); r.status != 200 {
275			t.Fatalf("500 code points: %d %s", r.status, r.raw)
276		}
277	}
278	
279	// R13c, D19: only an approved campaign is sent, at its version.
280	func TestSendNeedsAnApprovedCampaign(t *testing.T) {
281		d := testdb.Seeded(t)
282		s := start(t, d)
283		id := s.ready(sampleBrief, readySMS)
284		expectCode(t, s.send(id, `"3"`), 409, "INVALID_TRANSITION")
285		if r := s.approve(id, `"3"`, `{}`); r.status != 200 {
286			t.Fatalf("approve: %d %s", r.status, r.raw)
287		}
288		expectCode(t, s.send(id, `"2"`), 409, "VERSION_CONFLICT")
289	}
290	
291	func messages(t *testing.T, d *testdb.DB, id, channel string) int {
292		return scalar(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND channel = $2`, id, channel)
293	}
294	
295	// R4c, Y8, D3: sending queues one message per reachable person, address and
296	// channel, with the values of the moment; the campaign can no longer be
297	// edited (S8).
298	func TestSendQueuesTheReachableAudience(t *testing.T) {
299		d := testdb.Seeded(t)
300		s := start(t, d)
301		id := s.ready(sampleBrief, readySMS)
302		if r := s.approve(id, `"3"`, `{}`); r.status != 200 {
303			t.Fatalf("approve: %d %s", r.status, r.raw)
304		}
305		r := s.send(id, `"3"`)
306		if r.status != 202 || r.body["status"] != "sending" || r.body["send_started_at"] == nil {
307			t.Fatalf("send: %d %s", r.status, r.raw)
308		}
309		sms, email := testkit.SampleBriefReach(t, d.App)
310		q, _ := r.body["queued"].(map[string]any)
311		if q["sms"] != float64(sms) || q["email"] != float64(email) {
312			t.Fatalf("queued %v, want %d %d", q, sms, email)
313		}
314		testkit.Expand(t, d.App, id)
315		if messages(t, d, id, "sms") != sms || messages(t, d, id, "email") != email {
316			t.Fatal("messages differ from the reachable audience")
317		}
318		if n := scalar(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1
319			AND (status <> 'pending' OR vars->>'first_name' IS NULL OR id <> message_id(campaign_id, channel, user_id))`, id); n != 0 {
320			t.Fatalf("%d messages are not fresh, snapshotted and keyed by message_id()", n)
321		}
322		// Users 17 and 18 share a phone number: one SMS (Y8).
323		if n := scalar(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND channel = 'sms' AND user_id IN (17, 18)`, id); n != 1 {
324			t.Fatalf("%d SMS for one shared number", n)
325		}
326		expectCode(t, s.do("PATCH", "/api/campaigns/"+id, `{"cta_url":"https://shop.example.com"}`, map[string]string{"If-Match": `"3"`}), 409, "INVALID_TRANSITION")
327	}
328	
329	// R14a, D24: the send answers as soon as the campaign is sending, with the
330	// audience it will queue; the worker creates the messages afterwards. Until
331	// then the live status says so.
332	func TestSendAnswersBeforeTheMessagesExist(t *testing.T) {
333		d := testdb.Seeded(t)
334		s := start(t, d)
335		id := s.ready(sampleBrief, readySMS)
336		if r := s.approve(id, `"3"`, `{}`); r.status != 200 {
337			t.Fatalf("approve: %d %s", r.status, r.raw)
338		}
339		r := s.send(id, `"3"`)
340		if r.status != 202 {
341			t.Fatalf("send: %d %s", r.status, r.raw)
342		}
343		sms, email := testkit.SampleBriefReach(t, d.App)
344		q, _ := r.body["queued"].(map[string]any)
345		if q["sms"] != float64(sms) || q["email"] != float64(email) {
346			t.Fatalf("queued %v, want %d %d", q, sms, email)
347		}
348		if n := messages(t, d, id, "sms") + messages(t, d, id, "email"); n != 0 {
349			t.Fatalf("%d messages before the expansion", n)
350		}
351		if st := s.do("GET", "/api/campaigns/"+id+"/stats", "", nil); st.body["expanding"] != true || st.body["status"] != "sending" {
352			t.Fatalf("stats before the expansion: %s", st.raw)
353		}
354		testkit.Expand(t, d.App, id)
355		if messages(t, d, id, "sms") != sms || messages(t, d, id, "email") != email {
356			t.Fatal("the expansion did not queue the reachable audience")
357		}
358		if st := s.do("GET", "/api/campaigns/"+id+"/stats", "", nil); st.body["expanding"] != false {
359			t.Fatalf("stats after the expansion: %s", st.raw)
360		}
361	}
362	
363	// R4f, Y6: a closed channel creates no messages.
364	func TestSendSkipsAClosedChannel(t *testing.T) {
365		d := testdb.Seeded(t)
366		s := start(t, d)
367		c := s.do("POST", "/api/campaigns", `{"brief":"`+sampleBrief+`","channels":["sms"]}`, nil)
368		id := c.body["id"].(string)
369		if r := s.do("PUT", "/api/campaigns/"+id+"/segment", sampleRule, map[string]string{"If-Match": `"1"`}); r.status != 200 {
370			t.Fatalf("segment: %d %s", r.status, r.raw)
371		}
372		body, _ := json.Marshal(map[string]string{"sms_text": readySMS, "email_subject": "Konu", "email_body": "Gövde"})
373		if r := s.do("PUT", "/api/campaigns/"+id+"/content", string(body), map[string]string{"If-Match": `"2"`}); r.status != 200 {
374			t.Fatalf("content: %d %s", r.status, r.raw)
375		}
376		if r := s.approve(id, `"3"`, `{}`); r.status != 200 {
377			t.Fatalf("approve: %d %s", r.status, r.raw)
378		}
379		if r := s.send(id, `"3"`); r.status != 202 {
380			t.Fatalf("send: %d %s", r.status, r.raw)
381		}
382		testkit.Expand(t, d.App, id)
383		sms, _ := testkit.SampleBriefReach(t, d.App)
384		if messages(t, d, id, "email") != 0 || messages(t, d, id, "sms") != sms {
385			t.Fatal("a closed channel got messages")
386		}
387	}
388	
389	// R4e: when nobody is reachable at send time nothing is queued and the
390	// campaign stays approved.
391	func TestSendRollsBackAnEmptyAudience(t *testing.T) {
392		d := testdb.Seeded(t)
393		s := start(t, d)
394		id := s.ready(sampleBrief, readySMS)
395		if r := s.approve(id, `"3"`, `{}`); r.status != 200 {
396			t.Fatalf("approve: %d %s", r.status, r.raw)
397		}
398		revokeAll(t, d)
399		expectCode(t, s.send(id, `"3"`), 409, "AUDIENCE_EMPTY")
400		if n := scalar(t, d, `SELECT count(*) FROM campaigns WHERE id = $1 AND status = 'approved' AND send_started_at IS NULL`, id); n != 1 {
401			t.Fatal("the campaign left approved")
402		}
403		if n := scalar(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1`, id); n != 0 {
404			t.Fatalf("%d messages kept", n)
405		}
406	}
407	
408	// R33b, R16d: twenty parallel sends make one run; a repeated request with
409	// the same key gets the same 202.
410	func TestParallelSendsMakeOneRun(t *testing.T) {
411		d := testdb.Seeded(t)
412		s := start(t, d)
413		id := s.ready(sampleBrief, readySMS)
414		if r := s.approve(id, `"3"`, `{}`); r.status != 200 {
415			t.Fatalf("approve: %d %s", r.status, r.raw)
416		}
417		key := newKey()
418		var (
419			wg     sync.WaitGroup
420			mu     sync.Mutex
421			status []int
422			bodies []string
423		)
424		for i := 0; i < 20; i++ {
425			wg.Add(1)
426			go func(i int) {
427				defer wg.Done()
428				k := newKey()
429				if i < 2 {
430					k = key // two of them are the same request
431				}
432				req, _ := http.NewRequestWithContext(context.Background(), "POST", s.base+"/api/campaigns/"+id+"/send", strings.NewReader(`{}`))
433				req.Header.Set("Content-Type", "application/json")
434				req.Header.Set("Idempotency-Key", k)
435				req.Header.Set("If-Match", `"3"`)
436				res, err := http.DefaultClient.Do(req)
437				if err != nil {
438					return
439				}
440				raw, _ := io.ReadAll(res.Body)
441				_ = res.Body.Close()
442				mu.Lock()
443				defer mu.Unlock()
444				status = append(status, res.StatusCode)
445				if res.StatusCode == 202 {
446					bodies = append(bodies, string(raw))
447				}
448			}(i)
449		}
450		wg.Wait()
451		runs := map[string]bool{}
452		for _, b := range bodies {
453			runs[b] = true
454		}
455		if len(status) != 20 || len(runs) != 1 || slices.ContainsFunc(status, func(c int) bool { return c != 202 && c != 409 }) {
456			t.Fatalf("statuses %v, %d distinct 202 bodies", status, len(runs))
457		}
458		testkit.Expand(t, d.App, id)
459		sms, email := testkit.SampleBriefReach(t, d.App)
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/approve_test.go",
 "offset": 459,
 "limit": 300
}
```

#### Araç sonucu

```
459		sms, email := testkit.SampleBriefReach(t, d.App)
460		if n := scalar(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1`, id); n != sms+email {
461			t.Fatalf("%d messages, want %d", n, sms+email)
462		}
463	}
464	
465	// R14a: the send to the whole seed (5,000 people, about 7,000 messages)
466	// answers within 500 ms, here under the race detector too: it counts the
467	// audience and leaves the messages to the worker (D24).
468	func TestSendOfTheWholeSeedIsQuick(t *testing.T) {
469		d := testdb.Seeded(t)
470		s := start(t, d)
471		id := s.create(sampleBrief).body["id"].(string)
472		everyone := `{"conditions":[{"field":"language","op":"in","values":["tr","en"]}]}`
473		if r := s.do("PUT", "/api/campaigns/"+id+"/segment", everyone, map[string]string{"If-Match": `"1"`}); r.status != 200 {
474			t.Fatalf("segment: %d %s", r.status, r.raw)
475		}
476		body, _ := json.Marshal(map[string]string{"sms_text": readySMS, "email_subject": "Konu %30", "email_body": "Gövde"})
477		if r := s.do("PUT", "/api/campaigns/"+id+"/content", string(body), map[string]string{"If-Match": `"2"`}); r.status != 200 {
478			t.Fatalf("content: %d %s", r.status, r.raw)
479		}
480		acks, _ := json.Marshal(warningIDs(t, s, id))
481		if r := s.approve(id, `"3"`, `{"acks":`+string(acks)+`,"note":"Herkese duyuru."}`); r.status != 200 {
482			t.Fatalf("approve: %d %s", r.status, r.raw)
483		}
484		began := time.Now()
485		r := s.send(id, `"3"`)
486		took := time.Since(began)
487		if r.status != 202 {
488			t.Fatalf("send: %d %s", r.status, r.raw)
489		}
490		q, _ := r.body["queued"].(map[string]any)
491		sms, _ := q["sms"].(float64)
492		email, _ := q["email"].(float64)
493		t.Logf("send took %v for %v messages", took, sms+email)
494		if sms+email < 5000 || took > 500*time.Millisecond {
495			t.Fatalf("send took %v for %v messages", took, sms+email)
496		}
497		testkit.Expand(t, d.App, id)
498		if n := scalar(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1`, id); n != int(sms+email) {
499			t.Fatalf("%d messages, %v queued", n, sms+email)
500		}
501	}
502	
503	// User request, D24: the demo brief selects thousands of people without the
504	// broad-audience warning, and its content raises no accuracy warning, so the
505	// demo goes straight to approval.
506	func TestDemoBriefAudience(t *testing.T) {
507		d := testdb.Seeded(t)
508		s := start(t, d)
509		id := s.create(testkit.DemoBrief).body["id"].(string)
510		r := s.generate(id, `"1"`)
511		if r.status != 200 {
512			t.Fatalf("segment: %d %s", r.status, r.raw)
513		}
514		seg, _ := r.body["segment"].(map[string]any)
515		rule, _ := seg["rule"].(map[string]any)
516		got, _ := json.Marshal(rule["conditions"])
517		want := `[{"field":"language","op":"in","values":["tr"]},{"field":"purchase_count","op":"gte","value":1,"window_days":180}]`
518		if string(got) != want {
519			t.Fatalf("rule %s, want %s", got, want)
520		}
521		counts, _ := seg["counts"].(map[string]any)
522		reach := func(ch string) float64 { return counts[ch].(map[string]any)["reachable"].(float64) }
523		if ws, _ := seg["warnings"].([]any); len(ws) != 0 || reach("sms") < 1500 || reach("email") < 1500 {
524			t.Fatalf("warnings %v, reachable sms %v email %v", seg["warnings"], reach("sms"), reach("email"))
525		}
526		resp, ev := s.streamContent(id, `"2"`)
527		end := last(t, ev)
528		c, _ := end.data["content"].(map[string]any)
529		if resp.status != 200 || end.name != "result" || len(c["warnings"].([]any)) != 0 {
530			t.Fatalf("content: %d %s %v", resp.status, end.name, end.data)
531		}
532	}
533	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/mockllm/mockllm.go",
 "limit": 120
}
```

#### Araç sonucu

```
1	// Package mockllm imitates the Anthropic Messages API on the wire (D6, D21):
2	// the request checks of the real API, its response, stream and error shapes,
3	// and small Turkish "brains" that turn a brief into a segment rule and into
4	// campaign texts. Scenarios make it fail in each documented way; a brief
5	// picks one with a [mock:<name>] directive, MOCK_LLM_SCENARIO sets the
6	// default.
7	package mockllm
8	
9	import (
10		"bytes"
11		"context"
12		"crypto/rand"
13		"crypto/sha256"
14		"encoding/binary"
15		"encoding/hex"
16		"encoding/json"
17		"fmt"
18		"io"
19		"log/slog"
20		mrand "math/rand/v2"
21		"net/http"
22		"slices"
23		"strings"
24		"sync"
25		"time"
26	
27		"scc/internal/httpx"
28		"scc/internal/llm"
29	)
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
48		"slow", "uninterpretable",
49		// Content (R12, R8c, R10b) and streams (R7d, R26a).
50		"wrong_discount", "invented_link", "sms_too_long", "sms_too_long_once", "unknown_variable",
51		"stream_error", "stream_error_once", "cut", "slow_stream", "slow_thinking", "stall", "ping_gap",
52	}
53	
54	// Deps are the mock LLM's dependencies.
55	type Deps struct {
56		Log *slog.Logger
57		// Scenario is the default scenario (MOCK_LLM_SCENARIO).
58		Scenario string
59		// SlowDelay is how long the slow scenarios hold a request or a stream;
60		// zero means two minutes.
61		SlowDelay time.Duration
62		// ChunkDelay is the pause between streamed chunks (MOCK_LLM_CHUNK_DELAY_MS).
63		ChunkDelay time.Duration
64		// OnRequest, when set, receives the body of every authenticated
65		// /v1/messages request before it is answered (tests: golden request,
66		// R30d).
67		OnRequest func(body []byte)
68	}
69	
70	// maxBody bounds a request body.
71	const maxBody = 1 << 20
72	
73	// maxSeen bounds the request memory of the "_once" scenarios.
74	const maxSeen = 10000
75	
76	type mock struct {
77		d    Deps
78		mu   sync.Mutex
79		seen map[[32]byte]int
80	}
81	
82	// NewHandler returns the mock LLM's HTTP handler.
83	func NewHandler(d Deps) http.Handler {
84		if d.Scenario == "" {
85			d.Scenario = "ok"
86		}
87		if d.Log == nil {
88			d.Log = slog.New(slog.NewTextHandler(io.Discard, nil))
89		}
90		if d.SlowDelay == 0 {
91			d.SlowDelay = 2 * time.Minute
92		}
93		m := &mock{d: d, seen: map[[32]byte]int{}}
94		mux := http.NewServeMux()
95		live := httpx.Liveness("mock-llm")
96		mux.HandleFunc("GET /healthz", live)
97		mux.HandleFunc("GET /readyz", live)
98		mux.HandleFunc("POST /v1/messages", m.messages)
99		return mux
100	}
101	
102	// sighting counts how often this exact body arrived (1 for the first time).
103	func (m *mock) sighting(key [32]byte) int {
104		m.mu.Lock()
105		defer m.mu.Unlock()
106		if len(m.seen) >= maxSeen {
107			clear(m.seen)
108		}
109		m.seen[key]++
110		return m.seen[key]
111	}
112	
113	func requestID() string {
114		b := make([]byte, 12)
115		_, _ = rand.Read(b)
116		return "req_mock_" + hex.EncodeToString(b)
117	}
118	
119	func writeError(w http.ResponseWriter, e *apiError) {
120		httpx.WriteJSON(w, e.status, map[string]any{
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
51	            # Server-sent events must not be buffered.
52	            proxy_buffering off;
53	            proxy_read_timeout 1h;
54	        }
55	
56	        location / {
57	            try_files $uri $uri/ /index.html;
58	        }
59	    }
60	}
61	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/i18n/tr.ts",
 "limit": 80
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
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/policy/errorcodes_test.go"
}
```

#### Araç sonucu

```
1	package policy_test
2	
3	import (
4		"regexp"
5		"slices"
6		"strings"
7		"testing"
8	
9		"scc/internal/apperr"
10		"scc/internal/content"
11	)
12	
13	// codeRow is a table row of docs/api.md that starts with a code: "| `CODE` |".
14	var codeRow = regexp.MustCompile("(?m)^\\| `([A-Z0-9_]+)` \\|")
15	
16	// section is the part of a markdown text under the heading that starts with
17	// start, up to the next heading of the same or a higher level.
18	func section(t *testing.T, text, start string) string {
19		t.Helper()
20		i := strings.Index(text, "\n"+start)
21		if i < 0 {
22			t.Fatalf("no %q section", start)
23		}
24		level := len(strings.Fields(start)[0])
25		lines := strings.Split(text[i+1:], "\n")
26		var b strings.Builder
27		for n, line := range lines {
28			if n > 0 && strings.HasPrefix(line, "#") && len(line)-len(strings.TrimLeft(line, "#")) <= level {
29				break
30			}
31			b.WriteString(line)
32			b.WriteByte('\n')
33		}
34		return b.String()
35	}
36	
37	func matches(re *regexp.Regexp, text string) map[string]bool {
38		out := map[string]bool{}
39		for _, m := range re.FindAllStringSubmatch(text, -1) {
40			out[m[1]] = true
41		}
42		return out
43	}
44	
45	// Y24, CLAUDE.md recipe "Yeni API hata kodu": every machine code the API can
46	// return is documented in docs/api.md and has a Turkish text in
47	// web/src/i18n/errors.ts; nothing is documented that the code cannot return.
48	func TestErrorCodesDocumented(t *testing.T) {
49		docs := readFile(t, "docs/api.md")
50		texts := readFile(t, "web/src/i18n/errors.ts")
51	
52		// The two tables under "## Hata kodları"; the content warnings have their
53		// own table and test.
54		documented := matches(codeRow, section(t, docs, "## Hata kodları"))
55		// Keys of errorMessages and fieldMessages: "  CODE: '...'".
56		key := regexp.MustCompile(`(?m)^\s+([A-Z0-9_]+): '`)
57		translated := map[string]bool{}
58		for _, m := range key.FindAllStringSubmatch(texts, -1) {
59			translated[m[1]] = true
60		}
61	
62		codes := append(apperr.Codes(), apperr.FieldCodes...)
63		for _, c := range codes {
64			if !documented[c] {
65				t.Errorf("%s is not in the docs/api.md tables", c)
66			}
67			if !translated[c] {
68				t.Errorf("%s has no Turkish text in web/src/i18n/errors.ts", c)
69			}
70		}
71		for c := range documented {
72			if !slices.Contains(codes, c) {
73				t.Errorf("docs/api.md documents %s, which the API does not return", c)
74			}
75		}
76		// Front-end-only codes are allowed in errors.ts (e.g. NETWORK).
77		if !strings.Contains(texts, "NETWORK:") {
78			t.Error("errors.ts lacks the NETWORK text for failed requests")
79		}
80	}
81	
82	// R12, CLAUDE.md recipe "Yeni doğruluk kontrolü": every content warning code
83	// is in the warnings table of docs/api.md and has a Turkish text in
84	// contentWarningText (web/src/i18n/tr.ts); neither lists a code the content
85	// checks cannot give.
86	func TestContentWarningsDocumented(t *testing.T) {
87		documented := matches(codeRow, section(t, readFile(t, "docs/api.md"), "### İçerik uyarıları"))
88	
89		tr := readFile(t, "web/src/i18n/tr.ts")
90		start := strings.Index(tr, "export function contentWarningText")
91		if start < 0 {
92			t.Fatal("web/src/i18n/tr.ts has no contentWarningText")
93		}
94		body := tr[start:]
95		if end := strings.Index(body, "\n}\n"); end >= 0 {
96			body = body[:end]
97		}
98		translated := matches(regexp.MustCompile(`case '([A-Z0-9_]+)':`), body)
99	
100		codes := content.WarningCodes()
101		for _, c := range codes {
102			if !documented[c] {
103				t.Errorf("%s is not in the docs/api.md warnings table", c)
104			}
105			if !translated[c] {
106				t.Errorf("%s has no Turkish text in contentWarningText", c)
107			}
108		}
109		for c := range documented {
110			if !slices.Contains(codes, c) {
111				t.Errorf("docs/api.md documents the warning %s, which the content checks do not give", c)
112			}
113		}
114		for c := range translated {
115			if !slices.Contains(codes, c) {
116				t.Errorf("contentWarningText translates %s, which the content checks do not give", c)
117			}
118		}
119	}
120	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/policy/statewrites_test.go"
}
```

#### Araç sonucu

```
1	package policy_test
2	
3	import (
4		"io/fs"
5		"os"
6		"path/filepath"
7		"regexp"
8		"strings"
9		"testing"
10	)
11	
12	// statusWrite finds an UPDATE of campaigns or messages that assigns status a
13	// SQL value ($n or a literal), also when the statement is split over
14	// concatenated string literals. Go assignments (s.Status = x) do not match.
15	var statusWrite = regexp.MustCompile(`(?is)\bUPDATE\s+(campaigns|messages)\b[^;]{0,800}?\bstatus\s*=\s*(\$\d|')`)
16	
17	// D8, CLAUDE.md invariants: campaign and message statuses change only
18	// through the state machines, which live in internal/campaign (campaigns)
19	// and internal/dispatch (messages). An UPDATE that sets status anywhere else
20	// bypasses the transition table.
21	func TestStatusWritesOnlyInStateMachines(t *testing.T) {
22		root := repoRoot(t)
23		allowed := []string{
24			filepath.Join("backend", "internal", "campaign") + string(filepath.Separator),
25			filepath.Join("backend", "internal", "dispatch") + string(filepath.Separator),
26		}
27		found := 0
28		err := filepath.WalkDir(filepath.Join(root, "backend"), func(path string, d fs.DirEntry, err error) error {
29			if err != nil {
30				return err
31			}
32			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
33				return nil
34			}
35			rel, _ := filepath.Rel(root, path)
36			raw, err := os.ReadFile(path)
37			if err != nil {
38				return err
39			}
40			if !statusWrite.Match(raw) {
41				return nil
42			}
43			for _, a := range allowed {
44				if strings.HasPrefix(rel, a) {
45					found++
46					return nil
47				}
48			}
49			t.Errorf("%s updates a campaign or message status outside the state machines", rel)
50			return nil
51		})
52		if err != nil {
53			t.Fatal(err)
54		}
55		if found == 0 {
56			t.Fatal("no status write found in the state machines; the pattern no longer matches the code")
57		}
58	}
59	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/dbadmin/dbadmin_test.go",
 "limit": 140
}
```

#### Araç sonucu

```
1	package dbadmin_test
2	
3	import (
4		"context"
5		"errors"
6		"slices"
7		"testing"
8	
9		"github.com/jackc/pgx/v5/pgconn"
10		"github.com/jackc/pgx/v5/pgxpool"
11	
12		"scc/internal/testdb"
13	)
14	
15	// expectedGrants is the table privilege matrix (D16). Every table in the
16	// managed schemas must be listed; a new table without an entry fails the test,
17	// so its grants are decided explicitly (CLAUDE.md: new migration recipe).
18	var expectedGrants = map[string]map[string][]string{
19		"public.cities":           {"scc_app": {"SELECT"}},
20		"public.users":            {"scc_app": {"SELECT"}},
21		"public.user_events":      {"scc_app": {"SELECT"}},
22		"public.seed_meta":        {"scc_app": {"SELECT"}},
23		"public.goose_db_version": {},
24		"clock.app_clock":         {"scc_app": {"SELECT"}, "scc_mock": {"SELECT"}},
25		"public.campaigns":        {"scc_app": {"SELECT", "INSERT", "UPDATE"}},
26		"public.messages":         {"scc_app": {"SELECT", "INSERT", "UPDATE"}},
27		// Versions and LLM records are append-only for the application (D16).
28		"public.segment_versions":    {"scc_app": {"SELECT", "INSERT"}},
29		"public.content_versions":    {"scc_app": {"SELECT", "INSERT"}},
30		"public.llm_calls":           {"scc_app": {"SELECT", "INSERT"}},
31		"public.send_attempts":       {"scc_app": {"SELECT", "INSERT"}},
32		"public.send_audiences":      {"scc_app": {"SELECT", "INSERT"}},
33		"public.rate_limits":         {"scc_app": {"SELECT", "UPDATE"}},
34		"public.idempotency_keys":    {"scc_app": {"SELECT", "INSERT", "UPDATE", "DELETE"}},
35		"mock_provider.reservations": {"scc_mock": {"SELECT", "INSERT", "UPDATE"}},
36		"mock_provider.request_log":  {"scc_mock": {"SELECT", "INSERT"}},
37	}
38	
39	var privileges = []string{"SELECT", "INSERT", "UPDATE", "DELETE", "TRUNCATE", "REFERENCES", "TRIGGER"}
40	
41	func TestGrantsMatrix(t *testing.T) {
42		d := testdb.New(t)
43		ctx := context.Background()
44	
45		rows, err := d.Admin.Query(ctx, `SELECT schemaname || '.' || tablename FROM pg_tables
46			WHERE schemaname IN ('public', 'clock', 'mock_provider') ORDER BY 1`)
47		if err != nil {
48			t.Fatal(err)
49		}
50		var tables []string
51		for rows.Next() {
52			var name string
53			if err := rows.Scan(&name); err != nil {
54				t.Fatal(err)
55			}
56			tables = append(tables, name)
57		}
58		if err := rows.Err(); err != nil {
59			t.Fatal(err)
60		}
61	
62		for _, table := range tables {
63			want, ok := expectedGrants[table]
64			if !ok {
65				t.Errorf("table %s has no entry in the grants matrix", table)
66				continue
67			}
68			for _, role := range []string{"scc_app", "scc_mock"} {
69				for _, priv := range privileges {
70					var has bool
71					if err := d.Admin.QueryRow(ctx, "SELECT has_table_privilege($1, $2, $3)", role, table, priv).Scan(&has); err != nil {
72						t.Fatal(err)
73					}
74					if expected := slices.Contains(want[role], priv); has != expected {
75						t.Errorf("%s %s on %s: got %v, want %v", role, priv, table, has, expected)
76					}
77				}
78			}
79		}
80		for table := range expectedGrants {
81			if !slices.Contains(tables, table) {
82				t.Errorf("matrix lists %s, which does not exist", table)
83			}
84		}
85	}
86	
87	func expectDenied(t *testing.T, pool *pgxpool.Pool, role, sql string) {
88		t.Helper()
89		_, err := pool.Exec(context.Background(), sql)
90		var pgErr *pgconn.PgError
91		if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
92			t.Errorf("%s: %q: got %v, want SQLSTATE 42501 (insufficient privilege)", role, sql, err)
93		}
94	}
95	
96	func expectAllowed(t *testing.T, pool *pgxpool.Pool, role, sql string) {
97		t.Helper()
98		if _, err := pool.Exec(context.Background(), sql); err != nil {
99			t.Errorf("%s: %q: %v", role, sql, err)
100		}
101	}
102	
103	func TestRoleBoundaries(t *testing.T) {
104		d := testdb.New(t)
105	
106		for _, sql := range []string{
107			"CREATE TABLE public.x (i int)",
108			"CREATE TEMP TABLE x (i int)",
109			"CREATE SCHEMA x",
110			"INSERT INTO users (id, first_name, last_name, language, created_at) VALUES (999999, 'a', 'b', 'tr', now())",
111			"UPDATE clock.app_clock SET skew = interval '1 day'",
112			"SELECT * FROM goose_db_version",
113			"CREATE TABLE mock_provider.x (i int)",
114			// Immutable versions and LLM records (D16).
115			"UPDATE segment_versions SET seq = seq",
116			"DELETE FROM segment_versions",
117			"UPDATE content_versions SET seq = seq",
118			"DELETE FROM content_versions",
119			"UPDATE llm_calls SET attempt = attempt",
120			"DELETE FROM llm_calls",
121			"DELETE FROM messages",
122			"DELETE FROM campaigns",
123			"UPDATE send_attempts SET latency_ms = 0",
124			"DELETE FROM send_attempts",
125			"UPDATE send_audiences SET user_ids = '{}'",
126			"DELETE FROM send_audiences",
127			"INSERT INTO rate_limits (channel) VALUES ('sms')",
128			"SELECT * FROM mock_provider.reservations",
129		} {
130			expectDenied(t, d.App, "scc_app", sql)
131		}
132		expectAllowed(t, d.App, "scc_app", "SELECT count(*) FROM users")
133		expectAllowed(t, d.App, "scc_app", "SELECT app_now()")
134		expectAllowed(t, d.App, "scc_app", "SELECT message_id('00000000-0000-0000-0000-000000000001', 'sms', 1)")
135	
136		for _, sql := range []string{
137			"SELECT * FROM public.users",
138			"SELECT * FROM public.messages",
139			"SELECT * FROM public.campaigns",
140			"SELECT * FROM public.send_attempts",
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/llm/prompt_test.go"
}
```

#### Araç sonucu

```
1	package llm_test
2	
3	import (
4		"crypto/sha256"
5		"encoding/hex"
6		"testing"
7	
8		"scc/internal/llm"
9	)
10	
11	// publishedPrompts pins every released prompt (R32, D20): an llm_calls row
12	// names its prompt by version only, so a released text never changes. A new
13	// wording is a new file (CLAUDE.md recipe "Yeni prompt sürümü") whose digest
14	// is added here when it is released.
15	var publishedPrompts = map[string]string{
16		"segment.v1": "2a626d94517d6e904e61e1de5ad96710137cf9b8dd4a12ee8e250b029d18d1a3",
17		"content.v1": "0efba60f6c573eb8729126a4118e07747cc7919604ead3b376ef5f6253bcca99",
18	}
19	
20	func TestPublishedPromptsDoNotChange(t *testing.T) {
21		versions := llm.PromptVersions()
22		if len(versions) != len(publishedPrompts) {
23			t.Errorf("prompt files %v, %d pinned digests", versions, len(publishedPrompts))
24		}
25		for _, v := range versions {
26			want, ok := publishedPrompts[v]
27			if !ok {
28				t.Errorf("%s has no pinned digest; pin it when the prompt is released", v)
29				continue
30			}
31			sum := sha256.Sum256([]byte(llm.Prompt(v)))
32			if got := hex.EncodeToString(sum[:]); got != want {
33				t.Errorf("%s changed (digest %s); a new wording needs a new version", v, got)
34			}
35		}
36	}
37	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/llm/prompt.go"
}
```

#### Araç sonucu

```
1	package llm
2	
3	import (
4		"embed"
5		"slices"
6		"strings"
7	)
8	
9	// Prompt versions. A prompt never changes once released: a new wording is a
10	// new file and a new version, so every llm_calls row names the exact text it
11	// was sent with (CLAUDE.md recipe "Yeni prompt sürümü").
12	const (
13		PromptSegmentV1 = "segment.v1"
14		PromptContentV1 = "content.v1"
15	)
16	
17	//go:embed prompts/*.txt
18	var prompts embed.FS
19	
20	// Prompt returns the system prompt of a version; it panics on an unknown
21	// version, which is a programming error caught by the tests.
22	func Prompt(version string) string {
23		b, err := prompts.ReadFile("prompts/" + version + ".txt")
24		if err != nil {
25			panic("llm: unknown prompt version " + version)
26		}
27		return strings.TrimSpace(string(b))
28	}
29	
30	// PromptVersions lists the embedded prompt versions, sorted.
31	func PromptVersions() []string {
32		entries, err := prompts.ReadDir("prompts")
33		if err != nil {
34			panic("llm: prompts directory missing")
35		}
36		var out []string
37		for _, e := range entries {
38			if name, ok := strings.CutSuffix(e.Name(), ".txt"); ok {
39				out = append(out, name)
40			}
41		}
42		slices.Sort(out)
43		return out
44	}
45	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/llm/runner.go",
 "offset": 140,
 "limit": 400
}
```

#### Araç sonucu

```
140		Effort          string
141		Stream          bool
142		Latency         time.Duration
143		FirstEvent      time.Duration // streamed calls: until the first byte
144		HTTPStatus      int
145		InputTokens     int64
146		OutputTokens    int64
147		StopReason      string
148		RefusalCategory string
149		Outcome         string
150		ErrorCode       string
151		Issues          []jsonx.Issue
152		RawOutput       string
153	}
154	
155	// Recorder stores an attempt. The runner calls it with a context that is not
156	// canceled when the client goes away, so every attempt is recorded (R32).
157	type Recorder func(ctx context.Context, a Attempt) error
158	
159	// Result is a step that ended with a usable answer.
160	type Result struct {
161		RunID        string
162		Attempts     int
163		CallID       string // the attempt whose output was accepted
164		Output       string
165		Value        any
166		Final        bool
167		ServedModel  string
168		FallbackUsed bool
169	}
170	
171	// FailureKind classifies a step that ended without a usable answer.
172	type FailureKind string
173	
174	// Failure kinds; the campaign service maps them to API error codes.
175	const (
176		FailOutputInvalid FailureKind = "output_invalid"
177		FailRefused       FailureKind = "refused"
178		FailUnavailable   FailureKind = "unavailable"
179		FailTimeout       FailureKind = "timeout"
180		FailRejected      FailureKind = "rejected"
181		FailAuth          FailureKind = "auth"
182		FailCanceled      FailureKind = "canceled"
183	)
184	
185	// Failure is the error of a step that produced no usable answer.
186	type Failure struct {
187		Kind            FailureKind
188		Attempts        int
189		Issues          []jsonx.Issue // the last attempt's issues (output_invalid)
190		RefusalCategory string
191		HTTPStatus      int
192	}
193	
194	func (f *Failure) Error() string {
195		return "llm step failed: " + string(f.Kind) + " after " + strconv.Itoa(f.Attempts) + " call(s)"
196	}
197	
198	// Config configures a Runner.
199	type Config struct {
200		Client   anthropic.Client
201		Provider string // "mock" or "claude"
202		Model    string
203		Effort   string
204		Fallback bool
205		// CallTimeout bounds one call, StepTimeout the whole step; zero means the
206		// defaults.
207		CallTimeout time.Duration
208		StepTimeout time.Duration
209		// Stream bounds streamed calls; zero values mean DefaultStreamTimers.
210		Stream StreamTimers
211		// Backoff is the wait before retry n (1-based) when the response names
212		// no longer retry-after; nil means 1 s, 2 s with ±20% jitter.
213		Backoff func(n int) time.Duration
214	}
215	
216	// Runner runs steps: calls, retries, repairs and the call budget (D6).
217	type Runner struct {
218		cfg Config
219	}
220	
221	// NewRunner returns a runner.
222	func NewRunner(cfg Config) *Runner {
223		if cfg.CallTimeout <= 0 {
224			cfg.CallTimeout = DefaultCallTimeout
225		}
226		if cfg.StepTimeout <= 0 {
227			cfg.StepTimeout = DefaultStepTimeout
228		}
229		if cfg.Stream.FirstActivity <= 0 {
230			cfg.Stream.FirstActivity = DefaultStreamTimers.FirstActivity
231		}
232		if cfg.Stream.Idle <= 0 {
233			cfg.Stream.Idle = DefaultStreamTimers.Idle
234		}
235		if cfg.Stream.Total <= 0 {
236			cfg.Stream.Total = DefaultStreamTimers.Total
237		}
238		return &Runner{cfg: cfg}
239	}
240	
241	// Provider returns the resolved provider ("mock" or "claude").
242	func (r *Runner) Provider() string { return r.cfg.Provider }
243	
244	// Model returns the requested model.
245	func (r *Runner) Model() string { return r.cfg.Model }
246	
247	// Run executes a step: the first call, then retries of transient errors and
248	// repairs of invalid output, within the budgets of D6 and the step timeout.
249	// Every call is recorded; a step that ends without a usable answer returns a
250	// *Failure.
251	func (r *Runner) Run(ctx context.Context, step Step, rec Recorder) (Result, error) {
252		if step.Envelope == nil || step.Validate == nil {
253			return Result{}, errors.New("llm: a step needs an envelope and a validator")
254		}
255		stepCtx, cancel := context.WithTimeout(ctx, r.cfg.StepTimeout)
256		defer cancel()
257	
258		runID := ids.New()
259		kind := KindInitial
260		var (
261			repair           *Repair
262			retries, repairs int
263			waited           time.Duration
264		)
265		for n := 1; n <= MaxCalls; n++ {
266			user, err := step.Envelope(repair)
267			if err != nil {
268				return Result{}, fmt.Errorf("llm: build the %s envelope: %w", step.Name, err)
269			}
270			var (
271				a   Attempt
272				ans answer
273			)
274			if step.Observer != nil {
275				step.Observer.Call(n, kind, waited)
276				a, ans = r.callStream(ctx, stepCtx, step, n, user)
277			} else {
278				a, ans = r.call(ctx, stepCtx, step, user)
279			}
280			a.ID, a.RunID, a.Number, a.Kind = ids.New(), runID, n, kind
281			a.Step, a.Provider, a.PromptVersion = step.Name, r.cfg.Provider, step.PromptVersion
282			a.Model, a.Effort = r.cfg.Model, r.cfg.Effort
283			// Recorded even when the client is gone, but never without a bound.
284			recCtx, cancelRec := context.WithTimeout(context.WithoutCancel(ctx), RecordTimeout)
285			err = rec(recCtx, a)
286			cancelRec()
287			if err != nil {
288				return Result{}, fmt.Errorf("llm: record call: %w", err)
289			}
290			if step.Observer != nil {
291				step.Observer.Done(n, a)
292			}
293			fail := func(k FailureKind) (Result, error) {
294				f := &Failure{Kind: k, Attempts: n, HTTPStatus: a.HTTPStatus, RefusalCategory: a.RefusalCategory}
295				if k == FailOutputInvalid {
296					f.Issues = a.Issues
297				}
298				return Result{}, f
299			}
300	
301			switch a.Outcome {
302			case OutcomeValid, OutcomeUninterpretable:
303				return Result{
304					RunID: runID, Attempts: n, CallID: a.ID, Output: ans.text, Value: ans.value,
305					Final: a.Outcome == OutcomeUninterpretable, ServedModel: a.ServedModel, FallbackUsed: a.FallbackUsed,
306				}, nil
307			case OutcomeInvalid, OutcomeMaxTokens:
308				if repairs == MaxRepairs {
309					return fail(FailOutputInvalid)
310				}
311				repairs++
312				repair = &Repair{Round: repairs, PreviousOutput: ans.text, Issues: a.Issues}
313				kind, waited = KindRepair, 0
314			case OutcomeRefusal:
315				return fail(FailRefused)
316			case OutcomeCanceled:
317				return fail(FailCanceled)
318			case OutcomeRejected:
319				if a.HTTPStatus == http.StatusUnauthorized {
320					return fail(FailAuth)
321				}
322				return fail(FailRejected)
323			case OutcomeRetryable, OutcomeTimeout:
324				giveUp := FailUnavailable
325				if a.Outcome == OutcomeTimeout {
326					giveUp = FailTimeout
327				}
328				if ans.stepExpired || retries == MaxRetries {
329					return fail(giveUp)
330				}
331				retries++
332				wait := r.backoff(retries)
333				if ans.retryAfter > wait {
334					wait = ans.retryAfter
335				}
336				// A retry-after the step cannot honour ends the step now
337				// instead of retrying early (R26b).
338				if deadline, ok := stepCtx.Deadline(); ok && time.Until(deadline) <= wait {
339					return fail(giveUp)
340				}
341				if err := sleep(stepCtx, wait); err != nil {
342					if ctx.Err() != nil {
343						return fail(FailCanceled)
344					}
345					return fail(FailTimeout)
346				}
347				waited = wait
348				kind = KindRetry
349			}
350		}
351		return Result{}, &Failure{Kind: FailUnavailable, Attempts: MaxCalls}
352	}
353	
354	// answer is what the loop needs from one call beyond the recorded attempt.
355	type answer struct {
356		text        string
357		value       any
358		retryAfter  time.Duration
359		stepExpired bool
360	}
361	
362	// call makes one request and classifies it. ctx is the caller's context
363	// (canceled when the client goes away), stepCtx carries the step deadline.
364	func (r *Runner) call(ctx, stepCtx context.Context, step Step, user string) (Attempt, answer) {
365		callCtx, cancel := context.WithTimeout(stepCtx, r.cfg.CallTimeout)
366		defer cancel()
367		params := Call{
368			Model: r.cfg.Model, Effort: r.cfg.Effort, MaxTokens: step.MaxTokens, System: step.System,
369			User: user, Schema: step.Schema, Fallback: r.cfg.Fallback,
370		}.Params()
371	
372		start := time.Now()
373		msg, err := r.cfg.Client.Beta.Messages.New(callCtx, params)
374		a := Attempt{Latency: time.Since(start)}
375		var ans answer
376		if err != nil {
377			switch {
378			case ctx.Err() != nil:
379				a.Outcome, a.ErrorCode = OutcomeCanceled, "canceled"
380			case stepCtx.Err() != nil:
381				a.Outcome, a.ErrorCode = OutcomeTimeout, "step_timeout"
382				ans.stepExpired = true
383			case callCtx.Err() != nil:
384				a.Outcome, a.ErrorCode = OutcomeTimeout, "call_timeout"
385			default:
386				ans.retryAfter = classify(err, &a)
387			}
388			return a, ans
389		}
390	
391		a.HTTPStatus = http.StatusOK
392		a.InputTokens, a.OutputTokens = msg.Usage.InputTokens, msg.Usage.OutputTokens
393		a.StopReason = string(msg.StopReason)
394		a.ServedModel = string(msg.Model)
395		var text strings.Builder
396		for _, b := range msg.Content {
397			switch b.Type {
398			case "text":
399				text.WriteString(b.Text)
400			case "fallback":
401				// The answer after this block comes from the fallback model.
402				a.FallbackUsed = true
403				if to := string(b.To.Model); to != "" {
404					a.ServedModel = to
405				}
406			}
407		}
408		ans.text = text.String()
409		a.RawOutput = textx.TruncateBytes(ans.text, MaxRawOutput)
410	
411		r.finish(&a, &ans, step, msg.StopReason, string(msg.StopDetails.Category))
412		return a, ans
413	}
414	
415	// classify sorts an HTTP or transport error (D6, R26b, R26d): 408, 409, 429
416	// and 5xx (529 included) are transient; every other status is final.
417	// Transport errors are transient. It returns the server's retry-after.
418	func classify(err error, a *Attempt) time.Duration {
419		var apiErr *anthropic.Error
420		if !errors.As(err, &apiErr) {
421			a.Outcome, a.ErrorCode = OutcomeRetryable, "connection"
422			return 0
423		}
424		a.HTTPStatus = apiErr.StatusCode
425		a.ErrorCode = string(apiErr.Type())
426		if a.ErrorCode == "" {
427			a.ErrorCode = "http_" + strconv.Itoa(apiErr.StatusCode)
428		}
429		switch s := apiErr.StatusCode; {
430		case s == http.StatusRequestTimeout, s == http.StatusConflict, s == http.StatusTooManyRequests, s >= 500:
431			a.Outcome = OutcomeRetryable
432		default:
433			a.Outcome = OutcomeRejected
434			return 0
435		}
436		if apiErr.Response == nil {
437			return 0
438		}
439		return retryAfterAt(apiErr.Response.Header, time.Now())
440	}
441	
442	// retryAfterLimit only keeps a huge retry-after from overflowing a Duration.
443	// It is not a cap on what is honoured: the step timeout is far shorter, and a
444	// wait that does not fit into the rest of the step ends the step (Run).
445	const retryAfterLimit = time.Hour
446	
447	// retryAfterAt reads the server's wait (RFC 9110 §10.2.3): retry-after-ms or
448	// retry-after in whole milliseconds or seconds, or retry-after as an HTTP
449	// date relative to now. Anything else (negative, fractional, "inf") is
450	// ignored and the backoff applies; a value is never shortened.
451	func retryAfterAt(h http.Header, now time.Time) time.Duration {
452		if d, ok := digits(h.Get("Retry-After-Ms"), time.Millisecond); ok {
453			return d
454		}
455		v := strings.TrimSpace(h.Get("Retry-After"))
456		if d, ok := digits(v, time.Second); ok {
457			return d
458		}
459		if t, err := http.ParseTime(v); err == nil {
460			return min(max(t.Sub(now), 0), retryAfterLimit)
461		}
462		return 0
463	}
464	
465	// digits parses a non-negative integer count of unit; a number too large
466	// for a Duration becomes retryAfterLimit.
467	func digits(v string, unit time.Duration) (time.Duration, bool) {
468		if v == "" {
469			return 0, false
470		}
471		for _, c := range v {
472			if c < '0' || c > '9' {
473				return 0, false
474			}
475		}
476		n, err := strconv.ParseInt(v, 10, 64)
477		if err != nil || n > int64(retryAfterLimit/unit) {
478			return retryAfterLimit, true
479		}
480		return time.Duration(n) * unit, true
481	}
482	
483	// backoff is the wait before retry n: the configured function, or 1 s, 2 s
484	// with ±20% jitter.
485	func (r *Runner) backoff(n int) time.Duration {
486		if r.cfg.Backoff != nil {
487			return r.cfg.Backoff(n)
488		}
489		base := time.Second << (n - 1)
490		return base - base/5 + time.Duration(rand.Int64N(int64(base)*2/5+1))
491	}
492	
493	// sleep waits on a timer, or until ctx ends.
494	func sleep(ctx context.Context, d time.Duration) error {
495		t := time.NewTimer(d)
496		defer t.Stop()
497		select {
498		case <-ctx.Done():
499			return ctx.Err()
500		case <-t.C:
501			return nil
502		}
503	}
504	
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
29		fallbacks := map[string]string{}
30		for _, try := range []map[string]string{values, fallbacks} {
31			if channel == "sms" {
32				text := SMS(Render(tpl.SMSText, try), footer)
33				if textx.Len(text) <= SMSLimit {
34					return Rendered{Text: text}, nil
35				}
36				continue
37			}
38			subject, body := Render(tpl.EmailSubject, try), Render(tpl.EmailBody, try)
39			if textx.Len(subject) <= SubjectLimit && textx.Len(body) <= BodyLimit {
40				return Rendered{Subject: subject, Body: EmailBody(body, cta, unsubscribeURL)}, nil
41			}
42		}
43		return Rendered{}, ErrRenderLimit
44	}
45	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/segment/registry.go"
}
```

#### Araç sonucu

```
1	package segment
2	
3	// Field kinds.
4	const (
5		KindSet   = "set"
6		KindCount = "count"
7	)
8	
9	// Field is one entry of the field registry: the only fields a rule may use,
10	// their operators and, for count fields, the event type they count.
11	type Field struct {
12		Name      string   `json:"name"`
13		Kind      string   `json:"kind"`
14		Ops       []string `json:"ops"`
15		EventType string   `json:"-"`
16	}
17	
18	// Operators.
19	const (
20		OpIn    = "in"
21		OpNotIn = "not_in"
22		OpGTE   = "gte"
23		OpLTE   = "lte"
24		OpEQ    = "eq"
25	)
26	
27	// Fields is the registry (D5). Adding a field: a new entry here, its schema
28	// branch in schema.go, its SQL fragment in compile.go and its Turkish label in
29	// web/src/i18n (CLAUDE.md recipe "Yeni segment alanı").
30	var Fields = []Field{
31		{Name: "city", Kind: KindSet, Ops: []string{OpIn, OpNotIn}},
32		{Name: "language", Kind: KindSet, Ops: []string{OpIn}},
33		{Name: "cart_add_count", Kind: KindCount, Ops: []string{OpGTE, OpLTE, OpEQ}, EventType: "cart_add"},
34		{Name: "purchase_count", Kind: KindCount, Ops: []string{OpGTE, OpLTE, OpEQ}, EventType: "purchase"},
35	}
36	
37	// Languages are the values of the language field (users.language).
38	var Languages = []string{"tr", "en"}
39	
40	func fieldByName(name string) (Field, bool) {
41		for _, f := range Fields {
42			if f.Name == name {
43				return f, true
44			}
45		}
46		return Field{}, false
47	}
48	
49	func countFieldNames() []any {
50		var out []any
51		for _, f := range Fields {
52			if f.Kind == KindCount {
53				out = append(out, f.Name)
54			}
55		}
56		return out
57	}
58	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/segment/count.go",
 "limit": 80
}
```

#### Araç sonucu

```
1	package segment
2	
3	import (
4		"context"
5		"fmt"
6		"time"
7	
8		"github.com/jackc/pgx/v5"
9	)
10	
11	// Querier is satisfied by pgxpool.Pool, pgx.Conn and pgx.Tx.
12	type Querier interface {
13		QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
14	}
15	
16	// Excluded explains why matched users do not receive a message on a channel
17	// (R4a). Every matched user lands in exactly one bucket:
18	// matched = reachable + no_consent + invalid_contact + duplicate_address.
19	type Excluded struct {
20		NoConsent        int `json:"no_consent"`
21		InvalidContact   int `json:"invalid_contact"`
22		DuplicateAddress int `json:"duplicate_address"`
23	}
24	
25	// ChannelCounts is the audience of one channel.
26	type ChannelCounts struct {
27		Reachable int      `json:"reachable"`
28		Excluded  Excluded `json:"excluded"`
29	}
30	
31	// Counts is the audience of a rule at AsOf.
32	type Counts struct {
33		AsOf       time.Time     `json:"as_of"`
34		TotalUsers int           `json:"total_users"`
35		Matched    int           `json:"matched"`
36		SMS        ChannelCounts `json:"sms"`
37		Email      ChannelCounts `json:"email"`
38	}
39	
40	// Channel returns the counts of a channel by name.
41	func (c Counts) Channel(name string) ChannelCounts {
42		if name == "email" {
43			return c.Email
44		}
45		return c.SMS
46	}
47	
48	// Count computes the audience of r in one statement, at clock.app_now().
49	func Count(ctx context.Context, q Querier, r Rule) (Counts, error) {
50		var c Counts
51		if err := q.QueryRow(ctx, "SELECT clock.app_now()").Scan(&c.AsOf); err != nil {
52			return c, fmt.Errorf("read clock: %w", err)
53		}
54		b := &Builder{}
55		where := Where(b, r, c.AsOf)
56		sql := `WITH m AS (SELECT u.sms_consent, u.email_consent, u.phone_e164, u.email_norm FROM users u WHERE ` + where + `)
57	SELECT (SELECT count(*) FROM users), count(*),
58	       count(*) FILTER (WHERE sms_consent IS NOT TRUE),
59	       count(*) FILTER (WHERE sms_consent IS TRUE AND phone_e164 IS NULL),
60	       count(*) FILTER (WHERE sms_consent IS TRUE AND phone_e164 IS NOT NULL),
61	       count(DISTINCT phone_e164) FILTER (WHERE sms_consent IS TRUE),
62	       count(*) FILTER (WHERE email_consent IS NOT TRUE),
63	       count(*) FILTER (WHERE email_consent IS TRUE AND email_norm IS NULL),
64	       count(*) FILTER (WHERE email_consent IS TRUE AND email_norm IS NOT NULL),
65	       count(DISTINCT email_norm) FILTER (WHERE email_consent IS TRUE)
66	FROM m`
67		var smsWithAddress, emailWithAddress int
68		err := q.QueryRow(ctx, sql, b.Args()...).Scan(&c.TotalUsers, &c.Matched,
69			&c.SMS.Excluded.NoConsent, &c.SMS.Excluded.InvalidContact, &smsWithAddress, &c.SMS.Reachable,
70			&c.Email.Excluded.NoConsent, &c.Email.Excluded.InvalidContact, &emailWithAddress, &c.Email.Reachable)
71		if err != nil {
72			return c, fmt.Errorf("count audience: %w", err)
73		}
74		c.SMS.Excluded.DuplicateAddress = smsWithAddress - c.SMS.Reachable
75		c.Email.Excluded.DuplicateAddress = emailWithAddress - c.Email.Reachable
76		return c, nil
77	}
78	
79	// Warning is a soft rule finding; approval needs it acknowledged (R13g).
80	type Warning struct {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/go.mod"
}
```

#### Araç sonucu

```
1	module scc
2	
3	go 1.27.0
4	
5	require (
6		github.com/anthropics/anthropic-sdk-go/v2 v2.15.0
7		github.com/jackc/pgx/v5 v5.13.0
8		github.com/pressly/goose/v3 v3.30.2
9		github.com/santhosh-tekuri/jsonschema/v6 v6.0.3
10		go.yaml.in/yaml/v3 v3.0.6
11		golang.org/x/text v0.44.0
12	)
13	
14	require (
15		github.com/bahlo/generic-list-go v0.2.0 // indirect
16		github.com/buger/jsonparser v1.1.2 // indirect
17		github.com/cespare/xxhash/v2 v2.3.0 // indirect
18		github.com/go-logr/logr v1.4.4 // indirect
19		github.com/go-logr/stdr v1.2.2 // indirect
20		github.com/invopop/jsonschema v0.14.0 // indirect
21		github.com/jackc/pgpassfile v1.0.0 // indirect
22		github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
23		github.com/jackc/puddle/v2 v2.2.3 // indirect
24		github.com/mfridman/interpolate v0.2.0 // indirect
25		github.com/pb33f/ordered-map/v2 v2.3.1 // indirect
26		github.com/standard-webhooks/standard-webhooks/libraries v0.0.1 // indirect
27		github.com/tidwall/gjson v1.18.0 // indirect
28		github.com/tidwall/match v1.1.1 // indirect
29		github.com/tidwall/pretty v1.2.1 // indirect
30		github.com/tidwall/sjson v1.2.5 // indirect
31		go.opentelemetry.io/auto/sdk v1.2.1 // indirect
32		go.opentelemetry.io/otel v1.47.0 // indirect
33		go.opentelemetry.io/otel/log v1.47.0 // indirect
34		go.opentelemetry.io/otel/metric v1.47.0 // indirect
35		go.opentelemetry.io/otel/trace v1.47.0 // indirect
36		go.uber.org/multierr v1.11.0 // indirect
37		go.yaml.in/yaml/v4 v4.0.0-rc.2 // indirect
38		golang.org/x/sync v0.25.0 // indirect
39	)
40	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/package.json"
}
```

#### Araç sonucu

```
1	{
2	  "name": "scc-web",
3	  "version": "0.0.0",
4	  "private": true,
5	  "type": "module",
6	  "scripts": {
7	    "dev": "vite",
8	    "build": "vite build",
9	    "typecheck": "vue-tsc --noEmit",
10	    "test": "vitest run",
11	    "lint": "eslint . --max-warnings=0",
12	    "test:ci": "npm run typecheck && npm run test",
13	    "lint:ci": "npm run lint && npm run typecheck"
14	  },
15	  "dependencies": {
16	    "pinia": "4.1.0",
17	    "vue": "3.5.46",
18	    "vue-router": "5.5.3"
19	  },
20	  "devDependencies": {
21	    "@types/node": "26.6.11",
22	    "@vitejs/plugin-vue": "6.0.11",
23	    "@vue/eslint-config-typescript": "14.9.0",
24	    "@vue/test-utils": "2.6.0",
25	    "eslint": "10.16.0",
26	    "eslint-plugin-vue": "10.12.1",
27	    "jsdom": "31.0.1",
28	    "typescript": "6.0.3",
29	    "typescript-eslint": "8.74.0",
30	    "vite": "8.4.0",
31	    "vitest": "5.1.2",
32	    "vue-tsc": "3.3.14"
33	  }
34	}
35	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/content/render.go"
}
```

#### Araç sonucu

```
1	package content
2	
3	import (
4		"crypto/hmac"
5		"crypto/sha256"
6		"encoding/base64"
7		"strings"
8	
9		"scc/internal/textx"
10	)
11	
12	// SMS is the text that goes out: the rendered template and, when set, the
13	// footer on its own line (Y25).
14	func SMS(rendered, footer string) string {
15		if footer = textx.NFC(footer); footer == "" {
16			return rendered
17		}
18		return rendered + "\n" + footer
19	}
20	
21	// CTALine is the system line with the campaign link (D15).
22	func CTALine(url string) string { return "Kampanya sayfası: " + url }
23	
24	// UnsubscribeLine is the fixed Turkish line that ends every e-mail (R9e).
25	func UnsubscribeLine(url string) string {
26		return "Bu e-postaları almak istemiyorsanız aboneliğinizden çıkabilirsiniz: " + url
27	}
28	
29	// EmailBody is the body that goes out: the rendered template, the campaign
30	// link when there is one (D15) and, last, the unsubscribe line (R9e). The two
31	// system lines do not count toward the body limit.
32	func EmailBody(rendered string, cta *string, unsubscribeURL string) string {
33		var b strings.Builder
34		b.WriteString(rendered)
35		if cta != nil && *cta != "" {
36			b.WriteString("\n\n" + CTALine(*cta))
37		}
38		b.WriteString("\n\n" + UnsubscribeLine(unsubscribeURL))
39		return b.String()
40	}
41	
42	// UnsubscribeURL is the per-message link of D15: the token is the HMAC of the
43	// message id, so a re-created message gets the same bytes (D3).
44	func UnsubscribeURL(baseURL, key, messageID string) string {
45		mac := hmac.New(sha256.New, []byte(key))
46		mac.Write([]byte(messageID))
47		return strings.TrimRight(baseURL, "/") + "/abonelik-iptal/" + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
48	}
49	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/seed/load.go"
}
```

#### Araç sonucu

```
1	package seed
2	
3	import (
4		"context"
5		"errors"
6		"fmt"
7		"time"
8	
9		"github.com/jackc/pgx/v5"
10		"github.com/jackc/pgx/v5/pgxpool"
11	)
12	
13	// ErrMismatch means the database holds a different seed than this binary
14	// would generate. The fix is to recreate the database (`make reset`).
15	var ErrMismatch = errors.New("seed mismatch")
16	
17	// EnsureLoaded loads the dataset once. It runs in one transaction that holds
18	// an exclusive lock on seed_meta, so concurrent callers wait and then see the
19	// row; deterministic primary keys make a duplicate load fail instead of
20	// doubling data. It returns true when it loaded the data.
21	func EnsureLoaded(ctx context.Context, pool *pgxpool.Pool, users int) (bool, error) {
22		tx, err := pool.Begin(ctx)
23		if err != nil {
24			return false, err
25		}
26		defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
27	
28		if _, err := tx.Exec(ctx, "LOCK TABLE seed_meta IN EXCLUSIVE MODE"); err != nil {
29			return false, fmt.Errorf("lock seed_meta: %w", err)
30		}
31	
32		var version, count int
33		var seedValue int64
34		err = tx.QueryRow(ctx, "SELECT version, seed, user_count FROM seed_meta WHERE id = 1").Scan(&version, &seedValue, &count)
35		switch {
36		case err == nil:
37			if version != Version || seedValue != Seed || count != users {
38				return false, fmt.Errorf("%w: database has version=%d seed=%d users=%d but this build wants version=%d seed=%d users=%d; run `make reset` to recreate the database",
39					ErrMismatch, version, seedValue, count, Version, Seed, users)
40			}
41			return false, tx.Commit(ctx)
42		case errors.Is(err, pgx.ErrNoRows):
43		default:
44			return false, fmt.Errorf("read seed_meta: %w", err)
45		}
46	
47		ds, err := Generate(users)
48		if err != nil {
49			return false, err
50		}
51		var anchor time.Time
52		if err := tx.QueryRow(ctx, "SELECT clock.app_now()").Scan(&anchor); err != nil {
53			return false, fmt.Errorf("read clock: %w", err)
54		}
55		if err := copyDataset(ctx, tx, ds, anchor); err != nil {
56			return false, err
57		}
58		if _, err := tx.Exec(ctx,
59			"INSERT INTO seed_meta (id, version, seed, user_count, anchor_at, loaded_at) VALUES (1, $1, $2, $3, $4, clock.app_now())",
60			Version, int64(Seed), users, anchor); err != nil {
61			return false, fmt.Errorf("write seed_meta: %w", err)
62		}
63		return true, tx.Commit(ctx)
64	}
65	
66	func copyDataset(ctx context.Context, tx pgx.Tx, ds Dataset, anchor time.Time) error {
67		cities := make([][]any, len(ds.Cities))
68		for i, c := range ds.Cities {
69			cities[i] = []any{c.Code, c.Display, c.Aliases}
70		}
71		if _, err := tx.CopyFrom(ctx, pgx.Identifier{"cities"}, []string{"code", "display", "aliases"}, pgx.CopyFromRows(cities)); err != nil {
72			return fmt.Errorf("copy cities: %w", err)
73		}
74	
75		users := make([][]any, len(ds.Users))
76		for i, u := range ds.Users {
77			users[i] = []any{u.ID, u.FirstName, u.LastName, u.Email, u.EmailNorm, u.PhoneRaw, u.PhoneE164,
78				u.CityCode, u.Language, u.SMSConsent, u.EmailConsent, anchor.Add(-u.CreatedAgo)}
79		}
80		userCols := []string{"id", "first_name", "last_name", "email", "email_norm", "phone_raw", "phone_e164",
81			"city_code", "language", "sms_consent", "email_consent", "created_at"}
82		if _, err := tx.CopyFrom(ctx, pgx.Identifier{"users"}, userCols, pgx.CopyFromRows(users)); err != nil {
83			return fmt.Errorf("copy users: %w", err)
84		}
85	
86		events := make([][]any, len(ds.Events))
87		for i, e := range ds.Events {
88			events[i] = []any{e.ID, e.UserID, e.Type, anchor.Add(-e.Ago)}
89		}
90		if _, err := tx.CopyFrom(ctx, pgx.Identifier{"user_events"}, []string{"id", "user_id", "type", "occurred_at"}, pgx.CopyFromRows(events)); err != nil {
91			return fmt.Errorf("copy user_events: %w", err)
92		}
93		return nil
94	}
95	
96	// Shift moves every seed timestamp forward by the time elapsed since the
97	// anchor (D11), so relative windows such as "last 30 days" keep matching the
98	// same rows on a long-lived volume. Each row keeps its offset from the anchor.
99	// Differences under one second are ignored. It returns the applied interval,
100	// or an empty string when nothing moved.
101	func Shift(ctx context.Context, pool *pgxpool.Pool) (string, error) {
102		tx, err := pool.Begin(ctx)
103		if err != nil {
104			return "", err
105		}
106		defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
107	
108		var delta string
109		var negligible bool
110		err = tx.QueryRow(ctx,
111			"SELECT (clock.app_now() - anchor_at)::text, abs(extract(epoch FROM clock.app_now() - anchor_at)) < 1 FROM seed_meta WHERE id = 1 FOR UPDATE").
112			Scan(&delta, &negligible)
113		if err != nil {
114			return "", fmt.Errorf("read seed anchor: %w", err)
115		}
116		if negligible {
117			return "", tx.Commit(ctx)
118		}
119		for _, stmt := range []string{
120			"UPDATE user_events SET occurred_at = occurred_at + $1::interval",
121			"UPDATE users SET created_at = created_at + $1::interval",
122			"UPDATE seed_meta SET anchor_at = anchor_at + $1::interval WHERE id = 1",
123		} {
124			if _, err := tx.Exec(ctx, stmt, delta); err != nil {
125				return "", fmt.Errorf("shift seed timestamps: %w", err)
126			}
127		}
128		return delta, tx.Commit(ctx)
129	}
130	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/mockllm/mockllm.go",
 "offset": 120,
 "limit": 160
}
```

#### Araç sonucu

```
120		httpx.WriteJSON(w, e.status, map[string]any{
121			"type":       "error",
122			"error":      map[string]any{"type": e.errType, "message": e.message},
123			"request_id": w.Header().Get("Request-Id"),
124		})
125	}
126	
127	// authorized accepts only the fixed mock key, as a Bearer token or x-api-key.
128	func authorized(r *http.Request) bool {
129		if k := r.Header.Get("X-Api-Key"); k != "" {
130			return k == llm.MockAPIKey
131		}
132		return r.Header.Get("Authorization") == "Bearer "+llm.MockAPIKey
133	}
134	
135	// envelope is the user message the backend sends: the brief and, for
136	// content, the limits it has to respect.
137	type envelope struct {
138		Brief     string          `json:"brief"`
139		Repair    json.RawMessage `json:"repair"`
140		SMSFooter string          `json:"sms_footer"`
141		Variables []struct {
142			Name      string `json:"name"`
143			MaxLength int    `json:"max_length"`
144		} `json:"variables"`
145	}
146	
147	func (m *mock) messages(w http.ResponseWriter, r *http.Request) {
148		w.Header().Set("Request-Id", requestID())
149		if !authorized(r) {
150			writeError(w, &apiError{status: 401, errType: "authentication_error", message: "invalid x-api-key"})
151			return
152		}
153		if r.Header.Get("Anthropic-Version") == "" {
154			writeError(w, badRequest("anthropic-version: header is required"))
155			return
156		}
157		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
158		if err != nil {
159			writeError(w, &apiError{status: 413, errType: "request_too_large", message: "request body too large"})
160			return
161		}
162		if m.d.OnRequest != nil {
163			m.d.OnRequest(body)
164		}
165		dec := json.NewDecoder(bytes.NewReader(body))
166		dec.UseNumber()
167		var doc map[string]any
168		if err := dec.Decode(&doc); err != nil {
169			writeError(w, badRequest("the request body is not valid JSON"))
170			return
171		}
172		req, apiErr := check(doc, r.Header.Get("Anthropic-Beta"))
173		if apiErr != nil {
174			writeError(w, apiErr)
175			return
176		}
177		stream, _ := doc["stream"].(bool)
178	
179		// The user message is the JSON envelope the backend sends; a plain
180		// text message is treated as the brief.
181		var env envelope
182		if json.Unmarshal([]byte(req.userText), &env) != nil {
183			env = envelope{Brief: req.userText}
184		}
185		scenario := m.d.Scenario
186		if mm := directive.FindStringSubmatch(env.Brief); mm != nil {
187			scenario = mm[1]
188		}
189		if !slices.Contains(Scenarios, scenario) {
190			writeError(w, badRequest("mock-llm: unknown scenario %q; known: %s", scenario, strings.Join(Scenarios, ", ")))
191			return
192		}
193		repair := len(env.Repair) > 0 && string(env.Repair) != "null"
194		key := sha256.Sum256(body)
195		n := m.sighting(key)
196		m.d.Log.Info("mock-llm request", "scenario", scenario, "sighting", n, "repair", repair, "stream", stream)
197	
198		p := m.plan(req, env, scenario, n, repair, stream)
199		if p.delay > 0 && !pause(r.Context(), p.delay) {
200			return
201		}
202		if p.status != 0 {
203			for k, v := range p.headers {
204				w.Header().Set(k, v)
205			}
206			writeError(w, &apiError{status: p.status, errType: p.errType, message: p.message})
207			return
208		}
209		if stream {
210			m.stream(r.Context(), w, req, p, binary.BigEndian.Uint64(key[:8]))
211			return
212		}
213		m.reply(w, req, p)
214	}
215	
216	func pause(ctx context.Context, d time.Duration) bool {
217		t := time.NewTimer(d)
218		defer t.Stop()
219		select {
220		case <-ctx.Done():
221			return false
222		case <-t.C:
223			return true
224		}
225	}
226	
227	// plan is what the mock answers: an HTTP error before any stream, or a
228	// message, and how a stream of it misbehaves.
229	type plan struct {
230		status  int
231		errType string
232		message string
233		headers map[string]string
234		delay   time.Duration // before the answer (slow)
235	
236		model   string
237		blocks  []block
238		stop    string
239		details map[string]any
240	
241		errorMid, cutMid bool          // an error event, or a cut, halfway
242		firstDelay       time.Duration // before the first byte of the stream
243		thinkDelay       time.Duration // silence after message_start
244		stallAt, pingAt  int           // after this chunk: a silent gap, or a gap with pings
245		gap              time.Duration
246	}
247	
248	type block struct {
249		fallback bool
250		text     string
251	}
252	
253	const brokenJSON = `{"status": "ok", "conditions": [`
254	
255	func (p *plan) text(s string) { p.blocks = []block{{text: s}} }
256	
257	func (p *plan) fail(status int, errType, message string) {
258		p.status, p.errType, p.message = status, errType, message
259	}
260	
261	// plan turns a scenario into an answer. first is the first call of a
262	// generation (an odd sighting that is no repair); a repair carries its own
263	// marker.
264	func (m *mock) plan(req *request, env envelope, scenario string, n int, repair, stream bool) plan {
265		first := n%2 == 1 && !repair
266		task := taskOf(req.schema)
267		p := plan{model: req.model, stop: "end_turn"}
268		good := func() string { return m.output(req, env, scenario, task, false) }
269		p.text(good())
270	
271		refuse := func() {
272			p.stop = "refusal"
273			p.details = map[string]any{"type": "refusal", "category": "general_harms", "explanation": "The request was declined (mock)."}
274			partial := []rune(good())
275			cut := string(partial[:len(partial)*2/5])
276			switch {
277			case req.fallbacks: // the fallback model declined too
278				p.model = FallbackModel
279				p.blocks = []block{{text: cut}, {fallback: true}}
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/llmprovider/llmprovider.go"
}
```

#### Araç sonucu

```
1	// Package llmprovider decides, once at start-up, whether the api talks to the
2	// real Claude API or to mock-llm (Y21). It never calls either; the SDK client
3	// arrives with the content generation phase.
4	package llmprovider
5	
6	import (
7		"errors"
8		"fmt"
9		"strings"
10	)
11	
12	// Provider is the resolved LLM backend.
13	type Provider string
14	
15	// Providers.
16	const (
17		Mock   Provider = "mock"
18		Claude Provider = "claude"
19	)
20	
21	// Reasons reported in the start-up log.
22	const (
23		ReasonNoAPIKey      = "no_api_key"
24		ReasonAPIKeyPresent = "api_key_present"
25		ReasonForcedMock    = "forced_mock"
26		ReasonForcedClaude  = "forced_claude"
27	)
28	
29	// ErrClaudeWithoutKey is returned when LLM_PROVIDER=claude but no key is set.
30	// The api then refuses to start instead of silently falling back (R26d).
31	var ErrClaudeWithoutKey = errors.New("LLM_PROVIDER=claude requires ANTHROPIC_API_KEY")
32	
33	// Resolution is the outcome of Resolve.
34	type Resolution struct {
35		Provider Provider
36		Reason   string
37		KeySet   bool
38	}
39	
40	// Resolve maps LLM_PROVIDER (auto, mock or claude; empty means auto) and the
41	// API key to a provider.
42	func Resolve(mode, apiKey string) (Resolution, error) {
43		keySet := strings.TrimSpace(apiKey) != ""
44		switch strings.TrimSpace(mode) {
45		case "", "auto":
46			if keySet {
47				return Resolution{Provider: Claude, Reason: ReasonAPIKeyPresent, KeySet: true}, nil
48			}
49			return Resolution{Provider: Mock, Reason: ReasonNoAPIKey, KeySet: false}, nil
50		case "mock":
51			return Resolution{Provider: Mock, Reason: ReasonForcedMock, KeySet: keySet}, nil
52		case "claude":
53			if !keySet {
54				return Resolution{}, ErrClaudeWithoutKey
55			}
56			return Resolution{Provider: Claude, Reason: ReasonForcedClaude, KeySet: true}, nil
57		}
58		return Resolution{}, fmt.Errorf("invalid LLM_PROVIDER %q: want auto, mock or claude", mode)
59	}
60	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/textx/textx.go",
 "limit": 120
}
```

#### Araç sonucu

```
1	// Package textx holds the text rules every limit and comparison depends on
2	// (CLAUDE.md invariants, Y4, R8, R31):
3	//
4	//   - All input is normalized to NFC once at the boundary.
5	//   - Length is the number of Unicode code points (runes) of the NFC text;
6	//     never bytes (Go len) or UTF-16 units (JS .length).
7	//   - Case folding for matching uses explicit Turkish rules (İ↔i, I↔ı), never
8	//     the standard library's: strings.ToUpper("i") is "I" instead of "İ", and
9	//     strings.EqualFold("İ", "i") is false. (JavaScript's "İ".toLowerCase() is
10	//     "i" plus a combining dot, two code points.)
11	//
12	// The web client implements the same rules in web/src/text; both sides are
13	// tested against web/src/shared/text-vectors.json.
14	package textx
15	
16	import (
17		"strings"
18		"unicode"
19		"unicode/utf8"
20	
21		"golang.org/x/text/unicode/norm"
22	)
23	
24	// NFC returns s in Unicode normalization form C.
25	func NFC(s string) string { return norm.NFC.String(s) }
26	
27	// Len returns the number of code points of s after NFC normalization.
28	func Len(s string) int { return utf8.RuneCountInString(NFC(s)) }
29	
30	// Fits reports whether s has at most limit code points after NFC.
31	func Fits(s string, limit int) bool { return Len(s) <= limit }
32	
33	// Truncate returns the NFC form of s cut to at most max code points; it never
34	// splits a code point.
35	func Truncate(s string, max int) string {
36		s = NFC(s)
37		if max <= 0 {
38			return ""
39		}
40		n := 0
41		for i := range s {
42			if n == max {
43				return s[:i]
44			}
45			n++
46		}
47		return s
48	}
49	
50	// TrimSpace removes leading and trailing white space as Go's unicode.IsSpace
51	// defines it: ASCII spaces, U+0085, U+00A0 and the Unicode White_Space
52	// characters, but not U+FEFF or U+200B. The web client trims with the same
53	// set (web/src/text/count.ts, shared vectors), so a brief near a limit gets
54	// the same verdict on both sides.
55	func TrimSpace(s string) string { return strings.TrimSpace(s) }
56	
57	// TruncateBytes cuts s to at most max bytes without splitting a code point;
58	// it is for storage limits counted in bytes (e.g. an octet_length CHECK).
59	func TruncateBytes(s string, max int) string {
60		if len(s) <= max {
61			return s
62		}
63		if max <= 0 {
64			return ""
65		}
66		cut := 0
67		for i := range s { // i is the start of a code point: a safe cut
68			if i > max {
69				break
70			}
71			cut = i
72		}
73		return s[:cut]
74	}
75	
76	// LowerASCII lowercases only the ASCII letters A–Z. It is for ASCII-only
77	// identifiers (log levels, e-mail addresses built from ASCII, domains).
78	func LowerASCII(s string) string {
79		var b strings.Builder
80		b.Grow(len(s))
81		for i := 0; i < len(s); i++ {
82			c := s[i]
83			if 'A' <= c && c <= 'Z' {
84				c += 'a' - 'A'
85			}
86			b.WriteByte(c)
87		}
88		return b.String()
89	}
90	
91	// EqualASCIIFold compares two ASCII strings case-insensitively.
92	func EqualASCIIFold(a, b string) bool { return LowerASCII(a) == LowerASCII(b) }
93	
94	// turkishPlain maps the Turkish (and circumflexed) lowercase letters to their
95	// plain Latin base letter, so that "Eskişehir" and "Eskisehir" share a key.
96	var turkishPlain = strings.NewReplacer(
97		"ı", "i", "ş", "s", "ğ", "g", "ü", "u", "ö", "o", "ç", "c",
98		"â", "a", "î", "i", "û", "u",
99	)
100	
101	// FoldKey returns the matching key of s: NFC, Turkish lowercase (İ→i, I→ı),
102	// Turkish letters reduced to their base letter, whitespace collapsed and
103	// trimmed. "ISTANBUL", "İstanbul" and "istanbul" share the key "istanbul";
104	// "Istanbull" keeps its own key. Keys are for matching only, never for display.
105	func FoldKey(s string) string {
106		lower := strings.ToLowerSpecial(unicode.TurkishCase, NFC(s))
107		plain := turkishPlain.Replace(lower)
108		return strings.Join(strings.Fields(plain), " ")
109	}
110	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/scripts/verify.sh"
}
```

#### Araç sonucu

```
1	#!/bin/sh
2	# Phase verification: run by the /verify skill and by `make verify`.
3	# Steps, in this order; the first failure stops the run:
4	#   lint       make lint
5	#   test       make test
6	#   stack      make up (docker compose up -d --build --wait), the health of
7	#              every service, and the host smoke checks (scripts/smoke.sh)
8	#   api-smoke  the sample brief through the API (scripts/api-smoke.sh). Until
9	#              that script exists, the step is reported as NONE.
10	# Results: PASS, FAIL, SKIPPED (not run after a failure), NONE (no test yet).
11	# The summary is printed at the end and written to .cache/verify/summary.txt.
12	# Each step's full output is in .cache/verify/<step>.log; for a failed step,
13	# the end of its log is printed and written to .cache/verify/error.txt.
14	# Exits 1 when a step fails. The stack keeps running; `make down` stops it.
15	# Tested by TestVerifyScript (backend/internal/policy).
16	set -u
17	
18	root=$(cd "$(dirname "$0")/.." && pwd) || exit 1
19	cd "$root" || exit 1
20	out=.cache/verify
21	mkdir -p "$out" || exit 1
22	rm -f "$out"/*.log "$out"/*.txt
23	
24	failed=""
25	summary=""
26	
27	# no_color strips terminal colour codes from tool output.
28	no_color() {
29		if command -v perl >/dev/null 2>&1; then perl -pe 's/\e\[[0-9;]*[A-Za-z]//g'; else cat; fi
30	}
31	
32	record() { # step result time detail
33		summary="$summary$(printf '%-10s %-8s %-6s %s' "$1" "$2" "$3" "$4")
34	"
35	}
36	
37	# Each step function prints into the step log and may set $detail for the
38	# summary; setting $none marks the step as not available yet.
39	
40	step_lint() { make lint; }
41	
42	step_test() { make test; }
43	
44	step_stack() {
45		make up
46		up=$?
47		docker compose ps -a --format '{{.Service}}|{{.State}}|{{.Health}}|{{.ExitCode}}' >"$out/services.txt"
48		cat "$out/services.txt"
49		healthy=0
50		total=0
51		bad=""
52		while IFS='|' read -r svc state health code; do
53			[ -n "$svc" ] || continue
54			if [ "$svc" = migrate-seed ]; then
55				if [ "$state" != exited ] || [ "$code" != 0 ]; then
56					bad="$bad migrate-seed:$state/exit-$code"
57				fi
58				continue
59			fi
60			total=$((total + 1))
61			if [ "$state" = running ] && [ "$health" = healthy ]; then
62				healthy=$((healthy + 1))
63			else
64				bad="$bad $svc:$state/${health:-no-health}"
65			fi
66		done <"$out/services.txt"
67	
68		sh scripts/smoke.sh >"$out/smoke.txt" 2>&1
69		smoke=$?
70		cat "$out/smoke.txt"
71		ok=$(grep -c '^ok ' "$out/smoke.txt")
72		checks=$(grep -cE '^(ok|FAIL) ' "$out/smoke.txt")
73	
74		if [ "$up" -ne 0 ] || [ -n "$bad" ] || [ "$smoke" -ne 0 ] || [ "$total" -eq 0 ]; then
75			detail="$healthy/$total healthy;${bad:+ not ready:$bad;} smoke $ok/$checks"
76			for s in $bad; do
77				docker compose logs --no-color --tail 30 "${s%%:*}"
78			done
79			return 1
80		fi
81		detail="$healthy/$total healthy, migrate-seed exit 0, smoke $ok/$checks"
82	}
83	
84	step_api_smoke() {
85		if [ ! -f scripts/api-smoke.sh ]; then
86			none=1
87			detail="no scripts/api-smoke.sh yet (sample brief flow: R42c, R43a)"
88			return 0
89		fi
90		sh scripts/api-smoke.sh
91	}
92	
93	for step in lint test stack api-smoke; do
94		if [ -n "$failed" ]; then
95			record "$step" SKIPPED - "not run: $failed failed"
96			continue
97		fi
98		printf '== %s ... ' "$step"
99		detail=""
100		none=""
101		start=$(date +%s)
102		"step_$(printf '%s' "$step" | tr - _)" >"$out/$step.log" 2>&1
103		rc=$?
104		took="$(($(date +%s) - start))s"
105		if [ "$rc" -ne 0 ]; then
106			result=FAIL
107			failed=$step
108			detail="${detail:+$detail; }log: $out/$step.log"
109		elif [ -n "$none" ]; then
110			result=NONE
111			took=-
112		else
113			result=PASS
114		fi
115		echo "$result ($took)"
116		record "$step" "$result" "$took" "${detail:--}"
117	done
118	
119	{
120		printf '%-10s %-8s %-6s %s\n' step result time detail
121		printf '%s' "$summary"
122	} >"$out/summary.txt"
123	echo
124	echo "== summary"
125	cat "$out/summary.txt"
126	
127	if [ -n "$failed" ]; then
128		tail -n 40 "$out/$failed.log" | no_color >"$out/error.txt"
129		echo
130		echo "== error: last 40 lines of $out/$failed.log"
131		cat "$out/error.txt"
132		exit 1
133	fi
134	exit 0
135	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/ids/ids.go"
}
```

#### Araç sonucu

```
1	// Package ids generates the random identifiers of campaigns, versions and LLM
2	// call records (UUID version 4). Message ids are not random: the database
3	// derives them from campaign, channel and recipient (message_id(), D3).
4	package ids
5	
6	import (
7		"crypto/rand"
8		"encoding/hex"
9		"regexp"
10	)
11	
12	// New returns a random UUIDv4 in canonical text form.
13	func New() string {
14		var b [16]byte
15		_, _ = rand.Read(b[:])
16		b[6] = b[6]&0x0f | 0x40 // version 4
17		b[8] = b[8]&0x3f | 0x80 // RFC 4122 variant
18		h := hex.EncodeToString(b[:])
19		return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
20	}
21	
22	var uuidText = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
23	
24	// Valid reports whether s is a canonical lowercase UUID.
25	func Valid(s string) bool { return uuidText.MatchString(s) }
26	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/content/facts.go",
 "offset": 120,
 "limit": 120
}
```

#### Araç sonucu

```
120				g[i] = -1
121				if b >= 0 {
122					g[i] = idx[b]
123				}
124			}
125			if fn(g) {
126				used = append(used, [2]int{g[0], g[1]})
127			}
128		}
129		for _, u := range used {
130			for i := u[0]; i < u[1]; i++ {
131				s.low[i], s.orig[i] = ' ', ' '
132			}
133		}
134	}
135	
136	func (s *scan) lowText(a, b int) string  { return string(s.low[a:b]) }
137	func (s *scan) origText(a, b int) string { return string(s.orig[a:b]) }
138	
139	var (
140		urlRe = regexp.MustCompile(`(?:https?://|www\.)[^\s<>"'(){}\[\]]+|` +
141			`\b[a-z0-9](?:[a-z0-9-]*[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]*[a-z0-9])?)*\.(?:com|net|org|info|biz|io|co|app|shop|store|online|site|tr)\b(?:/[^\s<>"'(){}\[\]]*)?`)
142	
143		number     = `(\d{1,3}(?:[. ]\d{3})+(?:,\d{1,2})?|\d+(?:[.,]\d{1,2})?)`
144		amountRe   = regexp.MustCompile(number + ` ?(?:(tl|try|lira|usd|dolar|eur|euro)\b|(₺|\$|€))`)
145		amountPre  = regexp.MustCompile(`(₺|\$|€) ?` + number)
146		thousands  = regexp.MustCompile(`^\d{1,3}(?:[. ]\d{3})+(?:,\d+)?$`)
147		percentPre = regexp.MustCompile(`% ?(\d+(?:[.,]\d+)?)(?: ?- ?%? ?(\d+(?:[.,]\d+)?))?`)
148		percentSuf = regexp.MustCompile(`(\d+(?:[.,]\d+)?) ?%`)
149		percentTR  = regexp.MustCompile(`\byuzde ?(\d+(?:[.,]\d+)?)`)
150	
151		couponAfter = regexp.MustCompile(`\b(?:kupon(?: kodu)?|promosyon kodu|indirim kodu|kod(?:u|unu|uyla|la)?) *[:=]? *([a-z0-9][a-z0-9-]{2,19})\b`)
152		couponAlone = regexp.MustCompile(`\b[a-z0-9]{5,20}\b`)
153	
154		months     = []string{"ocak", "subat", "mart", "nisan", "mayis", "haziran", "temmuz", "agustos", "eylul", "ekim", "kasim", "aralik"}
155		monthNames = []string{"Ocak", "Şubat", "Mart", "Nisan", "Mayıs", "Haziran", "Temmuz", "Ağustos", "Eylül", "Ekim", "Kasım", "Aralık"}
156		monthAlt   = strings.Join(months, "|")
157		dateMonth  = regexp.MustCompile(`\b(\d{1,2}) (` + monthAlt + `)`)
158		dateDot    = regexp.MustCompile(`\b(\d{1,2})\.(\d{1,2})(?:\.(\d{2,4}))?\b`)
159		dateSlash  = regexp.MustCompile(`\b(\d{1,2})/(\d{1,2})/(\d{2,4})\b`)
160	
161		numberWords = map[string]string{"bir": "1", "iki": "2", "uc": "3", "dort": "4", "bes": "5", "alti": "6", "yedi": "7", "sekiz": "8", "dokuz": "9", "on": "10"}
162		units       = map[string]string{"gun": "gün", "saat": "saat", "hafta": "hafta", "ay": "ay"}
163		deadlines   = []struct {
164			re      *regexp.Regexp
165			display func(g []string) string
166		}{
167			{regexp.MustCompile(`\bson (\d+|bir|iki|uc|dort|bes|alti|yedi|sekiz|dokuz|on) (gun|saat|hafta|ay)`), func(g []string) string {
168				n := g[1]
169				if w, ok := numberWords[n]; ok {
170					n = w
171				}
172				return "son " + n + " " + units[g[2]]
173			}},
174			{regexp.MustCompile(`\bson gun\b`), fixed("son gün")},
175			{regexp.MustCompile(`\bson firsat`), fixed("son fırsat")},
176			{regexp.MustCompile(`\bsinirli sure`), fixed("sınırlı süre")},
177			{regexp.MustCompile(`\b(?:sadece|yalnizca) bugun`), fixed("sadece bugün")},
178			{regexp.MustCompile(`\bbugune ozel`), fixed("bugüne özel")},
179			{regexp.MustCompile(`\b(?:bu )?hafta ?sonuna kadar`), fixed("hafta sonuna kadar")},
180			{regexp.MustCompile(`\b(?:bu )?ay sonuna kadar`), fixed("ay sonuna kadar")},
181			{regexp.MustCompile(`\byil sonuna kadar`), fixed("yıl sonuna kadar")},
182			{regexp.MustCompile(`\b(` + monthAlt + `) sonuna kadar`), func(g []string) string { return monthName(g[1]) + " sonuna kadar" }},
183			{regexp.MustCompile(`\byarin(?:a)? kadar`), fixed("yarına kadar")},
184			{regexp.MustCompile(`\bstoklarla sinirli`), fixed("stoklarla sınırlı")},
185			{regexp.MustCompile(`\b(\d+) saat (?:icinde|boyunca)`), func(g []string) string { return g[1] + " saat içinde" }},
186		}
187	
188		unsubscribeRe = regexp.MustCompile(`\babonel\w* (?:iptal|sonlandir\w*|cik\w*)|\bliste(?:den|mizden) cik\w*|\b(?:e-?posta|mail|ileti)\w* almak istemiyor\w*`)
189	)
190	
191	func fixed(s string) func([]string) string { return func([]string) string { return s } }
192	
193	func monthName(folded string) string {
194		for i, m := range months {
195			if m == folded {
196				return monthNames[i]
197			}
198		}
199		return folded
200	}
201	
202	// normNumber writes a number one way: thousands separators dropped, the
203	// decimal comma as a dot, trailing zeros removed ("1.000" → "1000",
204	// "7,50" → "7.5").
205	func normNumber(s string) string {
206		s = strings.TrimSpace(s)
207		if thousands.MatchString(s) {
208			s = strings.NewReplacer(".", "", " ", "").Replace(s)
209		}
210		s = strings.ReplaceAll(s, ",", ".")
211		if strings.Contains(s, ".") {
212			s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
213		}
214		s = strings.TrimLeft(s, "0")
215		if s == "" || s[0] == '.' {
216			s = "0" + s
217		}
218		return s
219	}
220	
221	func currency(word, symbol string) string {
222		switch word + symbol {
223		case "usd", "dolar", "$":
224			return "USD"
225		case "eur", "euro", "€":
226			return "EUR"
227		}
228		return "TL"
229	}
230	
231	// extract returns the facts of a text, in this order: links, amounts,
232	// percentages, coupons, dates, deadlines, unsubscribe phrases.
233	func extract(text string) []fact {
234		s := prepare(text)
235		var out []fact
236		add := func(kind, key, value string) { out = append(out, fact{kind: kind, key: key, value: value}) }
237	
238		s.each(urlRe, func(g []int) bool {
239			key := s.lowText(g[0], g[1])
```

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
62	  secrets:
63	    name: secret scan
64	    runs-on: ubuntu-24.04
65	    timeout-minutes: 10
66	    steps:
67	      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
68	        with:
69	          fetch-depth: 0
70	          persist-credentials: false
71	      - name: gitleaks on the history and the files (ai-sessions/ included)
72	        run: make secrets-scan
73	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/jsonx/jsonx.go",
 "offset": 1,
 "limit": 60
}
```

#### Araç sonucu

```
1	// Package jsonx holds the checks every untrusted JSON document passes before
2	// Go decodes it (D14): request bodies and LLM output alike.
3	//
4	// Go's decoder fills missing fields with zero values, ignores unknown keys and
5	// keeps the last of duplicate keys, so the raw bytes are checked first, then
6	// the document is validated against a JSON Schema, and only then decoded
7	// into a typed struct.
8	package jsonx
9	
10	import (
11		"bytes"
12		"encoding/json"
13		"errors"
14		"io"
15		"slices"
16		"strconv"
17		"strings"
18		"unicode/utf8"
19	
20		"github.com/santhosh-tekuri/jsonschema/v6"
21		"golang.org/x/text/language"
22		"golang.org/x/text/message"
23	)
24	
25	// Issue is one problem with a document: a JSON pointer to the offending value
26	// ("" for the whole document), a stable machine code and parameters.
27	type Issue struct {
28		Path   string         `json:"path"`
29		Code   string         `json:"code"`
30		Params map[string]any `json:"params,omitempty"`
31	}
32	
33	// Issue codes.
34	const (
35		CodeTooLarge        = "TOO_LARGE"
36		CodeInvalidUTF8     = "INVALID_UTF8"
37		CodeInvalidJSON     = "INVALID_JSON"
38		CodeDuplicateKey    = "DUPLICATE_KEY"
39		CodeTooDeep         = "TOO_DEEP"
40		CodeMissingField    = "MISSING_FIELD"
41		CodeUnknownField    = "UNKNOWN_FIELD"
42		CodeWrongType       = "WRONG_TYPE"
43		CodeNotAllowed      = "NOT_ALLOWED"
44		CodeOutOfRange      = "OUT_OF_RANGE"
45		CodeNoMatchingShape = "NO_MATCHING_SHAPE"
46		CodeSchemaViolation = "SCHEMA_VIOLATION"
47		// CodeNULCharacter: a string carries U+0000, which Postgres text and
48		// jsonb cannot store; it is refused at the boundary instead of failing
49		// later as an internal error.
50		CodeNULCharacter = "NUL_CHARACTER"
51	)
52	
53	const maxDepth = 32
54	
55	// CheckRaw rejects documents that are too large, not UTF-8, not exactly one
56	// JSON value, nested too deeply, carrying a duplicate object key or a U+0000
57	// character in a key or string.
58	func CheckRaw(raw []byte, maxBytes int) *Issue {
59		if len(raw) > maxBytes {
60			return &Issue{Code: CodeTooLarge, Params: map[string]any{"max_bytes": maxBytes}}
```

### Araç çağrısı: SubagentHandback

```
{
 "message": "Denetimi yalnızca Read ile yaptım. Bu oturumda Grep ve Glob araçları yoktu, komut da çalıştırmadım. Dosya listesini `.git/index`'ten çıkardım. Yollar `~/Desktop/case_study_claude/` köküne görelidir. \"(düşük)\" etiketi öncelik içindir.\n\n## 1. docs/api.md\n\n1. **api.md:14 (İstek kapısı, Origin satırı)**\n   - Belge: `Sec-Fetch-Site` varsa `same-origin` olmalı.\n   - Kod: `none` de kabul ediliyor (`backend/internal/api/gate.go:114`). D10 revizyonu da bunu yazıyor.\n   - Öneri: \"`same-origin` (ya da `none`)\" diye düzeltin. Aynı düzeltme architecture.md:517 için de gerekli.\n\n2. **api.md:31 (Hata zarfı örneği) (düşük)**\n   - Belge: Örnekte `\"params\": {}` var.\n   - Kod: `params` alanı `omitempty` (`backend/internal/httpx/httpx.go:153`). `SEGMENT_INVALID` hatası parametre taşımıyor (`backend/internal/campaign/service.go:219`), bu yüzden alan yanıtta hiç görünmez.\n   - Öneri: Örnekten `\"params\": {}` satırını çıkarın.\n\n3. **api.md:111 (PATCH)**\n   - Belge: \"boş `cta_url` bağlantıyı siler\".\n   - Kod: Yalnızca `\"\"` bağlantıyı siler (`service.go:394-401`).\n     - Şema `null` değerini kabul ediyor (`backend/internal/api/campaigns.go:35`), ama `null` geldiğinde alan verilmemiş sayılıyor (`service.go:154-158`, `180-186`).\n     - Gövdede yalnız `{\"cta_url\": null}` varsa sonuç 422 `VALIDATION_FAILED` \"nothing to change\" (`service.go:187-189`).\n   - Öneri: \"Yalnızca boş metin siler; `null` değişiklik sayılmaz\" diye yazın.\n\n4. **api.md:119 (content_env)**\n   - Belge: \"kanal bazında kitlenin en uzun değerleri\".\n   - Kod: `content_env.bounds` değerleri değil, uzunlukları (kod noktası sayısı) taşıyor (`backend/internal/campaign/content_repo.go:32-47`, `backend/internal/campaign/content.go:57-70`).\n   - Öneri: \"en uzun değerlerin uzunlukları\" diye düzeltin.\n\n5. **api.md:145, 161, 350 (LLM retry'ları)**\n   - Belge: Retry yalnız 429, 529, 5xx ve bağlantı hatalarında yapılır. \"Çağrı (30 sn) süresi doldu\" durumu 504 döner.\n   - Kod: 408 ve 409 da geçici sayılıyor (`backend/internal/llm/runner.go:415-431`). 30 sn'lik çağrı zaman aşımı önce retry ediliyor. 504 ancak retry'lar bitince ya da adım süresi dolunca geliyor (`runner.go:323-349`).\n   - Öneri: Retry listesine 408, 409 ve çağrı zaman aşımını ekleyin; 504'ün ne zaman geldiğini açıklayın.\n\n6. **api.md:243 (uyarı kimliği biçimi) (düşük)**\n   - Belge: Kimlik her zaman `kod:alan:tür:değer` biçiminde.\n   - Kod (`backend/internal/content/warnings.go`):\n     - `OFFER_MISSING` alan yerine kanalı kullanıyor (satır 112).\n     - `UNSUBSCRIBE_TEXT` kimliğinde tür kısmı yok (satır 99).\n     - 64 kod noktası sınırı yalnız değere değil, \"tür:değer\" bütününe uygulanıyor (satır 106, 134-140).\n   - Öneri: Bu iki istisnayı ve sınırın kapsamını yazın.\n\n7. **api.md:267 (approve) (düşük)**\n   - Belge: Yalnız \"acks en fazla 500 kimlik\" deniyor.\n   - Kod: Şema her kimliği de en fazla 200 karakterle sınırlıyor (`campaigns.go:83`).\n   - Öneri: 200 karakter sınırını ekleyin.\n\n8. **api.md:337, 355-356 (Hata kodları tablosu) (düşük)**\n   - `UNAVAILABLE` \"Veritabanına ulaşılamıyor\" diye açıklanmış. Kod bu kodu kapanışta kesilen akış için de (`backend/internal/api/content.go:185-189`), istemci iptali için de (`respond.go:34-36`) döndürüyor.\n   - `SEGMENT_REQUIRED` ve `CONTENT_REQUIRED` açıklamaları yalnız içerik ve önizlemeyi anıyor. İkisi onay engeli olarak da dönüyor (`backend/internal/campaign/approve.go:107-127`). Önizleme `SEGMENT_REQUIRED` da dönebiliyor (`campaign/content.go:267-269`).\n   - Öneri: Açıklamaları bütün kullanımları kapsayacak biçimde genişletin.\n\n## 2. docs/architecture.md\n\n1. **architecture.md:3 ve 5 (Belge durumu, kaynak)**\n   - Belge: Durum satırı Faz 4'ü hiç anmıyor. Satır 5 \"DECISIONS.md (D0–D18)\" diyor.\n   - Kanıt: Belgenin kendisi D19–D24'e dayanıyor (satır 67, 75, 92-103). DECISIONS.md D0–D24 içeriyor (DECISIONS.md:12-38).\n   - Öneri: Faz 4 güncellemesini ekleyin ve aralığı D0–D24 yapın.\n\n2. **architecture.md:57 ve 59 (§2 api ve postgres satırları) (düşük)**\n   - Belge: api satırında \"gönder (durum geçişi ve kitle sayımı)\" yazıyor. postgres satırında `send_audiences` ve `send_attempts` tabloları yok.\n   - Kod: Gönder, kitleyi `send_audiences`'e donduruyor (`approve.go:299-309`, `backend/internal/dispatch/enqueue.go:24-41`). İki tablo migration'larda var (00005, 00007).\n   - Öneri: Dondurmayı ve iki tabloyu ekleyin.\n\n3. **architecture.md:60 ve 567 (mock uçları)**\n   - Belge: \"Hata ayarı ve inceleme uçları iç ağda kalır\".\n   - Kod: mock-provider'da hata ayarı ucu yok. Uçlar yalnızca send, `GET /v1/messages/{key}`, `GET /v1/inspect`, `healthz` ve `readyz` (`backend/internal/mockprovider/mockprovider.go:150-158`). Hata oranları env ile ayarlanıyor (`backend/internal/config/config.go:62-67`).\n   - Öneri: \"Hatalar env ile ayarlanır; iç ağda kalanlar durum ve inceleme uçlarıdır\" diye yazın.\n\n4. **architecture.md:104, 475, 658, 664 (§3 madde 11, §6, §10 S15 ve S21)**\n   - Belge: api ve worker'da `/metrics` var. \"Metrikler commit'ten sonra artar\". S21 için \"metrikle görünür\".\n   - Kod: api ve worker yalnızca `/healthz` ve `/readyz` sunuyor (`backend/internal/api/api.go:75-76`, `backend/internal/worker/worker.go:36-37`). `go.mod` dosyasında prometheus bağımlılığı yok, metrik kodu da yok.\n   - Öneri: `/metrics` ve metrik iddialarını kaldırın ya da \"yok\" diye işaretleyin.\n   - Not: D2, D4, D12, D14 ve D16'nın kapsam dışındaki gövdeleri de metrik anıyor.\n\n5. **architecture.md:331 (§4.2, `approved_digest`) (düşük)**\n   - Belge: Özet \"brief, sürümler ve kanal seti\" üzerinden alınıyor.\n   - Kod: Özet CTA bağlantısını, SMS altbilgisini ve içerik özetini de kapsıyor (`approve.go:247-256`).\n   - Öneri: Eksik üç alanı ekleyin.\n\n6. **architecture.md:365-386 (§4.3 indeksler) (düşük)**\n   - Belge: Tabloda şu dört indeks yok: `campaigns_list_idx`, `campaigns_sending_idx` (00003:55-56), `reservations_accepted_idx` ve `request_log_key_idx` (00004:18, 33).\n   - Öneri: Dördünü tabloya ekleyin.\n\n7. **architecture.md:395 (§4.4, `approved_version` ve `approved_digest` satırı)**\n   - Belge: \"Kim kontrol eder: Gönder; render edilen içeriğin özet eşitliği (R13d)\".\n   - Kod: Gönder CAS'ı yalnız sürüm, durum ve kirayı denetliyor (`approve.go:279-283`). Prepare özeti okumuyor (`dispatch/prepare.go:60-66`). İki alan yalnızca yazılıyor (`approve.go:222-231`) ve siliniyor (`repo.go:136-139`). R13d'yi sürüm CAS'ı ile `approved_content_version_id` koruyor (`expand.go:72-86`).\n   - Öneri: Sütunu bu mekanizmaya göre düzeltin. \"Özeti hiçbir yer okumuyor\" kısmı **olası**: test dışı gönderim yolunu okudum, ama tam bir grep yapamadım.\n\n8. **architecture.md:429 (§5, `draft → approved`)**\n   - Belge: Tetikleyici `POST /approve {version, acks}`.\n   - Kod: Gövde `{acks, note}` ve `additionalProperties: false` (`campaigns.go:80-86`). Sürüm `If-Match` ile geliyor (`campaigns.go:138`). Koşullar arasında \"süren üretim yok\" ve \"uyarı varsa gerekçe zorunlu\" da var (`approve.go:104-106`, `206-208`, `227`).\n   - Öneri: Tetikleyiciyi `POST /approve` (`If-Match`; `{acks, note}`) yapın ve iki koşulu ekleyin.\n\n9. **architecture.md:394 ve 428 (§4.4 ve §5, sürüm artışı) (düşük)**\n   - Belge: Sürüm brief, kanal seti, segment ya da içerik değişince artar.\n   - Kod: CTA değişikliği de sürümü artırıyor ve onayı düşürüyor (`service.go:180-192`).\n   - Öneri: CTA'yı da sayın.\n\n10. **architecture.md:458 ve 460 (§5 mesaj tablosu) (düşük)**\n    - Belge: `skipped` yalnızca \"toplu adım\"dan geliyor. Retry'da `next_attempt_at = app_now() + backoff`.\n    - Kod: Belirsiz bir denemeden sonra izin kalkarsa, sağlayıcıda kayıt yoksa mesaj Resolve yoluyla da `skipped` oluyor (`prepare.go:114-124`, `resolve.go:20-21`, `dispatcher.go:283-293`). Bekleme `max(backoff, Retry-After)` (`classify.go:133`).\n    - Öneri: İkisini de ekleyin.\n\n11. **architecture.md:566 (§7.4, veritabanı rolleri)**\n    - Belge: \"public şemasında DML; sürüm tablolarında ve llm_calls'ta yalnızca INSERT\".\n    - Kod:\n      - `scc_app` rolünün `campaigns` ve `messages` tablolarında DELETE yetkisi yok (00003:195).\n      - `rate_limits` tablosunda yalnız SELECT ve UPDATE var (00003:198).\n      - `send_attempts` ve `send_audiences` da yalnızca SELECT ve INSERT alıyor (00005:23, 00007:17, `backend/internal/dbadmin/dbadmin_test.go:25-34`).\n    - Öneri: Satırı bu yetki matrisine göre yazın.\n\n12. **architecture.md:689 (S33)**\n    - Belge: \"zaman kaydırma yalnızca olay tablosunu değiştirir\".\n    - Kod: `user_events` ile birlikte `users.created_at` ve `seed_meta.anchor_at` da kaydırılıyor (`backend/internal/seed/load.go:119-123`).\n    - Öneri: Üç tabloyu sayın.\n\n13. **architecture.md:708 (K-tablosu notu)**\n    - Belge: \"README henüz yok\".\n    - Gerçek durum: `README.md` var (iskelet hâlinde) ve \"Bilinen sınırlamalar\" bölümü yok.\n    - Öneri: \"README'nin son hâline taşınacak\" diye düzeltin.\n\n## 3. CLAUDE.md\n\n1. **CLAUDE.md:3 (girişteki kaynaklar, istenen kapsamın dışında)**\n   - Belge: \"DECISIONS.md (D0–D18)\".\n   - Öneri: D0–D24 yapın.\n\n2. **CLAUDE.md:88-104 (Komutlar tablosu) (düşük)**\n   - `make ps` hedefi Makefile'da var (Makefile:39-40), tabloda yok.\n   - Öneri: Tabloya ekleyin.\n\n3. **CLAUDE.md:70-75 (dizin haritası, web) (düşük)**\n   - `src/router` (`web/src/router/index.ts`) listelenmemiş.\n   - Öneri: Haritaya ekleyin.\n\n## 4. README.md\n\n1. **README.md:85 (düşük)**\n   - Belge: api-smoke iki kontrolü \"örnek ve demo brief için\" yapar.\n   - Kod: Betik üçüncü gönderimi (bütün seed, R14a) de yapıyor ve onda da send-check koşuyor (`scripts/api-smoke.sh:348-373`).\n   - Öneri: Bütün seed gönderimini de anın.\n\n## 5. DECISIONS.md\n\n1. **DECISIONS.md:3 (başlık satırı)**\n   - Belge: Faz 4'te revize edilenler listesinde D0, D1, D22 ve D24 yok.\n   - Kanıt: Dördünün de 2026-11-30 tarihli revizyonu var (satır 59, 89, 786, 823).\n   - Öneri: Dördünü listeye ekleyin.\n\n2. **DECISIONS.md:38 (indeks, D24 satırı) (düşük)**\n   - Belge: Satır asenkron genişletmeyi anmıyor.\n   - Kanıt: Bu karar D24 revizyonunda (satır 823) alındı. D0, D1 ve D8 de onu D24'e bağlıyor.\n   - Öneri: \"Asenkron genişletme\" ifadesini ekleyin.\n\n3. **Durum satırları (düşük)**\n   - D0, D1, D2, D4, D5, D6, D7, D8, D10, D13, D15, D16 ve D24'ün durum satırları (61, 91, 127, 194, 235, 276, 303, 345, 404, 503, 565, 617, 825) 2026-11-30 revizyonunu anmıyor. D3 (157) ve D14 (544) anıyor.\n   - Öneri: Durum satırlarını tek biçime getirin.\n\n4. **DECISIONS.md:151 (D3, Faz 4 revizyonu) (düşük)**\n   - Belge: \"Gönder transaction'ındaki INSERT … SELECT…\".\n   - Kod: Bu ifade satır 155'teki asenkron revizyonla geçersizleşti. Mesajlar artık genişletmede oluşuyor (`expand.go:82-86`, `enqueue.go:49-61`).\n   - Öneri: Cümleyi \"aşıldı (bkz. asenkron revizyon)\" diye işaretleyin.\n\n5. **DECISIONS.md:301 (D7, M4 revizyonu) (olası, düşük)**\n   - Belge: \"Yeni bağlantının sırası baştan başladığı için\" son sıra unutulur.\n   - Kod: Sıra numarası abonelerin paylaştığı kampanya akışına ait (`backend/internal/live/live.go:203-216`, `254-256`). Başka bir izleyici bağlıyken yeniden bağlanan istemci güncel sırayı alır, 1'i değil. Davranış yine de doğru.\n   - Öneri: Gerekçeyi \"akış kapanınca sıra baştan başlayabilir\" diye düzeltin.\n\n6. **DECISIONS.md:615 (D16, M4 revizyonu)**\n   - Belge: Yalnızca `send_attempts` tablosunun yetkisi anılıyor.\n   - Kod: `send_audiences` da `scc_app` için yalnızca SELECT ve INSERT alıyor (00007:17), ama D16'da hiç geçmiyor.\n   - Öneri: `send_audiences`'i ekleyin.\n\n7. **DECISIONS.md:759 (D21, M4 revizyonu) (düşük)**\n   - Belge: api-smoke v4 iki gönderim ve \"ikisinde de send-check\" olarak anlatılıyor.\n   - Kod: Betikte bütün seed gönderimi ve R14a ölçümü de var (`api-smoke.sh:348-373`).\n   - Öneri: Üçüncü adımı ekleyin.\n\n8. **DECISIONS.md:780 (D22 tablosu, Kimlik satırı)**\n   - Belge: Kimlik biçimi `kod:alan:değer`.\n   - Kod: Biçim `kod:alan:tür:değer` (`warnings.go:83`, `106`). D22'nin kendi revizyonu da (satır 786) ve api.md de bu biçimi yazıyor.\n   - Öneri: Tabloyu düzeltin.\n\n9. **DECISIONS.md:822 (D24, Bedel)**\n   - Belge: \"api-smoke ve CI iki gönderimle yaklaşık 1 dk uzar (verify'da api-smoke 86 sn)\".\n   - Kod: Artık üç gönderim var; üçüncüsü 7.035 mesajlık bütün seed gönderimi (`api-smoke.sh:348-373`). CI api-smoke'u koşuyor (`.github/workflows/ci.yml:53-54`).\n   - Öneri: Gönderim sayısını ve süreyi güncelleyin. 86 sn rakamının artık geçersiz olması **olası**.\n\n## Temiz bulunan bölümler\n\n- **api.md**\n  - Uç listesi, `api.go:87-104`'teki 14 rotayla birebir eşleşiyor.\n  - Hata ve alan kodu tabloları, `apperr` kayıt defteriyle kod ve HTTP durumu bazında eşleşiyor.\n  - Idempotency kapsamı ve `If-Match`'in özete girmesi doğru anlatılmış.\n  - Onay akışı (`acks`/`note`, `WARNINGS_NOT_ACCEPTED`, `APPROVAL_NOTE_REQUIRED`, NFC sonrası 500 sınırı) doğru.\n  - Gönder anlatımı ve 202 alanları doğru: dondurma, `queued`, `AUDIENCE_EMPTY` geri alması, ikinci gönderde `INVALID_TRANSITION`.\n  - `/stats` ve `/events` alanları doğru: `expanding`, `sent_per_s`, `requests_per_s`, `attempts`, `throttled`; ayrıca `retry: 1000` ve 15 sn ping.\n  - İçerik SSE olayları, mock senaryo listesi ve önizleme alanları doğru.\n- **architecture.md**\n  - §3 madde 6–10 (Freeze, 200 ms genişletme, dağıtım, finalizer, canlı durum) ve iki sequence diyagramı koda uyuyor.\n  - §4.1 ve §4.2'deki yeni tablolar, `expanded_at` ve CHECK kısıtları 00003–00007 migration'larıyla eşleşiyor.\n  - §5'teki diğer geçişler, §6'nın metrik dışındaki satırları, §7.2–7.3 ve §10'daki diğer senaryolar koda uyuyor.\n- **CLAUDE.md**\n  - Dizin haritasındaki paketler, dosyalar ve isimler mevcut: dispatch, provider, worker periyotları, `testdb` (Advance, FastForward), `testkit` (StartFullStack, `send_check.sql`), e2e, scripts.\n  - Komutlar tablosu Makefile'la eşleşiyor (yalnız `ps` eksik).\n  - Değişiklik tariflerinin tamamı doğru: config kayıt defteri, compose ve `.env.example` biçimi, yetki matrisi (`send_attempts` ve `send_audiences` dahil), segment kayıt defteri, apperr/FieldCodes ve test adları, prompt sürümleri, mockllm `Scenarios`/`plan`, `codeOf`/`WarningCodes`, Makefile biçimi.\n- **README.md**\n  - Komutlar tablosu doğru.\n  - Onay, gönder ve dashboard anlatımı arayüzle eşleşiyor (`SendDialog`, `SendDashboard`, \"Mesajlar kuyruğa alınıyor…\").\n  - Demo kuralı `TestDemoBriefAudience` testiyle eşleşiyor.\n  - send-check çıktısının anlatımı `send-check.sh` ve `send_check.sql` ile eşleşiyor.\n  - Mock sağlayıcı ve LLM varsayılanları `config.go`, `compose.yaml` ve `.env.example` ile eşleşiyor.\n- **DECISIONS.md**\n  - D19, D20 (M3 dahil) ve D23 koda uyuyor.\n  - 2026-11-30 revizyonlarından şunlar doğrulandı: D0, D1, D2 (parti boyu 23/47, 11.112 µs, havuzlar 4/16), D4, D8, D10, D13, D14 (SDK v2.15.0, x/text v0.44.0, Pinia 4.1.0), D15 (bağlantı satırları, HMAC), D21'in M3 ve kod inceleme revizyonları, D22'nin 47+`~`+16 hane kuralı, D24 revizyonu (`TestSendOfTheWholeSeedIsQuick` ve api-smoke'taki R14a ölçümü).\n  - D5 ve D6 revizyonlarını ayrıntılı denetlemedim.\n\nBunları değiştirmedim."
}
```

#### Araç sonucu

```
{"success":true,"message":"Report delivered to your caller."}
```
