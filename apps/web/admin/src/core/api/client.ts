export interface ApiMeta {
  request_id?: string;
  served_at?: string;
}

export interface ApiErrorBody {
  code: string;
  message: string;
  field_errors?: Record<string, string>;
  retryable?: boolean;
}

export interface ApiEnvelope<T> {
  data: T;
  meta: ApiMeta;
}

export interface ApiErrorEnvelope {
  error: ApiErrorBody;
  meta: ApiMeta;
}

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly fieldErrors?: Record<string, string>;
  readonly retryable: boolean;
  readonly meta: ApiMeta;

  constructor(status: number, body: ApiErrorEnvelope | null, fallbackMessage = 'Request failed') {
    const error = body?.error;
    super(error?.message || fallbackMessage);
    this.name = 'ApiError';
    this.status = status;
    this.code = error?.code || 'UNKNOWN_ERROR';
    this.fieldErrors = error?.field_errors;
    this.retryable = Boolean(error?.retryable);
    this.meta = body?.meta || {};
  }
}

export function getApiBaseUrl(): string {
  const configured = import.meta.env.VITE_API_BASE_URL?.trim();
  if (!configured) return '/api/v1';
  return configured.replace(/\/$/, '');
}

function buildUrl(path: string): string {
  if (/^https?:\/\//.test(path)) return path;
  const base = getApiBaseUrl();
  const normalizedPath = path.startsWith('/') ? path : `/${path}`;
  return `${base}${normalizedPath}`;
}

async function parseJson<T>(response: Response): Promise<T | null> {
  const text = await response.text();
  if (!text) return null;
  try {
    return JSON.parse(text) as T;
  } catch {
    return null;
  }
}

export interface ApiRequestOptions extends Omit<RequestInit, 'body'> {
  body?: unknown;
  accessToken?: string | null;
  skipAuthRetry?: boolean;
}

export async function apiRequest<T>(
  path: string,
  options: ApiRequestOptions = {},
): Promise<ApiEnvelope<T>> {
  const { body, accessToken, skipAuthRetry: _skipAuthRetry, headers, ...rest } = options;
  const requestHeaders = new Headers(headers);

  if (body !== undefined && !requestHeaders.has('Content-Type')) {
    requestHeaders.set('Content-Type', 'application/json');
  }
  if (accessToken) {
    requestHeaders.set('Authorization', `Bearer ${accessToken}`);
  }

  const response = await fetch(buildUrl(path), {
    ...rest,
    headers: requestHeaders,
    credentials: 'include',
    body: body === undefined ? undefined : JSON.stringify(body),
  });

  const payload = await parseJson<ApiEnvelope<T> | ApiErrorEnvelope>(response);

  if (!response.ok) {
    throw new ApiError(response.status, (payload as ApiErrorEnvelope | null) ?? null);
  }

  if (!payload || !('data' in payload)) {
    throw new ApiError(response.status, null, 'Malformed API response');
  }

  return payload as ApiEnvelope<T>;
}
