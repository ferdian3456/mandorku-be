---
title: API Mandor MandorKu
summary: Endpoint daftar mandor untuk screen Cari Mandor.
kind: artifact
---

# API Mandor MandorKu

Semua path diawali `/api`. Format error sama dengan `docs/api_response.md`.

## GET /foremen

Daftar mandor untuk screen Cari Mandor, urut `ratingAvg` tertinggi. Belum ada pagination, `nextCursor` selalu `null`, jadi jumlah mandor = `items.length`.

- **Auth:** header `Authorization: Bearer <accessToken>` dari `/auth/signin` atau `/auth/signup/select-role`.
- **Role:** `owner`.

### Query params (semua opsional)

| Param | Tipe | Fungsi | Chip di desain |
|---|---|---|---|
| `verified` | `true`/`false` | Hanya mandor terverifikasi | Terverifikasi |
| `minRating` | angka 0-5 | Rating minimal, contoh `4.5` | Rating 4,5+ |
| `availableWithinDays` | int 0-365 | Mandor yang bisa mulai paling lambat N hari dari hari ini, contoh `30` | Mulai < 1 bulan |
| `areaM2` | int 0-100000 | Luas proyek, untuk menghitung `estimate` | Perkiraan untuk N m² |
| `q` | string maks 100 | Cari di nama, keahlian, atau lokasi | Kotak cari |

Contoh: `GET /api/foremen?verified=true&minRating=4.5&availableWithinDays=30&areaM2=180`

### Response 200

```json
{
  "items": [
    {
      "id": "3e6a9c21-5b7d-4f18-8c02-1a2b3c4d5e01",
      "fullname": "Ahmad Fauzi",
      "headline": "Renovasi dan bangun rumah",
      "locationName": "Pasar Minggu",
      "avatarUrl": "http://<S3_PUBLIC_ENDPOINT>/mandorku/foremen/.../avatar.jpg?X-Amz-...",
      "yearsExperience": 12,
      "ratingAvg": 4.9,
      "ratingCount": 128,
      "projectsDone": 42,
      "onTimeRate": 96,
      "isVerified": true,
      "availableFrom": "2026-12-31",
      "pricePerM2Min": 1195000,
      "pricePerM2Max": 1390000,
      "estimate": { "areaM2": 180, "min": 215100000, "max": 250200000 },
      "portfolioCount": 3,
      "coverPhotoUrl": "http://<S3_PUBLIC_ENDPOINT>/mandorku/foremen/.../portfolios/a1.jpg?X-Amz-...",
      "photoUrls": ["<sama dengan coverPhotoUrl>", "<foto 2>", "<foto 3>"]
    }
  ],
  "nextCursor": null
}
```

| Field | Keterangan |
|---|---|
| `avatarUrl` | foto mandor, `null` kalau belum ada |
| `ratingAvg` | 1 desimal, `0` kalau belum ada rating |
| `availableFrom` | `YYYY-MM-DD`, tanggal paling cepat bisa mulai, `null` kalau belum diisi |
| `pricePerM2Min`, `pricePerM2Max` | rupiah per m² |
| `estimate` | `areaM2 × pricePerM2`, rupiah. `null` kalau `areaM2` tidak dikirim atau harga belum diisi |
| `coverPhotoUrl` | foto portofolio terbaru (foto besar di kartu), `null` kalau belum ada portofolio |
| `photoUrls` | maksimal 3 foto portofolio terbaru; foto ke-2 dan ke-3 untuk kolom kanan kartu |

URL foto adalah presigned URL dari RustFS, berlaku 24 jam. Host-nya diambil dari env `S3_PUBLIC_ENDPOINT` (isi dengan IP laptop yang bisa dijangkau HP, misalnya `192.168.1.10:9000`), kalau kosong pakai `S3_ENDPOINT`.

### Error

| Status | `errors[].field` | `errors[].code` | Arti |
|---|---|---|---|
| 400 | - | - | Query param salah tipe, misalnya `minRating=abc` |
| 400 | `minRating`, `availableWithinDays`, `areaM2`, `q` | `TOO_SMALL`, `TOO_LARGE`, `TOO_LONG` | Di luar batas |
| 401 | `authorization` | `TOKEN_INVALID` | Header kosong, token kadaluarsa (15 menit), atau user dihapus |
| 403 | `role` | `FORBIDDEN` | User bukan owner |
| 500 | - | - | Error server |
