<script setup lang="ts">
import { computed, ref } from 'vue'

import { toApiError, type ApiError } from '../api/client'
import type { ReadyWarning, Warning } from '../api/types'
import { errorMessage, fieldMessage } from '../i18n/errors'
import { contentWarningText, istanbulTime, warningText } from '../i18n/tr'
import { useCampaignStore } from '../stores/campaign'
import { countRunes, trimSpace } from '../text/count'
import ErrorBanner from './ErrorBanner.vue'
import SchedulePanel from './SchedulePanel.vue'
import SendDialog from './SendDialog.vue'

// Approval (R13): what blocks it, the warnings to accept one by one with a
// reason (R12c, R13g), then the record and the send. Everything shown is
// text (R30b).
const props = withDefaults(defineProps<{ busy?: boolean }>(), { busy: false })
const store = useCampaignStore()
const acks = ref<string[]>([])
const note = ref('')
const approving = ref(false)
const error = ref<ApiError | null>(null)

const d = computed(() => store.detail)
const readiness = computed(() => d.value?.readiness ?? null)
const warnings = computed(() => readiness.value?.warnings ?? [])
const blockers = computed(() => readiness.value?.blockers ?? [])
const allAccepted = computed(() => warnings.value.every((w) => acks.value.includes(w.id)))
const needsNote = computed(() => warnings.value.length > 0)
// The reason is counted like every text: code points after NFC (Y4); the
// browser's maxlength counts UTF-16 units and is not used.
const noteMax = 500
const noteLength = computed(() => countRunes(trimSpace(note.value)))
const canApprove = computed(
  () =>
    readiness.value?.ready === true &&
    allAccepted.value &&
    (!needsNote.value || trimSpace(note.value) !== '') &&
    noteLength.value <= noteMax &&
    !store.contentDirty &&
    !approving.value &&
    !props.busy,
)

function text(w: ReadyWarning): string {
  return w.source === 'segment' ? warningText(w as Warning) : contentWarningText(w as Warning)
}

async function approve() {
  approving.value = true
  try {
    await store.approve(
      warnings.value.map((w) => w.id),
      trimSpace(note.value),
    )
    error.value = null
  } catch (e) {
    error.value = toApiError(e)
  } finally {
    approving.value = false
  }
}
</script>

<template>
  <section
    v-if="d"
    class="card"
    data-test="approval"
  >
    <h2>Onay</h2>
    <template v-if="d.status === 'draft' && readiness">
      <ul
        v-if="blockers.length"
        class="blockers"
        data-test="blockers"
      >
        <li
          v-for="b in blockers"
          :key="b.code"
        >
          {{ errorMessage(b.code, b.params) }}
          <ul v-if="b.errors?.length">
            <li
              v-for="(e, i) in b.errors"
              :key="i"
            >
              {{ fieldMessage(e.code, e.params) }}
            </li>
          </ul>
        </li>
      </ul>
      <div
        v-if="warnings.length"
        class="acks"
        data-test="ack-list"
      >
        <p>Onaylamadan önce her uyarıyı tek tek kabul edin:</p>
        <label
          v-for="w in warnings"
          :key="w.id"
        >
          <input
            v-model="acks"
            type="checkbox"
            :value="w.id"
            :data-test="`ack-${w.code}`"
          >
          {{ text(w) }}
        </label>
        <label class="note">
          Gerekçe
          <textarea
            v-model="note"
            rows="2"
            data-test="approval-note"
          />
          <span
            class="count"
            :class="{ over: noteLength > noteMax }"
            data-test="note-count"
          >{{ noteLength }} / {{ noteMax }}</span>
        </label>
      </div>
      <ErrorBanner :error="error" />
      <div>
        <button
          type="button"
          :disabled="!canApprove"
          data-test="approve"
          @click="approve"
        >
          Onayla
        </button>
      </div>
      <p
        v-if="store.contentDirty"
        class="muted"
        data-test="unsaved-content"
      >
        İçerikte kaydedilmemiş değişiklik var. Onaylamadan önce kaydedin; onay kaydedilmiş içeriği kilitler.
      </p>
    </template>
    <div
      v-else-if="(d.status === 'approved' || d.status === 'scheduled') && d.approval"
      data-test="approved"
    >
      <p>
        Onaylandı: {{ istanbulTime(d.approval.approved_at) }} (İstanbul saati) · {{ d.approval.approved_by }}
      </p>
      <ul v-if="d.approval.accepted_warnings.length">
        <li
          v-for="w in d.approval.accepted_warnings"
          :key="w.id"
        >
          Kabul edildi: {{ text(w) }}
        </li>
      </ul>
      <p v-if="d.approval.note">
        Gerekçe: {{ d.approval.note }}
      </p>
      <p class="muted">
        Bir düzenleme onayı kaldırır; gönderim için yeniden onay gerekir.
      </p>
      <!-- R13: what goes out is the approved text; while the editor shows
           another, unsaved one, the send waits. -->
      <p
        v-if="store.contentDirty"
        class="muted"
        data-test="unsaved-content"
      >
        İçerikte kaydedilmemiş değişiklik var. Gönderilecek olan onaylanan metindir: değişikliği kaydedin (onay kalkar) ya da geri alın.
      </p>
      <SendDialog
        v-if="d.status === 'approved'"
        :busy="props.busy || store.contentDirty"
      />
      <SchedulePanel :busy="props.busy" />
    </div>
  </section>
</template>

<style scoped>
.card {
  background: #fff;
  border: 1px solid #e4e7eb;
  border-radius: 8px;
  padding: 1rem 1.2rem;
  margin: 1rem 0;
  display: grid;
  gap: 0.7rem;
}
.card h2 {
  margin: 0;
  font-size: 1.1rem;
}
.blockers {
  margin: 0;
  color: #ab091e;
}
.acks {
  display: grid;
  gap: 0.4rem;
  padding: 0.6rem 0.8rem;
  background: #fffbea;
  border: 1px solid #f0d27a;
  border-radius: 6px;
}
.acks p {
  margin: 0;
  font-weight: 600;
}
.note {
  display: grid;
  gap: 0.25rem;
}
.count {
  justify-self: end;
  color: #616e7c;
  font-size: 0.8rem;
  font-variant-numeric: tabular-nums;
}
.count.over {
  color: #ab091e;
  font-weight: 600;
}
textarea {
  font: inherit;
  padding: 0.4rem;
}
p {
  margin: 0;
}
.muted {
  color: #616e7c;
  font-size: 0.85rem;
}
</style>
