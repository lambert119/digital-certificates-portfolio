import { useEffect, useState } from 'react'

import { AuthContext } from './useAuth.js'
import * as authApi from '../api/auth.js'

export default function AuthProvider({ children }) {
    const [user, setUser] = useState(null)
    const [loading, setLoading] = useState(true)
    const [error, setError] = useState('')

    useEffect(() => {
        const controller = new AbortController()

        async function restoreSession() {
            try {
                const currentUser = await authApi.getCurrentUser(
                    controller.signal
                )

                if (!controller.signal.aborted) {
                    setUser(currentUser)
                }
            } catch (error) {
                if (controller.signal.aborted) {
                    return
                }

                if (error.status === 401) {
                    setUser(null)
                } else {
                    setError('Не удалось подключиться к серверу')
                }
            } finally {
                if (!controller.signal.aborted) {
                    setLoading(false)
                }
            }
        }

        restoreSession()

        return () => controller.abort()
    }, [])

    async function login(email, password) {
        const currentUser = await authApi.login(email, password)

        setUser(currentUser)
        setError('')

        return currentUser
    }

    async function logout() {
        if (!user) {
            return
        }

        try {
            await authApi.logout(user.csrfToken)
        } catch (error) {
            if (error.status !== 401) {
                throw error
            }
        }

        setUser(null)
    }

    return (
        <AuthContext.Provider
            value={{
                user,
                loading,
                error,
                login,
                logout
            }}
        >
            {children}
        </AuthContext.Provider>
    )
}