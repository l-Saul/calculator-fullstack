import type { CSSProperties } from 'react'
import type { Outcome } from '../hooks/useCalculator'

interface ResultDisplayProps {
  outcome: Outcome
}

/**
 * Counts the characters of a result that take space on the display. The
 * seven-segment font draws the decimal point inside the previous digit, so
 * it is not counted. The stylesheet uses the count to shrink long results.
 */
function displayLength(result: number): number {
  return String(result).replace('.', '').length
}

/**
 * The output element stays mounted as a live region, so screen readers
 * announce each new result, and errors use role="alert" to be announced
 * right away. The key gives every new result a fresh element, which plays
 * the entrance animation again.
 */
export function ResultDisplay({ outcome }: ResultDisplayProps) {
  if (outcome.status === 'failure') {
    return (
      <p role="alert" className="result-error">
        {outcome.message}
      </p>
    )
  }

  return (
    <output className="result">
      {outcome.status === 'success' && (
        <span key={`${outcome.expression}=${outcome.result}`} className="result-content">
          <span className="result-expression">{outcome.expression} =</span>{' '}
          <span className="result-value" style={{ '--result-length': displayLength(outcome.result) } as CSSProperties}>
            {outcome.result}
          </span>
        </span>
      )}
    </output>
  )
}
