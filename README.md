# exness-go

Library Go untuk kelima API Exness di `exness-api.com`, dibangun dari kontrak
OpenAPI publik di folder `docs/openapi/` (katalog lengkapnya di
`docs/semua-contract-exness-api.md`). Tanpa dependensi eksternal: hanya
standard library Go.

| Paket | API | Operasi |
|---|---|---:|
| `github.com/doko89/exness-go/trading` | Exness Trader API v1.0.2 | 16 (14 REST + 2 WebSocket) |
| `github.com/doko89/exness-go/hostdiscovery` | Exness Host Discovery API v1.0.0 | 1 |
| `github.com/doko89/exness-go/account` | Exness Account API v1.0.0 | 3 |
| `github.com/doko89/exness-go/payments` | Exness Payments API v1.0.0 | 3 |
| `github.com/doko89/exness-go/partnership` | Exness Partner API v1.1.0 | 58 |
| `github.com/doko89/exness-go` | Core client: signing Ed25519, error, retry | — |

Total 81 operasi. File `types.go` (dan `partnership/partnership_methods.go`)
adalah hasil generate dari YAML; jangan edit manual, lihat "Regenerasi".

## Autentikasi (signing)

Semua API memakai header `EXN-*` dengan signature Ed25519 atas payload JSON
di `EXN-DATA` (base64url tanpa padding): `api_key`, `idempotency_key`,
`timestamp` (Unix milidetik), `sign_version` (`1`), `method`, `path` (beserta
query string persis seperti dikirim), dan `body_hash` (SHA-256 body,
base64url tanpa padding).

Perbedaan penting:

- Trading, Accounts, Payments, Host Discovery: header
  `EXN-IDEMPOTENCY-KEY` sama dengan field payload; kosong untuk GET. Write
  tanpa kunci dari pemanggil otomatis dibuatkan UUID — retry aman.
- Partnership: field payload **selalu** string kosong dan header idempotency
  tidak dikirim. Write Partnership tidak di-retry otomatis; setelah hasil
  write tidak diketahui, baca dulu state resource-nya sebelum retry. Transfer
  EXD memakai field body `operation_uid`.

Private key diterima sebagai `ed25519.PrivateKey`, atau parse dari PEM PKCS#8,
base64/base64url, hex, atau raw seed/key 32/64 byte dengan
`exness.ParsePrivateKey`.

## Contoh cepat

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	exness "github.com/doko89/exness-go"
	"github.com/doko89/exness-go/hostdiscovery"
	"github.com/doko89/exness-go/trading"
)

func main() {
	ctx := context.Background()
	key, err := exness.ParsePrivateKey([]byte(os.Getenv("EXNESS_PRIVATE_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	cfg := exness.Config{
		APIKey:     os.Getenv("EXNESS_API_KEY"),
		PrivateKey: key,
		BaseURL:    os.Getenv("EXNESS_DISCOVERY_HOST"), // host dari widget DNS
	}

	// 1. Host Discovery: dapatkan Access Point akun trading.
	hd, err := hostdiscovery.NewClient(cfg)
	if err != nil {
		log.Fatal(err)
	}
	ap, err := hd.GetTradingAccessPoint(ctx, "123456789")
	if err != nil {
		log.Fatal(err)
	}

	// 2. Trader API pada Access Point tersebut.
	tr := trading.New(hd.Raw().WithBaseURL(ap.AccessPoint))
	snap, err := tr.GetTradingStateSnapshot(ctx, "123456789")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("balance=%s equity=%s used_margin=%s\n",
		snap.AccountState.Balance, snap.AccountState.Equity, snap.AccountState.UsedMargin)

	// 3. Buka posisi: REST membalas ACK (202), hasil akhir async.
	ack, err := tr.OpenPosition(ctx, "123456789", trading.OpenPositionRequest{
		Instrument: "EURUSD",
		Side:       "buy",
		Volume:     "0.01",
	})
	if err != nil {
		log.Fatal(err)
	}
	for {
		op, err := tr.GetOperationStatus(ctx, "123456789", string(*ack.OperationID))
		if err != nil {
			log.Fatal(err)
		}
		if op.Status != "pending" {
			// confirmed | rejected | failed (error_message terisi bila gagal)
			break
		}
		time.Sleep(time.Second)
	}

	// 4. Candles: from inklusif, to eksklusif.
	cond, err := tr.GetInstrumentCondition(ctx, "123456789", "EURUSD")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("digits=%d volume step=%s\n", *cond.PointDigits, string(*cond.VolumeStep))
}
```

Host per paket berbeda: Trader API ke Access Point akun; Accounts dan Host
Discovery ke host widget DNS; Partnership ke host dari kredensial Partnership;
Payments ke host saat onboarding. `WithBaseURL` pada core client (atau
constructor tiap paket) dipakai untuk berpindah host dengan kredensial yang
sama.

## Konvensi tipe

- Nilai moneter, harga, dan volume adalah string desimal bertipe
  (`trading.DecimalString`, `InstrumentPriceString`, dst.), tidak pernah
  float biner. ID akun/operasi adalah string (`UInt64String`).
- Field opsional adalah pointer; field wajib bernilai langsung.
- Waktu adalah `time.Time` (format date-time); tanggal Partnership tetap
  string `YYYY-MM-DD`.
- `trading.ModifyOrderRequest` membedakan tiga keadaan SL/TP:
  `PriceValue("1.10")` (set), `PriceNull()` (hapus, terkirim `null`), dan
  field kosong (tidak berubah, tidak dikirim).
- Order pending: pakai `PlaceLimitOrder`, `PlaceStopOrder`, atau
  `PlaceSltpOrder` dengan struct bertipe masing-masing, atau
  `PlacePendingOrder` dengan `trading.NewPendingOrderRequest` (union
  handwritten, generator melewatinya).

## Error dan retry

Error non-2xx menjadi `*exness.APIError` dengan `StatusCode`, `Code`
(numerik) atau `CodeString` (Partnership, misal `ValidationError`,
`Throttled`), `ErrorMessage`, `Message`/`Description`, dan `Details`.
Kontrak stabilnya status HTTP + code; teks pesan boleh berubah.

Client otomatis me-retry request yang aman (GET, atau write ber-idempotency)
dengan backoff eksponensial dan menghormati `Retry-After`, untuk error
retryable saja (`APIError.Retryable()`): gateway 502/503/504, `1003`
`AUTH_RATE_LIMIT`, dan string-code `Throttled`/`ServiceTransportError`.
`REQUEST_RATE_LIMIT` (3015) sengaja tidak di-retry otomatis — pakai
`GetLimits` dan hitung kuota lokal. Write Partnership tidak pernah
di-retry otomatis.

## WebSocket (trading)

Di YAML, subscription dimodelkan sebagai POST; di wire sebenarnya pesan JSON
subscribe/unsubscribe di stream WebSocket dengan handshake GET bertanda
tangan. Paket `trading` menyediakan client RFC 6455 minimal berbasis
standard library (masking, fragmentasi, ping/pong):

```go
ws, err := tr.DialEvents(ctx, "123456789") // atau DialTicks
if err != nil { log.Fatal(err) }
defer ws.Close()
_ = ws.SubscribeTransactions(ctx, "sub-1") // baseline: trading_state_snapshot
for {
	msg, err := ws.Read(ctx) // json.RawMessage; decode dengan tipe WSTrading*Event
	if err != nil { break }
	_ = msg
	// Putus = event bisa hilang: reconnect, subscribe ulang, rekonsiliasi
	// dari snapshot baru (server tidak mendukung replay).
}
```

Catatan perilaku:

- `Read` hanya boleh dipanggil dari satu goroutine; `Send`/`Close` aman
  dipanggil bersamaan. `Read` juga yang membalas ping, jadi tetap jalankan.
- Pembatalan atau deadline `ctx` menghentikan `Read`/`Send`/dial. Setelah
  `Read` mengembalikan error (termasuk `io.EOF` saat server menutup koneksi),
  koneksi tidak bisa dipakai lagi: `Close`, lalu dial ulang.
- Satu pesan masuk dibatasi `trading.DefaultMaxMessageSize` (16 MiB); ubah
  dengan `ws.SetMaxMessageSize(n)` sebelum `Read` pertama. Pesan yang lebih
  besar menghasilkan `trading.ErrMessageTooLarge`.
- Path prefix pada base URL ikut dipakai (dan ditandatangani), sama seperti REST.

Opsional lain: `SubscribeAccountState`, `SubscribeInstruments`,
`SubscribeHMR`, `SubscribeTicks` (param `sendLast`), `UnsubscribeInstruments`,
`UnsubscribeHMR`.

## Paket lain

```go
// Payments: transfer idempotent, lalu poll status.
pc, _ := payments.NewClient(cfg)
created, _ := pc.CreateTransfer(ctx, payments.TransferRequest{
	DestinationType:    payments.TransferDestinationTypeOwnAccount,
	SourceAccount:      "111",
	DestinationAccount: "222",
	Amount:             "100.00",
}, exness.WithIdempotencyKey("transfer-2026-0001"))

// Partnership: query array diulang sebagai parameter berulang.
pm, _ := partnership.NewClient(cfg)
camps, _ := pm.ListCampaigns(ctx, partnership.ListCampaignsParams{
	PartnerCode: []string{"P1", "P2"},
})
```

## Regenerasi

Tipe dan method Partnership di-generate dari YAML di `docs/`:

```bash
python3 scripts/generate.py docs/openapi/trading.public.yaml trading/types.go trading "" "ModifyOrderRequest,NewPendingOrderRequest"
python3 scripts/generate.py docs/openapi/account.public.yaml account/types.go account
python3 scripts/generate.py docs/openapi/host-discovery.public.yaml hostdiscovery/types.go hostdiscovery
python3 scripts/generate.py docs/openapi/payments.public.yaml payments/types.go payments
python3 scripts/generate.py docs/openapi/partnership.public.yaml partnership/types.go partnership partnership/partnership_methods.go
gofmt -w .
go vet ./... && go test ./...
```

`ModifyOrderRequest` dan `NewPendingOrderRequest` sengaja di-skip generator
dan ditulis tangan di `trading/trading.go` (semantik nullable dan union).

## Keterbatasan

- `WSTradingEvent` hasil generate adalah struct gabungan (union) dari
  keempat tipe event; untuk decoding yang presisi gunakan
  `WSTradingStateSnapshotEvent`, `WSTradingTransactionEvent`,
  `WSAccountStateEvent`, `WSInstrumentEvent`, `WSHmrSnapshotEvent`, atau
  `WSHmrUpdateEvent` pada pesan dari `WSClient.Read`.
- Kunci privat format OpenSSH (`BEGIN OPENSSH PRIVATE KEY`) tidak didukung;
  ekspor ulang sebagai PKCS#8.
- Tidak ada test terhadap server Exness sungguhan (butuh kredensial);
  signing dan perilaku client diverifikasi terhadap server HTTP/WebSocket
  lokal di test.
