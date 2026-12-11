import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'

import { getPortfolio } from '../api/portfolio.js'
import CertificateCard from '../components/CertificateCard.jsx'

export default function Portfolio() {
    const { slug } = useParams()

    return <PortfolioContent key={slug} slug={slug} />
}

function PortfolioContent({ slug }) {
    const [portfolio, setPortfolio] = useState(null)
    const [loading, setLoading] = useState(true)
    const [error, setError] = useState('')

    useEffect(() => {
        const controller = new AbortController()

        async function loadPortfolio() {
            try {
                const result = await getPortfolio(
                    slug,
                    controller.signal
                )

                if (!controller.signal.aborted) {
                    setPortfolio(result)
                }
            } catch (error) {
                if (!controller.signal.aborted) {
                    setError(
                        error.status === 404
                            ? 'Портфолио не найдено'
                            : error.message
                    )
                }
            } finally {
                if (!controller.signal.aborted) {
                    setLoading(false)
                }
            }
        }

        loadPortfolio()

        return () => controller.abort()
    }, [slug])

    if (loading) {
        return (
            <div className="empty-state">
                Загрузка портфолио...
            </div>
        )
    }

    if (error) {
        return (
            <section className="panel public-error">
                <h1>Не удалось открыть портфолио</h1>

                <p className="muted">{error}</p>

                <Link className="button" to="/">
                    На главную
                </Link>
            </section>
        )
    }

    const initials = portfolio.fullName
        .trim()
        .split(/\s+/)
        .slice(0, 2)
        .map(part => part[0])
        .join('')
        .toUpperCase()

    return (
        <section className="public-portfolio">
            <div className="portfolio-profile">
                <div className="profile-avatar">
                    {initials}
                </div>

                <div className="profile-information">
                    <span className="dashboard-label">
                        Публичное цифровое портфолио
                    </span>

                    <h1>{portfolio.fullName}</h1>

                    <p className="muted">
                        Образовательные достижения и сертификаты
                    </p>
                </div>

                <div className="profile-stat">
                    <strong>
                        {portfolio.certificates.length}
                    </strong>

                    <span>Сертификаты</span>
                </div>
            </div>

            <section className="certificates-section">
                <div className="section-heading">
                    <h2>Подтверждённые достижения</h2>
                </div>

                {portfolio.certificates.length === 0 ? (
                    <div className="empty-state">
                        Владелец портфолио пока не опубликовал
                        действующие сертификаты.
                    </div>
                ) : (
                    <div className="certificates-grid">
                        {portfolio.certificates.map(certificate => (
                            <CertificateCard
                                key={certificate.publicId}
                                certificate={certificate}
                            />
                        ))}
                    </div>
                )}
            </section>

            <div className="portfolio-disclaimer">
                <h3>Проверка подлинности</h3>

                <p>
                    Каждый представленный сертификат выдан
                    образовательной организацией. Его текущий статус
                    можно проверить по уникальной публичной ссылке.
                </p>
            </div>
        </section>
    )
}