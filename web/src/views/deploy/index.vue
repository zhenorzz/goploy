<template>
  <el-row class="app-container">
    <div class="app-bar deploy-toolbar">
      <div class="status-tabs">
        <button
          type="button"
          class="status-tab"
          :class="{ 'is-active': searchProject.deployState === undefined }"
          @click="searchProject.deployState = undefined"
        >
          <span>{{ $t('deployPage.all') }}</span>
          <span class="status-tab-count">{{ statusSummary.total }}</span>
        </button>
        <button
          type="button"
          class="status-tab"
          :class="{
            'is-active': searchProject.deployState === DeployState.Deploying,
          }"
          @click="toggleStateFilter(DeployState.Deploying)"
        >
          <span class="status-dot is-deploying" />
          <span>{{ $t('deployPage.deploying') }}</span>
          <span class="status-tab-count">{{ statusSummary.deploying }}</span>
        </button>
        <button
          type="button"
          class="status-tab"
          :class="{
            'is-active': searchProject.deployState === DeployState.Success,
          }"
          @click="toggleStateFilter(DeployState.Success)"
        >
          <span class="status-dot is-success" />
          <span>{{ $t('success') }}</span>
          <span class="status-tab-count">{{ statusSummary.success }}</span>
        </button>
        <button
          type="button"
          class="status-tab"
          :class="{
            'is-active': searchProject.deployState === DeployState.Fail,
          }"
          @click="toggleStateFilter(DeployState.Fail)"
        >
          <span class="status-dot is-fail" />
          <span>{{ $t('fail') }}</span>
          <span class="status-tab-count">{{ statusSummary.fail }}</span>
        </button>
      </div>

      <div class="deploy-filters">
        <el-input
          v-model="searchProject.name"
          clearable
          :prefix-icon="Search"
          style="width: 200px"
          :placeholder="$t('deployPage.filterNamePlaceholder')"
        />
        <el-select
          v-model="searchProject.environment"
          style="width: 112px"
          :placeholder="$t('environment')"
          clearable
        >
          <el-option :label="$t('envOption[1]')" :value="1" />
          <el-option :label="$t('envOption[2]')" :value="2" />
          <el-option :label="$t('envOption[3]')" :value="3" />
          <el-option :label="$t('envOption[4]')" :value="4" />
        </el-select>
        <el-popover placement="bottom-end" :width="220" trigger="click">
          <template #reference>
            <el-button
              class="filter-btn"
              :class="{ 'is-active': activeFilterCount > 0 }"
            >
              <el-icon><Filter /></el-icon>
              <span>{{ $t('deployPage.filter') }}</span>
              <span v-if="activeFilterCount" class="filter-count">
                {{ activeFilterCount }}
              </span>
            </el-button>
          </template>
          <div class="filter-panel">
            <el-select
              v-model="searchProject.label"
              :teleported="false"
              :max-collapse-tags="1"
              multiple
              collapse-tags
              collapse-tags-tooltip
              :placeholder="$t('deployPage.filterLabelPlaceholder')"
              clearable
            >
              <el-option
                v-for="item in labelList"
                :key="item"
                :label="item"
                :value="item"
              />
            </el-select>
            <el-select
              v-model="searchProject.pin"
              :teleported="false"
              :placeholder="$t('deployPage.pinPlaceholder')"
              clearable
            >
              <el-option :label="$t('deployPage.pin')" :value="true" />
              <el-option :label="$t('deployPage.unpinned')" :value="false" />
            </el-select>
            <el-select
              v-model="searchProject.sort"
              :teleported="false"
              :placeholder="$t('deployPage.sortPlaceholder')"
              clearable
              @change="sortChange"
            >
              <el-option :label="$t('deployPage.sortIdAsc')" value="idAsc" />
              <el-option :label="$t('deployPage.sortIdDesc')" value="idDesc" />
              <el-option
                :label="$t('deployPage.sortNameAsc')"
                value="nameAsc"
              />
              <el-option
                :label="$t('deployPage.sortNameDesc')"
                value="nameDesc"
              />
              <el-option :label="$t('deployPage.sortEnvAsc')" value="envAsc" />
              <el-option
                :label="$t('deployPage.sortEnvDesc')"
                value="envDesc"
              />
            </el-select>
          </div>
        </el-popover>
        <el-tooltip :content="$t('serverPage.refresh')" placement="bottom">
          <el-button
            :loading="listLoading"
            :icon="Refresh"
            @click="refreshList"
          />
        </el-tooltip>
      </div>
    </div>

    <el-row v-loading="listLoading" class="app-table">
      <div
        v-if="!listLoading && tablePage.list.length === 0"
        class="deploy-empty"
      >
        <el-empty :description="$t('serverPage.sftpNoResult')" />
      </div>
      <el-scrollbar
        v-else
        ref="scrollbarRef"
        style="width: 100%"
        @end-reached="load"
      >
        <div class="deploy-grid">
          <div
            v-for="row in tablePage.list"
            :key="row.id"
            class="deploy-card"
            :class="[
              getCardStateClass(row.deployState),
              { 'is-pinned': row.pin },
            ]"
          >
            <div class="card-header">
              <div class="card-title">
                <a
                  v-if="isLink(row.name)"
                  :href="row.name"
                  target="_blank"
                  rel="noopener noreferrer"
                  :title="row.name"
                  class="card-title-link"
                >
                  <span class="card-title-link-text">{{ row.name }}</span>
                  <el-icon class="card-title-link-icon"><Link /></el-icon>
                </a>
                <span v-else class="card-title-text" :title="row.name">
                  {{ row.name }}
                </span>
                <span class="card-title-id">#{{ row.id }}</span>
                <span
                  class="env-badge"
                  :class="getEnvClass(row.environment || 0)"
                >
                  {{ $t(`envOption[${row.environment || 0}]`) }}
                </span>
              </div>

              <el-tooltip
                :content="
                  row.pin ? $t('deployPage.unpin') : $t('deployPage.pin')
                "
                placement="top"
              >
                <button
                  type="button"
                  class="card-pin-btn"
                  :class="{ 'is-pinned': row.pin }"
                  @click="togglePinCard(row)"
                >
                  <svg-icon icon-class="pin" />
                </button>
              </el-tooltip>
            </div>

            <div
              class="card-build-bar"
              :class="getStatusPillClass(row.deployState)"
            >
              <el-tooltip
                :disabled="!row.liveMessage"
                :content="row.liveMessage"
                placement="top"
              >
                <span
                  class="build-status"
                  :class="getStatusPillClass(row.deployState)"
                >
                  <el-icon
                    v-if="row.deployState === DeployState.Success"
                    class="status-icon"
                  >
                    <SuccessFilled />
                  </el-icon>
                  <el-icon
                    v-else-if="row.deployState === DeployState.Fail"
                    class="status-icon"
                  >
                    <CircleCloseFilled />
                  </el-icon>
                  <span
                    v-else
                    class="status-dot"
                    :class="getStatusPillClass(row.deployState)"
                  />
                  <span class="build-status-text">
                    {{ getDeployTagText(row) }}
                  </span>
                </span>
              </el-tooltip>

              <span class="build-divider" />

              <div class="build-refs">
                <span class="build-ref is-branch" :title="row.branch">
                  <svg-icon class="build-ref-icon" icon-class="branch" />
                  <RepoURL
                    style="font-size: 12px"
                    :url="row.url"
                    :suffix="'/tree/' + row.branch.split('/').pop()"
                    :text="row.branch"
                  />
                </span>
                <span v-if="row.commit" class="build-ref is-commit">
                  <svg-icon class="build-ref-icon" icon-class="gitCommit" />
                  <RepoURL
                    style="font-size: 12px"
                    :url="row.url"
                    :suffix="'/commit/' + row.commit"
                    :text="row.commit.substring(0, 6)"
                  />
                </span>
              </div>

              <el-tooltip
                v-if="splitLabels(row.label).length"
                effect="dark"
                :content="splitLabels(row.label).join(' / ')"
                placement="top"
              >
                <span class="card-labels">
                  <span
                    v-for="tag in splitLabels(row.label).slice(0, 2)"
                    :key="tag"
                    class="card-label"
                  >
                    {{ tag }}
                  </span>
                  <span
                    v-if="splitLabels(row.label).length > 2"
                    class="card-label is-more"
                  >
                    +{{ splitLabels(row.label).length - 2 }}
                  </span>
                </span>
              </el-tooltip>
            </div>

            <div class="card-footer">
              <div class="card-actions">
                <Button
                  v-if="row.deployState === DeployState.Deploying"
                  :permissions="[pms.DeployResetState]"
                  type="danger"
                  plain
                  size="small"
                  class="card-btn"
                  @click="resetState(row)"
                >
                  {{ $t('deployPage.resetState') }}
                </Button>
                <Button
                  v-else
                  :permissions="[pms.DeployProject]"
                  size="small"
                  :icon="Promotion"
                  class="card-btn is-primary-soft"
                  @click="publish(row)"
                >
                  {{ $t('deploy') }}
                </Button>
                <Button
                  size="small"
                  :icon="Document"
                  class="card-btn is-secondary"
                  :permissions="[pms.DeployDetail]"
                  @click="handleDetail(row)"
                >
                  {{ $t('detail') }}
                </Button>
                <el-dropdown
                  trigger="click"
                  @command="(funcName) => commandFunc[funcName](row)"
                >
                  <el-button size="small" class="card-btn is-ghost">
                    {{ $t('func') }}
                    <el-icon class="el-icon--right">
                      <ArrowDown />
                    </el-icon>
                  </el-button>
                  <template #dropdown>
                    <el-dropdown-menu
                      style="min-width: 100px; text-align: center"
                    >
                      <DropdownItem
                        :permissions="[pms.DeployTask]"
                        command="handleTaskCommand"
                      >
                        {{ $t('deployPage.taskDeploy') }}
                      </DropdownItem>
                      <DropdownItem
                        :permissions="[pms.FileCompare]"
                        command="handleFileCompareCommand"
                      >
                        {{ $t('deployPage.fileCompare') }}
                      </DropdownItem>
                      <DropdownItem
                        :permissions="[pms.FileSync]"
                        command="handleFileSyncCommand"
                      >
                        {{ $t('deployPage.fileSync') }}
                      </DropdownItem>
                      <DropdownItem
                        :permissions="[pms.ProcessManager]"
                        command="handleProcessManagerCommand"
                      >
                        {{ $t('deployPage.processManager') }}
                      </DropdownItem>
                      <DropdownItem
                        v-if="row.review === 1"
                        :permissions="[pms.DeployReview]"
                        command="handleReviewCommand"
                      >
                        {{ $t('deployPage.reviewDeploy') }}
                      </DropdownItem>
                    </el-dropdown-menu>
                  </template>
                </el-dropdown>
              </div>

              <el-tooltip
                v-if="row.updateTime"
                :content="row.updateTime"
                placement="top"
              >
                <span class="card-time">
                  <svg-icon class="card-time-icon" icon-class="publishTime" />
                  <span>{{ formatShortTime(row.updateTime) }}</span>
                </span>
              </el-tooltip>
            </div>
          </div>
        </div>
      </el-scrollbar>
    </el-row>

    <TheDetailDialog
      v-model="dialogVisible"
      :project-row="selectedItem"
      :on-rebuilt="handleRebuilt"
    />
    <TheCommitListDialog
      v-model="commitDialogVisible"
      :project-row="selectedItem"
      @cancel="handleCancelSelectCommit"
    >
      <template #tableOP="scope">
        <Button
          type="primary"
          size="small"
          :permissions="[pms.DeployProject]"
          @click="selectCommit(scope.row)"
        >
          {{ $t('select') }}
        </Button>
      </template>
    </TheCommitListDialog>
    <TheTaskListDialog
      v-model="taskListDialogVisible"
      :project-row="selectedItem"
    />
    <el-dialog
      v-model="publishDialogVisible"
      :title="publishFormProps.title"
      class="publish-dialog"
      align-center
      width="460px"
      :fullscreen="appStore.isMobile"
    >
      <template #header>
        <div class="publish-dialog-title">
          <span>{{ selectedItem.name }}</span>
          <span
            class="env-badge"
            :class="getEnvClass(selectedItem.environment || 0)"
          >
            {{ $t(`envOption[${selectedItem.environment || 0}]`) }}
          </span>
        </div>
      </template>
      <el-row>
        <el-row v-if="selectedItem.deployState === DeployState.Uninitialized">
          {{ $t('initial') }}
        </el-row>
        <div
          v-if="publishFormProps.customVariables?.length"
          class="publish-var-list"
        >
          <div
            v-for="(variable, index) in publishFormProps.customVariables"
            :key="variable.name || index"
            class="publish-var-item"
          >
            <code class="publish-var-item-name"
              >${{ '{' + variable.name + '}' }}</code
            >
            <el-select
              v-if="variable.type == 'list'"
              v-model="variable.value"
              class="publish-var-item-control"
            >
              <el-option
                v-for="item in selectedItem.script.customVariables[index].value
                  .split(/[,，]/)
                  .map((v) => v.trim())
                  .filter(Boolean)"
                :key="item"
                :label="item"
                :value="item"
              />
            </el-select>
            <el-input
              v-else
              v-model.trim="variable.value"
              class="publish-var-item-control"
              autocomplete="off"
              :placeholder="$t('deployPage.variablePlaceholder')"
            />
          </div>
        </div>
        <el-row
          v-if="selectedItem.deployState !== DeployState.Uninitialized"
          style="width: 100%"
        >
          <el-checkbox
            v-model="publishFormProps.selectCommit"
            :label="
              $t('deployPage.selectCommit', { branch: selectedItem.branch })
            "
            @change="handleSelectCommit"
          />
          <el-row
            v-show="publishFormProps.selectCommit && publishFormProps.commit"
            style="width: 100%; padding-left: 24px; font-size: 12px"
          >
            {{ publishFormProps.branch }}
            {{ publishFormProps.commit.substring(0, 8) }}
          </el-row>
        </el-row>
        <el-row
          v-if="selectedItem.deployState !== DeployState.Uninitialized"
          style="width: 100%; margin-top: 10px"
        >
          <el-checkbox
            v-model="publishFormProps.selectServer"
            :label="$t('deployPage.selectServer')"
            @change="handleSelectServer"
          />
          <el-row
            v-show="publishFormProps.selectServer"
            style="width: 100%; padding-left: 24px"
          >
            <el-checkbox-group v-model="publishFormProps.serverIds">
              <el-checkbox
                v-for="item in publishFormProps.serverOption"
                :key="item.serverId"
                :value="item.serverId"
              >
                {{
                  item.server.name +
                  (item.server.description
                    ? `(${item.server.description})`
                    : '')
                }}
              </el-checkbox>
            </el-checkbox-group>
          </el-row>
        </el-row>
      </el-row>
      <template #footer>
        <el-button @click="publishDialogVisible = false">
          {{ $t('cancel') }}
        </el-button>
        <el-button
          :loading="publishFormProps.disabled"
          type="primary"
          @click="publishFormProps.func"
        >
          {{ $t('confirm') }}
        </el-button>
      </template>
    </el-dialog>
    <TheReviewListDialog
      v-model="reviewListDialogVisible"
      :project-row="selectedItem"
    />
    <TheFileCompareDialog
      v-model="fileCompareDialogVisible"
      :project-row="selectedItem"
    />
    <TheProcessManagerDialog
      v-model="processManagerDialogVisible"
      :project-row="selectedItem"
    />
    <TheFileSyncDialog
      v-model="fileSyncDialogVisible"
      :project-id="selectedItem.id"
    />
  </el-row>
</template>

<script lang="ts" setup>
import pms from '@/permission'
import { Button, DropdownItem } from '@/components/Permission'
import {
  Link,
  ArrowDown,
  Refresh,
  Search,
  Promotion,
  Document,
  Filter,
  SuccessFilled,
  CircleCloseFilled,
} from '@element-plus/icons-vue'
import {
  DeployState,
  DeployList,
  DeployPublish,
  DeployResetState,
} from '@/api/deploy'
import { ProjectServerList, ProjectData, LabelList } from '@/api/project'
import RepoURL from '@/components/RepoURL/index.vue'
import { isLink, parseTime, deepClone } from '@/utils'
import TheDetailDialog from './TheDetailDialog.vue'
import TheCommitListDialog from './TheCommitListDialog.vue'
import TheTaskListDialog from './TheTaskListDialog.vue'
import TheReviewListDialog from './TheReviewListDialog.vue'
import TheProcessManagerDialog from './TheProcessManagerDialog.vue'
import TheFileCompareDialog from './TheFileCompareDialog.vue'
import TheFileSyncDialog from './TheFileSyncDialog.vue'
import { computed, nextTick, onMounted, watch, ref } from 'vue'
import type { ScrollbarDirection, ScrollbarInstance } from 'element-plus'
import { CommitData } from '@/api/repository'
import { useAppStore } from '@/store/modules/app'
import { useWebsocketStore } from '@/store/modules/websocket'
import { useI18n } from 'vue-i18n'

defineOptions({ name: 'DeployIndex' })

interface DeployCardItem extends ProjectData {
  pin?: boolean
  liveMessage: string
  commit?: string
  progressPercentage?: number
  [key: string]: any
}

const { t } = useI18n()
const appStore = useAppStore()
const websocketStore = useWebsocketStore()
const commitDialogVisible = ref(false)
const taskListDialogVisible = ref(false)
const fileSyncDialogVisible = ref(false)
const fileCompareDialogVisible = ref(false)
const processManagerDialogVisible = ref(false)
const reviewListDialogVisible = ref(false)
const publishDialogVisible = ref(false)
const dialogVisible = ref(false)
const listLoading = ref(false)
const stickList = ref(getStick())
const searchProject = ref<{
  sort: string
  name: string
  environment: number | undefined
  label: string[]
  pin: boolean | undefined
  deployState: number | undefined
}>({
  sort: getSort(),
  name: '',
  environment: undefined,
  label: [],
  pin: undefined,
  deployState: undefined,
})

const selectedItem = ref({} as ProjectData)
const scrollbarRef = ref<ScrollbarInstance>()
const noMore = computed(
  () => tablePage.value.total === tablePage.value.list.length
)
const tableData = ref<DeployCardItem[]>([])
const labelList = ref<string[]>([])
const pagination = ref({ page: 1, rows: 24 })

function createDefaultPublishForm() {
  return {
    disabled: false,
    title: '',
    customVariables: [] as ProjectData['script']['customVariables'],
    commit: '',
    branch: '',
    serverIds: [] as number[],
    selectCommit: false,
    selectServer: false,
    serverOption: [] as ProjectServerList['datagram']['list'],
    func: () => {
      ElMessage.error(t('deployPage.undefinedFunction'))
    },
  }
}

const publishFormProps = ref(createDefaultPublishForm())

const statusSummary = computed(() => {
  let deploying = 0
  let success = 0
  let fail = 0
  for (const item of tableData.value) {
    if (item.deployState === DeployState.Deploying) deploying++
    else if (item.deployState === DeployState.Success) success++
    else if (item.deployState === DeployState.Fail) fail++
  }
  return {
    total: tableData.value.length,
    deploying,
    success,
    fail,
  }
})

const activeFilterCount = computed(
  () =>
    (searchProject.value.label.length > 0 ? 1 : 0) +
    (typeof searchProject.value.pin === 'boolean' ? 1 : 0)
)

const tablePage = computed(() => {
  let _tableData = tableData.value
  const keyword = searchProject.value.name.trim().toLowerCase()
  if (keyword) {
    _tableData = _tableData.filter((item) =>
      item.name.toLowerCase().includes(keyword)
    )
  }
  if (searchProject.value.environment) {
    _tableData = _tableData.filter(
      (item) => item.environment === Number(searchProject.value.environment)
    )
  }
  if (typeof searchProject.value.pin === 'boolean') {
    _tableData = _tableData.filter(
      (item) => Boolean(item.pin) === searchProject.value.pin
    )
  }
  if (searchProject.value.deployState !== undefined) {
    _tableData = _tableData.filter(
      (item) => item.deployState === searchProject.value.deployState
    )
  }
  if (searchProject.value.label.length > 0) {
    _tableData = _tableData.filter((item) => {
      if (!item.label) return false
      return item.label
        .split(',')
        .some((p: string) => searchProject.value.label.includes(p))
    })
  }
  return {
    list: _tableData.slice(0, pagination.value.page * pagination.value.rows),
    total: _tableData.length,
  }
})

function toggleStateFilter(state: number) {
  searchProject.value.deployState =
    searchProject.value.deployState === state ? undefined : state
}

function getCardStateClass(state: number) {
  if (state === DeployState.Deploying) return 'is-deploying'
  if (state === DeployState.Success) return 'is-success'
  if (state === DeployState.Fail) return 'is-fail'
  return ''
}

function getStatusPillClass(state: number) {
  if (state === DeployState.Deploying) return 'is-deploying'
  if (state === DeployState.Success) return 'is-success'
  if (state === DeployState.Fail) return 'is-fail'
  return 'is-idle'
}

function getEnvClass(env: number) {
  if (env === 1) return 'is-prod'
  if (env === 2) return 'is-pre'
  if (env === 3) return 'is-test'
  return 'is-dev'
}

function getDeployTagText(row: DeployCardItem) {
  if (row.deployState === DeployState.Deploying && row.liveMessage) {
    return row.liveMessage
  }
  if (row.deployState === DeployState.Success) return t('success')
  if (row.deployState === DeployState.Deploying)
    return t('deployPage.deploying')
  if (row.deployState === DeployState.Fail) return t('fail')
  return t('deployPage.notDeploy')
}

function formatShortTime(time?: string) {
  if (!time) return ''
  const match = time.match(/^(\d{4})-(\d{2}-\d{2}) (\d{2}:\d{2})/)
  if (!match) return time
  const currentYear = String(new Date().getFullYear())
  return match[1] === currentYear
    ? `${match[2]} ${match[3]}`
    : `${match[1].slice(2)}-${match[2]} ${match[3]}`
}

function splitLabels(label?: string): string[] {
  if (!label) return []
  return label
    .split(/[,，]/)
    .map((item) => item.trim())
    .filter(Boolean)
}

watch(
  searchProject,
  () => {
    pagination.value.page = 1
  },
  { deep: true }
)
watch(
  () => [tablePage.value.list.length, tablePage.value.total],
  fillScrollbar,
  { flush: 'post' }
)
onMounted(fillScrollbar)
interface PendingWsUpdate {
  deployState: number
  liveMessage: string
  ext?: Record<string, unknown>
  publisherName: string
  updateTime: string
}

let listRequestSeq = 0
let inFlightListRequests = 0
const pendingWsUpdates = new Map<number, PendingWsUpdate>()

function applyWsUpdate(target: DeployCardItem, update: PendingWsUpdate) {
  target.deployState = update.deployState
  target.liveMessage = update.liveMessage
  if (update.ext) {
    Object.assign(target, update.ext)
  }
  target.publisherName = update.publisherName
  target.updateTime = update.updateTime
}

watch(
  () => websocketStore.message,
  function (response) {
    if (response.type !== 1) {
      return
    }
    const data = response.message
    const cleanMessage = sanitizeMessage(data.message)
    const update: PendingWsUpdate = {
      deployState: data['state'],
      liveMessage: data['state'] === DeployState.Deploying ? cleanMessage : '',
      ext: data['ext'],
      publisherName: data.username,
      updateTime: parseTime(new Date().getTime()),
    }
    if (inFlightListRequests > 0) {
      pendingWsUpdates.set(data.projectId, update)
    }
    const projectIndex = tableData.value.findIndex(
      (element) => element.id === data.projectId
    )
    if (projectIndex !== -1) {
      applyWsUpdate(tableData.value[projectIndex], update)
    }
  }
)

watch(
  () => websocketStore.reconnectCount,
  (count) => {
    if (count > 0) {
      getList()
    }
  }
)

refreshList()

function refreshList() {
  getList()
  getLabelList()
}

function getList() {
  const reqSeq = ++listRequestSeq
  inFlightListRequests += 1
  listLoading.value = true
  new DeployList()
    .request()
    .then((response) => {
      if (reqSeq !== listRequestSeq) {
        return
      }
      const existingById = new Map<number, DeployCardItem>(
        tableData.value.map((row) => [row.id, row])
      )
      tableData.value = response.data.list.map((item) => {
        const fresh: DeployCardItem = {
          ...item,
          liveMessage: '',
        }
        if (fresh.publishExt) {
          try {
            Object.assign(fresh, JSON.parse(fresh.publishExt))
          } catch {
            // ignore non-json publishExt for uninitialized projects
          }
        }
        const existing = existingById.get(item.id)
        if (existing) {
          for (const key of Object.keys(existing)) {
            if (!(key in fresh)) {
              delete (existing as Record<string, unknown>)[key]
            }
          }
          Object.assign(existing, fresh)
        }
        const target = existing ?? fresh
        const pending = pendingWsUpdates.get(item.id)
        if (pending) {
          applyWsUpdate(target, pending)
        }
        return target
      })
      sortChange(searchProject.value.sort)
    })
    .finally(() => {
      inFlightListRequests = Math.max(0, inFlightListRequests - 1)
      if (inFlightListRequests === 0) {
        pendingWsUpdates.clear()
      }
      if (reqSeq === listRequestSeq) {
        listLoading.value = false
      }
    })
}

function getLabelList() {
  new LabelList().request().then((response) => {
    labelList.value = response.data.list
  })
}

function stickChange() {
  tableData.value = tableData.value.map((_) => {
    _.pin = false
    return _
  })
  for (const stickId of [...stickList.value].reverse()) {
    const moveIndex = tableData.value.findIndex((_) => _.id == stickId)
    if (moveIndex > -1) {
      const moveItem = tableData.value.splice(moveIndex, 1)
      moveItem[0].pin = true
      tableData.value = moveItem.concat(tableData.value)
    }
  }
}

function sortChange(sort: string) {
  setSort(sort)
  let prop: string
  let order: string

  switch (sort) {
    case 'idAsc':
      prop = 'id'
      order = 'asc'
      break
    case 'idDesc':
      prop = 'id'
      order = 'desc'
      break
    case 'nameAsc':
      prop = 'name'
      order = 'asc'
      break
    case 'nameDesc':
      prop = 'name'
      order = 'desc'
      break
    case 'envAsc':
      prop = 'environment'
      order = 'asc'
      break
    case 'envDesc':
      prop = 'environment'
      order = 'desc'
      break
    default:
      prop = 'id'
      order = 'desc'
      break
  }
  tableData.value = tableData.value.sort(
    (row1: DeployCardItem, row2: DeployCardItem): number => {
      let val1 = row1[prop]
      let val2 = row2[prop]
      if (order === 'desc') {
        val1 = row2[prop]
        val2 = row1[prop]
      }
      if (val1 < val2) {
        return -1
      } else if (val1 > val2) {
        return 1
      } else {
        return 0
      }
    }
  )
  stickChange()
}

function load(direction: ScrollbarDirection) {
  if (direction !== 'bottom' || noMore.value) {
    return
  }
  pagination.value.page++
}

let fillScheduled = false
function fillScrollbar() {
  if (fillScheduled) {
    return
  }
  fillScheduled = true
  nextTick(() => {
    fillScheduled = false
    const wrap = scrollbarRef.value?.wrapRef
    if (
      !wrap ||
      wrap.clientHeight === 0 ||
      noMore.value ||
      wrap.scrollHeight > wrap.clientHeight
    ) {
      return
    }
    pagination.value.page++
  })
}

function handleDetail(data: ProjectData) {
  selectedItem.value = data
  dialogVisible.value = true
}

function handleRebuilt() {
  const projectIndex = tableData.value.findIndex(
    (element) => element.id === selectedItem.value.id
  )
  if (projectIndex !== -1) {
    tableData.value[projectIndex].deployState = DeployState.Deploying
  }
}

function handleSelectCommit() {
  if (!publishFormProps.value.selectCommit) {
    publishFormProps.value.branch = ''
    publishFormProps.value.commit = ''
    return
  }
  commitDialogVisible.value = true
}

function handleSelectServer() {
  if (!publishFormProps.value.selectServer) {
    publishFormProps.value.serverIds = []
    return
  }
  new ProjectServerList({ id: selectedItem.value.id })
    .request()
    .then((response) => {
      publishFormProps.value.serverOption = response.data.list
    })
}

function handleCancelSelectCommit() {
  publishFormProps.value.branch = ''
  publishFormProps.value.commit = ''
  publishFormProps.value.selectCommit = false
}

function togglePinCard(data: DeployCardItem) {
  if (data.pin) {
    stickList.value = stickList.value.filter((id) => id != data.id)
  } else {
    stickList.value = [
      data.id,
      ...stickList.value.filter((id) => id != data.id),
    ]
  }
  setStick(JSON.stringify(stickList.value))
  stickChange()
}

const commandFunc: { [K: string]: (data: ProjectData) => void } = {
  handleTaskCommand,
  handleFileCompareCommand,
  handleFileSyncCommand,
  handleProcessManagerCommand,
  handleReviewCommand,
}

function handleTaskCommand(data: ProjectData) {
  selectedItem.value = data
  taskListDialogVisible.value = true
}

function handleFileCompareCommand(data: ProjectData) {
  selectedItem.value = data
  fileCompareDialogVisible.value = true
}

function handleFileSyncCommand(data: ProjectData) {
  selectedItem.value = data
  fileSyncDialogVisible.value = true
}

function handleProcessManagerCommand(data: ProjectData) {
  selectedItem.value = data
  processManagerDialogVisible.value = true
}

function handleReviewCommand(data: ProjectData) {
  selectedItem.value = data
  reviewListDialogVisible.value = true
}

function selectCommit(data: CommitData) {
  publishFormProps.value.branch = data.branch
  publishFormProps.value.commit = data.commit
  commitDialogVisible.value = false
}

function publish(data: ProjectData) {
  restorePublishForm()
  selectedItem.value = deepClone(data)
  const customVariables = data.script.customVariables
  publishFormProps.value.customVariables =
    customVariables &&
    customVariables.map((item) => ({
      ...item,
      value: item.type === 'list' ? '' : item.value,
    }))
  publishDialogVisible.value = true

  const env = t(`envOption[${data.environment}]`)
  publishFormProps.value.title = `${data.name} - ${env}`
  publishFormProps.value.func = () => {
    publishFormProps.value.disabled = true
    new DeployPublish({
      projectId: data.id,
      commit: publishFormProps.value.commit,
      branch: publishFormProps.value.branch,
      customVariables: publishFormProps.value.customVariables,
      serverIds: publishFormProps.value.serverIds,
    })
      .request()
      .then(() => {
        publishDialogVisible.value = false
        const projectIndex = tableData.value.findIndex(
          (element) => element.id === data.id
        )
        if (projectIndex !== -1) {
          tableData.value[projectIndex].deployState = DeployState.Deploying
        }
      })
      .finally(() => {
        publishFormProps.value.disabled = false
      })
  }
}

function resetState(data: ProjectData) {
  ElMessageBox.confirm(t('deployPage.resetStateTips'), t('tips'), {
    confirmButtonText: t('confirm'),
    cancelButtonText: t('cancel'),
    type: 'warning',
  })
    .then(() => {
      new DeployResetState({ projectId: data.id }).request().then(() => {
        const projectIndex = tableData.value.findIndex(
          (element) => element.id === data.id
        )
        if (projectIndex !== -1) {
          tableData.value[projectIndex].deployState = DeployState.Uninitialized
          tableData.value[projectIndex].progressPercentage = 0
          tableData.value[projectIndex].liveMessage = ''
        }
      })
    })
    .catch(() => {})
}

function sanitizeMessage(detail: string) {
  return detail ? detail.replace(/\r?\n+/g, ' ').trim() : ''
}

function getSort(): string {
  return localStorage.getItem('deploy-sort') || 'idDesc'
}

function setSort(value: string) {
  localStorage.setItem('deploy-sort', value || 'idDesc')
}

function getStick(): number[] {
  const stickStr = localStorage.getItem('deploy-stick')
  if (stickStr) {
    try {
      return JSON.parse(stickStr)
    } catch {
      return []
    }
  }
  return []
}

function setStick(value: string) {
  localStorage.setItem('deploy-stick', value)
}

function restorePublishForm() {
  publishFormProps.value = createDefaultPublishForm()
}
</script>

<style lang="scss">
.publish-dialog {
  .el-dialog__header {
    padding: 18px 18px 10px 18px;
    margin-right: 0;
  }
  .el-dialog__body {
    padding: 10px 18px;
  }
  .el-dialog__footer {
    padding: 10px 18px 16px;
  }
}
</style>

<style lang="scss" scoped>
.deploy-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.status-tabs {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  padding: 3px;
  border-radius: var(--radius-lg);
  background-color: var(--el-fill-color);
  border: 1px solid var(--el-border-color-light);
}

.status-tab {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 26px;
  padding: 0 10px;
  border: none;
  border-radius: var(--radius-md);
  background: transparent;
  color: var(--el-text-color-regular);
  font-size: 12px;
  cursor: pointer;
  transition: background-color 0.15s, color 0.15s, box-shadow 0.15s;
  &:hover {
    color: var(--el-text-color-primary);
  }
  &.is-active {
    background-color: var(--el-bg-color);
    color: var(--el-text-color-primary);
    font-weight: 600;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
  }
  &-count {
    font-family: Consolas, Menlo, Monaco, monospace;
    font-size: 11px;
    color: var(--el-text-color-secondary);
  }
}

.deploy-filters {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.filter-btn.is-active {
  color: var(--el-color-primary);
  border-color: var(--el-color-primary-light-5);
}

.filter-count {
  min-width: 16px;
  height: 16px;
  margin-left: 6px;
  padding: 0 4px;
  border-radius: var(--radius-pill);
  background-color: var(--el-color-primary);
  color: #fff;
  font-size: 11px;
  line-height: 16px;
  text-align: center;
}

.filter-panel {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.deploy-empty {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.deploy-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 14px;
  padding: 2px 2px 14px;
}

.deploy-card {
  position: relative;
  display: flex;
  flex-direction: column;
  padding: 14px 16px;
  border-radius: var(--radius-xl);
  background-color: var(--el-bg-color);
  border: 1px solid var(--el-border-color-light);
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.04),
    0 2px 6px rgba(15, 23, 42, 0.02);
  transition: border-color 0.18s ease, box-shadow 0.18s ease,
    transform 0.18s ease;
  overflow: hidden;
  &:hover {
    border-color: var(--el-border-color);
    transform: translateY(-1px);
    box-shadow: 0 8px 20px rgba(15, 23, 42, 0.08);
    .card-pin-btn {
      opacity: 1;
    }
  }
  &.is-deploying {
    border-color: var(--el-color-warning-light-5);
    &::before {
      content: '';
      position: absolute;
      top: 0;
      left: 0;
      right: 0;
      height: 2px;
      background: linear-gradient(
        90deg,
        transparent,
        var(--el-color-warning),
        transparent
      );
      background-size: 200% 100%;
      animation: deploy-shimmer 1.6s linear infinite;
    }
  }
  &.is-fail {
    border-color: var(--el-color-danger-light-8);
    &:hover {
      border-color: var(--el-color-danger-light-5);
    }
  }
}

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.card-title {
  display: flex;
  align-items: center;
  gap: 7px;
  flex: 1;
  min-width: 0;
  &-text {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-size: 15px;
    font-weight: 600;
    color: var(--el-text-color-primary);
  }
  &-link {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    max-width: 100%;
    min-width: 0;
    overflow: hidden;
    font-size: 15px;
    font-weight: 600;
    color: var(--el-color-primary);
    text-decoration: none;
    &:hover {
      color: var(--el-color-primary-light-3);
    }
    &-text {
      min-width: 0;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    &-icon {
      flex-shrink: 0;
    }
  }
  &-id {
    font-family: Consolas, Menlo, Monaco, monospace;
    font-size: 12px;
    color: var(--el-text-color-placeholder);
    flex-shrink: 0;
  }
}

.env-badge {
  display: inline-flex;
  align-items: center;
  height: 20px;
  padding: 0 6px;
  border-radius: var(--radius-sm);
  font-size: 11px;
  font-weight: 500;
  line-height: 1;
  color: var(--el-text-color-regular);
  background-color: var(--el-fill-color);
  border: 1px solid var(--el-border-color-light);
  flex-shrink: 0;
  &.is-prod {
    color: var(--el-color-danger);
    background-color: var(--el-color-danger-light-9);
    border-color: var(--el-color-danger-light-7);
  }
  &.is-pre {
    color: var(--el-color-warning-dark-2);
    background-color: var(--el-color-warning-light-9);
    border-color: var(--el-color-warning-light-7);
  }
  &.is-test {
    color: var(--el-color-primary);
    background-color: var(--el-color-primary-light-9);
    border-color: var(--el-color-primary-light-7);
  }
}

.card-pin-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  padding: 0;
  border: none;
  border-radius: var(--radius-md);
  background: transparent;
  color: var(--el-text-color-placeholder);
  cursor: pointer;
  flex-shrink: 0;
  opacity: 0;
  transition: opacity 0.15s, background-color 0.15s, color 0.15s;
  &:hover {
    background-color: var(--el-fill-color-light);
    color: var(--el-color-warning);
  }
  &.is-pinned {
    opacity: 1;
    color: var(--el-color-warning);
    background-color: var(--el-color-warning-light-9);
  }
}

.card-build-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 12px;
  padding: 7px 10px;
  border-radius: var(--radius-lg);
  background-color: var(--el-fill-color-light);
  border: 1px solid var(--el-border-color-lighter);
  min-width: 0;
  &.is-fail {
    background-color: var(--el-color-danger-light-9);
    border-color: var(--el-color-danger-light-7);
  }
  &.is-deploying {
    background-color: var(--el-color-warning-light-9);
    border-color: var(--el-color-warning-light-7);
  }
}

.build-status {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 12px;
  font-weight: 500;
  max-width: 112px;
  flex-shrink: 0;
  .status-icon {
    font-size: 14px;
    flex-shrink: 0;
  }
  &-text {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  &.is-idle {
    color: var(--el-text-color-secondary);
  }
  &.is-deploying {
    color: var(--el-color-warning-dark-2);
    font-weight: 600;
    .status-dot {
      box-shadow: 0 0 0 2px var(--el-color-warning-light-7);
    }
  }
  &.is-success {
    color: var(--el-color-success-dark-2);
    .status-icon {
      color: var(--el-color-success);
    }
  }
  &.is-fail {
    color: var(--el-color-danger);
    font-weight: 600;
    .status-icon {
      color: var(--el-color-danger);
    }
  }
}

.build-divider {
  width: 1px;
  height: 12px;
  background-color: var(--el-border-color-light);
  flex-shrink: 0;
}

.build-refs {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
  min-width: 0;
}

.build-ref {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-family: Consolas, Menlo, Monaco, monospace;
  font-size: 12px;
  color: var(--el-text-color-regular);
  &-icon {
    color: var(--el-text-color-secondary);
    flex-shrink: 0;
  }
  &.is-branch {
    min-width: 0;
    overflow: hidden;
    :deep(.el-link) {
      display: block;
      max-width: 100%;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    :deep(.el-link__inner) {
      display: inline;
    }
  }
  &.is-commit {
    flex-shrink: 0;
    :deep(.el-link) {
      --el-link-text-color: var(--el-text-color-regular);
      --el-link-hover-text-color: var(--el-color-primary);
    }
  }
}

.card-time {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-family: Consolas, Menlo, Monaco, monospace;
  font-size: 12px;
  color: var(--el-text-color-secondary);
  flex-shrink: 0;
  &-icon {
    color: var(--el-text-color-placeholder);
    flex-shrink: 0;
  }
}

.card-labels {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
}

.card-label {
  max-width: 64px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 11px;
  line-height: 18px;
  padding: 0 5px;
  border-radius: var(--radius-sm);
  background-color: var(--el-bg-color);
  border: 1px solid var(--el-border-color-lighter);
  color: var(--el-text-color-secondary);
  &.is-more {
    padding: 0 4px;
    color: var(--el-text-color-placeholder);
  }
}

.card-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin: 12px -16px -14px;
  padding: 9px 16px;
  background-color: var(--el-fill-color-lighter);
  border-top: 1px solid var(--el-border-color-lighter);
}

.card-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  :deep(.el-button + .el-button) {
    margin-left: 0;
  }
}

.card-btn {
  border-radius: var(--radius-md);
  font-weight: 500;
  transition: background-color 0.15s ease, border-color 0.15s ease,
    color 0.15s ease, box-shadow 0.15s ease;
  &.is-primary-soft {
    --el-button-bg-color: var(--el-color-primary-light-9);
    --el-button-border-color: var(--el-color-primary-light-7);
    --el-button-text-color: var(--el-color-primary);
    --el-button-hover-bg-color: var(--el-color-primary);
    --el-button-hover-border-color: var(--el-color-primary);
    --el-button-hover-text-color: #ffffff;
    --el-button-active-bg-color: var(--el-color-primary-dark-2);
    --el-button-active-border-color: var(--el-color-primary-dark-2);
    --el-button-active-text-color: #ffffff;
  }
  &.is-secondary {
    --el-button-bg-color: var(--el-bg-color);
    --el-button-border-color: var(--el-border-color);
    --el-button-text-color: var(--el-text-color-primary);
    --el-button-hover-bg-color: var(--el-fill-color-light);
    --el-button-hover-border-color: var(--el-border-color-darker);
    --el-button-hover-text-color: var(--el-text-color-primary);
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.04);
  }
  &.is-ghost {
    padding: 0 7px;
    --el-button-bg-color: transparent;
    --el-button-border-color: transparent;
    --el-button-text-color: var(--el-text-color-regular);
    --el-button-hover-bg-color: var(--el-fill-color);
    --el-button-hover-border-color: transparent;
    --el-button-hover-text-color: var(--el-text-color-primary);
    --el-button-active-bg-color: var(--el-fill-color-dark);
    --el-button-active-border-color: transparent;
  }
}

.status-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  flex-shrink: 0;
  &.is-idle {
    background-color: var(--el-text-color-placeholder);
  }
  &.is-deploying {
    background-color: var(--el-color-warning);
    animation: deploy-pulse 1.2s ease-in-out infinite;
  }
  &.is-success {
    background-color: var(--el-color-success);
  }
  &.is-fail {
    background-color: var(--el-color-danger);
  }
}

.publish-dialog-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 600;
  font-size: 15px;
  color: var(--el-text-color-primary);
}

.publish-var-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
  width: 100%;
  margin-bottom: 12px;
}

.publish-var-item {
  display: grid;
  grid-template-columns: minmax(110px, auto) 1fr;
  align-items: center;
  gap: 10px;
  width: 100%;

  &-name {
    display: inline-flex;
    align-items: center;
    padding: 4px 8px;
    border-radius: var(--radius-sm);
    background: var(--el-fill-color-light);
    color: var(--el-text-color-primary);
    font-family: var(--font-mono);
    font-size: var(--font-size-xs);
    white-space: nowrap;
  }

  &-control {
    width: 100%;
  }
}

@keyframes deploy-shimmer {
  0% {
    background-position: 200% 0;
  }
  100% {
    background-position: -200% 0;
  }
}

@keyframes deploy-pulse {
  0%,
  100% {
    opacity: 1;
  }
  50% {
    opacity: 0.3;
  }
}
</style>
