// Turkish texts of the API's machine codes (Y24). Every code the backend can
// return has an entry; TestErrorCodesDocumented checks this file against the
// Go registry (backend/internal/apperr) and docs/api.md.

export const errorMessages: Record<string, string> = {
  HOST_NOT_ALLOWED: 'Bu adresten erişime izin verilmiyor.',
  ORIGIN_NOT_ALLOWED: 'İstek başka bir siteden geldiği için reddedildi.',
  UNSUPPORTED_MEDIA_TYPE: 'İstek biçimi desteklenmiyor.',
  IDEMPOTENCY_KEY_REQUIRED: 'İsteğin tekrar anahtarı eksik.',
  IDEMPOTENCY_KEY_INVALID: 'İsteğin tekrar anahtarı geçersiz.',
  IDEMPOTENCY_KEY_REUSED: 'Bu istek daha önce farklı bir içerikle gönderilmiş.',
  INVALID_JSON: 'İstek okunamadı.',
  BODY_TOO_LARGE: 'Gönderilen veri çok büyük.',
  IF_MATCH_REQUIRED: 'Kampanyanın sürümü eksik. Sayfayı yenileyin.',
  IF_MATCH_INVALID: 'Kampanyanın sürümü okunamadı. Sayfayı yenileyin.',
  VALIDATION_FAILED: 'Girilen bilgiler geçersiz.',
  NOT_FOUND: 'Aranan kayıt bulunamadı.',
  METHOD_NOT_ALLOWED: 'Bu işlem desteklenmiyor.',
  INTERNAL: 'Beklenmeyen bir hata oluştu. Lütfen tekrar deneyin.',
  UNAVAILABLE: 'Sunucu şu an yanıt veremiyor. Biraz sonra tekrar deneyin.',
  NETWORK: 'Sunucuya ulaşılamadı. Bağlantınızı kontrol edip tekrar deneyin.',
  BRIEF_EMPTY: 'Brief boş olamaz.',
  BRIEF_TOO_SHORT: 'Brief en az {min} karakter olmalı; şu an {length} karakter.',
  BRIEF_TOO_LONG: 'Brief en fazla {max} karakter olabilir; şu an {length} karakter.',
  CHANNELS_INVALID: 'En az bir kanal seçin.',
  CTA_URL_INVALID: 'Bağlantı https:// ile başlayan geçerli bir adres olmalı.',
  SEGMENT_INVALID: 'Kitle kuralı geçersiz.',
  VERSION_CONFLICT: 'Kampanya siz bakarken değişti. Güncel hâlini yükleyip tekrar deneyin.',
  INVALID_TRANSITION: 'Kampanya bu durumdayken bu işlem yapılamaz.',
  SEGMENT_UNINTERPRETABLE: 'Brief bir kitle kuralına çevrilemedi. Brief metnini düzenleyip tekrar deneyin.',
  GENERATION_IN_PROGRESS: 'Bu kampanya için bir üretim zaten sürüyor. Bitince tekrar deneyin.',
  LLM_OUTPUT_INVALID: 'Model geçerli bir sonuç üretemedi ({attempts} deneme).',
  LLM_REFUSED: 'Model bu isteği yanıtlamadı. Brief metnini değiştirip tekrar deneyin.',
  LLM_UNAVAILABLE: 'Dil modeli şu an yanıt vermiyor. Biraz sonra tekrar deneyin.',
  LLM_TIMEOUT: 'Dil modeli zamanında yanıt vermedi. Tekrar deneyin.',
  LLM_REQUEST_REJECTED: 'Dil modeli isteği kabul etmedi. Sorun sürerse yöneticinize bildirin.',
  LLM_AUTH_FAILED: 'Dil modeli hesabına erişilemedi. Yöneticinize bildirin.',
  RATE_LIMITED: 'Kısa sürede çok fazla üretim başlatıldı. {retry_after} sn sonra tekrar deneyin.',
  CONTENT_INVALID: 'İçerik geçersiz.',
  SEGMENT_REQUIRED: 'İçerik üretmek için önce kitleyi çıkarın.',
  CONTENT_REQUIRED: 'Önce içeriği üretin ya da kendiniz yazın.',
  CONTENT_SETS_INCOMPLETE: 'İngilizce metin eksik: içeriği yeniden üretin ya da İngilizce sekmesini doldurun.',
  AUDIENCE_EMPTY: 'Ulaşılabilecek kimse yok: kitlede izni ve geçerli adresi olan kişi kalmadı.',
  CAMPAIGN_SCHEDULED: 'Kampanya planlanmış; değiştirmek için önce planı iptal edin.',
  SEND_AT_IN_PAST: 'Geçmiş bir an seçilemez; en az {min_seconds} sn sonrasını seçin.',
  SEND_AT_TOO_FAR: 'En fazla {max_days} gün sonrası planlanabilir.',
  WARNINGS_NOT_ACCEPTED: 'Onaylamadan önce bütün uyarıları tek tek kabul edin.',
  APPROVAL_NOTE_REQUIRED: 'Uyarıları kabul ederken kısa bir gerekçe yazın.',
}

// Field-level codes (error.errors[].code).
export const fieldMessages: Record<string, string> = {
  TOO_LARGE: 'Değer çok büyük.',
  INVALID_UTF8: 'Metin geçersiz karakterler içeriyor.',
  INVALID_JSON: 'Veri okunamadı.',
  DUPLICATE_KEY: 'Aynı alan iki kez gönderilmiş.',
  TOO_DEEP: 'Veri çok iç içe.',
  MISSING_FIELD: 'Zorunlu bir alan eksik.',
  UNKNOWN_FIELD: 'Tanınmayan bir alan var.',
  WRONG_TYPE: 'Değerin türü yanlış.',
  NOT_ALLOWED: 'Bu değere izin verilmiyor.',
  OUT_OF_RANGE: 'Değer izin verilen aralığın dışında.',
  NO_MATCHING_SHAPE: 'Koşul tanınan bir biçimde değil.',
  SCHEMA_VIOLATION: 'Veri beklenen biçimde değil.',
  SEGMENT_EMPTY: 'Kural en az bir koşul içermeli; koşulsuz kural herkese gider.',
  DUPLICATE_CONDITION: 'Aynı alan için birden fazla koşul var.',
  CONDITION_ALWAYS_TRUE: 'Bu koşul herkes için doğru; kitleyi daraltmıyor.',
  CONDITIONS_NOT_ALLOWED: 'Yorumlanamayan bir kuralda koşul olamaz.',
  REASON_MISSING: 'Kısa bir açıklama gerekli.',
  UNKNOWN_CITY: '"{value}" listede bir şehir değil.',
  OUTPUT_TRUNCATED: 'Modelin yanıtı uzunluk sınırında kesildi.',
  NUL_CHARACTER: 'Metin izin verilmeyen bir denetim karakteri içeriyor.',
  SMS_EMPTY: 'SMS metni boş olamaz. Yalnızca soyadından oluşan bir metin de boş sayılır: soyadı olmayan alıcıya boş gider.',
  SMS_TOO_LONG: 'SMS en kötü durumda {length} karakter; sınır {limit}.',
  SUBJECT_EMPTY: 'E-posta konusu boş olamaz. Yalnızca soyadından oluşan bir konu da boş sayılır: soyadı olmayan alıcıya boş gider.',
  SUBJECT_TOO_LONG: 'Konu en kötü durumda {length} karakter; sınır {limit}.',
  BODY_EMPTY: 'E-posta gövdesi boş olamaz. Yalnızca soyadından oluşan bir gövde de boş sayılır: soyadı olmayan alıcıya boş gider.',
  BODY_TOO_LONG: 'Gövde en kötü durumda {length} karakter; sınır {limit}.',
  UNKNOWN_VARIABLE: '"{name}" tanınmayan bir değişken. Kullanılabilenler: first_name, last_name, city.',
  BROKEN_VARIABLE: 'Değişken yazımı bozuk; çift süslü parantezle yazılmalı.',
}

function fill(template: string, params: Record<string, unknown> = {}): string {
  return template.replace(/\{(\w+)\}/g, (_, name: string) => (name in params ? String(params[name]) : `{${name}}`))
}

// RATE_LIMITED without a usable wait says "biraz sonra" instead of showing
// an unfilled placeholder (R36g; the API always sends one, this is the
// fallback).
const rateLimitedNoWait = 'Kısa sürede çok fazla üretim başlatıldı. Biraz sonra tekrar deneyin.'

export function errorMessage(code: string, params?: Record<string, unknown>): string {
  if (code === 'RATE_LIMITED' && !(Number(params?.retry_after) > 0)) return rateLimitedNoWait
  return fill(errorMessages[code] ?? errorMessages.INTERNAL ?? '', params)
}

export function fieldMessage(code: string, params?: Record<string, unknown>): string {
  return fill(fieldMessages[code] ?? fieldMessages.SCHEMA_VIOLATION ?? '', params)
}

const setNames: Record<string, string> = { en: 'İngilizce', tr_b: 'Türkçe B', en_b: 'İngilizce B' }

/** A field error with its text set named (D30): "/en/email_body" is the
 * English set's body. */
export function fieldMessageAt(path: string | undefined, code: string, params?: Record<string, unknown>): string {
  const set = /^\/(en|tr_b|en_b)\//.exec(path ?? '')?.[1]
  const msg = fieldMessage(code, params)
  return set ? `${setNames[set]}: ${msg}` : msg
}
