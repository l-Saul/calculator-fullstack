const PORTFOLIO_URL = 'https://luishsaul.com.br/en#contact'

/**
 * The author link opens in a new tab. rel="noopener noreferrer" keeps the
 * opened page from controlling this one. The aria-label starts with the
 * visible name and adds what the icon shows, so screen readers announce the
 * new tab too.
 */
export function SiteFooter() {
  return (
    <footer className="site-footer">
      <p className="footer-credit">
        Developed by{' '}
        <a
          className="footer-link"
          href={PORTFOLIO_URL}
          target="_blank"
          rel="noopener noreferrer"
          aria-label="Luis H. Saul (opens in a new tab)"
        >
          Luis H. Saul
          <ExternalLinkIcon />
        </a>
      </p>
      <p className="footer-note">Every result is calculated by the Go API and rounded to 15 significant digits.</p>
    </footer>
  )
}

function ExternalLinkIcon() {
  return (
    <svg className="footer-link-icon" viewBox="0 0 16 16" width="14" height="14" aria-hidden="true" focusable="false">
      <path
        d="M9 2.5h4.5V7M13.5 2.5 7 9M11.5 9.5v3a1 1 0 0 1-1 1h-7a1 1 0 0 1-1-1v-7a1 1 0 0 1 1-1h3"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.5"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </svg>
  )
}
