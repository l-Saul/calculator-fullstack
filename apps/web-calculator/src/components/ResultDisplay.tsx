import type { Outcome } from '../hooks/useCalculator'

interface ResultDisplayProps {
  outcome: Outcome
}

/**
 * The output element is a live region, so screen readers announce each new
 * result. Errors use role="alert" to be announced right away.
 */
export function ResultDisplay({ outcome }: ResultDisplayProps) {
  if (outcome.status === 'failure') {
    return (
      <p role="alert" className="result result-error">
        {outcome.message}
      </p>
    )
  }

  return <output className="result">{outcome.status === 'success' ? `${outcome.expression} = ${outcome.result}` : ''}</output>
}
