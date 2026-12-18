<template>
  <el-row class="app-container">
    <el-row class="app-bar" justify="space-between">
      <el-row>
        <el-input
          v-model="account"
          style="width: 200px"
          :placeholder="$t('logPage.filterAccount')"
        />
        <el-button
          :loading="tableLoading"
          type="primary"
          :icon="Search"
          @click="searchList"
        />
      </el-row>
    </el-row>
    <el-row class="app-table">
      <el-table
        v-loading="tableLoading"
        stripe
        highlight-current-row
        height="100%"
        :data="tableData"
      >
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="account" :label="$t('account')" width="110" />
        <el-table-column
          prop="remoteAddr"
          :label="$t('logPage.remoteAddr')"
          width="160"
        />
        <el-table-column
          prop="referer"
          :label="$t('logPage.referer')"
          width="200"
        />
        <el-table-column
          prop="userAgent"
          :label="$t('logPage.userAgent')"
          width="160"
          show-overflow-tooltip
        />
        <el-table-column
          prop="reason"
          :label="$t('logPage.reason')"
          show-overflow-tooltip
        />
        <el-table-column
          prop="loginTime"
          :label="$t('logPage.loginTime')"
          width="160"
        />
      </el-table>
    </el-row>
    <el-row justify="end" class="app-page">
      <el-pagination
        :total="pagination.total"
        :page-size="pagination.rows"
        background
        layout="total, prev, pager, next"
        @current-change="handlePageChange"
      />
    </el-row>
  </el-row>
</template>

<script lang="ts" setup>
import { Search } from '@element-plus/icons-vue'
import { LoginLogList, LoginLogTotal } from '@/api/log'
import { ref } from 'vue'
defineOptions({ name: 'LoginLog' })
const account = ref('')
const tableLoading = ref(false)
const tableData = ref<LoginLogList['datagram']['list']>([])
const pagination = ref({ page: 1, rows: 20, total: 0 })

getList()
getTotal()

function searchList() {
  pagination.value.page = 1
  getList()
  getTotal()
}

function getList() {
  tableLoading.value = true
  tableData.value = []
  new LoginLogList({ account: account.value }, pagination.value)
    .request()
    .then((response) => {
      tableData.value = response.data.list
    })
    .finally(() => {
      tableLoading.value = false
    })
}

function getTotal() {
  new LoginLogTotal({ account: account.value }).request().then((response) => {
    pagination.value.total = response.data.total
  })
}

function handlePageChange(val = 1) {
  pagination.value.page = val
  getList()
}
</script>
