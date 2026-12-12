import { useState, type FormEvent } from 'react'
import { Modal } from '../../components/Modal'
import { api, ApiClientError } from '../../lib/api'
import { useToast } from '../../providers/toastContext'
import type { Product } from '../../types/api'

interface ProductFormModalProps {
  open: boolean
  product: Product | null
  onClose: () => void
  onSaved: () => void
}

interface FormErrors {
  name?: string
  price?: string
  stock?: string
  submit?: string
}

export function ProductFormModal({
  open,
  product,
  onClose,
  onSaved,
}: ProductFormModalProps) {
  const { notify } = useToast()
  const [name, setName] = useState(product?.name ?? '')
  const [description, setDescription] = useState(product?.description ?? '')
  const [price, setPrice] = useState(product ? String(product.price) : '')
  const [stock, setStock] = useState(product ? String(product.stock) : '0')
  const [errors, setErrors] = useState<FormErrors>({})
  const [submitting, setSubmitting] = useState(false)

  const validate = (): FormErrors => {
    const nextErrors: FormErrors = {}
    if (!name.trim()) {
      nextErrors.name = 'Product name is required.'
    }

    const parsedPrice = Number(price)
    if (!price.trim() || !Number.isInteger(parsedPrice) || parsedPrice <= 0) {
      nextErrors.price = 'Price must be a whole number greater than 0.'
    }

    const parsedStock = Number(stock)
    if (!stock.trim() || !Number.isInteger(parsedStock) || parsedStock < 0) {
      nextErrors.stock = 'Stock must be a whole number of 0 or more.'
    }

    return nextErrors
  }

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault()
    const validationErrors = validate()
    if (Object.keys(validationErrors).length > 0) {
      setErrors(validationErrors)
      return
    }

    setSubmitting(true)
    setErrors({})

    const payload = {
      name: name.trim(),
      description: description.trim() ? description.trim() : null,
      price: Number(price),
      stock: Number(stock),
    }

    try {
      if (product) {
        await api.updateProduct(product.id, payload)
        notify(`Product "${payload.name}" updated.`, 'success')
      } else {
        await api.createProduct(payload)
        notify(`Product "${payload.name}" created.`, 'success')
      }
      onSaved()
      onClose()
    } catch (err) {
      const message =
        err instanceof ApiClientError
          ? err.message
          : 'Failed to save product. Please try again.'
      setErrors({ submit: message })
    } finally {
      setSubmitting(false)
    }
  }

  const formId = 'product-form'

  return (
    <Modal
      open={open}
      title={product ? `Edit Product: ${product.name}` : 'Add New Product'}
      onClose={onClose}
      disableClose={submitting}
      footer={
        <>
          <button
            type="button"
            className="btn btn-secondary"
            onClick={onClose}
            disabled={submitting}
          >
            Cancel
          </button>
          <button
            type="submit"
            form={formId}
            className="btn btn-primary"
            disabled={submitting}
          >
            {submitting ? 'Saving...' : 'Save Product'}
          </button>
        </>
      }
    >
      <form id={formId} onSubmit={handleSubmit} noValidate style={{ display: 'contents' }}>
        {errors.submit && (
          <div className="alert-banner alert-danger" role="alert">
            <span>{errors.submit}</span>
          </div>
        )}

        <div className="form-field">
          <label htmlFor="product-name" className="form-label">
            Product Name
          </label>
          <input
            id="product-name"
            type="text"
            className={`form-input${errors.name ? ' is-invalid' : ''}`}
            placeholder="e.g. Mechanical Keyboard"
            value={name}
            onChange={(e) => setName(e.target.value)}
            disabled={submitting}
            required
          />
          {errors.name && <p className="form-error">{errors.name}</p>}
        </div>

        <div className="form-field">
          <label htmlFor="product-description" className="form-label">
            Description (optional)
          </label>
          <textarea
            id="product-description"
            className="form-textarea"
            placeholder="Brief product details"
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            disabled={submitting}
          />
        </div>

        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(160px, 1fr))', gap: '14px' }}>
          <div className="form-field">
            <label htmlFor="product-price" className="form-label">
              Price (IDR)
            </label>
            <input
              id="product-price"
              type="number"
              min={1}
              step={1}
              className={`form-input tabular-nums${errors.price ? ' is-invalid' : ''}`}
              placeholder="150000"
              value={price}
              onChange={(e) => setPrice(e.target.value)}
              disabled={submitting}
              required
            />
            {errors.price && <p className="form-error">{errors.price}</p>}
          </div>

          <div className="form-field">
            <label htmlFor="product-stock" className="form-label">
              Stock Quantity
            </label>
            <input
              id="product-stock"
              type="number"
              min={0}
              step={1}
              className={`form-input tabular-nums${errors.stock ? ' is-invalid' : ''}`}
              placeholder="10"
              value={stock}
              onChange={(e) => setStock(e.target.value)}
              disabled={submitting}
              required
            />
            {errors.stock && <p className="form-error">{errors.stock}</p>}
          </div>
        </div>
      </form>
    </Modal>
  )
}
