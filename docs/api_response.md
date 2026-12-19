---
title: Format Response API MandorKu
summary: Format response sukses dan error backend MandorKu, beserta contoh untuk setiap kasus.
kind: artifact
---

# Format Response API MandorKu

## Penjelasan Singkat

- **Sukses:** data dikirim langsung tanpa pembungkus. Untuk list, bentuknya objek berisi `items` dan `nextCursor`. API tanpa response misal (logout, hapus akun) pakai HTTP 204 tanpa response body.
- **Error:** selalu berbentuk `{message, requestId, errors[]}`. Status HTTP menentukan kategori error, dan `errors[].code` menentukan alasan spesifiknya. Frontend memakai `code` untuk translation.
- **`errors[]`:** setiap entri berisi `field` (kolom yang error), `code` (alasan), dan `params` (nilai pendukung, misalnya batas minimum). `field` dan `params` itu opsional.
- **`requestId`:** sama dengan header `X-Request-ID`. Untuk trace request dan juga ketika ada pengaduan pakai request id ini
- **`message`:** deskripsi singkat tentang errornya untuk developer. FE seperti WEB/Mobie tetap pakai code

---

## Contoh

### Sukses (satu objek)

HTTP 200

```json
{
  "id": "019b4001-...",
  "title": "Renovasi dapur",
  "status": "open",
  "quoteCount": 2
}
```

### Sukses (array)

HTTP 200

```json
{
  "items": [
    { "id": "019b4001-...", "title": "Renovasi dapur", "status": "open" },
    { "id": "019b4002-...", "title": "Cat rumah", "status": "open" }
  ],
  "nextCursor": "019b3f90-..."
}
```

### Request malformed

HTTP 400. Body bukan JSON yang valid atau salah content type . Tidak ada `errors`.

```json
{
  "message": "The request is invalid or malformed.",
  "requestId": "01a2775a-..."
}
```

### Error validasi

HTTP 400. Semua field yang error dikirim sekaligus.

```json
{
  "message": "Validation failed.",
  "requestId": "01a2775a-...",
  "errors": [
    { "field": "name", "code": "TOO_SHORT", "params": { "min": 2 } },
    { "field": "email", "code": "INVALID_FORMAT" }
  ]
}
```

### Internal server error

HTTP 500. Detail errornya tidak dikirim ke client, cuman dicatat di log server.

```json
{
  "message": "Something went wrong. If the problem persists, please contact support.",
  "requestId": "01a2775a-..."
}
```
