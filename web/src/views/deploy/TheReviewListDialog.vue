<template>
  <el-dialog
    v-model="dialogVisible"
    :title="$t('review')"
    :fullscreen="appStore.isMobile"
  >
    <el-table
      v-loading="tableLoading"
      border
      stripe
      highlight-current-row
      max-height="447px"
      :data="tableData"
    >
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column
        prop="projectName"
        :label="$t('projectName')"
        width="150"
      >
        <template #default>
          {{ projectRow.name }}
        </template>
      </el-table-column>
      <el-table-column
        prop="branch"
        :label="$t('branch')"
        width="150"
        align="center"
      >
        <template #default="scope">
          <RepoURL
            style="font-size: 12px"
            :url="projectRow.url"
            :suffix="'/tree/' + scope.row.branch.split('/').pop()"
            :text="scope.row.branch"
          >
          </RepoURL>
        </template>
      </el-table-column>
      <el-table-column
        prop="commitId"
        :label="$t('deployPage.commit')"
        width="115"
      >
        <template #default="scope">
          <RepoURL
            style="font-size: 12px"
            :url="projectRow.url"
            :suffix="`/commit/${scope.row.commitId}`"
            :text="scope.row.commitId ? scope.row.commitId.substring(0, 8) : ''"
          >
          </RepoURL>
        </template>
      </el-table-column>
      <el-table-column
        prop="state"
        :label="$t('state')"
        width="90"
        align="center"
      >
        <template #default="scope">
          <el-tag
            size="small"
            effect="light"
            :type="reviewStateTagType[scope.row.state || 0]"
          >
            {{ $t(`deployPage.reviewStateOption[${scope.row.state || 0}]`) }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="creator" :label="$t('creator')" align="center" />
      <el-table-column prop="editor" :label="$t('editor')" align="center" />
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
        width="180"
        align="center"
        :fixed="appStore.isMobile ? false : 'right'"
      >
        <template #default="scope">
          <el-button
            type="success"
            :disabled="scope.row.state !== 0"
            @click="handleProjectReview(scope.row, 1)"
          >
            {{ $t('approve') }}
          </el-button>
          <el-button
            type="danger"
            :disabled="scope.row.state !== 0"
            @click="handleProjectReview(scope.row, 2)"
          >
            {{ $t('deny') }}
          </el-button>
        </template>
      </el-table-column>
    </el-table>
    <el-pagination
      v-model:current-page="pagination.page"
      v-model:page-size="pagination.rows"
      hide-on-single-page
      :total="pagination.total"
      style="margin-top: 10px; text-align: right"
      background
      layout="sizes, total, prev, pager, next"
      @size-change="handleSizeChange"
      @current-change="handlePageChange"
    />
    <template #footer>
      <el-button @click="dialogVisible = false">
        {{ $t('cancel') }}
      </el-button>
    </template>
  </el-dialog>
</template>

<script lang="ts" setup>
import RepoURL from '@/components/RepoURL/index.vue'
import { DeployReview } from '@/api/deploy'
import { ProjectData, ProjectReviewList } from '@/api/project'
import { watch, ref, reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/store/modules/app'
const appStore = useAppStore()
const dialogVisible = defineModel<boolean>({ default: false })
const props = defineProps<{
  projectRow: ProjectData
}>()
const { t } = useI18n()
const reviewStateTagType = ['warning', 'success', 'danger'] as const
const pagination = reactive({ page: 1, rows: 11, total: 0 })
const tableData = ref<ProjectReviewList['datagram']['list']>([])
watch(dialogVisible, (val) => {
  if (val === true) {
    handlePageChange()
  }
})

const tableLoading = ref(false)
const getReviewList = () => {
  tableLoading.value = true
  new ProjectReviewList({ id: props.projectRow.id }, pagination)
    .request()
    .then((response) => {
      tableData.value = response.data.list
      pagination.total = response.data.pagination.total
    })
    .finally(() => {
      tableLoading.value = false
    })
}

const handleSizeChange = (rows: number) => {
  pagination.rows = rows
  handlePageChange(1)
}

const handlePageChange = (page = 1) => {
  pagination.page = page
  getReviewList()
}

const handleProjectReview = (data: { id: number }, state: number) => {
  if (state === 1) {
    ElMessageBox.confirm(t('deployPage.reviewTips'), t('tips'), {
      confirmButtonText: t('confirm'),
      cancelButtonText: t('cancel'),
      type: 'warning',
    })
      .then(() => {
        new DeployReview({ projectReviewId: data.id, state })
          .request()
          .then(() => {
            dialogVisible.value = false
          })
      })
      .catch(() => {
        ElMessage.info(t('cancel'))
      })
  } else {
    new DeployReview({ projectReviewId: data.id, state }).request().then(() => {
      dialogVisible.value = false
    })
  }
}
</script>
