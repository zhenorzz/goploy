import { onMounted, type Ref } from 'vue'
import { useAppStore } from '@/store/modules/app'

interface SubMenuInstance {
  handleMouseleave?: (event: MouseEvent) => void
}

export function useFixiOSBug(subMenu: Ref<SubMenuInstance | undefined>) {
  const appStore = useAppStore()
  onMounted(() => {
    // In order to fix the click on menu on the ios device will trigger the mouseleave bug
    // https://github.com/PanJiaChen/vue-element-admin/issues/1135
    const $subMenu = subMenu.value
    if ($subMenu?.handleMouseleave) {
      const handleMouseleave = $subMenu.handleMouseleave
      $subMenu.handleMouseleave = (e) => {
        if (appStore.isMobile) {
          return
        }
        handleMouseleave(e)
      }
    }
  })
}
