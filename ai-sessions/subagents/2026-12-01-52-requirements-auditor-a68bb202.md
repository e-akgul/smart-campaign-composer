# Ajan 52: requirements-auditor — Audit requirements.md final state

Başlangıç 2026-12-01 15:50:57 · model claude-opus-5-5 · ana oturumdaki çağrı `toolu_01PVLpnb1P5YgvpvTD4Pvc7M`

## Görev · 2026-12-01 15:50:57

Faz 6 (teslim) için docs/requirements.md'nin son hâli denetimi. Repo: ~/Desktop/case_study_claude. Dosya değiştirme.

Bak:
1. §1 matrisindeki her R satırının Durum sütunu (R1–R61) §8'in son kayıtlarıyla (Faz 4 ve Faz 5 "Durum güncellemesi" tabloları) ve repodaki kanıtla tutarlı mı? Durumu hiç güncellenmemiş satırları (ör. Faz 1–3'te tamam denip sonra değişenler, R46–R51 teslim maddeleri, R55–R60 bonuslar) listele; her biri için önerilen son durum ve kanıtı yaz. R46–R51 için README.md, ai-sessions/, scripts/clean-clone-check.sh ve CLAUDE.md'ye bak; ai-sessions'ın henüz boş olduğunu not et.
2. Y1–Y25 (yorum noktaları) ve §2–§7 bölümlerinde, sonradan verilen kararlarla (DECISIONS.md D0–D31) çelişen ya da bayatlamış ifadeler.
3. Ek A (izlenebilirlik) tablosunun R kimliklerini doğru dosya ve testlere bağlayıp bağlamadığı; artık var olmayan test adları (Grep ile doğrula).
4. Belgenin başındaki "Belge durumu" satırı ve benzeri meta bilgilerin güncelliği.

Çıktı Türkçe: (a) Durum değişikliği önerileri tablosu (ID, mevcut, önerilen, kanıt); (b) bayat/çelişen ifadeler tablosu (satır, ne yazıyor, ne olmalı); (c) Ek A'daki kırık bağlar. Yalnızca doğruladıkların.

## Görev · 2026-12-01 15:50:57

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
 "file_path": "~/Desktop/case_study_claude/docs/requirements.md"
}
```

#### Araç sonucu

```
1	# Gereksinim Matrisi — Smart Campaign Composer
2	
3	**Belge durumu:** Faz 4 kapandı (2026-11-30, tag `faz-4`). Faz 1–4 kapanış kayıtları §8'de. **Kararlar:** Y1–Y25 önerilen varsayımlarla kabul edildi (§4, "Karar" sütunu); bu kararlara bağlı R satırları güncellendi. §5'teki kapsam ayrımı (MVP / Bonus / Kapsam dışı) ve bonus sırası da kabul edildi. Faz 1 kapanış notları (ton, tarih/son gün, abonelikten çıkma satırı, R48b, Durum sütunu) işlendi. İkinci bağımsız kontrolün bulguları (A61 ve A63 hariç) eklendi (§7).
4	
5	**Kaynaklar:** [case-brief.md](case-brief.md). **C** = §1 case dokümanı; **B** = §2 aday beklentileri, §3 proje kısıtları ve §4 Faz 1 kapanış notları.
6	
7	**Nasıl doğrulandı:**
8	
9	- Case metni, artifact sayfasından çıkarılan metinle kelime kelime karşılaştırıldı; yalnızca biçim farkı var.
10	- Aynı kaynaklardan iki kez bağımsız gereksinim çıkarımı yaptırılıp bu matrisle karşılaştırıldı (§7). İkincisinde ajan yalnızca case-brief §1–§3'ü gördü ve hiç araç kullanmadı.
11	- Claude API ile ilgili olgular (structured outputs kısıtları, 400 döndüren parametreler, `refusal`) güncel claude-api referansından (2026-11) alındı.
12	- ID kontrolü: R1–R61 ve Y1–Y25 boşluksuz ve tekil; tablo sütunları tutarlı.
13	
14	Bu belge kod ya da mimari seçimi içermez. Mimari ve teknik kararlar Faz 2'de verildi: [architecture.md](architecture.md), [DECISIONS.md](../DECISIONS.md). Burada "Faz 2'de" diye bırakılan dört nokta (R9e, R19c, R21b, R28c) ilgili kararlara bağlandı.
15	
16	## Gösterim
17	
18	- ID'ler süreklidir (R1–R61). Yeni ID'ler sona eklenir, numaralar kaydırılmaz; bu yüzden R61 1.6'da durur. Alan başlıkları yalnızca okunabilirlik için var. Tür: F = fonksiyonel, NF = fonksiyonel olmayan.
19	- Kaynak: `C §bölüm`, `B §bölüm`, `T` (dayanağı parantezde).
20	- Bayrak: ◆ = yalnızca B'de var, C'de açıkça yok. ◐ = C'de var, B kabul kriterini genişletiyor (genişleyen alt madde ◆ ile işaretli).
21	- **Kalın** sayılar case'ten birebir. Diğer eşikler önerimdi ve Faz 2'de aynen kabul edildi (D15); değişirse DECISIONS.md'de gerekçesiyle yazılır.
22	- Öncelik: MVP / Bonus / Kapsam dışı (§5'te kabul edildi, 2026-11-28).
23	- Durum: başlangıçta hep "açık"; faz kapanışlarında güncellenir. "kısmi": alt maddelerin bir kısmı bir test ya da komutla doğrulandı (hangileri olduğu §8'deki kapanış kaydında). "tamam" yalnızca kabul kriterlerinin tamamı bir test ya da komutla doğrulandığında yazılır.
24	
25	## 1. Gereksinim matrisi
26	
27	### 1.1 Kampanya ve kitle
28	
29	| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
30	|---|---|---|---|---|---|---|---|
31	| R1 | F | Pazarlamacı doğal dille brief yazıp kampanya taslağı oluşturur; kampanyalar listelenir | 10–2.000 karakterlik brief kabul edilir; boş, yalnız boşluk ya da 2.000'i aşan brief → 422 ve alanın altında Türkçe hata; geçerli brief ile `draft` kampanya oluşur ve listede durumuyla görünür; sayfa yenilenince kampanya URL'den geri yüklenir | C §İş bağlamı, §Kullanıcı akışı | | MVP | tamam |
32	| R2 | F | Claude, brief'ten yapılandırılmış (JSON) segment kuralı üretir | (a) Çıktı sürümlü segment şemasına uyar (R24); (b) örnek brief → `şehir = İstanbul` ∧ son **30** günde sepete ekleme ≥ 1 ∧ son 30 günde satın alma = 0 (Y2); mock ile otomatik test, gerçek modelle R59; (c) brief'in kurala dökülemeyen kısımları ayrı bir `unmapped` listesinde döner, sessizce düşürülmez (düşürmek kitleyi genişletir); liste boş değilse UI uyarır ve onaydan önce açık kabul ister (fikstür testi); (d) anlamsız ya da yalnız emojiden oluşan brief'te kural üretilmez, kullanıcıya açıklama döner; (e) segment adımı stream gerektirmez | C §Akış-1, §AI; (c) T (B §Güvenilirlik: "AI çıktılarının doğruluğu") | ◐ | MVP | tamam |
33	| R3 | F | Segment kuralı backend'de doğrulanır; LLM çıktısı SQL olarak çalıştırılmaz | (a) Beyaz liste dışı alan/operatör, tip uyuşmazlığı ya da aralık dışı değer (ör. gün 1–365 dışı) → `SEGMENT_INVALID` + alan bazlı hata listesi; sorgu hiç çalışmaz; (b) SQL yalnızca doğrulanmış kuraldan, parametreli sorguyla kurulur: `'; DROP TABLE users;--` gibi değerler literal işlenir, test sonrası şema ve satır sayıları değişmez; (c) karmaşıklık sınırı: ≤ 20 koşul, ≤ 50 değerli listeler, iç içe yapı Y3'e göre; (d) koşulsuz (boş) kural reddedilir; (e) tüm tabanın %50'sinden fazlasını kapsayan kural UI'da uyarı üretir; (f) kural, zaman için yalnızca göreli süre (gün) kabul eder; mutlak tarih içeren kural reddedilir (model bugünün tarihini bilmez); zaman pencereleri testlerde sabit saatle doğrulanır | C §Kitle, §AI; (f) T (§7) | | MVP | tamam |
34	| R4 | F | Arayüz kaç kişiye gideceğini gösterir | (a) Segment eşleşmesi, kanal bazında erişilebilir sayı (izinli + geçerli iletişim bilgisi, adres tekilleştirmesi sonrası) ve hariç tutulanlar (neden kırılımıyla) gösterilir; (b) gösterilen sayılar aynı kural için doğrudan SQL COUNT ile birebir eşit (entegrasyon testi); ayrıca örnek brief'in sayısı elle yazılmış bir referans SQL sorgusuyla karşılaştırılır (golden test; çevirici kendi kendini doğrulamasın); (c) veri değişmediyse gönderimde oluşan mesaj sayısı = onayda gösterilen erişilebilir sayı (Y5); (d) 5.000 kullanıcıda sayım ≤ 1 sn; (e) erişilebilir kitle 0 ise onay ve gönderim engellenir (API 4xx), UI nedenini açıklar; (f) kanal seçimi: varsayılan iki kanal, LLM brief'ten kanal tercihi önerebilir, pazarlamacı kanalları açıp kapatır; kapalı kanalda mesaj oluşmaz, sayılar buna göre güncellenir (Y6) | C §Akış-1, §Kitle; (b) golden test ve (e) onay engeli: T (§7) | | MVP | tamam |
35	| R5 | F | Segment insan-okunur gösterilir ve düzeltilebilir | (a) Kural Türkçe koşul listesi olarak gösterilir (ör. "Şehir: İstanbul", "Son 30 günde sepete ekleme: en az 1", "Son 30 günde satın alma: yok"); bu metin LLM'in serbest açıklamasından değil, doğrulanmış kuraldan üretilir (test: mock kuralda `Ankara`, açıklamada "İstanbul" → UI "Ankara" gösterir); (b) brief düzenlenip kural yeniden üretilebilir, sayı kendiliğinden güncellenir; (c) mevcut koşulların değerleri (ör. şehir, gün sayısı) formla düzeltilebilir, sonuç aynı backend doğrulayıcısından geçer (Y7) | C §İş bağlamı ("son kararı insanın verdiği"), §Akış-3; T | | MVP | tamam |
36	| R6 | F | İzni olmayan kullanıcıya o kanaldan mesaj gönderilmez | (a) Kanal izni ya da o kanal için geçerli iletişim bilgisi olmayan alıcıya o kanalda mesaj oluşmaz; sayımda "hariç" görünür; (b) izin filtresi LLM'den bağımsızdır: kural izin alanlarına referans veremez, filtreyi sunucu her sorguya zorunlu ekler; (c) izin gönderim anında yeniden kontrol edilir; arada izni kalkan alıcı `skipped` (neden: izin) olur; (d) test: seed'de izinsiz olduğu bilinen alıcılara mock provider kaydında 0 mesaj; (e) izin değeri boş ya da bilinmiyorsa alıcı izinsiz sayılır (varsayılan ret); seed'de böyle kayıtlar var ve test bunu doğrular | C §Kitle; (b, c) T; (e) T (§7) | | MVP | tamam |
37	
38	### 1.2 İçerik
39	
40	| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
41	|---|---|---|---|---|---|---|---|
42	| R7 | F | SMS ve e-posta içeriği Claude ile üretilir ve ekrana stream edilir | (a) Brief ve segment özetinden SMS metni, e-posta konusu ve gövdesi üretilir; (b) içerik parça parça akar: mock ile ilk parça ≤ 1 sn ve ≥ 5 ara güncelleme (bileşen testi); ilk parça gelene kadar UI "hazırlanıyor" durumunu gösterir, askıda görünmez; gerçek modelde zaman aşımları R26a'ya göre; (c) akış bitince tam çıktı doğrulanır (R24, Y12); akan metin yalnızca önizlemedir, kaydedilen ve onaylanabilen yalnızca doğrulanmış sonuçtur; doğrulama başarısızsa akan taslak görünür biçimde hata durumuyla değiştirilir; (d) akış ortasında hata ya da kopma → yarım içerik kaydedilmez, UI hata ve "Tekrar dene" gösterir, kampanya önceki tutarlı durumunda kalır (Y13); (e) stream, tarayıcının kullandığı adres üzerinden (compose'taki ters proxy dahil) tamponlanmadan akar: `curl -N` ile olaylar tek tek gelir; (f) ◆ brief'teki ton talimatı (örnek brief'te "Samimi ama kısa olsun") içerik prompt'una açık bir talimat olarak taşınır; test: mock LLM'e giden istekte ton ifadesi yer alır; ton otomatik ölçülmez, onay ekranında brief içerikle birlikte görünür ve son kontrol insan onayındadır (R13) | C §Akış-2, §AI; (f) C §Kullanıcı akışı (örnek brief), ◆ B §Faz 1 kapanış notları | ◐ | MVP | tamam |
43	| R8 | F | SMS en fazla **160** karakter | (a) Render edilmiş SMS ≤ 160 karakter (kişiselleştirme dahil, Y4); aşan içerik kaydedilemez ve onaylanamaz (422 `SMS_TOO_LONG`); (b) sayım birimi Y4'e göre; frontend sayacı ile backend doğrulayıcı ortak test vektörlerinde (Türkçe karakter, emoji, GSM genişletilmiş karakterler) aynı sonucu verir; ör. 160 × "ş" geçer, 161 × "ş" kalır (Go `len()` bayt, JS `.length` UTF-16 birimi saydığı için ikisi de doğrudan kullanılmaz); (c) LLM limiti aşarsa onarım döngüsü çalışır (R25); (d) UI kalan karakteri gösterir, aşımda uyarır ve onayı pasif yapar; (e) GSM-7/UCS-2 kodlaması ve SMS parça sayısı bilgi olarak gösterilir; (f) yapılandırılabilir sabit SMS altbilgisi (ör. ret metni; varsayılan boş) 160 sayımına dahildir (Y25) | C §İçerik; (b, e, f) T | | MVP (e: Bonus) | tamam |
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
54	| R14 | F | Gönderim asenkron kuyrukla yapılır | (a) Gönderim isteği 5.000 alıcıda ≤ 500 ms içinde 202 döner; (b) mesajlar kalıcı kuyruktan arka plan worker'larıyla işlenir; (c) ◆ API ya da worker yeniden başlasa da bekleyen mesaj kaybolmaz (R35); (d) gönderim yalnızca yapılandırılmış mock provider adresine yapılır; kodda gerçek bir SMS/e-posta sağlayıcı istemcisi yoktur | C §Gönderim, §Akış-4; (c) B §Güvenilirlik; (d) C §Kullanıcı akışı ("Gerçek kimseye mesaj gitmez"), T (§7) | ◐ | MVP | tamam |
55	| R15 | F | Kanal başına saniyede en fazla **100** mesaj | (a) Kanal başına sağlayıcı çağrısı (retry'lar dahil) herhangi bir kayan 1 sn pencerede ≤ 100; gönderici zaman damgalarıyla ölçülür, mock provider kaydıyla çapraz kontrol edilir; hata enjeksiyonu kapalıyken mock'un kendi hız sınırından gelen 429 sayısı 0; (b) limit tüm kampanyalar ve worker örnekleri için ortak (Y10): aynı anda 2 kampanya çalışırken de kanal toplamı ≤ 100/sn; (c) hata enjeksiyonu kapalıyken 2.000 mesajlık kanal ortalama ≥ 80 msg/sn ile tamamlanır (limitleyici gereksiz tutucu değil); (d) limit env ile yapılandırılır, testler düşük limitle de koşabilir | C §Gönderim; (b–d) T | | MVP | tamam |
56	| R16 | F | Aynı kişiye aynı mesaj iki kez gitmez | (a) (kampanya, alıcı, kanal) için DB tekil kısıtı; aynı kampanya ve kanalda aynı normalize adrese tek mesaj (Y8); (b) her mesaj sabit bir idempotency anahtarıyla gönderilir; aynı iş N kez yeniden işlense de sağlayıcı kabul kaydında 1 kez görünür (Y9); (c) hata enjeksiyonlu (5xx, 429, kabul-sonrası zaman aşımı) ve çökme testlerinde sağlayıcıdaki yinelenen mesaj sayısı 0; (d) ◆ aynı kampanyaya 10 paralel "gönder" isteği → tek gönderim çalışması | C §Gönderim; (d) B §Güvenilirlik | ◐ | MVP | tamam |
57	| R17 | F | Retry stratejisi | (a) Geçici hatalar (5xx, 429, zaman aşımı, bağlantı hatası) üstel geri çekilme + ±%20 jitter ile yeniden denenir (öneri: taban 2 sn, ×2, tavan 60 sn, en fazla 6 deneme → yaklaşık 50–75 sn'lik ufuk); (b) 429'da `Retry-After` dolmadan yeniden denenmez (Y11); ilk denemeden itibaren toplam bekleme 5 dk'yı aşacaksa mesaj `failed(exhausted)` olur (D4); (c) kalıcı hatalar (400/422, ör. geçersiz numara) denenmez → `failed` + neden kodu; (d) deneme sayısı ve son hata mesaj bazında saklanır; (e) azami denemeden sonra `failed` (dead-letter) ve dashboard'da görünür; (f) test: "N kez hata (bağlantı hataları dahil), sonra başarı" → `sent` ve deneme = N+1; "sürekli hata" → 6 denemede `failed`; (g) geri çekilmede bekleyen mesaj diğer mesajları bekletmez (head-of-line blocking yok) | C §Gönderim ("Retry stratejisini sen tasarla"), §Kaynaklar | | MVP | tamam |
58	| R18 | F | Mock SMS/e-posta provider gerçek bir servisi taklit eder; hata, gecikme ve 429 döndürür | (a) Compose'ta ayrı servis; (b) env ile yapılandırılır: 5xx oranı, gecikme aralığı, 429 oranı (`Retry-After` ile), kabul-sonrası zaman aşımı oranı, kendi hız sınırı; (c) sabit tohumla deterministik mod: testler tekrarlanabilir; (d) idempotency anahtarına göre tekilleştirir; 30 sn içinde tamamlanmayan rezervasyonu düşürür (D3); (e) inceleme endpoint'i: alınan mesajlar, kanal bazında saniyelik histogram, yineleme sayısı; (f) varsayılan compose ayarı "zaman zaman" hata üretir (öneri: %5 5xx, %3 429, %1 kabul-sonrası zaman aşımı, 50–500 ms gecikme) | C §Kaynaklar; (c–f) T | | MVP | tamam |
59	| R19 | F | Birkaç bin kullanıcılık sahte seed | (a) ≥ 5.000 kullanıcı; alanlar: ad, soyad, e-posta, telefon (E.164), şehir, dil, kanal izinleri (SMS/e-posta), zaman damgalı alışveriş geçmişi (sepete ekleme ve satın alma olayları); (b) deterministik (sabit tohum) ve idempotent (ikinci `up` kopya üretmez); (c) zaman damgaları seed anına göre göreli: proje hangi gün çalıştırılırsa çalıştırılsın, kalıcı volume ile seed'den haftalar sonra açıldığında da örnek brief sonuç verir (mekanizma D11: her açılışta zaman damgaları kaydırılır); (d) örnek brief'in erişilebilir kitlesi 100–1.000 kişi; (e) uç durumlar: yalnız SMS izni, yalnız e-posta izni, hiç izin yok, izin değeri boş kayıtlar (R6e), boş ad, uzun ad, Türkçe karakterli adlar, eksik ya da geçersiz telefon, iletişim adresini paylaşan kayıtlar; (f) gerçek kişi verisi yok: e-postalar ayrılmış alan adlarında (`example.com`), telefonlar kurgusal | C §Kaynaklar; (b–f) T | | MVP | tamam |
60	
61	### 1.4 Takip
62	
63	| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
64	|---|---|---|---|---|---|---|---|
65	| R20 | F | Dashboard gönderim durumunu canlı gösterir | (a) Kampanya ve kanal bazında: toplam, kuyrukta, gönderiliyor, gönderildi, başarısız, atlandı, yeniden denenecek; ilerleme ve anlık hız (msg/sn); (b) sayfa yenilemeden güncellenir, durum değişikliği UI'a ≤ 2 sn içinde yansır; (c) her an gönderildi + başarısız + atlandı + bekleyen = toplam; (d) ◆ bağlantı koparsa (ör. backend yeniden başlatma) UI kendiliğinden yeniden bağlanır ve backend döndükten sonra ≤ 5 sn içinde doğru sayılara döner; (e) bitişte `completed` / `completed_with_failures` ve başarısızlık nedenlerinin kırılımı görünür | C §Akış-5, §Takip; (d) B §Güvenilirlik | ◐ | MVP | tamam |
66	| R21 | F | Canlı gönderim durumu endpoint'i | (a) Kampanya durum/istatistik JSON endpoint'i; (b) canlı akış endpoint'i (SSE, D7): bağlanan istemci önce güncel anlık görüntüyü, sonra değişiklikleri alır; (c) olmayan kampanya → 404; (d) endpoint'ler örnek istek/yanıtla dokümante (`docs/api.md` ya da OpenAPI) | C §Takip; (b–d) T | | MVP | tamam |
67	| R22 | F | Metrics endpoint'i | (a) `GET /metrics` Prometheus metin formatında 200 (API ve worker için); (b) en az: kanal × durum gönderim sayaçları, sağlayıcı yanıt kodu sayaçları, retry sayacı, kuyruk derinliği, LLM çağrı sayısı / gecikme / doğrulama hatası; (c) test kampanyası sonrası sayaçlar DB sayılarıyla eşleşir (Y20) | C §Takip; (b, c) T | | MVP | tamam |
68	| R23 | F | Health check endpoint'leri | (a) Liveness: süreç ayaktaysa 200; (b) readiness: DB (ve kuyruk) erişilemezken ≤ 5 sn içinde 503, erişilince 200; (c) compose healthcheck'leri bu endpoint'leri kullanır; worker ve mock provider dahil her serviste healthcheck var | C §Takip; (a–c) T | | MVP | tamam |
69	
70	### 1.5 LLM entegrasyonu
71	
72	| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
73	|---|---|---|---|---|---|---|---|
74	| R24 | F | Claude çıktısı yapılandırılmış JSON'dur ve backend'de kontrol edilir | (a) Segment ve içerik çıktıları sürümlü JSON şemasıyla doğrulanır: zorunlu alanlar, tipler, enum'lar, bilinmeyen alan yok; (b) şu sınıfların her biri için tanımlı davranış ve mock fikstürlü test: bozuk JSON, kesilmiş çıktı (`stop_reason: max_tokens`), reddetme (`stop_reason: refusal`), markdown çitli JSON, JSON dışı ek metin, boş yanıt, şemaya uyan ama iş kuralını ihlal eden çıktı; (c) doğrulanmamış çıktı asla "geçerli" kaydedilmez; ham çıktı denetim için saklanır (R32) | C §AI ("Doğrulama") | | MVP | tamam |
75	| R25 | F | Geçersiz çıktıda kontrollü onarım | (a) Doğrulama hatasında hatalar modele geri beslenerek en fazla 2 yeniden deneme; (b) mock "önce geçersiz, sonra geçerli" → başarı, deneme sayısı kayıtlı; (c) "hep geçersiz" → 3. denemeden sonra `LLM_OUTPUT_INVALID`; kampanya tutarlı durumda, UI'da Türkçe hata, "Tekrar dene" ve içeriği elle yazma yolu | C §AI ("çıktısını güvenilir hale getirmeni bekliyoruz"); mekanizma T | | MVP | tamam |
76	| R26 | NF | LLM API hatalarına dayanıklılık | (a) Zaman aşımları tanımlı (öneri: segment 30 sn; içerik ilk parça 20 sn, parçalar arası boşta kalma 15 sn, toplam 90 sn); (b) 429 / 529 (overloaded) / 5xx / bağlantı hatasında sınırlı yeniden deneme (≤ 2, üstel + jitter, `retry-after`'a uyar); SDK'nın kendi yeniden denemeleriyle çarpılmaz, toplam deneme üst sınırı tanımlı; (c) `refusal` yeniden denenmez; `max_tokens` geçersiz çıktı sayılır, kısmi çıktı kullanılmaz; (d) 400/401/402/403 denenmez → Türkçe hata; mock'a sessizce geçilmez; (e) istemci bağlantıyı keserse üst akış çağrısı iptal edilir; (f) her hata sınıfı mock ile test edilir; kullanıcıya teknik ayrıntı sızdırmayan Türkçe mesaj gösterilir | B §Güvenilirlik ("hata durumları, retry mekanizmaları") | ◆ | MVP | tamam |
77	| R27 | F | Testler gerçek API key olmadan mock LLM ile çalışır | (a) `ANTHROPIC_API_KEY` tanımsızken `make test` geçer; (b) testler Anthropic API'ye ağ çağrısı yapmaz (dış ağ çağrısı testi başarısız kılar); (c) mock senaryoları: geçerli, bozuk JSON, şema ihlali, limit aşımı, bilinmeyen değişken, enjeksiyon denemesi, yavaş stream, stream ortasında hata, 429/529, `refusal`, `max_tokens` | C §AI ("Test edilebilirlik"); B §Test | | MVP | tamam |
78	| R28 | NF | Gerçek Claude yapılandırması ve canlı doğrulanamayan yolun güvenceye alınması | (a) Key `.env` → `ANTHROPIC_API_KEY`; `.env.example` repoda, `.env` git dışında; (b) sağlayıcı seçimi Y21'e göre; (c) model kimliği env ile yapılandırılır (varsayılan `claude-opus-5-5`, env ile değiştirilebilir; D6); (d) key loglara, hata yanıtlarına ve frontend'e asla çıkmaz (log redaksiyon testi; frontend derleme çıktısında key deseni taraması 0 eşleşme); (e) gerçek istemci, Messages API'nin dokümante istek biçimini ve SSE olay dizisini (message_start → content_block_delta … → message_stop; akış ortası `error`, `max_tokens`, `refusal` dahil) üreten yerel sahte sunucuya karşı sözleşme testinden geçer; golden request testi, istekte güncel modellerde 400 döndüren alanların (sampling parametreleri, assistant prefill, zorunlu `tool_choice`, kapatılmış thinking) ve şemada desteklenmeyen kısıtların (`maxLength`, `minimum`, özyineleme) olmadığını doğrular; (f) key varsa koşan tek komutluk canlı smoke test hazır (ör. `make smoke-live`; bizde koşulamaz, README'de belirtilir); (g) UI aktif sağlayıcıyı (Mock / Claude) gösterir | C §Kaynaklar; (b–g) T (B §Kısıtlar: key yok) | ◐ | MVP | tamam |
79	| R29 | F | Key yokken anlamlı demo (mock LLM davranışı) | (a) Key yokken compose'ta uçtan uca akış çalışır; (b) demo mock'u brief'ten şehir / gün / indirim / kanal ipuçlarını çıkarıp R24 şemasına uyan kural ve içerik üretir; örnek brief için beklenen kural birebir; (c) içerik ≥ 5 parçada, yapılandırılabilir gecikmeyle akar; (d) hata senaryoları (geçersiz JSON, limit aşımı, `refusal` vb.) env ya da geliştirici ayarıyla seçilebilir; değerlendirici doğrulamayı ve onarımı canlı görebilir (fikstürler testlerde zaten var); (e) demo mock'u tanımadığı brief'te kural uydurmaz, "mock bu brief'i yorumlayamadı" uyarısı döner; README mock'un sınırlarını yazar | C §Kaynaklar ("mock bir LLM ile çalışabilir"); B §Kısıtlar; T; (e) T (§7) | ◐ | MVP | tamam |
80	| R30 | NF | AI çıktısının güvenli işlenmesi | (a) LLM çıktısı yalnızca şema üzerinden yorumlanır; hiçbir alanı kod, SQL ya da şablon ifadesi olarak çalıştırılmaz; (b) LLM içeriği ve alıcı verileri UI'da metin olarak render edilir (`v-html` yok): `<script>` ya da `<img onerror>` içeren içerik veya alıcı adı metin olarak görünür, çalışmaz (frontend testi); (c) brief'teki "izinsizlere de gönder", "herkese gönder" gibi talimatlar izin filtresini ve boş kural yasağını aşamaz (test); (d) LLM'e alıcı kişisel verisi gitmez: istek yalnızca brief, şema ve izinli değer listelerini içerir (test: mock'a giden istekte seed e-posta/telefonları yok) | B §Güvenilirlik ("güvenli işlenmesi"); (c) C §Kitle; (d) T | ◆ | MVP | tamam |
81	| R31 | F | Segment değerleri kanonik listeye eşlenir (Türkçe büyük/küçük harf) | "istanbul", "İstanbul", "ISTANBUL" aynı kanonik değere eşlenir; listede olmayan değer ("Istanbull") doğrulama hatası ya da uyarısı verir; karşılaştırmalar dilden bağımsız büyük/küçük harf dönüşümüne dayanmaz (İ/ı sorunu) | T (R3 + B "AI çıktılarının doğruluğu") | ◆ | MVP | tamam |
82	| R32 | NF | LLM çağrılarının izlenebilirliği, prompt sürümleme | (a) Her çağrı için kayıt: kampanya, adım, prompt sürümü, model, gecikme, token kullanımı, deneme sayısı, sonuç sınıfı, ham çıktı; (b) R22'deki LLM metrikleri; (c) kayıtlarda key yok; (d) kampanya detayında "AI ne üretti / ne doğrulandı" görünümü | T (C §Değerlendirme: LLM %25; B §Mimari: sürdürülebilirlik) | | MVP (d: Bonus) | tamam |
83	
84	### 1.6 Fonksiyonel olmayan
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
118	| R52 | F | Zamanlanmış gönderim | İleri tarihli gönderim planlanır; zamanı gelince tam bir kez başlar (çoklu replika dahil); zamanı gelmeden iptal edilebilir; saatler Europe/Istanbul gösterilir; planlanan zamandan en fazla ±5 sn sapmayla başlar, yeniden başlatmada kaybolmaz, geçmiş tarih reddedilir | C §Bonus | | Bonus | kısmi |
119	| R53 | F | A/B varyantları | Kanal başına 2 varyant üretilir, her biri ayrı doğrulanır; kitle deterministik bölünür (aynı alıcı hep aynı varyant, iki kanalda da; bölme kişiye göre md5 ile, yaklaşık yarı yarıya, kolların payı dashboard'da görünür. 2026-12-01'de kullanıcı kararıyla D30'a göre revize edildi; önceki ölçüt "varyant büyüklükleri farkı ≤ %2" idi); dashboard varyant bazında gösterir | C §Bonus | | Bonus | tamam |
120	| R54 | F | Kullanıcının diline göre içerik | Seed'de dil alanı (tr/en); her dil için varyant üretilir ve ayrı doğrulanır; alıcı kendi dilindeki varyantı alır; desteklenmeyen dil → tr | C §Bonus | | Bonus | tamam |
121	| R55 | NF | CI pipeline | Her push/PR'da lint + `make test` + compose smoke test (`up` → healthcheck → örnek akış); kırmızı test pipeline'ı kırar; README'de durum rozeti | C §Bonus; B §Test | | Bonus | tamam |
122	
123	### 1.9 Ek bonus adayları (kaynaklarda yok, önerim)
124	
125	| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
126	|---|---|---|---|---|---|---|---|
127	| R56 | F | Kampanya iptali | `sending` durumundaki kampanya iptal edilince ≤ 2 sn içinde yeni gönderim başlamaz; uçuştakiler tamamlanır, kalanlar `cancelled` | B ("gönderim sürecini yöneten"), Y18 | ◆ | Bonus | açık |
128	| R57 | NF | Tarayıcı tabanlı E2E | Playwright ile örnek brief'ten `completed`'a tek senaryo (ör. `make e2e`) | B §Test ("FE–BE akışı") | ◆ | Bonus | tamam |
129	| R58 | F | Teslim raporu simülasyonu | Mock provider webhook ile `delivered/undelivered` bildirir; dashboard "teslim edildi" sayısını gösterir | B ("sonuçların canlı takibi"), Y19 | ◆ | Bonus | açık |
130	| R59 | NF | LLM değerlendirme seti | 15–20 golden brief + beklenen kural; mock ile CI'da koşar, key varsa gerçek modelle doğruluk oranı raporlanır (ör. `make eval`) | T (C §Değerlendirme: LLM %25; B §Kısıtlar) | | Bonus | açık |
131	| R60 | F | Rol bazlı yetki | Giriş + hazırlayan/onaylayan rolleri; oluşturan kendi kampanyasını onaylayamaz (dört göz) | B ("kullanıcı izinleri"nin alternatif okuması), Y1 | ◆ | Bonus | açık |
132	
133	## 2. Yalnızca beklentilerde olanlar
134	
135	- **◆ Tamamen B'den gelenler:** R12 (AI içerik doğruluğu), R26 (LLM API hatalarına dayanıklılık), R30 (AI çıktısının güvenli işlenmesi), R31 (kanonik değerler), R33 (eşzamanlılık ve tekrar eden istekler), R35 (çökme/yeniden başlatma), R36 (güvenlik; C yalnızca key'in `.env`'de tutulmasını söylüyor), R37 (ölçeklenebilirlik), R41 (dil kuralları), R45 (olumsuz senaryo testleri), R48 (AI araç yönergeleri), R49 (dokümandaki komutların çalışması); bonus adayları R56–R58, R60.
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/docs/requirements.md",
 "offset": 136,
 "limit": 200
}
```

#### Araç sonucu

```
136	- **◐ C'de var, B genişletiyor:** R2c (`unmapped`), R7f (ton talimatının prompt'a taşınması), R9e (abonelikten çıkma satırını sistem ekler), R14c (kuyruk kalıcılığı), R16d (çift gönder isteği), R20d (yeniden bağlanma), R28b–g (key yokluğu kısıtından), R29 (key'siz demo), R39 (FE dayanıklılığı, yarım özellik yok), R40 (modülerlik), R42 (ek müdahalesiz ve `.env`'siz kurulum), R43, R44 (uçtan uca akışın otomatik testi), R46 (bilinen sınırlamalar, geliştirme fırsatları), R47 (alternatifler ve trade-off), R50c–d (diğer AI araçları, şifre temizliği), R61 (Go seçimi).
137	- Örnek verdiğiniz başlıkların karşılıkları: tekrar eden istekler → R33, R16d, R39b; eşzamanlılık → R33; olumsuz senaryo testleri → R45; ek müdahalesiz kurulum → R42; dokümandaki komutların çalışması → R49.
138	
139	## 3. Çelişki kontrolü
140	
141	**Sonuç: C ile B arasında doğrudan çelişki yok.** B, C'nin hiçbir maddesini geçersiz kılmıyor; yalnızca genişletiyor ya da kısıt ekliyor. Bu yüzden soru sormadım. Bilinçli yönetilmesi gereken gerilimler:
142	
143	1. **C ↔ B kısıtı:** C, gerçek Claude ile çalışan bir uygulama bekliyor (`ANTHROPIC_API_KEY`); key olmadığından gerçek yol canlı doğrulanamaz. Yönetim: R28e–f, README'de açık sınırlama, Risk 1.
144	2. **C ↔ B:** "Tek komutla kurulum" ve key'in `.env`'den okunması, "ek müdahale olmadan kurulum" ile birlikte, `.env` yokken de çalışmayı gerektirir (mock'a düşer); key isteyen değerlendirici yalnızca `.env` ekler. (R42a, Y21)
145	3. **C'nin kendi içinde:** "Retry" ile "aynı mesaj iki kez gitmez", sağlayıcının mesajı kabul edip yanıtın kaybolduğu (zaman aşımı) anda çatışır. (Y9, Risk 2)
146	4. **C'nin kendi içinde:** "stream edilerek akar" ile "çıktı JSON olmalı ve backend'de kontrol edilmeli": akan metin henüz doğrulanmamıştır. (Y12)
147	5. **Terim çakışması:** B'deki "kullanıcı izinleri" C'deki "izni olmayan kullanıcı" ile aynı şey mi (alıcı izni), yoksa uygulama yetkilendirmesi mi? (Y1)
148	6. **C'nin kendi içinde:** "Son kararı insan verir" ile sert kurallar (160/80, izin) çatışabilir: insan yumuşak uyarıları gerekçeyle geçebilir, sert kuralları geçemez (R13g).
149	7. Çelişki değil, notlar: B'nin "arayüz metinleri Türkçe" kuralı C'nin "kullanıcının diline göre içerik" bonusuyla çatışmaz (biri arayüz, diğeri mesaj içeriği). C claude.ai oturumları için paylaşım linkini kabul ediyor, B export'ları klasörde istiyor: ikisi birlikte (R50a).
150	
151	## 4. Yoruma açık noktalar
152	
153	| ID | Nokta | Önerilen varsayım | Alternatif | Etkilenen | Karar |
154	|---|---|---|---|---|---|
155	| Y1 | "Kullanıcı izinleri"nin kapsamı | Alıcıların kanal bazlı iletişim izni. C'nin dilinde "kullanıcı" alıcıdır ("izni olmayan kullanıcı", "birkaç bin kullanıcılık seed"), uygulamayı kullanan "pazarlamacı"dır. Uygulama girişi/RBAC MVP dışı, README'de sınırlama; onay kaydında sabit demo kullanıcı | Giriş + hazırlayan/onaylayan rolleri + dört göz kuralı MVP'de (R60) | R6, R13, R36, R60 | Kabul (öneri) |
156	| Y2 | Örnek brief: "son 30 günde sepetine ürün ekleyip alışveriş yapmayan" | Son 30 günde ≥ 1 sepete ekleme VE son 30 günde 0 satın alma (iki koşul aynı pencerede; en düz okuma) | Terk edilmiş sepet: son sepete eklemeden *sonra* satın alma yok (olay sırası gerekir, DSL karmaşıklaşır) | R2, R3, R19 | Kabul (öneri) |
157	| Y3 | Segment kuralının ifade gücü | Düz VE listesi; alan içi VEYA `in` operatörüyle; özyinelemeli VE/VEYA ağacı yok. Gerekçe: Claude structured outputs özyinelemeli şemayı desteklemiyor; doğrulama ve insan-okunur gösterim basitleşir | Sabit derinlikte (en fazla 2 seviye) VE/VEYA grupları, özyinelemesiz şemayla | R2, R3, R5 | Kabul (öneri) |
158	| Y4 | Karakter limiti nasıl sayılır, kişiselleştirmeye nasıl uygulanır | Birim: Unicode karakter (kod noktası), case'teki "karakter"in birebir karşılığı; GSM-7/UCS-2 ve parça sayısı yalnızca bilgi (Türkçe ş/ğ/ı içeren SMS gerçek operatörde UCS-2'ye düşer → parça başına 70 karakter; README'de not). Kişiselleştirme: limit render edilmiş metne uygulanır; onayda şablon hedef kitledeki en uzun değerle render edilerek kontrol edilir; gönderimde yine aşan alıcı için değişkenin geri dönüş metni kullanılır, o da aşarsa mesaj `failed` (neden: limit) | Birim: GSM-7'de 160 / UCS-2'de 70 (gerçekçi ama case metninden sapar). Kişiselleştirme: yalnızca şablon üzerinde, yer tutucular hariç sayım | R8, R9, R10 | Kabul (öneri) |
159	| Y5 | "Kaç kişiye gideceği" ve kitlenin dondurulma anı | Segment eşleşmesi, kanal bazında erişilebilir sayı ve hariç tutulanlar gösterilir; kitle gönderim başlarken anlık görüntüye alınır; onay ile gönderim arasında değişirse dashboard gerçek sayıyı gösterir | Tek toplam sayı; ya da kitleyi onay anında dondurmak | R4, R14 | Kabul (öneri) |
160	| Y6 | Kanal seçimi | Varsayılan iki kanal; LLM brief'ten kanal tercihini çıkarabilir ("SMS ile…"), pazarlamacı kanalları açıp kapatabilir; iki kanala da izinli alıcı her kanaldan birer mesaj alır | Kişi başına tek mesaj, kanal önceliğiyle (ör. SMS izni yoksa e-posta) | R4, R6, R16 | Kabul (öneri) |
161	| Y7 | "Gerekirse düzenler"in kapsamı | İçerik serbestçe düzenlenir; segmentte brief'i düzenleyip yeniden üretme + mevcut koşulların değerlerini (şehir, gün sayısı vb.) formla düzeltme; koşul ekleme/silme yok. Gerekçe: "son karar insanın" kitleyi de kapsar; düz DSL (Y3) ile ucuz | Yalnızca yeniden üretme (daha ucuz) ya da koşul ekleme/silme dahil tam form (daha pahalı) | R5, R11 | Kabul (öneri) |
162	| Y8 | Tekilliğin kapsamı ("aynı mesaj") | (kampanya, alıcı, kanal) başına en fazla bir mesaj + aynı kampanya ve kanalda aynı normalize adrese tek mesaj; kampanyalar arası tekillik ya da frekans sınırı yok | İçerik özetine göre tekillik (aynı metin başka kampanyada da gitmez) ya da kampanyalar arası frekans sınırı | R16, R19 | Kabul (öneri) |
163	| Y9 | Belirsiz sonuç (zaman aşımı) ve retry | Her mesaja sabit idempotency anahtarı; mock provider bu anahtara göre tekilleştirir → zaman aşımından sonra güvenli retry. Idempotency desteklemeyen sağlayıcı için davranış DECISIONS.md'de | At-most-once: zaman aşımında retry yok; mesaj `unknown` olur, mutabakatla netleşir | R16, R17, R18 | Kabul (öneri) |
164	| Y10 | 100 msg/sn nasıl ölçülür, kapsamı ne | Kayan 1 sn pencere; retry'lar dahil tüm sağlayıcı çağrıları; tüm kampanyalar ve worker örnekleri için ortak (kanal = sağlayıcı hesabı); kampanyalar arası sıra FIFO | Takvim saniyesi kovaları; kampanya başına ya da worker başına limit | R15, R37 | Kabul (öneri) |
165	| Y11 | 429 davranışı | 429 alan mesaj `Retry-After` sonrasına ertelenir (mesaj bazlı); kanal hızı 100/sn'de kalır; uyarlamalı yavaşlama Bonus | 429'da tüm kanalı `Retry-After` süresince durdurmak (rastgele 429'larda verimi çökertebilir) | R15, R17 | Kabul (öneri) |
166	| Y12 | Stream ile JSON doğrulama birlikte nasıl | İçerik üretimi de JSON döner; backend akan JSON'u artımlı ayrıştırıp alan bazlı parçaları (SMS, konu, gövde) UI'a akıtır; akış bitince tam nesne doğrulanır; yalnızca doğrulanmış sonuç kaydedilir. Segment adımı stream'siz | Önce serbest metin stream, ardından ayrı bir yapılandırma çağrısı (2 çağrı; maliyet ve gecikme ×2) | R7, R24 | Kabul (öneri) |
167	| Y13 | Üretim sürerken istemci ayrılırsa | Üretim isteğe bağlıdır: istemci koparsa çağrı iptal edilir, kampanya önceki tutarlı durumunda kalır, kullanıcı yeniden üretir | Üretim arka plan işi olarak sürer, sonuç kaydedilir, UI dönünce gösterilir | R7, R26 | Kabul (öneri) |
168	| Y14 | E-posta gövdesinin biçimi | Düz metin (paragraflar) + isteğe bağlı CTA metni; UI'da metin olarak gösterilir → XSS yüzeyi yok | Sınırlı HTML: sunucuda sanitize edilir, sandbox iframe'de önizlenir | R9, R30 | Kabul (öneri) |
169	| Y15 | Kişiselleştirme değişken seti, yazımı ve boş değer | `first_name`, `last_name`, `city`; boşluklu yazım (`{{ first_name }}`) kabul edilip kanonik biçime çevrilir, yakın ama yanlış ad (`{{firstname}}`) hata verir; boş değerde değişken başına sabit geri dönüş metni (ör. `first_name` → "Değerli Müşterimiz"); şablonda satır içi varsayılan sözdizimi yok | Yalnızca birebir yazım; şablonda satır içi varsayılan değer sözdizimi | R10 | Kabul (öneri) |
170	| Y16 | Brief'te olmayan kupon kodu, bağlantı, rakam, tarih ya da son gün | LLM uydurmaz (prompt talimatı + R12 kontrolleri); CTA bağlantısı pazarlamacının gireceği isteğe bağlı kampanya alanıdır | LLM önerebilir, pazarlamacı onayda karar verir | R12 | Kabul (öneri) |
171	| Y17 | Onay ve gönderim: tek adım mı, iki adım mı | İki eylem: "Onayla" (kilitler) → "Gönder" (onay penceresinde kanal bazında alıcı sayısı); zamanlanmış gönderim bonusuna doğal oturur | Tek "Onayla ve gönder" + onay diyaloğu | R13, R14, R52 | Kabul (öneri) |
172	| Y18 | "Gönderim sürecini yöneten": iptal/duraklatma gerekli mi | MVP'de yok (C'de geçmiyor); veri modeli izin verecek şekilde tasarlanır; iptal Bonus | İptal MVP'de | R56 | Kabul (öneri) |
173	| Y19 | "Sonuçların canlı takibi": hangi sonuçlar | Gönderim durumları (kuyrukta / gönderildi / başarısız / atlandı / retry) ve sağlayıcı kabulü; teslim (delivered) ve etkileşim (açılma/tıklama) yok | Mock provider'dan teslim raporu webhook'u | R20, R58 | Kabul (öneri) |
174	| Y20 | "Metrics" ne demek | Prometheus formatında `/metrics` (operasyonel) + dashboard'da kampanya istatistikleri (iş); Prometheus/Grafana konteyneri yok | Yalnızca JSON istatistik endpoint'i; ya da Grafana dahil gözlem yığını | R22 | Kabul (öneri) |
175	| Y21 | Key varken hangi LLM kullanılır | `LLM_PROVIDER=auto`: key varsa Claude, yoksa mock; `mock` ile zorlanabilir; testler her zaman mock | Key olsa bile varsayılan mock, Claude için açık bayrak | R27, R28 | Kabul (öneri) |
176	| Y22 | `make test`'in ön koşulu | Yalnızca Docker + make: testler konteynerde, geçici DB ile koşar; tarayıcı E2E ayrı hedef (R57) | Ana makinede Go/Node kurulu varsayımı (hızlı geliştirme döngüsü, değerlendiriciye ek kurulum) | R43, R57 | Kabul (öneri) |
177	| Y23 | Zaman penceresi ve saat dilimi | "Son N gün" = şimdi − N × 24 saat (UTC zaman damgaları), kitlenin dondurulduğu anda hesaplanır; arayüzde Europe/Istanbul | Europe/Istanbul takvim günü sınırları | R2, R3, R19 | Kabul (öneri) |
178	| Y24 | Hata mesajlarının dili ve üretildiği yer | API: sabit makine kodu (`SMS_TOO_LONG`) + parametreler + İngilizce geliştirici mesajı; Türkçe metni frontend üretir → "kod/log İngilizce, arayüz Türkçe" kuralı korunur | Backend doğrudan Türkçe kullanıcı mesajı döner | R41 | Kabul (öneri) |
179	| Y25 | Ticari SMS ret metni (İYS, "RET yazıp gönderin") 160'a dahil mi | Yasal süreç kapsam dışı; ama yapılandırılabilir sabit SMS altbilgisi (varsayılan boş) desteklenir ve 160 sayımına dahil edilir. Review'da beklenen bir soru | Hiç ele alınmaz, yalnızca README'de not | R8, R46 | Kabul (öneri) |
180	
181	## 5. Kapsam (kabul edildi)
182	
183	Ağırlıklara göre MVP eşlemesi:
184	
185	| Kriter | Ağırlık | MVP'de karşılayan | Yorum |
186	|---|---|---|---|
187	| LLM entegrasyonu | %25 | R2, R3, R7–R10, R12, R24–R32 | En yüksek ağırlık; doğrulama katmanı derin tutulmalı. Canlı doğrulama olmadığı için sözleşme testi (R28e) şart |
188	| Mimari ve kararlar | %20 | R34, R37a, R40, R47, R61 | Gereksiz bileşen yok; her kararın gerekçesi DECISIONS.md'de |
189	| Backend güvenilirliği | %20 | R6, R14–R18, R33, R35, R36 | Değerlendiricinin ilk kurcalayacağı yer: çift tıklama, sağlayıcı hataları, çökme |
190	| Frontend | %20 | R1, R4, R5, R7, R8d, R11, R13, R20, R39 | Stream deneyimi, sayaçlar, canlı dashboard, hata durumları |
191	| Test ve kod kalitesi | %15 | R27, R40, R43–R45, R49 | Olumsuz senaryolar; "çalıştığı nasıl doğrulandı" |
192	
193	- **MVP:** R1–R51 ve R61 (satırlarda "Bonus" diye ayrılan alt maddeler hariç).
194	- **Bonus sırası:**
195	  1. R55 CI: düşük maliyetli; "testler çalıştırılabilir" ve "dokümandaki komutlar çalışır" (R49) beklentilerini otomatik kanıtlar.
196	  2. R54 Dil bazlı içerik: LLM ağırlıklı (%25); varyant altyapısı R53'ü de ucuzlatır; mock ile uçtan uca gösterilebilir.
197	  3. R56 İptal ve R52 Zamanlanmış gönderim: backend güvenilirliği; durum makinesine doğal eklemeler.
198	  4. R59 Değerlendirme seti: key'i olan değerlendirici için LLM doğruluğunu ölçülebilir kılar.
199	  5. R53 A/B: etkileşim verisi olmadan kazanan seçilemez; yarım kalma riski yüksek.
200	  6. Diğerleri: R57, R58, R60, R37b–c, R32d, R36g, R8e.
201	- **Bonus kuralı:** Bir bonus ancak uçtan uca tamamlanıp testleriyle birlikte eklenir; yarım kalan bonus arayüzde görünmez (R39f).
202	- **Kapsam dışı (README'de yazılacak):** gerçek SMS/e-posta sağlayıcı entegrasyonu; teslim ve etkileşim takibi (açılma, tıklama, dönüşüm; R58 hariç); tam kimlik doğrulama, SSO, çok kiracılık (Y1); yasal uyum süreçleri (İYS kaydı, KVKK süreçleri, ticari SMS ret metni, sessiz saatler); kampanyalar arası frekans sınırı; zengin HTML e-posta editörü ve şablon kütüphanesi; çok parçalı SMS; gerçek modelle canlı doğrulama ve ton/kalite değerlendirmesi (R28f ve R59 ile key'i olan değerlendiriciye bırakılır); üretim dağıtımı (Kubernetes, TLS, gizli bilgi yöneticisi) ve Prometheus/Grafana yığını; arayüzün çok dilli olması; Windows'ta yerel `make` (WSL2 önerilir).
203	
204	## 6. En riskli üç gereksinim
205	
206	1. **Canlı doğrulanamayan gerçek Claude entegrasyonu; stream ve yapılandırılmış çıktı birlikte (R7, R24–R28).**
207	   - Neden: En yüksek ağırlık (%25) ve en yüksek belirsizlik: diğer riskler yerelde test edilebilir, bu yol edilemez. Değerlendirici kendi key'iyle deneyebilir; mock'ta geçen yol gerçek API'de kırılabilir. Güncel claude-api referansından somut örnekler (2026-11): structured outputs `minLength`/`maxLength`, `minimum`/`maximum` ve özyinelemeli şemaları desteklemiyor, yani 160/80 sınırları API şemasına konamaz; Python/TS SDK'ları desteklenmeyen kısıtları şemadan kendiliğinden ayıklıyor, Go için böyle bir davranış belgelenmemiş; referansın Go bölümünde structured outputs örneği de yok; kod fazında SDK deposundan doğrulanacak (D6). Güncel modellerde zorunlu `tool_choice` (`any`/`tool`), `budget_tokens`, assistant prefill ve sampling parametreleri (`temperature` vb.) 400 döndürüyor. `refusal` HTTP 200 ile gelir ve şemaya uymayabilir. Referansın varsayılan modeli `claude-opus-5-5`'te düşünme kapatılamıyor (yalnızca effort ile ayarlanıyor), bu yüzden ilk metin parçası gecikebilir; yeni şemanın ilk derlemesi de ek gecikme getirir. Akan JSON'un artımlı ayrıştırılması hataya açık; prompt kalitesi mock ile ölçülemiyor.
208	   - Azaltma: Resmî Go SDK; mock'un gerçek API'nin wire format'ını (SSE olayları dahil) üretmesi; sözleşme ve golden request testleri (R28e); uzunluk ve iş kuralı kontrollerinin her zaman backend'de olması; `refusal` / `max_tokens` dallarının test edilmesi; model ve parametrelerin env'de olması; key ile tek komutluk smoke test (R28f) ve README'de açık sınırlama. İsteğe bağlı: teslim öncesi düşük bakiyeli bir key ile tek seferlik canlı deneme (sizin kararınız).
209	2. **Gönderim garantileri: tekillik + retry + hız sınırı + çökme (R14–R17, R33, R35).**
210	   - Neden: C'nin iki isteği ("retry" ve "iki kez gitmez") sağlayıcının kabul edip yanıtın kaybolduğu anda doğrudan çatışır (Y9). Retry'lar 100/sn bütçesini yeni gönderimlerle paylaşır. Çoklu worker'da hem limit hem tekillik dağıtık probleme dönüşür. Bu hatalar ancak hata enjeksiyonu ve zaman kontrolüyle deterministik test edilebilir. Backend güvenilirliği %20; değerlendiricinin yeniden başlatarak, ölçekleyerek ya da çift tıklayarak en kolay kırabileceği alan.
211	   - Azaltma: DB tekil kısıtları + sabit idempotency anahtarı + sağlayıcıda tekilleştirme; lease ile iş alma; tohumlu deterministik mock; sahte saatli limitleyici testleri + gerçek zamanlı bir entegrasyon testi; çökme testi (R35c).
212	3. **Doğal dilden doğru ve güvenli segment, izin dahil (R2–R6, R19, R31).**
213	   - Neden: Brief'in anlamı yoruma açık (Y2); örnek brief bile zaman pencereli, olumsuzlanmış olay koşulları gerektiriyor. LLM makul görünen ama yanlış kural üretebilir: yanlış alan, yanlış pencere, şehir yazımı; eşlenemeyen bir kriterin sessizce düşmesi kitleyi genişletir. Türkçe İ/ı büyük/küçük harf dönüşümü dile bağlıdır; seed tarihleri pencerenin dışına kayarsa kitle boşalır. DSL'in ifade gücü ile güvenlik ve structured outputs uyumu arasında denge gerekir (Y3). Gösterilen sayı ile gönderilen sayının tutarlılığı ve izin filtresinin LLM'den bağımsız uygulanması zorunlu; izin ihlali gerçek dünyada en ağır zarardır (İYS).
214	   - Azaltma: Küçük, tipli, beyaz listeli, özyinelemesiz DSL; kanonik değer listeleri; boş kural yasağı + kapsama uyarısı; `unmapped` alanı; insan-okunur gösterim; golden brief testleri; parametreli SQL.
215	
216	**Kapı riski** (ilk üçün dışında ama hepsini etkiler): R42 tek komut kurulum. Değerlendiricinin makinesinde başarısız olursa geri kalan hiçbir şey görülmez (port çakışması, ARM/x86 imajları, Compose sürümü, `.env` yokluğu, servis başlatma sırası). Azaltma: sabitlenmiş imaj sürümleri, çok mimarili imajlar, healthcheck'e bağlı başlatma sırası, env ile port değiştirme, CI'da temiz ortam smoke test'i (R55).
217	
218	**Yakın aday:** SSE'nin compose'taki ters proxy tarafından tamponlanması (R7e). Doğrudan backend'e bağlanınca akan stream, değerlendiricinin açtığı adreste tek parça gelebilir (Frontend %20).
219	
220	## 7. Bağımsız çapraz kontrolün sonucu
221	
222	**Birinci kontrol (matris yazılırken).** Ayrı bir ajan aynı kaynaklardan, bu matrisi görmeden gereksinim çıkardı. Karşılaştırma:
223	- **Örtüşen:** C ile B arasında doğrudan çelişki olmadığı; en riskli üç alan (sıralama farklıydı); yoruma açık noktaların çoğu ve önerilen varsayımlar.
224	- **Ajandan alınıp eklenenler:** R5a (insan-okunur metin LLM açıklamasından değil, doğrulanmış kuraldan üretilir), R7e (SSE'nin ters proxy'de tamponlanmaması), R8b (somut test vektörleri), R10e/g (40 karakterlik ad; mesajda `{{`, `<no value>`, `null` olmaması), R11b (UI atlanarak API'ye gönderim), R12c ve R13g (yumuşak uyarılar açık kabul ister, sert kurallar geçilemez), R15b (eşzamanlı 2 kampanya), R17g (head-of-line blocking yok), R19c (seed'den haftalar sonra), R26a–d (boşta kalma zaman aşımı, `refusal`/`max_tokens` politikası, mock'a sessizce geçmeme, SDK retry'larıyla çarpılmama), R28e (golden request testi), R35e–f (DB kesintisinden toparlanma, %100 sağlayıcı hatasında döngüye girmeme), R39f (yarım özellik yok), R42a (arm64/amd64), R49d (`.env.example` ile kodun eşleşmesi), Y25 (SMS ret metni), Ek B (review soruları).
225	- **Benim değerlendirmemle değişenler:** Risk sıralaması (canlı doğrulanamayan LLM yolu 1. sıraya alındı: diğer riskler yerelde test edilebilir, bu edilemez); R29d (demo için seçilebilir hata senaryoları) Bonus'tan MVP'ye alındı.
226	- **Kısmen alınan:** Ajan "düzenler" kapsamında kitlenin tam düzenlenmesini önerdi; ben mevcut koşul değerlerini formla düzeltmeyle sınırladım (Y7). Ajan uyarılarda onayın engellenmesini önerdi; ben açık kabul şartıyla sınırladım (R12c).
227	- **Alınmayan:** 20 ardışık `make test` koşusu (süre maliyeti yüksek; 3 koşu + tohumlu hata enjeksiyonu yeterli).
228	
229	**İkinci kontrol (2026-11-28).** Ajana yalnızca case-brief §1–§3 verildi; matrise atıf içeren üst not ve §4 verilmedi. Ajan hiç araç kullanmadı. 72 gereksinim (A1–A72) ve 10 yorum noktası çıkardı: 56 + 7 tam, 11 + 1 kısmen, 2 yok, 3 + 2 bilinçli farklı karar.
230	- **Eklenenler:** R61 (teknoloji kısıtları; A66), R3f (yalnızca göreli süre, sabit saatli test; A6), R4b (elle yazılmış referans SQL ile golden test; A5), R4e (kitle 0 iken onay da engelli; A11), R6e ve R19e (boş ya da bilinmeyen izin = izinsiz; A9), R12d (brief'teki teklif içerikte yoksa uyarı; A14), R14d (yalnızca mock provider'a gönderim; A34), R28d (frontend derleme çıktısında key taraması; A47), R29e (mock tanımadığı brief'i açıkça söyler; ajanın 1. yorum noktası), R44 (provider kaydında limit kontrolü; A18), R46 (mock/gerçek mod seçimi, adı geçen bileşenler kodda; A57), R52 (±5 sn, yeniden başlatma, geçmiş tarih; A69).
231	- **Kullanıcı kararıyla eklenmeyenler:** A61 (başka AI aracı kullanılmadıysa bunun da yazılması), A63 (AI çıktısının nasıl doğrulandığının faz başına kayda geçirilmesi).
232	- **Bilinçli farklı kalanlar:** A12 (eşlenemeyen kriterde hata yerine uyarı + açık kabul; R2c, R13g), A33 (429'da kanalı yavaşlatmak yerine mesaj bazlı erteleme; Y11), A55 (arayüz üzerinden uçtan uca test MVP değil, R57 bonus; Y22), ajanın 5. yorum noktası (kitleyi onayda dondurmak; bizde gönderim başında, Y5) ve 6. yorum noktası (sepet terki okuması; düz DSL, Y3).
233	
234	## 8. Faz kapanışları
235	
236	Her faz kapanışında Durum sütunu güncellenir; değişikliklerin kanıtı burada yazılır.
237	
238	### Faz 1 — Gereksinim analizi (2026-11-28, tag `faz-1`)
239	
240	**Yapılanlar**
241	
242	- `docs/case-brief.md`: case metni (yayımlanan sayfayla kelime kelime karşılaştırıldı), aday beklentileri, proje kısıtları ve Faz 1 kapanış notları.
243	- `docs/requirements.md`: R1–R61 gereksinim matrisi (ölçülebilir kabul kriteri, kaynak, bayrak, öncelik, durum); çelişki kontrolü; Y1–Y25 yorum noktaları ve kararları; kapsam ayrımı; en riskli üç gereksinim; iki bağımsız çapraz kontrol; izlenebilirlik; beklenen review soruları.
244	- `.gitignore` ve private GitHub reposu (`smart-campaign-composer`).
245	
246	**Kararlar ve kayıt yerleri**
247	
248	| Karar | Kayıt yeri |
249	|---|---|
250	| Y1–Y25 önerilen varsayımlarla kabul edildi | §4, "Karar" sütunu |
251	| MVP / Bonus / Kapsam dışı ayrımı ve bonus sırası kabul edildi | §5; Gösterim |
252	| Ton prompt'a taşınır; otomatik ölçülmez, son kontrol insan onayında | R7f; case-brief §4 |
253	| Brief'te olmayan tarih ve son gün ifadeleri uyarı verir | R12b, Y16; case-brief §4 |
254	| Abonelikten çıkma satırını LLM değil sistem ekler | R9e; case-brief §4 |
255	| R48b MVP'ye alındı, Faz 3'te kurulacak | R48; §5; case-brief §4 |
256	| R tablolarına Durum sütunu eklendi; "tamam" kanıt ister | Gösterim; case-brief §4 |
257	| İkinci kontrolün bulguları eklendi; A61 ve A63 eklenmedi | §7 |
258	| A12, A33, A55 ve ajanın 5. ve 6. yorum noktaları bilinçli olarak farklı bırakıldı | §7 |
259	| Repo private; varsayılan dal `master` | Bu kayıt |
260	
261	**Durum güncellemesi**
262	
263	| ID | Yeni durum | Kanıt |
264	|---|---|---|
265	| **R41** | kısmi | Commit mesajları İngilizce: `git log --format=%B` çıktısında Türkçe karakter 0. `docs/` Türkçe. Kod, arayüz ve loglar henüz yok. |
266	| **R51** | kısmi | (b) doğrulandı: tüm geçmişte (`git log --all -p`) gizli bilgi taraması 0 bulgu; hiçbir `.env` dosyası commit edilmemiş. (a) eksik: repo private, değerlendiriciye erişim verilmedi. (c) eksik: teslim yapılmadı. |
267	| Diğerleri | açık | Faz 1 analiz fazıydı; ürün kodu yok. |
268	
269	**Açık kalanlar**
270	
271	- Case'te sayısı verilmeyen eşikler (zaman aşımları, retry ayarları vb.) hâlâ öneri; Faz 2'de tasarımla netleşecek.
272	- Teknoloji kararları (veritabanı, kuyruk, kütüphaneler, model) Faz 2'de DECISIONS.md'ye yazılacak.
273	- A55: Tarayıcı tabanlı E2E (R57) bonusta. Bu, B'deki "frontend ile backend arasındaki akış bütünlüklü çalışmalı" beklentisini yalnızca dolaylı kanıtlıyor; yeniden değerlendirilebilir.
274	- R51a: Repo private olduğu için teslimde değerlendiriciye erişim verilmeli.
275	- R50: Faz 1 oturumunun export'u henüz `ai-sessions/`'a eklenmedi.
276	- R48b: Hook, skill ve subagent'lar Faz 3'te kurulacak.
277	
278	### Faz 2 — Mimari ve teknik kararlar (2026-11-28 – 2026-11-29, tag `faz-2`)
279	
280	Bu kayıt Faz 3 kapanışında geriye dönük yazıldı; `faz-2` tag'i de o sırada Faz 2'nin son commit'ine (`c088473`) atıldı.
281	
282	**Yapılanlar**
283	
284	- `docs/architecture.md`: bileşenler ve sınırları, sequence diyagramları, ER modeli ve indeksler, durum makineleri ve geçiş tabloları, güvenlik sınırları ve secret'lar, kayıp ve çift gönderim senaryoları (§10).
285	- `DECISIONS.md`: D0–D16, her biri seçenekleri, gerekçesi ve bedeliyle.
286	- Bağımsız tasarım incelemesi (B1–B15) ve bulgularıyla yapılan revizyonlar.
287	
288	**Kararlar ve kayıt yerleri**
289	
290	| Karar | Kayıt yeri |
291	|---|---|
292	| D0–D15 kabul edildi (2026-11-28) | DECISIONS.md, Özet |
293	| D1–D4 kayıp ve çift gönderim senaryolarıyla revize edildi | D1–D4; architecture.md §10 |
294	| Bağımsız incelemenin bulgularıyla D1–D6, D8–D10, D12, D13 ve D15 revize edildi | DECISIONS.md, "Bağımsız tasarım incelemesi" |
295	| D16 (çalışma zamanı sınırları) eklendi; D13'e üretimde `If-Match` eklendi | D16, D13 |
296	
297	**Durum güncellemesi:** Faz 2 tasarım fazıydı; ürün kodu yoktu, R durumları değişmedi.
298	
299	**Kanıt:** Commit'ler `ad1cb55`–`c088473`; tag `faz-2` → `c088473`.
300	
301	### Faz 3 — İskelet ve geliştirme araçları (2026-11-29, tag `faz-3`)
302	
303	**Yapılanlar**
304	
305	- **İskelet (D17):** Go servisleri (api, worker, migrate-seed, mock-provider, mock-llm) ve health uçları; goose migration'ları ve bileşen başına DB rolleri; deterministik seed (5.000 kullanıcı, 20 uç durum, zaman kaydırma, yalnızca tamsayı aritmetiği); `.env`'siz açılan compose yığını; Vue iskeleti ve nginx proxy.
306	- **Testler:** internetsiz test projesi, race detector, gerçek Postgres; politika testleri (compose, Dockerfile, env eşleşmesi, dokümanlar, hook'lar, CI, skill ve agent frontmatter'ı).
307	- **AI araçları (R48b):** `.env` izin kuralları; bash-guard ve commit-gate hook'ları; ai-session-export, phase-close ve verify skill'leri; requirements-auditor ve code-reviewer subagent'ları.
308	- **Gizli bilgi korumaları ve CI (D18):** gitleaks pre-commit hook'u, `make secrets-scan`, GitHub Actions (lint, `make test`, compose smoke, secret scan).
309	- **CLAUDE.md:** değişmez kurallar, bitti tanımı, faz kapanışı kuralı.
310	- **Kapanış denetiminin bulgularıyla:** loglarda telefon ve e-posta maskeleme (R36e), web build bağlamında env dosyası dışlama, `make lint`'te vue-tsc (R40b), scrub'da Türkçe şifre sözcükleri.
311	
312	**Kararlar ve kayıt yerleri**
313	
314	| Karar | Kayıt yeri |
315	|---|---|
316	| İskelet: tek backend Dockerfile, distroless ve probe, digest'le sabit imajlar, deterministik seed, test düzeni | D17 |
317	| İlk denetimin bulgularıyla kod karara uyduruldu (seed tamsayı, docs-check, commit-gate fail-closed, PG* ortamı) | D17, revizyon |
318	| Çalışma zamanı sınırları ölçümle düzeltildi; kapanış denetimiyle maskeleme ve `.dockerignore` kodla uyumlu hâle geldi | D16, revizyonlar |
319	| Gizli bilgi katmanları ve CI; Claude Code sandbox'ı öneri olarak açık | D18 |
320	| Proje skill'lerini yalnızca kullanıcı başlatır; proje `/verify`'ı yerleşik olanın yerine geçer | CLAUDE.md, AI araçları |
321	| Faz ancak `/phase-close` ile kapanır; bitti tanımı | CLAUDE.md |
322	| Faz 2 kaydı geriye dönük yazıldı; `faz-2` tag'i `c088473`'e atıldı | Bu kayıt |
323	| Çalışma `ci/faz-3` dalında yapıldı; master'a alınışı kapanışın son adımı | Bu kayıt |
324	
325	**Kanıtlar** (`6f0b356`, temiz çalışma ağacı; aksi yazılmadıkça)
326	
327	| Kanıt | Sonuç |
328	|---|---|
329	| `make verify` | exit 0, 68 sn: lint 38 sn (golangci-lint, ESLint, vue-tsc, actionlint), test 13 sn, stack 17 sn (6/6 healthy, migrate-seed 0, smoke 12/12), api-smoke yok |
330	| `make test`, üç ardışık koşu | 13, 12, 12 sn; üçü de exit 0, her birinde 14 Go paketi ve 3 web testi (R43e, R43f) |
331	| Kasıtlı kırık testle `make test` (geçici klon, `4099ae3`) | exit 2; geride container yok (R43d) |
332	| `scripts/clean-clone-check.sh` (arm64) | exit 0, 29 sn: `.env`'siz up, port 8099 (`WEB_PORT`), smoke 12/12, yeniden başlatmada seed aynı (5.000 kullanıcı, 10.790 olay), klonda `make test` 14 paket (R42a, R42d, R42f, R49c) |
333	| `make docs-check`, `make scrub-check` | exit 0; 0 bulgu |
334	| `make secrets-scan` | git geçmişi 13 commit ve 104 dosya: sızıntı yok |
335	| GitHub Actions (ubuntu-24.04, amd64) | 46257073107, 46261172796, 46264755584: dört iş de success |
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/docs/requirements.md",
 "offset": 336,
 "limit": 200
}
```

#### Araç sonucu

```
336	| Seed altın digest | darwin/arm64, linux/arm64 ve linux/amd64 (emülasyon ve CI) aynı |
337	| Commit mesajları | 13 commit'in mesajlarında ASCII dışı karakter 0 (R41) |
338	| Git geçmişinde env dosyası | yalnızca `.env.example` (R51b) |
339	| Sürümler | yerel Docker Engine 29.9.3 (linux/arm64) ve Compose v5.7.1; CI ubuntu-24.04 runner (20261111.635) |
340	| Canlı denemeler | `.env` için Read, Write ve Edit reddedildi. bash-guard `cat .env`, kökten `grep -r`, `docker compose config`, `--no-verify`, `-n` ve `core.hooksPath` denemelerini engelledi. gitleaks pre-commit anahtarlı oturum kaydını reddetti, temizini kabul etti |
341	| Bağımsız denetim | requirements-auditor iki kez koştu (iskelet sonrası ve kapanış); bulgular D17 revizyonunda ve bu kayıtta |
342	
343	**Durum güncellemesi**
344	
345	| ID | Yeni durum | Kanıt |
346	|---|---|---|
347	| **R19** | kısmi | (a)–(e): TestShapeOfTheData, TestGenerateIsDeterministicAndPinned, TestRunIsIdempotent, TestConcurrentRunsLoadOnce, TestTimeShiftKeepsTheSampleBriefWorking, TestSampleBriefAudience (SMS 192, e-posta 215), TestEdgeCasesAreAtFixedIDs. (f): +90 500 0xx bloğunun kullanılmadığı bir varsayım (D17). |
348	| **R23** | tamam | TestSkeletonServices, TestReadinessFailsFastWithoutDatabase, TestReadinessFollowsTheDatabase, TestComposeRules, TestProbeExitCodes; smoke 12/12. |
349	| **R27** | kısmi | (b): TestSandboxHasNoEgress; test projesinde key yok. (a), (c) sonraki faz. |
350	| **R28** | kısmi | (a): TestEnvParity, TestGitignoreKeepsEnvFilesOut, TestSandboxHasNoDotEnv, TestResolve. Diğerleri sonraki faz. |
351	| **R36** | kısmi | (a): secrets-scan ve CI 0 bulgu, TestDockerignoresKeepEnvFilesOut. (e): TestPersonalDataIsMasked, TestMaskPersonal. İmaj taraması ve diğer alt kriterler sonraki faz. |
352	| **R40** | kısmi | (b): `make lint` 0 hata (golangci-lint, ESLint, vue-tsc). (a), (c) sonraki faz. |
353	| **R41** | kısmi | Arayüz Türkçe (app.spec.ts, smoke); API hataları İngilizce zarfla (TestUnknownAPIRouteIsJSON404); commit mesajları ASCII (13 commit, 0) ve commit-gate. Kod ve log dili yalnızca incelemeyle. |
354	| **R42** | kısmi | (a) arm64 temiz klon ve amd64 CI; (b) 6/6 healthy, migrate-seed 0; (c1) smoke; (d) temiz klonda yeniden başlatma; (e) README; (f) `WEB_PORT=8099` ile temiz klon. (c2) örnek akış sonraki faz. |
355	| **R43** | kısmi | (a1) 14 Go paketi ve web testleri; (b) yalnızca Docker ve make; (c) key'siz; (d) kırık testte exit 2; (e) üç ardışık koşu; (f) 12–13 sn. (a2) API uçtan uca sonraki faz. |
356	| **R48** | kısmi | (a): CLAUDE.md, docs-check. (b): hook'lar canlı denendi ve testli; requirements-auditor iki koşu; `/verify` ilk koşu (lint 17 sn, test 14 sn, stack 3 sn); phase-close ilk koşu (bu kayıt). ai-session-export koşmadı; code-reviewer'ın ilk koşusu Faz 4 kapanışında. |
357	| **R49** | kısmi | (a) README ve CLAUDE.md'de yalnızca make ve compose komutları; (b) docscheck testleri; (d) TestEnvParity. (c) iskelet README'siyle temiz klon geçti; tam README'yle teslimde tekrarlanacak. |
358	| **R50** | kısmi | (d): scrub kuralları ve testleri (TestDetects, Türkçe şifre sözcükleri dahil), `make scrub-check`. (a)–(c): dışa aktarım yok. |
359	| **R51** | kısmi | (b): gitleaks git geçmişi 0 bulgu; geçmişte env dosyası yalnızca `.env.example`. (a), (c) teslimde. |
360	| **R55** | kısmi | push ve PR tetikleyicisi, lint, `make test`, compose smoke, rozet (TestCIWorkflow, üç yeşil koşu). Kırmızı pipeline koşusu yok; örnek akış sonraki faz. |
361	
362	**Açık kalanlar**
363	
364	- R50: Faz 1–3 oturum kayıtları `ai-sessions/`'a eklenmedi; ai-session-export hiç koşmadı.
365	- R55: kırmızı bir CI koşusunun kaydı yok.
366	- R19f: seed telefon bloğu bir varsayım.
367	- R36a: imajlar taranmadı.
368	- D18: Claude Code sandbox'ı önerisi kullanıcı kararını bekliyor.
369	- Faz 4: örnek brief akışı (`scripts/api-smoke.sh`; R42c, R43a, R55) ve code-reviewer'ın ilk koşusu.
370	- R51a: repo erişimi teslimde verilecek.
371	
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
479	### Faz 5 — Dayanıklılık, gözlem, arayüz ve bonuslar (2026-11-30 – 2026-12-01, tag `faz-5`)
480	
481	**Hedef (kullanıcı):** Kalan bütün geliştirme işi bu fazda biter; sonrasında yalnızca bağımsız inceleme ve teslim (Faz 6) kalır.
482	
483	**Yapılanlar**
484	
485	- **M0–M1, gözlem ve test altyapısı:**
486	  - api ve worker'da `/metrics` (D25): gönderim sayaçları korunan yazımdan sonra, kuyruk gauge'ları DB'den, LLM ve HTTP serileri api'de; `make metrics`.
487	  - Loglarda `request_id`, `campaign_id` ve `message_id`.
488	  - `llm_calls.first_event_ms`.
489	  - testkit'te kesilebilir TCP proxy ve kill -9 gibi worker çökmesi; S1–S39'un her biri etiketli bir testle (`TestEveryScenarioHasATest`).
490	- **M2, dayanıklılık (D26):**
491	  - Çökme, sağlayıcı ve veritabanı kesintisi, %100 hata ve SIGTERM testleri; DB kopukluğunda 503 `UNAVAILABLE`.
492	  - `make chaos` (beş adım, her biri send-check'le) ve `make scale-check`.
493	  - Gönderim ve varış damgaları gerçek anlardan; send-check iki tarafın 1 sn tepesini yazar.
494	- **M3, LLM ve güvenlik:**
495	  - Refusal fallback varsayılan kapalı (D20).
496	  - LLM uçlarına istemci başına hız sınırı (R36g, D19).
497	  - LLM hata matrisi, AI kayıtları paneli (R32d).
498	  - `make image-scan` (Trivy, R36a), `make smoke-live` (R28f), tek LLM SDK politikası (R61), seed telefon bloğu kaynakla (R19f, D11).
499	- **M4, arayüz boşlukları:** R1b, R3c, R4a, R4f, R8d, R39a–f testleri; tarayıcıda 375 ve 320 px keşfi ve bulguların düzeltilmesi.
500	- **Hız sınırı düzeltmesi (D2):**
501	  - CI'da bir saniyede 104–106 istek görüldü.
502	  - Önce worker'ın kendi temposu eklendi (yerel GCRA).
503	  - Sonra slotlar DB saatinden worker saatine eşlendi (ortak zaman referansı, kullanıcı kararı).
504	- **M5, tarayıcı E2E (R57, D27):** Playwright ile örnek brief'ten `Tamamlandı`'ya; gönderim sırasında api yeniden başlatma; `make e2e`, `make screenshots`, CI işi ve verify'ın 5. adımı.
505	- **Bonuslar:**
506	  - Zamanlanmış gönderim (R52, D28).
507	  - Arayüzün yeniden tasarımı (D29).
508	  - Kullanıcının diline göre içerik (R54) ve her dilde A/B (R53): metin setleri (D30). Ayrı dalda (`dev/faz-5-bonus`) yapıldı, kullanıcı kararıyla `dev/faz-5`'e birleştirildi.
509	- **Akış denetimi (D31):**
510	  - Dört salt okunur denetim yapıldı; kullanıcı üç grubu seçti (takılma ve çökme, kullanıcı veri kaybı, canlı durum ve kapanış).
511	  - İncelemesinin seçilen bulguları düzeltildi.
512	- **Kapanış düzeltmeleri** (kullanıcının seçimiyle, önce kırmızı testle; D31):
513	  - Kaybolan plan ya da iptal yanıtının anahtarı değişmiş kampanyada yeniden kullanılmıyor.
514	  - İçerik kaydının 409'unda "Güncel hâlini yükle".
515	  - Açık gönder diyaloğu ve plan formu kaydedilmemiş içerikte kapalı.
516	
517	**Kararlar ve kayıt yerleri**
518	
519	| Karar | Kayıt yeri |
520	|---|---|
521	| Gözlem: metrics ve loglar | D25 |
522	| Dayanıklılık testleri ve `make chaos`; provider-down adımında enjekte hatalar kapalı | D26 ve revizyonu |
523	| Tarayıcı E2E | D27 |
524	| Zamanlanmış gönderim | D28, D8 revizyonu |
525	| Arayüz düzeni ve görsel sistem | D29 |
526	| Metin setleri, dil ve A/B; md5 bölmesi kalır, R53'ün "≤ %2" ölçütü D30'a göre revize | D30, R53 |
527	| Akış denetimi ve kod incelemeleri | D31; D7 ve D13 revizyonları |
528	| Hız sınırı: kesin damgalar, iki tarafın tepesi, worker temposu, ortak zaman referansı | D2, D24 revizyonları |
529	| Refusal fallback varsayılan kapalı | D20 revizyonu |
530	| LLM'e istemci başına hız sınırı (api'nin saatiyle, D9 istisnası) | D19, D9 revizyonları |
531	| D18 sandbox kapalı kalır; imaj taraması | D18 revizyonu |
532	| Mac uykusundaki saat sıçraması düzeltilmeyecek, yalnızca gözlem | Bu kayıt |
533	
534	**Kanıtlar** (kapanış kodu `db1edd7`; aksi yazılmadıkça)
535	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/docs/requirements.md",
 "offset": 535,
 "limit": 160
}
```

#### Araç sonucu

```
535	
536	| Kanıt | Sonuç |
537	|---|---|
538	| `make verify` | exit 0, 383 sn: lint 46 sn (golangci-lint, ESLint, vue-tsc, actionlint), test 127 sn, stack 9 sn (6/6 healthy, migrate-seed 0, smoke 13/13), api-smoke 135 sn (43 kontrol, 0 FAIL; örnek, demo ve bütün seed kampanyasında send-check; bütün seed'e gönder 18 ms), e2e 65 sn (1 passed, 16,8 sn) |
539	| `make test`, üç ardışık koşu | 127 (verify içinde), 158, 147 sn; üçü de exit 0, her birinde 30 Go paketi ve 210 web testi (R43e, R43f) |
540	| `make docs-check`, `make scrub-check` | exit 0; 0 bulgu |
541	| `make secrets-scan` | git geçmişi 39 commit ve commit'lenebilir dosyalar: sızıntı yok |
542	| GitHub Actions 46667217020 (`7ebdeb5`, ubuntu-24.04) | Yedi iş success: lint, make test, compose smoke, browser test, chaos, image scan, secret scan |
543	| chaos `rate` (CI, aynı koşu) | İki worker, iki kampanya aynı anda, hatalar kapalı (0 enjekte): kanal başına tepe gönderilen/varan 91/91; 2.000'i aşan kanalların ortalaması 89,4/sn (e-posta 6.987, SMS 6.356 mesaj); kendi 429'u 0; çift 0 (R15a–c, R37c) |
544	| chaos `kill-worker` (CI) | %30 civarında kill -9, 161 mesaj uçuşta; kira dolunca 161 mesaj yeniden alındı; `completed`, gönderildi = kabul, çift 0 (R35b, R35c, R16c) |
545	| chaos `provider-down` (CI) | Sağlayıcı 30 sn kapalı: `completed`, bir mesajın en çok 2 denemesi kesintiye düştü, kayıp 0, çift 0, tepe 95/94 (R35d) |
546	| chaos `db-down` (CI) | Postgres 20 sn kapalı: api 503, 1 sn'de kendiliğinden toparlandı, `completed`, çift 0 (R35e) |
547	| chaos `all-fail` (CI) | `completed_with_failures`, her mesaj 6. denemede `failed(exhausted)`, başka sonuç 0 (R35f) |
548	| api-smoke (CI, aynı koşu) | Örnek, demo ve bütün seed kampanyalarında send-check geçti; bütün seed'e (7.035 mesaj) gönder 17 ms (R14a); smoke-live mock'a karşı geçti (R28f) |
549	| Tarayıcı testi (CI, aynı koşu) | Örnek brief yeni kampanya sayfasından `Tamamlandı`'ya, gönderim sırasında api yeniden başlatıldı; 1 passed (16,3 sn) (R57, R20d) |
550	| `make scale-check` (yerel arm64) | 100.000 kullanıcı: bütün tabanın sayımı 0,96 sn (sınır 2 sn); gönder 0,22 sn, 139.454 mesaj gönderden 0,36 sn sonra kuyrukta (sınır 30 sn) (R37b; README'de) |
551	| Kapsam, `go test -cover` (yerel) | segment %80,3; content %90,7; dispatch %80,4; llm %89,6; jsonx %69,0 (R40c: jsonx eşiğin 1 puan altında) |
552	| Hız sınırının geçmişi (CI) | Düzeltmeden önce: ce6d5c1 demo SMS varış 104 (+5 sağlayıcı 429'u); a1bf432 örnek SMS 106/106 (+6). Sonra 7de2ef4 (46605299710): api-smoke ve chaos'ta 91–95, kendi 429'u 0 |
553	| Kırmızı CI koşuları | e1df6e0 (46581906202): chaos provider-down'da 1 SMS `failed` (enjekte hatalar açıktı; D26 revizyonu). ce6d5c1 ve a1bf432: yukarıdaki hız ihlalleri (D2) |
554	| Commit mesajları | Faz 5'in 14 commit'inde ASCII dışı karakter 0 (R41) |
555	| Git geçmişinde env dosyası | yalnızca `.env.example` (R51b) |
556	| Bağımsız denetim | requirements-auditor: fazın R kimlikleri alt madde düzeyinde (aşağıdaki tablo). code-reviewer: her kilometre taşında, denetim düzeltmelerinde (0 kritik, 0 yüksek, 7 orta, 10 düşük) ve kapanışta fazın 178 kod dosyasında (0 kritik, 0 yüksek, 3 orta, 3 düşük; ortalar düzeltildi) |
557	| `scripts/clean-clone-check.sh` (arm64, `db1edd7`) | exit 0, 144 sn: `.env`'siz up, smoke 13/13 (6/6 healthy, migrate-seed 0, postgres'in host portu yok, root süreç yok), ikinci up'ta seed yeniden yüklenmedi, klonda `make test`: 30 Go paketi ve 210 web testi (R42a, R42d, R49c) |
558	
559	**Durum güncellemesi**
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
571	| R19 | kısmi → tamam | (f) D11 revizyonu (BTK raporu), seed testleri |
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
617	## Ek A — İzlenebilirlik
618	
619	**C → R**
620	
621	| Case ifadesi | R |
622	|---|---|
623	| Uçtan uca: hedef kitle + SMS/e-posta, onay, gönderim, canlı durum | R1, R2, R7, R13, R14, R20, R44 |
624	| Kitleyi tanımlama, kanal metni, karakter limitleri | R2, R7, R8, R9 |
625	| "Gerisini Claude önerir, son kararı insan verir" | R5, R13 |
626	| Akış 1: segment kuralı + kaç kişiye gideceği | R2, R4 |
627	| Akış 2: SMS/e-posta stream | R7 |
628	| Örnek brief'teki ton ("Samimi ama kısa olsun") | R7f |
629	| Akış 3: önizleme, düzenleme, onay | R5, R11, R13 |
630	| Akış 4: kuyruk → mock provider | R14, R18 |
631	| Akış 5: dashboard | R20 |
632	| Gerçek kimseye mesaj yok; sahte alıcılar | R14d, R18, R19 |
633	| Kitle: backend doğrulaması, SQL değil | R3 |
634	| Kitle: kanal izni | R6 |
635	| İçerik: 160 / 80 | R8, R9 |
636	| İçerik: `{{first_name}}` | R10 |
637	| Gönderim: asenkron, 100/sn/kanal | R14, R15 |
638	| Gönderim: iki kez yok, retry | R16, R17 |
639	| Takip: canlı durum, metrics, health | R20, R21, R22, R23 |
640	| AI: yapılandırılmış JSON + backend kontrolü | R24, R25 |
641	| AI: mock LLM ile test | R27 |
642	| AI: "çıktısını güvenilir hale getir" | R24–R26, R30, R31 |
643	| Kaynaklar: `.env`, `.env.example` | R28 |
644	| Kaynaklar: seed | R19 |
645	| Kaynaklar: mock provider (hata, gecikme, 429) | R18 |
646	| Teknoloji: Vue, Go/PHP, serbest DB/kuyruk | R61, R47 |
647	| Teslim: repo, compose, make test, README, DECISIONS, ai-sessions | R51, R42, R43, R46, R47, R50 |
648	| Kapsam notu | §5, R46 |
649	| Bonus | R52–R55 |
650	| AI araçları kullanımı | R50 |
651	| Değerlendirme ağırlıkları | §5 |
652	| Teslim süresi 7 gün | R51 |
653	
654	**B → R**
655	
656	| Beklenti | R |
657	|---|---|
658	| Beklenen sistem (uçtan uca, gönderim yönetimi, canlı takip) | R1–R23 (R56, R58) |
659	| Teslim edilecekler | R42, R43, R46, R47, R50, R51 |
660	| Mimari: uyum, sorumluluk ayrımı, güvenlik, ölçeklenebilirlik, sürdürülebilirlik, sadelik, alternatifler | R36, R37, R40, R47 |
661	| AI çıktılarının doğruluğu ve güvenli işlenmesi | R12, R24, R25, R30, R31 |
662	| Veri doğrulama ve kullanıcı izinleri | R1, R3, R6, R11, R36b, Y1 |
663	| Eşzamanlı işlemler ve tekrar eden istekler | R16d, R33, R39b |
664	| Hata durumları, retry, dayanıklılık | R17, R26, R35 |
665	| Mesaj gönderim güvenilirliği | R14–R18 |
666	| Temel akışın uçtan uca çalışması | R44 |
667	| Olumlu + olumsuz testler | R45 |
668	| Çalıştırılabilir, doğrulanabilir testler | R43 |
669	| README ile ek müdahalesiz kurulum | R42, R49 |
670	| Mock servislerle key'siz test | R18, R27, R29 |
671	| FE–BE bütünlüğü | R39, R44 (R57) |
672	| Modülerlik, güncel dokümantasyon, AI yönergeleri, çalışan komutlar | R40, R46, R48, R49 |
673	| Önce core; uçtan uca özellik; README'de sınırlamalar | §5, R39f, R46 |
674	| AI oturum kayıtları | R50 |
675	| Kısıtlar: key yok, Go/Vue, dil | R27–R29, R41, R61 |
676	| Faz 1 kapanış notları | R7f, R9e, R12b, R48b; R tablolarındaki Durum sütunu |
677	
678	## Ek B — Review görüşmesinde beklenen sorular (yanıtları DECISIONS.md'de)
679	
680	- Neden Claude'a salt-okunur bir replikada SQL yazdırmadık?
681	- Gönderim "exactly-once" mı? Değilse nasıl "etkin olarak bir kez"?
682	- Hız sınırlayıcı worker'lar arasında nasıl paylaşılıyor; retry'lar bütçeye dahil mi?
683	- 1 milyon alıcıda ne olur (kitle çıkarımı, kuyruğa alma, 100/sn ile toplam süre)?
684	- Key olmadan prompt'ların çalıştığını nereden biliyorsunuz?
685	- İYS / "RET" ret metni 160 karakter sınırına nasıl sığar (Y25)?
686	- Claude ile insan ayrıştığında ne olur (yumuşak/sert kurallar, R13g)?
687	- Gerçek sağlayıcı idempotency desteklemiyorsa tekillik nasıl korunur (Y9)?
688	
```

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

### Araç çağrısı: Glob

```
{
 "pattern": "ai-sessions/**",
 "path": "~/Desktop/case_study_claude"
}
```

#### Araç sonucu

```
ai-sessions/README.md
```

### Araç çağrısı: Grep

```
{
 "pattern": "^#+ ",
 "path": "~/Desktop/case_study_claude/README.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
1:# Smart Campaign Composer
7:## Ön koşullar
13:## Çalıştırma
29:## LLM ve mock
58:## Gönderim ve hız sınırı
68:### Demo: hız sınırını görmek
76:### Gönderim bitince iki kontrol
95:### Dayanıklılık: `make chaos`
106:## Zamanlanmış gönderim
122:## Kullanıcının diline göre içerik
134:## Tarayıcı testi ve ekran görüntüleri
162:## Bilinen sınırlamalar
177:## Komutlar
202:## Geliştirme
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
13	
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
195	| `make scale-check` | 100.000 kullanıcıyla sayım ve kuyruğa alma süresini ayrı bir yığında ölçer. Son ölçüm (2026-12-01, yerel arm64): bütün tabanın sayımı 0,96 sn (sınır 2 sn); gönder 0,22 sn'de döndü, 139.454 mesaj gönderden 0,36 sn sonra kuyruktaydı (sınır 30 sn) (R37b) |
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

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 1,
 "limit": 50
}
```

#### Araç sonucu

```
1	# Teknik Kararlar
2	
3	**Belge durumu:** Kabul edildi (Faz 2, 2026-11-28). D0–D15'in hepsi kabul edildi. D2'de veritabanı satırı bilinçli olarak tutuldu; review notu D2'de. 2026-11-29: D1–D4 revize edildi (kayıp ve çift gönderim senaryoları: architecture.md §10). Aynı gün bağımsız tasarım incelemesinin bulgularıyla D1–D6, D8–D10, D12, D13 ve D15 revize edildi (bölüm: [Bağımsız tasarım incelemesi](#bağımsız-tasarım-incelemesi-2026-11-29)). Mimari genişletmenin ardından D16 (çalışma zamanı sınırları) eklendi ve D13 revize edildi. Faz 3'te D17 (iskelet) ve D18 (gizli bilgi korumaları ve CI) eklendi; D16 uygulamadaki ölçümlerle düzeltildi. Faz 4'te D19 (API sözleşmesi), D20 (LLM istemcisi ve çalıştırma döngüsü), D21 (mock-llm ve api-smoke), D22 (içerik ve doğruluk kontrolleri), D23 (akışlı içerik üretimi) ve D24 (gönderim hattı, iki kontrol, asenkron genişletme) eklendi; Faz 5'te D25 (gözlem), D26 (dayanıklılık testleri), D27 (tarayıcı testi), D28 (zamanlanmış gönderim), D29 (arayüz düzeni ve görsel sistem) ve D30 (metin setleri: kullanıcının diline göre içerik) eklendi; D0, D1, D2, D3, D4, D5, D6, D7, D8, D10, D13, D14, D15, D16, D19, D20, D21, D22 ve D24 revize edildi.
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
46	
47	---
48	
49	## D0 — Mimari seçeneği
50	
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/DECISIONS.md",
 "offset": 1088,
 "limit": 40
}
```

#### Araç sonucu

```
1088	## Review soruları (requirements.md Ek B)
1089	
1090	1. **Neden Claude'a salt-okunur bir replikada SQL yazdırmadık?** (D5)
1091	   - Salt-okunur SQL bile her sütunu okuyabilir; kişisel veriye erişim açılır.
1092	   - İzin filtresi sorgudan çıkarılabilir; pahalı sorgular servis dışı bırakmaya yol açabilir.
1093	   - Üretilen SQL'in anlamı doğrulanamaz ve kullanıcıya insan-okunur gösterilemez.
1094	   - DSL ise beyaz liste, kanonikleştirme, açıklanabilirlik ve zorunlu izin filtresi sağlar.
1095	2. **Gönderim "exactly-once" mı?** (D3) Ağ üzerinden kesin "bir kez" garanti edilemez.
1096	   - Teslim at-least-once'tır; idempotent alıcıyla birlikte etkin olarak bir kez olur.
1097	   - Belirsiz sonuçlar anahtar tekrarıyla çözülür; tekrarlar DB kısıtları ve korunan yazımlarla emilir.
1098	3. **Hız sınırlayıcı worker'lar arasında nasıl paylaşılıyor; retry'lar dahil mi?** (D2) Kanal başına tek bir Postgres satırı tüm worker'ların slotlarını dağıtır. Retry'lar da slot alır. Slot zamanları DB saatinden gelir; worker'lar göreli bekler.
1099	4. **1 milyon alıcıda ne olur?** (D1, D2, architecture.md §9)
1100	   - Kitle partilerle oluşturulur.
1101	   - 100/sn'de kanal başına yaklaşık 2,8 saat sürer.
1102	   - Sayılar indeksli toplu sorgudan, büyüdükçe sayaç tablolarından gelir.
1103	   - Hızlanmak için limitleyici anahtarı (sağlayıcı hesabı, kanal) olur ve rota sayısı artırılır.
1104	5. **Key olmadan prompt'ların çalıştığını nereden biliyorsunuz?** (D6) Prompt kalitesini bilmiyoruz; bunu açıkça sınırlama olarak yazıyoruz.
1105	   - Bildiklerimiz:
1106	     - istek biçiminin geçerli olduğu (mock gerçek API'nin 400'lerini döndürür);
1107	     - yanıtın doğru ayrıştırıldığı (wire uyumlu mock, SDK'nın kendi ayrıştırıcısı);
1108	     - geçersiz çıktının yakalandığı (doğrulama katmanı).
1109	   - Kalite için: key ile tek komutluk smoke test (R28f) ve golden brief değerlendirme seti (R59, bonus).
1110	6. **İYS / "RET" ret metni 160 karakter sınırına nasıl sığar?** (D15, Y25)
1111	   - Yapılandırılabilir SMS altbilgisi 160 sayımına dahildir.
1112	   - Prompt'a verilen karakter bütçesi altbilgi kadar düşer.
1113	   - Yasal süreç kapsam dışı.
1114	7. **Claude ile insan ayrıştığında ne olur?** (D8, D13, R13g)
1115	   - Son karar insanındır. İnsanın her düzenlemesi yeni bir sürüm olur ve aynı doğrulayıcılardan geçer.
1116	   - Yumuşak uyarılar gerekçeyle kabul edilebilir.
1117	   - Sert kurallar (160/80, izin, şema) hiçbir koşulda geçilemez.
1118	8. **Gerçek sağlayıcı idempotency desteklemiyorsa tekillik nasıl korunur?** (D3, D4)
1119	   - Retry'dan önce istemci referansıyla durum sorgulanır.
1120	   - Bu da yoksa belirsiz sonuçlarda retry yapılmaz (at-most-once): mesaj `failed(outcome_unknown)` olur ve mutabakata bırakılır.
1121	   - Bu, bir mesajı kaybetme riskini iki kez göndermeye tercih etmektir; izin ve itibar açısından doğru taraf budur.
1122	
1123	---
1124	
1125	## Bağımsız tasarım incelemesi (2026-11-29)
1126	
1127	- **Nasıl yapıldı:** Bu sohbeti görmeyen bir ajan yalnızca `docs/requirements.md`, `DECISIONS.md` ve `docs/architecture.md`'yi okudu. Görevi, tasarımın karşılamadığı gereksinimleri ve en zayıf noktasını bulmaktı.
```

### Araç çağrısı: Grep

```
{
 "pattern": "%2|% 2|R15a–c Faz 5|Faz 5'te|Faz 5'e",
 "path": "~/Desktop/case_study_claude/DECISIONS.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
3:[Omitted long matching line]
157:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).
198:    - Backoff 2 sn × 2ⁿ; n = `attempts` − 1 ve bağlantı hataları da sayılır (D1). Tavan 60 sn, ±%20 jitter, en fazla 6 deneme; ilk hatadan son denemeye kadar 50–75 sn.
267:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).
305:  - Sunucu tarafı refusal fallback'i ertelenmedi: Faz 4 planının 3. kararıyla açıktı (`LLM_REFUSAL_FALLBACK=on`, beta `server-side-fallback-2026-07-01`); Faz 5'te varsayılanı kapalı oldu (D20 revizyonu). Çağrılar SDK'nın beta ad alanından yapılır; fallback kapalıyken beta alanı ve başlığı gönderilmez.
379:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).
545:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).
731:- **Açık:** (c) sandbox önerisi kullanıcının kararını bekliyordu; Faz 5'te kapalı kalmasına karar verildi (aşağıdaki revizyon).
779:| Refusal fallback | Açık (Faz 5'te varsayılanı kapalıya çevrildi; aşağıdaki revizyon); `LLM_REFUSAL_FALLBACK=off` kapatır. Yedek modelin çıktısı da aynı doğrulayıcıdan geçer. Yanıtı veren model `llm_calls.served_model`'e, kullanıldığı da `fallback_used`'a yazılır ve arayüzde gösterilir | Kapalı: ret `LLM_REFUSED` ile biter | Gerçek modeldeki ret kullanıcıya hata yerine yanıt olarak döner. API alanı reddederse her çağrı 400 alır; o zaman değişkenle kapatılır (README) |
780:[Omitted long matching line]
881:- **Bedel:** api-smoke ve CI üç gönderimle (örnek brief, demo brief ve 7.035 mesajlık bütün seed) yaklaşık 2 dk uzar (verify'da api-smoke yaklaşık 145 sn). Gerçek zamanlı hız ölçümü testlerde değil (R15a–c Faz 5); api-smoke'ta dashboard'un istek/sn'si ve sağlayıcının en yoğun 1 sn'siyle görülür. Durum sorgusu slot almaz (D4).
948:  - **Karar (kullanıcı):** Adım, rate adımı gibi enjekte hataları kapatır; tek arıza kesintidir ve "completed" kontrolü kesin kalır. Backoff ±%20 sapmayla 2, 4, 8, 16 ve 32 sn olduğu için 6. deneme ilkinden en az 49,6 sn sonra gelir; 30 sn'lik kesinti tek başına bir mesajı tüketemez. Adım, kesintiye giden en fazla deneme sayısını da yazar. Denemelerin tükenmesini all-fail adımı sınar.
1052:| Bölme | Kişi başına `md5("<kampanya id>:<kullanıcı id>")`'nin ilk baytı tek ise B (`dispatch.Enqueue` SQL'de, `campaign.abBucket` önizlemede, aynı hesap). Seçim `messages.variant`'a yazılır | Kanal başına tam yarı yarıya bölme (`row_number`) | Kişi iki kanalda da aynı kolu alır ve yeniden genişletme aynı sonucu verir; test kirlenmez. Bedel: bölme rastgeledir, küçük kitlede kollar %50'den birkaç puan sapabilir (R53'ün "%2 içinde" ölçütü yalnızca büyük kitlede tutar); dashboard payı gösterir |
1077:  - Kullanıcı kararı: md5 bölmesi kalır, R53'ün "≤ %2" ölçütü D30'a göre revize edildi (requirements.md).
```

### Araç çağrısı: Grep

```
{
 "pattern": "R28d|S15|README",
 "path": "~/Desktop/case_study_claude/docs/architecture.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
403:| `lease_token`, `next_attempt_at` | `messages` | Her kiralamada yeni token | Sonuç yazımı `WHERE lease_token = $t` | Zombi worker'ın sonucu ezmesi (S15) |
475:- Worker'ın her yazımı `WHERE id = $id AND lease_token = $t AND status = 'in_flight'` koşuluyla yapılır; 0 satır etkilenirse sonuç atılır (S15).
558:| `ANTHROPIC_API_KEY` | `.env`; isteğe bağlı, yoksa mock-llm kullanılır | Yalnızca `api` | Loglar, hata yanıtları, `llm_calls`, frontend, imajlar, repo (R28d) |
566:- **Loglar:** slog işleyicisi kimlik bilgisi adlı alanları (`authorization`, `password`, `secret`, `token`, API ya da HMAC key) tümüyle gizler. Telefon ve e-posta adlı alanları maskeler: e-posta ilk harfini ve alan adını, telefon son iki hanesini korur (R36e, D16). SDK'nın istek dökümü kapalıdır. Log redaksiyonu `logx` testleriyle sınanır; frontend derleme çıktısında key deseni taraması R28d ile eklenecek.
671:| S15 | Takılan ("zombi") worker uyanıp eski sonucu yazar | Yanlış durum / çift sayım | Yazım kira token'ına bağlı: eski token hiçbir satırı güncellemez, sonuç atılır; metrikler (Faz 5) commit'ten sonra artacak (D1, D12) | Durum bozulmaz |
716:| K6 | Kampanyalar arası tekrar yok (Y8); farklı anahtarla iki kez oluşturulan kampanya da buna dahil | Aynı içerik aynı kişiye iki kez gidebilir | Bilinçli kapsam; README'ye |
717:| K7 | Yaklaşık 50 sn'yi aşan sağlayıcı kesintisi (retry ufku 50–75 sn) | Mesajlar `failed(exhausted)` olur, kendiliğinden yeniden kuyruğa girmez | Bilinçli sınır; README'ye |
718:| K8 | Gerçek sağlayıcı idempotency desteklemezse | Zaman aşımından sonra yapılan retry çift gönderebilir | Bilinçli kapsam (gerçek sağlayıcı yok; yol D3/D4'te yazılı); README'ye |
719:| K9 | Ortam varsayımları: izin kontrolü ile gönderim arasındaki kısa yarış (slot beklemesi kadar; normalde 1 sn'nin altında, en fazla kira süresi); Postgres'te `fsync` ve `synchronous_commit` açık; operatör tarafında çift teslim; aynı kişinin farklı adresleri | Kontrol dışı ya da varsayıma bağlı | README'ye |
721:K6–K9, README'nin son hâline (Faz 6) "Bilinen sınırlamalar" bölümü olarak taşınacak; bugünkü README bu bölümü henüz içermiyor.
```

### Araç çağrısı: Grep

```
{
 "pattern": "delivered|undelivered|webhook",
 "path": "~/Desktop/case_study_claude/backend",
 "-i": true,
 "output_mode": "files_with_matches"
}
```

#### Araç sonucu

```
Found 2 files
backend/go.mod
backend/go.sum
```

### Araç çağrısı: Grep

```
{
 "pattern": "^eval:|make eval",
 "path": "~/Desktop/case_study_claude",
 "output_mode": "content"
}
```

#### Araç sonucu

```
docs/requirements.md:130:| R59 | NF | LLM değerlendirme seti | 15–20 golden brief + beklenen kural; mock ile CI'da koşar, key varsa gerçek modelle doğruluk oranı raporlanır (ör. `make eval`) | T (C §Değerlendirme: LLM %25; B §Kısıtlar) | | Bonus | açık |
```

### Araç çağrısı: Grep

```
{
 "pattern": "\"cancelled\"|'cancelled'|Cancelled",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content",
 "head_limit": 30
}
```

#### Araç sonucu

```
No matches found
```

### Araç çağrısı: Grep

```
{
 "pattern": "cancel",
 "path": "~/Desktop/case_study_claude/backend/internal/campaign/state.go",
 "output_mode": "content"
}
```

#### Araç sonucu

```
32:	Unschedule     Action = "unschedule"      // cancel the plan
```

### Araç çağrısı: Grep

```
{
 "pattern": "func Test\\w*(ASCII|English|Turkish|Language)\\w*",
 "path": "~/Desktop/case_study_claude/backend",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/api/languages_test.go:50:func TestContentLanguagesOption(t *testing.T) {
backend/internal/api/languages_test.go:67:func TestTheEnglishSetIsCheckedAndRequired(t *testing.T) {
backend/internal/api/languages_test.go:102:func TestPreviewInTheRecipientsLanguage(t *testing.T) {
backend/internal/api/languages_test.go:136:func TestGenerateWritesTheEnglishSet(t *testing.T) {
backend/internal/api/languages_test.go:166:func TestTheDatabaseRefusesBadLanguagesAndSets(t *testing.T) {
backend/internal/content/sets_test.go:32:func TestEnglishFallbacks(t *testing.T) {
backend/internal/content/sets_test.go:46:func TestEnglishSystemLines(t *testing.T) {
backend/internal/content/sets_test.go:129:func TestEnglishUnsubscribeTextIsFlagged(t *testing.T) {
backend/internal/textx/textx_test.go:130:func TestStdlibCaseRulesAreNotTurkish(t *testing.T) {
backend/internal/textx/textx_test.go:142:func TestLowerASCIILeavesNonASCIIAlone(t *testing.T) {
backend/internal/worker/languages_test.go:17:func TestEnglishRecipientsGetTheEnglishSet(t *testing.T) {
backend/internal/worker/languages_test.go:93:func TestABSplitsEachLanguage(t *testing.T) {
```

### Araç çağrısı: Grep

```
{
 "pattern": "func (TestBriefRules|TestCreateIsIdempotent|TestListPagesNewestFirst|TestValidRuleIsAccepted|TestInvalidRulesAreRejectedWithPaths|TestBrainSampleBrief|TestSampleBriefRule|TestBrainPatterns|TestWarnings|TestUninterpretableBriefChangesNothing|TestGoldenSegmentRequest|TestCompiledSQLHoldsNoValues|TestInjectionValueStaysLiteral|TestCountMatchesTheReferenceQuery|TestSendQueuesTheReachableAudience|TestFrozenAudienceMatchesTheCount|TestApproveRefusesAnEmptyAudience|TestSendRollsBackAnEmptyAudience|TestRegenerateAfterEditingTheBrief|TestPutSegmentCountsTheAudience|TestBriefCannotBypassConsent|TestPrepareSkipsAndRendersOnce|TestFrozenAudienceIsWhatIsQueued|TestEdgeCasesAreAtFixedIDs|TestGenerateContentForTheSampleBrief|TestStreamDeliversEarlyAndOften|TestDiscardedDraftCarriesNoRawOutput|TestMidStreamErrorSavesNothing|TestContentClientDisconnect|TestContentRequestCarriesToneAndNoPersonalData|TestLimitsInTheWorstCase|TestPutContentChecks|TestContentScenariosForLimitsAndVariables|TestTheApprovedFooterGoesOut)\\(",
 "path": "~/Desktop/case_study_claude/backend",
 "output_mode": "content",
 "-o": true
}
```

#### Araç sonucu

```
backend/internal/api/api_test.go:154:func TestCreateIsIdempotent(
backend/internal/api/api_test.go:177:func TestBriefRules(
backend/internal/api/api_test.go:278:func TestPutSegmentCountsTheAudience(
backend/internal/api/api_test.go:369:func TestListPagesNewestFirst(
backend/internal/api/approve_test.go:133:func TestApproveRefusesAnEmptyAudience(
backend/internal/api/approve_test.go:298:func TestSendQueuesTheReachableAudience(
backend/internal/api/approve_test.go:391:func TestSendRollsBackAnEmptyAudience(
backend/internal/api/content_test.go:191:func TestMidStreamErrorSavesNothing(
backend/internal/api/content_test.go:214:func TestContentClientDisconnect(
backend/internal/api/content_test.go:246:func TestPutContentChecks(
backend/internal/api/content_test.go:281:func TestContentRequestCarriesToneAndNoPersonalData(
backend/internal/api/content_test.go:335:func TestDiscardedDraftCarriesNoRawOutput(
backend/internal/api/content_test.go:500:func TestGenerateContentForTheSampleBrief(
backend/internal/api/content_test.go:543:func TestContentScenariosForLimitsAndVariables(
backend/internal/api/segment_test.go:271:func TestUninterpretableBriefChangesNothing(
backend/internal/api/segment_test.go:289:func TestBriefCannotBypassConsent(
backend/internal/api/segment_test.go:559:func TestRegenerateAfterEditingTheBrief(
backend/internal/campaign/expand_test.go:105:func TestFrozenAudienceIsWhatIsQueued(
backend/internal/campaign/expand_test.go:284:func TestFrozenAudienceMatchesTheCount(
backend/internal/content/content_test.go:110:func TestLimitsInTheWorstCase(
backend/internal/dispatch/queue_test.go:199:func TestPrepareSkipsAndRendersOnce(
backend/internal/llm/runner_test.go:498:func TestGoldenSegmentRequest(
backend/internal/llm/runner_test.go:534:func TestSampleBriefRule(
backend/internal/llm/stream_test.go:225:func TestStreamDeliversEarlyAndOften(
backend/internal/mockllm/brain_test.go:20:func TestBrainSampleBrief(
backend/internal/mockllm/brain_test.go:32:func TestBrainPatterns(
backend/internal/seed/generate_test.go:92:func TestEdgeCasesAreAtFixedIDs(
backend/internal/segment/segment_test.go:55:func TestValidRuleIsAccepted(
backend/internal/segment/segment_test.go:67:func TestInvalidRulesAreRejectedWithPaths(
backend/internal/segment/segment_test.go:172:func TestCompiledSQLHoldsNoValues(
backend/internal/segment/segment_test.go:205:func TestCountMatchesTheReferenceQuery(
backend/internal/segment/segment_test.go:238:func TestInjectionValueStaysLiteral(
backend/internal/segment/segment_test.go:257:func TestWarnings(
backend/internal/worker/worker_test.go:372:func TestTheApprovedFooterGoesOut(
```

### Araç çağrısı: Grep

```
{
 "pattern": "func (TestSendOfTheWholeSeedIsQuick|TestExpandCreatesTheMessagesOnce|TestSlotsAreSpaced|TestBatchFitsTheLease|TestTwoWorkersShareTheLimit|TestAcceptOnceThenReplay|TestParallelSendsMakeOneRun|TestClassifyFollowsD4|TestBackoffIsDeterministicAndBounded|TestRetryAfterIsHonored|TestRejectionIsNotRetried|TestPermanentFailureStopsAtSix|TestFaultRollIsDeterministic|TestSameKeyWhileProcessingIs409|TestStaleReservationTakeover|TestLateAcceptAfterTakeoverIsRejected|TestStatusAndInspection|TestEnvParity|TestStatsAndEvents|TestGateRefusesForeignAndMalformedRequests|TestBrokenOutputIsRepairedThenRejected|TestRefusalIsNotRetried|TestInvalidOnceIsRepaired|TestGenerateShowsTheRepair|TestSQLInjectionInAGeneratedRuleIsRefused|TestSlowAnswerTimesOut|TestStreamTimers|TestRateLimitHonoursRetryAfter|TestSDKRetriesAreOff|TestAuthAndRejectedRequestsAreNotRetried|TestResolve|TestClientWireContract|TestGoldenContentRequest|TestContentBrain|TestStreamWireFormat|TestBrainDoesNotInvent|TestNoPersonalDataReachesTheLLM|TestCanonicalization|TestApproveReplayNeedsTheSameVersion|TestConcurrentEditsOneWins|TestConcurrentGenerationIsRefused|TestTransitionTable|TestMessageTransitionTable|TestMessageWritesFollowTheTable|TestStatusWritesOnlyInStateMachines|TestPersonalDataIsMasked|TestSampleBriefEndToEnd)\\(",
 "path": "~/Desktop/case_study_claude/backend",
 "output_mode": "content",
 "-o": true
}
```

#### Araç sonucu

```
backend/internal/api/api_test.go:103:func TestGateRefusesForeignAndMalformedRequests(
backend/internal/api/api_test.go:239:func TestConcurrentEditsOneWins(
backend/internal/api/api_test.go:319:func TestStatsAndEvents(
backend/internal/api/approve_test.go:222:func TestApproveReplayNeedsTheSameVersion(
backend/internal/api/approve_test.go:410:func TestParallelSendsMakeOneRun(
backend/internal/api/approve_test.go:468:func TestSendOfTheWholeSeedIsQuick(
backend/internal/api/segment_test.go:136:func TestConcurrentGenerationIsRefused(
backend/internal/api/segment_test.go:315:func TestNoPersonalDataReachesTheLLM(
backend/internal/api/segment_test.go:361:func TestSQLInjectionInAGeneratedRuleIsRefused(
backend/internal/api/segment_test.go:522:func TestGenerateShowsTheRepair(
backend/internal/campaign/expand_test.go:38:func TestExpandCreatesTheMessagesOnce(
backend/internal/campaign/state_test.go:10:func TestTransitionTable(
backend/internal/dispatch/classify_test.go:15:func TestMessageTransitionTable(
backend/internal/dispatch/classify_test.go:47:func TestClassifyFollowsD4(
backend/internal/dispatch/classify_test.go:78:func TestBackoffIsDeterministicAndBounded(
backend/internal/dispatch/classify_test.go:157:func TestBatchFitsTheLease(
backend/internal/dispatch/queue_test.go:158:func TestSlotsAreSpaced(
backend/internal/dispatch/queue_test.go:394:func TestMessageWritesFollowTheTable(
backend/internal/e2e/e2e_test.go:82:func TestSampleBriefEndToEnd(
backend/internal/llm/client_test.go:77:func TestClientWireContract(
backend/internal/llm/client_test.go:158:func TestSDKRetriesAreOff(
backend/internal/llm/runner_test.go:135:func TestBrokenOutputIsRepairedThenRejected(
backend/internal/llm/runner_test.go:180:func TestInvalidOnceIsRepaired(
backend/internal/llm/runner_test.go:198:func TestRefusalIsNotRetried(
backend/internal/llm/runner_test.go:251:func TestRateLimitHonoursRetryAfter(
backend/internal/llm/runner_test.go:304:func TestAuthAndRejectedRequestsAreNotRetried(
backend/internal/llm/runner_test.go:347:func TestSlowAnswerTimesOut(
backend/internal/llm/stream_test.go:137:func TestStreamTimers(
backend/internal/llm/stream_test.go:260:func TestGoldenContentRequest(
backend/internal/llmprovider/llmprovider_test.go:9:func TestResolve(
backend/internal/logx/logx_test.go:50:func TestPersonalDataIsMasked(
backend/internal/mockllm/brain_test.go:65:func TestBrainDoesNotInvent(
backend/internal/mockllm/stream_test.go:77:func TestStreamWireFormat(
backend/internal/mockllm/stream_test.go:173:func TestContentBrain(
backend/internal/mockprovider/provider_test.go:115:func TestAcceptOnceThenReplay(
backend/internal/mockprovider/provider_test.go:135:func TestSameKeyWhileProcessingIs409(
backend/internal/mockprovider/provider_test.go:162:func TestStaleReservationTakeover(
backend/internal/mockprovider/provider_test.go:187:func TestLateAcceptAfterTakeoverIsRejected(
backend/internal/mockprovider/provider_test.go:231:func TestFaultRollIsDeterministic(
backend/internal/mockprovider/provider_test.go:335:func TestStatusAndInspection(
backend/internal/policy/env_test.go:14:func TestEnvParity(
backend/internal/policy/statewrites_test.go:21:func TestStatusWritesOnlyInStateMachines(
backend/internal/segment/segment_test.go:152:func TestCanonicalization(
backend/internal/worker/worker_test.go:121:func TestPermanentFailureStopsAtSix(
backend/internal/worker/worker_test.go:136:func TestRetryAfterIsHonored(
backend/internal/worker/worker_test.go:230:func TestTwoWorkersShareTheLimit(
backend/internal/worker/worker_test.go:331:func TestRejectionIsNotRetried(
```

### Araç çağrısı: Grep

```
{
 "pattern": "func (TestShapeOfTheData|TestGenerateIsDeterministicAndPinned|TestRunIsIdempotent|TestConcurrentRunsLoadOnce|TestTimeShiftKeepsTheSampleBriefWorking|TestSampleBriefAudience|TestSkeletonServices|TestReadinessFailsFastWithoutDatabase|TestReadinessFollowsTheDatabase|TestComposeRules|TestProbeExitCodes|TestSandboxHasNoEgress|TestGitignoreKeepsEnvFilesOut|TestSandboxHasNoDotEnv|TestDockerignoresKeepEnvFilesOut|TestMaskPersonal|TestUnknownAPIRouteIsJSON404|TestDetects|TestCIWorkflow|TestListLengthsAreCountedAsSent|TestSendSkipsAClosedChannel|TestCrashAndRestartInTheMiddleOfALargeSend|TestAPIRestartDuringASend|TestWorkerDiesBeforeTheResponse|TestProviderOutageIsRetried|TestABackingOffMessageDoesNotBlockTheOthers|TestWorkerMetricsMatchTheDatabase|TestMetricsAreDocumented|TestTheAPIKeyNeverLeaves|TestTheCampaignListsItsLLMCalls|TestShutdownReleasesWaitingMessages|TestEveryRequestLogLineCarriesTheRequestID|TestWorkerDiesBeforeWritingTheResult|TestEveryScenarioHasATest|TestABSplitsEachLanguage|TestEnglishRecipientsGetTheEnglishSet|TestOnlyTheAnthropicSDKIsAnLLMClient|TestErrorCodesDocumented|TestLLMMetricsMatchTheCallRecords|TestCommitGate|TestBashGuard)\\(",
 "path": "~/Desktop/case_study_claude/backend",
 "output_mode": "content",
 "-o": true
}
```

#### Araç sonucu

```
backend/cmd/probe/main_test.go:10:func TestProbeExitCodes(
backend/internal/api/approve_test.go:364:func TestSendSkipsAClosedChannel(
backend/internal/api/llm_calls_test.go:15:func TestTheCampaignListsItsLLMCalls(
backend/internal/api/logs_test.go:50:func TestEveryRequestLogLineCarriesTheRequestID(
backend/internal/api/logs_test.go:95:func TestTheAPIKeyNeverLeaves(
backend/internal/api/metrics_test.go:15:func TestLLMMetricsMatchTheCallRecords(
backend/internal/api/scenarios_test.go:106:func TestAPIRestartDuringASend(
backend/internal/devtools/scrub/scrub_test.go:31:func TestDetects(
backend/internal/httpx/httpx_test.go:64:func TestReadinessFailsFastWithoutDatabase(
backend/internal/logx/logx_test.go:100:func TestMaskPersonal(
backend/internal/migrateseed/migrateseed_test.go:38:func TestRunIsIdempotent(
backend/internal/migrateseed/migrateseed_test.go:54:func TestConcurrentRunsLoadOnce(
backend/internal/migrateseed/migrateseed_test.go:91:func TestTimeShiftKeepsTheSampleBriefWorking(
backend/internal/migrateseed/migrateseed_test.go:139:func TestSampleBriefAudience(
backend/internal/policy/bashguard_test.go:46:func TestBashGuard(
backend/internal/policy/ci_test.go:30:func TestCIWorkflow(
backend/internal/policy/commitgate_test.go:19:func TestCommitGate(
backend/internal/policy/compose_test.go:10:func TestComposeRules(
backend/internal/policy/dockerignore_test.go:11:func TestDockerignoresKeepEnvFilesOut(
backend/internal/policy/docs_test.go:41:func TestSandboxHasNoEgress(
backend/internal/policy/docs_test.go:57:func TestSandboxHasNoDotEnv(
backend/internal/policy/errorcodes_test.go:48:func TestErrorCodesDocumented(
backend/internal/policy/gitignore_test.go:10:func TestGitignoreKeepsEnvFilesOut(
backend/internal/policy/metrics_test.go:11:func TestMetricsAreDocumented(
backend/internal/policy/scenarios_test.go:51:func TestEveryScenarioHasATest(
backend/internal/policy/stack_test.go:13:func TestOnlyTheAnthropicSDKIsAnLLMClient(
backend/internal/seed/generate_test.go:23:func TestGenerateIsDeterministicAndPinned(
backend/internal/seed/generate_test.go:48:func TestShapeOfTheData(
backend/internal/segment/segment_test.go:112:func TestListLengthsAreCountedAsSent(
backend/internal/skeleton/skeleton_test.go:44:func TestSkeletonServices(
backend/internal/skeleton/skeleton_test.go:67:func TestUnknownAPIRouteIsJSON404(
backend/internal/skeleton/skeleton_test.go:95:func TestReadinessFollowsTheDatabase(
backend/internal/worker/crash_test.go:100:func TestWorkerDiesBeforeTheResponse(
backend/internal/worker/crash_test.go:153:func TestWorkerDiesBeforeWritingTheResult(
backend/internal/worker/crash_test.go:196:func TestCrashAndRestartInTheMiddleOfALargeSend(
backend/internal/worker/crash_test.go:219:func TestProviderOutageIsRetried(
backend/internal/worker/crash_test.go:270:func TestABackingOffMessageDoesNotBlockTheOthers(
backend/internal/worker/languages_test.go:17:func TestEnglishRecipientsGetTheEnglishSet(
backend/internal/worker/languages_test.go:93:func TestABSplitsEachLanguage(
backend/internal/worker/metrics_test.go:48:func TestWorkerMetricsMatchTheDatabase(
backend/internal/worker/worker_test.go:209:func TestShutdownReleasesWaitingMessages(
```

### Araç çağrısı: Glob

```
{
 "pattern": "web/**/*.{spec.ts,e2e.ts}",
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
web/e2e/sample-brief.e2e.ts
web/src/__tests__/app.spec.ts
web/src/__tests__/font.spec.ts
web/src/__tests__/ui-gaps.spec.ts
web/src/__tests__/redesign.spec.ts
web/src/__tests__/content-stream.spec.ts
web/src/__tests__/languages.spec.ts
web/src/__tests__/send-flow.spec.ts
web/src/__tests__/audit.spec.ts
```

### Araç çağrısı: Grep

```
{
 "pattern": "^\\| S\\d+ \\|",
 "path": "~/Desktop/case_study_claude/docs/architecture.md",
 "output_mode": "count"
}
```

#### Araç sonucu

```
docs/architecture.md:39

Found 39 total occurrences across 1 file.
```

### Araç çağrısı: Grep

```
{
 "pattern": "reason IN|Reason\\w* *= *\"",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content",
 "head_limit": 40
}
```

#### Araç sonucu

```
backend/internal/llmprovider/llmprovider.go:23:	ReasonNoAPIKey      = "no_api_key"
backend/internal/llmprovider/llmprovider.go:24:	ReasonAPIKeyPresent = "api_key_present"
backend/internal/llmprovider/llmprovider.go:25:	ReasonForcedMock    = "forced_mock"
backend/internal/llmprovider/llmprovider.go:26:	ReasonForcedClaude  = "forced_claude"
backend/internal/migrations/00003_campaigns_and_queue.sql:163:    CHECK (status <> 'failed' OR reason IN ('rejected', 'exhausted', 'outcome_unknown', 'render_limit', 'payload_mismatch')),
backend/internal/migrations/00003_campaigns_and_queue.sql:164:    CHECK (status <> 'skipped' OR reason IN ('no_consent', 'invalid_contact')),
backend/internal/mockllm/brain.go:35:const uninterpretableReason = "Mock bu brief'i yorumlayamadı: şehir, dil, sepete ekleme ya da satın alma ölçütü bulunamadı."
backend/internal/mockllm/mockllm.go:414:			r.Status, r.Reason = "ok", ""
backend/internal/segment/validate.go:24:	CodeReasonMissing  = "REASON_MISSING"
backend/internal/segment/validate.go:247:		r.Reason = ""
```

### Araç çağrısı: Grep

```
{
 "pattern": "FIFO|adil|round-robin",
 "path": "~/Desktop/case_study_claude/DECISIONS.md",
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
 "pattern": "ORDER BY",
 "path": "~/Desktop/case_study_claude/backend/internal/dispatch",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/dispatch/enqueue.go:30:		SELECT `+cid+`::uuid, `+name+`::text, coalesce(array_agg(x.id ORDER BY x.id), '{}'),
backend/internal/dispatch/enqueue.go:31:		       coalesce(array_agg(x.address ORDER BY x.id), '{}')
backend/internal/dispatch/enqueue.go:35:		      ORDER BY `+ch.Address+`, u.id) x
backend/internal/dispatch/queue.go:41:		ORDER BY next_attempt_at, id
backend/internal/dispatch/queue_test.go:312:	if err := d.Admin.QueryRow(ctx, `SELECT (array_agg(id::text ORDER BY id))[1], (array_agg(id::text ORDER BY id))[2]
```

### Araç çağrısı: Grep

```
{
 "pattern": "Değerli Müşterimiz|first_name|last_name|\"city\"",
 "path": "~/Desktop/case_study_claude/backend/internal/content/sets.go",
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
 "pattern": "Değerli Müşterimiz",
 "path": "~/Desktop/case_study_claude/backend/internal/content",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/content/message_test.go:35:	if err != nil || !strings.HasPrefix(sms.Text, "Değerli Müşterimiz, ") {
backend/internal/content/render_test.go:26:		{"empty first name", map[string]string{"first_name": "", "last_name": "Yılmaz", "city": "İstanbul"}, "Merhaba Değerli Müşterimiz Yılmaz, İstanbul"},
backend/internal/content/render_test.go:27:		{"missing value", map[string]string{"last_name": "Kaya"}, "Merhaba Değerli Müşterimiz Kaya, şehriniz"},
backend/internal/content/render_test.go:28:		{"value looks like a template", map[string]string{"first_name": "{{last_name}}", "last_name": "Şablon", "city": "Bursa"}, "Merhaba Değerli Müşterimiz Şablon, Bursa"},
backend/internal/content/render_test.go:85:		{"brace before the variable", "{{{first_name}}", map[string]string{"first_name": "{Ali"}, "{Değerli Müşterimiz"},
backend/internal/content/render_test.go:86:		{"brace after the variable", "{{first_name}}}", map[string]string{"first_name": "Ali}"}, "Değerli Müşterimiz}"},
backend/internal/content/render_test.go:87:		{"two values meet", "{{first_name}}{{city}}", map[string]string{"first_name": "a{", "city": "{b"}, "Değerli Müşterimizşehriniz"},
backend/internal/content/sets_test.go:36:	if got := content.RenderLang("Merhaba {{first_name}}!", map[string]string{}, "tr"); got != "Merhaba Değerli Müşterimiz!" {
backend/internal/content/sets_test.go:39:	// "Valued customer" is 15 code points, "Değerli Müşterimiz" 18.
backend/internal/content/template.go:21:	{Name: "first_name", Fallback: "Değerli Müşterimiz"},
backend/internal/content/template.go:30:	"tr": {"first_name": "Değerli Müşterimiz", "last_name": "", "city": "şehriniz"},
```

### Araç çağrısı: Grep

```
{
 "pattern": "TIMEOUT|_MS\"|_SECONDS\"",
 "path": "~/Desktop/case_study_claude/backend/internal/config/config.go",
 "output_mode": "content",
 "-A": 2
}
```

#### Araç sonucu

```
57:	{Name: "MOCK_LLM_CHUNK_DELAY_MS", Default: "80", Services: []Service{MockLLM}, Description: "Delay between the streamed chunks of mock-llm, in milliseconds."},
58-	{Name: "SMS_FOOTER", Default: "", Services: []Service{API}, Description: "Fixed SMS footer (e.g. an opt-out text); it counts toward the 160 limit (Y25)."},
59-	{Name: "PUBLIC_BASE_URL", Default: "http://127.0.0.1:8088", Services: []Service{API, Worker}, Description: "Base URL of the links in messages (the unsubscribe page, D15)."},
--
65:	{Name: "MOCK_PROVIDER_TIMEOUT_PERCENT", Default: "1", Services: []Service{MockProvider}, Description: "Share of requests the mock provider accepts but answers too late, in percent (R18f)."},
66:	{Name: "MOCK_PROVIDER_LATENCY_MS", Default: "50-500", Services: []Service{MockProvider}, Description: "Response latency range of the mock provider in milliseconds, min-max (R18f)."},
67-	{Name: "MOCK_PROVIDER_RATE_LIMIT", Default: "100", Services: []Service{MockProvider}, Description: "The mock provider's own limit per channel in any 1 s window; above it it answers 429 (R18b)."},
68-	{Name: "MOCK_PROVIDER_SEED", Default: "20261128", Services: []Service{MockProvider}, Description: "Seed of the mock provider's deterministic fault decisions (R18c)."},
```

### Araç çağrısı: Grep

```
{
 "pattern": "(Timeout|Idle|FirstEvent|Total)\\w*\\s*=\\s*\\d+\\s*\\*\\s*time",
 "path": "~/Desktop/case_study_claude/backend/internal/llm",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/llm/runner.go:55:	DefaultCallTimeout = 30 * time.Second
backend/internal/llm/runner.go:56:	DefaultStepTimeout = 100 * time.Second
backend/internal/llm/runner.go:64:const RecordTimeout = 5 * time.Second
```

### Araç çağrısı: Grep

```
{
 "pattern": "time\\.Second",
 "path": "~/Desktop/case_study_claude/backend/internal/llm/stream.go",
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
 "pattern": "(FirstText|Idle|Total|FirstByte)\\w*\\s*(=|:)\\s*\\d+\\s*\\*?\\s*time",
 "path": "~/Desktop/case_study_claude/backend/internal",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/api/llm_errors_test.go:92:				Stream: llm.StreamTimers{FirstActivity: 300 * time.Millisecond, Idle: 300 * time.Millisecond, Total: time.Second}})
backend/internal/httpx/httpx.go:29:		IdleTimeout:       120 * time.Second,
backend/internal/llm/runner.go:90:var DefaultStreamTimers = StreamTimers{FirstActivity: 20 * time.Second, Idle: 15 * time.Second, Total: 90 * time.Second}
backend/internal/llm/stream_test.go:145:		{"no first byte", "slow_stream", 2 * time.Second, llm.StreamTimers{FirstActivity: 300 * time.Millisecond, Idle: 300 * time.Millisecond, Total: 5 * time.Second}, "first_event_timeout"},
backend/internal/llm/stream_test.go:146:		{"stalls after text", "stall", 2 * time.Second, llm.StreamTimers{FirstActivity: time.Second, Idle: 300 * time.Millisecond, Total: 5 * time.Second}, "idle_timeout"},
backend/internal/llm/stream_test.go:147:		{"pings keep it alive", "ping_gap", 2 * time.Second, llm.StreamTimers{FirstActivity: time.Second, Idle: time.Second, Total: 5 * time.Second}, ""},
backend/internal/llm/stream_test.go:148:		{"silent thinking is not idle", "slow_thinking", 800 * time.Millisecond, llm.StreamTimers{FirstActivity: time.Second, Idle: 300 * time.Millisecond, Total: 5 * time.Second}, ""},
backend/internal/llm/stream_test.go:149:		{"too long in all", "slow_thinking", 1500 * time.Millisecond, llm.StreamTimers{FirstActivity: time.Second, Idle: 300 * time.Millisecond, Total: 600 * time.Millisecond}, "total_timeout"},
backend/internal/provider/client.go:67:		IdleConnTimeout:     30 * time.Second,
backend/internal/testkit/stack.go:98:		timers = llm.StreamTimers{FirstActivity: 3 * time.Second, Idle: 3 * time.Second, Total: 15 * time.Second}
```

### Araç çağrısı: Grep

```
{
 "pattern": "giriş|yetki|kapsam dışı|Kapsam|fırsat|mimari|env tablosu|ANTHROPIC",
 "path": "~/Desktop/case_study_claude/README.md",
 "-i": true,
 "output_mode": "content"
}
```

#### Araç sonucu

```
19:`.env` dosyası gerekmez. `ANTHROPIC_API_KEY` tanımlı değilse mock LLM kullanılır. Ayarlanabilen değişkenler `.env.example` dosyasındadır.
31:- `ANTHROPIC_API_KEY` yoksa mock-llm kullanılır; arayüzdeki rozet etkin sağlayıcıyı gösterir. Mock'a sessiz geçiş yoktur: `LLM_PROVIDER=claude` key olmadan açılmaz.
212:Mimari ve kararlar: [docs/architecture.md](docs/architecture.md), [DECISIONS.md](DECISIONS.md).
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/scripts/clean-clone-check.sh"
}
```

#### Araç sonucu

```
1	#!/bin/sh
2	# R49c: clones the committed state into a temporary directory and follows the
3	# documented steps there: `docker compose up` without a .env file, the smoke
4	# checks, a restart that must not reload the seed (R42d) and `make test`.
5	# Uncommitted changes are deliberately left out, so a missing go.sum, lockfile
6	# or doc file is caught.
7	# `up -d --wait` stands in for the README's foreground `docker compose up`, so
8	# the script can go on; the services and their start order are the same.
9	# Needs docker, git, make and curl. Uses its own compose project and port.
10	set -eu
11	
12	repo=$(git rev-parse --show-toplevel)
13	work=$(mktemp -d)
14	project=scc-clean
15	port=${CLEAN_WEB_PORT:-8099}
16	
17	cleanup() {
18		if [ -d "$work/repo" ]; then
19			(cd "$work/repo" && WEB_PORT=$port docker compose -p "$project" down -v --remove-orphans >/dev/null 2>&1) || true
20		fi
21		rm -rf "$work"
22	}
23	trap cleanup EXIT INT TERM
24	
25	git clone --quiet "file://$repo" "$work/repo"
26	cd "$work/repo"
27	
28	echo "== docker compose up (no .env)"
29	WEB_PORT=$port docker compose -p "$project" up -d --build --wait --wait-timeout 300 \
30		postgres mock-llm mock-provider api worker web
31	
32	echo "== smoke"
33	WEB_PORT=$port COMPOSE_PROJECT_NAME=$project sh scripts/smoke.sh
34	
35	echo "== restart: the second up must not reload the seed (R42d)"
36	counts() {
37		docker compose -p "$project" exec -T postgres psql -U scc_migrator -d scc -Atc \
38			"SELECT (SELECT count(*) FROM users) || ' users, ' || (SELECT count(*) FROM user_events) || ' events'"
39	}
40	before=$(counts)
41	WEB_PORT=$port docker compose -p "$project" down
42	WEB_PORT=$port docker compose -p "$project" up -d --wait --wait-timeout 300 \
43		postgres mock-llm mock-provider api worker web
44	after=$(counts)
45	echo "before: $before; after: $after"
46	if [ "$before" != "$after" ]; then
47		echo "the second up changed the seed data"
48		exit 1
49	fi
50	if ! docker compose -p "$project" logs --no-log-prefix migrate-seed | grep -q '"seed_loaded":false'; then
51		echo "the second up loaded the seed again"
52		exit 1
53	fi
54	
55	echo "== make test"
56	make test TEST_PROJECT=scc-clean-test
57	
58	echo "clean clone check passed"
59	
```

### Araç çağrısı: Grep

```
{
 "pattern": "^  [a-z-]+:$|name:",
 "path": "~/Desktop/case_study_claude/.github/workflows/ci.yml",
 "output_mode": "content",
 "head_limit": 30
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

[Showing results with pagination = limit: 30]
```

### Araç çağrısı: Grep

```
{
 "pattern": "approved_by|demo",
 "path": "~/Desktop/case_study_claude/backend/internal/campaign",
 "output_mode": "content",
 "head_limit": 10
}
```

#### Araç sonucu

```
backend/internal/campaign/approve.go:69:	ApprovedBy       string         `json:"approved_by"`
backend/internal/campaign/approve.go:89:const Actor = "demo-operator"
backend/internal/campaign/approve.go:252:		approved_by = $7, approved_at = clock.app_now(), approval_note = $8, updated_at = clock.app_now()
backend/internal/campaign/repo.go:73:	content_version_id::text, approved_version, approved_at, approved_channels, approved_sms_footer, approved_by,
backend/internal/campaign/repo.go:176:		approved_by = NULL, approved_at = NULL, approval_note = NULL,
```

### Araç çağrısı: Grep

```
{
 "pattern": "UCS|GSM|parça",
 "path": "~/Desktop/case_study_claude/README.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
309:  - ş, ğ, ı gibi harfler içeren bir SMS gerçek operatörde UCS-2'ye düşer: parça başına 70 karakter (birleşik mesajda 67).
310:  - Bugün sınır 160 kod noktasıdır ve parça sayısı arayüzde yalnızca bilgi olarak gösterilir.
311:  - Maliyet hesabı, GSM-7'ye uygun yazım önerisi ya da parça sınırı yok.
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/README.md",
 "offset": 1,
 "limit": 30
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
````

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/README.md",
 "offset": 30
}
```

#### Araç sonucu

````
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
90	Her serviste iki sağlık ucu var. compose bunları healthcheck olarak kullanır; `docker compose ps` her servisin durumunu gösterir.
91	
92	| Adres | Nerede | Ne döner |
93	|---|---|---|
94	| `GET /healthz` | web (host'tan: <http://127.0.0.1:8088/healthz>) | `200 ok`; nginx ayakta |
95	| `GET /healthz` | api, worker, mock-provider, mock-llm (iç ağ, port 8080) | `200 {"status":"ok","service":"<ad>"}`: süreç ayakta |
96	| `GET /readyz` | api, worker, mock-provider (iç ağ) | Veritabanına ulaşılıyorsa `200 {"status":"ok","checks":{"database":"ok"}}`, değilse `503 {"status":"unavailable",…}` |
97	| `GET /metrics` | api ve worker (iç ağ) | Prometheus metin biçimi: `scc_*` serileri ve Go çalışma zamanı serileri |
98	
99	İç uçlar host'a ve nginx'e açık değildir (`/readyz`, `/metrics` dışarıdan 404). Bakmak için:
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
131	- **AI kayıtları:** Kampanya sayfasındaki "AI kayıtları" bölümü her model çağrısının deneme sayısını, sonucunu, süresini, token'larını, doğrulama hatalarını ve ham çıktısını (yalnızca metin olarak) gösterir.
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
291	- **Sağlayıcı sahte; test ortamında veritabanımızı paylaşır.** Mock sağlayıcı anahtar deposunu ve istek kaydını aynı Postgres'te, ayrı şemada tutar. `make chaos`'un db-down adımında sağlayıcı da kayıt yazamaz; o adımda istek sayısı karşılaştırılmaz.
292	- **Doğruluk kontrollerinin dil sınırı.** Tarih ve "son gün" kontrolleri yalnızca Türkçe ifadeleri tanır. Oran, tutar, bağlantı ve kupon kontrolleri iki dilde de çalışır. Yazıyla yazılmış sayılar tanınmaz.
293	- **Zamanlanmış gönderimin dakikliği ölçülmedi.** Worker saniyede bir kontrol eder. Testler saati ileri alarak çalışır; gerçek başlama sapması (hedef ±5 sn) ayrıca ölçülmedi.
294	- **Uyku ve saat sıçraması.** Docker'ın sanal makinesi askıya alınıp uyandığında (ör. dizüstünün kapağı kapanınca) veritabanı saati ileri atlar. O anda süren bir gönderimde hız sınırı aşılabilir ve bazı mesajlar 5 dk sınırını geçip başarısız olabilir. Bir kez gözlendi; normal çalışmada olmayan bir durum olduğu için düzeltilmedi.
295	- **İmaj taraması yalnızca zafiyetlere bakar.** Git geçmişi ve dosyalar gitleaks ile gizli bilgi için taranır; imajların içi gizli bilgi için taranmaz.
296	- **Çekirdek paketlerin test kapsamı:** segment %80, content %91, dispatch %80, llm %90; `jsonx` %69 (hedef %70).
297	
298	## Geliştirme fırsatları
299	
300	**Sektörde olup kapsam dışı bırakılanlar:**
301	- **Kendine test gönderimi:** Onaydan önce metnin pazarlamacının kendi telefonuna ve adresine gönderilmesi. Bugün yalnızca ekranda önizleme var.
302	- **Kişi başına sıklık sınırı:** Aynı kişiye belirli bir sürede en fazla N mesaj. Bugün iki ayrı kampanya aynı kişiye arka arkaya gidebilir.
303	- **Sessiz saatler:** Gece saatlerinde gönderimin ertelenmesi. Bugün gönderim, ya da planlanan an, saate bakmaz.
304	- **İYS ve SMS'teki ret talimatı:**
305	  - Türkiye'de ticari ileti için İleti Yönetim Sistemi'ne (İYS) kayıtlı izin ve SMS'te ücretsiz ret yolu gerekir.
306	  - Bugün izin seed'deki bir alandır; İYS sorgusu yok.
307	  - SMS'teki ret metni yalnızca isteğe bağlı sabit altbilgiyle (`SMS_FOOTER`) eklenebilir. E-postada abonelikten çıkma bağlantısı var; sayfa bir demo.
308	- **Türkçe karakterlerin SMS uzunluğuna etkisi:**
309	  - ş, ğ, ı gibi harfler içeren bir SMS gerçek operatörde UCS-2'ye düşer: parça başına 70 karakter (birleşik mesajda 67).
310	  - Bugün sınır 160 kod noktasıdır ve parça sayısı arayüzde yalnızca bilgi olarak gösterilir.
311	  - Maliyet hesabı, GSM-7'ye uygun yazım önerisi ya da parça sınırı yok.
312	
313	**Yapılmayan bonuslar ve sonraki adımlar:**
314	- Gönderim sürerken kampanya iptali.
315	- Teslim raporu simülasyonu (webhook ile delivered/undelivered).
316	- LLM değerlendirme seti (golden brief'lerle doğruluk oranı).
317	- Rol bazlı yetki.
318	- A/B için açılma ve tıklama verisiyle kazanan seçimi.
319	- Gerçek bir sağlayıcı adaptörü.
320	- Akış denetiminin dördüncü grubundan kalanlar (D31): İngilizce binlik ayırıcı, içerik sorunlarının sayısına sınır ve benzerleri.
321	- **Ölçek:** Bugünkü tasarım tek Postgres ile kanal başına 100/sn hedefini karşılıyor. Milyonlarca kişi için kuyruğun bölümlenmesi ve hız sınırının dağıtık bir sayaca taşınması [architecture.md §9](docs/architecture.md)'da tartışılıyor.
322	
323	## Ortam değişkenleri
324	
325	Hepsi isteğe bağlıdır; boş değer compose'taki varsayılana düşer. Tam liste ve açıklamalar `.env.example`'da; kod bu listeyle birebir eşleşir (test).
326	
327	| Değişken | Varsayılan | İş |
328	|---|---|---|
329	| `ANTHROPIC_API_KEY` | boş | Claude API key; boşsa sahte model |
330	| `LLM_PROVIDER` | `auto` | `auto`, `mock` ya da `claude` |
331	| `LLM_MODEL`, `LLM_EFFORT` | `claude-opus-5-5`, `low` | Model ve effort |
332	| `LLM_REFUSAL_FALLBACK` | `off` | Reddedilen isteği yedek modele verme (beta) |
333	| `LLM_RATE_PER_MINUTE` | `10` | İstemci başına dakikada LLM üretimi (0: sınırsız) |
334	| `MOCK_LLM_SCENARIO`, `MOCK_LLM_CHUNK_DELAY_MS` | `ok`, `80` | Sahte modelin varsayılan senaryosu ve akış hızı |
335	| `SEND_RATE_PER_SECOND` | `90` | Kanal başına saniyede en fazla gönderim (1–100) |
336	| `SMS_FOOTER` | boş | SMS'e eklenen sabit satır; 160'a sayılır |
337	| `PUBLIC_BASE_URL` | `http://127.0.0.1:8088` | Mesajlardaki bağlantıların adresi |
338	| `UNSUBSCRIBE_HMAC_KEY` | demo değeri | Abonelikten çıkma token'ının anahtarı |
339	| `MOCK_PROVIDER_*` | 5, 3, 1, `50-500`, 100, sabit tohum | Sahte sağlayıcının hataları, gecikmesi, sınırı ve tohumu |
340	| `WEB_PORT` | `8088` | Arayüzün host portu (yalnızca 127.0.0.1) |
341	| `MIGRATOR_DB_PASSWORD`, `APP_DB_PASSWORD`, `MOCK_DB_PASSWORD` | demo değerleri | Veritabanı rolleri (yalnızca iç ağ) |
342	| `SEED_USERS` | `5000` | Seed kullanıcı sayısı; değişince `make reset` |
343	| `LOG_LEVEL` | `info` | Log seviyesi |
344	
345	## Komutlar
346	
347	`make help` bütün hedefleri listeler.
348	
349	| Komut | İş |
350	|---|---|
351	| `make up` / `make down` | Yığını başlatır (sağlıklı olana kadar bekler) / durdurur |
352	| `make ps` | Servislerin durumu |
353	| `make reset` | Yığını durdurur ve veritabanını siler |
354	| `make logs SERVICE=api` | Logları izler |
355	| `make psql` | Yönetici rolüyle psql |
356	| `make metrics` | api ve worker'ın `scc_` metrikleri |
357	| `make send-check CAMPAIGN=<id>` | Biten gönderimi sağlayıcının kayıtlarıyla karşılaştırır |
358	| `make provider-faults P5XX=40` | Sahte sağlayıcının hata oranlarını değiştirir |
359	| `make smoke-live` | Key varsa örnek brief'in kitle ve içerik adımlarını gerçek API'yle koşar |
360	| `make screenshots` | README ekran görüntülerini üretir |
361	| `make image-scan` | İmajları Trivy ile zafiyetlere karşı tarar |
362	| `make secrets-scan` | gitleaks: git geçmişi ve commit'lenebilecek dosyalar |
363	
364	Test ve doğrulama komutları [yukarıda](#testler-ve-doğrulama).
365	
366	## Repo düzeni
367	
368	```
369	backend/   Go modülü: api, worker, migrate-seed (cmd/scc), mock-llm, mock-provider; internal/ paketleri
370	web/       Vue 3 + TypeScript arayüzü, nginx yapılandırması, e2e/ (Playwright)
371	scripts/   smoke, api-smoke, e2e, send-check, chaos, scale-check, verify, temiz klon kontrolü
372	docs/      mimari, API, gereksinimler, ekran görüntüleri
373	.claude/   Claude Code izin kuralları, hook'lar, skill'ler ve subagent'lar
374	ai-sessions/  Claude oturumlarının temizlenmiş dışa aktarımları
375	```
376	
377	Backend paketlerinin sorumlulukları ve bağımlılık yönü [CLAUDE.md](CLAUDE.md#dizin-haritası)'de.
378	
379	## Claude ile geliştirme
380	
381	Proje baştan sona Claude Code ile, fazlara bölünerek geliştirildi. Her fazın hedefini ve her kararı geliştirici verdi; faz kayıtları [requirements.md §8](docs/requirements.md)'de.
382	- **CLAUDE.md:** Projeye özgü kurallar, değişmez kurallar ve değişiklik tarifleri.
383	- **`.claude/`:**
384	  - **İzin kuralları:** `.env` okunamaz.
385	  - **Hook'lar:** `bash-guard` gizli bilgiyi basan komutları engeller; `commit-gate` commit'ten önce mesajı, taramayı, lint'i ve testi denetler.
386	  - **Skill'ler:** `verify`, `phase-close`, `ai-session-export`.
387	  - **Subagent'lar:** `code-reviewer`, `requirements-auditor`.
388	- **Oturum kayıtları:** [ai-sessions/](ai-sessions/README.md). Dışa aktarımlar commit'ten önce temizlenir; `make scrub-check` 0 bulgu ister.
389	
390	## Geliştirme
391	
392	Klonladıktan sonra bir kez:
393	
394	```bash
395	make hooks
396	```
397	
398	Bu komut git pre-commit hook'unu kurar: her commit'te staged dosyalar ve `ai-sessions/` gitleaks ile taranır (Docker'da). `make go-tidy` ve `make web-lock` bağımlılık kilit dosyalarını container içinde üretir.
399	
````

### Araç çağrısı: Grep

```
{
 "pattern": "^## D3[0-9]|D32",
 "path": "~/Desktop/case_study_claude/DECISIONS.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
1031:## D30 — Metin setleri: kullanıcının diline göre içerik ve A/B varyantları (bonus, R54, R53)
1155:## D31 — Akış denetimi: takılma, veri kaybı ve canlı durum
```

### Araç çağrısı: Grep

```
{
 "pattern": "Belge durumu",
 "path": "~/Desktop/case_study_claude",
 "glob": "*.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
DECISIONS.md:3:[Omitted long matching line]
docs/architecture.md:3:[Omitted long matching line]
docs/requirements.md:3:**Belge durumu:** Faz 4 kapandı (2026-11-30, tag `faz-4`). Faz 1–4 kapanış kayıtları §8'de. **Kararlar:** Y1–Y25 önerilen varsayımlarla kabul edildi (§4, "Karar" sütunu); bu kararlara bağlı R satırları güncellendi. §5'teki kapsam ayrımı (MVP / Bonus / Kapsam dışı) ve bonus sırası da kabul edildi. Faz 1 kapanış notları (ton, tarih/son gün, abonelikten çıkma satırı, R48b, Durum sütunu) işlendi. İkinci bağımsız kontrolün bulguları (A61 ve A63 hariç) eklendi (§7).
```

### Araç çağrısı: Grep

```
{
 "pattern": "bağımlılık|import",
 "path": "~/Desktop/case_study_claude/CLAUDE.md",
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
 "pattern": "Bağımlılık yönü|bağımlılık yönü|depends on|imports",
 "path": "~/Desktop/case_study_claude/docs/architecture.md",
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
 "pattern": "func Test\\w*(Import|Depend|Layer|Package)\\w*",
 "path": "~/Desktop/case_study_claude/backend",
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
 "pattern": "^- \\*\\*Durum:\\*\\*",
 "path": "~/Desktop/case_study_claude/DECISIONS.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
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

### Araç çağrısı: Grep

```
{
 "pattern": "Revizyon|revizyon \\(|\\*\\*Revizyon",
 "path": "~/Desktop/case_study_claude/DECISIONS.md",
 "output_mode": "content",
 "head_limit": 80
}
```

#### Araç sonucu

```
66:- **Revizyon (2026-11-30, asenkron genişletme):** Gönder transaction'ı durum geçişini ve dondurulan kitle listesini yazar; mesajları worker aynı Postgres'te bu listeden oluşturur (D1, D24). Liste bir tür outbox'tır, ama aynı veritabanında, tek transaction'la işlenir; aktarıcı ve mutabakat yine gerekmez.
94:- **Revizyon (2026-11-29):** Kiralama sayısı ile sağlayıcı deneme sayısı ayrıldı (K4; senaryo S38, architecture.md §10).
95:- **Revizyon (2026-11-29, bağımsız inceleme):** İlk revizyonda bağlantı hataları deneme sayılmıyor, her retry ise kiralama sayacını artırıyordu; 30 sn'lik kesintide mesajlar yaklaşık 20 sn'de `failed` oluyordu (B1). Kiralama sayacının yerini `crash_count` aldı. Zaman `app_now()`'dan okunur (B2).
96:[Omitted long matching line]
129:- **Revizyon (2026-11-29):** Ayırtılan slotun zamanı kiranın bitişinden sonraysa worker mesajı bırakır; slot boşa gider ama mesaj iki worker'da işlenmez (K3; senaryo S37).
130:- **Revizyon (2026-11-29, bağımsız inceleme):** Önceki metinde slotlar ayırtıldıktan sonra mesaj başına DB işi yapılıyor, havuz boyutu tanımsız kalıyordu. "En fazla 96" sınırı da sıfır gecikme dalgalanması varsayıyordu (B4). Dağıtım sırası değişti, hız 95/sn'den 90/sn'ye indi ve sınırın dayandığı varsayım açık yazıldı. Zaman `app_now()`'dan okunur (B2).
131:[Omitted long matching line]
132:[Omitted long matching line]
134:- **Revizyon (2026-12-01, Faz 4 kapanış incelemesinin bulgusu):** Bir slot, istek ve ardından gelebilecek durum sorgusu (son belirsiz denemede, D4) kiranın içinde bitecekse kullanılır: iki zaman aşımı ve yazım için 1 sn. Önceden tek zaman aşımı sayılıyordu; durum sorgusu kiradan taşabilirdi. Parti boyu da buna göre: 30 sn'lik kirada 3/sn'de 56, 2/sn'de 37, 1/sn'de 18 (`TestBatchFitsTheLease`, `TestASlotLeavesRoomForTheStatusQuery`).
135:- **Revizyon (2026-12-01, Faz 5, M4 CI koşuları ve kullanıcı kararı): slotlar veritabanı saatinde, her worker'da aynı anda.**
179:- **Revizyon (2026-11-29):** Rezervasyon zaman aşımı (K2) ve deterministik mesaj kimliği (K5) eklendi; senaryolar architecture.md §10'da (S30, S39).
180:- **Revizyon (2026-11-29, bağımsız inceleme):** Süresi dolan rezervasyonun geç kabulü iki kabul üretebiliyordu; kabul yazımı rezervasyon token'ıyla korundu (B6). Rastgele abonelikten çıkma token'ı yeniden oluşturulan satırda farklı bayt üretiyordu; token deterministik oldu (B7). Yalnızca sağlayıcıya dayanan senaryolar işaretlendi (B13).
181:- **Revizyon (2026-11-30, Faz 4):** Mesaj kimliği SQL'de üretilir: `message_id(kampanya, kanal, alıcı)`, `uuid-ossp` uzantısının `uuid_generate_v5`'iyle, sabit bir ad alanı üzerinden `kampanya/kanal/alıcı` metninden. Gönder transaction'ındaki `INSERT … SELECT` kimliği veritabanında üretmek zorunda (aynı günkü asenkron revizyonla bu `INSERT` worker'ın genişletmesine taşındı).
185:- **Revizyon (2026-11-30, asenkron genişletme):** Mesajların `INSERT … SELECT`'i artık worker'ın genişletme transaction'ındadır ve gönderde dondurulan listeden okur (D24). Kimlik yine SQL'de üretilir, yeniden denenen bir genişletme aynı kimlikleri verir.
219:- **Revizyon (2026-11-29):** Toplam bekleme sınırı eklendi (K1); önceki metinde büyük bir `Retry-After` mesajı sınırsız bekletebiliyordu. `Retry-After`'ı 60 sn'ye kırpmak da düşünüldü, ama R17b'yle (`Retry-After` dolmadan retry yok) çeliştiği için alınmadı.
220:- **Revizyon (2026-11-29, bağımsız inceleme):** Bağlantı hataları deneme sayılır (B1). Aynı anahtara farklı içerik için gelen 422 artık `failed(rejected)` değil `failed(payload_mismatch)` olur (B7). Belirsiz sonuç için tek kural yazıldı (B11). Zaman `app_now()`'dan okunur (B2).
221:[Omitted long matching line]
222:[Omitted long matching line]
223:- **Revizyon (2026-11-30, Faz 4 kapanışı):** Sağlayıcının 408'i (istek zaman aşımı) geçicidir ve yeniden denenir; kapanış incelemesine kadar kalıcı sayılıyordu (`TestClassifyFollowsD4`).
252:- **Revizyon (2026-11-29, bağımsız inceleme):** `status` ve `reason` alanları eklendi; boş olmama kuralı yalnızca `ok` için geçerli (B3).
253:- **Revizyon (2026-11-30, Faz 4):** Alan kayıt defterinin ilk sürümü ve doğrulamanın sırası kesinleşti.
265:[Omitted long matching line]
302:- **Revizyon (2026-11-29, bağımsız inceleme):** Adım başına çağrı bütçesi eklendi; önceki hâliyle retry'lar ve onarımlar çarpılınca en kötü durumda 9 çağrı yapılabiliyordu (B14).
303:- **Revizyon (2026-11-30, Faz 4):** Uygulamada kesinleşenler; ayrıntı D20 ve D21'de.
329:- **Revizyon (2026-11-30, Faz 4):** Akışın ayrıntıları.
333:[Omitted long matching line]
336:- **Revizyon (2026-12-01, Faz 5, D31):** Hub veritabanını okuyamazsa son anlık görüntüyü bir kez `stale: true` ile yayınlar; ilk başarılı okuma işareti kaldırır. Biten gönderimin dashboard'u akışı kapatır.
371:- **Revizyon (2026-11-29, bağımsız inceleme):**
374:[Omitted long matching line]
375:- **Revizyon (2026-11-30, M4 kod incelemesi):** Mesaj yazımları kaynak ve hedef durumlarını `internal/dispatch/state.go`'daki geçiş tablosundan alır. Sonuç yazımı (`Apply`) yalnızca bir sonuç eyleminin hedefini (gönderildi, tekrar, başarısız, atlandı) yazar, başka bir durumu reddeder. Kiralama ifadesinin durum listesi kısmi indeks için sabit metindir, o da tablodan üretilir. `TestMessageWritesFollowTheTable` her yazımı veritabanında dener.
376:[Omitted long matching line]
378:- **Revizyon (2026-12-01, Faz 5, D28):** Kampanyaya `scheduled` durumu eklendi: `approved → scheduled` (planla), `scheduled → approved` (iptal ya da başlarken kitle boş), `scheduled → sending` (worker). Planlanmış kampanyada tablo dışı her eylem 409 `CAMPAIGN_SCHEDULED` alır.
410:- **Revizyon (2026-11-29, bağımsız inceleme):** Önceki metindeki "sahte saat" Go'daydı; ama zaman kararları SQL'de verildiği için Postgres'in saatini ilerletemezdi (B2). Tek zaman kaynağı `app_now()` oldu.
412:- **Revizyon (2026-12-01, Faz 5): istisna.** LLM üretimine istemci başına hız sınırı (D19) api sürecinin kendi saatiyle çalışır. Sınır veritabanında saklanmaz ve testleri saati dışarıdan verir; zaman sıçraması ancak bir istemcinin birkaç saniyelik hakkını değiştirir. Bunun dışındaki her zaman kararı `app_now()` ile verilir.
433:- **Revizyon (2026-11-29, bağımsız inceleme):** `Idempotency-Key` D10'da tüm veri değiştiren isteklerde, D13'te yalnızca üç istekte zorunluydu; iki karar aynı tanıma bağlandı (B11).
434:- **Revizyon (2026-11-30, Faz 4):** CSRF korumasına `Origin` ve `Sec-Fetch-Site` eklendi. Veri değiştiren bir istekte `Origin` varsa isteğin kendi origin'iyle, port dahil, aynı olmalı; `Sec-Fetch-Site` varsa `same-origin` (ya da `none`) olmalı.
471:[Omitted long matching line]
492:- **Revizyon (2026-11-29, bağımsız inceleme):** `payload_mismatch` nedeni eklendi (B7); belirsiz sonuç D4'teki tek kurala bağlandı (B11).
527:- **Revizyon (2026-11-29, bağımsız inceleme):**
531:- **Revizyon (2026-11-29, mimari genişletme):** LLM üretim istekleri de `If-Match` taşır; üretim sürerken yapılan bir değişiklik sonucu geçersiz kılar.
532:- **Revizyon (2026-11-30, Faz 4):**
537:- **Revizyon (2026-11-30, Faz 4 M4):** Onay ve gönder de kayıtlı yanıtı tekrar eder. Kapsam kampanya kimliğini içerir (`POST /api/campaigns/{id}/approve`); özet `If-Match`'i ve gövdeyi kapsar, aynı anahtarla başka sürüm ya da gövde 422 alır. Gönderin 202'si küçüktür (durum, sürüm, kanal başına kuyruğa alınan); arayüz ardından kampanyayı okur. Arayüz eylem başına bir anahtarı başarıya kadar tutar ve ağ hatasından sonra aynı anahtarla dener (R39b).
538:- **Revizyon (2026-12-01, Faz 5, M4 kod incelemesi): Arayüz aynı ilkelere uyar.**
546:- **Revizyon (2026-12-01, Faz 5, D31):** Tekrar edilen yanıt `Idempotent-Replayed: true` başlığını taşır; gövde değişmez. Arayüz bu başlıkta kampanyayı yeniden okur.
581:- **Revizyon (2026-11-30, Faz 4):** Sürümler ve uygulamada netleşenler:
601:- **Revizyon (2026-11-29, bağımsız inceleme):** Abonelikten çıkma token'ı deterministik oldu (B7); hız 90/sn'ye indi (B4); CTA bağlantısı eklendi (B15).
602:- **Revizyon (2026-11-30, Faz 4 M3):** Uygulamada kesinleşenler:
607:- **Revizyon (2026-11-30, Faz 4 kapanışı):** Kampanya bağlantısının şeması büyük harfle yazılmışsa (`HTTPS://`) küçük harfle saklanır; önceden doğrulamayı geçip veritabanı kısıtına takılıyor ve 500 dönüyordu. Süslü parantez içeren bağlantı reddedilir (`CTA_URL_INVALID`), çünkü e-postaya `{{` olarak giderdi (R10g). Test: `TestCTALinkForms`.
650:- **Revizyon (2026-11-29, Faz 3 uygulaması):** Bağımsız plan incelemesi dört noktayı düzeltti; çıkış durumu ölçüldü.
655:- **Revizyon (2026-11-29, Faz 3 kapanış denetimi):** Maskeleme ve `.dockerignore` iddialarının kodda tam karşılığı yoktu.
659:- **Revizyon (2026-11-30, Faz 4 M4):** Worker `PUBLIC_BASE_URL` ve `UNSUBSCRIBE_HMAC_KEY`'i de okur: abonelik bağlantısı gönderimde render edilir; api ile worker'da farklı olurlarsa önizlemedeki bağlantı gidenden farklı olur. `SEND_RATE_PER_SECOND` worker ve api'de okunur (dashboard sınırı gösterir); 1–100 dışı değer başlangıç hatasıdır. Yeni tablolar `send_attempts` ve `send_audiences`: `scc_app` yalnızca SELECT ve INSERT.
701:- **Revizyon (2026-11-29, Faz 3 denetimi):** `requirements-auditor`'ın ilk koşusu kodun bu karardan saptığı yerleri buldu; kod karara uyduruldu.
733:- **Revizyon (2026-12-01, Faz 5): imaj taraması (R36a) ve sandbox kararı.**
757:- **Revizyon (2026-11-30, M2):** Ham bayt kontrolü metinlerde U+0000'ı da reddeder (`NUL_CHARACTER`); önceden böyle bir brief veritabanında hata verip 500 dönüyordu. Aynı kontrol LLM çıktısına da uygulanır. Brief'in kırpılması iki tarafta aynı kümeyle yapılır (`textx.TrimSpace`, `trimSpace`; ortak vektörler).
759:- **Revizyon (2026-12-01, Faz 5, R36g, planın 11. kararı ve M3 incelemesi): LLM üretimine istemci başına hız sınırı.**
790:[Omitted long matching line]
792:[Omitted long matching line]
810:- **Revizyon (2026-11-30, M3):**
818:[Omitted long matching line]
819:- **Revizyon (2026-11-30, M4 kod incelemesi):** Senaryolu testler için mock-provider'a bir ret hatası eklendi (`FaultReject`: 422 `invalid_recipient`). Yalnızca test planıyla seçilir, yüzdelerle hiç üretilmez.
845:- **Revizyon (2026-11-30, M4 kod incelemesi):** Uyarı kimliğinin değer kısmı en fazla 64 kod noktasıdır (`kod:alan:tür:değer`). Daha uzun bir değer (izleme parametreli bir bağlantı gibi) ilk 47 kod noktası, `~` ve tamamının SHA-256 özetinin 16 hanesiyle yazılır. Kimlik kararlı ve değere özgü kalır; uyarıda bağlantının tamamı gösterilir. Önceden 200 karakteri aşan kimlik onay isteğinin şemasına takılıyor, kampanya onaylanamıyordu.
882:[Omitted long matching line]
883:- **Revizyon (2026-11-30, Faz 4 kapanışı):** send-check, sağlayıcının istek sayısını yalnızca ona ulaşan denemelerle karşılaştırır: HTTP yanıtı alan ya da yazılıp yanıtsız kalan denemeler. Reddedilen bağlantı da bir denemedir (D4) ama sağlayıcı onu hiç görmez; eşitlik önceden sağlayıcı kapalıyken doğru bir gönderimi FAIL sayardı (`TestSendCheckCountsOnlyAttemptsThatReachedTheProvider`). Demo brief'in sayıları (2.405 kişi, SMS 1.607, e-posta 1.788) artık testle sabit (`TestDemoBriefAudience`).
884:- **Revizyon (2026-12-01, Faz 5, kullanıcı kararı): zaman damgaları kesin anlardan.** CI'da tüm seed'e gönderimde send-check sağlayıcının kaydında bir saniyede 105 (SMS) ve 101 (e-posta) istek gördü. Sağlayıcının bellekteki kendi sınırlayıcısı ise (gerçek varış anıyla çalışır) hiçbir isteği reddetmedi. Önce ölçüldü, sonra karar verildi.
899:[Omitted long matching line]
900:[Omitted long matching line]
923:[Omitted long matching line]
944:- **Revizyon (2026-12-01, Faz 5, M4, CI bulgusu): provider-down adımında enjekte hatalar kapalı.**
1023:[Omitted long matching line]
```

### Araç çağrısı: Read

```
{
 "file_path": "~/Desktop/case_study_claude/docs/architecture.md",
 "limit": 4
}
```

#### Araç sonucu

```
1	# Mimari — Smart Campaign Composer
2	
3	**Belge durumu:** Kabul edildi (Faz 2, 2026-11-28; D0). 2026-11-29'da §10 (teslim garantileri) eklendi. Aynı gün bağımsız tasarım incelemesinin bulgularıyla (B1–B15) §2–§6 ve §10 güncellendi; kayıt DECISIONS.md'nin sonunda. Ardından §2–§5 ve §7 genişletildi: bileşen sınırları, iki sequence diyagramı, ER diyagramıyla kısıt, indeks ve sürüm tabloları, geçiş tabloları, güvenlik sınırları ve secret'lar. Faz 3'te §2, §4.2 ve §7.4 uygulamadaki ölçümlerle düzeltildi (D16, D17). Faz 4'te (2026-11-30) uçtan uca akışla birlikte §2–§7 ve §10 uygulamaya göre güncellendi: kesin uçlar ve SSE olayları, LLM istemcisi, gönderim hattı, gönderde dondurulan kitle ve worker'da genişletme (D19–D24).
4	
```

### Araç çağrısı: Grep

```
{
 "pattern": "^func \\w*(Strip|ForClaude|Outgoing)\\w*",
 "path": "~/Desktop/case_study_claude/backend/internal/jsonx",
 "output_mode": "content"
}
```

#### Araç sonucu

```
backend/internal/jsonx/jsonx.go:298:func StripForAPI(doc map[string]any) map[string]any {
backend/internal/jsonx/jsonx_test.go:95:func TestStripForAPIRemovesUnsupportedKeywords(t *testing.T) {
```

### Araç çağrısı: Grep

```
{
 "pattern": "^(ps|psql|smoke-live|screenshots|image-scan|provider-faults|hooks|go-tidy|web-lock|scale-check|chaos|metrics|send-check|e2e|verify|smoke|api-smoke|reset|logs|up|down|help|lint|test|secrets-scan|scrub-check|docs-check|eval):",
 "path": "~/Desktop/case_study_claude/Makefile",
 "output_mode": "content",
 "-o": true
}
```

#### Araç sonucu

```
23:help:
26:up:
30:down:
33:reset:
36:logs:
39:ps:
42:test:
51:lint:
63:smoke:
66:api-smoke:
69:e2e:
72:screenshots:
75:send-check:
78:metrics:
85:chaos:
88:image-scan:
91:smoke-live:
94:scale-check:
97:provider-faults:
101:verify:
104:docs-check:
110:scrub-check:
116:secrets-scan:
119:hooks:
123:go-tidy:
128:web-lock:
135:psql:
```

### Araç çağrısı: Grep

```
{
 "pattern": "D0–D\\d+",
 "path": "~/Desktop/case_study_claude",
 "glob": "*.md",
 "output_mode": "content"
}
```

#### Araç sonucu

```
CLAUDE.md:3:Pazarlamacının doğal dille yazdığı kampanya isteğini Claude ile hedef kitleye ve SMS/e-posta içeriğine çeviren, onaya sunan ve gönderimi canlı izleten sistem (Insider One case çalışması). Kaynaklar: [docs/case-brief.md](docs/case-brief.md) (case metni), [docs/requirements.md](docs/requirements.md) (R1–R61, Y1–Y25), [DECISIONS.md](DECISIONS.md) (D0–D26), [docs/architecture.md](docs/architecture.md).
DECISIONS.md:3:[Omitted long matching line]
README.md:14:- [DECISIONS.md](DECISIONS.md): D0–D32 kararları, alternatifleriyle.
docs/architecture.md:5:- Kararların gerekçesi ve alternatifleri: [DECISIONS.md](../DECISIONS.md) (D0–D24). Uçların kesin sözleşmesi: [api.md](api.md).
docs/requirements.md:285:- `DECISIONS.md`: D0–D16, her biri seçenekleri, gerekçesi ve bedeliyle.
docs/requirements.md:292:| D0–D15 kabul edildi (2026-11-28) | DECISIONS.md, Özet |
```

### Araç çağrısı: SubagentHandback

```
{
 "message": "## Faz 6 denetimi: docs/requirements.md'nin son hâli\n\n**Önce bir uyarı:** README.md denetim sürerken diskte değişti. İlk okumada 213 satırdı ve 5. satırında \"iskelet aşamasındadır\" yazıyordu. İkinci okumada 399 satır oldu: mimari özeti, env tablosu, sınırlamalar ve geliştirme fırsatları eklenmişti. Oturum başında git temizdi, yani bu hâl commit'lenmemiş. README ile ilgili bulgular bu ikinci (çalışma ağacındaki) hâle göre yazıldı.\n\nMatristeki durumlar Faz 4 ve Faz 5 kayıtlarıyla büyük ölçüde tutarlı. Bayatlık asıl olarak meta satırlarında, R9e'de ve DECISIONS/architecture/CLAUDE.md arasındaki çapraz atıflarda.\n\n### (a) Durum değişikliği önerileri\n\nR1–R45, R52–R55, R57 ve R61'in matristeki durumu, Faz 4 ve Faz 5'in son \"Durum güncellemesi\" satırlarıyla birebir aynı. Aşağıdakiler son kayıtlarda hiç güncellenmemiş ya da kanıtı bayatlamış satırlar.\n\n| ID | Mevcut | Önerilen | Kanıt / gerekçe |\n|---|---|---|---|\n| R46 | açık | kısmi | Çalışma ağacındaki README'de karşılığı olan maddeler: kurulum ve ön koşullar (README.md:18-30), kullanım akışı (:32-38), mermaid mimari şeması (:40-86), test komutları (:222-252), env tablosu (:323-343), mock/Claude seçimi (:121-148), bilinen sınırlamalar (:275-296), kapsam dışı ve geliştirme fırsatları (:298-321). README'deki bütün `make` hedefleri Makefile'da var (Makefile:23-135). **Eksikler:** (1) Değişiklik commit'lenmemiş. (2) Temiz klonda tekrar koşmadı; R49c'nin son koşusu eski README'yle `db1edd7`'de. (3) README.md:14 \"D0–D32\" diyor, DECISIONS.md'de D31'den sonra karar yok. (4) README.md:377 bağımlılık yönü için CLAUDE.md'ye gönderiyor; CLAUDE.md'de bağımlılık yönü yok (Grep: \"bağımlılık\" 0 eşleşme). |\n| R47 | açık | kısmi | Ek B'nin 8 sorusu yanıtlı (DECISIONS.md:1088-1121); her kararda seçenekler, gerekçe ve bedel var. **Kaymalar:** D24'te \"R15a–c Faz 5\" (DECISIONS.md:881). D30'da \"R53'ün '%2 içinde' ölçütü\" (:1052); :1077'deki revizyonla çelişiyor. Belge durumu (:3) D31'i ve D9, D18, D26'nın Faz 5 revizyonlarını saymıyor. D7, D9, D18, D19 ve D24'ün Durum satırları (:335, :413, :739, :767, :902) Faz 5 revizyonunu yazmıyor; oysa revizyon paragrafları var (:336, :412, :733, :759, :884). |\n| R48 | kısmi | kısmi (değişmez) | (a) karşılanıyor. (b) karşılanmıyor: ai-session-export hiç koşmadı (CLAUDE.md'deki AI araçları tablosunda \"Bekliyor\"). Aynı tablonun \"Son doğrulama\" sütunu Faz 5'i hiç anmıyor: phase-close \"ikinci koşu Faz 4\" yazıyor, verify, requirements-auditor ve code-reviewer 2026-11-30'da kalmış. Faz 5'te üçü de koştu (§8 Faz 5 Kanıtlar, requirements.md:556). |\n| R49 | kısmi | kısmi | (a), (b), (d) karşılanıyor. (c) eksik: README yeniden yazıldıktan sonra temiz klon kontrolü koşmadı. Ayrıca scripts/clean-clone-check.sh yalnızca up, smoke, ikinci up ve `make test` koşuyor; README'deki örnek brief adımlarını (api-smoke, e2e) uygulamıyor (scripts/clean-clone-check.sh:28-56). |\n| R50 | kısmi | kısmi | (d) karşılanıyor: TestDetects ve scrub-check. (a), (b), (c) eksik: `ai-sessions/` altında yalnızca README.md var ve oturum tablosu boş (ai-sessions/README.md:11-12). |\n| R51 | kısmi | kısmi | (b) Faz 5'te secrets-scan 0 bulgu (39 commit); geçmişteki tek env dosyası `.env.example`. (a) repo erişimi ve (c) teslim süresi dosyalardan doğrulanamıyor. |\n| R41 | kısmi | kısmi (kanıt bayat) | Son kanıt Faz 3'ten (requirements.md:353). Güncel kanıt olarak şunlar yazılabilir: TestErrorCodesDocumented (policy/errorcodes_test.go:48, Y24), TestCommitGate, Faz 5'in 14 commit'inde ASCII dışı karakter 0. Kod yorumları ve log dili için test yok, bu yüzden \"tamam\" önerilmez. |\n| R36 | kısmi | kısmi | (f) artık README.md:290'da (çalışma ağacında). (a) hâlâ eksik: imajlar gizli bilgi için taranmıyor (README.md:295). |\n| R40 | kısmi | kısmi | (c) jsonx %69,0. (a) için kanıt yok: README.md:377 CLAUDE.md'ye gönderiyor ama orada bağımlılık yönü yok, bunu sınayan bir test de yok. |\n| R56, R58, R59, R60 | açık | açık (not: \"yapılmadı, bilinçli\") | Kod yok. Campaign state.go'da iptal yalnızca planı iptal ediyor (`Unschedule`, :32). Backend'de delivered/webhook eşleşmesi yok. Makefile'da `eval` hedefi yok. Dördü de README.md:313-317'de \"Yapılmayan bonuslar\" olarak listeli. Faz 5'in hedefi \"kalan bütün geliştirme işi bu fazda biter\" olduğu için, Gösterim (requirements.md:23) \"kapsam dışı / yapılmadı\" diye bir durum değeri ya da açıklama almalı. |\n\n### (b) Bayat ya da çelişen ifadeler\n\n| Satır | Ne yazıyor | Ne olmalı |\n|---|---|---|\n| requirements.md:3 | \"Faz 4 kapandı (2026-11-30, tag `faz-4`). Faz 1–4 kapanış kayıtları §8'de.\" | \"Faz 5 kapandı (2026-12-01, tag `faz-5`). Faz 1–5 kayıtları §8'de.\" (§8 Faz 5 kaydı :479'da) |\n| requirements.md:14 | \"Mimari ve teknik kararlar Faz 2'de verildi\" | D17–D31 Faz 3–5'te eklendi; \"Faz 2'de başladı, sonraki fazlarda D17–D31 eklendi\" gibi |\n| requirements.md:44 (R9e) | Abonelikten çıkma satırı \"sabit Türkçe şablonla\" eklenir | D30'dan sonra dili İngilizce olan alıcıya İngilizce satır gidiyor (TestEnglishSystemLines, content/sets_test.go:46; README.md:206). \"Alıcının dilindeki sabit şablonla\" olmalı |\n| requirements.md:169 (Y15) | Tek geri dönüş metni (\"Değerli Müşterimiz\") | D30'la geri dönüş metni dile göre değişiyor (\"Valued customer\"; content/template.go:30, sets_test.go:32). Not eklenmeli |\n| requirements.md:207 (§6 Risk 1) | Go SDK'da desteklenmeyen şema kısıtları \"kod fazında SDK deposundan doğrulanacak (D6)\" | Çözüldü: `jsonx.StripForAPI` (jsonx/jsonx.go:298, TestStripForAPIRemovesUnsupportedKeywords) ve TestGoldenSegmentRequest. Geçmiş zamana çevrilmeli |\n| requirements.md:208 | \"İsteğe bağlı: teslim öncesi düşük bakiyeli bir key ile tek seferlik canlı deneme (sizin kararınız)\" | Kararın sonucu hiçbir yerde kayıtlı değil; README.md:277 \"hiç denenmedi\" diyor. \"Yapılmadı, karar: …\" diye kapatılmalı |\n| requirements.md:202 (§5) | \"Kapsam dışı (README'de yazılacak)\" | README.md:298-321'de var (çalışma ağacında); \"README'de\" olmalı |\n| requirements.md:23 (Gösterim) | Durum değerleri yalnızca açık, kısmi, tamam | Yapılmayacak bonuslar (R56, R58–R60) için bir değer ya da açıklama yok |\n| requirements.md:593 (§8 Faz 5, açık kalanlar) | R46 için \"5. satırdaki iskelet\", \"R36f sınırlaması\", \"CI iş listesinde e2e\" | Üçü de çalışma ağacında giderilmiş (README.md:5, :290, :252). Faz 6 kaydında kapatılmalı |\n| DECISIONS.md:3 | Faz 5'te eklenenler D25–D30; revize edilenler listesinde D9, D18, D26 yok | D31 eklenmeli; D9, D18, D26 revize edilenlere eklenmeli |\n| docs/architecture.md:3 | Belge durumu Faz 4'te bitiyor | Faz 5 değişiklikleri eklenmeli (D25–D31; §5'te `scheduled` durumu, D28) |\n| docs/architecture.md:5 / CLAUDE.md:3 / README.md:14 | Sırasıyla \"D0–D24\", \"D0–D26\", \"D0–D32\" | Gerçek aralık D0–D31 (DECISIONS.md:1155 son karar) |\n| docs/architecture.md:566 | \"frontend derleme çıktısında key deseni taraması R28d ile eklenecek\" | Eklendi: TestTheAPIKeyNeverLeaves (api/logs_test.go:95), Faz 5'te R28 tamam |\n| docs/architecture.md:671 (S15) | \"metrikler (Faz 5) commit'ten sonra artacak\" | D25 ile yapıldı: TestWorkerMetricsMatchTheDatabase |\n| docs/architecture.md:721 | \"K6–K9 README'nin son hâline taşınacak; bugünkü README bu bölümü henüz içermiyor\" | Bölüm artık var, ama K7 (yaklaşık 50 sn'yi aşan kesintide `failed(exhausted)`) ve K9 (ortam varsayımları) README'de yok |\n\nY1–Y25'te ayrıca kontrol edildi ve çelişki bulunmadı: Y1 (demo onaylayıcı `demo-operator`, campaign/approve.go:89), Y4 (`render_limit` nedeni, migration 00003:163), Y5 ve Y23 (gönderde dondurma, D24/D28), Y12/Y13 (D23), Y21, Y22, Y25. Y10'daki \"kampanyalar arası FIFO\" ifadesini DECISIONS'ta bulamadım; kiralama `ORDER BY next_attempt_at, id` ile yapılıyor (dispatch/queue.go:41). Çelişki diyemem ama bir kararda adı geçmiyor.\n\n### (c) Ek A'da kırık bağ\n\nKırık bağ bulunmadı. Ek A (requirements.md:617-676) yalnızca case ve beklenti ifadelerini R kimliklerine bağlıyor; dosya ya da test adı içermiyor. Geçen bütün R kimlikleri (R1–R61) matriste var.\n\nTest adları §8'deki durum tablolarında geçiyor. Faz 3, 4 ve 5 tablolarındaki Go testlerinin hepsini (yaklaşık 120 ad) Grep ile aradım, hepsi `func Test…` olarak var. Adı geçen web spec dosyaları da var:\n- campaign-list, segment-generate, send-flow, rule-list, content-stream, app, ui-gaps, errors, llm-calls (`.spec.ts`)\n- `web/e2e/sample-brief.e2e.ts`\n\nS1–S39 da tutuyor: architecture.md §10'da tam 39 `| Snn |` satırı var.\n\n**En zayıf nokta:** Teslim kanıtları (R46, R49c, R50) henüz repoda değil. README'nin yeni hâli commit'lenmemiş ve temiz klonda denenmemiş. `ai-sessions/` boş. Belgeler kendi aralarında karar aralığında bile anlaşamıyor (D0–D24, D0–D26, D0–D32; gerçekte D0–D31). Bir değerlendiricinin ilk göreceği yerler bunlar.\n\n**Öncelikli düzeltmeler:**\n1. **R50, R48b:** Oturumları ai-session-export ile dışa aktarın. Sonra `ai-sessions/README.md` tablosunu doldurun, scrub-check'i koşun, CLAUDE.md'deki \"Son doğrulama\" sütununu Faz 5'e getirin.\n2. **R46, R49c:** README'yi commit'leyin. README.md:14'teki \"D0–D32\"yi ve :377'deki bağımlılık yönü atfını düzeltin (yön bir yere yazılmalı; R40a da buna bağlı). Ardından son commit'te temiz klon kontrolünü yeniden koşun.\n3. **R47:** DECISIONS'ta şunları düzeltin: Belge durumu, Durum satırları, :881 ve :1052. Aynı değişiklikte requirements.md:3, R9e, §6:207-208 ve architecture.md:3, :5, :566, :671, :721'deki bayat ifadeleri güncelleyin.\n\nİlgili dosyalar:\n- ~/Desktop/case_study_claude/docs/requirements.md\n- ~/Desktop/case_study_claude/README.md\n- ~/Desktop/case_study_claude/DECISIONS.md\n- ~/Desktop/case_study_claude/docs/architecture.md\n- ~/Desktop/case_study_claude/CLAUDE.md\n- ~/Desktop/case_study_claude/ai-sessions/README.md\n- ~/Desktop/case_study_claude/scripts/clean-clone-check.sh"
}
```

#### Araç sonucu

```
{"success":true,"message":"Report delivered to your caller."}
```
