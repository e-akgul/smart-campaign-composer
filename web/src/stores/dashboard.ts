// The dashboard's rows: one per channel and the total, all from one snapshot,
// so every row adds up to its total (R20c).
import type { ChannelName, Counters, Snapshot } from '../api/types'

export interface DashboardRow {
  name: string
  total: number
  pending: number
  inFlight: number
  retry: number
  sent: number
  failed: number
  skipped: number
  requestsPerSecond: number
  sentPerSecond: number
}

const channels: ChannelName[] = ['sms', 'email']

function row(name: string, c: Counters, requestsPerSecond: number, sentPerSecond: number): DashboardRow {
  return {
    name,
    total: c.total,
    pending: c.pending,
    inFlight: c.in_flight,
    retry: c.retry,
    sent: c.sent,
    failed: c.failed,
    skipped: c.skipped,
    requestsPerSecond,
    sentPerSecond,
  }
}

export function dashboardRows(s: Snapshot): DashboardRow[] {
  const rows: DashboardRow[] = []
  let requests = 0
  let sent = 0
  for (const name of channels) {
    const c = s.channels[name]
    if (!c) continue
    rows.push(row(name, c, c.requests_per_s, c.sent_per_s))
    requests += c.requests_per_s
    sent += c.sent_per_s
  }
  rows.push(row('total', s.totals, requests, sent))
  return rows
}
