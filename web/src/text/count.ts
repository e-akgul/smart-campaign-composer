// Text rules shared with the backend (internal/textx, Y4, R8b): length is the
// number of Unicode code points of the NFC form. String.length counts UTF-16
// units ("🌸".length is 2) and must not be used for limits. Both sides are
// tested against src/shared/text-vectors.json.

// White space as Go's unicode.IsSpace defines it (backend textx.TrimSpace):
// String.prototype.trim also strips U+FEFF and keeps U+0085, so a brief near
// a limit could get different verdicts on the two sides.
const space = '[\\t\\n\\v\\f\\r \\u0085\\u00a0\\u1680\\u2000-\\u200a\\u2028\\u2029\\u202f\\u205f\\u3000]'
const edges = new RegExp(`^${space}+|${space}+$`, 'g')

/** s without leading and trailing white space, as the backend trims it. */
export function trimSpace(s: string): string {
  return s.replace(edges, '')
}

/** Number of code points after NFC normalization. */
export function countRunes(s: string): number {
  return [...s.normalize('NFC')].length
}

/** Whether s has at most `limit` code points after NFC. */
export function fits(s: string, limit: number): boolean {
  return countRunes(s) <= limit
}

/** NFC form of s cut to at most `max` code points, never splitting one. */
export function truncate(s: string, max: number): string {
  if (max <= 0) return ''
  return [...s.normalize('NFC')].slice(0, max).join('')
}

export type SMSEncoding = 'gsm7' | 'ucs2'

export interface SMSInfo {
  encoding: SMSEncoding
  /** GSM-7 septets (extension characters count twice) or UTF-16 units. */
  units: number
  parts: number
}

const gsm7Basic = new Set(
  '@£$¥èéùìòÇ\nØø\rÅåΔ_ΦΓΛΩΠΨΣΘΞÆæßÉ !"#¤%&\'()*+,-./0123456789:;<=>?' +
    '¡ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÑÜ§¿abcdefghijklmnopqrstuvwxyzäöñüà',
)
const gsm7Extension = new Set('\f^{}\\[~]|€')

function parts(units: number, single: number, multi: number): number {
  if (units === 0) return 0
  if (units <= single) return 1
  return Math.ceil(units / multi)
}

/**
 * Encoding and part count of an SMS (R8e). Information only: the limit is
 * always 160 code points (Y4).
 */
export function smsInfo(s: string): SMSInfo {
  const text = s.normalize('NFC')
  let septets = 0
  let gsm = true
  for (const ch of text) {
    if (gsm7Basic.has(ch)) septets += 1
    else if (gsm7Extension.has(ch)) septets += 2
    else gsm = false
  }
  if (gsm) return { encoding: 'gsm7', units: septets, parts: parts(septets, 160, 153) }
  return { encoding: 'ucs2', units: text.length, parts: parts(text.length, 70, 67) }
}

export interface TemplateVariable {
  name: string
  fallback: string
}

// The backend's placeholder pattern: in Go, \s is ASCII white space only, so
// the class is spelled out here (JS's \s would take U+FEFF and leave U+0085).
const placeholder = /\{\{[\t\n\f\r ]*([^{}]*?)[\t\n\f\r ]*\}\}/g

/**
 * Worst-case length of a template (Y4): literal code points, and every
 * variable at the larger of its bound and its fallback; an unknown variable
 * counts as written. The backend measures the same way (content.WorstCase;
 * shared vectors).
 */
export function worstCase(template: string, bounds: Record<string, number>, variables: TemplateVariable[]): number {
  const text = template.normalize('NFC')
  let n = 0
  let last = 0
  for (const m of text.matchAll(placeholder)) {
    const start = m.index ?? 0
    n += countRunes(text.slice(last, start))
    const v = variables.find((x) => x.name === m[1])
    n += v ? Math.max(bounds[v.name] ?? 0, countRunes(v.fallback)) : countRunes(m[0])
    last = start + m[0].length
  }
  return n + countRunes(text.slice(last))
}

/** worstCase of an SMS, plus the footer on its own line (Y25). */
export function worstCaseLength(template: string, bounds: Record<string, number>, footer: string, variables: TemplateVariable[]): number {
  const f = footer.normalize('NFC')
  return worstCase(template, bounds, variables) + (f === '' ? 0 : 1 + countRunes(f))
}

const spaceRun = new RegExp(`${space}+`)

/** A text as the server stores it: NFC, trimmed, the subject on one line. */
export function normalizeText(field: string, text: string): string {
  let t = text.normalize('NFC')
  if (field === 'email_subject') t = t.split(spaceRun).filter((x) => x !== '').join(' ')
  return trimSpace(t)
}

/** {{ name }} written as {{name}}, the way the server stores a known variable. */
function canonical(text: string, variables: TemplateVariable[]): string {
  return text.replace(placeholder, (m) => {
    const name = trimSpace(m.slice(2, -2))
    return variables.some((v) => v.name === name) ? `{{${name}}}` : m
  })
}

/**
 * Worst-case length of one text the way the server checks it
 * (content.FieldLength, shared vectors): normalized, variables canonical, the
 * SMS with its footer, the body at least as written.
 */
export function fieldLength(field: string, text: string, bounds: Record<string, number>, footer: string, variables: TemplateVariable[]): number {
  const t = canonical(normalizeText(field, text), variables)
  if (field === 'sms_text') return worstCaseLength(t, bounds, footer, variables)
  const worst = worstCase(t, bounds, variables)
  return field === 'email_body' ? Math.max(worst, countRunes(t)) : worst
}
