import { Routes, Route } from 'react-router-dom'

import Layout from './components/Layout.jsx'
import ProtectedRoute from './components/ProtectedRoute.jsx'

import Home from './pages/Home.jsx'
import Login from './pages/Login.jsx'
import IssuerDashboard from './pages/IssuerDashboard.jsx'
import GraduateDashboard from './pages/GraduateDashboard.jsx'
import Verify from './pages/Verify.jsx'
import Portfolio from './pages/Portfolio.jsx'
import NotFound from './pages/NotFound.jsx'

export default function App() {
    return (
        <Routes>
            <Route element={<Layout />}>
                <Route path="/" element={<Home />} />
                <Route path="/login" element={<Login />} />
                <Route path="/verify" element={<Verify />} />
                <Route path="/verify/:code" element={<Verify />} />
                <Route path="/p/:slug" element={<Portfolio />} />
                <Route element={<ProtectedRoute role="issuer" />}>
                    <Route
                        path="/issuer"
                        element={<IssuerDashboard />}
                    />
                </Route>
                <Route element={<ProtectedRoute role="graduate" />}>
                    <Route
                        path="/graduate"
                        element={<GraduateDashboard />}
                    />
                </Route>
                <Route path="*" element={<NotFound />} />
            </Route>
        </Routes>
    )
}