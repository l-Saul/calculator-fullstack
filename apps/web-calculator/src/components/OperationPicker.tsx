import { OPERATIONS, type OperationName } from '../lib/operations'

interface OperationPickerProps {
  selected: OperationName
  onSelect: (name: OperationName) => void
}

/**
 * Radio buttons styled as calculator keys. The native input stays in the
 * page, hidden only visually, so the keyboard and screen readers keep
 * working, and the legend names the group for screen readers only.
 */
export function OperationPicker({ selected, onSelect }: OperationPickerProps) {
  return (
    <fieldset className="keypad">
      <legend className="visually-hidden">Operation</legend>
      <div className="keypad-grid">
        {OPERATIONS.map((operation) => (
          <label key={operation.name} className="key">
            <input
              className="key-input"
              type="radio"
              name="operation"
              value={operation.name}
              checked={operation.name === selected}
              onChange={() => onSelect(operation.name)}
            />
            <span className="key-symbol" aria-hidden="true">
              {operation.symbol}
            </span>
            <span className="key-label">{operation.label}</span>
          </label>
        ))}
      </div>
    </fieldset>
  )
}
