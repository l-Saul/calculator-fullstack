import { describe, expect, it, vi } from 'vitest'
import { jsonResponse } from '../test/responses'
import { CalculatorClient } from './CalculatorClient'

function answeringFetch(response: Response) {
  return vi.fn((_url: string, _init: RequestInit) => Promise.resolve(response))
}

function failingFetch(failure: unknown) {
  return vi.fn((_url: string, _init: RequestInit) => Promise.reject(failure))
}

describe('CalculatorClient', () => {
  it('posts the operands as JSON to the route of the operation', async () => {
    const fetcher = answeringFetch(jsonResponse(200, { operation: 'divide', result: 2.5 }))

    const result = await new CalculatorClient('/api/v1', fetcher).calculate('divide', { a: 10, b: 4 })

    expect(result).toBe(2.5)
    expect(fetcher).toHaveBeenCalledWith('/api/v1/divide', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: '{"a":10,"b":4}',
      signal: undefined,
    })
  })

  it('sends only a for the square root', async () => {
    const fetcher = answeringFetch(jsonResponse(200, { operation: 'sqrt', result: 4 }))

    await new CalculatorClient('/api/v1', fetcher).calculate('sqrt', { a: 16 })

    expect(fetcher.mock.calls[0][1].body).toBe('{"a":16}')
  })

  it('turns an API error into an ApiError with its code, status and message', async () => {
    const fetcher = answeringFetch(jsonResponse(422, { error: { code: 'division_by_zero', message: 'division by zero is not allowed' } }))

    await expect(new CalculatorClient('/api/v1', fetcher).calculate('divide', { a: 1, b: 0 })).rejects.toMatchObject({
      name: 'ApiError',
      code: 'division_by_zero',
      status: 422,
      message: 'division by zero is not allowed',
    })
  })

  it('reports network_error when the API cannot be reached', async () => {
    const fetcher = failingFetch(new TypeError('Failed to fetch'))

    await expect(new CalculatorClient('/api/v1', fetcher).calculate('add', { a: 1, b: 2 })).rejects.toMatchObject({ code: 'network_error' })
  })

  it('reports unexpected_response when a proxy answers with an HTML error page', async () => {
    const fetcher = answeringFetch(new Response('<html>502 Bad Gateway</html>', { status: 502 }))

    await expect(new CalculatorClient('/api/v1', fetcher).calculate('add', { a: 1, b: 2 })).rejects.toMatchObject({
      code: 'unexpected_response',
      status: 502,
    })
  })

  it('reports unexpected_response when a success has no numeric result', async () => {
    const fetcher = answeringFetch(jsonResponse(200, { operation: 'add', result: '3' }))

    await expect(new CalculatorClient('/api/v1', fetcher).calculate('add', { a: 1, b: 2 })).rejects.toMatchObject({ code: 'unexpected_response' })
  })

  it('lets a cancelled request end as a cancellation, not as a network error', async () => {
    const request = new AbortController()
    request.abort()
    const cancellation = new DOMException('The operation was aborted.', 'AbortError')
    const fetcher = failingFetch(cancellation)

    await expect(new CalculatorClient('/api/v1', fetcher).calculate('add', { a: 1, b: 2 }, request.signal)).rejects.toBe(cancellation)
  })
})
