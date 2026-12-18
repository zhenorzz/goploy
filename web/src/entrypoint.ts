import router from './router'
import pinia from './store'
import { useUserStore } from '@/store/modules/user'
import { usePermissionStore } from '@/store/modules/permission'
import NProgress from 'nprogress'
import 'nprogress/nprogress.css'
import { isLogin, logout } from '@/utils/auth'
import { hasLoginCallbackQuery } from '@/utils/loginCallback'
import i18n from '@/lang'

NProgress.configure({ showSpinner: false })

router.beforeEach(async (to) => {
  NProgress.start()
  if (!isLogin()) {
    if (to.path === '/login') return true
    NProgress.done()
    return `/login?redirect=${to.path}`
  }
  if (to.path === '/login') {
    if (hasLoginCallbackQuery(to.query)) return true
    NProgress.done()
    return '/'
  }

  const user = useUserStore(pinia)
  if (user.id) return true
  try {
    const info = await user.getInfo()
    const routes = await usePermissionStore(pinia).generateRoutes(info)
    routes.forEach((route) => router.addRoute(route))
    // Resolve the initial URL against the newly registered routes.
    return { ...to, replace: true }
  } catch (error) {
    logout()
    if (error instanceof Error) {
      ElMessage.error(error.message)
    } else if (typeof error === 'string') {
      ElMessage.error(error)
    } else if (
      typeof error === 'object' &&
      error !== null &&
      'data' in error &&
      typeof (error as { data?: { message?: unknown } }).data?.message ===
        'string'
    ) {
      // axios response interceptor already displayed res.message
    } else {
      console.error(error)
      ElMessage.error(i18n.global.t('error'))
    }
    NProgress.done()
    return `/login?redirect=${to.path}`
  }
})

router.afterEach(() => {
  NProgress.done()
})
