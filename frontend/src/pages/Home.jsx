import { Link } from 'react-router-dom'

export default function Home() {
    return (
        <section>
            <h1>Цифровые сертификаты и портфолио</h1>

            <p>
                Сервис выдачи, хранения и проверки образовательных
                сертификатов.
            </p>

            <Link to="/login">Войти в аккаунт</Link>
        </section>
    )
}