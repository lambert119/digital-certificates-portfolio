import { useParams } from 'react-router-dom'

export default function Portfolio() {
    const { slug } = useParams()

    return (
        <section>
            <h1>Публичное портфолио</h1>
            <p>{slug}</p>
        </section>
    )
}