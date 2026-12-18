export type WebsocketMessage =
  | { type?: undefined }
  | {
      type: 1
      message: {
        projectId: number
        message: string
        state: number
        username: string
        ext?: Record<string, unknown>
      }
    }
  | { type: 3; message: { monitorId: number; errorContent: string } }

export interface WebsocketState {
  ws: WebSocket | null
  message: WebsocketMessage
  againConnectTime: number
}
