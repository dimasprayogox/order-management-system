import { LOW_STOCK_THRESHOLD } from '../config/env'

const currencyFormatter = new Intl.NumberFormat('id-ID', {
  style: 'currency',
  currency: 'IDR',
  maximumFractionDigits: 0,
})

const dateTimeFormatter = new Intl.DateTimeFormat('en-GB', {
  dateStyle: 'medium',
  timeStyle: 'short',
})

export function formatCurrency(amount: number): string {
  return currencyFormatter.format(amount)
}

export function formatDateTime(iso: string | null | undefined): string {
  if (!iso) return 'Not available'
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return iso
  return dateTimeFormatter.format(date)
}

export type StockState = 'OUT_OF_STOCK' | 'LOW_STOCK' | 'IN_STOCK'

export function getStockState(stock: number): StockState {
  if (stock <= 0) return 'OUT_OF_STOCK'
  if (stock <= LOW_STOCK_THRESHOLD) return 'LOW_STOCK'
  return 'IN_STOCK'
}

export function getStockLabel(stock: number): string {
  const state = getStockState(stock)
  if (state === 'OUT_OF_STOCK') return 'OUT OF STOCK'
  if (state === 'LOW_STOCK') return 'LOW STOCK'
  return 'IN STOCK'
}
