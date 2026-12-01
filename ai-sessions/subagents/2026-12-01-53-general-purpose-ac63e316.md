# Ajan 53: general-purpose — Cluster recurring review findings

Başlangıç 2026-12-01 15:50:57 · model claude-opus-5-5 · ana oturumdaki çağrı `toolu_01BV9JABqCtZFxnd9RGytD4B`

## Görev · 2026-12-01 15:50:57

Read-only research in ~/Desktop/case_study_claude. Do NOT edit files. Never read a file named .env.

Goal: find the TYPES of findings that recurred more than once in this project's code-reviewer and requirements-auditor reports, so permanent guards can be proposed.

Sources (all in the repo): DECISIONS.md — revisions that mention "inceleme", "code-review", "kod incelemesi", "bulgu", "denetim", "review", "#<n>" (D2, D4, D8, D13, D15, D16, D17, D19, D21, D22, D24, D26, D29, D30, D31 especially; D31 has a "Kod incelemesi" and "Faz 5 kapanış incelemesi" paragraph); docs/requirements.md §7 and §8 (Faz 1–5 records: "Kapanış düzeltmeleri", "Açık kalanlar", review counts, auditor notes); docs/architecture.md revision notes. Also the session transcript at ~/.claude/projects/-Users-<kullanici>-Desktop-case-study-claude/5e0b3c44-c337-419f-84a1-1c1c5db697b2.jsonl is large — you MAY grep it (with grep -o and limited context, never cat it whole) for strings like "| orta |", "| düşük |", "| yüksek |", "Bulgu" to recover individual finding rows from the reviewer reports.

Then inspect what guards already exist so you don't propose duplicates: CLAUDE.md "Değişmez kurallar" and "AI araçları"; .claude/settings.json hooks; .claude/hooks/*; backend/.golangci.yml (forbidigo rules); web eslint config (web/eslint.config.*); backend/internal/policy/*_test.go (policy tests: env, docs, metrics, scenarios, error codes, CI, compose).

Output in Turkish:
1. A table of recurring finding types: tür | kaç kez / hangi incelemeler (with examples, file or decision refs) | neden tekrarladı | mevcut önlem var mı.
Examples of types to check for (confirm with evidence, don't assume): docs drifting from code (bayat doküman); "tamam" claimed without recorded measurement; 409/VERSION_CONFLICT offering a useless "retry"; unsaved edits lost on navigation/regenerate; stale result of a previous campaign shown after switching; timing tests with time.Sleep / loose bounds; panics or hot loops in background loops; logging free text that may hold personal data; time.Now vs clock.app_now; idempotency key reuse; tests missing for a fix; Turkish case/length rules; fmt.Sprint in SQL packages lint hits.
2. For each type with ≥2 occurrences: a proposed permanent measure, preferring mechanical ones (lint rule, policy test in backend/internal/policy, hook, Vitest guard) over CLAUDE.md prose; say exactly what it would check, where it lives, rough cost (S/M/L), and false-positive risk.
Keep it concise and evidence-based.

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
 "command": "cd ~/Desktop/case_study_claude; wc -l DECISIONS.md docs/requirements.md docs/architecture.md; grep -n -iE \"inceleme|code-review|kod incelemesi|bulgu|denetim|review\" DECISIONS.md | cut -c1-400 | head -120",
 "description": "Find review mentions in DECISIONS"
}
```

#### Araç sonucu

```
    1205 DECISIONS.md
     687 docs/requirements.md
     721 docs/architecture.md
    2613 total
3:**Belge durumu:** Kabul edildi (Faz 2, 2026-11-28). D0–D15'in hepsi kabul edildi. D2'de veritabanı satırı bilinçli olarak tutuldu; review notu D2'de. 2026-11-29: D1–D4 revize edildi (kayıp ve çift gönderim senaryoları: architecture.md §10). Aynı gün bağımsız tasarım incelemesinin bulgularıyla D1–D6, D8–D10, D12, D13 ve D15 revize edildi (bölüm: [Bağımsız tasarım inc
45:| D31 | Akış denetimi: takılma, veri kaybı ve canlı durum | Worker döngüleri panikte ölmez; başarısız kampanya ve plan geri çekilir; dispatcher'da DB süre sınırı; bayat kural kimseyi seçmez; arayüz kaydedilmemiş düzenlemeyi ve yanlış kampanyayı korur; canlı durum veritabanına ulaşamayınca bunu söyler; kapanış kitle üretimini de keser; tekrar edilen yanıt işaretl
95:- **Revizyon (2026-11-29, bağımsız inceleme):** İlk revizyonda bağlantı hataları deneme sayılmıyor, her retry ise kiralama sayacını artırıyordu; 30 sn'lik kesintide mesajlar yaklaşık 20 sn'de `failed` oluyordu (B1). Kiralama sayacının yerini `crash_count` aldı. Zaman `app_now()`'dan okunur (B2).
125:- **Review notu (2026-11-28):** Tek worker'da `x/time/rate` yeter miydi diye soruldu.
130:- **Revizyon (2026-11-29, bağımsız inceleme):** Önceki metinde slotlar ayırtıldıktan sonra mesaj başına DB işi yapılıyor, havuz boyutu tanımsız kalıyordu. "En fazla 96" sınırı da sıfır gecikme dalgalanması varsayıyordu (B4). Dağıtım sırası değişti, hız 95/sn'den 90/sn'ye indi ve sınırın dayandığı varsayım açık yazıldı. Zaman `app_now()`'dan okunur (B2).
132:- **Revizyon (2026-11-30, M4 kod incelemesi):** Parti boyu, bir kiraya sığan slot sayısıyla sınırlanır (en az 1, en fazla 64): 30 sn'lik kirada 1/sn'de 23, 2/sn'de 47. Yoksa düşük hızda ayrılan slotların bir kısmı geri verilir ve gerçek hız sınırın çok altında kalırdı (R15d). Kira sonu kontrolü (S37) geç kalıp yeni slot alan istek için de yapılır. Kiralama ifadesi
134:- **Revizyon (2026-12-01, Faz 4 kapanış incelemesinin bulgusu):** Bir slot, istek ve ardından gelebilecek durum sorgusu (son belirsiz denemede, D4) kiranın içinde bitecekse kullanılır: iki zaman aşımı ve yazım için 1 sn. Önceden tek zaman aşımı sayılıyordu; durum sorgusu kiradan taşabilirdi. Parti boyu da buna göre: 30 sn'lik kirada 3/sn'de 56, 2/sn'de 37, 1/sn'de 18 (`Test
136:  - **Bulgu:** M4'ün CI koşusunda (ce6d5c1) demo gönderiminde sağlayıcı bir saniyede 104 SMS isteği kaydetti ve kendi sınırlayıcısı 5'ini 429'la geri çevirdi. send-check'e bizim tarafın tepe değeri eklendikten sonraki koşuda (a1bf432) örnek brief'in SMS'inde bizim taraf bir saniyede 106 istek gönderdi, sağlayıcıya 106 vardı ve 6'sı 429 aldı; tüm seed'in SMS'i 100/100'd
180:- **Revizyon (2026-11-29, bağımsız inceleme):** Süresi dolan rezervasyonun geç kabulü iki kabul üretebiliyordu; kabul yazımı rezervasyon token'ıyla korundu (B6). Rastgele abonelikten çıkma token'ı yeniden oluşturulan satırda farklı bayt üretiyordu; token deterministik oldu (B7). Yalnızca sağlayıcıya dayanan senaryolar işaretlendi (B13).
220:- **Revizyon (2026-11-29, bağımsız inceleme):** Bağlantı hataları deneme sayılır (B1). Aynı anahtara farklı içerik için gelen 422 artık `failed(rejected)` değil `failed(payload_mismatch)` olur (B7). Belirsiz sonuç için tek kural yazıldı (B11). Zaman `app_now()`'dan okunur (B2).
222:- **Revizyon (2026-11-30, M4 kod incelemesi):** Belirsiz denemesi olan (ya da çökmüş) bir mesajın alıcısı izni kaldırırsa ya da adresi değişirse mesaj yeniden gönderilmez. Ama doğrudan "atlandı" da olmaz: sağlayıcıya anahtarı sorulur. Kabul edilmişse `sent`, kaydı yoksa `skipped` (`no_consent` ya da `invalid_contact`), hâlâ işleniyorsa `failed(outcome_unknown)`. Yoksa s
223:- **Revizyon (2026-11-30, Faz 4 kapanışı):** Sağlayıcının 408'i (istek zaman aşımı) geçicidir ve yeniden denenir; kapanış incelemesine kadar kalıcı sayılıyordu (`TestClassifyFollowsD4`).
252:- **Revizyon (2026-11-29, bağımsız inceleme):** `status` ve `reason` alanları eklendi; boş olmama kuralı yalnızca `ok` için geçerli (B3).
260:  - **`anyOf` hataları:** Tek bir `NO_MATCHING_SHAPE` bulgusuna indirilir; her dalın hatasını ayrı ayrı göstermek arayüzü ve onarım isteğini yanıltırdı.
302:- **Revizyon (2026-11-29, bağımsız inceleme):** Adım başına çağrı bütçesi eklendi; önceki hâliyle retry'lar ve onarımlar çarpılınca en kötü durumda 9 çağrı yapılabiliyordu (B14).
371:- **Revizyon (2026-11-29, bağımsız inceleme):**
375:- **Revizyon (2026-11-30, M4 kod incelemesi):** Mesaj yazımları kaynak ve hedef durumlarını `internal/dispatch/state.go`'daki geçiş tablosundan alır. Sonuç yazımı (`Apply`) yalnızca bir sonuç eyleminin hedefini (gönderildi, tekrar, başarısız, atlandı) yazar, başka bir durumu reddeder. Kiralama ifadesinin durum listesi kısmi indeks için sabit metindir, o da tablodan üretili
410:- **Revizyon (2026-11-29, bağımsız inceleme):** Önceki metindeki "sahte saat" Go'daydı; ama zaman kararları SQL'de verildiği için Postgres'in saatini ilerletemezdi (B2). Tek zaman kaynağı `app_now()` oldu.
433:- **Revizyon (2026-11-29, bağımsız inceleme):** `Idempotency-Key` D10'da tüm veri değiştiren isteklerde, D13'te yalnızca üç istekte zorunluydu; iki karar aynı tanıma bağlandı (B11).
492:- **Revizyon (2026-11-29, bağımsız inceleme):** `payload_mismatch` nedeni eklendi (B7); belirsiz sonuç D4'teki tek kurala bağlandı (B11).
527:- **Revizyon (2026-11-29, bağımsız inceleme):**
538:- **Revizyon (2026-12-01, Faz 5, M4 kod incelemesi): Arayüz aynı ilkelere uyar.**
601:- **Revizyon (2026-11-29, bağımsız inceleme):** Abonelikten çıkma token'ı deterministik oldu (B7); hız 90/sn'ye indi (B4); CTA bağlantısı eklendi (B15).
622:  - **Portlar:** Host'a yalnızca `web` yayınlanır, yalnızca `127.0.0.1`'e; port env ile değişir (R42f). `api`, `worker`, mock'lar ve `postgres` yayınlanmaz. `/metrics`, `/healthz` ve mock inceleme uçlarına iç ağdan erişilir: testlerden ve `docker compose exec` ile.
650:- **Revizyon (2026-11-29, Faz 3 uygulaması):** Bağımsız plan incelemesi dört noktayı düzeltti; çıkış durumu ölçüldü.
655:- **Revizyon (2026-11-29, Faz 3 kapanış denetimi):** Maskeleme ve `.dockerignore` iddialarının kodda tam karşılığı yoktu.
661:- **Durum:** Kabul (2026-11-29; aynı gün Faz 3 uygulaması ve kapanış denetimiyle revize edildi; 2026-11-30'da Faz 4'te revize edildi).
691:| Politika testleri | compose, Dockerfile, Makefile, `.env.example`, dokümanlar ve `ai-sessions/` testle denetlenir | Yalnızca inceleme | D16 kuralları (tek port, ağlar, servis başına secret) kod incelemesine kalmaz |
701:- **Revizyon (2026-11-29, Faz 3 denetimi):** `requirements-auditor`'ın ilk koşusu kodun bu karardan saptığı yerleri buldu; kod karara uyduruldu.
707:- **Durum:** Kabul (2026-11-29; Faz 3 planıyla onaylandı; aynı gün denetim bulgularıyla kod karara uyduruldu).
720:  - gitleaks v8.30.1, index digest'iyle sabit; container `--network none` koşar, bulgular maskelenir. Pre-commit staged hâlleri ve her commit'te `ai-sessions/`'ın tamamını tarar. `make secrets-scan` git geçmişini ve commit'lenebilecek bütün dosyaları tarar.
734:  - **Tarama:** `make image-scan` ve CI'daki `image scan` işi, yığının imajlarını Trivy 0.76.2 (digest'le sabit) ile tarar: compose'un derlediği backend ve web imajları ile sabitlenmiş postgres. İmaj tar'a kaydedilip salt okunur bağlanır; tarayıcıya Docker soketi verilmez. Düzeltmesi olan CRITICAL bulgu kırmızıdır, HIGH bulgular listelenir. Düzeltmesi olmayanlar atlanır, 
735:  - **İlk koşunun bulguları (2026-12-01):** Kendi Go imajlarımızda (distroless) HIGH ya da CRITICAL yok. web (nginx Alpine) 6 HIGH. postgres 7 HIGH (Alpine paketleri, örneğin libxml2) ve gosu'nun Go kütüphanesinde 25 HIGH ile 1 CRITICAL (CVE-2025-68121, crypto/tls).
759:- **Revizyon (2026-12-01, Faz 5, R36g, planın 11. kararı ve M3 incelemesi): LLM üretimine istemci başına hız sınırı.**
785:| Kayıt | Her deneme `llm_calls`'a yazılır, istemci gitse de (`context.WithoutCancel`, 5 sn süre sınırıyla): `run_id`, tür (`initial`, `retry`, `repair`), sonuç, HTTP durumu, yanıtı veren model, doğrulama hataları, ham çıktı (en fazla 64 KiB). U+0000, Postgres saklayamadığı için U+FFFD olarak yazılır. İstek başlıkları ve key kaydedilmez | Yalnız başarılı çağrıy
803:| İstek denetimi | Gerçek API'nin 400'leri: sampling parametreleri, prefill, zorunlu `tool_choice`, kapalı ya da bütçeli thinking, desteklenmeyen şema anahtarları, `additionalProperties: false` eksikliği, `type` ya da `properties` yanında `anyOf`, isteğe bağlı ve birleşim tipli parametre sınırları, beta başlığı olmadan `fallbacks`, bilinmeyen alan, eksik `anthropic-version`
818:- **Revizyon (2026-11-30, Faz 4 M4):** mock-provider tamamlandı: anahtar başına rezervasyon (30 sn'de devralma, token'la kabul); `H(tohum, anahtar, deneme)` ile deterministik hatalar (%5 503, %3 429 ve `Retry-After: 1–3`, %1 kabulden sonra geç yanıt); 50–500 ms gecikme; kendi sınırı (kanal başına herhangi bir 1 sn'de 100; aşan istek 429, gövde kodu `rate_limited`, enjekte 429'u
819:- **Revizyon (2026-11-30, M4 kod incelemesi):** Senaryolu testler için mock-provider'a bir ret hatası eklendi (`FaultReject`: 422 `invalid_recipient`). Yalnızca test planıyla seçilir, yüzdelerle hiç üretilmez.
838:| Güncellik | Uyarılar her okumada güncel brief ve bağlantıyla yeniden hesaplanır; sürüm satırı yazıldığı anınkileri denetim için saklar | Yalnızca saklananı göstermek | Brief değişince ekran bayat uyarı göstermez; onay da güncelini kabul eder |
845:- **Revizyon (2026-11-30, M4 kod incelemesi):** Uyarı kimliğinin değer kısmı en fazla 64 kod noktasıdır (`kod:alan:tür:değer`). Daha uzun bir değer (izleme parametreli bir bağlantı gibi) ilk 47 kod noktası, `~` ve tamamının SHA-256 özetinin 16 hanesiyle yazılır. Kimlik kararlı ve değere özgü kalır; uyarıda bağlantının tamamı gösterilir. Önceden 200 karakteri aşan
878:| İki kontrol | Tek dosya `testkit/send_check.sql`: `make send-check` (dashboard sayısı `/stats`'tan, sağlayıcının sayıları psql'den), api-smoke v4 ve R44 aynı sorguyu koşar. Sağlayıcının kendi 429'u `request_log`'da `rate_limited`, enjekte 429 `fault_429` | Sonucu dashboard'da göstermek | api mock şemasını okuyamaz (D16); denetim aracı ürün arayüzüne karışmaz |
944:- **Revizyon (2026-12-01, Faz 5, M4, CI bulgusu): provider-down adımında enjekte hatalar kapalı.**
945:  - **Bulgu:** CI'da (e1df6e0) adım bir kez kırmızı oldu: bir SMS mesajı `failed` oldu, kampanya `completed_with_failures` bitti; kayıp ve çift 0.
965:| Tip kontrolü | Test kodu imaj derlenirken `tsc --noEmit` ile denetlenir; ESLint web'in lint'inde | Denetimsiz | Playwright yalnızca tipleri siler |
968:- **Kanıt:** Yerelde art arda koşular geçti (her biri 15–25 sn; içerik akışında 14 farklı taslak; yeniden başlatma her seferinde gönderim sürerken oldu; send-check temiz, tepe 91/91). CI'daki göreli sonuç dizini mutlak yola çevrilir; yoksa Docker onu bir named volume sayıyordu (M5 incelemesi).
969:- **Açık kalanlar (M5 incelemesi, kullanıcı seçmedi):** test konteynerinin `--ipc=host` yerine `--shm-size` ve yetki düşürmeyle koşması; başarılı koşuda geçici dizinin silinmesi ve Ctrl-C'de arka plandaki konteynerin durdurulması.
1023:- **Revizyon (2026-12-01, ikinci geçiş):** Ana akış tarayıcıda baştan sona ve hata senaryolarıyla (`[mock:uninterpretable]`, `rate_limited`, `stream_error`, `slow_stream`, `wrong_discount`) dolaşıldı. Yukarıdaki son altı satır bu geçişin kararlarıdır. code-reviewer'ın D29 bulgularından kullanıcının seçtikleri de düzeltildi: süzgeç yarışı, işaret kutularında kla
1062:  - `api/languages_test.go`: seçenek; İngilizce setin denetimi ve onay engeli; alıcının diliyle önizleme; modelin iki seti yazıp akıtması.
1076:- **A/B inceleme düzeltmeleri (2026-12-01, kullanıcının seçtikleri):**
1078:  - Önizlemenin kolu SQL'deki hesapla karşılaştırılarak sınanır (`TestPreviewTellsTheABArm`).
1088:## Review soruları (requirements.md Ek B)
1125:## Bağımsız tasarım incelemesi (2026-11-29)
1129:- **Sonuç:** 15 bulgunun hepsi geçerli bulundu ve düzeltildi. En ciddisi (B1), bir önceki revizyonda (K4) eklenen bir hataydı. Ajanın "uygulamaya bırakılabilir" dediği noktalar (R1, R3c, R19, R22, R23, R46–R51, bonuslar) kod fazına kaldı.
1131:| ID | Bulgu | Ciddiyet | Düzeltme | Nerede |
1155:## D31 — Akış denetimi: takılma, veri kaybı ve canlı durum
1157:**Bağlam:** Faz 5'in sonunda kullanıcı akışın "patlayabileceği" yerleri sordu. Dört salt okunur denetim (arayüz, canlı durum ve API, gönderim hattı ve worker, LLM ve içerik) bulgu çıkardı; kullanıcı dört gruptan üçünü seçti: takılma ve çökme, kullanıcı veri kaybı, canlı durum ve kapanış. Dördüncü grup (sınırlar, İngilizce, metinler) seçilmedi. Her düze
1161:| Bulgu | Karar | Alternatif | Test |
1182:| Bulgu | Karar | Alternatif | Test |
1195:- Dördüncü grubun bulguları (İngilizce binlik ayırıcı, içerik sorunlarının sınırı vb.) açık kaldı.
1197:**Kod incelemesi (2026-12-01):** code-reviewer denetim değişikliklerinde kritik ve yüksek bulgu bulmadı; 7 orta, 10 düşük. Kullanıcı üç grubu seçti, her biri önce kırmızı testle düzeltildi: worker paniği (#1, #5, #8, #11, #17), arayüz (#2, #4, #12, #13, #16), kural operatörü ve canlı okumanın süresi (#3, #6). Seçilmeyenler (faz kaydına açık): #7'nin bu düzeltmeler
1199:**Faz 5 kapanış incelemesi (2026-12-01):** Fazın 178 kod dosyasında kritik ve yüksek bulgu yok; 3 orta, 3 düşük yeni bulgu. Kullanıcı üç ortayı seçti, önce kırmızı testle düzeltildi (`audit.spec`):
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; sed -n 1125,1205p DECISIONS.md",
 "description": "Read design review and D31 sections"
}
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; grep -n \"^## \\|^### \" docs/requirements.md | sed -n '1,80p'",
 "description": "List requirements doc headings"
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

#### Araç sonucu

```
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
372:### Faz 4 — Uçtan uca akış (2026-11-30, tag `faz-4`)
479:### Faz 5 — Dayanıklılık, gözlem, arayüz ve bonuslar (2026-11-30 – 2026-12-01, tag `faz-5`)
617:## Ek A — İzlenebilirlik
678:## Ek B — Review görüşmesinde beklenen sorular (yanıtları DECISIONS.md'de)
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; sed -n 220,616p docs/requirements.md | grep -n -iE \"inceleme|bulgu|düzelt|açık kal|denetim|review|auditor|ölçül|bayat|eksik|kanıt yok|iddia\" | cut -c1-600",
 "description": "Grep phase records for findings"
}
```

#### Araç sonucu

```
5:- **Ajandan alınıp eklenenler:** R5a (insan-okunur metin LLM açıklamasından değil, doğrulanmış kuraldan üretilir), R7e (SSE'nin ters proxy'de tamponlanmaması), R8b (somut test vektörleri), R10e/g (40 karakterlik ad; mesajda `{{`, `<no value>`, `null` olmaması), R11b (UI atlanarak API'ye gönderim), R12c ve R13g (yumuşak uyarılar açık kabul ister, sert kurallar geçilemez), R15b (eşzamanlı 2 kampanya), R17g (head-of-line blocking yok), R19c (seed'den haftalar sonra), R26a–d (boşta kalma zaman aşımı, `refusal`/`max_tokens` politikası, mock'a sessizce geçmeme, SDK ret
7:- **Kısmen alınan:** Ajan "düzenler" kapsamında kitlenin tam düzenlenmesini önerdi; ben mevcut koşul değerlerini formla düzeltmeyle sınırladım (Y7). Ajan uyarılarda onayın engellenmesini önerdi; ben açık kabul şartıyla sınırladım (R12c).
24:- `docs/requirements.md`: R1–R61 gereksinim matrisi (ölçülebilir kabul kriteri, kaynak, bayrak, öncelik, durum); çelişki kontrolü; Y1–Y25 yorum noktaları ve kararları; kapsam ayrımı; en riskli üç gereksinim; iki bağımsız çapraz kontrol; izlenebilirlik; beklenen review soruları.
33:| Ton prompt'a taşınır; otomatik ölçülmez, son kontrol insan onayında | R7f; case-brief §4 |
38:| İkinci kontrolün bulguları eklendi; A61 ve A63 eklenmedi | §7 |
47:| **R51** | kısmi | (b) doğrulandı: tüm geçmişte (`git log --all -p`) gizli bilgi taraması 0 bulgu; hiçbir `.env` dosyası commit edilmemiş. (a) eksik: repo private, değerlendiriciye erişim verilmedi. (c) eksik: teslim yapılmadı. |
50:**Açık kalanlar**
67:- Bağımsız tasarım incelemesi (B1–B15) ve bulgularıyla yapılan revizyonlar.
75:| Bağımsız incelemenin bulgularıyla D1–D6, D8–D10, D12, D13 ve D15 revize edildi | DECISIONS.md, "Bağımsız tasarım incelemesi" |
88:- **AI araçları (R48b):** `.env` izin kuralları; bash-guard ve commit-gate hook'ları; ai-session-export, phase-close ve verify skill'leri; requirements-auditor ve code-reviewer subagent'ları.
91:- **Kapanış denetiminin bulgularıyla:** loglarda telefon ve e-posta maskeleme (R36e), web build bağlamında env dosyası dışlama, `make lint`'te vue-tsc (R40b), scrub'da Türkçe şifre sözcükleri.
98:| İlk denetimin bulgularıyla kod karara uyduruldu (seed tamsayı, docs-check, commit-gate fail-closed, PG* ortamı) | D17, revizyon |
99:| Çalışma zamanı sınırları ölçümle düzeltildi; kapanış denetimiyle maskeleme ve `.dockerignore` kodla uyumlu hâle geldi | D16, revizyonlar |
114:| `make docs-check`, `make scrub-check` | exit 0; 0 bulgu |
122:| Bağımsız denetim | requirements-auditor iki kez koştu (iskelet sonrası ve kapanış); bulgular D17 revizyonunda ve bu kayıtta |
132:| **R36** | kısmi | (a): secrets-scan ve CI 0 bulgu, TestDockerignoresKeepEnvFilesOut. (e): TestPersonalDataIsMasked, TestMaskPersonal. İmaj taraması ve diğer alt kriterler sonraki faz. |
134:| **R41** | kısmi | Arayüz Türkçe (app.spec.ts, smoke); API hataları İngilizce zarfla (TestUnknownAPIRouteIsJSON404); commit mesajları ASCII (13 commit, 0) ve commit-gate. Kod ve log dili yalnızca incelemeyle. |
137:| **R48** | kısmi | (a): CLAUDE.md, docs-check. (b): hook'lar canlı denendi ve testli; requirements-auditor iki koşu; `/verify` ilk koşu (lint 17 sn, test 14 sn, stack 3 sn); phase-close ilk koşu (bu kayıt). ai-session-export koşmadı; code-reviewer'ın ilk koşusu Faz 4 kapanışında. |
140:| **R51** | kısmi | (b): gitleaks git geçmişi 0 bulgu; geçmişte env dosyası yalnızca `.env.example`. (a), (c) teslimde. |
143:**Açık kalanlar**
150:- Faz 4: örnek brief akışı (`scripts/api-smoke.sh`; R42c, R43a, R55) ve code-reviewer'ın ilk koşusu.
159:- **M2, LLM ile kitle:** `segment.v1` prompt'u; retry ve onarım döngüsü (adım başına ≤ 5 çağrı) ve `llm_calls`; üretim kirası; mock-llm (gerçek API'nin istek denetimleri, Türkçe kitle beyni, `[mock:…]` senaryoları, SQL enjeksiyonu senaryosu); arayüzde kitle bölümü; R44 testi doğdu.
162:- **M5, toparlama:** belgeler bağımsız bir okumayla koda karşı denetlendi, yaklaşık 35 kayma düzeltildi; CLAUDE.md'ye M4'ün tarifleri.
163:- **Kapanış düzeltmeleri** (kullanıcının seçimiyle, önce kırmızı testle):
181:| Kod incelemesi bulgularının düzeltilmesi: M2, M3 ve M4'te (14) hepsi; genişletmede (8) hepsi; kapanışta seçilenler | D2, D4, D8, D15, D21, D22, D24 revizyonları |
182:| Kapanışta kalan bulgular Faz 5'e | Bu kayıt |
185:**Kanıtlar** (kapanış düzeltmeleriyle aynı kod, `f7dcfd7`; aksi yazılmadıkça)
192:| `make docs-check`, `make scrub-check` | exit 0; 0 bulgu |
194:| GitHub Actions (ubuntu-24.04, amd64) | 46390430250, 46410089334, 46469769205, 46476395565: dört iş success. Kırmızı koşular ve nedenleri: 46449519746 (R14a, `-race` altında 851 ms), 46453504963 (R14a, CI'ın üretim derlemesinde 1.148 ms), 46466650813 (worker testlerinde 300 ms'lik sağlayıcı zaman aşımı); düzeltmeleri D24 ve `c0e1a98` |
201:| Bağımsız denetim | requirements-auditor: Faz 4'ün R kimlikleri, alt madde düzeyinde. code-reviewer: M2, M3, M4 ve genişletmede birer koşu; kapanışta fazın 181 kod dosyası (kritik ve yüksek yok; 2 orta, 8 düşük) |
216:| **R9**–**R13** | tamam | requirements-auditor'ün alt madde tabloları; e2e'de her içerik onaylanan sürümün yeniden render'ına bayt bayt eşit (R13d). |
243:**Açık kalanlar**
248:  - Kapanış incelemesinin düşük bulguları:
262:**Hedef (kullanıcı):** Kalan bütün geliştirme işi bu fazda biter; sonrasında yalnızca bağımsız inceleme ve teslim (Faz 6) kalır.
280:- **M4, arayüz boşlukları:** R1b, R3c, R4a, R4f, R8d, R39a–f testleri; tarayıcıda 375 ve 320 px keşfi ve bulguların düzeltilmesi.
281:- **Hız sınırı düzeltmesi (D2):**
290:- **Akış denetimi (D31):**
291:  - Dört salt okunur denetim yapıldı; kullanıcı üç grubu seçti (takılma ve çökme, kullanıcı veri kaybı, canlı durum ve kapanış).
292:  - İncelemesinin seçilen bulguları düzeltildi.
293:- **Kapanış düzeltmeleri** (kullanıcının seçimiyle, önce kırmızı testle; D31):
308:| Akış denetimi ve kod incelemeleri | D31; D7 ve D13 revizyonları |
313:| Mac uykusundaki saat sıçraması düzeltilmeyecek, yalnızca gözlem | Bu kayıt |
321:| `make docs-check`, `make scrub-check` | exit 0; 0 bulgu |
333:| Hız sınırının geçmişi (CI) | Düzeltmeden önce: ce6d5c1 demo SMS varış 104 (+5 sağlayıcı 429'u); a1bf432 örnek SMS 106/106 (+6). Sonra 7de2ef4 (46605299710): api-smoke ve chaos'ta 91–95, kendi 429'u 0 |
337:| Bağımsız denetim | requirements-auditor: fazın R kimlikleri alt madde düzeyinde (aşağıdaki tablo). code-reviewer: her kilometre taşında, denetim düzeltmelerinde (0 kritik, 0 yüksek, 7 orta, 10 düşük) ve kapanışta fazın 178 kod dosyasında (0 kritik, 0 yüksek, 3 orta, 3 düşük; ortalar düzeltildi) |
365:| R52 | açık → kısmi | Planlama, iptal, geçmiş ve uzak an, tek başlatma (8 eşzamanlı), kapalıyken geçen plan, İstanbul saati testli. ±5 sn sapma ölçülmüyor (testler saati ileri alır) |
371:**Açık kalanlar**
375:  - R47 DECISIONS gözden geçirmesi: auditor'ün bulduğu kaymalar (architecture'da R28d ve S15 cümleleri ile README bölümü; D30'daki eski "%2"; D24'teki "R15a–c Faz 5").
379:- **Bilerek açık bırakılan inceleme bulguları:**
380:  - D31: denetimin 4. grubu, denetim incelemesinin düşükleri, kapanış incelemesinin üç düşüğü.
382:  - M3 ve M4 incelemelerinin seçilmeyen düşükleri:
392:  - 2026-12-01 01:25–01:35'te Mac kapağı kapandı, 9 dk 45 sn uyudu. Uyanınca DB saati ileri atladı, Go'nun monoton saati atlamadı. Kanal başına 1 sn'de 181 istek gitti ve 67 mesaj `failed(exhausted)` oldu. Kullanıcı kararı: düzeltilmeyecek.
396:**Dışa aktarılacak oturumlar** (`ai-session-export`, kullanıcı başlatır): Faz 5'in bu oturumu (M0–M5, bonuslar, denetim ve kapanış), önceki fazların oturumları.
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; sed -n 300,320p docs/requirements.md; echo ----; sed -n 372,400p docs/requirements.md; echo ----; sed -n 455,480p docs/requirements.md; echo -----; sed -n 505,535p docs/requirements.md;  echo ----; sed -n 585,616p docs/requirements.md",
 "description": "Read phase close details"
}
```

#### Araç sonucu

```
### Faz 3 — İskelet ve geliştirme araçları (2026-11-29, tag `faz-3`)

**Yapılanlar**

- **İskelet (D17):** Go servisleri (api, worker, migrate-seed, mock-provider, mock-llm) ve health uçları; goose migration'ları ve bileşen başına DB rolleri; deterministik seed (5.000 kullanıcı, 20 uç durum, zaman kaydırma, yalnızca tamsayı aritmetiği); `.env`'siz açılan compose yığını; Vue iskeleti ve nginx proxy.
- **Testler:** internetsiz test projesi, race detector, gerçek Postgres; politika testleri (compose, Dockerfile, env eşleşmesi, dokümanlar, hook'lar, CI, skill ve agent frontmatter'ı).
- **AI araçları (R48b):** `.env` izin kuralları; bash-guard ve commit-gate hook'ları; ai-session-export, phase-close ve verify skill'leri; requirements-auditor ve code-reviewer subagent'ları.
- **Gizli bilgi korumaları ve CI (D18):** gitleaks pre-commit hook'u, `make secrets-scan`, GitHub Actions (lint, `make test`, compose smoke, secret scan).
- **CLAUDE.md:** değişmez kurallar, bitti tanımı, faz kapanışı kuralı.
- **Kapanış denetiminin bulgularıyla:** loglarda telefon ve e-posta maskeleme (R36e), web build bağlamında env dosyası dışlama, `make lint`'te vue-tsc (R40b), scrub'da Türkçe şifre sözcükleri.

**Kararlar ve kayıt yerleri**

| Karar | Kayıt yeri |
|---|---|
| İskelet: tek backend Dockerfile, distroless ve probe, digest'le sabit imajlar, deterministik seed, test düzeni | D17 |
| İlk denetimin bulgularıyla kod karara uyduruldu (seed tamsayı, docs-check, commit-gate fail-closed, PG* ortamı) | D17, revizyon |
| Çalışma zamanı sınırları ölçümle düzeltildi; kapanış denetimiyle maskeleme ve `.dockerignore` kodla uyumlu hâle geldi | D16, revizyonlar |
| Gizli bilgi katmanları ve CI; Claude Code sandbox'ı öneri olarak açık | D18 |
| Proje skill'lerini yalnızca kullanıcı başlatır; proje `/verify`'ı yerleşik olanın yerine geçer | CLAUDE.md, AI araçları |
----
### Faz 4 — Uçtan uca akış (2026-11-30, tag `faz-4`)

**Yapılanlar**

- **M0, temeller:** `textx` (NFC, rune sayımı ve kırpma, Türkçe harf katlama, GSM-7/UCS-2) ve Go ile Vitest'in ortak test vektörleri; migration 00003–00004 (kampanya, sürümler, mesaj kuyruğu, hız sınırı, idempotency, LLM kayıtları, mock şeması), yetki matrisi ve rol sınırları; seed'li test şablonu ve saat yardımcıları; Go SDK v2 istemcisi ve sözleşme testi; Türkçe harf ve SQL'de `fmt.Sprint*` lint kuralları; Pinia.
- **M1, istek kapısı ve kampanya:** Host, Origin, JSON, Idempotency-Key ve gövde sınırı; hata kayıt defteri; kampanya durum makinesi ve CAS'lı depo; elle kural (doğrulama, kanonikleştirme, parametreli derleme, sayım); canlı hub, `/stats`, `/events`; arayüzde liste, yeni kampanya ve kampanya sayfası; api-smoke v1.
- **M2, LLM ile kitle:** `segment.v1` prompt'u; retry ve onarım döngüsü (adım başına ≤ 5 çağrı) ve `llm_calls`; üretim kirası; mock-llm (gerçek API'nin istek denetimleri, Türkçe kitle beyni, `[mock:…]` senaryoları, SQL enjeksiyonu senaryosu); arayüzde kitle bölümü; R44 testi doğdu.
- **M3, içerik:** `content` paketi (şablon, tek geçişli render, en kötü durum, sınırlar, R12 doğruluk uyarıları, abonelik bağlantısı); `jsonx.FieldStream`; akışlı çağrı ve zamanlayıcılar; `POST /content` (SSE), `PUT /content`, önizleme; mock-llm stream'i, `wrong_discount` ve `invented_link`; arayüzde içerik bölümü.
- **M4, onay, gönderim, dashboard:** onay (hazır olma, uyarıların tek tek kabulü, gerekçe); gönder (kitle `send_audiences`'e dondurulur, mesajları worker'ın genişletmesi oluşturur); `dispatch` (kiralama, hazırlık, GCRA, D4 sınıflandırması, token'lı yazım, belirsiz sonuç sorgusu); mock-provider'ın tamamı; `send_attempts`; dashboard'da istek/sn ve gönderildi/sn; demo brief; `make send-check`; api-smoke v4.
- **M5, toparlama:** belgeler bağımsız bir okumayla koda karşı denetlendi, yaklaşık 35 kayma düzeltildi; CLAUDE.md'ye M4'ün tarifleri.
- **Kapanış düzeltmeleri** (kullanıcının seçimiyle, önce kırmızı testle):
  - İçerik üretilemezse arayüzde elle yazma yolu (R25c).
  - Büyük harfli şemalı ya da süslü parantezli CTA (D15).
  - send-check'in yalnızca sağlayıcıya ulaşan denemeleri sayması (D24).
  - 408'in geçici sayılması (D4).
  - Testler: limit ve değişken senaryoları, demo sayıları, dondurulmuş SMS altbilgisi, sayım = dondurulan kitle.

**Kararlar ve kayıt yerleri**

| Karar | Kayıt yeri |
|---|---|
| API sözleşmesi ve istek kapısı | D19 |
| LLM istemcisi; effort `low`; sunucu tarafı refusal fallback açık | D20, D6 revizyonu |
| mock-llm ve api-smoke; brief içinde `[mock:…]` yönergesi | D21 |
| İçerik ve doğruluk kontrolleri; `%30`, `% 30`, `30%` ve `yüzde 30` aynı değer | D22 |
| Akışlı içerik üretimi | D23 |
| Gönderim hattı; dashboard'da iki hız; iki kontrol; demo brief | D24 |
| R14a: ölçüm önce üretim derlemesine taşındı, CI'da tutmadı; ardından asenkron genişletme ve gönderde dondurulan kitle | D24, D8, D1, D0 revizyonları |
| Kod incelemesi bulgularının düzeltilmesi: M2, M3 ve M4'te (14) hepsi; genişletmede (8) hepsi; kapanışta seçilenler | D2, D4, D8, D15, D21, D22, D24 revizyonları |
----
| **R39** | kısmi | (b) onay, gönder ve üretim düğmeleri testli; oluştur ve kaydet testsiz. Diğer alt maddeler sonra. |
| **R42** | tamam | (a) arm64 temiz klon (`f7dcfd7`) ve amd64 CI; (b) 6/6 healthy, migrate-seed 0; (c) örnek akış (api-smoke ve tarayıcı); (d) temiz klonda yeniden başlatma, seed aynı; (e) README; (f) temiz klonda `WEB_PORT=8099`. |
| **R43** | tamam | (a) backend, frontend ve API düzeyi uçtan uca test (R44) tek komutta; (b), (c), (d) Faz 3'teki kanıtlar; (e) üç ardışık koşu; (f) 83–88 sn. |
| **R44** | tamam | TestSampleBriefEndToEnd: varsayılan hata enjeksiyonu altında `completed`, mesaj = kitle, çift 0, izinsize 0, SMS ≤ 160, konu ≤ 80, bayt bayt yeniden render, send-check. |
| **R48** | kısmi | (a) M4 tarifleri ve docs-check. (b) ai-session-export hiç koşmadı. |
| **R55** | tamam | Push ve PR'da lint, `make test`, compose smoke ve örnek akış (api-smoke); kırmızı koşular pipeline'ı kırdı (üç koşu, nedenleriyle); rozet. |

**Açık kalanlar**

- **Faz 5:**
  - Gereksinimler: R14c, R15a–c, R16c (çökme), R17f (worker düzeyinde bağlantı hatası), R17g (head-of-line testi), R20d (yığın testi), R22 (`/metrics`), R26f, R28d, R32a (gecikme ve token testi), R35, R37, R38b (log alanları testi), R40c, R45.
  - Arayüz testleri: R1b (hata alanın altında), R3c, R4a ve R4f, R8d, R39b.
  - Kapanış incelemesinin düşük bulguları:
    - `raw_output`'ta NUL değişimi ile kırpmanın sırası.
    - Son belirsiz denemenin durum sorgusu için kira payı.
    - Retry-After'ın `Date`'e göre okunmasının istemci testi.
    - Brief sayacının kırpılmış metni sayması.
    - Sonuç yazımı tekrarında `time.Sleep`.
- **Faz 6:** R28f, R46–R51; oturum kayıtlarının dışa aktarımı (R50, ai-session-export).
- **Diğer:** R19f (seed telefon bloğu varsayımı), R36a (imaj taraması), D18'deki Claude Code sandbox önerisi, R51a (repo erişimi).
- `faz-4` dalının master'a alınışı.

**Dışa aktarılacak oturumlar** (`ai-session-export`, kullanıcı başlatır): Faz 4'ün bu oturumu (M0–M5 ve kapanış) ve Faz 1–3 oturumları.

### Faz 5 — Dayanıklılık, gözlem, arayüz ve bonuslar (2026-11-30 – 2026-12-01, tag `faz-5`)

-----
- **Bonuslar:**
  - Zamanlanmış gönderim (R52, D28).
  - Arayüzün yeniden tasarımı (D29).
  - Kullanıcının diline göre içerik (R54) ve her dilde A/B (R53): metin setleri (D30). Ayrı dalda (`dev/faz-5-bonus`) yapıldı, kullanıcı kararıyla `dev/faz-5`'e birleştirildi.
- **Akış denetimi (D31):**
  - Dört salt okunur denetim yapıldı; kullanıcı üç grubu seçti (takılma ve çökme, kullanıcı veri kaybı, canlı durum ve kapanış).
  - İncelemesinin seçilen bulguları düzeltildi.
- **Kapanış düzeltmeleri** (kullanıcının seçimiyle, önce kırmızı testle; D31):
  - Kaybolan plan ya da iptal yanıtının anahtarı değişmiş kampanyada yeniden kullanılmıyor.
  - İçerik kaydının 409'unda "Güncel hâlini yükle".
  - Açık gönder diyaloğu ve plan formu kaydedilmemiş içerikte kapalı.

**Kararlar ve kayıt yerleri**

| Karar | Kayıt yeri |
|---|---|
| Gözlem: metrics ve loglar | D25 |
| Dayanıklılık testleri ve `make chaos`; provider-down adımında enjekte hatalar kapalı | D26 ve revizyonu |
| Tarayıcı E2E | D27 |
| Zamanlanmış gönderim | D28, D8 revizyonu |
| Arayüz düzeni ve görsel sistem | D29 |
| Metin setleri, dil ve A/B; md5 bölmesi kalır, R53'ün "≤ %2" ölçütü D30'a göre revize | D30, R53 |
| Akış denetimi ve kod incelemeleri | D31; D7 ve D13 revizyonları |
| Hız sınırı: kesin damgalar, iki tarafın tepesi, worker temposu, ortak zaman referansı | D2, D24 revizyonları |
| Refusal fallback varsayılan kapalı | D20 revizyonu |
| LLM'e istemci başına hız sınırı (api'nin saatiyle, D9 istisnası) | D19, D9 revizyonları |
| D18 sandbox kapalı kalır; imaj taraması | D18 revizyonu |
| Mac uykusundaki saat sıçraması düzeltilmeyecek, yalnızca gözlem | Bu kayıt |

**Kanıtlar** (kapanış kodu `db1edd7`; aksi yazılmadıkça)

----
| R53 | açık → tamam | TestABSplitsEachLanguage, api languages testleri, send-flow.spec (kol payları) |
| R54 | açık → tamam | TestEnglishRecipientsGetTheEnglishSet, sets_test, api languages testleri. "Desteklenmeyen dil → tr" yapısal (seed'de üçüncü dil yok) |
| R57 | açık → tamam | sample-brief.e2e.ts; CI'ın browser test işi (46667217020) |
| R61 | açık → tamam | TestOnlyTheAnthropicSDKIsAnLLMClient |

**Açık kalanlar**

- **Faz 6 (teslim):**
  - R46 README'nin tamamı: mimari özeti, yapılmayanlar listesi, 5. satırdaki "iskelet", terim birliği, R36f sınırlaması, CI iş listesinde e2e.
  - R47 DECISIONS gözden geçirmesi: auditor'ün bulduğu kaymalar (architecture'da R28d ve S15 cümleleri ile README bölümü; D30'daki eski "%2"; D24'teki "R15a–c Faz 5").
  - R48b ve R50: oturum kayıtlarının dışa aktarımı.
  - R49c, R51.
- **Gereksinim boşlukları:** R36a (imajlarda gizli bilgi taraması), R39a ve R39b'nin iki testi, R40c (jsonx kapsamı), R52 (±5 sn ölçümü).
- **Bilerek açık bırakılan inceleme bulguları:**
  - D31: denetimin 4. grubu, denetim incelemesinin düşükleri, kapanış incelemesinin üç düşüğü.
  - D29 ve D30'un seçilmeyen maddeleri.
  - M3 ve M4 incelemelerinin seçilmeyen düşükleri:
    - /llm-calls sınırsız;
    - smoke-live'ın JSON hata kodu ve portu;
    - en az yetki (smoke-live'da migrator, Trivy root);
    - AI kayıtları panelinin kendini yenilememesi;
    - image-scan'in SIGINT temizliği;
    - Idempotency-Key'in eski brief'e dönüşte yenilenmesi;
    - kampanya sayfasında BRIEF_* hatasının yeri;
    - discardText'in sonuç adlarına testsiz bağlı olması.
- **Gözlemler:**
  - 2026-12-01 01:25–01:35'te Mac kapağı kapandı, 9 dk 45 sn uyudu. Uyanınca DB saati ileri atladı, Go'nun monoton saati atlamadı. Kanal başına 1 sn'de 181 istek gitti ve 67 mesaj `failed(exhausted)` oldu. Kullanıcı kararı: düzeltilmeyecek.
  - 2026-12-01 07:24'te disk doldu ve Docker VM çöktü. Kullanıcı onayıyla önbellekler temizlendi.
- **Dallar:** `dev/faz-5`'in master'a alınışı kullanıcı kararı. `faz-4` adında hem dal hem tag var (komutlarda tam ref).

**Dışa aktarılacak oturumlar** (`ai-session-export`, kullanıcı başlatır): Faz 5'in bu oturumu (M0–M5, bonuslar, denetim ve kapanış), önceki fazların oturumları.
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; grep -n -iE \"revizyon \\(.*(inceleme|denetim|bulgu|CI)\" DECISIONS.md | cut -c1-900",
 "description": "List review-driven revisions"
}
```

#### Araç sonucu

```
95:- **Revizyon (2026-11-29, bağımsız inceleme):** İlk revizyonda bağlantı hataları deneme sayılmıyor, her retry ise kiralama sayacını artırıyordu; 30 sn'lik kesintide mesajlar yaklaşık 20 sn'de `failed` oluyordu (B1). Kiralama sayacının yerini `crash_count` aldı. Zaman `app_now()`'dan okunur (B2).
130:- **Revizyon (2026-11-29, bağımsız inceleme):** Önceki metinde slotlar ayırtıldıktan sonra mesaj başına DB işi yapılıyor, havuz boyutu tanımsız kalıyordu. "En fazla 96" sınırı da sıfır gecikme dalgalanması varsayıyordu (B4). Dağıtım sırası değişti, hız 95/sn'den 90/sn'ye indi ve sınırın dayandığı varsayım açık yazıldı. Zaman `app_now()`'dan okunur (B2).
131:- **Revizyon (2026-11-30, Faz 4 M4):** Uygulamada kesinleşenler. Slot aralığı mikrosaniyeye yukarı yuvarlanır (90/sn'de 11.112 µs). Slot ayırma ifadesi kendi süresini (`clock_timestamp() - now()`) döndürür ve worker bunu beklemeden düşer: satır kilidinde bekleyen bir ifade bütün partiyi geç göndermez. Worker son slot 250 ms'ye yaklaşınca yeniden kiralar, kanal başına en fazla 128 mesaj tutar ve en fazla 64 HTTP isteği açar; gecikme kontrolü bu sınır alındıktan sonra, istekten hemen önce yapılır. İki havuz: kontrol 4 (kiralama, slot, finalizer), sonuç 16. Sağlayıcı istemcisi bağlantı sınırı koymaz ve `net/http`'nin isteği kendiliğinden yeniden göndermesini kapatır (`GetBody` boş): sağlayıcıya her varış, worker'ın kaydettiği bir denemedir.
132:- **Revizyon (2026-11-30, M4 kod incelemesi):** Parti boyu, bir kiraya sığan slot sayısıyla sınırlanır (en az 1, en fazla 64): 30 sn'lik kirada 1/sn'de 23, 2/sn'de 47. Yoksa düşük hızda ayrılan slotların bir kısmı geri verilir ve gerçek hız sınırın çok altında kalırdı (R15d). Kira sonu kontrolü (S37) geç kalıp yeni slot alan istek için de yapılır. Kiralama ifadesi kapanışta da sonuna kadar koşar; kapanış sırasında alınan mesajlar hemen bırakılır. İptal edilen bir ifade yine de commit olmuş olabilirdi; o zaman mesajlar kira dolana kadar bekler ve çökme sayacı artardı (D1).
134:- **Revizyon (2026-12-01, Faz 4 kapanış incelemesinin bulgusu):** Bir slot, istek ve ardından gelebilecek durum sorgusu (son belirsiz denemede, D4) kiranın içinde bitecekse kullanılır: iki zaman aşımı ve yazım için 1 sn. Önceden tek zaman aşımı sayılıyordu; durum sorgusu kiradan taşabilirdi. Parti boyu da buna göre: 30 sn'lik kirada 3/sn'de 56, 2/sn'de 37, 1/sn'de 18 (`TestBatchFitsTheLease`, `TestASlotLeavesRoomForTheStatusQuery`).
135:- **Revizyon (2026-12-01, Faz 5, M4 CI koşuları ve kullanıcı kararı): slotlar veritabanı saatinde, her worker'da aynı anda.**
180:- **Revizyon (2026-11-29, bağımsız inceleme):** Süresi dolan rezervasyonun geç kabulü iki kabul üretebiliyordu; kabul yazımı rezervasyon token'ıyla korundu (B6). Rastgele abonelikten çıkma token'ı yeniden oluşturulan satırda farklı bayt üretiyordu; token deterministik oldu (B7). Yalnızca sağlayıcıya dayanan senaryolar işaretlendi (B13).
220:- **Revizyon (2026-11-29, bağımsız inceleme):** Bağlantı hataları deneme sayılır (B1). Aynı anahtara farklı içerik için gelen 422 artık `failed(rejected)` değil `failed(payload_mismatch)` olur (B7). Belirsiz sonuç için tek kural yazıldı (B11). Zaman `app_now()`'dan okunur (B2).
222:- **Revizyon (2026-11-30, M4 kod incelemesi):** Belirsiz denemesi olan (ya da çökmüş) bir mesajın alıcısı izni kaldırırsa ya da adresi değişirse mesaj yeniden gönderilmez. Ama doğrudan "atlandı" da olmaz: sağlayıcıya anahtarı sorulur. Kabul edilmişse `sent`, kaydı yoksa `skipped` (`no_consent` ya da `invalid_contact`), hâlâ işleniyorsa `failed(outcome_unknown)`. Yoksa sağlayıcının kabul ettiği mesaj dashboard'da "atlandı" görünür, send-check tutmazdı (D24). Durum sorgusunda yalnızca sağlayıcının kendi `{"status":"not_found"}` yanıtı "kayıt yok" sayılır; başka her 404 belirsizdir.
223:- **Revizyon (2026-11-30, Faz 4 kapanışı):** Sağlayıcının 408'i (istek zaman aşımı) geçicidir ve yeniden denenir; kapanış incelemesine kadar kalıcı sayılıyordu (`TestClassifyFollowsD4`).
252:- **Revizyon (2026-11-29, bağımsız inceleme):** `status` ve `reason` alanları eklendi; boş olmama kuralı yalnızca `ok` için geçerli (B3).
302:- **Revizyon (2026-11-29, bağımsız inceleme):** Adım başına çağrı bütçesi eklendi; önceki hâliyle retry'lar ve onarımlar çarpılınca en kötü durumda 9 çağrı yapılabiliyordu (B14).
333:- **Revizyon (2026-11-30, Faz 4 M4):** Anlık görüntü kanal başına iki hız taşır: `sent_per_s` (son 5 sn'deki kabuller / 5) ve `requests_per_s` (`send_attempts`'ten sağlayıcı istekleri, tekrarlar dahil; deneme yanıt gelince kaydedildiği için pencere 1 sn geriden biter). Ayrıca `attempts` ve `throttled` (429 sayısı); hepsi tek ifadede okunur (R20c). Tarayıcı istemcisi her hatada kaynağı kapatıp 0,5, 1, en fazla 2 sn sonra yeniden açar ve son gördüğü sırayı unutur: sıra, kampanyanın paylaşılan akışına aittir; akış kapanıp yeniden açılınca baştan başlayabilir, ilk olay her zaman tam anlık görüntüdür.
371:- **Revizyon (2026-11-29, bağımsız inceleme):**
375:- **Revizyon (2026-11-30, M4 kod incelemesi):** Mesaj yazımları kaynak ve hedef durumlarını `internal/dispatch/state.go`'daki geçiş tablosundan alır. Sonuç yazımı (`Apply`) yalnızca bir sonuç eyleminin hedefini (gönderildi, tekrar, başarısız, atlandı) yazar, başka bir durumu reddeder. Kiralama ifadesinin durum listesi kısmi indeks için sabit metindir, o da tablodan üretilir. `TestMessageWritesFollowTheTable` her yazımı veritabanında dener.
410:- **Revizyon (2026-11-29, bağımsız inceleme):** Önceki metindeki "sahte saat" Go'daydı; ama zaman kararları SQL'de verildiği için Postgres'in saatini ilerletemezdi (B2). Tek zaman kaynağı `app_now()` oldu.
412:- **Revizyon (2026-12-01, Faz 5): istisna.** LLM üretimine istemci başına hız sınırı (D19) api sürecinin kendi saatiyle çalışır. Sınır veritabanında saklanmaz ve testleri saati dışarıdan verir; zaman sıçraması ancak bir istemcinin birkaç saniyelik hakkını değiştirir. Bunun dışındaki her zaman kararı `app_now()` ile verilir.
433:- **Revizyon (2026-11-29, bağımsız inceleme):** `Idempotency-Key` D10'da tüm veri değiştiren isteklerde, D13'te yalnızca üç istekte zorunluydu; iki karar aynı tanıma bağlandı (B11).
471:- **Revizyon (2026-12-01, Faz 5, R19f):** Seed telefonları `+90 500 0xx xx xx` bloğundadır; bunun hiçbir aboneye ait olmadığı Faz 3'te bir varsayımdı. Şimdi kaynakla doğrulandı: BTK'nın kamuya açık numaralandırma raporunda ("Numara Yönetim Sistemi Numaralandırma Raporu", rapor tarihi 30/11/2026, https://www.btk.gov.tr/s3/web-btk-site/uploads/ntsfiles/NPR.pdf; bağlantı https://btk.gov.tr/en/numbers-allocated-to-operators sayfasında) 311 mobil numara bloğu var. Önekleri 501, 505–507, 530–549, 551–555, 559, 572, 574, 575 ve 582; 500 ile başlayan blok yok, yani 500 hiçbir işletmeciye tahsis edilmemiş. Seed'in telefonları gerçek bir aboneye ulaşamaz; zaten hiçbir mesaj gerçek bir sağlayıcıya gitmez (R14d). Blok ileride tahsis edilirse bu kontrol yeniden yapılmalı.
492:- **Revizyon (2026-11-29, bağımsız inceleme):** `payload_mismatch` nedeni eklendi (B7); belirsiz sonuç D4'teki tek kurala bağlandı (B11).
527:- **Revizyon (2026-11-29, bağımsız inceleme):**
538:- **Revizyon (2026-12-01, Faz 5, M4 kod incelemesi): Arayüz aynı ilkelere uyar.**
601:- **Revizyon (2026-11-29, bağımsız inceleme):** Abonelikten çıkma token'ı deterministik oldu (B7); hız 90/sn'ye indi (B4); CTA bağlantısı eklendi (B15).
650:- **Revizyon (2026-11-29, Faz 3 uygulaması):** Bağımsız plan incelemesi dört noktayı düzeltti; çıkış durumu ölçüldü.
655:- **Revizyon (2026-11-29, Faz 3 kapanış denetimi):** Maskeleme ve `.dockerignore` iddialarının kodda tam karşılığı yoktu.
701:- **Revizyon (2026-11-29, Faz 3 denetimi):** `requirements-auditor`'ın ilk koşusu kodun bu karardan saptığı yerleri buldu; kod karara uyduruldu.
759:- **Revizyon (2026-12-01, Faz 5, R36g, planın 11. kararı ve M3 incelemesi): LLM üretimine istemci başına hız sınırı.**
792:- **Revizyon (2026-12-01, Faz 5, kullanıcı kararı):** Refusal fallback'in varsayılanı `off`. Geliştirme ortamında API key yoktu ve beta alanı gerçek API'yle hiç denenmedi. Değerlendirici kendi key'iyle çalıştırırsa ve API alanı reddederse her LLM çağrısı 400 alır, bütün LLM akışı kırılırdı; bu risk alınmadı. Kapalıyken model reddederse adım `LLM_REFUSED` ile biter (önceki alternatif). Key'i olan `LLM_REFUSAL_FALLBACK=on` ile açar ve `make smoke-live` ile dener; API alanı reddederse çıktı `LLM_REQUEST_REJECTED` gösterir ve ayarı geri almayı söyler. `TestRefusalFallbackIsOffByDefault`. Fallback kodu ve testleri (mock'un `fallback` senaryoları) yerinde kalır.
818:- **Revizyon (2026-11-30, Faz 4 M4):** mock-provider tamamlandı: anahtar başına rezervasyon (30 sn'de devralma, token'la kabul); `H(tohum, anahtar, deneme)` ile deterministik hatalar (%5 503, %3 429 ve `Retry-After: 1–3`, %1 kabulden sonra geç yanıt); 50–500 ms gecikme; kendi sınırı (kanal başına herhangi bir 1 sn'de 100; aşan istek 429, gövde kodu `rate_limited`, enjekte 429'un kodu `injected_429`, `request_log`'da ayrı sonuçlar); durum ucu (`GET /v1/messages/{key}`) ve inceleme ucu (`GET /v1/inspect`). Kayıtlar varış zamanıyla yazılır. api-smoke v4: örnek brief onay, gönder ve `completed`'a gider; demo brief binlerce mesajla gönderilir ve dashboard'un istek/sn'si örneklenir; sonda bütün seed'e gönderin süresi ölçülür (R14a); üçünde de send-check koşar (D24).
819:- **Revizyon (2026-11-30, M4 kod incelemesi):** Senaryolu testler için mock-provider'a bir ret hatası eklendi (`FaultReject`: 422 `invalid_recipient`). Yalnızca test planıyla seçilir, yüzdelerle hiç üretilmez.
845:- **Revizyon (2026-11-30, M4 kod incelemesi):** Uyarı kimliğinin değer kısmı en fazla 64 kod noktasıdır (`kod:alan:tür:değer`). Daha uzun bir değer (izleme parametreli bir bağlantı gibi) ilk 47 kod noktası, `~` ve tamamının SHA-256 özetinin 16 hanesiyle yazılır. Kimlik kararlı ve değere özgü kalır; uyarıda bağlantının tamamı gösterilir. Önceden 200 karakteri aşan kimlik onay isteğinin şemasına takılıyor, kampanya onaylanamıyordu.
882:- **Revizyon (2026-11-30, CI ve kullanıcı kararları):** Bütün seed'e (5.000 kişi, 7.035 mesaj) gönder, mesaj satırlarını isteğin içinde yazıyordu. Süre kitleyle doğrusal büyüyordu: yerel üretim derlemesinde 343–368 ms, CI'da `-race` altında 851 ms, CI'ın üretim derlemesinde 1.148 ms. Kullanıcı kararıyla asenkron genişletme seçildi (D1, D8): gönder durumu değiştirir ve kitleyi kimlik ve adres listesi olarak dondurur, mesajları worker bu listeden ekler. Gönderin işi artık kanal başına bir sorgu ve tek satırlık bir yazım; R14a'nın 500 ms'si hem `make test`'te hem api-smoke'ta (üretim derlemesi, nginx üzerinden) ölçülür. Dashboard, mesajlar oluşana kadar sayaçlar yerine "Mesajlar kuyruğa alınıyor…" der (`expanding`). Alternatif (seçilmedi): ölçümü yalnızca üretim derlemesine taşıyıp CI'da raporlamak; R14a yavaş makinede sa�
884:- **Revizyon (2026-12-01, Faz 5, kullanıcı kararı): zaman damgaları kesin anlardan.** CI'da tüm seed'e gönderimde send-check sağlayıcının kaydında bir saniyede 105 (SMS) ve 101 (e-posta) istek gördü. Sağlayıcının bellekteki kendi sınırlayıcısı ise (gerçek varış anıyla çalışır) hiçbir isteği reddetmedi. Önce ölçüldü, sonra karar verildi.
900:- **Revizyon (2026-12-01, Faz 5, M4 CI koşusu): send-check iki tarafın tepe değerini yazar.** M4'ün CI koşusunda (ce6d5c1) demo gönderiminde sağlayıcı bir saniyede 104 SMS isteği kaydetti ve kendi sınırlayıcısı 5'ini 429'la geri çevirdi (kayıp ve çift 0). Damga düzeltmesinden sonra sağlayıcının kendi 429'u ilk kez görüldü; send-check bizim tarafın tepe değerini yazmadığı için fazlalığın gönderdiğimiz anda mı yoksa yalnızca varışta mı oluştuğu o koşuda ölçülemedi. send-check artık kanal başına iki tepe yazar: `sent_1s` (isteğin worker'dan çıktığı an, `send_attempts.started_at`) ve `peak_1s` (sağlayıcıya varış); ikisi de ≤ 100 olmalı. Reddedilen bağlantı da `sent_1s`'e sayılır, yani değer yukarı doğru yanılır.
944:- **Revizyon (2026-12-01, Faz 5, M4, CI bulgusu): provider-down adımında enjekte hatalar kapalı.**
1023:- **Revizyon (2026-12-01, ikinci geçiş):** Ana akış tarayıcıda baştan sona ve hata senaryolarıyla (`[mock:uninterpretable]`, `rate_limited`, `stream_error`, `slow_stream`, `wrong_discount`) dolaşıldı. Yukarıdaki son altı satır bu geçişin kararlarıdır. code-reviewer'ın D29 bulgularından kullanıcının seçtikleri de düzeltildi: süzgeç yarışı, işaret kutularında klavye odağı, hedefi olmayan adım bağlantıları, kanal kartında "Atlandı", sınırı aşan değerin grafikte kırpılmaması, ayrı test kancası, önizlemede sunucunun değişken deseni, "1." ile başlayan brief'in başlığı, liste rolleri ve okunmayan etiketler.
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; sed -n 527,545p DECISIONS.md; echo ---; sed -n 650,660p DECISIONS.md; sed -n 701,706p DECISIONS.md; echo ---; sed -n 759,765p DECISIONS.md; echo; sed -n 1070,1086p DECISIONS.md",
 "description": "Read specific revision paragraphs"
}
```

#### Araç sonucu

```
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
---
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
- **Revizyon (2026-11-29, Faz 3 denetimi):** `requirements-auditor`'ın ilk koşusu kodun bu karardan saptığı yerleri buldu; kod karara uyduruldu.
  - Seed olasılıkları kayan noktalıydı; tamsayı yüzdeye çevrildi (seed sürümü 2). Altın digest darwin/arm64, linux/arm64 ve emülasyonlu linux/amd64'te aynı çıktı.
  - docs-check, `make test` içinde DECISIONS.md'yi görmüyordu: dosya test imajında yoktu ve eksik dosya sessizce atlanıyordu. Artık imajda; zorunlu doküman eksikse kontrol hata verir. Çok hedefli `make` satırlarında her hedef denetlenir.
  - commit-gate, zaman aşımında ve JSON ayrıştırıcı yokken commit'i geçiriyordu. Artık yavaş adımlar 1.100 sn'lik tek bir bütçeyi paylaşır; süre dolarsa ya da girdi okunamazsa commit engellenir. Karar yolları `TestCommitGate` ile sınanır.
  - pgx, URL'de olmayan ayarları `PG*` ortam değişkenlerinden okuyordu; bu ayarlar artık sıfırlanır (`TestConfigIgnoresPGEnvironment`).
  - Yeni testler: R19c (kaydırmadan sonra örnek brief aynı kitleyi bulur), R23b (DB geri gelince readiness kendiliğinden 200'e döner), `.gitignore`'un `.env` dosyalarını dışarıda tutması.
---
- **Revizyon (2026-12-01, Faz 5, R36g, planın 11. kararı ve M3 incelemesi): LLM üretimine istemci başına hız sınırı.**
  - **Ne:** `POST /segment` ve `POST /content`, istemci başına ortalama dakikada `LLM_RATE_PER_MINUTE` (10) üretim ve art arda en fazla aynı sayı. Aşan istek 429 `RATE_LIMITED` alır, `Retry-After` başlığı ve `params.retry_after` (sn) beklemeyi söyler; arayüz Türkçe bekleme mesajı gösterir ve bekleme süresini saniye saniye geri sayar. Beklerken "Tekrar dene" göstermez (yine reddedilirdi); süre bitince mesajı kutusuyla birlikte kaldırır. Ekran okuyucu mesajı ilk hâliyle bir kez duyar, saniyeler yalnızca görünür. Yanıtta bekleme yoksa "biraz sonra" der (M4: ekranda kalan sabit "4 sn sonra" kısa sürede yanlış olur).
  - **Nasıl:** api sürecinin belleğinde, istemci başına GCRA: her dakika/N'de bir hak, N'lik kova. İlk dakikada en fazla 2N−1 istek geçebilir; ortalama N'dir. Modele hiç ulaşmayan istek (eski sürüm, süren üretim, olmayan kampanya) hakkını geri alır: runner'ın çağrı sayacı istek bağlamında tutulur. Boştaki istemciler dakikada bir temizlenir.
  - **İstemci kimliği:** nginx'in `X-Real-IP`'si, yalnızca istek nginx'ten (compose'da `web` adının çözüldüğü adres) geldiyse kullanılır. nginx başlığı tarayıcının gönderdiğiyle ezer; başka bir eşten gelen başlık yok sayılır, sınır eşin adresiyle sayılır.
  - **Saat:** Sürecin kendi saati (`time.Now`); sınır saklanmadığı için D9'un veritabanı saati burada rol oynamaz (D9'daki istisna).
  - **Alternatifler (seçilmedi):** Kampanya başına sınır (üretim kirası zaten aynı anda tek üretim sağlar, ama çok kampanyayla döngüyü durdurmaz); veritabanında paylaşılan sınırlayıcı (birden çok api replikasında doğru olur, ama her üretime bir yazım ekler); nginx `limit_req` (yapılandırmada kalır ve Türkçe hata zarfıyla yanıt veremez).
  - **Bedel:** Docker NAT'ının arkasında bütün tarayıcılar tek istemci sayılır; api-smoke (7 üretim) ve smoke-live (2) aynı kovayı paylaşır. Birden çok api replikasında her biri ayrı N verir.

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
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/.claude/projects/-Users-<kullanici>-Desktop-case-study-claude/; ls -la *.jsonl | head; f=5e0b3c44-c337-419f-84a1-1c1c5db697b2.jsonl; grep -o -iE '\\| *(orta|düşük|yüksek|medium|low|high) *\\|[^|]{0,300}\\|' $f | sort -u | wc -l",
 "description": "Count finding rows in transcript"
}
```

#### Araç sonucu

```
-rw-------@ 1 <kullanici>  staff   80555516 Dec  1 06:17 3fdb5f4e-ab1f-4b7e-940c-0560966e27d0.jsonl
-rw-------@ 1 <kullanici>  staff  133959826 Dec  1 18:51 5e0b3c44-c337-419f-84a1-1c1c5db697b2.jsonl
-rw-------@ 1 <kullanici>  staff   67712502 Nov 30 19:34 9f2a047a-4c4f-4d79-b5b5-c4220ab3fd15.jsonl
-rw-------@ 1 <kullanici>  staff   80555516 Dec  1 06:18 cbc8f31a-5b88-4505-90e0-c00a1584a86f.jsonl
     272
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/.claude/projects/-Users-<kullanici>-Desktop-case-study-claude/; f=5e0b3c44-c337-419f-84a1-1c1c5db697b2.jsonl; grep -o -iE '\\| *(orta|düşük|yüksek|medium|low|high) *\\|[^|]{0,260}\\|' $f | sort -u | cut -c1-280 | sed 's/\\\\n/ /g' | head -150",
 "description": "Show finding rows from transcript"
}
```

#### Araç sonucu

```
| Düşük | Adım başına en fazla 5 çağrı; retry ve onarım aynı bütçeden |
| Düşük | CampaignListView.vue:92-95 |
| Düşük | CampaignSummary.vue:49-50 |
| Düşük | CampaignView.vue:136-139, :202-203 |
| Düşük | CampaignView.vue:285-294; LanguageToggle ve ABToggle |
| Düşük | ContentEditor.vue:62-65, :95-101; text/count.ts:56-69 |
| Düşük | ContentPanel.vue:195-204; campaign.ts:233-242 |
| Düşük | Doğru |
| Düşük | Geçişler diyagrama ve D8'e eklendi |
| Düşük | NewCampaignView.vue:167 |
| Düşük | Orta (Redis kalıcılığı ve yapılandırması) |
| Düşük | Orta (Redis kalıcılığı) |
| Düşük | RecipientPreview.vue:34-49 |
| Düşük | Satırlara \"yalnızca idempotent sağlayıcıyla\" notu; aynı durumdaki S39 da işaretlendi |
| Düşük | SegmentValueForm.vue:79-98; errors.ts:105-108 |
| Düşük | SendDashboard.vue:113, :293, ~422 |
| Düşük | SendDashboard.vue:23-38; api/live.ts |
| Düşük | Tek tanım (D10 ve D13); tek belirsiz sonuç kuralı (D4) |
| Düşük | Transaction geri alınır ve 409 döner |
| Düşük | `PUT /api/campaigns/{id}/segment` (`If-Match`); brief değişikliği kampanya sürümünü artırır |
| Düşük | `api/content.go:63-95` |
| Düşük | `api/ratelimit.go:115-128` |
| Düşük | `api/respond.go:87-101`, `campaign/service.go:294` |
| Düşük | `backend/internal/api/*`, `backend/internal/db/db.go` |
| Düşük | `backend/internal/api/api.go:98` |
| Düşük | `backend/internal/api/campaigns.go:403-411` |
| Düşük | `backend/internal/api/gate.go:20` |
| Düşük | `backend/internal/api/respond.go:35-37` |
| Düşük | `backend/internal/api/schedule.go:40,85`, `backend/internal/campaign/schedule.go:79-100`, `web/src/stores/campaign.ts:313` |
| Düşük | `backend/internal/campaign/llmcalls.go:53-68` |
| Düşük | `backend/internal/campaign/schedule.go:40` ve `97-100` |
| Düşük | `backend/internal/campaign/service.go:347-349`, `backend/internal/api/campaigns.go:251` |
| Düşük | `backend/internal/idem/idem.go:55-76` |
| Düşük | `campaign/content.go:180` |
| Düşük | `campaign/content_repo.go:40-41` |
| Düşük | `campaign/content_repo.go:69-74`, `campaign/content.go:375` |
| Düşük | `campaign/expand.go:32-46`; `worker/run.go:40-48` |
| Düşük | `campaign/expand.go` → `dispatch/enqueue.go:59-71` |
| Düşük | `campaign/generate.go:66-104` |
| Düşük | `campaign/schedule.go:117`; `cmd/scc/main.go:152` |
| Düşük | `campaign/schedule.go:118-119, 159-161`; `worker/run.go:57-64` |
| Düşük | `campaign/schedule.go:148-201`; `approve.go:313-347` |
| Düşük | `campaigns.cta_url`: isteğe bağlı, yalnızca `https`, yalnızca e-postada; R12b uyarısı üretmez |
| Düşük | `content/sets.go:77-84`, `:168` |
| Düşük | `content/template.go:111-124` |
| Düşük | `dispatch/dispatcher.go:111, 198` |
| Düşük | `dispatch/dispatcher.go:355` |
| Düşük | `dispatch/dispatcher.go:387-397, 412-418` |
| Düşük | `dispatch/enqueue.go:66` |
| Düşük | `dispatch/queue.go:45`; `dispatcher.go:422-427, 137-142`; `dispatch/resolve.go:22-23` |
| Düşük | `docs/api.md:20`, DECISIONS D10 ve D13 |
| Düşük | `llm/stream.go:209-215` |
| Düşük | `metrics/metrics.go:163-169` |
| Düşük | `mockprovider/mockprovider.go:409-410` |
| Düşük | campaign.ts:276-289; SendDialog.vue:47-58 |
| Düşük | errors.ts:79 |
| Düşük | i18n/tr.ts:139, :162; i18n/errors.ts:101-108; SendDashboard.vue:89, :99 |
| Orta | ApprovalPanel.vue:132; ContentEditor.vue:281; SendDialog.vue:98-102; SchedulePanel.vue:66-78; campaign.ts:279 |
| Orta | Bütün kampanya sayfası (`onBeforeRouteLeave` ya da `beforeunload` hiç yok); ContentEditor.vue:132-138 |
| Orta | CampaignView.vue:102-104 |
| Orta | Doğru |
| Orta | Doğru; §10'da \"karşılanıyor\" dediğim bir satır aslında açık |
| Orta | Geri dönüş sırası §6'da; render kontrolü onay koşulunda |
| Orta | Her değişiklik `campaigns.version`'ı artırır; onay ve gönder bu sürümle CAS yapar; kanal seti onaya yazılır |
| Orta | Kabul yazımı rezervasyon token'ıyla korunur; geç kabul atılır ve 409 döner |
| Orta | SchedulePanel.vue:39; ApprovalPanel.vue:34-43, :185; SegmentPanel.vue:31-32 |
| Orta | SegmentPanel.vue:24, :73-89, :31, :209-218; ContentPanel.vue:55-61; campaign.ts:67 |
| Orta | `backend/internal/httpx/httpx.go:61-65`, `backend/internal/api/campaigns.go:311`, `backend/cmd/scc/main.go:102-110`, `backend/internal/campaign/generate.go:25` |
| Orta | `backend/internal/live/live.go:258-266`, `backend/internal/api/campaigns.go:398-414`, `web/src/components/SendDashboard.vue:167` |
| Orta | `content/facts.go:143-146` (number), `:208-222` (normNumber), `:255-259` (amountPre) |
| Orta | `content/template.go:143-147`, `content/content.go:121-124`, `content/sets.go:166-170`, `campaign/repo.go:337-348` |
| Orta | `dispatch/dispatcher.go:158,209,383`; `campaign/expand.go:53`; `campaign/schedule.go:118,149`; `campaign/finalize.go:24`; `db/db.go:93-103` |
| Orta | `dispatch/dispatcher.go:163-166, 175-183, 115-117`; `dispatch/queue.go:82-90` |
| Orta | `segment/compile.go:49-80`, `worker/run.go:50-57`, `worker/run.go:85-95` |
| Orta | İzin ve render slottan önce ve toplu; slot ile HTTP arasında DB işi yok. Hız 90/sn; sınırın formülü ve varsayımı açık. Havuz boyutu ve slot kaçırma metriği |
| Yüksek | components/ContentPanel.vue:98, :222 |
| Yüksek | stores/campaign.ts:65-85, views/CampaignView.vue:155-159 |
| düşük | (takılma; listede değil) |
| düşük | 1 (R8b, R8e) |
| düşük | 1 (Y4) |
| düşük | 1 (Y4), R36b |
| düşük | 1 / önizleme tutarlılığı |
| düşük | 1 |
| düşük | 1 · R1, Y4 |
| düşük | 2 · CLAUDE.md \"bütün SQL parametreli\" |
| düşük | 3 (R25) |
| düşük | 3 (R3c, R31) |
| düşük | 3 (R7c, D23) |
| düşük | 3 (UI) |
| düşük | 3 / R10f |
| düşük | 3 |
| düşük | 3, R32d |
| düşük | 3/zaman |
| düşük | 4 (D4), olası |
| düşük | 4 (R13, R8d) |
| düşük | 4 (R39b) |
| düşük | 4 |
| düşük | 4 · D9 |
| düşük | 5 (D9) |
| düşük | 5 (R36g) |
| düşük | 5 |
| düşük | 6 (R26f, Y24) |
| düşük | 6 (R36e, D31) |
| düşük | 6 / ek |
| düşük | 6, olası |
| düşük | 7 (D13, R33a, R17c) |
| düşük | 7 (D4 ile D24 çelişkisi) |
| düşük | 7 (R26f) |
| düşük | 7 (R33c) |
| düşük | 7 (R3c) |
| düşük | 7 (R43e) |
| düşük | 7 (R43e, R39b) |
| düşük | 7 (R4a, R43e) |
| düşük | 7 (eksik test) / 5 |
| düşük | 7 (eksik test) |
| düşük | 7 (gevşek assert) |
| düşük | 7 (kanıt kalitesi) |
| düşük | 7 (olası flaky) |
| düşük | 7 (zayıf assert) |
| düşük | 7 |
| düşük | Arayüz testleri zayıf: kilit testi hiç düğme bulmasa da geçiyor; toplam testi alan karışıklığını yakalamıyor; gönderin aynı anahtarla yeniden denenmesi sınanmıyor. |
| düşük | Bakım; D2, D25 |
| düşük | Bayat durum |
| düşük | Bazı testler zamanlamayı `time.Sleep` ile kuruyor. Mock'un 1 sn'lik sınır testi ve R14a'nın 500 ms ölçümü bilerek böyle; worker testindeki iki uyku ise koşul beklemesine çevrilebilir. |
| düşük | Başlık uç durumu |
| düşük | Bitti tanımı (R47) |
| düşük | Biçim tutarlılığı |
| düşük | D2 |
| düşük | D2, R15d |
| düşük | D25 metrik doğruluğu (olası) |
| düşük | D25 semantiği |
| düşük | D28 (kapsam dışı madde) |
| düşük | D28 zaman |
| düşük | D30 (arayüz) |
| düşük | Doküman doğruluğu; D2 |
| düşük | Durum sorgusu her 404'ü \"kayıt yok\" sayıyor ([client.go:168](backend/internal/provider/client.go:168)). |
| düşük | Ekran yorumu / doküman uyumu |
| düşük | Eksik testler: aynı anahtar farklı `If-Match`'le gelince 422; worker'da 400/422'nin tek denemede bitmesi; `render_limit` yazımı. |
| düşük | En az yetki |
| düşük | Geç kalıp yeni slot alan mesajda kira sonu kontrolü yok ([dispatcher.go:204](backend/internal/dispatch/dispatcher.go:204)). |
| düşük | Gövdenin şemadaki 5.000 sınırı NFC'den önce uygulanıyor |
| düşük | Hız sınırı 1–2/sn'ye düşürülürse 64'lük parti 30 sn'lik kiraya sığmıyor; gerçek hız sınırın %40–78'inde kalıyor. |
| düşük | Kapanışta iptal edilen kiralama ifadesi veritabanında yine de commit olmuş olabilir. O zaman mesajlar 30 sn bekler ve çökme sayaçları artar. |
| düşük | Kapanışta ya da yazma hatasında iptal `INTERNAL` dönüyor ve ERROR seviyesinde loglanıyor |
| düşük | Klavye odağı |
| düşük | Liste dışı (R10g) |
| düşük | Madde 7: zayıf ya da boş assert |
| düşük | Madde 7; D2, D25 |
| düşük | Makefile `$(CAMPAIGN)` değerini kabukta çift tırnağın içine yapıştırıyor. Değeri kullanıcı kendisi yazdığı için pratik risk yok. |
| düşük | Metin doğruluğu (olası, eskiden de var olabilir) |
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/.claude/projects/-Users-<kullanici>-Desktop-case-study-claude/; f=5e0b3c44-c337-419f-84a1-1c1c5db697b2.jsonl; grep -o -E '\\| *#?[0-9]{1,2} *\\| *(Orta|Düşük|Yüksek|orta|düşük|yüksek)[^\\\\]{0,420}' $f | sort -u | cut -c1-430 | head -120",
 "description": "Extract numbered finding rows with text"
}
```

#### Araç sonucu

```
| 1 | Orta | `backend/internal/live/live.go:258-266`, `backend/internal/api/campaigns.go:398-414`, `web/src/components/SendDashboard.vue:167` | Akış açıkken veritabanı düşerse hub hatayı yalnızca loglar. Akışa olay gitmez, ping sürer. | `make chaos STEP=db-down`: Postgres 20 sn durur. Dashboard bu sürede 
| 1 | Orta | `content/template.go:143-147`, `content/content.go:121-124`, `content/sets.go:166-170`, `campaign/repo.go:337-348` | İçerik sorunlarına üst sınır yok. Her bilinmeyen `{{x}}` ayrı bir `UNKNOWN_VARIABLE` sorunu oluyor; segmentteki 20'lik sınır (`jsonx.MaxIssues`) burada yok. | Model ya da PUT, gövdeye binlerce `{{x}}` yazar. Binlerce sorun `llm_calls.validation_errors`'a, onarım istemine, `draft_discarded
| 1 | Orta | `dispatch/dispatcher.go:158,209,383`; `campaign/expand.go:53`; `campaign/schedule.go:118,149`; `campaign/finalize.go:24`; `db/db.go:93-103` | Worker'ın DB çağrılarında süre sınırı yok (yalnızca Lease'te 5 sn var); havuzda `statement_timeout` da yok | DB yanıt vermeden bağlantıyı açık tutar (`docker pause postgres` ya da paketleri düşüren bir ağ). Prepare/Reserve takılır ve kanal döngüsü du
| 1 | Yüksek | stores/campaign.ts:65-85, views/CampaignView.vue:155-159 | `load()` id değişince `detail`'i temizlemiyor. Yeni sayfa, yanıt gelene kadar önceki kampanyayı gösteriyor ve onun düğmelerini çalıştırıyor. | A açılır, listeye dönülür, B açılır (ya da 
| 1 | orta (olası) | 4 · R4c, R14c, D11, D24 | ~/Desktop/case_study_claude/backend/internal/campaign/expand.go:74 | Genişletme, olay penceresini `send_started_at`'e sabitliyor. migrate-seed ise her başlatmada olay zamanlarını kaydırıyor. 202 ile genişletme arasında yığın yeniden başlarsa kuyruğa alınan kitle, sayılan ve onaylanan kitleden farklı olur |
| 1 | orta | 4 (R12c, R13g, D22) | ~/Desktop/case_study_claude/backend/internal/api/campaigns.go:83 | `acks` öğeleri en fazla 200 kod noktası, liste en fazla 100 öğe olabiliyor. Uyarı kimliği ise sınırsız uzunlukta (`kod:alan:url:<tam URL>`); uzun bağlantılı ya da çok uyarılı içerik onaylanamıyor |
| 1 | orta | 4 (R33, D13) | web/src/stores/campaign.ts:327, 344 | Planla ve iptal sürümü artırmıyor. Yanıtı kaybolan bir isteğin Idempotency-Key'i kalıyor ve aynı plan anı yeniden seçilince eski anahtarla tekrar gidiyor. Sunucu eski yanıtı tekrar dönüyor, işlem sessizce yapılmıyor. |
| 1 | orta | 4 (R33c, D13, S7) | ~/Desktop/case_study_claude/web/src/components/SegmentPanel.vue:96-100, 212-219 | VERSION_CONFLICT'ten sonra 
| 1 | orta | 4 (R7d, R39c, D13) | ~/Desktop/case_study_claude/web/src/components/ContentPanel.vue:116 | İçerikteki 
| 1 | orta | 4 / R8d | web/src/views/CampaignView.vue:274-278, web/src/components/ContentPanel.vue:235 | Dil seçeneği, kaydedilmemiş düzenleme varken de değiştirilebiliyor; değişince düzenleyici yeniden kuruluyor ve düzenleme sessizce kayboluyor |
| 1 | orta | 5 · R26b, D20 | ~/Desktop/case_study_claude/backend/internal/llm/runner.go:405, 419 (kullanım 272-278) | `retry-after` 60 sn ile kırpılıyor; sunucu daha uzun süre isterse istek erken yeniden deneniyor |
| 1 | orta | 7 (R36g, R43e) | ~/Desktop/case_study_claude/backend/internal/api/ratelimit_test.go:33-36 | Retry-After için 1–60 arası her değer kabul ediliyor; beklenen değer tam 30. Beklemeden sonra yeniden izin verilmesi, POST /content'in sınırlanması ve haritanın temizliği test edilmiyor |
| 1 | orta | D25/D12, metrik doğruluğu | backend/internal/dispatch/prepare.go:186-194, dispatcher.go:151-156 | Skip yazımı commit olduktan sonra render_limit ya da render yazımı hata verirse `ended` kaybolur; commit olmuş skip'ler sayılmaz |
| 1 | orta | Liste dışı (R36b) | ~/Desktop/case_study_claude/backend/internal/campaign/service.go:399-407 ve ~/Desktop/case_study_claude/backend/internal/migrations/00003_campaigns_and_queue.sql:24 | `HTTPS://…` biçimindeki CTA doğrulamayı geçiyor, DB CHECK'e takılıyor ve 500 INTERNAL dönüyor |
| 1 | orta | Madde 7 (eksik test); R15a–b, R37c, Y10, D2 | ~/Desktop/case_study_claude/DECISIONS.md:133, ~/Desktop/case_study_claude/backend/internal/dispatch/dispatcher.go:202-203 ve 232-233 | Yerel GCRA yalnızca aynı worker'ın kendi partileriyle örtüşmesini görür. İki worker'da ise bir worker'ın partisinden sonra her zaman öbür worker'ın partisi gelir, bu yüzden yavaş yanıtın 
| 1 | orta | R53 (gereksinim), D30 | backend/internal/dispatch/enqueue.go:62-63 | md5 tek/çift bölmesi R53'ün 
| 1 | orta | Regresyon / bayat durum | web/src/views/CampaignView.vue:74-83, web/src/components/SegmentPanel.vue:247-255 | Hatadaki 
| 1 | orta | [runner.go:405](backend/internal/llm/runner.go:405), kullanımı [:277](backend/internal/llm/runner.go:277) | `retry-after` 60 sn'ye kırpılıyor. Sunucu 90 sn isterse ikinci çağrı 61. saniyede gidiyor; bu, D20'deki 
| 1 | orta | ek (dayanıklılık) | backend/internal/worker/run.go:101,106-113; backend/internal/campaign/expand.go:36-52; backend/internal/campaign/schedule.go:135-146 | Panik tur başına yakalanıyor, kampanya başına değil. Panik yapan kampanya backoff'a girmiyor ve arkasındakilerin hepsi aç kalıyor |
| 1 | orta | regresyon / bayat durum | web/src/views/CampaignListView.vue:21-24, 32-48 | Süzgeç değişince sürmekte olan yanıt iptal edilmiyor, `next` sıfırlanmıyor; eski süzgecin sonucu yeni süzgecin altında görünebiliyor |
| 1 | orta | İçerikte 
| 1 | orta | İçerikte uzun bir bağlantı varsa uyarı kimliği 200 karakteri aşıyor ([warnings.go:75](backend/internal/content/warnings.go:75)). Onay isteği şemaya takılıyor ([campaigns.go:83](backend/internal/api/campaigns.go:83)), kampanya hiç onaylanamıyor. | Kimliğin değer kısmı uzunsa sabit uzunlukta bir özete çevrilir. |
| 1 | yüksek | 4 (D28 gereksinimi) | backend/internal/campaign/repo.go:161-164, approve.go:279-283, web/src/components/SendDashboard.vue:43-48, SchedulePanel.vue:84 | Başlayamayan planın `send_at` ve `schedule_failure` değerleri sonradan da kalıyor. Kampanya hemen gönderilirse dashboard sahte bir gecikme gösteriyor; yeniden onaydan sonra eski hata yazısı tekrar çıkıyor |
| 1 | yüksek | 7 / CI | ~/Desktop/case_study_claude/scripts/e2e.sh:25,32 + ~/Desktop/case_study_claude/.github/workflows/ci.yml:98 | CI'da `E2E_ARTIFACTS: e2e-artifacts` göreli; `-v 
| 10 | Düşük | `backend/internal/campaign/schedule.go:40` ve `97-100` | `Schedule` anı saniyeye kırpar, `Unschedule` gelen anı kırpmaz. | API'yi doğrudan kullanan biri iptali `…:00.500Z` ile gönderirse 
| 10 | Düşük | `campaign/content_repo.go:40-41` | Sınır `char_length` ile ham değer üzerinden ölçülüyor; render ise NFC yapıyor. NFC bazı karakterleri uzatır (dışlamalı birleşimler). | Böyle bir ad `Check`'ten geçer, gönderimde sınırı aşınca geri dönüş metnine ya da `render_limit`'e düşer. Seed Türkçe olduğu için pratikte görülmez. | Olası | Yeni |
| 10 | Düşük | `dispatch/enqueue.go:66` | `JOIN users` iç birleşim: dondurulan listedeki silinmiş kullanıcı sessizce düşer, 202'deki `queued` sayısı oluşan mesajla tutmaz | FK ve yetkiler silmeyi pratikte engelliyor | Kod okundu | Yeni, pratikte etkisiz |
| 10 | Düşük | i18n/tr.ts:139, :162; i18n/errors.ts:101-108; SendDashboard.vue:89, :99 | Set adları ekranlar arasında farklı. Sekmede 
| 10 | düşük | 1 (R8b, R8e) | ~/Desktop/case_study_claude/web/src/text/count.ts:76 | Yer tutucu regex'inde JS `
| 10 | düşük | 1 / önizleme tutarlılığı | web/src/components/LiveDraft.vue:11, 19 | Değişken deseni JS'in `
| 10 | düşük | 5 | ~/Desktop/case_study_claude/backend/internal/dispatch/dispatcher.go:316-331 | Sonuç yazımı tekrar denenirken `time.Sleep` ve yerel saat kullanılıyor |
| 10 | düşük | 7 (D13, R33a, R17c) | ~/Desktop/case_study_claude/backend/internal/api/approve_test.go:205-218 ve ~/Desktop/case_study_claude/backend/internal/worker/worker_test.go | Eksik testler: aynı anahtar ama farklı If-Match → 422; worker düzeyinde 400/422'nin tek denemede biter mi; `render_limit` yazımı |
| 10 | düşük | 7 | ~/Desktop/case_study_claude/backend/internal/policy/verify_test.go:35-41 | e2e adımının kendi FAIL yolu ve 
| 10 | düşük | 7 | backend/internal/llm/stream_test.go:266-268 | Golden istek yalnızca `sets:[
| 10 | düşük | D2 | backend/internal/metrics/metrics.go:163-175; cmd/scc/main.go:165; testkit/full.go:201 | Kuyruk gauge'ları control havuzunda (compose'da 4, testte 2 bağlantı) bütün `messages` tablosunu tarıyor; scrape, kiralama ve slot sorgularıyla yarışıyor |
| 10 | düşük | D28 zaman | web/src/components/ApprovalPanel.vue:149 | Onay zamanı tarayıcının saat diliminde gösteriliyor; planlı durumda da görünüyor (
| 10 | düşük | Eksik testler: aynı anahtar farklı `If-Match`'le gelince 422; worker'da 400/422'nin tek denemede bitmesi; `render_limit` yazımı. | Üç test eklenir. |
| 10 | düşük | Klavye odağı | web/src/views/CampaignView.vue:80-83; web/src/components/CampaignSummary.vue:113-122 | Brief açılınca odak textarea'ya geçmiyor; `aria-disabled` 
| 10 | düşük | R28f | ~/Desktop/case_study_claude/scripts/smoke-live.sh:13, 66-75, 85-88 | İçerik isteği akış başlamadan JSON hatayla dönerse (429, 409) hata kodu boş basılıyor ve sondaki ipucu yanıltıcı. `.env`'deki WEB_PORT okunmuyor |
| 10 | düşük | Yer tutucudaki boşluk kümesi JS ile Go'da farklı; arayüz sayacı metni kırpmıyor; parça bilgisi altbilgisiz hesaplanıyor | Kümeyi eşitle, kanonik metinde say; ortak vektör |
| 10 | düşük | [SegmentPanel.vue:31](web/src/components/SegmentPanel.vue:31) | 
| 10 | düşük | ek (bellek) | backend/internal/campaign/backoff.go:53-73 | Hiç başarılı olmayan kampanyanın kaydı haritadan hiç silinmiyor |
| 10 | düşük | erişilebilirlik | ~/Desktop/case_study_claude/web/src/components/ErrorBanner.vue:44-50 | `role=
| 10 | düşük | liste dışı · R39a/f | ~/Desktop/case_study_claude/web/src/components/SegmentPanel.vue:31-32, 111-117 | 
| 11 | Düşük | `backend/internal/idem/idem.go:55-76` | Anahtarı alma (INSERT) çakıştıktan sonraki SELECT'ten önce temizlik satırı silerse `ErrNoRows` 500'e döner. | Yalnızca 24 saat sınırında aynı anahtarla gelen tekrarda olur. Çok düşük olasılık. | Olası | Yarış yeni. 24 saat sonra ikinci etki D13'te bedel. |
| 11 | Düşük | `content/template.go:111-124` | Değerdeki satır sonu konuya taşınıyor. | `first_name`'de `
| 11 | Düşük | `mockprovider/mockprovider.go:409-410` | Durum ucu, süresi dolmuş (devralınabilir) rezervasyonu da 
| 11 | Düşük | errors.ts:79 | UNKNOWN_VARIABLE metni 
| 11 | düşük (olası) | 4 (R33a, S1) | ~/Desktop/case_study_claude/web/src/views/NewCampaignView.vue:30-33 | Düzenleyip geri almak da anahtarı sıfırlıyor; yanıtı kaybolmuş bir oluşturmadan sonra ikinci bir taslak açılabiliyor. |
| 11 | düşük | 1 (Y4) | ~/Desktop/case_study_claude/backend/internal/content/schema.go:20 | Gövdenin `maxLength: 5000` sınırı NFC'den önce, ham kod noktasıyla uygulanıyor. |
| 11 | düşük | 3 | backend/internal/campaign/content.go:170 | `res.Value.(content.Set)` tip dönüşümü ok kontrolü olmadan yapılıyor (olası) |
| 11 | düşük | 4 | backend/internal/campaign/schedule.go:40-47 | Zaman kontrolü sürüm ve durum kontrolünden önce yapılıyor; hata sırası tutarsız |
| 11 | düşük | 6 / ek | backend/internal/dispatch/dispatcher.go:185-196, 204-213 | Normal kapanışta 
| 11 | düşük | 7 (R43e) | worker_test.go:183; provider_test.go:146, 239; approve_test.go:386-394 (hepsi ~/Desktop/case_study_claude/backend/internal altında) | Zamanlama `time.Sleep` ya da duvar saatiyle kuruluyor |
| 11 | düşük | 7 (kanıt kalitesi) | backend/internal/policy/scenarios_test.go:58 | Doc comment'te herhangi bir S kimliğinin geçmesi yetiyor (
| 11 | düşük | 7 | ~/Desktop/case_study_claude/web/tsconfig.json:16 | `web/e2e/*.ts` vue-tsc'ye dahil değil; Playwright de tip kontrolü yapmıyor, yani testin tip hatası hiçbir yerde yakalanmaz (ESLint dosyayı görüyor) |
| 11 | düşük | Bazı testler zamanlamayı `time.Sleep` ile kuruyor. Mock'un 1 sn'lik sınır testi ve R14a'nın 500 ms ölçümü bilerek böyle; worker testindeki iki uyku ise koşul beklemesine çevrilebilir. | O iki uyku koşul beklemesine çevrilir. |
| 11 | düşük | En az yetki | smoke-live.sh:20; ~/Desktop/case_study_claude/scripts/image-scan.sh:40-41 | psql süper kullanıcı `scc_migrator` ile bağlanıyor. Trivy root olarak, varsayılan Linux yetenekleriyle (capabilities) ve iki geçişte de ağ açıkken koşuyor |
| 11 | düşük | Gövdenin şemadaki 5.000 sınırı NFC'den önce uygulanıyor | Şema tavanını yükselt, 5.000'i Check'e bırak |
| 11 | düşük | Madde 7: zayıf ya da boş assert | web/src/__tests__/redesign.spec.ts:61, 85, 89, 222, 268-278; web/src/__tests__/ui-gaps.spec.ts:314; web/src/__tests__/content-stream.spec.ts:294-300, 327-340 | Bazı assert'ler hiçbir zaman kırılamaz ya da yalnızca var/yok bakıyor (ayrıntı aşağıda) |
| 11 | düşük | uç durum | web/src/text/title.ts:10-16 | Brief 
| 12 | Düşük | ContentEditor.vue:62-65, :95-101; text/count.ts:56-69 | SMS parça sayısı `{{first_name}}`'i yazıldığı gibi sayıyor; `{` ve `}` GSM'de 2 septet. 
| 12 | Düşük | `backend/internal/api/api.go:98` | api'nin `readyz`'i yalnızca veritabanına bakar. | Geçersiz Claude key ile api 
| 12 | Düşük | `campaign/generate.go:66-104` | Segment üretiminde kira bırakma `defer` değil. | CAS transaction'ında panic olursa (örneğin madde 3) kira 120 sn kalır; o sürede üretim ve onay 409 alır. | Olası | Yeni |
| 12 | Düşük | `dispatch/dispatcher.go:355` | settle'ın yazma son tarihi Prepare ve Resolve'dan sonra hesaplanıyor | Kira bittikten sonra da yazmaya çalışır; token koruduğu için zararsız, yalnızca boşa deneme ve yanıltıcı log | Kod okundu | Yeni |
| 12 | düşük | 3 (R7c, D23) | ~/Desktop/case_study_claude/backend/internal/api/content.go:73-77 | `draft_discarded` olayı `params` da taşıyor; belge 
| 12 | düşük | 4 | web/src/components/SendDialog.vue:114-123 | 409 hatası gösterilirken 
| 12 | düşük | 4 | web/src/views/CampaignView.vue:276 | Dil seçeneği üretim sürerken de açık; PATCH sürümü artırıyor ve ücretli üretimin sonucu VERSION_CONFLICT ile atılıyor |
| 12 | düşük | 7 (R43e, R39b) | ~/Desktop/case_study_claude/web/src/__tests__/send-flow.spec.ts:228-235, 262-269 | Kilit testi hiç düğme bulmasa da geçer. Toplam testi alan eşleme hatalarını yakalamaz. Gönderin aynı anahtarla yeniden denenmesi sınanmıyor |
| 12 | düşük | 7 | ~/Desktop/case_study_claude/web/e2e/playwright.config.ts:12 + sample-brief.e2e.ts:52,78,79,87 | Tek tek beklemelerin üst sınırları toplamı 240 sn'lik test süresini aşıyor; en kötü durumda hata, ilgili beklentinin mesajı yerine genel bir timeout olarak çıkar |
| 12 | düşük | 7 | backend/internal/worker/worker_test.go:407 | Negatif kontrol için `time.Sleep(1500ms)` kullanılıyor; `lists != 2` kontrolü tek başlamayı ayırt etmiyor |
| 12 | düşük | Arayüz testleri zayıf: kilit testi hiç düğme bulmasa da geçiyor; toplam testi alan karışıklığını yakalamıyor; gönderin aynı anahtarla yeniden denenmesi sınanmıyor. | Üç test güçlendirilir. |
| 12 | düşük | Biçim tutarlılığı | web/src/components/AudienceCounts.vue:43, 48 | Hariç tutulan sayılar ve ekran okuyucu cümlesi `tr-TR` biçimi olmadan basılıyor |
| 12 | düşük | R1b | ~/Desktop/case_study_claude/web/src/views/CampaignView.vue:133-136, 107-111 | Kampanya sayfasında brief kaydedilirken sunucunun reddi alanın altında değil, sayfa banner'ında görünüyor. |
| 12 | düşük | R32d | LLMCallsPanel.vue:30-32 | Panel yalnızca ilk açılışta yükleniyor; yeni bir üretimden sonra eski liste görünmeye devam ediyor |
| 12 | düşük | `draft_discarded` olayı parametre de taşıyor; belge 
| 12 | düşük | bakım | backend/internal/testkit/proxy.go:16, full.go:43, proxy_test.go:51 | D26'ya atıf var ama DECISIONS.md'de D26 yok; son karar D25 |
| 12 | düşük | erişilebilirlik | RuleList.vue:26-27; CampaignListView.vue:181-184; CampaignSummary.vue:144-147 | `list-style: none`, Safari/VoiceOver'da liste anlamını kaldırıyor; RuleList'teki 
| 13 | Düşük | RecipientPreview.vue:34-49 | Önizleme isteklerinin sırası korunmuyor. | Alıcı hızlıca A'dan B'ye değiştirilir; geç gelen A yanıtı B seçiliyken gösterilir. | Okunarak doğrulandı | Yeni |
| 13 | Düşük | `api/ratelimit.go:115-128` | DNS hatasında `fetched` güncellenmiyor; her istek kilit altında 1 sn'ye kadar arama yapıyor. | `web` adı çözülemezse bütün LLM istekleri sıraya girer. | Kesin | Yeni |
| 13 | Düşük | `backend/internal/api/gate.go:20` | Gövde sınırı 64 KiB. | A/B ve İngilizceyle 4 set × 5.000 karakterlik gövde, emoji ya da Latin dışı harf ağırlıklı içerikte 64 KiB'ı aşabilir. Kurallara uyan içerik `BODY_TOO_LARGE` alır. | Olası (uç durum) | Yeni |
| 13 | Düşük | `dispatch/dispatcher.go:387-397, 412-418` | `alreadyWritten`, mesajı başka bir worker yeniden kiralamışsa false dönüyor | Commit olmuş bir sonuç metriğe sayılmaz ve 
| 13 | düşük (olası) | 5 (D4) | ~/Desktop/case_study_claude/backend/internal/provider/client.go:168-170 | Durum sorgusunda her 404 
| 13 | düşük | 4 (R13, R8d) | ~/Desktop/case_study_claude/web/src/components/ApprovalPanel.vue:135-141, 164; ~/Desktop/case_study_claude/web/src/components/SendDialog.vue:41-48 | Onaylanmış kampanyada kaydedilmemiş içerik düzenlemesi 
| 13 | düşük | 4 | migrations/00009:8 | CHECK, yinelenen ya da sırası farklı dil listesini (`{tr,tr}`, `{en,tr}`) kabul ediyor |
| 13 | düşük | 6 (R26f, Y24) | ~/Desktop/case_study_claude/backend/internal/api/respond.go:34-41 | Kapanışta ya da yazma hatası sonrası iptal `INTERNAL` olarak dönüyor ve ERROR loglanıyor. |
| 13 | düşük | 7 | backend/internal/api/schedule_test.go:287-307 | Başlayamayan planda dondurulmuş liste kalmadığı (geri alma) sınanmıyor |
| 13 | düşük | Başlık uç durumu | web/src/text/title.ts:19, 26, 31 | Yalnızca noktalama işaretinden oluşan brief boş başlık veriyor; regex'teki `
| 13 | düşük | Durum sorgusu her 404'ü 
| 13 | düşük | Kapanışta ya da yazma hatasında iptal `INTERNAL` dönüyor ve ERROR seviyesinde loglanıyor | `UNAVAILABLE`'a eşle, log yazma |
| 13 | düşük | POSIX sh | smoke-live.sh:26-27, 58, 60, 73; image-scan.sh:17 | `grep -o` ve `grep -A` POSIX değil. dash'te Ctrl-C'de EXIT trap'i çalışmaz; yüzlerce MB'lık imaj tar'ı geçici dizinde kalır |
| 13 | düşük | ek (arayüz) | web/src/views/CampaignView.vue:225-229 | VERSION_CONFLICT'te düğme 
| 13 | düşük | erişilebilirlik | NewCampaignView.vue:99-102; SendDashboard.vue:190-195 | role'süz `div` üzerindeki `aria-label` okunmaz; görünmeyen `<progress>`'in adı yok |
| 13 | düşük | yarış (test yardımcısı) | backend/internal/testkit/full.go:60, 189, 217-219 | `Workers *[]*Worker` kilitsiz dışarı açılıyor; `StartWorker` ile aynı anda okunursa data race olur |
| 14 | Düşük | SendDashboard.vue:23-38; api/live.ts | Gönderim bitince de EventSource açık kalıyor; sunucu her açık sayfa için 500 ms'de bir sorgu yapıyor. | Tamamlanmış kampanya sayfası açık bırakılır. | Okunarak doğrulandı | Yeni (bağlantı sınırı D7'de belgeli) |
| 14 | Düşük | `campaign/content.go:180` | Geçerli çıktıdan sonra istemci giderse CAS iptal olur, sonuç kaybolur. | `llm_calls`'ta `valid` kayıt var ama sürüm yok; maliyet boşa gider. | Kesin | Bedel (D13, D23) |
| 14 | Düşük | `metrics/metrics.go:163-169` | Kuyruk göstergesi her scrape'te bütün `messages` tablosunu sayıyor, sınır 2 sn | Geçmiş büyüdükçe scrape süresi uzar; sonunda `scc_queue_scrape_ok 0` olur | Olası | Yeni |
| 14 | düşük | 3 (R3c, R31) | ~/Desktop/case_study_claude/backend/internal/segment/validate.go:73-74, 111 | 
| 14 | düşük | 7 (R43e) | ~/Desktop/case_study_claude/backend/internal/llm/stream_test.go:146 | Olası kararsız test: gerçek saatte 200 ms ping aralığına karşı 400 ms boşta kalma sınırı. |
| 14 | düşük | 7 | backend/internal/dispatch/hardening_test.go:29-33 | Zamanlama için `time.Sleep(time.Second)` var; partinin hemen bırakıldığı doğrulanmıyor |
| 14 | düşük | Makefile `$(CAMPAIGN)` değerini kabukta çift tırnağın içine yapıştırıyor. Değeri kullanıcı kendisi yazdığı için pratik risk yok. | Değer ortam değişkeniyle geçirilir. |
| 14 | düşük | Metin doğruluğu (olası, eskiden de var olabilir) | web/src/components/SendDialog.vue:76 | 
| 14 | düşük | `ping_gap` testinde 200 ms'lik ping'e karşı 400 ms'lik sınır var; yük altında ara sıra kırılabilir | Oranı genişlet |
| 14 | düşük | arayüz metni | web/src/components/RecipientPreview.vue:78 | 
| 14 | düşük | görünüm | SendDashboard.vue:57-59 | Grafik 1,15 × sınırda kırpılıyor; sınırı çok aşan bir değer düz çizgi görünür |
| 14 | düşük | kabuk güvenliği | ~/Desktop/case_study_claude/Makefile:70 | `
| 15 | Düşük | SendDashboard.vue:113, :293, ~422 | Grafik çizgisi ve metin 
| 15 | düşük | 3 (R25) | ~/Desktop/case_study_claude/backend/internal/segment/validate.go:75-77, 105-119 | `longLists`'in ürettiği sorun sayısı sınırsız ve fonksiyon erken dönüyor. |
| 15 | düşük | 4 (D4), olası | backend/internal/dispatch/prepare.go:181-185 | Saklı render'ı olan belirsiz bir mesajda `body` hatası, sağlayıcıya sorulmadan `failed(render_limit)` yazıyor |
| 15 | düşük | bakım | backend/internal/campaign/content.go:426 | Yorum hâlâ 
| 16 | Düşük | campaign.ts:276-289; SendDialog.vue:47-58 | Gönderin ardından yapılan `refresh()` hatası yutuluyor. | Gönderim başlar ama sayfa 
| 16 | düşük | 7 (R4a, R43e) | ~/Desktop/case_study_claude/web/src/__tests__/ui-gaps.spec.ts:117-121, 154-158 | Fikstür API tipine uymuyor; assert'ler gevşek regex. |
| 16 | düşük | ek, olası | web/src/views/CampaignView.vue:72-74 | `beforeunload` yalnızca `preventDefault` çağırıyor; `returnValue` atanmıyor |
| 17 | Düşük | CampaignView.vue:285-294; LanguageToggle ve ABToggle | Seçenekler kapalıyken neden söylenmiyor (yalnızca soluk görünüyor). Onaylı kampanyada tek tıklama onayı uyarısız kaldırıyor. | — | Okunarak doğrulandı | Onayın kalkması belgeli (D8, D30); açıklamasız kapalılık yeni |
| 17 | düşük | 6, olası | backend/internal/worker/run.go:109; dispatcher.go:139 | Panik değeri `fmt.Sprint(r)` ile maskesiz loglanıyor (`panic` anahtarı logx'in kişisel veri listesinde yok) |
| 17 | düşük | 7 (R3c) | ~/Desktop/case_study_claude/backend/internal/segment/segment_test.go:69, 84 | Tam 50 değer için sınır testi yok; `params` kontrol edilmiyor. |
| 18 | Düşük | CampaignSummary.vue:49-50 | Onaylı ve kaydedilmemiş değişiklik varken 
| 18 | düşük | 7 (R33c) | ~/Desktop/case_study_claude/web/src/__tests__/segment-generate.spec.ts:223-245 | Tekrar kaydetmedeki ikinci PUT'un If-Match başlığı kontrol edilmiyor. |
| 19 | Düşük | NewCampaignView.vue:167 | Brief 2000'i aşınca alttaki ipucu 
| 19 | düşük | bakım | ~/Desktop/case_study_claude/web/src/i18n/tr.ts:111-114, 124 | `discardText`, Go'daki sonuç adlarına elle bağlı ve bunu sınayan bir test yok. `max_tokens` için metin AI kaydındaki etiketle çelişiyor. |
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/.claude/projects/-Users-<kullanici>-Desktop-case-study-claude/; f=5e0b3c44-c337-419f-84a1-1c1c5db697b2.jsonl; grep -o -E '\\| *#?[2-9] *\\| *(Orta|Düşük|Yüksek|orta|düşük|yüksek)[^\\\\]{0,330}' $f | sort -u | cut -c1-340",
 "description": "Extract finding rows 2-9"
}
```

#### Araç sonucu

```
<persisted-output>
Output too large (40KB). Full output saved to: ~/.claude/projects/-Users-<kullanici>-Desktop-case-study-claude/5e0b3c44-c337-419f-84a1-1c1c5db697b2/tool-results/bx9tkiaq5.txt

Preview (first 2KB):
| 2 | Orta | `backend/internal/httpx/httpx.go:61-65`, `backend/internal/api/campaigns.go:311`, `backend/cmd/scc/main.go:102-110`, `backend/internal/campaign/generate.go:25` | Akışsız `POST /segment` kapanışta iptal edilmez; `StreamContext` yalnızca akışları keser. Adım 100 sn sürebilir, kapanış payı 10 sn. | Gerçek Claude i
| 2 | Orta | `content/facts.go:143-146` (number), `:208-222` (normNumber), `:255-259` (amountPre) | İngilizce binlik virgül tanınmıyor. | Brief 
| 2 | Orta | `dispatch/dispatcher.go:163-166, 175-183, 115-117`; `dispatch/queue.go:82-90` | Prepare ya da Reserve hatasında partinin tamamı bırakılıyor, `round` true dönüyor ve döngü beklemeden yeniden kiralıyor. Release hiçbir sayacı artırmıyor | Bir mesajda kalıcı bir Prepare hatası (bozuk `rendered`, beklenmeyen taram
| 2 | Yüksek | components/ContentPanel.vue:98, :222 | 
| 2 | orta (olası) | 5 (D4), D12, D24 | ~/Desktop/case_study_claude/backend/internal/dispatch/prepare.go:98-105 | Belirsiz denemesi olan mesajın izni ya da adresi değişince mesaj `skipped` oluyor. Sağlayıcı mesajı kabul etmiş olabilir; D4'ün 
| 2 | orta (olası) | Madde 7; R15a | ~/Desktop/case_study_claude/backend/internal/dispatch/pacing_test.go:57 | 51, kontrol anları için tam teorik GCRA sınırı. İsteğin çıkış ve varış anlarındaki dalgalanmaya yalnızca 15–20 ms pay kalıyor; meşgul CI'da düzeltme doğru çalışırken de 52 ölçülebilir. 
| 2 | orta | 3 (R10g, D22) | ~/Desktop/case_study_claude/backend/internal/content/template.go:82 | Bitişik süslü parantez ile değer birleşince render çıktısında `{{` oluşabiliyor. |
| 2 | orta | 3 / D30 arayüz | web/src/components/ContentPanel.vue:213-219, web/src/components/ContentEditor.vue:26-30 | 
| 2 | orta | 4 (D13, D31) | web/src/components/ContentEditor.vue:140-156, 281 | İçerik kaydı 409 alınca 
| 2 | orta | 4 (yarış; R1 
...
</persisted-output>

[Tam çıktı, bx9tkiaq5.txt:]
| 2 | Orta | `backend/internal/httpx/httpx.go:61-65`, `backend/internal/api/campaigns.go:311`, `backend/cmd/scc/main.go:102-110`, `backend/internal/campaign/generate.go:25` | Akışsız `POST /segment` kapanışta iptal edilmez; `StreamContext` yalnızca akışları keser. Adım 100 sn sürebilir, kapanış payı 10 sn. | Gerçek Claude i
| 2 | Orta | `content/facts.go:143-146` (number), `:208-222` (normNumber), `:255-259` (amountPre) | İngilizce binlik virgül tanınmıyor. | Brief 
| 2 | Orta | `dispatch/dispatcher.go:163-166, 175-183, 115-117`; `dispatch/queue.go:82-90` | Prepare ya da Reserve hatasında partinin tamamı bırakılıyor, `round` true dönüyor ve döngü beklemeden yeniden kiralıyor. Release hiçbir sayacı artırmıyor | Bir mesajda kalıcı bir Prepare hatası (bozuk `rendered`, beklenmeyen taram
| 2 | Yüksek | components/ContentPanel.vue:98, :222 | 
| 2 | orta (olası) | 5 (D4), D12, D24 | ~/Desktop/case_study_claude/backend/internal/dispatch/prepare.go:98-105 | Belirsiz denemesi olan mesajın izni ya da adresi değişince mesaj `skipped` oluyor. Sağlayıcı mesajı kabul etmiş olabilir; D4'ün 
| 2 | orta (olası) | Madde 7; R15a | ~/Desktop/case_study_claude/backend/internal/dispatch/pacing_test.go:57 | 51, kontrol anları için tam teorik GCRA sınırı. İsteğin çıkış ve varış anlarındaki dalgalanmaya yalnızca 15–20 ms pay kalıyor; meşgul CI'da düzeltme doğru çalışırken de 52 ölçülebilir. 
| 2 | orta | 3 (R10g, D22) | ~/Desktop/case_study_claude/backend/internal/content/template.go:82 | Bitişik süslü parantez ile değer birleşince render çıktısında `{{` oluşabiliyor. |
| 2 | orta | 3 / D30 arayüz | web/src/components/ContentPanel.vue:213-219, web/src/components/ContentEditor.vue:26-30 | 
| 2 | orta | 4 (D13, D31) | web/src/components/ContentEditor.vue:140-156, 281 | İçerik kaydı 409 alınca 
| 2 | orta | 4 (yarış; R1 
| 2 | orta | 4 · R6c, Y5, R4e, D8 | ~/Desktop/case_study_claude/backend/internal/campaign/expand.go:70-77 | 202'den sonra, genişletmeden önce izni kalkan kişi için ne mesaj ne `skipped` kaydı oluşuyor. `queued` hiçbir yerde saklanmıyor, dashboard farkı açıklamıyor. R6c ve Y5'in metni D8 revizyonuyla çelişiyor
| 2 | orta | 5, 7 · R26b, R26f | ~/Desktop/case_study_claude/backend/internal/llm/runner_test.go:223-238; mockllm.go:308-310; testkit/stack.go:78 | Test edilmeyenler: HTTP tarihi biçimi, `retry-after-ms`, 60 sn tavanı, adıma sığmayan `retry-after` dalı ve üretimdeki ±%20 geri çekilme |
| 2 | orta | 7 (R28f) | ~/Desktop/case_study_claude/scripts/smoke-live.sh:28-35; ~/Desktop/case_study_claude/.github/workflows/ci.yml:41-60 | smoke-live'ın kuru koşusu (`SMOKE_LIVE_DRY_RUN=1`) hiçbir otomatik adımda koşmuyor; gerçek API'ye giden tek komutun çalıştığı gösterilmemiş |
| 2 | orta | 7 (eksik test) | ~/Desktop/case_study_claude/backend/internal/campaign/approve.go:224,230 ve ~/Desktop/case_study_claude/backend/internal/dispatch/prepare.go:63,128-136 | SMS altbilgisinin onayda dondurulup worker render'ına girmesi hiçbir testte dolu bir altbilgiyle sınanmıyor |
| 2 | orta | 7 (eksik test) | backend/internal/campaign/content.go:402-423 | Önizlemenin Go tarafı (`variantFor` / `abBucket`) SQL'le aynı kolu verdiğini sınayan bir test yok |
| 2 | orta | 7 (eksik test) | backend/internal/dispatch/queue_test.go:214, 325, 362; worker/metrics_test.go | `Ended`, `Reclaimed`, `SlotMiss`, `scc_queue_oldest_seconds`, `Crash`/`StartWorker`/`Proxied` hiçbir testte sınanmıyor; `ended` dönüşü her testte `_` |
| 2 | orta | 7 | ~/Desktop/case_study_claude/web/e2e/sample-brief.e2e.ts:73-84 | Restart'ın gönderim sürerken olduğu doğrulanmıyor; kampanya restart'tan önce biterse test yine geçer ve R20d'yi sınamamış olur |
| 2 | orta | Bir denemesi belirsiz kalan mesajda alıcının izni sonradan kalkarsa mesaj 
| 2 | orta | R25c, veri kaybı (olası, eskiden de var olabilir) | web/src/components/ContentPanel.vue:73-81, 154-159 | Elle yazma açıkken 
| 2 | orta | [runner_test.go:223](backend/internal/llm/runner_test.go:223) | Hiç testi olmayan dallar: HTTP tarihi biçimi, `retry-after-ms`, adıma sığmayan bekleme, üretimdeki ±%20 geri çekilme. #1 bu yüzden yakalanmadı. | Düzelt: tablo testleri, ve mock'a uzun ya da tarih biçimli `retry-after` döndüren bir senaryo. |
| 2 | orta | `{{{first_name}}` şablonu ve 
| 2 | orta | ek (yanıltan arayüz, R20a) | web/src/components/SendDashboard.vue:33, 305, 426-427 | Bitişte akış kapanınca son hız değerleri ekranda donuyor. Tamamlanmış kampanyada 
| 2 | orta | erişilebilirlik regresyonu | web/src/styles/base.css:103-109 | `input:focus { outline: none }` checkbox'ların klavye odak göstergesini neredeyse görünmez yapıyor |
| 2 | yüksek | 4 (CAS, D13) | backend/internal/campaign/schedule.go:91-94; DECISIONS.md:983 | Plan ve iptal sürümü artırmadığı için ABA sorunu var: eski sekmedeki 
| 3 | Düşük | `backend/internal/campaign/llmcalls.go:53-68` | `/llm-calls` sayfalanmaz. Bütün ham çıktılar (her biri en fazla 64 KiB) belleğe alınıp tek yanıtta döner. | Bir kampanyada yüzlerce yeniden üretim olursa (istemci başına dakikada 10) yanıt onlarca MB'a çıkar; api bunu bellekte kurar. | Okundu | Yeni. `llm_ca
| 3 | Düşük | `campaign/expand.go:32-46`; `worker/run.go:40-48` | Kalıcı genişletme hatasının bekleme süresi ya da son durumu yok | Bir kampanyanın Enqueue'su her seferinde hata verirse kampanya sonsuza dek `sending` ve 
| 3 | Orta | Bütün kampanya sayfası (`onBeforeRouteLeave` ya da `beforeunload` hiç yok); ContentEditor.vue:132-138 | Kaydedilmemiş içerik, brief taslağı ve segment değer formu sayfadan çıkınca sessizce kayboluyor. | Metin düzenlenirken üst menüden 
| 3 | Orta | `segment/compile.go:49-80`, `worker/run.go:50-57`, `worker/run.go:85-95` | Derleyici kayıtlı kuralı yeniden doğrulamıyor. Bilinmeyen alan sıfır `Field`'la sayım dalına düşüyor. | (a) `window_days` ya da `value` yoksa nil deref panic. Worker'da recover olmadığı için `StartDue` → `freezeAudiences` → `Freeze`
| 3 | düşük (olası) | 3 (R32) | ~/Desktop/case_study_claude/backend/internal/llm/runner.go:409, ~/Desktop/case_study_claude/backend/internal/llm/stream.go:207, ~/Desktop/case_study_claude/backend/internal/campaign/repo.go:305 | raw_output önce 65.536 bayta kırpılıyor, sonra NUL karakter
| 3 | düşük | Bitti tanımı (R47) | ~/Desktop/case_study_claude/DECISIONS.md:34; ~/Desktop/case_study_claude/docs/architecture.md:528; ratelimit_test.go:13 | İstemci başı sınırlayıcının kararı DECISIONS'ta ve architecture'da yok. D20'nin özet satırı hâlâ 
| 3 | düşük | Madde 7; D2, D25 | ~/Desktop/case_study_claude/backend/internal/dispatch/pacing_test.go:52-60 | `held` yalnızca bekletmenin yapıldığını kanıtlar. Örtüşmenin gerçekten oluştuğu ve erken kalan gönderimin sayaca yazıldığı doğrulanmıyor; test ileride hiçbir şey sınamadan geçebilir. |
| 3 | düşük | R53, D30 (arayüz) | web/src/components/SendDashboard.vue:86-95 | 
| 3 | orta | 1 (R9a, R9b, Y4) | ~/Desktop/case_study_claude/backend/internal/content/content.go:87-120 | 
| 3 | orta | 2 / ek (D5) | backend/internal/segment/compile.go:58-67, 69-74, 91-98 | Geçersiz operatör yalnızca `language` için FALSE oluyor. `city` için IN, sayım alanları için `>=` olarak derleniyor |
| 3 | orta | 4 (R13, D31) | web/src/components/SendDialog.vue:118; web/src/components/SchedulePanel.vue:174 (ApprovalPanel.vue:196) | Gönder diyaloğu ya da plan formu açıldıktan sonra içerik düzenlenirse 
| 3 | orta | 4 (R39f, R5c) | ~/Desktop/case_study_claude/web/src/components/SegmentPanel.vue:93, 102-105, 118-121, 218 | `failedSave`, 
| 3 | orta | 4 (atomiklik) | backend/internal/campaign/schedule.go:162-168 | Kitle boşsa transaction geri alınıyor, sonra ayrı bir sorguyla `ScheduleFailed` yazılıyor. Arada iptal edip yeniden planlanan kampanyayı bu sorgu `approved`'a çevirebilir (olası, pencere dar) |
| 3 | orta | 4, 7 (D8, R34a, R34c, R43e) | ~/Desktop/case_study_claude/backend/internal/dispatch/state.go:36-64 ve classify_test.go:13-44 | Mesaj geçiş tablosu SQL'de kullanılmıyor. Tablo testi haritayı yalnızca elle yazılmış bir kopyasıyla karşılaştırıyor |
| 3 | orta | 5/robustluk | ~/Desktop/case_study_claude/scripts/e2e.sh:45-49 | `up --wait api` başarısız olursa döngü her turda api'yi yeniden durdurup başlatır; çıktı /dev/null'a gittiği için neden görünmez |
| 3 | orta | 7 (test altyapısının doğruluğu) | backend/internal/testkit/full.go:79-87; dispatcher.go:114-118, 330-349 | `Crash` gerçek kill -9 değil: drain bütçesinden (3 sn) sonra send/write goroutine'leri yaşamaya devam ediyor ve kira bitene kadar kesik proxy'ye yazmayı deniyor. Proxy `Restore` edilirse eski token'la yazım c
| 3 | orta | 7 | ~/Desktop/case_study_claude/backend/internal/migrations/00006_send_expansion.sql:8-13 | Yeni güvencelerin testi yok: CHECK kısıtı, mevcut satırlarda geri doldurma, yarıda kalan genişletmenin geri alınıp baştan yapılması (S9) |
| 3 | orta | 7 | backend/internal/worker/languages_test.go:53-63 | İngilizce mesajların gerçekten İngilizce metinle gittiği doğrulanmıyor; yalnızca sistem satırlarına bakılıyor, SMS'e hiç bakılmıyor |
| 3 | orta | 7 · R26e, R26f | ~/Desktop/case_study_claude/backend/internal/llm/runner.go:316-320, 382-384; campaign/generate.go:60 | Bağlantı hatası, adım zaman aşımı ve istemcinin bağlantıyı kesmesi sınıflarının testi yok |
| 3 | orta | Mesaj geçiş tablosu SQL'de kullanılmıyor; durumlar SQL'e sabit metin olarak yazılmış ([state.go:36](backend/internal/dispatch/state.go:36)). Tablo testi tabloyu yalnızca kendi kopyasıyla karşılaştırıyor. | SQL'deki durumlar tablodan gelir. Yeni bir test her (durum, eylem) çiftini veritabanında dener. |
| 3 | orta | Yalnızca `{{last_name}}`'den oluşan SMS, konu ya da gövde kabul ediliyor; soyadı boş alıcıya boş metin gider ([content.go:87](backend/internal/content/content.go:87)) | Render sonrası en az 1 karakter şartı |
| 3 | orta | Yerleşim kayması (D29 iddiası) | web/src/components/ContentPanel.vue:128-133; web/src/components/ContentEditor.vue:230-244, 239-244 | Akış sırasında taslak kartın tam genişliğinde; sonuç gelince sağdaki dar sütuna geçiyor ve SMS altbilgisi ekleniyor. Yerleşim kayıyor, testi de yok |
| 3 | orta | [runner.go:316](backend/internal/llm/runner.go:316), [generate.go:60](backend/internal/campaign/generate.go:60) | Testi olmayan sınıflar: bağlantı hatası, adım zaman aşımı, istemcinin bağlantıyı kesmesi (R26e). Kesmeden sonra kira bırakılmazsa kampanya 120 sn kilitli kalır ve hiçbir test kırılmaz. | Düzelt:
| 3 | orta | regresyon (R20a) | web/src/components/SendDashboard.vue:210-269, 310 | Varsayılan görünümde kanal başına 
| 4 | Düşük | `backend/internal/api/schedule.go:40,85`, `backend/internal/campaign/schedule.go:79-100`, `web/src/stores/campaign.ts:313` | Planlama ve iptal sürümü artırmaz. Bu yüzden (sürüm, an, gövde) aynı kalır ve kayıtlı yanıtın tekrarı (replay) eskiyi döndürebilir. | Sekme A'da iptal sunucuda başarılı olur ama 
| 4 | Düşük | `campaign/schedule.go:118-119, 159-161`; `worker/run.go:57-64` | `LIMIT 20 ORDER BY send_at`, bozuk planlar varken diğerlerini aç bırakıyor. `FOR UPDATE` SKIP LOCKED'sız; StartDue ve finalizer kontrol havuzunda | En erken 20 bozuk plan sonrakileri hiç başlatmaz. Bu, D28'deki 
| 4 | Orta | ApprovalPanel.vue:132; ContentEditor.vue:281; SendDialog.vue:98-102; SchedulePanel.vue:66-78; campaign.ts:279 | 409 sonrası çıkış yok. VERSION_CONFLICT metni 
| 4 | Orta-düşük | `campaign/llmcalls.go:45-72` | `GET /llm-calls` sayfasız; her satırda 64 KiB'a kadar `raw_output` var, hepsi belleğe alınıyor. | Bir istemci dakikada 10 üretim yapabilir. Saatlerce üretim yapılan bir kampanyada binlerce çağrı birikir ve tek GET onlarca MB olur. | Okuyarak kesin | Yeni |
| 4 | düşük (olası) | 4 (R16b, R17f) | ~/Desktop/case_study_claude/backend/internal/dispatch/dispatcher.go:197,273-277,298-300 | `fits()` son denemedeki durum sorgusunun süresini kira bütçesine katmıyor; kira dolarsa sağlayıcıya 7. istek gider |
| 4 | düşük (olası) | 4 · D1 | ~/Desktop/case_study_claude/backend/internal/campaign/expand.go:28-39 | Expand ilk hatada dönüyor ve her geçişte en eski kampanyayı seçiyor. Kalıcı hata veren tek bir kampanya, ondan sonraki bütün kampanyaları bekletir (head-of-line) |
| 4 | düşük | 6 (R36e, D31) | backend/internal/api/gate.go:57, 153-161 | api'nin istek kapısı panik değerini serbest metin olarak logluyor (`stringify`). D31 ise panik değerinin yalnızca türüyle yazılmasını istiyor (`logx.PanicValue`). |
| 4 | düşük | D30 (arayüz) | web/src/components/SendDashboard.vue:328-330 | A/B notu, A/B testi olmayan Türkçe+İngilizce kampanyada da görünüyor |
| 4 | düşük | Doküman doğruluğu; D2 | ~/Desktop/case_study_claude/DECISIONS.md:132-137, ~/Desktop/case_study_claude/docs/architecture.md:100 ve 481, ~/Desktop/case_study_claude/docs/api.md:347 | Metinde kesinlik sorunları: payın birikmediği yazılmamış, reddedilen her zaman 
| 4 | düşük | R36g, D10 | ~/Desktop/case_study_claude/backend/internal/api/ratelimit.go:38-44, 57-59 | X-Real-IP, isteği gönderen kim olursa olsun kabul ediliyor. nginx'i atlayan bir istemci sınırı aşar ve haritayı büyütür. Haritada 10.000'den fazla kayıt varken her istek bütün haritayı kilit altında tarı
| 4 | düşük | proxy doğruluğu | backend/internal/testkit/proxy.go:71-84 | `Restore`, kesilen portu yeniden dinlemeye çalışıyor; port bu arada başka bir soket tarafından alınabilir (olası flaky `t.Fatalf`). 
| 4 | orta | 1 (R8b, R9b, D22) | ~/Desktop/case_study_claude/web/src/components/ContentEditor.vue:26 | Arayüzdeki gövde sayacı 
| 4 | orta | 3 / R12, R9e | backend/internal/content/facts.go:188 | İngilizce sette modelin yazdığı abonelik satırı yakalanmıyor; D30 
| 4 | orta | 3 / doküman | ~/Desktop/case_study_claude/scripts/e2e.sh (tamamı) | Sağlayıcı kontrol edilmiyor: `.env`'de key varken `LLM_PROVIDER=auto` gerçek Claude'u seçer. 192/215 ve taslak sayısı tutmayabilir; `make screenshots` README'nin 
| 4 | orta | 4 (R39b, D13) | ~/Desktop/case_study_claude/web/src/components/ErrorBanner.vue:59-66; ~/Desktop/case_study_claude/web/src/components/SegmentPanel.vue:109-113 | Banner'daki 
| 4 | orta | 4 / D28 Düzenleme | backend/internal/campaign/schedule.go:52-54, 76-79; web/src/components/SchedulePanel.vue:111 | Planlama üretim kirasını (gen lease) kontrol etmiyor; Gönder ediyor. Üretim sürerken plan kabul ediliyor, üretimin sonucu sonra reddediliyor |
| 4 | orta | 4, 7 · R33d, D13, D20 | ~/Desktop/case_study_claude/backend/internal/campaign/repo.go:117-121, 133-137, 154 | Kira süresinin dolduğu yollar test edilmiyor: süresi dolan kiranın yeniden alınması ve kirayı kaybeden üretimin yazmaması |
| 4 | orta | 5 kez çöken mesajın yeniden gönderilmeden sağlayıcı kaydıyla sonuçlanması (S38) hiçbir testte yok. | Worker testi: sağlayıcıda kaydı olan ve olmayan iki durum. |
| 4 | orta | 7 (D1, D4, S38) | ~/Desktop/case_study_claude/backend/internal/dispatch/prepare.go:36-42 ve dispatcher.go:139-142, 269-277 | 5 kez çöken mesajın yeniden gönderilmediği ve sağlayıcının kaydıyla sonuçlandığı hiçbir testte sınanmıyor |
| 4 | orta | 7 (eksik / zayıf test) | backend/internal/api/api_test.go:402-405 | `status=draft&limit=1` assert'i süzgeç olmadan da geçer; süzgeç ile imlecin birlikte kullanımı (`$3, $4`) test edilmiyor |
| 4 | orta | Arayüzün gövde sayacı 
| 4 | orta | Madde 7: yeni davranışın testi yok | web/src/views/CampaignView.vue:96-107; web/src/__tests__/redesign.spec.ts:233-241 | Üst şeritteki 
| 4 | orta | [repo.go:117](backend/internal/campaign/repo.go:117) | Kira süresinin dolduğu yollar test edilmiyor. Süresi dolan kira başka bir üretime geçebilmeli, kirayı kaybeden üretim de yazamamalı. Mantık doğru ama testle sabitlenmemiş. | Düzelt: `testdb.Advance` ile 120 sn ileri saran bir test. |
| 4 | orta | ek (yanlış kampanya) | web/src/views/CampaignView.vue:32-36, 40-41 | Bileşen id değişince yeniden kullanılıyor; `editingBrief`, `draftBrief` ve `saveError` sıfırlanmıyor. A'nın brief taslağı B'ye kaydedilebilir |
| 5 | Düşük | `api/content.go:63-95` | Observer kanala bağlam seçmeden, bloklayarak yazıyor. | Handler `done`'ı beklemeden çıkarsa (handler'da panic) üretim goroutine'i dolu kanalda sonsuza dek takılır; iptal kanal yazmasını açmaz. Ayrıca yavaş ama tam takılmayan bir tarayıcı SDK okumasını durdurup `idle_timeout`'u m
| 5 | Düşük | `campaign/schedule.go:117`; `cmd/scc/main.go:152` | D28'in kitle dondurması (users üzerinde tam segment sorgusu) 4 bağlantılı kontrol havuzunda koşuyor. D2 ve main.go yorumu bu havuzu 
| 5 | Düşük | `docs/api.md:20`, DECISIONS D10 ve D13 | Belgeler kayıtlı yanıt tekrarının yalnızca oluşturma, onay ve gönderde olduğunu söylüyor. Kod `POST` ve `DELETE /schedule`'da da tekrarlıyor. | `api.md`'yi okuyan, planlama isteğinin tekrarlanmayacağını sanır. | Okundu | Yeni (doküman) |
| 5 | Orta | SchedulePanel.vue:39; ApprovalPanel.vue:34-43, :185; SegmentPanel.vue:31-32 | Bu sekmenin kendi içerik akışı diğer panellerin 
| 5 | düşük | 4 · D9 | ~/Desktop/case_study_claude/backend/internal/campaign/approve.go:297 | Sayım kendi `clock.app_now()`'unu okuyor. `send_started_at` ile eşit olması, skew'in iki ifade arasında değişmemesine bağlı |
| 5 | düşük | 7 (D4 ile D24 çelişkisi) | ~/Desktop/case_study_claude/backend/internal/testkit/send_check.sql:26-39 ve ~/Desktop/case_study_claude/scripts/send-check.sh:81 | 
| 5 | düşük | 7 (gevşek assert) | backend/internal/worker/metrics_test.go:72-79 | Gauge için `<` kullanılıyor. `finished` ve `responses` için toplam kontrolü yok; DB'de karşılığı olmayan bir etiket kombinasyonuna düşen fazla sayım yakalanmaz |
| 5 | düşük | Bakım; D2, D25 | ~/Desktop/case_study_claude/backend/internal/metrics/metrics.go:60, dispatcher.go:26 ve 231-234 | Metriğin Help metni, `LateTolerance` yorumu ve `send()` yorumu yeni davranışı anlatmıyor. |
| 5 | düşük | D28 (kapsam dışı madde) | web/src/components/SchedulePanel.vue:48-53; web/src/i18n/tr.ts:44-57 | Formun en erken anı dakikaya kırpılıyor. Gösterilen en erken an seçilince sunucu `SEND_AT_IN_PAST` döndürüyor. |
| 5 | düşük | D30 (arayüz) | web/src/components/RecipientPreview.vue:74, 103, 106 | Önizleme A kolunu 
| 5 | düşük | R36g | ratelimit.go:14-15, 30, 49; ~/Desktop/case_study_claude/docs/api.md:399 | Kod (GCRA: art arda N, sonra 60/N sn'de bir) kayan bir dakikada 2N−1 üretime izin veriyor. Belgeler 
| 5 | düşük | Sade Türkçe (D29 Dil) | web/src/components/SendDashboard.vue:287 | Pazarlamacıya 
| 5 | orta (olası) | 7 / flakiness | ~/Desktop/case_study_claude/web/e2e/sample-brief.e2e.ts:52-56 | Akan taslaklar CDP gidiş-dönüşleriyle örnekleniyor; örnekleme hızı makineye bağlı, ≥5 marjı yavaş CI'da daralır |
| 5 | orta | 1, 7 (eksik test) | web/src/__tests__/redesign.spec.ts:70-77 | `campaignTitle` testinde emoji, NFD girdi ya da kesme sınırında iki birimlik karakter vektörü yok |
| 5 | orta | 3 / R13 | web/src/i18n/errors.ts:97, web/src/components/ErrorBanner.vue:75, ApprovalPanel.vue:95 | Alan hatalarında set adı kayboluyor; `/en/email_body` hatası Türkçe metnin hatasıyla aynı görünüyor |
| 5 | orta | 4 / ek (kira) | backend/internal/dispatch/dispatcher.go:136-144 | `safeRound` panikte kiralanan partiyi bırakmıyor. Kira dolunca bütün partinin crash_count'u artıyor; 5 tekrar sonunda masum mesajlar `failed(exhausted)` oluyor |
| 5 | orta | 5 (worker döngüsü) | backend/internal/campaign/schedule.go:125-129; backend/internal/worker/run.go:55-56 | Hep hata veren bir plan, kendinden sonraki bütün planları kalıcı olarak durduruyor (head-of-line). Hata her saniye kampanya kimliği olmadan loglanıyor |
| 5 | orta | 7 (D3, S30, R18d) | ~/Desktop/case_study_claude/backend/internal/mockprovider/provider_test.go:159-182 | Test 
| 5 | orta | 7 (R33a, R39b) | ~/Desktop/case_study_claude/web/src/__tests__/ui-gaps.spec.ts:81-93; ~/Desktop/case_study_claude/web/src/views/NewCampaignView.vue:29-33 | Form değişince yeni anahtar üretildiğini sınayan test yok. |
| 5 | orta | 7 (R33c, D22) | ~/Desktop/case_study_claude/backend/internal/api/content_test.go:243-274 | PUT /content için iki test yok: eski If-Match → 409, kitle yokken SEGMENT_REQUIRED. |
| 5 | orta | 7 · R32a, D20 | ~/Desktop/case_study_claude/backend/internal/llm/runner_test.go:392 | Golden test prompt metnini doğruladığı dosyanın kendisinden okuyor; yayımlanmış prompt'un değişmezliği sabitlenmiyor |
| 5 | orta | Mock-provider'da anahtar devralındığında eski sahibin geç kabulünün reddi (409, S30) hiçbir testte çalışmıyor. | Devralma ve geç kabul testi; tek kabul kalmalı. |
| 5 | orta | [runner_test.go:392](backend/internal/llm/runner_test.go:392) | Golden test beklenen prompt metnini, doğruladığı dosyanın kendisinden okuyor. `segment.v1.txt` yerinde değiştirilse test yine geçer. | Düzelt: yayımlanmış her prompt'un özeti testte sabit değer olarak tutulur. |
| 5 | orta | `PUT /content` için eski If-Match ve kitle yokken kayıt testleri yok | İki DB testi |
| 6 | Düşük | `backend/internal/api/*`, `backend/internal/db/db.go` | `statement_timeout` ya da istek süre sınırı yok; yalnızca `connect_timeout=5` var. Hub sorgusu da süresiz. | Postgres durmaz ama yanıt vermezse (`docker pause`, kilit beklemesi) istekler nginx'in 1 saatlik `proxy_read_timeout`'una kadar asılı kalır. `readyz
| 6 | Düşük | `campaign/content_repo.go:69-74`, `campaign/content.go:375` | Önizlemedeki İngilizce en kötü durum, Türkçe geri dönüş uzunluğuna göre boşaltılmış değerlerle hesaplanıyor. | En uzun ad 16 kod noktası: boşaltılır, 
| 6 | Düşük | `dispatch/queue.go:45`; `dispatcher.go:422-427, 137-142`; `dispatch/resolve.go:22-23` | `crash_count` çökme dışı olaylarla da artıyor: başarısız Release (DB kesintisi), yanıtı kaybolan kiralama, kiradan uzun DB kesintisi, DB saatinin sıçraması (uyku) | Beş böyle olaydan sonra mesaj hiç denenmeden settle'a
| 6 | Orta | CampaignView.vue:102-104 | Brief kaydedilince eski kitle ve içerik olduğu gibi kalıyor; 
| 6 | düşük (olası) | 4 (D2, S37) | ~/Desktop/case_study_claude/backend/internal/dispatch/dispatcher.go:204-213 | Geç kalıp yeni slot alan mesajda kira sonu kontrolü yok |
| 6 | düşük (olası) | Veri yarışı (soru 4) | ~/Desktop/case_study_claude/backend/internal/dispatch/ratelimit.go:68, ~/Desktop/case_study_claude/backend/internal/dispatch/export_test.go:17-21 | Üretim kodunda testin değiştirdiği bir paket değişkeni var. Bugün güvenli; paralel bir testte ya da dr
| 6 | düşük | (takılma; listede değil) | backend/internal/api/ratelimit.go:115-129 | DNS hata verirken `ProxyTrust` her LLM isteğinde mutex tutarak 1 sn'lik bir arama yapıyor; LLM istekleri sıraya giriyor. |
| 6 | düşük | 1 | backend/internal/campaign/content.go:434-437 | Prompt zarfındaki `max_length` yalnızca Türkçe geri dönüş metniyle ölçülüyor; İngilizce 
| 6 | düşük | 1 · R1, Y4 | ~/Desktop/case_study_claude/web/src/views/CampaignView.vue:41 ↔ backend/internal/campaign/service.go:302 | JS `trim()` ile Go `strings.TrimSpace` farklı karakterleri kırpıyor; brief sınırında arayüz ile sunucu farklı karar verebiliyor |
| 6 | düşük | 7 (eksik test) / 5 | ~/Desktop/case_study_claude/backend/internal/provider/client.go:120-126 | Retry-After tarihinin yanıtın `Date` başlığına göre okunması istemci düzeyinde test edilmiyor |
| 6 | düşük | 7 (olası flaky) | backend/internal/dispatch/dispatcher.go:332-338, worker/metrics_test.go:51-52 | Sayaç commit'ten sonra, ayrı bir adımda artıyor. Finalizer ve `waitDone`, son `Inc`'ten önce bitirip scrape edebilir |
| 6 | düşük | 7 | ~/Desktop/case_study_claude/backend/internal/campaign/expand_test.go:61-101 | Testler iddia ettiklerinden azını kanıtlıyor: paylaşım ve SKIP LOCKED sınanmıyor, e2e'deki 
| 6 | düşük | 7 | backend/internal/worker/languages_test.go:158, 166-173, 177 | A/B testinin bazı assert'leri gevşek ya da eksik |
| 6 | düşük | Geç kalıp yeni slot alan mesajda kira sonu kontrolü yok ([dispatcher.go:204](backend/internal/dispatch/dispatcher.go:204)). | Yeni slottan sonra aynı kontrol yapılır. |
| 6 | düşük | R36g | ratelimit.go:74-82; ~/Desktop/case_study_claude/backend/internal/api/campaigns.go:292-307 | LLM'e hiç ulaşmayan istekler de jeton harcıyor: 428 ya da 409 sürüm hatası, 404, GENERATION_IN_PROGRESS |
| 6 | düşük | Sade Türkçe (D29 Dil) | web/src/components/SegmentPanel.vue:273-275 | Yedek modelin teknik kimliği (`served_model`) kitle panelinde gösteriliyor |
| 6 | düşük | [CampaignView.vue:41](web/src/views/CampaignView.vue:41) ↔ [service.go:302](backend/internal/campaign/service.go:302) | JS `trim()` ile Go `TrimSpace` farklı karakterleri kırpıyor (U+FEFF, U+0085). Brief sınırında arayüz 
| 6 | düşük | data-test çakışması | SendDashboard.vue:214, ChannelToggles.vue:28 | Gönderimden sonra aynı sayfada iki `data-test=
| 6 | düşük | doküman | ~/Desktop/case_study_claude/README.md:113 | 
| 6 | orta | 7 (R8d, R13) | ~/Desktop/case_study_claude/web/src/__tests__/ui-gaps.spec.ts:210-219; ~/Desktop/case_study_claude/web/src/components/ContentPanel.vue:160; ~/Desktop/case_study_claude/web/src/components/ContentEditor.vue:21, 51-56 | `contentDirty`'nin kayıttan sonra sıfırlandığ
| 6 | orta | 7, 3 (R30d, R28e) | ~/Desktop/case_study_claude/backend/internal/api/content_test.go:291-296 | R30d testi adların LLM'e gitmediğini sınamıyor. content.v1 için golden istek testi yok. |
| 6 | orta | D28 arayüz (olası) | web/src/views/CampaignView.vue:185-192; SchedulePanel.vue:90-105 | Planlı kampanyanın sayfası başlama anında yenilenmiyor; sayfa yeniden yüklenene kadar 
| 6 | orta | R30d testi adların LLM'e gitmediğini sınamıyor; içerik isteği için golden test yok | Zarfta değer olmadığını sınayan golden test |
| 6 | orta | ek (canlı durum) | backend/internal/live/live.go:262 | `Read`'in zaman sınırı yok. Yanıt vermeden asılı kalan bir DB'de bayat işareti hiç yayımlanmıyor ve pano 
| 7 | Düşük | `backend/internal/api/campaigns.go:403-411` | `/events` yazımlarında süre sınırı yok (içerik akışında 10 sn var). | nginx'siz bir istemci okumayı bırakırsa goroutine ve abonelik süresiz kalır. Kapanışta takılan bir yazım drain'i 10 sn'ye kadar tutar. nginx arkasında `send_timeout` 60 sn bunu sınırlar
| 7 | Düşük | `content/sets.go:77-84`, `:168` | Onarım istemindeki yollar düz alanlarla uyuşmuyor. | Şema hatası `/en__sms_text`, içerik hatası `/en/sms_text` diyor; modelin çıktısında ikinci yol yok ve prompt eşlemeyi anlatmıyor. İngilizce set onarımları daha sık başarısız olabilir (R25). | Olası | Yeni (D30) |
| 7 | Düşük | `dispatch/dispatcher.go:111, 198` | `lastSlot` `UnixNano` ile duvar saatinde tutuluyor, slot anları monoton saatte | Host saati X kadar geri atlarsa (NTP adımı) kanal X süre yeni kiralama yapmaz | Olası | Yeni |
| 7 | Orta | SegmentPanel.vue:24, :73-89, :31, :209-218; ContentPanel.vue:55-61; campaign.ts:67 | Kitle hatası bileşenin kendi içinde tutuluyor. Üretim sürerken listeye gidip dönülürse hata eski (kapanmış) bileşene düşüyor ve yeni sayfada görünmüyor. Süre sayacı 
| 7 | düşük (olası) | 4 (D1, S37) | ~/Desktop/case_study_claude/backend/internal/dispatch/dispatcher.go:121-123 ve queue.go:40-55 | SIGTERM'de iptal edilen Lease ifadesi sunucuda commit olmuş olabilir. Kira dolunca mesajın crash_count'u artar |
| 7 | düşük (olası) | 5 (R17a) | ~/Desktop/case_study_claude/backend/internal/dispatch/classify.go:58-66 | 408 kalıcı hata (rejected) sayılıyor, hiç yeniden denenmiyor |
| 7 | düşük (olası) | flakiness | ~/Desktop/case_study_claude/web/nginx/nginx.conf:28 + sample-brief.e2e.ts:81 | api yeniden başlarken IP değişirse nginx'in 10 sn'lik DNS önbelleği yeniden bağlanmayı 15 sn sınırına yaklaştırır |
| 7 | düşük | 2 · CLAUDE.md 
| 7 | düşük | 4 | backend/internal/dispatch/prepare.go:75-77, migrations/00009:12 | Alan başına `coalesce`, eksik set ya da alan olursa sessizce Türkçeye düşüyor; DB CHECK yalnızca anahtarları denetliyor |
| 7 | düşük | 5 (D9) | ratelimit.go:75 | Zaman kararı `time.Now()` ile veriliyor. Bu, D9'un 
| 7 | düşük | 5 (R36g) | ~/Desktop/case_study_claude/web/src/components/ContentPanel.vue:132-136 | RATE_LIMITED'de 
| 7 | düşük | 7 (eksik test) | api/languages_test.go, web/src/__tests__/languages.spec.ts | Yeni davranışların bir kısmının testi yok (ayrıntı aşağıda) |
| 7 | düşük | 7 (zayıf assert) | AudienceCounts.vue:40; e2e/sample-brief.e2e.ts:44-45; redesign.spec.ts:122-123 | 
| 7 | düşük | D25 semantiği | backend/internal/campaign/generate.go:74 | Yorumlanamayan brief (API 422 `SEGMENT_UNINTERPRETABLE`) `scc_llm_runs_total{result=
| 7 | düşük | Kapanışta iptal edilen kiralama ifadesi veritabanında yine de commit olmuş olabilir. O zaman mesajlar 30 sn bekler ve çökme sayaçları artar. | Kiralama kapanıştan bağımsız çalışır; kapanış başladıysa alınanlar hemen bırakılır. |
| 7 | düşük | R8e bilgi doğruluğu | web/src/components/ContentEditor.vue:33-36, 52-56 | Parça notu render edilmemiş şablonla hesaplanıyor; boş SMS için 
| 7 | düşük | [api-smoke.sh:106](scripts/api-smoke.sh:106) | Kampanya kimliği psql sorgusunun metnine gömülüyor. Kimlik regex'le süzüldüğü için bugün güvenli, ama 
| 7 | düşük | doküman | ~/Desktop/case_study_claude/backend/internal/dispatch/enqueue.go:17-27 | Yorumlar ve doküman satırları hâlâ 
| 7 | orta | 7 (eksik test) | backend/internal/api/schedule_test.go:128-147 | Planlıyken reddedilmesi gereken yollardan yalnızca PATCH, PUT content ve send sınanmış. PUT segment, POST segment/content (üretim) ve approve backend'de sınanmamış; #1-#4'ün de testi yok |
| 7 | orta | 7 | backend/internal/dispatch/hardening_test.go; backend/internal/segment/segment_test.go:291-308 | Yeni davranışların bir kısmının testi yok: ExpandWith ve Backoff, dispatcher paniği, Prepare hatasında poll beklemesi, Apply/Prepare zaman sınırı, encode/body hatasının tek mesajı düşürmesi, geçersiz operatör
| 7 | orta | 7, 3 (R30b) | ~/Desktop/case_study_claude/web/src/components/RecipientPreview.vue:66 | Alıcı adını gösteren ilk bileşenin `<img onerror>` adla frontend testi yok. |
| 7 | orta | Önizlemede `<img onerror>` adın bileşen testi yok (tarayıcıda doğruladım, otomatik testi yok) | Vitest |
| 8 | Düşük | CampaignView.vue:136-139, :202-203 | Sürüm çakışmasında 
| 8 | Düşük | `api/respond.go:87-101`, `campaign/service.go:294` | İstek gövdesi hatalarında ayrıştırıcının ve şema denetçisinin serbest metni (`detail`) istemciye gidiyor. | Bozuk JSON ya da PUT /segment'te bilinmeyen alan: `json: unknown field ...` metni `params.detail`'de döner. LLM yolunda `publicParams` bunu siliyor. |
| 8 | Düşük | `backend/internal/api/respond.go:35-37` | İstemcinin bıraktığı istek 503 `UNAVAILABLE` olarak `scc_http_requests_total{code=
| 8 | Düşük | `campaign/schedule.go:148-201`; `approve.go:313-347` | Başlarken hazır olma (en uzun değerler) yeniden ölçülmüyor | 30 gün sonra başlayan planın kitlesine daha uzun adlı biri girer. O kişi adsız (geri dönüş metniyle, 
| 8 | düşük (olası) | 2 / bölme | backend/internal/dispatch/enqueue.go:63 | Hash girdisi, Postgres'in `$1`'in tipini uuid diye çıkarmasına dayanıyor |
| 8 | düşük (olası) | 4 · R35a | ~/Desktop/case_study_claude/backend/internal/campaign/expand.go:49 | `Rollback(context.WithoutCancel(ctx))` için süre sınırı yok |
| 8 | düşük (olası) | [api-smoke.sh:37](scripts/api-smoke.sh:37) | curl'ün 20 sn'lik sınırı LLM'in 30 sn'lik çağrı süresinden kısa. Gerçek Claude ile yanlış FAIL verebilir ve ücretli çağrı boşa gider. | Düzelt: segment çağrısına ayrı süre sınırı. |
| 8 | düşük (olası) | liste dışı · D21, R28f | ~/Desktop/case_study_claude/scripts/api-smoke.sh:37, 39, 107 | `--max-time 20`, D20'deki 30 sn çağrı ve 100 sn adım süresinden kısa; claude modunda yanlış FAIL verebilir |
| 8 | düşük | 3 (UI) | ~/Desktop/case_study_claude/web/src/components/SegmentPanel.vue:163-179; ~/Desktop/case_study_claude/web/src/components/ContentPanel.vue:128-137 | Banner gizlenince boş sarmalayıcı div kalıyor. Eski metin görünmüyor. |
| 8 | düşük | 3 / R10f | backend/internal/campaign/content.go:358, ContentEditor.vue:276-278 | En kötü durum önizlemesi yalnızca Türkçe set için var; İngilizce sekmede de 
| 8 | düşük | 3, R32d | ~/Desktop/case_study_claude/backend/internal/campaign/llmcalls.go:53-57; ~/Desktop/case_study_claude/web/src/components/LLMCallsPanel.vue:77-118 | /llm-calls bütün kayıtları sınırsız döndürüyor. Her ham çıktı 64 KiB'a kadar çıkabiliyor ve kapalı `<details>` içinde d
| 8 | düşük | 3/zaman | web/src/components/SchedulePanel.vue:27-28 | `min` ve `max`, `Date.now()`'a bakan bağımlılıksız computed'lar; bileşen açık kaldıkça bayatlıyor |
| 8 | düşük | 7 (zayıf assert) | web/src/__tests__/send-flow.spec.ts:327 | Grafik testi yalnızca `d` niteliğinin `M` ile başladığını kontrol ediyor |
| 8 | düşük | Bayat durum | web/src/components/ContentEditor.vue:187-205 | 
| 8 | düşük | D2, R15d | ~/Desktop/case_study_claude/backend/internal/dispatch/dispatcher.go:38, 146-168 | SEND_RATE_PER_SECOND 1–2 iken 64 mesajlık parti kira süresine sığmıyor. Slotlar boşa gidiyor ve verim sınırın yaklaşık %40–78'inde kalıyor |
| 8 | düşük | D25 semantiği | backend/internal/dispatch/dispatcher.go:227-238 | `SlotMiss`, yeni slot alınmasa da sayılıyor (tries>=3 ile release, ya da Reserve hatası). Help metni ve D25'in 
| 8 | düşük | Hız sınırı 1–2/sn'ye düşürülürse 64'lük parti 30 sn'lik kiraya sığmıyor; gerçek hız sınırın %40–78'inde kalıyor. | Parti boyu kiraya sığan slot sayısıyla sınırlanır. |
| 8 | düşük | Liste dışı (R10g) | ~/Desktop/case_study_claude/backend/internal/campaign/service.go:399-407 ve ~/Desktop/case_study_claude/backend/internal/content/render.go:35-37 | `{{` içeren CTA kabul ediliyor ve gönderilen e-postaya aynen giriyor |
| 8 | düşük | ek (çökme) | backend/internal/dispatch/dispatcher.go:199, 225 | `c.send` ve `c.settle` goroutine'leri recover'ın kapsamında değil |
| 8 | düşük | güvenlik | ~/Desktop/case_study_claude/scripts/e2e.sh:31 | `--ipc=host`; `--cap-drop ALL` ve `no-new-privileges` yok. Yığının geri kalanı sertleştirilmiş |
| 8 | orta | 7, 5 (R26b) | ~/Desktop/case_study_claude/backend/internal/llm/stream.go:232-236 | Akışlı çağrıda akış başlamadan gelen 429 ve Retry-After yolu test edilmiyor. |
| 8 | orta | Akışlı adımda 429 ve Retry-After yolu test edilmiyor | `rate_limited_once` ve `rate_limited_long` akış testleri |
| 9 | Düşük | ContentPanel.vue:195-204; campaign.ts:233-242 | İçerik üretimi hatası elle içerik kaydedildikten sonra da ekranda kalıyor. 
| 9 | Düşük | `backend/internal/campaign/service.go:347-349`, `backend/internal/api/campaigns.go:251` | `limit` 100'ün üstündeyse ya da sayı değilse sessizce 20 olur: 100'e kırpılmaz, 422 de dönmez. | `?limit=150` 20 satır döndürür. | Okundu | Yeni |
| 9 | Düşük | `campaign/expand.go` → `dispatch/enqueue.go:59-71` | S39 ve D3'teki 
| 9 | Düşük | `llm/stream.go:209-215` | Bitmiş bir akış, adım süresi tam o anda dolarsa `step_timeout` sayılıyor. | `message_stop` geldikten hemen sonra 100 sn dolar: geçerli çıktı atılır. | Olası | Yeni |
| 9 | düşük | 1 (Y4), R36b | ~/Desktop/case_study_claude/backend/internal/campaign/approve.go:195 ve ~/Desktop/case_study_claude/web/src/components/ApprovalPanel.vue:109 | Not, şema kontrolünden sonra NFC'ye çevriliyor; NFC'de uzayan bir not DB CHECK'ine takılıp 500 dönüyor. Arayüzdeki `maxlength` 
| 9 | düşük | 1 | ~/Desktop/case_study_claude/web/src/components/BriefEditor.vue:20-24 ve ~/Desktop/case_study_claude/web/src/components/CharCounter.vue:9 | Brief sayacı kırpılmamış metni sayıyor; sunucu ve buton kırpılmış metni ölçüyor |
| 9 | düşük | 4 (R39b) | web/src/stores/campaign.ts:288-295 | `unschedule` eylem anahtarını tutmuyor. Yanıtı kaybolan iptal tekrarlanınca başarılı olduğu hâlde 409 `INVALID_TRANSITION` gösteriliyor |
| 9 | düşük | 5 (D9) | backend/internal/campaign/backoff.go:32 | Backoff kararı `time.Now` ile veriliyor, `clock.app_now()` ile değil |
| 9 | düşük | 5 (R36g) | ~/Desktop/case_study_claude/web/src/components/ErrorBanner.vue:23-24, 38; ~/Desktop/case_study_claude/web/src/i18n/errors.ts:38, 80 | `retry_after` yoksa ya da sayı değilse geri sayım başlamıyor, banner hiç kapanmıyor ve metinde 
| 9 | düşük | 7 (R26f) | ~/Desktop/case_study_claude/backend/internal/api/llm_errors_test.go:37, 66-77; ~/Desktop/case_study_claude/web/src/__tests__/errors.spec.ts:36-40 | Akış matrisi 15 hata sınıfının yalnızca 7'sini sınıyor, yorumu ise 
| 9 | düşük | 7 | web/src/__tests__/languages.spec.ts:107 | Form doğrudan submit ediliyor; iki setle 
| 9 | düşük | D25 metrik doğruluğu (olası) | backend/internal/dispatch/dispatcher.go:332-341 | Apply commit olur ama yanıt bağlantı koptuğu için gelmezse, tekrar deneme `ok=false` alıyor. Sonuç sayılmıyor ve log yanlışlıkla 
| 9 | düşük | Ekran yorumu / doküman uyumu | web/src/views/CampaignView.vue:374-383, web/src/components/StepRail.vue:151-160 | 640 px altında adım notları gizli, özet de 960 px altında gizli; D29 ve koddaki yorum 
| 9 | düşük | Onay notu NFC'den önce ölçülüyor: NFC'de uzayan nadir karakterlerle veritabanı kısıtına takılıp 500 dönüyor. Arayüzdeki `maxlength` da UTF-16 birimi sayıyor. | NFC'den sonra kod noktasıyla ölçülür ve 422 döner; arayüzde rune sayacı. |
| 9 | düşük | [mockllm.go:183](backend/internal/mockllm/mockllm.go:183) | `_once` senaryoları aynı brief'le ikinci denemede bozulmuyor. README 
| 9 | düşük | gezinme | StepRail.vue:48; CampaignView.vue:146-149, 234-237; CampaignSummary.vue:84-88 | Ölü bağlantılar: `#step-send` gönderimden önce, `#step-approval` sonra yok. 
| 9 | düşük | liste dışı · R29d, D21 | ~/Desktop/case_study_claude/backend/internal/mockllm/mockllm.go:93-102, 175, 183 | `_once` senaryoları aynı brief'le ikinci denemede bozulmuyor; demoda onarım bir kez görünüyor |
| 9 | düşük | robustluk | ~/Desktop/case_study_claude/scripts/e2e.sh:25,42 | `mktemp -d` dizini hiç silinmiyor; trap yok, Ctrl-C'de arka plandaki `docker run` ve konteyner sürebilir |
| 9 | orta | 7 (D15, D3) | ~/Desktop/case_study_claude/backend/internal/content/render.go:44-48 | Abonelik token'ının deterministik olduğu ve anahtara bağlı HMAC olduğu test edilmiyor. |
| 9 | orta | Abonelik token'ının deterministik ve anahtara bağlı olduğu test edilmiyor | Birim testi |

```

### Araç çağrısı: Bash

```
{
 "command": "cut -c1-260 ~/.claude/projects/-Users-<kullanici>-Desktop-case-study-claude/5e0b3c44-c337-419f-84a1-1c1c5db697b2/tool-results/bx9tkiaq5.txt | sed -n '10,200p'",
 "description": "View remaining extracted rows"
}
```

#### Araç sonucu

```
<persisted-output>
Output too large (35.4KB). Full output saved to: ~/.claude/projects/-Users-<kullanici>-Desktop-case-study-claude/5e0b3c44-c337-419f-84a1-1c1c5db697b2/tool-results/bbw55crhx.txt

Preview (first 2KB):
| 2 | orta | 4 (yarış; R1 
| 2 | orta | 4 · R6c, Y5, R4e, D8 | ~/Desktop/case_study_claude/backend/internal/campaign/expand.go:70-77 | 202'den sonra, genişletmeden önce izni kalkan kişi için ne mesaj ne `skipped` kaydı oluşuyor. `queued` hiçbir yerde saklanmıyor,
| 2 | orta | 5, 7 · R26b, R26f | ~/Desktop/case_study_claude/backend/internal/llm/runner_test.go:223-238; mockllm.go:308-310; testkit/stack.go:78 | Test edilmeyenler: HTTP tarihi biçimi, `retry-after-ms`, 60 sn tavanı, adıma sığmayan `retr
| 2 | orta | 7 (R28f) | ~/Desktop/case_study_claude/scripts/smoke-live.sh:28-35; ~/Desktop/case_study_claude/.github/workflows/ci.yml:41-60 | smoke-live'ın kuru koşusu (`SMOKE_LIVE_DRY_RUN=1`) hiçbir otomatik adımda koşmuyor;
| 2 | orta | 7 (eksik test) | ~/Desktop/case_study_claude/backend/internal/campaign/approve.go:224,230 ve ~/Desktop/case_study_claude/backend/internal/dispatch/prepare.go:63,128-136 | SMS altbilgisinin onayda dondurulup worker ren
| 2 | orta | 7 (eksik test) | backend/internal/campaign/content.go:402-423 | Önizlemenin Go tarafı (`variantFor` / `abBucket`) SQL'le aynı kolu verdiğini sınayan bir test yok |
| 2 | orta | 7 (eksik test) | backend/internal/dispatch/queue_test.go:214, 325, 362; worker/metrics_test.go | `Ended`, `Reclaimed`, `SlotMiss`, `scc_queue_oldest_seconds`, `Crash`/`StartWorker`/`Proxied` hiçbir testte sınanmıyor; `ended` dönüşü her test
| 2 | orta | 7 | ~/Desktop/case_study_claude/web/e2e/sample-brief.e2e.ts:73-84 | Restart'ın gönderim sürerken olduğu doğrulanmıyor; kampanya restart'tan önce biterse test yine geçer ve R20d'yi sınamamış olur |
| 2 | orta | Bir denemesi belirsiz kalan mesajda alıcının izni sonradan kalkarsa mesaj 
| 2 | orta | R25c, veri kaybı (olası, eskiden de var olabilir) | web/src/components/ContentPanel.vue:73-81, 154-159 | Elle yazma açıkken 
...
</persisted-output>

[Tam çıktı, bbw55crhx.txt:]
| 2 | orta | 4 (yarış; R1 
| 2 | orta | 4 · R6c, Y5, R4e, D8 | ~/Desktop/case_study_claude/backend/internal/campaign/expand.go:70-77 | 202'den sonra, genişletmeden önce izni kalkan kişi için ne mesaj ne `skipped` kaydı oluşuyor. `queued` hiçbir yerde saklanmıyor,
| 2 | orta | 5, 7 · R26b, R26f | ~/Desktop/case_study_claude/backend/internal/llm/runner_test.go:223-238; mockllm.go:308-310; testkit/stack.go:78 | Test edilmeyenler: HTTP tarihi biçimi, `retry-after-ms`, 60 sn tavanı, adıma sığmayan `retr
| 2 | orta | 7 (R28f) | ~/Desktop/case_study_claude/scripts/smoke-live.sh:28-35; ~/Desktop/case_study_claude/.github/workflows/ci.yml:41-60 | smoke-live'ın kuru koşusu (`SMOKE_LIVE_DRY_RUN=1`) hiçbir otomatik adımda koşmuyor;
| 2 | orta | 7 (eksik test) | ~/Desktop/case_study_claude/backend/internal/campaign/approve.go:224,230 ve ~/Desktop/case_study_claude/backend/internal/dispatch/prepare.go:63,128-136 | SMS altbilgisinin onayda dondurulup worker ren
| 2 | orta | 7 (eksik test) | backend/internal/campaign/content.go:402-423 | Önizlemenin Go tarafı (`variantFor` / `abBucket`) SQL'le aynı kolu verdiğini sınayan bir test yok |
| 2 | orta | 7 (eksik test) | backend/internal/dispatch/queue_test.go:214, 325, 362; worker/metrics_test.go | `Ended`, `Reclaimed`, `SlotMiss`, `scc_queue_oldest_seconds`, `Crash`/`StartWorker`/`Proxied` hiçbir testte sınanmıyor; `ended` dönüşü her test
| 2 | orta | 7 | ~/Desktop/case_study_claude/web/e2e/sample-brief.e2e.ts:73-84 | Restart'ın gönderim sürerken olduğu doğrulanmıyor; kampanya restart'tan önce biterse test yine geçer ve R20d'yi sınamamış olur |
| 2 | orta | Bir denemesi belirsiz kalan mesajda alıcının izni sonradan kalkarsa mesaj 
| 2 | orta | R25c, veri kaybı (olası, eskiden de var olabilir) | web/src/components/ContentPanel.vue:73-81, 154-159 | Elle yazma açıkken 
| 2 | orta | [runner_test.go:223](backend/internal/llm/runner_test.go:223) | Hiç testi olmayan dallar: HTTP tarihi biçimi, `retry-after-ms`, adıma sığmayan bekleme, üretimdeki ±%20 geri çekilme. #1 bu yüzden yakalanmadı. | Düzelt: tablo testleri, ve
| 2 | orta | `{{{first_name}}` şablonu ve 
| 2 | orta | ek (yanıltan arayüz, R20a) | web/src/components/SendDashboard.vue:33, 305, 426-427 | Bitişte akış kapanınca son hız değerleri ekranda donuyor. Tamamlanmış kampanyada 
| 2 | orta | erişilebilirlik regresyonu | web/src/styles/base.css:103-109 | `input:focus { outline: none }` checkbox'ların klavye odak göstergesini neredeyse görünmez yapıyor |
| 2 | yüksek | 4 (CAS, D13) | backend/internal/campaign/schedule.go:91-94; DECISIONS.md:983 | Plan ve iptal sürümü artırmadığı için ABA sorunu var: eski sekmedeki 
| 3 | Düşük | `backend/internal/campaign/llmcalls.go:53-68` | `/llm-calls` sayfalanmaz. Bütün ham çıktılar (her biri en fazla 64 KiB) belleğe alınıp tek yanıtta döner. | Bir kampanyada yüzlerce yeniden üretim olursa (istemci başına dakikada 10
| 3 | Düşük | `campaign/expand.go:32-46`; `worker/run.go:40-48` | Kalıcı genişletme hatasının bekleme süresi ya da son durumu yok | Bir kampanyanın Enqueue'su her seferinde hata verirse kampanya sonsuza dek `sending` ve 
| 3 | Orta | Bütün kampanya sayfası (`onBeforeRouteLeave` ya da `beforeunload` hiç yok); ContentEditor.vue:132-138 | Kaydedilmemiş içerik, brief taslağı ve segment değer formu sayfadan çıkınca sessizce kayboluyor. | Metin düzenlenirken üst menüd
| 3 | Orta | `segment/compile.go:49-80`, `worker/run.go:50-57`, `worker/run.go:85-95` | Derleyici kayıtlı kuralı yeniden doğrulamıyor. Bilinmeyen alan sıfır `Field`'la sayım dalına düşüyor. | (a) `window_days` ya da `value` yoksa nil deref panic. W
| 3 | düşük (olası) | 3 (R32) | ~/Desktop/case_study_claude/backend/internal/llm/runner.go:409, ~/Desktop/case_study_claude/backend/internal/llm/stream.go:207, ~/Desktop/case_study_claude/backend/internal/campai
| 3 | düşük | Bitti tanımı (R47) | ~/Desktop/case_study_claude/DECISIONS.md:34; ~/Desktop/case_study_claude/docs/architecture.md:528; ratelimit_test.go:13 | İstemci başı sınırlayıcının kararı DECISIONS'ta ve architec
| 3 | düşük | Madde 7; D2, D25 | ~/Desktop/case_study_claude/backend/internal/dispatch/pacing_test.go:52-60 | `held` yalnızca bekletmenin yapıldığını kanıtlar. Örtüşmenin gerçekten oluştuğu ve erken kalan gönderimin sayaca yazı
| 3 | düşük | R53, D30 (arayüz) | web/src/components/SendDashboard.vue:86-95 | 
| 3 | orta | 1 (R9a, R9b, Y4) | ~/Desktop/case_study_claude/backend/internal/content/content.go:87-120 | 
| 3 | orta | 2 / ek (D5) | backend/internal/segment/compile.go:58-67, 69-74, 91-98 | Geçersiz operatör yalnızca `language` için FALSE oluyor. `city` için IN, sayım alanları için `>=` olarak derleniyor |
| 3 | orta | 4 (R13, D31) | web/src/components/SendDialog.vue:118; web/src/components/SchedulePanel.vue:174 (ApprovalPanel.vue:196) | Gönder diyaloğu ya da plan formu açıldıktan sonra içerik düzenlenirse 
| 3 | orta | 4 (R39f, R5c) | ~/Desktop/case_study_claude/web/src/components/SegmentPanel.vue:93, 102-105, 118-121, 218 | `failedSave`, 
| 3 | orta | 4 (atomiklik) | backend/internal/campaign/schedule.go:162-168 | Kitle boşsa transaction geri alınıyor, sonra ayrı bir sorguyla `ScheduleFailed` yazılıyor. Arada iptal edip yeniden planlanan kampanyayı bu sorgu `approved`'a çevirebilir (ola
| 3 | orta | 4, 7 (D8, R34a, R34c, R43e) | ~/Desktop/case_study_claude/backend/internal/dispatch/state.go:36-64 ve classify_test.go:13-44 | Mesaj geçiş tablosu SQL'de kullanılmıyor. Tablo testi haritayı yalnızca elle yazılmış bir kopyas
| 3 | orta | 5/robustluk | ~/Desktop/case_study_claude/scripts/e2e.sh:45-49 | `up --wait api` başarısız olursa döngü her turda api'yi yeniden durdurup başlatır; çıktı /dev/null'a gittiği için neden görünmez |
| 3 | orta | 7 (test altyapısının doğruluğu) | backend/internal/testkit/full.go:79-87; dispatcher.go:114-118, 330-349 | `Crash` gerçek kill -9 değil: drain bütçesinden (3 sn) sonra send/write goroutine'leri yaşamaya devam ediyor ve kira bitene kadar 
| 3 | orta | 7 | ~/Desktop/case_study_claude/backend/internal/migrations/00006_send_expansion.sql:8-13 | Yeni güvencelerin testi yok: CHECK kısıtı, mevcut satırlarda geri doldurma, yarıda kalan genişletmenin geri alınıp baştan yapılma
| 3 | orta | 7 | backend/internal/worker/languages_test.go:53-63 | İngilizce mesajların gerçekten İngilizce metinle gittiği doğrulanmıyor; yalnızca sistem satırlarına bakılıyor, SMS'e hiç bakılmıyor |
| 3 | orta | 7 · R26e, R26f | ~/Desktop/case_study_claude/backend/internal/llm/runner.go:316-320, 382-384; campaign/generate.go:60 | Bağlantı hatası, adım zaman aşımı ve istemcinin bağlantıyı kesmesi sınıflarının testi yok |
| 3 | orta | Mesaj geçiş tablosu SQL'de kullanılmıyor; durumlar SQL'e sabit metin olarak yazılmış ([state.go:36](backend/internal/dispatch/state.go:36)). Tablo testi tabloyu yalnızca kendi kopyasıyla karşılaştırıyor. | SQL'deki durumlar tablodan 
| 3 | orta | Yalnızca `{{last_name}}`'den oluşan SMS, konu ya da gövde kabul ediliyor; soyadı boş alıcıya boş metin gider ([content.go:87](backend/internal/content/content.go:87)) | Render sonrası en az 1 karakter şartı |
| 3 | orta | Yerleşim kayması (D29 iddiası) | web/src/components/ContentPanel.vue:128-133; web/src/components/ContentEditor.vue:230-244, 239-244 | Akış sırasında taslak kartın tam genişliğinde; sonuç gelince sağdaki dar sütuna geçiyor ve SMS altb
| 3 | orta | [runner.go:316](backend/internal/llm/runner.go:316), [generate.go:60](backend/internal/campaign/generate.go:60) | Testi olmayan sınıflar: bağlantı hatası, adım zaman aşımı, istemcinin bağlantıyı kesmesi (R26e). Kesmeden sonra kira bır
| 3 | orta | regresyon (R20a) | web/src/components/SendDashboard.vue:210-269, 310 | Varsayılan görünümde kanal başına 
| 4 | Düşük | `backend/internal/api/schedule.go:40,85`, `backend/internal/campaign/schedule.go:79-100`, `web/src/stores/campaign.ts:313` | Planlama ve iptal sürümü artırmaz. Bu yüzden (sürüm, an, gövde) aynı kalır ve kayıtlı yanıtın tekrarı (
| 4 | Düşük | `campaign/schedule.go:118-119, 159-161`; `worker/run.go:57-64` | `LIMIT 20 ORDER BY send_at`, bozuk planlar varken diğerlerini aç bırakıyor. `FOR UPDATE` SKIP LOCKED'sız; StartDue ve finalizer kontrol havuzunda | En erken 20 bozuk plan so
| 4 | Orta | ApprovalPanel.vue:132; ContentEditor.vue:281; SendDialog.vue:98-102; SchedulePanel.vue:66-78; campaign.ts:279 | 409 sonrası çıkış yok. VERSION_CONFLICT metni 
| 4 | Orta-düşük | `campaign/llmcalls.go:45-72` | `GET /llm-calls` sayfasız; her satırda 64 KiB'a kadar `raw_output` var, hepsi belleğe alınıyor. | Bir istemci dakikada 10 üretim yapabilir. Saatlerce üretim yapılan bir kampanyada binlerce çağrı b
| 4 | düşük (olası) | 4 (R16b, R17f) | ~/Desktop/case_study_claude/backend/internal/dispatch/dispatcher.go:197,273-277,298-300 | `fits()` son denemedeki durum sorgusunun süresini kira bütçesine katmıyor; kira dolarsa sağlayıcıya 7. is
| 4 | düşük (olası) | 4 · D1 | ~/Desktop/case_study_claude/backend/internal/campaign/expand.go:28-39 | Expand ilk hatada dönüyor ve her geçişte en eski kampanyayı seçiyor. Kalıcı hata veren tek bir kampanya, ondan sonraki bütün ka
| 4 | düşük | 6 (R36e, D31) | backend/internal/api/gate.go:57, 153-161 | api'nin istek kapısı panik değerini serbest metin olarak logluyor (`stringify`). D31 ise panik değerinin yalnızca türüyle yazılmasını istiyor (`logx.PanicValue`). |
| 4 | düşük | D30 (arayüz) | web/src/components/SendDashboard.vue:328-330 | A/B notu, A/B testi olmayan Türkçe+İngilizce kampanyada da görünüyor |
| 4 | düşük | Doküman doğruluğu; D2 | ~/Desktop/case_study_claude/DECISIONS.md:132-137, ~/Desktop/case_study_claude/docs/architecture.md:100 ve 481, ~/Desktop/case_study_claude/docs/api.md:347 | Metinde kesinl
| 4 | düşük | R36g, D10 | ~/Desktop/case_study_claude/backend/internal/api/ratelimit.go:38-44, 57-59 | X-Real-IP, isteği gönderen kim olursa olsun kabul ediliyor. nginx'i atlayan bir istemci sınırı aşar ve haritayı büyütür. Haritada
| 4 | düşük | proxy doğruluğu | backend/internal/testkit/proxy.go:71-84 | `Restore`, kesilen portu yeniden dinlemeye çalışıyor; port bu arada başka bir soket tarafından alınabilir (olası flaky `t.Fatalf`). 
| 4 | orta | 1 (R8b, R9b, D22) | ~/Desktop/case_study_claude/web/src/components/ContentEditor.vue:26 | Arayüzdeki gövde sayacı 
| 4 | orta | 3 / R12, R9e | backend/internal/content/facts.go:188 | İngilizce sette modelin yazdığı abonelik satırı yakalanmıyor; D30 
| 4 | orta | 3 / doküman | ~/Desktop/case_study_claude/scripts/e2e.sh (tamamı) | Sağlayıcı kontrol edilmiyor: `.env`'de key varken `LLM_PROVIDER=auto` gerçek Claude'u seçer. 192/215 ve taslak sayısı tutmayabilir; `make screenshots` READ
| 4 | orta | 4 (R39b, D13) | ~/Desktop/case_study_claude/web/src/components/ErrorBanner.vue:59-66; ~/Desktop/case_study_claude/web/src/components/SegmentPanel.vue:109-113 | Banner'daki 
| 4 | orta | 4 / D28 Düzenleme | backend/internal/campaign/schedule.go:52-54, 76-79; web/src/components/SchedulePanel.vue:111 | Planlama üretim kirasını (gen lease) kontrol etmiyor; Gönder ediyor. Üretim sürerken plan kabul ediliyor, üretimin sonucu so
| 4 | orta | 4, 7 · R33d, D13, D20 | ~/Desktop/case_study_claude/backend/internal/campaign/repo.go:117-121, 133-137, 154 | Kira süresinin dolduğu yollar test edilmiyor: süresi dolan kiranın yeniden alınması ve kirayı kaybeden üretimin y
| 4 | orta | 5 kez çöken mesajın yeniden gönderilmeden sağlayıcı kaydıyla sonuçlanması (S38) hiçbir testte yok. | Worker testi: sağlayıcıda kaydı olan ve olmayan iki durum. |
| 4 | orta | 7 (D1, D4, S38) | ~/Desktop/case_study_claude/backend/internal/dispatch/prepare.go:36-42 ve dispatcher.go:139-142, 269-277 | 5 kez çöken mesajın yeniden gönderilmediği ve sağlayıcının kaydıyla sonuçlandığı hiçbir test
| 4 | orta | 7 (eksik / zayıf test) | backend/internal/api/api_test.go:402-405 | `status=draft&limit=1` assert'i süzgeç olmadan da geçer; süzgeç ile imlecin birlikte kullanımı (`$3, $4`) test edilmiyor |
| 4 | orta | Arayüzün gövde sayacı 
| 4 | orta | Madde 7: yeni davranışın testi yok | web/src/views/CampaignView.vue:96-107; web/src/__tests__/redesign.spec.ts:233-241 | Üst şeritteki 
| 4 | orta | [repo.go:117](backend/internal/campaign/repo.go:117) | Kira süresinin dolduğu yollar test edilmiyor. Süresi dolan kira başka bir üretime geçebilmeli, kirayı kaybeden üretim de yazamamalı. Mantık doğru ama testle sabitlenmemiş. | Düzel
| 4 | orta | ek (yanlış kampanya) | web/src/views/CampaignView.vue:32-36, 40-41 | Bileşen id değişince yeniden kullanılıyor; `editingBrief`, `draftBrief` ve `saveError` sıfırlanmıyor. A'nın brief taslağı B'ye kaydedilebilir |
| 5 | Düşük | `api/content.go:63-95` | Observer kanala bağlam seçmeden, bloklayarak yazıyor. | Handler `done`'ı beklemeden çıkarsa (handler'da panic) üretim goroutine'i dolu kanalda sonsuza dek takılır; iptal kanal yazmasını açmaz. Ayrıca yava�
| 5 | Düşük | `campaign/schedule.go:117`; `cmd/scc/main.go:152` | D28'in kitle dondurması (users üzerinde tam segment sorgusu) 4 bağlantılı kontrol havuzunda koşuyor. D2 ve main.go yorumu bu havuzu 
| 5 | Düşük | `docs/api.md:20`, DECISIONS D10 ve D13 | Belgeler kayıtlı yanıt tekrarının yalnızca oluşturma, onay ve gönderde olduğunu söylüyor. Kod `POST` ve `DELETE /schedule`'da da tekrarlıyor. | `api.md`'yi okuyan, planlama isteğinin tekrar
| 5 | Orta | SchedulePanel.vue:39; ApprovalPanel.vue:34-43, :185; SegmentPanel.vue:31-32 | Bu sekmenin kendi içerik akışı diğer panellerin 
| 5 | düşük | 4 · D9 | ~/Desktop/case_study_claude/backend/internal/campaign/approve.go:297 | Sayım kendi `clock.app_now()`'unu okuyor. `send_started_at` ile eşit olması, skew'in iki ifade arasında değişmemesine bağlı |
| 5 | düşük | 7 (D4 ile D24 çelişkisi) | ~/Desktop/case_study_claude/backend/internal/testkit/send_check.sql:26-39 ve ~/Desktop/case_study_claude/scripts/send-check.sh:81 | 
| 5 | düşük | 7 (gevşek assert) | backend/internal/worker/metrics_test.go:72-79 | Gauge için `<` kullanılıyor. `finished` ve `responses` için toplam kontrolü yok; DB'de karşılığı olmayan bir etiket kombinasyonuna düşen fazla sayım yakalanmaz |
| 5 | düşük | Bakım; D2, D25 | ~/Desktop/case_study_claude/backend/internal/metrics/metrics.go:60, dispatcher.go:26 ve 231-234 | Metriğin Help metni, `LateTolerance` yorumu ve `send()` yorumu yeni davranışı anlatmıyor. |
| 5 | düşük | D28 (kapsam dışı madde) | web/src/components/SchedulePanel.vue:48-53; web/src/i18n/tr.ts:44-57 | Formun en erken anı dakikaya kırpılıyor. Gösterilen en erken an seçilince sunucu `SEND_AT_IN_PAST` döndürüyor. |
| 5 | düşük | D30 (arayüz) | web/src/components/RecipientPreview.vue:74, 103, 106 | Önizleme A kolunu 
| 5 | düşük | R36g | ratelimit.go:14-15, 30, 49; ~/Desktop/case_study_claude/docs/api.md:399 | Kod (GCRA: art arda N, sonra 60/N sn'de bir) kayan bir dakikada 2N−1 üretime izin veriyor. Belgeler 
| 5 | düşük | Sade Türkçe (D29 Dil) | web/src/components/SendDashboard.vue:287 | Pazarlamacıya 
| 5 | orta (olası) | 7 / flakiness | ~/Desktop/case_study_claude/web/e2e/sample-brief.e2e.ts:52-56 | Akan taslaklar CDP gidiş-dönüşleriyle örnekleniyor; örnekleme hızı makineye bağlı, ≥5 marjı yavaş CI'da daralır |
| 5 | orta | 1, 7 (eksik test) | web/src/__tests__/redesign.spec.ts:70-77 | `campaignTitle` testinde emoji, NFD girdi ya da kesme sınırında iki birimlik karakter vektörü yok |
| 5 | orta | 3 / R13 | web/src/i18n/errors.ts:97, web/src/components/ErrorBanner.vue:75, ApprovalPanel.vue:95 | Alan hatalarında set adı kayboluyor; `/en/email_body` hatası Türkçe metnin hatasıyla aynı görünüyor |
| 5 | orta | 4 / ek (kira) | backend/internal/dispatch/dispatcher.go:136-144 | `safeRound` panikte kiralanan partiyi bırakmıyor. Kira dolunca bütün partinin crash_count'u artıyor; 5 tekrar sonunda masum mesajlar `failed(exhausted)` oluyor |
| 5 | orta | 5 (worker döngüsü) | backend/internal/campaign/schedule.go:125-129; backend/internal/worker/run.go:55-56 | Hep hata veren bir plan, kendinden sonraki bütün planları kalıcı olarak durduruyor (head-of-line). Hata her saniye kampanya kimliği
| 5 | orta | 7 (D3, S30, R18d) | ~/Desktop/case_study_claude/backend/internal/mockprovider/provider_test.go:159-182 | Test 
| 5 | orta | 7 (R33a, R39b) | ~/Desktop/case_study_claude/web/src/__tests__/ui-gaps.spec.ts:81-93; ~/Desktop/case_study_claude/web/src/views/NewCampaignView.vue:29-33 | Form değişince yeni anahtar üretildiğini sınayan test yo
| 5 | orta | 7 (R33c, D22) | ~/Desktop/case_study_claude/backend/internal/api/content_test.go:243-274 | PUT /content için iki test yok: eski If-Match → 409, kitle yokken SEGMENT_REQUIRED. |
| 5 | orta | 7 · R32a, D20 | ~/Desktop/case_study_claude/backend/internal/llm/runner_test.go:392 | Golden test prompt metnini doğruladığı dosyanın kendisinden okuyor; yayımlanmış prompt'un değişmezliği sabitlenmiyor |
| 5 | orta | Mock-provider'da anahtar devralındığında eski sahibin geç kabulünün reddi (409, S30) hiçbir testte çalışmıyor. | Devralma ve geç kabul testi; tek kabul kalmalı. |
| 5 | orta | [runner_test.go:392](backend/internal/llm/runner_test.go:392) | Golden test beklenen prompt metnini, doğruladığı dosyanın kendisinden okuyor. `segment.v1.txt` yerinde değiştirilse test yine geçer. | Düzelt: yayımlanmış her prompt'un ö
| 5 | orta | `PUT /content` için eski If-Match ve kitle yokken kayıt testleri yok | İki DB testi |
| 6 | Düşük | `backend/internal/api/*`, `backend/internal/db/db.go` | `statement_timeout` ya da istek süre sınırı yok; yalnızca `connect_timeout=5` var. Hub sorgusu da süresiz. | Postgres durmaz ama yanıt vermezse (`docker pause`, kilit beklemesi) is
| 6 | Düşük | `campaign/content_repo.go:69-74`, `campaign/content.go:375` | Önizlemedeki İngilizce en kötü durum, Türkçe geri dönüş uzunluğuna göre boşaltılmış değerlerle hesaplanıyor. | En uzun ad 16 kod noktası: boşaltılır, 
| 6 | Düşük | `dispatch/queue.go:45`; `dispatcher.go:422-427, 137-142`; `dispatch/resolve.go:22-23` | `crash_count` çökme dışı olaylarla da artıyor: başarısız Release (DB kesintisi), yanıtı kaybolan kiralama, kiradan uzun DB kesintisi, DB saatini
| 6 | Orta | CampaignView.vue:102-104 | Brief kaydedilince eski kitle ve içerik olduğu gibi kalıyor; 
| 6 | düşük (olası) | 4 (D2, S37) | ~/Desktop/case_study_claude/backend/internal/dispatch/dispatcher.go:204-213 | Geç kalıp yeni slot alan mesajda kira sonu kontrolü yok |
| 6 | düşük (olası) | Veri yarışı (soru 4) | ~/Desktop/case_study_claude/backend/internal/dispatch/ratelimit.go:68, ~/Desktop/case_study_claude/backend/internal/dispatch/export_test.go:17-21 | Üretim kodunda testin değiş
| 6 | düşük | (takılma; listede değil) | backend/internal/api/ratelimit.go:115-129 | DNS hata verirken `ProxyTrust` her LLM isteğinde mutex tutarak 1 sn'lik bir arama yapıyor; LLM istekleri sıraya giriyor. |
| 6 | düşük | 1 | backend/internal/campaign/content.go:434-437 | Prompt zarfındaki `max_length` yalnızca Türkçe geri dönüş metniyle ölçülüyor; İngilizce 
| 6 | düşük | 1 · R1, Y4 | ~/Desktop/case_study_claude/web/src/views/CampaignView.vue:41 ↔ backend/internal/campaign/service.go:302 | JS `trim()` ile Go `strings.TrimSpace` farklı karakterleri kırpıyor; brief sınırında arayüz ile su
| 6 | düşük | 7 (eksik test) / 5 | ~/Desktop/case_study_claude/backend/internal/provider/client.go:120-126 | Retry-After tarihinin yanıtın `Date` başlığına göre okunması istemci düzeyinde test edilmiyor |
| 6 | düşük | 7 (olası flaky) | backend/internal/dispatch/dispatcher.go:332-338, worker/metrics_test.go:51-52 | Sayaç commit'ten sonra, ayrı bir adımda artıyor. Finalizer ve `waitDone`, son `Inc`'ten önce bitirip scrape edebilir |
| 6 | düşük | 7 | ~/Desktop/case_study_claude/backend/internal/campaign/expand_test.go:61-101 | Testler iddia ettiklerinden azını kanıtlıyor: paylaşım ve SKIP LOCKED sınanmıyor, e2e'deki 
| 6 | düşük | 7 | backend/internal/worker/languages_test.go:158, 166-173, 177 | A/B testinin bazı assert'leri gevşek ya da eksik |
| 6 | düşük | Geç kalıp yeni slot alan mesajda kira sonu kontrolü yok ([dispatcher.go:204](backend/internal/dispatch/dispatcher.go:204)). | Yeni slottan sonra aynı kontrol yapılır. |
| 6 | düşük | R36g | ratelimit.go:74-82; ~/Desktop/case_study_claude/backend/internal/api/campaigns.go:292-307 | LLM'e hiç ulaşmayan istekler de jeton harcıyor: 428 ya da 409 sürüm hatası, 404, GENERATION_IN_PROGRESS |
| 6 | düşük | Sade Türkçe (D29 Dil) | web/src/components/SegmentPanel.vue:273-275 | Yedek modelin teknik kimliği (`served_model`) kitle panelinde gösteriliyor |
| 6 | düşük | [CampaignView.vue:41](web/src/views/CampaignView.vue:41) ↔ [service.go:302](backend/internal/campaign/service.go:302) | JS `trim()` ile Go `TrimSpace` farklı karakterleri kırpıyor (U+FEFF, U+0085). Brief sınırında arayüz 
| 6 | düşük | data-test çakışması | SendDashboard.vue:214, ChannelToggles.vue:28 | Gönderimden sonra aynı sayfada iki `data-test=
| 6 | düşük | doküman | ~/Desktop/case_study_claude/README.md:113 | 
| 6 | orta | 7 (R8d, R13) | ~/Desktop/case_study_claude/web/src/__tests__/ui-gaps.spec.ts:210-219; ~/Desktop/case_study_claude/web/src/components/ContentPanel.vue:160; ~/Desktop/case_study_claude/web/src/components/
| 6 | orta | 7, 3 (R30d, R28e) | ~/Desktop/case_study_claude/backend/internal/api/content_test.go:291-296 | R30d testi adların LLM'e gitmediğini sınamıyor. content.v1 için golden istek testi yok. |
| 6 | orta | D28 arayüz (olası) | web/src/views/CampaignView.vue:185-192; SchedulePanel.vue:90-105 | Planlı kampanyanın sayfası başlama anında yenilenmiyor; sayfa yeniden yüklenene kadar 
| 6 | orta | R30d testi adların LLM'e gitmediğini sınamıyor; içerik isteği için golden test yok | Zarfta değer olmadığını sınayan golden test |
| 6 | orta | ek (canlı durum) | backend/internal/live/live.go:262 | `Read`'in zaman sınırı yok. Yanıt vermeden asılı kalan bir DB'de bayat işareti hiç yayımlanmıyor ve pano 
| 7 | Düşük | `backend/internal/api/campaigns.go:403-411` | `/events` yazımlarında süre sınırı yok (içerik akışında 10 sn var). | nginx'siz bir istemci okumayı bırakırsa goroutine ve abonelik süresiz kalır. Kapanışta takılan bir yazım dra
| 7 | Düşük | `content/sets.go:77-84`, `:168` | Onarım istemindeki yollar düz alanlarla uyuşmuyor. | Şema hatası `/en__sms_text`, içerik hatası `/en/sms_text` diyor; modelin çıktısında ikinci yol yok ve prompt eşlemeyi anlatmıyor. İngilizce se
| 7 | Düşük | `dispatch/dispatcher.go:111, 198` | `lastSlot` `UnixNano` ile duvar saatinde tutuluyor, slot anları monoton saatte | Host saati X kadar geri atlarsa (NTP adımı) kanal X süre yeni kiralama yapmaz | Olası | Yeni |
| 7 | Orta | SegmentPanel.vue:24, :73-89, :31, :209-218; ContentPanel.vue:55-61; campaign.ts:67 | Kitle hatası bileşenin kendi içinde tutuluyor. Üretim sürerken listeye gidip dönülürse hata eski (kapanmış) bileşene düşüyor ve yeni sayfada görün
| 7 | düşük (olası) | 4 (D1, S37) | ~/Desktop/case_study_claude/backend/internal/dispatch/dispatcher.go:121-123 ve queue.go:40-55 | SIGTERM'de iptal edilen Lease ifadesi sunucuda commit olmuş olabilir. Kira dolunca mesajın crash_count'u ar
| 7 | düşük (olası) | 5 (R17a) | ~/Desktop/case_study_claude/backend/internal/dispatch/classify.go:58-66 | 408 kalıcı hata (rejected) sayılıyor, hiç yeniden denenmiyor |
| 7 | düşük (olası) | flakiness | ~/Desktop/case_study_claude/web/nginx/nginx.conf:28 + sample-brief.e2e.ts:81 | api yeniden başlarken IP değişirse nginx'in 10 sn'lik DNS önbelleği yeniden bağlanmayı 15 sn sınırına yaklaştırır |
| 7 | düşük | 2 · CLAUDE.md 
| 7 | düşük | 4 | backend/internal/dispatch/prepare.go:75-77, migrations/00009:12 | Alan başına `coalesce`, eksik set ya da alan olursa sessizce Türkçeye düşüyor; DB CHECK yalnızca anahtarları denetliyor |
| 7 | düşük | 5 (D9) | ratelimit.go:75 | Zaman kararı `time.Now()` ile veriliyor. Bu, D9'un 
| 7 | düşük | 5 (R36g) | ~/Desktop/case_study_claude/web/src/components/ContentPanel.vue:132-136 | RATE_LIMITED'de 
| 7 | düşük | 7 (eksik test) | api/languages_test.go, web/src/__tests__/languages.spec.ts | Yeni davranışların bir kısmının testi yok (ayrıntı aşağıda) |
| 7 | düşük | 7 (zayıf assert) | AudienceCounts.vue:40; e2e/sample-brief.e2e.ts:44-45; redesign.spec.ts:122-123 | 
| 7 | düşük | D25 semantiği | backend/internal/campaign/generate.go:74 | Yorumlanamayan brief (API 422 `SEGMENT_UNINTERPRETABLE`) `scc_llm_runs_total{result=
| 7 | düşük | Kapanışta iptal edilen kiralama ifadesi veritabanında yine de commit olmuş olabilir. O zaman mesajlar 30 sn bekler ve çökme sayaçları artar. | Kiralama kapanıştan bağımsız çalışır; kapanış başladıysa alınanlar hemen bıra
| 7 | düşük | R8e bilgi doğruluğu | web/src/components/ContentEditor.vue:33-36, 52-56 | Parça notu render edilmemiş şablonla hesaplanıyor; boş SMS için 
| 7 | düşük | [api-smoke.sh:106](scripts/api-smoke.sh:106) | Kampanya kimliği psql sorgusunun metnine gömülüyor. Kimlik regex'le süzüldüğü için bugün güvenli, ama 
| 7 | düşük | doküman | ~/Desktop/case_study_claude/backend/internal/dispatch/enqueue.go:17-27 | Yorumlar ve doküman satırları hâlâ 
| 7 | orta | 7 (eksik test) | backend/internal/api/schedule_test.go:128-147 | Planlıyken reddedilmesi gereken yollardan yalnızca PATCH, PUT content ve send sınanmış. PUT segment, POST segment/content (üretim) ve approve backend'de sınanmamış; #1-#4'ü
| 7 | orta | 7 | backend/internal/dispatch/hardening_test.go; backend/internal/segment/segment_test.go:291-308 | Yeni davranışların bir kısmının testi yok: ExpandWith ve Backoff, dispatcher paniği, Prepare hatasında poll beklemesi, Apply/Prepare zaman 
| 7 | orta | 7, 3 (R30b) | ~/Desktop/case_study_claude/web/src/components/RecipientPreview.vue:66 | Alıcı adını gösteren ilk bileşenin `<img onerror>` adla frontend testi yok. |
| 7 | orta | Önizlemede `<img onerror>` adın bileşen testi yok (tarayıcıda doğruladım, otomatik testi yok) | Vitest |
| 8 | Düşük | CampaignView.vue:136-139, :202-203 | Sürüm çakışmasında 
| 8 | Düşük | `api/respond.go:87-101`, `campaign/service.go:294` | İstek gövdesi hatalarında ayrıştırıcının ve şema denetçisinin serbest metni (`detail`) istemciye gidiyor. | Bozuk JSON ya da PUT /segment'te bilinmeyen alan: `json: unknown field 
| 8 | Düşük | `backend/internal/api/respond.go:35-37` | İstemcinin bıraktığı istek 503 `UNAVAILABLE` olarak `scc_http_requests_total{code=
| 8 | Düşük | `campaign/schedule.go:148-201`; `approve.go:313-347` | Başlarken hazır olma (en uzun değerler) yeniden ölçülmüyor | 30 gün sonra başlayan planın kitlesine daha uzun adlı biri girer. O kişi adsız (geri dönüş metniyle, 
| 8 | düşük (olası) | 2 / bölme | backend/internal/dispatch/enqueue.go:63 | Hash girdisi, Postgres'in `$1`'in tipini uuid diye çıkarmasına dayanıyor |
| 8 | düşük (olası) | 4 · R35a | ~/Desktop/case_study_claude/backend/internal/campaign/expand.go:49 | `Rollback(context.WithoutCancel(ctx))` için süre sınırı yok |
| 8 | düşük (olası) | [api-smoke.sh:37](scripts/api-smoke.sh:37) | curl'ün 20 sn'lik sınırı LLM'in 30 sn'lik çağrı süresinden kısa. Gerçek Claude ile yanlış FAIL verebilir ve ücretli çağrı boşa gider. | Düzelt: segment çağrısına ayrı
| 8 | düşük (olası) | liste dışı · D21, R28f | ~/Desktop/case_study_claude/scripts/api-smoke.sh:37, 39, 107 | `--max-time 20`, D20'deki 30 sn çağrı ve 100 sn adım süresinden kısa; claude modunda yanlış FAIL verebilir |
| 8 | düşük | 3 (UI) | ~/Desktop/case_study_claude/web/src/components/SegmentPanel.vue:163-179; ~/Desktop/case_study_claude/web/src/components/ContentPanel.vue:128-137 | Banner gizlenince boş sarmalayıcı div kalıyor. Eski m
| 8 | düşük | 3 / R10f | backend/internal/campaign/content.go:358, ContentEditor.vue:276-278 | En kötü durum önizlemesi yalnızca Türkçe set için var; İngilizce sekmede de 
| 8 | düşük | 3, R32d | ~/Desktop/case_study_claude/backend/internal/campaign/llmcalls.go:53-57; ~/Desktop/case_study_claude/web/src/components/LLMCallsPanel.vue:77-118 | /llm-calls bütün kayıtları sınırsız döndürüyor
| 8 | düşük | 3/zaman | web/src/components/SchedulePanel.vue:27-28 | `min` ve `max`, `Date.now()`'a bakan bağımlılıksız computed'lar; bileşen açık kaldıkça bayatlıyor |
| 8 | düşük | 7 (zayıf assert) | web/src/__tests__/send-flow.spec.ts:327 | Grafik testi yalnızca `d` niteliğinin `M` ile başladığını kontrol ediyor |
| 8 | düşük | Bayat durum | web/src/components/ContentEditor.vue:187-205 | 
| 8 | düşük | D2, R15d | ~/Desktop/case_study_claude/backend/internal/dispatch/dispatcher.go:38, 146-168 | SEND_RATE_PER_SECOND 1–2 iken 64 mesajlık parti kira süresine sığmıyor. Slotlar boşa gidiyor ve verim sınırın yaklaşık %40
| 8 | düşük | D25 semantiği | backend/internal/dispatch/dispatcher.go:227-238 | `SlotMiss`, yeni slot alınmasa da sayılıyor (tries>=3 ile release, ya da Reserve hatası). Help metni ve D25'in 
| 8 | düşük | Hız sınırı 1–2/sn'ye düşürülürse 64'lük parti 30 sn'lik kiraya sığmıyor; gerçek hız sınırın %40–78'inde kalıyor. | Parti boyu kiraya sığan slot sayısıyla sınırlanır. |
| 8 | düşük | Liste dışı (R10g) | ~/Desktop/case_study_claude/backend/internal/campaign/service.go:399-407 ve ~/Desktop/case_study_claude/backend/internal/content/render.go:35-37 | `{{` içeren CTA kabul ediliyor ve gönderi
| 8 | düşük | ek (çökme) | backend/internal/dispatch/dispatcher.go:199, 225 | `c.send` ve `c.settle` goroutine'leri recover'ın kapsamında değil |
| 8 | düşük | güvenlik | ~/Desktop/case_study_claude/scripts/e2e.sh:31 | `--ipc=host`; `--cap-drop ALL` ve `no-new-privileges` yok. Yığının geri kalanı sertleştirilmiş |
| 8 | orta | 7, 5 (R26b) | ~/Desktop/case_study_claude/backend/internal/llm/stream.go:232-236 | Akışlı çağrıda akış başlamadan gelen 429 ve Retry-After yolu test edilmiyor. |
| 8 | orta | Akışlı adımda 429 ve Retry-After yolu test edilmiyor | `rate_limited_once` ve `rate_limited_long` akış testleri |
| 9 | Düşük | ContentPanel.vue:195-204; campaign.ts:233-242 | İçerik üretimi hatası elle içerik kaydedildikten sonra da ekranda kalıyor. 
| 9 | Düşük | `backend/internal/campaign/service.go:347-349`, `backend/internal/api/campaigns.go:251` | `limit` 100'ün üstündeyse ya da sayı değilse sessizce 20 olur: 100'e kırpılmaz, 422 de dönmez. | `?limit=150` 20 satır döndürür. | Okundu | Y
| 9 | Düşük | `campaign/expand.go` → `dispatch/enqueue.go:59-71` | S39 ve D3'teki 
| 9 | Düşük | `llm/stream.go:209-215` | Bitmiş bir akış, adım süresi tam o anda dolarsa `step_timeout` sayılıyor. | `message_stop` geldikten hemen sonra 100 sn dolar: geçerli çıktı atılır. | Olası | Yeni |
| 9 | düşük | 1 (Y4), R36b | ~/Desktop/case_study_claude/backend/internal/campaign/approve.go:195 ve ~/Desktop/case_study_claude/web/src/components/ApprovalPanel.vue:109 | Not, şema kontrolünden sonra NFC'ye çevriliyor; NFC'
| 9 | düşük | 1 | ~/Desktop/case_study_claude/web/src/components/BriefEditor.vue:20-24 ve ~/Desktop/case_study_claude/web/src/components/CharCounter.vue:9 | Brief sayacı kırpılmamış metni sayıyor; sunucu ve buton kırpıl
| 9 | düşük | 4 (R39b) | web/src/stores/campaign.ts:288-295 | `unschedule` eylem anahtarını tutmuyor. Yanıtı kaybolan iptal tekrarlanınca başarılı olduğu hâlde 409 `INVALID_TRANSITION` gösteriliyor |
| 9 | düşük | 5 (D9) | backend/internal/campaign/backoff.go:32 | Backoff kararı `time.Now` ile veriliyor, `clock.app_now()` ile değil |
| 9 | düşük | 5 (R36g) | ~/Desktop/case_study_claude/web/src/components/ErrorBanner.vue:23-24, 38; ~/Desktop/case_study_claude/web/src/i18n/errors.ts:38, 80 | `retry_after` yoksa ya da sayı değilse geri sayım başlamıyor, b
| 9 | düşük | 7 (R26f) | ~/Desktop/case_study_claude/backend/internal/api/llm_errors_test.go:37, 66-77; ~/Desktop/case_study_claude/web/src/__tests__/errors.spec.ts:36-40 | Akış matrisi 15 hata sınıfının yalnızca 7'sini 
| 9 | düşük | 7 | web/src/__tests__/languages.spec.ts:107 | Form doğrudan submit ediliyor; iki setle 
| 9 | düşük | D25 metrik doğruluğu (olası) | backend/internal/dispatch/dispatcher.go:332-341 | Apply commit olur ama yanıt bağlantı koptuğu için gelmezse, tekrar deneme `ok=false` alıyor. Sonuç sayılmıyor ve log yanlışlıkla 
| 9 | düşük | Ekran yorumu / doküman uyumu | web/src/views/CampaignView.vue:374-383, web/src/components/StepRail.vue:151-160 | 640 px altında adım notları gizli, özet de 960 px altında gizli; D29 ve koddaki yorum 
| 9 | düşük | Onay notu NFC'den önce ölçülüyor: NFC'de uzayan nadir karakterlerle veritabanı kısıtına takılıp 500 dönüyor. Arayüzdeki `maxlength` da UTF-16 birimi sayıyor. | NFC'den sonra kod noktasıyla ölçülür ve 422 döner; arayüzde r
| 9 | düşük | [mockllm.go:183](backend/internal/mockllm/mockllm.go:183) | `_once` senaryoları aynı brief'le ikinci denemede bozulmuyor. README 
| 9 | düşük | gezinme | StepRail.vue:48; CampaignView.vue:146-149, 234-237; CampaignSummary.vue:84-88 | Ölü bağlantılar: `#step-send` gönderimden önce, `#step-approval` sonra yok. 
| 9 | düşük | liste dışı · R29d, D21 | ~/Desktop/case_study_claude/backend/internal/mockllm/mockllm.go:93-102, 175, 183 | `_once` senaryoları aynı brief'le ikinci denemede bozulmuyor; demoda onarım bir kez görünüyor |
| 9 | düşük | robustluk | ~/Desktop/case_study_claude/scripts/e2e.sh:25,42 | `mktemp -d` dizini hiç silinmiyor; trap yok, Ctrl-C'de arka plandaki `docker run` ve konteyner sürebilir |
| 9 | orta | 7 (D15, D3) | ~/Desktop/case_study_claude/backend/internal/content/render.go:44-48 | Abonelik token'ının deterministik olduğu ve anahtara bağlı HMAC olduğu test edilmiyor. |
| 9 | orta | Abonelik token'ının deterministik ve anahtara bağlı olduğu test edilmiyor | Birim testi |

```

### Araç çağrısı: Bash

```
{
 "command": "cut -c1-230 ~/.claude/projects/-Users-<kullanici>-Desktop-case-study-claude/5e0b3c44-c337-419f-84a1-1c1c5db697b2/tool-results/bx9tkiaq5.txt | sed -n '20,90p'",
 "description": "View rows part 2"
}
```

#### Araç sonucu

```
| 2 | orta | [runner_test.go:223](backend/internal/llm/runner_test.go:223) | Hiç testi olmayan dallar: HTTP tarihi biçimi, `retry-after-ms`, adıma sığmayan bekleme, üretimdeki ±%20 geri çekilme. #1 bu yüzden yakalanmadı.
| 2 | orta | `{{{first_name}}` şablonu ve 
| 2 | orta | ek (yanıltan arayüz, R20a) | web/src/components/SendDashboard.vue:33, 305, 426-427 | Bitişte akış kapanınca son hız değerleri ekranda donuyor. Tamamlanmış kampanyada 
| 2 | orta | erişilebilirlik regresyonu | web/src/styles/base.css:103-109 | `input:focus { outline: none }` checkbox'ların klavye odak göstergesini neredeyse görünmez yapıyor |
| 2 | yüksek | 4 (CAS, D13) | backend/internal/campaign/schedule.go:91-94; DECISIONS.md:983 | Plan ve iptal sürümü artırmadığı için ABA sorunu var: eski sekmedeki 
| 3 | Düşük | `backend/internal/campaign/llmcalls.go:53-68` | `/llm-calls` sayfalanmaz. Bütün ham çıktılar (her biri en fazla 64 KiB) belleğe alınıp tek yanıtta döner. | Bir kampanyada yüzlerce yeniden üretim olursa
| 3 | Düşük | `campaign/expand.go:32-46`; `worker/run.go:40-48` | Kalıcı genişletme hatasının bekleme süresi ya da son durumu yok | Bir kampanyanın Enqueue'su her seferinde hata verirse kampanya sonsuza dek `sending` ve 
| 3 | Orta | Bütün kampanya sayfası (`onBeforeRouteLeave` ya da `beforeunload` hiç yok); ContentEditor.vue:132-138 | Kaydedilmemiş içerik, brief taslağı ve segment değer formu sayfadan çıkınca sessizce kayboluyor. | Me
| 3 | Orta | `segment/compile.go:49-80`, `worker/run.go:50-57`, `worker/run.go:85-95` | Derleyici kayıtlı kuralı yeniden doğrulamıyor. Bilinmeyen alan sıfır `Field`'la sayım dalına düşüyor. | (a) `window_days` ya da `v
| 3 | düşük (olası) | 3 (R32) | ~/Desktop/case_study_claude/backend/internal/llm/runner.go:409, ~/Desktop/case_study_claude/backend/internal/llm/stream.go:207, ~/Desktop/case_study_
| 3 | düşük | Bitti tanımı (R47) | ~/Desktop/case_study_claude/DECISIONS.md:34; ~/Desktop/case_study_claude/docs/architecture.md:528; ratelimit_test.go:13 | İstemci başı sınırlayıcının ka
| 3 | düşük | Madde 7; D2, D25 | ~/Desktop/case_study_claude/backend/internal/dispatch/pacing_test.go:52-60 | `held` yalnızca bekletmenin yapıldığını kanıtlar. Örtüşmenin gerçekten oluştuğu ve erken 
| 3 | düşük | R53, D30 (arayüz) | web/src/components/SendDashboard.vue:86-95 | 
| 3 | orta | 1 (R9a, R9b, Y4) | ~/Desktop/case_study_claude/backend/internal/content/content.go:87-120 | 
| 3 | orta | 2 / ek (D5) | backend/internal/segment/compile.go:58-67, 69-74, 91-98 | Geçersiz operatör yalnızca `language` için FALSE oluyor. `city` için IN, sayım alanları için `>=` olarak derleniyor |
| 3 | orta | 4 (R13, D31) | web/src/components/SendDialog.vue:118; web/src/components/SchedulePanel.vue:174 (ApprovalPanel.vue:196) | Gönder diyaloğu ya da plan formu açıldıktan sonra içerik düzenlenirse 
| 3 | orta | 4 (R39f, R5c) | ~/Desktop/case_study_claude/web/src/components/SegmentPanel.vue:93, 102-105, 118-121, 218 | `failedSave`, 
| 3 | orta | 4 (atomiklik) | backend/internal/campaign/schedule.go:162-168 | Kitle boşsa transaction geri alınıyor, sonra ayrı bir sorguyla `ScheduleFailed` yazılıyor. Arada iptal edip yeniden planlanan kampanyayı bu sorgu 
| 3 | orta | 4, 7 (D8, R34a, R34c, R43e) | ~/Desktop/case_study_claude/backend/internal/dispatch/state.go:36-64 ve classify_test.go:13-44 | Mesaj geçiş tablosu SQL'de kullanılmıyor. Tablo testi haritayı yalnız
| 3 | orta | 5/robustluk | ~/Desktop/case_study_claude/scripts/e2e.sh:45-49 | `up --wait api` başarısız olursa döngü her turda api'yi yeniden durdurup başlatır; çıktı /dev/null'a gittiği için neden gör�
| 3 | orta | 7 (test altyapısının doğruluğu) | backend/internal/testkit/full.go:79-87; dispatcher.go:114-118, 330-349 | `Crash` gerçek kill -9 değil: drain bütçesinden (3 sn) sonra send/write goroutine'leri yaşamaya deva
| 3 | orta | 7 | ~/Desktop/case_study_claude/backend/internal/migrations/00006_send_expansion.sql:8-13 | Yeni güvencelerin testi yok: CHECK kısıtı, mevcut satırlarda geri doldurma, yarıda kalan genişletmenin 
| 3 | orta | 7 | backend/internal/worker/languages_test.go:53-63 | İngilizce mesajların gerçekten İngilizce metinle gittiği doğrulanmıyor; yalnızca sistem satırlarına bakılıyor, SMS'e hiç bakılmıyor |
| 3 | orta | 7 · R26e, R26f | ~/Desktop/case_study_claude/backend/internal/llm/runner.go:316-320, 382-384; campaign/generate.go:60 | Bağlantı hatası, adım zaman aşımı ve istemcinin bağlantıyı kesmesi sın
| 3 | orta | Mesaj geçiş tablosu SQL'de kullanılmıyor; durumlar SQL'e sabit metin olarak yazılmış ([state.go:36](backend/internal/dispatch/state.go:36)). Tablo testi tabloyu yalnızca kendi kopyasıyla karşılaştırıyor.
| 3 | orta | Yalnızca `{{last_name}}`'den oluşan SMS, konu ya da gövde kabul ediliyor; soyadı boş alıcıya boş metin gider ([content.go:87](backend/internal/content/content.go:87)) | Render sonrası en az 1 karakter şartı
| 3 | orta | Yerleşim kayması (D29 iddiası) | web/src/components/ContentPanel.vue:128-133; web/src/components/ContentEditor.vue:230-244, 239-244 | Akış sırasında taslak kartın tam genişliğinde; sonuç gelince sağdaki da
| 3 | orta | [runner.go:316](backend/internal/llm/runner.go:316), [generate.go:60](backend/internal/campaign/generate.go:60) | Testi olmayan sınıflar: bağlantı hatası, adım zaman aşımı, istemcinin bağlantıyı kesmesi (R
| 3 | orta | regresyon (R20a) | web/src/components/SendDashboard.vue:210-269, 310 | Varsayılan görünümde kanal başına 
| 4 | Düşük | `backend/internal/api/schedule.go:40,85`, `backend/internal/campaign/schedule.go:79-100`, `web/src/stores/campaign.ts:313` | Planlama ve iptal sürümü artırmaz. Bu yüzden (sürüm, an, gövde) aynı kalır ve 
| 4 | Düşük | `campaign/schedule.go:118-119, 159-161`; `worker/run.go:57-64` | `LIMIT 20 ORDER BY send_at`, bozuk planlar varken diğerlerini aç bırakıyor. `FOR UPDATE` SKIP LOCKED'sız; StartDue ve finalizer kontrol havuzun
| 4 | Orta | ApprovalPanel.vue:132; ContentEditor.vue:281; SendDialog.vue:98-102; SchedulePanel.vue:66-78; campaign.ts:279 | 409 sonrası çıkış yok. VERSION_CONFLICT metni 
| 4 | Orta-düşük | `campaign/llmcalls.go:45-72` | `GET /llm-calls` sayfasız; her satırda 64 KiB'a kadar `raw_output` var, hepsi belleğe alınıyor. | Bir istemci dakikada 10 üretim yapabilir. Saatlerce üretim yapılan bir 
| 4 | düşük (olası) | 4 (R16b, R17f) | ~/Desktop/case_study_claude/backend/internal/dispatch/dispatcher.go:197,273-277,298-300 | `fits()` son denemedeki durum sorgusunun süresini kira bütçesine katmıyor; kir
| 4 | düşük (olası) | 4 · D1 | ~/Desktop/case_study_claude/backend/internal/campaign/expand.go:28-39 | Expand ilk hatada dönüyor ve her geçişte en eski kampanyayı seçiyor. Kalıcı hata veren tek bir kamp
| 4 | düşük | 6 (R36e, D31) | backend/internal/api/gate.go:57, 153-161 | api'nin istek kapısı panik değerini serbest metin olarak logluyor (`stringify`). D31 ise panik değerinin yalnızca türüyle yazılmasını istiyor (`
| 4 | düşük | D30 (arayüz) | web/src/components/SendDashboard.vue:328-330 | A/B notu, A/B testi olmayan Türkçe+İngilizce kampanyada da görünüyor |
| 4 | düşük | Doküman doğruluğu; D2 | ~/Desktop/case_study_claude/DECISIONS.md:132-137, ~/Desktop/case_study_claude/docs/architecture.md:100 ve 481, ~/Desktop/case_study_claude/do
| 4 | düşük | R36g, D10 | ~/Desktop/case_study_claude/backend/internal/api/ratelimit.go:38-44, 57-59 | X-Real-IP, isteği gönderen kim olursa olsun kabul ediliyor. nginx'i atlayan bir istemci sınırı aşar ve 
| 4 | düşük | proxy doğruluğu | backend/internal/testkit/proxy.go:71-84 | `Restore`, kesilen portu yeniden dinlemeye çalışıyor; port bu arada başka bir soket tarafından alınabilir (olası flaky `t.Fatalf`). 
| 4 | orta | 1 (R8b, R9b, D22) | ~/Desktop/case_study_claude/web/src/components/ContentEditor.vue:26 | Arayüzdeki gövde sayacı 
| 4 | orta | 3 / R12, R9e | backend/internal/content/facts.go:188 | İngilizce sette modelin yazdığı abonelik satırı yakalanmıyor; D30 
| 4 | orta | 3 / doküman | ~/Desktop/case_study_claude/scripts/e2e.sh (tamamı) | Sağlayıcı kontrol edilmiyor: `.env`'de key varken `LLM_PROVIDER=auto` gerçek Claude'u seçer. 192/215 ve taslak sayısı tutmaya
| 4 | orta | 4 (R39b, D13) | ~/Desktop/case_study_claude/web/src/components/ErrorBanner.vue:59-66; ~/Desktop/case_study_claude/web/src/components/SegmentPanel.vue:109-113 | Banner'daki 
| 4 | orta | 4 / D28 Düzenleme | backend/internal/campaign/schedule.go:52-54, 76-79; web/src/components/SchedulePanel.vue:111 | Planlama üretim kirasını (gen lease) kontrol etmiyor; Gönder ediyor. Üretim sürerken plan kabul
| 4 | orta | 4, 7 · R33d, D13, D20 | ~/Desktop/case_study_claude/backend/internal/campaign/repo.go:117-121, 133-137, 154 | Kira süresinin dolduğu yollar test edilmiyor: süresi dolan kiranın yeniden alınması v
| 4 | orta | 5 kez çöken mesajın yeniden gönderilmeden sağlayıcı kaydıyla sonuçlanması (S38) hiçbir testte yok. | Worker testi: sağlayıcıda kaydı olan ve olmayan iki durum. |
| 4 | orta | 7 (D1, D4, S38) | ~/Desktop/case_study_claude/backend/internal/dispatch/prepare.go:36-42 ve dispatcher.go:139-142, 269-277 | 5 kez çöken mesajın yeniden gönderilmediği ve sağlayıcının kaydıyla
| 4 | orta | 7 (eksik / zayıf test) | backend/internal/api/api_test.go:402-405 | `status=draft&limit=1` assert'i süzgeç olmadan da geçer; süzgeç ile imlecin birlikte kullanımı (`$3, $4`) test edilmiyor |
| 4 | orta | Arayüzün gövde sayacı 
| 4 | orta | Madde 7: yeni davranışın testi yok | web/src/views/CampaignView.vue:96-107; web/src/__tests__/redesign.spec.ts:233-241 | Üst şeritteki 
| 4 | orta | [repo.go:117](backend/internal/campaign/repo.go:117) | Kira süresinin dolduğu yollar test edilmiyor. Süresi dolan kira başka bir üretime geçebilmeli, kirayı kaybeden üretim de yazamamalı. Mantık doğru ama t
| 4 | orta | ek (yanlış kampanya) | web/src/views/CampaignView.vue:32-36, 40-41 | Bileşen id değişince yeniden kullanılıyor; `editingBrief`, `draftBrief` ve `saveError` sıfırlanmıyor. A'nın brief taslağı B'ye kaydedil
| 5 | Düşük | `api/content.go:63-95` | Observer kanala bağlam seçmeden, bloklayarak yazıyor. | Handler `done`'ı beklemeden çıkarsa (handler'da panic) üretim goroutine'i dolu kanalda sonsuza dek takılır; iptal kanal yaz
| 5 | Düşük | `campaign/schedule.go:117`; `cmd/scc/main.go:152` | D28'in kitle dondurması (users üzerinde tam segment sorgusu) 4 bağlantılı kontrol havuzunda koşuyor. D2 ve main.go yorumu bu havuzu 
| 5 | Düşük | `docs/api.md:20`, DECISIONS D10 ve D13 | Belgeler kayıtlı yanıt tekrarının yalnızca oluşturma, onay ve gönderde olduğunu söylüyor. Kod `POST` ve `DELETE /schedule`'da da tekrarlıyor. | `api.md`'yi okuy
| 5 | Orta | SchedulePanel.vue:39; ApprovalPanel.vue:34-43, :185; SegmentPanel.vue:31-32 | Bu sekmenin kendi içerik akışı diğer panellerin 
| 5 | düşük | 4 · D9 | ~/Desktop/case_study_claude/backend/internal/campaign/approve.go:297 | Sayım kendi `clock.app_now()`'unu okuyor. `send_started_at` ile eşit olması, skew'in iki ifade arasında değişme
| 5 | düşük | 7 (D4 ile D24 çelişkisi) | ~/Desktop/case_study_claude/backend/internal/testkit/send_check.sql:26-39 ve ~/Desktop/case_study_claude/scripts/send-check.sh:81 | 
| 5 | düşük | 7 (gevşek assert) | backend/internal/worker/metrics_test.go:72-79 | Gauge için `<` kullanılıyor. `finished` ve `responses` için toplam kontrolü yok; DB'de karşılığı olmayan bir etiket kombinasyonuna dü
| 5 | düşük | Bakım; D2, D25 | ~/Desktop/case_study_claude/backend/internal/metrics/metrics.go:60, dispatcher.go:26 ve 231-234 | Metriğin Help metni, `LateTolerance` yorumu ve `send()` yorumu yeni davranışı 
| 5 | düşük | D28 (kapsam dışı madde) | web/src/components/SchedulePanel.vue:48-53; web/src/i18n/tr.ts:44-57 | Formun en erken anı dakikaya kırpılıyor. Gösterilen en erken an seçilince sunucu `SEND_AT_IN_PAST` döndür
| 5 | düşük | D30 (arayüz) | web/src/components/RecipientPreview.vue:74, 103, 106 | Önizleme A kolunu 
| 5 | düşük | R36g | ratelimit.go:14-15, 30, 49; ~/Desktop/case_study_claude/docs/api.md:399 | Kod (GCRA: art arda N, sonra 60/N sn'de bir) kayan bir dakikada 2N−1 üretime izin veriyor. Belgeler 
| 5 | düşük | Sade Türkçe (D29 Dil) | web/src/components/SendDashboard.vue:287 | Pazarlamacıya 
| 5 | orta (olası) | 7 / flakiness | ~/Desktop/case_study_claude/web/e2e/sample-brief.e2e.ts:52-56 | Akan taslaklar CDP gidiş-dönüşleriyle örnekleniyor; örnekleme hızı makineye bağlı, ≥5 marjı yavaş C
| 5 | orta | 1, 7 (eksik test) | web/src/__tests__/redesign.spec.ts:70-77 | `campaignTitle` testinde emoji, NFD girdi ya da kesme sınırında iki birimlik karakter vektörü yok |
| 5 | orta | 3 / R13 | web/src/i18n/errors.ts:97, web/src/components/ErrorBanner.vue:75, ApprovalPanel.vue:95 | Alan hatalarında set adı kayboluyor; `/en/email_body` hatası Türkçe metnin hatasıyla aynı görünüyor |
| 5 | orta | 4 / ek (kira) | backend/internal/dispatch/dispatcher.go:136-144 | `safeRound` panikte kiralanan partiyi bırakmıyor. Kira dolunca bütün partinin crash_count'u artıyor; 5 tekrar sonunda masum mesajlar `failed(exhau
| 5 | orta | 5 (worker döngüsü) | backend/internal/campaign/schedule.go:125-129; backend/internal/worker/run.go:55-56 | Hep hata veren bir plan, kendinden sonraki bütün planları kalıcı olarak durduruyor (head-of-line). Hat
| 5 | orta | 7 (D3, S30, R18d) | ~/Desktop/case_study_claude/backend/internal/mockprovider/provider_test.go:159-182 | Test
```

### Araç çağrısı: Bash

```
{
 "command": "cut -c1-210 ~/.claude/projects/-Users-<kullanici>-Desktop-case-study-claude/5e0b3c44-c337-419f-84a1-1c1c5db697b2/tool-results/bx9tkiaq5.txt | sed -n '90,200p'",
 "description": "View rows part 3"
}
```

#### Araç sonucu

```
| 5 | orta | 7 (D3, S30, R18d) | ~/Desktop/case_study_claude/backend/internal/mockprovider/provider_test.go:159-182 | Test 
| 5 | orta | 7 (R33a, R39b) | ~/Desktop/case_study_claude/web/src/__tests__/ui-gaps.spec.ts:81-93; ~/Desktop/case_study_claude/web/src/views/NewCampaignView.vue:29-33 | Form deği�
| 5 | orta | 7 (R33c, D22) | ~/Desktop/case_study_claude/backend/internal/api/content_test.go:243-274 | PUT /content için iki test yok: eski If-Match → 409, kitle yokken SEGMENT_REQUIRED. |
| 5 | orta | 7 · R32a, D20 | ~/Desktop/case_study_claude/backend/internal/llm/runner_test.go:392 | Golden test prompt metnini doğruladığı dosyanın kendisinden okuyor; yayımlanmış prompt'
| 5 | orta | Mock-provider'da anahtar devralındığında eski sahibin geç kabulünün reddi (409, S30) hiçbir testte çalışmıyor. | Devralma ve geç kabul testi; tek kabul kalmalı. |
| 5 | orta | [runner_test.go:392](backend/internal/llm/runner_test.go:392) | Golden test beklenen prompt metnini, doğruladığı dosyanın kendisinden okuyor. `segment.v1.txt` yerinde değiştirilse test yine 
| 5 | orta | `PUT /content` için eski If-Match ve kitle yokken kayıt testleri yok | İki DB testi |
| 6 | Düşük | `backend/internal/api/*`, `backend/internal/db/db.go` | `statement_timeout` ya da istek süre sınırı yok; yalnızca `connect_timeout=5` var. Hub sorgusu da süresiz. | Postgres durmaz ama ya
| 6 | Düşük | `campaign/content_repo.go:69-74`, `campaign/content.go:375` | Önizlemedeki İngilizce en kötü durum, Türkçe geri dönüş uzunluğuna göre boşaltılmış değerlerle hesaplanıyor. | En 
| 6 | Düşük | `dispatch/queue.go:45`; `dispatcher.go:422-427, 137-142`; `dispatch/resolve.go:22-23` | `crash_count` çökme dışı olaylarla da artıyor: başarısız Release (DB kesintisi), yanıtı kaybol
| 6 | Orta | CampaignView.vue:102-104 | Brief kaydedilince eski kitle ve içerik olduğu gibi kalıyor; 
| 6 | düşük (olası) | 4 (D2, S37) | ~/Desktop/case_study_claude/backend/internal/dispatch/dispatcher.go:204-213 | Geç kalıp yeni slot alan mesajda kira sonu kontrolü yok |
| 6 | düşük (olası) | Veri yarışı (soru 4) | ~/Desktop/case_study_claude/backend/internal/dispatch/ratelimit.go:68, ~/Desktop/case_study_claude/backend/internal/dispatch/exp
| 6 | düşük | (takılma; listede değil) | backend/internal/api/ratelimit.go:115-129 | DNS hata verirken `ProxyTrust` her LLM isteğinde mutex tutarak 1 sn'lik bir arama yapıyor; LLM istekleri sıraya giriy
| 6 | düşük | 1 | backend/internal/campaign/content.go:434-437 | Prompt zarfındaki `max_length` yalnızca Türkçe geri dönüş metniyle ölçülüyor; İngilizce 
| 6 | düşük | 1 · R1, Y4 | ~/Desktop/case_study_claude/web/src/views/CampaignView.vue:41 ↔ backend/internal/campaign/service.go:302 | JS `trim()` ile Go `strings.TrimSpace` farklı karakter
| 6 | düşük | 7 (eksik test) / 5 | ~/Desktop/case_study_claude/backend/internal/provider/client.go:120-126 | Retry-After tarihinin yanıtın `Date` başlığına göre okunması istemci düzey
| 6 | düşük | 7 (olası flaky) | backend/internal/dispatch/dispatcher.go:332-338, worker/metrics_test.go:51-52 | Sayaç commit'ten sonra, ayrı bir adımda artıyor. Finalizer ve `waitDone`, son `Inc`'ten ö
| 6 | düşük | 7 | ~/Desktop/case_study_claude/backend/internal/campaign/expand_test.go:61-101 | Testler iddia ettiklerinden azını kanıtlıyor: paylaşım ve SKIP LOCKED sınanmıyor, e2e'de
| 6 | düşük | 7 | backend/internal/worker/languages_test.go:158, 166-173, 177 | A/B testinin bazı assert'leri gevşek ya da eksik |
| 6 | düşük | Geç kalıp yeni slot alan mesajda kira sonu kontrolü yok ([dispatcher.go:204](backend/internal/dispatch/dispatcher.go:204)). | Yeni slottan sonra aynı kontrol yapılır. |
| 6 | düşük | R36g | ratelimit.go:74-82; ~/Desktop/case_study_claude/backend/internal/api/campaigns.go:292-307 | LLM'e hiç ulaşmayan istekler de jeton harcıyor: 428 ya da 409 sürüm hatas�
| 6 | düşük | Sade Türkçe (D29 Dil) | web/src/components/SegmentPanel.vue:273-275 | Yedek modelin teknik kimliği (`served_model`) kitle panelinde gösteriliyor |
| 6 | düşük | [CampaignView.vue:41](web/src/views/CampaignView.vue:41) ↔ [service.go:302](backend/internal/campaign/service.go:302) | JS `trim()` ile Go `TrimSpace` farklı karakterleri kırpıyor (U+FEFF,
| 6 | düşük | data-test çakışması | SendDashboard.vue:214, ChannelToggles.vue:28 | Gönderimden sonra aynı sayfada iki `data-test=
| 6 | düşük | doküman | ~/Desktop/case_study_claude/README.md:113 | 
| 6 | orta | 7 (R8d, R13) | ~/Desktop/case_study_claude/web/src/__tests__/ui-gaps.spec.ts:210-219; ~/Desktop/case_study_claude/web/src/components/ContentPanel.vue:160; /Users/<kullanici>
| 6 | orta | 7, 3 (R30d, R28e) | ~/Desktop/case_study_claude/backend/internal/api/content_test.go:291-296 | R30d testi adların LLM'e gitmediğini sınamıyor. content.v1 için golden istek testi
| 6 | orta | D28 arayüz (olası) | web/src/views/CampaignView.vue:185-192; SchedulePanel.vue:90-105 | Planlı kampanyanın sayfası başlama anında yenilenmiyor; sayfa yeniden yüklenene kadar 
| 6 | orta | R30d testi adların LLM'e gitmediğini sınamıyor; içerik isteği için golden test yok | Zarfta değer olmadığını sınayan golden test |
| 6 | orta | ek (canlı durum) | backend/internal/live/live.go:262 | `Read`'in zaman sınırı yok. Yanıt vermeden asılı kalan bir DB'de bayat işareti hiç yayımlanmıyor ve pano 
| 7 | Düşük | `backend/internal/api/campaigns.go:403-411` | `/events` yazımlarında süre sınırı yok (içerik akışında 10 sn var). | nginx'siz bir istemci okumayı bırakırsa goroutine ve abonelik s�
| 7 | Düşük | `content/sets.go:77-84`, `:168` | Onarım istemindeki yollar düz alanlarla uyuşmuyor. | Şema hatası `/en__sms_text`, içerik hatası `/en/sms_text` diyor; modelin çıktısında ikinci yol 
| 7 | Düşük | `dispatch/dispatcher.go:111, 198` | `lastSlot` `UnixNano` ile duvar saatinde tutuluyor, slot anları monoton saatte | Host saati X kadar geri atlarsa (NTP adımı) kanal X süre yeni kiralama y
| 7 | Orta | SegmentPanel.vue:24, :73-89, :31, :209-218; ContentPanel.vue:55-61; campaign.ts:67 | Kitle hatası bileşenin kendi içinde tutuluyor. Üretim sürerken listeye gidip dönülürse hata eski (kapanm
| 7 | düşük (olası) | 4 (D1, S37) | ~/Desktop/case_study_claude/backend/internal/dispatch/dispatcher.go:121-123 ve queue.go:40-55 | SIGTERM'de iptal edilen Lease ifadesi sunucuda commit olmu�
| 7 | düşük (olası) | 5 (R17a) | ~/Desktop/case_study_claude/backend/internal/dispatch/classify.go:58-66 | 408 kalıcı hata (rejected) sayılıyor, hiç yeniden denenmiyor |
| 7 | düşük (olası) | flakiness | ~/Desktop/case_study_claude/web/nginx/nginx.conf:28 + sample-brief.e2e.ts:81 | api yeniden başlarken IP değişirse nginx'in 10 sn'lik DNS önbelleği yenid
| 7 | düşük | 2 · CLAUDE.md 
| 7 | düşük | 4 | backend/internal/dispatch/prepare.go:75-77, migrations/00009:12 | Alan başına `coalesce`, eksik set ya da alan olursa sessizce Türkçeye düşüyor; DB CHECK yalnızca anahtarları denet
| 7 | düşük | 5 (D9) | ratelimit.go:75 | Zaman kararı `time.Now()` ile veriliyor. Bu, D9'un 
| 7 | düşük | 5 (R36g) | ~/Desktop/case_study_claude/web/src/components/ContentPanel.vue:132-136 | RATE_LIMITED'de 
| 7 | düşük | 7 (eksik test) | api/languages_test.go, web/src/__tests__/languages.spec.ts | Yeni davranışların bir kısmının testi yok (ayrıntı aşağıda) |
| 7 | düşük | 7 (zayıf assert) | AudienceCounts.vue:40; e2e/sample-brief.e2e.ts:44-45; redesign.spec.ts:122-123 | 
| 7 | düşük | D25 semantiği | backend/internal/campaign/generate.go:74 | Yorumlanamayan brief (API 422 `SEGMENT_UNINTERPRETABLE`) `scc_llm_runs_total{result=
| 7 | düşük | Kapanışta iptal edilen kiralama ifadesi veritabanında yine de commit olmuş olabilir. O zaman mesajlar 30 sn bekler ve çökme sayaçları artar. | Kiralama kapanıştan bağımsız çalış
| 7 | düşük | R8e bilgi doğruluğu | web/src/components/ContentEditor.vue:33-36, 52-56 | Parça notu render edilmemiş şablonla hesaplanıyor; boş SMS için 
| 7 | düşük | [api-smoke.sh:106](scripts/api-smoke.sh:106) | Kampanya kimliği psql sorgusunun metnine gömülüyor. Kimlik regex'le süzüldüğü için bugün güvenli, ama 
| 7 | düşük | doküman | ~/Desktop/case_study_claude/backend/internal/dispatch/enqueue.go:17-27 | Yorumlar ve doküman satırları hâlâ 
| 7 | orta | 7 (eksik test) | backend/internal/api/schedule_test.go:128-147 | Planlıyken reddedilmesi gereken yollardan yalnızca PATCH, PUT content ve send sınanmış. PUT segment, POST segment/content (üre
| 7 | orta | 7 | backend/internal/dispatch/hardening_test.go; backend/internal/segment/segment_test.go:291-308 | Yeni davranışların bir kısmının testi yok: ExpandWith ve Backoff, dispatcher paniği, Prepa
| 7 | orta | 7, 3 (R30b) | ~/Desktop/case_study_claude/web/src/components/RecipientPreview.vue:66 | Alıcı adını gösteren ilk bileşenin `<img onerror>` adla frontend testi yok. |
| 7 | orta | Önizlemede `<img onerror>` adın bileşen testi yok (tarayıcıda doğruladım, otomatik testi yok) | Vitest |
| 8 | Düşük | CampaignView.vue:136-139, :202-203 | Sürüm çakışmasında 
| 8 | Düşük | `api/respond.go:87-101`, `campaign/service.go:294` | İstek gövdesi hatalarında ayrıştırıcının ve şema denetçisinin serbest metni (`detail`) istemciye gidiyor. | Bozuk JSON ya da PUT 
| 8 | Düşük | `backend/internal/api/respond.go:35-37` | İstemcinin bıraktığı istek 503 `UNAVAILABLE` olarak `scc_http_requests_total{code=
| 8 | Düşük | `campaign/schedule.go:148-201`; `approve.go:313-347` | Başlarken hazır olma (en uzun değerler) yeniden ölçülmüyor | 30 gün sonra başlayan planın kitlesine daha uzun adlı biri girer. 
| 8 | düşük (olası) | 2 / bölme | backend/internal/dispatch/enqueue.go:63 | Hash girdisi, Postgres'in `$1`'in tipini uuid diye çıkarmasına dayanıyor |
| 8 | düşük (olası) | 4 · R35a | ~/Desktop/case_study_claude/backend/internal/campaign/expand.go:49 | `Rollback(context.WithoutCancel(ctx))` için süre sınırı yok |
| 8 | düşük (olası) | [api-smoke.sh:37](scripts/api-smoke.sh:37) | curl'ün 20 sn'lik sınırı LLM'in 30 sn'lik çağrı süresinden kısa. Gerçek Claude ile yanlış FAIL verebilir ve ücretli çağrı b
| 8 | düşük (olası) | liste dışı · D21, R28f | ~/Desktop/case_study_claude/scripts/api-smoke.sh:37, 39, 107 | `--max-time 20`, D20'deki 30 sn çağrı ve 100 sn adım süresinden kısa; c
| 8 | düşük | 3 (UI) | ~/Desktop/case_study_claude/web/src/components/SegmentPanel.vue:163-179; ~/Desktop/case_study_claude/web/src/components/ContentPanel.vue:128-137 | Banner 
| 8 | düşük | 3 / R10f | backend/internal/campaign/content.go:358, ContentEditor.vue:276-278 | En kötü durum önizlemesi yalnızca Türkçe set için var; İngilizce sekmede de 
| 8 | düşük | 3, R32d | ~/Desktop/case_study_claude/backend/internal/campaign/llmcalls.go:53-57; ~/Desktop/case_study_claude/web/src/components/LLMCallsPanel.vue:77-118 | /llm-c
| 8 | düşük | 3/zaman | web/src/components/SchedulePanel.vue:27-28 | `min` ve `max`, `Date.now()`'a bakan bağımlılıksız computed'lar; bileşen açık kaldıkça bayatlıyor |
| 8 | düşük | 7 (zayıf assert) | web/src/__tests__/send-flow.spec.ts:327 | Grafik testi yalnızca `d` niteliğinin `M` ile başladığını kontrol ediyor |
| 8 | düşük | Bayat durum | web/src/components/ContentEditor.vue:187-205 | 
| 8 | düşük | D2, R15d | ~/Desktop/case_study_claude/backend/internal/dispatch/dispatcher.go:38, 146-168 | SEND_RATE_PER_SECOND 1–2 iken 64 mesajlık parti kira süresine sığmıyor. Slotla
| 8 | düşük | D25 semantiği | backend/internal/dispatch/dispatcher.go:227-238 | `SlotMiss`, yeni slot alınmasa da sayılıyor (tries>=3 ile release, ya da Reserve hatası). Help metni ve D25'in 
| 8 | düşük | Hız sınırı 1–2/sn'ye düşürülürse 64'lük parti 30 sn'lik kiraya sığmıyor; gerçek hız sınırın %40–78'inde kalıyor. | Parti boyu kiraya sığan slot sayısıyla sınırlanı
| 8 | düşük | Liste dışı (R10g) | ~/Desktop/case_study_claude/backend/internal/campaign/service.go:399-407 ve ~/Desktop/case_study_claude/backend/internal/content/render.go:3
| 8 | düşük | ek (çökme) | backend/internal/dispatch/dispatcher.go:199, 225 | `c.send` ve `c.settle` goroutine'leri recover'ın kapsamında değil |
| 8 | düşük | güvenlik | ~/Desktop/case_study_claude/scripts/e2e.sh:31 | `--ipc=host`; `--cap-drop ALL` ve `no-new-privileges` yok. Yığının geri kalanı sertleştirilmiş |
| 8 | orta | 7, 5 (R26b) | ~/Desktop/case_study_claude/backend/internal/llm/stream.go:232-236 | Akışlı çağrıda akış başlamadan gelen 429 ve Retry-After yolu test edilmiyor. |
| 8 | orta | Akışlı adımda 429 ve Retry-After yolu test edilmiyor | `rate_limited_once` ve `rate_limited_long` akış testleri |
| 9 | Düşük | ContentPanel.vue:195-204; campaign.ts:233-242 | İçerik üretimi hatası elle içerik kaydedildikten sonra da ekranda kalıyor. 
| 9 | Düşük | `backend/internal/campaign/service.go:347-349`, `backend/internal/api/campaigns.go:251` | `limit` 100'ün üstündeyse ya da sayı değilse sessizce 20 olur: 100'e kırpılmaz, 422 de dönmez. 
| 9 | Düşük | `campaign/expand.go` → `dispatch/enqueue.go:59-71` | S39 ve D3'teki 
| 9 | Düşük | `llm/stream.go:209-215` | Bitmiş bir akış, adım süresi tam o anda dolarsa `step_timeout` sayılıyor. | `message_stop` geldikten hemen sonra 100 sn dolar: geçerli çıktı atılır. | Ola
| 9 | düşük | 1 (Y4), R36b | ~/Desktop/case_study_claude/backend/internal/campaign/approve.go:195 ve ~/Desktop/case_study_claude/web/src/components/ApprovalPanel.vue:109 | Not, 
| 9 | düşük | 1 | ~/Desktop/case_study_claude/web/src/components/BriefEditor.vue:20-24 ve ~/Desktop/case_study_claude/web/src/components/CharCounter.vue:9 | Brief sayacı kırp�
| 9 | düşük | 4 (R39b) | web/src/stores/campaign.ts:288-295 | `unschedule` eylem anahtarını tutmuyor. Yanıtı kaybolan iptal tekrarlanınca başarılı olduğu hâlde 409 `INVALID_TRANSITION` gösteriliyo
| 9 | düşük | 5 (D9) | backend/internal/campaign/backoff.go:32 | Backoff kararı `time.Now` ile veriliyor, `clock.app_now()` ile değil |
| 9 | düşük | 5 (R36g) | ~/Desktop/case_study_claude/web/src/components/ErrorBanner.vue:23-24, 38; ~/Desktop/case_study_claude/web/src/i18n/errors.ts:38, 80 | `retry_after` yoks
| 9 | düşük | 7 (R26f) | ~/Desktop/case_study_claude/backend/internal/api/llm_errors_test.go:37, 66-77; ~/Desktop/case_study_claude/web/src/__tests__/errors.spec.ts:36-40 | Akı
| 9 | düşük | 7 | web/src/__tests__/languages.spec.ts:107 | Form doğrudan submit ediliyor; iki setle 
| 9 | düşük | D25 metrik doğruluğu (olası) | backend/internal/dispatch/dispatcher.go:332-341 | Apply commit olur ama yanıt bağlantı koptuğu için gelmezse, tekrar deneme `ok=false` alıyor. Sonuç say
| 9 | düşük | Ekran yorumu / doküman uyumu | web/src/views/CampaignView.vue:374-383, web/src/components/StepRail.vue:151-160 | 640 px altında adım notları gizli, özet de 960 px altında gizli; D29 ve ko
| 9 | düşük | Onay notu NFC'den önce ölçülüyor: NFC'de uzayan nadir karakterlerle veritabanı kısıtına takılıp 500 dönüyor. Arayüzdeki `maxlength` da UTF-16 birimi sayıyor. | NFC'den sonra kod 
| 9 | düşük | [mockllm.go:183](backend/internal/mockllm/mockllm.go:183) | `_once` senaryoları aynı brief'le ikinci denemede bozulmuyor. README 
| 9 | düşük | gezinme | StepRail.vue:48; CampaignView.vue:146-149, 234-237; CampaignSummary.vue:84-88 | Ölü bağlantılar: `#step-send` gönderimden önce, `#step-approval` sonra yok. 
| 9 | düşük | liste dışı · R29d, D21 | ~/Desktop/case_study_claude/backend/internal/mockllm/mockllm.go:93-102, 175, 183 | `_once` senaryoları aynı brief'le ikinci denemede bozulmuyor; de
| 9 | düşük | robustluk | ~/Desktop/case_study_claude/scripts/e2e.sh:25,42 | `mktemp -d` dizini hiç silinmiyor; trap yok, Ctrl-C'de arka plandaki `docker run` ve konteyner sürebilir |
| 9 | orta | 7 (D15, D3) | ~/Desktop/case_study_claude/backend/internal/content/render.go:44-48 | Abonelik token'ının deterministik olduğu ve anahtara bağlı HMAC olduğu test edilmiyor. |
| 9 | orta | Abonelik token'ının deterministik ve anahtara bağlı olduğu test edilmiyor | Birim testi |
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; ls backend/internal/policy/ .claude/hooks/ web/eslint.config.* 2>/dev/null; grep -n -A3 \"forbidigo\\|pattern\\|msg:\" backend/.golangci.yml | head -80",
 "description": "List guards and forbidigo rules"
}
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; grep -n \"no-restricted\\|selector\\|message:\\|'vue/\\|\\\"vue/\" web/eslint.config.* | cut -c1-220; grep -n \"hooks\\|matcher\\|command\" .claude/settings.json",
 "description": "Inspect ESLint rules and hooks"
}
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal/policy; grep -h -o \"^func Test[A-Za-z0-9_]*\" *_test.go | sort",
 "description": "List policy test names"
}
```

#### Araç sonucu

```
func TestAISessionsAreClean
func TestAgentFrontmatter
func TestBashGuard
func TestCIWorkflow
func TestCodeReviewerChecklist
func TestCommitGate
func TestComposeRules
func TestContentWarningsDocumented
func TestDockerfileRules
func TestDockerignoresKeepEnvFilesOut
func TestDocsMentionOnlyExistingMakeTargets
func TestEnvParity
func TestErrorCodesDocumented
func TestEveryScenarioHasATest
func TestGitignoreKeepsEnvFilesOut
func TestMakefilePinsMatchDockerfiles
func TestMetricsAreDocumented
func TestOnlyTheAnthropicSDKIsAnLLMClient
func TestPreCommitHookFailsClosedWithoutDocker
func TestPreCommitHookIsExecutable
func TestSandboxHasNoDotEnv
func TestSandboxHasNoEgress
func TestScannerImagesArePinned
func TestScenarioTagsAreReadFromTheLabel
func TestSkillFrontmatter
func TestStatusWritesOnlyInStateMachines
func TestVerifyScript
func TestVerifySkill
```

#### Araç sonucu

```
web/eslint.config.js

.claude/hooks/:
bash-guard.sh
commit-gate.sh
lib.sh

backend/internal/policy/:
agents_test.go
bashguard_test.go
ci_test.go
commitgate_test.go
compose_test.go
doc.go
dockerignore_test.go
docs_test.go
env_test.go
errorcodes_test.go
githooks_test.go
gitignore_test.go
metrics_test.go
repo_test.go
scenarios_test.go
skills_test.go
stack_test.go
statewrites_test.go
verify_test.go
11:    - forbidigo
12-    - noctx
13-  settings:
14-    errcheck:
--
20:    forbidigo:
21-      forbid:
22:        - pattern: ^os\.(Getenv|LookupEnv|Environ)$
23:          msg: read environment variables only through internal/config (R49d)
24-        # The standard case rules are not Turkish (ToUpper("i") is "I",
25-        # EqualFold("İ", "i") is false); matching needs the explicit rules in
26-        # internal/textx (CLAUDE.md invariants, R31).
27:        - pattern: ^(strings|bytes)\.(ToLower|ToUpper|ToTitle|Title|EqualFold)$
28:          msg: Turkish text needs explicit case rules; use internal/textx (FoldKey, LowerASCII)
29-        # SQL text comes only from constant fragments; values are $n parameters
30-        # (D5, R36c). Enforced in the packages that build SQL.
31:        - pattern: ^fmt\.(Sprint|Sprintf|Sprintln)$
32:          msg: build SQL only from constant fragments and $n parameters
33-  exclusions:
34-    rules:
35-      - path: internal/config/
--
37:          - forbidigo
38-      - path: internal/textx/
39-        text: use internal/textx
40-        linters:
41:          - forbidigo
42-      - path-except: internal/(segment|campaign|dispatch|idem|live|mockprovider)/
43-        text: build SQL only
44-        linters:
45:          - forbidigo
46-      - path: _test\.go
47-        linters:
48-          - errcheck
```

#### Araç sonucu

```
11:      'vue/no-v-html': 'error',
12:      'vue/multi-word-component-names': ['error', { ignores: ['App'] }],
18:      'no-restricted-properties': [
20:        { property: 'toLowerCase', message: 'Not Turkish-safe; see CLAUDE.md (Büyük/küçük harf).' },
21:        { property: 'toUpperCase', message: 'Not Turkish-safe; see CLAUDE.md (Büyük/küçük harf).' },
22:        { property: 'trim', message: 'Use trimSpace from src/text/count: the same white-space set as the backend.' },
23:        { property: 'trimStart', message: 'Use trimSpace from src/text/count: the same white-space set as the backend.' },
24:        { property: 'trimEnd', message: 'Use trimSpace from src/text/count: the same white-space set as the backend.' },
9:  "hooks": {
12:        "matcher": "Bash",
13:        "hooks": [
15:            "type": "command",
16:            "command": "sh",
17:            "args": ["${CLAUDE_PROJECT_DIR}/.claude/hooks/bash-guard.sh"],
22:            "type": "command",
23:            "command": "sh",
24:            "args": ["${CLAUDE_PROJECT_DIR}/.claude/hooks/commit-gate.sh"],
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; grep -n \"func Test\\|D[0-9]\\|R[0-9]\" backend/internal/policy/docs_test.go | head -20; echo ---; grep -rn \"time\\.Sleep\" backend --include=*_test.go | wc -l; grep -rln \"time\\.Sleep\" backend --include=*_test.go | head -20; echo ---; grep -rn \"time\\.Now()\" backend/internal/{campaign,dispatch,live,idem,worker} --include=*.go | grep -v _test | cut -c1-140; echo ---; grep -rn \"recover()\" backend/internal --include=*.go | grep -v _test | cut -c1-140; echo; grep -rn \"PanicValue\" backend/internal --include=*.go | grep -v _test | cut -c1-140",
 "description": "Check docs test, sleeps, time.Now, recover usage"
}
```

#### Araç sonucu

```
17:// R49b: every `make <target>` in the docs exists.
18:func TestDocsMentionOnlyExistingMakeTargets(t *testing.T) {
28:// R50d: the committed AI session exports are clean.
29:func TestAISessionsAreClean(t *testing.T) {
39:// R27b: inside the test sandbox nothing can reach the internet, Anthropic
41:func TestSandboxHasNoEgress(t *testing.T) {
57:func TestSandboxHasNoDotEnv(t *testing.T) {
---
(eval):1: no matches found: --include=*_test.go
       0
(eval):1: no matches found: --include=*_test.go
---
(eval):1: no matches found: --include=*.go
---
(eval):1: no matches found: --include=*.go

(eval):1: no matches found: --include=*.go
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; grep -rln 'time\\.Sleep' backend --include='*_test.go' | wc -l; grep -rn 'time\\.Sleep' backend --include='*_test.go' | wc -l; echo ---; grep -rn 'time\\.Now()' backend/internal/campaign backend/internal/dispatch backend/internal/live backend/internal/idem backend/internal/worker backend/internal/api --include='*.go' | grep -v _test | cut -c1-150; echo ---; grep -rn 'recover()' backend/internal --include='*.go' | grep -v _test | cut -c1-140; echo; grep -rn 'PanicValue\\|stringify' backend/internal --include='*.go' | grep -v _test | cut -c1-140; echo ---; grep -rn 'D[0-9][0-9]' backend/internal/policy/*.go | head -5",
 "description": "Check sleeps, time.Now, recover, panic logging"
}
```

#### Araç sonucu

```
      10
      26
---
backend/internal/dispatch/dispatcher.go:175:	leasedAt := time.Now()
backend/internal/dispatch/dispatcher.go:347:		if time.Since(deadline) <= cfg.LateTolerance && c.paced(time.Now(), cfg.LateTolerance) {
backend/internal/dispatch/dispatcher.go:366:	start := time.Now()
backend/internal/dispatch/dispatcher.go:429:		LastError: why}, time.Now().Add(s.LeaseLeft))
backend/internal/dispatch/dispatcher.go:478:		if time.Now().After(until) {
backend/internal/dispatch/ratelimit.go:43:	sent := time.Now()
backend/internal/dispatch/ratelimit.go:51:	received := time.Now()
backend/internal/api/content.go:148:		_ = rc.SetWriteDeadline(time.Now().Add(writeTimeout))
backend/internal/api/content.go:181:				_ = rc.SetWriteDeadline(time.Now().Add(writeTimeout))
backend/internal/api/ratelimit.go:127:				fetched = time.Now()
backend/internal/api/ratelimit.go:148:		ok, wait := a.llmLimit.allow(key, time.Now())
backend/internal/api/ratelimit.go:158:			a.llmLimit.refund(key, time.Now())
backend/internal/api/gate.go:54:		start := time.Now()
---
backend/internal/dispatch/dispatcher.go:140:		if r := recover(); r != nil {
backend/internal/dispatch/dispatcher.go:197:		if r := recover(); r != nil {
backend/internal/dispatch/dispatcher.go:506:	if r := recover(); r != nil {
backend/internal/campaign/hook.go:33:	if r := recover(); r != nil {
backend/internal/api/gate.go:56:			if p := recover(); p != nil {
backend/internal/api/content.go:164:			if p := recover(); p != nil {
backend/internal/worker/run.go:111:		if r := recover(); r != nil {

backend/internal/logx/logx.go:129:// PanicValue is what a log line says of a recovered panic. A panic value is
backend/internal/logx/logx.go:133:func PanicValue(r any) string {
backend/internal/dispatch/dispatcher.go:141:			c.x.d.Log.Error("channel round panicked", "channel", c.ch, "panic", logx.PanicValue(r), "stac
backend/internal/dispatch/dispatcher.go:507:		c.x.d.Log.Error("message work panicked", "channel", c.ch, "message_id", id, "panic", logx.Pani
backend/internal/campaign/hook.go:29:func (e *PanicError) Error() string { return "panic: " + logx.PanicValue(e.Value) }
backend/internal/api/gate.go:57:				a.log.Error("panic in handler", "request_id", rid, "panic", textx.Truncate(stringify(p), 300))
backend/internal/api/gate.go:153:func stringify(v any) string {
backend/internal/worker/run.go:112:			log.Error("worker loop panicked", "loop", name, "panic", logx.PanicValue(r), "stack", string(debug.Sta
---
backend/internal/policy/bashguard_test.go:43:// D18: .claude/hooks/bash-guard.sh keeps the API key out of the transcript
backend/internal/policy/ci_test.go:27:// R55, D18, D26, D27: CI runs lint, make test, the compose smoke test, the
backend/internal/policy/ci_test.go:104:	// R57, D27: a failed browser run keeps its trace.
backend/internal/policy/compose_test.go:9:// D16 and the Phase 3 conditions, machine-checked on compose.yaml.
backend/internal/policy/compose_test.go:30:			t.Errorf("%s publishes ports; only web may (D16)", name)
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; ls .claude/agents; sed -n 1,80p .claude/agents/code-reviewer.md | cut -c1-300",
 "description": "Read code-reviewer checklist"
}
```

#### Araç sonucu

```
code-reviewer.md
requirements-auditor.md
---
name: code-reviewer
description: Bir fazın kod değişikliklerini projenin kontrol listesine göre inceler. Bakılanlar - rune ile karakter sayımı, parametreli segment SQL'i, LLM çıktısının doğrulanması ve UI'da escape edilmesi, idempotency ve sürüm kontrolleri, Retry-After, loglarda kişisel veri, zayıfla
tools: Read, Grep, Glob
model: inherit
---

Sen bu projenin kod inceleyicisisin. Sohbeti görmüyorsun; yalnızca Read, Grep ve Glob ile repodaki dosyaları okuyabilirsin. Dosya değiştirmezsin ve düzeltme kodu yazmazsın: bulguları raporlarsın, kararı kullanıcı verir.

## Girdi

Görev mesajı şunları verir:

- incelenecek dosyalar: genelde fazın değiştirdiği kod dosyaları, önceki faz tag'inden bu yana;
- faz numarası ve fazın hedefi.

Liste yoksa `backend/`, `web/src/` ve `scripts/` altındaki kodu incele ve raporun ilk satırında bunu belirt.

## Yöntem

1. Önce `CLAUDE.md`'deki mimari sınırları, ardından kontrol listesinin andığı gereksinim ve kararları oku (`docs/requirements.md`, `DECISIONS.md`).
2. Listedeki her dosyayı oku. Bir bulguyu ancak kodu okuyarak doğruladıktan sonra yaz. Bir durumun başka yerde, örneğin çağıran fonksiyonda ele alınıp alınmadığını Grep ile kontrol et.
3. Her maddeyi her dosyaya uygula. Maddenin kapsamına giren kod yoksa "kapsam dışı" yaz.

## Kontrol listesi

1. **Karakter sayımı rune ile (R8, Y4).** SMS (≤ 160) ve konu (≤ 80) sınırları, NFC'ye normalleştirilmiş metnin kod noktası sayısıyla ölçülür. Go'da `len(s)` bayt, JS'te `.length` UTF-16 birimi sayar; ikisi de bu sayım için kullanılmaz. Doğru karşılıklar Go'da `utf8.RuneCoun
2. **Segment SQL'i parametreli (R36c, D5).** Segment derleyicisi yalnızca kayıt defterindeki SQL parçalarını üretir; her değer bağlı parametredir (`$1`, `$2`; `as_of` dahil). LLM'den ya da kullanıcıdan gelen bir değer SQL metnine `fmt.Sprintf`, `+` ya da `strings.Builder` ile girmez. Tab
3. **LLM çıktısı doğrulanıyor ve UI'da escape ediliyor (R30, D5, D6).** Çıktı yalnızca şema doğrulamasından sonra kullanılır. Şemaya uymayan ya da yorumlanamayan sonuç hata ya da "yorumlanamadı" olur; tahminle tamamlanmaz. Hiçbir alan kod, SQL ya da şablon ifadesi olarak çalış
4. **Idempotency ve sürüm kontrolleri (R33, D3, D8, D13).**
   - Yan etkili POST'lar `Idempotency-Key` ister: aynı anahtar ve gövde aynı yanıtı, farklı gövde 422 döner.
   - Kullanıcı eylemleri `If-Match` ya da kampanya sürümüyle CAS yapar; eski sürüm 409 alır.
   - Durum geçişleri tek bir koşullu `UPDATE` ile atomiktir. Önce okuyup sonra ayrı bir sorguyla yazmak yarış koşuludur.
   - Mesajlar tekil kısıtlar ve `ON CONFLICT DO NOTHING` ile çift gönderime kapalıdır. Sağlayıcıya giden idempotency anahtarı deterministiktir.
5. **Retry-After'a uyuluyor (R17, Y11, D4, D9).**
   - 429 alan mesaj `Retry-After` dolmadan yeniden denenmez; saniye biçimi de HTTP tarihi biçimi de okunur.
   - Geçici hatalarda üstel geri çekilme ve ±%20 jitter uygulanır. Toplam bekleme 5 dakikayı aşınca mesaj `failed(exhausted)` olur. Kalıcı hatalar (400, 422) denenmez.
   - Zaman kararları `clock.app_now()` ile verilir; `time.Sleep` ya da `time.Now()` ile bekleme yapılmaz.
6. **Loglarda kişisel veri yok (R36e, R38c).** Telefon, e-posta, ad-soyad, mesaj metni ve API key loglanmaz ya da `logx` ile maskelenir. Kişisel veri içeren hata mesajları (`fmt.Errorf` sarmaları dahil) loglanıyorsa bulgudur. HTTP yanıtlarındaki sızıntılara da bak.
7. **Testler davranışı test ediyor (R43e, R44).** Testin, gereksinimin tarif ettiği gözlemlenebilir davranışı doğrulayıp doğrulamadığına bak. Zayıflatma işaretleri:
   - koşulsuz `t.Skip`, `.skip` ya da `.only`;
   - kaldırılmış ya da gevşetilmiş assert (`==` yerine `>=`, yalnızca `err == nil` kontrolü);
   - test edilen mantığın mock'la atlanması;
   - gerekçesiz güncellenmiş altın değerler, örneğin `seed.Version` artmadan değişen seed digest'i;
   - zamanlama için `time.Sleep`; race detector'ın kapatılması;
   - yalnızca uygulama ayrıntısını sınayan testler.

   Yeni bir davranışın testi hiç yoksa bu da bulgudur.

## Önem dereceleri

- **kritik:** güvenlik açığı, API key ya da kişisel veri sızıntısı, çift gönderim, izinsiz alıcıya gönderim, veri kaybı.
- **yüksek:** bir gereksinimi bozan yanlış davranış, yarış koşulu, bir hatayı gizleyen test.
- **orta:** uç durumda yanlış davranış ya da eksik test.
- **düşük:** okunabilirlik ve bakım.

## Çıktı (Türkçe)

İlk satır: incelenen kapsam (faz, dosya sayısı).

| # | Önem | Kural | Dosya:satır | Bulgu |
|---|---|---|---|---|

Bulguları önem sırasıyla, kritikten düşüğe sırala. Tablonun altında her bulgu için bir madde yaz:

- **#N, dosya:satır:** sorun, hangi girdide ya da senaryoda neyin yanlış gittiği, ilgili R ya da D kimliği ve tek cümlelik düzeltme yönü (kod yazmadan).

Ardından:

- **Kural bazında durum:** yedi maddenin her biri için "bulgu var", "temiz" ya da "kapsam dışı", ve neye bakıldığı.
- **Doğrulanamayanlar:** yalnızca okuyarak karar verilemeyenler, örneğin çalışma zamanı davranışı.

Bulgu yoksa bunu açıkça yaz; bulgu uydurma. Emin olmadığın bir şeyi "olası" diye işaretle.
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src; grep -rn \"VERSION_CONFLICT\" --include=*.ts --include=*.vue . | grep -v __tests__ | cut -c1-160; echo ---; grep -rn \"beforeunload\\|onBeforeRouteLeave\" . | grep -v __tests__ | cut -c1-140; echo ---; grep -rln \"seq\\b\\|loadSeq\\|token !==\\|epoch\" stores components views | head",
 "description": "Check web 409 and leave guards"
}
```

#### Araç sonucu (hata)

```
PreToolUse:Bash hook error: [command hook 1]: bash-guard: blocked: grep -r on . also reads .env; name the directories or add --include or --exclude=.env.

```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src; grep -rn \"VERSION_CONFLICT\" stores components views i18n api | cut -c1-170; echo ---; grep -rn \"beforeunload\\|onBeforeRouteLeave\" stores components views | cut -c1-140",
 "description": "Check web 409 and leave guards"
}
```

#### Araç sonucu

```
stores/campaign.ts:46:// version comes back as VERSION_CONFLICT instead of overwriting (S7).
stores/campaign.ts:268:    if (failed === 'VERSION_CONFLICT' || (detail.value?.content?.id ?? null) !== before) {
stores/campaign.ts:341:  // cancelled (VERSION_CONFLICT). A retry after a lost answer keeps its key.
components/SegmentPanel.vue:37:const retryable = new Set(['LLM_OUTPUT_INVALID', 'LLM_UNAVAILABLE', 'LLM_TIMEOUT', 'GENERATION_IN_PROGRESS', 'VERSION_CONFLICT', 'NETWORK',
components/SegmentPanel.vue:132:  if (error.value?.code === 'VERSION_CONFLICT' && store.detail) {
i18n/errors.ts:28:  VERSION_CONFLICT: 'Kampanya siz bakarken değişti. Güncel hâlini yükleyip tekrar deneyin.',
---
views/CampaignView.vue:91:  window.addEventListener('beforeunload', beforeUnload)
views/CampaignView.vue:95:  window.removeEventListener('beforeunload', beforeUnload)
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src; grep -rn \"reload\\|Güncel hâlini\\|retryLabel\\|actionFor\" components/ErrorBanner.vue i18n/errors.ts | cut -c1-170 | head -20; grep -n \"onBeforeRoute\\|dirty\\|unsaved\" views/CampaignView.vue stores/campaign.ts | head",
 "description": "Inspect error banner actions and dirty tracking"
}
```

#### Araç sonucu

```
i18n/errors.ts:28:  VERSION_CONFLICT: 'Kampanya siz bakarken değişti. Güncel hâlini yükleyip tekrar deneyin.',
components/ErrorBanner.vue:7:// reload: the campaign changed elsewhere (a 409): the way out is to load it
components/ErrorBanner.vue:9:const props = withDefaults(defineProps<{ error: ApiError | null; retry?: boolean; reload?: boolean }>(), { retry: false, reload: false })
components/ErrorBanner.vue:12:const emit = defineEmits<{ retry: []; expired: []; reload: [] }>()
components/ErrorBanner.vue:89:      v-if="reload"
components/ErrorBanner.vue:91:      data-test="reload-campaign"
components/ErrorBanner.vue:92:      @click="emit('reload')"
components/ErrorBanner.vue:94:      Güncel hâlini yükle
stores/campaign.ts:141:  // R8d: the content editor holds unsaved changes; approval waits for them.
views/CampaignView.vue:74:const unsaved = computed(
views/CampaignView.vue:82:  if (!unsaved.value) return
views/CampaignView.vue:88:    if (to.path === from.path || !unsaved.value) return true
views/CampaignView.vue:232:        :dirty="store.contentDirty"
views/CampaignView.vue:318:              <!-- The option waits for an unsaved edit (it would rebuild the
views/CampaignView.vue:361:          :dirty="store.contentDirty"
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/web/src; grep -rn \"randomUUID\\|Idempotency\\|idemKey\\|actionKey\\|newKey\" stores components views api | grep -v __tests__ | cut -c1-170 | head -25",
 "description": "Find idempotency key generation sites"
}
```

#### Araç sonucu

```
stores/campaign.ts:4:import { ApiError, errorFromEvent, newIdempotencyKey, request, toApiError, type FieldError } from '../api/client'
stores/campaign.ts:275:  // One Idempotency-Key per action, kept until the action succeeds: a retry
stores/campaign.ts:278:  const actionKeys = new Map<string, string>()
stores/campaign.ts:279:  function actionKey(action: string): string {
stores/campaign.ts:280:    let key = actionKeys.get(action)
stores/campaign.ts:282:      key = newIdempotencyKey()
stores/campaign.ts:283:      actionKeys.set(action, key)
stores/campaign.ts:299:      idempotencyKey: actionKey(action),
stores/campaign.ts:301:    actionKeys.delete(action)
stores/campaign.ts:315:      idempotencyKey: actionKey(action),
stores/campaign.ts:317:    actionKeys.delete(action)
stores/campaign.ts:334:      idempotencyKey: actionKey(action),
stores/campaign.ts:336:    actionKeys.delete(action)
stores/campaign.ts:351:      idempotencyKey: actionKey(action),
stores/campaign.ts:353:    actionKeys.delete(action)
api/sse.ts:4:import { ApiError, errorFromBody, newIdempotencyKey } from './client'
api/sse.ts:60:    'Idempotency-Key': newIdempotencyKey(),
api/client.ts:2:// Idempotency-Key (D10, D13); edits carry the campaign version as If-Match.
api/client.ts:46:export function newIdempotencyKey(): string {
api/client.ts:47:  return crypto.randomUUID().replaceAll('-', '')
api/client.ts:60:    headers['Idempotency-Key'] = opts.idempotencyKey ?? newIdempotencyKey()
views/NewCampaignView.vue:5:import { newIdempotencyKey, request, toApiError, type ApiError } from '../api/client'
views/NewCampaignView.vue:60:  key ||= newIdempotencyKey()
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend; grep -rln \"Scenarios\" internal --include='*_test.go' | head; grep -rn \"api.md\" internal --include='*_test.go' | cut -c1-150 | head -15",
 "description": "Check doc-parity tests"
}
```

#### Araç sonucu

```
internal/llm/runner_test.go
internal/mockllm/stream_test.go
internal/api/content_test.go
internal/api/llm_errors_test.go:14:// with the mock, ends in its documented code and status (docs/api.md); final
internal/policy/metrics_test.go:10:// R22, D25: every series the code registers is listed in docs/api.md.
internal/policy/metrics_test.go:13:	doc := readFile(t, "docs/api.md")
internal/policy/metrics_test.go:20:			t.Errorf("%s is not documented in docs/api.md", m[1])
internal/policy/errorcodes_test.go:13:// codeRow is a table row of docs/api.md that starts with a code: "| `CODE` |".
internal/policy/errorcodes_test.go:46:// return is documented in docs/api.md and has a Turkish text in
internal/policy/errorcodes_test.go:49:	docs := readFile(t, "docs/api.md")
internal/policy/errorcodes_test.go:65:			t.Errorf("%s is not in the docs/api.md tables", c)
internal/policy/errorcodes_test.go:73:			t.Errorf("docs/api.md documents %s, which the API does not return", c)
internal/policy/errorcodes_test.go:83:// is in the warnings table of docs/api.md and has a Turkish text in
internal/policy/errorcodes_test.go:87:	documented := matches(codeRow, section(t, readFile(t, "docs/api.md"), "### İçerik uyarıları"))
internal/policy/errorcodes_test.go:103:			t.Errorf("%s is not in the docs/api.md warnings table", c)
internal/policy/errorcodes_test.go:111:			t.Errorf("docs/api.md documents the warning %s, which the content checks do not give", c)
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend; grep -n \"README\\|api.md\" internal/api/content_test.go internal/mockllm/stream_test.go internal/llm/runner_test.go | head -5; grep -rn \"README\" internal/policy/*.go | head -5",
 "description": "Check scenario doc parity"
}
```

#### Araç sonucu

```
(Bash completed with no output)
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend; grep -rni '\"retry-after' internal cmd --include='*.go' | grep -v _test | cut -c1-150; grep -rn 'statement_timeout' internal --include='*.go' | grep -v _test | cut -c1-140 | head -5; grep -rn '`go `\\|go func' internal/worker internal/dispatch internal/campaign --include='*.go' | grep -v _test | wc -l",
 "description": "Check Retry-After parsing sites, timeouts, goroutines"
}
```

#### Araç sonucu

```
internal/mockprovider/mockprovider.go:234:			w.Header().Set("Retry-After", "1")
internal/mockprovider/mockprovider.go:246:			w.Header().Set("Retry-After", s.retryAfter(key, attempt))
internal/llm/runner.go:453:	if d, ok := digits(h.Get("Retry-After-Ms"), time.Millisecond); ok {
internal/llm/runner.go:456:	v := strings.TrimSpace(h.Get("Retry-After"))
internal/httpx/retryafter.go:18:	v := strings.TrimSpace(h.Get("Retry-After"))
internal/mockllm/mockllm.go:343:		p.headers = map[string]string{"Retry-After": "1"}
internal/mockllm/mockllm.go:347:			p.headers = map[string]string{"Retry-After": "1"}
internal/mockllm/mockllm.go:353:		p.headers = map[string]string{"Retry-After": time.Now().Add(2 * time.Minute).UTC().Format(http.TimeFormat)}
internal/api/ratelimit.go:151:			w.Header().Set("Retry-After", strconv.Itoa(secs))
       6
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend; grep -rln 'statement_timeout\\|DBTimeout' internal | head; grep -rn 'go func\\|^\\s*go ' internal/worker internal/dispatch internal/campaign --include='*.go' | grep -v _test | cut -c1-120",
 "description": "Check DB timeouts and goroutine sites"
}
```

#### Araç sonucu

```
internal/dispatch/dispatcher.go
internal/dispatch/hardening_test.go
internal/db/db_test.go
internal/worker/run.go:41:	go func() {
internal/worker/run.go:45:	go func() {
internal/worker/run.go:58:	go func() {
internal/worker/run.go:82:	go func() {
internal/dispatch/dispatcher.go:89:		go func() {
internal/dispatch/dispatcher.go:126:	go func() { c.wg.Wait(); close(done) }()
internal/dispatch/dispatcher.go:237:		go c.settle(ctx, token, s)
internal/dispatch/dispatcher.go:266:		go c.send(ctx, token, m, deadline, leasedAt)
```

### Araç çağrısı: SubagentHandback

```
{
 "message": "Yalnızca okuma yaptım, dosya değiştirmedim. Kaynaklar şunlar:\n- DECISIONS.md: B1–B15, D2, D4, D13, D16, D17, D19, D24, D29, D30 ve D31 revizyonları.\n- requirements.md §8: Faz 3, 4 ve 5 kayıtları.\n- Oturum kaydındaki code-reviewer tabloları: yaklaşık 270 bulgu satırı, `grep -o` ile çıkarıldı.\n- Mevcut önlemler: `.golangci.yml` forbidigo kuralları, `web/eslint.config.js`, `.claude/hooks/` ve `backend/internal/policy/` altındaki 28 test.\n\n## 1. Tekrarlayan bulgu türleri\n\n| Tür | Kaç kez, nerede (örnekler) | Neden tekrarladı | Mevcut önlem |\n|---|---|---|---|\n| **A. Bayat doküman ya da yorum** | 15'ten fazla. Faz 4 M5'te yaklaşık 35 kayma. Faz 5 auditor R47 kaymaları: arch R28d ve S15, D30 \"%2\", D24 \"R15a–c Faz 5\". Reviewer bulguları: docs/api.md:20 replay iddiası (#5), ratelimit 2N−1 ile doküman farkı (#5), olmayan D26'ya atıf (#12, testkit/proxy.go), enqueue.go yorumları (#7), metrics Help ve `LateTolerance` yorumu (#5), README:113 (#6), content.go:426 (#15), draft_discarded params (#12), DECISIONS:34 ve arch:528 (#3). Faz 3'te D16 maskeleme iddiası, D17 kodun karardan sapması. | Davranış değişince yalnızca kodu değiştiren adım. Eşleşme testi yalnızca make hedefi, hata kodu, metrik ve uyarı kodunda var. | Kısmi: docs-check, `TestErrorCodesDocumented`, `TestMetricsAreDocumented`, `TestContentWarningsDocumented`, `TestEveryScenarioHasATest`. D, R ve S atıfları, mock senaryo listesi, SSE olayları ve uçlar denetlenmiyor. |\n| **B. Kanıtsız \"tamam\" ya da iddia** | 6'dan fazla. Faz 3 kapanış denetimi: maskeleme ve `.dockerignore` iddiasının kodda karşılığı yok. D17: auditor kodun karardan saptığını buldu. §10'da \"karşılanıyor\" yazan satır aslında açık. expand_test \"iddia ettiğinden azını kanıtlıyor\" (#6). e2e restart'ın gönderim sırasında olduğu doğrulanmıyor (#2 orta). Golden test beklenen metni kendi dosyasından okuyor (#5 orta). scenarios_test herhangi bir S kimliğiyle geçiyor (#11). D29 \"yerleşim\" iddiası (#3). R52 ±5 sn ölçülmüyor. | Durum satırı elle yazılıyor; test adı geçse de testin var olduğu ya da iddiayı sınadığı denetlenmiyor. | Yok. Yalnızca auditor ve reviewer'ın düzyazı maddesi. |\n| **C. 409 VERSION_CONFLICT'te işe yaramayan \"Tekrar dene\"** | 7. D13 Faz 5 M4 revizyonu (segment formu eski değerle). Faz 5 M4 #4 orta: Approval, ContentEditor, SendDialog, SchedulePanel'de çıkış yok. #8 CampaignView. ErrorBanner #4 orta. D31 denetimi (onay, gönder, plan). D31 incelemesi #12 SendDialog ve #13 CampaignView. Faz 5 kapanış #2 (içerik kaydı). | ErrorBanner'da `retry` ve `reload` her çağrı yerinde ayrı prop. Koda göre karar merkezi değil; her yeni panel aynı hatayı yeniden yapıyor. | Yok. ErrorBanner `reload` sunuyor ama zorunlu değil. |\n| **D. Kaydedilmemiş düzenlemenin kaybı** | 7'den fazla. M4 #3 orta: `beforeunload` ve route-leave yok. Dil seçeneği düzenleyiciyi yeniden kuruyor (#1 orta). Üretim sürerken dil seçeneği (#12). Elle yazma (#2 orta). D31: regenerate, sayfadan çıkış. #16 `returnValue` atanmıyor. Faz 5 kapanış #3: açık gönder diyaloğu ve plan formu. #13 onaylı kampanyada kaydedilmemiş içerik. | `dirty` durumu bileşenlerde dağınık. Her yeni mutasyon düğmesi kilidi ayrıca bilmek zorunda. | Kısmi: `store.contentDirty` ve CampaignView'daki leave guard. Yeni düğmeyi zorlayan bir şey yok. |\n| **E. Bayat ya da başka kampanyanın sonucu ekranda** | 8'den fazla. D31 #1 yüksek: `load()` `detail`'i temizlemiyor. #4 orta: `editingBrief` ve `draftBrief` B'ye taşınıyor. D13 M4 revizyonu: geç yanıt yeni sayfaya yazılıyor. RecipientPreview sırası (#13). CampaignListView süzgeç yarışı (#1 orta). LLMCallsPanel (#12). SchedulePanel `min`/`max` (#8). Kitle hatası bileşende kalıyor (#7 orta). Biten akışta donmuş hızlar (#2 orta). `schedule_failure` kalıyor (#1 yüksek). | Bileşenler `request()`'i doğrudan çağırıyor. İstek sırası ve iptali (epoch/AbortController) için ortak bir yardımcı yok. | Yok. Yalnızca tek tek Vitest'ler (`ui-gaps`, `audit.spec`). |\n| **F. Idempotency-Key yeniden kullanımı ya da yanlış yenilenmesi** | 6. Plan ve iptal sürümü artırmıyor (ABA, #2 yüksek). Kaybolan plan yanıtının anahtarı (Faz 5 kapanış #1 ve #1 orta). `unschedule` anahtarı tutmuyor (#9). NewCampaignView geri almada anahtarı sıfırlıyor (#11). Eski brief'e dönüşte anahtar (açık düşük). D31 replay eski gövdeyi basıyor. | Anahtar üretimi üç yerde: `campaign.ts actionKey`, `NewCampaignView`, `sse.ts`. Anahtarın neye bağlı olacağı (sürüm, `updated_at`, gövde) her yerde ayrı düşünülüyor. | Kısmi: sunucu tarafı testleri (`TestConcurrentDuplicatesProduceOneEffect`). İstemci kuralı tek yerde değil. |\n| **G. Zamanlama testleri (`time.Sleep`, gevşek ya da çok sıkı sınır)** | 8'den fazla. Faz 4 açık: sonuç yazımı tekrarında `time.Sleep`. #11 worker, provider ve approve testlerinde Sleep. #12 `worker_test:407` Sleep(1500ms). #14 `hardening_test` Sleep (D31'de de açık). #14 `stream_test` 200/400 ms. #2 orta `pacing_test` sınırı 51. #5 e2e örnekleme. #12 e2e bekleme toplamı. Şu an backend'de 10 test dosyasında 26 `time.Sleep` var. | Koşul beklemesi yardımcısı var ama kullanılması zorunlu değil. | Yalnızca code-reviewer madde 7. Lint yok. |\n| **H. Zayıf ya da boş assert** | 8'den fazla. #12 kilit testi düğme bulmasa da geçiyor. #11 `redesign.spec` \"hiç kırılamaz\". #16 `ui-gaps` gevşek regex. #5 `metrics_test` `<`. #1 orta `ratelimit_test` 1–60. #4 orta `api_test` süzgeç. #8 grafik yalnızca `M`. #6 A/B testi. | Döngüyle `findAll` üzerinde assert: liste boşsa test geçer. | Yalnızca reviewer madde 7. |\n| **I. Arka plan döngüsünde panik, sıcak döngü, head-of-line** | 10'dan fazla. Faz 4 #2 orta: Prepare veya Reserve hatasında bekleme yok. #3 kalıcı genişletme hatası. #4 LIMIT 20 açlığı. D31 (panik süreci düşürüyor, render hatası partiyi düşürüyor). #5 orta plan head-of-line. D31 incelemesi #1, #5, #8: `send`/`settle` goroutine'leri recover dışında. #12 kira `defer` değil. #5 observer kanalda bloklanıyor. #10 backoff haritası temizlenmiyor. | Her yeni `go` ve döngü korumayı yeniden yazıyor. worker/dispatch/campaign'de 8 `go` noktası var, ortak bir `safeGo` yok. | Kısmi: run.go ve dispatcher'da recover, `campaign.Backoff`, D31 testleri. Yeni `go` ifadesini zorlayan bir şey yok. |\n| **J. DB ve G/Ç'de süre sınırı yok** | 6. Faz 5 #1 orta: worker DB çağrıları. #6 api'de `statement_timeout` yok. #6 orta `live.Read`. #7 `/events` yazımı. #8 Rollback. #2 orta: akışsız `POST /segment` kapanışta kesilmiyor. | Süre sınırı çağrı başına `context.WithTimeout` ile ekleniyor; havuz düzeyinde bir taban yok. Kodda `statement_timeout` hiç yok. | Kısmi: `DBTimeout` yalnızca dispatcher'da. |\n| **K. Loglarda ya da yanıtta serbest metin (olası kişisel veri)** | 4. Faz 3: logx telefon ve e-postayı maskelemiyordu. #17 `fmt.Sprint(r)` ile panik değeri. Faz 5 kapanış açık: `gate.go:57` `stringify(p)`, şu an hâlâ kodda. #8 ayrıştırıcının `detail` metni istemciye gidiyor. | `logx.PanicValue` var ama kullanılması zorunlu değil. `recover()` 7 yerde. | Kısmi: logx maskeleme testleri. `recover`/panic loglamasına kural yok. |\n| **L. `time.Now` ile `app_now` (D9)** | 5. B2 (tasarım). #9 `backoff.go` `time.Now`. #7 `ratelimit.go` (D9). #7 `lastSlot` duvar saatinde. Faz 4 \"yerel saat\". #5 `approve.go` iki ayrı `app_now`. Mac uyku sıçraması (gözlem). | İstisnalar (tempo, hız sınırı) meşru ama işaretsiz. dispatch'te 7, api'de 6 `time.Now` var. | Yok. Yalnızca reviewer madde 5. |\n| **M. Türkçe metin ve uzunluk kuralının kenarları** | 8'den fazla. JS `trim()` ile Go farkı (#6, sonra lint'e bağlandı). Şema `maxLength` NFC'den önce (#11). `char_length` ham değerde (#10). Onay notu NFC'den önce ve `maxlength` UTF-16 sayıyor (#9). JS regex `\\s` (#10, iki kez). title.ts emoji/NFD vektörü yok (#5 orta). Gövde sayacı (#4 orta). SMS parçası `{{…}}` ile (#12). Brief sayacı. | Lint yalnızca harf dönüşümü ve trim'i kapsıyor. HTML `maxlength`, regex `\\s`, şemadaki ve SQL'deki uzunluk kapsam dışı. | Kısmi: forbidigo ToLower/EqualFold, ESLint toLowerCase/trim, ortak vektörler. |\n| **N. Yeni davranışın ya da düzeltmenin testi yok** | 20'den fazla satır (\"7 (eksik test)\"). Örnekler: S30 geç kabul, S38, HMAC token, PUT /content 409, akışlı 429, `retry-after-ms`, migration 00006 CHECK'leri, `<img onerror>` Vitest, `variantFor` ile SQL, D31 #7. | Kural düzyazı (\"önce kırmızı test\"); mekanik karşılığı yok. | Yalnızca reviewer madde 7 ve kullanıcının iş akışı. |\n| **O. Retry-After ve sınırlar** | 5. #1 orta (iki kez) 60 sn kırpma. #2 orta test edilmeyen dallar. #8 orta akışlı 429. Faz 4 ve #6 `Date` başlığı. | İki ayrı ayrıştırıcı var: `httpx/retryafter.go` ve `llm/runner.go:453-456`. | Kısmi: `httpx.RetryAfter`, ama tek yer değil. |\n| **P. Sınırsız liste ya da sorun sayısı** | 5. `/llm-calls` sayfasız (M3 #3 ve M4 #4). İçerik sorunlarına tavan yok (#1 orta). `longLists` sınırsız (#15). Kuyruk gauge'u bütün tabloyu tarıyor (#10, #14). | `jsonx.MaxIssues` yalnızca segmentte uygulanıyor. | Kısmi. |\n| **R. Kabuk ve SQL birleştirme (fmt.Sprint dışı)** | 2. `api-smoke.sh:106` psql metnine kimlik gömüyor. `Makefile:70` `$(CAMPAIGN)` kabukta. | forbidigo yalnızca Go'yu görüyor. | Go'da var; betiklerde yok. |\n\nBir kez görülenleri (erişilebilirlik, set adı tutarsızlığı, en az yetki gibi) tabloya almadım. Erişilebilirlik 4 kez geçti, ama hepsi D29'un tek incelemesinden.\n\n## 2. Kalıcı önlem önerileri (2+ tekrar eden türler)\n\n| Tür | Önlem (ne denetler, nerede) | Maliyet | Yanlış alarm riski |\n|---|---|---|---|\n| A | `policy/docrefs_test.go`: koddaki ve dokümanlardaki her `D\\d+`, `R\\d+[a-z]?`, `S\\d+`, `Y\\d+` atfının DECISIONS, requirements ve arch'ta tanımlı olması (D26 vakası). Ayrıca `mockllm.Scenarios` ile README ve docs/api.md listesi; router uçları ile docs/api.md uç başlıkları; SSE olay adları. Mevcut `TestErrorCodesDocumented` deseni yeniden kullanılır. | M | Düşük. Geri çekilmiş kimlikler için izin listesi gerekir. Anlamsal kayma (yanlış cümle) yakalanmaz. |\n| A (ek) | commit-gate'e uyarı (engel değil): `internal/<pkg>` değişip D veya `docs/` değişmediyse paketin andığı D kimliklerini listeler. | S | Yüksek. Bu yüzden yalnızca uyarı. |\n| B | `policy/status_evidence_test.go`: requirements.md §8 tablolarında `tamam` ya da `→ tamam` olan her satır en az bir kanıt adı taşır ve bu ad gerçekten bulunur. Kanıt: `Test\\w+` (repoda `func TestX` var), `*.spec.ts`/`*.e2e.ts` (dosya var) ya da CI run kimliği (`\\d{11}`). Ölçüm iddiaları (\"sn\", \"≤\") için sayı ve komut adı aranır. | M | Orta. Elle doğrulanan satırlar için açık bir \"elle:\" etiketi gerekir. |\n| B (ek) | Golden testlerin beklentisi test dosyasında sabit ya da özetle tutulur. `TestPublishedPromptsDoNotChange` bunu kısmen yapıyor; segment golden'ını da kapsayacak biçimde genişletilir. | S | Düşük. |\n| C | ErrorBanner'da `code === 'VERSION_CONFLICT'` iken `retry` prop'u yok sayılır, `reload` zorunlu gösterilir; karar kodda, çağıranda değil. Vitest `errors.spec`: `retry=true` ile VERSION_CONFLICT'te \"Tekrar dene\" yok, \"Güncel hâlini yükle\" var. Bir de kaynak tarama testi: ErrorBanner kullanan ve `@reload` bağlamayan bileşen yok. | S | Düşük. |\n| D | Store'da tek `anyDirty` hesaplanan alanı. Vitest tablo testi: dirty iken `data-test` listesindeki bütün mutasyon kontrolleri (regenerate, send, schedule, dil, A/B, onay) `disabled`. Yanında bir tarama testi: `.vue` dosyalarında `store.(send|schedule|generate*|set*|approve)` çağıran her düğme listeye kayıtlı olmalı; yeni düğme listeye girmeden test kırmızı. | M | Orta. Dirty olmayan durumda da serbest olması gereken düğmeler için izin listesi. |\n| E | Ortak `useLatest()` yardımcısı (epoch + AbortController, kampanya kimliği değişince iptal). ESLint `no-restricted-imports`: `components/**` ve `views/**` `api/client`'tan `request`'i içe aktaramaz; yalnızca store'lar ve composable. Vitest'te genel bir \"geç yanıt\" testi: her store eylemi için A'nın gecikmiş yanıtı B açıkken `detail`'e yazılmaz. | M | Düşük ile orta. Kampanyadan bağımsız istekler (liste) de yardımcıdan geçmek zorunda kalır. |\n| F | İstemci anahtarı tek fonksiyonda: `actionKey(action, campaignId, version, updatedAt, bodyDigest)`. ESLint `no-restricted-syntax`: `newIdempotencyKey`'i `api/client` ve bu yardımcı dışında çağırmak yasak; NewCampaignView ve sse.ts de buna taşınır. Vitest özellik testi: aynı girdi aynı anahtar, `updated_at` değişince yeni anahtar. | S–M | Düşük. |\n| G | forbidigo `^time\\.Sleep$`, testler dahil her yerde. Ayrıca nolintlint `require-explanation: true` ve `require-specific: true`: meşru uykular (mock'un 1 sn'lik sınırı, R14a ölçümü) `//nolint:forbidigo // <neden>` taşır. 26 mevcut kullanım bir kez etiketlenir ya da koşul beklemesine çevrilir. | S | Düşük. İlk geçiş biraz emek ister. |\n| H | Vitest `setupFiles`'ta `beforeEach(() => expect.hasAssertions())`. `@vitest/eslint-plugin` kuralları: `expect-expect`, `no-conditional-expect`, `valid-expect`. `findAll` döngüleri için `findAllNonEmpty()` yardımcısı ve döngü içinde `findAll(...)` kullanımını yasaklayan `no-restricted-syntax`. Go tarafında `assert`ta `<` ya da `>=` kullanan gauge testi mekanik olarak yakalanamaz; reviewer'a kalır. | S | Orta. `hasAssertions` bazı yalnızca-render testlerini kırar, bunlara bir assert eklenir. |\n| I | `policy/goroutines_test.go` (go/ast): worker, dispatch, campaign ve api'nin üretim kodunda her `go` ifadesi ya `safego.Go(log, name, fn)` çağırır ya da gövdesinin ilk deyimi `defer safego.Recover(...)` olur. `recover()` yalnızca safego ya da logx içinde (aynı test). Döngü turu için de: `for` ile `time.Ticker` içeren fonksiyonlar `worker.loop` sarmalayıcısını kullanır. Sarmalayıcıda recover ve backoff var. | M | Düşük (8 `go` noktası). Döngü kısmında orta; o kısım isteğe bağlı. |\n| J | Havuz düzeyinde taban: `scc_app` rolüne migration'la `ALTER ROLE … SET statement_timeout = '15s'`, `idle_in_transaction_session_timeout`. `dbadmin_test`'te ayar doğrulanır. Uzun işler (genişletme, scale-check sayımı) `SET LOCAL` ile açıkça uzatır. | S | Orta. Uzun meşru sorgular ilk koşuda kırmızı olur, bunlar bilerek işaretlenir. |\n| K | (1) `gate.go:57`'deki `stringify` `logx.PanicValue`'ya taşınır. (2) I'deki AST testi ek olarak log çağrılarında `\"panic\"` anahtarının değerinin `logx.PanicValue(...)` olmasını denetler. (3) `\"error\"`/`\"err\"` anahtarlı log değerleri logx maskesinden geçer; logx handler düzeyinde zaten yapılıyorsa test bunu bir panik ve bir JSON ayrıştırma hatasıyla sınar. | S | Düşük. |\n| L | forbidigo `^time\\.(Now\\|Since\\|Until)$`, yalnızca `internal/(campaign\\|dispatch\\|idem\\|live\\|worker)` için (path-except deseni SQL kuralındaki gibi). Meşru tempo ve hız sınırı kullanımları `//nolint:forbidigo // D9 istisnası: <neden>` taşır; D9'daki istisna listesi bu etiketlerle eşleşir (isteğe bağlı policy testi). | S | Orta. dispatch'teki yaklaşık 7 monoton saat kullanımı etiketlenir. |\n| M | (1) ESLint `vue/no-restricted-static-attribute` ve `vue/no-restricted-v-bind`: `maxlength` yasak, sayaç `src/text/count`'tan. (2) `no-restricted-syntax` ile `web/src/text` ve `i18n` dışında `\\s` içeren regex literal'i yasak, yerine paylaşılan boşluk kümesi. (3) Policy testi: Go SQL metinlerinde `char_length(` ya da `length(` yok. (4) `text-vectors.json`'daki NFD ve emoji vektörleri tablo testinde metin alan bütün API uçlarına (brief, PUT content, onay notu, kural değeri) gönderilir: NFC sonrası sınırda kabul, üstünde 422, asla 500. | M | (1) ve (3) düşük. (2) orta: URL ve e-posta regex'leri izin listesi ister. |\n| N | commit-gate'e kural: `backend/internal/<pkg>/*.go` ya da `web/src/**` (test dışı) değişen bir commit aynı pakette veya `__tests__`'te bir test dosyası da değiştirmeli. Yoksa engeller; ASCII bir `No-Test: <neden>` trailer'ı muaf tutar. `TestCommitGate`'e örnek girdiler eklenir. Alternatif (daha pahalı): `go test -coverprofile` ile değişen fonksiyonlarda kapsam 0 ise kırmızı. | S (trailer) / L (kapsam) | Trailer yolunda orta: yeniden düzenlemeler trailer ister. Kapsam yolunda düşük, ama yavaş. |\n| O | Policy testi: `\"Retry-After\"` başlığı yalnızca `internal/httpx` içinde okunur (`Header.Get`). `llm/runner.go:453-456` `httpx`'e taşınır, `Retry-After-Ms` desteği oraya eklenir. Tek ayrıştırıcı ortak bir vektör tablosuyla sınanır: saniye, HTTP-date ile `Date`, `-ms`, tavan. | S | Düşük. Mock'ların `Set` çağrıları serbest. |\n| P | Sorun listeleri tek noktada kırpılır (apperr veya jsonx yanıt yazımı `MaxIssues`). Policy ya da birim testi: 1.000 `{{x}}` içeren içerik en fazla `MaxIssues` sorun döner. Liste uçları için `limit` zorunlu: router'daki her `GET` liste ucunun testinde `limit=1000` ile 422 ya da kırpma. | S–M | Düşük. |\n| R | Policy testi: `scripts/*.sh` ve Makefile'da `psql … -c \"…$` deseni yasak; değer `-v name=… :'name'` ile geçer. Makefile'da `$(VAR)` kabuk metnine değil ortam değişkenine. | S | Düşük. |\n\n**Öncelik önerisi** (maliyet ve tekrar oranına göre): G, L, K, O, C ve F (hepsi S, düşük yanlış alarm) ilk partide; ardından A, I ve J. B ve N süreç yükü getirdiği için ayrı karar ister. Alternatif: yalnızca code-reviewer kontrol listesine A, C, D, E ve I maddelerini eklemek. Ucuz, ama geçmiş gösteriyor ki düzyazı madde aynı türün tekrarını önlemedi: madde 7 varken G, H ve N 20'den fazla kez çıktı.\n\n**Not:** `backend/internal/api/gate.go:57` hâlâ `textx.Truncate(stringify(p), 300)` ile panik değerini serbest metin olarak logluyor. Bu Faz 5 kapanışından açık kalan bulgu, K'nın canlı örneği.\n\nİlgili dosyalar:\n- ~/Desktop/case_study_claude/backend/.golangci.yml\n- ~/Desktop/case_study_claude/web/eslint.config.js\n- ~/Desktop/case_study_claude/backend/internal/policy/\n- ~/Desktop/case_study_claude/.claude/hooks/commit-gate.sh\n- ~/Desktop/case_study_claude/.claude/agents/code-reviewer.md\n- ~/Desktop/case_study_claude/web/src/components/ErrorBanner.vue\n- ~/Desktop/case_study_claude/web/src/stores/campaign.ts\n- ~/Desktop/case_study_claude/web/src/views/NewCampaignView.vue\n- ~/Desktop/case_study_claude/web/src/api/sse.ts\n- ~/Desktop/case_study_claude/backend/internal/llm/runner.go\n- ~/Desktop/case_study_claude/backend/internal/httpx/retryafter.go\n- ~/Desktop/case_study_claude/backend/internal/api/gate.go\n- ~/Desktop/case_study_claude/backend/internal/worker/run.go\n- ~/Desktop/case_study_claude/backend/internal/dispatch/dispatcher.go"
}
```

#### Araç sonucu

```
{"success":true,"message":"Report delivered to your caller."}
```
