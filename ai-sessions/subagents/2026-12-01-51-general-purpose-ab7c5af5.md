# Ajan 51: general-purpose — Audit DECISIONS and architecture

Başlangıç 2026-12-01 15:50:57 · model claude-opus-5-5 · ana oturumdaki çağrı `toolu_01U6uhiKTzZcebkEJCpy3qab`

## Görev · 2026-12-01 15:50:57

Read-only documentation-vs-code audit in ~/Desktop/case_study_claude. Do NOT edit files. Never read a file named .env.

Audit DECISIONS.md (D0–D31 and their revisions, plus the summary table at the top) and docs/architecture.md (all sections incl. §2 components, §3 flow, §4 data model, §5 state machines, §6 failure points, §7 security, §10 S1–S39 scenarios and "Karşılanmayan ve açık noktalar") against the code: backend/internal/** (migrations in backend/internal/migrations/*.sql, dispatch, campaign, live, llm, content, segment, api, worker, mockprovider, mockllm, config), compose.yaml, Makefile, scripts/, .github/workflows/ci.yml, web/src.

Look for: statements that contradict the code; statements that are outdated (e.g. "Faz 5'te yapılacak", "eklenecek", numbers like timeouts/rates/limits/batch sizes that differ from code defaults, tables/columns/statuses that differ from migrations, state transitions that differ from campaign/state.go and dispatch/state.go); summary-table rows in DECISIONS that no longer match the decision body; decisions marked Önerildi that were implemented; references to files/functions/tests that no longer exist (grep to confirm). Known examples to confirm and include: architecture.md mentions R28d frontend key scan "will be added" (exists in web/Dockerfile); S15 says metrics "Faz 5" later; a line says README lacks a limitations section; D30 still mentions R53's "%2" criterion; D24 Bedel says real-time rate measurement R15a–c is "Faz 5".

Report in Turkish as a table: dosya:satır | ne yazıyor | kod/gerçek ne (dosya:satır) | önerilen düzeltme | tür (çelişki / bayat) | karar değişikliği mi? (evet if fixing it would change a decision's substance rather than just its wording/state). Only verified items.

## Görev · 2026-12-01 15:50:57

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

### Araç çağrısı: Bash

```
{
 "command": "wc -l DECISIONS.md docs/architecture.md && grep -n -iE \"faz 5|faz 6|eklenecek|yapılacak|sonra eklen|henüz|Önerildi|will be\" DECISIONS.md docs/architecture.md | head -150"
}
```

#### Araç sonucu

```
    1205 DECISIONS.md
     721 docs/architecture.md
    1926 total
docs/architecture.md:98:   - hazırlık: 5 kez çöken mesajı göndermez, belirsiz sonuç kuralına verir (D4); izni ve adresi yeniden okur, kalkanları `skipped(no_consent | invalid_contact)` yapar (R6c). Belirsiz denemesi olan mesaj yeniden gönderilmez, sağlayıcının kaydı karar verir: kabul edilmişse `sent`, kaydı yoksa `skipped` (D4); henüz render edilmemiş olanları onaylanan içerik, `vars`, dondurulmuş altbilgi, kampanya bağlantısı ve abonelik bağlantısıyla bir kez render edip tek toplu yazımla saklar (geri dönüş metniyle de limiti aşan `failed(render_limit)` olur, §6);
docs/architecture.md:486:| Takılan (zombi) worker | Kirası dolan worker uyanıp daha yeni bir sonucu ezer | Her sonuç yazımı `WHERE lease_token = $t AND status = 'in_flight'` koşuluyla yapılır; 0 satır etkilenirse sonuç atılır. Metrikler (Faz 5) commit'ten sonra artacak. |
docs/architecture.md:490:| Kampanyanın bitmemesi | Son iki mesaj aynı anda biter, iki worker da diğerini bitmemiş görür; ya da mesajlar henüz oluşmadan kampanya "bitmemiş mesajı yok" görünür | Ayrı, idempotent finalizer süpürmesi (CAS). Finalizer yalnızca `expanded_at`'i dolu kampanyayı tamamlar; veritabanı kısıtı da bunu ister. Genişletme kampanya başına tek transaction'dır, yarıda kalırsa geri alınır ve tekrar yapılır. |
docs/architecture.md:491:| Limitin hatta aşılması | NFD karakterler, altbilgi ya da uzun ad doğrulamadan sonra eklenir | Girdi NFC'ye normalize edilir; kod noktası sayılır. Ortak test vektörleri kullanılır. Kitledeki en uzun değerler ve altbilgiyle render edilmiş hâl onayda doğrulanır (Y4). Gönderimde mesaj başına son kontrol Y4'teki sırayla yapılır: aşan alıcı için önce değişkenin geri dönüş metni kullanılır; o da aşarsa `failed(render_limit)`. |
docs/architecture.md:566:- **Loglar:** slog işleyicisi kimlik bilgisi adlı alanları (`authorization`, `password`, `secret`, `token`, API ya da HMAC key) tümüyle gizler. Telefon ve e-posta adlı alanları maskeler: e-posta ilk harfini ve alan adını, telefon son iki hanesini korur (R36e, D16). SDK'nın istek dökümü kapalıdır. Log redaksiyonu `logx` testleriyle sınanır; frontend derleme çıktısında key deseni taraması R28d ile eklenecek.
docs/architecture.md:671:| S15 | Takılan ("zombi") worker uyanıp eski sonucu yazar | Yanlış durum / çift sayım | Yazım kira token'ına bağlı: eski token hiçbir satırı güncellemez, sonuç atılır; metrikler (Faz 5) commit'ten sonra artacak (D1, D12) | Durum bozulmaz |
docs/architecture.md:681:| S39 | Mesaj satırı yeniden oluşturulur (ör. ileride eklenecek bir "yeniden gönder" özelliği) | Çift | Mesaj kimliği (kampanya, kanal, alıcı) üzerinden UUIDv5; abonelikten çıkma token'ı mesaj kimliğinden HMAC. Anahtar da baytlar da değişmez; mock ilk kabulü tekrarlar (D3, D15) | Tek kabul (yalnızca idempotent sağlayıcıyla, K8) |
docs/architecture.md:715:| K5 | Mesaj UUID'si rastgele; satır yeniden oluşturulursa yeni anahtar doğar | İleride eklenecek bir "yeniden gönder" özelliğinde çift gönderim | Düzeltildi (D3): mesaj kimliği deterministik, UUIDv5 (S39) |
docs/architecture.md:721:K6–K9, README'nin son hâline (Faz 6) "Bilinen sınırlamalar" bölümü olarak taşınacak; bugünkü README bu bölümü henüz içermiyor.
DECISIONS.md:3:**Belge durumu:** Kabul edildi (Faz 2, 2026-11-28). D0–D15'in hepsi kabul edildi. D2'de veritabanı satırı bilinçli olarak tutuldu; review notu D2'de. 2026-11-29: D1–D4 revize edildi (kayıp ve çift gönderim senaryoları: architecture.md §10). Aynı gün bağımsız tasarım incelemesinin bulgularıyla D1–D6, D8–D10, D12, D13 ve D15 revize edildi (bölüm: [Bağımsız tasarım incelemesi](#bağımsız-tasarım-incelemesi-2026-11-29)). Mimari genişletmenin ardından D16 (çalışma zamanı sınırları) eklendi ve D13 revize edildi. Faz 3'te D17 (iskelet) ve D18 (gizli bilgi korumaları ve CI) eklendi; D16 uygulamadaki ölçümlerle düzeltildi. Faz 4'te D19 (API sözleşmesi), D20 (LLM istemcisi ve çalıştırma döngüsü), D21 (mock-llm ve api-smoke), D22 (içerik ve doğruluk kontrolleri), D23 (akışlı içerik üretimi) ve D24 (gönderim hattı, iki kontrol, asenkron genişletme) eklendi; Faz 5'te D25 (gözlem), D26 (dayanıklılık testleri), D27 (tarayıcı testi), D28 (zamanlanmış gönderim), D29 (arayüz düzeni ve görsel sistem) ve D30 (metin setleri: kullanıcının diline göre içerik) eklendi; D0, D1, D2, D3, D4, D5, D6, D7, D8, D10, D13, D14, D15, D16, D19, D20, D21, D22 ve D24 revize edildi.
DECISIONS.md:8:Her karar şu başlıklarla yazılır: bağlam, seçenekler, karar, gerekçe, bedel, ilgili gereksinimler, durum. Durum değerleri: Önerildi / Kabul / Değiştirildi.
DECISIONS.md:34:| D20 | LLM istemcisi ve çalıştırma döngüsü | SDK v2 beta, ortamdan okumayan istemci; retry ≤ 2, onarım ≤ 2, ≤ 5 çağrı; refusal fallback varsayılan kapalı (Faz 5); kira + CAS | Kabul |
DECISIONS.md:135:- **Revizyon (2026-12-01, Faz 5, M4 CI koşuları ve kullanıcı kararı): slotlar veritabanı saatinde, her worker'da aynı anda.**
DECISIONS.md:157:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).
DECISIONS.md:265:- **Revizyon (2026-12-01, Faz 5, M4, R3c):** Değer listesinin uzunluğu, şehir yazımları koda çevrilip tekrarlar katlanmadan önce, gönderildiği hâliyle sınanır: şehir listesi en fazla 50, dil listesi en fazla dil sayısı (2) değer alır; aşan liste `OUT_OF_RANGE` olur (`{max, length}`). Önceden 51 kez "istanbul" tek koda katlanıp kabul ediliyordu; sınır, girdinin kendisine konmuş bir karmaşıklık sınırıdır. Rapor şemanınki gibi en fazla 20 sorun taşır (`jsonx.MaxIssues`): hata gövdesine, çağrı kaydına ve onarım istemine girer. Testler: `TestListLengthsAreCountedAsSent` (tam 50 geçer, 51 ve üç dil reddedilir, 30 uzun liste 20 sorun verir), `TestInvalidRulesAreRejectedWithPaths` ("too many values").
DECISIONS.md:267:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).
DECISIONS.md:305:  - Sunucu tarafı refusal fallback'i ertelenmedi: Faz 4 planının 3. kararıyla açıktı (`LLM_REFUSAL_FALLBACK=on`, beta `server-side-fallback-2026-07-01`); Faz 5'te varsayılanı kapalı oldu (D20 revizyonu). Çağrılar SDK'nın beta ad alanından yapılır; fallback kapalıyken beta alanı ve başlığı gönderilmez.
DECISIONS.md:336:- **Revizyon (2026-12-01, Faz 5, D31):** Hub veritabanını okuyamazsa son anlık görüntüyü bir kez `stale: true` ile yayınlar; ilk başarılı okuma işareti kaldırır. Biten gönderimin dashboard'u akışı kapatır.
DECISIONS.md:378:- **Revizyon (2026-12-01, Faz 5, D28):** Kampanyaya `scheduled` durumu eklendi: `approved → scheduled` (planla), `scheduled → approved` (iptal ya da başlarken kitle boş), `scheduled → sending` (worker). Planlanmış kampanyada tablo dışı her eylem 409 `CAMPAIGN_SCHEDULED` alır.
DECISIONS.md:379:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).
DECISIONS.md:412:- **Revizyon (2026-12-01, Faz 5): istisna.** LLM üretimine istemci başına hız sınırı (D19) api sürecinin kendi saatiyle çalışır. Sınır veritabanında saklanmaz ve testleri saati dışarıdan verir; zaman sıçraması ancak bir istemcinin birkaç saniyelik hakkını değiştirir. Bunun dışındaki her zaman kararı `app_now()` ile verilir.
DECISIONS.md:471:- **Revizyon (2026-12-01, Faz 5, R19f):** Seed telefonları `+90 500 0xx xx xx` bloğundadır; bunun hiçbir aboneye ait olmadığı Faz 3'te bir varsayımdı. Şimdi kaynakla doğrulandı: BTK'nın kamuya açık numaralandırma raporunda ("Numara Yönetim Sistemi Numaralandırma Raporu", rapor tarihi 30/11/2026, https://www.btk.gov.tr/s3/web-btk-site/uploads/ntsfiles/NPR.pdf; bağlantı https://btk.gov.tr/en/numbers-allocated-to-operators sayfasında) 311 mobil numara bloğu var. Önekleri 501, 505–507, 530–549, 551–555, 559, 572, 574, 575 ve 582; 500 ile başlayan blok yok, yani 500 hiçbir işletmeciye tahsis edilmemiş. Seed'in telefonları gerçek bir aboneye ulaşamaz; zaten hiçbir mesaj gerçek bir sağlayıcıya gitmez (R14d). Blok ileride tahsis edilirse bu kontrol yeniden yapılmalı.
DECISIONS.md:538:- **Revizyon (2026-12-01, Faz 5, M4 kod incelemesi): Arayüz aynı ilkelere uyar.**
DECISIONS.md:545:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).
DECISIONS.md:546:- **Revizyon (2026-12-01, Faz 5, D31):** Tekrar edilen yanıt `Idempotent-Replayed: true` başlığını taşır; gövde değişmez. Arayüz bu başlıkta kampanyayı yeniden okur.
DECISIONS.md:731:- **Açık:** (c) sandbox önerisi kullanıcının kararını bekliyordu; Faz 5'te kapalı kalmasına karar verildi (aşağıdaki revizyon).
DECISIONS.md:733:- **Revizyon (2026-12-01, Faz 5): imaj taraması (R36a) ve sandbox kararı.**
DECISIONS.md:734:  - **Tarama:** `make image-scan` ve CI'daki `image scan` işi, yığının imajlarını Trivy 0.76.2 (digest'le sabit) ile tarar: compose'un derlediği backend ve web imajları ile sabitlenmiş postgres. İmaj tar'a kaydedilip salt okunur bağlanır; tarayıcıya Docker soketi verilmez. Düzeltmesi olan CRITICAL bulgu kırmızıdır, HIGH bulgular listelenir. Düzeltmesi olmayanlar atlanır, çünkü taban imaj güncellenene kadar yapılacak bir şey yoktur.
DECISIONS.md:738:  - **(c) Claude Code sandbox'ı (kullanıcı kararı, Faz 5 planının 12. kararı):** Kapalı kalır. Faz 5'in Docker ağırlıklı işiyle (Docker soketi, ağ) çakışır. Katman 1 ve 2'nin metin eşleştirmesi olması bilinen sınır olarak CLAUDE.md'de yazılı.
DECISIONS.md:759:- **Revizyon (2026-12-01, Faz 5, R36g, planın 11. kararı ve M3 incelemesi): LLM üretimine istemci başına hız sınırı.**
DECISIONS.md:779:| Refusal fallback | Açık (Faz 5'te varsayılanı kapalıya çevrildi; aşağıdaki revizyon); `LLM_REFUSAL_FALLBACK=off` kapatır. Yedek modelin çıktısı da aynı doğrulayıcıdan geçer. Yanıtı veren model `llm_calls.served_model`'e, kullanıldığı da `fallback_used`'a yazılır ve arayüzde gösterilir | Kapalı: ret `LLM_REFUSED` ile biter | Gerçek modeldeki ret kullanıcıya hata yerine yanıt olarak döner. API alanı reddederse her çağrı 400 alır; o zaman değişkenle kapatılır (README) |
DECISIONS.md:792:- **Revizyon (2026-12-01, Faz 5, kullanıcı kararı):** Refusal fallback'in varsayılanı `off`. Geliştirme ortamında API key yoktu ve beta alanı gerçek API'yle hiç denenmedi. Değerlendirici kendi key'iyle çalıştırırsa ve API alanı reddederse her LLM çağrısı 400 alır, bütün LLM akışı kırılırdı; bu risk alınmadı. Kapalıyken model reddederse adım `LLM_REFUSED` ile biter (önceki alternatif). Key'i olan `LLM_REFUSAL_FALLBACK=on` ile açar ve `make smoke-live` ile dener; API alanı reddederse çıktı `LLM_REQUEST_REJECTED` gösterir ve ayarı geri almayı söyler. `TestRefusalFallbackIsOffByDefault`. Fallback kodu ve testleri (mock'un `fallback` senaryoları) yerinde kalır.
DECISIONS.md:817:- **Bedel:** Beyin bir model değildir; README sınırlarını yazar. Mock'un kuralları gerçek API'den ayrışabilir; ayrışma ancak key'le koşan canlı smoke testinde (R28f, Faz 6) görülür.
DECISIONS.md:881:- **Bedel:** api-smoke ve CI üç gönderimle (örnek brief, demo brief ve 7.035 mesajlık bütün seed) yaklaşık 2 dk uzar (verify'da api-smoke yaklaşık 145 sn). Gerçek zamanlı hız ölçümü testlerde değil (R15a–c Faz 5); api-smoke'ta dashboard'un istek/sn'si ve sağlayıcının en yoğun 1 sn'siyle görülür. Durum sorgusu slot almaz (D4).
DECISIONS.md:884:- **Revizyon (2026-12-01, Faz 5, kullanıcı kararı): zaman damgaları kesin anlardan.** CI'da tüm seed'e gönderimde send-check sağlayıcının kaydında bir saniyede 105 (SMS) ve 101 (e-posta) istek gördü. Sağlayıcının bellekteki kendi sınırlayıcısı ise (gerçek varış anıyla çalışır) hiçbir isteği reddetmedi. Önce ölçüldü, sonra karar verildi.
DECISIONS.md:899:- **Revizyon (2026-12-01, Faz 5):** `make chaos`'un hız adımı, sağlayıcının hata oranlarını adım boyunca dışa aktarır. Önceden worker'ı yeniden başlatan komut, bağımlılığı olan mock-provider'ı varsayılan hatalarla yeniden oluşturuyordu ve "hatalar kapalı" ölçümü hatalarla yapılıyordu; adım artık enjekte edilen hata sayısının 0 olduğunu da doğrular. Sağlayıcı ya da veritabanı kesintisinden sonra send-check `OUTAGE=1` ile koşar: sağlayıcının kendi kaydı kesintide eksik kalabildiği için istek ve deneme farkı nedeniyle yazılır; "gönderildi = kabul" ve çift kontrolleri kesin kalır.
DECISIONS.md:900:- **Revizyon (2026-12-01, Faz 5, M4 CI koşusu): send-check iki tarafın tepe değerini yazar.** M4'ün CI koşusunda (ce6d5c1) demo gönderiminde sağlayıcı bir saniyede 104 SMS isteği kaydetti ve kendi sınırlayıcısı 5'ini 429'la geri çevirdi (kayıp ve çift 0). Damga düzeltmesinden sonra sağlayıcının kendi 429'u ilk kez görüldü; send-check bizim tarafın tepe değerini yazmadığı için fazlalığın gönderdiğimiz anda mı yoksa yalnızca varışta mı oluştuğu o koşuda ölçülemedi. send-check artık kanal başına iki tepe yazar: `sent_1s` (isteğin worker'dan çıktığı an, `send_attempts.started_at`) ve `peak_1s` (sağlayıcıya varış); ikisi de ≤ 100 olmalı. Reddedilen bağlantı da `sent_1s`'e sayılır, yani değer yukarı doğru yanılır.
DECISIONS.md:908:- **Bağlam:** R22 ve R32b `/metrics`'i ister. Kullanıcı isteği (Faz 5): metrics'te gönderimin yanında LLM tarafı da görünsün. Y20 Prometheus/Grafana konteyneri dışarıda bırakır. D12 "metrikler yalnızca korunan yazım başarılı olunca artar" der.
DECISIONS.md:918:| `first_event_ms` (R32a) | Akışlı çağrının ilk baytına kadarki süre yazılır; akışsız çağrıda NULL | — | Sütun vardı ama hiç yazılmıyordu (Faz 5 keşfi) |
DECISIONS.md:923:- **Revizyon (2026-12-01, Faz 5, R32d, planın 1. kararı):** Kampanya sayfasında "AI kayıtları" bölümü. `GET /api/campaigns/{id}/llm-calls` kampanyanın kayıtlı model çağrılarını verir: adım, deneme, tür, sonuç, model (yedek modelle yanıtlandıysa ikisi), süre, ilk veri, token'lar, doğrulama hataları ve ham çıktı. Bölüm açılınca yüklenir. Doğrulama hataları Türkçe alan metinleriyle, ham çıktı yalnızca metin olarak gösterilir (R30b). Alternatif (seçilmedi): yalnızca "N denemede üretildi" satırı; onarımda neyin düzeltildiği görünmezdi. Testler: `TestTheCampaignListsItsLLMCalls`, `llm-calls.spec`.
DECISIONS.md:924:- **Durum:** Kabul (2026-12-01; Faz 5 planının 5. kararı).
DECISIONS.md:944:- **Revizyon (2026-12-01, Faz 5, M4, CI bulgusu): provider-down adımında enjekte hatalar kapalı.**
DECISIONS.md:950:- **Durum:** Kabul (2026-12-01; Faz 5 planının 6. ve 9. kararları; aynı gün M4'te revize edildi).
DECISIONS.md:972:- **Durum:** Kabul (2026-12-01; Faz 5 planının 7. kararı).
DECISIONS.md:1001:- **Bağlam:** Faz 5'in sonunda arayüz işlevsel ama zayıftı: tek uzun sayfa, adım duygusu yok, bütün düğmeler aynı koyu gri, kitle ve gönderim sayıları madde listelerinde kayboluyor, gönderimden sonra gri düzenleyiciler dashboard'un üstünde kalıyor, dashboard on sütunlu bir tablo. Kullanıcı önce tıklanabilir bir taslak (mockup) gördü ve yönü onayladı.
DECISIONS.md:1017:| Sıradaki adım | Özet sütunu adımları bir yapılacaklar listesi olarak gösterir ve tek bir "Sıradaki adım" bağlantısı verir (Kitleyi çıkar, İçeriği üret, Onayla: önce N uyarıyı kabul edin, Gönderin ya da planlayın). Model çalışırken "bekleyin" der | Sunucunun engel metinlerini olduğu gibi göstermek | İlk kez gelen biri ne yapacağını tek yerden görür; engel metinleri onay paneli için yazılmıştı |
DECISIONS.md:1019:| Bekleme ve hata | Model beklenirken dönen simge ve süre; içerik akarken taslak, düzenleyiciyle aynı SMS balonu ve e-posta kartında yazılır (sonuç gelince yerleşim kaymaz); "yorumlanamadı" hatası brief'i açan bir düğme verir; içerik hatasında elle yazma yolu söylenir; onay engelleri hata kırmızısıyla değil yapılacaklar listesi olarak | Yalnızca hata kutusu | Kullanıcı ne olduğunu ve ne yapacağını görür |
DECISIONS.md:1045:| Arayüz | Brief kartında ve yeni kampanya formunda "İngilizce konuşanlara İngilizce metin gönder". İçerik adımında set sekmeleri (Türkçe, İngilizce); akış sırasında sekme yazılan seti izler; kayıt bütün setleri tek PUT'la gönderir; eksik set sekmede "eksik" ve özet sütununda yapılacak olarak görünür; önizleme alıcının hangi seti aldığını söyler | Ayrı sayfa | Aynı düzenleyici, sayaçlar ve önizleme her sette çalışır |
DECISIONS.md:1157:**Bağlam:** Faz 5'in sonunda kullanıcı akışın "patlayabileceği" yerleri sordu. Dört salt okunur denetim (arayüz, canlı durum ve API, gönderim hattı ve worker, LLM ve içerik) bulgu çıkardı; kullanıcı dört gruptan üçünü seçti: takılma ve çökme, kullanıcı veri kaybı, canlı durum ve kapanış. Dördüncü grup (sınırlar, İngilizce, metinler) seçilmedi. Her düzeltme önce kırmızı bir testle yapıldı.
DECISIONS.md:1199:**Faz 5 kapanış incelemesi (2026-12-01):** Fazın 178 kod dosyasında kritik ve yüksek bulgu yok; 3 orta, 3 düşük yeni bulgu. Kullanıcı üç ortayı seçti, önce kırmızı testle düzeltildi (`audit.spec`):
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 1,60p DECISIONS.md"
}
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 1,200p docs/architecture.md"
}
```

#### Araç sonucu

```
# Teknik Kararlar

**Belge durumu:** Kabul edildi (Faz 2, 2026-11-28). D0–D15'in hepsi kabul edildi. D2'de veritabanı satırı bilinçli olarak tutuldu; review notu D2'de. 2026-11-29: D1–D4 revize edildi (kayıp ve çift gönderim senaryoları: architecture.md §10). Aynı gün bağımsız tasarım incelemesinin bulgularıyla D1–D6, D8–D10, D12, D13 ve D15 revize edildi (bölüm: [Bağımsız tasarım incelemesi](#bağımsız-tasarım-incelemesi-2026-11-29)). Mimari genişletmenin ardından D16 (çalışma zamanı sınırları) eklendi ve D13 revize edildi. Faz 3'te D17 (iskelet) ve D18 (gizli bilgi korumaları ve CI) eklendi; D16 uygulamadaki ölçümlerle düzeltildi. Faz 4'te D19 (API sözleşmesi), D20 (LLM istemcisi ve çalıştırma döngüsü), D21 (mock-llm ve api-smoke), D22 (içerik ve doğruluk kontrolleri), D23 (akışlı içerik üretimi) ve D24 (gönderim hattı, iki kontrol, asenkron genişletme) eklendi; Faz 5'te D25 (gözlem), D26 (dayanıklılık testleri), D27 (tarayıcı testi), D28 (zamanlanmış gönderim), D29 (arayüz düzeni ve görsel sistem) ve D30 (metin setleri: kullanıcının diline göre içerik) eklendi; D0, D1, D2, D3, D4, D5, D6, D7, D8, D10, D13, D14, D15, D16, D19, D20, D21, D22 ve D24 revize edildi.

- Mimari: [docs/architecture.md](docs/architecture.md)
- Gereksinimler: [docs/requirements.md](docs/requirements.md) (R1–R61, Y1–Y25)

Her karar şu başlıklarla yazılır: bağlam, seçenekler, karar, gerekçe, bedel, ilgili gereksinimler, durum. Durum değerleri: Önerildi / Kabul / Değiştirildi.

## Özet

| ID | Konu | Karar | Durum |
|---|---|---|---|
| D0 | Mimari | Seçenek A: Postgres merkezli | Kabul |
| D1 | Kuyruk | `messages` tablosu; `SKIP LOCKED` ile kiralama; deneme sayısı ve çökme sayısı ayrı | Kabul |
| D2 | Global 100/sn | Postgres'te kanal başına GCRA satırı, 90/sn | Kabul |
| D3 | Çift gönderim | Tekil kısıtlar + korunan yazımlar + deterministik idempotency anahtarı | Kabul |
| D4 | Retry | Bekleme satırda (`next_attempt_at`); hata sınıfları; toplam bekleme ≤ 5 dk | Kabul |
| D5 | Segment kuralı | Düz, sürümlü, beyaz listeli JSON DSL; "yorumlanamadı" sonucu | Kabul |
| D6 | LLM akışı | Resmî Go SDK + wire uyumlu mock-llm; base URL ile geçiş | Kabul |
| D7 | Canlı güncelleme | SSE, 500 ms'lik tam anlık görüntüler | Kabul |
| D8 | Durum makineleri | Az durumlu kampanya ve mesaj makinesi; CAS geçişleri | Kabul |
| D9 | `make test` | Docker içinde, internetsiz ağda; zaman `app_now()` ile ileri sarılır | Kabul |
| D10 | Yetki kapsamı | Giriş yok; localhost sınırı; CSRF ve DNS rebinding koruması | Kabul |
| D11 | Seed alanları | Kullanıcı + olay tablosu; deterministik; açılışta kaydırma | Kabul |
| D12 | "Gönderildi"nin anlamı | Sağlayıcının kabulü; teslim değil | Kabul |
| D13 | Tekrarlanan istek ve eşzamanlı düzenleme | `Idempotency-Key`, kampanya sürümüyle CAS, `If-Match`, üretim kirası | Kabul |
| D14 | Teknoloji yığını | PostgreSQL 16, `net/http`, pgx, goose, `jsonschema/v6`, Vue 3 + Vite, nginx | Kabul |
| D15 | Faz 1'den kalan noktalar | Abonelikten çıkma bağlantısı, CTA bağlantısı, NFC, eşikler | Kabul |
| D16 | Çalışma zamanı sınırları | Host'a tek açık port; worker, mock'lar ve postgres internetsiz; bileşen başına DB rolü; servis başına secret | Kabul |
| D17 | Faz 3 iskeleti | Tek backend Dockerfile, distroless + probe, digest'le sabit imajlar, deterministik seed, politika testleri | Kabul |
| D18 | Gizli bilgi korumaları ve CI | `.env` deny kuralları, bash-guard hook'u, gitleaks pre-commit, GitHub Actions CI | Kabul |
| D19 | API sözleşmesi ve istek kapısı | ETag/If-Match, hata kodu kayıt defteri, alan bazlı hatalar, aynı origin, 405; LLM üretimine istemci başına hız sınırı | Kabul |
| D20 | LLM istemcisi ve çalıştırma döngüsü | SDK v2 beta, ortamdan okumayan istemci; retry ≤ 2, onarım ≤ 2, ≤ 5 çağrı; refusal fallback varsayılan kapalı (Faz 5); kira + CAS | Kabul |
| D21 | mock-llm ve api-smoke | Wire uyumlu mock, gerçek API'nin 400'leri, Türkçe beyin, `[mock:<senaryo>]` yönergesi | Kabul |
| D22 | İçerik ve doğruluk kontrolleri | Kitlenin en kötü durumunda sınırlar, tek geçişli render, normalleştirilmiş olgularla R12 uyarıları | Kabul |
| D23 | Akışlı içerik üretimi | POST + SSE olay kataloğu, artımlı alan ayrıştırıcı, bayt sayan zamanlayıcılar | Kabul |
| D24 | Gönderim hattı ve iki kontrol | Deneme kaydı, dashboard'da istek/sn ve gönderildi/sn, demo brief, send-check; gönderde dondurulan kitle ve worker'da genişletme (R14a) | Kabul |
| D25 | Gözlem: metrics ve loglar | api ve worker'da iç ağdan `/metrics`; olay sayaçları korunan yazımdan sonra, kuyruk gauge'ları DB'den; LLM serileri api'de; `make metrics` | Kabul |
| D26 | Dayanıklılık testleri | `make test`'te kesilebilir TCP proxy ve kill -9 benzeri worker çökmesi; S1–S39'un her biri etiketli bir testle | Kabul |
| D27 | Tarayıcıda uçtan uca test | Playwright, web konteynerinin ağında; örnek brief'ten `Tamamlandı`'ya tek senaryo, gönderim sırasında api yeniden başlatma; CI işi ve verify'ın 5. adımı | Kabul |
| D28 | Zamanlanmış gönderim | Yeni durum `scheduled` ve `send_at`; worker her saniye zamanı geleni Gönder gibi başlatır (o anın kitlesi), iptal ve iki worker arasında tek kazanan; İstanbul saati | Kabul |
| D29 | Arayüz düzeni ve görsel sistem | Adım çubuğu, iki sütun (iş ve özet), kitle hunisi, yazarken önizleme; gönderim başlayınca dashboard üstte, kurulum katlanır; renk belirteçleri, açık ve koyu tema; liste sunucuda duruma göre süzülür | Kabul |
| D30 | Metin setleri: kullanıcının diline göre içerik ve A/B varyantları | Kampanya Türkçenin yanında İngilizce de yazılabilir; model iki seti tek çağrıda yazar, her set ayrı doğrulanır; dili İngilizce olan alıcıya İngilizce set, geri dönüş metinleri ve sistem satırları gider | Kabul |
| D31 | Akış denetimi: takılma, veri kaybı ve canlı durum | Worker döngüleri panikte ölmez; başarısız kampanya ve plan geri çekilir; dispatcher'da DB süre sınırı; bayat kural kimseyi seçmez; arayüz kaydedilmemiş düzenlemeyi ve yanlış kampanyayı korur; canlı durum veritabanına ulaşamayınca bunu söyler; kapanış kitle üretimini de keser; tekrar edilen yanıt işaretlenir | Kabul |

---

## D0 — Mimari seçeneği

- **Bağlam:** Sistem, brief'ten kitle ve içerik üretir; onaydan sonra kanal başına en fazla 100/sn ile gönderir ve durumu canlı gösterir. Bunu tekrarsız, çökmeye dayanıklı ve tek komutla kurulabilir biçimde yapmalı. Bugünkü yük:
  - sağlayıcıya saniyede en fazla 200 çağrı;
  - saniyede 1.000'in altında yazma;
  - en fazla 100 bin alıcı.
- **Seçenekler:**
  - **A — Postgres merkezli:** Veri, kuyruk, hız sınırı ve koordinasyon Postgres'te.
  - **B — Postgres + Redis:** Kuyruk (Stream), hız sınırı (Lua GCRA) ve pub/sub Redis'te; Postgres'ten Redis'e outbox ve aktarıcı.
- **Karar:** A.
- **Gerekçe:**
  - Tek kalıcı bağımlılık var.
```

#### Araç sonucu

````
# Mimari — Smart Campaign Composer

**Belge durumu:** Kabul edildi (Faz 2, 2026-11-28; D0). 2026-11-29'da §10 (teslim garantileri) eklendi. Aynı gün bağımsız tasarım incelemesinin bulgularıyla (B1–B15) §2–§6 ve §10 güncellendi; kayıt DECISIONS.md'nin sonunda. Ardından §2–§5 ve §7 genişletildi: bileşen sınırları, iki sequence diyagramı, ER diyagramıyla kısıt, indeks ve sürüm tabloları, geçiş tabloları, güvenlik sınırları ve secret'lar. Faz 3'te §2, §4.2 ve §7.4 uygulamadaki ölçümlerle düzeltildi (D16, D17). Faz 4'te (2026-11-30) uçtan uca akışla birlikte §2–§7 ve §10 uygulamaya göre güncellendi: kesin uçlar ve SSE olayları, LLM istemcisi, gönderim hattı, gönderde dondurulan kitle ve worker'da genişletme (D19–D24).

- Kararların gerekçesi ve alternatifleri: [DECISIONS.md](../DECISIONS.md) (D0–D24). Uçların kesin sözleşmesi: [api.md](api.md).
- Gereksinimler: [requirements.md](requirements.md) (R1–R61, Y1–Y25).

## 1. Özet

İki seçenek değerlendirildi:

- **A — Postgres merkezli:** Veri, kuyruk, hız sınırı durumu ve koordinasyon tek kalıcı depoda.
- **B — Postgres + Redis:** Kuyruk, hız sınırı ve canlı bildirim Redis'te.

Seçilen: **A** (D0). API ve worker aynı Go binary'sinden ayrı konteynerler olarak çalışır.

## 2. Bileşenler

Her bileşenin tek bir sorumluluğu ve dar bir sınırı var. Diyagramdaki oklar izin verilen bağlantıların tamamıdır; diyagramda olmayan bir bağlantı ağ, veritabanı rolü ya da yapılandırma düzeyinde kapalıdır. Ağ, rol ve secret ayrıntıları §7'de; gerekçesi D16'da.

```mermaid
flowchart TB
  browser["Tarayıcı<br/>Vue SPA<br/>güvenilmeyen istemci"]
  subgraph compose["docker compose projesi"]
    subgraph entry["Giriş"]
      web["web: nginx<br/>SPA ve /api proxy<br/>iş mantığı ve secret yok"]
    end
    subgraph app["Uygulama: aynı Go imajı"]
      api["api, durumsuz<br/>yaşam döngüsü, LLM,<br/>doğrulama, onay,<br/>gönder, SSE"]
      worker["worker, N replika<br/>genişletme, kiralama,<br/>render, hız slotu,<br/>gönderim, finalizer"]
    end
    subgraph data["Veri"]
      pg[("postgres<br/>public ve<br/>mock_provider şemaları")]
      seed["migrate-seed<br/>migration ve seed<br/>tek seferlik"]
    end
    subgraph fakes["Taklit dış servisler"]
      mp["mock-provider<br/>idempotent kabul,<br/>hata enjeksiyonu,<br/>inceleme API'si"]
      mllm["mock-llm<br/>Messages API taklidi<br/>durumsuz"]
    end
  end
  claude["Claude API<br/>internet"]

  browser -->|"HTTP + SSE<br/>yalnızca 127.0.0.1"| web
  web -->|"/api<br/>aynı origin"| api
  api -->|"uygulama rolü"| pg
  worker -->|"uygulama rolü"| pg
  seed -->|"migration rolü<br/>DDL"| pg
  mp -->|"mock rolü<br/>yalnızca kendi şeması"| pg
  worker -->|"HTTP +<br/>Idempotency-Key"| mp
  api -->|"key yok ya da<br/>LLM_PROVIDER=mock"| mllm
  api -->|"key var<br/>tek internet çıkışı"| claude
```

| Bileşen | Sorumluluk | Sınır | Ağ ve port |
|---|---|---|---|
| `web` (nginx + Vue SPA) | Arayüzü sunar; `/api` isteklerini aynı origin'den, SSE'yi tamponlamadan API'ye iletir. | İş mantığı ve secret yok; yalnızca `api`'ye proxy yapar. | `edge` ve `core`; host'a açık tek port, yalnızca `127.0.0.1` (port env ile değişir, R42f) |
| `api` (Go, durumsuz) | Kampanya yaşam döngüsünü yönetir: brief, LLM orkestrasyonu, segment doğrulama ve derleme, içerik doğrulama, sürümlü düzenleme, onay, gönder (durum geçişi ve kitlenin dondurulması), canlı durum (SSE). | Sağlayıcıyı çağırmaz, mesaj göndermez. SQL'i yalnızca sabit sorgular ve segment derleyicisi üretir. LLM key'ini gören ve dışarıya istek atan tek servis; çıkışı yalnızca Claude API'ye. | `core` ve `edge` (yalnızca çıkış için); port yayını yok |
| `worker` (Go, aynı imaj, N replika) | Gönderi kabul edilen kampanyanın mesaj satırlarını oluşturur (genişletme). Mesajları kiralar; izni yeniden kontrol eder, içeriği toplu render edip saklar; ardından hız slotu alır, sağlayıcıyı çağırır ve sonucu kira token'ıyla korunan bir yazımla kaydeder. Kampanyaları tamamlayan süpürmeyi (finalizer) de yürütür. | LLM'e erişmez, içerik üretmez; yalnızca onaylanan sürümü render eder. Yalnızca yapılandırılmış sağlayıcı adresine gider; ağında internet yok (R14d). | Yalnızca `core` |
| `postgres` | Tek kalıcı durum: kullanıcılar, kampanyalar ve sürümleri, gönderde dondurulan kitleler (`send_audiences`), mesajlar (aynı zamanda kuyruk), sağlayıcı denemeleri (`send_attempts`), hız sınırı satırları, idempotency kayıtları, LLM kayıtları; ayrı şemada mock-provider kayıtları. | Port yayını yok. Her bileşen kendi rolüyle bağlanır (§7.4). | Yalnızca `core` |
| `mock-provider` (Go) | SMS/e-posta sağlayıcısını taklit eder: tohumlu 5xx, 429, kabulden sonra zaman aşımı ve gecikme üretir. Anahtarla tekilleştirir, 30 sn içinde tamamlanmayan rezervasyonu düşürür ve kabulü rezervasyon token'ıyla korunan bir yazımla kaydeder. Kendi hız sınırı ve inceleme API'si var; kayıtları yeniden başlatmada kaybolmaz. | Yalnızca `mock_provider` şemasına erişir; uygulama verisini okuyamaz ve yazamaz. Hata oranları env ile ayarlanır; durum ve inceleme uçları iç ağda kalır. | Yalnızca `core` |
| `mock-llm` (Go) | Anthropic Messages API'nin istek ve SSE biçimini birebir taklit eder; kural tabanlı bir brief yorumlayıcısı içerir. Key yokken aynı Claude istemcisi buna bağlanır. | Durumsuz; veritabanına ve internete erişmez. | Yalnızca `core` |
| `migrate-seed` (tek seferlik iş) | Şemayı kurar, deterministik seed'i yükler ve her açılışta zaman damgalarını bugüne kaydırır. api ve worker bunun bitmesini bekler. | DDL yetkisi olan tek bileşen; işi bitince kapanır. | Yalnızca `core` |
| Claude API (dış) | Key varsa segment ve içerik üretir. | Yalnızca `api` çağırır; kişisel veri gönderilmez (R30d); testlerde erişilemez (D9). | İnternet |

## 3. Çekirdek akış

Uçların kesin sözleşmesi (başlıklar, gövdeler, hata kodları, SSE olayları) [api.md](api.md)'de; kararları D19'da.

1. **Brief:** `POST /api/campaigns` (`Idempotency-Key` ile) → API doğrular, kampanyayı `draft` olarak kaydeder.
2. **Segment:** `POST /api/campaigns/{id}/segment` (`If-Match`) → kampanya başına üretim kirası tek bir koşullu UPDATE'le alınır (sürüm, düzenlenebilir durum, boş kira; 120 sn). API, transaction açık tutmadan LLM'den stream'siz yapılandırılmış çıktı ister (D20). Çıktı şu sırayla işlenir:
   - Ham bayt JSON şemaya göre, ardından anlamsal olarak doğrulanır; gerekirse onarılır.
   - `status = uninterpretable` ise onarım denenmez, sürüm yazılmaz; arayüz nedeni gösterir (R2d).
   - Değerler kanonikleştirilir, kural derlenir.
   - Kanal bazında sayılır; yeni segment sürümü, sürüm ve kira token'ıyla tek bir CAS'la yazılır ve kira aynı ifadede bırakılır. Hata ya da "yorumlanamadı" sonucunda yalnızca kira bırakılır.
3. **İçerik:** `POST /api/campaigns/{id}/content` (`If-Match`; yanıt SSE, `fetch` ile okunur; D23). Kampanya başına üretim kirası alınır. Kampanyanın kitlesi yoksa kira bırakılır ve akış başlamadan 409 `SEGMENT_REQUIRED` döner. Ardından:
   - Kitlenin kanal bazında erişilebilir kişileri içindeki en uzun ad, soyad ve şehir okunur: en kötü durum bunlarla ölçülür (D22, Y4).
   - LLM stream ile çağrılır. Zarfta brief, kitle özeti, kanallar, sınırlar, değişkenlerin en uzun değerleri ve SMS altbilgisi var; kişisel veri yok. Akan JSON `jsonx.FieldStream` ile artımlı ayrıştırılır, alan parçaları `field_delta` olayı olarak iletilir.
   - Stream bitince doğrulama yapılır: şema, değişkenler, en kötü durumda sınırlar. Geçemeyen taslak `draft_discarded` olayıyla atılır. Ardından onarım ya da retry gelir; kopan akış ve akış ortasındaki hata da retry'a gider. Adım başına toplam en fazla 5 LLM çağrısı (D6).
   - Geçerli sonuç, sürüm ve kira token'ıyla CAS'lanarak tek transaction'da yeni bir içerik sürümü olarak yazılır. O anki doğruluk uyarıları da denetim için saklanır. Son olay `result` (güncel kampanya) ya da `error` olur.
   - İstemci giderse çağrı iptal edilir, `canceled` kaydı yazılır ve kira bırakılır; içerik yazılmaz (R26e).
4. **Düzenleme:** `PUT /api/campaigns/{id}/content` ve `PUT /api/campaigns/{id}/segment` (`If-Match: <kampanya sürümü>`) → aynı doğrulayıcılar → yeni ve değişmez bir sürüm.
   - Brief ve kanal seti değişiklikleri de aynı kuralla yapılır.
   - Her değişiklik `campaigns.version`'ı artırır; onaylı kampanya `draft`'a döner (D8).
   - LLM üretimleri de birer değişikliktir: sonuç yazılırken sürüm yeniden kontrol edilir; arada başka bir değişiklik olduysa sonuç atılır ve 409 döner (D13).
   - Önizleme (`GET /api/campaigns/{id}/preview?user_id=`) gönderimdeki render'ı kullanır. En kötü durumu ya da kitleden seçilen bir alıcıyı gösterir; altbilgi, kampanya bağlantısı ve abonelik satırı da eklenir (D15, D22).
5. **Onay:** `POST /api/campaigns/{id}/approve` (`If-Match`; gövde `{acks, note}`) → ayrıntıdaki `readiness` onay anında aynı kontrollerle yeniden ölçülür (D8).
   - Engeller: süren üretim; kitle ya da içerik yok; açık kanallarda ulaşılabilir kimse yok (R4e); içerik kitlenin güncel en uzun değerleri ve altbilgiyle sınırı aşıyor (Y4).
   - Kitle ve içerik uyarıları güncel brief'e göre hesaplanır ve kimlikleriyle kabul edilmiş olmalıdır; uyarı varsa gerekçe zorunludur (R12c, R13g).
   - Koşullar sağlanırsa tek CAS: `WHERE version = $v AND status = 'draft'`, süren üretim kirası yok ve sürüm kimlikleri okunanla aynı. Segment ve içerik sürümleri, kanal seti, o anki SMS altbilgisi, özet, kabuller ve gerekçe kilitlenir; `version` artmaz.
6. **Gönder:** `POST /api/campaigns/{id}/send` (`If-Match`; gövde `{}`) → tek bir transaction, ardından 202 ve kanal başına kuyruğa alınacak sayılar. Yanıt kitleyle büyümez (R14a, D24):
   - `WHERE status = 'approved' AND version = $v` (süren üretim kirası yok) ile `approved → sending`; `send_started_at` kitlenin seçildiği andır;
   - `dispatch.Freeze`: onaylanan her kanalın kitlesi aynı transaction'da liste olarak dondurulur (`send_audiences`; Y5). Sayımla aynı koşul üreticisi `send_started_at` anıyla kullanılır, adres başına en küçük kimlikli kişi alınır, adresiyle birlikte. Listeler boşsa transaction geri alınır ve 409 `AUDIENCE_EMPTY` döner, kampanya onaylı kalır (R4e).
7. **Genişletme:** Worker 200 ms'de bir `sending` olup `expanded_at`'i boş kampanyaları alır. Her kampanya kendi transaction'ında, `FOR UPDATE SKIP LOCKED` ile işlenir (`campaign.Expand`):
   - `dispatch.Enqueue`: onaylanan her kanal için dondurulan listeden `INSERT … SELECT`. Kural yeniden çalışmaz; kişi başına, gönderdeki adresiyle bir mesaj; kişiselleştirme değerlerinin anlık görüntüsü alınır, çakışmada `ON CONFLICT DO NOTHING`. Arada izni kalkan kişiyi gönderim öncesi kontrol `skipped(no_consent)` yapar (R6c);
   - ardından `expanded_at` yazılır ve commit edilir. Dashboard o ana kadar sayaçlar yerine "Mesajlar kuyruğa alınıyor…" gösterir (`expanding`). Hata veren kampanya geri alınır ve o geçişte atlanır.
8. **Dağıtım:** Worker'da kanal başına bir döngü (`internal/dispatch`; D2, D4, D24):
   - zamanı gelen en fazla 64 mesajı (düşük hızda bir kiraya sığan slot kadarını) tek bir `UPDATE … FOR UPDATE SKIP LOCKED` ile 30 sn'lik kirayla alır ve commit eder; kanal başına en fazla 128 mesaj elde tutar, son slot 250 ms'ye yaklaşınca yeni parti kiralar;
   - hazırlık: 5 kez çöken mesajı göndermez, belirsiz sonuç kuralına verir (D4); izni ve adresi yeniden okur, kalkanları `skipped(no_consent | invalid_contact)` yapar (R6c). Belirsiz denemesi olan mesaj yeniden gönderilmez, sağlayıcının kaydı karar verir: kabul edilmişse `sent`, kaydı yoksa `skipped` (D4); henüz render edilmemiş olanları onaylanan içerik, `vars`, dondurulmuş altbilgi, kampanya bağlantısı ve abonelik bağlantısıyla bir kez render edip tek toplu yazımla saklar (geri dönüş metniyle de limiti aşan `failed(render_limit)` olur, §6);
   - partinin bütün mesajları için kanalın hız sınırı satırından tek ifadeyle slot alır (boştaki kanalda ilk slot şimdiden 25 ms sonra). Slotlar veritabanı saatindedir; ifade saati okuduğu anı da döndürür ve worker slotları kendi saatine, en kısa tur süreli son ayırtmalardan ölçtüğü farkla çevirir: geç gelen yanıt partiyi kaydırmaz, bütün worker'lar slotu aynı anda kullanır (D2). Slotu kiranın bitişine sığmayan mesaj temiz bırakılır (S37);
   - her mesaj slotunu zamanlayıcıyla bekler; kanal başına en fazla 64 eşzamanlı istek açılır; istek hakkı alındıktan sonra 5 ms'den geç kalan ya da worker'ın kendi temposuna (yerel GCRA) göre erken kalan yeni slot alır. Slot ile HTTP çağrısı arasında DB işi yapılmaz. `Idempotency-Key` mesaj kimliği, gövde saklanan baytlardır;
   - sonucu D4'e göre sınıflar ve kira token'ıyla korunan tek ifadeyle yazar (`sent` / `retry` / `failed`); aynı ifade `send_attempts`'e deneme satırını ekler. SIGTERM'de gönderilmemiş kiralar sayaç artmadan bırakılır.
9. **Planlanan gönderim:** Worker her saniye, zamanı gelmiş `scheduled` kampanyaları gönder gibi başlatır: `scheduled → sending` CAS'ı ve o anın kitlesinin dondurulması tek transaction'dadır (D28). Sistem kapalıyken geçen zaman açılınca başlar; ekran planlanan ile başlama arasındaki gecikmeyi gösterir.
10. **Tamamlama:** Worker'daki finalizer her saniye, genişletilmiş ve bitmemiş mesajı kalmayan `sending` kampanyalarını CAS ile `completed` ya da `completed_with_failures` yapar. Temizlikçi her 60 sn'de 24 saatten eski idempotency kayıtlarını siler.
11. **Canlı durum:** `GET /api/campaigns/{id}/events` (EventSource + yeniden bağlanma sarmalayıcısı) → kampanya başına tek bir toplu sorgu her 500 ms'de çalışır; sıra numaralı tam anlık görüntü yalnızca değiştiyse gönderilir. Kanal başına istek/sn (`send_attempts`'ten, tekrarlar dahil; hız sınırının saydığı) ve gönderildi/sn taşır (D24).
12. **Gözlem:** api ve worker'da `/healthz`, `/readyz` ve iç ağdan `/metrics` (R22, D25). Seri listesi `docs/api.md`'de; `make metrics` ikisini basar.

**Hazırlık: brief'ten onaya**

```mermaid
sequenceDiagram
  autonumber
  actor P as Pazarlamacı
  participant W as web (SPA)
  participant A as api
  participant L as LLM (Claude ya da mock-llm)
  participant D as postgres
  P->>W: Brief yazar
  W->>A: POST /api/campaigns (Idempotency-Key)
  A->>A: Brief kontrolü<br/>10–2.000 karakter, NFC
  A->>D: draft kampanya ve idempotency kaydı<br/>tek transaction
  A-->>W: 201, kampanya ve version
  W->>A: POST /segment (If-Match)
  A->>L: Brief, şema, izinli değer listeleri<br/>kişisel veri yok
  L-->>A: segment.v1 JSON
  A->>A: Ham bayt, JSON Schema,<br/>anlamsal kurallar
  break status = uninterpretable
    A-->>W: Neden metni, sürüm yazılmaz
  end
  opt Şema ya da kural ihlali
    A->>L: Onarım isteği, hata yollarıyla
    L-->>A: Düzeltilmiş JSON
  end
  Note over A,L: Retry ve onarım dahil<br/>adım başına en fazla 5 çağrı
  A->>A: Kanonikleştir, derle<br/>parametreli SQL
  A->>D: Kanal bazında sayım<br/>segment sürümü, version artar
  A-->>W: Türkçe kural metni ve sayılar
  W->>A: POST /content (If-Match)
  A->>D: Üretim kirası (sürüm eşitse, kitle varsa)<br/>kitledeki en uzun değerler
  A-->>W: started (SSE)
  A->>L: İçerik isteği, stream<br/>brief, sınırlar, en uzun değerler
  loop Metin parçaları
    L-->>A: content_block_delta
    A-->>W: field_delta (SSE)
  end
  A->>A: Şema, değişkenler,<br/>en kötü durumda sınırlar
  opt Geçersiz taslak, kopan akış ya da akış ortasında hata
    A-->>W: draft_discarded
    A->>L: Onarım ya da retry, stream
  end
  A->>D: İçerik sürümü ve uyarılar, version artar<br/>kira bırakılır
  A-->>W: result (doğruluk uyarılarıyla)
  opt Pazarlamacı düzenler
    W->>A: PUT /segment ya da /content (If-Match)
    A->>D: Yeni sürüm, version artar
    Note over A,D: Eski If-Match ile gelen kayıt 409 alır
  end
  P->>W: Önizler, uyarıları kabul eder, onaylar
  W->>A: POST /approve (If-Match)<br/>acks, note, Idempotency-Key
  A->>D: Kitle sayımı ve en uzun<br/>değerlerle render kontrolü
  A->>D: CAS draft → approved<br/>sürümler ve kanal seti kilitlenir
  A-->>W: 200, onay kaydı (version aynı)
```

**Gönderim: onaydan sağlayıcıya ve dashboard'a**

```mermaid
sequenceDiagram
  autonumber
  participant W as web (SPA)
  participant A as api
  participant D as postgres
  participant K as worker (N replika)
  participant S as mock-provider
  Note over W: Pazarlamacı Gönder'e basar
  W->>A: POST /send (If-Match, Idempotency-Key)
  A->>D: CAS approved → sending<br/>kitle listesi dondurulur<br/>idempotency kaydı
  alt Ulaşılabilir kimse yok
    A->>D: ROLLBACK
    A-->>W: 409, erişilebilir kitle yok
  else Kitle var
    A->>D: COMMIT
    A-->>W: 202, kuyruğa alınacak sayılar
  end
  K->>D: Genişletme (SKIP LOCKED)<br/>INSERT … SELECT mesajlar<br/>expanded_at
  par Canlı durum
    W->>A: GET /events (EventSource)
    loop Her 500 ms
      A->>D: Tek toplu sayım sorgusu
      A-->>W: Tam anlık görüntü<br/>sıra numaralı, değiştiyse
    end
  and Dağıtım
    loop Her worker döngüsü
      K->>D: Kirala (SKIP LOCKED, kira 30 sn)
      K->>D: İzin kontrolü<br/>toplu render ve saklama
      K->>D: Slot ayırt (GCRA)
      Note over K,S: Slot ile HTTP arasında DB işi yok
      K->>S: POST mesaj<br/>Idempotency-Key, aynı baytlar
      alt Kabul ya da önceki kabulün tekrarı
        S-->>K: 200 ve sağlayıcı kimliği
        K->>D: sent ve deneme kaydı, kira token'ıyla
````

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -rnE \"(Millisecond|time\\.Second|time\\.Minute|time\\.Hour)\" --include=*.go dispatch worker campaign live idem mockprovider api llm config 2>/dev/null | grep -v _test.go | head -120"
}
```

#### Araç sonucu

```
(eval):1: no matches found: --include=*.go
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -rnE \"Millisecond|time\\.Second|time\\.Minute|time\\.Hour\" dispatch worker campaign live idem mockprovider api llm config | grep -v _test.go | head -150"
}
```

#### Araç sonucu

```
dispatch/results.go:80:		f.Latency.Milliseconds(), httpStatus, nullable(f.Outcome), nullable(f.ProviderCode), sources(a)).Scan(&n)
dispatch/ratelimit.go:31:		return time.Second
dispatch/ratelimit.go:67:const slotLead = 25 * time.Millisecond
dispatch/ratelimit.go:69:func seconds(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }
dispatch/dispatcher.go:49:		Rate: 90, Batch: 64, MaxOutstanding: 128, Senders: 64, Lead: 250 * time.Millisecond, Poll: 250 * time.Millisecond,
dispatch/dispatcher.go:50:		LateTolerance: 5 * time.Millisecond, Lease: 30 * time.Second, ProviderTimeout: 5 * time.Second,
dispatch/dispatcher.go:51:		BackoffBase: 2 * time.Second, BackoffCap: 60 * time.Second, MaxAttempts: 6, MaxWait: 5 * time.Minute,
dispatch/dispatcher.go:52:		Drain: 10 * time.Second, DBTimeout: 10 * time.Second,
dispatch/dispatcher.go:118:			sleep(ctx, 5*time.Millisecond)
dispatch/dispatcher.go:166:	return 10 * time.Second
dispatch/dispatcher.go:180:	lctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
dispatch/dispatcher.go:437:	return !slot.Add(2*timeout + time.Second).After(leaseEnd)
dispatch/dispatcher.go:444:	room := cfg.Lease - 2*cfg.ProviderTimeout - time.Second - cfg.Lead
dispatch/dispatcher.go:459:		actx, cancel := context.WithTimeout(ctx, min(c.dbTimeout(), max(time.Until(until), time.Second)))
dispatch/dispatcher.go:483:		t := time.NewTimer(100 * time.Millisecond)
dispatch/dispatcher.go:512:	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
dispatch/clock.go:32:	clockWindow = 30 * time.Second
dispatch/clock.go:33:	clockSlack  = 20 * time.Millisecond // drift and rounding a disagreement may show without a jump
worker/run.go:27:		expandEvery = 200 * time.Millisecond
worker/run.go:30:		finalizeEvery = time.Second
worker/run.go:33:		sweepEvery = time.Minute
worker/run.go:85:			if _, err := idem.Sweep(ctx, d.DB, 24*time.Hour); err != nil && ctx.Err() == nil {
campaign/generate.go:21:const cleanupTimeout = 5 * time.Second
campaign/repo.go:360:		a.Model, nullable(a.ServedModel), a.FallbackUsed, a.Effort, a.Stream, a.Latency.Milliseconds(),
campaign/repo.go:376:	return a.FirstEvent.Milliseconds()
campaign/backoff.go:26:	backoffFirst = time.Second
campaign/backoff.go:27:	backoffMax   = 5 * time.Minute
campaign/schedule.go:24:	ScheduleMinLead = time.Minute
campaign/schedule.go:26:	ScheduleMaxAhead = 30 * 24 * time.Hour
campaign/schedule.go:40:	sendAt = sendAt.Truncate(time.Second)
campaign/expand.go:66:		rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
api/gate.go:63:				"status", rec.status, "duration_ms", time.Since(start).Milliseconds())
mockprovider/mockprovider.go:121:	cut := now.Add(-time.Second)
mockprovider/mockprovider.go:143:		d.Config.StaleAfter = 30 * time.Second
mockprovider/mockprovider.go:146:		d.Config.HoldMax = 10 * time.Second
mockprovider/mockprovider.go:389:		return strconv.Itoa(int((d + time.Second - 1) / time.Second))
api/ratelimit.go:35:	return &clientLimiter{interval: time.Minute / time.Duration(perMinute), burst: perMinute, tat: map[string]time.Time{}}
api/ratelimit.go:73:	if now.Sub(l.lastSweep) < time.Minute {
api/ratelimit.go:118:		if time.Since(fetched) > 30*time.Second {
api/ratelimit.go:119:			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
api/campaigns.go:395:const heartbeat = 15 * time.Second
api/api.go:75:		interval = 500 * time.Millisecond
api/content.go:46:const writeTimeout = 10 * time.Second
api/content.go:65:	o.events <- sseEvent{"attempt", map[string]any{"n": n, "kind": kind, "wait_ms": wait.Milliseconds()}}
llm/runner.go:55:	DefaultCallTimeout = 30 * time.Second
llm/runner.go:56:	DefaultStepTimeout = 100 * time.Second
llm/runner.go:64:const RecordTimeout = 5 * time.Second
llm/runner.go:90:var DefaultStreamTimers = StreamTimers{FirstActivity: 20 * time.Second, Idle: 15 * time.Second, Total: 90 * time.Second}
llm/runner.go:446:const retryAfterLimit = time.Hour
llm/runner.go:453:	if d, ok := digits(h.Get("Retry-After-Ms"), time.Millisecond); ok {
llm/runner.go:457:	if d, ok := digits(v, time.Second); ok {
llm/runner.go:490:	base := time.Second << (n - 1)
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -nE 'Name: *\"|Default: ' config/config.go | paste - - | head -80; sed -n 30,70p dispatch/dispatcher.go"
}
```

#### Araç sonucu

```
50:	{Name: "LOG_LEVEL", Default: "info", Services: []Service{API, Worker, MigrateSeed, MockProvider, MockLLM}, Description: "Log level: debug, info, warn or error."},	51:	{Name: "LLM_PROVIDER", Default: "auto", Services: []Service{API}, Description: "auto (Claude when ANTHROPIC_API_KEY is set, otherwise the mock), mock, or claude."},
52:	{Name: "ANTHROPIC_API_KEY", Default: "", Secret: true, Services: []Service{API}, Description: "Claude API key; empty means the mock LLM is used."},	53:	{Name: "LLM_MODEL", Default: "claude-opus-5-5", Services: []Service{API}, Description: "Claude model id (R28c)."},
54:	{Name: "LLM_EFFORT", Default: "low", Services: []Service{API}, Description: "Effort sent with every LLM request: low, medium, high, xhigh or max."},	55:	{Name: "LLM_REFUSAL_FALLBACK", Default: "off", Services: []Service{API}, Description: "off: a refusal ends the step; on: a refused request is answered by a fallback model (beta field, never tried against the real API; turn on only with a key and make smoke-live)."},
56:	{Name: "MOCK_LLM_SCENARIO", Default: "ok", Services: []Service{MockLLM}, Description: "Default mock-llm scenario; a brief can pick another with [mock:<name>]."},	57:	{Name: "MOCK_LLM_CHUNK_DELAY_MS", Default: "80", Services: []Service{MockLLM}, Description: "Delay between the streamed chunks of mock-llm, in milliseconds."},
58:	{Name: "SMS_FOOTER", Default: "", Services: []Service{API}, Description: "Fixed SMS footer (e.g. an opt-out text); it counts toward the 160 limit (Y25)."},	59:	{Name: "PUBLIC_BASE_URL", Default: "http://127.0.0.1:8088", Services: []Service{API, Worker}, Description: "Base URL of the links in messages (the unsubscribe page, D15)."},
60:	{Name: "UNSUBSCRIBE_HMAC_KEY", Default: "demo-only-unsubscribe-key", Secret: true, Services: []Service{API, Worker}, Description: "Key of the unsubscribe link tokens: HMAC of the message id (D15)."},	61:	{Name: "SEND_RATE_PER_SECOND", Default: "90", Services: []Service{API, Worker}, Description: "Messages per second per channel the worker sends at most (D2, R15d); 1 to 100."},
62:	{Name: "LLM_RATE_PER_MINUTE", Default: "10", Services: []Service{API}, Description: "LLM generations (audience or content) one client may start per minute (R36g); 0: no limit."},	63:	{Name: "MOCK_PROVIDER_5XX_PERCENT", Default: "5", Services: []Service{MockProvider}, Description: "Share of requests the mock provider answers with 503, in percent (R18f)."},
64:	{Name: "MOCK_PROVIDER_429_PERCENT", Default: "3", Services: []Service{MockProvider}, Description: "Share of requests the mock provider answers with an injected 429 and Retry-After, in percent (R18f)."},	65:	{Name: "MOCK_PROVIDER_TIMEOUT_PERCENT", Default: "1", Services: []Service{MockProvider}, Description: "Share of requests the mock provider accepts but answers too late, in percent (R18f)."},
66:	{Name: "MOCK_PROVIDER_LATENCY_MS", Default: "50-500", Services: []Service{MockProvider}, Description: "Response latency range of the mock provider in milliseconds, min-max (R18f)."},	67:	{Name: "MOCK_PROVIDER_RATE_LIMIT", Default: "100", Services: []Service{MockProvider}, Description: "The mock provider's own limit per channel in any 1 s window; above it it answers 429 (R18b)."},
68:	{Name: "MOCK_PROVIDER_SEED", Default: "20261128", Services: []Service{MockProvider}, Description: "Seed of the mock provider's deterministic fault decisions (R18c)."},	69:	{Name: "APP_DB_PASSWORD", Default: "demo-only-app-password", Secret: true, Services: []Service{API, Worker, MigrateSeed}, Description: "Password of the scc_app database role."},
70:	{Name: "MOCK_DB_PASSWORD", Default: "demo-only-mock-password", Secret: true, Services: []Service{MockProvider, MigrateSeed}, Description: "Password of the scc_mock database role."},	71:	{Name: "MIGRATOR_DB_PASSWORD", Default: "demo-only-migrator-password", Secret: true, Services: []Service{MigrateSeed}, Description: "Password of the scc_migrator admin role; Postgres applies it only when the volume is created."},
72:	{Name: "SEED_USERS", Default: "5000", Services: []Service{MigrateSeed}, Description: "Number of seed users."},	73:	{Name: "WEB_PORT", Default: "8088", ComposeOnly: true, Description: "Host port of the web UI, bound to 127.0.0.1."},
74:	{Name: "SCC_TEST_DATABASE_URL", Default: "", Secret: true, Services: []Service{Tests}, Description: "Admin URL of the test Postgres maintenance database."},	75:	{Name: "SCC_TEST_SANDBOX", Default: "", Services: []Service{Tests}, Description: "Set to 1 inside the offline test sandbox; database tests then fail instead of skipping."},
	ProviderTimeout time.Duration
	BackoffBase     time.Duration
	BackoffCap      time.Duration
	MaxAttempts     int
	MaxWait         time.Duration // since the first attempt (K1)
	Drain           time.Duration // SIGTERM budget (R35a)
	// DBTimeout bounds one database call of a round (prepare, slots, one
	// try of a result write): a database that hangs without answering does
	// not stop the channel (audit, group 1). Zero means 10 s.
	DBTimeout time.Duration
	Render    RenderConfig
	// Reserve replaces Reserve in tests (a reservation reply that comes back
	// late); nil means Reserve.
	Reserve ReserveFunc
}

// DefaultConfig is the configuration of compose (D1, D2, D4).
func DefaultConfig() Config {
	return Config{
		Rate: 90, Batch: 64, MaxOutstanding: 128, Senders: 64, Lead: 250 * time.Millisecond, Poll: 250 * time.Millisecond,
		LateTolerance: 5 * time.Millisecond, Lease: 30 * time.Second, ProviderTimeout: 5 * time.Second,
		BackoffBase: 2 * time.Second, BackoffCap: 60 * time.Second, MaxAttempts: 6, MaxWait: 5 * time.Minute,
		Drain: 10 * time.Second, DBTimeout: 10 * time.Second,
	}
}

// Deps are the dispatcher's dependencies: a small pool for leasing and slots,
// a larger one for result writes (D2).
type Deps struct {
	Log      *slog.Logger
	Control  *pgxpool.Pool
	Results  *pgxpool.Pool
	Provider *provider.Client
	Config   Config
	// Metrics counts committed results (nil: none).
	Metrics *metrics.Send
}

// Dispatcher sends the queued messages of every channel.
type Dispatcher struct {
	d     Deps
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 200,420p docs/architecture.md"
}
```

#### Araç sonucu

````
        K->>D: sent ve deneme kaydı, kira token'ıyla
      else Geçici ya da belirsiz sonuç
        S-->>K: 5xx, 429, 409, bağlantı hatası<br/>ya da zaman aşımı
        K->>D: retry ve deneme kaydı<br/>next_attempt_at = app_now() + max(backoff, Retry-After)
      else Kalıcı hata
        S-->>K: 400 ya da 422
        K->>D: failed ve deneme kaydı<br/>rejected ya da payload_mismatch
      end
      opt Denemeler bitti ve en az biri belirsizdi
        K->>S: Anahtar sorgusu
        S-->>K: Kabul edildi, kayıt yok<br/>ya da işleniyor
        K->>D: sent, failed(exhausted)<br/>ya da failed(outcome_unknown)
      end
    end
  and Tamamlama
    loop Finalizer, her saniye
      K->>D: Bitmemiş mesajı kalmayan<br/>kampanyayı CAS ile tamamla
    end
  end
```

## 4. Veri modeli taslağı

Bu bir taslaktır; ad ve tipler kod fazında migration'larla kesinleşir. Kimlikler `uuid` (seed tablolarında `bigint`), zaman damgaları `timestamptz`. Zamana bağlı her yazım ve karşılaştırma `app_now()` ile yapılır (D9).

### 4.1 İlişkiler

Diyagram `public` şemasındaki tabloları ve anahtar alanları gösterir; alanların tamamı 4.2'de.

```mermaid
erDiagram
  cities ||--o{ users : "şehir"
  users ||--o{ user_events : "olay"
  users ||--o{ messages : "alıcı"
  campaigns ||--o{ segment_versions : "segment sürümü"
  campaigns ||--o{ content_versions : "içerik sürümü"
  campaigns ||--o{ messages : "mesaj"
  campaigns ||--o{ llm_calls : "LLM kaydı"
  campaigns ||--o{ send_audiences : "dondurulan kitle"
  messages ||--o{ send_attempts : "deneme"
  campaigns {
    uuid id PK
    text status
    int version "her değişiklikte artar"
    uuid segment_version_id FK "güncel"
    uuid content_version_id FK "güncel"
    int approved_version "onaylanan sürüm"
    text approved_digest
    uuid gen_lease_token "üretim kirası"
  }
  segment_versions {
    uuid id PK
    uuid campaign_id FK
    int seq "kampanya içinde sıra"
    jsonb rule "segment.v1"
    text source "llm ya da human"
  }
  content_versions {
    uuid id PK
    uuid campaign_id FK
    int seq "kampanya içinde sıra"
    text sms_text
    text email_subject
    text email_body
    text digest
  }
  messages {
    uuid id PK "UUIDv5, Idempotency-Key"
    uuid campaign_id FK
    bigint user_id FK
    text channel
    text address_norm
    text status
    timestamptz next_attempt_at
    uuid lease_token "kira token'ı"
    smallint attempts
    smallint crash_count
  }
  users {
    bigint id PK
    text city_code FK
    text email_norm
    text phone_e164
    bool sms_consent "NULL izin yok demek"
    bool email_consent
  }
  user_events {
    bigint id PK
    bigint user_id FK
    text type "cart_add ya da purchase"
    timestamptz occurred_at
  }
  cities {
    text code PK
    text display
  }
  llm_calls {
    uuid id PK
    uuid campaign_id FK
    text step
    text prompt_version
    text outcome
  }
  send_audiences {
    uuid campaign_id PK
    text channel PK
    bigint_array user_ids
    text_array addresses
  }
  send_attempts {
    uuid message_id PK "messages.id"
    int attempt PK
    text channel
    timestamptz started_at
    text outcome
  }
  rate_limits {
    text channel PK
    timestamptz tat "GCRA"
  }
  idempotency_keys {
    text scope PK
    text key PK
    bytea request_hash
    jsonb response_body
  }
```

### 4.2 Tablolar

| Tablo | Amaç | Alanlar (taslak) |
|---|---|---|
| `campaigns` | Kampanya, güncel sürümler, onay kaydı | `id`, `brief`, `channels` (kanal seti), `cta_url`, `status`, `version`, `segment_version_id`, `content_version_id`. Onay: `approved_version`, `approved_segment_version_id`, `approved_content_version_id`, `approved_channels`, `approved_sms_footer` (altbilgi onayda dondurulur; worker onaylananı render eder), `approved_digest` (brief, kanal seti, kampanya bağlantısı, SMS altbilgisi, sürüm kimlikleri ve içerik özetinin özeti; onay kaydının parçası), `accepted_warnings`, `approved_by`, `approved_at`, `approval_note`. Üretim kirası: `gen_lease_token`, `gen_lease_until`. `content_languages` (kampanyanın yazıldığı diller), `ab_test` (her dilde ikinci set; D30). `send_started_at`, `expanded_at` (worker mesajları oluşturunca; D24), `completed_at`, `created_at`, `updated_at` |
| `segment_versions` | Değişmez segment sürümleri | `id`, `campaign_id`, `seq`, `rule` (`segment.v1`), `source` (`llm` ya da `human`), `llm_call_id`, `counts` (kanal bazında erişilebilir ve hariç sayılar), `warnings`, `created_at` |
| `content_versions` | Değişmez içerik sürümleri | `id`, `campaign_id`, `seq`, `sms_text`, `email_subject`, `email_body` (Türkçe set), `variants` (diğer setler, ör. İngilizce; D30), `source`, `llm_call_id`, `warnings`, `digest` (SHA-256, bütün setler), `created_at` |
| `messages` | Gönderim birimi ve kuyruk | Kimlik: `id` (SQL'deki `message_id()` ile UUIDv5; aynı zamanda `Idempotency-Key`), `campaign_id`, `user_id`, `channel`, `address_norm`. İçerik: `content_version_id`, `variant` (alıcının aldığı metin seti, genişletmede seçilir; D30), `vars` (kişiselleştirme anlık görüntüsü), `rendered` (abonelikten çıkma bağlantısı dahil; token mesaj kimliğinden HMAC ile türetilir, ayrı saklanmaz). Kuyruk: `status`, `next_attempt_at`, `lease_token`, `attempts`, `crash_count`, `first_attempt_at`, `ambiguous`. Sonuç: `reason`, `provider_message_id`, `last_error`, `sent_at` |
| `send_attempts` | Sağlayıcıya giden her istek (R17d, D24) | `message_id`, `attempt` (1–6; `message_id` ile birlikte birincil anahtar), `campaign_id`, `channel`, `started_at` (isteğin başlıklarının yazıldığı an, uygulama saatinde; D24), `latency_ms`, `http_status`, `outcome` (`accepted`, `replayed`, `retryable`, `ambiguous`, `rejected`, `payload_mismatch`), `provider_code`, `created_at`. Sonuç yazımıyla aynı ifadede, yalnızca token'lı yazım bir satır değiştirirse eklenir |
| `send_audiences` | Gönderde dondurulan kitle (Y5, D24) | `campaign_id`, `channel` (ikisi birincil anahtar), `user_ids`, `addresses` (aynı uzunlukta), `created_at`. Gönder yazar, genişletme okur; yalnızca INSERT |
| `rate_limits` | Kanal başına GCRA durumu (D2) | `channel`, `tat` (teorik varış zamanı); hız env'den |
| `idempotency_keys` | Tekrarlanan isteğin kayıtlı yanıtı (D13) | `scope`, `key`, `request_hash`, `response_status` (yalnızca 2xx), `response_headers`, `response_body` (bayt olarak), `created_at` |
| `llm_calls` | Her LLM çağrısının kaydı (R32) | `id`, `campaign_id`, `step`, `run_id`, `attempt` (adım içinde 1–5), `kind` (`initial`, `retry`, `repair`), `provider`, `prompt_version`, `model`, `served_model` ve `fallback_used` (refusal fallback), `effort`, `stream`, `latency_ms`, `first_event_ms`, `http_status`, `input_tokens`, `output_tokens`, `stop_reason`, `refusal_category`, `outcome`, `error_code`, `validation_errors`, `raw_output` (64 KiB ile sınırlı), `created_at`. Key ve istek başlıkları saklanmaz |
| `users` | Seed alıcıları (D11) | `id`, `first_name`, `last_name`, `email`, `email_norm`, `phone_raw`, `phone_e164`, `city_code`, `language`, `sms_consent`, `email_consent`, `created_at` |
| `user_events` | Sepete ekleme ve satın alma olayları | `id`, `user_id`, `type` (`cart_add` ya da `purchase`), `occurred_at` |
| `cities` | Kanonik şehir listesi | `code`, `display`, `aliases` |
| `seed_meta` | Seed sürümü ve zaman kaydırma çapası | Tek satır: `version`, `seed`, `user_count`, `anchor_at`, `loaded_at` |
| `clock.app_clock` | Test saati (D9); ayrı `clock` şemasında, uygulama ve mock rolü okuyabilir | Tek satır: `skew` (üretimde 0). `clock.app_now()` = `now()` + `skew` |
| `mock_provider.reservations` | Sağlayıcının anahtar kaydı (D3) | `key`, `channel`, `reservation_token`, `reserved_at`, `status` (`processing` ya da `accepted`), `payload_hash`, `to_address`, `payload`, `provider_message_id`, `accepted_at` |
| `mock_provider.request_log` | Sağlayıcıya gelen her istek | `id`, `key`, `channel`, `attempt` (anahtarın kaçıncı isteği), `received_at` (isteğin vardığı an, uygulama saatinde; bağlantı beklemesi eklenmez, D24), `outcome`. Sağlayıcının kendi hız sınırı `rate_limited`, bilerek ürettiği hatalar `fault_429` ve `fault_5xx` olarak ayrı yazılır (D24) |

**CHECK kısıtları** (değişmezlerin veritabanındaki karşılığı):

- `campaigns`:
  - `status` yalnızca tanımlı beş durumdan biri; `version > 0`.
  - `channels` boş değil ve yalnızca `sms`, `email` içerir; `cta_url` NULL ya da `https://` ile başlar.
  - `(status = 'draft') = (approved_at IS NULL)`: onay kaydı olmayan kampanya gönderime geçemez (R13).
  - Onay alanları ya hep birlikte dolu ya hep boş; üretim kirasının token'ı ile süresi birlikte; `send_started_at` yalnızca gönderim başlamışsa, `completed_at` yalnızca bitmişse dolu. `expanded_at` yalnızca gönderim başlamışsa dolu; tamamlanmış kampanyada zorunlu.
  - Kampanya yalnızca kendi sürümlerine işaret eder: `(id, sürüm kimliği)` yabancı anahtarları `DEFERRABLE`, böylece CAS ile sürüm eklemesi aynı transaction'da her sırayla yapılabilir.
- `messages`:
  - `status` ve `reason` tanımlı listelerden; `(status IN ('failed', 'skipped')) = (reason IS NOT NULL)`.
  - `(status = 'in_flight') = (lease_token IS NOT NULL)`: kira token'ı yalnızca kiralı mesajda bulunur.
  - `attempts` 0–6, `crash_count` 0–5; `address_norm` NOT NULL (NULL adres kuyruğa girmez, §6).
  - `sent` ⇔ `sent_at` ve sağlayıcı kimliği dolu; `rendered` doluysa kanalın alanlarını içerir.
- `segment_versions`: `rule->>'status' = 'ok'`; yorumlanamayan sonuç sürüm olmaz (D5).
- `content_versions`: `email_body` en fazla 5.000 karakter (R9b). 160 ve 80 limitleri kişiselleştirmeye bağlı olduğu için Go'da, render edilmiş metne uygulanır.
- `users`: `language IN ('tr', 'en')`.

### 4.3 Tekil kısıtlar ve indeksler

| Tablo | Kısıt ya da indeks | Tür | Neden |
|---|---|---|---|
| `messages` | `id` = UUIDv5(kampanya, kanal, alıcı) | Birincil anahtar | Satır yeniden oluşturulsa da idempotency anahtarı aynı kalır (S39) |
| `messages` | (`campaign_id`, `channel`, `user_id`) | Tekil | Kampanya ve kanal başına kişiye tek mesaj (R16a, S3) |
| `messages` | (`campaign_id`, `channel`, `address_norm`) | Tekil | Aynı adrese tek mesaj; ortak telefon ve e-posta (Y8, S11) |
| `messages` | (`channel`, `next_attempt_at`) WHERE `status` IN (`pending`, `retry`, `in_flight`) | Kısmi indeks | Kiralama sorgusu. `app_now()` `STABLE` olduğu için indeks koşulunda kullanılabilir (D1, D9) |
| `messages` | (`campaign_id`) WHERE `status` IN (`pending`, `retry`, `in_flight`) | Kısmi indeks | Finalizer'ın "bitmemiş mesaj kaldı mı" kontrolü |
| `segment_versions`, `content_versions` | (`campaign_id`, `seq`) | Tekil | Sürüm numarası kampanya içinde tekil |
| `idempotency_keys` | (`scope`, `key`) | Birincil anahtar | Tekrarlanan istek aynı yanıtı alır; eşzamanlı ikinci istek ilkinin commit'ini bekler (D13, S1) |
| `idempotency_keys` | `created_at` | İndeks | 24 saatlik temizlik |
| `send_attempts` | (`campaign_id`, `started_at`), (`channel`, `started_at`) | İndeks | Dashboard'un istek/sn'si; kanal başına deneme sayıları (D24) |
| `campaigns` | (`created_at` DESC, `id` DESC) | İndeks | Kampanya listesi, imleçle sayfalama |
| `campaigns` | `id` WHERE `status = 'sending'` | Kısmi indeks | Finalizer'ın gönderilen kampanyaları |
| `campaigns` | `send_started_at` WHERE `status = 'sending'` AND `expanded_at IS NULL` | Kısmi indeks | Genişletilecek kampanyalar, eskiden yeniye (D24) |
| `rate_limits` | `channel` | Birincil anahtar | Kanal başına tek GCRA satırı (D2) |
| `user_events` | (`user_id`, `type`, `occurred_at`) | İndeks | "Son N günde" koşulları (D5) |
| `users` | `city_code` | İndeks | Şehir koşulu |
| `llm_calls` | (`campaign_id`, `created_at`) | İndeks | Kampanya detayındaki LLM kayıtları (R32) |
| `mock_provider.reservations` | `key` | Birincil anahtar | Sağlayıcıda anahtar başına tek kabul (D3) |
| `mock_provider.reservations` | (`channel`, `accepted_at`) WHERE `status = 'accepted'` | Kısmi indeks | İnceleme ucu ve send-check'in kabul sayıları |
| `mock_provider.request_log` | (`channel`, `received_at`) | İndeks | Saniyelik histogram ve hız çapraz kontrolü (R15a, R18e) |
| `mock_provider.request_log` | `key` | İndeks | Anahtarın deneme sırası |

- Postgres yabancı anahtarlar için kendiliğinden indeks açmaz; burada yalnızca bir sorgunun ya da garantinin gerektirdiği indeksler var.
- Dashboard sayımı (R20c) `messages` tekil indeksinin `campaign_id` önekini kullanır; büyük ölçekte `campaign_stats` sayaçlarına geçilir (§9).
- `users` tablosunda e-posta ve telefon tekil değildir: seed bilerek ortak telefon ve yalnızca harf büyüklüğü farklı e-postalar içerir (D11). Tekilleştirme mesaj düzeyinde yapılır.

### 4.4 Sürüm ve eşzamanlılık alanları

| Alan | Tablo | Ne zaman değişir | Kim kontrol eder | Neyi önler |
|---|---|---|---|---|
| `version` | `campaigns` | Brief, kanal seti, kampanya bağlantısı, segment ya da içerik değişince (LLM üretimi dahil) artar; onay ve gönder artırmaz | `If-Match`; onay ve gönder CAS'ı (`WHERE version = $v`) | Sessiz ezilme; onaylanmamış içeriğin gitmesi (S5–S7) |
| `approved_version`, `approved_digest`, `approved_content_version_id` | `campaigns` | Onayda yazılır, düzenlemede silinir | Gönder CAS'ı sürümle (`If-Match`); genişletme ve render yalnızca `approved_content_version_id`'yi kullanır (R13d). Özet yalnızca onay kaydıdır (R13e), hiçbir adım okumaz | Onaylanandan farklı içeriğin gitmesi |
| `seq` | `segment_versions`, `content_versions` | Her yeni sürümde, kampanya içinde | Arayüz ve onay kaydı | Hangi sürümün onaylandığının belirsiz kalması |
| `gen_lease_token`, `gen_lease_until` | `campaigns` | Üretim başında alınır, bitince bırakılır | İkinci üretim isteği 409 alır (R33d) | Aynı anda iki LLM üretimi |
| `lease_token`, `next_attempt_at` | `messages` | Her kiralamada yeni token | Sonuç yazımı `WHERE lease_token = $t` | Zombi worker'ın sonucu ezmesi (S15) |
| `attempts`, `crash_count` | `messages` | Sınıflandırılmış sonuçta ya da kira dolumunda | Worker | Sonsuz retry; zehirli mesaj döngüsü (D1, D4) |
| `reservation_token` | `mock_provider.reservations` | Her rezervasyonda | Kabul yazımı `WHERE reservation_token = $t` | Geç kabulün ikinci kabul olması (S30) |
| `tat` | `rate_limits` | Her slot ayırtmada | GCRA ifadesi | Kanal başına 100/sn'nin aşılması (R15) |
| (`scope`, `key`) | `idempotency_keys` | İstek başına | API | Tekrarlanan isteğin ikinci etkisi (S1) |

**Değişmezlik:** `segment_versions`, `content_versions`, `llm_calls`, `send_attempts` ve `send_audiences` yalnızca INSERT alır; uygulama rolünün bu tablolarda UPDATE ve DELETE yetkisi yoktur. `messages.rendered` bir kez yazılır (`WHERE rendered IS NULL`) ve her denemede aynı baytlar gönderilir (D3).

## 5. Durum makineleri

Ayrıntılar: D8. Geçişler tek bir Go tablosunda tanımlıdır; tabloda olmayan her geçiş güncel durumla birlikte 409 döner ve durum değişmez (R34b).

**Kampanya**

```mermaid
stateDiagram-v2
  [*] --> draft: oluştur
  draft --> draft: düzenle ya da üret, version artar
````

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal/migrations && ls; grep -n -iE \"status|CHECK|reason|outcome|attempts|crash_count|send_at|scheduled\" *.sql | grep -v \"^.*--\" | head -120"
}
```

#### Araç sonucu

```
00001_schemas_and_clock.sql
00002_seed_tables.sql
00003_campaigns_and_queue.sql
00004_mock_provider.sql
00005_send_attempts.sql
00006_send_expansion.sql
00007_send_audiences.sql
00008_scheduled_send.sql
00009_content_languages.sql
00010_ab_test.sql
migrations.go
migrations_test.go
00004_mock_provider.sql:6:    key                 text PRIMARY KEY CHECK (char_length(key) BETWEEN 1 AND 128),
00004_mock_provider.sql:7:    channel             text NOT NULL CHECK (channel IN ('sms', 'email')),
00004_mock_provider.sql:8:    payload_hash        bytea NOT NULL CHECK (octet_length(payload_hash) = 32),
00004_mock_provider.sql:10:    status              text NOT NULL CHECK (status IN ('processing', 'accepted')),
00004_mock_provider.sql:16:    CHECK ((status = 'accepted') = (accepted_at IS NOT NULL AND provider_message_id IS NOT NULL))
00004_mock_provider.sql:18:CREATE INDEX reservations_accepted_idx ON mock_provider.reservations (channel, accepted_at) WHERE status = 'accepted';
00004_mock_provider.sql:25:    channel     text NOT NULL CHECK (channel IN ('sms', 'email')),
00004_mock_provider.sql:26:    attempt     integer NOT NULL CHECK (attempt > 0),
00004_mock_provider.sql:28:    outcome     text NOT NULL CHECK (outcome IN ('accepted', 'replayed', 'in_progress', 'payload_mismatch',
00002_seed_tables.sql:21:    language      text NOT NULL CHECK (language IN ('tr', 'en')),
00002_seed_tables.sql:31:    type        text NOT NULL CHECK (type IN ('cart_add', 'purchase')),
00002_seed_tables.sql:39:    id         smallint PRIMARY KEY DEFAULT 1 CHECK (id = 1),
00003_campaigns_and_queue.sql:21:    brief                       text NOT NULL CHECK (char_length(brief) BETWEEN 10 AND 2000),
00003_campaigns_and_queue.sql:23:                                CHECK (channels IN ('{sms}'::text[], '{email}'::text[], '{sms,email}'::text[])),
00003_campaigns_and_queue.sql:24:    cta_url                     text CHECK (cta_url IS NULL OR (cta_url LIKE 'https://%' AND char_length(cta_url) <= 500)),
00003_campaigns_and_queue.sql:25:    status                      text NOT NULL
00003_campaigns_and_queue.sql:26:                                CHECK (status IN ('draft', 'approved', 'sending', 'completed', 'completed_with_failures')),
00003_campaigns_and_queue.sql:27:    version                     integer NOT NULL CHECK (version > 0),
00003_campaigns_and_queue.sql:36:    approved_digest             text CHECK (approved_digest ~ '^[0-9a-f]{64}$'),
00003_campaigns_and_queue.sql:40:    approval_note               text CHECK (char_length(approval_note) <= 500),
00003_campaigns_and_queue.sql:48:    CHECK ((status = 'draft') = (approved_at IS NULL)),
00003_campaigns_and_queue.sql:49:    CHECK (num_nulls(approved_at, approved_version, approved_segment_version_id, approved_content_version_id,
00003_campaigns_and_queue.sql:51:    CHECK ((gen_lease_token IS NULL) = (gen_lease_until IS NULL)),
00003_campaigns_and_queue.sql:52:    CHECK ((status IN ('sending', 'completed', 'completed_with_failures')) = (send_started_at IS NOT NULL)),
00003_campaigns_and_queue.sql:53:    CHECK ((status IN ('completed', 'completed_with_failures')) = (completed_at IS NOT NULL))
00003_campaigns_and_queue.sql:56:CREATE INDEX campaigns_sending_idx ON campaigns (id) WHERE status = 'sending';
00003_campaigns_and_queue.sql:61:    step              text NOT NULL CHECK (step IN ('segment', 'content')),
00003_campaigns_and_queue.sql:63:    attempt           smallint NOT NULL CHECK (attempt BETWEEN 1 AND 5),
00003_campaigns_and_queue.sql:64:    kind              text NOT NULL CHECK (kind IN ('initial', 'retry', 'repair')),
00003_campaigns_and_queue.sql:65:    provider          text NOT NULL CHECK (provider IN ('mock', 'claude')),
00003_campaigns_and_queue.sql:72:    latency_ms        integer NOT NULL CHECK (latency_ms >= 0),
00003_campaigns_and_queue.sql:73:    first_event_ms    integer CHECK (first_event_ms >= 0),
00003_campaigns_and_queue.sql:74:    http_status       smallint,
00003_campaigns_and_queue.sql:77:    stop_reason       text,
00003_campaigns_and_queue.sql:79:    outcome           text NOT NULL CHECK (outcome IN ('valid', 'invalid', 'uninterpretable', 'refusal', 'max_tokens',
00003_campaigns_and_queue.sql:83:    raw_output        text CHECK (octet_length(raw_output) <= 65536),
00003_campaigns_and_queue.sql:92:    seq         integer NOT NULL CHECK (seq > 0),
00003_campaigns_and_queue.sql:94:    rule        jsonb NOT NULL CHECK (rule ->> 'schema_version' = 'segment.v1' AND rule ->> 'status' = 'ok'
00003_campaigns_and_queue.sql:96:    source      text NOT NULL CHECK (source IN ('llm', 'human')),
00003_campaigns_and_queue.sql:103:    CHECK ((source = 'llm') = (llm_call_id IS NOT NULL))
00003_campaigns_and_queue.sql:109:    seq           integer NOT NULL CHECK (seq > 0),
00003_campaigns_and_queue.sql:112:    sms_text      text NOT NULL CHECK (char_length(sms_text) BETWEEN 1 AND 1000),
00003_campaigns_and_queue.sql:113:    email_subject text NOT NULL CHECK (char_length(email_subject) BETWEEN 1 AND 500),
00003_campaigns_and_queue.sql:114:    email_body    text NOT NULL CHECK (char_length(email_body) BETWEEN 1 AND 5000),
00003_campaigns_and_queue.sql:115:    source        text NOT NULL CHECK (source IN ('llm', 'human')),
00003_campaigns_and_queue.sql:118:    digest        text NOT NULL CHECK (digest ~ '^[0-9a-f]{64}$'),
00003_campaigns_and_queue.sql:122:    CHECK ((source = 'llm') = (llm_call_id IS NOT NULL))
00003_campaigns_and_queue.sql:139:    channel             text NOT NULL CHECK (channel IN ('sms', 'email')),
00003_campaigns_and_queue.sql:144:    rendered            jsonb CHECK (rendered IS NULL
00003_campaigns_and_queue.sql:147:    status              text NOT NULL CHECK (status IN ('pending', 'in_flight', 'retry', 'sent', 'failed', 'skipped')),
00003_campaigns_and_queue.sql:148:    reason              text,
00003_campaigns_and_queue.sql:151:    attempts            smallint NOT NULL DEFAULT 0 CHECK (attempts BETWEEN 0 AND 6),
00003_campaigns_and_queue.sql:152:    crash_count         smallint NOT NULL DEFAULT 0 CHECK (crash_count BETWEEN 0 AND 5),
00003_campaigns_and_queue.sql:156:    last_error          text CHECK (char_length(last_error) <= 500),
00003_campaigns_and_queue.sql:162:    CHECK ((status IN ('failed', 'skipped')) = (reason IS NOT NULL)),
00003_campaigns_and_queue.sql:163:    CHECK (status <> 'failed' OR reason IN ('rejected', 'exhausted', 'outcome_unknown', 'render_limit', 'payload_mismatch')),
00003_campaigns_and_queue.sql:164:    CHECK (status <> 'skipped' OR reason IN ('no_consent', 'invalid_contact')),
00003_campaigns_and_queue.sql:165:    CHECK ((status = 'in_flight') = (lease_token IS NOT NULL)),
00003_campaigns_and_queue.sql:166:    CHECK ((status = 'sent') = (sent_at IS NOT NULL AND provider_message_id IS NOT NULL))
00003_campaigns_and_queue.sql:169:CREATE INDEX messages_due_idx ON messages (channel, next_attempt_at) WHERE status IN ('pending', 'retry', 'in_flight');
00003_campaigns_and_queue.sql:171:CREATE INDEX messages_unfinished_idx ON messages (campaign_id) WHERE status IN ('pending', 'retry', 'in_flight');
00003_campaigns_and_queue.sql:175:    channel text PRIMARY KEY CHECK (channel IN ('sms', 'email')),
00003_campaigns_and_queue.sql:184:    key              text NOT NULL CHECK (key ~ '^[A-Za-z0-9_-]{8,64}$'),
00003_campaigns_and_queue.sql:185:    request_hash     bytea NOT NULL CHECK (octet_length(request_hash) = 32),
00003_campaigns_and_queue.sql:186:    response_status  smallint CHECK (response_status BETWEEN 200 AND 299),
00003_campaigns_and_queue.sql:191:    CHECK ((response_status IS NULL) = (response_body IS NULL))
00001_schemas_and_clock.sql:14:    id   smallint PRIMARY KEY DEFAULT 1 CHECK (id = 1),
00008_scheduled_send.sql:7:ALTER TABLE campaigns DROP CONSTRAINT campaigns_status_check;
00008_scheduled_send.sql:8:ALTER TABLE campaigns ADD CONSTRAINT campaigns_status_check
00008_scheduled_send.sql:9:    CHECK (status IN ('draft', 'approved', 'scheduled', 'sending', 'completed', 'completed_with_failures'));
00008_scheduled_send.sql:11:    ADD COLUMN send_at timestamptz,
00008_scheduled_send.sql:13:    ADD COLUMN schedule_failure text CHECK (schedule_failure IN ('audience_empty')),
00008_scheduled_send.sql:14:    ADD CONSTRAINT campaigns_scheduled_has_send_at CHECK (status <> 'scheduled' OR send_at IS NOT NULL);
00008_scheduled_send.sql:15:CREATE INDEX campaigns_due_idx ON campaigns (send_at) WHERE status = 'scheduled';
00006_send_expansion.sql:9:WHERE status IN ('sending', 'completed', 'completed_with_failures');
00006_send_expansion.sql:11:    ADD CONSTRAINT campaigns_expanded_check CHECK (
00006_send_expansion.sql:12:        (expanded_at IS NULL OR status IN ('sending', 'completed', 'completed_with_failures'))
00006_send_expansion.sql:13:        AND (status NOT IN ('completed', 'completed_with_failures') OR expanded_at IS NOT NULL));
00006_send_expansion.sql:14:CREATE INDEX campaigns_unexpanded_idx ON campaigns (send_started_at) WHERE status = 'sending' AND expanded_at IS NULL;
00007_send_audiences.sql:9:    channel     text NOT NULL CHECK (channel IN ('sms', 'email')),
00007_send_audiences.sql:11:    addresses   text[] NOT NULL CHECK (cardinality(addresses) = cardinality(user_ids)),
00005_send_attempts.sql:5:CREATE TABLE send_attempts (
00005_send_attempts.sql:7:    attempt       smallint NOT NULL CHECK (attempt BETWEEN 1 AND 6),
00005_send_attempts.sql:9:    channel       text NOT NULL CHECK (channel IN ('sms', 'email')),
00005_send_attempts.sql:11:    latency_ms    integer NOT NULL CHECK (latency_ms >= 0),
00005_send_attempts.sql:12:    http_status   smallint,
00005_send_attempts.sql:13:    outcome       text NOT NULL CHECK (outcome IN ('accepted', 'replayed', 'retryable', 'ambiguous',
00005_send_attempts.sql:15:    provider_code text CHECK (char_length(provider_code) <= 40),
00005_send_attempts.sql:19:CREATE INDEX send_attempts_campaign_idx ON send_attempts (campaign_id, started_at);
00005_send_attempts.sql:20:CREATE INDEX send_attempts_channel_idx ON send_attempts (channel, started_at);
00005_send_attempts.sql:23:GRANT SELECT, INSERT ON send_attempts TO scc_app;
00009_content_languages.sql:7:    CONSTRAINT campaigns_content_languages_check
00009_content_languages.sql:8:    CHECK (content_languages IN ('{tr}'::text[], '{tr,en}'::text[]));
00009_content_languages.sql:11:    CONSTRAINT content_versions_variants_check
00009_content_languages.sql:12:    CHECK (jsonb_typeof(variants) = 'object' AND variants - 'tr_b' - 'en' - 'en_b' = '{}'::jsonb
00009_content_languages.sql:17:    CONSTRAINT messages_variant_check
00009_content_languages.sql:18:    CHECK (variant IN ('tr', 'tr_b', 'en', 'en_b'));
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal/migrations && cat 00008_scheduled_send.sql 00009_content_languages.sql 00010_ab_test.sql 00004_mock_provider.sql 00005_send_attempts.sql; sed -n 125,200p 00003_campaigns_and_queue.sql"
}
```

#### Araç sonucu

```
-- +goose Up
-- Scheduled send (D28): an approved campaign planned for a later moment.
-- The plan lives here, so it survives restarts; the worker starts a due plan
-- with the audience of that moment. send_at stays after the start (the
-- delay is send_started_at - send_at); a cancel clears it. schedule_failure
-- says why a plan returned to approved instead of starting.
ALTER TABLE campaigns DROP CONSTRAINT campaigns_status_check;
ALTER TABLE campaigns ADD CONSTRAINT campaigns_status_check
    CHECK (status IN ('draft', 'approved', 'scheduled', 'sending', 'completed', 'completed_with_failures'));
ALTER TABLE campaigns
    ADD COLUMN send_at timestamptz,
    ADD COLUMN schedule_estimate jsonb,
    ADD COLUMN schedule_failure text CHECK (schedule_failure IN ('audience_empty')),
    ADD CONSTRAINT campaigns_scheduled_has_send_at CHECK (status <> 'scheduled' OR send_at IS NOT NULL);
CREATE INDEX campaigns_due_idx ON campaigns (send_at) WHERE status = 'scheduled';
-- +goose Up
-- D30, R54: content per user language. A campaign names the languages it
-- writes for (Turkish always); a content version holds, beside its own
-- Turkish texts, the other text sets; a message records the set it got.

ALTER TABLE campaigns ADD COLUMN content_languages text[] NOT NULL DEFAULT '{tr}'
    CONSTRAINT campaigns_content_languages_check
    CHECK (content_languages IN ('{tr}'::text[], '{tr,en}'::text[]));

ALTER TABLE content_versions ADD COLUMN variants jsonb NOT NULL DEFAULT '{}'
    CONSTRAINT content_versions_variants_check
    CHECK (jsonb_typeof(variants) = 'object' AND variants - 'tr_b' - 'en' - 'en_b' = '{}'::jsonb
        -- every set has its three texts
        AND (NOT variants ? 'tr_b' OR (variants -> 'tr_b') ?& ARRAY['sms_text', 'email_subject', 'email_body']) AND (NOT variants ? 'en' OR (variants -> 'en') ?& ARRAY['sms_text', 'email_subject', 'email_body']) AND (NOT variants ? 'en_b' OR (variants -> 'en_b') ?& ARRAY['sms_text', 'email_subject', 'email_body']));

ALTER TABLE messages ADD COLUMN variant text NOT NULL DEFAULT 'tr'
    CONSTRAINT messages_variant_check
    CHECK (variant IN ('tr', 'tr_b', 'en', 'en_b'));
-- +goose Up
-- D30, R53: an A/B test writes a second text set per language; the
-- expansion splits each language's recipients in two by a hash of the
-- campaign and the person (messages.variant: tr_b, en_b).

ALTER TABLE campaigns ADD COLUMN ab_test boolean NOT NULL DEFAULT false;
-- The mock provider's own records (D3, R18). Only scc_mock can touch them; the
-- application roles cannot read or write this schema.

-- +goose Up
CREATE TABLE mock_provider.reservations (
    key                 text PRIMARY KEY CHECK (char_length(key) BETWEEN 1 AND 128),
    channel             text NOT NULL CHECK (channel IN ('sms', 'email')),
    payload_hash        bytea NOT NULL CHECK (octet_length(payload_hash) = 32),
    reservation_token   uuid NOT NULL,
    status              text NOT NULL CHECK (status IN ('processing', 'accepted')),
    reserved_at         timestamptz NOT NULL,
    to_address          text NOT NULL,
    payload             jsonb NOT NULL,
    provider_message_id text,
    accepted_at         timestamptz,
    CHECK ((status = 'accepted') = (accepted_at IS NOT NULL AND provider_message_id IS NOT NULL))
);
CREATE INDEX reservations_accepted_idx ON mock_provider.reservations (channel, accepted_at) WHERE status = 'accepted';

-- Every request, for the attempt counter, the per-second histogram and the
-- rate cross-check (R15a, R18e).
CREATE TABLE mock_provider.request_log (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    key         text NOT NULL,
    channel     text NOT NULL CHECK (channel IN ('sms', 'email')),
    attempt     integer NOT NULL CHECK (attempt > 0),
    received_at timestamptz NOT NULL DEFAULT clock.app_now(),
    outcome     text NOT NULL CHECK (outcome IN ('accepted', 'replayed', 'in_progress', 'payload_mismatch',
                                                 'invalid_recipient', 'bad_request', 'fault_5xx', 'fault_429',
                                                 'rate_limited', 'timeout_after_accept', 'late_accept_rejected'))
);
CREATE INDEX request_log_channel_idx ON mock_provider.request_log (channel, received_at);
CREATE INDEX request_log_key_idx ON mock_provider.request_log (key);

GRANT SELECT, INSERT, UPDATE ON mock_provider.reservations TO scc_mock;
GRANT SELECT, INSERT ON mock_provider.request_log TO scc_mock;
GRANT USAGE ON SEQUENCE mock_provider.request_log_id_seq TO scc_mock;
-- +goose Up
-- Every provider request of the worker, written in the statement that records
-- the message's result (D24): the attempt history of a message (R17d), the
-- dashboard's request rate (R20a) and the cross-check with the provider log.
CREATE TABLE send_attempts (
    message_id    uuid NOT NULL REFERENCES messages (id),
    attempt       smallint NOT NULL CHECK (attempt BETWEEN 1 AND 6),
    campaign_id   uuid NOT NULL REFERENCES campaigns (id),
    channel       text NOT NULL CHECK (channel IN ('sms', 'email')),
    started_at    timestamptz NOT NULL,
    latency_ms    integer NOT NULL CHECK (latency_ms >= 0),
    http_status   smallint,
    outcome       text NOT NULL CHECK (outcome IN ('accepted', 'replayed', 'retryable', 'ambiguous',
                                                   'rejected', 'payload_mismatch')),
    provider_code text CHECK (char_length(provider_code) <= 40),
    created_at    timestamptz NOT NULL DEFAULT clock.app_now(),
    PRIMARY KEY (message_id, attempt)
);
CREATE INDEX send_attempts_campaign_idx ON send_attempts (campaign_id, started_at);
CREATE INDEX send_attempts_channel_idx ON send_attempts (channel, started_at);

-- Append-only for the application, like the other records (D16).
GRANT SELECT, INSERT ON send_attempts TO scc_app;
-- A campaign can only point at its own versions. Deferred, so a CAS update
-- and the version insert can happen in either order inside one transaction.
ALTER TABLE campaigns
    ADD FOREIGN KEY (id, segment_version_id) REFERENCES segment_versions (campaign_id, id) DEFERRABLE INITIALLY DEFERRED,
    ADD FOREIGN KEY (id, content_version_id) REFERENCES content_versions (campaign_id, id) DEFERRABLE INITIALLY DEFERRED,
    ADD FOREIGN KEY (id, approved_segment_version_id) REFERENCES segment_versions (campaign_id, id) DEFERRABLE INITIALLY DEFERRED,
    ADD FOREIGN KEY (id, approved_content_version_id) REFERENCES content_versions (campaign_id, id) DEFERRABLE INITIALLY DEFERRED;

-- The send unit and the queue (D1). The id is message_id() and doubles as the
-- provider Idempotency-Key (D3).
CREATE TABLE messages (
    id                  uuid PRIMARY KEY,
    campaign_id         uuid NOT NULL REFERENCES campaigns (id),
    user_id             bigint NOT NULL REFERENCES users (id),
    channel             text NOT NULL CHECK (channel IN ('sms', 'email')),
    address_norm        text NOT NULL,
    content_version_id  uuid NOT NULL REFERENCES content_versions (id),
    vars                jsonb NOT NULL,
    -- Rendered once and resent byte for byte on every attempt (D3, S21).
    rendered            jsonb CHECK (rendered IS NULL
                                     OR (channel = 'sms' AND rendered ? 'text')
                                     OR (channel = 'email' AND rendered ?& ARRAY['subject', 'body'])),
    status              text NOT NULL CHECK (status IN ('pending', 'in_flight', 'retry', 'sent', 'failed', 'skipped')),
    reason              text,
    next_attempt_at     timestamptz NOT NULL,
    lease_token         uuid,
    attempts            smallint NOT NULL DEFAULT 0 CHECK (attempts BETWEEN 0 AND 6),
    crash_count         smallint NOT NULL DEFAULT 0 CHECK (crash_count BETWEEN 0 AND 5),
    ambiguous           boolean NOT NULL DEFAULT false,
    first_attempt_at    timestamptz,
    provider_message_id text,
    last_error          text CHECK (char_length(last_error) <= 500),
    sent_at             timestamptz,
    created_at          timestamptz NOT NULL DEFAULT clock.app_now(),
    updated_at          timestamptz NOT NULL DEFAULT clock.app_now(),
    UNIQUE (campaign_id, channel, user_id),
    UNIQUE (campaign_id, channel, address_norm),
    CHECK ((status IN ('failed', 'skipped')) = (reason IS NOT NULL)),
    CHECK (status <> 'failed' OR reason IN ('rejected', 'exhausted', 'outcome_unknown', 'render_limit', 'payload_mismatch')),
    CHECK (status <> 'skipped' OR reason IN ('no_consent', 'invalid_contact')),
    CHECK ((status = 'in_flight') = (lease_token IS NOT NULL)),
    CHECK ((status = 'sent') = (sent_at IS NOT NULL AND provider_message_id IS NOT NULL))
);
-- Leasing: due work per channel; app_now() is STABLE, so it can drive the scan.
CREATE INDEX messages_due_idx ON messages (channel, next_attempt_at) WHERE status IN ('pending', 'retry', 'in_flight');
-- Finalizer: is anything left unfinished in this campaign?
CREATE INDEX messages_unfinished_idx ON messages (campaign_id) WHERE status IN ('pending', 'retry', 'in_flight');

-- One GCRA row per channel (D2).
CREATE TABLE rate_limits (
    channel text PRIMARY KEY CHECK (channel IN ('sms', 'email')),
    tat     timestamptz NOT NULL DEFAULT '-infinity'
);
INSERT INTO rate_limits (channel) VALUES ('sms'), ('email');

-- Stored responses of repeated requests (D13). Only 2xx responses are kept;
-- an error rolls the effect back together with the key.
CREATE TABLE idempotency_keys (
    scope            text NOT NULL,
    key              text NOT NULL CHECK (key ~ '^[A-Za-z0-9_-]{8,64}$'),
    request_hash     bytea NOT NULL CHECK (octet_length(request_hash) = 32),
    response_status  smallint CHECK (response_status BETWEEN 200 AND 299),
    response_headers jsonb,
    response_body    bytea,
    created_at       timestamptz NOT NULL DEFAULT clock.app_now(),
    PRIMARY KEY (scope, key),
    CHECK ((response_status IS NULL) = (response_body IS NULL))
);
CREATE INDEX idempotency_keys_created_idx ON idempotency_keys (created_at);

GRANT SELECT, INSERT, UPDATE ON campaigns, messages TO scc_app;
-- Versions and LLM records are append-only (D16).
GRANT SELECT, INSERT ON segment_versions, content_versions, llm_calls TO scc_app;
GRANT SELECT, UPDATE ON rate_limits TO scc_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON idempotency_keys TO scc_app;
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 420,600p docs/architecture.md"
}
```

#### Araç sonucu

````
  draft --> draft: düzenle ya da üret, version artar
  draft --> approved: onayla
  approved --> draft: düzenle
  approved --> sending: gönder
  approved --> scheduled: planla
  scheduled --> approved: planı iptal et ya da başlarken kitle boş
  scheduled --> sending: zamanı gelince worker başlatır
  sending --> completed: tüm mesajlar sent ya da skipped
  sending --> completed_with_failures: en az bir failed
  completed --> [*]
  completed_with_failures --> [*]
```

| Geçiş | Tetikleyen | Koşul | Etki |
|---|---|---|---|
| `[*] → draft` | `POST /api/campaigns` | Brief geçerli (R1) | `version = 1` |
| `draft → draft` | Brief, kanal seti, kampanya bağlantısı, segment ya da içerik değişikliği; LLM üretimi | `If-Match` güncel sürümle eşleşir | Yeni sürüm; `version` artar |
| `draft → approved` | `POST /approve` (`If-Match`; `{acks, note}`) | Sürüm güncel; süren üretim yok; segment ve içerik geçerli; kitle > 0; en uzun değerlerle render limiti aşmıyor (Y4); uyarılar kabul edilmiş, uyarı varsa gerekçe yazılmış | Onay alanları yazılır; sürümler ve kanal seti kilitlenir |
| `approved → draft` | Herhangi bir değişiklik | `If-Match` güncel sürümle eşleşir | Onay alanları silinir; `version` artar |
| `approved → sending` | `POST /send` (`If-Match`) | Sürüm güncel; dondurulan kitle en az bir kişi (R4e) | Kanal başına kitle listesi (`send_audiences`) aynı transaction'da yazılır; mesajları worker'ın genişletmesi oluşturur (D24) |
| `approved → scheduled` | `POST /schedule` (`If-Match`; `{send_at}`) | Sürüm güncel; `send_at` en az 1 dk, en fazla 30 gün ileride (DB saati) | `send_at` ve o anki tahmini kitle yazılır; onay korunur; sürüm değişmez (D28) |
| `scheduled → approved` | `DELETE /schedule` (`If-Match`) ya da worker | İptalde sürüm güncel; worker'da başlama anında ulaşılabilir kimse yok | İptalde plan silinir; worker'da `schedule_failure = audience_empty` |
| `scheduled → sending` | Worker (saniyede bir) | Hâlâ `scheduled` ve `send_at` geçti (sistem kapalıyken geçtiyse açılınca) | Gönder ile aynı: o anın kitlesi dondurulur; tek bir CAS, iki worker'dan ve iptalden yalnızca biri geçer |
| `sending → completed` | Finalizer | Genişletilmiş (`expanded_at` dolu), bitmemiş mesaj yok, `failed` yok | — |
| `sending → completed_with_failures` | Finalizer | Genişletilmiş, bitmemiş mesaj yok, en az bir `failed` | — |

**Mesaj**

```mermaid
stateDiagram-v2
  [*] --> pending
  pending --> in_flight: kirala
  retry --> in_flight: zamanı geldi
  in_flight --> in_flight: kira doldu, yeni token
  in_flight --> pending: temiz bırakma, hiç denenmedi
  in_flight --> sent: kabul, tekrar ya da sorguda bulundu
  in_flight --> retry: geçici hata ya da temiz bırakma
  in_flight --> failed: kalıcı hata, azami deneme, zehirli mesaj, render_limit
  in_flight --> skipped: izin yok, iletişim geçersiz
  sent --> [*]
  failed --> [*]
  skipped --> [*]
```

| Geçiş | Tetikleyen | Koşul | Etki |
|---|---|---|---|
| `[*] → pending` | Worker'ın genişletme transaction'ı | Gönderde dondurulan listede (o an izinli, geçerli ve tekil adres) | `next_attempt_at = app_now()` |
| `pending → in_flight`, `retry → in_flight` | Kiralama | `next_attempt_at ≤ app_now()` | Yeni `lease_token`; kira 30 sn |
| `in_flight → in_flight` | Kiralama | Kira dolmuş | Yeni `lease_token`; `crash_count` artar |
| `in_flight → skipped` | Worker, toplu adım; ya da belirsiz denemeden sonra sağlayıcının kaydı yoksa durum sorgusu | İzin kalkmış ya da iletişim geçersiz | `reason` yazılır |
| `in_flight → sent` | Worker | 2xx, önceki kabulün tekrarı ya da anahtar sorgusunda bulundu | Sağlayıcı kimliği yazılır |
| `in_flight → retry` | Worker | Geçici ya da belirsiz sonuç; 6 deneme dolmadı; toplam bekleme ≤ 5 dk | `attempts` artar; `next_attempt_at = app_now() + max(backoff, Retry-After)` |
| `in_flight → pending` ya da `retry` | Worker | Temiz bırakma (SIGTERM, S37) | Sayaçlar artmaz; `next_attempt_at = app_now()` |
| `in_flight → failed` | Worker | Kalıcı hata, azami deneme, zehirli mesajda sorgu sonucu ya da render limiti | `reason` yazılır |

- Worker'ın her yazımı `WHERE id = $id AND lease_token = $t AND status = 'in_flight'` koşuluyla yapılır; 0 satır etkilenirse sonuç atılır (S15).
- **Temiz bırakma** (SIGTERM, S37) mesajı kiralanmadan önceki durumuna döndürür; sayaçlar artmaz.
- **Kira dolumu:** Kirası dolan mesaj yeniden kiralanınca `crash_count` artar. Sayaç 5'e ulaşırsa mesaj "zehirli" sayılır ve belirsiz sonuç kuralıyla `sent` ya da `failed` olur (D1, D4).

## 6. Hata noktaları

| Nokta | Olası hata | Nasıl ele alınır |
|---|---|---|
| LLM | Zaman aşımı, 429/529, `refusal`, geçersiz ya da kesik JSON, yorumlanamayan brief | Zaman aşımları: çağrı 30 sn (akışlı içerik çağrısında toplam 90 sn, D23), adım 100 sn; üretim kirası 120 sn. Kendi retry'ımız ≤ 2 (`retry-after`'a uyar, kırpmaz; adımın kalanına sığmıyorsa adım biter; zamanlayıcıyla bekler); onarım ≤ 2; adım başına toplam ≤ 5 çağrı. `max_tokens` geçersiz sayılır, `refusal` durdurur (yedek model açıksa önce o yanıtlar), `uninterpretable` onarılmaz. 400, 401, 402, 403, 404 ve diğer kalıcı durumlar denenmez. Her deneme `llm_calls`'a yazılır; kampanya önceki tutarlı durumunda kalır (R24–R26, R2d; D20). |
| İçerik stream'i | Sekme kapanır; proxy tamponlar; düşünme ilk metni geciktirir; akış ortasında hata ya da kopma; model susar; tarayıcı okumayı bırakır | İstek bağlamı iptali LLM çağrısını durdurur: `canceled` kaydı yazılır, kira bırakılır, içerik yazılmaz (R26e, Y13). nginx tamponlaması kapalı; api-smoke ilk ve son bayt arasını ölçer (R7e). Zamanlayıcılar (D23): ilk bayt 20 sn (ping dahil herhangi bir bayt), ilk metin parçasından sonra boşta kalma 15 sn, çağrı başına toplam 90 sn. Akış ortasındaki `error` olayı türüne göre sınıflanır. `message_stop` gelmeden kopan akış `stream_incomplete` olur ve yeniden denenir. Taslak `draft_discarded` ile atılır; yarım metin doğrulanmaz, kaydedilmez (R7d). Yanıta her yazmanın 10 sn süre sınırı var; yazmayı yalnızca istek goroutine'i yapar. Sunucu kapanırken süren akış `UNAVAILABLE` ile biter, hata olarak loglanmaz. |
| Postgres | Erişilemez ya da yanıt vermez | `/readyz` 503; worker'lar bekler. Dispatcher'ın her DB çağrısı (hazırlık, slot, bir sonuç yazımı denemesi) 10 sn ile sınırlıdır; başarısız tur partiyi bırakır ve yoklamayı bekler. Sonuç yazımı kira bitene kadar yeniden denenir; bitince mesaj geri alınıp idempotent biçimde yeniden gönderilir (R35e). Canlı durum hub'ı okuyamazsa (hata ya da 2,5 sn yanıt yok) son anlık görüntüyü `stale` ile bir kez yayınlar; dashboard "Canlı" demez (D31). |
| Takılan (zombi) worker | Kirası dolan worker uyanıp daha yeni bir sonucu ezer | Her sonuç yazımı `WHERE lease_token = $t AND status = 'in_flight'` koşuluyla yapılır; 0 satır etkilenirse sonuç atılır. Metrikler (Faz 5) commit'ten sonra artacak. |
| Worker çökmesi | Kiralı mesajlar sahipsiz kalır | Kira 30 sn'de dolar ve mesaj yeniden "zamanı gelmiş" sayılır. Kirası dolan mesaj yeniden kiralanınca `crash_count` artar; normal kiralama, retry ve temiz bırakma bu sayacı artırmaz. Sayaç 5'e ulaşınca belirsiz sonuç kuralı uygulanır (D4). Sağlayıcı deneme sayısı çökmeyle değil, sınıflandırılmış sonuçla artar (R35b–c). |
| Hız sınırı ile hat | Slotlar düzgün aralıklı ama gönderimler kümelenir (GC, yeni bağlantı, DB tur süresi) | Slot zamanı DB saatindedir; her worker onu kendi saatine en kısa tur süreli son ayırtmalardan ölçtüğü farkla çevirir, böylece geç gelen bir ayırtma yanıtı partiyi kaydırmaz ve iki worker'ın partileri üst üste binmez (D2; CI'da bir saniyede 106 istek görülmüştü). Slotunu 5 ms'den fazla kaçıran ya da worker'ın kendi temposuna göre erken kalan gönderim yeni slot alır. Retry'lar da slot alır. İzin kontrolü ve render slottan önce toplu yapılır; slot ile HTTP arasında DB işi yok. Hız 90/sn: gecikme dalgalanması 100 ms'yi aşmadıkça her 1 sn'de en fazla 100 gönderim (D2). Satır kilidinde bekleyen ya da yanıtı geç gelen ifade partiyi geç göndermez: slotlar mutlak zamanlardır. Sağlayıcı istemcisi bağlantı sınırı koymaz (sınır istekleri `net/http` içinde bekletip birlikte bırakırdı) ve `net/http`'nin isteği kendiliğinden yeniden göndermesi kapalıdır. Kanıt: sağlayıcının kendi sınırı (100/sn) aşılırsa `rate_limited` 429'u kaydeder; `make send-check` bunun 0 olduğunu ve en yoğun 1 sn'yi denetler (D24). |
| Sayı ile oluşan mesaj farkı | Sayım ve kuyruğa alma farklı SQL kullanır; NULL adres ve izinler farklı işlenir; zaman penceresi kayar | Sayım ve kuyruğa alma tek koşul üreticisinden çıkar. NULL adres tekilleştirmeden önce elenir. İzin koşulu `IS TRUE`; ayrı bir "izin bilinmiyor" sepeti tutulur. Test: eşleşen = erişilebilir + Σ hariç; dört farklı kuralda sayım = gönderde dondurulan liste (`TestFrozenAudienceMatchesTheCount`). |
| Kampanyanın bitmemesi | Son iki mesaj aynı anda biter, iki worker da diğerini bitmemiş görür; ya da mesajlar henüz oluşmadan kampanya "bitmemiş mesajı yok" görünür | Ayrı, idempotent finalizer süpürmesi (CAS). Finalizer yalnızca `expanded_at`'i dolu kampanyayı tamamlar; veritabanı kısıtı da bunu ister. Genişletme kampanya başına tek transaction'dır, yarıda kalırsa geri alınır ve tekrar yapılır. |
| Limitin hatta aşılması | NFD karakterler, altbilgi ya da uzun ad doğrulamadan sonra eklenir | Girdi NFC'ye normalize edilir; kod noktası sayılır. Ortak test vektörleri kullanılır. Kitledeki en uzun değerler ve altbilgiyle render edilmiş hâl onayda doğrulanır (Y4). Gönderimde mesaj başına son kontrol Y4'teki sırayla yapılır: aşan alıcı için önce değişkenin geri dönüş metni kullanılır; o da aşarsa `failed(render_limit)`. |
| Sağlayıcı | 5xx, gecikme, 429, kabulden sonra zaman aşımı | Hata sınıfları ayrılır; bağlantı hataları da deneme sayılır. Backoff + jitter; 429'da max(`Retry-After`, backoff), toplam bekleme en fazla 5 dk. Retry'larda aynı anahtar ve aynı baytlar gönderilir; aynı anahtara farklı içerik 422'si `failed(payload_mismatch)` olur (R17, Y9). `Retry-After` yanıtın `Date` başlığına göre okunur; 409 (anahtar işleniyor) belirsiz sayılır; durum sorgusu slot almaz. |
| Sağlayıcı tamamen kapalı | Uzun kesinti | Bağlantı hataları deneme sayıldığı için backoff büyür; ilk hatadan son denemeye 50–75 sn. Sonra `failed`, kampanya `completed_with_failures` (R35d, R35f). |
| Canlı akış kopması | Backend yeniden başlarken proxy 502 döner; tarayıcının EventSource'u 200 dışı yanıtta yeniden bağlanmayı bırakır | Küçük bir sarmalayıcı backoff ile yeniden bağlanır; ilk olay tam anlık görüntüdür (R20d). |
| Başlatma sırası | Şema yokken servis başlar | compose'ta `service_completed_successfully` bağımlılığı. |
| Worker'da panik ya da tekrar eden hata | Bir kampanya ya da mesaj worker'ı düşürür ya da arkasındakileri bekletir | Döngü turları, kanal turları ve mesaj goroutine'leri `recover` ile korunur. Kampanyanın panik ya da hatası o kampanyayı 1 sn'den 5 dk'ya ikiye katlanan sürelerle geri çeker; diğerleri aynı turda işlenir. Kanal turundaki panik elindeki mesajları hemen bırakır (çökme sayılmaz); mesaj goroutine'indeki panik kirayı bırakmaz, kira dolunca çökme sayılır (S38). Bayat bir kural (alan, operatör ya da değer kayıt defterine uymuyor) kimseyi seçmez (D31). |
| api kapanışı | Süren model çağrısı boşaltmayı bekletir | Akışlar ve kitle üretimi kapanış başlayınca iptal edilir: kira bırakılır, istemci `UNAVAILABLE` alır ve yeniden deneyebilir (D31). |

## 7. Güvenlik sınırları

Güvenilmeyen her girdi bir sınırdan geçerken kontrol edilir; hiçbir garanti prompt'a ya da arayüze dayanmaz. Uygulama girişi yok (Y1); sınır yerel demodur (D10).

```mermaid
flowchart LR
  subgraph untrusted["Güvenilmeyen"]
    u["Kullanıcı girdisi<br/>brief, düzenleme, başlıklar"]
    l["LLM çıktısı<br/>segment.v1, içerik JSON"]
    r["Alıcı verisi<br/>ad, şehir, adres"]
    s["Sağlayıcı yanıtı"]
  end
  subgraph checks["Sınır kontrolleri"]
    k1["İstek kapısı<br/>Host, JSON, Idempotency-Key,<br/>boyut, ham bayt, şema"]
    k2["Çıktı kapısı<br/>şema, alan kayıt defteri,<br/>kanonikleştirme, limit, uyarı"]
    k3["Render kapısı<br/>tek geçiş, NFC, limit"]
    k4["Yanıt kapısı<br/>boyut sınırı, katı ayrıştırma"]
  end
  subgraph trusted["Güvenilen"]
    db[("Doğrulanmış durum<br/>yalnızca parametreli SQL")]
  end
  u --> k1 --> db
  l --> k2 --> db
  r --> k3 --> db
  s --> k4 --> db
```

### 7.1 Kullanıcı girdisi (tarayıcı → web → api)

| Tehdit | Kontrol | Kanıt |
|---|---|---|
| Başka bir sitenin localhost'a istek atması (drive-by CSRF) | Veri değiştiren her istekte `Content-Type: application/json` ve `Idempotency-Key` zorunlu; bu, tarayıcıyı CORS ön kontrolüne zorlar ve API hiçbir ön kontrole izin vermez. `Origin` varsa isteğin kendi origin'iyle, port dahil, aynı olmalı; `Sec-Fetch-Site` varsa `same-origin` (ya da adres çubuğundan gelen istekte `none`) olmalı (nginx `Host`'u portuyla iletir). | R36d; `TestGateRefusesForeignAndMalformedRequests`, api-smoke |
| DNS rebinding | `Host` başlığı izin listesi | Olumsuz test |
| Büyük ya da hileli JSON | Gövde boyut sınırı; yinelenen anahtar kontrolü; metinlerde U+0000 reddi; bilinmeyen alan reddi; JSON Schema; Go'da anlamsal kurallar (D14) | R36b |
| Geçersiz brief | 10–2.000 karakter, NFC; boş ya da yalnız boşluk reddedilir | R1 |
| Segment değerleriyle SQL enjeksiyonu | Değerler alan kayıt defterinden geçer ve bağlı parametre olur; SQL parçaları yalnızca kayıt defterinden gelir | R3b |
| XSS (brief, içerik, alıcı adı) | Her metin arayüzde metin olarak gösterilir, `v-html` yok; e-posta gövdesi düz metin (Y14) | R30b frontend testi |
| Tekrarlanan ya da eşzamanlı istek | `Idempotency-Key` kaydı, `If-Match`, sürüm CAS'ı (D13) | R33; S1–S7 |
| Pahalı LLM çağrılarının kötüye kullanımı | Kampanya başına tek üretim kirası; adım başına en fazla 5 çağrı; istemci başına ortalama dakikada 10, art arda en fazla 10 üretim (`LLM_RATE_PER_MINUTE`; istemci nginx'in `X-Real-IP`'si, D19) | R33d; `TestLLMRequestsAreLimitedPerClient` |
| Hata yanıtından bilgi sızması | Makine kodu ve parametreler döner; stack trace ve iç ayrıntı dönmez (Y24) | Olumsuz test |

### 7.2 LLM sınırı (api ↔ LLM)

| Yön | Tehdit | Kontrol | Kanıt |
|---|---|---|---|
| Giden | Kişisel verinin modele gitmesi | İstek yalnızca brief, şema ve izinli değer listelerini içerir; alıcı verisi hiç gitmez | R30d (mock'a giden istekte seed adresleri yok) |
| Giden | Brief'te prompt injection ("izni yok say, herkese gönder") | Hiçbir garanti prompt'a dayanmaz: izin ve iletişim koşulları kanal katmanından gelir, DSL'de izin alanı yok, boş kural reddedilir | R30c |
| Gelen | Şemaya uymayan, kesik ya da fazladan metin içeren çıktı | Ham bayt, JSON Schema, anlamsal kurallar; `max_tokens` geçersiz sayılır, `refusal` durdurur; onarım bütçeyle sınırlı | R24b fikstürleri |
| Gelen | Çıktının kod gibi çalıştırılması | Çıktı yalnızca veridir; SQL, şablon ya da kod olarak çalıştırılmaz. Kural yalnızca kayıt defterindeki parçalarla derlenir. Şehir değerine SQL koyan çıktı (`İstanbul'; DROP TABLE users;--`) `UNKNOWN_CITY` ile reddedilir, derleyiciye ulaşmaz | R30a, R3b; `TestSQLInjectionInAGeneratedRuleIsRefused`, api-smoke |
| Gelen | Uydurma rakam, kupon, URL ya da tarih | Doğruluk kontrolleri (D22) metindeki yüzde, tutar, bağlantı, kupon, tarih ve son gün ifadelerini normalleştirip brief ve CTA ile karşılaştırır; brief'teki teklif bir kanalda yoksa da uyarır. Uyarılar her okumada güncel brief'le yeniden hesaplanır ve onaydan önce açık kabul ister (M4). CTA bağlantısı LLM'den değil kampanya alanından gelir (D15) | R12; `TestPercentSpellingsAreTheSameValue`, `TestPercentNotInTheBriefWarns`, `TestFactsNotInTheBrief`, `TestSampleBriefHasNoFalseAlarm`, `TestR12ScenariosWarn`; api-smoke (`wrong_discount`, `invented_link`) |
| Gelen | Şablon enjeksiyonu, bilinmeyen değişken | Beyaz listedeki değişkenler; bilinmeyen ya da bozuk değişken hata; tek geçişli render, süslü parantez içeren değere geri dönüş metni | R10; `TestVariables`, `TestRenderIsSinglePass`, `TestRenderKeepsBracesApart` |
| Gelen | Sınırı aşan ya da boş kalabilen metin | Sınırlar kitlenin en uzun değerleri ve altbilgiyle en kötü durumda, gövde yazıldığı hâliyle de ölçülür; yalnızca soyadından oluşan metin boş sayılır. LLM çıktısı onarıma, elle düzenleme 422 `CONTENT_INVALID`'e gider; arayüz sayacı aynı ölçümü yapar | R8, R9, R11b; `TestLimitsInTheWorstCase`, `TestTextThatMayRenderEmpty`, `TestFieldLengthSharedVectors`, `TestPutContentChecks` |
| Gelen | Yorumlanamayan brief için uydurma kural | `status = uninterpretable`; neden düz metin olarak ve uzunluğu sınırlı gösterilir | R2d, R29e |
| İki yön | Çağrının denetlenememesi | Her çağrı `llm_calls`'a yazılır; kayıtta key ve istek başlıkları yok | R32 |

### 7.3 Secret'lar

| Secret | Kaynak | Gören konteyner | Asla gitmediği yer |
|---|---|---|---|
| `ANTHROPIC_API_KEY` | `.env`; isteğe bağlı, yoksa mock-llm kullanılır | Yalnızca `api` | Loglar, hata yanıtları, `llm_calls`, frontend, imajlar, repo (R28d) |
| Abonelikten çıkma HMAC anahtarı (D15) | `.env`; yoksa compose varsayılanı | `api`, `worker` | Loglar ve frontend; dışarıya yalnızca türetilmiş token çıkar |
| Veritabanı rol parolaları | `.env`; yoksa compose varsayılanı | Yalnızca o rolü kullanan konteyner | Loglar; DB portu yayınlanmaz |

- **`.env`'siz açılış (R42a, D16):** Key yoksa mock-llm kullanılır. HMAC anahtarı ve DB parolaları için compose'taki varsayılanlar açıkça "yalnızca yerel demo" diye adlandırılır. DB portu yayınlanmadığı ve tek açık port `127.0.0.1`'e bağlı olduğu için bu değerler host dışından kullanılamaz.
  - Alternatif: migrate-seed ilk açılışta rastgele değerler üretip bir volume'de saklar. Repoda varsayılan kalmaz; ama kurulum karmaşıklaşır ve volume silinince abonelikten çıkma token'ları değişir.
- **Repo:** `.env` git dışında; `.env.example` yalnızca yer tutucu içerir (R28a). Commit'lerden önce gizli bilgi taraması yapılır (R36a).
- **Konteynerler:** Her servise yalnızca gereken secret verilir; compose'ta servis başına `environment` kullanılır, tüm servislere ortak bir `env_file` verilmez. Backend ve web build bağlamları `.env` dosyalarını dışarıda bırakır (`TestDockerignoresKeepEnvFilesOut`); build argümanlarında secret yok.
- **Loglar:** slog işleyicisi kimlik bilgisi adlı alanları (`authorization`, `password`, `secret`, `token`, API ya da HMAC key) tümüyle gizler. Telefon ve e-posta adlı alanları maskeler: e-posta ilk harfini ve alan adını, telefon son iki hanesini korur (R36e, D16). SDK'nın istek dökümü kapalıdır. Log redaksiyonu `logx` testleriyle sınanır; frontend derleme çıktısında key deseni taraması R28d ile eklenecek.
- **Teslim:** `ai-sessions/` altındaki oturum dışa aktarımları göndermeden önce API key, şifre ve kişisel bilgiden temizlenir.

### 7.4 Ağ, veritabanı ve servis sınırları

Gerekçe ve alternatifler: D16.

| Sınır | Kural |
|---|---|
| Host ↔ compose | Yalnızca `web` yayınlanır ve yalnızca `127.0.0.1`'e bağlanır (D10); port env ile değişir (R42f). |
| Compose ağları | `core` (`internal: true`): bütün servisler, internete çıkış yok. `edge`: yalnızca `web` (host portu için) ve `api` (Claude'a çıkış için). İkisinin de internete çıkışı var; dışarıya istek atan kod yolu yalnızca `api`'de. Ölçüldü: worker ve mock-provider'dan çıkış yok (D16). |
| Gerçek gönderim | Worker'ın ağında internet yok; yapılandırma hatasında bile gerçek bir sağlayıcıya ulaşamaz (R14d). |
| Testler | Ayrı compose projesi ve `internal: true` ağ; Anthropic'e çağrı yapılamaz (D9, R27b). |
| Veritabanı rolleri | Migration rolü (`scc_migrator`, imajın yönetici rolü): DDL, yalnızca migrate-seed. Uygulama rolü (`scc_app`): `campaigns` ve `messages`'ta SELECT, INSERT, UPDATE (DELETE yok); sürüm tablolarında, `llm_calls`, `send_attempts` ve `send_audiences`'ta yalnızca SELECT ve INSERT; `rate_limits`'te SELECT ve UPDATE; `idempotency_keys`'te temizlik için DELETE de; seed tablolarında yalnızca okuma. Mock rolü (`scc_mock`): yalnızca `mock_provider` şeması, uygulama verisine erişim yok. İkisi de `clock.app_now()`'ı kullanır. Rol sınırları ve tablo yetki matrisi testlerle denetlenir. |
| Mock uçları | Hatalar env ile ayarlanır. Durum (`GET /v1/messages/{key}`) ve inceleme (`GET /v1/inspect`) uçları iç ağda kalır; testlerden ve `docker compose exec` ile erişilir. |
| Sağlayıcı yanıtları | Yalnızca yapılandırılmış adrese gidilir; yanıt boyutu sınırlı, ayrıştırma katı. |
| Konteynerler | Root olmayan kullanıcı, exec biçiminde entrypoint, sürümü sabit temel imajlar (D14). |

## 8. Seçenek B ve karşılaştırma

**B — Postgres (durum) + Redis (taşıma)**

| Bileşen | Sorumluluk |
|---|---|
| `postgres` | Kayıtlar, mesaj durumları, idempotency ve outbox. |
| `redis` (AOF açık) | Kanal başına Stream ve consumer group; retry'lar için sorted set; Lua ile GCRA limitleyici; pub/sub. |
| aktarıcı (worker içinde, lider) | Outbox satırlarını ve zamanı gelen retry'ları Stream'e taşır. |
| `worker` | Stream'den okur, durumu Postgres'te CAS ile kilitler, Lua'dan slot alır, sağlayıcıyı çağırır, sonucu Postgres'e yazar, mesajı onaylar (`XACK`); 30 sn sonra sahipsiz mesajları geri alır. |
| `api`, `web`, mock'lar | A'daki gibi; SSE pub/sub ve Postgres anlık görüntüsünden beslenir. |

- **Veri akışı:** Onaya kadar A ile aynı. Gönder transaction'ı mesajları ve outbox'ı yazar. Sonra sırayla: aktarıcı → Stream → worker'lar → Postgres'te durum → pub/sub → SSE.
- **Hata noktaları:**
  - Çift yazma: aktarıcı çökerse kayıtları iki kez yayımlar; bunu Postgres'teki CAS emer.
  - Redis çökerse yaklaşık 1 sn'lik veri kaybolur; takılı kalan kayıtları yeniden yayımlayan bir mutabakat işi gerekir.
  - pub/sub yeniden bağlanmada olay kaçırır.
````

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && ls dispatch campaign live; sed -n 1,200p dispatch/state.go"
}
```

#### Araç sonucu

```
campaign:
approve.go
backoff.go
content.go
content_repo.go
expand.go
expand_test.go
export_test.go
finalize.go
finalize_test.go
generate.go
hook.go
llmcalls.go
panic_test.go
repo.go
repo_test.go
schedule.go
service.go
state.go
state_test.go

dispatch:
classify.go
classify_test.go
clock.go
clock_test.go
dispatcher.go
enqueue.go
export_test.go
hardening_test.go
pacing_test.go
prepare.go
queue.go
queue_test.go
ratelimit.go
resolve.go
results.go
state.go

live:
live.go
live_test.go
rates_test.go
package dispatch

import "strings"

// Status is a message status (D8, D12).
type Status string

// Message statuses.
const (
	Pending  Status = "pending"
	InFlight Status = "in_flight"
	Retry    Status = "retry"
	Sent     Status = "sent"
	Failed   Status = "failed"
	Skipped  Status = "skipped"
)

// Action is a message transition (D8).
type Action string

// Message actions.
const (
	ActLease        Action = "lease"         // pending | retry → in_flight
	ActRelet        Action = "relet"         // in_flight (lease expired) → in_flight, crash_count + 1
	ActReleaseNew   Action = "release_new"   // in_flight → pending (clean release, no attempt yet)
	ActReleaseRetry Action = "release_retry" // in_flight → retry (clean release after attempts)
	ActSkip         Action = "skip"          // in_flight → skipped (consent or contact gone)
	ActFail         Action = "fail"          // in_flight → failed
	ActReschedule   Action = "reschedule"    // in_flight → retry (transient result)
	ActDeliver      Action = "deliver"       // in_flight → sent (provider acceptance)
)

type transition struct {
	from []Status
	to   Status
}

// transitions is the message state machine in one place (R34a, D8). Every
// write of this package is one conditional UPDATE matching a row of it.
var transitions = map[Action]transition{
	ActLease:        {[]Status{Pending, Retry}, InFlight},
	ActRelet:        {[]Status{InFlight}, InFlight},
	ActReleaseNew:   {[]Status{InFlight}, Pending},
	ActReleaseRetry: {[]Status{InFlight}, Retry},
	ActSkip:         {[]Status{InFlight}, Skipped},
	ActFail:         {[]Status{InFlight}, Failed},
	ActReschedule:   {[]Status{InFlight}, Retry},
	ActDeliver:      {[]Status{InFlight}, Sent},
}

// Allowed reports whether a message in status s may take action a.
func Allowed(s Status, a Action) bool {
	t, ok := transitions[a]
	if !ok {
		return false
	}
	for _, f := range t.from {
		if f == s {
			return true
		}
	}
	return false
}

// Target is the status an action leads to.
func Target(a Action) Status { return transitions[a].to }

// sources is an action's source statuses, as a SQL parameter.
func sources(a Action) []string {
	from := transitions[a].from
	out := make([]string, len(from))
	for i, s := range from {
		out[i] = string(s)
	}
	return out
}

// literal is a list of statuses as SQL literals, for the lease statement
// whose partial index needs constants. The statuses come from the table
// above, never from input.
func literal(lists ...[]string) string {
	var q []string
	for _, l := range lists {
		for _, s := range l {
			q = append(q, "'"+s+"'")
		}
	}
	return strings.Join(q, ", ")
}

// resultAction is the action that writes a result status.
var resultAction = map[Status]Action{Sent: ActDeliver, Retry: ActReschedule, Failed: ActFail, Skipped: ActSkip}
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && sed -n 1,140p campaign/state.go; cat campaign/backoff.go | sed -n 15,40p"
}
```

#### Araç sonucu

```
// Package campaign owns the campaign lifecycle: the state machine, the
// repository and the service behind the API. Campaign status changes only
// here, through the transition table and one conditional (CAS) UPDATE per
// transition (D8, CLAUDE.md invariants).
package campaign

import "slices"

// Status is a campaign state (D8).
type Status string

// Statuses.
const (
	Draft                 Status = "draft"
	Approved              Status = "approved"
	Scheduled             Status = "scheduled"
	Sending               Status = "sending"
	Completed             Status = "completed"
	CompletedWithFailures Status = "completed_with_failures"
)

// Action is a transition trigger.
type Action string

// Actions. An edit covers brief, channel set, segment and content changes,
// including LLM generations; on an approved campaign it drops the approval.
const (
	Edit           Action = "edit"
	Approve        Action = "approve"
	Send           Action = "send"
	Schedule       Action = "schedule"        // plan an approved campaign (D28)
	Unschedule     Action = "unschedule"      // cancel the plan
	StartScheduled Action = "start_scheduled" // the worker starts a due plan
	ScheduleFailed Action = "schedule_failed" // a due plan with nobody reachable
	FinalizeOK     Action = "finalize_ok"
	FinalizeFailed Action = "finalize_failed"
)

type transition struct {
	from []Status
	to   Status
}

// transitions is the single transition table (architecture §5). Every status
// write uses it: the CAS condition is "status IN from", the new value is to.
var transitions = map[Action]transition{
	Edit:           {from: []Status{Draft, Approved}, to: Draft},
	Approve:        {from: []Status{Draft}, to: Approved},
	Send:           {from: []Status{Approved}, to: Sending},
	Schedule:       {from: []Status{Approved}, to: Scheduled},
	Unschedule:     {from: []Status{Scheduled}, to: Approved},
	StartScheduled: {from: []Status{Scheduled}, to: Sending},
	ScheduleFailed: {from: []Status{Scheduled}, to: Approved},
	FinalizeOK:     {from: []Status{Sending}, to: Completed},
	FinalizeFailed: {from: []Status{Sending}, to: CompletedWithFailures},
}

// Statuses lists every status.
var Statuses = []Status{Draft, Approved, Scheduled, Sending, Completed, CompletedWithFailures}

// Actions lists every action.
var Actions = []Action{Edit, Approve, Send, Schedule, Unschedule, StartScheduled, ScheduleFailed, FinalizeOK, FinalizeFailed}

// Allowed reports whether action a is allowed in status s.
func Allowed(s Status, a Action) bool {
	t, ok := transitions[a]
	return ok && slices.Contains(t.from, s)
}

// Target returns the status after action a.
func Target(a Action) Status { return transitions[a].to }

// fromStates returns the CAS condition values of a.
func fromStates(a Action) []string {
	t := transitions[a]
	out := make([]string, len(t.from))
	for i, s := range t.from {
		out[i] = string(s)
	}
	return out
}
	mu   sync.Mutex
	wait map[string]backoffEntry
	now  func() time.Time
}

type backoffEntry struct {
	until time.Time
	delay time.Duration
}

const (
	backoffFirst = time.Second
	backoffMax   = 5 * time.Minute
)

// NewBackoff returns an empty Backoff.
func NewBackoff() *Backoff {
	return &Backoff{wait: map[string]backoffEntry{}, now: time.Now}
}

// waiting is the campaigns to pass over now; never nil (a NULL array in
// "id <> ALL($n)" would match nothing).
func (b *Backoff) waiting() []string {
	if b == nil {
		return []string{}
	}
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 600,721p docs/architecture.md"
}
```

#### Araç sonucu

```
  - pub/sub yeniden bağlanmada olay kaçırır.
  - Aktarıcı için lider seçimi gerekir; hazır olma kontrolü iki bağımlılığa bakar.
- **Güvenlik:** A ile aynı; ek olarak iç ağda, erişim kontrollü (ACL) ve yalnızca kimlik taşıyan bir Redis.

**Karşılaştırma**

| Ölçüt | A: Postgres merkezli | B: Postgres + Redis |
|---|---|---|
| Kalıcı bağımlılık | 1 | 2 |
| Kuyruğa alma ile durum geçişi | Kampanya satırı iş kaydıdır; worker aynı Postgres'te genişletir (outbox yok) | Outbox + aktarıcı + mutabakat |
| Dashboard tutarlılığı (R20c) | Kuyruk durumu = dashboard durumu; tek sorgu | Redis ile Postgres arasında fark olabilir |
| Global 100/sn | Postgres'te GCRA satırı | Redis'te Lua ile GCRA |
| Garantilerin testi | Her biri gerçek Postgres'te test edilen bir SQL ifadesi | Redis ve aktarıcı da testlere girer |
| Kurulum riski (R42) | Düşük | Orta (Redis kalıcılığı) |
| Büyük ölçeğe geçiş | Kuyruğun Kafka'ya taşınması gerekir | Daha yakın |

## 9. Insider ölçeğine büyüme

**Bugünkü tavan:** Kanal başına 100/sn, kanal başına günde yaklaşık 8,6 milyon mesaj eder. Tek kiracı için "günde milyonlarca mesaj" bu tasarımla gönderilebilir. 1 milyon alıcılık bir kampanya 100/sn'de yaklaşık 2,8 saat sürer; hızlanmak için daha fazla sağlayıcı hesabı/rotası gerekir.

**Büyüme adımları** (ihtiyaç doğdukça):

1. **Büyük kampanyalar:** Kitle, devam ettirilebilir parçalarla oluşturulur (`user_id` üzerinden imleç, kampanyada saklanır). Kiralar ve slotlar partilenir; sayılar `campaign_stats` sayaçlarından gelir.
2. **Günde milyonlarca mesaj:** `messages` günlük bölümlenir; temizlik `DELETE` yerine bölüm düşürülerek yapılır. Sayımlar replikadan okunur; worker'lar LISTEN/NOTIFY ile uyandırılır.
3. **Çok kiracı:**
   - Her tabloda `tenant_id` ve satır düzeyinde güvenlik.
   - İç içe limitler: sağlayıcı tavanı içinde kiracı kotası; kiralama kiracılar arasında adil sırayla yapılır.
   - Kiracı başına LLM kotası.
4. **Tek Postgres'in ötesi:**
   - Outbox'tan (kiracı, kanal) anahtarlı Kafka'ya; durumsuz göndericiler; Redis GCRA.
   - Kitleler CDP'nin sütun tabanlı deposundan gelir.
   - Teslim raporları webhook ile alınır.

**Hep aynı kalanlar:** idempotency anahtarı, korunan (fenced) geçişler, DSL derleyicisi, LLM doğrulaması, anlık görüntü tabanlı durum. Bugün yalnızca dağıtıcı arayüzü ve limitleyici anahtarı bu geçişi engellemeyecek biçimde tutulur.

## 10. Teslim garantileri: kayıp ve çift gönderim senaryoları

Bir kampanya içinde mesajın kaybolmasına ya da iki kez gitmesine karşı dört katman var:

1. Veritabanındaki tekil kısıtlar.
2. Durum geçişlerinin yalnızca beklenen durumdan yapılması (CAS).
3. Worker'ın sonucu yalnızca kirası hâlâ kendisindeyse yazabilmesi (kira token'ı).
4. Sağlayıcının aynı anahtar ve aynı içerikle gelen mesajı ikinci kez kabul etmemesi.

Her senaryo R45 kapsamında en az bir testle doğrulanır. Test adı senaryoyu sözle anlatır; S kimliği test fonksiyonunun yorumundaki etikette durur (`// S13, R16c: …`). `TestEveryScenarioHasATest` bu bölümdeki her kimliğin etiketli bir testi olduğunu doğrular. Çökme ve kesinti senaryoları gerçek bağlantı kesmesiyle sınanır (D26).

Dördüncü katman bizim yazdığımız ve sistemle aynı Postgres'i paylaşan mock-provider'dır. Çift gönderimi yalnızca bu katmanın önlediği satırlar "yalnızca idempotent sağlayıcıyla" notunu taşır (K8). Tablolar 2026-11-29'daki bağımsız tasarım incelemesinden sonra güncellendi (DECISIONS.md, B1–B15).

**Onay ve gönderim**

| ID | Senaryo | Risk | Neyle karşılanıyor | Sonuç |
|---|---|---|---|---|
| S1 | "Gönder" çift tıklanır ya da istek ağda tekrarlanır (aynı `Idempotency-Key`) | Çift | İkinci istek ilkinin commit'ini bekler, aynı 202'yi döner (D13) | Tek gönderim |
| S2 | Gönder farklı anahtarla ya da iki sekmeden aynı anda gelir | Çift | `approved → sending` geçişi yalnızca bir kez başarılı olur, diğeri 409 alır (D8) | Tek gönderim |
| S3 | Kitle oluşturma iki kez çalışır (varsayımsal) | Çift | Tekil kısıtlar + `ON CONFLICT DO NOTHING` (D3) | Satır çoğalmaz |
| S4 | Aynı kampanya iki kez ya da aynı anda onaylanır | — (onay mesaj göndermez) | `draft → approved` bir kez olur; ikinci istek 409 alır ya da ilk yanıt tekrarlanır | Tek onay |
| S5 | A sekmesi onaylar, B sekmesi düzenler (ve yeniden onaylayabilir), A eski sayfadan gönderir | Onaylanmamış içerik gider | Her değişiklik `campaigns.version`'ı artırır ve kampanyayı `draft`'a döndürür. Gönder isteği onaylanan sürümü taşır, CAS bu sürümle yapılır; B yeniden onaylamış olsa da A'nın isteği 409 alır (D8, D13) | A'nın isteği gönderim yapmaz |
| S6 | B düzenlerken A eski sürümü onaylar | Onaylanmamış içerik gider | Onay isteği kampanya sürümünü taşır; sürüm koşulu zorunludur, uyuşmazsa 409 (D8, D13) | Onay olmaz |
| S7 | İki sekmede aynı içerik düzenlenir | Bir düzenleme sessizce ezilir | `If-Match`: eski sürümle kayıt 409 alır. Arayüzün "Tekrar dene"si güncel kampanyayı gösterir ve eski değerleri tutan düzeltme formunu kapatır; eski değerler yeni sürümle yeniden gönderilemez (D13) | Ezilme olmaz |
| S8 | Gönderim başladıktan sonra düzenleme | Mesajlarda karışık içerik | Düzenleme 409 alır; mesajlar değişmez sürümden render edilir (R13b) | İçerik sabit |
| S9 | API gönder transaction'ının ortasında, ya da worker genişletmenin ortasında çöker | Kayıp / çift | Durum geçişi, dondurulan kitle ve idempotency kaydı aynı transaction'da; istemci aynı anahtarla tekrar dener. Genişletme kampanya başına tek transaction'dır; yarıda kalırsa geri alınır, `expanded_at` boş kalır ve başka bir worker baştan yapar | Tutarlı |
| S10 | Tamamlanmış kampanya yeniden gönderilmek istenir | Çift | `completed` durumundan çıkış yok; 409 | Gönderim olmaz |
| S11 | İki kullanıcı kaydı aynı telefonu ya da e-postayı paylaşır | Çift | (kampanya, kanal, normalize adres) tekil kısıtı (D3, Y8) | Adrese tek mesaj |

**Worker ve dağıtım**

| ID | Senaryo | Risk | Neyle karşılanıyor | Sonuç |
|---|---|---|---|---|
| S12 | Worker mesajı kiralar, HTTP isteğini göndermeden ölür | Kayıp | Kira 30 sn'de dolar, mesaj yeniden kiralanır (D1) | Gecikmeyle gider |
| S13 | Worker isteği gönderir, yanıt gelmeden ölür | Çift | Mesaj yeniden kiralanır (`crash_count` artar); aynı anahtar ve aynı baytlarla gönderilir; mock ilk kabulü tekrarlar (D3) | Tek kabul, `sent` (yalnızca idempotent sağlayıcıyla, K8) |
| S14 | Worker yanıtı alır, sonucu yazmadan ölür | Çift | S13 ile aynı | Tek kabul (yalnızca idempotent sağlayıcıyla, K8) |
| S15 | Takılan ("zombi") worker uyanıp eski sonucu yazar | Yanlış durum / çift sayım | Yazım kira token'ına bağlı: eski token hiçbir satırı güncellemez, sonuç atılır; metrikler (Faz 5) commit'ten sonra artacak (D1, D12) | Durum bozulmaz |
| S16 | Zombi worker ile yeni worker aynı mesajı aynı anda gönderir | Çift | Mock anahtarı alır almaz ayırtır; ikinci istek 409 ("işleniyor") ya da ilk kabulün tekrarını alır (D3) | Tek kabul (yalnızca idempotent sağlayıcıyla, K8) |
| S17 | İki worker aynı mesajı kiralamaya çalışır | Çift | Tek `UPDATE … FOR UPDATE SKIP LOCKED` (D1) | Yalnızca biri alır |
| S18 | Sağlayıcı 30 sn'lik kiradan uzun süre yanıt vermez | Çift | HTTP zaman aşımı (5 sn) kiradan kısa; kira dolup başka bir worker mesajı alsa bile aynı anahtarı kullanır | Tek kabul (yalnızca idempotent sağlayıcıyla, K8) |
| S19 | SIGTERM (deploy, `docker compose restart`) | Kayıp | Yeni kiralama durur, gönderilmemiş kiralar bırakılır, uçuştaki istekler en fazla 10 sn içinde biter; bitmezse kira dolar (R35a) | Kayıp olmaz |
| S20 | Kiralama transaction'ı commit'ten önce ölür | Kayıp | Transaction geri alınır, mesaj `pending` kalır | Kayıp olmaz |
| S21 | Retry'da içerik farklı render edilir (ör. abonelikten çıkma token'ı yeniden üretilir) | Kayıp (mock 422 döner) | Render değişmez sürüm ve anlık görüntüden bir kez yapılıp saklanır; token mesaj kimliğinden HMAC ile türetilir (D3, D15). Yine de olursa `failed(payload_mismatch)` olur; dashboard'un başarısızlık nedenlerinde görünür (D4) | Aynı baytlar |
| S22 | Worker slot ayırtıp çöker | — | Slot boşa gider; mesaj kira dolunca yeniden kiralanır (D2) | Yalnızca verim düşer |
| S37 | Slot beklemesi kiradan uzun sürer (çok worker, büyük parti) | Çift | Slotun zamanı kiranın bitişinden sonraysa worker mesajı bırakır (D2) | Mesaj tek worker'da işlenir |
| S38 | Mesajla ilgisiz bir çökme döngüsü (OOM, yanlış ayar) | Kayıp | Yalnızca kirası dolan mesaj yeniden kiralanınca `crash_count` artar; normal kiralama, retry ve temiz bırakma saymaz. Çökme sağlayıcı deneme sayısını artırmaz (D1) | Sınırlı: yalnızca çökme anında kiralı olan mesajlar sayaç alır; art arda 5 çökme yaşayan mesaj belirsiz sonuç kuralına girer (D4) |
| S39 | Mesaj satırı yeniden oluşturulur (ör. ileride eklenecek bir "yeniden gönder" özelliği) | Çift | Mesaj kimliği (kampanya, kanal, alıcı) üzerinden UUIDv5; abonelikten çıkma token'ı mesaj kimliğinden HMAC. Anahtar da baytlar da değişmez; mock ilk kabulü tekrarlar (D3, D15) | Tek kabul (yalnızca idempotent sağlayıcıyla, K8) |

**Sağlayıcı ve 429**

| ID | Senaryo | Risk | Neyle karşılanıyor | Sonuç |
|---|---|---|---|---|
| S23 | Sağlayıcı mesajı kabul eder ama yanıt zaman aşımına uğrar | Çift | Aynı anahtarla retry → ilk kabulün tekrarı → `sent` (D3) | Tek kabul (yalnızca idempotent sağlayıcıyla, K8) |
| S24 | Kabulden önce 5xx | Kayıp | Geçici hata sayılır, backoff ile yeniden denenir (D4) | Gider |
| S25 | 429 | Kayıp | `Retry-After`'a uyulur, retry de slot alır; toplam bekleme en fazla 5 dk. Kendi hızımız 90/sn olduğu için sağlayıcının 100/sn sınırından gelen 429 beklenmez (D2, D4). | Gider |
| S26 | Bağlantı reddedilir (sağlayıcı kapalı) | Kayıp | İstek hiç gitmediği için güvenle tekrar denenir. Bağlantı hatası da deneme sayılır, backoff büyür; ilk hatadan son denemeye 50–75 sn (D4) | 30 sn'lik kesintide gider |
| S27 | 400/422 kalıcı hata | — | `failed(rejected)`; tekrar denenmez. Aynı anahtara farklı içerik 422'si ayrı tutulur: `failed(payload_mismatch)` (D4) | Gönderilmez, dashboard'da görünür |
| S28 | Denemeler tükenir ve en az biri belirsizdi (ya da mesaj kiradayken çöktü) | Kayıp / çift | Belirsiz sonuç kuralı (D4): anahtar sağlayıcıda sorgulanır. Kabul edilmişse `sent`; kayıt yoksa `failed(exhausted)`; sorgu başarısızsa ya da sonuç belirlenemiyorsa `failed(outcome_unknown)` | Belirsizlik görünür |
| S29 | mock-provider yeniden başlar | Çift | Anahtar deposu Postgres'te, kalıcı (D3) | Tekilleştirme sürer |
| S30 | mock-provider anahtarı ayırttıktan sonra, kabulü yazmadan çöker ya da takılır | Kayıp / çift | "İşleniyor" rezervasyonu 30 sn'de düşer; mesaj kabul edilmemiş sayılır ve aynı anahtarla yeniden denenir. Kabul yazımı rezervasyon token'ıyla korunur: geç kalan ilk istek kabul yazamaz, 409 alır (D3) | Gider, tek kabul |

**Servisler, veritabanı ve izin**

| ID | Senaryo | Risk | Neyle karşılanıyor | Sonuç |
|---|---|---|---|---|
| S31 | Postgres kısa süre erişilemez | Kayıp / çift | API `/readyz`'de 503 döner; worker sonucu kira bitene kadar yazmayı dener; olmazsa mesaj yeniden kiralanır ve aynı anahtarla gönderilir (R35e) | Tutarlı (çift gönderime karşı yalnızca idempotent sağlayıcıyla, K8) |
| S32 | API, gönderim sürerken yeniden başlar | — | Dağıtım worker'da yapılır, API'ye bağlı değil | Etkisiz |
| S33 | `migrate-seed` her `up`'ta yeniden çalışır | Çift | Seed idempotent; zaman kaydırma yalnızca `user_events.occurred_at`, `users.created_at` ve `seed_meta.anchor_at`'i değiştirir, mesajlara ve dondurulan kitlelere dokunmaz (D11, D24) | Etkisiz |
| S34 | Host saatleri birbirinden farklı | Kayıp / çift | Zamanlama, kira ve slotlar DB saatiyle, tek kaynaktan (`app_now()`) hesaplanır (D9) | Etkisiz |
| S35 | Tarayıcı yenilenir ya da SSE bağlantısı kopar | — | Gönderim sunucu tarafında sürer; SSE yeniden bağlanır (D7) | Etkisiz |
| S36 | İzin onaydan sonra kaldırılır | Yanlış alıcı | İzin gönderim anında yeniden kontrol edilir → `skipped(no_consent)` (R6c) | Gitmez |

### Karşılanmayan ve açık noktalar

| ID | Nokta | Etki | Durum |
|---|---|---|---|
| K1 | Sağlayıcı 429'da çok büyük bir `Retry-After` dönerse mesaj sınırsız bekler | Kampanya saatlerce bitmez | Düzeltildi (D4): `Retry-After`'a uyulur; ilk denemeden itibaren toplam bekleme 5 dk'yı aşacaksa mesaj `failed(exhausted)` olur |
| K2 | mock-provider anahtarı ayırtıp kabulü yazmadan çökerse anahtar her denemede 409 alır | Denemeler 409'la tükenir; anahtar sorgusu "işleniyor" döner ve mesaj teslim edilmeden `failed(outcome_unknown)` olur (belirsiz sonuç kuralı, D4) | Düzeltildi (D3): rezervasyon 30 sn'de düşer; geç kalan kabul rezervasyon token'ıyla engellenir (S30) |
| K3 | Slot beklemesi kiradan uzun sürerse mesaj iki worker'da işlenir | Çift gönderimi yalnızca sağlayıcının tekilleştirmesi önler | Düzeltildi (D2): slot kiranın bitişinden sonraya düşerse mesaj bırakılır (S37) |
| K4 | Deneme sayısı kiralamada artıyor; mesajla ilgisiz bir çökme döngüsü masum mesajları `failed` yapar | Görünür kayıp | Düzeltildi (D1). İlk düzeltmedeki kiralama sayacı retry'ları ve temiz bırakmaları da sayıyordu (B1). Şimdi `attempts` her sınıflandırılmış sonuçta, `crash_count` yalnızca kirası dolan mesajda artar (S38) |
| K5 | Mesaj UUID'si rastgele; satır yeniden oluşturulursa yeni anahtar doğar | İleride eklenecek bir "yeniden gönder" özelliğinde çift gönderim | Düzeltildi (D3): mesaj kimliği deterministik, UUIDv5 (S39) |
| K6 | Kampanyalar arası tekrar yok (Y8); farklı anahtarla iki kez oluşturulan kampanya da buna dahil | Aynı içerik aynı kişiye iki kez gidebilir | Bilinçli kapsam; README'ye |
| K7 | Yaklaşık 50 sn'yi aşan sağlayıcı kesintisi (retry ufku 50–75 sn) | Mesajlar `failed(exhausted)` olur, kendiliğinden yeniden kuyruğa girmez | Bilinçli sınır; README'ye |
| K8 | Gerçek sağlayıcı idempotency desteklemezse | Zaman aşımından sonra yapılan retry çift gönderebilir | Bilinçli kapsam (gerçek sağlayıcı yok; yol D3/D4'te yazılı); README'ye |
| K9 | Ortam varsayımları: izin kontrolü ile gönderim arasındaki kısa yarış (slot beklemesi kadar; normalde 1 sn'nin altında, en fazla kira süresi); Postgres'te `fsync` ve `synchronous_commit` açık; operatör tarafında çift teslim; aynı kişinin farklı adresleri | Kontrol dışı ya da varsayıma bağlı | README'ye |

K6–K9, README'nin son hâline (Faz 6) "Bilinen sınırlamalar" bölümü olarak taşınacak; bugünkü README bu bölümü henüz içermiyor.
```

### Araç çağrısı: Bash

```
{
 "command": "grep -n -iE \"sınırlama|Bilinen|K6|K7|K8|K9\" README.md | head; grep -rn \"func TestEveryScenarioHasATest\\|func TestFrozenAudienceMatchesTheCount\\|func TestGateRefusesForeignAndMalformedRequests\\|func TestLLMRequestsAreLimitedPerClient\\|func TestSQLInjectionInAGeneratedRuleIsRefused\\|func TestDockerignoresKeepEnvFilesOut\" backend | cut -c1-150"
}
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -n -iE \"backoff|jitter|MaxWait|func .*delay\" dispatch/classify.go | head -30"
}
```

#### Araç sonucu

```
98:// Backoff is the D4 delay before attempt n+1: base × 2^(n-1), capped, with a
99:// ±20 % jitter that depends only on the message and the attempt, so a
101:func Backoff(id string, attempt int, base, cap time.Duration) time.Duration {
124:// attempt is the larger of the backoff and Retry-After (R17b, Y11). At the
133:	delay := max(Backoff(st.ID, st.Attempts, cfg.BackoffBase, cfg.BackoffCap), o.RetryAfter)
134:	if st.Attempts >= cfg.MaxAttempts || st.SinceFirst+delay > cfg.MaxWait {
```

#### Araç sonucu

```
150:> **Ekran görüntüleri sahte modelle alınmıştır.** Kitle kuralı ve metinler mock-llm'in ürettiğidir; gerçek Claude'un çıktısı farklı olabilir (bkz. Bilinen sınırlamalar).
162:## Bilinen sınırlamalar
196:| `make image-scan` | İmajları bilinen zafiyetlere karşı tarar (Trivy); düzeltmesi olan kritik bulguda başarısız olur |
backend/internal/campaign/expand_test.go:284:func TestFrozenAudienceMatchesTheCount(t *testing.T) {
backend/internal/api/ratelimit_test.go:17:func TestLLMRequestsAreLimitedPerClient(t *testing.T) {
backend/internal/api/api_test.go:103:func TestGateRefusesForeignAndMalformedRequests(t *testing.T) {
backend/internal/api/segment_test.go:361:func TestSQLInjectionInAGeneratedRuleIsRefused(t *testing.T) {
backend/internal/policy/dockerignore_test.go:11:func TestDockerignoresKeepEnvFilesOut(t *testing.T) {
backend/internal/policy/scenarios_test.go:51:func TestEveryScenarioHasATest(t *testing.T) {
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 160,190p README.md; grep -rn \"R28d\\|key deseni\\|sk-ant\" web/Dockerfile scripts/*.sh 2>/dev/null | head"
}
```

#### Araç sonucu

````
Telefon genişliğinde: [kampanya sayfası](docs/img/06-telefon-kampanya.png), [kampanya listesi](docs/img/07-telefon-liste.png). Yeni kampanya sayfası: [docs/img/01-yeni-kampanya.png](docs/img/01-yeni-kampanya.png).

## Bilinen sınırlamalar

- **Gerçek Claude modeliyle denenmedi:** Geliştirme ortamında API key yoktu; bütün LLM akışı mock-llm'e karşı çalıştı.
  - **Doğrulananlar:**
    - Giden istekler Messages API'nin dokümante biçimine uyuyor: golden request testleri ve mock-llm'in gerçek API'den taklit ettiği 400 kuralları (sampling parametresi, prefill, zorunlu `tool_choice`, desteklenmeyen şema anahtarları).
    - Akış olay dizisi (`message_start` … `message_stop`), akış ortasında gelen hata, `max_tokens` ve `refusal` ele alınıyor.
    - Retry, onarım ve zaman aşımları bütün hata sınıflarında çalışıyor.
    - Modelin çıktısı ne olursa olsun şema ve içerik doğrulayıcılarından geçiyor.
  - **Doğrulanamayanlar:**
    - gerçek modelin bu prompt'larla ürettiği kuralların ve metinlerin kalitesi;
    - gecikme ve token sayıları;
    - sunucu tarafı refusal fallback'inin beta alanını API'nin kabul edip etmediği. Bu yüzden fallback varsayılan olarak kapalı.
  - **Key'i olan nasıl dener:** Key'i `.env`'e yazın, `make up`, sonra `make smoke-live`. Komut kitle ve içerik adımlarını gerçek API'yle koşar ve her çağrıyı raporlar. Fallback'i denemek için `LLM_REFUSAL_FALLBACK=on` ile `make up` ve yeniden `make smoke-live`. API alanı reddederse `LLM_REQUEST_REJECTED` görünür; o zaman ayarı `off`'a geri alın.
- **Test ortamında sağlayıcı veritabanımızı paylaşır:** Mock sağlayıcı anahtar deposunu ve istek kaydını bizimle aynı Postgres'te (ayrı şemada) tutar. `make chaos`'un db-down adımında veritabanı durunca sağlayıcı da isteklerini kaydedemez; bu yüzden o adımda istek sayısı karşılaştırılmaz. Gerçek bir SMS/e-posta sağlayıcısı bizim veritabanımızdan bağımsızdır.

## Komutlar

```bash
make help
```

| Komut | İş |
|---|---|
| `make up` / `make down` | Yığını başlatır / durdurur |
| `make reset` | Yığını durdurur ve veritabanını siler |
| `make logs` | Logları izler (`make logs SERVICE=api`) |
| `make test` | Bütün testleri container içinde, internetsiz koşar |
| `make lint` | Go, TypeScript/Vue ve GitHub Actions linter'ları |
| `make api-smoke` | Örnek ve demo brief'i çalışan yığında, nginx üzerinden API'ye koşar; onay, gönder ve iki kontrol dahil. Sonda bütün seed'e gönderin 500 ms içinde döndüğünü ölçer (R14a) |
web/Dockerfile:21:# R28d: the bundle must never carry an API key or the key's variable name;
web/Dockerfile:25:    if grep -rEl 'sk-ant-[A-Za-z0-9_-]{8,}|ANTHROPIC_API_KEY' dist; then echo 'API key pattern in dist' >&2; exit 1; fi
````

### Araç çağrısı: Bash

```
{
 "command": "sed -n 60,160p DECISIONS.md"
}
```

#### Araç sonucu

```
  - Tek kalıcı bağımlılık var.
  - Kuyruğa alma, durum geçişiyle aynı transaction'da yapılır; outbox, aktarıcı ve mutabakat gerekmez.
  - Kuyruk durumu dashboard durumuyla aynı olduğu için R20c tek sorguyla tutar.
  - Her garanti bir SQL ifadesidir ve gerçek Postgres'te test edilir.
  - B'nin avantajı (serbest yatay ölçek) yalnızca ölçek yolunda işe yarıyor. Mesaj başına durum güncellemesi B'de de Postgres'e gittiği için DB yükünü de azaltmıyor.
- **Bedel:** Büyük ölçekte kuyruğun Kafka'ya taşınması gerekir (architecture.md §9).
- **Revizyon (2026-11-30, asenkron genişletme):** Gönder transaction'ı durum geçişini ve dondurulan kitle listesini yazar; mesajları worker aynı Postgres'te bu listeden oluşturur (D1, D24). Liste bir tür outbox'tır, ama aynı veritabanında, tek transaction'la işlenir; aktarıcı ve mutabakat yine gerekmez.
- **İlgili:** R14, R15, R16, R20, R35, R37, R42.
- **Durum:** Kabul (2026-11-28; 2026-11-30'da Faz 4'te revize edildi).

## D1 — Kuyruk

- **Bağlam:** Gönderim asenkron olmalı (R14); API ya da worker yeniden başlasa da bekleyen mesaj kaybolmamalı (R14c, R35).
- **Seçenekler:**
  - (a) `messages` tablosu kuyruk olarak (`FOR UPDATE SKIP LOCKED`);
  - (b) River (Postgres tabanlı iş kütüphanesi);
  - (c) Redis Streams + outbox;
  - (d) RabbitMQ;
  - (e) süreç içi kanal (kalıcı değil, R14c'yi karşılamaz).
- **Karar:** (a).
  - Kiralama tek bir ifadedir: `UPDATE … WHERE id IN (SELECT … ORDER BY next_attempt_at LIMIT n FOR UPDATE SKIP LOCKED)`. İfade durumu `in_flight` yapar, yeni bir `lease_token` verir ve `next_attempt_at = app_now() + 30 sn` yazar (`app_now()`: D9).
  - Böylece kirası dolan mesaj yeniden "zamanı gelmiş" olur: tek koşul, tek kısmi indeks.
  - Kiralama, HTTP çağrısından önce commit edilir.
  - **İki sayaç:**
    - `attempts` (sağlayıcı deneme sayısı) her sınıflandırılmış sağlayıcı sonucunda artar; bağlantı reddi ve DNS hatası da buna dahildir. Backoff ve 6 deneme sınırı bu sayıya bağlıdır (D4).
    - `crash_count` yalnızca kirası dolmuş bir mesaj yeniden kiralanırken, kiralama ifadesinin içinde artar. `pending` ya da `retry`'dan yapılan normal kiralama ve temiz bırakma bu sayacı artırmaz.
    - `crash_count` 5'e ulaşınca worker mesajı göndermez; belirsiz sonuç kuralı uygulanır (D4).
  - SIGTERM'de yeni kiralama yapılmaz ve gönderilmemiş kiralar bırakılır (temiz bırakma). Bırakılan mesaj kiralanmadan önceki durumuna döner: `attempts = 0` ise `pending`, değilse `retry`. Entrypoint exec biçiminde olduğu için sinyal binary'ye ulaşır.
- **Gerekçe:** Kuyruğa alma durum geçişiyle aynı transaction'da yapılır; ayrı bir kuyruk sistemi ve çift yazma yoktur.
  - Worker'ı sürekli çökerten ("zehirli") bir mesaj en fazla 5 çökmeden sonra sonuca bağlanır.
  - Sağlayıcı kesintisi `crash_count`'u değil `attempts`'ı artırır. Backoff büyür ve 30 sn'lik kesinti retry ufku içinde kalır (R35d).
  - Mesajla ilgisiz bir çökme döngüsünde yalnızca o an kiralı olan mesajlar sayaç alır (S38).
  - Çökme sayacı için bir "gönderim başladı" işareti de düşünüldü. HTTP çağrısından hemen önce yazılırsa slot ile HTTP arasına DB işi girer (D2). Toplu render adımında yazılırsa kiralamayla neredeyse aynı ana denk gelir ve render sırasında çöken mesajı hiç saymaz.
- **Bedel:** Verim tavanı Postgres'e bağlı; saniyede 200 mesajda önemsiz. Büyük ölçekte Kafka'ya geçiş gerekir.
- **Revizyon (2026-11-29):** Kiralama sayısı ile sağlayıcı deneme sayısı ayrıldı (K4; senaryo S38, architecture.md §10).
- **Revizyon (2026-11-29, bağımsız inceleme):** İlk revizyonda bağlantı hataları deneme sayılmıyor, her retry ise kiralama sayacını artırıyordu; 30 sn'lik kesintide mesajlar yaklaşık 20 sn'de `failed` oluyordu (B1). Kiralama sayacının yerini `crash_count` aldı. Zaman `app_now()`'dan okunur (B2).
- **Revizyon (2026-11-30, asenkron genişletme; kullanıcı kararları):** Mesajlar artık gönder transaction'ında değil, worker'ın genişletme transaction'ında oluşturulur (D24). Gönder transaction'ı durum geçişini, kanal başına dondurulan kitle listesini (`send_audiences`) ve idempotency kaydını yazar. Kampanya satırı (`sending`, `expanded_at` boş) ve liste genişletilecek işin kaydıdır, aynı veritabanında; aktarıcı ve mutabakat gerekmez. Genişletme idempotenttir: satır kilidi `SKIP LOCKED`, kimlik `message_id()`, çakışmada `ON CONFLICT DO NOTHING`. Yarıda kalan bir genişletme geri alınır. Hata veren kampanya o geçişte atlanır, sonrakileri bekletmez; bir sonraki geçişte yeniden denenir. Kuyruk durumu yine dashboard durumuyla aynıdır (R20c).
- **İlgili:** R14, R16, R17, R35.
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).

## D2 — Kanal başına global 100/sn (birden çok worker olsa bile)

- **Bağlam:** Kanal başına sağlayıcı çağrıları (retry'lar dahil) herhangi bir kayan 1 sn'lik pencerede 100'ü aşmamalı; sınır tüm kampanyalar ve worker'lar için ortak olmalı. Hata enjeksiyonu kapalıyken ortalama ≥ 80/sn verim sağlanmalı (R15, Y10).
- **Seçenekler:**
  - (a) Postgres'te kanal başına patlamasız GCRA satırı;
  - (b) kanal başına lider (advisory lock) + yerel limitleyici;
  - (c) Redis'te GCRA;
  - (d) worker başına 100/N;
  - (e) `golang.org/x/time/rate` + "tek worker" kuralı.
- **Karar:** (a).
  - Ayırtma tek bir ifadedir: `UPDATE rate_limits SET tat = greatest(tat, app_now()) + n·I RETURNING …`. Her worker n slotluk bir parti ayırtır ve ilk slota kalan *göreli* süreyi bekler; host saatleri farklı olsa da sonuç değişmez.
  - **Dağıtım sırası:** Kiralamadan hemen sonra izin kontrolü ve render/saklama tek bir toplu yazımla yapılır. Slotlar ondan sonra ayırtılır. Slot ile HTTP çağrısı arasında DB işi yoktur; sonuç HTTP'den sonra yazılır.
  - Slotunu 5 ms'den fazla kaçıran gönderim yeni slot ayırtır. Retry'lar da slot alır.
  - Hız 90/sn'ye ayarlanır (I ≈ 11,1 ms).
    - Gönderimler slotlarından en fazla D kadar geç kalırsa herhangi bir 1 sn'lik pencerede en fazla ⌊90 × (1 + D)⌋ + 1 gönderim olur: D = 0 iken 91, D = 100 ms iken 100.
    - D, DB tur süresindeki dalgalanma ile 5 ms'lik geç kalma payının toplamıdır. Gönderim slotundan erken çıkamaz, çünkü bekleme yanıt geldikten sonra başlar.
    - 90/sn, R15c'nin ≥ 80/sn alt sınırını da korur.
  - Kanal başına 64 gönderici ve `MaxIdleConnsPerHost ≥ 64` kullanılır. Little yasasına göre 90/sn × 0,5 sn gecikme ≈ 45 eşzamanlı istek gerekir. Go'nun varsayılanı 2'dir; değiştirilmezse R15c tutmaz.
  - pgx havuzu kanal başına gönderici sayısından büyük tutulur; sonuç yazımları kiralamayı ve slot ayırtmayı bekletmez. Slot kaçırma sayısı bir metrikle izlenir.
- **Gerekçe:** Worker sayısından bağımsız olarak doğru; lider seçimi yok; durum yeniden başlatmada kaybolmaz.
  - (b) lider değişiminde bekleme ve "zombi lider" sorunları getirir.
  - (c) ek bir bileşen ister.
  - (d) worker sayısı değişince bozulur.
  - (e) sayacı süreç belleğinde tutar; iki replikada kanal toplamı 200/sn olur.
- **Bedel:** Her partide bir DB turu. Slot ayırtıp çöken bir worker yalnızca verimi biraz düşürür, sınırı aşmaz.
- **Review notu (2026-11-28):** Tek worker'da `x/time/rate` yeter miydi diye soruldu.
  - Yeterdi, ama yalnızca tek worker garanti edilebilirse. Bu garanti kırılgan: `docker compose up --scale worker=2` (R37c), ikinci bir compose projesi ya da eskisi kapanmadan başlayan yeni konteyner sınırı sessizce ikiye katlar. Yerel sayaç da yeniden başlatmada sıfırlanır.
  - Kullanılsaydı burst 1 olmak zorundaydı (`rate.NewLimiter(90, 1)`). Burst 100 ile sistem boşta kaldıktan sonra 100 mesajı birden gönderir; bir saniyelik pencerede yaklaşık 200 mesaj olur ve R15a bozulur.
  - Sonuç: "birden çok worker olsa bile" koşulu için veritabanı satırı tutuldu.
- **Revizyon (2026-11-29):** Ayırtılan slotun zamanı kiranın bitişinden sonraysa worker mesajı bırakır; slot boşa gider ama mesaj iki worker'da işlenmez (K3; senaryo S37).
- **Revizyon (2026-11-29, bağımsız inceleme):** Önceki metinde slotlar ayırtıldıktan sonra mesaj başına DB işi yapılıyor, havuz boyutu tanımsız kalıyordu. "En fazla 96" sınırı da sıfır gecikme dalgalanması varsayıyordu (B4). Dağıtım sırası değişti, hız 95/sn'den 90/sn'ye indi ve sınırın dayandığı varsayım açık yazıldı. Zaman `app_now()`'dan okunur (B2).
- **Revizyon (2026-11-30, Faz 4 M4):** Uygulamada kesinleşenler. Slot aralığı mikrosaniyeye yukarı yuvarlanır (90/sn'de 11.112 µs). Slot ayırma ifadesi kendi süresini (`clock_timestamp() - now()`) döndürür ve worker bunu beklemeden düşer: satır kilidinde bekleyen bir ifade bütün partiyi geç göndermez. Worker son slot 250 ms'ye yaklaşınca yeniden kiralar, kanal başına en fazla 128 mesaj tutar ve en fazla 64 HTTP isteği açar; gecikme kontrolü bu sınır alındıktan sonra, istekten hemen önce yapılır. İki havuz: kontrol 4 (kiralama, slot, finalizer), sonuç 16. Sağlayıcı istemcisi bağlantı sınırı koymaz ve `net/http`'nin isteği kendiliğinden yeniden göndermesini kapatır (`GetBody` boş): sağlayıcıya her varış, worker'ın kaydettiği bir denemedir.
- **Revizyon (2026-11-30, M4 kod incelemesi):** Parti boyu, bir kiraya sığan slot sayısıyla sınırlanır (en az 1, en fazla 64): 30 sn'lik kirada 1/sn'de 23, 2/sn'de 47. Yoksa düşük hızda ayrılan slotların bir kısmı geri verilir ve gerçek hız sınırın çok altında kalırdı (R15d). Kira sonu kontrolü (S37) geç kalıp yeni slot alan istek için de yapılır. Kiralama ifadesi kapanışta da sonuna kadar koşar; kapanış sırasında alınan mesajlar hemen bırakılır. İptal edilen bir ifade yine de commit olmuş olabilirdi; o zaman mesajlar kira dolana kadar bekler ve çökme sayacı artardı (D1).
- **İlgili:** R15, R37, Y10.
- **Revizyon (2026-12-01, Faz 4 kapanış incelemesinin bulgusu):** Bir slot, istek ve ardından gelebilecek durum sorgusu (son belirsiz denemede, D4) kiranın içinde bitecekse kullanılır: iki zaman aşımı ve yazım için 1 sn. Önceden tek zaman aşımı sayılıyordu; durum sorgusu kiradan taşabilirdi. Parti boyu da buna göre: 30 sn'lik kirada 3/sn'de 56, 2/sn'de 37, 1/sn'de 18 (`TestBatchFitsTheLease`, `TestASlotLeavesRoomForTheStatusQuery`).
- **Revizyon (2026-12-01, Faz 5, M4 CI koşuları ve kullanıcı kararı): slotlar veritabanı saatinde, her worker'da aynı anda.**
  - **Bulgu:** M4'ün CI koşusunda (ce6d5c1) demo gönderiminde sağlayıcı bir saniyede 104 SMS isteği kaydetti ve kendi sınırlayıcısı 5'ini 429'la geri çevirdi. send-check'e bizim tarafın tepe değeri eklendikten sonraki koşuda (a1bf432) örnek brief'in SMS'inde bizim taraf bir saniyede 106 istek gönderdi, sağlayıcıya 106 vardı ve 6'sı 429 aldı; tüm seed'in SMS'i 100/100'de, chaos adımları 91–94'te kaldı. İki taraf her satırda eşitti: fazlalık gönderdiğimiz anda oluşuyordu, varışta değil. Kayıp ve çift 0.
  - **Neden:** Bir partinin zamanları, slot ayırtma ifadesinin yanıtının geldiği andan sayılıyordu. Yanıt geç gelirse (meşgul makinede commit ya da ağ) parti slotlarından geç çıkar; hemen yanıtlanan sonraki parti onun üstüne biner. Bu, yukarıdaki sınırın kendisidir: ⌊90 × (1 + D)⌋ + 1, D ≈ 170 ms iken 106. CI'da DB tur süresinin dalgalanması varsayılan 100 ms'yi aştı. Yerelde 16 meşgul döngüyle CPU aç bırakıldığında tepe 91'den 94'e çıktı, sınıra yaklaşmadı.
  - **İlk düzeltme (a9108fb):** Her worker kendi gönderimlerini kanal başına yerel bir GCRA ile aralar. Bu bir worker'ın kendi partilerinin örtüşmesini önler, ama iki worker'da partiler paylaşılan satırda sırayla dizilir (A1, B1, A2, B2): A2'nin yavaş yanıtı B2'nin başına biner ve iki yerel kontrol de bunu görmez.
  - **Karar (kullanıcı):** Ortak zaman referansı. Saniyede 100 sınırı case'in kesin kuralıdır ve bütün worker'lar için ortaktır; yalnızca tek worker'da sağlamak yetmez.
    - Slot zamanları veritabanı saatindedir (`clock.app_now`). Ayırtma ifadesi, saati okuduğu anı da döndürür; worker isteğin çıktığı ve yanıtın geldiği anları kendi saatinde ölçer. Her ayırtma bir örnektir: ifade saati bu iki anın arasında bir yerde okudu, orta nokta en fazla tur süresinin yarısı kadar yanılır.
    - Worker slotları kendi saatine, son 30 sn'deki en kısa tur süreli örnekle çevirir. Yavaş yanıt eşlemeyi oynatmaz; parti slotlarının anında çıkar. Yanıt geldiğinde geçmiş olan slot, geç kalan gönderim gibi yeni slot alır. Bu yüzden bir worker ne kendi önceki partisine ne başka bir worker'ın partisine biner.
    - Saat sıçraması (testlerin DB saatini ileri alması, makinenin uyuması): yeni örnek eşlemeden, iki örneğin tur süreleri ve 20 ms'lik payın izin verdiğinden fazla ayrışırsa eski örnekler atılır.
    - Boştaki kanalda ilk slot şimdiden 25 ms sonradır, olağan yanıt ilk slotu kaçırmasın. Faz 4 M4 revizyonundaki "ifade kendi süresini döndürür" yöntemi bununla değişti.
    - Yerel GCRA ikinci güvence olarak kalır: eşleme bir an yanlışsa (ilk örnek yavaş bir yanıttan geldiyse) worker'ın kendi gönderimleri yine aralıklı çıkar. Teorik sonraki gönderim anı her kabulde bir aralık ilerler; 5 ms'lik pay birikmez. Erken kalan gönderim, geç kalan partinin kuyruğu da olabilir, sonraki partinin başı da; yeni slot alır.
    - Yeni slot alan gönderimler `scc_send_slot_misses_total`'a sayılır.
  - **Ölçüm (20/sn, sınır 21; tek worker'da ilk, iki worker'da üçüncü partinin ayırtma yanıtı 400 ms bekletilir):**

    | Kod | Tek worker | İki worker |
    |---|---|---|
    | Eski eşleme, yerel GCRA yok | 26–28 | 28–29 |
    | Yalnızca yerel GCRA (a9108fb) | 21 | 28 |
    | Ortak zaman referansı | 21 | 21 |

    Gönderilen ve varan tepe her koşuda eşitti. `TestASlowReservationReplyDoesNotStackBatches`, `TestASlowReservationReplyKeepsTwoWorkersApart` (ikisi de bekletilen partiden hemen sonra slot alınmış olduğunu, yani örtüşmenin kurulduğunu doğrular), `TestClockMappingIgnoresSlowReplies`, `TestClockMappingFollowsAJump`, `TestClockMappingForgetsOldSamples`. Önceki 50/sn'lik test 51'lik sınırda gönderim anlarındaki oynamaya yalnızca 15–20 ms pay bırakıyordu; 20/sn'de pay yaklaşık 45 ms.
  - **Alternatifler (seçilmedi):** Sonraki partiyi öncekinin bitişine kaydırmak (tek worker'da yeter, ama worker'ı paylaşılan takvimin gerisinde bırakır; iki worker'da onun geç gönderimleri her parti sınırında öbür worker'ın slotlarına biner). Yalnızca yerel GCRA (tek worker'ı kapsar). Hızı düşürmek (kullanıcı istemedi).
  - **Bedel:** Yanıtı geç gelen partinin geçmişte kalan slotları boşa gider ve tek tek yeniden ayırtılır (tek worker testinde 8 slot); verim o an düşer. Eşlemenin hatası en kısa tur süresinin yarısı kadardır; iki worker arasında kalabilecek örtüşme bu hatalar kadardır (yerelde birkaç ms).
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).

## D3 — Çift gönderimin önlenmesi
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend && grep -rn -iE \"MaxConns|pool.*[0-9]+\" internal/worker/*.go internal/db/*.go cmd/scc/*.go | grep -v _test | head; grep -n \"func TestBatchFitsTheLease\\|func TestASlotLeavesRoomForTheStatusQuery\\|func TestASlowReservationReplyDoesNotStackBatches\\|func TestASlowReservationReplyKeepsTwoWorkersApart\\|func TestClockMapping\" -r internal | cut -c1-120"
}
```

#### Araç sonucu

```
internal/db/db.go:88:func poolConfig(c ConnInfo, maxConns int32) (*pgxpool.Config, error) {
internal/db/db.go:93:	cfg.MaxConns = maxConns
internal/db/db.go:109:func NewPool(ctx context.Context, c ConnInfo, maxConns int32) (*pgxpool.Pool, error) {
internal/db/db.go:110:	cfg, err := poolConfig(c, maxConns)
cmd/scc/main.go:85:	pool, err := db.NewPool(ctx, db.Compose(db.RoleApp, env.String("APP_DB_PASSWORD")), 10)
cmd/scc/main.go:149:	// Two pools (D2): leases, slots and the finalizer never wait behind
cmd/scc/main.go:152:	control, err := db.NewPool(ctx, info, 4)
cmd/scc/main.go:158:	results, err := db.NewPool(ctx, info, 16)
internal/dispatch/pacing_test.go:127:func TestASlowReservationReplyDoesNotStackBatches(t *testing.T) {
internal/dispatch/pacing_test.go:141:func TestASlowReservationReplyKeepsTwoWorkersApart(t *testing.T) {
internal/dispatch/classify_test.go:157:func TestBatchFitsTheLease(t *testing.T) {
internal/dispatch/classify_test.go:174:func TestASlotLeavesRoomForTheStatusQuery(t *testing.T) {
internal/dispatch/clock_test.go:10:func TestClockMappingIgnoresSlowReplies(t *testing.T) {
internal/dispatch/clock_test.go:27:func TestClockMappingFollowsAJump(t *testing.T) {
internal/dispatch/clock_test.go:43:func TestClockMappingForgetsOldSamples(t *testing.T) {
```

### Araç çağrısı: Bash

```
{
 "command": "for n in $(grep -ohE 'Test[A-Z][A-Za-z0-9_]+' DECISIONS.md docs/architecture.md | sort -u); do if ! grep -rqE \"func $n\\b|func $n\\(\" backend scripts 2>/dev/null; then echo \"MISSING $n: $(grep -nE \"\\b$n\\b\" DECISIONS.md docs/architecture.md | cut -d: -f1,2 | tr '\\n' ' ')\"; fi; done"
}
```

#### Araç sonucu

```
(Bash completed with no output)
```

### Araç çağrısı: Bash

```
{
 "command": "grep -ohE '`[A-Za-z0-9_./<>-]+\\.(go|ts|sh|sql|vue|json|yaml|yml|txt|md|spec)`|`[a-z0-9_-]+\\.spec`|`[a-zA-Z0-9_/.-]+/[a-zA-Z0-9_./-]+`' DECISIONS.md docs/architecture.md | sort -u | tr -d '`' > /private/tmp/claude-501/-Users-<kullanici>-Desktop-case-study-claude/5e0b3c44-c337-419f-84a1-1c1c5db697b2/scratchpad/paths.txt; wc -l < /private/tmp/claude-501/-Users-<kullanici>-Desktop-case-study-claude/5e0b3c44-c337-419f-84a1-1c1c5db697b2/scratchpad/paths.txt; cat /private/tmp/claude-501/-Users-<kullanici>-Desktop-case-study-claude/5e0b3c44-c337-419f-84a1-1c1c5db697b2/scratchpad/paths.txt | tr '\\n' ' '"
}
```

#### Araç sonucu

```
      62
./.env ./path /api/meta /api/status /conditions/0/op /en/email_body DECISIONS.md actions/checkout ai-sessions/README.md anthropic-sdk-go/v2 api/languages_test.go application/json audit.spec.ts audit.spec content-stream.spec.ts content/sets_test.go docs/api.md docs/architecture.md docs/img/ docs/requirements.md encoding/json font.spec.ts gate.go github.com/santhosh-tekuri/jsonschema/v6 golang.org/x/text golang.org/x/time/rate google/jsonschema-go hardening_test.go internal/api/schedule_test.go internal/apperr internal/config internal/dispatch/state.go internal/dispatch internal/llm/prompts/segment.v1.txt internal/textx jsonschema/v6 languages.spec.ts llm-calls.spec log/slog math/rand net/http package.json pgx/v5 prometheus/client_golang redesign.spec.ts santhosh-tekuri/jsonschema/v6 schedule.spec.ts scripts/e2e.sh scripts/image-scan/postgres.ignore segment-generate.spec.ts send-flow.spec.ts send-flow.spec testing/synctest testkit/send_check.sql ui-gaps.spec.ts web/.dockerignore web/e2e/ web/src/i18n/errors.ts web/src/styles/base.css worker/languages_test.go x/time/rate xeipuuv/gojsonschema
```

### Araç çağrısı: Bash

```
{
 "command": "for f in audit.spec.ts content-stream.spec.ts font.spec.ts languages.spec.ts llm-calls.spec redesign.spec.ts schedule.spec.ts segment-generate.spec.ts send-flow.spec.ts ui-gaps.spec.ts api/languages_test.go content/sets_test.go hardening_test.go internal/api/schedule_test.go worker/languages_test.go testkit/send_check.sql scripts/image-scan/postgres.ignore web/.dockerignore web/src/styles/base.css internal/llm/prompts/segment.v1.txt gate.go; do r=$(find . -path ./node_modules -prune -o -path '*/node_modules' -prune -o -path \"*$f*\" -print 2>/dev/null | grep -v node_modules | head -2 | tr '\\n' ' '); echo \"$f => ${r:-MISSING}\"; done"
}
```

#### Araç sonucu

```
audit.spec.ts => ./web/src/__tests__/audit.spec.ts 
content-stream.spec.ts => ./web/src/__tests__/content-stream.spec.ts 
font.spec.ts => ./web/src/__tests__/font.spec.ts 
languages.spec.ts => ./web/src/__tests__/languages.spec.ts 
llm-calls.spec => ./web/src/__tests__/llm-calls.spec.ts 
redesign.spec.ts => ./web/src/__tests__/redesign.spec.ts 
schedule.spec.ts => ./web/src/__tests__/schedule.spec.ts 
segment-generate.spec.ts => ./web/src/__tests__/segment-generate.spec.ts 
send-flow.spec.ts => ./web/src/__tests__/send-flow.spec.ts 
ui-gaps.spec.ts => ./web/src/__tests__/ui-gaps.spec.ts 
api/languages_test.go => ./backend/internal/api/languages_test.go 
content/sets_test.go => ./backend/internal/content/sets_test.go 
hardening_test.go => ./backend/internal/dispatch/hardening_test.go 
internal/api/schedule_test.go => ./backend/internal/api/schedule_test.go 
worker/languages_test.go => ./backend/internal/worker/languages_test.go 
testkit/send_check.sql => ./backend/internal/testkit/send_check.sql 
scripts/image-scan/postgres.ignore => ./scripts/image-scan/postgres.ignore 
web/.dockerignore => ./web/.dockerignore 
web/src/styles/base.css => ./web/src/styles/base.css 
internal/llm/prompts/segment.v1.txt => ./backend/internal/llm/prompts/segment.v1.txt 
gate.go => ./backend/internal/api/gate.go
```

### Araç çağrısı: Bash

```
{
 "command": "for x in $(grep -ohE '`[a-z]+\\.[A-Z][A-Za-z0-9]+`' DECISIONS.md docs/architecture.md | tr -d '`' | sort -u); do p=${x%%.*}; i=${x#*.}; d=backend/internal/$p; if [ -d \"$d\" ]; then grep -rqE \"(func|type|var|const)? *(\\([^)]*\\) )?$i\\b\" $d --include='*.go' 2>/dev/null || grep -rqE \"\\b$i\\b\" $d || echo \"MISSING $x\"; else echo \"NOPKG $x\"; fi; done"
}
```

#### Araç sonucu

```
NOPKG context.WithoutCancel
NOPKG httptrace.WroteHeaders
NOPKG json.Unmarshal
NOPKG os.Getenv
NOPKG strings.ToLower
NOPKG time.Now
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 160,300p DECISIONS.md"
}
```

#### Araç sonucu

```
- **Bağlam:** Aynı kişiye aynı mesaj iki kez gitmemeli (R16); retry de var. İki gereksinim, sağlayıcının mesajı kabul edip yanıtın kaybolduğu anda çatışır (Y9).
- **Seçenekler:**
  - (a) at-least-once + idempotent alıcı;
  - (b) at-most-once: zaman aşımında retry yok, `unknown` + mutabakat;
  - (c) yalnızca sağlayıcı tarafında tekilleştirme.
- **Karar:** (a). Koruma katmanları:
  - **DB:** Tekil kısıtlar (kampanya, kanal, alıcı) ve (kampanya, kanal, normalize adres). Gönder CAS'ı ve `INSERT … ON CONFLICT DO NOTHING` aynı transaction'da.
  - **Worker:** Sonuç yazımları kira token'ıyla korunur. Mesaj kimliği (kampanya, kanal, alıcı) üzerinden UUIDv5 ile deterministik üretilir ve `Idempotency-Key` olarak kullanılır; satır yeniden oluşturulsa da anahtar aynı kalır. İçerik bir kez render edilip saklanır; her denemede bayt olarak aynı içerik gönderilir. Abonelikten çıkma token'ı da mesaj kimliğinden türetilir (D15); yeniden oluşturulan satır aynı baytları üretir.
  - **mock-provider:** Anahtarı alır almaz atomik olarak ayırtır ve kalıcı saklar (Postgres'te `mock_provider` şeması). Yanıtları:
    - önceden kabul edilmişse ilk kimlikle 200 (tekrar);
    - hâlâ işleniyorsa 409 (retry edilebilir);
    - içerik farklıysa 422; yanıttaki hata kodu bunu alıcının reddinden ayırır;
    - 30 sn içinde tamamlanmayan "işleniyor" rezervasyonu düşer (`app_now()` ile); mesaj kabul edilmemiş sayılır ve aynı anahtarla yeniden denenebilir (K2).
  - **Korumalı kabul (mock):** Rezervasyon bir token taşır; kabul `UPDATE … WHERE key = $k AND reservation_token = $t` ile yazılır. Süresi dolup başka bir isteğe geçen rezervasyonun geç kabulü atılır ve o isteğe 409 döner (S30).
  - **Belirsiz sonuç** (kabul edildi, yanıt kayboldu): retry → tekrar yanıtı → `sent`. Denemeler tükenirse belirsiz sonuç kuralı uygulanır (D4).
- **Gerekçe:** Retry ile "iki kez gitmez" kuralını birlikte sağlayan yol budur: at-least-once teslim + idempotent alıcı = etkin olarak bir kez. (b) mesaj kaybettirir; (c) tek başına kırılgandır.
- **Bedel:** Sağlayıcının idempotency desteğine dayanır. Desteklemeyen sağlayıcıda retry'dan önce istemci referansıyla durum sorgulanır; mock bunun için anahtarla bir durum endpoint'i sunar. Testler yinelenenleri anahtarla değil (kampanya, kanal, adres) ile sayar.
  - S13, S14, S16, S18, S23, S31 ve S39'da çift gönderimi yalnızca bu katman önler. Bu katman, bizim yazdığımız ve sistemle aynı Postgres'i paylaşan mock'tur. Bu yüzden o satırlar "yalnızca idempotent sağlayıcıyla" notunu taşır (K8).
- **Revizyon (2026-11-29):** Rezervasyon zaman aşımı (K2) ve deterministik mesaj kimliği (K5) eklendi; senaryolar architecture.md §10'da (S30, S39).
- **Revizyon (2026-11-29, bağımsız inceleme):** Süresi dolan rezervasyonun geç kabulü iki kabul üretebiliyordu; kabul yazımı rezervasyon token'ıyla korundu (B6). Rastgele abonelikten çıkma token'ı yeniden oluşturulan satırda farklı bayt üretiyordu; token deterministik oldu (B7). Yalnızca sağlayıcıya dayanan senaryolar işaretlendi (B13).
- **Revizyon (2026-11-30, Faz 4):** Mesaj kimliği SQL'de üretilir: `message_id(kampanya, kanal, alıcı)`, `uuid-ossp` uzantısının `uuid_generate_v5`'iyle, sabit bir ad alanı üzerinden `kampanya/kanal/alıcı` metninden. Gönder transaction'ındaki `INSERT … SELECT` kimliği veritabanında üretmek zorunda (aynı günkü asenkron revizyonla bu `INSERT` worker'ın genişletmesine taşındı).
  - Alternatif: kimliği Go'da üretmek. Alıcıların uygulama belleğine yüklenmesini gerektirir (R37a).
  - Alternatif: `pgcrypto` ile v5'i elle kurmak. Daha çok kod, aynı sonuç.
  - `TestMessageIDIsDeterministic` aynı girdinin aynı kimliği, farklı kanalın farklı kimliği verdiğini sınar.
- **Revizyon (2026-11-30, asenkron genişletme):** Mesajların `INSERT … SELECT`'i artık worker'ın genişletme transaction'ındadır ve gönderde dondurulan listeden okur (D24). Kimlik yine SQL'de üretilir, yeniden denenen bir genişletme aynı kimlikleri verir.
- **İlgili:** R16, R18, R33, Y8, Y9.
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4 uygulamasıyla).

## D4 — Retry'ın uygulanması

- **Bağlam:** Geçici hatalar backoff ile yeniden denenmeli. 429'da `Retry-After`'a uyulmalı. Bekleyen bir mesaj diğerlerini durdurmamalı (R17).
- **Seçenekler:**
  - (a) bekleme mesaj satırında (`next_attempt_at`);
  - (b) worker belleğinde uyuma ya da zamanlayıcı;
  - (c) RabbitMQ DLX ya da Redis ZSET ile gecikme kuyruğu.
- **Karar:** (a).
  - Geçici hatada durum `retry` olur: `next_attempt_at = app_now() + backoff`.
    - Backoff 2 sn × 2ⁿ; n = `attempts` − 1 ve bağlantı hataları da sayılır (D1). Tavan 60 sn, ±%20 jitter, en fazla 6 deneme; ilk hatadan son denemeye kadar 50–75 sn.
    - 429'da max(`Retry-After`, backoff). `Retry-After`'a her zaman uyulur; ama ilk denemeden itibaren toplam bekleme 5 dk'yı aşacaksa mesaj beklemez, `failed(exhausted)` olur (K1).
  - Kiralama sorgusu, zamanı gelen mesajı yeniden alır.
  - Hata sınıfları:

    | Durum | Sınıf | Davranış |
    |---|---|---|
    | Bağlantı reddedildi, DNS hatası | İstek hiç gitmedi | Güvenle retry; deneme sayılır |
    | İstek gittikten sonra zaman aşımı ya da bağlantı kopması | Belirsiz | Retry (idempotency sayesinde güvenli) |
    | 5xx, 429, 409 ("işleniyor") | Geçici | Retry |
    | 400, 422 (alıcı ya da içerik geçersiz) | Kalıcı | `failed(rejected)` |
    | 422 (aynı anahtar, farklı içerik) | Bizim hatamız | `failed(payload_mismatch)` + metrik; retry yok |

  - **Belirsiz sonuç kuralı:** Denemelerden biri belirsizse ya da mesaj kiradayken çökme yaşadıysa (`crash_count` > 0), denemeler bitince anahtar sağlayıcıda sorgulanır:
    - kabul edilmişse `sent`;
    - kayıt yoksa `failed(exhausted)`;
    - sorgu başarısızsa ya da sonuç belirlenemiyorsa (hâlâ "işleniyor") `failed(outcome_unknown)`.

    Belirsiz deneme yoksa sorgu yapılmaz; denemeler tükenince mesaj `failed(exhausted)` olur. Aynı kural, `crash_count` sınırına ulaşan mesaja da uygulanır (D1).
- **Gerekçe:** Kimse uyumaz, yeniden başlatmada bir şey kaybolmaz, bekleyen mesaj arkadakileri durdurmaz (head-of-line blocking yok). Ek bileşen gerekmez. (b) çökmede kaybolur ve kuyruğu tıkar; (c) yeni bir bileşen getirir.
- **Bedel:** Yaklaşık 250 ms'lik yoklama ayrıntısı. Zamanı gelenleri seçen sorgu için kısmi indeks şart.
- **Revizyon (2026-11-29):** Toplam bekleme sınırı eklendi (K1); önceki metinde büyük bir `Retry-After` mesajı sınırsız bekletebiliyordu. `Retry-After`'ı 60 sn'ye kırpmak da düşünüldü, ama R17b'yle (`Retry-After` dolmadan retry yok) çeliştiği için alınmadı.
- **Revizyon (2026-11-29, bağımsız inceleme):** Bağlantı hataları deneme sayılır (B1). Aynı anahtara farklı içerik için gelen 422 artık `failed(rejected)` değil `failed(payload_mismatch)` olur (B7). Belirsiz sonuç için tek kural yazıldı (B11). Zaman `app_now()`'dan okunur (B2).
- **Revizyon (2026-11-30, Faz 4 M4):** `Retry-After` saniye ya da HTTP tarihidir; tarih yanıtın `Date` başlığına göre okunur, negatif, kesirli ya da okunamayan değer yok sayılır. 409 (aynı anahtar işleniyor) belirsiz sayılır. Denemeler ya da 5 dakika bitince belirsiz bir deneme olmuşsa sağlayıcıya anahtar sorulur; bu durum sorgusu slot almaz (yalnızca tükenen ya da çok çöken mesajda). Jitter mesaj kimliği ve deneme numarasından gelir, aynı karar aynı beklemeyi verir. Her deneme sonuç yazımıyla aynı ifadede `send_attempts`'e kaydedilir (D24).
- **Revizyon (2026-11-30, M4 kod incelemesi):** Belirsiz denemesi olan (ya da çökmüş) bir mesajın alıcısı izni kaldırırsa ya da adresi değişirse mesaj yeniden gönderilmez. Ama doğrudan "atlandı" da olmaz: sağlayıcıya anahtarı sorulur. Kabul edilmişse `sent`, kaydı yoksa `skipped` (`no_consent` ya da `invalid_contact`), hâlâ işleniyorsa `failed(outcome_unknown)`. Yoksa sağlayıcının kabul ettiği mesaj dashboard'da "atlandı" görünür, send-check tutmazdı (D24). Durum sorgusunda yalnızca sağlayıcının kendi `{"status":"not_found"}` yanıtı "kayıt yok" sayılır; başka her 404 belirsizdir.
- **Revizyon (2026-11-30, Faz 4 kapanışı):** Sağlayıcının 408'i (istek zaman aşımı) geçicidir ve yeniden denenir; kapanış incelemesine kadar kalıcı sayılıyordu (`TestClassifyFollowsD4`).
- **İlgili:** R16, R17, R35.
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).

## D5 — Segment kuralının temsili

- **Bağlam:** LLM'in ürettiği kural backend'de doğrulanmalı; LLM asla SQL üretmemeli (R3). Kural insan-okunur gösterilebilmeli (R5) ve kanonik değerlere eşlenmeli (R31).
- **Seçenekler:**
  - (a) düz, sürümlü, beyaz listeli JSON DSL;
  - (b) LLM'e ayrıştırıcı izin listesiyle SQL yazdırmak;
  - (c) özyinelemeli AST (JSONLogic benzeri);
  - (d) bellekte değerlendirilen CEL ifadeleri.
- **Karar:** (a) `segment.v1`: `status` (`ok` ya da `uninterpretable`), `reason`, `conditions[{field, op, value / values, window_days}]`, `unmapped[]`, `channel_hint`.
  - **Yorumlanamayan brief:** Model brief'i kurala dökemiyorsa `status = uninterpretable` ve kısa bir `reason` döner; `conditions` boş kalır.
    - Bu nihai bir sonuçtur: onarım denenmez, segment sürümü yazılmaz.
    - Arayüz nedeni düz metin olarak gösterir ve brief'in düzeltilmesini ister (R2d).
    - mock-llm tanımadığı brief'te bu sonucu döner (R29e).
  - **Şema:** `field` ve `op`, alan tipi başına bir `anyOf` dalında `enum`/`const` olarak tanımlanır (structured outputs bunu destekler). Sayı aralıkları sunucuda kontrol edilir; structured outputs `minimum`/`maximum` desteklemez.
  - **Ham bayt doğrulaması:** Önce ham bayt JSON şemaya göre doğrulanır. Nedeni Go'nun JSON çözücüsü: eksik alanı sıfır değerle doldurur, bilinmeyen anahtarı yok sayar, yinelenen anahtarda sonuncuyu tutar.
  - **Alan kayıt defteri:** tip, operatör, 1–365 gün, ≤ 20 koşul; `status = ok` iken en az bir koşul.
  - **Kanonikleştirme:** Değerler açıkça İ/I/ı/i katlanarak kanonik koda çevrilir; `lower()` ya da `toLowerCase()` kullanılmaz.
  - **Derleyici:** Yalnızca kayıt defterindeki SQL parçalarını ve bağlı parametreleri üretir; `as_of` da parametredir (sabit saatli testler için). Sayım ve kuyruğa alma aynı koşul üreticisini kullanır.
  - **İzin ve iletişim koşulları** kanal katmanından gelir, kuraldan değil.
  - **Arayüz metni** kuraldan üretilir, LLM'in açıklamasından değil.
- **Gerekçe:** Doğrulanabilirlik ifade gücünden önce gelir; DSL'e sığmayan kriter `unmapped`'e gider. "İzni yok say, herkese gönder" gibi brief'ler etkisiz kalır. Açık bir "yorumlanamadı" çıkışı olmasaydı, boş olmama kuralı ve onarım döngüsü modeli koşul uydurmaya iterdi.
  - (b) salt-okunur replikada bile kişisel verileri açar ve izin filtresini atlatabilir.
  - (c) structured outputs ile uyumsuz, doğrulaması zor.
  - (d) LLM çıktısını kısıtlamak zor.
- **Bedel:** "Son sepete eklemeden sonra satın alma yok" gibi sıralı olay koşulları ifade edilemez (Y2 ve Y3'te kabul edildi).
- **Revizyon (2026-11-29, bağımsız inceleme):** `status` ve `reason` alanları eklendi; boş olmama kuralı yalnızca `ok` için geçerli (B3).
- **Revizyon (2026-11-30, Faz 4):** Alan kayıt defterinin ilk sürümü ve doğrulamanın sırası kesinleşti.
  - **Alanlar:**
    - `city`: `in`, `not_in`; `not_in` şehri boş kullanıcıyı kapsamaz.
    - `language`: `in`; değerler `tr`, `en`.
    - `cart_add_count`, `purchase_count`: `gte`, `lte`, `eq`; `value` 0–1.000; `window_days` 1–365. Pencere "şimdi − gün × 24 saat"tir (Y23).
  - **Kurallar:** Her alan bir kez kullanılır; `gte 0` gibi her zaman doğru koşul reddedilir (R3d).
  - **Şehir:** Şehirler şemada kod listesi (enum) olarak durur. Yazım ve harf varyantları şemadan önce `textx.FoldKey` ile koda çevrilir. Eşleşmeyen şehir, yoluyla birlikte `UNKNOWN_CITY` olur.
  - **`anyOf` hataları:** Tek bir `NO_MATCHING_SHAPE` bulgusuna indirilir; her dalın hatasını ayrı ayrı göstermek arayüzü ve onarım isteğini yanıltırdı.
  - **Hariç önceliği:** izin yok → iletişim geçersiz → aynı adres. Her kanalda eşleşen = erişilebilir + hariç toplamı.
  - **`as_of`:** Parametre olarak yalnızca zaman penceresi olan kuralda bağlanır; kullanılmayan parametrenin tipini Postgres çıkaramaz.
  - **Testler:** `TestCountMatchesTheReferenceQuery` (SMS 192, e-posta 215; elle yazılmış referans SQL), `TestCompiledSQLHoldsNoValues`, `TestInjectionValueStaysLiteral`, `TestCanonicalization`.
  - **Alternatif:** Şehri serbest metin bırakıp yalnızca Go'da eşlemek. Model listedeki kodları göremez, yanlış yazımlar onarıma düşerdi.
- **Revizyon (2026-12-01, Faz 5, M4, R3c):** Değer listesinin uzunluğu, şehir yazımları koda çevrilip tekrarlar katlanmadan önce, gönderildiği hâliyle sınanır: şehir listesi en fazla 50, dil listesi en fazla dil sayısı (2) değer alır; aşan liste `OUT_OF_RANGE` olur (`{max, length}`). Önceden 51 kez "istanbul" tek koda katlanıp kabul ediliyordu; sınır, girdinin kendisine konmuş bir karmaşıklık sınırıdır. Rapor şemanınki gibi en fazla 20 sorun taşır (`jsonx.MaxIssues`): hata gövdesine, çağrı kaydına ve onarım istemine girer. Testler: `TestListLengthsAreCountedAsSent` (tam 50 geçer, 51 ve üç dil reddedilir, 30 uzun liste 20 sorun verir), `TestInvalidRulesAreRejectedWithPaths` ("too many values").
- **İlgili:** R2, R3, R4, R5, R29, R31, Y2, Y3.
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).

## D6 — LLM çağrı akışı, streaming ve mock/Claude geçişi

- **Bağlam:**
  - Çıktı yapılandırılmış olmalı ve backend'de doğrulanmalı (R24).
  - İçerik stream edilmeli (R7).
  - Testler key olmadan koşmalı (R27).
  - Key olmadığı için gerçek yol canlı doğrulanamıyor (Risk 1).
- **Seçenekler:**
  - (a) resmî Go SDK üzerinde tek adaptör + Messages API'yi wire düzeyinde taklit eden `mock-llm`; base URL ile geçiş;
  - (b) süreç içi sahte istemci (gerçek istemci yalnızca sözleşme testinde koşar);
  - (c) serbest metin stream'i + ikinci bir yapılandırma çağrısı;
  - (d) zorunlu `tool_choice` ile JSON (güncel modellerde 400).
- **Karar:** (a).
  - **İki çağrı:** segment (stream'siz) ve içerik (stream'li).
  - **Retry:** SDK retry'ları kapalı. Kendi retry'ımız (≤ 2) `retry-after`'a uyar ve her denemeyi `llm_calls`'a yazar.
  - **Çağrı bütçesi:** Adım başına (segment ya da içerik) en fazla 5 LLM çağrısı yapılır; retry'lar ve onarımlar aynı bütçeden düşer (R26b). Bütçe biterse adım Türkçe bir hatayla biter ve kampanya önceki tutarlı durumunda kalır. `uninterpretable` sonucu onarılmaz (D5).
  - **Model ve effort** env'den gelir; varsayılan model `claude-opus-5-5`. Bu modelde düşünme kapatılamadığı için effort açıkça verilir.
  - **mock-llm:**
    - Wire biçimini konuşur; akış ortası `error`, `max_tokens` ve `refusal` dahil.
    - Gerçek API'nin 400'lerini de döndürür: sampling parametreleri, prefill, zorunlu `tool_choice`, kapatılmış thinking, desteklenmeyen şema anahtarları.
    - Sonuç: her test aynı zamanda istek biçimini denetler; mock'taki bir sapmayı da SDK'nın kendi ayrıştırıcısı yakalar.
  - **Sağlayıcı seçimi:** `LLM_PROVIDER=auto` açılışta bir kez çözülür ve arayüzde gösterilir; mock'a sessiz geçiş yok.
  - **İçerik akışı:**
    - Stream'li yapılandırılmış çıktı istenir.
    - Metin parçaları artımlı bir JSON ayrıştırıcıdan geçer (parçalar arasında bölünen kaçış dizileri dahil) ve `field_delta` olayı olur.
    - Stream `end_turn` ile bitince doğrulanır; `max_tokens` geçersiz sayılır, `refusal` durdurur.
    - İlk parça zamanlayıcısı herhangi bir SSE olayını sayar, çünkü şema derlemesi ve düşünme ilk metni geciktirir.
  - **Prompt:** Kanalın karakter bütçesi (160 − altbilgi − en uzun değişken payı) hesaplanarak verilir. Şablonlar sürümlüdür; her çağrı `llm_calls`'a yazılır.
- **Gerekçe:** Mock ve gerçek için tek kod yolu; canlı doğrulama olmayan yerde riski en çok azaltan seçim budur. Sözleşme testi (R28e) için gereken sahte sunucu da zaten bu mock.
  - (b) gerçek istemciyi demoda ve E2E'de çalıştırmaz.
  - (c) maliyeti ve gecikmeyi ikiye katlar.
  - (d) güncel modellerde 400 döner.
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -rn \"192\\|215\" segment/*_test.go | head -5; grep -rn \"MaxIssues *=\" jsonx; grep -rn \"50\\b\" segment/registry.go segment/validate*.go 2>/dev/null | head; ls segment"
}
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 300,480p DECISIONS.md"
}
```

#### Araç sonucu

```
  - (d) güncel modellerde 400 döner.
- **Bedel:** mock-llm'in wire biçimini birebir taklit etmesi gerekir. Go SDK'nın structured outputs desteği kod fazında SDK deposundan doğrulanacak; desteklenmezse JSON şema prompt'ta verilir. Backend doğrulaması her durumda zaten zorunlu. Sunucu tarafı `fallbacks` (beta) key olmadan doğrulanamadığı için ertelendi.
- **Revizyon (2026-11-29, bağımsız inceleme):** Adım başına çağrı bütçesi eklendi; önceki hâliyle retry'lar ve onarımlar çarpılınca en kötü durumda 9 çağrı yapılabiliyordu (B14).
- **Revizyon (2026-11-30, Faz 4):** Uygulamada kesinleşenler; ayrıntı D20 ve D21'de.
  - Go SDK v2 structured outputs'u destekliyor (M0'daki sözleşme testi, `TestClientWireContract`); şemayı prompt'a koyma yedeğine gerek kalmadı.
  - Sunucu tarafı refusal fallback'i ertelenmedi: Faz 4 planının 3. kararıyla açıktı (`LLM_REFUSAL_FALLBACK=on`, beta `server-side-fallback-2026-07-01`); Faz 5'te varsayılanı kapalı oldu (D20 revizyonu). Çağrılar SDK'nın beta ad alanından yapılır; fallback kapalıyken beta alanı ve başlığı gönderilmez.
  - Zaman aşımları: çağrı 30 sn, adım 100 sn; üretim kirası 120 sn.
- **İlgili:** R7, R24, R25, R26, R27, R28, R29, R30, R32, Y12, Y13, Y21.
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).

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
- **Revizyon (2026-12-01, Faz 5, D31):** Hub veritabanını okuyamazsa son anlık görüntüyü bir kez `stale: true` ile yayınlar; ilk başarılı okuma işareti kaldırır. Biten gönderimin dashboard'u akışı kapatır.

## D8 — Kampanya ve mesaj durum makineleri

- **Bağlam:**
  - Onaysız gönderim olmamalı (R13).
  - Geçişler tek yerde tanımlanmalı; geçersiz geçiş 409 dönmeli (R34).
  - Eşzamanlı istekler tek bir geçiş üretmeli (R33).
- **Seçenekler:**
  - (a) az durumlu, tek geçiş tablosu ve CAS'lı açık makine;
  - (b) handler'lara dağılmış durum metinleri;
  - (c) event sourcing;
  - (d) iş akışı motoru (Temporal).
- **Karar:** (a).
  - **Kampanya:** `draft → approved → sending → completed / completed_with_failures`.
    - Brief, kanal seti, segment ya da içerik değişikliği `campaigns.version`'ı aynı transaction'da artırır. Onaylıyken yapılan değişiklik kampanyayı `draft`'a döndürür.
    - Hazır olma veriden türetilir: geçerli segment ve içerik sürümü, kitle > 0, kitlenin en uzun değerleri ve altbilgiyle render limiti aşmıyor (Y4).
    - Onay; segment ve içerik sürümlerini, kanal setini ve kabul edilen uyarıları kilitler. Gönder, onaylanan sürümle CAS yapar. Arada yapılan düzenleme ve yeniden onay da eski gönder isteğini geçersiz kılar (S5).
    - Üretim bir durum değil, kira sütunudur.
  - **Mesaj:** `pending → in_flight → sent / retry / failed(neden) / skipped(neden)`.
    - `retry → in_flight`.
    - Kira dolunca geri alma `in_flight → in_flight` olur (yeni token; `crash_count` artar, D1).
    - Temiz bırakma (SIGTERM, S37) mesajı kiralanmadan önceki durumuna döndürür: `in_flight → pending` ya da `in_flight → retry`.
    - Zehirli mesaj: `crash_count` 5'e ulaşınca belirsiz sonuç kuralıyla `sent` ya da `failed` olur (D4).
  - **Mekanizma:**
    - Tek bir Go geçiş tablosu; her geçiş `UPDATE … WHERE status = $from AND version = $v` ile yapılır.
    - Kullanıcı eylemlerinde sürüm koşulu zorunludur; `$v` istemcinin gördüğü kampanya sürümüdür. Sistem geçişleri (worker, finalizer) sürüm yerine kira token'ı ya da durum koşulu kullanır.
    - 0 satır etkilenirse güncel durumla birlikte 409 döner.
    - Tablo testi her (durum, eylem) çiftini kapsar.
    - Bonus durumlar (`scheduled`, `cancelled`) sonradan eklenebilir.
  - **Diyagramlar:** architecture.md §5.
- **Gerekçe:** Durum az, geçiş tablosu sıkı. Üretim sırasında API çökerse kira dolar. Tamamlanma yarışını (son iki mesaj aynı anda biter) ayrı bir finalizer çözer.
  - (b) geçişleri denetlenemez kılar.
  - (c) ve (d) bu ölçek için gereksiz karmaşıklık.
- **Bedel:** Yeni bir durum (iptal, zamanlama) eklemek geçiş tablosunu ve testlerini genişletir.
- **Revizyon (2026-11-29, bağımsız inceleme):**
  - Sürüm koşulu zorunlu oldu; brief ve kanal seti de sürümü artırır. Onay kanal setini ve güncel kitleye karşı render kontrolünü kapsar (B5, B8).
  - Mesaj makinesine temiz bırakma ve zehirli mesaj geçişleri eklendi (B1, B12).
- **Revizyon (2026-11-30, Faz 4 M4):** Hazır olma ayrıntıda `readiness` olarak verilir ve onayda yeniden ölçülür: üretim sürmüyor; kitle ve içerik var; ulaşılabilir kişi var; içerik güncel en uzun değerlerle sınırlara sığıyor. Uyarılar kimlikleriyle kabul edilir, uyarı varsa gerekçe zorunludur. Onay ve gönder sürümü artırmaz (architecture §4.4); üretim kirası tutulurken ikisi de reddedilir, yoksa biten üretim onayı sessizce düşürürdü. Mesaj durum makinesi `internal/dispatch/state.go`'da tek tablodur; kuyruğa alma da `dispatch.Enqueue`'dadır.
- **Revizyon (2026-11-30, M4 kod incelemesi):** Mesaj yazımları kaynak ve hedef durumlarını `internal/dispatch/state.go`'daki geçiş tablosundan alır. Sonuç yazımı (`Apply`) yalnızca bir sonuç eyleminin hedefini (gönderildi, tekrar, başarısız, atlandı) yazar, başka bir durumu reddeder. Kiralama ifadesinin durum listesi kısmi indeks için sabit metindir, o da tablodan üretilir. `TestMessageWritesFollowTheTable` her yazımı veritabanında dener.
- **Revizyon (2026-11-30, asenkron genişletme; kullanıcı kararları):** Gönder mesaj oluşturmaz. `approved → sending` CAS'ı ile aynı transaction'da onaylanan her kanalın kitlesi liste olarak dondurulur (`send_audiences`; Y5): kuralın `send_started_at` anındaki ulaşılabilir kişileri, adres başına en küçük kimlikli kişi, o anki adresiyle. Liste boyu 202'nin `queued` değeridir; listeler boşsa geri alınır, 409 `AUDIENCE_EMPTY` (R4e). Mesajları worker'ın genişletme döngüsü (`campaign.Expand`, 200 ms'de bir) bu listeden oluşturur, sonra `expanded_at`'i yazar. Kural yeniden çalışmaz: yeniden başlatmadaki seed kayması ya da arada değişen izin kuyruğa alınan kitleyi değiştirmez. Arada izni kalkan kişi, worker'ın gönderim öncesi kontrolünde `skipped(no_consent)` olur (R6c). Finalizer yalnızca genişletilmiş kampanyayı tamamlar; veritabanı kısıtı da bunu ister. Alternatif (seçilmedi): kuralı genişletmede yeniden çalıştırıp R6c ve Y5 metnini revize etmek.
- **İlgili:** R4, R5, R13, R33, R34, R56, Y4, Y6.
- **Revizyon (2026-12-01, Faz 5, D28):** Kampanyaya `scheduled` durumu eklendi: `approved → scheduled` (planla), `scheduled → approved` (iptal ya da başlarken kitle boş), `scheduled → sending` (worker). Planlanmış kampanyada tablo dışı her eylem 409 `CAMPAIGN_SCHEDULED` alır.
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).

## D9 — `make test` nerede koşar

- **Bağlam:**
  - Testler tek komutla koşmalı (R43); ön koşul yalnızca Docker + make (Y22).
  - Testlerde Anthropic'e ağ çağrısı olmamalı (R27b).
  - Olumsuz senaryolar tekrarlanabilir olmalı (R45).
- **Seçenekler:**
  - (a) yalnızca konteynerlerde;
  - (b) ana makinede Go/Node;
  - (c) testcontainers.
- **Karar:** (a). Testler portu dışarı açılmayan ayrı bir compose projesinde koşar.
  - **Altyapı:** Postgres tmpfs'te. Go modülleri imaja gömülür. `internal: true` ağ Anthropic'i erişilemez kılar.
  - **Backend:** `go test -race ./...` gerçek Postgres'e karşı koşar.
    - api, worker ve iki mock süreç içinde başlatılır (httptest).
    - "Çökme", kirası olan bir worker'ı bırakmak demektir.
    - Paralel paketlerin her biri, migration'ları uygulanmış bir şablondan kopyalanan kendi DB'sini alır.
  - **Zaman kaynağı:** Zamana bağlı her karar (kira, backoff, `Retry-After`, GCRA, mock rezervasyonu) tek bir SQL fonksiyonundan okunur: `app_now()`.
    - Fonksiyon `now()` artı bir ofset döner. Üretimde ofset 0'dır; testler ofset satırını güncelleyerek zamanı ileri sarar. Kira dolumu, backoff ve kesinti testleri gerçek süreyi beklemez (R43f).
    - Fonksiyon `STABLE`'dır, bu yüzden zamanı gelen mesaj sorgusunda indeks koşulu olarak kullanılabilir. `VOLATILE` olan `clock_timestamp()` indeks koşulunda kullanılamaz. Kiralama ve slot ayırtma tek ifadelik transaction'lar olduğu için `now()` ifadenin başlangıç zamanıdır. Satır kilidi beklemesi gönderimi yalnızca geciktirir, öne almaz.
    - Gerçek zamanda yalnızca hız testleri (R15) koşar. Go tarafındaki süreler (HTTP zaman aşımı, kapanma süresi) testte yapılandırmayla kısaltılır.
    - Alternatif: süreleri env ile 1/30 ölçeklemek. Daha basittir, ama testler yine gerçek zamanda bekler ve zamanlamaya duyarlı kalır.
  - **Frontend:** Vitest + `vue-tsc`.
  - **Ortak test vektörleri:** Karakter sayımı ve render için tek bir JSON dosyasını Go ve Vitest birlikte kullanır.
  - **Deterministik hatalar:** Mock hataları paylaşılan bir rastgele akıştan değil `H(seed, anahtar, deneme)`'den türetilir; goroutine sırası sonucu değiştirmez.
  - **Bonus:** Playwright, compose yığınına karşı tarayıcı E2E koşar (R57); hedefi eklendiğinde Makefile'a `e2e` adıyla girer.
- **Gerekçe:** Değerlendiricide yalnızca Docker ve make yeter; dış ağ yasağı ağ düzeyinde garanti edilir; sonuçlar tekrarlanabilir.
  - (b) değerlendiriciye ek kurulum yükler.
  - (c) konteyner içinden Docker soketi ister.
- **Bedel:** İlk koşuda imaj build süresi (önbellek volume'leri yardımcı olur).
- **Revizyon (2026-11-29, bağımsız inceleme):** Önceki metindeki "sahte saat" Go'daydı; ama zaman kararları SQL'de verildiği için Postgres'in saatini ilerletemezdi (B2). Tek zaman kaynağı `app_now()` oldu.
- **İlgili:** R27, R43, R44, R45, R57, Y22.
- **Revizyon (2026-12-01, Faz 5): istisna.** LLM üretimine istemci başına hız sınırı (D19) api sürecinin kendi saatiyle çalışır. Sınır veritabanında saklanmaz ve testleri saati dışarıdan verir; zaman sıçraması ancak bir istemcinin birkaç saniyelik hakkını değiştirir. Bunun dışındaki her zaman kararı `app_now()` ile verilir.
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi).

## D10 — Uygulama içi yetki kapsamı

- **Bağlam:** "Kullanıcı izinleri" alıcıların kanal izni olarak yorumlandı; uygulama girişi MVP dışı (Y1). Yine de yerel servis kötüye kullanılmamalı (R36).
- **Seçenekler:**
  - (a) giriş yok + localhost sınırı + CSRF ve DNS rebinding koruması;
  - (b) statik API token;
  - (c) roller ve dört göz onayı olan giriş (R60);
  - (d) OIDC.
- **Karar:** (a).
  - Bir middleware sabit bir aktör (`demo-operator`) ekler ve onaylara yazar; R60 için kanca burasıdır.
  - Portlar yalnızca `127.0.0.1`'e açılır, SPA aynı origin'de, CORS izin listesiyle. Hangi portun açıldığı, ağ ayrımı ve veritabanı rolleri D16'da.
  - Kimlik doğrulama olmadığı için herhangi bir web sayfası localhost'a POST atabilir (drive-by CSRF). Bu yüzden veri değiştiren her istek `application/json` ve `Idempotency-Key` başlığını zorunlu tutar. Bu, CORS ön kontrolünü (preflight) zorlar; yabancı origin'ler reddedilir. Kayıtlı yanıtın tekrarı yalnızca oluşturma, onay ve gönderde yapılır (D13).
  - Host başlığı izin listesi DNS rebinding'i engeller.
- **Gerekçe:** Yerel demoda güvenlik kazandırmayan karmaşıklıktan kaçınılır; gerçek bir saldırı yolu (CSRF) yine de kapanır.
  - (b) frontend'e gömülmek zorunda olduğu için sahte güvenlik.
  - (c) bonus olarak kalır (R60).
  - (d) bu kapsam için gereksiz.
- **Bedel:** Gerçek hesap verebilirlik yok; dışa açık bir ortamda bu hâliyle kullanılamaz. README'de açıkça yazılır.
- **Revizyon (2026-11-29, bağımsız inceleme):** `Idempotency-Key` D10'da tüm veri değiştiren isteklerde, D13'te yalnızca üç istekte zorunluydu; iki karar aynı tanıma bağlandı (B11).
- **Revizyon (2026-11-30, Faz 4):** CSRF korumasına `Origin` ve `Sec-Fetch-Site` eklendi. Veri değiştiren bir istekte `Origin` varsa isteğin kendi origin'iyle, port dahil, aynı olmalı; `Sec-Fetch-Site` varsa `same-origin` (ya da `none`) olmalı.
  - nginx `Host`'u portuyla iletir (`$http_host`); aksi hâlde başka bir porttaki yerel bir uygulama da istek atabilirdi.
  - Host izin listesi ad düzeyindedir (port hariç): `localhost`, `127.0.0.1`, `::1`.
  - Alternatif: yalnızca ad düzeyinde `Origin` kontrolü. Aynı makinedeki başka porttan gelen istekleri ayıramazdı.
- **İlgili:** R36, R60, Y1.
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).

## D11 — Seed'deki kullanıcı alanları

- **Bağlam:**
  - Birkaç bin sahte kullanıcı gerekiyor; seed deterministik ve idempotent olmalı.
  - Örnek brief, projenin hangi gün açıldığından bağımsız olarak sonuç vermeli.
  - Uç durumlar içermeli (R19).
- **Seçenekler:**
  - (a) kullanıcı tablosu + olay tablosu;
  - (b) önceden hesaplanmış sayaçlar (`cart_adds_30d` gibi);
  - (c) JSONB öznitelikler.
- **Karar:** (a).
  - **Tablolar:**
    - `users`: first_name, last_name, email, email_norm, phone_raw, phone_e164, city_code (→ `cities(code, display, aliases)`), language (tr/en), sms_consent, email_consent, created_at. Normalize sütunlar geçersiz değerde NULL'dır; NULL izin "hayır" demektir.
    - `user_events`: user_id, `cart_add` / `purchase`, occurred_at.
    - `seed_meta`: version, seed, anchor_at.
  - **Yükleme:** 5.000 kullanıcı; deterministik üreteç; advisory lock altında COPY ile bir kez yüklenir.
  - **Uç durumlar** sabit ID'lerde:
    - NULL dahil izin varyantları;
    - boş, 40 karakterlik, Türkçe ve emoji içeren adlar;
    - ad olarak `<img onerror>` ve `{{last_name}}`;
    - bozuk telefonlar;
    - yalnızca büyük/küçük harfi farklı e-postalar;
    - paylaşılan telefonlar.
  - **Zaman:** Olay zamanları 7/14/30/60/90 gün sınırlarının ±1 gün yakınına düşmez. Her `up`, olayları `now − anchor_at` kadar ileri kaydırır.
  - **Dağılım:** Örnek brief için kanal başına yaklaşık 150–400 erişilebilir kişi.
- **Gerekçe:** Olay tablosu "son N gün" koşulunu genel tutar ve örnek brief'in olay ve zaman penceresi koşullarını doğal ifade eder.
  - (b) yalnızca önceden seçilmiş pencereleri destekler.
  - (c) tip ve indeks avantajını kaybettirir.
- **Bedel:** Olay tablosu ve indeksi.
- **İlgili:** R6, R8, R10, R19, R30, R54.
- **Revizyon (2026-12-01, Faz 5, R19f):** Seed telefonları `+90 500 0xx xx xx` bloğundadır; bunun hiçbir aboneye ait olmadığı Faz 3'te bir varsayımdı. Şimdi kaynakla doğrulandı: BTK'nın kamuya açık numaralandırma raporunda ("Numara Yönetim Sistemi Numaralandırma Raporu", rapor tarihi 30/11/2026, https://www.btk.gov.tr/s3/web-btk-site/uploads/ntsfiles/NPR.pdf; bağlantı https://btk.gov.tr/en/numbers-allocated-to-operators sayfasında) 311 mobil numara bloğu var. Önekleri 501, 505–507, 530–549, 551–555, 559, 572, 574, 575 ve 582; 500 ile başlayan blok yok, yani 500 hiçbir işletmeciye tahsis edilmemiş. Seed'in telefonları gerçek bir aboneye ulaşamaz; zaten hiçbir mesaj gerçek bir sağlayıcıya gitmez (R14d). Blok ileride tahsis edilirse bu kontrol yeniden yapılmalı.
- **Durum:** Kabul (2026-11-28).

## D12 — Gönderim durumunun anlamı

- **Bağlam:** Dashboard "gönderildi" diyorsa bunun doğrulanabilir bir karşılığı olmalı; teslim takibi kapsam dışı (Y19).
- **Seçenekler:**
  - (a) `sent` = sağlayıcının kabulü;
  - (b) `sent` = istek bizden çıktı;
  - (c) `sent` = teslim edildi (teslim raporu, R58).
```

#### Araç sonucu

```
jsonx/jsonx.go:192:const MaxIssues = 20
catalog.go
compile.go
count.go
registry.go
rule.go
schema.go
segment_test.go
validate.go
```

### Araç çağrısı: Bash

```
{
 "command": "awk '/^## D[0-9]+ /{d=$2} /Revizyon \\(2026-12-01/{print d}' DECISIONS.md | sort -u | tr '\\n' ' '; echo; grep -nE \"^- \\*\\*Durum:\\*\\*|^\\*\\*Durum:\\*\\*\" DECISIONS.md"
}
```

#### Araç sonucu

```
D11 D13 D18 D19 D2 D20 D24 D25 D26 D29 D5 D7 D8 D9 
68:- **Durum:** Kabul (2026-11-28; 2026-11-30'da Faz 4'te revize edildi).
98:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).
157:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).
187:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4 uygulamasıyla).
225:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).
267:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).
308:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).
335:- **Durum:** Kabul (2026-11-28; 2026-11-30'da Faz 4'te revize edildi).
379:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).
413:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi).
439:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).
472:- **Durum:** Kabul (2026-11-28).
494:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi).
545:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).
587:- **Durum:** Kabul (2026-11-28; 2026-11-30'da Faz 4 uygulamasıyla revize edildi).
609:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).
661:- **Durum:** Kabul (2026-11-29; aynı gün Faz 3 uygulaması ve kapanış denetimiyle revize edildi; 2026-11-30'da Faz 4'te revize edildi).
707:- **Durum:** Kabul (2026-11-29; Faz 3 planıyla onaylandı; aynı gün denetim bulgularıyla kod karara uyduruldu).
739:- **Durum:** Kabul (2026-11-29; kullanıcı isteğiyle, Faz 3 içinde).
767:- **Durum:** Kabul (2026-11-30; Faz 4 planıyla onaylandı).
793:- **Durum:** Kabul (2026-11-30; Faz 4 planının 3. ve 6. kararları).
821:- **Durum:** Kabul (2026-11-30; Faz 4 planının 4. ve 7. kararları; aynı gün M4'te revize edildi).
847:- **Durum:** Kabul (2026-11-30; Faz 4 M3 planı; aynı gün M4'te revize edildi).
866:- **Durum:** Kabul (2026-11-30; Faz 4 M3 planı).
902:- **Durum:** Kabul (2026-11-30; Faz 4 M4 planının 1–3. kararları; aynı gün M4'te revize edildi).
924:- **Durum:** Kabul (2026-12-01; Faz 5 planının 5. kararı).
950:- **Durum:** Kabul (2026-12-01; Faz 5 planının 6. ve 9. kararları; aynı gün M4'te revize edildi).
972:- **Durum:** Kabul (2026-12-01; Faz 5 planının 7. kararı).
995:- **Durum:** Kabul (2026-12-01; kullanıcının seçtiği bonus).
1027:- **Durum:** Kabul (2026-12-01; kullanıcı taslağı onayladı).
1084:- **Durum:** Kabul (2026-12-01; kullanıcının seçtiği bonus).
```

### Araç çağrısı: Bash

```
{
 "command": "awk '/^## D[0-9]+ /{d=$2} /Revizyon/ && /Faz 5|2026-12-01/{print d\": \"NR\": \"substr($0,1,110)}' DECISIONS.md; awk '/^## /{d=$0} /^## D31/{p=1} p' DECISIONS.md | sed -n 1,5p; grep -n \"^## \" DECISIONS.md | tail -12"
}
```

#### Araç sonucu

```
D2: 134: - **Revizyon (2026-12-01, Faz 4 kapanış incelemesinin bulgusu):** Bir slot, istek ve ardından gelebilecek d
D2: 135: - **Revizyon (2026-12-01, Faz 5, M4 CI koşuları ve kullanıcı kararı): slotlar veritabanı saatinde, her w
D5: 265: - **Revizyon (2026-12-01, Faz 5, M4, R3c):** Değer listesinin uzunluğu, şehir yazımları koda çevrilip te
D7: 336: - **Revizyon (2026-12-01, Faz 5, D31):** Hub veritabanını okuyamazsa son anlık görüntüyü bir kez `stale
D8: 378: - **Revizyon (2026-12-01, Faz 5, D28):** Kampanyaya `scheduled` durumu eklendi: `approved → scheduled` (plan
D9: 412: - **Revizyon (2026-12-01, Faz 5): istisna.** LLM üretimine istemci başına hız sınırı (D19) api sürecin
D11: 471: - **Revizyon (2026-12-01, Faz 5, R19f):** Seed telefonları `+90 500 0xx xx xx` bloğundadır; bunun hiçbir a
D13: 538: - **Revizyon (2026-12-01, Faz 5, M4 kod incelemesi): Arayüz aynı ilkelere uyar.**
D13: 546: - **Revizyon (2026-12-01, Faz 5, D31):** Tekrar edilen yanıt `Idempotent-Replayed: true` başlığını taş�
D18: 733: - **Revizyon (2026-12-01, Faz 5): imaj taraması (R36a) ve sandbox kararı.**
D19: 759: - **Revizyon (2026-12-01, Faz 5, R36g, planın 11. kararı ve M3 incelemesi): LLM üretimine istemci başına 
D20: 792: - **Revizyon (2026-12-01, Faz 5, kullanıcı kararı):** Refusal fallback'in varsayılanı `off`. Geliştirme 
D24: 884: - **Revizyon (2026-12-01, Faz 5, kullanıcı kararı): zaman damgaları kesin anlardan.** CI'da tüm seed'e g�
D24: 899: - **Revizyon (2026-12-01, Faz 5):** `make chaos`'un hız adımı, sağlayıcının hata oranlarını adım boy
D24: 900: - **Revizyon (2026-12-01, Faz 5, M4 CI koşusu): send-check iki tarafın tepe değerini yazar.** M4'ün CI ko�
D25: 923: - **Revizyon (2026-12-01, Faz 5, R32d, planın 1. kararı):** Kampanya sayfasında "AI kayıtları" bölümü.
D26: 944: - **Revizyon (2026-12-01, Faz 5, M4, CI bulgusu): provider-down adımında enjekte hatalar kapalı.**
D29: 1023: - **Revizyon (2026-12-01, ikinci geçiş):** Ana akış tarayıcıda baştan sona ve hata senaryolarıyla (`[m
## D31 — Akış denetimi: takılma, veri kaybı ve canlı durum

**Bağlam:** Faz 5'in sonunda kullanıcı akışın "patlayabileceği" yerleri sordu. Dört salt okunur denetim (arayüz, canlı durum ve API, gönderim hattı ve worker, LLM ve içerik) bulgu çıkardı; kullanıcı dört gruptan üçünü seçti: takılma ve çökme, kullanıcı veri kaybı, canlı durum ve kapanış. Dördüncü grup (sınırlar, İngilizce, metinler) seçilmedi. Her düzeltme önce kırmızı bir testle yapıldı.

**Takılma ve çökme (D1, D2, D5, D24, D28):**
823:## D22 — İçerik ve doğruluk kontrolleri
849:## D23 — Akışlı içerik üretimi
868:## D24 — Gönderim hattı, dashboard'daki iki hız ve iki kontrol
906:## D25 — Gözlem: metrics ve loglar
928:## D26 — Dayanıklılık testleri: çökme ve kesinti
952:## D27 — Tarayıcıda uçtan uca test (R57)
974:## D28 — Zamanlanmış gönderim (bonus)
999:## D29 — Arayüz düzeni ve görsel sistem
1031:## D30 — Metin setleri: kullanıcının diline göre içerik ve A/B varyantları (bonus, R54, R53)
1088:## Review soruları (requirements.md Ek B)
1125:## Bağımsız tasarım incelemesi (2026-11-29)
1155:## D31 — Akış denetimi: takılma, veri kaybı ve canlı durum
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 1155,1205p DECISIONS.md"
}
```

#### Araç sonucu

```
## D31 — Akış denetimi: takılma, veri kaybı ve canlı durum

**Bağlam:** Faz 5'in sonunda kullanıcı akışın "patlayabileceği" yerleri sordu. Dört salt okunur denetim (arayüz, canlı durum ve API, gönderim hattı ve worker, LLM ve içerik) bulgu çıkardı; kullanıcı dört gruptan üçünü seçti: takılma ve çökme, kullanıcı veri kaybı, canlı durum ve kapanış. Dördüncü grup (sınırlar, İngilizce, metinler) seçilmedi. Her düzeltme önce kırmızı bir testle yapıldı.

**Takılma ve çökme (D1, D2, D5, D24, D28):**

| Bulgu | Karar | Alternatif | Test |
|---|---|---|---|
| Worker döngüsündeki bir panik süreci düşürüyordu | Her döngü turu `recover` ile korunur. Bir kampanyanın genişletmesindeki ya da planlı başlangıcındaki panik o kampanyanın hatasıdır (`campaign.PanicError`): kampanya geri çekilir, arkasındakiler aynı turda işlenir. Kanal turundaki panik, turun elinde kalan mesajları hemen bırakır; gönderim ve sonuçlandırma goroutine'lerindeki panik süreci düşürmez, mesaj kirasıyla kalır | Panikte süreci bitirip compose'un yeniden başlatmasına bırakmak: genişletme ve finalizer da dururdu | `TestALoopSurvivesAPanic`, `TestAPanickingExpansionHoldsBackOnlyItsCampaign`, `TestAPanickingPlanHoldsBackOnlyItself`, `TestAPanickingRoundGivesItsBatchBack` |
| Genişletilemeyen ya da başlatılamayan bir kampanya her turda yeniden deneniyor, arkasındakileri bekletiyordu | Kampanya başına üstel geri çekilme (1 sn'den 5 dk'ya, `campaign.Backoff`); bekleyenler sorgudan çıkarılır. `startScheduled` `FOR UPDATE SKIP LOCKED` kullanır | Bozuk kampanyayı kalıcı olarak işaretlemek: geçici bir DB hatası kampanyayı kalıcı olarak durdururdu | `TestFailingPlansDoNotStarveTheOthers` |
| Hazırlık ya da slot ayırma hata verince kanal döngüsü hiç beklemeden tekrar deniyordu; takılan bir sorgu kanalı kilitliyordu | Prepare, Reserve ve her sonuç yazımı denemesi `DBTimeout` (10 sn) içinde koşar; başarısız tur partiyi bırakır ve kanal bir sonraki yoklamayı bekler | Süre sınırı olmadan yalnızca geri çekilme: takılan bağlantı yine kanalı kilitlerdi | `TestAFailingReservationDoesNotSpin`, `TestAHangingReservationIsGivenUp` |
| Tek bir mesajın render hatası bütün partiyi düşürüyordu | Render, kodlama ya da gövde hatası yalnızca o mesajı `failed(render_limit)` yapar | — | `hardening_test.go` |
| Kayıt defterinde olmayan alan, alanın sahip olmadığı operatör ya da boş değerli koşul derleyicide panik veriyor ya da daha geniş bir kitle seçiyordu | Böyle bir koşul `FALSE` derlenir: bayat kural kimseyi seçmez (gönder `AUDIENCE_EMPTY` alır) | Hata döndürmek: sayım ucunda 500 olurdu; kural doğrulayıcıdan zaten geçmiş olmalı | `TestAStaleRuleSelectsNobody` |

**Kullanıcı veri kaybı ve yanlış kampanya (D13, D29):**

- Başka bir kampanya açılınca bir öncekinin bilgisi yüklenene kadar ekranda kalmaz; eski kampanyada eylem yapılamaz.
- Kaydedilmemiş metin düzenlemesi varken "İçeriği yeniden üret" kapalıdır; sayfadan çıkarken (uygulama içi ya da sekmeyi kapatma) onay sorulur.
- Onay, gönder ve planlamada 409 `VERSION_CONFLICT` "Tekrar dene" değil "Güncel hâlini yükle" sunar: aynı isteği eski sürümle tekrarlamak yine 409 alırdı.
- Bu sekme içerik yazarken gönder, planla ve kitle üretimi kapalıdır.
- Kitle oluşturulduktan sonra brief değişirse "bu kitle önceki brief'ten çıkarıldı" notu görünür. Alternatif (seçilmedi): brief değişince kitleyi silmek; pazarlamacının düzelttiği değerler kaybolurdu.
- Kitle üretiminin hatası kampanyadan ayrılıp dönünce de görünür.
- Sayfa bir sonraki kampanya için yeniden kullanılır: yazılmakta olan brief taslağı ve kayıt hatası kampanya değişince silinir, A'nın taslağı B'ye kaydedilemez. Brief kaydındaki çakışma da "Güncel hâlini yükle" sunar; 409 gösterilirken gönder düğmesi kapalıdır.
- Testler: `audit.spec.ts`.

**Canlı durum ve kapanış (D7, D13, D23):**

| Bulgu | Karar | Alternatif | Test |
|---|---|---|---|
| Veritabanına ulaşılamayınca dashboard donmuş sayılarla "Canlı" diyordu | Hub'ın bir okuması en fazla beş yoklama aralığı (2,5 sn) sürer; yanıt vermeyen veritabanı da okunamaz sayılır. Okuma hatasında hub son anlık görüntüyü bir kez `stale: true` ile yayınlar; ilk başarılı okuma işareti kaldırır. Arayüz "Sayılar şu an güncellenemiyor" der, hızları "—" gösterir ve grafiğe eklemez | Akışı kapatmak: istemci yeniden bağlanır ve aynı hatayı alır, son sayılar da kaybolur | `TestAnUnreadableDatabaseMarksTheSnapshotStale`, `send-flow.spec` |
| Kapanış kitle üretimini kesmiyordu: süren model çağrısı boşaltma süresini dolduruyordu | `POST /segment` akışlar gibi `httpx.StreamContext` kullanır: kapanışta model çağrısı iptal edilir, kira bırakılır, istemci 503 `UNAVAILABLE` alır ve yeniden deneyebilir | — | `TestShutdownEndsTheAudienceGeneration` |
| Yanıtı kaybolan bir onay ya da planlama tekrarlanınca saklı yanıt, o arada değişmiş kampanyanın eski hâlini ekrana basıyordu | Tekrar edilen yanıt `Idempotent-Replayed: true` başlığını taşır; gövde ilk yanıtın aynısıdır (D13). Arayüz bu başlıkta gövdeyi değil kampanyanın güncel hâlini okur | Planlama ve iptali kayıtlı yanıt yerine duruma göre idempotent yapmak: D13'ün "aynı anahtar, aynı yanıt" güvencesi bu iki uçta bozulurdu | `TestScheduleReplaysTheSameRequest`, `audit.spec` |
| Biten gönderimin dashboard'u akışı açık tutuyordu | Bitmiş (bayat olmayan) anlık görüntüden sonra EventSource kapanır; bitmiş gönderimde hızlar "—" gösterilir (son pencerenin hızı "şu an" değildir) | — | `send-flow.spec` |

**Bedel:**

- Geri çekilmedeki kampanya 5 dakikaya kadar bekleyebilir; geri çekilme bellekte ve süreç saatiyle tutulur (D9'un istisnası: yalnızca yeniden deneme temposudur, gönderim kararı değil), worker yeniden başlayınca sıfırlanır.
- Her seferinde panik veren bir kanal turu partisini bırakır ve bir sonraki yoklamada yeniden dener: kanal ilerlemez ve her yoklamada loglanır, ama hiçbir mesaj suçsuz yere `failed` olmaz. Tek bir mesajın gönderimindeki panik ise o mesajın kirasını bırakmaz; kira dolunca çökme sayılır ve beş çökmede mesaj sonuçlanır (S38), döngü olmaz.
- Panik değeri loglara yalnızca türüyle yazılır (çalışma zamanı hatasının kendi mesajı hariç; `logx.PanicValue`): serbest metin kişisel veri taşıyabilir. Yer, yığından okunur.
- Bayat işareti yalnızca hub'ın okuyamadığını söyler; api'nin kendisine ulaşılamıyorsa arayüz zaten "yeniden bağlanıyor" der.
- Dördüncü grubun bulguları (İngilizce binlik ayırıcı, içerik sorunlarının sınırı vb.) açık kaldı.

**Kod incelemesi (2026-12-01):** code-reviewer denetim değişikliklerinde kritik ve yüksek bulgu bulmadı; 7 orta, 10 düşük. Kullanıcı üç grubu seçti, her biri önce kırmızı testle düzeltildi: worker paniği (#1, #5, #8, #11, #17), arayüz (#2, #4, #12, #13, #16), kural operatörü ve canlı okumanın süresi (#3, #6). Seçilmeyenler (faz kaydına açık): #7'nin bu düzeltmelere düşmeyen eksik testleri (geri çekilmenin ikiye katlanması ve tavanı, Prepare ve Apply zaman sınırı, kodlama hatasının tek mesajı düşürmesi, onay ve plan panellerinde 409), #10 başarısız kampanyanın geri çekilme kaydı haritadan silinmiyor, #14 hardening testinde sabit bekleme ve gevşek sınır, #15 belirsiz mesajın bozuk saklı gövdesi sağlayıcıya sorulmadan `failed(render_limit)`. #8'in gönderim ve sonuçlandırma goroutine'leri için ayrı test yok (panik enjekte edecek bir kanca yok).

**Faz 5 kapanış incelemesi (2026-12-01):** Fazın 178 kod dosyasında kritik ve yüksek bulgu yok; 3 orta, 3 düşük yeni bulgu. Kullanıcı üç ortayı seçti, önce kırmızı testle düzeltildi (`audit.spec`):
- Planla ve iptal sürümü değiştirmediği için yanıtı kaybolan isteğin anahtarı, kampanya değiştikten sonra aynı an yeniden seçilince de kullanılıyordu; sunucu saklı yanıtı dönüyor, istek sessizce hiçbir şey yapmıyordu. Eylemin anahtarı artık kampanyanın son değişikliğini (`updated_at`) de içerir: kaybolan yanıtın tekrarı aynı anahtarla gider, değişmiş kampanyada yeni istek yeni anahtarla.
- İçerik kaydı 409 alınca düzenleyici "Güncel hâlini yükle" sunar; yazılan metin kalır, sonraki kayıt yeni sürümle gider.
- Gönder diyaloğu ya da plan formu açıkken içerik düzenlenirse "Gönderimi başlat" ve "Planla" kapanır.

Seçilmeyen düşükler (faz kaydına açık): api istek kapısı panik değerini serbest metin olarak logluyor (`gate.go`; worker'daki `logx.PanicValue` kuralına uymuyor); plan formunun en erken anı dakikaya kırpıldığı için sunucunun reddettiği bir an olabiliyor; DNS hatasında `ProxyTrust` her LLM isteğinde kilit altında 1 sn'lik arama yapıyor.
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -n -i \"panic\\|recover\" api/gate.go | head; grep -n -iE \"stale|timeout|interval|5 \\*|/ 5|sent_per_s|requests_per_s|window\" live/live.go | head -30"
}
```

#### Araç sonucu

```
41:// §7.1): request id, panic recovery, access log, Host allowlist and, for
56:			if p := recover(); p != nil {
57:				a.log.Error("panic in handler", "request_id", rid, "panic", textx.Truncate(stringify(p), 300))
160:	return "non-string panic value"
54:	SentPerSecond     float64 `json:"sent_per_s"`
55:	RequestsPerSecond float64 `json:"requests_per_s"`
77:	// Stale says the database could not be read: these are the last numbers
79:	Stale bool `json:"stale,omitempty"`
95:// rateWindow is the window of the per-channel rates; requestLag ends the
96:// request window a second ago, because an attempt is recorded only once its
99:	rateWindow = 5
110:           count(*) FILTER (WHERE m.sent_at > clock.app_now() - make_interval(secs => $2)) AS recent,
115:           count(*) FILTER (WHERE a.started_at > clock.app_now() - make_interval(secs => $2 + $3)
116:                              AND a.started_at <= clock.app_now() - make_interval(secs => $3)),
124:	rows, err := q.Query(ctx, snapshotSQL, campaignID, float64(rateWindow), float64(requestLag))
151:			ch.RequestsPerSecond += float64(*recent) / rateWindow
157:		ch.SentPerSecond += float64(*recent) / rateWindow
194:// readPolls bounds one read of the hub, in poll intervals (2.5 s at 500 ms).
198:// subscribers (D7): N viewers cost one query per interval, not N.
201:	interval time.Duration
216:// NewHub returns a hub polling every interval (500 ms in production).
217:func NewHub(db Querier, interval time.Duration, log *slog.Logger) *Hub {
218:	return &Hub{db: db, interval: interval, log: log, feeds: map[string]*feed{}}
252:	t := time.NewTicker(h.interval)
267:	rctx, cancel := context.WithTimeout(ctx, readPolls*h.interval)
284:		s.Stale = true
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 480,612p DECISIONS.md"
}
```

#### Araç sonucu

```
  - (c) `sent` = teslim edildi (teslim raporu, R58).
- **Karar:** (a).
  - `sent`: sağlayıcı bu anahtarın sorumluluğunu aldı; 2xx ya da önceki kabulün tekrarı. Sağlayıcı kimliği saklanır.
  - Belirsiz sonuç, bir tekrar ya da anahtar sorgusu çözene kadar bitmemiş sayılır (D4).
  - Başarısızlık nedenleri: `rejected`, `exhausted`, `outcome_unknown` (arayüzde "belirsiz"), `render_limit`, `payload_mismatch` (aynı anahtara farklı içerik; alıcının değil bizim hatamız, metrikle izlenir).
  - Atlanma nedenleri: `no_consent`, `invalid_contact`.
  - Metrikler yalnızca korunan yazım başarılı olunca artar.
  - Arayüzde her durum Türkçe etiket ve açıklamayla gösterilir.
- **Gerekçe:** Doğrulanabilen tek gerçek sağlayıcının kabulüdür.
  - (b) zaman aşımında belirsiz kalır.
  - (c) teslim raporu gerektirir (bonus).
- **Bedel:** Sayılar kısa süre geride kalabilir; teslim edilmeyen mesajlar görünmez.
- **Revizyon (2026-11-29, bağımsız inceleme):** `payload_mismatch` nedeni eklendi (B7); belirsiz sonuç D4'teki tek kurala bağlandı (B11).
- **İlgili:** R20, R22, R58, Y19.
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi).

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
- **Revizyon (2026-12-01, Faz 5, D31):** Tekrar edilen yanıt `Idempotent-Replayed: true` başlığını taşır; gövde değişmez. Arayüz bu başlıkta kampanyayı yeniden okur.

## D14 — Teknoloji yığını

| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| Veritabanı | PostgreSQL 16 | MySQL 8; SQLite | SKIP LOCKED, advisory lock, jsonb, şablon DB |
| Go HTTP | Standart kütüphane `net/http` (Go 1.22+ yönlendirme) | chi; Gin; Echo | Ek bağımlılık yok |
| DB erişimi | `pgx/v5` + elle yazılmış SQL; segment için küçük derleyici | sqlc; GORM | Dinamik SQL şeffaf kalır |
| Migration | goose (gömülü), `migrate-seed` işinde | golang-migrate | |
| JSON doğrulaması | Üç katman (aşağıda): ham bayt kontrolleri, `santhosh-tekuri/jsonschema/v6`, Go'da anlamsal kurallar | `xeipuuv/gojsonschema`; `google/jsonschema-go`; yalnızca Go struct doğrulaması | Tek şema dosyası; Claude'a giden sürümden desteklenmeyen anahtarlar çıkarılır |
| LLM istemcisi | Resmî `anthropic-sdk-go`; model ve effort env'den | — | R61 |
| Gözlem | `log/slog` (JSON), `prometheus/client_golang` | zap; zerolog | |
| Frontend | Vue 3 + TypeScript + Vite + Vue Router + Pinia; Vitest + Vue Test Utils + `vue-tsc`; ağır UI kütüphanesi yok | Vuetify; PrimeVue | Hafif kalır |
| Sunum | nginx (SPA + `/api` proxy; SSE tamponlaması kapalı) | Caddy | |
| İmajlar | Çok aşamalı build; sürümü sabit, çok mimarili temel imajlar; root olmayan kullanıcı; exec biçiminde entrypoint | — | R35a, R36g, R42a |

**JSON doğrulaması** (LLM çıktısı ve API girdileri):

1. **Ham baytlar:** Boyut sınırı ve yinelenen anahtar kontrolü. Go'nun `encoding/json` paketi yinelenen anahtarda sonuncuyu sessizce tutar; `Decoder.Token()` ile anahtarları gezen kısa bir kontrol bunu yakalar. Ek bağımlılık gerekmez.
2. **JSON Schema:** `github.com/santhosh-tekuri/jsonschema/v6` (JSON Schema 2020-12).
   - Yakaladıkları: eksik zorunlu alan, bilinmeyen alan (`additionalProperties: false`), yanlış tip, enum, `anyOf` dalları.
   - Hata çıktısı her ihlalin JSON yolunu verir (ör. `/conditions/0/op`). Bu yollar, onarım denemesinde modele geri gönderilen hata listesini ve arayüzdeki alan bazlı hataları üretir.
3. **Go'da anlamsal kurallar:** Şemadan geçen çıktı tipli bir struct'a çözülür (`DisallowUnknownFields` ile). Ardından alan kayıt defteri, 1–365 gün aralığı, kanonikleştirme, render edilmiş metinde 160/80 limitleri, değişkenler ve doğruluk uyarıları kontrol edilir (D5, D6). Bunlar JSON Schema'nın işi değil; örneğin 160 sınırı ancak kişiselleştirmeden sonra kontrol edilebilir.

- **Tek şema, iki kullanım:** Şema tek dosyada durur.
  - Backend tam şemayla doğrular.
  - Claude'a giden sürümden structured outputs'un desteklemediği anahtarlar (`minLength`, `maxLength`, `minimum`, `maximum` vb.) çıkarılır.
  - mock-llm bu anahtarlarda gerçek API gibi 400 döndürdüğü için (D6), çıkarma unutulursa testler kırılır.
- **Alternatifler:**
  - `xeipuuv/gojsonschema`: en fazla draft-07; bakımı yavaşladı.
  - `google/jsonschema-go`: Go tiplerinden şema çıkarabiliyor ama daha yeni.
  - Yalnızca Go struct doğrulaması: bağımlılık yok, ama Claude'a giden şema ayrıca elle yazılır ve iki kaynak zamanla birbirinden kayar.
- Kütüphanenin güncel sürümü ve API'si kod fazında kontrol edilecek.

- **Revizyon (2026-11-30, Faz 4):** Sürümler ve uygulamada netleşenler:
  - `anthropic-sdk-go/v2` v2.15.0 (API sürümü `2026-10-21`). Key'i `Authorization: Bearer` başlığıyla gönderir. İstemci `option.WithoutEnvironmentDefaults()` ile kurulur: SDK ortamdan hiçbir şey okumaz (`ANTHROPIC_*`, profil dosyası); ayarlar yalnızca `internal/config`'ten gelir. Testi: `TestClientWireContract`.
  - `golang.org/x/text` v0.44.0 (NFC). Türkçe harf katlama `internal/textx`'te açık kurallarla yapılır.
  - Pinia 4.1.0.
  - Lint: `strings.ToLower`/`ToUpper`/`EqualFold` `textx` dışında, SQL kuran paketlerde `fmt.Sprint*`, web'de `toLowerCase`/`toUpperCase` yasak. Standart kurallar Türkçe değil: Go'da `ToUpper("i")` "I", `EqualFold("İ", "i")` false; JS'te `"İ".toLowerCase()` iki kod noktası.
- **İlgili:** R24, R36, R40, R42, R61.
- **Durum:** Kabul (2026-11-28; 2026-11-30'da Faz 4 uygulamasıyla revize edildi).

## D15 — Faz 1'den kalan noktalar

| Nokta | Karar | Alternatif |
|---|---|---|
| Abonelikten çıkma bağlantısı (R9e) | Mesaj başına `{PUBLIC_BASE_URL}/abonelik-iptal/{token}`; token = HMAC(gizli anahtar, mesaj kimliği), anahtar env'den gelir. Yeniden oluşturulan satır aynı baytları üretir (D3, S39). Bağlantının izni kapatan bir endpoint'e gitmesi bonus. | Rastgele token (satır yeniden oluşturulunca içerik değişir); sabit bağlantı |
| CTA bağlantısı (Y16) | İsteğe bağlı `campaigns.cta_url`; yalnızca `https` kabul edilir. Yalnızca e-postada kullanılır: sistem bağlantıyı abonelikten çıkma satırından önce ekler. Bu adres R12b'de uyarı üretmez. SMS'te bağlantı yoktur, karakter bütçesi değişmez. | Bağlantıyı LLM'e yazdırmak (uydurma URL riski, R12b) |
| Seed zamanı (R19c) | Her açılışta `now − anchor_at` kadar kaydırma (D11) | Her açılışta yeniden seed (kampanyaları siler) |
| Canlı akış biçimi (R21b) | SSE (D7) | WebSocket |
| Model (R28c) | Varsayılan `claude-opus-5-5`, env ile değiştirilebilir (D6) | — |
| Metin normalleştirme | Tüm metin girdileri NFC'ye; sayım kod noktasıyla (R8b) | Normalleştirmesiz (NFD'de "ş" iki karakter sayılır) |
| Eşikler | R satırlarındaki öneriler aynen kabul (zaman aşımları, retry, kira, limitler); hız sınırı 90/sn (D2); adım başına ≤ 5 LLM çağrısı (D6); çökme sınırı 5 (D1) | — |

- **Revizyon (2026-11-29, bağımsız inceleme):** Abonelikten çıkma token'ı deterministik oldu (B7); hız 90/sn'ye indi (B4); CTA bağlantısı eklendi (B15).
- **Revizyon (2026-11-30, Faz 4 M3):** Uygulamada kesinleşenler:
  - Bağlantı `{PUBLIC_BASE_URL}/abonelik-iptal/{token}`, token HMAC-SHA256(`UNSUBSCRIBE_HMAC_KEY`, `message_id(kampanya, 'email', alıcı)`) base64url; önizleme gönderimdeki bağlantının aynısını gösterir. `/abonelik-iptal/:token` şimdilik bilgi sayfasıdır.
  - Satırın metni sabit: "Bu e-postaları almak istemiyorsanız aboneliğinizden çıkabilirsiniz: <bağlantı>". Kampanya bağlantısı "Kampanya sayfası: <bağlantı>" olarak ondan önce gelir; ikisi de gövde sınırına sayılmaz.
  - Geri dönüş metinleri: `first_name` → "Değerli Müşterimiz", `last_name` → boş, `city` → "şehriniz". Süslü parantez içeren bir değer de geri dönüş metnini alır: tek geçişli render onu yorumlamaz, ama mesajda `{{` görünmemeli ve değer yanındaki parantezle de `{{` oluşturamaz (R10g).
  - SMS altbilgisi (`SMS_FOOTER`) kendi satırında eklenir ve 160'a sayılır.
- **Revizyon (2026-11-30, Faz 4 kapanışı):** Kampanya bağlantısının şeması büyük harfle yazılmışsa (`HTTPS://`) küçük harfle saklanır; önceden doğrulamayı geçip veritabanı kısıtına takılıyor ve 500 dönüyordu. Süslü parantez içeren bağlantı reddedilir (`CTA_URL_INVALID`), çünkü e-postaya `{{` olarak giderdi (R10g). Test: `TestCTALinkForms`.
- **İlgili:** R8, R9, R12, R15, R19, R21, R28, Y16.
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te revize edildi).

## D16 — Çalışma zamanı sınırları: portlar, ağlar, veritabanı rolleri ve secret'lar
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -rn \"Değerli Müşterimiz\\|şehriniz\\|Kampanya sayfası\\|aboneliğinizden\" content/*.go | grep -v _test | head; grep -rn \"idem\\.\\|withIdem\\|replay\" api/*.go | grep -v _test | head -30"
}
```

#### Araç sonucu

```
content/render.go:33:	return "Kampanya sayfası: " + url
content/render.go:40:	return "Bu e-postaları almak istemiyorsanız aboneliğinizden çıkabilirsiniz: " + url
content/template.go:21:	{Name: "first_name", Fallback: "Değerli Müşterimiz"},
content/template.go:23:	{Name: "city", Fallback: "şehriniz"},
content/template.go:30:	"tr": {"first_name": "Değerli Müşterimiz", "last_name": "", "city": "şehriniz"},
api/campaigns.go:98:func (a *API) withReplay(w http.ResponseWriter, r *http.Request, scope string, body []byte, run func(tx pgx.Tx) (idem.Stored, error)) {
api/campaigns.go:100:	hash := idem.Hash(scope, append([]byte(r.Header.Get("If-Match")+"\n"), body...))
api/campaigns.go:101:	var resp idem.Stored
api/campaigns.go:103:		outcome, stored, err := idem.Begin(r.Context(), tx, scope, key, hash)
api/campaigns.go:108:		case idem.Replay:
api/campaigns.go:109:			resp = replayed(*stored)
api/campaigns.go:111:		case idem.Mismatch:
api/campaigns.go:117:		return idem.Complete(r.Context(), tx, scope, key, resp)
api/campaigns.go:137:// replayed is a stored answer marked as a repeat.
api/campaigns.go:138:func replayed(s idem.Stored) idem.Stored {
api/campaigns.go:149:func storedJSON(status, version int, v any) (idem.Stored, error) {
api/campaigns.go:152:		return idem.Stored{}, err
api/campaigns.go:154:	return idem.Stored{Status: status, Headers: map[string]string{"ETag": etag(version)}, Body: append(b, '\n')}, nil
api/campaigns.go:176:	a.withReplay(w, r, "POST /api/campaigns/"+id+"/approve", body, func(tx pgx.Tx) (idem.Stored, error) {
api/campaigns.go:179:			return idem.Stored{}, err
api/campaigns.go:203:	a.withReplay(w, r, "POST /api/campaigns/"+id+"/send", body, func(tx pgx.Tx) (idem.Stored, error) {
api/campaigns.go:206:			return idem.Stored{}, err
api/campaigns.go:226:	hash := idem.Hash(createScope, body)
api/campaigns.go:227:	var resp idem.Stored
api/campaigns.go:229:		outcome, stored, err := idem.Begin(r.Context(), tx, createScope, key, hash)
api/campaigns.go:234:		case idem.Replay:
api/campaigns.go:235:			resp = replayed(*stored)
api/campaigns.go:237:		case idem.Mismatch:
api/campaigns.go:248:		resp = idem.Stored{
api/campaigns.go:253:		return idem.Complete(r.Context(), tx, createScope, key, resp)
api/schedule.go:40:	a.withReplay(w, r, "POST /api/campaigns/"+id+"/schedule", body, func(tx pgx.Tx) (idem.Stored, error) {
api/schedule.go:43:			return idem.Stored{}, err
api/schedule.go:85:	a.withReplay(w, r, "DELETE /api/campaigns/"+id+"/schedule", body, func(tx pgx.Tx) (idem.Stored, error) {
api/schedule.go:88:			return idem.Stored{}, err
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 612,770p DECISIONS.md"
}
```

#### Araç sonucu

```
- **Bağlam:**
  - Uygulama girişi yok ve sınır yerel demo (D10). Yine de bir servisin yanlış yapılandırılması ya da ele geçirilmesi etkisini dar tutmalı.
  - Gerçek kimseye mesaj gitmemeli (R14d); key loglara, hata yanıtlarına ve frontend'e çıkmamalı (R28d).
  - Sistem `.env` olmadan da ayağa kalkmalı (R42a); gizli bilgi yalnızca env'den gelmeli (R36a).
- **Seçenekler:**
  - (a) katmanlı sınırlar: host'a tek açık port, internetsiz iç ağ, bileşen başına veritabanı rolü, servis başına secret;
  - (b) düz yapı: tek ağ, tek veritabanı rolü, tüm servislere ortak `env_file`, servis portlarının hepsi `127.0.0.1`'de açık;
  - (c) (a) ile aynı, ama `.env`'siz açılışta secret'lar ilk açılışta rastgele üretilip bir volume'de saklanır.
- **Karar:** (a).
  - **Portlar:** Host'a yalnızca `web` yayınlanır, yalnızca `127.0.0.1`'e; port env ile değişir (R42f). `api`, `worker`, mock'lar ve `postgres` yayınlanmaz. `/metrics`, `/healthz` ve mock inceleme uçlarına iç ağdan erişilir: testlerden ve `docker compose exec` ile.
  - **Ağlar:**
    - `core` (`internal: true`): bütün servisler; internete çıkış yok.
    - `edge`: yalnızca `web` ve `api`. `web` host portunu bu ağ üzerinden yayınlar; `api` Claude API'ye bu ağdan çıkar. İkisinin de internete çıkışı var; dışarıya istek atan kod yolu ise yalnızca `api`'de (Claude). nginx yalnızca `api`'ye proxy yapar.
    - Worker'ın ağında internet olmadığı için yanlış girilmiş bir sağlayıcı adresi bile gerçek bir servise ulaşamaz (R14d).
  - **Veritabanı rolleri:**
    - Migration rolü (`scc_migrator`): Postgres imajının kurduğu yönetici rol; DDL ve rol yönetimi. Yalnızca postgres ve migrate-seed bilir.
    - Uygulama rolü (`scc_app`; api, worker): `public` şemasında DML; `segment_versions`, `content_versions` ve `llm_calls`'ta yalnızca INSERT. Seed tablolarını yalnızca okur.
    - Mock rolü (`scc_mock`): yalnızca `mock_provider` şeması; uygulama tablolarının verisini okuyamaz ve yazamaz. Tablo adları `pg_catalog`'da her role açıktır.
    - İki rol de `clock.app_now()`'ı kullanır (`clock` şeması, D9).
  - **Secret'lar:** Her servise yalnızca gereken secret verilir; compose'ta servis başına `environment` kullanılır, ortak `env_file` kullanılmaz.
    - `ANTHROPIC_API_KEY` yalnızca `api`'de.
    - Abonelikten çıkma HMAC anahtarı (D15) `api` ve `worker`'da.
    - DB parolaları yalnızca o rolü kullanan serviste. Tek istisna migrate-seed: rolleri kurup parolalarını her çalışmada yeniden uyguladığı için uygulama ve mock parolalarını da bilir.
  - **`.env`'siz açılış (R42a):** Key yoksa mock-llm kullanılır. HMAC anahtarı ve DB parolaları için compose'ta açıkça "yalnızca yerel demo" diye adlandırılmış varsayılanlar bulunur. DB portu yayınlanmadığı ve tek açık port `127.0.0.1`'e bağlı olduğu için bu değerler host dışından kullanılamaz.
  - **Loglar ve imajlar:**
    - slog işleyicisi adında `authorization`, `password`, `secret`, `token` ya da API, HMAC, imzalama veya özel anahtar (`api_key`, `hmac_key` …) geçen alanları tümüyle gizler.
    - Adında `email`, `phone`, `msisdn`, `e164` ya da `recipient` geçen alanları, bu adı taşıyan grupların içindekiler dahil, maskeler: e-posta ilk harfini ve alan adını, telefon son iki hanesini korur (R36e).
    - Backend ve web build bağlamlarının ikisi de `.env` dosyalarını dışarıda bırakır; build argümanlarında secret yoktur.
- **Gerekçe:** Her sınır, bir yanlış yapılandırmanın ya da hatanın etkisini daraltır.
  - Worker'a gerçek bir adres girilse bile ağ çıkışı yoktur; mock-provider uygulama verisine erişemez; uygulama rolü değişmez sürümleri değiştiremez.
  - Tek açık port, kurulumdaki port çakışması riskini de (requirements.md §6) azaltır.
  - (b) daha basittir, ama bu korumaları yalnızca kod disiplinine bırakır.
  - (c) repoda hiç varsayılan bırakmaz; ama ilk açılışa bir adım ekler ve volume silinince abonelikten çıkma token'ları değişir.
- **Bedel:**
  - Compose dosyası iki ağ ve servis başına ortam değişkenleriyle uzar; migration'lar rolleri ve yetkileri de kurar.
  - Değerlendirici iç uçlara `docker compose exec` ile ulaşır; bu komutlar README'de yazılır.
  - Compose'taki demo varsayılanları gizli değildir; gizli bilgi taramasında (R36a) bilinçli istisna olarak kaydedilir.
- **Revizyon (2026-11-29, Faz 3 uygulaması):** Bağımsız plan incelemesi dört noktayı düzeltti; çıkış durumu ölçüldü.
  - "İnternete yalnızca api çıkar" yanlıştı: `web` de NAT'lı `edge` ağında. Ölçüm: worker ve mock-provider'dan çıkış yok; api ve web'den var. Web için masquerade'i kapalı ayrı bir ağ denendi; Docker Desktop'ta çıkışı engellemedi, bu yüzden alınmadı.
  - migrate-seed'in uygulama ve mock parolalarını bilmesi açık istisna olarak yazıldı.
  - Migration rolü adlandırıldı: `scc_migrator`, imajın yönetici rolü. Alternatif: init betiğiyle süper kullanıcı olmayan bir sahip rol.
  - Mock rolü için "göremez" yerine "verisini okuyamaz ve yazamaz" yazıldı.
- **Revizyon (2026-11-29, Faz 3 kapanış denetimi):** Maskeleme ve `.dockerignore` iddialarının kodda tam karşılığı yoktu.
  - `logx` telefon ve e-postayı maskelemiyordu; "adında `key` geçen" kuralı yalnızca API key'i kapsıyordu.
  - `web/.dockerignore` env dosyalarını dışarıda bırakmıyordu.
  - Kod karara uyduruldu ve testlendi (`TestPersonalDataIsMasked`, `TestMaskPersonal`, `TestDockerignoresKeepEnvFilesOut`).
- **Revizyon (2026-11-30, Faz 4 M4):** Worker `PUBLIC_BASE_URL` ve `UNSUBSCRIBE_HMAC_KEY`'i de okur: abonelik bağlantısı gönderimde render edilir; api ile worker'da farklı olurlarsa önizlemedeki bağlantı gidenden farklı olur. `SEND_RATE_PER_SECOND` worker ve api'de okunur (dashboard sınırı gösterir); 1–100 dışı değer başlangıç hatasıdır. Yeni tablolar `send_attempts` ve `send_audiences`: `scc_app` yalnızca SELECT ve INSERT.
- **İlgili:** R14, R28, R36, R42, Y1.
- **Durum:** Kabul (2026-11-29; aynı gün Faz 3 uygulaması ve kapanış denetimiyle revize edildi; 2026-11-30'da Faz 4'te revize edildi).

## D17 — Faz 3 iskeleti: imajlar, araçlar, seed ve test düzeni

- **Bağlam:** Faz 3'ün hedefi iş mantığı olmadan çalışan bir iskelet ve geliştirme araçları.
  - `docker compose up` `.env` olmadan çalışmalı (R42a); servisler healthcheck'lerle doğru sırada kalkmalı.
  - Seed tekrar çalıştırılabilir olmalı (R19b); Postgres host'ta 5432'yi işgal etmemeli.
  - İmajlar arm64 ve amd64'te çalışmalı; `make test` container içinde koşmalı (R43).
  - Plan, bu sohbeti görmeyen bir plan ajanının tasarımıyla karşılaştırılarak hazırlandı; uygulamada her madde ölçüldü.
- **Karar ve alternatifler:**

| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| Backend imajları | Tek Dockerfile, birden çok hedef: `app` (`scc api`, `worker`, `migrate-seed`), `mock-provider`, `mock-llm`, `tools`, `test`, `lint` | Her servise ayrı Dockerfile | Tek Go derlemesi; mock kodu uygulama imajına girmez |
| Runtime imajı | distroless static, uid 65532; healthcheck'ler exec biçiminde `probe` binary'siyle | alpine + wget | Kabuk yok, saldırı yüzeyi küçük; `probe` iç kontroller için de kullanılır |
| Taban imajlar | Index digest'iyle sabit: golang 1.27.4-trixie, postgres 16.16-alpine3.24, node 26.13.1 (LTS), nginx 1.30.8-alpine3.24, golangci-lint v2.15.0 (binary'si kopyalanır) | Etiketle sabitleme | Index digest iki mimariyi de kapsar; `platform:` yok |
| Race testleri | Test aşaması glibc'li trixie üzerinde, hedef platformda; std ve bağımlılıklar `-race` ile imaja önceden derlenir | alpine (musl) | musl'de race detector sorunlu; bağımlılık katmanı yalnızca go.mod ile değişir, her kod değişikliğinde disk dolmaz |
| Çapraz derleme | Build aşaması `$BUILDPLATFORM`'da, CGO kapalı | Emülasyonla derleme | amd64 imajı arm64'te yerel hızla derlenir |
| TypeScript | 6.0.3 | 7.0 (Go ile yazılan yeni derleyici) | typescript-eslint yalnızca `< 6.1` destekliyor |
| nginx | Resmî imaj + kendi non-root yapılandırması; `resolver 127.0.0.11` ve değişkenli `proxy_pass` | `nginx-unprivileged` imajı; sabit upstream | unprivileged imaj geride (1.30.6). Ölçüm: api'nin IP'si değişince web yeniden başlatılmadan 1 sn içinde yeni api'ye ulaştı |
| Postgres yerel ayarı | `--locale=C` | Varsayılan | musl ile glibc arasında collation farkı olmaz; Türkçe harf katlama zaten Go'da (D5) |
| Zaman | `clock` şeması: `clock.app_clock` ve `clock.app_now()` | `public` şeması | Mock rolü `public`'e erişmeden saati kullanabilir |
| Seed kapsamı | Tam R19: 5.000 kullanıcı, 20 sabit uç durum, örnek brief kitlesi kanal başına 150–400 (ölçüm: SMS 192, e-posta 215) | Temel veri şimdi, uç durumlar Faz 4'te | Sonradan değişiklik seed sürümünü ve `make reset`'i gerektirir |
| Seed üreteci | Repodaki splitmix64; yalnızca tamsayı aritmetiği (olasılıklar tamsayı yüzde); altın SHA-256 testi; deterministik birincil anahtarlar | `math/rand`, kayan nokta | Kayan nokta arm64'te farklı yuvarlanabilir (FMA); veri iki mimaride aynı olmalı |
| Seed uyuşmazlığı | Sürüm, tohum ya da kullanıcı sayısı değişirse migrate-seed "`make reset`" hatasıyla durur | Otomatik yeniden yükleme | Kampanya verisini sessizce silmemek |
| Zaman kaydırma | Olaylar, `users.created_at` ve `anchor_at` birlikte kaydırılır; 1 sn altı fark yok sayılır | Yalnızca olaylar (D11) | Her satırın çapaya uzaklığı korunur |
| Seed telefonları | `+90 500 0xx xx xx` bloğu | Gerçek operatör blokları | Resmî kurgusal blok bulunamadı. Abone kısmı 0 ile başladığı için kullanımda olmadığı varsayılır; bu bir varsayım, doğrulama değil. Hiçbir mesaj gerçek numaraya gitmez |
| Env değişkenleri | Tek kayıt defteri (`internal/config`); başka paketlerde `os.Getenv` lint ile yasak | Her pakette doğrudan okuma | R49d makineyle denetlenir |
| R49d yorumu | `.env.example` = compose'un `${…}` ile okuduğu kullanıcı değişkenleri = kayıt defteri. Her Go servisinin `environment:` anahtarları = kayıt defterinde o servise ait olanlar | Kodun okuduğu her değişkeni `.env.example`'a yazmak | Compose'un kurduğu iç değerleri `.env`'de ayarlamak etkisiz olurdu |
| Test düzeni | Ayrı compose projesi, internetsiz `sandbox` ağı, tmpfs Postgres, testlere özel sabit parolalar; paket başına şablon veritabanı; rol yarışları için kısa yeniden deneme | Host'ta Go, testcontainers | Değerlendiricide yalnızca Docker ve make gerekir (Y22) |
| Politika testleri | compose, Dockerfile, Makefile, `.env.example`, dokümanlar ve `ai-sessions/` testle denetlenir | Yalnızca inceleme | D16 kuralları (tek port, ağlar, servis başına secret) kod incelemesine kalmaz |
| docs-check kapsamı | README, CLAUDE.md, DECISIONS.md, `ai-sessions/README.md`, `docs/` ve `.claude/`; gereksinim matrisi ve case metni hariç. Zorunlu bir doküman eksikse kontrol hata verir | Bütün markdown | Gereksinim matrisi ileri faz hedeflerini (ör. bonus E2E) planlar; talimat değildir |
| Web portu | `WEB_PORT` varsayılanı 8088 | 8080 | 8080, 3000 ve 5173 geliştirme makinelerinde sık dolu |
| Proxy kanıtı | `/api/` altındaki her bilinmeyen yol Go'dan JSON 404 döner; ek uç yok | `/api/status` | "Yalnızca health endpoint" kapsamı korunur |

- **Bedel:**
  - Test imajı ilk derlemede büyüktür; Docker diski dar makinelerde temizlik gerekebilir.
  - Kendi paketlerimiz her `make test`'te yeniden derlenir.
  - Seed değişikliği `make reset` ister.
- **İlgili:** R19, R23, R27, R36, R42, R43, R49, R50, Y22; D9, D11, D14, D16.
- **Revizyon (2026-11-29, Faz 3 denetimi):** `requirements-auditor`'ın ilk koşusu kodun bu karardan saptığı yerleri buldu; kod karara uyduruldu.
  - Seed olasılıkları kayan noktalıydı; tamsayı yüzdeye çevrildi (seed sürümü 2). Altın digest darwin/arm64, linux/arm64 ve emülasyonlu linux/amd64'te aynı çıktı.
  - docs-check, `make test` içinde DECISIONS.md'yi görmüyordu: dosya test imajında yoktu ve eksik dosya sessizce atlanıyordu. Artık imajda; zorunlu doküman eksikse kontrol hata verir. Çok hedefli `make` satırlarında her hedef denetlenir.
  - commit-gate, zaman aşımında ve JSON ayrıştırıcı yokken commit'i geçiriyordu. Artık yavaş adımlar 1.100 sn'lik tek bir bütçeyi paylaşır; süre dolarsa ya da girdi okunamazsa commit engellenir. Karar yolları `TestCommitGate` ile sınanır.
  - pgx, URL'de olmayan ayarları `PG*` ortam değişkenlerinden okuyordu; bu ayarlar artık sıfırlanır (`TestConfigIgnoresPGEnvironment`).
  - Yeni testler: R19c (kaydırmadan sonra örnek brief aynı kitleyi bulur), R23b (DB geri gelince readiness kendiliğinden 200'e döner), `.gitignore`'un `.env` dosyalarını dışarıda tutması.
- **Durum:** Kabul (2026-11-29; Faz 3 planıyla onaylandı; aynı gün denetim bulgularıyla kod karara uyduruldu).

## D18 — Gizli bilgi korumaları ve CI

- **Bağlam:** `ai-sessions/` altındaki oturum kayıtları paylaşılacak (R50). Claude'un okuduğu ya da ekrana bastığı her şey bu kayıtlara girer; API key ne kayıtlara ne repoya girmeli (R51b). CI her push ve PR'da lint, test ve smoke testi koşmalı (R55). Kullanıcı isteği (2026-11-29): `.env` için Read/Edit deny kuralı; `.env` okuyan ya da `git commit --no-verify` ile pre-commit taramasını atlayan Bash komutlarını durduran bir PreToolUse hook'u; gitleaks pre-commit taraması (`ai-sessions/` dahil); GitHub Actions CI. Sözdizimi Claude Code dokümanından ve yayımlanmış ayar şemasından doğrulandı.
- **Seçenekler:**
  - (a) Katmanlı koruma: izin kuralları + bash-guard hook'u + commit-gate + git pre-commit hook'unda gitleaks (sabit Docker imajı) + CI.
  - (b) İzin kuralları ve pre-commit framework'ünün (pre-commit.com) gitleaks hook'u.
  - (c) Claude Code sandbox'ı: Bash komutlarında işletim sistemi düzeyinde okuma yasağı.
- **Karar:** (a).
  - İzin kuralları `Read(//**/.env)` ve `Edit(//**/.env)`. Dokümana göre `./path` oturumun o anki dizinine göre çözülür; bu oturumda dizin `backend/`'e kaydığında `./.env` kökü kapsamazdı. `Write(path)` kuralları eşleşmez; `Read` deny kuralı Write'ı da kapsar.
  - Hook'lar exec biçiminde (`command` + `args`) ve `onFailure: block`. Hook çökerse ya da zaman aşımına uğrarsa komut engellenir (Claude Code 2.1.295+; ortamdaki sürüm 2.1.330).
  - bash-guard her Bash komutunda çalışır; komutu kabuk gibi ayrıştırır (tırnaklar, `;`, `&&`, `$(...)`, `sh -c`) ve dört grup komutu engeller: `.env` okuma, kökten özyinelemeli arama, `.env` değerlerini basma, pre-commit taramasını atlama ya da kapatma.
  - gitleaks v8.30.1, index digest'iyle sabit; container `--network none` koşar, bulgular maskelenir. Pre-commit staged hâlleri ve her commit'te `ai-sessions/`'ın tamamını tarar. `make secrets-scan` git geçmişini ve commit'lenebilecek bütün dosyaları tarar.
  - CI: GitHub Actions, `ubuntu-24.04` (amd64). `actions/checkout` commit SHA'sıyla sabit, token salt okunur, gizli bilgi kullanılmaz. Dört iş: lint (actionlint dahil), `make test`, `make up` + `make smoke`, `make secrets-scan`.
- **Gerekçe:**
  - Doküman, deny kurallarının dosyayı adlandırmadan okuyan komutları (`grep -r pattern .`) ve dosyayı kendisi açan betikleri kapsamadığını yazıyor; bash-guard bu boşluğu daraltır.
  - (b)'deki pre-commit framework'ü host'ta Python ister (Y22) ve `SKIP=gitleaks` ile atlanabilir.
  - (c) en güçlü korumadır, ama her komutun çalışma biçimini değiştirir (Docker soketi, ağ izinleri). Ayrı bir karar olarak öneriliyor.
  - CI, GitHub runner'ları amd64 olduğu için native amd64 koşusunu da sağlar (R42a).
- **Bedel:**
  - bash-guard metinde `.env` geçen her komutu engeller; bunların bir kısmı yanlış alarmdır. `.env.example` ve kaçışlı `\.env` serbesttir.
  - Her commit Docker ister; Docker kapalıyken commit reddedilir.
  - CI imajları her koşuda sıfırdan derler (birkaç dakika).
- **Açık:** (c) sandbox önerisi kullanıcının kararını bekliyordu; Faz 5'te kapalı kalmasına karar verildi (aşağıdaki revizyon).
- **İlgili:** R27, R28, R41, R48, R50, R51, R55, Y22; D16, D17.
- **Revizyon (2026-12-01, Faz 5): imaj taraması (R36a) ve sandbox kararı.**
  - **Tarama:** `make image-scan` ve CI'daki `image scan` işi, yığının imajlarını Trivy 0.76.2 (digest'le sabit) ile tarar: compose'un derlediği backend ve web imajları ile sabitlenmiş postgres. İmaj tar'a kaydedilip salt okunur bağlanır; tarayıcıya Docker soketi verilmez. Düzeltmesi olan CRITICAL bulgu kırmızıdır, HIGH bulgular listelenir. Düzeltmesi olmayanlar atlanır, çünkü taban imaj güncellenene kadar yapılacak bir şey yoktur.
  - **İlk koşunun bulguları (2026-12-01):** Kendi Go imajlarımızda (distroless) HIGH ya da CRITICAL yok. web (nginx Alpine) 6 HIGH. postgres 7 HIGH (Alpine paketleri, örneğin libxml2) ve gosu'nun Go kütüphanesinde 25 HIGH ile 1 CRITICAL (CVE-2025-68121, crypto/tls).
  - **Kabul edilen istisna:** CVE-2025-68121 `scripts/image-scan/postgres.ignore`'da gerekçesiyle durur. gosu yalnızca kullanıcı değiştirip sunucuyu başlatır, TLS bağlantısı açmaz. Sabitlenmiş digest `postgres:16-alpine`'ın en yenisidir (2026-11-18); daha yeni bir imaj bu gosu'yu yeniden derlemedi. İmaj güncellenince istisna yeniden değerlendirilir.
  - **Alternatif (seçilmedi):** Yalnızca rapor; hiç kırmızı olmazdı.
  - **(c) Claude Code sandbox'ı (kullanıcı kararı, Faz 5 planının 12. kararı):** Kapalı kalır. Faz 5'in Docker ağırlıklı işiyle (Docker soketi, ağ) çakışır. Katman 1 ve 2'nin metin eşleştirmesi olması bilinen sınır olarak CLAUDE.md'de yazılı.
- **Durum:** Kabul (2026-11-29; kullanıcı isteğiyle, Faz 3 içinde).

## D19 — API sözleşmesi ve istek kapısı

- **Bağlam:** Faz 4'te uçlar, başlıklar, hata zarfı ve canlı akış koda döküldü. Ayrıntılı sözleşme [docs/api.md](docs/api.md)'de.
- **Karar ve alternatifler:**

| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| Sürüm | Yanıtlarda `ETag: "<version>"`; düzenlemeler `If-Match` ister (yoksa 428), eski sürüm 409 ve `current_version` | Sürümü gövdede taşımak | Standart HTTP başlıkları; istemci ve testler sürümü tek yerden okur |
| Hata zarfı | `code`, `message`, `params`, `errors[]` (JSON pointer, alan kodu, parametreler) | Yalnızca kod ve mesaj | Arayüz hatayı alanın yanında gösterir; aynı liste onarım isteğine de gider |
| Kod kayıt defteri | `internal/apperr` kodları ve HTTP durumlarını tutar; `docs/api.md` ve `web/src/i18n/errors.ts` aynı kodları listeler; `TestErrorCodesDocumented` üçünü karşılaştırır | Kodları handler'larda serbest metin olarak yazmak | Belge, arayüz ve kod birbirinden kaymaz |
| İstek doğrulaması | Ham bayt (64 KiB, UTF-8, tek değer, yinelenen anahtar yok, metinlerde U+0000 yok) → JSON Schema → katı çözüm → alan kuralları | Yalnızca Go struct'ına çözmek | Go'nun çözücüsü eksik alanı sıfırlar, yinelenen anahtarda sonuncuyu tutar (D14) |
| Yol ve yöntem | Bilinen yolda yanlış yöntem 405 ve `Allow`; bilinmeyen yol JSON 404 | Her ikisine 404 | İstemci hatası ayırt edilir; smoke testi 404'ün Go'dan geldiğini görür |
| Liste | Yeniden eskiye, `(created_at, id)` üzerinden opak imleç | Sayfa numarası | Eşzamanlı eklemelerde kayma olmaz |
| Kimlikler | Kampanya, sürüm ve çağrı kimlikleri Go'da UUIDv4; mesaj kimliği SQL'de UUIDv5 (D3) | Sequence | Uygulama rolüne sequence yetkisi gerekmez; kimlik istemciye sızdırılabilir bir sıra taşımaz |
| Elle kural | `PUT /segment` her geçerli kuralı kabul eder; arayüz yalnızca değer düzeltmeye izin verir (Y7) | Sunucuda da yapısal değişikliği reddetmek | Koruma doğrulayıcıdadır; kısıt arayüzün sadeliği için |

- **Revizyon (2026-11-30, M2):** Ham bayt kontrolü metinlerde U+0000'ı da reddeder (`NUL_CHARACTER`); önceden böyle bir brief veritabanında hata verip 500 dönüyordu. Aynı kontrol LLM çıktısına da uygulanır. Brief'in kırpılması iki tarafta aynı kümeyle yapılır (`textx.TrimSpace`, `trimSpace`; ortak vektörler).
- **İlgili:** R1, R4, R5, R21, R33, R36, R39, Y7, Y24; D7, D10, D13.
- **Revizyon (2026-12-01, Faz 5, R36g, planın 11. kararı ve M3 incelemesi): LLM üretimine istemci başına hız sınırı.**
  - **Ne:** `POST /segment` ve `POST /content`, istemci başına ortalama dakikada `LLM_RATE_PER_MINUTE` (10) üretim ve art arda en fazla aynı sayı. Aşan istek 429 `RATE_LIMITED` alır, `Retry-After` başlığı ve `params.retry_after` (sn) beklemeyi söyler; arayüz Türkçe bekleme mesajı gösterir ve bekleme süresini saniye saniye geri sayar. Beklerken "Tekrar dene" göstermez (yine reddedilirdi); süre bitince mesajı kutusuyla birlikte kaldırır. Ekran okuyucu mesajı ilk hâliyle bir kez duyar, saniyeler yalnızca görünür. Yanıtta bekleme yoksa "biraz sonra" der (M4: ekranda kalan sabit "4 sn sonra" kısa sürede yanlış olur).
  - **Nasıl:** api sürecinin belleğinde, istemci başına GCRA: her dakika/N'de bir hak, N'lik kova. İlk dakikada en fazla 2N−1 istek geçebilir; ortalama N'dir. Modele hiç ulaşmayan istek (eski sürüm, süren üretim, olmayan kampanya) hakkını geri alır: runner'ın çağrı sayacı istek bağlamında tutulur. Boştaki istemciler dakikada bir temizlenir.
  - **İstemci kimliği:** nginx'in `X-Real-IP`'si, yalnızca istek nginx'ten (compose'da `web` adının çözüldüğü adres) geldiyse kullanılır. nginx başlığı tarayıcının gönderdiğiyle ezer; başka bir eşten gelen başlık yok sayılır, sınır eşin adresiyle sayılır.
  - **Saat:** Sürecin kendi saati (`time.Now`); sınır saklanmadığı için D9'un veritabanı saati burada rol oynamaz (D9'daki istisna).
  - **Alternatifler (seçilmedi):** Kampanya başına sınır (üretim kirası zaten aynı anda tek üretim sağlar, ama çok kampanyayla döngüyü durdurmaz); veritabanında paylaşılan sınırlayıcı (birden çok api replikasında doğru olur, ama her üretime bir yazım ekler); nginx `limit_req` (yapılandırmada kalır ve Türkçe hata zarfıyla yanıt veremez).
  - **Bedel:** Docker NAT'ının arkasında bütün tarayıcılar tek istemci sayılır; api-smoke (7 üretim) ve smoke-live (2) aynı kovayı paylaşır. Birden çok api replikasında her biri ayrı N verir.
  - **Testler:** `TestClientLimiterArithmetic` (tam 30 sn bekleme, yeniden dolum, iade, temizlik), `TestClientKeyTrustsOnlyTheProxy`, `TestLLMRequestsAreLimitedPerClient` (kitle ve içerik ucu), `TestARequestThatNeverReachedTheModelIsNotCharged`.
- **Durum:** Kabul (2026-11-30; Faz 4 planıyla onaylandı).

## D20 — LLM istemcisi ve çalıştırma döngüsü
```

### Araç çağrısı: Bash

```
{
 "command": "grep -nE \"^  [a-z-]+:$|name:\" .github/workflows/ci.yml | head -40; grep -rnE \"^FROM|^ARG .*VERSION|image:\" backend/Dockerfile web/Dockerfile web/e2e/Dockerfile compose.yaml 2>/dev/null | cut -c1-140"
}
```

#### Araç sonucu

```
5:name: ci
8:  push:
19:  lint:
20:    name: lint
27:      - name: make lint (golangci-lint, ESLint, vue-tsc, actionlint)
30:  test:
31:    name: make test
38:      - name: make test (offline sandbox, race detector, real Postgres)
41:  smoke:
42:    name: compose smoke
49:      - name: docker compose up without a .env file
51:      - name: smoke checks
53:      - name: sample brief through the API
55:      - name: the live LLM smoke test's steps, against the mock (R28f)
59:      - name: service logs
62:      - name: stop the stack
66:  chaos:
67:    name: chaos
74:      - name: docker compose up
76:      - name: kill the worker, stop the provider and the database, fail every request
78:      - name: service logs
81:      - name: stop the stack
86:    name: browser test
93:      - name: docker compose up
95:      - name: the sample brief in a browser, from the new campaign page to a completed send
99:      - name: keep the trace of a failed run
103:          name: e2e-artifacts
106:      - name: service logs
109:      - name: stop the stack
113:  images:
114:    name: image scan
121:      - name: build the images and scan them (Trivy)
124:  secrets:
125:    name: secret scan
133:      - name: gitleaks on the history and the files (ai-sessions/ included)
backend/Dockerfile:8:FROM ${GOLANGCI_IMAGE} AS golangci
backend/Dockerfile:12:FROM --platform=$BUILDPLATFORM ${GO_IMAGE} AS modules
backend/Dockerfile:20:FROM modules AS build
backend/Dockerfile:28:FROM ${RUNTIME_IMAGE} AS runtime-base
backend/Dockerfile:32:FROM runtime-base AS mock-provider
backend/Dockerfile:36:FROM runtime-base AS mock-llm
backend/Dockerfile:40:FROM runtime-base AS tools
backend/Dockerfile:45:FROM ${GO_IMAGE} AS test
backend/Dockerfile:80:FROM test AS lint
backend/Dockerfile:85:FROM runtime-base AS app
web/e2e/Dockerfile:6:FROM ${PLAYWRIGHT_IMAGE} AS e2e
web/Dockerfile:1:# Web image: the Vue SPA built with Vite and served by nginx as a non-root user.
web/Dockerfile:6:FROM ${NODE_IMAGE} AS deps
web/Dockerfile:12:FROM deps AS source
web/Dockerfile:15:FROM source AS test
web/Dockerfile:18:FROM source AS lint
web/Dockerfile:23:FROM source AS build
web/Dockerfile:29:FROM ${NGINX_IMAGE} AS runtime
compose.yaml:26:    image: postgres:16.16-alpine3.24@sha256:f2f98726820d0342055351c6e9d36e705f5bfffb3dd53ff556325114b08afb6d
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rhoE \"(golang|node|nginx|golangci-lint|playwright|trivy)[a-z/-]*:[v0-9][^@ \\\"]*\" backend/Dockerfile web/Dockerfile web/e2e/Dockerfile compose*.yaml Makefile scripts/*.sh .github/workflows/ci.yml 2>/dev/null | sort -u"
}
```

#### Araç sonucu

```
golang:1.27.4-trixie
golangci/golangci-lint:v2.15.0
nginx:1.30.8-alpine3.24
node:26.13.1-alpine3.24
playwright:v1.65.1-noble
trivy:0.76.2
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 770,906p DECISIONS.md"
}
```

#### Araç sonucu

```
- **Bağlam:** Faz 4 M2'de brief'ten kitle kuralını LLM üretir (key yoksa mock-llm, varsa Claude). Key olmadığı için gerçek API canlı doğrulanamıyor (Risk 1). Bu yüzden istek biçimi testle sabitlenir, mock gerçek API'nin kurallarını uygular (D21) ve her çıktı backend'de doğrulanır (D5).
- **Karar ve alternatifler:**

| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| İstemci | `option.WithoutEnvironmentDefaults()`: base URL ve key yalnızca `internal/config`'ten gelir. SDK retry'ı kapalı (`WithMaxRetries(0)`); istek ve yanıt dökümleri kullanılmaz | SDK varsayılanları | `ANTHROPIC_*` değişkenleri ve profil dosyaları isteği sessizce değiştiremez. Retry'lar çarpılmaz. Dökümler key başlığını içerir |
| İstek | SDK'nın beta ad alanı (`client.Beta.Messages.New`): `output_config.format` ile JSON Schema, `output_config.effort`; refusal fallback açıksa `fallbacks: "default"` ve beta başlığı. `thinking`, sampling parametreleri, prefill ve `tool_choice` gönderilmez | Kararlı ad alanı ve JSON'u prompt'ta istemek | Fallback yalnızca beta'da. Şema uyumunu API zorlar; backend yine de doğrular. claude-opus-5-5'te bu parametreler 400 döner |
| Effort ve `max_tokens` | `LLM_EFFORT=low`; segment için `max_tokens` 16.000 (düşünme de bu bütçeden düşer) | `medium` (modelin varsayılanı) | İş basit; gecikme önemli. Gerçek modelde ölçülemedi |
| Refusal fallback | Açık (Faz 5'te varsayılanı kapalıya çevrildi; aşağıdaki revizyon); `LLM_REFUSAL_FALLBACK=off` kapatır. Yedek modelin çıktısı da aynı doğrulayıcıdan geçer. Yanıtı veren model `llm_calls.served_model`'e, kullanıldığı da `fallback_used`'a yazılır ve arayüzde gösterilir | Kapalı: ret `LLM_REFUSED` ile biter | Gerçek modeldeki ret kullanıcıya hata yerine yanıt olarak döner. API alanı reddederse her çağrı 400 alır; o zaman değişkenle kapatılır (README) |
| Hata sınıfları | 408, 409, 429, 5xx (529 dahil) ve bağlantı hataları geçicidir: en fazla 2 retry. Bekleme max(`retry-after`, 1 sn·2ⁿ⁻¹ ±%20), istek içinde bir zamanlayıcıyla. `retry-after` kırpılmaz: tamsayı saniye, HTTP tarihi ya da `retry-after-ms` okunur; geçersiz değer (kesirli, negatif, `inf`) yok sayılır ve geri çekilme uygulanır. Adımın kalan süresine sığmayan `retry-after` adımı bitirir; erken denenmez. 400, 401, 402, 403, 404 ve diğer kalıcı durumlar kesindir, retry yoktur. `refusal` durdurur. `max_tokens` geçersizdir; çıktı tam görünse bile kullanılmaz (`OUTPUT_TRUNCATED`). Doğrulama hatası en fazla 2 onarım alır. `uninterpretable` nihaidir, onarılmaz | SDK'nın retry'ı | Her deneme kaydedilir; bütçe tek yerde tutulur (D6) |
| Bütçe | Adım başına en fazla 5 çağrı (1 + 2 retry + 2 onarım) | Ayrı bütçeler | D6; `TestCallBudgetIsFive` |
| Zaman aşımları | Çağrı 30 sn, adım 100 sn; istemci giderse çağrı iptal edilir | Tek zaman aşımı | Üretim kirası (120 sn) adımdan uzundur: çalışan adım kirasını kaybetmez. Çöken api kampanyayı en geç 120 sn sonra bırakır |
| Onarım | Tek turluk yeni istek: zarfta brief, önceki çıktı ve JSON yollu hatalar; asistan turu geri gönderilmez | Çok turlu konuşma | Prefill yasağı ve düşünme blokları yüzünden çok turlu yapı kırılgan |
| Zarf | Kullanıcı mesajı tek JSON nesnesi: `brief`, onarımda `repair` | Serbest metin, etiketler | Brief'teki metin (`</brief>` gibi) prompt'un yapısını bozamaz; alıcı verisi gitmez (R30d) |
| Kayıt | Her deneme `llm_calls`'a yazılır, istemci gitse de (`context.WithoutCancel`, 5 sn süre sınırıyla): `run_id`, tür (`initial`, `retry`, `repair`), sonuç, HTTP durumu, yanıtı veren model, doğrulama hataları, ham çıktı (en fazla 64 KiB). U+0000, Postgres saklayamadığı için U+FFFD olarak yazılır. İstek başlıkları ve key kaydedilmez | Yalnız başarılı çağrıyı kaydetmek | R32 denetimi; arayüz deneme sayısını buradan gösterir |
| Prompt | `internal/llm/prompts/segment.v1.txt` gömülüdür. Yeni metin yeni dosya ve yeni sürüm demektir; yayımlanmış her prompt'un özeti testte sabittir (`TestPublishedPromptsDoNotChange`) | Kodda sabit metin | Her `llm_calls` satırı gönderildiği metni sürümüyle anar |
| Kira ve yazım | Kira tek UPDATE'le alınır (sürüm, düzenlenebilir durum, boş kira). LLM çağrısı transaction dışında yapılır. Sonuç sürüm ve kira token'ıyla tek CAS'la yazılır; başarısızlıkta ya da istemci gidince kira bırakılır (5 sn süre sınırıyla). Kirası dolup başkasına geçen üretim yazamaz | Çağrı boyunca `SELECT … FOR UPDATE` | LLM süresince satır kilidi tutulmaz. Arada yapılan düzenleme kazanır, sonuç atılır (D13) |

- **Bedel:** Fallback alanı, yanıtı veren modelin bildirimi ve `usage` ayrıntıları gerçek API'de doğrulanamadı; mock'un `fallback` senaryosu SDK'nın ayrıştırmasını sınar. `retry-after` testi gerçek zamanda en az 1 sn bekler.
- **Revizyon (2026-11-30, M3):** Akışlı çağrılar (D23) aynı döngüden geçer: retry, onarım ve beş çağrılık bütçe ortaktır; bir `Observer` metni geldikçe alır. Akışa özgü sonuçlar: akış ortasındaki hata olayı türüne göre sınıflanır (200 durumundan sonra gelir); `message_stop` olmadan kopan akış `stream_incomplete` olur ve yeniden denenir, metni doğrulanmaz; zamanlayıcıların kestiği çağrı `first_event_timeout`, `idle_timeout` ya da `total_timeout` kaydıyla zaman aşımıdır. Akış çağrılarında SDK'ya istek süresi verilmez: gövdenin okunmasını da kısıtlardı.
- **İlgili:** R2, R24–R26, R28, R30, R32, R33d; D5, D6, D13, D21, D23.
- **Revizyon (2026-12-01, Faz 5, kullanıcı kararı):** Refusal fallback'in varsayılanı `off`. Geliştirme ortamında API key yoktu ve beta alanı gerçek API'yle hiç denenmedi. Değerlendirici kendi key'iyle çalıştırırsa ve API alanı reddederse her LLM çağrısı 400 alır, bütün LLM akışı kırılırdı; bu risk alınmadı. Kapalıyken model reddederse adım `LLM_REFUSED` ile biter (önceki alternatif). Key'i olan `LLM_REFUSAL_FALLBACK=on` ile açar ve `make smoke-live` ile dener; API alanı reddederse çıktı `LLM_REQUEST_REJECTED` gösterir ve ayarı geri almayı söyler. `TestRefusalFallbackIsOffByDefault`. Fallback kodu ve testleri (mock'un `fallback` senaryoları) yerinde kalır.
- **Durum:** Kabul (2026-11-30; Faz 4 planının 3. ve 6. kararları).

## D21 — mock-llm ve api-smoke

- **Bağlam:** Key yokken akış mock-llm ile çalışır (R29), testler ağa çıkmaz (R27b). Mock'un gevşek olması, üretimde 400 alacak bir isteğin testlerde geçmesi demektir.
- **Karar ve alternatifler:**

| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| Wire | Gerçek API'nin yanıt ve hata biçimi (`request-id` dahil); boş düşünme bloğu; yalnızca sabit mock anahtarı kabul edilir, başka her anahtar 401 alır | Süreç içi sahte istemci | Her testte SDK'nın kendi ayrıştırıcısı koşar; gerçek key'in mock'a gitmediği kanıtlanır |
| İstek denetimi | Gerçek API'nin 400'leri: sampling parametreleri, prefill, zorunlu `tool_choice`, kapalı ya da bütçeli thinking, desteklenmeyen şema anahtarları, `additionalProperties: false` eksikliği, `type` ya da `properties` yanında `anyOf`, isteğe bağlı ve birleşim tipli parametre sınırları, beta başlığı olmadan `fallbacks`, bilinmeyen alan, eksik `anthropic-version` | Denetimsiz mock | Üretimde reddedilecek istek testte de kırılır (`TestRequestChecksMatchTheRealAPI`) |
| Beyin | Brief `textx.FoldKey` ile katlanır; birkaç Türkçe kalıp tanınır: şehir (şemadaki listeden, "dışında" ile `not_in`), "son N gün/hafta/ay", sepet, alışveriş yapan ya da yapmayan, dil, kanal. İfade edilemeyen ölçütler (yaş, cinsiyet, sadakat, doğum günü) `unmapped`'e alıntılanır. Hiçbir ölçüt yoksa `uninterpretable`: "Mock bu brief'i yorumlayamadı" | Sabit yanıt | Örnek brief Y2'deki kuralı birebir verir (R2b); tanımadığı brief'te kural uydurmaz (R29e) |
| Senaryolar | Brief'teki `[mock:<ad>]` ya da `MOCK_LLM_SCENARIO`. `_once` senaryoları her üretimin ilk çağrısını bozar, onarımı ya da retry'ı başarılı olur: onarım senaryoları istekteki onarım alanına bakar; retry aynı gövdeyi tekrarladığı için `rate_limited_once` bir gövdenin tek sayılı görülmelerini 429'la yanıtlar. `rate_limited_long` iki dakika sonrasını HTTP tarihiyle bildirir (adıma sığmayan bekleme). Bilinmeyen ad 400 döner | Yalnız env | Değerlendirici onarımı ve hata durumlarını yeniden başlatmadan canlı görür (R29d); yazım hatası sessizce `ok` olmaz |
| SQL injection | `sql_injection` şehir değerini `İstanbul'; DROP TABLE users;--` yapar. Doğrulayıcı onu `UNKNOWN_CITY` ile yoluyla reddeder; onarımlar da reddedilir; 422 `LLM_OUTPUT_INVALID`. `sql_injection_once` onarımın çalıştığını gösterir | — | Model çıktısının yalnızca veri olduğunun kanıtı (R30a): `users` sayısı değişmez, sürüm yazılmaz |
| Test kancası | `Deps.OnRequest` gelen gövdeleri testlere verir | — | Golden request (R28e) ve kişisel veri kontrolü (R30d) |
| api-smoke | v2: kural üretimi; birebir kural (jsonb eşitliği) ve sayılar = referans SQL; elle düzeltme; injection → 422, `users` sayısı aynı, sürüm yok. Değerler psql'e değişken olarak bağlanır, SQL metnine girmez. LLM çağrılarına adım bütçesine uyan 110 sn verilir. Sağlayıcı `claude` ise birebir kontroller ve mock senaryoları atlanır | Go istemcisi | Faz 4 planının 4. kararı: host'ta yalnızca sh, curl ve psql (container'da) |

- **Revizyon (2026-11-30, M3):**
  - Mock `stream: true` isteklerini gerçek olay dizisiyle yanıtlar: `message_start`, `ping`, boş düşünme bloğu ve `signature_delta`, rastgele kod noktası sınırlarında (JSON kaçışlarının içinden de) bölünmüş `text_delta`'lar, araya `ping`'ler, `message_delta`, `message_stop`; parçalar arası gecikme `MOCK_LLM_CHUNK_DELAY_MS` (80).
  - Her senaryo önce bir yanıt planına dönüşür; plan JSON ya da SSE olarak yazılır. Akıştan önceki hatalar (429, 529, 5xx) iki biçimde de HTTP hatasıdır.
  - İçerik beyni: brief'in tonu ("samimi" → sen, "resmi" ya da hiçbiri → siz), sepet ifadesi ve indirimi; SMS ve konu, zarftaki en uzun değerlerle sınıra sığan ilk şablon. İndirimi SMS'te "%30", gövdede "yüzde 30" diye yazar.
  - Yeni senaryolar: `wrong_discount` ve `invented_link` (R12 uyarılarını canlı göstermek için, kullanıcı isteği), `sms_too_long`, `sms_too_long_once`, `unknown_variable`, `stream_error`, `stream_error_once`, `cut`, `slow_stream`, `slow_thinking`, `stall`, `ping_gap`.
  - Akış senaryoları yalnızca akışlı çağrıyı etkiler; stream'siz kitle adımı normal yanıt alır. Böylece senaryo, arayüzde içerik adımına kadar gelinip görülebilir.
  - api-smoke v3: nginx üzerinden içerik akışı (en az 5 `field_delta`, ilk ve son bayt arasında ≥ 1 sn), örnek brief'te uyarı 0, en kötü durumda SMS ≤ 160 ve konu ≤ 80, iki R12 senaryosunun uyarıları.
- **Bedel:** Beyin bir model değildir; README sınırlarını yazar. Mock'un kuralları gerçek API'den ayrışabilir; ayrışma ancak key'le koşan canlı smoke testinde (R28f, Faz 6) görülür.
- **Revizyon (2026-11-30, Faz 4 M4):** mock-provider tamamlandı: anahtar başına rezervasyon (30 sn'de devralma, token'la kabul); `H(tohum, anahtar, deneme)` ile deterministik hatalar (%5 503, %3 429 ve `Retry-After: 1–3`, %1 kabulden sonra geç yanıt); 50–500 ms gecikme; kendi sınırı (kanal başına herhangi bir 1 sn'de 100; aşan istek 429, gövde kodu `rate_limited`, enjekte 429'un kodu `injected_429`, `request_log`'da ayrı sonuçlar); durum ucu (`GET /v1/messages/{key}`) ve inceleme ucu (`GET /v1/inspect`). Kayıtlar varış zamanıyla yazılır. api-smoke v4: örnek brief onay, gönder ve `completed`'a gider; demo brief binlerce mesajla gönderilir ve dashboard'un istek/sn'si örneklenir; sonda bütün seed'e gönderin süresi ölçülür (R14a); üçünde de send-check koşar (D24).
- **Revizyon (2026-11-30, M4 kod incelemesi):** Senaryolu testler için mock-provider'a bir ret hatası eklendi (`FaultReject`: 422 `invalid_recipient`). Yalnızca test planıyla seçilir, yüzdelerle hiç üretilmez.
- **İlgili:** R2b, R24b, R27, R28e, R29, R30, R42c; D6, D9, D20.
- **Durum:** Kabul (2026-11-30; Faz 4 planının 4. ve 7. kararları; aynı gün M4'te revize edildi).

## D22 — İçerik ve doğruluk kontrolleri

- **Bağlam:** SMS 160, konu 80, gövde 5.000 karakteri aşmamalı (R8, R9). Sınır render edilmiş metne uygulanır (Y4), ama içerik yazılırken alıcı belli değildir. LLM içeriğinde uydurma oran, bağlantı ya da tarih olabilir (R12). Faz 4 M3 planının kararları geçerli: içerik kitle ister (1), ton brief'le gider (2), geçersiz içerik `CONTENT_INVALID` (3), yazıyla sayı tanınmaz (4), önizlemede gerçek abonelik bağlantısı (5).
- **Karar ve alternatifler:**

| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| En kötü durum | Şablonun düz kod noktaları ve her değişken için kitlenin kanal bazında erişilebilir kişileri içindeki en uzun değer ya da daha uzunsa geri dönüş metni; SMS'e altbilgi ve satır sonu eklenir. Gövde yazıldığı hâliyle de sınıra sığmalı. Arayüzün sayacı aynı ölçümü yapar (`FieldLength` ve `fieldLength`, ortak test vektörleri) | Yer tutucuyu sabit bir uzunlukla saymak | Seed'deki 40 kod noktalı ad gerçekten kitlede; sınır gerçek alıcıya göre tutar (R10e) |
| Kitle şartı | İçerik üretimi ve elle kayıt kitle ister (409 `SEGMENT_REQUIRED`) | Bütün kullanıcıların en uzun değerleri | En kötü durum kitleye bağlı; kitle değişirse onay (M4) yeniden ölçer |
| Değişkenler | Beyaz liste `first_name`, `last_name`, `city`; `{{ ad }}` kanonik `{{ad}}` olur; liste dışı `UNKNOWN_VARIABLE`, eşleşmeyen süslü parantez `BROKEN_VARIABLE` | Serbest değişken | Y15 |
| Render | Tek geçiş; boş ya da süslü parantez içeren değer geri dönüş metnini alır, böylece değer yanındaki parantezle de `{{` oluşturamaz | Değeri aynen yazmak | R10c ve R10g birlikte: değer yorumlanmaz ve mesajda `{{` görünmez |
| Normalleştirme | NFC, kenar boşlukları (`textx.TrimSpace`), konu tek satır. Boşluk kuralı render sonrası da: yalnızca soyadından oluşan metin boş sayılır, çünkü soyadının geri dönüş metni boş | — | Sayım ve kırpma iki tarafta aynı; soyadı olmayan alıcıya boş metin gitmez (R9a, R9b) |
| Uyarıların tespiti | Metin NFKC'ye çevrilir; rune rune hizalı, Türkçe katlanmış bir kopyada aranır, değer özgün metinden gösterilir. Sıra: bağlantı, tutar, yüzde, kupon, tarih, son gün, abonelik ifadesi; her çıkarıcı bulduğunu maskeler ("%12.5" tarih, "99.90 TL" yüzde sayılmaz) | Tek bir düzenli ifade | Biçimler birbirine karışmaz; her biçim fikstürle sınanır |
| Eşdeğerlik | Yüzde ve tutar sayıya (binlik nokta düşer, ondalık virgül nokta olur), tarih (gün, ay)'a, son gün ifadeleri kanonik Türkçe ifadeye, bağlantılar şemasız ana makine ve yola çevrilip karşılaştırılır. `%30`, `% 30`, `30%`, `30 %`, `yüzde 30` aynı değer (kullanıcı isteği) | Metin eşitliği | Brief'te "%30", içerikte "yüzde 30" uyarı vermez; "%50" verir |
| Teklif | Brief'teki her yüzde ve tutar açık her kanalın metninde aranır; yoksa `OFFER_MISSING` | Yalnızca fazlasını aramak | R12d |
| Güncellik | Uyarılar her okumada güncel brief ve bağlantıyla yeniden hesaplanır; sürüm satırı yazıldığı anınkileri denetim için saklar | Yalnızca saklananı göstermek | Brief değişince ekran bayat uyarı göstermez; onay da güncelini kabul eder |
| Kimlik | `kod:alan:tür:değer` (`OFFER_MISSING`'de alan yerine kanal; uzun değer özetle kısalır, revizyona bakın) | Sıra numarası | Onay uyarıyı kimliğiyle kabul eder; yeniden hesaplamada değişmez |

- **Bedel:** Yanlış alarm ve kaçırma riskleri:
  - Yazıyla sayı ("yüzde otuz") ve çıplak sayılar ("2 al 1 öde") denetlenmez.
  - "18.12" gibi bir ondalık tarih sanılabilir; tamamı büyük harfli bir model adı ("IPHONE15") kupon sanılabilir.
  - Brief'teki kitle penceresi ("son 30 gün") içerikte tekrarlanırsa son gün ifadesi olarak susar.
- **Revizyon (2026-11-30, M4 kod incelemesi):** Uyarı kimliğinin değer kısmı en fazla 64 kod noktasıdır (`kod:alan:tür:değer`). Daha uzun bir değer (izleme parametreli bir bağlantı gibi) ilk 47 kod noktası, `~` ve tamamının SHA-256 özetinin 16 hanesiyle yazılır. Kimlik kararlı ve değere özgü kalır; uyarıda bağlantının tamamı gösterilir. Önceden 200 karakteri aşan kimlik onay isteğinin şemasına takılıyor, kampanya onaylanamıyordu.
- **İlgili:** R7–R12, R13g, Y4, Y14–Y16, Y25; D5, D15, D23.
- **Durum:** Kabul (2026-11-30; Faz 4 M3 planı; aynı gün M4'te revize edildi).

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

- **Bağlam:** Kullanıcı isteği: hız sınırı arayüzde görünsün; gönderim bitince dashboard'daki "gönderildi" sayısı mock sağlayıcının kabul ettikleriyle aynı olsun; sağlayıcının kendi "çok hızlı" 429'u hiç gelmesin ve bilerek ürettiği rastgele 429'lar bu sayıya karışmasın. Örnek brief yaklaşık 400 mesajla birkaç saniyede bittiği için hız sınırı onunla görünmez.
- **Karar ve alternatifler:**

| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| Deneme kaydı | `send_attempts` (00005): mesaj, deneme no, kampanya, kanal, başlangıç (DB saati), süre, HTTP durumu, sonuç, sağlayıcı kodu. Sonuç yazımıyla aynı ifadede, yalnızca token'lı yazım bir satır değiştirirse eklenir | Mesaja `last_attempt_at` sütunu | Bir mesajın birkaç denemesi aynı pencereye düşebilir; sütun onları tek sayar. Kayıt ayrıca R17d'yi ve sağlayıcı günlüğüyle "istek = deneme" karşılaştırmasını verir |
| Dashboard'daki hız | Kanal başına iki sayı: istek/sn (tekrarlar dahil, sınırın saydığı; ≈ 90) ve gönderildi/sn (kabuller; %9 hata enjeksiyonuyla ≈ 82) | Yalnızca gönderildi/sn | Sınır istekleri sayar; yalnızca kabuller gösterilseydi 90 hiç görünmezdi |
| Demo brief | "Türkçe konuşan ve son 6 ayda alışveriş yapan kullanıcılara SMS ve e-posta ile %10 indirim duyurusu gönder." 2.405 kişi; SMS 1.607 ve e-posta 1.788 mesaj; uyarı yok. Hız sınırında yaklaşık 22 sn, son tekrarlarla birlikte yaklaşık 35 sn | "Türkçe konuşan kullanıcılara …": yaklaşık 6.300 mesaj, hız sınırında yaklaşık 37 sn, geniş kitle uyarısı | Uyarısız akış ve kısa koşu; 22 sn hız sınırını görmeye yeter |
| İki kontrol | Tek dosya `testkit/send_check.sql`: `make send-check` (dashboard sayısı `/stats`'tan, sağlayıcının sayıları psql'den), api-smoke v4 ve R44 aynı sorguyu koşar. Sağlayıcının kendi 429'u `request_log`'da `rate_limited`, enjekte 429 `fault_429` | Sonucu dashboard'da göstermek | api mock şemasını okuyamaz (D16); denetim aracı ürün arayüzüne karışmaz |
| Uç kontrolü | En yoğun 1 sn, sağlayıcının varış kayıtlarından, bütün kampanyalar birlikte (sınır globaldir) | Worker'ın kendi sayımı | Sınırın ölçüldüğü yer sağlayıcının gördüğüdür |

- **Bedel:** api-smoke ve CI üç gönderimle (örnek brief, demo brief ve 7.035 mesajlık bütün seed) yaklaşık 2 dk uzar (verify'da api-smoke yaklaşık 145 sn). Gerçek zamanlı hız ölçümü testlerde değil (R15a–c Faz 5); api-smoke'ta dashboard'un istek/sn'si ve sağlayıcının en yoğun 1 sn'siyle görülür. Durum sorgusu slot almaz (D4).
- **Revizyon (2026-11-30, CI ve kullanıcı kararları):** Bütün seed'e (5.000 kişi, 7.035 mesaj) gönder, mesaj satırlarını isteğin içinde yazıyordu. Süre kitleyle doğrusal büyüyordu: yerel üretim derlemesinde 343–368 ms, CI'da `-race` altında 851 ms, CI'ın üretim derlemesinde 1.148 ms. Kullanıcı kararıyla asenkron genişletme seçildi (D1, D8): gönder durumu değiştirir ve kitleyi kimlik ve adres listesi olarak dondurur, mesajları worker bu listeden ekler. Gönderin işi artık kanal başına bir sorgu ve tek satırlık bir yazım; R14a'nın 500 ms'si hem `make test`'te hem api-smoke'ta (üretim derlemesi, nginx üzerinden) ölçülür. Dashboard, mesajlar oluşana kadar sayaçlar yerine "Mesajlar kuyruğa alınıyor…" der (`expanding`). Alternatif (seçilmedi): ölçümü yalnızca üretim derlemesine taşıyıp CI'da raporlamak; R14a yavaş makinede sağlanmazdı.
- **Revizyon (2026-11-30, Faz 4 kapanışı):** send-check, sağlayıcının istek sayısını yalnızca ona ulaşan denemelerle karşılaştırır: HTTP yanıtı alan ya da yazılıp yanıtsız kalan denemeler. Reddedilen bağlantı da bir denemedir (D4) ama sağlayıcı onu hiç görmez; eşitlik önceden sağlayıcı kapalıyken doğru bir gönderimi FAIL sayardı (`TestSendCheckCountsOnlyAttemptsThatReachedTheProvider`). Demo brief'in sayıları (2.405 kişi, SMS 1.607, e-posta 1.788) artık testle sabit (`TestDemoBriefAudience`).
- **Revizyon (2026-12-01, Faz 5, kullanıcı kararı): zaman damgaları kesin anlardan.** CI'da tüm seed'e gönderimde send-check sağlayıcının kaydında bir saniyede 105 (SMS) ve 101 (e-posta) istek gördü. Sağlayıcının bellekteki kendi sınırlayıcısı ise (gerçek varış anıyla çalışır) hiçbir isteği reddetmedi. Önce ölçüldü, sonra karar verildi.
  - **Ölçüm:** Geçici debug loglarıyla bizim gönderim anımız ve sağlayıcıya varış anı Go'da kesin olarak alındı ve aynı koşudaki veritabanı damgalarıyla karşılaştırıldı (iki worker, iki kampanya, varsayılan hatalar, kanal başına en yoğun 1 sn):

| Ölçüm | SMS | E-posta |
|---|---|---|
| Gerçek gönderim anı (geçici log) | 93 | 94 |
| Gerçek varış anı (geçici log) | 93 | 94 |
| Eski damga: `send_attempts.started_at` | 93 | 94 |
| Eski damga: `request_log.received_at` | 98 | 94 |

  - **Neden:** Bizim gönderimimiz ve gerçek varış sınırın altındaydı; 100'ü yalnızca kaydın damgası aşıyordu. Eski damga "ifadenin başladığı an eksi Go'da önceden ölçülen süre" idi. İfade bir veritabanı bağlantısı beklediyse bu bekleme varış anına ekleniyor, yük altında damgalar kayıyordu. Yavaş CI'da kayma 100'ü geçirdi. Aynı yöntem `started_at`'te de vardı.
  - **Karar:** Damgalar kesin anlardan yazılır. `received_at`, isteğin mock'a vardığı Go anıdır. `started_at` (ve `first_attempt_at`), isteğin başlıklarının yazıldığı Go anıdır (`httptrace.WroteHeaders`; istek hiç çıkmadıysa çağrının başı). İkisine de test saatinin kayması eklenir (D9). Kontrol aynı kalır: herhangi 1 sn'de en fazla 100 istek, sağlayıcının kendi 429'u 0. Testler: `TestArrivalTimeIgnoresTheWaitForTheDatabase` (eski damga 491 ms kayıyordu), `TestAttemptStartIsTheMomentTheRequestLeft` (tek bağlantılı sonuç havuzunda 407 denemenin 185'i 50 ms'den fazla kayıyordu).
  - **Düzeltmeden sonra aynı koşul (iki worker, varsayılan hatalar, 7.006 SMS ve 7.683 e-posta isteği):** gerçek gönderim ve varış 91/91, yeni `started_at` ve `received_at` damgaları 91/91, sağlayıcının kendi 429'u 0.
  - **Alternatif (seçilmedi):** Kesin anlar için yeni sütunlar; eski damgalar karşılaştırma için kalırdı. Yalnızca test için şemayı büyütür.
  - **Gözlem:** Ölçümlerden birinde Mac uykuya geçti (9 dk 45 sn). Uyanınca veritabanı saati ileri atladı, Go'nun monoton saati atlamadı; o an kanal başına 181 istek gitti. Normal çalışmada olmayan bir saat sıçraması; kullanıcı kararıyla düzeltilmedi, faz kaydına gözlem olarak yazılır.
- **Revizyon (2026-12-01, Faz 5):** `make chaos`'un hız adımı, sağlayıcının hata oranlarını adım boyunca dışa aktarır. Önceden worker'ı yeniden başlatan komut, bağımlılığı olan mock-provider'ı varsayılan hatalarla yeniden oluşturuyordu ve "hatalar kapalı" ölçümü hatalarla yapılıyordu; adım artık enjekte edilen hata sayısının 0 olduğunu da doğrular. Sağlayıcı ya da veritabanı kesintisinden sonra send-check `OUTAGE=1` ile koşar: sağlayıcının kendi kaydı kesintide eksik kalabildiği için istek ve deneme farkı nedeniyle yazılır; "gönderildi = kabul" ve çift kontrolleri kesin kalır.
- **Revizyon (2026-12-01, Faz 5, M4 CI koşusu): send-check iki tarafın tepe değerini yazar.** M4'ün CI koşusunda (ce6d5c1) demo gönderiminde sağlayıcı bir saniyede 104 SMS isteği kaydetti ve kendi sınırlayıcısı 5'ini 429'la geri çevirdi (kayıp ve çift 0). Damga düzeltmesinden sonra sağlayıcının kendi 429'u ilk kez görüldü; send-check bizim tarafın tepe değerini yazmadığı için fazlalığın gönderdiğimiz anda mı yoksa yalnızca varışta mı oluştuğu o koşuda ölçülemedi. send-check artık kanal başına iki tepe yazar: `sent_1s` (isteğin worker'dan çıktığı an, `send_attempts.started_at`) ve `peak_1s` (sağlayıcıya varış); ikisi de ≤ 100 olmalı. Reddedilen bağlantı da `sent_1s`'e sayılır, yani değer yukarı doğru yanılır.
- **İlgili:** R15, R16, R17d, R18, R20, R44; D2, D4, D7, D16, D21.
- **Durum:** Kabul (2026-11-30; Faz 4 M4 planının 1–3. kararları; aynı gün M4'te revize edildi).

---

## D25 — Gözlem: metrics ve loglar
```

### Araç çağrısı: Bash

```
{
 "command": "grep -n \"^func Test\\|// R15\\|R15\" backend/internal/dispatch/pacing_test.go | head -20; grep -n -i \"rate\\|R15\" scripts/chaos.sh | head -15"
}
```

#### Araç sonucu

```
121:// R15a, D2: a batch's slots are times on the database clock. When the
127:func TestASlowReservationReplyDoesNotStackBatches(t *testing.T) {
137:// R15a, R15b, R37c, Y10, D2: with two workers the batches alternate in the
141:func TestASlowReservationReplyKeepsTwoWorkersApart(t *testing.T) {
3:# sent twice (R35, R15, R37c; D26). Every step builds its campaigns by hand
8:# Usage: make chaos [STEP="rate kill-worker provider-down db-down all-fail"]
9:#   rate           faults off, two workers, two campaigns at once: no 1 s
148:step_rate() {
149:	echo "== rate: faults off, two workers, two campaigns at once (R15a-c, R37c)"
174:	check "rate (first campaign)" "$a"
175:	check "rate (second campaign)" "$b"
251:steps=${*:-rate kill-worker provider-down db-down all-fail}
254:	rate) step_rate ;;
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rn \"// R15\" backend --include=*_test.go | cut -c1-160 | head"
}
```

#### Araç sonucu

```
(eval):1: no matches found: --include=*_test.go
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rn \"R15[a-d]\" backend/internal | grep _test.go | cut -c1-170 | head"
}
```

#### Araç sonucu

```
backend/internal/mockprovider/provider_test.go:293:// R15a: the log records when a request arrived, not when it was answered.
backend/internal/mockprovider/provider_test.go:398:// R15a, D24 (phase 5 decision): the arrival time in the request log is the
backend/internal/dispatch/pacing_test.go:121:// R15a, D2: a batch's slots are times on the database clock. When the
backend/internal/dispatch/pacing_test.go:137:// R15a, R15b, R37c, Y10, D2: with two workers the batches alternate in the
backend/internal/dispatch/classify_test.go:153:// D2, S37, R15d: a batch is never larger than the slots one lease can use:
backend/internal/api/schedule_test.go:232:// D28, R15b, Y10: with several workers the plan starts once.
backend/internal/worker/metrics_test.go:122:// R15a, D24 (phase 5 decision): an attempt's start is the moment its request
backend/internal/worker/worker_test.go:226:// R15a, R15b, Y10: two workers share one limit per channel: neither our
backend/internal/worker/worker_test.go:392:// D28, R15b, Y10: a planned campaign is started by the workers when its
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 906,1000p DECISIONS.md"
}
```

#### Araç sonucu

```
## D25 — Gözlem: metrics ve loglar

- **Bağlam:** R22 ve R32b `/metrics`'i ister. Kullanıcı isteği (Faz 5): metrics'te gönderimin yanında LLM tarafı da görünsün. Y20 Prometheus/Grafana konteyneri dışarıda bırakır. D12 "metrikler yalnızca korunan yazım başarılı olunca artar" der.
- **Karar ve alternatifler:**

| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| Kütüphane | `prometheus/client_golang` (D14); her süreç kendi registry'si, Go çalışma zamanı ve süreç serileri dahil | Elle yazılmış metin formatı | Standart biçim, histogram ve test ayrıştırıcısı hazır |
| Olaylar | Worker: deneme (kanal × sonuç), sağlayıcı yanıt kodu (`none`: yanıt yok), retry, bitiş (kanal × durum × neden), slot kaçırma (D2), kira geri alma (S12–S14), deneme süresi. api: LLM çağrısı (adım × tür × sonuç), süre ve ilk olay histogramları, token, doğrulama hatası, fallback, çalıştırma sonucu (`ok` ya da hata kodu), HTTP isteği (rota × kod). Hepsi yazımı commit olduktan sonra artar | Bütün sayılar scrape anında DB'den | Olay sayacı, olayların sayıldığını kanıtlar (R22c testi); DB'den okumak her scrape'te sorgu çalıştırır |
| Durum | Worker scrape anında tek sorguyla okur: kanal × durum mesaj sayısı, kuyruk derinliği, en eski bekleyen mesajın yaşı; sorgu başarısızsa `scc_queue_scrape_ok 0` | Süreç içi gauge | Yeniden başlatmadan sonra da doğru; iki worker'da aynı değeri verir (toplanırken `max`) |
| Erişim | `GET /metrics` iç ağda, kapının dışında, nginx'te yok; `make metrics` iki servisin `scc_` satırlarını `probe` ile basar | nginx'te `/metrics` | Gözlem ucu ürün kapısından geçmez (D16) |
| Loglar (R38b) | api'de istek sırasında yazılan her satırda `request_id` (nginx'in `X-Request-ID`'si ya da yenisi). Worker satırları kanal ve ilgili `campaign_id`/`message_id` taşır; worker'da istek olmadığı için `request_id` yoktur | Worker'da yapay bir istek kimliği | Kimlik bir isteği izlemek içindir; worker'daki iş kampanya ve mesajla izlenir |
| `first_event_ms` (R32a) | Akışlı çağrının ilk baytına kadarki süre yazılır; akışsız çağrıda NULL | — | Sütun vardı ama hiç yazılmıyordu (Faz 5 keşfi) |

- **Bedel:** Süreç sayaçları yeniden başlatmada sıfırlanır (Prometheus bunu `rate()` ile karşılar); süreç ölünce sayaçları görünmez, durum gauge'ları kalan worker'dan okunur.
- **Doğrulama:** `TestWorkerMetricsMatchTheDatabase`, `TestLLMMetricsMatchTheCallRecords`, `TestFailedRunsAreCountedByCode`, `TestEveryRequestLogLineCarriesTheRequestID`, `TestTheAPIKeyNeverLeaves`. Web derlemesi çıktıda key deseni bulursa başarısız olur (R28d).
- **İlgili:** R22, R28d, R32, R38; D12, D14, D16, Y20.
- **Revizyon (2026-12-01, Faz 5, R32d, planın 1. kararı):** Kampanya sayfasında "AI kayıtları" bölümü. `GET /api/campaigns/{id}/llm-calls` kampanyanın kayıtlı model çağrılarını verir: adım, deneme, tür, sonuç, model (yedek modelle yanıtlandıysa ikisi), süre, ilk veri, token'lar, doğrulama hataları ve ham çıktı. Bölüm açılınca yüklenir. Doğrulama hataları Türkçe alan metinleriyle, ham çıktı yalnızca metin olarak gösterilir (R30b). Alternatif (seçilmedi): yalnızca "N denemede üretildi" satırı; onarımda neyin düzeltildiği görünmezdi. Testler: `TestTheCampaignListsItsLLMCalls`, `llm-calls.spec`.
- **Durum:** Kabul (2026-12-01; Faz 5 planının 5. kararı).

---

## D26 — Dayanıklılık testleri: çökme ve kesinti

- **Bağlam:** R35, R45, R14c, R16c, R17f–g. Faz 4'te testlerdeki her "çökme" ya SQL'le kuruluyordu ya da düzgün kapanıştı; hiçbir test bir süreci öldürmüyor ya da bağlantı kesmiyordu. architecture §10 "test adları S kimliğini taşır" diyordu, ama hiçbiri taşımıyordu.
- **Karar ve alternatifler:**

| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| Kesinti | testkit'te kesilebilir TCP proxy: `Cut` dinleyiciyi ve açık bağlantıları kapatır (yeni bağlantı reddedilir), `Restore` aynı adreste yeniden açar. `FullOptions.Proxied` api'nin veritabanını, her worker'ın veritabanını ve sağlayıcı bağlantısını ayrı proxy'lerden geçirir | Postgres'i ya da mock'u durdurmak | Test veritabanı paylaşılır; proxy kesintiyi tek bir sürece ve tek bir teste sınırlar |
| Çökme | `Worker.Crash`: proxy'ler kalıcı olarak kapanır, ardından bağlam iptal edilir; kiralar bırakılmaz. O andan sonra worker'ın hiçbir yazımı ya da isteği yerine ulaşmaz (kill -9'un sınırlardaki etkisi). Yeni worker `StartWorker` ile başlar; api `RestartAPI` ile yeniden başlar | Worker'ı alt süreç olarak çalıştırıp öldürmek | Alt süreç test veritabanına ve süreç içi mock'a bağlanamaz; gerçek kill -9 `make chaos`'ta (compose) gösterilir |
| Süreler | Kira 4 sn, sağlayıcı zaman aşımı 1 sn, backoff tabanı 100 ms; oranlar compose'unkiyle aynı. Saat kararları DB saatinde, testler saati ileri alabilir | Gerçek 30 sn'lik kira | `make test` 5 dk sınırında kalır |
| S kimlikleri | Test fonksiyonunun yorumunun ilk etiketi (`// S13, R16c: …`, aralıklar dahil); `TestEveryScenarioHasATest` §10'daki her kimliği arar | Test adında S kimliği | Ad senaryoyu sözle anlatır (R45); etiket kimliği taşır |
| DB kesintisinde API | Kurulamayan ya da sorgu sırasında kopan bağlantı 503 `UNAVAILABLE` olur; önceden kopan bağlantı 500 dönüyordu | — | R35e |

- **Kanıt:** `TestWorkerDiesBeforeTheRequest` (S12, S22), `TestWorkerDiesBeforeTheResponse` (S13), `TestWorkerDiesBeforeWritingTheResult` (S14, R38b), `TestCrashAndRestartInTheMiddleOfALargeSend` (R35c, 3.000'i aşkın mesaj), `TestProviderOutageIsRetried` (R35d, R17f, S26), `TestWorkerSurvivesADatabaseOutage` ve `TestDatabaseOutageIsUnavailableNotInternal` (R35e, S31), `TestABackingOffMessageDoesNotBlockTheOthers` (R17g), `TestProviderSilentLongerThanTheLease` (S18), `TestDecisionsFollowTheDatabaseClock` (S34), `TestAPIRestartDuringASend` (S10, S32, S35), `TestConcurrentApprovalsApproveOnce` (S4), `TestSendFromAStaleTabIsRefused` (S5), `TestQueuingTwiceAddsNothing` (S3), `TestRestartedProviderKeepsItsKeys` (S29).
- **Bedel:** Süreç içi çökme gerçek bir süreç ölümü değildir; ölen worker'ın goroutine'leri kira bitene kadar kapalı proxy'ye yazmayı dener ve başaramaz. `make test` yaklaşık 30 sn uzar.
- **İlgili:** R14c, R16c, R17f, R17g, R35, R45; D1, D3, D4, D9, D25.
- **Revizyon (2026-12-01, Faz 5, M4, CI bulgusu): provider-down adımında enjekte hatalar kapalı.**
  - **Bulgu:** CI'da (e1df6e0) adım bir kez kırmızı oldu: bir SMS mesajı `failed` oldu, kampanya `completed_with_failures` bitti; kayıp ve çift 0.
  - **Ölçüm (yerel, aynı adım):** Worker kesintiyi 34,06 sn gördü. SMS'te 2.079 mesaj bir, 490 mesaj iki denemesini kesintiye harcadı; e-postada 2.760 ve 149. Üç ve daha fazla deneme kaybeden mesaj yok. Sağlayıcıya ulaşan isteklerin %7,4–8,7'si varsayılan enjekte hataydı (503 ve 429).
  - **Neden:** İki denemesi kesintiye giden bir mesaj, kalan dört denemesinde art arda dört enjekte hata alırsa 6. denemede tükenir. Ölçülen sayılarla bu, koşu başına yaklaşık 0,04 mesaj eder (koşuların yaklaşık %4'ü kırmızı). Davranış D4'ün kendisi; kesintiden gelen bir hata değil.
  - **Karar (kullanıcı):** Adım, rate adımı gibi enjekte hataları kapatır; tek arıza kesintidir ve "completed" kontrolü kesin kalır. Backoff ±%20 sapmayla 2, 4, 8, 16 ve 32 sn olduğu için 6. deneme ilkinden en az 49,6 sn sonra gelir; 30 sn'lik kesinti tek başına bir mesajı tüketemez. Adım, kesintiye giden en fazla deneme sayısını da yazar. Denemelerin tükenmesini all-fail adımı sınar.
  - **Alternatif (seçilmedi):** Hatalar açık kalır; `completed_with_failures` yalnızca her başarısız mesaj 6 denemede tükendiyse ve denemelerinden en az biri enjekte hataysa kabul edilir. Daha gerçekçi, ama kontrol karmaşıklaşır ve "tamamlanır" iddiası zayıflar.
- **Durum:** Kabul (2026-12-01; Faz 5 planının 6. ve 9. kararları; aynı gün M4'te revize edildi).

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
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -n \"FOR UPDATE\\|send_at <=\\|LIMIT\" campaign/schedule.go | head; grep -n \"FOR UPDATE\" campaign/expand.go campaign/finalize.go | head"
}
```

#### Araç sonucu

```
48:		  AND (gen_lease_until IS NULL OR gen_lease_until <= clock.app_now()) FOR UPDATE`,
124:		WHERE status = $1 AND send_at <= clock.app_now() AND id <> ALL($2::uuid[]) ORDER BY send_at LIMIT 20`,
168:		WHERE id = $1 AND status = ANY($2::text[]) AND send_at <= clock.app_now() FOR UPDATE SKIP LOCKED`,
campaign/expand.go:80:		ORDER BY send_started_at, id LIMIT 1 FOR UPDATE SKIP LOCKED`, string(Sending), skip).
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 1000,1125p DECISIONS.md"
}
```

#### Araç sonucu

```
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
```

### Araç çağrısı: Bash

```
{
 "command": "grep -n \"R53\" docs/requirements.md | head -5"
}
```

#### Araç sonucu

```
119:| R53 | F | A/B varyantları | Kanal başına 2 varyant üretilir, her biri ayrı doğrulanır; kitle deterministik bölünür (aynı alıcı hep aynı varyant, iki kanalda da; bölme kişiye göre md5 ile, yaklaşık yarı yarıya, kolların payı dashboard'da görünür. 2026-12-01'de kullanıcı kararıyla D30'a göre revize edildi; önceki ölçüt "varyant büyüklükleri farkı ≤ %2" idi); dashboard varyant bazında gösterir | C §Bonus | | Bonus | tamam |
196:  2. R54 Dil bazlı içerik: LLM ağırlıklı (%25); varyant altyapısı R53'ü de ucuzlatır; mock ile uçtan uca gösterilebilir.
199:  5. R53 A/B: etkileşim verisi olmadan kazanan seçilemez; yarım kalma riski yüksek.
508:  - Kullanıcının diline göre içerik (R54) ve her dilde A/B (R53): metin setleri (D30). Ayrı dalda (`dev/faz-5-bonus`) yapıldı, kullanıcı kararıyla `dev/faz-5`'e birleştirildi.
526:| Metin setleri, dil ve A/B; md5 bölmesi kalır, R53'ün "≤ %2" ölçütü D30'a göre revize | D30, R53 |
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && ls llm/prompts; grep -rn \"variantFor\\|abBucket\\|func DigestSet\\|Lang \" campaign/*.go content/*.go | grep -v _test | grep \"func\\|Lang \" | head"
}
```

#### Araç sonucu

```
content.v1.txt
content.v2.txt
segment.v1.txt
campaign/content.go:402:func variantFor(c Campaign, cv *ContentVersion, language string, userID int64) string {
campaign/content.go:420:func abBucket(campaignID string, userID int64) int {
content/message.go:32:// MessageLang is Message for a recipient of a language (R54): its fallbacks
content/content.go:59:	// Lang picks the fallbacks the worst case measures (R54); empty is
content/content.go:61:	Lang string
content/content.go:65:	if e.Lang == "" {
content/template.go:74:// WorstCaseLang is WorstCase with the fallbacks of a language (R54).
content/template.go:95:// SMSWorstCaseLang is SMSWorstCase with the fallbacks of a language.
content/template.go:110:// RenderLang is Render with the fallbacks of a language (R54).
campaign/service.go:149:			e.Lang = content.LangOf(k)
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -rn \"DigestSet\" --include=*.go . 2>/dev/null | head -3; grep -rln \"DigestSet\" . | head"
}
```

#### Araç sonucu (hata)

```
PreToolUse:Bash hook error: [command hook 1]: bash-guard: blocked: grep -r on . also reads .env; name the directories or add --include or --exclude=.env.

```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -rn \"DigestSet\" content campaign | head -3"
}
```

#### Araç sonucu

```
content/sets.go:175:// DigestSet is the digest approval locks (R13b): a single set digests as
content/sets.go:178:func DigestSet(s Set) string {
content/sets_test.go:90:func TestDigestSet(t *testing.T) {
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 1125,1154p DECISIONS.md | cut -c1-300"
}
```

#### Araç sonucu

```
## Bağımsız tasarım incelemesi (2026-11-29)

- **Nasıl yapıldı:** Bu sohbeti görmeyen bir ajan yalnızca `docs/requirements.md`, `DECISIONS.md` ve `docs/architecture.md`'yi okudu. Görevi, tasarımın karşılamadığı gereksinimleri ve en zayıf noktasını bulmaktı.
- **İzolasyon kontrolü:** Ajanın kayıtlarında yalnızca bu üç dosyaya `Read` var; başka dosya, kabuk komutu ya da web erişimi yok.
- **Sonuç:** 15 bulgunun hepsi geçerli bulundu ve düzeltildi. En ciddisi (B1), bir önceki revizyonda (K4) eklenen bir hataydı. Ajanın "uygulamaya bırakılabilir" dediği noktalar (R1, R3c, R19, R22, R23, R46–R51, bonuslar) kod fazına kaldı.

| ID | Bulgu | Ciddiyet | Düzeltme | Nerede |
|---|---|---|---|---|
| B1 | Bağlantı reddi ve DNS hatası deneme sayılmıyordu, her retry ise kiralama sayacını artırıyordu. Sağlayıcı 30 sn kapalıyken backoff 2 sn'de kalıyor, mesajlar yaklaşık 20 sn'de `failed` oluyordu (R35d, R17f). Temiz bırakmalar da sayaca ekleniyordu (S38). | Yüksek (en zayıf nok
| B2 | Zaman kararları SQL'deydi; Go'daki sahte saat Postgres'in saatini ilerletemezdi. Kira, backoff ve kesinti testleri gerçek zamanda koşar, R43e–f risk altında kalırdı. | Orta-yüksek | Tek zaman kaynağı `app_now()` (`now()` + test ofseti); testler zamanı ileri sarar | D9; D1–D4; mi
| B3 | Yorumlanamayan brief için çıktı yoktu. Boş olmama kuralı ve onarım döngüsü modeli koşul uydurmaya itiyordu; mock "yorumlayamadım" diyemiyordu (R2d, R29e). | Orta-yüksek | `segment.v1`'e `status` ve `reason`; `uninterpretable` nihai sonuçtur, onarılmaz | D5, D6; mimari §3 |
| B4 | Slotlar ayırtıldıktan sonra mesaj başına DB işi yapılıyordu; havuz boyutu tanımsızdı. "En fazla 96" sınırı sıfır gecikme dalgalanması varsayıyordu (R15a, R15c). | Orta | İzin ve render slottan önce ve toplu; slot ile HTTP arasında DB işi yok. Hız 90/sn; sınırın form�
| B5 | Onay; kanal setini, brief'i ve güncel kitleye karşı render'ı kilitlemiyordu. S5'te ABA vardı: B düzenleyip yeniden onaylarsa A'nın eski "Gönder"i geçiyordu. S6 isteğe bağlı sürüm CAS'ına dayanıyordu (R4c, R4f, Y6). | Orta | Her değişiklik `campaigns.version`'ı artırır; on
| B6 | Süresi dolan rezervasyonun geç kabulü mock'ta korunmuyordu. Takılan ilk istek, retry anahtarı yeniden ayırttıktan sonra kabul yazabilir ve iki kabul oluşurdu (S30, R16c). | Orta | Kabul yazımı rezervasyon token'ıyla korunur; geç kabul atılır ve 409 döner | D3; mimari §2, §4, 
| B7 | Abonelikten çıkma token'ı rastgeleydi. Yeniden oluşturulan satır farklı bayt üretiyor, mock 422 dönüyor ve bu bizim hatamız alıcının reddiyle (`failed(rejected)`) karışıyordu (S39). | Düşük-orta | Token = HMAC(gizli anahtar, mesaj kimliği); aynı anahtara farklı içerik `
| B8 | Y4'teki render geri dönüş adımı (önce değişkenin geri dönüş metni) §6'da yoktu. Kitlenin en uzun değerleriyle render kontrolü onay koşullarında yazmıyordu. | Orta | Geri dönüş sırası §6'da; render kontrolü onay koşulunda | D8; mimari §3, §6 |
| B9 | Gönderimde kitle oluşturma 0 satır üretirse istek reddedilmiyor, kampanya mesajsız `completed` oluyordu (R4e). | Düşük | Transaction geri alınır ve 409 döner | D13; mimari §3 |
| B10 | Segment değerlerini düzenleme akışı (uç, `If-Match`) yoktu; brief sürümlenmiyor ve onaya bağlı değildi (R5b, R5c). | Düşük | `PUT /api/campaigns/{id}/segment` (`If-Match`); brief değişikliği kampanya sürümünü artırır | D8, D13; mimari §3 |
| B11 | `Idempotency-Key` D10'da tüm veri değiştiren isteklerde, D13'te yalnızca üç istekte zorunluydu. Belirsiz sonucun son durumu D4, S28 ve K2'de üç farklı biçimde yazılmıştı. | Düşük | Tek tanım (D10 ve D13); tek belirsiz sonuç kuralı (D4) | D4, D10, D12, D13; mimari §10 (S2
| B12 | §5 mesaj diyagramında temiz bırakma (SIGTERM, S37) ve zehirli mesaj geçişleri yoktu (R34a). | Düşük | Geçişler diyagrama ve D8'e eklendi | D8; mimari §5 |
| B13 | S13, S14, S16, S18, S23 ve S31'de çift gönderimi yalnızca sağlayıcının idempotency'si önlüyordu. Bu sağlayıcı bizim yazdığımız ve sistemle aynı Postgres'i paylaşan mock; satırlar bunu söylemiyordu (K8). | Düşük | Satırlara "yalnızca idempotent sağlayıcıyla" notu; 
| B14 | Adım başına toplam LLM çağrısı için üst sınır yoktu; en kötü durumda 9 çağrı yapılabiliyordu (R26b). | Düşük | Adım başına en fazla 5 çağrı; retry ve onarım aynı bütçeden | D6, D15; mimari §3, §6 |
| B15 | CTA bağlantısı için alan yoktu; R12b'deki URL uyarısına ve SMS bütçesine etkisi tanımsızdı (Y16). | Düşük | `campaigns.cta_url`: isteğe bağlı, yalnızca `https`, yalnızca e-postada; R12b uyarısı üretmez | D15; mimari §4 |

**Düzeltme sırasında netleşenler:**

- **Çökme sayacı:** İlk düşünülen "gönderim başladı" işareti yerine kira dolumu sayılır. İşaret ya slot ile HTTP arasına DB işi sokuyor ya da render sırasında çöken mesajı kaçırıyordu (gerekçe D1).
- **Zaman kaynağı:** `app_now()`, `clock_timestamp()` yerine `now()` üzerine kurulur. `VOLATILE` bir fonksiyon indeks koşulunda kullanılamaz (D9).
- **Hız payı:** 90/sn'de "en fazla 91" yalnızca gecikme dalgalanması yokken geçerlidir; 100 ms dalgalanmada sınır tam 100'dür (D2).
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && sed -n 1,80p dispatch/ratelimit.go"
}
```

#### Araç sonucu

```
package dispatch

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
)

// Slots are n consecutive sending slots of a channel (D2): slot k starts at
// Start + k·Interval on the database clock (clock.app_now). At is the
// database clock as the statement read it, Sent and Received the moments
// (on this process's clock) the request left and its reply arrived: the
// dispatcher maps the slots to its own clock with them (dbClock).
type Slots struct {
	Start    time.Time // slot 0, database clock
	At       time.Time // the database clock when the statement ran
	Sent     time.Time // the request left (local, monotonic)
	Received time.Time // its reply arrived (local, monotonic)
	Interval time.Duration
	N        int
}

// Interval is the slot spacing of a rate, rounded up to the microsecond so
// the rate never exceeds the limit (90/s: 11112 µs).
func Interval(rate float64) time.Duration {
	if rate <= 0 {
		return time.Second
	}
	return time.Duration(math.Ceil(1e6/rate)) * time.Microsecond
}

// Reserve takes n slots of a channel's GCRA row in one statement (D2): the
// theoretical arrival time moves on by n intervals from where it was, or
// from lead after now if that is later, so that the first slot of an idle
// channel is not already past when the reply arrives. All workers share the
// row, so the limit holds for every campaign and worker together (Y10).
func Reserve(ctx context.Context, db DB, channel string, n int, interval, lead time.Duration) (Slots, error) {
	var start, at time.Time
	sent := time.Now()
	err := db.QueryRow(ctx, `UPDATE rate_limits
		SET tat = greatest(tat, clock.app_now() + $4::bigint * interval '1 microsecond')
		          + ($2::bigint * $3::bigint) * interval '1 microsecond'
		WHERE channel = $1
		RETURNING tat - ($2::bigint * $3::bigint) * interval '1 microsecond',
		          clock.app_now() + (clock_timestamp() - now())`,
		channel, n, interval.Microseconds(), lead.Microseconds()).Scan(&start, &at)
	received := time.Now()
	if errors.Is(err, pgx.ErrNoRows) {
		return Slots{}, errors.New("dispatch: no rate limit row for channel " + channel)
	}
	if err != nil {
		return Slots{}, fmt.Errorf("reserve slots: %w", err)
	}
	return Slots{Start: start, At: at, Sent: sent, Received: received, Interval: interval, N: n}, nil
}

// ReserveFunc is the signature of Reserve; Config.Reserve can replace it in
// a test (a reply that comes back late).
type ReserveFunc func(ctx context.Context, db DB, channel string, n int, interval, lead time.Duration) (Slots, error)

// slotLead is how far ahead of now the first slot of an idle channel lies:
// longer than a usual reservation round trip.
const slotLead = 25 * time.Millisecond

func seconds(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -rn \"MaxTokens\\|max_tokens\\|16000\\|16_000\" llm/*.go campaign/*.go | grep -v _test | head"
}
```

#### Araç sonucu

```
llm/client.go:66:	MaxTokens int64
llm/client.go:86:		MaxTokens: c.MaxTokens,
llm/stream.go:162:		Model: r.cfg.Model, Effort: r.cfg.Effort, MaxTokens: step.MaxTokens, System: step.System,
llm/stream.go:261:	case anthropic.BetaStopReasonMaxTokens:
llm/stream.go:263:		a.Outcome = OutcomeMaxTokens
llm/stream.go:264:		a.Issues = []jsonx.Issue{{Code: CodeTruncated, Params: map[string]any{"max_tokens": step.MaxTokens}}}
llm/runner.go:26:	OutcomeMaxTokens       = "max_tokens"
llm/runner.go:40:// CodeTruncated is the field code of an output cut at max_tokens; a partial
llm/runner.go:100:	MaxTokens     int64
llm/runner.go:308:		case OutcomeInvalid, OutcomeMaxTokens:
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -rn \"MaxTokens:\" campaign llm api | grep -v _test | head"
}
```

#### Araç sonucu

```
campaign/generate.go:207:		MaxTokens:     SegmentMaxTokens,
campaign/content.go:487:		MaxTokens:     ContentMaxTokens,
llm/runner.go:308:		case OutcomeInvalid, OutcomeMaxTokens:
llm/runner.go:369:		Model: r.cfg.Model, Effort: r.cfg.Effort, MaxTokens: step.MaxTokens, System: step.System,
llm/stream.go:162:		Model: r.cfg.Model, Effort: r.cfg.Effort, MaxTokens: step.MaxTokens, System: step.System,
llm/stream.go:261:	case anthropic.BetaStopReasonMaxTokens:
llm/client.go:86:		MaxTokens: c.MaxTokens,
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -rn \"SegmentMaxTokens *=\\|ContentMaxTokens *=\\|SegmentMaxTokens\\b.*=\\|ContentMaxTokens.*=\" campaign | head"
}
```

#### Araç sonucu

```
campaign/generate.go:172:const SegmentMaxTokens = 16000
campaign/content.go:34:const ContentMaxTokens = 64000
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -rn \"120 \\* time\\|120\\*time\\|GenLease\\|genLease\" campaign api | grep -v _test | head -5; grep -rn \"64 << 10\\|65536\\|MaxBody\\|maxBody\" api jsonx httpx | grep -v _test | head -5; grep -n \"retry: \\|ping\" api/campaigns.go | head"
}
```

#### Araç sonucu

```
campaign/repo.go:37:	GenLeaseUntil    *time.Time     `json:"-"`
campaign/repo.go:89:		&c.ApprovalNote, &accepted, &c.GenLeaseUntil, &c.SendStartedAt, &c.CompletedAt,
api/respond.go:83:			return nil, apperr.New(apperr.BodyTooLarge, "request body too large").With("max_bytes", maxBody)
api/respond.go:87:	if is := jsonx.CheckRaw(b, maxBody); is != nil {
api/gate.go:19:// maxBody bounds every request body (R36b).
api/gate.go:20:const maxBody = 64 << 10
api/gate.go:89:			r.Body = http.MaxBytesReader(rec, r.Body, maxBody)
417:	_, _ = io.WriteString(w, "retry: 1000\n\n")
422:	ping := time.NewTicker(heartbeat)
423:	defer ping.Stop()
432:		case <-ping.C:
433:			if _, err := io.WriteString(w, ": ping\n\n"); err != nil {
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -rn \"Lease\\b.*=\\|LeaseFor\\|leaseDuration\\|gen_lease_until = \" campaign/*.go | grep -v _test | head"
}
```

#### Araç sonucu

```
campaign/repo.go:170:		set += "gen_lease_token = NULL, gen_lease_until = NULL, "
campaign/repo.go:214:		SET gen_lease_token = $3, gen_lease_until = clock.app_now() + make_interval(secs => $4)
campaign/repo.go:234:	err := q.QueryRow(ctx, `UPDATE campaigns SET gen_lease_token = NULL, gen_lease_until = NULL
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && sed -n 200,222p campaign/repo.go; grep -rn \"AcquireLease\\|acquireLease\" campaign/*.go | grep -v _test | head -4; grep -rn \"GenerationLease\\|LeaseTTL\" campaign llm | grep -v _test | head"
}
```

#### Araç sonucu

```
type lease struct {
	brief            string
	channels         []string
	cta              *string
	segmentVersionID *string
	languages        []string
	ab               bool
}

// acquireLease takes the generation lease (R33d) at the version the client
// saw, if the status allows editing and no live lease exists.
func acquireLease(ctx context.Context, q Query, id string, version int, token string) (lease, error) {
	var l lease
	err := q.QueryRow(ctx, `UPDATE campaigns
		SET gen_lease_token = $3, gen_lease_until = clock.app_now() + make_interval(secs => $4)
		WHERE id = $1 AND version = $2 AND status = ANY($5::text[])
		  AND (gen_lease_until IS NULL OR gen_lease_until <= clock.app_now())
		RETURNING brief, channels, cta_url, segment_version_id::text, content_languages, ab_test`, id, version, token, LeaseDuration, fromStates(Edit)).
		Scan(&l.brief, &l.channels, &l.cta, &l.segmentVersionID, &l.languages, &l.ab)
	if errors.Is(err, pgx.ErrNoRows) {
		if err := diagnose(ctx, q, id, version, Edit); err != nil {
			return lease{}, err
		}
campaign/content.go:140:	l, err := acquireLease(ctx, s.db, id, version, token)
campaign/generate.go:59:	l, err := acquireLease(ctx, s.db, id, version, token)
campaign/repo.go:209:// acquireLease takes the generation lease (R33d) at the version the client
campaign/repo.go:211:func acquireLease(ctx context.Context, q Query, id string, version int, token string) (lease, error) {
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -rn \"LeaseDuration *=\" campaign"
}
```

#### Araç sonucu

```
campaign/generate.go:26:const LeaseDuration = 120
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal/migrations && grep -n \"CREATE INDEX\\|CREATE UNIQUE\\|UNIQUE (\" *.sql"
}
```

#### Araç sonucu

```
00002_seed_tables.sql:26:CREATE INDEX users_city_code_idx ON users (city_code);
00002_seed_tables.sql:34:CREATE INDEX user_events_user_type_time_idx ON user_events (user_id, type, occurred_at);
00003_campaigns_and_queue.sql:55:CREATE INDEX campaigns_list_idx ON campaigns (created_at DESC, id DESC);
00003_campaigns_and_queue.sql:56:CREATE INDEX campaigns_sending_idx ON campaigns (id) WHERE status = 'sending';
00003_campaigns_and_queue.sql:85:    UNIQUE (run_id, attempt)
00003_campaigns_and_queue.sql:87:CREATE INDEX llm_calls_campaign_idx ON llm_calls (campaign_id, created_at);
00003_campaigns_and_queue.sql:101:    UNIQUE (campaign_id, seq),
00003_campaigns_and_queue.sql:102:    UNIQUE (campaign_id, id),
00003_campaigns_and_queue.sql:120:    UNIQUE (campaign_id, seq),
00003_campaigns_and_queue.sql:121:    UNIQUE (campaign_id, id),
00003_campaigns_and_queue.sql:160:    UNIQUE (campaign_id, channel, user_id),
00003_campaigns_and_queue.sql:161:    UNIQUE (campaign_id, channel, address_norm),
00003_campaigns_and_queue.sql:169:CREATE INDEX messages_due_idx ON messages (channel, next_attempt_at) WHERE status IN ('pending', 'retry', 'in_flight');
00003_campaigns_and_queue.sql:171:CREATE INDEX messages_unfinished_idx ON messages (campaign_id) WHERE status IN ('pending', 'retry', 'in_flight');
00003_campaigns_and_queue.sql:193:CREATE INDEX idempotency_keys_created_idx ON idempotency_keys (created_at);
00004_mock_provider.sql:18:CREATE INDEX reservations_accepted_idx ON mock_provider.reservations (channel, accepted_at) WHERE status = 'accepted';
00004_mock_provider.sql:32:CREATE INDEX request_log_channel_idx ON mock_provider.request_log (channel, received_at);
00004_mock_provider.sql:33:CREATE INDEX request_log_key_idx ON mock_provider.request_log (key);
00005_send_attempts.sql:19:CREATE INDEX send_attempts_campaign_idx ON send_attempts (campaign_id, started_at);
00005_send_attempts.sql:20:CREATE INDEX send_attempts_channel_idx ON send_attempts (channel, started_at);
00006_send_expansion.sql:14:CREATE INDEX campaigns_unexpanded_idx ON campaigns (send_started_at) WHERE status = 'sending' AND expanded_at IS NULL;
00008_scheduled_send.sql:15:CREATE INDEX campaigns_due_idx ON campaigns (send_at) WHERE status = 'scheduled';
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal/migrations && grep -n \"GRANT\" 00006* 00007* 00008* 00009* 00010* 00002* 00001* | head; cd ../ && grep -n \"occurred_at\\|created_at\\|anchor_at\" seed/*.go | grep -i \"update\\|shift\" | head"
}
```

#### Araç sonucu

```
00007_send_audiences.sql:17:GRANT SELECT, INSERT ON send_audiences TO scc_app;
00001_schemas_and_clock.sql:6:GRANT USAGE ON SCHEMA public TO scc_app;
00001_schemas_and_clock.sql:28:GRANT USAGE ON SCHEMA clock TO scc_app, scc_mock;
00001_schemas_and_clock.sql:29:GRANT SELECT ON clock.app_clock TO scc_app, scc_mock;
00001_schemas_and_clock.sql:30:GRANT EXECUTE ON FUNCTION clock.app_now() TO scc_app, scc_mock;
00001_schemas_and_clock.sql:35:GRANT USAGE ON SCHEMA mock_provider TO scc_mock;
00002_seed_tables.sql:47:GRANT SELECT ON cities, users, user_events, seed_meta TO scc_app;
seed/load.go:111:		"SELECT (clock.app_now() - anchor_at)::text, abs(extract(epoch FROM clock.app_now() - anchor_at)) < 1 FROM seed_meta WHERE id = 1 FOR UPDATE").
seed/load.go:120:		"UPDATE user_events SET occurred_at = occurred_at + $1::interval",
seed/load.go:121:		"UPDATE users SET created_at = created_at + $1::interval",
seed/load.go:122:		"UPDATE seed_meta SET anchor_at = anchor_at + $1::interval WHERE id = 1",
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -n 'HandleFunc\\|Handle(' mockprovider/*.go | grep -v _test; grep -n \"e2e\\|screenshots\" ../../Makefile | head -5"
}
```

#### Araç sonucu

```
mockprovider/mockprovider.go:150:	mux.HandleFunc("POST /v1/sms/messages", s.send("sms"))
mockprovider/mockprovider.go:151:	mux.HandleFunc("POST /v1/email/messages", s.send("email"))
mockprovider/mockprovider.go:152:	mux.HandleFunc("GET /v1/messages/{key}", s.status)
mockprovider/mockprovider.go:153:	mux.HandleFunc("GET /v1/inspect", s.inspect)
mockprovider/mockprovider.go:154:	mux.HandleFunc("GET /healthz", httpx.Liveness("mock-provider"))
mockprovider/mockprovider.go:155:	mux.HandleFunc("GET /readyz", httpx.Readiness("mock-provider", httpx.ReadyTimeout, map[string]httpx.Check{
21:.PHONY: help up down reset logs ps test lint actionlint smoke api-smoke e2e screenshots send-check metrics chaos provider-faults scale-check smoke-live image-scan verify docs-check scrub-check secrets-scan hooks go-tidy web-lock psql
69:e2e: ## Browser test (Playwright) in the running stack: the sample brief from the new campaign page to a completed send, then the send-check
70:	@sh scripts/e2e.sh
72:screenshots: ## README screenshots into docs/img/ (desktop and phone width) from the same browser flow, with the mock LLM
73:	@SCREENSHOTS=1 sh scripts/e2e.sh
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -rn \"Lease: *\\|ProviderTimeout: *\\|BackoffBase: *\" testkit/*.go | head"
}
```

#### Araç sonucu

```
(Bash completed with no output)
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -rn \"\\.Lease *=\\|\\.ProviderTimeout *=\\|\\.BackoffBase *=\\|Lease:\\|BackoffBase\" testkit worker | grep -v \"^.*//\" | head"
}
```

#### Araç sonucu

```
testkit/full.go:130:	c.ProviderTimeout = time.Second
worker/crash_test.go:21:	c.Lease = 4 * time.Second
worker/crash_test.go:22:	c.ProviderTimeout = time.Second
worker/crash_test.go:224:		c.BackoffBase, c.BackoffCap = 100*time.Millisecond, 2*time.Second
worker/crash_test.go:345:		c.BackoffBase, c.BackoffCap, c.MaxWait = 10*time.Minute, 10*time.Minute, time.Hour
worker/worker_test.go:22:	c.ProviderTimeout = 2 * time.Second
worker/worker_test.go:29:	c.ProviderTimeout = 300 * time.Millisecond
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src && grep -n \"500\\|1000\\|2000\\|delay\\|backoff\" api/live.ts | head"
}
```

#### Araç sonucu

```
2:// error the source is closed and opened again with a backoff of 0.5, 1, then
10:const firstDelay = 500
11:const maxDelay = 2000
21:  let delay = firstDelay
32:      delay = firstDelay
40:      timer = setTimeout(connect, delay)
41:      delay = Math.min(delay * 2, maxDelay)
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -n \"MaxIdleConns\\|MaxConnsPerHost\\|GetBody\" provider/*.go | head"
}
```

#### Araç sonucu

```
provider/client.go:65:		MaxIdleConns:        256,
provider/client.go:66:		MaxIdleConnsPerHost: 128,
provider/client.go:83:// breaks; GetBody is cleared so that never happens: every arrival at the
provider/client.go:107:	req.GetBody = nil
```

### Araç çağrısı: Bash

```
{
 "command": "grep -ohE 'scc_[a-z_]+' DECISIONS.md docs/architecture.md | sort -u | while read m; do grep -rq \"$m\\|${m#scc_}\" backend/internal/metrics || echo \"MISSING $m\"; done; grep -n \"send_slot_misses\\|queue_scrape_ok\" backend/internal/metrics/metrics.go | head -3"
}
```

#### Araç sonucu

```
MISSING scc_migrator
MISSING scc_mock
60:			Name: "scc_send_slot_misses_total", Help: "Sends that took a new slot: later than their slot (a late reservation reply included) or sooner than the worker's own pace allows (D2).",
147:		up:       prometheus.NewDesc("scc_queue_scrape_ok", "1 when the queue gauges could be read from the database.", nil, nil),
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -n \"Metrics\\|metrics\\.\" dispatch/dispatcher.go | head -8"
}
```

#### Araç sonucu

```
64:	// Metrics counts committed results (nil: none).
65:	Metrics *metrics.Send
210:	x.d.Metrics.Reclaimed(c.ch, reclaimed)
220:		x.d.Metrics.Skipped(c.ch, k[0], k[1], n)
360:		x.d.Metrics.SlotMiss(c.ch)
469:				c.x.d.Metrics.Recorded(metrics.Result{
```

### Araç çağrısı: Bash

```
{
 "command": "grep -n \"Kayıtlı yanıtın tekrarı yalnızca\\|Bonus durumlar\\|hedefi eklendiğinde\\|göreli\\* süreyi\\|worker'lar göreli bekler\\|Dört iş\\|bu bir varsayım, doğrulama değil\\|%2 içinde\\|R15a–c Faz 5\\|başlangıç (DB saati)\\|FOR UPDT\\|send_at <= app_now() FOR UPDATE\\|Kütüphanenin güncel sürümü\\|^| Refusal fallback\\|greatest(tat, app_now()) + n\" DECISIONS.md | cut -c1-140; grep -n \"D0–D24\\|beş durumdan\\|R28d ile eklenecek\\|Metrikler (Faz 5)\\|metrikler (Faz 5)\\|henüz içermiyor\\|`expanded_at` (worker\" docs/architecture.md | cut -c1-120"
}
```

#### Araç sonucu

```
110:  - Ayırtma tek bir ifadedir: `UPDATE rate_limits SET tat = greatest(tat, app_now()) + n·I RETURNING …`. Her worker n slotluk bir pa
365:    - Bonus durumlar (`scheduled`, `cancelled`) sonradan eklenebilir.
405:  - **Bonus:** Playwright, compose yığınına karşı tarayıcı E2E koşar (R57); hedefi eklendiğinde Makefile'a `e2e` adıyla girer
426:  - Kimlik doğrulama olmadığı için herhangi bir web sayfası localhost'a POST atabilir (drive-by CSRF). Bu yüzden veri değiştire
509:    - `Idempotency-Key` veri değiştiren her istekte zorunludur; CSRF koruması da buna dayanır (D10). Kayıtlı yanıtın tekrarı ya
579:- Kütüphanenin güncel sürümü ve API'si kod fazında kontrol edilecek.
687:| Seed telefonları | `+90 500 0xx xx xx` bloğu | Gerçek operatör blokları | Resmî kurgusal blok bulunamadı. Abone kısmı 0 ile b
721:  - CI: GitHub Actions, `ubuntu-24.04` (amd64). `actions/checkout` commit SHA'sıyla sabit, token salt okunur, gizli bilgi kullanılmaz.
779:| Refusal fallback | Açık (Faz 5'te varsayılanı kapalıya çevrildi; aşağıdaki revizyon); `LLM_REFUSAL_FALLBACK=off` kapatır. Ye
875:| Deneme kaydı | `send_attempts` (00005): mesaj, deneme no, kampanya, kanal, başlangıç (DB saati), süre, HTTP durumu, sonuç, sağl
881:- **Bedel:** api-smoke ve CI üç gönderimle (örnek brief, demo brief ve 7.035 mesajlık bütün seed) yaklaşık 2 dk uzar (verify'da
983:| Başlatma | Worker her saniye, zamanı gelmiş planları tek tek ve her birini tek transaction'da başlatır: satır `SELECT … WHERE
1052:| Bölme | Kişi başına `md5("<kampanya id>:<kullanıcı id>")`'nin ilk baytı tek ise B (`dispatch.Enqueue` SQL'de, `campaign.abBuck
1098:3. **Hız sınırlayıcı worker'lar arasında nasıl paylaşılıyor; retry'lar dahil mi?** (D2) Kanal başına tek bir Postgres satı
(eval):1: command not found: expanded_at
5:- Kararların gerekçesi ve alternatifleri: [DECISIONS.md](../DECISIONS.md) (D0–D24). Uçların kesin sözleşmesi: 
332:| `campaigns` | Kampanya, güncel sürümler, onay kaydı | `id`, `brief`, `channels` (kanal seti), `cta_url`, `stat
352:  - `status` yalnızca tanımlı beş durumdan biri; `version > 0`.
486:| Takılan (zombi) worker | Kirası dolan worker uyanıp daha yeni bir sonucu ezer | Her sonuç yazımı `WHERE leas
566:- **Loglar:** slog işleyicisi kimlik bilgisi adlı alanları (`authorization`, `password`, `secret`, `token`, API y
592:| aktarıcı (worker içinde, lider) | Outbox satırlarını ve zamanı gelen retry'ları Stream'e taşır. |
671:| S15 | Takılan ("zombi") worker uyanıp eski sonucu yazar | Yanlış durum / çift sayım | Yazım kira token'ına
721:K6–K9, README'nin son hâline (Faz 6) "Bilinen sınırlamalar" bölümü olarak taşınacak; bugünkü README bu b
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -rn \"WroteHeaders\\|started_at\" dispatch/results.go provider/client.go | head -6"
}
```

#### Araç sonucu

```
provider/client.go:95:		WroteHeaders: func() { sent.CompareAndSwap(0, time.Now().UnixNano()) },
dispatch/results.go:18:	Started      time.Time     // when the request left: started_at (R15a)
dispatch/results.go:72:		INSERT INTO send_attempts (message_id, attempt, campaign_id, channel, started_at, latency_ms, http_status,
```

### Araç çağrısı: Bash

```
{
 "command": "grep -n \"Genişletilecek kampanyalar, eskiden yeniye\\|Kiralama transaction'ı\\|^| \\`worker\\` (Go\" docs/architecture.md | cut -c1-80; grep -n \"^- \\*\\*Bedel:\\*\\* Beyin\" DECISIONS.md"
}
```

#### Araç sonucu

```
58:| `worker` (Go, aynı imaj, N replika) | Gönderi kabul edilen kampanyanın m
381:| `campaigns` | `send_started_at` WHERE `status = 'sending'` AND `expanded_a
676:| S20 | Kiralama transaction'ı commit'ten önce ölür | Kayıp | Transacti
817:- **Bedel:** Beyin bir model değildir; README sınırlarını yazar. Mock'un kuralları gerçek API'den ayrışabilir; ayrışma ancak key'le koşan canlı smoke testinde (R28f, Faz 6) görülür.
```

### Araç çağrısı: SubagentHandback

```
{
 "message": "## DECISIONS.md ve architecture.md: koddan sapan noktalar (salt okunur denetim)\n\nHiçbir dosya değiştirilmedi. Aşağıdaki maddelerin her biri grep ya da dosya okumasıyla kodda doğrulandı.\n\nÖnce iyi haber, bunların hepsi kodla uyumlu:\n- Dokümanlarda adı geçen bütün Go test adları, `*.spec.ts` dosyaları, dosya yolları ve `paket.Tanım` referansları kodda var.\n- Kod varsayılanları dokümanla aynı:\n  - **Dispatcher:** Batch 64, MaxOutstanding 128, Senders 64, Lead 250 ms, Late 5 ms, Lease 30 sn, ProviderTimeout 5 sn, backoff 2 sn/60 sn, 6 deneme, MaxWait 5 dk, Drain 10 sn, DBTimeout 10 sn, slotLead 25 ms.\n  - **Worker döngüleri:** genişletme 200 ms, finalizer 1 sn, temizlik 60 sn / 24 sa.\n  - **API ve canlı akış:** üretim kirası 120 sn, SSE 500 ms, heartbeat 15 sn, `retry: 1000`, hub okuması 2,5 sn, istek gövdesi 64 KiB, segment `max_tokens` 16000.\n  - **Mock ve havuzlar:** mock rezervasyonu 30 sn, havuzlar 4/16.\n- İki durum makinesi (`campaign/state.go`, `dispatch/state.go`) §5'teki tablolarla birebir aynı.\n- Mesaj CHECK'leri, `send_attempts` ve `request_log` sonuç listeleri migration'larla uyumlu.\n- Özet tablosunun satırları karar gövdeleriyle uyumlu; tek sapma aşağıdaki D20 tablo satırı.\n\nSenin verdiğin beş örneğin hepsi doğrulandı, tabloda yer alıyor.\n\n| dosya:satır | ne yazıyor | kod/gerçek ne (dosya:satır) | önerilen düzeltme | tür | karar değişikliği mi? |\n|---|---|---|---|---|---|\n| docs/architecture.md:566 | \"frontend derleme çıktısında key deseni taraması R28d ile eklenecek\" | Tarama var: web/Dockerfile:21-25 (`sk-ant-…` ya da `ANTHROPIC_API_KEY` bulunursa derleme düşer). D25 (DECISIONS:921) de \"var\" diyor | \"web imajı derlenirken `dist` key desenine karşı taranır, bulgu derlemeyi düşürür (R28d, web/Dockerfile)\" | bayat | hayır |\n| docs/architecture.md:671 (S15) ve :486 (§6 zombi satırı) | \"metrikler (Faz 5) commit'ten sonra artacak\" | Uygulandı: dispatch/dispatcher.go:469 `Metrics.Recorded` korunan yazımdan sonra; D25; `TestWorkerMetricsMatchTheDatabase` | \"metrikler yalnızca commit'ten sonra artar (D12, D25)\" | bayat | hayır |\n| docs/architecture.md:721 | \"bugünkü README bu bölümü henüz içermiyor\" | README.md:162'de \"## Bilinen sınırlamalar\" var. İçinde iki madde (gerçek model, paylaşılan DB) var; K6–K9 yok | \"README'de bölüm var; K6–K9 henüz taşınmadı (Faz 6)\" | bayat | hayır |\n| DECISIONS.md:1052 (D30, Bölme satırının Neden sütunu) | \"R53'ün '%2 içinde' ölçütü yalnızca büyük kitlede tutar\" | docs/requirements.md:119: R53 2026-12-01'de revize edildi, \"≤ %2\" ölçütü kalktı. D30:1073 de bunu söylüyor | Cümleyi \"bölme yaklaşık yarı yarıyadır; R53 buna göre revize edildi\" yap | bayat | hayır |\n| DECISIONS.md:881 (D24 Bedel) | \"Gerçek zamanlı hız ölçümü testlerde değil (R15a–c Faz 5)\" | Testler var: worker/worker_test.go:226 (iki worker, R15a/b), dispatch/pacing_test.go:127 ve :141, mockprovider/provider_test.go:398. `make chaos` rate adımı: scripts/chaos.sh:148 | \"Gerçek zamanlı hız `make test`'te (pacing ve worker testleri) ve `make chaos`'ta ölçülür\" | bayat | hayır |\n| docs/architecture.md:5 (ayrıca :3 Belge durumu) | \"DECISIONS.md (D0–D24)\"; belge durumu Faz 4'te bitiyor | DECISIONS'ta D0–D31 var; §3 ve §5 Faz 5 içeriğini (scheduled, D31) zaten taşıyor | \"(D0–D31)\"; belge durumuna Faz 5 güncellemesini ekle | bayat | hayır |\n| docs/architecture.md:352 (§4.2 CHECK) | \"`status` yalnızca tanımlı beş durumdan biri\" | migrations/00008_scheduled_send.sql:8-9: altı durum (`scheduled` dahil) ve `campaigns_scheduled_has_send_at` CHECK'i | \"altı durum\"; scheduled ⇒ `send_at` dolu kısıtını ekle | çelişki | hayır |\n| docs/architecture.md:332 (§4.2 `campaigns` alanları) | `send_at`, `schedule_estimate`, `schedule_failure` yok | 00008:10-13 bu üç sütunu ekliyor | Alan listesine ekle (D28) | bayat | hayır |\n| docs/architecture.md:~381 (§4.3 indeksler) | Planlı kampanya indeksi yok | 00008:15 `campaigns_due_idx (send_at) WHERE status='scheduled'` | Satır ekle: \"zamanı gelen planlar (D28)\" | bayat | hayır |\n| docs/architecture.md:58 (§2 worker satırı ve diyagram) | Worker sorumlulukları: genişletme, kiralama, render, slot, gönderim, finalizer | Worker planlı gönderimi de başlatır: campaign/schedule.go:124/168, §3 adım 9 | Sorumluluklara \"zamanı gelen planları başlatır (D28)\" ekle | bayat | hayır |\n| DECISIONS.md:426 (D10) ve :509 (D13) | \"Kayıtlı yanıtın tekrarı yalnızca oluşturma, onay ve gönderde yapılır\" | Planla ve iptal de kayıtlı yanıtı tekrar eder: api/schedule.go:40 ve :85 `withReplay`; `TestScheduleReplaysTheSameRequest`; D31 | \"oluşturma, onay, gönder, planla ve plan iptalinde\" | çelişki | hayır (D28 ve D31'de alınmış kararın yazımı) |\n| DECISIONS.md:110 (D2 Karar) | `SET tat = greatest(tat, app_now()) + n·I`; \"ilk slota kalan *göreli* süreyi bekler\" | dispatch/ratelimit.go:44-50: `greatest(tat, app_now()+lead)`, ifade DB saatini de döner. Worker slotları kendi saatine eşler (dispatch/clock.go). Faz 5 revizyonu (:135) değişikliği yazıyor ama ana metin eski | Ana maddeye \"(Faz 5 revizyonuyla değişti: DB saatinden eşleme, 25 ms lead)\" notu ya da güncel ifade | bayat | hayır |\n| DECISIONS.md:1098 (Review sorusu 3) | \"Slot zamanları DB saatinden gelir; worker'lar göreli bekler\" | Worker'lar göreli beklemiyor, slotu en kısa tur süreli örnekle kendi saatine çeviriyor (clock.go; D2 Faz 5 revizyonu) | \"…worker'lar slotu ortak DB saatinden kendi saatine çevirir\" | bayat | hayır |\n| DECISIONS.md:365 (D8) | \"Bonus durumlar (`scheduled`, `cancelled`) sonradan eklenebilir\" | `scheduled` eklendi: campaign/state.go:16; D8 revizyonu :378 | \"`scheduled` eklendi (D28); `cancelled` yok\" | bayat | hayır |\n| DECISIONS.md:405 (D9) | Playwright \"hedefi eklendiğinde Makefile'a `e2e` adıyla girer\" | Makefile:69 `e2e:` var; D27 | \"`make e2e` (D27)\" | bayat | hayır |\n| DECISIONS.md:687 (D17, Seed telefonları) | \"bu bir varsayım, doğrulama değil\" | D11'in 2026-12-01 revizyonu (:471) BTK raporuyla doğruladı | D11 revizyonuna atıf ekle | bayat | hayır |\n| DECISIONS.md:721 (D18) | CI: \"Dört iş: lint, make test, make up + smoke, secrets-scan\" | .github/workflows/ci.yml'de yedi iş: lint, test, smoke, chaos (:66), browser test (:85), image scan (:113), secret scan (:124) | İş listesini güncelle ya da sonraki revizyonlara (D18, D26, D27) atıf ver | bayat | hayır |\n| DECISIONS.md:779 (D20 tablosu, Refusal fallback) | Karar sütunu \"Açık\", alternatif sütunu \"Kapalı\" | config/config.go:55 varsayılan `off`; D20 revizyonu :792 | Karar \"Kapalı (varsayılan; `on` ile açılır)\", alternatif \"Açık\" | çelişki | hayır (karar :792'de zaten alınmış) |\n| DECISIONS.md:875 (D24 tablosu, Deneme kaydı) | \"başlangıç (DB saati)\" | Başlangıç, isteğin başlıklarının yazıldığı Go anı + test kayması: provider/client.go:95 `WroteHeaders`; D24 revizyonu :884; architecture §4.2 \"uygulama saatinde\" | \"başlangıç (isteğin çıktığı an, uygulama saatinde)\" | bayat | hayır |\n| DECISIONS.md:983 (D28, Başlatma satırı) | Plan `SELECT … FOR UPDATE` ile kilitlenir | campaign/schedule.go:168 `FOR UPDATE SKIP LOCKED`, :124 geri çekilmedeki kampanyalar hariç (`id <> ALL`), LIMIT 20; D31 | \"`FOR UPDATE SKIP LOCKED`; geri çekilmedekiler atlanır (D31)\" | bayat | hayır |\n| DECISIONS.md:3 (Belge durumu) | Faz 5'te D25–D30 eklendi; revize listesi \"D0, D1, … D24\" | D31 eklemesi anılmıyor. 2026-12-01 revizyonu olan D9 (:412), D11 (:471), D18 (:733), D25 (:923), D26 (:944), D29 (:1023) listede yok; D0, D3, D4, D6, D10, D14, D15, D16, D21, D22'nin Faz 5 revizyonu yok | D31'i ve gerçek Faz 5 revize listesini yaz | bayat | hayır |\n| DECISIONS.md:335 (D7), :413 (D9), :472 (D11), :739 (D18), :767 (D19), :793 (D20), :902 (D24) \"Durum\" satırları | Son revizyon tarihi 2026-11-30 ya da daha eski | Bu kararların hepsinde \"Revizyon (2026-12-01, Faz 5…)\" var (:336, :412, :471, :733, :759, :792, :884/899/900) | Durum satırlarına \"2026-12-01'de Faz 5'te revize edildi\" ekle | bayat | hayır |\n| DECISIONS.md:1155-1205 (D31) | \"Durum\" ve \"İlgili\" satırı yok; bölüm \"Review soruları\" ve \"Bağımsız tasarım incelemesi\"nden sonra duruyor | :8 \"her karar … durum ile yazılır\" diyor; özet tablosu (:44) D31'i \"Kabul\" sayıyor | Durum (Kabul, 2026-12-01) ve İlgili satırını ekle; bölümü D30'dan sonraya taşı | bayat (biçim) | hayır |\n\nHiçbir madde bir kararın özünü değiştirmiyor. Hepsi zaten alınmış kararların (D25, D27, D28, D31, D20 revizyonu, R53 revizyonu) eski metinlere işlenmemiş hâli.\n\n### Doğrulanamadığı için tabloya alınmayanlar\n- **DECISIONS.md:817 (D21):** \"canlı smoke testinde (R28f, Faz 6)\". `make smoke-live` var; \"Faz 6\" büyük olasılıkla key'le koşma zamanını kastediyor. Anlam belirsiz olduğu için tabloya almadım.\n- **DECISIONS.md:579 (D14):** \"Kütüphanenin güncel sürümü kod fazında kontrol edilecek\". Revizyon SDK ve `x/text` sürümlerini veriyor ama jsonschema/v6 sürümünü vermiyor. go.mod'a bakmadım.\n- **Kodda kalan açık bulgu:** D31'deki \"seçilmeyen düşük\" hâlâ geçerli. api/gate.go:57 panik değerini serbest metin olarak logluyor (`textx.Truncate(stringify(p), 300)`). Bu doküman sapması değil, açık bir bulgu."
}
```

#### Araç sonucu

```
{"success":true,"message":"Report delivered to your caller."}
```
