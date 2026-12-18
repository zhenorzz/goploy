<template>
  <el-dialog
    v-model="dialogVisible"
    :title="$t('deployPage.fileCompare')"
    :fullscreen="appStore.isMobile"
    :close-on-click-modal="false"
  >
    <div class="compare-bar">
      <el-input
        v-model.trim="filePath"
        style="flex: 1"
        @change="handlePathChange"
        @keyup.enter="handleCompare"
      >
        <template #prepend>{$project_path}/</template>
        <template #append>
          <el-button
            type="primary"
            :icon="FolderOpened"
            @click="handleSelectPath(filePath)"
          />
        </template>
      </el-input>
      <el-button type="primary" @click="handleCompare">
        {{ $t('deployPage.compare') }}
      </el-button>
    </div>
    <el-table
      v-loading="tableLoading"
      border
      stripe
      highlight-current-row
      max-height="447px"
      style="margin-top: 10px; width: 100%"
      :data="tableData"
    >
      <el-table-column :label="$t('server')">
        <template #default="scope"> {{ scope.row.serverName }} </template>
      </el-table-column>
      <el-table-column
        prop="status"
        :label="$t('state')"
        width="200"
        show-overflow-tooltip
      />
      <el-table-column
        prop="operation"
        :label="$t('op')"
        width="80"
        align="center"
        :fixed="appStore.isMobile ? false : 'right'"
      >
        <template #default="scope">
          <el-button
            v-if="scope.row.isModified"
            type="primary"
            @click="handleDiff(scope.row)"
          >
            diff
          </el-button>
        </template>
      </el-table-column>
    </el-table>
    <template #footer>
      <el-button @click="dialogVisible = false">
        {{ $t('cancel') }}
      </el-button>
    </template>
  </el-dialog>
  <el-dialog
    v-model="fileVisible"
    :title="$t('file')"
    :fullscreen="appStore.isMobile"
  >
    <div class="file-picker-bar">
      <el-button
        size="small"
        :disabled="pickerDir === '/'"
        :icon="Top"
        @click="handleParentPath"
      >
        {{ $t('deployPage.parentDir') }}
      </el-button>
      <span class="file-picker-path">{{ pickerDir }}</span>
    </div>
    <el-table
      v-loading="fileLoading"
      border
      stripe
      highlight-current-row
      :data="fileList"
      style="width: 100%"
      :max-height="460"
    >
      <el-table-column prop="name" :label="$t('name')" min-width="100">
        <template #default="scope">
          <el-icon v-if="scope.row.isDir" style="vertical-align: middle">
            <folder-opened />
          </el-icon>
          {{ scope.row.name }}
        </template>
      </el-table-column>
      <el-table-column prop="size" :label="$t('size')" width="100">
        <template #default="scope">
          {{ humanSize(scope.row.size) }}
        </template>
      </el-table-column>
      <el-table-column prop="mode" :label="$t('deployPage.mode')" width="100" />
      <el-table-column
        prop="modTime"
        :label="$t('modifiedTime')"
        width="160"
        align="center"
      />
      <el-table-column
        prop="operation"
        :label="$t('op')"
        width="100"
        align="center"
        :fixed="appStore.isMobile ? false : 'right'"
      >
        <template #default="scope">
          <template v-if="scope.row.uploading">
            <el-icon><loading /></el-icon>
          </template>
          <template v-else>
            <el-button
              v-if="scope.row.isDir"
              style="margin-right: 10px"
              link
              :icon="Right"
              @click="handleSelectPath(pickerDir + scope.row.name + '/')"
            />
            <el-button
              v-else
              style="margin-right: 10px"
              link
              :icon="Check"
              @click="handleSelectFile(pickerDir + scope.row.name)"
            />
          </template>
        </template>
      </el-table-column>
    </el-table>
    <template #footer>
      <el-button @click="fileVisible = false">
        {{ $t('cancel') }}
      </el-button>
    </template>
  </el-dialog>
  <el-dialog
    v-model="fileDiffVisible"
    :title="$t('deployPage.fileCompare')"
    :fullscreen="appStore.isMobile"
  >
    <div class="file-content">
      <div v-loading="diffLoading">
        <div
          v-for="(item, index) in changeLines"
          :key="index"
          class="file-line"
          :class="{
            'is-added': item.type === '+',
            'is-removed': item.type === '-',
          }"
        >
          <div class="file-line-number">
            {{ item.lineNumber }}
          </div>
          <div class="file-line-type">
            {{ item.type }}
          </div>
          <div class="file-line-text">
            {{ item.text }}
          </div>
        </div>
      </div>
    </div>
    <template #footer>
      <el-button @click="fileDiffVisible = false">
        {{ $t('cancel') }}
      </el-button>
    </template>
  </el-dialog>
</template>

<script lang="ts" setup>
import {
  FolderOpened,
  Check,
  Right,
  Loading,
  Top,
} from '@element-plus/icons-vue'
import { diffLines } from 'diff'
import path from 'path-browserify'
import { FileCompare, FileDiff } from '@/api/deploy'
import { ReposFileList, ProjectData } from '@/api/project'
import { humanSize } from '@/utils'
import { ref, watch } from 'vue'
import { useAppStore } from '@/store/modules/app'
import { useI18n } from 'vue-i18n'
const { t } = useI18n()
const appStore = useAppStore()
const dialogVisible = defineModel<boolean>({ default: false })
const props = defineProps<{
  projectRow: ProjectData
}>()
const filePath = ref('')
const pickerDir = ref('/')
const handlePathChange = () => {
  filePath.value = path
    .normalize(filePath.value)
    .split('/')
    .filter((dir) => dir !== '..')
    .join('/')
}
const fileVisible = ref(false)
const fileLoading = ref(false)
const fileList = ref([])

watch(dialogVisible, (val) => {
  if (val === true) {
    filePath.value = ''
    pickerDir.value = '/'
    tableData.value = []
    fileList.value = []
  }
})

const handleSelectPath = (_path: string) => {
  fileVisible.value = true
  fileLoading.value = true
  _path = _path ? path.normalize(_path) : '/'
  if (!_path.startsWith('/')) {
    _path = '/' + _path
  }
  if (!_path.endsWith('/')) {
    _path = path.normalize(path.dirname(_path) + '/')
  }
  pickerDir.value = _path
  new ReposFileList({
    id: props.projectRow.id,
    path: _path,
  })
    .request()
    .then((response) => {
      fileList.value = response.data
    })
    .finally(() => {
      fileLoading.value = false
    })
}

const handleParentPath = () => {
  const parent = path.resolve(pickerDir.value, '..')
  handleSelectPath(parent.endsWith('/') ? parent : parent + '/')
}

const handleSelectFile = (_path: string) => {
  filePath.value = _path.replace(/^\/+/, '')
  fileVisible.value = false
  handleCompare()
}

const tableLoading = ref(false)
const tableData = ref([])
const handleCompare = () => {
  if (filePath.value === '') {
    ElMessage.warning(t('deployPage.filePathEmpty'))
    return
  }
  tableLoading.value = true
  new FileCompare({
    projectId: props.projectRow.id,
    filePath: filePath.value,
  })
    .request()
    .then((response) => {
      tableData.value = response.data
    })
    .finally(() => {
      tableLoading.value = false
    })
}

const fileDiffVisible = ref(false)
const diffLoading = ref(false)
const changeLines = ref(
  [] as { text: string; lineNumber: string; type: string }[]
)
const handleDiff = (data: { serverId: number }) => {
  fileDiffVisible.value = true
  changeLines.value = []
  diffLoading.value = true
  new FileDiff({
    projectId: props.projectRow.id,
    serverId: data.serverId,
    filePath: filePath.value,
  })
    .request()
    .then((response) => {
      let lineNumber = 0
      diffLines(response.data.srcText, response.data.distText).forEach(
        (item) => {
          const strArr = item.value?.split('\n').filter((item) => item) || []
          const type = (item.added && '+') || (item.removed && '-') || ''
          strArr.forEach((text) => {
            const thisLineNumber = !item.removed ? ++lineNumber : ''
            changeLines.value.push({
              text,
              type,
              lineNumber: thisLineNumber.toString(),
            })
          })
        }
      )
    })
    .finally(() => {
      diffLoading.value = false
    })
}
</script>

<style lang="scss" scoped>
@use '@/styles/mixin.scss' as *;
.compare-bar {
  display: flex;
  align-items: center;
  gap: 8px;
}

.file-picker-bar {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 10px;
}

.file-picker-path {
  font-family: Consolas, Menlo, Monaco, monospace;
  font-size: 13px;
  color: var(--el-text-color-secondary);
}

.file {
  &-content {
    height: 470px;
    overflow-y: auto;
    font-family: Consolas, Menlo, Monaco, monospace;
    @include scrollBar();
  }
  &-line {
    display: flex;
    flex-direction: row;
    font-size: 12px;
    line-height: 20px;
    &.is-added {
      background-color: rgba(46, 160, 67, 0.14);
      .file-line-number {
        background-color: rgba(46, 160, 67, 0.24);
      }
    }
    &.is-removed {
      background-color: rgba(248, 81, 73, 0.14);
      .file-line-number {
        background-color: rgba(248, 81, 73, 0.24);
      }
    }
  }
  &-line-number {
    width: 50px;
    flex-shrink: 0;
    text-align: right;
    padding-right: 10px;
    padding-left: 10px;
    color: var(--el-text-color-secondary);
    user-select: none;
  }
  &-line-type {
    width: 22px;
    flex-shrink: 0;
    text-align: center;
    user-select: none;
  }
  &-line-text {
    flex: 1;
    white-space: pre-wrap;
    word-break: break-all;
  }
}
</style>
