# Smart Campaign Composer

[![ci](https://github.com/e-akgul/smart-campaign-composer/actions/workflows/ci.yml/badge.svg)](https://github.com/e-akgul/smart-campaign-composer/actions/workflows/ci.yml)

Pazarlamacının doğal dille yazdığı kampanya isteğini Claude ile hedef kitleye ve SMS/e-posta içeriğine çeviren, onaya sunan ve gönderimi canlı izleten sistem. Bu README şu an iskelet aşamasındadır; tam hâli son fazda yazılacak (R46).

## Ön koşullar

- Docker Engine 25+ ve Docker Compose v2.24+
- GNU Make 3.81+
- Host'ta Go veya Node gerekmez; derleme ve testler container içinde koşar.

## Çalıştırma

```bash
docker compose up
```

`.env` dosyası gerekmez. `ANTHROPIC_API_KEY` tanımlı değilse mock LLM kullanılır. Ayarlanabilen değişkenler `.env.example` dosyasındadır.

Arka planda başlatıp servislerin hazır olmasını beklemek için:

```bash
make up
```

Arayüz: <http://127.0.0.1:8088> (port `WEB_PORT` ile değiştirilebilir). Veritabanı host'a açılmaz.

## LLM ve mock

- `ANTHROPIC_API_KEY` yoksa mock-llm kullanılır; arayüzdeki rozet etkin sağlayıcıyı gösterir. Mock'a sessiz geçiş yoktur: `LLM_PROVIDER=claude` key olmadan açılmaz.
- Ayarlar: `LLM_MODEL` (varsayılan `claude-opus-5-5`), `LLM_EFFORT` (`low`), `LLM_REFUSAL_FALLBACK` (varsayılan `off`: model isteği reddederse adım `LLM_REFUSED` ile biter; `on`: reddedilen istek sunucu tarafında yedek modelle yanıtlanır). Fallback bir beta alanıdır ve gerçek API'yle hiç denenmedi; key'iniz varsa ancak `make smoke-live` ile denedikten sonra açın.
- **Key ile deneme:** Key'i `.env`'e yazın, `make up`, ardından `make smoke-live`. Örnek brief'in kitle ve içerik adımları gerçek Claude API'siyle koşar. Her çağrının modeli, sonucu, süresi ve token'ları yazılır; kimseye mesaj gönderilmez ve key çıktıda görünmez.
- **Üretim sınırı:** Aynı istemci kitle ve içerik üretimini ortalama dakikada 10, art arda en fazla 10 kez başlatabilir (`LLM_RATE_PER_MINUTE`, 0: sınır yok). Fazlası 429 alır ve arayüz kaç saniye beklemek gerektiğini söyler; modele ulaşmayan istek hak harcamaz.
- **Mock senaryoları:** Brief'in sonuna `[mock:<senaryo>]` eklenir (varsayılanı `MOCK_LLM_SCENARIO` belirler); senaryo o kampanyanın her üretiminde tekrarlanır. Tam liste: [docs/api.md](docs/api.md).
  - **Kitle:** `[mock:invalid_json_once]` onarımı, `[mock:rate_limited_once]` `retry-after`'a uyan retry'ı, `[mock:sql_injection]` şehir değerine SQL koyan bir çıktının reddedilmesini, `[mock:uninterpretable]` "yorumlanamadı" yanıtını gösterir.
  - **İçerikte doğruluk uyarıları (R12):**
    - `[mock:wrong_discount]`: içerik brief'te olmayan bir indirim oranı (%50) yazar. İçerik bölümünde "brief'te olmayan bir oran var: %50" uyarıları görünür; brief'te bir oran varsa (örneğin %30), o oranın metinde olmadığı uyarısı da gelir.
    - `[mock:invented_link]`: gövdeye brief'te olmayan bir bağlantı koyar; "brief'te olmayan bir bağlantı var" uyarısı görünür.
  - **İçerik akışı:**
    - `[mock:sms_too_long_once]`: sınırı aşan ilk taslak atılır ve onarılır.
    - `[mock:stream_error_once]`: akış ortasında hata gelir; taslak atılır ve yeniden denenir.
    - `[mock:cut]`: akış kopar; denemeler bitince hata ve "Tekrar dene" görünür.
    - `[mock:slow_thinking]`: ilk metin gelmeden geçen süre sayılır; yaklaşık 100 sn sonra zaman aşımı gelir.

    Akış senaryoları kitle adımını etkilemez.
- **Doğruluk uyarıları:**
  - Uyarılar kaydı engellemez; onaydan önce kabul edilir.
  - Yüzde yazımları aynı değer sayılır: `%30`, `% 30`, `30%`, `30 %` ve `yüzde 30`. Brief'te %30 varken içerikteki "yüzde 30" uyarı vermez, "%50" verir.
  - Yazıyla yazılmış sayılar ("yüzde otuz") tanınmaz; böyle bir oran uyarısız geçer.
- **İçerik ayarları:**
  - `SMS_FOOTER` (boş): SMS'e kendi satırında eklenir ve 160 karaktere sayılır.
  - `PUBLIC_BASE_URL` (`http://127.0.0.1:8088`): e-postadaki abonelikten çıkma bağlantısının adresi. Bağlantı `/abonelik-iptal/<token>` demo sayfasına gider; sayfa şimdilik yalnızca bilgi verir.
  - `UNSUBSCRIBE_HMAC_KEY`: bağlantı token'ının anahtarı. Demo değeri vardır; gerçek kullanımda değiştirin.
  - `MOCK_LLM_CHUNK_DELAY_MS` (`80`): mock akışında parçalar arasındaki gecikme.
- **Mock'un sınırları:** Bir model değildir; birkaç Türkçe kalıp tanır (şehir, "son N gün/hafta/ay", sepet, alışveriş yapan ya da yapmayan, dil, kanal). Yaş, cinsiyet gibi ifade edilemeyen ölçütleri uyarı olarak listeler; hiçbir ölçüt bulamadığı brief'te kural uydurmaz.

## Gönderim ve hız sınırı

Kampanya sayfasında akış şu sırayla ilerler: kitle, içerik, onay, gönder, canlı dashboard.

- **Onay:** Varsa her uyarı tek tek işaretlenir ve kısa bir gerekçe yazılır. Onay, kitleyi, içeriği, kanalları ve SMS altbilgisini kilitler; sonraki bir düzenleme onayı kaldırır.
- **Gönder:** Kanal bazında kişi sayılarıyla bir kez daha sorulur. İstek hemen döner, mesajları worker ardından kuyruğa alır; dashboard o kısa anda "Mesajlar kuyruğa alınıyor…" der. Gönderim başlayınca kampanya düzenlenemez.
- **Dashboard:** Her kanalda kuyrukta, işleniyor, tekrar denenecek, gönderildi, başarısız ve atlandı sayılarını, ilerlemeyi ve iki hızı gösterir:
  - **İstek/sn:** sağlayıcıya giden her istek, tekrar denemeler dahil. Hız sınırının saydığı budur; sınır kanal başına saniyede 90'dır (`SEND_RATE_PER_SECOND`).
  - **Gönderildi/sn:** sağlayıcının kabul ettiği mesajlar. Mock sağlayıcı bilerek hata ürettiği için (%5 5xx, %3 429, %1 kabulden sonra zaman aşımı) yaklaşık 82 görünür.

### Demo: hız sınırını görmek

Örnek brief yaklaşık 400 mesaj üretir ve birkaç saniyede biter. Hız sınırını görmek için binlerce kişiyi seçen bu brief'i kullanın:

> Türkçe konuşan ve son 6 ayda alışveriş yapan kullanıcılara SMS ve e-posta ile %10 indirim duyurusu gönder.

Mock LLM bunu "dil Türkçe ve son 180 günde en az bir alışveriş" kuralına çevirir: 2.405 kişi, SMS 1.607 ve e-posta 1.788 mesaj. Kitleyi çıkarın, içeriği üretin, onaylayın ve gönderin. Gönderim yaklaşık 35 sn sürer. İlk 20–22 sn'de dashboard her kanalda saniyede yaklaşık 90 istek ve 80'in üstünde gönderildi gösterir; kalan süre, son tekrar denemelerin bekleme süresidir.

### Gönderim bitince iki kontrol

```bash
make send-check CAMPAIGN=<kampanya-id>
```

Kampanya kimliği sayfanın adresindedir (`/kampanyalar/<kampanya-id>`). Komut kanal başına şunları yazar:
- **Kayıp ya da çift yok:** dashboard'daki "gönderildi" sayısı, mock sağlayıcının kabul ettiği mesaj sayısına eşit. Hiçbir adres ve hiçbir idempotency anahtarı iki kez kabul edilmemiş.
- **"Çok hızlı" 429 yok:** sağlayıcının kendi hız sınırından gelen 429 sayısı 0. Sağlayıcının bilerek ürettiği rastgele 429'lar ayrı sütunda gösterilir; bunlar beklenir ve her biri bekleme süresinden sonra yeniden denenir.
- **Diğer kontroller:** sağlayıcıya gelen her isteğin worker'da bir deneme kaydı var; herhangi bir 1 saniyede 100'den fazla istek yok.

Bir kontrol tutmazsa komut 1 ile çıkar. `make api-smoke` aynı kontrolleri örnek brief, demo brief ve bütün seed'e yapılan gönderim (R14a ölçümü) için kendiliğinden yapar.

**Mock sağlayıcının ayarları** (`.env.example`):
- `MOCK_PROVIDER_5XX_PERCENT`, `MOCK_PROVIDER_429_PERCENT`, `MOCK_PROVIDER_TIMEOUT_PERCENT`: bilerek üretilen hata oranları (5, 3, 1).
- `MOCK_PROVIDER_LATENCY_MS`: gecikme aralığı (`50-500`).
- `MOCK_PROVIDER_RATE_LIMIT`: kendi sınırı (100/sn).
- `MOCK_PROVIDER_SEED`: hataların tohumu; aynı tohumla aynı istek aynı hatayı alır.

### Dayanıklılık: `make chaos`

Çalışan yığını bilerek bozar ve her adımın sonunda send-check'i koşar:
- **rate:** hatalar kapalı, iki worker ve aynı anda iki kampanya; kanal başına hiçbir 1 saniyede 100'den fazla istek yok, 2.000'i aşan kanalda ortalama 80/sn'nin üstünde.
- **kill-worker:** gönderimin yaklaşık %30'unda worker `kill -9` ile öldürülür, 5 sn sonra yeniden başlar. Uçuştaki mesajlar kira dolunca (30 sn) yeniden alınır; kayıp ve çift yok.
- **provider-down:** mock sağlayıcı 30 sn durur; mesajlar tekrar denenerek tamamlanır. Bu adımda enjekte hatalar kapalıdır, tek arıza kesintidir: 6. deneme ilkinden en az 49,6 sn sonra geldiği için 30 sn'lik kesinti tek başına bir mesajı tüketemez (D26).
- **db-down:** Postgres 20 sn durur; bu sürede API 503 döner, sonra kendiliğinden toparlanır.
- **all-fail:** sağlayıcı her isteği reddeder; her mesaj 6. denemede `failed`, kampanya `completed_with_failures` olur, sonsuz tekrar yok.

Kesinti ve çökme adımlarında sağlayıcıya giden istek sayısı, worker'ın kaydettiği denemelerle birebir tutmayabilir. Bu fark çıktıda nedeniyle birlikte yazılır; kayıp ve çift kontrolleri yine kesindir.

## Zamanlanmış gönderim

Onaylanmış bir kampanya hemen gönderilmek yerine ileri bir tarih ve saate planlanabilir (D28):
- Saatler İstanbul saatiyle seçilir ve gösterilir. Geçmiş bir saat ya da bir dakikadan yakın an seçilemez; en fazla 30 gün ileriye planlanır.
- Planlarken o anki tahmini kitle görünür. Kitle gönderim başladığı anda o anki verilerle yeniden belirlenir: örnek brief'teki "son 30 günde satın alma yok" kuralında, arada alışveriş yapan kişiye hatırlatma gitmez.
- Planlanmış kampanya düzenlenemez; önce plan iptal edilir. Saat gelene kadar "Planı iptal et" ile iptal edilir.
- Plan veritabanında durur. Sistem kapalıyken saat geçerse worker açılınca gönderimi başlatır; dashboard planlanan saati, başlama saatini ve gecikmeyi gösterir.
- İki worker olsa da gönderim bir kez başlar; iptal ile başlama aynı ana denk gelirse yalnızca biri olur. Hız sınırı, çift gönderim yasağı ve gönderim anındaki izin kontrolü aynen geçerlidir.

**Nasıl denenir:**
1. `make up`, ardından `http://127.0.0.1:8088`'de örnek brief'le bir kampanya oluşturun, kitleyi ve içeriği üretip onaylayın.
2. Onay kartında "İleri bir zamana planla"ya basın, 2–3 dakika sonrasını seçip "Planla"ya basın. Liste ve kampanya sayfası "Planlandı" ve saati gösterir; brief ve içerik düzenlenemez.
3. Saat gelince sayfa kendiliğinden gönderime geçer ve dashboard planlanan ile başlama saatini gösterir.
4. Gecikmeyi görmek için: planlayın, saat gelmeden `docker compose stop worker` ile worker'ı durdurun, saat geçtikten bir süre sonra `docker compose start worker`. Gönderim başlar ve dashboard gecikmeyi dakika olarak yazar.
5. İptal için saat gelmeden "Planı iptal et"e basın; kampanya yeniden onaylı olur.

## Kullanıcının diline göre içerik

Bir kampanya Türkçenin yanında İngilizce de yazılabilir (D30). Seed'deki kullanıcıların yaklaşık %10'unun dili İngilizce; örnek brief'in kitlesinde 291 kişiden 29'u.
- Brief kartında ya da yeni kampanya formunda "İngilizce konuşanlara İngilizce metin gönder" açılır.
- Model iki metni tek seferde yazar; içerik adımında "Türkçe" ve "İngilizce" sekmeleri görünür. Her metin aynı sınırlardan ve doğruluk kontrollerinden ayrı geçer (tarih ve son gün kontrolleri yalnızca Türkçede).
- Dili İngilizce olan alıcıya İngilizce metin gider; adı yoksa "Valued customer" yazılır, e-postanın abonelikten çıkma satırı da İngilizcedir. Diğer herkes Türkçesini alır.
- İngilizce açık ama İngilizce metin yoksa onay beklenir ("İngilizce metin eksik").

**A/B varyantları:** "A/B testi: her dilde iki metin" açılırsa model her dilde aynı teklifi iki farklı biçimde yazar (Türkçe A ve B, İngilizce A ve B). Her dilin alıcıları kişiye göre sabit biçimde ikiye bölünür: aynı kişi SMS'te ve e-postada aynı metni alır. Dashboard "Metin setleri" kartında her kolu ayrı sayar. Kazanan seçilmez: sahte sağlayıcı açılma ya da tıklama verisi üretmiyor. Küçük kitlede kollar tam yarı yarıya olmayabilir; pay kartta görünür.

**Nasıl denenir:** örnek brief'le kampanya oluşturun, İngilizce seçeneğini (ve isterseniz A/B testini) açın, kitleyi ve içeriği üretin. İçerik adımında "İngilizce" sekmesine geçin. Önizle'de dili İngilizce olan bir alıcı seçin: "Bu alıcı İngilizce metni alır" yazar. Gönderimden sonra `make psql` ile `SELECT variant, count(*) FROM messages WHERE campaign_id = '<id>' GROUP BY 1;` İngilizce mesajları sayar.

## Tarayıcı testi ve ekran görüntüleri

`make e2e`, çalışan yığında örnek brief'i bir kullanıcı gibi baştan sona götürür (Playwright, Chromium):
1. Yeni kampanya sayfasında brief yazılır.
2. Kitle çıkarılır: SMS 192, e-posta 215.
3. İçerik ekrana akarak gelir (en az 5 ara güncelleme).
4. Onaylanır ve gönderilir.
5. Gönderim sürerken api yeniden başlatılır; dashboard kendiliğinden yeniden bağlanır ve sayılar tutarlı kalır (R20d).
6. Dashboard `Tamamlandı` gösterir.

Sonra aynı kampanyaya send-check koşar. Yığın sahte modelle çalışmıyorsa (API key varsa) komut baştan durur. Bekleme sınırları geniştir (yavaş CI'da rastgele kırmızı olmasın); ölçülen süreler çıktıya yazılır. Önce `make up` gerekir. CI'da ayrı iştir; başarısız koşunun izi (trace) artifact olarak saklanır.

`make screenshots` aynı akışı koşar ve ekran görüntülerini `docs/img/`'e yazar: masaüstü (1280 px) ve telefon genişliği (390 px).

Sayfa düzeni (D29): üstte adım çubuğu (Brief → Kitle → İçerik → Onay → Gönderim), solda üzerinde çalışılan adım, sağda gidecek kişi sayıları ve onayı bekleten engeller. İçerik yazılırken yanında SMS balonu ve e-posta kartı olarak görünür. Gönderim başlayınca dashboard sayfanın başına geçer: kanal başına sayılar ve hız sınırıyla yan yana saniyelik istek grafiği. Arayüz sistemin açık ya da koyu temasını izler.

> **Ekran görüntüleri sahte modelle alınmıştır.** Kitle kuralı ve metinler mock-llm'in ürettiğidir; gerçek Claude'un çıktısı farklı olabilir (bkz. Bilinen sınırlamalar).

| Kitle | İçerik |
|---|---|
| ![Kitle: kural ve kanal başına erişim](docs/img/02-kitle.png) | ![İçerik: akarak gelen ve doğrulanan metin](docs/img/03-icerik.png) |

| Onay | Gönderim |
|---|---|
| ![Onay](docs/img/04-onay.png) | ![Dashboard: tamamlanan gönderim](docs/img/05-gonderim.png) |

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
| `make send-check CAMPAIGN=<id>` | Biten bir gönderimi mock sağlayıcının kayıtlarıyla karşılaştırır; kanal başına 1 sn'lik tepe değeri hem gönderdiğimiz anda hem sağlayıcıya varışta gösterir |
| `make metrics` | Çalışan api ve worker'ın metriklerini basar (gönderim, kuyruk, LLM) |
| `make chaos` | Yığını bilerek bozar (worker'ı öldürme, sağlayıcı ve veritabanı kesintisi, %100 hata, hız ölçümü) ve kayıp ya da çift mesaj olmadığını kontrol eder |
| `make provider-faults P5XX=40` | mock sağlayıcının hata oranlarını değiştirir; değersiz çağrı varsayılanlara döner |
| `make scale-check` | 100.000 kullanıcıyla sayım ve kuyruğa alma süresini ayrı bir yığında ölçer. Son ölçüm (2026-12-01, yerel arm64): bütün tabanın sayımı 0,96 sn (sınır 2 sn); gönder 0,22 sn'de döndü, 139.454 mesaj gönderden 0,36 sn sonra kuyruktaydı (sınır 30 sn) (R37b) |
| `make image-scan` | İmajları bilinen zafiyetlere karşı tarar (Trivy); düzeltmesi olan kritik bulguda başarısız olur |
| `make e2e` | Tarayıcı testi: örnek brief'i çalışan yığında yeni kampanya sayfasından biten gönderime kadar götürür, sonra send-check |
| `make screenshots` | Aynı akıştan README ekran görüntülerini `docs/img/`'e yazar (sahte modelle) |
| `make verify` | Faz sonu doğrulaması: lint, test, yığının sağlığı, API smoke testi ve tarayıcı testi; ilk hatada durur |
| `make secrets-scan` | gitleaks ile git geçmişi ve commit'lenebilecek dosyalar |

## Geliştirme

Klonladıktan sonra bir kez:

```bash
make hooks
```

Bu komut git pre-commit hook'unu kurar: her commit'te staged dosyalar ve `ai-sessions/` gitleaks ile taranır (Docker'da). CI her push ve PR'da `make lint`, `make test`, compose smoke testi, `make chaos`, `make image-scan` ve `make secrets-scan` koşar.

Mimari ve kararlar: [docs/architecture.md](docs/architecture.md), [DECISIONS.md](DECISIONS.md).
