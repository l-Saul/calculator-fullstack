import type { CalculatorOperation, Operands } from './operations'

export type FieldName = 'a' | 'b'
export type Inputs = Record<FieldName, string>
export type FieldErrors = Partial<Record<FieldName, string>>

export type ValidationResult = { valid: true; operands: Operands } | { valid: false; errors: FieldErrors }

type ParsedField = { value: number; error?: never } | { value?: never; error: string }

/** Decimal numbers with an optional sign and exponent, such as -3, .5 or 1e3. */
const NUMBER_PATTERN = /^[+-]?(\d+\.?\d*|\.\d+)(e[+-]?\d+)?$/i

/**
 * Checks only that each field holds a number the API can read. Rules such
 * as division by zero stay in the API, so the web app never decides a
 * mathematical result on its own.
 */
export class InputValidator {
  validate(operation: CalculatorOperation, inputs: Inputs): ValidationResult {
    const a = this.parse(inputs.a)
    if (operation.arity === 1) {
      return a.error === undefined ? { valid: true, operands: { a: a.value } } : { valid: false, errors: { a: a.error } }
    }

    const b = this.parse(inputs.b)
    if (a.error === undefined && b.error === undefined) {
      return { valid: true, operands: { a: a.value, b: b.value } }
    }
    return { valid: false, errors: { a: a.error, b: b.error } }
  }

  private parse(raw: string): ParsedField {
    const text = raw.trim()
    if (text === '') {
      return { error: 'Enter a number.' }
    }
    if (!NUMBER_PATTERN.test(text)) {
      return { error: 'Enter a valid number, such as 12.5 or -3.' }
    }

    const value = Number(text)
    if (!Number.isFinite(value)) {
      return { error: 'This number is too large.' }
    }
    return { value }
  }
}
