import { useQuery } from '@tanstack/react-query';

import { api } from '@/lib/api';
import type { UsersListResponse } from '@/types/api';

/**
 * Fetches all registered users. Used by the task assignee dropdown.
 * The /users endpoint is a scope addition documented in docs/PRD.md AC-3.2.
 */
export function useUsers() {
  return useQuery({
    queryKey: ['users'],
    queryFn: () => api.get<UsersListResponse>('/users'),
    staleTime: 5 * 60 * 1000, // user list rarely changes — cache for 5 min
  });
}
