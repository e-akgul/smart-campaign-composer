# Ajan 55: general-purpose — Fix api.md and requirements drift

Başlangıç 2026-12-01 16:00:25 · model claude-opus-5-5 · ana oturumdaki çağrı `toolu_0149VUjzSBHGSh5Jeqw3aopP`

## Görev · 2026-12-01 16:00:25

Edit ONLY two files in ~/Desktop/case_study_claude: docs/api.md and docs/requirements.md. Do not touch other files, do not commit, do not run docker/make. Never read a file named .env. Turkish, plain short sentences, match surrounding style. Verify each item against code before editing (line numbers may shift slightly).

docs/api.md
1. :20 replay note: replay also for `POST /schedule` and `DELETE /schedule` (backend/internal/api/schedule.go withReplay); If-Match and campaign scope also apply there.
2. :72-74 list params: `limit` 1–100, default 20 (out of range falls back to 20; campaign/service.go ~:347); invalid `cursor` → 422 VALIDATION_FAILED (~:359).
3. :85-103 campaign detail example: add `"content_languages": ["tr"], "ab_test": false, "schedule": null`, and `content`, `content_env`, `readiness`, `approval` as they appear (check campaign/repo.go and service.go Detail JSON tags); one line each explaining `content_languages`, `ab_test`, `schedule`.
4. :204 prefixed fields: every set except `tr` is prefixed: `en__…`, `tr_b__…`, `en_b__…` (content/sets.go).
5. :233 PUT /content variants: accepted keys follow `content_languages` and `ab_test`: `en`, `tr_b`, `en_b` (campaign/content.go ~:267, content.SetKeys).
6. :237 preview: `worst_cases` carries every non-`tr` set used (incl. `tr_b`, `en_b`); recipient `variant` may be `tr_b`/`en_b`; add errors 409 `SEGMENT_REQUIRED` (no audience) and 422 `VALIDATION_FAILED` (bad user_id) next to the existing ones; example `worst_case` gets `"variant": "tr"`, recipient has `user_id`.
7. :293 approve blockers: add `CONTENT_SETS_INCOMPLETE` (409) and `CAMPAIGN_SCHEDULED` (409).
8. Add `GET /healthz` and `GET /readyz` of the api (internal only, not proxied by nginx; bodies from backend/internal/httpx/httpx.go Liveness/Readiness: `{"status":"ok","service":"api"}` and `{"status":"ok"|"unavailable","service":"api","checks":{"database":"ok"|"fail"}}`, 503 when unavailable) in a short section near the Metrics section, noting worker and mock-provider have the same, mock-llm too.
9. Mention `Cache-Control: no-cache` on SSE responses and `X-Content-Type-Options: nosniff` where the doc lists response headers, only if there is a natural place.

docs/requirements.md
10. :3 Belge durumu → Faz 5 closed (2026-12-01, tag `faz-5`); Faz 1–5 records in §8; Faz 6 (teslim) in progress.
11. :14 "Mimari ve teknik kararlar Faz 2'de verildi" → started in Faz 2; D17–D31 added in Faz 3–5.
12. R9e (~:44): unsubscribe line "sabit Türkçe şablonla" → "alıcının dilindeki sabit şablonla (D30)".
13. Y15 (~:169): add a note that the fallback text is per language since D30 ("Valued customer" in English).
14. §6 Risk 1 (~:207): Go SDK unsupported schema keywords — resolved: `jsonx.StripForAPI` + TestStripForAPIRemovesUnsupportedKeywords, TestGoldenSegmentRequest; past tense.
15. §6 (~:208) optional live test with a low-balance key: close it: "Yapılmadı: geliştirme ortamında key yoktu; README'de sınırlama olarak yazılı, `make smoke-live` ile key'i olan dener."
16. §5 (~:202) "Kapsam dışı (README'de yazılacak)" → "(README'de: Bilinen sınırlamalar ve Geliştirme fırsatları)".
17. Gösterim (~:23): add a status value or note for bonuses deliberately not done: use durum "yapılmadı" defined as "bilinçli olarak kapsam dışı bırakıldı; README'de geliştirme fırsatı". Then set R56, R58, R59, R60 Durum column to "yapılmadı".
18. R41 evidence is from Faz 3; do NOT change its status; leave it.
19. In §8 Faz 5 record "Açık kalanlar → Faz 6 (teslim)" do not edit (history). 
Do NOT change statuses of R46–R51 (I will set them at the end with evidence).

Also scan requirements.md §1–§7 for other future-tense statements ("Faz 5'te", "sonra", "eklenecek", "yazılacak") that are now done, fix those you can verify against DECISIONS/code, list the rest.

Report (Turkish, short): every edit (file:line, before → after, one line each) and anything skipped with reason.

## Görev · 2026-12-01 16:00:25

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
 "command": "wc -l docs/api.md docs/requirements.md && sed -n 1,120p docs/api.md",
 "description": "Read top of api.md"
}
```

#### Araç sonucu

````
     469 docs/api.md
     687 docs/requirements.md
    1156 total
# API

Uygulamanın HTTP arayüzü (R21d). Tarayıcı API'ye nginx üzerinden, aynı origin'den ulaşır: `http://127.0.0.1:8088/api/...` (port `WEB_PORT` ile değişir). Kararlar: D10 (istek kapısı), D13 (tekrarlanan istekler ve sürüm), D19 (sözleşme), D7 (canlı akış).

Örneklerdeki `$BASE` `http://127.0.0.1:8088`'dir. Gövdeler JSON'dur; metinler NFC'ye çevrilir, uzunluklar kod noktasıyla sayılır (Y4).

## İstek kapısı

Her `/api/` isteği şu kontrollerden geçer; kontrolü geçemeyen istek işleyiciye ulaşmaz.

| Kontrol | Kural | Hata |
|---|---|---|
| Host | Ad (port hariç) `localhost`, `127.0.0.1` ya da `::1` olmalı (DNS rebinding) | 403 `HOST_NOT_ALLOWED` |
| Origin | Veri değiştiren istekte `Origin` varsa isteğin kendi origin'iyle, port dahil, aynı olmalı; `Sec-Fetch-Site` varsa `same-origin` (ya da adres çubuğundan gelen istekte `none`) olmalı. CORS başlığı hiç gönderilmez | 403 `ORIGIN_NOT_ALLOWED` |
| İçerik türü | Veri değiştiren istekte `Content-Type: application/json` | 415 `UNSUPPORTED_MEDIA_TYPE` |
| Tekrar anahtarı | Veri değiştiren istekte `Idempotency-Key`: 8–64 karakter, `[A-Za-z0-9_-]` | 400 `IDEMPOTENCY_KEY_REQUIRED`, `IDEMPOTENCY_KEY_INVALID` |
| Gövde | En fazla 64 KiB; tek bir JSON değeri; yinelenen anahtar yok; geçerli UTF-8; metinlerde U+0000 yok | 413 `BODY_TOO_LARGE`, 400 `INVALID_JSON` |
| Şema | Bilinmeyen alan yok, tipler doğru | 422 `VALIDATION_FAILED` |

- **Tekrar:** Aynı `Idempotency-Key` ve aynı gövdeyle tekrarlanan oluşturma, onay ya da gönder isteği ilk yanıtı bayt bayt tekrarlar ve ikinci bir etki yaratmaz; farklı gövdeyle 422 `IDEMPOTENCY_KEY_REUSED` alır. Onay ve gönderde karşılaştırma `If-Match`'i de kapsar: aynı anahtar başka bir sürümle 422 alır. Anahtarın kapsamı uçtur; onay ve gönderde kampanya da kapsama girer. Yalnızca 2xx yanıtlar saklanır (24 saat). Tekrar edilen yanıt `Idempotent-Replayed: true` başlığını taşır: gövde ilk yanıtındır ve kampanyanın o arada değişmiş hâlinden eski olabilir; arayüz bu başlıkta kampanyayı yeniden okur (D31). Anahtar her veri değiştiren istekte zorunludur (CSRF); diğer isteklerde yanıt tekrarlanmaz.
- **Sürüm:** Kampanya yanıtları `ETag: "<version>"` taşır. Düzenlemeler `If-Match: "<version>"` ister: başlık yoksa 428 `IF_MATCH_REQUIRED`, biçimi yanlışsa 400 `IF_MATCH_INVALID`, sürüm eskiyse 409 `VERSION_CONFLICT` (`params.current_version` ile).
- **İzleme:** Her yanıt `X-Request-ID` taşır; nginx'in verdiği kimlik korunur ve loglarda `request_id` alanında görünür.

## Hata zarfı

```json
{
  "error": {
    "code": "SEGMENT_INVALID",
    "message": "the segment rule is invalid",
    "errors": [
      { "path": "/conditions/0/values/0", "code": "UNKNOWN_CITY", "params": { "value": "Istanbull" } }
    ]
  }
}
```

`code` makine kodudur, `message` İngilizce geliştirici mesajıdır; Türkçe metni arayüz `code`'dan üretir (Y24). `errors[]` alan bazlı sorunları JSON pointer yollarıyla verir.

## Uçlar

### `GET /api/meta`

Arayüzün sunucudan öğrendikleri: etkin LLM sağlayıcısı ve istenen model (R28g), sınırlar, şehirler ve segment alanları.

```json
{
  "llm": { "provider": "mock", "reason": "no_api_key", "model": "claude-opus-5-5" },
  "limits": { "brief_min": 10, "brief_max": 2000, "sms": 160, "email_subject": 80, "email_body": 5000 },
  "cities": [{ "code": "istanbul", "display": "İstanbul" }],
  "languages": ["tr", "en"],
  "segment_fields": [{ "name": "city", "kind": "set", "ops": ["in", "not_in"] }],
  "segment_limits": { "conditions": 20, "window_days_min": 1, "window_days_max": 365, "count_max": 1000 },
  "send_rate_per_second": 90
}
```

`send_rate_per_second` kanal başına gönderim hızı sınırıdır (`SEND_RATE_PER_SECOND`, D2); dashboard hızları bu sınırın yanında gösterir.

### `POST /api/campaigns`

Taslak kampanya oluşturur (R1). `channels` verilmezse iki kanal da açıktır (Y6); `cta_url` isteğe bağlı ve yalnızca `https`'tir; şema büyük harfle yazılmışsa küçük harfle saklanır, süslü parantez içeremez (D15). `content_languages` (D30, R54) kampanyanın hangi dillerde yazılacağıdır: `["tr"]` (varsayılan) ya da `["tr", "en"]`; Türkçe her zaman listededir, bilinmeyen dil 422 `VALIDATION_FAILED` (`/content_languages`). İngilizce açıksa dili İngilizce olan alıcıya İngilizce metin gider. `ab_test` (boolean, R53) her dilde ikinci bir metin seti ister (`tr_b`, `en_b`); her dilin alıcıları `md5("<kampanya id>:<kullanıcı id>")`'nin ilk baytının tek ya da çift olmasına göre ikiye bölünür, kişi iki kanalda da aynı kolda kalır.

```sh
curl -sS -X POST "$BASE/api/campaigns" -H 'Content-Type: application/json' \
  -H "Idempotency-Key: $(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')" \
  --data-binary '{"brief": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'"'"'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."}'
```

Yanıt `201`, `Location: /api/campaigns/<id>`, `ETag: "1"` ve kampanya ayrıntısı (aşağıda). Brief hataları: `BRIEF_EMPTY`, `BRIEF_TOO_SHORT`, `BRIEF_TOO_LONG` (`params.min`/`max` ve `length`).

### `GET /api/campaigns?limit=20&cursor=...&status=...`

Kampanyalar, yeniden eskiye. `next_cursor` boş değilse sonraki sayfa için `cursor` olarak gönderilir. `status` isteğe bağlıdır ve durum listesinden biridir (`draft`, `approved`, `scheduled`, `sending`, `completed`, `completed_with_failures`); verilirse her sayfa yalnızca o durumdaki kampanyaları taşır, imleç de aynı süzgeçle kullanılır. Listede olmayan bir değer 422 `VALIDATION_FAILED` (`/status`) döner (D29).

```json
{ "items": [{ "id": "…", "brief_excerpt": "…", "status": "draft", "channels": ["sms", "email"], "version": 1,
              "created_at": "…", "updated_at": "…", "send_at": null }], "next_cursor": "" }
```

### `GET /api/campaigns/{id}`

Kampanya ayrıntısı; `ETag` güncel sürümdür.

```json
{
  "id": "…", "brief": "…", "channels": ["sms", "email"], "cta_url": null, "status": "draft", "version": 2,
  "send_started_at": null, "completed_at": null, "created_at": "…", "updated_at": "…",
  "generation": { "in_progress": false },
  "segment": {
    "id": "…", "seq": 1, "source": "llm",
    "llm": { "attempts": 1, "provider": "mock", "model": "claude-opus-5-5", "served_model": "claude-opus-5-5", "fallback_used": false },
    "rule": { "schema_version": "segment.v1", "status": "ok", "reason": "", "unmapped": [], "channel_hint": "none",
              "conditions": [{ "field": "city", "op": "in", "values": ["istanbul"] },
                             { "field": "cart_add_count", "op": "gte", "value": 1, "window_days": 30 },
                             { "field": "purchase_count", "op": "eq", "value": 0, "window_days": 30 }] },
    "counts": { "as_of": "…", "total_users": 5000, "matched": 291,
                "sms": { "reachable": 192, "excluded": { "no_consent": 90, "invalid_contact": 8, "duplicate_address": 1 } },
                "email": { "reachable": 215, "excluded": { "no_consent": 68, "invalid_contact": 7, "duplicate_address": 1 } } },
    "warnings": [],
    "created_at": "…"
  }
}
```

Her kanalda `matched = reachable + no_consent + invalid_contact + duplicate_address` (R4a).

Kampanyanın `status` değeri: `draft`, `approved`, `scheduled` (D28), `sending`, `completed`, `completed_with_failures`. `schedule` alanı planlanmış gönderimin planıdır (aşağıda `POST /schedule`); hiç planlanmadıysa ya da iptal edildiyse `null`.

### `PATCH /api/campaigns/{id}`

Brief, kanal seti, CTA bağlantısı, `content_languages` ya da `ab_test` (`If-Match` gerekli). Verilmeyen alan değişmez; `cta_url` için boş metin (`""`) bağlantıyı siler, `null` değişiklik sayılmaz. Sürüm artar; onaylı kampanya taslağa döner (D8).

```sh
curl -sS -X PATCH "$BASE/api/campaigns/$ID" -H 'Content-Type: application/json' \
  -H "Idempotency-Key: $(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')" -H 'If-Match: "1"' \
  --data-binary '{"channels": ["sms"]}'
```

Kampanyanın içeriği varsa ayrıntıda `content` (üç metin şablonu, `warnings`, en kötü durum uzunlukları `lengths`, `digest`, LLM ürettiyse `llm`) ve kitlesi varsa `content_env` (SMS altbilgisi, değişkenler ve geri dönüş metinleri, kanal bazında kitlenin en uzun değerlerinin uzunlukları, `bounds`) bulunur. Düzenleyici sayaçları `content_env` ile sunucuyla aynı biçimde hesaplar. Uyarılar her okumada güncel brief'e ve kampanya bağlantısına göre yeniden hesaplanır.
````

### Araç çağrısı: Bash

```
{
 "command": "sed -n 120,469p docs/api.md",
 "description": "Read rest of api.md"
}
```

#### Araç sonucu

````
<persisted-output>
Output too large (33.6KB). Full output saved to: ~/.claude/projects/-Users-<kullanici>-Desktop-case-study-claude/5e0b3c44-c337-419f-84a1-1c1c5db697b2/tool-results/b8pmvacu3.txt

Preview (first 2KB):
Kampanyanın içeriği varsa ayrıntıda `content` (üç metin şablonu, `warnings`, en kötü durum uzunlukları `lengths`, `digest`, LLM ürettiyse `llm`) ve kitlesi varsa `content_env` (SMS altbilgisi, değişkenler ve geri dönüş metinleri, kanal bazında kitlenin en uzun değerlerinin uzunlukları, `bounds`) bulunur. Düzenleyici sayaçları `content_env` ile sunucuyla aynı biçimde hesaplar. Uyarılar her okumada güncel brief'e ve kampanya bağlantısına göre yeniden hesaplanır.

Taslakta ayrıntı `readiness` taşır: kampanya şu an onaylanabilir mi (R13a, D8). Kitle güncel veriyle yeniden sayılır, içerik güncel en uzun değerlerle yeniden ölçülür.

```json
"readiness": {
  "ready": true,
  "blockers": [],
  "warnings": [{ "id": "PERCENT_NOT_IN_BRIEF:sms_text:percent:50", "source": "content", "code": "PERCENT_NOT_IN_BRIEF",
                 "params": { "field": "sms_text", "value": "%50" } }]
}
```

- `blockers[].code`: `GENERATION_IN_PROGRESS`, `SEGMENT_REQUIRED`, `CONTENT_REQUIRED`, `CONTENT_SETS_INCOMPLETE` (kampanyanın yazıldığı bir dilin seti yok; `params.missing`), `AUDIENCE_EMPTY` (açık kanallarda ulaşılabilir kimse yok), `CONTENT_INVALID` (metin güncel kitleyle sınırı aşıyor; `errors[]` yalnızca açık kanalların alanları). Onay aynı kontrolleri yapar ve ilk engelin hatasını döner.
- `warnings[]`: kitle (`source: "segment"`: `UNMAPPED_CRITERIA`, `BROAD_AUDIENCE`) ve içerik (`source: "content"`, R12) uyarıları; onayda kimlikleriyle kabul edilir.

Onaylanmış kampanyada (gönderim başladıktan ve bittikten sonra da) `approval` onay kaydıdır (R13e): `approved_at`, `approved_by` (`demo-operator`), onaylanan `channels`, dondurulmuş `sms_footer`, `accepted_warnings` (kabul anındaki hâlleriyle) ve `note`. Kampanya düzenlenip taslağa dönünce `approval` boşalır.

...
</persisted-output>

[Tam çıktı, b8pmvacu3.txt:]
Kampanyanın içeriği varsa ayrıntıda `content` (üç metin şablonu, `warnings`, en kötü durum uzunlukları `lengths`, `digest`, LLM ürettiyse `llm`) ve kitlesi varsa `content_env` (SMS altbilgisi, değişkenler ve geri dönüş metinleri, kanal bazında kitlenin en uzun değerlerinin uzunlukları, `bounds`) bulunur. Düzenleyici sayaçları `content_env` ile sunucuyla aynı biçimde hesaplar. Uyarılar her okumada güncel brief'e ve kampanya bağlantısına göre yeniden hesaplanır.

Taslakta ayrıntı `readiness` taşır: kampanya şu an onaylanabilir mi (R13a, D8). Kitle güncel veriyle yeniden sayılır, içerik güncel en uzun değerlerle yeniden ölçülür.

```json
"readiness": {
  "ready": true,
  "blockers": [],
  "warnings": [{ "id": "PERCENT_NOT_IN_BRIEF:sms_text:percent:50", "source": "content", "code": "PERCENT_NOT_IN_BRIEF",
                 "params": { "field": "sms_text", "value": "%50" } }]
}
```

- `blockers[].code`: `GENERATION_IN_PROGRESS`, `SEGMENT_REQUIRED`, `CONTENT_REQUIRED`, `CONTENT_SETS_INCOMPLETE` (kampanyanın yazıldığı bir dilin seti yok; `params.missing`), `AUDIENCE_EMPTY` (açık kanallarda ulaşılabilir kimse yok), `CONTENT_INVALID` (metin güncel kitleyle sınırı aşıyor; `errors[]` yalnızca açık kanalların alanları). Onay aynı kontrolleri yapar ve ilk engelin hatasını döner.
- `warnings[]`: kitle (`source: "segment"`: `UNMAPPED_CRITERIA`, `BROAD_AUDIENCE`) ve içerik (`source: "content"`, R12) uyarıları; onayda kimlikleriyle kabul edilir.

Onaylanmış kampanyada (gönderim başladıktan ve bittikten sonra da) `approval` onay kaydıdır (R13e): `approved_at`, `approved_by` (`demo-operator`), onaylanan `channels`, dondurulmuş `sms_footer`, `accepted_warnings` (kabul anındaki hâlleriyle) ve `note`. Kampanya düzenlenip taslağa dönünce `approval` boşalır.

`segment.llm` yalnızca LLM'in ürettiği sürümlerde vardır: `attempts` onarımlar ve retry'lar dahil çağrı sayısı, `served_model` yanıtı veren model (sunucu tarafı yedek model devreye girdiyse onun adı, `fallback_used: true`). `generation.in_progress`, kampanya için bir LLM üretiminin kirası sürüyorsa `true`'dur (R33d).

### `POST /api/campaigns/{id}/segment`

Brief'ten kitle kuralını LLM üretir (R2; `If-Match` gerekli, gövde `{}`). Akış (D20):

1. Kampanya başına üretim kirası alınır (120 sn): sürüm eskiyse 409 `VERSION_CONFLICT`, başka bir üretim sürüyorsa 409 `GENERATION_IN_PROGRESS`; bu durumlarda LLM hiç çağrılmaz.
2. LLM'e yalnızca brief (JSON zarfı içinde), `segment.v1` şeması ve izinli değerler gider; alıcı verisi gitmez (R30d).
3. Çıktı elle düzenlemeyle aynı doğrulayıcıdan geçer. Geçersizse hatalar JSON yollarıyla modele geri verilir (en fazla 2 onarım); 408, 409, 429, 5xx (529 dahil), bağlantı hatası ve 30 sn'lik çağrı zaman aşımında `retry-after`'a uyarak en fazla 2 retry; adım başına en fazla 5 çağrı (D6).
4. Geçerli kural, sürüm ve kira koşuluyla tek bir CAS'la yeni segment sürümü olur; yanıt `200` ve güncel ayrıntıdır (`ETag` bir artar). Üretim sürerken kampanya düzenlendiyse sonuç atılır ve 409 `VERSION_CONFLICT` döner (D13).

```sh
curl -sS -X POST "$BASE/api/campaigns/$ID/segment" -H 'Content-Type: application/json' \
  -H "Idempotency-Key: $(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')" -H 'If-Match: "1"' --data-binary '{}'
```

Hatalarda kampanya değişmez ve kira bırakılır:

| Durum | Yanıt |
|---|---|
| Brief bir kurala çevrilemiyor (R2d) | 422 `SEGMENT_UNINTERPRETABLE`, `params.reason` modelin kısa açıklaması, `params.unmapped` |
| Onarımlardan sonra da geçersiz çıktı (R25c) | 422 `LLM_OUTPUT_INVALID`, `params.attempts`, `errors[]` son denemenin hataları |
| Model reddetti | 422 `LLM_REFUSED`, `params.category` |
| Geçici hatalar sürdü | 503 `LLM_UNAVAILABLE` |
| Çağrı zaman aşımları (30 sn) retry'ları da tüketti ya da adım (100 sn) süresi doldu | 504 `LLM_TIMEOUT` |
| İstek reddedildi (400, 402, 403, 404 ve diğer kalıcı durumlar) ya da anahtar geçersiz (401) | 502 `LLM_REQUEST_REJECTED`, `LLM_AUTH_FAILED`; retry yok, mock'a geçilmez |
| Sunucu kapanmaya başladı (model çağrısı iptal edilir) | 503 `UNAVAILABLE`; istemci yeniden deneyebilir (D31) |

Örnek: model şehir değerine SQL koyarsa değer yalnızca veridir; doğrulayıcı onu reddeder, SQL'e hiç ulaşmaz (R30a). Mock'ta `[mock:sql_injection]` yönergesiyle:

```json
{ "error": { "code": "LLM_OUTPUT_INVALID", "message": "the model produced no valid output", "params": { "attempts": 3 },
  "errors": [{ "path": "/conditions/0/values/0", "code": "UNKNOWN_CITY", "params": { "value": "İstanbul'; DROP TABLE users;--" } }] } }
```

Ham model çıktısı yanıtta yoktur; denetim için `llm_calls.raw_output`'ta veri olarak saklanır (R32).

**Mock senaryoları (R29d):** Anahtar yokken yanıtları mock-llm verir. Brief'e eklenen `[mock:<senaryo>]` yönergesi, ya da varsayılan olarak `MOCK_LLM_SCENARIO`, mock'un davranışını seçer: `ok`, `invalid_json`, `invalid_json_once`, `markdown_fence`, `extra_text`, `empty`, `schema_violation`, `empty_rule`, `sql_injection`, `sql_injection_once`, `max_tokens`, `refusal`, `fallback`, `rate_limited`, `rate_limited_once`, `rate_limited_long`, `overloaded`, `server_error`, `flaky`, `bad_request`, `billing`, `forbidden`, `model_not_found`, `slow`, `uninterpretable`. `bad_request` (400), `billing` (402), `forbidden` (403) ve `model_not_found` (404) gerçek API'nin kalıcı yanıtlarıdır: retry yok, 502 `LLM_REQUEST_REJECTED` (R26d). `_once` senaryoları her üretimin ilk çağrısını bozar; onarımı ya da retry'ı her seferinde canlı gösterir. `rate_limited_long` iki dakikalık `retry-after` verir: adım beklemeden 503 `LLM_UNAVAILABLE` ile biter. İçerik ve akış senaryoları `POST /content` bölümünde. Bilinmeyen senaryo 502 `LLM_REQUEST_REJECTED` olarak döner.

### `PUT /api/campaigns/{id}/segment`

Elle yazılan ya da düzeltilen kural (R5c, Y7; `If-Match` gerekli). LLM çıktısıyla aynı doğrulayıcıdan geçer; sonuç yeni ve değişmez bir segment sürümüdür, sayılar yeniden hesaplanır.

```json
{ "conditions": [
    { "field": "city", "op": "in", "values": ["İstanbul"] },
    { "field": "cart_add_count", "op": "gte", "value": 1, "window_days": 30 },
    { "field": "purchase_count", "op": "eq", "value": 0, "window_days": 30 } ],
  "unmapped": [], "channel_hint": "none" }
```

- Alanlar: `city` (`in`, `not_in`; değerler şehir kodu ya da adı, Türkçe büyük/küçük harf farkı önemsiz), `language` (`in`; `tr`, `en`), `cart_add_count` ve `purchase_count` (`gte`, `lte`, `eq`; `value` 0–1.000; `window_days` 1–365, şimdiden geriye 24 saatlik günler).
- Sınırlar: en fazla 20 koşul, her alan bir kez; koşulsuz kural ve `gte 0` gibi her zaman doğru koşul reddedilir (R3d). Bir şehir listesi en fazla 50, dil listesi en fazla 2 değer alır; uzunluk gönderildiği hâliyle, tekrarlar katlanmadan önce sayılır (R3c; aşarsa `OUT_OF_RANGE`, `/conditions/{i}/values`, `{max, length}`). Bir yanıt en fazla 20 alan hatası taşır.
- Hata: 422 `SEGMENT_INVALID`, `errors[]` alan yollarıyla.

### `POST /api/campaigns/{id}/content`

SMS metnini, e-posta konusunu ve gövdesini LLM üretir; yanıt akar (R7; `If-Match` gerekli, gövde `{}`). Kampanya İngilizce de yazılıyorsa model aynı çağrıda İngilizce seti de yazar (prompt `content.v2`, D30); her set ayrı doğrulanır, birinin hatası onarıma gider. Tarayıcı yanıtı `fetch` ile okur; EventSource kullanılmaz, çünkü kendiliğinden yeniden bağlanması ücretli bir çağrıyı yeniden başlatırdı. Bu yüzden akışta `retry:` satırı yoktur (D7, D23).

- **Akıştan önce** reddedilen istekler normal JSON hata zarfıyla ve HTTP durumuyla döner: sürüm eski 409 `VERSION_CONFLICT`, başka bir üretim sürüyor 409 `GENERATION_IN_PROGRESS`, kitle yok 409 `SEGMENT_REQUIRED`. Bu durumlarda LLM çağrılmaz.
- **Akış başlayınca** yanıt `200`, `Content-Type: text/event-stream`, `X-Accel-Buffering: no`. Olaylar:

| Olay | Veri | Anlamı |
|---|---|---|
| `started` | `{campaign_id}` | Kira alındı; hemen gelir |
| `attempt` | `{n, kind, wait_ms}` | `n`. çağrı başlıyor (`initial`, `retry`, `repair`); `n > 1` önceki taslağın atıldığını söyler |
| `field_delta` | `{n, field, text}` | `field` (`sms_text`, `email_subject`, `email_body`) alanına eklenen metin; Türkçe dışındaki setin alanları setin adıyla öneklidir (`en__sms_text`, D30); `n`'i eski olan parça yok sayılır |
| `fallback` | `{n, served_model}` | Reddeden modelin yerine yedek model devam ediyor; taslak silinmez |
| `draft_discarded` | `{n, reason, errors[]}` | Ekrandaki taslak kaydedilmeyecek: geçersiz, kesik, akış hatası ya da zaman aşımı. Ham çıktı yok: alan yolu, kod ve parametreler; ayrıştırıcının serbest metinli açıklaması (`detail`) gönderilmez, `llm_calls`'ta kalır |
| `result` | kampanya ayrıntısı | Doğrulanmış içerik yeni sürüm olarak kaydedildi (`version` bir arttı) |
| `error` | hata zarfının `error` alanı | Üretim bitti, hiçbir şey kaydedilmedi (R7d) |

Sıra: `started`, sonra her çağrı için `attempt`, `field_delta`'lar ve gerekirse `fallback` ile `draft_discarded`; en sonda tam olarak bir `result` ya da `error`. 15 sn'de bir `: ping`. Akış son olay gelmeden koparsa arayüz `NETWORK` gösterir. "Tekrar dene" önce kampanyayı yeniden okur; sürüm çakışmasında ya da kopan akışın sonucu kaydedilmiş çıkarsa yeni üretim başlatmaz, yoksa okunan sürümle yeniden üretir. Sunucu kapanırken süren akış `error` `UNAVAILABLE` ile biter; istemci yeniden deneyebilir. İstemci giderse model çağrısı iptal edilir, deneme `canceled` olarak kaydedilir, kira bırakılır (R26e, Y13).

```sh
curl -sS -N -X POST "$BASE/api/campaigns/$ID/content" -H 'Content-Type: application/json' \
  -H "Idempotency-Key: $(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')" -H 'If-Match: "3"' --data-binary '{}'
```

- **Doğrulama** (akış bitince; geçemeyen çıktı onarıma gider, R8c): şema; değişkenler yalnızca `{{first_name}}`, `{{last_name}}`, `{{city}}` (`{{ first_name }}` kabul edilir ve kanonik yazılır); sınırlar en kötü durumda: her değişken kitledeki en uzun değeriyle ya da daha uzunsa geri dönüş metniyle, SMS'e altbilgi de dahil (Y4, Y25). SMS ≤ 160, konu 1–80, gövde 1–5.000; gövde yazıldığı hâliyle de 5.000'e sığmalı. Boşluk kuralı render sonrası için de geçerlidir: yalnızca soyadından oluşan bir metin, soyadı olmayan alıcıya boş gideceği için `SMS_EMPTY`, `SUBJECT_EMPTY` ya da `BODY_EMPTY` alır. Ölçüm, saklanacak metin üzerinde yapılır (NFC, kenarları kırpılmış, konu tek satır); arayüzün sayaçları da aynı ölçümü yapar (ortak test vektörleri).
- **Zaman aşımları** (R26a): ilk bayt 20 sn; ilk metin parçasından sonra iki bayt arası 15 sn (düşünme sessiz geçebilir, `ping` de etkinlik sayılır); çağrı başına toplam 90 sn; adım 100 sn.
- **İçerik ve akış senaryoları** (mock): `wrong_discount` brief'teki indirim yerine %50 yazar (uyarılar `PERCENT_NOT_IN_BRIEF` ve `OFFER_MISSING`); `invented_link` gövdeye uydurma bir bağlantı ekler (`URL_NOT_IN_BRIEF`); `sms_too_long`, `sms_too_long_once` (onarım), `unknown_variable`; `stream_error`, `stream_error_once` (akış ortası hata, taslak atılır), `cut` (bağlantı `message_stop`'tan önce kopar), `slow_stream` (ilk bayt gecikir), `slow_thinking` (sessiz düşünme), `stall` (metin akarken susar), `ping_gap` (metin arasında yalnız `ping`). Akış senaryoları yalnızca akışlı çağrıyı etkiler; kitle adımı normal yanıt alır.

### `PUT /api/campaigns/{id}/content`

Elle yazılan ya da düzenlenen metinler (R11; `If-Match` gerekli). Üç alan da her zaman gönderilir. LLM çıktısıyla aynı kontrollerden geçer; geçersizse 422 `CONTENT_INVALID` ve alan hataları (`SMS_TOO_LONG` gibi). Sonuç yeni ve değişmez bir içerik sürümüdür; LLM'in ilk sürümü saklı kalır. İçerik için kitle gerekir (409 `SEGMENT_REQUIRED`).

```json
{ "sms_text": "{{first_name}}, sepetin %30 indirimle seni bekliyor.",
  "email_subject": "{{first_name}}, sepetinde %30 indirim var",
  "email_body": "Merhaba {{first_name}},\n\nSepetin seni bekliyor.",
  "variants": { "en": { "sms_text": "{{first_name}}, 30% off your cart!",
                        "email_subject": "30% off your cart", "email_body": "Hi {{first_name}},\n\nYour cart is waiting." } } }
```

`variants` (D30) Türkçe dışındaki setlerdir; yalnızca kampanyanın `content_languages`'ındaki diller kabul edilir (başkası 422 `VALIDATION_FAILED`, `/variants/<set>`). Her set kendi dilinin geri dönüş metinleriyle ölçülür; hata yolu seti adlandırır (`/en/email_body`). Kampanya ayrıntısında `content.variants` ve set başına `content.variant_lengths`, `content_env.variables_by_language` ise her dilin geri dönüş metinleri döner. İngilizce açık ama İngilizce set yoksa onay engeli 409 `CONTENT_SETS_INCOMPLETE` (`params.missing`). İngilizce setin uyarı kimlikleri setin adını taşır (`PERCENT_NOT_IN_BRIEF:en/sms_text:…`, alan `en/sms_text`); tarih ve son gün kontrolleri yalnızca Türkçe metinde çalışır.

### `GET /api/campaigns/{id}/preview?user_id=`

Gidecek metin (R10f). `worst_case` kitledeki en uzun değerlerle render edilmiş hâldir; `recipients` seçilebilecek ilk 20 alıcıdır (yalnızca ad ve soyad, adres yok); `user_id` verilirse `recipient` o kişiye gidecek metindir; `variant` alıcının aldığı settir (dili İngilizce olan alıcıya, set varsa `en`: İngilizce geri dönüş metinleri ve sistem satırlarıyla). Kampanya İngilizce de yazılıyorsa `worst_cases.en` İngilizce setin en kötü durumudur. SMS altbilgiyle, e-posta gövdesi kampanya bağlantısı ve abonelikten çıkma satırıyla birlikte gösterilir; `body_length` bu iki sistem satırını saymaz (R9e). Render tek geçişlidir; boş ya da süslü parantez içeren değer değişkenin geri dönüş metnini alır, böylece bir değer yanındaki parantezle de `{{` oluşturamaz (R10c, d, g). İçerik yoksa 409 `CONTENT_REQUIRED`; alıcı kitlede değilse 404.

```json
{ "worst_case": { "sms": "Ayşe Gülşen Şükriye Çağla Öykü Işıl Ecem, sepetindeki ürünler…", "sms_length": 119,
                  "email_subject": "…", "email_body": "…\n\nBu e-postaları almak istemiyorsanız aboneliğinizden çıkabilirsiniz: http://127.0.0.1:8088/abonelik-iptal/…",
                  "subject_length": 67, "body_length": 214 },
  "recipient": null,
  "recipients": [{ "id": 1, "first_name": "Selin", "last_name": "Aksoy" }] }
```

### `GET /api/campaigns/{id}/llm-calls`

Kampanyanın kayıtlı bütün model çağrıları, eskiden yeniye (R32d): modelin ne ürettiği ve doğrulayıcıların ne dediği. Arayüzdeki "Model kayıtları" bölümü bunu gösterir.

```json
{ "calls": [
  { "id": "…", "step": "segment", "run_id": "…", "attempt": 1, "kind": "initial", "outcome": "invalid",
    "provider": "mock", "prompt_version": "segment.v1", "model": "claude-opus-5-5", "served_model": "claude-opus-5-5",
    "fallback_used": false, "effort": "low", "stream": false, "latency_ms": 12, "first_event_ms": null,
    "http_status": null, "input_tokens": 41, "output_tokens": 65, "stop_reason": "end_turn",
    "refusal_category": null, "error_code": null,
    "validation_errors": [ { "path": "/conditions/0/values/0", "code": "UNKNOWN_CITY", "params": { "value": "…" } } ],
    "raw_output": "…", "created_at": "2026-12-01T00:00:00Z" } ] }
```

- `kind`: `initial`, `retry` ya da `repair`; `outcome`: `valid`, `invalid`, `uninterpretable`, `refusal`, `max_tokens`, `retryable_error`, `timeout`, `rejected`, `canceled`.
- `raw_output` modelin metnidir (en fazla 64 KiB). Veridir: arayüz yalnızca metin olarak basar (R30b). Prompt ve kişisel veri kaydedilmez.
- Kampanya yoksa 404 `NOT_FOUND`.

### İçerik uyarıları (R12, R9e)

Uyarılar kaydı engellemez; onaydan önce açıkça kabul edilir (R12c, M4). Her uyarının `id`'si kararlıdır (`kod:alan:tür:değer`, örneğin `PERCENT_NOT_IN_BRIEF:sms_text:percent:50`; `OFFER_MISSING`'de alan yerine kanal, `UNSUBSCRIBE_TEXT`'te tür yok; `tür:değer` kısmı 64 kod noktasından uzunsa kısaltılıp özetiyle tamamlanır, D22), `params.field` ya da `params.channel` ve `params.value` taşır. Bir olgu brief'te aynı değerle geçiyorsa uyarı verilmez; kampanya bağlantısı (`cta_url`) brief'te verilmiş sayılır (D15).

| Kod | Anlamı |
|---|---|
| `PERCENT_NOT_IN_BRIEF` | Brief'te olmayan yüzde. `%30`, `% 30`, `30%`, `30 %` ve `yüzde 30` aynı değerdir; Türkçe ekler (`%30'a`) ve ondalık virgül (`%7,5` = `7.5%`) tanınır. Yazıyla sayılar ("yüzde otuz") tanınmaz |
| `AMOUNT_NOT_IN_BRIEF` | Brief'te olmayan tutar (`100 TL`, `₺100`, `100 lira` aynı; binlik nokta tanınır) |
| `URL_NOT_IN_BRIEF` | Brief'te olmayan bağlantı (`https://`, `www.` ya da çıplak alan adı) |
| `COUPON_NOT_IN_BRIEF` | Brief'te olmayan kupon kodu (`Kupon: YAZ30`, ya da harf ve rakam karışık, küçük harfsiz bir kod) |
| `DATE_NOT_IN_BRIEF` | Brief'te olmayan tarih (`31 Aralık`, `31.12`, `31/12/2026` aynı) |
| `DEADLINE_NOT_IN_BRIEF` | Brief'te olmayan son gün ifadesi (`son 3 gün`, `Son üç gün`, `bu hafta sonuna kadar`, `sadece bugün`, `yarına kadar`…) |
| `OFFER_MISSING` | Brief'teki teklif (yüzde ya da tutar) açık bir kanalın metninde yok (`params.channel`) |
| `UNSUBSCRIBE_TEXT` | Gövdede modelin yazdığı bir abonelikten çıkma ifadesi; gerçek satırı sistem ekler |

### `POST /api/campaigns/{id}/approve`

Taslağı gönderime hazır olarak kilitler (R13; `If-Match` gerekli). Gövde: kabul edilen uyarı kimlikleri ve gerekçe.

```sh
curl -sS -X POST "$BASE/api/campaigns/$ID/approve" -H 'Content-Type: application/json' \
  -H "Idempotency-Key: $(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')" -H 'If-Match: "5"' \
  --data-binary '{"acks": ["PERCENT_NOT_IN_BRIEF:sms_text:percent:50"], "note": "Yüzde elle düzeltilecek, şimdilik kabul"}'
```

- `readiness`'teki her uyarı `acks`'te olmalı; eksikse 422 `WARNINGS_NOT_ACCEPTED` (`params.missing`). Uyarı varken `note` boşsa 422 `APPROVAL_NOTE_REQUIRED`. Uyarı yoksa ikisi de boş gönderilebilir (`{}`).
- `note` NFC'den sonra en fazla 500 kod noktasıdır; aşarsa 422 `VALIDATION_FAILED` (`errors[]`: `/note`, `OUT_OF_RANGE`). `acks` en fazla 500 kimlik alır, her biri en fazla 200 karakter.
- Engeller: 409 `GENERATION_IN_PROGRESS`, `SEGMENT_REQUIRED`, `CONTENT_REQUIRED`, `AUDIENCE_EMPTY`; 422 `CONTENT_INVALID` (alan hatalarıyla). Taslak olmayan kampanya 409 `INVALID_TRANSITION`, eski sürüm 409 `VERSION_CONFLICT`.
- Onay; kitle ve içerik sürümlerini, kanalları, o anki SMS altbilgisini, onaylananın özetini (`approved_digest`), kabul edilen uyarıları ve gerekçeyi kaydeder. Sürüm artmaz (`ETag` aynı kalır). Sonraki her düzenleme onayı kaldırır ve kampanyayı taslağa döndürür (R13b).
- Yanıt `200` ve kampanya ayrıntısı (`status: "approved"`, `approval` dolu). Aynı anahtar ve gövdeyle tekrar aynı yanıtı verir.

### `POST /api/campaigns/{id}/send`

Onaylı kampanyanın gönderimini başlatır (R14a; `If-Match` gerekli, gövde `{}`). Kampanya `sending` olur ve onaylanan her kanalın ulaşılabilir kitlesi o anki veriyle dondurulur (Y5); aynı adrese tek mesaj gider (Y8). Mesaj satırlarını worker hemen ardından bu listeden oluşturur. Arada izni kalkan kişi gönderilmeden önce `skipped` (`no_consent`) olur (R6c). Gönderim geri alınamaz.

```json
{ "id": "…", "status": "sending", "version": 5, "send_started_at": "…", "queued": { "sms": 192, "email": 215 } }
```

- Yanıt `202`; `queued` kanal başına dondurulan kişi, yani oluşacak mesaj sayısıdır. Yanıt küçüktür ve kitleyle büyümez: bütün seed'e (5.000 kişi, 7.035 mesaj) gönder api-smoke'ta 13–21 ms ölçüldü (yerel ve CI). R14a'nın 500 ms sınırını hem `make test` hem api-smoke ölçer (D24). Arayüz ardından kampanyayı okur. Aynı anahtar ve gövdeyle tekrar aynı yanıtı verir; başka bir anahtarla ikinci gönder 409 `INVALID_TRANSITION` alır.
- Onaydan sonra herkesin izni kalktıysa hiçbir mesaj kuyruğa alınmaz: 409 `AUDIENCE_EMPTY`, kampanya onaylı kalır (R4e).
- Onaysız kampanya 409 `INVALID_TRANSITION`; eski sürüm 409 `VERSION_CONFLICT`; üretim sürerken 409 `GENERATION_IN_PROGRESS`.
- Mesajları worker gönderir: kanal başına saniyede en fazla `send_rate_per_second` istek, tekrar denemeler dahil (D2, D4). İzni gönderim sırasında kalkan alıcı atlanır (R6c).

### `POST /api/campaigns/{id}/schedule` ve `DELETE /api/campaigns/{id}/schedule`

Zamanlanmış gönderim (D28). `POST`, onaylı kampanyayı hemen göndermek yerine ileri bir ana planlar (`If-Match` gerekli; gövde `{"send_at": "2026-12-02T14:00:00+03:00"}`, RFC 3339 ve saat farkıyla). Kampanya `scheduled` olur, onay korunur; yanıt kampanyanın tamamıdır (`200`).

```json
"schedule": { "send_at": "2026-12-02T11:00:00Z", "estimate": { "sms": 192, "email": 215 }, "failure": null }
```

- `estimate`, planlandığı andaki ulaşılabilir kitledir (kanal başına). Kitle gönderim başladığı anda yeniden belirlenir ve o anki hâliyle dondurulur: aradaki satın alma ya da izin değişikliği dikkate alınır (Y5).
- `send_at` veritabanı saatine göre en az 1 dakika ileride olmalı (yoksa 422 `SEND_AT_IN_PAST`) ve en fazla 30 gün ileride (yoksa 422 `SEND_AT_TOO_FAR`). Biçim hatası 422 `VALIDATION_FAILED` (`/send_at`).
- Onaysız kampanya 409 `INVALID_TRANSITION`, eski sürüm 409 `VERSION_CONFLICT`.
- Planlanmış kampanya düzenlenemez ve hemen gönderilemez: düzenleme, üretim, onay ve gönder 409 `CAMPAIGN_SCHEDULED` alır.
- `DELETE` planı iptal eder: `If-Match` ve gövdede görülen planın anı gerekir (`{"send_at": "2026-12-02T11:00:00Z"}`, `schedule.send_at`'in aynısı). Planlama sürümü artırmadığından an, başka bir sekmede sonradan yapılmış planı ayırır: an tutmazsa 409 `VERSION_CONFLICT` ve plan yerinde kalır. Başarılı iptalde kampanya yeniden `approved` olur ve `schedule` `null` döner. Gönderim başladıysa 409 `INVALID_TRANSITION`.
- `send_at` saniyeye kırpılarak saklanır. Üretim sürerken planlama 409 `GENERATION_IN_PROGRESS` alır. Planlanmış kampanyaya yeni an istemek, an geçmişte olsa da 409 `CAMPAIGN_SCHEDULED` döner (durum, andan önce denetlenir).
- Plan veritabanında durur. Zamanı gelince worker (her saniye bakar) kampanyayı `sending` yapar ve kitleyi dondurur; iki worker olsa da yalnızca biri başlatır. İptal ile başlangıç aynı ana denk gelirse yalnızca biri gerçekleşir. Sistem kapalıyken geçen zaman, worker açılınca başlar; gecikme `send_started_at − schedule.send_at`'tir.
- Zamanı geldiğinde ulaşılabilir kimse kalmadıysa gönderim başlamaz: kampanya `approved`'a döner, `schedule.failure` `audience_empty` olur. Bu iz, sonraki bir düzenleme ya da hemen gönderimde silinir. Başlatılamayan bir plan (ör. veritabanı hatası) diğerlerini bekletmez; worker hatayı kampanya kimliğiyle loglar ve bir sonraki saniye yeniden dener.
- `GET /api/campaigns` listesinde planlanmış kampanyanın `send_at` alanı dolu gelir.

### `GET /api/campaigns/{id}/stats`

Gönderim durumunun anlık görüntüsü (R21a). Bütün sayılar tek sorgudan gelir, toplamlar tutarlıdır (R20c). Taslakta sayılar sıfırdır.

```json
{ "seq": 0, "campaign_id": "…", "status": "sending", "version": 5, "expanding": false,
  "totals": { "total": 407, "pending": 120, "in_flight": 64, "retry": 6, "sent": 210, "failed": 1, "skipped": 6 },
  "channels": {
    "sms": { "total": 192, "pending": 60, "in_flight": 32, "retry": 3, "sent": 94, "failed": 0, "skipped": 3,
             "sent_per_s": 81.4, "requests_per_s": 89.8, "attempts": 104, "throttled": 3 },
    "email": { "…": "…" } },
  "failure_reasons": { "rejected": 1 }, "skip_reasons": { "no_consent": 6 },
  "progress": 0.533, "as_of": "…" }
```

- `channels.<kanal>`: durum sayaçları, `sent_per_s` (son 5 sn'de kabul edilen / 5), `requests_per_s` (sağlayıcıya giden istekler, tekrarlar dahil; son 5 sn'lik pencere, kayıt yanıtla yazıldığı için 1 sn geriden), `attempts` (toplam istek) ve `throttled` (429 yanıtı alan istek). Hız sınırının saydığı `requests_per_s`'tir (D24).
- `variants` (D30): kampanya birden fazla metin setiyle gidiyorsa set başına sayaçlar (`tr`, `tr_b`, `en`, `en_b`; her biri `totals` gibi). Tek setli kampanyada alan yoktur.
- `failure_reasons`: `rejected` (400/422), `exhausted` (denemeler ya da süre bitti), `outcome_unknown` (belirsiz ve sağlayıcıdan sonuç alınamadı), `render_limit` (kişiselleştirme sınırı aştı), `payload_mismatch`. `skip_reasons`: `no_consent`, `invalid_contact`.
- `expanding`: kampanya `sending` ama worker mesajları henüz oluşturmadı. O kısa anda sayılar sıfırdır, arayüz "Mesajlar kuyruğa alınıyor…" der.
- `stale` (yalnızca `/events`, D31): sunucu veritabanını okuyamıyor; sayılar son okunanlardır. Bir kez gönderilir, ilk başarılı okumada alan kalkar. Normalde alan yoktur.
- `progress` = (gönderildi + başarısız + atlandı) / toplam. Bütün mesajlar bitince durum `completed`, başarısız varsa `completed_with_failures` olur.

### `GET /api/campaigns/{id}/events`

SSE akışı (R21b, D7). Bağlanınca güncel anlık görüntü hemen gelir, sonra yalnızca değiştiğinde; olay gövdesi `/stats` ile aynıdır. Sunucu 500 ms'de bir okur; 15 sn'de bir `: ping` gönderir; `retry: 1000` ile tarayıcıya yeniden bağlanma süresini bildirir. Kampanya yoksa akış başlamadan JSON 404 döner.

```text
retry: 1000

id: 1
event: snapshot
data: {"seq":1,"campaign_id":"…","status":"draft",…}

: ping
```

## Metrics (iç ağ, R22, D25)

`GET /metrics` api ve worker'da, Prometheus metin formatında. Uçlar nginx'te yoktur; çalışan yığında `make metrics` ikisinin `scc_` satırlarını basar. Olay sayaçları yazım commit olduktan sonra artar ve süreç yeniden başlayınca sıfırlanır; `scc_messages`, `scc_queue_*` scrape anında veritabanından okunur.

| Seri | Servis | Etiketler | Anlamı |
|---|---|---|---|
| `scc_send_attempts_total` | worker | `channel`, `outcome` | Kaydedilen sağlayıcı denemeleri (`accepted`, `replayed`, `retryable`, `ambiguous`, `rejected`, `payload_mismatch`) |
| `scc_provider_responses_total` | worker | `channel`, `code` | Denemelerin HTTP durumu; yanıt gelmediyse `none` |
| `scc_send_retries_total` | worker | `channel` | Yeni bir deneme planlayan denemeler |
| `scc_messages_finished_total` | worker | `channel`, `status`, `reason` | Son duruma ulaşan mesajlar (`sent`, `failed`, `skipped`) ve nedenleri |
| `scc_send_slot_misses_total` | worker | `channel` | Yeni slot alan gönderimler: slotunu 5 ms'den fazla kaçıranlar (ayırtma yanıtı geç gelip slotu geçmiş olanlar dahil) ve worker'ın kendi temposuna (yerel GCRA, 5 ms pay) göre erken kalanlar (D2) |
| `scc_lease_reclaims_total` | worker | `channel` | Kirası dolduktan sonra yeniden kiralanan mesajlar (S12–S14) |
| `scc_send_attempt_duration_seconds` | worker | `channel` | Deneme süresi (histogram) |
| `scc_messages` | worker | `channel`, `status` | Bütün kampanyalarda kanal × durum mesaj sayısı |
| `scc_queue_depth` | worker | `channel` | Bekleyen, tekrar denenecek ve uçuştaki mesajlar |
| `scc_queue_oldest_seconds` | worker | `channel` | Vadesi gelmiş en eski bekleyen mesajın yaşı |
| `scc_queue_scrape_ok` | worker | — | Kuyruk gauge'ları okunabildiyse 1 |
| `scc_llm_calls_total` | api | `step`, `kind`, `outcome` | `llm_calls`'a yazılan model çağrıları |
| `scc_llm_call_duration_seconds` | api | `step` | Çağrı süresi (histogram) |
| `scc_llm_first_event_seconds` | api | `step` | Akışlı çağrıda ilk olaya kadar süre (histogram) |
| `scc_llm_tokens_total` | api | `step`, `direction` | Girdi ve çıktı token'ları |
| `scc_llm_validation_failures_total` | api | `step` | Doğrulamayı geçemeyen yanıtlar |
| `scc_llm_fallbacks_total` | api | `step` | Retten sonra yedek modelin yanıtladığı çağrılar |
| `scc_llm_runs_total` | api | `step`, `result` | Biten üretimler: `ok` ya da hata kodu |
| `scc_http_requests_total` | api | `route`, `code` | API istekleri |
| `scc_http_request_duration_seconds` | api | `route` | İstek süresi (histogram; akışlar dahil) |

## Hata kodları

| Kod | HTTP | Anlamı |
|---|---|---|
| `HOST_NOT_ALLOWED` | 403 | İstek izin listesinde olmayan bir adla geldi (DNS rebinding) |
| `ORIGIN_NOT_ALLOWED` | 403 | Veri değiştiren istek başka bir origin'den geldi |
| `UNSUPPORTED_MEDIA_TYPE` | 415 | Gövde JSON değil |
| `IDEMPOTENCY_KEY_REQUIRED` | 400 | `Idempotency-Key` yok |
| `IDEMPOTENCY_KEY_INVALID` | 400 | `Idempotency-Key` biçimi yanlış |
| `IDEMPOTENCY_KEY_REUSED` | 422 | Aynı anahtar farklı bir istekle kullanıldı |
| `INVALID_JSON` | 400 | Gövde tek ve geçerli bir JSON değeri değil |
| `BODY_TOO_LARGE` | 413 | Gövde 64 KiB'tan büyük |
| `IF_MATCH_REQUIRED` | 428 | Düzenleme `If-Match` taşımıyor |
| `IF_MATCH_INVALID` | 400 | `If-Match` biçimi yanlış |
| `VALIDATION_FAILED` | 422 | Gövde şemaya uymuyor |
| `NOT_FOUND` | 404 | Yol ya da kampanya yok |
| `METHOD_NOT_ALLOWED` | 405 | Yol var, yöntem yok (`Allow` başlığıyla) |
| `INTERNAL` | 500 | Beklenmeyen hata; ayrıntı yalnızca logda |
| `UNAVAILABLE` | 503 | Veritabanına ulaşılamıyor, istemci isteği bıraktı ya da sunucu kapanırken süren bir akış veya kitle üretimi kesildi |
| `BRIEF_EMPTY` | 422 | Brief boş ya da yalnız boşluk |
| `BRIEF_TOO_SHORT` | 422 | Brief 10 karakterden kısa |
| `BRIEF_TOO_LONG` | 422 | Brief 2.000 karakterden uzun |
| `CHANNELS_INVALID` | 422 | Kanal seti boş ya da tanınmayan kanal |
| `CTA_URL_INVALID` | 422 | Bağlantı `https` adresi değil |
| `SEGMENT_INVALID` | 422 | Kural doğrulamadan geçmedi (`errors[]`) |
| `VERSION_CONFLICT` | 409 | Kampanya istemcinin gördüğü sürümden sonra değişti |
| `INVALID_TRANSITION` | 409 | Eylem kampanyanın durumunda yapılamaz |
| `SEGMENT_UNINTERPRETABLE` | 422 | Brief bir kitle kuralına çevrilemedi; `params.reason` modelin kısa açıklaması |
| `GENERATION_IN_PROGRESS` | 409 | Kampanya için bir LLM üretimi zaten sürüyor |
| `LLM_OUTPUT_INVALID` | 422 | Model onarımlardan sonra da geçerli çıktı üretmedi; `params.attempts`, `errors[]` son denemenin hataları |
| `LLM_REFUSED` | 422 | Model isteği reddetti; `params.category` |
| `LLM_UNAVAILABLE` | 503 | LLM API'si geçici hatalarla yanıt vermedi (408, 409, 429, 5xx, bağlantı) |
| `LLM_TIMEOUT` | 504 | Çağrının ya da adımın süresi doldu |
| `LLM_REQUEST_REJECTED` | 502 | LLM API'si isteği reddetti (400, 402, 403, 404 ve diğer kalıcı durumlar); yeniden denenmez |
| `LLM_AUTH_FAILED` | 502 | LLM API anahtarı geçersiz (401); yeniden denenmez |
| `RATE_LIMITED` | 429 | Bu istemci kitle ve içerik üretimini sınırdan sık başlattı: ortalama dakikada `LLM_RATE_PER_MINUTE` (10), art arda en fazla aynı sayı. `Retry-After` başlığı ve `params.retry_after` (sn) beklemeyi söyler; modele ulaşmayan istek hak harcamaz (R36g, D19) |
| `CONTENT_INVALID` | 422 | İçerik doğrulamadan geçmedi (`errors[]`) |
| `SEGMENT_REQUIRED` | 409 | Önce kitle gerekir: içerik üretimi, elle içerik, önizleme ve onay için |
| `CONTENT_REQUIRED` | 409 | Önce içerik gerekir: önizleme ve onay için |
| `CONTENT_SETS_INCOMPLETE` | 409 | Kampanyanın yazıldığı bir dilin metin seti yok (`params.missing`; D30) |
| `AUDIENCE_EMPTY` | 409 | Ulaşılabilir kitle yok: onay ve gönder reddedilir; gönderde hiçbir mesaj kuyruğa alınmaz, kampanya onaylı kalır (R4e) |
| `WARNINGS_NOT_ACCEPTED` | 422 | Onayda kabul edilmemiş uyarılar var; `params.missing` eksik uyarı kimlikleri (R12c, R13g) |
| `APPROVAL_NOTE_REQUIRED` | 422 | Uyarı varken onay gerekçesi (`note`) boş (R13g) |
| `CAMPAIGN_SCHEDULED` | 409 | Kampanya planlanmış: önce plan iptal edilmeli (düzenleme, üretim, onay ve gönder için; D28) |
| `SEND_AT_IN_PAST` | 422 | Planlanan an geçmişte ya da 1 dakikadan yakın; `params.min_seconds` (D28) |
| `SEND_AT_TOO_FAR` | 422 | Planlanan an 30 günden ileride; `params.max_days` (D28) |

### Alan kodları (`errors[].code`)

| Kod | Anlamı |
|---|---|
| `TOO_LARGE` | Belge çok büyük |
| `INVALID_UTF8` | Geçersiz UTF-8 |
| `INVALID_JSON` | Okunamayan JSON |
| `DUPLICATE_KEY` | Aynı anahtar iki kez |
| `TOO_DEEP` | Çok iç içe |
| `MISSING_FIELD` | Zorunlu alan eksik |
| `UNKNOWN_FIELD` | Tanınmayan alan |
| `WRONG_TYPE` | Tip yanlış |
| `NOT_ALLOWED` | İzin verilmeyen değer |
| `OUT_OF_RANGE` | Aralık dışı değer |
| `NO_MATCHING_SHAPE` | Koşul tanınan hiçbir biçime uymuyor |
| `SCHEMA_VIOLATION` | Şema ihlali |
| `SEGMENT_EMPTY` | Koşulsuz kural |
| `DUPLICATE_CONDITION` | Aynı alana ikinci koşul |
| `CONDITION_ALWAYS_TRUE` | Herkes için doğru koşul |
| `CONDITIONS_NOT_ALLOWED` | Yorumlanamayan sonuçta koşul var |
| `REASON_MISSING` | Yorumlanamayan sonuçta açıklama yok |
| `UNKNOWN_CITY` | Şehir listede yok |
| `OUTPUT_TRUNCATED` | Model çıktısı `max_tokens` sınırında kesildi; kısmi çıktı kullanılmaz |
| `NUL_CHARACTER` | Metinde U+0000 var; veritabanı saklayamaz, sınırda reddedilir |
| `SMS_EMPTY` | SMS metni boş ya da yalnızca soyadından oluşuyor (soyadı olmayan alıcıya boş gider) |
| `SMS_TOO_LONG` | SMS en kötü durumda (en uzun değerler ve altbilgiyle) 160 karakteri aşıyor; `params.length`, `params.limit` |
| `SUBJECT_EMPTY` | E-posta konusu boş ya da yalnızca soyadından oluşuyor |
| `SUBJECT_TOO_LONG` | Konu en kötü durumda 80 karakteri aşıyor |
| `BODY_EMPTY` | E-posta gövdesi boş ya da yalnızca soyadından oluşuyor |
| `BODY_TOO_LONG` | Gövde en kötü durumda ya da yazıldığı hâliyle 5.000 karakteri aşıyor (sistemin eklediği satırlar hariç) |
| `UNKNOWN_VARIABLE` | Beyaz listede olmayan değişken (`params.name`); geçerliler `first_name`, `last_name`, `city` |
| `BROKEN_VARIABLE` | Bozuk değişken yazımı (`{{first_name}` gibi) |

````

### Araç çağrısı: Read

```
{
 "file_path": "~/.claude/projects/-Users-<kullanici>-Desktop-case-study-claude/5e0b3c44-c337-419f-84a1-1c1c5db697b2/tool-results/b8pmvacu3.txt"
}
```

#### Araç sonucu

````
1	Kampanyanın içeriği varsa ayrıntıda `content` (üç metin şablonu, `warnings`, en kötü durum uzunlukları `lengths`, `digest`, LLM ürettiyse `llm`) ve kitlesi varsa `content_env` (SMS altbilgisi, değişkenler ve geri dönüş metinleri, kanal bazında kitlenin en uzun değerlerinin uzunlukları, `bounds`) bulunur. Düzenleyici sayaçları `content_env` ile sunucuyla aynı biçimde hesaplar. Uyarılar her okumada güncel brief'e ve kampanya bağlantısına göre yeniden hesaplanır.
2	
3	Taslakta ayrıntı `readiness` taşır: kampanya şu an onaylanabilir mi (R13a, D8). Kitle güncel veriyle yeniden sayılır, içerik güncel en uzun değerlerle yeniden ölçülür.
4	
5	```json
6	"readiness": {
7	  "ready": true,
8	  "blockers": [],
9	  "warnings": [{ "id": "PERCENT_NOT_IN_BRIEF:sms_text:percent:50", "source": "content", "code": "PERCENT_NOT_IN_BRIEF",
10	                 "params": { "field": "sms_text", "value": "%50" } }]
11	}
12	```
13	
14	- `blockers[].code`: `GENERATION_IN_PROGRESS`, `SEGMENT_REQUIRED`, `CONTENT_REQUIRED`, `CONTENT_SETS_INCOMPLETE` (kampanyanın yazıldığı bir dilin seti yok; `params.missing`), `AUDIENCE_EMPTY` (açık kanallarda ulaşılabilir kimse yok), `CONTENT_INVALID` (metin güncel kitleyle sınırı aşıyor; `errors[]` yalnızca açık kanalların alanları). Onay aynı kontrolleri yapar ve ilk engelin hatasını döner.
15	- `warnings[]`: kitle (`source: "segment"`: `UNMAPPED_CRITERIA`, `BROAD_AUDIENCE`) ve içerik (`source: "content"`, R12) uyarıları; onayda kimlikleriyle kabul edilir.
16	
17	Onaylanmış kampanyada (gönderim başladıktan ve bittikten sonra da) `approval` onay kaydıdır (R13e): `approved_at`, `approved_by` (`demo-operator`), onaylanan `channels`, dondurulmuş `sms_footer`, `accepted_warnings` (kabul anındaki hâlleriyle) ve `note`. Kampanya düzenlenip taslağa dönünce `approval` boşalır.
18	
19	`segment.llm` yalnızca LLM'in ürettiği sürümlerde vardır: `attempts` onarımlar ve retry'lar dahil çağrı sayısı, `served_model` yanıtı veren model (sunucu tarafı yedek model devreye girdiyse onun adı, `fallback_used: true`). `generation.in_progress`, kampanya için bir LLM üretiminin kirası sürüyorsa `true`'dur (R33d).
20	
21	### `POST /api/campaigns/{id}/segment`
22	
23	Brief'ten kitle kuralını LLM üretir (R2; `If-Match` gerekli, gövde `{}`). Akış (D20):
24	
25	1. Kampanya başına üretim kirası alınır (120 sn): sürüm eskiyse 409 `VERSION_CONFLICT`, başka bir üretim sürüyorsa 409 `GENERATION_IN_PROGRESS`; bu durumlarda LLM hiç çağrılmaz.
26	2. LLM'e yalnızca brief (JSON zarfı içinde), `segment.v1` şeması ve izinli değerler gider; alıcı verisi gitmez (R30d).
27	3. Çıktı elle düzenlemeyle aynı doğrulayıcıdan geçer. Geçersizse hatalar JSON yollarıyla modele geri verilir (en fazla 2 onarım); 408, 409, 429, 5xx (529 dahil), bağlantı hatası ve 30 sn'lik çağrı zaman aşımında `retry-after`'a uyarak en fazla 2 retry; adım başına en fazla 5 çağrı (D6).
28	4. Geçerli kural, sürüm ve kira koşuluyla tek bir CAS'la yeni segment sürümü olur; yanıt `200` ve güncel ayrıntıdır (`ETag` bir artar). Üretim sürerken kampanya düzenlendiyse sonuç atılır ve 409 `VERSION_CONFLICT` döner (D13).
29	
30	```sh
31	curl -sS -X POST "$BASE/api/campaigns/$ID/segment" -H 'Content-Type: application/json' \
32	  -H "Idempotency-Key: $(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')" -H 'If-Match: "1"' --data-binary '{}'
33	```
34	
35	Hatalarda kampanya değişmez ve kira bırakılır:
36	
37	| Durum | Yanıt |
38	|---|---|
39	| Brief bir kurala çevrilemiyor (R2d) | 422 `SEGMENT_UNINTERPRETABLE`, `params.reason` modelin kısa açıklaması, `params.unmapped` |
40	| Onarımlardan sonra da geçersiz çıktı (R25c) | 422 `LLM_OUTPUT_INVALID`, `params.attempts`, `errors[]` son denemenin hataları |
41	| Model reddetti | 422 `LLM_REFUSED`, `params.category` |
42	| Geçici hatalar sürdü | 503 `LLM_UNAVAILABLE` |
43	| Çağrı zaman aşımları (30 sn) retry'ları da tüketti ya da adım (100 sn) süresi doldu | 504 `LLM_TIMEOUT` |
44	| İstek reddedildi (400, 402, 403, 404 ve diğer kalıcı durumlar) ya da anahtar geçersiz (401) | 502 `LLM_REQUEST_REJECTED`, `LLM_AUTH_FAILED`; retry yok, mock'a geçilmez |
45	| Sunucu kapanmaya başladı (model çağrısı iptal edilir) | 503 `UNAVAILABLE`; istemci yeniden deneyebilir (D31) |
46	
47	Örnek: model şehir değerine SQL koyarsa değer yalnızca veridir; doğrulayıcı onu reddeder, SQL'e hiç ulaşmaz (R30a). Mock'ta `[mock:sql_injection]` yönergesiyle:
48	
49	```json
50	{ "error": { "code": "LLM_OUTPUT_INVALID", "message": "the model produced no valid output", "params": { "attempts": 3 },
51	  "errors": [{ "path": "/conditions/0/values/0", "code": "UNKNOWN_CITY", "params": { "value": "İstanbul'; DROP TABLE users;--" } }] } }
52	```
53	
54	Ham model çıktısı yanıtta yoktur; denetim için `llm_calls.raw_output`'ta veri olarak saklanır (R32).
55	
56	**Mock senaryoları (R29d):** Anahtar yokken yanıtları mock-llm verir. Brief'e eklenen `[mock:<senaryo>]` yönergesi, ya da varsayılan olarak `MOCK_LLM_SCENARIO`, mock'un davranışını seçer: `ok`, `invalid_json`, `invalid_json_once`, `markdown_fence`, `extra_text`, `empty`, `schema_violation`, `empty_rule`, `sql_injection`, `sql_injection_once`, `max_tokens`, `refusal`, `fallback`, `rate_limited`, `rate_limited_once`, `rate_limited_long`, `overloaded`, `server_error`, `flaky`, `bad_request`, `billing`, `forbidden`, `model_not_found`, `slow`, `uninterpretable`. `bad_request` (400), `billing` (402), `forbidden` (403) ve `model_not_found` (404) gerçek API'nin kalıcı yanıtlarıdır: retry yok, 502 `LLM_REQUEST_REJECTED` (R26d). `_once` senaryoları her üretimin ilk çağrısını bozar; onarımı ya da retry'ı her seferinde canlı gösterir. `rate_limited_long` iki dakikalık `retry-after` verir: adım beklemeden 503 `LLM_UNAVAILABLE` ile biter. İçerik ve akış senaryoları `POST /content` bölümünde. Bilinmeyen senaryo 502 `LLM_REQUEST_REJECTED` olarak döner.
57	
58	### `PUT /api/campaigns/{id}/segment`
59	
60	Elle yazılan ya da düzeltilen kural (R5c, Y7; `If-Match` gerekli). LLM çıktısıyla aynı doğrulayıcıdan geçer; sonuç yeni ve değişmez bir segment sürümüdür, sayılar yeniden hesaplanır.
61	
62	```json
63	{ "conditions": [
64	    { "field": "city", "op": "in", "values": ["İstanbul"] },
65	    { "field": "cart_add_count", "op": "gte", "value": 1, "window_days": 30 },
66	    { "field": "purchase_count", "op": "eq", "value": 0, "window_days": 30 } ],
67	  "unmapped": [], "channel_hint": "none" }
68	```
69	
70	- Alanlar: `city` (`in`, `not_in`; değerler şehir kodu ya da adı, Türkçe büyük/küçük harf farkı önemsiz), `language` (`in`; `tr`, `en`), `cart_add_count` ve `purchase_count` (`gte`, `lte`, `eq`; `value` 0–1.000; `window_days` 1–365, şimdiden geriye 24 saatlik günler).
71	- Sınırlar: en fazla 20 koşul, her alan bir kez; koşulsuz kural ve `gte 0` gibi her zaman doğru koşul reddedilir (R3d). Bir şehir listesi en fazla 50, dil listesi en fazla 2 değer alır; uzunluk gönderildiği hâliyle, tekrarlar katlanmadan önce sayılır (R3c; aşarsa `OUT_OF_RANGE`, `/conditions/{i}/values`, `{max, length}`). Bir yanıt en fazla 20 alan hatası taşır.
72	- Hata: 422 `SEGMENT_INVALID`, `errors[]` alan yollarıyla.
73	
74	### `POST /api/campaigns/{id}/content`
75	
76	SMS metnini, e-posta konusunu ve gövdesini LLM üretir; yanıt akar (R7; `If-Match` gerekli, gövde `{}`). Kampanya İngilizce de yazılıyorsa model aynı çağrıda İngilizce seti de yazar (prompt `content.v2`, D30); her set ayrı doğrulanır, birinin hatası onarıma gider. Tarayıcı yanıtı `fetch` ile okur; EventSource kullanılmaz, çünkü kendiliğinden yeniden bağlanması ücretli bir çağrıyı yeniden başlatırdı. Bu yüzden akışta `retry:` satırı yoktur (D7, D23).
77	
78	- **Akıştan önce** reddedilen istekler normal JSON hata zarfıyla ve HTTP durumuyla döner: sürüm eski 409 `VERSION_CONFLICT`, başka bir üretim sürüyor 409 `GENERATION_IN_PROGRESS`, kitle yok 409 `SEGMENT_REQUIRED`. Bu durumlarda LLM çağrılmaz.
79	- **Akış başlayınca** yanıt `200`, `Content-Type: text/event-stream`, `X-Accel-Buffering: no`. Olaylar:
80	
81	| Olay | Veri | Anlamı |
82	|---|---|---|
83	| `started` | `{campaign_id}` | Kira alındı; hemen gelir |
84	| `attempt` | `{n, kind, wait_ms}` | `n`. çağrı başlıyor (`initial`, `retry`, `repair`); `n > 1` önceki taslağın atıldığını söyler |
85	| `field_delta` | `{n, field, text}` | `field` (`sms_text`, `email_subject`, `email_body`) alanına eklenen metin; Türkçe dışındaki setin alanları setin adıyla öneklidir (`en__sms_text`, D30); `n`'i eski olan parça yok sayılır |
86	| `fallback` | `{n, served_model}` | Reddeden modelin yerine yedek model devam ediyor; taslak silinmez |
87	| `draft_discarded` | `{n, reason, errors[]}` | Ekrandaki taslak kaydedilmeyecek: geçersiz, kesik, akış hatası ya da zaman aşımı. Ham çıktı yok: alan yolu, kod ve parametreler; ayrıştırıcının serbest metinli açıklaması (`detail`) gönderilmez, `llm_calls`'ta kalır |
88	| `result` | kampanya ayrıntısı | Doğrulanmış içerik yeni sürüm olarak kaydedildi (`version` bir arttı) |
89	| `error` | hata zarfının `error` alanı | Üretim bitti, hiçbir şey kaydedilmedi (R7d) |
90	
91	Sıra: `started`, sonra her çağrı için `attempt`, `field_delta`'lar ve gerekirse `fallback` ile `draft_discarded`; en sonda tam olarak bir `result` ya da `error`. 15 sn'de bir `: ping`. Akış son olay gelmeden koparsa arayüz `NETWORK` gösterir. "Tekrar dene" önce kampanyayı yeniden okur; sürüm çakışmasında ya da kopan akışın sonucu kaydedilmiş çıkarsa yeni üretim başlatmaz, yoksa okunan sürümle yeniden üretir. Sunucu kapanırken süren akış `error` `UNAVAILABLE` ile biter; istemci yeniden deneyebilir. İstemci giderse model çağrısı iptal edilir, deneme `canceled` olarak kaydedilir, kira bırakılır (R26e, Y13).
92	
93	```sh
94	curl -sS -N -X POST "$BASE/api/campaigns/$ID/content" -H 'Content-Type: application/json' \
95	  -H "Idempotency-Key: $(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')" -H 'If-Match: "3"' --data-binary '{}'
96	```
97	
98	- **Doğrulama** (akış bitince; geçemeyen çıktı onarıma gider, R8c): şema; değişkenler yalnızca `{{first_name}}`, `{{last_name}}`, `{{city}}` (`{{ first_name }}` kabul edilir ve kanonik yazılır); sınırlar en kötü durumda: her değişken kitledeki en uzun değeriyle ya da daha uzunsa geri dönüş metniyle, SMS'e altbilgi de dahil (Y4, Y25). SMS ≤ 160, konu 1–80, gövde 1–5.000; gövde yazıldığı hâliyle de 5.000'e sığmalı. Boşluk kuralı render sonrası için de geçerlidir: yalnızca soyadından oluşan bir metin, soyadı olmayan alıcıya boş gideceği için `SMS_EMPTY`, `SUBJECT_EMPTY` ya da `BODY_EMPTY` alır. Ölçüm, saklanacak metin üzerinde yapılır (NFC, kenarları kırpılmış, konu tek satır); arayüzün sayaçları da aynı ölçümü yapar (ortak test vektörleri).
99	- **Zaman aşımları** (R26a): ilk bayt 20 sn; ilk metin parçasından sonra iki bayt arası 15 sn (düşünme sessiz geçebilir, `ping` de etkinlik sayılır); çağrı başına toplam 90 sn; adım 100 sn.
100	- **İçerik ve akış senaryoları** (mock): `wrong_discount` brief'teki indirim yerine %50 yazar (uyarılar `PERCENT_NOT_IN_BRIEF` ve `OFFER_MISSING`); `invented_link` gövdeye uydurma bir bağlantı ekler (`URL_NOT_IN_BRIEF`); `sms_too_long`, `sms_too_long_once` (onarım), `unknown_variable`; `stream_error`, `stream_error_once` (akış ortası hata, taslak atılır), `cut` (bağlantı `message_stop`'tan önce kopar), `slow_stream` (ilk bayt gecikir), `slow_thinking` (sessiz düşünme), `stall` (metin akarken susar), `ping_gap` (metin arasında yalnız `ping`). Akış senaryoları yalnızca akışlı çağrıyı etkiler; kitle adımı normal yanıt alır.
101	
102	### `PUT /api/campaigns/{id}/content`
103	
104	Elle yazılan ya da düzenlenen metinler (R11; `If-Match` gerekli). Üç alan da her zaman gönderilir. LLM çıktısıyla aynı kontrollerden geçer; geçersizse 422 `CONTENT_INVALID` ve alan hataları (`SMS_TOO_LONG` gibi). Sonuç yeni ve değişmez bir içerik sürümüdür; LLM'in ilk sürümü saklı kalır. İçerik için kitle gerekir (409 `SEGMENT_REQUIRED`).
105	
106	```json
107	{ "sms_text": "{{first_name}}, sepetin %30 indirimle seni bekliyor.",
108	  "email_subject": "{{first_name}}, sepetinde %30 indirim var",
109	  "email_body": "Merhaba {{first_name}},\n\nSepetin seni bekliyor.",
110	  "variants": { "en": { "sms_text": "{{first_name}}, 30% off your cart!",
111	                        "email_subject": "30% off your cart", "email_body": "Hi {{first_name}},\n\nYour cart is waiting." } } }
112	```
113	
114	`variants` (D30) Türkçe dışındaki setlerdir; yalnızca kampanyanın `content_languages`'ındaki diller kabul edilir (başkası 422 `VALIDATION_FAILED`, `/variants/<set>`). Her set kendi dilinin geri dönüş metinleriyle ölçülür; hata yolu seti adlandırır (`/en/email_body`). Kampanya ayrıntısında `content.variants` ve set başına `content.variant_lengths`, `content_env.variables_by_language` ise her dilin geri dönüş metinleri döner. İngilizce açık ama İngilizce set yoksa onay engeli 409 `CONTENT_SETS_INCOMPLETE` (`params.missing`). İngilizce setin uyarı kimlikleri setin adını taşır (`PERCENT_NOT_IN_BRIEF:en/sms_text:…`, alan `en/sms_text`); tarih ve son gün kontrolleri yalnızca Türkçe metinde çalışır.
115	
116	### `GET /api/campaigns/{id}/preview?user_id=`
117	
118	Gidecek metin (R10f). `worst_case` kitledeki en uzun değerlerle render edilmiş hâldir; `recipients` seçilebilecek ilk 20 alıcıdır (yalnızca ad ve soyad, adres yok); `user_id` verilirse `recipient` o kişiye gidecek metindir; `variant` alıcının aldığı settir (dili İngilizce olan alıcıya, set varsa `en`: İngilizce geri dönüş metinleri ve sistem satırlarıyla). Kampanya İngilizce de yazılıyorsa `worst_cases.en` İngilizce setin en kötü durumudur. SMS altbilgiyle, e-posta gövdesi kampanya bağlantısı ve abonelikten çıkma satırıyla birlikte gösterilir; `body_length` bu iki sistem satırını saymaz (R9e). Render tek geçişlidir; boş ya da süslü parantez içeren değer değişkenin geri dönüş metnini alır, böylece bir değer yanındaki parantezle de `{{` oluşturamaz (R10c, d, g). İçerik yoksa 409 `CONTENT_REQUIRED`; alıcı kitlede değilse 404.
119	
120	```json
121	{ "worst_case": { "sms": "Ayşe Gülşen Şükriye Çağla Öykü Işıl Ecem, sepetindeki ürünler…", "sms_length": 119,
122	                  "email_subject": "…", "email_body": "…\n\nBu e-postaları almak istemiyorsanız aboneliğinizden çıkabilirsiniz: http://127.0.0.1:8088/abonelik-iptal/…",
123	                  "subject_length": 67, "body_length": 214 },
124	  "recipient": null,
125	  "recipients": [{ "id": 1, "first_name": "Selin", "last_name": "Aksoy" }] }
126	```
127	
128	### `GET /api/campaigns/{id}/llm-calls`
129	
130	Kampanyanın kayıtlı bütün model çağrıları, eskiden yeniye (R32d): modelin ne ürettiği ve doğrulayıcıların ne dediği. Arayüzdeki "Model kayıtları" bölümü bunu gösterir.
131	
132	```json
133	{ "calls": [
134	  { "id": "…", "step": "segment", "run_id": "…", "attempt": 1, "kind": "initial", "outcome": "invalid",
135	    "provider": "mock", "prompt_version": "segment.v1", "model": "claude-opus-5-5", "served_model": "claude-opus-5-5",
136	    "fallback_used": false, "effort": "low", "stream": false, "latency_ms": 12, "first_event_ms": null,
137	    "http_status": null, "input_tokens": 41, "output_tokens": 65, "stop_reason": "end_turn",
138	    "refusal_category": null, "error_code": null,
139	    "validation_errors": [ { "path": "/conditions/0/values/0", "code": "UNKNOWN_CITY", "params": { "value": "…" } } ],
140	    "raw_output": "…", "created_at": "2026-12-01T00:00:00Z" } ] }
141	```
142	
143	- `kind`: `initial`, `retry` ya da `repair`; `outcome`: `valid`, `invalid`, `uninterpretable`, `refusal`, `max_tokens`, `retryable_error`, `timeout`, `rejected`, `canceled`.
144	- `raw_output` modelin metnidir (en fazla 64 KiB). Veridir: arayüz yalnızca metin olarak basar (R30b). Prompt ve kişisel veri kaydedilmez.
145	- Kampanya yoksa 404 `NOT_FOUND`.
146	
147	### İçerik uyarıları (R12, R9e)
148	
149	Uyarılar kaydı engellemez; onaydan önce açıkça kabul edilir (R12c, M4). Her uyarının `id`'si kararlıdır (`kod:alan:tür:değer`, örneğin `PERCENT_NOT_IN_BRIEF:sms_text:percent:50`; `OFFER_MISSING`'de alan yerine kanal, `UNSUBSCRIBE_TEXT`'te tür yok; `tür:değer` kısmı 64 kod noktasından uzunsa kısaltılıp özetiyle tamamlanır, D22), `params.field` ya da `params.channel` ve `params.value` taşır. Bir olgu brief'te aynı değerle geçiyorsa uyarı verilmez; kampanya bağlantısı (`cta_url`) brief'te verilmiş sayılır (D15).
150	
151	| Kod | Anlamı |
152	|---|---|
153	| `PERCENT_NOT_IN_BRIEF` | Brief'te olmayan yüzde. `%30`, `% 30`, `30%`, `30 %` ve `yüzde 30` aynı değerdir; Türkçe ekler (`%30'a`) ve ondalık virgül (`%7,5` = `7.5%`) tanınır. Yazıyla sayılar ("yüzde otuz") tanınmaz |
154	| `AMOUNT_NOT_IN_BRIEF` | Brief'te olmayan tutar (`100 TL`, `₺100`, `100 lira` aynı; binlik nokta tanınır) |
155	| `URL_NOT_IN_BRIEF` | Brief'te olmayan bağlantı (`https://`, `www.` ya da çıplak alan adı) |
156	| `COUPON_NOT_IN_BRIEF` | Brief'te olmayan kupon kodu (`Kupon: YAZ30`, ya da harf ve rakam karışık, küçük harfsiz bir kod) |
157	| `DATE_NOT_IN_BRIEF` | Brief'te olmayan tarih (`31 Aralık`, `31.12`, `31/12/2026` aynı) |
158	| `DEADLINE_NOT_IN_BRIEF` | Brief'te olmayan son gün ifadesi (`son 3 gün`, `Son üç gün`, `bu hafta sonuna kadar`, `sadece bugün`, `yarına kadar`…) |
159	| `OFFER_MISSING` | Brief'teki teklif (yüzde ya da tutar) açık bir kanalın metninde yok (`params.channel`) |
160	| `UNSUBSCRIBE_TEXT` | Gövdede modelin yazdığı bir abonelikten çıkma ifadesi; gerçek satırı sistem ekler |
161	
162	### `POST /api/campaigns/{id}/approve`
163	
164	Taslağı gönderime hazır olarak kilitler (R13; `If-Match` gerekli). Gövde: kabul edilen uyarı kimlikleri ve gerekçe.
165	
166	```sh
167	curl -sS -X POST "$BASE/api/campaigns/$ID/approve" -H 'Content-Type: application/json' \
168	  -H "Idempotency-Key: $(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')" -H 'If-Match: "5"' \
169	  --data-binary '{"acks": ["PERCENT_NOT_IN_BRIEF:sms_text:percent:50"], "note": "Yüzde elle düzeltilecek, şimdilik kabul"}'
170	```
171	
172	- `readiness`'teki her uyarı `acks`'te olmalı; eksikse 422 `WARNINGS_NOT_ACCEPTED` (`params.missing`). Uyarı varken `note` boşsa 422 `APPROVAL_NOTE_REQUIRED`. Uyarı yoksa ikisi de boş gönderilebilir (`{}`).
173	- `note` NFC'den sonra en fazla 500 kod noktasıdır; aşarsa 422 `VALIDATION_FAILED` (`errors[]`: `/note`, `OUT_OF_RANGE`). `acks` en fazla 500 kimlik alır, her biri en fazla 200 karakter.
174	- Engeller: 409 `GENERATION_IN_PROGRESS`, `SEGMENT_REQUIRED`, `CONTENT_REQUIRED`, `AUDIENCE_EMPTY`; 422 `CONTENT_INVALID` (alan hatalarıyla). Taslak olmayan kampanya 409 `INVALID_TRANSITION`, eski sürüm 409 `VERSION_CONFLICT`.
175	- Onay; kitle ve içerik sürümlerini, kanalları, o anki SMS altbilgisini, onaylananın özetini (`approved_digest`), kabul edilen uyarıları ve gerekçeyi kaydeder. Sürüm artmaz (`ETag` aynı kalır). Sonraki her düzenleme onayı kaldırır ve kampanyayı taslağa döndürür (R13b).
176	- Yanıt `200` ve kampanya ayrıntısı (`status: "approved"`, `approval` dolu). Aynı anahtar ve gövdeyle tekrar aynı yanıtı verir.
177	
178	### `POST /api/campaigns/{id}/send`
179	
180	Onaylı kampanyanın gönderimini başlatır (R14a; `If-Match` gerekli, gövde `{}`). Kampanya `sending` olur ve onaylanan her kanalın ulaşılabilir kitlesi o anki veriyle dondurulur (Y5); aynı adrese tek mesaj gider (Y8). Mesaj satırlarını worker hemen ardından bu listeden oluşturur. Arada izni kalkan kişi gönderilmeden önce `skipped` (`no_consent`) olur (R6c). Gönderim geri alınamaz.
181	
182	```json
183	{ "id": "…", "status": "sending", "version": 5, "send_started_at": "…", "queued": { "sms": 192, "email": 215 } }
184	```
185	
186	- Yanıt `202`; `queued` kanal başına dondurulan kişi, yani oluşacak mesaj sayısıdır. Yanıt küçüktür ve kitleyle büyümez: bütün seed'e (5.000 kişi, 7.035 mesaj) gönder api-smoke'ta 13–21 ms ölçüldü (yerel ve CI). R14a'nın 500 ms sınırını hem `make test` hem api-smoke ölçer (D24). Arayüz ardından kampanyayı okur. Aynı anahtar ve gövdeyle tekrar aynı yanıtı verir; başka bir anahtarla ikinci gönder 409 `INVALID_TRANSITION` alır.
187	- Onaydan sonra herkesin izni kalktıysa hiçbir mesaj kuyruğa alınmaz: 409 `AUDIENCE_EMPTY`, kampanya onaylı kalır (R4e).
188	- Onaysız kampanya 409 `INVALID_TRANSITION`; eski sürüm 409 `VERSION_CONFLICT`; üretim sürerken 409 `GENERATION_IN_PROGRESS`.
189	- Mesajları worker gönderir: kanal başına saniyede en fazla `send_rate_per_second` istek, tekrar denemeler dahil (D2, D4). İzni gönderim sırasında kalkan alıcı atlanır (R6c).
190	
191	### `POST /api/campaigns/{id}/schedule` ve `DELETE /api/campaigns/{id}/schedule`
192	
193	Zamanlanmış gönderim (D28). `POST`, onaylı kampanyayı hemen göndermek yerine ileri bir ana planlar (`If-Match` gerekli; gövde `{"send_at": "2026-12-02T14:00:00+03:00"}`, RFC 3339 ve saat farkıyla). Kampanya `scheduled` olur, onay korunur; yanıt kampanyanın tamamıdır (`200`).
194	
195	```json
196	"schedule": { "send_at": "2026-12-02T11:00:00Z", "estimate": { "sms": 192, "email": 215 }, "failure": null }
197	```
198	
199	- `estimate`, planlandığı andaki ulaşılabilir kitledir (kanal başına). Kitle gönderim başladığı anda yeniden belirlenir ve o anki hâliyle dondurulur: aradaki satın alma ya da izin değişikliği dikkate alınır (Y5).
200	- `send_at` veritabanı saatine göre en az 1 dakika ileride olmalı (yoksa 422 `SEND_AT_IN_PAST`) ve en fazla 30 gün ileride (yoksa 422 `SEND_AT_TOO_FAR`). Biçim hatası 422 `VALIDATION_FAILED` (`/send_at`).
201	- Onaysız kampanya 409 `INVALID_TRANSITION`, eski sürüm 409 `VERSION_CONFLICT`.
202	- Planlanmış kampanya düzenlenemez ve hemen gönderilemez: düzenleme, üretim, onay ve gönder 409 `CAMPAIGN_SCHEDULED` alır.
203	- `DELETE` planı iptal eder: `If-Match` ve gövdede görülen planın anı gerekir (`{"send_at": "2026-12-02T11:00:00Z"}`, `schedule.send_at`'in aynısı). Planlama sürümü artırmadığından an, başka bir sekmede sonradan yapılmış planı ayırır: an tutmazsa 409 `VERSION_CONFLICT` ve plan yerinde kalır. Başarılı iptalde kampanya yeniden `approved` olur ve `schedule` `null` döner. Gönderim başladıysa 409 `INVALID_TRANSITION`.
204	- `send_at` saniyeye kırpılarak saklanır. Üretim sürerken planlama 409 `GENERATION_IN_PROGRESS` alır. Planlanmış kampanyaya yeni an istemek, an geçmişte olsa da 409 `CAMPAIGN_SCHEDULED` döner (durum, andan önce denetlenir).
205	- Plan veritabanında durur. Zamanı gelince worker (her saniye bakar) kampanyayı `sending` yapar ve kitleyi dondurur; iki worker olsa da yalnızca biri başlatır. İptal ile başlangıç aynı ana denk gelirse yalnızca biri gerçekleşir. Sistem kapalıyken geçen zaman, worker açılınca başlar; gecikme `send_started_at − schedule.send_at`'tir.
206	- Zamanı geldiğinde ulaşılabilir kimse kalmadıysa gönderim başlamaz: kampanya `approved`'a döner, `schedule.failure` `audience_empty` olur. Bu iz, sonraki bir düzenleme ya da hemen gönderimde silinir. Başlatılamayan bir plan (ör. veritabanı hatası) diğerlerini bekletmez; worker hatayı kampanya kimliğiyle loglar ve bir sonraki saniye yeniden dener.
207	- `GET /api/campaigns` listesinde planlanmış kampanyanın `send_at` alanı dolu gelir.
208	
209	### `GET /api/campaigns/{id}/stats`
210	
211	Gönderim durumunun anlık görüntüsü (R21a). Bütün sayılar tek sorgudan gelir, toplamlar tutarlıdır (R20c). Taslakta sayılar sıfırdır.
212	
213	```json
214	{ "seq": 0, "campaign_id": "…", "status": "sending", "version": 5, "expanding": false,
215	  "totals": { "total": 407, "pending": 120, "in_flight": 64, "retry": 6, "sent": 210, "failed": 1, "skipped": 6 },
216	  "channels": {
217	    "sms": { "total": 192, "pending": 60, "in_flight": 32, "retry": 3, "sent": 94, "failed": 0, "skipped": 3,
218	             "sent_per_s": 81.4, "requests_per_s": 89.8, "attempts": 104, "throttled": 3 },
219	    "email": { "…": "…" } },
220	  "failure_reasons": { "rejected": 1 }, "skip_reasons": { "no_consent": 6 },
221	  "progress": 0.533, "as_of": "…" }
222	```
223	
224	- `channels.<kanal>`: durum sayaçları, `sent_per_s` (son 5 sn'de kabul edilen / 5), `requests_per_s` (sağlayıcıya giden istekler, tekrarlar dahil; son 5 sn'lik pencere, kayıt yanıtla yazıldığı için 1 sn geriden), `attempts` (toplam istek) ve `throttled` (429 yanıtı alan istek). Hız sınırının saydığı `requests_per_s`'tir (D24).
225	- `variants` (D30): kampanya birden fazla metin setiyle gidiyorsa set başına sayaçlar (`tr`, `tr_b`, `en`, `en_b`; her biri `totals` gibi). Tek setli kampanyada alan yoktur.
226	- `failure_reasons`: `rejected` (400/422), `exhausted` (denemeler ya da süre bitti), `outcome_unknown` (belirsiz ve sağlayıcıdan sonuç alınamadı), `render_limit` (kişiselleştirme sınırı aştı), `payload_mismatch`. `skip_reasons`: `no_consent`, `invalid_contact`.
227	- `expanding`: kampanya `sending` ama worker mesajları henüz oluşturmadı. O kısa anda sayılar sıfırdır, arayüz "Mesajlar kuyruğa alınıyor…" der.
228	- `stale` (yalnızca `/events`, D31): sunucu veritabanını okuyamıyor; sayılar son okunanlardır. Bir kez gönderilir, ilk başarılı okumada alan kalkar. Normalde alan yoktur.
229	- `progress` = (gönderildi + başarısız + atlandı) / toplam. Bütün mesajlar bitince durum `completed`, başarısız varsa `completed_with_failures` olur.
230	
231	### `GET /api/campaigns/{id}/events`
232	
233	SSE akışı (R21b, D7). Bağlanınca güncel anlık görüntü hemen gelir, sonra yalnızca değiştiğinde; olay gövdesi `/stats` ile aynıdır. Sunucu 500 ms'de bir okur; 15 sn'de bir `: ping` gönderir; `retry: 1000` ile tarayıcıya yeniden bağlanma süresini bildirir. Kampanya yoksa akış başlamadan JSON 404 döner.
234	
235	```text
236	retry: 1000
237	
238	id: 1
239	event: snapshot
240	data: {"seq":1,"campaign_id":"…","status":"draft",…}
241	
242	: ping
243	```
244	
245	## Metrics (iç ağ, R22, D25)
246	
247	`GET /metrics` api ve worker'da, Prometheus metin formatında. Uçlar nginx'te yoktur; çalışan yığında `make metrics` ikisinin `scc_` satırlarını basar. Olay sayaçları yazım commit olduktan sonra artar ve süreç yeniden başlayınca sıfırlanır; `scc_messages`, `scc_queue_*` scrape anında veritabanından okunur.
248	
249	| Seri | Servis | Etiketler | Anlamı |
250	|---|---|---|---|
251	| `scc_send_attempts_total` | worker | `channel`, `outcome` | Kaydedilen sağlayıcı denemeleri (`accepted`, `replayed`, `retryable`, `ambiguous`, `rejected`, `payload_mismatch`) |
252	| `scc_provider_responses_total` | worker | `channel`, `code` | Denemelerin HTTP durumu; yanıt gelmediyse `none` |
253	| `scc_send_retries_total` | worker | `channel` | Yeni bir deneme planlayan denemeler |
254	| `scc_messages_finished_total` | worker | `channel`, `status`, `reason` | Son duruma ulaşan mesajlar (`sent`, `failed`, `skipped`) ve nedenleri |
255	| `scc_send_slot_misses_total` | worker | `channel` | Yeni slot alan gönderimler: slotunu 5 ms'den fazla kaçıranlar (ayırtma yanıtı geç gelip slotu geçmiş olanlar dahil) ve worker'ın kendi temposuna (yerel GCRA, 5 ms pay) göre erken kalanlar (D2) |
256	| `scc_lease_reclaims_total` | worker | `channel` | Kirası dolduktan sonra yeniden kiralanan mesajlar (S12–S14) |
257	| `scc_send_attempt_duration_seconds` | worker | `channel` | Deneme süresi (histogram) |
258	| `scc_messages` | worker | `channel`, `status` | Bütün kampanyalarda kanal × durum mesaj sayısı |
259	| `scc_queue_depth` | worker | `channel` | Bekleyen, tekrar denenecek ve uçuştaki mesajlar |
260	| `scc_queue_oldest_seconds` | worker | `channel` | Vadesi gelmiş en eski bekleyen mesajın yaşı |
261	| `scc_queue_scrape_ok` | worker | — | Kuyruk gauge'ları okunabildiyse 1 |
262	| `scc_llm_calls_total` | api | `step`, `kind`, `outcome` | `llm_calls`'a yazılan model çağrıları |
263	| `scc_llm_call_duration_seconds` | api | `step` | Çağrı süresi (histogram) |
264	| `scc_llm_first_event_seconds` | api | `step` | Akışlı çağrıda ilk olaya kadar süre (histogram) |
265	| `scc_llm_tokens_total` | api | `step`, `direction` | Girdi ve çıktı token'ları |
266	| `scc_llm_validation_failures_total` | api | `step` | Doğrulamayı geçemeyen yanıtlar |
267	| `scc_llm_fallbacks_total` | api | `step` | Retten sonra yedek modelin yanıtladığı çağrılar |
268	| `scc_llm_runs_total` | api | `step`, `result` | Biten üretimler: `ok` ya da hata kodu |
269	| `scc_http_requests_total` | api | `route`, `code` | API istekleri |
270	| `scc_http_request_duration_seconds` | api | `route` | İstek süresi (histogram; akışlar dahil) |
271	
272	## Hata kodları
273	
274	| Kod | HTTP | Anlamı |
275	|---|---|---|
276	| `HOST_NOT_ALLOWED` | 403 | İstek izin listesinde olmayan bir adla geldi (DNS rebinding) |
277	| `ORIGIN_NOT_ALLOWED` | 403 | Veri değiştiren istek başka bir origin'den geldi |
278	| `UNSUPPORTED_MEDIA_TYPE` | 415 | Gövde JSON değil |
279	| `IDEMPOTENCY_KEY_REQUIRED` | 400 | `Idempotency-Key` yok |
280	| `IDEMPOTENCY_KEY_INVALID` | 400 | `Idempotency-Key` biçimi yanlış |
281	| `IDEMPOTENCY_KEY_REUSED` | 422 | Aynı anahtar farklı bir istekle kullanıldı |
282	| `INVALID_JSON` | 400 | Gövde tek ve geçerli bir JSON değeri değil |
283	| `BODY_TOO_LARGE` | 413 | Gövde 64 KiB'tan büyük |
284	| `IF_MATCH_REQUIRED` | 428 | Düzenleme `If-Match` taşımıyor |
285	| `IF_MATCH_INVALID` | 400 | `If-Match` biçimi yanlış |
286	| `VALIDATION_FAILED` | 422 | Gövde şemaya uymuyor |
287	| `NOT_FOUND` | 404 | Yol ya da kampanya yok |
288	| `METHOD_NOT_ALLOWED` | 405 | Yol var, yöntem yok (`Allow` başlığıyla) |
289	| `INTERNAL` | 500 | Beklenmeyen hata; ayrıntı yalnızca logda |
290	| `UNAVAILABLE` | 503 | Veritabanına ulaşılamıyor, istemci isteği bıraktı ya da sunucu kapanırken süren bir akış veya kitle üretimi kesildi |
291	| `BRIEF_EMPTY` | 422 | Brief boş ya da yalnız boşluk |
292	| `BRIEF_TOO_SHORT` | 422 | Brief 10 karakterden kısa |
293	| `BRIEF_TOO_LONG` | 422 | Brief 2.000 karakterden uzun |
294	| `CHANNELS_INVALID` | 422 | Kanal seti boş ya da tanınmayan kanal |
295	| `CTA_URL_INVALID` | 422 | Bağlantı `https` adresi değil |
296	| `SEGMENT_INVALID` | 422 | Kural doğrulamadan geçmedi (`errors[]`) |
297	| `VERSION_CONFLICT` | 409 | Kampanya istemcinin gördüğü sürümden sonra değişti |
298	| `INVALID_TRANSITION` | 409 | Eylem kampanyanın durumunda yapılamaz |
299	| `SEGMENT_UNINTERPRETABLE` | 422 | Brief bir kitle kuralına çevrilemedi; `params.reason` modelin kısa açıklaması |
300	| `GENERATION_IN_PROGRESS` | 409 | Kampanya için bir LLM üretimi zaten sürüyor |
301	| `LLM_OUTPUT_INVALID` | 422 | Model onarımlardan sonra da geçerli çıktı üretmedi; `params.attempts`, `errors[]` son denemenin hataları |
302	| `LLM_REFUSED` | 422 | Model isteği reddetti; `params.category` |
303	| `LLM_UNAVAILABLE` | 503 | LLM API'si geçici hatalarla yanıt vermedi (408, 409, 429, 5xx, bağlantı) |
304	| `LLM_TIMEOUT` | 504 | Çağrının ya da adımın süresi doldu |
305	| `LLM_REQUEST_REJECTED` | 502 | LLM API'si isteği reddetti (400, 402, 403, 404 ve diğer kalıcı durumlar); yeniden denenmez |
306	| `LLM_AUTH_FAILED` | 502 | LLM API anahtarı geçersiz (401); yeniden denenmez |
307	| `RATE_LIMITED` | 429 | Bu istemci kitle ve içerik üretimini sınırdan sık başlattı: ortalama dakikada `LLM_RATE_PER_MINUTE` (10), art arda en fazla aynı sayı. `Retry-After` başlığı ve `params.retry_after` (sn) beklemeyi söyler; modele ulaşmayan istek hak harcamaz (R36g, D19) |
308	| `CONTENT_INVALID` | 422 | İçerik doğrulamadan geçmedi (`errors[]`) |
309	| `SEGMENT_REQUIRED` | 409 | Önce kitle gerekir: içerik üretimi, elle içerik, önizleme ve onay için |
310	| `CONTENT_REQUIRED` | 409 | Önce içerik gerekir: önizleme ve onay için |
311	| `CONTENT_SETS_INCOMPLETE` | 409 | Kampanyanın yazıldığı bir dilin metin seti yok (`params.missing`; D30) |
312	| `AUDIENCE_EMPTY` | 409 | Ulaşılabilir kitle yok: onay ve gönder reddedilir; gönderde hiçbir mesaj kuyruğa alınmaz, kampanya onaylı kalır (R4e) |
313	| `WARNINGS_NOT_ACCEPTED` | 422 | Onayda kabul edilmemiş uyarılar var; `params.missing` eksik uyarı kimlikleri (R12c, R13g) |
314	| `APPROVAL_NOTE_REQUIRED` | 422 | Uyarı varken onay gerekçesi (`note`) boş (R13g) |
315	| `CAMPAIGN_SCHEDULED` | 409 | Kampanya planlanmış: önce plan iptal edilmeli (düzenleme, üretim, onay ve gönder için; D28) |
316	| `SEND_AT_IN_PAST` | 422 | Planlanan an geçmişte ya da 1 dakikadan yakın; `params.min_seconds` (D28) |
317	| `SEND_AT_TOO_FAR` | 422 | Planlanan an 30 günden ileride; `params.max_days` (D28) |
318	
319	### Alan kodları (`errors[].code`)
320	
321	| Kod | Anlamı |
322	|---|---|
323	| `TOO_LARGE` | Belge çok büyük |
324	| `INVALID_UTF8` | Geçersiz UTF-8 |
325	| `INVALID_JSON` | Okunamayan JSON |
326	| `DUPLICATE_KEY` | Aynı anahtar iki kez |
327	| `TOO_DEEP` | Çok iç içe |
328	| `MISSING_FIELD` | Zorunlu alan eksik |
329	| `UNKNOWN_FIELD` | Tanınmayan alan |
330	| `WRONG_TYPE` | Tip yanlış |
331	| `NOT_ALLOWED` | İzin verilmeyen değer |
332	| `OUT_OF_RANGE` | Aralık dışı değer |
333	| `NO_MATCHING_SHAPE` | Koşul tanınan hiçbir biçime uymuyor |
334	| `SCHEMA_VIOLATION` | Şema ihlali |
335	| `SEGMENT_EMPTY` | Koşulsuz kural |
336	| `DUPLICATE_CONDITION` | Aynı alana ikinci koşul |
337	| `CONDITION_ALWAYS_TRUE` | Herkes için doğru koşul |
338	| `CONDITIONS_NOT_ALLOWED` | Yorumlanamayan sonuçta koşul var |
339	| `REASON_MISSING` | Yorumlanamayan sonuçta açıklama yok |
340	| `UNKNOWN_CITY` | Şehir listede yok |
341	| `OUTPUT_TRUNCATED` | Model çıktısı `max_tokens` sınırında kesildi; kısmi çıktı kullanılmaz |
342	| `NUL_CHARACTER` | Metinde U+0000 var; veritabanı saklayamaz, sınırda reddedilir |
343	| `SMS_EMPTY` | SMS metni boş ya da yalnızca soyadından oluşuyor (soyadı olmayan alıcıya boş gider) |
344	| `SMS_TOO_LONG` | SMS en kötü durumda (en uzun değerler ve altbilgiyle) 160 karakteri aşıyor; `params.length`, `params.limit` |
345	| `SUBJECT_EMPTY` | E-posta konusu boş ya da yalnızca soyadından oluşuyor |
346	| `SUBJECT_TOO_LONG` | Konu en kötü durumda 80 karakteri aşıyor |
347	| `BODY_EMPTY` | E-posta gövdesi boş ya da yalnızca soyadından oluşuyor |
348	| `BODY_TOO_LONG` | Gövde en kötü durumda ya da yazıldığı hâliyle 5.000 karakteri aşıyor (sistemin eklediği satırlar hariç) |
349	| `UNKNOWN_VARIABLE` | Beyaz listede olmayan değişken (`params.name`); geçerliler `first_name`, `last_name`, `city` |
350	| `BROKEN_VARIABLE` | Bozuk değişken yazımı (`{{first_name}` gibi) |
351	
````

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -n \"withReplay\\|Replay\" api/schedule.go | head; grep -n \"withReplay\" api/*.go | grep -v _test | head -20; sed -n 335,370p campaign/service.go",
 "description": "Check replay and list params"
}
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -n 'json:\"' campaign/repo.go campaign/service.go | grep -iv _test | head -80",
 "description": "Find detail JSON tags"
}
```

#### Araç sonucu

```
campaign/service.go:57:	Generation Generation      `json:"generation"`
campaign/service.go:58:	Segment    *SegmentVersion `json:"segment"`
campaign/service.go:59:	Content    *ContentVersion `json:"content"`
campaign/service.go:60:	ContentEnv *ContentEnv     `json:"content_env"`
campaign/service.go:61:	Readiness  *Readiness      `json:"readiness"`
campaign/service.go:62:	Approval   *Approval       `json:"approval"`
campaign/service.go:67:	InProgress bool `json:"in_progress"`
campaign/service.go:72:	Brief    string   `json:"brief"`
campaign/service.go:73:	Channels []string `json:"channels"`
campaign/service.go:74:	CTAURL   *string  `json:"cta_url"`
campaign/service.go:76:	ContentLanguages []string `json:"content_languages"`
campaign/service.go:184:	Brief            *string   `json:"brief"`
campaign/service.go:185:	Channels         *[]string `json:"channels"`
campaign/service.go:186:	CTAURL           *string   `json:"cta_url"`
campaign/service.go:187:	ContentLanguages *[]string `json:"content_languages"`
campaign/service.go:286:		Conditions  json.RawMessage `json:"conditions"`
campaign/service.go:287:		Unmapped    json.RawMessage `json:"unmapped"`
campaign/service.go:288:		ChannelHint json.RawMessage `json:"channel_hint"`
campaign/service.go:380:	CreatedAt time.Time `json:"t"`
campaign/service.go:381:	ID        string    `json:"id"`
campaign/repo.go:22:	ID               string         `json:"id"`
campaign/repo.go:23:	Brief            string         `json:"brief"`
campaign/repo.go:24:	Channels         []string       `json:"channels"`
campaign/repo.go:25:	CTAURL           *string        `json:"cta_url"`
campaign/repo.go:26:	Status           Status         `json:"status"`
campaign/repo.go:27:	Version          int            `json:"version"`
campaign/repo.go:28:	SegmentVersionID *string        `json:"-"`
campaign/repo.go:29:	ContentVersionID *string        `json:"-"`
campaign/repo.go:30:	ApprovedVersion  *int           `json:"-"`
campaign/repo.go:31:	ApprovedAt       *time.Time     `json:"-"`
campaign/repo.go:32:	ApprovedChannels []string       `json:"-"`
campaign/repo.go:33:	ApprovedFooter   *string        `json:"-"`
campaign/repo.go:34:	ApprovedBy       *string        `json:"-"`
campaign/repo.go:35:	ApprovalNote     *string        `json:"-"`
campaign/repo.go:36:	AcceptedWarnings []ReadyWarning `json:"-"`
campaign/repo.go:37:	GenLeaseUntil    *time.Time     `json:"-"`
campaign/repo.go:38:	GenInProgress    bool           `json:"-"`
campaign/repo.go:39:	SendStartedAt    *time.Time     `json:"send_started_at"`
campaign/repo.go:40:	CompletedAt      *time.Time     `json:"completed_at"`
campaign/repo.go:41:	CreatedAt        time.Time      `json:"created_at"`
campaign/repo.go:42:	UpdatedAt        time.Time      `json:"updated_at"`
campaign/repo.go:46:	Schedule *SendPlan `json:"schedule"`
campaign/repo.go:50:	ContentLanguages []string `json:"content_languages"`
campaign/repo.go:58:	SendAt time.Time `json:"send_at"`
campaign/repo.go:61:	Estimate map[string]int `json:"estimate"`
campaign/repo.go:63:	Failure *string `json:"failure"`
campaign/repo.go:274:	ID        string            `json:"id"`
campaign/repo.go:275:	Seq       int               `json:"seq"`
campaign/repo.go:276:	Source    string            `json:"source"`
campaign/repo.go:277:	LLMCallID *string           `json:"-"`
campaign/repo.go:278:	Rule      segment.Rule      `json:"rule"`
campaign/repo.go:279:	Counts    segment.Counts    `json:"counts"`
campaign/repo.go:280:	Warnings  []segment.Warning `json:"warnings"`
campaign/repo.go:281:	LLM       *LLMInfo          `json:"llm,omitempty"`
campaign/repo.go:282:	CreatedAt time.Time         `json:"created_at"`
campaign/repo.go:425:	ID        string    `json:"id"`
campaign/repo.go:426:	Brief     string    `json:"brief_excerpt"`
campaign/repo.go:427:	Status    Status    `json:"status"`
campaign/repo.go:428:	Channels  []string  `json:"channels"`
campaign/repo.go:429:	Version   int       `json:"version"`
campaign/repo.go:430:	CreatedAt time.Time `json:"created_at"`
campaign/repo.go:431:	UpdatedAt time.Time `json:"updated_at"`
campaign/repo.go:433:	SendAt *time.Time `json:"send_at"`
```

#### Araç sonucu

```
40:	a.withReplay(w, r, "POST /api/campaigns/"+id+"/schedule", body, func(tx pgx.Tx) (idem.Stored, error) {
85:	a.withReplay(w, r, "DELETE /api/campaigns/"+id+"/schedule", body, func(tx pgx.Tx) (idem.Stored, error) {
api/campaigns.go:94:// withReplay runs a side effect and its idempotency record in one
api/campaigns.go:98:func (a *API) withReplay(w http.ResponseWriter, r *http.Request, scope string, body []byte, run func(tx pgx.Tx) (idem.Stored, error)) {
api/campaigns.go:176:	a.withReplay(w, r, "POST /api/campaigns/"+id+"/approve", body, func(tx pgx.Tx) (idem.Stored, error) {
api/campaigns.go:203:	a.withReplay(w, r, "POST /api/campaigns/"+id+"/send", body, func(tx pgx.Tx) (idem.Stored, error) {
api/schedule.go:40:	a.withReplay(w, r, "POST /api/campaigns/"+id+"/schedule", body, func(tx pgx.Tx) (idem.Stored, error) {
api/schedule.go:85:	a.withReplay(w, r, "DELETE /api/campaigns/"+id+"/schedule", body, func(tx pgx.Tx) (idem.Stored, error) {
		if k != "detail" {
			out[k] = v
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// List returns campaigns newest first. The cursor is opaque to clients.
func (s *Service) List(ctx context.Context, limit int, rawCursor, status string) ([]Summary, string, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	// D29: an optional status filter, one of the state machine's statuses.
	if status != "" && !slices.Contains(Statuses, Status(status)) {
		return nil, "", apperr.New(apperr.ValidationFailed, "unknown status").WithFields([]apperr.Field{
			{Path: "/status", Code: jsonx.CodeSchemaViolation, Params: map[string]any{"enum": Statuses}}})
	}
	var after *cursor
	if rawCursor != "" {
		c, err := decodeCursor(rawCursor)
		if err != nil {
			return nil, "", apperr.New(apperr.ValidationFailed, "invalid cursor")
		}
		after = &c
	}
	items, err := list(ctx, s.db, limit+1, after, status)
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(items) > limit {
		items = items[:limit]
		last := items[len(items)-1]
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && sed -n 18,66p campaign/repo.go; sed -n 50,80p campaign/service.go; grep -rn 'ab_test' campaign/*.go | grep -v _test | head",
 "description": "Read Campaign and Detail structs"
}
```

#### Araç sonucu

```
)

// Campaign is one campaigns row.
type Campaign struct {
	ID               string         `json:"id"`
	Brief            string         `json:"brief"`
	Channels         []string       `json:"channels"`
	CTAURL           *string        `json:"cta_url"`
	Status           Status         `json:"status"`
	Version          int            `json:"version"`
	SegmentVersionID *string        `json:"-"`
	ContentVersionID *string        `json:"-"`
	ApprovedVersion  *int           `json:"-"`
	ApprovedAt       *time.Time     `json:"-"`
	ApprovedChannels []string       `json:"-"`
	ApprovedFooter   *string        `json:"-"`
	ApprovedBy       *string        `json:"-"`
	ApprovalNote     *string        `json:"-"`
	AcceptedWarnings []ReadyWarning `json:"-"`
	GenLeaseUntil    *time.Time     `json:"-"`
	GenInProgress    bool           `json:"-"`
	SendStartedAt    *time.Time     `json:"send_started_at"`
	CompletedAt      *time.Time     `json:"completed_at"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	// Schedule is the plan of a scheduled send (D28): set while scheduled,
	// kept after the start (the delay is SendStartedAt - SendAt) and when a
	// plan could not start (Failure); nil when never planned or cancelled.
	Schedule *SendPlan `json:"schedule"`
	// ContentLanguages are the languages the campaign writes for (D30,
	// R54): Turkish always, English on request; a recipient gets the set
	// of their language.
	ContentLanguages []string `json:"content_languages"`
	// ABTest asks for a second text set per language (D30, R53); each
	// language's recipients are split in two.
	ABTest bool `json:"ab_test"`
}

// SendPlan is a planned send (D28).
type SendPlan struct {
	SendAt time.Time `json:"send_at"`
	// Estimate is the reachable audience per approved channel when the
	// plan was made; the send freezes the audience of its start.
	Estimate map[string]int `json:"estimate"`
	// Failure is why a due plan did not start: audience_empty.
	Failure *string `json:"failure"`
}

// Query is satisfied by pgxpool.Pool and pgx.Tx.
func NewService(db *pgxpool.Pool, catalog *segment.Catalog, runner *llm.Runner, messages MessageConfig) *Service {
	return &Service{db: db, catalog: catalog, runner: runner, messages: messages}
}

// Detail is the campaign as the UI shows it.
type Detail struct {
	Campaign
	Generation Generation      `json:"generation"`
	Segment    *SegmentVersion `json:"segment"`
	Content    *ContentVersion `json:"content"`
	ContentEnv *ContentEnv     `json:"content_env"`
	Readiness  *Readiness      `json:"readiness"`
	Approval   *Approval       `json:"approval"`
}

// Generation tells whether an LLM generation holds the campaign's lease.
type Generation struct {
	InProgress bool `json:"in_progress"`
}

// CreateInput is the body of POST /api/campaigns.
type CreateInput struct {
	Brief    string   `json:"brief"`
	Channels []string `json:"channels"`
	CTAURL   *string  `json:"cta_url"`
	// ContentLanguages: Turkish always; "en" adds an English set (D30).
	ContentLanguages []string `json:"content_languages"`
	// ABTest: a second text set per language (D30, R53).
	ABTest bool `json:"ab_test"`
}
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -n \"ContentEnv =\\|\\.Readiness =\\|\\.Approval =\\|ContentEnv:\\|Readiness:\\|Approval:\" campaign/*.go | grep -v _test",
 "description": "Find when detail fields set"
}
```

#### Araç sonucu

```
campaign/service.go:135:		d.ContentEnv = newContentEnv(env)
campaign/service.go:164:		d.Readiness = r
campaign/service.go:167:		d.Approval = &Approval{
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && sed -n 100,180p campaign/service.go",
 "description": "Read Detail builder"
}
```

#### Araç sonucu

```
	if err != nil {
		return Detail{}, err
	}
	c, err := insert(ctx, tx, ids.New(), brief, channels, cta, languages, in.ABTest)
	if err != nil {
		return Detail{}, err
	}
	return Detail{Campaign: c}, nil
}

// Get returns the campaign detail.
func (s *Service) Get(ctx context.Context, id string) (Detail, error) {
	if !ids.Valid(id) {
		return Detail{}, notFound()
	}
	return s.detail(ctx, s.db, id)
}

func (s *Service) detail(ctx context.Context, q Query, id string) (Detail, error) {
	c, err := get(ctx, q, id)
	if err != nil {
		return Detail{}, err
	}
	d := Detail{Campaign: c}
	d.Generation.InProgress = c.GenInProgress
	var env content.Env
	if c.SegmentVersionID != nil {
		v, err := getSegmentVersion(ctx, q, *c.SegmentVersionID)
		if err != nil {
			return Detail{}, err
		}
		d.Segment = &v
		if env, err = s.contentEnv(ctx, q, v.Rule); err != nil {
			return Detail{}, err
		}
		d.ContentEnv = newContentEnv(env)
	}
	if c.ContentVersionID != nil {
		cv, err := getContentVersion(ctx, q, *c.ContentVersionID)
		if err != nil {
			return Detail{}, err
		}
		// Warnings follow the current brief and link (R12, R13g), for every
		// set the campaign writes for (D30).
		used, _ := usedSet(c, &cv)
		cv.Warnings = content.WarningsSet(c.Brief, c.CTAURL, c.Channels, used)
		cv.Lengths.SMS, cv.Lengths.Subject, cv.Lengths.Body = content.Lengths(cv.Content, env)
		for k, t := range cv.Variants {
			e := env
			e.Lang = content.LangOf(k)
			var l ContentLengths
			l.SMS, l.Subject, l.Body = content.Lengths(t, e)
			if cv.VariantLengths == nil {
				cv.VariantLengths = map[string]ContentLengths{}
			}
			cv.VariantLengths[k] = l
		}
		d.Content = &cv
	}
	if c.Status == Draft {
		r, err := s.readiness(ctx, q, c, d.Segment, d.Content, env)
		if err != nil {
			return Detail{}, err
		}
		d.Readiness = r
	}
	if c.ApprovedAt != nil {
		d.Approval = &Approval{
			ApprovedAt: *c.ApprovedAt, Channels: c.ApprovedChannels, Note: c.ApprovalNote,
			AcceptedWarnings: c.AcceptedWarnings,
		}
		if c.ApprovedBy != nil {
			d.Approval.ApprovedBy = *c.ApprovedBy
		}
		if c.ApprovedFooter != nil {
			d.Approval.SMSFooter = *c.ApprovedFooter
		}
	}
	return d, nil
}
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -n \"__\\|SetKeys\\|func \" content/sets.go | head -40; sed -n 255,285p campaign/content.go",
 "description": "Check set keys and prefixes"
}
```

#### Araç sonucu

```
37:func LangOf(key string) string { return strings.TrimSuffix(key, "_b") }
39:// SetKeys are the sets a campaign needs: one per language, two with an A/B
41:func SetKeys(languages []string, ab bool) []string {
57:func (s Set) Keys() []string {
68:// the bare names, the others are prefixed ("en__sms_text"), so the stream
70:func FieldName(key, field string) string {
74:	return key + "__" + field
79:func IssuePath(key, field string) string {
90:func SetSchema(keys []string) map[string]any {
111:func setDescription(key string) string {
124:func SetAPISchema(keys []string) map[string]any { return jsonx.StripForAPI(SetSchema(keys)) }
129:func ValidateSet(raw []byte, keys []string, env Env) (Set, []jsonx.Issue) {
159:func CheckSet(set Set, env Env) (Set, []jsonx.Issue) {
178:func DigestSet(s Set) string {
195:func WarningsSet(brief string, cta *string, channels []string, s Set) []Warning {
208:func prefixWarning(key string, w Warning) Warning {
229:func SortedKeys[V any](m map[string]V) []string {
	if c.SegmentVersionID == nil {
		return Detail{}, apperr.New(apperr.SegmentRequired, "content needs an audience first")
	}
	sv, err := getSegmentVersion(ctx, s.db, *c.SegmentVersionID)
	if err != nil {
		return Detail{}, err
	}
	env, err := s.contentEnv(ctx, s.db, sv.Rule)
	if err != nil {
		return Detail{}, err
	}
	// Only the sets the campaign writes for are taken (D30).
	allowed := content.SetKeys(c.ContentLanguages, c.ABTest)
	set := content.Set{content.SetTR: in.Content}
	for k, v := range in.Variants {
		if !slices.Contains(allowed, k) || k == content.SetTR {
			return Detail{}, apperr.New(apperr.ValidationFailed, "the campaign does not use this text set").WithFields([]apperr.Field{
				{Path: "/variants/" + textx.Truncate(k, 10), Code: jsonx.CodeSchemaViolation, Params: map[string]any{"enum": allowed}}})
		}
		set[k] = v
	}
	canonSet, issues := content.CheckSet(set, env)
	if len(issues) > 0 {
		return Detail{}, apperr.New(apperr.ContentInvalid, "the content is invalid").WithFields(Fields(issues))
	}
	canon := canonSet[content.SetTR]
	cv := ContentVersion{ID: ids.New(), Source: "human", Content: canon, Variants: variantsOf(canonSet)}
	var d Detail
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := edit(ctx, tx, id, version, []assign{setContentVersion(cv.ID)}); err != nil {
			return err
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && sed -n 30,90p content/sets.go; grep -n \"func.*[Pp]review\" -r campaign/*.go api/*.go | grep -v _test",
 "description": "Read sets.go and locate preview"
}
```

#### Araç sonucu

```
// Languages a campaign can write for: Turkish always, English on request.
var Languages = []string{"tr", "en"}

// Set is the texts of a content version, by set key.
type Set map[string]Content

// LangOf is the language of a set key.
func LangOf(key string) string { return strings.TrimSuffix(key, "_b") }

// SetKeys are the sets a campaign needs: one per language, two with an A/B
// test, in SetOrder. Turkish is always among them.
func SetKeys(languages []string, ab bool) []string {
	var keys []string
	for _, key := range SetOrder {
		lang := LangOf(key)
		if lang != SetTR && !slices.Contains(languages, lang) {
			continue
		}
		if strings.HasSuffix(key, "_b") && !ab {
			continue
		}
		keys = append(keys, key)
	}
	return keys
}

// Keys are the set's keys in SetOrder.
func (s Set) Keys() []string {
	var keys []string
	for _, k := range SetOrder {
		if _, ok := s[k]; ok {
			keys = append(keys, k)
		}
	}
	return keys
}

// FieldName is the flat answer field of a set's text: the Turkish set keeps
// the bare names, the others are prefixed ("en__sms_text"), so the stream
// follows every field at the top level (D23).
func FieldName(key, field string) string {
	if key == SetTR {
		return field
	}
	return key + "__" + field
}

// IssuePath is where an issue of a set's text points: "/sms_text" for the
// Turkish set, "/en/sms_text" for the others.
func IssuePath(key, field string) string {
	if key == SetTR {
		return "/" + field
	}
	return "/" + key + "/" + field
}

var textFields = []string{FieldSMS, FieldSubject, FieldBody}

// SetSchema is the answer schema for the sets asked: every text of every
// set, flat and required (D30).
func SetSchema(keys []string) map[string]any {
campaign/content.go:331:func (s *Service) Preview(ctx context.Context, id string, userID int64) (Preview, error) {
api/content.go:239:func (a *API) preview(w http.ResponseWriter, r *http.Request) {
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && sed -n 239,270p api/content.go; sed -n 290,440p campaign/content.go",
 "description": "Read preview handler and service"
}
```

#### Araç sonucu

```
func (a *API) preview(w http.ResponseWriter, r *http.Request) {
	var userID int64
	if raw := r.URL.Query().Get("user_id"); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v <= 0 {
			a.fail(w, r, apperr.New(apperr.ValidationFailed, "user_id must be a positive integer"))
			return
		}
		userID = v
	}
	p, err := a.campaigns.Preview(r.Context(), r.PathValue("id"), userID)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, p)
}
		var err error
		d, err = s.detail(ctx, tx, id)
		return err
	})
	return d, err
}

// Preview is the content rendered for one recipient and in the worst case
// (R10f).
type Preview struct {
	WorstCase Rendered `json:"worst_case"`
	// WorstCases are the other sets' worst cases (D30), by set key.
	WorstCases map[string]Rendered `json:"worst_cases,omitempty"`
	Recipient  *Rendered           `json:"recipient"`
	Recipients []Recipient         `json:"recipients"`
}

// Rendered is what a recipient would get. SMS includes the footer; the
// e-mail body includes the campaign link and the unsubscribe line, which
// BodyLen does not count (R9e).
type Rendered struct {
	UserID int64 `json:"user_id,omitempty"`
	// Variant is the text set the recipient gets (D30): "tr" or "en".
	Variant      string `json:"variant"`
	SMS          string `json:"sms"`
	SMSLength    int    `json:"sms_length"`
	EmailSubject string `json:"email_subject"`
	EmailBody    string `json:"email_body"`
	SubjectLen   int    `json:"subject_length"`
	BodyLen      int    `json:"body_length"`
}

// Recipient is one selectable recipient of the preview: no address.
type Recipient struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// Preview renders the campaign's content (R10f): in the worst case of the
// audience, and for one recipient of it when userID is set.
func (s *Service) Preview(ctx context.Context, id string, userID int64) (Preview, error) {
	if !ids.Valid(id) {
		return Preview{}, notFound()
	}
	c, err := get(ctx, s.db, id)
	if err != nil {
		return Preview{}, err
	}
	if c.ContentVersionID == nil {
		return Preview{}, apperr.New(apperr.ContentRequired, "the campaign has no content yet")
	}
	if c.SegmentVersionID == nil {
		return Preview{}, apperr.New(apperr.SegmentRequired, "the campaign has no audience yet")
	}
	sv, err := getSegmentVersion(ctx, s.db, *c.SegmentVersionID)
	if err != nil {
		return Preview{}, err
	}
	cv, err := getContentVersion(ctx, s.db, *c.ContentVersionID)
	if err != nil {
		return Preview{}, err
	}
	var p Preview
	smsWorst, err := longestValues(ctx, s.db, sv.Rule, smsChannel)
	if err != nil {
		return p, err
	}
	emailWorst, err := longestValues(ctx, s.db, sv.Rule, emailChannel)
	if err != nil {
		return p, err
	}
	sample, err := s.unsubscribeURL(ctx, c.ID, 0)
	if err != nil {
		return p, err
	}
	p.WorstCase = s.render(c, cv.Content, content.SetTR, smsWorst, emailWorst, sample, true, true)
	used, _ := usedSet(c, &cv)
	for _, k := range used.Keys() {
		if k == content.SetTR {
			continue
		}
		if p.WorstCases == nil {
			p.WorstCases = map[string]Rendered{}
		}
		p.WorstCases[k] = s.render(c, used[k], k, smsWorst, emailWorst, sample, true, true)
	}
	if p.Recipients, err = recipients(ctx, s.db, sv.Rule, c.Channels); err != nil {
		return p, err
	}
	if userID > 0 {
		r, err := recipient(ctx, s.db, sv.Rule, c, userID)
		if err != nil {
			return p, err
		}
		url, err := s.unsubscribeURL(ctx, c.ID, userID)
		if err != nil {
			return p, err
		}
		key := variantFor(c, &cv, r.language, userID)
		out := s.render(c, cv.Set()[key], key, r.values, r.values, url, r.sms, r.email)
		out.UserID = userID
		p.Recipient = &out
	}
	return p, nil
}

// variantFor is the set a recipient gets (D30): the English one for an
// English speaker when the campaign writes for English and has it, Turkish
// otherwise; with an A/B test, the B set of that language for the half of
// the people whose bucket is 1 (abBucket). dispatch.Enqueue makes the same
// choice in SQL.
func variantFor(c Campaign, cv *ContentVersion, language string, userID int64) string {
	key := content.SetTR
	if language == "en" && contains(c.ContentLanguages, "en") {
		if _, ok := cv.Variants[content.SetEN]; ok {
			key = content.SetEN
		}
	}
	if c.ABTest && abBucket(c.ID, userID) == 1 {
		if _, ok := cv.Variants[key+"_b"]; ok {
			key += "_b"
		}
	}
	return key
}

// abBucket is a person's arm of a campaign's A/B test: the first byte of
// md5("<campaign id>:<user id>"), even or odd. Deterministic, so a person
// gets the same arm on every channel and every expansion (D30).
func abBucket(campaignID string, userID int64) int {
	sum := md5.Sum([]byte(campaignID + ":" + strconv.FormatInt(userID, 10)))
	return int(sum[0] % 2)
}

func (s *Service) render(c Campaign, tpl content.Content, key string, smsValues, emailValues map[string]string, unsubscribe string, sms, email bool) Rendered {
	out := Rendered{Variant: key}
	lang := content.LangOf(key)
	if sms && contains(c.Channels, "sms") {
		out.SMS = content.SMS(content.RenderLang(tpl.SMSText, smsValues, lang), s.messages.SMSFooter)
		out.SMSLength = textx.Len(out.SMS)
	}
	if email && contains(c.Channels, "email") {
		out.EmailSubject = content.RenderLang(tpl.EmailSubject, emailValues, lang)
		body := content.RenderLang(tpl.EmailBody, emailValues, lang)
		out.EmailBody = content.EmailBodyLang(body, c.CTAURL, unsubscribe, lang)
		out.SubjectLen, out.BodyLen = textx.Len(out.EmailSubject), textx.Len(body)
	}
	return out
}
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && grep -n \"CampaignScheduled\\|ContentSetsIncomplete\" -r campaign/*.go apperr/*.go | grep -v _test; grep -n \"func Liveness\\|func Readiness\" -A25 httpx/httpx.go | head -70",
 "description": "Check approve codes and health handlers"
}
```

#### Araç sonucu

```
campaign/approve.go:152:			r.Blockers = append(r.Blockers, Blocker{Code: apperr.ContentSetsIncomplete, Params: map[string]any{"missing": missing}})
campaign/approve.go:180:	apperr.ContentSetsIncomplete: "the content lacks a text set the campaign writes for",
campaign/repo.go:263:		return apperr.New(apperr.CampaignScheduled, "the campaign is scheduled; cancel the plan first")
apperr/apperr.go:111:	// ContentSetsIncomplete: the campaign writes for a language whose text
apperr/apperr.go:113:	ContentSetsIncomplete = "CONTENT_SETS_INCOMPLETE"
apperr/apperr.go:125:	CampaignScheduled = "CAMPAIGN_SCHEDULED"
apperr/apperr.go:148:	CampaignScheduled:      http.StatusConflict,
apperr/apperr.go:176:	ContentSetsIncomplete: http.StatusConflict,
102:func Liveness(service string) http.HandlerFunc {
103-	return func(w http.ResponseWriter, _ *http.Request) {
104-		WriteJSON(w, http.StatusOK, map[string]any{"status": "ok", "service": service})
105-	}
106-}
107-
108-// Readiness runs every check within timeout and answers 200 when all pass,
109-// 503 otherwise. Check names are reported; error details are only logged.
110:func Readiness(service string, timeout time.Duration, checks map[string]Check, log *slog.Logger) http.HandlerFunc {
111-	names := make([]string, 0, len(checks))
112-	for name := range checks {
113-		names = append(names, name)
114-	}
115-	slices.Sort(names)
116-
117-	return func(w http.ResponseWriter, r *http.Request) {
118-		ctx, cancel := context.WithTimeout(r.Context(), timeout)
119-		defer cancel()
120-
121-		results := make(map[string]string, len(names))
122-		ready := true
123-		for _, name := range names {
124-			if err := checks[name](ctx); err != nil {
125-				ready = false
126-				results[name] = "fail"
127-				log.Warn("readiness check failed", "check", name, "error", err.Error())
128-				continue
129-			}
130-			results[name] = "ok"
131-		}
132-
133-		status, state := http.StatusOK, "ok"
134-		if !ready {
135-			status, state = http.StatusServiceUnavailable, "unavailable"
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend && sed -n 135,145p internal/httpx/httpx.go; grep -rn \"healthz\\|readyz\" --include=*.go cmd internal | grep -v _test | head -20; grep -n \"healthz\\|readyz\\|location\" ../web/nginx/*.conf* 2>/dev/null | head; ls ../web/nginx",
 "description": "Check health routes and nginx"
}
```

#### Araç sonucu

```
			status, state = http.StatusServiceUnavailable, "unavailable"
		}
		WriteJSON(w, status, map[string]any{"status": state, "service": service, "checks": results})
	}
}

// ErrorBody is the API error envelope (Y24): a stable machine code, optional
// parameters and an English developer message. The UI renders Turkish text
// from the code.
type ErrorBody struct {
	Error ErrorDetail `json:"error"`
(eval):1: no matches found: --include=*.go
35:        location = /healthz {
41:        location /api/ {
58:        location / {
nginx.conf
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rn \"healthz\\|readyz\" backend/cmd backend/internal --include='*.go' | grep -v _test | head -20; sed -n 30,58p web/nginx/nginx.conf; grep -rn \"Cache-Control\\|nosniff\" backend/internal web/nginx --include='*.go' --include='*.conf' | grep -v _test",
 "description": "Locate health routes and headers"
}
```

#### Araç sonucu

```
backend/internal/mockprovider/mockprovider.go:154:	mux.HandleFunc("GET /healthz", httpx.Liveness("mock-provider"))
backend/internal/mockprovider/mockprovider.go:155:	mux.HandleFunc("GET /readyz", httpx.Readiness("mock-provider", httpx.ReadyTimeout, map[string]httpx.Check{
backend/internal/mockllm/mockllm.go:98:	mux.HandleFunc("GET /healthz", live)
backend/internal/mockllm/mockllm.go:99:	mux.HandleFunc("GET /readyz", live)
backend/internal/api/api.go:97:	mux.HandleFunc("GET /healthz", httpx.Liveness("api"))
backend/internal/api/api.go:98:	mux.HandleFunc("GET /readyz", httpx.Readiness("api", httpx.ReadyTimeout, map[string]httpx.Check{"database": d.DB.Ping}, d.Log))
backend/internal/worker/worker.go:51:	mux.HandleFunc("GET /healthz", httpx.Liveness("worker"))
backend/internal/worker/worker.go:52:	mux.HandleFunc("GET /readyz", httpx.Readiness("worker", httpx.ReadyTimeout, map[string]httpx.Check{"database": d.DB.Ping}, d.Log))

    server {
        listen 8080;
        root /usr/share/nginx/html;

        location = /healthz {
            access_log off;
            default_type text/plain;
            return 200 "ok\n";
        }

        location /api/ {
            set $api_upstream http://api:8080;
            proxy_pass $api_upstream;
            proxy_http_version 1.1;
            proxy_set_header Connection "";
            # The original Host, port included: the API checks the host name
            # (DNS rebinding) and compares Origin with it, port included, so a
            # page from another local port cannot post (D10).
            proxy_set_header Host $http_host;
            proxy_set_header X-Request-ID $request_id;
            # The client the per-client LLM limit counts (R36g).
            proxy_set_header X-Real-IP $remote_addr;
            # Server-sent events must not be buffered.
            proxy_buffering off;
            proxy_read_timeout 1h;
        }

        location / {
backend/internal/httpx/httpx.go:178:	w.Header().Set("X-Content-Type-Options", "nosniff")
backend/internal/mockllm/mockllm.go:504:	h.Set("Cache-Control", "no-cache")
backend/internal/api/campaigns.go:127:	w.Header().Set("X-Content-Type-Options", "nosniff")
backend/internal/api/campaigns.go:263:	w.Header().Set("X-Content-Type-Options", "nosniff")
backend/internal/api/campaigns.go:414:	h.Set("Cache-Control", "no-cache")
backend/internal/api/content.go:139:	h.Set("Cache-Control", "no-cache")
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal && sed -n 170,182p httpx/httpx.go; sed -n 120,130p api/campaigns.go; sed -n 258,266p api/campaigns.go; sed -n 405,418p api/campaigns.go; sed -n 132,142p api/content.go; sed -n 92,100p mockllm/mockllm.go",
 "description": "Inspect header-setting contexts"
}
```

#### Araç sonucu

```
// that the web proxy reaches the Go service rather than serving its own page.
func NotFound(w http.ResponseWriter, _ *http.Request) {
	WriteError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
}

// WriteJSON encodes v as the response body.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
		a.fail(w, r, err)
		return
	}
	for k, v := range resp.Headers {
		w.Header().Set(k, v)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(resp.Status)
	_, _ = w.Write(resp.Body)
}
	}
	for k, v := range resp.Headers {
		w.Header().Set(k, v)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(resp.Status)
	_, _ = w.Write(resp.Body)
}
	if _, err := live.Read(r.Context(), a.db, id); err != nil {
		a.fail(w, r, err)
		return
	}
	ctx, cancel := httpx.StreamContext(r)
	defer cancel()
	rc := http.NewResponseController(w)
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, "retry: 1000\n\n")
	_ = rc.Flush()
	defer job.Close()

	ctx, cancel := httpx.StreamContext(r)
	defer cancel()
	rc := http.NewResponseController(w)
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	if d.SlowDelay == 0 {
		d.SlowDelay = 2 * time.Minute
	}
	m := &mock{d: d, seen: map[[32]byte]int{}}
	mux := http.NewServeMux()
	live := httpx.Liveness("mock-llm")
	mux.HandleFunc("GET /healthz", live)
	mux.HandleFunc("GET /readyz", live)
	mux.HandleFunc("POST /v1/messages", m.messages)
```

### Araç çağrısı: Bash

````
{
 "command": "python3 - <<'EOF'\np='docs/api.md'\ns=open(p,encoding='utf-8').read()\ndef rep(old,new):\n    global s\n    assert s.count(old)==1, old\n    s=s.replace(old,new)\nrep(\"tekrarlanan oluşturma, onay ya da gönder isteği ilk yanıtı\",\"tekrarlanan oluşturma, onay, gönder, planlama (`POST /schedule`) ya da plan iptali (`DELETE /schedule`) isteği ilk yanıtı\")\nrep(\"Onay ve gönderde karşılaştırma `If-Match`'i de kapsar: aynı anahtar başka bir sürümle 422 alır. Anahtarın kapsamı uçtur; onay ve gönderde kampanya da kapsama girer.\",\"Onay, gönder ve planlamada karşılaştırma `If-Match`'i de kapsar: aynı anahtar başka bir sürümle 422 alır. Anahtarın kapsamı uçtur; onay, gönder ve planlamada kampanya da kapsama girer.\")\nrep(\"`next_cursor` boş değilse sonraki sayfa için `cursor` olarak gönderilir.\",\"`limit` 1–100'dür, varsayılan 20; aralık dışı değer 20 sayılır. `next_cursor` boş değilse sonraki sayfa için `cursor` olarak gönderilir; çözülemeyen `cursor` 422 `VALIDATION_FAILED` döner.\")\nrep('''  \"send_started_at\": null, \"completed_at\": null, \"created_at\": \"…\", \"updated_at\": \"…\",\n  \"generation\": { \"in_progress\": false },''','''  \"send_started_at\": null, \"completed_at\": null, \"created_at\": \"…\", \"updated_at\": \"…\",\n  \"schedule\": null, \"content_languages\": [\"tr\"], \"ab_test\": false,\n  \"generation\": { \"in_progress\": false },''')\nrep('''    \"warnings\": [],\n    \"created_at\": \"…\"\n  }\n}\n```\n''','''    \"warnings\": [],\n    \"created_at\": \"…\"\n  },\n  \"content\": null,\n  \"content_env\": { \"…\": \"…\" },\n  \"readiness\": { \"ready\": false, \"blockers\": [{ \"code\": \"CONTENT_REQUIRED\" }], \"warnings\": [] },\n  \"approval\": null\n}\n```\n\n- `content_languages`: kampanyanın yazıldığı diller (`[\"tr\"]` ya da `[\"tr\", \"en\"]`; D30).\n- `ab_test`: her dilde ikinci bir metin seti istenip istenmediği (R53).\n- `schedule`: planlanmış gönderimin planı; hiç planlanmadıysa ya da iptal edildiyse `null` (D28).\n- `content`, `content_env`, `readiness` ve `approval` yoksa `null` döner; ayrıntıları aşağıda.\n''')\nrep(\"Türkçe dışındaki setin alanları setin adıyla öneklidir (`en__sms_text`, D30)\",\"`tr` dışındaki her setin alanları setin adıyla öneklidir (`en__…`, `tr_b__…`, `en_b__…`; örneğin `en__sms_text`, D30)\")\nrep(\"`variants` (D30) Türkçe dışındaki setlerdir; yalnızca kampanyanın `content_languages`'ındaki diller kabul edilir (başkası 422 `VALIDATION_FAILED`, `/variants/<set>`).\",\"`variants` (D30) `tr` dışındaki setlerdir. Kabul edilen anahtarlar `content_languages` ve `ab_test`'e göre belirlenir: `en`, `tr_b`, `en_b`; kampanyanın kullanmadığı set 422 `VALIDATION_FAILED` (`/variants/<set>`).\")\nrep(\"`variant` alıcının aldığı settir (dili İngilizce olan alıcıya, set varsa `en`: İngilizce geri dönüş metinleri ve sistem satırlarıyla). Kampanya İngilizce de yazılıyorsa `worst_cases.en` İngilizce setin en kötü durumudur.\",\"`variant` alıcının aldığı settir: `tr`, `en`, `tr_b` ya da `en_b` (dili İngilizce olan alıcıya, set varsa `en`: İngilizce geri dönüş metinleri ve sistem satırlarıyla; A/B testinde kişinin kolu). `worst_cases`, kullanılan `tr` dışındaki her setin en kötü durumudur (`en`, `tr_b`, `en_b`).\")\nrep(\"İçerik yoksa 409 `CONTENT_REQUIRED`; alıcı kitlede değilse 404.\",\"İçerik yoksa 409 `CONTENT_REQUIRED`, kitle yoksa 409 `SEGMENT_REQUIRED`; `user_id` pozitif tam sayı değilse 422 `VALIDATION_FAILED`; alıcı kitlede değilse 404.\")\nrep('''{ \"worst_case\": { \"sms\": \"Ayşe''','''{ \"worst_case\": { \"variant\": \"tr\", \"sms\": \"Ayşe''')\nrep('''  \"recipient\": null,\n  \"recipients\"''','''  \"recipient\": { \"user_id\": 1, \"variant\": \"tr\", \"sms\": \"Selin, sepetindeki ürünler…\", \"…\": \"…\" },\n  \"recipients\"''')\nrep(\"- Engeller: 409 `GENERATION_IN_PROGRESS`, `SEGMENT_REQUIRED`, `CONTENT_REQUIRED`, `AUDIENCE_EMPTY`;\",\"- Engeller: 409 `GENERATION_IN_PROGRESS`, `SEGMENT_REQUIRED`, `CONTENT_REQUIRED`, `CONTENT_SETS_INCOMPLETE`, `AUDIENCE_EMPTY`, `CAMPAIGN_SCHEDULED`;\")\nrep(\"- **Akış başlayınca** yanıt `200`, `Content-Type: text/event-stream`, `X-Accel-Buffering: no`.\",\"- **Akış başlayınca** yanıt `200`, `Content-Type: text/event-stream`, `Cache-Control: no-cache`, `X-Accel-Buffering: no`.\")\nrep(\"SSE akışı (R21b, D7). Bağlanınca\",\"SSE akışı (R21b, D7; `Cache-Control: no-cache`, `X-Accel-Buffering: no`). Bağlanınca\")\nrep(\"- **İzleme:** Her yanıt `X-Request-ID` taşır;\",\"- **Başlıklar:** JSON yanıtları `X-Content-Type-Options: nosniff` taşır.\\n- **İzleme:** Her yanıt `X-Request-ID` taşır;\")\nrep('''## Metrics (iç ağ, R22, D25)''','''## Sağlık uçları (iç ağ)\n\n`GET /healthz` ve `GET /readyz` api'nin kendi uçlarıdır; nginx bunları yönlendirmez (web'in `/healthz`'i nginx'in kendisidir). Compose healthcheck'leri kullanır.\n\n- `/healthz` süreç ayaktaysa `200`: `{\"status\":\"ok\",\"service\":\"api\"}`.\n- `/readyz` veritabanını dener: `{\"status\":\"ok\",\"service\":\"api\",\"checks\":{\"database\":\"ok\"}}`; başarısızsa `503`, `\"status\":\"unavailable\"` ve `\"database\":\"fail\"`. Hatanın ayrıntısı yalnızca logda.\n- worker ve mock-provider aynı uçları aynı biçimde sunar (`service` kendi adıdır). mock-llm'de iki uç da yalnızca süreci yoklar.\n\n## Metrics (iç ağ, R22, D25)''')\nopen(p,'w',encoding='utf-8').write(s)\nEOF",
 "description": "Apply api.md edits"
}
````

#### Araç sonucu

```
(Bash completed with no output)
```

### Araç çağrısı: Bash

```
{
 "command": "grep -n \"healthz\\|readyz\\|probe\" compose.yaml | head; grep -rn \"nosniff\" backend/internal/api/content.go backend/internal/api/campaigns.go | head -3",
 "description": "Verify compose healthcheck usage"
}
```

#### Araç sonucu

```
72:      test: ["CMD", "/usr/local/bin/probe", "http://127.0.0.1:8080/healthz"]
97:      test: ["CMD", "/usr/local/bin/probe", "http://127.0.0.1:8080/readyz"]
127:      test: ["CMD", "/usr/local/bin/probe", "http://127.0.0.1:8080/readyz"]
150:      test: ["CMD", "/usr/local/bin/probe", "http://127.0.0.1:8080/readyz"]
166:      test: ["CMD", "wget", "-q", "-O", "/dev/null", "http://127.0.0.1:8080/healthz"]
backend/internal/api/campaigns.go:127:	w.Header().Set("X-Content-Type-Options", "nosniff")
backend/internal/api/campaigns.go:263:	w.Header().Set("X-Content-Type-Options", "nosniff")
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 1,60p docs/requirements.md",
 "description": "Read requirements.md top"
}
```

#### Araç sonucu

```
# Gereksinim Matrisi — Smart Campaign Composer

**Belge durumu:** Faz 4 kapandı (2026-11-30, tag `faz-4`). Faz 1–4 kapanış kayıtları §8'de. **Kararlar:** Y1–Y25 önerilen varsayımlarla kabul edildi (§4, "Karar" sütunu); bu kararlara bağlı R satırları güncellendi. §5'teki kapsam ayrımı (MVP / Bonus / Kapsam dışı) ve bonus sırası da kabul edildi. Faz 1 kapanış notları (ton, tarih/son gün, abonelikten çıkma satırı, R48b, Durum sütunu) işlendi. İkinci bağımsız kontrolün bulguları (A61 ve A63 hariç) eklendi (§7).

**Kaynaklar:** [case-brief.md](case-brief.md). **C** = §1 case dokümanı; **B** = §2 aday beklentileri, §3 proje kısıtları ve §4 Faz 1 kapanış notları.

**Nasıl doğrulandı:**

- Case metni, artifact sayfasından çıkarılan metinle kelime kelime karşılaştırıldı; yalnızca biçim farkı var.
- Aynı kaynaklardan iki kez bağımsız gereksinim çıkarımı yaptırılıp bu matrisle karşılaştırıldı (§7). İkincisinde ajan yalnızca case-brief §1–§3'ü gördü ve hiç araç kullanmadı.
- Claude API ile ilgili olgular (structured outputs kısıtları, 400 döndüren parametreler, `refusal`) güncel claude-api referansından (2026-11) alındı.
- ID kontrolü: R1–R61 ve Y1–Y25 boşluksuz ve tekil; tablo sütunları tutarlı.

Bu belge kod ya da mimari seçimi içermez. Mimari ve teknik kararlar Faz 2'de verildi: [architecture.md](architecture.md), [DECISIONS.md](../DECISIONS.md). Burada "Faz 2'de" diye bırakılan dört nokta (R9e, R19c, R21b, R28c) ilgili kararlara bağlandı.

## Gösterim

- ID'ler süreklidir (R1–R61). Yeni ID'ler sona eklenir, numaralar kaydırılmaz; bu yüzden R61 1.6'da durur. Alan başlıkları yalnızca okunabilirlik için var. Tür: F = fonksiyonel, NF = fonksiyonel olmayan.
- Kaynak: `C §bölüm`, `B §bölüm`, `T` (dayanağı parantezde).
- Bayrak: ◆ = yalnızca B'de var, C'de açıkça yok. ◐ = C'de var, B kabul kriterini genişletiyor (genişleyen alt madde ◆ ile işaretli).
- **Kalın** sayılar case'ten birebir. Diğer eşikler önerimdi ve Faz 2'de aynen kabul edildi (D15); değişirse DECISIONS.md'de gerekçesiyle yazılır.
- Öncelik: MVP / Bonus / Kapsam dışı (§5'te kabul edildi, 2026-11-28).
- Durum: başlangıçta hep "açık"; faz kapanışlarında güncellenir. "kısmi": alt maddelerin bir kısmı bir test ya da komutla doğrulandı (hangileri olduğu §8'deki kapanış kaydında). "tamam" yalnızca kabul kriterlerinin tamamı bir test ya da komutla doğrulandığında yazılır.

## 1. Gereksinim matrisi

### 1.1 Kampanya ve kitle

| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
|---|---|---|---|---|---|---|---|
| R1 | F | Pazarlamacı doğal dille brief yazıp kampanya taslağı oluşturur; kampanyalar listelenir | 10–2.000 karakterlik brief kabul edilir; boş, yalnız boşluk ya da 2.000'i aşan brief → 422 ve alanın altında Türkçe hata; geçerli brief ile `draft` kampanya oluşur ve listede durumuyla görünür; sayfa yenilenince kampanya URL'den geri yüklenir | C §İş bağlamı, §Kullanıcı akışı | | MVP | tamam |
| R2 | F | Claude, brief'ten yapılandırılmış (JSON) segment kuralı üretir | (a) Çıktı sürümlü segment şemasına uyar (R24); (b) örnek brief → `şehir = İstanbul` ∧ son **30** günde sepete ekleme ≥ 1 ∧ son 30 günde satın alma = 0 (Y2); mock ile otomatik test, gerçek modelle R59; (c) brief'in kurala dökülemeyen kısımları ayrı bir `unmapped` listesinde döner, sessizce düşürülmez (düşürmek kitleyi genişletir); liste boş değilse UI uyarır ve onaydan önce açık kabul ister (fikstür testi); (d) anlamsız ya da yalnız emojiden oluşan brief'te kural üretilmez, kullanıcıya açıklama döner; (e) segment adımı stream gerektirmez | C §Akış-1, §AI; (c) T (B §Güvenilirlik: "AI çıktılarının doğruluğu") | ◐ | MVP | tamam |
| R3 | F | Segment kuralı backend'de doğrulanır; LLM çıktısı SQL olarak çalıştırılmaz | (a) Beyaz liste dışı alan/operatör, tip uyuşmazlığı ya da aralık dışı değer (ör. gün 1–365 dışı) → `SEGMENT_INVALID` + alan bazlı hata listesi; sorgu hiç çalışmaz; (b) SQL yalnızca doğrulanmış kuraldan, parametreli sorguyla kurulur: `'; DROP TABLE users;--` gibi değerler literal işlenir, test sonrası şema ve satır sayıları değişmez; (c) karmaşıklık sınırı: ≤ 20 koşul, ≤ 50 değerli listeler, iç içe yapı Y3'e göre; (d) koşulsuz (boş) kural reddedilir; (e) tüm tabanın %50'sinden fazlasını kapsayan kural UI'da uyarı üretir; (f) kural, zaman için yalnızca göreli süre (gün) kabul eder; mutlak tarih içeren kural reddedilir (model bugünün tarihini bilmez); zaman pencereleri testlerde sabit saatle doğrulanır | C §Kitle, §AI; (f) T (§7) | | MVP | tamam |
| R4 | F | Arayüz kaç kişiye gideceğini gösterir | (a) Segment eşleşmesi, kanal bazında erişilebilir sayı (izinli + geçerli iletişim bilgisi, adres tekilleştirmesi sonrası) ve hariç tutulanlar (neden kırılımıyla) gösterilir; (b) gösterilen sayılar aynı kural için doğrudan SQL COUNT ile birebir eşit (entegrasyon testi); ayrıca örnek brief'in sayısı elle yazılmış bir referans SQL sorgusuyla karşılaştırılır (golden test; çevirici kendi kendini doğrulamasın); (c) veri değişmediyse gönderimde oluşan mesaj sayısı = onayda gösterilen erişilebilir sayı (Y5); (d) 5.000 kullanıcıda sayım ≤ 1 sn; (e) erişilebilir kitle 0 ise onay ve gönderim engellenir (API 4xx), UI nedenini açıklar; (f) kanal seçimi: varsayılan iki kanal, LLM brief'ten kanal tercihi önerebilir, pazarlamacı kanalları açıp kapatır; kapalı kanalda mesaj oluşmaz, sayılar buna göre güncellenir (Y6) | C §Akış-1, §Kitle; (b) golden test ve (e) onay engeli: T (§7) | | MVP | tamam |
| R5 | F | Segment insan-okunur gösterilir ve düzeltilebilir | (a) Kural Türkçe koşul listesi olarak gösterilir (ör. "Şehir: İstanbul", "Son 30 günde sepete ekleme: en az 1", "Son 30 günde satın alma: yok"); bu metin LLM'in serbest açıklamasından değil, doğrulanmış kuraldan üretilir (test: mock kuralda `Ankara`, açıklamada "İstanbul" → UI "Ankara" gösterir); (b) brief düzenlenip kural yeniden üretilebilir, sayı kendiliğinden güncellenir; (c) mevcut koşulların değerleri (ör. şehir, gün sayısı) formla düzeltilebilir, sonuç aynı backend doğrulayıcısından geçer (Y7) | C §İş bağlamı ("son kararı insanın verdiği"), §Akış-3; T | | MVP | tamam |
| R6 | F | İzni olmayan kullanıcıya o kanaldan mesaj gönderilmez | (a) Kanal izni ya da o kanal için geçerli iletişim bilgisi olmayan alıcıya o kanalda mesaj oluşmaz; sayımda "hariç" görünür; (b) izin filtresi LLM'den bağımsızdır: kural izin alanlarına referans veremez, filtreyi sunucu her sorguya zorunlu ekler; (c) izin gönderim anında yeniden kontrol edilir; arada izni kalkan alıcı `skipped` (neden: izin) olur; (d) test: seed'de izinsiz olduğu bilinen alıcılara mock provider kaydında 0 mesaj; (e) izin değeri boş ya da bilinmiyorsa alıcı izinsiz sayılır (varsayılan ret); seed'de böyle kayıtlar var ve test bunu doğrular | C §Kitle; (b, c) T; (e) T (§7) | | MVP | tamam |

### 1.2 İçerik

| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
|---|---|---|---|---|---|---|---|
| R7 | F | SMS ve e-posta içeriği Claude ile üretilir ve ekrana stream edilir | (a) Brief ve segment özetinden SMS metni, e-posta konusu ve gövdesi üretilir; (b) içerik parça parça akar: mock ile ilk parça ≤ 1 sn ve ≥ 5 ara güncelleme (bileşen testi); ilk parça gelene kadar UI "hazırlanıyor" durumunu gösterir, askıda görünmez; gerçek modelde zaman aşımları R26a'ya göre; (c) akış bitince tam çıktı doğrulanır (R24, Y12); akan metin yalnızca önizlemedir, kaydedilen ve onaylanabilen yalnızca doğrulanmış sonuçtur; doğrulama başarısızsa akan taslak görünür biçimde hata durumuyla değiştirilir; (d) akış ortasında hata ya da kopma → yarım içerik kaydedilmez, UI hata ve "Tekrar dene" gösterir, kampanya önceki tutarlı durumunda kalır (Y13); (e) stream, tarayıcının kullandığı adres üzerinden (compose'taki ters proxy dahil) tamponlanmadan akar: `curl -N` ile olaylar tek tek gelir; (f) ◆ brief'teki ton talimatı (örnek brief'te "Samimi ama kısa olsun") içerik prompt'una açık bir talimat olarak taşınır; test: mock LLM'e giden istekte ton ifadesi yer alır; ton otomatik ölçülmez, onay ekranında brief içerikle birlikte görünür ve son kontrol insan onayındadır (R13) | C §Akış-2, §AI; (f) C §Kullanıcı akışı (örnek brief), ◆ B §Faz 1 kapanış notları | ◐ | MVP | tamam |
| R8 | F | SMS en fazla **160** karakter | (a) Render edilmiş SMS ≤ 160 karakter (kişiselleştirme dahil, Y4); aşan içerik kaydedilemez ve onaylanamaz (422 `SMS_TOO_LONG`); (b) sayım birimi Y4'e göre; frontend sayacı ile backend doğrulayıcı ortak test vektörlerinde (Türkçe karakter, emoji, GSM genişletilmiş karakterler) aynı sonucu verir; ör. 160 × "ş" geçer, 161 × "ş" kalır (Go `len()` bayt, JS `.length` UTF-16 birimi saydığı için ikisi de doğrudan kullanılmaz); (c) LLM limiti aşarsa onarım döngüsü çalışır (R25); (d) UI kalan karakteri gösterir, aşımda uyarır ve onayı pasif yapar; (e) GSM-7/UCS-2 kodlaması ve SMS parça sayısı bilgi olarak gösterilir; (f) yapılandırılabilir sabit SMS altbilgisi (ör. ret metni; varsayılan boş) 160 sayımına dahildir (Y25) | C §İçerik; (b, e, f) T | | MVP (e: Bonus) | tamam |
| R9 | F | E-posta konusu en fazla **80** karakter; gövde sınırlı | (a) Konu 1–80 karakter (aynı sayım kuralı, render sonrası); (b) gövde boş olamaz ve ≤ 5.000 karakter; (c) gövde biçimi Y14'e göre; (d) ihlalde 422 + alan bazlı hata; (e) ◆ abonelikten çıkma satırını LLM üretmez: sistem, render sırasında gövdenin sonuna sabit Türkçe şablonla ekler (bağlantı biçimi D15); satır düzenlenebilir gövdeye ve 5.000 karakter sınırına dahil değildir, önizlemede salt-okunur görünür; test: render edilen her e-postada satır tam bir kez ve en sonda yer alır; LLM çıktısı benzer bir ifade içerirse uyarı | C §İçerik; (b, c) T; (e) B §Faz 1 kapanış notları | ◐ | MVP | tamam |
| R10 | F | `{{first_name}}` gibi kişiselleştirme değişkenleri desteklenir | (a) Beyaz listedeki değişkenler desteklenir (Y15); (b) liste dışı (`{{phone}}`) ya da bozuk sözdizimli (`{{first_name}`) değişken doğrulamada hata verir; (c) render tek geçişlidir: alıcı verisindeki `{{…}}` yeniden yorumlanmaz; (d) boş değerde tanımlı geri dönüş metni kullanılır; (e) render sonrası kanal limitleri korunur (Y4): 40 karakterlik bir `first_name` ile bile SMS 160'ı, konu 80'i aşmaz; (f) önizleme, seçilen bir seed alıcısıyla render edilmiş hali gösterir; (g) gönderilen hiçbir mesajda `{{`, `<no value>` (Go şablon varsayılanı) ya da `null` geçmez | C §İçerik; (b–f) T | | MVP | tamam |
| R11 | F | Pazarlamacı önizler ve gerekirse düzenler | (a) SMS, konu ve gövde düzenlenebilir; (b) her kayıtta R8–R10 doğrulayıcıları sunucuda çalışır, geçersizse 422 + alan bazlı Türkçe hata; UI atlanıp doğrudan API'ye gönderilen 161 karakterlik SMS de 422 alır; (c) her düzenleme yeni içerik sürümü oluşturur; LLM'in ürettiği ilk sürüm saklanır | C §Akış-3; (c) T | | MVP | tamam |
| R12 | F | AI içeriğinin doğruluk kontrolleri | (a) Brief'te geçmeyen yüzde ya da tutar içerikte geçerse uyarı (ör. brief %30, içerik %50); mock fikstürüyle test; (b) brief'te olmayan kupon kodu, URL, tarih ya da son gün ifadesi uydurulmaz (ör. "31 Aralık'a kadar", "31.12", "son 3 gün", "bu hafta sonuna kadar"); tespit edilirse uyarı, brief'te aynı ifade geçiyorsa uyarı yok; her biçim için fikstür testi (Y16); (c) uyarılar onayı engellemez ama onaydan önce açıkça kabul edilmeleri gerekir ("Uyarıları gördüm"); kabul, onay kaydında saklanır (son karar insanda); (d) brief'teki teklif (ör. %30 indirim) içerikte geçmiyorsa uyarı (mock fikstürüyle test) | B §Güvenilirlik ("AI çıktılarının doğruluğu"); (b) tarih/son gün: B §Faz 1 kapanış notları; (d) T (§7) | ◆ | MVP | tamam |
| R13 | F | İnsan onayı olmadan gönderim yok; onay sürümü kilitler | (a) Yalnızca geçerli segment ve geçerli içerikle `approved` durumuna geçilir; (b) onay, kural ve içerik sürümünü kilitler (içerik özeti/hash saklanır); onaydan sonra düzenleme onayı düşürür (yeniden onay gerekir), gönderim başladıktan sonra düzenleme 409; (c) onaysız kampanyada gönderim isteği 409; (d) gönderilen her mesaj onaylanan sürümden render edilir (test: hash eşitliği); (e) onay kaydı: zaman ve onaylayan (Y1); (f) onay ve gönderim iki ayrı eylemdir: "Onayla" kilitler, "Gönder" kuyruğa alır (Y17); (g) yumuşak uyarılar (R2c, R3e, R12) gerekçeli kabulle geçilebilir ve kaydedilir; sert kurallar (160/80, izin, şema, boş kural) hiçbir koşulda geçilemez | C §İş bağlamı, §Akış-3 | | MVP | tamam |

### 1.3 Gönderim

| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
|---|---|---|---|---|---|---|---|
| R14 | F | Gönderim asenkron kuyrukla yapılır | (a) Gönderim isteği 5.000 alıcıda ≤ 500 ms içinde 202 döner; (b) mesajlar kalıcı kuyruktan arka plan worker'larıyla işlenir; (c) ◆ API ya da worker yeniden başlasa da bekleyen mesaj kaybolmaz (R35); (d) gönderim yalnızca yapılandırılmış mock provider adresine yapılır; kodda gerçek bir SMS/e-posta sağlayıcı istemcisi yoktur | C §Gönderim, §Akış-4; (c) B §Güvenilirlik; (d) C §Kullanıcı akışı ("Gerçek kimseye mesaj gitmez"), T (§7) | ◐ | MVP | tamam |
| R15 | F | Kanal başına saniyede en fazla **100** mesaj | (a) Kanal başına sağlayıcı çağrısı (retry'lar dahil) herhangi bir kayan 1 sn pencerede ≤ 100; gönderici zaman damgalarıyla ölçülür, mock provider kaydıyla çapraz kontrol edilir; hata enjeksiyonu kapalıyken mock'un kendi hız sınırından gelen 429 sayısı 0; (b) limit tüm kampanyalar ve worker örnekleri için ortak (Y10): aynı anda 2 kampanya çalışırken de kanal toplamı ≤ 100/sn; (c) hata enjeksiyonu kapalıyken 2.000 mesajlık kanal ortalama ≥ 80 msg/sn ile tamamlanır (limitleyici gereksiz tutucu değil); (d) limit env ile yapılandırılır, testler düşük limitle de koşabilir | C §Gönderim; (b–d) T | | MVP | tamam |
| R16 | F | Aynı kişiye aynı mesaj iki kez gitmez | (a) (kampanya, alıcı, kanal) için DB tekil kısıtı; aynı kampanya ve kanalda aynı normalize adrese tek mesaj (Y8); (b) her mesaj sabit bir idempotency anahtarıyla gönderilir; aynı iş N kez yeniden işlense de sağlayıcı kabul kaydında 1 kez görünür (Y9); (c) hata enjeksiyonlu (5xx, 429, kabul-sonrası zaman aşımı) ve çökme testlerinde sağlayıcıdaki yinelenen mesaj sayısı 0; (d) ◆ aynı kampanyaya 10 paralel "gönder" isteği → tek gönderim çalışması | C §Gönderim; (d) B §Güvenilirlik | ◐ | MVP | tamam |
| R17 | F | Retry stratejisi | (a) Geçici hatalar (5xx, 429, zaman aşımı, bağlantı hatası) üstel geri çekilme + ±%20 jitter ile yeniden denenir (öneri: taban 2 sn, ×2, tavan 60 sn, en fazla 6 deneme → yaklaşık 50–75 sn'lik ufuk); (b) 429'da `Retry-After` dolmadan yeniden denenmez (Y11); ilk denemeden itibaren toplam bekleme 5 dk'yı aşacaksa mesaj `failed(exhausted)` olur (D4); (c) kalıcı hatalar (400/422, ör. geçersiz numara) denenmez → `failed` + neden kodu; (d) deneme sayısı ve son hata mesaj bazında saklanır; (e) azami denemeden sonra `failed` (dead-letter) ve dashboard'da görünür; (f) test: "N kez hata (bağlantı hataları dahil), sonra başarı" → `sent` ve deneme = N+1; "sürekli hata" → 6 denemede `failed`; (g) geri çekilmede bekleyen mesaj diğer mesajları bekletmez (head-of-line blocking yok) | C §Gönderim ("Retry stratejisini sen tasarla"), §Kaynaklar | | MVP | tamam |
| R18 | F | Mock SMS/e-posta provider gerçek bir servisi taklit eder; hata, gecikme ve 429 döndürür | (a) Compose'ta ayrı servis; (b) env ile yapılandırılır: 5xx oranı, gecikme aralığı, 429 oranı (`Retry-After` ile), kabul-sonrası zaman aşımı oranı, kendi hız sınırı; (c) sabit tohumla deterministik mod: testler tekrarlanabilir; (d) idempotency anahtarına göre tekilleştirir; 30 sn içinde tamamlanmayan rezervasyonu düşürür (D3); (e) inceleme endpoint'i: alınan mesajlar, kanal bazında saniyelik histogram, yineleme sayısı; (f) varsayılan compose ayarı "zaman zaman" hata üretir (öneri: %5 5xx, %3 429, %1 kabul-sonrası zaman aşımı, 50–500 ms gecikme) | C §Kaynaklar; (c–f) T | | MVP | tamam |
| R19 | F | Birkaç bin kullanıcılık sahte seed | (a) ≥ 5.000 kullanıcı; alanlar: ad, soyad, e-posta, telefon (E.164), şehir, dil, kanal izinleri (SMS/e-posta), zaman damgalı alışveriş geçmişi (sepete ekleme ve satın alma olayları); (b) deterministik (sabit tohum) ve idempotent (ikinci `up` kopya üretmez); (c) zaman damgaları seed anına göre göreli: proje hangi gün çalıştırılırsa çalıştırılsın, kalıcı volume ile seed'den haftalar sonra açıldığında da örnek brief sonuç verir (mekanizma D11: her açılışta zaman damgaları kaydırılır); (d) örnek brief'in erişilebilir kitlesi 100–1.000 kişi; (e) uç durumlar: yalnız SMS izni, yalnız e-posta izni, hiç izin yok, izin değeri boş kayıtlar (R6e), boş ad, uzun ad, Türkçe karakterli adlar, eksik ya da geçersiz telefon, iletişim adresini paylaşan kayıtlar; (f) gerçek kişi verisi yok: e-postalar ayrılmış alan adlarında (`example.com`), telefonlar kurgusal | C §Kaynaklar; (b–f) T | | MVP | tamam |
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 60,240p docs/requirements.md",
 "description": "Read requirements.md middle"
}
```

#### Araç sonucu

```
<persisted-output>
Output too large (42.5KB). Full output saved to: ~/.claude/projects/-Users-<kullanici>-Desktop-case-study-claude/5e0b3c44-c337-419f-84a1-1c1c5db697b2/tool-results/bdus72zp2.txt

Preview (first 2KB):
### 1.4 Takip

| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
|---|---|---|---|---|---|---|---|
| R20 | F | Dashboard gönderim durumunu canlı gösterir | (a) Kampanya ve kanal bazında: toplam, kuyrukta, gönderiliyor, gönderildi, başarısız, atlandı, yeniden denenecek; ilerleme ve anlık hız (msg/sn); (b) sayfa yenilemeden güncellenir, durum değişikliği UI'a ≤ 2 sn içinde yansır; (c) her an gönderildi + başarısız + atlandı + bekleyen = toplam; (d) ◆ bağlantı koparsa (ör. backend yeniden başlatma) UI kendiliğinden yeniden bağlanır ve backend döndükten sonra ≤ 5 sn içinde doğru sayılara döner; (e) bitişte `completed` / `completed_with_failures` ve başarısızlık nedenlerinin kırılımı görünür | C §Akış-5, §Takip; (d) B §Güvenilirlik | ◐ | MVP | tamam |
| R21 | F | Canlı gönderim durumu endpoint'i | (a) Kampanya durum/istatistik JSON endpoint'i; (b) canlı akış endpoint'i (SSE, D7): bağlanan istemci önce güncel anlık görüntüyü, sonra değişiklikleri alır; (c) olmayan kampanya → 404; (d) endpoint'ler örnek istek/yanıtla dokümante (`docs/api.md` ya da OpenAPI) | C §Takip; (b–d) T | | MVP | tamam |
| R22 | F | Metrics endpoint'i | (a) `GET /metrics` Prometheus metin formatında 200 (API ve worker için); (b) en az: kanal × durum gönderim sayaçları, sağlayıcı yanıt kodu sayaçları, retry sayacı, kuyruk derinliği, LLM çağrı sayısı / gecikme / doğrulama hatası; (c) test kampanyası sonrası sayaçlar DB sayılarıyla eşleşir (Y20) | C §Takip; (b, c) T | | MVP | tamam |
| R23 | F | Health check endpoint'leri | (a) Liveness: süreç ayaktaysa 200; (b) readiness: DB (ve kuyruk) erişilemezken ≤ 5 sn içinde 503, erişilince 200; (c) compose healthcheck'leri bu endpoint'leri kullanır; worker ve mock provider dahil her serviste healthcheck var | C §Takip; (a–c) T | | MVP | tamam |

### 1.5 LLM entegrasyonu

| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
|---|---|---|---|---|---|---|---|
...
</persisted-output>

[Tam çıktı, bdus72zp2.txt:]

### 1.4 Takip

| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
|---|---|---|---|---|---|---|---|
| R20 | F | Dashboard gönderim durumunu canlı gösterir | (a) Kampanya ve kanal bazında: toplam, kuyrukta, gönderiliyor, gönderildi, başarısız, atlandı, yeniden denenecek; ilerleme ve anlık hız (msg/sn); (b) sayfa yenilemeden güncellenir, durum değişikliği UI'a ≤ 2 sn içinde yansır; (c) her an gönderildi + başarısız + atlandı + bekleyen = toplam; (d) ◆ bağlantı koparsa (ör. backend yeniden başlatma) UI kendiliğinden yeniden bağlanır ve backend döndükten sonra ≤ 5 sn içinde doğru sayılara döner; (e) bitişte `completed` / `completed_with_failures` ve başarısızlık nedenlerinin kırılımı görünür | C §Akış-5, §Takip; (d) B §Güvenilirlik | ◐ | MVP | tamam |
| R21 | F | Canlı gönderim durumu endpoint'i | (a) Kampanya durum/istatistik JSON endpoint'i; (b) canlı akış endpoint'i (SSE, D7): bağlanan istemci önce güncel anlık görüntüyü, sonra değişiklikleri alır; (c) olmayan kampanya → 404; (d) endpoint'ler örnek istek/yanıtla dokümante (`docs/api.md` ya da OpenAPI) | C §Takip; (b–d) T | | MVP | tamam |
| R22 | F | Metrics endpoint'i | (a) `GET /metrics` Prometheus metin formatında 200 (API ve worker için); (b) en az: kanal × durum gönderim sayaçları, sağlayıcı yanıt kodu sayaçları, retry sayacı, kuyruk derinliği, LLM çağrı sayısı / gecikme / doğrulama hatası; (c) test kampanyası sonrası sayaçlar DB sayılarıyla eşleşir (Y20) | C §Takip; (b, c) T | | MVP | tamam |
| R23 | F | Health check endpoint'leri | (a) Liveness: süreç ayaktaysa 200; (b) readiness: DB (ve kuyruk) erişilemezken ≤ 5 sn içinde 503, erişilince 200; (c) compose healthcheck'leri bu endpoint'leri kullanır; worker ve mock provider dahil her serviste healthcheck var | C §Takip; (a–c) T | | MVP | tamam |

### 1.5 LLM entegrasyonu

| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
|---|---|---|---|---|---|---|---|
| R24 | F | Claude çıktısı yapılandırılmış JSON'dur ve backend'de kontrol edilir | (a) Segment ve içerik çıktıları sürümlü JSON şemasıyla doğrulanır: zorunlu alanlar, tipler, enum'lar, bilinmeyen alan yok; (b) şu sınıfların her biri için tanımlı davranış ve mock fikstürlü test: bozuk JSON, kesilmiş çıktı (`stop_reason: max_tokens`), reddetme (`stop_reason: refusal`), markdown çitli JSON, JSON dışı ek metin, boş yanıt, şemaya uyan ama iş kuralını ihlal eden çıktı; (c) doğrulanmamış çıktı asla "geçerli" kaydedilmez; ham çıktı denetim için saklanır (R32) | C §AI ("Doğrulama") | | MVP | tamam |
| R25 | F | Geçersiz çıktıda kontrollü onarım | (a) Doğrulama hatasında hatalar modele geri beslenerek en fazla 2 yeniden deneme; (b) mock "önce geçersiz, sonra geçerli" → başarı, deneme sayısı kayıtlı; (c) "hep geçersiz" → 3. denemeden sonra `LLM_OUTPUT_INVALID`; kampanya tutarlı durumda, UI'da Türkçe hata, "Tekrar dene" ve içeriği elle yazma yolu | C §AI ("çıktısını güvenilir hale getirmeni bekliyoruz"); mekanizma T | | MVP | tamam |
| R26 | NF | LLM API hatalarına dayanıklılık | (a) Zaman aşımları tanımlı (öneri: segment 30 sn; içerik ilk parça 20 sn, parçalar arası boşta kalma 15 sn, toplam 90 sn); (b) 429 / 529 (overloaded) / 5xx / bağlantı hatasında sınırlı yeniden deneme (≤ 2, üstel + jitter, `retry-after`'a uyar); SDK'nın kendi yeniden denemeleriyle çarpılmaz, toplam deneme üst sınırı tanımlı; (c) `refusal` yeniden denenmez; `max_tokens` geçersiz çıktı sayılır, kısmi çıktı kullanılmaz; (d) 400/401/402/403 denenmez → Türkçe hata; mock'a sessizce geçilmez; (e) istemci bağlantıyı keserse üst akış çağrısı iptal edilir; (f) her hata sınıfı mock ile test edilir; kullanıcıya teknik ayrıntı sızdırmayan Türkçe mesaj gösterilir | B §Güvenilirlik ("hata durumları, retry mekanizmaları") | ◆ | MVP | tamam |
| R27 | F | Testler gerçek API key olmadan mock LLM ile çalışır | (a) `ANTHROPIC_API_KEY` tanımsızken `make test` geçer; (b) testler Anthropic API'ye ağ çağrısı yapmaz (dış ağ çağrısı testi başarısız kılar); (c) mock senaryoları: geçerli, bozuk JSON, şema ihlali, limit aşımı, bilinmeyen değişken, enjeksiyon denemesi, yavaş stream, stream ortasında hata, 429/529, `refusal`, `max_tokens` | C §AI ("Test edilebilirlik"); B §Test | | MVP | tamam |
| R28 | NF | Gerçek Claude yapılandırması ve canlı doğrulanamayan yolun güvenceye alınması | (a) Key `.env` → `ANTHROPIC_API_KEY`; `.env.example` repoda, `.env` git dışında; (b) sağlayıcı seçimi Y21'e göre; (c) model kimliği env ile yapılandırılır (varsayılan `claude-opus-5-5`, env ile değiştirilebilir; D6); (d) key loglara, hata yanıtlarına ve frontend'e asla çıkmaz (log redaksiyon testi; frontend derleme çıktısında key deseni taraması 0 eşleşme); (e) gerçek istemci, Messages API'nin dokümante istek biçimini ve SSE olay dizisini (message_start → content_block_delta … → message_stop; akış ortası `error`, `max_tokens`, `refusal` dahil) üreten yerel sahte sunucuya karşı sözleşme testinden geçer; golden request testi, istekte güncel modellerde 400 döndüren alanların (sampling parametreleri, assistant prefill, zorunlu `tool_choice`, kapatılmış thinking) ve şemada desteklenmeyen kısıtların (`maxLength`, `minimum`, özyineleme) olmadığını doğrular; (f) key varsa koşan tek komutluk canlı smoke test hazır (ör. `make smoke-live`; bizde koşulamaz, README'de belirtilir); (g) UI aktif sağlayıcıyı (Mock / Claude) gösterir | C §Kaynaklar; (b–g) T (B §Kısıtlar: key yok) | ◐ | MVP | tamam |
| R29 | F | Key yokken anlamlı demo (mock LLM davranışı) | (a) Key yokken compose'ta uçtan uca akış çalışır; (b) demo mock'u brief'ten şehir / gün / indirim / kanal ipuçlarını çıkarıp R24 şemasına uyan kural ve içerik üretir; örnek brief için beklenen kural birebir; (c) içerik ≥ 5 parçada, yapılandırılabilir gecikmeyle akar; (d) hata senaryoları (geçersiz JSON, limit aşımı, `refusal` vb.) env ya da geliştirici ayarıyla seçilebilir; değerlendirici doğrulamayı ve onarımı canlı görebilir (fikstürler testlerde zaten var); (e) demo mock'u tanımadığı brief'te kural uydurmaz, "mock bu brief'i yorumlayamadı" uyarısı döner; README mock'un sınırlarını yazar | C §Kaynaklar ("mock bir LLM ile çalışabilir"); B §Kısıtlar; T; (e) T (§7) | ◐ | MVP | tamam |
| R30 | NF | AI çıktısının güvenli işlenmesi | (a) LLM çıktısı yalnızca şema üzerinden yorumlanır; hiçbir alanı kod, SQL ya da şablon ifadesi olarak çalıştırılmaz; (b) LLM içeriği ve alıcı verileri UI'da metin olarak render edilir (`v-html` yok): `<script>` ya da `<img onerror>` içeren içerik veya alıcı adı metin olarak görünür, çalışmaz (frontend testi); (c) brief'teki "izinsizlere de gönder", "herkese gönder" gibi talimatlar izin filtresini ve boş kural yasağını aşamaz (test); (d) LLM'e alıcı kişisel verisi gitmez: istek yalnızca brief, şema ve izinli değer listelerini içerir (test: mock'a giden istekte seed e-posta/telefonları yok) | B §Güvenilirlik ("güvenli işlenmesi"); (c) C §Kitle; (d) T | ◆ | MVP | tamam |
| R31 | F | Segment değerleri kanonik listeye eşlenir (Türkçe büyük/küçük harf) | "istanbul", "İstanbul", "ISTANBUL" aynı kanonik değere eşlenir; listede olmayan değer ("Istanbull") doğrulama hatası ya da uyarısı verir; karşılaştırmalar dilden bağımsız büyük/küçük harf dönüşümüne dayanmaz (İ/ı sorunu) | T (R3 + B "AI çıktılarının doğruluğu") | ◆ | MVP | tamam |
| R32 | NF | LLM çağrılarının izlenebilirliği, prompt sürümleme | (a) Her çağrı için kayıt: kampanya, adım, prompt sürümü, model, gecikme, token kullanımı, deneme sayısı, sonuç sınıfı, ham çıktı; (b) R22'deki LLM metrikleri; (c) kayıtlarda key yok; (d) kampanya detayında "AI ne üretti / ne doğrulandı" görünümü | T (C §Değerlendirme: LLM %25; B §Mimari: sürdürülebilirlik) | | MVP (d: Bonus) | tamam |

### 1.6 Fonksiyonel olmayan

| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
|---|---|---|---|---|---|---|---|
| R33 | NF | Eşzamanlı işlemler ve tekrar eden istekler | (a) Yan etkili POST'lar (oluştur, onayla, gönder) `Idempotency-Key` destekler: aynı anahtar + aynı gövde → aynı yanıt, yeni yan etki yok; aynı anahtar + farklı gövde → 422; (b) durum geçişleri atomik: aynı kampanyaya 20 paralel "gönder" → 1 geçiş, diğerleri 409 ya da aynı idempotent yanıt; (c) içerik düzenlemede iyimser kilit (sürüm/ETag): eski sürümle kayıt → 409; (d) kampanya başına aynı anda tek üretim, ikinci istek 409; (e) eşzamanlılık testleri race detector ile koşar | B §Güvenilirlik ("eşzamanlı işlemler ve tekrar eden istekler") | ◆ | MVP | tamam |
| R34 | NF | Açık durum makinesi | (a) Kampanya ve mesaj durumları ile izinli geçişler tek yerde tanımlı ve dokümante; (b) geçersiz geçiş → 409, durum değişmez; (c) tablo tabanlı test her (durum, eylem) çiftini doğrular | T (R13, R14, R33) | | MVP | tamam |
| R35 | NF | Çökme, yeniden başlatma ve graceful shutdown | (a) SIGTERM'de worker yeni iş almaz, uçuştaki işleri ≤ 10 sn içinde bitirir ya da serbest bırakır; (b) `kill -9` sonrası "gönderiliyor"da takılan mesajlar lease süresi (öneri 30 sn) dolunca geri alınır; (c) 2.000 mesajlık gönderimin ortasında worker öldürülüp yeniden başlatılır → kayıp 0, yineleme 0; (d) mock provider 30 sn tamamen kapalı kalırsa sistem kilitlenmez ve mesajlar retry ile tamamlanır (R17a ufku içinde, kayıp 0); (e) DB ≤ 30 sn erişilemezse API 503 döner, worker'lar bekler; DB dönünce müdahalesiz toparlanır; (f) sağlayıcı %100 hata verirse kampanya döngüye girmez: azami denemeden sonra mesajlar `failed`, kampanya `completed_with_failures` | B §Güvenilirlik ("sistemin dayanıklılığı", "gönderim sürecinin güvenilirliği") | ◆ | MVP | tamam |
| R36 | NF | Güvenlik temelleri | (a) Gizli bilgi yalnızca env'den; repo ve imajlarda key yok (gizli bilgi taraması 0 bulgu); (b) tüm API girdileri doğrulanır, her endpoint için en az bir olumsuz test; (c) tüm SQL parametreli; (d) CORS yalnızca frontend origin'i; (e) loglarda telefon/e-posta maskeli; (f) uygulama girişi ve rol yetkisi MVP'de yok (Y1), README'de sınırlama olarak yazılır; (g) LLM endpoint'lerinde istemci başı hız sınırı (öneri 10/dk) ve root olmayan kullanıcıyla çalışan konteynerler | B §Mimari ("güvenlik"); (a) C §Kaynaklar | ◆ | MVP (g: Bonus) | kısmi |
| R37 | NF | Ölçeklenebilirlik | (a) Kitle sayımı ve kuyruğa alma DB içinde toplu yapılır (alıcılar uygulama belleğine tek tek yüklenmez); çoklu worker davranışı DECISIONS.md'de açıklanır; (b) `SEED_USERS=100000` ile sayım ≤ 2 sn, kuyruğa alma ≤ 30 sn; ölçülüp README'ye yazılır; (c) 2 worker replikasıyla R15 ve R16 testleri geçer | B §Mimari ("ölçeklenebilirlik"); C §İş bağlamı ("milyonlarca kişiye") | ◆ | MVP (a); Bonus (b, c) | tamam |
| R38 | NF | Yapılandırılmış loglar | (a) JSON log, İngilizce; (b) her satırda `request_id`, ilgili satırlarda `campaign_id` / `message_id`; (c) PII maskeli (R36e); (d) log seviyesi env ile | T (C §Takip; B §Kısıtlar: log İngilizce) | | MVP | tamam |
| R39 | NF | Frontend dayanıklılığı ve FE–BE bütünlüğü | (a) Her asenkron eylemde yükleniyor / hata / boş durumu tanımlı; (b) yan etkili butonlar istek süresince pasif ve `Idempotency-Key` gönderir (çift tıklama tek etki); (c) ağ hatasında Türkçe mesaj + yeniden dene; (d) canlı akış kopunca otomatik yeniden bağlanma (R20d); (e) frontend birim testleri: karakter sayacı, değişken önizlemesi, stream birleştirme, dashboard sayaç hesabı; (f) ◆ arayüzde çalışmayan kontrol ya da yarım bonus yok ("geliştirilen her özellik uçtan uca tamamlanmalı") | C §Değerlendirme (Frontend %20); B §Test ("FE–BE akışı bütünlüklü"); (f) B §Kapsam | ◐ | MVP | kısmi |
| R40 | NF | Modüler yapı ve kod kalitesi | (a) Backend paketleri sorumluluğa göre ayrık, bağımlılık yönü README'de; (b) `make lint` 0 hata (Go ve frontend lint/tip kontrolü); (c) çekirdek paketlerde (segment, şablon/limit, gönderim, LLM ayrıştırma) satır kapsamı ≥ %70 | B §Proje yapısı; C §Değerlendirme (Test ve kod kalitesi %15) | ◐ | MVP | kısmi |
| R41 | NF | Dil kuralları | README, DECISIONS.md, docs/ ve arayüz metinleri Türkçe; kod, kod yorumları, loglar ve commit mesajları İngilizce; API hata yanıtı biçimi Y24'e göre | B §Kısıtlar | ◆ | MVP | kısmi |
| R61 | NF | Teknoloji kısıtları | Frontend Vue.js, backend Go, LLM Claude API; başka backend dili ya da LLM sağlayıcısı yok (doğrulama: backend kodu Go modülünde, frontend Vue projesinde; bağımlılık listelerinde Anthropic SDK'sı dışında LLM SDK'sı yok) | C §Teknoloji, başlık ("LLM Claude API"); ◆ Go seçimi: B §Kısıtlar; §7 | ◐ | MVP | tamam |

### 1.7 Teslimat ve süreç

| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
|---|---|---|---|---|---|---|---|
| R42 | NF | `docker compose up` ile tek komut kurulum, ek müdahale yok | (a) Temiz klonda, `.env` oluşturmadan, yalnızca `docker compose up` ile DB, migration, seed, API, worker, mock provider ve frontend ayağa kalkar; arm64 ve amd64'te; (b) uzun ömürlü servislerin hepsi healthy, migration/seed işi 0 koduyla biter; (c) frontend README'deki adreste açılır, örnek brief ile akış tamamlanır; (d) ikinci `up` seed'i çoğaltmaz; (e) ön koşullar ve asgari sürümler README'de; (f) portlar env ile değiştirilebilir | C §Teslim; ◆ "ek müdahale olmadan" ve `.env`'siz çalışma: B §Test | ◐ | MVP | tamam |
| R43 | NF | `make test` | (a) Tek komut: backend birim ve entegrasyon, frontend birim, API düzeyi uçtan uca testler; (b) ön koşul Y22'ye göre; (c) key tanımsızken geçer; (d) başarı = exit 0, başarısızlık ≠ 0; (e) ardışık 3 koşuda aynı sonuç (kararsız test yok); (f) imajlar hazırken ≤ 5 dk | C §Teslim; B §Test | ◐ | MVP | tamam |
| R44 | NF | Temel akış uçtan uca çalışır ve otomatik test edilir | ◆ Otomatik test: gerçek DB + kuyruk + mock LLM + mock provider ile brief → segment → içerik → onay → gönderim → `completed`; mesaj sayısı = erişilebilir kitle; yinelenen 0; izinsizlere 0; provider kaydındaki her SMS ≤ 160, her konu ≤ 80 karakter. Tarayıcı tabanlı E2E: R57 | C §Giriş ("uçtan uca bir sistem"); ◆ otomatik test: B §Güvenilirlik, §Test | ◐ | MVP | tamam |
| R45 | NF | Olumsuz senaryo testleri | En az: geçersiz LLM çıktısı sınıfları (R24), segment enjeksiyonu (R3), limit aşımı (R8, R9), bilinmeyen değişken (R10), izinsiz alıcı (R6), sağlayıcı 5xx/429/zaman aşımı (R17), çökme (R35), eşzamanlı istek (R33), geçersiz durum geçişi (R34); ayrıca architecture.md §10'daki kayıp ve çift gönderim senaryolarının (S1–S39) her biri en az bir testle karşılanır; test adları senaryoyu anlatır | B §Test ("olumlu ve olumsuz senaryolar birlikte") | ◆ | MVP | tamam |
| R46 | NF | README.md | Kurulum ve ön koşullar, kısa mimari özeti (bileşen şeması), kullanım akışı, test komutları, env tablosu, mock ve gerçek LLM modunun nasıl seçildiği, bilinen sınırlamalar (ör. "gerçek modelle canlı doğrulanmadı"), kapsam dışı bırakılanlar, geliştirme fırsatları; Türkçe; içindeki her komut R49'a göre doğrulanmış; README'de adı geçen her bileşen kodda var | C §Teslim, §Kapsam notu; ◆ sınırlamalar ve geliştirme fırsatları: B §Kapsam | ◐ | MVP | açık |
| R47 | NF | DECISIONS.md | Her önemli karar (teknoloji seçimleri dahil) için bağlam, ≥ 2 alternatif, seçim, gerekçe, trade-off; en az: diller/çatılar, DB, kuyruk, hız sınırlayıcı, tekillik + retry, LLM çıktı stratejisi (yapılandırılmış çıktı + stream), segment DSL, canlı iletim (SSE/WS/polling), mock tasarımı, test stratejisi; Ek B'deki review sorularının her biri yanıtlanmış | C §Teslim; ◆ alternatifler ve trade-off: B §Mimari | ◐ | MVP | açık |
| R48 | NF | AI araç yönergeleri projeye özgü | (a) CLAUDE.md: dizin haritası, çalışan komutlar, dil kuralları, mimari sınırlar, değişiklik tarifleri (ör. yeni segment alanı ya da yeni prompt sürümü ekleme); (b) Faz 3'te kurulacak her hook, skill ve subagent (ve rule) somut bir işi otomatikleştirir (ör. ai-sessions gizli bilgi taraması, commit öncesi lint/test); amacı, tetiklenme koşulu ve nasıl doğrulandığı CLAUDE.md'de yazılı; her biri en az bir kez çalıştırılır ve sonucu kaydedilir | B §Proje yapısı; (b) MVP ve Faz 3: B §Faz 1 kapanış notları | ◆ | MVP ((b): Faz 3) | kısmi |
| R49 | NF | Dokümandaki komutlar gerçekten çalışır | (a) README ve CLAUDE.md'deki komutlar Makefile hedefleri ya da compose komutlarıdır; (b) bir kontrol (ör. `make docs-check` ya da CI adımı) dokümanlarda geçen `make <hedef>` adlarının Makefile'da var olduğunu doğrular; (c) teslimden önce temiz klonda README adımları baştan sona uygulanır, sonuç kaydedilir; (d) `.env.example`, kodun okuduğu env değişkenleriyle birebir eşleşir (test) | B §Proje yapısı | ◆ | MVP | kısmi |
| R50 | NF | ai-sessions/ | (a) Tüm Claude oturumlarının export'ları (Claude Code export'u, claude.ai paylaşım linkleri) `ai-sessions/` altında; (b) `ai-sessions/README.md`: oturum listesi (faz, tarih, araç); (c) ◆ kullanılan diğer AI araçları ve kayıtları belirtilir; (d) ◆ temizlik taraması (ör. `make scrub-check`): API key desenleri, şifre, e-posta, telefon, yerel kullanıcı yolları için 0 eşleşme | C §AI araçları, §Teslim; (c, d) B §AI oturum kayıtları | ◐ | MVP | kısmi |
| R51 | NF | Repo teslimi ve süre | (a) GitHub/GitLab'da değerlendiricinin erişebildiği repo; (b) git geçmişinde gizli bilgi yok (tarama 0 bulgu), `.env` hiç commit edilmemiş; (c) teslim **7 gün** içinde | C §Teslim, başlık | | MVP | kısmi |

### 1.8 Bonus (case'te listelenenler)

| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
|---|---|---|---|---|---|---|---|
| R52 | F | Zamanlanmış gönderim | İleri tarihli gönderim planlanır; zamanı gelince tam bir kez başlar (çoklu replika dahil); zamanı gelmeden iptal edilebilir; saatler Europe/Istanbul gösterilir; planlanan zamandan en fazla ±5 sn sapmayla başlar, yeniden başlatmada kaybolmaz, geçmiş tarih reddedilir | C §Bonus | | Bonus | kısmi |
| R53 | F | A/B varyantları | Kanal başına 2 varyant üretilir, her biri ayrı doğrulanır; kitle deterministik bölünür (aynı alıcı hep aynı varyant, iki kanalda da; bölme kişiye göre md5 ile, yaklaşık yarı yarıya, kolların payı dashboard'da görünür. 2026-12-01'de kullanıcı kararıyla D30'a göre revize edildi; önceki ölçüt "varyant büyüklükleri farkı ≤ %2" idi); dashboard varyant bazında gösterir | C §Bonus | | Bonus | tamam |
| R54 | F | Kullanıcının diline göre içerik | Seed'de dil alanı (tr/en); her dil için varyant üretilir ve ayrı doğrulanır; alıcı kendi dilindeki varyantı alır; desteklenmeyen dil → tr | C §Bonus | | Bonus | tamam |
| R55 | NF | CI pipeline | Her push/PR'da lint + `make test` + compose smoke test (`up` → healthcheck → örnek akış); kırmızı test pipeline'ı kırar; README'de durum rozeti | C §Bonus; B §Test | | Bonus | tamam |

### 1.9 Ek bonus adayları (kaynaklarda yok, önerim)

| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
|---|---|---|---|---|---|---|---|
| R56 | F | Kampanya iptali | `sending` durumundaki kampanya iptal edilince ≤ 2 sn içinde yeni gönderim başlamaz; uçuştakiler tamamlanır, kalanlar `cancelled` | B ("gönderim sürecini yöneten"), Y18 | ◆ | Bonus | açık |
| R57 | NF | Tarayıcı tabanlı E2E | Playwright ile örnek brief'ten `completed`'a tek senaryo (ör. `make e2e`) | B §Test ("FE–BE akışı") | ◆ | Bonus | tamam |
| R58 | F | Teslim raporu simülasyonu | Mock provider webhook ile `delivered/undelivered` bildirir; dashboard "teslim edildi" sayısını gösterir | B ("sonuçların canlı takibi"), Y19 | ◆ | Bonus | açık |
| R59 | NF | LLM değerlendirme seti | 15–20 golden brief + beklenen kural; mock ile CI'da koşar, key varsa gerçek modelle doğruluk oranı raporlanır (ör. `make eval`) | T (C §Değerlendirme: LLM %25; B §Kısıtlar) | | Bonus | açık |
| R60 | F | Rol bazlı yetki | Giriş + hazırlayan/onaylayan rolleri; oluşturan kendi kampanyasını onaylayamaz (dört göz) | B ("kullanıcı izinleri"nin alternatif okuması), Y1 | ◆ | Bonus | açık |

## 2. Yalnızca beklentilerde olanlar

- **◆ Tamamen B'den gelenler:** R12 (AI içerik doğruluğu), R26 (LLM API hatalarına dayanıklılık), R30 (AI çıktısının güvenli işlenmesi), R31 (kanonik değerler), R33 (eşzamanlılık ve tekrar eden istekler), R35 (çökme/yeniden başlatma), R36 (güvenlik; C yalnızca key'in `.env`'de tutulmasını söylüyor), R37 (ölçeklenebilirlik), R41 (dil kuralları), R45 (olumsuz senaryo testleri), R48 (AI araç yönergeleri), R49 (dokümandaki komutların çalışması); bonus adayları R56–R58, R60.
- **◐ C'de var, B genişletiyor:** R2c (`unmapped`), R7f (ton talimatının prompt'a taşınması), R9e (abonelikten çıkma satırını sistem ekler), R14c (kuyruk kalıcılığı), R16d (çift gönder isteği), R20d (yeniden bağlanma), R28b–g (key yokluğu kısıtından), R29 (key'siz demo), R39 (FE dayanıklılığı, yarım özellik yok), R40 (modülerlik), R42 (ek müdahalesiz ve `.env`'siz kurulum), R43, R44 (uçtan uca akışın otomatik testi), R46 (bilinen sınırlamalar, geliştirme fırsatları), R47 (alternatifler ve trade-off), R50c–d (diğer AI araçları, şifre temizliği), R61 (Go seçimi).
- Örnek verdiğiniz başlıkların karşılıkları: tekrar eden istekler → R33, R16d, R39b; eşzamanlılık → R33; olumsuz senaryo testleri → R45; ek müdahalesiz kurulum → R42; dokümandaki komutların çalışması → R49.

## 3. Çelişki kontrolü

**Sonuç: C ile B arasında doğrudan çelişki yok.** B, C'nin hiçbir maddesini geçersiz kılmıyor; yalnızca genişletiyor ya da kısıt ekliyor. Bu yüzden soru sormadım. Bilinçli yönetilmesi gereken gerilimler:

1. **C ↔ B kısıtı:** C, gerçek Claude ile çalışan bir uygulama bekliyor (`ANTHROPIC_API_KEY`); key olmadığından gerçek yol canlı doğrulanamaz. Yönetim: R28e–f, README'de açık sınırlama, Risk 1.
2. **C ↔ B:** "Tek komutla kurulum" ve key'in `.env`'den okunması, "ek müdahale olmadan kurulum" ile birlikte, `.env` yokken de çalışmayı gerektirir (mock'a düşer); key isteyen değerlendirici yalnızca `.env` ekler. (R42a, Y21)
3. **C'nin kendi içinde:** "Retry" ile "aynı mesaj iki kez gitmez", sağlayıcının mesajı kabul edip yanıtın kaybolduğu (zaman aşımı) anda çatışır. (Y9, Risk 2)
4. **C'nin kendi içinde:** "stream edilerek akar" ile "çıktı JSON olmalı ve backend'de kontrol edilmeli": akan metin henüz doğrulanmamıştır. (Y12)
5. **Terim çakışması:** B'deki "kullanıcı izinleri" C'deki "izni olmayan kullanıcı" ile aynı şey mi (alıcı izni), yoksa uygulama yetkilendirmesi mi? (Y1)
6. **C'nin kendi içinde:** "Son kararı insan verir" ile sert kurallar (160/80, izin) çatışabilir: insan yumuşak uyarıları gerekçeyle geçebilir, sert kuralları geçemez (R13g).
7. Çelişki değil, notlar: B'nin "arayüz metinleri Türkçe" kuralı C'nin "kullanıcının diline göre içerik" bonusuyla çatışmaz (biri arayüz, diğeri mesaj içeriği). C claude.ai oturumları için paylaşım linkini kabul ediyor, B export'ları klasörde istiyor: ikisi birlikte (R50a).

## 4. Yoruma açık noktalar

| ID | Nokta | Önerilen varsayım | Alternatif | Etkilenen | Karar |
|---|---|---|---|---|---|
| Y1 | "Kullanıcı izinleri"nin kapsamı | Alıcıların kanal bazlı iletişim izni. C'nin dilinde "kullanıcı" alıcıdır ("izni olmayan kullanıcı", "birkaç bin kullanıcılık seed"), uygulamayı kullanan "pazarlamacı"dır. Uygulama girişi/RBAC MVP dışı, README'de sınırlama; onay kaydında sabit demo kullanıcı | Giriş + hazırlayan/onaylayan rolleri + dört göz kuralı MVP'de (R60) | R6, R13, R36, R60 | Kabul (öneri) |
| Y2 | Örnek brief: "son 30 günde sepetine ürün ekleyip alışveriş yapmayan" | Son 30 günde ≥ 1 sepete ekleme VE son 30 günde 0 satın alma (iki koşul aynı pencerede; en düz okuma) | Terk edilmiş sepet: son sepete eklemeden *sonra* satın alma yok (olay sırası gerekir, DSL karmaşıklaşır) | R2, R3, R19 | Kabul (öneri) |
| Y3 | Segment kuralının ifade gücü | Düz VE listesi; alan içi VEYA `in` operatörüyle; özyinelemeli VE/VEYA ağacı yok. Gerekçe: Claude structured outputs özyinelemeli şemayı desteklemiyor; doğrulama ve insan-okunur gösterim basitleşir | Sabit derinlikte (en fazla 2 seviye) VE/VEYA grupları, özyinelemesiz şemayla | R2, R3, R5 | Kabul (öneri) |
| Y4 | Karakter limiti nasıl sayılır, kişiselleştirmeye nasıl uygulanır | Birim: Unicode karakter (kod noktası), case'teki "karakter"in birebir karşılığı; GSM-7/UCS-2 ve parça sayısı yalnızca bilgi (Türkçe ş/ğ/ı içeren SMS gerçek operatörde UCS-2'ye düşer → parça başına 70 karakter; README'de not). Kişiselleştirme: limit render edilmiş metne uygulanır; onayda şablon hedef kitledeki en uzun değerle render edilerek kontrol edilir; gönderimde yine aşan alıcı için değişkenin geri dönüş metni kullanılır, o da aşarsa mesaj `failed` (neden: limit) | Birim: GSM-7'de 160 / UCS-2'de 70 (gerçekçi ama case metninden sapar). Kişiselleştirme: yalnızca şablon üzerinde, yer tutucular hariç sayım | R8, R9, R10 | Kabul (öneri) |
| Y5 | "Kaç kişiye gideceği" ve kitlenin dondurulma anı | Segment eşleşmesi, kanal bazında erişilebilir sayı ve hariç tutulanlar gösterilir; kitle gönderim başlarken anlık görüntüye alınır; onay ile gönderim arasında değişirse dashboard gerçek sayıyı gösterir | Tek toplam sayı; ya da kitleyi onay anında dondurmak | R4, R14 | Kabul (öneri) |
| Y6 | Kanal seçimi | Varsayılan iki kanal; LLM brief'ten kanal tercihini çıkarabilir ("SMS ile…"), pazarlamacı kanalları açıp kapatabilir; iki kanala da izinli alıcı her kanaldan birer mesaj alır | Kişi başına tek mesaj, kanal önceliğiyle (ör. SMS izni yoksa e-posta) | R4, R6, R16 | Kabul (öneri) |
| Y7 | "Gerekirse düzenler"in kapsamı | İçerik serbestçe düzenlenir; segmentte brief'i düzenleyip yeniden üretme + mevcut koşulların değerlerini (şehir, gün sayısı vb.) formla düzeltme; koşul ekleme/silme yok. Gerekçe: "son karar insanın" kitleyi de kapsar; düz DSL (Y3) ile ucuz | Yalnızca yeniden üretme (daha ucuz) ya da koşul ekleme/silme dahil tam form (daha pahalı) | R5, R11 | Kabul (öneri) |
| Y8 | Tekilliğin kapsamı ("aynı mesaj") | (kampanya, alıcı, kanal) başına en fazla bir mesaj + aynı kampanya ve kanalda aynı normalize adrese tek mesaj; kampanyalar arası tekillik ya da frekans sınırı yok | İçerik özetine göre tekillik (aynı metin başka kampanyada da gitmez) ya da kampanyalar arası frekans sınırı | R16, R19 | Kabul (öneri) |
| Y9 | Belirsiz sonuç (zaman aşımı) ve retry | Her mesaja sabit idempotency anahtarı; mock provider bu anahtara göre tekilleştirir → zaman aşımından sonra güvenli retry. Idempotency desteklemeyen sağlayıcı için davranış DECISIONS.md'de | At-most-once: zaman aşımında retry yok; mesaj `unknown` olur, mutabakatla netleşir | R16, R17, R18 | Kabul (öneri) |
| Y10 | 100 msg/sn nasıl ölçülür, kapsamı ne | Kayan 1 sn pencere; retry'lar dahil tüm sağlayıcı çağrıları; tüm kampanyalar ve worker örnekleri için ortak (kanal = sağlayıcı hesabı); kampanyalar arası sıra FIFO | Takvim saniyesi kovaları; kampanya başına ya da worker başına limit | R15, R37 | Kabul (öneri) |
| Y11 | 429 davranışı | 429 alan mesaj `Retry-After` sonrasına ertelenir (mesaj bazlı); kanal hızı 100/sn'de kalır; uyarlamalı yavaşlama Bonus | 429'da tüm kanalı `Retry-After` süresince durdurmak (rastgele 429'larda verimi çökertebilir) | R15, R17 | Kabul (öneri) |
| Y12 | Stream ile JSON doğrulama birlikte nasıl | İçerik üretimi de JSON döner; backend akan JSON'u artımlı ayrıştırıp alan bazlı parçaları (SMS, konu, gövde) UI'a akıtır; akış bitince tam nesne doğrulanır; yalnızca doğrulanmış sonuç kaydedilir. Segment adımı stream'siz | Önce serbest metin stream, ardından ayrı bir yapılandırma çağrısı (2 çağrı; maliyet ve gecikme ×2) | R7, R24 | Kabul (öneri) |
| Y13 | Üretim sürerken istemci ayrılırsa | Üretim isteğe bağlıdır: istemci koparsa çağrı iptal edilir, kampanya önceki tutarlı durumunda kalır, kullanıcı yeniden üretir | Üretim arka plan işi olarak sürer, sonuç kaydedilir, UI dönünce gösterilir | R7, R26 | Kabul (öneri) |
| Y14 | E-posta gövdesinin biçimi | Düz metin (paragraflar) + isteğe bağlı CTA metni; UI'da metin olarak gösterilir → XSS yüzeyi yok | Sınırlı HTML: sunucuda sanitize edilir, sandbox iframe'de önizlenir | R9, R30 | Kabul (öneri) |
| Y15 | Kişiselleştirme değişken seti, yazımı ve boş değer | `first_name`, `last_name`, `city`; boşluklu yazım (`{{ first_name }}`) kabul edilip kanonik biçime çevrilir, yakın ama yanlış ad (`{{firstname}}`) hata verir; boş değerde değişken başına sabit geri dönüş metni (ör. `first_name` → "Değerli Müşterimiz"); şablonda satır içi varsayılan sözdizimi yok | Yalnızca birebir yazım; şablonda satır içi varsayılan değer sözdizimi | R10 | Kabul (öneri) |
| Y16 | Brief'te olmayan kupon kodu, bağlantı, rakam, tarih ya da son gün | LLM uydurmaz (prompt talimatı + R12 kontrolleri); CTA bağlantısı pazarlamacının gireceği isteğe bağlı kampanya alanıdır | LLM önerebilir, pazarlamacı onayda karar verir | R12 | Kabul (öneri) |
| Y17 | Onay ve gönderim: tek adım mı, iki adım mı | İki eylem: "Onayla" (kilitler) → "Gönder" (onay penceresinde kanal bazında alıcı sayısı); zamanlanmış gönderim bonusuna doğal oturur | Tek "Onayla ve gönder" + onay diyaloğu | R13, R14, R52 | Kabul (öneri) |
| Y18 | "Gönderim sürecini yöneten": iptal/duraklatma gerekli mi | MVP'de yok (C'de geçmiyor); veri modeli izin verecek şekilde tasarlanır; iptal Bonus | İptal MVP'de | R56 | Kabul (öneri) |
| Y19 | "Sonuçların canlı takibi": hangi sonuçlar | Gönderim durumları (kuyrukta / gönderildi / başarısız / atlandı / retry) ve sağlayıcı kabulü; teslim (delivered) ve etkileşim (açılma/tıklama) yok | Mock provider'dan teslim raporu webhook'u | R20, R58 | Kabul (öneri) |
| Y20 | "Metrics" ne demek | Prometheus formatında `/metrics` (operasyonel) + dashboard'da kampanya istatistikleri (iş); Prometheus/Grafana konteyneri yok | Yalnızca JSON istatistik endpoint'i; ya da Grafana dahil gözlem yığını | R22 | Kabul (öneri) |
| Y21 | Key varken hangi LLM kullanılır | `LLM_PROVIDER=auto`: key varsa Claude, yoksa mock; `mock` ile zorlanabilir; testler her zaman mock | Key olsa bile varsayılan mock, Claude için açık bayrak | R27, R28 | Kabul (öneri) |
| Y22 | `make test`'in ön koşulu | Yalnızca Docker + make: testler konteynerde, geçici DB ile koşar; tarayıcı E2E ayrı hedef (R57) | Ana makinede Go/Node kurulu varsayımı (hızlı geliştirme döngüsü, değerlendiriciye ek kurulum) | R43, R57 | Kabul (öneri) |
| Y23 | Zaman penceresi ve saat dilimi | "Son N gün" = şimdi − N × 24 saat (UTC zaman damgaları), kitlenin dondurulduğu anda hesaplanır; arayüzde Europe/Istanbul | Europe/Istanbul takvim günü sınırları | R2, R3, R19 | Kabul (öneri) |
| Y24 | Hata mesajlarının dili ve üretildiği yer | API: sabit makine kodu (`SMS_TOO_LONG`) + parametreler + İngilizce geliştirici mesajı; Türkçe metni frontend üretir → "kod/log İngilizce, arayüz Türkçe" kuralı korunur | Backend doğrudan Türkçe kullanıcı mesajı döner | R41 | Kabul (öneri) |
| Y25 | Ticari SMS ret metni (İYS, "RET yazıp gönderin") 160'a dahil mi | Yasal süreç kapsam dışı; ama yapılandırılabilir sabit SMS altbilgisi (varsayılan boş) desteklenir ve 160 sayımına dahil edilir. Review'da beklenen bir soru | Hiç ele alınmaz, yalnızca README'de not | R8, R46 | Kabul (öneri) |

## 5. Kapsam (kabul edildi)

Ağırlıklara göre MVP eşlemesi:

| Kriter | Ağırlık | MVP'de karşılayan | Yorum |
|---|---|---|---|
| LLM entegrasyonu | %25 | R2, R3, R7–R10, R12, R24–R32 | En yüksek ağırlık; doğrulama katmanı derin tutulmalı. Canlı doğrulama olmadığı için sözleşme testi (R28e) şart |
| Mimari ve kararlar | %20 | R34, R37a, R40, R47, R61 | Gereksiz bileşen yok; her kararın gerekçesi DECISIONS.md'de |
| Backend güvenilirliği | %20 | R6, R14–R18, R33, R35, R36 | Değerlendiricinin ilk kurcalayacağı yer: çift tıklama, sağlayıcı hataları, çökme |
| Frontend | %20 | R1, R4, R5, R7, R8d, R11, R13, R20, R39 | Stream deneyimi, sayaçlar, canlı dashboard, hata durumları |
| Test ve kod kalitesi | %15 | R27, R40, R43–R45, R49 | Olumsuz senaryolar; "çalıştığı nasıl doğrulandı" |

- **MVP:** R1–R51 ve R61 (satırlarda "Bonus" diye ayrılan alt maddeler hariç).
- **Bonus sırası:**
  1. R55 CI: düşük maliyetli; "testler çalıştırılabilir" ve "dokümandaki komutlar çalışır" (R49) beklentilerini otomatik kanıtlar.
  2. R54 Dil bazlı içerik: LLM ağırlıklı (%25); varyant altyapısı R53'ü de ucuzlatır; mock ile uçtan uca gösterilebilir.
  3. R56 İptal ve R52 Zamanlanmış gönderim: backend güvenilirliği; durum makinesine doğal eklemeler.
  4. R59 Değerlendirme seti: key'i olan değerlendirici için LLM doğruluğunu ölçülebilir kılar.
  5. R53 A/B: etkileşim verisi olmadan kazanan seçilemez; yarım kalma riski yüksek.
  6. Diğerleri: R57, R58, R60, R37b–c, R32d, R36g, R8e.
- **Bonus kuralı:** Bir bonus ancak uçtan uca tamamlanıp testleriyle birlikte eklenir; yarım kalan bonus arayüzde görünmez (R39f).
- **Kapsam dışı (README'de yazılacak):** gerçek SMS/e-posta sağlayıcı entegrasyonu; teslim ve etkileşim takibi (açılma, tıklama, dönüşüm; R58 hariç); tam kimlik doğrulama, SSO, çok kiracılık (Y1); yasal uyum süreçleri (İYS kaydı, KVKK süreçleri, ticari SMS ret metni, sessiz saatler); kampanyalar arası frekans sınırı; zengin HTML e-posta editörü ve şablon kütüphanesi; çok parçalı SMS; gerçek modelle canlı doğrulama ve ton/kalite değerlendirmesi (R28f ve R59 ile key'i olan değerlendiriciye bırakılır); üretim dağıtımı (Kubernetes, TLS, gizli bilgi yöneticisi) ve Prometheus/Grafana yığını; arayüzün çok dilli olması; Windows'ta yerel `make` (WSL2 önerilir).

## 6. En riskli üç gereksinim

1. **Canlı doğrulanamayan gerçek Claude entegrasyonu; stream ve yapılandırılmış çıktı birlikte (R7, R24–R28).**
   - Neden: En yüksek ağırlık (%25) ve en yüksek belirsizlik: diğer riskler yerelde test edilebilir, bu yol edilemez. Değerlendirici kendi key'iyle deneyebilir; mock'ta geçen yol gerçek API'de kırılabilir. Güncel claude-api referansından somut örnekler (2026-11): structured outputs `minLength`/`maxLength`, `minimum`/`maximum` ve özyinelemeli şemaları desteklemiyor, yani 160/80 sınırları API şemasına konamaz; Python/TS SDK'ları desteklenmeyen kısıtları şemadan kendiliğinden ayıklıyor, Go için böyle bir davranış belgelenmemiş; referansın Go bölümünde structured outputs örneği de yok; kod fazında SDK deposundan doğrulanacak (D6). Güncel modellerde zorunlu `tool_choice` (`any`/`tool`), `budget_tokens`, assistant prefill ve sampling parametreleri (`temperature` vb.) 400 döndürüyor. `refusal` HTTP 200 ile gelir ve şemaya uymayabilir. Referansın varsayılan modeli `claude-opus-5-5`'te düşünme kapatılamıyor (yalnızca effort ile ayarlanıyor), bu yüzden ilk metin parçası gecikebilir; yeni şemanın ilk derlemesi de ek gecikme getirir. Akan JSON'un artımlı ayrıştırılması hataya açık; prompt kalitesi mock ile ölçülemiyor.
   - Azaltma: Resmî Go SDK; mock'un gerçek API'nin wire format'ını (SSE olayları dahil) üretmesi; sözleşme ve golden request testleri (R28e); uzunluk ve iş kuralı kontrollerinin her zaman backend'de olması; `refusal` / `max_tokens` dallarının test edilmesi; model ve parametrelerin env'de olması; key ile tek komutluk smoke test (R28f) ve README'de açık sınırlama. İsteğe bağlı: teslim öncesi düşük bakiyeli bir key ile tek seferlik canlı deneme (sizin kararınız).
2. **Gönderim garantileri: tekillik + retry + hız sınırı + çökme (R14–R17, R33, R35).**
   - Neden: C'nin iki isteği ("retry" ve "iki kez gitmez") sağlayıcının kabul edip yanıtın kaybolduğu anda doğrudan çatışır (Y9). Retry'lar 100/sn bütçesini yeni gönderimlerle paylaşır. Çoklu worker'da hem limit hem tekillik dağıtık probleme dönüşür. Bu hatalar ancak hata enjeksiyonu ve zaman kontrolüyle deterministik test edilebilir. Backend güvenilirliği %20; değerlendiricinin yeniden başlatarak, ölçekleyerek ya da çift tıklayarak en kolay kırabileceği alan.
   - Azaltma: DB tekil kısıtları + sabit idempotency anahtarı + sağlayıcıda tekilleştirme; lease ile iş alma; tohumlu deterministik mock; sahte saatli limitleyici testleri + gerçek zamanlı bir entegrasyon testi; çökme testi (R35c).
3. **Doğal dilden doğru ve güvenli segment, izin dahil (R2–R6, R19, R31).**
   - Neden: Brief'in anlamı yoruma açık (Y2); örnek brief bile zaman pencereli, olumsuzlanmış olay koşulları gerektiriyor. LLM makul görünen ama yanlış kural üretebilir: yanlış alan, yanlış pencere, şehir yazımı; eşlenemeyen bir kriterin sessizce düşmesi kitleyi genişletir. Türkçe İ/ı büyük/küçük harf dönüşümü dile bağlıdır; seed tarihleri pencerenin dışına kayarsa kitle boşalır. DSL'in ifade gücü ile güvenlik ve structured outputs uyumu arasında denge gerekir (Y3). Gösterilen sayı ile gönderilen sayının tutarlılığı ve izin filtresinin LLM'den bağımsız uygulanması zorunlu; izin ihlali gerçek dünyada en ağır zarardır (İYS).
   - Azaltma: Küçük, tipli, beyaz listeli, özyinelemesiz DSL; kanonik değer listeleri; boş kural yasağı + kapsama uyarısı; `unmapped` alanı; insan-okunur gösterim; golden brief testleri; parametreli SQL.

**Kapı riski** (ilk üçün dışında ama hepsini etkiler): R42 tek komut kurulum. Değerlendiricinin makinesinde başarısız olursa geri kalan hiçbir şey görülmez (port çakışması, ARM/x86 imajları, Compose sürümü, `.env` yokluğu, servis başlatma sırası). Azaltma: sabitlenmiş imaj sürümleri, çok mimarili imajlar, healthcheck'e bağlı başlatma sırası, env ile port değiştirme, CI'da temiz ortam smoke test'i (R55).

**Yakın aday:** SSE'nin compose'taki ters proxy tarafından tamponlanması (R7e). Doğrudan backend'e bağlanınca akan stream, değerlendiricinin açtığı adreste tek parça gelebilir (Frontend %20).

## 7. Bağımsız çapraz kontrolün sonucu

**Birinci kontrol (matris yazılırken).** Ayrı bir ajan aynı kaynaklardan, bu matrisi görmeden gereksinim çıkardı. Karşılaştırma:
- **Örtüşen:** C ile B arasında doğrudan çelişki olmadığı; en riskli üç alan (sıralama farklıydı); yoruma açık noktaların çoğu ve önerilen varsayımlar.
- **Ajandan alınıp eklenenler:** R5a (insan-okunur metin LLM açıklamasından değil, doğrulanmış kuraldan üretilir), R7e (SSE'nin ters proxy'de tamponlanmaması), R8b (somut test vektörleri), R10e/g (40 karakterlik ad; mesajda `{{`, `<no value>`, `null` olmaması), R11b (UI atlanarak API'ye gönderim), R12c ve R13g (yumuşak uyarılar açık kabul ister, sert kurallar geçilemez), R15b (eşzamanlı 2 kampanya), R17g (head-of-line blocking yok), R19c (seed'den haftalar sonra), R26a–d (boşta kalma zaman aşımı, `refusal`/`max_tokens` politikası, mock'a sessizce geçmeme, SDK retry'larıyla çarpılmama), R28e (golden request testi), R35e–f (DB kesintisinden toparlanma, %100 sağlayıcı hatasında döngüye girmeme), R39f (yarım özellik yok), R42a (arm64/amd64), R49d (`.env.example` ile kodun eşleşmesi), Y25 (SMS ret metni), Ek B (review soruları).
- **Benim değerlendirmemle değişenler:** Risk sıralaması (canlı doğrulanamayan LLM yolu 1. sıraya alındı: diğer riskler yerelde test edilebilir, bu edilemez); R29d (demo için seçilebilir hata senaryoları) Bonus'tan MVP'ye alındı.
- **Kısmen alınan:** Ajan "düzenler" kapsamında kitlenin tam düzenlenmesini önerdi; ben mevcut koşul değerlerini formla düzeltmeyle sınırladım (Y7). Ajan uyarılarda onayın engellenmesini önerdi; ben açık kabul şartıyla sınırladım (R12c).
- **Alınmayan:** 20 ardışık `make test` koşusu (süre maliyeti yüksek; 3 koşu + tohumlu hata enjeksiyonu yeterli).

**İkinci kontrol (2026-11-28).** Ajana yalnızca case-brief §1–§3 verildi; matrise atıf içeren üst not ve §4 verilmedi. Ajan hiç araç kullanmadı. 72 gereksinim (A1–A72) ve 10 yorum noktası çıkardı: 56 + 7 tam, 11 + 1 kısmen, 2 yok, 3 + 2 bilinçli farklı karar.
- **Eklenenler:** R61 (teknoloji kısıtları; A66), R3f (yalnızca göreli süre, sabit saatli test; A6), R4b (elle yazılmış referans SQL ile golden test; A5), R4e (kitle 0 iken onay da engelli; A11), R6e ve R19e (boş ya da bilinmeyen izin = izinsiz; A9), R12d (brief'teki teklif içerikte yoksa uyarı; A14), R14d (yalnızca mock provider'a gönderim; A34), R28d (frontend derleme çıktısında key taraması; A47), R29e (mock tanımadığı brief'i açıkça söyler; ajanın 1. yorum noktası), R44 (provider kaydında limit kontrolü; A18), R46 (mock/gerçek mod seçimi, adı geçen bileşenler kodda; A57), R52 (±5 sn, yeniden başlatma, geçmiş tarih; A69).
- **Kullanıcı kararıyla eklenmeyenler:** A61 (başka AI aracı kullanılmadıysa bunun da yazılması), A63 (AI çıktısının nasıl doğrulandığının faz başına kayda geçirilmesi).
- **Bilinçli farklı kalanlar:** A12 (eşlenemeyen kriterde hata yerine uyarı + açık kabul; R2c, R13g), A33 (429'da kanalı yavaşlatmak yerine mesaj bazlı erteleme; Y11), A55 (arayüz üzerinden uçtan uca test MVP değil, R57 bonus; Y22), ajanın 5. yorum noktası (kitleyi onayda dondurmak; bizde gönderim başında, Y5) ve 6. yorum noktası (sepet terki okuması; düz DSL, Y3).

## 8. Faz kapanışları

Her faz kapanışında Durum sütunu güncellenir; değişikliklerin kanıtı burada yazılır.

### Faz 1 — Gereksinim analizi (2026-11-28, tag `faz-1`)

**Yapılanlar**

```

### Araç çağrısı: Bash

```
{
 "command": "grep -n \"Faz 5\\|Faz 6\\|sonra\\|eklenecek\\|yazılacak\\|yapılacak\\|edilecek\\|olacak\\|ileride\\|kalacak\\|bakılacak\\|ölçülecek\\|Bekliyor\\|bekliyor\" docs/requirements.md | awk -F: '$1<=260' | cut -c1-400",
 "description": "Find future-tense statements in §1-§7"
}
```

#### Araç sonucu

```
33:| R3 | F | Segment kuralı backend'de doğrulanır; LLM çıktısı SQL olarak çalıştırılmaz | (a) Beyaz liste dışı alan/operatör, tip uyuşmazlığı ya da aralık dışı değer (ör. gün 1–365 dışı) → `SEGMENT_INVALID` + alan bazlı hata listesi; sorgu hiç çalışmaz; (b) SQL yalnızca doğrulanmış kuraldan, parametreli sorguyla kurulur: `'; DROP TABLE users;--` gibi de�
34:| R4 | F | Arayüz kaç kişiye gideceğini gösterir | (a) Segment eşleşmesi, kanal bazında erişilebilir sayı (izinli + geçerli iletişim bilgisi, adres tekilleştirmesi sonrası) ve hariç tutulanlar (neden kırılımıyla) gösterilir; (b) gösterilen sayılar aynı kural için doğrudan SQL COUNT ile birebir eşit (entegrasyon testi); ayrıca örnek brief'in sayısı elle yazılmış 
44:| R9 | F | E-posta konusu en fazla **80** karakter; gövde sınırlı | (a) Konu 1–80 karakter (aynı sayım kuralı, render sonrası); (b) gövde boş olamaz ve ≤ 5.000 karakter; (c) gövde biçimi Y14'e göre; (d) ihlalde 422 + alan bazlı hata; (e) ◆ abonelikten çıkma satırını LLM üretmez: sistem, render sırasında gövdenin sonuna sabit Türkçe şablonla ekler (bağlantı biç
45:| R10 | F | `{{first_name}}` gibi kişiselleştirme değişkenleri desteklenir | (a) Beyaz listedeki değişkenler desteklenir (Y15); (b) liste dışı (`{{phone}}`) ya da bozuk sözdizimli (`{{first_name}`) değişken doğrulamada hata verir; (c) render tek geçişlidir: alıcı verisindeki `{{…}}` yeniden yorumlanmaz; (d) boş değerde tanımlı geri dönüş metni kullanılır; (e) render 
48:| R13 | F | İnsan onayı olmadan gönderim yok; onay sürümü kilitler | (a) Yalnızca geçerli segment ve geçerli içerikle `approved` durumuna geçilir; (b) onay, kural ve içerik sürümünü kilitler (içerik özeti/hash saklanır); onaydan sonra düzenleme onayı düşürür (yeniden onay gerekir), gönderim başladıktan sonra düzenleme 409; (c) onaysız kampanyada gönderim isteği 4
56:| R16 | F | Aynı kişiye aynı mesaj iki kez gitmez | (a) (kampanya, alıcı, kanal) için DB tekil kısıtı; aynı kampanya ve kanalda aynı normalize adrese tek mesaj (Y8); (b) her mesaj sabit bir idempotency anahtarıyla gönderilir; aynı iş N kez yeniden işlense de sağlayıcı kabul kaydında 1 kez görünür (Y9); (c) hata enjeksiyonlu (5xx, 429, kabul-sonrası zaman aşımı) ve ç�
57:| R17 | F | Retry stratejisi | (a) Geçici hatalar (5xx, 429, zaman aşımı, bağlantı hatası) üstel geri çekilme + ±%20 jitter ile yeniden denenir (öneri: taban 2 sn, ×2, tavan 60 sn, en fazla 6 deneme → yaklaşık 50–75 sn'lik ufuk); (b) 429'da `Retry-After` dolmadan yeniden denenmez (Y11); ilk denemeden itibaren toplam bekleme 5 dk'yı aşacaksa mesaj `failed(exhausted)` olur (D4
58:| R18 | F | Mock SMS/e-posta provider gerçek bir servisi taklit eder; hata, gecikme ve 429 döndürür | (a) Compose'ta ayrı servis; (b) env ile yapılandırılır: 5xx oranı, gecikme aralığı, 429 oranı (`Retry-After` ile), kabul-sonrası zaman aşımı oranı, kendi hız sınırı; (c) sabit tohumla deterministik mod: testler tekrarlanabilir; (d) idempotency anahtarına göre tekilleşt
59:| R19 | F | Birkaç bin kullanıcılık sahte seed | (a) ≥ 5.000 kullanıcı; alanlar: ad, soyad, e-posta, telefon (E.164), şehir, dil, kanal izinleri (SMS/e-posta), zaman damgalı alışveriş geçmişi (sepete ekleme ve satın alma olayları); (b) deterministik (sabit tohum) ve idempotent (ikinci `up` kopya üretmez); (c) zaman damgaları seed anına göre göreli: proje hangi gün çalı�
65:| R20 | F | Dashboard gönderim durumunu canlı gösterir | (a) Kampanya ve kanal bazında: toplam, kuyrukta, gönderiliyor, gönderildi, başarısız, atlandı, yeniden denenecek; ilerleme ve anlık hız (msg/sn); (b) sayfa yenilemeden güncellenir, durum değişikliği UI'a ≤ 2 sn içinde yansır; (c) her an gönderildi + başarısız + atlandı + bekleyen = toplam; (d) ◆ bağlantı kopar
66:| R21 | F | Canlı gönderim durumu endpoint'i | (a) Kampanya durum/istatistik JSON endpoint'i; (b) canlı akış endpoint'i (SSE, D7): bağlanan istemci önce güncel anlık görüntüyü, sonra değişiklikleri alır; (c) olmayan kampanya → 404; (d) endpoint'ler örnek istek/yanıtla dokümante (`docs/api.md` ya da OpenAPI) | C §Takip; (b–d) T | | MVP | tamam |
67:| R22 | F | Metrics endpoint'i | (a) `GET /metrics` Prometheus metin formatında 200 (API ve worker için); (b) en az: kanal × durum gönderim sayaçları, sağlayıcı yanıt kodu sayaçları, retry sayacı, kuyruk derinliği, LLM çağrı sayısı / gecikme / doğrulama hatası; (c) test kampanyası sonrası sayaçlar DB sayılarıyla eşleşir (Y20) | C §Takip; (b, c) T | | MVP | tamam |
75:| R25 | F | Geçersiz çıktıda kontrollü onarım | (a) Doğrulama hatasında hatalar modele geri beslenerek en fazla 2 yeniden deneme; (b) mock "önce geçersiz, sonra geçerli" → başarı, deneme sayısı kayıtlı; (c) "hep geçersiz" → 3. denemeden sonra `LLM_OUTPUT_INVALID`; kampanya tutarlı durumda, UI'da Türkçe hata, "Tekrar dene" ve içeriği elle yazma yolu | C §AI ("çıktı
90:| R35 | NF | Çökme, yeniden başlatma ve graceful shutdown | (a) SIGTERM'de worker yeni iş almaz, uçuştaki işleri ≤ 10 sn içinde bitirir ya da serbest bırakır; (b) `kill -9` sonrası "gönderiliyor"da takılan mesajlar lease süresi (öneri 30 sn) dolunca geri alınır; (c) 2.000 mesajlık gönderimin ortasında worker öldürülüp yeniden başlatılır → kayıp 0, yineleme 0; (d)
143:1. **C ↔ B kısıtı:** C, gerçek Claude ile çalışan bir uygulama bekliyor (`ANTHROPIC_API_KEY`); key olmadığından gerçek yol canlı doğrulanamaz. Yönetim: R28e–f, README'de açık sınırlama, Risk 1.
156:| Y2 | Örnek brief: "son 30 günde sepetine ürün ekleyip alışveriş yapmayan" | Son 30 günde ≥ 1 sepete ekleme VE son 30 günde 0 satın alma (iki koşul aynı pencerede; en düz okuma) | Terk edilmiş sepet: son sepete eklemeden *sonra* satın alma yok (olay sırası gerekir, DSL karmaşıklaşır) | R2, R3, R19 | Kabul (öneri) |
163:| Y9 | Belirsiz sonuç (zaman aşımı) ve retry | Her mesaja sabit idempotency anahtarı; mock provider bu anahtara göre tekilleştirir → zaman aşımından sonra güvenli retry. Idempotency desteklemeyen sağlayıcı için davranış DECISIONS.md'de | At-most-once: zaman aşımında retry yok; mesaj `unknown` olur, mutabakatla netleşir | R16, R17, R18 | Kabul (öneri) |
165:| Y11 | 429 davranışı | 429 alan mesaj `Retry-After` sonrasına ertelenir (mesaj bazlı); kanal hızı 100/sn'de kalır; uyarlamalı yavaşlama Bonus | 429'da tüm kanalı `Retry-After` süresince durdurmak (rastgele 429'larda verimi çökertebilir) | R15, R17 | Kabul (öneri) |
202:- **Kapsam dışı (README'de yazılacak):** gerçek SMS/e-posta sağlayıcı entegrasyonu; teslim ve etkileşim takibi (açılma, tıklama, dönüşüm; R58 hariç); tam kimlik doğrulama, SSO, çok kiracılık (Y1); yasal uyum süreçleri (İYS kaydı, KVKK süreçleri, ticari SMS ret metni, sessiz saatler); kampanyalar arası frekans sınırı; zengin HTML e-posta editörü ve şablon küt�
224:- **Ajandan alınıp eklenenler:** R5a (insan-okunur metin LLM açıklamasından değil, doğrulanmış kuraldan üretilir), R7e (SSE'nin ters proxy'de tamponlanmaması), R8b (somut test vektörleri), R10e/g (40 karakterlik ad; mesajda `{{`, `<no value>`, `null` olmaması), R11b (UI atlanarak API'ye gönderim), R12c ve R13g (yumuşak uyarılar açık kabul ister, sert kurallar geçilemez), R15
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 95,150p docs/requirements.md | cut -c1-1500",
 "description": "Read requirements lines 95-150"
}
```

#### Araç sonucu

```
| R40 | NF | Modüler yapı ve kod kalitesi | (a) Backend paketleri sorumluluğa göre ayrık, bağımlılık yönü README'de; (b) `make lint` 0 hata (Go ve frontend lint/tip kontrolü); (c) çekirdek paketlerde (segment, şablon/limit, gönderim, LLM ayrıştırma) satır kapsamı ≥ %70 | B §Proje yapısı; C §Değerlendirme (Test ve kod kalitesi %15) | ◐ | MVP | kısmi |
| R41 | NF | Dil kuralları | README, DECISIONS.md, docs/ ve arayüz metinleri Türkçe; kod, kod yorumları, loglar ve commit mesajları İngilizce; API hata yanıtı biçimi Y24'e göre | B §Kısıtlar | ◆ | MVP | kısmi |
| R61 | NF | Teknoloji kısıtları | Frontend Vue.js, backend Go, LLM Claude API; başka backend dili ya da LLM sağlayıcısı yok (doğrulama: backend kodu Go modülünde, frontend Vue projesinde; bağımlılık listelerinde Anthropic SDK'sı dışında LLM SDK'sı yok) | C §Teknoloji, başlık ("LLM Claude API"); ◆ Go seçimi: B §Kısıtlar; §7 | ◐ | MVP | tamam |

### 1.7 Teslimat ve süreç

| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
|---|---|---|---|---|---|---|---|
| R42 | NF | `docker compose up` ile tek komut kurulum, ek müdahale yok | (a) Temiz klonda, `.env` oluşturmadan, yalnızca `docker compose up` ile DB, migration, seed, API, worker, mock provider ve frontend ayağa kalkar; arm64 ve amd64'te; (b) uzun ömürlü servislerin hepsi healthy, migration/seed işi 0 koduyla biter; (c) frontend README'deki adreste açılır, örnek brief ile akış tamamlanır; (d) ikinci `up` seed'i çoğaltmaz; (e) ön koşullar ve asgari sürümler README'de; (f) portlar env ile değiştirilebilir | C §Teslim; ◆ "ek müdahale olmadan" ve `.env`'siz çalışma: B §Test | ◐ | MVP | tamam |
| R43 | NF | `make test` | (a) Tek komut: backend birim ve entegrasyon, frontend birim, API düzeyi uçtan uca testler; (b) ön koşul Y22'ye göre; (c) key tanımsızken geçer; (d) başarı = exit 0, başarısızlık ≠ 0; (e) ardışık 3 koşuda aynı sonuç (kararsız test yok); (f) imajlar hazırken ≤ 5 dk | C §Teslim; B §Test | ◐ | MVP | tamam |
| R44 | NF | Temel akış uçtan uca çalışır ve otomatik test edilir | ◆ Otomatik test: gerçek DB + kuyruk + mock LLM + mock provider ile brief → segment → içerik → onay → gönderim → `completed`; mesaj sayısı = erişilebilir kitle; yinelenen 0; izinsizlere 0; provider kaydındaki her SMS ≤ 160, her konu ≤ 80 karakter. Tarayıcı tabanlı E2E: R57 | C §Giriş ("uçtan uca bir sistem"); ◆ otomatik test: B §Güvenilirlik, §Test | ◐ | MVP | tamam |
| R45 | NF | Olumsuz senaryo testleri | En az: geçersiz LLM çıktısı sınıfları (R24), segment enjeksiyonu (R3), limit aşımı (R8, R9), bilinmeyen değişken (R10), izinsiz alıcı (R6), sağlayıcı 5xx/429/zaman aşımı (R17), çökme (R35), eşzamanlı istek (R33), geçersiz durum geçişi (R34); ayrıca architecture.md §10'daki kayıp ve çift gönderim senaryolarının (S1–S39) her biri en az bir testle karşılanır; test adları senaryoyu anlatır | B §Test ("olumlu ve olumsuz senaryolar birlikte") | ◆ | MVP | tamam |
| R46 | NF | README.md | Kurulum ve ön koşullar, kısa mimari özeti (bileşen şeması), kullanım akışı, test komutları, env tablosu, mock ve gerçek LLM modunun nasıl seçildiği, bilinen sınırlamalar (ör. "gerçek modelle canlı doğrulanmadı"), kapsam dışı bırakılanlar, geliştirme fırsatları; Türkçe; içindeki her komut R49'a göre doğrulanmış; README'de adı geçen her bileşen kodda var | C §Teslim, §Kapsam notu; ◆ sınırlamalar ve geliştirme fırsatları: B §Kapsam | ◐ | MVP | açık |
| R47 | NF | DECISIONS.md | Her önemli karar (teknoloji seçimleri dahil) için bağlam, ≥ 2 alternatif, seçim, gerekçe, trade-off; en az: diller/çatılar, DB, kuyruk, hız sınırlayıcı, tekillik + retry, LLM çıktı stratejisi (yapılandırılmış çıktı + stream), segment DSL, canlı iletim (SSE/WS/polling), mock tasarımı, test stratejisi; Ek B'deki review sorularının her biri yanıtlanmış | C §Teslim; ◆ alternatifler ve trade-off: B §Mimari | ◐ | MVP | açık |
| R48 | NF | AI araç yönergeleri projeye özgü | (a) CLAUDE.md: dizin haritası, çalışan komutlar, dil kuralları, mimari sınırlar, değişiklik tarifleri (ör. yeni segment alanı ya da yeni prompt sürümü ekleme); (b) Faz 3'te kurulacak her hook, skill ve subagent (ve rule) somut bir işi otomatikleştirir (ör. ai-sessions gizli bilgi taraması, commit öncesi lint/test); amacı, tetiklenme koşulu ve nasıl doğrulandığı CLAUDE.md'de yazılı; her biri en az bir kez çalıştırılır ve sonucu kaydedilir | B §Proje yapısı; (b) MVP ve Faz 3: B §Faz 1 kapanış notları | ◆ | MVP ((b): Faz 3) | kısmi |
| R49 | NF | Dokümandaki komutlar gerçekten çalışır | (a) README ve CLAUDE.md'deki komutlar Makefile hedefleri ya da compose komutlarıdır; (b) bir kontrol (ör. `make docs-check` ya da CI adımı) dokümanlarda geçen `make <hedef>` adlarının Makefile'da var olduğunu doğrular; (c) teslimden önce temiz klonda README adımları baştan sona uygulanır, sonuç kaydedilir; (d) `.env.example`, kodun okuduğu env değişkenleriyle birebir eşleşir (test) | B §Proje yapısı | ◆ | MVP | kısmi |
| R50 | NF | ai-sessions/ | (a) Tüm Claude oturumlarının export'ları (Claude Code export'u, claude.ai paylaşım linkleri) `ai-sessions/` altında; (b) `ai-sessions/README.md`: oturum listesi (faz, tarih, araç); (c) ◆ kullanılan diğer AI araçları ve kayıtları belirtilir; (d) ◆ temizlik taraması (ör. `make scrub-check`): API key desenleri, şifre, e-posta, telefon, yerel kullanıcı yolları için 0 eşleşme | C §AI araçları, §Teslim; (c, d) B §AI oturum kayıtları | ◐ | MVP | kısmi |
| R51 | NF | Repo teslimi ve süre | (a) GitHub/GitLab'da değerlendiricinin erişebildiği repo; (b) git geçmişinde gizli bilgi yok (tarama 0 bulgu), `.env` hiç commit edilmemiş; (c) teslim **7 gün** içinde | C §Teslim, başlık | | MVP | kısmi |

### 1.8 Bonus (case'te listelenenler)

| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
|---|---|---|---|---|---|---|---|
| R52 | F | Zamanlanmış gönderim | İleri tarihli gönderim planlanır; zamanı gelince tam bir kez başlar (çoklu replika dahil); zamanı gelmeden iptal edilebilir; saatler Europe/Istanbul gösterilir; planlanan zamandan en fazla ±5 sn sapmayla başlar, yeniden başlatmada kaybolmaz, geçmiş tarih reddedilir | C §Bonus | | Bonus | kısmi |
| R53 | F | A/B varyantları | Kanal başına 2 varyant üretilir, her biri ayrı doğrulanır; kitle deterministik bölünür (aynı alıcı hep aynı varyant, iki kanalda da; bölme kişiye göre md5 ile, yaklaşık yarı yarıya, kolların payı dashboard'da görünür. 2026-12-01'de kullanıcı kararıyla D30'a göre revize edildi; önceki ölçüt "varyant büyüklükleri farkı ≤ %2" idi); dashboard varyant bazında gösterir | C §Bonus | | Bonus | tamam |
| R54 | F | Kullanıcının diline göre içerik | Seed'de dil alanı (tr/en); her dil için varyant üretilir ve ayrı doğrulanır; alıcı kendi dilindeki varyantı alır; desteklenmeyen dil → tr | C §Bonus | | Bonus | tamam |
| R55 | NF | CI pipeline | Her push/PR'da lint + `make test` + compose smoke test (`up` → healthcheck → örnek akış); kırmızı test pipeline'ı kırar; README'de durum rozeti | C §Bonus; B §Test | | Bonus | tamam |

### 1.9 Ek bonus adayları (kaynaklarda yok, önerim)

| ID | Tür | Gereksinim | Kabul kriteri (ölçülebilir) | Kaynak | Bayrak | Öncelik | Durum |
|---|---|---|---|---|---|---|---|
| R56 | F | Kampanya iptali | `sending` durumundaki kampanya iptal edilince ≤ 2 sn içinde yeni gönderim başlamaz; uçuştakiler tamamlanır, kalanlar `cancelled` | B ("gönderim sürecini yöneten"), Y18 | ◆ | Bonus | açık |
| R57 | NF | Tarayıcı tabanlı E2E | Playwright ile örnek brief'ten `completed`'a tek senaryo (ör. `make e2e`) | B §Test ("FE–BE akışı") | ◆ | Bonus | tamam |
| R58 | F | Teslim raporu simülasyonu | Mock provider webhook ile `delivered/undelivered` bildirir; dashboard "teslim edildi" sayısını gösterir | B ("sonuçların canlı takibi"), Y19 | ◆ | Bonus | açık |
| R59 | NF | LLM değerlendirme seti | 15–20 golden brief + beklenen kural; mock ile CI'da koşar, key varsa gerçek modelle doğruluk oranı raporlanır (ör. `make eval`) | T (C §Değerlendirme: LLM %25; B §Kısıtlar) | | Bonus | açık |
| R60 | F | Rol bazlı yetki | Giriş + hazırlayan/onaylayan rolleri; oluşturan kendi kampanyasını onaylayamaz (dört göz) | B ("kullanıcı izinleri"nin alternatif okuması), Y1 | ◆ | Bonus | açık |

## 2. Yalnızca beklentilerde olanlar

- **◆ Tamamen B'den gelenler:** R12 (AI içerik doğruluğu), R26 (LLM API hatalarına dayanıklılık), R30 (AI çıktısının güvenli işlenmesi), R31 (kanonik değerler), R33 (eşzamanlılık ve tekrar eden istekler), R35 (çökme/yeniden başlatma), R36 (güvenlik; C yalnızca key'in `.env`'de tutulmasını söylüyor), R37 (ölçeklenebilirlik), R41 (dil kuralları), R45 (olumsuz senaryo testleri), R48 (AI araç yönergeleri), R49 (dokümandaki komutların çalışması); bonus adayları R56–R58, R60.
- **◐ C'de var, B genişletiyor:** R2c (`unmapped`), R7f (ton talimatının prompt'a taşınması), R9e (abonelikten çıkma satırını sistem ekler), R14c (kuyruk kalıcılığı), R16d (çift gönder isteği), R20d (yeniden bağlanma), R28b–g (key yokluğu kısıtından), R29 (key'siz demo), R39 (FE dayanıklılığı, yarım özellik yok), R40 (modülerlik), R42 (ek müdahalesiz ve `.env`'siz kurulum), R43, R44 (uçtan uca akışın otomatik testi), R46 (bilinen sınırlamalar, geliştirme fırsatları), R47 (alternatifler ve trade-off), R50c–d (diğer AI araçları, şifre temizliği), R61 (Go seçimi).
- Örnek verdiğiniz başlıkların karşılıkları: tekrar eden istekler → R33, R16d, R39b; eşzamanlılık → R33; olumsuz senaryo testleri → R45; ek müdahalesiz kurulum → R42; dokümandaki komutların çalışması → R49.

## 3. Çelişki kontrolü

**Sonuç: C ile B arasında doğrudan çelişki yok.** B, C'nin hiçbir maddesini geçersiz kılmıyor; yalnızca genişletiyor ya da kısıt ekliyor. Bu yüzden soru sormadım. Bilinçli yönetilmesi gereken gerilimler:

1. **C ↔ B kısıtı:** C, gerçek Claude ile çalışan bir uygulama bekliyor (`ANTHROPIC_API_KEY`); key olmadığından gerçek yol canlı doğrulanamaz. Yönetim: R28e–f, README'de açık sınırlama, Risk 1.
2. **C ↔ B:** "Tek komutla kurulum" ve key'in `.env`'den okunması, "ek müdahale olmadan kurulum" ile birlikte, `.env` yokken de çalışmayı gerektirir (mock'a düşer); key isteyen değerlendirici yalnızca `.env` ekler. (R42a, Y21)
3. **C'nin kendi içinde:** "Retry" ile "aynı mesaj iki kez gitmez", sağlayıcının mesajı kabul edip yanıtın kaybolduğu (zaman aşımı) anda çatışır. (Y9, Risk 2)
4. **C'nin kendi içinde:** "stream edilerek akar" ile "çıktı JSON olmalı ve backend'de kontrol edilmeli": akan metin henüz doğrulanmamıştır. (Y12)
5. **Terim çakışması:** B'deki "kullanıcı izinleri" C'deki "izni olmayan kullanıcı" ile aynı şey mi (alıcı izni), yoksa uygulama yetkilendirmesi mi? (Y1)
6. **C'nin kendi içinde:** "Son kararı insan verir" ile sert kurallar (160/80, izin) çatışabilir: insan yumuşak uyarıları gerekçeyle geçebilir, sert kuralları geçemez (R13g).
7. Çelişki değil, notlar: B'nin "arayüz metinleri Türkçe" kuralı C'nin "kullanıcının diline göre içerik" bonusuyla çatışmaz (biri arayüz, diğeri mesaj içeriği). C claude.ai oturumları için paylaşım linkini kabul ediyor, B export'ları klasörde istiyor: ikisi birlikte (R50a).
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 150,240p docs/requirements.md | cut -c1-1800",
 "description": "Read requirements lines 150-240"
}
```

#### Araç sonucu

```
## 4. Yoruma açık noktalar

| ID | Nokta | Önerilen varsayım | Alternatif | Etkilenen | Karar |
|---|---|---|---|---|---|
| Y1 | "Kullanıcı izinleri"nin kapsamı | Alıcıların kanal bazlı iletişim izni. C'nin dilinde "kullanıcı" alıcıdır ("izni olmayan kullanıcı", "birkaç bin kullanıcılık seed"), uygulamayı kullanan "pazarlamacı"dır. Uygulama girişi/RBAC MVP dışı, README'de sınırlama; onay kaydında sabit demo kullanıcı | Giriş + hazırlayan/onaylayan rolleri + dört göz kuralı MVP'de (R60) | R6, R13, R36, R60 | Kabul (öneri) |
| Y2 | Örnek brief: "son 30 günde sepetine ürün ekleyip alışveriş yapmayan" | Son 30 günde ≥ 1 sepete ekleme VE son 30 günde 0 satın alma (iki koşul aynı pencerede; en düz okuma) | Terk edilmiş sepet: son sepete eklemeden *sonra* satın alma yok (olay sırası gerekir, DSL karmaşıklaşır) | R2, R3, R19 | Kabul (öneri) |
| Y3 | Segment kuralının ifade gücü | Düz VE listesi; alan içi VEYA `in` operatörüyle; özyinelemeli VE/VEYA ağacı yok. Gerekçe: Claude structured outputs özyinelemeli şemayı desteklemiyor; doğrulama ve insan-okunur gösterim basitleşir | Sabit derinlikte (en fazla 2 seviye) VE/VEYA grupları, özyinelemesiz şemayla | R2, R3, R5 | Kabul (öneri) |
| Y4 | Karakter limiti nasıl sayılır, kişiselleştirmeye nasıl uygulanır | Birim: Unicode karakter (kod noktası), case'teki "karakter"in birebir karşılığı; GSM-7/UCS-2 ve parça sayısı yalnızca bilgi (Türkçe ş/ğ/ı içeren SMS gerçek operatörde UCS-2'ye düşer → parça başına 70 karakter; README'de not). Kişiselleştirme: limit render edilmiş metne uygulanır; onayda şablon hedef kitledeki en uzun değerle render edilerek kontrol edilir; gönderimde yine aşan alıcı için değişkenin geri dönüş metni kullanılır, o da aşarsa mesaj `failed` (neden: limit) | Birim: GSM-7'de 160 / UCS-2'de 70 (gerçekçi ama case metninden sapar). Kişiselleştirme: yalnızca şablon üzerinde, yer tutucular hariç sayım | R8, R9, R10 | Kabul (öneri) |
| Y5 | "Kaç kişiye gideceği" ve kitlenin dondurulma anı | Segment eşleşmesi, kanal bazında erişilebilir sayı ve hariç tutulanlar gösterilir; kitle gönderim başlarken anlık görüntüye alınır; onay ile gönderim arasında değişirse dashboard gerçek sayıyı gösterir | Tek toplam sayı; ya da kitleyi onay anında dondurmak | R4, R14 | Kabul (öneri) |
| Y6 | Kanal seçimi | Varsayılan iki kanal; LLM brief'ten kanal tercihini çıkarabilir ("SMS ile…"), pazarlamacı kanalları açıp kapatabilir; iki kanala da izinli alıcı her kanaldan birer mesaj alır | Kişi başına tek mesaj, kanal önceliğiyle (ör. SMS izni yoksa e-posta) | R4, R6, R16 | Kabul (öneri) |
| Y7 | "Gerekirse düzenler"in kapsamı | İçerik serbestçe düzenlenir; segmentte brief'i düzenleyip yeniden üretme + mevcut koşulların değerlerini (şehir, gün sayısı vb.) formla düzeltme; koşul ekleme/silme yok. Gerekçe: "son karar insanın" kitleyi de kapsar; düz DSL (Y3) ile ucuz | Yalnızca yeniden üretme (daha ucuz) ya da koşul ekleme/silme dahil tam form (daha pahalı) | R5, R11 | Kabul (öneri) |
| Y8 | Tekilliğin kapsamı ("aynı mesaj") | (kampanya, alıcı, kanal) başına en fazla bir mesaj + aynı kampanya ve kanalda aynı normalize adrese tek mesaj; kampanyalar arası tekillik ya da frekans sınırı yok | İçerik özetine göre tekillik (aynı metin başka kampanyada da gitmez) ya da kampanyalar arası frekans sınırı | R16, R19 | Kabul (öneri) |
| Y9 | Belirsiz sonuç (zaman aşımı) ve retry | Her mesaja sabit idempotency anahtarı; mock provider bu anahtara göre tekilleştirir → zaman aşımından sonra güvenli retry. Idempotency desteklemeyen sağlayıcı için davranış DECISIONS.md'de | At-most-once: zaman aşımında retry yok; mesaj `unknown` olur, mutabakatla netleşir | R16, R17, R18 | Kabul (öneri) |
| Y10 | 100 msg/sn nasıl ölçülür, kapsamı ne | Kayan 1 sn pencere; retry'lar dahil tüm sağlayıcı çağrıları; tüm kampanyalar ve worker örnekleri için ortak (kanal = sağlayıcı hesabı); kampanyalar arası sıra FIFO | Takvim saniyesi kovaları; kampanya başına ya da worker başına limit | R15, R37 | Kabul (öneri) |
| Y11 | 429 davranışı | 429 alan mesaj `Retry-After` sonrasına ertelenir (mesaj bazlı); kanal hızı 100/sn'de kalır; uyarlamalı yavaşlama Bonus | 429'da tüm kanalı `Retry-After` süresince durdurmak (rastgele 429'larda verimi çökertebilir) | R15, R17 | Kabul (öneri) |
| Y12 | Stream ile JSON doğrulama birlikte nasıl | İçerik üretimi de JSON döner; backend akan JSON'u artımlı ayrıştırıp alan bazlı parçaları (SMS, konu, gövde) UI'a akıtır; akış bitince tam nesne doğrulanır; yalnızca doğrulanmış sonuç kaydedilir. Segment adımı stream'siz | Önce serbest metin stream, ardından ayrı bir yapılandırma çağrısı (2 çağrı; maliyet ve gecikme ×2) | R7, R24 | Kabul (öneri) |
| Y13 | Üretim sürerken istemci ayrılırsa | Üretim isteğe bağlıdır: istemci koparsa çağrı iptal edilir, kampanya önceki tutarlı durumunda kalır, kullanıcı yeniden üretir | Üretim arka plan işi olarak sürer, sonuç kaydedilir, UI dönünce gösterilir | R7, R26 | Kabul (öneri) |
| Y14 | E-posta gövdesinin biçimi | Düz metin (paragraflar) + isteğe bağlı CTA metni; UI'da metin olarak gösterilir → XSS yüzeyi yok | Sınırlı HTML: sunucuda sanitize edilir, sandbox iframe'de önizlenir | R9, R30 | Kabul (öneri) |
| Y15 | Kişiselleştirme değişken seti, yazımı ve boş değer | `first_name`, `last_name`, `city`; boşluklu yazım (`{{ first_name }}`) kabul edilip kanonik biçime çevrilir, yakın ama yanlış ad (`{{firstname}}`) hata verir; boş değerde değişken başına sabit geri dönüş metni (ör. `first_name` → "Değerli Müşterimiz"); şablonda satır içi varsayılan sözdizimi yok | Yalnızca birebir yazım; şablonda satır içi varsayılan değer sözdizimi | R10 | Kabul (öneri) |
| Y16 | Brief'te olmayan kupon kodu, bağlantı, rakam, tarih ya da son gün | LLM uydurmaz (prompt talimatı + R12 kontrolleri); CTA bağlantısı pazarlamacının gireceği isteğe bağlı kampanya alanıdır | LLM önerebilir, pazarlamacı onayda karar verir | R12 | Kabul (öneri) |
| Y17 | Onay ve gönderim: tek adım mı, iki adım mı | İki eylem: "Onayla" (kilitler) → "Gönder" (onay penceresinde kanal bazında alıcı sayısı); zamanlanmış gönderim bonusuna doğal oturur | Tek "Onayla ve gönder" + onay diyaloğu | R13, R14, R52 | Kabul (öneri) |
| Y18 | "Gönderim sürecini yöneten": iptal/duraklatma gerekli mi | MVP'de yok (C'de geçmiyor); veri modeli izin verecek şekilde tasarlanır; iptal Bonus | İptal MVP'de | R56 | Kabul (öneri) |
| Y19 | "Sonuçların canlı takibi": hangi sonuçlar | Gönderim durumları (kuyrukta / gönderildi / başarısız / atlandı / retry) ve sağlayıcı kabulü; teslim (delivered) ve etkileşim (açılma/tıklama) yok | Mock provider'dan teslim raporu webhook'u | R20, R58 | Kabul (öneri) |
| Y20 | "Metrics" ne demek | Prometheus formatında `/metrics` (operasyonel) + dashboard'da kampanya istatistikleri (iş); Prometheus/Grafana konteyneri yok | Yalnızca JSON istatistik endpoint'i; ya da Grafana dahil gözlem yığını | R22 | Kabul (öneri) |
| Y21 | Key varken hangi LLM kullanılır | `LLM_PROVIDER=auto`: key varsa Claude, yoksa mock; `mock` ile zorlanabilir; testler her zaman mock | Key olsa bile varsayılan mock, Claude için açık bayrak | R27, R28 | Kabul (öneri) |
| Y22 | `make test`'in ön koşulu | Yalnızca Docker + make: testler konteynerde, geçici DB ile koşar; tarayıcı E2E ayrı hedef (R57) | Ana makinede Go/Node kurulu varsayımı (hızlı geliştirme döngüsü, değerlendiriciye ek kurulum) | R43, R57 | Kabul (öneri) |
| Y23 | Zaman penceresi ve saat dilimi | "Son N gün" = şimdi − N × 24 saat (UTC zaman damgaları), kitlenin dondurulduğu anda hesaplanır; arayüzde Europe/Istanbul | Europe/Istanbul takvim günü sınırları | R2, R3, R19 | Kabul (öneri) |
| Y24 | Hata mesajlarının dili ve üretildiği yer | API: sabit makine kodu (`SMS_TOO_LONG`) + parametreler + İngilizce geliştirici mesajı; Türkçe metni frontend üretir → "kod/log İngilizce, arayüz Türkçe" kuralı korunur | Backend doğrudan Türkçe kullanıcı mesajı döner | R41 | Kabul (öneri) |
| Y25 | Ticari SMS ret metni (İYS, "RET yazıp gönderin") 160'a dahil mi | Yasal süreç kapsam dışı; ama yapılandırılabilir sabit SMS altbilgisi (varsayılan boş) desteklenir ve 160 sayımına dahil edilir. Review'da beklenen bir soru | Hiç ele alınmaz, yalnızca README'de not | R8, R46 | Kabul (öneri) |

## 5. Kapsam (kabul edildi)

Ağırlıklara göre MVP eşlemesi:

| Kriter | Ağırlık | MVP'de karşılayan | Yorum |
|---|---|---|---|
| LLM entegrasyonu | %25 | R2, R3, R7–R10, R12, R24–R32 | En yüksek ağırlık; doğrulama katmanı derin tutulmalı. Canlı doğrulama olmadığı için sözleşme testi (R28e) şart |
| Mimari ve kararlar | %20 | R34, R37a, R40, R47, R61 | Gereksiz bileşen yok; her kararın gerekçesi DECISIONS.md'de |
| Backend güvenilirliği | %20 | R6, R14–R18, R33, R35, R36 | Değerlendiricinin ilk kurcalayacağı yer: çift tıklama, sağlayıcı hataları, çökme |
| Frontend | %20 | R1, R4, R5, R7, R8d, R11, R13, R20, R39 | Stream deneyimi, sayaçlar, canlı dashboard, hata durumları |
| Test ve kod kalitesi | %15 | R27, R40, R43–R45, R49 | Olumsuz senaryolar; "çalıştığı nasıl doğrulandı" |

- **MVP:** R1–R51 ve R61 (satırlarda "Bonus" diye ayrılan alt maddeler hariç).
- **Bonus sırası:**
  1. R55 CI: düşük maliyetli; "testler çalıştırılabilir" ve "dokümandaki komutlar çalışır" (R49) beklentilerini otomatik kanıtlar.
  2. R54 Dil bazlı içerik: LLM ağırlıklı (%25); varyant altyapısı R53'ü de ucuzlatır; mock ile uçtan uca gösterilebilir.
  3. R56 İptal ve R52 Zamanlanmış gönderim: backend güvenilirliği; durum makinesine doğal eklemeler.
  4. R59 Değerlendirme seti: key'i olan değerlendirici için LLM doğruluğunu ölçülebilir kılar.
  5. R53 A/B: etkileşim verisi olmadan kazanan seçilemez; yarım kalma riski yüksek.
  6. Diğerleri: R57, R58, R60, R37b–c, R32d, R36g, R8e.
- **Bonus kuralı:** Bir bonus ancak uçtan uca tamamlanıp testleriyle birlikte eklenir; yarım kalan bonus arayüzde görünmez (R39f).
- **Kapsam dışı (README'de yazılacak):** gerçek SMS/e-posta sağlayıcı entegrasyonu; teslim ve etkileşim takibi (açılma, tıklama, dönüşüm; R58 hariç); tam kimlik doğrulama, SSO, çok kiracılık (Y1); yasal uyum süreçleri (İYS kaydı, KVKK süreçleri, ticari SMS ret metni, sessiz saatler); kampanyalar arası frekans sınırı; zengin HTML e-posta editörü ve şablon kütüphanesi; çok parçalı SMS; gerçek modelle canlı doğrulama ve ton/kalite değerlendirmesi (R28f ve R59 ile key'i olan değerlendiriciye bırakılır); üretim dağıtımı (Kubernetes, TLS, gizli bilgi yöneticisi) ve Prometheus/Grafana yığını; arayüzün çok dilli olması; Windows'ta yerel `make` (WSL2 önerilir).

## 6. En riskli üç gereksinim

1. **Canlı doğrulanamayan gerçek Claude entegrasyonu; stream ve yapılandırılmış çıktı birlikte (R7, R24–R28).**
   - Neden: En yüksek ağırlık (%25) ve en yüksek belirsizlik: diğer riskler yerelde test edilebilir, bu yol edilemez. Değerlendirici kendi key'iyle deneyebilir; mock'ta geçen yol gerçek API'de kırılabilir. Güncel claude-api referansından somut örnekler (2026-11): structured outputs `minLength`/`maxLength`, `minimum`/`maximum` ve özyinelemeli şemaları desteklemiyor, yani 160/80 sınırları API şemasına konamaz; Python/TS SDK'ları desteklenmeyen kısıtları şemadan kendiliğinden ayıklıyor, Go için böyle bir davranış belgelenmemiş; referansın Go bölümünde structured outputs örneği de yok; kod fazında SDK deposundan doğrulanacak (D6). Güncel modellerde zorunlu `tool_choice` (`any`/`tool`), `budget_tokens`, assistant prefill ve sampling parametreleri (`temperature` vb.) 400 döndürüyor. `refusal` HTTP 200 ile gelir ve şemaya uymayabilir. Referansın varsayılan modeli `claude-opus-5-5`'te düşünme kapatılamıyor (yalnızca effort ile ayarlanıyor), bu yüzden ilk metin parçası gecikebilir; yeni şemanın ilk derlemesi de ek gecikme getirir. Akan JSON'un artımlı ayrıştırılması hataya açık; prompt kalitesi mock ile ölçülemiyor.
   - Azaltma: Resmî Go SDK; mock'un gerçek API'nin wire format'ını (SSE olayları dahil) üretmesi; sözleşme ve golden request testleri (R28e); uzunluk ve iş kuralı kontrollerinin her zaman backend'de olması; `refusal` / `max_tokens` dallarının test edilmesi; model ve parametrelerin env'de olması; key ile tek komutluk smoke test (R28f) ve README'de açık sınırlama. İsteğe bağlı: teslim öncesi düşük bakiyeli bir key ile tek seferlik canlı deneme (sizin kararınız).
2. **Gönderim garantileri: tekillik + retry + hız sınırı + çökme (R14–R17, R33, R35).**
   - Neden: C'nin iki isteği ("retry" ve "iki kez gitmez") sağlayıcının kabul edip yanıtın kaybolduğu anda doğrudan çatışır (Y9). Retry'lar 100/sn bütçesini yeni gönderimlerle paylaşır. Çoklu worker'da hem limit hem tekillik dağıtık probleme dönüşür. Bu hatalar ancak hata enjeksiyonu ve zaman kontrolüyle deterministik test edilebilir. Backend güvenilirliği %20; değerlendiricinin yeniden başlatarak, ölçekleyerek ya da çift tıklayarak en kolay kırabileceği alan.
   - Azaltma: DB tekil kısıtları + sabit idempotency anahtarı + sağlayıcıda tekilleştirme; lease ile iş alma; tohumlu deterministik mock; sahte saatli limitleyici testleri + gerçek zamanlı bir entegrasyon testi; çökme testi (R35c).
3. **Doğal dilden doğru ve güvenli segment, izin dahil (R2–R6, R19, R31).**
   - Neden: Brief'in anlamı yoruma açık (Y2); örnek brief bile zaman pencereli, olumsuzlanmış olay koşulları gerektiriyor. LLM makul görünen ama yanlış kural üretebilir: yanlış alan, yanlış pencere, şehir yazımı; eşlenemeyen bir kriterin sessizce düşmesi kitleyi genişletir. Türkçe İ/ı büyük/küçük harf dönüşümü dile bağlıdır; seed tarihleri pencerenin dışına kayarsa kitle boşalır. DSL'in ifade gücü ile güvenlik ve structured outputs uyumu arasında denge gerekir (Y3). Gösterilen sayı ile gönderilen sayının tutarlılığı ve izin filtresinin LLM'den bağımsız uygulanması zorunlu; izin ihlali gerçek dünyada en ağır zarardır (İYS).
   - Azaltma: Küçük, tipli, beyaz listeli, özyinelemesiz DSL; kanonik değer listeleri; boş kural yasağı + kapsama uyarısı; `unmapped` alanı; insan-okunur gösterim; golden brief testleri; parametreli SQL.

**Kapı riski** (ilk üçün dışında ama hepsini etkiler): R42 tek komut kurulum. Değerlendiricinin makinesinde başarısız olursa geri kalan hiçbir şey görülmez (port çakışması, ARM/x86 imajları, Compose sürümü, `.env` yokluğu, servis başlatma sırası). Azaltma: sabitlenmiş imaj sürümleri, çok mimarili imajlar, healthcheck'e bağlı başlatma sırası, env ile port değiştirme, CI'da temiz ortam smoke test'i (R55).

**Yakın aday:** SSE'nin compose'taki ters proxy tarafından tamponlanması (R7e). Doğrudan backend'e bağlanınca akan stream, değerlendiricinin açtığı adreste tek parça gelebilir (Frontend %20).

## 7. Bağımsız çapraz kontrolün sonucu

**Birinci kontrol (matris yazılırken).** Ayrı bir ajan aynı kaynaklardan, bu matrisi görmeden gereksinim çıkardı. Karşılaştırma:
- **Örtüşen:** C ile B arasında doğrudan çelişki olmadığı; en riskli üç alan (sıralama farklıydı); yoruma açık noktaların çoğu ve önerilen varsayımlar.
- **Ajandan alınıp eklenenler:** R5a (insan-okunur metin LLM açıklamasından değil, doğrulanmış kuraldan üretilir), R7e (SSE'nin ters proxy'de tamponlanmaması), R8b (somut test vektörleri), R10e/g (40 karakterlik ad; mesajda `{{`, `<no value>`, `null` olmaması), R11b (UI atlanarak API'ye gönderim), R12c ve R13g (yumuşak uyarılar açık kabul ister, sert kurallar geçilemez), R15b (eşzamanlı 2 kampanya), R17g (head-of-line blocking yok), R19c (seed'den haftalar sonra), R26a–d (boşta kalma zaman aşımı, `refusal`/`max_tokens` politikası, mock'a sessizce geçmeme, SDK retry'larıyla çarpılmama), R28e (golden request testi), R35e–f (DB kesintisinden toparlanma, %100 sağlayıcı hatasında döngüye girmeme), R39f (yarım özellik yok), R42a (arm64/amd64), R49d (`.env.example` ile kodun eşleşmesi), Y25 (SMS ret metni), Ek B (review soruları).
- **Benim değerlendirmemle değişenler:** Risk sıralaması (canlı doğrulanamayan LLM yolu 1. sıraya alındı: diğer riskler yerelde test edilebilir, bu edilemez); R29d (demo için seçilebilir hata senaryoları) Bonus'tan MVP'ye alındı.
- **Kısmen alınan:** Ajan "düzenler" kapsamında kitlenin tam düzenlenmesini önerdi; ben mevcut koşul değerlerini formla düzeltmeyle sınırladım (Y7). Ajan uyarılarda onayın engellenmesini önerdi; ben açık kabul şartıyla sınırladım (R12c).
- **Alınmayan:** 20 ardışık `make test` koşusu (süre maliyeti yüksek; 3 koşu + tohumlu hata enjeksiyonu yeterli).

**İkinci kontrol (2026-11-28).** Ajana yalnızca case-brief §1–§3 verildi; matrise atıf içeren üst not ve §4 verilmedi. Ajan hiç araç kullanmadı. 72 gereksinim (A1–A72) ve 10 yorum noktası çıkardı: 56 + 7 tam, 11 + 1 kısmen, 2 yok, 3 + 2 bilinçli farklı karar.
- **Eklenenler:** R61 (teknoloji kısıtları; A66), R3f (yalnızca göreli süre, sabit saatli test; A6), R4b (elle yazılmış referans SQL ile golden test; A5), R4e (kitle 0 iken onay da engelli; A11), R6e ve R19e (boş ya da bilinmeyen izin = izinsiz; A9), R12d (brief'teki teklif içerikte yoksa uyarı; A14), R14d (yalnızca mock provider'a gönderim; A34), R28d (frontend derleme çıktısında key taraması; A47), R29e (mock tanımadığı brief'i açıkça söyler; ajanın 1. yorum noktası), R44 (provider kaydında limit kontrolü; A18), R46 (mock/gerçek mod seçimi, adı geçen bileşenler kodda; A57), R52 (±5 sn, yeniden başlatma, geçmiş tarih; A69).
- **Kullanıcı kararıyla eklenmeyenler:** A61 (başka AI aracı kullanılmadıysa bunun da yazılması), A63 (AI çıktısının nasıl doğrulandığının faz başına kayda geçirilmesi).
- **Bilinçli farklı kalanlar:** A12 (eşlenemeyen kriterde hata yerine uyarı + açık kabul; R2c, R13g), A33 (429'da kanalı yavaşlatmak yerine mesaj bazlı erteleme; Y11), A55 (arayüz üzerinden uçtan uca test MVP değil, R57 bonus; Y22), ajanın 5. yorum noktası (kitleyi onayda dondurmak; bizde gönderim başında, Y5) ve 6. yorum noktası (sepet terki okuması; düz DSL, Y3).

## 8. Faz kapanışları

Her faz kapanışında Durum sütunu güncellenir; değişikliklerin kanıtı burada yazılır.

### Faz 1 — Gereksinim analizi (2026-11-28, tag `faz-1`)

**Yapılanlar**
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rn \"func StripForAPI\\|func TestStripForAPIRemovesUnsupportedKeywords\\|func TestGoldenSegmentRequest\" backend/internal | head; grep -n \"Değerli Müşterimiz\\|Valued customer\" -r backend/internal/content/*.go | grep -v _test | head; grep -n \"^## D1[7-9]\\|^## D2\\|^## D3\\|^### D\" DECISIONS.md | head -40; grep -n \"Unsubscribe\\|abonelik\\|unsubscribe\" backend/internal/content/sets.go | head",
 "description": "Verify risk 1, Y15, decisions list"
}
```

#### Araç sonucu

```
backend/internal/llm/runner_test.go:498:func TestGoldenSegmentRequest(t *testing.T) {
backend/internal/jsonx/jsonx.go:298:func StripForAPI(doc map[string]any) map[string]any {
backend/internal/jsonx/jsonx_test.go:95:func TestStripForAPIRemovesUnsupportedKeywords(t *testing.T) {
backend/internal/content/template.go:21:	{Name: "first_name", Fallback: "Değerli Müşterimiz"},
backend/internal/content/template.go:30:	"tr": {"first_name": "Değerli Müşterimiz", "last_name": "", "city": "şehriniz"},
backend/internal/content/template.go:31:	"en": {"first_name": "Valued customer", "last_name": "", "city": "your city"},
100:## D2 — Kanal başına global 100/sn (birden çok worker olsa bile)
159:## D3 — Çift gönderimin önlenmesi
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
1155:## D31 — Akış denetimi: takılma, veri kaybı ve canlı durum
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rn \"func EmailBodyLang\" -A12 backend/internal/content/ | head -20; grep -rn \"unsubscribe\" backend/internal/content/sets.go backend/internal/content/*.go | grep -iv _test | grep -i \"line\\|tr\\\"\\|en\\\"\" | head",
 "description": "Verify unsubscribe line per language"
}
```

#### Araç sonucu

```
backend/internal/content/render.go:51:func EmailBodyLang(rendered string, cta *string, unsubscribeURL, lang string) string {
backend/internal/content/render.go-52-	var b strings.Builder
backend/internal/content/render.go-53-	b.WriteString(rendered)
backend/internal/content/render.go-54-	if cta != nil && *cta != "" {
backend/internal/content/render.go-55-		b.WriteString("\n\n" + CTALineLang(*cta, lang))
backend/internal/content/render.go-56-	}
backend/internal/content/render.go-57-	b.WriteString("\n\n" + UnsubscribeLineLang(unsubscribeURL, lang))
backend/internal/content/render.go-58-	return b.String()
backend/internal/content/render.go-59-}
backend/internal/content/render.go-60-
backend/internal/content/render.go-61-// UnsubscribeURL is the per-message link of D15: the token is the HMAC of the
backend/internal/content/render.go-62-// message id, so a re-created message gets the same bytes (D3).
backend/internal/content/render.go-63-func UnsubscribeURL(baseURL, key, messageID string) string {
backend/internal/content/message.go:23:// link and the unsubscribe line. A recipient whose values push a text over
backend/internal/content/message.go:29:	return MessageLang(channel, tpl, values, footer, cta, unsubscribeURL, "tr")
backend/internal/content/facts.go:235:// percentages, coupons, dates, deadlines, unsubscribe phrases.
backend/internal/content/schema.go:22:			"email_body":    field(4*BodyLimit, "The e-mail body as plain text paragraphs, without an unsubscribe line or the campaign link."),
backend/internal/content/warnings.go:53:// offer missing from a channel; an unsubscribe line written by the model. The
backend/internal/content/render.go:44:// link when there is one (D15) and, last, the unsubscribe line (R9e). The two
backend/internal/content/render.go:47:	return EmailBodyLang(rendered, cta, unsubscribeURL, "tr")
backend/internal/content/render.go:57:	b.WriteString("\n\n" + UnsubscribeLineLang(unsubscribeURL, lang))
```

### Araç çağrısı: Bash

```
{
 "command": "grep -n \"^### Faz\" docs/requirements.md; git tag -l 'faz-*'; grep -n \"D17\\|D31\" docs/requirements.md | head",
 "description": "Check phase records and tags"
}
```

#### Araç sonucu

```
238:### Faz 1 — Gereksinim analizi (2026-11-28, tag `faz-1`)
278:### Faz 2 — Mimari ve teknik kararlar (2026-11-28 – 2026-11-29, tag `faz-2`)
301:### Faz 3 — İskelet ve geliştirme araçları (2026-11-29, tag `faz-3`)
372:### Faz 4 — Uçtan uca akış (2026-11-30, tag `faz-4`)
479:### Faz 5 — Dayanıklılık, gözlem, arayüz ve bonuslar (2026-11-30 – 2026-12-01, tag `faz-5`)
faz-1
faz-2
faz-3
faz-4
faz-5
305:- **İskelet (D17):** Go servisleri (api, worker, migrate-seed, mock-provider, mock-llm) ve health uçları; goose migration'ları ve bileşen başına DB rolleri; deterministik seed (5.000 kullanıcı, 20 uç durum, zaman kaydırma, yalnızca tamsayı aritmetiği); `.env`'siz açılan compose yığını; Vue iskeleti ve nginx proxy.
316:| İskelet: tek backend Dockerfile, distroless ve probe, digest'le sabit imajlar, deterministik seed, test düzeni | D17 |
317:| İlk denetimin bulgularıyla kod karara uyduruldu (seed tamsayı, docs-check, commit-gate fail-closed, PG* ortamı) | D17, revizyon |
341:| Bağımsız denetim | requirements-auditor iki kez koştu (iskelet sonrası ve kapanış); bulgular D17 revizyonunda ve bu kayıtta |
347:| **R19** | kısmi | (a)–(e): TestShapeOfTheData, TestGenerateIsDeterministicAndPinned, TestRunIsIdempotent, TestConcurrentRunsLoadOnce, TestTimeShiftKeepsTheSampleBriefWorking, TestSampleBriefAudience (SMS 192, e-posta 215), TestEdgeCasesAreAtFixedIDs. (f): +90 500 0xx bloğunun kullanılmadığı bir varsayım (D17). |
509:- **Akış denetimi (D31):**
512:- **Kapanış düzeltmeleri** (kullanıcının seçimiyle, önce kırmızı testle; D31):
527:| Akış denetimi ve kod incelemeleri | D31; D7 ve D13 revizyonları |
581:| R39 | kısmi → kısmi | (c), (d), (e) tamam. (a) kampanya sayfasının yükleme ve hata durumu testsiz; (b) içerik kaydında çift tıklama testsiz; (f) yokluk kanıtlanamaz, D31'in 4. grubu açık |
599:  - D31: denetimin 4. grubu, denetim incelemesinin düşükleri, kapanış incelemesinin üç düşüğü.
```

## Ajan · 2026-12-01 16:01:52

Now apply requirements.md edits.

### Araç çağrısı: Bash

```
{
 "command": "python3 - <<'EOF'\nimport re\np='docs/requirements.md'\ns=open(p,encoding='utf-8').read()\ndef rep(old,new):\n    global s\n    assert s.count(old)==1, old\n    s=s.replace(old,new)\nrep(\"**Belge durumu:** Faz 4 kapandı (2026-11-30, tag `faz-4`). Faz 1–4 kapanış kayıtları §8'de.\",\"**Belge durumu:** Faz 5 kapandı (2026-12-01, tag `faz-5`). Faz 1–5 kapanış kayıtları §8'de. Faz 6 (teslim) sürüyor.\")\nrep(\"Mimari ve teknik kararlar Faz 2'de verildi:\",\"Mimari ve teknik kararlar Faz 2'de başladı; D17–D31 Faz 3–5'te eklendi:\")\nrep(\"- Durum: başlangıçta hep \\\"açık\\\"; faz kapanışlarında güncellenir.\",\"- Durum: başlangıçta hep \\\"açık\\\"; faz kapanışlarında güncellenir. \\\"yapılmadı\\\": bilinçli olarak kapsam dışı bırakıldı; README'de geliştirme fırsatı.\")\nrep(\"sistem, render sırasında gövdenin sonuna sabit Türkçe şablonla ekler\",\"sistem, render sırasında gövdenin sonuna alıcının dilindeki sabit şablonla (D30) ekler\")\nrep(\"boş değerde değişken başına sabit geri dönüş metni (ör. `first_name` → \\\"Değerli Müşterimiz\\\"); şablonda satır içi varsayılan sözdizimi yok |\",\"boş değerde değişken başına sabit geri dönüş metni (ör. `first_name` → \\\"Değerli Müşterimiz\\\"); şablonda satır içi varsayılan sözdizimi yok. D30'dan beri geri dönüş metni dile göredir (İngilizcede \\\"Valued customer\\\") |\")\nrep(\"Python/TS SDK'ları desteklenmeyen kısıtları şemadan kendiliğinden ayıklıyor, Go için böyle bir davranış belgelenmemiş; referansın Go bölümünde structured outputs örneği de yok; kod fazında SDK deposundan doğrulanacak (D6).\",\"Python/TS SDK'ları desteklenmeyen kısıtları şemadan kendiliğinden ayıklıyor, Go için böyle bir davranış belgelenmemişti; referansın Go bölümünde structured outputs örneği de yoktu. Çözüldü: desteklenmeyen anahtar kelimeleri `jsonx.StripForAPI` ayıkladı; TestStripForAPIRemovesUnsupportedKeywords ve TestGoldenSegmentRequest doğruladı (D6).\")\nrep(\"İsteğe bağlı: teslim öncesi düşük bakiyeli bir key ile tek seferlik canlı deneme (sizin kararınız).\",\"Düşük bakiyeli bir key ile tek seferlik canlı deneme yapılmadı: geliştirme ortamında key yoktu; README'de sınırlama olarak yazılı, `make smoke-live` ile key'i olan dener.\")\nrep(\"- **Kapsam dışı (README'de yazılacak):**\",\"- **Kapsam dışı (README'de: Bilinen sınırlamalar ve Geliştirme fırsatları):**\")\nfor rid in [\"R56\",\"R58\",\"R59\",\"R60\"]:\n    pat=re.compile(r\"^(\\| \"+rid+r\" \\|.*\\| )açık( \\|)$\",re.M)\n    s,n=pat.subn(r\"\\1yapılmadı\\2\",s); assert n==1,rid\nopen(p,'w',encoding='utf-8').write(s)\nEOF\ngit diff --stat",
 "description": "Apply requirements.md edits"
}
```

#### Araç sonucu

```
 Makefile                                       |   2 +-
 README.md                                      | 445 ++++++++++++++++++-------
 backend/.golangci.yml                          |  22 ++
 backend/internal/api/scenarios_test.go         |   2 +-
 backend/internal/campaign/backoff.go           |   2 +-
 backend/internal/dispatch/hardening_test.go    |   6 +-
 backend/internal/dispatch/pacing_test.go       |   4 +-
 backend/internal/e2e/e2e_test.go               |   2 +-
 backend/internal/httpx/httpx_test.go           |   2 +-
 backend/internal/llm/watchdog_test.go          |  14 +-
 backend/internal/mockprovider/mockprovider.go  |   2 +-
 backend/internal/mockprovider/provider_test.go |   8 +-
 backend/internal/skeleton/skeleton_test.go     |   2 +-
 backend/internal/testkit/proxy.go              |   2 +-
 backend/internal/testkit/send.go               |   2 +-
 backend/internal/worker/crash_test.go          |   8 +-
 backend/internal/worker/worker_test.go         |   4 +-
 docs/api.md                                    |  41 ++-
 docs/architecture.md                           |  22 +-
 docs/requirements.md                           |  24 +-
 20 files changed, 426 insertions(+), 190 deletions(-)
```

### Araç çağrısı: Bash

```
{
 "command": "git diff -U0 docs/requirements.md | cut -c1-300",
 "description": "Show requirements.md diff"
}
```

#### Araç sonucu

```
diff --git a/docs/requirements.md b/docs/requirements.md
index bcf48b0..1c9066f 100644
--- a/docs/requirements.md
+++ b/docs/requirements.md
@@ -3 +3 @@
-**Belge durumu:** Faz 4 kapandı (2026-11-30, tag `faz-4`). Faz 1–4 kapanış kayıtları §8'de. **Kararlar:** Y1–Y25 önerilen varsayımlarla kabul edildi (§4, "Karar" sütunu); bu kararlara bağlı R satırları güncellendi. §5'teki kapsam ayrımı (MVP / Bonus / Kapsam dışı) ve bonus 
+**Belge durumu:** Faz 5 kapandı (2026-12-01, tag `faz-5`). Faz 1–5 kapanış kayıtları §8'de. Faz 6 (teslim) sürüyor. **Kararlar:** Y1–Y25 önerilen varsayımlarla kabul edildi (§4, "Karar" sütunu); bu kararlara bağlı R satırları güncellendi. §5'teki kapsam ayrımı (MVP / Bonus /
@@ -14 +14 @@
-Bu belge kod ya da mimari seçimi içermez. Mimari ve teknik kararlar Faz 2'de verildi: [architecture.md](architecture.md), [DECISIONS.md](../DECISIONS.md). Burada "Faz 2'de" diye bırakılan dört nokta (R9e, R19c, R21b, R28c) ilgili kararlara bağlandı.
+Bu belge kod ya da mimari seçimi içermez. Mimari ve teknik kararlar Faz 2'de başladı; D17–D31 Faz 3–5'te eklendi: [architecture.md](architecture.md), [DECISIONS.md](../DECISIONS.md). Burada "Faz 2'de" diye bırakılan dört nokta (R9e, R19c, R21b, R28c) ilgili kararlara bağlandı.
@@ -23 +23 @@ Bu belge kod ya da mimari seçimi içermez. Mimari ve teknik kararlar Faz 2'de v
-- Durum: başlangıçta hep "açık"; faz kapanışlarında güncellenir. "kısmi": alt maddelerin bir kısmı bir test ya da komutla doğrulandı (hangileri olduğu §8'deki kapanış kaydında). "tamam" yalnızca kabul kriterlerinin tamamı bir test ya da komutla doğrulandığında yazılır.
+- Durum: başlangıçta hep "açık"; faz kapanışlarında güncellenir. "yapılmadı": bilinçli olarak kapsam dışı bırakıldı; README'de geliştirme fırsatı. "kısmi": alt maddelerin bir kısmı bir test ya da komutla doğrulandı (hangileri olduğu §8'deki kapanış kaydında). "tamam" 
@@ -44 +44 @@ Bu belge kod ya da mimari seçimi içermez. Mimari ve teknik kararlar Faz 2'de v
-| R9 | F | E-posta konusu en fazla **80** karakter; gövde sınırlı | (a) Konu 1–80 karakter (aynı sayım kuralı, render sonrası); (b) gövde boş olamaz ve ≤ 5.000 karakter; (c) gövde biçimi Y14'e göre; (d) ihlalde 422 + alan bazlı hata; (e) ◆ abonelikten çıkma satırını LLM ür
+| R9 | F | E-posta konusu en fazla **80** karakter; gövde sınırlı | (a) Konu 1–80 karakter (aynı sayım kuralı, render sonrası); (b) gövde boş olamaz ve ≤ 5.000 karakter; (c) gövde biçimi Y14'e göre; (d) ihlalde 422 + alan bazlı hata; (e) ◆ abonelikten çıkma satırını LLM ür
@@ -127 +127 @@ Bu belge kod ya da mimari seçimi içermez. Mimari ve teknik kararlar Faz 2'de v
-| R56 | F | Kampanya iptali | `sending` durumundaki kampanya iptal edilince ≤ 2 sn içinde yeni gönderim başlamaz; uçuştakiler tamamlanır, kalanlar `cancelled` | B ("gönderim sürecini yöneten"), Y18 | ◆ | Bonus | açık |
+| R56 | F | Kampanya iptali | `sending` durumundaki kampanya iptal edilince ≤ 2 sn içinde yeni gönderim başlamaz; uçuştakiler tamamlanır, kalanlar `cancelled` | B ("gönderim sürecini yöneten"), Y18 | ◆ | Bonus | yapılmadı |
@@ -129,3 +129,3 @@ Bu belge kod ya da mimari seçimi içermez. Mimari ve teknik kararlar Faz 2'de v
-| R58 | F | Teslim raporu simülasyonu | Mock provider webhook ile `delivered/undelivered` bildirir; dashboard "teslim edildi" sayısını gösterir | B ("sonuçların canlı takibi"), Y19 | ◆ | Bonus | açık |
-| R59 | NF | LLM değerlendirme seti | 15–20 golden brief + beklenen kural; mock ile CI'da koşar, key varsa gerçek modelle doğruluk oranı raporlanır (ör. `make eval`) | T (C §Değerlendirme: LLM %25; B §Kısıtlar) | | Bonus | açık |
-| R60 | F | Rol bazlı yetki | Giriş + hazırlayan/onaylayan rolleri; oluşturan kendi kampanyasını onaylayamaz (dört göz) | B ("kullanıcı izinleri"nin alternatif okuması), Y1 | ◆ | Bonus | açık |
+| R58 | F | Teslim raporu simülasyonu | Mock provider webhook ile `delivered/undelivered` bildirir; dashboard "teslim edildi" sayısını gösterir | B ("sonuçların canlı takibi"), Y19 | ◆ | Bonus | yapılmadı |
+| R59 | NF | LLM değerlendirme seti | 15–20 golden brief + beklenen kural; mock ile CI'da koşar, key varsa gerçek modelle doğruluk oranı raporlanır (ör. `make eval`) | T (C §Değerlendirme: LLM %25; B §Kısıtlar) | | Bonus | yapılmadı |
+| R60 | F | Rol bazlı yetki | Giriş + hazırlayan/onaylayan rolleri; oluşturan kendi kampanyasını onaylayamaz (dört göz) | B ("kullanıcı izinleri"nin alternatif okuması), Y1 | ◆ | Bonus | yapılmadı |
@@ -169 +169 @@ Bu belge kod ya da mimari seçimi içermez. Mimari ve teknik kararlar Faz 2'de v
-| Y15 | Kişiselleştirme değişken seti, yazımı ve boş değer | `first_name`, `last_name`, `city`; boşluklu yazım (`{{ first_name }}`) kabul edilip kanonik biçime çevrilir, yakın ama yanlış ad (`{{firstname}}`) hata verir; boş değerde değişken başına sabit geri dönüş metni (ör
+| Y15 | Kişiselleştirme değişken seti, yazımı ve boş değer | `first_name`, `last_name`, `city`; boşluklu yazım (`{{ first_name }}`) kabul edilip kanonik biçime çevrilir, yakın ama yanlış ad (`{{firstname}}`) hata verir; boş değerde değişken başına sabit geri dönüş metni (ör
@@ -202 +202 @@ Ağırlıklara göre MVP eşlemesi:
-- **Kapsam dışı (README'de yazılacak):** gerçek SMS/e-posta sağlayıcı entegrasyonu; teslim ve etkileşim takibi (açılma, tıklama, dönüşüm; R58 hariç); tam kimlik doğrulama, SSO, çok kiracılık (Y1); yasal uyum süreçleri (İYS kaydı, KVKK süreçleri, ticari SMS ret metni, sess
+- **Kapsam dışı (README'de: Bilinen sınırlamalar ve Geliştirme fırsatları):** gerçek SMS/e-posta sağlayıcı entegrasyonu; teslim ve etkileşim takibi (açılma, tıklama, dönüşüm; R58 hariç); tam kimlik doğrulama, SSO, çok kiracılık (Y1); yasal uyum süreçleri (İYS kaydı, KVK
@@ -207,2 +207,2 @@ Ağırlıklara göre MVP eşlemesi:
-   - Neden: En yüksek ağırlık (%25) ve en yüksek belirsizlik: diğer riskler yerelde test edilebilir, bu yol edilemez. Değerlendirici kendi key'iyle deneyebilir; mock'ta geçen yol gerçek API'de kırılabilir. Güncel claude-api referansından somut örnekler (2026-11): structured outputs `m
-   - Azaltma: Resmî Go SDK; mock'un gerçek API'nin wire format'ını (SSE olayları dahil) üretmesi; sözleşme ve golden request testleri (R28e); uzunluk ve iş kuralı kontrollerinin her zaman backend'de olması; `refusal` / `max_tokens` dallarının test edilmesi; model ve parametrelerin env'
+   - Neden: En yüksek ağırlık (%25) ve en yüksek belirsizlik: diğer riskler yerelde test edilebilir, bu yol edilemez. Değerlendirici kendi key'iyle deneyebilir; mock'ta geçen yol gerçek API'de kırılabilir. Güncel claude-api referansından somut örnekler (2026-11): structured outputs `m
+   - Azaltma: Resmî Go SDK; mock'un gerçek API'nin wire format'ını (SSE olayları dahil) üretmesi; sözleşme ve golden request testleri (R28e); uzunluk ve iş kuralı kontrollerinin her zaman backend'de olması; `refusal` / `max_tokens` dallarının test edilmesi; model ve parametrelerin env'
```

### Araç çağrısı: Bash

```
{
 "command": "grep -rln \"requirements.md\" backend/internal --include='*_test.go' | head; grep -rn '\"kısmi\"\\|\"açık\"\\|\"tamam\"' backend/internal --include='*.go' | head",
 "description": "Check tests parsing requirements status"
}
```

#### Araç sonucu

```
backend/internal/devtools/docscheck/docscheck_test.go
```

### Araç çağrısı: Bash

```
{
 "command": "grep -n \"requirements.md\" -B3 -A10 backend/internal/devtools/docscheck/docscheck_test.go | head -40; grep -rn \"api.md\" backend/internal --include='*_test.go' -l",
 "description": "Inspect docscheck test usage"
}
```

#### Araç sonucu

````
37-	write(t, root, "README.md", "Run `make up` and `make test`, then `make deploy`.\nMake sure prose is ignored.\nChained: `make lint ghost` and `docker compose up && make test TEST_PROJECT=x`.\n")
38-	write(t, root, "docs/a.md", "```bash\nmake up\n$ make logs SERVICE=api\nmake up && make phantom # comment\nmake test > out.log\n```\n")
39-	write(t, root, ".claude/skills/x/SKILL.md", "Use `make test`.\n")
40:	write(t, root, "docs/requirements.md", "Planned: `make e2e`.\n") // excluded
41-
42-	problems, err := Check(root)
43-	if err != nil {
44-		t.Fatal(err)
45-	}
46-	var got []string
47-	for _, p := range problems {
48-		got = append(got, p.Target)
49-	}
50-	slices.Sort(got)
backend/internal/api/llm_errors_test.go
backend/internal/policy/errorcodes_test.go
backend/internal/policy/metrics_test.go
````

### Araç çağrısı: Bash

```
{
 "command": "sed -n 1,236p docs/requirements.md | grep -noE \"[^ |(]{0,60}(ecek|acak|ecekler|acaklar|cağı|ceği)[^|;.]{0,60}\" | grep -v \"yeniden denenecek\\|gidece\\|olacağ\" | head -30",
 "description": "Scan for remaining future-tense phrases"
}
```

#### Araç sonucu

```
ugrep: error: error at position 682
xbf][\x80-\xbf]){0,60}
                      \___exceeds complexity limits
```

### Araç çağrısı: Bash

```
{
 "command": "sed -n 1,236p docs/requirements.md | perl -CSD -ne 'while(/(.{0,50}(?:ecek|acak|cağı|ceği|kod fazında|teslim öncesi|teslimden önce).{0,50})/g){print \"$.: $1\\n\"}' | head -30",
 "description": "Scan for future-tense phrases with perl"
}
```

#### Araç sonucu

```
57: ; ilk denemeden itibaren toplam bekleme 5 dk'yı aşacaksa mesaj `failed(exhausted)` olur (D4); (c) kalıcı
65: yor, gönderildi, başarısız, atlandı, yeniden denenecek; ilerleme ve anlık hız (msg/sn); (b) sayfa yenile
109:  da yeni prompt sürümü ekleme); (b) Faz 3'te kurulacak her hook, skill ve subagent (ve rule) somut bir i
172: | MVP'de yok (C'de geçmiyor); veri modeli izin verecek şekilde tasarlanır; iptal Bonus | İptal MVP'de |
```

### Araç çağrısı: Bash

```
{
 "command": "git diff -U0 docs/api.md | grep '^@@' ; grep -n \"Sağlık uçları\\|limit\\` 1–100\\|Başlıklar:\" docs/api.md",
 "description": "Show api.md hunk line numbers"
}
```

#### Araç sonucu

```
@@ -20 +20 @@ Her `/api/` isteği şu kontrollerden geçer; kontrolü geçemeyen istek işleyi
@@ -21,0 +22 @@ Her `/api/` isteği şu kontrollerden geçer; kontrolü geçemeyen istek işleyi
@@ -74 +75 @@ Yanıt `201`, `Location: /api/campaigns/<id>`, `ETag: "1"` ve kampanya ayrıntı
@@ -88,0 +90 @@ Kampanya ayrıntısı; `ETag` güncel sürümdür.
@@ -102 +104,5 @@ Kampanya ayrıntısı; `ETag` güncel sürümdür.
@@ -105,0 +112,5 @@ Kampanya ayrıntısı; `ETag` güncel sürümdür.
@@ -198 +209 @@ SMS metnini, e-posta konusunu ve gövdesini LLM üretir; yanıt akar (R7; `If-Ma
@@ -204 +215 @@ SMS metnini, e-posta konusunu ve gövdesini LLM üretir; yanıt akar (R7; `If-Ma
@@ -233 +244 @@ Elle yazılan ya da düzenlenen metinler (R11; `If-Match` gerekli). Üç alan da
@@ -237 +248 @@ Elle yazılan ya da düzenlenen metinler (R11; `If-Match` gerekli). Üç alan da
@@ -240 +251 @@ Gidecek metin (R10f). `worst_case` kitledeki en uzun değerlerle render edilmiş
@@ -243 +254 @@ Gidecek metin (R10f). `worst_case` kitledeki en uzun değerlerle render edilmiş
@@ -293 +304 @@ curl -sS -X POST "$BASE/api/campaigns/$ID/approve" -H 'Content-Type: application
@@ -352 +363 @@ Gönderim durumunun anlık görüntüsü (R21a). Bütün sayılar tek sorgudan g
@@ -363,0 +375,8 @@ data: {"seq":1,"campaign_id":"…","status":"draft",…}
22:- **Başlıklar:** JSON yanıtları `X-Content-Type-Options: nosniff` taşır.
75:Kampanyalar, yeniden eskiye. `limit` 1–100'dür, varsayılan 20; aralık dışı değer 20 sayılır. `next_cursor` boş değilse sonraki sayfa için `cursor` olarak gönderilir; çözülemeyen `cursor` 422 `VALIDATION_FAILED` döner. `status` isteğe bağlıdır ve durum listesinden biridir (`draft`, `approved`, `scheduled`, `sending`, `completed`, `completed_with_failures`); verilirse her sayfa yalnızca o durumdaki kampanyaları taşır, imleç de aynı süzgeçle kullanılır. Listede olmayan bir değer 422 `VALIDATION_FAILED` (`/status`) döner (D29).
375:## Sağlık uçları (iç ağ)
```

### Araç çağrısı: Bash

```
{
 "command": "grep -n '\"limit\"' -A4 backend/internal/api/*.go | grep -v _test | head",
 "description": "Check limit query parsing"
}
```

#### Araç sonucu

```
backend/internal/api/campaigns.go:269:	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
backend/internal/api/campaigns.go-270-	items, next, err := a.campaigns.List(r.Context(), limit, r.URL.Query().Get("cursor"), r.URL.Query().Get("status"))
backend/internal/api/campaigns.go-271-	if err != nil {
backend/internal/api/campaigns.go-272-		a.fail(w, r, err)
backend/internal/api/campaigns.go-273-		return
```

### Araç çağrısı: Bash

```
{
 "command": "sed -i '' \"s/\\`limit\\` 1–100'dür, varsayılan 20; aralık dışı değer 20 sayılır./\\`limit\\` 1–100'dür, varsayılan 20; aralık dışı ya da sayı olmayan değer 20 sayılır./\" docs/api.md && grep -c \"sayı olmayan değer 20\" docs/api.md",
 "description": "Refine limit wording"
}
```

#### Araç sonucu

```
1
[This command modified 1 file you've previously read: docs/api.md. Call Read before editing.]
```

### Araç çağrısı: SubagentHandback

```
{
 "message": "Yalnızca docs/api.md ve docs/requirements.md düzenlendi. Commit yapılmadı, docker ve make çalıştırılmadı, .env okunmadı. Her madde koda karşı doğrulandı. Not: çalışma ağacında başka dosyalar da değişmiş görünüyor (README, Makefile, backend testleri, architecture.md). Onlara dokunmadım; başka bir işten geliyorlar.\n\n**docs/api.md** (~/Desktop/case_study_claude/docs/api.md)\n- :20 Tekrar: \"oluşturma, onay ya da gönder\" → \"oluşturma, onay, gönder, planlama (`POST /schedule`) ya da plan iptali (`DELETE /schedule`)\". If-Match karşılaştırması ve kampanya kapsamı artık \"onay, gönder ve planlamada\" diyor (schedule.go:40 ve :85 withReplay kullanıyor).\n- :22 yeni madde: \"**Başlıklar:** JSON yanıtları `X-Content-Type-Options: nosniff` taşır.\" Dayanak: httpx.WriteJSON ve replay yolu, campaigns.go:127 ve :263.\n- :75 liste: \"`limit` 1–100'dür, varsayılan 20; aralık dışı ya da sayı olmayan değer 20 sayılır\" eklendi (handler Atoi hatasını yok sayıyor, service.go:347). Çözülemeyen `cursor` için 422 `VALIDATION_FAILED` eklendi (service.go:359).\n- :90 ayrıntı örneği: `\"schedule\": null, \"content_languages\": [\"tr\"], \"ab_test\": false` eklendi.\n- :104-108: örneğin sonuna `content: null`, `content_env`, `readiness` (CONTENT_REQUIRED engeliyle) ve `approval: null` eklendi. Hepsi Detail struct'ında, omitempty yok. Altına `content_languages`, `ab_test` ve `schedule` için birer satır ile \"yoksa `null` döner\" satırı geldi.\n- :209 içerik akışı: başlıklara `Cache-Control: no-cache` eklendi (content.go:139).\n- :215 field_delta: \"Türkçe dışındaki set… (`en__sms_text`)\" → \"`tr` dışındaki her set… (`en__…`, `tr_b__…`, `en_b__…`)\" (sets.go FieldName).\n- :244 PUT /content `variants`: kabul edilen anahtarlar `content_languages` ve `ab_test`'e göre belirleniyor: `en`, `tr_b`, `en_b`. Kampanyanın kullanmadığı set 422 alıyor (content.go:267 SetKeys).\n- :248 önizleme: `variant` artık `tr`, `en`, `tr_b` ya da `en_b` olabiliyor, A/B kolu dahil. `worst_cases` tr dışında kullanılan her seti taşıyor. Yeni hatalar: kitle yoksa 409 `SEGMENT_REQUIRED`, `user_id` pozitif tam sayı değilse 422 `VALIDATION_FAILED`.\n- :251 ve :254 önizleme örneği: worst_case'e `\"variant\": \"tr\"` eklendi; `recipient` artık `user_id` ve `variant` içeriyor.\n- :304 onay engelleri: `CONTENT_SETS_INCOMPLETE` ve `CAMPAIGN_SCHEDULED` eklendi (approve.go:152, repo.go:263).\n- :363 /events: başlığa \"`Cache-Control: no-cache`, `X-Accel-Buffering: no`\" eklendi (campaigns.go:414).\n- :375 yeni bölüm \"Sağlık uçları (iç ağ)\", Metrics'ten hemen önce:\n  - /healthz yanıtı `{\"status\":\"ok\",\"service\":\"api\"}`.\n  - /readyz yanıtı ok ise `\"checks\":{\"database\":\"ok\"}`. Başarısızsa 503, `\"status\":\"unavailable\"` ve `\"database\":\"fail\"`.\n  - nginx bu uçları yönlendirmiyor; web'in kendi /healthz'i nginx'in.\n  - Compose healthcheck'leri bu uçları kullanıyor.\n  - worker ve mock-provider aynı uçları sunuyor. mock-llm'de iki uç da yalnızca süreci yokluyor (mockllm.go:98-99, readyz = liveness).\n\n**docs/requirements.md** (~/Desktop/case_study_claude/docs/requirements.md)\n- :3 \"Faz 4 kapandı (2026-11-30, tag `faz-4`). Faz 1–4…\" → \"Faz 5 kapandı (2026-12-01, tag `faz-5`). Faz 1–5 kapanış kayıtları §8'de. Faz 6 (teslim) sürüyor.\" Tag faz-5 ve §8'deki Faz 5 kaydı var.\n- :14 \"Faz 2'de verildi\" → \"Faz 2'de başladı; D17–D31 Faz 3–5'te eklendi\". DECISIONS'ta D17–D31 başlıkları var.\n- :23 Gösterim'e eklendi: \"yapılmadı\": bilinçli olarak kapsam dışı bırakıldı; README'de geliştirme fırsatı.\n- :44 R9e \"sabit Türkçe şablonla\" → \"alıcının dilindeki sabit şablonla (D30)\" (render.go EmailBodyLang ve UnsubscribeLineLang).\n- :127-130 R56, R58, R59 ve R60 Durum: \"açık\" → \"yapılmadı\".\n- :169 Y15'e eklendi: \"D30'dan beri geri dönüş metni dile göredir (İngilizcede \"Valued customer\")\" (template.go:31).\n- :202 \"Kapsam dışı (README'de yazılacak)\" → \"(README'de: Bilinen sınırlamalar ve Geliştirme fırsatları)\".\n- :207 Risk 1, Go SDK kısmı: \"belgelenmemiş… kod fazında SDK deposundan doğrulanacak\" → geçmiş zaman. Yeni metin: \"Çözüldü: desteklenmeyen anahtar kelimeleri `jsonx.StripForAPI` ayıkladı; TestStripForAPIRemovesUnsupportedKeywords ve TestGoldenSegmentRequest doğruladı (D6).\" Fonksiyon jsonx.go:298'de, testler de var.\n- :208 \"İsteğe bağlı: … canlı deneme (sizin kararınız)\" → \"… canlı deneme yapılmadı: geliştirme ortamında key yoktu; README'de sınırlama olarak yazılı, `make smoke-live` ile key'i olan dener.\"\n\n**Bilerek dokunulmayanlar**\n- R41 durumu, R46–R51 durumları ve §8'deki Faz 5 kaydı, istediğin gibi.\n- §1–§7 taramasında kalanlar:\n  - R48(b) (:109) \"Faz 3'te kurulacak her hook…\": kabul kriteri metni ve R48 sana bırakılan satırlardan.\n  - R49(c) \"teslimden önce temiz klonda README adımları…\": henüz yapılmadı (Faz 6) ve R49 da sana bırakılanlardan.\n  - Y11 \"uyarlamalı yavaşlama Bonus\" ve Y18 \"iptal Bonus\": karar metni olarak doğru, iş yapılmadı.\n  - §3/1 \"gerçek yol canlı doğrulanamaz\": hâlâ doğru.\n  - Taramada kalan diğer \"-ecek/-acak\" eşleşmeleri (\"aşacaksa\", \"yeniden denenecek\") gelecek zaman bildirmiyor.\n- §5 Bonus sırası (R56 ve R59 \"Bonus sırası\"nda): plan geçmişi olarak bıraktım. İstersen yanlarına \"(yapılmadı)\" notu eklenebilir.\n\nTest riski: api.md'deki hata kodu ve metrics tablolarına dokunmadım. Yeni `make` hedefi eklemedim. requirements.md'nin durum değerlerini ayrıştıran bir test bulunmadı; docscheck bu dosyayı hariç tutuyor."
}
```

#### Araç sonucu

```
{"success":true,"message":"Report delivered to your caller."}
```
