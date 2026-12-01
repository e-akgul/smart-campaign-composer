# Ajan 42: code-reviewer — Review V2 A/B variants

Başlangıç 2026-12-01 12:49:39 · model claude-opus-5-5 · ana oturumdaki çağrı `toolu_01LM6XTNP9AC3f97rnHRf57U`

## Görev · 2026-12-01 12:49:39

Review milestone V2 of the bonus "A/B variants" (R53) in ~/Desktop/case_study_claude, uncommitted on branch dev/faz-5-bonus on top of the committed V1 (language sets, commit 4625b72). Read DECISIONS.md D30 (its "A/B varyantları" table) first. You cannot run commands.

Apply your seven-point checklist, plus:
- The split: `dispatch.Enqueue` SQL (md5 parity per campaign and person, `l.lang || '_b'` only when the set exists and `c.ab_test`) versus `campaign.abBucket` / `variantFor` in Go: do they give the same arm for every person (byte order, text formatting of the ids, uuid text form)? Is the arm the same on both channels and stable on re-expansion?
- Approval and readiness with ab_test (SetKeys(langs, ab)), the approval digest (ab_test omitempty), PATCH of ab_test revoking approval, the generation lease carrying ab.
- live.go per-variant counters: totals still add up (R20c)? Omitted with one set? The snapshot dedupe key still works?
- Migration 00010: forward-only, default.
- Web: ABToggle and its disabled conditions, setKeys/setLabel (A/B labels), tabs with four sets, the dashboard "Metin setleri" card (shares, plain Turkish, no claim of a winner), the send dialog note; no v-html.
- Tests weakened? send-flow checkbox count 3 → 4; languages.spec A/B tests; worker TestABSplitsEachLanguage computes the arm independently in SQL.

Files: backend/internal/migrations/00010_ab_test.sql, backend/internal/campaign/{repo.go,repo_test.go,service.go,approve.go,content.go}, backend/internal/api/{campaigns.go,languages_test.go}, backend/internal/dispatch/enqueue.go, backend/internal/live/live.go, backend/internal/worker/languages_test.go, web/src/components/{ABToggle.vue,ContentEditor.vue,ContentPanel.vue,CampaignSummary.vue,SendDashboard.vue,SendDialog.vue}, web/src/views/{CampaignView.vue,NewCampaignView.vue}, web/src/{api/types.ts,stores/campaign.ts,i18n/tr.ts,i18n/errors.ts,text/title.ts}, web/src/__tests__/{languages.spec.ts,send-flow.spec.ts}, docs/api.md, docs/architecture.md, README.md, DECISIONS.md.

Report findings ranked by severity with file:line, what breaks and a concrete scenario. Do not edit files.

## Görev · 2026-12-01 12:49:39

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
 "pattern": "^## D30|A/B varyantları",
 "path": "~/Desktop/case_study_claude/DECISIONS.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
44:| D30 | Metin setleri: kullanıcının diline göre içerik ve A/B varyantları | Kampanya Türkçenin yanında İngilizce de yazılabilir; model iki seti tek çağrıda yazar, her set ayrı doğrulanır; dili İngilizce olan alıcıya İngilizce set, geri dönüş metinleri ve sistem satırları gider | Kabul |
1028:## D30 — Metin setleri: kullanıcının diline göre içerik ve A/B varyantları (bonus, R54, R53)
1030:- **Bağlam:** Case'in bonuslarından "Kullanıcının diline göre içerik". Seed'de kullanıcıların yaklaşık %10'unun dili İngilizce (`users.language`; örnek brief'in 291 kişilik kitlesinde 29 kişi). Bugüne kadar herkese tek bir Türkçe metin gidiyordu. Kullanıcı A/B varyantlarını da istedi; ikisi aynı altyapıyı ister: bir kampanyada birden fazla metin seti. Bu karar o altyapıyı ve dili kapsar; A/B ayrı bir taş olarak bunun üstüne gelir.
1044:- **A/B varyantları (R53, ikinci taş):**
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 1028,
 "limit": 80
}
```

#### Araç sonucu

```
1028	## D30 — Metin setleri: kullanıcının diline göre içerik ve A/B varyantları (bonus, R54, R53)
1029	
1030	- **Bağlam:** Case'in bonuslarından "Kullanıcının diline göre içerik". Seed'de kullanıcıların yaklaşık %10'unun dili İngilizce (`users.language`; örnek brief'in 291 kişilik kitlesinde 29 kişi). Bugüne kadar herkese tek bir Türkçe metin gidiyordu. Kullanıcı A/B varyantlarını da istedi; ikisi aynı altyapıyı ister: bir kampanyada birden fazla metin seti. Bu karar o altyapıyı ve dili kapsar; A/B ayrı bir taş olarak bunun üstüne gelir.
1031	- **Karar ve alternatifler:**
1032	
1033	| Konu | Karar | Alternatif | Neden |
1034	|---|---|---|---|
1035	| Seçenek | `campaigns.content_languages` (`{tr}` ya da `{tr,en}`; Türkçe her zaman var). Oluştururken ya da PATCH ile; değişiklik düzenlemedir, onayı kaldırır (D8) | Dil başına ayrı kampanya | Tek kampanya, tek onay, tek dashboard; kitle aynı kalır |
1036	| Veri | `content_versions.variants jsonb`: Türkçe dışındaki setler (`{"en": {sms_text, email_subject, email_body}}`); Türkçe set eski sütunlarda. `messages.variant`: mesajın aldığı set. Migration 00009 | Ayrı `content_texts` tablosu | Sürüm satırı bütün setleri birlikte dondurur: onaylanan sürüm onaylanan bütün metinlerdir; eski kampanyalar ve tek setli akış hiç değişmez |
1037	| Kime hangi set | Genişletmede SQL'de: dili `en` olan alıcı, kampanya İngilizce yazılıyor ve onaylı sürümde `en` seti varsa `en`, yoksa `tr` (`dispatch.Enqueue`); önizleme aynı kuralı Go'da uygular (`campaign.variantFor`). Seçim `messages.variant`'a yazılır, `Prepare` o seti render eder | Gönderim anında seçmek | Seçim mesajla birlikte sabitlenir: yeniden deneme aynı metni gönderir, `rendered` ilk denemede donar, D3'ün `payload_mismatch` güvencesi değişmez |
1038	| Dil | Geri dönüş metinleri dile göre ("Valued customer", "your city"); e-postanın sistem satırları (kampanya bağlantısı, abonelikten çıkma) alıcının dilinde, bağlantılar aynı. En kötü durum ölçümü setin diliyle (`content.Env.Lang`) | Türkçe geri dönüş ve sistem satırı | İngilizce bir e-postanın Türkçe "Değerli Müşterimiz" ya da Türkçe abonelik satırıyla gitmesi yarım iş olurdu |
1039	| LLM | Prompt `content.v2` (v1 değişmedi): zarfta `sets`; şema istek başına üretilir ve düzdür: Türkçe alanlar eski adlarıyla, diğerleri önekli (`en__sms_text`), böylece akış (D23) değişmeden her alanı izler. Bütün setler tek çağrıda yazılır; her set kendi diliyle ayrı doğrulanır, eksik ya da fazla set şema hatasıdır ve onarıma gider (R25) | Dil başına ayrı çağrı | Tek çağrıda setler aynı teklifi taşır; maliyet ve süre tek üretim kadar. Bedel: bir setin hatası bütün cevabı onarıma gönderir |
1040	| Doğrulama ve onay | Her set aynı kurallardan geçer; hata yolu seti adlandırır (`/en/email_body`). Kampanyanın yazıldığı bir dilin seti yoksa onay engeli `CONTENT_SETS_INCOMPLETE`. Onay özeti bütün setlerin özetini içerir; yalnızca Türkçe yazılan kampanyanın özeti eskisiyle aynıdır (`content.DigestSet`) | Eksik seti Türkçeyle doldurmak | Sessiz yedek, İngilizce okuyucuya beklenmedik Türkçe metin demektir; kararı pazarlamacı verir |
1041	| Uyarılar (R12) | Her set brief'le ayrı karşılaştırılır; İngilizce setin uyarı kimliği seti taşır (`PERCENT_NOT_IN_BRIEF:en/sms_text:…`) ve ayrıca kabul edilir. `30%` brief'teki `%30`'la aynı sayılır | Yalnızca Türkçeyi denetlemek | Uydurma oran İngilizce metinde de yakalanır |
1042	| Arayüz | Brief kartında ve yeni kampanya formunda "İngilizce konuşanlara İngilizce metin gönder". İçerik adımında set sekmeleri (Türkçe, İngilizce); akış sırasında sekme yazılan seti izler; kayıt bütün setleri tek PUT'la gönderir; eksik set sekmede "eksik" ve özet sütununda yapılacak olarak görünür; önizleme alıcının hangi seti aldığını söyler | Ayrı sayfa | Aynı düzenleyici, sayaçlar ve önizleme her sette çalışır |
1043	
1044	- **A/B varyantları (R53, ikinci taş):**
1045	
1046	| Konu | Karar | Alternatif | Neden |
1047	|---|---|---|---|
1048	| Kapsam | `campaigns.ab_test` (migration 00010) her dilde ikinci bir set ister: `tr_b`, `en_b`; en fazla dört set (kullanıcı kararı: her dilde A/B) | A/B yalnızca Türkçede | İngilizce alıcılar da test edilir; kollar küçük kalır, sayılar dashboard'da görünür |
1049	| Bölme | Kişi başına `md5("<kampanya id>:<kullanıcı id>")`'nin ilk baytı tek ise B (`dispatch.Enqueue` SQL'de, `campaign.abBucket` önizlemede, aynı hesap). Seçim `messages.variant`'a yazılır | Kanal başına tam yarı yarıya bölme (`row_number`) | Kişi iki kanalda da aynı kolu alır ve yeniden genişletme aynı sonucu verir; test kirlenmez. Bedel: bölme rastgeledir, küçük kitlede kollar %50'den birkaç puan sapabilir (R53'ün "%2 içinde" ölçütü yalnızca büyük kitlede tutar); dashboard payı gösterir |
1050	| İçerik | Model B'yi aynı teklifle, başka bir açıdan yazar (prompt `content.v2`'nin kuralı); B de aynı doğrulayıcılardan ve doğruluk uyarılarından geçer | B'yi pazarlamacının yazması | İki metin de üretilir, ikisi de düzenlenebilir |
1051	| Ölçüm | Canlı durumda set başına sayaçlar (`variants`); dashboard'da "Metin setleri" kartı. Kazanan seçilmez | Açılma ve tıklamaya göre kazanan | Sahte sağlayıcı açılma ya da tıklama üretmiyor; uydurma bir kazanan yanıltıcı olurdu. Kartta ve README'de açıkça yazılı |
1052	
1053	- **Bedel:**
1054	  - Tarih ve son gün kontrolleri Türkçe ifadelere dayanır (D22); İngilizce sette çalışmaz. Oran, tutar, bağlantı, kupon ve modelin yazdığı abonelik satırı ("unsubscribe", "opt out") kontrolleri çalışır.
1055	  - Alıcının dili genişletme anında okunur; gönder ile genişletme arasındaki saniyelerde dil değişirse yeni dil geçerlidir.
1056	  - Seed'deki adlar Türkçe; İngilizce alıcılar da Türkçe adlarla gelir.
1057	- **Kanıt:**
1058	  - `content/sets_test.go`: set anahtarları; İngilizce geri dönüş ve sistem satırları; set doğrulaması ve hata yolu; eksik ya da fazla set; tek setli özetin eskisiyle aynı olması; set başına uyarılar.
1059	  - `api/languages_test.go`: seçenek; İngilizce setin denetimi ve onay engeli; alıcının diliyle önizleme; modelin iki seti yazıp akıtması.
1060	  - `worker/languages_test.go`: tam yığında gönderim; her mesajın setinin alıcının diline uyması; İngilizce e-postaların İngilizce sistem satırı; send-check temiz. A/B: her mesajın setinin bağımsız hesaplanan kola uyması, kimsenin iki set almaması, iki kolun da mesaj alması, canlı sayaçların DB'yle eşitliği, B metninin yalnızca B koluna gitmesi.
1061	  - `TestGoldenContentRequest` (v2), `TestPublishedPromptsDoNotChange`.
1062	  - Arayüz: `languages.spec.ts`.
1063	- **İnceleme düzeltmeleri (2026-12-01, kullanıcının seçtikleri):**
1064	  - Dil seçeneği, kaydedilmemiş düzenleme varken ve model çalışırken kapalı.
1065	  - Elle yazma düzenleyicisi setler değişince yeniden kurulur.
1066	  - Alan hatası setin adını söyler ("İngilizce: …").
1067	  - Model her dilin en uzun geri dönüş metnini bilir.
1068	  - Önizleme her setin en kötü durumunu verir (`worst_cases`).
1069	  - Veritabanı yalnızca `{tr}` ve `{tr,en}` dil listelerini ve üç metni tam setleri kabul eder.
1070	  - Seti eksik bir mesaj başka dilde gitmez, açıkça başarısız olur (`render_limit`).
1071	  - Gönderim testi İngilizce mesajların metnini de doğrular.
1072	  - İki setli istek için ayrı test.
1073	- **İlgili:** R53, R54, R10, R12, R13, R25; D3, D5, D8, D22, D23.
1074	- **Durum:** Kabul (2026-12-01; kullanıcının seçtiği bonus).
1075	
1076	---
1077	
1078	## Review soruları (requirements.md Ek B)
1079	
1080	1. **Neden Claude'a salt-okunur bir replikada SQL yazdırmadık?** (D5)
1081	   - Salt-okunur SQL bile her sütunu okuyabilir; kişisel veriye erişim açılır.
1082	   - İzin filtresi sorgudan çıkarılabilir; pahalı sorgular servis dışı bırakmaya yol açabilir.
1083	   - Üretilen SQL'in anlamı doğrulanamaz ve kullanıcıya insan-okunur gösterilemez.
1084	   - DSL ise beyaz liste, kanonikleştirme, açıklanabilirlik ve zorunlu izin filtresi sağlar.
1085	2. **Gönderim "exactly-once" mı?** (D3) Ağ üzerinden kesin "bir kez" garanti edilemez.
1086	   - Teslim at-least-once'tır; idempotent alıcıyla birlikte etkin olarak bir kez olur.
1087	   - Belirsiz sonuçlar anahtar tekrarıyla çözülür; tekrarlar DB kısıtları ve korunan yazımlarla emilir.
1088	3. **Hız sınırlayıcı worker'lar arasında nasıl paylaşılıyor; retry'lar dahil mi?** (D2) Kanal başına tek bir Postgres satırı tüm worker'ların slotlarını dağıtır. Retry'lar da slot alır. Slot zamanları DB saatinden gelir; worker'lar göreli bekler.
1089	4. **1 milyon alıcıda ne olur?** (D1, D2, architecture.md §9)
1090	   - Kitle partilerle oluşturulur.
1091	   - 100/sn'de kanal başına yaklaşık 2,8 saat sürer.
1092	   - Sayılar indeksli toplu sorgudan, büyüdükçe sayaç tablolarından gelir.
1093	   - Hızlanmak için limitleyici anahtarı (sağlayıcı hesabı, kanal) olur ve rota sayısı artırılır.
1094	5. **Key olmadan prompt'ların çalıştığını nereden biliyorsunuz?** (D6) Prompt kalitesini bilmiyoruz; bunu açıkça sınırlama olarak yazıyoruz.
1095	   - Bildiklerimiz:
1096	     - istek biçiminin geçerli olduğu (mock gerçek API'nin 400'lerini döndürür);
1097	     - yanıtın doğru ayrıştırıldığı (wire uyumlu mock, SDK'nın kendi ayrıştırıcısı);
1098	     - geçersiz çıktının yakalandığı (doğrulama katmanı).
1099	   - Kalite için: key ile tek komutluk smoke test (R28f) ve golden brief değerlendirme seti (R59, bonus).
1100	6. **İYS / "RET" ret metni 160 karakter sınırına nasıl sığar?** (D15, Y25)
1101	   - Yapılandırılabilir SMS altbilgisi 160 sayımına dahildir.
1102	   - Prompt'a verilen karakter bütçesi altbilgi kadar düşer.
1103	   - Yasal süreç kapsam dışı.
1104	7. **Claude ile insan ayrıştığında ne olur?** (D8, D13, R13g)
1105	   - Son karar insanındır. İnsanın her düzenlemesi yeni bir sürüm olur ve aynı doğrulayıcılardan geçer.
1106	   - Yumuşak uyarılar gerekçeyle kabul edilebilir.
1107	   - Sert kurallar (160/80, izin, şema) hiçbir koşulda geçilemez.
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
63			                 AND get_byte(decode(md5($1::text || ':' || a.id::text), 'hex'), 0) % 2 = 1 THEN '_b' ELSE '' END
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

### Araç çağrısı: Grep

```
{
 "pattern": "abBucket|variantFor|ABTest|ab_test|AB\\b",
 "path": "~/Desktop/case_study_claude/backend",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/api/campaigns.go:39:		"ab_test": map[string]any{"type": "boolean"},
backend/internal/api/languages_test.go:184:func TestABTestOption(t *testing.T) {
backend/internal/api/languages_test.go:187:	r := s.do("PATCH", "/api/campaigns/"+id, `{"ab_test":true}`, map[string]string{"If-Match": `"1"`})
backend/internal/api/languages_test.go:188:	if r.status != 200 || r.body["ab_test"] != true {
backend/internal/campaign/approve.go:110:	for _, k := range content.SetKeys(c.ContentLanguages, c.ABTest) {
backend/internal/campaign/approve.go:286:		ABTest    bool     `json:"ab_test,omitempty"`
backend/internal/campaign/approve.go:287:	}{d.Brief, d.Channels, d.CTAURL, textx.NFC(footer), d.Segment.ID, d.Content.ID, contentDigest(d), extraLanguages(d.ContentLanguages), d.ABTest})
backend/internal/campaign/content.go:267:	allowed := content.SetKeys(c.ContentLanguages, c.ABTest)
backend/internal/campaign/content.go:389:		key := variantFor(c, &cv, r.language, userID)
backend/internal/campaign/content.go:397:// variantFor is the set a recipient gets (D30): the English one for an
backend/internal/campaign/content.go:400:// the people whose bucket is 1 (abBucket). dispatch.Enqueue makes the same
backend/internal/campaign/content.go:402:func variantFor(c Campaign, cv *ContentVersion, language string, userID int64) string {
backend/internal/campaign/content.go:409:	if c.ABTest && abBucket(c.ID, userID) == 1 {
backend/internal/campaign/content.go:417:// abBucket is a person's arm of a campaign's A/B test: the first byte of
backend/internal/campaign/content.go:420:func abBucket(campaignID string, userID int64) int {
backend/internal/campaign/repo.go:51:	// ABTest asks for a second text set per language (D30, R53); each
backend/internal/campaign/repo.go:53:	ABTest bool `json:"ab_test"`
backend/internal/campaign/repo.go:76:	send_at, schedule_estimate, schedule_failure, content_languages, ab_test`
backend/internal/campaign/repo.go:90:		&c.CreatedAt, &c.UpdatedAt, &c.GenInProgress, &sendAt, &estimate, &failure, &c.ContentLanguages, &c.ABTest)
backend/internal/campaign/repo.go:112:		`INSERT INTO campaigns (id, brief, channels, cta_url, status, version, content_languages, ab_test) VALUES ($1, $2, $3, $4, $5, 1, $6, $7)
backend/internal/campaign/repo.go:142:func setABTest(v bool) assign            { return assign{"ab_test", v} }
backend/internal/campaign/repo.go:217:		RETURNING brief, channels, cta_url, segment_version_id::text, content_languages, ab_test`, id, version, token, LeaseDuration, fromStates(Edit)).
backend/internal/campaign/service.go:77:	// ABTest: a second text set per language (D30, R53).
backend/internal/campaign/service.go:78:	ABTest bool `json:"ab_test"`
backend/internal/campaign/service.go:103:	c, err := insert(ctx, tx, ids.New(), brief, channels, cta, languages, in.ABTest)
backend/internal/campaign/service.go:188:	ABTest           *bool     `json:"ab_test"`
backend/internal/campaign/service.go:218:	if in.ABTest != nil {
backend/internal/campaign/service.go:219:		changes = append(changes, setABTest(*in.ABTest))
backend/internal/dispatch/enqueue.go:52:// same on every channel. campaign.variantFor makes the same choice for the
backend/internal/dispatch/enqueue.go:62:		       l.lang || CASE WHEN c.ab_test AND cv.variants ? (l.lang || '_b')
backend/internal/migrations/00010_ab_test.sql:6:ALTER TABLE campaigns ADD COLUMN ab_test boolean NOT NULL DEFAULT false;
backend/internal/worker/languages_test.go:101:		map[string]any{"brief": testkit.SampleBrief, "channels": []string{"sms", "email"}, "content_languages": []string{"tr", "en"}, "ab_test": true}, 0, &c); st != 201 {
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
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/repo.go",
 "offset": 40,
 "limit": 240
}
```

#### Araç sonucu

```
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
```

### Araç çağrısı: Grep

```
{
 "pattern": "CREATE TABLE (users|send_audiences)|user_ids|^\\s+id\\s+bigint",
 "path": "~/Desktop/case_study_claude/backend/internal/migrations",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/migrations/00002_seed_tables.sql:12:CREATE TABLE users (
backend/internal/migrations/00002_seed_tables.sql:13:    id            bigint PRIMARY KEY,
backend/internal/migrations/00002_seed_tables.sql:29:    id          bigint PRIMARY KEY,
backend/internal/migrations/00004_mock_provider.sql:23:    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
backend/internal/migrations/00007_send_audiences.sql:7:CREATE TABLE send_audiences (
backend/internal/migrations/00007_send_audiences.sql:10:    user_ids    bigint[] NOT NULL,
backend/internal/migrations/00007_send_audiences.sql:11:    addresses   text[] NOT NULL CHECK (cardinality(addresses) = cardinality(user_ids)),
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

### Araç çağrısı: Grep

```
{
 "pattern": "approved_digest|approvalDigest",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/campaign/approve.go:244:	digest, err := approvalDigest(d, s.messages.SMSFooter)
backend/internal/campaign/approve.go:251:		approved_channels = channels, approved_sms_footer = $4, approved_digest = $5, accepted_warnings = $6::jsonb,
backend/internal/campaign/approve.go:271:// approvalDigest is the SHA-256 of what approval locks (architecture §4.2):
backend/internal/campaign/approve.go:274:func approvalDigest(d Detail, footer string) (string, error) {
backend/internal/campaign/repo.go:175:		approved_channels = NULL, approved_sms_footer = NULL, approved_digest = NULL, accepted_warnings = NULL,
backend/internal/migrations/00003_campaigns_and_queue.sql:36:    approved_digest             text CHECK (approved_digest ~ '^[0-9a-f]{64}$'),
backend/internal/migrations/00003_campaigns_and_queue.sql:50:                     approved_channels, approved_sms_footer, approved_digest, accepted_warnings, approved_by) IN (0, 9)),
backend/internal/migrations/migrations_test.go:87:			approved_sms_footer = '', approved_digest = repeat('b', 64), accepted_warnings = '[]', approved_by = 'demo-operator',
```

### Araç çağrısı: Grep

```
{
 "pattern": "WarningsSet|usedSet\\(|Set\\(\\)",
 "path": "~/Desktop/case_study_claude/backend/internal/campaign",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/campaign/approve.go:106:func usedSet(c Campaign, cv *ContentVersion) (content.Set, []string) {
backend/internal/campaign/approve.go:107:	all := cv.Set()
backend/internal/campaign/approve.go:150:		used, missing := usedSet(c, cv)
backend/internal/campaign/approve.go:296:	used, _ := usedSet(d.Campaign, d.Content)
backend/internal/campaign/content.go:57:func (v ContentVersion) Set() content.Set {
backend/internal/campaign/content.go:184:		warnings := content.WarningsSet(j.lease.brief, j.lease.cta, j.lease.channels, cv.Set())
backend/internal/campaign/content.go:287:		if err := insertContentVersion(ctx, tx, id, &cv, content.WarningsSet(c.Brief, c.CTAURL, c.Channels, cv.Set())); err != nil {
backend/internal/campaign/content.go:367:	used, _ := usedSet(c, &cv)
backend/internal/campaign/content.go:390:		out := s.render(c, cv.Set()[key], key, r.values, r.values, url, r.sms, r.email)
backend/internal/campaign/content_repo.go:154:	v.Digest = content.DigestSet(v.Set())
backend/internal/campaign/service.go:144:		used, _ := usedSet(c, &cv)
backend/internal/campaign/service.go:145:		cv.Warnings = content.WarningsSet(c.Brief, c.CTAURL, c.Channels, used)
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/campaign/service.go",
 "offset": 60,
 "limit": 200
}
```

#### Araç sonucu

```
60		ContentEnv *ContentEnv     `json:"content_env"`
61		Readiness  *Readiness      `json:"readiness"`
62		Approval   *Approval       `json:"approval"`
63	}
64	
65	// Generation tells whether an LLM generation holds the campaign's lease.
66	type Generation struct {
67		InProgress bool `json:"in_progress"`
68	}
69	
70	// CreateInput is the body of POST /api/campaigns.
71	type CreateInput struct {
72		Brief    string   `json:"brief"`
73		Channels []string `json:"channels"`
74		CTAURL   *string  `json:"cta_url"`
75		// ContentLanguages: Turkish always; "en" adds an English set (D30).
76		ContentLanguages []string `json:"content_languages"`
77		// ABTest: a second text set per language (D30, R53).
78		ABTest bool `json:"ab_test"`
79	}
80	
81	// Create validates the input and inserts a draft campaign inside tx (the API
82	// writes the idempotency record in the same transaction).
83	func (s *Service) Create(ctx context.Context, tx pgx.Tx, in CreateInput) (Detail, error) {
84		brief, err := checkBrief(in.Brief)
85		if err != nil {
86			return Detail{}, err
87		}
88		channels := in.Channels
89		if channels == nil {
90			channels = []string{"sms", "email"} // Y6: both channels by default
91		}
92		if channels, err = checkChannels(channels); err != nil {
93			return Detail{}, err
94		}
95		cta, err := checkCTA(in.CTAURL)
96		if err != nil {
97			return Detail{}, err
98		}
99		languages, err := checkLanguages(in.ContentLanguages)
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
```

### Araç çağrısı: Grep

```
{
 "pattern": "func (SetKeys|LangOf|DigestSet)",
 "path": "~/Desktop/case_study_claude/backend/internal/content",
 "output_mode": "content",
 "-A": 25
}
```

#### Araç sonucu

```
backend/internal/content/sets.go:37:func LangOf(key string) string { return strings.TrimSuffix(key, "_b") }
backend/internal/content/sets.go-38-
backend/internal/content/sets.go-39-// SetKeys are the sets a campaign needs: one per language, two with an A/B
backend/internal/content/sets.go-40-// test, in SetOrder. Turkish is always among them.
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
backend/internal/content/sets.go-56-// Keys are the set's keys in SetOrder.
backend/internal/content/sets.go-57-func (s Set) Keys() []string {
backend/internal/content/sets.go-58-	var keys []string
backend/internal/content/sets.go-59-	for _, k := range SetOrder {
backend/internal/content/sets.go-60-		if _, ok := s[k]; ok {
backend/internal/content/sets.go-61-			keys = append(keys, k)
backend/internal/content/sets.go-62-		}
backend/internal/content/sets.go-63-	}
backend/internal/content/sets.go-64-	return keys
backend/internal/content/sets.go-65-}
backend/internal/content/sets.go-66-
--
backend/internal/content/sets.go:178:func DigestSet(s Set) string {
backend/internal/content/sets.go-179-	keys := s.Keys()
backend/internal/content/sets.go-180-	if len(keys) == 1 && keys[0] == SetTR {
backend/internal/content/sets.go-181-		return Digest(s[SetTR])
backend/internal/content/sets.go-182-	}
backend/internal/content/sets.go-183-	var b bytes.Buffer
backend/internal/content/sets.go-184-	for _, k := range keys {
backend/internal/content/sets.go-185-		b.WriteString(k + "=" + Digest(s[k]) + "\n")
backend/internal/content/sets.go-186-	}
backend/internal/content/sets.go-187-	sum := sha256.Sum256(b.Bytes())
backend/internal/content/sets.go-188-	return hex.EncodeToString(sum[:])
backend/internal/content/sets.go-189-}
backend/internal/content/sets.go-190-
backend/internal/content/sets.go-191-// WarningsSet runs Warnings on every set (R12, D30): each set is compared
backend/internal/content/sets.go-192-// with the brief on its own. The Turkish set's warnings keep their ids; the
backend/internal/content/sets.go-193-// others carry their set in the id and in the field or channel param
backend/internal/content/sets.go-194-// ("en/sms_text", "en/sms"), so each is accepted on its own.
backend/internal/content/sets.go-195-func WarningsSet(brief string, cta *string, channels []string, s Set) []Warning {
backend/internal/content/sets.go-196-	out := []Warning{}
backend/internal/content/sets.go-197-	for _, key := range s.Keys() {
backend/internal/content/sets.go-198-		for _, w := range Warnings(brief, cta, channels, s[key]) {
backend/internal/content/sets.go-199-			if key != SetTR {
backend/internal/content/sets.go-200-				w = prefixWarning(key, w)
backend/internal/content/sets.go-201-			}
backend/internal/content/sets.go-202-			out = append(out, w)
backend/internal/content/sets.go-203-		}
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
77	}
78	
79	// key identifies the content of a snapshot apart from Seq and AsOf, which
80	// change on every poll.
81	func (s Snapshot) key() string {
82		s.Seq, s.AsOf = 0, time.Time{}
83		b, _ := json.Marshal(s)
84		return string(b)
85	}
86	
87	// Querier is satisfied by pgxpool.Pool and pgx.Tx.
88	type Querier interface {
89		Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
90	}
91	
92	// rateWindow is the window of the per-channel rates; requestLag ends the
93	// request window a second ago, because an attempt is recorded only once its
94	// answer is in (D24).
95	const (
96		rateWindow = 5
97		requestLag = 1
98	)
99	
100	// snapshotSQL is one statement, so every number comes from one MVCC snapshot
101	// and the counters always add up (R20c): the messages by channel, status and
102	// reason, and the attempts by channel.
103	const snapshotSQL = `SELECT c.status, c.version, c.status = 'sending' AND c.expanded_at IS NULL, clock.app_now(), g.kind, g.channel, g.status, g.reason, g.n, g.recent, g.throttled, g.variant
104	FROM campaigns c
105	LEFT JOIN LATERAL (
106	    SELECT 'm' AS kind, m.channel, m.status, m.reason, count(*) AS n,
107	           count(*) FILTER (WHERE m.sent_at > clock.app_now() - make_interval(secs => $2)) AS recent,
108	           0::bigint AS throttled, m.variant
109	    FROM messages m WHERE m.campaign_id = c.id GROUP BY m.channel, m.status, m.reason, m.variant
110	    UNION ALL
111	    SELECT 'a', a.channel, NULL, NULL, count(*),
112	           count(*) FILTER (WHERE a.started_at > clock.app_now() - make_interval(secs => $2 + $3)
113	                              AND a.started_at <= clock.app_now() - make_interval(secs => $3)),
114	           count(*) FILTER (WHERE a.http_status = 429), NULL
115	    FROM send_attempts a WHERE a.campaign_id = c.id GROUP BY a.channel
116	) g ON true
117	WHERE c.id = $1`
118	
119	// Read returns the current snapshot of a campaign (Seq 0).
120	func Read(ctx context.Context, q Querier, campaignID string) (Snapshot, error) {
121		rows, err := q.Query(ctx, snapshotSQL, campaignID, float64(rateWindow), float64(requestLag))
122		if err != nil {
123			return Snapshot{}, fmt.Errorf("read snapshot: %w", err)
124		}
125		defer rows.Close()
126		s := Snapshot{
127			CampaignID:     campaignID,
128			Channels:       map[string]Channel{},
129			FailureReasons: map[string]int{},
130			SkipReasons:    map[string]int{},
131		}
132		found := false
133		for rows.Next() {
134			var (
135				kind, channel, mstatus, reason, variant *string
136				n, recent, throttled                    *int
137			)
138			if err := rows.Scan(&s.Status, &s.Version, &s.Expanding, &s.AsOf, &kind, &channel, &mstatus, &reason, &n, &recent, &throttled, &variant); err != nil {
139				return Snapshot{}, fmt.Errorf("scan snapshot: %w", err)
140			}
141			found = true
142			if channel == nil {
143				continue
144			}
145			ch := s.Channels[*channel]
146			if *kind == "a" {
147				ch.Attempts += *n
148				ch.RequestsPerSecond += float64(*recent) / rateWindow
149				ch.Throttled += *throttled
150				s.Channels[*channel] = ch
151				continue
152			}
153			ch.add(*mstatus, *n)
154			ch.SentPerSecond += float64(*recent) / rateWindow
155			s.Channels[*channel] = ch
156			s.Totals.add(*mstatus, *n)
157			if variant != nil {
158				if s.Variants == nil {
159					s.Variants = map[string]Counters{}
160				}
161				v := s.Variants[*variant]
162				v.add(*mstatus, *n)
163				s.Variants[*variant] = v
164			}
165			if reason != nil {
166				switch *mstatus {
167				case "failed":
168					s.FailureReasons[*reason] += *n
169				case "skipped":
170					s.SkipReasons[*reason] += *n
171				}
172			}
173		}
174		if err := rows.Err(); err != nil {
175			return Snapshot{}, fmt.Errorf("read snapshot: %w", err)
176		}
177		if !found {
178			return Snapshot{}, apperr.New(apperr.NotFound, "campaign not found")
179		}
180		if s.Totals.Total > 0 {
181			done := s.Totals.Sent + s.Totals.Failed + s.Totals.Skipped
182			s.Progress = float64(done) / float64(s.Totals.Total)
183		}
184		// One set is the campaign's only text: no per-variant counters.
185		if len(s.Variants) < 2 {
186			s.Variants = nil
187		}
188		return s, nil
189	}
190	
191	// Hub runs one poller per watched campaign and fans its snapshots out to the
192	// subscribers (D7): N viewers cost one query per interval, not N.
193	type Hub struct {
194		db       Querier
195		interval time.Duration
196		log      *slog.Logger
197	
198		mu    sync.Mutex
199		feeds map[string]*feed
200	}
201	
202	type feed struct {
203		subs map[chan Snapshot]struct{}
204		last *Snapshot
205		key  string
206		seq  int64
207		stop context.CancelFunc
208	}
209	
210	// NewHub returns a hub polling every interval (500 ms in production).
211	func NewHub(db Querier, interval time.Duration, log *slog.Logger) *Hub {
212		return &Hub{db: db, interval: interval, log: log, feeds: map[string]*feed{}}
213	}
214	
215	// Subscribe returns a channel that receives the campaign's snapshots: the
216	// latest one at once (if known), then each change. A slow subscriber only
217	// ever misses intermediate snapshots, never the latest. Call cancel to stop.
218	func (h *Hub) Subscribe(campaignID string) (<-chan Snapshot, func()) {
219		ch := make(chan Snapshot, 1)
220		h.mu.Lock()
221		f, ok := h.feeds[campaignID]
222		if !ok {
223			ctx, stop := context.WithCancel(context.Background())
224			f = &feed{subs: map[chan Snapshot]struct{}{}, stop: stop}
225			h.feeds[campaignID] = f
226			go h.poll(ctx, campaignID, f)
227		}
228		f.subs[ch] = struct{}{}
229		if f.last != nil {
230			ch <- *f.last
231		}
232		h.mu.Unlock()
233	
234		return ch, func() {
235			h.mu.Lock()
236			defer h.mu.Unlock()
237			delete(f.subs, ch)
238			if len(f.subs) == 0 && h.feeds[campaignID] == f {
239				f.stop()
240				delete(h.feeds, campaignID)
241			}
242		}
243	}
244	
245	func (h *Hub) poll(ctx context.Context, campaignID string, f *feed) {
246		t := time.NewTicker(h.interval)
247		defer t.Stop()
248		for {
249			h.once(ctx, campaignID, f)
250			select {
251			case <-ctx.Done():
252				return
253			case <-t.C:
254			}
255		}
256	}
257	
258	func (h *Hub) once(ctx context.Context, campaignID string, f *feed) {
259		s, err := Read(ctx, h.db, campaignID)
260		if err != nil {
261			var ae *apperr.Error
262			if !errors.As(err, &ae) && ctx.Err() == nil {
263				h.log.Warn("snapshot poll failed", "campaign_id", campaignID, "error", err.Error())
264			}
265			return
266		}
267		h.mu.Lock()
268		defer h.mu.Unlock()
269		if k := s.key(); k != f.key {
270			f.seq++
271			s.Seq = f.seq
272			f.key = k
273			f.last = &s
274			for sub := range f.subs {
275				select { // keep only the latest snapshot in the buffer
276				case <-sub:
277				default:
278				}
279				sub <- s
280			}
281		}
282	}
283	
```

### Araç çağrısı: Grep

```
{
 "pattern": "ab_test|content_languages",
 "path": "~/Desktop/case_study_claude/backend/internal/api/campaigns.go",
 "output_mode": "content",
 "-C": 8
}
```

#### Araç sonucu

```
29-}
30-
31-func campaignProperties() map[string]any {
32-	return map[string]any{
33-		"brief":    map[string]any{"type": "string"},
34-		"channels": map[string]any{"type": "array", "minItems": 1, "maxItems": 2, "items": map[string]any{"type": "string", "enum": []any{"sms", "email"}}},
35-		"cta_url":  map[string]any{"type": []any{"string", "null"}},
36-		// D30: the languages the campaign writes for; Turkish is always one.
37:		"content_languages": map[string]any{"type": "array", "maxItems": 2, "items": map[string]any{"type": "string", "enum": []any{"tr", "en"}}},
38-		// D30, R53: a second text set per language, each language split in two.
39:		"ab_test": map[string]any{"type": "boolean"},
40-	}
41-}
42-
43-var (
44-	createSchema = mustSchema(map[string]any{
45-		"type": "object", "additionalProperties": false, "required": []any{"brief"},
46-		"properties": campaignProperties(),
47-	})
```

### Araç çağrısı: Grep

```
{
 "pattern": "variants",
 "path": "~/Desktop/case_study_claude/backend/internal/api",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/api/content.go:34:// others under "variants" (D30); the service refuses a set the campaign
backend/internal/api/content.go:38:	s["properties"].(map[string]any)["variants"] = map[string]any{
backend/internal/api/languages_test.go:78:	bad["variants"] = map[string]any{"en": enTexts(strings.Repeat("x", 5001))}
backend/internal/api/languages_test.go:85:	good["variants"] = map[string]any{"en": enTexts("Hi {{first_name}},\n\nYour cart is waiting.")}
backend/internal/api/languages_test.go:96:	only["variants"] = map[string]any{"en": enTexts("Hi")}
backend/internal/api/languages_test.go:107:	good["variants"] = map[string]any{"en": enTexts("Hi {{first_name}},\n\nYour cart is waiting.")}
backend/internal/api/languages_test.go:157:	en := cv["variants"].(map[string]any)["en"].(map[string]any)
backend/internal/api/languages_test.go:176:	if _, err := d.Admin.Exec(ctx, `INSERT INTO content_versions (id, campaign_id, seq, sms_text, email_subject, email_body, source, warnings, digest, variants)
backend/internal/api/languages_test.go:212:	b := cv["variants"].(map[string]any)["tr_b"].(map[string]any)
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/content.go",
 "offset": 28,
 "limit": 20
}
```

#### Araç sonucu

```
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
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/languages_test.go"
}
```

#### Araç sonucu

```
1	package api_test
2	
3	import (
4		"context"
5		"encoding/json"
6		"strconv"
7		"strings"
8		"testing"
9	
10		"scc/internal/testdb"
11	)
12	
13	// D30, R54: content per user language.
14	
15	const enSMS = "{{first_name}}, 30% off the items in your cart!"
16	
17	func trTexts() map[string]any {
18		return map[string]any{
19			"sms_text": readySMS, "email_subject": "{{first_name}}, sepetinde %30 indirim var",
20			"email_body": "Merhaba {{first_name}},\n\nSepetin seni bekliyor.",
21		}
22	}
23	
24	func enTexts(body string) map[string]any {
25		return map[string]any{"sms_text": enSMS, "email_subject": "{{first_name}}, 30% off your cart", "email_body": body}
26	}
27	
28	// english gives a new campaign the English language and the sample audience
29	// by hand: version 3.
30	func (s server) english() string {
31		s.t.Helper()
32		id := s.create(sampleBrief).body["id"].(string)
33		if r := s.do("PATCH", "/api/campaigns/"+id, `{"content_languages":["tr","en"]}`, map[string]string{"If-Match": `"1"`}); r.status != 200 {
34			s.t.Fatalf("languages: %d %s", r.status, r.raw)
35		}
36		if r := s.do("PUT", "/api/campaigns/"+id+"/segment", sampleRule, map[string]string{"If-Match": `"2"`}); r.status != 200 {
37			s.t.Fatalf("segment: %d %s", r.status, r.raw)
38		}
39		return id
40	}
41	
42	func (s server) putContent(id, ifMatch string, body map[string]any) response {
43		s.t.Helper()
44		raw, _ := json.Marshal(body)
45		return s.do("PUT", "/api/campaigns/"+id+"/content", string(raw), map[string]string{"If-Match": ifMatch})
46	}
47	
48	// The option is a list of languages; Turkish is always in it, an unknown
49	// language is refused.
50	func TestContentLanguagesOption(t *testing.T) {
51		s := start(t, testdb.Seeded(t))
52		id := s.create(sampleBrief).body["id"].(string)
53		r := s.do("PATCH", "/api/campaigns/"+id, `{"content_languages":["en"]}`, map[string]string{"If-Match": `"1"`})
54		if r.status != 200 || !strings.Contains(r.raw, `"content_languages":["tr","en"]`) {
55			t.Fatalf("patch: %d %s", r.status, r.raw)
56		}
57		expectCode(t, s.do("PATCH", "/api/campaigns/"+id, `{"content_languages":["tr","de"]}`, map[string]string{"If-Match": `"2"`}), 422, "VALIDATION_FAILED")
58		// A new campaign can ask for it at once.
59		c := s.do("POST", "/api/campaigns", `{"brief":"`+sampleBrief+`","channels":["sms"],"content_languages":["tr","en"]}`, nil)
60		if c.status != 201 || !strings.Contains(c.raw, `"content_languages":["tr","en"]`) {
61			t.Fatalf("create: %d %s", c.status, c.raw)
62		}
63	}
64	
65	// The English set is checked like the Turkish one, an issue names it, and
66	// approval waits for it.
67	func TestTheEnglishSetIsCheckedAndRequired(t *testing.T) {
68		s := start(t, testdb.Seeded(t))
69		id := s.english()
70		if r := s.putContent(id, `"3"`, trTexts()); r.status != 200 {
71			t.Fatalf("content: %d %s", r.status, r.raw)
72		}
73		g := s.do("GET", "/api/campaigns/"+id, "", nil)
74		if !strings.Contains(g.raw, `"code":"CONTENT_SETS_INCOMPLETE"`) || !strings.Contains(g.raw, `"missing":["en"]`) {
75			t.Fatalf("readiness: %s", g.raw)
76		}
77		bad := trTexts()
78		bad["variants"] = map[string]any{"en": enTexts(strings.Repeat("x", 5001))}
79		r := s.putContent(id, `"4"`, bad)
80		expectCode(t, r, 422, "CONTENT_INVALID")
81		if !strings.Contains(r.raw, `"path":"/en/email_body"`) {
82			t.Fatalf("path: %s", r.raw)
83		}
84		good := trTexts()
85		good["variants"] = map[string]any{"en": enTexts("Hi {{first_name}},\n\nYour cart is waiting.")}
86		r = s.putContent(id, `"4"`, good)
87		if r.status != 200 || strings.Contains(r.raw, "CONTENT_SETS_INCOMPLETE") || !strings.Contains(r.raw, `"en":{"sms_text":"{{first_name}}, 30% off`) {
88			t.Fatalf("content: %d %s", r.status, r.raw)
89		}
90		if r := s.approve(id, `"5"`, `{}`); r.status != 200 {
91			t.Fatalf("approve: %d %s", r.status, r.raw)
92		}
93		// A set the campaign does not use is refused.
94		other := s.ready(sampleBrief, readySMS)
95		only := trTexts()
96		only["variants"] = map[string]any{"en": enTexts("Hi")}
97		expectCode(t, s.putContent(other, `"3"`, only), 422, "VALIDATION_FAILED")
98	}
99	
100	// R10f, R54: the preview of an English recipient is the English set with
101	// the English fallbacks and system lines.
102	func TestPreviewInTheRecipientsLanguage(t *testing.T) {
103		d := testdb.Seeded(t)
104		s := start(t, d)
105		id := s.english()
106		good := trTexts()
107		good["variants"] = map[string]any{"en": enTexts("Hi {{first_name}},\n\nYour cart is waiting.")}
108		if r := s.putContent(id, `"3"`, good); r.status != 200 {
109			t.Fatalf("content: %d %s", r.status, r.raw)
110		}
111		var user int64
112		if err := d.Admin.QueryRow(context.Background(), `SELECT u.id FROM users u WHERE u.language = 'en' AND u.city_code = 'istanbul'
113			AND u.email_consent AND u.email IS NOT NULL
114			AND EXISTS (SELECT 1 FROM user_events e WHERE e.user_id = u.id AND e.type = 'cart_add' AND e.occurred_at >= clock.app_now() - interval '30 days')
115			AND NOT EXISTS (SELECT 1 FROM user_events e WHERE e.user_id = u.id AND e.type = 'purchase' AND e.occurred_at >= clock.app_now() - interval '30 days')
116			ORDER BY u.id LIMIT 1`).Scan(&user); err != nil {
117			t.Fatal(err)
118		}
119		// Review V1 #8: the worst case of the English set too.
120		wc := s.do("GET", "/api/campaigns/"+id+"/preview", "", nil)
121		cases, _ := wc.body["worst_cases"].(map[string]any)
122		en, _ := cases["en"].(map[string]any)
123		if en == nil || en["variant"] != "en" || !strings.Contains(en["email_body"].(string), "unsubscribe") {
124			t.Fatalf("worst cases: %s", wc.raw)
125		}
126		p := s.do("GET", "/api/campaigns/"+id+"/preview?user_id="+strconv.FormatInt(user, 10), "", nil)
127		rec, _ := p.body["recipient"].(map[string]any)
128		if p.status != 200 || rec == nil || rec["variant"] != "en" ||
129			!strings.Contains(rec["email_body"].(string), "unsubscribe") || !strings.Contains(rec["email_subject"].(string), "30% off") {
130			t.Fatalf("preview: %d %s", p.status, p.raw)
131		}
132	}
133	
134	// R7, R54: the model writes every set the campaign asks for, and the stream
135	// carries each set's fields.
136	func TestGenerateWritesTheEnglishSet(t *testing.T) {
137		s := start(t, testdb.Seeded(t))
138		id := s.english()
139		r, events := s.streamContent(id, `"3"`)
140		if r.status != 200 {
141			t.Fatalf("stream: %d %s", r.status, r.raw)
142		}
143		sawEN := false
144		var result map[string]any
145		for _, e := range events {
146			if e.name == "field_delta" && e.data["field"] == "en__sms_text" {
147				sawEN = true
148			}
149			if e.name == "result" {
150				result = e.data
151			}
152		}
153		if !sawEN {
154			t.Fatal("no English field streamed")
155		}
156		cv := result["content"].(map[string]any)
157		en := cv["variants"].(map[string]any)["en"].(map[string]any)
158		sms := en["sms_text"].(string)
159		if !strings.Contains(sms, "{{first_name}}") || strings.Contains(sms, "indirim") {
160			t.Fatalf("English SMS %q", sms)
161		}
162	}
163	
164	// Review V1 #7, #13: the database takes only the canonical language lists
165	// and only complete text sets.
166	func TestTheDatabaseRefusesBadLanguagesAndSets(t *testing.T) {
167		d := testdb.Seeded(t)
168		s := start(t, d)
169		id := s.english()
170		ctx := context.Background()
171		for _, langs := range []string{"{en,tr}", "{tr,tr}", "{en}"} {
172			if _, err := d.Admin.Exec(ctx, `UPDATE campaigns SET content_languages = $2::text[] WHERE id = $1`, id, langs); err == nil {
173				t.Errorf("languages %s accepted", langs)
174			}
175		}
176		if _, err := d.Admin.Exec(ctx, `INSERT INTO content_versions (id, campaign_id, seq, sms_text, email_subject, email_body, source, warnings, digest, variants)
177			VALUES (gen_random_uuid(), $1, 99, 'a', 'b', 'c', 'human', '[]', repeat('0', 64), '{"en":{"sms_text":"x"}}')`, id); err == nil {
178			t.Error("an incomplete set was accepted")
179		}
180	}
181	
182	// D30, R53: an A/B test asks for a second set per language; approval waits
183	// for it, the model writes it, and it differs from the first.
184	func TestABTestOption(t *testing.T) {
185		s := start(t, testdb.Seeded(t))
186		id := s.create(sampleBrief).body["id"].(string)
187		r := s.do("PATCH", "/api/campaigns/"+id, `{"ab_test":true}`, map[string]string{"If-Match": `"1"`})
188		if r.status != 200 || r.body["ab_test"] != true {
189			t.Fatalf("patch: %d %s", r.status, r.raw)
190		}
191		if r := s.do("PUT", "/api/campaigns/"+id+"/segment", sampleRule, map[string]string{"If-Match": `"2"`}); r.status != 200 {
192			t.Fatalf("segment: %d %s", r.status, r.raw)
193		}
194		if r := s.putContent(id, `"3"`, trTexts()); r.status != 200 || !strings.Contains(r.raw, `"missing":["tr_b"]`) {
195			t.Fatalf("content: %d %s", r.status, r.raw)
196		}
197		resp, events := s.streamContent(id, `"4"`)
198		if resp.status != 200 {
199			t.Fatalf("stream: %d %s", resp.status, resp.raw)
200		}
201		var result map[string]any
202		sawB := false
203		for _, e := range events {
204			if e.name == "field_delta" && e.data["field"] == "tr_b__sms_text" {
205				sawB = true
206			}
207			if e.name == "result" {
208				result = e.data
209			}
210		}
211		cv := result["content"].(map[string]any)
212		b := cv["variants"].(map[string]any)["tr_b"].(map[string]any)
213		a := cv["content"].(map[string]any)
214		if !sawB || b["sms_text"] == a["sms_text"] || !strings.Contains(b["sms_text"].(string), "%30") {
215			t.Fatalf("B %v, A %v", b, a)
216		}
217	}
218	
```

### Araç çağrısı: Grep

```
{
 "pattern": "ab|AB|bucket|variant",
 "path": "~/Desktop/case_study_claude/backend/internal/campaign/repo_test.go",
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
 "pattern": "content_languages|insert\\(",
 "path": "~/Desktop/case_study_claude/backend/internal/campaign/repo_test.go",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
24:		_, err := insert(ctx, tx, id, "İstanbul'daki kullanıcılar", []string{"sms"}, nil, nil, false)
59:		_, err := insert(ctx, tx, id, "İstanbul'daki kullanıcılar", []string{"sms"}, nil, nil, false)
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/worker/languages_test.go"
}
```

#### Araç sonucu

```
1	package worker_test
2	
3	import (
4		"context"
5		"encoding/json"
6		"strings"
7		"testing"
8		"time"
9	
10		"scc/internal/testdb"
11		"scc/internal/testkit"
12	)
13	
14	// D30, R54: an English-speaking recipient gets the English set, everyone
15	// else the Turkish one; the choice is recorded on the message and the
16	// rendered text, system lines included, is in that language.
17	func TestEnglishRecipientsGetTheEnglishSet(t *testing.T) {
18		d := testdb.Seeded(t)
19		s := testkit.StartFullStack(t, d, testkit.FullOptions{})
20		base := s.URL
21		var c struct {
22			ID string `json:"id"`
23		}
24		if st := testkit.Call(t, base, "POST", "/api/campaigns",
25			map[string]any{"brief": testkit.SampleBrief, "channels": []string{"sms", "email"}, "content_languages": []string{"tr", "en"}}, 0, &c); st != 201 {
26			t.Fatalf("create: %d", st)
27		}
28		if st := testkit.Call(t, base, "PUT", "/api/campaigns/"+c.ID+"/segment", json.RawMessage(testkit.SampleRule), 1, nil); st != 200 {
29			t.Fatalf("segment: %d", st)
30		}
31		texts := map[string]any{}
32		for k, v := range testkit.SampleContent {
33			texts[k] = v
34		}
35		texts["variants"] = map[string]any{"en": map[string]string{
36			"sms_text":      "{{first_name}}, 30% off the items in your cart!",
37			"email_subject": "{{first_name}}, 30% off your cart",
38			"email_body":    "Hi {{first_name}},\n\nYour cart is waiting for you.",
39		}}
40		if st := testkit.Call(t, base, "PUT", "/api/campaigns/"+c.ID+"/content", texts, 2, nil); st != 200 {
41			t.Fatalf("content: %d", st)
42		}
43		if st := testkit.Call(t, base, "POST", "/api/campaigns/"+c.ID+"/approve", map[string]any{}, 3, nil); st != 200 {
44			t.Fatalf("approve: %d", st)
45		}
46		if st := testkit.Call(t, base, "POST", "/api/campaigns/"+c.ID+"/send", map[string]any{}, 3, nil); st != 202 {
47			t.Fatalf("send: %d", st)
48		}
49		if st := waitDone(t, d, c.ID, 60*time.Second); st != "completed" {
50			t.Fatalf("status %s", st)
51		}
52		ctx := context.Background()
53		var mismatched, english, englishBodies int
54		if err := d.Admin.QueryRow(ctx, `SELECT
55			count(*) FILTER (WHERE m.variant <> CASE WHEN u.language = 'en' THEN 'en' ELSE 'tr' END),
56			count(*) FILTER (WHERE m.variant = 'en'),
57			count(*) FILTER (WHERE m.variant = 'en' AND m.channel = 'email' AND m.rendered->>'body' LIKE '%unsubscribe%' AND m.rendered->>'body' NOT LIKE '%aboneliğinizden%')
58			FROM messages m JOIN users u ON u.id = m.user_id WHERE m.campaign_id = $1`, c.ID).Scan(&mismatched, &english, &englishBodies); err != nil {
59			t.Fatal(err)
60		}
61		if mismatched != 0 || english == 0 || englishBodies == 0 {
62			t.Fatalf("mismatched %d, english %d, english e-mails %d", mismatched, english, englishBodies)
63		}
64		// Review V1 #3: the English messages carry the English texts, not only
65		// the English system lines.
66		var badEN int
67		if err := d.Admin.QueryRow(ctx, `SELECT count(*) FROM messages m WHERE m.campaign_id = $1 AND m.variant = 'en' AND NOT (
68			(m.channel = 'sms' AND m.rendered->>'text' LIKE '%30% off the items in your cart!%')
69			OR (m.channel = 'email' AND m.rendered->>'subject' LIKE '%30% off your cart%' AND m.rendered->>'body' LIKE 'Hi %Your cart is waiting for you.%'))`,
70			c.ID).Scan(&badEN); err != nil {
71			t.Fatal(err)
72		}
73		if badEN != 0 {
74			t.Fatalf("%d English messages without the English text", badEN)
75		}
76		var turkishSMS string
77		if err := d.Admin.QueryRow(ctx, `SELECT m.rendered->>'text' FROM messages m WHERE m.campaign_id = $1 AND m.channel = 'sms' AND m.variant = 'tr' LIMIT 1`, c.ID).Scan(&turkishSMS); err != nil {
78			t.Fatal(err)
79		}
80		if !strings.Contains(turkishSMS, "%30") {
81			t.Fatalf("Turkish SMS %q", turkishSMS)
82		}
83		for _, cc := range check(t, d, c.ID) {
84			if cc.Sent != cc.Total || cc.Total == 0 {
85				t.Fatalf("send-check %+v", cc)
86			}
87		}
88	}
89	
90	// D30, R53: with an A/B test in both languages each recipient gets the set
91	// of their language and bucket, the same one on both channels; both arms
92	// get messages, and the live status counts each arm as the database does.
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
158		if counts["tr"] == 0 || counts["tr_b"] == 0 || counts["en"]+counts["en_b"] == 0 {
159			t.Fatalf("arms %v", counts)
160		}
161		var stats struct {
162			Variants map[string]struct {
163				Sent int `json:"sent"`
164			} `json:"variants"`
165		}
166		if st := testkit.Call(t, base, "GET", "/api/campaigns/"+c.ID+"/stats", nil, 0, &stats); st != 200 {
167			t.Fatalf("stats: %d", st)
168		}
169		for v, n := range counts {
170			if stats.Variants[v].Sent != n {
171				t.Fatalf("stats %v, database %v", stats.Variants, counts)
172			}
173		}
174		// The B texts went to the B arm.
175		var bad int
176		if err := d.Admin.QueryRow(ctx, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND channel = 'sms' AND
177			((variant LIKE '%_b' AND rendered->>'text' NOT LIKE '%: B%') OR (variant IN ('tr', 'en') AND rendered->>'text' LIKE '%: B%'))`, c.ID).Scan(&bad); err != nil {
178			t.Fatal(err)
179		}
180		if bad != 0 {
181			t.Fatalf("%d SMS with the other arm's text", bad)
182		}
183	}
184	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/ABToggle.vue"
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	// A/B test (D30, R53): a second text set per language; each language's
3	// recipients are split in two, each person always in the same arm.
4	withDefaults(defineProps<{ disabled?: boolean }>(), { disabled: false })
5	const ab = defineModel<boolean>({ required: true })
6	</script>
7	
8	<template>
9	  <label
10	    class="opt"
11	    :class="{ on: ab, off: disabled }"
12	  >
13	    <input
14	      type="checkbox"
15	      :checked="ab"
16	      :disabled="disabled"
17	      data-test="ab-test"
18	      @change="ab = ($event.target as HTMLInputElement).checked"
19	    >
20	    <span>
21	      <strong>A/B testi: her dilde iki metin</strong>
22	      <small>Model aynı teklifi iki farklı biçimde yazar; kitle ikiye bölünür ve dashboard iki kolu ayrı sayar.</small>
23	    </span>
24	  </label>
25	</template>
26	
27	<style scoped>
28	.opt {
29	  display: flex;
30	  gap: 0.6rem;
31	  align-items: flex-start;
32	  padding: 0.55rem 0.8rem;
33	  border: 1px solid var(--line-strong);
34	  border-radius: 8px;
35	  cursor: pointer;
36	  max-width: 34rem;
37	}
38	.opt.on {
39	  border-color: var(--accent);
40	  background: var(--accent-soft);
41	}
42	.opt.off {
43	  cursor: default;
44	  opacity: 0.7;
45	}
46	.opt input {
47	  margin-top: 0.2rem;
48	}
49	.opt span {
50	  display: grid;
51	  gap: 0.1rem;
52	}
53	.opt strong {
54	  font-size: 0.9rem;
55	  font-weight: 600;
56	}
57	.opt small {
58	  color: var(--muted);
59	  font-size: 0.8rem;
60	}
61	</style>
62	
```

### Araç çağrısı: Grep

```
{
 "pattern": "ABToggle|ab_test|abTest|setAB|LanguageToggle",
 "path": "~/Desktop/case_study_claude/web/src",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
web/src/__tests__/languages.spec.ts:221:    const sent = stub([{ ...base, ab_test: false }], (method) =>
web/src/__tests__/languages.spec.ts:222:      method === 'PATCH' ? new Response(JSON.stringify({ ...base, version: 4, ab_test: true }), { status: 200, headers: { ETag: '"4"' } }) : null,
web/src/__tests__/languages.spec.ts:227:    expect(sent.find((s) => s.method === 'PATCH')?.body).toEqual({ ab_test: true })
web/src/__tests__/languages.spec.ts:233:    stub([{ ...base, ab_test: true, content: contentVersion({ tr_b: b, en, en_b: enB }) }])
web/src/api/types.ts:160:  ab_test?: boolean
web/src/components/CampaignSummary.vue:37:    const keys = setKeys(c.content_languages, c.ab_test)
web/src/components/ContentPanel.vue:34:const keys = computed(() => setKeys(store.detail?.content_languages, store.detail?.ab_test))
web/src/components/SendDialog.vue:90:        v-if="store.detail?.ab_test"
web/src/stores/campaign.ts:39:  ab_test?: boolean
web/src/views/CampaignView.vue:12:import ABToggle from '../components/ABToggle.vue'
web/src/views/CampaignView.vue:13:import LanguageToggle from '../components/LanguageToggle.vue'
web/src/views/CampaignView.vue:50:      ab.value = d.ab_test === true
web/src/views/CampaignView.vue:113:  if (!(await save({ ab_test: next })) && store.detail) ab.value = store.detail.ab_test === true
web/src/views/CampaignView.vue:285:              <LanguageToggle
web/src/views/CampaignView.vue:290:              <ABToggle
web/src/views/NewCampaignView.vue:9:import ABToggle from '../components/ABToggle.vue'
web/src/views/NewCampaignView.vue:10:import LanguageToggle from '../components/LanguageToggle.vue'
web/src/views/NewCampaignView.vue:65:    if (ab.value) body.ab_test = true
web/src/views/NewCampaignView.vue:127:      <LanguageToggle
web/src/views/NewCampaignView.vue:131:      <ABToggle
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/views/CampaignView.vue",
 "limit": 320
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
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/views/NewCampaignView.vue",
 "limit": 150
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
111	        <button
112	          v-for="e in examples"
113	          :key="e.label"
114	          type="button"
115	          class="example"
116	          :disabled="sending"
117	          data-test="example-brief"
118	          @click="brief = e.text"
119	        >
120	          {{ e.label }}
121	        </button>
122	      </div>
123	      <ChannelToggles
124	        v-model="channels"
125	        :disabled="sending"
126	      />
127	      <LanguageToggle
128	        v-model="languages"
129	        :disabled="sending"
130	      />
131	      <ABToggle
132	        v-model="ab"
133	        :disabled="sending"
134	      />
135	      <label class="cta">
136	        <span>Kampanya bağlantısı <span class="muted">isteğe bağlı, yalnızca e-postada</span></span>
137	        <input
138	          v-model="ctaURL"
139	          type="url"
140	          placeholder="https://"
141	          :disabled="sending"
142	        >
143	      </label>
144	      <ErrorBanner
145	        :error="error"
146	        :retry="error !== null && retryable.has(error.code)"
147	        @retry="submit"
148	      />
149	      <div class="submit">
150	        <button
```

### Araç çağrısı: Grep

```
{
 "pattern": "setKeys|setLabel|_b",
 "path": "~/Desktop/case_study_claude/web/src",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
web/src/__tests__/content-stream.spec.ts:216:    const saved = { ...detail, version: 3, content: savedContent({ sms_text: 'Kaydedildi', email_subject: 'Konu', email_body: 'Gövde' }) }
web/src/__tests__/content-stream.spec.ts:236:    stubSeq([{ ...detail, version: 3, content: savedContent({ sms_text: 'abc', email_subject: 'Konu', email_body: '{{last_name}}' }) }], [])
web/src/__tests__/content-stream.spec.ts:238:    expect(w.find('[data-test="count-email_body"]').text()).toBe('13 / 5000')
web/src/__tests__/content-stream.spec.ts:243:    stubSeq([{ ...detail, version: 3, content: savedContent({ sms_text: 'abc', email_subject: 'Konu', email_body: 'Gövde' }) }], [])
web/src/__tests__/content-stream.spec.ts:252:    stubSeq([{ ...detail, version: 3, content_env: withFooter, content: savedContent({ sms_text: 'a'.repeat(150), email_subject: 'Konu', email_body: 'Gövde' }) }], [])
web/src/__tests__/content-stream.spec.ts:261:    const rendered = { sms: `${evil}, sepetin seni bekliyor`, sms_length: 60, email_subject: `${evil}, %30`, email_body: `Merhaba ${evil}`, subject_length: 40, body_length: 40 }
web/src/__tests__/content-stream.spec.ts:263:    stubSeq([{ ...detail, version: 3, content: savedContent({ sms_text: 'abc', email_subject: 'Konu', email_body: 'Gövde' }) }], [], preview)
web/src/__tests__/content-stream.spec.ts:344:    s.send('result', { ...detail, version: 3, content: savedContent({ sms_text: '{{first_name}}, sepetin seni bekliyor!', email_subject: 'Konu', email_body: 'Gövde' }) })
web/src/__tests__/content-stream.spec.ts:352:    stub([{ ...detail, version: 3, content: savedContent({ sms_text: 'Şimdi alışverişe başla', email_subject: 'Konu', email_body: 'Gövde' }) }])
web/src/__tests__/content-stream.spec.ts:363:    stub([{ ...detail, version: 3, content: savedContent({ sms_text: '{{first_name}}, sepetin bekliyor', email_subject: 'Konu', email_body: 'Gövde' }) }])
web/src/__tests__/content-stream.spec.ts:383:    stub([{ ...detail, version: 3, content: savedContent({ sms_text: 'Merhaba !', email_subject: 'Konu', email_body: 'Gövde' }) }])
web/src/__tests__/content-stream.spec.ts:446:      email_body: 'Merhaba {{first_name}},\n\nSepetin seni bekliyor.',
web/src/__tests__/content-stream.spec.ts:468:    await w.find('[data-test="edit-email_body"]').setValue(texts.email_body)
web/src/__tests__/content-stream.spec.ts:486:    s.send('field_delta', { n: 1, field: 'email_body', text: evil })
web/src/__tests__/content-stream.spec.ts:489:    expect(w.find('[data-test="draft-email_body"]').text()).toBe(evil)
web/src/__tests__/content-stream.spec.ts:490:    s.send('result', { ...detail, version: 3, content: savedContent({ sms_text: evil, email_subject: 'Konu', email_body: evil }) })
web/src/__tests__/content-stream.spec.ts:502:      { id: 'c', code: 'URL_NOT_IN_BRIEF', params: { field: 'email_body', value: 'kampanya.example.com/sepet' } },
web/src/__tests__/content-stream.spec.ts:504:    stub([{ ...detail, version: 3, content: savedContent({ sms_text: '%50 indirim', email_subject: 'Konu', email_body: 'Gövde' }, warnings) }])
web/src/__tests__/content-stream.spec.ts:514:    stub([{ ...detail, version: 3, content: savedContent({ sms_text: '{{first_name}} abc', email_subject: 'Konu', email_body: 'Gövde' }) }])
web/src/__tests__/helpers.ts:25:  limits: { brief_min: 10, brief_max: 2000, sms: 160, email_subject: 80, email_body: 5000 },
web/src/__tests__/languages.spec.ts:30:const tr = { sms_text: '{{first_name}}, sepetinde %30 indirim!', email_subject: 'Sepetinde %30 indirim', email_body: 'Merhaba {{first_name}},' }
web/src/__tests__/languages.spec.ts:31:const en = { sms_text: '{{first_name}}, 30% off your cart!', email_subject: '30% off your cart', email_body: 'Hi {{first_name}},' }
web/src/__tests__/languages.spec.ts:34:  variables_by_language: {
web/src/__tests__/languages.spec.ts:166:          worst_case: { variant: 'tr', sms: 'x', sms_length: 1, email_subject: 's', email_body: 'b', subject_length: 1, body_length: 1 },
web/src/__tests__/languages.spec.ts:167:          recipient: { user_id: 7, variant: 'en', sms: 'Ada, 30% off', sms_length: 12, email_subject: '30% off', email_body: 'Hi Ada', subject_length: 7, body_length: 6 },
web/src/__tests__/languages.spec.ts:214:    expect(fieldMessageAt('/en/email_body', 'BODY_TOO_LONG', { length: 5001, limit: 5000 })).toMatch(/^İngilizce: /)
web/src/__tests__/languages.spec.ts:215:    expect(fieldMessageAt('/email_body', 'BODY_TOO_LONG', { length: 5001, limit: 5000 })).not.toMatch(/^İngilizce/)
web/src/__tests__/languages.spec.ts:233:    stub([{ ...base, ab_test: true, content: contentVersion({ tr_b: b, en, en_b: enB }) }])
web/src/__tests__/languages.spec.ts:236:    await w.find('[data-test="set-tab-en_b"]').trigger('click')
web/src/__tests__/languages.spec.ts:238:    await w.find('[data-test="set-tab-tr_b"]').trigger('click')
web/src/__tests__/redesign.spec.ts:50:  content: { sms_text: '{{first_name}}, sepetin seni bekliyor!', email_subject: 'Sepetinde %30 indirim', email_body: 'Merhaba {{first_name}},' },
web/src/__tests__/redesign.spec.ts:117:    const w = await page({ ...base, status: 'sending', content, readiness: null, send_started_at: '2026-12-02T07:00:00Z', approval: { approved_at: '2026-12-02T06:50:00Z', approved_by: 'demo-operator', channels: ['sms', 'email'], sms_footer: '', accepted_warnings: [], note: null } })
web/src/__tests__/redesign.spec.ts:241:  const approval = { approved_at: '2026-12-02T06:50:00Z', approved_by: 'demo-operator', channels: ['sms', 'email'], sms_footer: '', accepted_warnings: [], note: null }
web/src/__tests__/schedule.spec.ts:57:  id: 'c1', seq: 1, source: 'human', content: { sms_text: 'Merhaba {{first_name}}', email_subject: 'Konu', email_body: 'Gövde' },
web/src/__tests__/schedule.spec.ts:60:const approval = { approved_at: '2026-12-02T06:30:00Z', approved_by: 'demo-operator', channels: ['sms', 'email'], sms_footer: '', accepted_warnings: [], note: null }
web/src/__tests__/send-flow.spec.ts:47:    content: { sms_text: '{{first_name}}, %10 indirim!', email_subject: 'Yeni sezon', email_body: 'Merhaba {{first_name}},' },
web/src/__tests__/send-flow.spec.ts:67:    approved_at: '2026-11-30T10:00:00Z', approved_by: 'demo-operator', channels: ['sms', 'email'], sms_footer: '',
web/src/__tests__/send-flow.spec.ts:347:    FakeSource.all.at(-1)?.emit(snapshot({ variants: { tr: c(40), tr_b: c(38) } } as Partial<Snapshot>))
web/src/__tests__/ui-gaps.spec.ts:172:  content: { sms_text: 'Merhaba {{first_name}}', email_subject: 'Konu', email_body: 'Gövde' },
web/src/__tests__/ui-gaps.spec.ts:339:    const approval = { approved_at: '2026-11-30T10:00:00Z', approved_by: 'demo-operator', accepted_warnings: [], note: '' }
web/src/api/types.ts:81:  email_body: string
web/src/api/types.ts:92:/** A text set key (D30): "tr", "en"; later "tr_b", "en_b" (A/B). */
web/src/api/types.ts:116:  variables_by_language?: Record<string, { name: string; fallback: string }[]>
web/src/api/types.ts:138:  approved_by: string
web/src/api/types.ts:229:  email_body: string
web/src/api/types.ts:263:  limits: { brief_min: number; brief_max: number; sms: number; email_subject: number; email_body: number }
web/src/components/ApprovalPanel.vue:157:        Onaylandı: {{ istanbulTime(d.approval.approved_at) }} (İstanbul saati) · {{ d.approval.approved_by }}
web/src/components/CampaignSummary.vue:5:import { channelLabels, istanbulShortTime, istanbulTime, setKeys, setLabel } from '../i18n/tr'
web/src/components/CampaignSummary.vue:37:    const keys = setKeys(c.content_languages, c.ab_test)
web/src/components/CampaignSummary.vue:38:    list.push({ text: `Eksik metin: ${missing.map((k) => setLabel(k, keys)).join(', ')}`, state: 'warn' })
web/src/components/ContentEditor.vue:6:import { setLabel } from '../i18n/tr'
web/src/components/ContentEditor.vue:25:const empty = (): ContentTexts => ({ sms_text: '', email_subject: '', email_body: '' })
web/src/components/ContentEditor.vue:34:const langOf = (k: string) => k.replace(/_b$/, '')
web/src/components/ContentEditor.vue:35:const varsOf = (k: string) => props.env?.variables_by_language?.[langOf(k)] ?? props.env?.variables ?? []
web/src/components/ContentEditor.vue:46:    body: fieldLength('email_body', t.email_body, props.env?.bounds.email ?? {}, '', v),
web/src/components/ContentEditor.vue:56:  return a.sms_text !== b.sms_text || a.email_subject !== b.email_subject || a.email_body !== b.email_body
web/src/components/ContentEditor.vue:73:    return t.sms_text === '' && t.email_subject === '' && t.email_body === ''
web/src/components/ContentEditor.vue:77:  let s = setLabel(k, props.keys)
web/src/components/ContentEditor.vue:242:            data-test="remaining-email_body"
web/src/components/ContentEditor.vue:247:            data-test="count-email_body"
web/src/components/ContentEditor.vue:251:          :ref="bind('email_body')"
web/src/components/ContentEditor.vue:252:          v-model="draft.email_body"
web/src/components/ContentEditor.vue:255:          data-test="edit-email_body"
web/src/components/ContentEditor.vue:256:          @focus="focused('email_body')"
web/src/components/ContentPanel.vue:5:import { discardText, setKeys, setLabel } from '../i18n/tr'
web/src/components/ContentPanel.vue:31:  { key: 'email_body', label: 'E-posta gövdesi' },
web/src/components/ContentPanel.vue:34:const keys = computed(() => setKeys(store.detail?.content_languages, store.detail?.ab_test))
web/src/components/ContentPanel.vue:43:const shownDraft = computed(() => (shownSet.value === 'tr' ? run.value.draft : run.value.drafts[shownSet.value]) ?? { sms_text: '', email_subject: '', email_body: '' })
web/src/components/ContentPanel.vue:168:          {{ setLabel(k, keys) }}
web/src/components/LiveDraft.vue:84:        <span :data-test="hook('email_body')"><span
web/src/components/LiveDraft.vue:85:          v-for="(p, i) in parts(draft.email_body)"
web/src/components/RecipientPreview.vue:6:import { languageLabels, setLabels } from '../i18n/tr'
web/src/components/RecipientPreview.vue:29:const langLabel = (v: string) => languageLabels[v.replace(/_b$/, '')] ?? v
web/src/components/RecipientPreview.vue:74:          {{ setLabels[k] ?? k }}
web/src/components/RecipientPreview.vue:103:          Bu alıcı {{ setLabels[shown.variant] ?? shown.variant }} metni alır (dili {{ langLabel(shown.variant) }}).
web/src/components/RecipientPreview.vue:106:          {{ setLabels[shown.variant] ?? shown.variant }} metnin en kötü durumu.
web/src/components/RecipientPreview.vue:124:        v-if="shown.email_body"
web/src/components/RecipientPreview.vue:128:        {{ shown.email_body }}
web/src/components/SendDashboard.vue:6:import { channelLabels, excludedLabels, failureLabels, istanbulClockTime, setLabel, statusLabels } from '../i18n/tr'
web/src/components/SendDashboard.vue:89:  const keys = ['tr', 'tr_b', 'en', 'en_b'].filter((k) => v[k])
web/src/components/SendDashboard.vue:93:    return { key: k, label: setLabel(k, keys), c, share: total ? Math.round((c.total / total) * 100) : 0 }
web/src/i18n/errors.ts:101:const setNames: Record<string, string> = { en: 'İngilizce', tr_b: 'Türkçe B', en_b: 'İngilizce B' }
web/src/i18n/errors.ts:103:/** A field error with its text set named (D30): "/en/email_body" is the
web/src/i18n/errors.ts:106:  const set = /^\/(en|tr_b|en_b)\//.exec(path ?? '')?.[1]
web/src/i18n/tr.ts:136:export const fieldLabels: Record<string, string> = { sms_text: 'SMS', email_subject: 'Konu', email_body: 'Gövde' }
web/src/i18n/tr.ts:139:export const setLabels: Record<string, string> = { tr: 'Türkçe', en: 'İngilizce', tr_b: 'Türkçe B', en_b: 'İngilizce B' }
web/src/i18n/tr.ts:142:export function setKeys(languages: string[] | undefined, ab = false): string[] {
web/src/i18n/tr.ts:144:  return ['tr', 'tr_b', 'en', 'en_b'].filter((k) => {
web/src/i18n/tr.ts:145:    const lang = k.replace(/_b$/, '')
web/src/i18n/tr.ts:146:    return (lang === 'tr' || langs.includes(lang)) && (ab || !k.endsWith('_b'))
web/src/i18n/tr.ts:152:export function setLabel(k: string, keys: string[]): string {
web/src/i18n/tr.ts:153:  if (!k.endsWith('_b') && keys.includes(`${k}_b`)) return `${setLabels[k] ?? k} A`
web/src/i18n/tr.ts:154:  return setLabels[k] ?? k
web/src/i18n/tr.ts:162:  return set ? `${setLabels[set] ?? set} ${label}` : label
web/src/shared/text-vectors.json:23:    { "name": "cuts_on_rune_boundary", "input": "şğıİç", "max": 3, "output": "şğı" },
web/src/shared/text-vectors.json:57:    { "name": "no_break_and_ideographic_space", "input": "\u00a0abc\u3000", "output": "abc" },
web/src/shared/text-vectors.json:71:    { "name": "first_name_takes_its_bound", "template": "{{first_name}}, sepet", "bounds": { "first_name": 40 }, "footer": "", "length": 47 },
web/src/shared/text-vectors.json:72:    { "name": "fallback_longer_than_bound", "template": "{{first_name}}", "bounds": { "first_name": 5 }, "footer": "", "length": 18 },
web/src/shared/text-vectors.json:73:    { "name": "spaces_inside_braces", "template": "{{ first_name }}!", "bounds": { "first_name": 30 }, "footer": "", "length": 31 },
web/src/shared/text-vectors.json:87:    { "name": "body_at_least_as_written", "field": "email_body", "text": "{{last_name}}", "bounds": { "last_name": 9 }, "footer": "", "length": 13 },
web/src/shared/text-vectors.json:88:    { "name": "body_written_form_is_canonical", "field": "email_body", "text": "{{ last_name }}", "bounds": { "last_name": 9 }, "footer": "", "length": 13 },
web/src/shared/text-vectors.json:89:    { "name": "body_bound_longer_than_written", "field": "email_body", "text": "{{first_name}}", "bounds": { "first_name": 40 }, "footer": "", "length": 40 },
web/src/shared/text-vectors.json:90:    { "name": "next_line_inside_braces_is_space", "field": "sms_text", "text": "{{\u0085first_name}}", "bounds": { "first_name": 20 }, "footer": "", "length": 20 },
web/src/shared/text-vectors.json:91:    { "name": "byte_order_mark_inside_braces_is_not_space", "field": "sms_text", "text": "{{\ufefffirst_name}}", "bounds": { "first_name": 20 }, "footer": "", "length": 15 }
web/src/stores/campaign.ts:32:export const emptyTexts = (): ContentTexts => ({ sms_text: '', email_subject: '', email_body: '' })
web/src/text/count.ts:132:  return field === 'email_body' ? Math.max(worst, countRunes(t)) : worst
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/i18n/tr.ts",
 "offset": 130,
 "limit": 40
}
```

#### Araç sonucu

```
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
90	  const total = keys.reduce((n, k) => n + (v[k]?.total ?? 0), 0)
91	  return keys.map((k) => {
92	    const c = v[k]!
93	    return { key: k, label: setLabel(k, keys), c, share: total ? Math.round((c.total / total) * 100) : 0 }
94	  })
95	})
96	const share = (n: number) => `${snap.value?.totals.total ? (n / snap.value.totals.total) * 100 : 0}%`
97	
98	// D28: a scheduled send shows when it was planned and when it started; a
99	// start later than planned (the system was down) says by how much.
100	const planned = computed(() => {
101	  const plan = store.detail?.schedule
102	  const started = store.detail?.send_started_at
103	  if (!plan || !started) return null
104	  const late = Math.round((new Date(started).getTime() - new Date(plan.send_at).getTime()) / 60_000)
105	  return { at: istanbulClockTime(plan.send_at), started: istanbulClockTime(started), late }
106	})
107	const limit = computed(() => meta.meta?.send_rate_per_second ?? 90)
108	const finished = computed(() => snap.value?.status === 'completed' || snap.value?.status === 'completed_with_failures')
109	const throttled = computed(() => Object.values(snap.value?.channels ?? {}).reduce((n, c) => n + (c?.throttled ?? 0), 0))
110	const percent = computed(() => Math.floor((snap.value?.progress ?? 0) * 100))
111	
112	function label(name: string): string {
113	  return name === 'total' ? 'Toplam' : (channelLabels[name] ?? name)
114	}
115	
116	function rate(n: number): string {
117	  return n.toFixed(1)
118	}
119	</script>
120	
121	<template>
122	  <section
123	    class="dash"
124	    data-test="dashboard"
125	  >
126	    <div class="card hero">
127	      <div class="top">
128	        <div>
129	          <div class="eyebrow">
130	            Gönderildi
131	          </div>
132	          <div
133	            class="big num"
134	            data-test="sent-total"
135	          >
136	            {{ fmt.format(snap?.totals.sent ?? 0) }}
137	            <small>/ {{ fmt.format(snap?.totals.total ?? 0) }} mesaj</small>
138	          </div>
139	        </div>
140	        <div v-if="snap && !snap.expanding">
141	          <div class="eyebrow">
142	            İlerleme
143	          </div>
144	          <div class="mid num">
145	            %{{ percent }}
146	          </div>
147	        </div>
148	        <span class="spacer" />
149	        <span
150	          v-if="finished && snap"
151	          class="conn finished"
152	          :class="snap.status"
153	          data-test="finished"
154	        >{{ statusLabels[snap.status] }}</span>
155	        <span
156	          v-else
157	          class="conn"
158	          :class="state"
159	          data-test="connection"
160	        >
161	          {{ state === 'live' ? 'Canlı' : state === 'reconnecting' ? 'Bağlantı koptu, yeniden bağlanıyor…' : 'Bağlanıyor…' }}
162	        </span>
163	      </div>
164	      <p
165	        v-if="planned"
166	        class="muted"
167	        data-test="schedule-delay"
168	      >
169	        Planlanan: {{ planned.at }} (İstanbul saati) · başladı: {{ planned.started }}
170	        <template v-if="planned.late >= 1">
171	          · {{ planned.late }} dk gecikme (sistem o sırada çalışmıyordu)
172	        </template>
173	      </p>
174	      <p
175	        v-if="snap?.expanding"
176	        class="muted"
177	        data-test="expanding"
178	      >
179	        Mesajlar kuyruğa alınıyor…
180	      </p>
181	      <template v-if="snap && !snap.expanding">
182	        <div
183	          class="stack"
184	          aria-hidden="true"
185	        >
186	          <span
187	            class="sent"
188	            :style="{ width: share(snap.totals.sent) }"
189	          />
190	          <span
191	            class="skipped"
192	            :style="{ width: share(snap.totals.skipped) }"
193	          />
194	          <span
195	            class="retry"
196	            :style="{ width: share(snap.totals.retry) }"
197	          />
198	          <span
199	            class="failed"
200	            :style="{ width: share(snap.totals.failed) }"
201	          />
202	        </div>
203	        <progress
204	          class="sr"
205	          aria-label="Gönderim ilerlemesi"
206	          :value="snap.progress"
207	          max="1"
208	          data-test="progress"
209	        />
210	        <div class="legend">
211	          <span><i class="sent" />Gönderildi</span>
212	          <span><i class="skipped" />Atlandı</span>
213	          <span><i class="retry" />Tekrar denenecek</span>
214	          <span><i class="failed" />Başarısız</span>
215	          <span><i />Sırada</span>
216	        </div>
217	      </template>
218	    </div>
219	
220	    <div
221	      v-if="snap && !snap.expanding"
222	      class="chans"
223	    >
224	      <section
225	        v-for="k in cards"
226	        :key="k.ch"
227	        class="card chan"
228	        :data-test="`channel-card-${k.ch}`"
229	      >
230	        <header>
231	          <span
232	            class="dot"
233	            :class="k.ch"
234	          />
235	          <h3>{{ channelLabels[k.ch] }}</h3>
236	          <span class="spacer" />
237	          <span class="muted num">%{{ k.percent }}</span>
238	        </header>
239	        <div class="tiles num">
240	          <div class="tile">
241	            <small>Gönderildi</small><strong>{{ fmt.format(k.c.sent) }}</strong>
242	          </div>
243	          <div class="tile">
244	            <small>Sırada</small><strong>{{ fmt.format(k.c.pending + k.c.in_flight) }}</strong>
245	          </div>
246	          <div class="tile warn">
247	            <small>Tekrar denenecek</small><strong>{{ fmt.format(k.c.retry) }}</strong>
248	          </div>
249	          <div class="tile bad">
250	            <small>Başarısız</small><strong>{{ fmt.format(k.c.failed) }}</strong>
251	          </div>
252	          <div
253	            class="tile"
254	            title="İzni gönderim sırasında kalkan ya da adresi geçersiz çıkan kişiler"
255	          >
256	            <small>Atlandı</small><strong data-test="card-skipped">{{ fmt.format(k.c.skipped) }}</strong>
257	          </div>
258	        </div>
259	        <svg
260	          class="spark"
261	          :viewBox="`0 0 ${chart.w} ${chart.h}`"
262	          preserveAspectRatio="none"
263	          role="img"
264	          :aria-label="`${channelLabels[k.ch]}: saniyelik istek, sınır ${limit}`"
265	        >
266	          <line
267	            x1="0"
268	            :x2="chart.w"
269	            :y1="y(limit)"
270	            :y2="y(limit)"
271	            class="limit"
272	            data-test="rate-limit"
273	          />
274	          <path
275	            :d="area(k.ch)"
276	            class="area"
277	            :class="k.ch"
278	          />
279	          <path
280	            :d="line(k.ch)"
281	            class="line"
282	            :class="k.ch"
283	            data-test="rate-line"
284	          />
285	        </svg>
286	        <p class="muted num">
287	          Şu an {{ rate(k.c.requests_per_s) }} istek/sn · tepe {{ rate(k.peak) }} · sınır {{ limit }}/sn
288	        </p>
289	      </section>
290	    </div>
291	
292	    <!-- D30, R53: each text set counted on its own. -->
293	    <section
294	      v-if="snap && !snap.expanding && variantRows.length"
295	      class="card"
296	      data-test="variants"
297	    >
298	      <div class="card-head">
299	        <h2>Metin setleri</h2>
300	      </div>
301	      <div class="table-wrap">
302	        <table>
303	          <thead>
304	            <tr>
305	              <th>Set</th>
306	              <th>Toplam</th>
307	              <th>Gönderildi</th>
308	              <th>Başarısız</th>
309	              <th>Atlandı</th>
310	              <th>Pay</th>
311	            </tr>
312	          </thead>
313	          <tbody>
314	            <tr
315	              v-for="r in variantRows"
316	              :key="r.key"
317	            >
318	              <td>{{ r.label }}</td>
319	              <td>{{ fmt.format(r.c.total) }}</td>
320	              <td>{{ fmt.format(r.c.sent) }}</td>
321	              <td>{{ fmt.format(r.c.failed) }}</td>
322	              <td>{{ fmt.format(r.c.skipped) }}</td>
323	              <td>%{{ r.share }}</td>
324	            </tr>
325	          </tbody>
326	        </table>
327	      </div>
328	      <p class="muted">
329	        A/B testinde her kişi hep aynı kolda kalır; kollar kitleyi yaklaşık yarı yarıya böler. Kazanan seçilemez: sahte sağlayıcı açılma ya da tıklama verisi üretmiyor.
330	      </p>
331	    </section>
332	
333	    <section
334	      v-if="snap && !snap.expanding"
335	      class="card"
336	    >
337	      <div class="card-head">
338	        <h2>Sorunlar</h2>
339	        <span class="muted">Sağlayıcının "yavaşla" diyerek geri çevirdiği istek: {{ fmt.format(throttled) }}; her biri bekleme süresinden sonra yeniden denenir.</span>
340	      </div>
341	      <div
342	        v-if="Object.keys(snap.failure_reasons).length"
343	        class="reasons"
344	        data-test="failure-reasons"
345	      >
346	        <span class="label">Başarısızlık nedenleri</span>
347	        <span
348	          v-for="(n, reason) in snap.failure_reasons"
349	          :key="reason"
350	          class="chip bad"
351	        >{{ failureLabels[reason] ?? reason }}: {{ n }}</span>
352	      </div>
353	      <div
354	        v-if="Object.keys(snap.skip_reasons).length"
355	        class="reasons"
356	        data-test="skip-reasons"
357	      >
358	        <span class="label">Atlananlar</span>
359	        <span
360	          v-for="(n, reason) in snap.skip_reasons"
361	          :key="reason"
362	          class="chip"
363	        >{{ excludedLabels[reason] ?? reason }}: {{ n }}</span>
364	      </div>
365	      <p
366	        v-if="!Object.keys(snap.failure_reasons).length && !Object.keys(snap.skip_reasons).length"
367	        class="muted"
368	      >
369	        Başarısız ya da atlanan mesaj yok.
370	      </p>
371	      <details class="table">
372	        <summary>Ayrıntılı tablo</summary>
373	        <div class="table-wrap">
374	          <table>
375	            <thead>
376	              <tr>
377	                <th>Kanal</th>
378	                <th>Toplam</th>
379	                <th>Kuyrukta</th>
380	                <th>İşleniyor</th>
381	                <th>Tekrar denenecek</th>
382	                <th>Gönderildi</th>
383	                <th>Başarısız</th>
384	                <th>Atlandı</th>
385	                <th>İstek/sn</th>
386	                <th>Gönderildi/sn</th>
387	              </tr>
388	            </thead>
389	            <tbody>
390	              <tr
391	                v-for="r in rows"
392	                :key="r.name"
393	                :class="{ total: r.name === 'total' }"
394	                :data-test="`row-${r.name}`"
395	              >
396	                <td>{{ label(r.name) }}</td>
397	                <td>{{ r.total }}</td>
398	                <td>{{ r.pending }}</td>
399	                <td>{{ r.inFlight }}</td>
400	                <td>{{ r.retry }}</td>
401	                <td>{{ r.sent }}</td>
402	                <td>{{ r.failed }}</td>
403	                <td>{{ r.skipped }}</td>
404	                <td>{{ rate(r.requestsPerSecond) }}</td>
405	                <td>{{ rate(r.sentPerSecond) }}</td>
406	              </tr>
407	            </tbody>
408	          </table>
409	        </div>
410	        <p class="muted">
411	          Hız sınırı: kanal başına saniyede {{ limit }} istek; tekrar denemeler de bu sınırdan pay alır.
412	        </p>
413	      </details>
414	    </section>
415	  </section>
416	</template>
417	
418	<style scoped>
419	.dash {
420	  display: grid;
421	  gap: 1rem;
422	  min-width: 0;
423	}
424	.top {
425	  display: flex;
426	  flex-wrap: wrap;
427	  gap: 0.8rem 2rem;
428	  align-items: flex-end;
429	}
430	.spacer {
431	  flex: 1;
432	}
433	.big {
434	  font-size: 2.4rem;
435	  font-weight: 700;
436	  letter-spacing: -0.02em;
437	  line-height: 1.1;
438	}
439	.big small {
440	  font-size: 1rem;
441	  font-weight: 500;
442	  color: var(--muted);
443	  letter-spacing: 0;
444	}
445	.mid {
446	  font-size: 1.6rem;
447	  font-weight: 600;
448	  line-height: 1.1;
449	}
450	.conn {
451	  display: inline-flex;
452	  align-items: center;
453	  gap: 0.4rem;
454	  font-size: 0.85rem;
455	  font-weight: 600;
456	  color: var(--muted);
457	}
458	.conn::before {
459	  content: '';
460	  width: 8px;
461	  height: 8px;
462	  border-radius: 50%;
463	  background: currentColor;
464	}
465	.conn.live {
466	  color: var(--ok);
467	}
468	.conn.live::before {
469	  animation: pulse 1.6s infinite;
470	}
471	.conn.reconnecting {
472	  color: var(--warn);
473	}
474	@keyframes pulse {
475	  50% {
476	    opacity: 0.3;
477	  }
478	}
479	.stack {
480	  height: 14px;
481	  border-radius: 999px;
482	  overflow: hidden;
483	  display: flex;
484	  background: var(--sunken);
485	}
486	.stack span {
487	  height: 100%;
488	  transition: width 0.5s;
489	}
490	.sent {
491	  background: var(--ok);
492	}
493	.skipped {
494	  background: var(--muted);
495	}
496	.retry {
497	  background: var(--warn);
498	}
499	.failed {
500	  background: var(--bad);
501	}
502	.legend {
503	  display: flex;
504	  flex-wrap: wrap;
505	  gap: 0.3rem 1rem;
506	  font-size: 0.8rem;
507	  color: var(--muted);
508	}
509	.legend i {
510	  display: inline-block;
511	  width: 10px;
512	  height: 10px;
513	  border-radius: 3px;
514	  margin-right: 0.35rem;
515	  vertical-align: -1px;
516	}
517	.legend i:not([class]) {
518	  background: var(--sunken);
519	  border: 1px solid var(--line);
520	}
521	.sr {
522	  position: absolute;
523	  width: 1px;
524	  height: 1px;
525	  overflow: hidden;
526	  clip-path: inset(50%);
527	}
528	.conn.finished {
529	  color: var(--ok);
530	}
531	.conn.finished.completed_with_failures {
532	  color: var(--bad);
533	}
534	.chans {
535	  display: grid;
536	  grid-template-columns: repeat(auto-fit, minmax(min(100%, 22rem), 1fr));
537	  gap: 1rem;
538	}
539	.chan header {
540	  display: flex;
541	  align-items: center;
542	  gap: 0.5rem;
543	}
544	.chan h3 {
545	  margin: 0;
546	  font-size: 1rem;
547	}
548	.dot {
549	  width: 10px;
550	  height: 10px;
551	  border-radius: 3px;
552	}
553	.dot.sms {
554	  background: var(--sms);
555	}
556	.dot.email {
557	  background: var(--email);
558	}
559	.tiles {
560	  display: grid;
561	  grid-template-columns: repeat(5, minmax(0, 1fr));
562	  gap: 0.5rem;
563	}
564	.tile {
565	  background: var(--sunken);
566	  border-radius: 8px;
567	  padding: 0.45rem 0.6rem;
568	  display: grid;
569	  min-width: 0;
570	}
571	.tile small {
572	  font-size: 0.72rem;
573	  color: var(--muted);
574	  white-space: nowrap;
575	  overflow: hidden;
576	  text-overflow: ellipsis;
577	}
578	.tile strong {
579	  font-size: 1.1rem;
580	}
581	.tile.warn strong {
582	  color: var(--warn);
583	}
584	.tile.bad strong {
585	  color: var(--bad);
586	}
587	.spark {
588	  width: 100%;
589	  height: 72px;
590	  display: block;
591	}
592	.limit {
593	  stroke: var(--bad);
594	  stroke-dasharray: 4 4;
595	  stroke-width: 1;
596	  vector-effect: non-scaling-stroke;
597	}
598	.line {
599	  fill: none;
600	  stroke-width: 2;
601	  vector-effect: non-scaling-stroke;
602	}
603	.line.sms {
604	  stroke: var(--sms);
605	}
606	.line.email {
607	  stroke: var(--email);
608	}
609	.area {
610	  opacity: 0.15;
611	}
612	.area.sms {
613	  fill: var(--sms);
614	}
615	.area.email {
616	  fill: var(--email);
617	}
618	.reasons {
619	  display: flex;
620	  flex-wrap: wrap;
621	  gap: 0.4rem;
622	  align-items: center;
623	}
624	.label {
625	  font-size: 0.85rem;
626	  font-weight: 600;
627	  margin-right: 0.3rem;
628	}
629	.chip {
630	  font-size: 0.8rem;
631	  padding: 0.15rem 0.6rem;
632	  border-radius: 999px;
633	  background: var(--sunken);
634	  color: var(--muted);
635	}
636	.chip.bad {
637	  background: var(--bad-soft);
638	  color: var(--bad);
639	}
640	.table summary {
641	  cursor: pointer;
642	  color: var(--accent);
643	  font-size: 0.9rem;
644	}
645	.table-wrap {
646	  overflow-x: auto;
647	  margin: 0.6rem 0;
648	}
649	table {
650	  width: 100%;
651	  border-collapse: collapse;
652	  font-variant-numeric: tabular-nums;
653	  font-size: 0.85rem;
654	}
655	th,
656	td {
657	  border-bottom: 1px solid var(--line);
658	  padding: 0.3rem 0.35rem;
659	  text-align: right;
660	}
661	th {
662	  vertical-align: bottom;
663	}
664	th:first-child,
665	td:first-child {
666	  text-align: left;
667	  /* The channel stays in view when a narrow screen scrolls the table. */
668	  position: sticky;
669	  left: 0;
670	  background: var(--surface);
671	}
672	.total td {
673	  font-weight: 600;
674	}
675	p {
676	  margin: 0;
677	}
678	.muted {
679	  color: var(--muted);
680	  font-size: 0.85rem;
681	}
682	@media (max-width: 640px) {
683	  .tiles {
684	    grid-template-columns: repeat(3, minmax(0, 1fr));
685	  }
686	  .big {
687	    font-size: 1.9rem;
688	  }
689	}
690	</style>
691	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/SendDialog.vue",
 "offset": 70,
 "limit": 40
}
```

#### Araç sonucu

```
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

### Araç çağrısı: Grep

```
{
 "pattern": "drafts|active|__",
 "path": "~/Desktop/case_study_claude/web/src/stores/campaign.ts",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
23:  /** The other sets' drafts (D30), by set key. */
24:  drafts: Record<string, ContentTexts>
26:  active: string
27:  /** Discarded drafts: the call, why, and the field errors (no raw text). */
147:  const idleRun = (): ContentRun => ({ status: 'idle', attempt: 0, draft: emptyTexts(), drafts: {}, active: 'tr', discarded: [], error: null })
157:    content.value = { status: 'waiting', attempt: 1, draft: emptyTexts(), drafts: {}, active: 'tr', discarded: [], error: null }
174:              r.drafts = {}
180:              // "en__sms_text" is the English set's SMS (D30).
181:              const [key, name] = String(data.field).includes('__') ? String(data.field).split('__') : ['tr', String(data.field)]
183:              const target = key === 'tr' ? r.draft : (r.drafts[key ?? ''] ??= emptyTexts())
186:                r.active = key ?? 'tr'
195:              r.drafts = {}
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/components/ContentEditor.vue",
 "limit": 180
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
 "file_path": "~/Desktop/case_study_claude/web/src/components/CampaignSummary.vue",
 "limit": 70
}
```

#### Araç sonucu

```
1	<script setup lang="ts">
2	import { computed } from 'vue'
3	
4	import type { CampaignDetail } from '../api/types'
5	import { channelLabels, istanbulShortTime, istanbulTime, setKeys, setLabel } from '../i18n/tr'
6	
7	// The side column (D29): what goes out (reach per channel, total messages),
8	// where the campaign stands and the one thing to do next, as a link to the
9	// step that does it. It only reads the campaign; every action stays in its
10	// step.
11	// compact: only the next step, for a narrow screen where the column is
12	// hidden (under the step rail).
13	const props = withDefaults(defineProps<{ campaign: CampaignDetail; dirty: boolean; working?: boolean; compact?: boolean }>(), {
14	  working: false,
15	  compact: false,
16	})
17	const fmt = new Intl.NumberFormat('tr-TR')
18	
19	const channels = computed(() => props.campaign.approval?.channels ?? props.campaign.channels)
20	const reach = computed(() =>
21	  channels.value.map((ch) => ({ ch, n: props.campaign.segment?.counts[ch].reachable ?? null })),
22	)
23	const total = computed(() => reach.value.reduce((n, r) => n + (r.n ?? 0), 0))
24	const blockers = computed(() => (props.campaign.readiness?.blockers ?? []).map((b) => b.code))
25	const warnings = computed(() => props.campaign.readiness?.warnings.length ?? 0)
26	
27	type Check = { text: string; state: 'ok' | 'todo' | 'warn' }
28	const checks = computed<Check[]>(() => {
29	  const c = props.campaign
30	  const list: Check[] = [
31	    { text: c.segment ? 'Kitle çıkarıldı' : 'Kitle henüz çıkarılmadı', state: c.segment ? 'ok' : 'todo' },
32	  ]
33	  if (c.segment && blockers.value.includes('AUDIENCE_EMPTY')) list.push({ text: 'Kitlede ulaşılabilecek kimse yok', state: 'warn' })
34	  list.push({ text: c.content ? 'İçerik hazır' : 'İçerik henüz yok', state: c.content ? 'ok' : 'todo' })
35	  if (c.content && blockers.value.includes('CONTENT_SETS_INCOMPLETE')) {
36	    const missing = ((c.readiness?.blockers.find((b) => b.code === 'CONTENT_SETS_INCOMPLETE')?.params?.missing as string[] | undefined) ?? [])
37	    const keys = setKeys(c.content_languages, c.ab_test)
38	    list.push({ text: `Eksik metin: ${missing.map((k) => setLabel(k, keys)).join(', ')}`, state: 'warn' })
39	  }
40	  if (c.content && blockers.value.includes('CONTENT_INVALID')) list.push({ text: 'Bir metin sınırı aşıyor', state: 'warn' })
41	  if (props.dirty) list.push({ text: 'Kaydedilmemiş değişiklik var', state: 'warn' })
42	  if (warnings.value) list.push({ text: `${warnings.value} uyarı onayda tek tek kabul edilmeli`, state: 'warn' })
43	  return list
44	})
45	
46	// The next step: a short instruction and the panel that does it.
47	const next = computed<{ text: string; target: string; ready: boolean }>(() => {
48	  const c = props.campaign
49	  if (c.status === 'scheduled') return { text: 'Planı görün ya da iptal edin', target: '#step-approval', ready: true }
50	  if (c.status === 'approved') return { text: 'Gönderin ya da ileri bir saate planlayın', target: '#step-approval', ready: true }
51	  if (props.working || blockers.value.includes('GENERATION_IN_PROGRESS')) return { text: 'Model çalışıyor; bitmesini bekleyin', target: '#step-content', ready: false }
52	  if (!c.segment) return { text: 'Kitleyi çıkar', target: '#step-audience', ready: true }
53	  if (blockers.value.includes('AUDIENCE_EMPTY')) return { text: 'Kitleyi genişletin: kimseye gitmiyor', target: '#step-audience', ready: true }
54	  if (!c.content) return { text: 'İçeriği üret ya da yaz', target: '#step-content', ready: true }
55	  if (props.dirty) return { text: 'İçerikteki değişiklikleri kaydedin', target: '#step-content', ready: true }
56	  if (blockers.value.includes('CONTENT_SETS_INCOMPLETE')) return { text: 'Eksik metni yazın ya da içeriği yeniden üretin', target: '#step-content', ready: true }
57	  if (blockers.value.length) return { text: 'Metni sınırların içine getirin', target: '#step-content', ready: true }
58	  if (warnings.value) return { text: `Onayla: önce ${warnings.value} uyarıyı kabul edin`, target: '#step-approval', ready: true }
59	  return { text: 'Onayla', target: '#step-approval', ready: true }
60	})
61	</script>
62	
63	<template>
64	  <p
65	    v-if="compact"
66	    class="compact"
67	    data-test="next-step-compact"
68	  >
69	    <span class="eyebrow-in">Sıradaki adım</span>
70	    <a
```

### Araç çağrısı: Grep

```
{
 "pattern": "checkbox|variants|Metin setleri|send-ab",
 "path": "~/Desktop/case_study_claude/web/src/__tests__/send-flow.spec.ts",
 "output_mode": "content",
 "-n": true,
 "-C": 6
}
```

#### Araç sonucu

```
272-    expect(edits.map((b) => b.text())).toEqual(
273-      expect.arrayContaining(["Brief'i düzenle", 'Kitleyi yeniden çıkar', 'İçeriği yeniden üret', 'Değişiklikleri kaydet']),
274-    )
275-    for (const b of edits) {
276-      expect(b.attributes('disabled'), b.text()).toBeDefined()
277-    }
278:    const boxes = w.findAll('input[type="checkbox"]')
279-    expect(boxes.length).toBe(4) // two channels, the English option and the A/B test (D30)
280-    for (const c of boxes) {
281-      expect(c.attributes('disabled')).toBeDefined()
282-    }
283-    for (const t of w.findAll('textarea')) {
284-      expect(t.attributes('disabled')).toBeDefined()
--
341-  it('shows the counters of each text set', async () => {
342-    FakeSource.all = []
343-    stub([sending])
344-    vi.stubGlobal('EventSource', FakeSource)
345-    const w = await render()
346-    const c = (sent: number) => ({ total: 100, pending: 100 - sent, in_flight: 0, retry: 0, sent, failed: 0, skipped: 0 })
347:    FakeSource.all.at(-1)?.emit(snapshot({ variants: { tr: c(40), tr_b: c(38) } } as Partial<Snapshot>))
348-    await flushPromises()
349:    const v = w.find('[data-test="variants"]').text()
350-    expect(v).toContain('Türkçe A')
351-    expect(v).toContain('Türkçe B')
352-    expect(v).toContain('40')
353-    expect(v).toContain('38')
354-    expect(v).toContain('açılma')
355-  })
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/__tests__/languages.spec.ts",
 "offset": 195
}
```

#### Araç sonucu

```
195	  })
196	
197	  // #2: writing by hand, turning English on gives an empty English tab.
198	  it('gives the hand-written content an English tab when English is turned on', async () => {
199	    const withEN = { ...base, version: 4, content_languages: ['tr', 'en'], readiness: { ready: false, blockers: [{ code: 'CONTENT_REQUIRED' }], warnings: [] } }
200	    stub([{ ...base, content_languages: ['tr'], readiness: { ready: false, blockers: [{ code: 'CONTENT_REQUIRED' }], warnings: [] } }], (method) =>
201	      method === 'PATCH' ? new Response(JSON.stringify(withEN), { status: 200, headers: { ETag: '"4"' } }) : null,
202	    )
203	    const w = await page()
204	    await w.find('[data-test="write-content"]').trigger('click')
205	    expect(w.find('[data-test="set-tab-en"]').exists()).toBe(false)
206	    await w.find('[data-test="language-en"]').setValue(true)
207	    await flushPromises()
208	    await w.find('[data-test="set-tab-en"]').trigger('click')
209	    expect(w.find('[data-test="edit-sms_text"]').element).toHaveProperty('value', '')
210	  })
211	
212	  // #5: a field error names its set.
213	  it('names the set of a field error', () => {
214	    expect(fieldMessageAt('/en/email_body', 'BODY_TOO_LONG', { length: 5001, limit: 5000 })).toMatch(/^İngilizce: /)
215	    expect(fieldMessageAt('/email_body', 'BODY_TOO_LONG', { length: 5001, limit: 5000 })).not.toMatch(/^İngilizce/)
216	  })
217	})
218	
219	describe('A/B test (R53)', () => {
220	  it('turns the A/B test on with a PATCH', async () => {
221	    const sent = stub([{ ...base, ab_test: false }], (method) =>
222	      method === 'PATCH' ? new Response(JSON.stringify({ ...base, version: 4, ab_test: true }), { status: 200, headers: { ETag: '"4"' } }) : null,
223	    )
224	    const w = await page()
225	    await w.find('[data-test="ab-test"]').setValue(true)
226	    await flushPromises()
227	    expect(sent.find((s) => s.method === 'PATCH')?.body).toEqual({ ab_test: true })
228	  })
229	
230	  it('gives each language an A and a B tab', async () => {
231	    const b = { ...tr, sms_text: '{{first_name}}, %30 indirim: B' }
232	    const enB = { ...en, sms_text: '{{first_name}}, 30% off: B' }
233	    stub([{ ...base, ab_test: true, content: contentVersion({ tr_b: b, en, en_b: enB }) }])
234	    const w = await page()
235	    expect(w.find('[data-test="set-tab-tr"]').text()).toContain('Türkçe A')
236	    await w.find('[data-test="set-tab-en_b"]').trigger('click')
237	    expect(w.find('[data-test="edit-sms_text"]').element).toHaveProperty('value', enB.sms_text)
238	    await w.find('[data-test="set-tab-tr_b"]').trigger('click')
239	    expect(w.find('[data-test="live-sms"]').text()).toContain(': B')
240	  })
241	})
242	
```

### Araç çağrısı: Grep

```
{
 "pattern": "ab_test|variants|tr_b",
 "path": "~/Desktop/case_study_claude/docs",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
docs/api.md:62:[Omitted long matching line]
docs/api.md:112:Brief, kanal seti, CTA bağlantısı, `content_languages` ya da `ab_test` (`If-Match` gerekli). Verilmeyen alan değişmez; `cta_url` için boş metin (`""`) bağlantıyı siler, `null` değişiklik sayılmaz. Sürüm artar; onaylı kampanya taslağa döner (D8).
docs/api.md:228:  "variants": { "en": { "sms_text": "{{first_name}}, 30% off your cart!",
docs/api.md:232:[Omitted long matching line]
docs/api.md:343:- `variants` (D30): kampanya birden fazla metin setiyle gidiyorsa set başına sayaçlar (`tr`, `tr_b`, `en`, `en_b`; her biri `totals` gibi). Tek setli kampanyada alan yoktur.
docs/architecture.md:332:[Omitted long matching line]
docs/architecture.md:334:| `content_versions` | Değişmez içerik sürümleri | `id`, `campaign_id`, `seq`, `sms_text`, `email_subject`, `email_body` (Türkçe set), `variants` (diğer setler, ör. İngilizce; D30), `source`, `llm_call_id`, `warnings`, `digest` (SHA-256, bütün setler), `created_at` |
```

### Araç çağrısı: Grep

```
{
 "pattern": "R53",
 "path": "~/Desktop/case_study_claude/docs/requirements.md",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
119:| R53 | F | A/B varyantları | Kanal başına 2 varyant üretilir, her biri ayrı doğrulanır; kitle deterministik bölünür (aynı alıcı hep aynı varyant, varyant büyüklükleri farkı ≤ %2); dashboard varyant bazında gösterir | C §Bonus | | Bonus | açık |
196:  2. R54 Dil bazlı içerik: LLM ağırlıklı (%25); varyant altyapısı R53'ü de ucuzlatır; mock ile uçtan uca gösterilebilir.
199:  5. R53 A/B: etkileşim verisi olmadan kazanan seçilemez; yarım kalma riski yüksek.
```

### Araç çağrısı: Grep

```
{
 "pattern": "variants\\??:",
 "path": "~/Desktop/case_study_claude/web/src/api/types.ts",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
101:  variants?: Record<SetKey, ContentTexts>
219:  variants?: Record<string, Counters>
```

### Araç çağrısı: Grep

```
{
 "pattern": "abBucket|variantFor|\"tr_b\"|tr_b",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "glob": "*_test.go",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/api/languages_test.go:194:	if r := s.putContent(id, `"3"`, trTexts()); r.status != 200 || !strings.Contains(r.raw, `"missing":["tr_b"]`) {
backend/internal/api/languages_test.go:204:		if e.name == "field_delta" && e.data["field"] == "tr_b__sms_text" {
backend/internal/api/languages_test.go:212:	b := cv["variants"].(map[string]any)["tr_b"].(map[string]any)
backend/internal/content/sets_test.go:17:	for key, lang := range map[string]string{"tr": "tr", "tr_b": "tr", "en": "en", "en_b": "en"} {
backend/internal/content/sets_test.go:25:	if got := content.SetKeys([]string{"en", "tr"}, true); strings.Join(got, ",") != "tr,tr_b,en,en_b" {
backend/internal/worker/languages_test.go:115:		"tr_b": set("{{first_name}}, %30 indirim sepetinde: B", "B: sepetinde %30 indirim", "Merhaba {{first_name}},\n\nB metni: %30 indirim."),
backend/internal/worker/languages_test.go:158:	if counts["tr"] == 0 || counts["tr_b"] == 0 || counts["en"]+counts["en_b"] == 0 {
```

### Araç çağrısı: Grep

```
{
 "pattern": "GRANT.*campaigns",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content",
 "-n": true
}
```

#### Araç sonucu

```
backend/internal/migrations/00003_campaigns_and_queue.sql:195:GRANT SELECT, INSERT, UPDATE ON campaigns, messages TO scc_app;
```

### Araç çağrısı: SubagentHandback

```
{
 "message": "Kapsam: Faz 5 bonus, A/B varyantları (R53) V2 kilometre taşı, commit'lenmemiş değişiklikler (V1 = 4625b72 üstünde). Görev mesajındaki 25 kod ve test dosyası ile 4 doküman incelendi. Bağlam için şunlar da okundu: `content/sets.go`, `api/content.go`, `migrations/00009`, `RecipientPreview.vue`. Komut çalıştıramadım; sonuçlar yalnızca kodu okumaya dayanıyor.\n\n**Özet:** Kritik ya da yüksek bulgu yok. Kollar SQL ile Go'da aynı çıkıyor ve iki kanalda da yeniden genişletmede de sabit kalıyor. Asıl konular R53'ün \"≤ %2\" ölçütüyle bilinen sapma ve önizlemedeki Go hesabının testsiz olması.\n\n| # | Önem | Kural | Dosya:satır | Bulgu |\n|---|---|---|---|---|\n| 1 | orta | R53 (gereksinim), D30 | backend/internal/dispatch/enqueue.go:62-63 | md5 tek/çift bölmesi R53'ün \"kol farkı ≤ %2\" ölçütünü örnek kitlede sağlamıyor; D30'un \"Bedel\"inde yazıyor ama requirements.md hâlâ ölçütü koşulsuz istiyor |\n| 2 | orta | 7 (eksik test) | backend/internal/campaign/content.go:402-423 | Önizlemenin Go tarafı (`variantFor` / `abBucket`) SQL'le aynı kolu verdiğini sınayan bir test yok |\n| 3 | düşük | R53, D30 (arayüz) | web/src/components/SendDashboard.vue:86-95 | \"Pay\" sütunu bütün mesajların payı; dil içindeki A/B oranını göstermiyor |\n| 4 | düşük | D30 (arayüz) | web/src/components/SendDashboard.vue:328-330 | A/B notu, A/B testi olmayan Türkçe+İngilizce kampanyada da görünüyor |\n| 5 | düşük | D30 (arayüz) | web/src/components/RecipientPreview.vue:74, 103, 106 | Önizleme A kolunu \"Türkçe\" diye adlandırıyor; sekmeler ve dashboard \"Türkçe A\" diyor |\n| 6 | düşük | 7 | backend/internal/worker/languages_test.go:158, 166-173, 177 | A/B testinin bazı assert'leri gevşek ya da eksik |\n| 7 | düşük | 7 (eksik test) | api/languages_test.go, web/src/__tests__/languages.spec.ts | Yeni davranışların bir kısmının testi yok (ayrıntı aşağıda) |\n| 8 | düşük (olası) | 2 / bölme | backend/internal/dispatch/enqueue.go:63 | Hash girdisi, Postgres'in `$1`'in tipini uuid diye çıkarmasına dayanıyor |\n\n**Ayrıntılar:**\n\n- **#1, enqueue.go:62-63 (ve content.go:420-423):**\n  - **Sorun:** Kol, kişi başına bağımsız bir yazı-tura gibi. n kişide kollar arasındaki pay farkının standart sapması yaklaşık 1/√n.\n  - **Senaryo:** Örnek brief'in 291 kişilik kitlesinde Türkçe kolda yaklaşık 262 kişi var; fark tipik olarak yaklaşık %6. 29 İngilizce alıcıda tipik fark yaklaşık %19. R53'ün \"varyant büyüklükleri farkı ≤ %2\" ölçütü bu kitlede tutmaz ve test de bunu ölçmüyor.\n  - **Durum:** D30 bunu \"Bedel\" olarak yazıyor, ama requirements.md:119 ölçütü hâlâ koşulsuz içeriyor. Karar kullanıcının.\n  - **Düzeltme yönü:** Ya R53'ün ölçütü D30'a göre revize edilir (öneri). Alternatif: kişiler, kampanyanın iki kanaldaki donmuş listelerinin birleşiminde ve dil içinde md5'e göre sıralanır (row_number), sıranın tek/çift olmasıyla bölünür. Böylece fark ±1 kişiye iner, iki kanalda aynı kol ve yeniden genişletmede aynı sonuç korunur. Bedeli: önizleme kolu hesaplamak için DB'ye sormak zorunda kalır.\n\n- **#2, content.go:402-423:**\n  - **Sorun:** `TestABSplitsEachLanguage` yalnızca SQL tarafını, bağımsız bir SQL formülüyle sınıyor. Önizlemenin Go tarafını `variant` alanıyla doğrulayan bir test yok.\n  - **Bugünkü durum:** Okuyarak eşdeğer buldum:\n    - `c.ID` `id::text` ile okunuyor; SQL'deki `$1::text` uuid'den çevrildiği için ikisi de küçük harfli, tireli kanonik biçim.\n    - `users.id` bigint; `a.id::text` ile `strconv.FormatInt` aynı ondalık metni veriyor.\n    - `get_byte(...,0) % 2 = 1` ile `sum[0] % 2` aynı ilk baytı okuyor.\n    - Dil ve `_b` koşulları birebir aynı.\n  - **Kırılabileceği senaryo:** Biri iki taraftan birini değiştirir (ayraç, bayt sırası, `% 2 = 0`). Önizleme alıcıya \"Türkçe B metni alır\" der, mesaj A setiyle gider, test yine geçer.\n  - **Düzeltme yönü:** ab_test'li bir kampanyada birkaç alıcının önizlemedeki `recipient.variant` değeri SQL formülüyle karşılaştırılsın; ya da sabit (kampanya id, kullanıcı id) vektörü hem Go'da hem SQL'de sınansın.\n\n- **#3, SendDashboard.vue:90-93:**\n  - **Sorun:** `share` her setin toplamını bütün setlerin toplamına bölüyor; üstelik iki kanalın mesajlarını birlikte sayıyor.\n  - **Senaryo:** Türkçe+İngilizce A/B kampanyasında tablo yaklaşık %46 / %44 / %5 / %5 gösterir. Altındaki not \"kollar kitleyi yaklaşık yarı yarıya böler\" diyor ama okuyucu bunu tablodan göremez.\n  - **Düzeltme yönü:** Pay dil içinde hesaplansın (tr ile tr_b, en ile en_b) ya da sütun başlığı neyin payı olduğunu söylesin.\n\n- **#4, SendDashboard.vue:328-330:**\n  - **Sorun:** Not koşulsuz basılıyor.\n  - **Senaryo:** `variants` yalnızca `tr` ve `en` olan, A/B testi olmayan kampanyada da \"A/B testinde her kişi hep aynı kolda kalır… Kazanan seçilemez\" yazısı çıkar.\n  - **Düzeltme yönü:** Not yalnızca `ab_test` açıkken ya da bir `_b` set varken gösterilsin.\n\n- **#5, RecipientPreview.vue:74, 103, 106:**\n  - **Sorun:** Bu dosya listede değil ama A/B'den etkileniyor. `setLabel` yerine `setLabels[k]` kullanıyor.\n  - **Senaryo:** A kolundaki bir alıcı için \"Bu alıcı Türkçe metni alır\" yazar; aynı set sekmede ve dashboard'da \"Türkçe A\".\n  - **Düzeltme yönü:** Buradaki etiketler de `setLabel(k, setKeys(...))` ile üretilsin.\n\n- **#6, worker/languages_test.go:**\n  - **Satır 158:** `counts[\"en\"]+counts[\"en_b\"] == 0` İngilizcenin iki kolunun da mesaj almasını istemiyor; D30'un kanıt maddesindeki \"iki kolun da mesaj alması\" İngilizcede sınanmıyor. Olasılık açısından 29 kişide tek kola düşme yaklaşık 2^-28.\n  - **Satır 166-173:** Yalnızca `sent` karşılaştırılıyor. Set sayaçlarının toplamının `totals`'a eşit olduğu (R20c) ve fazladan bir set anahtarı olmadığı sınanmıyor.\n  - **Satır 177:** `LIKE '%_b'` içindeki `_` joker karakter. Bugünkü değerlerde zararsız, ama \"sonu b ile biten her şey\" anlamına geliyor.\n  - **Düzeltme yönü:** Dört kolun her biri için > 0 iste, Σvariants.total = totals.total kontrolü ekle, joker yerine `variant IN ('tr_b','en_b')` kullan.\n\n- **#7, eksik testler:** Mekanizmaları okuyarak doğruladım, ama bu davranışların testi yok:\n  - `ab_test` PATCH'inin onayı kaldırması (`edit` ortak yol, repo.go:173-177);\n  - ab kapalıyken PUT'ta `tr_b` gönderilince VALIDATION_FAILED;\n  - tek setli kampanyada `/stats`'ta `variants`'ın olmaması (live.go:185-187);\n  - `ab_test` ile `content_languages` birlikteyken onay özeti;\n  - web: ABToggle'ın dirty ya da working iken kapalı olması, NewCampaignView'un `ab_test: true` göndermesi, SendDialog'daki `send-ab` notu.\n\n- **#8, enqueue.go:63 (olası):**\n  - **Sorun:** `$1` hem `$1::uuid` hem `$1::text` olarak kullanılıyor. Hedef listesinde `message_id($1::uuid, …)` önce geldiği için `$1`'in tipi uuid oluyor ve `$1::text` kanonik biçimi veriyor.\n  - **Senaryo:** İfadelerin sırası değişirse `$1` metin olarak çıkarılabilir; hash girdisi o zaman Go'dan gelen ham dize olur. Bu dizenin kanonik olmadığı bir çağrı yolunda kol önizlemeyle ayrışır.\n  - **Düzeltme yönü:** Girdi açıkça `$1::uuid::text` yazılsın.\n\n**Görevdeki ek sorulara cevaplar:**\n\n- **Bölme:**\n  - SQL ile Go aynı kolu veriyor (yukarıda #2). Bayt sırası ilk bayt, id metinleri kanonik.\n  - Kol kanaldan bağımsız; testteki `split` sayımı bunu doğruluyor.\n  - Yeniden genişletme aynı sonucu verir: md5 deterministik, `message_id` deterministik ve `ON CONFLICT DO NOTHING` var.\n  - `ab_test`, dil listesi ve içerik sürümü genişletme anında okunuyor. Bunlar ancak bir düzenlemeyle değişebiliyor; düzenleme onayı düşürüyor ve gönderimden sonra yasak. Bu yüzden onaylanan ile gönderilen tutarlı.\n- **Onay ve hazır olma:**\n  - `usedSet` ve `SetKeys(langs, ab)` eksik B setini `CONTENT_SETS_INCOMPLETE` yapıyor (testte `\"missing\":[\"tr_b\"]`).\n  - Onay özeti `ab_test,omitempty` ile tek setli kampanyalarda eskisiyle aynı kalıyor.\n  - `ab_test` kapatılınca kullanılmayan `tr_b` özete, uyarılara ve gönderime girmiyor.\n  - Üretim kirası `ab_test`'i, kirayı alan `UPDATE`'in içinde okuyor (repo.go:217).\n- **live.go:**\n  - `variant` NOT NULL, bu yüzden set toplamları `totals`'a eşit; neden ve hız sayaçları `+=` ile doğru birikiyor.\n  - Tek sette alan çıkmıyor (`< 2` → nil).\n  - Tekrar ayıklama anahtarı (`key`) JSON'la kuruluyor ve map anahtarları sıralı; çalışmaya devam ediyor.\n- **Migration 00010:** Yalnızca ileri, `NOT NULL DEFAULT false`. Yetki tablo düzeyinde (00003:195), yeni sütun için ek yetki gerekmiyor. `messages.variant` CHECK'i 00009'da `tr_b` ve `en_b`'yi zaten kabul ediyor.\n- **Web:** `v-html` yok, bütün metin interpolasyonla basılıyor. `setKeys` backend'in `SetKeys`'iyle aynı sırada. Dört sekme ve \"eksik\" etiketi doğru. ABToggle, LanguageToggle'la aynı koşullarla kapanıyor.\n- **Test zayıflatma:** send-flow'daki sayım 3 → 4 gerekçeli ve kesin eşitlik olarak kalmış; yeni kutunun da kapalı olduğunu sınıyor. languages.spec'teki A/B testleri davranışı sınıyor. `TestABSplitsEachLanguage` kolu SQL'de bağımsız hesaplıyor. Koşulsuz skip, `.only` ya da `time.Sleep` yok.\n\n**Kural bazında durum:**\n\n1. **Rune ile sayım: temiz.** Yeni sayım kodu yok. ContentEditor B setlerini aynı `fieldLength` ile ve dilin değişkenleriyle ölçüyor (`langOf`); `textx.Truncate` rune sınırında kırpıyor.\n2. **Parametreli SQL: temiz.** enqueue.go'da değerler `$1`-`$5` ile bağlanıyor. `update`'teki sütun adları sabit `assign` beyaz listesinden geliyor. `fmt.Sprint*` yok. `$1` tipiyle ilgili küçük not #8'de.\n3. **LLM çıktısı ve escape: temiz.** B setleri `ValidateSet`, `CheckSet` ve `WarningsSet`'ten geçiyor. Kullanılmayan bir set PUT'ta 422 alıyor. Vue'da `v-html`, `innerHTML` ya da `insertAdjacentHTML` yok. Modele alıcı verisi gitmiyor (`audienceSummary`, `envVariable`).\n4. **Idempotency ve sürüm: temiz.**\n   - PATCH ve PUT `If-Match` ile tek bir koşullu `UPDATE` yapıyor; onay da aynı şekilde.\n   - Üretimin sonucu kira token'ıyla yazılıyor.\n   - Mesajlarda `ON CONFLICT DO NOTHING` ve deterministik `message_id` var.\n   - Oluşturma isteğinin gövdesi `ab_test`'i de içerdiği için idempotency karşılaştırması onu da kapsıyor.\n5. **Retry-After: kapsam dışı.** Bu taşta gönderim ve yeniden deneme koduna dokunulmamış.\n6. **Loglarda kişisel veri: temiz.** Yeni log satırı yok. live.go'daki uyarı yalnızca `campaign_id` ve hata metnini yazıyor. Önizleme alıcı listesi daha önce de adres içermiyordu.\n7. **Testler: bulgu var** (#2, #6, #7). Zayıflatma işareti yok; eksik ve gevşek assert'ler var.\n\n**Doğrulanamayanlar:**\n\n- `make test` ve `make lint`'in yeşil olup olmadığı. Özellikle Postgres'in `$1`'i uuid diye çıkarıp çıkarmadığı (#8): `TestABSplitsEachLanguage` geçiyorsa bugün sorun yok demektir.\n- Mock-llm'in B setini gerçekten \"başka bir açıdan\" yazması ve prompt `content.v2`'nin B kuralı. Bu dosyalar bu taşta değişmemiş görünüyor; yalnızca `TestABTestOption`'ın assert'inden çıkarım yaptım.\n- Gerçek tarayıcıda dört sekmenin dar ekranda (390 px) taşıp taşmadığı.\n\nİlgili dosyalar:\n- ~/Desktop/case_study_claude/backend/internal/dispatch/enqueue.go\n- ~/Desktop/case_study_claude/backend/internal/campaign/content.go\n- ~/Desktop/case_study_claude/backend/internal/worker/languages_test.go\n- ~/Desktop/case_study_claude/web/src/components/SendDashboard.vue\n- ~/Desktop/case_study_claude/web/src/components/RecipientPreview.vue\n- ~/Desktop/case_study_claude/docs/requirements.md (satır 119, R53)"
}
```

#### Araç sonucu

```
{"success":true,"message":"Report delivered to your caller."}
```
