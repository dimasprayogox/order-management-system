import { useEffect, useRef, useState, type ReactNode } from 'react'
import type { RouteMatch } from '../routes/router'
import type { User } from '../types/api'

interface AppShellProps {
  route: RouteMatch
  title: string
  subtitle?: string
  headerAction?: ReactNode
  activeUser: User
  onSwitchUser: () => void
  onNavigate: (path: string) => void
  children: ReactNode
}

interface NavItem {
  label: string
  href: string
  isActive: (route: RouteMatch) => boolean
  icon: ReactNode
}

function getNavItems(role: User['role']): NavItem[] {
  const items: NavItem[] = [
    {
      label: 'Products',
      href: '/products',
      isActive: (route) => route.name === 'products',
      icon: (
        <svg width="18" height="18" viewBox="0 0 18 18" fill="none" aria-hidden="true">
          <path
            d="M9 2L15.5 5.5V12.5L9 16L2.5 12.5V5.5L9 2Z"
            stroke="currentColor"
            strokeWidth="1.6"
            strokeLinejoin="round"
          />
          <path d="M2.5 5.5L9 9L15.5 5.5M9 9V16" stroke="currentColor" strokeWidth="1.6" />
        </svg>
      ),
    },
    {
      label: role === 'ADMIN' ? 'Orders' : 'My Orders',
      href: '/orders',
      isActive: (route) =>
        route.name === 'orders' ||
        route.name === 'order-create' ||
        route.name === 'order-detail',
      icon: (
        <svg width="18" height="18" viewBox="0 0 18 18" fill="none" aria-hidden="true">
          <path
            d="M4 2.5H14V15.5L11.5 14L9 15.5L6.5 14L4 15.5V2.5Z"
            stroke="currentColor"
            strokeWidth="1.6"
            strokeLinejoin="round"
          />
          <path d="M6.5 6.5H11.5M6.5 9.5H10" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" />
        </svg>
      ),
    },
  ]

  if (role === 'ADMIN') {
    items.push({
      label: 'Users',
      href: '/users',
      isActive: (route) => route.name === 'users',
      icon: (
        <svg width="18" height="18" viewBox="0 0 18 18" fill="none" aria-hidden="true">
          <circle cx="9" cy="6" r="3" stroke="currentColor" strokeWidth="1.6" />
          <path
            d="M3.5 15.5C3.5 12.7 5.9 10.8 9 10.8C12.1 10.8 14.5 12.7 14.5 15.5"
            stroke="currentColor"
            strokeWidth="1.6"
            strokeLinecap="round"
          />
        </svg>
      ),
    })
  }

  return items
}

export function AppShell({
  route,
  title,
  subtitle,
  headerAction,
  activeUser,
  onSwitchUser,
  onNavigate,
  children,
}: AppShellProps) {
  const [drawerOpen, setDrawerOpen] = useState(false)
  const menuBtnRef = useRef<HTMLButtonElement>(null)

  useEffect(() => {
    if (!drawerOpen) return
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setDrawerOpen(false)
        menuBtnRef.current?.focus()
      }
    }
    document.addEventListener('keydown', handleKeyDown)
    return () => document.removeEventListener('keydown', handleKeyDown)
  }, [drawerOpen])

  const handleLinkClick = (event: React.MouseEvent<HTMLAnchorElement>, href: string) => {
    if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) {
      return
    }
    event.preventDefault()
    onNavigate(href)
    setDrawerOpen(false)
  }

  return (
    <div className="app-shell">
      <a href="#main-content" className="skip-link">
        Skip to main content
      </a>

      {drawerOpen && (
        <div
          className="sidebar-backdrop"
          aria-hidden="true"
          onClick={() => {
            setDrawerOpen(false)
            menuBtnRef.current?.focus()
          }}
        />
      )}

      <aside
        id="primary-sidebar"
        className={`sidebar${drawerOpen ? ' is-open' : ''}`}
        aria-label="Primary sidebar"
      >
        <div className="brand-block">
          <span className="brand-mark" aria-hidden="true">
            SO
          </span>
          <div>
            <p className="brand-title">Simple Order</p>
            <p className="brand-subtitle">Stock Management</p>
          </div>
        </div>

        <nav aria-label="Main navigation">
          <p className="nav-group-label">Workspace</p>
          <ul className="nav-list">
            {getNavItems(activeUser.role).map((item) => {
              const active = item.isActive(route)
              return (
                <li key={item.href}>
                  <a
                    href={item.href}
                    className={`nav-link${active ? ' is-active' : ''}`}
                    aria-current={active ? 'page' : undefined}
                    onClick={(e) => handleLinkClick(e, item.href)}
                  >
                    {item.icon}
                    <span>{item.label}</span>
                  </a>
                </li>
              )
            })}
          </ul>
        </nav>

        <div className="sidebar-footer">
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: '8px' }}>
            <p className="sidebar-user-name">{activeUser.name}</p>
            <span className={`badge ${activeUser.role === 'ADMIN' ? 'badge-in-stock' : 'badge-completed'}`}>
              {activeUser.role}
            </span>
          </div>
          <p className="sidebar-user-email">{activeUser.email}</p>
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            style={{ width: '100%' }}
            onClick={() => {
              setDrawerOpen(false)
              onSwitchUser()
            }}
          >
            Switch User
          </button>
        </div>
      </aside>

      <div className="main-column">
        <header className="topbar">
          <div className="topbar-left">
            <button
              ref={menuBtnRef}
              type="button"
              className="mobile-menu-btn"
              aria-expanded={drawerOpen}
              aria-controls="primary-sidebar"
              onClick={() => setDrawerOpen((prev) => !prev)}
            >
              <svg width="18" height="18" viewBox="0 0 18 18" fill="none" aria-hidden="true">
                <path
                  d="M2.5 4.5H15.5M2.5 9H15.5M2.5 13.5H15.5"
                  stroke="currentColor"
                  strokeWidth="1.75"
                  strokeLinecap="round"
                />
              </svg>
              <span>Menu</span>
            </button>

            <div>
              <h1 className="topbar-title">{title}</h1>
              {subtitle && <p className="topbar-subtitle">{subtitle}</p>}
            </div>
          </div>

          {headerAction && <div className="topbar-actions">{headerAction}</div>}
        </header>

        <main id="main-content" className="main-content">
          {children}
        </main>
      </div>
    </div>
  )
}
