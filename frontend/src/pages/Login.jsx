import { useState } from 'react'
import { Navigate } from 'react-router-dom'

import { useAuth } from '../context/useAuth.js'

export default function Login() {
    const { user, loading, error: authError, login } = useAuth()

    const [email, setEmail] = useState('')
    const [password, setPassword] = useState('')
    const [error, setError] = useState('')
    const [pending, setPending] = useState(false)

    async function handleSubmit(event) {
        event.preventDefault()

        setError('')
        setPending(true)

        try {
            await login(email, password)
        } catch (error) {
            setError(error.message)
        } finally {
            setPending(false)
        }
    }

    if (loading) {
        return <p>Загрузка...</p>
    }

    if (user) {
        return (
            <Navigate
                to={user.role === 'issuer' ? '/issuer' : '/graduate'}
                replace
            />
        )
    }

    return (
        <section className="auth-page">
            <div className="auth-card">
                <h1>Вход в аккаунт</h1>

                <p>
                    Войдите для работы с цифровыми сертификатами
                </p>

                <form onSubmit={handleSubmit}>
                    <label htmlFor="email">
                        Электронная почта
                    </label>

                    <input
                        id="email"
                        type="email"
                        value={email}
                        onChange={event => setEmail(event.target.value)}
                        autoComplete="email"
                        maxLength={254}
                        required
                    />

                    <label htmlFor="password">
                        Пароль
                    </label>

                    <input
                        id="password"
                        type="password"
                        value={password}
                        onChange={event => setPassword(event.target.value)}
                        autoComplete="current-password"
                        maxLength={1024}
                        required
                    />

                    {(error || authError) && (
                        <p className="error-message">
                            {error || authError}
                        </p>
                    )}

                    <button type="submit" disabled={pending}>
                        {pending ? 'Вход...' : 'Войти'}
                    </button>
                </form>
            </div>
        </section>
    )
}