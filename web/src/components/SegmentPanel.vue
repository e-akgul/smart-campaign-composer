<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import { toApiError, type ApiError } from '../api/client'
import type { ChannelName, Condition } from '../api/types'
import { channelLabels, hintChannels } from '../i18n/tr'
import { useCampaignStore } from '../stores/campaign'
import { useMetaStore } from '../stores/meta'
import AudienceCounts from './AudienceCounts.vue'
import ErrorBanner from './ErrorBanner.vue'
import RuleList from './RuleList.vue'
import SegmentValueForm from './SegmentValueForm.vue'
import SegmentWarnings from './SegmentWarnings.vue'

// The audience step: the LLM turns the brief into a rule (R2), the rule is
// shown in Turkish from the validated rule itself (R5a), counted per channel
// (R4) and its values can be corrected (Y7). Everything the model or a
// recipient wrote is rendered as text (R30b).
const props = withDefaults(defineProps<{ busy?: boolean }>(), { busy: false })
const emit = defineEmits<{ applyChannels: [channels: ChannelName[]]; editBrief: [] }>()

const store = useCampaignStore()
const meta = useMetaStore()
const error = ref<ApiError | null>(null)
const editing = ref(false)
const saving = ref(false)
const elapsed = ref(0)
let timer: ReturnType<typeof setInterval> | undefined

const segment = computed(() => store.detail?.segment ?? null)
// This tab writing the content holds the lease too: that is not "another
// tab", and a new audience waits for it (audit, group 2).
const contentRunning = computed(() => store.content.status === 'waiting' || store.content.status === 'streaming')
const elsewhere = computed(() => !store.generating && !contentRunning.value && store.detail?.generation.in_progress === true)
const disabled = computed(() => props.busy || saving.value || store.generating || contentRunning.value || elsewhere.value)
const stale = computed(() => segment.value !== null && store.briefChangedAfterAudience === store.detail?.id)
const retryable = new Set(['LLM_OUTPUT_INVALID', 'LLM_UNAVAILABLE', 'LLM_TIMEOUT', 'GENERATION_IN_PROGRESS', 'VERSION_CONFLICT', 'NETWORK', 'UNAVAILABLE', 'INTERNAL'])
const reason = computed(() => (error.value?.code === 'SEGMENT_UNINTERPRETABLE' ? String(error.value.params.reason ?? '') : ''))
const suggestion = computed(() => {
  const s = segment.value
  const current = store.detail?.channels ?? []
  const wanted = s ? hintChannels(s.rule.channel_hint) : null
  if (!wanted || wanted.join() === current.join()) return null
  return wanted
})

function stopTimer() {
  if (timer !== undefined) clearInterval(timer)
  timer = undefined
}

// A generation in another tab holds the lease; follow it until it ends so
// the button comes back without a page reload.
const followEvery = 2000
let follow: ReturnType<typeof setInterval> | undefined
function stopFollowing() {
  if (follow !== undefined) clearInterval(follow)
  follow = undefined
}
watch(
  elsewhere,
  (on) => {
    stopFollowing()
    if (on) {
      follow = setInterval(() => {
        void store.refresh()
      }, followEvery)
    }
  },
  { immediate: true },
)
onBeforeUnmount(() => {
  stopTimer()
  stopFollowing()
})

function startTimer() {
  stopTimer()
  elapsed.value = Math.max(0, Math.floor((Date.now() - store.generatingSince) / 1000))
  timer = setInterval(() => {
    elapsed.value = Math.max(0, Math.floor((Date.now() - store.generatingSince) / 1000))
  }, 1000)
}

// The page was left while this tab generated the audience and opened
// again: the timer goes on from the start, and an error that came while
// the page was away is shown (audit, group 2).
onMounted(() => {
  if (store.generating) startTimer()
  const e = store.segmentError
  if (e && e.id === store.detail?.id) {
    error.value = e.error
    store.segmentError = null
  }
})
watch(
  () => store.generating,
  (on) => {
    if (on) startTimer()
    else stopTimer()
  },
)
watch(
  () => store.segmentError,
  (e) => {
    if (e && e.id === store.detail?.id) {
      error.value = e.error
      store.segmentError = null
    }
  },
)

async function generate() {
  error.value = null
  saveFailed.value = false
  try {
    await store.generateSegment()
    editing.value = false
  } catch {
    // the store keeps the error; the watcher above shows it
  }
}

// The error on screen came from saving corrected values (R39f): "Tekrar
// dene" then saves what the form holds now, never a copy from before the
// failure and never a new rule (which would throw the edits away); leaving
// the form drops the failed save.
const saveFailed = ref(false)
const form = ref<InstanceType<typeof SegmentValueForm> | null>(null)

async function retry() {
  if (error.value?.code === 'VERSION_CONFLICT' && store.detail) {
    // The page shows what the other tab saved; the form with the old values
    // closes, so they cannot be saved over it unseen (S7, D13).
    error.value = null
    saveFailed.value = false
    editing.value = false
    await store.load(store.detail.id)
    return
  }
  if (saveFailed.value && form.value) {
    form.value.submit()
    return
  }
  await generate()
}

function cancelEdit() {
  editing.value = false
  if (saveFailed.value) {
    error.value = null
    saveFailed.value = false
  }
}

// One save at a time (R39b): a second click while it runs does nothing, and
// the old error goes away so its "Tekrar dene" cannot be clicked again.
async function saveValues(conditions: Condition[]) {
  const s = segment.value
  if (!s || saving.value) return
  saving.value = true
  error.value = null
  try {
    await store.putSegment({ conditions, unmapped: s.rule.unmapped, channel_hint: s.rule.channel_hint })
    saveFailed.value = false
    editing.value = false
  } catch (e) {
    error.value = toApiError(e)
    saveFailed.value = true
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <section class="card">
    <div class="card-head">
      <h2>Kitle</h2>
      <span class="spacer" />
      <template v-if="segment && !editing">
        <button
          type="button"
          class="quiet"
          :disabled="disabled"
          data-test="edit-values"
          @click="editing = true"
        >
          Değerleri düzelt
        </button>
        <button
          type="button"
          :disabled="disabled"
          data-test="generate-segment"
          @click="generate"
        >
          Kitleyi yeniden çıkar
        </button>
      </template>
    </div>

    <div
      v-if="!segment"
      class="empty"
    >
      <p
        v-if="!error && !store.generating"
        class="help"
        data-test="no-segment"
      >
        Model brief'i okuyup kimlere gideceğini bir kurala çevirir: şehir, dil, sepete ekleme ya da satın alma gibi ölçütler.
        Sonra kuralı ve kaç kişiye gideceğini görüp düzeltebilirsiniz.
      </p>
      <div>
        <button
          type="button"
          class="primary"
          :disabled="disabled"
          data-test="generate-segment"
          @click="generate"
        >
          Kitleyi çıkar
        </button>
      </div>
    </div>

    <p
      v-if="store.generating"
      class="status-line"
      data-test="generating"
      role="status"
    >
      <span
        class="spinner"
        aria-hidden="true"
      />
      Model brief'i okuyor ve kitle kuralını çıkarıyor… {{ elapsed }} sn
      <template v-if="elapsed >= 8">
        · model yoğunsa biraz uzayabilir
      </template>
    </p>
    <p
      v-else-if="elsewhere"
      class="status-line"
      data-test="generating-elsewhere"
    >
      <span
        class="spinner"
        aria-hidden="true"
      />
      Bu kampanya için başka bir sekmede üretim sürüyor; bitince düğmeler açılır.
      <button
        type="button"
        class="quiet"
        data-test="refresh-generation"
        @click="store.refresh()"
      >
        Yenile
      </button>
    </p>

    <p
      v-if="stale"
      class="stale"
      data-test="audience-stale"
    >
      Brief değişti: bu kitle önceki brief'ten çıkarıldı. Yeni brief'e uymuyorsa kitleyi yeniden çıkarın ya da değerleri düzeltin.
    </p>

    <div
      v-if="error"
      class="error"
      data-test="segment-error"
    >
      <ErrorBanner
        :error="error"
        :retry="retryable.has(error.code)"
        @retry="retry"
        @reload="retry"
        @expired="error = null"
      />
      <p
        v-if="reason"
        class="reason"
        data-test="model-reason"
      >
        <span class="who">Modelin açıklaması:</span> <span data-test="uninterpretable-reason">{{ reason }}</span>
      </p>
      <div v-if="error.code === 'SEGMENT_UNINTERPRETABLE'">
        <button
          type="button"
          :disabled="props.busy"
          data-test="edit-brief-from-error"
          @click="emit('editBrief')"
        >
          Brief'i düzenle
        </button>
      </div>
    </div>

    <template v-if="segment">
      <template v-if="!editing">
        <RuleList
          :rule="segment.rule"
          :cities="meta.meta?.cities ?? []"
        />
        <p
          class="help"
          data-test="provenance"
        >
          <template v-if="segment.source === 'human'">
            Değerler elle düzeltildi.
          </template>
          <template v-else-if="segment.llm">
            {{ segment.llm.attempts > 1 ? `${segment.llm.attempts} denemede üretildi.` : 'İlk denemede üretildi.' }}
            <template v-if="segment.llm.fallback_used">
              Yanıtı yedek model verdi.
            </template>
          </template>
        </p>
      </template>
      <SegmentValueForm
        v-else
        ref="form"
        :key="segment.id"
        :rule="segment.rule"
        :cities="meta.meta?.cities ?? []"
        :disabled="disabled"
        @submit="saveValues"
        @cancel="cancelEdit"
      />
      <SegmentWarnings :warnings="segment.warnings" />
      <p
        v-if="suggestion"
        class="hint"
        data-test="channel-hint"
      >
        Brief {{ suggestion.map((c) => channelLabels[c]).join(' ve ') }} kanalını istiyor.
        <button
          type="button"
          :disabled="disabled"
          @click="emit('applyChannels', suggestion)"
        >
          Öneriyi uygula
        </button>
      </p>
      <AudienceCounts
        :counts="segment.counts"
        :channels="store.detail?.channels ?? []"
      />
    </template>
  </section>
</template>

<style scoped>
.stale {
  margin: 0;
  padding: 0.55rem 0.75rem;
  border-radius: 8px;
  background: var(--warn-soft);
  border: 1px solid var(--warn-line);
  font-size: 0.9rem;
}
.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.8rem;
  align-items: center;
}
.muted {
  color: var(--muted);
  margin: 0;
}
.empty {
  display: grid;
  gap: 0.7rem;
}
.error {
  display: grid;
  gap: 0.6rem;
}
.reason {
  margin: 0;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  font-size: 0.9rem;
  padding: 0.55rem 0.75rem;
  border-left: 3px solid var(--line-strong);
  background: var(--sunken);
  border-radius: 0 6px 6px 0;
}
.who {
  font-weight: 600;
}
.hint {
  margin: 0;
}
</style>
