import 'ace-builds'
import 'ace-builds/src-noconflict/ext-language_tools'
import 'ace-builds/src-noconflict/ext-searchbox'
export { getModeForPath } from 'ace-builds/src-noconflict/ext-modelist'
import 'ace-builds/src-noconflict/theme-github'
import 'ace-builds/src-noconflict/theme-one_dark'
import 'ace-builds/src-noconflict/mode-text'
import 'ace-builds/src-noconflict/mode-sh'
import 'ace-builds/src-noconflict/mode-python'
import 'ace-builds/src-noconflict/mode-php'
import 'ace-builds/src-noconflict/mode-batchfile'
import 'ace-builds/src-noconflict/mode-yaml'
import 'ace-builds/src-noconflict/mode-nginx'

export interface EditorVariable {
  name: string
  value?: string
}

const loadedModes = new Set<string>([
  'text',
  'sh',
  'python',
  'php',
  'batchfile',
  'yaml',
  'nginx',
])

const lazyModeLoaders: Record<string, () => Promise<unknown>> = {
  apache_conf: () => import('ace-builds/src-noconflict/mode-apache_conf'),
  c_cpp: () => import('ace-builds/src-noconflict/mode-c_cpp'),
  csharp: () => import('ace-builds/src-noconflict/mode-csharp'),
  css: () => import('ace-builds/src-noconflict/mode-css'),
  diff: () => import('ace-builds/src-noconflict/mode-diff'),
  dockerfile: () => import('ace-builds/src-noconflict/mode-dockerfile'),
  gitignore: () => import('ace-builds/src-noconflict/mode-gitignore'),
  golang: () => import('ace-builds/src-noconflict/mode-golang'),
  graphqlschema: () => import('ace-builds/src-noconflict/mode-graphqlschema'),
  groovy: () => import('ace-builds/src-noconflict/mode-groovy'),
  html: () => import('ace-builds/src-noconflict/mode-html'),
  ini: () => import('ace-builds/src-noconflict/mode-ini'),
  java: () => import('ace-builds/src-noconflict/mode-java'),
  javascript: () => import('ace-builds/src-noconflict/mode-javascript'),
  json: () => import('ace-builds/src-noconflict/mode-json'),
  json5: () => import('ace-builds/src-noconflict/mode-json5'),
  jsx: () => import('ace-builds/src-noconflict/mode-jsx'),
  kotlin: () => import('ace-builds/src-noconflict/mode-kotlin'),
  less: () => import('ace-builds/src-noconflict/mode-less'),
  lua: () => import('ace-builds/src-noconflict/mode-lua'),
  makefile: () => import('ace-builds/src-noconflict/mode-makefile'),
  markdown: () => import('ace-builds/src-noconflict/mode-markdown'),
  mysql: () => import('ace-builds/src-noconflict/mode-mysql'),
  perl: () => import('ace-builds/src-noconflict/mode-perl'),
  pgsql: () => import('ace-builds/src-noconflict/mode-pgsql'),
  powershell: () => import('ace-builds/src-noconflict/mode-powershell'),
  properties: () => import('ace-builds/src-noconflict/mode-properties'),
  protobuf: () => import('ace-builds/src-noconflict/mode-protobuf'),
  ruby: () => import('ace-builds/src-noconflict/mode-ruby'),
  rust: () => import('ace-builds/src-noconflict/mode-rust'),
  sass: () => import('ace-builds/src-noconflict/mode-sass'),
  scss: () => import('ace-builds/src-noconflict/mode-scss'),
  sql: () => import('ace-builds/src-noconflict/mode-sql'),
  svg: () => import('ace-builds/src-noconflict/mode-svg'),
  swift: () => import('ace-builds/src-noconflict/mode-swift'),
  terraform: () => import('ace-builds/src-noconflict/mode-terraform'),
  toml: () => import('ace-builds/src-noconflict/mode-toml'),
  tsx: () => import('ace-builds/src-noconflict/mode-tsx'),
  typescript: () => import('ace-builds/src-noconflict/mode-typescript'),
  xml: () => import('ace-builds/src-noconflict/mode-xml'),
}

export async function ensureAceMode(lang: string): Promise<string> {
  const normalized = (lang || 'text').toLowerCase()
  if (loadedModes.has(normalized)) {
    return normalized
  }
  const loader = lazyModeLoaders[normalized]
  if (!loader) {
    return 'text'
  }
  try {
    await loader()
    loadedModes.add(normalized)
    return normalized
  } catch {
    return 'text'
  }
}
