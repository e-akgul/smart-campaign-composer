# API

Uygulamanın HTTP arayüzü (R21d). Tarayıcı API'ye nginx üzerinden, aynı origin'den ulaşır: `http://127.0.0.1:8088/api/...` (port `WEB_PORT` ile değişir). Kararlar: D10 (istek kapısı), D13 (tekrarlanan istekler ve sürüm), D19 (sözleşme), D7 (canlı akış).

Örneklerdeki `$BASE` `http://127.0.0.1:8088`'dir. Gövdeler JSON'dur; metinler NFC'ye çevrilir, uzunluklar kod noktasıyla sayılır (Y4).

## İstek kapısı

Her `/api/` isteği şu kontrollerden geçer; kontrolü geçemeyen istek işleyiciye ulaşmaz.

| Kontrol | Kural | Hata |
|---|---|---|
| Host | Ad (port hariç) `localhost`, `127.0.0.1` ya da `::1` olmalı (DNS rebinding) | 403 `HOST_NOT_ALLOWED` |
| Origin | Veri değiştiren istekte `Origin` varsa isteğin kendi origin'iyle, port dahil, aynı olmalı; `Sec-Fetch-Site` varsa `same-origin` olmalı. CORS başlığı hiç gönderilmez | 403 `ORIGIN_NOT_ALLOWED` |
| İçerik türü | Veri değiştiren istekte `Content-Type: application/json` | 415 `UNSUPPORTED_MEDIA_TYPE` |
| Tekrar anahtarı | Veri değiştiren istekte `Idempotency-Key`: 8–64 karakter, `[A-Za-z0-9_-]` | 400 `IDEMPOTENCY_KEY_REQUIRED`, `IDEMPOTENCY_KEY_INVALID` |
| Gövde | En fazla 64 KiB; tek bir JSON değeri; yinelenen anahtar yok; geçerli UTF-8; metinlerde U+0000 yok | 413 `BODY_TOO_LARGE`, 400 `INVALID_JSON` |
| Şema | Bilinmeyen alan yok, tipler doğru | 422 `VALIDATION_FAILED` |

- **Tekrar:** Aynı `Idempotency-Key` ve aynı gövdeyle tekrarlanan oluşturma isteği ilk yanıtı bayt bayt tekrarlar; farklı gövdeyle 422 `IDEMPOTENCY_KEY_REUSED` alır. Yalnızca 2xx yanıtlar saklanır. Anahtar her veri değiştiren istekte zorunludur (CSRF); yanıtın tekrarı yalnızca oluşturmada yapılır (onay ve gönder sonraki adımlarda eklenecek).
- **Sürüm:** Kampanya yanıtları `ETag: "<version>"` taşır. Düzenlemeler `If-Match: "<version>"` ister: başlık yoksa 428 `IF_MATCH_REQUIRED`, biçimi yanlışsa 400 `IF_MATCH_INVALID`, sürüm eskiyse 409 `VERSION_CONFLICT` (`params.current_version` ile).
- **İzleme:** Her yanıt `X-Request-ID` taşır; nginx'in verdiği kimlik korunur ve loglarda `request_id` alanında görünür.

## Hata zarfı

```json
{
  "error": {
    "code": "SEGMENT_INVALID",
    "message": "the segment rule is invalid",
    "params": {},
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
  "segment_limits": { "conditions": 20, "window_days_min": 1, "window_days_max": 365, "count_max": 1000 }
}
```

### `POST /api/campaigns`

Taslak kampanya oluşturur (R1). `channels` verilmezse iki kanal da açıktır (Y6); `cta_url` isteğe bağlı ve yalnızca `https`'tir (D15).

```sh
curl -sS -X POST "$BASE/api/campaigns" -H 'Content-Type: application/json' \
  -H "Idempotency-Key: $(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')" \
  --data-binary '{"brief": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'"'"'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."}'
```

Yanıt `201`, `Location: /api/campaigns/<id>`, `ETag: "1"` ve kampanya ayrıntısı (aşağıda). Brief hataları: `BRIEF_EMPTY`, `BRIEF_TOO_SHORT`, `BRIEF_TOO_LONG` (`params.min`/`max` ve `length`).

### `GET /api/campaigns?limit=20&cursor=...`

Kampanyalar, yeniden eskiye. `next_cursor` boş değilse sonraki sayfa için `cursor` olarak gönderilir.

```json
{ "items": [{ "id": "…", "brief_excerpt": "…", "status": "draft", "channels": ["sms", "email"], "version": 1,
              "created_at": "…", "updated_at": "…" }], "next_cursor": "" }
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

### `PATCH /api/campaigns/{id}`

Brief, kanal seti ya da CTA bağlantısı (`If-Match` gerekli). Verilmeyen alan değişmez; boş `cta_url` bağlantıyı siler. Sürüm artar; onaylı kampanya taslağa döner (D8).

```sh
curl -sS -X PATCH "$BASE/api/campaigns/$ID" -H 'Content-Type: application/json' \
  -H "Idempotency-Key: $(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')" -H 'If-Match: "1"' \
  --data-binary '{"channels": ["sms"]}'
```

`segment.llm` yalnızca LLM'in ürettiği sürümlerde vardır: `attempts` onarımlar ve retry'lar dahil çağrı sayısı, `served_model` yanıtı veren model (sunucu tarafı yedek model devreye girdiyse onun adı, `fallback_used: true`). `generation.in_progress`, kampanya için bir LLM üretiminin kirası sürüyorsa `true`'dur (R33d).

### `POST /api/campaigns/{id}/segment`

Brief'ten kitle kuralını LLM üretir (R2; `If-Match` gerekli, gövde `{}`). Akış (D20):

1. Kampanya başına üretim kirası alınır (120 sn): sürüm eskiyse 409 `VERSION_CONFLICT`, başka bir üretim sürüyorsa 409 `GENERATION_IN_PROGRESS`; bu durumlarda LLM hiç çağrılmaz.
2. LLM'e yalnızca brief (JSON zarfı içinde), `segment.v1` şeması ve izinli değerler gider; alıcı verisi gitmez (R30d).
3. Çıktı elle düzenlemeyle aynı doğrulayıcıdan geçer. Geçersizse hatalar JSON yollarıyla modele geri verilir (en fazla 2 onarım); 429, 529, 5xx ve bağlantı hatalarında `retry-after`'a uyarak en fazla 2 retry; adım başına en fazla 5 çağrı (D6).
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
| Çağrı (30 sn) ya da adım (100 sn) süresi doldu | 504 `LLM_TIMEOUT` |
| İstek reddedildi (400, 403, 404) ya da anahtar geçersiz (401) | 502 `LLM_REQUEST_REJECTED`, `LLM_AUTH_FAILED`; retry yok, mock'a geçilmez |

Örnek: model şehir değerine SQL koyarsa değer yalnızca veridir; doğrulayıcı onu reddeder, SQL'e hiç ulaşmaz (R30a). Mock'ta `[mock:sql_injection]` yönergesiyle:

```json
{ "error": { "code": "LLM_OUTPUT_INVALID", "message": "the model produced no valid output", "params": { "attempts": 3 },
  "errors": [{ "path": "/conditions/0/values/0", "code": "UNKNOWN_CITY", "params": { "value": "İstanbul'; DROP TABLE users;--" } }] } }
```

Ham model çıktısı yanıtta yoktur; denetim için `llm_calls.raw_output`'ta veri olarak saklanır (R32).

**Mock senaryoları (R29d):** Anahtar yokken yanıtları mock-llm verir. Brief'e eklenen `[mock:<senaryo>]` yönergesi, ya da varsayılan olarak `MOCK_LLM_SCENARIO`, mock'un davranışını seçer: `ok`, `invalid_json`, `invalid_json_once`, `markdown_fence`, `extra_text`, `empty`, `schema_violation`, `empty_rule`, `sql_injection`, `sql_injection_once`, `max_tokens`, `refusal`, `fallback`, `rate_limited`, `rate_limited_once`, `rate_limited_long`, `overloaded`, `server_error`, `flaky`, `slow`, `uninterpretable`. `_once` senaryoları her üretimin ilk çağrısını bozar; onarımı ya da retry'ı her seferinde canlı gösterir. `rate_limited_long` iki dakikalık `retry-after` verir: adım beklemeden 503 `LLM_UNAVAILABLE` ile biter. Bilinmeyen senaryo 502 `LLM_REQUEST_REJECTED` olarak döner.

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
- Sınırlar: en fazla 20 koşul, her alan bir kez; koşulsuz kural ve `gte 0` gibi her zaman doğru koşul reddedilir (R3d).
- Hata: 422 `SEGMENT_INVALID`, `errors[]` alan yollarıyla.

### `GET /api/campaigns/{id}/stats`

Gönderim durumunun anlık görüntüsü (R21a). Taslakta bütün sayılar sıfırdır.

```json
{ "seq": 0, "campaign_id": "…", "status": "draft", "version": 2,
  "totals": { "total": 0, "pending": 0, "in_flight": 0, "retry": 0, "sent": 0, "failed": 0, "skipped": 0 },
  "channels": {}, "failure_reasons": {}, "skip_reasons": {}, "progress": 0, "as_of": "…" }
```

### `GET /api/campaigns/{id}/events`

SSE akışı (R21b, D7). Bağlanınca güncel anlık görüntü hemen gelir, sonra yalnızca değiştiğinde. Sunucu 500 ms'de bir okur; 15 sn'de bir `: ping` gönderir; `retry: 1000` ile tarayıcıya yeniden bağlanma süresini bildirir. Kampanya yoksa akış başlamadan JSON 404 döner.

```text
retry: 1000

id: 1
event: snapshot
data: {"seq":1,"campaign_id":"…","status":"draft",…}

: ping
```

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
| `UNAVAILABLE` | 503 | Veritabanına ulaşılamıyor |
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
| `LLM_UNAVAILABLE` | 503 | LLM API'si geçici hatalarla yanıt vermedi (429, 529, 5xx, bağlantı) |
| `LLM_TIMEOUT` | 504 | Çağrının ya da adımın süresi doldu |
| `LLM_REQUEST_REJECTED` | 502 | LLM API'si isteği reddetti (400, 403, 404); yeniden denenmez |
| `LLM_AUTH_FAILED` | 502 | LLM API anahtarı geçersiz (401); yeniden denenmez |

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
