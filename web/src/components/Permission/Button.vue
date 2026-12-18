<template>
  <el-tooltip
    v-if="show && tooltip"
    effect="dark"
    :content="tooltip"
    placement="bottom"
  >
    <el-button v-bind="$attrs"><slot /></el-button>
  </el-tooltip>
  <el-button v-else-if="show" v-bind="$attrs">
    <slot v-if="content" />
  </el-button>
</template>
<script lang="ts" setup>
import { usePermission } from './usePermission'
import { useSlots, ref, onMounted } from 'vue'

defineOptions({ inheritAttrs: false })

const props = defineProps<{ permissions?: number[]; tooltip?: string }>()
const show = usePermission(props)

const slots = useSlots()
const content = ref(false)
onMounted(() => {
  if (slots.default && slots.default().length) {
    content.value = true
  }
})
</script>
