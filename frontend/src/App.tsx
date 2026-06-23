import { Routes, Route } from 'react-router-dom'

import Dashboard from './pages/Dashboard'
import ReportsPage from './pages/ReportsPage'
import ComparePage from './pages/ComparePage'

function App() {
  return (
    <Routes>
      <Route path="/" element={<Dashboard />} />
      <Route path="/reports" element={<ReportsPage />} />
      <Route path="/compare" element={<ComparePage />} />
    </Routes>
  )
}

export default App
