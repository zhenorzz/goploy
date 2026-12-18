import type { RouteRecordRaw } from 'vue-router'

const Layout = () => import('@/layout/index.vue')

/**
 * constantRoutes
 * a base page that does not have permission requirements
 * all roles can be accessed
 */
export default <RouteRecordRaw[]>[
  {
    path: '/login',
    name: 'login',
    component: () => import('@/views/login/index.vue'),
    meta: { hidden: true },
  },
  {
    path: '/redirect',
    name: 'redirect',
    component: Layout,
    meta: { hidden: true },
    children: [
      {
        path: '/redirect/:path(.*)',
        component: () => import('@/views/redirect/index.vue'),
      },
    ],
  },
  {
    path: '/user/profile',
    redirect: '/',
    meta: { hidden: true },
  },
  {
    path: '/404',
    component: Layout,
    meta: { hidden: true },
    children: [
      {
        path: '',
        name: '404',
        component: () => import('@/views/404.vue'),
        meta: { hidden: true },
      },
    ],
  },
]
