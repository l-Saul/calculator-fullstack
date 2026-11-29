/**
 * A failed calculation. code is one of the API error codes, or one the web
 * app adds itself: network_error when the API cannot be reached and
 * unexpected_response when its answer cannot be read.
 */
export class ApiError extends Error {
  readonly code: string
  readonly status: number

  constructor(code: string, status: number, message: string) {
    super(message)
    this.name = 'ApiError'
    this.code = code
    this.status = status
  }
}
