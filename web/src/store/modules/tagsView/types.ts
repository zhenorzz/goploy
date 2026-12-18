import type { LocationQuery, RouteMeta } from 'vue-router'

export interface TagView {
  path: string
  fullPath: string
  name?: string | symbol | null
  meta: RouteMeta
  query?: LocationQuery
  title?: string
}

export interface TagsViewState {
  visitedViews: TagView[]
  cachedViews: string[]
}
