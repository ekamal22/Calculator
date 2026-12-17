import { describe, expect, it, vi } from 'vitest';
import { ApiError, createHttpClient } from './http';

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

describe('createHttpClient', () => {
  it('posts JSON to the base URL and returns the parsed body', async () => {
    const fetchFake = vi.fn(() => Promise.resolve(json({ ok: 1 })));
    const client = createHttpClient({ fetch: fetchFake as unknown as typeof fetch });
    await expect(client.post('/evaluate', { expression: '1' })).resolves.toEqual({ ok: 1 });
    const [url, init] = fetchFake.mock.calls[0] as unknown as [string, RequestInit];
    expect(url).toBe('/api/v1/evaluate');
    expect(init.method).toBe('POST');
    expect(init.body).toBe('{"expression":"1"}');
    expect(init.headers).toMatchObject({ 'Content-Type': 'application/json' });
  });

  it('gets without a body', async () => {
    const fetchFake = vi.fn(() => Promise.resolve(json({ status: 'ok' })));
    const client = createHttpClient({ fetch: fetchFake as unknown as typeof fetch, baseUrl: '/x' });
    await expect(client.get('/health')).resolves.toEqual({ status: 'ok' });
    const [url, init] = fetchFake.mock.calls[0] as unknown as [string, RequestInit];
    expect(url).toBe('/x/health');
    expect(init.body).toBeUndefined();
  });

  it('maps an error envelope to ApiError with code, message and position', async () => {
    const client = createHttpClient({
      fetch: () =>
        Promise.resolve(
          json({ error: { code: 'SYNTAX_ERROR', message: 'Bad', position: 3 } }, 400),
        ),
    });
    const error = await client.post('/evaluate', {}).catch((e: unknown) => e);
    expect(error).toBeInstanceOf(ApiError);
    expect(error).toMatchObject({ code: 'SYNTAX_ERROR', message: 'Bad', position: 3, status: 400 });
  });

  it('reports a non-JSON error response as BAD_RESPONSE', async () => {
    const client = createHttpClient({
      fetch: () => Promise.resolve(new Response('<html>', { status: 502 })),
    });
    await expect(client.get('/x')).rejects.toMatchObject({ code: 'BAD_RESPONSE', status: 502 });
  });

  it('reports an unreadable success body as BAD_RESPONSE', async () => {
    const client = createHttpClient({
      fetch: () => Promise.resolve(new Response('nope', { status: 200 })),
    });
    await expect(client.get('/x')).rejects.toMatchObject({ code: 'BAD_RESPONSE' });
  });

  it('reports a failed fetch as NETWORK_ERROR', async () => {
    const client = createHttpClient({
      fetch: () => Promise.reject(new TypeError('x')),
    });
    await expect(client.get('/x')).rejects.toMatchObject({ code: 'NETWORK_ERROR', status: 0 });
  });

  it('times out with TIMEOUT', async () => {
    vi.useFakeTimers();
    try {
      const client = createHttpClient({
        timeoutMs: 50,
        fetch: ((_url: string, init: RequestInit) =>
          new Promise((_resolve, reject) => {
            init.signal?.addEventListener('abort', () => {
              reject(new DOMException('aborted', 'AbortError'));
            });
          })) as unknown as typeof fetch,
      });
      const pending = client.get('/slow').catch((e: unknown) => e);
      await vi.advanceTimersByTimeAsync(60);
      await expect(pending).resolves.toMatchObject({ code: 'TIMEOUT' });
    } finally {
      vi.useRealTimers();
    }
  });

  it('rejects with an AbortError, not an ApiError, when the caller aborts', async () => {
    const controller = new AbortController();
    const client = createHttpClient({
      fetch: ((_url: string, init: RequestInit) =>
        new Promise((_resolve, reject) => {
          init.signal?.addEventListener('abort', () => {
            reject(new DOMException('aborted', 'AbortError'));
          });
        })) as unknown as typeof fetch,
    });
    const pending = client.get('/x', { signal: controller.signal }).catch((e: unknown) => e);
    controller.abort();
    const error = await pending;
    expect(error).toBeInstanceOf(DOMException);
    expect(error).toMatchObject({ name: 'AbortError' });
  });

  it('does not call fetch when the signal is already aborted', async () => {
    const fetchFake = vi.fn();
    const client = createHttpClient({ fetch: fetchFake as unknown as typeof fetch });
    const controller = new AbortController();
    controller.abort();
    await expect(client.get('/x', { signal: controller.signal })).rejects.toMatchObject({
      name: 'AbortError',
    });
    expect(fetchFake).not.toHaveBeenCalled();
  });
});
