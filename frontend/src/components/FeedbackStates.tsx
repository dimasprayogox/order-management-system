import type { ReactNode } from 'react'

type BadgeTone = 'completed' | 'cancelled' | 'low-stock' | 'in-stock'

export function StatusBadge({
  tone,
  children,
}: {
  tone: BadgeTone
  children: ReactNode
}) {
  return <span className={`badge badge-${tone}`}>{children}</span>
}

export function LoadingState({ message }: { message: string }) {
  return (
    <div className="state-box" role="status" aria-live="polite">
      <span className="spinner" aria-hidden="true" />
      <p className="state-title">Loading</p>
      <p className="state-description">{message}</p>
    </div>
  )
}

export function EmptyState({
  title,
  description,
  action,
}: {
  title: string
  description: string
  action?: ReactNode
}) {
  return (
    <div className="state-box">
      <p className="state-title">{title}</p>
      <p className="state-description">{description}</p>
      {action}
    </div>
  )
}

export function ErrorState({
  title = 'Unable to load data',
  message,
  onRetry,
}: {
  title?: string
  message: string
  onRetry?: () => void
}) {
  return (
    <div className="state-box" role="alert">
      <p className="state-title">{title}</p>
      <p className="state-description">{message}</p>
      {onRetry && (
        <button type="button" className="btn btn-secondary btn-sm" onClick={onRetry}>
          Try Again
        </button>
      )}
    </div>
  )
}
