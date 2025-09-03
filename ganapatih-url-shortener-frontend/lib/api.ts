export const apiBase = process.env.NEXT_PUBLIC_API_BASE_URL || 'http://localhost:8080'

export async function shorten(url: string) {
  const res = await fetch(`${apiBase}/api/v1/shorten`, {
    method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ url }),
  })
  const data = await res.json()
  if (!res.ok) throw new Error(data?.error?.message || 'Failed to shorten')
  return data as { token: string; shortUrl: string }
}

export async function getStats(token: string) {
  const res = await fetch(`${apiBase}/api/v1/stats/${token}`)
  const data = await res.json()
  if (!res.ok) throw new Error(data?.error?.message || 'Failed to fetch stats')
  return data as { token: string; longUrl: string; hitCount: number; lastClickedAt?: string; createdAt: string }
}

export async function getToken(token: string): Promise<string> {
  const res = await fetch(`${apiBase}/api/v1/stats/${token}`) 
  const data = await res.json()
  if (!res.ok) throw new Error(data?.error?.message || 'Failed to fetch token')

  return data.longUrl as string
}
