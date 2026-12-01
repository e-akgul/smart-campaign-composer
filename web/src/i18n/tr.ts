// Turkish labels. The rule text is built from the validated rule and these
// labels, never from LLM free text (R5a).
import type { CampaignStatus, ChannelName, City, Condition, Rule, Warning } from '../api/types'

export const statusLabels: Record<CampaignStatus, string> = {
  draft: 'Taslak',
  approved: 'Onaylandı',
  scheduled: 'Planlandı',
  sending: 'Gönderiliyor',
  completed: 'Tamamlandı',
  completed_with_failures: 'Hatalarla tamamlandı',
}

// Times of a scheduled send are shown in Istanbul time whatever the
// browser's zone (D28): "2 Aralık 2026 14:00".
const istanbulDate = new Intl.DateTimeFormat('tr-TR', { timeZone: 'Europe/Istanbul', day: 'numeric', month: 'long', year: 'numeric' })
const istanbulClock = new Intl.DateTimeFormat('tr-TR', { timeZone: 'Europe/Istanbul', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' })

/** A moment as Istanbul date and time: "2 Aralık 2026 14:00". */
export function istanbulTime(iso: string): string {
  const d = new Date(iso)
  return `${istanbulDate.format(d)} ${istanbulClock.format(d)}`
}

/** Only the Istanbul clock time: "14:00". */
export function istanbulClockTime(iso: string): string {
  return istanbulClock.format(new Date(iso))
}

/** A moment for lists: "Bugün 14:00", "Dün 14:00", "Yarın 09:30" or the
 * full Istanbul date and time; days are Istanbul days. */
export function istanbulShortTime(iso: string, now: Date = new Date()): string {
  const day = (d: Date) => istanbulInputValue(d).slice(0, 10)
  const d = new Date(iso)
  const shift = (n: number) => day(new Date(now.getTime() + n * 86_400_000))
  const clock = istanbulClock.format(d)
  if (day(d) === day(now)) return `Bugün ${clock}`
  if (day(d) === shift(-1)) return `Dün ${clock}`
  if (day(d) === shift(1)) return `Yarın ${clock}`
  return istanbulTime(iso)
}

/** The value of a datetime-local input for a moment, in Istanbul time. */
export function istanbulInputValue(d: Date): string {
  const parts = Object.fromEntries(
    new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Istanbul', year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' })
      .formatToParts(d)
      .map((p) => [p.type, p.value]),
  )
  return `${parts.year}-${parts.month}-${parts.day}T${parts.hour}:${parts.minute}`
}

/** A datetime-local value read as Istanbul time (UTC+3, no daylight saving
 * since 2016), as RFC 3339 with its offset. */
export function fromIstanbulInput(value: string): string {
  return `${value}:00+03:00`
}

export const scheduleFailureText: Record<string, string> = {
  audience_empty: 'Planlanan gönderim başlamadı: o anda ulaşılabilecek kimse kalmamıştı. Kampanya yeniden onaylı; kitleyi kontrol edip yeniden planlayabilir ya da gönderebilirsiniz.',
}

export const channelLabels: Record<string, string> = { sms: 'SMS', email: 'E-posta' }

/** Why a message failed (D12, R20e). */
export const failureLabels: Record<string, string> = {
  rejected: 'Sağlayıcı reddetti',
  exhausted: 'Denemeler tükendi',
  outcome_unknown: 'Belirsiz: sağlayıcıdan sonuç alınamadı',
  render_limit: 'Kişiselleştirmeyle karakter sınırı aşıldı',
  payload_mismatch: 'İçerik uyuşmazlığı (sistem hatası)',
}

// The model in use, for the person: the mock is named for what it is to
// them, a stand-in that is not Claude (R28g).
export const providerLabels: Record<string, string> = { mock: 'Deneme modeli', claude: 'Claude' }
export const providerHints: Record<string, string> = {
  mock: 'Metinleri gerçek Claude değil, deneme için sahte bir model üretiyor.',
  claude: 'Metinleri Claude üretiyor.',
}

export const languageLabels: Record<string, string> = { tr: 'Türkçe', en: 'İngilizce' }

export const excludedLabels: Record<string, string> = {
  no_consent: 'İzin yok',
  invalid_contact: 'İletişim bilgisi geçersiz',
  duplicate_address: 'Aynı adres başka bir kişide',
}

const countLabels: Record<string, string> = {
  cart_add_count: 'sepete ekleme',
  purchase_count: 'satın alma',
}

function countText(op: string, value: number): string {
  if ((op === 'eq' || op === 'lte') && value === 0) return 'yok'
  if (op === 'gte') return `en az ${value}`
  if (op === 'lte') return `en fazla ${value}`
  return `tam ${value}`
}

/** One Turkish line for a validated condition. */
export function conditionText(c: Condition, cities: City[]): string {
  if (c.field === 'city') {
    const names = (c.values ?? []).map((code) => cities.find((x) => x.code === code)?.display ?? code)
    return c.op === 'not_in' ? `Şehir: ${names.join(', ')} dışında` : `Şehir: ${names.join(', ')}`
  }
  if (c.field === 'language') {
    return `Dil: ${(c.values ?? []).map((v) => languageLabels[v] ?? v).join(', ')}`
  }
  const label = countLabels[c.field] ?? c.field
  return `Son ${c.window_days ?? 0} günde ${label}: ${countText(c.op, c.value ?? 0)}`
}

/** Turkish text of an audience warning (R2c, R3e). */
export function warningText(w: Warning): string {
  const p = w.params ?? {}
  if (w.code === 'UNMAPPED_CRITERIA') {
    const items = Array.isArray(p.items) ? (p.items as unknown[]).map(String) : []
    return `Brief'teki şu ölçütler kurala çevrilemedi; kitle bunlar olmadan hesaplandı: ${items.join(', ')}`
  }
  if (w.code === 'BROAD_AUDIENCE') {
    return `Kural çok geniş: ${String(p.matched)} / ${String(p.total)} kişi eşleşiyor.`
  }
  return w.code
}

/** The channels a brief's hint asks for, or null when it names none. */
export function hintChannels(hint: Rule['channel_hint']): ChannelName[] | null {
  if (hint === 'sms') return ['sms']
  if (hint === 'email') return ['email']
  if (hint === 'both') return ['sms', 'email']
  return null
}

export const fieldLabels: Record<string, string> = { sms_text: 'SMS', email_subject: 'Konu', email_body: 'Gövde' }

/** Text sets by key (D30): the tab names. */
export const setLabels: Record<string, string> = { tr: 'Türkçe', en: 'İngilizce', tr_b: 'Türkçe B', en_b: 'İngilizce B' }

/** The sets a campaign writes, in tab order (content.SetKeys). */
export function setKeys(languages: string[] | undefined, ab = false): string[] {
  const langs = languages ?? ['tr']
  return ['tr', 'tr_b', 'en', 'en_b'].filter((k) => {
    const lang = k.replace(/_b$/, '')
    return (lang === 'tr' || langs.includes(lang)) && (ab || !k.endsWith('_b'))
  })
}

/** A set's name among the sets shown: with an A/B test the first set of a
 * language is "A". */
export function setLabel(k: string, keys: string[]): string {
  if (!k.endsWith('_b') && keys.includes(`${k}_b`)) return `${setLabels[k] ?? k} A`
  return setLabels[k] ?? k
}

// "en/sms_text" names the English set's SMS; a Turkish field has no prefix.
function whereOf(p: Record<string, unknown>): string {
  const raw = String(p.field ?? p.channel ?? '')
  const [set, name] = raw.includes('/') ? raw.split('/') : ['', raw]
  const label = fieldLabels[name ?? ''] ?? channelLabels[name ?? ''] ?? ''
  return set ? `${setLabels[set] ?? set} ${label}` : label
}

/** Turkish text of a content warning (R12, R9e); values stay as written. */
export function contentWarningText(w: Warning): string {
  const p = w.params ?? {}
  const where = whereOf(p)
  const value = String(p.value ?? '')
  switch (w.code) {
    case 'PERCENT_NOT_IN_BRIEF':
      return `${where}: brief'te olmayan bir oran var: ${value}`
    case 'AMOUNT_NOT_IN_BRIEF':
      return `${where}: brief'te olmayan bir tutar var: ${value}`
    case 'URL_NOT_IN_BRIEF':
      return `${where}: brief'te olmayan bir bağlantı var: ${value}`
    case 'COUPON_NOT_IN_BRIEF':
      return `${where}: brief'te olmayan bir kupon kodu var: ${value}`
    case 'DATE_NOT_IN_BRIEF':
      return `${where}: brief'te olmayan bir tarih var: ${value}`
    case 'DEADLINE_NOT_IN_BRIEF':
      return `${where}: brief'te olmayan bir son gün ifadesi var: ${value}`
    case 'OFFER_MISSING':
      return `${where}: brief'teki teklif (${value}) bu kanalın metninde yok`
    case 'UNSUBSCRIBE_TEXT':
      return `${where}: abonelikten çıkma satırını sistem ekler; metindeki ifade: ${value}`
  }
  return w.code
}

/** Why a streamed draft the person saw was thrown away (R7c), by the
 * attempt's outcome: a stream that broke off or ran out of time was cut,
 * not invalid. */
export function discardText(n: number, reason: string): string {
  if (reason === 'retryable_error' || reason === 'timeout') return `${n}. taslak yarıda kesildi ve atıldı; model yeniden yazıyor.`
  return `${n}. taslak geçersizdi ve atıldı; model yeniden yazıyor.`
}

// The AI log of a campaign (R32d).
export const llmStepLabels: Record<string, string> = { segment: 'Kitle', content: 'İçerik' }
export const llmKindLabels: Record<string, string> = { initial: 'ilk deneme', retry: 'tekrar', repair: 'onarım' }
export const llmOutcomeLabels: Record<string, string> = {
  valid: 'Geçerli',
  invalid: 'Geçersiz: doğrulamadan geçmedi',
  uninterpretable: 'Yorumlanamadı',
  refusal: 'Model reddetti',
  max_tokens: 'Yarım kaldı (uzunluk sınırı)',
  retryable_error: 'Geçici hata',
  timeout: 'Zaman aşımı',
  rejected: 'İstek reddedildi',
  canceled: 'İptal edildi',
}
