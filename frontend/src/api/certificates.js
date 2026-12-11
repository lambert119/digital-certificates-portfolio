import { request } from './client.js'

export function getIssuerCertificates(signal) {
    return request('/issuer/certificates', {
        signal
    })
}

export function createCertificate(graduateEmail, courseName, csrfToken) {
    return request('/issuer/certificates', {
        method: 'POST',
        body: {
            graduateEmail,
            courseName
        },
        csrfToken
    })
}

export function revokeCertificate(id, csrfToken) {
    return request(`/issuer/certificates/${encodeURIComponent(id)}/revoke`, {
        method: 'POST',
        csrfToken
    })
}

export function getGraduateCertificates(signal) {
    return request('/me/certificates', {
        signal
    })
}

export function updateCertificateVisibility(id, visible, csrfToken) {
    return request(`/me/certificates/${encodeURIComponent(id)}/visibility`, {
        method: 'PATCH',
        body: {
            visibleInPortfolio: visible
        },
        csrfToken
    })
}

export function verifyCertificate(code, signal) {
    return request(`/verify/${encodeURIComponent(code)}`, {
        signal
    })
}