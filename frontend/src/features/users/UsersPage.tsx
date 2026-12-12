import { useCallback, useEffect, useState } from 'react'
import { EmptyState, ErrorState, LoadingState, StatusBadge } from '../../components/FeedbackStates'
import { api, ApiClientError } from '../../lib/api'
import type { User } from '../../types/api'

export function UsersPage() {
  const [users, setUsers] = useState<User[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [reloadKey, setReloadKey] = useState(0)

  const retryLoad = useCallback(() => {
    setLoading(true)
    setError(null)
    setReloadKey((k) => k + 1)
  }, [])

  useEffect(() => {
    let active = true
    api
      .listUsers()
      .then((data) => {
        if (!active) return
        setUsers(data)
        setError(null)
      })
      .catch((err) => {
        if (!active) return
        const message =
          err instanceof ApiClientError ? err.message : 'Failed to load users.'
        setError(message)
      })
      .finally(() => {
        if (active) setLoading(false)
      })

    return () => {
      active = false
    }
  }, [reloadKey])

  return (
    <section className="card" aria-label="Users directory">
      {loading ? (
        <LoadingState message="Loading users..." />
      ) : error ? (
        <ErrorState title="Failed to load users." message={error} onRetry={retryLoad} />
      ) : users.length === 0 ? (
        <EmptyState title="No users found." description="No seeded users exist in the database." />
      ) : (
        <>
          <div className="table-wrap">
            <table className="data-table">
              <thead>
                <tr>
                  <th scope="col" className="is-numeric">
                    ID
                  </th>
                  <th scope="col">Name</th>
                  <th scope="col">Email</th>
                  <th scope="col">Role</th>
                </tr>
              </thead>
              <tbody>
                {users.map((user) => (
                  <tr key={user.id}>
                    <td className="is-numeric">{user.id}</td>
                    <td style={{ fontWeight: 600 }}>{user.name}</td>
                    <td>{user.email}</td>
                    <td>
                      <StatusBadge tone={user.role === 'ADMIN' ? 'in-stock' : 'completed'}>
                        {user.role}
                      </StatusBadge>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          <div className="mobile-list" style={{ padding: '16px' }}>
            {users.map((user) => (
              <div key={user.id} className="mobile-card">
                <div className="mobile-card-row">
                  <span style={{ fontWeight: 700 }}>{user.name}</span>
                  <StatusBadge tone={user.role === 'ADMIN' ? 'in-stock' : 'completed'}>
                    {user.role}
                  </StatusBadge>
                </div>
                <div
                  className="mobile-card-row"
                  style={{ fontSize: '0.875rem', color: 'var(--color-text-secondary)' }}
                >
                  <span>{user.email}</span>
                  <span className="tabular-nums">ID: {user.id}</span>
                </div>
              </div>
            ))}
          </div>
        </>
      )}
    </section>
  )
}
