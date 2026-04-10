import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import { api } from '@/lib/api';
import type {
  CreateProjectRequest,
  PaginatedProjects,
  Project,
  ProjectStats,
  ProjectWithTasks,
  UpdateProjectRequest,
} from '@/types/api';

/**
 * Cache key hierarchy for projects:
 *   ['projects', 'list', params]        — paginated list
 *   ['projects', 'detail', id]          — single project (metadata + tasks)
 *   ['projects', id, 'tasks', filters]  — filterable task list (see useTasks)
 *   ['projects', id, 'stats']           — stats endpoint
 *
 * Consistent prefixing lets mutations invalidate selectively.
 */
export const projectKeys = {
  all: ['projects'] as const,
  lists: () => ['projects', 'list'] as const,
  list: (params: { page: number; limit: number }) => ['projects', 'list', params] as const,
  details: () => ['projects', 'detail'] as const,
  detail: (id: string) => ['projects', 'detail', id] as const,
  stats: (id: string) => ['projects', id, 'stats'] as const,
};

interface ListParams {
  page?: number;
  limit?: number;
}

export function useProjects(params: ListParams = {}) {
  const page = params.page ?? 1;
  const limit = params.limit ?? 20;
  return useQuery({
    queryKey: projectKeys.list({ page, limit }),
    queryFn: () => api.get<PaginatedProjects>('/projects', { page, limit }),
  });
}

/**
 * Loads a single project. Uses TanStack Query's `select` option to STRIP
 * the embedded `tasks` array so this hook returns only project metadata.
 * Tasks are always loaded via useProjectTasks (see useTasks.ts) so filter
 * state has its own cache key and optimistic updates target the right cache.
 */
export function useProject(id: string | undefined) {
  return useQuery({
    queryKey: id ? projectKeys.detail(id) : ['projects', 'detail', 'disabled'],
    queryFn: () => api.get<ProjectWithTasks>(`/projects/${id}`),
    enabled: !!id,
    select: (data): Project => ({
      id: data.id,
      name: data.name,
      description: data.description,
      owner_id: data.owner_id,
      created_at: data.created_at,
    }),
  });
}

export function useProjectStats(id: string | undefined) {
  return useQuery({
    queryKey: id ? projectKeys.stats(id) : ['projects', 'stats', 'disabled'],
    queryFn: () => api.get<ProjectStats>(`/projects/${id}/stats`),
    enabled: !!id,
  });
}

export function useCreateProject() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (data: CreateProjectRequest) => api.post<Project>('/projects', data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: projectKeys.lists() });
    },
  });
}

export function useUpdateProject(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (data: UpdateProjectRequest) => api.patch<Project>(`/projects/${id}`, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: projectKeys.lists() });
      queryClient.invalidateQueries({ queryKey: projectKeys.detail(id) });
    },
  });
}

export function useDeleteProject() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => api.delete(`/projects/${id}`),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: projectKeys.lists() });
    },
  });
}
