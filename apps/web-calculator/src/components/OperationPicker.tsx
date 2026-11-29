import { OPERATIONS, type OperationName } from '../lib/operations'

interface OperationPickerProps {
  selected: OperationName
  onSelect: (name: OperationName) => void
}

/**
 * Radio buttons styled as chips. The native input stays in the page,
 * hidden only visually, so the keyboard and screen readers keep working.
 */
export function OperationPicker({ selected, onSelect }: OperationPickerProps) {
  return (
    <fieldset className="operations">
      <legend>Operation</legend>
      <div className="operations-grid">
        {OPERATIONS.map((operation) => (
          <label key={operation.name} className="chip">
            <input
              className="chip-input"
              type="radio"
              name="operation"
              value={operation.name}
              checked={operation.name === selected}
              onChange={() => onSelect(operation.name)}
            />
            <span className="chip-symbol" aria-hidden="true">
              {operation.symbol}
            </span>
            <span>{operation.label}</span>
          </label>
        ))}
      </div>
    </fieldset>
  )
}
