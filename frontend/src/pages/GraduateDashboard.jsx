import { Link } from 'react-router-dom'

import { useAuth } from '../context/useAuth.js'

export default function GraduateDashboard() {
    const { user } = useAuth()

    return (
        <section>
            <h1>Кабинет выпускника</h1>
            <p>Здравствуйте, {user.fullName}</p>

            <Link to={user.portfolioUrl}>
                Моё публичное портфолио
            </Link>
        </section>
    )
}