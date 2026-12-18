<template>
  <el-config-provider :locale="locale[$i18n.locale]">
    <router-view />
  </el-config-provider>
</template>
<script lang="ts" setup>
import { ElConfigProvider } from 'element-plus'
import { elementLocale } from '@/lang'

defineOptions({ name: 'App' })
const locale = elementLocale
</script>
