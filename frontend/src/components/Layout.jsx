import { Outlet } from 'react-router-dom'

import Header from './Header.jsx'

export default function Layout() {
    return (
        <div className="app">
            <Header />

            <main className="main">
                <Outlet />
            </main>

            <footer className="footer">
                CertPortfolio — сервис цифровых сертификатов и портфолио
            </footer>
        </div>
    )
}