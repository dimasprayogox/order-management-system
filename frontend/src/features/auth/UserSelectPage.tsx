import { useState, type FormEvent } from 'react'
import { api, ApiClientError, setApiUserId } from '../../lib/api'
import type { User } from '../../types/api'

interface UserSelectPageProps {
  onSelectUser: (user: User) => void
}

const DEV_SEEDED_USERS: User[] = [
  { id: 1, name: 'admin', email: 'admin@example.com', role: 'ADMIN' },
  { id: 2, name: 'customer', email: 'customer@example.com', role: 'CUSTOMER' },
  { id: 3, name: 'customer2', email: 'customer2@example.com', role: 'CUSTOMER' },
]

export function UserSelectPage({ onSelectUser }: UserSelectPageProps) {
  const [selectedId, setSelectedId] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault()
    const chosen = DEV_SEEDED_USERS.find((u) => String(u.id) === selectedId)
    if (!chosen) return

    setSubmitting(true)
    setError(null)
    setApiUserId(chosen.id)

    try {
      if (chosen.role === 'ADMIN') {
        const users = await api.listUsers()
        const verified = users.find((u) => u.id === chosen.id) ?? chosen
        onSelectUser(verified)
      } else {
        await api.listProducts({ page: 1, limit: 1 })
        onSelectUser(chosen)
      }
    } catch (err) {
      setApiUserId(null)
      const message =
        err instanceof ApiClientError
          ? err.message
          : 'Unable to verify selected user with the backend.'
      setError(message)
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <main className="entry-shell">
      <section className="card entry-card" aria-labelledby="entry-heading">
        <div className="entry-brand">
          <span className="brand-mark" aria-hidden="true">
            TES
          </span>
          <div>
            <p className="brand-title">Simple Order</p>
            <p className="brand-subtitle">Order &amp; Stock Management</p>
          </div>
        </div>

        <h1 id="entry-heading" className="entry-title">
          Select User
        </h1>

        {error && (
          <div className="alert-banner alert-danger" role="alert" style={{ marginBottom: '16px' }}>
            <span>{error}</span>
          </div>
        )}

        <form onSubmit={handleSubmit} className="entry-form" noValidate>
          <div className="form-field">
            <select
              id="active-user-select"
              className="form-select"
              value={selectedId}
              onChange={(e) => setSelectedId(e.target.value)}
              disabled={submitting}
              required
            >
              <option value="">Choose a user...</option>
              {DEV_SEEDED_USERS.map((user) => (
                <option key={user.id} value={user.id}>
                  {user.name} ({user.role}) - {user.email}
                </option>
              ))}
            </select>
          </div>

          <button
            type="submit"
            className="btn btn-primary"
            style={{ width: '100%' }}
            disabled={!selectedId || submitting}
          >
            {submitting ? 'Verifying...' : 'Login'}
          </button>
        </form>
      </section>
    </main>
  )
}
