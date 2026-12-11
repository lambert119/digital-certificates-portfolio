import { Link } from 'react-router-dom'

import { useAuth } from '../context/useAuth.js'

export default function Home() {
    const { user, loading } = useAuth()

    const features = [
        {
            number: '01',
            title: 'Выдача сертификатов',
            description: 'Образовательные организации могут создавать цифровые сертификаты для своих выпускников.'
        },
        {
            number: '02',
            title: 'Проверка подлинности',
            description: 'Каждый сертификат имеет уникальный код и публичную ссылку для проверки его статуса.'
        },
        {
            number: '03',
            title: 'Цифровое портфолио',
            description: 'Выпускники могут формировать публичное портфолио из полученных сертификатов.'
        }
    ]

    const dashboard = user?.role === 'issuer'
        ? '/issuer'
        : '/graduate'

    return (
        <section className="home-page">
            <div className="hero">
                <div className="hero-label">
                    Образовательная цифровая платформа
                </div>

                <h1>
                    Ваши достижения.<br />
                    В цифровом формате.
                </h1>

                <p>
                    CertPortfolio — единая платформа для выдачи,
                    хранения и проверки образовательных сертификатов.
                    Подтверждайте свои достижения и формируйте
                    профессиональное портфолио.
                </p>

                <div className="hero-actions">
                    {!loading && (
                        <Link
                            className="button"
                            to={user ? dashboard : '/login'}
                        >
                            {user ? 'Личный кабинет' : 'Войти в систему'}
                        </Link>
                    )}

                    <Link
                        className="button button-secondary"
                        to="/verify"
                    >
                        Проверить сертификат
                    </Link>
                </div>
            </div>

            <div className="features-heading">
                <h2>Возможности платформы</h2>

                <p className="muted">
                    От выдачи сертификата до его публичной проверки
                </p>
            </div>

            <div className="features-grid">
                {features.map(feature => (
                    <article
                        className="feature-card"
                        key={feature.number}
                    >
                        <span className="feature-number">
                            {feature.number}
                        </span>

                        <h3>{feature.title}</h3>

                        <p>{feature.description}</p>
                    </article>
                ))}
            </div>

            <div className="home-bottom panel">
                <div>
                    <h2>Проверка без регистрации</h2>

                    <p className="muted">
                        Для проверки сертификата достаточно его
                        уникального кода.
                    </p>
                </div>

                <Link className="button" to="/verify">
                    Проверить
                </Link>
            </div>
        </section>
    )
}