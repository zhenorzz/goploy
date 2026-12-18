import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import { AttachAddon } from '@xterm/addon-attach'
import { NamespaceKey, getNamespaceId } from '@/utils/namespace'

export type TerminalStatus = 'connecting' | 'connected' | 'disconnected'

export interface XtermOptions {
  onStatusChange?: (status: TerminalStatus) => void
}

export class xterm {
  private serverId: number
  private element: HTMLDivElement
  private onStatusChange?: (status: TerminalStatus) => void
  private websocket: WebSocket | null = null
  private terminal: Terminal | null = null
  private fitAddon: FitAddon | null = null
  private attachAddon: AttachAddon | null = null

  constructor(
    element: HTMLDivElement,
    serverId: number,
    options: XtermOptions = {}
  ) {
    this.element = element
    this.serverId = serverId
    this.onStatusChange = options.onStatusChange
  }

  public connect(): void {
    this.cleanup()
    this.onStatusChange?.('connecting')

    const terminal = new Terminal({
      fontSize: 14,
      fontFamily:
        '"JetBrains Mono", "Cascadia Mono", Consolas, Menlo, Monaco, "Courier New", monospace',
      lineHeight: 1.2,
      cursorBlink: true,
      minimumContrastRatio: 4.5,
      theme: {
        foreground: '#ebeef5',
        background: '#1d2935',
        cursor: '#e6a23c',
        selectionBackground: 'rgba(64, 158, 255, 0.35)',
        black: '#000000',
        brightBlack: '#6b7280',
        red: '#ef4f4f',
        brightRed: '#f87171',
        green: '#67c23a',
        brightGreen: '#85ce61',
        yellow: '#e6a23c',
        brightYellow: '#f0c78a',
        blue: '#53a8ff',
        brightBlue: '#79bbff',
        magenta: '#d977d6',
        brightMagenta: '#e59ce3',
        cyan: '#17c0ae',
        brightCyan: '#4cd4c5',
        white: '#d1d5db',
        brightWhite: '#ffffff',
      },
    })
    const fitAddon = new FitAddon()
    this.terminal = terminal
    this.fitAddon = fitAddon

    terminal.open(this.element)
    terminal.loadAddon(fitAddon)
    fitAddon.fit()

    const ws = new WebSocket(
      `${location.protocol.replace('http', 'ws')}//${
        window.location.host + import.meta.env.VITE_APP_BASE_API
      }/ws/xterm?${NamespaceKey}=${getNamespaceId()}&serverId=${
        this.serverId
      }&rows=${terminal.rows}&cols=${terminal.cols}`
    )
    this.websocket = ws

    ws.onopen = () => {
      if (this.websocket !== ws || !this.terminal) return
      const attachAddon = new AttachAddon(ws)
      this.attachAddon = attachAddon
      this.terminal.loadAddon(attachAddon)
      this.onStatusChange?.('connected')
      this.terminal.focus()
    }

    ws.onclose = (evt) => {
      if (this.websocket !== ws) return
      this.websocket = null
      this.onStatusChange?.('disconnected')
      const reason = evt.reason ? `: ${evt.reason}` : ''
      this.terminal?.write(
        `\r\n\x1b[31m[Connection closed${reason}]\x1b[0m\r\n`
      )
      if (evt.reason !== '') {
        ElMessage.error(evt.reason)
      }
    }
  }

  public reconnect(): void {
    this.connect()
  }

  public focus(): void {
    this.terminal?.focus()
  }

  public clear(): void {
    this.terminal?.clear()
    this.terminal?.focus()
  }

  public close(): void {
    this.cleanup()
  }

  public send(message: string): void {
    if (this.websocket?.readyState === WebSocket.OPEN) {
      this.websocket.send(message)
    }
  }

  private cleanup(): void {
    const ws = this.websocket
    this.websocket = null
    if (
      ws &&
      (ws.readyState === WebSocket.OPEN ||
        ws.readyState === WebSocket.CONNECTING)
    ) {
      ws.close()
    }
    this.attachAddon?.dispose()
    this.attachAddon = null
    this.fitAddon?.dispose()
    this.fitAddon = null
    this.terminal?.dispose()
    this.terminal = null
  }
}
