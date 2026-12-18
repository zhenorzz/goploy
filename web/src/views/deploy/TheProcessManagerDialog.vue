<template>
  <el-dialog
    v-model="dialogVisible"
    :title="$t('deployPage.processManager')"
    :fullscreen="appStore.isMobile"
    :close-on-click-modal="false"
  >
    <el-row>
      <el-select
        v-model="projectProcessId"
        v-loading="processLoading"
        filterable
        style="flex: 1"
        @change="handleProcessChange"
      >
        <el-option
          v-for="item in processOption"
          :key="item.id"
          :label="item.name"
          :value="item.id"
        >
          <el-row justify="space-between">
            <span>{{ item.name }}</span>
            <el-row>
              <el-button
                :type="pinedProcessIds.includes(item.id) ? 'warning' : 'info'"
                text
                :icon="Paperclip"
                @click.stop="handlePin(item)"
              />
              <el-button
                type="primary"
                text
                :icon="Edit"
                @click.stop="handleEdit(item)"
              />
              <el-button
                type="danger"
                text
                :icon="Delete"
                @click.stop="handleDelete(item.id)"
              />
            </el-row>
          </el-row>
        </el-option>
      </el-select>
      <el-button type="primary" :icon="Plus" @click="handleAdd" />
    </el-row>
    <el-row v-if="pinedProcessOption.length > 0">
      <el-radio-group
        v-model="pinProjectProcessId"
        size="small"
        @change="handlePinProcessChange"
      >
        <el-radio
          v-for="item in pinedProcessOption"
          :key="item.id"
          style="margin-right: 10px; margin-top: 10px"
          :value="item.id"
          border
        >
          {{ item.name }}
        </el-radio>
      </el-radio-group>
    </el-row>
    <el-table
      ref="table"
      v-loading="tableLoading"
      border
      stripe
      highlight-current-row
      max-height="447px"
      style="margin-top: 10px; width: 100%"
      :data="tableData"
    >
      <el-table-column type="expand">
        <template #default="scope">
          <div
            v-if="commandRes[scope.row.serverId]?.hasOwnProperty('execRes')"
            class="exec-expand"
          >
            <div
              class="exec-log-terminal"
              :class="{ 'is-error': !commandRes[scope.row.serverId]?.execRes }"
            >
              <div class="exec-log-bar">
                <div class="exec-log-bar-left">
                  <span
                    class="exec-status"
                    :class="
                      commandRes[scope.row.serverId]?.execRes
                        ? 'is-success'
                        : 'is-fail'
                    "
                  >
                    {{
                      commandRes[scope.row.serverId]?.execRes
                        ? $t('success')
                        : $t('fail')
                    }}
                  </span>
                  <span class="exec-log-time">
                    {{ commandRes[scope.row.serverId]?.startTime }} -
                    {{ commandRes[scope.row.serverId]?.endTime }}
                  </span>
                </div>
                <button
                  type="button"
                  class="exec-copy-btn"
                  :title="$t('deployPage.copyLog')"
                  @click="copyExecLog(scope.row.serverId)"
                >
                  <el-icon :size="12"><CopyDocument /></el-icon>
                </button>
              </div>
              <pre
                v-if="commandRes[scope.row.serverId]?.stdout"
                class="exec-log-output"
                >{{ commandRes[scope.row.serverId]?.stdout }}</pre
              >
              <pre
                v-if="commandRes[scope.row.serverId]?.stderr"
                class="exec-log-output is-error"
                >{{ commandRes[scope.row.serverId]?.stderr }}</pre
              >
            </div>
          </div>
          <div v-else class="exec-empty">{{ $t('runOption[0]') }}</div>
        </template>
      </el-table-column>
      <el-table-column :label="$t('server')">
        <template #default="scope"> {{ scope.row.server.name }} </template>
      </el-table-column>
      <el-table-column
        prop="operation"
        :label="$t('op')"
        width="400"
        align="center"
        :fixed="appStore.isMobile ? false : 'right'"
      >
        <template #default="scope">
          <el-button
            :loading="commandLoading"
            type="primary"
            @click="handleProcessCmd(scope.row, 'status')"
          >
            status
          </el-button>
          <el-button
            :loading="commandLoading"
            type="success"
            @click="handleProcessCmd(scope.row, 'start')"
          >
            start
          </el-button>
          <el-button
            :loading="commandLoading"
            type="warning"
            @click="handleProcessCmd(scope.row, 'restart')"
          >
            restart
          </el-button>
          <el-button
            :loading="commandLoading"
            type="danger"
            @click="handleProcessCmd(scope.row, 'stop')"
          >
            stop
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
  <el-dialog v-model="processVisible" :fullscreen="appStore.isMobile">
    <template #header>
      {{ $t('deployPage.processManager') }}
      <el-popover
        placement="bottom-start"
        :title="$t('projectPage.predefinedVar')"
        width="400"
        trigger="hover"
      >
        <div>
          <el-row>
            <span>${PROJECT_NAME}：</span>
            <span>project.name</span>
          </el-row>
          <el-row>
            <span>${PROJECT_PATH}：</span>
            <span>project.path</span>
          </el-row>
          <el-row>
            <span>${PROJECT_SYMLINK_PATH}：</span>
            <span>project.symlink_path</span>
          </el-row>
        </div>
        <template #reference>
          <el-button type="primary" :text="true">
            {{ $t('projectPage.predefinedVar') }}
          </el-button>
        </template>
      </el-popover>
    </template>
    <el-form
      ref="form"
      :model="formData"
      label-width="130px"
      :label-position="appStore.isMobile ? 'top' : 'right'"
    >
      <el-form-item :label="$t('name')" prop="name" required>
        <el-input v-model="formData.name" autocomplete="off" />
      </el-form-item>
      <el-form-item :label="$t('state')">
        <el-input v-model="formData.status" autocomplete="off" />
      </el-form-item>
      <el-form-item :label="$t('start')">
        <el-input v-model="formData.start" autocomplete="off" />
      </el-form-item>
      <el-form-item :label="$t('stop')">
        <el-input v-model="formData.stop" autocomplete="off" />
      </el-form-item>
      <el-form-item :label="$t('deployPage.restart')">
        <el-input v-model="formData.restart" autocomplete="off" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="processVisible = false">
        {{ $t('cancel') }}
      </el-button>
      <el-button :disabled="formProps.disabled" type="primary" @click="submit">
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
import { watch, ref, reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/store/modules/app'
const appStore = useAppStore()
const dialogVisible = defineModel<boolean>({ default: false })
const props = defineProps<{
  projectRow: ProjectData
}>()
const { t } = useI18n()

watch(dialogVisible, (val) => {
  if (val === true) {
    for (const key of Object.keys(commandRes)) {
      delete commandRes[key]
    }
    getList()
  }
})

const processLoading = ref(false)
const projectProcessId = ref<number>()
const processOption = ref<ProjectProcessList['datagram']['list']>([])
const pinProjectProcessId = ref<number>(0)
const pinedProcessOption = ref<ProjectProcessList['datagram']['list']>([])
const pinedProcessIds = ref<number[]>([])
const getList = () => {
  tableData.value = []
  processLoading.value = true
  processOption.value = []
  pinedProcessOption.value = []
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
        const pinedProjectProcessIds = JSON.parse(
          _pinedProjectProcessIds
        ) as number[]
        pinedProcessIds.value = pinedProjectProcessIds
        pinedProcessOption.value = pinedProjectProcessIds
          .map((pinedProjectProcessId) =>
            processOption.value.find((e) => e.id == pinedProjectProcessId)
          )
          .filter((item): item is ProjectProcessData => Boolean(item))
      }

      const _processId = localStorage.getItem(
        `${props.projectRow.id}-latest-use-process`
      )
      projectProcessId.value = undefined
      if (_processId) {
        projectProcessId.value = Number(_processId)
        handleProcessChange(projectProcessId.value)
      }
    })
    .finally(() => {
      processLoading.value = false
    })
}

const table = ref()
const tableLoading = ref(false)
const tableData = ref<ProjectServerList['datagram']['list']>([])
const handleProcessChange = (processId: number) => {
  localStorage.setItem(
    `${props.projectRow.id}-latest-use-process`,
    processId.toString()
  )

  const foundIdPos = pinedProcessIds.value.indexOf(processId)
  pinProjectProcessId.value = foundIdPos > -1 ? processId : 0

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

const handlePinProcessChange = () => {
  const processId = pinProjectProcessId.value
  projectProcessId.value = processId
  handleProcessChange(processId)
}

const commandRes = reactive<{ [key: string]: ManageProcess['datagram'] }>({})
const commandLoading = ref(false)
const copyExecLog = (serverId: number) => {
  const res = commandRes[serverId]
  if (!res) return
  const parts = [res.stdout, res.stderr].filter(Boolean)
  if (parts.length === 0) return
  copy(parts.join('\n'))
  ElMessage.success(t('deployPage.copied'))
}
const handleProcessCmd = (data: ProjectServerData, command: string) => {
  ElMessageBox.confirm(t('deployPage.execTips', { command }), t('tips'), {
    confirmButtonText: t('confirm'),
    cancelButtonText: t('cancel'),
    type: 'warning',
  })
    .then(() => {
      commandLoading.value = true
      new ManageProcess({
        serverId: data.serverId,
        projectProcessId: Number(projectProcessId.value),
        command,
      })
        .request()
        .then((response) => {
          commandRes[data.serverId] = response.data
          table.value.toggleRowExpansion(data, true)
        })
        .finally(() => {
          commandLoading.value = false
        })
    })
    .catch(() => {
      ElMessage.info(t('cancel'))
    })
}

const processVisible = ref(false)
const form = ref<InstanceType<typeof ElForm>>()
const formData = ref({
  id: 0,
  projectId: 0,
  name: '',
  status: '',
  start: '',
  stop: '',
  restart: '',
})
const formProps = ref({
  disabled: false,
})

watch(
  () => props.projectRow,
  (val) => {
    formData.value.projectId = val.id
  }
)

function handleAdd() {
  processVisible.value = true
  formData.value.id = 0
  formData.value.name = ''
  formData.value.status = ''
  formData.value.start = ''
  formData.value.stop = ''
  formData.value.restart = ''
}
function handleEdit(data: ProjectProcessData) {
  processVisible.value = true
  formData.value.id = data.id
  formData.value.name = data.name
  formData.value.status = data.status
  formData.value.start = data.start
  formData.value.stop = data.stop
  formData.value.restart = data.restart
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
.exec-expand {
  padding: 8px 16px;
}

.exec-empty {
  padding: 8px 16px;
  color: var(--el-text-color-placeholder);
  font-size: 12px;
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
  padding: 5px 10px;
  background-color: #0d1218;
  border-bottom: 1px solid #1e2a36;
  font-size: 11px;
  &-left {
    display: flex;
    align-items: center;
    gap: 10px;
  }
}

.exec-log-time {
  color: #8c99a6;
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
  &:hover {
    background-color: rgba(255, 255, 255, 0.1);
    color: #f0f4f8;
  }
}

.exec-log-output {
  margin: 0;
  padding: 8px 12px;
  white-space: pre-wrap;
  word-break: break-all;
  color: #dce4ee;
  &.is-error {
    color: #f87171;
  }
}

.exec-status {
  font-weight: 600;
  &.is-success {
    color: #4ade80;
  }
  &.is-fail {
    color: #f87171;
  }
}
</style>
