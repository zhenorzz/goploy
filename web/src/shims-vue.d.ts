declare module 'path-browserify' {
  import path from 'path'
  export default path
}

declare module 'virtual:svg-icons-register'

declare module 'asciinema-player' {
  export function create(
    source: string,
    container: HTMLElement,
    options?: { fit?: false | 'width' | 'height' | 'both'; fontSize?: string }
  ): { dispose(): void }
}

declare module 'virtual:svg-icons-names' {
  const svgIds: string[]
  export default svgIds
}
