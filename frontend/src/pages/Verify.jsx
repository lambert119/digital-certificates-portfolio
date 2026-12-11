import { useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'

import { verifyCertificate } from '../api/certificates.js'
import CertificateCard from '../components/CertificateCard.jsx'

export default function Verify() {
    const { code } = useParams()

    return (
        <VerifyContent
            key={code || 'search'}
            code={code}
        />
    )
}

function VerifyContent({ code }) {
    const navigate = useNavigate()

    const [value, setValue] = useState(code || '')
    const [error, setError] = useState('')

    function handleSubmit(event) {
        event.preventDefault()

        setError('')

        let certificateCode = value.trim()

        try {
            const url = new URL(certificateCode)

            const match = url.pathname.match(
                /^\/(?:api\/)?verify\/([a-fA-F0-9]{64})\/?$/
            )

            if (match) {
                certificateCode = match[1]
            }
        } catch {
            certificateCode = value.trim()
        }

        if (!/^[a-fA-F0-9]{64}$/.test(certificateCode)) {
            setError(
                'Введите корректный код или ссылку на сертификат'
            )

            return
        }

        navigate(`/verify/${certificateCode.toLowerCase()}`)
    }

    return (
        <section className="verify-page">
            <div className="verify-heading">
                <span className="dashboard-label">
                    Публичный реестр сертификатов
                </span>

                <h1>Проверка сертификата</h1>

                <p className="muted">
                    Введите уникальный код или ссылку на сертификат,
                    чтобы проверить его подлинность и текущий статус.
                </p>
            </div>

            <div className="panel verify-search">
                <form onSubmit={handleSubmit}>
                    <label htmlFor="certificate-code">
                        Код или ссылка на сертификат
                    </label>

                    <div className="verify-form">
                        <input
                            id="certificate-code"
                            value={value}
                            onChange={event => setValue(event.target.value)}
                            placeholder="Введите код сертификата"
                            maxLength={2048}
                            required
                        />

                        <button type="submit">
                            Проверить
                        </button>
                    </div>
                </form>

                {error && (
                    <p className="error-message" role="alert">
                        {error}
                    </p>
                )}
            </div>

            {code && (
                <VerifyResult key={code} code={code} />
            )}

            {!code && (
                <div className="verify-information">
                    <h2>Как это работает?</h2>

                    <p>
                        Система находит сертификат в базе данных
                        и отображает информацию о выпускнике,
                        образовательной организации, дате выдачи
                        и текущем статусе.
                    </p>

                    <p>
                        Для проверки не требуется регистрация
                        или вход в личный кабинет.
                    </p>
                </div>
            )}
        </section>
    )
}

function VerifyResult({ code }) {
    const [certificate, setCertificate] = useState(null)
    const [loading, setLoading] = useState(true)
    const [error, setError] = useState('')
    const [copyMessage, setCopyMessage] = useState('')

    useEffect(() => {
        const controller = new AbortController()

        async function loadCertificate() {
            try {
                const result = await verifyCertificate(
                    code,
                    controller.signal
                )

                if (!controller.signal.aborted) {
                    setCertificate(result)
                }
            } catch (error) {
                if (!controller.signal.aborted) {
                    setError(
                        error.status === 404
                            ? 'Сертификат с таким кодом не найден'
                            : error.message
                    )
                }
            } finally {
                if (!controller.signal.aborted) {
                    setLoading(false)
                }
            }
        }

        loadCertificate()

        return () => controller.abort()
    }, [code])

    async function handleCopyLink() {
        try {
            await navigator.clipboard.writeText(
                window.location.origin + certificate.verifyUrl
            )

            setCopyMessage('Ссылка скопирована')
        } catch {
            setCopyMessage('Не удалось скопировать ссылку')
        }
    }

    if (loading) {
        return (
            <div className="empty-state verify-result">
                Проверяем сертификат...
            </div>
        )
    }

    if (error) {
        return (
            <div className="panel verify-result">
                <h2>Не удалось подтвердить сертификат</h2>

                <p className="error-message" role="alert">
                    {error}
                </p>

                <Link
                    className="button button-secondary"
                    to="/verify"
                >
                    Новый поиск
                </Link>
            </div>
        )
    }

    const active = certificate.status === 'active'

    return (
        <div className="verify-result">
            <div className={`verification-banner ${active
                ? 'verification-active'
                : 'verification-revoked'}`}
            >
                <div className="verification-icon">
                    {active ? '✓' : '!'}
                </div>

                <div>
                    <h2>
                        {active
                            ? 'Сертификат действителен'
                            : 'Сертификат отозван'}
                    </h2>

                    <p>
                        {active
                            ? 'Сертификат найден в реестре и имеет действующий статус.'
                            : 'Образовательная организация отозвала данный сертификат.'}
                    </p>
                </div>
            </div>

            <CertificateCard
                certificate={certificate}
                showVerifyLink={false}
            >
                <button
                    className="button-secondary"
                    onClick={handleCopyLink}
                >
                    Копировать ссылку
                </button>

                <Link
                    className="button button-secondary"
                    to="/verify"
                >
                    Новый поиск
                </Link>
            </CertificateCard>

            <div className="panel certificate-code-panel">
                <h3>Уникальный идентификатор</h3>

                <code>{certificate.publicId}</code>
            </div>

            {copyMessage && (
                <p className="muted" role="status">
                    {copyMessage}
                </p>
            )}
        </div>
    )
}