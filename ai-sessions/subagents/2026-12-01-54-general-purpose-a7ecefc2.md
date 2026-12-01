# Ajan 54: general-purpose — Fix DECISIONS and architecture drift

Başlangıç 2026-12-01 16:00:25 · model claude-opus-5-5 · ana oturumdaki çağrı `toolu_01EMc6i8VYvQ3AvJRZTuarti`

## Görev · 2026-12-01 16:00:25

Edit ONLY two files in ~/Desktop/case_study_claude: DECISIONS.md and docs/architecture.md. Do not touch any other file, do not commit, do not run docker/make. Never read a file named .env. Language: Turkish, plain and short sentences, matching the surrounding style (tables stay tables; revisions are bullets starting "- **Revizyon (2026-12-01, Faz 6, doküman denetimi):** …"). Prefer fixing the stale sentence in place; add a short revision bullet only where the decision text itself (its Karar line) is outdated history worth keeping. Do not change the substance of any decision.

Verify each item against the code before editing (cited lines may have shifted by a few lines). Items:

architecture.md
1. :3 Belge durumu ends at Faz 4: add a sentence for Faz 5 (2026-12-01): §2–§6 and §10 updated for D25–D31 (metrics, chaos tests, scheduled send `scheduled` state, text sets, flow audit).
2. :5 "DECISIONS.md (D0–D24)" → "(D0–D31)".
3. §2 worker row (~:58) and diagram label: add "zamanı gelen planları başlatır (D28)".
4. §4.2 campaigns fields (~:332): add `send_at`, `schedule_estimate`, `schedule_failure` (migration backend/internal/migrations/00008_scheduled_send.sql), and also `content_languages`, `ab_test` (00009, 00010) and messages.variant / content_versions.variants if missing (check those migrations).
5. §4.2 CHECK (~:352) "beş durum" → six statuses incl. `scheduled`, plus constraint scheduled ⇒ send_at not null (00008).
6. §4.3 indexes: add `campaigns_due_idx (send_at) WHERE status='scheduled'` (check 00008 for exact name).
7. :486 §6 zombie row and :671 S15: "Metrikler (Faz 5) commit'ten sonra artacak" → "metrikler yalnızca commit'ten sonra artar (D12, D25)".
8. :566 "R28d ile eklenecek" → the web image build scans `dist` for key patterns and fails (web/Dockerfile, R28d); TestTheAPIKeyNeverLeaves covers logs/responses.
9. :721 "bugünkü README bu bölümü henüz içermiyor": README now has "Bilinen sınırlamalar" and "Geliştirme fırsatları". Read the current README.md (read only) and K6–K9 in that architecture section; rewrite the sentence to say which K items are in README; if K7 (~50 s outage → failed(exhausted)) or K9 (environment assumptions) are not in README, say "K7 ve K9 yalnızca burada" (I will add them to README myself — tell me in your report exactly what K7 and K9 say).

DECISIONS.md
10. :3 Belge durumu: Faz 5 added D25–D31; list Faz 5 revisions accurately (grep "Revizyon (2026-12-01" to get the decision ids).
11. Durum lines of D7, D9, D11, D18, D19, D20, D24 (and any other decision with a 2026-12-01 revision): append "2026-12-01'de revize edildi (Faz 5)".
12. D30 Bölme row (~:1052) still cites R53's "%2 içinde" criterion → bölme yaklaşık yarı yarıyadır; R53 buna göre revize edildi.
13. D24 Bedel (~:881) "Gerçek zamanlı hız ölçümü testlerde değil (R15a–c Faz 5)" → measured in make test (pacing and worker tests) and make chaos rate step.
14. D10 (~:426) and D13 (~:509): replay only for create/approve/send → also schedule and unschedule (api/schedule.go withReplay; D28, D31); replayed answer carries Idempotent-Replayed header (D31).
15. D2 Karar (~:110) old formula/“göreli bekler”: add pointer that the Faz 5 revision changed it (DB clock mapped to worker clock, `greatest(tat, app_now()+lead)`, 25 ms lead; see dispatch/ratelimit.go, dispatch/clock.go). Same for Review sorusu 3 (~:1098) "worker'lar göreli bekler" → slot is mapped from the shared DB clock to the worker's clock.
16. D8 (~:365) "Bonus durumlar (scheduled, cancelled) sonradan eklenebilir" → scheduled added (D28); cancelled yok.
17. D9 (~:405) Playwright "eklendiğinde e2e adıyla" → `make e2e` (D27).
18. D17 (~:687) seed phones "varsayım" → D11 revision verified with BTK report.
19. D18 (~:721) CI "dört iş" → seven jobs: lint, make test, compose smoke, browser test, chaos, image scan, secret scan (.github/workflows/ci.yml).
20. D20 table Refusal fallback row (~:779): Karar column says Açık, alternatif Kapalı → Karar: Kapalı (varsayılan, `on` ile açılır; revizyon 2026-12-01), Alternatif: Açık.
21. D24 table Deneme kaydı (~:875) "başlangıç (DB saati)" → isteğin çıktığı an, uygulama saatinde (provider/client.go WroteHeaders; D24 revision).
22. D28 Başlatma row (~:983) "FOR UPDATE" → "FOR UPDATE SKIP LOCKED; geri çekilmedeki planlar atlanır (D31)".
23. D31 (~:1155): add "**Durum:** Kabul (2026-12-01)." and "**İlgili:** R14, R20, R33, R35, R39, D1, D2, D5, D7, D13, D24, D28, D29." lines at its end; and if D31 sits after the "Review soruları"/"Bağımsız tasarım incelemesi" sections, move the whole D31 section to directly after D30 (keep content identical).
24. D21 (~:817) "canlı smoke testinde (R28f, Faz 6)": `make smoke-live` exists since Faz 5; rewrite to say smoke-live exists and the real-key run was never done (no key).

Also grep both files for other "Faz 5'te", "Faz 6'da", "eklenecek", "yapılacak", "sonra eklenebilir" future-tense statements that are now done, fix those you can verify, and list any you were unsure about.

Report (Turkish, short): a list of every edit (file:line, before → after, one line each) and anything you skipped and why, plus the exact text of K7 and K9.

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
 "command": "cd ~/Desktop/case_study_claude; wc -l DECISIONS.md docs/architecture.md; sed -n 1,8p docs/architecture.md; sed -n 1,6p DECISIONS.md; grep -n \"Revizyon (2026-12-01\" DECISIONS.md | cut -c1-120; grep -n \"^## \\|^### D\\|^## D\" DECISIONS.md"
}
```

#### Araç sonucu

```
    1205 DECISIONS.md
     721 docs/architecture.md
    1926 total
# Mimari — Smart Campaign Composer

**Belge durumu:** Kabul edildi (Faz 2, 2026-11-28; D0). 2026-11-29'da §10 (teslim garantileri) eklendi. Aynı gün bağımsız tasarım incelemesinin bulgularıyla (B1–B15) §2–§6 ve §10 güncellendi; kayıt DECISIONS.md'nin sonunda. Ardından §2–§5 ve §7 genişletildi: bileşen sınırları, iki sequence diyagramı, ER diyagramıyla kısıt, indeks ve sürüm tabloları, geçiş tabloları, güvenlik sınırları ve secret'lar. Faz 3'te §2, §4.2 ve §7.4 uygulamadaki ölçümlerle düzeltildi (D16, D17). Faz 4'te (2026-11-30) uçtan uca akışla birlikte §2–§7 ve §10 uygulamaya göre güncellendi: kesin uçlar ve SSE olayları, LLM istemcisi, gönderim hattı, gönderde dondurulan kitle ve worker'da genişletme (D19–D24).

- Kararların gerekçesi ve alternatifleri: [DECISIONS.md](../DECISIONS.md) (D0–D24). Uçların kesin sözleşmesi: [api.md](api.md).
- Gereksinimler: [requirements.md](requirements.md) (R1–R61, Y1–Y25).

## 1. Özet
# Teknik Kararlar

**Belge durumu:** Kabul edildi (Faz 2, 2026-11-28). D0–D15'in hepsi kabul edildi. D2'de veritabanı satırı bilinçli olarak tutuldu; review notu D2'de. 2026-11-29: D1–D4 revize edildi (kayıp ve çift gönderim senaryoları: architecture.md §10). Aynı gün bağımsız tasarım incelemesinin bulgularıyla D1–D6, D8–D10, D12, D13 ve D15 revize edildi (bölüm: [Bağımsız tasarım incelemesi](#bağımsız-tasarım-incelemesi-2026-11-29)). Mimari genişletmenin ardından D16 (çalışma zamanı sınırları) eklendi ve D13 revize edildi. Faz 3'te D17 (iskelet) ve D18 (gizli bilgi korumaları ve CI) eklendi; D16 uygulamadaki ölçümlerle düzeltildi. Faz 4'te D19 (API sözleşmesi), D20 (LLM istemcisi ve çalıştırma döngüsü), D21 (mock-llm ve api-smoke), D22 (içerik ve doğruluk kontrolleri), D23 (akışlı içerik üretimi) ve D24 (gönderim hattı, iki kontrol, asenkron genişletme) eklendi; Faz 5'te D25 (gözlem), D26 (dayanıklılık testleri), D27 (tarayıcı testi), D28 (zamanlanmış gönderim), D29 (arayüz düzeni ve görsel sistem) ve D30 (metin setleri: kullanıcının diline göre içerik) eklendi; D0, D1, D2, D3, D4, D5, D6, D7, D8, D10, D13, D14, D15, D16, D19, D20, D21, D22 ve D24 revize edildi.

- Mimari: [docs/architecture.md](docs/architecture.md)
- Gereksinimler: [docs/requirements.md](docs/requirements.md) (R1–R61, Y1–Y25)
134:- **Revizyon (2026-12-01, Faz 4 kapanış incelemesinin bulgusu):** Bir slot, istek ve ardından gelebilecek durum s
135:- **Revizyon (2026-12-01, Faz 5, M4 CI koşuları ve kullanıcı kararı): slotlar veritabanı saatinde, her worker'
265:- **Revizyon (2026-12-01, Faz 5, M4, R3c):** Değer listesinin uzunluğu, şehir yazımları koda çevrilip tekrarla
336:- **Revizyon (2026-12-01, Faz 5, D31):** Hub veritabanını okuyamazsa son anlık görüntüyü bir kez `stale: true
378:- **Revizyon (2026-12-01, Faz 5, D28):** Kampanyaya `scheduled` durumu eklendi: `approved → scheduled` (planla), `
412:- **Revizyon (2026-12-01, Faz 5): istisna.** LLM üretimine istemci başına hız sınırı (D19) api sürecinin ken
471:- **Revizyon (2026-12-01, Faz 5, R19f):** Seed telefonları `+90 500 0xx xx xx` bloğundadır; bunun hiçbir aboneye
538:- **Revizyon (2026-12-01, Faz 5, M4 kod incelemesi): Arayüz aynı ilkelere uyar.**
546:- **Revizyon (2026-12-01, Faz 5, D31):** Tekrar edilen yanıt `Idempotent-Replayed: true` başlığını taşır; g�
733:- **Revizyon (2026-12-01, Faz 5): imaj taraması (R36a) ve sandbox kararı.**
759:- **Revizyon (2026-12-01, Faz 5, R36g, planın 11. kararı ve M3 incelemesi): LLM üretimine istemci başına hız s
792:- **Revizyon (2026-12-01, Faz 5, kullanıcı kararı):** Refusal fallback'in varsayılanı `off`. Geliştirme ortam�
884:- **Revizyon (2026-12-01, Faz 5, kullanıcı kararı): zaman damgaları kesin anlardan.** CI'da tüm seed'e gönderi
899:- **Revizyon (2026-12-01, Faz 5):** `make chaos`'un hız adımı, sağlayıcının hata oranlarını adım boyunca d
900:- **Revizyon (2026-12-01, Faz 5, M4 CI koşusu): send-check iki tarafın tepe değerini yazar.** M4'ün CI koşusund
923:- **Revizyon (2026-12-01, Faz 5, R32d, planın 1. kararı):** Kampanya sayfasında "AI kayıtları" bölümü. `GET 
944:- **Revizyon (2026-12-01, Faz 5, M4, CI bulgusu): provider-down adımında enjekte hatalar kapalı.**
1023:- **Revizyon (2026-12-01, ikinci geçiş):** Ana akış tarayıcıda baştan sona ve hata senaryolarıyla (`[mock:u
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

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; grep -n \"Faz 5\\|2026-12-01\" DECISIONS.md | cut -c1-160; echo ---; grep -n \"^\\*\\*Durum\\|^- \\*\\*Durum\\|Durum:\\*\\*\" DECISIONS.md | cut -c1-200"
}
```

#### Araç sonucu

```
3:**Belge durumu:** Kabul edildi (Faz 2, 2026-11-28). D0–D15'in hepsi kabul edildi. D2'de veritabanı satırı bilinçli olarak tutuldu; review notu D2'de. 20
34:| D20 | LLM istemcisi ve çalıştırma döngüsü | SDK v2 beta, ortamdan okumayan istemci; retry ≤ 2, onarım ≤ 2, ≤ 5 çağrı; refusal fallback var
134:- **Revizyon (2026-12-01, Faz 4 kapanış incelemesinin bulgusu):** Bir slot, istek ve ardından gelebilecek durum sorgusu (son belirsiz denemede, D4) kiran
135:- **Revizyon (2026-12-01, Faz 5, M4 CI koşuları ve kullanıcı kararı): slotlar veritabanı saatinde, her worker'da aynı anda.**
157:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).
265:- **Revizyon (2026-12-01, Faz 5, M4, R3c):** Değer listesinin uzunluğu, şehir yazımları koda çevrilip tekrarlar katlanmadan önce, gönderildiği hâl
267:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).
305:  - Sunucu tarafı refusal fallback'i ertelenmedi: Faz 4 planının 3. kararıyla açıktı (`LLM_REFUSAL_FALLBACK=on`, beta `server-side-fallback-2026-07-0
336:- **Revizyon (2026-12-01, Faz 5, D31):** Hub veritabanını okuyamazsa son anlık görüntüyü bir kez `stale: true` ile yayınlar; ilk başarılı okuma i
378:- **Revizyon (2026-12-01, Faz 5, D28):** Kampanyaya `scheduled` durumu eklendi: `approved → scheduled` (planla), `scheduled → approved` (iptal ya da ba�
379:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).
412:- **Revizyon (2026-12-01, Faz 5): istisna.** LLM üretimine istemci başına hız sınırı (D19) api sürecinin kendi saatiyle çalışır. Sınır veritab
471:- **Revizyon (2026-12-01, Faz 5, R19f):** Seed telefonları `+90 500 0xx xx xx` bloğundadır; bunun hiçbir aboneye ait olmadığı Faz 3'te bir varsayımd
538:- **Revizyon (2026-12-01, Faz 5, M4 kod incelemesi): Arayüz aynı ilkelere uyar.**
545:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).
546:- **Revizyon (2026-12-01, Faz 5, D31):** Tekrar edilen yanıt `Idempotent-Replayed: true` başlığını taşır; gövde değişmez. Arayüz bu başlıkta k
731:- **Açık:** (c) sandbox önerisi kullanıcının kararını bekliyordu; Faz 5'te kapalı kalmasına karar verildi (aşağıdaki revizyon).
733:- **Revizyon (2026-12-01, Faz 5): imaj taraması (R36a) ve sandbox kararı.**
735:  - **İlk koşunun bulguları (2026-12-01):** Kendi Go imajlarımızda (distroless) HIGH ya da CRITICAL yok. web (nginx Alpine) 6 HIGH. postgres 7 HIGH (Al
738:  - **(c) Claude Code sandbox'ı (kullanıcı kararı, Faz 5 planının 12. kararı):** Kapalı kalır. Faz 5'in Docker ağırlıklı işiyle (Docker soketi
759:- **Revizyon (2026-12-01, Faz 5, R36g, planın 11. kararı ve M3 incelemesi): LLM üretimine istemci başına hız sınırı.**
779:| Refusal fallback | Açık (Faz 5'te varsayılanı kapalıya çevrildi; aşağıdaki revizyon); `LLM_REFUSAL_FALLBACK=off` kapatır. Yedek modelin çıktı
792:- **Revizyon (2026-12-01, Faz 5, kullanıcı kararı):** Refusal fallback'in varsayılanı `off`. Geliştirme ortamında API key yoktu ve beta alanı gerçe
881:- **Bedel:** api-smoke ve CI üç gönderimle (örnek brief, demo brief ve 7.035 mesajlık bütün seed) yaklaşık 2 dk uzar (verify'da api-smoke yaklaşı
884:- **Revizyon (2026-12-01, Faz 5, kullanıcı kararı): zaman damgaları kesin anlardan.** CI'da tüm seed'e gönderimde send-check sağlayıcının kaydınd
899:- **Revizyon (2026-12-01, Faz 5):** `make chaos`'un hız adımı, sağlayıcının hata oranlarını adım boyunca dışa aktarır. Önceden worker'ı yenid
900:- **Revizyon (2026-12-01, Faz 5, M4 CI koşusu): send-check iki tarafın tepe değerini yazar.** M4'ün CI koşusunda (ce6d5c1) demo gönderiminde sağlayı
908:- **Bağlam:** R22 ve R32b `/metrics`'i ister. Kullanıcı isteği (Faz 5): metrics'te gönderimin yanında LLM tarafı da görünsün. Y20 Prometheus/Grafa
918:| `first_event_ms` (R32a) | Akışlı çağrının ilk baytına kadarki süre yazılır; akışsız çağrıda NULL | — | Sütun vardı ama hiç yazılmı
923:- **Revizyon (2026-12-01, Faz 5, R32d, planın 1. kararı):** Kampanya sayfasında "AI kayıtları" bölümü. `GET /api/campaigns/{id}/llm-calls` kampanyan
924:- **Durum:** Kabul (2026-12-01; Faz 5 planının 5. kararı).
944:- **Revizyon (2026-12-01, Faz 5, M4, CI bulgusu): provider-down adımında enjekte hatalar kapalı.**
950:- **Durum:** Kabul (2026-12-01; Faz 5 planının 6. ve 9. kararları; aynı gün M4'te revize edildi).
972:- **Durum:** Kabul (2026-12-01; Faz 5 planının 7. kararı).
995:- **Durum:** Kabul (2026-12-01; kullanıcının seçtiği bonus).
1001:- **Bağlam:** Faz 5'in sonunda arayüz işlevsel ama zayıftı: tek uzun sayfa, adım duygusu yok, bütün düğmeler aynı koyu gri, kitle ve gönderim s
1023:- **Revizyon (2026-12-01, ikinci geçiş):** Ana akış tarayıcıda baştan sona ve hata senaryolarıyla (`[mock:uninterpretable]`, `rate_limited`, `strea
1027:- **Durum:** Kabul (2026-12-01; kullanıcı taslağı onayladı).
1066:- **İnceleme düzeltmeleri (2026-12-01, kullanıcının seçtikleri):**
1076:- **A/B inceleme düzeltmeleri (2026-12-01, kullanıcının seçtikleri):**
1084:- **Durum:** Kabul (2026-12-01; kullanıcının seçtiği bonus).
1157:**Bağlam:** Faz 5'in sonunda kullanıcı akışın "patlayabileceği" yerleri sordu. Dört salt okunur denetim (arayüz, canlı durum ve API, gönderim ha
1197:**Kod incelemesi (2026-12-01):** code-reviewer denetim değişikliklerinde kritik ve yüksek bulgu bulmadı; 7 orta, 10 düşük. Kullanıcı üç grubu se
1199:**Faz 5 kapanış incelemesi (2026-12-01):** Fazın 178 kod dosyasında kritik ve yüksek bulgu yok; 3 orta, 3 düşük yeni bulgu. Kullanıcı üç ortay�
---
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
 "command": "cd ~/Desktop/case_study_claude; sed -n 1086,1205p DECISIONS.md"
}
```

#### Araç sonucu

```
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

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; sed -n 10,48p DECISIONS.md | cut -c1-200"
}
```

#### Araç sonucu

```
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
| D20 | LLM istemcisi ve çalıştırma döngüsü | SDK v2 beta, ortamdan okumayan istemci; retry ≤ 2, onarım ≤ 2, ≤ 5 çağrı; refusal fallback varsayılan kapalı (Faz 5); kira + CAS | Kabu
| D21 | mock-llm ve api-smoke | Wire uyumlu mock, gerçek API'nin 400'leri, Türkçe beyin, `[mock:<senaryo>]` yönergesi | Kabul |
| D22 | İçerik ve doğruluk kontrolleri | Kitlenin en kötü durumunda sınırlar, tek geçişli render, normalleştirilmiş olgularla R12 uyarıları | Kabul |
| D23 | Akışlı içerik üretimi | POST + SSE olay kataloğu, artımlı alan ayrıştırıcı, bayt sayan zamanlayıcılar | Kabul |
| D24 | Gönderim hattı ve iki kontrol | Deneme kaydı, dashboard'da istek/sn ve gönderildi/sn, demo brief, send-check; gönderde dondurulan kitle ve worker'da genişletme (R14a) | Kabul |
| D25 | Gözlem: metrics ve loglar | api ve worker'da iç ağdan `/metrics`; olay sayaçları korunan yazımdan sonra, kuyruk gauge'ları DB'den; LLM serileri api'de; `make metrics` | Kabul |
| D26 | Dayanıklılık testleri | `make test`'te kesilebilir TCP proxy ve kill -9 benzeri worker çökmesi; S1–S39'un her biri etiketli bir testle | Kabul |
| D27 | Tarayıcıda uçtan uca test | Playwright, web konteynerinin ağında; örnek brief'ten `Tamamlandı`'ya tek senaryo, gönderim sırasında api yeniden başlatma; CI işi ve verify'ın 5. adı
| D28 | Zamanlanmış gönderim | Yeni durum `scheduled` ve `send_at`; worker her saniye zamanı geleni Gönder gibi başlatır (o anın kitlesi), iptal ve iki worker arasında tek kazanan; İstanbul 
| D29 | Arayüz düzeni ve görsel sistem | Adım çubuğu, iki sütun (iş ve özet), kitle hunisi, yazarken önizleme; gönderim başlayınca dashboard üstte, kurulum katlanır; renk belirteçleri,
| D30 | Metin setleri: kullanıcının diline göre içerik ve A/B varyantları | Kampanya Türkçenin yanında İngilizce de yazılabilir; model iki seti tek çağrıda yazar, her set ayrı doğrulan
| D31 | Akış denetimi: takılma, veri kaybı ve canlı durum | Worker döngüleri panikte ölmez; başarısız kampanya ve plan geri çekilir; dispatcher'da DB süre sınırı; bayat kural kimseyi s

---
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; sed -n 30,75p docs/architecture.md; grep -n \"worker\" docs/architecture.md | sed -n 1,40p | cut -c1-180"
}
```

#### Araç sonucu

````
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
3:**Belge durumu:** Kabul edildi (Faz 2, 2026-11-28; D0). 2026-11-29'da §10 (teslim garantileri) eklendi. Aynı gün bağımsız tasarım incelemesinin bulgularıyla (B1–B15) §
15:Seçilen: **A** (D0). API ve worker aynı Go binary'sinden ayrı konteynerler olarak çalışır.
30:      worker["worker, N replika<br/>genişletme, kiralama,<br/>render, hız slotu,<br/>gönderim, finalizer"]
46:  worker -->|"uygulama rolü"| pg
49:  worker -->|"HTTP +<br/>Idempotency-Key"| mp
58:| `worker` (Go, aynı imaj, N replika) | Gönderi kabul edilen kampanyanın mesaj satırlarını oluşturur (genişletme). Mesajları kiralar; izni yeniden kontrol eder, içeri�
62:| `migrate-seed` (tek seferlik iş) | Şemayı kurar, deterministik seed'i yükler ve her açılışta zaman damgalarını bugüne kaydırır. api ve worker bunun bitmesini bekl
99:   - partinin bütün mesajları için kanalın hız sınırı satırından tek ifadeyle slot alır (boştaki kanalda ilk slot şimdiden 25 ms sonra). Slotlar veritabanı saatin
100:   - her mesaj slotunu zamanlayıcıyla bekler; kanal başına en fazla 64 eşzamanlı istek açılır; istek hakkı alındıktan sonra 5 ms'den geç kalan ya da worker'ın ken
105:12. **Gözlem:** api ve worker'da `/healthz`, `/readyz` ve iç ağdan `/metrics` (R22, D25). Seri listesi `docs/api.md`'de; `make metrics` ikisini basar.
172:  participant K as worker (N replika)
192:    loop Her worker döngüsü
332:| `campaigns` | Kampanya, güncel sürümler, onay kaydı | `id`, `brief`, `channels` (kanal seti), `cta_url`, `status`, `version`, `segment_version_id`, `content_version_id`. 
403:| `lease_token`, `next_attempt_at` | `messages` | Her kiralamada yeni token | Sonuç yazımı `WHERE lease_token = $t` | Zombi worker'ın sonucu ezmesi (S15) |
426:  scheduled --> sending: zamanı gelince worker başlatır
439:| `approved → sending` | `POST /send` (`If-Match`) | Sürüm güncel; dondurulan kitle en az bir kişi (R4e) | Kanal başına kitle listesi (`send_audiences`) aynı transacti
441:| `scheduled → approved` | `DELETE /schedule` (`If-Match`) ya da worker | İptalde sürüm güncel; worker'da başlama anında ulaşılabilir kimse yok | İptalde plan silini
442:| `scheduled → sending` | Worker (saniyede bir) | Hâlâ `scheduled` ve `send_at` geçti (sistem kapalıyken geçtiyse açılınca) | Gönder ile aynı: o anın kitlesi dondu
485:| Postgres | Erişilemez ya da yanıt vermez | `/readyz` 503; worker'lar bekler. Dispatcher'ın her DB çağrısı (hazırlık, slot, bir sonuç yazımı denemesi) 10 sn ile s�
486:| Takılan (zombi) worker | Kirası dolan worker uyanıp daha yeni bir sonucu ezer | Her sonuç yazımı `WHERE lease_token = $t AND status = 'in_flight'` koşuluyla yapılır;
488:| Hız sınırı ile hat | Slotlar düzgün aralıklı ama gönderimler kümelenir (GC, yeni bağlantı, DB tur süresi) | Slot zamanı DB saatindedir; her worker onu kendi saa
490:| Kampanyanın bitmemesi | Son iki mesaj aynı anda biter, iki worker da diğerini bitmemiş görür; ya da mesajlar henüz oluşmadan kampanya "bitmemiş mesajı yok" görün�
496:| Worker'da panik ya da tekrar eden hata | Bir kampanya ya da mesaj worker'ı düşürür ya da arkasındakileri bekletir | Döngü turları, kanal turları ve mesaj goroutine'
559:| Abonelikten çıkma HMAC anahtarı (D15) | `.env`; yoksa compose varsayılanı | `api`, `worker` | Loglar ve frontend; dışarıya yalnızca türetilmiş token çıkar |
576:| Compose ağları | `core` (`internal: true`): bütün servisler, internete çıkış yok. `edge`: yalnızca `web` (host portu için) ve `api` (Claude'a çıkış için). İki
592:| aktarıcı (worker içinde, lider) | Outbox satırlarını ve zamanı gelen retry'ları Stream'e taşır. |
593:| `worker` | Stream'den okur, durumu Postgres'te CAS ile kilitler, Lua'dan slot alır, sağlayıcıyı çağırır, sonucu Postgres'e yazar, mesajı onaylar (`XACK`); 30 sn son
596:- **Veri akışı:** Onaya kadar A ile aynı. Gönder transaction'ı mesajları ve outbox'ı yazar. Sonra sırayla: aktarıcı → Stream → worker'lar → Postgres'te durum �
609:| Kuyruğa alma ile durum geçişi | Kampanya satırı iş kaydıdır; worker aynı Postgres'te genişletir (outbox yok) | Outbox + aktarıcı + mutabakat |
623:2. **Günde milyonlarca mesaj:** `messages` günlük bölümlenir; temizlik `DELETE` yerine bölüm düşürülerek yapılır. Sayımlar replikadan okunur; worker'lar LISTEN/NO
660:| S9 | API gönder transaction'ının ortasında, ya da worker genişletmenin ortasında çöker | Kayıp / çift | Durum geçişi, dondurulan kitle ve idempotency kaydı aynı
671:| S15 | Takılan ("zombi") worker uyanıp eski sonucu yazar | Yanlış durum / çift sayım | Yazım kira token'ına bağlı: eski token hiçbir satırı güncellemez, sonuç a
672:| S16 | Zombi worker ile yeni worker aynı mesajı aynı anda gönderir | Çift | Mock anahtarı alır almaz ayırtır; ikinci istek 409 ("işleniyor") ya da ilk kabulün tekra
673:| S17 | İki worker aynı mesajı kiralamaya çalışır | Çift | Tek `UPDATE … FOR UPDATE SKIP LOCKED` (D1) | Yalnızca biri alır |
674:| S18 | Sağlayıcı 30 sn'lik kiradan uzun süre yanıt vermez | Çift | HTTP zaman aşımı (5 sn) kiradan kısa; kira dolup başka bir worker mesajı alsa bile aynı anahtar
679:| S37 | Slot beklemesi kiradan uzun sürer (çok worker, büyük parti) | Çift | Slotun zamanı kiranın bitişinden sonraysa worker mesajı bırakır (D2) | Mesaj tek worker'
700:| S31 | Postgres kısa süre erişilemez | Kayıp / çift | API `/readyz`'de 503 döner; worker sonucu kira bitene kadar yazmayı dener; olmazsa mesaj yeniden kiralanır ve ayn
701:| S32 | API, gönderim sürerken yeniden başlar | — | Dağıtım worker'da yapılır, API'ye bağlı değil | Etkisiz |
713:| K3 | Slot beklemesi kiradan uzun sürerse mesaj iki worker'da işlenir | Çift gönderimi yalnızca sağlayıcının tekilleştirmesi önler | Düzeltildi (D2): slot kiranın
````

## Ajan · 2026-12-01 16:00:44

Now view the §4.2 tables and around.

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; sed -n 325,400p docs/architecture.md; ls backend/internal/migrations/"
}
```

#### Araç sonucu

````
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
````

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal/migrations; cat 00008_scheduled_send.sql; grep -v \"^\\s*--\" 00009_content_languages.sql 00010_ab_test.sql | head -60"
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
00009_content_languages.sql:
00009_content_languages.sql:ALTER TABLE campaigns ADD COLUMN content_languages text[] NOT NULL DEFAULT '{tr}'
00009_content_languages.sql:    CONSTRAINT campaigns_content_languages_check
00009_content_languages.sql:    CHECK (content_languages IN ('{tr}'::text[], '{tr,en}'::text[]));
00009_content_languages.sql:
00009_content_languages.sql:ALTER TABLE content_versions ADD COLUMN variants jsonb NOT NULL DEFAULT '{}'
00009_content_languages.sql:    CONSTRAINT content_versions_variants_check
00009_content_languages.sql:    CHECK (jsonb_typeof(variants) = 'object' AND variants - 'tr_b' - 'en' - 'en_b' = '{}'::jsonb
00009_content_languages.sql:        AND (NOT variants ? 'tr_b' OR (variants -> 'tr_b') ?& ARRAY['sms_text', 'email_subject', 'email_body']) AND (NOT variants ? 'en' OR (variants -> 'en') ?& ARRAY['sms_text', 'email_subject', 'email_body']) AND (NOT variants ? 'en_b' OR (variants -> 'en_b') ?& ARRAY['sms_text', 'email_subject', 'email_body']));
00009_content_languages.sql:
00009_content_languages.sql:ALTER TABLE messages ADD COLUMN variant text NOT NULL DEFAULT 'tr'
00009_content_languages.sql:    CONSTRAINT messages_variant_check
00009_content_languages.sql:    CHECK (variant IN ('tr', 'tr_b', 'en', 'en_b'));
00010_ab_test.sql:
00010_ab_test.sql:ALTER TABLE campaigns ADD COLUMN ab_test boolean NOT NULL DEFAULT false;
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; python3 - <<'EOF'\np='docs/architecture.md'\ns=open(p).read()\ndef r(a,b,n=1):\n    global s\n    c=s.count(a)\n    assert c==n,(a,c)\n    s=s.replace(a,b)\nr(\"worker ve genişletme (D19–D24).\\n\",\"worker ve genişletme (D19–D24). Faz 5'te (2026-12-01) §2–§6 ve §10, D25–D31'e göre güncellendi: metrikler, dayanıklılık testleri, zamanlanmış gönderim ve `scheduled` durumu, metin setleri ve akış denetimi.\\n\")\nr(\"[DECISIONS.md](../DECISIONS.md) (D0–D24)\",\"[DECISIONS.md](../DECISIONS.md) (D0–D31)\")\nr('render, hız slotu,<br/>gönderim, finalizer\"]','render, hız slotu,<br/>gönderim, finalizer,<br/>zamanı gelen planlar\"]')\nr(\"Kampanyaları tamamlayan süpürmeyi (finalizer) de yürütür. |\",\"Kampanyaları tamamlayan süpürmeyi (finalizer) de yürütür; zamanı gelen planları başlatır (D28). |\")\nr(\"`send_started_at`, `expanded_at` (worker mesajları oluşturunca; D24)\",\"Zamanlanmış gönderim (D28): `send_at` (planlanan an; başlamadan sonra da kalır, iptal siler), `schedule_estimate` (planlamadaki kitle tahmini), `schedule_failure` (plan neden başlamadan `approved`'a döndü; yalnızca `audience_empty`). `send_started_at`, `expanded_at` (worker mesajları oluşturunca; D24)\")\nr(\"  - `status` yalnızca tanımlı beş durumdan biri; `version > 0`.\",\"  - `status` yalnızca tanımlı altı durumdan biri (`draft`, `approved`, `scheduled`, `sending`, `completed`, `completed_with_failures`); `version > 0`.\\n  - `scheduled` durumunda `send_at` dolu (D28).\")\nr(\"| `campaigns` | `send_started_at` WHERE `status = 'sending'` AND `expanded_at IS NULL` | Kısmi indeks | Genişletilecek kampanyalar, eskiden yeniye (D24) |\\n\",\"| `campaigns` | `send_started_at` WHERE `status = 'sending'` AND `expanded_at IS NULL` | Kısmi indeks | Genişletilecek kampanyalar, eskiden yeniye (D24) |\\n| `campaigns` | `campaigns_due_idx`: `send_at` WHERE `status = 'scheduled'` | Kısmi indeks | Zamanı gelen planlar (D28) |\\n\")\nopen(p,'w').write(s)\nEOF\ngrep -n \"beş\\|Metrikler (Faz 5)\\|R28d\\|henüz içermiyor\\|Faz 5'te\\|Faz 6\\|eklenecek\\|yapılacak\\|eklenebilir\\|sonra eklen\" docs/architecture.md | cut -c1-300"
}
```

#### Araç sonucu

```
Traceback (most recent call last):
  File "<stdin>", line 8, in <module>
  File "<stdin>", line 6, in r
AssertionError: ('worker ve genişletme (D19–D24).\n', 0)
352:  - `status` yalnızca tanımlı beş durumdan biri; `version > 0`.
486:| Takılan (zombi) worker | Kirası dolan worker uyanıp daha yeni bir sonucu ezer | Her sonuç yazımı `WHERE lease_token = $t AND status = 'in_flight'` koşuluyla yapılır; 0 satır etkilenirse sonuç atılır. Metrikler (Faz 5) commit'ten sonra artacak. |
491:| Limitin hatta aşılması | NFD karakterler, altbilgi ya da uzun ad doğrulamadan sonra eklenir | Girdi NFC'ye normalize edilir; kod noktası sayılır. Ortak test vektörleri kullanılır. Kitledeki en uzun değerler ve altbilgiyle render edilmiş hâl onayda doğrulanır (Y4). Gönderimde me
558:| `ANTHROPIC_API_KEY` | `.env`; isteğe bağlı, yoksa mock-llm kullanılır | Yalnızca `api` | Loglar, hata yanıtları, `llm_calls`, frontend, imajlar, repo (R28d) |
566:- **Loglar:** slog işleyicisi kimlik bilgisi adlı alanları (`authorization`, `password`, `secret`, `token`, API ya da HMAC key) tümüyle gizler. Telefon ve e-posta adlı alanları maskeler: e-posta ilk harfini ve alan adını, telefon son iki hanesini korur (R36e, D16). SDK'nın istek dökü
681:| S39 | Mesaj satırı yeniden oluşturulur (ör. ileride eklenecek bir "yeniden gönder" özelliği) | Çift | Mesaj kimliği (kampanya, kanal, alıcı) üzerinden UUIDv5; abonelikten çıkma token'ı mesaj kimliğinden HMAC. Anahtar da baytlar da değişmez; mock ilk kabulü tekrarlar (D3, D15
715:| K5 | Mesaj UUID'si rastgele; satır yeniden oluşturulursa yeni anahtar doğar | İleride eklenecek bir "yeniden gönder" özelliğinde çift gönderim | Düzeltildi (D3): mesaj kimliği deterministik, UUIDv5 (S39) |
721:K6–K9, README'nin son hâline (Faz 6) "Bilinen sınırlamalar" bölümü olarak taşınacak; bugünkü README bu bölümü henüz içermiyor.
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; sed -n 3p docs/architecture.md | tail -c 300; sed -n 560,570p docs/architecture.md; sed -n 669,672p docs/architecture.md; sed -n 705,721p docs/architecture.md"
}
```

#### Araç sonucu

```
§2, §4.2 ve §7.4 uygulamadaki ölçümlerle düzeltildi (D16, D17). Faz 4'te (2026-11-30) uçtan uca akışla birlikte §2–§7 ve §10 uygulamaya göre güncellendi: kesin uçlar ve SSE olayları, LLM istemcisi, gönderim hattı, gönderde dondurulan kitle ve worker'da genişletme (D19–D24).
| Veritabanı rol parolaları | `.env`; yoksa compose varsayılanı | Yalnızca o rolü kullanan konteyner | Loglar; DB portu yayınlanmaz |

- **`.env`'siz açılış (R42a, D16):** Key yoksa mock-llm kullanılır. HMAC anahtarı ve DB parolaları için compose'taki varsayılanlar açıkça "yalnızca yerel demo" diye adlandırılır. DB portu yayınlanmadığı ve tek açık port `127.0.0.1`'e bağlı olduğu için bu değerler host dışından kullanılamaz.
  - Alternatif: migrate-seed ilk açılışta rastgele değerler üretip bir volume'de saklar. Repoda varsayılan kalmaz; ama kurulum karmaşıklaşır ve volume silinince abonelikten çıkma token'ları değişir.
- **Repo:** `.env` git dışında; `.env.example` yalnızca yer tutucu içerir (R28a). Commit'lerden önce gizli bilgi taraması yapılır (R36a).
- **Konteynerler:** Her servise yalnızca gereken secret verilir; compose'ta servis başına `environment` kullanılır, tüm servislere ortak bir `env_file` verilmez. Backend ve web build bağlamları `.env` dosyalarını dışarıda bırakır (`TestDockerignoresKeepEnvFilesOut`); build argümanlarında secret yok.
- **Loglar:** slog işleyicisi kimlik bilgisi adlı alanları (`authorization`, `password`, `secret`, `token`, API ya da HMAC key) tümüyle gizler. Telefon ve e-posta adlı alanları maskeler: e-posta ilk harfini ve alan adını, telefon son iki hanesini korur (R36e, D16). SDK'nın istek dökümü kapalıdır. Log redaksiyonu `logx` testleriyle sınanır; frontend derleme çıktısında key deseni taraması R28d ile eklenecek.
- **Teslim:** `ai-sessions/` altındaki oturum dışa aktarımları göndermeden önce API key, şifre ve kişisel bilgiden temizlenir.

### 7.4 Ağ, veritabanı ve servis sınırları

| S13 | Worker isteği gönderir, yanıt gelmeden ölür | Çift | Mesaj yeniden kiralanır (`crash_count` artar); aynı anahtar ve aynı baytlarla gönderilir; mock ilk kabulü tekrarlar (D3) | Tek kabul, `sent` (yalnızca idempotent sağlayıcıyla, K8) |
| S14 | Worker yanıtı alır, sonucu yazmadan ölür | Çift | S13 ile aynı | Tek kabul (yalnızca idempotent sağlayıcıyla, K8) |
| S15 | Takılan ("zombi") worker uyanıp eski sonucu yazar | Yanlış durum / çift sayım | Yazım kira token'ına bağlı: eski token hiçbir satırı güncellemez, sonuç atılır; metrikler (Faz 5) commit'ten sonra artacak (D1, D12) | Durum bozulmaz |
| S16 | Zombi worker ile yeni worker aynı mesajı aynı anda gönderir | Çift | Mock anahtarı alır almaz ayırtır; ikinci istek 409 ("işleniyor") ya da ilk kabulün tekrarını alır (D3) | Tek kabul (yalnızca idempotent sağlayıcıyla, K8) |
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
 "command": "cd ~/Desktop/case_study_claude; grep -n \"^#\" README.md; awk '/Bilinen sınırlamalar/,/Geliştirme fırsatları/' README.md | head -80"
}
```

#### Araç sonucu

````
1:# Smart Campaign Composer
18:## Hızlı başlangıç
40:## Mimari özet
88:## Health check ve metrics
121:## LLM: gerçek model ve sahte model
150:## Gönderim ve hız sınırı
187:## Zamanlanmış gönderim
201:## Kullanıcının diline göre içerik ve A/B
222:## Testler ve doğrulama
254:## Ekran görüntüleri
275:## Bilinen sınırlamalar
298:## Geliştirme fırsatları
323:## Ortam değişkenleri
345:## Komutlar
366:## Repo düzeni
386:## Claude ile geliştirme
397:## Geliştirme
3. [Bilinen sınırlamalar](#bilinen-sınırlamalar) ve [Geliştirme fırsatları](#geliştirme-fırsatları).
- Kazanan seçilmez (bkz. [Bilinen sınırlamalar](#bilinen-sınırlamalar)).

**Nasıl denenir:** İngilizce seçeneğini (ve isterseniz A/B'yi) açın, kitleyi ve içeriği üretin, "Önizle"de dili İngilizce olan bir alıcı seçin. Gönderimden sonra:

```bash
make psql
```

Açılan psql'de `SELECT variant, count(*) FROM messages WHERE campaign_id = '<id>' GROUP BY 1;` her setin mesajlarını sayar.

## Testler ve doğrulama

| Komut | Ne yapar |
|---|---|
| `make test` | Backend (gerçek Postgres, `-race`) ve frontend (Vitest) testleri; internetsiz bir Docker ağında, API key'siz. Yaklaşık 2–3 dk |
| `make lint` | golangci-lint, ESLint, vue-tsc, actionlint |
| `make smoke` | Çalışan yığının sağlığı (yukarıda) |
| `make api-smoke` | Örnek ve demo brief'i çalışan yığında nginx üzerinden API'ye koşar: sayılar referans SQL'le, onay, gönder, `completed`, send-check; sonda bütün seed'e gönderin ≤ 500 ms olduğu |
| `make e2e` | Tarayıcı testi (Playwright): örnek brief'i yeni kampanya sayfasından `Tamamlandı`'ya götürür; gönderim sırasında api yeniden başlatılır, dashboard kendiliğinden döner; sonra send-check |
| `make chaos` | Çalışan yığını bilerek bozar, her adımı send-check'le bitirir (aşağıda) |
| `make scale-check` | 100.000 kullanıcıyla ayrı bir yığında sayım ve kuyruğa alma süresi |
| `make verify` | Sırayla lint, test, yığın sağlığı, api-smoke ve tarayıcı testi; ilk hatada durur |

Test kapsamı:
- **Senaryolar:** architecture.md'deki 39 kayıp ve çift gönderim senaryosunun her birinin etiketli bir testi var. Worker'ı kill -9 gibi durduran ve bağlantıları kesen test altyapısı kullanılır (D26).
- **Uçtan uca:** örnek brief'in tam yığında uçtan uca testi var (R44).
- **Ortak vektörler:** Go ve Vitest aynı Türkçe metin vektörlerini kullanır.

**`make chaos` adımları:**
- **rate:** hatalar kapalı, iki worker, aynı anda iki kampanya. Kanal başına hiçbir 1 sn'de 100'den fazla istek yok; ortalama ≥ 80/sn.
- **kill-worker:** gönderimin yaklaşık %30'unda worker `kill -9` ile durdurulur ve yeniden başlar; uçuştaki mesajlar kira dolunca yeniden alınır.
- **provider-down:** sağlayıcı 30 sn durur; mesajlar tekrar denenerek tamamlanır.
- **db-down:** Postgres 20 sn durur; o sırada API 503 döner, sonra kendiliğinden toparlanır.
- **all-fail:** sağlayıcı her isteği reddeder; her mesaj 6. denemede `failed`, kampanya `completed_with_failures`, sonsuz tekrar yok.

**Son ölçümler** (2026-12-01; ayrıntı ve koşu numaraları [requirements.md §8](docs/requirements.md)'de):
- `make verify` 5/5 geçti; `make test` üç ardışık koşuda yeşil (30 Go paketi, 210 web testi).
- CI'da chaos: iki worker ve iki kampanyada kanal başına tepe 91/sn, ortalama 89,4/sn, sağlayıcının kendi 429'u 0. Kesinti ve çökme adımlarında kayıp ve çift 0.
- `make scale-check` (yerel arm64, 100.000 kullanıcı): bütün tabanın sayımı 0,96 sn (sınır 2 sn); 139.454 mesaj gönderden 0,36 sn sonra kuyruktaydı (sınır 30 sn).

**CI:** Her push ve PR'da yedi iş koşar: `make lint`, `make test`, compose smoke (`.env`'siz up, smoke, api-smoke ve sahte modele karşı smoke-live), tarayıcı testi, `make chaos`, `make image-scan` ve `make secrets-scan`.

## Ekran görüntüleri

Sayfa düzeni (D29):
- Üstte adım çubuğu (Brief → Kitle → İçerik → Onay → Gönderim).
- Solda üzerinde çalışılan adım, sağda gidecek kişi sayıları ve onayı bekleten engeller.
- İçerik yazılırken yanında SMS balonu ve e-posta kartı olarak görünür.
- Gönderim başlayınca dashboard sayfanın başına geçer.
- Arayüz sistemin açık ya da koyu temasını izler.

> **Ekran görüntüleri sahte modelle alınmıştır.** Kitle kuralı ve metinler mock-llm'in ürettiğidir; gerçek Claude'un çıktısı farklı olabilir.

| Kitle | İçerik |
|---|---|
| ![Kitle: kural ve kanal başına erişim](docs/img/02-kitle.png) | ![İçerik: akarak gelen ve doğrulanan metin](docs/img/03-icerik.png) |

| Onay | Gönderim |
|---|---|
| ![Onay](docs/img/04-onay.png) | ![Dashboard: tamamlanan gönderim](docs/img/05-gonderim.png) |

Telefon genişliğinde: [kampanya sayfası](docs/img/06-telefon-kampanya.png), [kampanya listesi](docs/img/07-telefon-liste.png). Yeni kampanya sayfası: [docs/img/01-yeni-kampanya.png](docs/img/01-yeni-kampanya.png). Görüntüler `make screenshots` ile aynı tarayıcı akışından üretilir.

## Bilinen sınırlamalar

- **Gerçek Claude API'siyle hiç denenmedi.** Geliştirme ortamında API key yoktu. Bütün testler, ekran görüntüleri ve ölçümler sahte modelle (mock-llm) alındı.
  - **Doğrulananlar:**
    - Giden istekler Messages API'nin dokümante biçimine uyuyor: golden request testleri ve mock-llm'in taklit ettiği 400 kuralları.
    - Akış olay dizisi, akış ortasında hata, `max_tokens` ve `refusal` ele alınıyor.
    - Retry, onarım ve zaman aşımları her hata sınıfında çalışıyor.
    - Çıktı ne olursa olsun doğrulayıcılardan geçiyor.
  - **Doğrulanamayanlar:**
    - gerçek modelin bu prompt'larla ürettiği kuralların ve metinlerin kalitesi;
    - gecikme ve token sayıları;
    - refusal fallback'in beta alanının API'de kabul edilip edilmediği (bu yüzden varsayılan kapalı).
  - Key'i olan [yukarıdaki](#llm-gerçek-model-ve-sahte-model) `make smoke-live` ile dener.
- **A/B'de kazanan seçilmiyor.** Sahte sağlayıcı açılma ve tıklama verisi üretmiyor; kollar yalnızca gönderildi, başarısız ve atlandı olarak sayılır. Kitle kişiye göre md5 ile bölünür. Küçük kitlede kollar birkaç puan sapabilir; bu sapma dashboard'da görünür.
- **"Gönderildi", sağlayıcının kabulüdür, teslim değil (D12).** Teslim raporu (webhook) yok.
- **Giriş ve rol yetkisi yok (D10).** Uygulama yalnızca 127.0.0.1'e açılır; CSRF ve DNS rebinding'e karşı Origin, Host ve `Idempotency-Key` kontrolleri var. Hazırlayan ve onaylayan ayrımı (dört göz) yok.
````

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; sed -n 286,322p README.md"
}
```

#### Araç sonucu

```
    - refusal fallback'in beta alanının API'de kabul edilip edilmediği (bu yüzden varsayılan kapalı).
  - Key'i olan [yukarıdaki](#llm-gerçek-model-ve-sahte-model) `make smoke-live` ile dener.
- **A/B'de kazanan seçilmiyor.** Sahte sağlayıcı açılma ve tıklama verisi üretmiyor; kollar yalnızca gönderildi, başarısız ve atlandı olarak sayılır. Kitle kişiye göre md5 ile bölünür. Küçük kitlede kollar birkaç puan sapabilir; bu sapma dashboard'da görünür.
- **"Gönderildi", sağlayıcının kabulüdür, teslim değil (D12).** Teslim raporu (webhook) yok.
- **Giriş ve rol yetkisi yok (D10).** Uygulama yalnızca 127.0.0.1'e açılır; CSRF ve DNS rebinding'e karşı Origin, Host ve `Idempotency-Key` kontrolleri var. Hazırlayan ve onaylayan ayrımı (dört göz) yok.
- **Sağlayıcı sahte; test ortamında veritabanımızı paylaşır.** Sahte sağlayıcı anahtar deposunu ve istek kaydını aynı Postgres'te, ayrı şemada tutar. `make chaos`'un db-down adımında sağlayıcı da kayıt yazamaz; o adımda istek sayısı karşılaştırılmaz.
- **Doğruluk kontrollerinin dil sınırı.** Tarih ve "son gün" kontrolleri yalnızca Türkçe ifadeleri tanır. Oran, tutar, bağlantı ve kupon kontrolleri iki dilde de çalışır. Yazıyla yazılmış sayılar tanınmaz.
- **Zamanlanmış gönderimin dakikliği ölçülmedi.** Worker saniyede bir kontrol eder. Testler saati ileri alarak çalışır; gerçek başlama sapması (hedef ±5 sn) ayrıca ölçülmedi.
- **Uyku ve saat sıçraması.** Docker'ın sanal makinesi askıya alınıp uyandığında (ör. dizüstünün kapağı kapanınca) veritabanı saati ileri atlar. O anda süren bir gönderimde hız sınırı aşılabilir ve bazı mesajlar 5 dk sınırını geçip başarısız olabilir. Bir kez gözlendi; normal çalışmada olmayan bir durum olduğu için düzeltilmedi.
- **İmaj taraması yalnızca zafiyetlere bakar.** Git geçmişi ve dosyalar gitleaks ile gizli bilgi için taranır; imajların içi gizli bilgi için taranmaz.
- **Çekirdek paketlerin test kapsamı:** segment %80, content %91, dispatch %80, llm %90; `jsonx` %69 (hedef %70).

## Geliştirme fırsatları

**Sektörde olup kapsam dışı bırakılanlar:**
- **Kendine test gönderimi:** Onaydan önce metnin pazarlamacının kendi telefonuna ve adresine gönderilmesi. Bugün yalnızca ekranda önizleme var.
- **Kişi başına sıklık sınırı:** Aynı kişiye belirli bir sürede en fazla N mesaj. Bugün iki ayrı kampanya aynı kişiye arka arkaya gidebilir.
- **Sessiz saatler:** Gece saatlerinde gönderimin ertelenmesi. Bugün gönderim, ya da planlanan an, saate bakmaz.
- **İYS ve SMS'teki ret talimatı:**
  - Türkiye'de ticari ileti için İleti Yönetim Sistemi'ne (İYS) kayıtlı izin ve SMS'te ücretsiz ret yolu gerekir.
  - Bugün izin seed'deki bir alandır; İYS sorgusu yok.
  - SMS'teki ret metni yalnızca isteğe bağlı sabit altbilgiyle (`SMS_FOOTER`) eklenebilir. E-postada abonelikten çıkma bağlantısı var; sayfa bir demo.
- **Türkçe karakterlerin SMS uzunluğuna etkisi:**
  - ş, ğ, ı gibi harfler içeren bir SMS gerçek operatörde UCS-2'ye düşer: parça başına 70 karakter (birleşik mesajda 67).
  - Bugün sınır 160 kod noktasıdır ve parça sayısı arayüzde yalnızca bilgi olarak gösterilir.
  - Maliyet hesabı, GSM-7'ye uygun yazım önerisi ya da parça sınırı yok.

**Yapılmayan bonuslar ve sonraki adımlar:**
- Gönderim sürerken kampanya iptali.
- Teslim raporu simülasyonu (webhook ile delivered/undelivered).
- LLM değerlendirme seti (golden brief'lerle doğruluk oranı).
- Rol bazlı yetki.
- A/B için açılma ve tıklama verisiyle kazanan seçimi.
- Gerçek bir sağlayıcı adaptörü.
- Akış denetiminin dördüncü grubundan kalanlar (D31): İngilizce binlik ayırıcı, içerik sorunlarının sayısına sınır ve benzerleri.
- **Ölçek:** Bugünkü tasarım tek Postgres ile kanal başına 100/sn hedefini karşılıyor. Milyonlarca kişi için kuyruğun bölümlenmesi ve hız sınırının dağıtık bir sayaca taşınması [architecture.md §9](docs/architecture.md)'da tartışılıyor.
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; grep -n -i \"idempoten\\|kesinti\\|exhausted\\|fsync\\|synchronous\" README.md | cut -c1-250"
}
```

#### Araç sonucu

```
60:| `mock-provider` | SMS/e-posta sağlayıcısı taklidi: idempotency anahtarı, bilerek üretilen hatalar, kendi 100/sn sınırı, inceleme ucu |
74:  - Mesaj başına deterministik idempotency anahtarı.
82:  - Kullanıcı eylemleri `If-Match` (sürüm) ve `Idempotency-Key` taşır.
249:- CI'da chaos: iki worker ve iki kampanyada kanal başına tepe 91/sn, ortalama 89,4/sn, sağlayıcının kendi 429'u 0. Kesinti ve çökme adımlarında kayıp ve çift 0.
290:- **Giriş ve rol yetkisi yok (D10).** Uygulama yalnızca 127.0.0.1'e açılır; CSRF ve DNS rebinding'e karşı Origin, Host ve `Idempotency-Key` kontrolleri var. Hazırlayan ve onaylayan ayrımı (dört göz) yok.
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; python3 - <<'EOF'\np='docs/architecture.md'\ns=open(p).read()\ndef r(a,b,n=1):\n    global s\n    c=s.count(a)\n    assert c==n,(a,c)\n    s=s.replace(a,b)\nr(\"worker'da genişletme (D19–D24).\\n\",\"worker'da genişletme (D19–D24). Faz 5'te (2026-12-01) §2–§6 ve §10, D25–D31'e göre güncellendi: metrikler, dayanıklılık testleri, zamanlanmış gönderim ve `scheduled` durumu, metin setleri ve akış denetimi.\\n\")\nr(\"[DECISIONS.md](../DECISIONS.md) (D0–D24)\",\"[DECISIONS.md](../DECISIONS.md) (D0–D31)\")\nr('render, hız slotu,<br/>gönderim, finalizer\"]','render, hız slotu,<br/>gönderim, finalizer,<br/>zamanı gelen planlar\"]')\nr(\"Kampanyaları tamamlayan süpürmeyi (finalizer) de yürütür. |\",\"Kampanyaları tamamlayan süpürmeyi (finalizer) de yürütür; zamanı gelen planları başlatır (D28). |\")\nr(\"`send_started_at`, `expanded_at` (worker mesajları oluşturunca; D24)\",\"Zamanlanmış gönderim (D28): `send_at` (planlanan an; başlamadan sonra da kalır, iptal siler), `schedule_estimate` (planlamadaki kitle tahmini), `schedule_failure` (plan neden başlamadan `approved`'a döndü; yalnızca `audience_empty`). `send_started_at`, `expanded_at` (worker mesajları oluşturunca; D24)\")\nr(\"  - `status` yalnızca tanımlı beş durumdan biri; `version > 0`.\",\"  - `status` yalnızca tanımlı altı durumdan biri (`draft`, `approved`, `scheduled`, `sending`, `completed`, `completed_with_failures`); `version > 0`.\\n  - `scheduled` durumunda `send_at` dolu (D28).\")\nr(\"| `campaigns` | `send_started_at` WHERE `status = 'sending'` AND `expanded_at IS NULL` | Kısmi indeks | Genişletilecek kampanyalar, eskiden yeniye (D24) |\\n\",\"| `campaigns` | `send_started_at` WHERE `status = 'sending'` AND `expanded_at IS NULL` | Kısmi indeks | Genişletilecek kampanyalar, eskiden yeniye (D24) |\\n| `campaigns` | `campaigns_due_idx`: `send_at` WHERE `status = 'scheduled'` | Kısmi indeks | Zamanı gelen planlar (D28) |\\n\")\nr(\"0 satır etkilenirse sonuç atılır. Metrikler (Faz 5) commit'ten sonra artacak. |\",\"0 satır etkilenirse sonuç atılır. Metrikler yalnızca commit'ten sonra artar (D12, D25). |\")\nr(\"sonuç atılır; metrikler (Faz 5) commit'ten sonra artacak (D1, D12)\",\"sonuç atılır; metrikler yalnızca commit'ten sonra artar (D1, D12, D25)\")\nopen(p,'w').write(s)\nEOF\ngrep -n \"dist\\|key deseni\\|TestTheAPIKeyNeverLeaves\" web/Dockerfile; grep -rn \"func TestTheAPIKeyNeverLeaves\" backend | head"
}
```

#### Araç sonucu

```
25:    if grep -rEl 'sk-ant-[A-Za-z0-9_-]{8,}|ANTHROPIC_API_KEY' dist; then echo 'API key pattern in dist' >&2; exit 1; fi
32:COPY --from=build /app/dist /usr/share/nginx/html
backend/internal/api/logs_test.go:95:func TestTheAPIKeyNeverLeaves(t *testing.T) {
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; sed -n 85,100p backend/internal/api/logs_test.go; sed -n 20,26p web/Dockerfile"
}
```

#### Araç sonucu

```
			sawGiven = true
		}
	}
	if !sawGiven {
		t.Error("the X-Request-ID from nginx was not used")
	}
}

// R28d, R26d: with a key the provider refuses (401), the key appears in no
// log line, no error response and no call record.
func TestTheAPIKeyNeverLeaves(t *testing.T) {
	d := testdb.Seeded(t)
	key := "sk-" + "ant-" + strings.Repeat("q7", 20) // fake, built at runtime
	buf := &syncBuffer{}
	s := startWith(t, d, testkit.Options{APIKey: key, Log: slog.New(slog.NewJSONHandler(buf, nil))})
	id := s.create(sampleBrief).body["id"].(string)

# R28d: the bundle must never carry an API key or the key's variable name;
# the build fails when it does.
FROM source AS build
RUN npm run build && \
    if grep -rEl 'sk-ant-[A-Za-z0-9_-]{8,}|ANTHROPIC_API_KEY' dist; then echo 'API key pattern in dist' >&2; exit 1; fi
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; python3 - <<'EOF'\np='docs/architecture.md'\ns=open(p).read()\ndef r(a,b,n=1):\n    global s\n    c=s.count(a)\n    assert c==n,(a,c)\n    s=s.replace(a,b)\nr(\"Log redaksiyonu `logx` testleriyle sınanır; frontend derleme çıktısında key deseni taraması R28d ile eklenecek.\",\"Log redaksiyonu `logx` testleriyle sınanır. web imajının derlemesi `dist`'i key desenine ve key'in değişken adına karşı tarar, bulursa başarısız olur (`web/Dockerfile`, R28d). Key'in loglara, hata yanıtlarına ve çağrı kayıtlarına sızmadığını `TestTheAPIKeyNeverLeaves` sınar.\")\nr(\"K6–K9, README'nin son hâline (Faz 6) \\\"Bilinen sınırlamalar\\\" bölümü olarak taşınacak; bugünkü README bu bölümü henüz içermiyor.\",\"README'de \\\"Bilinen sınırlamalar\\\" ve \\\"Geliştirme fırsatları\\\" bölümleri var. K6 orada (\\\"Geliştirme fırsatları\\\", kişi başına sıklık sınırı). K7, K8 ve K9 yalnızca burada.\")\nopen(p,'w').write(s)\nEOF\ngrep -n \"Faz 5'te\\|Faz 6\\|eklenecek\\|yapılacak\\|eklenebilir\\|ileride\\|Faz 5)\" docs/architecture.md | cut -c1-250"
}
```

#### Araç sonucu

```
3:**Belge durumu:** Kabul edildi (Faz 2, 2026-11-28; D0). 2026-11-29'da §10 (teslim garantileri) eklendi. Aynı gün bağımsız tasarım incelemesinin bulgularıyla (B1–B15) §2–§6 ve §10 güncellendi; kayıt DECISIONS.md'nin sonunda. Ardınd
442:| `approved → scheduled` | `POST /schedule` (`If-Match`; `{send_at}`) | Sürüm güncel; `send_at` en az 1 dk, en fazla 30 gün ileride (DB saati) | `send_at` ve o anki tahmini kitle yazılır; onay korunur; sürüm değişmez (D28) |
683:| S39 | Mesaj satırı yeniden oluşturulur (ör. ileride eklenecek bir "yeniden gönder" özelliği) | Çift | Mesaj kimliği (kampanya, kanal, alıcı) üzerinden UUIDv5; abonelikten çıkma token'ı mesaj kimliğinden HMAC. Anahtar da baytlar 
717:| K5 | Mesaj UUID'si rastgele; satır yeniden oluşturulursa yeni anahtar doğar | İleride eklenecek bir "yeniden gönder" özelliğinde çift gönderim | Düzeltildi (D3): mesaj kimliği deterministik, UUIDv5 (S39) |
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; grep -n \"henüz\\|şimdilik\\|ileride\\|sonraki faz\\|Faz [3-6]\" docs/architecture.md | grep -v \"^3:\" | cut -c1-250"
}
```

#### Araç sonucu

```
98:   - hazırlık: 5 kez çöken mesajı göndermez, belirsiz sonuç kuralına verir (D4); izni ve adresi yeniden okur, kalkanları `skipped(no_consent | invalid_contact)` yapar (R6c). Belirsiz denemesi olan mesaj yeniden gönderilmez, sağlayıcın
442:| `approved → scheduled` | `POST /schedule` (`If-Match`; `{send_at}`) | Sürüm güncel; `send_at` en az 1 dk, en fazla 30 gün ileride (DB saati) | `send_at` ve o anki tahmini kitle yazılır; onay korunur; sürüm değişmez (D28) |
492:| Kampanyanın bitmemesi | Son iki mesaj aynı anda biter, iki worker da diğerini bitmemiş görür; ya da mesajlar henüz oluşmadan kampanya "bitmemiş mesajı yok" görünür | Ayrı, idempotent finalizer süpürmesi (CAS). Finalizer yalnızc
683:| S39 | Mesaj satırı yeniden oluşturulur (ör. ileride eklenecek bir "yeniden gönder" özelliği) | Çift | Mesaj kimliği (kampanya, kanal, alıcı) üzerinden UUIDv5; abonelikten çıkma token'ı mesaj kimliğinden HMAC. Anahtar da baytlar
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; sed -n 100,158p DECISIONS.md"
}
```

#### Araç sonucu

```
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
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude/backend/internal; grep -n \"greatest\\|lead\\|25\" dispatch/ratelimit.go | head -20; ls dispatch/clock.go; grep -n \"withReplay\" api/*.go | head; grep -n \"SKIP LOCKED\" campaign/*.go | head; grep -n \"WroteHeaders\" provider/client.go | head -3"
}
```

#### Araç sonucu

```
38:// from lead after now if that is later, so that the first slot of an idle
41:func Reserve(ctx context.Context, db DB, channel string, n int, interval, lead time.Duration) (Slots, error) {
45:		SET tat = greatest(tat, clock.app_now() + $4::bigint * interval '1 microsecond')
50:		channel, n, interval.Microseconds(), lead.Microseconds()).Scan(&start, &at)
63:type ReserveFunc func(ctx context.Context, db DB, channel string, n int, interval, lead time.Duration) (Slots, error)
67:const slotLead = 25 * time.Millisecond
dispatch/clock.go
api/campaigns.go:94:// withReplay runs a side effect and its idempotency record in one
api/campaigns.go:98:func (a *API) withReplay(w http.ResponseWriter, r *http.Request, scope string, body []byte, run func(tx pgx.Tx) (idem.Stored, error)) {
api/campaigns.go:176:	a.withReplay(w, r, "POST /api/campaigns/"+id+"/approve", body, func(tx pgx.Tx) (idem.Stored, error) {
api/campaigns.go:203:	a.withReplay(w, r, "POST /api/campaigns/"+id+"/send", body, func(tx pgx.Tx) (idem.Stored, error) {
api/schedule.go:40:	a.withReplay(w, r, "POST /api/campaigns/"+id+"/schedule", body, func(tx pgx.Tx) (idem.Stored, error) {
api/schedule.go:85:	a.withReplay(w, r, "DELETE /api/campaigns/"+id+"/schedule", body, func(tx pgx.Tx) (idem.Stored, error) {
campaign/expand.go:80:		ORDER BY send_started_at, id LIMIT 1 FOR UPDATE SKIP LOCKED`, string(Sending), skip).
campaign/schedule.go:168:		WHERE id = $1 AND status = ANY($2::text[]) AND send_at <= clock.app_now() FOR UPDATE SKIP LOCKED`,
95:		WroteHeaders: func() { sent.CompareAndSwap(0, time.Now().UnixNano()) },
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; grep -n \"Idempotent-Replayed\\|idem\\.\\(Begin\\|Lookup\\|Run\\)\" backend/internal/api/*.go | grep -v _test | head; sed -n 420,440p DECISIONS.md; sed -n 500,546p DECISIONS.md"
}
```

#### Araç sonucu

```
backend/internal/api/campaigns.go:103:		outcome, stored, err := idem.Begin(r.Context(), tx, scope, key, hash)
backend/internal/api/campaigns.go:135:const ReplayedHeader = "Idempotent-Replayed"
backend/internal/api/campaigns.go:229:		outcome, stored, err := idem.Begin(r.Context(), tx, createScope, key, hash)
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
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; sed -n 360,414p DECISIONS.md; sed -n 465,473p DECISIONS.md"
}
```

#### Araç sonucu

```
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

  - **Dağılım:** Örnek brief için kanal başına yaklaşık 150–400 erişilebilir kişi.
- **Gerekçe:** Olay tablosu "son N gün" koşulunu genel tutar ve örnek brief'in olay ve zaman penceresi koşullarını doğal ifade eder.
  - (b) yalnızca önceden seçilmiş pencereleri destekler.
  - (c) tip ve indeks avantajını kaybettirir.
- **Bedel:** Olay tablosu ve indeksi.
- **İlgili:** R6, R8, R10, R19, R30, R54.
- **Revizyon (2026-12-01, Faz 5, R19f):** Seed telefonları `+90 500 0xx xx xx` bloğundadır; bunun hiçbir aboneye ait olmadığı Faz 3'te bir varsayımdı. Şimdi kaynakla doğrulandı: BTK'nın kamuya açık numaralandırma raporunda ("Numara Yönetim Sistemi Numaralandırma Raporu", rapor tarihi 30/11/2026, https://www.btk.gov.tr/s3/web-btk-site/uploads/ntsfiles/NPR.pdf; bağlantı https://btk.gov.tr/en/numbers-allocated-to-operators sayfasında) 311 mobil numara bloğu var. Önekleri 501, 505–507, 530–549, 551–555, 559, 572, 574, 575 ve 582; 500 ile başlayan blok yok, yani 500 hiçbir işletmeciye tahsis edilmemiş. Seed'in telefonları gerçek bir aboneye ulaşamaz; zaten hiçbir mesaj gerçek bir sağlayıcıya gitmez (R14d). Blok ileride tahsis edilirse bu kontrol yeniden yapılmalı.
- **Durum:** Kabul (2026-11-28).
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; grep -n \"varsayım\" DECISIONS.md | sed -n 1,20p | cut -c1-220; grep -n \"dört iş\\|Faz 6\\|eklenecek\\|yapılacak\\|eklenebilir\\|R28f\" DECISIONS.md | cut -c1-260"
}
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; sed -n 715,725p DECISIONS.md; sed -n 812,820p DECISIONS.md; sed -n 873,882p DECISIONS.md; sed -n 980,986p DECISIONS.md; sed -n 1048,1056p DECISIONS.md; grep -n \"^  [a-z-]*:$\\|^  [a-z-]*:\" .github/workflows/ci.yml | head -20"
}
```

#### Araç sonucu

```
130:- **Revizyon (2026-11-29, bağımsız inceleme):** Önceki metinde slotlar ayırtıldıktan sonra mesaj başına DB işi yapılıyor, havuz boyutu tanımsız kalıyordu. "En fazla 96" sınırı da sıfır gecikme dal
471:- **Revizyon (2026-12-01, Faz 5, R19f):** Seed telefonları `+90 500 0xx xx xx` bloğundadır; bunun hiçbir aboneye ait olmadığı Faz 3'te bir varsayımdı. Şimdi kaynakla doğrulandı: BTK'nın kamuya açık num
687:| Seed telefonları | `+90 500 0xx xx xx` bloğu | Gerçek operatör blokları | Resmî kurgusal blok bulunamadı. Abone kısmı 0 ile başladığı için kullanımda olmadığı varsayılır; bu bir varsayım, doğr
1136:| B4 | Slotlar ayırtıldıktan sonra mesaj başına DB işi yapılıyordu; havuz boyutu tanımsızdı. "En fazla 96" sınırı sıfır gecikme dalgalanması varsayıyordu (R15a, R15c). | Orta | İzin ve render slot
365:    - Bonus durumlar (`scheduled`, `cancelled`) sonradan eklenebilir.
734:  - **Tarama:** `make image-scan` ve CI'daki `image scan` işi, yığının imajlarını Trivy 0.76.2 (digest'le sabit) ile tarar: compose'un derlediği backend ve web imajları ile sabitlenmiş postgres. İmaj tar'a kaydedilip salt okunur bağlanır; tara
817:- **Bedel:** Beyin bir model değildir; README sınırlarını yazar. Mock'un kuralları gerçek API'den ayrışabilir; ayrışma ancak key'le koşan canlı smoke testinde (R28f, Faz 6) görülür.
1008:| Başlık | Kampanyanın adı yok; sayfa brief'in ilk cümlesiyle, en çok 80 kod noktası, kelimede kesilerek başlar (`campaignTitle`) | Ad alanı eklemek | Veri modeli ve API değişmez; ad ileride eklenebilir |
1017:| Sıradaki adım | Özet sütunu adımları bir yapılacaklar listesi olarak gösterir ve tek bir "Sıradaki adım" bağlantısı verir (Kitleyi çıkar, İçeriği üret, Onayla: önce N uyarıyı kabul edin, Gönderin ya da planlayın). Model çalış�
1019:| Bekleme ve hata | Model beklenirken dönen simge ve süre; içerik akarken taslak, düzenleyiciyle aynı SMS balonu ve e-posta kartında yazılır (sonuç gelince yerleşim kaymaz); "yorumlanamadı" hatası brief'i açan bir düğme verir; içerik hatas
1045:| Arayüz | Brief kartında ve yeni kampanya formunda "İngilizce konuşanlara İngilizce metin gönder". İçerik adımında set sekmeleri (Türkçe, İngilizce); akış sırasında sekme yazılan seti izler; kayıt bütün setleri tek PUT'la gönderir; 
1109:   - Kalite için: key ile tek komutluk smoke test (R28f) ve golden brief değerlendirme seti (R59, bonus).
```

#### Araç sonucu

```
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
  - Her senaryo önce bir yanıt planına dönüşür; plan JSON ya da SSE olarak yazılır. Akıştan önceki hatalar (429, 529, 5xx) iki biçimde de HTTP hatasıdır.
  - İçerik beyni: brief'in tonu ("samimi" → sen, "resmi" ya da hiçbiri → siz), sepet ifadesi ve indirimi; SMS ve konu, zarftaki en uzun değerlerle sınıra sığan ilk şablon. İndirimi SMS'te "%30", gövdede "yüzde 30" diye yazar.
  - Yeni senaryolar: `wrong_discount` ve `invented_link` (R12 uyarılarını canlı göstermek için, kullanıcı isteği), `sms_too_long`, `sms_too_long_once`, `unknown_variable`, `stream_error`, `stream_error_once`, `cut`, `slow_stream`, `slow_thinking`, `stall`, `ping_gap`.
  - Akış senaryoları yalnızca akışlı çağrıyı etkiler; stream'siz kitle adımı normal yanıt alır. Böylece senaryo, arayüzde içerik adımına kadar gelinip görülebilir.
  - api-smoke v3: nginx üzerinden içerik akışı (en az 5 `field_delta`, ilk ve son bayt arasında ≥ 1 sn), örnek brief'te uyarı 0, en kötü durumda SMS ≤ 160 ve konu ≤ 80, iki R12 senaryosunun uyarıları.
- **Bedel:** Beyin bir model değildir; README sınırlarını yazar. Mock'un kuralları gerçek API'den ayrışabilir; ayrışma ancak key'le koşan canlı smoke testinde (R28f, Faz 6) görülür.
- **Revizyon (2026-11-30, Faz 4 M4):** mock-provider tamamlandı: anahtar başına rezervasyon (30 sn'de devralma, token'la kabul); `H(tohum, anahtar, deneme)` ile deterministik hatalar (%5 503, %3 429 ve `Retry-After: 1–3`, %1 kabulden sonra geç yanıt); 50–500 ms gecikme; kendi sınırı (kanal başına herhangi bir 1 sn'de 100; aşan istek 429, gövde kodu `rate_limited`, enjekte 429'un kodu `injected_429`, `request_log`'da ayrı sonuçlar); durum ucu (`GET /v1/messages/{key}`) ve inceleme ucu (`GET /v1/inspect`). Kayıtlar varış zamanıyla yazılır. api-smoke v4: örnek brief onay, gönder ve `completed`'a gider; demo brief binlerce mesajla gönderilir ve dashboard'un istek/sn'si örneklenir; sonda bütün seed'e gönderin süresi ölçülür (R14a); üçünde de send-check koşar (D24).
- **Revizyon (2026-11-30, M4 kod incelemesi):** Senaryolu testler için mock-provider'a bir ret hatası eklendi (`FaultReject`: 422 `invalid_recipient`). Yalnızca test planıyla seçilir, yüzdelerle hiç üretilmez.
- **İlgili:** R2b, R24b, R27, R28e, R29, R30, R42c; D6, D9, D20.
| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| Deneme kaydı | `send_attempts` (00005): mesaj, deneme no, kampanya, kanal, başlangıç (DB saati), süre, HTTP durumu, sonuç, sağlayıcı kodu. Sonuç yazımıyla aynı ifadede, yalnızca token'lı yazım bir satır değiştirirse eklenir | Mesaja `last_attempt_at` sütunu | Bir mesajın birkaç denemesi aynı pencereye düşebilir; sütun onları tek sayar. Kayıt ayrıca R17d'yi ve sağlayıcı günlüğüyle "istek = deneme" karşılaştırmasını verir |
| Dashboard'daki hız | Kanal başına iki sayı: istek/sn (tekrarlar dahil, sınırın saydığı; ≈ 90) ve gönderildi/sn (kabuller; %9 hata enjeksiyonuyla ≈ 82) | Yalnızca gönderildi/sn | Sınır istekleri sayar; yalnızca kabuller gösterilseydi 90 hiç görünmezdi |
| Demo brief | "Türkçe konuşan ve son 6 ayda alışveriş yapan kullanıcılara SMS ve e-posta ile %10 indirim duyurusu gönder." 2.405 kişi; SMS 1.607 ve e-posta 1.788 mesaj; uyarı yok. Hız sınırında yaklaşık 22 sn, son tekrarlarla birlikte yaklaşık 35 sn | "Türkçe konuşan kullanıcılara …": yaklaşık 6.300 mesaj, hız sınırında yaklaşık 37 sn, geniş kitle uyarısı | Uyarısız akış ve kısa koşu; 22 sn hız sınırını görmeye yeter |
| İki kontrol | Tek dosya `testkit/send_check.sql`: `make send-check` (dashboard sayısı `/stats`'tan, sağlayıcının sayıları psql'den), api-smoke v4 ve R44 aynı sorguyu koşar. Sağlayıcının kendi 429'u `request_log`'da `rate_limited`, enjekte 429 `fault_429` | Sonucu dashboard'da göstermek | api mock şemasını okuyamaz (D16); denetim aracı ürün arayüzüne karışmaz |
| Uç kontrolü | En yoğun 1 sn, sağlayıcının varış kayıtlarından, bütün kampanyalar birlikte (sınır globaldir) | Worker'ın kendi sayımı | Sınırın ölçüldüğü yer sağlayıcının gördüğüdür |

- **Bedel:** api-smoke ve CI üç gönderimle (örnek brief, demo brief ve 7.035 mesajlık bütün seed) yaklaşık 2 dk uzar (verify'da api-smoke yaklaşık 145 sn). Gerçek zamanlı hız ölçümü testlerde değil (R15a–c Faz 5); api-smoke'ta dashboard'un istek/sn'si ve sağlayıcının en yoğun 1 sn'siyle görülür. Durum sorgusu slot almaz (D4).
- **Revizyon (2026-11-30, CI ve kullanıcı kararları):** Bütün seed'e (5.000 kişi, 7.035 mesaj) gönder, mesaj satırlarını isteğin içinde yazıyordu. Süre kitleyle doğrusal büyüyordu: yerel üretim derlemesinde 343–368 ms, CI'da `-race` altında 851 ms, CI'ın üretim derlemesinde 1.148 ms. Kullanıcı kararıyla asenkron genişletme seçildi (D1, D8): gönder durumu değiştirir ve kitleyi kimlik ve adres listesi olarak dondurur, mesajları worker bu listeden ekler. Gönderin işi artık kanal başına bir sorgu ve tek satırlık bir yazım; R14a'nın 500 ms'si hem `make test`'te hem api-smoke'ta (üretim derlemesi, nginx üzerinden) ölçülür. Dashboard, mesajlar oluşana kadar sayaçlar yerine "Mesajlar kuyruğa alınıyor…" der (`expanding`). Alternatif (seçilmedi): ölçümü yalnızca üretim derlemesine taşıyıp CI'da raporlamak; R14a yavaş makinede sağlanmazdı.
|---|---|---|---|
| Model | Yeni durum `scheduled` ve `campaigns`'te `send_at`, `schedule_estimate`, `schedule_failure` (00008). Geçişler durum tablosunda: `approved → scheduled` (planla), `scheduled → approved` (iptal ya da başlarken kitle boş), `scheduled → sending` (worker) | Ayrı bir `schedules` tablosu; harici zamanlayıcı (cron, kuyruk) | Plan kampanyanın bir hâlidir: durum makinesi ve CAS onu da korur (D8); ayrı tablo ya da zamanlayıcı ikinci bir doğruluk kaynağı olurdu |
| Kitle | Planlarken o anki ulaşılabilir kitle yalnızca tahmin olarak saklanır ve gösterilir; başlarken Gönder'in aynısı yapılır: o anın kitlesi dondurulur (`as_of` = başlama anı) | Planlarken dondurmak | "Son 30 günde satın alma yok" kuralı başlama anında ölçülmeli; arada satın alan ya da izni kalkan kişiye gitmez (Y5, R6c) |
| Başlatma | Worker her saniye, zamanı gelmiş planları tek tek ve her birini tek transaction'da başlatır: satır `SELECT … WHERE status = 'scheduled' AND send_at <= app_now() FOR UPDATE` ile kilitlenir, kitle `as_of` = başlama anıyla dondurulur, ardından durum CAS'ı (`sending` ya da kitle boşsa `approved`) aynı transaction'da yazılır. Bir planın hatası diğerlerini bekletmez; hata kampanya kimliğiyle loglanır | api'de zamanlayıcı | api'ler yatayda çoğalabilir, istek dışında iş yapmaz; worker zaten finalizer'ı aynı döngüde koşar. Satır kilidi ve durum koşulu sayesinde iki worker ve iptal arasında yalnızca biri geçer |
| Gecikme | `send_at` başladıktan sonra da durur; gecikme `send_started_at − send_at`'tir ve dashboard gösterir | Ayrı "gecikti" alanı | İki zaman damgası yeter; sistem kapalıyken geçen plan açılınca başlar |
| Boş kitle | Başlama anında ulaşılabilir kimse yoksa gönderim başlamaz; kampanya `approved`'a döner ve `schedule_failure = audience_empty` | Boş gönderim | R4e: kimsesiz gönderim olmaz; aynı plan her saniye yeniden denenmez |
| Düzenleme | `scheduled`'da düzenleme, üretim, onay ve gönder 409 `CAMPAIGN_SCHEDULED`; önce plan iptal edilir | Planı otomatik iptal eden düzenleme | Plan, onaylanan içeriğe ve kitle kuralına dayanır; sessizce değişmemeli |

| Konu | Karar | Alternatif | Neden |
|---|---|---|---|
| Kapsam | `campaigns.ab_test` (migration 00010) her dilde ikinci bir set ister: `tr_b`, `en_b`; en fazla dört set (kullanıcı kararı: her dilde A/B) | A/B yalnızca Türkçede | İngilizce alıcılar da test edilir; kollar küçük kalır, sayılar dashboard'da görünür |
| Bölme | Kişi başına `md5("<kampanya id>:<kullanıcı id>")`'nin ilk baytı tek ise B (`dispatch.Enqueue` SQL'de, `campaign.abBucket` önizlemede, aynı hesap). Seçim `messages.variant`'a yazılır | Kanal başına tam yarı yarıya bölme (`row_number`) | Kişi iki kanalda da aynı kolu alır ve yeniden genişletme aynı sonucu verir; test kirlenmez. Bedel: bölme rastgeledir, küçük kitlede kollar %50'den birkaç puan sapabilir (R53'ün "%2 içinde" ölçütü yalnızca büyük kitlede tutar); dashboard payı gösterir |
| İçerik | Model B'yi aynı teklifle, başka bir açıdan yazar (prompt `content.v2`'nin kuralı); B de aynı doğrulayıcılardan ve doğruluk uyarılarından geçer | B'yi pazarlamacının yazması | İki metin de üretilir, ikisi de düzenlenebilir |
| Ölçüm | Canlı durumda set başına sayaçlar (`variants`); dashboard'da "Metin setleri" kartı, her kolun kendi dilindeki payıyla. Kazanan seçilmez | Açılma ve tıklamaya göre kazanan | Sahte sağlayıcı açılma ya da tıklama üretmiyor; uydurma bir kazanan yanıltıcı olurdu. Kartta ve README'de açıkça yazılı |

- **Bedel:**
8:  push:
12:  contents: read
15:  group: ci-${{ github.event_name }}-${{ github.ref }}
16:  cancel-in-progress: true
19:  lint:
30:  test:
41:  smoke:
66:  chaos:
113:  images:
124:  secrets:
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; grep -n \"^  [a-z0-9_-]*:$\" .github/workflows/ci.yml; grep -n \"name:\" .github/workflows/ci.yml | head -20; grep -n \"R53\" docs/requirements.md | head -5"
}
```

#### Araç sonucu

```
8:  push:
9:  pull_request:
19:  lint:
30:  test:
41:  smoke:
66:  chaos:
85:  e2e:
113:  images:
124:  secrets:
5:name: ci
20:    name: lint
27:      - name: make lint (golangci-lint, ESLint, vue-tsc, actionlint)
31:    name: make test
38:      - name: make test (offline sandbox, race detector, real Postgres)
42:    name: compose smoke
49:      - name: docker compose up without a .env file
51:      - name: smoke checks
53:      - name: sample brief through the API
55:      - name: the live LLM smoke test's steps, against the mock (R28f)
59:      - name: service logs
62:      - name: stop the stack
67:    name: chaos
74:      - name: docker compose up
76:      - name: kill the worker, stop the provider and the database, fail every request
78:      - name: service logs
81:      - name: stop the stack
86:    name: browser test
93:      - name: docker compose up
95:      - name: the sample brief in a browser, from the new campaign page to a completed send
119:| R53 | F | A/B varyantları | Kanal başına 2 varyant üretilir, her biri ayrı doğrulanır; kitle deterministik bölünür (aynı alıcı hep aynı varyant, iki kanalda da; bölme kişiye göre md5 ile, yaklaşık yarı yarıya, kolların payı dashboard'da görünür. 2026-12-01'de kullanıcı kararıyla D30'a göre revize edildi; önceki ölçüt "varyant büyüklükleri farkı ≤ %2" idi); dashboard varyant bazında gösterir | C §Bonus | | Bonus | tamam |
196:  2. R54 Dil bazlı içerik: LLM ağırlıklı (%25); varyant altyapısı R53'ü de ucuzlatır; mock ile uçtan uca gösterilebilir.
199:  5. R53 A/B: etkileşim verisi olmadan kazanan seçilemez; yarım kalma riski yüksek.
508:  - Kullanıcının diline göre içerik (R54) ve her dilde A/B (R53): metin setleri (D30). Ayrı dalda (`dev/faz-5-bonus`) yapıldı, kullanıcı kararıyla `dev/faz-5`'e birleştirildi.
526:| Metin setleri, dil ve A/B; md5 bölmesi kalır, R53'ün "≤ %2" ölçütü D30'a göre revize | D30, R53 |
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; sed -n 779p DECISIONS.md; sed -n 687p DECISIONS.md; sed -n 1098p DECISIONS.md; ls Makefile >/dev/null && grep -n \"^smoke-live\\|^e2e:\" Makefile"
}
```

#### Araç sonucu

```
| Refusal fallback | Açık (Faz 5'te varsayılanı kapalıya çevrildi; aşağıdaki revizyon); `LLM_REFUSAL_FALLBACK=off` kapatır. Yedek modelin çıktısı da aynı doğrulayıcıdan geçer. Yanıtı veren model `llm_calls.served_model`'e, kullanıldığı da `fallback_used`'a yazılır ve arayüzde gösterilir | Kapalı: ret `LLM_REFUSED` ile biter | Gerçek modeldeki ret kullanıcıya hata yerine yanıt olarak döner. API alanı reddederse her çağrı 400 alır; o zaman değişkenle kapatılır (README) |
| Seed telefonları | `+90 500 0xx xx xx` bloğu | Gerçek operatör blokları | Resmî kurgusal blok bulunamadı. Abone kısmı 0 ile başladığı için kullanımda olmadığı varsayılır; bu bir varsayım, doğrulama değil. Hiçbir mesaj gerçek numaraya gitmez |
3. **Hız sınırlayıcı worker'lar arasında nasıl paylaşılıyor; retry'lar dahil mi?** (D2) Kanal başına tek bir Postgres satırı tüm worker'ların slotlarını dağıtır. Retry'lar da slot alır. Slot zamanları DB saatinden gelir; worker'lar göreli bekler.
69:e2e: ## Browser test (Playwright) in the running stack: the sample brief from the new campaign page to a completed send, then the send-check
91:smoke-live: ## With an Anthropic API key: the sample brief's audience and content through the real API (no send)
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; sed -n 36,50p backend/internal/dispatch/ratelimit.go"
}
```

#### Araç sonucu

```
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
```

## Ajan · 2026-12-01 16:02:13

Now apply the DECISIONS edits.

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; python3 - <<'EOF'\np='DECISIONS.md'\ns=open(p).read()\ndef r(a,b,n=1):\n    global s\n    c=s.count(a)\n    assert c==n,(a[:60],c)\n    s=s.replace(a,b)\n# 10 Belge durumu\nr(\"ve D24 (gönderim hattı, iki kontrol, asenkron genişletme) eklendi; Faz 5'te D25 (gözlem), D26 (dayanıklılık testleri), D27 (tarayıcı testi), D28 (zamanlanmış gönderim), D29 (arayüz düzeni ve görsel sistem) ve D30 (metin setleri: kullanıcının diline göre içerik) eklendi; D0, D1, D2, D3, D4, D5, D6, D7, D8, D10, D13, D14, D15, D16, D19, D20, D21, D22 ve D24 revize edildi.\",\n  \"ve D24 (gönderim hattı, iki kontrol, asenkron genişletme) eklendi; D0–D8, D10 ve D13–D16 revize edildi (D21, D22 ve D24 aynı gün M4'te). Faz 5'te D25 (gözlem), D26 (dayanıklılık testleri), D27 (tarayıcı testi), D28 (zamanlanmış gönderim), D29 (arayüz düzeni ve görsel sistem), D30 (metin setleri: kullanıcının diline göre içerik) ve D31 (akış denetimi) eklendi; D2, D5, D7, D8, D9, D11, D13, D18, D19, D20 ve D24 revize edildi (D25, D26 ve D29 aynı gün).\")\n# 11 Durum lines\nr(\"- **Durum:** Kabul (2026-11-28; 2026-11-30'da Faz 4'te revize edildi).\\n\\n## D8\",\"- **Durum:** Kabul (2026-11-28; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).\\n\\n## D8\")\nr(\"- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi).\\n\\n## D10\",\"- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-12-01'de Faz 5'te revize edildi).\\n\\n## D10\")\nr(\"- **Durum:** Kabul (2026-11-28).\\n\\n## D12\",\"- **Durum:** Kabul (2026-11-28; 2026-12-01'de Faz 5'te revize edildi).\\n\\n## D12\")\nr(\"- **Durum:** Kabul (2026-11-29; kullanıcı isteğiyle, Faz 3 içinde).\",\"- **Durum:** Kabul (2026-11-29; kullanıcı isteğiyle, Faz 3 içinde; 2026-12-01'de Faz 5'te revize edildi).\")\nr(\"- **Durum:** Kabul (2026-11-30; Faz 4 planıyla onaylandı).\",\"- **Durum:** Kabul (2026-11-30; Faz 4 planıyla onaylandı; 2026-12-01'de Faz 5'te revize edildi).\")\nr(\"- **Durum:** Kabul (2026-11-30; Faz 4 planının 3. ve 6. kararları).\",\"- **Durum:** Kabul (2026-11-30; Faz 4 planının 3. ve 6. kararları; 2026-12-01'de Faz 5'te revize edildi).\")\nr(\"- **Durum:** Kabul (2026-11-30; Faz 4 M4 planının 1–3. kararları; aynı gün M4'te revize edildi).\",\"- **Durum:** Kabul (2026-11-30; Faz 4 M4 planının 1–3. kararları; aynı gün M4'te, 2026-12-01'de Faz 5'te revize edildi).\")\nr(\"- **Durum:** Kabul (2026-12-01; Faz 5 planının 5. kararı).\",\"- **Durum:** Kabul (2026-12-01; Faz 5 planının 5. kararı; aynı gün revize edildi).\")\nr(\"- **Durum:** Kabul (2026-12-01; kullanıcı taslağı onayladı).\",\"- **Durum:** Kabul (2026-12-01; kullanıcı taslağı onayladı; aynı gün revize edildi).\")\n# 12 D30 bölme\nr(\"(R53'ün \\\"%2 içinde\\\" ölçütü yalnızca büyük kitlede tutar)\",\"(bölme yaklaşık yarı yarıyadır; R53 buna göre revize edildi)\")\n# 13 D24 Bedel\nr(\"Gerçek zamanlı hız ölçümü testlerde değil (R15a–c Faz 5); api-smoke'ta dashboard'un istek/sn'si ve sağlayıcının en yoğun 1 sn'siyle görülür.\",\"Gerçek zamanlı hız `make test`'te (dispatch'in tempo ve worker testleri) ve `make chaos`'un hız adımında ölçülür; api-smoke'ta da dashboard'un istek/sn'si ve sağlayıcının en yoğun 1 sn'siyle görülür.\")\n# 14 D10, D13\nr(\"Kayıtlı yanıtın tekrarı yalnızca oluşturma, onay ve gönderde yapılır (D13).\",\"Kayıtlı yanıtın tekrarı oluşturma, onay, gönder, planlama ve plan iptalinde yapılır (D13, D28, D31); tekrar edilen yanıt `Idempotent-Replayed` başlığını taşır.\")\nr(\"Kayıtlı yanıtın tekrarı yalnızca oluşturma, onay ve gönderde yapılır. Düzenlemelerde\",\"Kayıtlı yanıtın tekrarı oluşturma, onay, gönder, planlama ve plan iptalinde yapılır (`api/schedule.go`'da `withReplay`; D28, D31); tekrar edilen yanıt `Idempotent-Replayed: true` başlığını taşır (D31). Düzenlemelerde\")\n# 15 D2\nr(\"Her worker n slotluk bir parti ayırtır ve ilk slota kalan *göreli* süreyi bekler; host saatleri farklı olsa da sonuç değişmez.\",\"Her worker n slotluk bir parti ayırtır ve ilk slota kalan *göreli* süreyi bekler; host saatleri farklı olsa da sonuç değişmez. Faz 5'te değişti (aşağıdaki 2026-12-01 revizyonu): slot zamanları ortak DB saatinden worker'ın saatine eşlenir, ifade `greatest(tat, app_now() + lead)` ile başlar, lead 25 ms (`dispatch/ratelimit.go`, `dispatch/clock.go`).\")\nr(\"Slot zamanları DB saatinden gelir; worker'lar göreli bekler.\",\"Slot zamanları ortak DB saatinden gelir; her worker bunları kendi saatine eşleyerek bekler (D2'nin 2026-12-01 revizyonu).\")\n# 16 D8\nr(\"    - Bonus durumlar (`scheduled`, `cancelled`) sonradan eklenebilir.\",\"    - Bonus durumlardan `scheduled` eklendi (D28); `cancelled` yok.\")\n# 17 D9\nr(\"hedefi eklendiğinde Makefile'a `e2e` adıyla girer.\",\"hedefi `make e2e` (D27).\")\n# 18 D17\nr(\"Abone kısmı 0 ile başladığı için kullanımda olmadığı varsayılır; bu bir varsayım, doğrulama değil.\",\"Abone kısmı 0 ile başladığı için kullanımda olmadığı varsayılmıştı; D11'in 2026-12-01 revizyonu bunu BTK raporuyla doğruladı (500 bloğu tahsis edilmemiş).\")\n# 19 D18\nr(\"Dört iş: lint (actionlint dahil), `make test`, `make up` + `make smoke`, `make secrets-scan`.\",\"Yedi iş: lint (actionlint dahil), `make test`, compose smoke, tarayıcı testi, chaos, imaj taraması ve `make secrets-scan` (`.github/workflows/ci.yml`).\")\n# 20 D20\nr(\"| Refusal fallback | Açık (Faz 5'te varsayılanı kapalıya çevrildi; aşağıdaki revizyon); `LLM_REFUSAL_FALLBACK=off` kapatır. Yedek\",\"| Refusal fallback | Kapalı (varsayılan; `LLM_REFUSAL_FALLBACK=on` açar; revizyon 2026-12-01). Yedek\")\nr(\"ve arayüzde gösterilir | Kapalı: ret `LLM_REFUSED` ile biter |\",\"ve arayüzde gösterilir | Açık (Faz 4'teki varsayılan) | \")\nopen(p,'w').write(s)\nEOF\nsed -n 779p DECISIONS.md"
}
```

#### Araç sonucu

```
Traceback (most recent call last):
  File "<stdin>", line 12, in <module>
  File "<stdin>", line 6, in r
AssertionError: ("- **Durum:** Kabul (2026-11-28; 2026-11-30'da Faz 4'te reviz", 0)
| Refusal fallback | Açık (Faz 5'te varsayılanı kapalıya çevrildi; aşağıdaki revizyon); `LLM_REFUSAL_FALLBACK=off` kapatır. Yedek modelin çıktısı da aynı doğrulayıcıdan geçer. Yanıtı veren model `llm_calls.served_model`'e, kullanıldığı da `fallback_used`'a yazılır ve arayüzde gösterilir | Kapalı: ret `LLM_REFUSED` ile biter | Gerçek modeldeki ret kullanıcıya hata yerine yanıt olarak döner. API alanı reddederse her çağrı 400 alır; o zaman değişkenle kapatılır (README) |
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; sed -n 335,338p DECISIONS.md | cut -c1-80; sed -n 413,415p DECISIONS.md | cut -c1-80; sed -n 472,474p DECISIONS.md | cut -c1-60"
}
```

#### Araç sonucu

```
- **Durum:** Kabul (2026-11-28; 2026-11-30'da Faz 4'te revize edildi).
- **Revizyon (2026-12-01, Faz 5, D31):** Hub veritabanını okuyamazsa son anlı

## D8 — Kampanya ve mesaj durum makineleri
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi).

## D10 — Uygulama içi yetki kapsamı
- **Durum:** Kabul (2026-11-28).

## D12 — Gönderim durumunun anlamı
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; python3 - <<'EOF'\np='DECISIONS.md'\ns=open(p).read()\ndef r(a,b,n=1):\n    global s\n    c=s.count(a)\n    assert c==n,(a[:60],c)\n    s=s.replace(a,b)\nr(\"ve D24 (gönderim hattı, iki kontrol, asenkron genişletme) eklendi; Faz 5'te D25 (gözlem), D26 (dayanıklılık testleri), D27 (tarayıcı testi), D28 (zamanlanmış gönderim), D29 (arayüz düzeni ve görsel sistem) ve D30 (metin setleri: kullanıcının diline göre içerik) eklendi; D0, D1, D2, D3, D4, D5, D6, D7, D8, D10, D13, D14, D15, D16, D19, D20, D21, D22 ve D24 revize edildi.\",\n  \"ve D24 (gönderim hattı, iki kontrol, asenkron genişletme) eklendi; D0–D8, D10 ve D13–D16 revize edildi (D21, D22 ve D24 aynı gün M4'te). Faz 5'te D25 (gözlem), D26 (dayanıklılık testleri), D27 (tarayıcı testi), D28 (zamanlanmış gönderim), D29 (arayüz düzeni ve görsel sistem), D30 (metin setleri: kullanıcının diline göre içerik) ve D31 (akış denetimi) eklendi; D2, D5, D7, D8, D9, D11, D13, D18, D19, D20 ve D24 revize edildi (D25, D26 ve D29 aynı gün).\")\nr(\"- **Durum:** Kabul (2026-11-28; 2026-11-30'da Faz 4'te revize edildi).\\n- **Revizyon (2026-12-01, Faz 5, D31):** Hub\",\"- **Durum:** Kabul (2026-11-28; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).\\n- **Revizyon (2026-12-01, Faz 5, D31):** Hub\")\nr(\"- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi).\\n\\n## D10\",\"- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-12-01'de Faz 5'te revize edildi).\\n\\n## D10\")\nr(\"- **Durum:** Kabul (2026-11-28).\\n\\n## D12\",\"- **Durum:** Kabul (2026-11-28; 2026-12-01'de Faz 5'te revize edildi).\\n\\n## D12\")\nr(\"- **Durum:** Kabul (2026-11-29; kullanıcı isteğiyle, Faz 3 içinde).\",\"- **Durum:** Kabul (2026-11-29; kullanıcı isteğiyle, Faz 3 içinde; 2026-12-01'de Faz 5'te revize edildi).\")\nr(\"- **Durum:** Kabul (2026-11-30; Faz 4 planıyla onaylandı).\",\"- **Durum:** Kabul (2026-11-30; Faz 4 planıyla onaylandı; 2026-12-01'de Faz 5'te revize edildi).\")\nr(\"- **Durum:** Kabul (2026-11-30; Faz 4 planının 3. ve 6. kararları).\",\"- **Durum:** Kabul (2026-11-30; Faz 4 planının 3. ve 6. kararları; 2026-12-01'de Faz 5'te revize edildi).\")\nr(\"- **Durum:** Kabul (2026-11-30; Faz 4 M4 planının 1–3. kararları; aynı gün M4'te revize edildi).\",\"- **Durum:** Kabul (2026-11-30; Faz 4 M4 planının 1–3. kararları; aynı gün M4'te, 2026-12-01'de Faz 5'te revize edildi).\")\nr(\"- **Durum:** Kabul (2026-12-01; Faz 5 planının 5. kararı).\",\"- **Durum:** Kabul (2026-12-01; Faz 5 planının 5. kararı; aynı gün revize edildi).\")\nr(\"- **Durum:** Kabul (2026-12-01; kullanıcı taslağı onayladı).\",\"- **Durum:** Kabul (2026-12-01; kullanıcı taslağı onayladı; aynı gün revize edildi).\")\nr(\"(R53'ün \\\"%2 içinde\\\" ölçütü yalnızca büyük kitlede tutar)\",\"(bölme yaklaşık yarı yarıyadır; R53 buna göre revize edildi)\")\nr(\"Gerçek zamanlı hız ölçümü testlerde değil (R15a–c Faz 5); api-smoke'ta dashboard'un istek/sn'si ve sağlayıcının en yoğun 1 sn'siyle görülür.\",\"Gerçek zamanlı hız `make test`'te (dispatch'in tempo ve worker testleri) ve `make chaos`'un hız adımında ölçülür; api-smoke'ta da dashboard'un istek/sn'si ve sağlayıcının en yoğun 1 sn'siyle görülür.\")\nr(\"Kayıtlı yanıtın tekrarı yalnızca oluşturma, onay ve gönderde yapılır (D13).\",\"Kayıtlı yanıtın tekrarı oluşturma, onay, gönder, planlama ve plan iptalinde yapılır (D13, D28, D31); tekrar edilen yanıt `Idempotent-Replayed` başlığını taşır.\")\nr(\"Kayıtlı yanıtın tekrarı yalnızca oluşturma, onay ve gönderde yapılır. Düzenlemelerde\",\"Kayıtlı yanıtın tekrarı oluşturma, onay, gönder, planlama ve plan iptalinde yapılır (`api/schedule.go`'da `withReplay`; D28, D31); tekrar edilen yanıt `Idempotent-Replayed: true` başlığını taşır (D31). Düzenlemelerde\")\nr(\"Her worker n slotluk bir parti ayırtır ve ilk slota kalan *göreli* süreyi bekler; host saatleri farklı olsa da sonuç değişmez.\",\"Her worker n slotluk bir parti ayırtır ve ilk slota kalan *göreli* süreyi bekler; host saatleri farklı olsa da sonuç değişmez. Faz 5'te değişti (aşağıdaki 2026-12-01 revizyonu): slot zamanları ortak DB saatinden worker'ın saatine eşlenir, ifade `greatest(tat, app_now() + lead)` ile başlar, lead 25 ms (`dispatch/ratelimit.go`, `dispatch/clock.go`).\")\nr(\"Slot zamanları DB saatinden gelir; worker'lar göreli bekler.\",\"Slot zamanları ortak DB saatinden gelir; her worker bunları kendi saatine eşleyerek bekler (D2'nin 2026-12-01 revizyonu).\")\nr(\"    - Bonus durumlar (`scheduled`, `cancelled`) sonradan eklenebilir.\",\"    - Bonus durumlardan `scheduled` eklendi (D28); `cancelled` yok.\")\nr(\"hedefi eklendiğinde Makefile'a `e2e` adıyla girer.\",\"hedefi `make e2e` (D27).\")\nr(\"Abone kısmı 0 ile başladığı için kullanımda olmadığı varsayılır; bu bir varsayım, doğrulama değil.\",\"Abone kısmı 0 ile başladığı için kullanımda olmadığı varsayılmıştı; D11'in 2026-12-01 revizyonu bunu BTK raporuyla doğruladı (500 bloğu tahsis edilmemiş).\")\nr(\"Dört iş: lint (actionlint dahil), `make test`, `make up` + `make smoke`, `make secrets-scan`.\",\"Yedi iş: lint (actionlint dahil), `make test`, compose smoke, tarayıcı testi, chaos, imaj taraması ve `make secrets-scan` (`.github/workflows/ci.yml`).\")\nr(\"| Refusal fallback | Açık (Faz 5'te varsayılanı kapalıya çevrildi; aşağıdaki revizyon); `LLM_REFUSAL_FALLBACK=off` kapatır. Yedek modelin çıktısı da aynı doğrulayıcıdan geçer. Yanıtı veren model `llm_calls.served_model`'e, kullanıldığı da `fallback_used`'a yazılır ve arayüzde gösterilir | Kapalı: ret `LLM_REFUSED` ile biter | Gerçek\",\n  \"| Refusal fallback | Kapalı: ret `LLM_REFUSED` ile biter (varsayılan; `LLM_REFUSAL_FALLBACK=on` açar; revizyon 2026-12-01). Açılırsa yedek modelin çıktısı da aynı doğrulayıcıdan geçer. Yanıtı veren model `llm_calls.served_model`'e, kullanıldığı da `fallback_used`'a yazılır ve arayüzde gösterilir | Açık (Faz 4'teki varsayılan) | Açık olsaydı: gerçek\")\nr(\"| Başlatma | Worker her saniye, zamanı gelmiş planları tek tek ve her birini tek transaction'da başlatır: satır `SELECT … WHERE status = 'scheduled' AND send_at <= app_now() FOR UPDATE` ile kilitlenir,\",\"| Başlatma | Worker her saniye, zamanı gelmiş planları tek tek ve her birini tek transaction'da başlatır: satır `SELECT … WHERE status = 'scheduled' AND send_at <= app_now() FOR UPDATE SKIP LOCKED` ile kilitlenir (geri çekilmedeki planlar atlanır; D31),\")\nr(\"ayrışma ancak key'le koşan canlı smoke testinde (R28f, Faz 6) görülür.\",\"ayrışma ancak key'le koşan canlı smoke testinde (`make smoke-live`, R28f) görülür. Hedef Faz 5'ten beri var; key olmadığı için gerçek key'le hiç koşmadı.\")\nr(\"| Deneme kaydı | `send_attempts` (00005): mesaj, deneme no, kampanya, kanal, başlangıç (DB saati),\",\"| Deneme kaydı | `send_attempts` (00005): mesaj, deneme no, kampanya, kanal, isteğin çıktığı an (uygulama saatinde; `provider/client.go` `WroteHeaders`, D24 revizyonu),\")\n# D31 move + Durum/İlgili\ni=s.index(\"## D31 — Akış denetimi\")\nd31=s[i:]\ns=s[:i]\nassert s.endswith(\"\\n\\n\")\nd31=d31.rstrip(\"\\n\")+\"\\n\\n**Durum:** Kabul (2026-12-01).\\n\\n**İlgili:** R14, R20, R33, R35, R39, D1, D2, D5, D7, D13, D24, D28, D29.\\n\"\nj=s.index(\"---\\n\\n## Review soruları\")\ns=s[:j]+d31+\"\\n\"+s[j:]\ns=s.rstrip(\"\\n\")+\"\\n\"\nopen(p,'w').write(s)\nEOF\ngrep -n \"^## \\|^---$\" DECISIONS.md | tail -12; tail -c 300 DECISIONS.md"
}
```

#### Araç sonucu

```
928:## D26 — Dayanıklılık testleri: çökme ve kesinti
952:## D27 — Tarayıcıda uçtan uca test (R57)
974:## D28 — Zamanlanmış gönderim (bonus)
997:---
999:## D29 — Arayüz düzeni ve görsel sistem
1029:---
1031:## D30 — Metin setleri: kullanıcının diline göre içerik ve A/B varyantları (bonus, R54, R53)
1086:## D31 — Akış denetimi: takılma, veri kaybı ve canlı durum
1141:---
1143:## Review soruları (requirements.md Ek B)
1178:---
1180:## Bağımsız tasarım incelemesi (2026-11-29)
�e D1).
- **Zaman kaynağı:** `app_now()`, `clock_timestamp()` yerine `now()` üzerine kurulur. `VOLATILE` bir fonksiyon indeks koşulunda kullanılamaz (D9).
- **Hız payı:** 90/sn'de "en fazla 91" yalnızca gecikme dalgalanması yokken geçerlidir; 100 ms dalgalanmada sınır tam 100'dür (D2).
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; sed -n 1082,1088p DECISIONS.md | cut -c1-80; sed -n 1134,1143p DECISIONS.md | cut -c1-80; git diff --stat"
}
```

#### Araç sonucu

```
  - Testler sıkılaştırıldı: dört kol, set toplamı = genel toplam, tek se
- **İlgili:** R53, R54, R10, R12, R13, R25; D3, D5, D8, D22, D23.
- **Durum:** Kabul (2026-12-01; kullanıcının seçtiği bonus).

## D31 — Akış denetimi: takılma, veri kaybı ve canlı durum

**Bağlam:** Faz 5'in sonunda kullanıcı akışın "patlayabileceği" yerleri s

Seçilmeyen düşükler (faz kaydına açık): api istek kapısı panik değerin

**Durum:** Kabul (2026-12-01).

**İlgili:** R14, R20, R33, R35, R39, D1, D2, D5, D7, D13, D24, D28, D29.

---

## Review soruları (requirements.md Ek B)
 DECISIONS.md                                   | 155 ++++-----
 Makefile                                       |   2 +-
 README.md                                      | 445 ++++++++++++++++++-------
 backend/.golangci.yml                          |  22 ++
 backend/internal/api/gate.go                   |  14 +-
 backend/internal/api/scenarios_test.go         |   2 +-
 backend/internal/campaign/backoff.go           |   2 +-
 backend/internal/dispatch/hardening_test.go    |   6 +-
 backend/internal/dispatch/pacing_test.go       |   4 +-
 backend/internal/e2e/e2e_test.go               |   2 +-
 backend/internal/httpx/httpx_test.go           |   2 +-
 backend/internal/httpx/retryafter.go           |  40 ++-
 backend/internal/httpx/retryafter_test.go      |  18 +
 backend/internal/llm/runner.go                 |  41 +--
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
 25 files changed, 563 insertions(+), 321 deletions(-)
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; python3 - <<'EOF'\np='DECISIONS.md'\ns=open(p).read()\na=\"- **Durum:** Kabul (2026-12-01; kullanıcının seçtiği bonus).\\n\\n## D31\"\nassert s.count(a)==1\ns=s.replace(a,\"- **Durum:** Kabul (2026-12-01; kullanıcının seçtiği bonus).\\n\\n---\\n\\n## D31\")\nopen(p,'w').write(s)\nEOF\ngit diff DECISIONS.md | grep \"^[-+]\" | grep -v \"^+++\\|^---\" | wc -l; git diff --stat DECISIONS.md; grep -n \"Faz 5'te\\|Faz 6\\|eklenecek\\|yapılacak\\|eklenebilir\\|sonra eklen\\|ileride\" DECISIONS.md | cut -c1-200"
}
```

#### Araç sonucu

```
     157
 DECISIONS.md | 157 ++++++++++++++++++++++++++++++-----------------------------
 1 file changed, 81 insertions(+), 76 deletions(-)
3:**Belge durumu:** Kabul edildi (Faz 2, 2026-11-28). D0–D15'in hepsi kabul edildi. D2'de veritabanı satırı bilinçli olarak tutuldu; review notu D2'de. 2026-11-29: D1–D4 revize edildi (kayıp 
110:  - Ayırtma tek bir ifadedir: `UPDATE rate_limits SET tat = greatest(tat, app_now()) + n·I RETURNING …`. Her worker n slotluk bir parti ayırtır ve ilk slota kalan *göreli* süreyi bekler; h
157:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).
267:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).
305:  - Sunucu tarafı refusal fallback'i ertelenmedi: Faz 4 planının 3. kararıyla açıktı (`LLM_REFUSAL_FALLBACK=on`, beta `server-side-fallback-2026-07-01`); Faz 5'te varsayılanı kapalı oldu
335:- **Durum:** Kabul (2026-11-28; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).
379:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).
413:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-12-01'de Faz 5'te revize edildi).
471:- **Revizyon (2026-12-01, Faz 5, R19f):** Seed telefonları `+90 500 0xx xx xx` bloğundadır; bunun hiçbir aboneye ait olmadığı Faz 3'te bir varsayımdı. Şimdi kaynakla doğrulandı: BTK'n�
472:- **Durum:** Kabul (2026-11-28; 2026-12-01'de Faz 5'te revize edildi).
545:- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi; 2026-11-30'da Faz 4'te, 2026-12-01'de Faz 5'te revize edildi).
731:- **Açık:** (c) sandbox önerisi kullanıcının kararını bekliyordu; Faz 5'te kapalı kalmasına karar verildi (aşağıdaki revizyon).
734:  - **Tarama:** `make image-scan` ve CI'daki `image scan` işi, yığının imajlarını Trivy 0.76.2 (digest'le sabit) ile tarar: compose'un derlediği backend ve web imajları ile sabitlenmiş p
739:- **Durum:** Kabul (2026-11-29; kullanıcı isteğiyle, Faz 3 içinde; 2026-12-01'de Faz 5'te revize edildi).
767:- **Durum:** Kabul (2026-11-30; Faz 4 planıyla onaylandı; 2026-12-01'de Faz 5'te revize edildi).
793:- **Durum:** Kabul (2026-11-30; Faz 4 planının 3. ve 6. kararları; 2026-12-01'de Faz 5'te revize edildi).
817:- **Bedel:** Beyin bir model değildir; README sınırlarını yazar. Mock'un kuralları gerçek API'den ayrışabilir; ayrışma ancak key'le koşan canlı smoke testinde (`make smoke-live`, R28f
902:- **Durum:** Kabul (2026-11-30; Faz 4 M4 planının 1–3. kararları; aynı gün M4'te, 2026-12-01'de Faz 5'te revize edildi).
987:| Zaman | `send_at` RFC 3339, saat farkıyla; en az 1 dk, en fazla 30 gün ileride (DB saatine göre: `SEND_AT_IN_PAST`, `SEND_AT_TOO_FAR`). Arayüz İstanbul saatini gösterir ve alır (UTC+3; 20
1008:| Başlık | Kampanyanın adı yok; sayfa brief'in ilk cümlesiyle, en çok 80 kod noktası, kelimede kesilerek başlar (`campaignTitle`) | Ad alanı eklemek | Veri modeli ve API değişmez; ad i
1017:| Sıradaki adım | Özet sütunu adımları bir yapılacaklar listesi olarak gösterir ve tek bir "Sıradaki adım" bağlantısı verir (Kitleyi çıkar, İçeriği üret, Onayla: önce N uyarı
1019:| Bekleme ve hata | Model beklenirken dönen simge ve süre; içerik akarken taslak, düzenleyiciyle aynı SMS balonu ve e-posta kartında yazılır (sonuç gelince yerleşim kaymaz); "yorumlanam
1045:| Arayüz | Brief kartında ve yeni kampanya formunda "İngilizce konuşanlara İngilizce metin gönder". İçerik adımında set sekmeleri (Türkçe, İngilizce); akış sırasında sekme yazıl
```

### Araç çağrısı: Bash

```
{
 "command": "cd ~/Desktop/case_study_claude; grep -n \"Faz 5'e\\|Faz 5'de\\|kod fazına\\|sonraki faz\\|ileride\\|henüz\" DECISIONS.md docs/architecture.md | cut -c1-220"
}
```

#### Araç sonucu

```
docs/architecture.md:98:   - hazırlık: 5 kez çöken mesajı göndermez, belirsiz sonuç kuralına verir (D4); izni ve adresi yeniden okur, kalkanları `skipped(no_consent | invalid_contact)` yapar (R6c). Belirsiz dene
docs/architecture.md:442:| `approved → scheduled` | `POST /schedule` (`If-Match`; `{send_at}`) | Sürüm güncel; `send_at` en az 1 dk, en fazla 30 gün ileride (DB saati) | `send_at` ve o anki tahmini kitle yazılır;
docs/architecture.md:492:| Kampanyanın bitmemesi | Son iki mesaj aynı anda biter, iki worker da diğerini bitmemiş görür; ya da mesajlar henüz oluşmadan kampanya "bitmemiş mesajı yok" görünür | Ayrı, idempot
docs/architecture.md:683:| S39 | Mesaj satırı yeniden oluşturulur (ör. ileride eklenecek bir "yeniden gönder" özelliği) | Çift | Mesaj kimliği (kampanya, kanal, alıcı) üzerinden UUIDv5; abonelikten çıkma to
DECISIONS.md:471:- **Revizyon (2026-12-01, Faz 5, R19f):** Seed telefonları `+90 500 0xx xx xx` bloğundadır; bunun hiçbir aboneye ait olmadığı Faz 3'te bir varsayımdı. Şimdi kaynakla doğrulandı: BTK'nın kamu
DECISIONS.md:987:| Zaman | `send_at` RFC 3339, saat farkıyla; en az 1 dk, en fazla 30 gün ileride (DB saatine göre: `SEND_AT_IN_PAST`, `SEND_AT_TOO_FAR`). Arayüz İstanbul saatini gösterir ve alır (UTC+3; 2016'dan 
DECISIONS.md:1008:| Başlık | Kampanyanın adı yok; sayfa brief'in ilk cümlesiyle, en çok 80 kod noktası, kelimede kesilerek başlar (`campaignTitle`) | Ad alanı eklemek | Veri modeli ve API değişmez; ad ileride 
DECISIONS.md:1186:- **Sonuç:** 15 bulgunun hepsi geçerli bulundu ve düzeltildi. En ciddisi (B1), bir önceki revizyonda (K4) eklenen bir hataydı. Ajanın "uygulamaya bırakılabilir" dediği noktalar (R1, R3c, R19, R
```

### Araç çağrısı: SubagentHandback

```
{
 "message": "Yalnızca DECISIONS.md ve docs/architecture.md'yi düzenledim. 24 maddenin hepsini önce kodla ve migration'larla karşılaştırdım. Commit yapmadım, docker ve make çalıştırmadım, .env'i okumadım. Kararların özünü değiştirmedim. Not: çalışma ağacında başka dosyalarda da değişiklikler var (README, backend, docs/api.md, requirements.md); bunlar bana ait değil.\n\n**docs/architecture.md**\n- :3 Belge durumu \"…(D19–D24).\" ile bitiyordu → sonuna eklendi: \"Faz 5'te (2026-12-01) §2–§6 ve §10, D25–D31'e göre güncellendi: metrikler, dayanıklılık testleri, zamanlanmış gönderim ve `scheduled` durumu, metin setleri ve akış denetimi.\"\n- :5 \"(D0–D24)\" → \"(D0–D31)\".\n- :30 diyagram etiketi \"…gönderim, finalizer\" → \"…gönderim, finalizer,<br/>zamanı gelen planlar\".\n- :58 worker satırı \"…finalizer de yürütür.\" → \"…finalizer de yürütür; zamanı gelen planları başlatır (D28).\"\n- :332 campaigns alanları: `send_at`, `schedule_estimate` ve `schedule_failure` (yalnızca `audience_empty`) eklendi (00008). `content_languages`, `ab_test`, `messages.variant` ve `content_versions.variants` zaten yazılıydı; 00009 ve 00010'la uyuşuyor.\n- :352 \"beş durumdan biri\" → \"altı durumdan biri (draft, approved, scheduled, sending, completed, completed_with_failures)\". Yanına yeni madde: \"`scheduled` durumunda `send_at` dolu (D28)\".\n- §4.3 indeks tablosu: yeni satır \"`campaigns_due_idx`: `send_at` WHERE `status = 'scheduled'` | Kısmi indeks | Zamanı gelen planlar (D28)\".\n- :488 zombi satırı \"Metrikler (Faz 5) commit'ten sonra artacak.\" → \"Metrikler yalnızca commit'ten sonra artar (D12, D25).\"\n- :673 S15 aynı düzeltme, \"(D1, D12, D25)\" ile.\n- :568 \"…key deseni taraması R28d ile eklenecek.\" → web imajının derlemesi `dist`'i key desenine ve değişken adına karşı tarar, bulursa başarısız olur (`web/Dockerfile`, R28d). Loglar, hata yanıtları ve çağrı kayıtları için `TestTheAPIKeyNeverLeaves` var.\n- :723 \"K6–K9 … README bu bölümü henüz içermiyor.\" → \"README'de \"Bilinen sınırlamalar\" ve \"Geliştirme fırsatları\" bölümleri var. K6 orada (\"Geliştirme fırsatları\", kişi başına sıklık sınırı). K7, K8 ve K9 yalnızca burada.\"\n  - Bunu bilerek yazdım: README'de K8 de yok. \"Sağlayıcı sahte\" maddesi başka bir konu.\n\n**DECISIONS.md**\n- :3 Belge durumu: Faz 4 ve Faz 5'in karışık revizyon listesi ikiye ayrıldı.\n  - Faz 4: \"D0–D8, D10 ve D13–D16 revize edildi (D21, D22 ve D24 aynı gün M4'te)\".\n  - Faz 5: \"D31 (akış denetimi) eklendi; D2, D5, D7, D8, D9, D11, D13, D18, D19, D20 ve D24 revize edildi (D25, D26 ve D29 aynı gün)\".\n  - Liste \"Revizyon (2026-12-01\" taramasından çıkarıldı. Önceki metinde D31 hiç yoktu.\n- Durum satırları: istediğin \"2026-12-01'de revize edildi (Faz 5)\" yerine dosyadaki mevcut kalıbı kullandım: \"2026-12-01'de Faz 5'te revize edildi\". D2, D5, D8 ve D13'te bu kalıp zaten vardı.\n  - Eklendiği yerler: D7 :335, D9 :413, D11 :472, D18 :739, D19 :767, D20 :793, D24 :902.\n  - D25 :924 ve D29 :1027'ye \"aynı gün revize edildi\" eklendi; ikisi de 2026-12-01'de kabul edilip aynı gün revize edilmiş.\n- D30 Bölme satırı: \"(R53'ün \"%2 içinde\" ölçütü yalnızca büyük kitlede tutar)\" → \"(bölme yaklaşık yarı yarıyadır; R53 buna göre revize edildi)\". requirements.md:119 ile uyuşuyor.\n- D24 Bedel :881: \"Gerçek zamanlı hız ölçümü testlerde değil (R15a–c Faz 5)\" → hız `make test`'te (dispatch'in tempo ve worker testleri) ve `make chaos`'un hız adımında ölçülür; api-smoke'ta da görülür.\n- D10 :426: tekrar artık \"oluşturma, onay, gönder, planlama ve plan iptalinde (D13, D28, D31)\"; tekrar edilen yanıt `Idempotent-Replayed` başlığını taşır.\n- D13 :509: aynı değişiklik, kaynağıyla birlikte (`api/schedule.go`'da `withReplay`) ve \"`Idempotent-Replayed: true` (D31)\".\n- D2 Karar :110: eski formülün ardına bir işaret eklendi. Faz 5'te değişti: slotlar ortak DB saatinden worker'ın saatine eşlenir, `greatest(tat, app_now() + lead)`, lead 25 ms (`dispatch/ratelimit.go`, `dispatch/clock.go`). Eski metin tarih olarak kaldı.\n- Review sorusu 3: \"worker'lar göreli bekler\" → \"her worker bunları kendi saatine eşleyerek bekler (D2'nin 2026-12-01 revizyonu)\".\n- D8 :365: \"Bonus durumlar (scheduled, cancelled) sonradan eklenebilir.\" → \"Bonus durumlardan `scheduled` eklendi (D28); `cancelled` yok.\"\n- D9 :405: \"hedefi eklendiğinde Makefile'a `e2e` adıyla girer\" → \"hedefi `make e2e` (D27)\".\n- D17 :687: \"…varsayılır; bu bir varsayım, doğrulama değil\" → \"varsayılmıştı; D11'in 2026-12-01 revizyonu bunu BTK raporuyla doğruladı (500 bloğu tahsis edilmemiş)\".\n- D18 :721: \"Dört iş: …\" → \"Yedi iş: lint (actionlint dahil), make test, compose smoke, tarayıcı testi, chaos, imaj taraması ve make secrets-scan\". ci.yml'deki işler: lint, test, smoke, chaos, e2e, images, secrets.\n- D20 :779 Refusal fallback satırı:\n  - Karar → \"Kapalı: ret `LLM_REFUSED` ile biter (varsayılan; `LLM_REFUSAL_FALLBACK=on` açar; revizyon 2026-12-01). Açılırsa yedek modelin çıktısı…\".\n  - Alternatif → \"Açık (Faz 4'teki varsayılan)\".\n  - Neden sütunu artık açık seçeneğin gerekçesi olduğu için başına \"Açık olsaydı:\" ekledim.\n- D21 :817: \"(R28f, Faz 6)\" → \"(`make smoke-live`, R28f) … Hedef Faz 5'ten beri var; key olmadığı için gerçek key'le hiç koşmadı.\"\n- D24 Deneme kaydı :875: \"başlangıç (DB saati)\" → \"isteğin çıktığı an (uygulama saatinde; `provider/client.go` `WroteHeaders`, D24 revizyonu)\".\n- D28 Başlatma :983: \"FOR UPDATE\" → \"FOR UPDATE SKIP LOCKED … (geri çekilmedeki planlar atlanır; D31)\". Kod `campaign/schedule.go:168` ile uyuşuyor.\n- D31 taşındı: Review soruları ve Bağımsız tasarım incelemesinin arkasındaydı; içeriği aynen D30'un hemen arkasına, `---` ayracıyla kondu (şimdi :1086).\n  - Sonuna \"**Durum:** Kabul (2026-12-01).\" ve \"**İlgili:** R14, R20, R33, R35, R39, D1, D2, D5, D7, D13, D24, D28, D29.\" eklendi.\n  - Dosya artık Bağımsız tasarım incelemesiyle bitiyor; architecture.md'deki \"kayıt DECISIONS.md'nin sonunda\" yine doğru.\n\n**Atlananlar (gelecek zamanlı kalanlar, bilinçli):**\n- architecture S39 ve K5'teki \"ileride eklenecek bir 'yeniden gönder' özelliği\": özellik yok, varsayımsal örnek.\n- D29 :1008 \"ad ileride eklenebilir\": bir alternatifin notu, yapılmadı.\n- D11 :471 \"Blok ileride tahsis edilirse…\": koşullu uyarı.\n- Bunların dışında doğrulayamadığım bir gelecek zaman ifadesi kalmadı.\n\n**K7 ve K9'un tam metni (architecture.md §10, \"Karşılanmayan ve açık noktalar\" tablosu):**\n- **K7:** Nokta: \"Yaklaşık 50 sn'yi aşan sağlayıcı kesintisi (retry ufku 50–75 sn)\". Etki: \"Mesajlar `failed(exhausted)` olur, kendiliğinden yeniden kuyruğa girmez\". Durum: \"Bilinçli sınır; README'ye\".\n- **K9:** Nokta: \"Ortam varsayımları: izin kontrolü ile gönderim arasındaki kısa yarış (slot beklemesi kadar; normalde 1 sn'nin altında, en fazla kira süresi); Postgres'te `fsync` ve `synchronous_commit` açık; operatör tarafında çift teslim; aynı kişinin farklı adresleri\". Etki: \"Kontrol dışı ya da varsayıma bağlı\". Durum: \"README'ye\".\n- **K8 (o da README'de yok):** Nokta: \"Gerçek sağlayıcı idempotency desteklemezse\". Etki: \"Zaman aşımından sonra yapılan retry çift gönderebilir\". Durum: \"Bilinçli kapsam (gerçek sağlayıcı yok; yol D3/D4'te yazılı); README'ye\".\n- README'ye K8'i de eklersen architecture.md:723'teki cümleyi \"K7 ve K9\" ya da \"K6–K9 README'de\" olarak güncellemen gerekir."
}
```

#### Araç sonucu

```
{"success":true,"message":"Report delivered to your caller."}
```
