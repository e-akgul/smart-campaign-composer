<script setup lang="ts">
import { computed, onUnmounted, ref } from 'vue'

import { toApiError, type ApiError } from '../api/client'
import type { ChannelName } from '../api/types'
import { channelLabels, fromIstanbulInput, istanbulInputValue, istanbulTime, scheduleFailureText } from '../i18n/tr'
import { useCampaignStore } from '../stores/campaign'
import ErrorBanner from './ErrorBanner.vue'

// Scheduled send (D28): an approved campaign is planned for a later moment
// instead of being sent at once, and cancelled until then. Times are Istanbul
// time whatever the browser's zone. The audience is decided when the send
// starts; the numbers here are only an estimate.
const props = withDefaults(defineProps<{ busy?: boolean }>(), { busy: false })
const store = useCampaignStore()
// A 409: the campaign changed elsewhere; it is read as it is now.
async function reloadCampaign() {
  error.value = null
  await store.refresh()
}
const d = computed(() => store.detail)
const plan = computed(() => d.value?.schedule ?? null)
const channels = computed<ChannelName[]>(() => d.value?.approval?.channels ?? [])

const open = ref(false)
const when = ref('')
const saving = ref(false)
const error = ref<ApiError | null>(null)

// A clock for the page: the form's bounds stay current while it is open,
// and a plan whose moment has come is followed into its send (the page
// re-reads the campaign until the worker has started it).
const now = ref(Date.now())
const tick = setInterval(() => {
  now.value = Date.now()
  if (d.value?.status === 'scheduled' && plan.value && now.value >= Date.parse(plan.value.send_at)) {
    void store.refresh()
  }
}, 5_000)
onUnmounted(() => clearInterval(tick))

// A generation running in this or another tab: its result would undo the
// approval, so planning waits (the server refuses it too).
const generating = computed(() => store.generating || d.value?.generation.in_progress === true)

// The earliest and latest moments the server takes: a minute ahead, at most
// 30 days ahead (the server checks the same on its clock).
const min = computed(() => istanbulInputValue(new Date(now.value + 60_000)))
const max = computed(() => istanbulInputValue(new Date(now.value + 30 * 24 * 3600_000)))
const problem = computed(() => {
  if (when.value === '') return ''
  if (when.value < min.value) return 'Seçilen an geçmişte ya da bir dakikadan yakın; daha ileri bir saat seçin.'
  if (when.value > max.value) return 'En fazla 30 gün sonrası planlanabilir.'
  return ''
})

function reach(ch: ChannelName): number {
  return d.value?.segment?.counts[ch].reachable ?? 0
}
const estimateNow = computed(() => channels.value.map((ch) => `${channelLabels[ch]} ${reach(ch)}`).join(' · '))
const estimatePlanned = computed(() =>
  channels.value.map((ch) => `${channelLabels[ch]} ${plan.value?.estimate[ch] ?? 0}`).join(' · '),
)

function openForm() {
  when.value = ''
  error.value = null
  open.value = true
}

async function confirm() {
  if (saving.value || problem.value || when.value === '') return
  saving.value = true
  error.value = null
  try {
    await store.schedule(fromIstanbulInput(when.value))
    open.value = false
  } catch (e) {
    error.value = toApiError(e)
  } finally {
    saving.value = false
  }
}

async function cancel() {
  if (saving.value) return
  saving.value = true
  error.value = null
  try {
    await store.unschedule()
  } catch (e) {
    error.value = toApiError(e)
    // The plan changed or started meanwhile: show it as it is now.
    if (error.value.status === 409) await store.refresh()
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div
    v-if="d"
    class="schedule"
  >
    <p
      v-if="d.status === 'approved' && plan?.failure"
      class="failure"
      data-test="schedule-failure"
    >
      {{ scheduleFailureText[plan.failure] }}
    </p>
    <template v-if="d.status === 'scheduled' && plan">
      <p data-test="schedule-info">
        Gönderim planlandı: <strong>{{ istanbulTime(plan.send_at) }}</strong> (İstanbul saati).
        Tahmini kitle, planlandığı andaki verilerle: {{ estimatePlanned }}. Gönderim başladığında kitle o anki verilerle
        yeniden belirlenir.
      </p>
      <div>
        <button
          type="button"
          :disabled="saving || props.busy"
          data-test="cancel-schedule"
          @click="cancel"
        >
          Planı iptal et
        </button>
      </div>
    </template>
    <template v-else-if="d.status === 'approved'">
      <div v-if="!open">
        <button
          type="button"
          :disabled="props.busy || store.contentDirty || generating"
          data-test="open-schedule"
          @click="openForm"
        >
          İleri bir zamana planla
        </button>
      </div>
      <div
        v-else
        class="form"
        data-test="schedule-form"
      >
        <label>
          Gönderim zamanı (İstanbul saati)
          <input
            v-model="when"
            type="datetime-local"
            :min="min"
            :max="max"
            data-test="schedule-at"
          >
        </label>
        <p
          class="muted"
          data-test="schedule-estimate"
        >
          Tahmini kitle (şu an): {{ estimateNow }}. Gönderim başladığında kitle o anki verilerle yeniden belirlenir: bu arada
          satın alan ya da izni kalkan kişiye gitmez.
        </p>
        <p
          v-if="problem"
          class="problem"
          data-test="schedule-problem"
        >
          {{ problem }}
        </p>
        <div class="actions">
          <button
            class="primary"
            type="button"
            :disabled="saving || props.busy || generating || when === '' || problem !== ''"
            data-test="confirm-schedule"
            @click="confirm"
          >
            Planla
          </button>
          <button
            type="button"
            :disabled="saving"
            @click="open = false"
          >
            Vazgeç
          </button>
        </div>
      </div>
    </template>
    <ErrorBanner
      :error="error"
      :reload="error?.status === 409"
      @reload="reloadCampaign"
    />
  </div>
</template>

<style scoped>
.schedule {
  display: grid;
  gap: 0.5rem;
}
.form {
  display: grid;
  gap: 0.5rem;
  border: 1px solid var(--line);
  border-radius: 6px;
  padding: 0.6rem 0.8rem;
}
.form label {
  display: grid;
  gap: 0.3rem;
}
.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.6rem;
}
.muted {
  color: var(--muted);
  margin: 0;
  font-size: 0.85rem;
}
.problem,
.failure {
  margin: 0;
  color: var(--bad);
}
p {
  margin: 0;
}
</style>
