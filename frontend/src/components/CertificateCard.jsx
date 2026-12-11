import { Link } from 'react-router-dom'

import StatusBadge from './StatusBadge.jsx'

export default function CertificateCard({
    certificate,
    children,
    showVerifyLink = true
}) {
    const issuedAt = new Date(certificate.issuedAt)
        .toLocaleDateString('ru-RU')

    const revokedAt = certificate.revokedAt
        ? new Date(certificate.revokedAt).toLocaleDateString('ru-RU')
        : null

    return (
        <article className="certificate-card">
            <div className="certificate-heading">
                <span className="certificate-type">
                    Цифровой сертификат
                </span>

                <StatusBadge status={certificate.status} />
            </div>

            <h3>{certificate.courseName}</h3>

            <dl className="certificate-details">
                <div>
                    <dt>Выпускник</dt>
                    <dd>{certificate.graduateName}</dd>
                </div>

                <div>
                    <dt>Организация</dt>
                    <dd>{certificate.organizationName}</dd>
                </div>

                <div>
                    <dt>Дата выдачи</dt>
                    <dd>{issuedAt}</dd>
                </div>

                {revokedAt && (
                    <div>
                        <dt>Дата отзыва</dt>
                        <dd>{revokedAt}</dd>
                    </div>
                )}
            </dl>

            {(showVerifyLink || children) && (
                <div className="certificate-actions">
                    {showVerifyLink && (
                        <Link
                            className="button button-secondary"
                            to={certificate.verifyUrl}
                        >
                            Проверить
                        </Link>
                    )}

                    {children}
                </div>
            )}
        </article>
    )
}