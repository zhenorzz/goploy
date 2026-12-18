import { onBeforeMount, onBeforeUnmount, onMounted } from 'vue'
import { useAppStore } from '@/store/modules/app'
const { body } = document
const WIDTH = 992 // refer to Bootstrap's responsive design
export default () => {
  const app = useAppStore()

  onBeforeMount(() => window.addEventListener('resize', $_resizeHandler))
  onMounted(() => {
    const isMobile = $_isMobile()
    if (isMobile) {
      app.toggleDevice('mobile')
      if (import.meta.env.DEV) {
        import('vconsole').then((module) => {
          new module.default()
        })
      }
    }
  })
  onBeforeUnmount(() => window.removeEventListener('resize', $_resizeHandler))

  function $_isMobile() {
    const rect = body.getBoundingClientRect()
    return rect.width - 1 < WIDTH
  }

  function $_resizeHandler() {
    if (!document.hidden) {
      const isMobile = $_isMobile()
      app.toggleDevice(isMobile ? 'mobile' : 'desktop')
    }
  }
}
