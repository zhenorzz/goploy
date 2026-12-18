import js from '@eslint/js'
import ts from '@typescript-eslint/eslint-plugin'
import tsParser from '@typescript-eslint/parser'
import prettier from 'eslint-config-prettier/flat'
import vue from 'eslint-plugin-vue'
import vueParser from 'vue-eslint-parser'
import globals from 'globals'
import { defineConfig } from 'eslint/config'

export default defineConfig(
  {
    files: ['src/**/*.{ts,tsx,vue}', 'vite.config.ts'],
    extends: [js.configs.recommended, ts.configs['flat/recommended']],
    rules: { '@typescript-eslint/no-explicit-any': 'off' },
  },
  {
    files: ['src/**/*.{ts,tsx,vue}'],
    languageOptions: {
      globals: {
        ...globals.browser,
        ElLoading: 'readonly',
        ElMessage: 'readonly',
        ElMessageBox: 'readonly',
      },
    },
  },
  {
    files: ['src/**/*.vue'],
    extends: [vue.configs['flat/recommended']],
    languageOptions: {
      parser: vueParser,
      parserOptions: { parser: tsParser },
    },
    rules: { 'vue/multi-word-component-names': 'off' },
  },
  {
    files: ['vite.config.ts'],
    languageOptions: { globals: globals.node },
  },
  prettier
)
