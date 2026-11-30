import type { FormEvent } from 'react'
import type { CalculationService } from '../api/CalculatorClient'
import { useCalculator } from '../hooks/useCalculator'
import { NumberField } from './NumberField'
import { OperationPicker } from './OperationPicker'
import { ResultDisplay } from './ResultDisplay'

interface CalculatorProps {
  service: CalculationService
}

/**
 * noValidate turns off the browser's own form checks, so every message
 * comes from InputValidator and looks the same in every browser.
 */
export function Calculator({ service }: CalculatorProps) {
  const { operation, inputs, fieldErrors, outcome, selectOperation, changeInput, calculate } = useCalculator(service)
  const isCalculating = outcome.status === 'loading'

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    void calculate()
  }

  return (
    <form className="calculator" aria-labelledby="calculator-title" onSubmit={handleSubmit} noValidate>
      <h2 id="calculator-title" className="calculator-title">
        Calculator
      </h2>
      <div className="display">
        <ResultDisplay outcome={outcome} />
      </div>
      <div className="fields">
        <NumberField id="a" label={operation.fields[0]} value={inputs.a} error={fieldErrors.a} onChange={(value) => changeInput('a', value)} />
        {operation.arity === 2 && (
          <NumberField id="b" label={operation.fields[1]} value={inputs.b} error={fieldErrors.b} onChange={(value) => changeInput('b', value)} />
        )}
      </div>
      <OperationPicker selected={operation.name} onSelect={selectOperation} />
      <button type="submit" className="equals-key" disabled={isCalculating}>
        <span className="key-symbol" aria-hidden="true">
          =
        </span>
        <span className="key-label">{isCalculating ? 'Calculating...' : 'Calculate'}</span>
      </button>
    </form>
  )
}
