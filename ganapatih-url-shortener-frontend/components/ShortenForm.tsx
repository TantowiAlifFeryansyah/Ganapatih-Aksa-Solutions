'use client'
import { useState } from 'react'
import { shorten } from '@/lib/api'

export default function ShortenForm() {
  const [url, setUrl] = useState('')
  const [loading, setLoading] = useState(false)
  const [shortUrl, setShortUrl] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)

  const onSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError(null); setShortUrl(null); setLoading(true)
    try {
      const res = await shorten(url)
      setShortUrl(res.shortUrl)
    } catch (err: any) {
      setError(err.message)
    } finally { setLoading(false) }
  }

  const copy = async () => {
    if (!shortUrl) return
    await navigator.clipboard.writeText(shortUrl)
    alert('Copied!')
  }

  return (
    <div className="card space-y-4">
      <div className="flex items-center gap-2"><span className="badge">Shorten</span><h2 className="font-semibold">Create Short URL</h2></div>
      <form onSubmit={onSubmit} className="space-y-3">
        <label className="label">Long URL</label>
        <input className="input" placeholder="https://example.com/path?a=1&b=2" value={url} onChange={e=>setUrl(e.target.value)} />
        <button className="btn" disabled={loading}>{loading? 'Processing…':'Shorten'}</button>
      </form>
      {shortUrl && (
        <div className="rounded-xl border border-emerald-200 bg-emerald-50 p-3 text-sm flex items-center justify-between">
          <div>
            <div className="text-emerald-800 font-medium">Short URL</div>
            <a className="underline" href={shortUrl} target="_blank" rel="noreferrer">{shortUrl}</a>
          </div>
          <button className="btn" onClick={copy}>Copy</button>
        </div>
      )}
      {error && (<div className="rounded-xl border border-red-200 bg-red-50 p-3 text-sm text-red-700">{error}</div>)}
    </div>
  )
}
