import { defineStore } from 'pinia'
import type { TagView, TagsViewState } from './types'

export const useTagsViewStore = defineStore('tagsView', {
  state: (): TagsViewState => ({ visitedViews: [], cachedViews: [] }),
  actions: {
    addView(view: TagView) {
      if (view.name === 'login' || view.meta?.hidden) return
      this.addVisitedView(view)
      this.addCachedView(view)
    },
    addVisitedView(view: TagView) {
      if (this.visitedViews.some((tag) => tag.path === view.path)) return
      const tag = { ...view, title: view.meta.title || 'no-name', matched: {} }
      this.visitedViews.push(tag)
    },
    addCachedView({ name, meta }: TagView) {
      if (
        typeof name === 'string' &&
        !meta.noCache &&
        !this.cachedViews.includes(name)
      ) {
        this.cachedViews.push(name)
      }
    },
    async delView(view: TagView): Promise<TagsViewState> {
      const [visitedViews, cachedViews] = await Promise.all([
        this.delVisitedView(view),
        this.delCachedView(view),
      ])
      return { visitedViews, cachedViews }
    },
    async delVisitedView(view: TagView) {
      const index = this.visitedViews.findIndex((tag) => tag.path === view.path)
      if (index !== -1) this.visitedViews.splice(index, 1)
      return [...this.visitedViews]
    },
    async delCachedView({ name }: TagView) {
      if (typeof name === 'string') {
        const index = this.cachedViews.indexOf(name)
        if (index !== -1) this.cachedViews.splice(index, 1)
      }
      return [...this.cachedViews]
    },
    async delOthersViews(view: TagView): Promise<TagsViewState> {
      const [visitedViews, cachedViews] = await Promise.all([
        this.delOthersVisitedViews(view),
        this.delOthersCachedViews(view),
      ])
      return { visitedViews, cachedViews }
    },
    async delOthersVisitedViews(view: TagView) {
      this.visitedViews = this.visitedViews.filter(
        (tag) => tag.meta.affix || tag.path === view.path
      )
      return [...this.visitedViews]
    },
    async delOthersCachedViews(view: TagView) {
      this.cachedViews = this.cachedViews.filter((name) => name === view.name)
      return [...this.cachedViews]
    },
    async delAllViews(): Promise<TagsViewState> {
      const [visitedViews, cachedViews] = await Promise.all([
        this.delAllVisitedViews(),
        this.delAllCachedViews(),
      ])
      return { visitedViews, cachedViews }
    },
    async delAllVisitedViews() {
      this.visitedViews = this.visitedViews.filter((tag) => tag.meta.affix)
      return [...this.visitedViews]
    },
    async delAllCachedViews() {
      this.cachedViews = []
      return [...this.cachedViews]
    },
    updateVisitedView(view: TagView) {
      const tag = this.visitedViews.find((tag) => tag.path === view.path)
      if (tag) Object.assign(tag, view)
    },
  },
})
