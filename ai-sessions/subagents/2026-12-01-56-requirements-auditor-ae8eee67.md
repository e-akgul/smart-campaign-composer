# Ajan 56: requirements-auditor — Audit Faz 6 requirements

Başlangıç 2026-12-01 19:17:35 · model claude-opus-5-5 · ana oturumdaki çağrı `toolu_01JJVsCwqgLjCnzdRu5Mw5HJ`

## Görev · 2026-12-01 19:17:35

Faz 6 (teslim) kapanış denetimi. Repo: ~/Desktop/case_study_claude, master = dev/faz-5 = d54789e. Dosya değiştirme.

Fazın hedefi (kullanıcı): README'yi bitir (iskelet notu yok; kısa mimari özeti; health check ve metrics uçları; "Bilinen sınırlamalar" ve "Geliştirme fırsatları": gerçek Claude API ile denenmedi, testler ve ekran görüntüleri sahte modelle; A/B'de kazanan seçilmiyor; kendine test gönderimi, kişi başına sıklık sınırı, sessiz saatler, İYS ve SMS ret talimatı, Türkçe karakterlerin SMS uzunluğuna etkisi kapsam dışı). README, DECISIONS, architecture.md, api.md ve requirements.md'nin kodla çelişen ya da bayat yerlerini düzelt; requirements.md'yi son hâline getir. Tekrar eden inceleme bulgularına kalıcı önlemler (DECISIONS D32). CLAUDE.md'yi sadeleştir. dev/faz-5'i master'a al; master'da CI yeşil; temiz klondan `docker compose up` ve `make test` müdahalesiz. Teslim çıktıları (case): repo linki (public: https://github.com/<git-kullanici>/smart-campaign-composer), `docker compose up` ile kurulum (seed ve mock provider dahil), `make test`, README (kurulum ve kısa mimari özeti), DECISIONS.md, ai-sessions/ (Claude oturum export'u).

Denetle (alt madde düzeyinde, kabul kriterine karşı): R46, R47, R48, R49, R50, R51, R40a, R36f; ayrıca D32'nin söylediği önlemlerin repoda gerçekten var olduğu (`.golangci.yml` forbidigo ve nolintlint kuralları, `backend/internal/policy/guards_test.go`, `web/src/__tests__/guards.spec.ts`, `web/src/__tests__/setup.ts`, `web/eslint.config.js` no-restricted-imports, `web/src/api/keys.ts`). ai-sessions/: README tablosu, ana döküm dosyası, subagents/ (55 dosya bekleniyor) ve attachments/ var mı, README'deki biçim açıklaması dosyalarla tutuyor mu; dökümde yerel kullanıcı yolu (/Users/<gerçek ad>) ya da e-posta kalıp kalmadığını Grep ile örnekle (yer tutucular `~`, `<kullanici>`, `<e-posta>`, `<git-kullanici>`, `<redacted>` normaldir; /Users/<redacted>, /Users/<redacted>, node, nonroot örnektir).

requirements.md §8'deki "Faz 6 — Teslim (sürüyor)" kaydını ve Durum sütununu oku. Bu oturumda koşulan ve kayda henüz girmemiş ölçümler: master CI 46721880657 (d54789e) yedi iş success; ai-sessions commit'i d54789e; scrub-check 0 bulgu, gitleaks temiz. Bunları kanıt olarak kabul edebilirsin.

Çıktı Türkçe: tablo (ID ve alt madde, mevcut durum, önerilen durum, kanıt dosya:satır, eksik); bayat ya da çelişen ifadeler listesi (dosya:satır); en önemli bulguların kısa listesi.

## Görev · 2026-12-01 19:17:35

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

### Araç çağrısı: Grep

```
{
 "pattern": "^\\| (R46|R47|R48|R49|R50|R51|R40|R36) ",
 "path": "~/Desktop/case_study_claude/docs/requirements.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
91:[Omitted long matching line]
95:| R40 | NF | Modüler yapı ve kod kalitesi | (a) Backend paketleri sorumluluğa göre ayrık, bağımlılık yönü README'de; (b) `make lint` 0 hata (Go ve frontend lint/tip kontrolü); (c) çekirdek paketlerde (segment, şablon/limit, gönderim, LLM ayrıştırma) satır kapsamı ≥ %70 | B §Proje yapısı; C §Değerlendirme (Test ve kod kalitesi %15) | ◐ | MVP | kısmi |
107:| R46 | NF | README.md | Kurulum ve ön koşullar, kısa mimari özeti (bileşen şeması), kullanım akışı, test komutları, env tablosu, mock ve gerçek LLM modunun nasıl seçildiği, bilinen sınırlamalar (ör. "gerçek modelle canlı doğrulanmadı"), kapsam dışı bırakılanlar, geliştirme fırsatları; Türkçe; içindeki her komut R49'a göre doğrulanmış; README'de adı geçen her bileşen kodda var | C §Teslim, §Kapsam notu; ◆ sınırlamalar ve geliştirme fırsatları: B §Kapsam | ◐ | MVP | tamam |
108:| R47 | NF | DECISIONS.md | Her önemli karar (teknoloji seçimleri dahil) için bağlam, ≥ 2 alternatif, seçim, gerekçe, trade-off; en az: diller/çatılar, DB, kuyruk, hız sınırlayıcı, tekillik + retry, LLM çıktı stratejisi (yapılandırılmış çıktı + stream), segment DSL, canlı iletim (SSE/WS/polling), mock tasarımı, test stratejisi; Ek B'deki review sorularının her biri yanıtlanmış | C §Teslim; ◆ alternatifler ve trade-off: B §Mimari | ◐ | MVP | tamam |
109:[Omitted long matching line]
110:| R49 | NF | Dokümandaki komutlar gerçekten çalışır | (a) README ve CLAUDE.md'deki komutlar Makefile hedefleri ya da compose komutlarıdır; (b) bir kontrol (ör. `make docs-check` ya da CI adımı) dokümanlarda geçen `make <hedef>` adlarının Makefile'da var olduğunu doğrular; (c) teslimden önce temiz klonda README adımları baştan sona uygulanır, sonuç kaydedilir; (d) `.env.example`, kodun okuduğu env değişkenleriyle birebir eşleşir (test) | B §Proje yapısı | ◆ | MVP | tamam |
111:| R50 | NF | ai-sessions/ | (a) Tüm Claude oturumlarının export'ları (Claude Code export'u, claude.ai paylaşım linkleri) `ai-sessions/` altında; (b) `ai-sessions/README.md`: oturum listesi (faz, tarih, araç); (c) ◆ kullanılan diğer AI araçları ve kayıtları belirtilir; (d) ◆ temizlik taraması (ör. `make scrub-check`): API key desenleri, şifre, e-posta, telefon, yerel kullanıcı yolları için 0 eşleşme | C §AI araçları, §Teslim; (c, d) B §AI oturum kayıtları | ◐ | MVP | kısmi |
112:| R51 | NF | Repo teslimi ve süre | (a) GitHub/GitLab'da değerlendiricinin erişebildiği repo; (b) git geçmişinde gizli bilgi yok (tarama 0 bulgu), `.env` hiç commit edilmemiş; (c) teslim **7 gün** içinde | C §Teslim, başlık | | MVP | kısmi |
578:| R36 | kısmi → kısmi | (g) tamam: ratelimit testleri, root olmayan konteynerler. (a) imajlar zafiyet için taranıyor, gizli bilgi için taranmıyor (repoda secrets-scan 0). (f) README'de giriş ve yetki yokluğu sınırlaması yok: Faz 6 |
582:| R40 | kısmi → kısmi | (c) dört paket ≥ %80, jsonx %69,0 |
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/docs/requirements.md",
 "offset": 85,
 "limit": 30
}
```

#### Araç sonucu

```
85	
86	| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
87	|---|---|---|---|---|---|---|---|
88	| R33 | NF | Eşzamanlı işlemler ve tekrar eden istekler | (a) Yan etkili POST'lar (oluştur, onayla, gönder) `Idempotency-Key` destekler: aynı anahtar + aynı gövde → aynı yanıt, yeni yan etki yok; aynı anahtar + farklı gövde → 422; (b) durum geçişleri atomik: aynı kampanyaya 20 paralel "gönder" → 1 geçiş, diğerleri 409 ya da aynı idempotent yanıt; (c) içerik düzenlemede iyimser kilit (sürüm/ETag): eski sürümle kayıt → 409; (d) kampanya başına aynı anda tek üretim, ikinci istek 409; (e) eşzamanlılık testleri race detector ile koşar | B §Güvenilirlik ("eşzamanlı işlemler ve tekrar eden istekler") | ◆ | MVP | tamam |
89	| R34 | NF | Açık durum makinesi | (a) Kampanya ve mesaj durumları ile izinli geçişler tek yerde tanımlı ve dokümante; (b) geçersiz geçiş → 409, durum değişmez; (c) tablo tabanlı test her (durum, eylem) çiftini doğrular | T (R13, R14, R33) | | MVP | tamam |
90	| R35 | NF | Çökme, yeniden başlatma ve graceful shutdown | (a) SIGTERM'de worker yeni iş almaz, uçuştaki işleri ≤ 10 sn içinde bitirir ya da serbest bırakır; (b) `kill -9` sonrası "gönderiliyor"da takılan mesajlar lease süresi (öneri 30 sn) dolunca geri alınır; (c) 2.000 mesajlık gönderimin ortasında worker öldürülüp yeniden başlatılır → kayıp 0, yineleme 0; (d) mock provider 30 sn tamamen kapalı kalırsa sistem kilitlenmez ve mesajlar retry ile tamamlanır (R17a ufku içinde, kayıp 0); (e) DB ≤ 30 sn erişilemezse API 503 döner, worker'lar bekler; DB dönünce müdahalesiz toparlanır; (f) sağlayıcı %100 hata verirse kampanya döngüye girmez: azami denemeden sonra mesajlar `failed`, kampanya `completed_with_failures` | B §Güvenilirlik ("sistemin dayanıklılığı", "gönderim sürecinin güvenilirliği") | ◆ | MVP | tamam |
91	| R36 | NF | Güvenlik temelleri | (a) Gizli bilgi yalnızca env'den; repo ve imajlarda key yok (gizli bilgi taraması 0 bulgu); (b) tüm API girdileri doğrulanır, her endpoint için en az bir olumsuz test; (c) tüm SQL parametreli; (d) CORS yalnızca frontend origin'i; (e) loglarda telefon/e-posta maskeli; (f) uygulama girişi ve rol yetkisi MVP'de yok (Y1), README'de sınırlama olarak yazılır; (g) LLM endpoint'lerinde istemci başı hız sınırı (öneri 10/dk) ve root olmayan kullanıcıyla çalışan konteynerler | B §Mimari ("güvenlik"); (a) C §Kaynaklar | ◆ | MVP (g: Bonus) | kısmi |
92	| R37 | NF | Ölçeklenebilirlik | (a) Kitle sayımı ve kuyruğa alma DB içinde toplu yapılır (alıcılar uygulama belleğine tek tek yüklenmez); çoklu worker davranışı DECISIONS.md'de açıklanır; (b) `SEED_USERS=100000` ile sayım ≤ 2 sn, kuyruğa alma ≤ 30 sn; ölçülüp README'ye yazılır; (c) 2 worker replikasıyla R15 ve R16 testleri geçer | B §Mimari ("ölçeklenebilirlik"); C §İş bağlamı ("milyonlarca kişiye") | ◆ | MVP (a); Bonus (b, c) | tamam |
93	| R38 | NF | Yapılandırılmış loglar | (a) JSON log, İngilizce; (b) her satırda `request_id`, ilgili satırlarda `campaign_id` / `message_id`; (c) PII maskeli (R36e); (d) log seviyesi env ile | T (C §Takip; B §Kısıtlar: log İngilizce) | | MVP | tamam |
94	| R39 | NF | Frontend dayanıklılığı ve FE–BE bütünlüğü | (a) Her asenkron eylemde yükleniyor / hata / boş durumu tanımlı; (b) yan etkili butonlar istek süresince pasif ve `Idempotency-Key` gönderir (çift tıklama tek etki); (c) ağ hatasında Türkçe mesaj + yeniden dene; (d) canlı akış kopunca otomatik yeniden bağlanma (R20d); (e) frontend birim testleri: karakter sayacı, değişken önizlemesi, stream birleştirme, dashboard sayaç hesabı; (f) ◆ arayüzde çalışmayan kontrol ya da yarım bonus yok ("geliştirilen her özellik uçtan uca tamamlanmalı") | C §Değerlendirme (Frontend %20); B §Test ("FE–BE akışı bütünlüklü"); (f) B §Kapsam | ◐ | MVP | kısmi |
95	| R40 | NF | Modüler yapı ve kod kalitesi | (a) Backend paketleri sorumluluğa göre ayrık, bağımlılık yönü README'de; (b) `make lint` 0 hata (Go ve frontend lint/tip kontrolü); (c) çekirdek paketlerde (segment, şablon/limit, gönderim, LLM ayrıştırma) satır kapsamı ≥ %70 | B §Proje yapısı; C §Değerlendirme (Test ve kod kalitesi %15) | ◐ | MVP | kısmi |
96	| R41 | NF | Dil kuralları | README, DECISIONS.md, docs/ ve arayüz metinleri Türkçe; kod, kod yorumları, loglar ve commit mesajları İngilizce; API hata yanıtı biçimi Y24'e göre | B §Kısıtlar | ◆ | MVP | kısmi |
97	| R61 | NF | Teknoloji kısıtları | Frontend Vue.js, backend Go, LLM Claude API; başka backend dili ya da LLM sağlayıcısı yok (doğrulama: backend kodu Go modülünde, frontend Vue projesinde; bağımlılık listelerinde Anthropic SDK'sı dışında LLM SDK'sı yok) | C §Teknoloji, başlık ("LLM Claude API"); ◆ Go seçimi: B §Kısıtlar; §7 | ◐ | MVP | tamam |
98	
99	### 1.7 Teslimat ve süreç
100	
101	| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
102	|---|---|---|---|---|---|---|---|
103	| R42 | NF | `docker compose up` ile tek komut kurulum, ek müdahale yok | (a) Temiz klonda, `.env` oluşturmadan, yalnızca `docker compose up` ile DB, migration, seed, API, worker, mock provider ve frontend ayağa kalkar; arm64 ve amd64'te; (b) uzun ömürlü servislerin hepsi healthy, migration/seed işi 0 koduyla biter; (c) frontend README'deki adreste açılır, örnek brief ile akış tamamlanır; (d) ikinci `up` seed'i çoğaltmaz; (e) ön koşullar ve asgari sürümler README'de; (f) portlar env ile değiştirilebilir | C §Teslim; ◆ "ek müdahale olmadan" ve `.env`'siz çalışma: B §Test | ◐ | MVP | tamam |
104	| R43 | NF | `make test` | (a) Tek komut: backend birim ve entegrasyon, frontend birim, API düzeyi uçtan uca testler; (b) ön koşul Y22'ye göre; (c) key tanımsızken geçer; (d) başarı = exit 0, başarısızlık ≠ 0; (e) ardışık 3 koşuda aynı sonuç (kararsız test yok); (f) imajlar hazırken ≤ 5 dk | C §Teslim; B §Test | ◐ | MVP | tamam |
105	| R44 | NF | Temel akış uçtan uca çalışır ve otomatik test edilir | ◆ Otomatik test: gerçek DB + kuyruk + mock LLM + mock provider ile brief → segment → içerik → onay → gönderim → `completed`; mesaj sayısı = erişilebilir kitle; yinelenen 0; izinsizlere 0; provider kaydındaki her SMS ≤ 160, her konu ≤ 80 karakter. Tarayıcı tabanlı E2E: R57 | C §Giriş ("uçtan uca bir sistem"); ◆ otomatik test: B §Güvenilirlik, §Test | ◐ | MVP | tamam |
106	| R45 | NF | Olumsuz senaryo testleri | En az: geçersiz LLM çıktısı sınıfları (R24), segment enjeksiyonu (R3), limit aşımı (R8, R9), bilinmeyen değişken (R10), izinsiz alıcı (R6), sağlayıcı 5xx/429/zaman aşımı (R17), çökme (R35), eşzamanlı istek (R33), geçersiz durum geçişi (R34); ayrıca architecture.md §10'daki kayıp ve çift gönderim senaryolarının (S1–S39) her biri en az bir testle karşılanır; test adları senaryoyu anlatır | B §Test ("olumlu ve olumsuz senaryolar birlikte") | ◆ | MVP | tamam |
107	| R46 | NF | README.md | Kurulum ve ön koşullar, kısa mimari özeti (bileşen şeması), kullanım akışı, test komutları, env tablosu, mock ve gerçek LLM modunun nasıl seçildiği, bilinen sınırlamalar (ör. "gerçek modelle canlı doğrulanmadı"), kapsam dışı bırakılanlar, geliştirme fırsatları; Türkçe; içindeki her komut R49'a göre doğrulanmış; README'de adı geçen her bileşen kodda var | C §Teslim, §Kapsam notu; ◆ sınırlamalar ve geliştirme fırsatları: B §Kapsam | ◐ | MVP | tamam |
108	| R47 | NF | DECISIONS.md | Her önemli karar (teknoloji seçimleri dahil) için bağlam, ≥ 2 alternatif, seçim, gerekçe, trade-off; en az: diller/çatılar, DB, kuyruk, hız sınırlayıcı, tekillik + retry, LLM çıktı stratejisi (yapılandırılmış çıktı + stream), segment DSL, canlı iletim (SSE/WS/polling), mock tasarımı, test stratejisi; Ek B'deki review sorularının her biri yanıtlanmış | C §Teslim; ◆ alternatifler ve trade-off: B §Mimari | ◐ | MVP | tamam |
109	| R48 | NF | AI araç yönergeleri projeye özgü | (a) CLAUDE.md: dizin haritası, çalışan komutlar, dil kuralları, mimari sınırlar, değişiklik tarifleri (ör. yeni segment alanı ya da yeni prompt sürümü ekleme); (b) Faz 3'te kurulacak her hook, skill ve subagent (ve rule) somut bir işi otomatikleştirir (ör. ai-sessions gizli bilgi taraması, commit öncesi lint/test); amacı, tetiklenme koşulu ve nasıl doğrulandığı CLAUDE.md'de yazılı; her biri en az bir kez çalıştırılır ve sonucu kaydedilir | B §Proje yapısı; (b) MVP ve Faz 3: B §Faz 1 kapanış notları | ◆ | MVP ((b): Faz 3) | kısmi |
110	| R49 | NF | Dokümandaki komutlar gerçekten çalışır | (a) README ve CLAUDE.md'deki komutlar Makefile hedefleri ya da compose komutlarıdır; (b) bir kontrol (ör. `make docs-check` ya da CI adımı) dokümanlarda geçen `make <hedef>` adlarının Makefile'da var olduğunu doğrular; (c) teslimden önce temiz klonda README adımları baştan sona uygulanır, sonuç kaydedilir; (d) `.env.example`, kodun okuduğu env değişkenleriyle birebir eşleşir (test) | B §Proje yapısı | ◆ | MVP | tamam |
111	| R50 | NF | ai-sessions/ | (a) Tüm Claude oturumlarının export'ları (Claude Code export'u, claude.ai paylaşım linkleri) `ai-sessions/` altında; (b) `ai-sessions/README.md`: oturum listesi (faz, tarih, araç); (c) ◆ kullanılan diğer AI araçları ve kayıtları belirtilir; (d) ◆ temizlik taraması (ör. `make scrub-check`): API key desenleri, şifre, e-posta, telefon, yerel kullanıcı yolları için 0 eşleşme | C §AI araçları, §Teslim; (c, d) B §AI oturum kayıtları | ◐ | MVP | kısmi |
112	| R51 | NF | Repo teslimi ve süre | (a) GitHub/GitLab'da değerlendiricinin erişebildiği repo; (b) git geçmişinde gizli bilgi yok (tarama 0 bulgu), `.env` hiç commit edilmemiş; (c) teslim **7 gün** içinde | C §Teslim, başlık | | MVP | kısmi |
113	
114	### 1.8 Bonus (case'te listelenenler)
```

### Araç çağrısı: Grep

```
{
 "pattern": "^#|Faz 6",
 "path": "~/Desktop/case_study_claude/docs/requirements.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
1:# Gereksinim Matrisi — Smart Campaign Composer
3:**Belge durumu:** Faz 5 kapandı (2026-12-01, tag `faz-5`). Faz 1–5 kapanış kayıtları §8'de. Faz 6 (teslim) sürüyor. **Kararlar:** Y1–Y25 önerilen varsayımlarla kabul edildi (§4, "Karar" sütunu); bu kararlara bağlı R satırları güncellendi. §5'teki kapsam ayrımı (MVP / Bonus / Kapsam dışı) ve bonus sırası da kabul edildi. Faz 1 kapanış notları (ton, tarih/son gün, abonelikten çıkma satırı, R48b, Durum sütunu) işlendi. İkinci bağımsız kontrolün bulguları (A61 ve A63 hariç) eklendi (§7).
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
447:| **R28** | kısmi | (b), (c), (e), (g) eklendi: TestResolve, TestClientWireContract, TestGoldenSegmentRequest, TestGoldenContentRequest, app.spec. (d) Faz 5, (f) Faz 6. |
473:- **Faz 6:** R28f, R46–R51; oturum kayıtlarının dışa aktarımı (R50, ai-session-export).
479:### Faz 5 — Dayanıklılık, gözlem, arayüz ve bonuslar (2026-11-30 – 2026-12-01, tag `faz-5`)
481:**Hedef (kullanıcı):** Kalan bütün geliştirme işi bu fazda biter; sonrasında yalnızca bağımsız inceleme ve teslim (Faz 6) kalır.
578:| R36 | kısmi → kısmi | (g) tamam: ratelimit testleri, root olmayan konteynerler. (a) imajlar zafiyet için taranıyor, gizli bilgi için taranmıyor (repoda secrets-scan 0). (f) README'de giriş ve yetki yokluğu sınırlaması yok: Faz 6 |
592:- **Faz 6 (teslim):**
617:### Faz 6 — Teslim (sürüyor; kapanış kullanıcıda)
636:## Ek A — İzlenebilirlik
697:## Ek B — Review görüşmesinde beklenen sorular (yanıtları DECISIONS.md'de)
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/docs/requirements.md",
 "offset": 560,
 "limit": 80
}
```

#### Araç sonucu

```
560	
561	| ID | Eski → yeni | Kanıt |
562	|---|---|---|
563	| R1 | kısmi → tamam | (b) ui-gaps.spec: hata alanın altında, sayaç kırpılmış metni sayar |
564	| R3 | kısmi → tamam | (c) TestListLengthsAreCountedAsSent (50 geçer, 51 kalır) |
565	| R4 | kısmi → tamam | (a), (f) ui-gaps.spec; TestSendSkipsAClosedChannel |
566	| R8 | kısmi → tamam | (d) ui-gaps.spec: kalan karakter, aşımda kaydet ve onay pasif |
567	| R14 | kısmi → tamam | (c) TestCrashAndRestartInTheMiddleOfALargeSend, TestAPIRestartDuringASend |
568	| R15 | kısmi → tamam | (a)–(c) chaos rate (CI): 91/91, ortalama 89,4/sn, iki worker iki kampanya; TestTwoWorkersShareTheLimit, pacing testleri |
569	| R16 | kısmi → tamam | (c) TestWorkerDiesBeforeTheResponse, chaos kill-worker |
570	| R17 | kısmi → tamam | (f) TestProviderOutageIsRetried; (g) TestABackingOffMessageDoesNotBlockTheOthers |
571	| R19 | kısmi → tamam | (f) D11 revizyonu (BTK raporu); TestShapeOfTheData, TestEdgeCasesAreAtFixedIDs |
572	| R20 | kısmi → tamam | (d) send-flow.spec, tarayıcı testi, TestAPIRestartDuringASend |
573	| R22 | açık → tamam | TestWorkerMetricsMatchTheDatabase, api metrics testleri, TestMetricsAreDocumented |
574	| R26 | kısmi → tamam | (f) errors.spec, LLM hata matrisi testleri |
575	| R28 | kısmi → tamam | (d) TestTheAPIKeyNeverLeaves, web derlemesinde key deseni; (f) smoke-live (key yoksa 2; CI'da mock'a karşı) |
576	| R32 | kısmi → tamam | (a) gecikme, token ve first_event testli; (d) TestTheCampaignListsItsLLMCalls, llm-calls.spec |
577	| R35 | açık → tamam | (a) TestShutdownReleasesWaitingMessages; (b)–(f) crash, outage testleri ve chaos'un beş adımı (CI) |
578	| R36 | kısmi → kısmi | (g) tamam: ratelimit testleri, root olmayan konteynerler. (a) imajlar zafiyet için taranıyor, gizli bilgi için taranmıyor (repoda secrets-scan 0). (f) README'de giriş ve yetki yokluğu sınırlaması yok: Faz 6 |
579	| R37 | açık → tamam | (a) enqueue tek INSERT…SELECT; (b) scale-check 0,96 sn / 0,36 sn, README; (c) chaos rate iki worker, TestTwoWorkersShareTheLimit |
580	| R38 | kısmi → tamam | (b) TestEveryRequestLogLineCarriesTheRequestID; TestWorkerDiesBeforeWritingTheResult (worker satırında campaign_id ve message_id) |
581	| R39 | kısmi → kısmi | (c), (d), (e) tamam. (a) kampanya sayfasının yükleme ve hata durumu testsiz; (b) içerik kaydında çift tıklama testsiz; (f) yokluk kanıtlanamaz, D31'in 4. grubu açık |
582	| R40 | kısmi → kısmi | (c) dört paket ≥ %80, jsonx %69,0 |
583	| R45 | açık → tamam | TestEveryScenarioHasATest (S1–S39) ve olumsuz sınıfların testleri |
584	| R52 | açık → kısmi | Planlama, iptal, geçmiş ve uzak an, tek başlatma (8 eşzamanlı), kapalıyken geçen plan, İstanbul saati testli. ±5 sn sapma ölçülmüyor (testler saati ileri alır) |
585	| R53 | açık → tamam | TestABSplitsEachLanguage, api languages testleri, send-flow.spec (kol payları) |
586	| R54 | açık → tamam | TestEnglishRecipientsGetTheEnglishSet, sets_test, api languages testleri. "Desteklenmeyen dil → tr" yapısal (seed'de üçüncü dil yok) |
587	| R57 | açık → tamam | sample-brief.e2e.ts; CI'ın browser test işi (46667217020) |
588	| R61 | açık → tamam | TestOnlyTheAnthropicSDKIsAnLLMClient |
589	
590	**Açık kalanlar**
591	
592	- **Faz 6 (teslim):**
593	  - R46 README'nin tamamı: mimari özeti, yapılmayanlar listesi, 5. satırdaki "iskelet", terim birliği, R36f sınırlaması, CI iş listesinde e2e.
594	  - R47 DECISIONS gözden geçirmesi: auditor'ün bulduğu kaymalar (architecture'da R28d ve S15 cümleleri ile README bölümü; D30'daki eski "%2"; D24'teki "R15a–c Faz 5").
595	  - R48b ve R50: oturum kayıtlarının dışa aktarımı.
596	  - R49c, R51.
597	- **Gereksinim boşlukları:** R36a (imajlarda gizli bilgi taraması), R39a ve R39b'nin iki testi, R40c (jsonx kapsamı), R52 (±5 sn ölçümü).
598	- **Bilerek açık bırakılan inceleme bulguları:**
599	  - D31: denetimin 4. grubu, denetim incelemesinin düşükleri, kapanış incelemesinin üç düşüğü.
600	  - D29 ve D30'un seçilmeyen maddeleri.
601	  - M3 ve M4 incelemelerinin seçilmeyen düşükleri:
602	    - /llm-calls sınırsız;
603	    - smoke-live'ın JSON hata kodu ve portu;
604	    - en az yetki (smoke-live'da migrator, Trivy root);
605	    - AI kayıtları panelinin kendini yenilememesi;
606	    - image-scan'in SIGINT temizliği;
607	    - Idempotency-Key'in eski brief'e dönüşte yenilenmesi;
608	    - kampanya sayfasında BRIEF_* hatasının yeri;
609	    - discardText'in sonuç adlarına testsiz bağlı olması.
610	- **Gözlemler:**
611	  - 2026-12-01 01:25–01:35'te Mac kapağı kapandı, 9 dk 45 sn uyudu. Uyanınca DB saati ileri atladı, Go'nun monoton saati atlamadı. Kanal başına 1 sn'de 181 istek gitti ve 67 mesaj `failed(exhausted)` oldu. Kullanıcı kararı: düzeltilmeyecek.
612	  - 2026-12-01 07:24'te disk doldu ve Docker VM çöktü. Kullanıcı onayıyla önbellekler temizlendi.
613	- **Dallar:** `dev/faz-5`'in master'a alınışı kullanıcı kararı. `faz-4` adında hem dal hem tag var (komutlarda tam ref).
614	
615	**Dışa aktarılacak oturumlar** (`ai-session-export`, kullanıcı başlatır): Faz 5'in bu oturumu (M0–M5, bonuslar, denetim ve kapanış), önceki fazların oturumları.
616	
617	### Faz 6 — Teslim (sürüyor; kapanış kullanıcıda)
618	
619	**Yapılanlar (2026-12-01):**
620	- README tamamlandı: mimari özeti, sağlık ve metrics uçları, env tablosu, bilinen sınırlamalar ve geliştirme fırsatları, bağımlılık yönü.
621	- DECISIONS, architecture, api.md ve requirements.md koda karşı denetlendi; bayat ve çelişen ifadeler düzeltildi, hiçbir kararın özü değişmedi.
622	- Tekrar eden bulgu türlerine kalıcı önlemler eklendi (D32).
623	- CLAUDE.md sadeleştirildi.
624	- `dev/faz-5` master'a fast-forward ile alındı (`2973c4c`).
625	
626	**Kanıtlar:**
627	
628	| Kanıt | Sonuç |
629	|---|---|
630	| `make lint`, `make test`, `make docs-check`, `make scrub-check` (`2973c4c`) | exit 0; 30 Go paketi ve 215 web testi; D32'nin policy testleri ilk koşuda kanıtsız iki §8 satırı buldu (R19, R43), düzeltildi |
631	| GitHub Actions 46693025424 (master, `2973c4c`) | Yedi iş success: lint, make test, compose smoke, browser test, chaos, image scan, secret scan |
632	| Temiz klon (R49c), elle | GitHub'daki master boş klasöre klonlandı (`2973c4c`, `.env` yok). Proje adı yerel veri volume'una dokunmamak için `-p scc-fresh`, başka ayar yok. `docker compose up`: altı servis healthy, web `/healthz` 200, `/api/meta` yanıt veriyor. Klonda `make test`: exit 0, 150 sn, 30 Go paketi ve 215 web testi |
633	
634	**Açık kalanlar:** R48b ve R50 (oturum kayıtlarının dışa aktarımı; `/ai-session-export` kullanıcı başlatır), R51 (repo erişimi ve süre), R36a, R39a–b, R40c, R52 (Faz 5 kaydındaki gibi).
635	
636	## Ek A — İzlenebilirlik
637	
638	**C → R**
639	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/docs/requirements.md",
 "offset": 109,
 "limit": 1
}
```

#### Araç sonucu

```
109	| R48 | NF | AI araç yönergeleri projeye özgü | (a) CLAUDE.md: dizin haritası, çalışan komutlar, dil kuralları, mimari sınırlar, değişiklik tarifleri (ör. yeni segment alanı ya da yeni prompt sürümü ekleme); (b) Faz 3'te kurulacak her hook, skill ve subagent (ve rule) somut bir işi otomatikleştirir (ör. ai-sessions gizli bilgi taraması, commit öncesi lint/test); amacı, tetiklenme koşulu ve nasıl doğrulandığı CLAUDE.md'de yazılı; her biri en az bir kez çalıştırılır ve sonucu kaydedilir | B §Proje yapısı; (b) MVP ve Faz 3: B §Faz 1 kapanış notları | ◆ | MVP ((b): Faz 3) | kısmi |
```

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
5	Pazarlamacının doğal dille yazdığı kampanya isteğini (brief) Claude ile hedef kitleye ve SMS/e-posta metnine çeviren, pazarlamacının onayına sunan, gönderimi kanal başına saniyede 100 mesaj sınırının altında yapan ve canlı izleten sistem (Insider One case çalışması).
6	
7	**Değerlendiren için kısa yol:**
8	1. [Hızlı başlangıç](#hızlı-başlangıç): `docker compose up`, sonra örnek brief.
9	2. [Mimari özet](#mimari-özet) ve [Health check ve metrics](#health-check-ve-metrics).
10	3. [Bilinen sınırlamalar](#bilinen-sınırlamalar) ve [Geliştirme fırsatları](#geliştirme-fırsatları).
11	
12	Ayrıntılı belgeler:
13	- [docs/architecture.md](docs/architecture.md): mimari, veri modeli, durum makineleri, kayıp ve çift gönderim senaryoları.
14	- [DECISIONS.md](DECISIONS.md): D0–D32 kararları, alternatifleriyle.
15	- [docs/api.md](docs/api.md): API sözleşmesi, hata kodları, metrikler.
16	- [docs/requirements.md](docs/requirements.md): gereksinimler ve faz kayıtları, kanıtlarıyla.
17	
18	## Hızlı başlangıç
19	
20	**Ön koşullar:** Docker Engine 25+ ve Docker Compose v2.24+; GNU Make 3.81+ (yalnızca `make` komutları için). Host'ta Go ya da Node gerekmez: derleme ve testler container içinde koşar.
21	
22	```bash
23	docker compose up
24	```
25	
26	- `.env` dosyası gerekmez. `ANTHROPIC_API_KEY` tanımlı değilse sahte model (mock-llm) kullanılır.
27	- İlk açılışta imajlar derlenir ve 5.000 kullanıcılık deterministik seed yüklenir.
28	- Arayüz: <http://127.0.0.1:8088> (port `WEB_PORT` ile değişir; yalnızca 127.0.0.1'e açılır). Veritabanı ve diğer servisler host'a açılmaz.
29	
30	Arka planda başlatıp bütün servisler sağlıklı olana kadar beklemek için `make up`.
31	
32	**Örnek brief'le deneme:**
33	1. "Yeni kampanya"ya şu brief'i yazın, SMS ve e-postayı seçin:
34	   > Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.
35	2. **Kitleyi çıkar:** model brief'i kurala çevirir (şehir İstanbul, son 30 günde sepete ekleme var, satın alma yok). 291 kişi eşleşir; izin ve geçerli adres sonrası SMS 192, e-posta 215 kişi.
36	3. **İçeriği üret:** metin ekrana akarak gelir. Karakter sayaçları ve en uzun adla önizleme görünür; brief'te olmayan bir oran ya da bağlantı varsa uyarı çıkar.
37	4. **Onayla**, sonra **Gönder.** Dashboard kanal başına sayıları, iki hızı ve ilerlemeyi canlı gösterir; gönderim birkaç saniyede `Tamamlandı` olur.
38	5. **Kontrol:** `make send-check CAMPAIGN=<kampanya-id>` dashboard'daki "gönderildi"nin sağlayıcının kabulüne eşit olduğunu, çift mesaj olmadığını ve 1 sn'de 100 sınırının aşılmadığını gösterir.
39	
40	## Mimari özet
41	
42	```mermaid
43	flowchart LR
44	  B[Tarayıcı] -->|HTTP + SSE, 127.0.0.1| W[web: nginx + Vue]
45	  W -->|/api| A[api: Go]
46	  A -->|Messages API| L[Claude API ya da mock-llm]
47	  A --> P[(PostgreSQL)]
48	  K[worker: Go] --> P
49	  K -->|SMS / e-posta| M[mock-provider]
50	  M --> P
51	```
52	
53	| Servis | İşi |
54	|---|---|
55	| `web` | Vue 3 arayüzünü sunar; `/api`'yi aynı origin'den, canlı akışı tamponlamadan api'ye iletir. Host'a açık tek servis |
56	| `api` | Kampanya yaşam döngüsü: brief, LLM ile kitle ve içerik, doğrulama, sürümlü düzenleme, onay, gönder, zamanlanmış gönderim, canlı durum (SSE). Sağlayıcıyı çağırmaz |
57	| `worker` | Gönderimi yapar: dondurulan kitleden mesajları oluşturur, kiralar, hız sınırına göre slot ayırır, sağlayıcıya gönderir, sonucu sınıflar ve tekrar dener; zamanı gelen planları başlatır, biten kampanyaları kapatır |
58	| `postgres` | Tek durum kaynağı: kampanyalar, sürümler, mesaj kuyruğu, hız sınırı satırları, LLM kayıtları, seed |
59	| `mock-llm` | Anthropic Messages API'nin istek ve akış biçimini taklit eder; key yokken aynı Claude istemcisi buna bağlanır |
60	| `mock-provider` | SMS/e-posta sağlayıcısı taklidi: idempotency anahtarı, bilerek üretilen hatalar, kendi 100/sn sınırı, inceleme ucu |
61	| `migrate-seed` | Tek seferlik iş: migration'lar, roller ve seed |
62	
63	**Akış:**
64	1. **Brief'ten kural:** Brief, model tarafından bir segment kuralına (`segment.v1` JSON) çevrilir. Kural şemadan ve beyaz listeden geçer; derleyici onu parametreli SQL'e çevirir ve kanal başına ulaşılabilir kişi sayılır.
65	2. **İçerik:** Model SMS'i, e-posta konusunu ve gövdesini akışla yazar. Çıktı şemadan, karakter sınırlarından (kitledeki en uzun adla) ve brief'le doğruluk karşılaştırmasından geçer.
66	3. **Onay:** İçeriği ve kitleyi kilitler.
67	4. **Gönder:** Kitleyi kanal başına bir listeye dondurur ve hemen döner.
68	5. **Gönderim:** Worker mesajları oluşturur ve gönderir. Dashboard 500 ms'lik anlık görüntülerle güncellenir.
69	
70	**Ana kararlar:**
71	- **Kuyruk, broker yok (D0, D1):** Postgres merkezli. Kuyruk `messages` tablosu; worker'lar `FOR UPDATE SKIP LOCKED` ile kiralar; çöken worker'ın mesajları kira dolunca yeniden alınır.
72	- **Hız sınırı (D2):** Kanal başına veritabanında bir GCRA satırı, 90/sn (100'ün altında pay). Slotlar veritabanı saatinde verilir, her worker kendi saatine çevirir; birden çok worker birlikte sınırı aşmaz.
73	- **Çift gönderim yok (D3, D4):**
74	  - Mesaj başına deterministik idempotency anahtarı.
75	  - Sağlayıcı aynı anahtara ilk kabulünü tekrar eder; her sonuç yazımı kira token'ına bağlıdır.
76	  - Hatalar sınıflanır; en fazla 6 deneme ve 5 dk.
77	- **LLM çıktısı (D5, D6, D20, D23):**
78	  - Yalnızca veridir: şemadan ve doğrulayıcılardan geçmeyen çıktı onarıma ya da "yorumlanamadı"ya gider; SQL'e ya da şablona çalıştırılarak girmez.
79	  - Resmî Go SDK kullanılır. İçerik akışlı üretilir.
80	- **Tutarlılık (D7, D8, D13):**
81	  - Kampanya ve mesaj durumları yalnızca durum makinesiyle, koşullu (CAS) `UPDATE`'le değişir.
82	  - Kullanıcı eylemleri `If-Match` (sürüm) ve `Idempotency-Key` taşır.
83	  - Canlı durum SSE'dir.
84	- **Diğer:** Zamanlanmış gönderim (D28), dile göre içerik ve A/B (D30), akış denetiminin dayanıklılık önlemleri (D31).
85	
86	Bileşen sınırları, veri modeli, durum tabloları, hata noktaları ve 39 kayıp/çift gönderim senaryosu [docs/architecture.md](docs/architecture.md)'de.
87	
88	## Health check ve metrics
89	
90	Go servislerinde iki sağlık ucu var; web'de yalnızca `/healthz`, postgres'te `pg_isready`. compose bunları healthcheck olarak kullanır; `docker compose ps` her servisin durumunu gösterir.
91	
92	| Adres | Nerede | Ne döner |
93	|---|---|---|
94	| `GET /healthz` | web (host'tan: <http://127.0.0.1:8088/healthz>) | `200 ok`; nginx ayakta |
95	| `GET /healthz` | api, worker, mock-provider, mock-llm (iç ağ, port 8080) | `200 {"status":"ok","service":"<ad>"}`: süreç ayakta |
96	| `GET /readyz` | api, worker, mock-provider (iç ağ) | Veritabanına ulaşılıyorsa `200 {"status":"ok","service":"<ad>","checks":{"database":"ok"}}`, değilse `503`, `"status":"unavailable"` ve başarısız kontrol `"fail"`. mock-llm'in `/readyz`'si `/healthz` ile aynıdır |
97	| `GET /metrics` | api ve worker (iç ağ) | Prometheus metin biçimi: `scc_*` serileri ve Go çalışma zamanı serileri |
98	
99	İç uçlar host'a açık değildir: nginx `/readyz` ve `/metrics`'i api'ye iletmez, host'tan istenirse arayüz sayfası döner. Bakmak için:
100	
101	```bash
102	make smoke
103	```
104	
105	`make smoke` her servisin sağlıklı olduğunu, migrate-seed'in 0 ile bittiğini, postgres'in host portu olmadığını ve hiçbir sürecin root olmadığını kontrol eder.
106	
107	```bash
108	make metrics
109	```
110	
111	`make metrics` api ve worker'ın `scc_` satırlarını basar. Başlıca seriler:
112	- **Gönderim (worker):**
113	  - `scc_send_attempts_total{channel,outcome}`, `scc_provider_responses_total{channel,code}`, `scc_send_retries_total`, `scc_messages_finished_total{channel,status,reason}`;
114	  - kuyruk: `scc_queue_depth{channel}`, `scc_queue_oldest_seconds{channel}`, `scc_messages{channel,status}`;
115	  - kira ve slot: `scc_lease_reclaims_total`, `scc_send_slot_misses_total`.
116	- **LLM (api):** `scc_llm_calls_total{step,kind,outcome}`, `scc_llm_call_duration_seconds`, `scc_llm_first_event_seconds`, `scc_llm_tokens_total{step,direction}`, `scc_llm_validation_failures_total`, `scc_llm_runs_total`.
117	- **HTTP (api):** `scc_http_requests_total{route,code}`, `scc_http_request_duration_seconds`.
118	
119	Tam liste ve etiketler [docs/api.md](docs/api.md#metrics)'de. Olay sayaçları yalnızca veritabanı yazımı commit olduktan sonra artar; testler sayaçları veritabanıyla karşılaştırır (D25). Kampanya başına canlı durum ayrıca `GET /api/campaigns/{id}/stats` ve SSE akışı `GET /api/campaigns/{id}/events` ile alınır.
120	
121	## LLM: gerçek model ve sahte model
122	
123	- **Sağlayıcı seçimi:**
124	  - `ANTHROPIC_API_KEY` yoksa sahte model (mock-llm) kullanılır; arayüzdeki rozet etkin sağlayıcıyı gösterir.
125	  - `LLM_PROVIDER=auto` (varsayılan): key varsa Claude, yoksa mock. `mock`: her zaman mock. `claude`: key ister; key yoksa api açılmaz, mock'a sessiz geçiş yoktur.
126	- **Ayarlar:**
127	  - `LLM_MODEL` (varsayılan `claude-opus-5-5`), `LLM_EFFORT` (`low`).
128	  - `LLM_REFUSAL_FALLBACK` (varsayılan `off`): model reddederse adım `LLM_REFUSED` ile biter. `on` reddedilen isteği sunucu tarafında yedek modelle yanıtlatır. Beta bir alandır, gerçek API'yle denenmedi.
129	- **Key ile deneme:** Key'i `.env`'e yazın, `make up`, ardından `make smoke-live`. Örnek brief'in kitle ve içerik adımları gerçek Claude API'siyle koşar. Her çağrının modeli, sonucu, süresi ve token'ları yazılır; kimseye mesaj gönderilmez ve key çıktıda görünmez.
130	- **Üretim sınırı:** Aynı istemci kitle ve içerik üretimini ortalama dakikada 10, art arda en fazla 10 kez başlatabilir (`LLM_RATE_PER_MINUTE`, 0: sınır yok). Fazlası 429 alır ve arayüz kaç saniye beklemek gerektiğini söyler.
131	- **Model kayıtları:** Kampanya sayfasındaki "Model kayıtları" bölümü her model çağrısının deneme sayısını, sonucunu, süresini, token'larını, doğrulama hatalarını ve ham çıktısını (yalnızca metin olarak) gösterir.
132	- **Sahte modelin senaryoları:** Brief'in sonuna `[mock:<senaryo>]` eklenir (varsayılanı `MOCK_LLM_SCENARIO` belirler); senaryo o kampanyanın her üretiminde tekrarlanır. Tam liste [docs/api.md](docs/api.md)'de.
133	  - **Kitle:**
134	    - `[mock:invalid_json_once]`: onarım.
135	    - `[mock:rate_limited_once]`: `retry-after`'a uyan retry.
136	    - `[mock:sql_injection]`: şehir değerine SQL koyan çıktının reddi.
137	    - `[mock:uninterpretable]`: "yorumlanamadı" yanıtı.
138	  - **Doğruluk uyarıları (R12):**
139	    - `[mock:wrong_discount]`: brief'te olmayan bir oran (%50) yazar.
140	    - `[mock:invented_link]`: brief'te olmayan bir bağlantı koyar.
141	
142	    Uyarılar kaydı engellemez; onaydan önce tek tek kabul edilir. `%30`, `% 30`, `30%` ve `yüzde 30` aynı değer sayılır. Yazıyla yazılmış sayılar ("yüzde otuz") tanınmaz.
143	  - **İçerik akışı:**
144	    - `[mock:sms_too_long_once]`: sınırı aşan ilk taslak atılır ve onarılır.
145	    - `[mock:stream_error_once]`: akış ortasında hata, yeniden deneme.
146	    - `[mock:cut]`: akış kopar; denemeler bitince "Tekrar dene".
147	    - `[mock:slow_thinking]`: yaklaşık 100 sn sonra zaman aşımı.
148	- **Sahte modelin sınırları:** Bir model değildir; birkaç Türkçe kalıp tanır (şehir, "son N gün/hafta/ay", sepet, alışveriş yapan ya da yapmayan, dil, kanal). Yaş, cinsiyet gibi ifade edilemeyen ölçütleri uyarı olarak listeler; ölçüt bulamadığı brief'te kural uydurmaz.
149	
150	## Gönderim ve hız sınırı
151	
152	- **Onay:** Varsa her uyarı tek tek işaretlenir ve kısa bir gerekçe yazılır. Onay kitleyi, içeriği, kanalları ve SMS altbilgisini kilitler; sonraki bir düzenleme onayı kaldırır.
153	- **Gönder:** Kanal başına kişi sayılarıyla bir kez daha sorulur. İstek hemen döner (bütün seed'e gönder 20 ms civarında, R14a); mesajları worker ardından oluşturur, dashboard o anda "Mesajlar kuyruğa alınıyor…" der. Gönderim başlayınca kampanya düzenlenemez.
154	- **İzin:** Kitle sayılırken ve her mesaj gönderilmeden hemen önce kanal izni kontrol edilir; arada izni kalkan kişi `atlandı` olur.
155	- **Dashboard:** Her kanalda kuyrukta, işleniyor, tekrar denenecek, gönderildi, başarısız ve atlandı sayıları, ilerleme ve iki hız:
156	  - **İstek/sn:** Sağlayıcıya giden her istek, tekrar denemeler dahil. Hız sınırının saydığı budur: kanal başına saniyede 90 (`SEND_RATE_PER_SECOND`, 1–100).
157	  - **Gönderildi/sn:** Sağlayıcının kabul ettiği mesajlar. Sahte sağlayıcı bilerek hata ürettiği için (%5 5xx, %3 429, %1 kabulden sonra zaman aşımı) yaklaşık 82 görünür.
158	
159	  Bağlantı koparsa "yeniden bağlanıyor" der ve kendiliğinden döner. Sunucu veritabanını okuyamazsa son sayıları "güncellenemiyor" diye gösterir, "Canlı" demez.
160	
161	**Hız sınırını görmek:** Örnek brief yaklaşık 400 mesajla birkaç saniyede biter. Binlerce kişiyi seçen şu brief'i kullanın:
162	
163	> Türkçe konuşan ve son 6 ayda alışveriş yapan kullanıcılara SMS ve e-posta ile %10 indirim duyurusu gönder.
164	
165	Kitle 2.405 kişi: SMS 1.607 ve e-posta 1.788 mesaj. Gönderim yaklaşık 35 sn sürer. İlk 20 sn'de dashboard her kanalda saniyede yaklaşık 90 istek gösterir; kalan süre son tekrar denemelerin beklemesidir.
166	
167	**Gönderim bitince kontrol:**
168	
169	```bash
170	make send-check CAMPAIGN=<kampanya-id>
171	```
172	
173	Kampanya kimliği sayfanın adresindedir (`/kampanyalar/<kampanya-id>`). Komut kanal başına şunları yazar:
174	- **Kayıp ya da çift yok:** dashboard'daki "gönderildi" = sağlayıcının kabulü; hiçbir adres ve anahtar iki kez kabul edilmemiş.
175	- **Sağlayıcının kendi 429'u 0:** bilerek üretilen 429'lar ayrı sütunda gösterilir.
176	- **1 sn tepe değeri ≤ 100:** hem isteğin worker'dan çıktığı anda hem sağlayıcıya varışta.
177	
178	Bir kontrol tutmazsa komut 1 ile çıkar.
179	
180	**Sahte sağlayıcının ayarları:**
181	- `MOCK_PROVIDER_5XX_PERCENT`, `MOCK_PROVIDER_429_PERCENT`, `MOCK_PROVIDER_TIMEOUT_PERCENT`: hata oranları (5, 3, 1).
182	- `MOCK_PROVIDER_LATENCY_MS` (`50-500`): gecikme aralığı.
183	- `MOCK_PROVIDER_RATE_LIMIT` (100/sn): kendi sınırı.
184	- `MOCK_PROVIDER_SEED`: aynı tohumla aynı istek aynı hatayı alır.
185	- Çalışırken değiştirmek için `make provider-faults P5XX=40`; değersiz çağrı varsayılanlara döner.
186	
187	## Zamanlanmış gönderim
188	
189	Onaylanmış bir kampanya ileri bir tarih ve saate planlanabilir (D28):
190	- Saatler İstanbul saatiyle seçilir ve gösterilir. En erken bir dakika, en geç 30 gün sonrası seçilebilir.
191	- Planlarken o anki tahmini kitle görünür. Kitle gönderim başladığı anda yeniden belirlenir: "son 30 günde satın alma yok" kuralında arada alışveriş yapan kişiye hatırlatma gitmez.
192	- Planlanmış kampanya düzenlenemez; saat gelene kadar "Planı iptal et" ile iptal edilir.
193	- Plan veritabanında durur. Sistem kapalıyken saat geçerse worker açılınca gönderimi başlatır; dashboard planlanan saati, başlama saatini ve gecikmeyi gösterir.
194	- İki worker olsa da gönderim bir kez başlar; iptal ile başlama aynı ana denk gelirse yalnızca biri olur.
195	
196	**Nasıl denenir:**
197	1. Onaylı bir kampanyada "İleri bir zamana planla" ile 2–3 dakika sonrasını seçin. Liste ve sayfa "Planlandı" ve saati gösterir.
198	2. Saat gelince sayfa kendiliğinden gönderime geçer.
199	3. Gecikmeyi görmek için saat gelmeden `docker compose stop worker`, saat geçince `docker compose start worker`.
200	
201	## Kullanıcının diline göre içerik ve A/B
202	
203	**İngilizce metin (D30):**
204	- Brief kartında ya da yeni kampanya formunda "İngilizce konuşanlara İngilizce metin gönder" açılır. Seed'deki kullanıcıların yaklaşık %10'unun dili İngilizce; örnek brief'in kitlesinde 291 kişiden 29'u.
205	- Model iki metni tek seferde yazar; içerik adımında "Türkçe" ve "İngilizce" sekmeleri görünür. Her metin aynı sınırlardan ve doğruluk kontrollerinden ayrı geçer (tarih ve son gün kontrolleri yalnızca Türkçede).
206	- Dili İngilizce olan alıcıya İngilizce metin gider (ad yoksa "Valued customer"; abonelikten çıkma satırı da İngilizce). Diğer herkes Türkçesini alır. İngilizce açık ama İngilizce metin yoksa onay beklenir.
207	
208	**A/B varyantları:**
209	- "A/B testi: her dilde iki metin" açılırsa model her dilde aynı teklifi iki farklı biçimde yazar.
210	- Her dilin alıcıları kişiye göre sabit biçimde ikiye bölünür: aynı kişi SMS'te ve e-postada aynı metni alır.
211	- Dashboard'daki "Metin setleri" kartı her kolu ayrı sayar. Küçük kitlede kollar tam yarı yarıya olmayabilir; pay kartta görünür.
212	- Kazanan seçilmez (bkz. [Bilinen sınırlamalar](#bilinen-sınırlamalar)).
213	
214	**Nasıl denenir:** İngilizce seçeneğini (ve isterseniz A/B'yi) açın, kitleyi ve içeriği üretin, "Önizle"de dili İngilizce olan bir alıcı seçin. Gönderimden sonra:
215	
216	```bash
217	make psql
218	```
219	
220	Açılan psql'de `SELECT variant, count(*) FROM messages WHERE campaign_id = '<id>' GROUP BY 1;` her setin mesajlarını sayar.
221	
222	## Testler ve doğrulama
223	
224	| Komut | Ne yapar |
225	|---|---|
226	| `make test` | Backend (gerçek Postgres, `-race`) ve frontend (Vitest) testleri; internetsiz bir Docker ağında, API key'siz. Yaklaşık 2–3 dk |
227	| `make lint` | golangci-lint, ESLint, vue-tsc, actionlint |
228	| `make smoke` | Çalışan yığının sağlığı (yukarıda) |
229	| `make api-smoke` | Örnek ve demo brief'i çalışan yığında nginx üzerinden API'ye koşar: sayılar referans SQL'le, onay, gönder, `completed`, send-check; sonda bütün seed'e gönderin ≤ 500 ms olduğu |
230	| `make e2e` | Tarayıcı testi (Playwright): örnek brief'i yeni kampanya sayfasından `Tamamlandı`'ya götürür; gönderim sırasında api yeniden başlatılır, dashboard kendiliğinden döner; sonra send-check |
231	| `make chaos` | Çalışan yığını bilerek bozar, her adımı send-check'le bitirir (aşağıda) |
232	| `make scale-check` | 100.000 kullanıcıyla ayrı bir yığında sayım ve kuyruğa alma süresi |
233	| `make verify` | Sırayla lint, test, yığın sağlığı, api-smoke ve tarayıcı testi; ilk hatada durur |
234	
235	Test kapsamı:
236	- **Senaryolar:** architecture.md'deki 39 kayıp ve çift gönderim senaryosunun her birinin etiketli bir testi var. Worker'ı kill -9 gibi durduran ve bağlantıları kesen test altyapısı kullanılır (D26).
237	- **Uçtan uca:** örnek brief'in tam yığında uçtan uca testi var (R44).
238	- **Ortak vektörler:** Go ve Vitest aynı Türkçe metin vektörlerini kullanır.
239	
240	**`make chaos` adımları:**
241	- **rate:** hatalar kapalı, iki worker, aynı anda iki kampanya. Kanal başına hiçbir 1 sn'de 100'den fazla istek yok; ortalama ≥ 80/sn.
242	- **kill-worker:** gönderimin yaklaşık %30'unda worker `kill -9` ile durdurulur ve yeniden başlar; uçuştaki mesajlar kira dolunca yeniden alınır.
243	- **provider-down:** sağlayıcı 30 sn durur; mesajlar tekrar denenerek tamamlanır.
244	- **db-down:** Postgres 20 sn durur; o sırada API 503 döner, sonra kendiliğinden toparlanır.
245	- **all-fail:** sağlayıcı her isteği reddeder; her mesaj 6. denemede `failed`, kampanya `completed_with_failures`, sonsuz tekrar yok.
246	
247	**Son ölçümler** (2026-12-01; ayrıntı ve koşu numaraları [requirements.md §8](docs/requirements.md)'de):
248	- `make verify` 5/5 geçti; `make test` üç ardışık koşuda yeşil (30 Go paketi, 210 web testi).
249	- CI'da chaos: iki worker ve iki kampanyada kanal başına tepe 91/sn, ortalama 89,4/sn, sağlayıcının kendi 429'u 0. Kesinti ve çökme adımlarında kayıp ve çift 0.
250	- `make scale-check` (yerel arm64, 100.000 kullanıcı): bütün tabanın sayımı 0,96 sn (sınır 2 sn); 139.454 mesaj gönderden 0,36 sn sonra kuyruktaydı (sınır 30 sn).
251	
252	**CI:** Her push ve PR'da yedi iş koşar: `make lint`, `make test`, compose smoke (`.env`'siz up, smoke, api-smoke ve sahte modele karşı smoke-live), tarayıcı testi, `make chaos`, `make image-scan` ve `make secrets-scan`.
253	
254	## Ekran görüntüleri
255	
256	Sayfa düzeni (D29):
257	- Üstte adım çubuğu (Brief → Kitle → İçerik → Onay → Gönderim).
258	- Solda üzerinde çalışılan adım, sağda gidecek kişi sayıları ve onayı bekleten engeller.
259	- İçerik yazılırken yanında SMS balonu ve e-posta kartı olarak görünür.
260	- Gönderim başlayınca dashboard sayfanın başına geçer.
261	- Arayüz sistemin açık ya da koyu temasını izler.
262	
263	> **Ekran görüntüleri sahte modelle alınmıştır.** Kitle kuralı ve metinler mock-llm'in ürettiğidir; gerçek Claude'un çıktısı farklı olabilir.
264	
265	| Kitle | İçerik |
266	|---|---|
267	| ![Kitle: kural ve kanal başına erişim](docs/img/02-kitle.png) | ![İçerik: akarak gelen ve doğrulanan metin](docs/img/03-icerik.png) |
268	
269	| Onay | Gönderim |
270	|---|---|
271	| ![Onay](docs/img/04-onay.png) | ![Dashboard: tamamlanan gönderim](docs/img/05-gonderim.png) |
272	
273	Telefon genişliğinde: [kampanya sayfası](docs/img/06-telefon-kampanya.png), [kampanya listesi](docs/img/07-telefon-liste.png). Yeni kampanya sayfası: [docs/img/01-yeni-kampanya.png](docs/img/01-yeni-kampanya.png). Görüntüler `make screenshots` ile aynı tarayıcı akışından üretilir.
274	
275	## Bilinen sınırlamalar
276	
277	- **Gerçek Claude API'siyle hiç denenmedi.** Geliştirme ortamında API key yoktu. Bütün testler, ekran görüntüleri ve ölçümler sahte modelle (mock-llm) alındı.
278	  - **Doğrulananlar:**
279	    - Giden istekler Messages API'nin dokümante biçimine uyuyor: golden request testleri ve mock-llm'in taklit ettiği 400 kuralları.
280	    - Akış olay dizisi, akış ortasında hata, `max_tokens` ve `refusal` ele alınıyor.
281	    - Retry, onarım ve zaman aşımları her hata sınıfında çalışıyor.
282	    - Çıktı ne olursa olsun doğrulayıcılardan geçiyor.
283	  - **Doğrulanamayanlar:**
284	    - gerçek modelin bu prompt'larla ürettiği kuralların ve metinlerin kalitesi;
285	    - gecikme ve token sayıları;
286	    - refusal fallback'in beta alanının API'de kabul edilip edilmediği (bu yüzden varsayılan kapalı).
287	  - Key'i olan [yukarıdaki](#llm-gerçek-model-ve-sahte-model) `make smoke-live` ile dener.
288	- **A/B'de kazanan seçilmiyor.** Sahte sağlayıcı açılma ve tıklama verisi üretmiyor; kollar yalnızca gönderildi, başarısız ve atlandı olarak sayılır. Kitle kişiye göre md5 ile bölünür. Küçük kitlede kollar birkaç puan sapabilir; bu sapma dashboard'da görünür.
289	- **"Gönderildi", sağlayıcının kabulüdür, teslim değil (D12).** Teslim raporu (webhook) yok.
290	- **Giriş ve rol yetkisi yok (D10).** Uygulama yalnızca 127.0.0.1'e açılır; CSRF ve DNS rebinding'e karşı Origin, Host ve `Idempotency-Key` kontrolleri var. Hazırlayan ve onaylayan ayrımı (dört göz) yok.
291	- **Sağlayıcı sahte; test ortamında veritabanımızı paylaşır.** Sahte sağlayıcı anahtar deposunu ve istek kaydını aynı Postgres'te, ayrı şemada tutar. `make chaos`'un db-down adımında sağlayıcı da kayıt yazamaz; o adımda istek sayısı karşılaştırılmaz.
292	- **Doğruluk kontrollerinin dil sınırı.** Tarih ve "son gün" kontrolleri yalnızca Türkçe ifadeleri tanır. Oran, tutar, bağlantı ve kupon kontrolleri iki dilde de çalışır. Yazıyla yazılmış sayılar tanınmaz.
293	- **Zamanlanmış gönderimin dakikliği ölçülmedi.** Worker saniyede bir kontrol eder. Testler saati ileri alarak çalışır; gerçek başlama sapması (hedef ±5 sn) ayrıca ölçülmedi.
294	- **Uyku ve saat sıçraması.** Docker'ın sanal makinesi askıya alınıp uyandığında (ör. dizüstünün kapağı kapanınca) veritabanı saati ileri atlar. O anda süren bir gönderimde hız sınırı aşılabilir ve bazı mesajlar 5 dk sınırını geçip başarısız olabilir. Bir kez gözlendi; normal çalışmada olmayan bir durum olduğu için düzeltilmedi.
295	- **Uzun sağlayıcı kesintisi:** Yaklaşık 50 sn'yi aşan bir kesintide (retry ufku 50–75 sn) mesajlar `failed(exhausted)` olur ve kendiliğinden yeniden kuyruğa girmez. Tekrar gönderim özelliği yok (architecture.md §10, K7).
296	- **Gerçek sağlayıcının idempotency'si:** Çift gönderimi önleyen son halka, sağlayıcının aynı anahtara ilk kabulünü tekrar etmesidir; sahte sağlayıcı bunu yapar. Bunu desteklemeyen gerçek bir sağlayıcıda zaman aşımından sonraki retry çift gönderebilir (D3, D4; K8).
297	- **Ortam varsayımları:**
298	  - İzin kontrolü ile gönderim arasında kısa bir yarış var (slot beklemesi kadar; normalde 1 sn'nin altında).
299	  - Postgres'te `fsync` ve `synchronous_commit` açık varsayılır.
300	  - Operatör tarafındaki çift teslim kontrol dışıdır.
301	  - Aynı kişinin farklı adresleri ayrı alıcı sayılır (K9).
302	- **İmaj taraması yalnızca zafiyetlere bakar.** Git geçmişi ve dosyalar gitleaks ile gizli bilgi için taranır; imajların içi gizli bilgi için taranmaz.
303	- **Çekirdek paketlerin test kapsamı:** segment %80, content %91, dispatch %80, llm %90; `jsonx` %69 (hedef %70).
304	
305	## Geliştirme fırsatları
306	
307	**Sektörde olup kapsam dışı bırakılanlar:**
308	- **Kendine test gönderimi:** Onaydan önce metnin pazarlamacının kendi telefonuna ve adresine gönderilmesi. Bugün yalnızca ekranda önizleme var.
309	- **Kişi başına sıklık sınırı:** Aynı kişiye belirli bir sürede en fazla N mesaj. Bugün iki ayrı kampanya aynı kişiye arka arkaya gidebilir.
310	- **Sessiz saatler:** Gece saatlerinde gönderimin ertelenmesi. Bugün gönderim, ya da planlanan an, saate bakmaz.
311	- **İYS ve SMS'teki ret talimatı:**
312	  - Türkiye'de ticari ileti için İleti Yönetim Sistemi'ne (İYS) kayıtlı izin ve SMS'te ücretsiz ret yolu gerekir.
313	  - Bugün izin seed'deki bir alandır; İYS sorgusu yok.
314	  - SMS'teki ret metni yalnızca isteğe bağlı sabit altbilgiyle (`SMS_FOOTER`) eklenebilir. E-postada abonelikten çıkma bağlantısı var; sayfa bir demo.
315	- **Türkçe karakterlerin SMS uzunluğuna etkisi:**
316	  - ş, ğ, ı gibi harfler içeren bir SMS gerçek operatörde UCS-2'ye düşer: parça başına 70 karakter (birleşik mesajda 67).
317	  - Bugün sınır 160 kod noktasıdır ve parça sayısı arayüzde yalnızca bilgi olarak gösterilir.
318	  - Maliyet hesabı, GSM-7'ye uygun yazım önerisi ya da parça sınırı yok.
319	
320	**Yapılmayan bonuslar ve sonraki adımlar:**
321	- Gönderim sürerken kampanya iptali.
322	- Teslim raporu simülasyonu (webhook ile delivered/undelivered).
323	- LLM değerlendirme seti (golden brief'lerle doğruluk oranı).
324	- Rol bazlı yetki.
325	- A/B için açılma ve tıklama verisiyle kazanan seçimi.
326	- Gerçek bir sağlayıcı adaptörü.
327	- Akış denetiminin dördüncü grubundan kalanlar (D31): İngilizce binlik ayırıcı, içerik sorunlarının sayısına sınır ve benzerleri.
328	- **Ölçek:** Bugünkü tasarım tek Postgres ile kanal başına 100/sn hedefini karşılıyor. Milyonlarca kişi için kuyruğun bölümlenmesi ve hız sınırının dağıtık bir sayaca taşınması [architecture.md §9](docs/architecture.md)'da tartışılıyor.
329	
330	## Ortam değişkenleri
331	
332	Hepsi isteğe bağlıdır; boş değer compose'taki varsayılana düşer. Tam liste ve açıklamalar `.env.example`'da; kod bu listeyle birebir eşleşir (test).
333	
334	| Değişken | Varsayılan | İş |
335	|---|---|---|
336	| `ANTHROPIC_API_KEY` | boş | Claude API key; boşsa sahte model |
337	| `LLM_PROVIDER` | `auto` | `auto`, `mock` ya da `claude` |
338	| `LLM_MODEL`, `LLM_EFFORT` | `claude-opus-5-5`, `low` | Model ve effort |
339	| `LLM_REFUSAL_FALLBACK` | `off` | Reddedilen isteği yedek modele verme (beta) |
340	| `LLM_RATE_PER_MINUTE` | `10` | İstemci başına dakikada LLM üretimi (0: sınırsız) |
341	| `MOCK_LLM_SCENARIO`, `MOCK_LLM_CHUNK_DELAY_MS` | `ok`, `80` | Sahte modelin varsayılan senaryosu ve akış hızı |
342	| `SEND_RATE_PER_SECOND` | `90` | Kanal başına saniyede en fazla gönderim (1–100) |
343	| `SMS_FOOTER` | boş | SMS'e eklenen sabit satır; 160'a sayılır |
344	| `PUBLIC_BASE_URL` | `http://127.0.0.1:8088` | Mesajlardaki bağlantıların adresi |
345	| `UNSUBSCRIBE_HMAC_KEY` | demo değeri | Abonelikten çıkma token'ının anahtarı |
346	| `MOCK_PROVIDER_*` | 5, 3, 1, `50-500`, 100, sabit tohum | Sahte sağlayıcının hataları, gecikmesi, sınırı ve tohumu |
347	| `WEB_PORT` | `8088` | Arayüzün host portu (yalnızca 127.0.0.1) |
348	| `MIGRATOR_DB_PASSWORD`, `APP_DB_PASSWORD`, `MOCK_DB_PASSWORD` | demo değerleri | Veritabanı rolleri (yalnızca iç ağ) |
349	| `SEED_USERS` | `5000` | Seed kullanıcı sayısı; değişince `make reset` |
350	| `LOG_LEVEL` | `info` | Log seviyesi |
351	
352	## Komutlar
353	
354	`make help` bütün hedefleri listeler.
355	
356	| Komut | İş |
357	|---|---|
358	| `make up` / `make down` | Yığını başlatır (sağlıklı olana kadar bekler) / durdurur |
359	| `make ps` | Servislerin durumu |
360	| `make reset` | Yığını durdurur ve veritabanını siler |
361	| `make logs SERVICE=api` | Logları izler |
362	| `make psql` | Yönetici rolüyle psql |
363	| `make metrics` | api ve worker'ın `scc_` metrikleri |
364	| `make send-check CAMPAIGN=<id>` | Biten gönderimi sağlayıcının kayıtlarıyla karşılaştırır |
365	| `make provider-faults P5XX=40` | Sahte sağlayıcının hata oranlarını değiştirir |
366	| `make smoke-live` | Key varsa örnek brief'in kitle ve içerik adımlarını gerçek API'yle koşar |
367	| `make screenshots` | README ekran görüntülerini üretir |
368	| `make image-scan` | İmajları Trivy ile zafiyetlere karşı tarar |
369	| `make secrets-scan` | gitleaks: git geçmişi ve commit'lenebilecek dosyalar |
370	
371	Test ve doğrulama komutları [yukarıda](#testler-ve-doğrulama).
372	
373	## Repo düzeni
374	
375	```
376	backend/   Go modülü: api, worker, migrate-seed (cmd/scc), mock-llm, mock-provider; internal/ paketleri
377	web/       Vue 3 + TypeScript arayüzü, nginx yapılandırması, e2e/ (Playwright)
378	scripts/   smoke, api-smoke, e2e, send-check, chaos, scale-check, verify, temiz klon kontrolü
379	docs/      mimari, API, gereksinimler, ekran görüntüleri
380	.claude/   Claude Code izin kuralları, hook'lar, skill'ler ve subagent'lar
381	ai-sessions/  Claude oturumlarının temizlenmiş dışa aktarımları
382	```
383	
384	**Bağımlılık yönü** (backend/internal, test dışı kod; döngü yok):
385	
386	```
387	api, worker  →  campaign  →  dispatch, llm  →  content, segment  →  jsonx, textx
388	api → live, idem, llmprovider;  dispatch, worker → provider → httpx;  her yerden → apperr, logx, metrics, ids
389	```
390	
391	Giriş noktaları (`cmd/scc`: api, worker, migrate-seed) yalnızca `config` üzerinden ortamı okur ve paketleri birbirine bağlar. Paketlerin sorumlulukları [CLAUDE.md](CLAUDE.md#dizin-haritası)'de.
392	
393	## Claude ile geliştirme
394	
395	Proje baştan sona Claude Code ile, fazlara bölünerek geliştirildi. Her fazın hedefini ve her kararı geliştirici verdi; faz kayıtları [requirements.md §8](docs/requirements.md)'de.
396	- **CLAUDE.md:** Projeye özgü kurallar, değişmez kurallar ve değişiklik tarifleri.
397	- **`.claude/`:**
398	  - **İzin kuralları:** `.env` okunamaz.
399	  - **Hook'lar:** `bash-guard` gizli bilgiyi basan komutları engeller; `commit-gate` commit'ten önce mesajı, taramayı, lint'i ve testi denetler.
400	  - **Skill'ler:** `verify`, `phase-close`, `ai-session-export`.
401	  - **Subagent'lar:** `code-reviewer`, `requirements-auditor`.
402	- **Oturum kayıtları:** [ai-sessions/](ai-sessions/README.md). Dışa aktarımlar commit'ten önce temizlenir; `make scrub-check` 0 bulgu ister.
403	
404	## Geliştirme
405	
406	Klonladıktan sonra bir kez:
407	
408	```bash
409	make hooks
410	```
411	
412	Bu komut git pre-commit hook'unu kurar: her commit'te staged dosyalar ve `ai-sessions/` gitleaks ile taranır (Docker'da). `make go-tidy` ve `make web-lock` bağımlılık kilit dosyalarını container içinde üretir.
413	
````

### Araç çağrısı: Grep

```
{
 "pattern": "^## D32|^### D32|D32",
 "path": "~/Desktop/case_study_claude/DECISIONS.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
3:[Omitted long matching line]
46:| D32 | Tekrar eden bulgulara kalıcı önlemler | `time.Sleep` ve karar paketlerinde `time.Now` lint hatası (gerekçeli istisna); panik loglama, Retry-After, doküman atıfları ve kanıt için policy testleri; ErrorBanner'da 409 ve tek anahtar yardımcısı; her Vitest testinde doğrulama | Kabul |
1146:## D32 — Tekrar eden bulgulara kalıcı önlemler
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 1146
}
```

#### Araç sonucu

```
1146	## D32 — Tekrar eden bulgulara kalıcı önlemler
1147	
1148	**Bağlam:** Faz 6'da (2026-12-01) case boyunca code-reviewer ve requirements-auditor raporları tarandı: Faz 3–5 kayıtları, DECISIONS revizyonları ve oturum kaydındaki yaklaşık 270 bulgu satırı. Bazı bulgu türleri birden fazla kez çıktı. Kod incelemesi listesinin 7. maddesi (zayıflatılmış ya da eksik test) varken bile zamanlama testleri, zayıf doğrulamalar ve eksik testler 20'den fazla kez geldi; düzyazı kural tekrarı önlemedi. Kullanıcı, mekanik önlemleri olan üç grubu seçti.
1149	
1150	**Karar:**
1151	
1152	| Tür (kaç kez) | Önlem | Nerede |
1153	|---|---|---|
1154	| Sabit beklemeli testler: `time.Sleep`, gevşek ya da sıkı sınır (8+) | `time.Sleep` lint hatasıdır; sabit sürenin kendisi gerekiyorsa gerekçe zorunlu: `//nolint:forbidigo // <neden>`. Var olan 29 kullanım gerekçelendirildi (çoğu koşul beklemesinin aralığı) | `.golangci.yml` forbidigo ve nolintlint (`require-explanation`, `require-specific`) |
1155	| Karar için Go saati (`time.Now`) (5) | `campaign`, `live`, `idem`, `segment` ve `content`'te `time.Now`, `time.Since` ve `time.Until` lint hatasıdır; kararlar `clock.app_now()` ile verilir (D9). İstisna gerekçeli `nolint` ister (`campaign.Backoff`: yeniden deneme temposu). `dispatch` kural dışındadır: Go tarafı tempo ve DB saatinden eşleme bilinçli (D2) | `.golangci.yml` |
1156	| Serbest metin panik değeri loglarda (4) | Panik değeri yalnızca `logx.PanicValue` ile loglanır (türü ya da çalışma zamanı hatasının kendi mesajı). api'nin istek kapısı da buna geçti (Faz 5 kapanışının açık düşük bulgusu) | `TestPanicsAreLoggedByType` |
1157	| İki ayrı Retry-After okuyucusu (5) | Retry-After ve Retry-After-Ms yalnızca `httpx.RetryAfter` ile okunur; LLM istemcisinin kendi okuyucusu kaldırıldı | `TestRetryAfterIsReadInOnePlace`, `httpx` testleri |
1158	| 409'da işe yaramayan "Tekrar dene" (7) | `ErrorBanner` `VERSION_CONFLICT`'te "Tekrar dene" göstermez; ebeveyn dinliyorsa "Güncel hâlini yükle"yi kendisi gösterir. Kampanyayı değiştiren sayfalardaki her "Tekrar dene"li banner `@reload` da dinler | `guards.spec.ts` |
1159	| Idempotency-Key'in yanlış yeniden kullanımı ya da yenilenmesi (6) | Anahtarlar yalnızca `src/api/keys.ts`'te yapılır: eylem başına anahtar, eylem dizesi aynı isteği tanımlar (kampanya, sürüm, son değişiklik, gövde). Yeni kampanya formu da buna geçti: aynı içerik aynı anahtar | ESLint `no-restricted-imports`, `guards.spec.ts` |
1160	| Hiçbir şeyi doğrulamayan test (8+) | Her Vitest testi en az bir doğrulama yapar (`expect.hasAssertions`) | `src/__tests__/setup.ts` |
1161	| Koddan sapan doküman ve tanımsız atıf (15+) | Dokümanlarda ve Go yorumlarında anılan her D, R, S ve Y kimliği tanımlı; her API rotası ve mock senaryosu `docs/api.md`'de | `TestEveryReferenceIsDefined`, `TestRoutesAndScenariosAreDocumented` |
1162	| Kanıtsız "tamam" (6+) | requirements.md §8'de "tamam" olan her satır bir kanıt anar (test, spec, komut, CI koşusu ya da "elle"); dokümanlarda anılan her Go testi gerçekten vardır. İlk koşu kanıtsız iki satır buldu (R19, R43), düzeltildi | `TestStatusEvidenceExists` |
1163	
1164	- **Alternatif (seçilmedi):** Yalnızca code-reviewer listesine madde eklemek. Ucuz, ama geçmiş düzyazı maddenin tekrarı önlemediğini gösterdi.
1165	- **Seçilmeyenler (ileride):**
1166	  - Her `go` ifadesinin recover'lı bir sarmalayıcıdan geçmesi ve `scc_app` rolüne `statement_timeout` (dayanıklılık altyapısı).
1167	  - Kaydedilmemiş düzenlemede bütün mutasyon düğmelerinin kilidi.
1168	  - Bayat istek yanıtı için ortak bir yardımcı.
1169	  - Türkçe uzunluk kenarları: HTML `maxlength`, regex `\s`.
1170	  - "Testsiz değişiklik" commit kuralı.
1171	- **Bedel:**
1172	  - Meşru sabit beklemeler ve Go saati kullanımları her seferinde gerekçe ister.
1173	  - Doküman testleri anlamsal kaymayı (yanlış bir cümleyi) yakalamaz, yalnızca adları ve atıfları denetler.
1174	  - Kanıt testi kanıtın iddiayı gerçekten sınadığını bilemez.
1175	- **Durum:** Kabul (2026-12-01).
1176	- **İlgili:** R33, R36e, R40, R43, R45, R47, R49, D9, D13, D17, D31.
1177	
1178	---
1179	
1180	## Review soruları (requirements.md Ek B)
1181	
1182	1. **Neden Claude'a salt-okunur bir replikada SQL yazdırmadık?** (D5)
1183	   - Salt-okunur SQL bile her sütunu okuyabilir; kişisel veriye erişim açılır.
1184	   - İzin filtresi sorgudan çıkarılabilir; pahalı sorgular servis dışı bırakmaya yol açabilir.
1185	   - Üretilen SQL'in anlamı doğrulanamaz ve kullanıcıya insan-okunur gösterilemez.
1186	   - DSL ise beyaz liste, kanonikleştirme, açıklanabilirlik ve zorunlu izin filtresi sağlar.
1187	2. **Gönderim "exactly-once" mı?** (D3) Ağ üzerinden kesin "bir kez" garanti edilemez.
1188	   - Teslim at-least-once'tır; idempotent alıcıyla birlikte etkin olarak bir kez olur.
1189	   - Belirsiz sonuçlar anahtar tekrarıyla çözülür; tekrarlar DB kısıtları ve korunan yazımlarla emilir.
1190	3. **Hız sınırlayıcı worker'lar arasında nasıl paylaşılıyor; retry'lar dahil mi?** (D2) Kanal başına tek bir Postgres satırı tüm worker'ların slotlarını dağıtır. Retry'lar da slot alır. Slot zamanları ortak DB saatinden gelir; her worker bunları kendi saatine eşleyerek bekler (D2'nin 2026-12-01 revizyonu).
1191	4. **1 milyon alıcıda ne olur?** (D1, D2, architecture.md §9)
1192	   - Kitle partilerle oluşturulur.
1193	   - 100/sn'de kanal başına yaklaşık 2,8 saat sürer.
1194	   - Sayılar indeksli toplu sorgudan, büyüdükçe sayaç tablolarından gelir.
1195	   - Hızlanmak için limitleyici anahtarı (sağlayıcı hesabı, kanal) olur ve rota sayısı artırılır.
1196	5. **Key olmadan prompt'ların çalıştığını nereden biliyorsunuz?** (D6) Prompt kalitesini bilmiyoruz; bunu açıkça sınırlama olarak yazıyoruz.
1197	   - Bildiklerimiz:
1198	     - istek biçiminin geçerli olduğu (mock gerçek API'nin 400'lerini döndürür);
1199	     - yanıtın doğru ayrıştırıldığı (wire uyumlu mock, SDK'nın kendi ayrıştırıcısı);
1200	     - geçersiz çıktının yakalandığı (doğrulama katmanı).
1201	   - Kalite için: key ile tek komutluk smoke test (R28f) ve golden brief değerlendirme seti (R59, bonus).
1202	6. **İYS / "RET" ret metni 160 karakter sınırına nasıl sığar?** (D15, Y25)
1203	   - Yapılandırılabilir SMS altbilgisi 160 sayımına dahildir.
1204	   - Prompt'a verilen karakter bütçesi altbilgi kadar düşer.
1205	   - Yasal süreç kapsam dışı.
1206	7. **Claude ile insan ayrıştığında ne olur?** (D8, D13, R13g)
1207	   - Son karar insanındır. İnsanın her düzenlemesi yeni bir sürüm olur ve aynı doğrulayıcılardan geçer.
1208	   - Yumuşak uyarılar gerekçeyle kabul edilebilir.
1209	   - Sert kurallar (160/80, izin, şema) hiçbir koşulda geçilemez.
1210	8. **Gerçek sağlayıcı idempotency desteklemiyorsa tekillik nasıl korunur?** (D3, D4)
1211	   - Retry'dan önce istemci referansıyla durum sorgulanır.
1212	   - Bu da yoksa belirsiz sonuçlarda retry yapılmaz (at-most-once): mesaj `failed(outcome_unknown)` olur ve mutabakata bırakılır.
1213	   - Bu, bir mesajı kaybetme riskini iki kez göndermeye tercih etmektir; izin ve itibar açısından doğru taraf budur.
1214	
1215	---
1216	
1217	## Bağımsız tasarım incelemesi (2026-11-29)
1218	
1219	- **Nasıl yapıldı:** Bu sohbeti görmeyen bir ajan yalnızca `docs/requirements.md`, `DECISIONS.md` ve `docs/architecture.md`'yi okudu. Görevi, tasarımın karşılamadığı gereksinimleri ve en zayıf noktasını bulmaktı.
1220	- **İzolasyon kontrolü:** Ajanın kayıtlarında yalnızca bu üç dosyaya `Read` var; başka dosya, kabuk komutu ya da web erişimi yok.
1221	- **Sonuç:** 15 bulgunun hepsi geçerli bulundu ve düzeltildi. En ciddisi (B1), bir önceki revizyonda (K4) eklenen bir hataydı. Ajanın "uygulamaya bırakılabilir" dediği noktalar (R1, R3c, R19, R22, R23, R46–R51, bonuslar) kod fazına kaldı.
1222	
1223	| ID | Bulgu | Ciddiyet | Düzeltme | Nerede |
1224	|---|---|---|---|---|
1225	| B1 | Bağlantı reddi ve DNS hatası deneme sayılmıyordu, her retry ise kiralama sayacını artırıyordu. Sağlayıcı 30 sn kapalıyken backoff 2 sn'de kalıyor, mesajlar yaklaşık 20 sn'de `failed` oluyordu (R35d, R17f). Temiz bırakmalar da sayaca ekleniyordu (S38). | Yüksek (en zayıf nokta) | `attempts` her sınıflandırılmış sonuçta artar. Kiralama sayacının yerini `crash_count` aldı: yalnızca kirası dolan mesaj yeniden kiralanınca artar, sınır 5. | D1, D4, D8; mimari §4–§6, §10 (S26, S38, K4, K7); R17f |
1226	| B2 | Zaman kararları SQL'deydi; Go'daki sahte saat Postgres'in saatini ilerletemezdi. Kira, backoff ve kesinti testleri gerçek zamanda koşar, R43e–f risk altında kalırdı. | Orta-yüksek | Tek zaman kaynağı `app_now()` (`now()` + test ofseti); testler zamanı ileri sarar | D9; D1–D4; mimari §4, §10 (S34) |
1227	| B3 | Yorumlanamayan brief için çıktı yoktu. Boş olmama kuralı ve onarım döngüsü modeli koşul uydurmaya itiyordu; mock "yorumlayamadım" diyemiyordu (R2d, R29e). | Orta-yüksek | `segment.v1`'e `status` ve `reason`; `uninterpretable` nihai sonuçtur, onarılmaz | D5, D6; mimari §3 |
1228	| B4 | Slotlar ayırtıldıktan sonra mesaj başına DB işi yapılıyordu; havuz boyutu tanımsızdı. "En fazla 96" sınırı sıfır gecikme dalgalanması varsayıyordu (R15a, R15c). | Orta | İzin ve render slottan önce ve toplu; slot ile HTTP arasında DB işi yok. Hız 90/sn; sınırın formülü ve varsayımı açık. Havuz boyutu ve slot kaçırma metriği | D2, D15; mimari §2, §3, §6, §10 (S25) |
1229	| B5 | Onay; kanal setini, brief'i ve güncel kitleye karşı render'ı kilitlemiyordu. S5'te ABA vardı: B düzenleyip yeniden onaylarsa A'nın eski "Gönder"i geçiyordu. S6 isteğe bağlı sürüm CAS'ına dayanıyordu (R4c, R4f, Y6). | Orta | Her değişiklik `campaigns.version`'ı artırır; onay ve gönder bu sürümle CAS yapar; kanal seti onaya yazılır | D8, D13; mimari §3, §4, §10 (S5, S6) |
1230	| B6 | Süresi dolan rezervasyonun geç kabulü mock'ta korunmuyordu. Takılan ilk istek, retry anahtarı yeniden ayırttıktan sonra kabul yazabilir ve iki kabul oluşurdu (S30, R16c). | Orta | Kabul yazımı rezervasyon token'ıyla korunur; geç kabul atılır ve 409 döner | D3; mimari §2, §4, §10 (S30, K2) |
1231	| B7 | Abonelikten çıkma token'ı rastgeleydi. Yeniden oluşturulan satır farklı bayt üretiyor, mock 422 dönüyor ve bu bizim hatamız alıcının reddiyle (`failed(rejected)`) karışıyordu (S39). | Düşük-orta | Token = HMAC(gizli anahtar, mesaj kimliği); aynı anahtara farklı içerik `failed(payload_mismatch)` olur ve metrikle izlenir | D3, D4, D12, D15; mimari §4, §10 (S21, S39) |
1232	| B8 | Y4'teki render geri dönüş adımı (önce değişkenin geri dönüş metni) §6'da yoktu. Kitlenin en uzun değerleriyle render kontrolü onay koşullarında yazmıyordu. | Orta | Geri dönüş sırası §6'da; render kontrolü onay koşulunda | D8; mimari §3, §6 |
1233	| B9 | Gönderimde kitle oluşturma 0 satır üretirse istek reddedilmiyor, kampanya mesajsız `completed` oluyordu (R4e). | Düşük | Transaction geri alınır ve 409 döner | D13; mimari §3 |
1234	| B10 | Segment değerlerini düzenleme akışı (uç, `If-Match`) yoktu; brief sürümlenmiyor ve onaya bağlı değildi (R5b, R5c). | Düşük | `PUT /api/campaigns/{id}/segment` (`If-Match`); brief değişikliği kampanya sürümünü artırır | D8, D13; mimari §3 |
1235	| B11 | `Idempotency-Key` D10'da tüm veri değiştiren isteklerde, D13'te yalnızca üç istekte zorunluydu. Belirsiz sonucun son durumu D4, S28 ve K2'de üç farklı biçimde yazılmıştı. | Düşük | Tek tanım (D10 ve D13); tek belirsiz sonuç kuralı (D4) | D4, D10, D12, D13; mimari §10 (S28, K2) |
1236	| B12 | §5 mesaj diyagramında temiz bırakma (SIGTERM, S37) ve zehirli mesaj geçişleri yoktu (R34a). | Düşük | Geçişler diyagrama ve D8'e eklendi | D8; mimari §5 |
1237	| B13 | S13, S14, S16, S18, S23 ve S31'de çift gönderimi yalnızca sağlayıcının idempotency'si önlüyordu. Bu sağlayıcı bizim yazdığımız ve sistemle aynı Postgres'i paylaşan mock; satırlar bunu söylemiyordu (K8). | Düşük | Satırlara "yalnızca idempotent sağlayıcıyla" notu; aynı durumdaki S39 da işaretlendi | D3; mimari §10 |
1238	| B14 | Adım başına toplam LLM çağrısı için üst sınır yoktu; en kötü durumda 9 çağrı yapılabiliyordu (R26b). | Düşük | Adım başına en fazla 5 çağrı; retry ve onarım aynı bütçeden | D6, D15; mimari §3, §6 |
1239	| B15 | CTA bağlantısı için alan yoktu; R12b'deki URL uyarısına ve SMS bütçesine etkisi tanımsızdı (Y16). | Düşük | `campaigns.cta_url`: isteğe bağlı, yalnızca `https`, yalnızca e-postada; R12b uyarısı üretmez | D15; mimari §4 |
1240	
1241	**Düzeltme sırasında netleşenler:**
1242	
1243	- **Çökme sayacı:** İlk düşünülen "gönderim başladı" işareti yerine kira dolumu sayılır. İşaret ya slot ile HTTP arasına DB işi sokuyor ya da render sırasında çöken mesajı kaçırıyordu (gerekçe D1).
1244	- **Zaman kaynağı:** `app_now()`, `clock_timestamp()` yerine `now()` üzerine kurulur. `VOLATILE` bir fonksiyon indeks koşulunda kullanılamaz (D9).
1245	- **Hız payı:** 90/sn'de "en fazla 91" yalnızca gecikme dalgalanması yokken geçerlidir; 100 ms dalgalanmada sınır tam 100'dür (D2).
1246	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "limit": 50
}
```

#### Araç sonucu

```
1	# Teknik Kararlar
2	
3	**Belge durumu:** Kabul edildi (Faz 2, 2026-11-28). D0–D15'in hepsi kabul edildi. D2'de veritabanı satırı bilinçli olarak tutuldu; review notu D2'de. 2026-11-29: D1–D4 revize edildi (kayıp ve çift gönderim senaryoları: architecture.md §10). Aynı gün bağımsız tasarım incelemesinin bulgularıyla D1–D6, D8–D10, D12, D13 ve D15 revize edildi (bölüm: [Bağımsız tasarım incelemesi](#bağımsız-tasarım-incelemesi-2026-11-29)). Mimari genişletmenin ardından D16 (çalışma zamanı sınırları) eklendi ve D13 revize edildi. Faz 3'te D17 (iskelet) ve D18 (gizli bilgi korumaları ve CI) eklendi; D16 uygulamadaki ölçümlerle düzeltildi. Faz 4'te D19 (API sözleşmesi), D20 (LLM istemcisi ve çalıştırma döngüsü), D21 (mock-llm ve api-smoke), D22 (içerik ve doğruluk kontrolleri), D23 (akışlı içerik üretimi) ve D24 (gönderim hattı, iki kontrol, asenkron genişletme) eklendi; D0–D8, D10 ve D13–D16 revize edildi (D21, D22 ve D24 aynı gün M4'te). Faz 5'te D25 (gözlem), D26 (dayanıklılık testleri), D27 (tarayıcı testi), D28 (zamanlanmış gönderim), D29 (arayüz düzeni ve görsel sistem), D30 (metin setleri: kullanıcının diline göre içerik) ve D31 (akış denetimi) eklendi; D2, D5, D7, D8, D9, D11, D13, D18, D19, D20 ve D24 revize edildi (D25, D26 ve D29 aynı gün). Faz 6'da (2026-12-01) D32 (tekrar eden bulgulara kalıcı önlemler) eklendi; belge koda karşı denetlendi, bayat ifadeler düzeltildi.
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
33	| D19 | API sözleşmesi ve istek kapısı | ETag/If-Match, hata kodu kayıt defteri, alan bazlı hatalar, aynı origin, 405; LLM üretimine istemci başına hız sınırı | Kabul |
34	| D20 | LLM istemcisi ve çalıştırma döngüsü | SDK v2 beta, ortamdan okumayan istemci; retry ≤ 2, onarım ≤ 2, ≤ 5 çağrı; refusal fallback varsayılan kapalı (Faz 5); kira + CAS | Kabul |
35	| D21 | mock-llm ve api-smoke | Wire uyumlu mock, gerçek API'nin 400'leri, Türkçe beyin, `[mock:<senaryo>]` yönergesi | Kabul |
36	| D22 | İçerik ve doğruluk kontrolleri | Kitlenin en kötü durumunda sınırlar, tek geçişli render, normalleştirilmiş olgularla R12 uyarıları | Kabul |
37	| D23 | Akışlı içerik üretimi | POST + SSE olay kataloğu, artımlı alan ayrıştırıcı, bayt sayan zamanlayıcılar | Kabul |
38	| D24 | Gönderim hattı ve iki kontrol | Deneme kaydı, dashboard'da istek/sn ve gönderildi/sn, demo brief, send-check; gönderde dondurulan kitle ve worker'da genişletme (R14a) | Kabul |
39	| D25 | Gözlem: metrics ve loglar | api ve worker'da iç ağdan `/metrics`; olay sayaçları korunan yazımdan sonra, kuyruk gauge'ları DB'den; LLM serileri api'de; `make metrics` | Kabul |
40	| D26 | Dayanıklılık testleri | `make test`'te kesilebilir TCP proxy ve kill -9 benzeri worker çökmesi; S1–S39'un her biri etiketli bir testle | Kabul |
41	| D27 | Tarayıcıda uçtan uca test | Playwright, web konteynerinin ağında; örnek brief'ten `Tamamlandı`'ya tek senaryo, gönderim sırasında api yeniden başlatma; CI işi ve verify'ın 5. adımı | Kabul |
42	| D28 | Zamanlanmış gönderim | Yeni durum `scheduled` ve `send_at`; worker her saniye zamanı geleni Gönder gibi başlatır (o anın kitlesi), iptal ve iki worker arasında tek kazanan; İstanbul saati | Kabul |
43	| D29 | Arayüz düzeni ve görsel sistem | Adım çubuğu, iki sütun (iş ve özet), kitle hunisi, yazarken önizleme; gönderim başlayınca dashboard üstte, kurulum katlanır; renk belirteçleri, açık ve koyu tema; liste sunucuda duruma göre süzülür | Kabul |
44	| D30 | Metin setleri: kullanıcının diline göre içerik ve A/B varyantları | Kampanya Türkçenin yanında İngilizce de yazılabilir; model iki seti tek çağrıda yazar, her set ayrı doğrulanır; dili İngilizce olan alıcıya İngilizce set, geri dönüş metinleri ve sistem satırları gider | Kabul |
45	| D31 | Akış denetimi: takılma, veri kaybı ve canlı durum | Worker döngüleri panikte ölmez; başarısız kampanya ve plan geri çekilir; dispatcher'da DB süre sınırı; bayat kural kimseyi seçmez; arayüz kaydedilmemiş düzenlemeyi ve yanlış kampanyayı korur; canlı durum veritabanına ulaşamayınca bunu söyler; kapanış kitle üretimini de keser; tekrar edilen yanıt işaretlenir | Kabul |
46	| D32 | Tekrar eden bulgulara kalıcı önlemler | `time.Sleep` ve karar paketlerinde `time.Now` lint hatası (gerekçeli istisna); panik loglama, Retry-After, doküman atıfları ve kanıt için policy testleri; ErrorBanner'da 409 ve tek anahtar yardımcısı; her Vitest testinde doğrulama | Kabul |
47	
48	---
49	
50	## D0 — Mimari seçeneği
```

## Ajan · 2026-12-01 19:17:52

Now verify D32 artifacts.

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
13	    - nolintlint
14	  settings:
15	    errcheck:
16	      # Writes to stdout/stderr or a hash cannot usefully fail here.
17	      exclude-functions:
18	        - fmt.Fprint
19	        - fmt.Fprintf
20	        - fmt.Fprintln
21	    forbidigo:
22	      forbid:
23	        - pattern: ^os\.(Getenv|LookupEnv|Environ)$
24	          msg: read environment variables only through internal/config (R49d)
25	        # The standard case rules are not Turkish (ToUpper("i") is "I",
26	        # EqualFold("İ", "i") is false); matching needs the explicit rules in
27	        # internal/textx (CLAUDE.md invariants, R31).
28	        - pattern: ^(strings|bytes)\.(ToLower|ToUpper|ToTitle|Title|EqualFold)$
29	          msg: Turkish text needs explicit case rules; use internal/textx (FoldKey, LowerASCII)
30	        # SQL text comes only from constant fragments; values are $n parameters
31	        # (D5, R36c). Enforced in the packages that build SQL.
32	        - pattern: ^fmt\.(Sprint|Sprintf|Sprintln)$
33	          msg: build SQL only from constant fragments and $n parameters
34	        # D32: a fixed sleep made tests slow or flaky again and again; wait
35	        # for a condition with a deadline, or say why the time itself matters.
36	        - pattern: ^time\.Sleep$
37	          msg: "wait for a condition with a deadline, or justify the fixed time: //nolint:forbidigo // <reason> (D32)"
38	        # D9, D32: campaign decisions are taken on the database clock
39	        # (clock.app_now()). Enforced in the packages that decide; dispatch
40	        # keeps its Go-side pace on purpose (D2) and is not listed.
41	        - pattern: ^time\.(Now|Since|Until)$
42	          msg: "decide on the database clock (clock.app_now(), D9); a Go-side pace or timer is a D9 exception: //nolint:forbidigo // D9: <reason>"
43	    nolintlint:
44	      # Every exception names its reason (D32).
45	      require-explanation: true
46	      require-specific: true
47	  exclusions:
48	    rules:
49	      - path: internal/config/
50	        linters:
51	          - forbidigo
52	      - path: internal/textx/
53	        text: use internal/textx
54	        linters:
55	          - forbidigo
56	      - path-except: internal/(segment|campaign|dispatch|idem|live|mockprovider)/
57	        text: build SQL only
58	        linters:
59	          - forbidigo
60	      - path-except: internal/(campaign|live|idem|segment|content)/
61	        text: database clock
62	        linters:
63	          - forbidigo
64	      - path: _test\.go
65	        text: database clock
66	        linters:
67	          - forbidigo
68	      - path: _test\.go
69	        linters:
70	          - errcheck
71	          - noctx
72	
73	formatters:
74	  enable:
75	    - gofmt
76	    - goimports
77	  settings:
78	    goimports:
79	      local-prefixes:
80	        - scc
81	
```

### Araç çağrısı: Glob

```
{
 "pattern": "**/.golangci.yml",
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
 "pattern": "^func Test",
 "path": "~/Desktop/case_study_claude/backend/internal/policy/guards_test.go",
 "output_mode": "content"
}
```

#### Araç sonucu

```
56:func TestPanicsAreLoggedByType(t *testing.T) {
73:func TestRetryAfterIsReadInOnePlace(t *testing.T) {
114:func TestEveryReferenceIsDefined(t *testing.T) {
146:func TestStatusEvidenceExists(t *testing.T) {
207:func TestRoutesAndScenariosAreDocumented(t *testing.T) {
```

### Araç çağrısı: Glob

```
{
 "pattern": "web/src/{__tests__/guards.spec.ts,__tests__/setup.ts,api/keys.ts}",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
web/src/api/keys.ts
web/src/__tests__/setup.ts
web/src/__tests__/guards.spec.ts
```

### Araç çağrısı: Grep

```
{
 "pattern": "no-restricted-imports|setupFiles|hasAssertions",
 "path": "~/Desktop/case_study_claude/web",
 "output_mode": "content",
 "glob": "!node_modules/**",
 "-A": 6
}
```

#### Araç sonucu

```
web/eslint.config.js:28:      'no-restricted-imports': [
web/eslint.config.js-29-        'error',
web/eslint.config.js-30-        {
web/eslint.config.js-31-          paths: ['../api/client', './client', '../../api/client'].map((name) => ({
web/eslint.config.js-32-            name,
web/eslint.config.js-33-            importNames: ['newIdempotencyKey'],
web/eslint.config.js-34-            message: 'Make Idempotency-Keys with src/api/keys.ts (createActionKeys, freshKey).',
--
web/eslint.config.js:42:    rules: { 'no-restricted-imports': 'off' },
web/eslint.config.js-43-  },
web/eslint.config.js-44-)
--
web/src/__tests__/setup.ts:6:  expect.hasAssertions()
web/src/__tests__/setup.ts-7-})
--
web/src/api/keys.ts:6:// only place keys are made (ESLint: no-restricted-imports).
web/src/api/keys.ts-7-import { newIdempotencyKey } from './client'
web/src/api/keys.ts-8-
web/src/api/keys.ts-9-export interface ActionKeys {
web/src/api/keys.ts-10-  /** The key of this action: the same until done() is called. */
web/src/api/keys.ts-11-  key(action: string): string
web/src/api/keys.ts-12-  /** The action succeeded: its next run is a new request. */
--
web/vite.config.ts:9:    setupFiles: ['src/__tests__/setup.ts'],
web/vite.config.ts-10-  },
web/vite.config.ts-11-})
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/eslint.config.js"
}
```

#### Araç sonucu

```
1	import { defineConfigWithVueTs, vueTsConfigs } from '@vue/eslint-config-typescript'
2	import pluginVue from 'eslint-plugin-vue'
3	
4	export default defineConfigWithVueTs(
5	  { ignores: ['dist/**', 'coverage/**', 'node_modules/**'] },
6	  pluginVue.configs['flat/recommended'],
7	  vueTsConfigs.recommended,
8	  {
9	    rules: {
10	      // LLM output and recipient data are always rendered as text (R30b).
11	      'vue/no-v-html': 'error',
12	      'vue/multi-word-component-names': ['error', { ignores: ['App'] }],
13	      // The standard case rules are not Turkish: "İ".toLowerCase() is "i" plus
14	      // a combining dot (two code points). Casing and matching live in the
15	      // backend (internal/textx); the UI never changes case (CLAUDE.md).
16	      // String.prototype.trim strips a different white-space set than Go's
17	      // strings.TrimSpace; trimSpace (src/text/count) matches the backend.
18	      'no-restricted-properties': [
19	        'error',
20	        { property: 'toLowerCase', message: 'Not Turkish-safe; see CLAUDE.md (Büyük/küçük harf).' },
21	        { property: 'toUpperCase', message: 'Not Turkish-safe; see CLAUDE.md (Büyük/küçük harf).' },
22	        { property: 'trim', message: 'Use trimSpace from src/text/count: the same white-space set as the backend.' },
23	        { property: 'trimStart', message: 'Use trimSpace from src/text/count: the same white-space set as the backend.' },
24	        { property: 'trimEnd', message: 'Use trimSpace from src/text/count: the same white-space set as the backend.' },
25	      ],
26	      // D32: Idempotency-Keys are made only in src/api/keys.ts (one key per
27	      // user action, kept until it succeeds).
28	      'no-restricted-imports': [
29	        'error',
30	        {
31	          paths: ['../api/client', './client', '../../api/client'].map((name) => ({
32	            name,
33	            importNames: ['newIdempotencyKey'],
34	            message: 'Make Idempotency-Keys with src/api/keys.ts (createActionKeys, freshKey).',
35	          })),
36	        },
37	      ],
38	    },
39	  },
40	  {
41	    files: ['src/api/keys.ts', 'src/__tests__/**'],
42	    rules: { 'no-restricted-imports': 'off' },
43	  },
44	)
45	
```

### Araç çağrısı: Grep

```
{
 "pattern": "^\\s*(it|test|describe)\\(",
 "path": "~/Desktop/case_study_claude/web/src/__tests__/guards.spec.ts",
 "output_mode": "content"
}
```

#### Araç sonucu

```
12:describe('a version conflict', () => {
13:  it('is never offered as a retry, and is offered as a reload where one is heard', () => {
19:  it('offers nothing that would do nothing', () => {
25:  it('leaves other errors as they were', () => {
38:describe('every retrying banner', () => {
39:  it('listens for reload too', () => {
51:describe('an action key', () => {
52:  it('stays the same until the action is done, then a new one is made', () => {
```

### Araç çağrısı: Grep

```
{
 "pattern": "newIdempotencyKey|from '@/",
 "path": "~/Desktop/case_study_claude/web/src",
 "output_mode": "content",
 "head_limit": 20
}
```

#### Araç sonucu

```
web/src/api/client.ts:46:export function newIdempotencyKey(): string {
web/src/api/client.ts:60:    headers['Idempotency-Key'] = opts.idempotencyKey ?? newIdempotencyKey()
web/src/api/keys.ts:7:import { newIdempotencyKey } from './client'
web/src/api/keys.ts:22:        k = newIdempotencyKey()
web/src/api/keys.ts:35:  return newIdempotencyKey()
```

### Araç çağrısı: Grep

```
{
 "pattern": "time\\.Sleep\\(",
 "path": "~/Desktop/case_study_claude/backend",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/api/scenarios_test.go:131:		time.Sleep(50 * time.Millisecond) //nolint:forbidigo // poll interval of a condition wait with a deadline
backend/internal/dispatch/hardening_test.go:29:	time.Sleep(time.Second) //nolint:forbidigo // counts reservations over a fixed 1 s window
backend/internal/dispatch/hardening_test.go:59:		time.Sleep(200 * time.Millisecond) //nolint:forbidigo // poll interval of a condition wait with a deadline
backend/internal/dispatch/hardening_test.go:95:	for deadline := time.Now().Add(within); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) { //nolint:forbidigo // poll interval of a condition wait with a deadline
backend/internal/dispatch/pacing_test.go:44:		time.Sleep(s.hold) //nolint:forbidigo // a slot reservation reply held back on purpose
backend/internal/dispatch/pacing_test.go:93:		time.Sleep(50 * time.Millisecond) //nolint:forbidigo // poll interval of a condition wait with a deadline
backend/internal/e2e/e2e_test.go:226:		time.Sleep(100 * time.Millisecond) //nolint:forbidigo // poll interval of a condition wait with a deadline
backend/internal/httpx/httpx_test.go:107:		time.Sleep(300 * time.Millisecond) //nolint:forbidigo // a slow handler for the shutdown drain
backend/internal/llm/watchdog_test.go:19:		time.Sleep(19 * time.Second) //nolint:forbidigo // fake clock: the sleep is the simulated time
backend/internal/llm/watchdog_test.go:24:		time.Sleep(60 * time.Second) //nolint:forbidigo // fake clock: the sleep is the simulated time; silent thinking: no idle limit yet
backend/internal/llm/watchdog_test.go:31:		time.Sleep(14 * time.Second) //nolint:forbidigo // fake clock: the sleep is the simulated time
backend/internal/llm/watchdog_test.go:33:		time.Sleep(14 * time.Second) //nolint:forbidigo // fake clock: the sleep is the simulated time
backend/internal/llm/watchdog_test.go:38:		time.Sleep(2 * time.Second) //nolint:forbidigo // fake clock: the sleep is the simulated time; 16 s of silence
backend/internal/llm/watchdog_test.go:51:		time.Sleep(21 * time.Second) //nolint:forbidigo // fake clock: the sleep is the simulated time
backend/internal/llm/watchdog_test.go:66:		time.Sleep(time.Minute) //nolint:forbidigo // fake clock: the sleep is the simulated time
backend/internal/mockprovider/mockprovider.go:276:		time.Sleep(s.latency(key, attempt)) //nolint:forbidigo // simulated provider latency
backend/internal/mockprovider/provider_test.go:224:		time.Sleep(5 * time.Millisecond) //nolint:forbidigo // poll interval of a condition wait with a deadline
backend/internal/mockprovider/provider_test.go:284:	time.Sleep(1100 * time.Millisecond) //nolint:forbidigo // the provider's own 1 s rate window must pass
backend/internal/mockprovider/provider_test.go:419:	time.Sleep(100 * time.Millisecond) //nolint:forbidigo // let the provider enter its latency before the connection is taken
backend/internal/mockprovider/provider_test.go:424:	time.Sleep(700 * time.Millisecond) //nolint:forbidigo // hold the only connection for a fixed time
backend/internal/skeleton/skeleton_test.go:129:		time.Sleep(200 * time.Millisecond) //nolint:forbidigo // poll interval of a condition wait with a deadline
backend/internal/testkit/proxy.go:93:		time.Sleep(20 * time.Millisecond) //nolint:forbidigo // retry interval while the port is still held
backend/internal/testkit/send.go:165:		time.Sleep(10 * time.Millisecond) //nolint:forbidigo // poll interval of a condition wait with a deadline
backend/internal/worker/crash_test.go:57:		time.Sleep(10 * time.Millisecond) //nolint:forbidigo // poll interval of a condition wait with a deadline
backend/internal/worker/crash_test.go:233:	time.Sleep(time.Second) //nolint:forbidigo // the provider stays down for a fixed time
backend/internal/worker/crash_test.go:260:	time.Sleep(1500 * time.Millisecond) //nolint:forbidigo // the database stays cut for a fixed time
backend/internal/worker/crash_test.go:352:	time.Sleep(500 * time.Millisecond) //nolint:forbidigo // checks nothing is retried within a fixed time
backend/internal/worker/worker_test.go:59:		time.Sleep(50 * time.Millisecond) //nolint:forbidigo // poll interval of a condition wait with a deadline
backend/internal/worker/worker_test.go:73:		time.Sleep(10 * time.Millisecond) //nolint:forbidigo // poll interval of a condition wait with a deadline
```

### Araç çağrısı: Grep

```
{
 "pattern": "nolint:forbidigo // D9",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/campaign/backoff.go:32:	return &Backoff{wait: map[string]backoffEntry{}, now: time.Now} //nolint:forbidigo // D9: a retry pace, not a campaign decision (D31)
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/policy/guards_test.go"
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
8		"sort"
9		"strings"
10		"testing"
11	
12		"scc/internal/mockllm"
13	)
14	
15	// D32: guards for the kinds of findings that came back more than once in the
16	// code reviews and requirement audits of this case. Each test checks one of
17	// them mechanically.
18	
19	// goFiles calls f with the repo-relative path and contents of every Go file
20	// under backend/ (tests included when withTests).
21	func goFiles(t *testing.T, withTests bool, f func(rel, src string)) {
22		t.Helper()
23		root := repoRoot(t)
24		err := filepath.WalkDir(filepath.Join(root, "backend"), func(path string, d fs.DirEntry, err error) error {
25			if err != nil {
26				return err
27			}
28			if d.IsDir() || !strings.HasSuffix(path, ".go") || (!withTests && strings.HasSuffix(path, "_test.go")) {
29				return nil
30			}
31			raw, err := os.ReadFile(path)
32			if err != nil {
33				return err
34			}
35			rel, _ := filepath.Rel(root, path)
36			f(filepath.ToSlash(rel), string(raw))
37			return nil
38		})
39		if err != nil {
40			t.Fatal(err)
41		}
42	}
43	
44	func readDoc(t *testing.T, rel string) string {
45		t.Helper()
46		raw, err := os.ReadFile(filepath.Join(repoRoot(t), rel))
47		if err != nil {
48			t.Fatal(err)
49		}
50		return string(raw)
51	}
52	
53	// D31, D32, R36e: a recovered panic value is free text that may hold
54	// personal data; it is logged only through logx.PanicValue (its type, or a
55	// runtime error's own message).
56	func TestPanicsAreLoggedByType(t *testing.T) {
57		logged := 0
58		goFiles(t, false, func(rel, src string) {
59			for _, part := range strings.Split(src, `"panic",`)[1:] {
60				logged++
61				if !strings.HasPrefix(strings.TrimLeft(part, " \t\n"), "logx.PanicValue(") {
62					t.Errorf("%s logs a panic value without logx.PanicValue", rel)
63				}
64			}
65		})
66		if logged == 0 {
67			t.Fatal("no panic log found; the pattern no longer matches the code")
68		}
69	}
70	
71	// D32, R17b, Y11: Retry-After (and Retry-After-Ms) has one reader,
72	// httpx.RetryAfter; two readers drifted apart before (bounds, -ms, dates).
73	func TestRetryAfterIsReadInOnePlace(t *testing.T) {
74		read := regexp.MustCompile(`\.Get\("Retry-After`)
75		found := 0
76		goFiles(t, false, func(rel, src string) {
77			if !read.MatchString(src) {
78				return
79			}
80			if strings.HasPrefix(rel, "backend/internal/httpx/") {
81				found++
82				return
83			}
84			t.Errorf("%s reads Retry-After itself; use httpx.RetryAfter", rel)
85		})
86		if found == 0 {
87			t.Fatal("httpx no longer reads Retry-After; the pattern no longer matches the code")
88		}
89	}
90	
91	// refPattern finds decision (D), requirement (R), scenario (S) and
92	// interpretation (Y) ids, e.g. D24, R15a, S38, Y4.
93	var refPattern = regexp.MustCompile(`\b([DRSY])(\d{1,2})[a-z]?\b`)
94	
95	// definedRefs reads the ids the documents define: decision headings, the
96	// requirement and interpretation rows, the scenario rows.
97	func definedRefs(t *testing.T) map[string]bool {
98		t.Helper()
99		defined := map[string]bool{}
100		add := func(doc string, re *regexp.Regexp) {
101			for _, m := range re.FindAllStringSubmatch(readDoc(t, doc), -1) {
102				defined[m[1]] = true
103			}
104		}
105		add("DECISIONS.md", regexp.MustCompile(`(?m)^## (D\d+) `))
106		add("docs/requirements.md", regexp.MustCompile(`(?m)^\| (R\d+|Y\d+) \|`))
107		add("docs/architecture.md", regexp.MustCompile(`(?m)^\| (S\d+) \|`))
108		return defined
109	}
110	
111	// D32: every D, R, S or Y id named in the documents or in a Go comment is
112	// defined. A reference to a decision that does not exist (the "D26" of a
113	// proxy written before D26 existed) and a removed scenario are caught here.
114	func TestEveryReferenceIsDefined(t *testing.T) {
115		defined := definedRefs(t)
116		for _, want := range []string{"D0", "D31", "R1", "R61", "Y1", "S1", "S39"} {
117			if !defined[want] {
118				t.Fatalf("%s is not defined; the document patterns no longer match", want)
119			}
120		}
121		check := func(where, text string) {
122			seen := map[string]bool{}
123			for _, m := range refPattern.FindAllStringSubmatch(text, -1) {
124				id := m[1] + m[2]
125				if !defined[id] && !seen[id] {
126					seen[id] = true
127					t.Errorf("%s names %s, which no document defines", where, id)
128				}
129			}
130		}
131		for _, doc := range []string{"README.md", "CLAUDE.md", "DECISIONS.md", "docs/architecture.md", "docs/api.md", "docs/requirements.md"} {
132			check(doc, readDoc(t, doc))
133		}
134		comment := regexp.MustCompile(`(?m)//.*$`)
135		goFiles(t, true, func(rel, src string) {
136			check(rel, strings.Join(comment.FindAllString(src, -1), "\n"))
137		})
138	}
139	
140	// testName finds a Go test function name in a document.
141	var testName = regexp.MustCompile(`\bTest[A-Z]\w+`)
142	
143	// D32: a status of "tamam" in the phase records (requirements.md §8) cites
144	// its evidence, and every Go test the documents cite exists. Claims without
145	// evidence and renamed tests came back in several audits.
146	func TestStatusEvidenceExists(t *testing.T) {
147		funcs := map[string]bool{}
148		decl := regexp.MustCompile(`(?m)^func (Test\w+)\(`)
149		goFiles(t, true, func(_, src string) {
150			for _, m := range decl.FindAllStringSubmatch(src, -1) {
151				funcs[m[1]] = true
152			}
153		})
154		for _, doc := range []string{"README.md", "CLAUDE.md", "DECISIONS.md", "docs/architecture.md", "docs/api.md", "docs/requirements.md"} {
155			missing := map[string]bool{}
156			for _, name := range testName.FindAllString(readDoc(t, doc), -1) {
157				if !funcs[name] {
158					missing[name] = true
159				}
160			}
161			names := make([]string, 0, len(missing))
162			for n := range missing {
163				names = append(names, n)
164			}
165			sort.Strings(names)
166			for _, n := range names {
167				t.Errorf("%s cites %s, which is not a Go test", doc, n)
168			}
169		}
170	
171		req := readDoc(t, "docs/requirements.md")
172		start := strings.Index(req, "\n## 8.")
173		end := strings.Index(req, "\n## Ek A")
174		if start < 0 || end < start {
175			t.Fatal("requirements.md §8 not found")
176		}
177		// Evidence: a Go test, a web spec, a command run, a CI run or a script;
178		// a check by hand says so ("elle").
179		evidence := regexp.MustCompile(`\bTest[A-Z]\w+|\.spec\b|\.e2e\.ts|\bmake [a-z-]+|\bCI\b|\bchaos\b|\bapi-smoke\b|\be2e\b|` +
180			`\bscale-check\b|\bsmoke-live\b|\b\d{11}\b|\.sh\b|\belle\b|\bVitest\b`)
181		row := regexp.MustCompile(`^\| \*{0,2}(R\d+)[^|]*\|([^|]*)\|(.*)\|\s*$`)
182		rows := 0
183		for _, line := range strings.Split(req[start:end], "\n") {
184			m := row.FindStringSubmatch(line)
185			if m == nil {
186				continue
187			}
188			status := strings.TrimSpace(m[2])
189			if i := strings.LastIndex(status, "→"); i >= 0 {
190				status = strings.TrimSpace(status[i+len("→"):])
191			}
192			if status != "tamam" {
193				continue
194			}
195			rows++
196			if !evidence.MatchString(m[3]) {
197				t.Errorf("§8: %s is tamam without evidence: %s", m[1], strings.TrimSpace(m[3]))
198			}
199		}
200		if rows == 0 {
201			t.Fatal("no tamam row found in §8; the pattern no longer matches the document")
202		}
203	}
204	
205	// D32: every API route is documented in docs/api.md, and every mock-llm
206	// scenario is listed there.
207	func TestRoutesAndScenariosAreDocumented(t *testing.T) {
208		api := readDoc(t, "docs/api.md")
209		src := readDoc(t, "backend/internal/api/api.go")
210		route := regexp.MustCompile(`\{http\.Method(\w+), "(/api/[^"]*)"`)
211		routes := route.FindAllStringSubmatch(src, -1)
212		if len(routes) < 10 {
213			t.Fatalf("%d routes found in api.go; the pattern no longer matches the code", len(routes))
214		}
215		method := map[string]string{"Get": "GET", "Post": "POST", "Put": "PUT", "Patch": "PATCH", "Delete": "DELETE"}
216		for _, m := range routes {
217			head := "`" + method[m[1]] + " " + m[2]
218			if !strings.Contains(api, head+"`") && !strings.Contains(api, head+"?") {
219				t.Errorf("docs/api.md does not document %s %s", method[m[1]], m[2])
220			}
221		}
222		for _, s := range mockllm.Scenarios {
223			if !strings.Contains(api, "`"+s+"`") {
224				t.Errorf("docs/api.md does not list the mock scenario %s", s)
225			}
226		}
227	}
228	
```

### Araç çağrısı: Glob

```
{
 "pattern": "ai-sessions/*",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
ai-sessions/.DS_Store
ai-sessions/2026-11-28-faz-1-6-teslim.md
ai-sessions/README.md
```

### Araç çağrısı: Glob

```
{
 "pattern": "ai-sessions/subagents/*",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
ai-sessions/subagents/2026-11-29-09-code-reviewer-ae37badb.md
ai-sessions/subagents/2026-12-01-39-explore-a955ac61.md
ai-sessions/subagents/2026-12-01-42-code-reviewer-addf54c9.md
ai-sessions/subagents/2026-12-01-51-general-purpose-ab7c5af5.md
ai-sessions/subagents/2026-12-01-34-code-reviewer-af8fa01f.md
ai-sessions/subagents/2026-11-30-29-plan-a28f1d24.md
ai-sessions/subagents/2026-12-01-55-general-purpose-a12f9a53.md
ai-sessions/subagents/2026-11-28-05-plan-a696157b.md
ai-sessions/subagents/2026-11-28-02-plan-a8d37544.md
ai-sessions/subagents/2026-11-28-01-plan-aa891068.md
ai-sessions/subagents/2026-11-30-23-general-purpose-aa6482ff.md
ai-sessions/subagents/2026-12-01-36-code-reviewer-a316207a.md
ai-sessions/subagents/2026-11-30-15-plan-a388137d.md
ai-sessions/subagents/2026-12-01-54-general-purpose-a7ecefc2.md
ai-sessions/subagents/2026-12-01-40-explore-acf20a66.md
ai-sessions/subagents/2026-12-01-31-web-fetch-a826bf7c.md
ai-sessions/subagents/2026-12-01-48-requirements-auditor-aa28ffb8.md
ai-sessions/subagents/2026-11-30-18-explore-a6c73f67.md
ai-sessions/subagents/2026-12-01-38-code-reviewer-a025a88c.md
ai-sessions/subagents/2026-11-30-25-code-reviewer-ab57f8b5.md
ai-sessions/subagents/2026-12-01-37-code-reviewer-a5fbe9b5.md
ai-sessions/subagents/2026-11-30-16-code-reviewer-ae432878.md
ai-sessions/subagents/2026-11-30-30-code-reviewer-a8bef1fe.md
ai-sessions/subagents/2026-12-01-32-code-reviewer-aa0f773d.md
ai-sessions/subagents/2026-12-01-47-code-reviewer-a2cd5e61.md
ai-sessions/subagents/2026-11-30-20-plan-add16ede.md
ai-sessions/subagents/2026-12-01-43-general-purpose-a5e88160.md
ai-sessions/subagents/2026-12-01-46-general-purpose-a5aa4e5c.md
ai-sessions/subagents/2026-11-30-27-explore-ae32eb37.md
ai-sessions/subagents/2026-11-30-24-requirements-auditor-a3700747.md
ai-sessions/subagents/2026-11-30-17-explore-ae9396a1.md
ai-sessions/subagents/2026-11-30-22-code-reviewer-aa66f746.md
ai-sessions/subagents/2026-11-30-19-explore-a54d0c06.md
ai-sessions/subagents/2026-12-01-41-code-reviewer-ad650f1a.md
ai-sessions/subagents/2026-12-01-33-code-reviewer-aa39c7cc.md
ai-sessions/subagents/2026-12-01-35-code-reviewer-aef6d52a.md
ai-sessions/subagents/2026-11-30-28-explore-a1dea343.md
ai-sessions/subagents/2026-11-30-21-code-reviewer-aa0c4043.md
ai-sessions/subagents/2026-11-29-13-plan-aceafc09.md
ai-sessions/subagents/2026-12-01-45-general-purpose-ae7229eb.md
ai-sessions/subagents/2026-11-28-04-plan-afe5a294.md
ai-sessions/subagents/2026-12-01-44-general-purpose-ad418668.md
ai-sessions/subagents/2026-12-01-49-code-reviewer-aa9e7f12.md
ai-sessions/subagents/2026-11-29-10-requirements-auditor-ab719f8a.md
ai-sessions/subagents/2026-11-30-14-code-reviewer-a16fdd73.md
ai-sessions/subagents/2026-11-30-26-explore-a7221589.md
ai-sessions/subagents/2026-12-01-52-requirements-auditor-a68bb202.md
ai-sessions/subagents/2026-11-28-03-plan-a1f9f876.md
ai-sessions/subagents/2026-12-01-50-general-purpose-ada9c23f.md
ai-sessions/subagents/2026-12-01-53-general-purpose-ac63e316.md
ai-sessions/subagents/2026-11-28-06-plan-af269653.md
ai-sessions/subagents/2026-11-29-08-requirements-auditor-ad0e6aa8.md
ai-sessions/subagents/2026-11-29-12-explore-a22919e8.md
ai-sessions/subagents/2026-11-29-07-claude-code-guide-af788933.md
ai-sessions/subagents/2026-11-29-11-explore-a19c9755.md
```

### Araç çağrısı: Glob

```
{
 "pattern": "ai-sessions/attachments/**",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
ai-sessions/attachments/oturum-094.png
ai-sessions/attachments/oturum-080.jpg
ai-sessions/attachments/oturum-057.jpg
ai-sessions/attachments/oturum-043.jpg
ai-sessions/attachments/oturum-042.jpg
ai-sessions/attachments/oturum-056.jpg
ai-sessions/attachments/oturum-081.jpg
ai-sessions/attachments/oturum-095.png
ai-sessions/attachments/oturum-108.png
ai-sessions/attachments/oturum-097.png
ai-sessions/attachments/oturum-083.png
ai-sessions/attachments/oturum-068.jpg
ai-sessions/attachments/oturum-040.jpg
ai-sessions/attachments/oturum-054.jpg
ai-sessions/attachments/oturum-055.jpg
ai-sessions/attachments/oturum-041.jpg
ai-sessions/attachments/oturum-082.jpg
ai-sessions/attachments/oturum-096.png
ai-sessions/attachments/oturum-069.png
ai-sessions/attachments/oturum-109.jpg
ai-sessions/attachments/oturum-092.png
ai-sessions/attachments/oturum-086.png
ai-sessions/attachments/oturum-045.jpg
ai-sessions/attachments/oturum-051.jpg
ai-sessions/attachments/oturum-079.jpg
ai-sessions/attachments/oturum-078.jpg
ai-sessions/attachments/oturum-050.jpg
ai-sessions/attachments/oturum-044.jpg
ai-sessions/attachments/oturum-087.png
ai-sessions/attachments/oturum-093.png
ai-sessions/attachments/oturum-091.png
ai-sessions/attachments/oturum-085.jpg
ai-sessions/attachments/oturum-052.jpg
ai-sessions/attachments/oturum-046.jpg
ai-sessions/attachments/oturum-047.jpg
ai-sessions/attachments/oturum-053.jpg
ai-sessions/attachments/oturum-090.png
ai-sessions/attachments/oturum-084.png
ai-sessions/attachments/oturum-008.jpg
ai-sessions/attachments/oturum-034.jpg
ai-sessions/attachments/oturum-020.jpg
ai-sessions/attachments/oturum-021.jpg
ai-sessions/attachments/oturum-035.jpg
ai-sessions/attachments/oturum-009.jpg
ai-sessions/attachments/oturum-023.jpg
ai-sessions/attachments/oturum-037.jpg
ai-sessions/attachments/oturum-036.jpg
ai-sessions/attachments/oturum-022.jpg
ai-sessions/attachments/oturum-032.png
ai-sessions/attachments/oturum-026.jpg
ai-sessions/attachments/oturum-027.jpg
ai-sessions/attachments/oturum-033.png
ai-sessions/attachments/oturum-025.png
ai-sessions/attachments/oturum-031.png
ai-sessions/attachments/oturum-019.jpg
ai-sessions/attachments/oturum-018.jpg
ai-sessions/attachments/oturum-024.jpg
ai-sessions/attachments/oturum-030.jpg
ai-sessions/attachments/oturum-029.jpg
ai-sessions/attachments/oturum-015.jpg
ai-sessions/attachments/oturum-001.jpg
ai-sessions/attachments/oturum-014.jpg
ai-sessions/attachments/oturum-028.png
ai-sessions/attachments/oturum-002.jpg
ai-sessions/attachments/oturum-016.jpg
ai-sessions/attachments/oturum-017.jpg
ai-sessions/attachments/oturum-003.jpg
ai-sessions/attachments/oturum-007.jpg
ai-sessions/attachments/oturum-013.jpg
ai-sessions/attachments/oturum-012.jpg
ai-sessions/attachments/oturum-006.jpg
ai-sessions/attachments/oturum-010.png
ai-sessions/attachments/oturum-004.jpg
ai-sessions/attachments/oturum-038.jpg
ai-sessions/attachments/oturum-039.jpg
ai-sessions/attachments/oturum-005.jpg
ai-sessions/attachments/oturum-011.jpg
ai-sessions/attachments/oturum-116.png
ai-sessions/attachments/oturum-102.png
ai-sessions/attachments/oturum-089.png
ai-sessions/attachments/oturum-076.jpg
ai-sessions/attachments/oturum-062.jpg
ai-sessions/attachments/oturum-063.jpg
ai-sessions/attachments/oturum-077.jpg
ai-sessions/attachments/oturum-088.png
ai-sessions/attachments/oturum-103.png
ai-sessions/attachments/oturum-117.png
ai-sessions/attachments/oturum-101.png
ai-sessions/attachments/oturum-115.png
ai-sessions/attachments/oturum-075.png
ai-sessions/attachments/oturum-049.jpg
ai-sessions/attachments/oturum-061.jpg
ai-sessions/attachments/oturum-060.jpg
ai-sessions/attachments/oturum-048.jpg
ai-sessions/attachments/oturum-074.png
ai-sessions/attachments/oturum-114.png
ai-sessions/attachments/oturum-100.png
ai-sessions/attachments/oturum-110.jpg
ai-sessions/attachments/oturum-104.png
ai-sessions/attachments/oturum-070.png
(Showing the first 100 files; there are more than 100 matches. Narrow the pattern or path to see the rest.)
```

### Araç çağrısı: Grep

```
{
 "pattern": "DS_Store|ai-sessions",
 "path": "~/Desktop/case_study_claude/.gitignore",
 "output_mode": "content"
}
```

#### Araç sonucu

```
10:.DS_Store
39:ai-sessions/.raw/
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/ai-sessions/README.md"
}
```

#### Araç sonucu

```
1	# AI oturum kayıtları
2	
3	Bu klasör, case boyunca Claude ile yapılan çalışma oturumlarının dışa aktarımlarını tutar (R50).
4	
5	- Ham dışa aktarımlar önce `ai-sessions/.raw/` klasörüne konur. Bu klasör git dışındadır.
6	- `ai-session-export` skill'i ham dosyayı temizleyip buraya taşır: yerel yollar, kullanıcı adı, e-posta ve gizli bilgi desenleri değiştirilir.
7	- Commit'ten önce `make scrub-check` 0 bulgu vermelidir.
8	
9	## Oturumlar
10	
11	| # | Faz | Tarih | Araç | Dosya | Not |
12	|---|---|---|---|---|---|
13	| 1 | 1–6 | 2026-11-28 – 2026-12-01 | Claude Code (masaüstü uygulaması) | [2026-11-28-faz-1-6-teslim.md](2026-11-28-faz-1-6-teslim.md) | Case'in tamamı tek oturumda: gereksinimler, mimari, iskelet, uçtan uca akış, dayanıklılık ve bonuslar, teslim. 55 ajan dökümü [subagents/](subagents/), görüntüler [attachments/](attachments/) altında |
14	
15	## Dökümün biçimi
16	
17	- **Kaynak:** Claude Code masaüstü uygulamasının oturum dışa aktarımı (JSON satırları), sırasıyla ve kırpılmadan Markdown'a çevrildi.
18	- **Ana döküm şunları içerir:**
19	  - kullanıcı mesajları (Claude çalışırken yazılanlar dahil) ve Claude'un yanıtları;
20	  - metni olan düşünme blokları (katlanır);
21	  - araç çağrıları ve sonuçları (ayrı kaydedilen uzun çıktılar dahil);
22	  - eklenen ve plan dosyaları, çağrılan skill'ler, yüklenen CLAUDE.md, hook çıktıları;
23	  - dosya değişikliği bildirimleri, API hataları ve bağlam sıkıştırma sınırları.
24	- **Ajanlar:** Her ajan çağrısının altında o ajanın dökümüne bağlantı var.
25	- **Ajan dosyalarının adı:** `<başlangıç tarihi>-<sıra>-<ajan türü>-<kimlik>.md`. Türler: code-reviewer 18, Plan 10, general-purpose 10, Explore 10, requirements-auditor 5, web-fetch 1, claude-code-guide 1.
26	- **Dışarıda bırakılanlar:** uygulamanın sistem prompt kopyaları, kimlik ve kuruluş kayıtları, iç işleyiş kayıtları (araç ve ajan listeleri, ortam, oturum durumu).
27	- **Temizlik:**
28	  - Ev dizini, git e-postası ve adı ile kullanıcı adı çalışma anında yer tutucuyla değiştirildi (`~`, `<e-posta>`, `<git-kullanici>`, `<kullanici>`).
29	  - `make scrub-check` ve gitleaks'in işaretlediği örnek ve yer tutucu değerler `<redacted>` yapıldı. Bunlar scrub'ın test vektörleri, belge örnekleri ve demo parolalarıydı.
30	  - Sonuç: `make scrub-check` 0 bulgu, `make secrets-scan` sızıntı yok.
31	- **Diğer AI araçları:** Case boyunca Claude Code dışında bir AI aracı kullanılmadı.
32	
```

### Araç çağrısı: Grep

```
{
 "pattern": "/Users/[A-Za-z0-9._-]+",
 "path": "~/Desktop/case_study_claude/ai-sessions",
 "output_mode": "count"
}
```

#### Araç sonucu

```
ai-sessions/.raw/oturum-faz-1-6.md:3108
ai-sessions/.raw/subagents/2026-11-28-01-plan-aa891068.md:6
ai-sessions/.raw/subagents/2026-11-28-02-plan-a8d37544.md:1
ai-sessions/.raw/subagents/2026-11-28-03-plan-a1f9f876.md:11
ai-sessions/.raw/subagents/2026-11-28-04-plan-afe5a294.md:8
ai-sessions/.raw/subagents/2026-11-28-05-plan-a696157b.md:12
ai-sessions/.raw/subagents/2026-11-28-06-plan-af269653.md:17
ai-sessions/.raw/subagents/2026-11-29-07-claude-code-guide-af788933.md:11
ai-sessions/.raw/subagents/2026-11-29-08-requirements-auditor-ad0e6aa8.md:90
ai-sessions/.raw/subagents/2026-11-29-09-code-reviewer-ae37badb.md:93
ai-sessions/.raw/subagents/2026-11-29-10-requirements-auditor-ab719f8a.md:114
ai-sessions/.raw/subagents/2026-11-29-11-explore-a19c9755.md:72
ai-sessions/.raw/subagents/2026-11-29-12-explore-a22919e8.md:60
ai-sessions/.raw/subagents/2026-11-29-13-plan-aceafc09.md:95
ai-sessions/.raw/subagents/2026-11-30-14-code-reviewer-a16fdd73.md:85
ai-sessions/.raw/subagents/2026-11-30-15-plan-a388137d.md:65
ai-sessions/.raw/subagents/2026-11-30-16-code-reviewer-ae432878.md:107
ai-sessions/.raw/subagents/2026-11-30-17-explore-ae9396a1.md:86
ai-sessions/.raw/subagents/2026-11-30-18-explore-a6c73f67.md:32
ai-sessions/.raw/subagents/2026-11-30-19-explore-a54d0c06.md:37
ai-sessions/.raw/subagents/2026-11-30-20-plan-add16ede.md:58
ai-sessions/.raw/subagents/2026-11-30-21-code-reviewer-aa0c4043.md:105
ai-sessions/.raw/subagents/2026-11-30-22-code-reviewer-aa66f746.md:92
ai-sessions/.raw/subagents/2026-11-30-24-requirements-auditor-a3700747.md:165
ai-sessions/.raw/subagents/2026-11-30-25-code-reviewer-ab57f8b5.md:168
ai-sessions/.raw/subagents/2026-11-30-26-explore-a7221589.md:50
ai-sessions/.raw/subagents/2026-11-30-27-explore-ae32eb37.md:65
ai-sessions/.raw/subagents/2026-11-30-28-explore-a1dea343.md:22
ai-sessions/.raw/subagents/2026-11-30-29-plan-a28f1d24.md:48
ai-sessions/.raw/subagents/2026-11-30-30-code-reviewer-a8bef1fe.md:46
ai-sessions/.raw/subagents/2026-12-01-32-code-reviewer-aa0f773d.md:94
ai-sessions/.raw/subagents/2026-12-01-33-code-reviewer-aa39c7cc.md:87
ai-sessions/.raw/subagents/2026-12-01-34-code-reviewer-af8fa01f.md:57
ai-sessions/.raw/subagents/2026-12-01-35-code-reviewer-aef6d52a.md:53
ai-sessions/.raw/subagents/2026-12-01-36-code-reviewer-a316207a.md:39
ai-sessions/.raw/subagents/2026-12-01-37-code-reviewer-a5fbe9b5.md:69
ai-sessions/.raw/subagents/2026-12-01-38-code-reviewer-a025a88c.md:70
ai-sessions/.raw/subagents/2026-12-01-39-explore-a955ac61.md:36
ai-sessions/.raw/subagents/2026-12-01-40-explore-acf20a66.md:6
ai-sessions/.raw/subagents/2026-12-01-41-code-reviewer-ad650f1a.md:58
ai-sessions/.raw/subagents/2026-12-01-42-code-reviewer-addf54c9.md:44
ai-sessions/.raw/subagents/2026-12-01-43-general-purpose-a5e88160.md:36
ai-sessions/.raw/subagents/2026-12-01-44-general-purpose-ad418668.md:48
ai-sessions/.raw/subagents/2026-12-01-45-general-purpose-ae7229eb.md:32
ai-sessions/.raw/subagents/2026-12-01-46-general-purpose-a5aa4e5c.md:33
ai-sessions/.raw/subagents/2026-12-01-47-code-reviewer-a2cd5e61.md:56
ai-sessions/.raw/subagents/2026-12-01-48-requirements-auditor-aa28ffb8.md:89
ai-sessions/.raw/subagents/2026-12-01-49-code-reviewer-aa9e7f12.md:86
ai-sessions/.raw/subagents/2026-12-01-50-general-purpose-ada9c23f.md:5
ai-sessions/.raw/subagents/2026-12-01-51-general-purpose-ab7c5af5.md:34
ai-sessions/.raw/subagents/2026-12-01-52-requirements-auditor-a68bb202.md:52
ai-sessions/.raw/subagents/2026-12-01-53-general-purpose-ac63e316.md:262
ai-sessions/.raw/subagents/2026-12-01-54-general-purpose-a7ecefc2.md:32
ai-sessions/.raw/subagents/2026-12-01-55-general-purpose-a12f9a53.md:16

Found 6323 total occurrences across 54 files.
```

### Araç çağrısı: Grep

```
{
 "pattern": "(?i)<kullanici>|<redacted>|<redacted>|<git-kullanici>",
 "path": "~/Desktop/case_study_claude/ai-sessions",
 "output_mode": "count",
 "glob": "!.raw/**"
}
```

#### Araç sonucu

```
ai-sessions/2026-11-28-faz-1-6-teslim.md:5

Found 5 total occurrences across 1 file.
```

### Araç çağrısı: Grep

```
{
 "pattern": "[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\\.[A-Za-z]{2,}",
 "path": "~/Desktop/case_study_claude/ai-sessions",
 "output_mode": "content",
 "glob": "!.raw/**",
 "-o": true,
 "head_limit": 60
}
```

#### Araç sonucu

```
ai-sessions/2026-11-28-faz-1-6-teslim.md:4225:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:4245:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:5860:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:6094:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:6546:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:6576:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:9013:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:10297:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:11442:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:14592:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:14624:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:16124:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:16767:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:19518:Deniz.Kaya@Example.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:19518:deniz.kaya@example.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:19518:deniz.kaya@example.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:19518:deniz.kaya@example.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:25009:Deniz.Kaya@Example.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:25009:deniz.kaya@example.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:25012:deniz.kaya@example.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:25012:deniz.kaya@example.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:25932:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:25933:ayse.yilmaz21@example.org
ai-sessions/2026-11-28-faz-1-6-teslim.md:31421:demo@example.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:32499:x@example.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:32631:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:34429:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:36703:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:38327:ayse.yilmaz@example.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:38327:deniz.kaya@example.org
ai-sessions/2026-11-28-faz-1-6-teslim.md:38327:ayse@example.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:38327:ule@example.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:38374:deniz.kaya@example.org
ai-sessions/2026-11-28-faz-1-6-teslim.md:38375:deniz.kaya@example.org
ai-sessions/2026-11-28-faz-1-6-teslim.md:38401:deniz.kaya@example.org
ai-sessions/2026-11-28-faz-1-6-teslim.md:38402:deniz.kaya@example.org
ai-sessions/2026-11-28-faz-1-6-teslim.md:38654:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:38655:ayse.yilmaz21@example.org
ai-sessions/2026-11-28-faz-1-6-teslim.md:39207:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:39244:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:39639:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:39690:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:41442:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:41443:ayse.yilmaz21@example.org
ai-sessions/2026-11-28-faz-1-6-teslim.md:44427:john@example.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:51397:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:51445:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:54500:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:68230:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:68413:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:83327:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:83473:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:89286:ayse@example.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:89300:ayse@example.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:92798:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:103542:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:104674:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:107844:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:108141:noreply@anthropic.com
ai-sessions/2026-11-28-faz-1-6-teslim.md:109284:noreply@anthropic.com

[Showing results with pagination = limit: 60]
```

### Araç çağrısı: Grep

```
{
 "pattern": "(?i)<kullanici>|<redacted>|<redacted>",
 "path": "~/Desktop/case_study_claude/ai-sessions/2026-11-28-faz-1-6-teslim.md",
 "output_mode": "content",
 "-o": true
}
```

#### Araç sonucu

```
14290:<redacted>
14290:<redacted>
14550:<redacted>
14550:<redacted>
16073:<redacted>
16073:<redacted>
16620:<redacted>
16620:<redacted>
16727:<redacted>
16727:<redacted>
```

### Araç çağrısı: Grep

```
{
 "pattern": "(?i)<redacted>",
 "path": "~/Desktop/case_study_claude/ai-sessions/2026-11-28-faz-1-6-teslim.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
14290: "command": "git status --short && git diff --stat && echo '--- secret/PII scan on added lines' && git diff -U0 | grep -E '^\\+' | grep -n -i -E 'sk-ant|api[_-]?key *[:=]|password|passwd|secret *[:=]|token *[:=] *[A-Za-z0-9]{16,}|@[a-z0-9-]+\\.(com|net|org|io)|<redacted>|<redacted>|<redacted>|/Users/' || echo 'no matches'",
14550: "command": "git status --short --untracked-files=all && git branch --show-current && git diff --stat && echo '--- secret/PII scan on added lines' && (git diff -U0 | grep -E '^\\+' | grep -n -i -E 'sk-ant|api[_-]?key *[:=]|password|passwd|secret *[:=]|token *[:=] *[A-Za-z0-9]{16,}|@[a-z0-9-]+\\.(com|net|org|io)|<redacted>|<redacted>|<redacted>|/Users/' || echo 'no matches')",
16073:[Omitted long matching line]
16620:[Omitted long matching line]
16727: "command": "git branch --show-current && git status --short --untracked-files=all && git diff --stat && echo '--- secret/PII scan' && (git diff -U0 | grep -E '^\\+' | grep -n -i -E 'sk-ant|api[_-]?key *[:=] *[A-Za-z0-9]|password *[:=] *[A-Za-z0-9]|secret *[:=] *[A-Za-z0-9]|@[a-z0-9-]+\\.(com|net|org|io)|<redacted>|<redacted>|<redacted>|/Users/' || echo 'no matches')",
```

### Araç çağrısı: Grep

```
{
 "pattern": "ai-session-export|requirements-auditor` \\||Son doğrulama",
 "path": "~/Desktop/case_study_claude/CLAUDE.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
221:| `ai-session-export` | Skill; `/ai-session-export <faz> <konu>` ile kullanıcı çağırır | Ham dışa aktarımı temizler, `ai-sessions/`'a ekler, listeyi günceller | `make scrub-check` 0 bulgu |
224:| `requirements-auditor` | Subagent; yalnızca Read, Grep, Glob | Fazın R satırlarını sohbet bağlamı olmadan kanıtla denetler | Çıktı tablosu; kaydında komut yok |
```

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
3	Pazarlamacının doğal dille yazdığı kampanya isteğini Claude ile hedef kitleye ve SMS/e-posta içeriğine çeviren, onaya sunan ve gönderimi canlı izleten sistem (Insider One case çalışması). Kaynaklar: [docs/case-brief.md](docs/case-brief.md) (case metni), [docs/requirements.md](docs/requirements.md) (R1–R61, Y1–Y25), [DECISIONS.md](DECISIONS.md) (D0–D32), [docs/architecture.md](docs/architecture.md).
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
18	1. **`/verify` yeşil:** lint, test, yığının sağlığı, API smoke testi ve tarayıcı testi geçer. Testi henüz yazılmamış bir adım "yok" görünebilir. Claude aynı betiği `make verify` ile çalıştırır; `/verify` skill'ini kullanıcı başlatır.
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
44	  internal/logx          slog kurulumu; kimlik bilgisi ve kişisel veri maskeleme (R36e); panik değerinin loglanan hâli (PanicValue)
45	  internal/api           istek kapısı (Host, Origin, JSON, Idempotency-Key, gövde sınırı), kampanya uçları, SSE
46	  internal/worker        worker: genişletme (200 ms), dağıtım döngüleri, planlanan gönderimleri başlatma ve finalizer (1 sn), idempotency temizliği (60 sn), HTTP yüzeyi
47	  internal/apperr        hata kodu kayıt defteri ve HTTP durumları (Y24)
48	  internal/jsonx         ham bayt kontrolleri, JSON Schema doğrulaması, Claude'a giden şemanın ayıklanması, akan JSON'dan metin alanları (FieldStream)
49	  internal/segment       segment.v1: alan kayıt defteri, doğrulayıcı, derleyici (parametreli SQL), sayım
50	  internal/content       içerik: şablon ve değişkenler, tek geçişli render, en kötü durum ve sınırlar, R12 doğruluk uyarıları, abonelik bağlantısı, gönderilecek mesajın render'ı (Message); metin setleri ve dile göre geri dönüş ve sistem satırları (sets.go, D30)
51	  internal/campaign      kampanya durum makinesi, CAS'lı depo, servis; kitle ve içerik üretimi, önizleme, hazır olma, onay, gönder, zamanlanmış gönderim (Schedule, StartDue; D28), genişletme (Expand), finalizer; başarısız ya da panik veren kampanyanın geri çekilmesi (Backoff, PanicError; D31)
52	  internal/dispatch      gönderim hattı: kitleyi dondurma (Freeze) ve kuyruğa alma (Enqueue), mesaj durum makinesi, kiralama, hazırlık, GCRA slotları ve slot zamanlarının DB saatinden worker saatine eşlenmesi (clock.go), worker'ın yerel temposu, D4 sınıflandırma ve backoff, token'lı sonuç ve deneme yazımı, belirsiz sonuç sorgusu
53	  internal/provider      worker'ın sağlayıcı istemcisi (yalnızca mock-provider adresi; yanıt sınırı, kendiliğinden yeniden gönderim kapalı)
54	  internal/metrics       Prometheus serileri: worker'ın gönderim sayaçları ve kuyruk gauge'ları, api'nin LLM ve HTTP serileri (D25)
55	  internal/idem, live, ids  Idempotency-Key kayıtları ve temizliği; durum anlık görüntüleri (kanal hızları dahil) ve SSE hub'ı (okunamayan veritabanında `stale`; D31); UUID üretimi
56	  internal/mockprovider  mock sağlayıcı: rezervasyon, deterministik hatalar, kendi hız sınırı, durum ve inceleme uçları
57	  internal/mockllm       mock-llm: gerçek API'nin istek denetimleri, JSON ve SSE yanıtları, Türkçe kitle ve içerik beyni, `[mock:<senaryo>]` senaryoları
58	  internal/llmprovider   LLM sağlayıcı seçimi (auto | mock | claude)
59	  internal/llm           Messages API istemcisi (Go SDK v2; ortamdan okumaz), adım döngüsü (retry, onarım, ≤ 5 çağrı), akışlı çağrı ve zamanlayıcıları (stream.go), prompts/
60	  internal/textx         NFC, rune sayımı, Türkçe harf katlama (FoldKey), SMS kodlama bilgisi
61	  internal/dbadmin       advisory lock, roller, DB yetkileri
62	  internal/migrations    goose SQL migration'ları (embed)
63	  internal/seed          deterministik seed (yalnızca tamsayı) ve zaman kaydırma
64	  internal/migrateseed   tek seferlik kurulum işi
65	  internal/devtools      scrub ve docscheck paketleri
66	  internal/testdb        test başına şablondan klon veritabanı; seed'li şablon (Seeded), saat ileri sarma (Advance, FastForward)
67	  internal/testkit       yalnızca testler: örnek brief'ler, süreç içi yığın (StartStack, StartFullStack), kesilebilir proxy ve worker çökmesi (D26), /metrics okuyucu, send-check sorgusu
68	  internal/policy        repo politika testleri (compose, Dockerfile, env, dokümanlar, hook'lar, CI)
69	  internal/skeleton      süreç içi uçtan uca iskelet testi
70	  internal/e2e           R44: örnek brief'in uçtan uca testi (StartFullStack): kitle, içerik, onay, gönderim, send-check
71	web/                     Vue 3 + TS + Vite + Pinia; nginx yapılandırması web/nginx/
72	  src/styles             görsel sistem: renk belirteçleri (açık ve koyu tema), düğmeler, paneller (D29)
73	  src/text               karakter sayacı, en kötü durum uzunluğu ve SMS bilgisi (backend'deki textx ve content ile aynı kurallar); kampanya başlığı (title.ts)
74	  src/api                HTTP istemcisi (If-Match, hata zarfı), Idempotency-Key'ler (keys.ts, D32), yanıt tipleri, SSE okuyucusu (sse.ts), canlı durum akışı (live.ts)
75	  src/i18n               Türkçe hata ve uyarı metinleri, etiketler; kural metni kuraldan üretilir
76	  src/router             rotalar: liste, yeni kampanya, kampanya sayfası, abonelikten çıkma demo sayfası
77	  src/stores, src/views, src/components  Pinia store'ları, ekranlar, bileşenler
78	  src/shared             Go ve Vitest'in ortak test vektörleri (text-vectors.json)
79	  e2e/                   tarayıcı testi (Playwright; kendi package.json'ı ve imajı): örnek brief'ten Tamamlandı'ya tek senaryo; `make e2e`, `make screenshots` (D27)
80	scripts/                 smoke.sh, api-smoke.sh, e2e.sh, send-check.sh, chaos.sh, scale-check.sh, smoke-live.sh, image-scan.sh (+ image-scan/ istisnaları), verify.sh, clean-clone-check.sh, secrets-scan.sh
81	compose.yaml             yığın (proje scc); compose.test.yaml testler (proje scc-test)
82	.claude/                 izin kuralları, hook, skill ve subagent tanımları
83	.githooks/               git pre-commit: gitleaks taraması (make hooks ile kurulur)
84	.github/workflows/       CI: lint, make test, compose smoke, gizli bilgi taraması
85	ai-sessions/             temizlenmiş oturum kayıtları; .raw/ git dışı
86	```
87	
88	## Komutlar
89	
90	Host'ta yalnızca Docker ve make gerekir. Bütün hedefler `make help`'te; açıklamalı liste README'de ([Komutlar](README.md#komutlar), [Testler ve doğrulama](README.md#testler-ve-doğrulama)). Claude'un işini etkileyenler:
91	
92	- **Doğrulama:** `make verify` (lint, test, yığın, api-smoke, tarayıcı testi). `scc-test` projesini kullanan komutlar (`make test`, `make lint`, docs-check, scrub-check, secrets-scan, odaklı testler) aynı anda koşmaz: aynı compose projesini paylaşır, birbirini keser.
93	- **Odaklı test:**
94	  - Önce `docker compose -p scc-test -f compose.test.yaml build backend-test`.
95	  - Sonra `… run --rm backend-test go test ./internal/<paket>/ -run <Test> -count=1`.
96	  - Web: `… run --rm --no-deps web-test npx vitest run <dosya>`.
97	- **send-check:** `make send-check CAMPAIGN=<id>`. Bir çökmeden sonra `CRASH=1`, sağlayıcı ya da veritabanı kesintisinden sonra `OUTAGE=1`: istek ile deneme farkı bilgi olarak yazılır, kayıp ve çift kontrolleri kesin kalır.
98	- **Kilit dosyaları ve seed:** `make go-tidy` ve `make web-lock` kilit dosyalarını container içinde üretir. Seed sürümü değişince `make reset`.
99	
100	## Değişmez kurallar
101	
102	Her değişiklikte geçerlidir; bir kuralı bozan değişiklik bitmiş sayılmaz. Faz kapanışında code-reviewer bunları denetler.
103	
104	**Veri ve akış**
105	
106	- **LLM çıktısı doğrulanmadan kullanılmaz (R30, D5, D6).** Her yanıt önce şema doğrulamasından, sonra içerik doğrulayıcılarından geçer. Geçemeyen çıktı onarım döngüsüne (R25) ya da "yorumlanamadı" sonucuna gider; tahminle tamamlanmaz. Çıktı yalnızca veridir: hiçbir alanı SQL, şablon ya da kod olarak çalıştırılmaz. Kullanıcının elle yaptığı düzenlemeler de aynı doğrulayıcılardan geçer.
107	- **Segment yalnızca derleyiciyle SQL'e çevrilir (D5, R36c).** Derleyici kayıt defterindeki SQL parçalarını üretir; her değer bağlı parametredir (`$1`, `$2`; `as_of` dahil). LLM'den ya da kullanıcıdan gelen bir değer SQL metnine `fmt.Sprintf` ya da birleştirmeyle girmez (SQL kuran paketlerde `fmt.Sprint*` lint hatasıdır); tablo ve sütun adları beyaz listeden gelir. Sayım ve kuyruğa alma aynı koşul üreticisini kullanır. Bunun dışındaki bütün SQL de parametrelidir.
108	- **Gönder kitleyle büyümez (R14a, D24).** Gönder isteği durumu değiştirir ve kitleyi kanal başına tek satırlık bir listeye dondurur (`send_audiences`). Mesaj satırlarını worker'ın genişletmesi oluşturur. İstek yolunda kişi başına satır yazılmaz.
109	- **Kampanya ve mesaj durumları yalnızca durum makinesiyle değişir (D8).** Her geçiş, geçiş tablosundaki bir satıra karşılık gelir ve tek bir koşullu (CAS) `UPDATE` ile yapılır. Kullanıcı eylemlerinde koşul kampanya sürümüdür (`If-Match`); sistem geçişlerinde kira token'ı ya da durum koşuludur. `status` sütununa makinenin dışından `UPDATE` yazılmaz (`TestStatusWritesOnlyInStateMachines`: yalnızca `internal/campaign` ve `internal/dispatch`). Önce okuyup sonra ayrı bir sorguyla yazmak yarış koşuludur.
110	- **LLM metni ve alıcı verisi arayüzde escape edilmeden basılmaz (R30b).** Vue'da yalnızca metin interpolasyonu kullanılır; `v-html`, `innerHTML` ya da `insertAdjacentHTML` yoktur. ESLint'in `vue/no-v-html` kuralı hata verir.
111	
112	**Karakter limitleri ve Türkçe metin (R8, R9, Y4, D15; gerekçeler ve örnekler D15'te)**
113	
114	- **Birim:** NFC'ye normalleştirilmiş, render edilmiş metnin Unicode kod noktası (rune) sayısı. SMS ≤ 160, e-posta konusu 1–80, gövde ≤ 5.000. Kişiselleştirmede sınır render edilmiş metne uygulanır; onayda şablon kitledeki en uzun değerle render edilir. Bütün metin girdileri girişte NFC'ye çevrilir.
115	- **Sayım:** Go'da `utf8.RuneCountInString` (`textx.Len`), JS'te `[...s].length` (`src/text/count`); `len` ve `.length` sayım için kullanılmaz, kırpma rune sınırında yapılır. Frontend ve backend aynı test vektörlerini kullanır. 🇹🇷 gibi birleşik emojiler birden fazla kod noktası sayılır (bilinçli, Y4).
116	- **Büyük/küçük harf:** Yalnızca açık Türkçe eşlemeyle (`textx.FoldKey`, `LowerASCII`). Go'da `strings.ToLower`, `ToUpper` ve `EqualFold`, JS'te `toLowerCase()` ve `toUpperCase()` lint hatasıdır: standart kurallar Türkçe değil (İ↔i, I↔ı).
117	- **Kırpma:** Go'da `textx.TrimSpace`, JS'te `trimSpace` (`src/text/count`); JS'in `trim()`'i lint hatasıdır (farklı boşluk kümesi).
118	- **GSM-7/UCS-2:** Yalnızca bilgidir, 160 sınırını değiştirmez; arayüzde parça sayısı olarak gösterilir (R8e).
119	
120	**Tekrar eden hatalara karşı (D32)**
121	
122	- **Bekleme ve saat:**
123	  - Sabit bekleme yok: `time.Sleep` lint hatasıdır. Koşul beklenir; sürenin kendisi gerekiyorsa `//nolint:forbidigo // <neden>`.
124	  - Karar veren paketlerde (`campaign`, `live`, `idem`, `segment`, `content`) `time.Now` yok, `clock.app_now()` var (D9).
125	- **Tek okuyucu:** Panik değeri yalnızca `logx.PanicValue` ile loglanır; Retry-After yalnızca `httpx.RetryAfter` ile okunur (policy testleri).
126	- **Arayüz:**
127	  - Idempotency-Key yalnızca `src/api/keys.ts`'te yapılır (ESLint).
128	  - `ErrorBanner` 409'da "Tekrar dene" göstermez; "Tekrar dene"li her banner `@reload` da dinler.
129	  - Her Vitest testi en az bir doğrulama yapar.
130	- **Dokümanlar:**
131	  - Anılan her D, R, S ve Y kimliği tanımlı olmalı; anılan her Go testi var olmalı.
132	  - requirements.md §8'deki her "tamam" bir kanıt anar.
133	  - Her API rotası ve mock senaryosu `docs/api.md`'de geçer.
134	
135	**Testler**
136	
137	- **Testler gerçek ağa çıkmaz (R27b, D9).** `make test` internetsiz `sandbox` ağında koşar. LLM ve sağlayıcı yerine mock'lar kullanılır; test projesinde API key yoktur. `TestSandboxHasNoEgress` bunu doğrular. Gerçek Claude'a giden bir deneme `make test`'in parçası olamaz.
138	
139	**Çalışma ortamı (D16, D17)**
140	
141	- Host'a yalnızca `web` yayınlanır, yalnızca `127.0.0.1`'e. Postgres ve diğer servislerin portu yok.
142	- Ağlar: `core` internetsiz (bütün servisler); `edge` yalnızca web ve api. Worker gerçek bir sağlayıcıya ulaşamaz.
143	- DB rolleri: `scc_migrator` (DDL, yalnızca migrate-seed), `scc_app` (api, worker), `scc_mock` (yalnızca `mock_provider` şeması). Zaman kararları `clock.app_now()` ile verilir (D9).
144	- Env yalnızca `internal/config` üzerinden okunur; `os.Getenv` başka yerde lint hatasıdır.
145	- Her harici imaj index digest'iyle sabittir; `platform:` kullanılmaz.
146	
147	## Değişiklik tarifleri
148	
149	**Yeni ortam değişkeni**
150	1. `backend/internal/config/config.go` kayıt defterine ekle: ad, varsayılan, secret mi, okuyan servisler, açıklama.
151	2. compose.yaml'da yalnızca okuyan servislerin `environment:` bölümüne `${AD:-varsayılan}` olarak ekle.
152	3. `.env.example`'a boş değerle ve İngilizce yorumla ekle.
153	4. `make test`: `internal/policy` eşleşme testleri üçünü karşılaştırır.
154	
155	**Yeni migration**
156	1. `backend/internal/migrations/0000N_ad.sql`, `-- +goose Up` ile; yalnızca ileri. Fonksiyon gövdelerini `StatementBegin/End` ile sar.
157	2. Yetkileri açıkça ver (varsayılan yetki yok). `backend/internal/dbadmin/dbadmin_test.go` içindeki yetki matrisine yeni tabloyu ekle; eklenmezse test kırılır.
158	3. Seed verisini değiştiriyorsan `seed.Version`'ı artır, altın digest'i güncelle; mevcut volume için `make reset` gerekir.
159	
160	**Yeni segment alanı**
161	1. `backend/internal/segment/registry.go`'ya alanı, tipini ve operatörlerini ekle; `schema.go`'ya şema dalını, `compile.go`'ya SQL parçasını (değerler yalnızca `b.Arg`) yaz.
162	2. Doğrulama, derleme ("SQL'de değer yok") ve gerekiyorsa referans sayım testlerini genişlet.
163	3. Arayüzde `web/src/i18n/tr.ts`'teki `conditionText`'e Türkçe satırı ekle.
164	4. `docs/api.md` (PUT /segment) ve DECISIONS D5'i güncelle.
165	
166	**Yeni API hata kodu**
167	1. `backend/internal/apperr` kayıt defterine kodu ve HTTP durumunu ekle (alan kodu ise `FieldCodes`'a).
168	2. `docs/api.md` hata tablosuna ve `web/src/i18n/errors.ts`'e Türkçe metni ekle; `TestErrorCodesDocumented` üçünü karşılaştırır.
169	
170	**Yeni prompt sürümü**
171	1. `backend/internal/llm/prompts/<adım>.vN.txt` yeni dosya olarak eklenir; eski sürüm değişmez (`llm_calls` her çağrıyı sürümüyle anar).
172	2. `llm` paketine sürüm sabitini ekle, adımı (`campaign.SegmentStep` ya da `campaign.ContentStep`) ona geçir. Giden isteği segmentte golden request testi (`TestGoldenSegmentRequest`), içerikte `TestContentRequestCarriesToneAndNoPersonalData` doğrular. Yayımlarken özetini `TestPublishedPromptsDoNotChange`'e ekle.
173	
174	**Yeni mock-llm senaryosu**
175	1. `backend/internal/mockllm/mockllm.go`: `Scenarios` listesine ve `plan`'a ekle (içerik metni `content.go`'daki beyinde); plan hem JSON hem SSE olarak yazılır, yanıt ve hata gerçek API'nin biçiminde olur.
176	2. Döngü davranışını `internal/llm/runner_test.go`'da (akışlıysa `stream_test.go`), uç davranışını `internal/api/segment_test.go`'da ya da `content_test.go`'da sına; `docs/api.md` ve README'deki listeyi güncelle.
177	
178	**Yeni doğruluk kontrolü (R12)**
179	1. `backend/internal/content/facts.go`: çıkarıcıyı Türkçe katlanmış metinde çalışan bir düzenli ifadeyle ve normalleştirilmiş anahtarla ekle; aynı değerin her yazımı aynı anahtarı vermeli. Sıra önemli: önce gelen çıkarıcı bulduğunu maskeler ("%12.5" tarih sayılmaz).
180	2. `warnings.go`: türü bir uyarı koduna bağla (`codeOf`, `WarningCodes`).
181	3. `web/src/i18n/tr.ts`'teki `contentWarningText`'e Türkçe satırı, `docs/api.md`'deki "İçerik uyarıları" tablosuna kodu ekle; `TestContentWarningsDocumented` üçünü karşılaştırır.
182	4. Her yazım için brief'te var ve yok fikstürü (`TestFactsNotInTheBrief`); örnek brief'te uyarı 0 kalmalı (`TestSampleBriefHasNoFalseAlarm`). Yeni yanlış alarm riskini D22'nin "Bedel" maddesine yaz.
183	
184	**Yeni mesaj durumu, eylemi ya da nedeni**
185	1. `backend/internal/dispatch/state.go`: geçiş tablosuna satırı ekle. SQL kaynak ve hedef durumları tablodan alır (`sources`, `Target`); sonuç yazımı (`Apply`) yalnızca `resultAction`'daki hedefleri yazar.
186	2. Durum ya da neden veritabanının listesinde yoksa (`messages` tablosunun `status` ve `reason` CHECK'leri, 00003) yeni bir migration'la genişlet.
187	3. `TestMessageWritesFollowTheTable`'ı genişlet. Yeni neden arayüzde görünecekse `web/src/i18n/tr.ts`'teki `failureLabels` ya da `excludedLabels`'a Türkçe etiketini, `docs/api.md`'deki `/stats` neden listesine kodu ekle.
188	4. architecture §5 mesaj tablosunu ve D8'i güncelle.
189	
190	**Yeni mock-provider hatası**
191	1. `backend/internal/mockprovider/mockprovider.go`: `Fault` sabiti; yüzdeyle mi üretilecek (`Roll`) yoksa yalnızca senaryolu testlerde mi (`Plan`), karar ver. Handler'da yanıtını ve `request_log` sonucunu yaz. Sonuç yeni bir değerse `request_log.outcome` CHECK'ini (00004) migration'la genişlet.
192	2. Ayarlanabilir olacaksa "Yeni ortam değişkeni" tarifini uygula ve README'deki mock ayarlarına ekle.
193	3. Hatanın kendisini `provider_test.go`'da, worker'ın onu nasıl sınıfladığını (D4) `worker_test.go`'da sına; D21'e yaz. Yeni bir 429 türü send-check'in "kendi 429'u" sayısına (`rate_limited`) karışmamalı (D24).
194	
195	**Yeni metrik**
196	1. `backend/internal/metrics/metrics.go`'a seriyi ekle; olay sayacını yalnızca yazım commit olduktan sonra artır (D12, D25), etiketleri sınırlı kümelerden al (kanal, durum, kod; kimlik ya da metin değil).
197	2. `docs/api.md`'deki "Metrics" tablosuna satırı ekle; `TestMetricsAreDocumented` ikisini karşılaştırır.
198	3. Sayacı DB'yle karşılaştıran testi genişlet (`TestWorkerMetricsMatchTheDatabase` ya da `TestLLMMetricsMatchTheCallRecords`).
199	
200	**Yeni kayıp ya da çift gönderim senaryosu**
201	1. `docs/architecture.md` §10'a `| Snn |` satırını ekle.
202	2. Senaryoyu sınayan testi yaz; yorumunun ilk etiketine kimliği koy (`// Snn, R..: …`). Çökme ve kesinti için `testkit.FullOptions.Proxied`, `Worker.Crash`, `StartWorker`, `RestartAPI` ve `Proxy.Cut/Restore` (D26).
203	3. `TestEveryScenarioHasATest` etiketsiz kimliği listeler.
204	
205	**Yeni make hedefi**
206	1. Makefile'a `hedef: ## İngilizce açıklama` biçiminde ekle (GNU Make 3.81 uyumlu: `.ONESHELL`, `$(file)`, `!=` yok).
207	2. Dokümanda geçiyorsa `make docs-check` doğrular.
208	
209	## Testler
210	
211	- Ağ kuralı için: Değişmez kurallar → Testler. Testlere özel parolalar sabit metindir. DB testleri sandbox dışında atlanır, içinde zorunludur.
212	- Sahte key ve kişisel veriler testlerde çalışma anında üretilir; literal yazma (commit-gate taraması ve GitHub push koruması). Kod yorumlarındaki örneklerde yer tutucu kullan (`<value>`, `/Users/<name>`).
213	
214	## AI araçları (R48)
215	
216	| Araç | Tür ve tetiklenme | Amaç | Nasıl doğrulanır |
217	|---|---|---|---|
218	| `.env` izin kuralları | `permissions.deny`: `Read(//**/.env)`, `Edit(//**/.env)` | Claude'un dosya araçları `.env`'i okuyamaz, yazamaz, düzenleyemez; key oturum kayıtlarına girmez | `.env` için Read, Write ve Edit reddedilir |
219	| `bash-guard` | PreToolUse hook (Bash), her komutta; `onFailure: block` | `.env`'i adıyla ya da nokta globuyla okuyan, kökten `grep -r`/`rg -uu` yapan, `.env` değerlerini basan (`docker compose config`, `docker inspect`, `env`, `printenv`) ve pre-commit taramasını atlayan (`--no-verify`, `-n`, `core.hooksPath`, `.githooks/` silme) komutları engeller | `TestBashGuard` (`make test`): 77 alt test, engellenen ve izin verilen komutlar |
220	| `commit-gate` | PreToolUse hook (Bash); betik yalnızca `git commit` içeren komutlarda çalışır; `onFailure: block` | Commit'i engeller: ASCII olmayan mesaj (R41), `.env` (R51b), scrub bulgusu (R50d), docs-check hatası (R49b); kod değiştiyse kırmızı `make lint test`. bash-guard'ın engellediği komutta yavaş kontrollere girmez. Fail-closed: girdi okunamazsa ya da 1.100 sn'lik bütçe dolarsa engeller | `TestCommitGate` (`make test`): 15 örnek girdi |
221	| `ai-session-export` | Skill; `/ai-session-export <faz> <konu>` ile kullanıcı çağırır | Ham dışa aktarımı temizler, `ai-sessions/`'a ekler, listeyi günceller | `make scrub-check` 0 bulgu |
222	| `phase-close` | Skill; `/phase-close <faz>` ile kullanıcı çağırır | Kanıt toplar (`make verify` dahil), denetim çalıştırır, §8 kaydı ve Durum taslağı; commit, temiz klon kontrolü, tag ve push onayla | Kayıt ve tag oluşur; temiz klon kontrolü tag'lenen commit'te geçer |
223	| `verify` | Skill; `/verify` ile kullanıcı çağırır; Claude Code'un yerleşik `/verify`'ının yerine geçer | Faz sonu doğrulaması: `make lint`, `make test`, yığın (`make up`, her servisin health durumu, `make smoke`), örnek brief'le API smoke (`scripts/api-smoke.sh`; yoksa "yok"), tarayıcı testi (`scripts/e2e.sh`; yoksa "yok"). İlk hatada durur, hatayı gösterir; sonucu kısa tabloyla raporlar | `TestVerifyScript` (sahte make ve docker ile 6 senaryo), `TestSkillFrontmatter`, `TestVerifySkill` |
224	| `requirements-auditor` | Subagent; yalnızca Read, Grep, Glob | Fazın R satırlarını sohbet bağlamı olmadan kanıtla denetler | Çıktı tablosu; kaydında komut yok |
225	| `code-reviewer` | Subagent; yalnızca Read, Grep, Glob; Faz 4'ten itibaren `phase-close` içinde çağrılır | Fazın değişen kodunu yedi maddelik listeyle inceler: rune ile sayım (R8, Y4), parametreli segment SQL'i (R36c, D5), LLM çıktısının doğrulanması ve escape'i (R30), idempotency ve sürüm kontrolleri (R33, D13), Retry-After (R17, Y11), loglarda kişisel veri (R36e), zayıflatılmış testler (R43e). Bulguları önem sırasıyla dosya:satır vererek raporlar; düzeltme yapmaz | `TestAgentFrontmatter` (alanlar ve salt okunur araçlar), `TestCodeReviewerChecklist` |
226	
227	## Gizli bilgi (D18)
228	
229	API key ne oturum kayıtlarına (`ai-sessions/`) ne repoya girer. Beş katman var: izin kuralları, bash-guard, commit-gate, git pre-commit (gitleaks) ve CI. Ayrıntı ve bilinen sınırlar D18'de. İşi etkileyenler:
230	
231	- **`.env`:** Dosya araçları `.env`'e erişemez (`//**/.env`). bash-guard metninde `.env` geçen her komutu engeller. Kodda aramak için noktayı kaçır (`grep -n '\.env' dosya`); `.env.example` serbesttir.
232	- **Arama:** Kökten ya da yolsuz `grep -r` engellenir; dizin adı ya da `--include` ver.
233	- **Subagent'lar:**
234	  - Yalnızca Read, Grep ve Glob kullanır (`TestAgentFrontmatter`); değişen dosyaların listesi görev mesajıyla verilir.
235	  - CLAUDE.md'yi oturumun başındaki hâliyle görür; oturumda değişen bir kural görev mesajında tekrar yazılır.
236	- **Skill'ler:** Hepsi `disable-model-invocation: true` taşır: `verify`'ı Claude kendiliğinden çağırmaz. Doğrulama `make verify` ile koşar; commit'lerde lint ve testi commit-gate koşar.
237	- **Atlatma:** Git takma adları ve betik içinden yapılan commit'ler commit-gate'i atlar; pre-commit hook'u yine çalışır.
238	
````

### Araç çağrısı: Grep

```
{
 "pattern": "ai-session-export|R48",
 "path": "~/Desktop/case_study_claude/docs/requirements.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
3:**Belge durumu:** Faz 5 kapandı (2026-12-01, tag `faz-5`). Faz 1–5 kapanış kayıtları §8'de. Faz 6 (teslim) sürüyor. **Kararlar:** Y1–Y25 önerilen varsayımlarla kabul edildi (§4, "Karar" sütunu); bu kararlara bağlı R satırları güncellendi. §5'teki kapsam ayrımı (MVP / Bonus / Kapsam dışı) ve bonus sırası da kabul edildi. Faz 1 kapanış notları (ton, tarih/son gün, abonelikten çıkma satırı, R48b, Durum sütunu) işlendi. İkinci bağımsız kontrolün bulguları (A61 ve A63 hariç) eklendi (§7).
109:[Omitted long matching line]
135:- **◆ Tamamen B'den gelenler:** R12 (AI içerik doğruluğu), R26 (LLM API hatalarına dayanıklılık), R30 (AI çıktısının güvenli işlenmesi), R31 (kanonik değerler), R33 (eşzamanlılık ve tekrar eden istekler), R35 (çökme/yeniden başlatma), R36 (güvenlik; C yalnızca key'in `.env`'de tutulmasını söylüyor), R37 (ölçeklenebilirlik), R41 (dil kuralları), R45 (olumsuz senaryo testleri), R48 (AI araç yönergeleri), R49 (dokümandaki komutların çalışması); bonus adayları R56–R58, R60.
255:| R48b MVP'ye alındı, Faz 3'te kurulacak | R48; §5; case-brief §4 |
276:- R48b: Hook, skill ve subagent'lar Faz 3'te kurulacak.
307:- **AI araçları (R48b):** `.env` izin kuralları; bash-guard ve commit-gate hook'ları; ai-session-export, phase-close ve verify skill'leri; requirements-auditor ve code-reviewer subagent'ları.
356:| **R48** | kısmi | (a): CLAUDE.md, docs-check. (b): hook'lar canlı denendi ve testli; requirements-auditor iki koşu; `/verify` ilk koşu (lint 17 sn, test 14 sn, stack 3 sn); phase-close ilk koşu (bu kayıt). ai-session-export koşmadı; code-reviewer'ın ilk koşusu Faz 4 kapanışında. |
364:- R50: Faz 1–3 oturum kayıtları `ai-sessions/`'a eklenmedi; ai-session-export hiç koşmadı.
459:| **R48** | kısmi | (a) M4 tarifleri ve docs-check. (b) ai-session-export hiç koşmadı. |
473:- **Faz 6:** R28f, R46–R51; oturum kayıtlarının dışa aktarımı (R50, ai-session-export).
477:**Dışa aktarılacak oturumlar** (`ai-session-export`, kullanıcı başlatır): Faz 4'ün bu oturumu (M0–M5 ve kapanış) ve Faz 1–3 oturumları.
595:  - R48b ve R50: oturum kayıtlarının dışa aktarımı.
615:**Dışa aktarılacak oturumlar** (`ai-session-export`, kullanıcı başlatır): Faz 5'in bu oturumu (M0–M5, bonuslar, denetim ve kapanış), önceki fazların oturumları.
634:**Açık kalanlar:** R48b ve R50 (oturum kayıtlarının dışa aktarımı; `/ai-session-export` kullanıcı başlatır), R51 (repo erişimi ve süre), R36a, R39a–b, R40c, R52 (Faz 5 kaydındaki gibi).
691:| Modülerlik, güncel dokümantasyon, AI yönergeleri, çalışan komutlar | R40, R46, R48, R49 |
695:| Faz 1 kapanış notları | R7f, R9e, R12b, R48b; R tablolarındaki Durum sütunu |
```

### Araç çağrısı: Grep

```
{
 "pattern": "ai-session-export",
 "path": "~/Desktop/case_study_claude/ai-sessions/2026-11-28-faz-1-6-teslim.md",
 "output_mode": "content",
 "head_limit": 40
}
```

#### Araç sonucu

```
17629:.claude/skills/ai-session-export/SKILL.md   .claude/skills/phase-close/SKILL.md
17958:[Omitted long matching line]
18172:[Omitted long matching line]
18205:[Omitted long matching line]
18276:.claude/skills/ai-session-export/SKILL.md  .claude/skills/phase-close/SKILL.md
18478:| `ai-session-export` | Skill; yalnızca kullanıcı çağırır | Ham export'u `ai-sessions/.raw/`'dan alır, `YYYY-MM-DD-faz-N-konu.md` olarak adlandırır. Yerel yol, kullanıcı adı ve e-posta değerleri çalışma anında `$HOME`, `whoami` ve `git config`'ten okunur; repoya kişisel değer yazılmaz. Ardından maskeli `make scrub-check` çalışır ve README listesine satır eklenir | Mevcut export'larla 0 bulgu |
18915:[Omitted long matching line]
18952:[Omitted long matching line]
23235: "file_path": "~/Desktop/case_study_claude/.claude/skills/ai-session-export/SKILL.md",
23236:[Omitted long matching line]
23245:[Omitted long matching line]
23267:File created successfully at: ~/Desktop/case_study_claude/.claude/skills/ai-session-export/SKILL.md (file state is current in your context — no need to Read it back)
23291:[Omitted long matching line]
23552:- **Yeni oturumda yüklenecek:** `ai-session-export` ve `phase-close` skill'leri ile `requirements-auditor` subagent'ı. Claude Code bunları oturum başında yüklüyor. İlk koşuları sıradaki oturumda Faz 2 ve 3 kapanışında olacak.
24162:[Omitted long matching line]
24201:     - Bu kapanışta ai-session-export, phase-close ve requirements-auditor'ın ilk koşu sonuçlarını kaydet.
24203:     - Faz 1–3 oturumlarını şimdi dışa aktar; bu aynı zamanda ai-session-export'un ilk koşusu olur.
24332:| `ai-session-export` | Skill; `/ai-session-export <faz> <konu>` ile kullanıcı çağırır | Ham dışa aktarımı temizler, `ai-sessions/`'a ekler, listeyi günceller | `make scrub-check` 0 bulgu | Bekliyor: skill'ler oturum başında yüklenir; ilk koşu bir sonraki oturumda, ilk dışa aktarımla |
28301:30	   - Dışa aktarılacak oturumların listesi (`ai-session-export`).
28340:[Omitted long matching line]
28341:[Omitted long matching line]
28932:98	| `ai-session-export` | Skill; `/ai-session-export <faz> <konu>` ile kullanıcı çağırır | Ham dışa aktarımı temizler, `ai-sessions/`'a ekler, listeyi günceller | `make scrub-check` 0 bulgu | Bekliyor: skill'ler oturum başında yüklenir; ilk koşu bir sonraki oturumda, ilk dışa aktarımla |
28970:[Omitted long matching line]
28971:[Omitted long matching line]
29069:I'm going to tag faz-2 on c088473, since that's the last Phase 2 commit and the Phase 3 changes revised the Phase 2 docs. The tag and push will need the user's approval, so I'll mention that. Session exports for ai-sessions/.raw/ also need handling, which the ai-session-export skill covers.
29175:- Oturum kayıtları (R50a) için Faz 1–3 oturumlarının `/export` çıktılarını `ai-sessions/.raw/` klasörüne koymanız gerekiyor; temizliği `ai-session-export` yapar.
31863:104	| `ai-session-export` | Skill; `/ai-session-export <faz> <konu>` ile kullanıcı çağırır | Ham dışa aktarımı temizler, `ai-sessions/`'a ekler, listeyi günceller | `make scrub-check` 0 bulgu | Bekliyor: ilk koşu ilk dışa aktarımla, Faz 3 kapanışında |
32631:[Omitted long matching line]
32649: create mode 100644 .claude/skills/ai-session-export/SKILL.md
33899:    --- PASS: TestSkillFrontmatter/ai-session-export (0.00s)
33982:29	   - Dışa aktarılacak oturumların listesi (`ai-session-export`).
34049:110	| `ai-session-export` | Skill; `/ai-session-export <faz> <konu>` ile kullanıcı çağırır | Ham dışa aktarımı temizler, `ai-sessions/`'a ekler, listeyi günceller | `make scrub-check` 0 bulgu | Bekliyor: ilk koşu ilk dışa aktarımla, Faz 3 kapanışında |
35325:    --- PASS: TestSkillFrontmatter/ai-session-export (0.00s)
35447:29	   - Dışa aktarılacak oturumların listesi (`ai-session-export`).
36220:110	| `ai-session-export` | Skill; `/ai-session-export <faz> <konu>` ile kullanıcı çağırır | Ham dışa aktarımı temizler, `ai-sessions/`'a ekler, listeyi günceller | `make scrub-check` 0 bulgu | Bekliyor: ilk koşu ilk dışa aktarımla, Faz 3 kapanışında |
37143:   - Dışa aktarılacak oturumların listesi (`ai-session-export`).
37715:[Omitted long matching line]
37772:[Omitted long matching line]
37778:     - Faz 1–3 oturumlarını `/ai-session-export` ile `ai-sessions/`'a ekle;
37780:     Bu adım R48b'deki `ai-session-export`'un ilk koşusunu da kayda geçirir.

[Showing results with pagination = limit: 40]
```

### Araç çağrısı: Grep

```
{
 "pattern": "ai-session-export",
 "path": "~/Desktop/case_study_claude/ai-sessions/2026-11-28-faz-1-6-teslim.md",
 "output_mode": "content",
 "offset": 40,
 "head_limit": 80
}
```

#### Araç sonucu

```
38085:Her biri için `/export` çıktısını `ai-sessions/.raw/` klasörüne koymanız gerekiyor; temizliği `/ai-session-export` yapar. İsterseniz bu iş Faz 4'e kalabilir.
39440:[Omitted long matching line]
40989:| `ai-session-export` | Skill; `/ai-session-export <faz> <konu>` ile kullanıcı çağırır | Ham dışa aktarımı temizler, `ai-sessions/`'a ekler, listeyi günceller | `make scrub-check` 0 bulgu | Bekliyor: ilk koşu ilk dışa aktarımla, Faz 3 kapanışında |
41134:     - Değişiklik tarifleri, Testler, AI araçları table (env deny rules, bash-guard, commit-gate, ai-session-export, phase-close, verify, requirements-auditor, code-reviewer), Gizli bilgi katmanları (D18) with known limits.
41163:   - **Tagger email leak:** `git show faz-3 --stat` printed the tagger email into the transcript. I told the user that ai-session-export masks the git config email and that scrub catches it.
41535:.claude/skills/ai-session-export/SKILL.md  .claude/skills/phase-close/SKILL.md
41737:| `ai-session-export` | Skill; yalnızca kullanıcı çağırır | Ham export'u `ai-sessions/.raw/`'dan alır, `YYYY-MM-DD-faz-N-konu.md` olarak adlandırır. Yerel yol, kullanıcı adı ve e-posta değerleri çalışma anında `$HOME`, `whoami` ve `git config`'ten okunur; repoya kişisel değer yazılmaz. Ardından maskeli `make scrub-check` çalışır ve README listesine satır eklenir | Mevcut export'larla 0 bulgu |
41888:   - Dışa aktarılacak oturumların listesi (`ai-session-export`).
42737:307	- **AI araçları (R48b):** `.env` izin kuralları; bash-guard ve commit-gate hook'ları; ai-session-export, phase-close ve verify skill'leri; requirements-auditor ve code-reviewer subagent'ları.
42786:356	| **R48** | kısmi | (a): CLAUDE.md, docs-check. (b): hook'lar canlı denendi ve testli; requirements-auditor iki koşu; `/verify` ilk koşu (lint 17 sn, test 14 sn, stack 3 sn); phase-close ilk koşu (bu kayıt). ai-session-export koşmadı; code-reviewer'ın ilk koşusu Faz 4 kapanışında. |
42794:364	- R50: Faz 1–3 oturum kayıtları `ai-sessions/`'a eklenmedi; ai-session-export hiç koşmadı.
55692:| `ai-session-export` | Skill; `/ai-session-export <faz> <konu>` ile kullanıcı çağırır | Ham dışa aktarımı temizler, `ai-sessions/`'a ekler, listeyi günceller | `make scrub-check` 0 bulgu | Bekliyor: ilk koşu ilk dışa aktarımla, Faz 3 kapanışında |
57136:   - Dışa aktarılacak oturumların listesi (`ai-session-export`).
73317:| `ai-session-export` | Skill; `/ai-session-export <faz> <konu>` ile kullanıcı çağırır | Ham dışa aktarımı temizler, `ai-sessions/`'a ekler, listeyi günceller | `make scrub-check` 0 bulgu | Bekliyor: ilk koşu ilk dışa aktarımla, Faz 3 kapanışında |
75194:   - Dışa aktarılacak oturumların listesi (`ai-session-export`).
92524:| `ai-session-export` | Skill; `/ai-session-export <faz> <konu>` ile kullanıcı çağırır | Ham dışa aktarımı temizler, `ai-sessions/`'a ekler, listeyi günceller | `make scrub-check` 0 bulgu | Bekliyor: ilk koşu ilk dışa aktarımla, Faz 3 kapanışında |
94775:   - Dışa aktarılacak oturumların listesi (`ai-session-export`).
109484:   - Dışa aktarılacak oturumların listesi (`ai-session-export`).
109621:- **AI araçları (R48b):** `.env` izin kuralları; bash-guard ve commit-gate hook'ları; ai-session-export, phase-close ve verify skill'leri; requirements-auditor ve code-reviewer subagent'ları.
109670:| **R48** | kısmi | (a): CLAUDE.md, docs-check. (b): hook'lar canlı denendi ve testli; requirements-auditor iki koşu; `/verify` ilk koşu (lint 17 sn, test 14 sn, stack 3 sn); phase-close ilk koşu (bu kayıt). ai-session-export koşmadı; code-reviewer'ın ilk koşusu Faz 4 kapanışında. |
109678:- R50: Faz 1–3 oturum kayıtları `ai-sessions/`'a eklenmedi; ai-session-export hiç koşmadı.
110986:  | R48 | kısmi | b (araç tablosu, ai-session-export) |
111030:  5. **AI araçları tablosu eskimiş.** ~/Desktop/case_study_claude/CLAUDE.md:211'de ai-session-export için "Faz 3 kapanışında" yazıyor, ama §8 hiç koşmadığını söylüyor. CLAUDE.md:213'teki verify satırı "api-smoke yok" diyor; betik artık var. Faz kapanışında tazelenmeli.
112551: "command": "grep -n \"400/401/403/404\\|400, 403, 404\\|(400, 403, 404)\\|400, 401, 403 ve 404\" DECISIONS.md docs/architecture.md docs/api.md | cut -c1-160; grep -n \"yalnızca \\`https\\`'tir\\|birkaç milisaniye\" docs/api.md | cut -c1-200; grep -n \"N failures, refused or not\" backend/internal/worker/worker_test.go; grep -n \"| \\`ai-session-export\\`\\|| \\`verify\\`\" CLAUDE.md | cut -c1-80; grep -n \"Test: eşleşen = erişilebilir + Σ hariç\" docs/architecture.md | cut -c1-80",
112566:211:| `ai-session-export` | Skill; `/ai-session-export <faz> <konu>` ile kullan�
112785:[Omitted long matching line]
113380:| `ai-session-export` | Skill; `/ai-session-export <faz> <konu>` ile kullanıcı çağırır | Ham dışa aktarımı temizler, `ai-sessions/`'a ekler, listeyi günceller | `make scrub-check` 0 bulgu | Bekliyor: henüz koşmadı; oturum kayıtları teslimden önce (Faz 6) dışa aktarılacak |
113605:   - **CLAUDE.md:** map (dispatch Freeze/Enqueue, provider, worker expansion, src/router), `make ps`, D0–D24, new recipes, "Gönder kitleyle büyümez" invariant, AI tools rows (code-reviewer, verify, ai-session-export).
113683:   - Sessions to export with `ai-session-export` (user-invoked).
115144:   - Dışa aktarılacak oturumların listesi (`ai-session-export`).
115574:459	| **R48** | kısmi | (a) M4 tarifleri ve docs-check. (b) ai-session-export hiç koşmadı. |
115622:459	| **R48** | kısmi | (a) M4 tarifleri ve docs-check. (b) ai-session-export hiç koşmadı. |
115636:473	- **Faz 6:** R28f, R46–R51; oturum kayıtlarının dışa aktarımı (R50, ai-session-export).
115640:477	**Dışa aktarılacak oturumlar** (`ai-session-export`, kullanıcı başlatır): Faz 4'ün bu oturumu (M0–M5 ve kapanış) ve Faz 1–3 oturumları.
115665:211	| `ai-session-export` | Skill; `/ai-session-export <faz> <konu>` ile kullanıcı çağırır | Ham dışa aktarımı temizler, `ai-sessions/`'a ekler, listeyi günceller | `make scrub-check` 0 bulgu | Bekliyor: henüz koşmadı; oturum kayıtları teslimden önce (Faz 6) dışa aktarılacak |
116430:- **Oturum kayıtları:** `/ai-session-export` ile siz başlatırsınız. Bu oturum (M0–M5 ve kapanış) ve Faz 1–3 oturumları kayıtlara geçecek.
116678:- **Oturum kayıtları:** `/ai-session-export` ile siz başlatırsınız.
116863:- **Faz 6:** R28f, R46–R51; oturum kayıtlarının dışa aktarımı (R50, ai-session-export).
117057:356	| **R48** | kısmi | (a): CLAUDE.md, docs-check. (b): hook'lar canlı denendi ve testli; requirements-auditor iki koşu; `/verify` ilk koşu (lint 17 sn, test 14 sn, stack 3 sn); phase-close ilk koşu (bu kayıt). ai-session-export koşmadı; code-reviewer'ın ilk koşusu Faz 4 kapanışında. |
117065:364	- R50: Faz 1–3 oturum kayıtları `ai-sessions/`'a eklenmedi; ai-session-export hiç koşmadı.
117771:[Omitted long matching line]
117810:[Omitted long matching line]
117842:**Faz 6'ya kalan (teslim):** R46 README'nin tamamı, R47 DECISIONS gözden geçirmesi, R48b ve R50 oturum kayıtları (`ai-session-export`), R49c README adımlarıyla temiz klon, R51 repo erişimi ve bağımsız inceleme.
134311:| `ai-session-export` | Skill; `/ai-session-export <faz> <konu>` ile kullanıcı çağırır | Ham dışa aktarımı temizler, `ai-sessions/`'a ekler, listeyi günceller | `make scrub-check` 0 bulgu | Bekliyor: henüz koşmadı; oturum kayıtları teslimden önce (Faz 6) dışa aktarılacak |
135271:**Faz 6'ya kalan (teslim):** R46 README'nin tamamı, R47 DECISIONS gözden geçirmesi, R48b ve R50 oturum kayıtları (`ai-session-export`), R49c README adımlarıyla temiz klon, R51 repo erişimi ve bağımsız inceleme.
135581:   - Dışa aktarılacak oturumların listesi (`ai-session-export`).
159367:| `ai-session-export` | Skill; `/ai-session-export <faz> <konu>` ile kullanıcı çağırır | Ham dışa aktarımı temizler, `ai-sessions/`'a ekler, listeyi günceller | `make scrub-check` 0 bulgu | Bekliyor: henüz koşmadı; oturum kayıtları teslimden önce (Faz 6) dışa aktarılacak |
160352:**Faz 6'ya kalan (teslim):** R46 README'nin tamamı, R47 DECISIONS gözden geçirmesi, R48b ve R50 oturum kayıtları (`ai-session-export`), R49c README adımlarıyla temiz klon, R51 repo erişimi ve bağımsız inceleme.
160671:   - Dışa aktarılacak oturumların listesi (`ai-session-export`).
173579:| `ai-sessions/` | **missing** | Only `ai-sessions/README.md`; its session table is empty and `ai-sessions/.raw/` doesn't exist. The cleanup tooling is in place: `.claude/skills/ai-session-export/SKILL.md`, `cmd/scrub` + `devtools/scrub/scrub.go`, `make scrub-check`, `.raw/` git-ignored (`.gitignore:39`). `requirements.md` §8 confirms the export "hiç koşmadı" | Export all phase 1–5 sessions into `.raw/`, run the skill, then `make scrub-check` and `make secrets-scan` |
173853:[Omitted long matching line]
173882:[Omitted long matching line]
173954:[Omitted long matching line]
174137:- `ai-sessions` dışa aktarımı (`/ai-session-export`), `make scrub-check`, `make secrets-scan`.
174160:**Faz 6'ya kalan (teslim):** R46 README'nin tamamı, R47 DECISIONS gözden geçirmesi, R48b ve R50 oturum kayıtları (`ai-session-export`), R49c README adımlarıyla temiz klon, R51 repo erişimi ve bağımsız inceleme.
184517:| `ai-session-export` | Skill; `/ai-session-export <faz> <konu>` ile kullanıcı çağırır | Ham dışa aktarımı temizler, `ai-sessions/`'a ekler, listeyi günceller | `make scrub-check` 0 bulgu | Bekliyor: henüz koşmadı; oturum kayıtları teslimden önce (Faz 6) dışa aktarılacak |
185802:- `ai-sessions` dışa aktarımı (`/ai-session-export`), `make scrub-check`, `make secrets-scan`.
185825:**Faz 6'ya kalan (teslim):** R46 README'nin tamamı, R47 DECISIONS gözden geçirmesi, R48b ve R50 oturum kayıtları (`ai-session-export`), R49c README adımlarıyla temiz klon, R51 repo erişimi ve bağımsız inceleme.
186144:   - Dışa aktarılacak oturumların listesi (`ai-session-export`).
193299:   - Dışa aktarılacak oturumların listesi (`ai-session-export`).
193553:| **R48** | kısmi | (a) M4 tarifleri ve docs-check. (b) ai-session-export hiç koşmadı. |
193567:- **Faz 6:** R28f, R46–R51; oturum kayıtlarının dışa aktarımı (R50, ai-session-export).
193571:**Dışa aktarılacak oturumlar** (`ai-session-export`, kullanıcı başlatır): Faz 4'ün bu oturumu (M0–M5 ve kapanış) ve Faz 1–3 oturumları.
193713:[Omitted long matching line]
195010:[Omitted long matching line]
195637:  - oturum kayıtlarının dışa aktarımı (`/ai-session-export`);
195738:- **Oturum kayıtlarının dışa aktarımı (R48b, R50):** `ai-sessions/` boş. `/ai-session-export`'u sizin başlatmanız gerekiyor; ardından `make scrub-check` ve `make secrets-scan` çalışacak.
196394:- `ai-session-export` skill'i ham dosyayı temizleyip buraya taşır: yerel yollar, kullanıcı adı, e-posta ve gizli bilgi desenleri değiştirilir.
196418:[Omitted long matching line]
196695:  | R48 | kısmi | kısmi (değişmez) | (a) karşılanıyor. (b) karşılanmıyor: ai-session-export hiç koşmadı (CLAUDE.md'deki AI araçları tablosunda "Bekliyor"). Aynı tablonun "Son doğrulama" sütunu Faz 5'i hiç anmıyor: phase-close "ikinci koşu Faz 4" yazıyor, verify, requirements-auditor ve code-reviewer 2026-11-30'da kalmış. Faz 5'te üçü de koştu (§8 Faz 5 Kanıtlar, requirements.md:556). |
196739:  1. **R50, R48b:** Oturumları ai-session-export ile dışa aktarın. Sonra `ai-sessions/README.md` tablosunu doldurun, scrub-check'i koşun, CLAUDE.md'deki "Son doğrulama" sütununu Faz 5'e getirin.
199927:[Omitted long matching line]
199944:[Omitted long matching line]
200137:Sizde kalanlar: oturum kayıtlarının dışa aktarımı (`/ai-session-export`; R48b ve R50 buna bağlı) ve `/phase-close 6`.
200303:Sizde kalanlar aynı: `/ai-session-export` ve `/phase-close 6`.
200333:2. **Temizleme:** Ardından siz `/ai-session-export 6 teslim` çalıştırırsınız. Skill ham dosyayı temizler (yerel yollar, kullanıcı adı, e-posta, telefon, gizli bilgi desenleri), `ai-sessions/`'a taşır ve listeyi günceller. Commit'ten önce `make scrub-check` 0 bulgu ister. Bu skill'i ben çalıştıramam, siz başlatmalısınız.

[Showing results with pagination = offset: 40]
```

### Araç çağrısı: Grep

```
{
 "pattern": "ai-session-export|Skill",
 "path": "~/Desktop/case_study_claude/ai-sessions/2026-11-28-faz-1-6-teslim.md",
 "output_mode": "content",
 "offset": 120,
 "head_limit": 60
}
```

#### Araç sonucu

```
39440:[Omitted long matching line]
39501:147:| `phase-close` | Skill; `/phase-close <faz>` ile kullan
39502:148:| `verify` | Skill; `/verify` ile kullanıcı çağırı
39509:147	| `phase-close` | Skill; `/phase-close <faz>` ile kullanıcı çağırır | Kanıt toplar (`make verify` dahil), denetim çalıştırır, §8 kaydı ve Durum taslağı; commit, temiz klon kontrolü, tag ve push onayla | Kayıt ve tag oluşur; temiz klon kontrolü tag'lenen commit'te geçer | Bekliyor: ilk koşu Faz 3 kapanışında (`/phase-close 3`) |
39510:[Omitted long matching line]
39551: "command": "(cd backend && go run ./cmd/docscheck .. && go test -count=1 -run 'TestDocsMentionOnlyExistingMakeTargets|TestAgentFrontmatter|TestSkillFrontmatter' ./internal/policy/ 2>&1 | tail -1); git add -A && git status --short && git diff --cached --shortstat",
39587:İkinci commit yalnızca dokümanları içeriyor: §8 kayıtları, durum sütunu ve CLAUDE.md'deki araç satırları. Skill gereği commit için ayrıca onayınızı istiyorum.
40989:| `ai-session-export` | Skill; `/ai-session-export <faz> <konu>` ile kullanıcı çağırır | Ham dışa aktarımı temizler, `ai-sessions/`'a ekler, listeyi günceller | `make scrub-check` 0 bulgu | Bekliyor: ilk koşu ilk dışa aktarımla, Faz 3 kapanışında |
40990:| `phase-close` | Skill; `/phase-close <faz>` ile kullanıcı çağırır | Kanıt toplar (`make verify` dahil), denetim çalıştırır, §8 kaydı ve Durum taslağı; commit, temiz klon kontrolü, tag ve push onayla | Kayıt ve tag oluşur; temiz klon kontrolü tag'lenen commit'te geçer | 2026-11-29: ilk koşu Faz 3 kapanışı; kanıtlar ve durumlar requirements.md §8'de |
40991:[Omitted long matching line]
41013:- Projedeki her skill `disable-model-invocation: true` taşır (`TestSkillFrontmatter`). Claude Code, Claude'un çağırabildiği `verify` adlı bir skill bulursa Claude'a her commit'ten önce onu çalıştırmasını söyler. Burada bu davranış bilerek kapalıdır: doğrulama yığını başlatır ve dakikalar sürer; commit'lerde lint ve testi commit-gate koşar.
41027:<tools-used-before-summary>Agent, Artifact, AskUserQuestion, Bash, Edit, ExitPlanMode, Glob, Grep, ListAgents, Read, SendMessage, Skill, SubagentHandback, TaskStop, ToolSearch, WebFetch, WebSearch, Write, mcp__Claude_Browser__browser_batch, mcp__Claude_Browser__computer, mcp__Claude_Browser__javascript_tool, mcp__Claude_Browser__tabs_close, mcp__Claude_Browser__tabs_context, mcp__ccd_turn__update_plan, mcp__ccd_turn__wrap_up</tools-used-before-summary>
41065:   - **Skills and subagents:**
41066:     - Skill frontmatter fields include name, description, disable-model-invocation, allowed-tools (per-turn grant), argument-hint, among others.
41134:     - Değişiklik tarifleri, Testler, AI araçları table (env deny rules, bash-guard, commit-gate, ai-session-export, phase-close, verify, requirements-auditor, code-reviewer), Gizli bilgi katmanları (D18) with known limits.
41163:   - **Tagger email leak:** `git show faz-3 --stat` printed the tagger email into the transcript. I told the user that ai-session-export masks the git config email and that scrub catches it.
41185:   - "Her fazın sonunda aynı doğrulamayı elle istemek yerine bunu /verify adlı bir proje skill'i yapalım. Sırayla şunları yapsın ve sonucu kısa bir tabloyla raporlasın: make lint, make test, docker compose up -d sonrası servislerin health durumu ve örnek brief'le API seviyesindeki smoke test (henüz yoksa o adımı "yok" diye raporlasın). Bir adım başarısız olursa dursun ve hatayı göstersin. Skill formatını dokümandan doğrula."
41535:.claude/skills/ai-session-export/SKILL.md  .claude/skills/phase-close/SKILL.md
41737:| `ai-session-export` | Skill; yalnızca kullanıcı çağırır | Ham export'u `ai-sessions/.raw/`'dan alır, `YYYY-MM-DD-faz-N-konu.md` olarak adlandırır. Yerel yol, kullanıcı adı ve e-posta değerleri çalışma anında `$HOME`, `whoami` ve `git config`'ten okunur; repoya kişisel değer yazılmaz. Ardından maskeli `make scrub-check` çalışır ve README listesine satır eklenir | Mevcut export'larla 0 bulgu |
41738:| `phase-close` | Skill; yalnızca kullanıcı çağırır | `make lint test smoke` ve temiz klon kontrolü; auditor'a devreder; §8 faz kaydı taslağını hazırlar ("tamam" yalnızca test ya da komut kanıtıyla); dışa aktarılacak oturumları listeler. Commit, `faz-N` tag'i ve push'u önce size sorar | Faz 2'yi ve Faz 3'ü kapatmak |
41888:   - Dışa aktarılacak oturumların listesi (`ai-session-export`).
42737:307	- **AI araçları (R48b):** `.env` izin kuralları; bash-guard ve commit-gate hook'ları; ai-session-export, phase-close ve verify skill'leri; requirements-auditor ve code-reviewer subagent'ları.
42786:356	| **R48** | kısmi | (a): CLAUDE.md, docs-check. (b): hook'lar canlı denendi ve testli; requirements-auditor iki koşu; `/verify` ilk koşu (lint 17 sn, test 14 sn, stack 3 sn); phase-close ilk koşu (bu kayıt). ai-session-export koşmadı; code-reviewer'ın ilk koşusu Faz 4 kapanışında. |
42794:364	- R50: Faz 1–3 oturum kayıtları `ai-sessions/`'a eklenmedi; ai-session-export hiç koşmadı.
43211:### Araç çağrısı: Skill
43291:| Files API / Skills | `client.beta.files.*` / `client.beta.skills.*` with beta `files-api-2025-04-14` / `skills-2025-10-02` | Out of beta: `client.files.*` / `client.skills.*`, no beta header. In current SDKs `client.beta.files` / `client.beta.skills` have breaking shape changes from previous versions, matching the stable namespaces - migrate per `shared/live-sources.md` -> Files API / Skills Guide. |
43365:| Long-running multi-turn agent with file mounts  | Agent           | **Managed Agents**        | Per-session containers, SSE event stream, Skills + MCP       |
43382:| 3 | **Managed Agents** (REST, beta) | Agent config + your tool results | Anthropic supplies the harness **and** hosts a per-session sandbox (**harness + deployment**) | Anthropic-hosted sandbox (bash, files, code exec) + Skills/MCP + your tools | Default: Anthropic runs the loop *and* hosts the per-session workspace; persisted/versioned configs; long-running sessions |
43684:**Beta headers:** `managed-agents-2026-04-01` - the SDK sets this automatically for all `client.beta.{agents,environments,sessions,vaults,deployments,deployment_runs}.*` calls. Memory stores use `agent-memory-2026-07-22` instead, which the SDK sets on `client.beta.memory_stores.*` calls; sending both headers on a memory store request returns a 400. Files API and Skills API are out of beta - no beta header needed (see the API Drift table above for the migration guides).
43867:- **Agent Skills != Managed Agents.** To have Claude generate a `.pptx`/`.xlsx`/etc. via Agent Skills, call `client.beta.messages.create` with `container={"skills": [...]}`, the `code_execution_20260521` tool, and the `code-execution-2025-08-25` beta (Skills is out of beta - no `skills-2025-10-02` header needed). Do not use `client.beta.agents` / `sessions` / `environments` here - those are the Managed Agents surface, not Agent Skills.
53492:### Araç çağrısı: Skill
55692:| `ai-session-export` | Skill; `/ai-session-export <faz> <konu>` ile kullanıcı çağırır | Ham dışa aktarımı temizler, `ai-sessions/`'a ekler, listeyi günceller | `make scrub-check` 0 bulgu | Bekliyor: ilk koşu ilk dışa aktarımla, Faz 3 kapanışında |
55693:| `phase-close` | Skill; `/phase-close <faz>` ile kullanıcı çağırır | Kanıt toplar (`make verify` dahil), denetim çalıştırır, §8 kaydı ve Durum taslağı; commit, temiz klon kontrolü, tag ve push onayla | Kayıt ve tag oluşur; temiz klon kontrolü tag'lenen commit'te geçer | 2026-11-29: ilk koşu Faz 3 kapanışı; kanıtlar ve durumlar requirements.md §8'de |
55694:[Omitted long matching line]
55716:- Projedeki her skill `disable-model-invocation: true` taşır (`TestSkillFrontmatter`). Claude Code, Claude'un çağırabildiği `verify` adlı bir skill bulursa Claude'a her commit'ten önce onu çalıştırmasını söyler. Burada bu davranış bilerek kapalıdır: doğrulama yığını başlatır ve dakikalar sürer; commit'lerde lint ve testi commit-gate koşar.
55731:<tools-used-before-summary>Agent, Artifact, AskUserQuestion, Bash, Edit, ExitPlanMode, Glob, Grep, ListAgents, Read, SendMessage, Skill, SubagentHandback, TaskStop, ToolSearch, WebFetch, WebSearch, Write, mcp__Claude_Browser__browser_batch, mcp__Claude_Browser__computer, mcp__Claude_Browser__javascript_tool, mcp__Claude_Browser__read_page, mcp__Claude_Browser__tabs_close, mcp__Claude_Browser__tabs_context, mcp__ccd_turn__update_plan, mcp__ccd_turn__wrap_up</tools-used-before-summary>
57024:| Files API / Skills | `client.beta.files.*` / `client.beta.skills.*` with beta `files-api-2025-04-14` / `skills-2025-10-02` | Out of beta: `client.files.*` / `client.skills.*`, no beta header. In current SDKs `client.beta.files` / `client.beta.skills` have breaking shape changes from previous versions, matching the stable namespaces - migrate per `shared/live-sources.md` -> Files API / Skills Guide. |
57098:| Long-running multi-turn agent with file mounts  | Agent           | **Managed Agents**        | Per-session containers, SSE event stream, Skills + MCP       |
57136:   - Dışa aktarılacak oturumların listesi (`ai-session-export`).
73317:| `ai-session-export` | Skill; `/ai-session-export <faz> <konu>` ile kullanıcı çağırır | Ham dışa aktarımı temizler, `ai-sessions/`'a ekler, listeyi günceller | `make scrub-check` 0 bulgu | Bekliyor: ilk koşu ilk dışa aktarımla, Faz 3 kapanışında |
73318:| `phase-close` | Skill; `/phase-close <faz>` ile kullanıcı çağırır | Kanıt toplar (`make verify` dahil), denetim çalıştırır, §8 kaydı ve Durum taslağı; commit, temiz klon kontrolü, tag ve push onayla | Kayıt ve tag oluşur; temiz klon kontrolü tag'lenen commit'te geçer | 2026-11-29: ilk koşu Faz 3 kapanışı; kanıtlar ve durumlar requirements.md §8'de |
73319:[Omitted long matching line]
73341:- Projedeki her skill `disable-model-invocation: true` taşır (`TestSkillFrontmatter`). Claude Code, Claude'un çağırabildiği `verify` adlı bir skill bulursa Claude'a her commit'ten önce onu çalıştırmasını söyler. Burada bu davranış bilerek kapalıdır: doğrulama yığını başlatır ve dakikalar sürer; commit'lerde lint ve testi commit-gate koşar.
73356:[Omitted long matching line]
75082:| Files API / Skills | `client.beta.files.*` / `client.beta.skills.*` with beta `files-api-2025-04-14` / `skills-2025-10-02` | Out of beta: `client.files.*` / `client.skills.*`, no beta header. In current SDKs `client.beta.files` / `client.beta.skills` have breaking shape changes from previous versions, matching the stable namespaces - migrate per `shared/live-sources.md` -> Files API / Skills Guide. |
75156:| Long-running multi-turn agent with file mounts  | Agent           | **Managed Agents**        | Per-session containers, SSE event stream, Skills + MCP       |
75194:   - Dışa aktarılacak oturumların listesi (`ai-session-export`).
92524:| `ai-session-export` | Skill; `/ai-session-export <faz> <konu>` ile kullanıcı çağırır | Ham dışa aktarımı temizler, `ai-sessions/`'a ekler, listeyi günceller | `make scrub-check` 0 bulgu | Bekliyor: ilk koşu ilk dışa aktarımla, Faz 3 kapanışında |
92525:| `phase-close` | Skill; `/phase-close <faz>` ile kullanıcı çağırır | Kanıt toplar (`make verify` dahil), denetim çalıştırır, §8 kaydı ve Durum taslağı; commit, temiz klon kontrolü, tag ve push onayla | Kayıt ve tag oluşur; temiz klon kontrolü tag'lenen commit'te geçer | 2026-11-29: ilk koşu Faz 3 kapanışı; kanıtlar ve durumlar requirements.md §8'de |
92526:[Omitted long matching line]
92548:- Projedeki her skill `disable-model-invocation: true` taşır (`TestSkillFrontmatter`). Claude Code, Claude'un çağırabildiği `verify` adlı bir skill bulursa Claude'a her commit'ten önce onu çalıştırmasını söyler. Burada bu davranış bilerek kapalıdır: doğrulama yığını başlatır ve dakikalar sürer; commit'lerde lint ve testi commit-gate koşar.
92563:[Omitted long matching line]
94663:| Files API / Skills | `client.beta.files.*` / `client.beta.skills.*` with beta `files-api-2025-04-14` / `skills-2025-10-02` | Out of beta: `client.files.*` / `client.skills.*`, no beta header. In current SDKs `client.beta.files` / `client.beta.skills` have breaking shape changes from previous versions, matching the stable namespaces - migrate per `shared/live-sources.md` -> Files API / Skills Guide. |
94737:| Long-running multi-turn agent with file mounts  | Agent           | **Managed Agents**        | Per-session containers, SSE event stream, Skills + MCP       |
94775:   - Dışa aktarılacak oturumların listesi (`ai-session-export`).
104555:CLAUDE.md:199:| `verify` | Skill; `/verify` ile kullanıcı çağırır; Claude Code'un yerleşik `/verify`'ının yerine geçer | Faz sonu doğrulaması: `make lint`, `make test`, yığın (`make up`, her servisin healt
109484:   - Dışa aktarılacak oturumların listesi (`ai-session-export`).
109502:Faz 4 kapanışına başlıyorum. Skill'in adımları sırayla: kapsam, kanıt, bağımsız denetim, taslaklar, sonra her biri ayrı onayla commit, temiz klon kontrolü, tag ve push. Önce kapsamı okuyorum: §8'deki önceki kayıtlar, R tablosunun durum biçimi, önceki faz tag'i.
109621:- **AI araçları (R48b):** `.env` izin kuralları; bash-guard ve commit-gate hook'ları; ai-session-export, phase-close ve verify skill'leri; requirements-auditor ve code-reviewer subagent'ları.
109670:| **R48** | kısmi | (a): CLAUDE.md, docs-check. (b): hook'lar canlı denendi ve testli; requirements-auditor iki koşu; `/verify` ilk koşu (lint 17 sn, test 14 sn, stack 3 sn); phase-close ilk koşu (bu kayıt). ai-session-export koşmadı; code-reviewer'ın ilk koşusu Faz 4 kapanışında. |

[Showing results with pagination = limit: 60, offset: 120]
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/.claude/skills/ai-session-export/SKILL.md"
}
```

#### Araç sonucu

````
1	---
2	name: ai-session-export
3	description: Bir Claude oturum dışa aktarımını temizleyip ai-sessions/ klasörüne ekler ve listeyi günceller (R50). Kullanıcı /export çıktısını ai-sessions/.raw/ altına koyduktan sonra çağırır.
4	disable-model-invocation: true
5	argument-hint: <faz numarası> <kısa konu>
6	---
7	
8	# ai-session-export
9	
10	Amaç: Case teslimindeki `ai-sessions/` klasörüne, API key, şifre ve kişisel bilgi içermeyen oturum kayıtları eklemek (R50a, R50b, R50d).
11	
12	## Adımlar
13	
14	1. `ai-sessions/.raw/` altındaki dosyaları listele. Bu klasör git dışıdır. Dosya yoksa kullanıcıdan Claude Code'da `/export` çıktısını (ya da claude.ai paylaşım linkini içeren bir not dosyasını) oraya koymasını iste ve dur.
15	2. Hedef adı belirle: `ai-sessions/YYYY-MM-DD-faz-N-konu.md`. Faz ve konu argümanlardan gelir; tarih oturumun tarihidir. Konu küçük harf, Türkçe karaktersiz ve tirelidir.
16	3. Kişisel değerleri **çalışma anında** oku ve değiştir. Bu değerleri sohbete, dosyaya ya da repoya yazma:
17	
18	   ```bash
19	   python3 - ai-sessions/.raw/KAYNAK.md ai-sessions/HEDEF.md <<'PY'
20	   import os, pathlib, subprocess, sys
21	   src, dst = sys.argv[1], sys.argv[2]
22	   text = pathlib.Path(src).read_text(encoding="utf-8")
23	   def run(*cmd):
24	       return subprocess.run(cmd, capture_output=True, text=True).stdout.strip()
25	   for value, placeholder in [
26	       (os.path.expanduser("~"), "~"),
27	       (run("git", "config", "user.email"), "<e-posta>"),
28	       (run("git", "config", "user.name"), "<git-kullanici>"),
29	       (run("whoami"), "<kullanici>"),
30	   ]:
31	       if len(value) > 2:
32	           text = text.replace(value, placeholder)
33	   pathlib.Path(dst).write_text(text, encoding="utf-8")
34	   print("written", dst)
35	   PY
36	   ```
37	
38	4. `make scrub-check` çalıştır. Bulgular maskelenmiş gelir (dosya:satır, kural).
39	   - Gerçek bir gizli bilgi ya da kişisel veriyse ilgili satırı hedef dosyada `<redacted>` ile değiştir.
40	   - Proje yer tutucusuysa (ör. `demo-only-` ile başlayan değer) ve yine de yakalandıysa, scrub kuralını düzeltmeyi kullanıcıya öner.
41	   - 0 bulgu olana kadar tekrarla.
42	5. `ai-sessions/README.md` tablosuna bir satır ekle: sıra, faz, tarih, araç (Claude Code ya da claude.ai), dosya bağlantısı, kısa not.
43	6. Ham dosyayı silme ve commit yapma; ikisi de kullanıcının kararıdır.
44	
45	## Doğrulama
46	
47	- `make scrub-check` → `scrub: 0 findings`.
48	- README tablosunda yeni satır var; bağlantı dosyayı açıyor.
49	- `git status` ham dosyayı göstermiyor (`.raw/` git dışı).
50	
````

### Araç çağrısı: Grep

```
{
 "pattern": "(?i)\\benes\\b",
 "path": "~/Desktop/case_study_claude/ai-sessions",
 "output_mode": "count",
 "glob": "!.raw/**"
}
```

#### Araç sonucu

```
ai-sessions/2026-11-28-faz-1-6-teslim.md:5
ai-sessions/subagents/2026-11-30-15-plan-a388137d.md:1
ai-sessions/subagents/2026-11-30-18-explore-a6c73f67.md:1
ai-sessions/subagents/2026-11-30-20-plan-add16ede.md:1

Found 8 total occurrences across 4 files.
```

### Araç çağrısı: Grep

```
{
 "pattern": "(?i)<redacted>",
 "path": "~/Desktop/case_study_claude",
 "output_mode": "files_with_matches",
 "glob": "!ai-sessions/**"
}
```

#### Araç sonucu

```
Found 1 file
README.md
```

### Araç çağrısı: Grep

```
{
 "pattern": "(?i)\\benes\\b",
 "path": "~/Desktop/case_study_claude/ai-sessions/subagents",
 "output_mode": "content"
}
```

#### Araç sonucu

```
ai-sessions/subagents/2026-11-30-15-plan-a388137d.md:8436:merhaba-<redacted>-n-g-r-memiz-glittery-engelbart-of-e38132fe-a2ba-418f-86fe-929c90654166.md
ai-sessions/subagents/2026-11-30-18-explore-a6c73f67.md:811:-rw-r--r--@  1 <kullanici>  staff  21774 Nov 28 15:08 merhaba-<redacted>-n-g-r-memiz-glittery-engelbart-of-e38132fe-a2ba-418f-86fe-929c90654166.md
ai-sessions/subagents/2026-11-30-20-plan-add16ede.md:1972:-rw-r--r--@  1 <kullanici>  staff  21774 Nov 28 15:08 merhaba-<redacted>-n-g-r-memiz-glittery-engelbart-of-e38132fe-a2ba-418f-86fe-929c90654166.md
```

### Araç çağrısı: Glob

```
{
 "pattern": "scripts/*",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
scripts/clean-clone-check.sh
scripts/secrets-scan.sh
scripts/scale-check.sh
scripts/smoke-live.sh
scripts/smoke.sh
scripts/api-smoke.sh
scripts/image-scan.sh
scripts/chaos.sh
scripts/send-check.sh
scripts/verify.sh
scripts/e2e.sh
```

### Araç çağrısı: Glob

```
{
 "pattern": "docs/img/*",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
docs/img/01-yeni-kampanya.png
docs/img/02-kitle.png
docs/img/03-icerik.png
docs/img/04-onay.png
docs/img/05-gonderim.png
docs/img/06-telefon-kampanya.png
docs/img/07-telefon-liste.png
```

### Araç çağrısı: Grep

```
{
 "pattern": "\"scc/internal/(\\w+)\"",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content",
 "glob": "{llm,dispatch,content,segment,jsonx,textx,provider,campaign}/*[!_][!t][!e][!s][!t].go",
 "-o": true
}
```

#### Araç sonucu

```
backend/internal/campaign/approve.go:16:"scc/internal/apperr"
backend/internal/campaign/approve.go:17:"scc/internal/content"
backend/internal/campaign/approve.go:18:"scc/internal/dispatch"
backend/internal/campaign/approve.go:19:"scc/internal/ids"
backend/internal/campaign/approve.go:20:"scc/internal/jsonx"
backend/internal/campaign/approve.go:21:"scc/internal/segment"
backend/internal/campaign/approve.go:22:"scc/internal/textx"
backend/internal/campaign/expand.go:11:"scc/internal/dispatch"
backend/internal/campaign/generate.go:12:"scc/internal/apperr"
backend/internal/campaign/generate.go:13:"scc/internal/ids"
backend/internal/campaign/generate.go:14:"scc/internal/jsonx"
backend/internal/campaign/generate.go:15:"scc/internal/llm"
backend/internal/campaign/generate.go:16:"scc/internal/metrics"
backend/internal/campaign/generate.go:17:"scc/internal/segment"
backend/internal/campaign/llmcalls.go:11:"scc/internal/apperr"
backend/internal/campaign/schedule.go:12:"scc/internal/apperr"
backend/internal/campaign/schedule.go:13:"scc/internal/ids"
backend/internal/campaign/schedule.go:14:"scc/internal/segment"
backend/internal/campaign/service.go:17:"scc/internal/apperr"
backend/internal/campaign/service.go:18:"scc/internal/content"
backend/internal/campaign/service.go:19:"scc/internal/ids"
backend/internal/campaign/service.go:20:"scc/internal/jsonx"
backend/internal/campaign/service.go:21:"scc/internal/llm"
backend/internal/campaign/service.go:22:"scc/internal/metrics"
backend/internal/campaign/service.go:23:"scc/internal/segment"
backend/internal/campaign/service.go:24:"scc/internal/textx"
backend/internal/content/message.go:6:"scc/internal/textx"
backend/internal/content/render.go:9:"scc/internal/textx"
backend/internal/content/template.go:8:"scc/internal/textx"
backend/internal/content/warnings.go:8:"scc/internal/textx"
backend/internal/dispatch/classify.go:8:"scc/internal/provider"
backend/internal/dispatch/classify.go:9:"scc/internal/textx"
backend/internal/dispatch/dispatcher.go:14:"scc/internal/ids"
backend/internal/dispatch/dispatcher.go:15:"scc/internal/logx"
backend/internal/dispatch/dispatcher.go:16:"scc/internal/metrics"
backend/internal/dispatch/dispatcher.go:17:"scc/internal/provider"
backend/internal/dispatch/prepare.go:11:"scc/internal/content"
backend/internal/dispatch/prepare.go:12:"scc/internal/segment"
backend/internal/dispatch/resolve.go:6:"scc/internal/provider"
backend/internal/llm/runner.go:15:"scc/internal/httpx"
backend/internal/llm/runner.go:16:"scc/internal/ids"
backend/internal/llm/runner.go:17:"scc/internal/jsonx"
backend/internal/llm/runner.go:18:"scc/internal/textx"
backend/internal/segment/validate.go:11:"scc/internal/jsonx"
backend/internal/segment/validate.go:12:"scc/internal/textx"
```

### Araç çağrısı: Grep

```
{
 "pattern": "210 web|215 web|web testi",
 "path": "~/Desktop/case_study_claude",
 "output_mode": "content",
 "glob": "{README.md,docs/*.md,DECISIONS.md}"
}
```

#### Araç sonucu

```
README.md:248:- `make verify` 5/5 geçti; `make test` üç ardışık koşuda yeşil (30 Go paketi, 210 web testi).
docs/requirements.md:330:| `make test`, üç ardışık koşu | 13, 12, 12 sn; üçü de exit 0, her birinde 14 Go paketi ve 3 web testi (R43e, R43f) |
docs/requirements.md:410:| `make test`, üç ardışık koşu | 85, 83, 88 sn; üçü de exit 0, her birinde 30 Go paketi ve 109 web testi (R43e, R43f) |
docs/requirements.md:421:| `scripts/clean-clone-check.sh` (arm64, `f7dcfd7`) | exit 0, 97 sn: `.env`'siz up, port 8099 (`WEB_PORT`), smoke 12/12 (6/6 healthy, migrate-seed 0, postgres'in host portu yok), yeniden başlatmada seed aynı (5.000 kullanıcı, 10.790 olay), klonda `make test`: 30 Go paketi ve 109 web testi (R42a, R42d, R42f, R49c) |
docs/requirements.md:539:| `make test`, üç ardışık koşu | 127 (verify içinde), 158, 147 sn; üçü de exit 0, her birinde 30 Go paketi ve 210 web testi (R43e, R43f) |
docs/requirements.md:557:| `scripts/clean-clone-check.sh` (arm64, `db1edd7`) | exit 0, 144 sn: `.env`'siz up, smoke 13/13 (6/6 healthy, migrate-seed 0, postgres'in host portu yok, root süreç yok), ikinci up'ta seed yeniden yüklenmedi, klonda `make test`: 30 Go paketi ve 210 web testi (R42a, R42d, R49c) |
docs/requirements.md:630:| `make lint`, `make test`, `make docs-check`, `make scrub-check` (`2973c4c`) | exit 0; 30 Go paketi ve 215 web testi; D32'nin policy testleri ilk koşuda kanıtsız iki §8 satırı buldu (R19, R43), düzeltildi |
docs/requirements.md:632:| Temiz klon (R49c), elle | GitHub'daki master boş klasöre klonlandı (`2973c4c`, `.env` yok). Proje adı yerel veri volume'una dokunmamak için `-p scc-fresh`, başka ayar yok. `docker compose up`: altı servis healthy, web `/healthz` 200, `/api/meta` yanıt veriyor. Klonda `make test`: exit 0, 150 sn, 30 Go paketi ve 215 web testi |
```

### Araç çağrısı: Grep

```
{
 "pattern": "20 ms|R14a",
 "path": "~/Desktop/case_study_claude/docs/requirements.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
399:| R14a: ölçüm önce üretim derlemesine taşındı, CI'da tutmadı; ardından asenkron genişletme ve gönderde dondurulan kitle | D24, D8, D1, D0 revizyonları |
409:| api-smoke v4 (verify içinde) | 41 kontrol, 0 FAIL. Örnek brief: kural ve sayılar referans SQL'le aynı (SMS 192, e-posta 215), içerik akışı tamponsuz (ilk bayt 0,009 sn, son 4,35 sn), R12 senaryoları, onay, gönder, `completed`. Demo brief: dashboard kanal başına en çok 89 istek/sn gösterdi (sınır 90). Bütün seed'e gönder 15 ms (R14a). Üç kampanyada send-check: gönderildi = sağlayıcının kabulü, çift 0, sağlayıcının kendi 429'u 0 |
413:| GitHub Actions (ubuntu-24.04, amd64) | 46390430250, 46410089334, 46469769205, 46476395565: dört iş success. Kırmızı koşular ve nedenleri: 46449519746 (R14a, `-race` altında 851 ms), 46453504963 (R14a, CI'ın üretim derlemesinde 1.148 ms), 46466650813 (worker testlerinde 300 ms'lik sağlayıcı zaman aşımı); düzeltmeleri D24 ve `c0e1a98` |
414:| R14a ölçümleri | Senkron gönder: yerel 343–368 ms, CI'da `-race` 851 ms, CI üretim derlemesi 1.148 ms. Asenkron gönder: yerel 13–15 ms, CI üretim derlemesi 21 ms |
548:| api-smoke (CI, aynı koşu) | Örnek, demo ve bütün seed kampanyalarında send-check geçti; bütün seed'e (7.035 mesaj) gönder 17 ms (R14a); smoke-live mock'a karşı geçti (R28f) |
```

### Araç çağrısı: Grep

```
{
 "pattern": "\"scc/internal/(campaign|api|worker|dispatch|llm|live|idem)\"",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content",
 "glob": "!*_test.go"
}
```

#### Araç sonucu

```
backend/internal/api/api.go:16:	"scc/internal/campaign"
backend/internal/api/api.go:18:	"scc/internal/live"
backend/internal/api/api.go:19:	"scc/internal/llm"
backend/internal/api/campaigns.go:16:	"scc/internal/campaign"
backend/internal/api/campaigns.go:18:	"scc/internal/idem"
backend/internal/api/campaigns.go:21:	"scc/internal/live"
backend/internal/api/content.go:14:	"scc/internal/campaign"
backend/internal/api/content.go:17:	"scc/internal/llm"
backend/internal/api/ratelimit.go:13:	"scc/internal/llm"
backend/internal/api/schedule.go:10:	"scc/internal/idem"
backend/internal/campaign/approve.go:18:	"scc/internal/dispatch"
backend/internal/campaign/content.go:19:	"scc/internal/llm"
backend/internal/campaign/expand.go:11:	"scc/internal/dispatch"
backend/internal/campaign/generate.go:15:	"scc/internal/llm"
backend/internal/campaign/repo.go:15:	"scc/internal/llm"
backend/internal/campaign/service.go:21:	"scc/internal/llm"
backend/internal/mockllm/mockllm.go:28:	"scc/internal/llm"
backend/internal/testkit/full.go:16:	"scc/internal/api"
backend/internal/testkit/full.go:17:	"scc/internal/campaign"
backend/internal/testkit/full.go:18:	"scc/internal/dispatch"
backend/internal/testkit/full.go:23:	"scc/internal/worker"
backend/internal/testkit/send.go:17:	"scc/internal/campaign"
backend/internal/testkit/stack.go:15:	"scc/internal/api"
backend/internal/testkit/stack.go:16:	"scc/internal/campaign"
backend/internal/testkit/stack.go:18:	"scc/internal/llm"
backend/internal/worker/run.go:11:	"scc/internal/campaign"
backend/internal/worker/run.go:12:	"scc/internal/dispatch"
backend/internal/worker/run.go:13:	"scc/internal/idem"
backend/internal/worker/worker.go:15:	"scc/internal/dispatch"
```

### Araç çağrısı: Grep

```
{
 "pattern": "func Test\\w*(Import|Depend|Layer)\\w*",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/seed/generate_test.go:33:func TestUsersDoNotDependOnCount(t *testing.T) {
```

### Araç çağrısı: Grep

```
{
 "pattern": "func (TestDocsMentionOnlyExistingMakeTargets|TestEnvExample\\w*|Test\\w*EnvExample\\w*|TestAgentFrontmatter|TestSkillFrontmatter|TestBashGuard|TestCommitGate|TestVerifyScript|TestVerifySkill|TestCodeReviewerChecklist|TestScrub\\w*)\\(",
 "path": "~/Desktop/case_study_claude/backend",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/policy/agents_test.go:29:func TestAgentFrontmatter(t *testing.T) {
backend/internal/policy/agents_test.go:92:func TestCodeReviewerChecklist(t *testing.T) {
backend/internal/policy/bashguard_test.go:46:func TestBashGuard(t *testing.T) {
backend/internal/policy/commitgate_test.go:19:func TestCommitGate(t *testing.T) {
backend/internal/policy/docs_test.go:18:func TestDocsMentionOnlyExistingMakeTargets(t *testing.T) {
backend/internal/policy/skills_test.go:28:func TestSkillFrontmatter(t *testing.T) {
backend/internal/policy/skills_test.go:80:func TestVerifySkill(t *testing.T) {
backend/internal/policy/verify_test.go:15:func TestVerifyScript(t *testing.T) {
```

### Araç çağrısı: Grep

```
{
 "pattern": "env\\.example",
 "path": "~/Desktop/case_study_claude/backend/internal/policy",
 "output_mode": "content",
 "-B": 3,
 "head_limit": 20
}
```

#### Araç sonucu

```
backend/internal/policy/bashguard_test.go-65-		{"docker compose --env-file .env up", "names a .env file"},
backend/internal/policy/bashguard_test.go-66-		{"cat .*", "can expand to .env"},
backend/internal/policy/bashguard_test.go-67-		{"tail .e*", "can expand to .env"},
backend/internal/policy/bashguard_test.go:68:		{"cat .env.example", ""},
backend/internal/policy/bashguard_test.go:69:		{"diff .env.example compose.yaml", ""},
--
backend/internal/policy/commitgate_test.go-49-		{".env in the command", bash(`git add -f .env && git commit -m "add env"`), true, "names a .env file"},
backend/internal/policy/commitgate_test.go-50-		{".env.local in the command", bash(`git add .env.local && git commit -m "add env"`), true, "names a .env file"},
backend/internal/policy/commitgate_test.go-51-		{"--no-verify stops before the slow checks", bash(`git commit --no-verify -m "skip"`), true, "--no-verify skips"},
backend/internal/policy/commitgate_test.go:52:		{".env.example passes the .env check", bash(`git commit -m "docs: update .env.example"`), true, "docs-check"},
--
backend/internal/policy/doc.go-1-// Package policy holds repository policy tests: they read compose files,
backend/internal/policy/doc.go:2:// Dockerfiles, the Makefile, .env.example and the docs, and fail when a rule
--
backend/internal/policy/dockerignore_test.go-24-			}
backend/internal/policy/dockerignore_test.go-25-		}
backend/internal/policy/dockerignore_test.go-26-		for l := range lines {
backend/internal/policy/dockerignore_test.go:27:			if strings.HasPrefix(l, "!") && strings.Contains(l, ".env") && l != "!.env.example" {
--
backend/internal/policy/env_test.go-7-	"scc/internal/config"

[Showing results with pagination = limit: 20]
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/policy/docs_test.go"
}
```

#### Araç sonucu

```
1	package policy_test
2	
3	import (
4		"context"
5		"errors"
6		"net"
7		"os"
8		"path/filepath"
9		"testing"
10		"time"
11	
12		"scc/internal/devtools/docscheck"
13		"scc/internal/devtools/scrub"
14		"scc/internal/testdb"
15	)
16	
17	// R49b: every `make <target>` in the docs exists.
18	func TestDocsMentionOnlyExistingMakeTargets(t *testing.T) {
19		problems, err := docscheck.Check(repoRoot(t))
20		if err != nil {
21			t.Fatal(err)
22		}
23		for _, p := range problems {
24			t.Error(p)
25		}
26	}
27	
28	// R50d: the committed AI session exports are clean.
29	func TestAISessionsAreClean(t *testing.T) {
30		findings, err := scrub.ScanPaths([]string{filepath.Join(repoRoot(t), "ai-sessions")})
31		if err != nil {
32			t.Fatal(err)
33		}
34		for _, f := range findings {
35			t.Error(f)
36		}
37	}
38	
39	// R27b: inside the test sandbox nothing can reach the internet, Anthropic
40	// included. Outside the sandbox this test is skipped.
41	func TestSandboxHasNoEgress(t *testing.T) {
42		if !testdb.Sandbox() {
43			t.Skip("only meaningful inside the offline test sandbox (make test)")
44		}
45		for _, addr := range []string{"api.anthropic.com:443", "1.1.1.1:443"} {
46			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
47			conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", addr)
48			cancel()
49			if err == nil {
50				conn.Close()
51				t.Errorf("connected to %s from the sandbox", addr)
52			}
53		}
54	}
55	
56	// The test image never contains a real .env (Dockerfile ignore allow-list).
57	func TestSandboxHasNoDotEnv(t *testing.T) {
58		if !testdb.Sandbox() {
59			t.Skip("a developer machine may have a .env")
60		}
61		if _, err := os.Stat(filepath.Join(repoRoot(t), ".env")); !errors.Is(err, os.ErrNotExist) {
62			t.Fatalf(".env is present in the test image: %v", err)
63		}
64	}
65	
```

### Araç çağrısı: Grep

```
{
 "pattern": "ai-sessions|^!|^\\*",
 "path": "~/Desktop/case_study_claude",
 "glob": "*.dockerignore",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/Dockerfile.dockerignore:3:*
backend/Dockerfile.dockerignore:4:!backend/
backend/Dockerfile.dockerignore:5:!compose.yaml
backend/Dockerfile.dockerignore:6:!compose.test.yaml
backend/Dockerfile.dockerignore:7:!.env.example
backend/Dockerfile.dockerignore:8:!Makefile
backend/Dockerfile.dockerignore:9:!README.md
backend/Dockerfile.dockerignore:10:!CLAUDE.md
backend/Dockerfile.dockerignore:11:!DECISIONS.md
backend/Dockerfile.dockerignore:12:!.gitignore
backend/Dockerfile.dockerignore:13:!docs/
backend/Dockerfile.dockerignore:14:!ai-sessions/
backend/Dockerfile.dockerignore:15:!.claude/
backend/Dockerfile.dockerignore:16:!web/Dockerfile
backend/Dockerfile.dockerignore:17:!web/.dockerignore
backend/Dockerfile.dockerignore:18:!web/package.json
backend/Dockerfile.dockerignore:19:!web/e2e/Dockerfile
backend/Dockerfile.dockerignore:20:!web/e2e/.dockerignore
backend/Dockerfile.dockerignore:21:!.github/
backend/Dockerfile.dockerignore:22:!.githooks/
backend/Dockerfile.dockerignore:23:!scripts/
backend/Dockerfile.dockerignore:24:!web/nginx/
backend/Dockerfile.dockerignore:25:!web/src/shared/
backend/Dockerfile.dockerignore:26:!web/src/i18n/
backend/Dockerfile.dockerignore:28:**/.env
backend/Dockerfile.dockerignore:29:ai-sessions/.raw/
backend/Dockerfile.dockerignore:32:**/.DS_Store
web/.dockerignore:7:*.log
web/.dockerignore:15:**/.env
web/.dockerignore:16:**/.env.*
web/e2e/.dockerignore:8:**/.env
web/e2e/.dockerignore:9:**/.env.*
```

### Araç çağrısı: Grep

```
{
 "pattern": "^func Test",
 "path": "~/Desktop/case_study_claude/backend/internal/policy/env_test.go",
 "output_mode": "content"
}
```

#### Araç sonucu

```
14:func TestEnvParity(t *testing.T) {
```

### Araç çağrısı: Grep

```
{
 "pattern": "docs-check|secrets-scan|scrub",
 "path": "~/Desktop/case_study_claude/.github/workflows/ci.yml",
 "output_mode": "content"
}
```

#### Araç sonucu

```
134:        run: make secrets-scan
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/scripts/secrets-scan.sh"
}
```

#### Araç sonucu

```
1	#!/bin/sh
2	# Secret scan with gitleaks (R51b, D18): the whole git history, and every file
3	# that could be committed now (tracked, or untracked and not ignored),
4	# ai-sessions/ included. Ignored files such as .env are never read. Findings
5	# are redacted. Needs only Docker. Used by `make secrets-scan` and the CI.
6	set -eu
7	
8	image=ghcr.io/gitleaks/gitleaks:v8.30.1@sha256:c00b6bd0aeb3071cbcb79009cb16a60dd9e0a7c60e2be9ab65d25e6bc8abbb7f
9	
10	root=$(git rev-parse --show-toplevel)
11	cd "$root"
12	work=$(mktemp -d)
13	trap 'rm -rf "$work"' EXIT INT TERM
14	
15	echo "== gitleaks: git history ($(git rev-list --count --all) commits)"
16	docker run --rm --network none -v "$root:/repo:ro" "$image" \
17		git /repo --redact --no-banner --no-color --verbose
18	
19	echo "== gitleaks: files that could be committed (tracked and untracked, not ignored)"
20	git ls-files -z -c -o --exclude-standard |
21		xargs -0 sh -c 'for f do [ -f "$f" ] && printf "%s\0" "$f"; done; exit 0' sh |
22		tar -c -f - --null -T - | tar -x -f - -C "$work"
23	echo "$(find "$work" -type f | wc -l | tr -d ' ') files"
24	docker run --rm --network none -v "$work:/scan:ro" "$image" \
25		dir /scan --redact --no-banner --no-color --verbose
26	
```

### Araç çağrısı: Grep

```
{
 "pattern": "rev-list|log --all|--diff-filter",
 "path": "~/Desktop/case_study_claude",
 "glob": "{scripts/**,backend/internal/policy/**,.github/**,Makefile,.githooks/**,.claude/**}",
 "output_mode": "content"
}
```

#### Araç sonucu

```
.githooks/pre-commit:24:git diff --cached --name-only -z --diff-filter=ACMR | xargs -0 git checkout-index -f --prefix="$work/" --
scripts/secrets-scan.sh:15:echo "== gitleaks: git history ($(git rev-list --count --all) commits)"
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/.gitignore"
}
```

#### Araç sonucu

```
1	# Secrets: never commit real environment files
2	.env
3	.env.*
4	!.env.example
5	
6	# Local Claude Code settings (machine-specific permissions)
7	.claude/settings.local.json
8	
9	# OS
10	.DS_Store
11	Thumbs.db
12	
13	# Editors
14	.idea/
15	.vscode/
16	*.swp
17	
18	# Go
19	/bin/
20	*.test
21	coverage.out
22	coverage.html
23	
24	# Node / Vue (Vite)
25	node_modules/
26	dist/
27	.vite/
28	npm-debug.log*
29	
30	# Logs and test output
31	*.log
32	coverage/
33	playwright-report/
34	test-results/
35	e2e-artifacts/
36	
37	# Local caches and raw (unscrubbed) AI session exports
38	.cache/
39	ai-sessions/.raw/
40	
```

### Araç çağrısı: Grep

```
{
 "pattern": "^## |^### Kullanıcı|^# ",
 "path": "~/Desktop/case_study_claude/ai-sessions/2026-11-28-faz-1-6-teslim.md",
 "output_mode": "content",
 "head_limit": 15
}
```

#### Araç sonucu

```
1:# Smart Campaign Composer — Faz 1–6 oturumu (2026-11-28 – 2026-12-01)
5:## Kullanıcı · 2026-11-28 17:41:29
307:## Kullanıcı · 2026-11-28 17:57:56
311:# Building LLM-Powered Applications with Claude
315:## Before You Start
319:## Output Requirement
334:## Defaults
340:## Warning: API Drift - Your Training Prior May Be Stale
354:## Subcommands
372:## Language Detection
412:## Which Surface Should I Use?
465:## Architecture
479:## Current Models (cached: 2026-11-03)
534:## Authentication (Quick Reference)
549:## Thinking & Effort (Quick Reference)

[Showing results with pagination = limit: 15]
```

### Araç çağrısı: Grep

```
{
 "pattern": "^## (Kullanıcı|Claude) · 2026-12-01 (1[6-9]|2\\d)",
 "path": "~/Desktop/case_study_claude/ai-sessions/2026-11-28-faz-1-6-teslim.md",
 "output_mode": "content",
 "head_limit": 10
}
```

#### Araç sonucu

```
196938:## Claude · 2026-12-01 16:00:28
197000:## Claude · 2026-12-01 16:00:37
197025:## Claude · 2026-12-01 16:00:49
197116:## Claude · 2026-12-01 16:00:58
197547:## Claude · 2026-12-01 16:01:42
197566:## Claude · 2026-12-01 16:01:53
198119:## Claude · 2026-12-01 16:02:58
198200:## Claude · 2026-12-01 16:03:33
198788:## Claude · 2026-12-01 16:05:41
198956:## Claude · 2026-12-01 16:06:44

[Showing results with pagination = limit: 10]
```

### Araç çağrısı: Grep

```
{
 "pattern": "attachments/oturum-\\d+",
 "path": "~/Desktop/case_study_claude/ai-sessions/2026-11-28-faz-1-6-teslim.md",
 "output_mode": "count"
}
```

#### Araç sonucu

```
ai-sessions/2026-11-28-faz-1-6-teslim.md:117

Found 117 total occurrences across 1 file.
```

### Araç çağrısı: Glob

```
{
 "pattern": "ai-sessions/attachments/oturum-1[1-9]*",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
ai-sessions/attachments/oturum-116.png
ai-sessions/attachments/oturum-117.png
ai-sessions/attachments/oturum-115.png
ai-sessions/attachments/oturum-114.png
ai-sessions/attachments/oturum-110.jpg
ai-sessions/attachments/oturum-111.jpg
ai-sessions/attachments/oturum-113.jpg
ai-sessions/attachments/oturum-112.jpg
```

### Araç çağrısı: Grep

```
{
 "pattern": "\\(subagents/[^)]+\\.md\\)",
 "path": "~/Desktop/case_study_claude/ai-sessions/2026-11-28-faz-1-6-teslim.md",
 "output_mode": "count"
}
```

#### Araç sonucu

```
ai-sessions/2026-11-28-faz-1-6-teslim.md:55

Found 55 total occurrences across 1 file.
```

### Araç çağrısı: Grep

```
{
 "pattern": "Faz 6|Faz 5'te yapılacak|Faz 5'e|ileride yazılacak|henüz yok|henüz koşmadı|Bekliyor",
 "path": "~/Desktop/case_study_claude",
 "glob": "{README.md,DECISIONS.md,docs/architecture.md,docs/api.md,CLAUDE.md}",
 "output_mode": "content"
}
```

#### Araç sonucu

```
DECISIONS.md:3:[Omitted long matching line]
DECISIONS.md:1148:**Bağlam:** Faz 6'da (2026-12-01) case boyunca code-reviewer ve requirements-auditor raporları tarandı: Faz 3–5 kayıtları, DECISIONS revizyonları ve oturum kaydındaki yaklaşık 270 bulgu satırı. Bazı bulgu türleri birden fazla kez çıktı. Kod incelemesi listesinin 7. maddesi (zayıflatılmış ya da eksik test) varken bile zamanlama testleri, zayıf doğrulamalar ve eksik testler 20'den fazla kez geldi; düzyazı kural tekrarı önlemedi. Kullanıcı, mekanik önlemleri olan üç grubu seçti.
```

### Araç çağrısı: Grep

```
{
 "pattern": "%2\\b|R15a–c Faz 5|R28d",
 "path": "~/Desktop/case_study_claude",
 "glob": "{DECISIONS.md,docs/architecture.md}",
 "output_mode": "content"
}
```

#### Araç sonucu

```
DECISIONS.md:616:  - Gerçek kimseye mesaj gitmemeli (R14d); key loglara, hata yanıtlarına ve frontend'e çıkmamalı (R28d).
DECISIONS.md:922:- **Doğrulama:** `TestWorkerMetricsMatchTheDatabase`, `TestLLMMetricsMatchTheCallRecords`, `TestFailedRunsAreCountedByCode`, `TestEveryRequestLogLineCarriesTheRequestID`, `TestTheAPIKeyNeverLeaves`. Web derlemesi çıktıda key deseni bulursa başarısız olur (R28d).
DECISIONS.md:923:- **İlgili:** R22, R28d, R32, R38; D12, D14, D16, Y20.
DECISIONS.md:1078:  - Kullanıcı kararı: md5 bölmesi kalır, R53'ün "≤ %2" ölçütü D30'a göre revize edildi (requirements.md).
docs/architecture.md:560:| `ANTHROPIC_API_KEY` | `.env`; isteğe bağlı, yoksa mock-llm kullanılır | Yalnızca `api` | Loglar, hata yanıtları, `llm_calls`, frontend, imajlar, repo (R28d) |
docs/architecture.md:568:[Omitted long matching line]
```

### Araç çağrısı: Grep

```
{
 "pattern": "readyz",
 "path": "~/Desktop/case_study_claude",
 "glob": "{docs/*.md,DECISIONS.md,web/nginx/*,backend/internal/httpx/*.go,backend/internal/mockllm/*.go}",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/httpx/httpx_test.go:47:	Readiness("x", time.Second, map[string]Check{"a": ok}, quietLog())(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
backend/internal/httpx/httpx_test.go:53:	Readiness("x", time.Second, map[string]Check{"a": ok, "b": bad}, quietLog())(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
backend/internal/httpx/httpx_test.go:92:			handler(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
backend/internal/mockllm/mockllm.go:99:	mux.HandleFunc("GET /readyz", live)
docs/api.md:377:`GET /healthz` ve `GET /readyz` api'nin kendi uçlarıdır; nginx bunları yönlendirmez (web'in `/healthz`'i nginx'in kendisidir). Compose healthcheck'leri kullanır.
docs/api.md:380:- `/readyz` veritabanını dener: `{"status":"ok","service":"api","checks":{"database":"ok"}}`; başarısızsa `503`, `"status":"unavailable"` ve `"database":"fail"`. Hatanın ayrıntısı yalnızca logda.
docs/architecture.md:105:12. **Gözlem:** api ve worker'da `/healthz`, `/readyz` ve iç ağdan `/metrics` (R22, D25). Seri listesi `docs/api.md`'de; `make metrics` ikisini basar.
docs/architecture.md:487:| Postgres | Erişilemez ya da yanıt vermez | `/readyz` 503; worker'lar bekler. Dispatcher'ın her DB çağrısı (hazırlık, slot, bir sonuç yazımı denemesi) 10 sn ile sınırlıdır; başarısız tur partiyi bırakır ve yoklamayı bekler. Sonuç yazımı kira bitene kadar yeniden denenir; bitince mesaj geri alınıp idempotent biçimde yeniden gönderilir (R35e). Canlı durum hub'ı okuyamazsa (hata ya da 2,5 sn yanıt yok) son anlık görüntüyü `stale` ile bir kez yayınlar; dashboard "Canlı" demez (D31). |
docs/architecture.md:702:| S31 | Postgres kısa süre erişilemez | Kayıp / çift | API `/readyz`'de 503 döner; worker sonucu kira bitene kadar yazmayı dener; olmazsa mesaj yeniden kiralanır ve aynı anahtarla gönderilir (R35e) | Tutarlı (çift gönderime karşı yalnızca idempotent sağlayıcıyla, K8) |
```

### Araç çağrısı: Grep

```
{
 "pattern": "Readiness\\(|/healthz|/metrics",
 "path": "~/Desktop/case_study_claude/backend",
 "glob": "!*_test.go",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/api/api.go:21:	"scc/internal/metrics"
backend/internal/api/api.go:39:	// Registry receives the api's metrics and is served at /metrics; a new
backend/internal/api/api.go:97:	mux.HandleFunc("GET /healthz", httpx.Liveness("api"))
backend/internal/api/api.go:98:	mux.HandleFunc("GET /readyz", httpx.Readiness("api", httpx.ReadyTimeout, map[string]httpx.Check{"database": d.DB.Ping}, d.Log))
backend/internal/api/api.go:100:	mux.Handle("GET /metrics", metrics.Handler(reg))
backend/internal/campaign/generate.go:16:	"scc/internal/metrics"
backend/internal/campaign/service.go:22:	"scc/internal/metrics"
backend/internal/dispatch/dispatcher.go:16:	"scc/internal/metrics"
backend/internal/httpx/httpx.go:110:func Readiness(service string, timeout time.Duration, checks map[string]Check, log *slog.Logger) http.HandlerFunc {
backend/internal/mockllm/mockllm.go:98:	mux.HandleFunc("GET /healthz", live)
backend/internal/mockprovider/mockprovider.go:154:	mux.HandleFunc("GET /healthz", httpx.Liveness("mock-provider"))
backend/internal/mockprovider/mockprovider.go:155:	mux.HandleFunc("GET /readyz", httpx.Readiness("mock-provider", httpx.ReadyTimeout, map[string]httpx.Check{
backend/internal/testkit/full.go:82:	// Metrics serves the worker's /metrics.
backend/internal/testkit/metrics.go:24:// ScrapeURL reads base+"/metrics" over HTTP.
backend/internal/testkit/metrics.go:28:		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, base+"/metrics", nil)
backend/internal/testkit/metrics.go:30:			t.Fatalf("GET /metrics: %v", err)
backend/internal/testkit/metrics.go:34:			t.Fatalf("GET /metrics: %v", err)
backend/internal/testkit/metrics.go:43:// Scrape reads /metrics from a handler in the Prometheus text format.
backend/internal/testkit/metrics.go:47:	h.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/metrics", nil))
backend/internal/testkit/metrics.go:49:		t.Fatalf("GET /metrics: %d", rec.Code)
backend/internal/testkit/metrics.go:52:		t.Fatalf("GET /metrics: content type %q, want the text format", ct)
backend/internal/testkit/metrics.go:57:		t.Fatalf("parse /metrics: %v", err)
backend/internal/worker/worker.go:17:	"scc/internal/metrics"
backend/internal/worker/worker.go:51:	mux.HandleFunc("GET /healthz", httpx.Liveness("worker"))
backend/internal/worker/worker.go:52:	mux.HandleFunc("GET /readyz", httpx.Readiness("worker", httpx.ReadyTimeout, map[string]httpx.Check{"database": d.DB.Ping}, d.Log))
backend/internal/worker/worker.go:54:		mux.Handle("GET /metrics", metrics.Handler(d.Registry))
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/mockllm/mockllm.go",
 "offset": 90,
 "limit": 12
}
```

#### Araç sonucu

```
90			d.Log = slog.New(slog.NewTextHandler(io.Discard, nil))
91		}
92		if d.SlowDelay == 0 {
93			d.SlowDelay = 2 * time.Minute
94		}
95		m := &mock{d: d, seen: map[[32]byte]int{}}
96		mux := http.NewServeMux()
97		live := httpx.Liveness("mock-llm")
98		mux.HandleFunc("GET /healthz", live)
99		mux.HandleFunc("GET /readyz", live)
100		mux.HandleFunc("POST /v1/messages", m.messages)
101		return mux
```

### Araç çağrısı: Grep

```
{
 "pattern": "location|return 200",
 "path": "~/Desktop/case_study_claude/web/nginx",
 "output_mode": "content"
}
```

#### Araç sonucu

```
web/nginx/nginx.conf:35:        location = /healthz {
web/nginx/nginx.conf:38:            return 200 "ok\n";
web/nginx/nginx.conf:41:        location /api/ {
web/nginx/nginx.conf:58:        location / {
```

### Araç çağrısı: Grep

```
{
 "pattern": "^\\| \\*{0,2}(R46|R47|R49|R50|R51|R36|R40)\\b",
 "path": "~/Desktop/case_study_claude/docs/requirements.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
91:[Omitted long matching line]
95:| R40 | NF | Modüler yapı ve kod kalitesi | (a) Backend paketleri sorumluluğa göre ayrık, bağımlılık yönü README'de; (b) `make lint` 0 hata (Go ve frontend lint/tip kontrolü); (c) çekirdek paketlerde (segment, şablon/limit, gönderim, LLM ayrıştırma) satır kapsamı ≥ %70 | B §Proje yapısı; C §Değerlendirme (Test ve kod kalitesi %15) | ◐ | MVP | kısmi |
107:| R46 | NF | README.md | Kurulum ve ön koşullar, kısa mimari özeti (bileşen şeması), kullanım akışı, test komutları, env tablosu, mock ve gerçek LLM modunun nasıl seçildiği, bilinen sınırlamalar (ör. "gerçek modelle canlı doğrulanmadı"), kapsam dışı bırakılanlar, geliştirme fırsatları; Türkçe; içindeki her komut R49'a göre doğrulanmış; README'de adı geçen her bileşen kodda var | C §Teslim, §Kapsam notu; ◆ sınırlamalar ve geliştirme fırsatları: B §Kapsam | ◐ | MVP | tamam |
108:| R47 | NF | DECISIONS.md | Her önemli karar (teknoloji seçimleri dahil) için bağlam, ≥ 2 alternatif, seçim, gerekçe, trade-off; en az: diller/çatılar, DB, kuyruk, hız sınırlayıcı, tekillik + retry, LLM çıktı stratejisi (yapılandırılmış çıktı + stream), segment DSL, canlı iletim (SSE/WS/polling), mock tasarımı, test stratejisi; Ek B'deki review sorularının her biri yanıtlanmış | C §Teslim; ◆ alternatifler ve trade-off: B §Mimari | ◐ | MVP | tamam |
110:| R49 | NF | Dokümandaki komutlar gerçekten çalışır | (a) README ve CLAUDE.md'deki komutlar Makefile hedefleri ya da compose komutlarıdır; (b) bir kontrol (ör. `make docs-check` ya da CI adımı) dokümanlarda geçen `make <hedef>` adlarının Makefile'da var olduğunu doğrular; (c) teslimden önce temiz klonda README adımları baştan sona uygulanır, sonuç kaydedilir; (d) `.env.example`, kodun okuduğu env değişkenleriyle birebir eşleşir (test) | B §Proje yapısı | ◆ | MVP | tamam |
111:| R50 | NF | ai-sessions/ | (a) Tüm Claude oturumlarının export'ları (Claude Code export'u, claude.ai paylaşım linkleri) `ai-sessions/` altında; (b) `ai-sessions/README.md`: oturum listesi (faz, tarih, araç); (c) ◆ kullanılan diğer AI araçları ve kayıtları belirtilir; (d) ◆ temizlik taraması (ör. `make scrub-check`): API key desenleri, şifre, e-posta, telefon, yerel kullanıcı yolları için 0 eşleşme | C §AI araçları, §Teslim; (c, d) B §AI oturum kayıtları | ◐ | MVP | kısmi |
112:| R51 | NF | Repo teslimi ve süre | (a) GitHub/GitLab'da değerlendiricinin erişebildiği repo; (b) git geçmişinde gizli bilgi yok (tarama 0 bulgu), `.env` hiç commit edilmemiş; (c) teslim **7 gün** içinde | C §Teslim, başlık | | MVP | kısmi |
266:| **R51** | kısmi | (b) doğrulandı: tüm geçmişte (`git log --all -p`) gizli bilgi taraması 0 bulgu; hiçbir `.env` dosyası commit edilmemiş. (a) eksik: repo private, değerlendiriciye erişim verilmedi. (c) eksik: teslim yapılmadı. |
351:| **R36** | kısmi | (a): secrets-scan ve CI 0 bulgu, TestDockerignoresKeepEnvFilesOut. (e): TestPersonalDataIsMasked, TestMaskPersonal. İmaj taraması ve diğer alt kriterler sonraki faz. |
352:| **R40** | kısmi | (b): `make lint` 0 hata (golangci-lint, ESLint, vue-tsc). (a), (c) sonraki faz. |
357:| **R49** | kısmi | (a) README ve CLAUDE.md'de yalnızca make ve compose komutları; (b) docscheck testleri; (d) TestEnvParity. (c) iskelet README'siyle temiz klon geçti; tam README'yle teslimde tekrarlanacak. |
358:| **R50** | kısmi | (d): scrub kuralları ve testleri (TestDetects, Türkçe şifre sözcükleri dahil), `make scrub-check`. (a)–(c): dışa aktarım yok. |
359:| **R51** | kısmi | (b): gitleaks git geçmişi 0 bulgu; geçmişte env dosyası yalnızca `.env.example`. (a), (c) teslimde. |
453:| **R36** | kısmi | (b) her uç için olumsuz test; (c) lint ve TestCompiledSQLHoldsNoValues; (d) TestGateRefusesForeignAndMalformedRequests; (e) TestPersonalDataIsMasked. (a) imaj taraması, (f), (g) sonra. |
578:| R36 | kısmi → kısmi | (g) tamam: ratelimit testleri, root olmayan konteynerler. (a) imajlar zafiyet için taranıyor, gizli bilgi için taranmıyor (repoda secrets-scan 0). (f) README'de giriş ve yetki yokluğu sınırlaması yok: Faz 6 |
582:| R40 | kısmi → kısmi | (c) dört paket ≥ %80, jsonx %69,0 |
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/docs/requirements.md",
 "offset": 697
}
```

#### Araç sonucu

```
697	## Ek B — Review görüşmesinde beklenen sorular (yanıtları DECISIONS.md'de)
698	
699	- Neden Claude'a salt-okunur bir replikada SQL yazdırmadık?
700	- Gönderim "exactly-once" mı? Değilse nasıl "etkin olarak bir kez"?
701	- Hız sınırlayıcı worker'lar arasında nasıl paylaşılıyor; retry'lar bütçeye dahil mi?
702	- 1 milyon alıcıda ne olur (kitle çıkarımı, kuyruğa alma, 100/sn ile toplam süre)?
703	- Key olmadan prompt'ların çalıştığını nereden biliyorsunuz?
704	- İYS / "RET" ret metni 160 karakter sınırına nasıl sığar (Y25)?
705	- Claude ile insan ayrıştığında ne olur (yumuşak/sert kurallar, R13g)?
706	- Gerçek sağlayıcı idempotency desteklemiyorsa tekillik nasıl korunur (Y9)?
707	
```

### Araç çağrısı: Grep

```
{
 "pattern": "^## D(7|9|14|21) |Seçenekler|Alternatif",
 "path": "~/Desktop/case_study_claude/DECISIONS.md",
 "output_mode": "content",
 "head_limit": 60
}
```

#### Araç sonucu

```
56:- **Seçenekler:**
74:- **Seçenekler:**
104:- **Seçenekler:**
156:  - **Alternatifler (seçilmedi):** Sonraki partiyi öncekinin bitişine kaydırmak (tek worker'da yeter, ama worker'ı paylaşılan takvimin gerisinde bırakır; iki worker'da onun geç gönderimleri her parti sınırında öbür worker'ın slotlarına biner). Yalnızca yerel GCRA (tek worker'ı kapsar). Hızı düşürmek (kullanıcı istemedi).
163:- **Seçenekler:**
183:  - Alternatif: kimliği Go'da üretmek. Alıcıların uygulama belleğine yüklenmesini gerektirir (R37a).
184:  - Alternatif: `pgcrypto` ile v5'i elle kurmak. Daha çok kod, aynı sonuç.
193:- **Seçenekler:**
231:- **Seçenekler:**
265:  - **Alternatif:** Şehri serbest metin bırakıp yalnızca Go'da eşlemek. Model listedeki kodları göremez, yanlış yazımlar onarıma düşerdi.
277:- **Seçenekler:**
311:## D7 — Canlı güncelleme
314:- **Seçenekler:**
345:- **Seçenekler:**
377:[Omitted long matching line]
382:## D9 — `make test` nerede koşar
388:- **Seçenekler:**
402:    - Alternatif: süreleri env ile 1/30 ölçeklemek. Daha basittir, ama testler yine gerçek zamanda bekler ve zamanlamaya duyarlı kalır.
419:- **Seçenekler:**
438:  - Alternatif: yalnızca ad düzeyinde `Origin` kontrolü. Aynı makinedeki başka porttan gelen istekleri ayıramazdı.
448:- **Seçenekler:**
478:- **Seçenekler:**
503:- **Seçenekler:**
549:## D14 — Teknoloji yığını
551:| Konu | Karar | Alternatif | Neden |
576:- **Alternatifler:**
592:| Nokta | Karar | Alternatif |
618:- **Seçenekler:**
654:  - Migration rolü adlandırıldı: `scc_migrator`, imajın yönetici rolü. Alternatif: init betiğiyle süper kullanıcı olmayan bir sahip rol.
673:| Konu | Karar | Alternatif | Neden |
713:- **Seçenekler:**
738:  - **Alternatif (seçilmedi):** Yalnızca rapor; hiç kırmızı olmazdı.
747:| Konu | Karar | Alternatif | Neden |
765:  - **Alternatifler (seçilmedi):** Kampanya başına sınır (üretim kirası zaten aynı anda tek üretim sağlar, ama çok kampanyayla döngüyü durdurmaz); veritabanında paylaşılan sınırlayıcı (birden çok api replikasında doğru olur, ama her üretime bir yazım ekler); nginx `limit_req` (yapılandırmada kalır ve Türkçe hata zarfıyla yanıt veremez).
775:| Konu | Karar | Alternatif | Neden |
796:## D21 — mock-llm ve api-smoke
801:| Konu | Karar | Alternatif | Neden |
829:| Konu | Karar | Alternatif | Neden |
855:| Konu | Karar | Alternatif | Neden |
874:| Konu | Karar | Alternatif | Neden |
883:[Omitted long matching line]
898:  - **Alternatif (seçilmedi):** Kesin anlar için yeni sütunlar; eski damgalar karşılaştırma için kalırdı. Yalnızca test için şemayı büyütür.
912:| Konu | Karar | Alternatif | Neden |
924:[Omitted long matching line]
934:| Konu | Karar | Alternatif | Neden |
950:  - **Alternatif (seçilmedi):** Hatalar açık kalır; `completed_with_failures` yalnızca her başarısız mesaj 6 denemede tükendiyse ve denemelerinden en az biri enjekte hataysa kabul edilir. Daha gerçekçi, ama kontrol karmaşıklaşır ve "tamamlanır" iddiası zayıflar.
958:| Konu | Karar | Alternatif | Neden |
980:| Konu | Karar | Alternatif | Neden |
1005:| Konu | Karar | Alternatif | Neden |
1037:| Konu | Karar | Alternatif | Neden |
1050:| Konu | Karar | Alternatif | Neden |
1095:| Bulgu | Karar | Alternatif | Test |
1109:- Kitle oluşturulduktan sonra brief değişirse "bu kitle önceki brief'ten çıkarıldı" notu görünür. Alternatif (seçilmedi): brief değişince kitleyi silmek; pazarlamacının düzelttiği değerler kaybolurdu.
1116:| Bulgu | Karar | Alternatif | Test |
1164:- **Alternatif (seçilmedi):** Yalnızca code-reviewer listesine madde eklemek. Ucuz, ama geçmiş düzyazı maddenin tekrarı önlemediğini gösterdi.
```

### Araç çağrısı: Grep

```
{
 "pattern": "\"panic\",",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content",
 "glob": "!*_test.go"
}
```

#### Araç sonucu

```
backend/internal/api/gate.go:59:				a.log.Error("panic in handler", "request_id", rid, "panic", logx.PanicValue(p), "stack", string(debug.Stack()))
backend/internal/dispatch/dispatcher.go:141:			c.x.d.Log.Error("channel round panicked", "channel", c.ch, "panic", logx.PanicValue(r), "stack", string(debug.Stack()))
backend/internal/dispatch/dispatcher.go:507:		c.x.d.Log.Error("message work panicked", "channel", c.ch, "message_id", id, "panic", logx.PanicValue(r), "stack", string(debug.Stack()))
backend/internal/worker/run.go:112:			log.Error("worker loop panicked", "loop", name, "panic", logx.PanicValue(r), "stack", string(debug.Stack()))
```

### Araç çağrısı: Grep

```
{
 "pattern": "Retry-After|retryAfter|RetryAfter",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content",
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
backend/internal/httpx/retryafter.go:14:// RetryAfter reads the server's wait (RFC 9110 §10.2.3; R17b, Y11): the
backend/internal/httpx/retryafter.go:15:// Retry-After-Ms header in whole milliseconds if it is one, else Retry-After
backend/internal/httpx/retryafter.go:19:// only reader of these headers (D32, TestRetryAfterIsReadInOnePlace).
backend/internal/httpx/retryafter.go:20:func RetryAfter(h http.Header, ref time.Time) (time.Duration, bool) {
backend/internal/httpx/retryafter.go:21:	if d, ok := wholeUnits(h.Get("Retry-After-Ms"), time.Millisecond); ok {
backend/internal/httpx/retryafter.go:24:	v := strings.TrimSpace(h.Get("Retry-After"))
backend/internal/httpx/retryafter.go:29:		return min(max(t.Sub(ref), 0), maxRetryAfter), true
backend/internal/httpx/retryafter.go:35:// number too large becomes maxRetryAfter.
backend/internal/httpx/retryafter.go:47:	if err != nil || n > int64(maxRetryAfter/unit) {
backend/internal/httpx/retryafter.go:48:		return maxRetryAfter, true
backend/internal/llm/runner.go:335:			if ans.retryAfter > wait {
backend/internal/llm/runner.go:336:				wait = ans.retryAfter
backend/internal/llm/runner.go:360:	retryAfter  time.Duration
backend/internal/llm/runner.go:388:			ans.retryAfter = classify(err, &a)
backend/internal/llm/runner.go:441:	return retryAfterAt(apiErr.Response.Header, time.Now())
backend/internal/llm/runner.go:444:// retryAfterLimit only keeps a huge retry-after from overflowing a Duration.
backend/internal/llm/runner.go:447:const retryAfterLimit = time.Hour
backend/internal/llm/runner.go:449:// retryAfterAt reads the server's wait with the one shared reader
backend/internal/llm/runner.go:450:// (httpx.RetryAfter, D32): retry-after-ms, retry-after in seconds or as an
backend/internal/llm/runner.go:453:func retryAfterAt(h http.Header, now time.Time) time.Duration {
backend/internal/llm/runner.go:454:	d, ok := httpx.RetryAfter(h, now)
backend/internal/llm/runner.go:458:	return min(d, retryAfterLimit)
backend/internal/llm/stream.go:219:		ans.retryAfter = classifyStream(err, &a)
backend/internal/mockllm/mockllm.go:343:		p.headers = map[string]string{"Retry-After": "1"}
backend/internal/mockllm/mockllm.go:347:			p.headers = map[string]string{"Retry-After": "1"}
backend/internal/mockllm/mockllm.go:353:		p.headers = map[string]string{"Retry-After": time.Now().Add(2 * time.Minute).UTC().Format(http.TimeFormat)}
backend/internal/mockprovider/mockprovider.go:42:	Fault429           // 429 with Retry-After 1–3 s
backend/internal/mockprovider/mockprovider.go:55:	RetryAfter                             time.Duration // Retry-After of an injected 429; 0: 1–3 s from the roll
backend/internal/mockprovider/mockprovider.go:234:			w.Header().Set("Retry-After", "1")
backend/internal/mockprovider/mockprovider.go:246:			w.Header().Set("Retry-After", s.retryAfter(key, attempt))
backend/internal/mockprovider/mockprovider.go:387:func (s *server) retryAfter(key string, attempt int) string {
backend/internal/mockprovider/mockprovider.go:388:	if d := s.d.Config.RetryAfter; d > 0 {
backend/internal/provider/client.go:35:	RetryAfter time.Duration // Retry-After relative to the response's Date
backend/internal/provider/client.go:136:	if d, ok := httpx.RetryAfter(res.Header, ref); ok {
backend/internal/provider/client.go:137:		r.RetryAfter = d
backend/internal/testdb/testdb.go:126:// Retry-After windows pass without real waiting (D9).
backend/internal/testdb/testdb.go:371:// Backoffs and Retry-After windows then pass without real waiting (D9); a
backend/internal/testkit/full.go:35:	// flight, so backoffs and Retry-After pass without waiting (D9).
```

### Araç çağrısı: Grep

```
{
 "pattern": "VERSION_CONFLICT|reload",
 "path": "~/Desktop/case_study_claude/web/src/components/ErrorBanner.vue",
 "output_mode": "content"
}
```

#### Araç sonucu

```
7:// reload: the campaign changed elsewhere (a 409): the way out is to load it
9:const props = withDefaults(defineProps<{ error: ApiError | null; retry?: boolean; reload?: boolean }>(), { retry: false, reload: false })
12:const emit = defineEmits<{ retry: []; expired: []; reload: [] }>()
47:// again); where the parent listens for reload, the way out is offered even if
50:const conflict = computed(() => props.error?.code === 'VERSION_CONFLICT')
52:const offerReload = computed(() => props.reload || (conflict.value && listensForReload))
98:      data-test="reload-campaign"
99:      @click="emit('reload')"
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/__tests__/guards.spec.ts"
}
```

#### Araç sonucu

```
1	import { mount } from '@vue/test-utils'
2	import { describe, expect, it } from 'vitest'
3	
4	import { ApiError } from '../api/client'
5	import { createActionKeys } from '../api/keys'
6	import ErrorBanner from '../components/ErrorBanner.vue'
7	
8	// D32: guards for findings that came back more than once in the reviews.
9	
10	const conflict = new ApiError(409, 'VERSION_CONFLICT', 'x')
11	
12	describe('a version conflict', () => {
13	  it('is never offered as a retry, and is offered as a reload where one is heard', () => {
14	    const w = mount(ErrorBanner, { props: { error: conflict, retry: true, onRetry: () => {}, onReload: () => {} } })
15	    expect(w.text()).not.toContain('Tekrar dene')
16	    expect(w.find('[data-test="reload-campaign"]').exists()).toBe(true)
17	  })
18	
19	  it('offers nothing that would do nothing', () => {
20	    const w = mount(ErrorBanner, { props: { error: conflict, retry: true } })
21	    expect(w.find('[data-test="retry"]').exists()).toBe(false)
22	    expect(w.find('[data-test="reload-campaign"]').exists()).toBe(false)
23	  })
24	
25	  it('leaves other errors as they were', () => {
26	    const w = mount(ErrorBanner, { props: { error: new ApiError(0, 'NETWORK', 'x'), retry: true } })
27	    expect(w.find('[data-test="retry"]').exists()).toBe(true)
28	  })
29	})
30	
31	// Every banner that offers a retry on a page that changes a campaign also
32	// listens for reload, so a conflict has a way out (7 findings).
33	const sources = import.meta.glob(['../components/*.vue', '../views/*.vue'], { query: '?raw', import: 'default', eager: true }) as Record<string, string>
34	// Banners whose requests carry no version cannot meet a conflict: reads, and
35	// the creation of a new campaign.
36	const noConflict = ['CampaignListView.vue', 'LLMCallsPanel.vue', 'RecipientPreview.vue', 'NewCampaignView.vue']
37	
38	describe('every retrying banner', () => {
39	  it('listens for reload too', () => {
40	    const banners = Object.entries(sources).flatMap(([file, src]) =>
41	      [...src.matchAll(/<ErrorBanner\b[^>]*>/g)].map((m) => ({ file, tag: m[0] })),
42	    )
43	    expect(banners.length).toBeGreaterThan(5)
44	    for (const { file, tag } of banners) {
45	      if (!tag.includes('@retry') || noConflict.some((r) => file.endsWith(r))) continue
46	      expect(tag, file).toContain('@reload')
47	    }
48	  })
49	})
50	
51	describe('an action key', () => {
52	  it('stays the same until the action is done, then a new one is made', () => {
53	    const keys = createActionKeys()
54	    const first = keys.key('schedule:c1:3:t1:14:00')
55	    expect(keys.key('schedule:c1:3:t1:14:00')).toBe(first)
56	    expect(keys.key('schedule:c1:3:t2:14:00')).not.toBe(first)
57	    keys.done('schedule:c1:3:t1:14:00')
58	    expect(keys.key('schedule:c1:3:t1:14:00')).not.toBe(first)
59	  })
60	})
61	
```

### Araç çağrısı: Grep

```
{
 "pattern": "^  [a-z-]+:$|^    name:",
 "path": "~/Desktop/case_study_claude/.github/workflows/ci.yml",
 "output_mode": "content"
}
```

#### Araç sonucu

```
8:  push:
19:  lint:
20:    name: lint
30:  test:
31:    name: make test
41:  smoke:
42:    name: compose smoke
66:  chaos:
67:    name: chaos
86:    name: browser test
113:  images:
114:    name: image scan
124:  secrets:
125:    name: secret scan
```

### Araç çağrısı: Grep

```
{
 "pattern": "Son doğrulama|Bilinen sınır|sandbox'ı|Edit\\(/.githooks",
 "path": "~/Desktop/case_study_claude/DECISIONS.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
716:  - (c) Claude Code sandbox'ı: Bash komutlarında işletim sistemi düzeyinde okuma yasağı.
739:  - **(c) Claude Code sandbox'ı (kullanıcı kararı, Faz 5 planının 12. kararı):** Kapalı kalır. Faz 5'in Docker ağırlıklı işiyle (Docker soketi, ağ) çakışır. Katman 1 ve 2'nin metin eşleştirmesi olması bilinen sınır olarak CLAUDE.md'de yazılı.
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 700,
 "limit": 48
}
```

#### Araç sonucu

```
700	  - Seed değişikliği `make reset` ister.
701	- **İlgili:** R19, R23, R27, R36, R42, R43, R49, R50, Y22; D9, D11, D14, D16.
702	- **Revizyon (2026-11-29, Faz 3 denetimi):** `requirements-auditor`'ın ilk koşusu kodun bu karardan saptığı yerleri buldu; kod karara uyduruldu.
703	  - Seed olasılıkları kayan noktalıydı; tamsayı yüzdeye çevrildi (seed sürümü 2). Altın digest darwin/arm64, linux/arm64 ve emülasyonlu linux/amd64'te aynı çıktı.
704	  - docs-check, `make test` içinde DECISIONS.md'yi görmüyordu: dosya test imajında yoktu ve eksik dosya sessizce atlanıyordu. Artık imajda; zorunlu doküman eksikse kontrol hata verir. Çok hedefli `make` satırlarında her hedef denetlenir.
705	  - commit-gate, zaman aşımında ve JSON ayrıştırıcı yokken commit'i geçiriyordu. Artık yavaş adımlar 1.100 sn'lik tek bir bütçeyi paylaşır; süre dolarsa ya da girdi okunamazsa commit engellenir. Karar yolları `TestCommitGate` ile sınanır.
706	  - pgx, URL'de olmayan ayarları `PG*` ortam değişkenlerinden okuyordu; bu ayarlar artık sıfırlanır (`TestConfigIgnoresPGEnvironment`).
707	  - Yeni testler: R19c (kaydırmadan sonra örnek brief aynı kitleyi bulur), R23b (DB geri gelince readiness kendiliğinden 200'e döner), `.gitignore`'un `.env` dosyalarını dışarıda tutması.
708	- **Durum:** Kabul (2026-11-29; Faz 3 planıyla onaylandı; aynı gün denetim bulgularıyla kod karara uyduruldu).
709	
710	## D18 — Gizli bilgi korumaları ve CI
711	
712	- **Bağlam:** `ai-sessions/` altındaki oturum kayıtları paylaşılacak (R50). Claude'un okuduğu ya da ekrana bastığı her şey bu kayıtlara girer; API key ne kayıtlara ne repoya girmeli (R51b). CI her push ve PR'da lint, test ve smoke testi koşmalı (R55). Kullanıcı isteği (2026-11-29): `.env` için Read/Edit deny kuralı; `.env` okuyan ya da `git commit --no-verify` ile pre-commit taramasını atlayan Bash komutlarını durduran bir PreToolUse hook'u; gitleaks pre-commit taraması (`ai-sessions/` dahil); GitHub Actions CI. Sözdizimi Claude Code dokümanından ve yayımlanmış ayar şemasından doğrulandı.
713	- **Seçenekler:**
714	  - (a) Katmanlı koruma: izin kuralları + bash-guard hook'u + commit-gate + git pre-commit hook'unda gitleaks (sabit Docker imajı) + CI.
715	  - (b) İzin kuralları ve pre-commit framework'ünün (pre-commit.com) gitleaks hook'u.
716	  - (c) Claude Code sandbox'ı: Bash komutlarında işletim sistemi düzeyinde okuma yasağı.
717	- **Karar:** (a).
718	  - İzin kuralları `Read(//**/.env)` ve `Edit(//**/.env)`. Dokümana göre `./path` oturumun o anki dizinine göre çözülür; bu oturumda dizin `backend/`'e kaydığında `./.env` kökü kapsamazdı. `Write(path)` kuralları eşleşmez; `Read` deny kuralı Write'ı da kapsar.
719	  - Hook'lar exec biçiminde (`command` + `args`) ve `onFailure: block`. Hook çökerse ya da zaman aşımına uğrarsa komut engellenir (Claude Code 2.1.295+; ortamdaki sürüm 2.1.330).
720	  - bash-guard her Bash komutunda çalışır; komutu kabuk gibi ayrıştırır (tırnaklar, `;`, `&&`, `$(...)`, `sh -c`) ve dört grup komutu engeller: `.env` okuma, kökten özyinelemeli arama, `.env` değerlerini basma, pre-commit taramasını atlama ya da kapatma.
721	  - gitleaks v8.30.1, index digest'iyle sabit; container `--network none` koşar, bulgular maskelenir. Pre-commit staged hâlleri ve her commit'te `ai-sessions/`'ın tamamını tarar. `make secrets-scan` git geçmişini ve commit'lenebilecek bütün dosyaları tarar.
722	  - CI: GitHub Actions, `ubuntu-24.04` (amd64). `actions/checkout` commit SHA'sıyla sabit, token salt okunur, gizli bilgi kullanılmaz. Yedi iş: lint (actionlint dahil), `make test`, compose smoke, tarayıcı testi, chaos, imaj taraması ve `make secrets-scan` (`.github/workflows/ci.yml`).
723	- **Gerekçe:**
724	  - Doküman, deny kurallarının dosyayı adlandırmadan okuyan komutları (`grep -r pattern .`) ve dosyayı kendisi açan betikleri kapsamadığını yazıyor; bash-guard bu boşluğu daraltır.
725	  - (b)'deki pre-commit framework'ü host'ta Python ister (Y22) ve `SKIP=gitleaks` ile atlanabilir.
726	  - (c) en güçlü korumadır, ama her komutun çalışma biçimini değiştirir (Docker soketi, ağ izinleri). Ayrı bir karar olarak öneriliyor.
727	  - CI, GitHub runner'ları amd64 olduğu için native amd64 koşusunu da sağlar (R42a).
728	- **Bedel:**
729	  - bash-guard metinde `.env` geçen her komutu engeller; bunların bir kısmı yanlış alarmdır. `.env.example` ve kaçışlı `\.env` serbesttir.
730	  - Her commit Docker ister; Docker kapalıyken commit reddedilir.
731	  - CI imajları her koşuda sıfırdan derler (birkaç dakika).
732	- **Açık:** (c) sandbox önerisi kullanıcının kararını bekliyordu; Faz 5'te kapalı kalmasına karar verildi (aşağıdaki revizyon).
733	- **İlgili:** R27, R28, R41, R48, R50, R51, R55, Y22; D16, D17.
734	- **Revizyon (2026-12-01, Faz 5): imaj taraması (R36a) ve sandbox kararı.**
735	  - **Tarama:** `make image-scan` ve CI'daki `image scan` işi, yığının imajlarını Trivy 0.76.2 (digest'le sabit) ile tarar: compose'un derlediği backend ve web imajları ile sabitlenmiş postgres. İmaj tar'a kaydedilip salt okunur bağlanır; tarayıcıya Docker soketi verilmez. Düzeltmesi olan CRITICAL bulgu kırmızıdır, HIGH bulgular listelenir. Düzeltmesi olmayanlar atlanır, çünkü taban imaj güncellenene kadar yapılacak bir şey yoktur.
736	  - **İlk koşunun bulguları (2026-12-01):** Kendi Go imajlarımızda (distroless) HIGH ya da CRITICAL yok. web (nginx Alpine) 6 HIGH. postgres 7 HIGH (Alpine paketleri, örneğin libxml2) ve gosu'nun Go kütüphanesinde 25 HIGH ile 1 CRITICAL (CVE-2025-68121, crypto/tls).
737	  - **Kabul edilen istisna:** CVE-2025-68121 `scripts/image-scan/postgres.ignore`'da gerekçesiyle durur. gosu yalnızca kullanıcı değiştirip sunucuyu başlatır, TLS bağlantısı açmaz. Sabitlenmiş digest `postgres:16-alpine`'ın en yenisidir (2026-11-18); daha yeni bir imaj bu gosu'yu yeniden derlemedi. İmaj güncellenince istisna yeniden değerlendirilir.
738	  - **Alternatif (seçilmedi):** Yalnızca rapor; hiç kırmızı olmazdı.
739	  - **(c) Claude Code sandbox'ı (kullanıcı kararı, Faz 5 planının 12. kararı):** Kapalı kalır. Faz 5'in Docker ağırlıklı işiyle (Docker soketi, ağ) çakışır. Katman 1 ve 2'nin metin eşleştirmesi olması bilinen sınır olarak CLAUDE.md'de yazılı.
740	- **Durum:** Kabul (2026-11-29; kullanıcı isteğiyle, Faz 3 içinde; 2026-12-01'de Faz 5'te revize edildi).
741	
742	## D19 — API sözleşmesi ve istek kapısı
743	
744	- **Bağlam:** Faz 4'te uçlar, başlıklar, hata zarfı ve canlı akış koda döküldü. Ayrıntılı sözleşme [docs/api.md](docs/api.md)'de.
745	- **Karar ve alternatifler:**
746	
747	| Konu | Karar | Alternatif | Neden |
```

### Araç çağrısı: Grep

```
{
 "pattern": "iskelet",
 "path": "~/Desktop/case_study_claude",
 "glob": "{README.md,docs/architecture.md,docs/api.md}",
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
 "pattern": "glittery-engelbart",
 "path": "~/Desktop/case_study_claude/ai-sessions",
 "output_mode": "content",
 "glob": "!.raw/**",
 "-B": 4,
 "-A": 3
}
```

#### Araç sonucu

````
ai-sessions/subagents/2026-11-30-15-plan-a388137d.md-8432-faz-1-gereksinimler-staged-kahan-of-d91f6c9e-5b76-46d0-bd1a-1854c87dd766.md
ai-sessions/subagents/2026-11-30-15-plan-a388137d.md-8433-faz-1-gereksinimler-witty-teapot-of-5e0b3c44-c337-419f-84a1-1c1c5db697b2.md
ai-sessions/subagents/2026-11-30-15-plan-a388137d.md-8434-https-claude-ai-artifact-vdtq1-iterative-pnueli-of-62f72073-f7d9-4b14-9908-8d74916f63ed.md
ai-sessions/subagents/2026-11-30-15-plan-a388137d.md-8435-ios-i-in-phone-storage-hazy-crab-of-6b585b1d-8f3d-434b-9e31-0c71c733a6e6.md
ai-sessions/subagents/2026-11-30-15-plan-a388137d.md:8436:merhaba-<redacted>-n-g-r-memiz-glittery-engelbart-of-e38132fe-a2ba-418f-86fe-929c90654166.md
ai-sessions/subagents/2026-11-30-15-plan-a388137d.md-8437-[Omitted long context line]
ai-sessions/subagents/2026-11-30-15-plan-a388137d.md-8438-77:| R27 | F | Testler gerçek API key olmadan mock LLM ile çalışır | (a) `ANTHROPIC_API_KEY` tanımsızken `make test` geçer; (b) testler Anthropic API'ye ağ çağrısı yapmaz (dış ağ çağrısı testi başarısız kılar); (c) mock senaryoları: geçerli, bozuk JSON, şema ihlali, limit aşımı, bilinmeyen değişken, enjeksiyon denemesi, yavaş stream, stream ortasında hata, 429/529, `refusal`, `max_tokens` | C §AI ("Test edilebilirlik"); B §Test | | MVP | kısmi |
ai-sessions/subagents/2026-11-30-15-plan-a388137d.md-8439-[Omitted long context line]
--
ai-sessions/subagents/2026-11-30-18-explore-a6c73f67.md-807--rw-r--r--@  1 <kullanici>  staff  45838 Nov 28 20:25 faz-1-gereksinimler-staged-kahan-of-d91f6c9e-5b76-46d0-bd1a-1854c87dd766.md
ai-sessions/subagents/2026-11-30-18-explore-a6c73f67.md-808--rw-r--r--@  1 <kullanici>  staff  65748 Nov 30 12:48 faz-1-gereksinimler-witty-teapot-of-5e0b3c44-c337-419f-84a1-1c1c5db697b2.md
ai-sessions/subagents/2026-11-30-18-explore-a6c73f67.md-809--rw-r--r--@  1 <kullanici>  staff   5466 Nov 28 21:40 https-claude-ai-artifact-vdtq1-iterative-pnueli-of-62f72073-f7d9-4b14-9908-8d74916f63ed.md
ai-sessions/subagents/2026-11-30-18-explore-a6c73f67.md-810--rw-r--r--@  1 <kullanici>  staff   7895 Nov 22 19:44 ios-i-in-phone-storage-hazy-crab-of-6b585b1d-8f3d-434b-9e31-0c71c733a6e6.md
ai-sessions/subagents/2026-11-30-18-explore-a6c73f67.md:811:-rw-r--r--@  1 <kullanici>  staff  21774 Nov 28 15:08 merhaba-<redacted>-n-g-r-memiz-glittery-engelbart-of-e38132fe-a2ba-418f-86fe-929c90654166.md
ai-sessions/subagents/2026-11-30-18-explore-a6c73f67.md-812-```
ai-sessions/subagents/2026-11-30-18-explore-a6c73f67.md-813-
ai-sessions/subagents/2026-11-30-18-explore-a6c73f67.md-814-### Araç çağrısı: Bash
--
ai-sessions/subagents/2026-11-30-20-plan-add16ede.md-1968--rw-r--r--@  1 <kullanici>  staff  45838 Nov 28 20:25 faz-1-gereksinimler-staged-kahan-of-d91f6c9e-5b76-46d0-bd1a-1854c87dd766.md
ai-sessions/subagents/2026-11-30-20-plan-add16ede.md-1969--rw-r--r--@  1 <kullanici>  staff  65748 Nov 30 12:48 faz-1-gereksinimler-witty-teapot-of-5e0b3c44-c337-419f-84a1-1c1c5db697b2.md
ai-sessions/subagents/2026-11-30-20-plan-add16ede.md-1970--rw-r--r--@  1 <kullanici>  staff   5466 Nov 28 21:40 https-claude-ai-artifact-vdtq1-iterative-pnueli-of-62f72073-f7d9-4b14-9908-8d74916f63ed.md
ai-sessions/subagents/2026-11-30-20-plan-add16ede.md-1971--rw-r--r--@  1 <kullanici>  staff   7895 Nov 22 19:44 ios-i-in-phone-storage-hazy-crab-of-6b585b1d-8f3d-434b-9e31-0c71c733a6e6.md
ai-sessions/subagents/2026-11-30-20-plan-add16ede.md:1972:-rw-r--r--@  1 <kullanici>  staff  21774 Nov 28 15:08 merhaba-<redacted>-n-g-r-memiz-glittery-engelbart-of-e38132fe-a2ba-418f-86fe-929c90654166.md
ai-sessions/subagents/2026-11-30-20-plan-add16ede.md-1973-1:# FAZ 4 / M3 — İçerik akışı: uygulama planı
ai-sessions/subagents/2026-11-30-20-plan-add16ede.md-1974-3:## Bağlam
ai-sessions/subagents/2026-11-30-20-plan-add16ede.md-1975-14:## Akış
````

### Araç çağrısı: Grep

```
{
 "pattern": "d91f6c9e|staged-kahan|62f72073|iterative-pnueli",
 "path": "~/Desktop/case_study_claude/ai-sessions/2026-11-28-faz-1-6-teslim.md",
 "output_mode": "content",
 "head_limit": 10
}
```

#### Araç sonucu

```
No matches found
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/ai-sessions/2026-11-28-faz-1-6-teslim.md",
 "limit": 30
}
```

#### Araç sonucu

```
1	# Smart Campaign Composer — Faz 1–6 oturumu (2026-11-28 – 2026-12-01)
2	
3	Claude Code (masaüstü) oturumunun tam dökümü. Ajan dökümleri `subagents/`, görüntüler `attachments/` altında. Sistem prompt kopyaları, kimlik ve kuruluş kayıtları ve uygulamanın iç kayıtları dışarıda bırakıldı.
4	
5	## Kullanıcı · 2026-11-28 17:41:29
6	
7	FAZ 1 — Gereksinimler ve repo
8	Insider One'ın AI Software Engineer pozisyonu için bir case study üzerinde çalışıyorum: Smart Campaign Composer. Backend Go, frontend Vue.js; Bu sohbette işi fazlara bölerek ilerleyeceğiz; her fazın başında hedefi yazacağım.
9	Kısıtlar ve kurallar:
10	
11	* Claude API key'im yok. Geliştirme ve testler mock LLM ile yürüyecek; gerçek modelle canlı doğrulama yapamayacağız.
12	* Dil: dokümanlar (README, DECISIONS.md, docs/) ve arayüz metinleri Türkçe; kod, log ve commit mesajları İngilizce.
13	
14	Case dokümanı: https://claude.ai/artifact/Vdtq1yNTx4buTo9A1jTvmj
15	Bağlamın, fonksiyonel gereksinimlerin, teknoloji tercihlerinin ve teknik değerlendirme kriterlerinin asıl kaynağı bu doküman.
16	Aşağıda beklentilerim ve teknik değerlendirme kriterleri var. Bir kısmı case dokümanıyla örtüşüyor, bir kısmı dokümanda yok.
17	Beklenen sistem: Pazarlamacının doğal dille yazdığı kampanya isteğini Claude ile hedef kitle segmentine ve SMS/e-posta içeriğine dönüştüren, içeriği kullanıcı onayına sunan, gönderim sürecini yöneten ve sonuçların canlı takibini sağlayan uçtan uca bir sistem.
18	Teslim edilecekler:
19	
20	* GitHub veya GitLab reposu
21	* docker compose up ile tek komutla kurulum (seed verisi ve mock provider dahil)
22	* make test ile çalıştırılabilir testler
23	* README.md: kurulum adımları ve kısa mimari özeti
24	* DECISIONS.md: önemli teknik kararlar, alternatifler ve tercih nedenleri
25	* ai-sessions/: Claude oturumlarının export'ları (ayrıntı aşağıda)
26	
27	Mimari ve kararlar:
28	
29	* Mimari tercihler problemin ihtiyaçlarıyla uyumlu olmalı.
30	* Bileşenler arasındaki sorumluluklar net ayrılmalı.
```

### Araç çağrısı: Grep

```
{
 "pattern": "/Users/|/home/[a-z]",
 "path": "~/Desktop/case_study_claude/ai-sessions",
 "glob": "!.raw/**",
 "output_mode": "content",
 "-o": true,
 "head_limit": 20
}
```

#### Araç sonucu

```
ai-sessions/2026-11-28-faz-1-6-teslim.md:2918:/Users/
ai-sessions/2026-11-28-faz-1-6-teslim.md:4079:/Users/
ai-sessions/2026-11-28-faz-1-6-teslim.md:6436:/Users/
ai-sessions/2026-11-28-faz-1-6-teslim.md:7932:/Users/
ai-sessions/2026-11-28-faz-1-6-teslim.md:8977:/Users/
ai-sessions/2026-11-28-faz-1-6-teslim.md:9686:/Users/
ai-sessions/2026-11-28-faz-1-6-teslim.md:10259:/Users/
ai-sessions/2026-11-28-faz-1-6-teslim.md:14290:/Users/
ai-sessions/2026-11-28-faz-1-6-teslim.md:14550:/Users/
ai-sessions/2026-11-28-faz-1-6-teslim.md:16073:/Users/
ai-sessions/2026-11-28-faz-1-6-teslim.md:16620:/Users/
ai-sessions/2026-11-28-faz-1-6-teslim.md:16727:/Users/
ai-sessions/2026-11-28-faz-1-6-teslim.md:19621:/Users/
ai-sessions/2026-11-28-faz-1-6-teslim.md:19717:/Users/
ai-sessions/2026-11-28-faz-1-6-teslim.md:19718:/Users/
ai-sessions/2026-11-28-faz-1-6-teslim.md:19918:/Users/
ai-sessions/2026-11-28-faz-1-6-teslim.md:19918:/Users/
ai-sessions/2026-11-28-faz-1-6-teslim.md:23046:/Users/
ai-sessions/2026-11-28-faz-1-6-teslim.md:23057:/Users/
ai-sessions/2026-11-28-faz-1-6-teslim.md:25717:/Users/

[Showing results with pagination = limit: 20]
```

### Araç çağrısı: SubagentHandback

```
{
 "message": "## Faz 6 kapanış denetimi: R46–R51, R40a, R36f ve D32\n\nDenetlenen kriterlerin çoğu karşılanıyor. D32'nin bütün önlemleri repoda var, ai-sessions/ dosyaları da beklenen yapıda. Kapanıştan önce düzeltilmesi gereken üç nokta var:\n\n1. requirements.md'de durum ve kanıt uyuşmazlığı (R46, R47, R49).\n2. CLAUDE.md sadeleştirilirken bilinen sınırlar kayboldu.\n3. ai-session-export'un koşusu §8'e girmedi.\n\nAyrıntılar aşağıda.\n\nBu oturumda koşulup henüz kayda girmeyen ölçümleri, verdiğin gibi kanıt saydım: CI 46721880657 (d54789e) yedi iş success, scrub-check 0 bulgu, gitleaks temiz.\n\n### Tablo\n\n| ID ve alt madde | Mevcut durum | Önerilen | Kanıt (dosya:satır) | Eksik |\n|---|---|---|---|---|\n| R46: kurulum ve ön koşullar | tamam | tamam | README.md:20-30 | – |\n| R46: kısa mimari özeti (bileşen şeması) | tamam | tamam | README.md:40-86 (mermaid ve servis tablosu) | – |\n| R46: kullanım akışı ve test komutları | tamam | tamam | README.md:32-38, 222-252 | \"Son ölçümler\" 210 web testi diyor, güncel sayı 215 (README.md:248 ve requirements.md:630) |\n| R46: env tablosu, mock ve gerçek LLM seçimi | tamam | tamam | README.md:121-148, 330-350; TestEnvParity (policy/env_test.go:14) | – |\n| R46: sınırlamalar, kapsam dışı, geliştirme fırsatları | tamam | tamam | README.md:275-328. Kullanıcının istediği maddelerin hepsi var: gerçek Claude ile denenmedi (277), sahte modelle ekran görüntüleri (263), A/B'de kazanan yok (288), kendine test gönderimi, sıklık sınırı, sessiz saatler, İYS ve ret talimatı, UCS-2 (308-318) | – |\n| R46: health check ve metrics | tamam | tamam | README.md:88-119. Kodla tutuyor: api.go:97-100, worker.go:51-54, mockprovider.go:154-155, mockllm.go:98-99, nginx.conf:35-38 | – |\n| R46: komutlar R49'a göre, bileşenler kodda | tamam | tamam | TestDocsMentionOnlyExistingMakeTargets (policy/docs_test.go:18). scripts/ ve docs/img/ dosyaları var | §8'de R46 için \"eski → yeni\" kanıt satırı yok (çelişkiler, madde 1) |\n| R47: kararlar, alternatifler, bedel; Ek B | tamam | tamam | DECISIONS.md:12-46 (D0–D32), 1180-1213 (Ek B'nin 8 sorusu, requirements.md:697-706 ile 8/8) | D32'de tek açık alternatif var (DECISIONS.md:1164); \"Seçilmeyenler\" ertelenen kapsam, alternatif değil. §8'de kanıt satırı yok |\n| R48a: CLAUDE.md'nin içeriği | kısmi | tamam | CLAUDE.md:26-30 (dil), 32-86 (dizin haritası), 88-98 (komutlar), 100-145 (değişmez kurallar), 147-207 (tarifler) | – |\n| R48b: amaç, tetiklenme ve doğrulama yazılı | kısmi | tamam | CLAUDE.md:214-225 | – |\n| R48b: her araç bir kez koştu ve sonucu kaydedildi | kısmi | kısmi (kayıttan sonra tamam) | requirements.md:356 (hook'lar, auditor, verify, phase-close); code-reviewer Faz 4 kaydında; ai-session-export: d54789e ve ai-sessions/README.md:13 | ai-session-export'un koşusu §8'de yok. \"Son doğrulama\" sütunu CLAUDE.md'den kaldırıldı; kayıt artık yalnızca §8'de olmalı |\n| R49a: komutlar make ya da compose | tamam | tamam | README; CLAUDE.md:94-96 (`docker compose -p scc-test …`) | – |\n| R49b: docs-check | tamam | tamam | policy/docs_test.go:18, `make test` içinde | – |\n| R49c: temiz klon | tamam | tamam | requirements.md:632 (2973c4c, elle: up, healthy, /healthz, /api/meta, `make test` 150 sn); CI compose smoke işi `.env`'siz up ve api-smoke | Klon `-p scc-fresh` ile koştu (gerekçesi yazılı). Örnek brief'in arayüz akışı klonda değil, CI'da sınandı. README'nin 2973c4c'den sonra değişmediğini commit diff'i olmadan doğrulayamadım |\n| R49d: .env.example eşleşmesi | tamam | tamam | TestEnvParity (policy/env_test.go:14) | – |\n| R50a: oturum export'ları | kısmi | tamam (kullanıcı teyidiyle) | ai-sessions/2026-11-28-faz-1-6-teslim.md; subagents/ 55 dosya (01–55); attachments/ 117 dosya; dökümde 55 ajan bağlantısı ve 117 görüntü referansı | Bkz. bulgu 4. Export, Faz 6 kapanışından önce alındı; bu denetim ve `/phase-close 6` kayıtta olmayacak |\n| R50b: README oturum listesi | kısmi | tamam | ai-sessions/README.md:11-13; tür sayıları dosyalarla tutuyor (code-reviewer 18, Plan 10, general-purpose 10, Explore 10, requirements-auditor 5, web-fetch 1, claude-code-guide 1 = 55) | – |\n| R50c: diğer AI araçları | kısmi | tamam | ai-sessions/README.md:31 | – |\n| R50d: temizlik taraması | kısmi | tamam | TestAISessionsAreClean (policy/docs_test.go:29; ai-sessions test imajında: Dockerfile.dockerignore:14); CI 46721880657; scrub 0. Grep ile: temiz dosyalarda `/Users/<ad>` 0 eşleşme (yalnızca git dışı `.raw/`'da). E-postalar yalnızca `noreply@anthropic.com` ve example.com/example.org | Kriter dışı bir not: bulgu 3 |\n| R51a: erişilebilir repo | kısmi | kısmi (kanıt yok) | README.md:3 (CI rozeti), CI koşusunun varlığı | Repo'nun public olduğu repoda kanıtlanamıyor. requirements.md:266 hâlâ \"repo private\" diyor (Faz 1 kaydı) |\n| R51b: geçmişte gizli bilgi yok, .env yok | kısmi | kısmi | scripts/secrets-scan.sh:15-17 (git geçmişi), .gitignore:2-4, commit-gate; gitleaks temiz | \"`.env` hiç commit edilmedi\" için güncel bir kontrol yok: gitleaks içeriğe bakar, dosya adına bakmaz. Son kayıt Faz 3'ten (requirements.md:359) |\n| R51c: 7 gün içinde teslim | kısmi | açık | Başlangıç requirements.md:238 (2026-11-28) | Teslim anı henüz kayıtlı değil |\n| R40a: paketler ayrık, bağımlılık yönü README'de | kısmi | tamam (düzeltmeyle) | README.md:384-391 | Şema eksik: api→llm (api/api.go:19), worker→idem (worker/run.go:13), llm→httpx (llm/runner.go:15), mockllm→llm (mockllm.go:28) yok. Yönü sınayan bir test de yok |\n| R36f: giriş ve yetki yokluğu README'de | – | tamam | README.md:290 | R36 bütünü (a) yüzünden kısmi kalır (README.md:302) |\n\n### D32 önlemlerinin varlığı\n\nD32'nin saydığı önlemlerin hepsi repoda var.\n\n**Lint (`backend/.golangci.yml`)**\n- forbidigo `time.Sleep` kuralı (36-37) ve `time.Now|Since|Until` kuralı (41-42); karar paketleri 60-63'te sınırlanıyor.\n- nolintlint `require-explanation` ve `require-specific` açık (43-46).\n- `time.Sleep` kullanımı 29; hepsi gerekçeli `//nolint:forbidigo`. D32'deki \"29\" doğru.\n- `campaign/backoff.go:32`'de D9 istisnası var.\n\n**Policy testleri (`backend/internal/policy/guards_test.go`)**\n- TestPanicsAreLoggedByType (56); dört panik logunun dördü de `logx.PanicValue` kullanıyor, api/gate.go:59 dahil.\n- TestRetryAfterIsReadInOnePlace (73); okuyucu httpx/retryafter.go:20, llm ve provider bunu kullanıyor.\n- TestEveryReferenceIsDefined (114), TestStatusEvidenceExists (146), TestRoutesAndScenariosAreDocumented (207).\n\n**Web**\n- `web/src/__tests__/guards.spec.ts`: 409 banner'ı, `@reload` dinleme ve eylem anahtarı.\n- `web/src/__tests__/setup.ts:6` `expect.hasAssertions()`; `web/vite.config.ts:9` setupFiles'a bağlı.\n- `web/eslint.config.js:28-43` no-restricted-imports.\n- `web/src/api/keys.ts` var.\n\n**İki zayıflık**\n- ESLint kuralı yalnızca üç göreli yolu yasaklıyor (`../api/client`, `./client`, `../../api/client`). Daha derin bir göreli yol ya da alias'la `newIdempotencyKey` içe aktarılabilir. `client.ts:60` da anahtar verilmezse kendisi yeni bir anahtar üretiyor.\n- TestStatusEvidenceExists yalnızca §8 satırlarını denetliyor. R tablosundaki \"tamam\"lar denetlenmiyor; çelişkiler listesindeki 1. madde bu yüzden yakalanmadı.\n\n### Bayat ya da çelişen ifadeler\n\n1. **requirements.md:107, 108, 110:** R46, R47 ve R49 \"tamam\" yazıyor. Ama §8'de bu geçişin kanıt satırı yok:\n   - R46 ve R47 Faz 5'te açıktı (requirements.md:593-594).\n   - R49'un son satırı \"kısmi\" (requirements.md:357).\n   - Faz 6 kaydında \"Eski → yeni\" tablosu yok (requirements.md:617-634).\n\n   CLAUDE.md:22'deki \"faz kapanışında, kanıtla\" kuralıyla çelişiyor.\n2. **requirements.md:3:** \"Faz 6 (teslim) sürüyor\". **requirements.md:624, 631:** master 2973c4c ve CI 46693025424. Güncel değerler d54789e ve 46721880657; kapanışta güncellenecek.\n3. **requirements.md:634:** \"R48b ve R50 (oturum kayıtlarının dışa aktarımı…)\" açık görünüyor. Export d54789e'de yapıldı.\n4. **requirements.md:266:** \"repo private\". Faz 1'in tarihsel kaydı, ama R51a'nın son durumunu gösteren yeni bir satır yok.\n5. **DECISIONS.md:739:** \"Katman 1 ve 2'nin metin eşleştirmesi olması bilinen sınır olarak CLAUDE.md'de yazılı\" diyor. Sadeleştirilmiş CLAUDE.md:229 ise \"Ayrıntı ve bilinen sınırlar D18'de\" diyor; iki belge birbirini gösteriyor.\n   - D18'de (DECISIONS.md:710-740) bilinen sınırlar listesi yok.\n   - Eski CLAUDE.md'deki şu sınırlar artık hiçbir yerde yazmıyor:\n     - katmanlar işletim sistemi düzeyinde değil;\n     - `.githooks/pre-commit` dosya araçlarıyla değiştirilebilir;\n     - requirements-auditor komut çalıştıramaz.\n6. **CLAUDE.md:84:** \".github/workflows/ CI: lint, make test, compose smoke, gizli bilgi taraması\" dört işi sayıyor. ci.yml'de yedi iş var (19, 30, 41, 66, 86, 113, 124); D18 (DECISIONS.md:722) ve README.md:252 de yedi diyor.\n7. **README.md:248:** \"210 web testi\". Faz 6 ölçümü 215 (requirements.md:630, 632).\n8. **README.md:387-388:** Bağımlılık şeması eksik (R40a satırındaki dört kenar).\n9. **README.md:378:** scripts/ listesinde smoke-live, image-scan ve secrets-scan yok. Eksik ama yanlış değil.\n\n### En önemli bulgular\n\n1. **requirements.md'de durum ve kanıt uyuşmazlığı (R46, R47, R49):** R tablosu \"tamam\" diyor, §8'de bunu kanıtlayan satır yok. D32'nin TestStatusEvidenceExists'i yalnızca §8'e baktığı için bunu yakalamıyor. Kapanış kaydına R46, R47, R48b, R49 ve R50 için \"eski → yeni\" satırları eklenmeli: CI 46721880657, d54789e, scrub 0, gitleaks temiz ve temiz klon (2973c4c).\n2. **CLAUDE.md sadeleştirilirken bilinen sınırlar kayboldu:** CLAUDE.md:229 ile DECISIONS.md:739 birbirini gösteriyor, içerik ikisinde de yok. Ayrıca CLAUDE.md:84'teki CI listesi bayat. R48a'yı bozmuyor, ama \"kodla ya da birbiriyle çelişen doküman\" hedefine aykırı.\n3. **Dökümde kullanıcının adı geçiyor (R50, kriter dışı):** R50d'nin saydığı türlerde (key, şifre, e-posta, telefon, yerel yol) temiz.\n   - Kullanıcının soyadı, PII taraması yapan grep desenlerinin içinde 5 kez geçiyor: ana döküm satır 14290, 14550, 16073, 16620, 16727.\n   - Adı, bir plan dosyasının adında 3 ajan dökümünde geçiyor: subagents/2026-11-30-15-…:8436, -18-…:811, -20-…:1972.\n   - Skill yalnızca `whoami`, git `user.name`, e-posta ve ev dizinini değiştirdiği için bunlar kaldı. GitHub kullanıcı adı zaten public, ama ai-sessions/README.md:6 \"kullanıcı adı … değiştirilir\" diyor. Kullanıcının bilgisine sunulmalı.\n4. **\"Tüm oturumlar\" (R50a) kullanıcıya teyit ettirilmeli:** Aynı ajan dökümlerindeki `ls` çıktısında, Faz 1 gereksinimleriyle ilgili başka bir oturum kimliğine ait bir plan dosyası görünüyor (`faz-1-gereksinimler-…-of-d91f6c9e…`, 28 Kasım). Ana dökümde bu kimlik geçmiyor. Dosya adındaki kimliğin bir oturum kimliği olup olmadığını bilemiyorum. Yine de ayrı bir Faz 1 oturumu olduysa export'ta yok; kullanıcı teyit etmeli.\n5. **Kalan gerçek açıklar:**\n   - R51a: public erişimin kaydı yok.\n   - R51b: `.env`'in geçmişte olmadığının güncel kontrolü yok.\n   - R51c: teslim anı kayıtlı değil.\n   - R40c (jsonx %69) ve R36a (imajlarda gizli bilgi taraması) bilerek açık; README.md:302-303'te yazılı.\n\n### Öncelikli düzeltmeler\n\n- **R46, R47, R49, R48b, R50:** Faz 6 kaydına kanıtlı bir \"Eski → yeni\" durum tablosu ekle (CI 46721880657, d54789e, scrub 0, gitleaks, temiz klon). requirements.md:3, 624, 631 ve 634'ü güncelle.\n- **R48a, R47:** CLAUDE.md:229 ile DECISIONS.md:739'daki karşılıklı atfı çöz; bilinen sınırları D18'e ya da CLAUDE.md'ye geri yaz. CLAUDE.md:84'teki CI listesini yedi işe çıkar.\n- **R50, R40a:** Dökümdeki ad ve soyad kalıntısını kullanıcıya sor, gerekirse `<redacted>` yap ve scrub-check'i yeniden koş. README.md:387-388'deki bağımlılık şemasına eksik dört kenarı ekle.\n\n### İlgili dosyalar\n- ~/Desktop/case_study_claude/docs/requirements.md\n- ~/Desktop/case_study_claude/README.md\n- ~/Desktop/case_study_claude/CLAUDE.md\n- ~/Desktop/case_study_claude/DECISIONS.md\n- ~/Desktop/case_study_claude/ai-sessions/README.md\n- ~/Desktop/case_study_claude/ai-sessions/2026-11-28-faz-1-6-teslim.md\n- ~/Desktop/case_study_claude/backend/.golangci.yml\n- ~/Desktop/case_study_claude/backend/internal/policy/guards_test.go\n- ~/Desktop/case_study_claude/backend/internal/policy/docs_test.go\n- ~/Desktop/case_study_claude/web/eslint.config.js\n- ~/Desktop/case_study_claude/web/src/__tests__/guards.spec.ts\n- ~/Desktop/case_study_claude/web/src/__tests__/setup.ts\n- ~/Desktop/case_study_claude/web/src/api/keys.ts\n- ~/Desktop/case_study_claude/scripts/secrets-scan.sh"
}
```

#### Araç sonucu

```
{"success":true,"message":"Report delivered to your caller."}
```
