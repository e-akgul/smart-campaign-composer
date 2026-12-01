<script setup lang="ts">
import { computed, getCurrentInstance, onBeforeUnmount, ref, watch } from 'vue'

import type { ApiError } from '../api/client'
import { errorMessage, fieldMessageAt } from '../i18n/errors'

// reload: the campaign changed elsewhere (a 409): the way out is to load it
// as it is now, not to repeat the request (audit, group 2).
const props = withDefaults(defineProps<{ error: ApiError | null; retry?: boolean; reload?: boolean }>(), { retry: false, reload: false })
// expired: the wait of a RATE_LIMITED error is over; the parent drops the
// error, and with it the box around this banner.
const emit = defineEmits<{ retry: []; expired: []; reload: [] }>()

// RATE_LIMITED carries the wait in seconds (R36g). It is counted down on the
// screen, and the message goes away when the wait is over: a fixed "4 sn
// sonra" would soon be untrue. No retry is offered meanwhile; it would only be
// refused again.
const left = ref<number | null>(null)
const first = ref<number | null>(null)
let tick: ReturnType<typeof setInterval> | undefined
function stop() {
  if (tick !== undefined) clearInterval(tick)
  tick = undefined
}
watch(
  () => props.error,
  (e) => {
    stop()
    const wait = e?.code === 'RATE_LIMITED' ? Number(e.params.retry_after) : NaN
    left.value = Number.isFinite(wait) && wait > 0 ? Math.ceil(wait) : null
    first.value = left.value
    if (left.value === null) return
    tick = setInterval(() => {
      if (left.value !== null && left.value > 0) left.value -= 1
      if (left.value === 0) {
        stop()
        emit('expired')
      }
    }, 1000)
  },
  { immediate: true },
)
onBeforeUnmount(stop)

const counting = computed(() => left.value !== null)
// D32: a version conflict is never retried as it was (it would only conflict
// again); where the parent listens for reload, the way out is offered even if
// it did not ask for it.
const listensForReload = Boolean(getCurrentInstance()?.vnode.props?.onReload)
const conflict = computed(() => props.error?.code === 'VERSION_CONFLICT')
const offerRetry = computed(() => props.retry && !counting.value && !conflict.value)
const offerReload = computed(() => props.reload || (conflict.value && listensForReload))
const shown = computed(() => props.error !== null && left.value !== 0)
const textWith = (wait: number | null) => {
  if (!props.error) return ''
  const params = wait === null ? props.error.params : { ...props.error.params, retry_after: wait }
  return errorMessage(props.error.code, params)
}
const message = computed(() => textWith(left.value))
// What a screen reader reads: the alert as it first appeared. The ticking
// seconds are only shown; an alert whose text changes is read again.
const spoken = computed(() => textWith(first.value))
</script>

<template>
  <div
    v-if="error && shown"
    class="error"
    role="alert"
    data-test="error"
  >
    <p v-if="counting">
      <span class="visually-hidden">{{ spoken }}</span>
      <span aria-hidden="true">{{ message }}</span>
    </p>
    <p v-else>
      {{ message }}
    </p>
    <ul v-if="error.errors.length">
      <li
        v-for="(f, i) in error.errors"
        :key="i"
      >
        {{ fieldMessageAt(f.path, f.code, f.params) }}
      </li>
    </ul>
    <button
      v-if="offerRetry"
      type="button"
      data-test="retry"
      @click="emit('retry')"
    >
      Tekrar dene
    </button>
    <button
      v-if="offerReload"
      type="button"
      data-test="reload-campaign"
      @click="emit('reload')"
    >
      Güncel hâlini yükle
    </button>
  </div>
</template>

<style scoped>
.error {
  border: 1px solid var(--bad-line);
  background: var(--bad-soft);
  color: var(--bad);
  padding: 0.75rem 1rem;
  border-radius: 6px;
}
.error p {
  margin: 0 0 0.4rem;
}
ul {
  margin: 0 0 0.4rem;
  padding-left: 1.2rem;
}
.visually-hidden {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: -1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
  border: 0;
}
</style>
