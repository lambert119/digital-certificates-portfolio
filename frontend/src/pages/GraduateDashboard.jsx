import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'

import { useAuth } from '../context/useAuth.js'
import CertificateCard from '../components/CertificateCard.jsx'

import {
    getGraduateCertificates,
    updateCertificateVisibility
} from '../api/certificates.js'

export default function GraduateDashboard() {
    const { user } = useAuth()

    const [certificates, setCertificates] = useState([])
    const [filter, setFilter] = useState('all')

    const [loading, setLoading] = useState(true)
    const [loadError, setLoadError] = useState('')
    const [pendingId, setPendingId] = useState(null)
    const [error, setError] = useState('')
    const [success, setSuccess] = useState('')

    const portfolioURL = window.location.origin + user.portfolioUrl

    useEffect(() => {
        const controller = new AbortController()

        async function loadCertificates() {
            try {
                const items = await getGraduateCertificates(
                    controller.signal
                )

                if (!controller.signal.aborted) {
                    setCertificates(items)
                }
            } catch (error) {
                if (!controller.signal.aborted) {
                    setLoadError(error.message)
                }
            } finally {
                if (!controller.signal.aborted) {
                    setLoading(false)
                }
            }
        }

        loadCertificates()

        return () => controller.abort()
    }, [])

    async function handleVisibility(certificate) {
        const visible = !certificate.visibleInPortfolio

        setPendingId(certificate.id)
        setError('')
        setSuccess('')

        try {
            const result = await updateCertificateVisibility(
                certificate.id,
                visible,
                user.csrfToken
            )

            setCertificates(current =>
                current.map(item =>
                    item.id === certificate.id
                        ? {
                            ...item,
                            visibleInPortfolio: result.visibleInPortfolio
                        }
                        : item
                )
            )

            setSuccess(
                visible
                    ? 'Сертификат опубликован в портфолио'
                    : 'Сертификат скрыт из портфолио'
            )
        } catch (error) {
            setError(error.message)
        } finally {
            setPendingId(null)
        }
    }

    async function handleCopyLink() {
        setError('')
        setSuccess('')

        try {
            await navigator.clipboard.writeText(portfolioURL)

            setSuccess('Ссылка на портфолио скопирована')
        } catch {
            setError('Не удалось скопировать ссылку. Скопируйте её вручную.')
        }
    }

    const activeCount = certificates.filter(
        item => item.status === 'active'
    ).length

    const publishedCount = certificates.filter(
        item =>
            item.status === 'active' &&
            item.visibleInPortfolio
    ).length

    const filteredCertificates = certificates.filter(item => {
        if (filter === 'published') {
            return item.status === 'active' &&
                item.visibleInPortfolio
        }

        if (filter === 'hidden') {
            return item.status === 'active' &&
                !item.visibleInPortfolio
        }

        if (filter === 'revoked') {
            return item.status === 'revoked'
        }

        return true
    })

    const statsUnavailable = loading || loadError

    return (
        <section className="dashboard">
            <div className="dashboard-heading">
                <span className="dashboard-label">
                    Личный кабинет выпускника
                </span>

                <h1>Мои достижения</h1>

                <p className="muted">
                    Здравствуйте, {user.fullName}
                </p>
            </div>

            <div className="stats-grid">
                <div className="stat-card">
                    <span>Всего сертификатов</span>

                    <strong>
                        {statsUnavailable ? '—' : certificates.length}
                    </strong>
                </div>

                <div className="stat-card">
                    <span>Действующие</span>

                    <strong className="stat-active">
                        {statsUnavailable ? '—' : activeCount}
                    </strong>
                </div>

                <div className="stat-card">
                    <span>Опубликовано в портфолио</span>

                    <strong className="stat-published">
                        {statsUnavailable ? '—' : publishedCount}
                    </strong>
                </div>
            </div>

            <section className="panel portfolio-panel">
                <div className="portfolio-panel-heading">
                    <div>
                        <h2>Публичное портфолио</h2>

                        <p className="muted">
                            Поделитесь своими достижениями
                            с работодателями и другими людьми.
                        </p>
                    </div>

                    <Link
                        className="button"
                        to={user.portfolioUrl}
                    >
                        Открыть портфолио
                    </Link>
                </div>

                <div className="portfolio-link">
                    <input
                        aria-label="Ссылка на публичное портфолио"
                        value={portfolioURL}
                        readOnly
                    />

                    <button
                        className="button-secondary"
                        onClick={handleCopyLink}
                    >
                        Копировать ссылку
                    </button>
                </div>

                <p className="portfolio-note">
                    В публичном портфолио отображаются только
                    действующие сертификаты, которые вы опубликовали.
                </p>
            </section>

            <section className="certificates-section">
                <div className="section-heading">
                    <h2>Мои сертификаты</h2>

                    <div className="filters">
                        {[
                            ['all', 'Все'],
                            ['published', 'Опубликованные'],
                            ['hidden', 'Скрытые'],
                            ['revoked', 'Отозванные']
                        ].map(([value, title]) => (
                            <button
                                key={value}
                                className={`filter-button ${filter === value ? 'selected' : ''}`}
                                onClick={() => setFilter(value)}
                            >
                                {title}
                            </button>
                        ))}
                    </div>
                </div>

                {error && (
                    <p className="error-message" role="alert">
                        {error}
                    </p>
                )}

                {success && (
                    <p className="success-message" role="status">
                        {success}
                    </p>
                )}

                {loading ? (
                    <div className="empty-state">
                        Загрузка сертификатов...
                    </div>
                ) : loadError ? (
                    <div className="empty-state">
                        <p>{loadError}</p>

                        <button
                            onClick={() => window.location.reload()}
                        >
                            Повторить
                        </button>
                    </div>
                ) : filteredCertificates.length === 0 ? (
                    <div className="empty-state">
                        Сертификаты не найдены
                    </div>
                ) : (
                    <div className="certificates-grid">
                        {filteredCertificates.map(certificate => (
                            <CertificateCard
                                key={certificate.id}
                                certificate={certificate}
                            >
                                {certificate.status === 'active' ? (
                                    <>
                                        <span
                                            className={`visibility-badge ${certificate.visibleInPortfolio
                                                ? 'visibility-public'
                                                : 'visibility-hidden'}`}
                                        >
                                            {certificate.visibleInPortfolio
                                                ? 'Опубликован'
                                                : 'Скрыт'}
                                        </span>

                                        <button
                                            className={certificate.visibleInPortfolio
                                                ? 'button-secondary'
                                                : 'button'}
                                            disabled={pendingId !== null}
                                            onClick={() => handleVisibility(certificate)}
                                        >
                                            {pendingId === certificate.id
                                                ? 'Сохранение...'
                                                : certificate.visibleInPortfolio
                                                    ? 'Скрыть'
                                                    : 'Опубликовать'}
                                        </button>
                                    </>
                                ) : (
                                    <span className="visibility-badge visibility-hidden">
                                        Недоступен для публикации
                                    </span>
                                )}
                            </CertificateCard>
                        ))}
                    </div>
                )}
            </section>
        </section>
    )
}