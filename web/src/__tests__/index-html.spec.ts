// @vitest-environment node
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

import { describe, expect, it } from 'vitest'

describe('index.html', () => {
  it('declares Turkish as the document language', () => {
    // Vitest runs from the web/ directory.
    const html = readFileSync(resolve(process.cwd(), 'index.html'), 'utf8')
    expect(html).toMatch(/<html lang="tr">/)
  })
})
