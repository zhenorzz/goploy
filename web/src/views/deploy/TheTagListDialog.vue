<template>
  <el-dialog
    v-model="dialogVisible"
    :title="$t('tag')"
    :fullscreen="appStore.isMobile"
    :show-close="false"
    :close-on-press-escape="false"
    :close-on-click-modal="false"
  >
    <el-table
      v-loading="tableLoading"
      border
      stripe
      highlight-current-row
      max-height="447px"
      :data="tableData"
    >
      <el-table-column type="expand">
        <template #default="scope">
          <div style="white-space: pre-line">
            {{ scope.row.diff }}
          </div>
        </template>
      </el-table-column>
      <el-table-column prop="tag" :label="$t('tag')">
        <template #default="scope">
          <RepoURL
            style="font-size: 12px"
            :url="projectRow.url"
            :suffix="'/tree/' + scope.row.tag"
            :text="scope.row.tag"
          >
          </RepoURL>
        </template>
      </el-table-column>
      <el-table-column
        prop="commit"
        :label="$t('deployPage.commit')"
        width="80"
      >
        <template #default="scope">
          <RepoURL
            style="font-size: 12px"
            :url="projectRow.url"
            :suffix="'/tree/' + scope.row.commit"
            :text="scope.row.commit.substring(0, 6)"
          >
          </RepoURL>
        </template>
      </el-table-column>
      <el-table-column
        prop="author"
        :label="$t('deployPage.author')"
        width="100"
        show-overflow-tooltip
      />
      <el-table-column
        prop="message"
        :label="$t('message')"
        width="200"
        show-overflow-tooltip
      />
      <el-table-column :label="$t('time')" width="160" align="center">
        <template #default="scope">
          {{ parseTime(scope.row.timestamp) }}
        </template>
      </el-table-column>
      <el-table-column
        prop="operation"
        :label="$t('op')"
        width="160"
        align="center"
        :fixed="appStore.isMobile ? false : 'right'"
      >
        <template #default="scope">
          <slot
            name="tableOP"
            :row="scope.row"
            v-bind="{ $index: scope.$index }"
            :column="scope.column"
          ></slot>
        </template>
      </el-table-column>
    </el-table>
    <template #footer>
      <el-button @click="cancel">
        {{ $t('cancel') }}
      </el-button>
    </template>
  </el-dialog>
</template>
<script lang="ts" setup>
import RepoURL from '@/components/RepoURL/index.vue'
import { ProjectData } from '@/api/project'
import { RepositoryTagList } from '@/api/repository'
import { parseTime } from '@/utils'
import { watch, ref } from 'vue'
import { useAppStore } from '@/store/modules/app'
const appStore = useAppStore()
const dialogVisible = defineModel<boolean>({ default: false })
const props = defineProps<{
  projectRow: ProjectData
}>()
const emit = defineEmits<{ cancel: [] }>()
const tableLoading = ref(false)
const tableData = ref<RepositoryTagList['datagram']['list']>([])
watch(dialogVisible, (val) => {
  if (val === true) {
    tableLoading.value = true
    new RepositoryTagList({ id: props.projectRow.id })
      .request()
      .then((response) => {
        tableData.value = response.data.list
      })
      .finally(() => {
        tableLoading.value = false
      })
  }
})

function cancel() {
  emit('cancel')
  dialogVisible.value = false
}
</script>
