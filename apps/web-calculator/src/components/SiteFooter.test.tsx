import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { SiteFooter } from './SiteFooter'

describe('SiteFooter', () => {
  it('links the author to the portfolio in a new tab that cannot control this page', () => {
    render(<SiteFooter />)

    const link = screen.getByRole('link', { name: 'Luis H. Saul (opens in a new tab)' })

    expect(link).toHaveAttribute('href', 'https://luishsaul.com.br/en#contact')
    expect(link).toHaveAttribute('target', '_blank')
    expect(link.getAttribute('rel')?.split(' ')).toEqual(expect.arrayContaining(['noopener', 'noreferrer']))
  })
})
