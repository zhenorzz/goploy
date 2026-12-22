<template>
  <el-dialog
    v-model="dialogVisible"
    width="760px"
    align-center
    class="pm-dialog"
    :fullscreen="appStore.isMobile"
    :close-on-click-modal="false"
  >
    <template #header>
      <div class="pm-header">
        <span class="pm-header-title">{{
          $t('deployPage.processManager')
        }}</span>
        <span v-if="projectRow.name" class="pm-header-project">
          {{ projectRow.name }}
        </span>
        <span
          v-if="projectRow.environment"
          class="pm-env-badge"
          :class="getEnvClass(projectRow.environment)"
        >
          {{ $t(`envOption[${projectRow.environment}]`) }}
        </span>
      </div>
    </template>

    <div class="pm-body">
      <!-- Process selector toolbar -->
      <div class="pm-toolbar">
        <el-select
          v-model="projectProcessId"
          v-loading="processLoading"
          filterable
          class="pm-select"
          :placeholder="$t('select')"
          @change="handleProcessChange"
        >
          <el-option
            v-for="item in processOption"
            :key="item.id"
            :label="item.name"
            :value="item.id"
          >
            <div class="pm-option">
              <span class="pm-option-name">{{ item.name }}</span>
              <div class="pm-option-actions">
                <el-button
                  :type="pinedProcessIds.includes(item.id) ? 'warning' : 'info'"
                  text
                  size="small"
                  :icon="Paperclip"
                  @click.stop="handlePin(item)"
                />
                <el-button
                  type="primary"
                  text
                  size="small"
                  :icon="Edit"
                  @click.stop="handleEdit(item)"
                />
                <el-button
                  type="danger"
                  text
                  size="small"
                  :icon="Delete"
                  @click.stop="handleDelete(item.id)"
                />
              </div>
            </div>
          </el-option>
        </el-select>

        <div v-if="currentProcess" class="pm-toolbar-actions">
          <el-tooltip
            :content="
              isCurrentPinned ? $t('deployPage.unpin') : $t('deployPage.pin')
            "
            placement="top"
          >
            <el-button
              class="pm-icon-btn"
              :class="{ 'is-pinned': isCurrentPinned }"
              :icon="Paperclip"
              @click="handlePin(currentProcess)"
            />
          </el-tooltip>
          <el-tooltip :content="$t('edit')" placement="top">
            <el-button
              class="pm-icon-btn"
              :icon="Edit"
              @click="handleEdit(currentProcess)"
            />
          </el-tooltip>
          <el-tooltip :content="$t('delete')" placement="top">
            <el-button
              class="pm-icon-btn is-danger"
              :icon="Delete"
              @click="handleDelete(currentProcess.id)"
            />
          </el-tooltip>
        </div>

        <el-button
          class="pm-add-btn"
          :icon="Plus"
          @click="handleAdd"
        >
          {{ $t('add') }}
        </el-button>
      </div>

      <!-- Pinned quick-switch chips -->
      <div v-if="pinedProcessOption.length > 0" class="pm-pins">
        <button
          v-for="item in pinedProcessOption"
          :key="item.id"
          type="button"
          class="pm-pin-chip"
          :class="{ 'is-active': projectProcessId === item.id }"
          @click="handlePinProcessSelect(item.id)"
        >
          <el-icon :size="12"><Paperclip /></el-icon>
          <span>{{ item.name }}</span>
        </button>
      </div>

      <!-- Command preview strip -->
      <div v-if="currentProcess" class="pm-commands">
        <div
          v-for="cmd in commandSpecs"
          :key="cmd.key"
          class="pm-cmd-item"
          :class="{ 'is-empty': !currentProcess[cmd.key] }"
        >
          <span class="pm-cmd-tag" :class="`is-${cmd.key}`">{{ cmd.key }}</span>
          <el-tooltip
            :disabled="!currentProcess[cmd.key]"
            :content="currentProcess[cmd.key]"
            placement="top"
          >
            <code class="pm-cmd-code">
              {{ currentProcess[cmd.key] || '—' }}
            </code>
          </el-tooltip>
        </div>
      </div>

      <!-- Server list -->
      <div v-loading="tableLoading" class="pm-servers">
        <div class="pm-section-bar">
          <span class="pm-section-title">{{ $t('server') }}</span>
          <span class="pm-section-count">{{ tableData.length }}</span>
        </div>

        <div
          v-if="!processLoading && processOption.length === 0"
          class="pm-empty"
        >
          <el-empty :image-size="56" :description="$t('serverPage.sftpNoResult')">
            <el-button class="pm-add-btn" :icon="Plus" @click="handleAdd">
              {{ $t('add') }}
            </el-button>
          </el-empty>
        </div>

        <div
          v-else-if="!tableLoading && tableData.length === 0"
          class="pm-empty"
        >
          <el-empty :image-size="56" :description="$t('serverPage.sftpNoResult')" />
        </div>

        <div v-else class="pm-server-list">
          <div
            v-for="row in tableData"
            :key="row.serverId"
            class="pm-server-card"
            :class="{
              'is-expanded':
                Boolean(commandRes[row.serverId]) &&
                expandedServers[row.serverId],
            }"
          >
            <div class="pm-server-row">
              <div
                class="pm-server-info"
                :class="{ 'is-clickable': Boolean(commandRes[row.serverId]) }"
                @click="toggleExpand(row.serverId)"
              >
                <span
                  class="pm-expand-icon"
                  :class="{
                    'is-visible': Boolean(commandRes[row.serverId]),
                    'is-open': expandedServers[row.serverId],
                  }"
                >
                  <el-icon :size="13"><ArrowRight /></el-icon>
                </span>
                <div class="pm-server-meta">
                  <div class="pm-server-name-line">
                    <span class="pm-server-name">{{ row.server.name }}</span>
                    <span v-if="row.server.ip" class="pm-server-host">
                      {{ row.server.ip
                      }}{{ row.server.port ? `:${row.server.port}` : '' }}
                    </span>
                  </div>
                  <div v-if="commandRes[row.serverId]" class="pm-server-result">
                    <span
                      class="pm-result-badge"
                      :class="
                        commandRes[row.serverId].execRes
                          ? 'is-success'
                          : 'is-fail'
                      "
                    >
                      <span class="pm-result-dot" />
                      {{
                        commandRes[row.serverId].execRes
                          ? $t('success')
                          : $t('fail')
                      }}
                    </span>
                    <span
                      v-if="lastCmdByServer[row.serverId]"
                      class="pm-result-cmd"
                    >
                      {{ lastCmdByServer[row.serverId] }}
                    </span>
                    <span class="pm-result-time">
                      {{ commandRes[row.serverId].endTime }}
                    </span>
                  </div>
                </div>
              </div>

              <div class="pm-server-actions">
                <el-button
                  v-for="cmd in commandSpecs"
                  :key="cmd.key"
                  size="small"
                  class="pm-action-btn"
                  :class="`is-${cmd.key}`"
                  :loading="runningKey === `${row.serverId}:${cmd.key}`"
                  :disabled="
                    Boolean(runningKey) || !currentProcess?.[cmd.key]
                  "
                  @click="handleProcessCmd(row, cmd.key)"
                >
                  {{ cmd.key }}
                </el-button>
              </div>
            </div>

            <div
              v-if="
                commandRes[row.serverId]?.hasOwnProperty('execRes') &&
                expandedServers[row.serverId]
              "
              class="exec-expand"
            >
              <div
                class="exec-log-terminal"
                :class="{ 'is-error': !commandRes[row.serverId]?.execRes }"
              >
                <div class="exec-log-bar">
                  <div class="exec-log-bar-left">
                    <span
                      class="exec-status"
                      :class="
                        commandRes[row.serverId]?.execRes
                          ? 'is-success'
                          : 'is-fail'
                      "
                    >
                      {{
                        commandRes[row.serverId]?.execRes
                          ? $t('success')
                          : $t('fail')
                      }}
                    </span>
                    <code
                      v-if="lastCmdTextByServer[row.serverId]"
                      class="exec-log-cmd"
                    >
                      $ {{ lastCmdTextByServer[row.serverId] }}
                    </code>
                    <span class="exec-log-time">
                      {{ commandRes[row.serverId]?.startTime }} -
                      {{ commandRes[row.serverId]?.endTime }}
                    </span>
                  </div>
                  <button
                    type="button"
                    class="exec-copy-btn"
                    :title="$t('deployPage.copyLog')"
                    @click="copyExecLog(row.serverId)"
                  >
                    <el-icon :size="12"><CopyDocument /></el-icon>
                  </button>
                </div>
                <pre
                  v-if="commandRes[row.serverId]?.stdout"
                  class="exec-log-output"
                  >{{ commandRes[row.serverId]?.stdout }}</pre
                >
                <pre
                  v-if="commandRes[row.serverId]?.stderr"
                  class="exec-log-output is-error"
                  >{{ commandRes[row.serverId]?.stderr }}</pre
                >
                <div
                  v-if="
                    !commandRes[row.serverId]?.stdout &&
                    !commandRes[row.serverId]?.stderr
                  "
                  class="exec-log-empty"
                >
                  (no output)
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <template #footer>
      <el-button @click="dialogVisible = false">
        {{ $t('close') }}
      </el-button>
    </template>
  </el-dialog>

  <el-dialog
    v-model="processVisible"
    width="580px"
    align-center
    class="pm-form-dialog"
    :fullscreen="appStore.isMobile"
    :close-on-click-modal="false"
  >
    <template #header>
      <div class="pm-sub-header">
        <span>
          {{ formData.id === 0 ? $t('add') : $t('edit') }} ·
          {{ $t('deployPage.processManager') }}
        </span>
      </div>
    </template>
    <el-form
      ref="form"
      :model="formData"
      :rules="formRules"
      label-position="top"
      class="pm-form"
    >
      <el-form-item :label="$t('name')" prop="name">
        <el-input
          v-model="formData.name"
          autocomplete="off"
          :placeholder="projectRow.name || 'e.g. api-gateway'"
        />
      </el-form-item>

      <div class="pm-cmd-section">
        <div class="pm-cmd-section-head">
          <span class="pm-cmd-section-label">{{ $t('command') }}</span>
          <div class="pm-presets">
            <button
              v-for="preset in commandPresets"
              :key="preset"
              type="button"
              class="pm-preset-btn"
              @click="applyPreset(preset)"
            >
              {{ preset }}
            </button>
          </div>
        </div>

        <div class="pm-cmd-group">
          <div
            v-for="item in commandFormFields"
            :key="item.key"
            class="pm-cmd-row"
          >
            <span class="pm-cmd-tag" :class="`is-${item.key}`">
              {{ item.key }}
            </span>
            <el-input
              v-model="formData[item.key]"
              class="pm-mono-input"
              autocomplete="off"
              :placeholder="item.placeholder"
              @focus="activeCmdField = item.key"
            />
          </div>
        </div>

        <div class="pm-vars-bar">
          <span class="pm-vars-label">{{
            $t('projectPage.predefinedVar')
          }}</span>
          <div class="pm-vars-chips">
            <el-tooltip
              v-for="v in predefinedVars"
              :key="v.token"
              :content="v.desc"
              placement="top"
            >
              <button
                type="button"
                class="pm-var-chip"
                @mousedown.prevent
                @click="insertPredefinedVar(v.token)"
              >
                {{ v.token }}
              </button>
            </el-tooltip>
          </div>
        </div>
      </div>
    </el-form>
    <template #footer>
      <el-button @click="processVisible = false">
        {{ $t('cancel') }}
      </el-button>
      <el-button :loading="formProps.disabled" type="primary" @click="submit">
        {{ $t('confirm') }}
      </el-button>
    </template>
  </el-dialog>
</template>

<script lang="ts" setup>
import {
  Edit,
  Delete,
  Plus,
  Paperclip,
  CopyDocument,
  ArrowRight,
} from '@element-plus/icons-vue'
import { copy } from '@/utils'
import { ManageProcess } from '@/api/deploy'
import {
  ProjectProcessData,
  ProjectProcessList,
  ProjectProcessAdd,
  ProjectProcessEdit,
  ProjectServerData,
  ProjectServerList,
  ProjectProcessDelete,
  ProjectData,
} from '@/api/project'
import type { ElForm } from 'element-plus'
import { computed, nextTick, watch, ref, reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/store/modules/app'

type ProcessCmdKey = 'status' | 'start' | 'restart' | 'stop'

const commandSpecs: { key: ProcessCmdKey }[] = [
  { key: 'status' },
  { key: 'start' },
  { key: 'restart' },
  { key: 'stop' },
]

const commandPresets = ['systemd', 'supervisor', 'pm2', 'docker'] as const
type CommandPreset = (typeof commandPresets)[number]

const commandFormFields: { key: ProcessCmdKey; placeholder: string }[] = [
  { key: 'status', placeholder: 'systemctl status ${PROJECT_NAME} --no-pager' },
  { key: 'start', placeholder: 'systemctl start ${PROJECT_NAME}' },
  { key: 'restart', placeholder: 'systemctl restart ${PROJECT_NAME}' },
  { key: 'stop', placeholder: 'systemctl stop ${PROJECT_NAME}' },
]

const predefinedVars = [
  { token: '${PROJECT_NAME}', desc: 'project.name' },
  { token: '${PROJECT_PATH}', desc: 'project.path' },
  { token: '${PROJECT_SYMLINK_PATH}', desc: 'project.symlink_path' },
]

const appStore = useAppStore()
const dialogVisible = defineModel<boolean>({ default: false })
const props = defineProps<{
  projectRow: ProjectData
}>()
const { t } = useI18n()

const processLoading = ref(false)
const projectProcessId = ref<number>()
const processOption = ref<ProjectProcessList['datagram']['list']>([])
const pinedProcessOption = ref<ProjectProcessList['datagram']['list']>([])
const pinedProcessIds = ref<number[]>([])

const currentProcess = computed(() =>
  processOption.value.find((item) => item.id === projectProcessId.value)
)
const isCurrentPinned = computed(
  () =>
    projectProcessId.value !== undefined &&
    pinedProcessIds.value.includes(projectProcessId.value)
)

const tableLoading = ref(false)
const tableData = ref<ProjectServerList['datagram']['list']>([])
const commandRes = reactive<{ [key: string]: ManageProcess['datagram'] }>({})
const expandedServers = reactive<{ [key: string]: boolean }>({})
const lastCmdByServer = reactive<{ [key: string]: ProcessCmdKey }>({})
const lastCmdTextByServer = reactive<{ [key: string]: string }>({})
const runningKey = ref('')

function getEnvClass(env: number) {
  if (env === 1) return 'is-prod'
  if (env === 2) return 'is-pre'
  if (env === 3) return 'is-test'
  return 'is-dev'
}

function resetExecState() {
  for (const key of Object.keys(commandRes)) delete commandRes[key]
  for (const key of Object.keys(expandedServers)) delete expandedServers[key]
  for (const key of Object.keys(lastCmdByServer)) delete lastCmdByServer[key]
  for (const key of Object.keys(lastCmdTextByServer))
    delete lastCmdTextByServer[key]
}

watch(dialogVisible, (val) => {
  if (val === true) {
    resetExecState()
    getList()
  }
})

const getList = () => {
  tableData.value = []
  processLoading.value = true
  processOption.value = []
  pinedProcessOption.value = []
  pinedProcessIds.value = []
  new ProjectProcessList(
    { projectId: props.projectRow.id },
    { page: 1, rows: 999 }
  )
    .request()
    .then((response) => {
      processOption.value = response.data.list
      const _pinedProjectProcessIds = localStorage.getItem(
        `${props.projectRow.id}-pined-project-process`
      )
      if (_pinedProjectProcessIds) {
        try {
          const pinedProjectProcessIds = JSON.parse(
            _pinedProjectProcessIds
          ) as number[]
          pinedProcessIds.value = pinedProjectProcessIds
          pinedProcessOption.value = pinedProjectProcessIds
            .map((pinedProjectProcessId) =>
              processOption.value.find((e) => e.id == pinedProjectProcessId)
            )
            .filter((item): item is ProjectProcessData => Boolean(item))
        } catch {
          pinedProcessIds.value = []
        }
      }

      const _processId = localStorage.getItem(
        `${props.projectRow.id}-latest-use-process`
      )
      projectProcessId.value = undefined
      if (
        _processId &&
        processOption.value.some((item) => item.id === Number(_processId))
      ) {
        projectProcessId.value = Number(_processId)
        handleProcessChange(projectProcessId.value)
      } else if (processOption.value.length > 0) {
        projectProcessId.value = processOption.value[0].id
        handleProcessChange(projectProcessId.value)
      }
    })
    .finally(() => {
      processLoading.value = false
    })
}

const handleProcessChange = (processId: number) => {
  localStorage.setItem(
    `${props.projectRow.id}-latest-use-process`,
    processId.toString()
  )
  resetExecState()

  if (tableData.value.length > 0) {
    return
  }
  tableLoading.value = true
  new ProjectServerList({ id: props.projectRow.id })
    .request()
    .then((response) => {
      tableData.value = response.data.list
    })
    .finally(() => {
      tableLoading.value = false
    })
}

const handlePinProcessSelect = (processId: number) => {
  if (projectProcessId.value === processId) return
  projectProcessId.value = processId
  handleProcessChange(processId)
}

const toggleExpand = (serverId: number) => {
  if (!commandRes[serverId]) return
  expandedServers[serverId] = !expandedServers[serverId]
}

const copyExecLog = (serverId: number) => {
  const res = commandRes[serverId]
  if (!res) return
  const parts = [res.stdout, res.stderr].filter(Boolean)
  if (parts.length === 0) return
  copy(parts.join('\n'))
  ElMessage.success(t('deployPage.copied'))
}

const handleProcessCmd = (data: ProjectServerData, command: ProcessCmdKey) => {
  ElMessageBox.confirm(t('deployPage.execTips', { command }), t('tips'), {
    confirmButtonText: t('confirm'),
    cancelButtonText: t('cancel'),
    type: command === 'stop' ? 'error' : 'warning',
  })
    .then(() => {
      runningKey.value = `${data.serverId}:${command}`
      const cmdText = currentProcess.value?.[command] || ''
      new ManageProcess({
        serverId: data.serverId,
        projectProcessId: Number(projectProcessId.value),
        command,
      })
        .request()
        .then((response) => {
          commandRes[data.serverId] = response.data
          lastCmdByServer[data.serverId] = command
          lastCmdTextByServer[data.serverId] = cmdText
          expandedServers[data.serverId] = true
        })
        .finally(() => {
          runningKey.value = ''
        })
    })
    .catch(() => {
      ElMessage.info(t('cancel'))
    })
}

const processVisible = ref(false)
const form = ref<InstanceType<typeof ElForm>>()
const activeCmdField = ref<ProcessCmdKey>('status')
const formData = ref({
  id: 0,
  projectId: 0,
  name: '',
  status: '',
  start: '',
  stop: '',
  restart: '',
})
const formRules = computed(() => ({
  name: [
    {
      required: true,
      message: t('requiredTips', { field: t('name') }),
      trigger: 'blur',
    },
  ],
}))
const formProps = ref({
  disabled: false,
})

function applyPreset(preset: CommandPreset) {
  const target = formData.value.name.trim() || '${PROJECT_NAME}'
  if (preset === 'systemd') {
    formData.value.status = `systemctl status ${target} --no-pager`
    formData.value.start = `systemctl start ${target}`
    formData.value.restart = `systemctl restart ${target}`
    formData.value.stop = `systemctl stop ${target}`
  } else if (preset === 'supervisor') {
    formData.value.status = `supervisorctl status ${target}`
    formData.value.start = `supervisorctl start ${target}`
    formData.value.restart = `supervisorctl restart ${target}`
    formData.value.stop = `supervisorctl stop ${target}`
  } else if (preset === 'pm2') {
    formData.value.status = `pm2 describe ${target}`
    formData.value.start = `pm2 start ${target}`
    formData.value.restart = `pm2 reload ${target}`
    formData.value.stop = `pm2 stop ${target}`
  } else if (preset === 'docker') {
    formData.value.status = `docker ps -a --filter name=^/${target}$`
    formData.value.start = `docker start ${target}`
    formData.value.restart = `docker restart ${target}`
    formData.value.stop = `docker stop ${target}`
  }
}

function insertPredefinedVar(token: string) {
  const field = activeCmdField.value
  const current = formData.value[field]
  formData.value[field] = current ? `${current} ${token}` : token
}

watch(
  () => props.projectRow,
  (val) => {
    formData.value.projectId = val.id
  },
  { immediate: true }
)

function handleAdd() {
  processVisible.value = true
  activeCmdField.value = 'status'
  formData.value.id = 0
  formData.value.projectId = props.projectRow.id
  formData.value.name = ''
  formData.value.status = ''
  formData.value.start = ''
  formData.value.stop = ''
  formData.value.restart = ''
  nextTick(() => form.value?.clearValidate())
}

function handleEdit(data: ProjectProcessData) {
  processVisible.value = true
  activeCmdField.value = 'status'
  formData.value.id = data.id
  formData.value.projectId = props.projectRow.id
  formData.value.name = data.name
  formData.value.status = data.status
  formData.value.start = data.start
  formData.value.stop = data.stop
  formData.value.restart = data.restart
  nextTick(() => form.value?.clearValidate())
}

function handleDelete(id: number) {
  ElMessageBox.confirm(t('deployPage.deleteProcessTips'), t('tips'), {
    confirmButtonText: t('confirm'),
    cancelButtonText: t('cancel'),
    type: 'warning',
  })
    .then(() => {
      new ProjectProcessDelete({ id }).request().then(() => {
        ElMessage.success(t('success'))
        const foundIdPos = pinedProcessIds.value.indexOf(id)
        if (foundIdPos > -1) {
          pinedProcessIds.value.splice(foundIdPos, 1)
          localStorage.setItem(
            `${props.projectRow.id}-pined-project-process`,
            JSON.stringify(pinedProcessIds.value)
          )
        }
        getList()
      })
    })
    .catch(() => {
      ElMessage.info(t('cancel'))
    })
}

function handlePin(data: ProjectProcessData) {
  const foundIdPos = pinedProcessIds.value.indexOf(data.id)
  if (foundIdPos > -1) {
    const foundPinedProcessPos = pinedProcessOption.value.findIndex(
      (ele) => ele.id == data.id
    )
    if (foundPinedProcessPos > -1) {
      pinedProcessOption.value.splice(foundPinedProcessPos, 1)
    }
    pinedProcessIds.value.splice(foundIdPos, 1)
  } else {
    pinedProcessOption.value.push(data)
    pinedProcessIds.value.push(data.id)
  }

  localStorage.setItem(
    `${props.projectRow.id}-pined-project-process`,
    JSON.stringify(pinedProcessIds.value)
  )
}

function submit() {
  form.value?.validate((valid) => {
    if (valid) {
      if (formData.value.id === 0) {
        add()
      } else {
        edit()
      }
      return Promise.resolve()
    } else {
      return Promise.reject()
    }
  })
}

function add() {
  formProps.value.disabled = true
  new ProjectProcessAdd(formData.value)
    .request()
    .then(() => {
      processVisible.value = false
      ElMessage.success(t('success'))
      getList()
    })
    .finally(() => {
      formProps.value.disabled = false
    })
}

function edit() {
  formProps.value.disabled = true
  new ProjectProcessEdit(formData.value)
    .request()
    .then(() => {
      processVisible.value = false
      ElMessage.success(t('success'))
      getList()
    })
    .finally(() => {
      formProps.value.disabled = false
    })
}
</script>

<style lang="scss" scoped>
.pm-header {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  &-title {
    font-size: 16px;
    font-weight: 600;
    color: var(--el-text-color-primary);
  }
  &-project {
    font-size: 13px;
    font-weight: 500;
    color: var(--el-text-color-secondary);
    padding: 2px 8px;
    border-radius: var(--radius-sm);
    background-color: var(--el-fill-color-light);
    border: 1px solid var(--el-border-color-lighter);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

.pm-env-badge {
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

.pm-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.pm-toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
}

.pm-select {
  flex: 1;
  min-width: 0;
}

.pm-toolbar-actions {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  :deep(.el-button + .el-button) {
    margin-left: 0;
  }
}

.pm-icon-btn {
  width: 32px;
  padding: 0;
  --el-button-bg-color: var(--el-bg-color);
  --el-button-border-color: var(--el-border-color-light);
  --el-button-text-color: var(--el-text-color-regular);
  --el-button-hover-bg-color: var(--el-fill-color-light);
  --el-button-hover-border-color: var(--el-border-color);
  --el-button-hover-text-color: var(--el-text-color-primary);
  &.is-pinned {
    --el-button-bg-color: var(--el-color-warning-light-9);
    --el-button-border-color: var(--el-color-warning-light-7);
    --el-button-text-color: var(--el-color-warning-dark-2);
    --el-button-hover-bg-color: var(--el-color-warning-light-8);
    --el-button-hover-border-color: var(--el-color-warning-light-5);
    --el-button-hover-text-color: var(--el-color-warning-dark-2);
  }
  &.is-danger {
    --el-button-hover-bg-color: var(--el-color-danger-light-9);
    --el-button-hover-border-color: var(--el-color-danger-light-7);
    --el-button-hover-text-color: var(--el-color-danger);
  }
}

.pm-add-btn {
  font-weight: 500;
  --el-button-bg-color: var(--el-color-primary-light-9);
  --el-button-border-color: var(--el-color-primary-light-7);
  --el-button-text-color: var(--el-color-primary);
  --el-button-hover-bg-color: var(--el-color-primary);
  --el-button-hover-border-color: var(--el-color-primary);
  --el-button-hover-text-color: #ffffff;
}

.pm-option {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  &-name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  &-actions {
    display: inline-flex;
    align-items: center;
    :deep(.el-button + .el-button) {
      margin-left: 0;
    }
  }
}

.pm-pins {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.pm-pin-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 24px;
  padding: 0 10px;
  border-radius: var(--radius-pill);
  border: 1px solid var(--el-border-color-light);
  background-color: var(--el-fill-color-lighter);
  color: var(--el-text-color-regular);
  font-size: 12px;
  cursor: pointer;
  transition: all 0.15s ease;
  &:hover {
    border-color: var(--el-border-color);
    color: var(--el-text-color-primary);
  }
  &.is-active {
    background-color: var(--el-color-primary-light-9);
    border-color: var(--el-color-primary-light-7);
    color: var(--el-color-primary);
    font-weight: 500;
  }
}

.pm-commands {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 6px 12px;
  padding: 10px 12px;
  border-radius: var(--radius-lg);
  background-color: var(--el-fill-color-lighter);
  border: 1px solid var(--el-border-color-lighter);
}

.pm-cmd-item {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  &.is-empty {
    opacity: 0.55;
  }
}

.pm-cmd-tag {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 52px;
  height: 19px;
  padding: 0 6px;
  border-radius: var(--radius-sm);
  font-family: var(--font-mono);
  font-size: 11px;
  font-weight: 600;
  flex-shrink: 0;
  &.is-status {
    color: var(--el-color-primary);
    background-color: var(--el-color-primary-light-9);
  }
  &.is-start {
    color: var(--el-color-success-dark-2);
    background-color: var(--el-color-success-light-9);
  }
  &.is-restart {
    color: var(--el-color-warning-dark-2);
    background-color: var(--el-color-warning-light-9);
  }
  &.is-stop {
    color: var(--el-color-danger);
    background-color: var(--el-color-danger-light-9);
  }
}

.pm-cmd-code {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-family: var(--font-mono);
  font-size: 12px;
  color: var(--el-text-color-regular);
}

.pm-servers {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-height: 120px;
}

.pm-section-bar {
  display: flex;
  align-items: center;
  gap: 6px;
}

.pm-section-title {
  font-size: 12px;
  font-weight: 600;
  color: var(--el-text-color-secondary);
}

.pm-section-count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 18px;
  height: 18px;
  padding: 0 5px;
  border-radius: var(--radius-pill);
  background-color: var(--el-fill-color);
  color: var(--el-text-color-secondary);
  font-family: var(--font-mono);
  font-size: 11px;
}

.pm-empty {
  padding: 12px 0;
  border-radius: var(--radius-lg);
  border: 1px dashed var(--el-border-color-light);
  background-color: var(--el-fill-color-lighter);
}

.pm-server-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 420px;
  overflow-y: auto;
}

.pm-server-card {
  border-radius: var(--radius-lg);
  background-color: var(--el-bg-color);
  border: 1px solid var(--el-border-color-light);
  overflow: hidden;
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
  &:hover {
    border-color: var(--el-border-color);
    box-shadow: 0 2px 8px rgba(15, 23, 42, 0.05);
  }
}

.pm-server-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 10px 12px;
}

.pm-server-info {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
  min-width: 180px;
  &.is-clickable {
    cursor: pointer;
  }
}

.pm-expand-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  border-radius: var(--radius-sm);
  color: var(--el-text-color-secondary);
  opacity: 0.25;
  transition: transform 0.15s ease, opacity 0.15s ease;
  flex-shrink: 0;
  &.is-visible {
    opacity: 1;
  }
  &.is-open {
    transform: rotate(90deg);
  }
}

.pm-server-meta {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}

.pm-server-name-line {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.pm-server-name {
  font-size: 14px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.pm-server-host {
  font-family: var(--font-mono);
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.pm-server-result {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 11px;
}

.pm-result-badge {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-weight: 600;
  .pm-result-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
  }
  &.is-success {
    color: var(--el-color-success-dark-2);
    .pm-result-dot {
      background-color: var(--el-color-success);
    }
  }
  &.is-fail {
    color: var(--el-color-danger);
    .pm-result-dot {
      background-color: var(--el-color-danger);
    }
  }
}

.pm-result-cmd {
  font-family: var(--font-mono);
  color: var(--el-text-color-regular);
  padding: 0 5px;
  border-radius: var(--radius-sm);
  background-color: var(--el-fill-color-light);
}

.pm-result-time {
  font-family: var(--font-mono);
  color: var(--el-text-color-placeholder);
}

.pm-server-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-shrink: 0;
  :deep(.el-button + .el-button) {
    margin-left: 0;
  }
}

.pm-action-btn {
  font-family: var(--font-mono);
  font-size: 12px;
  font-weight: 500;
  border-radius: var(--radius-md);
  padding: 0 10px;
  transition: all 0.15s ease;
  &.is-status {
    --el-button-bg-color: var(--el-color-primary-light-9);
    --el-button-border-color: var(--el-color-primary-light-7);
    --el-button-text-color: var(--el-color-primary);
    --el-button-hover-bg-color: var(--el-color-primary);
    --el-button-hover-border-color: var(--el-color-primary);
    --el-button-hover-text-color: #ffffff;
  }
  &.is-start {
    --el-button-bg-color: var(--el-color-success-light-9);
    --el-button-border-color: var(--el-color-success-light-7);
    --el-button-text-color: var(--el-color-success-dark-2);
    --el-button-hover-bg-color: var(--el-color-success);
    --el-button-hover-border-color: var(--el-color-success);
    --el-button-hover-text-color: #ffffff;
  }
  &.is-restart {
    --el-button-bg-color: var(--el-color-warning-light-9);
    --el-button-border-color: var(--el-color-warning-light-7);
    --el-button-text-color: var(--el-color-warning-dark-2);
    --el-button-hover-bg-color: var(--el-color-warning);
    --el-button-hover-border-color: var(--el-color-warning);
    --el-button-hover-text-color: #ffffff;
  }
  &.is-stop {
    --el-button-bg-color: var(--el-color-danger-light-9);
    --el-button-border-color: var(--el-color-danger-light-7);
    --el-button-text-color: var(--el-color-danger);
    --el-button-hover-bg-color: var(--el-color-danger);
    --el-button-hover-border-color: var(--el-color-danger);
    --el-button-hover-text-color: #ffffff;
  }
}

.exec-expand {
  padding: 0 12px 12px;
}

.exec-log-terminal {
  border-radius: var(--radius-md);
  overflow: hidden;
  background-color: #121921;
  border: 1px solid #243240;
  font-family: 'JetBrains Mono', 'Cascadia Mono', Consolas, Menlo, Monaco,
    monospace;
  font-size: 12px;
  line-height: 1.55;
  color: #dce4ee;
  &.is-error {
    border-color: rgba(245, 108, 108, 0.45);
  }
}

.exec-log-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 6px 10px;
  background-color: #0d1218;
  border-bottom: 1px solid #1e2a36;
  font-size: 11px;
  &-left {
    display: flex;
    align-items: center;
    gap: 10px;
    min-width: 0;
  }
}

.exec-log-cmd {
  color: #93c5fd;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.exec-log-time {
  color: #8c99a6;
  flex-shrink: 0;
}

.exec-copy-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  padding: 0;
  border: none;
  border-radius: var(--radius-sm);
  background: transparent;
  color: #8c99a6;
  cursor: pointer;
  flex-shrink: 0;
  &:hover {
    background-color: rgba(255, 255, 255, 0.1);
    color: #f0f4f8;
  }
}

.exec-log-output {
  margin: 0;
  padding: 8px 12px;
  max-height: 240px;
  overflow-y: auto;
  white-space: pre-wrap;
  word-break: break-all;
  color: #dce4ee;
  &.is-error {
    color: #f87171;
  }
}

.exec-log-empty {
  padding: 8px 12px;
  color: #64748b;
  font-style: italic;
}

.exec-status {
  font-weight: 600;
  flex-shrink: 0;
  &.is-success {
    color: #4ade80;
  }
  &.is-fail {
    color: #f87171;
  }
}

.pm-sub-header {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 15px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.pm-form {
  :deep(.el-form-item) {
    margin-bottom: 14px;
  }
  :deep(.el-form-item__label) {
    font-size: 12px;
    font-weight: 600;
    color: var(--el-text-color-secondary);
    line-height: 20px;
    margin-bottom: 6px;
  }
}

.pm-cmd-section {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.pm-cmd-section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.pm-cmd-section-label {
  font-size: 12px;
  font-weight: 600;
  color: var(--el-text-color-secondary);
}

.pm-presets {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.pm-preset-btn {
  height: 22px;
  padding: 0 8px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--el-border-color-light);
  background-color: var(--el-bg-color);
  color: var(--el-text-color-regular);
  font-family: var(--font-mono);
  font-size: 11px;
  cursor: pointer;
  transition: all 0.15s ease;
  &:hover {
    border-color: var(--el-color-primary-light-5);
    background-color: var(--el-color-primary-light-9);
    color: var(--el-color-primary);
  }
}

.pm-cmd-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px;
  border-radius: var(--radius-lg);
  background-color: var(--el-fill-color-lighter);
  border: 1px solid var(--el-border-color-lighter);
}

.pm-cmd-row {
  display: flex;
  align-items: center;
  gap: 10px;
  .pm-cmd-tag {
    min-width: 56px;
    height: 22px;
  }
}

.pm-vars-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  padding-top: 2px;
}

.pm-vars-label {
  font-size: 11px;
  color: var(--el-text-color-placeholder);
}

.pm-vars-chips {
  display: inline-flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.pm-var-chip {
  height: 22px;
  padding: 0 7px;
  border-radius: var(--radius-sm);
  border: 1px dashed var(--el-border-color);
  background-color: var(--el-fill-color-lighter);
  color: var(--el-text-color-regular);
  font-family: var(--font-mono);
  font-size: 11px;
  cursor: pointer;
  transition: all 0.15s ease;
  &:hover {
    border-style: solid;
    border-color: var(--el-color-primary-light-5);
    background-color: var(--el-color-primary-light-9);
    color: var(--el-color-primary);
  }
}

.pm-mono-input :deep(.el-input__inner) {
  font-family: var(--font-mono);
  font-size: 12px;
}

@media (max-width: 640px) {
  .pm-commands {
    grid-template-columns: 1fr;
  }
}
</style>
