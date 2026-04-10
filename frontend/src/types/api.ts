/**
 * TypeScript types mirroring the OpenAPI contract in docs/API_CONTRACT.md.
 * Hand-maintained. If the backend contract changes, update this file to match.
 */

// ---- Enums ----

export type TaskStatus = 'todo' | 'in_progress' | 'done';
export type TaskPriority = 'low' | 'medium' | 'high';

// ---- Entities ----

export interface User {
  id: string;
  name: string;
  email: string;
  created_at: string;
}

export interface Project {
  id: string;
  name: string;
  description: string | null;
  owner_id: string;
  created_at: string;
}

export interface Task {
  id: string;
  title: string;
  description: string | null;
  status: TaskStatus;
  priority: TaskPriority;
  project_id: string;
  assignee_id: string | null;
  creator_id: string;
  due_date: string | null;
  created_at: string;
  updated_at: string;
}

export interface ProjectWithTasks extends Project {
  tasks: Task[];
}

// ---- Auth ----

export interface AuthResponse {
  token: string;
  user: User;
}

export interface RegisterRequest {
  name: string;
  email: string;
  password: string;
}

export interface LoginRequest {
  email: string;
  password: string;
}

// ---- Projects ----

export interface CreateProjectRequest {
  name: string;
  description?: string | null;
}

export interface UpdateProjectRequest {
  name?: string;
  description?: string | null;
}

// ---- Tasks ----

export interface CreateTaskRequest {
  title: string;
  description?: string | null;
  status?: TaskStatus;
  priority?: TaskPriority;
  assignee_id?: string | null;
  due_date?: string | null;
}

export interface UpdateTaskRequest {
  title?: string;
  description?: string | null;
  status?: TaskStatus;
  priority?: TaskPriority;
  assignee_id?: string | null;
  due_date?: string | null;
  /** Set true to explicitly clear the assignee (null-out the column). */
  unassign?: boolean;
  /** Set true to explicitly clear the due date (null-out the column). */
  clear_due_date?: boolean;
}

// ---- Pagination ----

export interface Pagination {
  page: number;
  limit: number;
  total: number;
}

export interface PaginatedProjects {
  projects: Project[];
  pagination: Pagination;
}

export interface PaginatedTasks {
  tasks: Task[];
  pagination: Pagination;
}

// ---- Stats ----

export interface ProjectStats {
  project_id: string;
  by_status: {
    todo: number;
    in_progress: number;
    done: number;
  };
  by_assignee: AssigneeStatsEntry[];
}

export interface AssigneeStatsEntry {
  assignee_id: string | null;
  assignee_name: string | null;
  count: number;
}

// ---- Users list (scope addition for assignee picker) ----

export interface UsersListResponse {
  users: User[];
}

// ---- Errors ----

/**
 * Thrown by the API client on any non-2xx response. The `fields` map is
 * populated only on 400 validation responses per the backend contract.
 */
export class ApiError extends Error {
  public readonly status: number;
  public readonly fields?: Record<string, string>;

  constructor(status: number, message: string, fields?: Record<string, string>) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.fields = fields;
  }
}
