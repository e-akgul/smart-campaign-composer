# Teknik Kararlar

**Belge durumu:** Kabul edildi (Faz 2, 2026-11-28). D0–D15'in hepsi kabul edildi. D2'de veritabanı satırı bilinçli olarak tutuldu; review notu D2'de. 2026-11-29: D1–D4 revize edildi (kayıp ve çift gönderim senaryoları: architecture.md §10).

- Mimari: [docs/architecture.md](docs/architecture.md)
- Gereksinimler: [docs/requirements.md](docs/requirements.md) (R1–R61, Y1–Y25)

Her karar şu başlıklarla yazılır: bağlam, seçenekler, karar, gerekçe, bedel, ilgili gereksinimler, durum. Durum değerleri: Önerildi / Kabul / Değiştirildi.

## Özet

| ID | Konu | Karar | Durum |
|---|---|---|---|
| D0 | Mimari | Seçenek A: Postgres merkezli | Kabul |
| D1 | Kuyruk | `messages` tablosu; `SKIP LOCKED` ile kiralama; kiralama ve deneme sayısı ayrı | Kabul |
| D2 | Global 100/sn | Postgres'te kanal başına GCRA satırı, 95/sn | Kabul |
| D3 | Çift gönderim | Tekil kısıtlar + korunan yazımlar + deterministik idempotency anahtarı | Kabul |
| D4 | Retry | Bekleme satırda (`next_attempt_at`); hata sınıfları; toplam bekleme ≤ 5 dk | Kabul |
| D5 | Segment kuralı | Düz, sürümlü, beyaz listeli JSON DSL | Kabul |
| D6 | LLM akışı | Resmî Go SDK + wire uyumlu mock-llm; base URL ile geçiş | Kabul |
| D7 | Canlı güncelleme | SSE, 500 ms'lik tam anlık görüntüler | Kabul |
| D8 | Durum makineleri | Az durumlu kampanya ve mesaj makinesi; CAS geçişleri | Kabul |
| D9 | `make test` | Docker içinde, internetsiz ağda | Kabul |
| D10 | Yetki kapsamı | Giriş yok; localhost sınırı; CSRF ve DNS rebinding koruması | Kabul |
| D11 | Seed alanları | Kullanıcı + olay tablosu; deterministik; açılışta kaydırma | Kabul |
| D12 | "Gönderildi"nin anlamı | Sağlayıcının kabulü; teslim değil | Kabul |
| D13 | Tekrarlanan istek ve eşzamanlı düzenleme | `Idempotency-Key`, CAS, `If-Match`, üretim kirası | Kabul |
| D14 | Teknoloji yığını | PostgreSQL 16, `net/http`, pgx, goose, `jsonschema/v6`, Vue 3 + Vite, nginx | Kabul |
| D15 | Faz 1'den kalan noktalar | Abonelikten çıkma bağlantısı, NFC, eşikler | Kabul |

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
  - Kuyruğa alma, durum geçişiyle aynı transaction'da yapılır; outbox, aktarıcı ve mutabakat gerekmez.
  - Kuyruk durumu dashboard durumuyla aynı olduğu için R20c tek sorguyla tutar.
  - Her garanti bir SQL ifadesidir ve gerçek Postgres'te test edilir.
  - B'nin avantajı (serbest yatay ölçek) yalnızca ölçek yolunda işe yarıyor. Mesaj başına durum güncellemesi B'de de Postgres'e gittiği için DB yükünü de azaltmıyor.
- **Bedel:** Büyük ölçekte kuyruğun Kafka'ya taşınması gerekir (architecture.md §9).
- **İlgili:** R14, R15, R16, R20, R35, R37, R42.
- **Durum:** Kabul (2026-11-28).

## D1 — Kuyruk

- **Bağlam:** Gönderim asenkron olmalı (R14); API ya da worker yeniden başlasa da bekleyen mesaj kaybolmamalı (R14c, R35).
- **Seçenekler:**
  - (a) `messages` tablosu kuyruk olarak (`FOR UPDATE SKIP LOCKED`);
  - (b) River (Postgres tabanlı iş kütüphanesi);
  - (c) Redis Streams + outbox;
  - (d) RabbitMQ;
  - (e) süreç içi kanal (kalıcı değil, R14c'yi karşılamaz).
- **Karar:** (a).
  - Kiralama tek bir ifadedir: `UPDATE … WHERE id IN (SELECT … ORDER BY next_attempt_at LIMIT n FOR UPDATE SKIP LOCKED)`. İfade durumu `in_flight` yapar, yeni bir `lease_token` verir, `claim_count`'u 1 artırır ve `next_attempt_at = now() + 30 sn` yazar. Sağlayıcı deneme sayısı (`attempts`) yalnızca HTTP isteği gerçekten gönderildiğinde artar.
  - Böylece kirası dolan mesaj yeniden "zamanı gelmiş" olur: tek koşul, tek kısmi indeks.
  - Kiralama, HTTP çağrısından önce commit edilir.
  - SIGTERM'de yeni kiralama yapılmaz ve gönderilmemiş kiralar bırakılır. Entrypoint exec biçiminde olduğu için sinyal binary'ye ulaşır.
- **Gerekçe:** Kuyruğa alma durum geçişiyle aynı transaction'da yapılır; ayrı bir kuyruk sistemi ve çift yazma yoktur. Worker'ı sürekli çökerten ("zehirli") bir mesaj en fazla 10 kiralamada `failed(exhausted)` olur. Mesajla ilgisiz bir çökme döngüsü ise sağlayıcı deneme hakkını (6) tüketmez.
- **Bedel:** Verim tavanı Postgres'e bağlı; saniyede 200 mesajda önemsiz. Büyük ölçekte Kafka'ya geçiş gerekir.
- **Revizyon (2026-11-29):** Kiralama sayısı ile sağlayıcı deneme sayısı ayrıldı (K4; senaryo S38, architecture.md §10).
- **İlgili:** R14, R16, R35.
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi).

## D2 — Kanal başına global 100/sn (birden çok worker olsa bile)

- **Bağlam:** Kanal başına sağlayıcı çağrıları (retry'lar dahil) herhangi bir kayan 1 sn'lik pencerede 100'ü aşmamalı; sınır tüm kampanyalar ve worker'lar için ortak olmalı. Hata enjeksiyonu kapalıyken ortalama ≥ 80/sn verim sağlanmalı (R15, Y10).
- **Seçenekler:**
  - (a) Postgres'te kanal başına patlamasız GCRA satırı;
  - (b) kanal başına lider (advisory lock) + yerel limitleyici;
  - (c) Redis'te GCRA;
  - (d) worker başına 100/N;
  - (e) `golang.org/x/time/rate` + "tek worker" kuralı.
- **Karar:** (a).
  - Ayırtma tek bir ifadedir: `UPDATE rate_limits SET tat = greatest(tat, clock_timestamp()) + n·I RETURNING …`. Her worker n slotluk bir parti ayırtır ve ilk slota kalan *göreli* süreyi bekler; host saatleri farklı olsa da sonuç değişmez.
  - Slotunu 5 ms'den fazla kaçıran gönderim yeni slot ayırtır. Retry'lar da slot alır.
  - Hız 95/sn'ye ayarlanır (I ≈ 10,5 ms). Böylece herhangi bir 1 sn'lik pencerede en fazla 96 gönderim olur.
  - Kanal başına 64 gönderici ve `MaxIdleConnsPerHost ≥ 64` kullanılır. Little yasasına göre 95/sn × 0,5 sn gecikme ≈ 48 eşzamanlı istek gerekir. Go'nun varsayılanı 2'dir; değiştirilmezse R15c tutmaz.
- **Gerekçe:** Worker sayısından bağımsız olarak doğru; lider seçimi yok; durum yeniden başlatmada kaybolmaz.
  - (b) lider değişiminde bekleme ve "zombi lider" sorunları getirir.
  - (c) ek bir bileşen ister.
  - (d) worker sayısı değişince bozulur.
  - (e) sayacı süreç belleğinde tutar; iki replikada kanal toplamı 200/sn olur.
- **Bedel:** Her partide bir DB turu. Slot ayırtıp çöken bir worker yalnızca verimi biraz düşürür, sınırı aşmaz.
- **Review notu (2026-11-28):** Tek worker'da `x/time/rate` yeter miydi diye soruldu.
  - Yeterdi, ama yalnızca tek worker garanti edilebilirse. Bu garanti kırılgan: `docker compose up --scale worker=2` (R37c), ikinci bir compose projesi ya da eskisi kapanmadan başlayan yeni konteyner sınırı sessizce ikiye katlar. Yerel sayaç da yeniden başlatmada sıfırlanır.
  - Kullanılsaydı burst 1 olmak zorundaydı (`rate.NewLimiter(95, 1)`). Burst 100 ile sistem boşta kaldıktan sonra 100 mesajı birden gönderir; bir saniyelik pencerede yaklaşık 200 mesaj olur ve R15a bozulur.
  - Sonuç: "birden çok worker olsa bile" koşulu için veritabanı satırı tutuldu.
- **Revizyon (2026-11-29):** Ayırtılan slotun zamanı kiranın bitişinden sonraysa worker mesajı bırakır; slot boşa gider ama mesaj iki worker'da işlenmez (K3; senaryo S37).
- **İlgili:** R15, R37, Y10.
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi).

## D3 — Çift gönderimin önlenmesi

- **Bağlam:** Aynı kişiye aynı mesaj iki kez gitmemeli (R16); retry de var. İki gereksinim, sağlayıcının mesajı kabul edip yanıtın kaybolduğu anda çatışır (Y9).
- **Seçenekler:**
  - (a) at-least-once + idempotent alıcı;
  - (b) at-most-once: zaman aşımında retry yok, `unknown` + mutabakat;
  - (c) yalnızca sağlayıcı tarafında tekilleştirme.
- **Karar:** (a). Koruma katmanları:
  - **DB:** Tekil kısıtlar (kampanya, kanal, alıcı) ve (kampanya, kanal, normalize adres). Gönder CAS'ı ve `INSERT … ON CONFLICT DO NOTHING` aynı transaction'da.
  - **Worker:** Sonuç yazımları kira token'ıyla korunur. Mesaj kimliği (kampanya, kanal, alıcı) üzerinden UUIDv5 ile deterministik üretilir ve `Idempotency-Key` olarak kullanılır; satır yeniden oluşturulsa da anahtar aynı kalır. İçerik bir kez render edilip saklanır; her denemede bayt olarak aynı içerik gönderilir.
  - **mock-provider:** Anahtarı alır almaz atomik olarak ayırtır ve kalıcı saklar (Postgres'te `mock_provider` şeması). Yanıtları:
    - önceden kabul edilmişse ilk kimlikle 200 (tekrar);
    - hâlâ işleniyorsa 409 (retry edilebilir);
    - içerik farklıysa 422;
    - 30 sn içinde tamamlanmayan "işleniyor" rezervasyonu düşer; mesaj kabul edilmemiş sayılır ve aynı anahtarla yeniden denenebilir (K2).
  - **Belirsiz sonuç** (kabul edildi, yanıt kayboldu): retry → tekrar yanıtı → `sent`.
- **Gerekçe:** Retry ile "iki kez gitmez" kuralını birlikte sağlayan yol budur: at-least-once teslim + idempotent alıcı = etkin olarak bir kez. (b) mesaj kaybettirir; (c) tek başına kırılgandır.
- **Bedel:** Sağlayıcının idempotency desteğine dayanır. Desteklemeyen sağlayıcıda retry'dan önce istemci referansıyla durum sorgulanır; mock bunun için anahtarla bir durum endpoint'i sunar. Testler yinelenenleri anahtarla değil (kampanya, kanal, adres) ile sayar.
- **Revizyon (2026-11-29):** Rezervasyon zaman aşımı (K2) ve deterministik mesaj kimliği (K5) eklendi; senaryolar architecture.md §10'da (S30, S39).
- **İlgili:** R16, R18, R33, Y8, Y9.
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi).

## D4 — Retry'ın uygulanması

- **Bağlam:** Geçici hatalar backoff ile yeniden denenmeli. 429'da `Retry-After`'a uyulmalı. Bekleyen bir mesaj diğerlerini durdurmamalı (R17).
- **Seçenekler:**
  - (a) bekleme mesaj satırında (`next_attempt_at`);
  - (b) worker belleğinde uyuma ya da zamanlayıcı;
  - (c) RabbitMQ DLX ya da Redis ZSET ile gecikme kuyruğu.
- **Karar:** (a).
  - Geçici hatada durum `retry` olur: `next_attempt_at = DB now() + backoff`. Backoff 2 sn × 2ⁿ, tavan 60 sn, ±%20 jitter, en fazla 6 deneme. 429'da max(`Retry-After`, backoff). `Retry-After`'a her zaman uyulur; ama ilk denemeden itibaren toplam bekleme 5 dk'yı aşacaksa mesaj beklemez, `failed(exhausted)` olur (K1).
  - Kiralama sorgusu, zamanı gelen mesajı yeniden alır.
  - Hata sınıfları:

    | Durum | Sınıf | Davranış |
    |---|---|---|
    | Bağlantı reddedildi | İstek hiç gitmedi | Güvenle retry |
    | İstek gittikten sonra zaman aşımı | Belirsiz | Retry (idempotency sayesinde güvenli) |
    | 5xx, 429 | Geçici | Retry |
    | 400, 422 | Kalıcı | `failed(rejected)` |

  - Denemeler belirsiz hatalarla biterse anahtar sağlayıcıda sorgulanır. Sonuç ya `sent` ya da `failed(outcome_unknown)` olur.
- **Gerekçe:** Kimse uyumaz, yeniden başlatmada bir şey kaybolmaz, bekleyen mesaj arkadakileri durdurmaz (head-of-line blocking yok). Ek bileşen gerekmez. (b) çökmede kaybolur ve kuyruğu tıkar; (c) yeni bir bileşen getirir.
- **Bedel:** Yaklaşık 250 ms'lik yoklama ayrıntısı. Zamanı gelenleri seçen sorgu için kısmi indeks şart.
- **Revizyon (2026-11-29):** Toplam bekleme sınırı eklendi (K1); önceki metinde büyük bir `Retry-After` mesajı sınırsız bekletebiliyordu. `Retry-After`'ı 60 sn'ye kırpmak da düşünüldü, ama R17b'yle (`Retry-After` dolmadan retry yok) çeliştiği için alınmadı.
- **İlgili:** R17, R35.
- **Durum:** Kabul (2026-11-28; 2026-11-29'da revize edildi).

## D5 — Segment kuralının temsili

- **Bağlam:** LLM'in ürettiği kural backend'de doğrulanmalı; LLM asla SQL üretmemeli (R3). Kural insan-okunur gösterilebilmeli (R5) ve kanonik değerlere eşlenmeli (R31).
- **Seçenekler:**
  - (a) düz, sürümlü, beyaz listeli JSON DSL;
  - (b) LLM'e ayrıştırıcı izin listesiyle SQL yazdırmak;
  - (c) özyinelemeli AST (JSONLogic benzeri);
  - (d) bellekte değerlendirilen CEL ifadeleri.
- **Karar:** (a) `segment.v1`: `conditions[{field, op, value / values, window_days}]`, `unmapped[]`, `channel_hint`.
  - **Şema:** `field` ve `op`, alan tipi başına bir `anyOf` dalında `enum`/`const` olarak tanımlanır (structured outputs bunu destekler). Sayı aralıkları sunucuda kontrol edilir; structured outputs `minimum`/`maximum` desteklemez.
  - **Ham bayt doğrulaması:** Önce ham bayt JSON şemaya göre doğrulanır. Nedeni Go'nun JSON çözücüsü: eksik alanı sıfır değerle doldurur, bilinmeyen anahtarı yok sayar, yinelenen anahtarda sonuncuyu tutar.
  - **Alan kayıt defteri:** tip, operatör, 1–365 gün, ≤ 20 koşul, boş olmama.
  - **Kanonikleştirme:** Değerler açıkça İ/I/ı/i katlanarak kanonik koda çevrilir; `lower()` ya da `toLowerCase()` kullanılmaz.
  - **Derleyici:** Yalnızca kayıt defterindeki SQL parçalarını ve bağlı parametreleri üretir; `as_of` da parametredir (sabit saatli testler için). Sayım ve kuyruğa alma aynı koşul üreticisini kullanır.
  - **İzin ve iletişim koşulları** kanal katmanından gelir, kuraldan değil.
  - **Arayüz metni** kuraldan üretilir, LLM'in açıklamasından değil.
- **Gerekçe:** Doğrulanabilirlik ifade gücünden önce gelir; DSL'e sığmayan kriter `unmapped`'e gider. "İzni yok say, herkese gönder" gibi brief'ler etkisiz kalır.
  - (b) salt-okunur replikada bile kişisel verileri açar ve izin filtresini atlatabilir.
  - (c) structured outputs ile uyumsuz, doğrulaması zor.
  - (d) LLM çıktısını kısıtlamak zor.
- **Bedel:** "Son sepete eklemeden sonra satın alma yok" gibi sıralı olay koşulları ifade edilemez (Y2 ve Y3'te kabul edildi).
- **İlgili:** R2, R3, R4, R5, R31, Y2, Y3.
- **Durum:** Kabul (2026-11-28).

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
- **Bedel:** mock-llm'in wire biçimini birebir taklit etmesi gerekir. Go SDK'nın structured outputs desteği kod fazında SDK deposundan doğrulanacak; desteklenmezse JSON şema prompt'ta verilir. Backend doğrulaması her durumda zaten zorunlu. Sunucu tarafı `fallbacks` (beta) key olmadan doğrulanamadığı için ertelendi.
- **İlgili:** R7, R24, R25, R26, R27, R28, R29, R30, R32, Y12, Y13, Y21.
- **Durum:** Kabul (2026-11-28).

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
- **İlgili:** R7, R20, R21, R39.
- **Durum:** Kabul (2026-11-28).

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
    - Onaylıyken düzenleme `draft`'a döndürür.
    - Hazır olma veriden türetilir: geçerli segment ve içerik sürümü, kitle > 0.
    - Üretim bir durum değil, kira sütunudur.
  - **Mesaj:** `pending → in_flight → sent / retry / failed(neden) / skipped(neden)`.
    - `retry → in_flight`.
    - Kira dolunca geri alma `in_flight → in_flight` olur (yeni token).
  - **Mekanizma:**
    - Tek bir Go geçiş tablosu; her geçiş `UPDATE … WHERE status = $from [AND version = $v]` ile yapılır.
    - 0 satır etkilenirse güncel durumla birlikte 409 döner.
    - Tablo testi her (durum, eylem) çiftini kapsar.
    - Bonus durumlar (`scheduled`, `cancelled`) sonradan eklenebilir.
  - **Diyagramlar:** architecture.md §5.
- **Gerekçe:** Durum az, geçiş tablosu sıkı. Üretim sırasında API çökerse kira dolar. Tamamlanma yarışını (son iki mesaj aynı anda biter) ayrı bir finalizer çözer.
  - (b) geçişleri denetlenemez kılar.
  - (c) ve (d) bu ölçek için gereksiz karmaşıklık.
- **Bedel:** Yeni bir durum (iptal, zamanlama) eklemek geçiş tablosunu ve testlerini genişletir.
- **İlgili:** R13, R33, R34, R56.
- **Durum:** Kabul (2026-11-28).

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
    - api, worker ve iki mock süreç içinde başlatılır (httptest, sahte saat).
    - "Çökme", kirası olan bir worker'ı bırakmak demektir.
    - Paralel paketlerin her biri, migration'ları uygulanmış bir şablondan kopyalanan kendi DB'sini alır.
  - **Frontend:** Vitest + `vue-tsc`.
  - **Ortak test vektörleri:** Karakter sayımı ve render için tek bir JSON dosyasını Go ve Vitest birlikte kullanır.
  - **Deterministik hatalar:** Mock hataları paylaşılan bir rastgele akıştan değil `H(seed, anahtar, deneme)`'den türetilir; goroutine sırası sonucu değiştirmez.
  - **Bonus:** `make e2e` compose yığınına karşı Playwright koşar.
- **Gerekçe:** Değerlendiricide yalnızca Docker ve make yeter; dış ağ yasağı ağ düzeyinde garanti edilir; sonuçlar tekrarlanabilir.
  - (b) değerlendiriciye ek kurulum yükler.
  - (c) konteyner içinden Docker soketi ister.
- **Bedel:** İlk koşuda imaj build süresi (önbellek volume'leri yardımcı olur).
- **İlgili:** R27, R43, R44, R45, R57, Y22.
- **Durum:** Kabul (2026-11-28).

## D10 — Uygulama içi yetki kapsamı

- **Bağlam:** "Kullanıcı izinleri" alıcıların kanal izni olarak yorumlandı; uygulama girişi MVP dışı (Y1). Yine de yerel servis kötüye kullanılmamalı (R36).
- **Seçenekler:**
  - (a) giriş yok + localhost sınırı + CSRF ve DNS rebinding koruması;
  - (b) statik API token;
  - (c) roller ve dört göz onayı olan giriş (R60);
  - (d) OIDC.
- **Karar:** (a).
  - Bir middleware sabit bir aktör (`demo-operator`) ekler ve onaylara yazar; R60 için kanca burasıdır.
  - Portlar yalnızca `127.0.0.1`'e açılır, SPA aynı origin'de, CORS izin listesiyle.
  - Kimlik doğrulama olmadığı için herhangi bir web sayfası localhost'a POST atabilir (drive-by CSRF). Bu yüzden veri değiştiren istekler `application/json` ve `Idempotency-Key` başlığını zorunlu tutar. Bu, CORS ön kontrolünü (preflight) zorlar; yabancı origin'ler reddedilir.
  - Host başlığı izin listesi DNS rebinding'i engeller.
- **Gerekçe:** Yerel demoda güvenlik kazandırmayan karmaşıklıktan kaçınılır; gerçek bir saldırı yolu (CSRF) yine de kapanır.
  - (b) frontend'e gömülmek zorunda olduğu için sahte güvenlik.
  - (c) bonus olarak kalır (R60).
  - (d) bu kapsam için gereksiz.
- **Bedel:** Gerçek hesap verebilirlik yok; dışa açık bir ortamda bu hâliyle kullanılamaz. README'de açıkça yazılır.
- **İlgili:** R36, R60, Y1.
- **Durum:** Kabul (2026-11-28).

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
- **Durum:** Kabul (2026-11-28).

## D12 — Gönderim durumunun anlamı

- **Bağlam:** Dashboard "gönderildi" diyorsa bunun doğrulanabilir bir karşılığı olmalı; teslim takibi kapsam dışı (Y19).
- **Seçenekler:**
  - (a) `sent` = sağlayıcının kabulü;
  - (b) `sent` = istek bizden çıktı;
  - (c) `sent` = teslim edildi (teslim raporu, R58).
- **Karar:** (a).
  - `sent`: sağlayıcı bu anahtarın sorumluluğunu aldı; 2xx ya da önceki kabulün tekrarı. Sağlayıcı kimliği saklanır.
  - Belirsiz sonuç, bir tekrar onaylayana kadar bitmemiş sayılır.
  - Başarısızlık nedenleri: `rejected`, `exhausted`, `outcome_unknown` (arayüzde "belirsiz"), `render_limit`.
  - Atlanma nedenleri: `no_consent`, `invalid_contact`.
  - Metrikler yalnızca korunan yazım başarılı olunca artar.
  - Arayüzde her durum Türkçe etiket ve açıklamayla gösterilir.
- **Gerekçe:** Doğrulanabilen tek gerçek sağlayıcının kabulüdür.
  - (b) zaman aşımında belirsiz kalır.
  - (c) teslim raporu gerektirir (bonus).
- **Bedel:** Sayılar kısa süre geride kalabilir; teslim edilmeyen mesajlar görünmez.
- **İlgili:** R20, R22, R58, Y19.
- **Durum:** Kabul (2026-11-28).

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
    - `Idempotency-Key` oluşturma, onay ve gönderde zorunlu.
    - (kapsam, anahtar) birincil anahtarlı satır, istek özeti ve yanıtla birlikte, etkiyle aynı transaction'da yazılır.
    - Aynı anahtarla eşzamanlı gelen ikinci istek, ilki commit edene kadar bekler ve onun yanıtını tekrarlar; ilki geri alındıysa kendisi devam eder.
    - Aynı anahtar, farklı gövde → 422.
  - **Geçişler** her durumda CAS ile yapılır: 20 paralel gönder → bir 202, on dokuz 409.
  - **Düzenleme ve onay:**
    - Düzenlemeler değişmez sürüm oluşturur ve `If-Match` ister.
    - Onay, kullanıcının gördüğü sürümleri belirtir. B sekmesinde düzenleme yapılmışken A sekmesinden onay verilemez.
  - **Üretim:** Kira doluysa ikinci üretim isteği 409 alır.
  - **Arayüz:** Butonlar istek süresince pasif kalır.
- **Gerekçe:** Etkiyle anahtar kaydı arasında çökme olsa da anlam kesin kalır.
  - (b) birden çok API örneğinde çalışmaz.
  - (c) DB etkisiyle atomik değil.
  - (d) veri kaybettirir.
- **Bedel:** İstek başına bir satır ve 24 saatlik temizlik.
- **İlgili:** R33, R39.
- **Durum:** Kabul (2026-11-28).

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

- **İlgili:** R24, R36, R40, R42, R61.
- **Durum:** Kabul (2026-11-28).

## D15 — Faz 1'den kalan noktalar

| Nokta | Karar | Alternatif |
|---|---|---|
| Abonelikten çıkma bağlantısı (R9e) | Mesaj başına rastgele token'lı `{PUBLIC_BASE_URL}/abonelik-iptal/{token}`; token mesaj satırında. Bağlantının izni kapatan bir endpoint'e gitmesi bonus. | Sabit bağlantı; HMAC token |
| Seed zamanı (R19c) | Her açılışta `now − anchor_at` kadar kaydırma (D11) | Her açılışta yeniden seed (kampanyaları siler) |
| Canlı akış biçimi (R21b) | SSE (D7) | WebSocket |
| Model (R28c) | Varsayılan `claude-opus-5-5`, env ile değiştirilebilir (D6) | — |
| Metin normalleştirme | Tüm metin girdileri NFC'ye; sayım kod noktasıyla (R8b) | Normalleştirmesiz (NFD'de "ş" iki karakter sayılır) |
| Eşikler | R satırlarındaki öneriler aynen kabul (zaman aşımları, retry, kira, limitler); hız sınırı 95/sn (D2) | — |

- **İlgili:** R8, R9, R19, R21, R28.
- **Durum:** Kabul (2026-11-28).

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
