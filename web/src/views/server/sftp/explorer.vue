<template>
  <el-row class="sftp-container">
    <div class="nav">
      <div class="nav-actions">
        <el-button
          :disabled="backwardHistory.length === 0"
          link
          :icon="Back"
          class="nav-icon-btn"
          @click="backward"
        />
        <el-button
          :disabled="forwardHistory.length === 0"
          link
          :icon="Right"
          class="nav-icon-btn"
          @click="forward"
        />
        <el-button
          :disabled="!wsConnected || dir === '/'"
          link
          :icon="Top"
          class="nav-icon-btn"
          @click="dotdot(dir)"
        />
      </div>
      <div class="nav-path">
        <el-input
          v-if="editingPathMode || !wsConnected"
          ref="pathInputRef"
          v-model="editingPath"
          :disabled="!wsConnected"
          :readonly="!wsConnected"
          :placeholder="$t('serverPage.sftpPathPlaceholder')"
          @keyup.enter="submitPathInput"
          @keyup.esc="cancelPathInput"
          @blur="cancelPathInput"
        >
          <template #append>
            <el-button
              :disabled="!wsConnected"
              :icon="RefreshRight"
              @mousedown.prevent
              @click="submitPathInput"
            />
          </template>
        </el-input>
        <div
          v-else
          class="path-bar"
          :title="$t('serverPage.sftpClickToEditPath')"
          @click="startEditPath"
        >
          <div class="path-breadcrumbs">
            <button
              type="button"
              class="path-crumb"
              :class="{ 'is-current': pathSegments.length === 0 }"
              @click.stop="dirOpen('/')"
            >
              /
            </button>
            <template v-for="seg in pathSegments" :key="seg.path">
              <el-icon :size="12" class="path-sep"><ArrowRight /></el-icon>
              <button
                type="button"
                class="path-crumb"
                :class="{ 'is-current': seg.path === dir }"
                @click.stop="dirOpen(seg.path)"
              >
                {{ seg.label }}
              </button>
            </template>
          </div>
          <div class="path-bar-actions" @click.stop>
            <el-tooltip
              :content="$t('serverPage.sftpEditPath')"
              placement="bottom"
            >
              <button type="button" class="path-bar-btn" @click="startEditPath">
                <el-icon :size="13"><EditPen /></el-icon>
              </button>
            </el-tooltip>
            <el-tooltip :content="$t('serverPage.refresh')" placement="bottom">
              <button type="button" class="path-bar-btn" @click="dirOpen(dir)">
                <el-icon :size="14"><RefreshRight /></el-icon>
              </button>
            </el-tooltip>
          </div>
        </div>
      </div>
    </div>

    <div class="operator">
      <div class="operator-left">
        <el-upload
          v-if="hasPermission(permission.SFTPUploadFile)"
          :disabled="!wsConnected || dir === ''"
          class="operator-upload"
          :action="uploadHref"
          :before-upload="beforeUpload"
          multiple
          :on-success="handleUploadSuccess"
          :on-error="handleUploadError"
          :show-file-list="false"
        >
          <el-button
            :disabled="!wsConnected || dir === ''"
            :icon="UploadFilled"
            text
            size="small"
          >
            {{ $t('upload') }}
          </el-button>
        </el-upload>
        <el-tooltip
          :content="
            showHidden
              ? $t('serverPage.sftpHideDotfiles')
              : $t('serverPage.sftpShowDotfiles')
          "
          placement="bottom"
        >
          <el-button
            text
            size="small"
            :icon="showHidden ? View : Hide"
            class="operator-toggle"
            :class="{ 'is-active': !showHidden }"
            @click="toggleShowHidden"
          >
            .files
          </el-button>
        </el-tooltip>
        <el-button
          v-if="!wsConnected && connectionStatus === 'disconnected'"
          type="warning"
          text
          size="small"
          :icon="RefreshRight"
          @click="connectServer"
        >
          {{ $t('serverPage.reconnect') }}
        </el-button>
      </div>

      <div class="operator-right">
        <el-dropdown
          :disabled="displayedFiles.length === 0"
          @command="handleSort"
        >
          <el-button text size="small" :icon="Sort">
            {{ $t('sort') }}
          </el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item
                v-for="opt in sortOptions"
                :key="opt.command"
                :command="opt.command"
                class="sftp-sort-item"
                :class="{ 'is-active': sortCommand === opt.command }"
              >
                {{ opt.label }}
              </el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>

        <div class="view-switch">
          <el-tooltip
            :content="$t('serverPage.sftpGridView')"
            placement="bottom"
          >
            <button
              type="button"
              class="view-switch-btn"
              :class="{ 'is-active': viewMode === 'grid' }"
              @click="setViewMode('grid')"
            >
              <el-icon :size="14"><Grid /></el-icon>
            </button>
          </el-tooltip>
          <el-tooltip
            :content="$t('serverPage.sftpListView')"
            placement="bottom"
          >
            <button
              type="button"
              class="view-switch-btn"
              :class="{ 'is-active': viewMode === 'list' }"
              @click="setViewMode('list')"
            >
              <el-icon :size="14"><List /></el-icon>
            </button>
          </el-tooltip>
        </div>

        <el-input
          v-model="searchKeyword"
          :disabled="!wsConnected"
          :readonly="!wsConnected"
          clearable
          size="small"
          :prefix-icon="Search"
          :placeholder="$t('serverPage.sftpFilterPlaceholder')"
          class="operator-search"
        />
      </div>
    </div>

    <div
      ref="filesContainerRef"
      v-loading="fileListLoading"
      class="files"
      :class="{ 'is-drag-over': isDragOver }"
      @click="closeContextMenu"
      @dragenter.prevent="handleDragEnter"
      @dragover.prevent="handleDragOver"
      @dragleave.prevent="handleDragLeave"
      @drop.prevent="handleDrop"
    >
      <div v-if="isDragOver" class="files-drop-overlay">
        <el-icon :size="32"><UploadFilled /></el-icon>
        <span>{{ $t('serverPage.sftpDropToUpload', { dir }) }}</span>
      </div>

      <template v-if="viewMode === 'grid'">
        <div v-if="displayedFiles.length === 0" class="files-empty">
          <el-empty
            :description="$t('serverPage.sftpNoResult')"
            :image-size="72"
          />
        </div>
        <div v-else class="files-grid">
          <div
            v-for="item in displayedFiles"
            :key="item.uuid"
            v-loading="item.uploading"
            tabindex="0"
            class="file-card"
            :class="{
              'is-selected': item.uuid === selectedFile.uuid,
              'is-dotfile': item.name.startsWith('.'),
            }"
            @click.stop="handleFileClick(item)"
            @dblclick.stop="handleFileDblClick(item)"
            @contextmenu.prevent.stop="openContextMenu(item, $event)"
          >
            <svg-icon class="file-card-icon" :icon-class="item.icon" />
            <div class="file-card-name" :title="item.name">{{ item.name }}</div>
          </div>
        </div>
      </template>

      <template v-else>
        <el-table
          :data="displayedFiles"
          height="100%"
          highlight-current-row
          row-key="uuid"
          class="files-table"
          :row-class-name="getTableRowClassName"
          @row-click="handleFileClick"
          @row-dblclick="handleFileDblClick"
          @row-contextmenu="handleTableContextMenu"
        >
          <el-table-column :label="$t('name')" min-width="240">
            <template #default="{ row }">
              <div class="table-name-cell">
                <svg-icon class="table-file-icon" :icon-class="row.icon" />
                <span class="table-file-name" :title="row.name">
                  {{ row.name }}
                </span>
                <el-tag
                  v-if="row.uploading"
                  size="small"
                  type="info"
                  class="table-uploading-tag"
                >
                  {{ $t('uploading') }}
                </el-tag>
              </div>
            </template>
          </el-table-column>
          <el-table-column
            :label="$t('size')"
            width="105"
            align="right"
            header-align="right"
          >
            <template #default="{ row }">
              <span class="table-mono">
                {{ row.isDir ? '-' : humanSize(row.size) }}
              </span>
            </template>
          </el-table-column>
          <el-table-column :label="$t('serverPage.sftpMode')" width="120">
            <template #default="{ row }">
              <span class="table-mono">{{ row.mode }}</span>
            </template>
          </el-table-column>
          <el-table-column :label="$t('modifiedTime')" width="175">
            <template #default="{ row }">
              <span class="table-mono">{{ row.modTime }}</span>
            </template>
          </el-table-column>
          <el-table-column
            :label="$t('op')"
            width="110"
            align="right"
            header-align="right"
          >
            <template #default="{ row }">
              <div class="table-actions" @click.stop>
                <el-tooltip
                  v-if="!row.isDir && hasPermission(permission.SFTPEditFile)"
                  :content="$t('edit')"
                  placement="top"
                >
                  <button
                    type="button"
                    class="table-action-btn"
                    @click="triggerEdit(row)"
                  >
                    <el-icon :size="14"><Edit /></el-icon>
                  </button>
                </el-tooltip>
                <el-tooltip
                  v-if="
                    !row.isDir && hasPermission(permission.SFTPDownloadFile)
                  "
                  :content="$t('download')"
                  placement="top"
                >
                  <a
                    class="table-action-btn"
                    :href="getDownloadHref(row)"
                    target="_blank"
                    rel="noopener"
                  >
                    <el-icon :size="14"><Download /></el-icon>
                  </a>
                </el-tooltip>
                <button
                  type="button"
                  class="table-action-btn"
                  :title="$t('serverPage.sftpMore')"
                  @click="openContextMenu(row, $event)"
                >
                  <el-icon :size="14"><MoreFilled /></el-icon>
                </button>
              </div>
            </template>
          </el-table-column>
        </el-table>
      </template>

      <ul
        v-show="contextMenu.visible"
        ref="contextMenuRef"
        class="sftp-contextmenu"
        :style="{ left: `${contextMenu.left}px`, top: `${contextMenu.top}px` }"
        @click.stop
      >
        <li
          v-if="selectedFile.isDir === true"
          @click="
            runMenuAction(() => dirOpen(joinPath(dir, selectedFile.name)))
          "
        >
          {{ $t('open') }}
        </li>
        <li
          v-if="
            selectedFile.isDir === false &&
            hasPermission(permission.SFTPPreviewFile)
          "
          class="is-link-item"
        >
          <a
            :href="previewHref"
            target="_blank"
            rel="noopener"
            @click="closeContextMenu"
          >
            {{ $t('preview') }}
          </a>
        </li>
        <li
          v-if="
            selectedFile.isDir === false &&
            hasPermission(permission.SFTPEditFile)
          "
          @click="runMenuAction(editFile)"
        >
          {{ $t('edit') }}
        </li>
        <li
          v-if="
            selectedFile.isDir === false &&
            hasPermission(permission.SFTPDownloadFile)
          "
          class="is-link-item"
        >
          <a
            :href="downloadHref"
            target="_blank"
            rel="noopener"
            @click="closeContextMenu"
          >
            {{ $t('download') }}
          </a>
        </li>
        <li
          v-if="hasPermission(permission.SFTPDownloadFile)"
          @click="runMenuAction(copy)"
        >
          {{ $t('copy') }}
        </li>
        <li
          v-if="hasPermission(permission.SFTPEditFile)"
          @click="runMenuAction(rename)"
        >
          {{ $t('rename') }}
        </li>
        <li
          v-if="hasPermission(permission.SFTPTransferFile)"
          @click="runMenuAction(transferFile)"
        >
          {{ $t('transfer') }}
        </li>
        <li
          v-if="
            selectedFile.isDir === false &&
            hasPermission(permission.SFTPDeleteFile)
          "
          class="is-danger"
          @click="runMenuAction(deleteFile)"
        >
          {{ $t('delete') }}
        </li>
      </ul>
    </div>

    <div class="footer">
      <div class="footer-count">
        {{ displayedFiles.length }} {{ $t('serverPage.sftpFileCount') }}
        <span
          v-if="displayedFiles.length !== fileList.length"
          class="footer-muted"
        >
          / {{ fileList.length }}
        </span>
      </div>
      <div v-if="selectedFile.name" class="footer-selected">
        <span class="footer-name" :title="selectedFile.name">
          {{ selectedFile.name }}
        </span>
        <span v-if="selectedFile.mode" class="footer-meta">
          {{ selectedFile.mode }}
        </span>
        <span
          v-if="!selectedFile.isDir && selectedFile.size !== undefined"
          class="footer-meta"
        >
          {{ humanSize(selectedFile.size) }}
        </span>
        <span v-if="selectedFile.modTime" class="footer-meta">
          {{ selectedFile.modTime }}
        </span>
      </div>
    </div>
  </el-row>
</template>

<script lang="ts" setup>
import permission from '@/permission'
import {
  ArrowRight,
  Back,
  Download,
  Edit,
  EditPen,
  Grid,
  Hide,
  List,
  MoreFilled,
  RefreshRight,
  Right,
  Search,
  Sort,
  Top,
  UploadFilled,
  View,
} from '@element-plus/icons-vue'
import svgIds from 'virtual:svg-icons-names'
import path from 'path-browserify'
import { humanSize, parseTime } from '@/utils'
import { NamespaceKey, getNamespaceId } from '@/utils/namespace'
import type { ElInput, ElUpload } from 'element-plus'
import {
  ServerData,
  ServerSFTPFile,
  ServerCopyFile,
  ServerRenameFile,
  ServerDeleteFile,
} from '@/api/server'
import { HttpResponse } from '@/api/types'
import { usePermissionStore } from '@/store/modules/permission'
import {
  computed,
  nextTick,
  onBeforeUnmount,
  onMounted,
  reactive,
  ref,
} from 'vue'
import { useI18n } from 'vue-i18n'

export type SFTPStatus = 'connecting' | 'connected' | 'disconnected'

defineOptions({ name: 'SFTPExplorer' })

const { t } = useI18n()
const permissionStore = usePermissionStore()
const emit = defineEmits<{
  (e: 'dir-change', dir: string): void
  (e: 'status-change', status: SFTPStatus): void
  (e: 'edit-file', file: ServerSFTPFile): void
  (e: 'transfer-file', file: ServerSFTPFile): void
}>()

const props = withDefaults(
  defineProps<{
    uuid?: number
    server: ServerData
  }>(),
  {
    uuid: 0,
  }
)

const viewModeKey = 'goploy-sftp-view-mode'
const showHiddenKey = 'goploy-sftp-show-hidden'

let ws: WebSocket | null = null
let fileUUID = 0
let dragDepth = 0

const serverId = ref(props.server.id)
const wsConnected = ref(false)
const connectionStatus = ref<SFTPStatus>('connecting')
const dir = ref('')
const lastDir = ref('')
const editingPathMode = ref(false)
const editingPath = ref('')
const pathInputRef = ref<InstanceType<typeof ElInput>>()
const filesContainerRef = ref<HTMLDivElement>()
const contextMenuRef = ref<HTMLUListElement>()

const backwardHistory = ref<string[]>([])
const forwardHistory = ref<string[]>([])
const fileListLoading = ref(false)
const fileList = ref<ServerSFTPFile[]>([])
const selectedFile = ref<ServerSFTPFile>({} as ServerSFTPFile)
const searchKeyword = ref('')
const sortCommand = ref('default')
const viewMode = ref<'grid' | 'list'>(
  localStorage.getItem(viewModeKey) === 'list' ? 'list' : 'grid'
)
const showHidden = ref(localStorage.getItem(showHiddenKey) !== 'false')
const isDragOver = ref(false)

const contextMenu = reactive({
  visible: false,
  left: 0,
  top: 0,
})

const sortOptions = computed(() => [
  { command: 'default', label: t('default') },
  { command: 'nameAsc', label: `${t('name')} ${t('asc')}` },
  { command: 'nameDesc', label: `${t('name')} ${t('desc')}` },
  { command: 'sizeAsc', label: `${t('size')} ${t('asc')}` },
  { command: 'sizeDesc', label: `${t('size')} ${t('desc')}` },
  { command: 'modTimeAsc', label: `${t('modifiedTime')} ${t('asc')}` },
  { command: 'modTimeDesc', label: `${t('modifiedTime')} ${t('desc')}` },
])

const pathSegments = computed(() => {
  if (!dir.value || dir.value === '/') return []
  const parts = dir.value.split('/').filter(Boolean)
  let acc = ''
  return parts.map((label) => {
    acc += '/' + label
    return { label, path: acc }
  })
})

const displayedFiles = computed(() => {
  const keyword = searchKeyword.value.trim().toLowerCase()
  const filtered = fileList.value.filter((file) => {
    if (!showHidden.value && file.name.startsWith('.')) {
      return false
    }
    if (keyword && !file.name.toLowerCase().includes(keyword)) {
      return false
    }
    return true
  })

  return [...filtered].sort((fileA, fileB) => {
    switch (sortCommand.value) {
      case 'nameAsc':
        return fileA.name.localeCompare(fileB.name)
      case 'nameDesc':
        return fileB.name.localeCompare(fileA.name)
      case 'sizeAsc':
        return fileA.size - fileB.size
      case 'sizeDesc':
        return fileB.size - fileA.size
      case 'modTimeAsc':
        return (
          new Date(fileA.modTime).getTime() - new Date(fileB.modTime).getTime()
        )
      case 'modTimeDesc':
        return (
          new Date(fileB.modTime).getTime() - new Date(fileA.modTime).getTime()
        )
      default:
        if (fileA.isDir !== fileB.isDir) {
          return fileA.isDir ? -1 : 1
        }
        return fileA.name.localeCompare(fileB.name)
    }
  })
})

const uploadHref = computed(() => {
  return `${
    import.meta.env.VITE_APP_BASE_API
  }/server/uploadFile?${NamespaceKey}=${getNamespaceId()}&id=${
    serverId.value
  }&filePath=${encodeURIComponent(dir.value)}`
})

const previewHref = computed(() => {
  if (!selectedFile.value?.name) return ''
  const file = joinPath(dir.value, selectedFile.value.name)
  return `${
    import.meta.env.VITE_APP_BASE_API
  }/server/previewFile?${NamespaceKey}=${getNamespaceId()}&id=${
    serverId.value
  }&file=${encodeURIComponent(file)}`
})

const downloadHref = computed(() => getDownloadHref(selectedFile.value))

function getDownloadHref(fileItem?: ServerSFTPFile) {
  if (!fileItem?.name) return ''
  const file = joinPath(dir.value, fileItem.name)
  return `${
    import.meta.env.VITE_APP_BASE_API
  }/server/downloadFile?${NamespaceKey}=${getNamespaceId()}&id=${
    serverId.value
  }&file=${encodeURIComponent(file)}`
}

function joinPath(base: string, name: string) {
  return path.normalize(`${base}/${name}`)
}

function hasPermission(id: number) {
  return permissionStore.permissionIds.includes(id)
}

function setStatus(status: SFTPStatus) {
  connectionStatus.value = status
  wsConnected.value = status === 'connected'
  emit('status-change', status)
}

function connectServer() {
  if (ws) {
    const prev = ws
    ws = null
    prev.close()
  }
  fileList.value = []
  backwardHistory.value = []
  forwardHistory.value = []
  selectedFile.value = {} as ServerSFTPFile
  setStatus('connecting')

  try {
    const socket = new WebSocket(
      `${location.protocol.replace('http', 'ws')}//${
        window.location.host + import.meta.env.VITE_APP_BASE_API
      }/ws/sftp?serverId=${serverId.value}&${NamespaceKey}=${getNamespaceId()}`
    )
    ws = socket

    socket.onopen = () => {
      if (ws !== socket) return
      setStatus('connected')
      dirOpen(dir.value || '/')
    }
    socket.onerror = (error) => {
      console.error(error)
    }
    socket.onclose = (event) => {
      if (ws !== socket) return
      ws = null
      fileListLoading.value = false
      setStatus('disconnected')
      if (event.reason !== '') {
        ElMessage.error(t('serverPage.sftpClosed', { reason: event.reason }))
      }
    }
    socket.onmessage = (event) => {
      if (ws !== socket) return
      const responseData = JSON.parse(event.data)
      fileListLoading.value = false
      if (responseData['code'] > 0) {
        ElMessage.error(responseData['message'])
        fileList.value = []
      } else {
        const data = responseData['data'] ? responseData['data'] : []
        fileList.value = data.map((file: ServerSFTPFile) => {
          file.uuid = fileUUID++
          file.icon = file.isDir ? 'file-dir' : getIcon(file.name)
          return file
        })
      }
    }
  } catch (error) {
    console.error(error)
    setStatus('disconnected')
  }
}

function setViewMode(mode: 'grid' | 'list') {
  viewMode.value = mode
  localStorage.setItem(viewModeKey, mode)
  closeContextMenu()
}

function toggleShowHidden() {
  showHidden.value = !showHidden.value
  localStorage.setItem(showHiddenKey, String(showHidden.value))
}

function handleSort(command: string) {
  sortCommand.value = command
}

function startEditPath() {
  if (!wsConnected.value) return
  editingPath.value = dir.value
  editingPathMode.value = true
  nextTick(() => {
    pathInputRef.value?.focus()
    pathInputRef.value?.select()
  })
}

function submitPathInput() {
  const target = editingPath.value.trim() || '/'
  editingPathMode.value = false
  dirOpen(target)
}

function cancelPathInput() {
  editingPathMode.value = false
}

function goto(target: string) {
  if (!ws || ws.readyState !== WebSocket.OPEN) return
  closeContextMenu()
  fileListLoading.value = true
  selectedFile.value = {} as ServerSFTPFile
  searchKeyword.value = ''
  const normalized = path.normalize(target || '/')
  dir.value = normalized.startsWith('/') ? normalized : `/${normalized}`
  ws.send(dir.value)
  emit('dir-change', dir.value)
}

function dirOpen(target: string) {
  const normalized = path.normalize(target || '/')
  if (lastDir.value !== '' && lastDir.value !== normalized) {
    if (
      backwardHistory.value.length === 0 ||
      backwardHistory.value[backwardHistory.value.length - 1] !== lastDir.value
    ) {
      backwardHistory.value.push(lastDir.value)
    }
  }
  forwardHistory.value = []
  lastDir.value = normalized
  goto(normalized)
}

function handleFileClick(file: ServerSFTPFile) {
  selectedFile.value = file
  closeContextMenu()
}

function handleFileDblClick(file: ServerSFTPFile) {
  selectedFile.value = file
  closeContextMenu()
  if (file.isDir) {
    dirOpen(joinPath(dir.value, file.name))
  } else if (hasPermission(permission.SFTPEditFile)) {
    editFile()
  }
}

function triggerEdit(file: ServerSFTPFile) {
  selectedFile.value = file
  editFile()
}

function getTableRowClassName({ row }: { row: ServerSFTPFile }) {
  return row.name.startsWith('.') ? 'is-dotfile-row' : ''
}

function handleTableContextMenu(
  row: ServerSFTPFile,
  _column: unknown,
  event: MouseEvent
) {
  event.preventDefault()
  openContextMenu(row, event)
}

function openContextMenu(file: ServerSFTPFile, event: MouseEvent) {
  selectedFile.value = file
  const container = filesContainerRef.value
  if (!container) return
  const rect = container.getBoundingClientRect()
  const menuWidth = 148
  const menuHeight = 250
  const rawLeft = event.clientX - rect.left + container.scrollLeft
  const rawTop = event.clientY - rect.top + container.scrollTop
  const maxLeft = Math.max(8, container.clientWidth - menuWidth - 8)
  const maxTop = Math.max(
    8,
    container.scrollTop + container.clientHeight - menuHeight - 8
  )
  contextMenu.left = Math.min(rawLeft, maxLeft)
  contextMenu.top = Math.min(rawTop, maxTop)
  contextMenu.visible = true
}

function closeContextMenu() {
  contextMenu.visible = false
}

function runMenuAction(action: () => void) {
  closeContextMenu()
  action()
}

function handleGlobalKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape' && contextMenu.visible) {
    closeContextMenu()
  }
}

function deleteFile() {
  const target = selectedFile.value
  if (!target?.name) return
  const file = joinPath(dir.value, target.name)
  ElMessageBox.confirm(t('deleteTips', { name: file }), t('tips'), {
    confirmButtonText: t('confirm'),
    cancelButtonText: t('cancel'),
    type: 'warning',
  })
    .then(() => {
      fileListLoading.value = true
      new ServerDeleteFile({
        serverId: serverId.value,
        file: file,
      })
        .request()
        .then(() => {
          const pos = fileList.value.findIndex(
            (item) => item.name === target.name
          )
          if (pos >= 0) {
            fileList.value.splice(pos, 1)
          }
          if (selectedFile.value.uuid === target.uuid) {
            selectedFile.value = {} as ServerSFTPFile
          }
        })
        .finally(() => {
          fileListLoading.value = false
        })
    })
    .catch(() => {})
}

function editFile() {
  if (!selectedFile.value?.name) return
  emit('edit-file', selectedFile.value)
}

function copy() {
  const target = selectedFile.value
  if (!target?.name) return
  ElMessageBox.prompt('', `${t('copy')} ${target.name}`, {
    confirmButtonText: t('confirm'),
    cancelButtonText: t('cancel'),
    inputValue: target.name,
    inputPattern: /.+/,
    inputErrorMessage: t('requiredTips', { field: t('name') }),
  })
    .then(({ value }) => {
      fileListLoading.value = true
      new ServerCopyFile({
        serverId: serverId.value,
        isDir: target.isDir,
        dir: dir.value,
        srcName: target.name,
        dstName: value,
      })
        .request()
        .then(() => {
          fileList.value.push({
            ...target,
            uuid: fileUUID++,
            name: value,
          })
        })
        .finally(() => {
          fileListLoading.value = false
        })
    })
    .catch(() => {})
}

function rename() {
  const target = selectedFile.value
  if (!target?.name) return
  ElMessageBox.prompt('', `${t('rename')} ${target.name}`, {
    confirmButtonText: t('confirm'),
    cancelButtonText: t('cancel'),
    inputValue: target.name,
    inputPattern: /.+/,
    inputErrorMessage: t('requiredTips', { field: t('name') }),
  })
    .then(({ value }) => {
      fileListLoading.value = true
      new ServerRenameFile({
        serverId: serverId.value,
        dir: dir.value,
        currentName: target.name,
        newName: value,
      })
        .request()
        .then(() => {
          const pos = fileList.value.findIndex(
            (item) => item.name === target.name
          )
          if (pos >= 0) {
            fileList.value[pos].name = value
            if (!fileList.value[pos].isDir) {
              fileList.value[pos].icon = getIcon(value)
            }
          }
        })
        .finally(() => {
          fileListLoading.value = false
        })
    })
    .catch(() => {})
}

function transferFile() {
  if (!selectedFile.value?.name) return
  emit('transfer-file', selectedFile.value)
}

function dotdot(target: string) {
  dirOpen(path.resolve(target || '/', '..'))
}

function backward() {
  const target = backwardHistory.value.pop()
  if (target) {
    lastDir.value = target
    forwardHistory.value.push(dir.value)
    goto(target)
  }
}

function forward() {
  const target = forwardHistory.value.pop()
  if (target) {
    lastDir.value = target
    backwardHistory.value.push(dir.value)
    goto(target)
  }
}

async function beforeUpload(file: File) {
  const fileIndex = fileList.value.findIndex(
    (_: ServerSFTPFile) => file.name === _.name
  )
  if (fileIndex >= 0) {
    try {
      await ElMessageBox.confirm(
        `${file.name} is already exist, overwrite?`,
        t('tips'),
        {
          confirmButtonText: t('confirm'),
          cancelButtonText: t('cancel'),
          type: 'warning',
        }
      )
      fileList.value.splice(fileIndex, 1)
    } catch {
      return Promise.reject()
    }
  }
  fileList.value.push({
    uuid: fileUUID++,
    name: file.name,
    size: file.size,
    mode: '-rw-rw-rw-',
    modTime: parseTime(file.lastModified),
    isDir: false,
    uploading: true,
    icon: getIcon(file.name),
  })
  return Promise.resolve()
}

const handleUploadSuccess: InstanceType<typeof ElUpload>['onSuccess'] =
  function (response: HttpResponse<unknown>, file) {
    const fileIndex = fileList.value.findIndex(
      (_: ServerSFTPFile) => file.name === _.name
    )
    if (fileIndex >= 0) {
      if (response.code > 0) {
        ElMessage.error(
          t('serverPage.uploadFailed', { detail: response.message })
        )
        fileList.value.splice(fileIndex, 1)
      } else {
        fileList.value[fileIndex].uploading = false
      }
    }
    return true
  }

const handleUploadError: InstanceType<typeof ElUpload>['onError'] = function (
  err: Error,
  file
) {
  const fileIndex = fileList.value.findIndex(
    (_: ServerSFTPFile) => file.name === _.name
  )
  if (fileIndex >= 0) {
    ElMessage.error(`upload failed, detail: ${err.message}`)
    fileList.value.splice(fileIndex, 1)
  }
  return true
}

function canDragUpload() {
  return (
    wsConnected.value &&
    dir.value !== '' &&
    hasPermission(permission.SFTPUploadFile)
  )
}

function handleDragEnter(e: DragEvent) {
  if (!canDragUpload() || !e.dataTransfer?.types.includes('Files')) return
  dragDepth++
  isDragOver.value = true
}

function handleDragOver(e: DragEvent) {
  if (!canDragUpload() || !e.dataTransfer?.types.includes('Files')) return
  e.dataTransfer.dropEffect = 'copy'
}

function handleDragLeave() {
  if (dragDepth > 0) dragDepth--
  if (dragDepth === 0) {
    isDragOver.value = false
  }
}

async function handleDrop(e: DragEvent) {
  dragDepth = 0
  isDragOver.value = false
  if (!canDragUpload()) return
  const items = e.dataTransfer?.items
  const droppedFiles: File[] = []
  if (items) {
    for (const item of Array.from(items)) {
      if (item.kind !== 'file') continue
      const entry = item.webkitGetAsEntry?.()
      if (entry?.isDirectory) {
        ElMessage.warning(
          t('serverPage.sftpFolderUploadUnsupported', { name: entry.name })
        )
        continue
      }
      const f = item.getAsFile()
      if (f) droppedFiles.push(f)
    }
  } else if (e.dataTransfer?.files) {
    droppedFiles.push(...Array.from(e.dataTransfer.files))
  }

  for (const file of droppedFiles) {
    try {
      await beforeUpload(file)
    } catch {
      continue
    }
    const formData = new FormData()
    formData.append('file', file)
    try {
      const resp = await fetch(uploadHref.value, {
        method: 'POST',
        body: formData,
        credentials: 'same-origin',
      })
      const json: HttpResponse<unknown> = await resp.json()
      const fileIndex = fileList.value.findIndex((_) => _.name === file.name)
      if (fileIndex >= 0) {
        if (json.code > 0) {
          ElMessage.error(
            t('serverPage.uploadFailed', { detail: json.message })
          )
          fileList.value.splice(fileIndex, 1)
        } else {
          fileList.value[fileIndex].uploading = false
        }
      }
    } catch (err) {
      const fileIndex = fileList.value.findIndex((_) => _.name === file.name)
      if (fileIndex >= 0) {
        fileList.value.splice(fileIndex, 1)
      }
      ElMessage.error(
        t('serverPage.uploadFailed', {
          detail: err instanceof Error ? err.message : String(err),
        })
      )
    }
  }
}

function getIcon(filename: string) {
  let fileExt = path.extname(filename)
  fileExt = fileExt.length > 0 ? fileExt.substring(1) : ''
  if (svgIds.includes(`icon-file-${fileExt}`)) {
    return `file-${fileExt}`
  }
  return 'file-unknown'
}

onMounted(() => {
  document.addEventListener('click', closeContextMenu)
  document.addEventListener('keydown', handleGlobalKeydown)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', closeContextMenu)
  document.removeEventListener('keydown', handleGlobalKeydown)
  if (ws) {
    const prev = ws
    ws = null
    prev.close()
  }
})

connectServer()

defineExpose({
  reconnect: connectServer,
})
</script>

<style lang="scss" scoped>
@use '@/styles/mixin.scss' as *;

.sftp-container {
  flex-direction: column;
  flex-wrap: nowrap;
  width: 100%;
  flex: 1;
  min-height: 0;
  overflow: hidden;
}

.nav {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 8px 10px;
  border-bottom: 1px solid var(--el-border-color-light);
  &-actions {
    display: flex;
    align-items: center;
    gap: 2px;
    flex-shrink: 0;
  }
  &-icon-btn {
    font-size: 14px;
    padding: 4px 6px;
    margin-left: 0 !important;
  }
  &-path {
    flex: 1;
    min-width: 0;
  }
}

.path-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  height: 32px;
  padding: 0 4px 0 8px;
  border: 1px solid var(--el-border-color);
  border-radius: 4px;
  background-color: var(--el-fill-color-blank);
  cursor: text;
  transition: border-color 0.15s;
  &:hover {
    border-color: var(--el-border-color-hover);
  }
  &-actions {
    display: flex;
    align-items: center;
    gap: 2px;
    flex-shrink: 0;
  }
  &-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 24px;
    height: 24px;
    padding: 0;
    border: none;
    border-radius: 4px;
    background: transparent;
    color: var(--el-text-color-regular);
    cursor: pointer;
    &:hover {
      background-color: var(--el-fill-color-light);
      color: var(--el-color-primary);
    }
  }
}

.path-breadcrumbs {
  display: flex;
  align-items: center;
  gap: 2px;
  overflow-x: auto;
  white-space: nowrap;
  scrollbar-width: none;
  &::-webkit-scrollbar {
    display: none;
  }
}

.path-crumb {
  display: inline-flex;
  align-items: center;
  height: 24px;
  padding: 0 6px;
  border: none;
  border-radius: 4px;
  background: transparent;
  color: var(--el-text-color-regular);
  font-size: 13px;
  cursor: pointer;
  transition: background-color 0.15s, color 0.15s;
  &:hover {
    background-color: var(--el-fill-color-light);
    color: var(--el-color-primary);
  }
  &.is-current {
    color: var(--el-text-color-primary);
    font-weight: 600;
  }
}

.path-sep {
  color: var(--el-text-color-placeholder);
  flex-shrink: 0;
}

.operator {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  width: 100%;
  padding: 6px 10px;
  border-bottom: 1px solid var(--el-border-color-light);
  &-left,
  &-right {
    display: flex;
    align-items: center;
    gap: 6px;
  }
  &-upload {
    display: inline-flex;
    align-items: center;
  }
  &-toggle {
    margin-left: 0 !important;
    &.is-active {
      color: var(--el-color-primary);
      background-color: var(--el-color-primary-light-9);
    }
  }
  &-search {
    width: 190px;
  }
}

.view-switch {
  display: inline-flex;
  align-items: center;
  padding: 2px;
  border: 1px solid var(--el-border-color);
  border-radius: 4px;
  background-color: var(--el-fill-color-light);
  &-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 24px;
    height: 22px;
    padding: 0;
    border: none;
    border-radius: 3px;
    background: transparent;
    color: var(--el-text-color-secondary);
    cursor: pointer;
    transition: background-color 0.15s, color 0.15s;
    &:hover {
      color: var(--el-text-color-primary);
    }
    &.is-active {
      background-color: var(--el-bg-color);
      color: var(--el-color-primary);
      box-shadow: 0 1px 2px rgba(0, 0, 0, 0.08);
    }
  }
}

.files {
  position: relative;
  flex: 1;
  min-height: 0;
  width: 100%;
  overflow-y: auto;
  @include scrollBar();
  &.is-drag-over {
    outline: 2px dashed var(--el-color-primary);
    outline-offset: -4px;
  }
  &-drop-overlay {
    position: absolute;
    inset: 0;
    z-index: 20;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 8px;
    background-color: rgba(64, 158, 255, 0.1);
    backdrop-filter: blur(1px);
    color: var(--el-color-primary);
    font-size: 14px;
    font-weight: 500;
    pointer-events: none;
  }
  &-empty {
    display: flex;
    align-items: center;
    justify-content: center;
    height: 100%;
  }
  &-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(104px, 1fr));
    gap: 8px;
    padding: 12px;
    align-content: start;
  }
  &-table {
    width: 100%;
    :deep(.el-table__row) {
      cursor: pointer;
    }
    :deep(.is-dotfile-row .table-file-name),
    :deep(.is-dotfile-row .table-file-icon) {
      opacity: 0.65;
    }
  }
}

.file-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 10px 6px 8px;
  border: 1px solid transparent;
  border-radius: 6px;
  cursor: pointer;
  user-select: none;
  transition: background-color 0.15s, border-color 0.15s;
  &:hover {
    background-color: var(--el-fill-color-light);
  }
  &.is-selected {
    background-color: var(--el-color-primary-light-9);
    border-color: var(--el-color-primary-light-5);
  }
  &.is-dotfile {
    opacity: 0.65;
  }
  &-icon {
    width: 46px;
    height: 52px;
    margin-bottom: 6px;
    flex-shrink: 0;
  }
  &-name {
    width: 100%;
    text-align: center;
    font-size: 12px;
    line-height: 1.35;
    color: var(--el-text-color-primary);
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
    word-break: break-all;
  }
}

.table-name-cell {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.table-file-icon {
  width: 20px;
  height: 20px;
  flex-shrink: 0;
}

.table-file-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.table-uploading-tag {
  flex-shrink: 0;
}

.table-mono {
  font-family: Consolas, Menlo, Monaco, monospace;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.table-actions {
  display: inline-flex;
  align-items: center;
  justify-content: flex-end;
  gap: 4px;
}

.table-action-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  padding: 0;
  border: none;
  border-radius: 4px;
  background: transparent;
  color: var(--el-text-color-regular);
  cursor: pointer;
  &:hover {
    background-color: var(--el-fill-color);
    color: var(--el-color-primary);
  }
}

.sftp-contextmenu {
  position: absolute;
  z-index: 1000;
  min-width: 136px;
  margin: 0;
  padding: 4px 0;
  list-style: none;
  background-color: var(--el-bg-color-overlay);
  border: 1px solid var(--el-border-color-light);
  border-radius: 6px;
  box-shadow: var(--el-box-shadow-light);
  font-size: 13px;
  color: var(--el-text-color-regular);
  li {
    padding: 7px 14px;
    cursor: pointer;
    transition: background-color 0.12s, color 0.12s;
    &:hover {
      background-color: var(--el-fill-color-light);
      color: var(--el-color-primary);
    }
    &.is-link-item {
      padding: 0;
      a {
        display: block;
        padding: 7px 14px;
        color: inherit;
      }
    }
    &.is-danger {
      color: var(--el-color-danger);
      &:hover {
        background-color: var(--el-color-danger-light-9);
        color: var(--el-color-danger);
      }
    }
  }
}

.footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  width: 100%;
  height: 32px;
  padding: 0 12px;
  flex-shrink: 0;
  border-top: 1px solid var(--el-border-color-light);
  background-color: var(--el-fill-color-lighter);
  font-size: 12px;
  color: var(--el-text-color-secondary);
  &-count {
    flex-shrink: 0;
  }
  &-muted {
    color: var(--el-text-color-placeholder);
  }
  &-selected {
    display: flex;
    align-items: center;
    gap: 12px;
    min-width: 0;
  }
  &-name {
    color: var(--el-text-color-primary);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    max-width: 280px;
  }
  &-meta {
    font-family: Consolas, Menlo, Monaco, monospace;
    flex-shrink: 0;
  }
}

@media only screen and (max-device-width: 768px) {
  .operator {
    flex-wrap: wrap;
    &-search {
      width: 140px;
    }
  }
}
</style>

<style lang="scss">
.sftp-sort-item.is-active {
  color: var(--el-color-primary) !important;
  font-weight: 600;
}
</style>
