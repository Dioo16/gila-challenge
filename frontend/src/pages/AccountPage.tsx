import { useNavigate } from 'react-router-dom'
import { useAuth } from '../services/auth/auth'

export function AccountPage() {
  const { account, logout } = useAuth()
  const navigate = useNavigate()

  if (!account) return <p>Loading account…</p>

  const rows = [
    ['Name', account.name || 'Not set'],
    ['Email', account.email || 'Not set'],
    ['User ID', account.uid],
    ['Email verified', account.emailVerified ? 'Yes' : 'No'],
    ['Signed in with', account.provider],
    ['Created', account.createdAt || 'Unknown'],
  ]

  return (
    <section className="account-page">
      <h1>Your account</h1>
      {account.photoURL ? <img className="account-photo" src={account.photoURL} alt="" /> : null}
      <dl className="account-details">
        {rows.map(([label, value]) => (
          <div key={label}>
            <dt>{label}</dt>
            <dd>{value}</dd>
          </div>
        ))}
      </dl>
      <button
        type="button"
        className="btn"
        onClick={() => {
          logout()
          navigate('/')
        }}
      >
        Logout
      </button>
    </section>
  )
}
