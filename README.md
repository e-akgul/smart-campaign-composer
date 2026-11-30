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
- Ayarlar: `LLM_MODEL` (varsayılan `claude-opus-5-5`), `LLM_EFFORT` (`low`), `LLM_REFUSAL_FALLBACK` (`on`: reddedilen istek sunucu tarafında yedek modelle yanıtlanır; beta alanı canlı doğrulanamadı, API reddederse `off` yapın).
- **Mock senaryoları:** Brief'in sonuna `[mock:<senaryo>]` eklenir (varsayılanı `MOCK_LLM_SCENARIO` belirler). Örnekler (her üretimde tekrarlanır): `[mock:invalid_json_once]` onarımı, `[mock:rate_limited_once]` `retry-after`'a uyan retry'ı, `[mock:sql_injection]` şehir değerine SQL koyan bir çıktının reddedilmesini, `[mock:uninterpretable]` "yorumlanamadı" yanıtını gösterir. Tam liste: [docs/api.md](docs/api.md).
- **Mock'un sınırları:** Bir model değildir; birkaç Türkçe kalıp tanır (şehir, "son N gün/hafta/ay", sepet, alışveriş yapan ya da yapmayan, dil, kanal). Yaş, cinsiyet gibi ifade edilemeyen ölçütleri uyarı olarak listeler; hiçbir ölçüt bulamadığı brief'te kural uydurmaz.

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
| `make api-smoke` | Örnek brief'i çalışan yığında, nginx üzerinden API'ye koşar |
| `make verify` | Faz sonu doğrulaması: lint, test, yığının sağlığı ve API smoke testi; ilk hatada durur |
| `make secrets-scan` | gitleaks ile git geçmişi ve commit'lenebilecek dosyalar |

## Geliştirme

Klonladıktan sonra bir kez:

```bash
make hooks
```

Bu komut git pre-commit hook'unu kurar: her commit'te staged dosyalar ve `ai-sessions/` gitleaks ile taranır (Docker'da). CI her push ve PR'da `make lint`, `make test`, compose smoke testi ve `make secrets-scan` koşar.

Mimari ve kararlar: [docs/architecture.md](docs/architecture.md), [DECISIONS.md](DECISIONS.md).
