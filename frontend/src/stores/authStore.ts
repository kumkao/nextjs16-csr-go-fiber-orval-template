import { create } from 'zustand';
import { persist, createJSONStorage } from 'zustand/middleware';

type AuthUser = {
  id: number;
  username: string;
  email: string;
  role: string;
} | null;

type AuthState = {
  accessToken: string | null;
  refreshToken: string | null;
  user: AuthUser;
  setTokens: (accessToken: string, refreshToken: string) => void;
  setUser: (user: AuthUser) => void;
  logout: () => void;
};

export const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      accessToken: null,
      refreshToken: null,
      user: null,
      setTokens: (accessToken, refreshToken) => set({ accessToken, refreshToken }),
      setUser: (user) => set({ user }),
      logout: () => set({ accessToken: null, refreshToken: null, user: null }),
    }),
    {
      name: 'auth-storage',
      storage: createJSONStorage(() => localStorage),
    },
  ),
);
