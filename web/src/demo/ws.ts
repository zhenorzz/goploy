import { DeployState, PublishTraceType } from '@/api/deploy'
import {
  demoState,
  formatNow,
  listFsDir,
  resolveFsNode,
  type VirtualFsNode,
} from './data'

type WsListener = (event: Event) => void

const connectSockets = new Set<DemoWebSocket>()

export function broadcastDeployEvent(message: Record<string, unknown>): void {
  const payload = JSON.stringify({ type: 1, message })
  for (const ws of connectSockets) {
    if (ws.readyState === DemoWebSocket.OPEN) {
      ws.emitMessage(payload)
    }
  }
}

export function runSimulatedDeploy(
  projectId: number,
  options: { branch?: string; commit?: string; token?: string } = {}
): string {
  const project = demoState.projects.find((p) => p.id === projectId)
  if (!project) return ''

  const token =
    options.token || `demo-${project.id}-${Date.now().toString(36).slice(-6)}`
  const branch = options.branch || project.branch || 'master'
  const commit =
    options.commit ||
    (
      Math.random().toString(16).slice(2) +
      Math.random().toString(16).slice(2) +
      '0000000000000000000000000000000000000000'
    ).slice(0, 40)
  const shortCommit = commit.slice(0, 7)
  const commitMessage = `chore(${project.name}): demo deploy ${shortCommit}`

  project.deployState = DeployState.Deploying
  project.lastPublishToken = token
  project.publisherId = 1
  project.publisherName = 'Admin'
  project.updateTime = formatNow()

  const serverList = demoState.servers.filter((s) =>
    project.serverIds.includes(s.id)
  )
  const firstServer = serverList[0] ?? demoState.servers[0]
  const serverLabel = `${firstServer.name}(${firstServer.ip})`

  const emitStep = (state: DeployState, message: string, ext?: object) => {
    project.deployState = state
    project.updateTime = formatNow()
    if (ext) {
      project.publishExt = JSON.stringify(ext)
    }
    broadcastDeployEvent({
      projectId: project.id,
      projectName: project.name,
      username: 'Admin',
      state,
      message,
      ext: ext
        ? { ...ext, lastPublishToken: token }
        : { lastPublishToken: token },
    })
  }

  emitStep(DeployState.Deploying, `Pulling ${branch}...`)

  window.setTimeout(() => {
    emitStep(DeployState.Deploying, 'Running after-pull build script...')
  }, 700)

  window.setTimeout(() => {
    emitStep(DeployState.Deploying, `Syncing artifacts to ${serverLabel}...`)
  }, 1500)

  window.setTimeout(() => {
    emitStep(DeployState.Deploying, 'Reloading service & health check...')
  }, 2300)

  window.setTimeout(() => {
    const startTs = formatNow(-3)
    const midTs = formatNow(-2)
    const endTs = formatNow()

    const pullId = ++demoState.nextId
    const buildId = ++demoState.nextId
    const deployId = ++demoState.nextId

    demoState.traceDetails[buildId] = [
      `[demo] Building ${project.name} @ ${shortCommit} (${branch})`,
      '[demo] Checking dependencies... ok (0.3s)',
      '[demo] Compiling release artifacts... ok (1.1s)',
      '[demo] Running smoke tests... 12 passed, 0 failed',
      `[demo] Build finished cleanly for token ${token}`,
    ].join('\n')

    demoState.traceDetails[deployId] = [
      'sending incremental file list',
      'release.tar.gz',
      'config/app.yaml',
      `synced -> ${firstServer.owner}@${firstServer.ip}:${project.path}`,
      '[demo] Reloaded service cleanly (HTTP 200 /healthz)',
    ].join('\n')

    demoState.publishTraces.unshift(
      {
        id: pullId,
        token,
        projectId: project.id,
        projectName: project.name,
        detail: '',
        state: 1,
        publisherId: 1,
        publisherName: 'Admin',
        type: PublishTraceType.Pull,
        ext: JSON.stringify({
          branch: `origin/${branch}`,
          commit,
          message: commitMessage,
          author: 'Admin',
          timestamp: Math.floor(Date.now() / 1000),
          diff: [
            `diff --git a/cmd/${project.name}/main.go b/cmd/${project.name}/main.go`,
            '--- a/main.go',
            '+++ b/main.go',
            '@@ -12,4 +12,5 @@ func main() {',
            ' \tlog.Println("starting service")',
            '-\tserver.Start(":8080")',
            '+\tserver.StartWithGracefulShutdown(":8080")',
            ' }',
          ].join('\n'),
        }),
        serverName: '',
        insertTime: startTs,
        updateTime: midTs,
      },
      {
        id: buildId,
        token,
        projectId: project.id,
        projectName: project.name,
        detail: '',
        state: 1,
        publisherId: 1,
        publisherName: 'Admin',
        type: PublishTraceType.AfterPull,
        ext: JSON.stringify({
          script:
            project.script.afterPull.content ||
            `echo "Building ${project.name} (${shortCommit})"`,
        }),
        serverName: '',
        insertTime: midTs,
        updateTime: endTs,
      },
      {
        id: deployId,
        token,
        projectId: project.id,
        projectName: project.name,
        detail: '',
        state: 1,
        publisherId: 1,
        publisherName: 'Admin',
        type: PublishTraceType.Deploy,
        ext: JSON.stringify({
          command: `${project.transferType || 'rsync'} ${
            project.transferOption || '-rtv'
          } ./ ${firstServer.owner}@${firstServer.ip}:${project.path}`,
        }),
        serverName: serverLabel,
        insertTime: midTs,
        updateTime: endTs,
      }
    )

    emitStep(DeployState.Success, 'Deploy finished', {
      branch,
      commit,
      message: commitMessage,
    })
  }, 3100)

  return token
}

function normalizePosix(base: string, target: string): string {
  const combined = target.startsWith('/') ? target : `${base}/${target}`
  const stack: string[] = []
  for (const segment of combined.split('/')) {
    if (!segment || segment === '.') continue
    if (segment === '..') {
      stack.pop()
    } else {
      stack.push(segment)
    }
  }
  return '/' + stack.join('/')
}

class DemoXtermSession {
  private cwd = '/data/www/goploy'
  private lineBuffer = ''
  private host: string
  private user: string
  private write: (text: string) => void
  private onExit: () => void

  constructor(
    serverId: number,
    write: (text: string) => void,
    onExit: () => void
  ) {
    const server =
      demoState.servers.find((s) => s.id === serverId) ?? demoState.servers[0]
    this.host = server?.name || 'prod-gateway-01'
    this.user = server?.owner || 'root'
    this.write = write
    this.onExit = onExit
  }

  public start(): void {
    this.write(
      `\x1b[36mWelcome to Goploy Live Demo Terminal (${this.host})\x1b[0m\r\n` +
        `Interactive sandbox shell — type \x1b[33mhelp\x1b[0m to see available commands.\r\n\r\n`
    )
    this.prompt()
  }

  private prompt(): void {
    this.write(
      `\x1b[32m${this.user}@${this.host}\x1b[0m:\x1b[34m${this.cwd}\x1b[0m# `
    )
  }

  public handleInput(data: string): void {
    for (let i = 0; i < data.length; i++) {
      const ch = data[i]
      if (ch === '\r' || ch === '\n') {
        this.write('\r\n')
        const cmd = this.lineBuffer.trim()
        this.lineBuffer = ''
        if (cmd) {
          this.exec(cmd)
        }
        if (cmd !== 'exit') {
          this.prompt()
        }
      } else if (ch === '\x7f' || ch === '\b') {
        if (this.lineBuffer.length > 0) {
          this.lineBuffer = this.lineBuffer.slice(0, -1)
          this.write('\b \b')
        }
      } else if (ch === '\x03') {
        this.lineBuffer = ''
        this.write('^C\r\n')
        this.prompt()
      } else if (ch >= ' ' && ch !== '\x7f') {
        this.lineBuffer += ch
        this.write(ch)
      }
    }
  }

  private exec(raw: string): void {
    const parts = raw.split(/\s+/)
    const cmd = parts[0]
    const arg = parts[1] || ''

    switch (cmd) {
      case 'help':
        this.write(
          [
            'Available demo commands:',
            '  ls [dir]      List directory contents',
            '  ll [dir]      Detailed directory listing',
            '  cd <dir>      Change working directory',
            '  pwd           Print current directory',
            '  cat <file>    Display file contents',
            '  whoami        Current user',
            '  hostname      Server hostname',
            '  uname         Kernel info',
            '  uptime        System uptime & load',
            '  df            Disk usage',
            '  free          Memory usage',
            '  ps            Running services',
            '  date          Current date/time',
            '  clear         Clear screen',
            '  exit          Close session',
          ].join('\r\n') + '\r\n'
        )
        break
      case 'pwd':
        this.write(`${this.cwd}\r\n`)
        break
      case 'whoami':
        this.write(`${this.user}\r\n`)
        break
      case 'hostname':
        this.write(`${this.host}\r\n`)
        break
      case 'uname':
        this.write(
          `Linux ${this.host} 6.6.32-linuxkit #1 SMP PREEMPT_DYNAMIC x86_64 GNU/Linux\r\n`
        )
        break
      case 'uptime':
        this.write(
          ` ${formatNow().slice(
            11
          )} up 48 days, 11:24,  1 user,  load average: 0.24, 0.31, 0.29\r\n`
        )
        break
      case 'date':
        this.write(`${new Date().toString()}\r\n`)
        break
      case 'df':
        this.write(
          [
            'Filesystem      Size  Used Avail Use% Mounted on',
            '/dev/vda1       100G   34G   66G  34% /',
            '/dev/vdb1       500G  142G  358G  29% /data',
          ].join('\r\n') + '\r\n'
        )
        break
      case 'free':
        this.write(
          [
            '               total        used        free      shared  buff/cache   available',
            'Mem:            15Gi       5.2Gi       4.8Gi       128Mi       5.6Gi       9.9Gi',
            'Swap:          2.0Gi          0B       2.0Gi',
          ].join('\r\n') + '\r\n'
        )
        break
      case 'ps':
        this.write(
          [
            '  PID USER       %CPU %MEM COMMAND',
            '  812 root        0.8  1.4 /usr/local/bin/goploy-gateway --config /data/www/goploy/goploy.toml',
            '  945 www-data    0.3  0.6 nginx: worker process',
            ' 1204 mysql       1.9  8.2 /usr/sbin/mysqld',
          ].join('\r\n') + '\r\n'
        )
        break
      case 'echo':
        this.write(`${parts.slice(1).join(' ')}\r\n`)
        break
      case 'clear':
        this.write('\x1b[2J\x1b[H')
        break
      case 'cd': {
        const target = arg ? normalizePosix(this.cwd, arg) : '/data/www/goploy'
        const node = resolveFsNode(target)
        if (!node || !node.isDir) {
          this.write(`bash: cd: ${arg}: No such directory\r\n`)
        } else {
          this.cwd = target
        }
        break
      }
      case 'ls':
      case 'll': {
        const target = arg ? normalizePosix(this.cwd, arg) : this.cwd
        const node = resolveFsNode(target)
        if (!node || !node.isDir || !node.children) {
          this.write(
            `ls: cannot access '${arg || target}': No such directory\r\n`
          )
          break
        }
        const entries = Object.entries(node.children)
        if (cmd === 'll') {
          for (const [name, child] of entries) {
            const size = child.isDir ? 4096 : child.content?.length ?? 0
            const colored = child.isDir ? `\x1b[34m${name}/\x1b[0m` : name
            this.write(
              `${child.mode} 1 ${this.user} ${this.user} ${String(
                size
              ).padStart(6)} ${child.modTime} ${colored}\r\n`
            )
          }
        } else {
          const line = entries
            .map(([name, child]: [string, VirtualFsNode]) =>
              child.isDir ? `\x1b[34m${name}/\x1b[0m` : name
            )
            .join('  ')
          this.write(`${line}\r\n`)
        }
        break
      }
      case 'cat': {
        if (!arg) {
          this.write('usage: cat <file>\r\n')
          break
        }
        const target = normalizePosix(this.cwd, arg)
        const node = resolveFsNode(target)
        if (!node) {
          this.write(`cat: ${arg}: No such file\r\n`)
        } else if (node.isDir) {
          this.write(`cat: ${arg}: Is a directory\r\n`)
        } else {
          this.write((node.content || '').replace(/\n/g, '\r\n') + '\r\n')
        }
        break
      }
      case 'exit':
        this.write('logout\r\n')
        this.onExit()
        break
      default:
        this.write(
          `bash: ${cmd}: command not simulated in demo (type 'help')\r\n`
        )
    }
  }
}

export class DemoWebSocket {
  static readonly CONNECTING = 0
  static readonly OPEN = 1
  static readonly CLOSING = 2
  static readonly CLOSED = 3

  readonly CONNECTING = 0
  readonly OPEN = 1
  readonly CLOSING = 2
  readonly CLOSED = 3

  get [Symbol.toStringTag](): string {
    return 'WebSocket'
  }

  public url: string
  public readyState = DemoWebSocket.CONNECTING
  public binaryType: BinaryType = 'blob'
  public bufferedAmount = 0
  public extensions = ''
  public protocol = ''

  public onopen: ((ev: Event) => void) | null = null
  public onmessage: ((ev: MessageEvent) => void) | null = null
  public onerror: ((ev: Event) => void) | null = null
  public onclose: ((ev: CloseEvent) => void) | null = null

  private listeners = new Map<string, Set<WsListener>>()
  private kind: 'connect' | 'xterm' | 'sftp' | 'unknown'
  private xtermSession: DemoXtermSession | null = null

  constructor(url: string | URL) {
    this.url = String(url)
    const parsed = new URL(this.url, window.location.href)
    if (parsed.pathname.includes('/ws/xterm')) {
      this.kind = 'xterm'
      const serverId = Number(parsed.searchParams.get('serverId') || 1)
      this.xtermSession = new DemoXtermSession(
        serverId,
        (text) => this.emitMessage(text),
        () => this.close(1000, '')
      )
    } else if (parsed.pathname.includes('/ws/sftp')) {
      this.kind = 'sftp'
    } else if (parsed.pathname.includes('/ws/connect')) {
      this.kind = 'connect'
      connectSockets.add(this)
    } else {
      this.kind = 'unknown'
    }

    window.setTimeout(() => {
      if (this.readyState !== DemoWebSocket.CONNECTING) return
      this.readyState = DemoWebSocket.OPEN
      const ev = new Event('open')
      this.onopen?.(ev)
      this.dispatch('open', ev)
      if (this.kind === 'xterm') {
        this.xtermSession?.start()
      }
    }, 60)
  }

  public addEventListener(type: string, listener: WsListener): void {
    let set = this.listeners.get(type)
    if (!set) {
      set = new Set()
      this.listeners.set(type, set)
    }
    set.add(listener)
  }

  public removeEventListener(type: string, listener: WsListener): void {
    this.listeners.get(type)?.delete(listener)
  }

  public dispatchEvent(event: Event): boolean {
    this.dispatch(event.type, event)
    return true
  }

  private dispatch(type: string, event: Event): void {
    const set = this.listeners.get(type)
    if (!set) return
    for (const fn of set) {
      fn(event)
    }
  }

  public emitMessage(data: string): void {
    if (this.readyState !== DemoWebSocket.OPEN) return
    const ev = new MessageEvent('message', { data })
    this.onmessage?.(ev)
    this.dispatch('message', ev)
  }

  public send(data: string | ArrayBufferLike | Blob | ArrayBufferView): void {
    if (this.readyState !== DemoWebSocket.OPEN) return
    const text = typeof data === 'string' ? data : ''
    if (this.kind === 'xterm') {
      this.xtermSession?.handleInput(text)
    } else if (this.kind === 'sftp') {
      const targetDir = text.trim() || '/'
      window.setTimeout(() => {
        const list = listFsDir(targetDir)
        if (!list) {
          this.emitMessage(
            JSON.stringify({
              code: 1,
              message: `Directory not found: ${targetDir}`,
              data: [],
            })
          )
        } else {
          this.emitMessage(
            JSON.stringify({
              code: 0,
              message: '',
              data: list,
            })
          )
        }
      }, 80)
    }
  }

  public close(code = 1005, reason = ''): void {
    if (this.readyState === DemoWebSocket.CLOSED) return
    this.readyState = DemoWebSocket.CLOSED
    connectSockets.delete(this)
    const ev = new CloseEvent('close', { code, reason, wasClean: true })
    this.onclose?.(ev)
    this.dispatch('close', ev)
  }
}

export function installDemoWebSocket(): void {
  ;(window as unknown as { WebSocket: typeof WebSocket }).WebSocket =
    DemoWebSocket as unknown as typeof WebSocket
}
