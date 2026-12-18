<template>
  <el-row class="app-container sftp-page">
    <div class="tabs-header">
      <el-scrollbar class="tabs-scrollbar">
        <div class="tabs">
          <div
            v-for="(item, index) in serverList"
            :key="item.uuid"
            class="tabs-item"
            :class="{ 'is-selected': item.uuid === currentUUID }"
            @click="selectTab(item)"
          >
            <span
              class="tabs-item-status"
              :class="`is-${item.status}`"
              :title="$t(`serverPage.${item.status}`)"
            />
            <span class="tabs-item-serial">{{ index + 1 }}</span>
            <span
              class="tabs-item-name"
              :title="`${item.server.name} : ${item.dir || '/'}`"
            >
              {{ item.server.name }} : {{ item.dir || '/' }}
            </span>
            <button
              type="button"
              class="tabs-item-close"
              :title="$t('close')"
              @click.stop="deleteTab(item, index)"
            >
              <el-icon :size="12"><Close /></el-icon>
            </button>
          </div>

          <div class="tabs-plus">
            <el-select
              v-model="serverId"
              style="width: 210px"
              filterable
              clearable
              :placeholder="`+ ${$t('server')}`"
              @change="selectServer"
            >
              <el-option
                v-for="item in serverOption"
                :key="item.id"
                :label="item.label"
                :value="item.id"
              />
            </el-select>
          </div>
        </div>
      </el-scrollbar>

      <div v-if="selectedSFTP" class="tabs-toolbar">
        <el-tooltip :content="$t('serverPage.reconnect')" placement="bottom">
          <button
            type="button"
            class="toolbar-btn"
            :class="{ 'is-warning': selectedSFTP.status === 'disconnected' }"
            @click="reconnectCurrent"
          >
            <el-icon :size="14"><RefreshRight /></el-icon>
          </button>
        </el-tooltip>
      </div>
    </div>

    <div v-if="serverList.length === 0" class="sftp-empty">
      <el-icon :size="36" class="sftp-empty-icon"><FolderOpened /></el-icon>
      <div class="sftp-empty-title">{{ $t('serverPage.sftpEmptyTitle') }}</div>
      <div class="sftp-empty-desc">
        {{ $t('serverPage.sftpEmptyDesc') }}
      </div>
    </div>

    <SFTPExplorer
      v-for="item in serverList"
      v-show="item.uuid === currentUUID"
      :key="item.uuid"
      :ref="
        (el) => {
          if (el) {
            explorerRefs[item.uuid] = el as InstanceType<typeof SFTPExplorer>
          }
        }
      "
      :uuid="item.uuid"
      :server="item.server"
      @dir-change="(dir) => handleDirChange(item.uuid, dir)"
      @status-change="(status) => handleStatusChange(item.uuid, status)"
      @edit-file="(file) => handleEditFile(item, file)"
      @transfer-file="(file) => handleTransferFile(item, file)"
    />

    <el-dialog
      v-model="transferFileDialogVisible"
      :fullscreen="appStore.isMobile"
      :title="$t('serverPage.transferFile')"
      :close-on-click-modal="false"
    >
      <el-form
        ref="form"
        :model="formData"
        label-width="105px"
        :label-position="appStore.isMobile ? 'top' : 'right'"
      >
        <el-form-item :label="$t('serverPage.sourceServer')">
          {{ activeDialogTab?.server.name }}
        </el-form-item>
        <el-form-item
          :label="
            $t(
              selectedFile['isDir']
                ? 'serverPage.sourceDir'
                : 'serverPage.sourceFile'
            )
          "
        >
          {{ formData.sourceFile }}
        </el-form-item>
        <el-form-item
          :label="$t('serverPage.destServer')"
          prop="destServerIds"
          :rules="[
            {
              required: true,
              message: $t('requiredTips', { field: $t('server') }),
              trigger: 'blur',
            },
          ]"
        >
          <el-select
            v-model="formData.destServerIds"
            style="width: 100%"
            filterable
            multiple
          >
            <el-option
              v-for="item in serverOption"
              :key="item.id"
              :label="item.label"
              :value="item.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item
          :label="$t('serverPage.destDir')"
          prop="destDir"
          :rules="[
            {
              required: true,
              message: $t('requiredTips', { field: $t('serverPage.destDir') }),
              trigger: 'blur',
            },
          ]"
        >
          <el-input v-model="formData.destDir" autocomplete="off" />
        </el-form-item>
      </el-form>
      <span style="color: var(--el-color-danger); padding: 0 10px">
        {{ formProps.errorLog }}
      </span>
      <template #footer>
        <el-button
          :disabled="formProps.disabled"
          @click="transferFileDialogVisible = false"
        >
          {{ $t('cancel') }}
        </el-button>
        <el-button
          type="primary"
          :loading="formProps.disabled"
          @click="transferFile"
        >
          {{ $t('confirm') }}
        </el-button>
      </template>
    </el-dialog>

    <el-dialog
      v-model="fileEditorDialogVisible"
      :fullscreen="appStore.isMobile"
      :title="selectedFile['name']"
      :close-on-click-modal="false"
    >
      <CodeEditor
        v-model="fileContent"
        v-loading="formProps.disabled"
        :lang="getModeForPath(selectedFile['name'] || '').name"
        :lang-label="selectedFile['name'] || 'text'"
        height="420px"
      />
      <template #footer>
        <el-button
          :disabled="formProps.disabled"
          @click="fileEditorDialogVisible = false"
        >
          {{ $t('cancel') }}
        </el-button>
        <el-button
          type="primary"
          :loading="formProps.disabled"
          @click="editFile"
        >
          {{ $t('confirm') }}
        </el-button>
      </template>
    </el-dialog>
  </el-row>
</template>

<script lang="ts" setup>
import SFTPExplorer, { type SFTPStatus } from './explorer.vue'
import { Close, FolderOpened, RefreshRight } from '@element-plus/icons-vue'
import path from 'path-browserify'
import type { ElForm } from 'element-plus'
import CodeEditor from '@/components/CodeEditor/index.vue'
import { getModeForPath } from '@/components/CodeEditor/ace'
import { NamespaceKey, getNamespaceId } from '@/utils/namespace'
import {
  ServerOption,
  ServerData,
  ServerSFTPFile,
  ServerEditFile,
  ServerTransferFile,
} from '@/api/server'
import { useI18n } from 'vue-i18n'
import { computed, ref } from 'vue'
import { useAppStore } from '@/store/modules/app'

defineOptions({ name: 'ServerSFTP' })
const { t } = useI18n()

interface SftpTab {
  uuid: number
  server: ServerData
  dir: string
  status: SFTPStatus
}

const appStore = useAppStore()
const currentUUID = ref(0)
const transferFileDialogVisible = ref(false)
const fileEditorDialogVisible = ref(false)
const serverOption = ref<ServerOption['datagram']['list']>([])
const serverId = ref('')
const serverList = ref<SftpTab[]>([])
const selectedFile = ref<ServerSFTPFile>({} as ServerSFTPFile)
const activeDialogTab = ref<SftpTab | null>(null)
const explorerRefs: Record<number, InstanceType<typeof SFTPExplorer>> = {}

const form = ref<InstanceType<typeof ElForm>>()
const formData = ref({
  sourceFile: '',
  destServerIds: [] as number[],
  destDir: '',
})
const formProps = ref({
  disabled: false,
  errorLog: '',
})
const fileContent = ref('')

const selectedSFTP = computed(() =>
  serverList.value.find((item) => item.uuid === currentUUID.value)
)

getServerOption()

function getServerOption() {
  new ServerOption().request().then((response) => {
    serverOption.value = response.data.list
  })
}

function selectTab(tab: SftpTab) {
  currentUUID.value = tab.uuid
}

function deleteTab(tab: SftpTab, index: number) {
  delete explorerRefs[tab.uuid]
  serverList.value.splice(index, 1)
  if (currentUUID.value === tab.uuid) {
    const next = serverList.value[serverList.value.length - 1]
    currentUUID.value = next ? next.uuid : 0
  }
}

function selectServer(value: number) {
  if (!value) return
  const server = serverOption.value.find((_) => _.id === value)
  if (!server) return
  const uuid =
    serverList.value.length === 0
      ? 1
      : serverList.value[serverList.value.length - 1].uuid + 1
  const serverTab: SftpTab = {
    uuid,
    server,
    dir: '',
    status: 'connecting',
  }
  serverList.value.push(serverTab)
  currentUUID.value = uuid
  serverId.value = ''
}

function reconnectCurrent() {
  if (!selectedSFTP.value) return
  explorerRefs[selectedSFTP.value.uuid]?.reconnect()
}

function handleDirChange(uuid: number, dir: string) {
  const tab = serverList.value.find((item) => item.uuid === uuid)
  if (tab) {
    tab.dir = dir
  }
}

function handleStatusChange(uuid: number, status: SFTPStatus) {
  const tab = serverList.value.find((item) => item.uuid === uuid)
  if (tab) {
    tab.status = status
  }
}

function handleEditFile(tab: SftpTab, file: ServerSFTPFile) {
  activeDialogTab.value = tab
  selectedFile.value = file
  fileContent.value = ''
  fileEditorDialogVisible.value = true
  formProps.value.disabled = true
  const f = path.normalize(`${tab.dir}/${file.name}`)
  fetch(
    `${
      import.meta.env.VITE_APP_BASE_API
    }/server/previewFile?${NamespaceKey}=${getNamespaceId()}&id=${
      tab.server.id
    }&file=${encodeURIComponent(f)}`
  )
    .then((response) => response.text())
    .then((content) => {
      fileContent.value = content
    })
    .finally(() => {
      formProps.value.disabled = false
    })
}

function editFile() {
  const tab = activeDialogTab.value
  if (!tab) return
  formProps.value.disabled = true
  new ServerEditFile({
    serverId: tab.server.id,
    file: path.normalize(`${tab.dir}/${selectedFile.value.name}`),
    content: fileContent.value,
  })
    .request()
    .then(() => {
      ElMessage.success(t('success'))
    })
    .finally(() => {
      formProps.value.disabled = false
    })
}

function handleTransferFile(tab: SftpTab, file: ServerSFTPFile) {
  activeDialogTab.value = tab
  formData.value.destDir = tab.dir
  formData.value.sourceFile = path.normalize(`${tab.dir}/${file.name}`)
  formProps.value.errorLog = ''
  selectedFile.value = file
  transferFileDialogVisible.value = true
}

function transferFile() {
  const tab = activeDialogTab.value
  if (!tab) return
  form.value?.validate((valid) => {
    if (valid) {
      formProps.value.disabled = true
      new ServerTransferFile({
        sourceServerId: tab.server.id,
        sourceIsDir: selectedFile.value.isDir,
        ...formData.value,
      })
        .request()
        .then(() => {
          ElMessage.success(t('success'))
        })
        .catch((err) => {
          const data = err.data
          formProps.value.errorLog = data.data.serverName + ': ' + data.message
        })
        .finally(() => {
          formProps.value.disabled = false
        })
      return Promise.resolve()
    } else {
      return Promise.reject()
    }
  })
}
</script>

<style lang="scss" scoped>
.sftp-page {
  flex-direction: column;
  flex-wrap: nowrap;
  overflow: hidden;
  border-radius: 4px;
  background-color: var(--el-bg-color);
  border: 1px solid var(--el-border-color);
}

.tabs-header {
  display: flex;
  align-items: center;
  width: 100%;
  height: 44px;
  flex-shrink: 0;
  background-color: var(--el-fill-color-lighter);
  border-bottom: 1px solid var(--el-border-color-light);
}

.tabs-scrollbar {
  flex: 1;
  min-width: 0;
}

.tabs {
  display: flex;
  align-items: center;
  height: 43px;
  flex-wrap: nowrap;
  &-item {
    display: flex;
    align-items: center;
    gap: 6px;
    color: var(--el-text-color-secondary);
    font-size: 13px;
    flex-shrink: 0;
    width: 210px;
    height: 43px;
    padding: 0 10px;
    cursor: pointer;
    border-right: 1px solid var(--el-border-color-light);
    border-top: 2px solid transparent;
    transition: background-color 0.15s, color 0.15s;
    &:hover {
      color: var(--el-text-color-primary);
      background-color: var(--el-fill-color-light);
    }
    &-status {
      width: 7px;
      height: 7px;
      border-radius: 50%;
      flex-shrink: 0;
      &.is-connected {
        background-color: var(--el-color-success);
      }
      &.is-connecting {
        background-color: var(--el-color-warning);
        animation: sftp-pulse 1.2s ease-in-out infinite;
      }
      &.is-disconnected {
        background-color: var(--el-color-danger);
      }
    }
    &-serial {
      color: var(--el-text-color-placeholder);
      font-size: 12px;
      font-weight: 600;
      flex-shrink: 0;
    }
    &-name {
      flex: 1;
      text-overflow: ellipsis;
      overflow: hidden;
      white-space: nowrap;
    }
    &-close {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      width: 20px;
      height: 20px;
      padding: 0;
      border: none;
      border-radius: 4px;
      background: transparent;
      color: var(--el-text-color-secondary);
      cursor: pointer;
      flex-shrink: 0;
      &:hover {
        background-color: var(--el-fill-color);
        color: var(--el-text-color-primary);
      }
    }
    &.is-selected {
      color: var(--el-text-color-primary);
      background-color: var(--el-bg-color);
      border-top-color: var(--el-color-primary);
      &:hover {
        background-color: var(--el-bg-color);
      }
    }
  }
  &-plus {
    display: flex;
    align-items: center;
    padding: 0 8px;
    flex-shrink: 0;
    :deep(.el-select__wrapper) {
      height: 30px !important;
      min-height: 30px !important;
    }
  }
}

.tabs-toolbar {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 0 10px;
  flex-shrink: 0;
  border-left: 1px solid var(--el-border-color-light);
}

.toolbar-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 28px;
  height: 28px;
  padding: 0 6px;
  border: none;
  border-radius: 4px;
  background: transparent;
  color: var(--el-text-color-secondary);
  cursor: pointer;
  transition: background-color 0.15s, color 0.15s;
  &:hover {
    background-color: var(--el-fill-color);
    color: var(--el-text-color-primary);
  }
  &.is-warning {
    color: var(--el-color-warning);
    background-color: var(--el-color-warning-light-9);
  }
}

.sftp-empty {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: var(--el-text-color-secondary);
  user-select: none;
  &-icon {
    color: var(--el-text-color-placeholder);
    margin-bottom: 12px;
  }
  &-title {
    font-size: 15px;
    font-weight: 600;
    color: var(--el-text-color-primary);
    margin-bottom: 6px;
  }
  &-desc {
    font-size: 13px;
    color: var(--el-text-color-secondary);
  }
}

@keyframes sftp-pulse {
  0%,
  100% {
    opacity: 1;
  }
  50% {
    opacity: 0.3;
  }
}
</style>
