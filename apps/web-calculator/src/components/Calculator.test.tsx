import { act, fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { ApiError } from '../api/ApiError'
import type { CalculationService } from '../api/CalculatorClient'
import { Deferred } from '../test/responses'
import { Calculator } from './Calculator'

function renderCalculator(answer: (operands: unknown) => Promise<number> = () => Promise.resolve(0)) {
  const calculate = vi.fn<CalculationService['calculate']>((_operation, operands) => answer(operands))
  const user = userEvent.setup()
  render(<Calculator service={{ calculate }} />)
  return { calculate, user }
}

async function expectResult(text: string) {
  await waitFor(() => expect(screen.getByRole('status')).toHaveTextContent(text))
}

describe('Calculator', () => {
  it('sends the chosen operation to the service and shows the answer', async () => {
    const { calculate, user } = renderCalculator(() => Promise.resolve(2.5))

    await user.click(screen.getByRole('radio', { name: 'Divide' }))
    await user.type(screen.getByLabelText('Dividend'), '10')
    await user.type(screen.getByLabelText('Divisor'), '4')
    await user.click(screen.getByRole('button', { name: 'Calculate' }))

    await expectResult('10 ÷ 4 = 2.5')
    expect(calculate).toHaveBeenCalledWith('divide', { a: 10, b: 4 }, expect.any(AbortSignal))
  })

  it('shows the answer of the service as it is, without computing anything itself', async () => {
    const { user } = renderCalculator(() => Promise.resolve(42))

    await user.type(screen.getByLabelText('First number'), '2')
    await user.type(screen.getByLabelText('Second number'), '2')
    await user.click(screen.getByRole('button', { name: 'Calculate' }))

    await expectResult('2 + 2 = 42')
  })

  it('sizes the result by the characters that take space on the seven-segment display', async () => {
    const { user } = renderCalculator(() => Promise.resolve(-3.14))

    await user.type(screen.getByLabelText('First number'), '1')
    await user.type(screen.getByLabelText('Second number'), '1')
    await user.click(screen.getByRole('button', { name: 'Calculate' }))

    await expectResult('1 + 1 = -3.14')
    expect(screen.getByText('-3.14').style.getPropertyValue('--result-length')).toBe('4')
  })

  it('asks for a single number for the square root and sends only that number', async () => {
    const { calculate, user } = renderCalculator(() => Promise.resolve(4))

    await user.click(screen.getByRole('radio', { name: 'Square root' }))

    expect(screen.getAllByRole('textbox')).toHaveLength(1)
    await user.type(screen.getByLabelText('Number'), '16')
    await user.click(screen.getByRole('button', { name: 'Calculate' }))
    await expectResult('√16 = 4')
    expect(calculate).toHaveBeenCalledWith('sqrt', { a: 16 }, expect.any(AbortSignal))
  })

  it('submits with the Enter key', async () => {
    const { calculate, user } = renderCalculator(() => Promise.resolve(5))

    await user.type(screen.getByLabelText('First number'), '2')
    await user.type(screen.getByLabelText('Second number'), '3{Enter}')

    await expectResult('2 + 3 = 5')
    expect(calculate).toHaveBeenCalledOnce()
  })

  it('handles the submit itself instead of reloading the page', () => {
    renderCalculator()

    const submitWasNotCancelled = fireEvent.submit(screen.getByRole('form', { name: 'Calculator' }))

    expect(submitWasNotCancelled).toBe(false)
  })

  it('shows a message next to each invalid field and sends nothing', async () => {
    const { calculate, user } = renderCalculator()

    await user.type(screen.getByLabelText('First number'), '1e')
    await user.click(screen.getByRole('button', { name: 'Calculate' }))

    const first = screen.getByLabelText('First number')
    expect(first).toHaveAttribute('aria-invalid', 'true')
    expect(first).toHaveAccessibleDescription('Enter a valid number, such as 12.5 or -3.')
    expect(screen.getByLabelText('Second number')).toHaveAccessibleDescription('Enter a number.')
    expect(calculate).not.toHaveBeenCalled()
  })

  it('keeps letters and other symbols out of the fields and opens the number pad on phones', async () => {
    const { user } = renderCalculator()
    const first = screen.getByLabelText('First number')

    await user.type(first, '12a,5.x')

    expect(first).toHaveValue('12.5')
    expect(first).toHaveAttribute('inputmode', 'decimal')
  })

  it('flips the sign with the sign key and keeps the focus on the field', async () => {
    const { user } = renderCalculator()
    const first = screen.getByLabelText('First number')
    const signKey = screen.getByRole('button', { name: 'Change the sign of First number' })

    await user.type(first, '3')
    await user.click(signKey)
    expect(first).toHaveValue('-3')
    expect(first).toHaveFocus()

    await user.click(signKey)
    expect(first).toHaveValue('3')
  })

  it('clears the message of a field when the user edits it', async () => {
    const { user } = renderCalculator()

    await user.click(screen.getByRole('button', { name: 'Calculate' }))
    await user.type(screen.getByLabelText('First number'), '1')

    expect(screen.getByLabelText('First number')).not.toHaveAccessibleDescription()
    expect(screen.getByLabelText('Second number')).toHaveAccessibleDescription('Enter a number.')
  })

  it('shows a readable message when the API rejects the calculation', async () => {
    const { user } = renderCalculator(() => Promise.reject(new ApiError('division_by_zero', 422, 'division by zero is not allowed')))

    await user.click(screen.getByRole('radio', { name: 'Divide' }))
    await user.type(screen.getByLabelText('Dividend'), '1')
    await user.type(screen.getByLabelText('Divisor'), '0')
    await user.click(screen.getByRole('button', { name: 'Calculate' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('Cannot divide by zero.')
  })

  it('disables the button while it waits for the answer', async () => {
    const answer = new Deferred<number>()
    const { user } = renderCalculator(() => answer.promise)

    await user.type(screen.getByLabelText('First number'), '1')
    await user.type(screen.getByLabelText('Second number'), '1')
    await user.click(screen.getByRole('button', { name: 'Calculate' }))

    expect(screen.getByRole('button', { name: 'Calculating...' })).toBeDisabled()
    answer.resolve(2)
    expect(await screen.findByRole('button', { name: 'Calculate' })).toBeEnabled()
  })

  it('clears the answer when a number changes', async () => {
    const { user } = renderCalculator(() => Promise.resolve(3))

    await user.type(screen.getByLabelText('First number'), '1')
    await user.type(screen.getByLabelText('Second number'), '2')
    await user.click(screen.getByRole('button', { name: 'Calculate' }))
    await expectResult('1 + 2 = 3')
    await user.type(screen.getByLabelText('Second number'), '0')

    expect(screen.getByRole('status')).toBeEmptyDOMElement()
  })

  it('ignores an answer that arrives after the numbers changed', async () => {
    const lateAnswer = new Deferred<number>()
    const { calculate, user } = renderCalculator(() => lateAnswer.promise)

    await user.type(screen.getByLabelText('First number'), '1')
    await user.type(screen.getByLabelText('Second number'), '2')
    await user.click(screen.getByRole('button', { name: 'Calculate' }))
    await user.type(screen.getByLabelText('Second number'), '0')
    await act(async () => {
      lateAnswer.resolve(3)
      await lateAnswer.promise
    })

    expect(calculate.mock.calls[0][2]?.aborted).toBe(true)
    expect(screen.getByRole('status')).toBeEmptyDOMElement()
  })
})
