// Turkish labels. The rule text is built from the validated rule and these
// labels, never from LLM free text (R5a).
import type { CampaignStatus, ChannelName, City, Condition, Rule, Warning } from '../api/types'

export const statusLabels: Record<CampaignStatus, string> = {
  draft: 'Taslak',
  approved: 'Onaylandı',
  sending: 'Gönderiliyor',
  completed: 'Tamamlandı',
  completed_with_failures: 'Hatalarla tamamlandı',
}

export const channelLabels: Record<string, string> = { sms: 'SMS', email: 'E-posta' }

export const providerLabels: Record<string, string> = { mock: 'Mock LLM', claude: 'Claude' }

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
