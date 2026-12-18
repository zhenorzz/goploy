<template>
  <div id="tags-view-container" ref="containerRef" class="tags-view-container">
    <scroll-pane
      ref="scrollPane"
      class="tags-view-wrapper"
      :tag-refs="tagRefs"
      @scroll="handleScroll"
    >
      <router-link
        v-for="(tag, index) in visitedViews"
        :ref="(el) => setTagRef(el, index)"
        :key="tag.path"
        :class="{ 'is-active': isActive(tag) }"
        :to="{ path: tag.path, query: tag.query }"
        class="tags-view-item"
        @click.middle="!isAffix(tag) ? closeSelectedTag(tag) : ''"
        @contextmenu.prevent="openMenu(tag, $event)"
      >
        {{ $t('route.' + tag.title) }}
        <Close
          v-if="!isAffix(tag)"
          class="el-icon-close"
          @click.prevent.stop="closeSelectedTag(tag)"
        />
      </router-link>
    </scroll-pane>
    <ul
      v-if="selectedTag"
      v-show="visible"
      :style="{ left: left + 'px', top: top + 'px' }"
      class="contextmenu"
    >
      <li @click="refreshSelectedTag(selectedTag)">
        {{ $t('tagsView.refresh') }}
      </li>
      <li v-if="!isAffix(selectedTag)" @click="closeSelectedTag(selectedTag)">
        {{ $t('tagsView.close') }}
      </li>
      <li @click="closeOthersTags">{{ $t('tagsView.closeOthers') }}</li>
      <li @click="closeAllTags(selectedTag)">{{ $t('tagsView.closeAll') }}</li>
    </ul>
  </div>
</template>

<script lang="ts" setup>
import { Close } from '@element-plus/icons-vue'
import ScrollPane from './ScrollPane.vue'
import path from 'path-browserify'
import {
  computed,
  nextTick,
  onBeforeUnmount,
  onBeforeUpdate,
  onMounted,
  ref,
  watch,
  type ComponentPublicInstance,
} from 'vue'
import { useRoute, useRouter, type RouteRecordRaw } from 'vue-router'
import { usePermissionStore } from '@/store/modules/permission'
import { useTagsViewStore } from '@/store/modules/tagsView'
import type { TagView } from '@/store/modules/tagsView/types'

const route = useRoute()
const router = useRouter()
const tagsViewStore = useTagsViewStore()
const permissionStore = usePermissionStore()

const containerRef = ref<HTMLElement>()
const scrollPane = ref<InstanceType<typeof ScrollPane>>()
const visible = ref(false)
const top = ref(0)
const left = ref(0)
const selectedTag = ref<TagView | null>(null)
const affixTags = ref<TagView[]>([])
const tagRefs = ref<ComponentPublicInstance[]>([])

const visitedViews = computed(() => tagsViewStore.visitedViews)
const routes = computed(() => permissionStore.routes)

watch(
  () => route.fullPath,
  () => {
    addTags()
    moveToCurrentTag()
  }
)

watch(visible, (value) => {
  if (value) {
    document.body.addEventListener('click', closeMenu)
  } else {
    document.body.removeEventListener('click', closeMenu)
  }
})

onMounted(() => {
  initTags()
  addTags()
})

onBeforeUpdate(() => {
  tagRefs.value = []
})

onBeforeUnmount(() => {
  document.body.removeEventListener('click', closeMenu)
})

function setTagRef(
  el: Element | ComponentPublicInstance | null,
  index: number
) {
  if (el && '$el' in el) {
    tagRefs.value[index] = el
  }
}

function isActive(tag: TagView) {
  return tag.path === route.path
}

function isAffix(tag: TagView) {
  return Boolean(tag.meta && tag.meta.affix)
}

function filterAffixTags(
  routeList: RouteRecordRaw[],
  basePath = '/'
): TagView[] {
  const tags: TagView[] = []
  routeList.forEach((item) => {
    if (item.meta && item.meta.affix) {
      const tagPath = path.resolve(basePath, item.path)
      tags.push({
        fullPath: tagPath,
        path: tagPath,
        name: item.name,
        meta: { ...item.meta },
      })
    }
    if (item.children) {
      tags.push(...filterAffixTags(item.children, item.path))
    }
  })
  return tags
}

function initTags() {
  affixTags.value = filterAffixTags(routes.value)
  for (const tag of affixTags.value) {
    // Must have tag name
    if (tag.name) {
      tagsViewStore.addVisitedView(tag)
    }
  }
}

function addTags() {
  if (route.name) {
    tagsViewStore.addView(route)
  }
  return false
}

function moveToCurrentTag() {
  nextTick(() => {
    const index = visitedViews.value.findIndex(isActive)
    const tag = tagRefs.value[index]
    if (!tag) return
    scrollPane.value?.moveToTarget(tag)
    if (visitedViews.value[index].fullPath !== route.fullPath) {
      tagsViewStore.updateVisitedView(route)
    }
  })
}

function refreshSelectedTag(view: TagView) {
  tagsViewStore.delCachedView(view).then(() => {
    const { fullPath, query } = view
    nextTick(() => {
      router.replace({
        path: '/redirect' + fullPath,
        query,
      })
    })
  })
}

function closeSelectedTag(view: TagView) {
  tagsViewStore.delView(view).then(({ visitedViews: views }) => {
    if (isActive(view)) {
      toLastView(views, view)
    }
  })
}

function closeOthersTags() {
  if (!selectedTag.value) return
  router.push(selectedTag.value.fullPath)
  tagsViewStore.delOthersViews(selectedTag.value).then(() => {
    moveToCurrentTag()
  })
}

function closeAllTags(view: TagView) {
  tagsViewStore.delAllViews().then(({ visitedViews: views }) => {
    if (affixTags.value.some((tag) => tag.path === view.path)) {
      return
    }
    toLastView(views, view)
  })
}

function toLastView(views: TagView[], view: TagView) {
  const latestView = views.slice(-1)[0]
  if (latestView) {
    router.push(latestView.fullPath)
  } else {
    // now the default is to redirect to the home page if there is no tags-view,
    // you can adjust it according to your needs.
    if (view.name === 'Dashboard') {
      // to reload home page
      router.replace({ path: '/redirect' + view.fullPath })
    } else {
      router.push('/')
    }
  }
}

function openMenu(tag: TagView, e: MouseEvent) {
  if (!containerRef.value) return
  const menuMinWidth = 105
  const offsetLeft = containerRef.value.getBoundingClientRect().left // container margin left
  const offsetWidth = containerRef.value.offsetWidth // container width
  const maxLeft = offsetWidth - menuMinWidth // left boundary
  const nextLeft = e.clientX - offsetLeft + 15 // 15: margin right
  left.value = nextLeft > maxLeft ? maxLeft : nextLeft
  top.value = e.clientY - 30
  visible.value = true
  selectedTag.value = tag
}

function closeMenu() {
  visible.value = false
}

function handleScroll() {
  closeMenu()
}
</script>

<style lang="scss" scoped>
.tags-view-container {
  height: 31px;
  margin: 0 10px;
  border-radius: 4px;
  background-color: var(--el-bg-color);
  border: 1px solid var(--el-border-color-light);
  .tags-view-wrapper {
    .tags-view-item {
      display: inline-block;
      position: relative;
      cursor: pointer;
      height: 30px;
      line-height: 30px;
      border-right: 1px solid var(--el-border-color-light);
      color: var(--el-text-color-regular);
      padding: 0 12px;
      font-size: 12px;
      .el-icon-close {
        width: 12px;
        height: 12px;
        vertical-align: -1px;
        border-radius: 50%;
        text-align: center;
        transition: all 0.3s cubic-bezier(0.645, 0.045, 0.355, 1);
        transform-origin: 100% 50%;
        &:before {
          transform: scale(0.6);
          display: inline-block;
        }
        &:hover {
          background-color: #b4bccc;
          color: #fff;
        }
      }
      &.is-active {
        background-color: var(--el-color-success);
        color: #fff;
        border-color: var(--el-color-success);
        border-radius: 2px;
        &::before {
          content: '';
          background: #fff;
          display: inline-block;
          width: 8px;
          height: 8px;
          border-radius: 50%;
          position: relative;
          margin-right: 2px;
        }
      }
    }
  }
  .contextmenu {
    margin: 0;
    background: var(--el-bg-color-overlay);
    z-index: 3000;
    position: absolute;
    list-style-type: none;
    padding: 5px 0;
    border-radius: 4px;
    font-size: 12px;
    font-weight: 400;
    color: var(--el-text-color-regular);
    box-shadow: var(--el-box-shadow-light);
    li {
      margin: 0;
      padding: 7px 16px;
      cursor: pointer;
      &:hover {
        background: var(--el-fill-color-light);
      }
    }
  }
}
</style>
