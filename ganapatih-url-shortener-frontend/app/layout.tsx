import type { Metadata } from 'next'
import './globals.css'

export const metadata: Metadata = {
  title: 'URL Shortener',
  description: 'Ganapatih URL Shortener Frontend',
}

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>
        <main className="container py-10 space-y-6">
          <header className="flex items-center gap-2">
            <img src="/logo.svg" alt="logo" width={28} height={28} />
            <h1 className="text-2xl font-semibold">URL Shortener</h1>
          </header>
          {children}
          <footer className="text-xs text-slate-500">© {new Date().getFullYear()} Ganapatih – Tantowi Alif Feryansyah</footer>
        </main>
      </body>
    </html>
  )
}
