<template>
  <el-row v-show="modelValue === 'json'" style="width: 100%">
    <el-row class="json-helper" justify="space-between" align="middle">
      <el-row>
        <el-button type="primary" text @click="switchJSONView">
          <svg-icon icon-class="switch" /> JSON Pretty
        </el-button>
        <el-button
          v-show="json.view === 'pretty'"
          type="primary"
          text
          @click="expandAll"
        >
          {{ $t('JSONPage.expandAll') }}
        </el-button>
        <el-button
          v-show="json.view === 'pretty'"
          type="primary"
          text
          @click="collapseAll"
        >
          {{ $t('JSONPage.collapseAll') }}
        </el-button>
        <el-button
          v-show="json.view === 'pretty'"
          type="primary"
          text
          @click="unmarkAll"
        >
          {{ $t('JSONPage.unmarkAll') }}
        </el-button>
      </el-row>
      <el-row>
        <el-tooltip class="item" effect="dark" placement="bottom-end">
          <el-button type="primary" text :icon="QuestionFilled" />
          <template #content>
            <span style="white-space: pre-line">
              {{ $t('JSONPage.tips') }}
            </span>
          </template>
        </el-tooltip>
      </el-row>
    </el-row>
    <el-input
      v-show="json.view === 'raw'"
      v-model="json.input"
      style="width: 100%"
      :autosize="{ minRows: 25, maxRows: 25 }"
      type="textarea"
      class="json-string-input"
      :placeholder="$t('toolbox.jsonString')"
      @input="handleInput"
      @paste="onPaste"
    />
    <div
      v-show="json.view === 'pretty'"
      ref="jsonPrettyString"
      class="json-pretty-string"
    />
  </el-row>
</template>

<script lang="ts" setup>
import '@/components/JSONTree/index.css'
import { jsonTree } from '@/components/JSONTree'
import { QuestionFilled } from '@element-plus/icons-vue'
import { ref, reactive, shallowRef } from 'vue'
defineProps({
  modelValue: {
    type: String,
    default: '',
  },
})
const json = reactive({
  view: 'raw',
  input: '',
})
const tree = shallowRef<ReturnType<typeof jsonTree.create>>()
const jsonPrettyString = ref<HTMLElement>()
const handleInput = () => {
  if (!jsonPrettyString.value) return
  const text = json.input
  jsonPrettyString.value.innerText = ''
  try {
    const data = JSON.parse(text)
    tree.value = jsonTree.create(data, jsonPrettyString.value)
    tree.value.expand()
  } catch (error) {
    tree.value = undefined
    jsonPrettyString.value.innerText =
      error instanceof Error ? error.message : String(error)
  }
}
const onPaste = (e: ClipboardEvent) => {
  json.view = 'pretty'
  const clip = e.clipboardData ? e.clipboardData.getData('Text') : ''
  json.input = clip
  handleInput()
  return true
}

const switchJSONView = () => {
  if (json.view === 'raw') {
    json.view = 'pretty'
  } else {
    json.view = 'raw'
  }
}
const expandAll = () => {
  tree.value?.expand()
}

const collapseAll = () => {
  tree.value?.collapse()
}

const unmarkAll = () => {
  tree.value?.unmarkAll()
}
</script>
<style lang="scss" scoped>
.json-helper {
  padding: 0 10px;
  height: 35px;
  width: 100%;
}
</style>
