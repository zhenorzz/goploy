<template>
  <el-switch v-if="show" />
</template>
<script lang="ts" setup>
import { usePermission } from './usePermission'
const props = defineProps<{ permissions?: number[] }>()
const show = usePermission(props)
</script>
