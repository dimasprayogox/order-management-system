const rawApiBaseUrl = import.meta.env.VITE_API_BASE_URL as string | undefined

export const API_BASE_URL = (rawApiBaseUrl || 'http://localhost:8080/api/v1').replace(/\/+$/, '')

export const LOW_STOCK_THRESHOLD = 5
