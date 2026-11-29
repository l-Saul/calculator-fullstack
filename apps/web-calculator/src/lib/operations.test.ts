import { describe, expect, it } from 'vitest'
import { findOperation } from './operations'

describe('CalculatorOperation.expression', () => {
  it.each([
    ['add', { a: 2, b: 3 }, '2 + 3'],
    ['subtract', { a: 5, b: -2 }, '5 − -2'],
    ['divide', { a: 10, b: 4 }, '10 ÷ 4'],
    ['power', { a: 2, b: 10 }, '2 ^ 10'],
    ['sqrt', { a: 16 }, '√16'],
    ['percentage', { a: 20, b: 150 }, '20% of 150'],
  ] as const)('writes %s as "%s"', (name, operands, expected) => {
    expect(findOperation(name).expression(operands)).toBe(expected)
  })
})
