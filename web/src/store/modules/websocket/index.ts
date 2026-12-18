import { defineStore } from 'pinia'
import type { WebsocketMessage, WebsocketState } from './types'
import { parseTime } from '@/utils'
import { NamespaceKey, getNamespaceId } from '@/utils/namespace'
import i18n from '@/lang'

const reconnectDelay = 60000

export const useWebsocketStore = defineStore('websocket', {
  state: (): WebsocketState => ({ ws: null, message: {}, againConnectTime: 0 }),
  actions: {
    init(): Promise<WebSocket> {
      return new Promise((resolve) => {
        const websocket = new WebSocket(
          `${location.protocol.replace('http', 'ws')}//${location.host}${
            import.meta.env.VITE_APP_BASE_API
          }/ws/connect?${NamespaceKey}=${getNamespaceId()}`
        )
        this.ws = websocket
        websocket.onopen = () => {
          if (this.ws !== websocket) return
          console.log('websocket连接成功, 时间：' + parseTime(Date.now()))
          this.setAgainConnectTime(0)
          resolve(websocket)
        }
        websocket.onerror = () => {
          console.log('websocket连接发生错误, 时间：' + parseTime(Date.now()))
        }
        websocket.onmessage = (event) => {
          if (this.ws !== websocket) return
          const data: WebsocketMessage = JSON.parse(event.data)
          if (import.meta.env.DEV) console.log(data)
          this.setMessage(data)
        }
        websocket.onclose = (event) => {
          if (this.ws !== websocket) return
          this.ws = null
          console.log(
            `connection closed (${event.code})${
              event.reason
            }, 时间：${parseTime(Date.now())}`
          )
          if (event.code === 1005) return
          if (this.againConnectTime === 0) {
            this.setAgainConnectTime(Date.now())
            setTimeout(() => {
              if (!this.ws && this.againConnectTime) void this.init()
            }, reconnectDelay)
          } else if (Date.now() - this.againConnectTime >= reconnectDelay) {
            ElMessageBox.confirm(
              i18n.global.t('wsDisconnected'),
              i18n.global.t('tips'),
              {
                confirmButtonText: i18n.global.t('confirm'),
                cancelButtonText: i18n.global.t('cancel'),
                type: 'warning',
              }
            )
              .then(() => {
                if (!this.ws && this.againConnectTime) void this.init()
              })
              .catch(() => {
                ElMessage({
                  type: 'info',
                  message: i18n.global.t('cancelReconnect'),
                })
              })
          }
        }
      })
    },
    close() {
      this.ws?.close()
      this.$reset()
    },
    setAgainConnectTime(times: number) {
      this.againConnectTime = times
    },
    setMessage(message: WebsocketMessage) {
      this.message = message
    },
  },
})
