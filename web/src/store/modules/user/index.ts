import { defineStore } from 'pinia'
import type { UserState } from './types'
import { Login, extLogin, Info, MediaLogin } from '@/api/user'
import { setLogin, logout } from '@/utils/auth'
import { getNamespaceId, setNamespace } from '@/utils/namespace'
import { resetRouter } from '@/router'
import { usePermissionStore } from '../permission'

async function signIn(request: Login | extLogin | MediaLogin) {
  const response = await request.request()
  const { namespaceList } = response.data
  if (!getNamespaceId() && namespaceList.length) {
    setNamespace(namespaceList[namespaceList.length - 1])
  }
  setLogin('ok')
  return response
}

export const useUserStore = defineStore('user', {
  state: (): UserState => ({ id: 0, account: '', name: '', superManager: 0 }),
  actions: {
    login({ account, password, newPassword, captchaKey }: Login['param']) {
      return signIn(
        new Login({
          account: account.trim(),
          password,
          newPassword,
          captchaKey,
        })
      )
    },
    extLogin(userInfo: extLogin['param']) {
      return signIn(new extLogin(userInfo))
    },
    mediaLogin({ authCode, state, redirectUri }: MediaLogin['param']) {
      return signIn(new MediaLogin({ authCode, state, redirectUri }))
    },
    async getInfo() {
      const { data } = await new Info().request()
      if (!data) throw new Error('Verification failed, please Login again.')
      this.$patch(data.userInfo)
      return data
    },
    async logout() {
      this.$reset()
      usePermissionStore().$reset()
      logout()
      resetRouter()
      return null
    },
  },
})
