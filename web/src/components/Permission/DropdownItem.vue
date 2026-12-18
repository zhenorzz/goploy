<template>
  <el-dropdown-item v-if="show"><slot /></el-dropdown-item>
</template>
<script lang="ts" setup>
import { usePermission } from './usePermission'
const props = defineProps<{ permissions?: number[] }>()
const show = usePermission(props)
</script>
