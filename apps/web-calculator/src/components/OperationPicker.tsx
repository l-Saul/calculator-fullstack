import { OPERATIONS, type OperationName } from '../lib/operations'

interface OperationPickerProps {
  selected: OperationName
  onSelect: (name: OperationName) => void
}

/** Radio buttons, so the choice works with the keyboard and screen readers. */
export function OperationPicker({ selected, onSelect }: OperationPickerProps) {
  return (
    <fieldset className="operations">
      <legend>Operation</legend>
      {OPERATIONS.map((operation) => (
        <label key={operation.name} className="operation">
          <input
            type="radio"
            name="operation"
            value={operation.name}
            checked={operation.name === selected}
            onChange={() => onSelect(operation.name)}
          />
          <span className="operation-symbol" aria-hidden="true">
            {operation.symbol}
          </span>
          <span>{operation.label}</span>
        </label>
      ))}
    </fieldset>
  )
}
