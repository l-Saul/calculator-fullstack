import { useRef } from 'react'
import { acceptEdit, toggleSign } from '../lib/numberText'

interface NumberFieldProps {
  id: string
  label: string
  value: string
  error?: string
  onChange: (value: string) => void
}

/**
 * A text input instead of type="number", which hides partial values such as
 * "1e" from the code. inputmode="decimal" opens the number pad on phones, and
 * every edit goes through acceptEdit, so the field only holds text that can
 * become a number. The sign key is for number pads without a minus key. It
 * stays out of the tab order, since keyboards have a minus key, and keeps the
 * focus on the input, so the phone keyboard stays open.
 */
export function NumberField({ id, label, value, error, onChange }: NumberFieldProps) {
  const errorId = `${id}-error`
  const input = useRef<HTMLInputElement>(null)

  const changeValue = (next: string) => {
    if (next !== value) {
      onChange(next)
    }
  }

  const flipSign = () => {
    changeValue(toggleSign(value))
    input.current?.focus()
  }

  return (
    <div className="field">
      <label htmlFor={id}>{label}</label>
      <div className="field-control">
        <button
          type="button"
          className="sign-key"
          tabIndex={-1}
          aria-label={`Change the sign of ${label}`}
          onMouseDown={(event) => event.preventDefault()}
          onClick={flipSign}
        >
          ±
        </button>
        <input
          ref={input}
          id={id}
          type="text"
          inputMode="decimal"
          autoComplete="off"
          spellCheck={false}
          value={value}
          aria-invalid={error !== undefined}
          aria-describedby={error === undefined ? undefined : errorId}
          onChange={(event) => changeValue(acceptEdit(value, event.target.value))}
        />
      </div>
      {error !== undefined && (
        <p id={errorId} className="field-error">
          {error}
        </p>
      )}
    </div>
  )
}
