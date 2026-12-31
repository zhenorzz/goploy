import { defineStore } from 'pinia'
import type { WebsocketMessage, WebsocketState } from './types'
import { parseTime } from '@/utils'
import { NamespaceKey, getNamespaceId } from '@/utils/namespace'
import i18n from '@/lang'

const baseReconnectDelay = 3000
const maxReconnectDelay = 60000
const maxAutoReconnectAttempts = 5

let reconnectTimer: ReturnType<typeof setTimeout> | null = null
let hasOpenedOnce = false
let hadConnectionFailure = false
let manualClosed = false
let reconnectCancelled = false
let reconnectAttempt = 0
let confirmDialogOpen = false
let lifecycleBound = false

function clearReconnectTimer() {
  if (reconnectTimer !== null) {
    clearTimeout(reconnectTimer)
    reconnectTimer = null
  }
}

export const useWebsocketStore = defineStore('websocket', {
  state: (): WebsocketState => ({
    ws: null,
    message: {},
    reconnectCount: 0,
  }),
  actions: {
    bindLifecycleListeners() {
      if (lifecycleBound || typeof window === 'undefined') return
      lifecycleBound = true
      document.addEventListener('visibilitychange', this.handleWakeup)
      window.addEventListener('online', this.handleWakeup)
    },
    unbindLifecycleListeners() {
      if (!lifecycleBound || typeof window === 'undefined') return
      lifecycleBound = false
      document.removeEventListener('visibilitychange', this.handleWakeup)
      window.removeEventListener('online', this.handleWakeup)
    },
    handleWakeup() {
      if (manualClosed || reconnectCancelled || confirmDialogOpen) return
      if (document.visibilityState !== 'visible') return
      if (typeof navigator !== 'undefined' && navigator.onLine === false) return
      if (
        !this.ws ||
        this.ws.readyState === WebSocket.CLOSED ||
        this.ws.readyState === WebSocket.CLOSING
      ) {
        clearReconnectTimer()
        reconnectAttempt = 0
        void this.init()
      }
    },
    init(): Promise<WebSocket> {
      manualClosed = false
      reconnectCancelled = false
      this.bindLifecycleListeners()
      clearReconnectTimer()
      if (
        this.ws &&
        (this.ws.readyState === WebSocket.OPEN ||
          this.ws.readyState === WebSocket.CONNECTING)
      ) {
        return Promise.resolve(this.ws)
      }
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
          if (hasOpenedOnce || hadConnectionFailure) {
            this.reconnectCount += 1
          }
          hasOpenedOnce = true
          hadConnectionFailure = false
          reconnectAttempt = 0
          reconnectCancelled = false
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
          if (manualClosed) return
          hadConnectionFailure = true
          if (reconnectAttempt < maxAutoReconnectAttempts) {
            const delay = Math.min(
              baseReconnectDelay * 2 ** reconnectAttempt,
              maxReconnectDelay
            )
            reconnectAttempt += 1
            clearReconnectTimer()
            reconnectTimer = setTimeout(() => {
              reconnectTimer = null
              if (!manualClosed && !reconnectCancelled && !this.ws) {
                void this.init()
              }
            }, delay)
          } else if (!confirmDialogOpen) {
            confirmDialogOpen = true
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
                confirmDialogOpen = false
                reconnectCancelled = false
                reconnectAttempt = 0
                if (!manualClosed && !this.ws) void this.init()
              })
              .catch(() => {
                confirmDialogOpen = false
                reconnectCancelled = true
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
      manualClosed = true
      hasOpenedOnce = false
      hadConnectionFailure = false
      reconnectCancelled = false
      reconnectAttempt = 0
      confirmDialogOpen = false
      clearReconnectTimer()
      this.unbindLifecycleListeners()
      this.ws?.close()
      this.$reset()
    },
    setMessage(message: WebsocketMessage) {
      this.message = message
    },
  },
})
