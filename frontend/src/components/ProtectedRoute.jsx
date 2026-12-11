import { Navigate, Outlet } from 'react-router-dom'

import { useAuth } from '../context/useAuth.js'

export default function ProtectedRoute({ role }) {
    const { user, loading, error } = useAuth()

    if (loading) {
        return <p>Загрузка...</p>
    }

    if (error) {
        return (
            <div>
                <p>{error}</p>

                <button onClick={() => window.location.reload()}>
                    Повторить
                </button>
            </div>
        )
    }

    if (!user) {
        return <Navigate to="/login" replace />
    }

    if (role && user.role !== role) {
        return (
            <Navigate
                to={user.role === 'issuer' ? '/issuer' : '/graduate'}
                replace
            />
        )
    }

    return <Outlet />
}