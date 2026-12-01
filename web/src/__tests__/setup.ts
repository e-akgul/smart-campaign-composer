import { beforeEach, expect } from 'vitest'

// D32: every test asserts something; one that finds nothing to check (an
// empty findAll, a branch never taken) fails instead of passing.
beforeEach(() => {
  expect.hasAssertions()
})
