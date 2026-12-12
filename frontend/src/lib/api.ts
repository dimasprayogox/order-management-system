import { API_BASE_URL } from '../config/env'
import type {
  ApiErrorResponse,
  ApiMeta,
  CancelOrderResult,
  CreateOrderInput,
  OrderDetail,
  OrderSummary,
  Product,
  ProductInput,
  User,
} from '../types/api'

export class ApiClientError extends Error {
  status: number
  code: string
  details?: Record<string, unknown>

  constructor(
    message: string,
    status: number,
    code = 'REQUEST_ERROR',
    details?: Record<string, unknown>,
  ) {
    super(message)
    this.name = 'ApiClientError'
    this.status = status
    this.code = code
    this.details = details
  }
}

interface SuccessEnvelope<T> {
  data: T
  message?: string
}

interface PaginatedEnvelope<T> {
  data: T[]
  meta: ApiMeta
}

let activeUserId: number | null = null

export function setApiUserId(userId: number | null) {
  activeUserId = userId
}

async function requestJson<T>(path: string, init?: RequestInit): Promise<T> {
  const controller = new AbortController()
  const timeoutId = window.setTimeout(() => controller.abort(), 15000)

  try {
    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
    }
    if (activeUserId !== null) {
      headers['X-User-ID'] = String(activeUserId)
    }

    const response = await fetch(`${API_BASE_URL}${path}`, {
      ...init,
      signal: init?.signal ?? controller.signal,
      headers: {
        ...headers,
        ...(init?.headers ?? {}),
      },
    })

    const text = await response.text()
    let parsed: unknown = null
    if (text) {
      try {
        parsed = JSON.parse(text)
      } catch {
        parsed = null
      }
    }

    if (!response.ok) {
      const errBody = parsed as Partial<ApiErrorResponse> | null
      const code = errBody?.error?.code ?? 'REQUEST_FAILED'
      const message =
        errBody?.error?.message ?? `Request failed with status ${response.status}`
      const details = errBody?.error?.details
      throw new ApiClientError(message, response.status, code, details)
    }

    return parsed as T
  } catch (err) {
    if (err instanceof ApiClientError) {
      throw err
    }
    if (err instanceof DOMException && err.name === 'AbortError') {
      throw new ApiClientError(
        'Request timed out. Please check your connection and try again.',
        408,
        'REQUEST_TIMEOUT',
      )
    }
    throw new ApiClientError(
      'Unable to reach the server. Verify the backend is running and try again.',
      0,
      'NETWORK_ERROR',
    )
  } finally {
    window.clearTimeout(timeoutId)
  }
}

function buildQuery(params: Record<string, string | number | undefined>): string {
  const sp = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== '') {
      sp.set(key, String(value))
    }
  }
  const qs = sp.toString()
  return qs ? `?${qs}` : ''
}

export const api = {
  listUsers: async (): Promise<User[]> => {
    const res = await requestJson<SuccessEnvelope<User[]>>('/users')
    return res.data ?? []
  },

  listProducts: async (params?: {
    page?: number
    limit?: number
    search?: string
  }): Promise<PaginatedEnvelope<Product>> => {
    const qs = buildQuery({
      page: params?.page,
      limit: params?.limit,
      search: params?.search?.trim(),
    })
    const res = await requestJson<PaginatedEnvelope<Product>>(`/products${qs}`)
    return {
      data: res.data ?? [],
      meta: res.meta ?? { page: 1, limit: 10, total: 0, total_pages: 0 },
    }
  },

  getProduct: async (id: number): Promise<Product> => {
    const res = await requestJson<SuccessEnvelope<Product>>(`/products/${id}`)
    return res.data
  },

  createProduct: async (input: ProductInput): Promise<SuccessEnvelope<Product>> => {
    return requestJson<SuccessEnvelope<Product>>('/products', {
      method: 'POST',
      body: JSON.stringify(input),
    })
  },

  updateProduct: async (
    id: number,
    input: ProductInput,
  ): Promise<SuccessEnvelope<Product>> => {
    return requestJson<SuccessEnvelope<Product>>(`/products/${id}`, {
      method: 'PUT',
      body: JSON.stringify(input),
    })
  },

  listOrders: async (params?: {
    page?: number
    limit?: number
    status?: string
    user_id?: number
  }): Promise<PaginatedEnvelope<OrderSummary>> => {
    const qs = buildQuery({
      page: params?.page,
      limit: params?.limit,
      status: params?.status,
      user_id: params?.user_id,
    })
    const res = await requestJson<PaginatedEnvelope<OrderSummary>>(`/orders${qs}`)
    return {
      data: res.data ?? [],
      meta: res.meta ?? { page: 1, limit: 10, total: 0, total_pages: 0 },
    }
  },

  getOrder: async (id: number): Promise<OrderDetail> => {
    const res = await requestJson<SuccessEnvelope<OrderDetail>>(`/orders/${id}`)
    return res.data
  },

  createOrder: async (
    input: CreateOrderInput,
  ): Promise<SuccessEnvelope<OrderDetail>> => {
    return requestJson<SuccessEnvelope<OrderDetail>>('/orders', {
      method: 'POST',
      body: JSON.stringify(input),
    })
  },

  cancelOrder: async (id: number): Promise<SuccessEnvelope<CancelOrderResult>> => {
    return requestJson<SuccessEnvelope<CancelOrderResult>>(`/orders/${id}/cancel`, {
      method: 'POST',
    })
  },
}
