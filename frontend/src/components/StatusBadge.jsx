export default function StatusBadge({ status }) {
    const active = status === 'active'

    return (
        <span className={`status-badge ${active ? 'status-active' : 'status-revoked'}`}>
            <span className="status-dot" />

            {active ? 'Действующий' : 'Отозван'}
        </span>
    )
}