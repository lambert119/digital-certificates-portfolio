import { useParams } from 'react-router-dom'

export default function Verify() {
    const { code } = useParams()

    return (
        <section>
            <h1>Проверка сертификата</h1>

            {code && <p>Код сертификата: {code}</p>}
        </section>
    )
}