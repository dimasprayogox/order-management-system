import { useCallback, useEffect, useState } from 'react'
import { ConfirmDialog } from '../../components/ConfirmDialog'
import { ErrorState, LoadingState, StatusBadge } from '../../components/FeedbackStates'
import { api, ApiClientError } from '../../lib/api'
import { useToast } from '../../providers/toastContext'
import type { OrderDetail } from '../../types/api'
import { formatCurrency, formatDateTime } from '../../utils/format'

interface OrderDetailPageProps {
  orderId: number
  onNavigate: (path: string) => void
}

export function OrderDetailPage({ orderId, onNavigate }: OrderDetailPageProps) {
  const { notify } = useToast()
  const [order, setOrder] = useState<OrderDetail | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [confirmOpen, setConfirmOpen] = useState(false)
  const [cancelling, setCancelling] = useState(false)
  const [reloadKey, setReloadKey] = useState(0)

  const triggerReload = useCallback(() => {
    setLoading(true)
    setError(null)
    setReloadKey((k) => k + 1)
  }, [])

  useEffect(() => {
    let active = true
    api
      .getOrder(orderId)
      .then((data) => {
        if (!active) return
        setOrder(data)
        setError(null)
      })
      .catch((err) => {
        if (!active) return
        const message =
          err instanceof ApiClientError ? err.message : 'Failed to load order details.'
        setError(message)
      })
      .finally(() => {
        if (active) setLoading(false)
      })

    return () => {
      active = false
    }
  }, [orderId, reloadKey])

  const handleCancelOrder = async () => {
    if (!order) return
    setCancelling(true)
    try {
      await api.cancelOrder(order.id)
      notify(`Order ${order.order_number} cancelled and stock restored.`, 'success')
      setConfirmOpen(false)
      triggerReload()
    } catch (err) {
      const message =
        err instanceof ApiClientError ? err.message : 'Failed to cancel order.'
      notify(message, 'error')
    } finally {
      setCancelling(false)
    }
  }

  if (loading) {
    return (
      <div className="card">
        <LoadingState message="Loading order details..." />
      </div>
    )
  }

  if (error || !order) {
    return (
      <div className="page-stack">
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
        <div className="card">
          <ErrorState
            title="Unable to load order"
            message={error ?? 'Order not found.'}
            onRetry={triggerReload}
          />
        </div>
      </div>
    )
  }

  return (
    <div className="page-stack">
      <div className="toolbar">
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

        {order.status === 'COMPLETED' && (
          <button
            type="button"
            className="btn btn-danger"
            onClick={() => setConfirmOpen(true)}
            disabled={cancelling}
          >
            {cancelling ? 'Cancelling...' : 'Cancel Order'}
          </button>
        )}
      </div>

      <section className="card" aria-labelledby="order-meta-heading">
        <div className="card-header">
          <div>
            <h2 id="order-meta-heading" className="card-title">
              {order.order_number}
            </h2>
            <p className="form-helper" style={{ marginTop: '2px' }}>
              Created {formatDateTime(order.created_at)}
            </p>
          </div>
          <StatusBadge tone={order.status === 'COMPLETED' ? 'completed' : 'cancelled'}>
            {order.status}
          </StatusBadge>
        </div>

        <div className="card-body">
          <div className="summary-grid">
            <div>
              <p className="summary-label">Customer</p>
              <p style={{ margin: '4px 0 0', fontWeight: 600 }}>
                {order.user?.name ?? `Customer #${order.user_id}`}
              </p>
            </div>
            <div>
              <p className="summary-label">Total Items</p>
              <p className="tabular-nums" style={{ margin: '4px 0 0', fontWeight: 600 }}>
                {order.total_items} unit{order.total_items === 1 ? '' : 's'}
              </p>
            </div>
            <div>
              <p className="summary-label">Total Amount</p>
              <p className="tabular-nums" style={{ margin: '4px 0 0', fontWeight: 700 }}>
                {formatCurrency(order.total_amount)}
              </p>
            </div>
          </div>

          {order.cancelled_at && (
            <div className="alert-banner alert-info" style={{ marginTop: '16px' }}>
              <span>
                This order was cancelled on {formatDateTime(order.cancelled_at)}. Reserved stock was
                restored.
              </span>
            </div>
          )}
        </div>
      </section>

      <section className="card" aria-labelledby="order-items-table-heading">
        <div className="card-header">
          <h2 id="order-items-table-heading" className="card-title">
            Order Items
          </h2>
        </div>

        <div className="table-wrap">
          <table className="data-table">
            <thead>
              <tr>
                <th scope="col">Product</th>
                <th scope="col" className="is-numeric">
                  Unit Price
                </th>
                <th scope="col" className="is-numeric">
                  Quantity
                </th>
                <th scope="col" className="is-numeric">
                  Subtotal
                </th>
              </tr>
            </thead>
            <tbody>
              {order.items.map((item) => (
                <tr key={item.product_id}>
                  <td style={{ fontWeight: 600 }}>{item.product_name}</td>
                  <td className="is-numeric">{formatCurrency(item.unit_price)}</td>
                  <td className="is-numeric">{item.quantity}</td>
                  <td className="is-numeric" style={{ fontWeight: 600 }}>
                    {formatCurrency(item.subtotal)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        <div className="mobile-list" style={{ padding: '16px' }}>
          {order.items.map((item) => (
            <div key={item.product_id} className="mobile-card">
              <div className="mobile-card-row">
                <span style={{ fontWeight: 700 }}>{item.product_name}</span>
                <span className="tabular-nums" style={{ fontWeight: 700 }}>
                  {formatCurrency(item.subtotal)}
                </span>
              </div>
              <div
                className="mobile-card-row"
                style={{ fontSize: '0.875rem', color: 'var(--color-text-secondary)' }}
              >
                <span className="tabular-nums">Unit: {formatCurrency(item.unit_price)}</span>
                <span className="tabular-nums">Qty: {item.quantity}</span>
              </div>
            </div>
          ))}
        </div>
      </section>

      <ConfirmDialog
        open={confirmOpen}
        title="Cancel Order?"
        description="Are you sure you want to cancel this order? The reserved stock will be restored."
        confirmLabel="Cancel Order"
        cancelLabel="Keep Order"
        isSubmitting={cancelling}
        onConfirm={handleCancelOrder}
        onCancel={() => setConfirmOpen(false)}
      />
    </div>
  )
}
