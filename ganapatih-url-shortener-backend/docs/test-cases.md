## Dokumen test cases komprehensif untuk fitur Shorten, Redirect, Idempotensi, dan Analytics. Setiap test memuat skenario positif & negatif.

## Ringkasan
```bash
ID	    Fitur	                    Positif     Negatif
TC-1	Generate Short URL	        ✅          Missing URL (400), Invalid URL (422)
TC-2	Redirect to Long URL	    ✅          Unknown token (404)
TC-3	Idempotent Token Generation	✅          —
TC-4	Click Analytics Tracking	✅          Stats invalid token (404)
```

**TC-1: Generate Short URL**
```bash
Endpoint: POST /api/v1/shorten

Positif
Input: { "url": "https://example.com/path?a=1&b=2" }
Expected: 201 Created + JSON { token, shortUrl }
DB: Tersimpan 1 record pada url_mappings dengan token unik, url_hash sesuai normalized URL.

Negatif A (Missing URL)
Input: {} / { "url": "" }
Expected: 400 Bad Request + body error { code: "MISSING_URL" }
Negatif B (Invalid URL)
Input: { "url": "not-a-url" }
Expected: 422 Unprocessable Entity + { code: "INVALID_URL" }

cURL contoh
curl -s -X POST http://localhost:8080/api/v1/shorten \
-H 'Content-Type: application/json' \
-d '{"url":"https://example.com/path?a=1&b=2"}'
```

**TC-2: Redirect to Long URL**
```bash
Endpoint: GET /:token

Positif
Setup: Dapatkan token dari TC-1.
Step: GET /{token}
Expected: 302 Found (atau 301) + Header Location: https://example.com/path?a=1&b=2

Negatif (Unknown token)
Step: GET /nopeTOKEN
Expected: 404 Not Found + { code: "NOT_FOUND" }
```

**TC-3: Idempotent Token Generation**
```bash
Endpoint: POST /api/v1/shorten

Positif

Step: Submit URL yang sama 2×.
Expected: Mendapatkan token yang sama di kedua respons.
Catatan: Perilaku ini dihasilkan lewat url_hash normalized.
```

**TC-4: Click Analytics Tracking**
```bash
Endpoints: GET /:token, GET /api/v1/stats/:token

Positif
Setup: Buat token dari TC-1.
Step: Hit GET /:token sebanyak N kali (mis. 3x).
Expected: GET /api/v1/stats/:token → 200 OK dengan hitCount = N, lastClickedAt terisi.

Negatif (Invalid token)
Step: GET /api/v1/stats/INVALID
Expected: 404 Not Found + { code: "NOT_FOUND" }
```

