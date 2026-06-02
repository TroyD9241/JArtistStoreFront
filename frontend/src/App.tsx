import { Routes, Route } from 'react-router-dom'
import Layout from './components/layout/Layout'

// Pages (stub implementations - Phase 3)
const Home = () => <div>Home Page</div>

function App() {
  return (
    <Routes>
      <Route path="/" element={<Layout />}>
        <Route index element={<Home />} />
        {/* Additional routes will be added in Phase 3 */}
      </Route>
    </Routes>
  )
}

export default App