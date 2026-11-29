import { ApiError } from '../api/ApiError'

const SERVICE_UNAVAILABLE = 'The calculator service is not available. Try again in a moment.'

const MESSAGES = new Map<string, string>([
  ['division_by_zero', 'Division by zero is not allowed.'],
  ['not_a_real_number', 'The result is not a real number.'],
  ['result_out_of_range', 'The result is too large to show.'],
  ['network_error', SERVICE_UNAVAILABLE],
  ['unexpected_response', SERVICE_UNAVAILABLE],
])

/**
 * Picks the text shown for a failed calculation. Known codes get a written
 * message, and other API errors keep the message the API sent, which
 * already names the field to fix.
 */
export function messageFor(error: unknown): string {
  if (error instanceof ApiError) {
    return MESSAGES.get(error.code) ?? error.message
  }
  return 'Something went wrong. Try again.'
}
