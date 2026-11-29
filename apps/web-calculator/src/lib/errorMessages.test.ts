import { describe, expect, it } from 'vitest'
import { ApiError } from '../api/ApiError'
import { messageFor } from './errorMessages'

const UNAVAILABLE = 'The calculator service is not available. Try again in a moment.'

describe('messageFor', () => {
  it.each([
    ['division_by_zero', 'Division by zero is not allowed.'],
    ['not_a_real_number', 'The result is not a real number.'],
    ['result_out_of_range', 'The result is too large to show.'],
    ['network_error', UNAVAILABLE],
    ['unexpected_response', UNAVAILABLE],
  ])('writes its own message for %s', (code, message) => {
    expect(messageFor(new ApiError(code, 422, 'text from the API'))).toBe(message)
  })

  it('keeps the API message for other codes, since it names the field to fix', () => {
    expect(messageFor(new ApiError('invalid_input', 400, 'field "a" must be a valid number'))).toBe('field "a" must be a valid number')
  })

  it('uses a generic message for errors that do not come from the API', () => {
    expect(messageFor(new Error('internal details'))).toBe('Something went wrong. Try again.')
  })
})
