import { useState } from 'react'
import { Link } from 'react-router-dom'

import { useAuth } from '../context/useAuth.js'

export default function Header() {
    const { user, loading, logout } = useAuth()

    const [error, setError] = useState('')
    const [pending, setPending] = useState(false)

    async function handleLogout() {
        setError('')
        setPending(true)

        try {
            await logout()
        } catch (error) {
            setError(error.message)
        } finally {
            setPending(false)
        }
    }

    return (
        <header className="header">
            <Link to="/" className="logo">
                CertPortfolio
            </Link>

            <nav className="navigation">
                <Link to="/">Главная</Link>

                <Link to="/verify">
                    Проверить сертификат
                </Link>

                {!loading && !user && (
                    <Link to="/login">Войти</Link>
                )}

                {user && (
                    <>
                        <Link
                            to={user.role === 'issuer'
                                ? '/issuer'
                                : '/graduate'}
                        >
                            Личный кабинет
                        </Link>

                        <span>{user.fullName}</span>

                        <button
                            onClick={handleLogout}
                            disabled={pending}
                        >
                            {pending ? 'Выход...' : 'Выйти'}
                        </button>
                    </>
                )}
            </nav>

            {error && <p className="error-message">{error}</p>}
        </header>
    )
}