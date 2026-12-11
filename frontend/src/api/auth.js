import { request } from './client.js'

export function login(email, password) {
    return request('/login', {
        method: 'POST',
        body: {
            email,
            password
        }
    })
}

export function logout(csrfToken) {
    return request('/logout', {
        method: 'POST',
        csrfToken
    })
}

export function getCurrentUser(signal) {
    return request('/me', {
        signal
    })
}