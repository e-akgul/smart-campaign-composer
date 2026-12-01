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

- **Tekrar:** Aynı `Idempotency-Key` ve aynı gövdeyle tekrarlanan oluşturma, onay, gönder, planlama (`POST /schedule`) ya da plan iptali (`DELETE /schedule`) isteği ilk yanıtı bayt bayt tekrarlar ve ikinci bir etki yaratmaz; farklı gövdeyle 422 `IDEMPOTENCY_KEY_REUSED` alır. Onay, gönder ve planlamada karşılaştırma `If-Match`'i de kapsar: aynı anahtar başka bir sürümle 422 alır. Anahtarın kapsamı uçtur; onay, gönder ve planlamada kampanya da kapsama girer. Yalnızca 2xx yanıtlar saklanır (24 saat). Tekrar edilen yanıt `Idempotent-Replayed: true` başlığını taşır: gövde ilk yanıtındır ve kampanyanın o arada değişmiş hâlinden eski olabilir; arayüz bu başlıkta kampanyayı yeniden okur (D31). Anahtar her veri değiştiren istekte zorunludur (CSRF); diğer isteklerde yanıt tekrarlanmaz.
- **Sürüm:** Kampanya yanıtları `ETag: "<version>"` taşır. Düzenlemeler `If-Match: "<version>"` ister: başlık yoksa 428 `IF_MATCH_REQUIRED`, biçimi yanlışsa 400 `IF_MATCH_INVALID`, sürüm eskiyse 409 `VERSION_CONFLICT` (`params.current_version` ile).
- **Başlıklar:** JSON yanıtları `X-Content-Type-Options: nosniff` taşır.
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

Kampanyalar, yeniden eskiye. `limit` 1–100'dür, varsayılan 20; aralık dışı ya da sayı olmayan değer 20 sayılır. `next_cursor` boş değilse sonraki sayfa için `cursor` olarak gönderilir; çözülemeyen `cursor` 422 `VALIDATION_FAILED` döner. `status` isteğe bağlıdır ve durum listesinden biridir (`draft`, `approved`, `scheduled`, `sending`, `completed`, `completed_with_failures`); verilirse her sayfa yalnızca o durumdaki kampanyaları taşır, imleç de aynı süzgeçle kullanılır. Listede olmayan bir değer 422 `VALIDATION_FAILED` (`/status`) döner (D29).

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
  "schedule": null, "content_languages": ["tr"], "ab_test": false,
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
  },
  "content": null,
  "content_env": { "…": "…" },
  "readiness": { "ready": false, "blockers": [{ "code": "CONTENT_REQUIRED" }], "warnings": [] },
  "approval": null
}
```

- `content_languages`: kampanyanın yazıldığı diller (`["tr"]` ya da `["tr", "en"]`; D30).
- `ab_test`: her dilde ikinci bir metin seti istenip istenmediği (R53).
- `schedule`: planlanmış gönderimin planı; hiç planlanmadıysa ya da iptal edildiyse `null` (D28).
- `content`, `content_env`, `readiness` ve `approval` yoksa `null` döner; ayrıntıları aşağıda.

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
- **Akış başlayınca** yanıt `200`, `Content-Type: text/event-stream`, `Cache-Control: no-cache`, `X-Accel-Buffering: no`. Olaylar:

| Olay | Veri | Anlamı |
|---|---|---|
| `started` | `{campaign_id}` | Kira alındı; hemen gelir |
| `attempt` | `{n, kind, wait_ms}` | `n`. çağrı başlıyor (`initial`, `retry`, `repair`); `n > 1` önceki taslağın atıldığını söyler |
| `field_delta` | `{n, field, text}` | `field` (`sms_text`, `email_subject`, `email_body`) alanına eklenen metin; `tr` dışındaki her setin alanları setin adıyla öneklidir (`en__…`, `tr_b__…`, `en_b__…`; örneğin `en__sms_text`, D30); `n`'i eski olan parça yok sayılır |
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

`variants` (D30) `tr` dışındaki setlerdir. Kabul edilen anahtarlar `content_languages` ve `ab_test`'e göre belirlenir: `en`, `tr_b`, `en_b`; kampanyanın kullanmadığı set 422 `VALIDATION_FAILED` (`/variants/<set>`). Her set kendi dilinin geri dönüş metinleriyle ölçülür; hata yolu seti adlandırır (`/en/email_body`). Kampanya ayrıntısında `content.variants` ve set başına `content.variant_lengths`, `content_env.variables_by_language` ise her dilin geri dönüş metinleri döner. İngilizce açık ama İngilizce set yoksa onay engeli 409 `CONTENT_SETS_INCOMPLETE` (`params.missing`). İngilizce setin uyarı kimlikleri setin adını taşır (`PERCENT_NOT_IN_BRIEF:en/sms_text:…`, alan `en/sms_text`); tarih ve son gün kontrolleri yalnızca Türkçe metinde çalışır.

### `GET /api/campaigns/{id}/preview?user_id=`

Gidecek metin (R10f). `worst_case` kitledeki en uzun değerlerle render edilmiş hâldir; `recipients` seçilebilecek ilk 20 alıcıdır (yalnızca ad ve soyad, adres yok); `user_id` verilirse `recipient` o kişiye gidecek metindir; `variant` alıcının aldığı settir: `tr`, `en`, `tr_b` ya da `en_b` (dili İngilizce olan alıcıya, set varsa `en`: İngilizce geri dönüş metinleri ve sistem satırlarıyla; A/B testinde kişinin kolu). `worst_cases`, kullanılan `tr` dışındaki her setin en kötü durumudur (`en`, `tr_b`, `en_b`). SMS altbilgiyle, e-posta gövdesi kampanya bağlantısı ve abonelikten çıkma satırıyla birlikte gösterilir; `body_length` bu iki sistem satırını saymaz (R9e). Render tek geçişlidir; boş ya da süslü parantez içeren değer değişkenin geri dönüş metnini alır, böylece bir değer yanındaki parantezle de `{{` oluşturamaz (R10c, d, g). İçerik yoksa 409 `CONTENT_REQUIRED`, kitle yoksa 409 `SEGMENT_REQUIRED`; `user_id` pozitif tam sayı değilse 422 `VALIDATION_FAILED`; alıcı kitlede değilse 404.

```json
{ "worst_case": { "variant": "tr", "sms": "Ayşe Gülşen Şükriye Çağla Öykü Işıl Ecem, sepetindeki ürünler…", "sms_length": 119,
                  "email_subject": "…", "email_body": "…\n\nBu e-postaları almak istemiyorsanız aboneliğinizden çıkabilirsiniz: http://127.0.0.1:8088/abonelik-iptal/…",
                  "subject_length": 67, "body_length": 214 },
  "recipient": { "user_id": 1, "variant": "tr", "sms": "Selin, sepetindeki ürünler…", "…": "…" },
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
- Engeller: 409 `GENERATION_IN_PROGRESS`, `SEGMENT_REQUIRED`, `CONTENT_REQUIRED`, `CONTENT_SETS_INCOMPLETE`, `AUDIENCE_EMPTY`, `CAMPAIGN_SCHEDULED`; 422 `CONTENT_INVALID` (alan hatalarıyla). Taslak olmayan kampanya 409 `INVALID_TRANSITION`, eski sürüm 409 `VERSION_CONFLICT`.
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

SSE akışı (R21b, D7; `Cache-Control: no-cache`, `X-Accel-Buffering: no`). Bağlanınca güncel anlık görüntü hemen gelir, sonra yalnızca değiştiğinde; olay gövdesi `/stats` ile aynıdır. Sunucu 500 ms'de bir okur; 15 sn'de bir `: ping` gönderir; `retry: 1000` ile tarayıcıya yeniden bağlanma süresini bildirir. Kampanya yoksa akış başlamadan JSON 404 döner.

```text
retry: 1000

id: 1
event: snapshot
data: {"seq":1,"campaign_id":"…","status":"draft",…}

: ping
```

## Sağlık uçları (iç ağ)

`GET /healthz` ve `GET /readyz` api'nin kendi uçlarıdır; nginx bunları yönlendirmez (web'in `/healthz`'i nginx'in kendisidir). Compose healthcheck'leri kullanır.

- `/healthz` süreç ayaktaysa `200`: `{"status":"ok","service":"api"}`.
- `/readyz` veritabanını dener: `{"status":"ok","service":"api","checks":{"database":"ok"}}`; başarısızsa `503`, `"status":"unavailable"` ve `"database":"fail"`. Hatanın ayrıntısı yalnızca logda.
- worker ve mock-provider aynı uçları aynı biçimde sunar (`service` kendi adıdır). mock-llm'de iki uç da yalnızca süreci yoklar.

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
