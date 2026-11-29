import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import App from './App'
import { jsonResponse } from './test/responses'

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('App', () => {
  it('sends calculations to the API through fetch on a relative path', async () => {
    const fetchMock = vi.fn(() => Promise.resolve(jsonResponse(200, { operation: 'add', result: 5 })))
    vi.stubGlobal('fetch', fetchMock)
    const user = userEvent.setup()
    render(<App />)

    await user.type(screen.getByLabelText('First number'), '2')
    await user.type(screen.getByLabelText('Second number'), '3')
    await user.click(screen.getByRole('button', { name: 'Calculate' }))

    await waitFor(() => expect(screen.getByRole('status')).toHaveTextContent('2 + 3 = 5'))
    expect(fetchMock).toHaveBeenCalledWith('/api/v1/add', expect.objectContaining({ method: 'POST' }))
  })
})
