import { useCallback, useEffect, useMemo, useState, type FormEvent } from 'react'
import { EmptyState, ErrorState, LoadingState } from '../../components/FeedbackStates'
import { api, ApiClientError } from '../../lib/api'
import { useToast } from '../../providers/toastContext'
import type { Product, User } from '../../types/api'
import { formatCurrency } from '../../utils/format'

interface CreateOrderPageProps {
  activeUser: User
  onNavigate: (path: string) => void
}

interface DraftLine {
  key: number
  productId: string
  quantity: string
}

let nextLineKey = 1

export function CreateOrderPage({ activeUser, onNavigate }: CreateOrderPageProps) {
  const { notify } = useToast()
  const [products, setProducts] = useState<Product[]>([])
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState<string | null>(null)

  const [lines, setLines] = useState<DraftLine[]>([{ key: nextLineKey++, productId: '', quantity: '1' }])
  const [submitError, setSubmitError] = useState<string | null>(null)
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({})
  const [submitting, setSubmitting] = useState(false)
  const [reloadKey, setReloadKey] = useState(0)

  const retryLoad = useCallback(() => {
    setLoading(true)
    setLoadError(null)
    setReloadKey((k) => k + 1)
  }, [])

  useEffect(() => {
    let active = true
    api
      .listProducts({ page: 1, limit: 100 })
      .then((productsRes) => {
        if (!active) return
        setProducts(productsRes.data)
        setLoadError(null)
      })
      .catch((err) => {
        if (!active) return
        const message =
          err instanceof ApiClientError ? err.message : 'Failed to load available products.'
        setLoadError(message)
      })
      .finally(() => {
        if (active) setLoading(false)
      })

    return () => {
      active = false
    }
  }, [reloadKey])

  const productMap = useMemo(() => {
    const map = new Map<number, Product>()
    for (const p of products) {
      map.set(p.id, p)
    }
    return map
  }, [products])

  const selectedProductIds = useMemo(() => {
    return new Set(
      lines.map((line) => Number(line.productId)).filter((id) => Number.isInteger(id) && id > 0),
    )
  }, [lines])

  const addLine = () => {
    setLines((prev) => [...prev, { key: nextLineKey++, productId: '', quantity: '1' }])
  }

  const removeLine = (key: number) => {
    setLines((prev) => prev.filter((line) => line.key !== key))
  }

  const updateLine = (key: number, patch: Partial<Pick<DraftLine, 'productId' | 'quantity'>>) => {
    setLines((prev) => prev.map((line) => (line.key === key ? { ...line, ...patch } : line)))
  }

  const summary = useMemo(() => {
    let totalItems = 0
    let totalAmount = 0
    for (const line of lines) {
      const product = productMap.get(Number(line.productId))
      const qty = Number(line.quantity)
      if (product && Number.isInteger(qty) && qty > 0) {
        totalItems += qty
        totalAmount += product.price * qty
      }
    }
    return { totalItems, totalAmount }
  }, [lines, productMap])

  const validate = (): boolean => {
    const errors: Record<string, string> = {}

    if (lines.length === 0) {
      errors.items = 'Add at least one product to create an order.'
    }

    const seenProducts = new Set<number>()
    for (const line of lines) {
      const productId = Number(line.productId)
      if (!line.productId || !Number.isInteger(productId) || productId <= 0) {
        errors[`product-${line.key}`] = 'Select a product.'
        continue
      }
      if (seenProducts.has(productId)) {
        errors[`product-${line.key}`] = 'This product is already added in another row.'
      }
      seenProducts.add(productId)

      const qty = Number(line.quantity)
      if (!line.quantity.trim() || !Number.isInteger(qty) || qty <= 0) {
        errors[`qty-${line.key}`] = 'Quantity must be a whole number greater than 0.'
        continue
      }

      const product = productMap.get(productId)
      if (product && qty > product.stock) {
        errors[`qty-${line.key}`] = `Insufficient stock (available: ${product.stock}).`
      }
    }

    setFieldErrors(errors)
    return Object.keys(errors).length === 0
  }

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault()
    setSubmitError(null)
    if (!validate()) return

    setSubmitting(true)
    try {
      const res = await api.createOrder({
        user_id: activeUser.id,
        items: lines.map((line) => ({
          product_id: Number(line.productId),
          quantity: Number(line.quantity),
        })),
      })
      notify(`Order ${res.data.order_number} created successfully.`, 'success')
      onNavigate(`/orders/${res.data.id}`)
    } catch (err) {
      const message =
        err instanceof ApiClientError
          ? err.message
          : 'Failed to create order. Please try again.'
      setSubmitError(message)

      // Refresh product stock so the user sees updated quantities after a stock conflict.
      try {
        const refreshed = await api.listProducts({ page: 1, limit: 100 })
        setProducts(refreshed.data)
      } catch {
        // Keep the primary error visible if background refresh fails.
      }
    } finally {
      setSubmitting(false)
    }
  }

  if (loading) {
    return (
      <div className="card">
        <LoadingState message="Loading customers and available products..." />
      </div>
    )
  }

  if (loadError) {
    return (
      <div className="card">
        <ErrorState title="Failed to load order form" message={loadError} onRetry={retryLoad} />
      </div>
    )
  }

  if (products.length === 0) {
    return (
      <div className="card">
        <EmptyState
          title="No products available"
          description="Add at least one product with stock before creating an order."
          action={
            <button
              type="button"
              className="btn btn-primary btn-sm"
              onClick={() => onNavigate('/products')}
            >
              Go to Products
            </button>
          }
        />
      </div>
    )
  }

  return (
    <form onSubmit={handleSubmit} noValidate className="page-stack">
      <div>
        <a
          href="/orders"
          className="btn btn-secondary btn-sm"
          onClick={(e) => {
            e.preventDefault()
            onNavigate('/orders')
          }}
        >
          Back to Orders
        </a>
      </div>

      {submitError && (
        <div className="alert-banner alert-danger" role="alert">
          <div>
            <strong>Order could not be created:</strong> {submitError}
          </div>
        </div>
      )}

      <div className="order-builder-grid">
        <div className="page-stack">

          <section className="card" aria-labelledby="order-items-heading">
            <div className="card-header">
              <h2 id="order-items-heading" className="card-title">
                Order Items
              </h2>
              <button
                type="button"
                className="btn btn-secondary btn-sm"
                onClick={addLine}
                disabled={submitting || lines.length >= products.length}
              >
                Add Item
              </button>
            </div>
            <div className="card-body">
              {fieldErrors.items && (
                <p className="form-error" style={{ marginBottom: '12px' }}>
                  {fieldErrors.items}
                </p>
              )}

              {lines.length === 0 ? (
                <EmptyState
                  title="No order items added yet."
                  description="Add at least one product to build this order."
                  action={
                    <button
                      type="button"
                      className="btn btn-primary btn-sm"
                      onClick={addLine}
                      disabled={submitting}
                    >
                      Add Item
                    </button>
                  }
                />
              ) : (
                lines.map((line, index) => {
                  const selectedProduct = productMap.get(Number(line.productId))
                  const qty = Number(line.quantity)
                  const lineSubtotal =
                    selectedProduct && Number.isInteger(qty) && qty > 0
                      ? selectedProduct.price * qty
                      : 0

                  return (
                    <div key={line.key} className="order-line-row">
                      <div className="form-field">
                        <label htmlFor={`line-product-${line.key}`} className="form-label">
                          Product {index + 1}
                        </label>
                        <select
                          id={`line-product-${line.key}`}
                          className={`form-select${fieldErrors[`product-${line.key}`] ? ' is-invalid' : ''}`}
                          value={line.productId}
                          onChange={(e) => updateLine(line.key, { productId: e.target.value })}
                          disabled={submitting}
                        >
                          <option value="">Choose a product...</option>
                          {products.map((product) => {
                            const usedElsewhere =
                              selectedProductIds.has(product.id) &&
                              Number(line.productId) !== product.id
                            return (
                              <option
                                key={product.id}
                                value={product.id}
                                disabled={usedElsewhere || product.stock <= 0}
                              >
                                {product.name} - {formatCurrency(product.price)} (Stock: {product.stock})
                              </option>
                            )
                          })}
                        </select>
                        {fieldErrors[`product-${line.key}`] && (
                          <p className="form-error">{fieldErrors[`product-${line.key}`]}</p>
                        )}
                      </div>

                      <div className="form-field">
                        <label htmlFor={`line-qty-${line.key}`} className="form-label">
                          Quantity
                        </label>
                        <input
                          id={`line-qty-${line.key}`}
                          type="number"
                          min={1}
                          step={1}
                          className={`form-input tabular-nums${fieldErrors[`qty-${line.key}`] ? ' is-invalid' : ''}`}
                          value={line.quantity}
                          onChange={(e) => updateLine(line.key, { quantity: e.target.value })}
                          disabled={submitting}
                        />
                        {fieldErrors[`qty-${line.key}`] && (
                          <p className="form-error">{fieldErrors[`qty-${line.key}`]}</p>
                        )}
                      </div>

                      <div className="form-field">
                        <span className="form-label">Subtotal</span>
                        <span
                          className="tabular-nums"
                          style={{
                            minHeight: '44px',
                            display: 'inline-flex',
                            alignItems: 'center',
                            fontWeight: 600,
                          }}
                        >
                          {formatCurrency(lineSubtotal)}
                        </span>
                      </div>

                      <button
                        type="button"
                        className="btn btn-secondary btn-sm"
                        onClick={() => removeLine(line.key)}
                        disabled={submitting || lines.length === 1}
                        aria-label={`Remove item ${index + 1}`}
                      >
                        Remove
                      </button>
                    </div>
                  )
                })
              )}
            </div>
          </section>
        </div>

        <aside className="card" aria-labelledby="order-summary-heading">
          <div className="card-header">
            <h2 id="order-summary-heading" className="card-title">
              Order Summary
            </h2>
          </div>
          <div className="card-body">
            <div className="summary-row">
              <span>Line items</span>
              <span className="tabular-nums">{lines.filter((l) => l.productId).length}</span>
            </div>
            <div className="summary-row">
              <span>Total units</span>
              <span className="tabular-nums">{summary.totalItems}</span>
            </div>
            <div className="summary-row is-total">
              <span>Total Amount</span>
              <span className="tabular-nums">{formatCurrency(summary.totalAmount)}</span>
            </div>

            <p className="form-helper" style={{ marginTop: '12px' }}>
              Stock is verified and deducted atomically by the server when you submit.
            </p>

            <button
              type="submit"
              className="btn btn-primary"
              style={{ width: '100%', marginTop: '16px' }}
              disabled={submitting}
            >
              {submitting ? 'Creating Order...' : 'Create Order'}
            </button>
          </div>
        </aside>
      </div>
    </form>
  )
}
