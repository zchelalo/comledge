export type ApiEnvelope<TData, TMeta = undefined> = {
  data?: TData
  meta?: TMeta
  error?: { code: string; message: string; details?: unknown }
  request_id?: string
}

export type CursorMeta = {
  next_cursor?: string
  page_size?: number
  prev_cursor?: string
}
