// @vitest-environment node
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

import { describe, expect, it } from 'vitest'

// Turkish letters (ş, ğ, ı, İ) must come from the same face as the text
// around them: a system without them in its UI font would draw them from a
// fallback and they would look heavier. The app bundles Inter with its
// latin-ext subset and puts it first (D29).
describe('the bundled font', () => {
  it('is loaded with the latin-ext subset and comes first in the stack', () => {
    const main = readFileSync(resolve(process.cwd(), 'src/main.ts'), 'utf8')
    for (const w of ['400', '500', '600', '700']) {
      expect(main).toContain(`@fontsource/inter/latin-ext-${w}.css`)
      expect(main).toContain(`@fontsource/inter/latin-${w}.css`)
    }
    const css = readFileSync(resolve(process.cwd(), 'src/styles/base.css'), 'utf8')
    expect(css).toMatch(/--font:\s*'Inter',/)
  })
})
