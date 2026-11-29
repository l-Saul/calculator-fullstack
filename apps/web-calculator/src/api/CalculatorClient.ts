import type { OperationName, Operands } from '../lib/operations'
import { ApiError } from './ApiError'

/** What the screen needs to run a calculation. Tests pass a fake in its place. */
export interface CalculationService {
  calculate(operation: OperationName, operands: Operands, signal?: AbortSignal): Promise<number>
}

type Fetcher = (url: string, init: RequestInit) => Promise<Response>

/**
 * Calls the calculator API. The base path is relative, so the same build
 * works behind the Vite proxy in development and behind nginx in Docker.
 * The default fetcher looks up fetch on every call, which keeps it bound to
 * the window and lets tests replace the global fetch.
 */
export class CalculatorClient implements CalculationService {
  private readonly basePath: string
  private readonly fetcher: Fetcher

  constructor(basePath = '/api/v1', fetcher: Fetcher = (url, init) => fetch(url, init)) {
    this.basePath = basePath
    this.fetcher = fetcher
  }

  async calculate(operation: OperationName, operands: Operands, signal?: AbortSignal): Promise<number> {
    const response = await this.send(operation, operands, signal)
    const body = await readJson(response)

    if (!response.ok) {
      throw isErrorBody(body) ? new ApiError(body.error.code, response.status, body.error.message) : unexpectedResponse(response.status)
    }
    if (!isResultBody(body)) {
      throw unexpectedResponse(response.status)
    }
    return body.result
  }

  /**
   * Turns a failed connection into network_error, but lets a cancelled
   * request through unchanged, so callers can tell the two apart.
   */
  private async send(operation: OperationName, operands: Operands, signal?: AbortSignal): Promise<Response> {
    try {
      return await this.fetcher(`${this.basePath}/${operation}`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(operands),
        signal,
      })
    } catch (error) {
      if (signal?.aborted) {
        throw error
      }
      throw new ApiError('network_error', 0, 'The calculator service could not be reached.')
    }
  }
}

/** A proxy answering for an API that is down sends HTML, so a body that is not JSON reads as undefined. */
async function readJson(response: Response): Promise<unknown> {
  try {
    return await response.json()
  } catch {
    return undefined
  }
}

function unexpectedResponse(status: number): ApiError {
  return new ApiError('unexpected_response', status, 'The calculator service sent an answer that could not be read.')
}

function isResultBody(body: unknown): body is { result: number } {
  return typeof body === 'object' && body !== null && 'result' in body && typeof body.result === 'number'
}

function isErrorBody(body: unknown): body is { error: { code: string; message: string } } {
  if (typeof body !== 'object' || body === null || !('error' in body)) {
    return false
  }
  const { error } = body
  return typeof error === 'object' && error !== null && 'code' in error && typeof error.code === 'string' && 'message' in error && typeof error.message === 'string'
}
