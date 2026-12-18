<template>
  <el-dialog
    v-model="dialogVisible"
    :fullscreen="appStore.isMobile"
    :close-on-press-escape="false"
    :close-on-click-modal="false"
    :before-close="handleBeforeClose"
  >
    <template #header>
      <div class="commit-dialog-header">
        <span class="commit-dialog-title">{{ type }}</span>
        <template v-if="projectRow.name">
          <span class="commit-dialog-sep">/</span>
          <span class="commit-dialog-project">{{ projectRow.name }}</span>
        </template>
      </div>
    </template>
    <el-row justify="end">
      <el-radio-group
        v-model="type"
        style="margin-bottom: 10px"
        @change="handleChangeType"
      >
        <el-radio-button :value="types.commit">{{
          types.commit
        }}</el-radio-button>
        <el-radio-button :value="types.tag">{{ types.tag }}</el-radio-button>
      </el-radio-group>
    </el-row>
    <el-select
      v-if="type == types.commit"
      v-model="branch"
      v-loading="branchLoading"
      filterable
      default-first-option
      :placeholder="$t('deployPage.selectBranchPlaceholder')"
      style="width: 100%; margin-bottom: 10px"
      @change="getCommitList"
    >
      <el-option
        v-for="item in branchOption"
        :key="item"
        :label="item"
        :value="item"
      />
    </el-select>
    <slot></slot>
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
          <div class="commit-diff-wrap">
            <pre v-if="scope.row.diff" class="commit-diff-block"><template
              v-for="(line, lineIdx) in parseDiffLines(scope.row.diff)"
              :key="lineIdx"
            ><span
                v-for="(seg, segIdx) in line"
                :key="segIdx"
                :class="seg.cls"
              >{{ seg.text }}</span
            >{{ '\n' }}</template></pre>
            <span v-else class="commit-diff-empty">-</span>
          </div>
        </template>
      </el-table-column>
      <el-table-column v-if="type == types.tag" prop="tag" :label="$t('tag')">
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
        prop="message"
        min-width="220"
        :label="$t('message')"
        show-overflow-tooltip
      />
      <el-table-column
        prop="commit"
        :label="$t('deployPage.commit')"
        width="100"
      >
        <template #default="scope">
          <RepoURL
            style="font-size: 12px"
            :url="projectRow.url"
            :suffix="`/commit/${scope.row.commit}`"
            :text="scope.row.commit.substring(0, 6)"
          >
          </RepoURL>
        </template>
      </el-table-column>
      <el-table-column
        prop="author"
        width="130"
        :label="$t('deployPage.author')"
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
        width="100"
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
import {
  RepositoryBranchList,
  RepositoryCommitList,
  RepositoryTagList,
} from '@/api/repository'
import { ProjectData } from '@/api/project'
import { parseTime } from '@/utils'
import { parseDiffLines } from './diff'
import { watch, ref } from 'vue'
import { useAppStore } from '@/store/modules/app'
const appStore = useAppStore()
const dialogVisible = defineModel<boolean>({ default: false })
const props = defineProps<{
  projectRow: ProjectData
}>()
const emit = defineEmits<{ cancel: [] }>()

const types = {
  commit: 'Commit',
  tag: 'Tag',
}
const type = ref(types.commit)

const branchLoading = ref(false)
const branchOption = ref<RepositoryBranchList['datagram']['list']>([])
const branch = ref('')
const tableData = ref<RepositoryCommitList['datagram']['list']>([])
watch(dialogVisible, (val) => {
  if (val === true) {
    type.value = types.commit
    branchLoading.value = true
    branchOption.value = []
    branch.value = ''
    tableData.value = []
    new RepositoryBranchList({ id: props.projectRow.id })
      .request()
      .then((response) => {
        branchOption.value = response.data.list.filter((element) => {
          return element.indexOf('HEAD') === -1
        })
        const matched = branchOption.value.find(
          (item) =>
            item === props.projectRow.branch ||
            item.endsWith('/' + props.projectRow.branch)
        )
        if (matched) {
          branch.value = matched
          getCommitList()
        }
      })
      .finally(() => {
        branchLoading.value = false
      })
  }
})

const tableLoading = ref(false)
const getCommitList = () => {
  tableLoading.value = true
  new RepositoryCommitList({
    id: props.projectRow.id,
    branch: branch.value,
  })
    .request()
    .then((response) => {
      tableData.value = response.data.list.map((element) => {
        return Object.assign(element, {
          projectId: props.projectRow.id,
          branch: branch.value,
        })
      })
    })
    .finally(() => {
      tableLoading.value = false
    })
}

const getTagList = () => {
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

function handleChangeType() {
  tableData.value = []
  if (type.value == types.tag) {
    getTagList()
  } else if (branch.value) {
    getCommitList()
  }
}

function handleBeforeClose() {
  cancel()
}

function cancel() {
  emit('cancel')
  dialogVisible.value = false
  type.value = types.commit
}
</script>
<style lang="scss" scoped>
.commit-dialog-header {
  display: flex;
  align-items: center;
  gap: 8px;
}

.commit-dialog-title {
  font-size: 16px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.commit-dialog-sep {
  color: var(--el-text-color-placeholder);
}

.commit-dialog-project {
  font-size: 15px;
  font-weight: 600;
  color: var(--el-text-color-regular);
}

.commit-diff-wrap {
  padding: 8px 16px 8px 48px;
}

.commit-diff-block {
  margin: 0;
  padding: 10px 12px;
  border-radius: var(--radius-md);
  background-color: #121921;
  border: 1px solid #243240;
  font-family: 'JetBrains Mono', 'Cascadia Mono', Consolas, Menlo, Monaco,
    monospace;
  font-size: 12px;
  line-height: 1.55;
  color: #dce4ee;
  white-space: pre-wrap;
  word-break: break-all;
}

.commit-diff-empty {
  color: var(--el-text-color-placeholder);
}

.diff-add {
  color: #4ade80;
}

.diff-del {
  color: #f87171;
}

.diff-hunk {
  color: #79bbff;
}
</style>
