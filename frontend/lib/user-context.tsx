'use client';

import { createContext, useCallback, useContext, useEffect, useState } from 'react';
import { api } from './api';
import { getStoredUser, getToken, setStoredUser } from './auth';
import type { User } from './types';

interface Ctx {
  user: User | null;
  loading: boolean;
  // Re-fetch /api/me — call this after any action that changes the user's points
  // (e.g. lab solve) so the header updates without a page reload.
  refresh: () => Promise<void>;
}

const UserContext = createContext<Ctx>({ user: null, loading: true, refresh: async () => {} });

export function UserProvider({ children }: { children: React.ReactNode }) {
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);

  const refresh = useCallback(async () => {
    if (!getToken()) {
      setUser(null);
      setLoading(false);
      return;
    }
    try {
      const me = await api.get<User>('/api/me');
      setUser(me);
      setStoredUser(me);
    } catch {
      // Silently fail — the AuthGate will redirect if the token is invalid.
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    // Seed from localStorage so the header renders the previous value instantly,
    // then verify with the server.
    const cached = getStoredUser();
    if (cached) {
      setUser(cached);
      setLoading(false);
    }
    refresh();
  }, [refresh]);

  return (
    <UserContext.Provider value={{ user, loading, refresh }}>
      {children}
    </UserContext.Provider>
  );
}

export function useUser() {
  return useContext(UserContext);
}
