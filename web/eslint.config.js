import { defineConfigWithVueTs, vueTsConfigs } from '@vue/eslint-config-typescript'
import pluginVue from 'eslint-plugin-vue'

export default defineConfigWithVueTs(
  { ignores: ['dist/**', 'coverage/**', 'node_modules/**'] },
  pluginVue.configs['flat/recommended'],
  vueTsConfigs.recommended,
  {
    rules: {
      // LLM output and recipient data are always rendered as text (R30b).
      'vue/no-v-html': 'error',
      'vue/multi-word-component-names': ['error', { ignores: ['App'] }],
      // The standard case rules are not Turkish: "İ".toLowerCase() is "i" plus
      // a combining dot (two code points). Casing and matching live in the
      // backend (internal/textx); the UI never changes case (CLAUDE.md).
      // String.prototype.trim strips a different white-space set than Go's
      // strings.TrimSpace; trimSpace (src/text/count) matches the backend.
      'no-restricted-properties': [
        'error',
        { property: 'toLowerCase', message: 'Not Turkish-safe; see CLAUDE.md (Büyük/küçük harf).' },
        { property: 'toUpperCase', message: 'Not Turkish-safe; see CLAUDE.md (Büyük/küçük harf).' },
        { property: 'trim', message: 'Use trimSpace from src/text/count: the same white-space set as the backend.' },
        { property: 'trimStart', message: 'Use trimSpace from src/text/count: the same white-space set as the backend.' },
        { property: 'trimEnd', message: 'Use trimSpace from src/text/count: the same white-space set as the backend.' },
      ],
      // D32: Idempotency-Keys are made only in src/api/keys.ts (one key per
      // user action, kept until it succeeds).
      'no-restricted-imports': [
        'error',
        {
          paths: ['../api/client', './client', '../../api/client'].map((name) => ({
            name,
            importNames: ['newIdempotencyKey'],
            message: 'Make Idempotency-Keys with src/api/keys.ts (createActionKeys, freshKey).',
          })),
        },
      ],
    },
  },
  {
    files: ['src/api/keys.ts', 'src/__tests__/**'],
    rules: { 'no-restricted-imports': 'off' },
  },
)
