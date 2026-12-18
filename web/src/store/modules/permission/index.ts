import { defineStore } from 'pinia'
import { asyncRoutes, constantRoutes } from '@/router'
import type { RouteRecordRaw } from 'vue-router'
import type { PermissionState } from './types'
import type { Info } from '@/api/user'

export function filterAsyncRoutes(
  routes: RouteRecordRaw[],
  permissionIds: number[]
): RouteRecordRaw[] {
  const result: RouteRecordRaw[] = []
  for (const route of routes) {
    if (route.children) {
      const children = filterAsyncRoutes(route.children, permissionIds)
      if (children.length) result.push({ ...route, children })
    } else {
      const required = route.meta?.permissions
      if (!required || required.some((id) => permissionIds.includes(id))) {
        result.push({ ...route })
      }
    }
  }
  return result
}

export const usePermissionStore = defineStore('permission', {
  state: (): PermissionState => ({ routes: [], permissionIds: [] }),
  actions: {
    async generateRoutes(
      userInfo: Info['datagram']
    ): Promise<RouteRecordRaw[]> {
      const { permissionIds } = userInfo.namespace
      const routes = filterAsyncRoutes(asyncRoutes, permissionIds)
      const firstChild = routes[0]?.children?.[0]
      const redirect = firstChild
        ? `${routes[0].path}/${firstChild.path}`
        : '/user'
      routes.unshift({ path: '/', name: 'home', redirect })
      this.routes = constantRoutes.concat(routes)
      this.permissionIds = permissionIds
      return routes
    },
  },
})
