import { useCallback, useEffect, useState } from 'react'
import { EmptyState, ErrorState, LoadingState, StatusBadge } from '../../components/FeedbackStates'
import { api, ApiClientError } from '../../lib/api'
import type { ApiMeta, Product, User } from '../../types/api'
import { formatCurrency, getStockLabel, getStockState } from '../../utils/format'
import { ProductFormModal } from './ProductFormModal'

export function ProductsPage({ activeUser }: { activeUser: User }) {
  const isAdmin = activeUser.role === 'ADMIN'
  const [products, setProducts] = useState<Product[]>([])
  const [meta, setMeta] = useState<ApiMeta>({ page: 1, limit: 10, total: 0, total_pages: 0 })
  const [page, setPage] = useState(1)
  const [searchInput, setSearchInput] = useState('')
  const [searchQuery, setSearchQuery] = useState('')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const [modalOpen, setModalOpen] = useState(false)
  const [editingProduct, setEditingProduct] = useState<Product | null>(null)
  const [reloadKey, setReloadKey] = useState(0)

  const triggerReload = useCallback(() => {
    setLoading(true)
    setError(null)
    setReloadKey((k) => k + 1)
  }, [])

  useEffect(() => {
    let active = true
    api
      .listProducts({ page, limit: 10, search: searchQuery })
      .then((res) => {
        if (!active) return
        setProducts(res.data)
        setMeta(res.meta)
        setError(null)
      })
      .catch((err) => {
        if (!active) return
        const message =
          err instanceof ApiClientError ? err.message : 'Failed to load products.'
        setError(message)
      })
      .finally(() => {
        if (active) setLoading(false)
      })

    return () => {
      active = false
    }
  }, [page, searchQuery, reloadKey])

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setPage(1)
      setSearchQuery(searchInput)
    }, 250)
    return () => window.clearTimeout(timer)
  }, [searchInput])

  const openCreateModal = () => {
    setEditingProduct(null)
    setModalOpen(true)
  }

  const openEditModal = (product: Product) => {
    setEditingProduct(product)
    setModalOpen(true)
  }

  return (
    <div className="page-stack">
      <div className="toolbar">
        <div className="toolbar-filters">
          <div className="form-field search-field">
            <label htmlFor="product-search" className="form-label">
              Search products
            </label>
            <input
              id="product-search"
              type="search"
              className="form-input"
              placeholder="Filter by product name..."
              value={searchInput}
              onChange={(e) => setSearchInput(e.target.value)}
            />
          </div>
        </div>

        {isAdmin && (
          <button type="button" className="btn btn-primary" onClick={openCreateModal}>
            Add Product
          </button>
        )}
      </div>

      <section className="card" aria-label="Product catalog">
        {loading ? (
          <LoadingState message="Loading products..." />
        ) : error ? (
          <ErrorState title="Failed to load products." message={error} onRetry={triggerReload} />
        ) : products.length === 0 ? (
          <EmptyState
            title="No products found."
            description={
              searchQuery
                ? `No products matched "${searchQuery}". Try a different search term.`
                : 'Add your first product to start managing stock and orders.'
            }
            action={
              searchQuery ? (
                <button
                  type="button"
                  className="btn btn-secondary btn-sm"
                  onClick={() => {
                    setSearchInput('')
                    setSearchQuery('')
                  }}
                >
                  Clear Search
                </button>
              ) : (
                <button
                  type="button"
                  className="btn btn-primary btn-sm"
                  onClick={openCreateModal}
                >
                  Add Product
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
                    <th scope="col">Product Name</th>
                    <th scope="col" className="is-numeric">
                      Price
                    </th>
                    <th scope="col" className="is-numeric">
                      Stock
                    </th>
                    <th scope="col">Status</th>
                    {isAdmin && (
                      <th scope="col" className="is-numeric">
                        Actions
                      </th>
                    )}
                  </tr>
                </thead>
                <tbody>
                  {products.map((product) => {
                    const stockState = getStockState(product.stock)
                    const badgeTone =
                      stockState === 'IN_STOCK'
                        ? 'in-stock'
                        : stockState === 'LOW_STOCK'
                          ? 'low-stock'
                          : 'cancelled'
                    return (
                      <tr key={product.id}>
                        <td>
                          <div style={{ fontWeight: 600 }}>{product.name}</div>
                          {product.description && (
                            <div
                              style={{
                                fontSize: '0.8125rem',
                                color: 'var(--color-text-secondary)',
                                marginTop: '2px',
                              }}
                            >
                              {product.description}
                            </div>
                          )}
                        </td>
                        <td className="is-numeric">{formatCurrency(product.price)}</td>
                        <td className="is-numeric">{product.stock}</td>
                        <td>
                          <StatusBadge tone={badgeTone}>{getStockLabel(product.stock)}</StatusBadge>
                        </td>
                        {isAdmin && (
                          <td className="is-numeric">
                            <button
                              type="button"
                              className="btn btn-secondary btn-sm"
                              onClick={() => openEditModal(product)}
                            >
                              Edit
                            </button>
                          </td>
                        )}
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </div>

            <div className="mobile-list" style={{ padding: '16px' }}>
              {products.map((product) => {
                const stockState = getStockState(product.stock)
                const badgeTone =
                  stockState === 'IN_STOCK'
                    ? 'in-stock'
                    : stockState === 'LOW_STOCK'
                      ? 'low-stock'
                      : 'cancelled'
                return (
                  <div key={product.id} className="mobile-card">
                    <div className="mobile-card-row">
                      <span style={{ fontWeight: 700 }}>{product.name}</span>
                      <StatusBadge tone={badgeTone}>{getStockLabel(product.stock)}</StatusBadge>
                    </div>
                    {product.description && (
                      <p
                        style={{
                          margin: 0,
                          fontSize: '0.875rem',
                          color: 'var(--color-text-secondary)',
                        }}
                      >
                        {product.description}
                      </p>
                    )}
                    <div className="mobile-card-row">
                      <span className="tabular-nums" style={{ fontWeight: 600 }}>
                        {formatCurrency(product.price)}
                      </span>
                      <span
                        className="tabular-nums"
                        style={{ fontSize: '0.875rem', color: 'var(--color-text-secondary)' }}
                      >
                        Stock: {product.stock}
                      </span>
                    </div>
                    {isAdmin && (
                      <button
                        type="button"
                        className="btn btn-secondary btn-sm"
                        onClick={() => openEditModal(product)}
                      >
                        Edit Product
                      </button>
                    )}
                  </div>
                )
              })}
            </div>

            {meta.total_pages > 1 && (
              <div className="pagination-bar">
                <span className="pagination-info">
                  Page {meta.page} of {meta.total_pages} ({meta.total} products)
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

      {modalOpen && (
        <ProductFormModal
          key={editingProduct?.id ?? 'new'}
          open={modalOpen}
          product={editingProduct}
          onClose={() => setModalOpen(false)}
          onSaved={triggerReload}
        />
      )}
    </div>
  )
}
