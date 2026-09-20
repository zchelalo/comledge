const rawApiBaseUrl = import.meta.env.VITE_API_BASE_URL
const apiBaseUrl = rawApiBaseUrl ? String(rawApiBaseUrl).replace(/\/$/, '') : ''

export const APP_CONFIG = { apiBaseUrl } as const
