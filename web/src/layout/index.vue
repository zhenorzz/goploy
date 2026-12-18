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
    openSidebar: app.sidebar.opened,
    withoutAnimation: app.sidebar.withoutAnimation,
    mobile: app.isMobile,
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
  &.mobile.openSidebar {
    position: fixed;
    top: 0;
  }
}

.hideSidebar .fixed-header {
  width: calc(100% - 54px);
}

.mobile .fixed-header {
  width: 100%;
}
</style>
