export class ApiError extends Error {
    constructor(message, status) {
        super(message)

        this.name = 'ApiError'
        this.status = status
    }
}

export async function request(path, options = {}) {
    const {
        method = 'GET',
        body,
        csrfToken,
        signal
    } = options

    const headers = {
        Accept: 'application/json'
    }

    if (body !== undefined) {
        headers['Content-Type'] = 'application/json'
    }

    if (csrfToken) {
        headers['X-CSRF-Token'] = csrfToken
    }

    const response = await fetch(`/api${path}`, {
        method,
        headers,
        credentials: 'same-origin',
        body: body === undefined ? undefined : JSON.stringify(body),
        signal
    })

    const contentType = response.headers.get('Content-Type') || ''

    const data = contentType.includes('application/json')
        ? await response.json()
        : null

    if (!response.ok) {
        throw new ApiError(
            data?.error || 'Ошибка выполнения запроса',
            response.status
        )
    }

    if (data === null && response.status !== 204) {
        throw new ApiError('Некорректный ответ сервера', response.status)
    }

    return data
}