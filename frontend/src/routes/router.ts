import { useCallback, useEffect, useState } from 'react'

export type RouteMatch =
  | { name: 'products' }
  | { name: 'users' }
  | { name: 'orders' }
  | { name: 'order-create' }
  | { name: 'order-detail'; orderId: number }

export function parseRoute(pathname: string): RouteMatch {
  const clean = pathname.replace(/\/+$/, '') || '/'
  if (clean === '/' || clean === '/products') return { name: 'products' }
  if (clean === '/users') return { name: 'users' }
  if (clean === '/orders') return { name: 'orders' }
  if (clean === '/orders/new') return { name: 'order-create' }

  const orderMatch = /^\/orders\/(\d+)$/.exec(clean)
  if (orderMatch) {
    return { name: 'order-detail', orderId: Number(orderMatch[1]) }
  }

  return { name: 'products' }
}

export function navigateTo(path: string) {
  if (window.location.pathname === path) return
  window.history.pushState(null, '', path)
  window.dispatchEvent(new PopStateEvent('popstate'))
}

export function useRouter() {
  const [pathname, setPathname] = useState(() => window.location.pathname)

  useEffect(() => {
    const onPopState = () => setPathname(window.location.pathname)
    window.addEventListener('popstate', onPopState)
    return () => window.removeEventListener('popstate', onPopState)
  }, [])

  const navigate = useCallback((path: string) => {
    navigateTo(path)
    window.scrollTo({ top: 0 })
  }, [])

  return {
    pathname,
    route: parseRoute(pathname),
    navigate,
  }
}
