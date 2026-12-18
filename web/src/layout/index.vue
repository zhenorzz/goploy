<template>
  <div :class="classObj" class="app-wrapper">
    <div>
      <Navbar />
    </div>
    <div class="main-container">
      <TagsView />
      <AppMain />
    </div>
  </div>
</template>
<script lang="ts" setup>
import { Navbar, AppMain, TagsView } from './components'
import ResizeHandler from './mixin/ResizeHandler'
import { computed, onBeforeUnmount } from 'vue'
import { useAppStore } from '@/store/modules/app'
import { useWebsocketStore } from '@/store/modules/websocket'
defineOptions({ name: 'Layout' })
const app = useAppStore()
const classObj = computed(() => {
  return {
    'is-sidebar-open': app.sidebar.opened,
    'is-without-animation': app.sidebar.withoutAnimation,
    'is-mobile': app.isMobile,
  }
})
ResizeHandler()
const socket = useWebsocketStore()
socket.init()
onBeforeUnmount(() => socket.close())
</script>

<style lang="scss" scoped>
@use '@/styles/mixin.scss' as *;

.app-wrapper {
  @include clearfix;
  position: relative;
  height: 100%;
  width: 100%;
  &.is-mobile.is-sidebar-open {
    position: fixed;
    top: 0;
  }
}
</style>
