import { Routes, Route, NavLink } from 'react-router-dom'
import './App.css'

import HomePage from './pages/HomePage'
import RsaPage from './pages/RsaPage'
import ElGamalPage from './pages/ElGamalPage'
import EcPage from './pages/EcPage'
import PolynomialPage from './pages/PolynomialPage'
import MersennePage from './pages/MersennePage'
import NMinusOnePage from './pages/NMinusOnePage'
import CursorGlow from './components/CursorGlow'

const topics = [
  { path: '/rsa', label: 'RSA', num: 1 },
  { path: '/elgamal', label: 'Эль-Гамаль', num: 2 },
  { path: '/ec', label: 'ЭК', num: 3 },
  { path: '/polynomial', label: 'Многочлены', num: 4 },
  { path: '/mersenne', label: 'Мерсен', num: 5 },
  { path: '/nminus1', label: '(n−1)', num: 6 },
]

function App() {
  return (
    <div className="app">
      <CursorGlow />
      <header className="header">
        <div className="header-inner">
          <NavLink to="/" className="logo">
            <span>Crypto</span> Lab
          </NavLink>
          <nav className="nav">
            {topics.map((t) => (
              <NavLink
                key={t.path}
                to={t.path}
                className={({ isActive }) => `nav-btn${isActive ? ' active' : ''}`}
              >
                {t.num}. {t.label}
              </NavLink>
            ))}
          </nav>
        </div>
      </header>

      <main className="main">
        <Routes>
          <Route path="/" element={<HomePage />} />
          <Route path="/rsa" element={<RsaPage />} />
          <Route path="/elgamal" element={<ElGamalPage />} />
          <Route path="/ec" element={<EcPage />} />
          <Route path="/polynomial" element={<PolynomialPage />} />
          <Route path="/mersenne" element={<MersennePage />} />
          <Route path="/nminus1" element={<NMinusOnePage />} />
        </Routes>
      </main>

      <footer className="footer">
        <div className="footer-inner">
          <div>
            Выполнил: <strong>Наумов Е.М.</strong>
          </div>
          <div>
            НГТУ им. Р.Е. Алексеева · кафедра ИСУ
          </div>
        </div>
      </footer>
    </div>
  )
}

export default App
