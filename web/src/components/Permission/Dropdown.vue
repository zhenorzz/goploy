<template>
  <el-dropdown v-if="show">
    <slot />
    <template #dropdown>
      <slot name="dropdown" />
    </template>
  </el-dropdown>
</template>
<script lang="ts" setup>
import { usePermission } from './usePermission'
const props = defineProps<{ permissions?: number[] }>()
const show = usePermission(props)
</script>
