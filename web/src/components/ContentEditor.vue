<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'

import { toApiError, type ApiError } from '../api/client'
import type { ContentEnv, ContentTexts, ContentVersion } from '../api/types'
import { useCampaignStore } from '../stores/campaign'
import { fieldLength, normalizeText, smsInfo } from '../text/count'
import ErrorBanner from './ErrorBanner.vue'

// Edits the three texts (R11), or writes them from scratch when there is no
// content yet (R25c: the model could not write it). The counters measure
// like the server: the text as it is stored, the audience's longest values
// and the SMS footer included, the body at least as written (Y4, shared
// vectors); the server checks again on save.
const props = withDefaults(defineProps<{ saved: ContentVersion | null; env: ContentEnv | null; disabled?: boolean }>(), {
  disabled: false,
})
const store = useCampaignStore()

const empty: ContentTexts = { sms_text: '', email_subject: '', email_body: '' }
const start = props.saved?.content ?? empty
const draft = ref<ContentTexts>({ ...start })
const saving = ref(false)
const error = ref<ApiError | null>(null)
const help = 'Kişiselleştirme: {{first_name}}, {{last_name}}, {{city}}. Sayaçlar kitledeki en uzun değerlerle ve SMS altbilgisiyle en kötü durumu gösterir.'

const vars = computed(() => props.env?.variables ?? [])
const footer = computed(() => props.env?.sms_footer ?? '')
const smsLen = computed(() => fieldLength('sms_text', draft.value.sms_text, props.env?.bounds.sms ?? {}, footer.value, vars.value))
const subjectLen = computed(() => fieldLength('email_subject', draft.value.email_subject, props.env?.bounds.email ?? {}, '', vars.value))
const bodyLen = computed(() => fieldLength('email_body', draft.value.email_body, props.env?.bounds.email ?? {}, '', vars.value))
// R8e: the parts of the SMS as it goes out, the footer on its own line.
const sms = computed(() => {
  const text = normalizeText('sms_text', draft.value.sms_text)
  return smsInfo(footer.value === '' ? text : `${text}\n${footer.value}`)
})
const over = computed(() => smsLen.value > 160 || subjectLen.value > 80 || bodyLen.value > 5000)
const changed = computed(
  () =>
    draft.value.sms_text !== start.sms_text ||
    draft.value.email_subject !== start.email_subject ||
    draft.value.email_body !== start.email_body,
)

// R8d: what is left of each limit, or by how much it is exceeded.
function remaining(length: number, limit: number): string {
  return length <= limit ? `kalan ${limit - length}` : `${limit} sınırını ${length - limit} aşıyor`
}

// Approval waits for unsaved edits (R8d): they would not be what is approved.
watch(changed, (v) => {
  store.contentDirty = v
}, { immediate: true })
onBeforeUnmount(() => {
  store.contentDirty = false
})

async function save() {
  saving.value = true
  try {
    await store.putContent(draft.value)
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
    class="editor"
    data-test="content-editor"
    @submit.prevent="save"
  >
    <label>
      <span class="head">SMS
        <span
          class="count"
          :class="{ over: smsLen > 160 }"
          data-test="count-sms_text"
        >{{ smsLen }} / 160</span>
      </span>
      <small
        class="remaining"
        :class="{ over: smsLen > 160 }"
        data-test="remaining-sms_text"
      >{{ remaining(smsLen, 160) }}</small>
      <textarea
        v-model="draft.sms_text"
        rows="3"
        :disabled="disabled || saving"
        data-test="edit-sms_text"
      />
      <small
        class="muted"
        data-test="sms-info"
      >{{ sms.encoding === 'gsm7' ? 'GSM-7' : 'UCS-2' }}, {{ sms.parts }} parça (bilgi; sınır her durumda 160 karakter)</small>
    </label>
    <label>
      <span class="head">Konu
        <span
          class="count"
          :class="{ over: subjectLen > 80 }"
          data-test="count-email_subject"
        >{{ subjectLen }} / 80</span>
      </span>
      <small
        class="remaining"
        :class="{ over: subjectLen > 80 }"
        data-test="remaining-email_subject"
      >{{ remaining(subjectLen, 80) }}</small>
      <input
        v-model="draft.email_subject"
        :disabled="disabled || saving"
        data-test="edit-email_subject"
      >
    </label>
    <label>
      <span class="head">Gövde
        <span
          class="count"
          :class="{ over: bodyLen > 5000 }"
          data-test="count-email_body"
        >{{ bodyLen }} / 5000</span>
      </span>
      <small
        class="remaining"
        :class="{ over: bodyLen > 5000 }"
        data-test="remaining-email_body"
      >{{ remaining(bodyLen, 5000) }}</small>
      <textarea
        v-model="draft.email_body"
        rows="8"
        :disabled="disabled || saving"
        data-test="edit-email_body"
      />
    </label>
    <p class="muted">
      {{ help }}
    </p>
    <ErrorBanner :error="error" />
    <div>
      <button
        type="submit"
        :disabled="disabled || saving || !changed || over"
        data-test="save-content"
      >
        Değişiklikleri kaydet
      </button>
    </div>
  </form>
</template>

<style scoped>
.editor {
  display: grid;
  gap: 0.7rem;
}
label {
  display: grid;
  gap: 0.25rem;
}
.head {
  display: flex;
  justify-content: space-between;
  font-weight: 600;
}
.count {
  font-weight: 400;
  font-size: 0.85rem;
  color: #616e7c;
  font-variant-numeric: tabular-nums;
}
.remaining {
  font-size: 0.8rem;
  color: #616e7c;
}
.over {
  color: #ab091e;
  font-weight: 600;
}
textarea,
input {
  font: inherit;
  padding: 0.4rem;
}
.muted {
  color: #7b8794;
  margin: 0;
  font-size: 0.85rem;
}
</style>
