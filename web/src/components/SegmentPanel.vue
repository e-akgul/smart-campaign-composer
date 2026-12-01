<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'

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
const emit = defineEmits<{ applyChannels: [channels: ChannelName[]] }>()

const store = useCampaignStore()
const meta = useMetaStore()
const error = ref<ApiError | null>(null)
const editing = ref(false)
const saving = ref(false)
const elapsed = ref(0)
let timer: ReturnType<typeof setInterval> | undefined

const segment = computed(() => store.detail?.segment ?? null)
const elsewhere = computed(() => !store.generating && store.detail?.generation.in_progress === true)
const disabled = computed(() => props.busy || saving.value || store.generating || elsewhere.value)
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

async function generate() {
  error.value = null
  saveFailed.value = false
  elapsed.value = 0
  stopTimer()
  timer = setInterval(() => {
    elapsed.value += 1
  }, 1000)
  try {
    await store.generateSegment()
    editing.value = false
  } catch (e) {
    error.value = toApiError(e)
  } finally {
    stopTimer()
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
    <h2>Kitle</h2>

    <div class="actions">
      <button
        type="button"
        :disabled="disabled"
        data-test="generate-segment"
        @click="generate"
      >
        {{ segment ? 'Kitleyi yeniden çıkar' : 'Kitleyi çıkar' }}
      </button>
      <span
        v-if="store.generating"
        class="muted"
        data-test="generating"
      >
        Kitle çıkarılıyor… {{ elapsed }} sn
      </span>
      <span
        v-else-if="elsewhere"
        class="muted"
        data-test="generating-elsewhere"
      >
        Bu kampanya için başka bir sekmede üretim sürüyor; bitince düğme açılır.
        <button
          type="button"
          data-test="refresh-generation"
          @click="store.refresh()"
        >
          Yenile
        </button>
      </span>
    </div>

    <div
      v-if="error"
      data-test="segment-error"
    >
      <ErrorBanner
        :error="error"
        :retry="retryable.has(error.code)"
        @retry="retry"
        @expired="error = null"
      />
      <p
        v-if="reason"
        class="reason"
        data-test="uninterpretable-reason"
      >
        {{ reason }}
      </p>
    </div>

    <template v-if="segment">
      <template v-if="!editing">
        <RuleList
          :rule="segment.rule"
          :cities="meta.meta?.cities ?? []"
        />
        <p
          class="muted"
          data-test="provenance"
        >
          <template v-if="segment.source === 'human'">
            Değerler elle düzeltildi.
          </template>
          <template v-else-if="segment.llm">
            {{ segment.llm.attempts > 1 ? `${segment.llm.attempts} denemede üretildi.` : 'İlk denemede üretildi.' }}
            <template v-if="segment.llm.fallback_used">
              Yanıtı yedek model verdi ({{ segment.llm.served_model }}).
            </template>
          </template>
        </p>
        <div>
          <button
            type="button"
            :disabled="disabled"
            data-test="edit-values"
            @click="editing = true"
          >
            Değerleri düzelt
          </button>
        </div>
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
    <p
      v-else-if="!store.generating"
      data-test="no-segment"
    >
      Bu kampanyanın kitle kuralı henüz yok. "Kitleyi çıkar" brief'i bir kurala çevirir.
    </p>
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
  gap: 0.8rem;
}
.card h2 {
  margin: 0;
  font-size: 1.1rem;
}
.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.8rem;
  align-items: center;
}
.muted {
  color: #7b8794;
  margin: 0;
}
.reason {
  margin: 0.4rem 0 0;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.hint {
  margin: 0;
}
</style>
