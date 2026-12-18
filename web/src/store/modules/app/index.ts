import { defineStore } from 'pinia'
import Cookies from 'js-cookie'
import { getLanguage } from '@/lang'
import type { AppState } from './types'

export const useAppStore = defineStore('app', {
  state: (): AppState => ({
    sidebar: {
      opened: Cookies.get('sidebarStatus') === '1',
      withoutAnimation: false,
    },
    device: 'desktop',
    language: getLanguage(),
  }),
  getters: {
    isMobile: (state) => state.device === 'mobile',
  },
  actions: {
    toggleSideBar() {
      this.sidebar.opened = !this.sidebar.opened
      this.sidebar.withoutAnimation = false
      Cookies.set('sidebarStatus', this.sidebar.opened ? '1' : '0')
    },
    closeSideBar({ withoutAnimation }: { withoutAnimation: boolean }) {
      Cookies.set('sidebarStatus', '0')
      this.sidebar.opened = false
      this.sidebar.withoutAnimation = withoutAnimation
    },
    toggleDevice(device: string) {
      this.device = device
    },
    setLanguage(language: string) {
      this.language = language
      Cookies.set('language', language)
    },
  },
})
