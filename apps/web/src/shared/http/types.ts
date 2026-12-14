export type ApiEnvelope<TData, TMeta = undefined> = {
  data?: TData
  meta?: TMeta
  error?: { code: string; message: string; details?: unknown }
  request_id?: string
}

// A cursor page keeps the API property names until the adapter maps it.
export type CursorMetaWire = {
  next_cursor?: string
  page_size?: number
  prev_cursor?: string
}

export type CursorMeta = {
  nextCursor?: string
  pageSize?: number
  prevCursor?: string
}

export function toCursorMeta(wire?: CursorMetaWire): CursorMeta {
  if (!wire) return {}
  return {
    nextCursor: wire.next_cursor,
    pageSize: wire.page_size,
    prevCursor: wire.prev_cursor,
  }
}
