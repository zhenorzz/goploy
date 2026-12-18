<template>
  <el-row class="app-container">
    <el-row class="app-bar" justify="space-between">
      <el-row>
        <el-input
          v-model="serverName"
          style="width: 200px"
          :placeholder="$t('filterName')"
        />
        <el-input
          v-model="serverHost"
          style="width: 200px"
          :placeholder="$t('serverPage.filterHost')"
        />
      </el-row>
      <el-row>
        <Button
          style="margin-right: 8px"
          :permissions="[pms.InstallAgent]"
          @click="handleInstallAgent"
        >
          {{ $t('serverPage.installAgent') }}
        </Button>
        <el-upload
          :action="uploadHref"
          accept=".csv"
          :show-file-list="false"
          :before-upload="beforeUpload"
          :on-success="handleUploadSuccess"
          :on-error="handleUploadError"
        >
          <Button :loading="uploading" :permissions="[pms.ImportCSV]">
            {{ $t('serverPage.importCSV') }}
          </Button>
        </el-upload>
        <el-button
          style="margin-left: 8px"
          :loading="tableLoading"
          :title="$t('serverPage.refresh')"
          :icon="Refresh"
          @click="refresList"
        />
        <Button
          type="primary"
          :icon="Plus"
          :tooltip="$t('add')"
          :permissions="[pms.AddServer]"
          @click="handleAdd"
        />
      </el-row>
    </el-row>
    <el-row class="app-table">
      <el-table
        v-loading="tableLoading"
        height="100%"
        highlight-current-row
        :data="tablePage.list"
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="55" />
        <el-table-column prop="id" label="ID" width="100" />
        <el-table-column prop="name" :label="$t('name')" min-width="140" />
        <el-table-column
          prop="ip"
          :label="$t('serverPage.host')"
          min-width="150"
          sortable
        >
          <template #default="scope">
            {{ scope.row.ip }}:{{ scope.row.port }}
          </template>
        </el-table-column>
        <el-table-column
          prop="owner"
          :label="$t('owner')"
          width="140"
          show-overflow-tooltip
        />
        <el-table-column
          :label="$t('serverPage.os')"
          min-width="100"
          show-overflow-tooltip
        >
          <template #default="scope">
            <svg-icon
              v-if="scope.row.osInfo !== ''"
              :icon-class="getOSIcon(scope.row.osInfo)"
            />
            {{ getOS(scope.row.osInfo) }} {{ getOSDetail(scope.row.osInfo) }}
          </template>
        </el-table-column>
        <el-table-column
          prop="description"
          :label="$t('description')"
          min-width="140"
          show-overflow-tooltip
        />
        <el-table-column
          prop="state"
          :label="$t('state')"
          width="110"
          align="center"
        >
          <template #default="scope">
            {{ $t(`stateOption[${scope.row.state || 0}]`) }}
            <Switch
              :model-value="scope.row.state === 1"
              style="
                --el-switch-on-color: var(--el-color-success);
                --el-switch-off-color: var(--el-color-danger);
              "
              :permissions="[pms.SwitchServerState]"
              @change="onSwitchState($event, scope.$index)"
            />
          </template>
        </el-table-column>
        <el-table-column
          prop="insertTime"
          :label="$t('insertTime')"
          width="160"
          align="center"
        />
        <el-table-column
          prop="updateTime"
          :label="$t('updateTime')"
          width="160"
          align="center"
        />
        <el-table-column
          prop="operation"
          :label="$t('op')"
          width="250"
          align="center"
          :fixed="appStore.isMobile ? false : 'right'"
        >
          <template #default="scope">
            <Button
              :icon="DataAnalysis"
              :tooltip="$t('route.serverAgent')"
              :permissions="[pms.ShowServerMonitorPage]"
              @click="handleMonitor(scope.row)"
            />
            <Button
              type="info"
              :icon="DocumentCopy"
              :tooltip="$t('copy')"
              :permissions="[pms.AddServer]"
              @click="handleCopy(scope.row)"
            />
            <Button
              type="primary"
              :icon="Edit"
              :tooltip="$t('edit')"
              :permissions="[pms.EditServer]"
              @click="handleEdit(scope.row)"
            />
            <el-tooltip
              effect="dark"
              :content="$t('serverPage.bindProject')"
              placement="bottom"
            >
              <el-button :icon="Files" @click="handleProject(scope.row)" />
            </el-tooltip>
          </template>
        </el-table-column>
      </el-table>
    </el-row>
    <el-row justify="end" class="app-page">
      <el-pagination
        :total="tablePage.total"
        :page-size="pagination.rows"
        background
        layout="total, prev, pager, next"
        @current-change="handlePageChange"
      />
    </el-row>
    <el-dialog
      v-model="dialogVisible"
      :fullscreen="appStore.isMobile"
      :title="$t('setting')"
      :close-on-click-modal="false"
    >
      <el-form
        ref="form"
        v-loading="formProps.loading"
        :model="formData"
        label-width="130px"
        :label-position="appStore.isMobile ? 'top' : 'right'"
      >
        <el-form-item
          :label="$t('namespace')"
          prop="namespaceId"
          :rules="[
            {
              required: true,
              message: $t('requiredTips', { field: $t('namespace') }),
              trigger: 'blur',
            },
          ]"
        >
          <el-radio-group v-model="formData.namespaceId">
            <el-radio :value="getNamespace()['id']">
              {{ $t('current') }}
            </el-radio>
            <el-radio :value="0">{{ $t('unlimited') }}</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item :label="$t('serverPage.os')">
          <el-radio-group v-model="formData.os">
            <el-radio value="linux">linux</el-radio>
            <el-radio value="windows">windows</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item
          :label="$t('name')"
          prop="name"
          :rules="[
            {
              required: true,
              message: $t('requiredTips', { field: $t('name') }),
              trigger: 'blur',
            },
          ]"
        >
          <el-input v-model="formData.name" autocomplete="off" />
        </el-form-item>
        <el-form-item
          :label="$t('serverPage.host')"
          prop="ip"
          :rules="[
            {
              required: true,
              message: $t('requiredTips', { field: $t('serverPage.ip') }),
              trigger: 'blur',
            },
          ]"
        >
          <el-input v-model="formData.ip" autocomplete="off" />
        </el-form-item>
        <el-form-item
          :label="$t('serverPage.port')"
          prop="port"
          :rules="[
            {
              type: 'number',
              required: true,
              min: 0,
              max: 65535,
              message: '0 ~ 65535',
              trigger: 'blur',
            },
          ]"
        >
          <el-input v-model.number="formData.port" autocomplete="off" />
        </el-form-item>
        <el-form-item :label="$t('serverPage.loginType')">
          <el-radio-group
            v-model="formProps.loginType"
            @change="formData.path = ''"
          >
            <el-radio value="key">key</el-radio>
            <el-radio value="user">user</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item
          :label="$t('owner')"
          prop="owner"
          :rules="[
            {
              required: true,
              message: $t('requiredTips', {
                field: $t('serverPage.sshKeyOwner'),
              }),
              trigger: 'blur',
            },
          ]"
        >
          <el-input
            v-model="formData.owner"
            autocomplete="off"
            placeholder="root"
          />
        </el-form-item>
        <el-form-item
          v-if="formProps.loginType === 'key'"
          :label="$t('serverPage.sshKeyPath')"
          prop="path"
          :rules="[
            {
              required: true,
              message: $t('requiredTips', {
                field: $t('serverPage.sshKeyPath'),
              }),
              trigger: 'blur',
            },
          ]"
        >
          <el-row style="width: 100%">
            <el-input
              v-model="formData.path"
              style="flex: 1"
              autocomplete="off"
              placeholder="/root/.ssh/id_rsa"
            />
            <el-button
              :icon="DocumentCopy"
              type="success"
              :loading="formProps.copyPubLoading"
              :disabled="formData.path === ''"
              @click="getPublicKey"
            >
              {{ $t('serverPage.copyPub') }}
            </el-button>
          </el-row>
        </el-form-item>
        <el-form-item :label="$t('password')" prop="password">
          <el-input
            v-model="formData.password"
            autocomplete="off"
            placeholder=""
          />
        </el-form-item>
        <el-form-item
          :label="$t('description')"
          prop="description"
          :rules="[
            {
              max: 255,
              message: $t('maxLengthTips', { max: 255 }),
              trigger: 'blur',
            },
          ]"
        >
          <el-input
            v-model="formData.description"
            type="textarea"
            :autosize="{ minRows: 2 }"
          />
        </el-form-item>
        <el-form-item label="">
          <el-button
            text
            type="primary"
            @click="formProps.showAdvance = !formProps.showAdvance"
          >
            {{ $t('serverPage.advance') }}
          </el-button>
        </el-form-item>
        <template v-if="formProps.showAdvance">
          <el-form-item :label="$t('serverPage.jumpHost')">
            <el-input v-model="formData.jumpIP" autocomplete="off" />
          </el-form-item>
          <el-form-item prop="jumpPort" :label="$t('serverPage.jumpPort')">
            <el-input v-model.number="formData.jumpPort" autocomplete="off" />
          </el-form-item>
          <el-form-item :label="$t('serverPage.loginType')">
            <el-radio-group
              v-model="formProps.jumpLoginType"
              @change="formData.jumpPath = ''"
            >
              <el-radio value="key">key</el-radio>
              <el-radio value="user">user</el-radio>
            </el-radio-group>
          </el-form-item>
          <el-form-item :label="$t('owner')">
            <el-input
              v-model="formData.jumpOwner"
              autocomplete="off"
              placeholder="root"
            />
          </el-form-item>
          <el-form-item
            v-if="formProps.jumpLoginType === 'key'"
            :label="$t('serverPage.sshKeyPath')"
          >
            <el-input
              v-model="formData.jumpPath"
              autocomplete="off"
              placeholder="/root/.ssh/id_rsa"
            />
          </el-form-item>
          <el-form-item :label="$t('password')">
            <el-input
              v-model="formData.jumpPassword"
              autocomplete="off"
              placeholder=""
            />
          </el-form-item>
        </template>
      </el-form>
      <template #footer>
        <el-row justify="space-between">
          <el-button :loading="formProps.loading" type="success" @click="check">
            {{ $t('serverPage.testConnection') }}
          </el-button>
          <el-row>
            <el-button @click="dialogVisible = false">
              {{ $t('cancel') }}
            </el-button>
            <el-button
              :disabled="formProps.disabled"
              type="primary"
              @click="submit"
            >
              {{ $t('confirm') }}
            </el-button>
          </el-row>
        </el-row>
      </template>
    </el-dialog>
    <el-dialog
      v-model="agentDialogVisible"
      :fullscreen="appStore.isMobile"
      :title="$t('setting')"
      :close-on-click-modal="false"
    >
      <el-form
        ref="agentForm"
        :model="agentFormData"
        label-width="130px"
        :label-position="appStore.isMobile ? 'top' : 'right'"
      >
        <el-form-item
          :label="$t('serverPage.installPath')"
          prop="installPath"
          :rules="[
            {
              required: true,
              message: $t('requiredTips', {
                field: $t('serverPage.installPath'),
              }),
              trigger: 'blur',
            },
          ]"
        >
          <el-input v-model="agentFormData.installPath" autocomplete="off" />
        </el-form-item>
        <el-form-item :label="$t('serverPage.use')" prop="tool">
          <el-radio v-model="agentFormData.tool" value="wget">wget</el-radio>
          <el-radio v-model="agentFormData.tool" value="curl">curl</el-radio>
        </el-form-item>
        <el-form-item
          :label="$t('serverPage.reportURL')"
          prop="reportURL"
          :rules="[
            {
              required: true,
              message: $t('requiredTips', {
                field: $t('serverPage.reportURL'),
              }),
              trigger: 'blur',
            },
          ]"
        >
          <el-input v-model="agentFormData.reportURL" autocomplete="off" />
        </el-form-item>
        <el-form-item :label="$t('serverPage.turnOnWeb')" prop="webState">
          <el-radio v-model="agentFormData.webState" :value="1">{{
            $t('boolOption[1]')
          }}</el-radio>
          <el-radio v-model="agentFormData.webState" :value="0">{{
            $t('boolOption[0]')
          }}</el-radio>
        </el-form-item>
        <el-form-item
          v-show="agentFormData.webState === 1"
          :label="$t('serverPage.webPort')"
          prop="webPort"
        >
          <el-input v-model="agentFormData.webPort" autocomplete="off" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="agentDialogVisible = false">
          {{ $t('cancel') }}
        </el-button>
        <el-button
          :disabled="agentFormProps.disabled"
          type="primary"
          @click="installAgent"
        >
          {{ $t('confirm') }}
        </el-button>
      </template>
    </el-dialog>
    <el-dialog
      v-model="projectDialogVisible"
      :title="$t('manage')"
      :close-on-click-modal="false"
      :fullscreen="appStore.isMobile"
    >
      <el-table
        border
        stripe
        highlight-current-row
        :data="projectData"
        @selection-change="handleProjectSelectionChange"
      >
        <el-table-column type="selection" width="55" />
        <el-table-column width="60" prop="projectId" :label="$t('project')" />
        <el-table-column :label="$t('name')">
          <template #default="scope">
            {{ scope.row.project.name }}
          </template>
        </el-table-column>
        <el-table-column width="160" :label="$t('branch')" align="center">
          <template #default="scope">
            {{ scope.row.project.branch }}
          </template>
        </el-table-column>
        <el-table-column :label="$t('environment')" align="center">
          <template #default="scope">
            {{ $t(`envOption[${scope.row.project.environment || 0}]`) }}
          </template>
        </el-table-column>
      </el-table>
      <template #footer>
        <Button
          type="danger"
          :permissions="[pms.UnbindServerProject]"
          @click="handleUnbindProject"
        >
          {{ $t('unbind') }}
        </Button>
        <el-button @click="projectDialogVisible = false">
          {{ $t('cancel') }}
        </el-button>
      </template>
    </el-dialog>
  </el-row>
</template>

<script lang="ts" setup>
import pms from '@/permission'
import { Button, Switch } from '@/components/Permission'
import {
  Files,
  Refresh,
  Plus,
  Edit,
  DocumentCopy,
  DataAnalysis,
} from '@element-plus/icons-vue'
import type { ElForm } from 'element-plus'
import { getNamespace } from '@/utils/namespace'
import {
  ServerList,
  ServerPublicKey,
  ServerAdd,
  ServerEdit,
  ServerCheck,
  ServerToggle,
  ServerData,
  ServerInstallAgent,
  ServerProjectList,
  ServerProjectUnbind,
} from '@/api/server'
import { HttpResponse } from '@/api/types'
import { NamespaceKey, getNamespaceId } from '@/utils/namespace'
import { ref, computed } from 'vue'
import { copy, humanSize } from '@/utils'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ProjectServerData } from '@/api/project'
import { useAppStore } from '@/store/modules/app'
defineOptions({ name: 'ServerIndex' })
const appStore = useAppStore()
const { t } = useI18n()
const router = useRouter()
const dialogVisible = ref(false)
const projectDialogVisible = ref(false)
const agentDialogVisible = ref(false)
const serverName = ref('')
const serverHost = ref('')
const tableLoading = ref(false)
const tableData = ref<ServerList['datagram']['list']>([])
const pagination = ref({ page: 1, rows: 20 })
const selectedItems = ref<ServerList['datagram']['list']>([])
const projectData = ref<ServerProjectList['datagram']['list']>([])
const selectedProjectItems = ref<ServerProjectList['datagram']['list']>([])
const form = ref<InstanceType<typeof ElForm>>()
const tempFormData = {
  id: 0,
  namespaceId: getNamespace()['id'],
  name: '',
  os: 'linux',
  ip: '',
  port: 22,
  owner: '',
  path: '/root/.ssh/id_rsa',
  password: '',
  jumpIP: '',
  jumpPort: 0,
  jumpOwner: '',
  jumpPath: '',
  jumpPassword: '',
  description: '',
}
const formData = ref(tempFormData)
const formProps = ref({
  loading: false,
  showAdvance: false,
  copyPubLoading: false,
  disabled: false,
  loginType: 'key',
  jumpLoginType: 'key',
})

const uploading = ref(false)
const uploadHref = computed(() => {
  return `${
    import.meta.env.VITE_APP_BASE_API
  }/server/import?${NamespaceKey}=${getNamespaceId()}`
})

const agentForm = ref<InstanceType<typeof ElForm>>()
const agentFormData = ref({
  installPath: '',
  reportURL: '',
  tool: 'wget',
  webState: 1,
  webPort: '',
})
const agentFormProps = ref({
  disabled: false,
})

getList()

const tablePage = computed(() => {
  let _tableData = tableData.value
  if (serverName.value !== '') {
    _tableData = tableData.value.filter(
      (item) => item.name.indexOf(serverName.value) !== -1
    )
  }
  if (serverHost.value !== '') {
    _tableData = tableData.value.filter(
      (item) => item.ip.indexOf(serverHost.value) !== -1
    )
  }
  return {
    list: _tableData.slice(
      (pagination.value.page - 1) * pagination.value.rows,
      pagination.value.page * pagination.value.rows
    ),
    total: _tableData.length,
  }
})

function getList() {
  tableLoading.value = true
  new ServerList()
    .request()
    .then((response) => {
      tableData.value = response.data.list
    })
    .finally(() => {
      tableLoading.value = false
    })
}

function refresList() {
  serverName.value = ''
  serverHost.value = ''
  pagination.value.page = 1
  getList()
}

function getPublicKey() {
  formProps.value.copyPubLoading = true
  new ServerPublicKey({ path: formData.value.path })
    .request()
    .then((response) => {
      copy(response.data.key)
      ElMessage.success(t('serverPage.copyPubTips'))
    })
    .finally(() => {
      formProps.value.copyPubLoading = false
    })
}
function handleInstallAgent() {
  if (selectedItems.value.length === 0) {
    ElMessage.warning(t('serverPage.selectItem'))
  } else {
    agentDialogVisible.value = true
  }
}

function handlePageChange(val = 1) {
  pagination.value.page = val
  getList()
}

function handleSelectionChange(value: ServerData[]) {
  selectedItems.value = value
}

function beforeUpload() {
  uploading.value = true
  return true
}

function handleUploadSuccess(response: HttpResponse<string>) {
  if (response.code > 0) {
    ElMessage.error(t('serverPage.uploadFailed', { detail: response.message }))
  } else {
    ElMessage.success(t('success'))
  }
  getList()
  uploading.value = false
  return true
}

function handleUploadError(err: Error) {
  ElMessage.error(err.message)
  uploading.value = false
  return true
}

function handleAdd() {
  restoreFormData()
  dialogVisible.value = true
}

function handleEdit(data: ServerData) {
  formData.value = Object.assign({}, data)
  formProps.value.loginType = data.path === '' ? 'user' : 'key'
  formProps.value.jumpLoginType = data.jumpPath === '' ? 'user' : 'key'
  dialogVisible.value = true
}

function handleCopy(data: ServerData) {
  formData.value = Object.assign({}, data)
  formData.value.id = 0
  dialogVisible.value = true
}

function handleProject(data: ServerData) {
  projectDialogVisible.value = true
  projectData.value = []
  new ServerProjectList({ id: data.id })
    .request()
    .then((response) => {
      projectData.value = response.data.list
    })
    .finally(() => {
      tableLoading.value = false
    })
}

function handleProjectSelectionChange(value: ProjectServerData[]) {
  selectedProjectItems.value = value
}

function handleUnbindProject() {
  if (selectedProjectItems.value.length === 0) {
    return
  }
  ElMessageBox.confirm(t('serverPage.unbindProjectTips'), t('tips'), {
    confirmButtonText: t('confirm'),
    cancelButtonText: t('cancel'),
    type: 'warning',
  })
    .then(() => {
      new ServerProjectUnbind({
        ids: selectedProjectItems.value.map((_) => _.id),
      })
        .request()
        .then(() => {
          ElMessage.success(t('success'))
          projectDialogVisible.value = false
        })
    })
    .catch(() => {
      ElMessage.info(t('cancel'))
    })
}

function handleMonitor(data: ServerData) {
  router.push({ path: '/server/agent', query: { serverId: data.id } })
}

function onSwitchState(value: boolean, index: number) {
  index = (pagination.value.page - 1) * pagination.value.rows + index
  const data = tableData.value[index]
  if (value) {
    new ServerToggle({ id: data.id, state: value ? 1 : 0 })
      .request()
      .then(() => {
        ElMessage.success(t('serverPage.rebindProject'))
        tableData.value[index].state = value ? 1 : 0
      })
  } else {
    ElMessageBox.confirm(t('removeTips', { name: data.name }), t('tips'), {
      confirmButtonText: t('confirm'),
      cancelButtonText: t('cancel'),
      type: 'warning',
    })
      .then(() => {
        new ServerToggle({ id: data.id, state: value ? 1 : 0 })
          .request()
          .then(() => {
            tableData.value[index].state = value ? 1 : 0
          })
      })
      .catch(() => {
        ElMessage.info(t('cancel'))
      })
  }
}

function check() {
  form.value?.validate((valid) => {
    if (valid) {
      formProps.value.loading = true
      formProps.value.disabled = true
      new ServerCheck(formData.value)
        .request()
        .then(() => {
          ElMessage.success(t('serverPage.connected'))
        })
        .finally(() => {
          formProps.value.loading = false
          formProps.value.disabled = false
        })
      return Promise.resolve()
    } else {
      return Promise.reject()
    }
  })
}

function submit() {
  form.value?.validate((valid) => {
    if (typeof formData.value.jumpPort !== 'number') {
      formData.value.jumpPort = 0
    }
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
  new ServerAdd(formData.value)
    .request()
    .then(() => {
      getList()
      dialogVisible.value = false
      ElMessage.success(t('success'))
    })
    .finally(() => {
      formProps.value.disabled = false
    })
}

function edit() {
  formProps.value.disabled = true
  new ServerEdit(formData.value)
    .request()
    .then(() => {
      getList()
      dialogVisible.value = false
      ElMessage.success(t('success'))
    })
    .finally(() => {
      formProps.value.disabled = false
    })
}

function installAgent() {
  agentForm.value?.validate((valid) => {
    if (valid) {
      agentFormProps.value.disabled = true
      if (agentFormData.value.webState === 0) {
        agentFormData.value.webPort = ''
      }

      new ServerInstallAgent({
        ids: selectedItems.value.map((_) => _.id),
        ...agentFormData.value,
      })
        .request()
        .then(() => {
          ElMessage.warning(t('serverPage.installAgentTips'))
          agentDialogVisible.value = false
        })
        .finally(() => {
          agentFormProps.value.disabled = false
        })
      return Promise.resolve()
    } else {
      return Promise.reject()
    }
  })
}

function restoreFormData() {
  formData.value = { ...tempFormData }
}

function getOS(osInfo: string): string {
  if (osInfo === '') return ''
  return osInfo.split('|')[0]
}

function getOSIcon(osInfo: string): string {
  if (osInfo === '') return ''
  else if (osInfo.toLowerCase().includes('centos')) return 'centos'
  else if (osInfo.toLowerCase().includes('ubuntu')) return 'ubuntu'
  else return 'question-mark-blue'
}

function getOSDetail(osInfo: string): string {
  if (osInfo === '') return ''
  const osArr = osInfo.split('|')
  return osArr[1] + ' cores ' + humanSize(Number(osArr[2]) * 1024)
}
</script>
<style lang="scss" scoped>
@use '@/styles/mixin.scss' as *;
.template-dialog {
  padding-right: 10px;
  height: 400px;
  overflow-y: auto;
  @include scrollBar();
}
</style>
