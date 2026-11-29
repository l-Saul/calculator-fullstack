export type OperationName = 'add' | 'subtract' | 'multiply' | 'divide' | 'power' | 'sqrt' | 'percentage'

export interface Operands {
  a: number
  b?: number
}

/**
 * Describes an operation for the screen: its name in the API, how it is
 * labeled, which fields it needs and how a finished calculation is written.
 * The math itself always runs in the API.
 */
export class CalculatorOperation {
  readonly name: OperationName
  readonly label: string
  readonly symbol: string
  readonly fields: readonly string[]

  constructor(name: OperationName, label: string, symbol: string, fields: readonly string[]) {
    this.name = name
    this.label = label
    this.symbol = symbol
    this.fields = fields
  }

  get arity(): 1 | 2 {
    return this.fields.length === 1 ? 1 : 2
  }

  expression(operands: Operands): string {
    return `${operands.a} ${this.symbol} ${operands.b}`
  }
}

/** An operation on one number, written with its symbol first, as in √16. */
class PrefixOperation extends CalculatorOperation {
  override expression(operands: Operands): string {
    return `${this.symbol}${operands.a}`
  }
}

/** Written as "20% of 150", the way people read a percentage. */
class PercentageOperation extends CalculatorOperation {
  override expression(operands: Operands): string {
    return `${operands.a}% of ${operands.b}`
  }
}

export const OPERATIONS: readonly CalculatorOperation[] = [
  new CalculatorOperation('add', 'Add', '+', ['First number', 'Second number']),
  new CalculatorOperation('subtract', 'Subtract', '−', ['First number', 'Second number']),
  new CalculatorOperation('multiply', 'Multiply', '×', ['First number', 'Second number']),
  new CalculatorOperation('divide', 'Divide', '÷', ['Dividend', 'Divisor']),
  new CalculatorOperation('power', 'Power', '^', ['Base', 'Exponent']),
  new PrefixOperation('sqrt', 'Square root', '√', ['Number']),
  new PercentageOperation('percentage', 'Percentage', '%', ['Percent', 'Of the number']),
]

export function findOperation(name: OperationName): CalculatorOperation {
  const operation = OPERATIONS.find((candidate) => candidate.name === name)
  if (operation === undefined) {
    throw new Error(`Unknown operation: ${name}`)
  }
  return operation
}
