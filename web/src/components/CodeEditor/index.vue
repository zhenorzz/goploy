<template>
  <Teleport to="body" :disabled="!isFullscreen">
    <div
      v-if="isFullscreen"
      class="code-editor-backdrop"
      @click="isFullscreen = false"
    />
    <div
      class="code-editor-shell"
      :class="{
        'is-dark': isDark,
        'is-fullscreen': isFullscreen,
        'is-fill': fillHeight && !isFullscreen,
      }"
    >
      <div class="code-editor-header">
        <div class="code-editor-header-left">
          <el-select
            v-if="modeOptions.length > 0"
            v-model="scriptMode"
            size="small"
            class="code-editor-mode-select"
            :placeholder="modePlaceholder"
            @change="handleModeChange"
          >
            <el-option
              v-for="item in modeOptions"
              :key="item.value"
              :label="item.label"
              :value="item.value"
            />
          </el-select>
          <span v-else class="code-editor-lang-badge">
            {{ displayLangLabel }}
          </span>
        </div>

        <div class="code-editor-header-right">
          <el-popover
            v-if="variables.length > 0"
            ref="varPopoverRef"
            placement="bottom-end"
            :width="420"
            trigger="click"
            popper-class="code-editor-var-popper"
            @show="varPopoverVisible = true"
            @hide="varPopoverVisible = false"
          >
            <div class="var-panel">
              <div class="var-panel-head">
                <span class="var-panel-title">
                  {{ $t('projectPage.predefinedVar') }}
                </span>
                <span class="var-panel-hint">
                  {{ $t('codeEditor.clickToInsert') }}
                </span>
              </div>
              <el-input
                v-if="variables.length > 6"
                v-model="varKeyword"
                size="small"
                clearable
                :prefix-icon="Search"
                :placeholder="$t('codeEditor.filterVar')"
                class="var-panel-search"
              />
              <div class="var-panel-list">
                <button
                  v-for="item in filteredVariables"
                  :key="item.name"
                  type="button"
                  class="var-item"
                  @click="insertVariable(item.name)"
                >
                  <code class="var-item-name">{{ item.name }}</code>
                  <span
                    v-if="item.value"
                    class="var-item-val"
                    :title="item.value"
                  >
                    {{ item.value }}
                  </span>
                </button>
                <div v-if="filteredVariables.length === 0" class="var-empty">
                  {{ $t('codeEditor.noMatchingVar') }}
                </div>
              </div>
            </div>
            <template #reference>
              <button
                type="button"
                class="code-editor-tool-btn is-labeled"
                :class="{ 'is-active': varPopoverVisible }"
              >
                <span class="code-editor-tool-btn-mono">${}</span>
                <span>{{ $t('projectPage.predefinedVar') }}</span>
              </button>
            </template>
          </el-popover>

          <el-tooltip
            :content="$t('codeEditor.wordWrap')"
            placement="top"
            :show-after="300"
          >
            <button
              type="button"
              class="code-editor-tool-btn"
              :class="{ 'is-active': isWrap }"
              @click="toggleWrap"
            >
              <svg
                class="code-editor-svg-icon"
                viewBox="0 0 16 16"
                fill="none"
                stroke="currentColor"
                stroke-width="1.5"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <path d="M2 4h12" />
                <path d="M2 8h9.5a2 2 0 1 1 0 4H9" />
                <path d="M10.5 10.5L9 12l1.5 1.5" />
                <path d="M2 12h4" />
              </svg>
            </button>
          </el-tooltip>

          <el-tooltip
            :content="copied ? $t('codeEditor.copied') : $t('copy')"
            placement="top"
            :show-after="300"
          >
            <button
              type="button"
              class="code-editor-tool-btn"
              :class="{ 'is-success': copied }"
              :disabled="!editorValue"
              @click="handleCopy"
            >
              <el-icon :size="14">
                <Check v-if="copied" />
                <DocumentCopy v-else />
              </el-icon>
            </button>
          </el-tooltip>

          <el-tooltip
            :content="
              isFullscreen
                ? $t('codeEditor.exitFullscreen')
                : $t('codeEditor.fullscreen')
            "
            placement="top"
            :show-after="300"
          >
            <button
              type="button"
              class="code-editor-tool-btn"
              :class="{ 'is-active': isFullscreen }"
              @click="toggleFullscreen"
            >
              <el-icon :size="14">
                <Close v-if="isFullscreen" />
                <FullScreen v-else />
              </el-icon>
            </button>
          </el-tooltip>
        </div>
      </div>

      <div class="code-editor-body" :style="editorBodyStyle">
        <VAceEditor
          v-model:value="editorValue"
          :lang="activeLang"
          :theme="isDark ? 'one_dark' : 'github'"
          :placeholder="placeholder"
          :readonly="readonly"
          :print-margin="false"
          :options="aceOptions"
          style="height: 100%; width: 100%"
          @init="handleEditorInit"
        />
      </div>
    </div>
  </Teleport>
</template>

<script lang="ts" setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useDark } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { VAceEditor } from 'vue3-ace-editor'
import type { Ace } from 'ace-builds'
import type { ElPopover } from 'element-plus'
import {
  Check,
  Close,
  DocumentCopy,
  FullScreen,
  Search,
} from '@element-plus/icons-vue'
import { copy } from '@/utils'
import { ensureAceMode, type EditorVariable } from './ace'

defineOptions({ name: 'CodeEditor' })

export type { EditorVariable }

export interface ScriptModeOption {
  label: string
  value: string
  lang: string
}

const modelValue = defineModel<string>({ default: '' })
const scriptMode = defineModel<string>('mode', { default: '' })

const props = withDefaults(
  defineProps<{
    lang?: string
    langLabel?: string
    modeOptions?: ScriptModeOption[]
    modePlaceholder?: string
    variables?: EditorVariable[]
    placeholder?: string
    readonly?: boolean
    height?: string
    fillHeight?: boolean
    newLineMode?: 'unix' | 'windows' | 'auto'
    defaultWrap?: boolean
    enableSnippets?: boolean
  }>(),
  {
    lang: 'sh',
    langLabel: '',
    modeOptions: () => [],
    modePlaceholder: '',
    variables: () => [],
    placeholder: '',
    readonly: false,
    height: '400px',
    fillHeight: false,
    newLineMode: 'unix',
    defaultWrap: true,
    enableSnippets: false,
  }
)

const emit = defineEmits<{
  'mode-change': [mode: string]
}>()

const { t } = useI18n()
const isDark = useDark()

let editorInstance: Ace.Editor | null = null
let copyTimer: ReturnType<typeof setTimeout> | null = null

const activeLang = ref('text')
const isWrap = ref(props.defaultWrap)
const isFullscreen = ref(false)
const copied = ref(false)
const varPopoverRef = ref<InstanceType<typeof ElPopover>>()
const varPopoverVisible = ref(false)
const varKeyword = ref('')

const editorValue = computed({
  get: () => modelValue.value ?? '',
  set: (val: string) => {
    modelValue.value = val
  },
})

const displayLangLabel = computed(() => {
  if (props.langLabel) return props.langLabel
  return (props.lang || 'text').toLowerCase()
})

const editorBodyStyle = computed(() => {
  if (isFullscreen.value || props.fillHeight) {
    return { flex: '1', minHeight: '0' }
  }
  return { height: props.height }
})

const aceOptions = computed<Partial<Ace.EditorOptions>>(() => ({
  fontSize: 13,
  tabSize: 2,
  useSoftTabs: true,
  showPrintMargin: false,
  highlightActiveLine: true,
  enableBasicAutocompletion: true,
  enableLiveAutocompletion: true,
  enableSnippets: props.enableSnippets,
  newLineMode: props.newLineMode,
}))

const filteredVariables = computed(() => {
  const kw = varKeyword.value.trim().toLowerCase()
  if (!kw) return props.variables
  return props.variables.filter(
    (item) =>
      item.name.toLowerCase().includes(kw) ||
      (item.value && item.value.toLowerCase().includes(kw))
  )
})

let modeRequestId = 0
async function syncLang(targetLang: string) {
  const reqId = ++modeRequestId
  const resolved = await ensureAceMode(targetLang)
  if (reqId === modeRequestId) {
    activeLang.value = resolved
  }
}

watch(
  () => props.lang,
  (val) => {
    syncLang(val)
  },
  { immediate: true }
)

watch(
  () => props.newLineMode,
  (val) => {
    editorInstance?.session.setOption('newLineMode', val)
  }
)

function handleEditorInit(editor: Ace.Editor) {
  editorInstance = editor
  editor.renderer.setScrollMargin(10, 10, 0, 0)
  editor.session.setUseWrapMode(isWrap.value)

  const variableCompleter: Ace.Completer = {
    identifierRegexps: [/[a-zA-Z0-9_${}]/],
    getCompletions(_ed, _session, _pos, prefix, callback) {
      if (!props.variables.length) {
        callback(null, [])
        return
      }
      const lower = prefix.toLowerCase()
      const suggestions = props.variables
        .filter((item) => !lower || item.name.toLowerCase().includes(lower))
        .map((item) => ({
          caption: item.name,
          value: item.name,
          meta: item.value || t('codeEditor.variable'),
          score: 1000,
        }))
      callback(null, suggestions)
    },
  }

  const existing = editor.completers ? [...editor.completers] : []
  editor.completers = [variableCompleter, ...existing]
}

function handleModeChange(mode: string) {
  emit('mode-change', mode)
}

function insertVariable(variableName: string) {
  if (editorInstance) {
    editorInstance.insert(variableName)
    editorInstance.focus()
  } else {
    editorValue.value = `${editorValue.value}${variableName}`
  }
  varPopoverRef.value?.hide()
}

function toggleWrap() {
  isWrap.value = !isWrap.value
  editorInstance?.session.setUseWrapMode(isWrap.value)
}

function toggleFullscreen() {
  varPopoverRef.value?.hide()
  isFullscreen.value = !isFullscreen.value
  nextTick(() => {
    editorInstance?.resize()
    editorInstance?.focus()
  })
}

function handleCopy() {
  const text = editorValue.value
  if (!text) return
  copy(text)
  copied.value = true
  if (copyTimer) clearTimeout(copyTimer)
  copyTimer = setTimeout(() => {
    copied.value = false
  }, 1500)
}

function handleKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && isFullscreen.value) {
    event.stopPropagation()
    isFullscreen.value = false
    nextTick(() => {
      editorInstance?.resize()
    })
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleKeydown, true)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleKeydown, true)
  if (copyTimer) clearTimeout(copyTimer)
  editorInstance = null
})
</script>

<style lang="scss" scoped>
.code-editor-backdrop {
  position: fixed;
  inset: 0;
  z-index: 2999;
  background: rgba(15, 23, 42, 0.45);
  backdrop-filter: blur(2px);
}

.code-editor-shell {
  width: 100%;
  display: flex;
  flex-direction: column;
  border: 1px solid var(--el-border-color);
  border-radius: var(--radius-lg);
  overflow: hidden;
  background: var(--el-bg-color);
  transition: border-color 0.2s ease, box-shadow 0.2s ease;

  &:focus-within {
    border-color: var(--el-color-primary-light-5);
    box-shadow: 0 0 0 2px var(--el-color-primary-light-9);
  }

  &.is-fill {
    flex: 1;
    height: 100%;
    min-height: 0;
  }

  &.is-fullscreen {
    position: fixed;
    inset: 20px;
    z-index: 3000;
    width: auto;
    height: auto;
    box-shadow: 0 20px 50px rgba(0, 0, 0, 0.28);
  }

  &.is-dark {
    .code-editor-header {
      background: #21252b;
      border-bottom-color: rgba(255, 255, 255, 0.08);
    }

    .code-editor-lang-badge {
      background: rgba(255, 255, 255, 0.07);
      color: #abb2bf;
    }

    .code-editor-tool-btn:hover:not(:disabled) {
      background: rgba(255, 255, 255, 0.08);
      color: #e5e7eb;
    }

    .code-editor-tool-btn.is-active {
      background: rgba(64, 158, 255, 0.18);
      color: var(--el-color-primary);
    }
  }
}

.code-editor-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  height: 38px;
  padding: 0 10px;
  flex-shrink: 0;
  background: var(--el-fill-color-lighter);
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.code-editor-header-left,
.code-editor-header-right {
  display: flex;
  align-items: center;
  gap: 4px;
  min-width: 0;
}

.code-editor-mode-select {
  width: 170px;
}

.code-editor-lang-badge {
  display: inline-flex;
  align-items: center;
  height: 22px;
  padding: 0 8px;
  border-radius: var(--radius-sm);
  background: var(--el-fill-color);
  color: var(--el-text-color-secondary);
  font-family: var(--font-mono);
  font-size: 11.5px;
  font-weight: 500;
  line-height: 1;
  max-width: 240px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.code-editor-tool-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  height: 26px;
  min-width: 26px;
  padding: 0 6px;
  border: 1px solid transparent;
  border-radius: var(--radius-sm);
  background: transparent;
  color: var(--el-text-color-secondary);
  font-size: var(--font-size-xs);
  line-height: 1;
  cursor: pointer;
  transition: background-color 0.15s ease, color 0.15s ease,
    border-color 0.15s ease;

  &.is-labeled {
    padding: 0 8px;
  }

  &-mono {
    font-family: var(--font-mono);
    font-size: 11px;
    font-weight: 600;
    opacity: 0.85;
  }

  &:hover:not(:disabled) {
    background: var(--el-fill-color);
    color: var(--el-text-color-primary);
  }

  &.is-active {
    background: var(--el-color-primary-light-9);
    border-color: var(--el-color-primary-light-7);
    color: var(--el-color-primary);
  }

  &.is-success {
    color: var(--el-color-success);
  }

  &:disabled {
    opacity: 0.35;
    cursor: not-allowed;
  }
}

.code-editor-svg-icon {
  width: 14px;
  height: 14px;
  display: block;
}

.code-editor-body {
  width: 100%;
  position: relative;

  :deep(.ace_editor) {
    font-family: var(--font-mono);
    line-height: 1.65;
  }

  :deep(.ace-github .ace_gutter) {
    background: #f8fafc;
    color: #94a3b8;
    border-right: 1px solid var(--el-border-color-extra-light);
  }

  :deep(.ace-github .ace_gutter-active-line) {
    background: #eff6ff;
    color: #475569;
  }

  :deep(.ace-github .ace_marker-layer .ace_active-line) {
    background: rgba(64, 158, 255, 0.06);
  }

  :deep(.ace-one-dark .ace_gutter) {
    border-right: 1px solid rgba(255, 255, 255, 0.06);
  }

  :deep(.ace_placeholder) {
    font-family: inherit;
    font-style: normal;
    padding: 0 6px;
    color: var(--el-text-color-placeholder);
  }
}

.var-panel {
  display: flex;
  flex-direction: column;
  gap: 8px;

  &-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  &-title {
    font-size: 13px;
    font-weight: 600;
    color: var(--el-text-color-primary);
  }

  &-hint {
    font-size: 11.5px;
    color: var(--el-text-color-secondary);
  }

  &-list {
    max-height: 280px;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 2px;
    margin: 0 -4px;
    padding: 0 4px;
  }
}

.var-item {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 6px 8px;
  border: none;
  border-radius: var(--radius-md);
  background: transparent;
  text-align: left;
  cursor: pointer;
  transition: background-color 0.15s ease;

  &:hover {
    background: var(--el-color-primary-light-9);

    .var-item-name {
      color: var(--el-color-primary);
    }
  }

  &-name {
    flex-shrink: 0;
    font-family: var(--font-mono);
    font-size: var(--font-size-xs);
    font-weight: 500;
    color: var(--el-text-color-primary);
    background: var(--el-fill-color-light);
    padding: 2px 6px;
    border-radius: var(--radius-sm);
  }

  &-val {
    min-width: 0;
    font-size: var(--font-size-xs);
    color: var(--el-text-color-secondary);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

.var-empty {
  padding: 20px 0;
  text-align: center;
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}
</style>
