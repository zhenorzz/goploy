<template>
  <div v-if="!(item.meta && item.meta.hidden)" class="menu-wrapper">
    <template
      v-if="
        onlyOneChild &&
        (!onlyOneChild.children || onlyOneChild.noShowingChildren)
      "
    >
      <app-link v-if="onlyOneChild.meta" :to="resolvePath(onlyOneChild.path)">
        <el-menu-item
          :index="resolvePath(onlyOneChild.path)"
          :class="{ 'submenu-title-no-dropdown': !isNest }"
        >
          <svg-icon
            v-if="onlyOneChild.meta.icon || (item.meta && item.meta.icon)"
            :icon-class="onlyOneChild.meta.icon || item.meta?.icon || ''"
          />
          <template #title>
            <span class="menu-title">
              {{ $t(`route.${onlyOneChild.meta.title}`) }}
            </span>
          </template>
        </el-menu-item>
      </app-link>
    </template>

    <el-sub-menu v-else ref="subMenu" :index="resolvePath(item.path)">
      <template #title>
        <svg-icon
          v-if="item.meta && item.meta.icon"
          :icon-class="(item.meta?.icon as string)"
        />
        <span class="menu-title">{{ $t(`route.${item.meta?.title}`) }}</span>
      </template>
      <sidebar-item
        v-for="child in item.children"
        :key="child.path"
        :is-nest="true"
        :item="child"
        :base-path="resolvePath(child.path)"
        class="nest-menu"
      />
    </el-sub-menu>
  </div>
</template>

<script lang="ts" setup>
import { computed, ref } from 'vue'
import type { RouteRecordRaw } from 'vue-router'
import path from 'path-browserify'
import { isExternal } from '@/utils/validate'
import AppLink from './Link.vue'
import { useFixiOSBug } from './FixiOSBug'

defineOptions({ name: 'SidebarItem' })

const props = withDefaults(
  defineProps<{
    item: RouteRecordRaw
    isNest?: boolean
    basePath?: string
  }>(),
  {
    isNest: false,
    basePath: '',
  }
)

const subMenu = ref<{ handleMouseleave?: (event: MouseEvent) => void }>()
useFixiOSBug(subMenu)

const onlyOneChild = computed<
  (RouteRecordRaw & { noShowingChildren?: boolean }) | null
>(() => {
  const showingChildren = (props.item.children ?? []).filter(
    (child) => !child.meta?.hidden
  )
  if (showingChildren.length === 1) {
    return showingChildren[0]
  }
  if (showingChildren.length === 0) {
    return { ...props.item, path: '', noShowingChildren: true }
  }
  return null
})

function resolvePath(routePath: string) {
  if (isExternal(routePath)) {
    return routePath
  }
  if (isExternal(props.basePath)) {
    return props.basePath
  }
  return path.resolve(props.basePath, routePath)
}
</script>
