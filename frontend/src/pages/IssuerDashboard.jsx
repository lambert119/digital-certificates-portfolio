import { useAuth } from '../context/useAuth.js'

export default function IssuerDashboard() {
    const { user } = useAuth()

    return (
        <section>
            <h1>Кабинет сотрудника</h1>
            <p>Здравствуйте, {user.fullName}</p>
        </section>
    )
}