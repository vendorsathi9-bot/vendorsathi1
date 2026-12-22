import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from 'react';

import { ApiError, apiRequest, type ApiEnvelope } from '../api/client';

export interface AuthUser {
  id: string;
  name: string;
  email: string;
  email_verified: boolean;
  roles: string[];
}

interface AuthSessionData {
  access_token: string;
  token_type: 'Bearer';
  expires_in: number;
  user: AuthUser;
}

interface AuthContextValue {
  user: AuthUser | null;
  accessToken: string | null;
  isLoading: boolean;
  isSuperAdmin: boolean;
  login: (email: string, password: string) => Promise<AuthUser>;
  logout: () => Promise<void>;
  refreshSession: () => Promise<AuthUser | null>;
  request: <T>(path: string, options?: RequestOptions) => Promise<ApiEnvelope<T>>;
}

interface RequestOptions extends Omit<RequestInit, 'body'> {
  body?: unknown;
  skipAuthRetry?: boolean;
}

const ACCESS_TOKEN_KEY = 'vendorsaathi.admin.access_token';
const AuthContext = createContext<AuthContextValue | null>(null);

function readStoredToken(): string | null {
  if (typeof window === 'undefined') return null;
  return window.sessionStorage.getItem(ACCESS_TOKEN_KEY);
}

function writeStoredToken(token: string | null) {
  if (typeof window === 'undefined') return;
  if (token) window.sessionStorage.setItem(ACCESS_TOKEN_KEY, token);
  else window.sessionStorage.removeItem(ACCESS_TOKEN_KEY);
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [accessToken, setAccessToken] = useState<string | null>(readStoredToken);
  const [user, setUser] = useState<AuthUser | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const refreshPromiseRef = useRef<Promise<AuthUser | null> | null>(null);

  const clearSession = useCallback(() => {
    setAccessToken(null);
    setUser(null);
    writeStoredToken(null);
  }, []);

  const applySession = useCallback((data: AuthSessionData) => {
    setAccessToken(data.access_token);
    setUser(data.user);
    writeStoredToken(data.access_token);
    return data.user;
  }, []);

  const refreshSession = useCallback(async (): Promise<AuthUser | null> => {
    if (refreshPromiseRef.current) return refreshPromiseRef.current;

    const promise = (async () => {
      try {
        const response = await apiRequest<AuthSessionData>('/auth/refresh', {
          method: 'POST',
          skipAuthRetry: true,
        });
        return applySession(response.data);
      } catch {
        clearSession();
        return null;
      } finally {
        refreshPromiseRef.current = null;
      }
    })();

    refreshPromiseRef.current = promise;
    return promise;
  }, [applySession, clearSession]);

  const request = useCallback(
    async <T,>(path: string, options: RequestOptions = {}): Promise<ApiEnvelope<T>> => {
      const { skipAuthRetry, ...rest } = options;
      try {
        return await apiRequest<T>(path, { ...rest, accessToken });
      } catch (error) {
        if (
          !skipAuthRetry &&
          error instanceof ApiError &&
          error.status === 401
        ) {
          const refreshedUser = await refreshSession();
          const token = readStoredToken();
          if (refreshedUser && token) {
            return apiRequest<T>(path, { ...rest, accessToken: token, skipAuthRetry: true });
          }
        }
        throw error;
      }
    },
    [accessToken, refreshSession],
  );

  const login = useCallback(
    async (email: string, password: string): Promise<AuthUser> => {
      const response = await apiRequest<AuthSessionData>('/auth/login', {
        method: 'POST',
        body: { email, password },
        skipAuthRetry: true,
      });
      return applySession(response.data);
    },
    [applySession],
  );

  const logout = useCallback(async () => {
    try {
      await apiRequest<unknown>('/auth/logout', {
        method: 'POST',
        accessToken,
        skipAuthRetry: true,
      });
    } catch {
      // Local session is cleared regardless so the UI cannot remain in a privileged state.
    } finally {
      clearSession();
    }
  }, [accessToken, clearSession]);

  useEffect(() => {
    let active = true;

    const bootstrap = async () => {
      const token = readStoredToken();
      if (!token) {
        if (active) setIsLoading(false);
        return;
      }

      try {
        const response = await apiRequest<{ user: AuthUser }>('/auth/me', {
          accessToken: token,
          skipAuthRetry: true,
        });
        if (active) setUser(response.data.user);
      } catch (error) {
        if (error instanceof ApiError && error.status === 401) {
          const refreshedUser = await refreshSession();
          if (active && !refreshedUser) clearSession();
        } else if (active) {
          clearSession();
        }
      } finally {
        if (active) setIsLoading(false);
      }
    };

    void bootstrap();
    return () => {
      active = false;
    };
  }, [clearSession, refreshSession]);

  const value = useMemo<AuthContextValue>(
    () => ({
      user,
      accessToken,
      isLoading,
      isSuperAdmin: Boolean(user?.roles.includes('super_admin')),
      login,
      logout,
      refreshSession,
      request,
    }),
    [accessToken, isLoading, login, logout, refreshSession, request, user],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error('useAuth must be used within AuthProvider');
  }
  return context;
}
