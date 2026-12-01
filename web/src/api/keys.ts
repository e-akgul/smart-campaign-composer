// Idempotency-Keys (D13, D32). A user action keeps one key until it
// succeeds: a retry after a lost answer repeats the same request and gets the
// server's first answer instead of acting twice (R39b). The action string
// names everything that makes it the same request (campaign, version, last
// change, body), so a new request never reuses an old key. This module is the
// only place keys are made (ESLint: no-restricted-imports).
import { newIdempotencyKey } from './client'

export interface ActionKeys {
  /** The key of this action: the same until done() is called. */
  key(action: string): string
  /** The action succeeded: its next run is a new request. */
  done(action: string): void
}

export function createActionKeys(): ActionKeys {
  const kept = new Map<string, string>()
  return {
    key(action) {
      let k = kept.get(action)
      if (!k) {
        k = newIdempotencyKey()
        kept.set(action, k)
      }
      return k
    },
    done(action) {
      kept.delete(action)
    },
  }
}

/** A key for a request that is never repeated with the same key: a model stream (a retry starts a new run). */
export function freshKey(): string {
  return newIdempotencyKey()
}
