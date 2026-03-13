import { createContext, useContext, useEffect, useState, useCallback, createElement } from 'react';
import type { ReactNode } from 'react';
import { authApi } from '../services/api';
import type { AuthUser, UserRole } from '../types';

interface AuthContextValue {
  user: AuthUser | null;
  isLoading: boolean;
  isAuthenticated: boolean;
  login: () => void;
  logout: () => Promise<void>;
  hasRole: (minRole: UserRole) => boolean;
}

const AuthContext = createContext<AuthContextValue | undefined>(undefined);

// Role hierarchy check
const ROLE_LEVELS: Record<UserRole, number> = { admin: 3, editor: 2, viewer: 1 };

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<AuthUser | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    // Check session on mount
    authApi.me()
      .then(setUser)
      .catch(() => setUser(null))
      .finally(() => setIsLoading(false));
  }, []);

  const login = useCallback(() => {
    // Redirect to OIDC login - backend handles the flow
    window.location.href = `${import.meta.env.VITE_API_URL || ''}/api/v1/auth/login`;
  }, []);

  const logout = useCallback(async () => {
    await authApi.logout();
    setUser(null);
  }, []);

  const hasRole = useCallback((minRole: UserRole) => {
    if (!user) return false;
    return ROLE_LEVELS[user.role] >= ROLE_LEVELS[minRole];
  }, [user]);

  return createElement(
    AuthContext.Provider,
    { value: { user, isLoading, isAuthenticated: !!user, login, logout, hasRole } },
    children
  );
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error('useAuth must be used within AuthProvider');
  return ctx;
}

// Route guard component
export function RequireAuth({ children, minRole }: { children: ReactNode; minRole?: UserRole }) {
  const { isAuthenticated, isLoading, hasRole, login } = useAuth();

  if (isLoading) {
    return createElement(
      'div',
      { style: { display: 'flex', justifyContent: 'center', alignItems: 'center', minHeight: '100vh' } },
      createElement(
        'div',
        { style: { fontSize: '1.25rem', color: '#666' } },
        'Loading...'
      )
    );
  }

  if (!isAuthenticated) {
    login();
    return null;
  }

  if (minRole && !hasRole(minRole)) {
    return createElement(
      'div',
      { style: { display: 'flex', justifyContent: 'center', alignItems: 'center', minHeight: '100vh' } },
      createElement(
        'div',
        { style: { textAlign: 'center' } },
        createElement('h1', { style: { fontSize: '2rem', marginBottom: '0.5rem' } }, 'Access Denied'),
        createElement('p', { style: { color: '#666' } }, `You need ${minRole} role to access this page.`)
      )
    );
  }

  return createElement('div', null, children);
}
