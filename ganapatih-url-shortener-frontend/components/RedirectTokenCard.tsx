'use client'
import { useState } from 'react'
import { getToken } from '@/lib/api'

export default function RedirectTokenCard() {
  const [tokenOrUrl, setTokenOrUrl] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const extractToken = (v: string) => {
    try {
      if (v.includes('http')) return new URL(v).pathname.replace('/', '')
      return v.trim()
    } catch { return v.trim() }
  }

  const onFetch = async () => {
    setLoading(true); setError(null)
    try {
      const token = extractToken(tokenOrUrl)
      const longUrl = await getToken(token)
      window.location.href = longUrl
    } catch (err: any) {
      setError(err.message)
    } finally { setLoading(false) }
  }

  return (
    <div className="card space-y-4">
      <div className="flex items-center gap-2">
        <span className="badge">Redirect</span>
        <h2 className="font-semibold">Token</h2>
      </div>
      <div className="space-y-3">
        <label className="label">Token or Short URL</label>
        <input
          className="input"
          placeholder="e.g. Ab12Xy9Z atau http://localhost:8080/Ab12Xy9Z"
          value={tokenOrUrl}
          onChange={e=>setTokenOrUrl(e.target.value)}
        />
        <button className="btn" onClick={onFetch} disabled={loading}>
          {loading? 'Loading…':'Redirect'}
        </button>
      </div>
      {error && (
        <div className="rounded-xl border border-red-200 bg-red-50 p-3 text-sm text-red-700">
          {error}
        </div>
      )}
    </div>
  )
}
