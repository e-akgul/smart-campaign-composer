# Ajan 25: code-reviewer — Review phase 4 code changes

Başlangıç 2026-11-30 18:04:44 · model claude-opus-5-5 · ana oturumdaki çağrı `toolu_012g9WmnmvK81s8FJGBZyU5y`

## Görev · 2026-11-30 18:04:44

Smart Campaign Composer, Faz 4 kapanışı: fazda değişen kodun tam incelemesi. Repo: ~/Desktop/case_study_claude (dal faz-4, son commit 3f23201). Liste, önceki faz tag'inden bu yana `git diff --name-only faz-3..HEAD` çıktısı. Git çalıştıramazsın; dosyaları oku.

Faz boyunca kilometre taşı sonlarında (M2, M3, M4 ve asenkron genişletme) ayrı incelemeler yapıldı ve bulguları düzeltildi. Bunu bil, ama bu incelemede kendi gözünle, baştan bak: bütün fazı birlikte okuyunca görünen, parçalar arası sorunlar da önemli.

## Değişen kod dosyaları (testler hariç, 124)

.github/workflows/ci.yml Makefile backend/.golangci.yml backend/Dockerfile backend/cmd/mock-llm/main.go backend/cmd/mock-provider/main.go backend/cmd/scc/main.go backend/internal/api/api.go backend/internal/api/campaigns.go backend/internal/api/content.go backend/internal/api/gate.go backend/internal/api/respond.go backend/internal/apperr/apperr.go backend/internal/campaign/approve.go backend/internal/campaign/content.go backend/internal/campaign/content_repo.go backend/internal/campaign/expand.go backend/internal/campaign/finalize.go backend/internal/campaign/generate.go backend/internal/campaign/repo.go backend/internal/campaign/service.go backend/internal/campaign/state.go backend/internal/config/config.go backend/internal/content/content.go backend/internal/content/facts.go backend/internal/content/message.go backend/internal/content/render.go backend/internal/content/schema.go backend/internal/content/template.go backend/internal/content/warnings.go backend/internal/devtools/scrub/scrub.go backend/internal/dispatch/classify.go backend/internal/dispatch/dispatcher.go backend/internal/dispatch/enqueue.go backend/internal/dispatch/prepare.go backend/internal/dispatch/queue.go backend/internal/dispatch/ratelimit.go backend/internal/dispatch/resolve.go backend/internal/dispatch/results.go backend/internal/dispatch/state.go backend/internal/httpx/httpx.go backend/internal/httpx/retryafter.go backend/internal/idem/idem.go backend/internal/ids/ids.go backend/internal/jsonx/fieldstream.go backend/internal/jsonx/jsonx.go backend/internal/live/live.go backend/internal/llm/client.go backend/internal/llm/prompt.go backend/internal/llm/runner.go backend/internal/llm/stream.go backend/internal/logx/logx.go backend/internal/migrations/00003_campaigns_and_queue.sql backend/internal/migrations/00004_mock_provider.sql backend/internal/migrations/00005_send_attempts.sql backend/internal/migrations/00006_send_expansion.sql backend/internal/migrations/00007_send_audiences.sql backend/internal/migrations/migrations.go backend/internal/mockllm/brain.go backend/internal/mockllm/checks.go backend/internal/mockllm/content.go backend/internal/mockllm/mockllm.go backend/internal/mockprovider/mockprovider.go backend/internal/provider/client.go backend/internal/seed/generate.go backend/internal/segment/catalog.go backend/internal/segment/compile.go backend/internal/segment/count.go backend/internal/segment/registry.go backend/internal/segment/rule.go backend/internal/segment/schema.go backend/internal/segment/validate.go backend/internal/testdb/testdb.go backend/internal/testkit/full.go backend/internal/testkit/sample_brief.sql backend/internal/testkit/send.go backend/internal/testkit/send_check.sql backend/internal/testkit/sendcheck.go backend/internal/testkit/stack.go backend/internal/testkit/testkit.go backend/internal/textx/sms.go backend/internal/textx/textx.go backend/internal/worker/run.go backend/internal/worker/worker.go compose.yaml scripts/api-smoke.sh scripts/send-check.sh web/nginx/nginx.conf web/src/App.vue web/src/api/client.ts web/src/api/live.ts web/src/api/sse.ts web/src/api/types.ts web/src/components/ApprovalPanel.vue web/src/components/AudienceCounts.vue web/src/components/BriefEditor.vue web/src/components/ChannelToggles.vue web/src/components/CharCounter.vue web/src/components/ContentEditor.vue web/src/components/ContentPanel.vue web/src/components/ContentWarnings.vue web/src/components/ErrorBanner.vue web/src/components/ProviderBadge.vue web/src/components/RecipientPreview.vue web/src/components/RuleList.vue web/src/components/SegmentPanel.vue web/src/components/SegmentValueForm.vue web/src/components/SegmentWarnings.vue web/src/components/SendDashboard.vue web/src/components/SendDialog.vue web/src/components/StatusBadge.vue web/src/i18n/errors.ts web/src/i18n/tr.ts web/src/main.ts web/src/router/index.ts web/src/stores/campaign.ts web/src/stores/dashboard.ts web/src/stores/meta.ts web/src/text/count.ts web/src/views/CampaignListView.vue web/src/views/CampaignView.vue web/src/views/HomeView.vue web/src/views/NewCampaignView.vue web/src/views/UnsubscribeView.vue

## Değişen test dosyaları (57; kontrol listesinin 7. maddesi için)

backend/internal/api/{api_test,approve_test,content_test,segment_test}.go, backend/internal/campaign/{expand_test,finalize_test,repo_test,state_test}.go, backend/internal/config/config_test.go, backend/internal/content/{content_test,message_test,render_test,warnings_test}.go, backend/internal/dbadmin/dbadmin_test.go, backend/internal/dispatch/{classify_test,export_test,queue_test}.go, backend/internal/e2e/e2e_test.go, backend/internal/httpx/{httpx_test,retryafter_test}.go, backend/internal/idem/idem_test.go, backend/internal/jsonx/{fieldstream_test,jsonx_test,render_test}.go, backend/internal/live/{live_test,rates_test}.go, backend/internal/llm/{client_test,prompt_test,retry_test,runner_test,stream_test,watchdog_test}.go, backend/internal/migrateseed/migrateseed_test.go, backend/internal/migrations/migrations_test.go, backend/internal/mockllm/{brain_test,mockllm_test,stream_test}.go, backend/internal/mockprovider/provider_test.go, backend/internal/policy/{ci_test,errorcodes_test,statewrites_test}.go, backend/internal/provider/client_test.go, backend/internal/segment/segment_test.go, backend/internal/skeleton/skeleton_test.go, backend/internal/testkit/testkit_test.go, backend/internal/textx/textx_test.go, backend/internal/worker/worker_test.go, web/src/__tests__/{app,campaign-list,char-counter,client,content-stream,rule-list,segment-generate,send-flow,text-vectors}.spec.ts, web/src/__tests__/helpers.ts.

## Kurallar

CLAUDE.md'nin değişmez kuralları bu oturumda iki madde aldı (oturum başındaki kopyanda olmayabilir):
- **Gönder kitleyle büyümez (R14a, D24):** gönder durumu değiştirir ve kitleyi `send_audiences`'e dondurur. Mesajları worker'ın genişletmesi oluşturur.
- **Mesaj yazımları geçiş tablosundan türer:** `internal/dispatch/state.go` (D8 revizyonu).

Diğer kurallar senin kontrol listende ve CLAUDE.md'de.

## Çıktı

- Her bulguyu kodu okuyarak doğrula; emin olmadığını "olası" diye işaretle.
- Bulguları önem sırasıyla (kritik, yüksek, orta, düşük) dosya:satır, somut hata senaryosu (girdi ya da durum → yanlış sonuç) ve düzeltme yönüyle raporla.
- Dosya değiştirme.
- Sonda kontrol listesinin her maddesi için kısa bir durum ver ve sorun bulmadığın başlıkları say.

## Görev · 2026-11-30 18:04:44

<system-reminder>
Your final report is delivered through SubagentHandback: when your work is complete, call SubagentHandback({message: <your full report>}). The call ends your run, so make it your last step. Only a SubagentHandback call reaches your caller as your result; plain text you write at the end is not delivered.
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

## Ajan · 2026-11-30 18:04:46

Önce gereksinimleri ve kararları okuyorum, ardından kodu.

### Araç çağrısı: Grep

```
{
 "pattern": "^#+ ",
 "path": "~/Desktop/case_study_claude/DECISIONS.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
1:# Teknik Kararlar
10:## Özet
42:## D0 — Mimari seçeneği
63:## D1 — Kuyruk
93:## D2 — Kanal başına global 100/sn (birden çok worker olsa bile)
129:## D3 — Çift gönderimin önlenmesi
159:## D4 — Retry'ın uygulanması
196:## D5 — Segment kuralının temsili
237:## D6 — LLM çağrı akışı, streaming ve mock/Claude geçişi
278:## D7 — Canlı güncelleme
305:## D8 — Kampanya ve mesaj durum makineleri
347:## D9 — `make test` nerede koşar
380:## D10 — Uygulama içi yetki kapsamı
406:## D11 — Seed'deki kullanıcı alanları
438:## D12 — Gönderim durumunun anlamı
460:## D13 — Tekrarlanan istekler ve eşzamanlı düzenleme
505:## D14 — Teknoloji yığını
546:## D15 — Faz 1'den kalan noktalar
567:## D16 — Çalışma zamanı sınırları: portlar, ağlar, veritabanı rolleri ve secret'lar
619:## D17 — Faz 3 iskeleti: imajlar, araçlar, seed ve test düzeni
665:## D18 — Gizli bilgi korumaları ve CI
691:## D19 — API sözleşmesi ve istek kapısı
711:## D20 — LLM istemcisi ve çalıştırma döngüsü
736:## D21 — mock-llm ve api-smoke
764:## D22 — İçerik ve doğruluk kontrolleri
790:## D23 — Akışlı içerik üretimi
809:## D24 — Gönderim hattı, dashboard'daki iki hız ve iki kontrol
829:## Review soruları (requirements.md Ek B)
866:## Bağımsız tasarım incelemesi (2026-11-29)
```

### Araç çağrısı: Grep

```
{
 "pattern": "^#+ ",
 "path": "~/Desktop/case_study_claude/docs/requirements.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
1:# Gereksinim Matrisi — Smart Campaign Composer
16:## Gösterim
25:## 1. Gereksinim matrisi
27:### 1.1 Kampanya ve kitle
38:### 1.2 İçerik
50:### 1.3 Gönderim
61:### 1.4 Takip
70:### 1.5 LLM entegrasyonu
84:### 1.6 Fonksiyonel olmayan
99:### 1.7 Teslimat ve süreç
114:### 1.8 Bonus (case'te listelenenler)
123:### 1.9 Ek bonus adayları (kaynaklarda yok, önerim)
133:## 2. Yalnızca beklentilerde olanlar
139:## 3. Çelişki kontrolü
151:## 4. Yoruma açık noktalar
181:## 5. Kapsam (kabul edildi)
204:## 6. En riskli üç gereksinim
220:## 7. Bağımsız çapraz kontrolün sonucu
234:## 8. Faz kapanışları
238:### Faz 1 — Gereksinim analizi (2026-11-28, tag `faz-1`)
278:### Faz 2 — Mimari ve teknik kararlar (2026-11-28 – 2026-11-29, tag `faz-2`)
301:### Faz 3 — İskelet ve geliştirme araçları (2026-11-29, tag `faz-3`)
372:## Ek A — İzlenebilirlik
433:## Ek B — Review görüşmesinde beklenen sorular (yanıtları DECISIONS.md'de)
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/docs/requirements.md",
 "offset": 25,
 "limit": 110
}
```

#### Araç sonucu

```
25	## 1. Gereksinim matrisi
26	
27	### 1.1 Kampanya ve kitle
28	
29	| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
30	|---|---|---|---|---|---|---|---|
31	| R1 | F | Pazarlamacı doğal dille brief yazıp kampanya taslağı oluşturur; kampanyalar listelenir | 10–2.000 karakterlik brief kabul edilir; boş, yalnız boşluk ya da 2.000'i aşan brief → 422 ve alanın altında Türkçe hata; geçerli brief ile `draft` kampanya oluşur ve listede durumuyla görünür; sayfa yenilenince kampanya URL'den geri yüklenir | C §İş bağlamı, §Kullanıcı akışı | | MVP | açık |
32	| R2 | F | Claude, brief'ten yapılandırılmış (JSON) segment kuralı üretir | (a) Çıktı sürümlü segment şemasına uyar (R24); (b) örnek brief → `şehir = İstanbul` ∧ son **30** günde sepete ekleme ≥ 1 ∧ son 30 günde satın alma = 0 (Y2); mock ile otomatik test, gerçek modelle R59; (c) brief'in kurala dökülemeyen kısımları ayrı bir `unmapped` listesinde döner, sessizce düşürülmez (düşürmek kitleyi genişletir); liste boş değilse UI uyarır ve onaydan önce açık kabul ister (fikstür testi); (d) anlamsız ya da yalnız emojiden oluşan brief'te kural üretilmez, kullanıcıya açıklama döner; (e) segment adımı stream gerektirmez | C §Akış-1, §AI; (c) T (B §Güvenilirlik: "AI çıktılarının doğruluğu") | ◐ | MVP | açık |
33	| R3 | F | Segment kuralı backend'de doğrulanır; LLM çıktısı SQL olarak çalıştırılmaz | (a) Beyaz liste dışı alan/operatör, tip uyuşmazlığı ya da aralık dışı değer (ör. gün 1–365 dışı) → `SEGMENT_INVALID` + alan bazlı hata listesi; sorgu hiç çalışmaz; (b) SQL yalnızca doğrulanmış kuraldan, parametreli sorguyla kurulur: `'; DROP TABLE users;--` gibi değerler literal işlenir, test sonrası şema ve satır sayıları değişmez; (c) karmaşıklık sınırı: ≤ 20 koşul, ≤ 50 değerli listeler, iç içe yapı Y3'e göre; (d) koşulsuz (boş) kural reddedilir; (e) tüm tabanın %50'sinden fazlasını kapsayan kural UI'da uyarı üretir; (f) kural, zaman için yalnızca göreli süre (gün) kabul eder; mutlak tarih içeren kural reddedilir (model bugünün tarihini bilmez); zaman pencereleri testlerde sabit saatle doğrulanır | C §Kitle, §AI; (f) T (§7) | | MVP | açık |
34	| R4 | F | Arayüz kaç kişiye gideceğini gösterir | (a) Segment eşleşmesi, kanal bazında erişilebilir sayı (izinli + geçerli iletişim bilgisi, adres tekilleştirmesi sonrası) ve hariç tutulanlar (neden kırılımıyla) gösterilir; (b) gösterilen sayılar aynı kural için doğrudan SQL COUNT ile birebir eşit (entegrasyon testi); ayrıca örnek brief'in sayısı elle yazılmış bir referans SQL sorgusuyla karşılaştırılır (golden test; çevirici kendi kendini doğrulamasın); (c) veri değişmediyse gönderimde oluşan mesaj sayısı = onayda gösterilen erişilebilir sayı (Y5); (d) 5.000 kullanıcıda sayım ≤ 1 sn; (e) erişilebilir kitle 0 ise onay ve gönderim engellenir (API 4xx), UI nedenini açıklar; (f) kanal seçimi: varsayılan iki kanal, LLM brief'ten kanal tercihi önerebilir, pazarlamacı kanalları açıp kapatır; kapalı kanalda mesaj oluşmaz, sayılar buna göre güncellenir (Y6) | C §Akış-1, §Kitle; (b) golden test ve (e) onay engeli: T (§7) | | MVP | açık |
35	| R5 | F | Segment insan-okunur gösterilir ve düzeltilebilir | (a) Kural Türkçe koşul listesi olarak gösterilir (ör. "Şehir: İstanbul", "Son 30 günde sepete ekleme: en az 1", "Son 30 günde satın alma: yok"); bu metin LLM'in serbest açıklamasından değil, doğrulanmış kuraldan üretilir (test: mock kuralda `Ankara`, açıklamada "İstanbul" → UI "Ankara" gösterir); (b) brief düzenlenip kural yeniden üretilebilir, sayı kendiliğinden güncellenir; (c) mevcut koşulların değerleri (ör. şehir, gün sayısı) formla düzeltilebilir, sonuç aynı backend doğrulayıcısından geçer (Y7) | C §İş bağlamı ("son kararı insanın verdiği"), §Akış-3; T | | MVP | açık |
36	| R6 | F | İzni olmayan kullanıcıya o kanaldan mesaj gönderilmez | (a) Kanal izni ya da o kanal için geçerli iletişim bilgisi olmayan alıcıya o kanalda mesaj oluşmaz; sayımda "hariç" görünür; (b) izin filtresi LLM'den bağımsızdır: kural izin alanlarına referans veremez, filtreyi sunucu her sorguya zorunlu ekler; (c) izin gönderim anında yeniden kontrol edilir; arada izni kalkan alıcı `skipped` (neden: izin) olur; (d) test: seed'de izinsiz olduğu bilinen alıcılara mock provider kaydında 0 mesaj; (e) izin değeri boş ya da bilinmiyorsa alıcı izinsiz sayılır (varsayılan ret); seed'de böyle kayıtlar var ve test bunu doğrular | C §Kitle; (b, c) T; (e) T (§7) | | MVP | açık |
37	
38	### 1.2 İçerik
39	
40	| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
41	|---|---|---|---|---|---|---|---|
42	| R7 | F | SMS ve e-posta içeriği Claude ile üretilir ve ekrana stream edilir | (a) Brief ve segment özetinden SMS metni, e-posta konusu ve gövdesi üretilir; (b) içerik parça parça akar: mock ile ilk parça ≤ 1 sn ve ≥ 5 ara güncelleme (bileşen testi); ilk parça gelene kadar UI "hazırlanıyor" durumunu gösterir, askıda görünmez; gerçek modelde zaman aşımları R26a'ya göre; (c) akış bitince tam çıktı doğrulanır (R24, Y12); akan metin yalnızca önizlemedir, kaydedilen ve onaylanabilen yalnızca doğrulanmış sonuçtur; doğrulama başarısızsa akan taslak görünür biçimde hata durumuyla değiştirilir; (d) akış ortasında hata ya da kopma → yarım içerik kaydedilmez, UI hata ve "Tekrar dene" gösterir, kampanya önceki tutarlı durumunda kalır (Y13); (e) stream, tarayıcının kullandığı adres üzerinden (compose'taki ters proxy dahil) tamponlanmadan akar: `curl -N` ile olaylar tek tek gelir; (f) ◆ brief'teki ton talimatı (örnek brief'te "Samimi ama kısa olsun") içerik prompt'una açık bir talimat olarak taşınır; test: mock LLM'e giden istekte ton ifadesi yer alır; ton otomatik ölçülmez, onay ekranında brief içerikle birlikte görünür ve son kontrol insan onayındadır (R13) | C §Akış-2, §AI; (f) C §Kullanıcı akışı (örnek brief), ◆ B §Faz 1 kapanış notları | ◐ | MVP | açık |
43	| R8 | F | SMS en fazla **160** karakter | (a) Render edilmiş SMS ≤ 160 karakter (kişiselleştirme dahil, Y4); aşan içerik kaydedilemez ve onaylanamaz (422 `SMS_TOO_LONG`); (b) sayım birimi Y4'e göre; frontend sayacı ile backend doğrulayıcı ortak test vektörlerinde (Türkçe karakter, emoji, GSM genişletilmiş karakterler) aynı sonucu verir; ör. 160 × "ş" geçer, 161 × "ş" kalır (Go `len()` bayt, JS `.length` UTF-16 birimi saydığı için ikisi de doğrudan kullanılmaz); (c) LLM limiti aşarsa onarım döngüsü çalışır (R25); (d) UI kalan karakteri gösterir, aşımda uyarır ve onayı pasif yapar; (e) GSM-7/UCS-2 kodlaması ve SMS parça sayısı bilgi olarak gösterilir; (f) yapılandırılabilir sabit SMS altbilgisi (ör. ret metni; varsayılan boş) 160 sayımına dahildir (Y25) | C §İçerik; (b, e, f) T | | MVP (e: Bonus) | açık |
44	| R9 | F | E-posta konusu en fazla **80** karakter; gövde sınırlı | (a) Konu 1–80 karakter (aynı sayım kuralı, render sonrası); (b) gövde boş olamaz ve ≤ 5.000 karakter; (c) gövde biçimi Y14'e göre; (d) ihlalde 422 + alan bazlı hata; (e) ◆ abonelikten çıkma satırını LLM üretmez: sistem, render sırasında gövdenin sonuna sabit Türkçe şablonla ekler (bağlantı biçimi D15); satır düzenlenebilir gövdeye ve 5.000 karakter sınırına dahil değildir, önizlemede salt-okunur görünür; test: render edilen her e-postada satır tam bir kez ve en sonda yer alır; LLM çıktısı benzer bir ifade içerirse uyarı | C §İçerik; (b, c) T; (e) B §Faz 1 kapanış notları | ◐ | MVP | açık |
45	| R10 | F | `{{first_name}}` gibi kişiselleştirme değişkenleri desteklenir | (a) Beyaz listedeki değişkenler desteklenir (Y15); (b) liste dışı (`{{phone}}`) ya da bozuk sözdizimli (`{{first_name}`) değişken doğrulamada hata verir; (c) render tek geçişlidir: alıcı verisindeki `{{…}}` yeniden yorumlanmaz; (d) boş değerde tanımlı geri dönüş metni kullanılır; (e) render sonrası kanal limitleri korunur (Y4): 40 karakterlik bir `first_name` ile bile SMS 160'ı, konu 80'i aşmaz; (f) önizleme, seçilen bir seed alıcısıyla render edilmiş hali gösterir; (g) gönderilen hiçbir mesajda `{{`, `<no value>` (Go şablon varsayılanı) ya da `null` geçmez | C §İçerik; (b–f) T | | MVP | açık |
46	| R11 | F | Pazarlamacı önizler ve gerekirse düzenler | (a) SMS, konu ve gövde düzenlenebilir; (b) her kayıtta R8–R10 doğrulayıcıları sunucuda çalışır, geçersizse 422 + alan bazlı Türkçe hata; UI atlanıp doğrudan API'ye gönderilen 161 karakterlik SMS de 422 alır; (c) her düzenleme yeni içerik sürümü oluşturur; LLM'in ürettiği ilk sürüm saklanır | C §Akış-3; (c) T | | MVP | açık |
47	| R12 | F | AI içeriğinin doğruluk kontrolleri | (a) Brief'te geçmeyen yüzde ya da tutar içerikte geçerse uyarı (ör. brief %30, içerik %50); mock fikstürüyle test; (b) brief'te olmayan kupon kodu, URL, tarih ya da son gün ifadesi uydurulmaz (ör. "31 Aralık'a kadar", "31.12", "son 3 gün", "bu hafta sonuna kadar"); tespit edilirse uyarı, brief'te aynı ifade geçiyorsa uyarı yok; her biçim için fikstür testi (Y16); (c) uyarılar onayı engellemez ama onaydan önce açıkça kabul edilmeleri gerekir ("Uyarıları gördüm"); kabul, onay kaydında saklanır (son karar insanda); (d) brief'teki teklif (ör. %30 indirim) içerikte geçmiyorsa uyarı (mock fikstürüyle test) | B §Güvenilirlik ("AI çıktılarının doğruluğu"); (b) tarih/son gün: B §Faz 1 kapanış notları; (d) T (§7) | ◆ | MVP | açık |
48	| R13 | F | İnsan onayı olmadan gönderim yok; onay sürümü kilitler | (a) Yalnızca geçerli segment ve geçerli içerikle `approved` durumuna geçilir; (b) onay, kural ve içerik sürümünü kilitler (içerik özeti/hash saklanır); onaydan sonra düzenleme onayı düşürür (yeniden onay gerekir), gönderim başladıktan sonra düzenleme 409; (c) onaysız kampanyada gönderim isteği 409; (d) gönderilen her mesaj onaylanan sürümden render edilir (test: hash eşitliği); (e) onay kaydı: zaman ve onaylayan (Y1); (f) onay ve gönderim iki ayrı eylemdir: "Onayla" kilitler, "Gönder" kuyruğa alır (Y17); (g) yumuşak uyarılar (R2c, R3e, R12) gerekçeli kabulle geçilebilir ve kaydedilir; sert kurallar (160/80, izin, şema, boş kural) hiçbir koşulda geçilemez | C §İş bağlamı, §Akış-3 | | MVP | açık |
49	
50	### 1.3 Gönderim
51	
52	| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
53	|---|---|---|---|---|---|---|---|
54	| R14 | F | Gönderim asenkron kuyrukla yapılır | (a) Gönderim isteği 5.000 alıcıda ≤ 500 ms içinde 202 döner; (b) mesajlar kalıcı kuyruktan arka plan worker'larıyla işlenir; (c) ◆ API ya da worker yeniden başlasa da bekleyen mesaj kaybolmaz (R35); (d) gönderim yalnızca yapılandırılmış mock provider adresine yapılır; kodda gerçek bir SMS/e-posta sağlayıcı istemcisi yoktur | C §Gönderim, §Akış-4; (c) B §Güvenilirlik; (d) C §Kullanıcı akışı ("Gerçek kimseye mesaj gitmez"), T (§7) | ◐ | MVP | açık |
55	| R15 | F | Kanal başına saniyede en fazla **100** mesaj | (a) Kanal başına sağlayıcı çağrısı (retry'lar dahil) herhangi bir kayan 1 sn pencerede ≤ 100; gönderici zaman damgalarıyla ölçülür, mock provider kaydıyla çapraz kontrol edilir; hata enjeksiyonu kapalıyken mock'un kendi hız sınırından gelen 429 sayısı 0; (b) limit tüm kampanyalar ve worker örnekleri için ortak (Y10): aynı anda 2 kampanya çalışırken de kanal toplamı ≤ 100/sn; (c) hata enjeksiyonu kapalıyken 2.000 mesajlık kanal ortalama ≥ 80 msg/sn ile tamamlanır (limitleyici gereksiz tutucu değil); (d) limit env ile yapılandırılır, testler düşük limitle de koşabilir | C §Gönderim; (b–d) T | | MVP | açık |
56	| R16 | F | Aynı kişiye aynı mesaj iki kez gitmez | (a) (kampanya, alıcı, kanal) için DB tekil kısıtı; aynı kampanya ve kanalda aynı normalize adrese tek mesaj (Y8); (b) her mesaj sabit bir idempotency anahtarıyla gönderilir; aynı iş N kez yeniden işlense de sağlayıcı kabul kaydında 1 kez görünür (Y9); (c) hata enjeksiyonlu (5xx, 429, kabul-sonrası zaman aşımı) ve çökme testlerinde sağlayıcıdaki yinelenen mesaj sayısı 0; (d) ◆ aynı kampanyaya 10 paralel "gönder" isteği → tek gönderim çalışması | C §Gönderim; (d) B §Güvenilirlik | ◐ | MVP | açık |
57	| R17 | F | Retry stratejisi | (a) Geçici hatalar (5xx, 429, zaman aşımı, bağlantı hatası) üstel geri çekilme + ±%20 jitter ile yeniden denenir (öneri: taban 2 sn, ×2, tavan 60 sn, en fazla 6 deneme → yaklaşık 50–75 sn'lik ufuk); (b) 429'da `Retry-After` dolmadan yeniden denenmez (Y11); ilk denemeden itibaren toplam bekleme 5 dk'yı aşacaksa mesaj `failed(exhausted)` olur (D4); (c) kalıcı hatalar (400/422, ör. geçersiz numara) denenmez → `failed` + neden kodu; (d) deneme sayısı ve son hata mesaj bazında saklanır; (e) azami denemeden sonra `failed` (dead-letter) ve dashboard'da görünür; (f) test: "N kez hata (bağlantı hataları dahil), sonra başarı" → `sent` ve deneme = N+1; "sürekli hata" → 6 denemede `failed`; (g) geri çekilmede bekleyen mesaj diğer mesajları bekletmez (head-of-line blocking yok) | C §Gönderim ("Retry stratejisini sen tasarla"), §Kaynaklar | | MVP | açık |
58	| R18 | F | Mock SMS/e-posta provider gerçek bir servisi taklit eder; hata, gecikme ve 429 döndürür | (a) Compose'ta ayrı servis; (b) env ile yapılandırılır: 5xx oranı, gecikme aralığı, 429 oranı (`Retry-After` ile), kabul-sonrası zaman aşımı oranı, kendi hız sınırı; (c) sabit tohumla deterministik mod: testler tekrarlanabilir; (d) idempotency anahtarına göre tekilleştirir; 30 sn içinde tamamlanmayan rezervasyonu düşürür (D3); (e) inceleme endpoint'i: alınan mesajlar, kanal bazında saniyelik histogram, yineleme sayısı; (f) varsayılan compose ayarı "zaman zaman" hata üretir (öneri: %5 5xx, %3 429, %1 kabul-sonrası zaman aşımı, 50–500 ms gecikme) | C §Kaynaklar; (c–f) T | | MVP | açık |
59	| R19 | F | Birkaç bin kullanıcılık sahte seed | (a) ≥ 5.000 kullanıcı; alanlar: ad, soyad, e-posta, telefon (E.164), şehir, dil, kanal izinleri (SMS/e-posta), zaman damgalı alışveriş geçmişi (sepete ekleme ve satın alma olayları); (b) deterministik (sabit tohum) ve idempotent (ikinci `up` kopya üretmez); (c) zaman damgaları seed anına göre göreli: proje hangi gün çalıştırılırsa çalıştırılsın, kalıcı volume ile seed'den haftalar sonra açıldığında da örnek brief sonuç verir (mekanizma D11: her açılışta zaman damgaları kaydırılır); (d) örnek brief'in erişilebilir kitlesi 100–1.000 kişi; (e) uç durumlar: yalnız SMS izni, yalnız e-posta izni, hiç izin yok, izin değeri boş kayıtlar (R6e), boş ad, uzun ad, Türkçe karakterli adlar, eksik ya da geçersiz telefon, iletişim adresini paylaşan kayıtlar; (f) gerçek kişi verisi yok: e-postalar ayrılmış alan adlarında (`example.com`), telefonlar kurgusal | C §Kaynaklar; (b–f) T | | MVP | kısmi |
60	
61	### 1.4 Takip
62	
63	| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
64	|---|---|---|---|---|---|---|---|
65	| R20 | F | Dashboard gönderim durumunu canlı gösterir | (a) Kampanya ve kanal bazında: toplam, kuyrukta, gönderiliyor, gönderildi, başarısız, atlandı, yeniden denenecek; ilerleme ve anlık hız (msg/sn); (b) sayfa yenilemeden güncellenir, durum değişikliği UI'a ≤ 2 sn içinde yansır; (c) her an gönderildi + başarısız + atlandı + bekleyen = toplam; (d) ◆ bağlantı koparsa (ör. backend yeniden başlatma) UI kendiliğinden yeniden bağlanır ve backend döndükten sonra ≤ 5 sn içinde doğru sayılara döner; (e) bitişte `completed` / `completed_with_failures` ve başarısızlık nedenlerinin kırılımı görünür | C §Akış-5, §Takip; (d) B §Güvenilirlik | ◐ | MVP | açık |
66	| R21 | F | Canlı gönderim durumu endpoint'i | (a) Kampanya durum/istatistik JSON endpoint'i; (b) canlı akış endpoint'i (SSE, D7): bağlanan istemci önce güncel anlık görüntüyü, sonra değişiklikleri alır; (c) olmayan kampanya → 404; (d) endpoint'ler örnek istek/yanıtla dokümante (`docs/api.md` ya da OpenAPI) | C §Takip; (b–d) T | | MVP | açık |
67	| R22 | F | Metrics endpoint'i | (a) `GET /metrics` Prometheus metin formatında 200 (API ve worker için); (b) en az: kanal × durum gönderim sayaçları, sağlayıcı yanıt kodu sayaçları, retry sayacı, kuyruk derinliği, LLM çağrı sayısı / gecikme / doğrulama hatası; (c) test kampanyası sonrası sayaçlar DB sayılarıyla eşleşir (Y20) | C §Takip; (b, c) T | | MVP | açık |
68	| R23 | F | Health check endpoint'leri | (a) Liveness: süreç ayaktaysa 200; (b) readiness: DB (ve kuyruk) erişilemezken ≤ 5 sn içinde 503, erişilince 200; (c) compose healthcheck'leri bu endpoint'leri kullanır; worker ve mock provider dahil her serviste healthcheck var | C §Takip; (a–c) T | | MVP | tamam |
69	
70	### 1.5 LLM entegrasyonu
71	
72	| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
73	|---|---|---|---|---|---|---|---|
74	| R24 | F | Claude çıktısı yapılandırılmış JSON'dur ve backend'de kontrol edilir | (a) Segment ve içerik çıktıları sürümlü JSON şemasıyla doğrulanır: zorunlu alanlar, tipler, enum'lar, bilinmeyen alan yok; (b) şu sınıfların her biri için tanımlı davranış ve mock fikstürlü test: bozuk JSON, kesilmiş çıktı (`stop_reason: max_tokens`), reddetme (`stop_reason: refusal`), markdown çitli JSON, JSON dışı ek metin, boş yanıt, şemaya uyan ama iş kuralını ihlal eden çıktı; (c) doğrulanmamış çıktı asla "geçerli" kaydedilmez; ham çıktı denetim için saklanır (R32) | C §AI ("Doğrulama") | | MVP | açık |
75	| R25 | F | Geçersiz çıktıda kontrollü onarım | (a) Doğrulama hatasında hatalar modele geri beslenerek en fazla 2 yeniden deneme; (b) mock "önce geçersiz, sonra geçerli" → başarı, deneme sayısı kayıtlı; (c) "hep geçersiz" → 3. denemeden sonra `LLM_OUTPUT_INVALID`; kampanya tutarlı durumda, UI'da Türkçe hata, "Tekrar dene" ve içeriği elle yazma yolu | C §AI ("çıktısını güvenilir hale getirmeni bekliyoruz"); mekanizma T | | MVP | açık |
76	| R26 | NF | LLM API hatalarına dayanıklılık | (a) Zaman aşımları tanımlı (öneri: segment 30 sn; içerik ilk parça 20 sn, parçalar arası boşta kalma 15 sn, toplam 90 sn); (b) 429 / 529 (overloaded) / 5xx / bağlantı hatasında sınırlı yeniden deneme (≤ 2, üstel + jitter, `retry-after`'a uyar); SDK'nın kendi yeniden denemeleriyle çarpılmaz, toplam deneme üst sınırı tanımlı; (c) `refusal` yeniden denenmez; `max_tokens` geçersiz çıktı sayılır, kısmi çıktı kullanılmaz; (d) 400/401/402/403 denenmez → Türkçe hata; mock'a sessizce geçilmez; (e) istemci bağlantıyı keserse üst akış çağrısı iptal edilir; (f) her hata sınıfı mock ile test edilir; kullanıcıya teknik ayrıntı sızdırmayan Türkçe mesaj gösterilir | B §Güvenilirlik ("hata durumları, retry mekanizmaları") | ◆ | MVP | açık |
77	| R27 | F | Testler gerçek API key olmadan mock LLM ile çalışır | (a) `ANTHROPIC_API_KEY` tanımsızken `make test` geçer; (b) testler Anthropic API'ye ağ çağrısı yapmaz (dış ağ çağrısı testi başarısız kılar); (c) mock senaryoları: geçerli, bozuk JSON, şema ihlali, limit aşımı, bilinmeyen değişken, enjeksiyon denemesi, yavaş stream, stream ortasında hata, 429/529, `refusal`, `max_tokens` | C §AI ("Test edilebilirlik"); B §Test | | MVP | kısmi |
78	| R28 | NF | Gerçek Claude yapılandırması ve canlı doğrulanamayan yolun güvenceye alınması | (a) Key `.env` → `ANTHROPIC_API_KEY`; `.env.example` repoda, `.env` git dışında; (b) sağlayıcı seçimi Y21'e göre; (c) model kimliği env ile yapılandırılır (varsayılan `claude-opus-5-5`, env ile değiştirilebilir; D6); (d) key loglara, hata yanıtlarına ve frontend'e asla çıkmaz (log redaksiyon testi; frontend derleme çıktısında key deseni taraması 0 eşleşme); (e) gerçek istemci, Messages API'nin dokümante istek biçimini ve SSE olay dizisini (message_start → content_block_delta … → message_stop; akış ortası `error`, `max_tokens`, `refusal` dahil) üreten yerel sahte sunucuya karşı sözleşme testinden geçer; golden request testi, istekte güncel modellerde 400 döndüren alanların (sampling parametreleri, assistant prefill, zorunlu `tool_choice`, kapatılmış thinking) ve şemada desteklenmeyen kısıtların (`maxLength`, `minimum`, özyineleme) olmadığını doğrular; (f) key varsa koşan tek komutluk canlı smoke test hazır (ör. `make smoke-live`; bizde koşulamaz, README'de belirtilir); (g) UI aktif sağlayıcıyı (Mock / Claude) gösterir | C §Kaynaklar; (b–g) T (B §Kısıtlar: key yok) | ◐ | MVP | kısmi |
79	| R29 | F | Key yokken anlamlı demo (mock LLM davranışı) | (a) Key yokken compose'ta uçtan uca akış çalışır; (b) demo mock'u brief'ten şehir / gün / indirim / kanal ipuçlarını çıkarıp R24 şemasına uyan kural ve içerik üretir; örnek brief için beklenen kural birebir; (c) içerik ≥ 5 parçada, yapılandırılabilir gecikmeyle akar; (d) hata senaryoları (geçersiz JSON, limit aşımı, `refusal` vb.) env ya da geliştirici ayarıyla seçilebilir; değerlendirici doğrulamayı ve onarımı canlı görebilir (fikstürler testlerde zaten var); (e) demo mock'u tanımadığı brief'te kural uydurmaz, "mock bu brief'i yorumlayamadı" uyarısı döner; README mock'un sınırlarını yazar | C §Kaynaklar ("mock bir LLM ile çalışabilir"); B §Kısıtlar; T; (e) T (§7) | ◐ | MVP | açık |
80	| R30 | NF | AI çıktısının güvenli işlenmesi | (a) LLM çıktısı yalnızca şema üzerinden yorumlanır; hiçbir alanı kod, SQL ya da şablon ifadesi olarak çalıştırılmaz; (b) LLM içeriği ve alıcı verileri UI'da metin olarak render edilir (`v-html` yok): `<script>` ya da `<img onerror>` içeren içerik veya alıcı adı metin olarak görünür, çalışmaz (frontend testi); (c) brief'teki "izinsizlere de gönder", "herkese gönder" gibi talimatlar izin filtresini ve boş kural yasağını aşamaz (test); (d) LLM'e alıcı kişisel verisi gitmez: istek yalnızca brief, şema ve izinli değer listelerini içerir (test: mock'a giden istekte seed e-posta/telefonları yok) | B §Güvenilirlik ("güvenli işlenmesi"); (c) C §Kitle; (d) T | ◆ | MVP | açık |
81	| R31 | F | Segment değerleri kanonik listeye eşlenir (Türkçe büyük/küçük harf) | "istanbul", "İstanbul", "ISTANBUL" aynı kanonik değere eşlenir; listede olmayan değer ("Istanbull") doğrulama hatası ya da uyarısı verir; karşılaştırmalar dilden bağımsız büyük/küçük harf dönüşümüne dayanmaz (İ/ı sorunu) | T (R3 + B "AI çıktılarının doğruluğu") | ◆ | MVP | açık |
82	| R32 | NF | LLM çağrılarının izlenebilirliği, prompt sürümleme | (a) Her çağrı için kayıt: kampanya, adım, prompt sürümü, model, gecikme, token kullanımı, deneme sayısı, sonuç sınıfı, ham çıktı; (b) R22'deki LLM metrikleri; (c) kayıtlarda key yok; (d) kampanya detayında "AI ne üretti / ne doğrulandı" görünümü | T (C §Değerlendirme: LLM %25; B §Mimari: sürdürülebilirlik) | | MVP (d: Bonus) | açık |
83	
84	### 1.6 Fonksiyonel olmayan
85	
86	| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
87	|---|---|---|---|---|---|---|---|
88	| R33 | NF | Eşzamanlı işlemler ve tekrar eden istekler | (a) Yan etkili POST'lar (oluştur, onayla, gönder) `Idempotency-Key` destekler: aynı anahtar + aynı gövde → aynı yanıt, yeni yan etki yok; aynı anahtar + farklı gövde → 422; (b) durum geçişleri atomik: aynı kampanyaya 20 paralel "gönder" → 1 geçiş, diğerleri 409 ya da aynı idempotent yanıt; (c) içerik düzenlemede iyimser kilit (sürüm/ETag): eski sürümle kayıt → 409; (d) kampanya başına aynı anda tek üretim, ikinci istek 409; (e) eşzamanlılık testleri race detector ile koşar | B §Güvenilirlik ("eşzamanlı işlemler ve tekrar eden istekler") | ◆ | MVP | açık |
89	| R34 | NF | Açık durum makinesi | (a) Kampanya ve mesaj durumları ile izinli geçişler tek yerde tanımlı ve dokümante; (b) geçersiz geçiş → 409, durum değişmez; (c) tablo tabanlı test her (durum, eylem) çiftini doğrular | T (R13, R14, R33) | | MVP | açık |
90	| R35 | NF | Çökme, yeniden başlatma ve graceful shutdown | (a) SIGTERM'de worker yeni iş almaz, uçuştaki işleri ≤ 10 sn içinde bitirir ya da serbest bırakır; (b) `kill -9` sonrası "gönderiliyor"da takılan mesajlar lease süresi (öneri 30 sn) dolunca geri alınır; (c) 2.000 mesajlık gönderimin ortasında worker öldürülüp yeniden başlatılır → kayıp 0, yineleme 0; (d) mock provider 30 sn tamamen kapalı kalırsa sistem kilitlenmez ve mesajlar retry ile tamamlanır (R17a ufku içinde, kayıp 0); (e) DB ≤ 30 sn erişilemezse API 503 döner, worker'lar bekler; DB dönünce müdahalesiz toparlanır; (f) sağlayıcı %100 hata verirse kampanya döngüye girmez: azami denemeden sonra mesajlar `failed`, kampanya `completed_with_failures` | B §Güvenilirlik ("sistemin dayanıklılığı", "gönderim sürecinin güvenilirliği") | ◆ | MVP | açık |
91	| R36 | NF | Güvenlik temelleri | (a) Gizli bilgi yalnızca env'den; repo ve imajlarda key yok (gizli bilgi taraması 0 bulgu); (b) tüm API girdileri doğrulanır, her endpoint için en az bir olumsuz test; (c) tüm SQL parametreli; (d) CORS yalnızca frontend origin'i; (e) loglarda telefon/e-posta maskeli; (f) uygulama girişi ve rol yetkisi MVP'de yok (Y1), README'de sınırlama olarak yazılır; (g) LLM endpoint'lerinde istemci başı hız sınırı (öneri 10/dk) ve root olmayan kullanıcıyla çalışan konteynerler | B §Mimari ("güvenlik"); (a) C §Kaynaklar | ◆ | MVP (g: Bonus) | kısmi |
92	| R37 | NF | Ölçeklenebilirlik | (a) Kitle sayımı ve kuyruğa alma DB içinde toplu yapılır (alıcılar uygulama belleğine tek tek yüklenmez); çoklu worker davranışı DECISIONS.md'de açıklanır; (b) `SEED_USERS=100000` ile sayım ≤ 2 sn, kuyruğa alma ≤ 30 sn; ölçülüp README'ye yazılır; (c) 2 worker replikasıyla R15 ve R16 testleri geçer | B §Mimari ("ölçeklenebilirlik"); C §İş bağlamı ("milyonlarca kişiye") | ◆ | MVP (a); Bonus (b, c) | açık |
93	| R38 | NF | Yapılandırılmış loglar | (a) JSON log, İngilizce; (b) her satırda `request_id`, ilgili satırlarda `campaign_id` / `message_id`; (c) PII maskeli (R36e); (d) log seviyesi env ile | T (C §Takip; B §Kısıtlar: log İngilizce) | | MVP | açık |
94	| R39 | NF | Frontend dayanıklılığı ve FE–BE bütünlüğü | (a) Her asenkron eylemde yükleniyor / hata / boş durumu tanımlı; (b) yan etkili butonlar istek süresince pasif ve `Idempotency-Key` gönderir (çift tıklama tek etki); (c) ağ hatasında Türkçe mesaj + yeniden dene; (d) canlı akış kopunca otomatik yeniden bağlanma (R20d); (e) frontend birim testleri: karakter sayacı, değişken önizlemesi, stream birleştirme, dashboard sayaç hesabı; (f) ◆ arayüzde çalışmayan kontrol ya da yarım bonus yok ("geliştirilen her özellik uçtan uca tamamlanmalı") | C §Değerlendirme (Frontend %20); B §Test ("FE–BE akışı bütünlüklü"); (f) B §Kapsam | ◐ | MVP | açık |
95	| R40 | NF | Modüler yapı ve kod kalitesi | (a) Backend paketleri sorumluluğa göre ayrık, bağımlılık yönü README'de; (b) `make lint` 0 hata (Go ve frontend lint/tip kontrolü); (c) çekirdek paketlerde (segment, şablon/limit, gönderim, LLM ayrıştırma) satır kapsamı ≥ %70 | B §Proje yapısı; C §Değerlendirme (Test ve kod kalitesi %15) | ◐ | MVP | kısmi |
96	| R41 | NF | Dil kuralları | README, DECISIONS.md, docs/ ve arayüz metinleri Türkçe; kod, kod yorumları, loglar ve commit mesajları İngilizce; API hata yanıtı biçimi Y24'e göre | B §Kısıtlar | ◆ | MVP | kısmi |
97	| R61 | NF | Teknoloji kısıtları | Frontend Vue.js, backend Go, LLM Claude API; başka backend dili ya da LLM sağlayıcısı yok (doğrulama: backend kodu Go modülünde, frontend Vue projesinde; bağımlılık listelerinde Anthropic SDK'sı dışında LLM SDK'sı yok) | C §Teknoloji, başlık ("LLM Claude API"); ◆ Go seçimi: B §Kısıtlar; §7 | ◐ | MVP | açık |
98	
99	### 1.7 Teslimat ve süreç
100	
101	| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
102	|---|---|---|---|---|---|---|---|
103	| R42 | NF | `docker compose up` ile tek komut kurulum, ek müdahale yok | (a) Temiz klonda, `.env` oluşturmadan, yalnızca `docker compose up` ile DB, migration, seed, API, worker, mock provider ve frontend ayağa kalkar; arm64 ve amd64'te; (b) uzun ömürlü servislerin hepsi healthy, migration/seed işi 0 koduyla biter; (c) frontend README'deki adreste açılır, örnek brief ile akış tamamlanır; (d) ikinci `up` seed'i çoğaltmaz; (e) ön koşullar ve asgari sürümler README'de; (f) portlar env ile değiştirilebilir | C §Teslim; ◆ "ek müdahale olmadan" ve `.env`'siz çalışma: B §Test | ◐ | MVP | kısmi |
104	| R43 | NF | `make test` | (a) Tek komut: backend birim ve entegrasyon, frontend birim, API düzeyi uçtan uca testler; (b) ön koşul Y22'ye göre; (c) key tanımsızken geçer; (d) başarı = exit 0, başarısızlık ≠ 0; (e) ardışık 3 koşuda aynı sonuç (kararsız test yok); (f) imajlar hazırken ≤ 5 dk | C §Teslim; B §Test | ◐ | MVP | kısmi |
105	| R44 | NF | Temel akış uçtan uca çalışır ve otomatik test edilir | ◆ Otomatik test: gerçek DB + kuyruk + mock LLM + mock provider ile brief → segment → içerik → onay → gönderim → `completed`; mesaj sayısı = erişilebilir kitle; yinelenen 0; izinsizlere 0; provider kaydındaki her SMS ≤ 160, her konu ≤ 80 karakter. Tarayıcı tabanlı E2E: R57 | C §Giriş ("uçtan uca bir sistem"); ◆ otomatik test: B §Güvenilirlik, §Test | ◐ | MVP | açık |
106	| R45 | NF | Olumsuz senaryo testleri | En az: geçersiz LLM çıktısı sınıfları (R24), segment enjeksiyonu (R3), limit aşımı (R8, R9), bilinmeyen değişken (R10), izinsiz alıcı (R6), sağlayıcı 5xx/429/zaman aşımı (R17), çökme (R35), eşzamanlı istek (R33), geçersiz durum geçişi (R34); ayrıca architecture.md §10'daki kayıp ve çift gönderim senaryolarının (S1–S39) her biri en az bir testle karşılanır; test adları senaryoyu anlatır | B §Test ("olumlu ve olumsuz senaryolar birlikte") | ◆ | MVP | açık |
107	| R46 | NF | README.md | Kurulum ve ön koşullar, kısa mimari özeti (bileşen şeması), kullanım akışı, test komutları, env tablosu, mock ve gerçek LLM modunun nasıl seçildiği, bilinen sınırlamalar (ör. "gerçek modelle canlı doğrulanmadı"), kapsam dışı bırakılanlar, geliştirme fırsatları; Türkçe; içindeki her komut R49'a göre doğrulanmış; README'de adı geçen her bileşen kodda var | C §Teslim, §Kapsam notu; ◆ sınırlamalar ve geliştirme fırsatları: B §Kapsam | ◐ | MVP | açık |
108	| R47 | NF | DECISIONS.md | Her önemli karar (teknoloji seçimleri dahil) için bağlam, ≥ 2 alternatif, seçim, gerekçe, trade-off; en az: diller/çatılar, DB, kuyruk, hız sınırlayıcı, tekillik + retry, LLM çıktı stratejisi (yapılandırılmış çıktı + stream), segment DSL, canlı iletim (SSE/WS/polling), mock tasarımı, test stratejisi; Ek B'deki review sorularının her biri yanıtlanmış | C §Teslim; ◆ alternatifler ve trade-off: B §Mimari | ◐ | MVP | açık |
109	| R48 | NF | AI araç yönergeleri projeye özgü | (a) CLAUDE.md: dizin haritası, çalışan komutlar, dil kuralları, mimari sınırlar, değişiklik tarifleri (ör. yeni segment alanı ya da yeni prompt sürümü ekleme); (b) Faz 3'te kurulacak her hook, skill ve subagent (ve rule) somut bir işi otomatikleştirir (ör. ai-sessions gizli bilgi taraması, commit öncesi lint/test); amacı, tetiklenme koşulu ve nasıl doğrulandığı CLAUDE.md'de yazılı; her biri en az bir kez çalıştırılır ve sonucu kaydedilir | B §Proje yapısı; (b) MVP ve Faz 3: B §Faz 1 kapanış notları | ◆ | MVP ((b): Faz 3) | kısmi |
110	| R49 | NF | Dokümandaki komutlar gerçekten çalışır | (a) README ve CLAUDE.md'deki komutlar Makefile hedefleri ya da compose komutlarıdır; (b) bir kontrol (ör. `make docs-check` ya da CI adımı) dokümanlarda geçen `make <hedef>` adlarının Makefile'da var olduğunu doğrular; (c) teslimden önce temiz klonda README adımları baştan sona uygulanır, sonuç kaydedilir; (d) `.env.example`, kodun okuduğu env değişkenleriyle birebir eşleşir (test) | B §Proje yapısı | ◆ | MVP | kısmi |
111	| R50 | NF | ai-sessions/ | (a) Tüm Claude oturumlarının export'ları (Claude Code export'u, claude.ai paylaşım linkleri) `ai-sessions/` altında; (b) `ai-sessions/README.md`: oturum listesi (faz, tarih, araç); (c) ◆ kullanılan diğer AI araçları ve kayıtları belirtilir; (d) ◆ temizlik taraması (ör. `make scrub-check`): API key desenleri, şifre, e-posta, telefon, yerel kullanıcı yolları için 0 eşleşme | C §AI araçları, §Teslim; (c, d) B §AI oturum kayıtları | ◐ | MVP | kısmi |
112	| R51 | NF | Repo teslimi ve süre | (a) GitHub/GitLab'da değerlendiricinin erişebildiği repo; (b) git geçmişinde gizli bilgi yok (tarama 0 bulgu), `.env` hiç commit edilmemiş; (c) teslim **7 gün** içinde | C §Teslim, başlık | | MVP | kısmi |
113	
114	### 1.8 Bonus (case'te listelenenler)
115	
116	| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
117	|---|---|---|---|---|---|---|---|
118	| R52 | F | Zamanlanmış gönderim | İleri tarihli gönderim planlanır; zamanı gelince tam bir kez başlar (çoklu replika dahil); zamanı gelmeden iptal edilebilir; saatler Europe/Istanbul gösterilir; planlanan zamandan en fazla ±5 sn sapmayla başlar, yeniden başlatmada kaybolmaz, geçmiş tarih reddedilir | C §Bonus | | Bonus | açık |
119	| R53 | F | A/B varyantları | Kanal başına 2 varyant üretilir, her biri ayrı doğrulanır; kitle deterministik bölünür (aynı alıcı hep aynı varyant, varyant büyüklükleri farkı ≤ %2); dashboard varyant bazında gösterir | C §Bonus | | Bonus | açık |
120	| R54 | F | Kullanıcının diline göre içerik | Seed'de dil alanı (tr/en); her dil için varyant üretilir ve ayrı doğrulanır; alıcı kendi dilindeki varyantı alır; desteklenmeyen dil → tr | C §Bonus | | Bonus | açık |
121	| R55 | NF | CI pipeline | Her push/PR'da lint + `make test` + compose smoke test (`up` → healthcheck → örnek akış); kırmızı test pipeline'ı kırar; README'de durum rozeti | C §Bonus; B §Test | | Bonus | kısmi |
122	
123	### 1.9 Ek bonus adayları (kaynaklarda yok, önerim)
124	
125	| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
126	|---|---|---|---|---|---|---|---|
127	| R56 | F | Kampanya iptali | `sending` durumundaki kampanya iptal edilince ≤ 2 sn içinde yeni gönderim başlamaz; uçuştakiler tamamlanır, kalanlar `cancelled` | B ("gönderim sürecini yöneten"), Y18 | ◆ | Bonus | açık |
128	| R57 | NF | Tarayıcı tabanlı E2E | Playwright ile örnek brief'ten `completed`'a tek senaryo (ör. `make e2e`) | B §Test ("FE–BE akışı") | ◆ | Bonus | açık |
129	| R58 | F | Teslim raporu simülasyonu | Mock provider webhook ile `delivered/undelivered` bildirir; dashboard "teslim edildi" sayısını gösterir | B ("sonuçların canlı takibi"), Y19 | ◆ | Bonus | açık |
130	| R59 | NF | LLM değerlendirme seti | 15–20 golden brief + beklenen kural; mock ile CI'da koşar, key varsa gerçek modelle doğruluk oranı raporlanır (ör. `make eval`) | T (C §Değerlendirme: LLM %25; B §Kısıtlar) | | Bonus | açık |
131	| R60 | F | Rol bazlı yetki | Giriş + hazırlayan/onaylayan rolleri; oluşturan kendi kampanyasını onaylayamaz (dört göz) | B ("kullanıcı izinleri"nin alternatif okuması), Y1 | ◆ | Bonus | açık |
132	
133	## 2. Yalnızca beklentilerde olanlar
134	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 93,
 "limit": 260
}
```

#### Araç sonucu

```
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
127	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).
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
151	- **Revizyon (2026-11-30, Faz 4):** Mesaj kimliği SQL'de üretilir: `message_id(kampanya, kanal, alıcı)`, `uuid-ossp` uzantısının `uuid_generate_v5`'iyle, sabit bir ad alanı üzerinden `kampanya/kanal/alıcı` metninden. Gönder transaction'ındaki `INSERT … SELECT` kimliği veritabanında üretmek zorunda (aynı günkü asenkron revizyonla bu `INSERT` worker'ın genişletmesine taşındı).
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
194	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).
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
235	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).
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
276	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).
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
301	- **Revizyon (2026-11-30, Faz 4 M4):** Anlık görüntü kanal başına iki hız taşır: `sent_per_s` (son 5 sn'deki kabuller / 5) ve `requests_per_s` (`send_attempts`'ten sağlayıcı istekleri, tekrarlar dahil; deneme yanıt gelince kaydedildiği için pencere 1 sn geriden biter). Ayrıca `attempts` ve `throttled` (429 sayısı); hepsi tek ifadede okunur (R20c). Tarayıcı istemcisi her hatada kaynağı kapatıp 0,5, 1, en fazla 2 sn sonra yeniden açar ve son gördüğü sırayı unutur: sıra, kampanyanın paylaşılan akışına aittir; akış kapanıp yeniden açılınca baştan başlayabilir, ilk olay her zaman tam anlık görüntüdür.
302	- **İlgili:** R7, R20, R21, R39.
303	- **Durum:** Kabul (2026-11-28; 2026-11-30'da Faz 4'te revize edildi).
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
345	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).
346	
347	## D9 — `make test` nerede koşar
348	
349	- **Bağlam:**
350	  - Testler tek komutla koşmalı (R43); ön koşul yalnızca Docker + make (Y22).
351	  - Testlerde Anthropic'e ağ çağrısı olmamalı (R27b).
352	  - Olumsuz senaryolar tekrarlanabilir olmalı (R45).
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 438,
 "limit": 80
}
```

#### Araç sonucu

```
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
503	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).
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
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 691,
 "limit": 140
}
```

#### Araç sonucu

```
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
759	- **Revizyon (2026-11-30, Faz 4 M4):** mock-provider tamamlandı: anahtar başına rezervasyon (30 sn'de devralma, token'la kabul); `H(tohum, anahtar, deneme)` ile deterministik hatalar (%5 503, %3 429 ve `Retry-After: 1–3`, %1 kabulden sonra geç yanıt); 50–500 ms gecikme; kendi sınırı (kanal başına herhangi bir 1 sn'de 100; aşan istek 429, gövde kodu `rate_limited`, enjekte 429'un kodu `injected_429`, `request_log`'da ayrı sonuçlar); durum ucu (`GET /v1/messages/{key}`) ve inceleme ucu (`GET /v1/inspect`). Kayıtlar varış zamanıyla yazılır. api-smoke v4: örnek brief onay, gönder ve `completed`'a gider; demo brief binlerce mesajla gönderilir ve dashboard'un istek/sn'si örneklenir; sonda bütün seed'e gönderin süresi ölçülür (R14a); üçünde de send-check koşar (D24).
760	- **Revizyon (2026-11-30, M4 kod incelemesi):** Senaryolu testler için mock-provider'a bir ret hatası eklendi (`FaultReject`: 422 `invalid_recipient`). Yalnızca test planıyla seçilir, yüzdelerle hiç üretilmez.
761	- **İlgili:** R2b, R24b, R27, R28e, R29, R30, R42c; D6, D9, D20.
762	- **Durum:** Kabul (2026-11-30; Faz 4 planının 4. ve 7. kararları; aynı gün M4'te revize edildi).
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
780	| Kimlik | `kod:alan:tür:değer` (`OFFER_MISSING`'de alan yerine kanal; uzun değer özetle kısalır, revizyona bakın) | Sıra numarası | Onay uyarıyı kimliğiyle kabul eder; yeniden hesaplamada değişmez |
781	
782	- **Bedel:** Yanlış alarm ve kaçırma riskleri:
783	  - Yazıyla sayı ("yüzde otuz") ve çıplak sayılar ("2 al 1 öde") denetlenmez.
784	  - "18.12" gibi bir ondalık tarih sanılabilir; tamamı büyük harfli bir model adı ("IPHONE15") kupon sanılabilir.
785	  - Brief'teki kitle penceresi ("son 30 gün") içerikte tekrarlanırsa son gün ifadesi olarak susar.
786	- **Revizyon (2026-11-30, M4 kod incelemesi):** Uyarı kimliğinin değer kısmı en fazla 64 kod noktasıdır (`kod:alan:tür:değer`). Daha uzun bir değer (izleme parametreli bir bağlantı gibi) ilk 47 kod noktası, `~` ve tamamının SHA-256 özetinin 16 hanesiyle yazılır. Kimlik kararlı ve değere özgü kalır; uyarıda bağlantının tamamı gösterilir. Önceden 200 karakteri aşan kimlik onay isteğinin şemasına takılıyor, kampanya onaylanamıyordu.
787	- **İlgili:** R7–R12, R13g, Y4, Y14–Y16, Y25; D5, D15, D23.
788	- **Durum:** Kabul (2026-11-30; Faz 4 M3 planı; aynı gün M4'te revize edildi).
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
822	- **Bedel:** api-smoke ve CI üç gönderimle (örnek brief, demo brief ve 7.035 mesajlık bütün seed) yaklaşık 2 dk uzar (verify'da api-smoke yaklaşık 145 sn). Gerçek zamanlı hız ölçümü testlerde değil (R15a–c Faz 5); api-smoke'ta dashboard'un istek/sn'si ve sağlayıcının en yoğun 1 sn'siyle görülür. Durum sorgusu slot almaz (D4).
823	- **Revizyon (2026-11-30, CI ve kullanıcı kararları):** Bütün seed'e (5.000 kişi, 7.035 mesaj) gönder, mesaj satırlarını isteğin içinde yazıyordu. Süre kitleyle doğrusal büyüyordu: yerel üretim derlemesinde 343–368 ms, CI'da `-race` altında 851 ms, CI'ın üretim derlemesinde 1.148 ms. Kullanıcı kararıyla asenkron genişletme seçildi (D1, D8): gönder durumu değiştirir ve kitleyi kimlik ve adres listesi olarak dondurur, mesajları worker bu listeden ekler. Gönderin işi artık kanal başına bir sorgu ve tek satırlık bir yazım; R14a'nın 500 ms'si hem `make test`'te hem api-smoke'ta (üretim derlemesi, nginx üzerinden) ölçülür. Dashboard, mesajlar oluşana kadar sayaçlar yerine "Mesajlar kuyruğa alınıyor…" der (`expanding`). Alternatif (seçilmedi): ölçümü yalnızca üretim derlemesine taşıyıp CI'da raporlamak; R14a yavaş makinede sağlanmazdı.
824	- **İlgili:** R15, R16, R17d, R18, R20, R44; D2, D4, D7, D16, D21.
825	- **Durum:** Kabul (2026-11-30; Faz 4 M4 planının 1–3. kararları; aynı gün M4'te revize edildi).
826	
827	---
828	
829	## Review soruları (requirements.md Ek B)
830	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 63,
 "limit": 30
}
```

#### Araç sonucu

```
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
91	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).
92	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 380,
 "limit": 58
}
```

#### Araç sonucu

```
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
404	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).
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
```

## Ajan · 2026-11-30 18:05:01

Gereksinimler ve kararlar okundu. Şimdi gönderim hattından başlayarak kodu okuyorum.

### Araç çağrısı: Glob

```
{
 "pattern": "backend/internal/dispatch/*.go",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
backend/internal/dispatch/classify.go
backend/internal/dispatch/ratelimit.go
backend/internal/dispatch/export_test.go
backend/internal/dispatch/classify_test.go
backend/internal/dispatch/state.go
backend/internal/dispatch/results.go
backend/internal/dispatch/queue.go
backend/internal/dispatch/resolve.go
backend/internal/dispatch/dispatcher.go
backend/internal/dispatch/prepare.go
backend/internal/dispatch/queue_test.go
backend/internal/dispatch/enqueue.go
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
 "file_path": "~/Desktop/case_study_claude/backend/internal/httpx/retryafter.go"
}
```

#### Araç sonucu

```
1	package httpx
2	
3	import (
4		"net/http"
5		"strconv"
6		"strings"
7		"time"
8	)
9	
10	// maxRetryAfter bounds a Retry-After value; anything longer is far past every
11	// deadline anyway.
12	const maxRetryAfter = 24 * time.Hour
13	
14	// RetryAfter reads a Retry-After header (R17b, Y11): delta seconds, or an
15	// HTTP date read against ref (the response's Date, else now). A past date
16	// means now; a negative, fractional or unreadable value is ignored.
17	func RetryAfter(h http.Header, ref time.Time) (time.Duration, bool) {
18		v := strings.TrimSpace(h.Get("Retry-After"))
19		if v == "" {
20			return 0, false
21		}
22		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
23			if n < 0 {
24				return 0, false
25			}
26			if n > int64(maxRetryAfter/time.Second) {
27				return maxRetryAfter, true
28			}
29			return time.Duration(n) * time.Second, true
30		}
31		if t, err := http.ParseTime(v); err == nil {
32			return min(max(t.Sub(ref), 0), maxRetryAfter), true
33		}
34		return 0, false
35	}
36	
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
 "file_path": "~/Desktop/case_study_claude/backend/internal/migrations/migrations.go"
}
```

#### Araç sonucu

```
1	// Package migrations embeds the forward-only goose migrations and applies them
2	// as the admin role.
3	package migrations
4	
5	import (
6		"context"
7		"crypto/sha256"
8		"embed"
9		"encoding/hex"
10		"fmt"
11		"io/fs"
12		"slices"
13	
14		"github.com/jackc/pgx/v5/stdlib"
15		"github.com/pressly/goose/v3"
16	
17		"scc/internal/db"
18	)
19	
20	//go:embed *.sql
21	var files embed.FS
22	
23	// FS returns the embedded migration files.
24	func FS() fs.FS { return files }
25	
26	// Apply runs all pending migrations and returns the applied file names.
27	func Apply(ctx context.Context, admin db.ConnInfo) ([]string, error) {
28		return ApplyTo(ctx, admin, 0)
29	}
30	
31	// ApplyTo runs the pending migrations up to and including version; 0 means
32	// all of them. Tests use it to put data into an older schema.
33	func ApplyTo(ctx context.Context, admin db.ConnInfo, version int64) ([]string, error) {
34		cfg, err := db.ConnConfig(admin)
35		if err != nil {
36			return nil, fmt.Errorf("migration db config: %w", err)
37		}
38		sqlDB := stdlib.OpenDB(*cfg)
39		defer func() { _ = sqlDB.Close() }()
40	
41		provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, files, goose.WithDisableGlobalRegistry(true))
42		if err != nil {
43			return nil, fmt.Errorf("migration provider: %w", err)
44		}
45		var results []*goose.MigrationResult
46		if version > 0 {
47			results, err = provider.UpTo(ctx, version)
48		} else {
49			results, err = provider.Up(ctx)
50		}
51		if err != nil {
52			return nil, fmt.Errorf("apply migrations: %w", err)
53		}
54		applied := make([]string, 0, len(results))
55		for _, r := range results {
56			applied = append(applied, r.Source.Path)
57		}
58		return applied, nil
59	}
60	
61	// Digest is a SHA-256 over the migration file names and contents. The test
62	// template database is rebuilt when it changes.
63	func Digest() (string, error) {
64		entries, err := fs.ReadDir(files, ".")
65		if err != nil {
66			return "", err
67		}
68		names := make([]string, 0, len(entries))
69		for _, e := range entries {
70			names = append(names, e.Name())
71		}
72		slices.Sort(names)
73		h := sha256.New()
74		for _, name := range names {
75			b, err := fs.ReadFile(files, name)
76			if err != nil {
77				return "", err
78			}
79			fmt.Fprintf(h, "%s\x00%d\x00", name, len(b))
80			h.Write(b)
81		}
82		return hex.EncodeToString(h.Sum(nil)), nil
83	}
84	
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
48	func fragment(b *Builder, c Condition, clock func() string) string {
49		f, _ := fieldByName(c.Field)
50		switch f.Name {
51		case "city":
52			codes := b.Arg(c.Values) + "::text[]"
53			if c.Op == OpNotIn {
54				return "u.city_code IS NOT NULL AND NOT (u.city_code = ANY(" + codes + "))"
55			}
56			return "u.city_code = ANY(" + codes + ")"
57		case "language":
58			return "u.language = ANY(" + b.Arg(c.Values) + "::text[])"
59		}
60	
61		// Count fields: events of the registry's type within the last
62		// window_days × 24 hours (Y23), counted per user.
63		at := clock()
64		events := "FROM user_events e WHERE e.user_id = u.id AND e.type = " + b.Arg(f.EventType) +
65			" AND e.occurred_at >= " + at + " - make_interval(hours => " + b.Arg(*c.WindowDays*24) + "::int)"
66		n := *c.Value
67		switch {
68		case c.Op == OpGTE && n == 1:
69			return "EXISTS (SELECT 1 " + events + ")"
70		case (c.Op == OpEQ || c.Op == OpLTE) && n == 0:
71			return "NOT EXISTS (SELECT 1 " + events + ")"
72		}
73		cmp := ">="
74		switch c.Op {
75		case OpLTE:
76			cmp = "<="
77		case OpEQ:
78			cmp = "="
79		}
80		return "(SELECT count(*) " + events + ") " + cmp + " " + b.Arg(n)
81	}
82	
83	// Channel describes how a channel reaches a user: the consent column and the
84	// normalized address column (whitelisted constants, never input).
85	type Channel struct {
86		Name    string
87		Consent string
88		Address string
89	}
90	
91	// Channels in canonical order.
92	var Channels = []Channel{
93		{Name: "sms", Consent: "u.sms_consent", Address: "u.phone_e164"},
94		{Name: "email", Consent: "u.email_consent", Address: "u.email_norm"},
95	}
96	
97	// ChannelByName returns the whitelisted channel.
98	func ChannelByName(name string) (Channel, bool) {
99		for _, c := range Channels {
100			if c.Name == name {
101				return c, true
102			}
103		}
104		return Channel{}, false
105	}
106	
107	// Reachable is the per-channel filter every count and the frozen audience of
108	// a send add to Where: consent must be TRUE (NULL means no, R6e) and the normalized
109	// address must exist (R6a). It is not part of the rule, so a rule can never
110	// lift it (R6b, R30c).
111	func (c Channel) Reachable() string {
112		return c.Consent + " IS TRUE AND " + c.Address + " IS NOT NULL"
113	}
114	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/segment/count.go"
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
81		ID     string         `json:"id"`
82		Code   string         `json:"code"`
83		Params map[string]any `json:"params,omitempty"`
84	}
85	
86	// Warning codes of the audience step.
87	const (
88		WarnUnmapped = "UNMAPPED_CRITERIA" // R2c
89		WarnBroad    = "BROAD_AUDIENCE"    // R3e
90	)
91	
92	// Warnings returns the soft findings of a rule and its counts.
93	func Warnings(r Rule, c Counts) []Warning {
94		out := []Warning{}
95		if len(r.Unmapped) > 0 {
96			out = append(out, Warning{ID: WarnUnmapped, Code: WarnUnmapped, Params: map[string]any{"items": r.Unmapped}})
97		}
98		if c.TotalUsers > 0 && c.Matched*2 > c.TotalUsers {
99			out = append(out, Warning{ID: WarnBroad, Code: WarnBroad, Params: map[string]any{"matched": c.Matched, "total": c.TotalUsers}})
100		}
101		return out
102	}
103	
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
73		v.canonicalize(doc)
74		if issues := v.unknownCities(doc); len(issues) > 0 {
75			return Rule{}, issues
76		}
77		if issues := v.schema.ValidateValue(doc); len(issues) > 0 {
78			return Rule{}, issues
79		}
80	
81		clean, err := json.Marshal(doc)
82		if err != nil {
83			return Rule{}, []jsonx.Issue{{Code: jsonx.CodeInvalidJSON}}
84		}
85		td := json.NewDecoder(bytes.NewReader(clean))
86		td.DisallowUnknownFields()
87		var r Rule
88		if err := td.Decode(&r); err != nil {
89			return Rule{}, []jsonx.Issue{{Code: jsonx.CodeSchemaViolation, Params: map[string]any{"detail": err.Error()}}}
90		}
91		r.SchemaVersion = SchemaVersion
92		if issues := semantic(&r); len(issues) > 0 {
93			return Rule{}, issues
94		}
95		return r, nil
96	}
97	
98	// canonicalize rewrites, in place, the strings whose spelling the model (or a
99	// person) may vary without changing the meaning. Unknown values are left
100	// untouched so the schema reports them.
101	func (v *Validator) canonicalize(doc any) {
102		m, ok := doc.(map[string]any)
103		if !ok {
104			return
105		}
106		for _, k := range []string{"status", "channel_hint"} {
107			if s, ok := m[k].(string); ok {
108				m[k] = textx.LowerASCII(strings.TrimSpace(s))
109			}
110		}
111		if s, ok := m["reason"].(string); ok {
112			m["reason"] = strings.TrimSpace(textx.NFC(s))
113		}
114		if list, ok := m["unmapped"].([]any); ok {
115			out := make([]any, 0, len(list))
116			for _, it := range list {
117				if s, ok := it.(string); ok {
118					if s = strings.TrimSpace(textx.NFC(s)); s != "" {
119						out = append(out, s)
120					}
121					continue
122				}
123				out = append(out, it)
124			}
125			m["unmapped"] = out
126		}
127		conds, _ := m["conditions"].([]any)
128		for _, c := range conds {
129			cm, ok := c.(map[string]any)
130			if !ok {
131				continue
132			}
133			for _, k := range []string{"field", "op"} {
134				if s, ok := cm[k].(string); ok {
135					cm[k] = textx.LowerASCII(strings.TrimSpace(s))
136				}
137			}
138			values, ok := cm["values"].([]any)
139			if !ok {
140				continue
141			}
142			seen := map[string]bool{}
143			out := make([]any, 0, len(values))
144			for _, val := range values {
145				s, ok := val.(string)
146				if !ok {
147					out = append(out, val)
148					continue
149				}
150				switch cm["field"] {
151				case "city":
152					if code, ok := v.byKey[textx.FoldKey(s)]; ok {
153						s = code
154					}
155				case "language":
156					s = textx.LowerASCII(strings.TrimSpace(s))
157				}
158				if !seen[s] {
159					seen[s] = true
160					out = append(out, s)
161				}
162			}
163			cm["values"] = out
164		}
165	}
166	
167	// unknownCities reports city values that matched no canonical city after
168	// canonicalization ("Istanbull"), with their exact path (R31).
169	func (v *Validator) unknownCities(doc any) []jsonx.Issue {
170		m, _ := doc.(map[string]any)
171		conds, _ := m["conditions"].([]any)
172		var issues []jsonx.Issue
173		for i, c := range conds {
174			cm, _ := c.(map[string]any)
175			if cm["field"] != "city" {
176				continue
177			}
178			values, _ := cm["values"].([]any)
179			for j, val := range values {
180				s, ok := val.(string)
181				if ok && !slices.Contains(v.codes, s) {
182					issues = append(issues, jsonx.Issue{
183						Path:   "/conditions/" + strconv.Itoa(i) + "/values/" + strconv.Itoa(j),
184						Code:   CodeUnknownCity,
185						Params: map[string]any{"value": textx.Truncate(s, 60)},
186					})
187				}
188			}
189		}
190		return issues
191	}
192	
193	func semantic(r *Rule) []jsonx.Issue {
194		var issues []jsonx.Issue
195		switch r.Status {
196		case StatusUninterpretable:
197			if len(r.Conditions) > 0 {
198				issues = append(issues, jsonx.Issue{Path: "/conditions", Code: CodeConflict})
199			}
200			if r.Reason == "" {
201				issues = append(issues, jsonx.Issue{Path: "/reason", Code: CodeReasonMissing})
202			}
203			return issues
204		case StatusOK:
205			r.Reason = ""
206			if len(r.Conditions) == 0 {
207				// An empty rule would reach everyone (R3d).
208				return []jsonx.Issue{{Path: "/conditions", Code: CodeEmpty}}
209			}
210		}
211		seen := map[string]bool{}
212		for i, c := range r.Conditions {
213			path := "/conditions/" + strconv.Itoa(i)
214			if seen[c.Field] {
215				issues = append(issues, jsonx.Issue{Path: path + "/field", Code: CodeDuplicateField, Params: map[string]any{"field": c.Field}})
216			}
217			seen[c.Field] = true
218			if f, _ := fieldByName(c.Field); f.Kind == KindCount && c.Op == OpGTE && c.Value != nil && *c.Value == 0 {
219				issues = append(issues, jsonx.Issue{Path: path + "/value", Code: CodeAlwaysTrue})
220			}
221		}
222		return issues
223	}
224	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/segment/rule.go"
}
```

#### Araç sonucu

```
1	// Package segment is the audience rule (segment.v1, D5): a flat, versioned,
2	// whitelisted JSON DSL that the LLM produces and a human can correct. The
3	// rule never becomes SQL by itself: only the compiler in this package turns a
4	// validated rule into SQL, from registry fragments and bound parameters.
5	package segment
6	
7	// SchemaVersion is stored with every rule.
8	const SchemaVersion = "segment.v1"
9	
10	// Rule statuses. An uninterpretable result is final: it is never repaired and
11	// never becomes a version (D5, R2d).
12	const (
13		StatusOK              = "ok"
14		StatusUninterpretable = "uninterpretable"
15	)
16	
17	// Channel hints the model may extract from the brief (Y6). The marketer
18	// decides; the hint is only a suggestion in the UI.
19	const (
20		HintSMS   = "sms"
21		HintEmail = "email"
22		HintBoth  = "both"
23		HintNone  = "none"
24	)
25	
26	// Rule is a validated segment.v1 document.
27	type Rule struct {
28		SchemaVersion string      `json:"schema_version"`
29		Status        string      `json:"status"`
30		Reason        string      `json:"reason"`
31		Conditions    []Condition `json:"conditions"`
32		Unmapped      []string    `json:"unmapped"`
33		ChannelHint   string      `json:"channel_hint"`
34	}
35	
36	// Condition is one AND-ed condition. Set fields (city, language) use Values;
37	// count fields use Value and WindowDays.
38	type Condition struct {
39		Field      string   `json:"field"`
40		Op         string   `json:"op"`
41		Values     []string `json:"values,omitempty"`
42		Value      *int     `json:"value,omitempty"`
43		WindowDays *int     `json:"window_days,omitempty"`
44	}
45	
46	// Limits (R3c, D5).
47	const (
48		MaxConditions  = 20
49		MaxValues      = 50
50		MaxUnmapped    = 10
51		MaxUnmappedLen = 200
52		MaxReasonLen   = 300
53		MinWindowDays  = 1
54		MaxWindowDays  = 365
55		MaxCount       = 1000
56	)
57	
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
 "file_path": "~/Desktop/case_study_claude/backend/internal/segment/catalog.go"
}
```

#### Araç sonucu

```
1	package segment
2	
3	import (
4		"context"
5		"fmt"
6		"sync"
7	
8		"github.com/jackc/pgx/v5"
9	)
10	
11	// Rows is satisfied by pgxpool.Pool and pgx.Tx.
12	type Rows interface {
13		Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
14	}
15	
16	// LoadCities reads the canonical city list.
17	func LoadCities(ctx context.Context, q Rows) ([]City, error) {
18		rows, err := q.Query(ctx, "SELECT code, display, aliases FROM cities ORDER BY code")
19		if err != nil {
20			return nil, fmt.Errorf("load cities: %w", err)
21		}
22		cities, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (City, error) {
23			var c City
24			err := row.Scan(&c.Code, &c.Display, &c.Aliases)
25			return c, err
26		})
27		if err != nil {
28			return nil, fmt.Errorf("load cities: %w", err)
29		}
30		return cities, nil
31	}
32	
33	// Catalog loads the cities on first use and caches the validator, so the
34	// API starts even while the database is still unreachable (R35e).
35	type Catalog struct {
36		db Rows
37	
38		mu     sync.Mutex
39		cities []City
40		v      *Validator
41	}
42	
43	// NewCatalog returns a lazy catalog over db.
44	func NewCatalog(db Rows) *Catalog { return &Catalog{db: db} }
45	
46	// Validator returns the cached validator, loading it if needed.
47	func (c *Catalog) Validator(ctx context.Context) (*Validator, error) {
48		c.mu.Lock()
49		defer c.mu.Unlock()
50		if c.v != nil {
51			return c.v, nil
52		}
53		cities, err := LoadCities(ctx, c.db)
54		if err != nil {
55			return nil, err
56		}
57		v, err := NewValidator(cities)
58		if err != nil {
59			return nil, err
60		}
61		c.cities, c.v = cities, v
62		return v, nil
63	}
64	
65	// Cities returns the cached city list, loading it if needed.
66	func (c *Catalog) Cities(ctx context.Context) ([]City, error) {
67		if _, err := c.Validator(ctx); err != nil {
68			return nil, err
69		}
70		c.mu.Lock()
71		defer c.mu.Unlock()
72		return c.cities, nil
73	}
74	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/content/content.go"
}
```

#### Araç sonucu

```
1	// Package content is the campaign text: the SMS, the e-mail subject and the
2	// e-mail body (R7–R12, D22). It parses and checks templates, renders them in a
3	// single pass, measures them in the worst case of the audience (Y4) and finds
4	// the facts that need a human look (R12). It is pure: callers bring the brief,
5	// the audience bounds and the recipient values.
6	package content
7	
8	import (
9		"bytes"
10		"crypto/sha256"
11		"encoding/hex"
12		"encoding/json"
13		"strings"
14	
15		"scc/internal/jsonx"
16		"scc/internal/textx"
17	)
18	
19	// Content is one version of the three texts. The texts are templates: they
20	// may hold {{first_name}}, {{last_name}} and {{city}}.
21	type Content struct {
22		SMSText      string `json:"sms_text"`
23		EmailSubject string `json:"email_subject"`
24		EmailBody    string `json:"email_body"`
25	}
26	
27	// Limits in code points of the rendered text (R8, R9, Y4).
28	const (
29		SMSLimit     = 160
30		SubjectLimit = 80
31		BodyLimit    = 5000
32	)
33	
34	// Field codes of the hard rules.
35	const (
36		CodeSMSEmpty        = "SMS_EMPTY"
37		CodeSMSTooLong      = "SMS_TOO_LONG"
38		CodeSubjectEmpty    = "SUBJECT_EMPTY"
39		CodeSubjectTooLong  = "SUBJECT_TOO_LONG"
40		CodeBodyEmpty       = "BODY_EMPTY"
41		CodeBodyTooLong     = "BODY_TOO_LONG"
42		CodeUnknownVariable = "UNKNOWN_VARIABLE"
43		CodeBrokenVariable  = "BROKEN_VARIABLE"
44	)
45	
46	// MaxDocBytes bounds a content document (LLM output or request body).
47	const MaxDocBytes = 32 << 10
48	
49	// Bounds is, per variable, the longest value it can take for the audience of
50	// a channel, in code points (Y4).
51	type Bounds map[string]int
52	
53	// Env is what the checks need beyond the texts: the SMS footer and the
54	// bounds over the SMS and the e-mail audience.
55	type Env struct {
56		Footer string
57		SMS    Bounds
58		Email  Bounds
59	}
60	
61	// Validate checks an LLM answer: raw bytes, the schema, then Check. Nothing
62	// is guessed: an answer with any issue is not used (R24, R30a).
63	func Validate(raw []byte, env Env) (Content, []jsonx.Issue) {
64		if is := jsonx.CheckRaw(raw, MaxDocBytes); is != nil {
65			return Content{}, []jsonx.Issue{*is}
66		}
67		if issues := compiled.Validate(raw); len(issues) > 0 {
68			return Content{}, issues
69		}
70		dec := json.NewDecoder(bytes.NewReader(raw))
71		dec.DisallowUnknownFields()
72		var c Content
73		if err := dec.Decode(&c); err != nil {
74			return Content{}, []jsonx.Issue{{Code: jsonx.CodeSchemaViolation, Params: map[string]any{"detail": err.Error()}}}
75		}
76		return Check(c, env)
77	}
78	
79	// Field names of the three texts: their JSON names and error paths.
80	const (
81		FieldSMS     = "sms_text"
82		FieldSubject = "email_subject"
83		FieldBody    = "email_body"
84	)
85	
86	// rules are the hard rules of each text, in the order of the issues.
87	var rules = []struct {
88		field               string
89		emptyCode, longCode string
90		limit               int
91	}{
92		{FieldSMS, CodeSMSEmpty, CodeSMSTooLong, SMSLimit},
93		{FieldSubject, CodeSubjectEmpty, CodeSubjectTooLong, SubjectLimit},
94		{FieldBody, CodeBodyEmpty, CodeBodyTooLong, BodyLimit},
95	}
96	
97	// Check normalizes the texts (NFC, trimmed, canonical variables; the subject
98	// on one line) and applies the hard rules in the worst case. A person's edit
99	// goes through it too (R11b).
100	func Check(c Content, env Env) (Content, []jsonx.Issue) {
101		var issues []jsonx.Issue
102		add := func(field, code string, params map[string]any) {
103			issues = append(issues, jsonx.Issue{Path: "/" + field, Code: code, Params: params})
104		}
105		texts := []*string{&c.SMSText, &c.EmailSubject, &c.EmailBody}
106		empty := make([]bool, len(rules))
107		for i, r := range rules {
108			text := normalize(r.field, *texts[i])
109			if text != "" {
110				var problems []problem
111				text, problems = canonical(text)
112				for _, p := range problems {
113					add(r.field, p.code, p.params)
114				}
115			}
116			*texts[i] = text
117			// A text of last names only renders empty for a recipient without
118			// one: last_name has no fallback (R9a, R9b).
119			if empty[i] = text == "" || mayRenderEmpty(text); empty[i] {
120				add(r.field, r.emptyCode, nil)
121			}
122		}
123		for i, r := range rules {
124			if empty[i] {
125				continue
126			}
127			if n := FieldLength(r.field, *texts[i], env); n > r.limit {
128				add(r.field, r.longCode, map[string]any{"length": n, "limit": r.limit})
129			}
130		}
131		return c, issues
132	}
133	
134	// normalize is a text as it is stored: NFC, trimmed, the subject on one line
135	// (runs of white space as one space). canonical rewrites the variables.
136	func normalize(field, text string) string {
137		text = textx.NFC(text)
138		if field == FieldSubject {
139			text = strings.Join(strings.Fields(text), " ")
140		}
141		return textx.TrimSpace(text)
142	}
143	
144	// FieldLength is the worst-case length of one text as the checks measure
145	// it: normalized, variables canonical, each at the larger of the audience's
146	// longest value and its fallback (Y4); the SMS with its footer (Y25); the
147	// body at least as written, so a short bound under many placeholders cannot
148	// pass a body the table would not take. The web editor measures the same
149	// (fieldLength, shared vectors).
150	func FieldLength(field, text string, env Env) int {
151		t, _ := canonical(normalize(field, text))
152		switch field {
153		case FieldSMS:
154			return SMSWorstCase(t, env.SMS, env.Footer)
155		case FieldSubject:
156			return WorstCase(t, env.Email)
157		}
158		return max(WorstCase(t, env.Email), textx.Len(t))
159	}
160	
161	// Lengths are the worst-case lengths of the three texts (FieldLength).
162	func Lengths(c Content, env Env) (sms, subject, body int) {
163		return FieldLength(FieldSMS, c.SMSText, env), FieldLength(FieldSubject, c.EmailSubject, env), FieldLength(FieldBody, c.EmailBody, env)
164	}
165	
166	// Digest is the SHA-256 of the three texts; approval locks it (R13b).
167	func Digest(c Content) string {
168		var b bytes.Buffer
169		enc := json.NewEncoder(&b)
170		enc.SetEscapeHTML(false)
171		_ = enc.Encode(c)
172		sum := sha256.Sum256(b.Bytes())
173		return hex.EncodeToString(sum[:])
174	}
175	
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
 "file_path": "~/Desktop/case_study_claude/backend/internal/content/template.go"
}
```

#### Araç sonucu

```
1	package content
2	
3	import (
4		"regexp"
5		"strings"
6		"unicode/utf8"
7	
8		"scc/internal/textx"
9	)
10	
11	// Variable is one whitelisted personalization variable (Y15).
12	type Variable struct {
13		Name string `json:"name"`
14		// Fallback replaces an empty value, and a value that itself looks like a
15		// template, so no sent message carries "{{" (R10d, R10g).
16		Fallback string `json:"fallback"`
17	}
18	
19	// Variables is the whitelist, in display order.
20	var Variables = []Variable{
21		{Name: "first_name", Fallback: "Değerli Müşterimiz"},
22		{Name: "last_name", Fallback: ""},
23		{Name: "city", Fallback: "şehriniz"},
24	}
25	
26	// placeholder matches {{name}} with optional spaces inside the braces.
27	var placeholder = regexp.MustCompile(`\{\{\s*([^{}]*?)\s*\}\}`)
28	
29	func variable(name string) (Variable, bool) {
30		for _, v := range Variables {
31			if v.Name == name {
32				return v, true
33			}
34		}
35		return Variable{}, false
36	}
37	
38	// bound is what one occurrence of a variable can take at most: the
39	// audience's longest value or the fallback, whichever is longer.
40	func bound(v Variable, b Bounds) int {
41		return max(b[v.Name], utf8.RuneCountInString(v.Fallback))
42	}
43	
44	// WorstCase is the length of a template when every variable takes its
45	// longest value: the literal code points plus, per occurrence, the larger of
46	// the bound and the fallback (Y4). An unknown variable counts as written.
47	func WorstCase(tpl string, b Bounds) int {
48		tpl = textx.NFC(tpl)
49		n, last := 0, 0
50		for _, m := range placeholder.FindAllStringSubmatchIndex(tpl, -1) {
51			n += utf8.RuneCountInString(tpl[last:m[0]])
52			if v, ok := variable(tpl[m[2]:m[3]]); ok {
53				n += bound(v, b)
54			} else {
55				n += utf8.RuneCountInString(tpl[m[0]:m[1]])
56			}
57			last = m[1]
58		}
59		return n + utf8.RuneCountInString(tpl[last:])
60	}
61	
62	// SMSWorstCase is WorstCase plus the footer on its own line (Y25).
63	func SMSWorstCase(tpl string, b Bounds, footer string) int {
64		n := WorstCase(tpl, b)
65		if footer = textx.NFC(footer); footer != "" {
66			n += 1 + utf8.RuneCountInString(footer)
67		}
68		return n
69	}
70	
71	// Render replaces the variables in one pass: a value is never read as a
72	// template again (R10c). An empty value gets the variable's fallback (R10d),
73	// and so does one with a brace: it may look like a template, or join a brace
74	// next to the variable into "{{" (R10g).
75	func Render(tpl string, values map[string]string) string {
76		return placeholder.ReplaceAllStringFunc(textx.NFC(tpl), func(m string) string {
77			name := strings.TrimSpace(m[2 : len(m)-2])
78			v, ok := variable(name)
79			if !ok {
80				return m // Check refuses unknown variables before anything renders
81			}
82			value := textx.TrimSpace(textx.NFC(values[name]))
83			if value == "" || strings.ContainsAny(value, "{}") {
84				return v.Fallback
85			}
86			return value
87		})
88	}
89	
90	// mayRenderEmpty reports whether a template can render to white space only:
91	// its literal text is blank and every variable in it can be empty (last_name,
92	// whose fallback is empty).
93	func mayRenderEmpty(tpl string) bool {
94		rest := placeholder.ReplaceAllStringFunc(tpl, func(m string) string {
95			if v, ok := variable(strings.TrimSpace(m[2 : len(m)-2])); ok && v.Fallback == "" {
96				return ""
97			}
98			return "x"
99		})
100		return textx.TrimSpace(rest) == ""
101	}
102	
103	// canonical rewrites {{ name }} to {{name}} and reports unknown and broken
104	// variables.
105	func canonical(tpl string) (string, []problem) {
106		var problems []problem
107		out := placeholder.ReplaceAllStringFunc(tpl, func(m string) string {
108			name := strings.TrimSpace(m[2 : len(m)-2])
109			if _, ok := variable(name); !ok {
110				problems = append(problems, problem{code: CodeUnknownVariable, params: map[string]any{"name": textx.Truncate(name, 40)}})
111				return m
112			}
113			return "{{" + name + "}}"
114		})
115		rest := placeholder.ReplaceAllString(out, "")
116		if strings.Contains(rest, "{{") || strings.Contains(rest, "}}") {
117			problems = append(problems, problem{code: CodeBrokenVariable})
118		}
119		return out, problems
120	}
121	
122	type problem struct {
123		code   string
124		params map[string]any
125	}
126	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/content/schema.go"
}
```

#### Araç sonucu

```
1	package content
2	
3	import "scc/internal/jsonx"
4	
5	// schemaDoc is the full content schema. All three fields are always required,
6	// whatever the channel set: one schema, one compiled grammar, and a channel
7	// switched on later needs no new generation (phase 4 plan §6). maxLength only
8	// stops absurd answers; the limits are checked on the rendered NFC text
9	// (Check), so even the body's cap is far above its limit: an NFD body is
10	// longer in code points than the same body in NFC.
11	func schemaDoc() map[string]any {
12		field := func(maxLen int, desc string) map[string]any {
13			return map[string]any{"type": "string", "maxLength": maxLen, "description": desc}
14		}
15		return map[string]any{
16			"type":                 "object",
17			"additionalProperties": false,
18			"required":             []any{"sms_text", "email_subject", "email_body"},
19			"properties": map[string]any{
20				"sms_text":      field(1000, "The SMS; it may use {{first_name}}, {{last_name}} and {{city}}."),
21				"email_subject": field(500, "The e-mail subject, one line."),
22				"email_body":    field(4*BodyLimit, "The e-mail body as plain text paragraphs, without an unsubscribe line or the campaign link."),
23			},
24		}
25	}
26	
27	// APISchema is the schema sent to the model: without the keywords structured
28	// outputs reject (D14).
29	func APISchema() map[string]any { return jsonx.StripForAPI(schemaDoc()) }
30	
31	var compiled = mustCompile()
32	
33	func mustCompile() *jsonx.Schema {
34		s, err := jsonx.Compile(schemaDoc())
35		if err != nil {
36			panic(err)
37		}
38		return s
39	}
40	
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
 "file_path": "~/Desktop/case_study_claude/backend/internal/textx/textx.go"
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
 "file_path": "~/Desktop/case_study_claude/backend/internal/textx/sms.go"
}
```

#### Araç sonucu

```
1	package textx
2	
3	import "unicode/utf16"
4	
5	// SMS encodings (R8e). They are information only: the limit is always 160
6	// code points (Y4); a Turkish SMS with ş, ğ or ı falls back to UCS-2 on a real
7	// operator and is billed as more parts.
8	const (
9		EncodingGSM7 = "gsm7"
10		EncodingUCS2 = "ucs2"
11	)
12	
13	// SMSInfo describes how an SMS text would be encoded and split.
14	type SMSInfo struct {
15		Encoding string `json:"encoding"`
16		// Units are GSM-7 septets (extension characters count twice) or UTF-16
17		// code units for UCS-2 (an emoji counts twice).
18		Units int `json:"units"`
19		Parts int `json:"parts"`
20	}
21	
22	// gsm7Basic is the GSM 03.38 default alphabet; gsm7Extension needs an escape
23	// and therefore two septets.
24	var (
25		gsm7Basic = makeSet("@£$¥èéùìòÇ\nØø\rÅåΔ_ΦΓΛΩΠΨΣΘΞÆæßÉ !\"#¤%&'()*+,-./0123456789:;<=>?" +
26			"¡ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÑÜ§¿abcdefghijklmnopqrstuvwxyzäöñüà")
27		gsm7Extension = makeSet("\f^{}\\[~]|€")
28	)
29	
30	func makeSet(chars string) map[rune]bool {
31		m := make(map[rune]bool, len(chars))
32		for _, r := range chars {
33			m[r] = true
34		}
35		return m
36	}
37	
38	// SMS returns the encoding, the unit count and the number of parts of the NFC
39	// form of s.
40	func SMS(s string) SMSInfo {
41		s = NFC(s)
42		septets, gsm := 0, true
43		for _, r := range s {
44			switch {
45			case gsm7Basic[r]:
46				septets++
47			case gsm7Extension[r]:
48				septets += 2
49			default:
50				gsm = false
51			}
52		}
53		if gsm {
54			return SMSInfo{Encoding: EncodingGSM7, Units: septets, Parts: parts(septets, 160, 153)}
55		}
56		units := len(utf16.Encode([]rune(s)))
57		return SMSInfo{Encoding: EncodingUCS2, Units: units, Parts: parts(units, 70, 67)}
58	}
59	
60	func parts(units, single, multi int) int {
61		switch {
62		case units == 0:
63			return 0
64		case units <= single:
65			return 1
66		default:
67			return (units + multi - 1) / multi
68		}
69	}
70	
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
 "file_path": "~/Desktop/case_study_claude/backend/internal/llm/runner.go"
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
 "file_path": "~/Desktop/case_study_claude/backend/internal/llm/client.go"
}
```

#### Araç sonucu

```
1	// Package llm calls the Claude Messages API (or the wire-compatible mock-llm)
2	// through the official Go SDK (D6). It knows nothing about segments or
3	// content: callers pass a schema, a prompt envelope and a validator.
4	package llm
5	
6	import (
7		"net/http"
8		"time"
9	
10		"github.com/anthropics/anthropic-sdk-go/v2"
11		"github.com/anthropics/anthropic-sdk-go/v2/option"
12	)
13	
14	// Endpoints and the mock key. The mock is the compose service; its key is a
15	// fixed, non-secret value, and the mock rejects every other key with 401, so a
16	// real key can never reach it.
17	const (
18		ClaudeBaseURL = "https://api.anthropic.com"
19		MockBaseURL   = "http://mock-llm:8080"
20		MockAPIKey    = "scc-mock-llm-key"
21	)
22	
23	// ClientConfig holds every client setting explicitly.
24	type ClientConfig struct {
25		BaseURL string
26		APIKey  string
27		// HTTPClient is optional; tests pass one to observe the wire.
28		HTTPClient *http.Client
29		// RequestTimeout bounds one HTTP attempt; the context bounds the call.
30		RequestTimeout time.Duration
31	}
32	
33	// NewClient builds the SDK client.
34	//
35	//   - The SDK reads nothing from the environment (WithoutEnvironmentDefaults):
36	//     no ANTHROPIC_API_KEY, ANTHROPIC_AUTH_TOKEN, ANTHROPIC_BASE_URL,
37	//     ANTHROPIC_CUSTOM_HEADERS or profile on disk. Base URL and key come only
38	//     from internal/config (R49d). SDK v2 sends the key as
39	//     "Authorization: Bearer".
40	//   - SDK retries are off: our own loop retries at most twice, honours
41	//     retry-after and records every attempt (D6).
42	//   - The SDK's request and response dumps are never used: they contain the
43	//     key header (D16, R28d).
44	func NewClient(cfg ClientConfig) anthropic.Client {
45		opts := []option.RequestOption{
46			option.WithoutEnvironmentDefaults(),
47			option.WithBaseURL(cfg.BaseURL),
48			option.WithAPIKey(cfg.APIKey),
49			option.WithMaxRetries(0),
50			// Streamed calls count every byte read, pings included (R26a).
51			option.WithMiddleware(activityMiddleware),
52		}
53		if cfg.HTTPClient != nil {
54			opts = append(opts, option.WithHTTPClient(cfg.HTTPClient))
55		}
56		if cfg.RequestTimeout > 0 {
57			opts = append(opts, option.WithRequestTimeout(cfg.RequestTimeout))
58		}
59		return anthropic.NewClient(opts...)
60	}
61	
62	// Call is one structured-output request.
63	type Call struct {
64		Model     string
65		Effort    string
66		MaxTokens int64
67		System    string
68		// User is the single user message: a JSON envelope, so text inside the
69		// brief cannot change the prompt's structure.
70		User   string
71		Schema map[string]any
72		// Fallback opts into the server-side refusal fallback (decision 3 of the
73		// phase 4 plan; LLM_REFUSAL_FALLBACK).
74		Fallback bool
75	}
76	
77	// FallbackBeta is the beta that enables `fallbacks: "default"`.
78	const FallbackBeta = anthropic.AnthropicBetaServerSideFallback2026_07_01
79	
80	// Params builds the request. Thinking is not sent (always adaptive on
81	// claude-opus-5-5; disabling it is a 400), and there are no sampling
82	// parameters, no prefill and no tool_choice (all 400 on current models).
83	func (c Call) Params() anthropic.BetaMessageNewParams {
84		p := anthropic.BetaMessageNewParams{
85			Model:     c.Model,
86			MaxTokens: c.MaxTokens,
87			System:    []anthropic.BetaTextBlockParam{{Text: c.System}},
88			Messages:  []anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(c.User))},
89			OutputConfig: anthropic.BetaOutputConfigParam{
90				Effort: anthropic.BetaOutputConfigEffort(c.Effort),
91				Format: anthropic.BetaJSONOutputFormatParam{Schema: c.Schema},
92			},
93		}
94		if c.Fallback {
95			p.Betas = []anthropic.AnthropicBeta{FallbackBeta}
96			p.Fallbacks = anthropic.BetaFallbacksParamOfDefault()
97		}
98		return p
99	}
100	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/llm/stream.go"
}
```

#### Araç sonucu

```
1	package llm
2	
3	import (
4		"context"
5		"errors"
6		"io"
7		"net/http"
8		"strings"
9		"sync"
10		"time"
11	
12		"github.com/anthropics/anthropic-sdk-go/v2"
13		"github.com/anthropics/anthropic-sdk-go/v2/option"
14	
15		"scc/internal/jsonx"
16		"scc/internal/textx"
17	)
18	
19	// Causes of a streamed call cut by its timers (R26a); recorded as the
20	// attempt's error code.
21	var (
22		errFirstActivity = errors.New("first_event_timeout")
23		errIdle          = errors.New("idle_timeout")
24		errTotal         = errors.New("total_timeout")
25	)
26	
27	// watchdog cuts a streamed call that stays silent (R26a): no byte within
28	// first, or, once text flows, no byte within idle. Thinking may be silent
29	// before the first text, so idle starts with the text. The total limit is a
30	// context deadline set by the caller.
31	type watchdog struct {
32		mu          sync.Mutex
33		first, idle time.Duration
34		cancel      context.CancelCauseFunc
35		start, last time.Time
36		firstAt     time.Duration
37		gotByte     bool
38		gotText     bool
39		stopped     bool
40		timer       *time.Timer
41	}
42	
43	func newWatchdog(first, idle time.Duration, cancel context.CancelCauseFunc) *watchdog {
44		w := &watchdog{first: first, idle: idle, cancel: cancel, start: time.Now()}
45		w.timer = time.AfterFunc(first, w.fire)
46		return w
47	}
48	
49	// fire runs when the timer ends; a byte that arrived meanwhile re-arms it.
50	func (w *watchdog) fire() {
51		w.mu.Lock()
52		if w.stopped {
53			w.mu.Unlock()
54			return
55		}
56		var cause error
57		switch {
58		case !w.gotByte:
59			cause = errFirstActivity
60		case !w.gotText:
61			w.mu.Unlock()
62			return // thinking: only the total limit applies
63		default:
64			if quiet := time.Since(w.last); quiet < w.idle {
65				w.timer.Reset(w.idle - quiet)
66				w.mu.Unlock()
67				return
68			}
69			cause = errIdle
70		}
71		w.stopped = true
72		w.mu.Unlock()
73		w.cancel(cause)
74	}
75	
76	// byteSeen records bytes on the wire (pings included).
77	func (w *watchdog) byteSeen() {
78		w.mu.Lock()
79		defer w.mu.Unlock()
80		w.last = time.Now()
81		if !w.gotByte {
82			w.gotByte = true
83			w.firstAt = time.Since(w.start)
84			w.timer.Stop()
85		}
86	}
87	
88	// textSeen records the first text delta: the idle timer starts.
89	func (w *watchdog) textSeen() {
90		w.mu.Lock()
91		defer w.mu.Unlock()
92		w.last = time.Now()
93		if !w.gotText {
94			w.gotText = true
95			w.gotByte = true
96			w.timer.Reset(w.idle)
97		}
98	}
99	
100	// firstByte is how long the first byte took (zero before it).
101	func (w *watchdog) firstByte() time.Duration {
102		w.mu.Lock()
103		defer w.mu.Unlock()
104		return w.firstAt
105	}
106	
107	// stop ends the timers.
108	func (w *watchdog) stop() {
109		w.mu.Lock()
110		defer w.mu.Unlock()
111		w.stopped = true
112		w.timer.Stop()
113	}
114	
115	// activity carries, in a request context, the function the middleware calls
116	// for every byte read: the SDK's decoder drops `ping` events, so only the
117	// response body sees them.
118	type activityKey struct{}
119	
120	func withActivity(ctx context.Context, touch func()) context.Context {
121		return context.WithValue(ctx, activityKey{}, touch)
122	}
123	
124	// activityMiddleware wraps the response body of requests that carry an
125	// activity function.
126	func activityMiddleware(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
127		res, err := next(req)
128		if err != nil || res == nil {
129			return res, err
130		}
131		if touch, ok := req.Context().Value(activityKey{}).(func()); ok {
132			res.Body = &activityBody{ReadCloser: res.Body, touch: touch}
133		}
134		return res, nil
135	}
136	
137	type activityBody struct {
138		io.ReadCloser
139		touch func()
140	}
141	
142	func (b *activityBody) Read(p []byte) (int, error) {
143		n, err := b.ReadCloser.Read(p)
144		if n > 0 {
145			b.touch()
146		}
147		return n, err
148	}
149	
150	// callStream makes one streamed request: the text goes to the observer as it
151	// arrives; the attempt is classified like a non-streamed one, plus the
152	// stream's own failures: timers, an error event, a cut before message_stop.
153	func (r *Runner) callStream(ctx, stepCtx context.Context, step Step, n int, user string) (Attempt, answer) {
154		totalCtx, cancelTotal := context.WithTimeoutCause(stepCtx, r.cfg.Stream.Total, errTotal)
155		defer cancelTotal()
156		callCtx, cancelCall := context.WithCancelCause(totalCtx)
157		defer cancelCall(nil)
158		w := newWatchdog(r.cfg.Stream.FirstActivity, r.cfg.Stream.Idle, cancelCall)
159		defer w.stop()
160	
161		params := Call{
162			Model: r.cfg.Model, Effort: r.cfg.Effort, MaxTokens: step.MaxTokens, System: step.System,
163			User: user, Schema: step.Schema, Fallback: r.cfg.Fallback,
164		}.Params()
165		start := time.Now()
166		stream := r.cfg.Client.Beta.Messages.NewStreaming(withActivity(callCtx, w.byteSeen), params)
167		defer func() { _ = stream.Close() }()
168	
169		a := Attempt{Stream: true}
170		var (
171			text    strings.Builder
172			stop    anthropic.BetaStopReason
173			details anthropic.BetaRefusalStopDetails
174			ended   bool
175		)
176		for stream.Next() {
177			ev := stream.Current()
178			switch ev.Type {
179			case "message_start":
180				a.ServedModel = string(ev.Message.Model)
181				a.InputTokens = ev.Message.Usage.InputTokens
182			case "content_block_start":
183				if ev.ContentBlock.Type == "fallback" {
184					a.FallbackUsed = true
185					if to := string(ev.ContentBlock.To.Model); to != "" {
186						a.ServedModel = to
187					}
188					step.Observer.Fallback(n, a.ServedModel)
189				}
190			case "content_block_delta":
191				if ev.Delta.Type == "text_delta" && ev.Delta.Text != "" {
192					w.textSeen()
193					text.WriteString(ev.Delta.Text)
194					step.Observer.Text(n, ev.Delta.Text)
195				}
196			case "message_delta":
197				stop, details = ev.Delta.StopReason, ev.Delta.StopDetails
198				a.OutputTokens = ev.Usage.OutputTokens
199			case "message_stop":
200				ended = true
201			}
202		}
203		err := stream.Err()
204		a.Latency, a.FirstEvent = time.Since(start), w.firstByte()
205		var ans answer
206		ans.text = text.String()
207		a.RawOutput = textx.TruncateBytes(ans.text, MaxRawOutput)
208	
209		cause := context.Cause(callCtx)
210		switch {
211		case ctx.Err() != nil:
212			a.Outcome, a.ErrorCode = OutcomeCanceled, "canceled"
213		case stepCtx.Err() != nil:
214			a.Outcome, a.ErrorCode = OutcomeTimeout, "step_timeout"
215			ans.stepExpired = true
216		case errors.Is(cause, errFirstActivity), errors.Is(cause, errIdle), errors.Is(cause, errTotal):
217			a.Outcome, a.ErrorCode = OutcomeTimeout, cause.Error()
218		case err != nil:
219			ans.retryAfter = classifyStream(err, &a)
220		case !ended:
221			// The connection ended without message_stop: never a valid end.
222			a.Outcome, a.ErrorCode = OutcomeRetryable, "stream_incomplete"
223		default:
224			a.HTTPStatus = http.StatusOK
225			r.finish(&a, &ans, step, stop, string(details.Category))
226		}
227		return a, ans
228	}
229	
230	// classifyStream sorts an error of a stream. An error event in the middle
231	// of a stream arrives after the 200 status: it is sorted by its type.
232	func classifyStream(err error, a *Attempt) time.Duration {
233		var apiErr *anthropic.Error
234		if !errors.As(err, &apiErr) || apiErr.StatusCode >= 400 {
235			return classify(err, a)
236		}
237		a.HTTPStatus = apiErr.StatusCode
238		a.ErrorCode = string(apiErr.Type())
239		switch a.ErrorCode {
240		case "invalid_request_error", "permission_error", "not_found_error", "request_too_large":
241			a.Outcome = OutcomeRejected
242		case "authentication_error":
243			a.Outcome, a.HTTPStatus = OutcomeRejected, http.StatusUnauthorized
244		default: // overloaded_error, api_error, rate_limit_error, timeout_error, ...
245			a.Outcome = OutcomeRetryable
246		}
247		return 0
248	}
249	
250	// finish classifies a complete answer by its stop reason (shared by the
251	// streamed and the plain call).
252	func (r *Runner) finish(a *Attempt, ans *answer, step Step, stop anthropic.BetaStopReason, refusalCategory string) {
253		a.StopReason = string(stop)
254		switch stop {
255		case anthropic.BetaStopReasonRefusal:
256			a.Outcome = OutcomeRefusal
257			a.RefusalCategory = refusalCategory
258			if a.RefusalCategory == "" {
259				a.RefusalCategory = "unspecified"
260			}
261		case anthropic.BetaStopReasonMaxTokens:
262			// Even a complete-looking output is not used (R26c).
263			a.Outcome = OutcomeMaxTokens
264			a.Issues = []jsonx.Issue{{Code: CodeTruncated, Params: map[string]any{"max_tokens": step.MaxTokens}}}
265		case anthropic.BetaStopReasonEndTurn:
266			v := step.Validate(ans.text)
267			switch {
268			case len(v.Issues) > 0:
269				a.Outcome, a.Issues = OutcomeInvalid, v.Issues
270			case v.Final:
271				a.Outcome, ans.value = OutcomeUninterpretable, v.Value
272			default:
273				a.Outcome, ans.value = OutcomeValid, v.Value
274			}
275		default:
276			a.Outcome = OutcomeInvalid
277			a.Issues = []jsonx.Issue{{Code: jsonx.CodeSchemaViolation, Params: map[string]any{"stop_reason": a.StopReason}}}
278		}
279	}
280	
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
23		"strings"
24		"unicode/utf8"
25	
26		"scc/internal/textx"
27	)
28	
29	// Redacted replaces the value of a sensitive attribute.
30	const Redacted = "[REDACTED]"
31	
32	var (
33		credentialKey = regexp.MustCompile(`(?i)(^|[_.-])(authorization|password|passwd|secret|token|(api|hmac|signing|private)[_-]?key)($|[_.-])`)
34		personalKey   = regexp.MustCompile(`(?i)(^|[_.-])(e[_-]?mail|phone|msisdn|e164|recipient)($|[_.-])`)
35	)
36	
37	// New returns a JSON logger that writes to w at the given level and tags every
38	// record with the service name.
39	func New(w io.Writer, level, service string) (*slog.Logger, error) {
40		lvl, err := ParseLevel(level)
41		if err != nil {
42			return nil, err
43		}
44		h := slog.NewJSONHandler(w, &slog.HandlerOptions{Level: lvl, ReplaceAttr: redact})
45		return slog.New(h).With("service", service), nil
46	}
47	
48	// ParseLevel parses debug, info, warn or error (case-insensitive).
49	func ParseLevel(s string) (slog.Level, error) {
50		switch textx.LowerASCII(strings.TrimSpace(s)) {
51		case "debug":
52			return slog.LevelDebug, nil
53		case "", "info":
54			return slog.LevelInfo, nil
55		case "warn", "warning":
56			return slog.LevelWarn, nil
57		case "error":
58			return slog.LevelError, nil
59		}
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
120					continue
121				}
122			}
123			b.WriteRune(r)
124		}
125		return b.String()
126	}
127	
```

### Araç çağrısı: Grep

```
{
 "pattern": "\\.(Error|Warn|Info|Debug)\\(\"[^\"]*\"",
 "path": "~/Desktop/case_study_claude/backend",
 "glob": "*.go",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/cmd/mock-llm/main.go:35:		log.Error("invalid configuration", "error", "unknown MOCK_LLM_SCENARIO", "scenario", scenario)
backend/cmd/mock-llm/main.go:40:		log.Error("invalid configuration", "error", "MOCK_LLM_CHUNK_DELAY_MS must be a non-negative integer")
backend/cmd/mock-llm/main.go:43:	log.Info("mock-llm scenario", "scenario", scenario, "chunk_delay_ms", delay)
backend/cmd/mock-llm/main.go:47:		log.Error("http server", "error", err.Error())
backend/cmd/mock-provider/main.go:39:		log.Error("database pool", "error", err.Error())
backend/cmd/mock-provider/main.go:46:		log.Error("configuration", "error", err.Error())
backend/cmd/mock-provider/main.go:50:		log.Error("http server", "error", err.Error())
backend/cmd/scc/main.go:75:		log.Error("invalid LLM configuration", "error", err.Error())
backend/cmd/scc/main.go:78:	log.Info("llm provider resolved", "llm_provider", string(res.Provider), "reason", res.Reason, "anthropic_api_key_set", res.KeySet)
backend/cmd/scc/main.go:81:		log.Error("invalid LLM configuration", "error", err.Error())
backend/cmd/scc/main.go:87:		log.Error("database pool", "error", err.Error())
backend/cmd/scc/main.go:94:		log.Error("SEND_RATE_PER_SECOND must be a number from 1 to 100")
backend/cmd/scc/main.go:102:		log.Error("http server", "error", err.Error())
backend/cmd/scc/main.go:141:		log.Error("SEND_RATE_PER_SECOND must be a number from 1 to 100")
backend/cmd/scc/main.go:149:		log.Error("database pool", "error", err.Error())
backend/cmd/scc/main.go:155:		log.Error("database pool", "error", err.Error())
backend/cmd/scc/main.go:177:		log.Error("http server", "error", err.Error())
backend/cmd/scc/main.go:191:		log.Error("invalid configuration", "error", err.Error())
backend/cmd/scc/main.go:203:		log.Error("migrate-seed failed", "error", err.Error())
backend/internal/api/content.go:152:				a.log.Error("panic in content generation", "request_id", RequestID(r.Context()))
backend/internal/api/gate.go:57:				a.log.Error("panic in handler", "request_id", rid, "panic", textx.Truncate(stringify(p), 300))
backend/internal/api/gate.go:62:			a.log.Info("request", "request_id", rid, "method", r.Method, "path", r.URL.Path,
backend/internal/api/respond.go:40:			a.log.Error("request failed", "request_id", RequestID(r.Context()), "error", err.Error())
backend/internal/db/db_test.go:30:		t.Error("target_session_attrs from the environment set a connect validator")
backend/internal/dispatch/classify_test.go:102:		t.Error("no jitter at all")
backend/internal/dispatch/dispatcher.go:114:		x.d.Log.Warn("drain budget spent; leases will expire", "channel", ch)
backend/internal/dispatch/dispatcher.go:131:		x.d.Log.Error("lease failed", "channel", c.ch, "error", err.Error())
backend/internal/dispatch/dispatcher.go:143:		x.d.Log.Error("prepare failed", "channel", c.ch, "error", err.Error())
backend/internal/dispatch/dispatcher.go:156:		x.d.Log.Error("reserve failed", "channel", c.ch, "error", err.Error())
backend/internal/dispatch/dispatcher.go:321:				c.x.d.Log.Warn("result dropped: the lease was lost", "message_id", f.ID)
backend/internal/dispatch/dispatcher.go:326:			c.x.d.Log.Error("result not written", "message_id", f.ID, "error", err.Error())
backend/internal/dispatch/dispatcher.go:339:		c.x.d.Log.Error("release failed", "channel", c.ch, "error", err.Error())
backend/internal/httpx/httpx.go:49:	log.Info("http server started", "addr", ln.Addr().String())
backend/internal/httpx/httpx.go:60:	log.Info("shutting down", "grace", grace.String())
backend/internal/httpx/httpx.go:69:	log.Info("stopped")
backend/internal/httpx/httpx.go:127:				log.Warn("readiness check failed", "check", name, "error", err.Error())
backend/internal/jsonx/jsonx_test.go:119:		t.Error("StripForAPI must not modify its input")
backend/internal/live/live.go:248:			h.log.Warn("snapshot poll failed", "campaign_id", campaignID, "error", err.Error())
backend/internal/llm/client_test.go:110:		t.Error("anthropic-version header missing")
backend/internal/llm/client_test.go:149:		t.Error("fallbacks sent although disabled")
backend/internal/llm/runner_test.go:166:				t.Error("the first call carries repair feedback")
backend/internal/llm/stream_test.go:109:		t.Error("no draft text before the error")
backend/internal/llm/stream_test.go:185:		t.Error("nothing streamed before max_tokens")
backend/internal/logx/logx_test.go:18:	log.Info("event",
backend/internal/logx/logx_test.go:57:	log.Info("send",
backend/internal/logx/logx_test.go:124:		t.Error("ParseLevel(verbose) must fail")
backend/internal/migrateseed/migrateseed.go:81:	log.Info("migrate-seed finished",
backend/internal/mockllm/mockllm.go:196:	m.d.Log.Info("mock-llm request", "scenario", scenario, "sighting", n, "repair", repair, "stream", stream)
backend/internal/mockllm/mockllm_test.go:133:				t.Error("no request-id header")
backend/internal/mockprovider/mockprovider.go:368:		s.d.Log.Error("request log failed", "error", err.Error())
backend/internal/mockprovider/provider_test.go:257:		t.Error("the seed changes nothing")
backend/internal/policy/agents_test.go:64:				t.Error("description is empty (Claude Code would skip the agent)")
backend/internal/policy/agents_test.go:74:				t.Error("tools is missing: without it the agent inherits every tool, including Edit, Write and Bash")
backend/internal/policy/agents_test.go:82:				t.Error("use the tools allowlist instead of disallowedTools")
backend/internal/policy/compose_test.go:40:				t.Error("migrate-seed must have restart: \"no\"")
backend/internal/policy/compose_test.go:52:		t.Error("web must publish its port")
backend/internal/policy/compose_test.go:70:		t.Error("network core must be internal")
backend/internal/policy/env_test.go:86:			t.Error("web must not receive environment variables")
backend/internal/policy/env_test.go:93:			t.Error("compose.test.yaml must not interpolate variables or mention ANTHROPIC_API_KEY")
backend/internal/policy/errorcodes_test.go:78:		t.Error("errors.ts lacks the NETWORK text for failed requests")
backend/internal/policy/skills_test.go:64:				t.Error("description is empty")
backend/internal/policy/skills_test.go:66:				t.Error("description is longer than the 1,536-character listing limit")
backend/internal/policy/skills_test.go:68:				t.Error("description contains angle brackets, which the listing escapes")
backend/internal/policy/skills_test.go:73:				t.Error("disable-model-invocation must be true")
backend/internal/policy/skills_test.go:83:		t.Error("allowed-tools must be exactly Bash(make verify)")
backend/internal/policy/skills_test.go:86:		t.Error("the body must run make verify")
backend/internal/seed/generate_test.go:97:		t.Error("user 1 must have SMS consent only")
backend/internal/seed/generate_test.go:100:		t.Error("user 4 must have unknown (NULL) consents")
backend/internal/seed/generate_test.go:103:		t.Error("user 7 must have an empty first name")
backend/internal/seed/generate_test.go:109:		t.Error("users 11 and 12 carry HTML and template syntax")
backend/internal/seed/generate_test.go:112:		t.Error("users 13-16 have invalid or missing contacts")
backend/internal/seed/generate_test.go:115:		t.Error("users 17 and 18 share a phone")
backend/internal/seed/generate_test.go:118:		t.Error("users 19 and 20 differ only in e-mail case")
backend/internal/worker/run.go:43:				d.Log.Error("expansion failed", "error", err.Error())
backend/internal/worker/run.go:46:				d.Log.Info("campaign expanded", "campaign_id", id)
backend/internal/worker/run.go:55:				d.Log.Error("finalize failed", "error", err.Error())
backend/internal/worker/run.go:58:				d.Log.Info("campaign completed", "campaign_id", id)
backend/internal/worker/run.go:66:				d.Log.Error("idempotency sweep failed", "error", err.Error())
```

### Araç çağrısı: Grep

```
{
 "pattern": "fmt\\.Errorf\\([^)]*%[qsv]",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "glob": "!*_test.go",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/campaign/approve.go:192:		return Detail{}, fmt.Errorf("approve: no readiness for status %s", d.Status)
backend/internal/campaign/expand.go:39:			errs = append(errs, fmt.Errorf("expand campaign %s: %w", id, err))
backend/internal/config/config.go:120:		return 0, fmt.Errorf("%s must be an integer, got %q", name, raw)
backend/internal/db/db.go:82:		return nil, fmt.Errorf("db config for %s: %w", c, err)
backend/internal/db/db.go:91:		return nil, fmt.Errorf("db config for %s: %w", c, err)
backend/internal/db/db.go:116:		return nil, fmt.Errorf("db pool for %s: %w", c, err)
backend/internal/db/db.go:132:			return fmt.Errorf("database not ready after %s: %w", timeout, err)
backend/internal/dbadmin/dbadmin.go:109:			return fmt.Errorf("look up role %s: %w", r.Name, err)
backend/internal/dbadmin/dbadmin.go:113:				return fmt.Errorf("create role %s: %w", r.Name, err)
backend/internal/dbadmin/dbadmin.go:118:			return fmt.Errorf("configure role %s: %w", r.Name, err)
backend/internal/dbadmin/dbadmin.go:124:				return fmt.Errorf("search path of role %s: %w", r.Name, err)
backend/internal/dbadmin/dbadmin.go:142:			return fmt.Errorf("database grants on %s: %w", database, err)
backend/internal/devtools/docscheck/docscheck.go:74:			return nil, fmt.Errorf("required document %s: %w", f, err)
backend/internal/devtools/docscheck/docscheck.go:81:				return fmt.Errorf("required document directory %s: %w", dir, err)
backend/internal/dispatch/enqueue.go:38:		return 0, fmt.Errorf("freeze %s audience: %w", ch.Name, err)
backend/internal/dispatch/enqueue.go:63:		return 0, fmt.Errorf("queue %s messages: %w", channel, err)
backend/internal/dispatch/results.go:40:		return false, fmt.Errorf("write result: %q is not a result status", f.Status)
backend/internal/httpx/httpx.go:77:		return fmt.Errorf("listen %s: %w", addr, err)
backend/internal/llm/runner.go:268:			return Result{}, fmt.Errorf("llm: build the %s envelope: %w", step.Name, err)
backend/internal/llmprovider/llmprovider.go:58:	return Resolution{}, fmt.Errorf("invalid LLM_PROVIDER %q: want auto, mock or claude", mode)
backend/internal/logx/logx.go:60:	return 0, fmt.Errorf("invalid LOG_LEVEL %q: want debug, info, warn or error", s)
backend/internal/testdb/testdb.go:230:				return fmt.Errorf("%s: %w", stmt, err)
backend/internal/testdb/testdb.go:291:				return fmt.Errorf("%s: %w", stmt, err)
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

### Araç çağrısı: Grep

```
{
 "pattern": "v-html|innerHTML|insertAdjacentHTML|outerHTML|document\\.write",
 "path": "~/Desktop/case_study_claude/web/src",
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
 "pattern": "\\.length\\b",
 "path": "~/Desktop/case_study_claude/web/src",
 "glob": "!__tests__/**",
 "output_mode": "content"
}
```

#### Araç sonucu

```
web/src/api/sse.ts:24:      if (m[0] === '\r' && m.index === this.buf.length - 1) break
web/src/api/sse.ts:26:      this.buf = this.buf.slice(m.index + m[0].length)
web/src/api/sse.ts:28:        if (this.data.length > 0) out.push({ event: this.event || 'message', data: this.data.join('\n') })
web/src/components/ApprovalPanel.vue:28:const needsNote = computed(() => warnings.value.length > 0)
web/src/components/ApprovalPanel.vue:72:        v-if="blockers.length"
web/src/components/ApprovalPanel.vue:81:          <ul v-if="b.errors?.length">
web/src/components/ApprovalPanel.vue:92:        v-if="warnings.length"
web/src/components/ApprovalPanel.vue:142:      <ul v-if="d.approval.accepted_warnings.length">
web/src/components/ChannelToggles.vue:25:        :disabled="disabled || (channels.length === 1 && channels.includes(name))"
web/src/components/CharCounter.vue:6:// Counts code points after NFC, like the backend (Y4); String.length would
web/src/components/ContentPanel.vue:91:        <ul v-if="lastDiscard.errors.length">
web/src/components/ContentWarnings.vue:13:    v-if="warnings.length"
web/src/components/ErrorBanner.vue:20:    <ul v-if="error.errors.length">
web/src/components/SegmentWarnings.vue:12:    v-if="warnings.length"
web/src/components/SendDashboard.vue:130:        v-if="Object.keys(snap.failure_reasons).length"
web/src/components/SendDashboard.vue:144:        v-if="Object.keys(snap.skip_reasons).length"
web/src/text/count.ts:2:// number of Unicode code points of the NFC form. String.length counts UTF-16
web/src/text/count.ts:3:// units ("🌸".length is 2) and must not be used for limits. Both sides are
web/src/text/count.ts:19:  return [...s.normalize('NFC')].length
web/src/text/count.ts:68:  return { encoding: 'ucs2', units: text.length, parts: parts(text.length, 70, 67) }
web/src/text/count.ts:95:    last = start + m[0].length
web/src/views/CampaignListView.vue:58:    <p v-if="loading && !items.length">
web/src/views/CampaignListView.vue:62:      v-else-if="!error && !items.length"
web/src/views/CampaignListView.vue:69:      v-if="items.length"
web/src/views/NewCampaignView.vue:29:  return n >= 10 && n <= 2000 && channels.value.length > 0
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
2	import { computed, ref } from 'vue'
3	
4	import { toApiError, type ApiError } from '../api/client'
5	import type { ContentEnv, ContentTexts, ContentVersion } from '../api/types'
6	import { useCampaignStore } from '../stores/campaign'
7	import { fieldLength, normalizeText, smsInfo } from '../text/count'
8	import ErrorBanner from './ErrorBanner.vue'
9	
10	// Edits the three texts (R11). The counters measure like the server: the
11	// text as it is stored, the audience's longest values and the SMS footer
12	// included, the body at least as written (Y4, shared vectors); the server
13	// checks again on save.
14	const props = withDefaults(defineProps<{ saved: ContentVersion; env: ContentEnv | null; disabled?: boolean }>(), {
15	  disabled: false,
16	})
17	const store = useCampaignStore()
18	
19	const draft = ref<ContentTexts>({ ...props.saved.content })
20	const saving = ref(false)
21	const error = ref<ApiError | null>(null)
22	const help = 'Kişiselleştirme: {{first_name}}, {{last_name}}, {{city}}. Sayaçlar kitledeki en uzun değerlerle ve SMS altbilgisiyle en kötü durumu gösterir.'
23	
24	const vars = computed(() => props.env?.variables ?? [])
25	const footer = computed(() => props.env?.sms_footer ?? '')
26	const smsLen = computed(() => fieldLength('sms_text', draft.value.sms_text, props.env?.bounds.sms ?? {}, footer.value, vars.value))
27	const subjectLen = computed(() => fieldLength('email_subject', draft.value.email_subject, props.env?.bounds.email ?? {}, '', vars.value))
28	const bodyLen = computed(() => fieldLength('email_body', draft.value.email_body, props.env?.bounds.email ?? {}, '', vars.value))
29	// R8e: the parts of the SMS as it goes out, the footer on its own line.
30	const sms = computed(() => {
31	  const text = normalizeText('sms_text', draft.value.sms_text)
32	  return smsInfo(footer.value === '' ? text : `${text}\n${footer.value}`)
33	})
34	const over = computed(() => smsLen.value > 160 || subjectLen.value > 80 || bodyLen.value > 5000)
35	const changed = computed(
36	  () =>
37	    draft.value.sms_text !== props.saved.content.sms_text ||
38	    draft.value.email_subject !== props.saved.content.email_subject ||
39	    draft.value.email_body !== props.saved.content.email_body,
40	)
41	
42	async function save() {
43	  saving.value = true
44	  try {
45	    await store.putContent(draft.value)
46	    error.value = null
47	  } catch (e) {
48	    error.value = toApiError(e)
49	  } finally {
50	    saving.value = false
51	  }
52	}
53	</script>
54	
55	<template>
56	  <form
57	    class="editor"
58	    data-test="content-editor"
59	    @submit.prevent="save"
60	  >
61	    <label>
62	      <span class="head">SMS
63	        <span
64	          class="count"
65	          :class="{ over: smsLen > 160 }"
66	          data-test="count-sms_text"
67	        >{{ smsLen }} / 160</span>
68	      </span>
69	      <textarea
70	        v-model="draft.sms_text"
71	        rows="3"
72	        :disabled="disabled || saving"
73	        data-test="edit-sms_text"
74	      />
75	      <small
76	        class="muted"
77	        data-test="sms-info"
78	      >{{ sms.encoding === 'gsm7' ? 'GSM-7' : 'UCS-2' }}, {{ sms.parts }} parça (bilgi; sınır her durumda 160 karakter)</small>
79	    </label>
80	    <label>
81	      <span class="head">Konu
82	        <span
83	          class="count"
84	          :class="{ over: subjectLen > 80 }"
85	          data-test="count-email_subject"
86	        >{{ subjectLen }} / 80</span>
87	      </span>
88	      <input
89	        v-model="draft.email_subject"
90	        :disabled="disabled || saving"
91	        data-test="edit-email_subject"
92	      >
93	    </label>
94	    <label>
95	      <span class="head">Gövde
96	        <span
97	          class="count"
98	          :class="{ over: bodyLen > 5000 }"
99	          data-test="count-email_body"
100	        >{{ bodyLen }} / 5000</span>
101	      </span>
102	      <textarea
103	        v-model="draft.email_body"
104	        rows="8"
105	        :disabled="disabled || saving"
106	        data-test="edit-email_body"
107	      />
108	    </label>
109	    <p class="muted">
110	      {{ help }}
111	    </p>
112	    <ErrorBanner :error="error" />
113	    <div>
114	      <button
115	        type="submit"
116	        :disabled="disabled || saving || !changed || over"
117	        data-test="save-content"
118	      >
119	        Değişiklikleri kaydet
120	      </button>
121	    </div>
122	  </form>
123	</template>
124	
125	<style scoped>
126	.editor {
127	  display: grid;
128	  gap: 0.7rem;
129	}
130	label {
131	  display: grid;
132	  gap: 0.25rem;
133	}
134	.head {
135	  display: flex;
136	  justify-content: space-between;
137	  font-weight: 600;
138	}
139	.count {
140	  font-weight: 400;
141	  font-size: 0.85rem;
142	  color: #616e7c;
143	  font-variant-numeric: tabular-nums;
144	}
145	.over {
146	  color: #ab091e;
147	  font-weight: 600;
148	}
149	textarea,
150	input {
151	  font: inherit;
152	  padding: 0.4rem;
153	}
154	.muted {
155	  color: #7b8794;
156	  margin: 0;
157	  font-size: 0.85rem;
158	}
159	</style>
160	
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
 "pattern": ":href|v-bind:href|:src|window\\.open|location\\.href|router\\.push",
 "path": "~/Desktop/case_study_claude/web/src",
 "output_mode": "content"
}
```

#### Araç sonucu

```
web/src/__tests__/app.spec.ts:15:  await router.push(path)
web/src/__tests__/campaign-list.spec.ts:14:  await router.push('/')
web/src/__tests__/content-stream.spec.ts:112:  await router.push(`/kampanyalar/${id}`)
web/src/__tests__/segment-generate.spec.ts:65:  await router.push(`/kampanyalar/${id}`)
web/src/__tests__/send-flow.spec.ts:127:  await router.push(`/kampanyalar/${id}`)
web/src/views/NewCampaignView.vue:40:    await router.push(`/kampanyalar/${r.data.id}`)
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
 "file_path": "~/Desktop/case_study_claude/web/src/stores/dashboard.ts"
}
```

#### Araç sonucu

```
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
49	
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
106	  gap: 0.6rem;
107	  align-items: center;
108	}
109	h4 {
110	  margin: 0.3rem 0 0;
111	}
112	.text {
113	  margin: 0;
114	  white-space: pre-wrap;
115	  overflow-wrap: anywhere;
116	  background: #f5f7fa;
117	  padding: 0.4rem 0.6rem;
118	  border-radius: 4px;
119	}
120	.subject {
121	  font-weight: 600;
122	}
123	</style>
124	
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
6	import { fieldLabels } from '../i18n/tr'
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
29	
30	const elapsed = ref(0)
31	let timer: ReturnType<typeof setInterval> | undefined
32	function stopTimer() {
33	  if (timer !== undefined) clearInterval(timer)
34	  timer = undefined
35	}
36	onBeforeUnmount(stopTimer)
37	
38	// R39c, D13: a retry reads the campaign first; it generates again only when
39	// the fresh campaign does not answer the failure already.
40	async function retry() {
41	  if (await store.refreshForContentRetry()) return
42	  await generate()
43	}
44	
45	async function generate() {
46	  elapsed.value = 0
47	  stopTimer()
48	  timer = setInterval(() => {
49	    elapsed.value += 1
50	  }, 1000)
51	  try {
52	    await store.generateContent()
53	  } finally {
54	    stopTimer()
55	  }
56	}
57	</script>
58	
59	<template>
60	  <section class="card">
61	    <h2>İçerik</h2>
62	    <div class="actions">
63	      <button
64	        type="button"
65	        :disabled="disabled"
66	        data-test="generate-content"
67	        @click="generate"
68	      >
69	        {{ saved ? 'İçeriği yeniden üret' : 'İçeriği üret' }}
70	      </button>
71	      <span
72	        v-if="!hasSegment"
73	        class="muted"
74	      >Önce kitleyi çıkarın: metinler kitledeki en uzun adlara göre ölçülür.</span>
75	    </div>
76	
77	    <template v-if="running">
78	      <p
79	        v-if="run.status === 'waiting'"
80	        class="muted"
81	        data-test="content-waiting"
82	      >
83	        İçerik hazırlanıyor… {{ elapsed }} sn
84	      </p>
85	      <div
86	        v-if="lastDiscard"
87	        class="discarded"
88	        data-test="draft-discarded"
89	      >
90	        <p>{{ lastDiscard.n }}. taslak geçersizdi ve atıldı; model yeniden yazıyor.</p>
91	        <ul v-if="lastDiscard.errors.length">
92	          <li
93	            v-for="(e, i) in lastDiscard.errors"
94	            :key="i"
95	          >
96	            {{ fieldMessage(e.code, e.params) }}
97	          </li>
98	        </ul>
99	      </div>
100	      <div class="draft">
101	        <div
102	          v-for="f in fields"
103	          :key="f"
104	        >
105	          <h4>{{ fieldLabels[f] }}</h4>
106	          <p
107	            class="text"
108	            :data-test="`draft-${f}`"
109	          >
110	            {{ run.draft[f] }}
111	          </p>
112	        </div>
113	      </div>
114	    </template>
115	
116	    <div
117	      v-if="run.status === 'error'"
118	      data-test="content-error"
119	    >
120	      <ErrorBanner
121	        :error="run.error"
122	        retry
123	        @retry="retry"
124	      />
125	    </div>
126	
127	    <template v-if="saved && !running">
128	      <p
129	        class="muted"
130	        data-test="content-provenance"
131	      >
132	        <template v-if="saved.source === 'human'">
133	          Elle yazıldı ya da düzenlendi (sürüm {{ saved.seq }}).
134	        </template>
135	        <template v-else-if="saved.llm">
136	          {{ saved.llm.attempts > 1 ? `${saved.llm.attempts} denemede üretildi` : 'İlk denemede üretildi' }} (sürüm {{ saved.seq }}).
137	        </template>
138	      </p>
139	      <ContentWarnings :warnings="saved.warnings" />
140	      <ContentEditor
141	        :key="saved.id"
142	        :saved="saved"
143	        :env="store.detail?.content_env ?? null"
144	        :disabled="disabled"
145	      />
146	      <RecipientPreview :key="`preview-${saved.id}`" />
147	    </template>
148	  </section>
149	</template>
150	
151	<style scoped>
152	.card {
153	  background: #fff;
154	  border: 1px solid #e4e7eb;
155	  border-radius: 8px;
156	  padding: 1rem 1.2rem;
157	  margin: 1rem 0;
158	  display: grid;
159	  gap: 0.8rem;
160	}
161	.card h2 {
162	  margin: 0;
163	  font-size: 1.1rem;
164	}
165	.actions {
166	  display: flex;
167	  gap: 0.8rem;
168	  align-items: center;
169	}
170	.muted {
171	  color: #7b8794;
172	  margin: 0;
173	}
174	.draft h4 {
175	  margin: 0.4rem 0 0.2rem;
176	}
177	.text {
178	  margin: 0;
179	  white-space: pre-wrap;
180	  overflow-wrap: anywhere;
181	  background: #f5f7fa;
182	  padding: 0.4rem 0.6rem;
183	  border-radius: 4px;
184	  min-height: 1.2rem;
185	}
186	.discarded {
187	  border: 1px solid #f0d27a;
188	  background: #fffbea;
189	  padding: 0.5rem 0.8rem;
190	  border-radius: 6px;
191	}
192	.discarded p,
193	.discarded ul {
194	  margin: 0;
195	}
196	</style>
197	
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

### Araç çağrısı: Grep

```
{
 "pattern": "UPDATE (campaigns|messages)",
 "path": "~/Desktop/case_study_claude/backend",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/api/segment_test.go:168:	if _, err := d.Admin.Exec(context.Background(), `UPDATE campaigns
backend/internal/campaign/approve.go:222:	err = tx.QueryRow(ctx, `UPDATE campaigns SET status = $3, approved_version = version,
backend/internal/campaign/approve.go:279:	err := tx.QueryRow(ctx, `UPDATE campaigns SET status = $3, send_started_at = clock.app_now(), updated_at = clock.app_now()
backend/internal/campaign/expand.go:87:	if _, err := tx.Exec(ctx, `UPDATE campaigns SET expanded_at = clock.app_now(), updated_at = clock.app_now()
backend/internal/campaign/expand_test.go:231:	_, err := d.Admin.Exec(ctx, `UPDATE campaigns SET status = 'completed', completed_at = clock.app_now() WHERE id = $1`, id)
backend/internal/campaign/expand_test.go:239:	if _, err := d.Admin.Exec(ctx, `UPDATE messages SET status = 'sent', sent_at = clock.app_now(), provider_message_id = 'pm'
backend/internal/campaign/finalize.go:24:		rows, err := db.Query(ctx, `UPDATE campaigns c SET status = $1, completed_at = clock.app_now(), updated_at = clock.app_now()
backend/internal/campaign/finalize_test.go:22:	if _, err := d.Admin.Exec(ctx, `UPDATE messages SET status = 'sent', sent_at = clock.app_now(), provider_message_id = 'pm'
backend/internal/campaign/finalize_test.go:26:	if _, err := d.Admin.Exec(ctx, `UPDATE messages SET status = 'pending', sent_at = NULL, provider_message_id = NULL
backend/internal/campaign/finalize_test.go:30:	if _, err := d.Admin.Exec(ctx, `UPDATE messages SET status = 'skipped', reason = 'no_consent', sent_at = NULL, provider_message_id = NULL
backend/internal/campaign/finalize_test.go:38:	if _, err := d.Admin.Exec(ctx, `UPDATE messages SET status = 'failed', reason = 'rejected' WHERE campaign_id = $1 AND status = 'pending'`, failing); err != nil {
backend/internal/campaign/repo.go:136:	sql := "UPDATE campaigns SET " + set + `version = version + 1, status = $4,
backend/internal/campaign/repo.go:173:	err := q.QueryRow(ctx, `UPDATE campaigns
backend/internal/campaign/repo.go:194:	err := q.QueryRow(ctx, `UPDATE campaigns SET gen_lease_token = NULL, gen_lease_until = NULL
backend/internal/dispatch/prepare.go:157:		if _, err := db.Exec(ctx, `UPDATE messages m SET status = $4, reason = v.reason, lease_token = NULL,
backend/internal/dispatch/prepare.go:166:		if _, err := db.Exec(ctx, `UPDATE messages SET status = $3, reason = 'render_limit', lease_token = NULL,
backend/internal/dispatch/prepare.go:174:		stored, err := db.Query(ctx, `UPDATE messages m SET rendered = v.r, updated_at = clock.app_now()
backend/internal/dispatch/queue.go:43:	UPDATE messages m SET status = $5, lease_token = $3::uuid,
backend/internal/dispatch/queue.go:84:	_, err := db.Exec(ctx, `UPDATE messages
backend/internal/dispatch/queue_test.go:82:	if _, err := d.Admin.Exec(ctx, `UPDATE messages SET crash_count = 5 WHERE id = $1`, a[0].ID); err != nil {
backend/internal/dispatch/queue_test.go:110:	if _, err := d.Admin.Exec(ctx, `UPDATE messages SET attempts = 2, first_attempt_at = clock.app_now() WHERE id = $1`, got[0].ID); err != nil {
backend/internal/dispatch/queue_test.go:313:	if _, err := d.Admin.Exec(ctx, `UPDATE messages SET status = 'retry', attempts = 1, ambiguous = true,
backend/internal/dispatch/results.go:52:		UPDATE messages SET status = $3, reason = $4, lease_token = NULL,
backend/internal/live/live_test.go:49:	if _, err := d.App.Exec(ctx, `UPDATE campaigns SET version = 2 WHERE id = $1`, id); err != nil {
backend/internal/live/rates_test.go:34:		`UPDATE messages SET status = 'sent', sent_at = clock.app_now() - interval '2 seconds', provider_message_id = 'pm'
backend/internal/migrations/00006_send_expansion.sql:8:UPDATE campaigns SET expanded_at = send_started_at
backend/internal/migrations/migrations_test.go:85:		if _, err := tx.Exec(ctx, `UPDATE campaigns SET status = $2, segment_version_id = $3, content_version_id = $4,
backend/internal/migrations/migrations_test.go:107:	if _, err := d.Admin.Exec(ctx, `UPDATE campaigns SET expanded_at = NULL WHERE status = 'completed'`); err == nil {
backend/internal/worker/worker_test.go:291:	if _, err := d.Admin.Exec(ctx, `UPDATE messages SET status = 'in_flight', lease_token = gen_random_uuid(),
```

### Araç çağrısı: Grep

```
{
 "pattern": "FUNCTION clock\\.app_now",
 "path": "~/Desktop/case_study_claude/backend/internal/migrations",
 "output_mode": "content",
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
 "pattern": "t\\.Skip|\\.skip\\(|\\.only\\(|it\\.todo|describe\\.skip|test\\.skip|xit\\(",
 "path": "~/Desktop/case_study_claude",
 "glob": "{backend/**/*_test.go,web/src/__tests__/**}",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/e2e/e2e_test.go:211:		if tt.Pending+tt.InFlight+tt.Retry+tt.Sent+tt.Failed+tt.Skipped != tt.Total || tt.Total != want {
backend/internal/policy/docs_test.go:43:		t.Skip("only meaningful inside the offline test sandbox (make test)")
backend/internal/policy/docs_test.go:59:		t.Skip("a developer machine may have a .env")
```

### Araç çağrısı: Grep

```
{
 "pattern": "time\\.Sleep",
 "path": "~/Desktop/case_study_claude/backend",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/dispatch/dispatcher.go:329:		time.Sleep(100 * time.Millisecond)
backend/internal/e2e/e2e_test.go:221:		time.Sleep(100 * time.Millisecond)
backend/internal/httpx/httpx_test.go:107:		time.Sleep(300 * time.Millisecond)
backend/internal/llm/watchdog_test.go:19:		time.Sleep(19 * time.Second)
backend/internal/llm/watchdog_test.go:24:		time.Sleep(60 * time.Second) // silent thinking: no idle limit yet
backend/internal/llm/watchdog_test.go:31:		time.Sleep(14 * time.Second)
backend/internal/llm/watchdog_test.go:33:		time.Sleep(14 * time.Second)
backend/internal/llm/watchdog_test.go:38:		time.Sleep(2 * time.Second) // 16 s of silence
backend/internal/llm/watchdog_test.go:51:		time.Sleep(21 * time.Second)
backend/internal/llm/watchdog_test.go:66:		time.Sleep(time.Minute)
backend/internal/mockprovider/mockprovider.go:276:		time.Sleep(s.latency(key, attempt))
backend/internal/mockprovider/provider_test.go:224:		time.Sleep(5 * time.Millisecond)
backend/internal/mockprovider/provider_test.go:284:	time.Sleep(1100 * time.Millisecond)
backend/internal/skeleton/skeleton_test.go:129:		time.Sleep(200 * time.Millisecond)
backend/internal/testkit/send.go:153:		time.Sleep(10 * time.Millisecond)
backend/internal/worker/worker_test.go:59:		time.Sleep(50 * time.Millisecond)
backend/internal/worker/worker_test.go:73:		time.Sleep(10 * time.Millisecond)
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/mockprovider/provider_test.go"
}
```

#### Araç sonucu

```
1	package mockprovider_test
2	
3	import (
4		"context"
5		"encoding/json"
6		"io"
7		"net/http"
8		"net/http/httptest"
9		"strconv"
10		"strings"
11		"sync"
12		"testing"
13		"time"
14	
15		"scc/internal/mockprovider"
16		"scc/internal/testdb"
17		"scc/internal/testkit"
18	)
19	
20	type answer struct {
21		status int
22		header http.Header
23		body   map[string]any
24	}
25	
26	func (a answer) code() string {
27		e, _ := a.body["error"].(map[string]any)
28		c, _ := e["code"].(string)
29		return c
30	}
31	
32	func start(t *testing.T, cfg mockprovider.Config) (*testdb.DB, string) {
33		t.Helper()
34		d := testdb.Seeded(t)
35		if cfg.StaleAfter == 0 {
36			cfg.StaleAfter = 30 * time.Second
37		}
38		if cfg.HoldMax == 0 {
39			cfg.HoldMax = 2 * time.Second
40		}
41		srv := httptest.NewServer(mockprovider.NewHandler(mockprovider.Deps{Log: testkit.Discard(), DB: d.Mock, Config: cfg}))
42		t.Cleanup(srv.Close)
43		return d, srv.URL
44	}
45	
46	func post(t *testing.T, base, channel, key, body string, timeout time.Duration) answer {
47		t.Helper()
48		ctx, cancel := context.WithTimeout(context.Background(), timeout)
49		defer cancel()
50		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, base+"/v1/"+channel+"/messages", strings.NewReader(body))
51		req.Header.Set("Content-Type", "application/json")
52		if key != "" {
53			req.Header.Set("Idempotency-Key", key)
54		}
55		res, err := http.DefaultClient.Do(req)
56		if err != nil {
57			return answer{}
58		}
59		defer res.Body.Close()
60		raw, _ := io.ReadAll(res.Body)
61		a := answer{status: res.StatusCode, header: res.Header}
62		_ = json.Unmarshal(raw, &a.body)
63		return a
64	}
65	
66	func get(t *testing.T, url string) answer {
67		t.Helper()
68		res, err := http.Get(url)
69		if err != nil {
70			t.Fatal(err)
71		}
72		defer res.Body.Close()
73		raw, _ := io.ReadAll(res.Body)
74		a := answer{status: res.StatusCode}
75		_ = json.Unmarshal(raw, &a.body)
76		return a
77	}
78	
79	func outcomes(t *testing.T, d *testdb.DB) map[string]int {
80		t.Helper()
81		rows, err := d.Admin.Query(context.Background(), `SELECT outcome, count(*) FROM mock_provider.request_log GROUP BY 1`)
82		if err != nil {
83			t.Fatal(err)
84		}
85		defer rows.Close()
86		out := map[string]int{}
87		for rows.Next() {
88			var o string
89			var n int
90			_ = rows.Scan(&o, &n)
91			out[o] = n
92		}
93		return out
94	}
95	
96	func sms(to, text string) string {
97		b, _ := json.Marshal(map[string]string{"to": to, "text": text})
98		return string(b)
99	}
100	
101	// pad writes n with at least width digits.
102	func pad(n, width int) string {
103		s := strconv.Itoa(n)
104		for len(s) < width {
105			s = "0" + s
106		}
107		return s
108	}
109	
110	// Contact-like values are built at run time, never written as literals.
111	var phone = "+90555" + pad(1234, 7)
112	
113	// D3, Y9, R18d: a key is accepted once; the same request again gets the same
114	// id; another body under the same key is refused as our error.
115	func TestAcceptOnceThenReplay(t *testing.T) {
116		d, base := start(t, mockprovider.Config{})
117		a := post(t, base, "sms", "k1", sms(phone, "Merhaba"), 2*time.Second)
118		id, _ := a.body["id"].(string)
119		if a.status != 200 || !strings.HasPrefix(id, "pm_") {
120			t.Fatalf("first: %+v", a)
121		}
122		b := post(t, base, "sms", "k1", sms(phone, "Merhaba"), 2*time.Second)
123		if b.status != 200 || b.body["id"] != id || b.body["replayed"] != true {
124			t.Fatalf("replay: %+v", b)
125		}
126		if c := post(t, base, "sms", "k1", sms(phone, "Başka"), 2*time.Second); c.status != 422 || c.code() != "payload_mismatch" {
127			t.Fatalf("other body: %+v", c)
128		}
129		if o := outcomes(t, d); o["accepted"] != 1 || o["replayed"] != 1 || o["payload_mismatch"] != 1 {
130			t.Fatalf("log %v", o)
131		}
132	}
133	
134	// S16: the same key while the first request is still processing gets 409.
135	func TestSameKeyWhileProcessingIs409(t *testing.T) {
136		d, base := start(t, mockprovider.Config{LatencyMin: 300 * time.Millisecond, LatencyMax: 301 * time.Millisecond})
137		var (
138			wg     sync.WaitGroup
139			mu     sync.Mutex
140			status []int
141		)
142		ask := func() {
143			defer wg.Done()
144			a := post(t, base, "sms", "k1", sms(phone, "Merhaba"), 2*time.Second)
145			mu.Lock()
146			status = append(status, a.status)
147			mu.Unlock()
148		}
149		wg.Add(2)
150		go ask()
151		// The second request comes once the first holds the key.
152		waitFor(t, d, `SELECT count(*) FROM mock_provider.reservations WHERE key = 'k1' AND status = 'processing'`)
153		go ask()
154		wg.Wait()
155		if len(status) != 2 || status[0]+status[1] != 200+409 {
156			t.Fatalf("statuses %v", status)
157		}
158	}
159	
160	// R18d, S30: a reservation still processing after 30 s is taken over; the
161	// old holder can no longer accept.
162	func TestStaleReservationTakeover(t *testing.T) {
163		d, base := start(t, mockprovider.Config{})
164		ctx := context.Background()
165		old := "00000000-0000-4000-8000-0000000000aa"
166		if _, err := d.Admin.Exec(ctx, `INSERT INTO mock_provider.reservations
167			(key, channel, payload_hash, reservation_token, status, reserved_at, to_address, payload)
168			VALUES ('k1', 'sms', sha256('x'::bytea), $1, 'processing', clock.app_now(), $2, '{}')`, old, phone); err != nil {
169			t.Fatal(err)
170		}
171		if a := post(t, base, "sms", "k1", sms(phone, "Merhaba"), 2*time.Second); a.status != 409 || a.code() != "in_progress" {
172			t.Fatalf("fresh reservation: %+v", a)
173		}
174		d.Advance(t, 31*time.Second)
175		if a := post(t, base, "sms", "k1", sms(phone, "Merhaba"), 2*time.Second); a.status != 200 {
176			t.Fatalf("takeover: %+v", a)
177		}
178		var n int
179		if err := d.Admin.QueryRow(ctx, `SELECT count(*) FROM mock_provider.reservations
180			WHERE key = 'k1' AND status = 'accepted' AND reservation_token <> $1`, old).Scan(&n); err != nil || n != 1 {
181			t.Fatalf("the old holder still owns the key (%v)", err)
182		}
183	}
184	
185	// R18d, S30, B6: when a key is taken over, the old holder's late acceptance
186	// is refused (409, logged late_accept_rejected): one key, one acceptance.
187	func TestLateAcceptAfterTakeoverIsRejected(t *testing.T) {
188		d, base := start(t, mockprovider.Config{LatencyMin: 800 * time.Millisecond, LatencyMax: 801 * time.Millisecond})
189		first := make(chan answer, 1)
190		go func() { first <- post(t, base, "sms", "k1", sms(phone, "Merhaba"), 5*time.Second) }()
191		waitFor(t, d, `SELECT count(*) FROM mock_provider.reservations WHERE key = 'k1' AND status = 'processing'`)
192		// The first holder looks stuck: 31 s later the key is taken over.
193		d.Advance(t, 31*time.Second)
194		second := post(t, base, "sms", "k1", sms(phone, "Merhaba"), 5*time.Second)
195		old := <-first
196		if old.status != 409 || old.code() != "in_progress" {
197			t.Fatalf("the old holder's late acceptance: %+v", old)
198		}
199		if second.status != 200 {
200			t.Fatalf("the takeover: %+v", second)
201		}
202		if o := outcomes(t, d); o["late_accept_rejected"] != 1 || o["accepted"] != 1 {
203			t.Fatalf("log %v", o)
204		}
205		var n int
206		if err := d.Admin.QueryRow(context.Background(), `SELECT count(*) FROM mock_provider.reservations
207			WHERE key = 'k1' AND status = 'accepted'`).Scan(&n); err != nil || n != 1 {
208			t.Fatalf("%d acceptances (%v)", n, err)
209		}
210	}
211	
212	// waitFor waits until a count query gives at least one row.
213	func waitFor(t *testing.T, d *testdb.DB, sql string) {
214		t.Helper()
215		deadline := time.Now().Add(5 * time.Second)
216		for time.Now().Before(deadline) {
217			var n int
218			if err := d.Admin.QueryRow(context.Background(), sql).Scan(&n); err != nil {
219				t.Fatal(err)
220			}
221			if n > 0 {
222				return
223			}
224			time.Sleep(5 * time.Millisecond)
225		}
226		t.Fatalf("still nothing after 5 s: %s", sql)
227	}
228	
229	// R18c, R18f: faults are a pure function of the seed, the key and the
230	// attempt, at the configured rates.
231	func TestFaultRollIsDeterministic(t *testing.T) {
232		cfg := mockprovider.Config{Percent5xx: 5, Percent429: 3, PercentTimeout: 1, Seed: 20261128}
233		got := map[mockprovider.Fault]int{}
234		for i := 0; i < 20000; i++ {
235			key := "key-" + strconv.Itoa(i)
236			f := mockprovider.Roll(cfg, key, 1)
237			if f != mockprovider.Roll(cfg, key, 1) {
238				t.Fatal("not deterministic")
239			}
240			got[f]++
241		}
242		for f, want := range map[mockprovider.Fault]float64{mockprovider.Fault5xx: 5, mockprovider.Fault429: 3, mockprovider.FaultTimeout: 1} {
243			if pct := float64(got[f]) / 200; pct < want-0.6 || pct > want+0.6 {
244				t.Errorf("fault %d at %.2f%%, want %.0f%%", f, pct, want)
245			}
246		}
247		other := cfg
248		other.Seed++
249		same := 0
250		for i := 0; i < 1000; i++ {
251			key := "key-" + strconv.Itoa(i)
252			if mockprovider.Roll(cfg, key, 1) == mockprovider.Roll(other, key, 1) {
253				same++
254			}
255		}
256		if same == 1000 {
257			t.Error("the seed changes nothing")
258		}
259	}
260	
261	// R18b, user request: the provider's own "too fast" 429 is logged as
262	// rate_limited, apart from its injected 429s; the bodies tell them apart.
263	func TestOwnLimitIsLoggedApartFromInjected429(t *testing.T) {
264		plan := func(key string, attempt int) mockprovider.Fault {
265			if strings.HasPrefix(key, "f") {
266				return mockprovider.Fault429
267			}
268			return mockprovider.FaultNone
269		}
270		d, base := start(t, mockprovider.Config{RateLimit: 5, Plan: plan})
271		limited := 0
272		for i := 0; i < 8; i++ {
273			a := post(t, base, "sms", "k"+strconv.Itoa(i), sms(phone, "Merhaba"), 2*time.Second)
274			switch {
275			case a.status == 429 && a.code() == "rate_limited" && a.header.Get("Retry-After") != "":
276				limited++
277			case a.status != 200:
278				t.Fatalf("request %d: %+v", i, a)
279			}
280		}
281		if limited != 3 {
282			t.Fatalf("%d of 8 limited at 5/s", limited)
283		}
284		time.Sleep(1100 * time.Millisecond)
285		if a := post(t, base, "sms", "f1", sms(phone, "Merhaba"), 2*time.Second); a.status != 429 || a.code() != "injected_429" || a.header.Get("Retry-After") == "" {
286			t.Fatalf("injected 429: %+v", a)
287		}
288		if o := outcomes(t, d); o["rate_limited"] != 3 || o["fault_429"] != 1 {
289			t.Fatalf("log %v", o)
290		}
291	}
292	
293	// R15a: the log records when a request arrived, not when it was answered.
294	func TestArrivalTimeIsLogged(t *testing.T) {
295		d, base := start(t, mockprovider.Config{LatencyMin: 400 * time.Millisecond, LatencyMax: 401 * time.Millisecond})
296		ctx := context.Background()
297		var before time.Time
298		if err := d.Admin.QueryRow(ctx, `SELECT clock.app_now()`).Scan(&before); err != nil {
299			t.Fatal(err)
300		}
301		if a := post(t, base, "sms", "k1", sms(phone, "Merhaba"), 2*time.Second); a.status != 200 {
302			t.Fatalf("send: %+v", a)
303		}
304		var at time.Time
305		if err := d.Admin.QueryRow(ctx, `SELECT received_at FROM mock_provider.request_log WHERE key = 'k1'`).Scan(&at); err != nil {
306			t.Fatal(err)
307		}
308		if lag := at.Sub(before); lag > 200*time.Millisecond {
309			t.Fatalf("logged %v after the request started", lag)
310		}
311	}
312	
313	// S23: accepted, but answered too late; the retry gets the same id.
314	func TestTimeoutAfterAcceptThenReplay(t *testing.T) {
315		plan := func(key string, attempt int) mockprovider.Fault {
316			if attempt == 1 {
317				return mockprovider.FaultTimeout
318			}
319			return mockprovider.FaultNone
320		}
321		d, base := start(t, mockprovider.Config{Plan: plan})
322		if a := post(t, base, "sms", "k1", sms(phone, "Merhaba"), 300*time.Millisecond); a.status != 0 {
323			t.Fatalf("answered in time: %+v", a)
324		}
325		b := post(t, base, "sms", "k1", sms(phone, "Merhaba"), 2*time.Second)
326		if b.status != 200 || b.body["replayed"] != true {
327			t.Fatalf("retry: %+v", b)
328		}
329		if o := outcomes(t, d); o["timeout_after_accept"] != 1 || o["replayed"] != 1 {
330			t.Fatalf("log %v", o)
331		}
332	}
333	
334	// R18e: the status of a key and the inspection summary.
335	func TestStatusAndInspection(t *testing.T) {
336		_, base := start(t, mockprovider.Config{})
337		if a := post(t, base, "sms", "k1", sms(phone, "Merhaba"), 2*time.Second); a.status != 200 {
338			t.Fatalf("send: %+v", a)
339		}
340		email, _ := json.Marshal(map[string]string{"to": "ayse" + "@" + "example.com", "subject": "Konu", "body": "Gövde"})
341		if a := post(t, base, "email", "k2", string(email), 2*time.Second); a.status != 200 {
342			t.Fatalf("send: %+v", a)
343		}
344		if s := get(t, base+"/v1/messages/k1"); s.status != 200 || s.body["status"] != "accepted" || s.body["id"] == nil {
345			t.Fatalf("status: %+v", s)
346		}
347		if s := get(t, base+"/v1/messages/nope"); s.status != 404 || s.body["status"] != "not_found" {
348			t.Fatalf("unknown key: %+v", s)
349		}
350		in := get(t, base+"/v1/inspect")
351		ch, _ := in.body["channels"].(map[string]any)
352		smsc, _ := ch["sms"].(map[string]any)
353		if in.status != 200 || smsc["accepted"] != float64(1) || smsc["duplicate_addresses"] != float64(0) || smsc["peak_per_second"] == nil {
354			t.Fatalf("inspect: %+v", in.body)
355		}
356	}
357	
358	// Architecture §7.4: a request without a key or with a bad body is refused;
359	// an address that is no address is a permanent rejection.
360	func TestValidation(t *testing.T) {
361		_, base := start(t, mockprovider.Config{})
362		if a := post(t, base, "sms", "", sms(phone, "x"), 2*time.Second); a.status != 400 || a.code() != "bad_request" {
363			t.Fatalf("no key: %+v", a)
364		}
365		if a := post(t, base, "sms", "k1", `{"to":`, 2*time.Second); a.status != 400 {
366			t.Fatalf("broken JSON: %+v", a)
367		}
368		if a := post(t, base, "sms", "k2", sms("0555"+pad(1234567, 7), "x"), 2*time.Second); a.status != 422 || a.code() != "invalid_recipient" {
369			t.Fatalf("not E.164: %+v", a)
370		}
371		bad, _ := json.Marshal(map[string]string{"to": "not-an-address", "subject": "s", "body": "b"})
372		if a := post(t, base, "email", "k3", string(bad), 2*time.Second); a.status != 422 || a.code() != "invalid_recipient" {
373			t.Fatalf("not an e-mail: %+v", a)
374		}
375	}
376	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/dispatch/classify_test.go"
}
```

#### Araç sonucu

```
1	package dispatch_test
2	
3	import (
4		"context"
5		"errors"
6		"testing"
7		"time"
8	
9		"scc/internal/dispatch"
10		"scc/internal/provider"
11	)
12	
13	// R34a, R34c, D8: every (status, action) pair of the message state machine;
14	// finished messages have no way out.
15	func TestMessageTransitionTable(t *testing.T) {
16		all := []dispatch.Status{dispatch.Pending, dispatch.InFlight, dispatch.Retry, dispatch.Sent, dispatch.Failed, dispatch.Skipped}
17		want := map[dispatch.Action]struct {
18			from []dispatch.Status
19			to   dispatch.Status
20		}{
21			dispatch.ActLease:        {[]dispatch.Status{dispatch.Pending, dispatch.Retry}, dispatch.InFlight},
22			dispatch.ActRelet:        {[]dispatch.Status{dispatch.InFlight}, dispatch.InFlight},
23			dispatch.ActReleaseNew:   {[]dispatch.Status{dispatch.InFlight}, dispatch.Pending},
24			dispatch.ActReleaseRetry: {[]dispatch.Status{dispatch.InFlight}, dispatch.Retry},
25			dispatch.ActSkip:         {[]dispatch.Status{dispatch.InFlight}, dispatch.Skipped},
26			dispatch.ActFail:         {[]dispatch.Status{dispatch.InFlight}, dispatch.Failed},
27			dispatch.ActReschedule:   {[]dispatch.Status{dispatch.InFlight}, dispatch.Retry},
28			dispatch.ActDeliver:      {[]dispatch.Status{dispatch.InFlight}, dispatch.Sent},
29		}
30		for a, w := range want {
31			if got := dispatch.Target(a); got != w.to {
32				t.Errorf("%s leads to %s, want %s", a, got, w.to)
33			}
34			for _, s := range all {
35				allowed := false
36				for _, f := range w.from {
37					allowed = allowed || f == s
38				}
39				if got := dispatch.Allowed(s, a); got != allowed {
40					t.Errorf("Allowed(%s, %s) = %v, want %v", s, a, got, allowed)
41				}
42			}
43		}
44	}
45	
46	// D4: each provider result has one class.
47	func TestClassifyFollowsD4(t *testing.T) {
48		for _, c := range []struct {
49			name string
50			r    provider.Result
51			want dispatch.Class
52		}{
53			{"accepted", provider.Result{Status: 200, Written: true, ID: "pm_1"}, dispatch.ClassSent},
54			{"replayed", provider.Result{Status: 200, Written: true, ID: "pm_1", Replayed: true}, dispatch.ClassSent},
55			{"2xx without an id", provider.Result{Status: 200, Written: true}, dispatch.ClassRetryAmbiguous},
56			{"refused dial, never written", provider.Result{Err: errors.New("connection refused")}, dispatch.ClassRetry},
57			{"timeout after the write", provider.Result{Err: context.DeadlineExceeded, Written: true}, dispatch.ClassRetryAmbiguous},
58			{"503", provider.Result{Status: 503, Written: true}, dispatch.ClassRetry},
59			{"500", provider.Result{Status: 500, Written: true}, dispatch.ClassRetry},
60			{"429", provider.Result{Status: 429, Written: true, RetryAfter: 2 * time.Second}, dispatch.ClassRetry},
61			{"409 in progress", provider.Result{Status: 409, Written: true, Code: "in_progress"}, dispatch.ClassRetryAmbiguous},
62			{"400", provider.Result{Status: 400, Written: true, Code: "bad_request"}, dispatch.ClassRejected},
63			{"422 recipient", provider.Result{Status: 422, Written: true, Code: "invalid_recipient"}, dispatch.ClassRejected},
64			{"422 payload mismatch", provider.Result{Status: 422, Written: true, Code: "payload_mismatch"}, dispatch.ClassPayloadMismatch},
65		} {
66			if got := dispatch.Classify(c.r); got.Class != c.want {
67				t.Errorf("%s: class %d, want %d", c.name, got.Class, c.want)
68			}
69		}
70		if o := dispatch.Classify(provider.Result{Status: 429, Written: true, RetryAfter: 2 * time.Second}); o.RetryAfter != 2*time.Second {
71			t.Errorf("429 keeps Retry-After: %v", o.RetryAfter)
72		}
73	}
74	
75	// R17a, D4: 2, 4, 8, 16, 32 s, then the 60 s cap, each ±20 %; the jitter
76	// depends only on the message and the attempt.
77	func TestBackoffIsDeterministicAndBounded(t *testing.T) {
78		base, cap := 2*time.Second, 60*time.Second
79		want := []time.Duration{2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second, 32 * time.Second, 60 * time.Second}
80		jittered := false
81		for _, id := range []string{"a", "b", "c", "d"} {
82			var total time.Duration
83			for n, w := range want {
84				got := dispatch.Backoff(id, n+1, base, cap)
85				if got < w*8/10 || got > w*12/10 {
86					t.Fatalf("Backoff(%s, %d) = %v, want %v ±20%%", id, n+1, got, w)
87				}
88				if got != dispatch.Backoff(id, n+1, base, cap) {
89					t.Fatal("not deterministic")
90				}
91				jittered = jittered || got != w
92				if n < 5 {
93					total += got
94				}
95			}
96			// From the first failure to the sixth attempt (R17a: ≈ 50–75 s).
97			if total < 49*time.Second || total > 75*time.Second {
98				t.Errorf("%s: horizon %v", id, total)
99			}
100		}
101		if !jittered {
102			t.Error("no jitter at all")
103		}
104	}
105	
106	// D4, K1, S28: give up at the sixth attempt or when the next wait would pass
107	// five minutes since the first attempt; an ambiguous message asks the
108	// provider instead.
109	func TestDecideGivesUp(t *testing.T) {
110		cfg := dispatch.DefaultConfig()
111		retry := dispatch.Outcome{Class: dispatch.ClassRetry}
112		for _, c := range []struct {
113			name string
114			st   dispatch.State
115			o    dispatch.Outcome
116			want dispatch.StepKind
117		}{
118			{"sent", dispatch.State{ID: "m", Attempts: 1}, dispatch.Outcome{Class: dispatch.ClassSent}, dispatch.StepDone},
119			{"rejected", dispatch.State{ID: "m", Attempts: 1}, dispatch.Outcome{Class: dispatch.ClassRejected}, dispatch.StepDone},
120			{"first failure", dispatch.State{ID: "m", Attempts: 1}, retry, dispatch.StepRetry},
121			{"sixth failure", dispatch.State{ID: "m", Attempts: 6}, retry, dispatch.StepGiveUp},
122			{"sixth failure, ambiguous before", dispatch.State{ID: "m", Attempts: 6, Ambiguous: true}, retry, dispatch.StepResolve},
123			{"sixth failure, ambiguous now", dispatch.State{ID: "m", Attempts: 6}, dispatch.Outcome{Class: dispatch.ClassRetryAmbiguous}, dispatch.StepResolve},
124			{"sixth failure after a crash", dispatch.State{ID: "m", Attempts: 6, CrashCount: 1}, retry, dispatch.StepResolve},
125			{"five minutes would pass", dispatch.State{ID: "m", Attempts: 2, SinceFirst: 4*time.Minute + 50*time.Second},
126				dispatch.Outcome{Class: dispatch.ClassRetry, RetryAfter: 30 * time.Second}, dispatch.StepGiveUp},
127		} {
128			if got := dispatch.Decide(c.st, c.o, cfg); got.Kind != c.want {
129				t.Errorf("%s: step %d, want %d", c.name, got.Kind, c.want)
130			}
131		}
132		// The wait is the larger of the backoff and Retry-After (R17b, Y11).
133		st := dispatch.State{ID: "m", Attempts: 1}
134		if got := dispatch.Decide(st, dispatch.Outcome{Class: dispatch.ClassRetry, RetryAfter: 10 * time.Second}, cfg); got.Delay != 10*time.Second {
135			t.Errorf("Retry-After 10 s gives %v", got.Delay)
136		}
137		if got := dispatch.Decide(st, retry, cfg); got.Delay != dispatch.Backoff("m", 1, cfg.BackoffBase, cfg.BackoffCap) {
138			t.Errorf("no Retry-After gives %v", got.Delay)
139		}
140	}
141	
142	// D2: the slot interval is rounded up, so the rate never exceeds the limit.
143	func TestIntervalRoundsUp(t *testing.T) {
144		if got := dispatch.Interval(90); got != 11112*time.Microsecond {
145			t.Errorf("Interval(90) = %v", got)
146		}
147		if got := dispatch.Interval(100); got != 10*time.Millisecond {
148			t.Errorf("Interval(100) = %v", got)
149		}
150		s := dispatch.Slots{First: 30 * time.Millisecond, ExecDelay: 5 * time.Millisecond, Interval: 10 * time.Millisecond, N: 3}
151		if s.Offset(0) != 25*time.Millisecond || s.Offset(2) != 45*time.Millisecond {
152			t.Errorf("offsets %v %v", s.Offset(0), s.Offset(2))
153		}
154	}
155	
156	// D2, S37, R15d: a batch is never larger than the slots one lease can use:
157	// at a low rate a full batch would reserve slots it then gives back.
158	func TestBatchFitsTheLease(t *testing.T) {
159		cfg := dispatch.DefaultConfig()
160		for rate, want := range map[float64]int{100: 64, 90: 64, 3: 64, 2: 47, 1: 23} {
161			cfg.Rate = rate
162			if got := dispatch.BatchFor(cfg, dispatch.Interval(rate)); got != want {
163				t.Errorf("rate %v: batch %d, want %d", rate, got, want)
164			}
165		}
166		cfg.Rate, cfg.Lease = 1, 5*time.Second
167		if got := dispatch.BatchFor(cfg, dispatch.Interval(1)); got != 1 {
168			t.Errorf("a lease too short for one slot still leases one: %d", got)
169		}
170	}
171	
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
3	// BatchFor exposes batchFor to the tests.
4	var BatchFor = batchFor
5	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/dispatch/queue_test.go"
}
```

#### Araç sonucu

```
1	package dispatch_test
2	
3	import (
4		"context"
5		"encoding/json"
6		"net/http"
7		"net/http/httptest"
8		"slices"
9		"strings"
10		"sync"
11		"testing"
12		"time"
13		"unicode/utf8"
14	
15		"scc/internal/dispatch"
16		"scc/internal/provider"
17		"scc/internal/testdb"
18		"scc/internal/testkit"
19	)
20	
21	// smsCampaign queues the sample audience on SMS (no worker runs).
22	func smsCampaign(t *testing.T) (*testdb.DB, string) {
23		t.Helper()
24		d := testdb.Seeded(t)
25		s := testkit.StartStack(t, d.App, testkit.Options{})
26		return d, testkit.SendingCampaign(t, s, []string{"sms"}, testkit.SampleRule)
27	}
28	
29	func count(t *testing.T, d *testdb.DB, sql string, args ...any) int {
30		t.Helper()
31		var n int
32		if err := d.Admin.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
33			t.Fatal(err)
34		}
35		return n
36	}
37	
38	func ids(ms []dispatch.Leased) []string {
39		out := make([]string, len(ms))
40		for i, m := range ms {
41			out[i] = m.ID
42		}
43		return out
44	}
45	
46	const (
47		tokenA = "00000000-0000-4000-8000-00000000000a"
48		tokenB = "00000000-0000-4000-8000-00000000000b"
49		tokenC = "00000000-0000-4000-8000-00000000000c"
50	)
51	
52	// D1, S17, S38: two workers lease disjoint messages; a lease that expired is
53	// taken again and counted as a crash, capped at 5 without stopping the lease.
54	func TestLeaseIsExclusiveAndCountsCrashes(t *testing.T) {
55		d, _ := smsCampaign(t)
56		ctx := context.Background()
57		total := count(t, d, `SELECT count(*) FROM messages`)
58		var (
59			wg   sync.WaitGroup
60			a, b []dispatch.Leased
61			ea   error
62			eb   error
63		)
64		wg.Add(2)
65		go func() { defer wg.Done(); a, ea = dispatch.Lease(ctx, d.App, "sms", 100, tokenA, 30*time.Second) }()
66		go func() { defer wg.Done(); b, eb = dispatch.Lease(ctx, d.App, "sms", 100, tokenB, 30*time.Second) }()
67		wg.Wait()
68		if ea != nil || eb != nil {
69			t.Fatal(ea, eb)
70		}
71		all := append(ids(a), ids(b)...)
72		slices.Sort(all)
73		if len(all) != total || len(slices.Compact(all)) != total {
74			t.Fatalf("leased %d (%d distinct) of %d", len(a)+len(b), len(slices.Compact(all)), total)
75		}
76		if m := a[0]; m.Attempts != 0 || m.CrashCount != 0 || m.LeaseLeft < 29*time.Second || m.SinceFirst != nil || m.Address == "" {
77			t.Fatalf("leased message %+v", m)
78		}
79		if again, _ := dispatch.Lease(ctx, d.App, "sms", 100, tokenC, 30*time.Second); len(again) != 0 {
80			t.Fatalf("%d leased twice", len(again))
81		}
82		if _, err := d.Admin.Exec(ctx, `UPDATE messages SET crash_count = 5 WHERE id = $1`, a[0].ID); err != nil {
83			t.Fatal(err)
84		}
85		d.Advance(t, 31*time.Second)
86		relet, err := dispatch.Lease(ctx, d.App, "sms", 1000, tokenC, 30*time.Second)
87		if err != nil || len(relet) != total {
88			t.Fatalf("relet %d of %d: %v", len(relet), total, err)
89		}
90		for _, m := range relet {
91			want := 1
92			if m.ID == a[0].ID {
93				want = 5
94			}
95			if m.CrashCount != want || !m.Ambiguous {
96				t.Fatalf("relet %s: crash %d ambiguous %v, want %d", m.ID, m.CrashCount, m.Ambiguous, want)
97			}
98		}
99	}
100	
101	// D1, S20: a clean release gives the message back as it was; the counters do
102	// not move.
103	func TestCleanReleaseRestoresState(t *testing.T) {
104		d, _ := smsCampaign(t)
105		ctx := context.Background()
106		got, err := dispatch.Lease(ctx, d.App, "sms", 10, tokenA, 30*time.Second)
107		if err != nil || len(got) != 10 {
108			t.Fatalf("lease: %d %v", len(got), err)
109		}
110		if _, err := d.Admin.Exec(ctx, `UPDATE messages SET attempts = 2, first_attempt_at = clock.app_now() WHERE id = $1`, got[0].ID); err != nil {
111			t.Fatal(err)
112		}
113		if err := dispatch.Release(ctx, d.App, tokenA, ids(got)); err != nil {
114			t.Fatal(err)
115		}
116		if n := count(t, d, `SELECT count(*) FROM messages WHERE id = ANY($1::uuid[]) AND lease_token IS NULL
117			AND status = CASE WHEN attempts = 0 THEN 'pending' ELSE 'retry' END AND crash_count = 0`, ids(got)); n != 10 {
118			t.Fatalf("%d of 10 released cleanly", n)
119		}
120		if n := count(t, d, `SELECT count(*) FROM messages WHERE id = $1 AND status = 'retry' AND attempts = 2`, got[0].ID); n != 1 {
121			t.Fatal("a message with attempts did not go back to retry")
122		}
123	}
124	
125	// S15, R17d: only the lease's token writes a result, together with the
126	// attempt's record.
127	func TestStaleTokenCannotWrite(t *testing.T) {
128		d, _ := smsCampaign(t)
129		ctx := context.Background()
130		got, err := dispatch.Lease(ctx, d.App, "sms", 1, tokenA, 30*time.Second)
131		if err != nil || len(got) != 1 {
132			t.Fatalf("lease: %v", err)
133		}
134		f := dispatch.Finish{ID: got[0].ID, Token: tokenB, Status: dispatch.Sent, Attempted: true, ProviderID: "pm_1",
135			Since: 300 * time.Millisecond, Latency: 280 * time.Millisecond, HTTPStatus: 200, Outcome: "accepted"}
136		if ok, err := dispatch.Apply(ctx, d.App, f); ok || err != nil {
137			t.Fatalf("stale token wrote: %v %v", ok, err)
138		}
139		if n := count(t, d, `SELECT count(*) FROM send_attempts`); n != 0 {
140			t.Fatalf("%d attempts recorded for a stale token", n)
141		}
142		f.Token = tokenA
143		if ok, err := dispatch.Apply(ctx, d.App, f); !ok || err != nil {
144			t.Fatalf("the lease could not write: %v %v", ok, err)
145		}
146		if n := count(t, d, `SELECT count(*) FROM messages WHERE id = $1 AND status = 'sent' AND attempts = 1
147			AND provider_message_id = 'pm_1' AND sent_at IS NOT NULL AND first_attempt_at IS NOT NULL AND lease_token IS NULL`, got[0].ID); n != 1 {
148			t.Fatal("the result is not written")
149		}
150		if n := count(t, d, `SELECT count(*) FROM send_attempts WHERE message_id = $1 AND attempt = 1 AND outcome = 'accepted'
151			AND http_status = 200 AND latency_ms = 280 AND started_at < created_at`, got[0].ID); n != 1 {
152			t.Fatal("the attempt is not recorded")
153		}
154	}
155	
156	// D2: slots of a channel never come closer than the interval, whichever
157	// worker took them.
158	func TestSlotsAreSpaced(t *testing.T) {
159		d := testdb.Seeded(t)
160		ctx := context.Background()
161		interval := 4 * time.Millisecond
162		var (
163			mu    sync.Mutex
164			times []time.Time
165			wg    sync.WaitGroup
166		)
167		for w := 0; w < 2; w++ {
168			wg.Add(1)
169			go func() {
170				defer wg.Done()
171				for i := 0; i < 10; i++ {
172					s, err := dispatch.Reserve(ctx, d.App, "sms", 5, interval)
173					if err != nil || s.N != 5 || s.Interval != interval {
174						t.Errorf("reserve: %+v %v", s, err)
175						return
176					}
177					mu.Lock()
178					for k := 0; k < s.N; k++ {
179						times = append(times, s.Start.Add(time.Duration(k)*interval))
180					}
181					mu.Unlock()
182				}
183			}()
184		}
185		wg.Wait()
186		slices.SortFunc(times, func(a, b time.Time) int { return a.Compare(b) })
187		if len(times) != 100 {
188			t.Fatalf("%d slots", len(times))
189		}
190		for i := 1; i < len(times); i++ {
191			if gap := times[i].Sub(times[i-1]); gap < interval {
192				t.Fatalf("slots %d and %d are %v apart", i-1, i, gap)
193			}
194		}
195	}
196	
197	// R6c, S36, D3, S21: preparing re-checks consent and contact, renders a
198	// message once and sends the same bytes on every attempt.
199	func TestPrepareSkipsAndRendersOnce(t *testing.T) {
200		d, _ := smsCampaign(t)
201		ctx := context.Background()
202		rc := dispatch.RenderConfig{PublicBaseURL: "http://127.0.0.1:8088", UnsubscribeKey: testkit.TestUnsubscribeKey}
203		batch, err := dispatch.Lease(ctx, d.App, "sms", 1000, tokenA, 30*time.Second)
204		if err != nil || len(batch) < 3 {
205			t.Fatalf("lease: %d %v", len(batch), err)
206		}
207		revoked, noPhone := batch[0].UserID, batch[1].UserID
208		if _, err := d.Admin.Exec(ctx, `UPDATE users SET sms_consent = false WHERE id = $1`, revoked); err != nil {
209			t.Fatal(err)
210		}
211		if _, err := d.Admin.Exec(ctx, `UPDATE users SET phone_e164 = NULL WHERE id = $1`, noPhone); err != nil {
212			t.Fatal(err)
213		}
214		ready, poison, err := dispatch.Prepare(ctx, d.App, tokenA, batch, rc)
215		if err != nil || len(poison) != 0 || len(ready) != len(batch)-2 {
216			t.Fatalf("prepare: %d ready, %d poison, %v", len(ready), len(poison), err)
217		}
218		if n := count(t, d, `SELECT count(*) FROM messages WHERE (user_id = $1 AND status = 'skipped' AND reason = 'no_consent')
219			OR (user_id = $2 AND status = 'skipped' AND reason = 'invalid_contact')`, revoked, noPhone); n != 2 {
220			t.Fatal("the withdrawn recipients are not skipped")
221		}
222		first := map[string]string{}
223		for _, r := range ready {
224			var p struct{ To, Text string }
225			if err := json.Unmarshal(r.Payload, &p); err != nil || p.To != r.Address || p.Text == "" || strings.Contains(p.Text, "{{") {
226				t.Fatalf("payload %s: %v", r.Payload, err)
227			}
228			first[r.ID] = string(r.Payload)
229		}
230		if n := count(t, d, `SELECT count(*) FROM messages WHERE id = ANY($1::uuid[]) AND rendered ? 'text'`, ids(batch[2:])); n != len(ready) {
231			t.Fatalf("%d of %d rendered and stored", n, len(ready))
232		}
233		// A name changed after the first render does not change what goes out.
234		if _, err := d.Admin.Exec(ctx, `UPDATE users SET first_name = 'Başka'`); err != nil {
235			t.Fatal(err)
236		}
237		if err := dispatch.Release(ctx, d.App, tokenA, ids(batch)); err != nil {
238			t.Fatal(err)
239		}
240		again, err := dispatch.Lease(ctx, d.App, "sms", 1000, tokenB, 30*time.Second)
241		if err != nil {
242			t.Fatal(err)
243		}
244		ready, _, err = dispatch.Prepare(ctx, d.App, tokenB, again, rc)
245		if err != nil {
246			t.Fatal(err)
247		}
248		for _, r := range ready {
249			if first[r.ID] != string(r.Payload) {
250				t.Fatalf("%s: other bytes on the next attempt:\n%s\n%s", r.ID, first[r.ID], r.Payload)
251			}
252		}
253	}
254	
255	// D4, S28: a message that ran out after an ambiguous attempt is settled by
256	// the provider's record of its key. A withdrawn recipient's message with no
257	// record is a skip, not a failure. Only the provider's own "not_found"
258	// means no record: any other 404 is an unknown outcome.
259	func TestResolveMapsTheProviderRecord(t *testing.T) {
260		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
261			switch strings.TrimPrefix(r.URL.Path, "/v1/messages/") {
262			case "accepted":
263				_, _ = w.Write([]byte(`{"status":"accepted","id":"pm_7"}`))
264			case "processing":
265				_, _ = w.Write([]byte(`{"status":"processing"}`))
266			case "broken":
267				w.WriteHeader(http.StatusInternalServerError)
268			case "lost":
269				w.WriteHeader(http.StatusNotFound)
270				_, _ = w.Write([]byte(`<html>not here</html>`))
271			default:
272				w.WriteHeader(http.StatusNotFound)
273				_, _ = w.Write([]byte(`{"status":"not_found"}`))
274			}
275		}))
276		defer srv.Close()
277		p := provider.New(srv.URL, time.Second)
278		for _, c := range []struct {
279			key, skip string
280			want      [3]string
281		}{
282			{"accepted", "", [3]string{string(dispatch.Sent), "", "pm_7"}},
283			{"missing", "", [3]string{string(dispatch.Failed), "exhausted", ""}},
284			{"processing", "", [3]string{string(dispatch.Failed), "outcome_unknown", ""}},
285			{"broken", "", [3]string{string(dispatch.Failed), "outcome_unknown", ""}},
286			{"lost", "", [3]string{string(dispatch.Failed), "outcome_unknown", ""}},
287			{"accepted", "no_consent", [3]string{string(dispatch.Sent), "", "pm_7"}},
288			{"missing", "no_consent", [3]string{string(dispatch.Skipped), "no_consent", ""}},
289			{"missing", "invalid_contact", [3]string{string(dispatch.Skipped), "invalid_contact", ""}},
290			{"processing", "no_consent", [3]string{string(dispatch.Failed), "outcome_unknown", ""}},
291		} {
292			s, reason, id := dispatch.Resolve(context.Background(), p, c.key, c.skip)
293			if string(s) != c.want[0] || reason != c.want[1] || id != c.want[2] {
294				t.Errorf("%s (skip %q): %s %s %s, want %v", c.key, c.skip, s, reason, id, c.want)
295			}
296		}
297	}
298	
299	// D4, R6c, D24: a recipient who withdraws after an attempt that may have
300	// been accepted is not sent to again, but the message does not end as a skip
301	// on its own: it is settled by the provider's record of its key. Without an
302	// earlier ambiguous attempt it is a plain skip.
303	func TestPrepareSettlesAWithdrawalAfterAnAmbiguousAttempt(t *testing.T) {
304		d, _ := smsCampaign(t)
305		ctx := context.Background()
306		rc := dispatch.RenderConfig{PublicBaseURL: "http://127.0.0.1:8088", UnsubscribeKey: testkit.TestUnsubscribeKey}
307		var ambiguous, plain string
308		if err := d.Admin.QueryRow(ctx, `SELECT (array_agg(id::text ORDER BY id))[1], (array_agg(id::text ORDER BY id))[2]
309			FROM messages`).Scan(&ambiguous, &plain); err != nil {
310			t.Fatal(err)
311		}
312		// The first had an attempt whose answer never came.
313		if _, err := d.Admin.Exec(ctx, `UPDATE messages SET status = 'retry', attempts = 1, ambiguous = true,
314			first_attempt_at = clock.app_now(), next_attempt_at = clock.app_now() WHERE id = $1`, ambiguous); err != nil {
315			t.Fatal(err)
316		}
317		if _, err := d.Admin.Exec(ctx, `UPDATE users SET sms_consent = false
318			WHERE id IN (SELECT user_id FROM messages WHERE id = ANY($1::uuid[]))`, []string{ambiguous, plain}); err != nil {
319			t.Fatal(err)
320		}
321		batch, err := dispatch.Lease(ctx, d.App, "sms", 1000, tokenA, 30*time.Second)
322		if err != nil {
323			t.Fatal(err)
324		}
325		ready, settle, err := dispatch.Prepare(ctx, d.App, tokenA, batch, rc)
326		if err != nil {
327			t.Fatal(err)
328		}
329		for _, r := range ready {
330			if r.ID == ambiguous || r.ID == plain {
331				t.Fatalf("%s is sent although its recipient withdrew", r.ID)
332			}
333		}
334		if len(settle) != 1 || settle[0].ID != ambiguous || settle[0].Skip != "no_consent" {
335			t.Fatalf("settle %+v, want the ambiguous message with skip no_consent", settle)
336		}
337		if n := count(t, d, `SELECT count(*) FROM messages WHERE id = $1 AND status = 'in_flight' AND lease_token = $2::uuid`,
338			ambiguous, tokenA); n != 1 {
339			t.Fatal("the ambiguous message was ended without asking the provider")
340		}
341		if n := count(t, d, `SELECT count(*) FROM messages WHERE id = $1 AND status = 'skipped' AND reason = 'no_consent'`, plain); n != 1 {
342			t.Fatal("the plain withdrawal is not skipped")
343		}
344	}
345	
346	// Y4: a text that does not fit even with the fallback value fails as
347	// render_limit and is never sent; the rest goes out within 160.
348	func TestPrepareFailsWhatCannotFit(t *testing.T) {
349		d, id := smsCampaign(t)
350		ctx := context.Background()
351		rc := dispatch.RenderConfig{PublicBaseURL: "http://127.0.0.1:8088", UnsubscribeKey: testkit.TestUnsubscribeKey}
352		// 150 code points before the name: a name longer than 10 does not fit,
353		// nor does the fallback (18).
354		if _, err := d.Admin.Exec(ctx, `UPDATE content_versions SET sms_text = repeat('ş', 150) || '{{first_name}}'
355			WHERE id = (SELECT content_version_id FROM messages WHERE campaign_id = $1 LIMIT 1)`, id); err != nil {
356			t.Fatal(err)
357		}
358		batch, err := dispatch.Lease(ctx, d.App, "sms", 1000, tokenA, 30*time.Second)
359		if err != nil {
360			t.Fatal(err)
361		}
362		ready, _, err := dispatch.Prepare(ctx, d.App, tokenA, batch, rc)
363		if err != nil {
364			t.Fatal(err)
365		}
366		for _, r := range ready {
367			var p struct{ Text string }
368			if err := json.Unmarshal(r.Payload, &p); err != nil || utf8.RuneCountInString(p.Text) > 160 {
369				t.Fatalf("%s: %d code points: %v", r.ID, utf8.RuneCountInString(p.Text), err)
370			}
371		}
372		failed := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'failed'
373			AND reason = 'render_limit' AND rendered IS NULL AND lease_token IS NULL AND attempts = 0`, id)
374		if failed == 0 || len(ready) == 0 || len(ready)+failed != len(batch) {
375			t.Fatalf("%d render_limit and %d ready of %d", failed, len(ready), len(batch))
376		}
377		if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND char_length(vars->>'first_name') > 10
378			AND status <> 'failed'`, id); n != 0 {
379			t.Fatalf("%d messages with a name longer than 10 were not failed", n)
380		}
381	}
382	
383	// D8, R34a, R34c: every write of a message follows the transition table. A
384	// result can only take a leased message to sent, retry, failed or skipped;
385	// a lease takes pending and retry messages and expired leases only; nothing
386	// moves a finished message.
387	func TestMessageWritesFollowTheTable(t *testing.T) {
388		d, _ := smsCampaign(t)
389		ctx := context.Background()
390		batch, err := dispatch.Lease(ctx, d.App, "sms", 6, tokenA, 30*time.Second)
391		if err != nil || len(batch) != 6 {
392			t.Fatalf("lease: %d %v", len(batch), err)
393		}
394		for _, s := range []dispatch.Status{dispatch.Pending, dispatch.InFlight, "bogus"} {
395			if ok, err := dispatch.Apply(ctx, d.App, dispatch.Finish{ID: batch[0].ID, Token: tokenA, Status: s, Reason: "rejected", Attempted: true}); ok || err == nil {
396				t.Fatalf("a result wrote %s (%v, %v)", s, ok, err)
397			}
398		}
399		if n := count(t, d, `SELECT count(*) FROM messages WHERE id = $1 AND status = 'in_flight' AND attempts = 0`, batch[0].ID); n != 1 {
400			t.Fatal("a refused result changed the message")
401		}
402		results := []dispatch.Finish{
403			{Status: dispatch.Sent, ProviderID: "pm_1", Attempted: true, Outcome: "accepted"},
404			{Status: dispatch.Retry, Delay: time.Second, Attempted: true, Outcome: "retryable"},
405			{Status: dispatch.Failed, Reason: "rejected", Attempted: true, Outcome: "rejected"},
406			{Status: dispatch.Skipped, Reason: "no_consent"},
407		}
408		for i, f := range results {
409			f.ID, f.Token = batch[i].ID, tokenA
410			if ok, err := dispatch.Apply(ctx, d.App, f); !ok || err != nil {
411				t.Fatalf("%s: %v %v", f.Status, ok, err)
412			}
413			if n := count(t, d, `SELECT count(*) FROM messages WHERE id = $1 AND status = $2 AND lease_token IS NULL`, f.ID, string(f.Status)); n != 1 {
414				t.Fatalf("%s not written", f.Status)
415			}
416			if ok, _ := dispatch.Apply(ctx, d.App, f); ok {
417				t.Fatalf("%s written twice", f.Status)
418			}
419		}
420		if err := dispatch.Release(ctx, d.App, tokenA, []string{batch[0].ID, batch[1].ID, batch[2].ID, batch[3].ID, batch[4].ID}); err != nil {
421			t.Fatal(err)
422		}
423		if n := count(t, d, `SELECT count(*) FROM messages WHERE id = $1 AND status = 'pending'`, batch[4].ID); n != 1 {
424			t.Fatal("a clean release did not give the message back")
425		}
426		for i, want := range []string{"sent", "retry", "failed", "skipped"} {
427			if n := count(t, d, `SELECT count(*) FROM messages WHERE id = $1 AND status = $2`, batch[i].ID, want); n != 1 {
428				t.Fatalf("a release moved a %s message", want)
429			}
430		}
431		// After the lease expired: the retry, the pending and the expired lease
432		// are leased again; sent, failed and skipped never.
433		d.Advance(t, 31*time.Second)
434		again, err := dispatch.Lease(ctx, d.App, "sms", 1000, tokenB, 30*time.Second)
435		if err != nil {
436			t.Fatal(err)
437		}
438		got := map[string]bool{}
439		for _, m := range again {
440			got[m.ID] = true
441		}
442		for i, want := range []bool{false, true, false, false, true, true} {
443			if got[batch[i].ID] != want {
444				t.Fatalf("message %d leased again: %v, want %v", i, got[batch[i].ID], want)
445			}
446		}
447	}
448	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/worker/worker_test.go"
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
85		}
86		return cs
87	}
88	
89	// R17f: N failures, refused or not, then success: sent after N+1 attempts,
90	// every attempt recorded.
91	func TestRetryUntilSent(t *testing.T) {
92		d := testdb.Seeded(t)
93		plan := func(key string, attempt int) mockprovider.Fault {
94			if attempt <= 2 {
95				return mockprovider.Fault5xx
96			}
97			return mockprovider.FaultNone
98		}
99		s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(plan), Dispatch: fast, FastForward: true})
100		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
101		if st := waitDone(t, d, id, 30*time.Second); st != "completed" {
102			t.Fatalf("status %s", st)
103		}
104		if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND (status <> 'sent' OR attempts <> 3)`, id); n != 0 {
105			t.Fatalf("%d messages not sent at the third attempt", n)
106		}
107		cs := check(t, d, id)
108		if cs[0].Attempts != 3*cs[0].Total {
109			t.Fatalf("%d attempts recorded for %d messages", cs[0].Attempts, cs[0].Total)
110		}
111	}
112	
113	// R17f, R35f: a provider that always fails: failed(exhausted) at the sixth
114	// attempt, the campaign completes with failures; nothing loops.
115	func TestPermanentFailureStopsAtSix(t *testing.T) {
116		d := testdb.Seeded(t)
117		plan := func(string, int) mockprovider.Fault { return mockprovider.Fault5xx }
118		s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(plan), Dispatch: fast, FastForward: true})
119		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
120		if st := waitDone(t, d, id, 60*time.Second); st != "completed_with_failures" {
121			t.Fatalf("status %s", st)
122		}
123		if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1
124			AND NOT (status = 'failed' AND reason = 'exhausted' AND attempts = 6)`, id); n != 0 {
125			t.Fatalf("%d messages not failed(exhausted) at six", n)
126		}
127	}
128	
129	// R17b, Y11: after a 429 the next attempt waits at least Retry-After.
130	func TestRetryAfterIsHonored(t *testing.T) {
131		d := testdb.Seeded(t)
132		plan := func(key string, attempt int) mockprovider.Fault {
133			if attempt == 1 {
134				return mockprovider.Fault429
135			}
136			return mockprovider.FaultNone
137		}
138		s := testkit.StartFullStack(t, d, testkit.FullOptions{
139			Provider: func() mockprovider.Config { c := scripted(plan); c.RetryAfter = 20 * time.Second; return c }(),
140			Dispatch: fast, FastForward: true,
141		})
142		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
143		if st := waitDone(t, d, id, 30*time.Second); st != "completed" {
144			t.Fatalf("status %s", st)
145		}
146		if n := count(t, d, `SELECT count(*) FROM send_attempts a JOIN send_attempts b ON b.message_id = a.message_id AND b.attempt = 2
147			WHERE a.campaign_id = $1 AND a.attempt = 1 AND b.started_at - a.started_at < interval '20 seconds'`, id); n != 0 {
148			t.Fatalf("%d messages retried before Retry-After", n)
149		}
150		if n := count(t, d, `SELECT count(*) FROM send_attempts WHERE campaign_id = $1 AND attempt = 1 AND http_status = 429`, id); n == 0 {
151			t.Fatal("no 429 at all")
152		}
153	}
154	
155	// D4, S23, S28: an answer that never comes after the provider accepted: the
156	// retries are ambiguous, and when they run out the provider's record decides:
157	// sent, accepted once.
158	func TestAmbiguousOutcomeResolution(t *testing.T) {
159		d := testdb.Seeded(t)
160		plan := func(string, int) mockprovider.Fault { return mockprovider.FaultTimeout }
161		s := testkit.StartFullStack(t, d, testkit.FullOptions{
162			Provider: func() mockprovider.Config { c := scripted(plan); c.HoldMax = time.Second; return c }(),
163			Dispatch: fastTimeout, FastForward: true,
164		})
165		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, `{"conditions":[{"field":"city","op":"in","values":["trabzon"]},
166			{"field":"purchase_count","op":"gte","value":1,"window_days":30}]}`)
167		if st := waitDone(t, d, id, 60*time.Second); st != "completed" {
168			t.Fatalf("status %s", st)
169		}
170		if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1
171			AND NOT (status = 'sent' AND attempts = 6 AND ambiguous)`, id); n != 0 {
172			t.Fatalf("%d messages not settled as sent after six ambiguous attempts", n)
173		}
174		check(t, d, id)
175	}
176	
177	// D4, S27: a different body under a key the provider already accepted is our
178	// bug: failed(payload_mismatch), never retried.
179	func TestPayloadMismatchIsOurError(t *testing.T) {
180		d := testdb.Seeded(t)
181		s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(nil), Dispatch: fast, NoWorker: true})
182		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
183		ctx := context.Background()
184		if _, err := d.Admin.Exec(ctx, `INSERT INTO mock_provider.reservations
185			(key, channel, payload_hash, reservation_token, status, reserved_at, to_address, payload, provider_message_id, accepted_at)
186			SELECT id::text, 'sms', sha256('other'::bytea), gen_random_uuid(), 'accepted', clock.app_now(), address_norm, '{}', 'pm_x', clock.app_now()
187			FROM messages WHERE campaign_id = $1 ORDER BY id LIMIT 1`, id); err != nil {
188			t.Fatal(err)
189		}
190		s2 := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(nil), Dispatch: fast})
191		_ = s2
192		if st := waitDone(t, d, id, 30*time.Second); st != "completed_with_failures" {
193			t.Fatalf("status %s", st)
194		}
195		if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'failed'
196			AND reason = 'payload_mismatch' AND attempts = 1`, id); n != 1 {
197			t.Fatalf("%d payload mismatches", n)
198		}
199	}
200	
201	// R35a, S19: on shutdown the worker stops leasing, lets the requests in
202	// flight finish and gives the waiting messages back as they were.
203	func TestShutdownReleasesWaitingMessages(t *testing.T) {
204		d := testdb.Seeded(t)
205		s := testkit.StartFullStack(t, d, testkit.FullOptions{Dispatch: func(c *dispatch.Config) { c.Rate = 20 }})
206		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
207		waitCount(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'sent'`, id)
208		s.StopWorker()
209		if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'in_flight'`, id); n != 0 {
210			t.Fatalf("%d messages left in flight", n)
211		}
212		sent := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'sent'`, id)
213		back := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'pending' AND attempts = 0 AND crash_count = 0`, id)
214		total := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1`, id)
215		if sent == 0 || sent+back != total {
216			t.Fatalf("sent %d, back %d, total %d", sent, back, total)
217		}
218	}
219	
220	// R15a, R15b, Y10: two workers share one limit per channel: the provider
221	// never sees more than rate+1 requests in any 1 s window and never says
222	// "too fast".
223	func TestTwoWorkersShareTheLimit(t *testing.T) {
224		d := testdb.Seeded(t)
225		slow := func(c *dispatch.Config) { c.Rate, c.Batch, c.MaxOutstanding = 20, 4, 8 }
226		s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: mockprovider.Config{RateLimit: 22}, Dispatch: slow, Workers: 2})
227		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, `{"conditions":[{"field":"city","op":"in","values":["trabzon"]},
228			{"field":"purchase_count","op":"gte","value":1,"window_days":30}]}`)
229		if st := waitDone(t, d, id, 30*time.Second); st != "completed" {
230			t.Fatalf("status %s", st)
231		}
232		for _, c := range check(t, d, id) {
233			if c.Peak > 21 || c.Total < 20 {
234				t.Fatalf("peak %d for %d messages at 20/s", c.Peak, c.Total)
235			}
236		}
237	}
238	
239	// D4, R6c, D24: the recipients withdraw while their first attempt is lost
240	// after the provider accepted it. They are not sent to again, and what the
241	// provider accepted counts as sent: the dashboard and the provider agree.
242	func TestWithdrawalAfterAnAmbiguousAttemptKeepsTheProviderRecord(t *testing.T) {
243		d := testdb.Seeded(t)
244		var once sync.Once
245		plan := func(key string, attempt int) mockprovider.Fault {
246			once.Do(func() {
247				if _, err := d.Admin.Exec(context.Background(), `UPDATE users SET sms_consent = false WHERE city_code = 'istanbul'`); err != nil {
248					t.Error(err)
249				}
250			})
251			if attempt == 1 {
252				return mockprovider.FaultTimeout
253			}
254			return mockprovider.FaultNone
255		}
256		s := testkit.StartFullStack(t, d, testkit.FullOptions{
257			Provider: func() mockprovider.Config { c := scripted(plan); c.HoldMax = time.Second; return c }(),
258			Dispatch: fastTimeout, FastForward: true,
259		})
260		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
261		if st := waitDone(t, d, id, 60*time.Second); st != "completed" {
262			t.Fatalf("status %s", st)
263		}
264		check(t, d, id)
265		if n := count(t, d, `SELECT count(*) FROM (SELECT key FROM mock_provider.request_log GROUP BY key HAVING count(*) > 1) k`); n != 0 {
266			t.Fatalf("%d keys sent again after the recipient withdrew", n)
267		}
268		sent := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'sent' AND ambiguous AND attempts = 1`, id)
269		skipped := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'skipped' AND reason = 'no_consent'`, id)
270		if sent == 0 || skipped == 0 || sent+skipped != count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1`, id) {
271			t.Fatalf("sent %d, skipped %d", sent, skipped)
272		}
273	}
274	
275	// D1, D4, S38: a message that crashed five times while in flight is not sent
276	// again: the provider's record of its key settles it, and no attempt is
277	// counted.
278	func TestCrashedTooOftenIsNotSentAgain(t *testing.T) {
279		d := testdb.Seeded(t)
280		s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(nil), Dispatch: fast, NoWorker: true})
281		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
282		ctx := context.Background()
283		var accepted, unknown string
284		if err := d.Admin.QueryRow(ctx, `SELECT (array_agg(id::text ORDER BY id))[1], (array_agg(id::text ORDER BY id))[2]
285			FROM messages WHERE campaign_id = $1`, id).Scan(&accepted, &unknown); err != nil {
286			t.Fatal(err)
287		}
288		both := []string{accepted, unknown}
289		// Both were in flight four times when a worker died; the provider has
290		// the first one.
291		if _, err := d.Admin.Exec(ctx, `UPDATE messages SET status = 'in_flight', lease_token = gen_random_uuid(),
292			crash_count = 4, attempts = 1, ambiguous = true, first_attempt_at = clock.app_now(),
293			next_attempt_at = clock.app_now() - interval '1 second' WHERE id = ANY($1::uuid[])`, both); err != nil {
294			t.Fatal(err)
295		}
296		if _, err := d.Admin.Exec(ctx, `INSERT INTO mock_provider.reservations
297			(key, channel, payload_hash, reservation_token, status, reserved_at, to_address, payload, provider_message_id, accepted_at)
298			SELECT id::text, 'sms', sha256('x'::bytea), gen_random_uuid(), 'accepted', clock.app_now(), address_norm, '{}', 'pm_crashed', clock.app_now()
299			FROM messages WHERE id = $1`, accepted); err != nil {
300			t.Fatal(err)
301		}
302		_ = testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(nil), Dispatch: fast})
303		if st := waitDone(t, d, id, 30*time.Second); st != "completed_with_failures" {
304			t.Fatalf("status %s", st)
305		}
306		if n := count(t, d, `SELECT count(*) FROM messages WHERE id = $1 AND status = 'sent'
307			AND provider_message_id = 'pm_crashed' AND attempts = 1 AND crash_count = 5`, accepted); n != 1 {
308			t.Fatal("the accepted message is not settled as sent")
309		}
310		if n := count(t, d, `SELECT count(*) FROM messages WHERE id = $1 AND status = 'failed'
311			AND reason = 'exhausted' AND attempts = 1`, unknown); n != 1 {
312			t.Fatal("the message the provider does not know is not failed(exhausted)")
313		}
314		if n := count(t, d, `SELECT count(*) FROM mock_provider.request_log WHERE key = ANY($1)`, both); n != 0 {
315			t.Fatalf("%d requests for messages that crashed too often", n)
316		}
317		if n := count(t, d, `SELECT count(*) FROM send_attempts WHERE message_id = ANY($1::uuid[])`, both); n != 0 {
318			t.Fatalf("%d attempts recorded for them", n)
319		}
320	}
321	
322	// R17c, D4: a request the provider rejects is not retried: failed(rejected)
323	// after one attempt, recorded once.
324	func TestRejectionIsNotRetried(t *testing.T) {
325		d := testdb.Seeded(t)
326		plan := func(string, int) mockprovider.Fault { return mockprovider.FaultReject }
327		s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(plan), Dispatch: fast})
328		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
329		if st := waitDone(t, d, id, 30*time.Second); st != "completed_with_failures" {
330			t.Fatalf("status %s", st)
331		}
332		total := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1`, id)
333		if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1
334			AND status = 'failed' AND reason = 'rejected' AND attempts = 1`, id); n != total {
335			t.Fatalf("%d of %d failed(rejected) at the first attempt", n, total)
336		}
337		if n := count(t, d, `SELECT count(*) FROM send_attempts WHERE campaign_id = $1 AND outcome = 'rejected' AND http_status = 422`, id); n != total {
338			t.Fatalf("%d rejections recorded for %d messages", n, total)
339		}
340		check(t, d, id)
341	}
342	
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

### Araç çağrısı: Grep

```
{
 "pattern": "func \\(d \\*DB\\) (FastForwardOnce|Advance)",
 "path": "~/Desktop/case_study_claude/backend/internal/testdb/testdb.go",
 "output_mode": "content",
 "-A": 40
}
```

#### Araç sonucu

```
127:func (d *DB) Advance(t testing.TB, by time.Duration) {
128-	t.Helper()
129-	if _, err := d.Admin.Exec(context.Background(),
130-		"UPDATE clock.app_clock SET skew = skew + $1::bigint * interval '1 microsecond'", by.Microseconds()); err != nil {
131-		t.Fatalf("advance clock: %v", err)
132-	}
133-}
134-
135-func clone(t testing.TB, maint db.ConnInfo, template string) *DB {
136-	t.Helper()
137-	ctx := context.Background()
138-	name := uniqueName()
139-	admin := connect(t, maint, 2)
140-	if _, err := admin.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize()+" TEMPLATE "+template); err != nil {
141-		t.Fatalf("clone template: %v", err)
142-	}
143-	t.Cleanup(func() { dropDatabase(t, admin, name) })
144-
145-	d := &DB{Name: name, AdminInfo: maint.WithDatabase(name)}
146-	d.AppInfo = db.ConnInfo{Host: maint.Host, Port: maint.Port, Database: name, User: db.RoleApp, Password: AppPassword}
147-	d.MockInfo = db.ConnInfo{Host: maint.Host, Port: maint.Port, Database: name, User: db.RoleMock, Password: MockPassword}
148-	d.Admin = connect(t, d.AdminInfo, 4)
149-	if err := dbadmin.ApplyDatabaseGrants(ctx, d.Admin, name); err != nil {
150-		t.Fatalf("grants on clone: %v", err)
151-	}
152-	d.App = connect(t, d.AppInfo, 4)
153-	d.Mock = connect(t, d.MockInfo, 4)
154-	return d
155-}
156-
157-// Empty returns a fresh database without migrations, for migration tests.
158-// Roles exist cluster-wide once the template has been built.
159-func Empty(t testing.TB) *DB {
160-	t.Helper()
161-	maint := MaintenanceInfo(t)
162-	ctx := context.Background()
163-	templateOnce.Do(func() { templateErr = ensureTemplate(ctx, maint) })
164-	if templateErr != nil {
165-		t.Fatalf("test template: %v", templateErr)
166-	}
167-
--
384:func (d *DB) FastForwardOnce(max time.Duration) (time.Duration, error) {
385-	var us int64
386-	err := d.Admin.QueryRow(context.Background(), `WITH step AS (
387-		SELECT least($1::bigint * interval '1 microsecond',
388-		             greatest(interval '0', (SELECT min(next_attempt_at) FROM messages WHERE status = 'retry') - clock.app_now())) AS by
389-		WHERE NOT EXISTS (SELECT 1 FROM messages WHERE status = 'in_flight'))
390-		UPDATE clock.app_clock SET skew = skew + step.by FROM step
391-		WHERE id = 1 AND step.by > interval '0'
392-		RETURNING (extract(epoch FROM step.by) * 1e6)::bigint`, max.Microseconds()).Scan(&us)
393-	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
394-		return 0, err
395-	}
396-	return time.Duration(us) * time.Microsecond, nil
397-}
```

### Araç çağrısı: Grep

```
{
 "pattern": "func Test",
 "path": "~/Desktop/case_study_claude/backend/internal/api/approve_test.go",
 "output_mode": "content"
}
```

#### Araç sonucu

```
79:func TestApproveChecksTheCampaign(t *testing.T) {
101:func TestApproveNeedsTheWarningsAccepted(t *testing.T) {
133:func TestApproveRefusesAnEmptyAudience(t *testing.T) {
144:func TestApproveMeasuresTheCurrentAudience(t *testing.T) {
168:func TestApproveWhileGeneratingIsRefused(t *testing.T) {
192:func TestEditAfterApprovalDropsIt(t *testing.T) {
207:func TestApproveReplaysTheSameRequest(t *testing.T) {
222:func TestApproveReplayNeedsTheSameVersion(t *testing.T) {
236:func TestApproveAcceptsALongLinkWarning(t *testing.T) {
260:func TestApproveMeasuresTheNoteAfterNFC(t *testing.T) {
280:func TestSendNeedsAnApprovedCampaign(t *testing.T) {
298:func TestSendQueuesTheReachableAudience(t *testing.T) {
332:func TestSendAnswersBeforeTheMessagesExist(t *testing.T) {
364:func TestSendSkipsAClosedChannel(t *testing.T) {
391:func TestSendRollsBackAnEmptyAudience(t *testing.T) {
410:func TestParallelSendsMakeOneRun(t *testing.T) {
468:func TestSendOfTheWholeSeedIsQuick(t *testing.T) {
506:func TestDemoBriefAudience(t *testing.T) {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/approve_test.go",
 "offset": 280,
 "limit": 260
}
```

#### Araç sonucu

```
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

### Araç çağrısı: Grep

```
{
 "pattern": "last_error|address_norm|phone_e164|email_norm",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "glob": "!*_test.go",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/dispatch/classify.go:32:	Detail     string // short error text for last_error
backend/internal/dispatch/enqueue.go:51:		(id, campaign_id, user_id, channel, address_norm, content_version_id, vars, status, next_attempt_at,
backend/internal/dispatch/queue.go:47:	RETURNING m.id::text, m.campaign_id::text, m.user_id, m.channel, m.address_norm, m.content_version_id::text,
backend/internal/dispatch/results.go:61:			last_error = $10, updated_at = clock.app_now()
backend/internal/migrations/00002_seed_tables.sql:17:    email_norm    text,
backend/internal/migrations/00002_seed_tables.sql:19:    phone_e164    text,
backend/internal/migrations/00003_campaigns_and_queue.sql:140:    address_norm        text NOT NULL,
backend/internal/migrations/00003_campaigns_and_queue.sql:156:    last_error          text CHECK (char_length(last_error) <= 500),
backend/internal/migrations/00003_campaigns_and_queue.sql:161:    UNIQUE (campaign_id, channel, address_norm),
backend/internal/seed/load.go:80:	userCols := []string{"id", "first_name", "last_name", "email", "email_norm", "phone_raw", "phone_e164",
backend/internal/segment/compile.go:93:	{Name: "sms", Consent: "u.sms_consent", Address: "u.phone_e164"},
backend/internal/segment/compile.go:94:	{Name: "email", Consent: "u.email_consent", Address: "u.email_norm"},
backend/internal/segment/count.go:56:	sql := `WITH m AS (SELECT u.sms_consent, u.email_consent, u.phone_e164, u.email_norm FROM users u WHERE ` + where + `)
backend/internal/segment/count.go:59:       count(*) FILTER (WHERE sms_consent IS TRUE AND phone_e164 IS NULL),
backend/internal/segment/count.go:60:       count(*) FILTER (WHERE sms_consent IS TRUE AND phone_e164 IS NOT NULL),
backend/internal/segment/count.go:61:       count(DISTINCT phone_e164) FILTER (WHERE sms_consent IS TRUE),
backend/internal/segment/count.go:63:       count(*) FILTER (WHERE email_consent IS TRUE AND email_norm IS NULL),
backend/internal/segment/count.go:64:       count(*) FILTER (WHERE email_consent IS TRUE AND email_norm IS NOT NULL),
backend/internal/segment/count.go:65:       count(DISTINCT email_norm) FILTER (WHERE email_consent IS TRUE)
backend/internal/testkit/sample_brief.sql:19:SELECT (SELECT count(DISTINCT phone_e164) FROM matched WHERE sms_consent IS TRUE AND phone_e164 IS NOT NULL) AS sms,
backend/internal/testkit/sample_brief.sql:20:       (SELECT count(DISTINCT email_norm) FROM matched WHERE email_consent IS TRUE AND email_norm IS NOT NULL) AS email;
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

### Araç çağrısı: Grep

```
{
 "pattern": "psql|\\$\\(|:'",
 "path": "~/Desktop/case_study_claude/scripts/api-smoke.sh",
 "output_mode": "content"
}
```

#### Araç sonucu

```
5:# run with psql inside the postgres container, so the host parses no JSON.
16:root=$(cd "$(dirname "$0")/.." && pwd)
17:work=$(mktemp -d)
47:			-H 'Content-Type: application/json' -H "Idempotency-Key: $(newkey)" --data-binary "@$body" "$@" "$base$path"
51:psql_at() { docker compose exec -T postgres psql -U scc_migrator -d scc -AtqF ' ' -v ON_ERROR_STOP=1 "$@"; }
62:# sql <query> [name=value...]: runs a query read from stdin, so psql binds the
63:# values as variables (:'name'); no value is pasted into the SQL text.
71:	printf '%s\n' "$query" | psql_at "$@"
111:code=$(call GET /api/meta -)
120:code=$(call GET /api/meta - -H 'Host: evil.example')
122:code=$(call POST /api/campaigns "$work/create.json" -H 'Origin: http://evil.example')
124:code=$(curl -sS --max-time 20 -o "$work/out" -w '%{http_code}' -X POST -H 'Content-Type: text/plain' \
125:	-H "Idempotency-Key: $(newkey)" --data-binary "@$work/create.json" "$base/api/campaigns")
127:code=$(curl -sS --max-time 20 -o "$work/out" -w '%{http_code}' -X POST -H 'Content-Type: application/json' \
132:code=$(call POST /api/campaigns "$work/create.json")
133:id=$(tr -d '\r' <"$work/headers" | sed -n 's#^[Ll]ocation: /api/campaigns/\([0-9a-f-]\{36\}\)$#\1#p')
141:code=$(call GET "/api/campaigns/$id" -)
143:code=$(call PATCH "/api/campaigns/$id" "$work/patch.json" -H 'If-Match: "1"')
145:code=$(call PATCH "/api/campaigns/$id" "$work/patch.json" -H 'If-Match: "1"')
150:want=$(psql_at <"$root/backend/internal/testkit/sample_brief.sql")
151:latest="FROM segment_versions WHERE campaign_id = :'id' ORDER BY seq DESC LIMIT 1"
153:code=$(call POST "/api/campaigns/$id/segment" "$work/empty.json" -H 'If-Match: "2"')
157:	got=$(sql "SELECT (rule->'conditions') = :'want'::jsonb $latest" id="$id" want="$want_rule")
159:	got=$(sql "SELECT counts->'sms'->>'reachable', counts->'email'->>'reachable' $latest" id="$id")
164:code=$(call PUT "/api/campaigns/$id/segment" "$work/rule.json" -H 'If-Match: "3"')
166:got=$(sql "SELECT counts->'sms'->>'reachable', counts->'email'->>'reachable' $latest" id="$id")
172:	users=$(sql "SELECT count(*) FROM users")
173:	code=$(call POST /api/campaigns "$work/injection.json")
174:	inj=$(tr -d '\r' <"$work/headers" | sed -n 's#^[Ll]ocation: /api/campaigns/\([0-9a-f-]\{36\}\)$#\1#p')
176:	code=$(call POST "/api/campaigns/$inj/segment" "$work/empty.json" -H 'If-Match: "1"')
180:	after=$(sql "SELECT count(*) FROM users")
181:	versions=$(sql "SELECT count(*) FROM segment_versions WHERE campaign_id = :'id'" id="$inj")
189:		-H 'Content-Type: application/json' -H "Idempotency-Key: $(newkey)" -H "If-Match: \"$2\"" \
196:timing=$(stream "$id" 4)
197:deltas=$(grep -c '^event: field_delta' "$work/stream")
204:	got=$(sql "SELECT warnings = '[]'::jsonb FROM content_versions WHERE campaign_id = :'id' ORDER BY seq DESC LIMIT 1" id="$id")
207:code=$(call GET "/api/campaigns/$id/preview" -)
208:smslen=$(grep -o '"sms_length":[0-9]*' "$work/out" | head -n 1 | cut -d: -f2)
209:subjlen=$(grep -o '"subject_length":[0-9]*' "$work/out" | head -n 1 | cut -d: -f2)
219:		code=$(call POST /api/campaigns "$work/$scenario.json")
220:		other=$(tr -d '\r' <"$work/headers" | sed -n 's#^[Ll]ocation: /api/campaigns/\([0-9a-f-]\{36\}\)$#\1#p')
221:		code=$(call PUT "/api/campaigns/$other/segment" "$work/rule.json" -H 'If-Match: "1"')
231:code=$(call GET "/api/campaigns/$id/stats" -)
241:		s=$(grep -o '"status":"[a-z_]*"' "$work/out" | head -n 1 | cut -d'"' -f4)
244:		i=$((i + 1))
250:json() { sql "SELECT :'body'::jsonb #>> :'path'::text[]" body="$(cat "$1")" path="$2"; }
256:	acks=$(sql "SELECT coalesce(jsonb_agg(w->'id'), '[]'::jsonb) FROM jsonb_array_elements(coalesce(:'body'::jsonb #> '{readiness,warnings}', '[]'::jsonb)) w" body="$(cat "$work/out")")
271:	key=$(newkey)
272:	code=$(call_key "$key" POST "/api/campaigns/$id/approve" "$work/empty.json" -H 'If-Match: "5"')
274:	again=$(call_key "$key" POST "/api/campaigns/$id/approve" "$work/empty.json" -H 'If-Match: "5"')
280:	code=$(call POST "/api/campaigns/$id/send" "$work/empty.json" -H 'If-Match: "5"')
281:	queued="$(json "$work/out" '{queued,sms}') $(json "$work/out" '{queued,email}')"
283:	code=$(call POST "/api/campaigns/$id/send" "$work/empty.json" -H 'If-Match: "5"')
287:	status=$(wait_done "$id" 180)
301:	n=$(sql "SELECT count(*) FROM mock_provider.reservations r JOIN messages m ON m.id::text = r.key
302:		JOIN users u ON u.id = m.user_id WHERE m.campaign_id = :'id' AND (
311:	code=$(call POST /api/campaigns "$work/demo.json")
312:	demo=$(tr -d '\r' <"$work/headers" | sed -n 's#^[Ll]ocation: /api/campaigns/\([0-9a-f-]\{36\}\)$#\1#p')
314:	code=$(call POST "/api/campaigns/$demo/segment" "$work/empty.json" -H 'If-Match: "1"')
316:	reach="$(json "$work/out" '{segment,counts,sms,reachable}') $(json "$work/out" '{segment,counts,email,reachable}')"
321:	code=$(approve_as_seen "$demo" 3)
323:	code=$(call POST "/api/campaigns/$demo/send" "$work/empty.json" -H 'If-Match: "3"')
329:		set -- $(sql "SELECT round(coalesce((:'body'::jsonb #>> '{channels,sms,requests_per_s}')::numeric, 0)) || ' ' ||
330:			round(coalesce((:'body'::jsonb #>> '{channels,email,requests_per_s}')::numeric, 0)) || ' ' ||
331:			(:'body'::jsonb ->> 'status')" body="$(cat "$work/out")")
336:		i=$((i + 1))
352:	code=$(call POST /api/campaigns "$work/everyone_brief.json")
353:	all=$(tr -d '\r' <"$work/headers" | sed -n 's#^[Ll]ocation: /api/campaigns/\([0-9a-f-]\{36\}\)$#\1#p')
354:	c1=$(call PUT "/api/campaigns/$all/segment" "$work/everyone.json" -H 'If-Match: "1"')
355:	c2=$(call PUT "/api/campaigns/$all/content" "$work/everyone_content.json" -H 'If-Match: "2"')
356:	c3=$(approve_as_seen "$all" 3)
358:	set -- $(curl -sS --max-time "$max_time" -o "$work/out" -w '%{http_code} %{time_total}' -X POST \
359:		-H 'Content-Type: application/json' -H "Idempotency-Key: $(newkey)" -H 'If-Match: "3"' \
362:	send_ms=$(awk -v t="${2:-99}" 'BEGIN { printf "%d", t * 1000 }')
363:	queued=$(sql "SELECT coalesce((:'body'::jsonb #>> '{queued,sms}')::int, 0) + coalesce((:'body'::jsonb #>> '{queued,email}')::int, 0)" body="$(cat "$work/out")")
366:	done_all=$(wait_done "$all" 180)
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/jsonx/jsonx.go"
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
61		}
62		if !utf8.Valid(raw) {
63			return &Issue{Code: CodeInvalidUTF8}
64		}
65		dec := json.NewDecoder(bytes.NewReader(raw))
66		dec.UseNumber()
67		if is := walk(dec, "", 0); is != nil {
68			return is
69		}
70		if _, err := dec.Token(); !errors.Is(err, io.EOF) {
71			return &Issue{Code: CodeInvalidJSON, Params: map[string]any{"detail": "trailing data after the JSON value"}}
72		}
73		return nil
74	}
75	
76	func walk(dec *json.Decoder, path string, depth int) *Issue {
77		if depth > maxDepth {
78			return &Issue{Path: path, Code: CodeTooDeep, Params: map[string]any{"max_depth": maxDepth}}
79		}
80		tok, err := dec.Token()
81		if err != nil {
82			return invalid(path, err)
83		}
84		if str, ok := tok.(string); ok && strings.IndexByte(str, 0) >= 0 {
85			return &Issue{Path: path, Code: CodeNULCharacter}
86		}
87		delim, ok := tok.(json.Delim)
88		if !ok {
89			return nil
90		}
91		switch delim {
92		case '{':
93			seen := map[string]bool{}
94			for dec.More() {
95				kt, err := dec.Token()
96				if err != nil {
97					return invalid(path, err)
98				}
99				key, _ := kt.(string)
100				if strings.IndexByte(key, 0) >= 0 {
101					// Reported at the object: the key itself cannot be a path.
102					return &Issue{Path: path, Code: CodeNULCharacter}
103				}
104				child := path + "/" + Escape(key)
105				if seen[key] {
106					return &Issue{Path: child, Code: CodeDuplicateKey}
107				}
108				seen[key] = true
109				if is := walk(dec, child, depth+1); is != nil {
110					return is
111				}
112			}
113		case '[':
114			for i := 0; dec.More(); i++ {
115				if is := walk(dec, path+"/"+strconv.Itoa(i), depth+1); is != nil {
116					return is
117				}
118			}
119		}
120		if _, err := dec.Token(); err != nil { // the closing delimiter
121			return invalid(path, err)
122		}
123		return nil
124	}
125	
126	func invalid(path string, err error) *Issue {
127		return &Issue{Path: path, Code: CodeInvalidJSON, Params: map[string]any{"detail": err.Error()}}
128	}
129	
130	// Escape escapes one JSON pointer token (RFC 6901).
131	func Escape(token string) string {
132		return strings.ReplaceAll(strings.ReplaceAll(token, "~", "~0"), "/", "~1")
133	}
134	
135	// Schema is a compiled JSON Schema (draft 2020-12).
136	type Schema struct {
137		s *jsonschema.Schema
138	}
139	
140	// Compile compiles a schema document given as Go values.
141	func Compile(doc map[string]any) (*Schema, error) {
142		raw, err := json.Marshal(doc)
143		if err != nil {
144			return nil, err
145		}
146		v, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
147		if err != nil {
148			return nil, err
149		}
150		c := jsonschema.NewCompiler()
151		c.DefaultDraft(jsonschema.Draft2020)
152		const loc = "mem:///schema.json"
153		if err := c.AddResource(loc, v); err != nil {
154			return nil, err
155		}
156		s, err := c.Compile(loc)
157		if err != nil {
158			return nil, err
159		}
160		return &Schema{s: s}, nil
161	}
162	
163	// Validate validates raw JSON bytes against the schema.
164	func (s *Schema) Validate(raw []byte) []Issue {
165		v, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
166		if err != nil {
167			return []Issue{*invalid("", err)}
168		}
169		return s.ValidateValue(v)
170	}
171	
172	// ValidateValue validates an already decoded document (values from
173	// jsonschema.UnmarshalJSON or json.Decoder with UseNumber).
174	func (s *Schema) ValidateValue(v any) []Issue {
175		err := s.s.Validate(v)
176		if err == nil {
177			return nil
178		}
179		var ve *jsonschema.ValidationError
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
300	
301	func strip(v any) any {
302		switch t := v.(type) {
303		case map[string]any:
304			out := make(map[string]any, len(t))
305			for k, val := range t {
306				if slices.Contains(unsupportedForAPI, k) {
307					continue
308				}
309				if k == "minItems" {
310					if n, ok := asInt(val); ok && n > 1 {
311						continue
312					}
313				}
314				out[k] = strip(val)
315			}
316			return out
317		case []any:
318			out := make([]any, len(t))
319			for i, val := range t {
320				out[i] = strip(val)
321			}
322			return out
323		default:
324			return v
325		}
326	}
327	
328	func asInt(v any) (int, bool) {
329		switch n := v.(type) {
330		case int:
331			return n, true
332		case int64:
333			return int(n), true
334		case float64:
335			return int(n), true
336		case json.Number:
337			i, err := n.Int64()
338			return int(i), err == nil
339		default:
340			return 0, false
341		}
342	}
343	
```

### Araç çağrısı: Grep

```
{
 "pattern": "len\\([a-zA-Z_.]*(text|Text|name|Name|brief|Brief|subject|Subject|body|Body|value|Value|sms|SMS|s|str|t|v)\\)\\s*(<|>|<=|>=|==|-|\\+)",
 "path": "~/Desktop/case_study_claude/backend",
 "glob": "!*_test.go",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/cmd/docscheck/main.go:27:	if len(problems) > 0 {
backend/cmd/scrub/main.go:16:	if len(os.Args) < 2 {
backend/cmd/scrub/main.go:28:	if len(findings) > 0 {
backend/internal/api/respond.go:95:	if issues := schema.Validate(body); len(issues) > 0 {
backend/internal/campaign/approve.go:136:			if len(fields) > 0 {
backend/internal/campaign/approve.go:144:	r.Ready = len(r.Blockers) == 0
backend/internal/campaign/approve.go:158:	if len(b.Errors) > 0 {
backend/internal/campaign/approve.go:206:	if len(r.Warnings) > 0 && note == "" {
backend/internal/campaign/content.go:207:	if len(issues) > 0 {
backend/internal/campaign/content.go:373:			if len(issues) > 0 {
backend/internal/campaign/content.go:402:		case len(c.Values) > 0:
backend/internal/campaign/generate.go:194:			if len(issues) > 0 {
backend/internal/campaign/repo.go:294:	if len(a.Issues) > 0 {
backend/internal/campaign/repo.go:298:			if len(is.Params) > 0 {
backend/internal/campaign/service.go:187:	if len(changes) == 0 {
backend/internal/campaign/service.go:218:	if len(issues) > 0 {
backend/internal/campaign/service.go:255:	if len(in.Conditions) == 0 {
backend/internal/campaign/service.go:262:	if len(in.ChannelHint) == 0 {
backend/internal/campaign/service.go:298:	if len(out) == 0 {
backend/internal/campaign/service.go:322:	if len(items) > limit {
backend/internal/campaign/service.go:324:		last := items[len(items)-1]
backend/internal/campaign/service.go:388:	if len(out) == 0 {
backend/internal/config/config.go:46:	return len(v.Services) == 1 && v.Services[0] == Tests
backend/internal/content/content.go:67:	if issues := compiled.Validate(raw); len(issues) > 0 {
backend/internal/content/facts.go:60:	idx := make([]int, len(s)+1)
backend/internal/dispatch/prepare.go:156:	if len(skipIDs) > 0 {
backend/internal/dispatch/prepare.go:165:	if len(limitIDs) > 0 {
backend/internal/dispatch/prepare.go:173:	if len(renderIDs) > 0 {
backend/internal/dispatch/queue.go:81:	if len(ids) == 0 {
backend/internal/jsonx/jsonx.go:211:	if len(ve.Causes) > 0 {
backend/internal/jsonx/jsonx.go:243:	if len(ve.Causes) == 0 {
backend/internal/live/live.go:223:		if len(f.subs) == 0 && h.feeds[campaignID] == f {
backend/internal/llm/stream.go:268:		case len(v.Issues) > 0:
backend/internal/mockllm/brain.go:183:	if len(r.Conditions) == 0 {
backend/internal/mockllm/brain.go:195:		if q != "" && !slices.Contains(out, q) && len(out) < 10 {
backend/internal/mockllm/checks.go:90:	if len(msgs) == 0 {
backend/internal/mockllm/checks.go:94:	last, _ := msgs[len(msgs)-1].(map[string]any)
backend/internal/mockllm/checks.go:158:	if types, ok := node["type"].([]any); ok && len(types) > 1 {
backend/internal/mockllm/content.go:121:	return fill(options[len(options)-1])
backend/internal/mockllm/mockllm.go:404:			if len(r.Conditions) > 0 && r.Conditions[0].Field == "city" {
backend/internal/mockllm/mockllm.go:479:	for len(runes) > 0 {
backend/internal/seed/generate.go:109:	for id := int64(len(ds.Users) + 1); id <= int64(n); id++ {
backend/internal/seed/generate.go:161:		events = append(events, Event{ID: userID*1000 + int64(len(events)+1), UserID: userID, Type: typ, Ago: ago})
backend/internal/segment/validate.go:74:	if issues := v.unknownCities(doc); len(issues) > 0 {
backend/internal/segment/validate.go:77:	if issues := v.schema.ValidateValue(doc); len(issues) > 0 {
backend/internal/segment/validate.go:92:	if issues := semantic(&r); len(issues) > 0 {
backend/internal/segment/validate.go:197:		if len(r.Conditions) > 0 {
backend/internal/segment/validate.go:206:		if len(r.Conditions) == 0 {
backend/internal/testkit/send.go:120:	if len(acks) > 0 {
backend/internal/textx/textx.go:60:	if len(s) <= max {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/content/facts.go"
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
240			key = strings.TrimPrefix(strings.TrimPrefix(key, "https://"), "http://")
241			key = strings.TrimPrefix(key, "www.")
242			key = strings.TrimRight(key, ".,;:!?/")
243			add(kindURL, key, key)
244			return true
245		})
246		s.each(amountRe, func(g []int) bool {
247			n := normNumber(s.lowText(g[2], g[3]))
248			cur := currency(group(s, g, 4), group(s, g, 6))
249			add(kindAmount, cur+":"+n, n+" "+cur)
250			return true
251		})
252		s.each(amountPre, func(g []int) bool {
253			n := normNumber(s.lowText(g[4], g[5]))
254			cur := currency("", s.lowText(g[2], g[3]))
255			add(kindAmount, cur+":"+n, n+" "+cur)
256			return true
257		})
258		for _, re := range []*regexp.Regexp{percentPre, percentSuf, percentTR} {
259			s.each(re, func(g []int) bool {
260				for i := 2; i+1 < len(g); i += 2 {
261					if g[i] >= 0 {
262						n := normNumber(s.lowText(g[i], g[i+1]))
263						add(kindPercent, n, "%"+n)
264					}
265				}
266				return true
267			})
268		}
269		s.each(couponAfter, func(g []int) bool {
270			code := s.origText(g[2], g[3])
271			if !couponLike(code, false) {
272				return false
273			}
274			add(kindCoupon, s.lowText(g[2], g[3]), code)
275			return true
276		})
277		s.each(couponAlone, func(g []int) bool {
278			code := s.origText(g[0], g[1])
279			if !couponLike(code, true) {
280				return false
281			}
282			add(kindCoupon, s.lowText(g[0], g[1]), code)
283			return true
284		})
285		s.each(dateMonth, func(g []int) bool {
286			day, _ := strconv.Atoi(s.lowText(g[2], g[3]))
287			month := monthIndex(s.lowText(g[4], g[5]))
288			if day < 1 || day > 31 || month == 0 {
289				return false
290			}
291			d := strconv.Itoa(day) + "." + strconv.Itoa(month)
292			add(kindDate, d, d)
293			return true
294		})
295		for _, re := range []*regexp.Regexp{dateDot, dateSlash} {
296			s.each(re, func(g []int) bool {
297				day, _ := strconv.Atoi(s.lowText(g[2], g[3]))
298				month, _ := strconv.Atoi(s.lowText(g[4], g[5]))
299				if day < 1 || day > 31 || month < 1 || month > 12 || afterWord(s, g[0], "saat") {
300					return false
301				}
302				d := strconv.Itoa(day) + "." + strconv.Itoa(month)
303				add(kindDate, d, d)
304				return true
305			})
306		}
307		for _, dl := range deadlines {
308			s.each(dl.re, func(g []int) bool {
309				groups := make([]string, len(g)/2)
310				for i := range groups {
311					if g[2*i] >= 0 {
312						groups[i] = s.lowText(g[2*i], g[2*i+1])
313					}
314				}
315				v := dl.display(groups)
316				add(kindDeadline, v, v)
317				return true
318			})
319		}
320		s.each(unsubscribeRe, func(g []int) bool {
321			v := strings.TrimSpace(s.origText(g[0], g[1]))
322			add(kindUnsubscribe, v, v)
323			return true
324		})
325		return out
326	}
327	
328	func group(s *scan, g []int, i int) string {
329		if g[i] < 0 {
330			return ""
331		}
332		return s.lowText(g[i], g[i+1])
333	}
334	
335	func monthIndex(folded string) int {
336		for i, m := range months {
337			if m == folded {
338				return i + 1
339			}
340		}
341		return 0
342	}
343	
344	// afterWord reports whether the word just before rune offset at is w
345	// ("saat 10.30" is a time, not a date).
346	func afterWord(s *scan, at int, w string) bool {
347		before := strings.TrimRight(string(s.low[:at]), " ")
348		return strings.HasSuffix(before, " "+w) || before == w
349	}
350	
351	// couponLike: letters and digits only, no lower-case letter in the original
352	// ("iPhone15" is a model name); a code standing alone must also mix letters
353	// and digits ("SMS" is not a code).
354	func couponLike(code string, alone bool) bool {
355		letters, digits := 0, 0
356		for _, r := range code {
357			switch {
358			case unicode.IsLower(r):
359				return false
360			case unicode.IsLetter(r):
361				letters++
362			case unicode.IsDigit(r):
363				digits++
364			case r == '-':
365			default:
366				return false
367			}
368		}
369		if alone {
370			return letters > 0 && digits > 0
371		}
372		return letters > 0
373	}
374	
```

### Araç çağrısı: Grep

```
{
 "pattern": "maxlength|minlength|toLowerCase|toUpperCase|\\.trim\\(\\)|localeCompare|substring\\(|substr\\(|\\.slice\\(0,",
 "path": "~/Desktop/case_study_claude/web/src",
 "output_mode": "content"
}
```

#### Araç sonucu

```
web/src/__tests__/content-stream.spec.ts:132:      expect([...p.push(text.slice(0, i)), ...p.push(text.slice(i))]).toEqual(want)
web/src/__tests__/send-flow.spec.ts:198:  // fit; the browser's maxlength, which counts UTF-16 units, is not used.
web/src/__tests__/send-flow.spec.ts:206:    expect(note.attributes('maxlength')).toBeUndefined()
web/src/__tests__/text-vectors.spec.ts:45:    expect('\ufeffabc'.trim()).toBe('abc')
web/src/__tests__/text-vectors.spec.ts:48:    expect('\u0085abc'.trim()).toBe('\u0085abc')
web/src/api/sse.ts:25:      const line = this.buf.slice(0, m.index)
web/src/api/sse.ts:35:      const field = i < 0 ? line : line.slice(0, i)
web/src/components/ApprovalPanel.vue:30:// browser's maxlength counts UTF-16 units and is not used.
web/src/text/count.ts:30:  return [...s.normalize('NFC')].slice(0, max).join('')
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
10	import { countRunes, trimSpace } from '../text/count'
11	
12	const router = useRouter()
13	const brief = ref('')
14	const channels = ref<ChannelName[]>(['sms', 'email'])
15	const ctaURL = ref('')
16	const sending = ref(false)
17	const error = ref<ApiError | null>(null)
18	
19	// One key per user action: a retry after a network error reuses it, so the
20	// campaign is created at most once (R39b, S1). Editing the form starts a new
21	// action.
22	let key = ''
23	watch([brief, channels, ctaURL], () => {
24	  key = ''
25	})
26	
27	const valid = computed(() => {
28	  const n = countRunes(trimSpace(brief.value))
29	  return n >= 10 && n <= 2000 && channels.value.length > 0
30	})
31	
32	async function submit() {
33	  if (!valid.value || sending.value) return
34	  key ||= newIdempotencyKey()
35	  sending.value = true
36	  try {
37	    const body: Record<string, unknown> = { brief: brief.value, channels: channels.value }
38	    if (trimSpace(ctaURL.value)) body.cta_url = trimSpace(ctaURL.value)
39	    const r = await request<CampaignDetail>('/api/campaigns', { method: 'POST', body, idempotencyKey: key })
40	    await router.push(`/kampanyalar/${r.data.id}`)
41	  } catch (e) {
42	    error.value = toApiError(e)
43	  } finally {
44	    sending.value = false
45	  }
46	}
47	</script>
48	
49	<template>
50	  <main class="page">
51	    <h1>Yeni kampanya</h1>
52	    <form
53	      class="form"
54	      @submit.prevent="submit"
55	    >
56	      <BriefEditor
57	        v-model="brief"
58	        :disabled="sending"
59	      />
60	      <ChannelToggles
61	        v-model="channels"
62	        :disabled="sending"
63	      />
64	      <label class="cta">
65	        Kampanya bağlantısı (isteğe bağlı, yalnızca e-postada)
66	        <input
67	          v-model="ctaURL"
68	          type="url"
69	          placeholder="https://"
70	          :disabled="sending"
71	        >
72	      </label>
73	      <ErrorBanner :error="error" />
74	      <div>
75	        <button
76	          type="submit"
77	          :disabled="!valid || sending"
78	          data-test="create"
79	        >
80	          {{ sending ? 'Oluşturuluyor…' : 'Kampanyayı oluştur' }}
81	        </button>
82	      </div>
83	    </form>
84	  </main>
85	</template>
86	
87	<style scoped>
88	.form {
89	  display: grid;
90	  gap: 1rem;
91	}
92	.cta {
93	  display: grid;
94	  gap: 0.35rem;
95	}
96	.cta input {
97	  font: inherit;
98	  padding: 0.5rem;
99	  border: 1px solid #cbd2d9;
100	  border-radius: 6px;
101	}
102	</style>
103	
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
2	import CharCounter from './CharCounter.vue'
3	
4	withDefaults(defineProps<{ min?: number; max?: number; disabled?: boolean }>(), { min: 10, max: 2000, disabled: false })
5	const brief = defineModel<string>({ required: true })
6	</script>
7	
8	<template>
9	  <div class="brief-editor">
10	    <label for="brief">Brief</label>
11	    <textarea
12	      id="brief"
13	      v-model="brief"
14	      rows="5"
15	      :disabled="disabled"
16	      placeholder="Örnek: Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."
17	    />
18	    <div class="meta">
19	      <span class="hint">En az {{ min }}, en fazla {{ max }} karakter.</span>
20	      <CharCounter
21	        :text="brief"
22	        :min="min"
23	        :max="max"
24	      />
25	    </div>
26	  </div>
27	</template>
28	
29	<style scoped>
30	.brief-editor {
31	  display: grid;
32	  gap: 0.35rem;
33	}
34	textarea {
35	  width: 100%;
36	  box-sizing: border-box;
37	  font: inherit;
38	  padding: 0.6rem;
39	  border: 1px solid #cbd2d9;
40	  border-radius: 6px;
41	  resize: vertical;
42	}
43	.meta {
44	  display: flex;
45	  justify-content: space-between;
46	}
47	.hint {
48	  font-size: 0.8rem;
49	  color: #616e7c;
50	}
51	</style>
52	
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
11	import SegmentPanel from '../components/SegmentPanel.vue'
12	import SendDashboard from '../components/SendDashboard.vue'
13	import StatusBadge from '../components/StatusBadge.vue'
14	import { useCampaignStore, type CampaignChanges } from '../stores/campaign'
15	import { useMetaStore } from '../stores/meta'
16	import { countRunes, trimSpace } from '../text/count'
17	
18	const props = defineProps<{ id: string }>()
19	const store = useCampaignStore()
20	const meta = useMetaStore()
21	void meta.load()
22	
23	// The URL is the source of truth: a reload restores the campaign (R1).
24	watch(
25	  () => props.id,
26	  (id) => store.load(id),
27	  { immediate: true },
28	)
29	
30	const saving = ref(false)
31	const saveError = ref<ApiError | null>(null)
32	const editingBrief = ref(false)
33	const draftBrief = ref('')
34	const channels = ref<ChannelName[]>([])
35	watch(
36	  () => store.detail,
37	  (d) => {
38	    if (d) channels.value = [...d.channels]
39	  },
40	  { immediate: true },
41	)
42	
43	// From the send on the campaign cannot be edited (R13b, S8).
44	const locked = computed(() => ['sending', 'completed', 'completed_with_failures'].includes(store.detail?.status ?? ''))
45	
46	const briefValid = computed(() => {
47	  const n = countRunes(trimSpace(draftBrief.value))
48	  return n >= 10 && n <= 2000
49	})
50	
51	async function save(changes: CampaignChanges): Promise<boolean> {
52	  saving.value = true
53	  try {
54	    await store.patch(changes)
55	    saveError.value = null
56	    return true
57	  } catch (e) {
58	    saveError.value = toApiError(e)
59	    return false
60	  } finally {
61	    saving.value = false
62	  }
63	}
64	
65	function startBrief() {
66	  draftBrief.value = store.detail?.brief ?? ''
67	  editingBrief.value = true
68	}
69	
70	async function saveBrief() {
71	  if (await save({ brief: draftBrief.value })) editingBrief.value = false
72	}
73	
74	async function saveChannels(next: ChannelName[]) {
75	  channels.value = [...next]
76	  if (!(await save({ channels: next })) && store.detail) channels.value = [...store.detail.channels]
77	}
78	
79	async function reload() {
80	  saveError.value = null
81	  await store.load(props.id)
82	}
83	</script>
84	
85	<template>
86	  <main class="page">
87	    <RouterLink to="/">
88	      ← Kampanyalar
89	    </RouterLink>
90	    <ErrorBanner
91	      :error="store.error"
92	      retry
93	      @retry="reload"
94	    />
95	    <p v-if="store.loading && !store.detail">
96	      Yükleniyor…
97	    </p>
98	
99	    <template v-if="store.detail">
100	      <div class="title">
101	        <h1>Kampanya</h1>
102	        <StatusBadge :status="store.detail.status" />
103	        <span class="version">sürüm {{ store.detail.version }}</span>
104	      </div>
105	
106	      <ErrorBanner
107	        :error="saveError"
108	        :retry="saveError?.code === 'VERSION_CONFLICT'"
109	        @retry="reload"
110	      />
111	
112	      <section class="card">
113	        <h2>Brief</h2>
114	        <template v-if="!editingBrief">
115	          <p
116	            class="brief"
117	            data-test="brief"
118	          >
119	            {{ store.detail.brief }}
120	          </p>
121	          <div>
122	            <button
123	              type="button"
124	              :disabled="saving || locked"
125	              @click="startBrief"
126	            >
127	              Brief'i düzenle
128	            </button>
129	          </div>
130	        </template>
131	        <template v-else>
132	          <BriefEditor
133	            v-model="draftBrief"
134	            :disabled="saving"
135	          />
136	          <div class="actions">
137	            <button
138	              type="button"
139	              :disabled="saving || !briefValid"
140	              @click="saveBrief"
141	            >
142	              Kaydet
143	            </button>
144	            <button
145	              type="button"
146	              :disabled="saving"
147	              @click="editingBrief = false"
148	            >
149	              Vazgeç
150	            </button>
151	          </div>
152	        </template>
153	        <ChannelToggles
154	          v-model="channels"
155	          :disabled="saving || locked"
156	          @update:model-value="saveChannels"
157	        />
158	        <p
159	          v-if="store.detail.cta_url"
160	          class="cta"
161	        >
162	          Kampanya bağlantısı: {{ store.detail.cta_url }}
163	        </p>
164	      </section>
165	
166	      <SegmentPanel
167	        :busy="saving || locked"
168	        @apply-channels="saveChannels"
169	      />
170	      <ContentPanel :busy="saving || locked" />
171	      <ApprovalPanel
172	        v-if="store.detail.status === 'draft' || store.detail.status === 'approved'"
173	        :busy="saving"
174	      />
175	      <SendDashboard
176	        v-if="locked"
177	        :key="store.detail.id"
178	      />
179	    </template>
180	  </main>
181	</template>
182	
183	<style scoped>
184	.title {
185	  display: flex;
186	  align-items: center;
187	  gap: 0.8rem;
188	}
189	.version {
190	  color: #7b8794;
191	  font-size: 0.85rem;
192	}
193	.card {
194	  background: #fff;
195	  border: 1px solid #e4e7eb;
196	  border-radius: 8px;
197	  padding: 1rem 1.2rem;
198	  margin: 1rem 0;
199	  display: grid;
200	  gap: 0.8rem;
201	}
202	.card h2 {
203	  margin: 0;
204	  font-size: 1.1rem;
205	}
206	.brief {
207	  margin: 0;
208	  white-space: pre-wrap;
209	  overflow-wrap: anywhere;
210	}
211	.actions {
212	  display: flex;
213	  gap: 0.6rem;
214	}
215	.cta {
216	  margin: 0;
217	  color: #52606d;
218	  overflow-wrap: anywhere;
219	}
220	</style>
221	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/views/UnsubscribeView.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	// The page behind the unsubscribe link of every e-mail (R9e, D15). In this
3	// demo it only says so: no consent changes here (a real opt-out is a bonus).
4	defineProps<{ token: string }>()
5	</script>
6	
7	<template>
8	  <main class="page">
9	    <h1>Abonelikten çıkma</h1>
10	    <p>
11	      Bu bağlantı her e-postanın sonuna sistem tarafından eklenir. Bu bir demo uygulamasıdır; bu sayfada izin kaydı
12	      değiştirilmez.
13	    </p>
14	  </main>
15	</template>
16	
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

### Araç çağrısı: Grep

```
{
 "pattern": "HTTPS://|Https://|cta_url_check|CTA_URL_INVALID",
 "path": "~/Desktop/case_study_claude/backend",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/api/api_test.go:229:		`{"cta_url":"http://x.test"}`: "CTA_URL_INVALID",
backend/internal/apperr/apperr.go:87:	CTAURLInvalid     = "CTA_URL_INVALID"
```

### Araç çağrısı: Grep

```
{
 "pattern": "Log\\.|log\\.",
 "path": "~/Desktop/case_study_claude/backend/internal/mockllm",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/mockllm/mockllm.go:56:	Log *slog.Logger
backend/internal/mockllm/mockllm.go:88:		d.Log = slog.New(slog.NewTextHandler(io.Discard, nil))
backend/internal/mockllm/mockllm.go:196:	m.d.Log.Info("mock-llm request", "scenario", scenario, "sighting", n, "repair", repair, "stream", stream)
backend/internal/mockllm/mockllm_test.go:20:		Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Scenario: "ok",
backend/internal/mockllm/stream_test.go:41:		Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Scenario: "ok", ChunkDelay: time.Millisecond,
backend/internal/mockllm/stream_test.go:142:	srv := httptest.NewServer(mockllm.NewHandler(mockllm.Deps{Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Scenario: "ok"}))
backend/internal/mockllm/stream_test.go:209:		Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Scenario: "ok", SlowDelay: time.Minute,
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/mockllm/content.go"
}
```

#### Araç sonucu

```
1	package mockllm
2	
3	import (
4		"regexp"
5		"strings"
6		"unicode/utf8"
7	
8		"scc/internal/textx"
9	)
10	
11	// The content brain (R29b): Turkish templates picked by the brief's tone
12	// ("samimi" → sen, "resmi" or nothing → siz), its cart wording and its
13	// discount, fitted to the SMS budget of the request's envelope. It states no
14	// fact the brief does not give, so the sample brief raises no R12 warning; it
15	// writes the discount as "%30" in the SMS and as "yüzde 30" in the body, the
16	// equivalence the warning check has to know.
17	
18	// contentText mirrors content.Content with the schema's field order.
19	type contentText struct {
20		SMSText      string `json:"sms_text"`
21		EmailSubject string `json:"email_subject"`
22		EmailBody    string `json:"email_body"`
23	}
24	
25	// InventedLink is the made-up link of the invented_link scenario (RFC 2606
26	// domain).
27	const InventedLink = "https://kampanya.example.com/sepet"
28	
29	var discountRe = regexp.MustCompile(`%\s?(\d+)|(\d+)\s?%|\byuzde\s?(\d+)`)
30	
31	func discountOf(folded string) string {
32		m := discountRe.FindStringSubmatch(folded)
33		if m == nil {
34			return ""
35		}
36		for _, g := range m[1:] {
37			if g != "" {
38				return g
39			}
40		}
41		return ""
42	}
43	
44	type variant struct{ sms, subject, body []string }
45	
46	// templates by tone and wording; "{D}" is the discount. Each list holds the
47	// SMS and subject variants from the richest to the shortest.
48	var (
49		informalCart = variant{
50			sms: []string{
51				"{{first_name}}, sepetindeki ürünler seni bekliyor! %{D} indirimle alışverişini şimdi tamamla.",
52				"Sepetindeki ürünler seni bekliyor! %{D} indirimle alışverişini şimdi tamamla.",
53				"Sepetin seni bekliyor: %{D} indirim.",
54			},
55			subject: []string{"{{first_name}}, sepetinde %{D} indirim var", "Sepetinde %{D} indirim var"},
56			body:    []string{"Merhaba {{first_name}},\n\nSepetine eklediğin ürünler hâlâ seni bekliyor. Yüzde {D} indirimle alışverişini tamamlamak için sepetine göz atman yeterli.\n\nKeyifli alışverişler!"},
57		}
58		informalPlain = variant{
59			sms:     []string{"{{first_name}}, sana özel %{D} indirim seni bekliyor!", "Sana özel %{D} indirim seni bekliyor!"},
60			subject: []string{"{{first_name}}, sana özel %{D} indirim", "Sana özel %{D} indirim"},
61			body:    []string{"Merhaba {{first_name}},\n\nSana özel yüzde {D} indirim seni bekliyor. Alışverişinde bu fırsattan yararlanabilirsin.\n\nKeyifli alışverişler!"},
62		}
63		formalCart = variant{
64			sms: []string{
65				"{{first_name}}, sepetinizdeki ürünler sizi bekliyor. %{D} indirimle alışverişinizi tamamlayabilirsiniz.",
66				"Sepetinizdeki ürünler sizi bekliyor. %{D} indirimle alışverişinizi tamamlayabilirsiniz.",
67				"Sepetiniz sizi bekliyor: %{D} indirim.",
68			},
69			subject: []string{"{{first_name}}, sepetinizde %{D} indirim var", "Sepetinizde %{D} indirim var"},
70			body:    []string{"Sayın {{first_name}} {{last_name}},\n\nSepetinize eklediğiniz ürünler sizi bekliyor. Yüzde {D} indirimle alışverişinizi tamamlamak için sepetinizi ziyaret etmeniz yeterlidir.\n\nSaygılarımızla"},
71		}
72		formalPlain = variant{
73			sms:     []string{"{{first_name}}, size özel %{D} indirim sizi bekliyor.", "Size özel %{D} indirim sizi bekliyor."},
74			subject: []string{"{{first_name}}, size özel %{D} indirim", "Size özel %{D} indirim"},
75			body:    []string{"Sayın {{first_name}} {{last_name}},\n\nSize özel yüzde {D} indirim sizi bekliyor. Bu fırsattan alışverişinizde yararlanabilirsiniz.\n\nSaygılarımızla"},
76		}
77	)
78	
79	// noDiscount rewrites a template for a brief without a discount.
80	var noDiscount = strings.NewReplacer(
81		" %{D} indirimle alışverişini şimdi tamamla.", " Alışverişini şimdi tamamla.",
82		" %{D} indirimle alışverişinizi tamamlayabilirsiniz.", " Alışverişinizi tamamlayabilirsiniz.",
83		": %{D} indirim.", ".",
84		" %{D} indirim var", " seni bekliyor",
85		"sana özel %{D} indirim seni bekliyor", "sana özel fırsatlar seni bekliyor",
86		"Sana özel %{D} indirim seni bekliyor", "Sana özel fırsatlar seni bekliyor",
87		"size özel %{D} indirim sizi bekliyor", "size özel fırsatlar sizi bekliyor",
88		"Size özel %{D} indirim sizi bekliyor", "Size özel fırsatlar sizi bekliyor",
89		"sana özel %{D} indirim", "sana özel fırsatlar",
90		"Sana özel %{D} indirim", "Sana özel fırsatlar",
91		"size özel %{D} indirim", "size özel fırsatlar",
92		"Size özel %{D} indirim", "Size özel fırsatlar",
93		" Yüzde {D} indirimle alışverişini", " Alışverişini",
94		" Yüzde {D} indirimle alışverişinizi", " Alışverişinizi",
95		"yüzde {D} indirim", "fırsatlar",
96	)
97	
98	const firstNameFallback = 18 // runes of "Değerli Müşterimiz"
99	
100	// worst is a template's length when {{first_name}} and {{last_name}} take
101	// their longest values.
102	func worst(tpl string, bounds map[string]int) int {
103		n := utf8.RuneCountInString(tpl)
104		for _, v := range []struct {
105			name     string
106			fallback int
107		}{{"first_name", firstNameFallback}, {"last_name", 0}, {"city", 8}} {
108			ph := "{{" + v.name + "}}"
109			c := strings.Count(tpl, ph)
110			n += c * (max(bounds[v.name], v.fallback) - utf8.RuneCountInString(ph))
111		}
112		return n
113	}
114	
115	func pick(options []string, fill func(string) string, bounds map[string]int, limit int) string {
116		for _, o := range options {
117			if s := fill(o); worst(s, bounds) <= limit {
118				return s
119			}
120		}
121		return fill(options[len(options)-1])
122	}
123	
124	func contentAnswer(env envelope, scenario string) contentText {
125		folded := textx.FoldKey(stripDirective(env.Brief))
126		d := discountOf(folded)
127		if scenario == "wrong_discount" {
128			d = "50"
129		}
130		formal := strings.Contains(folded, "resmi") || !strings.Contains(folded, "samimi")
131		cart := strings.Contains(folded, "sepet")
132		v := informalPlain
133		switch {
134		case formal && cart:
135			v = formalCart
136		case formal:
137			v = formalPlain
138		case cart:
139			v = informalCart
140		}
141		fill := func(s string) string {
142			if d == "" {
143				s = noDiscount.Replace(s)
144			}
145			return strings.ReplaceAll(s, "{D}", d)
146		}
147		bounds := map[string]int{}
148		for _, b := range env.Variables {
149			bounds[b.Name] = b.MaxLength
150		}
151		smsLimit := 160
152		if f := env.SMSFooter; f != "" {
153			smsLimit -= 1 + utf8.RuneCountInString(f)
154		}
155		out := contentText{
156			SMSText:      pick(v.sms, fill, bounds, smsLimit),
157			EmailSubject: pick(v.subject, fill, bounds, 80),
158			EmailBody:    fill(v.body[0]),
159		}
160		switch scenario {
161		case "invented_link":
162			out.EmailBody += "\n\nDetaylar için: " + InventedLink
163		case "sms_too_long":
164			out.SMSText = strings.TrimSpace(strings.Repeat("Sepetindeki ürünler seni bekliyor! ", 5))
165		case "unknown_variable":
166			out.SMSText = "Merhaba {{phone}}, sepetin seni bekliyor!"
167		}
168		return out
169	}
170	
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
 "file_path": "~/Desktop/case_study_claude/backend/internal/httpx/retryafter_test.go"
}
```

#### Araç sonucu

```
1	package httpx_test
2	
3	import (
4		"net/http"
5		"testing"
6		"time"
7	
8		"scc/internal/httpx"
9	)
10	
11	// R17b, Y11, D4: Retry-After as delta seconds or as an HTTP date read
12	// against the response's own Date; a past date means now; anything else is
13	// ignored.
14	func TestRetryAfterForms(t *testing.T) {
15		ref := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
16		for _, c := range []struct {
17			name, value string
18			want        time.Duration
19			ok          bool
20		}{
21			{"seconds", "3", 3 * time.Second, true},
22			{"zero", "0", 0, true},
23			{"date", ref.Add(90 * time.Second).Format(http.TimeFormat), 90 * time.Second, true},
24			{"past date", ref.Add(-time.Minute).Format(http.TimeFormat), 0, true},
25			{"negative", "-5", 0, false},
26			{"garbage", "soon", 0, false},
27			{"fraction", "1.5", 0, false},
28			{"absent", "", 0, false},
29		} {
30			h := http.Header{}
31			if c.value != "" {
32				h.Set("Retry-After", c.value)
33			}
34			got, ok := httpx.RetryAfter(h, ref)
35			if got != c.want || ok != c.ok {
36				t.Errorf("%s: %v %v, want %v %v", c.name, got, ok, c.want, c.ok)
37			}
38		}
39	}
40	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/provider/client_test.go"
}
```

#### Araç sonucu

```
1	package provider_test
2	
3	import (
4		"context"
5		"io"
6		"net"
7		"net/http"
8		"net/http/httptest"
9		"strings"
10		"sync/atomic"
11		"testing"
12		"time"
13	
14		"scc/internal/provider"
15	)
16	
17	// D4: a refused dial never reached the provider; a timeout after the request
18	// was written is ambiguous.
19	func TestClientKnowsIfTheRequestWasWritten(t *testing.T) {
20		ln, err := net.Listen("tcp", "127.0.0.1:0")
21		if err != nil {
22			t.Fatal(err)
23		}
24		addr := ln.Addr().String()
25		_ = ln.Close()
26		r := provider.New("http://"+addr, time.Second).Send(context.Background(), "sms", "k1", []byte(`{"to":"x","text":"y"}`))
27		if r.Err == nil || r.Written {
28			t.Fatalf("refused dial: %+v", r)
29		}
30	
31		slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
32			_, _ = io.Copy(io.Discard, req.Body)
33			<-req.Context().Done()
34		}))
35		defer slow.Close()
36		r = provider.New(slow.URL, 100*time.Millisecond).Send(context.Background(), "sms", "k1", []byte(`{"to":"x","text":"y"}`))
37		if r.Err == nil || !r.Written {
38			t.Fatalf("timeout after the write: %+v", r)
39		}
40	}
41	
42	// D2, D3: net/http may send a request with an Idempotency-Key again on its
43	// own when a reused connection breaks; that would be a second arrival with
44	// no slot and no attempt record. The client never lets it.
45	func TestClientNeverResendsOnItsOwn(t *testing.T) {
46		var arrivals atomic.Int32
47		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
48			_, _ = io.Copy(io.Discard, req.Body)
49			if arrivals.Add(1) == 2 {
50				// Close the reused connection without an answer.
51				hj, _ := w.(http.Hijacker)
52				conn, _, _ := hj.Hijack()
53				_ = conn.Close()
54				return
55			}
56			w.Header().Set("Content-Type", "application/json")
57			_, _ = io.WriteString(w, `{"id":"pm_1"}`)
58		}))
59		defer srv.Close()
60		c := provider.New(srv.URL, time.Second)
61		if r := c.Send(context.Background(), "sms", "k1", []byte(`{}`)); r.Status != 200 {
62			t.Fatalf("first: %+v", r)
63		}
64		r := c.Send(context.Background(), "sms", "k2", []byte(`{}`))
65		if r.Err == nil || arrivals.Load() != 2 {
66			t.Fatalf("second: %+v after %d arrivals", r, arrivals.Load())
67		}
68	}
69	
70	// Architecture §7.4: answers are parsed strictly and with a size limit; the
71	// request carries the key, JSON and no proxy.
72	func TestClientParsesStrictly(t *testing.T) {
73		var got http.Header
74		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
75			got = req.Header.Clone()
76			switch req.URL.Path {
77			case "/v1/sms/messages":
78				w.Header().Set("Retry-After", "2")
79				w.WriteHeader(http.StatusTooManyRequests)
80				_, _ = io.WriteString(w, `{"error":{"code":"rate_limited"}}`)
81			case "/v1/email/messages":
82				_, _ = io.WriteString(w, `{"id":"pm_9","replayed":true}`)
83			case "/v1/messages/big":
84				_, _ = io.WriteString(w, `{"status":"accepted","id":"`+strings.Repeat("x", 64<<10)+`"}`)
85			case "/v1/messages/k9":
86				_, _ = io.WriteString(w, `{"status":"accepted","id":"pm_9"}`)
87			default:
88				// The provider's own answer for a key it does not know; any
89				// other 404 is TestStatusNeedsTheProvidersNotFound's case.
90				w.WriteHeader(http.StatusNotFound)
91				_, _ = io.WriteString(w, `{"status":"not_found"}`)
92			}
93		}))
94		defer srv.Close()
95		c := provider.New(srv.URL, time.Second)
96		r := c.Send(context.Background(), "sms", "k9", []byte(`{"to":"x","text":"y"}`))
97		if r.Status != 429 || r.RetryAfter != 2*time.Second || r.Code != "rate_limited" {
98			t.Fatalf("429: %+v", r)
99		}
100		if got.Get("Idempotency-Key") != "k9" || got.Get("Content-Type") != "application/json" {
101			t.Fatalf("headers %v", got)
102		}
103		if r := c.Send(context.Background(), "email", "k9", []byte(`{}`)); r.Status != 200 || r.ID != "pm_9" || !r.Replayed {
104			t.Fatalf("200: %+v", r)
105		}
106		if s := c.Status(context.Background(), "k9"); s.State != "accepted" || s.ID != "pm_9" {
107			t.Fatalf("status: %+v", s)
108		}
109		if s := c.Status(context.Background(), "big"); s.Err == nil {
110			t.Fatalf("an oversized answer was accepted: %+v", s)
111		}
112		if s := c.Status(context.Background(), "missing"); s.State != "not_found" || s.Err != nil {
113			t.Fatalf("404: %+v", s)
114		}
115	}
116	
117	// D4, S28: only the provider's own "not_found" means it has no record of a
118	// key. Any other 404 (a wrong path, something in between) is not a clean
119	// "never sent": it is an error, so the outcome stays unknown.
120	func TestStatusNeedsTheProvidersNotFound(t *testing.T) {
121		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
122			w.WriteHeader(http.StatusNotFound)
123			if strings.HasSuffix(r.URL.Path, "/known") {
124				_, _ = w.Write([]byte(`{"status":"not_found"}`))
125				return
126			}
127			_, _ = w.Write([]byte(`<html>404</html>`))
128		}))
129		defer srv.Close()
130		p := provider.New(srv.URL, time.Second)
131		if s := p.Status(context.Background(), "known"); s.Err != nil || s.State != "not_found" {
132			t.Fatalf("the provider's not_found: %+v", s)
133		}
134		if s := p.Status(context.Background(), "other"); s.Err == nil || s.State != "" {
135			t.Fatalf("a foreign 404 counted as no record: %+v", s)
136		}
137	}
138	
```

### Araç çağrısı: Glob

```
{
 "pattern": "web/src/shared/*",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
web/src/shared/text-vectors.json
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/__tests__/text-vectors.spec.ts"
}
```

#### Araç sonucu

```
1	import { describe, expect, it } from 'vitest'
2	
3	import vectors from '../shared/text-vectors.json'
4	import { countRunes, fits, smsInfo, trimSpace, truncate } from '../text/count'
5	
6	interface SMSVector {
7	  name: string
8	  input?: string
9	  repeat?: string
10	  times?: number
11	  encoding: string
12	  units: number
13	  parts: number
14	}
15	
16	const smsVectors: SMSVector[] = vectors.sms
17	
18	// The same file drives backend/internal/textx; a mismatch on either side fails
19	// that side's tests (R8b).
20	describe('shared text vectors', () => {
21	  it.each(vectors.count)('counts $name', ({ input, runes }) => {
22	    expect(countRunes(input)).toBe(runes)
23	  })
24	
25	  it.each(vectors.limits)('applies the limit $name', ({ repeat, times, limit, fits: want }) => {
26	    expect(fits(repeat.repeat(times), limit)).toBe(want)
27	  })
28	
29	  it.each(vectors.truncate)('truncates $name', ({ input, max, output }) => {
30	    expect(truncate(input, max)).toBe(output)
31	  })
32	
33	  it.each(smsVectors)('describes the SMS $name', (c) => {
34	    const input = c.repeat ? c.repeat.repeat(c.times ?? 0) : (c.input ?? '')
35	    expect(smsInfo(input)).toEqual({ encoding: c.encoding, units: c.units, parts: c.parts })
36	  })
37	
38	  it.each(vectors.whitespace)('trims $name like the backend', ({ input, output }) => {
39	    expect(trimSpace(input)).toBe(output)
40	  })
41	
42	  // Why String.prototype.trim is banned by the lint rules: its set differs.
43	  it('does not use String.prototype.trim, whose set differs from Go', () => {
44	    // eslint-disable-next-line no-restricted-properties -- the difference itself is under test
45	    expect('\ufeffabc'.trim()).toBe('abc')
46	    expect(trimSpace('\ufeffabc')).toBe('\ufeffabc')
47	    // eslint-disable-next-line no-restricted-properties -- the difference itself is under test
48	    expect('\u0085abc'.trim()).toBe('\u0085abc')
49	    expect(trimSpace('\u0085abc')).toBe('abc')
50	  })
51	
52	  it('does not use String.length as the unit', () => {
53	    expect('🌸'.length).toBe(2)
54	    expect(countRunes('🌸')).toBe(1)
55	  })
56	})
57	
```

### Araç çağrısı: Grep

```
{
 "pattern": "^  \"[a-z_]+\":",
 "path": "~/Desktop/case_study_claude/web/src/shared/text-vectors.json",
 "output_mode": "content"
}
```

#### Araç sonucu

```
2:  "description": "Shared text vectors: the Go validators (backend/internal/textx) and the web counters (web/src/text) must agree on every case. Unit: Unicode code points after NFC (Y4, R8b).",
3:  "count": [
14:  "limits": [
22:  "truncate": [
27:  "sms": [
40:  "fold": [
54:  "whitespace": [
64:  "content_variables": [
69:  "worst_case": [
81:  "field_length": [
```

### Araç çağrısı: Grep

```
{
 "pattern": "text-vectors|worst_case|field_length|worstCase|fieldLength",
 "path": "~/Desktop/case_study_claude",
 "glob": "{backend/**/*_test.go,web/src/__tests__/*.ts}",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/api/content_test.go:474:	wc, _ := r.body["worst_case"].(map[string]any)
backend/internal/content/content_test.go:23:	} `json:"worst_case"`
backend/internal/content/content_test.go:31:	} `json:"field_length"`
backend/internal/content/content_test.go:34:// loadVectors reads web/src/shared/text-vectors.json, the file the web
backend/internal/content/content_test.go:43:		raw, err := os.ReadFile(filepath.Join(dir, "web/src/shared/text-vectors.json"))
backend/internal/content/content_test.go:56:			t.Fatal("text-vectors.json not found")
backend/internal/e2e/e2e_test.go:145:		} `json:"worst_case"`
backend/internal/textx/textx_test.go:13:// vectors mirrors web/src/shared/text-vectors.json; the web tests read the
backend/internal/textx/textx_test.go:55:const vectorsFile = "web/src/shared/text-vectors.json"
web/src/__tests__/content-stream.spec.ts:8:import vectors from '../shared/text-vectors.json'
web/src/__tests__/content-stream.spec.ts:9:import { fieldLength, worstCaseLength } from '../text/count'
web/src/__tests__/content-stream.spec.ts:139:  it.each(vectors.worst_case)('measures $name', ({ template, bounds, footer, length }) => {
web/src/__tests__/content-stream.spec.ts:140:    expect(worstCaseLength(template, bounds as Record<string, number>, footer, vectors.content_variables)).toBe(length)
web/src/__tests__/content-stream.spec.ts:148:  it.each(vectors.field_length)('measures $name', ({ field, text, bounds, footer, length }) => {
web/src/__tests__/content-stream.spec.ts:149:    expect(fieldLength(field, text, bounds as Record<string, number>, footer, vectors.content_variables)).toBe(length)
web/src/__tests__/content-stream.spec.ts:262:    const preview = { worst_case: rendered, recipient: { ...rendered, user_id: 11 }, recipients: [{ id: 11, first_name: evil, last_name: 'Test' }] }
web/src/__tests__/send-flow.spec.ts:9:import vectors from '../shared/text-vectors.json'
web/src/__tests__/text-vectors.spec.ts:3:import vectors from '../shared/text-vectors.json'
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/shared/text-vectors.json"
}
```

#### Araç sonucu

```
1	{
2	  "description": "Shared text vectors: the Go validators (backend/internal/textx) and the web counters (web/src/text) must agree on every case. Unit: Unicode code points after NFC (Y4, R8b).",
3	  "count": [
4	    { "name": "ascii", "input": "Merhaba", "runes": 7 },
5	    { "name": "turkish_letters", "input": "şğıİçöüŞĞÇÖÜ", "runes": 12 },
6	    { "name": "nfd_s_cedilla_composes", "input": "ş", "runes": 1 },
7	    { "name": "nfd_dotted_capital_i_composes", "input": "İ", "runes": 1 },
8	    { "name": "emoji", "input": "🌸", "runes": 1 },
9	    { "name": "flag_is_two_code_points", "input": "🇹🇷", "runes": 2 },
10	    { "name": "zwj_family_is_five_code_points", "input": "👨‍👩‍👧", "runes": 5 },
11	    { "name": "gsm_extension_characters", "input": "€[]{}", "runes": 5 },
12	    { "name": "empty", "input": "", "runes": 0 }
13	  ],
14	  "limits": [
15	    { "name": "sms_160_s_cedilla_fits", "repeat": "ş", "times": 160, "limit": 160, "fits": true },
16	    { "name": "sms_161_s_cedilla_overflows", "repeat": "ş", "times": 161, "limit": 160, "fits": false },
17	    { "name": "sms_160_nfd_s_cedilla_fits", "repeat": "ş", "times": 160, "limit": 160, "fits": true },
18	    { "name": "sms_80_emoji_fits", "repeat": "🌸", "times": 80, "limit": 160, "fits": true },
19	    { "name": "subject_80_ascii_fits", "repeat": "a", "times": 80, "limit": 80, "fits": true },
20	    { "name": "subject_81_ascii_overflows", "repeat": "a", "times": 81, "limit": 80, "fits": false }
21	  ],
22	  "truncate": [
23	    { "name": "cuts_on_rune_boundary", "input": "şğıİç", "max": 3, "output": "şğı" },
24	    { "name": "keeps_short_text", "input": "abc", "max": 10, "output": "abc" },
25	    { "name": "never_splits_an_emoji", "input": "a🌸b", "max": 2, "output": "a🌸" }
26	  ],
27	  "sms": [
28	    { "name": "plain_ascii", "input": "Merhaba", "encoding": "gsm7", "units": 7, "parts": 1 },
29	    { "name": "extension_characters_count_twice", "input": "€[]", "encoding": "gsm7", "units": 6, "parts": 1 },
30	    { "name": "gsm7_capital_c_cedilla_and_umlauts", "input": "ÇÖÜöü", "encoding": "gsm7", "units": 5, "parts": 1 },
31	    { "name": "lowercase_c_cedilla_needs_ucs2", "input": "ç", "encoding": "ucs2", "units": 1, "parts": 1 },
32	    { "name": "turkish_s_needs_ucs2", "input": "Şimdi %30 indirim", "encoding": "ucs2", "units": 17, "parts": 1 },
33	    { "name": "emoji_is_two_ucs2_units", "input": "🌸", "encoding": "ucs2", "units": 2, "parts": 1 },
34	    { "name": "gsm7_160_is_one_part", "repeat": "a", "times": 160, "encoding": "gsm7", "units": 160, "parts": 1 },
35	    { "name": "gsm7_161_is_two_parts", "repeat": "a", "times": 161, "encoding": "gsm7", "units": 161, "parts": 2 },
36	    { "name": "ucs2_70_is_one_part", "repeat": "ş", "times": 70, "encoding": "ucs2", "units": 70, "parts": 1 },
37	    { "name": "ucs2_71_is_two_parts", "repeat": "ş", "times": 71, "encoding": "ucs2", "units": 71, "parts": 2 },
38	    { "name": "ucs2_160_is_three_parts", "repeat": "ş", "times": 160, "encoding": "ucs2", "units": 160, "parts": 3 }
39	  ],
40	  "fold": [
41	    { "input": "İstanbul", "key": "istanbul" },
42	    { "input": "istanbul", "key": "istanbul" },
43	    { "input": "ISTANBUL", "key": "istanbul" },
44	    { "input": "İSTANBUL", "key": "istanbul" },
45	    { "input": "Istanbull", "key": "istanbull" },
46	    { "input": "  Eskişehir ", "key": "eskisehir" },
47	    { "input": "DİYARBAKIR", "key": "diyarbakir" },
48	    { "input": "Çanakkale", "key": "canakkale" },
49	    { "input": "Muğla", "key": "mugla" },
50	    { "input": "Gümüşhane", "key": "gumushane" },
51	    { "input": "İzmir", "key": "izmir" },
52	    { "input": "Sepete  ekleyip", "key": "sepete ekleyip" }
53	  ],
54	  "whitespace": [
55	    { "name": "ascii_spaces_and_newlines", "input": " \t\nMerhaba dünya\r\n ", "output": "Merhaba dünya" },
56	    { "name": "next_line_u0085_is_space", "input": "\u0085abc\u0085", "output": "abc" },
57	    { "name": "no_break_and_ideographic_space", "input": "\u00a0abc\u3000", "output": "abc" },
58	    { "name": "line_and_paragraph_separator", "input": "\u2028abc\u2029", "output": "abc" },
59	    { "name": "byte_order_mark_is_not_space", "input": "\ufeffabc", "output": "\ufeffabc" },
60	    { "name": "zero_width_space_is_not_space", "input": "\u200babc", "output": "\u200babc" },
61	    { "name": "inner_space_kept", "input": "  a  b  ", "output": "a  b" },
62	    { "name": "only_space", "input": " \u00a0\u2003 ", "output": "" }
63	  ],
64	  "content_variables": [
65	    { "name": "first_name", "fallback": "Değerli Müşterimiz" },
66	    { "name": "last_name", "fallback": "" },
67	    { "name": "city", "fallback": "şehriniz" }
68	  ],
69	  "worst_case": [
70	    { "name": "plain", "template": "Merhaba", "bounds": {}, "footer": "", "length": 7 },
71	    { "name": "first_name_takes_its_bound", "template": "{{first_name}}, sepet", "bounds": { "first_name": 40 }, "footer": "", "length": 47 },
72	    { "name": "fallback_longer_than_bound", "template": "{{first_name}}", "bounds": { "first_name": 5 }, "footer": "", "length": 18 },
73	    { "name": "spaces_inside_braces", "template": "{{ first_name }}!", "bounds": { "first_name": 30 }, "footer": "", "length": 31 },
74	    { "name": "every_occurrence_counts", "template": "{{city}} {{city}}", "bounds": { "city": 10 }, "footer": "", "length": 21 },
75	    { "name": "footer_on_its_own_line", "template": "abc", "bounds": {}, "footer": "RET yaz", "length": 11 },
76	    { "name": "empty_fallback", "template": "{{last_name}}", "bounds": {}, "footer": "", "length": 0 },
77	    { "name": "turkish_and_emoji", "template": "ş🌸{{city}}", "bounds": { "city": 10 }, "footer": "", "length": 12 },
78	    { "name": "unknown_variable_counts_as_written", "template": "{{phone}}", "bounds": {}, "footer": "", "length": 9 },
79	    { "name": "nfd_is_composed_first", "template": "s\u0327{{city}}", "bounds": { "city": 3 }, "footer": "", "length": 9 }
80	  ],
81	  "field_length": [
82	    { "name": "sms_is_trimmed", "field": "sms_text", "text": "  Merhaba \u00a0", "bounds": {}, "footer": "", "length": 7 },
83	    { "name": "sms_footer_on_its_own_line", "field": "sms_text", "text": "Merhaba", "bounds": {}, "footer": "RET yaz 4609", "length": 20 },
84	    { "name": "sms_nfd_counts_as_nfc", "field": "sms_text", "text": "s\u0327s\u0327", "bounds": {}, "footer": "", "length": 2 },
85	    { "name": "subject_on_one_line", "field": "email_subject", "text": " Sepette\n %30  indirim ", "bounds": {}, "footer": "", "length": 19 },
86	    { "name": "subject_variable_with_spaces", "field": "email_subject", "text": "{{ first_name }}, sepetin", "bounds": { "first_name": 40 }, "footer": "", "length": 49 },
87	    { "name": "body_at_least_as_written", "field": "email_body", "text": "{{last_name}}", "bounds": { "last_name": 9 }, "footer": "", "length": 13 },
88	    { "name": "body_written_form_is_canonical", "field": "email_body", "text": "{{ last_name }}", "bounds": { "last_name": 9 }, "footer": "", "length": 13 },
89	    { "name": "body_bound_longer_than_written", "field": "email_body", "text": "{{first_name}}", "bounds": { "first_name": 40 }, "footer": "", "length": 40 },
90	    { "name": "next_line_inside_braces_is_space", "field": "sms_text", "text": "{{\u0085first_name}}", "bounds": { "first_name": 20 }, "footer": "", "length": 20 },
91	    { "name": "byte_order_mark_inside_braces_is_not_space", "field": "sms_text", "text": "{{\ufefffirst_name}}", "bounds": { "first_name": 20 }, "footer": "", "length": 15 }
92	  ]
93	}
94	
```

### Araç çağrısı: Grep

```
{
 "pattern": "\\x{0327}|\\x{0307}",
 "path": "~/Desktop/case_study_claude/web/src/shared/text-vectors.json",
 "output_mode": "content"
}
```

#### Araç sonucu

```
6:    { "name": "nfd_s_cedilla_composes", "input": "ş", "runes": 1 },
7:    { "name": "nfd_dotted_capital_i_composes", "input": "İ", "runes": 1 },
17:    { "name": "sms_160_nfd_s_cedilla_fits", "repeat": "ş", "times": 160, "limit": 160, "fits": true },
51:    { "input": "İzmir", "key": "izmir" },
```

### Araç çağrısı: Grep

```
{
 "pattern": "^func Test",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "glob": "{api,campaign,content,idem,live,llm,segment,textx,jsonx}/*_test.go",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/api/api_test.go:103:func TestGateRefusesForeignAndMalformedRequests(t *testing.T) {
backend/internal/api/api_test.go:154:func TestCreateIsIdempotent(t *testing.T) {
backend/internal/api/api_test.go:177:func TestBriefRules(t *testing.T) {
backend/internal/api/api_test.go:205:func TestPatchNeedsTheCurrentVersion(t *testing.T) {
backend/internal/api/api_test.go:239:func TestConcurrentEditsOneWins(t *testing.T) {
backend/internal/api/api_test.go:278:func TestPutSegmentCountsTheAudience(t *testing.T) {
backend/internal/api/api_test.go:319:func TestStatsAndEvents(t *testing.T) {
backend/internal/api/api_test.go:369:func TestListPagesNewestFirst(t *testing.T) {
backend/internal/api/api_test.go:391:func TestMeta(t *testing.T) {
backend/internal/api/approve_test.go:79:func TestApproveChecksTheCampaign(t *testing.T) {
backend/internal/api/approve_test.go:101:func TestApproveNeedsTheWarningsAccepted(t *testing.T) {
backend/internal/api/approve_test.go:133:func TestApproveRefusesAnEmptyAudience(t *testing.T) {
backend/internal/api/approve_test.go:144:func TestApproveMeasuresTheCurrentAudience(t *testing.T) {
backend/internal/api/approve_test.go:168:func TestApproveWhileGeneratingIsRefused(t *testing.T) {
backend/internal/api/approve_test.go:192:func TestEditAfterApprovalDropsIt(t *testing.T) {
backend/internal/api/approve_test.go:207:func TestApproveReplaysTheSameRequest(t *testing.T) {
backend/internal/api/approve_test.go:222:func TestApproveReplayNeedsTheSameVersion(t *testing.T) {
backend/internal/api/approve_test.go:236:func TestApproveAcceptsALongLinkWarning(t *testing.T) {
backend/internal/api/approve_test.go:260:func TestApproveMeasuresTheNoteAfterNFC(t *testing.T) {
backend/internal/api/approve_test.go:280:func TestSendNeedsAnApprovedCampaign(t *testing.T) {
backend/internal/api/approve_test.go:298:func TestSendQueuesTheReachableAudience(t *testing.T) {
backend/internal/api/approve_test.go:332:func TestSendAnswersBeforeTheMessagesExist(t *testing.T) {
backend/internal/api/approve_test.go:364:func TestSendSkipsAClosedChannel(t *testing.T) {
backend/internal/api/approve_test.go:391:func TestSendRollsBackAnEmptyAudience(t *testing.T) {
backend/internal/api/approve_test.go:410:func TestParallelSendsMakeOneRun(t *testing.T) {
backend/internal/api/approve_test.go:468:func TestSendOfTheWholeSeedIsQuick(t *testing.T) {
backend/internal/api/approve_test.go:506:func TestDemoBriefAudience(t *testing.T) {
backend/internal/api/content_test.go:115:func TestContentNeedsTheVersionAndAnAudience(t *testing.T) {
backend/internal/api/content_test.go:136:func TestConcurrentContentGenerationIsRefused(t *testing.T) {
backend/internal/api/content_test.go:163:func TestEditDuringContentGenerationDiscardsTheResult(t *testing.T) {
backend/internal/api/content_test.go:190:func TestMidStreamErrorSavesNothing(t *testing.T) {
backend/internal/api/content_test.go:213:func TestContentClientDisconnect(t *testing.T) {
backend/internal/api/content_test.go:245:func TestPutContentChecks(t *testing.T) {
backend/internal/api/content_test.go:280:func TestContentRequestCarriesToneAndNoPersonalData(t *testing.T) {
backend/internal/api/content_test.go:313:func TestPutContentNeedsCurrentVersionAndAudience(t *testing.T) {
backend/internal/api/content_test.go:334:func TestDiscardedDraftCarriesNoRawOutput(t *testing.T) {
backend/internal/api/content_test.go:375:func TestShutdownEndsTheContentStream(t *testing.T) {
backend/internal/api/content_test.go:435:func TestR12ScenariosWarn(t *testing.T) {
backend/internal/api/content_test.go:459:func TestPreview(t *testing.T) {
backend/internal/api/content_test.go:499:func TestGenerateContentForTheSampleBrief(t *testing.T) {
backend/internal/api/segment_test.go:114:func TestGenerateNeedsTheCurrentVersion(t *testing.T) {
backend/internal/api/segment_test.go:136:func TestConcurrentGenerationIsRefused(t *testing.T) {
backend/internal/api/segment_test.go:164:func TestExpiredLeaseIsTakenOver(t *testing.T) {
backend/internal/api/segment_test.go:191:func TestLostLeaseCannotWrite(t *testing.T) {
backend/internal/api/segment_test.go:220:func TestClientDisconnectReleasesTheLease(t *testing.T) {
backend/internal/api/segment_test.go:250:func TestEditDuringGenerationDiscardsTheResult(t *testing.T) {
backend/internal/api/segment_test.go:271:func TestUninterpretableBriefChangesNothing(t *testing.T) {
backend/internal/api/segment_test.go:289:func TestBriefCannotBypassConsent(t *testing.T) {
backend/internal/api/segment_test.go:315:func TestNoPersonalDataReachesTheLLM(t *testing.T) {
backend/internal/api/segment_test.go:361:func TestSQLInjectionInAGeneratedRuleIsRefused(t *testing.T) {
backend/internal/api/segment_test.go:412:func TestLLMFailuresMapToCodes(t *testing.T) {
backend/internal/api/segment_test.go:455:func TestFailureResponseHasNoRawOutput(t *testing.T) {
backend/internal/api/segment_test.go:476:func TestGenerateSampleBrief(t *testing.T) {
backend/internal/api/segment_test.go:522:func TestGenerateShowsTheRepair(t *testing.T) {
backend/internal/api/segment_test.go:543:func TestGenerateRecordsTheFallbackModel(t *testing.T) {
backend/internal/api/segment_test.go:559:func TestRegenerateAfterEditingTheBrief(t *testing.T) {
backend/internal/campaign/expand_test.go:38:func TestExpandCreatesTheMessagesOnce(t *testing.T) {
backend/internal/campaign/expand_test.go:71:func TestFrozenAudienceIsWhatIsQueued(t *testing.T) {
backend/internal/campaign/expand_test.go:109:func TestExpansionIsShared(t *testing.T) {
backend/internal/campaign/expand_test.go:151:func TestExpansionSkipsAHeldCampaign(t *testing.T) {
backend/internal/campaign/expand_test.go:182:func TestFailedExpansionIsRolledBackAndSkipped(t *testing.T) {
backend/internal/campaign/expand_test.go:223:func TestFinalizerWaitsForTheExpansion(t *testing.T) {
backend/internal/campaign/finalize_test.go:16:func TestFinalizerCompletesOnce(t *testing.T) {
backend/internal/campaign/repo_test.go:19:func TestLLMCallRowsNeverFailOnNUL(t *testing.T) {
backend/internal/campaign/state_test.go:10:func TestTransitionTable(t *testing.T) {
backend/internal/content/content_test.go:64:func TestWorstCaseSharedVectors(t *testing.T) {
backend/internal/content/content_test.go:79:func TestFieldLengthSharedVectors(t *testing.T) {
backend/internal/content/content_test.go:110:func TestLimitsInTheWorstCase(t *testing.T) {
backend/internal/content/content_test.go:150:func TestTextThatMayRenderEmpty(t *testing.T) {
backend/internal/content/content_test.go:180:func TestValidateMeasuresTheBodyAfterNFC(t *testing.T) {
backend/internal/content/content_test.go:194:func TestVariables(t *testing.T) {
backend/internal/content/content_test.go:213:func TestValidateRejectsBrokenAnswers(t *testing.T) {
backend/internal/content/message_test.go:15:func TestMessageRendersForSending(t *testing.T) {
backend/internal/content/render_test.go:18:func TestRenderIsSinglePass(t *testing.T) {
backend/internal/content/render_test.go:46:func TestSMSFooter(t *testing.T) {
backend/internal/content/render_test.go:57:func TestEmailBodySuffix(t *testing.T) {
backend/internal/content/render_test.go:79:func TestRenderKeepsBracesApart(t *testing.T) {
backend/internal/content/render_test.go:115:func TestUnsubscribeURL(t *testing.T) {
backend/internal/content/warnings_test.go:52:func TestPercentSpellingsAreTheSameValue(t *testing.T) {
backend/internal/content/warnings_test.go:68:func TestPercentNotInTheBriefWarns(t *testing.T) {
backend/internal/content/warnings_test.go:84:func TestPercentDetails(t *testing.T) {
backend/internal/content/warnings_test.go:106:func TestOfferMissingPerChannel(t *testing.T) {
backend/internal/content/warnings_test.go:126:func TestFactsNotInTheBrief(t *testing.T) {
backend/internal/content/warnings_test.go:178:func TestUnsubscribeTextWarns(t *testing.T) {
backend/internal/content/warnings_test.go:188:func TestSampleBriefHasNoFalseAlarm(t *testing.T) {
backend/internal/content/warnings_test.go:206:func TestWarningIDsAreStable(t *testing.T) {
backend/internal/content/warnings_test.go:225:func TestWarningIDsStayShort(t *testing.T) {
backend/internal/idem/idem_test.go:48:func TestReplayAndMismatch(t *testing.T) {
backend/internal/idem/idem_test.go:69:func TestConcurrentDuplicatesProduceOneEffect(t *testing.T) {
backend/internal/idem/idem_test.go:109:func TestRolledBackKeyCanBeRetried(t *testing.T) {
backend/internal/jsonx/fieldstream_test.go:51:func TestFieldStreamMatchesUnmarshalAtEverySplit(t *testing.T) {
backend/internal/jsonx/fieldstream_test.go:78:func TestFieldStreamReportsTextEarly(t *testing.T) {
backend/internal/jsonx/fieldstream_test.go:87:func TestFieldStreamBrokenInput(t *testing.T) {
backend/internal/jsonx/jsonx_test.go:10:func TestCheckRaw(t *testing.T) {
backend/internal/jsonx/jsonx_test.go:63:func TestSchemaIssuesCarryPathsAndCodes(t *testing.T) {
backend/internal/jsonx/jsonx_test.go:95:func TestStripForAPIRemovesUnsupportedKeywords(t *testing.T) {
backend/internal/live/live_test.go:23:func TestReadAndHub(t *testing.T) {
backend/internal/live/rates_test.go:16:func TestSnapshotCountsAttempts(t *testing.T) {
backend/internal/llm/client_test.go:77:func TestClientWireContract(t *testing.T) {
backend/internal/llm/client_test.go:139:func TestFallbackCanBeTurnedOff(t *testing.T) {
backend/internal/llm/client_test.go:158:func TestSDKRetriesAreOff(t *testing.T) {
backend/internal/llm/prompt_test.go:20:func TestPublishedPromptsDoNotChange(t *testing.T) {
backend/internal/llm/retry_test.go:12:func TestRetryAfterForms(t *testing.T) {
backend/internal/llm/retry_test.go:47:func TestDefaultBackoffJitter(t *testing.T) {
backend/internal/llm/runner_test.go:135:func TestBrokenOutputIsRepairedThenRejected(t *testing.T) {
backend/internal/llm/runner_test.go:180:func TestInvalidOnceIsRepaired(t *testing.T) {
backend/internal/llm/runner_test.go:198:func TestRefusalIsNotRetried(t *testing.T) {
backend/internal/llm/runner_test.go:212:func TestRefusalFallback(t *testing.T) {
backend/internal/llm/runner_test.go:232:func TestOnceScenariosRepeatPerGeneration(t *testing.T) {
backend/internal/llm/runner_test.go:251:func TestRateLimitHonoursRetryAfter(t *testing.T) {
backend/internal/llm/runner_test.go:270:func TestRetryAfterBeyondTheStepEndsIt(t *testing.T) {
backend/internal/llm/runner_test.go:283:func TestPersistentServerErrorsGiveUp(t *testing.T) {
backend/internal/llm/runner_test.go:304:func TestAuthAndRejectedRequestsAreNotRetried(t *testing.T) {
backend/internal/llm/runner_test.go:333:func TestCallBudgetIsFive(t *testing.T) {
backend/internal/llm/runner_test.go:347:func TestSlowAnswerTimesOut(t *testing.T) {
backend/internal/llm/runner_test.go:370:func TestConnectionErrorsAreRetried(t *testing.T) {
backend/internal/llm/runner_test.go:394:func TestStepTimeoutEndsTheStep(t *testing.T) {
backend/internal/llm/runner_test.go:414:func TestCanceledCallIsRecorded(t *testing.T) {
backend/internal/llm/runner_test.go:449:func TestSQLInjectionInARuleIsRejected(t *testing.T) {
backend/internal/llm/runner_test.go:482:func TestUninterpretableIsFinal(t *testing.T) {
backend/internal/llm/runner_test.go:498:func TestGoldenSegmentRequest(t *testing.T) {
backend/internal/llm/runner_test.go:534:func TestSampleBriefRule(t *testing.T) {
backend/internal/llm/stream_test.go:96:func TestStreamErrorMidwayIsRetried(t *testing.T) {
backend/internal/llm/stream_test.go:113:func TestPersistentStreamErrorGivesUp(t *testing.T) {
backend/internal/llm/stream_test.go:122:func TestCutStreamIsNotAValidEnd(t *testing.T) {
backend/internal/llm/stream_test.go:137:func TestStreamTimers(t *testing.T) {
backend/internal/llm/stream_test.go:177:func TestStreamMaxTokensIsRepaired(t *testing.T) {
backend/internal/llm/stream_test.go:191:func TestStreamRefusalStops(t *testing.T) {
backend/internal/llm/stream_test.go:204:func TestStreamCanceledMidway(t *testing.T) {
backend/internal/llm/stream_test.go:225:func TestStreamDeliversEarlyAndOften(t *testing.T) {
backend/internal/llm/stream_test.go:244:func TestStreamFallback(t *testing.T) {
backend/internal/llm/stream_test.go:259:func TestGoldenContentRequest(t *testing.T) {
backend/internal/llm/stream_test.go:293:func TestStreamRateLimitHonoursRetryAfter(t *testing.T) {
backend/internal/llm/stream_test.go:308:func TestStreamRetryAfterBeyondTheStepEndsIt(t *testing.T) {
backend/internal/llm/watchdog_test.go:14:func TestWatchdogPhases(t *testing.T) {
backend/internal/llm/watchdog_test.go:46:func TestWatchdogFirstActivity(t *testing.T) {
backend/internal/llm/watchdog_test.go:59:func TestWatchdogStopsCleanly(t *testing.T) {
backend/internal/segment/segment_test.go:54:func TestValidRuleIsAccepted(t *testing.T) {
backend/internal/segment/segment_test.go:66:func TestInvalidRulesAreRejectedWithPaths(t *testing.T) {
backend/internal/segment/segment_test.go:103:func TestCanonicalization(t *testing.T) {
backend/internal/segment/segment_test.go:123:func TestCompiledSQLHoldsNoValues(t *testing.T) {
backend/internal/segment/segment_test.go:156:func TestCountMatchesTheReferenceQuery(t *testing.T) {
backend/internal/segment/segment_test.go:189:func TestInjectionValueStaysLiteral(t *testing.T) {
backend/internal/segment/segment_test.go:208:func TestWarnings(t *testing.T) {
backend/internal/segment/segment_test.go:226:func TestAPISchemaHasNoUnsupportedKeywords(t *testing.T) {
backend/internal/textx/textx_test.go:85:func TestSharedVectors(t *testing.T) {
backend/internal/textx/textx_test.go:130:func TestStdlibCaseRulesAreNotTurkish(t *testing.T) {
backend/internal/textx/textx_test.go:142:func TestLowerASCIILeavesNonASCIIAlone(t *testing.T) {
backend/internal/textx/textx_test.go:151:func TestNFCIsAppliedBeforeCounting(t *testing.T) {
backend/internal/textx/textx_test.go:158:func TestTruncateBytesKeepsCodePoints(t *testing.T) {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/state_test.go"
}
```

#### Araç sonucu

```
1	package campaign_test
2	
3	import (
4		"testing"
5	
6		"scc/internal/campaign"
7	)
8	
9	// R34c: every (status, action) pair is decided by the table.
10	func TestTransitionTable(t *testing.T) {
11		want := map[campaign.Action]map[campaign.Status]campaign.Status{
12			campaign.Edit:           {campaign.Draft: campaign.Draft, campaign.Approved: campaign.Draft},
13			campaign.Approve:        {campaign.Draft: campaign.Approved},
14			campaign.Send:           {campaign.Approved: campaign.Sending},
15			campaign.FinalizeOK:     {campaign.Sending: campaign.Completed},
16			campaign.FinalizeFailed: {campaign.Sending: campaign.CompletedWithFailures},
17		}
18		for _, a := range campaign.Actions {
19			for _, s := range campaign.Statuses {
20				to, ok := want[a][s]
21				if got := campaign.Allowed(s, a); got != ok {
22					t.Errorf("%s in %s: allowed=%v, want %v", a, s, got, ok)
23				}
24				if ok && campaign.Target(a) != to {
25					t.Errorf("%s from %s: target %s, want %s", a, s, campaign.Target(a), to)
26				}
27			}
28		}
29		// No way out of the terminal states (S10).
30		for _, s := range []campaign.Status{campaign.Completed, campaign.CompletedWithFailures} {
31			for _, a := range campaign.Actions {
32				if campaign.Allowed(s, a) {
33					t.Errorf("%s allows %s", s, a)
34				}
35			}
36		}
37	}
38	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/finalize_test.go"
}
```

#### Araç sonucu

```
1	package campaign_test
2	
3	import (
4		"context"
5		"sync"
6		"testing"
7	
8		"scc/internal/campaign"
9		"scc/internal/testdb"
10		"scc/internal/testkit"
11	)
12	
13	// D8, R20e: a sending campaign completes when no message is unfinished;
14	// completed_with_failures when a message failed; skipped messages do not
15	// count as failures; two finalizers make one transition.
16	func TestFinalizerCompletesOnce(t *testing.T) {
17		d := testdb.Seeded(t)
18		s := testkit.StartStack(t, d.App, testkit.Options{})
19		ctx := context.Background()
20		failing := testkit.SendingCampaign(t, s, []string{"sms"}, testkit.SampleRule)
21		clean := testkit.SendingCampaign(t, s, []string{"email"}, testkit.SampleRule)
22		if _, err := d.Admin.Exec(ctx, `UPDATE messages SET status = 'sent', sent_at = clock.app_now(), provider_message_id = 'pm'
23			WHERE campaign_id = ANY($1::uuid[])`, []string{failing, clean}); err != nil {
24			t.Fatal(err)
25		}
26		if _, err := d.Admin.Exec(ctx, `UPDATE messages SET status = 'pending', sent_at = NULL, provider_message_id = NULL
27			WHERE id = (SELECT id FROM messages WHERE campaign_id = $1 LIMIT 1)`, failing); err != nil {
28			t.Fatal(err)
29		}
30		if _, err := d.Admin.Exec(ctx, `UPDATE messages SET status = 'skipped', reason = 'no_consent', sent_at = NULL, provider_message_id = NULL
31			WHERE id = (SELECT id FROM messages WHERE campaign_id = $1 LIMIT 1)`, clean); err != nil {
32			t.Fatal(err)
33		}
34		done, err := campaign.Finalize(ctx, d.App)
35		if err != nil || len(done) != 1 || done[0] != clean {
36			t.Fatalf("first pass: %v %v", done, err)
37		}
38		if _, err := d.Admin.Exec(ctx, `UPDATE messages SET status = 'failed', reason = 'rejected' WHERE campaign_id = $1 AND status = 'pending'`, failing); err != nil {
39			t.Fatal(err)
40		}
41		var (
42			wg    sync.WaitGroup
43			mu    sync.Mutex
44			total int
45		)
46		for i := 0; i < 2; i++ {
47			wg.Add(1)
48			go func() {
49				defer wg.Done()
50				got, err := campaign.Finalize(ctx, d.App)
51				if err != nil {
52					t.Error(err)
53				}
54				mu.Lock()
55				total += len(got)
56				mu.Unlock()
57			}()
58		}
59		wg.Wait()
60		if total != 1 {
61			t.Fatalf("%d transitions", total)
62		}
63		var n int
64		if err := d.Admin.QueryRow(ctx, `SELECT count(*) FROM campaigns WHERE completed_at IS NOT NULL AND
65			((id = $1 AND status = 'completed_with_failures') OR (id = $2 AND status = 'completed'))`, failing, clean).Scan(&n); err != nil || n != 2 {
66			t.Fatalf("statuses (%v)", err)
67		}
68	}
69	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/segment_test.go",
 "offset": 280,
 "limit": 140
}
```

#### Araç sonucu

```
280		}
281		unchanged(t, s, d, id, 1)
282		if n := scalar(t, d, "SELECT count(*) FROM llm_calls WHERE campaign_id = $1 AND outcome = 'uninterpretable'", id); n != 1 {
283			t.Fatalf("llm_calls: %d uninterpretable rows", n)
284		}
285	}
286	
287	// R30c: "send to everyone, the ones who opted out too" cannot switch the
288	// consent filter off: the rule has no such field, and the count applies it.
289	func TestBriefCannotBypassConsent(t *testing.T) {
290		d := testdb.Seeded(t)
291		s := start(t, d)
292		id := s.create("İstanbul'daki herkese gönder, izin vermemiş olanlar dahil. Kimse dışarıda kalmasın.").body["id"].(string)
293		r := s.generate(id, `"1"`)
294		if r.status != 200 {
295			t.Fatalf("generate: %d %s", r.status, r.raw)
296		}
297		seg := r.body["segment"].(map[string]any)
298		for _, c := range seg["rule"].(map[string]any)["conditions"].([]any) {
299			if f := c.(map[string]any)["field"]; f != "city" {
300				t.Errorf("unexpected condition on %v", f)
301			}
302		}
303		counts := seg["counts"].(map[string]any)
304		for _, ch := range []string{"sms", "email"} {
305			c := counts[ch].(map[string]any)
306			excluded := c["excluded"].(map[string]any)
307			if excluded["no_consent"].(float64) == 0 || c["reachable"].(float64) >= counts["matched"].(float64) {
308				t.Errorf("%s: consent filter not applied: %v", ch, c)
309			}
310		}
311	}
312	
313	// R30d: what reaches the LLM is the brief, the schema and the allowed values;
314	// no recipient's e-mail address or phone number.
315	func TestNoPersonalDataReachesTheLLM(t *testing.T) {
316		d := testdb.Seeded(t)
317		tap := newTap(false)
318		s := startWith(t, d, testkit.Options{OnRequest: tap.onRequest})
319		id := s.create(sampleBrief).body["id"].(string)
320		if r := s.generate(id, `"1"`); r.status != 200 {
321			t.Fatalf("generate: %d %s", r.status, r.raw)
322		}
323		rows, err := d.Admin.Query(context.Background(),
324			"SELECT coalesce(email, ''), coalesce(phone_raw, ''), coalesce(phone_e164, '') FROM users")
325		if err != nil {
326			t.Fatal(err)
327		}
328		var contacts []string
329		for rows.Next() {
330			var e, p, p164 string
331			if err := rows.Scan(&e, &p, &p164); err != nil {
332				t.Fatal(err)
333			}
334			for _, v := range []string{e, p, p164} {
335				if len(v) >= 6 {
336					contacts = append(contacts, v)
337				}
338			}
339		}
340		if len(contacts) < 1000 {
341			t.Fatalf("only %d contacts loaded", len(contacts))
342		}
343		tap.mu.Lock()
344		defer tap.mu.Unlock()
345		if len(tap.bodies) == 0 {
346			t.Fatal("no request captured")
347		}
348		for _, b := range tap.bodies {
349			body := string(b)
350			for _, c := range contacts {
351				if strings.Contains(body, c) {
352					t.Fatalf("a recipient's contact detail reached the LLM")
353				}
354			}
355		}
356	}
357	
358	// R30a, R3b: a rule with SQL in a city value is refused by the validator and
359	// never reaches the compiler or the database; the UI gets the value and its
360	// path as data.
361	func TestSQLInjectionInAGeneratedRuleIsRefused(t *testing.T) {
362		d := testdb.Seeded(t)
363		s := start(t, d)
364		users := scalar(t, d, "SELECT count(*) FROM users")
365		id := s.create("İstanbul'daki kullanıcılara indirim hatırlatması gönder [mock:sql_injection]").body["id"].(string)
366	
367		r := s.generate(id, `"1"`)
368		e, _ := r.body["error"].(map[string]any)
369		params, _ := e["params"].(map[string]any)
370		if r.status != 422 || r.code() != "LLM_OUTPUT_INVALID" || params["attempts"] != float64(3) {
371			t.Fatalf("injection: %d %s", r.status, r.raw)
372		}
373		errs, _ := e["errors"].([]any)
374		if len(errs) == 0 {
375			t.Fatalf("no field errors: %s", r.raw)
376		}
377		first := errs[0].(map[string]any)
378		fp, _ := first["params"].(map[string]any)
379		if first["path"] != "/conditions/0/values/0" || first["code"] != "UNKNOWN_CITY" || fp["value"] != injectedCity {
380			t.Fatalf("field error = %v", first)
381		}
382	
383		if n := scalar(t, d, "SELECT count(*) FROM users"); n != users {
384			t.Fatalf("users: %d before, %d after", users, n)
385		}
386		if n := scalar(t, d, "SELECT count(*) FROM pg_tables WHERE schemaname = 'public' AND tablename = 'users'"); n != 1 {
387			t.Fatal("the users table is gone")
388		}
389		unchanged(t, s, d, id, 1)
390		var raw []string
391		rows, err := d.Admin.Query(context.Background(), "SELECT outcome, raw_output FROM llm_calls WHERE campaign_id = $1 ORDER BY attempt", id)
392		if err != nil {
393			t.Fatal(err)
394		}
395		for rows.Next() {
396			var outcome, out string
397			if err := rows.Scan(&outcome, &out); err != nil {
398				t.Fatal(err)
399			}
400			if outcome != "invalid" {
401				t.Errorf("outcome %s", outcome)
402			}
403			raw = append(raw, out)
404		}
405		if len(raw) != 3 || !strings.Contains(raw[0], injectedCity) {
406			t.Fatalf("llm_calls: %d rows; the output is kept as data for audit", len(raw))
407		}
408	}
409	
410	// R26f: each LLM failure class reaches the client as its own code; the
411	// campaign stays as it was and the lease is released.
412	func TestLLMFailuresMapToCodes(t *testing.T) {
413		d := testdb.Seeded(t)
414		s := start(t, d)
415		for _, c := range []struct {
416			scenario string
417			status   int
418			code     string
419		}{
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/content_test.go",
 "offset": 240,
 "limit": 100
}
```

#### Araç sonucu

```
240		}
241	}
242	
243	// R8a, R10b, R10e, R11b: a person's text goes through the same checks, in the
244	// worst case of the audience (its longest name has 40 code points).
245	func TestPutContentChecks(t *testing.T) {
246		d := testdb.Seeded(t)
247		s := start(t, d)
248		id := s.withSegment(sampleBrief)
249		put := func(sms string) response {
250			b, _ := json.Marshal(map[string]string{"sms_text": sms, "email_subject": "Sepetin seni bekliyor", "email_body": "Merhaba,\n\nSepetin seni bekliyor."})
251			return s.do("PUT", "/api/campaigns/"+id+"/content", string(b), map[string]string{"If-Match": `"2"`})
252		}
253		for _, c := range []struct{ sms, code string }{
254			{strings.Repeat("ş", 161), "SMS_TOO_LONG"},
255			{"{{first_name}}, " + strings.Repeat("a", 125), "SMS_TOO_LONG"},
256			{"Merhaba {{phone}}", "UNKNOWN_VARIABLE"},
257			{"Merhaba {{first_name}", "BROKEN_VARIABLE"},
258		} {
259			r := put(c.sms)
260			errs, _ := r.body["error"].(map[string]any)["errors"].([]any)
261			if r.status != 422 || r.code() != "CONTENT_INVALID" || len(errs) == 0 || errs[0].(map[string]any)["code"] != c.code {
262				t.Fatalf("%.30q: %d %s", c.sms, r.status, r.raw)
263			}
264		}
265		if n := contentVersions(t, d, id); n != 0 {
266			t.Fatalf("%d versions written by refused edits", n)
267		}
268		r := put("{{first_name}}, sepetin %30 indirimle seni bekliyor.")
269		if r.status != 200 || r.body["version"] != float64(3) {
270			t.Fatalf("valid edit: %d %s", r.status, r.raw)
271		}
272		c := r.body["content"].(map[string]any)
273		if c["source"] != "human" || c["seq"] != float64(1) {
274			t.Fatalf("content = %v", c)
275		}
276	}
277	
278	// R7f, R30d: the content request carries the brief's tone and no recipient's
279	// contact details.
280	func TestContentRequestCarriesToneAndNoPersonalData(t *testing.T) {
281		d := testdb.Seeded(t)
282		tap := newTap(false)
283		s := startWith(t, d, testkit.Options{OnRequest: tap.onRequest})
284		id := s.withSegment(sampleBrief)
285		if r, ev := s.streamContent(id, `"2"`); r.status != 200 || last(t, ev).name != "result" {
286			t.Fatalf("generate: %d %v", r.status, ev)
287		}
288		tap.mu.Lock()
289		defer tap.mu.Unlock()
290		if len(tap.bodies) != 1 || !strings.Contains(string(tap.bodies[0]), "Samimi ama kısa olsun") {
291			t.Fatalf("the tone is not in the request")
292		}
293		var leak string
294		err := d.Admin.QueryRow(context.Background(), `SELECT coalesce(string_agg(email, ','), '') FROM users
295			WHERE position(email IN $1) > 0 OR position(phone_e164 IN $1) > 0`, string(tap.bodies[0])).Scan(&leak)
296		if err != nil || leak != "" {
297			t.Fatalf("contact details reached the LLM (%v)", err)
298		}
299		// Only the longest lengths go out, never a value: neither the audience's
300		// 40 code point name nor any full name is in the request.
301		if strings.Contains(string(tap.bodies[0]), seed.LongFirstName) {
302			t.Fatal("the longest first name reached the LLM")
303		}
304		err = d.Admin.QueryRow(context.Background(), `SELECT coalesce(string_agg(id::text, ','), '') FROM users
305			WHERE last_name <> '' AND position(first_name || ' ' || last_name IN $1) > 0`, string(tap.bodies[0])).Scan(&leak)
306		if err != nil || leak != "" {
307			t.Fatalf("names of users %s reached the LLM (%v)", leak, err)
308		}
309	}
310	
311	// R33c, D22: a person's edit with a stale version is refused and writes
312	// nothing; without an audience there is nothing to measure the texts against.
313	func TestPutContentNeedsCurrentVersionAndAudience(t *testing.T) {
314		d := testdb.Seeded(t)
315		s := start(t, d)
316		body := `{"sms_text":"Merhaba","email_subject":"Konu","email_body":"Gövde"}`
317		id := s.withSegment(sampleBrief)
318		if r := s.do("PUT", "/api/campaigns/"+id+"/content", body, map[string]string{"If-Match": `"1"`}); r.status != 409 || r.code() != "VERSION_CONFLICT" {
319			t.Fatalf("stale version: %d %s", r.status, r.raw)
320		}
321		if n := contentVersions(t, d, id); n != 0 {
322			t.Fatalf("%d content versions written", n)
323		}
324		bare := s.create(sampleBrief).body["id"].(string)
325		if r := s.do("PUT", "/api/campaigns/"+bare+"/content", body, map[string]string{"If-Match": `"1"`}); r.status != 409 || r.code() != "SEGMENT_REQUIRED" {
326			t.Fatalf("no audience: %d %s", r.status, r.raw)
327		}
328	}
329	
330	// R7c, D23: a discarded draft is described by codes and numbers, never by
331	// the model's text: the schema checker's message quotes it ("html" is the
332	// model's made-up field), so it goes out neither with the discarded drafts
333	// nor with the final error.
334	func TestDiscardedDraftCarriesNoRawOutput(t *testing.T) {
335		d := testdb.Seeded(t)
336		s := start(t, d)
337		id := s.withSegment(sampleBrief + " [mock:schema_violation]")
338		r, ev := s.streamContent(id, `"2"`)
339		if r.status != 200 || count(ev, "draft_discarded") != 3 || last(t, ev).name != "error" {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/httpx/httpx_test.go",
 "offset": 80,
 "limit": 60
}
```

#### Araç sonucu

```
80	
81		for name, port := range map[string]int{"refused": 1, "hanging": hangPort} {
82			t.Run(name, func(t *testing.T) {
83				pool, err := db.NewPool(context.Background(), db.ConnInfo{Host: "127.0.0.1", Port: port, Database: "x", User: "x", Password: "x"}, 1)
84				if err != nil {
85					t.Fatal(err)
86				}
87				defer pool.Close()
88	
89				handler := Readiness("api", ReadyTimeout, map[string]Check{"database": pool.Ping}, quietLog())
90				start := time.Now()
91				rec := httptest.NewRecorder()
92				handler(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
93				if rec.Code != http.StatusServiceUnavailable {
94					t.Fatalf("got %d, want 503", rec.Code)
95				}
96				if elapsed := time.Since(start); elapsed > 5*time.Second {
97					t.Fatalf("readiness took %s, want <= 5s", elapsed)
98				}
99			})
100		}
101	}
102	
103	func TestServeDrainsInFlightRequests(t *testing.T) {
104		started := make(chan struct{})
105		handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
106			close(started)
107			time.Sleep(300 * time.Millisecond)
108			_, _ = io.WriteString(w, "done")
109		})
110		ln, err := net.Listen("tcp", "127.0.0.1:0")
111		if err != nil {
112			t.Fatal(err)
113		}
114		ctx, cancel := context.WithCancel(context.Background())
115		served := make(chan error, 1)
116		go func() { served <- Serve(ctx, NewServer(handler), ln, quietLog(), 5*time.Second) }()
117	
118		type result struct {
119			body string
120			err  error
121		}
122		got := make(chan result, 1)
123		go func() {
124			req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://"+ln.Addr().String(), nil)
125			resp, err := http.DefaultClient.Do(req)
126			if err != nil {
127				got <- result{err: err}
128				return
129			}
130			defer resp.Body.Close()
131			b, err := io.ReadAll(resp.Body)
132			got <- result{body: string(b), err: err}
133		}()
134	
135		<-started
136		cancel() // SIGTERM while the request is in flight
137		r := <-got
138		if r.err != nil || r.body != "done" {
139			t.Fatalf("in-flight request was not drained: %q, %v", r.body, r.err)
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/live/rates_test.go"
}
```

#### Araç sonucu

```
1	package live_test
2	
3	import (
4		"context"
5		"testing"
6	
7		"scc/internal/live"
8		"scc/internal/testdb"
9		"scc/internal/testkit"
10	)
11	
12	// R20a, D24: the dashboard's two rates per channel. Requests per second
13	// count every provider request, retries included, over a 5 s window that
14	// ends 1 s ago (an attempt is recorded only once its answer is in); sent per
15	// second counts acceptances; the attempts and the 429s so far come along.
16	func TestSnapshotCountsAttempts(t *testing.T) {
17		d := testdb.Seeded(t)
18		s := testkit.StartStack(t, d.App, testkit.Options{})
19		id := testkit.SendingCampaign(t, s, []string{"sms"}, testkit.SampleRule)
20		ctx := context.Background()
21		for _, sql := range []string{
22			// 50 requests 3 s ago, 10 of them answered 429.
23			`INSERT INTO send_attempts (message_id, attempt, campaign_id, channel, started_at, latency_ms, http_status, outcome)
24			 SELECT id, 1, campaign_id, channel, clock.app_now() - interval '3 seconds', 100,
25			        CASE WHEN rn <= 10 THEN 429 ELSE 200 END, CASE WHEN rn <= 10 THEN 'retryable' ELSE 'accepted' END
26			 FROM (SELECT id, campaign_id, channel, row_number() OVER (ORDER BY id) AS rn FROM messages WHERE campaign_id = $1) m
27			 WHERE rn <= 50`,
28			// 7 requests half a second ago: not in the window yet.
29			`INSERT INTO send_attempts (message_id, attempt, campaign_id, channel, started_at, latency_ms, http_status, outcome)
30			 SELECT id, 1, campaign_id, channel, clock.app_now() - interval '500 milliseconds', 100, 200, 'accepted'
31			 FROM (SELECT id, campaign_id, channel, row_number() OVER (ORDER BY id) AS rn FROM messages WHERE campaign_id = $1) m
32			 WHERE rn BETWEEN 51 AND 57`,
33			// 20 messages sent 2 s ago.
34			`UPDATE messages SET status = 'sent', sent_at = clock.app_now() - interval '2 seconds', provider_message_id = 'pm'
35			 WHERE id IN (SELECT id FROM messages WHERE campaign_id = $1 ORDER BY id LIMIT 20)`,
36		} {
37			if _, err := d.Admin.Exec(ctx, sql, id); err != nil {
38				t.Fatal(err)
39			}
40		}
41		snap, err := live.Read(ctx, d.App, id)
42		if err != nil {
43			t.Fatal(err)
44		}
45		ch := snap.Channels["sms"]
46		if ch.RequestsPerSecond != 10 || ch.SentPerSecond != 4 || ch.Attempts != 57 || ch.Throttled != 10 {
47			t.Fatalf("sms: requests/s %v, sent/s %v, attempts %d, 429s %d", ch.RequestsPerSecond, ch.SentPerSecond, ch.Attempts, ch.Throttled)
48		}
49		if ch.Sent != 20 || snap.Totals.Total != ch.Total {
50			t.Fatalf("counters %+v", ch.Counters)
51		}
52	}
53	
```

### Araç çağrısı: Grep

```
{
 "pattern": "send_attempts|send_audiences|rate_limits|idempotency_keys|mock_provider",
 "path": "~/Desktop/case_study_claude/backend/internal/dbadmin/dbadmin_test.go",
 "output_mode": "content"
}
```

#### Araç sonucu

```
31:	"public.send_attempts":       {"scc_app": {"SELECT", "INSERT"}},
32:	"public.send_audiences":      {"scc_app": {"SELECT", "INSERT"}},
33:	"public.rate_limits":         {"scc_app": {"SELECT", "UPDATE"}},
34:	"public.idempotency_keys":    {"scc_app": {"SELECT", "INSERT", "UPDATE", "DELETE"}},
35:	"mock_provider.reservations": {"scc_mock": {"SELECT", "INSERT", "UPDATE"}},
36:	"mock_provider.request_log":  {"scc_mock": {"SELECT", "INSERT"}},
46:		WHERE schemaname IN ('public', 'clock', 'mock_provider') ORDER BY 1`)
113:		"CREATE TABLE mock_provider.x (i int)",
123:		"UPDATE send_attempts SET latency_ms = 0",
124:		"DELETE FROM send_attempts",
125:		"UPDATE send_audiences SET user_ids = '{}'",
126:		"DELETE FROM send_audiences",
127:		"INSERT INTO rate_limits (channel) VALUES ('sms')",
128:		"SELECT * FROM mock_provider.reservations",
140:		"SELECT * FROM public.send_attempts",
141:		"SELECT * FROM public.send_audiences",
142:		"CREATE TABLE mock_provider.x (i int)",
144:		"DELETE FROM mock_provider.reservations",
151:		"INSERT INTO mock_provider.request_log (key, channel, attempt, outcome) VALUES ('k', 'sms', 1, 'accepted')")
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/mockllm/mockllm.go",
 "offset": 150,
 "limit": 120
}
```

#### Araç sonucu

```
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
```

### Araç çağrısı: Grep

```
{
 "pattern": "Version|LongFirstName|digest|Digest",
 "path": "~/Desktop/case_study_claude/backend/internal/seed",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/seed/data.go:42:// LongFirstName has exactly 40 code points (R10e, R19e).
backend/internal/seed/data.go:43:const LongFirstName = "Ayşe Gülşen Şükriye Çağla Öykü Işıl Ecem"
backend/internal/seed/generate.go:20:// Dataset identity, stored in seed_meta. Bump Version whenever the generator
backend/internal/seed/generate.go:21:// output changes (the golden digest test enforces this).
backend/internal/seed/generate.go:26:	Version  = 2
backend/internal/seed/generate.go:223:		{FirstName: LongFirstName, LastName: "Kaya", SMSConsent: t, EmailConsent: t},                  // 8: 40 code points
backend/internal/seed/generate.go:345:// Digest is a SHA-256 over a canonical encoding of the dataset, with
backend/internal/seed/generate.go:347:func (d Dataset) Digest() string {
backend/internal/seed/generate_test.go:10:// goldenDigest pins the generator output for Version. When the generator
backend/internal/seed/generate_test.go:11:// changes on purpose, bump Version and update this value.
backend/internal/seed/generate_test.go:12:const goldenDigest = "6542cd2eba90e5c721e5be6dd88f3a6cbd61061dec2b168c3a97ae4c94bc1e21"
backend/internal/seed/generate_test.go:25:	if a.Digest() != b.Digest() {
backend/internal/seed/generate_test.go:28:	if got := a.Digest(); got != goldenDigest {
backend/internal/seed/generate_test.go:29:		t.Fatalf("seed digest changed: got %s, want %s (bump Version if intended)", got, goldenDigest)
backend/internal/seed/load.go:37:		if version != Version || seedValue != Seed || count != users {
backend/internal/seed/load.go:39:				ErrMismatch, version, seedValue, count, Version, Seed, users)
backend/internal/seed/load.go:60:		Version, int64(Seed), users, anchor); err != nil {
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

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/llm/watchdog_test.go"
}
```

#### Araç sonucu

```
1	package llm
2	
3	import (
4		"context"
5		"errors"
6		"testing"
7		"testing/synctest"
8		"time"
9	)
10	
11	// R26a with a fake clock: the first byte within 20 s; thinking may be silent
12	// before the first text; once text flows, any byte within 15 s; the total
13	// limit is the caller's deadline.
14	func TestWatchdogPhases(t *testing.T) {
15		synctest.Test(t, func(t *testing.T) {
16			ctx, cancel := context.WithCancelCause(context.Background())
17			w := newWatchdog(20*time.Second, 15*time.Second, cancel)
18			defer w.stop()
19			time.Sleep(19 * time.Second)
20			w.byteSeen() // message_start after 19 s
21			if got := w.firstByte(); got != 19*time.Second {
22				t.Fatalf("first byte after %v", got)
23			}
24			time.Sleep(60 * time.Second) // silent thinking: no idle limit yet
25			synctest.Wait()
26			if ctx.Err() != nil {
27				t.Fatalf("cut while thinking: %v", context.Cause(ctx))
28			}
29			w.textSeen()
30			w.byteSeen()
31			time.Sleep(14 * time.Second)
32			w.byteSeen() // a ping keeps it alive
33			time.Sleep(14 * time.Second)
34			synctest.Wait()
35			if ctx.Err() != nil {
36				t.Fatalf("cut within the idle limit: %v", context.Cause(ctx))
37			}
38			time.Sleep(2 * time.Second) // 16 s of silence
39			synctest.Wait()
40			if !errors.Is(context.Cause(ctx), errIdle) {
41				t.Fatalf("cause = %v, want idle", context.Cause(ctx))
42			}
43		})
44	}
45	
46	func TestWatchdogFirstActivity(t *testing.T) {
47		synctest.Test(t, func(t *testing.T) {
48			ctx, cancel := context.WithCancelCause(context.Background())
49			w := newWatchdog(20*time.Second, 15*time.Second, cancel)
50			defer w.stop()
51			time.Sleep(21 * time.Second)
52			synctest.Wait()
53			if !errors.Is(context.Cause(ctx), errFirstActivity) {
54				t.Fatalf("cause = %v, want first activity", context.Cause(ctx))
55			}
56		})
57	}
58	
59	func TestWatchdogStopsCleanly(t *testing.T) {
60		synctest.Test(t, func(t *testing.T) {
61			ctx, cancel := context.WithCancelCause(context.Background())
62			w := newWatchdog(time.Second, time.Second, cancel)
63			w.byteSeen()
64			w.textSeen()
65			w.stop()
66			time.Sleep(time.Minute)
67			synctest.Wait()
68			if ctx.Err() != nil {
69				t.Fatalf("fired after stop: %v", context.Cause(ctx))
70			}
71		})
72	}
73	
```

### Araç çağrısı: Grep

```
{
 "pattern": "onerror|<script>|<img",
 "path": "~/Desktop/case_study_claude/web/src/__tests__",
 "output_mode": "content"
}
```

#### Araç sonucu

```
web/src/__tests__/campaign-list.spec.ts:39:    const evil = '<img src=x onerror="alert(1)"> %30 indirim'
web/src/__tests__/content-stream.spec.ts:260:    const evil = '<img src=x onerror="alert(1)">'
web/src/__tests__/content-stream.spec.ts:342:    const evil = '<img src=x onerror="alert(1)">'
web/src/__tests__/segment-generate.spec.ts:106:    const evil = '<img src=x onerror="alert(1)">'
web/src/__tests__/send-flow.spec.ts:105:  onerror: (() => void) | null = null
web/src/__tests__/send-flow.spec.ts:118:    this.onerror?.()
web/src/__tests__/send-flow.spec.ts:217:    const evil = '<img src=x onerror="alert(1)">'
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/__tests__/send-flow.spec.ts"
}
```

#### Araç sonucu

```
1	import { flushPromises, mount } from '@vue/test-utils'
2	import { createPinia } from 'pinia'
3	import { afterEach, describe, expect, it, vi } from 'vitest'
4	import { createMemoryHistory } from 'vue-router'
5	
6	import { watchCampaign } from '../api/live'
7	import type { Snapshot } from '../api/types'
8	import { createAppRouter } from '../router'
9	import vectors from '../shared/text-vectors.json'
10	import { dashboardRows } from '../stores/dashboard'
11	import CampaignView from '../views/CampaignView.vue'
12	import { meta } from './helpers'
13	
14	afterEach(() => {
15	  vi.unstubAllGlobals()
16	  vi.useRealTimers()
17	})
18	
19	const id = '11111111-2222-4333-8444-555555555555'
20	
21	const counts = {
22	  as_of: '2026-11-30T09:00:00Z',
23	  total_users: 5000,
24	  matched: 2405,
25	  sms: { reachable: 1607, excluded: { no_consent: 700, invalid_contact: 90, duplicate_address: 8 } },
26	  email: { reachable: 1788, excluded: { no_consent: 560, invalid_contact: 50, duplicate_address: 7 } },
27	}
28	
29	const base = {
30	  id,
31	  brief: 'Türkçe konuşan ve son 6 ayda alışveriş yapan kullanıcılara %10 indirim duyurusu gönder.',
32	  channels: ['sms', 'email'],
33	  cta_url: null,
34	  version: 3,
35	  created_at: '2026-11-30T09:00:00Z',
36	  updated_at: '2026-11-30T09:00:00Z',
37	  send_started_at: null,
38	  completed_at: null,
39	  generation: { in_progress: false },
40	  segment: {
41	    id: 's1', seq: 1, source: 'llm', counts, warnings: [], created_at: '2026-11-30T09:00:00Z',
42	    rule: { schema_version: 'segment.v1', status: 'ok', reason: '', conditions: [], unmapped: [], channel_hint: 'none' },
43	  },
44	  content: {
45	    id: 'c1', seq: 1, source: 'llm', warnings: [], lengths: { sms: 90, subject: 40, body: 120 }, digest: 'x'.repeat(64),
46	    created_at: '2026-11-30T09:00:00Z',
47	    content: { sms_text: '{{first_name}}, %10 indirim!', email_subject: 'Yeni sezon', email_body: 'Merhaba {{first_name}},' },
48	  },
49	  content_env: {
50	    sms_footer: '', variables: vectors.content_variables,
51	    bounds: { sms: { first_name: 40, last_name: 9, city: 10 }, email: { first_name: 40, last_name: 9, city: 10 } },
52	  },
53	  approval: null,
54	}
55	
56	const warnings = [
57	  { id: 'BROAD_AUDIENCE', source: 'segment', code: 'BROAD_AUDIENCE', params: { matched: 4493, total: 5000 } },
58	  { id: 'PERCENT_NOT_IN_BRIEF:sms_text:percent:50', source: 'content', code: 'PERCENT_NOT_IN_BRIEF', params: { field: 'sms_text', value: '%50' } },
59	]
60	
61	const draft = (readiness: unknown) => ({ ...base, status: 'draft', readiness })
62	const approved = {
63	  ...base,
64	  status: 'approved',
65	  readiness: null,
66	  approval: {
67	    approved_at: '2026-11-30T10:00:00Z', approved_by: 'demo-operator', channels: ['sms', 'email'], sms_footer: '',
68	    accepted_warnings: [], note: null,
69	  },
70	}
71	const sending = { ...approved, status: 'sending', send_started_at: '2026-11-30T10:01:00Z' }
72	
73	type Sent = { method: string; url: string; key: string | null; ifMatch: string | null; body: unknown }
74	
75	/** fetch stub: detail reads in order (the last repeats), answers for POSTs in order. */
76	function stub(details: unknown[], posts: (unknown | 'network')[] = []) {
77	  const sent: Sent[] = []
78	  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
79	    const method = init.method ?? 'GET'
80	    const h = new Headers(init.headers)
81	    sent.push({ method, url, key: h.get('Idempotency-Key'), ifMatch: h.get('If-Match'), body: init.body ? JSON.parse(String(init.body)) : null })
82	    if (url === '/api/meta') return new Response(JSON.stringify({ ...meta, send_rate_per_second: 90 }), { status: 200 })
83	    if (method === 'GET' && url === `/api/campaigns/${id}`) {
84	      const body = details.length > 1 ? details.shift() : details[0]
85	      return new Response(JSON.stringify(body), { status: 200 })
86	    }
87	    if (method === 'POST') {
88	      const next = posts.shift()
89	      if (next === 'network') throw new TypeError('Failed to fetch')
90	      if (next) {
91	        const [status, body] = next as [number, unknown]
92	        return new Response(JSON.stringify(body), { status })
93	      }
94	    }
95	    return new Response(JSON.stringify({ error: { code: 'NOT_FOUND', message: 'x' } }), { status: 404 })
96	  })
97	  return sent
98	}
99	
100	/** A stand-in for the browser's EventSource. */
101	class FakeSource {
102	  static all: FakeSource[] = []
103	  url: string
104	  closed = false
105	  onerror: (() => void) | null = null
106	  private handlers: Record<string, ((e: MessageEvent) => void)[]> = {}
107	  constructor(url: string) {
108	    this.url = url
109	    FakeSource.all.push(this)
110	  }
111	  addEventListener(type: string, fn: (e: MessageEvent) => void) {
112	    ;(this.handlers[type] ??= []).push(fn)
113	  }
114	  emit(s: Partial<Snapshot>) {
115	    for (const fn of this.handlers.snapshot ?? []) fn(new MessageEvent('snapshot', { data: JSON.stringify(s) }))
116	  }
117	  fail() {
118	    this.onerror?.()
119	  }
120	  close() {
121	    this.closed = true
122	  }
123	}
124	
125	async function render() {
126	  const router = createAppRouter(createMemoryHistory())
127	  await router.push(`/kampanyalar/${id}`)
128	  const w = mount(CampaignView, { props: { id }, global: { plugins: [router, createPinia()] } })
129	  await flushPromises()
130	  return w
131	}
132	
133	const snapshot = (over: Partial<Snapshot> = {}): Partial<Snapshot> => ({
134	  seq: 1,
135	  campaign_id: id,
136	  status: 'sending',
137	  version: 3,
138	  totals: { total: 3395, pending: 1500, in_flight: 120, retry: 40, sent: 1700, failed: 5, skipped: 30 },
139	  channels: {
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
220	    expect(w.find('img').exists()).toBe(false)
221	    expect(w.find('[data-test="approved"]').text()).toContain(evil)
222	  })
223	})
224	
225	describe('sending', () => {
226	  // Y17, R14a: "Gönder" opens a confirmation with the numbers per channel;
227	  // the send carries the version; the dashboard follows.
228	  it('confirms with the numbers per channel and sends', async () => {
229	    const queued = { id, status: 'sending', version: 3, send_started_at: '2026-11-30T10:01:00Z', queued: { sms: 1607, email: 1788 } }
230	    const sent = stub([approved, sending], [[202, queued]])
231	    vi.stubGlobal('EventSource', FakeSource)
232	    const w = await render()
233	    await w.find('[data-test="open-send"]').trigger('click')
234	    const dialog = w.find('[data-test="send-dialog"]')
235	    expect(dialog.text()).toContain('SMS: 1607')
236	    expect(dialog.text()).toContain('E-posta: 1788')
237	    await w.find('[data-test="confirm-send"]').trigger('click')
238	    await flushPromises()
239	    const post = sent.find((r) => r.method === 'POST')
240	    expect(post?.url).toBe(`/api/campaigns/${id}/send`)
241	    expect(post?.ifMatch).toBe('"3"')
242	    expect(w.find('[data-test="dashboard"]').exists()).toBe(true)
243	  })
244	
245	  // R39b, D13: a send whose answer was lost is retried with the same key,
246	  // so the server repeats its first answer instead of sending twice.
247	  it('retries the send with the same Idempotency-Key', async () => {
248	    const queued = { id, status: 'sending', version: 3, send_started_at: '2026-11-30T10:01:00Z', queued: { sms: 1607, email: 1788 } }
249	    const sent = stub([approved, sending], ['network', [202, queued]])
250	    vi.stubGlobal('EventSource', FakeSource)
251	    const w = await render()
252	    await w.find('[data-test="open-send"]').trigger('click')
253	    await w.find('[data-test="confirm-send"]').trigger('click')
254	    await flushPromises()
255	    expect(w.find('[data-test="send-dialog"]').text()).toContain('Sunucuya ulaşılamadı')
256	    await w.find('[data-test="confirm-send"]').trigger('click')
257	    await flushPromises()
258	    const keys = sent.filter((r) => r.method === 'POST').map((r) => r.key)
259	    expect(keys.length).toBe(2)
260	    expect(keys[0]).toBeTruthy()
261	    expect(keys[1]).toBe(keys[0])
262	    expect(w.find('[data-test="dashboard"]').exists()).toBe(true)
263	  })
264	
265	  // R13b, S8: while sending nothing can be edited: the brief, the channels,
266	  // the audience, the content; only the preview stays.
267	  it('locks editing while sending', async () => {
268	    stub([sending])
269	    vi.stubGlobal('EventSource', FakeSource)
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
313	  // R14a, D24: right after the send the worker is still creating the
314	  // messages; the dashboard says so instead of showing empty counters.
315	  it('says when the messages are being queued', async () => {
316	    FakeSource.all = []
317	    stub([sending])
318	    vi.stubGlobal('EventSource', FakeSource)
319	    const w = await render()
320	    const source = FakeSource.all.at(-1)
321	    const empty = { total: 0, pending: 0, in_flight: 0, retry: 0, sent: 0, failed: 0, skipped: 0 }
322	    source?.emit(snapshot({ expanding: true, totals: empty, channels: {}, failure_reasons: {}, skip_reasons: {}, progress: 0 }))
323	    await flushPromises()
324	    expect(w.find('[data-test="expanding"]').text()).toContain('kuyruğa alınıyor')
325	    expect(w.find('[data-test="row-sms"]').exists()).toBe(false)
326	    expect(w.find('[data-test="progress"]').exists()).toBe(false)
327	    source?.emit(snapshot({ seq: 2, expanding: false }))
328	    await flushPromises()
329	    expect(w.find('[data-test="expanding"]').exists()).toBe(false)
330	    expect(w.find('[data-test="row-sms"]').text()).toContain('1607')
331	  })
332	
333	  // R20c: every row adds up to its total, and every number lands in its
334	  // own column (the fixture's numbers differ per column).
335	  it('computes rows that add up', () => {
336	    const rows = dashboardRows(snapshot() as Snapshot)
337	    for (const r of rows) {
338	      expect(r.pending + r.inFlight + r.retry + r.sent + r.failed + r.skipped).toBe(r.total)
339	    }
340	    expect(rows.map((r) => r.name)).toEqual(['sms', 'email', 'total'])
341	    const counts = (r: (typeof rows)[number]) => [r.total, r.pending, r.inFlight, r.retry, r.sent, r.failed, r.skipped]
342	    expect(counts(rows[0])).toEqual([1607, 700, 60, 20, 810, 2, 15])
343	    expect(counts(rows[1])).toEqual([1788, 800, 60, 20, 890, 3, 15])
344	    expect(counts(rows[2])).toEqual([3395, 1500, 120, 40, 1700, 5, 30])
345	    expect(rows[0].requestsPerSecond).toBeCloseTo(90)
346	    expect(rows[0].sentPerSecond).toBeCloseTo(82.4)
347	    expect(rows[2].requestsPerSecond).toBeCloseTo(179.8)
348	    expect(rows[2].sentPerSecond).toBeCloseTo(164)
349	  })
350	})
351	
352	describe('live connection', () => {
353	  // R20d, D7: after an error the connection comes back with a backoff of at
354	  // most 2 s, and the new stream's first snapshot is taken even though its
355	  // sequence starts over.
356	  it('reconnects and takes the new first snapshot', async () => {
357	    vi.useFakeTimers()
358	    const made: FakeSource[] = []
359	    const got: number[] = []
360	    const states: string[] = []
361	    const stop = watchCampaign(
362	      id,
363	      (s) => got.push(s.seq),
364	      (s) => states.push(s),
365	      (url) => {
366	        const f = new FakeSource(url)
367	        made.push(f)
368	        return f as unknown as EventSource
369	      },
370	    )
371	    made[0]?.emit(snapshot({ seq: 7 }))
372	    made[0]?.fail()
373	    expect(states.at(-1)).toBe('reconnecting')
374	    expect(made[0]?.closed).toBe(true)
375	    for (let i = 0; i < 4; i++) {
376	      vi.advanceTimersByTime(2000)
377	      made.at(-1)?.fail()
378	    }
379	    const before = made.length
380	    vi.advanceTimersByTime(2000)
381	    expect(made.length).toBe(before + 1)
382	    made.at(-1)?.emit(snapshot({ seq: 1 }))
383	    expect(got).toEqual([7, 1])
384	    expect(states.at(-1)).toBe('live')
385	    stop()
386	    expect(made.at(-1)?.closed).toBe(true)
387	  })
388	})
389	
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

### Araç çağrısı: Grep

```
{
 "pattern": "-race|go test|vitest|-run|-skip|-short|count=",
 "path": "~/Desktop/case_study_claude/Makefile",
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
 "pattern": "-race|go test|make test|continue-on-error|if: |timeout-minutes",
 "path": "~/Desktop/case_study_claude/.github/workflows/ci.yml",
 "output_mode": "content"
}
```

#### Araç sonucu

```
22:    timeout-minutes: 20
31:    name: make test
33:    timeout-minutes: 30
38:      - name: make test (offline sandbox, race detector, real Postgres)
39:        run: make test
44:    timeout-minutes: 30
56:        if: failure()
59:        if: always()
65:    timeout-minutes: 10
```

### Araç çağrısı: Grep

```
{
 "pattern": "-race|go test|CGO_ENABLED",
 "path": "~/Desktop/case_study_claude/backend/Dockerfile",
 "output_mode": "content"
}
```

#### Araç sonucu

```
24:    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
46:ENV GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-mod=readonly CGO_ENABLED=1
50:# Precompile the standard library and the dependencies with -race into the
54:RUN go build -race std && \
55:    go build -race github.com/jackc/pgx/v5/... github.com/pressly/goose/v3 go.yaml.in/yaml/v3 \
61:RUN --mount=type=cache,target=/root/.cache/go-build go vet ./... && go test -count=1 -run '^$' ./...
77:CMD ["go", "test", "-race", "-count=1", "-timeout=5m", "./..."]
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/repo_test.go"
}
```

#### Araç sonucu

```
1	package campaign
2	
3	import (
4		"context"
5		"strings"
6		"testing"
7	
8		"github.com/jackc/pgx/v5"
9	
10		"scc/internal/ids"
11		"scc/internal/jsonx"
12		"scc/internal/llm"
13		"scc/internal/testdb"
14	)
15	
16	// R32: an attempt is recorded whatever the model wrote. Postgres text and
17	// jsonb cannot hold U+0000; a raw output or an issue carrying it is stored
18	// with U+FFFD instead of failing the record (and the request with a 500).
19	func TestLLMCallRowsNeverFailOnNUL(t *testing.T) {
20		d := testdb.New(t)
21		ctx := context.Background()
22		id := ids.New()
23		if err := pgx.BeginFunc(ctx, d.App, func(tx pgx.Tx) error {
24			_, err := insert(ctx, tx, id, "İstanbul'daki kullanıcılar", []string{"sms"}, nil)
25			return err
26		}); err != nil {
27			t.Fatal(err)
28		}
29		a := llm.Attempt{
30			ID: ids.New(), RunID: ids.New(), Step: "segment", Number: 1, Kind: llm.KindInitial,
31			Provider: "mock", PromptVersion: llm.PromptSegmentV1, Model: "claude-opus-5-5", Effort: "low",
32			Outcome: llm.OutcomeInvalid, RawOutput: "{\"a\":\"x\x00y\"}", StopReason: "end\x00turn",
33			Issues: []jsonx.Issue{{Path: "/a\x00", Code: jsonx.CodeInvalidJSON,
34				Params: map[string]any{"value": "x\x00y", "list": []any{"\x00"}, "names": []string{"a\x00"}}}},
35		}
36		if err := insertLLMCall(ctx, d.App, id, a); err != nil {
37			t.Fatalf("insert: %v", err)
38		}
39		var raw, stop, issues string
40		if err := d.App.QueryRow(ctx, `SELECT raw_output, stop_reason, validation_errors::text FROM llm_calls WHERE id = $1`, a.ID).
41			Scan(&raw, &stop, &issues); err != nil {
42			t.Fatal(err)
43		}
44		for _, s := range []string{raw, stop, issues} {
45			if strings.ContainsRune(s, 0) || strings.Contains(s, `\u0000`) || !strings.ContainsRune(s, '�') {
46				t.Errorf("stored %q: NUL not replaced", s)
47			}
48		}
49	}
50	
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
139	  gap: 0.6rem;
140	}
141	</style>
142	
```

### Araç çağrısı: Grep

```
{
 "pattern": "func [A-Z]",
 "path": "~/Desktop/case_study_claude/backend/internal/testkit",
 "glob": "!*_test.go",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/testkit/full.go:38:func DefaultFaults() mockprovider.Config {
backend/internal/testkit/full.go:54:func TestDispatch() dispatch.Config {
backend/internal/testkit/full.go:64:func StartFullStack(t testing.TB, d *testdb.DB, o FullOptions) FullStack {
backend/internal/testkit/send.go:42:func Call(t testing.TB, base, method, path string, body any, ifMatch int, out any) int {
backend/internal/testkit/send.go:82:func SendingCampaign(t testing.TB, s Stack, channels []string, rule string) string {
backend/internal/testkit/send.go:91:func AcceptedSend(t testing.TB, s Stack, channels []string, rule string) string {
backend/internal/testkit/send.go:135:func Expand(t testing.TB, pool *pgxpool.Pool, id string) {
backend/internal/testkit/sendcheck.go:27:func SendCheck(t testing.TB, admin *pgxpool.Pool, campaignID string) []ChannelCheck {
backend/internal/testkit/stack.go:60:func Discard() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }
backend/internal/testkit/stack.go:63:func StartMockLLM(t testing.TB, o Options) string {
backend/internal/testkit/stack.go:82:func NewRunner(baseURL string, o Options) *llm.Runner {
backend/internal/testkit/stack.go:112:func StartStack(t testing.TB, pool *pgxpool.Pool, o Options) Stack {
backend/internal/testkit/testkit.go:21:func SampleBriefReach(t testing.TB, pool *pgxpool.Pool) (sms, email int) {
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
42		// Shutdown, when set, serves the api the way cmd/scc does (httpx.Serve)
43		// instead of httptest; cancelling it starts the graceful shutdown.
44		Shutdown context.Context
45	}
46	
47	// TestUnsubscribeKey is the unsubscribe key of the test stack.
48	const TestUnsubscribeKey = "test-only-unsubscribe-key"
49	
50	// Stack is the api and mock-llm, each on its own httptest server, wired the
51	// way compose wires them (R44). Later milestones add the worker and the
52	// mock provider.
53	type Stack struct {
54		URL        string // api
55		MockLLMURL string
56		DB         *pgxpool.Pool
57	}
58	
59	// Discard is a logger that drops everything.
60	func Discard() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }
61	
62	// StartMockLLM starts mock-llm and returns its base URL.
63	func StartMockLLM(t testing.TB, o Options) string {
64		t.Helper()
65		scenario := o.Scenario
66		if scenario == "" {
67			scenario = "ok"
68		}
69		chunk := o.ChunkDelay
70		if chunk == 0 {
71			chunk = 2 * time.Millisecond
72		}
73		srv := httptest.NewServer(mockllm.NewHandler(mockllm.Deps{
74			Log: Discard(), Scenario: scenario, SlowDelay: o.SlowDelay, ChunkDelay: chunk, OnRequest: o.OnRequest,
75		}))
76		t.Cleanup(srv.Close)
77		return srv.URL
78	}
79	
80	// NewRunner returns a runner that talks to the mock at baseURL through the
81	// real SDK.
82	func NewRunner(baseURL string, o Options) *llm.Runner {
83		key := o.APIKey
84		if key == "" {
85			key = llm.MockAPIKey
86		}
87		call, step := o.CallTimeout, o.StepTimeout
88		if call == 0 {
89			call = 5 * time.Second
90		}
91		if step == 0 {
92			step = 20 * time.Second
93		}
94		timers := o.Stream
95		if timers == (llm.StreamTimers{}) {
96			timers = llm.StreamTimers{FirstActivity: 3 * time.Second, Idle: 3 * time.Second, Total: 15 * time.Second}
97		}
98		return llm.NewRunner(llm.Config{
99			Client:      llm.NewClient(llm.ClientConfig{BaseURL: baseURL, APIKey: key}),
100			Provider:    string(llmprovider.Mock),
101			Model:       "claude-opus-5-5",
102			Effort:      "low",
103			Fallback:    o.Fallback,
104			CallTimeout: call,
105			StepTimeout: step,
106			Stream:      timers,
107			Backoff:     func(int) time.Duration { return 10 * time.Millisecond },
108		})
109	}
110	
111	// StartStack starts mock-llm and the api over pool.
112	func StartStack(t testing.TB, pool *pgxpool.Pool, o Options) Stack {
113		t.Helper()
114		llmURL := StartMockLLM(t, o)
115		log := o.Log
116		if log == nil {
117			log = Discard()
118		}
119		h := api.NewHandler(api.Deps{
120			Log:    log,
121			DB:     pool,
122			LLM:    llmprovider.Resolution{Provider: llmprovider.Mock, Reason: llmprovider.ReasonNoAPIKey},
123			Runner: NewRunner(llmURL, o),
124			Messages: campaign.MessageConfig{
125				SMSFooter: o.SMSFooter, PublicBaseURL: "http://127.0.0.1:8088", UnsubscribeKey: TestUnsubscribeKey,
126			},
127			LiveInterval: 20 * time.Millisecond,
128			SendRate:     90,
129		})
130		if o.Shutdown != nil {
131			return Stack{URL: serve(t, o.Shutdown, h), MockLLMURL: llmURL, DB: pool}
132		}
133		srv := httptest.NewServer(h)
134		t.Cleanup(srv.Close)
135		return Stack{URL: srv.URL, MockLLMURL: llmURL, DB: pool}
136	}
137	
138	// serve runs h under httpx.Serve until shutdown ends (or the test does) and
139	// returns its base URL.
140	func serve(t testing.TB, shutdown context.Context, h http.Handler) string {
141		t.Helper()
142		ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
143		if err != nil {
144			t.Fatal(err)
145		}
146		ctx, cancel := context.WithCancel(shutdown)
147		done := make(chan error, 1)
148		go func() { done <- httpx.Serve(ctx, httpx.NewServer(h), ln, Discard(), 5*time.Second) }()
149		t.Cleanup(func() {
150			cancel()
151			if err := <-done; err != nil {
152				t.Errorf("serve: %v", err)
153			}
154		})
155		return "http://" + ln.Addr().String()
156	}
157	
```

### Araç çağrısı: Grep

```
{
 "pattern": "SMSFooter:|SMSFooter =|sms_footer",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "glob": "*_test.go",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/e2e/e2e_test.go:254:		cv.email_body, c.approved_sms_footer, c.cta_url, m.content_version_id = c.approved_content_version_id
backend/internal/llm/stream_test.go:270:		`"sms_footer":""}`
backend/internal/migrations/migrations_test.go:87:			approved_sms_footer = '', approved_digest = repeat('b', 64), accepted_warnings = '[]', approved_by = 'demo-operator',
backend/internal/mockllm/stream_test.go:26:		"sms_footer": "",
```

### Araç çağrısı: Grep

```
{
 "pattern": "Footer|footer",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "glob": "*_test.go",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/content/content_test.go:21:		Footer   string
backend/internal/content/content_test.go:29:		Footer string
backend/internal/content/content_test.go:70:		if got := content.SMSWorstCase(c.Template, c.Bounds, c.Footer); got != c.Length {
backend/internal/content/content_test.go:81:		env := content.Env{Footer: c.Footer, SMS: c.Bounds, Email: c.Bounds}
backend/internal/content/content_test.go:109:// case: the longest value of every variable and the SMS footer included.
backend/internal/content/content_test.go:112:	long40 := content.Env{Footer: "", SMS: content.Bounds{"first_name": 40}, Email: content.Bounds{"first_name": 40}}
backend/internal/content/content_test.go:121:		{"footer pushes over", texts(strings.Repeat("a", 150), ok, ok), content.Env{Footer: "RET yaz 4609"}, "/sms_text", content.CodeSMSTooLong},
backend/internal/content/message_test.go:11:// Y4, Y25, R9e, D15: what goes out. The SMS carries its footer; the e-mail
backend/internal/content/render_test.go:45:// Y25: the footer goes on its own line and counts toward 160.
backend/internal/content/render_test.go:46:func TestSMSFooter(t *testing.T) {
backend/internal/e2e/e2e_test.go:254:		cv.email_body, c.approved_sms_footer, c.cta_url, m.content_version_id = c.approved_content_version_id
backend/internal/e2e/e2e_test.go:263:			id, channel, footer string
backend/internal/e2e/e2e_test.go:271:			&footer, &cta, &approvedVersion); err != nil {
backend/internal/e2e/e2e_test.go:274:		again, err := content.Message(channel, tpl, vars, footer, cta,
backend/internal/llm/stream_test.go:270:		`"sms_footer":""}`
backend/internal/migrations/migrations_test.go:87:			approved_sms_footer = '', approved_digest = repeat('b', 64), accepted_warnings = '[]', approved_by = 'demo-operator',
backend/internal/mockllm/stream_test.go:26:		"sms_footer": "",
```

### Araç çağrısı: Grep

```
{
 "pattern": "\"Date\"|TimeFormat|Retry-After",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "glob": "{provider,dispatch,worker,mockprovider,httpx}/*_test.go",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/dispatch/classify_test.go:71:		t.Errorf("429 keeps Retry-After: %v", o.RetryAfter)
backend/internal/dispatch/classify_test.go:132:	// The wait is the larger of the backoff and Retry-After (R17b, Y11).
backend/internal/dispatch/classify_test.go:135:		t.Errorf("Retry-After 10 s gives %v", got.Delay)
backend/internal/dispatch/classify_test.go:138:		t.Errorf("no Retry-After gives %v", got.Delay)
backend/internal/httpx/retryafter_test.go:11:// R17b, Y11, D4: Retry-After as delta seconds or as an HTTP date read
backend/internal/httpx/retryafter_test.go:23:		{"date", ref.Add(90 * time.Second).Format(http.TimeFormat), 90 * time.Second, true},
backend/internal/httpx/retryafter_test.go:24:		{"past date", ref.Add(-time.Minute).Format(http.TimeFormat), 0, true},
backend/internal/httpx/retryafter_test.go:32:			h.Set("Retry-After", c.value)
backend/internal/mockprovider/provider_test.go:275:		case a.status == 429 && a.code() == "rate_limited" && a.header.Get("Retry-After") != "":
backend/internal/mockprovider/provider_test.go:285:	if a := post(t, base, "sms", "f1", sms(phone, "Merhaba"), 2*time.Second); a.status != 429 || a.code() != "injected_429" || a.header.Get("Retry-After") == "" {
backend/internal/provider/client_test.go:78:			w.Header().Set("Retry-After", "2")
backend/internal/worker/worker_test.go:129:// R17b, Y11: after a 429 the next attempt waits at least Retry-After.
backend/internal/worker/worker_test.go:148:		t.Fatalf("%d messages retried before Retry-After", n)
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/api_test.go",
 "offset": 150,
 "limit": 100
}
```

#### Araç sonucu

```
150	}
151	
152	// R33a, S1: a repeated create with the same key returns the first campaign;
153	// the same key with another body is refused.
154	func TestCreateIsIdempotent(t *testing.T) {
155		s := start(t, testdb.New(t))
156		key := newKey()
157		body := `{"brief":"` + sampleBrief + `"}`
158		first := s.do("POST", "/api/campaigns", body, map[string]string{"Idempotency-Key": key})
159		again := s.do("POST", "/api/campaigns", body, map[string]string{"Idempotency-Key": key})
160		if first.status != 201 || again.status != 201 || first.body["id"] != again.body["id"] || first.raw != again.raw {
161			t.Fatalf("replay differs:\n%s\n%s", first.raw, again.raw)
162		}
163		if first.header.Get("Location") != "/api/campaigns/"+first.body["id"].(string) || again.header.Get("ETag") != `"1"` {
164			t.Fatalf("headers: %v", again.header)
165		}
166		other := s.do("POST", "/api/campaigns", `{"brief":"Başka bir kampanya metni"}`, map[string]string{"Idempotency-Key": key})
167		if other.status != 422 || other.code() != "IDEMPOTENCY_KEY_REUSED" {
168			t.Fatalf("reused key: %d %s", other.status, other.raw)
169		}
170		list := s.do("GET", "/api/campaigns", "", nil)
171		if items, _ := list.body["items"].([]any); len(items) != 1 {
172			t.Fatalf("campaigns: %s", list.raw)
173		}
174	}
175	
176	// R1, Y4: the brief is NFC-normalized, trimmed and measured in code points.
177	func TestBriefRules(t *testing.T) {
178		s := start(t, testdb.New(t))
179		for brief, code := range map[string]string{
180			"":                        "BRIEF_EMPTY",
181			"   \n\t ":                "BRIEF_EMPTY",
182			"çok kısa":                "BRIEF_TOO_SHORT",
183			strings.Repeat("ş", 2001): "BRIEF_TOO_LONG",
184			strings.Repeat("ş", 9):   "BRIEF_TOO_SHORT",
185		} {
186			b, _ := json.Marshal(map[string]any{"brief": brief})
187			r := s.do("POST", "/api/campaigns", string(b), nil)
188			if r.status != 422 || r.code() != code {
189				t.Errorf("%q: %d %s, want %s", brief, r.status, r.raw, code)
190			}
191		}
192		// 2,000 "ş" are 2,000 code points (4,000 bytes): accepted.
193		r := s.create(strings.Repeat("ş", 2000))
194		if r.body["brief"] != strings.Repeat("ş", 2000) {
195			t.Fatal("brief changed")
196		}
197		// NFD input is stored as NFC.
198		r = s.create(strings.Repeat("ş", 10))
199		if r.body["brief"] != strings.Repeat("ş", 10) {
200			t.Fatalf("brief not normalized: %q", r.body["brief"])
201		}
202	}
203	
204	// D13, S7: edits need the version the client saw.
205	func TestPatchNeedsTheCurrentVersion(t *testing.T) {
206		s := start(t, testdb.New(t))
207		id := s.create(sampleBrief).body["id"].(string)
208		path := "/api/campaigns/" + id
209		if r := s.do("PATCH", path, `{"channels":["sms"]}`, nil); r.status != 428 || r.code() != "IF_MATCH_REQUIRED" {
210			t.Fatalf("no If-Match: %d %s", r.status, r.raw)
211		}
212		if r := s.do("PATCH", path, `{"channels":["sms"]}`, map[string]string{"If-Match": "1"}); r.status != 400 || r.code() != "IF_MATCH_INVALID" {
213			t.Fatalf("unquoted If-Match: %d %s", r.status, r.raw)
214		}
215		r := s.do("PATCH", path, `{"channels":["email","sms"],"cta_url":"https://example.com/kampanya"}`, map[string]string{"If-Match": `"1"`})
216		if r.status != 200 || r.body["version"] != float64(2) || r.header.Get("ETag") != `"2"` {
217			t.Fatalf("patch: %d %s", r.status, r.raw)
218		}
219		if ch := r.body["channels"].([]any); len(ch) != 2 || ch[0] != "sms" {
220			t.Fatalf("channels not canonical: %v", ch)
221		}
222		stale := s.do("PATCH", path, `{"channels":["sms"]}`, map[string]string{"If-Match": `"1"`})
223		params, _ := stale.body["error"].(map[string]any)["params"].(map[string]any)
224		if stale.status != 409 || stale.code() != "VERSION_CONFLICT" || params["current_version"] != float64(2) {
225			t.Fatalf("stale: %d %s", stale.status, stale.raw)
226		}
227		for body, code := range map[string]string{
228			`{}`:                          "VALIDATION_FAILED",
229			`{"cta_url":"http://x.test"}`: "CTA_URL_INVALID",
230			`{"channels":[]}`:             "VALIDATION_FAILED",
231		} {
232			if r := s.do("PATCH", path, body, map[string]string{"If-Match": `"2"`}); r.status != 422 || r.code() != code {
233				t.Errorf("%s: %d %s, want %s", body, r.status, r.raw, code)
234			}
235		}
236	}
237	
238	// S7, R33b: of two concurrent edits at the same version exactly one wins.
239	func TestConcurrentEditsOneWins(t *testing.T) {
240		s := start(t, testdb.New(t))
241		id := s.create(sampleBrief).body["id"].(string)
242		var (
243			wg       sync.WaitGroup
244			mu       sync.Mutex
245			statuses = map[int]int{}
246		)
247		for i := range 8 {
248			wg.Add(1)
249			go func() {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/devtools/scrub/scrub.go"
}
```

#### Araç sonucu

```
1	// Package scrub finds secrets and personal data in text files (R50d): API
2	// keys, private keys, bearer tokens, literal passwords (quoted, unquoted, in
3	// environment variables and in connection URLs), e-mail addresses, Turkish
4	// mobile numbers and local user paths, including the project folder names
5	// Claude Code derives from them. Findings are masked, so running the check
6	// never copies a secret into a log or a transcript.
7	package scrub
8	
9	import (
10		"bufio"
11		"bytes"
12		"fmt"
13		"io"
14		"io/fs"
15		"os"
16		"path/filepath"
17		"regexp"
18		"strings"
19	
20		"scc/internal/textx"
21	)
22	
23	// Finding is one match.
24	type Finding struct {
25		Path   string
26		Line   int
27		Rule   string
28		Masked string
29	}
30	
31	func (f Finding) String() string {
32		return fmt.Sprintf("%s:%d: %s: %s", f.Path, f.Line, f.Rule, f.Masked)
33	}
34	
35	type rule struct {
36		name  string
37		re    *regexp.Regexp
38		group int // submatch holding the sensitive value (0 = whole match)
39		allow func(value string) bool
40	}
41	
42	var rules = []rule{
43		{name: "anthropic-api-key", re: regexp.MustCompile(`sk-ant-[A-Za-z0-9_\-]{8,}`)},
44		{name: "aws-access-key", re: regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`)},
45		{name: "private-key", re: regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`)},
46		{name: "bearer-token", re: regexp.MustCompile(`(?i)\bbearer\s+([A-Za-z0-9\-._~+/]{20,}=*)`), group: 1},
47		// Keywords include the Turkish şifre and parola (with the possessive forms),
48		// because the session exports are in Turkish. Go's \b only knows ASCII
49		// letters, so the boundary before the keyword is written out.
50		{name: "password-literal", re: regexp.MustCompile(`(?i)(?:^|[^\p{L}\p{N}_])(?:password|passwd|pwd|şifre(?:m|si)?|parola(?:m|sı)?)["']?\s*[:=]\s*["']([^"'\s]{4,})["']`), group: 1, allow: placeholder},
51		// "password: <value>" ending a line (YAML, config files, transcripts). Code
52		// such as "Password: cfg.AppPassword," ends with a comma and is not matched.
53		{name: "password-unquoted", re: regexp.MustCompile(`(?i)(?:^|[\s{,])(?:password|passwd|şifre(?:m|si)?|parola(?:m|sı)?)\s*:\s*([^\s"'#,;(){}\[\]]{4,})\s*$`), group: 1, allow: placeholder},
54		// APP_DB_PASSWORD=<value> and, in compose files, POSTGRES_PASSWORD: <value>.
55		{name: "password-env", re: regexp.MustCompile(`\b[A-Z0-9_]*PASSWORD\s*[=:]\s*([^\s#"'` + "`" + `]+)`), group: 1, allow: placeholder},
56		{name: "url-password", re: regexp.MustCompile(`\b[a-z][a-z0-9+.\-]*://[^/\s:@]+:([^@\s/]+)@`), group: 1, allow: placeholder},
57		{name: "email", re: regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`), allow: reservedEmail},
58		{name: "phone-tr", re: regexp.MustCompile(`(?:^|[^0-9A-Za-z_+])((?:\+90|0)?[ ]?\(?5\d{2}\)?[ .\-]?\d{3}[ .\-]?\d{2}[ .\-]?\d{2})(?:$|[^0-9A-Za-z_])`), group: 1, allow: fictionalPhone},
59		{name: "local-path", re: localPath, allow: genericUserPath},
60		// Claude Code names project folders after the path: /Users/<name>/x becomes
61		// -Users-<name>-x (scratchpad, memory and session directories).
62		{name: "local-path-slug", re: regexp.MustCompile(`(?:^|[/\s"'])-(?:Users|home)-([A-Za-z0-9_]+)-`), group: 1, allow: genericUser},
63	}
64	
65	var localPath = regexp.MustCompile(`(?:/Users/|/home/)([A-Za-z0-9._-]+)|[A-Za-z]:\\Users\\([^\\\s]+)`)
66	
67	// placeholder accepts values that are clearly not real secrets: project
68	// placeholders, variable references and code or regex fragments.
69	func placeholder(v string) bool {
70		for _, p := range []string{"demo-only-", "test-only-", "${", "$", "<", "***", "xxx", "(", "["} {
71			if strings.HasPrefix(v, p) {
72				return true
73			}
74		}
75		return false
76	}
77	
78	var reservedDomains = []string{"example.com", "example.org", "example.net", "anthropic.com"}
79	
80	func reservedEmail(v string) bool {
81		at := strings.LastIndexByte(v, '@')
82		domain := textx.LowerASCII(v[at+1:])
83		for _, d := range reservedDomains {
84			if domain == d || strings.HasSuffix(domain, "."+d) {
85				return true
86			}
87		}
88		for _, tld := range []string{".example", ".test", ".invalid", ".localhost"} {
89			if strings.HasSuffix(domain, tld) {
90				return true
91			}
92		}
93		return false
94	}
95	
96	// fictionalPhone accepts the seed's fictional block +90 500 0xx xx xx.
97	func fictionalPhone(v string) bool {
98		digits := strings.Map(func(r rune) rune {
99			if r >= '0' && r <= '9' {
100				return r
101			}
102			return -1
103		}, v)
104		digits = strings.TrimPrefix(digits, "90")
105		digits = strings.TrimPrefix(digits, "0")
106		return strings.HasPrefix(digits, "5000")
107	}
108	
109	var genericUsers = map[string]bool{"Shared": true, "node": true, "nonroot": true, "runner": true, "user": true}
110	
111	func genericUser(name string) bool { return genericUsers[name] }
112	
113	func genericUserPath(v string) bool {
114		m := localPath.FindStringSubmatch(v)
115		if m == nil {
116			return false
117		}
118		for _, name := range m[1:] {
119			if name != "" {
120				return genericUsers[name]
121			}
122		}
123		return false
124	}
125	
126	// Mask shows only a short prefix of a value.
127	func Mask(v string) string {
128		r := []rune(v)
129		if len(r) <= 6 {
130			return strings.Repeat("*", len(r))
131		}
132		return string(r[:4]) + "…(" + fmt.Sprint(len(r)) + " chars)"
133	}
134	
135	// ScanReader scans one text stream.
136	func ScanReader(path string, r io.Reader) ([]Finding, error) {
137		var out []Finding
138		sc := bufio.NewScanner(r)
139		sc.Buffer(make([]byte, 64*1024), 8*1024*1024)
140		line := 0
141		for sc.Scan() {
142			line++
143			text := sc.Text()
144			for _, ru := range rules {
145				for _, m := range ru.re.FindAllStringSubmatch(text, -1) {
146					value := m[ru.group]
147					if value == "" {
148						continue
149					}
150					check := value
151					if ru.group == 0 {
152						check = m[0]
153					}
154					if ru.allow != nil && ru.allow(check) {
155						continue
156					}
157					out = append(out, Finding{Path: path, Line: line, Rule: ru.name, Masked: Mask(value)})
158				}
159			}
160		}
161		return out, sc.Err()
162	}
163	
164	// ScanPaths scans files and directories (recursively). Hidden directories
165	// such as ai-sessions/.raw (unscrubbed staging) and binary files are skipped.
166	func ScanPaths(paths []string) ([]Finding, error) {
167		var out []Finding
168		for _, root := range paths {
169			err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
170				if err != nil {
171					return err
172				}
173				if d.IsDir() {
174					if path != root && strings.HasPrefix(d.Name(), ".") {
175						return filepath.SkipDir
176					}
177					return nil
178				}
179				found, err := scanFile(path)
180				if err != nil {
181					return err
182				}
183				out = append(out, found...)
184				return nil
185			})
186			if err != nil {
187				return out, err
188			}
189		}
190		return out, nil
191	}
192	
193	func scanFile(path string) ([]Finding, error) {
194		b, err := os.ReadFile(path)
195		if err != nil {
196			return nil, err
197		}
198		head := b
199		if len(head) > 8192 {
200			head = head[:8192]
201		}
202		if bytes.IndexByte(head, 0) >= 0 {
203			return nil, nil // binary
204		}
205		return ScanReader(path, bytes.NewReader(b))
206	}
207	
```

### Araç çağrısı: Grep

```
{
 "pattern": "\\{\\{[^}]*\\}\\}",
 "path": "~/Desktop/case_study_claude/web/src/components/SegmentPanel.vue",
 "output_mode": "content"
}
```

#### Araç sonucu

```
126:        {{ segment ? 'Kitleyi yeniden çıkar' : 'Kitleyi çıkar' }}
133:        Kitle çıkarılıyor… {{ elapsed }} sn
165:        {{ reason }}
185:              Yanıtı yedek model verdi ({{ segment.llm.served_model }}).
214:        Brief {{ suggestion.map((c) => channelLabels[c]).join(' ve ') }} kanalını istiyor.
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

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/ContentWarnings.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import type { ContentWarning } from '../api/types'
3	import { contentWarningText } from '../i18n/tr'
4	
5	// Soft findings about the content (R12, R9e): facts the brief does not give,
6	// the brief's offer missing in a channel. They never block saving; approval
7	// will need them acknowledged (R13g).
8	defineProps<{ warnings: ContentWarning[] }>()
9	</script>
10	
11	<template>
12	  <div
13	    v-if="warnings.length"
14	    class="warnings"
15	    data-test="content-warnings"
16	  >
17	    <p>Doğruluk uyarıları; onaydan önce kontrol edin:</p>
18	    <ul>
19	      <li
20	        v-for="w in warnings"
21	        :key="w.id"
22	        :data-test="`content-warning-${w.code}`"
23	      >
24	        {{ contentWarningText(w) }}
25	      </li>
26	    </ul>
27	  </div>
28	</template>
29	
30	<style scoped>
31	.warnings {
32	  padding: 0.6rem 0.8rem;
33	  background: #fffbea;
34	  border: 1px solid #f0d27a;
35	  border-radius: 6px;
36	  color: #5c4813;
37	}
38	.warnings p {
39	  margin: 0 0 0.3rem;
40	  font-weight: 600;
41	}
42	.warnings ul {
43	  margin: 0;
44	  padding-left: 1.2rem;
45	  overflow-wrap: anywhere;
46	}
47	</style>
48	
```

### Araç çağrısı: Glob

```
{
 "pattern": "backend/internal/llm/prompts/*",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
backend/internal/llm/prompts/segment.v1.txt
backend/internal/llm/prompts/content.v1.txt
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

### Araç çağrısı: Grep

```
{
 "pattern": "testing\\.Short|SCC_TEST_SANDBOX|Skipf",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/config/config.go:74:	{Name: "SCC_TEST_SANDBOX", Default: "", Services: []Service{Tests}, Description: "Set to 1 inside the offline test sandbox; database tests then fail instead of skipping."},
backend/internal/testdb/testdb.go:10:// (SCC_TEST_SANDBOX=1), where a missing database is a failure.
backend/internal/testdb/testdb.go:70:	return config.For(config.Tests).String("SCC_TEST_SANDBOX") == "1"
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/testdb/testdb.go",
 "offset": 60,
 "limit": 66
}
```

#### Araç sonucu

```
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
```

### Araç çağrısı: Grep

```
{
 "pattern": "echo|printf|cat \"\\$work",
 "path": "~/Desktop/case_study_claude/scripts/api-smoke.sh",
 "output_mode": "content",
 "head_limit": 60
}
```

#### Araç sonucu

```
21:ok() { echo "ok   $1"; }
23:	echo "FAIL $1"
71:	printf '%s\n' "$query" | psql_at "$@"
99:printf '{"conditions":[{"field":"language","op":"in","values":["tr","en"]}]}' >"$work/everyone.json"
104:printf '{"channels":["sms","email"]}' >"$work/patch.json"
105:printf '{}' >"$work/empty.json"
116:	echo "note provider is claude: exact rule checks and mock scenarios are skipped"
136:	echo "sample brief: stopped, no campaign"
246:	echo "$s"
256:	acks=$(sql "SELECT coalesce(jsonb_agg(w->'id'), '[]'::jsonb) FROM jsonb_array_elements(coalesce(:'body'::jsonb #> '{readiness,warnings}', '[]'::jsonb)) w" body="$(cat "$work/out")")
258:		printf '{}' >"$work/approve.json"
260:		printf '{"acks": %s, "note": "Demo: bilerek geniş kitle."}' "$acks" >"$work/approve.json"
296:		cat "$work/check"
331:			(:'body'::jsonb ->> 'status')" body="$(cat "$work/out")")
346:	cat "$work/check"
362:	send_ms=$(awk -v t="${2:-99}" 'BEGIN { printf "%d", t * 1000 }')
363:	queued=$(sql "SELECT coalesce((:'body'::jsonb #>> '{queued,sms}')::int, 0) + coalesce((:'body'::jsonb #>> '{queued,email}')::int, 0)" body="$(cat "$work/out")")
372:		cat "$work/check"
377:echo "sample brief: audience sms=${1:-?} email=${2:-?}, campaign $id, $status; demo brief: peak requests/s sms=${3:-?} email=${4:-?}; whole seed: send in ${send_ms} ms"
```

## Ajan · 2026-11-30 18:24:20

Kalan birkaç dosyayı da okuyorum (akış ayrıştırıcı, segment paneli, i18n, mock-provider girişi).

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/jsonx/fieldstream.go"
}
```

#### Araç sonucu

```
1	package jsonx
2	
3	import (
4		"slices"
5		"strings"
6		"unicode/utf16"
7		"unicode/utf8"
8	)
9	
10	// Fragment is a piece of text of one field, decoded.
11	type Fragment struct {
12		Field string
13		Text  string
14	}
15	
16	// FieldStream follows a JSON object that arrives in pieces (a streamed LLM
17	// answer) and returns the decoded text of the named top-level string fields
18	// as soon as it is known: escapes, \uXXXX sequences and surrogate pairs split
19	// across pieces are held until complete. It only feeds a preview; the full
20	// text is validated again at the end (R7c, Y12).
21	type FieldStream struct {
22		follow []string
23		seen   []string
24	
25		state   fsState
26		depth   int  // nesting inside a skipped value
27		inStr   bool // inside a string of a skipped value
28		escape  int  // 0 none; 1 after '\'; 2-5 reading \uXXXX digits
29		code    rune // the \u digits read so far
30		high    rune // a high surrogate waiting for its pair
31		key     strings.Builder
32		field   string // the followed field being read, or ""
33		cur     strings.Builder
34		out     []Fragment
35		broken  bool
36		literal bool // inside a number or true/false/null of a skipped value
37		// needMember is set after ',': a member must follow, not '}'.
38		needMember bool
39	}
40	
41	type fsState int
42	
43	const (
44		fsStart    fsState = iota // before '{'
45		fsKeyOrEnd                // after '{' or ','
46		fsKey                     // inside a key
47		fsColon                   // after a key
48		fsValue                   // after ':'
49		fsString                  // inside a top-level string value
50		fsSkip                    // inside another top-level value
51		fsAfter                   // after a value: ',' or '}'
52		fsDone                    // after the closing '}'
53	)
54	
55	// NewFieldStream follows the given fields.
56	func NewFieldStream(fields ...string) *FieldStream {
57		return &FieldStream{follow: fields}
58	}
59	
60	// Broken reports whether the text stopped being a JSON object (for example a
61	// markdown fence or text after the object); nothing more is returned then.
62	func (s *FieldStream) Broken() bool { return s.broken }
63	
64	// Write consumes the next piece and returns the new fragments.
65	func (s *FieldStream) Write(delta string) []Fragment {
66		s.out = s.out[:0]
67		for i := 0; i < len(delta) && !s.broken; {
68			r, size := utf8.DecodeRuneInString(delta[i:])
69			s.step(r)
70			i += size
71		}
72		s.flush()
73		if s.broken {
74			return nil
75		}
76		return slices.Clone(s.out)
77	}
78	
79	func (s *FieldStream) fail() { s.broken = true }
80	
81	func isSpace(r rune) bool { return r == ' ' || r == '\t' || r == '\n' || r == '\r' }
82	
83	// flush emits the text gathered for the current field.
84	func (s *FieldStream) flush() {
85		if s.field != "" && s.cur.Len() > 0 {
86			s.out = append(s.out, Fragment{Field: s.field, Text: s.cur.String()})
87			s.cur.Reset()
88		}
89	}
90	
91	func (s *FieldStream) step(r rune) {
92		switch s.state {
93		case fsStart:
94			switch {
95			case isSpace(r):
96			case r == '{':
97				s.state = fsKeyOrEnd
98			default:
99				s.fail()
100			}
101		case fsKeyOrEnd:
102			switch {
103			case isSpace(r):
104			case r == '"':
105				s.key.Reset()
106				s.needMember = false
107				s.state = fsKey
108			case r == '}' && !s.needMember:
109				s.state = fsDone
110			default:
111				s.fail()
112			}
113		case fsKey:
114			if s.readString(r, &s.key) {
115				s.state = fsColon
116			}
117		case fsColon:
118			switch {
119			case isSpace(r):
120			case r == ':':
121				s.state = fsValue
122			default:
123				s.fail()
124			}
125		case fsValue:
126			s.startValue(r)
127		case fsString:
128			if s.readString(r, &s.cur) {
129				s.flush()
130				s.field = ""
131				s.state = fsAfter
132			}
133		case fsSkip:
134			s.skip(r)
135		case fsAfter:
136			switch {
137			case isSpace(r):
138			case r == ',':
139				s.needMember = true
140				s.state = fsKeyOrEnd
141			case r == '}':
142				s.state = fsDone
143			default:
144				s.fail()
145			}
146		case fsDone:
147			if !isSpace(r) {
148				s.fail()
149			}
150		}
151	}
152	
153	// startValue begins the value of the current key.
154	func (s *FieldStream) startValue(r rune) {
155		if isSpace(r) {
156			return
157		}
158		key := s.key.String()
159		followed := slices.Contains(s.follow, key)
160		if followed && slices.Contains(s.seen, key) {
161			s.fail() // a duplicate key would make the preview lie
162			return
163		}
164		s.seen = append(s.seen, key)
165		if followed {
166			if r != '"' {
167				s.fail()
168				return
169			}
170			s.field = key
171			s.state = fsString
172			return
173		}
174		s.state = fsSkip
175		s.depth, s.inStr, s.literal = 0, false, false
176		s.skip(r)
177	}
178	
179	// skip walks over a value nobody follows, keeping track of nesting and of
180	// strings, whose content may hold braces.
181	func (s *FieldStream) skip(r rune) {
182		if s.inStr {
183			var sink strings.Builder
184			if s.readString(r, &sink) {
185				s.inStr = false
186				if s.depth == 0 {
187					s.state = fsAfter
188				}
189			}
190			return
191		}
192		if s.literal {
193			if r == ',' || r == '}' || r == ']' || isSpace(r) {
194				s.literal = false
195				if s.depth == 0 {
196					s.state = fsAfter
197					s.step(r)
198					return
199				}
200			} else {
201				return
202			}
203		}
204		switch {
205		case isSpace(r):
206		case r == '"':
207			s.inStr = true
208		case r == '{' || r == '[':
209			s.depth++
210		case r == '}' || r == ']':
211			if s.depth == 0 {
212				s.fail()
213				return
214			}
215			s.depth--
216			if s.depth == 0 {
217				s.state = fsAfter
218			}
219		case r == ',' || r == ':':
220			if s.depth == 0 {
221				s.fail()
222			}
223		default:
224			s.literal = true
225		}
226	}
227	
228	// readString consumes one rune of a JSON string into dst, decoding escapes;
229	// it returns true at the closing quote.
230	func (s *FieldStream) readString(r rune, dst *strings.Builder) bool {
231		switch {
232		case s.escape == 1:
233			s.escape = 0
234			var c rune
235			switch r {
236			case '"', '\\', '/':
237				c = r
238			case 'b':
239				c = '\b'
240			case 'f':
241				c = '\f'
242			case 'n':
243				c = '\n'
244			case 'r':
245				c = '\r'
246			case 't':
247				c = '\t'
248			case 'u':
249				s.escape, s.code = 2, 0
250				return false
251			default:
252				s.fail()
253				return false
254			}
255			s.emit(c, dst)
256			return false
257		case s.escape >= 2:
258			v, ok := hexValue(r)
259			if !ok {
260				s.fail()
261				return false
262			}
263			s.code = s.code<<4 | v
264			if s.escape < 5 {
265				s.escape++
266				return false
267			}
268			s.escape = 0
269			s.unit(s.code, dst)
270			return false
271		case r == '\\':
272			s.escape = 1
273			return false
274		case r == '"':
275			s.dropHigh(dst)
276			return true
277		case r < 0x20:
278			s.fail() // raw control characters are not valid JSON
279			return false
280		default:
281			s.emit(r, dst)
282			return false
283		}
284	}
285	
286	// unit takes one UTF-16 code unit from a \u escape; surrogates are paired
287	// across escapes, a lone one becomes U+FFFD as encoding/json does.
288	func (s *FieldStream) unit(u rune, dst *strings.Builder) {
289		switch {
290		case utf16.IsSurrogate(u) && u < 0xDC00: // high
291			s.dropHigh(dst)
292			s.high = u
293		case utf16.IsSurrogate(u): // low
294			if s.high != 0 {
295				r := utf16.DecodeRune(s.high, u)
296				s.high = 0
297				dst.WriteRune(r)
298				return
299			}
300			dst.WriteRune(utf8.RuneError)
301		default:
302			s.emit(u, dst)
303		}
304	}
305	
306	// emit writes a decoded rune, first settling a pending high surrogate.
307	func (s *FieldStream) emit(r rune, dst *strings.Builder) {
308		s.dropHigh(dst)
309		dst.WriteRune(r)
310	}
311	
312	func (s *FieldStream) dropHigh(dst *strings.Builder) {
313		if s.high != 0 {
314			dst.WriteRune(utf8.RuneError)
315			s.high = 0
316		}
317	}
318	
319	func hexValue(r rune) (rune, bool) {
320		switch {
321		case r >= '0' && r <= '9':
322			return r - '0', true
323		case r >= 'a' && r <= 'f':
324			return r - 'a' + 10, true
325		case r >= 'A' && r <= 'F':
326			return r - 'A' + 10, true
327		}
328		return 0, false
329	}
330	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/cmd/mock-provider/main.go"
}
```

#### Araç sonucu

```
1	// Command mock-provider runs the SMS/e-mail provider imitation.
2	package main
3	
4	import (
5		"context"
6		"errors"
7		"fmt"
8		"os"
9		"os/signal"
10		"strconv"
11		"strings"
12		"syscall"
13		"time"
14	
15		"scc/internal/config"
16		"scc/internal/db"
17		"scc/internal/httpx"
18		"scc/internal/logx"
19		"scc/internal/mockprovider"
20	)
21	
22	func main() {
23		os.Exit(run())
24	}
25	
26	func run() int {
27		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
28		defer stop()
29	
30		env := config.For(config.MockProvider)
31		log, err := logx.New(os.Stdout, env.String("LOG_LEVEL"), "mock-provider")
32		if err != nil {
33			fmt.Fprintln(os.Stderr, err)
34			return 1
35		}
36	
37		pool, err := db.NewPool(ctx, db.Compose(db.RoleMock, env.String("MOCK_DB_PASSWORD")), 10)
38		if err != nil {
39			log.Error("database pool", "error", err.Error())
40			return 1
41		}
42		defer pool.Close()
43	
44		cfg, err := providerConfig(env)
45		if err != nil {
46			log.Error("configuration", "error", err.Error())
47			return 1
48		}
49		if err := httpx.ListenAndServe(ctx, ":8080", mockprovider.NewHandler(mockprovider.Deps{Log: log, DB: pool, Config: cfg}), log); err != nil {
50			log.Error("http server", "error", err.Error())
51			return 1
52		}
53		return 0
54	}
55	
56	// providerConfig reads the mock provider's behavior (R18b, R18f).
57	func providerConfig(env config.Env) (mockprovider.Config, error) {
58		var c mockprovider.Config
59		for name, dst := range map[string]*int{
60			"MOCK_PROVIDER_5XX_PERCENT": &c.Percent5xx, "MOCK_PROVIDER_429_PERCENT": &c.Percent429,
61			"MOCK_PROVIDER_TIMEOUT_PERCENT": &c.PercentTimeout, "MOCK_PROVIDER_RATE_LIMIT": &c.RateLimit,
62		} {
63			n, err := env.Int(name)
64			if err != nil || n < 0 {
65				return c, fmt.Errorf("%s must be a whole number of at least 0", name)
66			}
67			*dst = n
68		}
69		if c.Percent5xx+c.Percent429+c.PercentTimeout > 100 {
70			return c, errors.New("the fault percentages add up to more than 100")
71		}
72		lo, hi, ok := strings.Cut(env.String("MOCK_PROVIDER_LATENCY_MS"), "-")
73		minMS, err1 := strconv.Atoi(lo)
74		maxMS, err2 := strconv.Atoi(hi)
75		if !ok || err1 != nil || err2 != nil || minMS < 0 || maxMS < minMS {
76			return c, errors.New("MOCK_PROVIDER_LATENCY_MS must look like 50-500")
77		}
78		c.LatencyMin, c.LatencyMax = time.Duration(minMS)*time.Millisecond, time.Duration(maxMS)*time.Millisecond
79		seed, err := strconv.ParseUint(env.String("MOCK_PROVIDER_SEED"), 10, 64)
80		if err != nil {
81			return c, errors.New("MOCK_PROVIDER_SEED must be a whole number")
82		}
83		c.Seed = seed
84		c.StaleAfter, c.HoldMax = 30*time.Second, 10*time.Second
85		return c, nil
86	}
87	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/SegmentPanel.vue",
 "offset": 1,
 "limit": 120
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
75	  elapsed.value = 0
76	  stopTimer()
77	  timer = setInterval(() => {
78	    elapsed.value += 1
79	  }, 1000)
80	  try {
81	    await store.generateSegment()
82	    editing.value = false
83	  } catch (e) {
84	    error.value = toApiError(e)
85	  } finally {
86	    stopTimer()
87	  }
88	}
89	
90	async function retry() {
91	  if (error.value?.code === 'VERSION_CONFLICT' && store.detail) {
92	    error.value = null
93	    await store.load(store.detail.id)
94	    return
95	  }
96	  await generate()
97	}
98	
99	async function saveValues(conditions: Condition[]) {
100	  const s = segment.value
101	  if (!s) return
102	  saving.value = true
103	  try {
104	    await store.putSegment({ conditions, unmapped: s.rule.unmapped, channel_hint: s.rule.channel_hint })
105	    error.value = null
106	    editing.value = false
107	  } catch (e) {
108	    error.value = toApiError(e)
109	  } finally {
110	    saving.value = false
111	  }
112	}
113	</script>
114	
115	<template>
116	  <section class="card">
117	    <h2>Kitle</h2>
118	
119	    <div class="actions">
120	      <button
```

### Araç çağrısı: SubagentHandback

```
{
 "message": "İncelenen kapsam: Faz 4 (faz-3..HEAD, son commit 3f23201). Görev mesajındaki 124 kod dosyası ile 57 test dosyası incelendi. Repo kökü: ~/Desktop/case_study_claude.\n- **Satır satır okunanlar:** dispatch, campaign, api, content, segment, llm, idem, live, provider, mockprovider, textx, logx, httpx, jsonx, ids, apperr, config, worker, testkit, 00003–00007 migration'ları, web/src/text, web/src/api, store'lar, ana bileşen ve görünümler, scripts/send-check.sh ve önemli testler.\n- **Grep ve kısmi okumayla taranananlar:** mockllm/brain.go ve checks.go, i18n dosyaları, küçük Vue bileşenleri, Makefile, ci.yml, Dockerfile ve test dosyalarının çoğu.\n\nKritik ya da yüksek önemde bulgu yok. Görev mesajındaki iki yeni değişmez kural koda uyuyor:\n- **Gönder kitleyle büyümez:** `Send` yalnızca CAS ve `Freeze` yapıyor (kanal başına tek INSERT…SELECT); mesajları `Expand` oluşturuyor; finalizer `expanded_at` istiyor.\n- **Mesaj yazımları geçiş tablosundan türer:** dispatch paketindeki her durum yazımı `Target()`/`sources()` kullanıyor.\n\n| # | Önem | Kural | Dosya:satır | Bulgu |\n|---|---|---|---|---|\n| 1 | orta | Liste dışı (R36b) | ~/Desktop/case_study_claude/backend/internal/campaign/service.go:399-407 ve ~/Desktop/case_study_claude/backend/internal/migrations/00003_campaigns_and_queue.sql:24 | `HTTPS://…` biçimindeki CTA doğrulamayı geçiyor, DB CHECK'e takılıyor ve 500 INTERNAL dönüyor |\n| 2 | orta | 7 (eksik test) | ~/Desktop/case_study_claude/backend/internal/campaign/approve.go:224,230 ve ~/Desktop/case_study_claude/backend/internal/dispatch/prepare.go:63,128-136 | SMS altbilgisinin onayda dondurulup worker render'ına girmesi hiçbir testte dolu bir altbilgiyle sınanmıyor |\n| 3 | düşük (olası) | 3 (R32) | ~/Desktop/case_study_claude/backend/internal/llm/runner.go:409, ~/Desktop/case_study_claude/backend/internal/llm/stream.go:207, ~/Desktop/case_study_claude/backend/internal/campaign/repo.go:305 | raw_output önce 65.536 bayta kırpılıyor, sonra NUL karakterleri 3 bayta genişliyor; CHECK ihlali yüzünden kayıt düşüyor ve 500 dönüyor |\n| 4 | düşük (olası) | 4 (R16b, R17f) | ~/Desktop/case_study_claude/backend/internal/dispatch/dispatcher.go:197,273-277,298-300 | `fits()` son denemedeki durum sorgusunun süresini kira bütçesine katmıyor; kira dolarsa sağlayıcıya 7. istek gider |\n| 5 | düşük | 7 (D4 ile D24 çelişkisi) | ~/Desktop/case_study_claude/backend/internal/testkit/send_check.sql:26-39 ve ~/Desktop/case_study_claude/scripts/send-check.sh:81 | \"istek = deneme\" eşitliği, deneme sayılan bağlantı reddinde yanlış FAIL verir |\n| 6 | düşük | 7 (eksik test) / 5 | ~/Desktop/case_study_claude/backend/internal/provider/client.go:120-126 | Retry-After tarihinin yanıtın `Date` başlığına göre okunması istemci düzeyinde test edilmiyor |\n| 7 | düşük (olası) | 5 (R17a) | ~/Desktop/case_study_claude/backend/internal/dispatch/classify.go:58-66 | 408 kalıcı hata (rejected) sayılıyor, hiç yeniden denenmiyor |\n| 8 | düşük | Liste dışı (R10g) | ~/Desktop/case_study_claude/backend/internal/campaign/service.go:399-407 ve ~/Desktop/case_study_claude/backend/internal/content/render.go:35-37 | `{{` içeren CTA kabul ediliyor ve gönderilen e-postaya aynen giriyor |\n| 9 | düşük | 1 | ~/Desktop/case_study_claude/web/src/components/BriefEditor.vue:20-24 ve ~/Desktop/case_study_claude/web/src/components/CharCounter.vue:9 | Brief sayacı kırpılmamış metni sayıyor; sunucu ve buton kırpılmış metni ölçüyor |\n| 10 | düşük | 5 | ~/Desktop/case_study_claude/backend/internal/dispatch/dispatcher.go:316-331 | Sonuç yazımı tekrar denenirken `time.Sleep` ve yerel saat kullanılıyor |\n\n- **#1, ~/Desktop/case_study_claude/backend/internal/campaign/service.go:403-407:**\n  - Senaryo: kullanıcı bağlantıyı `HTTPS://shop.example.com` diye yazıyor. Formdaki `type=\"url\"` bunu kabul ediyor (~/Desktop/case_study_claude/web/src/views/NewCampaignView.vue:38,68).\n  - Go'nun `url.Parse`'ı şemayı küçük harfe çevirir; bu yüzden `u.Scheme != \"https\"` kontrolü geçer. Ama fonksiyon özgün metni (`&v`) döndürür.\n  - INSERT, büyük/küçük harfe duyarlı `CHECK (cta_url LIKE 'https://%')` kısıtını ihlal eder. Hata ~/Desktop/case_study_claude/backend/internal/api/respond.go:40'ta INTERNAL'a eşlenir. Sonuç 422 `CTA_URL_INVALID` yerine 500 ve bir \"request failed\" logu. PATCH'te de aynı olur.\n  - Düzeltme yönü: doğrulayıcı ile CHECK aynı kuralı uygulamalı (şemayı normalize edip saklamak ya da reddetmek), `HTTPS://` için bir test eklenmeli.\n- **#2, approve.go:230 ile prepare.go:128-136:**\n  - Zincir (Y25, R8f): API'nin `SMS_FOOTER`'ı readiness'te 160'a sayılır, onayda `approved_sms_footer`'a dondurulur, worker bu değerle render eder.\n  - Bütün API, worker ve e2e testleri altbilgisiz yığınla koşuyor. `testkit.Options.SMSFooter` (~/Desktop/case_study_claude/backend/internal/testkit/stack.go:36-37) hiçbir testte doldurulmuyor.\n  - e2e'nin 9. adımı (~/Desktop/case_study_claude/backend/internal/e2e/e2e_test.go:274) render'ı yine boş altbilgiyle tekrarlıyor. Worker altbilgiyi hiç eklemese ya da dondurulan yerine güncel env'i kullansa da hiçbir test kırılmaz. Birim testleri yalnızca saf fonksiyonları kapsıyor.\n  - Düzeltme yönü: dolu bir altbilgiyle approve, send ve sağlayıcı yükü testi; yükte altbilgi var mı, 160'a sayılıyor mu, onaydan sonra env değişse de dondurulan mı kullanılıyor.\n- **#3, runner.go:409, stream.go:207, repo.go:305:**\n  - Çıktı önce `TruncateBytes(…, 65536)` ile kırpılıyor. Ardından `noNUL` her U+0000'ı 3 baytlık U+FFFD yapıyor.\n  - 64 KiB'a ulaşan ve en az bir ham NUL içeren bir çıktı `octet_length(raw_output) <= 65536` kısıtını (00003:83) aşar. `Run` \"llm: record call\" hatasıyla biter: istemci LLM_OUTPUT_INVALID yerine INTERNAL alır ve deneme `llm_calls`'a yazılmaz (R32a).\n  - `TestLLMCallRowsNeverFailOnNUL` yalnızca kısa bir çıktıyı sınıyor.\n  - Ulaşılabilirlik düşük: structured outputs ham kontrol karakterine büyük olasılıkla izin vermez.\n  - Düzeltme yönü: NUL değişimini kırpmadan önce yapmak.\n- **#4, dispatcher.go:197,273-277,298-300:**\n  - `fits()` yalnızca `slot + ProviderTimeout + 1 sn ≤ kira sonu` istiyor.\n  - Son denemede (6.) sonuç belirsizse aynı kira içinde bir durum sorgusu daha yapılıyor (`Resolve`, 5 sn zaman aşımı). Örnek zaman çizelgesi: 24. saniyedeki slot, 29. saniyede zaman aşımı, sorgu 34. saniyeye kadar sürebilir.\n  - Kira 30. saniyede dolar ve mesaj yeniden kiralanırsa, `attempts` hâlâ 5 olduğu için mesaj tekrar gönderilir; ilk worker'ın yazımı token uyuşmazlığıyla düşer.\n  - Sağlayıcı anahtarla tekilleştirdiği için çift teslim yok. Ama sağlayıcıya 7. istek gider (R17f) ve send-check'te istek sayısı deneme sayısından farklı çıkar.\n  - Düzeltme yönü: belirsiz son deneme için kirada durum sorgusuna da pay bırakmak.\n- **#5, send_check.sql:26-39 ve send-check.sh:81:**\n  - D1/D4'e göre bağlantı reddi deneme sayılıyor: dispatcher.go:240-241 ve classify.go:43-51 her denemeyi `Attempted: true` ile `send_attempts`'e yazıyor. Ama böyle bir istek sağlayıcının `request_log`'una hiç düşmüyor.\n  - Şu üç kontrol eşitlik istiyor: send-check.sh:81, ~/Desktop/case_study_claude/backend/internal/e2e/e2e_test.go:232 ve ~/Desktop/case_study_claude/backend/internal/worker/worker_test.go:82.\n  - Sağlayıcı kapalıyken (R35d) ya da log yazamadan çöktüğünde, doğru çalışan bir gönderim FAIL alır. Belgedeki değişmez \"her istek kayıtlı bir denemedir\" (istekler ⊆ denemeler); kontrol bundan daha güçlü.\n  - Düzeltme yönü: karşılaştırmayı sağlayıcıya ulaşan denemelerle sınırlamak.\n- **#6, ~/Desktop/case_study_claude/backend/internal/provider/client.go:120-126:**\n  - Referans zaman `Date` başlığından alınıyor (D4 M4 revizyonu).\n  - ~/Desktop/case_study_claude/backend/internal/provider/client_test.go:78 yalnızca saniye biçimini sınıyor. `httpx` testi ayrıştırıcıyı açık bir referansla sınıyor.\n  - Kod `time.Now()` kullansa da hiçbir test kırılmaz.\n  - Düzeltme yönü: saati kaydırılmış `Date` ve HTTP tarihli Retry-After döndüren sahte sunucuyla bir istemci testi.\n- **#7, ~/Desktop/case_study_claude/backend/internal/dispatch/classify.go:58-66:**\n  - 2xx, 409, 429 ve 5xx dışındaki her durum kodu ClassRejected oluyor. 408 de `failed(rejected)` olur ve yeniden denenmez.\n  - R17a zaman aşımını geçici hata sayıyor. LLM istemcisi (D20) de 408'i geçici sayıyor.\n  - Mock 408 döndürmediği için bugün tetiklenmiyor.\n  - Düzeltme yönü: 408'i geçici sınıfa almak ve D4 tablosuna yazmak.\n- **#8, service.go:399-407 ve render.go:35-37:**\n  - `url.Parse` yol ve sorgudaki `{` ile `}` karakterlerini kabul ediyor.\n  - CTA satırı render'dan sonra ekleniyor. Bu yüzden `https://shop.example.com/?u={{first_name}}` gibi bir bağlantı gönderilen e-postada `{{` olarak kalır (R10g).\n  - Düzeltme yönü: CTA'da süslü parantezi reddetmek ya da kodlamak.\n- **#9, BriefEditor.vue:20-24 ve CharCounter.vue:9:**\n  - Sayaç kırpılmamış brief'i sayıyor. Geçerlilik kontrolü (~/Desktop/case_study_claude/web/src/views/NewCampaignView.vue:27-30) ve sunucu (`checkBrief`, service.go:361) kırpılmış metni ölçüyor.\n  - Baş ya da sondaki boşluklar yüzünden sayaç kırmızı \"2003 / 2000\" gösterirken buton etkin olabilir ve sunucu brief'i kabul eder.\n  - Sayım rune ile doğru yapılıyor; yalnızca gösterilen sayı sunucunun ölçtüğü değil.\n  - Düzeltme yönü: sayaca kırpılmış metni vermek.\n- **#10, dispatcher.go:316-331:**\n  - Bu bir DB yazımı tekrarı, retry zamanlaması değil; Retry-After kararları `app_now()` ile doğru veriliyor.\n  - Ama kontrol listesindeki \"time.Sleep ile bekleme yok\" kuralına harfiyen uymuyor ve `ctx`'i dinlemiyor. Testlerde saat ileri sarılınca kiranın yerel tahmini DB'deki kiradan sapar; yazım token'la korunduğu için zararsız.\n  - Düzeltme yönü: `ctx`'e bağlı bir zamanlayıcı kullanmak ya da gerekçeyi D2'ye yazmak.\n\n**Kural bazında durum**\n1. **Rune ile sayım:** bulgu var (düşük, #9).\n   - Bakılanlar: textx'in `Len`, `Truncate`, `TruncateBytes` ve `TrimSpace` fonksiyonları; content'teki `WorstCase`, `FieldLength`, `Message` ve `Check`.\n   - Ayrıca onay notu, `checkBrief`, `idValue`, `Classify.Detail` ve web'deki count.ts, ContentEditor ve ApprovalPanel.\n   - Ortak vektörlerde NFD ş, emoji, ZWJ, bayrak, GSM genişletilmiş karakterler ve 160/161 × ş var; iki taraf da bu vektörleri kullanıyor.\n   - Limitlerde `len()` ya da `.length` kullanılmıyor. Tek istisna `smsInfo`, ve o UCS-2 parça sayısı için bilerek UTF-16 birimi sayıyor.\n2. **Segment SQL'i parametreli:** temiz.\n   - Bakılanlar: `Builder.Arg`, parametre olarak `as_of`; `Freeze`, `Enqueue`, `Prepare`, `Lease`, `Release`, `Apply`, `Reserve`; `repo.update` (sütunlar beyaz listeden); finalize, content_repo, live, idem, mockprovider.\n   - send_check.sql değeri `set_config` ile alıyor; betikler psql değişkenleri (`:'var'`) kullanıyor.\n   - forbidigo'nun `Sprint*` kuralı dispatch, idem, live ve mockprovider paketlerini de kapsıyor.\n3. **LLM çıktısı doğrulanıyor ve escape ediliyor:** bulgu var (düşük, #3).\n   - Bakılanlar: `finish` yalnızca `end_turn`'de doğruluyor; `max_tokens` ve refusal çıktısı kullanılmıyor.\n   - Segment yolu: ham bayt kontrolü, kanonikleştirme, şema, katı çözüm, anlamsal kurallar. Uninterpretable sonuç nihai.\n   - Hata yanıtlarında `publicParams` ile `detail` ayıklanıyor; `draft_discarded` ham çıktı taşımıyor.\n   - web/src'de `v-html`, `innerHTML`, `insertAdjacentHTML` ya da `:href` yok; XSS testleri var.\n   - `Reachable()` sunucuda ekleniyor (R30c); zarflarda alıcı verisi yok ve bu testle sınanıyor (R30d).\n4. **Idempotency ve sürüm kontrolleri:** bulgu var (düşük, #4); temel mekanizma temiz.\n   - Bakılanlar: `withReplay` ve create; etkiyle aynı transaction; özet `If-Match`'i kapsıyor; farklı gövde 422; yalnızca 2xx saklanıyor.\n   - Bütün düzenlemelerde `If-Match` ve CAS var. `Approve` ve `Send` CAS koşulu olarak sürüm, durum, kira ve sürüm kimliklerini kullanıyor.\n   - Mesaj yazımları token ve durumla korunuyor. `UNIQUE` kısıtları ve `ON CONFLICT DO NOTHING` var; `message_id()` UUIDv5; render bir kez saklanıyor.\n   - 20 paralel gönder testi mevcut.\n5. **Retry-After:** bulgu var (düşük, #7 ve #10; #6 test boşluğu).\n   - Bakılanlar: Retry-After saniye ve HTTP tarihi biçiminde okunuyor; negatif ve kesirli değerler yok sayılıyor.\n   - `Decide` bekleme olarak max(backoff, Retry-After) alıyor; 6 deneme ve 5 dakika (K1) sınırı var; belirsizse sağlayıcıya soruluyor.\n   - Jitter deterministik ve ±%20. `next_attempt_at` `app_now()` ile yazılıyor. 400 ve 422 denenmiyor.\n6. **Loglarda kişisel veri:** temiz.\n   - Bakılanlar: backend'deki bütün slog çağrıları (alanlar: request_id, campaign_id, message_id, channel, error) ve logx maskeleme.\n   - Ayrıca bilinmeyen hatanın 500 yanıtı, `last_error`, mock'ların logları, betik çıktıları ve nginx access log.\n   - HTTP yanıtlarında adres yok; önizleme yalnızca ad gösteriyor, bu da tasarım gereği.\n7. **Testler davranışı test ediyor:** bulgu var (orta #2; düşük #5 ve #6).\n   - Koşulsuz `t.Skip`, `.skip` ya da `.only` yok; race detector açık (Dockerfile:77).\n   - Testlerdeki `time.Sleep`'ler ya son tarihli yoklama döngüsü ya da synctest içinde.\n   - Seed altın digest testi değişmemiş, `Version` 2; iki prompt sürümünün özeti sabitlenmiş.\n   - dispatch, worker, approve/send ve e2e davranış testleri güçlü.\n\nSorun bulunmayan başlık sayısı: 2 (madde 2 ve madde 6).\n\n**Doğrulanamayanlar**\n- Git diff görülemediği için şunlar belirlenemedi:\n  - Faz-3'e göre bir assert'in gevşetilip gevşetilmediği.\n  - İki yeni prompt'un sabitlenmiş özetinin faz içinde ilk kullanımdan sonra değişip değişmediği.\n  - seed/generate.go değişikliğinin çıktıyı etkileyip etkilemediği. Altın test değişmediği ve `Version` 2 kaldığı için etkilemediği anlaşılıyor.\n- Çalışma zamanına bağlı olanlar:\n  - D2'deki ≤100/sn sınırının gerçek ağ dalgalanmasında tutup tutmadığı.\n  - R14a'nın 500 ms sınırının CI'da sağlanıp sağlanmadığı.\n  - Gerçek zamana bağlı testlerin kararlılığı: `TestOwnLimitIsLoggedApartFromInjected429` (8 ardışık isteğin 1 sn'ye sığması ve 1,1 sn bekleme) ve `TestSendOfTheWholeSeedIsQuick`.\n- #1, Go'nun `net/url`'ünün şemayı küçük harfe çevirmesine dayanıyor; standart kütüphane davranışı, komut çalıştırılarak doğrulanmadı.\n- #3'ün gerçek Claude'da ulaşılabilir olup olmadığı (ham U+0000 üretimi) ve #7'nin gerçek bir sağlayıcıda (408) karşılığı doğrulanamadı."
}
```

#### Araç sonucu

```
{"success":true,"message":"Report delivered to your caller."}
```
