import { QueryClient } from '@tanstack/react-query';

/**
 * Shared TanStack Query client with sensible defaults for TaskFlow:
 * - 30s stale time so rapid navigation doesn't refetch everything
 * - 1 retry on failed queries
 * - Refetch on window focus disabled so dev doesn't thrash the backend
 */
export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30 * 1000,
      gcTime: 5 * 60 * 1000,
      retry: 1,
      refetchOnWindowFocus: false,
    },
    mutations: {
      retry: 0,
    },
  },
});
