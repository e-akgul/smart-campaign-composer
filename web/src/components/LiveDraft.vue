<script setup lang="ts">
import type { ContentField, ContentTexts } from '../api/types'

// The draft as it reads (D29): the SMS as a phone bubble, the e-mail as a
// card. Variables stay visible as named chips: their values differ per
// recipient, and the counters already measure the longest one. The same
// shapes show the model's draft while it streams, so nothing jumps when the
// result arrives. The real render for a chosen recipient is the preview
// below (R10f). Everything is text (R30b).
const props = withDefaults(
  defineProps<{ draft: ContentTexts; footer: string; known?: string[]; streaming?: boolean }>(),
  { known: () => ['first_name', 'last_name', 'city'], streaming: false },
)

const names: Record<string, string> = { first_name: 'Ad', last_name: 'Soyad', city: 'Şehir' }
// The backend's placeholder pattern (text/count.ts): only ASCII white space
// inside the braces, like Go's \s.
const placeholder = /\{\{[\t\n\f\r ]*([^{}]*?)[\t\n\f\r ]*\}\}/g

interface Part {
  text: string
  variable?: string
}

function parts(template: string): Part[] {
  const out: Part[] = []
  let last = 0
  for (const m of template.matchAll(placeholder)) {
    const name = m[1] ?? ''
    if (!props.known.includes(name)) continue
    if (m.index > last) out.push({ text: template.slice(last, m.index) })
    out.push({ text: names[name] ?? name, variable: name })
    last = m.index + m[0].length
  }
  if (last < template.length) out.push({ text: template.slice(last) })
  return out
}

// While streaming, the text spans carry the draft hooks the tests and the
// browser test read.
const hook = (f: ContentField) => (props.streaming ? `draft-${f}` : undefined)
</script>

<template>
  <aside
    class="live"
    :class="{ streaming }"
    :aria-label="streaming ? 'Modelin yazdığı taslak' : 'Taslağın görünümü'"
    :aria-busy="streaming ? 'true' : undefined"
  >
    <span class="eyebrow">{{ streaming ? 'Model yazıyor' : 'Taslak böyle görünür' }}</span>
    <div class="phone">
      <span class="from">SMS</span>
      <p
        class="bubble"
        data-test="live-sms"
      >
        <span :data-test="hook('sms_text')"><span
          v-for="(p, i) in parts(draft.sms_text)"
          :key="i"
          :class="{ var: p.variable }"
          :data-test="p.variable ? `var-${p.variable}` : undefined"
        >{{ p.text }}</span></span>
        <template v-if="footer">
          <br>{{ footer }}
        </template>
      </p>
    </div>
    <div class="mail">
      <p
        class="subject"
        data-test="live-subject"
      >
        <span :data-test="hook('email_subject')"><span
          v-for="(p, i) in parts(draft.email_subject)"
          :key="i"
          :class="{ var: p.variable }"
        >{{ p.text }}</span></span>
      </p>
      <p
        class="body"
        data-test="live-body"
      >
        <span :data-test="hook('email_body')"><span
          v-for="(p, i) in parts(draft.email_body)"
          :key="i"
          :class="{ var: p.variable }"
        >{{ p.text }}</span></span>
      </p>
      <p class="foot">
        Altına abonelikten çıkma bağlantısı eklenir.
      </p>
    </div>
  </aside>
</template>

<style scoped>
.live {
  display: grid;
  gap: 0.8rem;
  align-content: start;
  background: var(--sunken);
  border-radius: var(--radius);
  padding: 0.9rem;
  min-width: 0;
}
.phone {
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 18px;
  padding: 0.8rem;
  display: grid;
  gap: 0.4rem;
}
.from {
  font-size: 0.75rem;
  color: var(--muted);
  text-align: center;
}
.bubble {
  margin: 0;
  background: var(--bubble);
  border-radius: 16px 16px 16px 4px;
  padding: 0.6rem 0.75rem;
  font-size: 0.9rem;
  max-width: 95%;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  min-height: 2.6rem;
}
.mail {
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 10px;
  overflow: hidden;
}
.mail p {
  margin: 0;
  overflow-wrap: anywhere;
}
.subject {
  padding: 0.6rem 0.75rem;
  border-bottom: 1px solid var(--line);
  font-weight: 600;
  font-size: 0.9rem;
  min-height: 2.4rem;
}
.body {
  padding: 0.75rem;
  font-size: 0.9rem;
  white-space: pre-wrap;
  max-height: 22rem;
  min-height: 6rem;
  overflow: auto;
}
.foot {
  padding: 0.45rem 0.75rem;
  font-size: 0.72rem;
  color: var(--muted);
  border-top: 1px solid var(--line);
}
.var {
  display: inline-block;
  font-size: 0.78rem;
  font-weight: 600;
  line-height: 1.3;
  padding: 0 0.3rem;
  border-radius: 4px;
  background: var(--accent-soft);
  color: var(--accent);
  white-space: nowrap;
}
/* A caret after the text the model is still writing. */
.streaming .bubble > span:last-of-type::after,
.streaming .body > span::after {
  content: '';
  display: inline-block;
  width: 2px;
  height: 1em;
  margin-left: 1px;
  vertical-align: -0.15em;
  background: var(--accent);
  animation: blink 1s steps(2) infinite;
}
@keyframes blink {
  50% {
    opacity: 0;
  }
}
</style>
