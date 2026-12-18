<template>
  <el-link v-if="show"><slot /></el-link>
</template>
<script lang="ts" setup>
import { usePermission } from './usePermission'
const props = defineProps<{ permissions?: number[] }>()
const show = usePermission(props)
</script>
