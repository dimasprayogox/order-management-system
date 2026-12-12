import { useCallback, useEffect, useState } from 'react'
import { ConfirmDialog } from '../../components/ConfirmDialog'
import { EmptyState, ErrorState, LoadingState, StatusBadge } from '../../components/FeedbackStates'
import { api, ApiClientError } from '../../lib/api'
import { useToast } from '../../providers/toastContext'
import type { ApiMeta, OrderSummary, User } from '../../types/api'
import { formatCurrency, formatDateTime } from '../../utils/format'

interface OrdersPageProps {
  activeUser: User
  onNavigate: (path: string) => void
}

export function OrdersPage({ activeUser, onNavigate }: OrdersPageProps) {
  const isAdmin = activeUser.role === 'ADMIN'
  const { notify } = useToast()
  const [orders, setOrders] = useState<OrderSummary[]>([])
  const [users, setUsers] = useState<User[]>([])
  const [meta, setMeta] = useState<ApiMeta>({ page: 1, limit: 10, total: 0, total_pages: 0 })
  const [page, setPage] = useState(1)
  const [statusFilter, setStatusFilter] = useState('')
  const [userFilter, setUserFilter] = useState('')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const [orderToCancel, setOrderToCancel] = useState<OrderSummary | null>(null)
  const [cancelling, setCancelling] = useState(false)
  const [reloadKey, setReloadKey] = useState(0)

  const triggerReload = useCallback(() => {
    setLoading(true)
    setError(null)
    setReloadKey((k) => k + 1)
  }, [])

  useEffect(() => {
    if (!isAdmin) return
    void api
      .listUsers()
      .then(setUsers)
      .catch(() => {
        // Customer filter options are supplementary; order list remains usable.
      })
  }, [isAdmin])

  useEffect(() => {
    let active = true
    api
      .listOrders({
        page,
        limit: 10,
        status: statusFilter || undefined,
        user_id: userFilter ? Number(userFilter) : undefined,
      })
      .then((res) => {
        if (!active) return
        setOrders(res.data)
        setMeta(res.meta)
        setError(null)
      })
      .catch((err) => {
        if (!active) return
        const message =
          err instanceof ApiClientError ? err.message : 'Failed to load orders.'
        setError(message)
      })
      .finally(() => {
        if (active) setLoading(false)
      })

    return () => {
      active = false
    }
  }, [page, statusFilter, userFilter, reloadKey])

  const handleConfirmCancel = async () => {
    if (!orderToCancel) return
    setCancelling(true)
    try {
      await api.cancelOrder(orderToCancel.id)
      notify(`Order ${orderToCancel.order_number} cancelled and stock restored.`, 'success')
      setOrderToCancel(null)
      triggerReload()
    } catch (err) {
      const message =
        err instanceof ApiClientError ? err.message : 'Failed to cancel order.'
      notify(message, 'error')
    } finally {
      setCancelling(false)
    }
  }

  return (
    <div className="page-stack">
      <div className="toolbar">
        <div className="toolbar-filters">
          <div className="form-field" style={{ minWidth: '170px' }}>
            <label htmlFor="order-status-filter" className="form-label">
              Status
            </label>
            <select
              id="order-status-filter"
              className="form-select"
              value={statusFilter}
              onChange={(e) => {
                setPage(1)
                setStatusFilter(e.target.value)
              }}
            >
              <option value="">All statuses</option>
              <option value="COMPLETED">COMPLETED</option>
              <option value="CANCELLED">CANCELLED</option>
            </select>
          </div>

          {isAdmin && (
            <div className="form-field" style={{ minWidth: '200px' }}>
              <label htmlFor="order-customer-filter" className="form-label">
                Customer
              </label>
              <select
                id="order-customer-filter"
                className="form-select"
                value={userFilter}
                onChange={(e) => {
                  setPage(1)
                  setUserFilter(e.target.value)
                }}
              >
                <option value="">All customers</option>
                {users.map((user) => (
                  <option key={user.id} value={user.id}>
                    {user.name}
                  </option>
                ))}
              </select>
            </div>
          )}
        </div>

        {!isAdmin && (
          <button
            type="button"
            className="btn btn-primary"
            onClick={() => onNavigate('/orders/new')}
          >
            Create Order
          </button>
        )}
      </div>

      <section className="card" aria-label="Order history">
        {loading ? (
          <LoadingState message="Loading orders..." />
        ) : error ? (
          <ErrorState title="Failed to load orders." message={error} onRetry={triggerReload} />
        ) : orders.length === 0 ? (
          <EmptyState
            title="No orders available."
            description={
              statusFilter || userFilter
                ? 'No orders match the selected filters.'
                : 'Create your first order to see order history here.'
            }
            action={
              statusFilter || userFilter ? (
                <button
                  type="button"
                  className="btn btn-secondary btn-sm"
                  onClick={() => {
                    setStatusFilter('')
                    setUserFilter('')
                    setPage(1)
                  }}
                >
                  Reset Filters
                </button>
              ) : (
                <button
                  type="button"
                  className="btn btn-primary btn-sm"
                  onClick={() => onNavigate('/orders/new')}
                >
                  Create Order
                </button>
              )
            }
          />
        ) : (
          <>
            <div className="table-wrap">
              <table className="data-table">
                <thead>
                  <tr>
                    <th scope="col">Order ID</th>
                    <th scope="col">Customer Name</th>
                    <th scope="col" className="is-numeric">
                      Total Items
                    </th>
                    <th scope="col" className="is-numeric">
                      Total Amount
                    </th>
                    <th scope="col">Status</th>
                    <th scope="col">Created At</th>
                    <th scope="col" className="is-numeric">
                      Actions
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {orders.map((order) => (
                    <tr key={order.id}>
                      <td style={{ fontWeight: 600 }}>
                        <a
                          href={`/orders/${order.id}`}
                          style={{ color: 'var(--color-primary-hover)', textDecoration: 'none' }}
                          onClick={(e) => {
                            e.preventDefault()
                            onNavigate(`/orders/${order.id}`)
                          }}
                        >
                          {order.order_number}
                        </a>
                      </td>
                      <td>{order.user.name}</td>
                      <td className="is-numeric">{order.total_items}</td>
                      <td className="is-numeric">{formatCurrency(order.total_amount)}</td>
                      <td>
                        <StatusBadge
                          tone={order.status === 'COMPLETED' ? 'completed' : 'cancelled'}
                        >
                          {order.status}
                        </StatusBadge>
                      </td>
                      <td>{formatDateTime(order.created_at)}</td>
                      <td className="is-numeric">
                        <div style={{ display: 'inline-flex', gap: '8px' }}>
                          <a
                            href={`/orders/${order.id}`}
                            className="btn btn-secondary btn-sm"
                            onClick={(e) => {
                              e.preventDefault()
                              onNavigate(`/orders/${order.id}`)
                            }}
                          >
                            View
                          </a>
                          {order.status === 'COMPLETED' && (
                            <button
                              type="button"
                              className="btn btn-danger-outline btn-sm"
                              onClick={() => setOrderToCancel(order)}
                              disabled={cancelling}
                            >
                              Cancel
                            </button>
                          )}
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>

            <div className="mobile-list" style={{ padding: '16px' }}>
              {orders.map((order) => (
                <div key={order.id} className="mobile-card">
                  <div className="mobile-card-row">
                    <a
                      href={`/orders/${order.id}`}
                      style={{
                        color: 'var(--color-primary-hover)',
                        fontWeight: 700,
                        textDecoration: 'none',
                      }}
                      onClick={(e) => {
                        e.preventDefault()
                        onNavigate(`/orders/${order.id}`)
                      }}
                    >
                      {order.order_number}
                    </a>
                    <StatusBadge
                      tone={order.status === 'COMPLETED' ? 'completed' : 'cancelled'}
                    >
                      {order.status}
                    </StatusBadge>
                  </div>
                  <div className="mobile-card-row">
                    <span>{order.user.name}</span>
                    <span className="tabular-nums" style={{ fontWeight: 700 }}>
                      {formatCurrency(order.total_amount)}
                    </span>
                  </div>
                  <div
                    className="mobile-card-row"
                    style={{ fontSize: '0.8125rem', color: 'var(--color-text-secondary)' }}
                  >
                    <span>{order.total_items} items</span>
                    <span>{formatDateTime(order.created_at)}</span>
                  </div>
                  <div style={{ display: 'flex', gap: '8px', flexWrap: 'wrap' }}>
                    <a
                      href={`/orders/${order.id}`}
                      className="btn btn-secondary btn-sm"
                      style={{ flex: 1 }}
                      onClick={(e) => {
                        e.preventDefault()
                        onNavigate(`/orders/${order.id}`)
                      }}
                    >
                      View Detail
                    </a>
                    {order.status === 'COMPLETED' && (
                      <button
                        type="button"
                        className="btn btn-danger-outline btn-sm"
                        style={{ flex: 1 }}
                        onClick={() => setOrderToCancel(order)}
                        disabled={cancelling}
                      >
                        Cancel Order
                      </button>
                    )}
                  </div>
                </div>
              ))}
            </div>

            {meta.total_pages > 1 && (
              <div className="pagination-bar">
                <span className="pagination-info">
                  Page {meta.page} of {meta.total_pages} ({meta.total} orders)
                </span>
                <div className="pagination-actions">
                  <button
                    type="button"
                    className="btn btn-secondary btn-sm"
                    disabled={page <= 1}
                    onClick={() => setPage((p) => Math.max(1, p - 1))}
                  >
                    Previous
                  </button>
                  <button
                    type="button"
                    className="btn btn-secondary btn-sm"
                    disabled={page >= meta.total_pages}
                    onClick={() => setPage((p) => p + 1)}
                  >
                    Next
                  </button>
                </div>
              </div>
            )}
          </>
        )}
      </section>

      <ConfirmDialog
        open={orderToCancel !== null}
        title="Cancel Order?"
        description="Are you sure you want to cancel this order? The reserved stock will be restored."
        confirmLabel="Cancel Order"
        cancelLabel="Keep Order"
        isSubmitting={cancelling}
        onConfirm={handleConfirmCancel}
        onCancel={() => setOrderToCancel(null)}
      />
    </div>
  )
}
