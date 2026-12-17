// eslint.config.js: ESLint 9 flat config 基线
// 仅启用 eslint-plugin-vue 的 essential 基础规则，用于输出存量问题基线；
// 暂不接入 `npm run check`，待存量清理后再作为门禁。
import pluginVue from 'eslint-plugin-vue'
import globals from 'globals'

export default [
  {
    ignores: ['dist/**', 'node_modules/**', 'wailsjs/**', 'public/**'],
  },
  ...pluginVue.configs['flat/essential'],
  {
    files: ['**/*.{js,mjs,cjs,vue}'],
    languageOptions: {
      ecmaVersion: 'latest',
      sourceType: 'module',
      globals: {
        ...globals.browser,
        ...globals.node,
      },
    },
  },
]
