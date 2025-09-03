'use client'
import { useState } from 'react'
import { getStats } from '@/lib/api'

export default function StatsCard() {
  const [tokenOrUrl, setTokenOrUrl] = useState('')
  const [loading, setLoading] = useState(false)
  const [data, setData] = useState<any>(null)
  const [error, setError] = useState<string | null>(null)

  const extractToken = (v: string) => {
    try {
      if (v.includes('http')) return new URL(v).pathname.replace('/', '')
      return v.trim()
    } catch { return v.trim() }
  }

  const onFetch = async () => {
    setLoading(true); setError(null); setData(null)
    try {
      const token = extractToken(tokenOrUrl)
      const res = await getStats(token)
      setData(res)
    } catch (err: any) {
      setError(err.message)
    } finally { setLoading(false) }
  }

  return (
    <div className="card space-y-4">
      <div className="flex items-center gap-2"><span className="badge">Analytics</span><h2 className="font-semibold">Stats</h2></div>
      <div className="space-y-3">
        <label className="label">Token or Short URL</label>
        <input className="input" placeholder="e.g. Ab12Xy9Z atau http://localhost:8080/Ab12Xy9Z" value={tokenOrUrl} onChange={e=>setTokenOrUrl(e.target.value)} />
        <button className="btn" onClick={onFetch} disabled={loading}>{loading? 'Loading…':'Get Stats'}</button>
      </div>
      {data && (
        <div className="text-sm space-y-1">
          <div><span className="label">Token:</span> {data.token}</div>
          <div><span className="label">Long URL:</span> <a className="underline" href={data.longUrl} target="_blank" rel="noreferrer">{data.longUrl}</a></div>
          <div><span className="label">Hit Count:</span> {data.hitCount}</div>
          {data.lastClickedAt && (<div><span className="label">Last Clicked:</span> {new Date(data.lastClickedAt).toLocaleString()}</div>)}
          <div><span className="label">Created:</span> {new Date(data.createdAt).toLocaleString()}</div>
        </div>
      )}
      {error && (<div className="rounded-xl border border-red-200 bg-red-50 p-3 text-sm text-red-700">{error}</div>)}
    </div>
  )
}
