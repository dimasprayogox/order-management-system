import { useState, type ReactNode } from 'react'
import { AppShell } from './components/AppShell'
import { ErrorState } from './components/FeedbackStates'
import { UserSelectPage } from './features/auth/UserSelectPage'
import { CreateOrderPage } from './features/orders/CreateOrderPage'
import { OrderDetailPage } from './features/orders/OrderDetailPage'
import { OrdersPage } from './features/orders/OrdersPage'
import { ProductsPage } from './features/products/ProductsPage'
import { UsersPage } from './features/users/UsersPage'
import { setApiUserId } from './lib/api'
import { ToastProvider } from './providers/ToastProvider'
import { useRouter } from './routes/router'
import type { User } from './types/api'

const ACTIVE_USER_STORAGE_KEY = 'simple_order_active_user'

function loadStoredUser(): User | null {
  try {
    const raw = window.sessionStorage.getItem(ACTIVE_USER_STORAGE_KEY)
    if (!raw) return null
    const parsed = JSON.parse(raw) as Partial<User>
    if (
      typeof parsed?.id === 'number' &&
      typeof parsed?.name === 'string' &&
      typeof parsed?.email === 'string' &&
      (parsed?.role === 'ADMIN' || parsed?.role === 'CUSTOMER')
    ) {
      setApiUserId(parsed.id)
      return parsed as User
    }
    return null
  } catch {
    return null
  }
}

function AppContent() {
  const { route, navigate } = useRouter()
  const [activeUser, setActiveUser] = useState<User | null>(() => loadStoredUser())

  const handleSelectUser = (user: User) => {
    setApiUserId(user.id)
    try {
      window.sessionStorage.setItem(ACTIVE_USER_STORAGE_KEY, JSON.stringify(user))
    } catch {
      // Ignore storage errors if private mode restricts sessionStorage.
    }
    setActiveUser(user)
    navigate('/products')
  }

  const handleSwitchUser = () => {
    setApiUserId(null)
    try {
      window.sessionStorage.removeItem(ACTIVE_USER_STORAGE_KEY)
    } catch {
      // Ignore storage errors.
    }
    setActiveUser(null)
  }

  if (!activeUser) {
    return <UserSelectPage onSelectUser={handleSelectUser} />
  }

  const isAdmin = activeUser.role === 'ADMIN'

  let title = 'Products'
  let subtitle = isAdmin
    ? 'Manage catalog items, unit prices, and stock quantities'
    : 'Browse available products and current stock'
  let headerAction: ReactNode = !isAdmin ? (
    <a
      href="/orders/new"
      className="btn btn-primary"
      onClick={(e) => {
        e.preventDefault()
        navigate('/orders/new')
      }}
    >
      New Order
    </a>
  ) : undefined

  if (route.name === 'users') {
    title = 'Users'
    subtitle = 'Seeded user accounts and assigned roles'
    headerAction = undefined
  } else if (route.name === 'orders') {
    title = isAdmin ? 'Orders' : 'My Orders'
    subtitle = isAdmin
      ? 'Review all customer orders, inspect details, or cancel active orders'
      : 'Review your order history, inspect details, or cancel active orders'
    headerAction = undefined
  } else if (route.name === 'order-create') {
    title = 'Create Order'
    subtitle = 'Add products to place a new order'
    headerAction = undefined
  } else if (route.name === 'order-detail') {
    title = 'Order Detail'
    subtitle = 'Itemized breakdown and order status'
    headerAction = undefined
  }

  return (
    <AppShell
      route={route}
      title={title}
      subtitle={subtitle}
      headerAction={headerAction}
      activeUser={activeUser}
      onSwitchUser={handleSwitchUser}
      onNavigate={navigate}
    >
      {route.name === 'products' && <ProductsPage activeUser={activeUser} />}
      {route.name === 'users' &&
        (isAdmin ? (
          <UsersPage />
        ) : (
          <div className="card">
            <ErrorState
              title="Access denied"
              message="Only Admin accounts can view the users directory."
              onRetry={() => navigate('/products')}
            />
          </div>
        ))}
      {route.name === 'orders' && (
        <OrdersPage activeUser={activeUser} onNavigate={navigate} />
      )}
      {route.name === 'order-create' &&
        (!isAdmin ? (
          <CreateOrderPage activeUser={activeUser} onNavigate={navigate} />
        ) : (
          <div className="card">
            <ErrorState
              title="Action not permitted"
              message="Admin accounts cannot create customer orders."
              onRetry={() => navigate('/orders')}
            />
          </div>
        ))}
      {route.name === 'order-detail' && (
        <OrderDetailPage orderId={route.orderId} onNavigate={navigate} />
      )}
    </AppShell>
  )
}

export function App() {
  return (
    <ToastProvider>
      <AppContent />
    </ToastProvider>
  )
}

export default App
