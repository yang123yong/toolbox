// eslint.config.js: ESLint 9 flat config 基线
// 仅启用 eslint-plugin-vue 的 essential 基础规则；`npm run check` 已接入 lint 门禁。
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
    rules: {
      // 桌宠根组件沿用既有短名 Pet，不再强制多单词组件名
      'vue/multi-word-component-names': ['error', { ignores: ['Pet'] }],
      // 项目大量通过 prop 传递共享的 reactive 状态对象（如各工具弹窗状态、tab 对象），
      // 子组件直接修改其嵌套字段是既有约定；这里只拦截对 prop 本身的重新赋值。
      'vue/no-mutating-props': ['error', { shallowOnly: true }],
    },
  },
]
