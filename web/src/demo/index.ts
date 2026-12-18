import service from '@/api/axios'
import { isLogin, setLogin } from '@/utils/auth'
import { getNamespaceId, setNamespace } from '@/utils/namespace'
import { demoAdapter, installDemoFetch } from './api'
import { mountDemoBadge } from './banner'
import { installDemoWebSocket } from './ws'

export function setupDemo(): void {
  service.defaults.adapter = demoAdapter
  installDemoWebSocket()
  installDemoFetch()

  if (!isLogin()) {
    setLogin('ok')
  }
  if (!getNamespaceId()) {
    setNamespace({ id: 1, name: 'goploy-demo', roleId: 0 })
  }

  mountDemoBadge()
}
