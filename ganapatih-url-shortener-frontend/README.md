# Ganapatih URL Shortener – Frontend (Next.js)

Frontend sederhana untuk berinteraksi dengan backend URL shortener (Fiber + GORM + PostgreSQL).

## Prasyarat
- Node.js 18+
- Backend berjalan di `http://localhost:8080` (atau sesuaikan)

## Konfigurasi
1. Salin env contoh:
   ```bash
   cp .env.example .env
   ```
2. Edit `NEXT_PUBLIC_API_BASE_URL` jika backend bukan di `http://localhost:8080`.

## Instalasi & Menjalankan
```bash
# dari folder frontend/
npm install
npm run dev
```
Buka: `http://localhost:3000`

## Fitur
- **Shorten:** input long URL → POST ke backend → tampil short URL & tombol copy.
- **Stats:** input token atau short URL → GET stats → tampil hit count & timestamp.

## Catatan
- Tailwind dipakai minimal agar cepat styling; bisa dikembangkan sesuai kebutuhan.
