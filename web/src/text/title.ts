import { trimSpace } from './count'

// A campaign has no name field; the page is headed by the brief's first
// sentence, at most 80 code points, cut at white space (D29). Counting and
// cutting are by code point, like every text here (Y4). A sentence end only
// counts once the sentence has a word: "1. Son 30 gün..." stays whole.
const max = 80
const word = /\p{L}{2,}/u

function firstSentence(text: string): string {
  for (const m of text.matchAll(/[.!?](\s|$)/gu)) {
    const head = text.slice(0, m.index)
    if (word.test(head)) return head
  }
  return text
}

export function campaignTitle(brief: string): string {
  const text = trimSpace((brief ?? '').normalize('NFC')).replace(/^[\s.!?]+/u, '')
  const first = firstSentence(text)
  if (!word.test(first) && !/\p{L}|\p{N}/u.test(first)) return 'Adsız kampanya'
  const runes = [...first]
  if (runes.length <= max) return first
  const head = runes.slice(0, max - 1)
  let cut = head.length
  for (let i = head.length - 1; i > 20; i--) {
    if (/\s/u.test(head[i] ?? '')) {
      cut = i
      break
    }
  }
  return `${head.slice(0, cut).join('').replace(/[\s,;:]+$/u, '')}…`
}

/** The brief after its first sentence: tells apart campaigns whose titles
 * match. Empty when the brief is one sentence. */
export function briefRest(brief: string): string {
  const text = trimSpace(brief.normalize('NFC')).replace(/^[\s.!?]+/u, '')
  const first = firstSentence(text)
  return trimSpace(text.slice(first.length).replace(/^[.!?]/u, ''))
}
