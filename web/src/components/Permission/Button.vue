<template>
  <el-button v-if="show && content"><slot /></el-button>
  <el-button v-else-if="show"></el-button>
</template>
<script lang="ts" setup>
import { usePermission } from './usePermission'
import { useSlots, ref, onMounted } from 'vue'
const props = defineProps<{ permissions?: number[] }>()
const show = usePermission(props)

const slots = useSlots()
const content = ref(false)
onMounted(() => {
  if (slots.default && slots.default().length) {
    content.value = true
  }
})
</script>
