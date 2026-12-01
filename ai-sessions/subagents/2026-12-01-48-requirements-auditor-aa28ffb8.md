# Ajan 48: requirements-auditor — Audit Faz 5 requirements

Başlangıç 2026-12-01 14:39:54 · model claude-opus-5-5 · ana oturumdaki çağrı `toolu_017VyMue86t1iqUpExy2S92c`

## Görev · 2026-12-01 14:39:54

Faz 5 kapanış denetimi. Repo: ~/Desktop/case_study_claude. Kaynaklar: docs/requirements.md (§1 matris, §8 Faz 4 kaydı ve oradaki "Açık kalanlar — Faz 5" listesi), DECISIONS.md (D25–D31 ve Faz 5 revizyonları), docs/architecture.md (§10 S1–S39), docs/api.md, README.md, CLAUDE.md.

Fazın hedefi (kullanıcı): kalan bütün geliştirme işi bu fazda biter; sonrasında yalnızca bağımsız inceleme ve teslim (Faz 6) kalır. Faz 6'ya bilinçli bırakılanlar: R46 README'nin tamamı, R47 DECISIONS gözden geçirmesi, R48b ve R50 oturum kayıtları (ai-session-export), R49c README adımlarıyla temiz klon, R51 repo erişimi.

Denetlenecek R kimlikleri (alt madde düzeyinde, kabul kriterine karşı): R1b, R3c, R4a, R4f, R8d, R14c, R15a–c, R16c, R17f, R17g, R19f, R20d, R22, R26f, R28d, R28f, R32a, R32d, R35a–f, R36a, R36f, R36g, R37a–c, R38b, R39a–f, R40c, R45, R52, R53, R54, R57, R61. Ayrıca R55'in durumunun hâlâ geçerli olduğunu kontrol et.

Her biri için: önerilen durum (tamam / kısmi / açık), kanıt (test adı ve dosya:satır, ya da doküman yeri), eksik kalan kısım. "tamam" yalnızca bir test ya da repoda kayıtlı bir ölçümle olur. Komut çıktısı göremezsin; bu oturumda koşulan ölçümler (make verify, chaos, scale-check, CI) henüz requirements.md'ye yazılmadı; DECISIONS ve README'de yazan ölçümleri kanıt olarak kullanabilirsin, yazmıyorsan "ölçüm kaydı yok" de. requirements.md'deki mevcut Durum sütununu da oku; bayat satırları (ör. R22, R35, R37, R45, R52, R57) ayrıca listele. Sonuç: tek tablo (ID, mevcut durum, önerilen durum, kanıt, eksik) ve sonunda önemli bulguların kısa listesi. Dosya değiştirme.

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

### Araç çağrısı: Grep

```
{
 "pattern": "^#|^\\| \\*?\\*?R(1|3|4|8|14|15|16|17|19|20|22|26|28|32|35|36|37|38|39|40|45|52|53|54|55|57|61)\\b",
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
31:| R1 | F | Pazarlamacı doğal dille brief yazıp kampanya taslağı oluşturur; kampanyalar listelenir | 10–2.000 karakterlik brief kabul edilir; boş, yalnız boşluk ya da 2.000'i aşan brief → 422 ve alanın altında Türkçe hata; geçerli brief ile `draft` kampanya oluşur ve listede durumuyla görünür; sayfa yenilenince kampanya URL'den geri yüklenir | C §İş bağlamı, §Kullanıcı akışı | | MVP | kısmi |
33:[Omitted long matching line]
34:[Omitted long matching line]
38:### 1.2 İçerik
43:[Omitted long matching line]
50:### 1.3 Gönderim
54:[Omitted long matching line]
55:[Omitted long matching line]
56:[Omitted long matching line]
57:[Omitted long matching line]
59:[Omitted long matching line]
61:### 1.4 Takip
65:[Omitted long matching line]
67:| R22 | F | Metrics endpoint'i | (a) `GET /metrics` Prometheus metin formatında 200 (API ve worker için); (b) en az: kanal × durum gönderim sayaçları, sağlayıcı yanıt kodu sayaçları, retry sayacı, kuyruk derinliği, LLM çağrı sayısı / gecikme / doğrulama hatası; (c) test kampanyası sonrası sayaçlar DB sayılarıyla eşleşir (Y20) | C §Takip; (b, c) T | | MVP | açık |
70:### 1.5 LLM entegrasyonu
76:[Omitted long matching line]
78:[Omitted long matching line]
82:| R32 | NF | LLM çağrılarının izlenebilirliği, prompt sürümleme | (a) Her çağrı için kayıt: kampanya, adım, prompt sürümü, model, gecikme, token kullanımı, deneme sayısı, sonuç sınıfı, ham çıktı; (b) R22'deki LLM metrikleri; (c) kayıtlarda key yok; (d) kampanya detayında "AI ne üretti / ne doğrulandı" görünümü | T (C §Değerlendirme: LLM %25; B §Mimari: sürdürülebilirlik) | | MVP (d: Bonus) | kısmi |
84:### 1.6 Fonksiyonel olmayan
90:[Omitted long matching line]
91:[Omitted long matching line]
92:| R37 | NF | Ölçeklenebilirlik | (a) Kitle sayımı ve kuyruğa alma DB içinde toplu yapılır (alıcılar uygulama belleğine tek tek yüklenmez); çoklu worker davranışı DECISIONS.md'de açıklanır; (b) `SEED_USERS=100000` ile sayım ≤ 2 sn, kuyruğa alma ≤ 30 sn; ölçülüp README'ye yazılır; (c) 2 worker replikasıyla R15 ve R16 testleri geçer | B §Mimari ("ölçeklenebilirlik"); C §İş bağlamı ("milyonlarca kişiye") | ◆ | MVP (a); Bonus (b, c) | açık |
93:| R38 | NF | Yapılandırılmış loglar | (a) JSON log, İngilizce; (b) her satırda `request_id`, ilgili satırlarda `campaign_id` / `message_id`; (c) PII maskeli (R36e); (d) log seviyesi env ile | T (C §Takip; B §Kısıtlar: log İngilizce) | | MVP | kısmi |
94:[Omitted long matching line]
95:| R40 | NF | Modüler yapı ve kod kalitesi | (a) Backend paketleri sorumluluğa göre ayrık, bağımlılık yönü README'de; (b) `make lint` 0 hata (Go ve frontend lint/tip kontrolü); (c) çekirdek paketlerde (segment, şablon/limit, gönderim, LLM ayrıştırma) satır kapsamı ≥ %70 | B §Proje yapısı; C §Değerlendirme (Test ve kod kalitesi %15) | ◐ | MVP | kısmi |
97:| R61 | NF | Teknoloji kısıtları | Frontend Vue.js, backend Go, LLM Claude API; başka backend dili ya da LLM sağlayıcısı yok (doğrulama: backend kodu Go modülünde, frontend Vue projesinde; bağımlılık listelerinde Anthropic SDK'sı dışında LLM SDK'sı yok) | C §Teknoloji, başlık ("LLM Claude API"); ◆ Go seçimi: B §Kısıtlar; §7 | ◐ | MVP | açık |
99:### 1.7 Teslimat ve süreç
106:| R45 | NF | Olumsuz senaryo testleri | En az: geçersiz LLM çıktısı sınıfları (R24), segment enjeksiyonu (R3), limit aşımı (R8, R9), bilinmeyen değişken (R10), izinsiz alıcı (R6), sağlayıcı 5xx/429/zaman aşımı (R17), çökme (R35), eşzamanlı istek (R33), geçersiz durum geçişi (R34); ayrıca architecture.md §10'daki kayıp ve çift gönderim senaryolarının (S1–S39) her biri en az bir testle karşılanır; test adları senaryoyu anlatır | B §Test ("olumlu ve olumsuz senaryolar birlikte") | ◆ | MVP | açık |
114:### 1.8 Bonus (case'te listelenenler)
118:| R52 | F | Zamanlanmış gönderim | İleri tarihli gönderim planlanır; zamanı gelince tam bir kez başlar (çoklu replika dahil); zamanı gelmeden iptal edilebilir; saatler Europe/Istanbul gösterilir; planlanan zamandan en fazla ±5 sn sapmayla başlar, yeniden başlatmada kaybolmaz, geçmiş tarih reddedilir | C §Bonus | | Bonus | açık |
119:| R53 | F | A/B varyantları | Kanal başına 2 varyant üretilir, her biri ayrı doğrulanır; kitle deterministik bölünür (aynı alıcı hep aynı varyant, iki kanalda da; bölme kişiye göre md5 ile, yaklaşık yarı yarıya, kolların payı dashboard'da görünür. 2026-12-01'de kullanıcı kararıyla D30'a göre revize edildi; önceki ölçüt "varyant büyüklükleri farkı ≤ %2" idi); dashboard varyant bazında gösterir | C §Bonus | | Bonus | açık |
120:| R54 | F | Kullanıcının diline göre içerik | Seed'de dil alanı (tr/en); her dil için varyant üretilir ve ayrı doğrulanır; alıcı kendi dilindeki varyantı alır; desteklenmeyen dil → tr | C §Bonus | | Bonus | açık |
121:| R55 | NF | CI pipeline | Her push/PR'da lint + `make test` + compose smoke test (`up` → healthcheck → örnek akış); kırmızı test pipeline'ı kırar; README'de durum rozeti | C §Bonus; B §Test | | Bonus | tamam |
123:### 1.9 Ek bonus adayları (kaynaklarda yok, önerim)
128:| R57 | NF | Tarayıcı tabanlı E2E | Playwright ile örnek brief'ten `completed`'a tek senaryo (ör. `make e2e`) | B §Test ("FE–BE akışı") | ◆ | Bonus | açık |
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
347:| **R19** | kısmi | (a)–(e): TestShapeOfTheData, TestGenerateIsDeterministicAndPinned, TestRunIsIdempotent, TestConcurrentRunsLoadOnce, TestTimeShiftKeepsTheSampleBriefWorking, TestSampleBriefAudience (SMS 192, e-posta 215), TestEdgeCasesAreAtFixedIDs. (f): +90 500 0xx bloğunun kullanılmadığı bir varsayım (D17). |
350:| **R28** | kısmi | (a): TestEnvParity, TestGitignoreKeepsEnvFilesOut, TestSandboxHasNoDotEnv, TestResolve. Diğerleri sonraki faz. |
351:| **R36** | kısmi | (a): secrets-scan ve CI 0 bulgu, TestDockerignoresKeepEnvFilesOut. (e): TestPersonalDataIsMasked, TestMaskPersonal. İmaj taraması ve diğer alt kriterler sonraki faz. |
352:| **R40** | kısmi | (b): `make lint` 0 hata (golangci-lint, ESLint, vue-tsc). (a), (c) sonraki faz. |
360:| **R55** | kısmi | push ve PR tetikleyicisi, lint, `make test`, compose smoke, rozet (TestCIWorkflow, üç yeşil koşu). Kırmızı pipeline koşusu yok; örnek akış sonraki faz. |
372:### Faz 4 — Uçtan uca akış (2026-11-30, tag `faz-4`)
427:| **R1** | kısmi | (a) TestBriefRules; (c) TestCreateIsIdempotent, TestListPagesNewestFirst, campaign-list.spec; (d) kampanya sayfası URL'den yüklenir. (b) hata alanın altında değil, formun altındaki uyarıda; NewCampaignView testi yok. |
429:| **R3** | kısmi | (a) TestInvalidRulesAreRejectedWithPaths; (b) TestCompiledSQLHoldsNoValues, TestInjectionValueStaysLiteral, api-smoke; (d), (e), (f) testli. (c)'nin ≤50 değer sınırı testsiz. |
430:| **R4** | kısmi | (b) TestCountMatchesTheReferenceQuery; (c) TestSendQueuesTheReachableAudience, TestFrozenAudienceMatchesTheCount; (d) 5.000 kullanıcıda ≤1 sn testi; (e) TestApproveRefusesAnEmptyAudience, TestSendRollsBackAnEmptyAudience. (a) ve (f)'nin arayüz kısmı testsiz. |
434:| **R8** | kısmi | (a) TestLimitsInTheWorstCase, TestPutContentChecks; (b) ortak vektörler; (c) TestContentScenariosForLimitsAndVariables; (e) content-stream.spec; (f) TestTheApprovedFooterGoesOut. (d)'nin düzenleyicide "aşımda kaydet pasif" kısmı testsiz. |
436:| **R14** | kısmi | (a) TestSendOfTheWholeSeedIsQuick, api-smoke 15 ms, CI 21 ms; (b) TestExpandCreatesTheMessagesOnce, worker testleri, e2e; (d) yalnızca mock sağlayıcı adresi, TestComposeRules. (c) Faz 5. |
437:| **R15** | kısmi | Mekanizma ve (d): TestSlotsAreSpaced, TestBatchFitsTheLease, TestTwoWorkersShareTheLimit, send-check'te tepe ≤ 100. (a)–(c) Faz 5. |
438:| **R16** | kısmi | (a), (b), (d) ve (c)'nin hata enjeksiyonu kısmı: TestSendQueuesTheReachableAudience, TestAcceptOnceThenReplay, TestParallelSendsMakeOneRun, e2e. Çökme kısmı Faz 5. |
439:| **R17** | kısmi | (a)–(e) testli (TestClassifyFollowsD4, TestBackoffIsDeterministicAndBounded, TestRetryAfterIsHonored, TestRejectionIsNotRetried, TestPermanentFailureStopsAtSix). (f)'nin bağlantı hatası kısmı ve (g) Faz 5. |
441:| **R20** | kısmi | (a)–(c), (e) testli; (d) Vitest ve elle deneme (api yeniden başlarken 1 sn'de "Canlı"). Yığın testi Faz 5. |
445:| **R26** | kısmi | (a)–(e): TestSlowAnswerTimesOut, TestStreamTimers, TestRateLimitHonoursRetryAfter, TestSDKRetriesAreOff, TestRefusalIsNotRetried, TestAuthAndRejectedRequestsAreNotRetried, TestContentClientDisconnect. (f) Faz 5. |
447:| **R28** | kısmi | (b), (c), (e), (g) eklendi: TestResolve, TestClientWireContract, TestGoldenSegmentRequest, TestGoldenContentRequest, app.spec. (d) Faz 5, (f) Faz 6. |
450:| **R32** | kısmi | (a) çağrı kaydı testli; gecikme ve token alanları testte okunmuyor. (c) kayıtta key yok (yapısal). (b) Faz 5, (d) bonus. |
453:| **R36** | kısmi | (b) her uç için olumsuz test; (c) lint ve TestCompiledSQLHoldsNoValues; (d) TestGateRefusesForeignAndMalformedRequests; (e) TestPersonalDataIsMasked. (a) imaj taraması, (f), (g) sonra. |
454:| **R38** | kısmi | (b) kodda; log alanları ve `X-Request-ID` testsiz. |
455:| **R39** | kısmi | (b) onay, gönder ve üretim düğmeleri testli; oluştur ve kaydet testsiz. Diğer alt maddeler sonra. |
460:| **R55** | tamam | Push ve PR'da lint, `make test`, compose smoke ve örnek akış (api-smoke); kırmızı koşular pipeline'ı kırdı (üç koşu, nedenleriyle); rozet. |
479:## Ek A — İzlenebilirlik
540:## Ek B — Review görüşmesinde beklenen sorular (yanıtları DECISIONS.md'de)
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/docs/requirements.md",
 "offset": 25,
 "limit": 110,
 "allow_large": true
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
119	| R53 | F | A/B varyantları | Kanal başına 2 varyant üretilir, her biri ayrı doğrulanır; kitle deterministik bölünür (aynı alıcı hep aynı varyant, iki kanalda da; bölme kişiye göre md5 ile, yaklaşık yarı yarıya, kolların payı dashboard'da görünür. 2026-12-01'de kullanıcı kararıyla D30'a göre revize edildi; önceki ölçüt "varyant büyüklükleri farkı ≤ %2" idi); dashboard varyant bazında gösterir | C §Bonus | | Bonus | açık |
120	| R54 | F | Kullanıcının diline göre içerik | Seed'de dil alanı (tr/en); her dil için varyant üretilir ve ayrı doğrulanır; alıcı kendi dilindeki varyantı alır; desteklenmeyen dil → tr | C §Bonus | | Bonus | açık |
121	| R55 | NF | CI pipeline | Her push/PR'da lint + `make test` + compose smoke test (`up` → healthcheck → örnek akış); kırmızı test pipeline'ı kırar; README'de durum rozeti | C §Bonus; B §Test | | Bonus | tamam |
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
 "file_path": "~/Desktop/case_study_claude/docs/requirements.md",
 "offset": 372,
 "limit": 110
}
```

#### Araç sonucu

```
372	### Faz 4 — Uçtan uca akış (2026-11-30, tag `faz-4`)
373	
374	**Yapılanlar**
375	
376	- **M0, temeller:** `textx` (NFC, rune sayımı ve kırpma, Türkçe harf katlama, GSM-7/UCS-2) ve Go ile Vitest'in ortak test vektörleri; migration 00003–00004 (kampanya, sürümler, mesaj kuyruğu, hız sınırı, idempotency, LLM kayıtları, mock şeması), yetki matrisi ve rol sınırları; seed'li test şablonu ve saat yardımcıları; Go SDK v2 istemcisi ve sözleşme testi; Türkçe harf ve SQL'de `fmt.Sprint*` lint kuralları; Pinia.
377	- **M1, istek kapısı ve kampanya:** Host, Origin, JSON, Idempotency-Key ve gövde sınırı; hata kayıt defteri; kampanya durum makinesi ve CAS'lı depo; elle kural (doğrulama, kanonikleştirme, parametreli derleme, sayım); canlı hub, `/stats`, `/events`; arayüzde liste, yeni kampanya ve kampanya sayfası; api-smoke v1.
378	- **M2, LLM ile kitle:** `segment.v1` prompt'u; retry ve onarım döngüsü (adım başına ≤ 5 çağrı) ve `llm_calls`; üretim kirası; mock-llm (gerçek API'nin istek denetimleri, Türkçe kitle beyni, `[mock:…]` senaryoları, SQL enjeksiyonu senaryosu); arayüzde kitle bölümü; R44 testi doğdu.
379	- **M3, içerik:** `content` paketi (şablon, tek geçişli render, en kötü durum, sınırlar, R12 doğruluk uyarıları, abonelik bağlantısı); `jsonx.FieldStream`; akışlı çağrı ve zamanlayıcılar; `POST /content` (SSE), `PUT /content`, önizleme; mock-llm stream'i, `wrong_discount` ve `invented_link`; arayüzde içerik bölümü.
380	- **M4, onay, gönderim, dashboard:** onay (hazır olma, uyarıların tek tek kabulü, gerekçe); gönder (kitle `send_audiences`'e dondurulur, mesajları worker'ın genişletmesi oluşturur); `dispatch` (kiralama, hazırlık, GCRA, D4 sınıflandırması, token'lı yazım, belirsiz sonuç sorgusu); mock-provider'ın tamamı; `send_attempts`; dashboard'da istek/sn ve gönderildi/sn; demo brief; `make send-check`; api-smoke v4.
381	- **M5, toparlama:** belgeler bağımsız bir okumayla koda karşı denetlendi, yaklaşık 35 kayma düzeltildi; CLAUDE.md'ye M4'ün tarifleri.
382	- **Kapanış düzeltmeleri** (kullanıcının seçimiyle, önce kırmızı testle):
383	  - İçerik üretilemezse arayüzde elle yazma yolu (R25c).
384	  - Büyük harfli şemalı ya da süslü parantezli CTA (D15).
385	  - send-check'in yalnızca sağlayıcıya ulaşan denemeleri sayması (D24).
386	  - 408'in geçici sayılması (D4).
387	  - Testler: limit ve değişken senaryoları, demo sayıları, dondurulmuş SMS altbilgisi, sayım = dondurulan kitle.
388	
389	**Kararlar ve kayıt yerleri**
390	
391	| Karar | Kayıt yeri |
392	|---|---|
393	| API sözleşmesi ve istek kapısı | D19 |
394	| LLM istemcisi; effort `low`; sunucu tarafı refusal fallback açık | D20, D6 revizyonu |
395	| mock-llm ve api-smoke; brief içinde `[mock:…]` yönergesi | D21 |
396	| İçerik ve doğruluk kontrolleri; `%30`, `% 30`, `30%` ve `yüzde 30` aynı değer | D22 |
397	| Akışlı içerik üretimi | D23 |
398	| Gönderim hattı; dashboard'da iki hız; iki kontrol; demo brief | D24 |
399	| R14a: ölçüm önce üretim derlemesine taşındı, CI'da tutmadı; ardından asenkron genişletme ve gönderde dondurulan kitle | D24, D8, D1, D0 revizyonları |
400	| Kod incelemesi bulgularının düzeltilmesi: M2, M3 ve M4'te (14) hepsi; genişletmede (8) hepsi; kapanışta seçilenler | D2, D4, D8, D15, D21, D22, D24 revizyonları |
401	| Kapanışta kalan bulgular Faz 5'e | Bu kayıt |
402	| Çalışma `faz-4` dalında; master'a alınış kullanıcı kararı | Bu kayıt |
403	
404	**Kanıtlar** (kapanış düzeltmeleriyle aynı kod, `f7dcfd7`; aksi yazılmadıkça)
405	
406	| Kanıt | Sonuç |
407	|---|---|
408	| `make verify` | exit 0, 296 sn: lint 64 sn (golangci-lint, ESLint, vue-tsc, actionlint), test 85 sn, stack 8 sn (6/6 healthy, migrate-seed 0, smoke 12/12), api-smoke 139 sn |
409	| api-smoke v4 (verify içinde) | 41 kontrol, 0 FAIL. Örnek brief: kural ve sayılar referans SQL'le aynı (SMS 192, e-posta 215), içerik akışı tamponsuz (ilk bayt 0,009 sn, son 4,35 sn), R12 senaryoları, onay, gönder, `completed`. Demo brief: dashboard kanal başına en çok 89 istek/sn gösterdi (sınır 90). Bütün seed'e gönder 15 ms (R14a). Üç kampanyada send-check: gönderildi = sağlayıcının kabulü, çift 0, sağlayıcının kendi 429'u 0 |
410	| `make test`, üç ardışık koşu | 85, 83, 88 sn; üçü de exit 0, her birinde 30 Go paketi ve 109 web testi (R43e, R43f) |
411	| `make docs-check`, `make scrub-check` | exit 0; 0 bulgu |
412	| `make secrets-scan` | git geçmişi 23 commit: sızıntı yok |
413	| GitHub Actions (ubuntu-24.04, amd64) | 46390430250, 46410089334, 46469769205, 46476395565: dört iş success. Kırmızı koşular ve nedenleri: 46449519746 (R14a, `-race` altında 851 ms), 46453504963 (R14a, CI'ın üretim derlemesinde 1.148 ms), 46466650813 (worker testlerinde 300 ms'lik sağlayıcı zaman aşımı); düzeltmeleri D24 ve `c0e1a98` |
414	| R14a ölçümleri | Senkron gönder: yerel 343–368 ms, CI'da `-race` 851 ms, CI üretim derlemesi 1.148 ms. Asenkron gönder: yerel 13–15 ms, CI üretim derlemesi 21 ms |
415	| Tarayıcı | M2: örnek brief'in kuralı ve sayıları, SQL enjeksiyonu hata ekranı. M3: canlı akış, R12 uyarıları, 40 karakterlik adla önizleme. M4: uyarıların kabulü ve gerekçe, gönder diyaloğu, demo brief'te kanal başına 89,8 ve 89,4 istek/sn, `completed` |
416	| Elle denemeler | `[mock:invalid_json_once]` → arayüzde "2 denemede üretildi" (`llm_calls`: initial/invalid, repair/valid). 7.035 mesajlık gönderim sürerken `docker compose restart api`: dashboard 0,5 sn'de "yeniden bağlanıyor", 1 sn'de yeniden "Canlı"; gönderim tamamlandı, send-check gönderildi = kabul (SMS 3.353, e-posta 3.682), çift 0, kendi 429'u 0, tepe 93/92 |
417	| Commit mesajları | Faz 4'ün commit'lerinde ASCII dışı karakter 0 (R41) |
418	| Git geçmişinde env dosyası | yalnızca `.env.example` (R51b) |
419	| Sürümler | yerel Docker Engine 29.9.3 (linux/arm64) ve Compose v5.7.1; CI ubuntu-24.04 runner |
420	| Bağımsız denetim | requirements-auditor: Faz 4'ün R kimlikleri, alt madde düzeyinde. code-reviewer: M2, M3, M4 ve genişletmede birer koşu; kapanışta fazın 181 kod dosyası (kritik ve yüksek yok; 2 orta, 8 düşük) |
421	| `scripts/clean-clone-check.sh` (arm64, `f7dcfd7`) | exit 0, 97 sn: `.env`'siz up, port 8099 (`WEB_PORT`), smoke 12/12 (6/6 healthy, migrate-seed 0, postgres'in host portu yok), yeniden başlatmada seed aynı (5.000 kullanıcı, 10.790 olay), klonda `make test`: 30 Go paketi ve 109 web testi (R42a, R42d, R42f, R49c) |
422	
423	**Durum güncellemesi**
424	
425	| ID | Yeni durum | Kanıt |
426	|---|---|---|
427	| **R1** | kısmi | (a) TestBriefRules; (c) TestCreateIsIdempotent, TestListPagesNewestFirst, campaign-list.spec; (d) kampanya sayfası URL'den yüklenir. (b) hata alanın altında değil, formun altındaki uyarıda; NewCampaignView testi yok. |
428	| **R2** | tamam | (a) TestValidRuleIsAccepted, TestInvalidRulesAreRejectedWithPaths; (b) TestBrainSampleBrief, TestSampleBriefRule, e2e, api-smoke; (c) TestBrainPatterns, TestWarnings, segment-generate.spec, onayda kabul (send-flow.spec); (d) TestUninterpretableBriefChangesNothing; (e) TestGoldenSegmentRequest. |
429	| **R3** | kısmi | (a) TestInvalidRulesAreRejectedWithPaths; (b) TestCompiledSQLHoldsNoValues, TestInjectionValueStaysLiteral, api-smoke; (d), (e), (f) testli. (c)'nin ≤50 değer sınırı testsiz. |
430	| **R4** | kısmi | (b) TestCountMatchesTheReferenceQuery; (c) TestSendQueuesTheReachableAudience, TestFrozenAudienceMatchesTheCount; (d) 5.000 kullanıcıda ≤1 sn testi; (e) TestApproveRefusesAnEmptyAudience, TestSendRollsBackAnEmptyAudience. (a) ve (f)'nin arayüz kısmı testsiz. |
431	| **R5** | tamam | rule-list.spec, TestRegenerateAfterEditingTheBrief, segment-generate.spec, TestPutSegmentCountsTheAudience. |
432	| **R6** | tamam | TestCountMatchesTheReferenceQuery, TestBriefCannotBypassConsent, TestPrepareSkipsAndRendersOnce, TestFrozenAudienceIsWhatIsQueued, e2e (izinsize 0), api-smoke, TestEdgeCasesAreAtFixedIDs. |
433	| **R7** | tamam | (a) TestGenerateContentForTheSampleBrief; (b) TestStreamDeliversEarlyAndOften, content-stream.spec; (c) TestDiscardedDraftCarriesNoRawOutput; (d) TestMidStreamErrorSavesNothing, TestContentClientDisconnect; (e) api-smoke (ilk bayt 0,009 sn, son 4,35 sn); (f) TestContentRequestCarriesToneAndNoPersonalData. |
434	| **R8** | kısmi | (a) TestLimitsInTheWorstCase, TestPutContentChecks; (b) ortak vektörler; (c) TestContentScenariosForLimitsAndVariables; (e) content-stream.spec; (f) TestTheApprovedFooterGoesOut. (d)'nin düzenleyicide "aşımda kaydet pasif" kısmı testsiz. |
435	| **R9**–**R13** | tamam | requirements-auditor'ün alt madde tabloları; e2e'de her içerik onaylanan sürümün yeniden render'ına bayt bayt eşit (R13d). |
436	| **R14** | kısmi | (a) TestSendOfTheWholeSeedIsQuick, api-smoke 15 ms, CI 21 ms; (b) TestExpandCreatesTheMessagesOnce, worker testleri, e2e; (d) yalnızca mock sağlayıcı adresi, TestComposeRules. (c) Faz 5. |
437	| **R15** | kısmi | Mekanizma ve (d): TestSlotsAreSpaced, TestBatchFitsTheLease, TestTwoWorkersShareTheLimit, send-check'te tepe ≤ 100. (a)–(c) Faz 5. |
438	| **R16** | kısmi | (a), (b), (d) ve (c)'nin hata enjeksiyonu kısmı: TestSendQueuesTheReachableAudience, TestAcceptOnceThenReplay, TestParallelSendsMakeOneRun, e2e. Çökme kısmı Faz 5. |
439	| **R17** | kısmi | (a)–(e) testli (TestClassifyFollowsD4, TestBackoffIsDeterministicAndBounded, TestRetryAfterIsHonored, TestRejectionIsNotRetried, TestPermanentFailureStopsAtSix). (f)'nin bağlantı hatası kısmı ve (g) Faz 5. |
440	| **R18** | tamam | TestFaultRollIsDeterministic, TestAcceptOnceThenReplay, TestSameKeyWhileProcessingIs409, TestStaleReservationTakeover, TestLateAcceptAfterTakeoverIsRejected, TestStatusAndInspection, TestEnvParity. |
441	| **R20** | kısmi | (a)–(c), (e) testli; (d) Vitest ve elle deneme (api yeniden başlarken 1 sn'de "Canlı"). Yığın testi Faz 5. |
442	| **R21** | tamam | TestStatsAndEvents, TestGateRefusesForeignAndMalformedRequests, docs/api.md. |
443	| **R24** | tamam | TestInvalidRulesAreRejectedWithPaths, TestBrokenOutputIsRepairedThenRejected, TestRefusalIsNotRetried, TestMidStreamErrorSavesNothing. |
444	| **R25** | tamam | (a) TestBrokenOutputIsRepairedThenRejected; (b) TestInvalidOnceIsRepaired, TestGenerateShowsTheRepair ve elle deneme; (c) TestSQLInjectionInAGeneratedRuleIsRefused (3 deneme, kampanya değişmez) ve content-stream.spec'te elle yazma yolu. |
445	| **R26** | kısmi | (a)–(e): TestSlowAnswerTimesOut, TestStreamTimers, TestRateLimitHonoursRetryAfter, TestSDKRetriesAreOff, TestRefusalIsNotRetried, TestAuthAndRejectedRequestsAreNotRetried, TestContentClientDisconnect. (f) Faz 5. |
446	| **R27** | tamam | (a) `make test` key'siz üç koşu; (b) TestSandboxHasNoEgress; (c) bütün senaryolar testli, TestContentScenariosForLimitsAndVariables dahil. |
447	| **R28** | kısmi | (b), (c), (e), (g) eklendi: TestResolve, TestClientWireContract, TestGoldenSegmentRequest, TestGoldenContentRequest, app.spec. (d) Faz 5, (f) Faz 6. |
448	| **R29** | tamam | (a) CI'ın compose smoke işi ve yerel api-smoke, key'siz; (b) TestBrainSampleBrief, TestContentBrain; (c) TestStreamWireFormat; (d) `[mock:…]` testleri; (e) TestBrainDoesNotInvent. |
449	| **R30**, **R31** | tamam | TestSQLInjectionInAGeneratedRuleIsRefused, "as text" bileşen testleri, TestBriefCannotBypassConsent, TestNoPersonalDataReachesTheLLM; TestCanonicalization, TestStdlibCaseRulesAreNotTurkish. |
450	| **R32** | kısmi | (a) çağrı kaydı testli; gecikme ve token alanları testte okunmuyor. (c) kayıtta key yok (yapısal). (b) Faz 5, (d) bonus. |
451	| **R33** | tamam | TestCreateIsIdempotent, TestApproveReplayNeedsTheSameVersion, TestParallelSendsMakeOneRun, TestConcurrentEditsOneWins, TestConcurrentGenerationIsRefused; `-race` ile üç koşu. |
452	| **R34** | tamam | TestTransitionTable, TestMessageTransitionTable, TestMessageWritesFollowTheTable, TestStatusWritesOnlyInStateMachines. |
453	| **R36** | kısmi | (b) her uç için olumsuz test; (c) lint ve TestCompiledSQLHoldsNoValues; (d) TestGateRefusesForeignAndMalformedRequests; (e) TestPersonalDataIsMasked. (a) imaj taraması, (f), (g) sonra. |
454	| **R38** | kısmi | (b) kodda; log alanları ve `X-Request-ID` testsiz. |
455	| **R39** | kısmi | (b) onay, gönder ve üretim düğmeleri testli; oluştur ve kaydet testsiz. Diğer alt maddeler sonra. |
456	| **R42** | tamam | (a) arm64 temiz klon (`f7dcfd7`) ve amd64 CI; (b) 6/6 healthy, migrate-seed 0; (c) örnek akış (api-smoke ve tarayıcı); (d) temiz klonda yeniden başlatma, seed aynı; (e) README; (f) temiz klonda `WEB_PORT=8099`. |
457	| **R43** | tamam | (a) backend, frontend ve API düzeyi uçtan uca test (R44) tek komutta; (b), (c), (d) Faz 3'teki kanıtlar; (e) üç ardışık koşu; (f) 83–88 sn. |
458	| **R44** | tamam | TestSampleBriefEndToEnd: varsayılan hata enjeksiyonu altında `completed`, mesaj = kitle, çift 0, izinsize 0, SMS ≤ 160, konu ≤ 80, bayt bayt yeniden render, send-check. |
459	| **R48** | kısmi | (a) M4 tarifleri ve docs-check. (b) ai-session-export hiç koşmadı. |
460	| **R55** | tamam | Push ve PR'da lint, `make test`, compose smoke ve örnek akış (api-smoke); kırmızı koşular pipeline'ı kırdı (üç koşu, nedenleriyle); rozet. |
461	
462	**Açık kalanlar**
463	
464	- **Faz 5:**
465	  - Gereksinimler: R14c, R15a–c, R16c (çökme), R17f (worker düzeyinde bağlantı hatası), R17g (head-of-line testi), R20d (yığın testi), R22 (`/metrics`), R26f, R28d, R32a (gecikme ve token testi), R35, R37, R38b (log alanları testi), R40c, R45.
466	  - Arayüz testleri: R1b (hata alanın altında), R3c, R4a ve R4f, R8d, R39b.
467	  - Kapanış incelemesinin düşük bulguları:
468	    - `raw_output`'ta NUL değişimi ile kırpmanın sırası.
469	    - Son belirsiz denemenin durum sorgusu için kira payı.
470	    - Retry-After'ın `Date`'e göre okunmasının istemci testi.
471	    - Brief sayacının kırpılmış metni sayması.
472	    - Sonuç yazımı tekrarında `time.Sleep`.
473	- **Faz 6:** R28f, R46–R51; oturum kayıtlarının dışa aktarımı (R50, ai-session-export).
474	- **Diğer:** R19f (seed telefon bloğu varsayımı), R36a (imaj taraması), D18'deki Claude Code sandbox önerisi, R51a (repo erişimi).
475	- `faz-4` dalının master'a alınışı.
476	
477	**Dışa aktarılacak oturumlar** (`ai-session-export`, kullanıcı başlatır): Faz 4'ün bu oturumu (M0–M5 ve kapanış) ve Faz 1–3 oturumları.
478	
479	## Ek A — İzlenebilirlik
480	
481	**C → R**
```

### Araç çağrısı: Grep

```
{
 "pattern": "^#{1,3} ",
 "path": "~/Desktop/case_study_claude/DECISIONS.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
1:# Teknik Kararlar
10:## Özet
49:## D0 — Mimari seçeneği
70:## D1 — Kuyruk
100:## D2 — Kanal başına global 100/sn (birden çok worker olsa bile)
159:## D3 — Çift gönderimin önlenmesi
189:## D4 — Retry'ın uygulanması
227:## D5 — Segment kuralının temsili
269:## D6 — LLM çağrı akışı, streaming ve mock/Claude geçişi
310:## D7 — Canlı güncelleme
338:## D8 — Kampanya ve mesaj durum makineleri
381:## D9 — `make test` nerede koşar
415:## D10 — Uygulama içi yetki kapsamı
441:## D11 — Seed'deki kullanıcı alanları
474:## D12 — Gönderim durumunun anlamı
496:## D13 — Tekrarlanan istekler ve eşzamanlı düzenleme
548:## D14 — Teknoloji yığını
589:## D15 — Faz 1'den kalan noktalar
611:## D16 — Çalışma zamanı sınırları: portlar, ağlar, veritabanı rolleri ve secret'lar
663:## D17 — Faz 3 iskeleti: imajlar, araçlar, seed ve test düzeni
709:## D18 — Gizli bilgi korumaları ve CI
741:## D19 — API sözleşmesi ve istek kapısı
769:## D20 — LLM istemcisi ve çalıştırma döngüsü
795:## D21 — mock-llm ve api-smoke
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

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 868,
 "limit": 225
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
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 1155
}
```

#### Araç sonucu

```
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
 "pattern": "func (TestWorkerDiesBeforeTheRequest|TestWorkerDiesBeforeTheResponse|TestWorkerDiesBeforeWritingTheResult|TestCrashAndRestartInTheMiddleOfALargeSend|TestProviderOutageIsRetried|TestWorkerSurvivesADatabaseOutage|TestDatabaseOutageIsUnavailableNotInternal|TestABackingOffMessageDoesNotBlockTheOthers|TestProviderSilentLongerThanTheLease|TestDecisionsFollowTheDatabaseClock|TestAPIRestartDuringASend|TestConcurrentApprovalsApproveOnce|TestSendFromAStaleTabIsRefused|TestQueuingTwiceAddsNothing|TestRestartedProviderKeepsItsKeys|TestEveryScenarioHasATest|TestWorkerMetricsMatchTheDatabase|TestLLMMetricsMatchTheCallRecords|TestFailedRunsAreCountedByCode|TestEveryRequestLogLineCarriesTheRequestID|TestTheAPIKeyNeverLeaves|TestTheCampaignListsItsLLMCalls|TestWorkersStartAScheduledCampaignOnce)\\b",
 "path": "~/Desktop/case_study_claude/backend",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/api/llm_calls_test.go:15:func TestTheCampaignListsItsLLMCalls(t *testing.T) {
backend/internal/api/logs_test.go:50:func TestEveryRequestLogLineCarriesTheRequestID(t *testing.T) {
backend/internal/api/logs_test.go:95:func TestTheAPIKeyNeverLeaves(t *testing.T) {
backend/internal/api/metrics_test.go:15:func TestLLMMetricsMatchTheCallRecords(t *testing.T) {
backend/internal/api/metrics_test.go:85:func TestFailedRunsAreCountedByCode(t *testing.T) {
backend/internal/api/outage_test.go:32:func TestDatabaseOutageIsUnavailableNotInternal(t *testing.T) {
backend/internal/api/scenarios_test.go:20:func TestConcurrentApprovalsApproveOnce(t *testing.T) {
backend/internal/api/scenarios_test.go:54:func TestSendFromAStaleTabIsRefused(t *testing.T) {
backend/internal/api/scenarios_test.go:106:func TestAPIRestartDuringASend(t *testing.T) {
backend/internal/campaign/expand_test.go:70:func TestQueuingTwiceAddsNothing(t *testing.T) {
backend/internal/mockprovider/provider_test.go:379:func TestRestartedProviderKeepsItsKeys(t *testing.T) {
backend/internal/policy/scenarios_test.go:51:func TestEveryScenarioHasATest(t *testing.T) {
backend/internal/worker/crash_test.go:65:func TestWorkerDiesBeforeTheRequest(t *testing.T) {
backend/internal/worker/crash_test.go:100:func TestWorkerDiesBeforeTheResponse(t *testing.T) {
backend/internal/worker/crash_test.go:153:func TestWorkerDiesBeforeWritingTheResult(t *testing.T) {
backend/internal/worker/crash_test.go:196:func TestCrashAndRestartInTheMiddleOfALargeSend(t *testing.T) {
backend/internal/worker/crash_test.go:219:func TestProviderOutageIsRetried(t *testing.T) {
backend/internal/worker/crash_test.go:249:func TestWorkerSurvivesADatabaseOutage(t *testing.T) {
backend/internal/worker/crash_test.go:270:func TestABackingOffMessageDoesNotBlockTheOthers(t *testing.T) {
backend/internal/worker/crash_test.go:306:func TestProviderSilentLongerThanTheLease(t *testing.T) {
backend/internal/worker/crash_test.go:334:func TestDecisionsFollowTheDatabaseClock(t *testing.T) {
backend/internal/worker/metrics_test.go:48:func TestWorkerMetricsMatchTheDatabase(t *testing.T) {
backend/internal/worker/worker_test.go:395:func TestWorkersStartAScheduledCampaignOnce(t *testing.T) {
```

## Ajan · 2026-12-01 14:40:15

Good, all exist. Let me read crash_test.go.

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/worker/crash_test.go"
}
```

#### Araç sonucu

```
1	package worker_test
2	
3	import (
4		"encoding/json"
5		"log/slog"
6		"strings"
7		"sync"
8		"testing"
9		"time"
10	
11		"scc/internal/dispatch"
12		"scc/internal/mockprovider"
13		"scc/internal/testdb"
14		"scc/internal/testkit"
15	)
16	
17	// crashable is fast with a short lease, so a crashed worker's messages come
18	// back within seconds (the ratios of compose's 30 s lease and 5 s timeout).
19	func crashable(c *dispatch.Config) {
20		fast(c)
21		c.Lease = 4 * time.Second
22		c.ProviderTimeout = time.Second
23		c.Drain = 500 * time.Millisecond
24	}
25	
26	// crashCheck is check after a crash: a request may have reached the provider
27	// with its result never written, so only requests >= attempts holds; every
28	// sent message is accepted exactly once and no address got two.
29	func crashCheck(t *testing.T, d *testdb.DB, id string) []testkit.ChannelCheck {
30		t.Helper()
31		cs := testkit.SendCheck(t, d.Admin, id)
32		for _, c := range cs {
33			if c.Sent != c.Total || c.Sent != c.Accepted || c.DuplicateAddresses != 0 || c.DoubleAccept != 0 ||
34				c.RateLimited != 0 || c.Requests < c.Attempts {
35				t.Errorf("send-check after a crash %+v", c)
36			}
37		}
38		return cs
39	}
40	
41	// smallRule selects about twenty SMS recipients.
42	const smallRule = `{"conditions":[{"field":"city","op":"in","values":["trabzon"]},
43		{"field":"purchase_count","op":"gte","value":1,"window_days":30}]}`
44	
45	func requests(t *testing.T, d *testdb.DB) int {
46		t.Helper()
47		return count(t, d, `SELECT count(*) FROM mock_provider.request_log`)
48	}
49	
50	func waitFor(t *testing.T, what string, within time.Duration, ok func() bool) {
51		t.Helper()
52		deadline := time.Now().Add(within)
53		for !ok() {
54			if time.Now().After(deadline) {
55				t.Fatalf("after %v still not: %s", within, what)
56			}
57			time.Sleep(10 * time.Millisecond)
58		}
59	}
60	
61	// S12, S22, R35b: a worker that leased messages and reserved their slots
62	// dies before sending them; nothing reached the provider for them and the
63	// slots are wasted. When the lease expires a new worker takes them again
64	// (crash_count 1) and sends each exactly once, still within the limit.
65	func TestWorkerDiesBeforeTheRequest(t *testing.T) {
66		t.Parallel()
67		d := testdb.Seeded(t)
68		slow := func(c *dispatch.Config) { crashable(c); c.Rate = 5 }
69		s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(nil), Dispatch: slow, Proxied: true})
70		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, smallRule)
71		waitFor(t, "a leased message", 5*time.Second, func() bool {
72			return count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'in_flight'`, id) > 1
73		})
74		s.Worker(0).Crash()
75		unsent := count(t, d, `SELECT count(*) FROM messages m WHERE campaign_id = $1 AND status = 'in_flight'
76			AND NOT EXISTS (SELECT 1 FROM mock_provider.request_log r WHERE r.key = m.id::text)`, id)
77		if unsent == 0 {
78			t.Fatal("no leased message was left unsent by the crash")
79		}
80		w := s.StartWorker(t)
81		if st := waitDone(t, d, id, 60*time.Second); st != "completed" {
82			t.Fatalf("status %s", st)
83		}
84		for _, c := range crashCheck(t, d, id) {
85			if c.Peak > 6 {
86				t.Fatalf("%d requests in one second at 5/s", c.Peak)
87			}
88		}
89		if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND crash_count = 1`, id); n < unsent {
90			t.Fatalf("%d messages counted a crash, %d were left unsent", n, unsent)
91		}
92		if got := testkit.Scrape(t, w.Metrics).Sum("scc_lease_reclaims_total"); int(got) < unsent {
93			t.Fatalf("reclaims metric %v, %d left unsent", got, unsent)
94		}
95	}
96	
97	// S13, S23, R16c: the worker dies after the provider accepted, before the
98	// answer came. The new worker sends again under the same key and gets the
99	// first acceptance back: one acceptance per message.
100	func TestWorkerDiesBeforeTheResponse(t *testing.T) {
101		t.Parallel()
102		d := testdb.Seeded(t)
103		plan := func(_ string, attempt int) mockprovider.Fault {
104			if attempt == 1 {
105				return mockprovider.FaultTimeout
106			}
107			return mockprovider.FaultNone
108		}
109		prov := scripted(plan)
110		prov.HoldMax = 3 * time.Second
111		s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: prov, Dispatch: crashable, Proxied: true})
112		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
113		waitFor(t, "accepted requests", 5*time.Second, func() bool {
114			return count(t, d, `SELECT count(*) FROM mock_provider.request_log WHERE outcome = 'timeout_after_accept'`) >= 10
115		})
116		s.Worker(0).Crash()
117		held := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'in_flight' AND attempts = 0`, id)
118		if held == 0 {
119			t.Fatal("no message was in flight at the crash")
120		}
121		s.StartWorker(t)
122		if st := waitDone(t, d, id, 60*time.Second); st != "completed" {
123			t.Fatalf("status %s", st)
124		}
125		crashCheck(t, d, id)
126		if n := count(t, d, `SELECT count(*) FROM mock_provider.request_log WHERE outcome = 'replayed'`); n == 0 {
127			t.Fatal("no message was answered from the first acceptance")
128		}
129	}
130	
131	// lockedBuffer collects worker logs.
132	type lockedBuffer struct {
133		mu sync.Mutex
134		b  strings.Builder
135	}
136	
137	func (l *lockedBuffer) Write(p []byte) (int, error) {
138		l.mu.Lock()
139		defer l.mu.Unlock()
140		return l.b.Write(p)
141	}
142	
143	func (l *lockedBuffer) String() string {
144		l.mu.Lock()
145		defer l.mu.Unlock()
146		return l.b.String()
147	}
148	
149	// S14, R38b: the worker gets the answers but cannot write them (its database
150	// is gone), then dies. Its log names the campaign and the message of every
151	// result it could not write; the new worker sends again and the provider
152	// answers from the first acceptance.
153	func TestWorkerDiesBeforeWritingTheResult(t *testing.T) {
154		t.Parallel()
155		d := testdb.Seeded(t)
156		logs := &lockedBuffer{}
157		slow := func(c *dispatch.Config) { crashable(c); c.Rate = 50 }
158		s := testkit.StartFullStack(t, d, testkit.FullOptions{
159			Provider: scripted(nil), Dispatch: slow, Proxied: true,
160			WorkerLog: slog.New(slog.NewJSONHandler(logs, nil)),
161		})
162		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
163		w := s.Worker(0)
164		waitFor(t, "a sent message", 5*time.Second, func() bool {
165			return count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'sent'`, id) > 0
166		})
167		before := requests(t, d)
168		w.DB.Cut()
169		waitFor(t, "requests while the database is cut", 5*time.Second, func() bool { return requests(t, d) > before })
170		waitFor(t, "a result given up", 10*time.Second, func() bool { return strings.Contains(logs.String(), "result not written") })
171		w.Crash()
172	
173		s.StartWorker(t)
174		if st := waitDone(t, d, id, 60*time.Second); st != "completed" {
175			t.Fatalf("status %s", st)
176		}
177		crashCheck(t, d, id)
178		lost := 0
179		for _, line := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
180			var m map[string]any
181			if json.Unmarshal([]byte(line), &m) != nil || m["msg"] != "result not written" {
182				continue
183			}
184			lost++
185			if m["campaign_id"] != id || m["message_id"] == "" || m["message_id"] == nil {
186				t.Errorf("log line without campaign or message: %v", m)
187			}
188		}
189		if lost == 0 {
190			t.Fatal("no unwritten result was logged")
191		}
192	}
193	
194	// R35c, R16c, S38: in the middle of a 2,000+ message send the worker dies and
195	// a new one starts: nothing is lost, nothing is sent twice.
196	func TestCrashAndRestartInTheMiddleOfALargeSend(t *testing.T) {
197		t.Parallel()
198		d := testdb.Seeded(t)
199		s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(nil), Dispatch: crashable, Proxied: true})
200		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.EveryoneRule)
201		total := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1`, id)
202		if total < 2000 {
203			t.Fatalf("only %d messages", total)
204		}
205		waitFor(t, "30 % sent", 20*time.Second, func() bool {
206			return count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'sent'`, id) >= total*3/10
207		})
208		s.Worker(0).Crash()
209		s.StartWorker(t)
210		if st := waitDone(t, d, id, 90*time.Second); st != "completed" {
211			t.Fatalf("status %s", st)
212		}
213		crashCheck(t, d, id)
214	}
215	
216	// R35d, R17f, S26: the provider refuses connections for a while (it is
217	// down); the messages are retried and all sent, each connection error counts
218	// as an attempt, and nothing is lost.
219	func TestProviderOutageIsRetried(t *testing.T) {
220		t.Parallel()
221		d := testdb.Seeded(t)
222		outage := func(c *dispatch.Config) {
223			crashable(c)
224			c.BackoffBase, c.BackoffCap = 100*time.Millisecond, 2*time.Second
225		}
226		s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(nil), Dispatch: outage, Proxied: true})
227		w := s.Worker(0)
228		w.Provider.Cut()
229		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
230		waitFor(t, "every message refused once", 10*time.Second, func() bool {
231			return count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND attempts = 0`, id) == 0
232		})
233		time.Sleep(time.Second)
234		w.Provider.Restore(t)
235		if st := waitDone(t, d, id, 60*time.Second); st != "completed" {
236			t.Fatalf("status %s", st)
237		}
238		check(t, d, id)
239		// Every attempt but the last was a refused connection: no HTTP status,
240		// outcome retryable.
241		if n := count(t, d, `SELECT count(*) FROM messages m WHERE campaign_id = $1 AND (attempts < 2 OR attempts - 1 <>
242			(SELECT count(*) FROM send_attempts a WHERE a.message_id = m.id AND a.http_status IS NULL AND a.outcome = 'retryable'))`, id); n != 0 {
243			t.Fatalf("%d messages whose attempts are not N refusals + 1", n)
244		}
245	}
246	
247	// R35e, S31: the worker's database is unreachable for a while: results wait,
248	// the worker recovers by itself, and the send completes without loss.
249	func TestWorkerSurvivesADatabaseOutage(t *testing.T) {
250		t.Parallel()
251		d := testdb.Seeded(t)
252		slow := func(c *dispatch.Config) { crashable(c); c.Rate = 100 }
253		s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(nil), Dispatch: slow, Proxied: true})
254		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
255		w := s.Worker(0)
256		waitFor(t, "a sent message", 5*time.Second, func() bool {
257			return count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'sent'`, id) > 0
258		})
259		w.DB.Cut()
260		time.Sleep(1500 * time.Millisecond)
261		w.DB.Restore(t)
262		if st := waitDone(t, d, id, 60*time.Second); st != "completed" {
263			t.Fatalf("status %s", st)
264		}
265		crashCheck(t, d, id)
266	}
267	
268	// R17g: a message that backs off does not hold the others: while it waits
269	// for its next attempt, every other message is sent.
270	func TestABackingOffMessageDoesNotBlockTheOthers(t *testing.T) {
271		t.Parallel()
272		d := testdb.Seeded(t)
273		var (
274			mu    sync.Mutex
275			first string
276		)
277		plan := func(key string, attempt int) mockprovider.Fault {
278			mu.Lock()
279			defer mu.Unlock()
280			if first == "" {
281				first = key
282			}
283			if key == first && attempt <= 2 {
284				return mockprovider.Fault5xx
285			}
286			return mockprovider.FaultNone
287		}
288		s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(plan), Dispatch: fast})
289		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
290		// The default backoff (2 s, then 4 s) keeps the first message waiting.
291		waitFor(t, "every other message sent", 4*time.Second, func() bool {
292			return count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status <> 'sent'`, id) == 1
293		})
294		if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'retry'`, id); n != 1 {
295			t.Fatalf("%d messages waiting to retry, want the one failing", n)
296		}
297		if st := waitDone(t, d, id, 30*time.Second); st != "completed" {
298			t.Fatalf("status %s", st)
299		}
300	}
301	
302	// S18, D4: the provider holds its answers longer than the lease. The
303	// worker's request timeout ends every attempt well inside the lease, so no
304	// request outlives it; the retries under the same key settle every message
305	// once.
306	func TestProviderSilentLongerThanTheLease(t *testing.T) {
307		t.Parallel()
308		d := testdb.Seeded(t)
309		plan := func(_ string, attempt int) mockprovider.Fault {
310			if attempt == 1 {
311				return mockprovider.FaultTimeout
312			}
313			return mockprovider.FaultNone
314		}
315		prov := scripted(plan)
316		prov.HoldMax = 6 * time.Second // > the 4 s lease
317		s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: prov, Dispatch: crashable, FastForward: true})
318		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, smallRule)
319		if st := waitDone(t, d, id, 60*time.Second); st != "completed" {
320			t.Fatalf("status %s", st)
321		}
322		crashCheck(t, d, id)
323		if n := count(t, d, `SELECT count(*) FROM send_attempts WHERE campaign_id = $1 AND latency_ms > 1500`, id); n != 0 {
324			t.Fatalf("%d attempts outlived the request timeout", n)
325		}
326		if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND crash_count > 0`, id); n != 0 {
327			t.Fatalf("%d leases expired under a silent provider", n)
328		}
329	}
330	
331	// S34, D9: every timing decision is taken on the database clock. Retries
332	// planned ten minutes ahead go out as soon as the database clock moves ten
333	// minutes, whatever the worker's own clock says.
334	func TestDecisionsFollowTheDatabaseClock(t *testing.T) {
335		t.Parallel()
336		d := testdb.Seeded(t)
337		plan := func(_ string, attempt int) mockprovider.Fault {
338			if attempt == 1 {
339				return mockprovider.Fault5xx
340			}
341			return mockprovider.FaultNone
342		}
343		far := func(c *dispatch.Config) {
344			fast(c)
345			c.BackoffBase, c.BackoffCap, c.MaxWait = 10*time.Minute, 10*time.Minute, time.Hour
346		}
347		s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(plan), Dispatch: far})
348		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, smallRule)
349		waitFor(t, "every message waiting to retry", 10*time.Second, func() bool {
350			return count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status <> 'retry'`, id) == 0
351		})
352		time.Sleep(500 * time.Millisecond)
353		if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND attempts > 1`, id); n != 0 {
354			t.Fatalf("%d retries before the database clock moved", n)
355		}
356		d.Advance(t, 13*time.Minute)
357		if st := waitDone(t, d, id, 10*time.Second); st != "completed" {
358			t.Fatalf("status %s", st)
359		}
360		check(t, d, id)
361	}
362	
```

### Araç çağrısı: Grep

```
{
 "pattern": "R35a|R35f|R35\\(a|R35 \\(a|SIGTERM|Drain",
 "path": "~/Desktop/case_study_claude/backend",
 "glob": "*_test.go",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/httpx/httpx_test.go:103:func TestServeDrainsInFlightRequests(t *testing.T) {
backend/internal/httpx/httpx_test.go:136:	cancel() // SIGTERM while the request is in flight
backend/internal/worker/crash_test.go:23:	c.Drain = 500 * time.Millisecond
backend/internal/worker/worker_test.go:119:// R17f, R35f: a provider that always fails: failed(exhausted) at the sixth
backend/internal/worker/worker_test.go:207:// R35a, S19: on shutdown the worker stops leasing, lets the requests in
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/worker/worker_test.go",
 "offset": 1,
 "limit": 460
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
320		}
321		if n := count(t, d, `SELECT count(*) FROM mock_provider.request_log WHERE key = ANY($1)`, both); n != 0 {
322			t.Fatalf("%d requests for messages that crashed too often", n)
323		}
324		if n := count(t, d, `SELECT count(*) FROM send_attempts WHERE message_id = ANY($1::uuid[])`, both); n != 0 {
325			t.Fatalf("%d attempts recorded for them", n)
326		}
327	}
328	
329	// R17c, D4: a request the provider rejects is not retried: failed(rejected)
330	// after one attempt, recorded once.
331	func TestRejectionIsNotRetried(t *testing.T) {
332		d := testdb.Seeded(t)
333		plan := func(string, int) mockprovider.Fault { return mockprovider.FaultReject }
334		s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(plan), Dispatch: fast})
335		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
336		if st := waitDone(t, d, id, 30*time.Second); st != "completed_with_failures" {
337			t.Fatalf("status %s", st)
338		}
339		total := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1`, id)
340		if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1
341			AND status = 'failed' AND reason = 'rejected' AND attempts = 1`, id); n != total {
342			t.Fatalf("%d of %d failed(rejected) at the first attempt", n, total)
343		}
344		if n := count(t, d, `SELECT count(*) FROM send_attempts WHERE campaign_id = $1 AND outcome = 'rejected' AND http_status = 422`, id); n != total {
345			t.Fatalf("%d rejections recorded for %d messages", n, total)
346		}
347		check(t, d, id)
348	}
349	
350	// D24, D4: a refused connection is an attempt the provider never saw. The
351	// check compares the provider's requests with the attempts that reached it,
352	// so a send through a short provider outage still passes.
353	func TestSendCheckCountsOnlyAttemptsThatReachedTheProvider(t *testing.T) {
354		d := testdb.Seeded(t)
355		s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(nil), Dispatch: fast})
356		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
357		if st := waitDone(t, d, id, 30*time.Second); st != "completed" {
358			t.Fatalf("status %s", st)
359		}
360		// A refused attempt as the worker records it: no HTTP status, retryable.
361		if _, err := d.Admin.Exec(context.Background(), `INSERT INTO send_attempts
362			(message_id, attempt, campaign_id, channel, started_at, latency_ms, http_status, outcome)
363			SELECT id, 2, campaign_id, channel, clock.app_now(), 1, NULL, 'retryable'
364			FROM messages WHERE campaign_id = $1 ORDER BY id LIMIT 1`, id); err != nil {
365			t.Fatal(err)
366		}
367		check(t, d, id)
368	}
369	
370	// Y25, R8f, D15: the SMS footer frozen at approval goes out at the end of
371	// every SMS and counts toward its 160.
372	func TestTheApprovedFooterGoesOut(t *testing.T) {
373		d := testdb.Seeded(t)
374		footer := "RET yazip 4545e gonder"
375		s := testkit.StartFullStack(t, d, testkit.FullOptions{Options: testkit.Options{SMSFooter: footer}, Provider: scripted(nil), Dispatch: fast})
376		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
377		if st := waitDone(t, d, id, 30*time.Second); st != "completed" {
378			t.Fatalf("status %s", st)
379		}
380		check(t, d, id)
381		if n := count(t, d, `SELECT count(*) FROM campaigns WHERE id = $1 AND approved_sms_footer = $2`, id, footer); n != 1 {
382			t.Fatal("the approval did not freeze the footer")
383		}
384		total := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1`, id)
385		if n := count(t, d, `SELECT count(*) FROM mock_provider.reservations r JOIN messages m ON m.id::text = r.key
386			WHERE m.campaign_id = $1 AND r.status = 'accepted'
387			AND right(r.payload->>'text', $3) = $2 AND char_length(r.payload->>'text') <= 160`, id, "\n"+footer, len(footer)+1); n != total || total == 0 {
388			t.Fatalf("%d of %d SMS end with the footer within 160", n, total)
389		}
390	}
391	
392	// D28, R15b, Y10: a planned campaign is started by the workers when its
393	// moment comes, once even with two workers, and goes out like any send:
394	// every message once, the provider's limit kept.
395	func TestWorkersStartAScheduledCampaignOnce(t *testing.T) {
396		d := testdb.Seeded(t)
397		s := testkit.StartFullStack(t, d, testkit.FullOptions{Workers: 2})
398		id := testkit.ApprovedCampaign(t, s.Stack, []string{"sms", "email"}, testkit.SampleRule)
399		var now time.Time
400		if err := d.Admin.QueryRow(context.Background(), `SELECT clock.app_now()`).Scan(&now); err != nil {
401			t.Fatal(err)
402		}
403		at := now.Add(2 * time.Minute).Format(time.RFC3339)
404		if st := testkit.Call(t, s.URL, "POST", "/api/campaigns/"+id+"/schedule", map[string]any{"send_at": at}, 3, nil); st != 200 {
405			t.Fatalf("schedule: %d", st)
406		}
407		// Not before its time: TestScheduleAnApprovedCampaign (api) checks it on
408		// the clock without waiting for the workers' tick.
409		d.Advance(t, 3*time.Minute)
410		if st := waitDone(t, d, id, 60*time.Second); st != "completed" {
411			t.Fatalf("status %s", st)
412		}
413		var lists int
414		if err := d.Admin.QueryRow(context.Background(), `SELECT count(*) FROM send_audiences WHERE campaign_id = $1`, id).Scan(&lists); err != nil {
415			t.Fatal(err)
416		}
417		if lists != 2 {
418			t.Fatalf("%d frozen lists, want 2", lists)
419		}
420		for _, c := range check(t, d, id) {
421			if c.Sent != c.Total || c.Total == 0 {
422				t.Fatalf("send-check %+v", c)
423			}
424		}
425	}
426	
```

### Araç çağrısı: Grep

```
{
 "pattern": "Drain",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content",
 "glob": "!*_test.go"
}
```

#### Araç sonucu

```
backend/internal/dispatch/dispatcher.go:35:	Drain           time.Duration // SIGTERM budget (R35a)
backend/internal/dispatch/dispatcher.go:52:		Drain: 10 * time.Second, DBTimeout: 10 * time.Second,
backend/internal/dispatch/dispatcher.go:129:	case <-time.After(cfg.Drain):
backend/internal/testkit/full.go:131:	c.Drain = 3 * time.Second
```

### Araç çağrısı: Grep

```
{
 "pattern": "func \\(s \\*FullStack\\) (StopWorker|StartWorker|Worker)|func \\(w \\*Worker\\) Crash|Drain",
 "path": "~/Desktop/case_study_claude/backend/internal/testkit/full.go",
 "output_mode": "content",
 "-A": 12
}
```

#### Araç sonucu

```
91:func (w *Worker) Crash() {
92-	if w.DB == nil {
93-		panic("testkit: Crash needs FullOptions.Proxied")
94-	}
95-	// Closed, not cut: the crashed worker's goroutines may keep trying until
96-	// their lease ends, and nothing they do may ever land (kill -9).
97-	w.DB.Close()
98-	w.Provider.Close()
99-	w.cancel()
100-	<-w.done
101-}
102-
103-// Stop shuts the worker down the way SIGTERM does and waits for it.
--
131:	c.Drain = 3 * time.Second
132-	c.Render = dispatch.RenderConfig{PublicBaseURL: "http://127.0.0.1:8088", UnsubscribeKey: TestUnsubscribeKey}
133-	return c
134-}
135-
136-// StartFullStack starts the whole sending path over the test database.
137-func StartFullStack(t testing.TB, d *testdb.DB, o FullOptions) FullStack {
138-	t.Helper()
139-	pc := o.Provider
140-	if pc.LatencyMax == 0 {
141-		pc.LatencyMin, pc.LatencyMax = time.Millisecond, 5*time.Millisecond
142-	}
143-	if pc.RateLimit == 0 {
```

### Araç çağrısı: Grep

```
{
 "pattern": "STEP|kill|SIGKILL|step_|^[a-z_]+\\(\\)",
 "path": "~/Desktop/case_study_claude/scripts/chaos.sh",
 "output_mode": "content",
 "head_limit": 60
}
```

#### Araç sonucu

```
8:# Usage: make chaos [STEP="rate kill-worker provider-down db-down all-fail"]
11:#   kill-worker    kill -9 the worker at about 30 %, start it again
31:faults() {
40:restore() {
47:ok() { echo "ok   $1"; }
48:bad() {
52:expect() {
57:newkey() { od -An -N12 -tx1 /dev/urandom | tr -d ' \n'; }
59:call() { # call <method> <path> <body-file or -> [curl args...]: prints the status
70:psql_at() { $compose exec -T postgres psql -U scc_migrator -d scc -AtqF ' ' -v ON_ERROR_STOP=1 "$@"; }
72:sql() { # sql <query> [name=value...]: values are bound as psql variables
88:campaign() {
105:send() { [ "$(call POST "/api/campaigns/$1/send" "$work/empty.json" -H 'If-Match: "3"')" = 202 ]; }
111:status() { sql "SELECT status FROM campaigns WHERE id = :'id'" id="$1"; }
113:wait_done() { # wait_done <id> <seconds>: prints the last status
125:wait_share() {
137:check() { # check <name> <id> [crash|outage]: the send-check of a finished campaign
148:step_rate() {
180:step_kill_worker() {
181:	echo "== kill-worker: kill -9 at about 30 %, start again (R35b, R35c, R16c)"
183:	send "$id" || bad "kill-worker: send"
184:	wait_share "$id" 30 || bad "kill-worker: 30 % not reached"
185:	$compose kill -s SIGKILL worker >/dev/null 2>&1
187:	echo "     killed with $left messages in flight"
191:	expect "kill-worker: the campaign completes ($s)" sh -c "[ '$s' = completed ]"
194:	check "kill-worker" "$id" crash
197:step_provider_down() {
218:step_db_down() {
239:step_all_fail() {
251:steps=${*:-rate kill-worker provider-down db-down all-fail}
254:	rate) step_rate ;;
255:	kill-worker) step_kill_worker ;;
256:	provider-down) step_provider_down ;;
257:	db-down) step_db_down ;;
258:	all-fail) step_all_fail ;;
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/scripts/chaos.sh",
 "offset": 140,
 "limit": 125
}
```

#### Araç sonucu

```
140		if CRASH=$crash OUTAGE=$outage sh "$root/scripts/send-check.sh" "$2" >"$work/check" 2>&1; then
141			ok "$1: send-check passes"
142		else
143			bad "$1: send-check"
144		fi
145		sed -n '1,6p' "$work/check"
146	}
147	
148	step_rate() {
149		echo "== rate: faults off, two workers, two campaigns at once (R15a-c, R37c)"
150		faults 0 0 0
151		$compose up -d --wait --scale worker=2 worker >/dev/null 2>&1
152		a=$(campaign "$everyone")
153		b=$(campaign "$turkish")
154		expect "two campaigns ready" sh -c "[ -n '$a' ] && [ -n '$b' ]"
155		send "$a" && send "$b"
156		sa=$(wait_done "$a" 240)
157		sb=$(wait_done "$b" 240)
158		expect "both complete ($sa, $sb)" sh -c "[ '$sa' = completed ] && [ '$sb' = completed ]"
159		# The busiest 1 s window per channel, measured twice: at the sender
160		# (attempt start, database clock) and at the provider (arrival).
161		set -- $(sql "WITH a AS (SELECT channel, started_at t FROM send_attempts WHERE campaign_id IN (:'a', :'b')),
162			w AS (SELECT channel, count(*) OVER (PARTITION BY channel ORDER BY t RANGE BETWEEN interval '1 second' PRECEDING AND CURRENT ROW) n FROM a)
163			SELECT coalesce(max(n) FILTER (WHERE channel = 'sms'), 0) || ' ' || coalesce(max(n) FILTER (WHERE channel = 'email'), 0) FROM w" a="$a" b="$b")
164		expect "sender: at most 100 requests in any 1 s per channel (sms ${1:-?}, email ${2:-?})" sh -c "[ '${1:-999}' -le 100 ] && [ '${2:-999}' -le 100 ]"
165		# The average per channel over both campaigns: messages / (last - first).
166		set -- $(sql "SELECT channel, count(*), round(count(*) / extract(epoch FROM max(sent_at) - min(first_attempt_at))::numeric, 1)
167			FROM messages WHERE campaign_id IN (:'a', :'b') AND status = 'sent' GROUP BY channel ORDER BY channel" a="$a" b="$b" | tr '\n' ' ')
168		# email n avg sms n avg
169		expect "average >= 80/s on channels of 2,000+ (email ${2:-?} at ${3:-?}/s, sms ${5:-?} at ${6:-?}/s)" sh -c \
170			"awk 'BEGIN { exit !((${2:-0} < 2000 || ${3:-0} >= 80) && (${5:-0} < 2000 || ${6:-0} >= 80) && (${2:-0} >= 2000 || ${5:-0} >= 2000)) }'"
171		n=$(sql "SELECT count(*) FROM mock_provider.request_log WHERE outcome LIKE 'fault%' AND key IN
172			(SELECT id::text FROM messages WHERE campaign_id IN (:'a', :'b'))" a="$a" b="$b")
173		expect "faults were off for the measurement ($n injected)" sh -c "[ '$n' = 0 ]"
174		check "rate (first campaign)" "$a"
175		check "rate (second campaign)" "$b"
176		faults
177		$compose up -d --wait --scale worker=1 worker >/dev/null 2>&1
178	}
179	
180	step_kill_worker() {
181		echo "== kill-worker: kill -9 at about 30 %, start again (R35b, R35c, R16c)"
182		id=$(campaign "$everyone")
183		send "$id" || bad "kill-worker: send"
184		wait_share "$id" 30 || bad "kill-worker: 30 % not reached"
185		$compose kill -s SIGKILL worker >/dev/null 2>&1
186		left=$(sql "SELECT count(*) FROM messages WHERE campaign_id = :'id' AND status = 'in_flight'" id="$id")
187		echo "     killed with $left messages in flight"
188		sleep 5
189		$compose up -d --wait worker >/dev/null 2>&1
190		s=$(wait_done "$id" 240)
191		expect "kill-worker: the campaign completes ($s)" sh -c "[ '$s' = completed ]"
192		n=$(sql "SELECT count(*) FROM messages WHERE campaign_id = :'id' AND crash_count > 0" id="$id")
193		echo "     $n messages taken again after their lease expired"
194		check "kill-worker" "$id" crash
195	}
196	
197	step_provider_down() {
198		echo "== provider-down: the mock provider stops for 30 s, faults off (R35d, S26)"
199		# The outage is the only failure here. With the default faults on, a
200		# message that lost two attempts to the outage failed at the sixth when
201		# four injected faults came in a row (about 4 % of runs): D4 at work, not
202		# the outage. all-fail covers running out of attempts.
203		faults 0 0 0
204		id=$(campaign "$everyone")
205		send "$id" || bad "provider-down: send"
206		wait_share "$id" 20 || bad "provider-down: 20 % not reached"
207		$compose stop mock-provider >/dev/null 2>&1
208		sleep 30
209		$compose start mock-provider >/dev/null 2>&1
210		s=$(wait_done "$id" 300)
211		expect "provider-down: the campaign completes ($s)" sh -c "[ '$s' = completed ]"
212		n=$(sql "SELECT coalesce(max(c), 0) FROM (SELECT count(*) AS c FROM send_attempts WHERE campaign_id = :'id' AND http_status IS NULL AND outcome = 'retryable' GROUP BY message_id) x" id="$id")
213		echo "     at most $n attempts of one message fell into the outage; the sixth comes at least 49.6 s after the first (D4)"
214		check "provider-down" "$id" outage
215		faults
216	}
217	
218	step_db_down() {
219		echo "== db-down: Postgres stops for 20 s (R35e, S31)"
220		id=$(campaign "$everyone")
221		send "$id" || bad "db-down: send"
222		wait_share "$id" 20 || bad "db-down: 20 % not reached"
223		$compose stop postgres >/dev/null 2>&1
224		code=$(call GET /api/campaigns -)
225		expect "db-down: the api answers 503 meanwhile (got $code)" sh -c "[ '$code' = 503 ]"
226		sleep 20
227		$compose start postgres >/dev/null 2>&1
228		i=0
229		until [ "$(call GET /api/campaigns -)" = 200 ] || [ "$i" -ge 60 ]; do
230			sleep 1
231			i=$((i + 1))
232		done
233		expect "db-down: the api recovers by itself (${i} s)" sh -c "[ '$i' -lt 60 ]"
234		s=$(wait_done "$id" 300)
235		expect "db-down: the campaign completes ($s)" sh -c "[ '$s' = completed ]"
236		check "db-down" "$id" outage
237	}
238	
239	step_all_fail() {
240		echo "== all-fail: the provider fails every request (R35f)"
241		faults 100 0 0
242		id=$(campaign "$sample")
243		send "$id" || bad "all-fail: send"
244		s=$(wait_done "$id" 240)
245		expect "all-fail: the campaign ends with failures ($s)" sh -c "[ '$s' = completed_with_failures ]"
246		n=$(sql "SELECT count(*) FROM messages WHERE campaign_id = :'id' AND NOT (status = 'failed' AND reason = 'exhausted' AND attempts = 6)" id="$id")
247		expect "all-fail: every message failed(exhausted) at the sixth attempt ($n others)" sh -c "[ '$n' = 0 ]"
248		faults
249	}
250	
251	steps=${*:-rate kill-worker provider-down db-down all-fail}
252	for s in $steps; do
253		case $s in
254		rate) step_rate ;;
255		kill-worker) step_kill_worker ;;
256		provider-down) step_provider_down ;;
257		db-down) step_db_down ;;
258		all-fail) step_all_fail ;;
259		*)
260			echo "unknown step: $s" >&2
261			exit 2
262			;;
263		esac
264	done
```

### Araç çağrısı: Grep

```
{
 "pattern": "chaos|scale-check|100\\.000|100000|ortalama",
 "path": "~/Desktop/case_study_claude/README.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
34:- **Üretim sınırı:** Aynı istemci kitle ve içerik üretimini ortalama dakikada 10, art arda en fazla 10 kez başlatabilir (`LLM_RATE_PER_MINUTE`, 0: sınır yok). Fazlası 429 alır ve arayüz kaç saniye beklemek gerektiğini söyler; modele ulaşmayan istek hak harcamaz.
95:### Dayanıklılık: `make chaos`
98:- **rate:** hatalar kapalı, iki worker ve aynı anda iki kampanya; kanal başına hiçbir 1 saniyede 100'den fazla istek yok, 2.000'i aşan kanalda ortalama 80/sn'nin üstünde.
175:- **Test ortamında sağlayıcı veritabanımızı paylaşır:** Mock sağlayıcı anahtar deposunu ve istek kaydını bizimle aynı Postgres'te (ayrı şemada) tutar. `make chaos`'un db-down adımında veritabanı durunca sağlayıcı da isteklerini kaydedemez; bu yüzden o adımda istek sayısı karşılaştırılmaz. Gerçek bir SMS/e-posta sağlayıcısı bizim veritabanımızdan bağımsızdır.
193:| `make chaos` | Yığını bilerek bozar (worker'ı öldürme, sağlayıcı ve veritabanı kesintisi, %100 hata, hız ölçümü) ve kayıp ya da çift mesaj olmadığını kontrol eder |
195:| `make scale-check` | 100.000 kullanıcıyla sayım ve kuyruğa alma süresini ayrı bir yığında ölçer |
210:Bu komut git pre-commit hook'unu kurar: her commit'te staged dosyalar ve `ai-sessions/` gitleaks ile taranır (Docker'da). CI her push ve PR'da `make lint`, `make test`, compose smoke testi, `make chaos`, `make image-scan` ve `make secrets-scan` koşar.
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
32	- Ayarlar: `LLM_MODEL` (varsayılan `claude-opus-5-5`), `LLM_EFFORT` (`low`), `LLM_REFUSAL_FALLBACK` (varsayılan `off`: model isteği reddederse adım `LLM_REFUSED` ile biter; `on`: reddedilen istek sunucu tarafında yedek modelle yanıtlanır). Fallback bir beta alanıdır ve gerçek API'yle hiç denenmedi; key'iniz varsa ancak `make smoke-live` ile denedikten sonra açın.
33	- **Key ile deneme:** Key'i `.env`'e yazın, `make up`, ardından `make smoke-live`. Örnek brief'in kitle ve içerik adımları gerçek Claude API'siyle koşar. Her çağrının modeli, sonucu, süresi ve token'ları yazılır; kimseye mesaj gönderilmez ve key çıktıda görünmez.
34	- **Üretim sınırı:** Aynı istemci kitle ve içerik üretimini ortalama dakikada 10, art arda en fazla 10 kez başlatabilir (`LLM_RATE_PER_MINUTE`, 0: sınır yok). Fazlası 429 alır ve arayüz kaç saniye beklemek gerektiğini söyler; modele ulaşmayan istek hak harcamaz.
35	- **Mock senaryoları:** Brief'in sonuna `[mock:<senaryo>]` eklenir (varsayılanı `MOCK_LLM_SCENARIO` belirler); senaryo o kampanyanın her üretiminde tekrarlanır. Tam liste: [docs/api.md](docs/api.md).
36	  - **Kitle:** `[mock:invalid_json_once]` onarımı, `[mock:rate_limited_once]` `retry-after`'a uyan retry'ı, `[mock:sql_injection]` şehir değerine SQL koyan bir çıktının reddedilmesini, `[mock:uninterpretable]` "yorumlanamadı" yanıtını gösterir.
37	  - **İçerikte doğruluk uyarıları (R12):**
38	    - `[mock:wrong_discount]`: içerik brief'te olmayan bir indirim oranı (%50) yazar. İçerik bölümünde "brief'te olmayan bir oran var: %50" uyarıları görünür; brief'te bir oran varsa (örneğin %30), o oranın metinde olmadığı uyarısı da gelir.
39	    - `[mock:invented_link]`: gövdeye brief'te olmayan bir bağlantı koyar; "brief'te olmayan bir bağlantı var" uyarısı görünür.
40	  - **İçerik akışı:**
41	    - `[mock:sms_too_long_once]`: sınırı aşan ilk taslak atılır ve onarılır.
42	    - `[mock:stream_error_once]`: akış ortasında hata gelir; taslak atılır ve yeniden denenir.
43	    - `[mock:cut]`: akış kopar; denemeler bitince hata ve "Tekrar dene" görünür.
44	    - `[mock:slow_thinking]`: ilk metin gelmeden geçen süre sayılır; yaklaşık 100 sn sonra zaman aşımı gelir.
45	
46	    Akış senaryoları kitle adımını etkilemez.
47	- **Doğruluk uyarıları:**
48	  - Uyarılar kaydı engellemez; onaydan önce kabul edilir.
49	  - Yüzde yazımları aynı değer sayılır: `%30`, `% 30`, `30%`, `30 %` ve `yüzde 30`. Brief'te %30 varken içerikteki "yüzde 30" uyarı vermez, "%50" verir.
50	  - Yazıyla yazılmış sayılar ("yüzde otuz") tanınmaz; böyle bir oran uyarısız geçer.
51	- **İçerik ayarları:**
52	  - `SMS_FOOTER` (boş): SMS'e kendi satırında eklenir ve 160 karaktere sayılır.
53	  - `PUBLIC_BASE_URL` (`http://127.0.0.1:8088`): e-postadaki abonelikten çıkma bağlantısının adresi. Bağlantı `/abonelik-iptal/<token>` demo sayfasına gider; sayfa şimdilik yalnızca bilgi verir.
54	  - `UNSUBSCRIBE_HMAC_KEY`: bağlantı token'ının anahtarı. Demo değeri vardır; gerçek kullanımda değiştirin.
55	  - `MOCK_LLM_CHUNK_DELAY_MS` (`80`): mock akışında parçalar arasındaki gecikme.
56	- **Mock'un sınırları:** Bir model değildir; birkaç Türkçe kalıp tanır (şehir, "son N gün/hafta/ay", sepet, alışveriş yapan ya da yapmayan, dil, kanal). Yaş, cinsiyet gibi ifade edilemeyen ölçütleri uyarı olarak listeler; hiçbir ölçüt bulamadığı brief'te kural uydurmaz.
57	
58	## Gönderim ve hız sınırı
59	
60	Kampanya sayfasında akış şu sırayla ilerler: kitle, içerik, onay, gönder, canlı dashboard.
61	
62	- **Onay:** Varsa her uyarı tek tek işaretlenir ve kısa bir gerekçe yazılır. Onay, kitleyi, içeriği, kanalları ve SMS altbilgisini kilitler; sonraki bir düzenleme onayı kaldırır.
63	- **Gönder:** Kanal bazında kişi sayılarıyla bir kez daha sorulur. İstek hemen döner, mesajları worker ardından kuyruğa alır; dashboard o kısa anda "Mesajlar kuyruğa alınıyor…" der. Gönderim başlayınca kampanya düzenlenemez.
64	- **Dashboard:** Her kanalda kuyrukta, işleniyor, tekrar denenecek, gönderildi, başarısız ve atlandı sayılarını, ilerlemeyi ve iki hızı gösterir:
65	  - **İstek/sn:** sağlayıcıya giden her istek, tekrar denemeler dahil. Hız sınırının saydığı budur; sınır kanal başına saniyede 90'dır (`SEND_RATE_PER_SECOND`).
66	  - **Gönderildi/sn:** sağlayıcının kabul ettiği mesajlar. Mock sağlayıcı bilerek hata ürettiği için (%5 5xx, %3 429, %1 kabulden sonra zaman aşımı) yaklaşık 82 görünür.
67	
68	### Demo: hız sınırını görmek
69	
70	Örnek brief yaklaşık 400 mesaj üretir ve birkaç saniyede biter. Hız sınırını görmek için binlerce kişiyi seçen bu brief'i kullanın:
71	
72	> Türkçe konuşan ve son 6 ayda alışveriş yapan kullanıcılara SMS ve e-posta ile %10 indirim duyurusu gönder.
73	
74	Mock LLM bunu "dil Türkçe ve son 180 günde en az bir alışveriş" kuralına çevirir: 2.405 kişi, SMS 1.607 ve e-posta 1.788 mesaj. Kitleyi çıkarın, içeriği üretin, onaylayın ve gönderin. Gönderim yaklaşık 35 sn sürer. İlk 20–22 sn'de dashboard her kanalda saniyede yaklaşık 90 istek ve 80'in üstünde gönderildi gösterir; kalan süre, son tekrar denemelerin bekleme süresidir.
75	
76	### Gönderim bitince iki kontrol
77	
78	```bash
79	make send-check CAMPAIGN=<kampanya-id>
80	```
81	
82	Kampanya kimliği sayfanın adresindedir (`/kampanyalar/<kampanya-id>`). Komut kanal başına şunları yazar:
83	- **Kayıp ya da çift yok:** dashboard'daki "gönderildi" sayısı, mock sağlayıcının kabul ettiği mesaj sayısına eşit. Hiçbir adres ve hiçbir idempotency anahtarı iki kez kabul edilmemiş.
84	- **"Çok hızlı" 429 yok:** sağlayıcının kendi hız sınırından gelen 429 sayısı 0. Sağlayıcının bilerek ürettiği rastgele 429'lar ayrı sütunda gösterilir; bunlar beklenir ve her biri bekleme süresinden sonra yeniden denenir.
85	- **Diğer kontroller:** sağlayıcıya gelen her isteğin worker'da bir deneme kaydı var; herhangi bir 1 saniyede 100'den fazla istek yok.
86	
87	Bir kontrol tutmazsa komut 1 ile çıkar. `make api-smoke` aynı kontrolleri örnek brief, demo brief ve bütün seed'e yapılan gönderim (R14a ölçümü) için kendiliğinden yapar.
88	
89	**Mock sağlayıcının ayarları** (`.env.example`):
90	- `MOCK_PROVIDER_5XX_PERCENT`, `MOCK_PROVIDER_429_PERCENT`, `MOCK_PROVIDER_TIMEOUT_PERCENT`: bilerek üretilen hata oranları (5, 3, 1).
91	- `MOCK_PROVIDER_LATENCY_MS`: gecikme aralığı (`50-500`).
92	- `MOCK_PROVIDER_RATE_LIMIT`: kendi sınırı (100/sn).
93	- `MOCK_PROVIDER_SEED`: hataların tohumu; aynı tohumla aynı istek aynı hatayı alır.
94	
95	### Dayanıklılık: `make chaos`
96	
97	Çalışan yığını bilerek bozar ve her adımın sonunda send-check'i koşar:
98	- **rate:** hatalar kapalı, iki worker ve aynı anda iki kampanya; kanal başına hiçbir 1 saniyede 100'den fazla istek yok, 2.000'i aşan kanalda ortalama 80/sn'nin üstünde.
99	- **kill-worker:** gönderimin yaklaşık %30'unda worker `kill -9` ile öldürülür, 5 sn sonra yeniden başlar. Uçuştaki mesajlar kira dolunca (30 sn) yeniden alınır; kayıp ve çift yok.
100	- **provider-down:** mock sağlayıcı 30 sn durur; mesajlar tekrar denenerek tamamlanır. Bu adımda enjekte hatalar kapalıdır, tek arıza kesintidir: 6. deneme ilkinden en az 49,6 sn sonra geldiği için 30 sn'lik kesinti tek başına bir mesajı tüketemez (D26).
101	- **db-down:** Postgres 20 sn durur; bu sürede API 503 döner, sonra kendiliğinden toparlanır.
102	- **all-fail:** sağlayıcı her isteği reddeder; her mesaj 6. denemede `failed`, kampanya `completed_with_failures` olur, sonsuz tekrar yok.
103	
104	Kesinti ve çökme adımlarında sağlayıcıya giden istek sayısı, worker'ın kaydettiği denemelerle birebir tutmayabilir. Bu fark çıktıda nedeniyle birlikte yazılır; kayıp ve çift kontrolleri yine kesindir.
105	
106	## Zamanlanmış gönderim
107	
108	Onaylanmış bir kampanya hemen gönderilmek yerine ileri bir tarih ve saate planlanabilir (D28):
109	- Saatler İstanbul saatiyle seçilir ve gösterilir. Geçmiş bir saat ya da bir dakikadan yakın an seçilemez; en fazla 30 gün ileriye planlanır.
110	- Planlarken o anki tahmini kitle görünür. Kitle gönderim başladığı anda o anki verilerle yeniden belirlenir: örnek brief'teki "son 30 günde satın alma yok" kuralında, arada alışveriş yapan kişiye hatırlatma gitmez.
111	- Planlanmış kampanya düzenlenemez; önce plan iptal edilir. Saat gelene kadar "Planı iptal et" ile iptal edilir.
112	- Plan veritabanında durur. Sistem kapalıyken saat geçerse worker açılınca gönderimi başlatır; dashboard planlanan saati, başlama saatini ve gecikmeyi gösterir.
113	- İki worker olsa da gönderim bir kez başlar; iptal ile başlama aynı ana denk gelirse yalnızca biri olur. Hız sınırı, çift gönderim yasağı ve gönderim anındaki izin kontrolü aynen geçerlidir.
114	
115	**Nasıl denenir:**
116	1. `make up`, ardından `http://127.0.0.1:8088`'de örnek brief'le bir kampanya oluşturun, kitleyi ve içeriği üretip onaylayın.
117	2. Onay kartında "İleri bir zamana planla"ya basın, 2–3 dakika sonrasını seçip "Planla"ya basın. Liste ve kampanya sayfası "Planlandı" ve saati gösterir; brief ve içerik düzenlenemez.
118	3. Saat gelince sayfa kendiliğinden gönderime geçer ve dashboard planlanan ile başlama saatini gösterir.
119	4. Gecikmeyi görmek için: planlayın, saat gelmeden `docker compose stop worker` ile worker'ı durdurun, saat geçtikten bir süre sonra `docker compose start worker`. Gönderim başlar ve dashboard gecikmeyi dakika olarak yazar.
120	5. İptal için saat gelmeden "Planı iptal et"e basın; kampanya yeniden onaylı olur.
121	
122	## Kullanıcının diline göre içerik
123	
124	Bir kampanya Türkçenin yanında İngilizce de yazılabilir (D30). Seed'deki kullanıcıların yaklaşık %10'unun dili İngilizce; örnek brief'in kitlesinde 291 kişiden 29'u.
125	- Brief kartında ya da yeni kampanya formunda "İngilizce konuşanlara İngilizce metin gönder" açılır.
126	- Model iki metni tek seferde yazar; içerik adımında "Türkçe" ve "İngilizce" sekmeleri görünür. Her metin aynı sınırlardan ve doğruluk kontrollerinden ayrı geçer (tarih ve son gün kontrolleri yalnızca Türkçede).
127	- Dili İngilizce olan alıcıya İngilizce metin gider; adı yoksa "Valued customer" yazılır, e-postanın abonelikten çıkma satırı da İngilizcedir. Diğer herkes Türkçesini alır.
128	- İngilizce açık ama İngilizce metin yoksa onay beklenir ("İngilizce metin eksik").
129	
130	**A/B varyantları:** "A/B testi: her dilde iki metin" açılırsa model her dilde aynı teklifi iki farklı biçimde yazar (Türkçe A ve B, İngilizce A ve B). Her dilin alıcıları kişiye göre sabit biçimde ikiye bölünür: aynı kişi SMS'te ve e-postada aynı metni alır. Dashboard "Metin setleri" kartında her kolu ayrı sayar. Kazanan seçilmez: sahte sağlayıcı açılma ya da tıklama verisi üretmiyor. Küçük kitlede kollar tam yarı yarıya olmayabilir; pay kartta görünür.
131	
132	**Nasıl denenir:** örnek brief'le kampanya oluşturun, İngilizce seçeneğini (ve isterseniz A/B testini) açın, kitleyi ve içeriği üretin. İçerik adımında "İngilizce" sekmesine geçin. Önizle'de dili İngilizce olan bir alıcı seçin: "Bu alıcı İngilizce metni alır" yazar. Gönderimden sonra `make psql` ile `SELECT variant, count(*) FROM messages WHERE campaign_id = '<id>' GROUP BY 1;` İngilizce mesajları sayar.
133	
134	## Tarayıcı testi ve ekran görüntüleri
135	
136	`make e2e`, çalışan yığında örnek brief'i bir kullanıcı gibi baştan sona götürür (Playwright, Chromium):
137	1. Yeni kampanya sayfasında brief yazılır.
138	2. Kitle çıkarılır: SMS 192, e-posta 215.
139	3. İçerik ekrana akarak gelir (en az 5 ara güncelleme).
140	4. Onaylanır ve gönderilir.
141	5. Gönderim sürerken api yeniden başlatılır; dashboard kendiliğinden yeniden bağlanır ve sayılar tutarlı kalır (R20d).
142	6. Dashboard `Tamamlandı` gösterir.
143	
144	Sonra aynı kampanyaya send-check koşar. Yığın sahte modelle çalışmıyorsa (API key varsa) komut baştan durur. Bekleme sınırları geniştir (yavaş CI'da rastgele kırmızı olmasın); ölçülen süreler çıktıya yazılır. Önce `make up` gerekir. CI'da ayrı iştir; başarısız koşunun izi (trace) artifact olarak saklanır.
145	
146	`make screenshots` aynı akışı koşar ve ekran görüntülerini `docs/img/`'e yazar: masaüstü (1280 px) ve telefon genişliği (390 px).
147	
148	Sayfa düzeni (D29): üstte adım çubuğu (Brief → Kitle → İçerik → Onay → Gönderim), solda üzerinde çalışılan adım, sağda gidecek kişi sayıları ve onayı bekleten engeller. İçerik yazılırken yanında SMS balonu ve e-posta kartı olarak görünür. Gönderim başlayınca dashboard sayfanın başına geçer: kanal başına sayılar ve hız sınırıyla yan yana saniyelik istek grafiği. Arayüz sistemin açık ya da koyu temasını izler.
149	
150	> **Ekran görüntüleri sahte modelle alınmıştır.** Kitle kuralı ve metinler mock-llm'in ürettiğidir; gerçek Claude'un çıktısı farklı olabilir (bkz. Bilinen sınırlamalar).
151	
152	| Kitle | İçerik |
153	|---|---|
154	| ![Kitle: kural ve kanal başına erişim](docs/img/02-kitle.png) | ![İçerik: akarak gelen ve doğrulanan metin](docs/img/03-icerik.png) |
155	
156	| Onay | Gönderim |
157	|---|---|
158	| ![Onay](docs/img/04-onay.png) | ![Dashboard: tamamlanan gönderim](docs/img/05-gonderim.png) |
159	
160	Telefon genişliğinde: [kampanya sayfası](docs/img/06-telefon-kampanya.png), [kampanya listesi](docs/img/07-telefon-liste.png). Yeni kampanya sayfası: [docs/img/01-yeni-kampanya.png](docs/img/01-yeni-kampanya.png).
161	
162	## Bilinen sınırlamalar
163	
164	- **Gerçek Claude modeliyle denenmedi:** Geliştirme ortamında API key yoktu; bütün LLM akışı mock-llm'e karşı çalıştı.
165	  - **Doğrulananlar:**
166	    - Giden istekler Messages API'nin dokümante biçimine uyuyor: golden request testleri ve mock-llm'in gerçek API'den taklit ettiği 400 kuralları (sampling parametresi, prefill, zorunlu `tool_choice`, desteklenmeyen şema anahtarları).
167	    - Akış olay dizisi (`message_start` … `message_stop`), akış ortasında gelen hata, `max_tokens` ve `refusal` ele alınıyor.
168	    - Retry, onarım ve zaman aşımları bütün hata sınıflarında çalışıyor.
169	    - Modelin çıktısı ne olursa olsun şema ve içerik doğrulayıcılarından geçiyor.
170	  - **Doğrulanamayanlar:**
171	    - gerçek modelin bu prompt'larla ürettiği kuralların ve metinlerin kalitesi;
172	    - gecikme ve token sayıları;
173	    - sunucu tarafı refusal fallback'inin beta alanını API'nin kabul edip etmediği. Bu yüzden fallback varsayılan olarak kapalı.
174	  - **Key'i olan nasıl dener:** Key'i `.env`'e yazın, `make up`, sonra `make smoke-live`. Komut kitle ve içerik adımlarını gerçek API'yle koşar ve her çağrıyı raporlar. Fallback'i denemek için `LLM_REFUSAL_FALLBACK=on` ile `make up` ve yeniden `make smoke-live`. API alanı reddederse `LLM_REQUEST_REJECTED` görünür; o zaman ayarı `off`'a geri alın.
175	- **Test ortamında sağlayıcı veritabanımızı paylaşır:** Mock sağlayıcı anahtar deposunu ve istek kaydını bizimle aynı Postgres'te (ayrı şemada) tutar. `make chaos`'un db-down adımında veritabanı durunca sağlayıcı da isteklerini kaydedemez; bu yüzden o adımda istek sayısı karşılaştırılmaz. Gerçek bir SMS/e-posta sağlayıcısı bizim veritabanımızdan bağımsızdır.
176	
177	## Komutlar
178	
179	```bash
180	make help
181	```
182	
183	| Komut | İş |
184	|---|---|
185	| `make up` / `make down` | Yığını başlatır / durdurur |
186	| `make reset` | Yığını durdurur ve veritabanını siler |
187	| `make logs` | Logları izler (`make logs SERVICE=api`) |
188	| `make test` | Bütün testleri container içinde, internetsiz koşar |
189	| `make lint` | Go, TypeScript/Vue ve GitHub Actions linter'ları |
190	| `make api-smoke` | Örnek ve demo brief'i çalışan yığında, nginx üzerinden API'ye koşar; onay, gönder ve iki kontrol dahil. Sonda bütün seed'e gönderin 500 ms içinde döndüğünü ölçer (R14a) |
191	| `make send-check CAMPAIGN=<id>` | Biten bir gönderimi mock sağlayıcının kayıtlarıyla karşılaştırır; kanal başına 1 sn'lik tepe değeri hem gönderdiğimiz anda hem sağlayıcıya varışta gösterir |
192	| `make metrics` | Çalışan api ve worker'ın metriklerini basar (gönderim, kuyruk, LLM) |
193	| `make chaos` | Yığını bilerek bozar (worker'ı öldürme, sağlayıcı ve veritabanı kesintisi, %100 hata, hız ölçümü) ve kayıp ya da çift mesaj olmadığını kontrol eder |
194	| `make provider-faults P5XX=40` | mock sağlayıcının hata oranlarını değiştirir; değersiz çağrı varsayılanlara döner |
195	| `make scale-check` | 100.000 kullanıcıyla sayım ve kuyruğa alma süresini ayrı bir yığında ölçer |
196	| `make image-scan` | İmajları bilinen zafiyetlere karşı tarar (Trivy); düzeltmesi olan kritik bulguda başarısız olur |
197	| `make e2e` | Tarayıcı testi: örnek brief'i çalışan yığında yeni kampanya sayfasından biten gönderime kadar götürür, sonra send-check |
198	| `make screenshots` | Aynı akıştan README ekran görüntülerini `docs/img/`'e yazar (sahte modelle) |
199	| `make verify` | Faz sonu doğrulaması: lint, test, yığının sağlığı, API smoke testi ve tarayıcı testi; ilk hatada durur |
200	| `make secrets-scan` | gitleaks ile git geçmişi ve commit'lenebilecek dosyalar |
201	
202	## Geliştirme
203	
204	Klonladıktan sonra bir kez:
205	
206	```bash
207	make hooks
208	```
209	
210	Bu komut git pre-commit hook'unu kurar: her commit'te staged dosyalar ve `ai-sessions/` gitleaks ile taranır (Docker'da). CI her push ve PR'da `make lint`, `make test`, compose smoke testi, `make chaos`, `make image-scan` ve `make secrets-scan` koşar.
211	
212	Mimari ve kararlar: [docs/architecture.md](docs/architecture.md), [DECISIONS.md](DECISIONS.md).
213	
````

### Araç çağrısı: Grep

```
{
 "pattern": "giriş|yetki|oturum|login|rol",
 "path": "~/Desktop/case_study_claude/README.md",
 "output_mode": "content",
 "-i": true
}
```

#### Araç sonucu

```
76:### Gönderim bitince iki kontrol
85:- **Diğer kontroller:** sağlayıcıya gelen her isteğin worker'da bir deneme kaydı var; herhangi bir 1 saniyede 100'den fazla istek yok.
87:Bir kontrol tutmazsa komut 1 ile çıkar. `make api-smoke` aynı kontrolleri örnek brief, demo brief ve bütün seed'e yapılan gönderim (R14a ölçümü) için kendiliğinden yapar.
104:Kesinti ve çökme adımlarında sağlayıcıya giden istek sayısı, worker'ın kaydettiği denemelerle birebir tutmayabilir. Bu fark çıktıda nedeniyle birlikte yazılır; kayıp ve çift kontrolleri yine kesindir.
113:- İki worker olsa da gönderim bir kez başlar; iptal ile başlama aynı ana denk gelirse yalnızca biri olur. Hız sınırı, çift gönderim yasağı ve gönderim anındaki izin kontrolü aynen geçerlidir.
126:- Model iki metni tek seferde yazar; içerik adımında "Türkçe" ve "İngilizce" sekmeleri görünür. Her metin aynı sınırlardan ve doğruluk kontrollerinden ayrı geçer (tarih ve son gün kontrolleri yalnızca Türkçede).
190:| `make api-smoke` | Örnek ve demo brief'i çalışan yığında, nginx üzerinden API'ye koşar; onay, gönder ve iki kontrol dahil. Sonda bütün seed'e gönderin 500 ms içinde döndüğünü ölçer (R14a) |
193:| `make chaos` | Yığını bilerek bozar (worker'ı öldürme, sağlayıcı ve veritabanı kesintisi, %100 hata, hız ölçümü) ve kayıp ya da çift mesaj olmadığını kontrol eder |
```

### Araç çağrısı: Grep

```
{
 "pattern": "R36g|RateLimit.*LLM|LLMRate|USER |nonroot|NonRoot|runAsNonRoot|user:",
 "path": "~/Desktop/case_study_claude",
 "output_mode": "content",
 "glob": "!**/node_modules/**",
 "head_limit": 60
}
```

#### Araç sonucu

```
DECISIONS.md:561:| İmajlar | Çok aşamalı build; sürümü sabit, çok mimarili temel imajlar; root olmayan kullanıcı; exec biçiminde entrypoint | — | R35a, R36g, R42a |
DECISIONS.md:759:- **Revizyon (2026-12-01, Faz 5, R36g, planın 11. kararı ve M3 incelemesi): LLM üretimine istemci başına hız sınırı.**
backend/Dockerfile:5:ARG RUNTIME_IMAGE=gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
backend/Dockerfile:30:USER 65532:65532
backend/cmd/scc/main.go:106:	}, SendRate: sendRate, LLMRatePerMinute: llmRate, TrustProxy: api.ProxyTrust("web")}), log); err != nil {
backend/internal/api/api.go:42:	// LLMRatePerMinute limits each client's LLM generations (R36g,
backend/internal/api/api.go:44:	LLMRatePerMinute int
backend/internal/api/api.go:83:		llmLimit:   newClientLimiter(d.LLMRatePerMinute),
backend/internal/api/ratelimit.go:17:// and at most n in a row (R36g): GCRA per client in memory, one emission
backend/internal/api/ratelimit.go:152:			a.fail(w, r, apperr.New(apperr.RateLimited, "too many LLM requests from this client").With("retry_after", secs))
backend/internal/api/ratelimit_internal_test.go:10:// R36g, D19 (phase 5 revision): the limit's arithmetic on a clock the test
backend/internal/api/ratelimit_internal_test.go:50:// R36g: X-Real-IP names the client only when the proxy sent the request;
backend/internal/api/ratelimit_test.go:12:// R36g, D19 (phase 5 revision): each client may start N LLM generations in
backend/internal/api/ratelimit_test.go:19:	s := startWith(t, d, testkit.Options{LLMRatePerMinute: 2})
backend/internal/api/ratelimit_test.go:53:// R36g (review of M3): a request that never reaches the model (a stale
backend/internal/api/ratelimit_test.go:58:	s := startWith(t, d, testkit.Options{LLMRatePerMinute: 2})
backend/internal/config/config.go:62:	{Name: "LLM_RATE_PER_MINUTE", Default: "10", Services: []Service{API}, Description: "LLM generations (audience or content) one client may start per minute (R36g); 0: no limit."},
backend/internal/dbadmin/dbadmin.go:116:		const alter = "SELECT format('ALTER ROLE %I WITH LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD %L', $1::text, $2::text)"
backend/internal/devtools/scrub/scrub.go:109:var genericUsers = map[string]bool{"Shared": true, "node": true, "nonroot": true, "runner": true, "user": true}
backend/internal/devtools/scrub/scrub_test.go:81:		"seed user: ayse.yilmaz21@example.org",
backend/internal/devtools/scrub/scrub_test.go:83:		"container path: /home/node/app and /home/nonroot",
backend/internal/llm/calls.go:11:// makes under it. The api's per-client limit (R36g) charges a request only
backend/internal/llm/runner_test.go:76:	h.requests = append(h.requests, sent{at: time.Now(), raw: raw, user: user})
backend/internal/policy/compose_test.go:88:	for file, user := range map[string]string{"backend/Dockerfile": "USER 65532:65532", "web/Dockerfile": "USER 101:101", "web/e2e/Dockerfile": "USER pwuser"} {
backend/internal/policy/compose_test.go:111:			t.Errorf("%s: runtime image must run as %s", file, strings.TrimPrefix(user, "USER "))
backend/internal/segment/compile.go:102:// Channel describes how a channel reaches a user: the consent column and the
backend/internal/testkit/stack.go:42:	// LLMRatePerMinute limits each client's LLM requests (R36g); 0: no limit.
backend/internal/testkit/stack.go:43:	LLMRatePerMinute int
backend/internal/testkit/stack.go:131:		LLMRatePerMinute: o.LLMRatePerMinute,
docs/api.md:426:| `RATE_LIMITED` | 429 | Bu istemci kitle ve içerik üretimini sınırdan sık başlattı: ortalama dakikada `LLM_RATE_PER_MINUTE` (10), art arda en fazla aynı sayı. `Retry-After` başlığı ve `params.retry_after` (sn) beklemeyi söyler; modele ulaşmayan istek hak harcamaz (R36g, D19) |
docs/requirements.md:200:  6. Diğerleri: R57, R58, R60, R37b–c, R32d, R36g, R8e.
scripts/smoke.sh:38:# R36g: no process of the stack runs as root (postgres drops to its own user
web/Dockerfile:34:USER 101:101
web/e2e/Dockerfile:16:USER pwuser
web/nginx/nginx.conf:51:            # The client the per-client LLM limit counts (R36g).
web/src/__tests__/errors.spec.ts:43:describe('rate limit text (R36g)', () => {
web/src/__tests__/ui-gaps.spec.ts:220:describe('rate limit wait (R36g)', () => {
web/src/components/ErrorBanner.vue:14:// RATE_LIMITED carries the wait in seconds (R36g). It is counted down on the
web/src/i18n/errors.ts:88:// an unfilled placeholder (R36g; the API always sends one, this is the
web/src/stores/campaign.ts:252:  // The wait of a RATE_LIMITED error is over: the error box goes away (R36g).
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/policy/compose_test.go",
 "offset": 75,
 "limit": 45
}
```

#### Araç sonucu

```
75			for _, n := range nets {
76				if n == "edge" {
77					onEdge = append(onEdge, name)
78				}
79			}
80		}
81		slices.Sort(onEdge)
82		if !slices.Equal(onEdge, []string{"api", "web"}) {
83			t.Errorf("services on edge = %v, want [api web]", onEdge)
84		}
85	}
86	
87	func TestDockerfileRules(t *testing.T) {
88		for file, user := range map[string]string{"backend/Dockerfile": "USER 65532:65532", "web/Dockerfile": "USER 101:101", "web/e2e/Dockerfile": "USER pwuser"} {
89			text := readFile(t, file)
90			for _, m := range dockerArg.FindAllStringSubmatch(text, -1) {
91				if strings.HasSuffix(m[1], "_IMAGE") && !strings.Contains(m[2], "@sha256:") {
92					t.Errorf("%s: %s=%s is not pinned by digest", file, m[1], m[2])
93				}
94			}
95			for _, line := range strings.Split(text, "\n") {
96				fields := strings.Fields(line)
97				if len(fields) >= 2 && fields[0] == "FROM" {
98					ref := fields[1]
99					if strings.HasPrefix(ref, "--platform") && len(fields) >= 3 {
100						ref = fields[2]
101					}
102					if !strings.HasPrefix(ref, "${") && !strings.Contains(text, "AS "+ref+"\n") {
103						t.Errorf("%s: FROM %s must use a pinned ARG or an earlier stage", file, ref)
104					}
105				}
106				if len(fields) >= 2 && (fields[0] == "ENTRYPOINT" || fields[0] == "CMD") && !strings.HasPrefix(fields[1], "[") {
107					t.Errorf("%s: %s must use exec form", file, line)
108				}
109			}
110			if !strings.Contains(text, user) {
111				t.Errorf("%s: runtime image must run as %s", file, strings.TrimPrefix(user, "USER "))
112			}
113		}
114	}
115	
116	// The Makefile runs go-tidy and web-lock with the same pinned images.
117	func TestMakefilePinsMatchDockerfiles(t *testing.T) {
118		makeVars := map[string]string{}
119		for _, m := range makeVar.FindAllStringSubmatch(readFile(t, "Makefile"), -1) {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/scripts/smoke.sh",
 "offset": 30,
 "limit": 30
}
```

#### Araç sonucu

```
30	# `docker compose port` prints ":0" for an unpublished port, so read the
31	# container's actual host port bindings instead.
32	no_host_port() {
33		id=$(docker compose ps -q postgres) && [ -n "$id" ] &&
34			[ "$(docker inspect -f '{{json .HostConfig.PortBindings}}' "$id")" = "{}" ]
35	}
36	check "postgres publishes no host port" no_host_port
37	
38	# R36g: no process of the stack runs as root (postgres drops to its own user
39	# in its entrypoint; our images run as a fixed non-root user).
40	no_root() {
41		out=$(docker compose top postgres mock-llm mock-provider api worker web) && [ -n "$out" ] &&
42			! printf '%s\n' "$out" | awk 'NR > 1 && ($3 == "root" || $3 == "0") { found = 1 } END { exit !found }'
43	}
44	check "no process runs as root" no_root
45	
46	exit $fail
47	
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
55	      - name: the live LLM smoke test's steps, against the mock (R28f)
56	        run: make smoke-live
57	        env:
58	          SMOKE_LIVE_DRY_RUN: "1"
59	      - name: service logs
60	        if: failure()
61	        run: docker compose logs --no-color --timestamps
62	      - name: stop the stack
63	        if: always()
64	        run: make down
65	
66	  chaos:
67	    name: chaos
68	    runs-on: ubuntu-24.04
69	    timeout-minutes: 40
70	    steps:
71	      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
72	        with:
73	          persist-credentials: false
74	      - name: docker compose up
75	        run: make up
76	      - name: kill the worker, stop the provider and the database, fail every request
77	        run: make chaos
78	      - name: service logs
79	        if: failure()
80	        run: docker compose logs --no-color --timestamps
81	      - name: stop the stack
82	        if: always()
83	        run: make down
84	
85	  e2e:
86	    name: browser test
87	    runs-on: ubuntu-24.04
88	    timeout-minutes: 30
89	    steps:
90	      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
91	        with:
92	          persist-credentials: false
93	      - name: docker compose up
94	        run: make up
95	      - name: the sample brief in a browser, from the new campaign page to a completed send
96	        run: make e2e
97	        env:
98	          E2E_ARTIFACTS: e2e-artifacts
99	      - name: keep the trace of a failed run
100	        if: failure()
101	        uses: actions/upload-artifact@cf430e030ddbb5b0abf93d22962f4752f3646cd9 # v7.0.2
102	        with:
103	          name: e2e-artifacts
104	          path: e2e-artifacts
105	          retention-days: 7
106	      - name: service logs
107	        if: failure()
108	        run: docker compose logs --no-color --timestamps
109	      - name: stop the stack
110	        if: always()
111	        run: make down
112	
113	  images:
114	    name: image scan
115	    runs-on: ubuntu-24.04
116	    timeout-minutes: 30
117	    steps:
118	      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
119	        with:
120	          persist-credentials: false
121	      - name: build the images and scan them (Trivy)
122	        run: make image-scan
123	
124	  secrets:
125	    name: secret scan
126	    runs-on: ubuntu-24.04
127	    timeout-minutes: 10
128	    steps:
129	      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
130	        with:
131	          fetch-depth: 0
132	          persist-credentials: false
133	      - name: gitleaks on the history and the files (ai-sessions/ included)
134	        run: make secrets-scan
135	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/scripts/image-scan.sh"
}
```

#### Araç sonucu

```
1	#!/bin/sh
2	# R36a: scans the images of the stack for known vulnerabilities with Trivy,
3	# pinned by digest: the images compose builds (backend services and web) and
4	# the pinned postgres image. An image is saved to a tar and scanned from a
5	# read-only mount: the scanner gets no Docker socket. HIGH and CRITICAL
6	# findings that have a fix are listed; a CRITICAL one fails the scan.
7	# Findings without a fix are skipped (nothing to do but wait for the base
8	# image). Accepted exceptions are in scripts/image-scan/<service>.ignore,
9	# each with its reason. Needs docker and network: Trivy downloads its
10	# vulnerability database into a cache volume. Usage: make image-scan.
11	set -u
12	
13	root=$(cd "$(dirname "$0")/.." && pwd)
14	trivy=aquasec/trivy:0.76.2@sha256:8f6bb947dbc528902e11f2f5be52f7b519f6a39d5d148f41166f2040499768fb
15	project=${COMPOSE_PROJECT_NAME:-scc}
16	work=$(mktemp -d)
17	trap 'rm -rf "$work"' EXIT
18	fail=0
19	
20	if ! docker compose -f "$root/compose.yaml" build --quiet >"$work/build.log" 2>&1; then
21		tail -20 "$work/build.log"
22		echo "FAIL the images do not build"
23		exit 1
24	fi
25	postgres=$(sed -n 's/^ *image: *\(postgres:[^ ]*\) *$/\1/p' "$root/compose.yaml" | head -n 1)
26	docker pull --quiet "$postgres" >/dev/null || {
27		echo "FAIL cannot pull $postgres"
28		exit 1
29	}
30	
31	scan() { # scan <service> <args...>
32		svc=$1
33		shift
34		ignore=""
35		if [ -f "$root/scripts/image-scan/$svc.ignore" ]; then
36			cp "$root/scripts/image-scan/$svc.ignore" "$work/ignore"
37			ignore="--ignorefile /scan/ignore"
38		fi
39		# shellcheck disable=SC2086
40		docker run --rm -v "$work:/scan:ro" -v scc-trivy-cache:/root/.cache "$trivy" image --quiet \
41			--input /scan/image.tar --scanners vuln --ignore-unfixed $ignore "$@"
42	}
43	
44	for pair in "postgres=$postgres" "api=$project-api" "worker=$project-worker" "mock-llm=$project-mock-llm" \
45		"mock-provider=$project-mock-provider" "migrate-seed=$project-migrate-seed" "web=$project-web"; do
46		svc=${pair%%=*}
47		ref=${pair#*=}
48		echo "== $svc ($ref)"
49		rm -f "$work/ignore"
50		if ! docker save -o "$work/image.tar" "$ref"; then
51			echo "FAIL cannot save $ref"
52			fail=1
53			continue
54		fi
55		if ! scan "$svc" --severity HIGH,CRITICAL --format table; then
56			echo "FAIL the scan of $svc did not run"
57			fail=1
58		elif ! scan "$svc" --skip-db-update --severity CRITICAL --exit-code 1 --format table >/dev/null; then
59			echo "FAIL $svc has a CRITICAL vulnerability with a fix"
60			fail=1
61		else
62			echo "ok   $svc: no CRITICAL vulnerability with a fix"
63		fi
64		rm -f "$work/image.tar"
65	done
66	[ "$fail" = 0 ] && echo "image-scan: passed" || echo "image-scan: FAILED"
67	exit $fail
68	
```

### Araç çağrısı: Grep

```
{
 "pattern": "image-scan|Trivy",
 "path": "~/Desktop/case_study_claude/DECISIONS.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
734:  - **Tarama:** `make image-scan` ve CI'daki `image scan` işi, yığının imajlarını Trivy 0.76.2 (digest'le sabit) ile tarar: compose'un derlediği backend ve web imajları ile sabitlenmiş postgres. İmaj tar'a kaydedilip salt okunur bağlanır; tarayıcıya Docker soketi verilmez. Düzeltmesi olan CRITICAL bulgu kırmızıdır, HIGH bulgular listelenir. Düzeltmesi olmayanlar atlanır, çünkü taban imaj güncellenene kadar yapılacak bir şey yoktur.
736:  - **Kabul edilen istisna:** CVE-2025-68121 `scripts/image-scan/postgres.ignore`'da gerekçesiyle durur. gosu yalnızca kullanıcı değiştirip sunucuyu başlatır, TLS bağlantısı açmaz. Sabitlenmiş digest `postgres:16-alpine`'ın en yenisidir (2026-11-18); daha yeni bir imaj bu gosu'yu yeniden derlemedi. İmaj güncellenince istisna yeniden değerlendirilir.
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 709,
 "limit": 90
}
```

#### Araç sonucu

```
709	## D18 — Gizli bilgi korumaları ve CI
710	
711	- **Bağlam:** `ai-sessions/` altındaki oturum kayıtları paylaşılacak (R50). Claude'un okuduğu ya da ekrana bastığı her şey bu kayıtlara girer; API key ne kayıtlara ne repoya girmeli (R51b). CI her push ve PR'da lint, test ve smoke testi koşmalı (R55). Kullanıcı isteği (2026-11-29): `.env` için Read/Edit deny kuralı; `.env` okuyan ya da `git commit --no-verify` ile pre-commit taramasını atlayan Bash komutlarını durduran bir PreToolUse hook'u; gitleaks pre-commit taraması (`ai-sessions/` dahil); GitHub Actions CI. Sözdizimi Claude Code dokümanından ve yayımlanmış ayar şemasından doğrulandı.
712	- **Seçenekler:**
713	  - (a) Katmanlı koruma: izin kuralları + bash-guard hook'u + commit-gate + git pre-commit hook'unda gitleaks (sabit Docker imajı) + CI.
714	  - (b) İzin kuralları ve pre-commit framework'ünün (pre-commit.com) gitleaks hook'u.
715	  - (c) Claude Code sandbox'ı: Bash komutlarında işletim sistemi düzeyinde okuma yasağı.
716	- **Karar:** (a).
717	  - İzin kuralları `Read(//**/.env)` ve `Edit(//**/.env)`. Dokümana göre `./path` oturumun o anki dizinine göre çözülür; bu oturumda dizin `backend/`'e kaydığında `./.env` kökü kapsamazdı. `Write(path)` kuralları eşleşmez; `Read` deny kuralı Write'ı da kapsar.
718	  - Hook'lar exec biçiminde (`command` + `args`) ve `onFailure: block`. Hook çökerse ya da zaman aşımına uğrarsa komut engellenir (Claude Code 2.1.295+; ortamdaki sürüm 2.1.330).
719	  - bash-guard her Bash komutunda çalışır; komutu kabuk gibi ayrıştırır (tırnaklar, `;`, `&&`, `$(...)`, `sh -c`) ve dört grup komutu engeller: `.env` okuma, kökten özyinelemeli arama, `.env` değerlerini basma, pre-commit taramasını atlama ya da kapatma.
720	  - gitleaks v8.30.1, index digest'iyle sabit; container `--network none` koşar, bulgular maskelenir. Pre-commit staged hâlleri ve her commit'te `ai-sessions/`'ın tamamını tarar. `make secrets-scan` git geçmişini ve commit'lenebilecek bütün dosyaları tarar.
721	  - CI: GitHub Actions, `ubuntu-24.04` (amd64). `actions/checkout` commit SHA'sıyla sabit, token salt okunur, gizli bilgi kullanılmaz. Dört iş: lint (actionlint dahil), `make test`, `make up` + `make smoke`, `make secrets-scan`.
722	- **Gerekçe:**
723	  - Doküman, deny kurallarının dosyayı adlandırmadan okuyan komutları (`grep -r pattern .`) ve dosyayı kendisi açan betikleri kapsamadığını yazıyor; bash-guard bu boşluğu daraltır.
724	  - (b)'deki pre-commit framework'ü host'ta Python ister (Y22) ve `SKIP=gitleaks` ile atlanabilir.
725	  - (c) en güçlü korumadır, ama her komutun çalışma biçimini değiştirir (Docker soketi, ağ izinleri). Ayrı bir karar olarak öneriliyor.
726	  - CI, GitHub runner'ları amd64 olduğu için native amd64 koşusunu da sağlar (R42a).
727	- **Bedel:**
728	  - bash-guard metinde `.env` geçen her komutu engeller; bunların bir kısmı yanlış alarmdır. `.env.example` ve kaçışlı `\.env` serbesttir.
729	  - Her commit Docker ister; Docker kapalıyken commit reddedilir.
730	  - CI imajları her koşuda sıfırdan derler (birkaç dakika).
731	- **Açık:** (c) sandbox önerisi kullanıcının kararını bekliyordu; Faz 5'te kapalı kalmasına karar verildi (aşağıdaki revizyon).
732	- **İlgili:** R27, R28, R41, R48, R50, R51, R55, Y22; D16, D17.
733	- **Revizyon (2026-12-01, Faz 5): imaj taraması (R36a) ve sandbox kararı.**
734	  - **Tarama:** `make image-scan` ve CI'daki `image scan` işi, yığının imajlarını Trivy 0.76.2 (digest'le sabit) ile tarar: compose'un derlediği backend ve web imajları ile sabitlenmiş postgres. İmaj tar'a kaydedilip salt okunur bağlanır; tarayıcıya Docker soketi verilmez. Düzeltmesi olan CRITICAL bulgu kırmızıdır, HIGH bulgular listelenir. Düzeltmesi olmayanlar atlanır, çünkü taban imaj güncellenene kadar yapılacak bir şey yoktur.
735	  - **İlk koşunun bulguları (2026-12-01):** Kendi Go imajlarımızda (distroless) HIGH ya da CRITICAL yok. web (nginx Alpine) 6 HIGH. postgres 7 HIGH (Alpine paketleri, örneğin libxml2) ve gosu'nun Go kütüphanesinde 25 HIGH ile 1 CRITICAL (CVE-2025-68121, crypto/tls).
736	  - **Kabul edilen istisna:** CVE-2025-68121 `scripts/image-scan/postgres.ignore`'da gerekçesiyle durur. gosu yalnızca kullanıcı değiştirip sunucuyu başlatır, TLS bağlantısı açmaz. Sabitlenmiş digest `postgres:16-alpine`'ın en yenisidir (2026-11-18); daha yeni bir imaj bu gosu'yu yeniden derlemedi. İmaj güncellenince istisna yeniden değerlendirilir.
737	  - **Alternatif (seçilmedi):** Yalnızca rapor; hiç kırmızı olmazdı.
738	  - **(c) Claude Code sandbox'ı (kullanıcı kararı, Faz 5 planının 12. kararı):** Kapalı kalır. Faz 5'in Docker ağırlıklı işiyle (Docker soketi, ağ) çakışır. Katman 1 ve 2'nin metin eşleştirmesi olması bilinen sınır olarak CLAUDE.md'de yazılı.
739	- **Durum:** Kabul (2026-11-29; kullanıcı isteğiyle, Faz 3 içinde).
740	
741	## D19 — API sözleşmesi ve istek kapısı
742	
743	- **Bağlam:** Faz 4'te uçlar, başlıklar, hata zarfı ve canlı akış koda döküldü. Ayrıntılı sözleşme [docs/api.md](docs/api.md)'de.
744	- **Karar ve alternatifler:**
745	
746	| Konu | Karar | Alternatif | Neden |
747	|---|---|---|---|
748	| Sürüm | Yanıtlarda `ETag: "<version>"`; düzenlemeler `If-Match` ister (yoksa 428), eski sürüm 409 ve `current_version` | Sürümü gövdede taşımak | Standart HTTP başlıkları; istemci ve testler sürümü tek yerden okur |
749	| Hata zarfı | `code`, `message`, `params`, `errors[]` (JSON pointer, alan kodu, parametreler) | Yalnızca kod ve mesaj | Arayüz hatayı alanın yanında gösterir; aynı liste onarım isteğine de gider |
750	| Kod kayıt defteri | `internal/apperr` kodları ve HTTP durumlarını tutar; `docs/api.md` ve `web/src/i18n/errors.ts` aynı kodları listeler; `TestErrorCodesDocumented` üçünü karşılaştırır | Kodları handler'larda serbest metin olarak yazmak | Belge, arayüz ve kod birbirinden kaymaz |
751	| İstek doğrulaması | Ham bayt (64 KiB, UTF-8, tek değer, yinelenen anahtar yok, metinlerde U+0000 yok) → JSON Schema → katı çözüm → alan kuralları | Yalnızca Go struct'ına çözmek | Go'nun çözücüsü eksik alanı sıfırlar, yinelenen anahtarda sonuncuyu tutar (D14) |
752	| Yol ve yöntem | Bilinen yolda yanlış yöntem 405 ve `Allow`; bilinmeyen yol JSON 404 | Her ikisine 404 | İstemci hatası ayırt edilir; smoke testi 404'ün Go'dan geldiğini görür |
753	| Liste | Yeniden eskiye, `(created_at, id)` üzerinden opak imleç | Sayfa numarası | Eşzamanlı eklemelerde kayma olmaz |
754	| Kimlikler | Kampanya, sürüm ve çağrı kimlikleri Go'da UUIDv4; mesaj kimliği SQL'de UUIDv5 (D3) | Sequence | Uygulama rolüne sequence yetkisi gerekmez; kimlik istemciye sızdırılabilir bir sıra taşımaz |
755	| Elle kural | `PUT /segment` her geçerli kuralı kabul eder; arayüz yalnızca değer düzeltmeye izin verir (Y7) | Sunucuda da yapısal değişikliği reddetmek | Koruma doğrulayıcıdadır; kısıt arayüzün sadeliği için |
756	
757	- **Revizyon (2026-11-30, M2):** Ham bayt kontrolü metinlerde U+0000'ı da reddeder (`NUL_CHARACTER`); önceden böyle bir brief veritabanında hata verip 500 dönüyordu. Aynı kontrol LLM çıktısına da uygulanır. Brief'in kırpılması iki tarafta aynı kümeyle yapılır (`textx.TrimSpace`, `trimSpace`; ortak vektörler).
758	- **İlgili:** R1, R4, R5, R21, R33, R36, R39, Y7, Y24; D7, D10, D13.
759	- **Revizyon (2026-12-01, Faz 5, R36g, planın 11. kararı ve M3 incelemesi): LLM üretimine istemci başına hız sınırı.**
760	  - **Ne:** `POST /segment` ve `POST /content`, istemci başına ortalama dakikada `LLM_RATE_PER_MINUTE` (10) üretim ve art arda en fazla aynı sayı. Aşan istek 429 `RATE_LIMITED` alır, `Retry-After` başlığı ve `params.retry_after` (sn) beklemeyi söyler; arayüz Türkçe bekleme mesajı gösterir ve bekleme süresini saniye saniye geri sayar. Beklerken "Tekrar dene" göstermez (yine reddedilirdi); süre bitince mesajı kutusuyla birlikte kaldırır. Ekran okuyucu mesajı ilk hâliyle bir kez duyar, saniyeler yalnızca görünür. Yanıtta bekleme yoksa "biraz sonra" der (M4: ekranda kalan sabit "4 sn sonra" kısa sürede yanlış olur).
761	  - **Nasıl:** api sürecinin belleğinde, istemci başına GCRA: her dakika/N'de bir hak, N'lik kova. İlk dakikada en fazla 2N−1 istek geçebilir; ortalama N'dir. Modele hiç ulaşmayan istek (eski sürüm, süren üretim, olmayan kampanya) hakkını geri alır: runner'ın çağrı sayacı istek bağlamında tutulur. Boştaki istemciler dakikada bir temizlenir.
762	  - **İstemci kimliği:** nginx'in `X-Real-IP`'si, yalnızca istek nginx'ten (compose'da `web` adının çözüldüğü adres) geldiyse kullanılır. nginx başlığı tarayıcının gönderdiğiyle ezer; başka bir eşten gelen başlık yok sayılır, sınır eşin adresiyle sayılır.
763	  - **Saat:** Sürecin kendi saati (`time.Now`); sınır saklanmadığı için D9'un veritabanı saati burada rol oynamaz (D9'daki istisna).
764	  - **Alternatifler (seçilmedi):** Kampanya başına sınır (üretim kirası zaten aynı anda tek üretim sağlar, ama çok kampanyayla döngüyü durdurmaz); veritabanında paylaşılan sınırlayıcı (birden çok api replikasında doğru olur, ama her üretime bir yazım ekler); nginx `limit_req` (yapılandırmada kalır ve Türkçe hata zarfıyla yanıt veremez).
765	  - **Bedel:** Docker NAT'ının arkasında bütün tarayıcılar tek istemci sayılır; api-smoke (7 üretim) ve smoke-live (2) aynı kovayı paylaşır. Birden çok api replikasında her biri ayrı N verir.
766	  - **Testler:** `TestClientLimiterArithmetic` (tam 30 sn bekleme, yeniden dolum, iade, temizlik), `TestClientKeyTrustsOnlyTheProxy`, `TestLLMRequestsAreLimitedPerClient` (kitle ve içerik ucu), `TestARequestThatNeverReachedTheModelIsNotCharged`.
767	- **Durum:** Kabul (2026-11-30; Faz 4 planıyla onaylandı).
768	
769	## D20 — LLM istemcisi ve çalıştırma döngüsü
770	
771	- **Bağlam:** Faz 4 M2'de brief'ten kitle kuralını LLM üretir (key yoksa mock-llm, varsa Claude). Key olmadığı için gerçek API canlı doğrulanamıyor (Risk 1). Bu yüzden istek biçimi testle sabitlenir, mock gerçek API'nin kurallarını uygular (D21) ve her çıktı backend'de doğrulanır (D5).
772	- **Karar ve alternatifler:**
773	
774	| Konu | Karar | Alternatif | Neden |
775	|---|---|---|---|
776	| İstemci | `option.WithoutEnvironmentDefaults()`: base URL ve key yalnızca `internal/config`'ten gelir. SDK retry'ı kapalı (`WithMaxRetries(0)`); istek ve yanıt dökümleri kullanılmaz | SDK varsayılanları | `ANTHROPIC_*` değişkenleri ve profil dosyaları isteği sessizce değiştiremez. Retry'lar çarpılmaz. Dökümler key başlığını içerir |
777	| İstek | SDK'nın beta ad alanı (`client.Beta.Messages.New`): `output_config.format` ile JSON Schema, `output_config.effort`; refusal fallback açıksa `fallbacks: "default"` ve beta başlığı. `thinking`, sampling parametreleri, prefill ve `tool_choice` gönderilmez | Kararlı ad alanı ve JSON'u prompt'ta istemek | Fallback yalnızca beta'da. Şema uyumunu API zorlar; backend yine de doğrular. claude-opus-5-5'te bu parametreler 400 döner |
778	| Effort ve `max_tokens` | `LLM_EFFORT=low`; segment için `max_tokens` 16.000 (düşünme de bu bütçeden düşer) | `medium` (modelin varsayılanı) | İş basit; gecikme önemli. Gerçek modelde ölçülemedi |
779	| Refusal fallback | Açık (Faz 5'te varsayılanı kapalıya çevrildi; aşağıdaki revizyon); `LLM_REFUSAL_FALLBACK=off` kapatır. Yedek modelin çıktısı da aynı doğrulayıcıdan geçer. Yanıtı veren model `llm_calls.served_model`'e, kullanıldığı da `fallback_used`'a yazılır ve arayüzde gösterilir | Kapalı: ret `LLM_REFUSED` ile biter | Gerçek modeldeki ret kullanıcıya hata yerine yanıt olarak döner. API alanı reddederse her çağrı 400 alır; o zaman değişkenle kapatılır (README) |
780	| Hata sınıfları | 408, 409, 429, 5xx (529 dahil) ve bağlantı hataları geçicidir: en fazla 2 retry. Bekleme max(`retry-after`, 1 sn·2ⁿ⁻¹ ±%20), istek içinde bir zamanlayıcıyla. `retry-after` kırpılmaz: tamsayı saniye, HTTP tarihi ya da `retry-after-ms` okunur; geçersiz değer (kesirli, negatif, `inf`) yok sayılır ve geri çekilme uygulanır. Adımın kalan süresine sığmayan `retry-after` adımı bitirir; erken denenmez. 400, 401, 402, 403, 404 ve diğer kalıcı durumlar kesindir, retry yoktur. `refusal` durdurur. `max_tokens` geçersizdir; çıktı tam görünse bile kullanılmaz (`OUTPUT_TRUNCATED`). Doğrulama hatası en fazla 2 onarım alır. `uninterpretable` nihaidir, onarılmaz | SDK'nın retry'ı | Her deneme kaydedilir; bütçe tek yerde tutulur (D6) |
781	| Bütçe | Adım başına en fazla 5 çağrı (1 + 2 retry + 2 onarım) | Ayrı bütçeler | D6; `TestCallBudgetIsFive` |
782	| Zaman aşımları | Çağrı 30 sn, adım 100 sn; istemci giderse çağrı iptal edilir | Tek zaman aşımı | Üretim kirası (120 sn) adımdan uzundur: çalışan adım kirasını kaybetmez. Çöken api kampanyayı en geç 120 sn sonra bırakır |
783	| Onarım | Tek turluk yeni istek: zarfta brief, önceki çıktı ve JSON yollu hatalar; asistan turu geri gönderilmez | Çok turlu konuşma | Prefill yasağı ve düşünme blokları yüzünden çok turlu yapı kırılgan |
784	| Zarf | Kullanıcı mesajı tek JSON nesnesi: `brief`, onarımda `repair` | Serbest metin, etiketler | Brief'teki metin (`</brief>` gibi) prompt'un yapısını bozamaz; alıcı verisi gitmez (R30d) |
785	| Kayıt | Her deneme `llm_calls`'a yazılır, istemci gitse de (`context.WithoutCancel`, 5 sn süre sınırıyla): `run_id`, tür (`initial`, `retry`, `repair`), sonuç, HTTP durumu, yanıtı veren model, doğrulama hataları, ham çıktı (en fazla 64 KiB). U+0000, Postgres saklayamadığı için U+FFFD olarak yazılır. İstek başlıkları ve key kaydedilmez | Yalnız başarılı çağrıyı kaydetmek | R32 denetimi; arayüz deneme sayısını buradan gösterir |
786	| Prompt | `internal/llm/prompts/segment.v1.txt` gömülüdür. Yeni metin yeni dosya ve yeni sürüm demektir; yayımlanmış her prompt'un özeti testte sabittir (`TestPublishedPromptsDoNotChange`) | Kodda sabit metin | Her `llm_calls` satırı gönderildiği metni sürümüyle anar |
787	| Kira ve yazım | Kira tek UPDATE'le alınır (sürüm, düzenlenebilir durum, boş kira). LLM çağrısı transaction dışında yapılır. Sonuç sürüm ve kira token'ıyla tek CAS'la yazılır; başarısızlıkta ya da istemci gidince kira bırakılır (5 sn süre sınırıyla). Kirası dolup başkasına geçen üretim yazamaz | Çağrı boyunca `SELECT … FOR UPDATE` | LLM süresince satır kilidi tutulmaz. Arada yapılan düzenleme kazanır, sonuç atılır (D13) |
788	
789	- **Bedel:** Fallback alanı, yanıtı veren modelin bildirimi ve `usage` ayrıntıları gerçek API'de doğrulanamadı; mock'un `fallback` senaryosu SDK'nın ayrıştırmasını sınar. `retry-after` testi gerçek zamanda en az 1 sn bekler.
790	- **Revizyon (2026-11-30, M3):** Akışlı çağrılar (D23) aynı döngüden geçer: retry, onarım ve beş çağrılık bütçe ortaktır; bir `Observer` metni geldikçe alır. Akışa özgü sonuçlar: akış ortasındaki hata olayı türüne göre sınıflanır (200 durumundan sonra gelir); `message_stop` olmadan kopan akış `stream_incomplete` olur ve yeniden denenir, metni doğrulanmaz; zamanlayıcıların kestiği çağrı `first_event_timeout`, `idle_timeout` ya da `total_timeout` kaydıyla zaman aşımıdır. Akış çağrılarında SDK'ya istek süresi verilmez: gövdenin okunmasını da kısıtlardı.
791	- **İlgili:** R2, R24–R26, R28, R30, R32, R33d; D5, D6, D13, D21, D23.
792	- **Revizyon (2026-12-01, Faz 5, kullanıcı kararı):** Refusal fallback'in varsayılanı `off`. Geliştirme ortamında API key yoktu ve beta alanı gerçek API'yle hiç denenmedi. Değerlendirici kendi key'iyle çalıştırırsa ve API alanı reddederse her LLM çağrısı 400 alır, bütün LLM akışı kırılırdı; bu risk alınmadı. Kapalıyken model reddederse adım `LLM_REFUSED` ile biter (önceki alternatif). Key'i olan `LLM_REFUSAL_FALLBACK=on` ile açar ve `make smoke-live` ile dener; API alanı reddederse çıktı `LLM_REQUEST_REJECTED` gösterir ve ayarı geri almayı söyler. `TestRefusalFallbackIsOffByDefault`. Fallback kodu ve testleri (mock'un `fallback` senaryoları) yerinde kalır.
793	- **Durum:** Kabul (2026-11-30; Faz 4 planının 3. ve 6. kararları).
794	
795	## D21 — mock-llm ve api-smoke
796	
797	- **Bağlam:** Key yokken akış mock-llm ile çalışır (R29), testler ağa çıkmaz (R27b). Mock'un gevşek olması, üretimde 400 alacak bir isteğin testlerde geçmesi demektir.
798	- **Karar ve alternatifler:**
```

### Araç çağrısı: Grep

```
{
 "pattern": "scale-check|SEED_USERS|100\\.000",
 "path": "~/Desktop/case_study_claude",
 "output_mode": "content",
 "glob": "*.{md,sh,yaml,go}"
}
```

#### Araç sonucu

```
CLAUDE.md:80:scripts/                 smoke.sh, api-smoke.sh, e2e.sh, send-check.sh, chaos.sh, scale-check.sh, smoke-live.sh, image-scan.sh (+ image-scan/ istisnaları), verify.sh, clean-clone-check.sh, secrets-scan.sh
CLAUDE.md:107:| `make scale-check` | 100.000 kullanıcılık ayrı bir compose projesinde sayım ve kuyruğa alma sürelerini ölçer (R37b) |
README.md:195:| `make scale-check` | 100.000 kullanıcıyla sayım ve kuyruğa alma süresini ayrı bir yığında ölçer |
backend/cmd/scc/main.go:196:	users, err := env.Int("SEED_USERS")
backend/internal/config/config.go:72:	{Name: "SEED_USERS", Default: "5000", Services: []Service{MigrateSeed}, Description: "Number of seed users."},
backend/internal/config/config_test.go:57:	env := ForLookup(MigrateSeed, lookupFrom(map[string]string{"SEED_USERS": "many"}))
backend/internal/config/config_test.go:58:	if _, err := env.Int("SEED_USERS"); err == nil {
backend/internal/config/config_test.go:59:		t.Fatal("want an error for a non-numeric SEED_USERS")
backend/internal/config/config_test.go:62:	if n, err := env.Int("SEED_USERS"); err != nil || n != 5000 {
backend/internal/config/config_test.go:63:		t.Fatalf("default SEED_USERS = %d, %v; want 5000", n, err)
compose.yaml:52:      SEED_USERS: ${SEED_USERS:-5000}
docs/requirements.md:92:| R37 | NF | Ölçeklenebilirlik | (a) Kitle sayımı ve kuyruğa alma DB içinde toplu yapılır (alıcılar uygulama belleğine tek tek yüklenmez); çoklu worker davranışı DECISIONS.md'de açıklanır; (b) `SEED_USERS=100000` ile sayım ≤ 2 sn, kuyruğa alma ≤ 30 sn; ölçülüp README'ye yazılır; (c) 2 worker replikasıyla R15 ve R16 testleri geçer | B §Mimari ("ölçeklenebilirlik"); C §İş bağlamı ("milyonlarca kişiye") | ◆ | MVP (a); Bonus (b, c) | açık |
scripts/scale-check.sh:2:# R37b: with SEED_USERS=100000 the audience count takes <= 2 s and queuing
scripts/scale-check.sh:5:# removes it at the end. Needs docker and curl. Usage: make scale-check.
scripts/scale-check.sh:14:compose() { WEB_PORT=$port SEED_USERS=$users docker compose -f "$root/compose.yaml" -p "$project" "$@"; }
scripts/scale-check.sh:81:echo "scale-check: users=$users count=${count_s}s send=${send_s}s queued=${q:-?}s messages=$msgs"
```

### Araç çağrısı: Grep

```
{
 "pattern": "R37",
 "path": "~/Desktop/case_study_claude",
 "output_mode": "content",
 "glob": "*.{md,sh,go,ts}"
}
```

#### Araç sonucu

```
CLAUDE.md:107:| `make scale-check` | 100.000 kullanıcılık ayrı bir compose projesinde sayım ve kuyruğa alma sürelerini ölçer (R37b) |
DECISIONS.md:67:- **İlgili:** R14, R15, R16, R20, R35, R37, R42.
DECISIONS.md:126:  - Yeterdi, ama yalnızca tek worker garanti edilebilirse. Bu garanti kırılgan: `docker compose up --scale worker=2` (R37c), ikinci bir compose projesi ya da eskisi kapanmadan başlayan yeni konteyner sınırı sessizce ikiye katlar. Yerel sayaç da yeniden başlatmada sıfırlanır.
DECISIONS.md:133:- **İlgili:** R15, R37, Y10.
DECISIONS.md:182:  - Alternatif: kimliği Go'da üretmek. Alıcıların uygulama belleğine yüklenmesini gerektirir (R37a).
backend/internal/dispatch/pacing_test.go:137:// R15a, R15b, R37c, Y10, D2: with two workers the batches alternate in the
docs/requirements.md:92:| R37 | NF | Ölçeklenebilirlik | (a) Kitle sayımı ve kuyruğa alma DB içinde toplu yapılır (alıcılar uygulama belleğine tek tek yüklenmez); çoklu worker davranışı DECISIONS.md'de açıklanır; (b) `SEED_USERS=100000` ile sayım ≤ 2 sn, kuyruğa alma ≤ 30 sn; ölçülüp README'ye yazılır; (c) 2 worker replikasıyla R15 ve R16 testleri geçer | B §Mimari ("ölçeklenebilirlik"); C §İş bağlamı ("milyonlarca kişiye") | ◆ | MVP (a); Bonus (b, c) | açık |
docs/requirements.md:135:- **◆ Tamamen B'den gelenler:** R12 (AI içerik doğruluğu), R26 (LLM API hatalarına dayanıklılık), R30 (AI çıktısının güvenli işlenmesi), R31 (kanonik değerler), R33 (eşzamanlılık ve tekrar eden istekler), R35 (çökme/yeniden başlatma), R36 (güvenlik; C yalnızca key'in `.env`'de tutulmasını söylüyor), R37 (ölçeklenebilirlik), R41 (dil kuralları), R45 (olumsuz senaryo testleri), R48 (AI araç yönergeleri), R49 (dokümandaki komutların çalışması); bonus adayları R56–R58, R60.
docs/requirements.md:164:| Y10 | 100 msg/sn nasıl ölçülür, kapsamı ne | Kayan 1 sn pencere; retry'lar dahil tüm sağlayıcı çağrıları; tüm kampanyalar ve worker örnekleri için ortak (kanal = sağlayıcı hesabı); kampanyalar arası sıra FIFO | Takvim saniyesi kovaları; kampanya başına ya da worker başına limit | R15, R37 | Kabul (öneri) |
docs/requirements.md:188:| Mimari ve kararlar | %20 | R34, R37a, R40, R47, R61 | Gereksiz bileşen yok; her kararın gerekçesi DECISIONS.md'de |
docs/requirements.md:200:  6. Diğerleri: R57, R58, R60, R37b–c, R32d, R36g, R8e.
docs/requirements.md:465:  - Gereksinimler: R14c, R15a–c, R16c (çökme), R17f (worker düzeyinde bağlantı hatası), R17g (head-of-line testi), R20d (yığın testi), R22 (`/metrics`), R26f, R28d, R32a (gecikme ve token testi), R35, R37, R38b (log alanları testi), R40c, R45.
docs/requirements.md:522:| Mimari: uyum, sorumluluk ayrımı, güvenlik, ölçeklenebilirlik, sürdürülebilirlik, sadelik, alternatifler | R36, R37, R40, R47 |
scripts/chaos.sh:3:# sent twice (R35, R15, R37c; D26). Every step builds its campaigns by hand
scripts/chaos.sh:149:	echo "== rate: faults off, two workers, two campaigns at once (R15a-c, R37c)"
scripts/scale-check.sh:2:# R37b: with SEED_USERS=100000 the audience count takes <= 2 s and queuing
```

### Araç çağrısı: Grep

```
{
 "pattern": "func (Enqueue|Freeze)|INSERT INTO messages|INSERT INTO send_audiences",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/api/schedule_test.go:424:		`INSERT INTO send_audiences (campaign_id, channel, user_ids, addresses) VALUES ($1, 'sms', '{}', '{}')`, broken); err != nil {
backend/internal/api/schedule_test.go:472:		if _, err := d.Admin.Exec(ctx, `INSERT INTO send_audiences (campaign_id, channel, user_ids, addresses) VALUES ($1, 'sms', '{}', '{}')`, id); err != nil {
backend/internal/dispatch/enqueue.go:24:func Freeze(ctx context.Context, tx pgx.Tx, campaignID string, ch segment.Channel, r segment.Rule, asOf time.Time) (int, error) {
backend/internal/dispatch/enqueue.go:29:	err := tx.QueryRow(ctx, `INSERT INTO send_audiences (campaign_id, channel, user_ids, addresses)
backend/internal/dispatch/enqueue.go:55:func Enqueue(ctx context.Context, tx pgx.Tx, campaignID, contentVersionID, channel string, at time.Time) (int, error) {
backend/internal/dispatch/enqueue.go:56:	tag, err := tx.Exec(ctx, `INSERT INTO messages
```

### Araç çağrısı: Grep

```
{
 "pattern": "104|sent_1s|peak_1s",
 "path": "~/Desktop/case_study_claude",
 "output_mode": "content",
 "glob": "*.{md,sql,sh}"
}
```

#### Araç sonucu

```
CLAUDE.md:103:[Omitted long matching line]
DECISIONS.md:136:[Omitted long matching line]
DECISIONS.md:900:[Omitted long matching line]
docs/api.md:337:             "sent_per_s": 81.4, "requests_per_s": 89.8, "attempts": 104, "throttled": 3 },
docs/requirements.md:334:| `make secrets-scan` | git geçmişi 13 commit ve 104 dosya: sızıntı yok |
scripts/send-check.sh:69:# sent_1s: our requests in any 1 s window, by the moment they left the
scripts/send-check.sh:70:# worker; peak_1s: the same window as the provider logged their arrival.
scripts/send-check.sh:72:	channel status messages dashboard accepted dup_addr double_accept requests attempts own_429 injected_429 sent_1s peak_1s
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 100,
 "limit": 60
}
```

#### Araç sonucu

```
100	## D2 — Kanal başına global 100/sn (birden çok worker olsa bile)
101	
102	- **Bağlam:** Kanal başına sağlayıcı çağrıları (retry'lar dahil) herhangi bir kayan 1 sn'lik pencerede 100'ü aşmamalı; sınır tüm kampanyalar ve worker'lar için ortak olmalı. Hata enjeksiyonu kapalıyken ortalama ≥ 80/sn verim sağlanmalı (R15, Y10).
103	- **Seçenekler:**
104	  - (a) Postgres'te kanal başına patlamasız GCRA satırı;
105	  - (b) kanal başına lider (advisory lock) + yerel limitleyici;
106	  - (c) Redis'te GCRA;
107	  - (d) worker başına 100/N;
108	  - (e) `golang.org/x/time/rate` + "tek worker" kuralı.
109	- **Karar:** (a).
110	  - Ayırtma tek bir ifadedir: `UPDATE rate_limits SET tat = greatest(tat, app_now()) + n·I RETURNING …`. Her worker n slotluk bir parti ayırtır ve ilk slota kalan *göreli* süreyi bekler; host saatleri farklı olsa da sonuç değişmez.
111	  - **Dağıtım sırası:** Kiralamadan hemen sonra izin kontrolü ve render/saklama tek bir toplu yazımla yapılır. Slotlar ondan sonra ayırtılır. Slot ile HTTP çağrısı arasında DB işi yoktur; sonuç HTTP'den sonra yazılır.
112	  - Slotunu 5 ms'den fazla kaçıran gönderim yeni slot ayırtır. Retry'lar da slot alır.
113	  - Hız 90/sn'ye ayarlanır (I ≈ 11,1 ms).
114	    - Gönderimler slotlarından en fazla D kadar geç kalırsa herhangi bir 1 sn'lik pencerede en fazla ⌊90 × (1 + D)⌋ + 1 gönderim olur: D = 0 iken 91, D = 100 ms iken 100.
115	    - D, DB tur süresindeki dalgalanma ile 5 ms'lik geç kalma payının toplamıdır. Gönderim slotundan erken çıkamaz, çünkü bekleme yanıt geldikten sonra başlar.
116	    - 90/sn, R15c'nin ≥ 80/sn alt sınırını da korur.
117	  - Kanal başına 64 gönderici ve `MaxIdleConnsPerHost ≥ 64` kullanılır. Little yasasına göre 90/sn × 0,5 sn gecikme ≈ 45 eşzamanlı istek gerekir. Go'nun varsayılanı 2'dir; değiştirilmezse R15c tutmaz.
118	  - pgx havuzu kanal başına gönderici sayısından büyük tutulur; sonuç yazımları kiralamayı ve slot ayırtmayı bekletmez. Slot kaçırma sayısı bir metrikle izlenir.
119	- **Gerekçe:** Worker sayısından bağımsız olarak doğru; lider seçimi yok; durum yeniden başlatmada kaybolmaz.
120	  - (b) lider değişiminde bekleme ve "zombi lider" sorunları getirir.
121	  - (c) ek bir bileşen ister.
122	  - (d) worker sayısı değişince bozulur.
123	  - (e) sayacı süreç belleğinde tutar; iki replikada kanal toplamı 200/sn olur.
124	- **Bedel:** Her partide bir DB turu. Slot ayırtıp çöken bir worker yalnızca verimi biraz düşürür, sınırı aşmaz.
125	- **Review notu (2026-11-28):** Tek worker'da `x/time/rate` yeter miydi diye soruldu.
126	  - Yeterdi, ama yalnızca tek worker garanti edilebilirse. Bu garanti kırılgan: `docker compose up --scale worker=2` (R37c), ikinci bir compose projesi ya da eskisi kapanmadan başlayan yeni konteyner sınırı sessizce ikiye katlar. Yerel sayaç da yeniden başlatmada sıfırlanır.
127	  - Kullanılsaydı burst 1 olmak zorundaydı (`rate.NewLimiter(90, 1)`). Burst 100 ile sistem boşta kaldıktan sonra 100 mesajı birden gönderir; bir saniyelik pencerede yaklaşık 200 mesaj olur ve R15a bozulur.
128	  - Sonuç: "birden çok worker olsa bile" koşulu için veritabanı satırı tutuldu.
129	- **Revizyon (2026-11-29):** Ayırtılan slotun zamanı kiranın bitişinden sonraysa worker mesajı bırakır; slot boşa gider ama mesaj iki worker'da işlenmez (K3; senaryo S37).
130	- **Revizyon (2026-11-29, bağımsız inceleme):** Önceki metinde slotlar ayırtıldıktan sonra mesaj başına DB işi yapılıyor, havuz boyutu tanımsız kalıyordu. "En fazla 96" sınırı da sıfır gecikme dalgalanması varsayıyordu (B4). Dağıtım sırası değişti, hız 95/sn'den 90/sn'ye indi ve sınırın dayandığı varsayım açık yazıldı. Zaman `app_now()`'dan okunur (B2).
131	- **Revizyon (2026-11-30, Faz 4 M4):** Uygulamada kesinleşenler. Slot aralığı mikrosaniyeye yukarı yuvarlanır (90/sn'de 11.112 µs). Slot ayırma ifadesi kendi süresini (`clock_timestamp() - now()`) döndürür ve worker bunu beklemeden düşer: satır kilidinde bekleyen bir ifade bütün partiyi geç göndermez. Worker son slot 250 ms'ye yaklaşınca yeniden kiralar, kanal başına en fazla 128 mesaj tutar ve en fazla 64 HTTP isteği açar; gecikme kontrolü bu sınır alındıktan sonra, istekten hemen önce yapılır. İki havuz: kontrol 4 (kiralama, slot, finalizer), sonuç 16. Sağlayıcı istemcisi bağlantı sınırı koymaz ve `net/http`'nin isteği kendiliğinden yeniden göndermesini kapatır (`GetBody` boş): sağlayıcıya her varış, worker'ın kaydettiği bir denemedir.
132	- **Revizyon (2026-11-30, M4 kod incelemesi):** Parti boyu, bir kiraya sığan slot sayısıyla sınırlanır (en az 1, en fazla 64): 30 sn'lik kirada 1/sn'de 23, 2/sn'de 47. Yoksa düşük hızda ayrılan slotların bir kısmı geri verilir ve gerçek hız sınırın çok altında kalırdı (R15d). Kira sonu kontrolü (S37) geç kalıp yeni slot alan istek için de yapılır. Kiralama ifadesi kapanışta da sonuna kadar koşar; kapanış sırasında alınan mesajlar hemen bırakılır. İptal edilen bir ifade yine de commit olmuş olabilirdi; o zaman mesajlar kira dolana kadar bekler ve çökme sayacı artardı (D1).
133	- **İlgili:** R15, R37, Y10.
134	- **Revizyon (2026-12-01, Faz 4 kapanış incelemesinin bulgusu):** Bir slot, istek ve ardından gelebilecek durum sorgusu (son belirsiz denemede, D4) kiranın içinde bitecekse kullanılır: iki zaman aşımı ve yazım için 1 sn. Önceden tek zaman aşımı sayılıyordu; durum sorgusu kiradan taşabilirdi. Parti boyu da buna göre: 30 sn'lik kirada 3/sn'de 56, 2/sn'de 37, 1/sn'de 18 (`TestBatchFitsTheLease`, `TestASlotLeavesRoomForTheStatusQuery`).
135	- **Revizyon (2026-12-01, Faz 5, M4 CI koşuları ve kullanıcı kararı): slotlar veritabanı saatinde, her worker'da aynı anda.**
136	  - **Bulgu:** M4'ün CI koşusunda (ce6d5c1) demo gönderiminde sağlayıcı bir saniyede 104 SMS isteği kaydetti ve kendi sınırlayıcısı 5'ini 429'la geri çevirdi. send-check'e bizim tarafın tepe değeri eklendikten sonraki koşuda (a1bf432) örnek brief'in SMS'inde bizim taraf bir saniyede 106 istek gönderdi, sağlayıcıya 106 vardı ve 6'sı 429 aldı; tüm seed'in SMS'i 100/100'de, chaos adımları 91–94'te kaldı. İki taraf her satırda eşitti: fazlalık gönderdiğimiz anda oluşuyordu, varışta değil. Kayıp ve çift 0.
137	  - **Neden:** Bir partinin zamanları, slot ayırtma ifadesinin yanıtının geldiği andan sayılıyordu. Yanıt geç gelirse (meşgul makinede commit ya da ağ) parti slotlarından geç çıkar; hemen yanıtlanan sonraki parti onun üstüne biner. Bu, yukarıdaki sınırın kendisidir: ⌊90 × (1 + D)⌋ + 1, D ≈ 170 ms iken 106. CI'da DB tur süresinin dalgalanması varsayılan 100 ms'yi aştı. Yerelde 16 meşgul döngüyle CPU aç bırakıldığında tepe 91'den 94'e çıktı, sınıra yaklaşmadı.
138	  - **İlk düzeltme (a9108fb):** Her worker kendi gönderimlerini kanal başına yerel bir GCRA ile aralar. Bu bir worker'ın kendi partilerinin örtüşmesini önler, ama iki worker'da partiler paylaşılan satırda sırayla dizilir (A1, B1, A2, B2): A2'nin yavaş yanıtı B2'nin başına biner ve iki yerel kontrol de bunu görmez.
139	  - **Karar (kullanıcı):** Ortak zaman referansı. Saniyede 100 sınırı case'in kesin kuralıdır ve bütün worker'lar için ortaktır; yalnızca tek worker'da sağlamak yetmez.
140	    - Slot zamanları veritabanı saatindedir (`clock.app_now`). Ayırtma ifadesi, saati okuduğu anı da döndürür; worker isteğin çıktığı ve yanıtın geldiği anları kendi saatinde ölçer. Her ayırtma bir örnektir: ifade saati bu iki anın arasında bir yerde okudu, orta nokta en fazla tur süresinin yarısı kadar yanılır.
141	    - Worker slotları kendi saatine, son 30 sn'deki en kısa tur süreli örnekle çevirir. Yavaş yanıt eşlemeyi oynatmaz; parti slotlarının anında çıkar. Yanıt geldiğinde geçmiş olan slot, geç kalan gönderim gibi yeni slot alır. Bu yüzden bir worker ne kendi önceki partisine ne başka bir worker'ın partisine biner.
142	    - Saat sıçraması (testlerin DB saatini ileri alması, makinenin uyuması): yeni örnek eşlemeden, iki örneğin tur süreleri ve 20 ms'lik payın izin verdiğinden fazla ayrışırsa eski örnekler atılır.
143	    - Boştaki kanalda ilk slot şimdiden 25 ms sonradır, olağan yanıt ilk slotu kaçırmasın. Faz 4 M4 revizyonundaki "ifade kendi süresini döndürür" yöntemi bununla değişti.
144	    - Yerel GCRA ikinci güvence olarak kalır: eşleme bir an yanlışsa (ilk örnek yavaş bir yanıttan geldiyse) worker'ın kendi gönderimleri yine aralıklı çıkar. Teorik sonraki gönderim anı her kabulde bir aralık ilerler; 5 ms'lik pay birikmez. Erken kalan gönderim, geç kalan partinin kuyruğu da olabilir, sonraki partinin başı da; yeni slot alır.
145	    - Yeni slot alan gönderimler `scc_send_slot_misses_total`'a sayılır.
146	  - **Ölçüm (20/sn, sınır 21; tek worker'da ilk, iki worker'da üçüncü partinin ayırtma yanıtı 400 ms bekletilir):**
147	
148	    | Kod | Tek worker | İki worker |
149	    |---|---|---|
150	    | Eski eşleme, yerel GCRA yok | 26–28 | 28–29 |
151	    | Yalnızca yerel GCRA (a9108fb) | 21 | 28 |
152	    | Ortak zaman referansı | 21 | 21 |
153	
154	    Gönderilen ve varan tepe her koşuda eşitti. `TestASlowReservationReplyDoesNotStackBatches`, `TestASlowReservationReplyKeepsTwoWorkersApart` (ikisi de bekletilen partiden hemen sonra slot alınmış olduğunu, yani örtüşmenin kurulduğunu doğrular), `TestClockMappingIgnoresSlowReplies`, `TestClockMappingFollowsAJump`, `TestClockMappingForgetsOldSamples`. Önceki 50/sn'lik test 51'lik sınırda gönderim anlarındaki oynamaya yalnızca 15–20 ms pay bırakıyordu; 20/sn'de pay yaklaşık 45 ms.
155	  - **Alternatifler (seçilmedi):** Sonraki partiyi öncekinin bitişine kaydırmak (tek worker'da yeter, ama worker'ı paylaşılan takvimin gerisinde bırakır; iki worker'da onun geç gönderimleri her parti sınırında öbür worker'ın slotlarına biner). Yalnızca yerel GCRA (tek worker'ı kapsar). Hızı düşürmek (kullanıcı istemedi).
156	  - **Bedel:** Yanıtı geç gelen partinin geçmişte kalan slotları boşa gider ve tek tek yeniden ayırtılır (tek worker testinde 8 slot); verim o an düşer. Eşlemenin hatası en kısa tur süresinin yarısı kadardır; iki worker arasında kalabilecek örtüşme bu hatalar kadardır (yerelde birkaç ms).
157	- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).
158	
159	## D3 — Çift gönderimin önlenmesi
```

### Araç çağrısı: Grep

```
{
 "pattern": "func (TestASlowReservationReplyDoesNotStackBatches|TestASlowReservationReplyKeepsTwoWorkersApart|TestClockMapping\\w*|TestSlotsAreSpaced|TestBatchFitsTheLease|TestArrivalTimeIgnoresTheWaitForTheDatabase|TestAttemptStartIsTheMomentTheRequestLeft)\\(",
 "path": "~/Desktop/case_study_claude/backend",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/dispatch/classify_test.go:157:func TestBatchFitsTheLease(t *testing.T) {
backend/internal/dispatch/clock_test.go:10:func TestClockMappingIgnoresSlowReplies(t *testing.T) {
backend/internal/dispatch/clock_test.go:27:func TestClockMappingFollowsAJump(t *testing.T) {
backend/internal/dispatch/clock_test.go:43:func TestClockMappingForgetsOldSamples(t *testing.T) {
backend/internal/dispatch/pacing_test.go:127:func TestASlowReservationReplyDoesNotStackBatches(t *testing.T) {
backend/internal/dispatch/pacing_test.go:141:func TestASlowReservationReplyKeepsTwoWorkersApart(t *testing.T) {
backend/internal/dispatch/queue_test.go:158:func TestSlotsAreSpaced(t *testing.T) {
backend/internal/mockprovider/provider_test.go:403:func TestArrivalTimeIgnoresTheWaitForTheDatabase(t *testing.T) {
backend/internal/worker/metrics_test.go:128:func TestAttemptStartIsTheMomentTheRequestLeft(t *testing.T) {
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
6		"sync"
7		"sync/atomic"
8		"testing"
9		"time"
10	
11		"scc/internal/dispatch"
12		"scc/internal/testdb"
13		"scc/internal/testkit"
14	)
15	
16	// slowReply holds the reply of the nth batch reservation (n > 1 slots) of
17	// the SMS channel for hold: the statement has run and its slots are
18	// taken, but the worker hears of them late, as after a slow commit or a
19	// busy network. It keeps every SMS reservation to show afterwards that the
20	// held batch was soon followed in the shared row by another reservation,
21	// which is when a late batch lands on the next sends (the precondition of
22	// the tests).
23	type slowReply struct {
24		nth   int32
25		hold  time.Duration
26		calls atomic.Int32
27		mu    sync.Mutex
28		got   []dispatch.Slots
29		held  dispatch.Slots
30	}
31	
32	func (s *slowReply) reserve(ctx context.Context, db dispatch.DB, ch string, n int, interval, lead time.Duration) (dispatch.Slots, error) {
33		slots, err := dispatch.Reserve(ctx, db, ch, n, interval, lead)
34		if err != nil || ch != "sms" {
35			return slots, err
36		}
37		s.mu.Lock()
38		s.got = append(s.got, slots) // single re-slots too: they can be what follows
39		s.mu.Unlock()
40		if n > 1 && s.calls.Add(1) == s.nth {
41			s.mu.Lock()
42			s.held = slots
43			s.mu.Unlock()
44			time.Sleep(s.hold)
45		}
46		return slots, nil
47	}
48	
49	// overlapped reports whether a reservation after the held batch took slots
50	// within hold of that batch's end: had the held batch gone out hold late
51	// (as with the old mapping, deadlines counted from the reply), it would
52	// have met those sends.
53	func (s *slowReply) overlapped() bool {
54		s.mu.Lock()
55		defer s.mu.Unlock()
56		end := s.held.Start.Add(time.Duration(s.held.N) * s.held.Interval)
57		for _, g := range s.got {
58			if !g.Start.Before(end) && g.Start.Before(end.Add(s.hold)) {
59				return true
60			}
61		}
62		return false
63	}
64	
65	// The audience of the pacing tests: about 80 SMS (Diyarbakır).
66	const pacingRule = `{"conditions":[{"field":"city","op":"in","values":["diyarbakir"]}]}`
67	
68	// pacing sends to pacingRule at 20/s in batches of 8 with the given
69	// reservation reply held, and returns the send-check line of the SMS
70	// channel and the slot misses of all workers. At 20/s the slots are 50 ms
71	// apart: the bound of 21 in any 1 s window leaves about 45 ms for the
72	// moments a request leaves and arrives to move.
73	func pacing(t *testing.T, workers int, slow *slowReply) (testkit.ChannelCheck, float64) {
74		t.Helper()
75		d := testdb.Seeded(t)
76		s := testkit.StartFullStack(t, d, testkit.FullOptions{Workers: workers, Dispatch: func(c *dispatch.Config) {
77			c.Rate, c.Batch, c.Reserve = 20, 8, slow.reserve
78		}})
79		id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, pacingRule)
80	
81		deadline := time.Now().Add(60 * time.Second)
82		for {
83			var status string
84			if err := d.Admin.QueryRow(context.Background(), `SELECT status FROM campaigns WHERE id = $1`, id).Scan(&status); err != nil {
85				t.Fatal(err)
86			}
87			if strings.HasPrefix(status, "completed") {
88				break
89			}
90			if time.Now().After(deadline) {
91				t.Fatalf("campaign still %s after 60 s", status)
92			}
93			time.Sleep(50 * time.Millisecond)
94		}
95		// Slots right after the held batch were taken: going out late, it would
96		// have met their sends.
97		if !slow.overlapped() {
98			t.Fatalf("no reservation followed the held batch within %v (%d batch reservations); the test tests nothing", slow.hold, slow.calls.Load())
99		}
100		misses := 0.0
101		for i := 0; i < workers; i++ {
102			misses += testkit.Scrape(t, s.Worker(i).Metrics).Sum("scc_send_slot_misses_total", "channel", "sms")
103		}
104		for _, c := range testkit.SendCheck(t, d.Admin, id) {
105			if c.Channel == "sms" {
106				return c, misses
107			}
108		}
109		t.Fatal("no SMS line in the send-check")
110		return testkit.ChannelCheck{}, 0
111	}
112	
113	func checkPacing(t *testing.T, name string, c testkit.ChannelCheck, misses float64) {
114		t.Helper()
115		t.Logf("%s at 20/s: peak sent %d, arrived %d; slot misses %.0f; sent %d of %d", name, c.SentPeak, c.Peak, misses, c.Sent, c.Total)
116		if c.SentPeak > 21 || c.Peak > 21 || c.RateLimited != 0 || c.Sent != c.Total {
117			t.Errorf("%s: peak sent %d, arrived %d (limit 21); own 429s %d; sent %d of %d", name, c.SentPeak, c.Peak, c.RateLimited, c.Sent, c.Total)
118		}
119	}
120	
121	// R15a, D2: a batch's slots are times on the database clock. When the
122	// reply of a reservation comes back late (a commit or the network on a busy
123	// machine), its batch must still go out at those times, not later, or the
124	// next batch, answered at once, lands on top of it. On CI 106 SMS requests
125	// left in one second this way. The first batch reservation's reply is held
126	// 400 ms.
127	func TestASlowReservationReplyDoesNotStackBatches(t *testing.T) {
128		c, misses := pacing(t, 1, &slowReply{nth: 1, hold: 400 * time.Millisecond})
129		checkPacing(t, "one worker", c, misses)
130		// The held batch's first slots were already past when its reply
131		// arrived: they took new slots instead of going out late.
132		if misses == 0 {
133			t.Error("one worker: no slot was missed; the held batch went out late instead")
134		}
135	}
136	
137	// R15a, R15b, R37c, Y10, D2: with two workers the batches alternate in the
138	// shared row (A1, B1, A2, B2), so a late A2 would meet B2's first sends;
139	// neither worker's own pacing would see it. The third batch reservation's
140	// reply is held 400 ms.
141	func TestASlowReservationReplyKeepsTwoWorkersApart(t *testing.T) {
142		c, misses := pacing(t, 2, &slowReply{nth: 3, hold: 400 * time.Millisecond})
143		checkPacing(t, "two workers", c, misses)
144	}
145	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/scenarios_test.go",
 "offset": 95,
 "limit": 70
}
```

#### Araç sonucu

```
95				return m
96			}
97		}
98		t.Fatalf("no event from %s: %v", url, sc.Err())
99		return nil
100	}
101	
102	// S10, S32, S35, R14c, R20d: the api restarts in the middle of a send; the
103	// send goes on (the worker does it), a reconnected live stream answers at
104	// once with the current numbers, and the finished campaign cannot be sent
105	// again.
106	func TestAPIRestartDuringASend(t *testing.T) {
107		d := testdb.Seeded(t)
108		fs := testkit.StartFullStack(t, d, testkit.FullOptions{Dispatch: func(c *dispatch.Config) { c.Rate = 60 }})
109		s := server{t: t, base: fs.URL}
110		id := s.ready(sampleBrief, readySMS)
111		if r := s.approve(id, `"3"`, `{}`); r.status != 200 {
112			t.Fatalf("approve: %d %s", r.status, r.raw)
113		}
114		if r := s.send(id, `"3"`); r.status != 202 {
115			t.Fatalf("send: %d %s", r.status, r.raw)
116		}
117		before := firstEvent(t, s.base+"/api/campaigns/"+id+"/events")
118		if before["status"] != "sending" {
119			t.Fatalf("first snapshot: %v", before["status"])
120		}
121		s.base = fs.RestartAPI(t)
122		after := firstEvent(t, s.base+"/api/campaigns/"+id+"/events")
123		if after["status"] != "sending" && !strings.HasPrefix(after["status"].(string), "completed") {
124			t.Fatalf("after the restart: %v", after["status"])
125		}
126		deadline := time.Now().Add(60 * time.Second)
127		for scalar(t, d, `SELECT count(*) FROM campaigns WHERE id = $1 AND status LIKE 'completed%'`, id) == 0 {
128			if time.Now().After(deadline) {
129				t.Fatal("the send did not finish after the api restart")
130			}
131			time.Sleep(50 * time.Millisecond)
132		}
133		done := firstEvent(t, s.base+"/api/campaigns/"+id+"/events")
134		if !strings.HasPrefix(done["status"].(string), "completed") {
135			t.Fatalf("final snapshot: %v", done["status"])
136		}
137		r := s.send(id, `"3"`)
138		if r.status != 409 {
139			t.Fatalf("resend of a finished campaign: %d %s", r.status, r.raw)
140		}
141		if n := scalar(t, d, `SELECT count(*) FROM send_audiences WHERE campaign_id = $1`, id); n != 2 {
142			t.Fatalf("%d frozen audiences after the resend, want the 2 of the first send", n)
143		}
144	}
145	
```

### Araç çağrısı: Glob

```
{
 "pattern": "web/{e2e,src}/**/*.spec.ts",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
web/src/__tests__/index-html.spec.ts
web/src/__tests__/client.spec.ts
web/src/__tests__/rule-list.spec.ts
web/src/__tests__/char-counter.spec.ts
web/src/__tests__/text-vectors.spec.ts
web/src/__tests__/llm-calls.spec.ts
web/src/__tests__/errors.spec.ts
web/src/__tests__/segment-generate.spec.ts
web/src/__tests__/schedule.spec.ts
web/src/__tests__/campaign-list.spec.ts
web/src/__tests__/app.spec.ts
web/src/__tests__/font.spec.ts
web/src/__tests__/ui-gaps.spec.ts
web/src/__tests__/redesign.spec.ts
web/src/__tests__/content-stream.spec.ts
web/src/__tests__/languages.spec.ts
web/src/__tests__/audit.spec.ts
web/src/__tests__/send-flow.spec.ts
```

### Araç çağrısı: Glob

```
{
 "pattern": "web/e2e/**/*.ts",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
web/e2e/playwright.config.ts
web/e2e/sample-brief.e2e.ts
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/e2e/sample-brief.e2e.ts"
}
```

#### Araç sonucu

```
1	import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
2	
3	import { expect, test, type Page } from '@playwright/test'
4	
5	// R57, R44, R20d: the sample brief from the new campaign page to a completed
6	// send, the way a person does it: the audience (192 SMS, 215 e-mail), the
7	// content streaming in, approval, the send with an api restart on the way,
8	// and the dashboard at "Tamamlandı". The mock LLM answers (no API key in
9	// tests). Every wait has a generous limit; the measured times are printed.
10	
11	const sample =
12	  "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."
13	const out = process.env.E2E_OUT ?? 'test-results'
14	const shots = process.env.SCREENSHOTS === '1' ? (process.env.SHOTS_DIR ?? 'shots') : ''
15	
16	async function shot(page: Page, name: string): Promise<void> {
17	  if (!shots) return
18	  // From the top: the side column is sticky and would follow the scroll.
19	  await page.evaluate(() => window.scrollTo(0, 0))
20	  await page.screenshot({ path: `${shots}/${name}.png`, fullPage: true })
21	}
22	
23	// The dashboard's total row: messages, waiting, in flight, to retry, sent,
24	// failed, skipped.
25	async function totals(page: Page) {
26	  const cells = await page.locator('[data-test="row-total"] td').allTextContents()
27	  const [total, pending, inFlight, retry, sent, failed, skipped] = cells.slice(1, 8).map((c) => Number(c.replace(/\D/g, '')))
28	  return { total, pending, inFlight, retry, sent, failed, skipped }
29	}
30	
31	test('the sample brief goes from the new campaign page to a completed send', async ({ page }) => {
32	  // 1. A new campaign with the sample brief, both channels.
33	  await page.goto('/kampanyalar/yeni')
34	  await page.locator('#brief').fill(sample)
35	  await shot(page, '01-yeni-kampanya')
36	  await page.locator('[data-test="create"]').click()
37	  await expect(page).toHaveURL(/\/kampanyalar\/[0-9a-f-]{36}$/)
38	  const id = page.url().split('/').pop() ?? ''
39	  mkdirSync(out, { recursive: true })
40	  writeFileSync(`${out}/campaign-id`, id)
41	
42	  // 2. The audience: the agreed rule's reach (Y2).
43	  await page.locator('[data-test="generate-segment"]').click()
44	  await expect(page.locator('[data-test="reach-sms"]')).toContainText('192 kişiye gidecek')
45	  await expect(page.locator('[data-test="reach-email"]')).toContainText('215 kişiye gidecek')
46	  await shot(page, '02-kitle')
47	
48	  // 3. The content streams in pieces (R7b: at least 5 updates); then the
49	  //    validated result replaces the draft. The page counts the different
50	  //    SMS drafts it shows itself (a MutationObserver), so the count does
51	  //    not depend on how fast the test can look.
52	  await page.evaluate(() => {
53	    const seen = new Set<string>()
54	    ;(window as unknown as { __drafts: Set<string> }).__drafts = seen
55	    new MutationObserver(() => {
56	      const text = document.querySelector('[data-test="draft-sms_text"]')?.textContent ?? ''
57	      if (text !== '') seen.add(text)
58	    }).observe(document.body, { subtree: true, childList: true, characterData: true })
59	  })
60	  const started = Date.now()
61	  await page.locator('[data-test="generate-content"]').click()
62	  await expect(page.locator('[data-test="content-editor"]')).toBeVisible({ timeout: 90_000 })
63	  const drafts = await page.evaluate(() => (window as unknown as { __drafts: Set<string> }).__drafts.size)
64	  console.log(`content: ${drafts} different drafts while streaming, done in ${((Date.now() - started) / 1000).toFixed(1)} s`)
65	  expect(drafts).toBeGreaterThanOrEqual(5)
66	  await shot(page, '03-icerik')
67	
68	  // 4. Approval: the sample brief raises no warning.
69	  await page.locator('[data-test="approve"]').click()
70	  await expect(page.locator('[data-test="open-send"]')).toBeEnabled()
71	  await shot(page, '04-onay')
72	
73	  // 5. The send, with the api restarted while it runs (R20d): the dashboard
74	  //    loses its live stream, reconnects by itself once the api is back, and
75	  //    its numbers add up. scripts/e2e.sh restarts the api when this test
76	  //    asks (a marker file in the shared results directory) and answers with
77	  //    the campaign's status at the moment the api stopped, once the api is
78	  //    healthy again. (The browser's offline mode does not cut a stream that
79	  //    is already open.)
80	  await page.locator('[data-test="open-send"]').click()
81	  await page.locator('[data-test="confirm-send"]').click()
82	  const connection = page.locator('[data-test="connection"]')
83	  await expect(connection).toHaveText('Canlı')
84	  await expect(page.locator('[data-test="finished"]')).toHaveCount(0)
85	  writeFileSync(`${out}/restart-api`, '')
86	  await expect(connection).not.toHaveText('Canlı', { timeout: 60_000 })
87	  await expect
88	    .poll(() => existsSync(`${out}/api-restarted`) || existsSync(`${out}/api-restart-failed`), { timeout: 150_000, intervals: [100] })
89	    .toBe(true)
90	  expect(existsSync(`${out}/api-restart-failed`), 'the api did not come back (see the script output)').toBe(false)
91	  expect(readFileSync(`${out}/api-restarted`, 'utf8').replace(/\n$/, ''), 'the campaign was still sending when the api stopped').toBe('sending')
92	  const back = Date.now()
93	  await expect(connection).toHaveText('Canlı', { timeout: 30_000 })
94	  console.log(`dashboard live again ${((Date.now() - back) / 1000).toFixed(1)} s after the api was back (R20d: at most 5 s)`)
95	  const t = await totals(page)
96	  expect(t.pending + t.inFlight + t.retry + t.sent + t.failed + t.skipped).toBe(t.total)
97	
98	  // 6. The end: completed, every message sent.
99	  await expect(page.locator('[data-test="finished"]')).toHaveText('Tamamlandı', { timeout: 180_000 })
100	  const end = await totals(page)
101	  expect(end).toEqual({ total: 407, pending: 0, inFlight: 0, retry: 0, sent: 407, failed: 0, skipped: 0 })
102	  await shot(page, '05-gonderim')
103	
104	  // 7. The same pages on a phone-sized screen (README).
105	  if (shots) {
106	    await page.setViewportSize({ width: 390, height: 844 })
107	    await page.reload()
108	    await expect(page.locator('[data-test="finished"]')).toHaveText('Tamamlandı')
109	    await shot(page, '06-telefon-kampanya')
110	    await page.goto('/')
111	    await expect(page.locator(`a[href="/kampanyalar/${id}"]`)).toBeVisible()
112	    await shot(page, '07-telefon-liste')
113	  }
114	})
115	
```

### Araç çağrısı: Grep

```
{
 "pattern": "R20d|R1b|R3c|R4a|R4f|R8d|R39|R32d|R28d|R26f|R53|R54|R52",
 "path": "~/Desktop/case_study_claude/web/src/__tests__",
 "output_mode": "content"
}
```

#### Araç sonucu

```
web/src/__tests__/content-stream.spec.ts:177:  // D13, R39c: after a version conflict "Tekrar dene" reads the campaign
web/src/__tests__/content-stream.spec.ts:512:  // Y4, R8d: the SMS counter measures the worst case of the audience.
web/src/__tests__/errors.spec.ts:5:// R26f, Y24, R41: the person sees a Turkish sentence for every error code,
web/src/__tests__/languages.spec.ts:14:// D30, R54: content per user language. A campaign can also write in
web/src/__tests__/languages.spec.ts:219:describe('A/B test (R53)', () => {
web/src/__tests__/llm-calls.spec.ts:32:describe('AI log (R32d)', () => {
web/src/__tests__/segment-generate.spec.ts:72:  // R39b: a side-effecting button is disabled while its request runs.
web/src/__tests__/segment-generate.spec.ts:123:  // R26f: every LLM failure class has its own Turkish text.
web/src/__tests__/segment-generate.spec.ts:219:describe('value correction retry (R39f)', () => {
web/src/__tests__/segment-generate.spec.ts:220:  // R39f, R39c: after a failed save of corrected values, "Tekrar dene" saves
web/src/__tests__/segment-generate.spec.ts:286:  // R39b: a second click while the save runs does nothing.
web/src/__tests__/send-flow.spec.ts:181:  // R39b, D13: after a lost answer the retry sends the same key, so the
web/src/__tests__/send-flow.spec.ts:245:  // R39b, D13: a send whose answer was lost is retried with the same key,
web/src/__tests__/send-flow.spec.ts:367:  // D30, R53: with more than one text set the dashboard counts each; the
web/src/__tests__/send-flow.spec.ts:452:  // R20d, D7: after an error the connection comes back with a backoff of at
web/src/__tests__/ui-gaps.spec.ts:74:describe('new campaign (R1b, R39b, R39c)', () => {
web/src/__tests__/ui-gaps.spec.ts:136:describe('server facts (R39a)', () => {
web/src/__tests__/ui-gaps.spec.ts:191:describe('audience and channels (R4a, R4f)', () => {
web/src/__tests__/ui-gaps.spec.ts:311:describe('content editor (R8d)', () => {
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
10	import { trimSpace } from '../text/count'
11	import CampaignView from '../views/CampaignView.vue'
12	import NewCampaignView from '../views/NewCampaignView.vue'
13	import { meta } from './helpers'
14	
15	afterEach(() => vi.unstubAllGlobals())
16	
17	interface Sent {
18	  method: string
19	  url: string
20	  headers: Record<string, string>
21	  body: unknown
22	}
23	type Reply = { status: number; body: unknown }
24	type Answer = Reply | 'network' | 'pending' | Promise<Reply> | (() => Response)
25	
26	/** A fetch stub answering by "METHOD path" from queues; the last answer of a
27	 * queue repeats. */
28	function stub(routes: Record<string, Answer[]>): Sent[] {
29	  const sent: Sent[] = []
30	  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
31	    const method = init.method ?? 'GET'
32	    sent.push({ method, url, headers: (init.headers ?? {}) as Record<string, string>, body: init.body ? JSON.parse(String(init.body)) : null })
33	    const q = routes[`${method} ${url.split('?')[0]}`]
34	    const answer: Answer = (q && (q.length > 1 ? q.shift() : q[0])) ?? { status: 404, body: { error: { code: 'NOT_FOUND', message: 'x' } } }
35	    if (answer === 'network') throw new TypeError('Failed to fetch')
36	    if (answer === 'pending') return new Promise<Response>(() => {})
37	    if (typeof answer === 'function') return answer()
38	    const reply = await answer
39	    return new Response(JSON.stringify(reply.body), { status: reply.status, headers: { ETag: '"1"' } })
40	  })
41	  return sent
42	}
43	const ok = (body: unknown) => ({ status: 200, body })
44	
45	/** A streamed answer the test feeds event by event. */
46	function eventStream() {
47	  const enc = new TextEncoder()
48	  let ctrl!: ReadableStreamDefaultController<Uint8Array>
49	  const body = new ReadableStream<Uint8Array>({
50	    start(c) {
51	      ctrl = c
52	    },
53	  })
54	  return {
55	    response: () => new Response(body, { status: 200, headers: { 'Content-Type': 'text/event-stream' } }),
56	    send(event: string, data: unknown) {
57	      ctrl.enqueue(enc.encode(`event: ${event}\ndata: ${JSON.stringify(data)}\n\n`))
58	    },
59	    close() {
60	      ctrl.close()
61	    },
62	  }
63	}
64	const failure = (status: number, code: string, params: Record<string, unknown> = {}) => ({ status, body: { error: { code, message: 'x', params } } })
65	
66	async function newCampaign() {
67	  const router = createAppRouter(createMemoryHistory())
68	  await router.push('/kampanyalar/yeni')
69	  const w = mount(NewCampaignView, { global: { plugins: [router, createPinia()] } })
70	  await flushPromises()
71	  return w
72	}
73	
74	describe('new campaign (R1b, R39b, R39c)', () => {
75	  it('counts the brief as the server does (trimmed) and says under the field what is wrong', async () => {
76	    stub({ 'GET /api/meta': [ok(meta)] })
77	    const w = await newCampaign()
78	    await w.find('textarea').setValue('   kısa   ')
79	    expect(w.find('[data-test="counter"]').text()).toBe('4 / 2000')
80	    expect(w.find('[data-test="brief-error"]').text()).toContain('en az 10')
81	    expect(w.find('[data-test="create"]').attributes('disabled')).toBeDefined()
82	  })
83	
84	  it('shows the server refusal of the brief under the field, not as a general error', async () => {
85	    stub({ 'GET /api/meta': [ok(meta)], 'POST /api/campaigns': [failure(422, 'BRIEF_TOO_LONG', { max: 2000, length: 2001 })] })
86	    const w = await newCampaign()
87	    await w.find('textarea').setValue('Bu brief sunucuda uzun sayılacak bir metin.')
88	    await w.find('form').trigger('submit')
89	    await flushPromises()
90	    expect(w.find('[data-test="brief-error"]').text()).toContain('en fazla 2000')
91	    expect(w.find('[data-test="error"]').exists()).toBe(false)
92	  })
93	
94	  it('creates once on a double click while the request is on its way', async () => {
95	    const sent = stub({ 'GET /api/meta': [ok(meta)], 'POST /api/campaigns': ['pending'] })
96	    const w = await newCampaign()
97	    await w.find('textarea').setValue('Sepette ürün bırakanlara %30 indirim hatırlatması gönder.')
98	    await w.find('form').trigger('submit')
99	    await w.find('form').trigger('submit')
100	    await flushPromises()
101	    expect(sent.filter((s) => s.method === 'POST')).toHaveLength(1)
102	    expect(w.find('[data-test="create"]').attributes('disabled')).toBeDefined()
103	  })
104	
105	  it('retries a network error with the same key', async () => {
106	    const sent = stub({ 'GET /api/meta': [ok(meta)], 'POST /api/campaigns': ['network', 'pending'] })
107	    const w = await newCampaign()
108	    await w.find('textarea').setValue('Sepette ürün bırakanlara %30 indirim hatırlatması gönder.')
109	    await w.find('form').trigger('submit')
110	    await flushPromises()
111	    expect(w.find('[data-test="error"]').text()).toContain('Sunucuya ulaşılamadı')
112	    await w.find('[data-test="retry"]').trigger('click')
113	    await flushPromises()
114	    const posts = sent.filter((s) => s.method === 'POST')
115	    expect(posts).toHaveLength(2)
116	    expect(posts[1]!.headers['Idempotency-Key']).toBe(posts[0]!.headers['Idempotency-Key'])
117	  })
118	
119	  // R33a: a changed brief is a new request; the old key would make the server
120	  // refuse it (IDEMPOTENCY_KEY_REUSED) or answer with the first one.
121	  it('sends a new key once the brief changes after a failure', async () => {
122	    const sent = stub({ 'GET /api/meta': [ok(meta)], 'POST /api/campaigns': ['network', 'pending'] })
123	    const w = await newCampaign()
124	    await w.find('textarea').setValue('Sepette ürün bırakanlara %30 indirim hatırlatması gönder.')
125	    await w.find('form').trigger('submit')
126	    await flushPromises()
127	    await w.find('textarea').setValue('Sepette ürün bırakanlara %25 indirim hatırlatması gönder.')
128	    await w.find('form').trigger('submit')
129	    await flushPromises()
130	    const posts = sent.filter((s) => s.method === 'POST')
131	    expect(posts).toHaveLength(2)
132	    expect(posts[1]!.headers['Idempotency-Key']).not.toBe(posts[0]!.headers['Idempotency-Key'])
133	  })
134	})
135	
136	describe('server facts (R39a)', () => {
137	  it('says when the server facts could not be loaded and loads them again', async () => {
138	    stub({ 'GET /api/meta': [failure(503, 'UNAVAILABLE'), ok(meta)], 'GET /api/campaigns': [ok({ items: [], next_cursor: '' })] })
139	    const router = createAppRouter(createMemoryHistory())
140	    await router.push('/')
141	    const w = mount(App, { global: { plugins: [router, createPinia()] } })
142	    await flushPromises()
143	    expect(w.find('[data-test="meta-error"]').text()).toContain('Sunucu şu an yanıt veremiyor')
144	    await w.find('[data-test="meta-error"] [data-test="retry"]').trigger('click')
145	    await flushPromises()
146	    expect(w.find('[data-test="meta-error"]').exists()).toBe(false)
147	  })
148	})
149	
150	const id = '11111111-2222-4333-8444-555555555555'
151	const segment = {
152	  id: 's1', seq: 1, source: 'llm', llm: { attempts: 1 },
153	  rule: {
154	    status: 'ok', reason: '', unmapped: [], channel_hint: 'none',
155	    conditions: [{ field: 'city', op: 'in', values: ['istanbul'] }],
156	  },
157	  counts: {
158	    as_of: '2026-11-30T09:00:00Z', total_users: 5000, matched: 300,
159	    sms: { reachable: 192, excluded: { no_consent: 70, invalid_contact: 30, duplicate_address: 8 } },
160	    email: { reachable: 215, excluded: { no_consent: 60, invalid_contact: 20, duplicate_address: 5 } },
161	  },
162	  warnings: [],
163	  created_at: '2026-11-30T09:00:00Z',
164	}
165	const env = {
166	  sms_footer: '',
167	  variables: ['first_name', 'last_name', 'city'],
168	  bounds: { sms: { first_name: 10, last_name: 9, city: 10 }, email: { first_name: 10, last_name: 9, city: 10 } },
169	}
170	const content = {
171	  id: 'c1', seq: 1, source: 'llm', llm: { attempts: 1 },
172	  content: { sms_text: 'Merhaba {{first_name}}', email_subject: 'Konu', email_body: 'Gövde' },
173	  warnings: [], lengths: { sms: 0, subject: 0, body: 0 }, digest: 'x'.repeat(64), created_at: '2026-11-30T09:00:00Z',
174	}
175	const detail = {
176	  id, brief: 'Sepette ürün bırakanlara %30 indirim hatırlatması gönder.', channels: ['sms', 'email'], cta_url: null,
177	  status: 'draft', version: 3, created_at: '2026-11-30T09:00:00Z', updated_at: '2026-11-30T09:00:00Z',
178	  send_started_at: null, completed_at: null, generation: { in_progress: false }, segment, content, content_env: env,
179	  readiness: { ready: true, blockers: [], warnings: [] }, approval: null,
180	}
181	
182	async function campaign(routes: Record<string, Answer[]>) {
183	  const sent = stub({ 'GET /api/meta': [ok(meta)], [`GET /api/campaigns/${id}`]: [ok(detail)], ...routes })
184	  const router = createAppRouter(createMemoryHistory())
185	  await router.push(`/kampanyalar/${id}`)
186	  const w = mount(CampaignView, { props: { id }, global: { plugins: [router, createPinia()] } })
187	  await flushPromises()
188	  return { w, sent }
189	}
190	
191	describe('audience and channels (R4a, R4f)', () => {
192	  it('shows each channel reach and why the others are excluded', async () => {
193	    const { w } = await campaign({})
194	    const sms = w.find('[data-test="reach-sms"]').text()
195	    expect(sms).toContain('192 kişiye gidecek')
196	    expect(sms).toContain('İzin yok: 70')
197	    expect(sms).toContain('İletişim bilgisi geçersiz: 30')
198	    expect(sms).toContain('Aynı adres başka bir kişide: 8')
199	    const email = w.find('[data-test="reach-email"]').text()
200	    expect(email).toContain('215 kişiye gidecek')
201	    expect(email).toContain('Aynı adres başka bir kişide: 5')
202	  })
203	
204	  it('turns a channel off with the version seen, and back on when the server refuses', async () => {
205	    const smsOnly = { ...detail, version: 4, channels: ['sms'] }
206	    const { w, sent } = await campaign({ [`PATCH /api/campaigns/${id}`]: [ok(smsOnly), failure(409, 'VERSION_CONFLICT')] })
207	    await w.find('[data-test="channel-email"]').setValue(false)
208	    await flushPromises()
209	    const patch = sent.find((s) => s.method === 'PATCH')
210	    expect(patch?.body).toEqual({ channels: ['sms'] })
211	    expect(patch?.headers['If-Match']).toBe('"3"')
212	    expect(w.find('[data-test="reach-email"]').exists()).toBe(false)
213	
214	    await w.find('[data-test="channel-email"]').setValue(true)
215	    await flushPromises()
216	    expect((w.find('[data-test="channel-email"]').element as HTMLInputElement).checked).toBe(false)
217	  })
218	})
219	
220	describe('rate limit wait (R36g)', () => {
221	  // The wait the API sends is counted down, and the message goes away when
222	  // it is over: "4 sn sonra" left on the screen would soon be untrue.
223	  it('counts the wait down and takes the message away when it is over', async () => {
224	    vi.useFakeTimers()
225	    try {
226	      const w = mount(ErrorBanner, { props: { error: new ApiError(429, 'RATE_LIMITED', 'x', { retry_after: 3 }) } })
227	      expect(w.text()).toContain('3 sn sonra')
228	      await vi.advanceTimersByTimeAsync(1000)
229	      expect(w.text()).toContain('2 sn sonra')
230	      await vi.advanceTimersByTimeAsync(2000)
231	      expect(w.find('[data-test="error"]').exists()).toBe(false)
232	
233	      // A new refusal shows again with its own wait.
234	      await w.setProps({ error: new ApiError(429, 'RATE_LIMITED', 'x', { retry_after: 5 }) })
235	      expect(w.text()).toContain('5 sn sonra')
236	    } finally {
237	      vi.useRealTimers()
238	    }
239	  })
240	
241	  it('leaves the other errors as they are', async () => {
242	    vi.useFakeTimers()
243	    try {
244	      const w = mount(ErrorBanner, { props: { error: new ApiError(503, 'UNAVAILABLE', 'x') } })
245	      await vi.advanceTimersByTimeAsync(60_000)
246	      expect(w.find('[data-test="error"]').text()).toContain('Sunucu şu an yanıt veremiyor')
247	    } finally {
248	      vi.useRealTimers()
249	    }
250	  })
251	
252	  // A retry during the wait would only be refused again.
253	  it('offers no retry while the wait runs', () => {
254	    const w = mount(ErrorBanner, { props: { error: new ApiError(429, 'RATE_LIMITED', 'x', { retry_after: 3 }), retry: true } })
255	    expect(w.find('[data-test="retry"]').exists()).toBe(false)
256	    w.unmount()
257	  })
258	
259	  // Without a wait in the answer the text has no number and no placeholder.
260	  it('says "biraz sonra" when the wait is unknown', () => {
261	    const w = mount(ErrorBanner, { props: { error: new ApiError(429, 'RATE_LIMITED', 'x') } })
262	    expect(w.text()).toContain('Biraz sonra tekrar deneyin')
263	    expect(w.text()).not.toMatch(/[{}]/)
264	  })
265	
266	  // A screen reader reads an alert again when its text changes; the ticking
267	  // seconds stay outside what it reads.
268	  it('keeps the text a screen reader reads still while the seconds tick', async () => {
269	    vi.useFakeTimers()
270	    try {
271	      const w = mount(ErrorBanner, { props: { error: new ApiError(429, 'RATE_LIMITED', 'x', { retry_after: 3 }) } })
272	      const spoken = () => {
273	        const el = w.find('[role="alert"]').element.cloneNode(true) as HTMLElement
274	        el.querySelectorAll('[aria-hidden="true"]').forEach((n) => n.remove())
275	        return trimSpace(el.textContent ?? '')
276	      }
277	      const before = spoken()
278	      expect(before).toContain('3 sn sonra')
279	      await vi.advanceTimersByTimeAsync(1000)
280	      expect(w.text()).toContain('2 sn sonra')
281	      expect(spoken()).toBe(before)
282	    } finally {
283	      vi.useRealTimers()
284	    }
285	  })
286	
287	  // The audience and the content panels drop the whole error box when the
288	  // wait is over, not only its text.
289	  it('takes the error box of both panels away when the wait is over', async () => {
290	    vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] })
291	    try {
292	      const { w } = await campaign({
293	        [`POST /api/campaigns/${id}/segment`]: [failure(429, 'RATE_LIMITED', { retry_after: 2 })],
294	        [`POST /api/campaigns/${id}/content`]: [failure(429, 'RATE_LIMITED', { retry_after: 2 })],
295	      })
296	      await w.find('[data-test="generate-segment"]').trigger('click')
297	      await flushPromises()
298	      await w.find('[data-test="generate-content"]').trigger('click')
299	      await flushPromises()
300	      expect(w.find('[data-test="segment-error"]').exists()).toBe(true)
301	      expect(w.find('[data-test="content-error"]').exists()).toBe(true)
302	      await vi.advanceTimersByTimeAsync(2000)
303	      expect(w.find('[data-test="segment-error"]').exists()).toBe(false)
304	      expect(w.find('[data-test="content-error"]').exists()).toBe(false)
305	    } finally {
306	      vi.useRealTimers()
307	    }
308	  })
309	})
310	
311	describe('content editor (R8d)', () => {
312	  it('shows the characters left, and refuses to save or approve past the limit', async () => {
313	    const { w } = await campaign({})
314	    const used = Number(w.find('[data-test="count-sms_text"]').text().split(' / ')[0])
315	    expect(w.find('[data-test="remaining-sms_text"]').text()).toBe(`${160 - used} karakter kaldı`)
316	    await w.find('[data-test="edit-sms_text"]').setValue('{{first_name}} ' + 'a'.repeat(150))
317	    expect(w.find('[data-test="remaining-sms_text"]').text()).toContain('aşıyor')
318	    expect(w.find('[data-test="save-content"]').attributes('disabled')).toBeDefined()
319	    expect(w.find('[data-test="approve"]').attributes('disabled')).toBeDefined()
320	    expect(w.find('[data-test="unsaved-content"]').exists()).toBe(true)
321	  })
322	
323	  // Saving ends the unsaved state: approval opens again.
324	  it('opens approval again once the edit is saved', async () => {
325	    const texts = { ...content.content, sms_text: 'Merhaba {{first_name}}, yeni' }
326	    const saved = { ...detail, version: 4, content: { ...content, id: 'c2', seq: 2, source: 'human', content: texts } }
327	    const { w } = await campaign({ [`PUT /api/campaigns/${id}/content`]: [ok(saved)] })
328	    await w.find('[data-test="edit-sms_text"]').setValue(texts.sms_text)
329	    expect(w.find('[data-test="approve"]').attributes('disabled')).toBeDefined()
330	    await w.find('[data-test="content-editor"]').trigger('submit')
331	    await flushPromises()
332	    expect(w.find('[data-test="unsaved-content"]').exists()).toBe(false)
333	    expect(w.find('[data-test="approve"]').attributes('disabled')).toBeUndefined()
334	  })
335	
336	  // R13: what goes out is the approved text; while the editor shows another,
337	  // unsaved one, the send waits and says why.
338	  it('holds the send of an approved campaign while the editor has unsaved changes', async () => {
339	    const approval = { approved_at: '2026-11-30T10:00:00Z', approved_by: 'demo-operator', accepted_warnings: [], note: '' }
340	    const { w } = await campaign({ [`GET /api/campaigns/${id}`]: [ok({ ...detail, status: 'approved', approval })] })
341	    expect(w.find('[data-test="open-send"]').attributes('disabled')).toBeUndefined()
342	    await w.find('[data-test="edit-sms_text"]').setValue('Merhaba {{first_name}}, değişti')
343	    expect(w.find('[data-test="open-send"]').attributes('disabled')).toBeDefined()
344	    expect(w.find('[data-test="unsaved-content"]').text()).toContain('onaylanan')
345	  })
346	})
347	
348	describe('another campaign opened meanwhile', () => {
349	  const other = '99999999-8888-4777-8666-555555555555'
350	  const otherDetail = { ...detail, id: other, brief: 'Ankara için ayrı bir kampanya.', version: 7 }
351	
352	  // A late answer for the campaign left behind never lands on the page of
353	  // the one opened since; that page is not busy with the other's work.
354	  it('keeps a late audience answer of the old campaign off the new page', async () => {
355	    let answer!: (r: Reply) => void
356	    const late = new Promise<Reply>((resolve) => {
357	      answer = resolve
358	    })
359	    const { w } = await campaign({
360	      [`POST /api/campaigns/${id}/segment`]: [late],
361	      [`GET /api/campaigns/${other}`]: [ok(otherDetail)],
362	    })
363	    await w.find('[data-test="generate-segment"]').trigger('click')
364	    await flushPromises()
365	    await w.setProps({ id: other })
366	    await flushPromises()
367	    expect(w.text()).toContain('Ankara için ayrı bir kampanya.')
368	    expect(w.find('[data-test="generate-segment"]').attributes('disabled')).toBeUndefined()
369	
370	    answer(ok({ ...detail, version: 4 }))
371	    await flushPromises()
372	    expect(w.text()).toContain('Ankara için ayrı bir kampanya.')
373	    expect(w.text()).toContain('sürüm 7')
374	  })
375	
376	  it('keeps the old campaign content stream off the new page', async () => {
377	    const s = eventStream()
378	    const { w } = await campaign({
379	      [`POST /api/campaigns/${id}/content`]: [s.response],
380	      [`GET /api/campaigns/${other}`]: [ok(otherDetail)],
381	    })
382	    await w.find('[data-test="generate-content"]').trigger('click')
383	    s.send('started', { campaign_id: id })
384	    s.send('attempt', { n: 1, kind: 'initial', wait_ms: 0 })
385	    s.send('field_delta', { n: 1, field: 'sms_text', text: 'Eski kampanyanın taslağı' })
386	    await flushPromises()
387	    expect(w.find('[data-test="draft-sms_text"]').text()).toBe('Eski kampanyanın taslağı')
388	
389	    await w.setProps({ id: other })
390	    await flushPromises()
391	    expect(w.find('[data-test="draft-sms_text"]').exists()).toBe(false)
392	
393	    s.send('result', { ...detail, version: 9 })
394	    s.close()
395	    await flushPromises()
396	    expect(w.text()).toContain('Ankara için ayrı bir kampanya.')
397	    expect(w.text()).toContain('sürüm 7')
398	    expect(w.find('[data-test="content-error"]').exists()).toBe(false)
399	  })
400	})
401	
```

### Araç çağrısı: Grep

```
{
 "pattern": "channel_hint|channel-hint",
 "path": "~/Desktop/case_study_claude/web/src",
 "output_mode": "content"
}
```

#### Araç sonucu

```
web/src/__tests__/audit.spec.ts:29:  rule: { schema_version: 'segment.v1', status: 'ok', reason: '', unmapped: [], channel_hint: 'none', conditions: [] },
web/src/__tests__/content-stream.spec.ts:27:    channel_hint: 'none',
web/src/__tests__/languages.spec.ts:28:  rule: { schema_version: 'segment.v1', status: 'ok', reason: '', unmapped: [], channel_hint: 'none', conditions: [] },
web/src/__tests__/redesign.spec.ts:46:  rule: { schema_version: 'segment.v1', status: 'ok', reason: '', unmapped: [], channel_hint: 'none', conditions: [{ field: 'city', op: 'in', values: ['istanbul'] }] },
web/src/__tests__/rule-list.spec.ts:19:  channel_hint: 'none',
web/src/__tests__/schedule.spec.ts:48:  rule: { status: 'ok', reason: '', unmapped: [], channel_hint: 'none', conditions: [{ field: 'city', op: 'in', values: ['istanbul'] }] },
web/src/__tests__/segment-generate.spec.ts:149:    channel_hint: 'sms',
web/src/__tests__/segment-generate.spec.ts:176:    expect(w.find('[data-test="channel-hint"]').text()).toContain('Brief SMS kanalını istiyor.')
web/src/__tests__/segment-generate.spec.ts:212:      channel_hint: 'sms',
web/src/__tests__/send-flow.spec.ts:42:    rule: { schema_version: 'segment.v1', status: 'ok', reason: '', conditions: [], unmapped: [], channel_hint: 'none' },
web/src/__tests__/ui-gaps.spec.ts:154:    status: 'ok', reason: '', unmapped: [], channel_hint: 'none',
web/src/api/types.ts:22:  channel_hint: 'sms' | 'email' | 'both' | 'none'
web/src/api/types.ts:74:  channel_hint: Rule['channel_hint']
web/src/components/SegmentPanel.vue:42:  const wanted = s ? hintChannels(s.rule.channel_hint) : null
web/src/components/SegmentPanel.vue:164:    await store.putSegment({ conditions, unmapped: s.rule.unmapped, channel_hint: s.rule.channel_hint })
web/src/components/SegmentPanel.vue:335:        data-test="channel-hint"
web/src/i18n/tr.ts:129:export function hintChannels(hint: Rule['channel_hint']): ChannelName[] | null {
```

### Araç çağrısı: Grep

```
{
 "pattern": "ChannelHint|channel_hint|kapalı kanal|ChannelsOff|func Test\\w*Channel\\w*\\(",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "glob": "*_test.go",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/api/approve_test.go:364:func TestSendSkipsAClosedChannel(t *testing.T) {
backend/internal/api/schedule_test.go:152:	expectCode(t, s.do("PUT", "/api/campaigns/"+id+"/segment", `{"conditions":[{"field":"city","op":"in","values":["ankara"]}],"unmapped":[],"channel_hint":"none"}`, map[string]string{"If-Match": `"3"`}), 409, "CAMPAIGN_SCHEDULED")
backend/internal/content/warnings_test.go:106:func TestOfferMissingPerChannel(t *testing.T) {
backend/internal/e2e/e2e_test.go:72:			ChannelHint string          `json:"channel_hint"`
backend/internal/llm/runner_test.go:544:	if string(got) != want || len(rule.Unmapped) != 0 || rule.ChannelHint != segment.HintNone {
backend/internal/llm/runner_test.go:545:		t.Fatalf("rule = %s %v %s", got, rule.Unmapped, rule.ChannelHint)
backend/internal/mockllm/brain_test.go:26:		`"unmapped":[],"channel_hint":"none"}`
backend/internal/mockllm/brain_test.go:37:				`{"field":"purchase_count","op":"gte","value":1,"window_days":14}],"unmapped":[],"channel_hint":"sms"}`,
backend/internal/mockllm/brain_test.go:42:				`{"field":"purchase_count","op":"eq","value":0,"window_days":90}],"unmapped":[],"channel_hint":"email"}`,
backend/internal/mockllm/brain_test.go:48:				`"unmapped":["25-34 yaş arası","kadın"],"channel_hint":"both"}`,
backend/internal/mockllm/brain_test.go:54:				`{"field":"cart_add_count","op":"gte","value":1,"window_days":30}],"unmapped":[],"channel_hint":"none"}`,
backend/internal/segment/segment_test.go:40:	"unmapped":[],"channel_hint":"none"}`
backend/internal/segment/segment_test.go:43:	return `{"status":"ok","reason":"","conditions":[` + cond + `],"unmapped":[],"channel_hint":"none"}`
backend/internal/segment/segment_test.go:86:		{"too many conditions", `{"status":"ok","reason":"","conditions":[` + strings.TrimSuffix(many, ",") + `],"unmapped":[],"channel_hint":"none"}`, jsonx.CodeOutOfRange, "/conditions"},
backend/internal/segment/segment_test.go:87:		{"unknown top-level field", `{"status":"ok","reason":"","conditions":[],"unmapped":[],"channel_hint":"none","sql":"x"}`, jsonx.CodeUnknownField, ""},
backend/internal/segment/segment_test.go:88:		{"missing field", `{"status":"ok","conditions":[],"unmapped":[],"channel_hint":"none"}`, jsonx.CodeMissingField, ""},
backend/internal/segment/segment_test.go:89:		{"duplicate key", `{"status":"ok","status":"ok","reason":"","conditions":[],"unmapped":[],"channel_hint":"none"}`, jsonx.CodeDuplicateKey, "/status"},
backend/internal/segment/segment_test.go:90:		{"empty rule", `{"status":"ok","reason":"","conditions":[],"unmapped":[],"channel_hint":"none"}`, segment.CodeEmpty, "/conditions"},
backend/internal/segment/segment_test.go:92:		{"duplicate condition", `{"status":"ok","reason":"","conditions":[{"field":"city","op":"in","values":["istanbul"]},{"field":"city","op":"not_in","values":["ankara"]}],"unmapped":[],"channel_hint":"none"}`, segment.CodeDuplicateField, "/conditions/1"},
backend/internal/segment/segment_test.go:93:		{"uninterpretable without reason", `{"status":"uninterpretable","reason":"","conditions":[],"unmapped":[],"channel_hint":"none"}`, segment.CodeReasonMissing, "/reason"},
backend/internal/segment/segment_test.go:94:		{"uninterpretable with conditions", `{"status":"uninterpretable","reason":"Anlaşılmadı.","conditions":[{"field":"city","op":"in","values":["ankara"]}],"unmapped":[],"channel_hint":"none"}`, segment.CodeConflict, "/conditions"},
backend/internal/segment/segment_test.go:135:		`],"unmapped":[],"channel_hint":"none"}`
backend/internal/segment/segment_test.go:162:	r, issues := validator(t).Parse([]byte(`{"status":"OK","reason":"","conditions":[{"field":"City","op":"IN","values":["ankara","Ankara"]}],"unmapped":[],"channel_hint":"None"}`))
backend/internal/segment/segment_test.go:163:	if len(issues) > 0 || r.Status != "ok" || r.ChannelHint != "none" || len(r.Conditions[0].Values) != 1 {
```

### Araç çağrısı: Grep

```
{
 "pattern": "R3c|too many values|51|MaxValues",
 "path": "~/Desktop/case_study_claude/backend/internal/segment",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/segment/rule.go:46:// Limits (R3c, D5).
backend/internal/segment/rule.go:49:	MaxValues      = 50
backend/internal/segment/schema.go:39:				"type": "array", "minItems": 1, "maxItems": MaxValues,
backend/internal/segment/segment_test.go:65:// R3a, R3c, R3d, R3f: whitelist, types, ranges, limits, no empty rule, no
backend/internal/segment/segment_test.go:69:	// R3c: at most 50 values in a list.
backend/internal/segment/segment_test.go:70:	values := strings.TrimSuffix(strings.Repeat(`"istanbul",`, 51), ",")
backend/internal/segment/segment_test.go:85:		{"too many values", withCondition(`{"field":"city","op":"in","values":[` + values + `]}`), jsonx.CodeOutOfRange, "/conditions/0/values"},
backend/internal/segment/segment_test.go:107:// R3c: a value list is counted as sent, before spellings fold. A city list
backend/internal/segment/segment_test.go:108:// takes at most MaxValues values and a language list at most as many as
backend/internal/segment/segment_test.go:116:	r, issues := validator(t).Parse([]byte(withCondition(cities(segment.MaxValues))))
backend/internal/segment/segment_test.go:118:		t.Fatalf("%d values: %+v %+v", segment.MaxValues, r.Conditions, issues)
backend/internal/segment/segment_test.go:121:	_, issues = validator(t).Parse([]byte(withCondition(cities(segment.MaxValues + 1))))
backend/internal/segment/segment_test.go:123:		issues[0].Params["max"] != segment.MaxValues || issues[0].Params["length"] != segment.MaxValues+1 {
backend/internal/segment/segment_test.go:124:		t.Fatalf("%d values: %+v", segment.MaxValues+1, issues)
backend/internal/segment/segment_test.go:134:		strings.TrimSuffix(strings.Repeat(cities(segment.MaxValues+1)+",", 30), ",") +
backend/internal/segment/segment_test.go:140:	unknown := make([]string, segment.MaxValues)
backend/internal/segment/segment_test.go:146:		t.Fatalf("%d unknown cities: %d issues, want %d", segment.MaxValues, len(issues), jsonx.MaxIssues)
backend/internal/segment/validate.go:73:	// R3c: list lengths are checked as sent, before canonicalize folds
backend/internal/segment/validate.go:105:// other list MaxValues (the schema's maxItems). The report is capped like the
backend/internal/segment/validate.go:118:		limit := MaxValues
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/segment/segment_test.go",
 "offset": 60,
 "limit": 90
}
```

#### Araç sonucu

````
60		if r.SchemaVersion != segment.SchemaVersion || len(r.Conditions) != 3 || r.Conditions[0].Values[0] != "istanbul" {
61			t.Fatalf("rule: %+v", r)
62		}
63	}
64	
65	// R3a, R3c, R3d, R3f: whitelist, types, ranges, limits, no empty rule, no
66	// absolute dates; every problem is reported with its path.
67	func TestInvalidRulesAreRejectedWithPaths(t *testing.T) {
68		many := strings.Repeat(`{"field":"language","op":"in","values":["tr"]},`, 21)
69		// R3c: at most 50 values in a list.
70		values := strings.TrimSuffix(strings.Repeat(`"istanbul",`, 51), ",")
71		for _, c := range []struct {
72			name, doc, code, path string
73		}{
74			{"unknown field", withCondition(`{"field":"age","op":"gte","value":25,"window_days":1}`), jsonx.CodeNoMatchingShape, "/conditions/0"},
75			{"unknown operator", withCondition(`{"field":"city","op":"like","values":["istanbul"]}`), jsonx.CodeNoMatchingShape, "/conditions/0"},
76			{"window too long", withCondition(`{"field":"cart_add_count","op":"gte","value":1,"window_days":400}`), jsonx.CodeNoMatchingShape, "/conditions/0"},
77			{"window zero", withCondition(`{"field":"cart_add_count","op":"gte","value":1,"window_days":0}`), jsonx.CodeNoMatchingShape, "/conditions/0"},
78			{"value as string", withCondition(`{"field":"cart_add_count","op":"gte","value":"1","window_days":30}`), jsonx.CodeNoMatchingShape, "/conditions/0"},
79			// R3f: the model does not know today's date; only relative windows exist.
80			{"absolute date", withCondition(`{"field":"cart_add_count","op":"gte","value":1,"window_days":30,"since":"2026-11-01"}`), jsonx.CodeNoMatchingShape, "/conditions/0"},
81			{"unknown city", withCondition(`{"field":"city","op":"in","values":["Istanbull"]}`), segment.CodeUnknownCity, "/conditions/0/values/0"},
82			{"empty values", withCondition(`{"field":"city","op":"in","values":[]}`), jsonx.CodeNoMatchingShape, "/conditions/0"},
83			// Counted as sent, before duplicates fold (R31): a list over the
84			// schema's maxItems is a schema violation, not something to fix.
85			{"too many values", withCondition(`{"field":"city","op":"in","values":[` + values + `]}`), jsonx.CodeOutOfRange, "/conditions/0/values"},
86			{"too many conditions", `{"status":"ok","reason":"","conditions":[` + strings.TrimSuffix(many, ",") + `],"unmapped":[],"channel_hint":"none"}`, jsonx.CodeOutOfRange, "/conditions"},
87			{"unknown top-level field", `{"status":"ok","reason":"","conditions":[],"unmapped":[],"channel_hint":"none","sql":"x"}`, jsonx.CodeUnknownField, ""},
88			{"missing field", `{"status":"ok","conditions":[],"unmapped":[],"channel_hint":"none"}`, jsonx.CodeMissingField, ""},
89			{"duplicate key", `{"status":"ok","status":"ok","reason":"","conditions":[],"unmapped":[],"channel_hint":"none"}`, jsonx.CodeDuplicateKey, "/status"},
90			{"empty rule", `{"status":"ok","reason":"","conditions":[],"unmapped":[],"channel_hint":"none"}`, segment.CodeEmpty, "/conditions"},
91			{"always true", withCondition(`{"field":"purchase_count","op":"gte","value":0,"window_days":30}`), segment.CodeAlwaysTrue, "/conditions/0/value"},
92			{"duplicate condition", `{"status":"ok","reason":"","conditions":[{"field":"city","op":"in","values":["istanbul"]},{"field":"city","op":"not_in","values":["ankara"]}],"unmapped":[],"channel_hint":"none"}`, segment.CodeDuplicateField, "/conditions/1"},
93			{"uninterpretable without reason", `{"status":"uninterpretable","reason":"","conditions":[],"unmapped":[],"channel_hint":"none"}`, segment.CodeReasonMissing, "/reason"},
94			{"uninterpretable with conditions", `{"status":"uninterpretable","reason":"Anlaşılmadı.","conditions":[{"field":"city","op":"in","values":["ankara"]}],"unmapped":[],"channel_hint":"none"}`, segment.CodeConflict, "/conditions"},
95			{"not json", `{"status":`, jsonx.CodeInvalidJSON, ""},
96			{"markdown fence", "```json\n" + sampleRule + "\n```", jsonx.CodeInvalidJSON, ""},
97		} {
98			t.Run(c.name, func(t *testing.T) {
99				_, issues := validator(t).Parse([]byte(c.doc))
100				if !hasIssue(issues, c.code, c.path) {
101					t.Fatalf("issues %+v, want %s at %s", issues, c.code, c.path)
102				}
103			})
104		}
105	}
106	
107	// R3c: a value list is counted as sent, before spellings fold. A city list
108	// takes at most MaxValues values and a language list at most as many as
109	// there are languages; exactly at the limit passes. Many long lists give a
110	// report capped like the schema's, since it goes into the error body, the
111	// call record and the repair prompt.
112	func TestListLengthsAreCountedAsSent(t *testing.T) {
113		list := func(v string, n int) string { return strings.TrimSuffix(strings.Repeat(`"`+v+`",`, n), ",") }
114		cities := func(n int) string { return `{"field":"city","op":"in","values":[` + list("istanbul", n) + `]}` }
115	
116		r, issues := validator(t).Parse([]byte(withCondition(cities(segment.MaxValues))))
117		if len(issues) > 0 || len(r.Conditions[0].Values) != 1 {
118			t.Fatalf("%d values: %+v %+v", segment.MaxValues, r.Conditions, issues)
119		}
120	
121		_, issues = validator(t).Parse([]byte(withCondition(cities(segment.MaxValues + 1))))
122		if len(issues) != 1 || issues[0].Code != jsonx.CodeOutOfRange || issues[0].Path != "/conditions/0/values" ||
123			issues[0].Params["max"] != segment.MaxValues || issues[0].Params["length"] != segment.MaxValues+1 {
124			t.Fatalf("%d values: %+v", segment.MaxValues+1, issues)
125		}
126	
127		_, issues = validator(t).Parse([]byte(withCondition(`{"field":"language","op":"in","values":["tr","TR","tr"]}`)))
128		if len(issues) != 1 || issues[0].Code != jsonx.CodeOutOfRange || issues[0].Params["max"] != len(segment.Languages) ||
129			issues[0].Params["length"] != 3 {
130			t.Fatalf("three languages: %+v", issues)
131		}
132	
133		doc := `{"status":"ok","reason":"","conditions":[` +
134			strings.TrimSuffix(strings.Repeat(cities(segment.MaxValues+1)+",", 30), ",") +
135			`],"unmapped":[],"channel_hint":"none"}`
136		if _, issues = validator(t).Parse([]byte(doc)); len(issues) != jsonx.MaxIssues {
137			t.Fatalf("30 long lists: %d issues, want %d", len(issues), jsonx.MaxIssues)
138		}
139	
140		unknown := make([]string, segment.MaxValues)
141		for i := range unknown {
142			unknown[i] = `"yok` + strconv.Itoa(i) + `"`
143		}
144		_, issues = validator(t).Parse([]byte(withCondition(`{"field":"city","op":"in","values":[` + strings.Join(unknown, ",") + `]}`)))
145		if len(issues) != jsonx.MaxIssues || issues[0].Code != segment.CodeUnknownCity {
146			t.Fatalf("%d unknown cities: %d issues, want %d", segment.MaxValues, len(issues), jsonx.MaxIssues)
147		}
148	}
149	
````

### Araç çağrısı: Grep

```
{
 "pattern": "R19f|\\+90|example\\.(com|org)|reserved|kurgusal",
 "path": "~/Desktop/case_study_claude/backend/internal/seed",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/seed/data.go:4:// identifies a real person. E-mail domains are reserved by RFC 2606.
backend/internal/seed/data.go:40:var emailDomains = []string{"example.com", "example.org", "example.net"}
backend/internal/seed/generate.go:207:		u.Email = ptr(local + "@example.com")
backend/internal/seed/generate.go:250:			u.Email, u.EmailNorm = ptr("hasan.polat-at-example.com"), nil
backend/internal/seed/generate.go:257:			u.Email, u.EmailNorm = ptr("Deniz.Kaya@Example.com"), ptr("deniz.kaya@example.com")
backend/internal/seed/generate.go:260:			u.Email, u.EmailNorm = ptr("deniz.kaya@example.com"), ptr("deniz.kaya@example.com")
backend/internal/seed/generate.go:268:// +90 500 0xx xx xx. The mobile prefix 500 is allocated to no operator (BTK's
backend/internal/seed/generate.go:270:// others, never 500; D11, R19f); no official fictional block exists for
backend/internal/seed/generate.go:273:func PhoneE164(id int64) string { return fmt.Sprintf("+905000%06d", id%1_000_000) }
backend/internal/seed/generate.go:276:	n := strings.TrimPrefix(e164, "+90") // 10 digits: 500 0dd dd dd
backend/internal/seed/generate.go:279:		return "+90 " + n[0:3] + " " + n[3:6] + " " + n[6:8] + " " + n[8:10]
backend/internal/seed/generate_test.go:64:		if u.PhoneE164 != nil && !strings.HasPrefix(*u.PhoneE164, "+905000") {
backend/internal/seed/generate_test.go:69:			if domain != "example.com" && domain != "example.org" && domain != "example.net" {
backend/internal/seed/generate_test.go:70:				t.Fatalf("user %d has a non-reserved e-mail domain %q", u.ID, domain)
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/seed/generate.go",
 "offset": 262,
 "limit": 16
}
```

#### Araç sonucu

```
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
```

### Araç çağrısı: Grep

```
{
 "pattern": "500",
 "path": "~/Desktop/case_study_claude/DECISIONS.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
21:| D7 | Canlı güncelleme | SSE, 500 ms'lik tam anlık görüntüler | Kabul |
319:  - Kampanya başına bir hub her 500 ms'de tek bir toplu sorgu çalıştırır. Tek sorgu tek bir MVCC anlık görüntüsü gördüğü için R20c toplamı her zaman tutar.
328:- **Bedel:** En fazla 500 ms gecikme; HTTP/1.1'de tarayıcı başına 6 bağlantı sınırı.
471:[Omitted long matching line]
607:- **Revizyon (2026-11-30, Faz 4 kapanışı):** Kampanya bağlantısının şeması büyük harfle yazılmışsa (`HTTPS://`) küçük harfle saklanır; önceden doğrulamayı geçip veritabanı kısıtına takılıyor ve 500 dönüyordu. Süslü parantez içeren bağlantı reddedilir (`CTA_URL_INVALID`), çünkü e-postaya `{{` olarak giderdi (R10g). Test: `TestCTALinkForms`.
687:| Seed telefonları | `+90 500 0xx xx xx` bloğu | Gerçek operatör blokları | Resmî kurgusal blok bulunamadı. Abone kısmı 0 ile başladığı için kullanımda olmadığı varsayılır; bu bir varsayım, doğrulama değil. Hiçbir mesaj gerçek numaraya gitmez |
757:- **Revizyon (2026-11-30, M2):** Ham bayt kontrolü metinlerde U+0000'ı da reddeder (`NUL_CHARACTER`); önceden böyle bir brief veritabanında hata verip 500 dönüyordu. Aynı kontrol LLM çıktısına da uygulanır. Brief'in kırpılması iki tarafta aynı kümeyle yapılır (`textx.TrimSpace`, `trimSpace`; ortak vektörler).
818:[Omitted long matching line]
882:[Omitted long matching line]
939:| DB kesintisinde API | Kurulamayan ya da sorgu sırasında kopan bağlantı 503 `UNAVAILABLE` olur; önceden kopan bağlantı 500 dönüyordu | — | R35e |
1167:| Kayıt defterinde olmayan alan, alanın sahip olmadığı operatör ya da boş değerli koşul derleyicide panik veriyor ya da daha geniş bir kitle seçiyordu | Böyle bir koşul `FALSE` derlenir: bayat kural kimseyi seçmez (gönder `AUDIENCE_EMPTY` alır) | Hata döndürmek: sayım ucunda 500 olurdu; kural doğrulayıcıdan zaten geçmiş olmalı | `TestAStaleRuleSelectsNobody` |
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 441,
 "limit": 35
}
```

#### Araç sonucu

```
441	## D11 — Seed'deki kullanıcı alanları
442	
443	- **Bağlam:**
444	  - Birkaç bin sahte kullanıcı gerekiyor; seed deterministik ve idempotent olmalı.
445	  - Örnek brief, projenin hangi gün açıldığından bağımsız olarak sonuç vermeli.
446	  - Uç durumlar içermeli (R19).
447	- **Seçenekler:**
448	  - (a) kullanıcı tablosu + olay tablosu;
449	  - (b) önceden hesaplanmış sayaçlar (`cart_adds_30d` gibi);
450	  - (c) JSONB öznitelikler.
451	- **Karar:** (a).
452	  - **Tablolar:**
453	    - `users`: first_name, last_name, email, email_norm, phone_raw, phone_e164, city_code (→ `cities(code, display, aliases)`), language (tr/en), sms_consent, email_consent, created_at. Normalize sütunlar geçersiz değerde NULL'dır; NULL izin "hayır" demektir.
454	    - `user_events`: user_id, `cart_add` / `purchase`, occurred_at.
455	    - `seed_meta`: version, seed, anchor_at.
456	  - **Yükleme:** 5.000 kullanıcı; deterministik üreteç; advisory lock altında COPY ile bir kez yüklenir.
457	  - **Uç durumlar** sabit ID'lerde:
458	    - NULL dahil izin varyantları;
459	    - boş, 40 karakterlik, Türkçe ve emoji içeren adlar;
460	    - ad olarak `<img onerror>` ve `{{last_name}}`;
461	    - bozuk telefonlar;
462	    - yalnızca büyük/küçük harfi farklı e-postalar;
463	    - paylaşılan telefonlar.
464	  - **Zaman:** Olay zamanları 7/14/30/60/90 gün sınırlarının ±1 gün yakınına düşmez. Her `up`, olayları `now − anchor_at` kadar ileri kaydırır.
465	  - **Dağılım:** Örnek brief için kanal başına yaklaşık 150–400 erişilebilir kişi.
466	- **Gerekçe:** Olay tablosu "son N gün" koşulunu genel tutar ve örnek brief'in olay ve zaman penceresi koşullarını doğal ifade eder.
467	  - (b) yalnızca önceden seçilmiş pencereleri destekler.
468	  - (c) tip ve indeks avantajını kaybettirir.
469	- **Bedel:** Olay tablosu ve indeksi.
470	- **İlgili:** R6, R8, R10, R19, R30, R54.
471	- **Revizyon (2026-12-01, Faz 5, R19f):** Seed telefonları `+90 500 0xx xx xx` bloğundadır; bunun hiçbir aboneye ait olmadığı Faz 3'te bir varsayımdı. Şimdi kaynakla doğrulandı: BTK'nın kamuya açık numaralandırma raporunda ("Numara Yönetim Sistemi Numaralandırma Raporu", rapor tarihi 30/11/2026, https://www.btk.gov.tr/s3/web-btk-site/uploads/ntsfiles/NPR.pdf; bağlantı https://btk.gov.tr/en/numbers-allocated-to-operators sayfasında) 311 mobil numara bloğu var. Önekleri 501, 505–507, 530–549, 551–555, 559, 572, 574, 575 ve 582; 500 ile başlayan blok yok, yani 500 hiçbir işletmeciye tahsis edilmemiş. Seed'in telefonları gerçek bir aboneye ulaşamaz; zaten hiçbir mesaj gerçek bir sağlayıcıya gitmez (R14d). Blok ileride tahsis edilirse bu kontrol yeniden yapılmalı.
472	- **Durum:** Kabul (2026-11-28).
473	
474	## D12 — Gönderim durumunun anlamı
475	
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
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/metrics_test.go"
}
```

#### Araç sonucu

```
1	package api_test
2	
3	import (
4		"context"
5		"testing"
6	
7		"scc/internal/testdb"
8		"scc/internal/testkit"
9	)
10	
11	// R22b, R22c, R32a, D25: after a repaired rule (two calls) and a streamed
12	// content, the api's LLM series equal llm_calls: calls by step, kind and
13	// outcome, tokens, validation failures, first-event observations; every
14	// call has its latency and tokens, every streamed one its first event.
15	func TestLLMMetricsMatchTheCallRecords(t *testing.T) {
16		d := testdb.Seeded(t)
17		s := startWith(t, d, testkit.Options{Scenario: "invalid_json_once"})
18		id := s.create(sampleBrief).body["id"].(string)
19		if r := s.do("POST", "/api/campaigns/"+id+"/segment", `{}`, map[string]string{"If-Match": `"1"`}); r.status != 200 {
20			t.Fatalf("segment: %d %s", r.status, r.raw)
21		}
22		if r, events := s.streamContent(id, `"2"`); r.status != 200 || last(t, events).name != "result" {
23			t.Fatalf("content: %d %s", r.status, r.raw)
24		}
25		m := testkit.ScrapeURL(t, s.base)
26	
27		ctx := context.Background()
28		rows, err := d.Admin.Query(ctx, `SELECT step, kind, outcome, count(*) FROM llm_calls GROUP BY 1, 2, 3`)
29		if err != nil {
30			t.Fatal(err)
31		}
32		calls := 0
33		for rows.Next() {
34			var step, kind, outcome string
35			var n int
36			if err := rows.Scan(&step, &kind, &outcome, &n); err != nil {
37				t.Fatal(err)
38			}
39			calls += n
40			if got := m.Sum("scc_llm_calls_total", "step", step, "kind", kind, "outcome", outcome); int(got) != n {
41				t.Errorf("calls %s/%s/%s: metric %v, records %d", step, kind, outcome, got, n)
42			}
43		}
44		rows.Close()
45		if calls < 3 || int(m.Sum("scc_llm_calls_total")) != calls {
46			t.Fatalf("calls: metric %v, records %d (want a repair and a stream)", m.Sum("scc_llm_calls_total"), calls)
47		}
48	
49		var in, out, invalid, streamed, firstEvents, missing int
50		if err := d.Admin.QueryRow(ctx, `SELECT sum(input_tokens), sum(output_tokens),
51				count(*) FILTER (WHERE outcome = 'invalid'), count(*) FILTER (WHERE stream),
52				count(first_event_ms),
53				count(*) FILTER (WHERE latency_ms IS NULL OR input_tokens IS NULL OR output_tokens IS NULL
54					OR (stream AND first_event_ms IS NULL) OR (NOT stream AND first_event_ms IS NOT NULL))
55			FROM llm_calls`).Scan(&in, &out, &invalid, &streamed, &firstEvents, &missing); err != nil {
56			t.Fatal(err)
57		}
58		if missing != 0 {
59			t.Errorf("%d calls without latency, tokens or (streamed) first event", missing)
60		}
61		if int(m.Sum("scc_llm_tokens_total", "direction", "input")) != in || int(m.Sum("scc_llm_tokens_total", "direction", "output")) != out {
62			t.Errorf("tokens: metric %v/%v, records %d/%d",
63				m.Sum("scc_llm_tokens_total", "direction", "input"), m.Sum("scc_llm_tokens_total", "direction", "output"), in, out)
64		}
65		if invalid == 0 || int(m.Sum("scc_llm_validation_failures_total")) != invalid {
66			t.Errorf("validation failures: metric %v, records %d", m.Sum("scc_llm_validation_failures_total"), invalid)
67		}
68		if streamed == 0 || firstEvents != streamed || int(m.Sum("scc_llm_first_event_seconds")) != streamed {
69			t.Errorf("first events: metric %v, records %d of %d streamed", m.Sum("scc_llm_first_event_seconds"), firstEvents, streamed)
70		}
71		if int(m.Sum("scc_llm_call_duration_seconds")) != calls {
72			t.Errorf("duration observations %v, calls %d", m.Sum("scc_llm_call_duration_seconds"), calls)
73		}
74		for _, step := range []string{"segment", "content"} {
75			if m.Sum("scc_llm_runs_total", "step", step, "result", "ok") != 1 {
76				t.Errorf("%s runs: %v", step, m["scc_llm_runs_total"])
77			}
78		}
79		if m.Sum("scc_http_requests_total", "route", "POST /api/campaigns/{id}/segment", "code", "200") != 1 {
80			t.Errorf("http requests: %v", m["scc_http_requests_total"])
81		}
82	}
83	
84	// R22b: a run that ends in an error is counted with its code.
85	func TestFailedRunsAreCountedByCode(t *testing.T) {
86		d := testdb.Seeded(t)
87		s := startWith(t, d, testkit.Options{Scenario: "refusal"})
88		id := s.create(sampleBrief).body["id"].(string)
89		if r := s.do("POST", "/api/campaigns/"+id+"/segment", `{}`, map[string]string{"If-Match": `"1"`}); r.status == 200 {
90			t.Fatalf("segment succeeded under refusal: %s", r.raw)
91		}
92		m := testkit.ScrapeURL(t, s.base)
93		if m.Sum("scc_llm_runs_total", "step", "segment", "result", "LLM_REFUSED") != 1 {
94			t.Fatalf("runs: %v", m["scc_llm_runs_total"])
95		}
96		if m.Sum("scc_llm_calls_total", "outcome", "refusal") != 1 {
97			t.Fatalf("calls: %v", m["scc_llm_calls_total"])
98		}
99	}
100	
```

### Araç çağrısı: Grep

```
{
 "pattern": "func Scrape|StatusOK|text/plain|expfmt|TextParser",
 "path": "~/Desktop/case_study_claude/backend/internal/testkit",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/testkit/metrics.go:11:	"github.com/prometheus/common/expfmt"
backend/internal/testkit/metrics.go:25:func ScrapeURL(t testing.TB, base string) Metrics {
backend/internal/testkit/metrics.go:44:func Scrape(t testing.TB, h http.Handler) Metrics {
backend/internal/testkit/metrics.go:48:	if rec.Code != http.StatusOK {
backend/internal/testkit/metrics.go:51:	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
backend/internal/testkit/metrics.go:54:	parser := expfmt.NewTextParser(model.UTF8Validation)
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/__tests__/segment-generate.spec.ts",
 "offset": 115,
 "limit": 40
}
```

#### Araç sonucu

```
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
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/__tests__/errors.spec.ts"
}
```

#### Araç sonucu

```
1	import { describe, expect, it } from 'vitest'
2	
3	import { errorMessage, errorMessages, fieldMessages } from '../i18n/errors'
4	
5	// R26f, Y24, R41: the person sees a Turkish sentence for every error code,
6	// never the technical detail behind it: no HTTP status, no English API words,
7	// no code name, no unfilled placeholder.
8	const technical = /\b(?:[1-5]\d\d|http|https?:\/\/(?!$)|api|json|error|timeout|request|status|exception|null|undefined)\b/i
9	const llmCodes = [
10	  'LLM_OUTPUT_INVALID',
11	  'LLM_REFUSED',
12	  'LLM_UNAVAILABLE',
13	  'LLM_TIMEOUT',
14	  'LLM_REQUEST_REJECTED',
15	  'LLM_AUTH_FAILED',
16	  'SEGMENT_UNINTERPRETABLE',
17	]
18	
19	describe('error texts', () => {
20	  it('has a Turkish text for every LLM failure class', () => {
21	    for (const code of llmCodes) {
22	      const text = errorMessage(code, { attempts: 3, category: 'general_harms' })
23	      expect(text, code).not.toBe('')
24	      expect(text, code).not.toContain(code)
25	      expect(text, code).toMatch(/[çğıöşüİ]/i)
26	    }
27	  })
28	
29	  it('shows no technical detail in any error text', () => {
30	    for (const [code, text] of Object.entries({ ...errorMessages, ...fieldMessages })) {
31	      expect(technical.test(text.replace(/https:\/\//g, '')), `${code}: ${text}`).toBe(false)
32	      expect(text, code).not.toMatch(/[A-Z]{3,}_[A-Z]+/)
33	    }
34	  })
35	
36	  it('fills its placeholders', () => {
37	    const text = errorMessage('LLM_OUTPUT_INVALID', { attempts: 3 })
38	    expect(text).toContain('3')
39	    expect(text).not.toMatch(/[{}]/)
40	  })
41	})
42	
43	describe('rate limit text (R36g)', () => {
44	  it('fills the wait the API sends in params.retry_after', () => {
45	    const text = errorMessage('RATE_LIMITED', { retry_after: 30 })
46	    expect(text).toContain('30 sn')
47	    expect(text).not.toMatch(/[{}]/)
48	  })
49	})
50	
```

### Araç çağrısı: Grep

```
{
 "pattern": "^func Test|^// R26",
 "path": "~/Desktop/case_study_claude/backend/internal/llm",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/llm/client_test.go:77:func TestClientWireContract(t *testing.T) {
backend/internal/llm/client_test.go:139:func TestFallbackCanBeTurnedOff(t *testing.T) {
backend/internal/llm/client_test.go:158:func TestSDKRetriesAreOff(t *testing.T) {
backend/internal/llm/prompt_test.go:21:func TestPublishedPromptsDoNotChange(t *testing.T) {
backend/internal/llm/retry_test.go:9:// R26b, D20: the server's wait is read in every documented form and never
backend/internal/llm/retry_test.go:12:func TestRetryAfterForms(t *testing.T) {
backend/internal/llm/retry_test.go:47:func TestDefaultBackoffJitter(t *testing.T) {
backend/internal/llm/runner_test.go:135:func TestBrokenOutputIsRepairedThenRejected(t *testing.T) {
backend/internal/llm/runner_test.go:180:func TestInvalidOnceIsRepaired(t *testing.T) {
backend/internal/llm/runner_test.go:196:// R26c: a refusal stops the step at once: no retry, no repair; the category
backend/internal/llm/runner_test.go:198:func TestRefusalIsNotRetried(t *testing.T) {
backend/internal/llm/runner_test.go:212:func TestRefusalFallback(t *testing.T) {
backend/internal/llm/runner_test.go:232:func TestOnceScenariosRepeatPerGeneration(t *testing.T) {
backend/internal/llm/runner_test.go:250:// R26b: a 429 is retried, but not before retry-after has passed.
backend/internal/llm/runner_test.go:251:func TestRateLimitHonoursRetryAfter(t *testing.T) {
backend/internal/llm/runner_test.go:270:func TestRetryAfterBeyondTheStepEndsIt(t *testing.T) {
backend/internal/llm/runner_test.go:282:// R26b: persistent 529 or 500: at most two retries, then LLM_UNAVAILABLE.
backend/internal/llm/runner_test.go:283:func TestPersistentServerErrorsGiveUp(t *testing.T) {
backend/internal/llm/runner_test.go:302:// R26d: a wrong key (401) and a rejected request (400) are never retried and
backend/internal/llm/runner_test.go:304:func TestAuthAndRejectedRequestsAreNotRetried(t *testing.T) {
backend/internal/llm/runner_test.go:333:func TestCallBudgetIsFive(t *testing.T) {
backend/internal/llm/runner_test.go:345:// R26a: a call that does not answer in time is a timeout; the step gives up
backend/internal/llm/runner_test.go:347:func TestSlowAnswerTimesOut(t *testing.T) {
backend/internal/llm/runner_test.go:368:// R26b: a connection error is transient: two retries, then LLM_UNAVAILABLE;
backend/internal/llm/runner_test.go:370:func TestConnectionErrorsAreRetried(t *testing.T) {
backend/internal/llm/runner_test.go:392:// R26a: when the step's own deadline passes during a call, the step ends at
backend/internal/llm/runner_test.go:394:func TestStepTimeoutEndsTheStep(t *testing.T) {
backend/internal/llm/runner_test.go:412:// R26e, R32: when the client goes away the call is canceled at once; the
backend/internal/llm/runner_test.go:414:func TestCanceledCallIsRecorded(t *testing.T) {
backend/internal/llm/runner_test.go:449:func TestSQLInjectionInARuleIsRejected(t *testing.T) {
backend/internal/llm/runner_test.go:482:func TestUninterpretableIsFinal(t *testing.T) {
backend/internal/llm/runner_test.go:498:func TestGoldenSegmentRequest(t *testing.T) {
backend/internal/llm/runner_test.go:534:func TestSampleBriefRule(t *testing.T) {
backend/internal/llm/stream_test.go:96:func TestStreamErrorMidwayIsRetried(t *testing.T) {
backend/internal/llm/stream_test.go:113:func TestPersistentStreamErrorGivesUp(t *testing.T) {
backend/internal/llm/stream_test.go:122:func TestCutStreamIsNotAValidEnd(t *testing.T) {
backend/internal/llm/stream_test.go:134:// R26a: first byte, idle and total limits of a stream; pings count as
backend/internal/llm/stream_test.go:137:func TestStreamTimers(t *testing.T) {
backend/internal/llm/stream_test.go:176:// R26c: text that streamed before max_tokens is never used; repairs follow.
backend/internal/llm/stream_test.go:177:func TestStreamMaxTokensIsRepaired(t *testing.T) {
backend/internal/llm/stream_test.go:191:func TestStreamRefusalStops(t *testing.T) {
backend/internal/llm/stream_test.go:202:// R26e, Y13: the client leaves in the middle: the stream is closed at once,
backend/internal/llm/stream_test.go:204:func TestStreamCanceledMidway(t *testing.T) {
backend/internal/llm/stream_test.go:225:func TestStreamDeliversEarlyAndOften(t *testing.T) {
backend/internal/llm/stream_test.go:244:func TestStreamFallback(t *testing.T) {
backend/internal/llm/stream_test.go:260:func TestGoldenContentRequest(t *testing.T) {
backend/internal/llm/stream_test.go:292:// R26b: in a streamed step too, a 429 before the stream is retried, but not
backend/internal/llm/stream_test.go:294:func TestStreamRateLimitHonoursRetryAfter(t *testing.T) {
backend/internal/llm/stream_test.go:309:func TestStreamRetryAfterBeyondTheStepEndsIt(t *testing.T) {
backend/internal/llm/stream_test.go:325:func TestContentRequestWithTwoSets(t *testing.T) {
backend/internal/llm/watchdog_test.go:11:// R26a with a fake clock: the first byte within 20 s; thinking may be silent
backend/internal/llm/watchdog_test.go:14:func TestWatchdogPhases(t *testing.T) {
backend/internal/llm/watchdog_test.go:46:func TestWatchdogFirstActivity(t *testing.T) {
backend/internal/llm/watchdog_test.go:59:func TestWatchdogStopsCleanly(t *testing.T) {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/logs_test.go"
}
```

#### Araç sonucu

```
1	package api_test
2	
3	import (
4		"bytes"
5		"context"
6		"encoding/json"
7		"fmt"
8		"log/slog"
9		"net/http"
10		"strings"
11		"sync"
12		"testing"
13	
14		"scc/internal/testdb"
15		"scc/internal/testkit"
16	)
17	
18	// syncBuffer collects log lines from concurrent handlers.
19	type syncBuffer struct {
20		mu sync.Mutex
21		b  bytes.Buffer
22	}
23	
24	func (s *syncBuffer) Write(p []byte) (int, error) {
25		s.mu.Lock()
26		defer s.mu.Unlock()
27		return s.b.Write(p)
28	}
29	
30	func (s *syncBuffer) lines(t *testing.T) []map[string]any {
31		s.mu.Lock()
32		defer s.mu.Unlock()
33		var out []map[string]any
34		for _, l := range strings.Split(strings.TrimSpace(s.b.String()), "\n") {
35			if l == "" {
36				continue
37			}
38			var m map[string]any
39			if err := json.Unmarshal([]byte(l), &m); err != nil {
40				t.Fatalf("log line is not JSON: %q", l)
41			}
42			out = append(out, m)
43		}
44		return out
45	}
46	
47	// R38a, R38b: every line the api writes while serving a request is JSON and
48	// carries the request id: nginx's X-Request-ID when it is well formed, a
49	// new one otherwise; errors and streams included.
50	func TestEveryRequestLogLineCarriesTheRequestID(t *testing.T) {
51		d := testdb.Seeded(t)
52		buf := &syncBuffer{}
53		s := startWith(t, d, testkit.Options{Log: slog.New(slog.NewJSONHandler(buf, nil))})
54	
55		const given = "nginx-0123456789abcdef"
56		req, _ := http.NewRequest("GET", s.base+"/api/meta", nil)
57		req.Header.Set("X-Request-ID", given)
58		res, err := http.DefaultClient.Do(req)
59		if err != nil {
60			t.Fatal(err)
61		}
62		_ = res.Body.Close()
63		if res.Header.Get("X-Request-ID") != given {
64			t.Fatalf("echoed request id %q", res.Header.Get("X-Request-ID"))
65		}
66		id := s.create(sampleBrief).body["id"].(string)
67		s.do("GET", "/api/campaigns/00000000-0000-4000-8000-000000000000", "", nil)                // 404
68		s.do("PATCH", "/api/campaigns/"+id, `{"brief":"x"}`, map[string]string{"If-Match": `"9"`}) // 409
69		s.do("POST", "/api/campaigns/"+id+"/segment", `{}`, map[string]string{"If-Match": `"1"`})  // LLM
70		if r, _ := s.streamContent(id, `"2"`); r.status != 200 {                                   // SSE
71			t.Fatalf("content: %d %s", r.status, r.raw)
72		}
73	
74		lines := buf.lines(t)
75		if len(lines) < 6 {
76			t.Fatalf("only %d log lines", len(lines))
77		}
78		sawGiven := false
79		for _, l := range lines {
80			rid, _ := l["request_id"].(string)
81			if rid == "" {
82				t.Errorf("line without request_id: %v", l)
83			}
84			if rid == given {
85				sawGiven = true
86			}
87		}
88		if !sawGiven {
89			t.Error("the X-Request-ID from nginx was not used")
90		}
91	}
92	
93	// R28d, R26d: with a key the provider refuses (401), the key appears in no
94	// log line, no error response and no call record.
95	func TestTheAPIKeyNeverLeaves(t *testing.T) {
96		d := testdb.Seeded(t)
97		key := "sk-" + "ant-" + strings.Repeat("q7", 20) // fake, built at runtime
98		buf := &syncBuffer{}
99		s := startWith(t, d, testkit.Options{APIKey: key, Log: slog.New(slog.NewJSONHandler(buf, nil))})
100		id := s.create(sampleBrief).body["id"].(string)
101		r := s.do("POST", "/api/campaigns/"+id+"/segment", `{}`, map[string]string{"If-Match": `"1"`})
102		if r.status == 200 || r.code() != "LLM_AUTH_FAILED" {
103			t.Fatalf("segment with a refused key: %d %s", r.status, r.raw)
104		}
105		if strings.Contains(r.raw, key) || strings.Contains(fmt.Sprint(r.header), key) {
106			t.Fatal("the key is in the error response")
107		}
108		buf.mu.Lock()
109		logged := buf.b.String()
110		buf.mu.Unlock()
111		if strings.Contains(logged, key) || strings.Contains(logged, key[len(key)-12:]) {
112			t.Fatal("the key is in the logs")
113		}
114		var leaked int
115		if err := d.Admin.QueryRow(context.Background(), `SELECT count(*) FROM llm_calls
116			WHERE strpos(coalesce(raw_output, '') || coalesce(error_code, '') || coalesce(validation_errors::text, ''), $1) > 0`, key).Scan(&leaked); err != nil {
117			t.Fatal(err)
118		}
119		if leaked != 0 {
120			t.Fatalf("the key is in %d call records", leaked)
121		}
122	}
123	
```

### Araç çağrısı: Grep

```
{
 "pattern": "R28d|sk-ant",
 "path": "~/Desktop/case_study_claude/web",
 "output_mode": "content",
 "glob": "!**/node_modules/**"
}
```

#### Araç sonucu

```
web/Dockerfile:21:# R28d: the bundle must never carry an API key or the key's variable name;
web/Dockerfile:25:    if grep -rEl 'sk-ant-[A-Za-z0-9_-]{8,}|ANTHROPIC_API_KEY' dist; then echo 'API key pattern in dist' >&2; exit 1; fi
```

### Araç çağrısı: Grep

```
{
 "pattern": "R28d",
 "path": "~/Desktop/case_study_claude",
 "output_mode": "content",
 "glob": "!**/node_modules/**"
}
```

#### Araç sonucu

```
DECISIONS.md:615:  - Gerçek kimseye mesaj gitmemeli (R14d); key loglara, hata yanıtlarına ve frontend'e çıkmamalı (R28d).
DECISIONS.md:921:- **Doğrulama:** `TestWorkerMetricsMatchTheDatabase`, `TestLLMMetricsMatchTheCallRecords`, `TestFailedRunsAreCountedByCode`, `TestEveryRequestLogLineCarriesTheRequestID`, `TestTheAPIKeyNeverLeaves`. Web derlemesi çıktıda key deseni bulursa başarısız olur (R28d).
DECISIONS.md:922:- **İlgili:** R22, R28d, R32, R38; D12, D14, D16, Y20.
backend/internal/api/logs_test.go:93:// R28d, R26d: with a key the provider refuses (401), the key appears in no
backend/internal/llm/client.go:43://     key header (D16, R28d).
docs/architecture.md:558:| `ANTHROPIC_API_KEY` | `.env`; isteğe bağlı, yoksa mock-llm kullanılır | Yalnızca `api` | Loglar, hata yanıtları, `llm_calls`, frontend, imajlar, repo (R28d) |
docs/architecture.md:566:- **Loglar:** slog işleyicisi kimlik bilgisi adlı alanları (`authorization`, `password`, `secret`, `token`, API ya da HMAC key) tümüyle gizler. Telefon ve e-posta adlı alanları maskeler: e-posta ilk harfini ve alan adını, telefon son iki hanesini korur (R36e, D16). SDK'nın istek dökümü kapalıdır. Log redaksiyonu `logx` testleriyle sınanır; frontend derleme çıktısında key deseni taraması R28d ile eklenecek.
docs/requirements.md:230:[Omitted long matching line]
docs/requirements.md:465:  - Gereksinimler: R14c, R15a–c, R16c (çökme), R17f (worker düzeyinde bağlantı hatası), R17g (head-of-line testi), R20d (yığın testi), R22 (`/metrics`), R26f, R28d, R32a (gecikme ve token testi), R35, R37, R38b (log alanları testi), R40c, R45.
web/Dockerfile:21:# R28d: the bundle must never carry an API key or the key's variable name;
```

### Araç çağrısı: Glob

```
{
 "pattern": "scripts/*.sh",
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

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/scripts/smoke-live.sh",
 "limit": 40
}
```

#### Araç sonucu

```
1	#!/bin/sh
2	# R28f: one command for someone with an Anthropic API key. Runs the sample
3	# brief's two LLM steps (audience rule, then the streamed content) through
4	# the running stack and the real Claude API, and prints what each call did
5	# (model, outcome, attempts, latency, tokens). Nothing is sent to anyone.
6	#
7	# Usage: put the key in .env (see .env.example), make up, make smoke-live.
8	# Without a key the stack uses the mock and this command stops with exit 2;
9	# SMOKE_LIVE_DRY_RUN=1 runs the same steps against the mock (to test this
10	# script). The key never appears in the output.
11	set -u
12	
13	port="${WEB_PORT:-8088}"
14	base="http://127.0.0.1:${port}"
15	root=$(cd "$(dirname "$0")/.." && pwd)
16	work=$(mktemp -d)
17	trap 'rm -rf "$work"' EXIT
18	
19	newkey() { od -An -N12 -tx1 /dev/urandom | tr -d ' \n'; }
20	psql_at() { docker compose -f "$root/compose.yaml" exec -T postgres psql -U scc_migrator -d scc -AtqF ' | ' -v ON_ERROR_STOP=1 "$@"; }
21	
22	if ! curl -sS --max-time 10 -o "$work/meta" "$base/api/meta"; then
23		echo "FAIL the stack does not answer on $base (make up first)"
24		exit 1
25	fi
26	provider=$(grep -o '"provider":"[a-z]*"' "$work/meta" | head -n 1 | cut -d'"' -f4)
27	model=$(grep -o '"model":"[^"]*"' "$work/meta" | head -n 1 | cut -d'"' -f4)
28	if [ "$provider" != claude ]; then
29		if [ -z "${SMOKE_LIVE_DRY_RUN:-}" ]; then
30			echo "smoke-live needs an Anthropic API key: the stack uses the $provider LLM."
31			echo "Put the key in .env (see .env.example), run make up, then make smoke-live again."
32			exit 2
33		fi
34		echo "dry run against the $provider LLM (SMOKE_LIVE_DRY_RUN)"
35	fi
36	echo "provider: $provider, model: $model"
37	
38	printf '%s' '{"brief": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'"'"'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."}' >"$work/create.json"
39	printf '{}' >"$work/empty.json"
40	post() { # post <path> <if-match or ""> <max-time> <body-file>: prints the status
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/outage_test.go"
}
```

#### Araç sonucu

```
1	package api_test
2	
3	import (
4		"encoding/json"
5		"io"
6		"net/http"
7		"testing"
8	
9		"scc/internal/testdb"
10		"scc/internal/testkit"
11	)
12	
13	func getStatus(t *testing.T, url string) (int, string) {
14		t.Helper()
15		res, err := http.Get(url) //nolint:noctx // test helper
16		if err != nil {
17			t.Fatal(err)
18		}
19		defer func() { _ = res.Body.Close() }()
20		b, _ := io.ReadAll(res.Body)
21		var env struct {
22			Error struct{ Code string } `json:"error"`
23		}
24		_ = json.Unmarshal(b, &env)
25		return res.StatusCode, env.Error.Code
26	}
27	
28	// R35e, S31: while the api's database is unreachable, requests get 503
29	// UNAVAILABLE, whether the pool's connections broke under it or new ones are
30	// refused, never 500; when the database is back the api answers again by
31	// itself.
32	func TestDatabaseOutageIsUnavailableNotInternal(t *testing.T) {
33		d := testdb.Seeded(t)
34		s := testkit.StartFullStack(t, d, testkit.FullOptions{NoWorker: true, Proxied: true})
35		url := s.URL + "/api/campaigns"
36		for range 3 { // fill the pool with open connections
37			if code, _ := getStatus(t, url); code != 200 {
38				t.Fatalf("before: %d", code)
39			}
40		}
41		s.APIDB.Cut()
42		for i := range 4 {
43			if code, ec := getStatus(t, url); code != 503 || ec != "UNAVAILABLE" {
44				t.Fatalf("request %d during the outage: %d %s", i, code, ec)
45			}
46		}
47		if code, _ := getStatus(t, s.URL+"/readyz"); code != 503 {
48			t.Fatalf("readyz during the outage: %d", code)
49		}
50		s.APIDB.Restore(t)
51		waitOK := false
52		for range 50 {
53			if code, _ := getStatus(t, url); code == 200 {
54				waitOK = true
55				break
56			}
57		}
58		if !waitOK {
59			t.Fatal("the api did not recover after the outage")
60		}
61	}
62	
```

### Araç çağrısı: Grep

```
{
 "pattern": "it\\(|describe\\(",
 "path": "~/Desktop/case_study_claude/web/src/__tests__/campaign-list.spec.ts",
 "output_mode": "content"
}
```

#### Araç sonucu

```
30:describe('CampaignListView', () => {
31:  it('shows the empty state', async () => {
38:  it('renders a brief with markup as plain text', async () => {
47:  it('shows a Turkish error with a retry button when the API fails', async () => {
```

### Araç çağrısı: Grep

```
{
 "pattern": "loading|Yükleniyor|hazırlanıyor|spinner|busy",
 "path": "~/Desktop/case_study_claude/web/src/__tests__",
 "output_mode": "content",
 "-i": true
}
```

#### Araç sonucu

```
web/src/__tests__/content-stream.spec.ts:283:  // R7b: "hazırlanıyor" until the first piece, then the draft grows piece by
web/src/__tests__/segment-generate.spec.ts:321:      const busy = { ...detail, generation: { in_progress: true } }
web/src/__tests__/segment-generate.spec.ts:322:      const sent = stub([], [busy, busy, detail])
web/src/__tests__/ui-gaps.spec.ts:353:  // the one opened since; that page is not busy with the other's work.
```

### Araç çağrısı: Grep

```
{
 "pattern": "GET /api/campaigns/\\$\\{id\\}`\\]: \\[(failure|'network')",
 "path": "~/Desktop/case_study_claude/web/src/__tests__",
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
 "pattern": "404|NOT_FOUND|load-error|not-found",
 "path": "~/Desktop/case_study_claude/web/src/__tests__",
 "output_mode": "content",
 "head_limit": 20
}
```

#### Araç sonucu

```
web/src/__tests__/content-stream.spec.ts:105:    return new Response(JSON.stringify({ error: { code: 'NOT_FOUND', message: 'x' } }), { status: 404 })
web/src/__tests__/content-stream.spec.ts:169:    return new Response(JSON.stringify({ error: { code: 'NOT_FOUND', message: 'x' } }), { status: 404 })
web/src/__tests__/content-stream.spec.ts:457:      return new Response(JSON.stringify({ error: { code: 'NOT_FOUND', message: 'x' } }), { status: 404 })
web/src/__tests__/helpers.ts:16:      return new Response(JSON.stringify({ error: { code: 'NOT_FOUND', message: 'route not found' } }), { status: 404 })
web/src/__tests__/redesign.spec.ts:30:    const r = (q && (q.length > 1 ? q.shift() : q[0])) ?? { status: 404, body: { error: { code: 'NOT_FOUND', message: 'x' } } }
web/src/__tests__/schedule.spec.ts:38:    const r = (q && (q.length > 1 ? q.shift() : q[0])) ?? { status: 404, body: { error: { code: 'NOT_FOUND', message: 'x' } } }
web/src/__tests__/segment-generate.spec.ts:47:    let answer: Answer = { status: 404, body: { error: { code: 'NOT_FOUND', message: 'route not found' } } }
web/src/__tests__/send-flow.spec.ts:95:    return new Response(JSON.stringify({ error: { code: 'NOT_FOUND', message: 'x' } }), { status: 404 })
web/src/__tests__/ui-gaps.spec.ts:34:    const answer: Answer = (q && (q.length > 1 ? q.shift() : q[0])) ?? { status: 404, body: { error: { code: 'NOT_FOUND', message: 'x' } } }
```

### Araç çağrısı: Grep

```
{
 "pattern": "save-content|schedule.*Idempotency|Idempotency-Key",
 "path": "~/Desktop/case_study_claude/web/src/__tests__",
 "output_mode": "content"
}
```

#### Araç sonucu

```
web/src/__tests__/client.spec.ts:9:  it('sends JSON, an Idempotency-Key and If-Match on edits', async () => {
web/src/__tests__/client.spec.ts:18:    expect(h['Idempotency-Key']).toBe('key-0000001')
web/src/__tests__/client.spec.ts:27:      keys.push((init.headers as Record<string, string>)['Idempotency-Key'] ?? '')
web/src/__tests__/languages.spec.ts:109:    expect(w.find('[data-test="save-content"]').attributes('disabled')).toBeUndefined()
web/src/__tests__/schedule.spec.ts:135:    expect(w.find('[data-test="save-content"]').attributes('disabled')).toBeDefined()
web/src/__tests__/schedule.spec.ts:180:    const keys = sent.filter((s) => s.method === 'DELETE').map((s) => s.headers['Idempotency-Key'])
web/src/__tests__/send-flow.spec.ts:81:    sent.push({ method, url, key: h.get('Idempotency-Key'), ifMatch: h.get('If-Match'), body: init.body ? JSON.parse(String(init.body)) : null })
web/src/__tests__/send-flow.spec.ts:183:  it('retries with the same Idempotency-Key', async () => {
web/src/__tests__/send-flow.spec.ts:247:  it('retries the send with the same Idempotency-Key', async () => {
web/src/__tests__/ui-gaps.spec.ts:116:    expect(posts[1]!.headers['Idempotency-Key']).toBe(posts[0]!.headers['Idempotency-Key'])
web/src/__tests__/ui-gaps.spec.ts:132:    expect(posts[1]!.headers['Idempotency-Key']).not.toBe(posts[0]!.headers['Idempotency-Key'])
web/src/__tests__/ui-gaps.spec.ts:318:    expect(w.find('[data-test="save-content"]').attributes('disabled')).toBeDefined()
```

### Araç çağrısı: Grep

```
{
 "pattern": "it\\('",
 "path": "~/Desktop/case_study_claude/web/src/__tests__/content-stream.spec.ts",
 "output_mode": "content"
}
```

#### Araç sonucu

```
129:  it('gives the same events at every split point', () => {
179:  it('reloads instead of generating again after a version conflict', async () => {
196:  it('retries a broken stream with the version it reads first', async () => {
214:  it('shows a result the broken stream had saved', async () => {
235:  it('counts the body at least as written', async () => {
242:  it('counts the subject on one line', async () => {
250:  it('gives the SMS parts with the footer', async () => {
259:  it('renders recipient names as text', async () => {
277:  it('needs an audience first', async () => {
285:  it('shows the draft as it streams', async () => {
307:  it('clears a discarded draft', async () => {
327:  it('shows the model writing into the preview shapes', async () => {
351:  it('explains the SMS parts without technical terms', async () => {
362:  it('gives the part count only when it means something', async () => {
371:  it('does not generate over unsaved handwritten text', async () => {
382:  it('inserts a personal field where the cursor is', async () => {
396:  it('says a draft that broke off was cut, not invalid', async () => {
422:  it('replaces the draft with the error', async () => {
441:  it('lets the content be written by hand after a failed generation', async () => {
479:  it('renders markup as text', async () => {
498:  it('lists the R12 warnings', async () => {
513:  it('counts the SMS in the worst case', async () => {
```

### Araç çağrısı: Grep

```
{
 "pattern": "coverage|coverprofile|R40c|satır kapsamı",
 "path": "~/Desktop/case_study_claude",
 "output_mode": "content",
 "glob": "!**/node_modules/**"
}
```

#### Araç sonucu

```
.claude/hooks/bash-guard.sh:23:# permission deny rules in .claude/settings.json and, for OS-level coverage,
.gitignore:21:coverage.out
.gitignore:22:coverage.html
.gitignore:32:coverage/
docs/requirements.md:95:| R40 | NF | Modüler yapı ve kod kalitesi | (a) Backend paketleri sorumluluğa göre ayrık, bağımlılık yönü README'de; (b) `make lint` 0 hata (Go ve frontend lint/tip kontrolü); (c) çekirdek paketlerde (segment, şablon/limit, gönderim, LLM ayrıştırma) satır kapsamı ≥ %70 | B §Proje yapısı; C §Değerlendirme (Test ve kod kalitesi %15) | ◐ | MVP | kısmi |
docs/requirements.md:465:  - Gereksinimler: R14c, R15a–c, R16c (çökme), R17f (worker düzeyinde bağlantı hatası), R17g (head-of-line testi), R20d (yığın testi), R22 (`/metrics`), R26f, R28d, R32a (gecikme ve token testi), R35, R37, R38b (log alanları testi), R40c, R45.
web/.dockerignore:5:coverage
web/eslint.config.js:5:  { ignores: ['dist/**', 'coverage/**', 'node_modules/**'] },
web/package-lock.json:3991:        "@vitest/coverage-istanbul": "5.1.2",
web/package-lock.json:3992:        "@vitest/coverage-v8": "5.1.2",
web/package-lock.json:4017:        "@vitest/coverage-istanbul": {
web/package-lock.json:4020:        "@vitest/coverage-v8": {
```

### Araç çağrısı: Grep

```
{
 "pattern": "cover",
 "path": "~/Desktop/case_study_claude/Makefile",
 "output_mode": "content"
}
```

#### Araç sonucu

```
No matches found
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/policy/scenarios_test.go"
}
```

#### Araç sonucu

```
1	package policy_test
2	
3	import (
4		"go/ast"
5		"go/parser"
6		"go/token"
7		"io/fs"
8		"path/filepath"
9		"regexp"
10		"slices"
11		"strconv"
12		"strings"
13		"testing"
14	)
15	
16	var (
17		scenarioRow   = regexp.MustCompile(`(?m)^\| (S\d+) \|`)
18		scenarioLabel = regexp.MustCompile(`^((?:[A-Z]\d+[a-z]?(?:[–-][A-Z]?\d+)?, )*[A-Z]\d+[a-z]?(?:[–-][A-Z]?\d+)?):`)
19		scenarioRange = regexp.MustCompile(`^S(\d+)(?:[–-]S?(\d+))?$`)
20	)
21	
22	// scenarioTags reads the ids a test claims: the list before the first colon
23	// of its doc comment ("S12–S14, R35b: …"); ranges are expanded.
24	func scenarioTags(doc string) []string {
25		m := scenarioLabel.FindStringSubmatch(doc)
26		if m == nil {
27			return nil
28		}
29		var out []string
30		for _, part := range strings.Split(m[1], ", ") {
31			r := scenarioRange.FindStringSubmatch(part)
32			if r == nil {
33				continue
34			}
35			from, _ := strconv.Atoi(r[1])
36			to := from
37			if r[2] != "" {
38				to, _ = strconv.Atoi(r[2])
39			}
40			for i := from; i <= to; i++ {
41				out = append(out, "S"+strconv.Itoa(i))
42			}
43		}
44		return out
45	}
46	
47	// R45, docs/architecture.md §10: every loss and duplicate-send scenario has
48	// at least one test. A test claims a scenario with its id in the doc comment
49	// of the test function, in the label before the first colon
50	// ("// S13, R35c: …"); the test name itself tells the scenario in words.
51	func TestEveryScenarioHasATest(t *testing.T) {
52		doc := readFile(t, "docs/architecture.md")
53		start := strings.Index(doc, "## 10.")
54		if start < 0 {
55			t.Fatal("docs/architecture.md has no section 10")
56		}
57		section := doc[start:]
58		if end := strings.Index(section, "### Karşılanmayan"); end > 0 {
59			section = section[:end]
60		}
61		var want []string
62		for _, m := range scenarioRow.FindAllStringSubmatch(section, -1) {
63			want = append(want, m[1])
64		}
65		if len(want) < 39 {
66			t.Fatalf("found %d scenarios in §10, want S1–S39", len(want))
67		}
68	
69		tagged := map[string][]string{}
70		root := filepath.Join(repoRoot(t), "backend", "internal")
71		fset := token.NewFileSet()
72		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
73			if err != nil || d.IsDir() || !strings.HasSuffix(path, "_test.go") {
74				return err
75			}
76			f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
77			if err != nil {
78				return err
79			}
80			for _, decl := range f.Decls {
81				fn, ok := decl.(*ast.FuncDecl)
82				if !ok || fn.Doc == nil || !strings.HasPrefix(fn.Name.Name, "Test") {
83					continue
84				}
85				for _, id := range scenarioTags(fn.Doc.Text()) {
86					tagged[id] = append(tagged[id], fn.Name.Name)
87				}
88			}
89			return nil
90		})
91		if err != nil {
92			t.Fatal(err)
93		}
94		var missing []string
95		for _, id := range want {
96			if len(tagged[id]) == 0 {
97				missing = append(missing, id)
98			}
99		}
100		slices.Sort(missing)
101		if len(missing) > 0 {
102			t.Errorf("scenarios without a tagged test (%d): %s", len(missing), strings.Join(missing, ", "))
103		}
104	}
105	
106	// The label parser: a list before the colon, ranges included; ids in the
107	// prose do not count.
108	func TestScenarioTagsAreReadFromTheLabel(t *testing.T) {
109		cases := map[string]string{
110			"S13, R35c: the worker dies":            "S13",
111			"R35c, S12–S14, S38: crash and restart": "S12 S13 S14 S38",
112			"D4, S23, S28: ambiguous answers":       "S23 S28",
113			"Unlike S13 this one is fine.":          "",
114			"R22c: counters, see S13 for crashes":   "",
115		}
116		for doc, want := range cases {
117			if got := strings.Join(scenarioTags(doc), " "); got != want {
118				t.Errorf("%q: %q, want %q", doc, got, want)
119			}
120		}
121	}
122	
```

### Araç çağrısı: Grep

```
{
 "pattern": "^## 10\\.|^### |^\\| S\\d+ \\|",
 "path": "~/Desktop/case_study_claude/docs/architecture.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
225:### 4.1 İlişkiler
328:### 4.2 Tablolar
366:### 4.3 Tekil kısıtlar ve indeksler
395:### 4.4 Sürüm ve eşzamanlılık alanları
526:### 7.1 Kullanıcı girdisi (tarayıcı → web → api)
540:### 7.2 LLM sınırı (api ↔ LLM)
554:### 7.3 Secret'lar
569:### 7.4 Ağ, veritabanı ve servis sınırları
635:## 10. Teslim garantileri: kayıp ve çift gönderim senaryoları
652:| S1 | "Gönder" çift tıklanır ya da istek ağda tekrarlanır (aynı `Idempotency-Key`) | Çift | İkinci istek ilkinin commit'ini bekler, aynı 202'yi döner (D13) | Tek gönderim |
653:| S2 | Gönder farklı anahtarla ya da iki sekmeden aynı anda gelir | Çift | `approved → sending` geçişi yalnızca bir kez başarılı olur, diğeri 409 alır (D8) | Tek gönderim |
654:| S3 | Kitle oluşturma iki kez çalışır (varsayımsal) | Çift | Tekil kısıtlar + `ON CONFLICT DO NOTHING` (D3) | Satır çoğalmaz |
655:| S4 | Aynı kampanya iki kez ya da aynı anda onaylanır | — (onay mesaj göndermez) | `draft → approved` bir kez olur; ikinci istek 409 alır ya da ilk yanıt tekrarlanır | Tek onay |
656:| S5 | A sekmesi onaylar, B sekmesi düzenler (ve yeniden onaylayabilir), A eski sayfadan gönderir | Onaylanmamış içerik gider | Her değişiklik `campaigns.version`'ı artırır ve kampanyayı `draft`'a döndürür. Gönder isteği onaylanan sürümü taşır, CAS bu sürümle yapılır; B yeniden onaylamış olsa da A'nın isteği 409 alır (D8, D13) | A'nın isteği gönderim yapmaz |
657:| S6 | B düzenlerken A eski sürümü onaylar | Onaylanmamış içerik gider | Onay isteği kampanya sürümünü taşır; sürüm koşulu zorunludur, uyuşmazsa 409 (D8, D13) | Onay olmaz |
658:| S7 | İki sekmede aynı içerik düzenlenir | Bir düzenleme sessizce ezilir | `If-Match`: eski sürümle kayıt 409 alır. Arayüzün "Tekrar dene"si güncel kampanyayı gösterir ve eski değerleri tutan düzeltme formunu kapatır; eski değerler yeni sürümle yeniden gönderilemez (D13) | Ezilme olmaz |
659:| S8 | Gönderim başladıktan sonra düzenleme | Mesajlarda karışık içerik | Düzenleme 409 alır; mesajlar değişmez sürümden render edilir (R13b) | İçerik sabit |
660:| S9 | API gönder transaction'ının ortasında, ya da worker genişletmenin ortasında çöker | Kayıp / çift | Durum geçişi, dondurulan kitle ve idempotency kaydı aynı transaction'da; istemci aynı anahtarla tekrar dener. Genişletme kampanya başına tek transaction'dır; yarıda kalırsa geri alınır, `expanded_at` boş kalır ve başka bir worker baştan yapar | Tutarlı |
661:| S10 | Tamamlanmış kampanya yeniden gönderilmek istenir | Çift | `completed` durumundan çıkış yok; 409 | Gönderim olmaz |
662:| S11 | İki kullanıcı kaydı aynı telefonu ya da e-postayı paylaşır | Çift | (kampanya, kanal, normalize adres) tekil kısıtı (D3, Y8) | Adrese tek mesaj |
668:| S12 | Worker mesajı kiralar, HTTP isteğini göndermeden ölür | Kayıp | Kira 30 sn'de dolar, mesaj yeniden kiralanır (D1) | Gecikmeyle gider |
669:| S13 | Worker isteği gönderir, yanıt gelmeden ölür | Çift | Mesaj yeniden kiralanır (`crash_count` artar); aynı anahtar ve aynı baytlarla gönderilir; mock ilk kabulü tekrarlar (D3) | Tek kabul, `sent` (yalnızca idempotent sağlayıcıyla, K8) |
670:| S14 | Worker yanıtı alır, sonucu yazmadan ölür | Çift | S13 ile aynı | Tek kabul (yalnızca idempotent sağlayıcıyla, K8) |
671:| S15 | Takılan ("zombi") worker uyanıp eski sonucu yazar | Yanlış durum / çift sayım | Yazım kira token'ına bağlı: eski token hiçbir satırı güncellemez, sonuç atılır; metrikler (Faz 5) commit'ten sonra artacak (D1, D12) | Durum bozulmaz |
672:| S16 | Zombi worker ile yeni worker aynı mesajı aynı anda gönderir | Çift | Mock anahtarı alır almaz ayırtır; ikinci istek 409 ("işleniyor") ya da ilk kabulün tekrarını alır (D3) | Tek kabul (yalnızca idempotent sağlayıcıyla, K8) |
673:| S17 | İki worker aynı mesajı kiralamaya çalışır | Çift | Tek `UPDATE … FOR UPDATE SKIP LOCKED` (D1) | Yalnızca biri alır |
674:| S18 | Sağlayıcı 30 sn'lik kiradan uzun süre yanıt vermez | Çift | HTTP zaman aşımı (5 sn) kiradan kısa; kira dolup başka bir worker mesajı alsa bile aynı anahtarı kullanır | Tek kabul (yalnızca idempotent sağlayıcıyla, K8) |
675:| S19 | SIGTERM (deploy, `docker compose restart`) | Kayıp | Yeni kiralama durur, gönderilmemiş kiralar bırakılır, uçuştaki istekler en fazla 10 sn içinde biter; bitmezse kira dolar (R35a) | Kayıp olmaz |
676:| S20 | Kiralama transaction'ı commit'ten önce ölür | Kayıp | Transaction geri alınır, mesaj `pending` kalır | Kayıp olmaz |
677:| S21 | Retry'da içerik farklı render edilir (ör. abonelikten çıkma token'ı yeniden üretilir) | Kayıp (mock 422 döner) | Render değişmez sürüm ve anlık görüntüden bir kez yapılıp saklanır; token mesaj kimliğinden HMAC ile türetilir (D3, D15). Yine de olursa `failed(payload_mismatch)` olur; dashboard'un başarısızlık nedenlerinde görünür (D4) | Aynı baytlar |
678:| S22 | Worker slot ayırtıp çöker | — | Slot boşa gider; mesaj kira dolunca yeniden kiralanır (D2) | Yalnızca verim düşer |
679:| S37 | Slot beklemesi kiradan uzun sürer (çok worker, büyük parti) | Çift | Slotun zamanı kiranın bitişinden sonraysa worker mesajı bırakır (D2) | Mesaj tek worker'da işlenir |
680:| S38 | Mesajla ilgisiz bir çökme döngüsü (OOM, yanlış ayar) | Kayıp | Yalnızca kirası dolan mesaj yeniden kiralanınca `crash_count` artar; normal kiralama, retry ve temiz bırakma saymaz. Çökme sağlayıcı deneme sayısını artırmaz (D1) | Sınırlı: yalnızca çökme anında kiralı olan mesajlar sayaç alır; art arda 5 çökme yaşayan mesaj belirsiz sonuç kuralına girer (D4) |
681:| S39 | Mesaj satırı yeniden oluşturulur (ör. ileride eklenecek bir "yeniden gönder" özelliği) | Çift | Mesaj kimliği (kampanya, kanal, alıcı) üzerinden UUIDv5; abonelikten çıkma token'ı mesaj kimliğinden HMAC. Anahtar da baytlar da değişmez; mock ilk kabulü tekrarlar (D3, D15) | Tek kabul (yalnızca idempotent sağlayıcıyla, K8) |
687:| S23 | Sağlayıcı mesajı kabul eder ama yanıt zaman aşımına uğrar | Çift | Aynı anahtarla retry → ilk kabulün tekrarı → `sent` (D3) | Tek kabul (yalnızca idempotent sağlayıcıyla, K8) |
688:| S24 | Kabulden önce 5xx | Kayıp | Geçici hata sayılır, backoff ile yeniden denenir (D4) | Gider |
689:| S25 | 429 | Kayıp | `Retry-After`'a uyulur, retry de slot alır; toplam bekleme en fazla 5 dk. Kendi hızımız 90/sn olduğu için sağlayıcının 100/sn sınırından gelen 429 beklenmez (D2, D4). | Gider |
690:| S26 | Bağlantı reddedilir (sağlayıcı kapalı) | Kayıp | İstek hiç gitmediği için güvenle tekrar denenir. Bağlantı hatası da deneme sayılır, backoff büyür; ilk hatadan son denemeye 50–75 sn (D4) | 30 sn'lik kesintide gider |
691:| S27 | 400/422 kalıcı hata | — | `failed(rejected)`; tekrar denenmez. Aynı anahtara farklı içerik 422'si ayrı tutulur: `failed(payload_mismatch)` (D4) | Gönderilmez, dashboard'da görünür |
692:| S28 | Denemeler tükenir ve en az biri belirsizdi (ya da mesaj kiradayken çöktü) | Kayıp / çift | Belirsiz sonuç kuralı (D4): anahtar sağlayıcıda sorgulanır. Kabul edilmişse `sent`; kayıt yoksa `failed(exhausted)`; sorgu başarısızsa ya da sonuç belirlenemiyorsa `failed(outcome_unknown)` | Belirsizlik görünür |
693:| S29 | mock-provider yeniden başlar | Çift | Anahtar deposu Postgres'te, kalıcı (D3) | Tekilleştirme sürer |
694:| S30 | mock-provider anahtarı ayırttıktan sonra, kabulü yazmadan çöker ya da takılır | Kayıp / çift | "İşleniyor" rezervasyonu 30 sn'de düşer; mesaj kabul edilmemiş sayılır ve aynı anahtarla yeniden denenir. Kabul yazımı rezervasyon token'ıyla korunur: geç kalan ilk istek kabul yazamaz, 409 alır (D3) | Gider, tek kabul |
700:| S31 | Postgres kısa süre erişilemez | Kayıp / çift | API `/readyz`'de 503 döner; worker sonucu kira bitene kadar yazmayı dener; olmazsa mesaj yeniden kiralanır ve aynı anahtarla gönderilir (R35e) | Tutarlı (çift gönderime karşı yalnızca idempotent sağlayıcıyla, K8) |
701:| S32 | API, gönderim sürerken yeniden başlar | — | Dağıtım worker'da yapılır, API'ye bağlı değil | Etkisiz |
702:| S33 | `migrate-seed` her `up`'ta yeniden çalışır | Çift | Seed idempotent; zaman kaydırma yalnızca `user_events.occurred_at`, `users.created_at` ve `seed_meta.anchor_at`'i değiştirir, mesajlara ve dondurulan kitlelere dokunmaz (D11, D24) | Etkisiz |
703:| S34 | Host saatleri birbirinden farklı | Kayıp / çift | Zamanlama, kira ve slotlar DB saatiyle, tek kaynaktan (`app_now()`) hesaplanır (D9) | Etkisiz |
704:| S35 | Tarayıcı yenilenir ya da SSE bağlantısı kopar | — | Gönderim sunucu tarafında sürer; SSE yeniden bağlanır (D7) | Etkisiz |
705:| S36 | İzin onaydan sonra kaldırılır | Yanlış alıcı | İzin gönderim anında yeniden kontrol edilir → `skipped(no_consent)` (R6c) | Gitmez |
707:### Karşılanmayan ve açık noktalar
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/docs/architecture.md",
 "offset": 635,
 "limit": 20
}
```

#### Araç sonucu

```
635	## 10. Teslim garantileri: kayıp ve çift gönderim senaryoları
636	
637	Bir kampanya içinde mesajın kaybolmasına ya da iki kez gitmesine karşı dört katman var:
638	
639	1. Veritabanındaki tekil kısıtlar.
640	2. Durum geçişlerinin yalnızca beklenen durumdan yapılması (CAS).
641	3. Worker'ın sonucu yalnızca kirası hâlâ kendisindeyse yazabilmesi (kira token'ı).
642	4. Sağlayıcının aynı anahtar ve aynı içerikle gelen mesajı ikinci kez kabul etmemesi.
643	
644	Her senaryo R45 kapsamında en az bir testle doğrulanır. Test adı senaryoyu sözle anlatır; S kimliği test fonksiyonunun yorumundaki etikette durur (`// S13, R16c: …`). `TestEveryScenarioHasATest` bu bölümdeki her kimliğin etiketli bir testi olduğunu doğrular. Çökme ve kesinti senaryoları gerçek bağlantı kesmesiyle sınanır (D26).
645	
646	Dördüncü katman bizim yazdığımız ve sistemle aynı Postgres'i paylaşan mock-provider'dır. Çift gönderimi yalnızca bu katmanın önlediği satırlar "yalnızca idempotent sağlayıcıyla" notunu taşır (K8). Tablolar 2026-11-29'daki bağımsız tasarım incelemesinden sonra güncellendi (DECISIONS.md, B1–B15).
647	
648	**Onay ve gönderim**
649	
650	| ID | Senaryo | Risk | Neyle karşılanıyor | Sonuç |
651	|---|---|---|---|---|
652	| S1 | "Gönder" çift tıklanır ya da istek ağda tekrarlanır (aynı `Idempotency-Key`) | Çift | İkinci istek ilkinin commit'ini bekler, aynı 202'yi döner (D13) | Tek gönderim |
653	| S2 | Gönder farklı anahtarla ya da iki sekmeden aynı anda gelir | Çift | `approved → sending` geçişi yalnızca bir kez başarılı olur, diğeri 409 alır (D8) | Tek gönderim |
654	| S3 | Kitle oluşturma iki kez çalışır (varsayımsal) | Çift | Tekil kısıtlar + `ON CONFLICT DO NOTHING` (D3) | Satır çoğalmaz |
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/docs/architecture.md",
 "offset": 705,
 "limit": 30
}
```

#### Araç sonucu

```
705	| S36 | İzin onaydan sonra kaldırılır | Yanlış alıcı | İzin gönderim anında yeniden kontrol edilir → `skipped(no_consent)` (R6c) | Gitmez |
706	
707	### Karşılanmayan ve açık noktalar
708	
709	| ID | Nokta | Etki | Durum |
710	|---|---|---|---|
711	| K1 | Sağlayıcı 429'da çok büyük bir `Retry-After` dönerse mesaj sınırsız bekler | Kampanya saatlerce bitmez | Düzeltildi (D4): `Retry-After`'a uyulur; ilk denemeden itibaren toplam bekleme 5 dk'yı aşacaksa mesaj `failed(exhausted)` olur |
712	| K2 | mock-provider anahtarı ayırtıp kabulü yazmadan çökerse anahtar her denemede 409 alır | Denemeler 409'la tükenir; anahtar sorgusu "işleniyor" döner ve mesaj teslim edilmeden `failed(outcome_unknown)` olur (belirsiz sonuç kuralı, D4) | Düzeltildi (D3): rezervasyon 30 sn'de düşer; geç kalan kabul rezervasyon token'ıyla engellenir (S30) |
713	| K3 | Slot beklemesi kiradan uzun sürerse mesaj iki worker'da işlenir | Çift gönderimi yalnızca sağlayıcının tekilleştirmesi önler | Düzeltildi (D2): slot kiranın bitişinden sonraya düşerse mesaj bırakılır (S37) |
714	| K4 | Deneme sayısı kiralamada artıyor; mesajla ilgisiz bir çökme döngüsü masum mesajları `failed` yapar | Görünür kayıp | Düzeltildi (D1). İlk düzeltmedeki kiralama sayacı retry'ları ve temiz bırakmaları da sayıyordu (B1). Şimdi `attempts` her sınıflandırılmış sonuçta, `crash_count` yalnızca kirası dolan mesajda artar (S38) |
715	| K5 | Mesaj UUID'si rastgele; satır yeniden oluşturulursa yeni anahtar doğar | İleride eklenecek bir "yeniden gönder" özelliğinde çift gönderim | Düzeltildi (D3): mesaj kimliği deterministik, UUIDv5 (S39) |
716	| K6 | Kampanyalar arası tekrar yok (Y8); farklı anahtarla iki kez oluşturulan kampanya da buna dahil | Aynı içerik aynı kişiye iki kez gidebilir | Bilinçli kapsam; README'ye |
717	| K7 | Yaklaşık 50 sn'yi aşan sağlayıcı kesintisi (retry ufku 50–75 sn) | Mesajlar `failed(exhausted)` olur, kendiliğinden yeniden kuyruğa girmez | Bilinçli sınır; README'ye |
718	| K8 | Gerçek sağlayıcı idempotency desteklemezse | Zaman aşımından sonra yapılan retry çift gönderebilir | Bilinçli kapsam (gerçek sağlayıcı yok; yol D3/D4'te yazılı); README'ye |
719	| K9 | Ortam varsayımları: izin kontrolü ile gönderim arasındaki kısa yarış (slot beklemesi kadar; normalde 1 sn'nin altında, en fazla kira süresi); Postgres'te `fsync` ve `synchronous_commit` açık; operatör tarafında çift teslim; aynı kişinin farklı adresleri | Kontrol dışı ya da varsayıma bağlı | README'ye |
720	
721	K6–K9, README'nin son hâline (Faz 6) "Bilinen sınırlamalar" bölümü olarak taşınacak; bugünkü README bu bölümü henüz içermiyor.
722	
```

### Araç çağrısı: Grep

```
{
 "pattern": "^func Test|^// ",
 "path": "~/Desktop/case_study_claude/backend/internal/api/schedule_test.go",
 "output_mode": "content"
}
```

#### Araç sonucu

```
15:// Scheduled send (D28): an approved campaign can be planned for a later
16:// moment instead of being sent at once, and cancelled until that moment.
23:// unschedule cancels the plan the person saw: its send_at goes along.
29:// plannedAt is the send_at of the campaign's plan as the server keeps it.
39:// approved gives a new campaign the sample audience, a content and the
40:// approval: version 3, status approved.
50:// dbNow is the database clock (clock.app_now), the clock the plan is on.
78:// audience is the frozen list of a channel: its people, or nil.
89:// D28, R14a: planning keeps the approval, shows the estimated reach of now
90:// and the planned moment; the list shows it too.
91:func TestScheduleAnApprovedCampaign(t *testing.T) {
121:// D28: a moment in the past (or under a minute away) or more than 30 days
122:// ahead is refused; only an approved campaign can be planned.
123:func TestScheduleRefusesThePastAndTheFarFuture(t *testing.T) {
137:// D28, D13: a planned campaign is not edited or sent at once; the plan is
138:// cancelled first. Cancelling returns it to approved, and then an edit drops
139:// the approval as before.
140:func TestAScheduledCampaignCannotBeEdited(t *testing.T) {
171:// D28, Y5, R6c: the audience is decided when the send starts, not when it
172:// was planned: someone who bought in between ("son 30 günde satın alma
173:// yok") gets no reminder.
174:func TestTheAudienceIsDecidedWhenTheSendStarts(t *testing.T) {
208:// D28, D9: the plan is in the database. A moment that passed while nothing
209:// ran is started when the worker is back, and the delay is visible:
210:// send_started_at against send_at.
211:func TestAPlanThatPassedStartsLateAndSaysSo(t *testing.T) {
232:// D28, R15b, Y10: with several workers the plan starts once.
233:func TestAScheduledCampaignStartsOnce(t *testing.T) {
269:// D28, D8: a cancel and the start at the same moment: exactly one of them
270:// happens, never both, never neither.
271:func TestCancelAndStartAtTheSameMomentHaveOneWinner(t *testing.T) {
308:// D28, R4e: when nobody can be reached any more at the planned moment the
309:// send does not start; the campaign returns to approved and says why.
310:func TestAPlanWithNobodyLeftDoesNotStart(t *testing.T) {
336:// D28, review #1: a plan that did not start leaves no trace on a later send
337:// at once or an edit: no false delay on the dashboard, no old failure note.
338:func TestAFailedPlanDoesNotFollowTheCampaign(t *testing.T) {
371:// D28, D13, review #2: a cancel from a stale tab does not cancel a plan made
372:// since in another tab: the cancel names the plan it saw.
373:func TestAStaleCancelDoesNotCancelANewerPlan(t *testing.T) {
396:// D28, R33d, review #4: a plan is not made while a generation holds the
397:// campaign: its result would be refused afterwards.
398:func TestNoPlanWhileGenerating(t *testing.T) {
409:// D28, review #5: a plan that fails to start does not hold back the plans
410:// after it; its error names the campaign.
411:func TestABrokenPlanDoesNotStopTheOthers(t *testing.T) {
437:// D13, R33a: planning is idempotent like approval: the same key and body
438:// get the same answer, the same key with another body is refused.
439:func TestScheduleReplaysTheSameRequest(t *testing.T) {
459:// Audit, group 1: plans that keep failing do not hold back the ones behind
460:// them, even more than one batch of them: a failing plan waits before it
461:// is tried again (campaign.Backoff), and the others get their turn.
462:func TestFailingPlansDoNotStarveTheOthers(t *testing.T) {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/api/schedule_test.go",
 "offset": 89,
 "limit": 180
}
```

#### Araç sonucu

```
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
```

### Araç çağrısı: Grep

```
{
 "pattern": "^func Test|^// ",
 "path": "~/Desktop/case_study_claude/backend/internal/worker/languages_test.go",
 "output_mode": "content"
}
```

#### Araç sonucu

```
14:// D30, R54: an English-speaking recipient gets the English set, everyone
15:// else the Turkish one; the choice is recorded on the message and the
16:// rendered text, system lines included, is in that language.
17:func TestEnglishRecipientsGetTheEnglishSet(t *testing.T) {
90:// D30, R53: with an A/B test in both languages each recipient gets the set
91:// of their language and bucket, the same one on both channels; both arms
92:// get messages, and the live status counts each arm as the database does.
93:func TestABSplitsEachLanguage(t *testing.T) {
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
 "pattern": "^func Test|^// ",
 "path": "~/Desktop/case_study_claude/backend/internal/api/languages_test.go",
 "output_mode": "content"
}
```

#### Araç sonucu

```
13:// D30, R54: content per user language.
28:// english gives a new campaign the English language and the sample audience
29:// by hand: version 3.
48:// The option is a list of languages; Turkish is always in it, an unknown
49:// language is refused.
50:func TestContentLanguagesOption(t *testing.T) {
65:// The English set is checked like the Turkish one, an issue names it, and
66:// approval waits for it.
67:func TestTheEnglishSetIsCheckedAndRequired(t *testing.T) {
100:// R10f, R54: the preview of an English recipient is the English set with
101:// the English fallbacks and system lines.
102:func TestPreviewInTheRecipientsLanguage(t *testing.T) {
134:// R7, R54: the model writes every set the campaign asks for, and the stream
135:// carries each set's fields.
136:func TestGenerateWritesTheEnglishSet(t *testing.T) {
164:// Review V1 #7, #13: the database takes only the canonical language lists
165:// and only complete text sets.
166:func TestTheDatabaseRefusesBadLanguagesAndSets(t *testing.T) {
182:// D30, R53: an A/B test asks for a second set per language; approval waits
183:// for it, the model writes it, and it differs from the first.
184:func TestABTestOption(t *testing.T) {
219:// Review V2 #2: the preview tells the arm the send gives: for recipients of
220:// an A/B campaign, the preview's set equals the set computed in SQL as the
221:// expansion computes it.
222:func TestPreviewTellsTheABArm(t *testing.T) {
271:// Review V2 #7: turning the A/B test on is an edit (approval drops); a B set
272:// the campaign does not use is refused.
273:func TestABTestIsAnEdit(t *testing.T) {
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/dispatch/enqueue.go",
 "offset": 50,
 "limit": 40
}
```

#### Araç sonucu

```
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

### Araç çağrısı: Glob

```
{
 "pattern": "{backend/go.mod,web/package.json,web/e2e/package.json}",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
backend/go.mod
web/e2e/package.json
web/package.json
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
9		github.com/prometheus/client_golang v1.23.2
10		github.com/santhosh-tekuri/jsonschema/v6 v6.0.3
11		go.yaml.in/yaml/v3 v3.0.6
12		golang.org/x/text v0.44.0
13	)
14	
15	require (
16		github.com/bahlo/generic-list-go v0.2.0 // indirect
17		github.com/beorn7/perks v1.0.1 // indirect
18		github.com/buger/jsonparser v1.1.2 // indirect
19		github.com/cespare/xxhash/v2 v2.3.0 // indirect
20		github.com/go-logr/logr v1.4.4 // indirect
21		github.com/go-logr/stdr v1.2.2 // indirect
22		github.com/invopop/jsonschema v0.14.0 // indirect
23		github.com/jackc/pgpassfile v1.0.0 // indirect
24		github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
25		github.com/jackc/puddle/v2 v2.2.3 // indirect
26		github.com/kr/text v0.2.0 // indirect
27		github.com/mfridman/interpolate v0.2.0 // indirect
28		github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822 // indirect
29		github.com/pb33f/ordered-map/v2 v2.3.1 // indirect
30		github.com/prometheus/client_model v0.6.2 // indirect
31		github.com/prometheus/common v0.66.1 // indirect
32		github.com/prometheus/procfs v0.23.0 // indirect
33		github.com/standard-webhooks/standard-webhooks/libraries v0.0.1 // indirect
34		github.com/tidwall/gjson v1.18.0 // indirect
35		github.com/tidwall/match v1.1.1 // indirect
36		github.com/tidwall/pretty v1.2.1 // indirect
37		github.com/tidwall/sjson v1.2.5 // indirect
38		go.opentelemetry.io/auto/sdk v1.2.1 // indirect
39		go.opentelemetry.io/otel v1.47.0 // indirect
40		go.opentelemetry.io/otel/log v1.47.0 // indirect
41		go.opentelemetry.io/otel/metric v1.47.0 // indirect
42		go.opentelemetry.io/otel/trace v1.47.0 // indirect
43		go.uber.org/multierr v1.11.0 // indirect
44		go.yaml.in/yaml/v2 v2.4.2 // indirect
45		go.yaml.in/yaml/v4 v4.0.0-rc.2 // indirect
46		golang.org/x/sync v0.25.0 // indirect
47		golang.org/x/sys v0.50.0 // indirect
48		google.golang.org/protobuf v1.36.12 // indirect
49	)
50	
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
16	    "@fontsource/inter": "5.3.0",
17	    "pinia": "4.1.0",
18	    "vue": "3.5.46",
19	    "vue-router": "5.5.3"
20	  },
21	  "devDependencies": {
22	    "@types/node": "26.6.11",
23	    "@vitejs/plugin-vue": "6.0.11",
24	    "@vue/eslint-config-typescript": "14.9.0",
25	    "@vue/test-utils": "2.6.0",
26	    "eslint": "10.16.0",
27	    "eslint-plugin-vue": "10.12.1",
28	    "jsdom": "31.0.1",
29	    "typescript": "6.0.3",
30	    "typescript-eslint": "8.74.0",
31	    "vite": "8.4.0",
32	    "vitest": "5.1.2",
33	    "vue-tsc": "3.3.14"
34	  }
35	}
36	
```

### Araç çağrısı: Grep

```
{
 "pattern": "openai|langchain|R61",
 "path": "~/Desktop/case_study_claude/backend/internal/policy",
 "output_mode": "content",
 "-i": true
}
```

#### Araç sonucu

```
backend/internal/policy/stack_test.go:11:// R61: the backend is a Go module, the frontend a Vue project, and the only
backend/internal/policy/stack_test.go:18:	llmSDKs := []string{"openai", "langchain", "generative-ai", "genai", "mistral", "cohere", "ollama", "llama", "bedrock", "vertexai"}
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/backend/internal/policy/stack_test.go"
}
```

#### Araç sonucu

```
1	package policy_test
2	
3	import (
4		"encoding/json"
5		"os"
6		"path/filepath"
7		"strings"
8		"testing"
9	)
10	
11	// R61: the backend is a Go module, the frontend a Vue project, and the only
12	// LLM SDK anywhere is Anthropic's.
13	func TestOnlyTheAnthropicSDKIsAnLLMClient(t *testing.T) {
14		gomod := readFile(t, "backend/go.mod")
15		if !strings.HasPrefix(gomod, "module scc") || !strings.Contains(gomod, "github.com/anthropics/anthropic-sdk-go") {
16			t.Fatal("backend/go.mod is not the scc module with the Anthropic SDK")
17		}
18		llmSDKs := []string{"openai", "langchain", "generative-ai", "genai", "mistral", "cohere", "ollama", "llama", "bedrock", "vertexai"}
19		for _, l := range strings.Split(gomod, "\n") {
20			for _, sdk := range llmSDKs {
21				if strings.Contains(l, sdk) {
22					t.Errorf("backend/go.mod: another LLM SDK: %s", strings.TrimSpace(l))
23				}
24			}
25		}
26	
27		raw, err := os.ReadFile(filepath.Join(repoRoot(t), "web", "package.json"))
28		if err != nil {
29			t.Fatal(err)
30		}
31		var pkg struct {
32			Dependencies, DevDependencies map[string]string
33		}
34		if err := json.Unmarshal(raw, &pkg); err != nil {
35			t.Fatal(err)
36		}
37		if _, ok := pkg.Dependencies["vue"]; !ok {
38			t.Error("the frontend is not a Vue project")
39		}
40		for _, deps := range []map[string]string{pkg.Dependencies, pkg.DevDependencies} {
41			for name := range deps {
42				for _, sdk := range append(llmSDKs, "anthropic") {
43					if strings.Contains(name, sdk) {
44						t.Errorf("web/package.json: an LLM SDK in the browser: %s", name)
45					}
46				}
47			}
48		}
49	}
50	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/__tests__/send-flow.spec.ts",
 "offset": 360,
 "limit": 130
}
```

#### Araç sonucu

```
360	    expect(points[2]![1]).toBeGreaterThan(points[1]![1]!)
361	    expect(card.find('[data-test="rate-limit"]').exists()).toBe(true)
362	    // Review #3: skipped messages show on the channel's own card.
363	    expect(card.find('[data-test="card-skipped"]').text()).toBe('15')
364	    expect(w.find('[data-test="sent-total"]').text()).toContain('1.700')
365	  })
366	
367	  // D30, R53: with more than one text set the dashboard counts each; the
368	  // winner cannot be named without opens or clicks, and it says so.
369	  it('shows the counters of each text set', async () => {
370	    FakeSource.all = []
371	    stub([sending])
372	    vi.stubGlobal('EventSource', FakeSource)
373	    const w = await render()
374	    const c = (sent: number) => ({ total: 100, pending: 100 - sent, in_flight: 0, retry: 0, sent, failed: 0, skipped: 0 })
375	    FakeSource.all.at(-1)?.emit(snapshot({ variants: { tr: c(40), tr_b: { ...c(38), total: 96, pending: 58 } } } as Partial<Snapshot>))
376	    await flushPromises()
377	    const v = w.find('[data-test="variants"]').text()
378	    expect(v).toContain('Türkçe A')
379	    expect(v).toContain('Türkçe B')
380	    expect(v).toContain('40')
381	    expect(v).toContain('38')
382	    expect(v).toContain('açılma')
383	    // The share is within the language: A and B of Turkish add up to 100.
384	    expect(v).toContain('%51')
385	    expect(v).toContain('%49')
386	  })
387	
388	  it('does not speak of an A/B test when the sets are only languages', async () => {
389	    FakeSource.all = []
390	    stub([sending])
391	    vi.stubGlobal('EventSource', FakeSource)
392	    const w = await render()
393	    const c = (sent: number) => ({ total: 100, pending: 100 - sent, in_flight: 0, retry: 0, sent, failed: 0, skipped: 0 })
394	    FakeSource.all.at(-1)?.emit(snapshot({ variants: { tr: c(40), en: c(10) } } as Partial<Snapshot>))
395	    await flushPromises()
396	    expect(w.find('[data-test="variants"]').exists()).toBe(true)
397	    expect(w.find('[data-test="ab-note"]').exists()).toBe(false)
398	  })
399	
400	  // D29: once the send has started, the dashboard comes first and the
401	  // setup (brief, audience, content) folds into a summary.
402	  it('puts the dashboard first and folds the setup', async () => {
403	    FakeSource.all = []
404	    stub([sending])
405	    vi.stubGlobal('EventSource', FakeSource)
406	    const w = await render()
407	    const html = w.html()
408	    expect(html.indexOf('data-test="dashboard"')).toBeLessThan(html.indexOf('data-test="setup"'))
409	    expect(w.find('[data-test="setup"]').attributes('open')).toBeUndefined()
410	  })
411	
412	  // R14a, D24: right after the send the worker is still creating the
413	  // messages; the dashboard says so instead of showing empty counters.
414	  it('says when the messages are being queued', async () => {
415	    FakeSource.all = []
416	    stub([sending])
417	    vi.stubGlobal('EventSource', FakeSource)
418	    const w = await render()
419	    const source = FakeSource.all.at(-1)
420	    const empty = { total: 0, pending: 0, in_flight: 0, retry: 0, sent: 0, failed: 0, skipped: 0 }
421	    source?.emit(snapshot({ expanding: true, totals: empty, channels: {}, failure_reasons: {}, skip_reasons: {}, progress: 0 }))
422	    await flushPromises()
423	    expect(w.find('[data-test="expanding"]').text()).toContain('kuyruğa alınıyor')
424	    expect(w.find('[data-test="row-sms"]').exists()).toBe(false)
425	    expect(w.find('[data-test="progress"]').exists()).toBe(false)
426	    source?.emit(snapshot({ seq: 2, expanding: false }))
427	    await flushPromises()
428	    expect(w.find('[data-test="expanding"]').exists()).toBe(false)
429	    expect(w.find('[data-test="row-sms"]').text()).toContain('1607')
430	  })
431	
432	  // R20c: every row adds up to its total, and every number lands in its
433	  // own column (the fixture's numbers differ per column).
434	  it('computes rows that add up', () => {
435	    const rows = dashboardRows(snapshot() as Snapshot)
436	    for (const r of rows) {
437	      expect(r.pending + r.inFlight + r.retry + r.sent + r.failed + r.skipped).toBe(r.total)
438	    }
439	    expect(rows.map((r) => r.name)).toEqual(['sms', 'email', 'total'])
440	    const counts = (r: (typeof rows)[number]) => [r.total, r.pending, r.inFlight, r.retry, r.sent, r.failed, r.skipped]
441	    expect(counts(rows[0])).toEqual([1607, 700, 60, 20, 810, 2, 15])
442	    expect(counts(rows[1])).toEqual([1788, 800, 60, 20, 890, 3, 15])
443	    expect(counts(rows[2])).toEqual([3395, 1500, 120, 40, 1700, 5, 30])
444	    expect(rows[0].requestsPerSecond).toBeCloseTo(90)
445	    expect(rows[0].sentPerSecond).toBeCloseTo(82.4)
446	    expect(rows[2].requestsPerSecond).toBeCloseTo(179.8)
447	    expect(rows[2].sentPerSecond).toBeCloseTo(164)
448	  })
449	})
450	
451	describe('live connection', () => {
452	  // R20d, D7: after an error the connection comes back with a backoff of at
453	  // most 2 s, and the new stream's first snapshot is taken even though its
454	  // sequence starts over.
455	  it('reconnects and takes the new first snapshot', async () => {
456	    vi.useFakeTimers()
457	    const made: FakeSource[] = []
458	    const got: number[] = []
459	    const states: string[] = []
460	    const stop = watchCampaign(
461	      id,
462	      (s) => got.push(s.seq),
463	      (s) => states.push(s),
464	      (url) => {
465	        const f = new FakeSource(url)
466	        made.push(f)
467	        return f as unknown as EventSource
468	      },
469	    )
470	    made[0]?.emit(snapshot({ seq: 7 }))
471	    made[0]?.fail()
472	    expect(states.at(-1)).toBe('reconnecting')
473	    expect(made[0]?.closed).toBe(true)
474	    for (let i = 0; i < 4; i++) {
475	      vi.advanceTimersByTime(2000)
476	      made.at(-1)?.fail()
477	    }
478	    const before = made.length
479	    vi.advanceTimersByTime(2000)
480	    expect(made.length).toBe(before + 1)
481	    made.at(-1)?.emit(snapshot({ seq: 1 }))
482	    expect(got).toEqual([7, 1])
483	    expect(states.at(-1)).toBe('live')
484	    stop()
485	    expect(made.at(-1)?.closed).toBe(true)
486	  })
487	})
488	
```

### Araç çağrısı: Grep

```
{
 "pattern": "data-test=\"(load|loading|campaign-error|not-found)[^\"]*\"",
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
 "pattern": "ErrorBanner|Yükleniyor|yükleniyor",
 "path": "~/Desktop/case_study_claude/web/src/views/CampaignView.vue",
 "output_mode": "content"
}
```

#### Araç sonucu

```
12:import ErrorBanner from '../components/ErrorBanner.vue'
186:    <ErrorBanner
192:      Yükleniyor…
236:      <ErrorBanner
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/web/src/views/CampaignView.vue",
 "offset": 180,
 "limit": 20
}
```

#### Araç sonucu

```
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
```

### Araç çağrısı: Grep

```
{
 "pattern": "func (TestDockerignoresKeepEnvFilesOut|TestServeDrainsInFlightRequests|TestMetricsAreDocumented|TestCIWorkflow)\\(",
 "path": "~/Desktop/case_study_claude/backend",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/httpx/httpx_test.go:103:func TestServeDrainsInFlightRequests(t *testing.T) {
backend/internal/policy/ci_test.go:30:func TestCIWorkflow(t *testing.T) {
backend/internal/policy/dockerignore_test.go:11:func TestDockerignoresKeepEnvFilesOut(t *testing.T) {
backend/internal/policy/metrics_test.go:11:func TestMetricsAreDocumented(t *testing.T) {
```

### Araç çağrısı: Grep

```
{
 "pattern": "TestCI|func Test\\w*CI\\w*\\(|chaos|image-scan|e2e",
 "path": "~/Desktop/case_study_claude/backend/internal/policy",
 "output_mode": "content",
 "head_limit": 30
}
```

#### Araç sonucu

```
backend/internal/policy/ci_test.go:28:// chaos steps, the browser test and the secret scan on every push and pull request, with pinned actions, a read-only token
backend/internal/policy/ci_test.go:30:func TestCIWorkflow(t *testing.T) {
backend/internal/policy/ci_test.go:60:		"chaos":   {"make up", "make chaos"},
backend/internal/policy/ci_test.go:61:		"e2e":     {"make up", "make e2e"},
backend/internal/policy/ci_test.go:62:		"images":  {"make image-scan"},
backend/internal/policy/ci_test.go:106:	for _, st := range w.Jobs["e2e"].Steps {
backend/internal/policy/ci_test.go:107:		if strings.HasPrefix(st.Uses, "actions/upload-artifact@") && st.With["path"] == "e2e-artifacts" {
backend/internal/policy/ci_test.go:112:		t.Error("the e2e job does not upload e2e-artifacts")
backend/internal/policy/compose_test.go:88:	for file, user := range map[string]string{"backend/Dockerfile": "USER 65532:65532", "web/Dockerfile": "USER 101:101", "web/e2e/Dockerfile": "USER pwuser"} {
backend/internal/policy/dockerignore_test.go:15:		"web/e2e/.dockerignore":           {".env", ".env.*", "**/.env", "**/.env.*"},
backend/internal/policy/verify_test.go:21:	all := func(lint, test, stack, api, e2e string) map[string]string {
backend/internal/policy/verify_test.go:22:		return map[string]string{"lint": lint, "test": test, "stack": stack, "api-smoke": api, "e2e": e2e}
backend/internal/policy/verify_test.go:30:		e2e      string // scripts/e2e.sh: "" absent, "pass", "fail"
backend/internal/policy/verify_test.go:38:		{"API smoke test without the browser test", "", healthy, true, "", 0, all("PASS", "PASS", "PASS", "PASS", "NONE"), "lint test up", "no scripts/e2e.sh yet"},
backend/internal/policy/verify_test.go:39:		{"the browser test fails", "", healthy, true, "fail", 1, all("PASS", "PASS", "PASS", "PASS", "FAIL"), "lint test up", "log: .cache/verify/e2e.log"},
backend/internal/policy/verify_test.go:63:			switch c.e2e {
backend/internal/policy/verify_test.go:65:				write("scripts/e2e.sh", "echo 'e2e: passed'\n", 0o644)
backend/internal/policy/verify_test.go:67:				write("scripts/e2e.sh", "echo 'e2e: FAILED'; exit 1\n", 0o644)
backend/internal/policy/verify_test.go:127:			case c.e2e == "fail" && !strings.Contains(string(errText), "e2e: FAILED"):
```

### Araç çağrısı: Grep

```
{
 "pattern": "llm-calls|/metrics",
 "path": "~/Desktop/case_study_claude/docs/api.md",
 "output_mode": "content",
 "head_limit": 8
}
```

#### Araç sonucu

```
247:### `GET /api/campaigns/{id}/llm-calls`
366:`GET /metrics` api ve worker'da, Prometheus metin formatında. Uçlar nginx'te yoktur; çalışan yığında `make metrics` ikisinin `scc_` satırlarını basar. Olay sayaçları yazım commit olduktan sonra artar ve süreç yeniden başlayınca sıfırlanır; `scc_messages`, `scc_queue_*` scrape anında veritabanından okunur.
```

### Araç çağrısı: SubagentHandback

```
{
 "message": "## Faz 5 kapanış denetimi: requirements-auditor raporu\n\nBu oturumda koşulan ölçümleri (make verify, chaos, scale-check, CI) göremedim. Kanıt olarak yalnızca repodaki testleri, kodu ve DECISIONS/README'de yazılı ölçümleri kullandım.\n\nTablodaki yolların kökü `~/Desktop/case_study_claude/`. Satır numaraları test fonksiyonunun başladığı satırdır.\n\n| ID | Mevcut (§1) | Önerilen | Kanıt | Eksik |\n|---|---|---|---|---|\n| R1b | R1 kısmi | tamam | `web/src/__tests__/ui-gaps.spec.ts:74-92`: sayaç kırpılmış metni sayıyor, hata alanın altında (`brief-error`), sunucunun 422'si genel hata yerine alanın altında | — (R1'in tamamı tamama çekilebilir; (d) için Faz 4'teki kanıt test adı vermiyordu) |\n| R3c | R3 kısmi | tamam | `segment_test.go:67` (21 koşul, 51 değer), `segment_test.go:112` `TestListLengthsAreCountedAsSent` (tam 50 geçer, 51 kalır); `segment/rule.go:49` | — |\n| R4a | R4 kısmi | tamam | `ui-gaps.spec.ts:192`: kanal başına erişilen kişi sayısı ve nedenleriyle hariç tutulanlar | Eşleşen toplamın (`matched`) arayüzde gösterildiği ayrıca sınanmıyor (önemsiz) |\n| R4f | R4 kısmi | tamam | `ui-gaps.spec.ts:204` (kanalı kapatma, If-Match, 409'da geri açma); `segment-generate.spec.ts:176` (kanal önerisi); `api/approve_test.go:364` `TestSendSkipsAClosedChannel` | — |\n| R8d | R8 kısmi | tamam | `ui-gaps.spec.ts:312`: kalan karakter, aşımda uyarı, kaydet ve onayla pasif | — |\n| R14c | R14 kısmi | tamam | `worker/crash_test.go:196` `TestCrashAndRestartInTheMiddleOfALargeSend`, `api/scenarios_test.go:106` `TestAPIRestartDuringASend`, `worker_test.go:209` `TestShutdownReleasesWaitingMessages` | — |\n| R15a | R15 kısmi | tamam | `worker_test.go:230` `TestTwoWorkersShareTheLimit` (gönderilen ve varan tepe ≤ 21/20sn, kendi 429'u 0); `dispatch/pacing_test.go:127,141`; `clock_test.go`; D2 revizyonundaki ölçüm tablosu | Testler 20/sn'de. 90/sn'de CI'da düzeltmeden önce kayıtlı ihlaller var (D2: 104 ve 106 istek, kendi 429'ları 5 ve 6). Düzeltmeden sonraki CI koşusunun sonucu repoda yok |\n| R15b | R15 kısmi | tamam (koşullu) | `pacing_test.go:141` (iki worker); D24 revizyonu \"iki worker, iki kampanya … 91/91\" ölçümü | `make test`'te iki kampanya aynı anda koşmuyor; yalnızca chaos `rate` adımı (`scripts/chaos.sh:148-178`) ve D24'teki yerel ölçüm var. Bu ölçüm D2'nin son düzeltmesinden önceye ait olabilir |\n| R15c | R15 kısmi | kısmi | Kontrol `scripts/chaos.sh:166-170`'te (≥ 80/sn, 2.000'i aşan kanal) | **Ölçüm kaydı yok.** Hiçbir testte ve dokümanda \"hatalar kapalı, ortalama ≥ 80/sn\" sonucu yazılı değil |\n| R16c | R16 kısmi | tamam | `crash_test.go:100` `TestWorkerDiesBeforeTheResponse` (replay, tek kabul), `:196`; `crashCheck` (`crash_test.go:29`) çift adres ve çift kabul 0 | — |\n| R17f | R17 kısmi | tamam | `crash_test.go:219` `TestProviderOutageIsRetried` (bağlantı reddi deneme sayılıyor, deneme = N+1 sorgusu); `worker_test.go:97`, `:121` | — |\n| R17g | R17 kısmi | tamam | `crash_test.go:270` `TestABackingOffMessageDoesNotBlockTheOthers` | — |\n| R19f | R19 kısmi | tamam | `seed/generate_test.go:64-70` (+905000 öneki, example alan adları); D11 revizyonu (BTK raporu kaynağıyla); `generate.go:267-273` | Blok ileride tahsis edilirse yeniden kontrol (D11'de yazılı) |\n| R20d | R20 kısmi | tamam | `send-flow.spec.ts:455` (sahte saat, ≤ 2 sn geri çekilme); `web/e2e/sample-brief.e2e.ts:73-96` (gerçek yığında api yeniden başlatma, toplam satırı tutuyor); `TestAPIRestartDuringASend` | e2e'nin sınırı 30 sn, ölçtüğü süre yalnızca çıktıya basılıyor; 5 sn sınırını Vitest testi sınıyor (D27) |\n| R22a–c | açık | tamam | `testkit/metrics.go:44-54` (200, text/plain, expfmt ayrıştırması); `worker/metrics_test.go:48` `TestWorkerMetricsMatchTheDatabase`; `api/metrics_test.go:15,85`; `policy/metrics_test.go:11`; `docs/api.md:366` | — |\n| R26f | R26 kısmi | tamam | `errors.spec.ts:19-34` (7 LLM kodu, teknik ayrıntı yok); `segment-generate.spec.ts:124`; backend tarafında her sınıf için runner ve stream testleri (`runner_test.go:198,251,283,304,347,370`; `stream_test.go`) | — (R26'nın tamamı tamam) |\n| R28d | R28 kısmi | tamam | `api/logs_test.go:95` `TestTheAPIKeyNeverLeaves` (log, hata yanıtı, llm_calls); `web/Dockerfile:21-25` (dist'te key deseni varsa derleme başarısız) | — |\n| R28f | R28 kısmi | tamam | `scripts/smoke-live.sh` (key yoksa 2 ile çıkar, dry run); `.github/workflows/ci.yml:55-58` (CI'da mock'a karşı); README:33, 174 | Gerçek key'le hiç koşmadı (kriter gereği; README yazıyor). Dry-run sonucu kayıtlı değil |\n| R32a | R32 kısmi | tamam | `api/metrics_test.go:49-60` (her çağrıda gecikme, token; akışlıda first_event) | — |\n| R32d | R32 kısmi | tamam | `api/llm_calls_test.go:15` `TestTheCampaignListsItsLLMCalls`; `llm-calls.spec.ts:32`; `docs/api.md:247` | — (R32'nin tamamı tamam) |\n| R35a | açık | tamam | `worker_test.go:209` (kapanışta in_flight 0, bekleyenler geri dönüyor); `httpx_test.go:103`; bütçe `dispatch/dispatcher.go:52,129` (10 sn) | ≤ 10 sn testte ölçülmüyor; sınır yapısal (`time.After(cfg.Drain)`) |\n| R35b | açık | tamam | `crash_test.go:65` `TestWorkerDiesBeforeTheRequest` (kira 4 sn, crash_count, reclaim metriği); gerçek kill -9 `chaos.sh:180-195` | chaos sonucu kayıtlı değil (bilgi) |\n| R35c | açık | tamam | `crash_test.go:196` (2.000'den fazla mesaj, kayıp 0, çift 0) | — |\n| R35d | açık | kısmi | `crash_test.go:219` (kısa kesinti, sıkıştırılmış backoff); D26 revizyonundaki aritmetik (6. deneme ≥ 49,6 sn); `chaos.sh:197-216` | **30 sn'lik kesintinin geçen bir koşusu kayıtlı değil.** D26'da yalnızca kırmızı CI koşusu (e1df6e0) ve deneme dağılımı var; düzeltmeden sonraki sonuç yok |\n| R35e | açık | tamam | `api/outage_test.go:32` (503 UNAVAILABLE, `/readyz` 503, kendiliğinden toparlanma); `crash_test.go:249` | Testteki kesinti 1,5 sn; 20 sn'lik chaos `db-down` sonucu kayıtlı değil |\n| R35f | açık | tamam | `worker_test.go:121` `TestPermanentFailureStopsAtSix`; `chaos.sh:239-249` | — |\n| R36a | R36 kısmi | kısmi | `policy/dockerignore_test.go:11`; secrets-scan (Faz 4 kaydında 0 bulgu); `scripts/image-scan.sh`, D18 revizyonu (ilk koşunun bulguları) | **Kriter imajlarda key taraması istiyor; image-scan yalnızca zafiyet tarıyor** (`image-scan.sh:41` `--scanners vuln`). İmajlarda gizli bilgi taraması yok; Faz 5'te secrets-scan sonucu da kayıtlı değil |\n| R36f | R36 kısmi | açık | — | README'de \"uygulama girişi ve rol yetkisi yok\" sınırlaması yok (README:162-175 \"Bilinen sınırlamalar\"da geçmiyor) |\n| R36g | R36 kısmi | tamam | `api/ratelimit_test.go:12,53`, `ratelimit_internal_test.go:10,50`; `policy/compose_test.go:87` `TestDockerfileRules` (USER); `scripts/smoke.sh:38-44` (root süreç yok) | — |\n| R37a | açık | tamam | `dispatch/enqueue.go:24-73` (Freeze ve Enqueue tek `INSERT … SELECT`, bellekte alıcı yok); D1, D2 (çoklu worker) | — |\n| R37b | açık | açık | `scripts/scale-check.sh` var | **Ölçüm kaydı yok.** Kriter ölçümün README'ye yazılmasını istiyor; README:195'te yalnızca komut var, sonuç yok |\n| R37c | açık | kısmi | `worker_test.go:230`, `pacing_test.go:141`, `worker_test.go:395` (2 worker, send-check temiz); chaos `rate` adımı `--scale worker=2` | R15c'nin iki worker'lı ölçümü kayıtlı değil |\n| R38b | R38 kısmi | tamam | `api/logs_test.go:50` (her satırda request_id, X-Request-ID yankısı); `crash_test.go:153` (worker satırında campaign_id ve message_id) | — |\n| R39a | R39 kısmi | kısmi | `campaign-list.spec.ts:31,47`, `ui-gaps.spec.ts:136`, `content-stream.spec.ts:285` | Kampanya sayfasının yükleniyor ve hata durumu (`CampaignView.vue:186-193`) testsiz; \"her asenkron eylem\" envanteri yok |\n| R39b | R39 kısmi | kısmi | `ui-gaps.spec.ts:94,105` (oluştur), `segment-generate.spec.ts:72,286`, `send-flow.spec.ts:183,247`, `schedule.spec.ts:180`, `client.spec.ts:9` | İçerik kaydetmenin (`save-content`) istek sürerken pasif olduğunu ve çift tıklamada tek PUT gittiğini sınayan test bulunamadı |\n| R39c | R39 kısmi | tamam | `ui-gaps.spec.ts:105` (ağ hatası, Türkçe metin, aynı anahtarla yeniden dene); `campaign-list.spec.ts:47` | — |\n| R39d | R39 kısmi | tamam | R20d ile aynı | — |\n| R39e | R39 kısmi | tamam | `char-counter.spec`, `text-vectors.spec`, `content-stream.spec.ts:129` (akış birleştirme), `send-flow.spec.ts:434` (dashboard sayaçları), `redesign.spec` (yazarken önizleme) | — |\n| R39f | R39 kısmi | kısmi | D29 ikinci geçiş (tarayıcıda elle tur), e2e | Yokluğu ispatlayan bir kanıt yok. D31'in dördüncü grubu (sınırlar, İngilizce, metinler) ve D27'nin açık maddeleri bilinçli açık |\n| R40c | R40 kısmi | açık | — | **Kapsam ölçümü hiç yok:** Makefile'da coverage hedefi yok, repoda kayıtlı yüzde yok |\n| R45 | açık | tamam | `policy/scenarios_test.go:51` `TestEveryScenarioHasATest` (S1–S39, en az 39 satır şartı); olumsuz sınıflar `segment_test.go:67`, `runner_test.go`, `worker_test.go`, `crash_test.go`, `scenarios_test.go` | Testin yeşil olduğu bu fazda kayıtlı değil (make test sonucu §8'e yazılmalı) |\n| R52 | açık | kısmi | `api/schedule_test.go:91` (planlama), `:123` (geçmiş ve uzak tarih), `:140` (iptal ve kilit), `:211` (kapalıyken geçen plan geç başlıyor), `:233` (8 eşzamanlı başlatmada tek), `:271`; `worker_test.go:395`; `schedule.spec.ts` (İstanbul saati) | **±5 sn sapma ölçülmüyor**: testler saati ileri alıp `startDue` çağırıyor; worker döngüsünün gerçek başlama gecikmesine dair ölçüm yok |\n| R53 | açık | tamam | `worker/languages_test.go:93` `TestABSplitsEachLanguage` (md5 kolu bağımsız hesapla eşit, kişi başına tek set, dört kol, stats = DB); `api/languages_test.go:184,222,273`; `send-flow.spec.ts:369` (pay %51/%49) | \"Yaklaşık yarı yarıya\" için sayısal tolerans testi yok (kriter sayı vermiyor) |\n| R54 | açık | tamam | `worker/languages_test.go:17`; `api/languages_test.go:50,67,102,136,166`; `content/sets_test.go`; `enqueue.go:69-70` (`ELSE 'tr'`) | \"Desteklenmeyen dil → tr\" yalnızca yapısal; seed'de üçüncü dil yok, testi yok |\n| R55 | tamam | tamam (geçerli) | `.github/workflows/ci.yml` (push ve PR; lint, test, smoke ve api-smoke, artık chaos, e2e, image-scan, secrets); `policy/ci_test.go:30`; README:3 rozet | — |\n| R57 | açık | tamam | `web/e2e/sample-brief.e2e.ts:31` (yeni kampanyadan Tamamlandı'ya, 407 gönderildi); `ci.yml:85-111`; D27 kanıtı (yerelde art arda koşular) | CI'daki geçen koşu kayıtlı değil |\n| R61 | açık | tamam | `policy/stack_test.go:13` `TestOnlyTheAnthropicSDKIsAnLLMClient`; `backend/go.mod:6`, `web/package.json` | — |\n\n### Bayat Durum satırları (requirements.md §1)\n- Kanıta göre tamam olması gereken ama §1'de açık görünenler: R22, R45, R53, R54, R57, R61.\n- R35: \"açık\" (satır 90). Yalnızca (d) kısmi, gerisi tamam.\n- R37: \"açık\" (satır 92). (a) tamam, (c) kısmi, (b) açık; doğru değer kısmi.\n- R52: \"açık\" (satır 118). Doğru değer kısmi.\n- §1'de kısmi olup alt maddeleri artık kapanan, tamama çekilebilecekler: R1, R3, R4, R8, R14, R16, R17, R19, R20, R26, R28, R32. R28f, Faz 4 kaydında \"Faz 6\"ya bırakılmıştı ama artık yerinde.\n- Kısmi kalması gerekenler: R15 (c), R36 (a, f), R39 (a, b, f), R40 (c).\n\n### Dokümanlar arasında ve dokümanla kod arasında çelişkiler\n1. `~/Desktop/case_study_claude/docs/architecture.md:566` \"frontend derleme çıktısında key deseni taraması R28d ile eklenecek\" diyor; tarama zaten `web/Dockerfile:21-25`'te var.\n2. Aynı dosyanın 671. satırında §10 S15 \"metrikler (Faz 5) commit'ten sonra artacak\" diyor; bu iş D25 ile yapıldı.\n3. Aynı dosyanın 721. satırı \"bugünkü README bu bölümü henüz içermiyor\" diyor. README'de artık \"Bilinen sınırlamalar\" bölümü var ama K6–K9 içinde yok.\n4. `~/Desktop/case_study_claude/DECISIONS.md:1052` (D30, Bölme satırı) hâlâ \"R53'ün '%2 içinde' ölçütü\" diyor. R53, D30'a göre revize edildi ve bu ölçüt artık yok.\n5. `~/Desktop/case_study_claude/DECISIONS.md:881` (D24, Bedel) \"Gerçek zamanlı hız ölçümü testlerde değil (R15a–c Faz 5)\" diyor. R15a ve R15b'nin artık testleri var.\n6. `~/Desktop/case_study_claude/README.md:210` CI işlerini sayarken tarayıcı testini (e2e işi) saymıyor; README:144 ve `ci.yml:85` e2e işinin var olduğunu gösteriyor.\n7. R36a'nın kapsamı: Faz 4 kaydı R36a'nın açığını \"imaj taraması\" diye yazmış, Faz 5 de Trivy zafiyet taramasını ekledi. Kriter ise \"imajlarda key yok (gizli bilgi taraması 0 bulgu)\" istiyor. `image-scan.sh:41`'deki `--scanners vuln` bu kriteri karşılamıyor.\n\n### Önemli bulgular\n- **Kayıtsız ölçümler:** R15c (≥ 80/sn), R35d (30 sn kesinti), R37b (100.000 kullanıcı) ve chaos ile CI sonuçlarının hiçbiri repoda yazılı değil. R37b ayrıca sonucun README'de olmasını açıkça istiyor. §8'e ve README'ye yazılmadan bu üç alt madde tamam sayılamaz.\n- **R15a'nın geçmişi:** D2'de CI'da 104 ve 106 isteklik ihlaller kayıtlı. Düzeltme (`TestASlowReservationReply*`) 20/sn'de sınanıyor. 90/sn'de, düzeltmeden sonraki CI demo veya seed gönderiminin send-check sonucu (`sent_1s` ve `peak_1s` ≤ 100, kendi 429'u 0) kapanış kaydına yazılmalı.\n- **R40c tamamen açık:** Kapsam ölçümü için ne araç ne kayıt var.\n- **R36f açık:** README'de giriş ve yetki yokluğu sınırlama olarak yazılmamış (Faz 6 README'sine bırakılabilir ama Faz 5 listesindeydi).\n- **R52 ±5 sn:** Saat ileri alınarak test edildiği için zamanında başlama sapması hiç ölçülmüyor.\n- **Küçük test boşlukları:** R39a (kampanya sayfasının yükleme ve hata durumu), R39b (içerik kaydında çift tıklama ve istek sırasında pasiflik), R54 (desteklenmeyen dil).\n- **R55** hâlâ geçerli. CI'a chaos, e2e ve image-scan işleri eklenmiş, `TestCIWorkflow` bunları da denetliyor.\n\n**En zayıf nokta:** Fazın en güçlü iddiaları ölçümle kanıtlanmak zorunda, ama ölçüm sonuçları repoda yok. Sınır altında verim (R15c), 30 sn'lik sağlayıcı kesintisi (R35d), 100.000 kullanıcıda süreler (R37b) ve 90/sn'de iki worker ile iki kampanyanın tepe değeri (R15a ve R15b'nin CI tarafı) bunlara örnek. Mekanizmalar ve betikler yerinde (`chaos.sh`, `scale-check.sh`, `send-check`), testler de kısaltılmış koşullarda (20/sn, 1–2 sn kesinti) davranışı sınıyor. Kriterlerin istediği sayılar ise yalnızca bu oturumun komut çıktısında. Üstelik D2'de aynı yolun CI'da 100'ü aştığı kayıtlı; düzeltmeden sonraki koşu yazılmazsa \"tamam\" denemez.\n\n### Öncelikli düzeltmeler\n1. **R37b, R15c, R35d:** `make scale-check`, `make chaos` (rate ve provider-down adımları) ile düzeltmeden sonraki CI koşusunun sonuçlarını §8 Faz 5 kaydına, R37b'nin sayılarını da README'ye yazın. Sayılar şunlar: sayım ve kuyruğa alma süreleri, ortalama msg/sn, kanal başına `sent_1s` ve `peak_1s` ile kendi 429 sayısı, 30 sn kesintide `completed`.\n2. **R40c:** Çekirdek paketler (segment, content, dispatch, llm, jsonx) için `go test -coverprofile` ile bir ölçüm yapın, sonucu kaydedin. Eşik altındaysa durumu kısmi bırakıp nedenini yazın.\n3. **R36a ve R36f:** `image-scan.sh`'e `--scanners vuln,secret` ekleyin ya da imajlarda gizli bilgi taramasını ayrı bir adım olarak koşup 0 bulguyu kaydedin. Giriş ve yetki yokluğunu README'nin \"Bilinen sınırlamalar\" bölümüne yazın."
}
```

#### Araç sonucu

```
{"success":true,"message":"Report delivered to your caller."}
```
