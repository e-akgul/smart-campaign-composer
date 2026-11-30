// The live status of a send (D7, R20d): an EventSource on /events. After any
// error the source is closed and opened again with a backoff of 0.5, 1, then
// at most 2 s: the browser's own reconnect stops for good on a proxy's 502.
// A new stream numbers its snapshots from the start, so the last sequence
// seen is forgotten on every reconnect.
import type { Snapshot } from './types'

export type LiveState = 'live' | 'reconnecting'

const firstDelay = 500
const maxDelay = 2000

export function watchCampaign(
  id: string,
  onSnapshot: (s: Snapshot) => void,
  onState: (s: LiveState) => void,
  open: (url: string) => EventSource = (url) => new EventSource(url),
): () => void {
  let source: EventSource | null = null
  let timer: ReturnType<typeof setTimeout> | undefined
  let delay = firstDelay
  let stopped = false

  function connect() {
    let lastSeq = -1
    const s = open(`/api/campaigns/${encodeURIComponent(id)}/events`)
    source = s
    s.addEventListener('snapshot', (e) => {
      const snap = JSON.parse((e as MessageEvent<string>).data) as Snapshot
      if (snap.seq <= lastSeq) return
      lastSeq = snap.seq
      delay = firstDelay
      onState('live')
      onSnapshot(snap)
    })
    s.onerror = () => {
      s.close()
      if (stopped || source !== s) return
      onState('reconnecting')
      timer = setTimeout(connect, delay)
      delay = Math.min(delay * 2, maxDelay)
    }
  }

  connect()
  return () => {
    stopped = true
    if (timer !== undefined) clearTimeout(timer)
    source?.close()
  }
}
