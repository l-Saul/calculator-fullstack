import { CalculatorClient } from './api/CalculatorClient'
import { Calculator } from './components/Calculator'
import { Hero } from './components/Hero'
import { SiteFooter } from './components/SiteFooter'
import { SiteHeader } from './components/SiteHeader'

const service = new CalculatorClient()

export default function App() {
  return (
    <>
      <SiteHeader />
      <main className="page">
        <Hero />
        <Calculator service={service} />
      </main>
      <SiteFooter />
    </>
  )
}
