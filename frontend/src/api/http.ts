import type { ErrorEnvelope } from './types';

/**
 * The one error shape the UI deals with. `code` is the backend's stable code,
 * or one of the client-side codes NETWORK_ERROR, TIMEOUT and BAD_RESPONSE.
 * `status` is 0 when no HTTP response exists.
 */
export class ApiError extends Error {
  readonly code: string;
  readonly status: number;
  readonly position: number | undefined;

  constructor(code: string, message: string, status: number, position?: number) {
    super(message);
    this.name = 'ApiError';
    this.code = code;
    this.status = status;
    this.position = position;
  }
}

export interface RequestOptions {
  /** Aborting rejects with a DOMException named AbortError, never an ApiError. */
  signal?: AbortSignal;
}

export interface HttpClient {
  get<T>(path: string, options?: RequestOptions): Promise<T>;
  post<T>(path: string, body: unknown, options?: RequestOptions): Promise<T>;
}

export interface HttpClientOptions {
  baseUrl?: string;
  fetch?: typeof fetch;
  timeoutMs?: number;
}

export const DEFAULT_BASE_URL = '/api/v1';
export const DEFAULT_TIMEOUT_MS = 10_000;

function isErrorEnvelope(value: unknown): value is ErrorEnvelope {
  if (typeof value !== 'object' || value === null || !('error' in value)) return false;
  const error = value.error;
  return (
    typeof error === 'object' &&
    error !== null &&
    typeof (error as { code?: unknown }).code === 'string' &&
    typeof (error as { message?: unknown }).message === 'string'
  );
}

function abortError(): DOMException {
  return new DOMException('The request was aborted', 'AbortError');
}

/**
 * A small `fetch` wrapper: JSON in and out, a timeout, `AbortSignal` support,
 * and every failure mapped to ApiError.
 */
export function createHttpClient(options: HttpClientOptions = {}): HttpClient {
  const baseUrl = options.baseUrl ?? DEFAULT_BASE_URL;
  const timeoutMs = options.timeoutMs ?? DEFAULT_TIMEOUT_MS;

  async function request<T>(
    method: 'GET' | 'POST',
    path: string,
    body: unknown,
    { signal }: RequestOptions = {},
  ): Promise<T> {
    if (signal?.aborted) throw abortError();

    const controller = new AbortController();
    let timedOut = false;
    const timer = setTimeout(() => {
      timedOut = true;
      controller.abort();
    }, timeoutMs);
    const onCallerAbort = () => {
      controller.abort();
    };
    signal?.addEventListener('abort', onCallerAbort, { once: true });

    const init: RequestInit = {
      method,
      signal: controller.signal,
      headers: { Accept: 'application/json' },
    };
    if (method === 'POST') {
      init.headers = { Accept: 'application/json', 'Content-Type': 'application/json' };
      init.body = JSON.stringify(body);
    }

    try {
      let response: Response;
      let text: string;
      try {
        // `options.fetch` is read at call time so tests can swap it in.
        response = await (options.fetch ?? globalThis.fetch)(baseUrl + path, init);
        text = await response.text();
      } catch (cause) {
        if (timedOut) {
          throw new ApiError('TIMEOUT', 'The calculator service took too long to respond', 0);
        }
        if (signal?.aborted || (cause instanceof DOMException && cause.name === 'AbortError')) {
          throw abortError();
        }
        throw new ApiError('NETWORK_ERROR', 'Cannot reach the calculator service', 0);
      }

      let payload: unknown;
      try {
        payload = JSON.parse(text);
      } catch {
        payload = undefined;
      }

      if (!response.ok) {
        if (isErrorEnvelope(payload)) {
          const { code, message, position } = payload.error;
          throw new ApiError(code, message, response.status, position);
        }
        throw new ApiError(
          'BAD_RESPONSE',
          `The calculator service returned an unexpected response (${String(response.status)})`,
          response.status,
        );
      }
      if (payload === undefined) {
        throw new ApiError(
          'BAD_RESPONSE',
          'The calculator service returned an unreadable response',
          response.status,
        );
      }
      return payload as T;
    } finally {
      clearTimeout(timer);
      signal?.removeEventListener('abort', onCallerAbort);
    }
  }

  return {
    get: (path, opts) => request('GET', path, undefined, opts),
    post: (path, body, opts) => request('POST', path, body, opts),
  };
}
