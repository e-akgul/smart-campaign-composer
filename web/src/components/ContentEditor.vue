<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'

import { toApiError, type ApiError } from '../api/client'
import type { ContentEnv, ContentTexts, ContentVersion } from '../api/types'
import { setLabel } from '../i18n/tr'
import { useCampaignStore } from '../stores/campaign'
import { fieldLength, normalizeText, smsInfo } from '../text/count'
import ErrorBanner from './ErrorBanner.vue'
import LiveDraft from './LiveDraft.vue'

// Edits the three texts (R11), or writes them from scratch when there is no
// content yet (R25c: the model could not write it). The counters measure
// like the server: the text as it is stored, the audience's longest values
// and the SMS footer included, the body at least as written (Y4, shared
// vectors); the server checks again on save.
const props = withDefaults(
  defineProps<{ saved: ContentVersion | null; env: ContentEnv | null; disabled?: boolean; keys?: string[]; missing?: string[] }>(),
  { disabled: false, keys: () => ['tr'], missing: () => [] },
)
const store = useCampaignStore()

// One draft per text set (D30): the Turkish one and, for a campaign that
// also writes in English, the English one, each in its own tab.
const empty = (): ContentTexts => ({ sms_text: '', email_subject: '', email_body: '' })
const startOf = (k: string): ContentTexts => ({ ...((k === 'tr' ? props.saved?.content : props.saved?.variants?.[k]) ?? empty()) })
const starts: Record<string, ContentTexts> = Object.fromEntries(props.keys.map((k) => [k, startOf(k)]))
const drafts = ref<Record<string, ContentTexts>>(Object.fromEntries(props.keys.map((k) => [k, startOf(k)])))
const active = ref(props.keys[0] ?? 'tr')
const draft = computed(() => drafts.value[active.value] ?? drafts.value.tr ?? empty())
const saving = ref(false)
const error = ref<ApiError | null>(null)

const langOf = (k: string) => k.replace(/_b$/, '')
const varsOf = (k: string) => props.env?.variables_by_language?.[langOf(k)] ?? props.env?.variables ?? []
const vars = computed(() => varsOf(active.value))
// The fallback of the open set's language (D30).
const firstNameFallback = computed(() => vars.value.find((v) => v.name === 'first_name')?.fallback ?? '')
const footer = computed(() => props.env?.sms_footer ?? '')
function lengthsOf(k: string) {
  const t = drafts.value[k] ?? empty()
  const v = varsOf(k)
  return {
    sms: fieldLength('sms_text', t.sms_text, props.env?.bounds.sms ?? {}, footer.value, v),
    subject: fieldLength('email_subject', t.email_subject, props.env?.bounds.email ?? {}, '', v),
    body: fieldLength('email_body', t.email_body, props.env?.bounds.email ?? {}, '', v),
  }
}
const overOf = (k: string) => {
  const l = lengthsOf(k)
  return l.sms > 160 || l.subject > 80 || l.body > 5000
}
const changedOf = (k: string) => {
  const a = drafts.value[k] ?? empty()
  const b = starts[k] ?? empty()
  return a.sms_text !== b.sms_text || a.email_subject !== b.email_subject || a.email_body !== b.email_body
}
const smsLen = computed(() => lengthsOf(active.value).sms)
const subjectLen = computed(() => lengthsOf(active.value).subject)
const bodyLen = computed(() => lengthsOf(active.value).body)
// R8e: the parts of the SMS as it goes out, the footer on its own line.
const sms = computed(() => {
  const text = normalizeText('sms_text', draft.value.sms_text)
  return smsInfo(footer.value === '' ? text : `${text}\n${footer.value}`)
})
const over = computed(() => props.keys.some(overOf))
const changed = computed(() => props.keys.some(changedOf))
// A set the campaign writes for may still be empty (written by hand later):
// saving waits until every set has its three texts.
const incomplete = computed(() =>
  props.keys.length > 1 && props.keys.some((k) => {
    const t = drafts.value[k] ?? empty()
    return t.sms_text === '' && t.email_subject === '' && t.email_body === ''
  }),
)
function tabLabel(k: string): string {
  let s = setLabel(k, props.keys)
  if (changedOf(k)) s += ' •'
  if (props.missing.includes(k) && !changedOf(k)) s += ' · eksik'
  return s
}
function undo() {
  drafts.value = Object.fromEntries(props.keys.map((k) => [k, { ...(starts[k] ?? empty()) }]))
}

// R8d: what is left of each limit, or by how much it is exceeded.
function remaining(length: number, limit: number): string {
  return length <= limit ? `${limit - length} karakter kaldı` : `${limit} sınırını ${length - limit} karakter aşıyor`
}

// R8e in plain Turkish: how many SMS parts the operator sends; information
// only, the limit stays 160 code points.
// With a personal field the count is a minimum: a name with ş or ğ can
// raise it. An empty SMS has no note.
const smsNote = computed(() => {
  if (draft.value.sms_text === '') return ''
  const least = /\{\{/.test(draft.value.sms_text) ? 'en az ' : ''
  return sms.value.encoding === 'gsm7'
    ? `Operatörde ${least}${sms.value.parts} parça olarak gider${least ? '; Türkçe harfli adlar sayıyı artırabilir' : ''}.`
    : `Türkçe harf ya da özel karakter içerdiği için operatörde ${least}${sms.value.parts} parça olarak gider (parça başına 70 karakter). Bilgi içindir; sınır yine 160 karakter.`
})

// Personal fields are added with a click at the cursor of the field last
// used; the {{...}} form stays out of the way.
const fieldNames: Record<string, string> = { first_name: 'Ad', last_name: 'Soyad', city: 'Şehir' }
const known = computed(() => vars.value.map((v) => v.name))
type Field = keyof ContentTexts
const refs: Partial<Record<Field, HTMLInputElement | HTMLTextAreaElement>> = {}
let lastField: Field = 'sms_text'
function focused(f: Field) {
  lastField = f
}
function bind(f: Field) {
  return (el: unknown) => {
    if (el) refs[f] = el as HTMLInputElement | HTMLTextAreaElement
  }
}
function insert(name: string) {
  const el = refs[lastField]
  const token = `{{${name}}}`
  const value = draft.value[lastField]
  const at = el?.selectionStart ?? value.length
  const end = el?.selectionEnd ?? at
  draft.value[lastField] = value.slice(0, at) + token + value.slice(end)
  if (el) {
    el.value = draft.value[lastField]
    el.focus()
    el.setSelectionRange(at + token.length, at + token.length)
  }
}

// Approval waits for unsaved edits (R8d): they would not be what is approved.
watch(changed, (v) => {
  store.contentDirty = v
}, { immediate: true })
onBeforeUnmount(() => {
  store.contentDirty = false
})

// A conflict: the campaign changed meanwhile (the brief in another tab).
// Reading it again keeps the text being written; the next save goes with the
// new version (Faz 5 review #2).
async function reloadCampaign() {
  error.value = null
  await store.refresh()
}

async function save() {
  saving.value = true
  try {
    const tr = drafts.value.tr ?? empty()
    const others = props.keys.filter((k) => k !== 'tr')
    await store.putContent(
      others.length
        ? { ...tr, variants: Object.fromEntries(others.map((k) => [k, drafts.value[k] ?? empty()])) }
        : tr,
    )
    error.value = null
  } catch (e) {
    error.value = toApiError(e)
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <form
    class="editor compose"
    data-test="content-editor"
    @submit.prevent="save"
  >
    <div
      v-if="keys.length > 1"
      class="tabs"
      role="tablist"
      aria-label="Metin setleri"
    >
      <button
        v-for="k in keys"
        :key="k"
        type="button"
        role="tab"
        class="tab"
        :class="{ on: active === k, bad: overOf(k) }"
        :aria-selected="active === k ? 'true' : 'false'"
        :data-test="`set-tab-${k}`"
        @click="active = k"
      >
        {{ tabLabel(k) }}
      </button>
    </div>
    <div class="fields">
      <label class="field">
        <span class="head">
          <span class="name">SMS</span>
          <small
            class="remaining"
            :class="{ over: smsLen > 160 }"
            data-test="remaining-sms_text"
          >{{ remaining(smsLen, 160) }}</small>
          <span
            class="count"
            :class="{ over: smsLen > 160, near: smsLen <= 160 && smsLen > 160 * 0.9 }"
            data-test="count-sms_text"
          >{{ smsLen }} / 160</span>
        </span>
        <textarea
          :ref="bind('sms_text')"
          v-model="draft.sms_text"
          rows="3"
          :disabled="disabled || saving"
          data-test="edit-sms_text"
          @focus="focused('sms_text')"
        />
        <small
          v-if="smsNote"
          class="note"
          data-test="sms-info"
        >{{ smsNote }}</small>
      </label>
      <label class="field">
        <span class="head">
          <span class="name">E-posta konusu</span>
          <small
            class="remaining"
            :class="{ over: subjectLen > 80 }"
            data-test="remaining-email_subject"
          >{{ remaining(subjectLen, 80) }}</small>
          <span
            class="count"
            :class="{ over: subjectLen > 80, near: subjectLen <= 80 && subjectLen > 80 * 0.9 }"
            data-test="count-email_subject"
          >{{ subjectLen }} / 80</span>
        </span>
        <input
          :ref="bind('email_subject')"
          v-model="draft.email_subject"
          :disabled="disabled || saving"
          data-test="edit-email_subject"
          @focus="focused('email_subject')"
        >
      </label>
      <label class="field">
        <span class="head">
          <span class="name">E-posta gövdesi</span>
          <small
            class="remaining"
            :class="{ over: bodyLen > 5000 }"
            data-test="remaining-email_body"
          >{{ remaining(bodyLen, 5000) }}</small>
          <span
            class="count"
            :class="{ over: bodyLen > 5000, near: bodyLen <= 5000 && bodyLen > 5000 * 0.9 }"
            data-test="count-email_body"
          >{{ bodyLen }} / 5000</span>
        </span>
        <textarea
          :ref="bind('email_body')"
          v-model="draft.email_body"
          rows="8"
          :disabled="disabled || saving"
          data-test="edit-email_body"
          @focus="focused('email_body')"
        />
      </label>
      <div
        v-if="!disabled && !saving"
        class="insert"
        role="group"
        aria-label="Kişisel alan ekle"
      >
        <span>Kişisel alan ekle:</span>
        <button
          v-for="v in known"
          :key="v"
          type="button"
          class="chip"
          :data-test="`insert-${v}`"
          @mousedown.prevent
          @click="insert(v)"
        >
          + {{ fieldNames[v] ?? v }}
        </button>
      </div>
      <p class="note">
        Sayaçlar kitledeki en uzun adla hesaplar; metin herkes için sınırın içinde kalır. Adı olmayan alıcıya "{{ firstNameFallback }}" yazılır.
      </p>
      <ErrorBanner
        :error="error"
        :reload="error?.status === 409"
        @reload="reloadCampaign"
      />
      <div class="buttons">
        <button
          type="submit"
          class="primary"
          :disabled="disabled || saving || !changed || over || incomplete"
          data-test="save-content"
        >
          Değişiklikleri kaydet
        </button>
        <button
          v-if="changed && !disabled"
          type="button"
          class="quiet"
          data-test="undo-content"
          @click="undo"
        >
          Geri al
        </button>
      </div>
    </div>
    <LiveDraft
      :draft="draft"
      :footer="footer"
      :known="known"
    />
  </form>
</template>

<style scoped>
.tabs {
  grid-column: 1 / -1;
  display: flex;
  gap: 0.3rem;
  border-bottom: 1px solid var(--line);
}
.tab {
  border: 0;
  border-bottom: 2px solid transparent;
  border-radius: 0;
  background: none;
  padding: 0.45rem 0.8rem;
  color: var(--muted);
}
.tab.on {
  color: var(--fg);
  border-bottom-color: var(--accent);
}
.tab.bad {
  color: var(--bad);
}
.editor {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 0.85fr);
  gap: 1.1rem;
  align-items: start;
}
.fields {
  display: grid;
  gap: 0.8rem;
  min-width: 0;
}
.buttons {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
}
@media (max-width: 760px) {
  .editor {
    grid-template-columns: minmax(0, 1fr);
  }
}
.field {
  display: grid;
  gap: 0.3rem;
}
.head {
  display: flex;
  align-items: baseline;
  gap: 0.6rem;
}
.name {
  font-weight: 600;
  flex: 1;
}
.remaining {
  font-size: 0.8rem;
  color: var(--muted);
}
.remaining.over {
  color: var(--bad);
  font-weight: 600;
}
.note {
  margin: 0;
  color: var(--muted);
  font-size: 0.8rem;
}
.insert {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem;
  align-items: center;
  font-size: 0.85rem;
  color: var(--muted);
}
.chip {
  font-size: 0.8rem;
  font-weight: 600;
  padding: 0.15rem 0.55rem;
  border-radius: 999px;
  background: var(--accent-soft);
  border-color: transparent;
  color: var(--accent);
}
.count {
  font-size: 0.75rem;
  font-weight: 600;
  padding: 0.05rem 0.5rem;
  border-radius: 999px;
  background: var(--ok-soft);
  color: var(--ok);
  font-variant-numeric: tabular-nums;
}
.count.near {
  background: var(--warn-soft);
  color: var(--warn);
}
.count.over {
  background: var(--bad-soft);
}
.over {
  color: var(--bad);
  font-weight: 600;
}
textarea {
  resize: vertical;
}
</style>
