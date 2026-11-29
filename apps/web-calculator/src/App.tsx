import { CalculatorClient } from './api/CalculatorClient'
import { Calculator } from './components/Calculator'

const service = new CalculatorClient()

export default function App() {
  return (
    <main className="app">
      <Calculator service={service} />
    </main>
  )
}
