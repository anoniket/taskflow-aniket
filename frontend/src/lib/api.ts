/**
 * Fetch wrapper for the TaskFlow API.
 *
 * - Reads the JWT from localStorage on every request
 * - Adds Content-Type and Authorization headers automatically
 * - Parses JSON responses
 * - Throws ApiError on any non-2xx, preserving the backend's fields map
 * - On 401, clears localStorage and dispatches 'taskflow:unauthorized' so the
 *   AuthProvider can react by logging out
 */
import { getToken, clearAuth } from './auth-storage';
import { ApiError } from '@/types/api';

const BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api/v1';

export const UNAUTHORIZED_EVENT = 'taskflow:unauthorized';

type QueryParams = Record<string, string | number | undefined | null>;

interface RequestOptions {
  params?: QueryParams;
  body?: unknown;
}

async function request<T>(method: string, path: string, options: RequestOptions = {}): Promise<T> {
  const url = buildUrl(path, options.params);

  const headers: Record<string, string> = {
    Accept: 'application/json',
  };

  if (options.body !== undefined) {
    headers['Content-Type'] = 'application/json';
  }

  const token = getToken();
  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }

  const init: RequestInit = { method, headers };
  if (options.body !== undefined) {
    init.body = JSON.stringify(options.body);
  }

  const resp = await fetch(url, init);

  // 204 No Content — succeed with no body
  if (resp.status === 204) {
    return undefined as T;
  }

  // Try to parse JSON regardless of status so we can extract error shapes
  let data: unknown = null;
  const text = await resp.text();
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = { error: text };
    }
  }

  if (!resp.ok) {
    // 401 → clear auth and emit event so AuthProvider logs the user out
    if (resp.status === 401) {
      clearAuth();
      if (typeof window !== 'undefined') {
        window.dispatchEvent(new CustomEvent(UNAUTHORIZED_EVENT));
      }
    }

    const errorBody = (data ?? {}) as { error?: string; fields?: Record<string, string> };
    const message = errorBody.error ?? `request failed with status ${resp.status}`;
    throw new ApiError(resp.status, message, errorBody.fields);
  }

  return data as T;
}

function buildUrl(path: string, params?: QueryParams): string {
  const url = new URL(BASE_URL.replace(/\/$/, '') + (path.startsWith('/') ? path : `/${path}`));
  if (params) {
    for (const [key, value] of Object.entries(params)) {
      if (value !== undefined && value !== null && value !== '') {
        url.searchParams.set(key, String(value));
      }
    }
  }
  return url.toString();
}

export const api = {
  get: <T>(path: string, params?: QueryParams) => request<T>('GET', path, { params }),
  post: <T>(path: string, body?: unknown) => request<T>('POST', path, { body }),
  patch: <T>(path: string, body?: unknown) => request<T>('PATCH', path, { body }),
  delete: (path: string) => request<void>('DELETE', path),
};
