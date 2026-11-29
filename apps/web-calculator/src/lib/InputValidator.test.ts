import { describe, expect, it } from 'vitest'
import { InputValidator } from './InputValidator'
import { findOperation } from './operations'

const validator = new InputValidator()
const add = findOperation('add')
const sqrt = findOperation('sqrt')

const INVALID_NUMBER = 'Enter a valid number, such as 12.5 or -3.'

describe('InputValidator', () => {
  it.each([
    ['an integer', '42', 42],
    ['a negative number', '-3', -3],
    ['a decimal', '12.5', 12.5],
    ['a leading dot', '.5', 0.5],
    ['a trailing dot', '5.', 5],
    ['an exponent', '2.5E-2', 0.025],
    ['an explicit plus sign', '+7', 7],
    ['surrounding spaces', '  8 ', 8],
  ])('accepts %s', (_, raw, expected) => {
    expect(validator.validate(add, { a: raw, b: '1' })).toEqual({ valid: true, operands: { a: expected, b: 1 } })
  })

  it.each([
    ['an empty field', '', 'Enter a number.'],
    ['only spaces', '   ', 'Enter a number.'],
    ['letters', 'abc', INVALID_NUMBER],
    ['a comma as decimal separator', '1,5', INVALID_NUMBER],
    ['two dots', '1.2.3', INVALID_NUMBER],
    ['a lone minus sign', '-', INVALID_NUMBER],
    ['hexadecimal', '0x10', INVALID_NUMBER],
    ['Infinity', 'Infinity', INVALID_NUMBER],
    ['a number beyond the float64 range', '1e400', 'This number is too large.'],
  ])('rejects %s', (_, raw, message) => {
    expect(validator.validate(add, { a: raw, b: '1' })).toEqual({ valid: false, errors: { a: message } })
  })

  it('reports every invalid field at once', () => {
    expect(validator.validate(add, { a: '', b: 'x' })).toEqual({
      valid: false,
      errors: { a: 'Enter a number.', b: INVALID_NUMBER },
    })
  })

  it('checks and sends only the first field for the square root', () => {
    expect(validator.validate(sqrt, { a: '16', b: 'not used' })).toEqual({ valid: true, operands: { a: 16 } })
    expect(validator.validate(sqrt, { a: '', b: '9' })).toEqual({ valid: false, errors: { a: 'Enter a number.' } })
  })
})
