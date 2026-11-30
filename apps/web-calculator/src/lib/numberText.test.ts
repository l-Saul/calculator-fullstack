import { describe, expect, it } from 'vitest'
import { acceptEdit, toggleSign } from './numberText'

describe('acceptEdit', () => {
  it.each([
    ['a digit', '', '7', '7'],
    ['a decimal', '12', '12.5', '12.5'],
    ['a leading point', '', '.', '.'],
    ['a sign at the start', '', '-', '-'],
    ['an exponent after a digit', '1', '1e', '1e'],
    ['a signed exponent', '1e', '1e-5', '1e-5'],
    ['a comma, as a decimal point', '12', '12,', '12.'],
    ['a pasted number with spaces', '', ' 1 000 ', '1000'],
    ['an empty field', '12', '', ''],
  ])('keeps %s', (_, previous, edited, expected) => {
    expect(acceptEdit(previous, edited)).toBe(expected)
  })

  it.each([
    ['a letter', '12', '12a'],
    ['a second decimal point', '1.5', '1.5.'],
    ['a sign after a digit', '3', '3-'],
    ['two signs', '-', '--'],
    ['an exponent with no digit before it', '', 'e'],
    ['a decimal point in the exponent', '1e5', '1e5.'],
    ['a math symbol', '2', '2*'],
    ['a pasted word', '', 'Infinity'],
  ])('ignores %s and keeps the previous text', (_, previous, edited) => {
    expect(acceptEdit(previous, edited)).toBe(previous)
  })
})

describe('toggleSign', () => {
  it.each([
    ['', '-'],
    ['12.5', '-12.5'],
    ['-12.5', '12.5'],
    ['+3', '-3'],
  ])('turns "%s" into "%s"', (text, expected) => {
    expect(toggleSign(text)).toBe(expected)
  })
})
