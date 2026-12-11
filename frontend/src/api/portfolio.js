import { request } from './client.js'

export function getPortfolio(slug, signal) {
    return request(`/portfolios/${encodeURIComponent(slug)}`, {
        signal
    })
}