import { useEffect, useState } from 'react'

import { useAuth } from '../context/useAuth.js'
import CertificateCard from '../components/CertificateCard.jsx'

import {
    getIssuerCertificates,
    createCertificate,
    revokeCertificate
} from '../api/certificates.js'

export default function IssuerDashboard() {
    const { user } = useAuth()

    const [certificates, setCertificates] = useState([])
    const [graduateEmail, setGraduateEmail] = useState('')
    const [courseName, setCourseName] = useState('')
    const [filter, setFilter] = useState('all')

    const [loading, setLoading] = useState(true)
    const [pending, setPending] = useState(false)
    const [error, setError] = useState('')
    const [success, setSuccess] = useState('')

    useEffect(() => {
        const controller = new AbortController()

        async function loadCertificates() {
            try {
                const items = await getIssuerCertificates(
                    controller.signal
                )

                if (!controller.signal.aborted) {
                    setCertificates(items)
                }
            } catch (error) {
                if (!controller.signal.aborted) {
                    setError(error.message)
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

    async function handleCreate(event) {
        event.preventDefault()

        setPending(true)
        setError('')
        setSuccess('')

        try {
            const certificate = await createCertificate(
                graduateEmail,
                courseName,
                user.csrfToken
            )

            setCertificates(current => [
                certificate,
                ...current
            ])

            setGraduateEmail('')
            setCourseName('')
            setFilter('all')

            setSuccess('Сертификат успешно выдан')
        } catch (error) {
            setError(error.message)
        } finally {
            setPending(false)
        }
    }

    async function handleRevoke(certificate) {
        const confirmed = window.confirm(
            `Отозвать сертификат «${certificate.courseName}»? Это действие нельзя отменить.`
        )

        if (!confirmed) {
            return
        }

        setPending(true)
        setError('')
        setSuccess('')

        try {
            const result = await revokeCertificate(
                certificate.id,
                user.csrfToken
            )

            setCertificates(current =>
                current.map(item =>
                    item.id === certificate.id
                        ? {
                            ...item,
                            status: result.status,
                            revokedAt: result.revokedAt
                        }
                        : item
                )
            )

            setSuccess('Сертификат успешно отозван')
        } catch (error) {
            setError(error.message)
        } finally {
            setPending(false)
        }
    }

    const activeCount = certificates.filter(
        item => item.status === 'active'
    ).length

    const revokedCount = certificates.filter(
        item => item.status === 'revoked'
    ).length

    const filteredCertificates = certificates.filter(
        item => filter === 'all' || item.status === filter
    )

    return (
        <section className="dashboard">
            <div className="dashboard-heading">
                <span className="dashboard-label">
                    Кабинет образовательной организации
                </span>

                <h1>Управление сертификатами</h1>

                <p className="muted">
                    Здравствуйте, {user.fullName}
                </p>
            </div>

            <div className="stats-grid">
                <div className="stat-card">
                    <span>Всего сертификатов</span>
                    <strong>{loading ? '—' : certificates.length}</strong>
                </div>

                <div className="stat-card">
                    <span>Действующие</span>
                    <strong className="stat-active">
                        {loading ? '—' : activeCount}
                    </strong>
                </div>

                <div className="stat-card">
                    <span>Отозванные</span>
                    <strong className="stat-revoked">
                        {loading ? '—' : revokedCount}
                    </strong>
                </div>
            </div>

            <section className="panel issue-panel">
                <h2>Выдать сертификат</h2>

                <p className="muted">
                    Укажите электронную почту выпускника
                    и название пройденного курса.
                </p>

                <form
                    className="issue-form"
                    onSubmit={handleCreate}
                >
                    <div className="form-field">
                        <label htmlFor="graduate-email">
                            Email выпускника
                        </label>

                        <input
                            id="graduate-email"
                            type="email"
                            value={graduateEmail}
                            onChange={event => setGraduateEmail(event.target.value)}
                            placeholder="graduate@example.test"
                            maxLength={254}
                            required
                        />
                    </div>

                    <div className="form-field">
                        <label htmlFor="course-name">
                            Название курса
                        </label>

                        <input
                            id="course-name"
                            value={courseName}
                            onChange={event => setCourseName(event.target.value)}
                            placeholder="Основы программирования"
                            maxLength={200}
                            required
                        />
                    </div>

                    <button
                        type="submit"
                        disabled={pending || loading}
                    >
                        {pending ? 'Выполнение...' : 'Выдать сертификат'}
                    </button>
                </form>

                {error && (
                    <p className="error-message">{error}</p>
                )}

                {success && (
                    <p className="success-message">{success}</p>
                )}
            </section>

            <section className="certificates-section">
                <div className="section-heading">
                    <h2>Сертификаты организации</h2>

                    <div className="filters">
                        {[
                            ['all', 'Все'],
                            ['active', 'Действующие'],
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

                {loading ? (
                    <div className="empty-state">
                        Загрузка сертификатов...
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
                                {certificate.status === 'active' && (
                                    <button
                                        className="button-danger"
                                        disabled={pending}
                                        onClick={() => handleRevoke(certificate)}
                                    >
                                        Отозвать
                                    </button>
                                )}
                            </CertificateCard>
                        ))}
                    </div>
                )}
            </section>
        </section>
    )
}