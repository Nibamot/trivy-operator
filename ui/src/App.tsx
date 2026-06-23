import { BrowserRouter, Routes, Route } from 'react-router-dom'
import { Layout } from './components/Layout'
import { Overview } from './pages/Overview'
import { Vulnerabilities } from './pages/Vulnerabilities'
import { ConfigAudits } from './pages/ConfigAudits'
import { ExposedSecrets } from './pages/ExposedSecrets'
import { Compliance } from './pages/Compliance'

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route element={<Layout />}>
          <Route index element={<Overview />} />
          <Route path="vulnerabilities" element={<Vulnerabilities />} />
          <Route path="config-audits" element={<ConfigAudits />} />
          <Route path="exposed-secrets" element={<ExposedSecrets />} />
          <Route path="compliance" element={<Compliance />} />
        </Route>
      </Routes>
    </BrowserRouter>
  )
}
