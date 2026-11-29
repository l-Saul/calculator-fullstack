import { useEffect, useRef, useState } from 'react'
import type { CalculationService } from '../api/CalculatorClient'
import { messageFor } from '../lib/errorMessages'
import { InputValidator, type FieldErrors, type FieldName, type Inputs } from '../lib/InputValidator'
import { findOperation, type OperationName } from '../lib/operations'

export type Outcome =
  | { status: 'idle' }
  | { status: 'loading' }
  | { status: 'success'; expression: string; result: number }
  | { status: 'failure'; message: string }

const validator = new InputValidator()

/**
 * Holds the state of the calculator screen. Any change to the operation or
 * to a field cancels the request in flight and clears the last answer, so
 * the screen never shows a result for numbers that are no longer there.
 */
export function useCalculator(service: CalculationService) {
  const [operationName, setOperationName] = useState<OperationName>('add')
  const [inputs, setInputs] = useState<Inputs>({ a: '', b: '' })
  const [fieldErrors, setFieldErrors] = useState<FieldErrors>({})
  const [outcome, setOutcome] = useState<Outcome>({ status: 'idle' })
  const pendingRequest = useRef<AbortController | null>(null)

  const operation = findOperation(operationName)

  useEffect(() => () => pendingRequest.current?.abort(), [])

  function cancelPendingRequest() {
    pendingRequest.current?.abort()
    pendingRequest.current = null
  }

  function selectOperation(name: OperationName) {
    cancelPendingRequest()
    setOperationName(name)
    setFieldErrors({})
    setOutcome({ status: 'idle' })
  }

  function changeInput(field: FieldName, value: string) {
    cancelPendingRequest()
    setInputs((current) => ({ ...current, [field]: value }))
    setFieldErrors((current) => ({ ...current, [field]: undefined }))
    setOutcome({ status: 'idle' })
  }

  async function calculate() {
    const validation = validator.validate(operation, inputs)
    if (!validation.valid) {
      setFieldErrors(validation.errors)
      return
    }

    cancelPendingRequest()
    const request = new AbortController()
    pendingRequest.current = request
    setOutcome({ status: 'loading' })

    try {
      const result = await service.calculate(operation.name, validation.operands, request.signal)
      if (!request.signal.aborted) {
        setOutcome({ status: 'success', expression: operation.expression(validation.operands), result })
      }
    } catch (error) {
      if (!request.signal.aborted) {
        setOutcome({ status: 'failure', message: messageFor(error) })
      }
    }
  }

  return { operation, inputs, fieldErrors, outcome, selectOperation, changeInput, calculate }
}
