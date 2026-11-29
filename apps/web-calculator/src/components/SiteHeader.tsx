/** The logo is decorative next to the name, so it has an empty alt text. */
export function SiteHeader() {
  return (
    <header className="site-header">
      <div className="site-header-inner">
        <a className="brand" href="/">
          <img className="brand-logo" src="/logo.svg" alt="" width="32" height="32" />
          <span>Calculator</span>
        </a>
        <span className="header-pill">Go API + React</span>
      </div>
    </header>
  )
}
