# saweraspay — Claude working notes

Go library tidak resmi untuk **Saweria** (platform donasi Indonesia). Membungkus endpoint donasi internal Saweria sehingga bisa dipakai sebagai payment backend ringan (QRIS / GoPay / DANA), plus server webhook untuk callback pembayaran.

Detail lengkap di `README.md`. Catatan ini hanya untuk hal yang **tidak terlihat dari kode**.

## Sibling repos

```
~/sholehbaktiabadi/
├── kirimae/
│   ├── kirimae-api   (PRIMARY consumer — import library ini lewat go.mod replace)
│   ├── kirimae-app
│   └── kirimae-cms
└── saweraspay        ← KAMU DI SINI
```

**Konsumen utama: `kirimae-api/internal/service/payment/`.** Setiap perubahan public API di sini berdampak ke `kirimae-api`. Cek pemakaian di sana sebelum rename/remove.

## Stack

Go 1.22 · **standard library saja** (zero external deps — sengaja). Test pakai `testing` + `httptest` + `net/http/httptest`.

## Layout

```
client.go            Client struct + NewClient (HTTP client + headers Saweria)
calculate.go         CalculatePayment → POST /donations/{username}/calculate_pg_amount
generate.go          GeneratePayment → POST /donations/snap/{userID}
webhook.go           ParseWebhook (strict JSON, validasi id + message)
types.go             Request/Response/WebhookPayload + PaymentType enum
errors.go            sentinel errors + APIError untuk response ≥ 400
doc.go               package godoc
cmd/                 standalone webhook server (idempotent, slog, graceful shutdown)
*_test.go            unit tests (httptest)
example_test.go      example godoc
```

## Public API surface (yang dipakai kirimae-api)

```go
NewClient(username, userID string) *Client
(*Client).CalculatePayment(ctx, CalculatePaymentRequest) (*CalculatePaymentResponse, error)
(*Client).GeneratePayment(ctx, GeneratePaymentRequest)   (*GeneratePaymentResponse, error)
ParseWebhook(r io.Reader) (*WebhookPayload, error)

PaymentTypeQRIS, PaymentTypeGoPay, PaymentTypeDana   // string enum
```

Response shape per metode (`GeneratePaymentResponse`):
- **QRIS** → pakai `QRString` (EMV payload, render sebagai QR code).
- **GoPay** → pakai `RedirectURL` (Midtrans Snap URL).
- **DANA** → `RedirectURL` atau `Actions[]` (`URLType == "MOBILE"` untuk in-app, `"WEB"` untuk browser).

## Konvensi yang harus dijaga

- **Zero external deps.** Jangan tambah dependency tanpa alasan kuat — ini selling point library. Test pakai stdlib.
- **`Agree=true` dan `NotUnderage=true`** wajib di body request — Saweria menolak tanpanya. Sudah hardcoded di `calculate.go` dan `generate.go`; jangan jadikan field publik.
- **Header Saweria-specific** (Referer, Origin, User-Agent) di `client.go`. Saweria akan reject tanpa ini.
- **HTTP client punya 30s timeout** dan **body cap 1 MiB**. Jangan dilonggarkan tanpa alasan.
- **`Message` di request = reference ID konsumen.** Saweria echo balik kembali di webhook → konsumen pakai untuk korelasi (di kirimae-api ini adalah `Order.Reference` = `KIR-XXXXX`).
- **Webhook tidak ditandatangani Saweria.** Pengamanan dilakukan konsumen (path secret, body size cap, idempotency). Library hanya parse, tidak verify.
- **API ini wraps undocumented endpoints.** Endpoint bisa berubah tanpa notice — `client_test.go` + `generate_test.go` jalan pakai httptest server, **bukan** integration test ke saweria.co.

## Error types

- `ErrEmptyMessage`, `ErrInvalidAmount`, `ErrInvalidPayment`, `ErrEmptyEmail`, `ErrEmptyFirstName`, `ErrMissingUsername`, `ErrMissingUserID` — sentinel untuk validasi input
- `APIError` — error type untuk response ≥ 400, expose `StatusCode` + `Body`

Konsumen pakai `errors.Is/As` — jangan ganti tipe error tanpa update kirimae-api.

## Dev commands

```bash
go test ./...
go test -run TestParseWebhook ./...
go vet ./...

# build webhook server binary
go build ./cmd/saweraspay-webhook

# example dari godoc
go test -run Example
```

## Cara kirimae-api meng-import

`kirimae-api/go.mod` baris terkait:
```
require github.com/sholehbaktiabadi/saweraspay v0.0.0
replace github.com/sholehbaktiabadi/saweraspay => ../../saweraspay
```

Pakai `replace` ke lokal supaya iterasi cepat. Untuk release, hapus replace dan tag versi proper.

## Hal yang sering bikin bingung

- **Konfigurasi `userID`** = UUID akun Saweria, bukan username. Cari dengan buka DevTools di halaman donasi Saweria sendiri, trigger donasi, inspect request ke `/donations/snap/{uuid}`. Ada di README.
- **Calculate vs Generate.** `CalculatePayment` hanya untuk preview fee (tampilkan ke user "Anda bayar Rp X"). `GeneratePayment` membuat transaksi pending dan menghasilkan instrument bayar. Jangan lewati Generate kalau mau dapat callback webhook.
- **`PaymentType` string typed enum** — kalau ditambah method baru (mis. ShopeePay), cek branch handling di `GeneratePaymentResponse.QRString/RedirectURL/Actions` di konsumen.
- **Webhook detect QRIS via `qr_string` presence saja.** GoPay/DANA harus dilookup dari DB konsumen — `WebhookPayload` tidak membawa metode pembayaran asli.
